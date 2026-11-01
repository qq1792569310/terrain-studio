# R88b：挂点NaN定因、RIBB锁帧与SPN子模型RIBB

起点47bb84c（MAIN，R88并入），分支codex/r88b-node-ribbon；版本由根统一升，本文件不填构建来源。计划与实现在同一检查点保存，尚待根集中验收（race、产品构建、HTTP新帧／PNG）。

## 1. 挂点NaN：根因与裁决

### 1.1 实测

条件：1.27客户端，UnitUI、Doodads、DestructableData共1085个候选模型，取首个Stand序列起帧，单位实例World，Game算术域。另用两个有限相机复测，结果逐位相同，所以与相机无关。

- 有25个模型在Stand起帧出现非有限的needed节点。追到最上游，源节点的flags只有两种：0x40（helper，6个）和0x140（bone，81个），都是BillboardedLockZ。轨道插值、零缩放、退化四元数、父链本身都不是来源。
- 6个NaN挂点全是空Path，都在HeroBloodElf和Kael两个模型上，即Sprite First／Second／Third Ref（ATCH #9／#10／#11）。三者的父链源头都是LockZ helper `DummyBallMaster`。
- 同一机制让34个GEOS蒙皮到非有限节点，其中20个在Stand起帧alpha>0。例如WatchTower的rope、HeroDemonHunter的heroglowtall、IllidanEvil的HeroGlow03、Revenant／RevenantOfTheWaves的ArmLowerRight09／10、Mercenary的ShrunkenHead、GryphonAviary的Mesh11、ArcaneVault的Effect9、Slaughterhouse的Plane06、Frostmourne／PowerGenerator／CrystalShield的Mesh18、CrystalLamp、FarmScorched的SmokeStack00、Lightningbolt的Plane04与glow、lichking／FrozenThrone的connectingEnergy。

### 1.2 原生证据（已有反编，不新取证）

- 映射：MDX源flags 0x40（LockZ）→ `+0xB1` bit5 → 旋转模式`&0x38 == 0x20`（work37 docs/195 §4、docs/258 §旋转模式）。
- 模式0x20由`6F77EA10`处理（docs/69、docs/261）。docs/261的逐寄存器追踪（A级）：`xorps xmm5,xmm5`清零后，三分量先取负再乘0，得到零向量；sqrt(0)=0，`1.0/0=+inf`，`0×inf=NaN`。传给`6F780070`的三行是(0,0,1)、NaN、NaN，栈顶∘该矩阵后，基向量的两列成NaN。docs/261把它定为"未实现的退化路径"。
- V3：`native_node_transform.go` `nativeNodeBillboard`在Game域`billboardKind==0x40`时照抄两NaN列。节点自身的平移列仍有限；所有子节点的shift乘到NaN基上，整栈成NaN。这与§1.1的分布一致。

> R88d更正（batch01 §1、work37 docs/529）：docs/261漏读了`mulss`前`movaps`保存的副本。`6F77EA10`的算术在水平长h≠0时得绕Z的单位正交基，不出NaN。NaN来自输入：`ctx+0x4C`的写点都在零引用的`sub_6F77BE30`内，若运行期无人调用则输入恒0，落在h＝0极点。定性改为“输入源死代码”；V3行为不变，见[R88d §4](R88d-NATIVE-INTAKE-PLAN.md)。

### 1.3 裁决

本轮不改代码，保持原生NaN。原因：

- 按原生算式，这些挂点就是NaN。
- 6个挂点全是空Path，即使改成有限值也没有子模型可画。

**反面线索（交根裁决）：** 20个Stand可见的GEOS依赖LockZ骨，V3现在不画它们。美术不太会故意做出永远不可见的部件，这暗示原机或许并不NaN，但没有动态证据。可选的V3政策是：Game域LockZ改用Legacy域已有的绕Z柱面公告板（`nativeNodeBillboard`的else分支），约10行，影响上述25个模型。此项未实施，标"V3政策，待原生证"。

缺证请求：在原1.27运行时，对带BillboardedLockZ节点的模型（如WatchTower）读取`6F77EA10`返回后的栈顶48字节，看是否为NaN，并看该rope是否实际可见。

### 1.4 R37 `fx_spawn_integrate_and_ribbon_ieee`

与LockZ不同源。cff663a（R65）有意让非ModelSpace的出生速度复用`PRE2TransformDirection`的1AA660 w0形式（平移乘0仍参与计算），并删除了4BA／nodeTransformIEEE分流。所以有限基加Inf平移时，速度也成NaN。R37那条"速度不得被平移污染"的断言写在R65之前，已经过时。按指示不改。

## 2. RIBB时基服从锁帧

