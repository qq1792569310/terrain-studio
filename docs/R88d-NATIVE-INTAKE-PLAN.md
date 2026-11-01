# R88d：原生静态回传落实（单位Z／事件／节点）

起点125162e（MAIN），分支codex/r88d-native-intake；版本由根统一升，本文件不填构建来源。依据是研究员交回的Game.dll 1.27.0.52240 IDA静态取证（方法I），原件在MAIN `tmp/r78-r90-user-native-evidence/`，结论与处置见[原机证据汇总§0](NATIVE-EVIDENCE-REQUEST-R78-R90.md)；另引work37 docs/260、328、400、528、529。

六项里只有第1项改产品代码。第2—6项核对后V3与原生一致，或证据没覆盖V3所差的部分，均不改。另新增3个测试，各自独立成文件；未改冻结gold和既有夹具。

## 1. 步行单位Z（手册核对7，batch02 §4）

- 原生：移动路径`agent_applyZ_alongPath_evt852380`（`0x6F5DA970`）与出生路径`unit_spawn_placeAtGroundZ`（docs/528:26-47）都调`Z_getSurface_maxTerrainWater`，即max(地形,水面)。证据没有按移动类型分支，研究员明确要求步行单位改为max。对应[手册审计](MANUAL-AUDIT-2026-11-01.md) M42。
- V3原状：只有fly／hover／float／amph取“所在格四角中湿角的最高静水面”与地形的较大者；步行、马匹、建筑（`_`／`none`）和未知类型只取地形。
- 改动（`internal/sceneimport/unit_item_resources.go`）：
  - 湿角水面抽成`unitItemWetHeight`。除地上物品外，所有单位先取max(地形,水面)，fly／hover再加移动高度。
  - fly／hover／float／amph结果逐值不变。未知移动类型照旧附注记，高度也取max。
  - 地上物品照旧贴地，证据未覆盖。
  - 建筑与步行同改。依据是出生路径不分类型；根如不同意，可单独退回。
- 水面取法沿用既有湿角政策，并非原生`Z_getSurface_maxTerrainWater`的逐点算式，标“V3政策，待原生证”。该函数第三参（`push 1`）的含义也未取证。
- 测试：`TestR88dSceneImportWalkingUnitTakesWaterSurface`（`unit_item_water_z_r88d_test.go`）。夹具是5×5平地，格(1,1)四角为水面40的浅水。期望值：foot、horse、`_`、float取40，fly（MoveHeight 100）取140，干格foot取0。期望值由`WaterCorner`／`GroundHeight`独立取得。换回HEAD的`unit_item_resources.go`时该测试失败。

## 2. 事件触发（R84第1条，batch06、batch09 §2）

| 原生 | V3 | 处置 |
|---|---|---|
| `Track_AdvanceWithLoop`（`0x6F77BA30`）在速率≥0时以`a5 >= 轨道长`判出界（含端点），速率<0时以`a5 < 0`判出界 | `dncSetClock`（R73，按`77BA30`／`77BE00`移植）同式；`eventCrossed`中End处的键在到达End当帧触发 | 一致 |
| 出界时只在状态bit31未置位时回调，一帧最多一次 | `dncSetClock`同；`eventCrossed`每帧每键最多一次，整圈窗口每键各一次 | 一致 |
| 过冲钳到末尾、不取模 | 钳制分支由轨道记录`[12]`的bit0选择。按MDX SEQS布局（start、end、moveSpeed、flags），偏移12是flags，bit0为NonLooping。所以钳到末尾的是非循环序列，循环序列走`Track_ClampDelta`（`0x6F77BE00`，带符号取模）。V3 `resolveAnchor`与`dncSetClock`都按此分支 | 一致。batch06把bit0注成“循环标志”，与SEQS布局相反，请研究员确认；照该注释改V3会让循环序列停在末尾 |
| 轨道时间为整数帧，`round(速率×delta_ms)`；全局时间缩放`dword_6FB6A7A0`＝1.0 | 时间轴按μs×速度累计（带小数余数），读取时截到整毫秒，帧＝毫秒。速度1.0时逐帧增量都是整毫秒，与round结果相同 | 一致。速度≠1是V3预览控制，原生逐次round不带余数，V3保持 |
| seek经绝对时间入口`sub_6F77A4F0`变成大delta，序列层只回调一次 | V3 seek直接换新锚点，从锚点帧含端起算，不补发跳过的键（`event_runtime.go`越键注释）。同锚点下长帧间隔的大增量仍按(上次,本次]逐键各触发一次 | 序列层一致；逐键行为见下 |

