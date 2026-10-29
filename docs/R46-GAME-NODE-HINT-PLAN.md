# R46：Game 普通节点持久 hint 施工计划

目标版本 0.17.25。本计划及精确接口／路径已由根审定，轮次阶段、实际来源与验证结果只见[唯一当前状态表](CONSTRUCTION-PLAN.md#当前状态)。本文以已交 M18 与[暂停交接](../tmp/r46-node-hint-20261030/root/pause-handoff-r0.md)为起点，先完成 War3 1.27 渲染；视觉高度一致后再进入 KKWE 真实编辑。计划与完整实现经根源审后保存第一检查点，修复与集中验收另存第二检查点。

## 1. 问题与限定范围

实施前的 Game 节点 KGTR／KGSC／KGRT 按时间无状态二分。原生普通 type0／3 分别持有节点 T／R／S tuple，local F0 从窗口首定位、F1 沿旧 left，global 保持历史 left；非单调源序因此能在同一局部时刻产生不同姿态。R46 修复的是实际可见行为与后继历史，不只替换查找性能。

依据为已交 `war3dll/work37_native_vs_kaiju_render/docs/89`、`93`、`94`、`170`、`188`、`213`、`215`、`257`、`266`、work15第3节resolver同数组桥及已封 `6F77AAD0`／`6F77AE30` 消费者正文；[A 预研](../tmp/r46-node-hint-20261030/a/node-hint-research.md)、[B 消费审计](../tmp/r46-node-hint-20261030/b/consumer-architecture-audit.md)和[C 宿主设计](../tmp/r46-node-hint-20261030/c/implementation-design-r0.md)保各自静态证据层级。M18 已交，不重复请求。本轮BONE／HELP源映射已由根依既交桥审定，CLID不扩；零SEQS可达性和三left最小表示按第3节限定，不推原低层任意状态。

覆盖纯 GEOS、纯 PRE2、GEOS＋PRE2 无 Ribbon、带 Ribbon 的共同模型，以及真实派生岸浪的直接调用链。type0／3 之外节点和 Legacy 保各自既有数学；type5／6 自身不能因共同祖先被扩授。保原源序，不排序、去重或拒绝非单调源，不扩 PREM、附件、局部灯、GUI 编辑、整游戏或原机新采。

## 2. 共同姿态与唯一历史

A 提供不可变共同节点定义、实例私有 hint before／next 和不可变姿态结果，优先复用现 Classic／PRE2／Ribbon 已校验节点正文，不第四次解析源或新造冷资源链。共同结果按视觉 ID 提供实际 stack／world；已证类型与各类型内 ordinal 独立映射，不按数组下标或 flags 猜类型。

| 实例 | 唯一 hint 持有处 | 时间与消费者 |
|---|---|---|
| 普通无 Ribbon，包括纯 GEOS／纯 PRE2／两者混合 | 扩现 `effectDocument.scalarObjects`；准入为有 scalar 或合格节点，不建立平行实例目录 | 现 playback anchor／frozen time；目录补真实 World。先求一次共同姿态，再供 Classic 和 PRE2。无 scalar 不调用 PrepareScalar。 |
| 有 Ribbon 的普通或派生模型 | 现 `RibbonModelState`／candidate | 沿 SetPlayback → AdvanceAnimation → Publish → Freeze，使用实际 controller pre-F、局部时间与各 global 槽。普通目录只借其结果，不持第二份 carry。 |
| 无 Ribbon 的派生岸浪 | 现 `effectModel` | 沿真实 schedule 与 water 增量；`pose=true` 更新，`pose=false` 只借旧结果。 |

无 Ribbon 节点不借 `plainF`／`scalarF`／`pre2VisibilityF` 代表节点更新位。它使用独立节点 F，对接已接纳的 anchor／global 控制代；自然 loop 保 F1，显式控制依审定清位合同，成功真实 pose 尾置位。Ribbon 沿真实 controller，不由 C 再建 clock 或 clone。

所有节点 next、结果、现有 scalar／FX 候选和快照完整成功后，接到 `publishEffects` 的现有一次接纳点。准备失败保 before；renderer 后续失败保已接纳 next。重送和同 Doc 暖恢复只重封新 sample attempt，保持 pose serial／时间／F／hint／矩阵；有节点而无 scalar 的实例也走此门。实际调度事件中，某模型pose=false而其它模型pose=true时，允许为该旧结果重封较新的事件头，保其LastPoseStamp／body／hint。缓存命中不得跳过逻辑接纳，多消费者不得重复推进。

## 3. 跨 owner 接口合同

下表和后续签名为本轮冻结合同，整批产品实施放行及当前阶段只见施工表；不得从目录级职责扩大本批路径。

| owner | 最小载体／改动 | 合同 |
|---|---|---|
| A | `NodePoseDefinition`、`NodeHintState`、`NodePoseResult`、`NodePosePrepareInput` | 三个现Definition以 `NodePoseDefinition()` 提供已解析源的共同正文；`NewState()` 冷建，`Prepare(before,input)` 返回 next＋不可变结果，不原地改 before。hint 为type0／3两bank，各合格节点T／R／S三个uint32 left，裸正文12B／节点；实际布局和slice容量另计。 |
| A | Ribbon 候选及现 publication | 唯一持有节点 hint，真实 pose 后给出同一结果；共同结果不回指可写 candidate。原 Ribbon 属性缓存清零合同不能套到普通节点 hint。 |
| B | `ModelAsset`、`ModelFrameInput`／`DerivedModelFrame`、Classic 采样与 proof | 接收冻结共同姿态，实际矩阵进入可见 proof；不在 key／Equivalent／Sample 或 PRE2 消费时再推进。保持原材质、scalar、TXAN 等正文证明。 |
| C | 普通目录与结果 resolver、FX／派生接线、sceneimport | 真实 World／Camera、对象或派生代、完整源／定义／策略、Doc／revision／terrain order／simulation／sample／pose／camera 身份同体。resolver 查目录，B 再按结果 info 与当前帧逐项核强门；三参 resolver 不声称单独阻止任意跨 Doc 伪换。 |
| A＋B | 身份与预算 | 新语义进入完整定义／逻辑源／结果／缓存资格；同原始资源的实例不共享可写 hint。保 RuntimeSourceKey／PRE2 原型及 CRT 顺序。Quote、实际分配访问与峰值覆盖 before／next／冻结旧根和线性选键工作。 |

共同结果独立于 Ribbon 来源资格。`ModelPublication.MatchesSource` 原非零 RibbonDefinitionKey 与现 RIBB token／domain／world／camera 强门保持；无 Ribbon 不伪造 key 或 token。可见结果相同允许复用正文，carry 必须保各实例实际 next；未来状态不以可见等价互换。旧 publication、快照、flight 引用的矩阵不可原地覆盖。

```go
type NodePosePrepareInput struct {
    Stamp         RibbonFrameStamp
    Key           RibbonModelKey
    Ordinary      bool
    NodeDomain    ClassicNodeDomain
    Time          ClassicTime
    GlobalFrames  []uint32
    InstanceWorld [16]float32
    Camera        ClassicCamera
    PreF          bool
}

func (*ClassicDefinition) NodePoseDefinition() *NodePoseDefinition
func (*PRE2Definition) NodePoseDefinition() *NodePoseDefinition
func (*RibbonDefinition) NodePoseDefinition() *NodePoseDefinition
func (*NodePoseDefinition) Info() NodePoseDefinitionInfo
func (*NodePoseDefinition) Quote() (NodePoseQuote, error)
func (*NodePoseDefinition) NewState() (*NodeHintState, error)
func (*NodePoseDefinition) Prepare(*NodeHintState, NodePosePrepareInput) (*NodeHintState, *NodePoseResult, error)
func (*NodePoseResult) Info() NodePoseResultInfo
func (*NodePoseResult) Reframe(RibbonFrameStamp) (*NodePoseResult, error)
func (*NodePoseResult) NodeWorld(uint32) (ClassicMatrix48, error)
func (*NodePoseResult) NodeStack(uint32) (ClassicMatrix48, error)
func (*NodePoseResult) GlobalFrame(uint32) (uint32, error)
func (*NodePoseResult) ClassicInput(uint8) ClassicSampleInput
func (*ModelPublication) NodePose() *NodePoseResult
func VisitNodePoseAllocations([]NodePoseBudgetRoot, func(identity any, bytes uint64) error) error
```

`NodePoseQuote`固定四个uint64字段：StateBytes／ResultBytes／WorkspacePeakUpper／WorkStepsUpper。`NodePoseBudgetRoot`只有State与Result指针；按visitor实际物理身份去重，不额外建Cost接口。结果Info含Stamp／Key／Ordinary、LastPoseStamp、DefinitionKey／SourceSHA／Format／Target／NodeDomain／Time／PreF／BodyKey／Published，以及InstanceWorld／Camera实际值；global只给只读按槽getter，不返回可写slice。B字段固定为ModelAsset.NodePose、ModelFrameInput.NodePoses／PosePublishSerial、DerivedModelFrame.NodePose；`NodePoseResultSource.ResolveNodePoseResult(ObjectID,AssetKey,LogicalSourceKey)`同步返回结果，C提供同事件冻结目录。ModelAsset.NodePose只读alias沿Ribbon→Classic→PRE2 getter选取，不是第四编译／owner，物理成本沿现定义归账。

Ordinary只标**非RIBB普通索引域**：无Ribbon普通实例为true，Key.ModelInstanceID=`uint64(ObjectID.Slot)+1`、Generation为对象代；所有RIBB为false并沿自身真实RibbonModelKey，经现publication＋object绑定强门核同，派生为false／真实model key。不改Ribbon Create／Clone／Publish身份，不建立新ID表。GlobalFrames非nil为真实各GLBS槽，nil沿Time.GlobalElapsedMS解析；NodeDomain由真实producer显式传入，C只对GameArithmetic准入共同Prepare，Legacy沿旧路径，不能从共享物理定义猜view。

三left的最小表示以本批编译资格为前提：当前零SEQS门不发布local编译键，故原生无current-SEQ直接消费旧right／delta分支不从本批入口到达。每次实际可达采样都由left重建right／delta，clone不必复制被原复制器跳过的缩放delta；不据此声称原低层任意状态皆等价。local F0／F1、global继承、无key／空窗／单键、before-first和signed denominator仍按真实reader。

NodeDomain枚举不变。`GameClassicNodeSourceKey`既有source marker从v2改v3，Classic Node1完整definition marker从v2改v3；Legacy base／key保持。PRE2／Ribbon物理key及RuntimeSourceKey／原型不拆，纯FX保canonical0＋Game view1共享。NodePoseDefinition.Key独立包含source／format／target和本轮BONE／HELP三left策略tag。NodePoseResult.BodyKey只含实际root／stack／world矩阵正文，排除carry／F／时间／attempt；材质、scalar、TXAN继续由原proof单独证明。版本常量不能替代完整身份。

## 4. 生命周期与保存

同 source／generation 的 World 或 appearance 更新保 hint，并以新真实输入产生后继 pose；来源替换、删除重建或新 Doc 冷建。普通目录沿现局部变更和一次接纳，派生沿真实 schedule，不把当前可见集合当完整活动目录。

同 Doc 恢复保完整来源、定义／策略、代次、时钟、F、hint、结果和有序尾；冷目录不符继续拒绝，renderer 新 sampler 只消费恢复结果。新 PID 从作者与资源冷建 hint，SaveAs 仍只写作者与既有派生保存依赖，不新增地图成员或运行历史 writer。原地图保护和保存独立审计沿原入口。

## 5. 实现分工与路径

根只裁接口、源审、集中验收与串行 Git。A 负责纯核／mdx，B 负责 render／构建，C 负责 app／sceneimport／版本与文档；不派生或更换指定模型。下列为精确产品／测试路径，整批实施放行以施工表为准。

| owner | 计划路径 | 范围 |
|---|---|---|
| A／新增 | `internal/war3/mdx/node_pose.go`、`node_hint.go`、`node_hint_r46_test.go` | 共同节点定义、三left纯核、冻结结果、Quote／visitor及直接独立预期。 |
| A／Classic | `internal/war3/mdx/classic_definition.go`、`classic_compile.go`、`classic_definition_types.go`、`classic_node_arithmetic.go`、`classic_node_rotation.go`、`classic_sample.go`、`classic_sample_key.go`、`classic_publication.go` | 受信节点图、v3完整键、共同结果消费与实际矩阵proof；原retained计费点在classic_definition.go，不另造memory文件。 |
| A／PRE2 | `internal/war3/mdx/pre2_definition.go`、`pre2_types.go`、`pre2_sample.go` | shared节点结果消费与现压缩index→visual映射；不改runtime.go／skin_sampler.go或视觉生成。 |
| A／Ribbon | `internal/war3/mdx/ribbon_definition.go`、`ribbon_compile.go`、`ribbon_runtime.go`、`ribbon_pose.go`、`ribbon_budget.go`、`model_publication.go`、`ribbon_types.go` | 唯一hint、原clone／candidate／Freeze、共同结果和直接预算；不扩Ribbon属性语义。 |
| B | `internal/render/types.go`、`model_sample.go`、`pre2_derived.go`、`ribbon_frame.go`、`model_classic.go` | 共同姿态接收与强门、实际消费／缓存及source v3 writer；保原 RIBB 门。不先改model.go／model_snapshot.go／model_recovery.go，直接需要时另协调。 |
| B | `scripts/build.ps1`、`build/windows/version.rc` | 0.17.25 版本／EXE／PE／目录一致。 |
| C | 新 `internal/app/node_runtime.go`；`scalar_runtime.go`、`effect_frame.go`、`shore_runtime.go`、`ribbon_runtime.go`、`effect_resources.go`、`model_metadata.go` | 扩现普通目录、真实 World、唯一 carry、四种组合、派生、重封／恢复与直接计账；新文件使用同scalarObjects，不建平行目录。 |
| C | `internal/sceneimport/classic_resources.go`、`model_budget.go`、`internal/app/types.go` | 共同定义、身份／缓存／恢复接线、冷成本与版本 0.17.25。 |
| C | 本计划、`CONSTRUCTION-PLAN.md` 顶部、`INTERFACES.md`、`RENDER-BEHAVIOR.md`、`EDIT-SAVE-DEPENDENCIES.md`、README 必要入口 | 本轮合同及唯一当前状态；历史报告与已封计划冻结。 |
| B／测试 | 新 `internal/render/model_node_hint_r46_test.go`、`model_node_hint_r46_gpu_test.go`；旧 `model_node_arithmetic_r37_test.go`／`ribbon_lifecycle_test.go` 仅必要helper小改 | 同结果缓存／真实消费／旧flight／重送及一组GPU；不另造框架，不改旧gold迁就got。 |
| C／测试 | 新 `internal/app/node_hint_r46_test.go`、`internal/sceneimport/node_hint_r46_test.go`；`internal/app/node_arithmetic_r37_test.go`／`node_rotation_r38_test.go` 仅必要helper小改 | 四种消费者、自然回环／缓存历史、候选接纳／重送／暖恢复及源装配；不为覆盖率补矩阵。 |
| C／旧身份断言 | `internal/sceneimport/node_rotation_r38_test.go`、`geos_sort_r39_test.go`、`txan_r40_test.go`、`pre2_visibility_r41_test.go`、`ribb_visibility_r42_test.go`、`ribb_scalars_r43_test.go`、`ribb_texture_slot_r44_test.go` | 仅当前Game节点source／cache marker的v2→v3机械适配；新主保v2负对照，历史gold不改，不因此扩大旧回归。 |

## 6. 直接验证与独立预期

独立预期先冻结。主轨迹使用 local SEQ `[0,200]`，KGTR mode1 源序 `(frame,x)=[(0,0),(128,128),(32,64),(160,64)]`，其余分量、TRS 和根取恒等：

| 同一实例 A 的真实 pose | 预期 left／x | 要证明的行为 |
|---|---|---|
| F0 真 seek64 | left0，x64 | 冷 local 定位 |
| 自然 +86ms，F1 frame150 | left2，x64 | 连续两个 pose 同正文，renderer 可命中，逻辑 carry 仍接纳为2 |
| 自然 +100ms，loop 后 F1 frame50 | left2，x64 | 使用接纳历史；同帧另实例 B 真 seek50 为 F0、left0、x50 |

这是已交 reader 及现时钟合同的静态手算预期，不是运行结果。A 另冻结 type0／3 独立槽、T／R／S、local／global 及本轮直接触发边界；无 current-SEQ 或 clone 跳过字段只按已证资格验证，不把未知补成任意全矩阵。

集中验证限直接链：纯 GEOS、纯 PRE2、GEOS＋PRE2 无 Ribbon、带 Ribbon 共享祖先与真实派生各检查一次实际消费；同输出后继分叉检查缓存保 carry。候选准备失败与逻辑接纳后 renderer 失败各核一个真实边界，保旧只读结果；同 Doc 暖恢复和新 PID 冷态分开检查。真实Schedule以合法相机产生部分pose=false／true，旧模型重封新事件头时保LastPoseStamp／body。CPU／必要 race 选择直接受影响短集，GPU 复用现 R37/R38 小场景和可控时钟，数量与坐标由 B 事前冻结。

HTTP／MCP 复用R45已封合法输入地图／expected／独立审计侧车和四态作者工具，根只适配本版EXE／输出槽，不新生成一套MPQ输入。检查公开播放控制、作者／Undo／Redo、同Doc恢复、同身份新帧、Save1／独立写集审计和同EXE新PID冷开Save0。HTTP的实际墙钟不保证精确+86／+100ms，不能声称其证明上表矩阵；精确结果由可控时钟CPU／必要GPU承证。有限结果不冒原机配对像素或完整War3视觉目标完成。

## 7. 环境与执行入口

沿根准备的[本轮环境](../tmp/r46-node-hint-20261030/root/environment-r0/environment.json)：显式 TEST_TELEMETRY_DIR／off，实际 `go env` 回读，cache 在 `tmp/tool-cache`，TMP／TEMP 在本轮 tmp，GOTMPDIR／构建对象在 `bin/0.17.25/verification/` 全新槽。owner 仅格式、语法、类型／编译自检；测试函数、Go test、产品、HTTP／GPU由根完整实现后集中执行。不得用默认 gopls／缓存目录冒本轮隔离。

复用现运行器，先核当前直接选择和实际 helper 输入；旧相关集的已知运行成本低，按本轮选择最小适配，不另建结果合并框架。集中前记录实际命令、源码提交／工作区、冻结 expected 和工具输入，不预填结果。tmp 新增日志／设计／scratch 暂定 256MiB，上限变化交根裁定；构建／EXE／PNG／保存副本按原 bin 规则。

R45 的[清理拒绝原件](../tmp/r45-game-ribb-native-wire-20261029/root/cleanup-result-r0.json)只引用，保持未闭，不重试绕过；旧报告、gold、受保护产物、第三方、配置和原软件均不纳本轮操作。来源用 Git／路径与必要大小／mtime，不计算文件 hash。

实际集中入口为[根运行器r1](../tmp/r46-node-hint-20261030/root/run-related-r1.ps1)，使用[固定selection](../tmp/r46-node-hint-20261030/b/selection-r0.json)及[GPU独立预期](../tmp/r46-node-hint-20261030/b/gpu-expected-r0.json)。HTTP沿[本轮适配入口](../tmp/r46-node-hint-20261030/c/http-r0/run.py)及[冻结依赖清单](../tmp/r46-node-hint-20261030/root/http-frozen-manifest-r0.json)，主／冷真实命令分别保[main](../tmp/r46-node-hint-20261030/c/http-r0/invoke/main-r0/command.json)与[reopen](../tmp/r46-node-hint-20261030/c/http-r0/invoke/reopen-r0/command.json)；独立审计命令保[侧车r1](../tmp/r46-node-hint-20261030/root/save-audit-build-r1/audit-command.json)。实际来源、限定结果、失败及未验边界见[0.17.25报告](ACCEPTANCE-0.17.25.md)，当前进度只见施工表。
