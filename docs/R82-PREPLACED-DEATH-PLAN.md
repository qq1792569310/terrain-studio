# R82：预置死亡外观（Life0树桩）

2026-11-01。分支codex/r82-dead，基于MAIN 3c5916b（含R77附件、R78对象影子）。计划与实现同一检查点保存；实际阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 1. 范围

war3map.doo里Life为0的doodad／destructible（典型是被砍的树）原先整条记Unsupported“本批不模拟死亡对象状态机”且不画。本轮让模型有Death类序列的Life0摆放进入正常模型／对象目录，带死亡外观标记，C时钟锁在所选Death序列末帧（静态死亡外观：不播放死亡过程，不建死亡状态机）。没有Death类序列的保持原不绘制规则并给具名诊断。

不改：作者Life字节、保存写集、寻路（Life0 destructible仍取pathTexDeath，`editdoc/pathing_footprint.go:43`）、编辑与选择语义（Life0仍不可选、不可编辑：`app/input.go:303`、`app/deltas.go:234`、`sceneimport/capabilities.go:498`）、war3mapUnits.doo单位（HP0单位仍按R75从Death起点播放，R78不留type0影子／ubersplat）。

## 2. 原生证据

- 已证（KKWE静态＋Unicorn复跑）：死destructible谓词`0x5495D0`＝记录+0x87 bit0（destructible分类）且LifePercent(+0x14C)==0；影子解析`0x54AD40`先调它，为真即拒绝bshd文件名。见[work19审计](../../../war3dll/work19_shadow_eligibility/eligibility-extra-audit.json)键`contract.deadCheck`、[n0登记](../../../war3dll/work37_native_vs_kaiju_render/docs/notes/n0-prior-works-registry.md)第205行。V3现`placementShadow`（`sceneimport/import.go`）已按此不给Life0 destructible固定bshd，本轮保持。
- 已证（Game静态）：CDoodads状态机`0x6F7592A0`移除分支按名播"death"，第二次调用第3参=1（终结、非循环），state4终态不回Stand；按名播放三级匹配（精确名→同名加权→截断到首个空格／连字符）。见[work37 29号§3](../../../war3dll/work37_native_vs_kaiju_render/docs/29-R34补交-GEOA-KMTA与CDoodads-2026-10-28.md)、[work51追加§证据链2–3](../../../war3dll/work51_effect_creation_async/docs/01-追加-默认动画与常驻视觉载体开销.md)。这是装饰物移除过程，不是“预置0血对象冷创建即显示”的证据。
- 未证：CDestructable归零后的死亡显示只记“由可破坏物自己的类处理”（[work65 §4.2](../../../war3dll/work65_harvest_and_healthbar/docs/00-结论汇总.md)）；KKWE放置包装`sub_549620`→`sub_54C910(obj,0x64…)`设life%、挂接`sub_54C630`复核life（[work39 n2](../../../war3dll/work39_kkwe_terrain_placement/notes/n2-kkwe-placement.md)），其内部选序／停帧未展开。work46、work58无相关内容。
- 历史纠错：原图三条YTlb是只有stand的LOSBlocker，不能凭Life0推出原生会画别的样子（[0.17.49事实更正](ACCEPTANCE-0.17.49.md#2026-10-31事实更正三条ytlb来源)）。

真实数据（V3只读调查，非原生证据）：4913图75条Life0＝ATtr 44（AshenTree，death 1833..3333）、ATtc 29（AshenCanopyTree，同区间）、OTsp 2（ShimmeringPortal，带PRE2＋RIBB，Death 15833..21600）；34图批65条＝6D5C的LTlt／FTtw共63（LordaeronTree，Death 1500..≈3200）、0A7F的XTmx 2（DalaranMagicalPenWall，序列为stand／"Death Alternate"／"Death"）。140条全部有已编译NonLooping Death，无一落入“无Death”。

## 3. 裁决

V3政策，待原生证：
- 选序：只认已编译序列，先整名"death"（不分大小写、去首尾空白），否则取首词（空格／连字符截断）为death的首个序列；多个同名不做加权随机，取源序首个。XTmx据此取"Death"而非"Death Alternate"。
- 停帧：锁在所选序列End帧，锚点`hold`不随时间、倍率或循环标志推进；GLBS仍随文档global前进。
- 子效果同一时间：主网格、PRE2、Game节点／标量都读同一冻结时钟得到锁定帧；带RIBB的模型由RIBB控制器出时基（主网格与PRE2节点同借其发布），首帧seek到同一End帧，NonLooping夹在End。附件child借父锁定帧的姿态／KATV，自身仍按R77独立时钟与默认序列。
- 无Death类序列：保持不绘制，Unsupported理由`DeadAppearanceMissingReason`。未Ready的Life0改报模型自身错误，不再被Life0理由盖住。
- 逐对象动作／seek对锁定对象拒绝；全局暂停、倍率、GlobalElapsedMS照常。
- 影子与选择：bshd按已证谓词不给；dshd为显式bake资格，不受影响；DOO对象无R78 type0影子；Life0不可选、不可编辑不变。

## 4. 实现与生命周期

- 冷建：sceneimport在profile Ready时记`Profile.HasDeath`；Life0且HasDeath的摆放经`ObjectFor`进`Scene.Objects`，`render.Object.DeathAppearance=Life==0`。app`initialAnchor`统一add／plan的首锚：死亡外观取Death序列End并`hold`，其余取默认序列起点。
- 渲染：renderer不读标记，时间只经`Times.ResolveClassicTime`；`resolveAnchor`对hold直接返回锁定帧。模型目录不变（Life0模型原已注册）。
- 作者编辑与Undo／Redo：Life0摆放被能力门与bridge拒绝，不进作者delta，锚点不重建；plan的Update同资产且同标记才保留锚点。
- 暖恢复：clone沿原锚点重放tail；`prepareModelRecovery`最终目录门同时核资产与锁定标记。Save不写任何死亡状态，Life原样保存；同EXE冷开按同一规则重建。

## 5. 缺证请求

1. 原生CDestructable（及KKWE `sub_54C910`）对预置LifePercent==0对象：冷创建时选哪个序列（death／"death alternate"／其它，是否加权随机），直接跳到哪一帧（End、End−1或播放一次后停），是否无视序列循环标志。
2. 预置Life0 doodad（非destructible）的同一问题；CDoodads `+0x148`／`+0x14C`的写入语义。
3. 锁定后GLBS与PRE2／RIBB是否继续推进；附件child是否也切到自身death。
4. 预置死destructible的选择圈、预选、血条是否保留；R78 type0影子是否对它创建。
5. Life0且模型无Death类序列（如YTlb LOSBlocker）时原生画stand、隐藏还是其它。

## 6. 改动文件

| 域 | 文件 |
|---|---|
| render | `internal/render/types.go`（Object一字段） |
| sceneimport新 | `internal/sceneimport/dead_appearance.go`（`DeathSequence`、`modelHasDeath`、诊断常量） |
| sceneimport接线 | `internal/sceneimport/import.go`（Profile.HasDeath、两处Ready赋值、Life0分支、ObjectFor／sceneObjectFor） |
| app | `internal/app/playback_clock.go`（hold、initialAnchor、锁定解析）、`playback.go`（锁定拒绝seek、具名字面量）、`recovery.go`（恢复目录门） |
| 测试 | `internal/sceneimport/dead_appearance_r82_test.go`、`internal/app/dead_appearance_r82_test.go` |

## 7. 测试

新测试：TestR82DeathSequenceSelection（整名优先、首词／连字符回退、未编译与非死亡名）；TestR82SceneImportPreplacedDeadAppearance（公开Prepare：destructible Life0／Life100与仅stand的doodad Life0，HasDeath、DeathAppearance、无bshd、具名诊断、Life不改写，同Doc恢复SameResources与同源冷开）；TestR82DeadAppearanceLockedAcrossConsumersAndLifecycle（带RIBB与无RIBB两资产各一活一死：时间／倍率／GLBS、循环Death锁定、三帧真实publishEffects的冻结时基、RIBB发布Sequence／FrameMS与PRE2节点世界不动而活对象推进，seek拒绝、全局暂停、clone、plan Update、prepareModelRecovery门）。分别临时去掉hold短路、initialAnchor标记分支、seek拒绝、恢复门，新测试各自失败，已恢复。

直接受影响旧测试通过：sceneimport的R2RuntimeAngle、R2ColdRulesNonDrawableShadows、R3LogicalSources、R3DefinitionColor、R78ObjectShadowsAndUberSplat；app的R3时钟／暂停／校验／暖锚／模型恢复／seek／冷CPU基、R13整数时钟、R16 RIBB发布、R75两父、R6崖坡恢复。R33GameShoreStand在基线3c5916b同样失败（夹具TerrainZFog Style为空），与本轮无关。render只编译测试，未运行。

调查程序（`tmp/survey-r78`于本worktree重建）前后：

| 地图 | 对象数 | Life0 Unsupported | placement／scene Unsupported种类 |
|---|---|---|---|
| 4913CAE9… | 5513→5588 | 75→0 | 6→2／8→7（只剩D005法线与单位贴图项） |
| 6D5C633C… | 2099→2162 | 63→0 | 1→0／1→0 |
| 0A7FC06D… | 932→934 | 2→0 | 1→0／1→0 |

模型数不变（230／51／110）。前值来自[根调查](../tmp/survey-r78/out4913.txt)与[批次结果](../tmp/survey-r78/out3.txt)，后值与序列清单见`tmp/wt/r82-dead-temp/`。

## 8. 已知缺口

- 带RIBB且Death为循环标志的模型：RIBB控制器自身会回绕，主网格与PRE2随之回绕，与无RIBB模型的锁定不一致；140条实测样本无此组合，本轮不改mdx控制器。
- 选序与停帧均为V3政策，未与原机配对。
- 未做race、GPU实画、产品构建与HTTP新帧／Save冷开验收。