证据只覆盖序列层，即出界判定、回调次数和落点。逐事件键（KEVT／CAnimEventObj）在一帧里用什么区间判定、跨圈接缝怎么取、大delta时是否逐键补发，batch06/09都没有给出。`eventCrossed`保持现状，标“V3政策，待原生证”。

缺证请求：定位读KEVT帧数组的逐键判定函数，给出键帧与本帧旧／新位置的比较式（端点开闭、循环接缝），以及大delta／seek时的行为。

测试：不改代码，无新增测试；既有测试结果见§7。

## 3. Billboarded叉积（手册核对9，batch02 §5）

- 原生：`sub_6F77C9D0`取a1＝参考向量原样拷贝（含dz、不归一），a4＝(−a1y, a1x, 0)只按xy长度归一，a5＝cross(a1,a4)。batch01 §1.5与docs/529 §3写的cross(a4,a1)，已由batch02 §5逐分量核对更正。
- V3：`nativeNodeBillboard`的Game域`flags&8`分支是x＝facing（不归一），y＝(−x1, x0, 0)按xy长度归一，z＝`nativeNodeCross(x,y)`，三轴依次写基。结构与原生相同，不改。
- 细差：通用叉积保留了与a4z＝0相乘的项，第1分量是`a1y·0 − a1z·a4y`，原生是`−(a4y·a1z)`。两者只在乘积恰为0时符号位可能不同，输入含inf时V3得NaN。batch01 §1.3说明Hex-Rays会塌缩`x·0`差分，伪代码不足以判定逐位行为，保持现状（低优先级）。
- 测试：`TestR88dGameBillboardedBasisFollowsC9D0`（`node_billboard_r88d_test.go`）。参考向量非单位且带俯仰，按a1、a4、a5逐步落f32独立求期望，三轴逐位比对，并断言第三轴随俯仰倾斜。把叉积改成`cross(y,x)`时该测试失败。

## 4. LockZ（P1／C1，batch01 §1）

- MAIN行为不改。按用户裁决等原机P1结果，此前Game域LockZ保持NaN不画；`nativeNodeBillboard`的0x40特例及其注释不动。
- 定性更正：`6F77EA10`在h＝sqrt(vx²+vy²)≠0时得绕Z的单位正交基，第三轴(0,0,1)，只在h＝0的极点才出NaN。输入`ctx+0x4C`的写点都在`sub_6F77BE30`内，该函数全镜像零引用。若运行期也无人调用，输入恒0，正好落在极点。定性由“未实现的退化路径”改为“输入源死代码”。[R88b §1.2](R88b-NODE-RIBBON-PLAN.md)已加更正注；汇总页由根维护。
- r88c核对（`codex/r88c-lockz` 123c947，只读，不合并不改）：Game域去掉0x40特例，回落Legacy柱面分支。记V3相机方向为d，三轴依次为x＝normalize((−d0,−d1,0))、y＝(−x1,x0,0)、z＝(0,0,1)，写入V3基的轴0/1/2（内存前三组三元组）。与batch01 §1.2的M比较，原生输入记v：
  - 读法A（M的三行即三根轴，对应docs/529阶段⑤的`var_18`、`var_24`、`var_C`三组）：v＝d时三轴的序和符号与r88c全同；v＝−d时第1、2轴变为−x、−y，r88c与原生绕Z差180°。
  - 读法B（按排版取M的三列为轴）：v＝d时r88c是M的转置，朝向角左右镜像；v＝−d时再叠加180°。
  - 静态定不下的三点：v的符号（docs/260只给出normalize(B−A)，两点含义未定）；`sub_6F780070`把三组实参放进哪三根轴（反编译吞掉寄存器实参，docs/529 §7.2）；§1.2文字称“三列”而排版按行，读法A、B都有可能。只有读法A且v＝d时r88c才等于原生。
  - P1在`0x6F77EA10`入口读`[ecx]..[ecx+8]`时，请同帧记相机eye／target，并读返回后栈顶48字节（R88b §1.3已请求）。三项合起来可同时定下符号与轴序。
- 一致性提示（推断，未取证）：`Transform_EvalPerSlot`的四个billboard分支都传同一个`a1+0x4C`（docs/529 §4.1）。若该值恒0，Billboarded进`C9D0`后a4零长，1/0得inf，0×inf得NaN（假设`E5A0`对零长无保护，未核），Billboarded部件也会全部不画。这与1.27模型里Billboarded部件常见且可见不符，说明要么分支(a)成立，要么docs/529 §4.2只扫了`movss [reg+4Ch], xmm`一种写法，漏了块拷贝、`fstp`或整数`mov`。V3现在按相机方向画Billboarded，又让LockZ取NaN，两者对同一输入的假设不一致。本轮不改；建议P1同时在`0x6F77E5A0`入口读一个Billboarded节点的同一入参作对照，并请研究员补扫其他写法。

