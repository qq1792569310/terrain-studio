# R69：Game二／三成员矩阵组原生算序

目标0.17.43，基线`806e8b25c569f4d590c958f74f1a44b5d72ca385`。[新交付](../tmp/r69-native-render-bridge-20261030/root/received-and-scope-r0.json)解除原样等待；根已按[整批批复](../tmp/r69-native-render-bridge-20261030/root/batch-approval-r0.json)批准下列31路径完整实施，计划与完整实现一并保存。阶段与实际产品来源只见[唯一施工表](CONSTRUCTION-PLAN.md#当前状态)，不从本计划推导功能通过。

## 1. 完整范围与原件

新370 C组及c-12E200-group-average.txt已给两个特化完整运算／落存／常数，见[A纯核计划](../tmp/r69-native-render-bridge-20261030/a/plan-r0.md)与[B消费计划](../tmp/r69-native-render-bridge-20261030/b/plan-r0.md)。令成员槽0／1／2为A／B／C、F为f32落点：Game N2全部12字为`F(F(B+A)*0.5f)`；N3为`F(F(F(B+A)+C)*frombits(3eaaaaaa))`。保原B+A输入次序、源序及重复项，不改为double连算／FMA／除3；3eaaaaaa不是最近的f32三分之一，不换成3eaaaaab。原指针重叠支路不扩为本项目按值返回接口的新alias能力。

仅改现Game合法N2／3完整分支。N1、Game N≥4、Legacy／466970、零成员／越界错误顺序和现源资格保持；可信内部IEEE不加finite门、替身或整实例裁剪。SharedKey／CompilerABI／RuntimeSourceKey、NodePose独立raw source＋plan v3、hint／clock及纯FX物理定义／原型不变，无新策略轴／API／字段／预算框架。

当前Game FullKey、逻辑source及scene冷suffix同期v6→v7，分隔与包装顺序不变；[固定身份字面预期](../tmp/r69-native-render-bridge-20261030/root/identity-expected-r0.json)只计算现协议输入，不是文件hash。sample proof／snapshot核完整定义及实际组正文，单WORLD／多palette自然更新；旧v6不冒v7资格，旧packet／flight持原正文。同Doc资源顺序／定义比较、原clock clone／tail／generation与Save作者写集沿现链，不迁缓存或加writer。

## 2. 整批逐路径白名单

A6＋B7＋C18共31路径，由同一整批批复授权。A／C sol max，B terra max，不派生。

| 编号 | 精确路径 | 限定内容 |
|---|---|---|
| A01 | `internal/war3/mdx/classic_group_kernel.go` | 仅Game N2／3全12字原算序 |
| A02 | `internal/war3/mdx/classic_definition.go` | 当前Game FullKey v7 |
| A03 | `internal/war3/mdx/classic_group_r69_test.go`（新） | 一新主／四子，独立字面 |
| A04 | `internal/war3/mdx/classic_group_r62_test.go` | 小组子分Game／Legacy，改名small_groups_domain_split_and_existing_errors |
| A05 | `internal/war3/mdx/node_camera_r49_test.go` | 当前FullKey期望／中文提示v7 |
| A06 | `internal/war3/mdx/node_ieee_r51_test.go` | 当前FullKey期望／中文提示v7 |
| B01 | `internal/render/model_classic.go` | 当前逻辑source v7 |
| B02 | `internal/render/geos_sort_r39_test.go` | 当前Definition／source字面v7 |
| B03 | `internal/render/model_node_lockz_r49_test.go` | 当前v7独立期望／拒旧v6，保旧对照 |
| B04 | `internal/render/model_group_small_r69_test.go`（新） | 真实N3两时点／N2内部IEEE消费 |
| B05 | `internal/render/model_group_small_r69_gpu_test.go`（新） | 唯一有限N3 GPU六点 |
| B06 | `scripts/build.ps1` | 仅发布版本.43 |
| B07 | `build/windows/version.rc` | 仅PE资源版本.43 |
| C01 | `internal/app/types.go` | 仅Version .43 |
| C02 | `internal/sceneimport/classic_resources.go` | 仅冷suffix node=game-arithmetic-v7 |
| C03 | `internal/sceneimport/node_rotation_r38_test.go` | 当前v7期望／中文说明 |
| C04 | `internal/sceneimport/geos_sort_r39_test.go` | 同上 |
| C05 | `internal/sceneimport/txan_r40_test.go` | 同上 |
| C06 | `internal/sceneimport/pre2_visibility_r41_test.go` | 同上 |
| C07 | `internal/sceneimport/ribb_visibility_r42_test.go` | 同上 |
| C08 | `internal/sceneimport/ribb_scalars_r43_test.go` | 同上 |
| C09 | `internal/sceneimport/ribb_texture_slot_r44_test.go` | 同上 |
| C10 | `internal/sceneimport/node_hint_r46_test.go` | 同上 |
| C11 | `internal/sceneimport/node_lockz_r49_test.go` | 当前v7并补拒旧v6，保其它旧对照 |
| C12 | `docs/R69-NATIVE-SMALL-GROUP-PLAN.md` | 本计划 |
| C13 | `docs/CONSTRUCTION-PLAN.md` | 唯一当前状态 |
| C14 | `docs/INTERFACES.md` | 当前合同 |
| C15 | `docs/RENDER-BEHAVIOR.md` | 对应行为合同 |
| C16 | `README.md` | 计划入口 |
| C17 | `docs/R17-EXISTING-EVIDENCE-INTAKE.md` | 仅末尾追加370新交消账／纠错 |
| C18 | `docs/NATIVE-EVIDENCE-REQUEST-R17.md` | 仅末尾撤已闭等待、保分域精确余缺 |

九旧scene测试仅改当前v6期望及相邻说明，保历史v1—v5及已有v6负对照；R49补一次拒旧v6。不为字面适配运行九主或修改旧gold／reference。两R17仅末尾追加：消账N2／3和天气四叶，区分DNC新写器已收／独立RGB叶与属性0→真实采样帧余缺；不回改历史、不开新大组或把后继混入本核。

## 3. 固定CPU／fresh race与事前表

最终每模式**三包10主24直接子／34终态**，每包编译一次，不做全仓矩阵。R62既有相关执行约3.04秒／6.83秒，直接重跑受影响集合比新造聚合机制合理。

| owner／包 | 固定主与子 | 小计 |
|---|---|---|
| A／mdx | 新TestR69GameSmallGroupNativeBranches四子；TestR62GameGroupAverageFullBranch四子（含已述改名）；TestR3ClassicGroupNativeBranches原六子；仅TestR49NodeLockZLifecycleAndIdentity/identity_and_budget_unchanged_layout、TestR51NodeNormalizationLifecycleAndIdentity/strategy_key_and_budget | 5主16子／21终态 |
| B／render | 新TestR69GameSmallGroupConsumers无子；旧TestR62GameGroupAverageConsumers无子；TestR39GameGEOSSortKeyConsumersAndIdentity原六子；仅TestR49GameNodeLockZConsumers/logical_source_and_physical_sharing | 4主7子／11终态 |
| C／sceneimport | 仅TestR49SceneGameLockZViews/ordinary_and_shore_game_views，沿严格reader核普通／岸浪来源、暖cache与恢复 | 1主1子／2终态 |

A新四子为`all_twelve_words_native_n2_n3`、`member_order_duplicates_and_frozen_factors`、`internal_ieee_and_signed_zero`、`legacy_singletons_and_existing_errors`。不跑NoTree、R49／R51未变abort/warm子或新app组；R62原N≥4字面和Legacy参考器保留，小组Game独立expected按原新指令正面更新。

B唯一新[独立表](../tmp/r69-native-render-bridge-20261030/b/gpu-expected-r0.json)为11701B／UTC ticks639289554180277232，Policy=r69-game-small-group-independent-r0；A已一次交叉审，根在首相关CPU／race／GPU前绑定路径／bytes／UTC ticks，三模式用TERRAIN_V3_R69_EXPECTED_PATH，不从got回填。旧R62表用TERRAIN_V3_R62_EXPECTED_PATH；旧R39的CPU表／GPU表分别用TERRAIN_V3_R39_CPU_ORACLE_PATH／TERRAIN_V3_R39_GPU_ORACLE_PATH，后者仅作CPU source，不运行旧GPU。三旧表只读原件，不复制／改写；精确来源见B计划。

根已按[输入冻结](../tmp/r69-native-render-bridge-20261030/root/input-freeze-r0.json)绑定新表与三旧表；[固定选择](../tmp/r69-native-render-bridge-20261030/root/selection-r0.json)与[集中入口](../tmp/r69-native-render-bridge-20261030/root/run-related-r0.ps1)已最小适配并完成PS解析，尚未执行函数。后续结果保各次实际来源，不由工具准备冒功能验收。

## 4. 真实消费、唯一GPU及公开闭环

N3共用一个公开MDL四无父BONE、零pivot、单位WORLD、Stand0..1000；骨0／2 Tx为±2^24，骨3为零，骨1 DontInterp两键0→1、500→2。Frame0三成员Tx为0（旧3eaaaaaa），线性对角3f7fffff、单组normal对角3f800001；Frame500真实新样本Tx为3f2aaaaa。两个GEOS分别实际RigidWorld与VertexGroups，后者第三点选独立单位组；CPU核真实pose／组／normal分路、完整页／96B push／indexed run、暖恢复及旧flight保原Frame0正文，不手填矩阵或伪造时钟／封印。

N2另用两根有限KGSC X=2^127的真实源，先核各NodeWorld仍有限，再核组内部+Inf与snapshot／packet的现可信消费；只作CPU类别／保守bounds，不扩外部WORLD／Camera源资格，不加入GPU极端可见性主张。

唯一`TestR69GameSmallGroupGPU`为512²、Frame0、1scene／1图像copy／6点，按[根独立几何](../tmp/r69-native-render-bridge-20261030/root/geometry-review-r0.json)：(420,80)／(420,336)原红旧绿，(280,80)／(280,336)原绿旧红；共同红(350,80)、背景绿(80,400)，容差[1,1,1,0]。四差异点加两控制点，不冒六点全差异。GPU环境TERRAIN_V3_GPU_TEST=1及TERRAIN_V3_R69_GPU_OUTPUT_DIRECTORY；产物为bin/0.17.43/verification/r69-gpu-r0/group-small.png与group-small-receipt.json。

实际两GEOS／页上传／run及同token完成、Present与copy按既有observer承证；模型页用合法TransferSource实际buffer回读，camera无该能力不冒回读。一次copy指图像，不把必要现有buffer观察伪装额外截图或以CPU上传包替代GPU draw；NativePixelGold=false。不改shader／布局，不重编14SPV或重跑R67雾矩阵。

正式产品HTTP复用R68工具、原R45地图、自动Table雾原文及独立source expected，只迁版本／轮次：初始作者态、edit／undo／redo四态新帧、同Doc暖恢复、Save1独立审计、同EXE新PID冷Save0。无新地图／框架；运行临时工具按自身实源冻结，不充当本轮组数值oracle。场景来源／实例／clock／旧packet／退休与Save链沿现合同，新核不保存组scratch。

## 5. 实施与后继边界

根[实际环境](../tmp/r69-native-render-bridge-20261030/root/environment-r0/result.json)已准备Go1.26、telemetry off及.43 verification新槽。A仅kernel／新R69 test／R62适配test同批一次gofmt；B仅两新Go同批一次gofmt、版本PS一次Parse；C为字面量／合同源审，不Go或格式。需要工具的owner显式继承environment.json，不独立build／gopls／函数／产品；根源审／保存实现检查点后集中编译与验收，实际阶段只见施工表。

单轮tmp128MiB，共享cache除外；EXE／冻结资源／PNG／Save放bin/.43，test及buildwork用verification新槽，R51旧拒清不重试／绕过。DNC量化独立候选与天气新闭四叶作为后继事实，完整动态DNC只保属性0→同HMODEL实际采样帧，不拖本轮，也不预授另一模块。完整原机视觉、原FP／NaN payload及KKWE未验，目标恢复接续而未完成。

## 6. 实际结果与封存入口

实际31路径实现及测试／产品源为`f465fcbabb3e5218002abec36f03427bc38d7136`，clean保持；无产品／测试修复。[限定报告](ACCEPTANCE-0.17.43.md)与[根事实](../tmp/r69-native-render-bridge-20261030/root/acceptance-facts-r0.json)记录CPU／fresh race各34终态首过、真实GPU函数六点及公开作者／暖恢复／Save审计／同EXE新PID冷开。

[GPU r0汇总](../tmp/r69-native-render-bridge-20261030/root/gpu-r0/summary.json)保ready=false／exit1，原因仅后处理旧文件名／20点；[原件复核r1](../tmp/r69-native-render-bridge-20261030/root/gpu-artifact-review-r1.json)按原PASS／group-small回执接纳，不重跑GPU。[修正runner r1](../tmp/r69-native-render-bridge-20261030/root/run-related-r1.ps1)仅三字面改动和PS解析，未执行；不替换r0原件或冒整个入口首过。

本次收口后本计划按形成时封存，后置维护不替换实际来源。shader／SPV未变，R67证据保原来源；清理未尝试／删除0。后继DNC RGB与天气另行设计，不混入本轮产品或提前宣称完整原生视觉／KKWE通过。