- 问题：`RibbonModelCandidate.AdvanceAnimation`对循环序列按时长回绕。死亡外观锚点（R82的Life0 doodad、R85的HP0单位）只在锚点变化时seek到End，随后RIBB控制器自行推进，循环Death就离开了末帧，主网格和PRE2节点也跟着回绕。
- 改动：
  - `ModelPlaybackInput`新增`Hold *bool`。
  - 控制器标志加V3位`ribbonControllerHold=0x10000`，放在原生低字节标志之外，随flags进入clockHash和克隆。
  - Hold时`AdvanceAnimation`不推进本序列局部帧；GLBS、previewGlobal和PRE2增量照常推进，与无RIBB模型的冻结时钟一致（R82：GLBS照常；PRE2按绝对时间推进）。
  - `ribbonFrameContext.publish`对普通对象每帧传`anchor.hold`。
- 同类缺口一并修：`eventSequenceWindow`没有看hold，循环Death锁帧后事件窗口仍随时间展开，会逐圈越键。现在hold时To=From，锚点首见时的含端窗口照旧。
- 真实资源：1.27客户端有661个带Death序列的模型（循环5个）。其中带RIBB的59个，Death都不是循环。所以基础资源里这一组合命中为0，本修复防的是地图自带或改过的模型。

## 3. SPN子模型自带RIBB

- sceneimport：去掉"含RIBB不画"，只在缺GEOS且缺PRE2时具名不画。
- 构造：现`construct`→`constructRibbon`已能为子实例克隆ribbon状态。
- 出生帧：本帧ribbon计划在越键之前定稿，新生实例未在其中预报价，所以出生帧只建实例不画，下一帧随存活spawn一起报价并发布（迟一帧，V3政策）。
- 帧内：`planRibbonFrame`把带RIBB的SPN并入报价。`prepareSpawn`沿附件child的式子处理：
  - 首次发布seek到默认序列起点，之后按宿主轮增量推进；主网格时基取publication的ClassicInput。
  - PRE2节点由ribbon hook写入，不再另调publishEffectModel。
  - 派生帧带Publication；纯GEOS＋RIBB也登记可信绑定。
  - 快照在附件之后追加已pose的SPN ribbon。
  - 预算根、计数、hasRibbon与运行状态都计入这些实例。
- 重送：`reframeEvents`对已画的带RIBB SPN做不pose重发布，返回事件候选，由`reframeEffects`在接纳点提交。
- 退休：沿R84时间轴规则，ribbon状态随spawn丢弃。
- 热点文件：`effect_frame.go`改3处接线（prepareEvents传plan、snapshot传SPN、运行状态计数），没碰`effectMetadataLimit`常量附近；`scalar_runtime.go`的重送改3处。
- 真实资源：命中仍只有`UDeath.mdl`（GEOS＋PRE2＋RIBB），来自15个不死族／恶魔建筑的SPNxDUME源槽。修前这15个具名不画，修后0个。这些键都在Death序列起点附近（如150000／150833区间的150000）。预置死亡外观锁在End，不会越过它们；只有活建筑被seek到Death或播放Death时才触发。

## 4. 改动文件

- mdx：`ribbon_types.go`、`ribbon_controller.go`；新测`ribbon_hold_r88b_test.go`。
- app：`ribbon_runtime.go`、`event_runtime.go`、`effect_frame.go`、`scalar_runtime.go`。
  - `dead_appearance_r82_test.go`：只把夹具体抽成`r82AppPreparedSource`，断言不动。
  - 新测`dead_appearance_r88b_test.go`、`event_ribbon_r88b_test.go`。
- sceneimport：`event_resources.go`；`node_pivot_r88_test.go`只改注释。

## 5. 测试

- mdx `TestR16|TestR13|TestR17|TestR73|TestR77|TestR79|TestR80|TestR84|TestR88`：只有`TestR13PRE2PoolGrowthReservesWholeNewArrays`失败，HEAD源码同样失败，属既有基线。
- app：新测三条与`TestR82|TestR84|TestR85|TestR79|TestR77`通过。另跑R16／R29／R33／R34／R36—R46／R63／R73／R76／R80／R13／R3共40条，通过和失败的名单与HEAD源码（overlay）逐条相同。18条失败都是既有环境问题：TerrainZFog夹具解析、tmp下冻结expected JSON缺失、R73／R76输入缺失。
- 区分力：用overlay换回HEAD源码，新测三条都失败（RIBB帧离开末帧到3100、窗口To=3500、出生帧画了无快照的RIBB子实例）；换回新代码后都通过。
- render `TestR16|TestR77|TestR79|TestR82|TestR84|TestR85`通过；sceneimport `TestR84|TestR88|TestR82|TestR85`通过，其中两条真实客户端测试实际执行。
- `go build ./internal/... ./cmd/...`、四包vet、gofmt均通过。未跑整包、race和GPU。

## 6. 未解决

1. LockZ在原机是否真为NaN（§1.3），是否改为柱面公告板待根裁决。
2. 截图未做。plan-r0能打开的图只放doodad／destructable；会触发UDeath的只有seek到Death的活不死族建筑，验收驱动没有逐对象seek步骤。
3. SPN RIBB出生帧迟一帧显示（V3政策）；缺GEOS也缺PRE2的纯RIBB子模型仍具名不画（真实资源0命中）。