## 5. C2／C3守护（batch01 §2）

| 原生 | V3既有守护 | 处置 |
|---|---|---|
| `CWeatherEmitter_ctor`的lati/long乘π/180（`fmul flt_6FB6A70C`） | `TestR85WeatherVelocityDirection`：构造器乘π/180，速度落在4.5°锥内 | 已守 |
| `sub_6F13E0F0`（构造）与`sub_6F77ECE0`（逐帧）的纬度先`mulss π`再`divss 180` | `TestR65PRE2VelocityParameters`：构造默认1°为0x3c8efa35，逐帧8°为0x3e0efa35 | 已守 |
| `sub_6F13E0F0`在源flags 0x20000未置位时经度取2π（0x40C90FDB） | `newEmitter`照此；`TestR13PRE2SourceColorLineHeadTailAndZeroLife`逐位断言0x40c90fdb，LineEmitter时为0 | 已守，值相同不改 |
| `[ebp-0x28]`是lati/long散布向量；`+0x194` bit9（0x200）置位时不乘`+0x198`姿态矩阵 | PRE2：`TestR65PRE2VelocityBirth/real_birth_spaces_and_w0`分ModelSpace两种逐位断言。天气：既有测试只在单位姿态下比较，分不出速度乘不乘姿态 | 补天气一条 |

- 新增`TestR88dWeatherBit9SkipsPostureMatrix`（`velocity_bit9_r88d_test.go`）：RAhr取15°倾斜姿态，同种子各出生16次。断言清位速度等于置位速度乘姿态矩阵，两者不等，且随机状态逐次同步。把天气速度改成无条件乘姿态时该测试失败。
- docs/400：MDX PREM（ParticleEmitter）的lati/long不换弧度，V3 `PREMSpawn`一致。PREM出生角的完整算式（R79第1条）不在本轮范围。

## 6. R79第5条（batch04 §1）

`sub_6F199E10`是7字节的`fld flt_6FB689EC(1.0); retn`，恒返回1.0。它在PREM tick（docs/86、400：`acc = 199E10()×(freq×dt)+acc`）和PRE2 Squirt宿主`sub_6F19D9C0`（docs/328 §4：`fmul [esi+0A8h]`）里作发射量乘子。V3三处都是同值：PREM累加器只算`EmissionRate×dt`，不另乘；PRE2 `Density`在`process_runtime.go`固定为1；天气`EmissionQuality`在地图天气各入口固定为1（observe的Host诊断输入可显式改，不是画质档）。不改，无新增测试。

## 7. 验证

- 新增3个测试通过，各有负对照：换回HEAD实现或注入对应变异后失败。
- 直接受影响的旧测试通过：
  - sceneimport：`TestR75SceneImportUnitItemPreview`、`TestR78SceneImportObjectShadowsAndUberSplat`、`TestR89SceneImportShadowOnWaterAndFootprints`。
  - app：`TestR75UnitItemGroundedLifecycle`、`TestR75UnitItemWarmRecoveryAndSave`、`TestR85PreplacedDeadUnitLockedAtDeathEnd`、`TestR85DeadUnitWithoutDeathKeepsDefault`。
- 核对用的既有测试通过：`TestR73DNCClock`、`TestR73DNCGame`、`TestR84EventCrossingSpawnSplatPauseSeekHideReframe`、`TestR84EventSplatLifecyclePolicy`、`TestR49GameNodeLockZAndConsumers`、`TestR13PRE2SourceColorLineHeadTailAndZeroLife`、`TestR65PRE2VelocityBirth`、`TestR85WeatherVelocityDirection`、`TestR71WeatherSimulation`。
- 例外：`TestR65PRE2VelocityParameters/quote_formula_and_single_payment`失败（“三实际绑定费用不是432 WorkSteps增量 0 584”）。去掉本轮新增文件后在HEAD同样失败，属既有基线，与本轮无关，未修。该测试其余子测试（含纬度换算）通过。
- `go build ./internal/... ./cmd/...`；`go vet ./internal/sceneimport/ ./internal/war3/mdx/ ./internal/war3/weather/`。
- 未跑整包、race、GPU矩阵；未构建EXE，未跑HTTP。

## 8. 缺口

- 单位水面用湿角最高静水面（V3政策），原生`Z_getSurface_maxTerrainWater`的逐点算式与第三参未取证；建筑同改依据出生路径，待根确认。
- 逐事件键的区间判定与seek补发未覆盖（§2）。
- LockZ的v符号与轴序，以及Billboarded与LockZ对`ctx+0x4C`的一致性，待P1（§4）。
- `C9D0`零项符号，低优先级（§3）。
