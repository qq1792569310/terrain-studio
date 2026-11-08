# R37 Game KGTR／KGSC有限节点算术完整计划

> 2026-11-08当前行为更正：本计划按形成时范围保留。原图D09Z的KGSC XY恒1/切线0在旧实现中点得到0.375，已确认V3右端Value/InTan权重错配。当前Hermite采用h00/h10/h11/h01对应Value/OutTan/InTan/Value；本文旧“不重排裸槽”不再是现行要求。依据与实际验证见施工计划0.17.56节及D-01，不据此扩大否定其它原机事实。

执行阶段、实际版本和结果只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。本计划依据[正式落盘授予](../tmp/r37-game-node-arithmetic-20261029/root/formal-plan-grant-r0.json)及[根最终设计审定](../tmp/r37-game-node-arithmetic-20261029/root/design-review-r0.json)，结合[A核心设计](../tmp/r37-game-node-arithmetic-20261029/a/game-node-arithmetic-design-r0.md)、[B渲染设计](../tmp/r37-game-node-arithmetic-20261029/b/render-design-r0.md)、[C宿主设计](../tmp/r37-game-node-arithmetic-20261029/c/host-design-r0.md)。根最终审定覆盖三稿中的旧建议，尤其撤回统一NaN归一，精化PRE2半候选绑定及有限normal边界。这里只授五份文档，尚未授产品／测试／工具施工。

## 1．完整且有限的范围

基线为`5a55050209b4fd069ebba1aa3af797f5f7fe9cc8`，拟交付0.17.16，尚未构建或验收。实际产品仍为[R36／0.17.15](ACCEPTANCE-0.17.15.md)的clean `7ff76a4e4420741aa4472878abf6d7b75fbda9c5`；验收保存`ee4f953d26ea2999fbce649655c3923237fce4af`及后续说明性维护不替换执行来源。

本批同时纠正Classic普通采样、独立PRE2节点、共同GEOS／PRE2／RIBB publication的Game KGTR／KGSC算术，并闭合其proof／cache及内部矩阵、FX、snapshot、bounds和安全shader消费者。不能只改ratio或只改普通GEOS。九体、loader、77AAD0、三轴叶和1AB240已交，无本批新增原机资料前置。

保现V3无状态选点、原序键、global减首键origin、低8位compiled序列／GLBS、无SEQS不发布键、窗口及nil／空／单键规则。不新增cursor、源排序／删键／范围拒绝，不称M+18冷初始化／clone／reset或非单调节点历史已一致。Legacy、KGRT、GEOA-RGB、TXAN、KMTF、Game标量local／global及FX属性轨道不因同属classicTrack切域；R34／R36 scalar State、hint、BodyKey、时钟与RNG合同保持。完整目标active，先War3真实渲染、后KKWE真实编辑。

## 2．精确公开签名、策略与键

```go
type ClassicNodeDomain uint8

const (
    ClassicNodeLegacy ClassicNodeDomain = iota
    ClassicNodeGameArithmetic
)

func CompileClassicGameNodeArithmetic(source []byte, options ClassicCompileOptions) (*ClassicDefinition, error)

// 以下为现有结构新增字段；其它字段和原方法签名保持。
ClassicDefinitionInfo.NodeDomain    ClassicNodeDomain
PRE2PublishInput.NodeDomain         ClassicNodeDomain
ModelPoseInput.NodeDomain           ClassicNodeDomain
PRE2EmitterSnapshot.NodeDomain      ClassicNodeDomain
ModelPublicationInfo.NodeDomain     ClassicNodeDomain
ModelNodePublicationInfo.NodeDomain ClassicNodeDomain
RibbonModelSnapshot.NodeDomain     ClassicNodeDomain

// B所属render包。
ModelAsset.NodeDomain mdx.ClassicNodeDomain
func GameClassicNodeSourceKey(base LogicalSourceKey) LogicalSourceKey
```

新Classic入口复用原一次parser／编译核心，明确组合Game source准入、Game material、Game scalar和Game node arithmetic。旧`CompileClassic`、`CompileClassicGame`、`CompileClassicGameScalar`均NodeDomain0、原FullKey不变；两字段ClassicCompileOptions、共同Target和ABI1不扩。实际域来自只读定义或核心opaque产物，不从材质、后缀、VERS、RIBB存在性或一个caller bool推导。

固定字节协议如下，00／01均指单字节，base／原scalarKey均为原32字节：

| 身份 | 固定派生 |
|---|---|
| Node0 FullKey | 原material／scalar完整键，字节不改 |
| Node1 FullKey | SHA256(UTF8(`classic-game-node-arithmetic-definition-v1`) ∥ 00 ∥ 01 ∥ 原scalarKey) |
| source N(base) | SHA256(UTF8(`game-model-node-arithmetic-source-v1`) ∥ 00 ∥ 01 ∥ base) |
| 正式Game GEOS／mixed逻辑源 | N(S(M(L))) |
| 正式Game纯FX逻辑源 | N(L)，其AssetKey保原物理内容身份 |
| SharedKey／RuntimeSourceKey | raw classicKey／原selected physical source，均不拆 |

这些是产品身份协议，不是本轮文件hash验证。PRE2／Ribbon物理Definition Info／Key／ABI、prototype及原构造Next15不按节点域拆分；两逻辑view可共享同AssetKey／RuntimeSourceKey／typed定义，各自保真实实例。只增加当前实际有向旧L／M／S(M)到N(S(M(L)))及纯FX L到N(L)的具名边，核同实际来源、raw SharedKey、策略组合、GEOS目录／ordinal与原纹理条件；不建立通用递归剥壳或传递alias。

## 3．选点分解与全mode算术

现`classic_track.go:95–112`的二分、初次left、before-first fallback、最终A/B与right回绕保持。`delta`在原105行、107行fallback改left前形成，必须保存这次signed32差，不能从最终A重新计算；它只是当前求值临时量，不是持久cursor。

1. 最终pair上算`den=int32(uint32(B.Frame)-uint32(A.Frame))`。有效当前SEQ的`D=int32(uint32(End)-uint32(Start))`。
2. 仅den<0时按signed32回绕加D一次，不循环补、不绝对值、不夹正；GLBS的P只沿旧入口产query相位。
3. den==0时四mode均复制最终左键，不除法。否则delta和den各自先落float32，再f32相除，不能先f64商再f32。
4. PRE2旧公开组合Sequence=-1无有效当前SEQ时保period兼容：global用旧P，local原空window／默认值；仍执行所选Game三轴数学，不新增error、不强选Sequence0。Classic原有SEQ校验保持。

每轴每个乘／加／减／除均显式f32存储，防融合或代数重写：

| mode | 实际顺序 |
|---|---|
| 0、单键、零den | 左键逐分量复制；未编译／空窗口保translation0／scale1 |
| 1 | s=f32(1−t)；先右积f32(B.Value×t)，再左积f32(s×A.Value)，最后左积＋右积落f32；不是A+(B−A)t |
| 2／3 | 每块Horner为(((c0×t+c1)×t+c2)×t+c3)，每次mul／add落f32；各乘积分别落值后，严格按(((A.Value×b0+A.Out×b1)+B.In×b2)+B.Value×b3)累加 |

Hermite块按实际内存顺序为(2,−3,0,1)、(1,−2,1,0)、(−2,3,0,0)、(1,−1,0,0)；Bezier为(−1,3,−3,1)、(3,−6,3,0)、(−3,3,0,0)、(1,0,0,0)。保wrapper／leaf实际右键InTan／Value槽，不按课本重排，也不借标量quirk推向量结论。

`buildSamplePlan`以私有用途区分节点平移／缩放和其它vector；`Equivalent`、`PrepareSampleKey`及`publicationProof`必须消费同一新分解／ratio和实际已发布矩阵。保既有`ClassicSampleKey.definition`，不新建Key框架或保活pub／State。反例den33554435、delta16777217／16777218：旧ratio均3f000000，Game分别3efffffe／3f000000，不得false hit。真实输出相等仍可复用正文。

## 4．实例域资格、资源和宿主接纳

PRE2两个Publish入口先核枚举0／1和已bound域；**在首次目录／cache／节点／粒子实际写入前**把nodeDomain／bound绑定当前候选。不能只以m.published为pin门：多emitter后段ensurePool预算失败可留下未成功发布却已有前部写入的半候选，随后不得换域。非法／跨域在任何mutation／RNG前拒；直接API不另造事务框架，正式host失败仍丢整份候选。emitter及退休尾snapshot保实际域，未发布物理prototype仍unbound，CloneInstance原顺序／随机不变，warm复制bound。

Ribbon同样在calls++、ring COW／tick／PRE2 hook之前核域，并把私有nodeDomain／bound写入候选。未发布prototype的新clone首次选域；从已发布实例做CloneNative保域／bound。Freeze／pending／同Doc暖恢复保存既有实际域，不重求pose、不重新绑定。动态digest纳真实新资格和IEEE bits，不承诺动态digest仍是旧字节；旧Node0定义Key／ABI保持。

C正式Game producer调用新Classic入口并装配ModelAsset域；纯FX缓存槽保canonical node0 payload，在Game请求返回边界形成N(L)／domain1逻辑view。不得将Game view写回legacy槽，也不得先借缓存绕过Game版本／LITE／格式资格。gameOnly槽仍受原Game门。Legacy先／Game先、800／非800及文本兼容两序都覆盖。

目录按{Asset,Source}保存逻辑view，renderer.models[Asset]与sameModelDefinitions保物理等价，不按节点域拆GPU／FX。source view、modelCatalogHash、retainModelSourceOrder、sameShoreResources、sameEffectCatalog显式核域；相同Runtime不是同pose证明。纯FX第二逻辑view可以新增真实冷目录元数据，typed定义／纹理／prototype继续引用去重；同域warm不再增加。不得为旧bank不增断言漏账，也不改model_budget算法藏差异。

独立PRE2的真实PublishParams和共同Publish均透传同一asset.NodeDomain。Classic ordinary、PRE2 sampleNodes、Ribbon Publish三路都接KGTR／KGSC新核；共同PRE2只消费真实node token，GEOS复用同publication矩阵。核心产物域与trusted source、完整定义／实例／generation／Doc／revision／simulation／sample／pose／camera联合核对后，B才接内部IEEE。

宿主沿现完整逻辑接纳点一次提交系统／目录／snapshots／lastBundle。接纳前失败保旧根和随机；接纳后renderer／GPU失败保已接纳bundle。pending／新Scene仅Freeze重封新attempt，原强序号门不放宽，不再Advance／Publish／Stand／抽数。真实remove／新代add、换源及shore重建按原生命周期，未影响块保原；普通DOO仍defaultSequence，岸浪仍原构造后一次Stand。外部作者WORLD／相机原门、水delta、R34／R36 scalar F／hint及RNG保持。

## 5．内部IEEE、normal与GPU安全闭包

只对真实Game节点算术及其内部派生接纳特殊值。源有限校验、外部WORLD／Camera、pivot／parentPivot／root scale／translation、KGRT quaternion及预备旋转矩阵原有限门保持；不能凭domain删除整个preparedTransform检查。上一Game节点的父matrix是内部产物，不再当外部WORLD重读。1AB240九乘及scale.y槽4／5原操作数次序保持。

Game节点可使group／publication／PRE2 NodeWorld／SortCenter／粒子Position／Velocity、Ribbon世界位置产生NaN／Inf。实际存储bits沿snapshot／上传／digest保留，**不统一NaN为0xffc00000或其它固定值**。NaN断言按分类及本次实际bits传播分层，不冒原机符号／payload或全FP环境。原已有局部政策不借本轮统一替换。

FX具体触发为PRE2 world→spawn／velocity→integrate，以及Ribbon旧新向量→distance／curve／位置积分。共享p2有限叶不替换：全finite且真实中间store未出特殊值仍走原64有效位big.Float。新私有纯叶只在非finite参与输入或真实f32 store出特殊值、再次进big.Float前，从原输入按原括号／顺序用float64 IEEE重算，最后及原有中间store才落f32；不能改成每op f32。纯叶重算不得重复pool分配、ring写入、时间或随机读取。Age／寿命／速率／delta、atlas／UV、颜色、slot／索引原门保持，不清位置、不省粒子或改变发射／退休时序。

B采用以下最小私有入口，旧函数作传Legacy的薄入口，不复制算法：

```go
classicBoundsForNodeDomain(geo mdx.ClassicGeoset, state mdx.ClassicGeosetSample,
    groups []mdx.ClassicMatrix48, domain mdx.ClassicNodeDomain) (bounds, error)

ribbonGeometryForNodeDomain(s *mdx.RibbonRenderSnapshot, index int,
    e mdx.RibbonEmitterSnapshot, domain mdx.ClassicNodeDomain) ([]rendering.Vertex, []uint32, error)

singleNormalMatrixIEEE(m mdx.ClassicMatrix48) mdx.ClassicMatrix48
```

- 私有bounds.conservative表示未知／保守诊断；valid=false仍仅表示empty。真实Game内部角点／裕量／外扩不能成有限盒时不报坏源、不把整GEOS隐去，visible保守true。原有限盒／队列收集与源SortCenter域保持，Game摘要绑定该位，无公网DTO。
- 所有有限group继续旧singleNormalMatrix：singular或inverse落f32溢出→零normal，包括Game有限组。NoAnimationTree的group是外部root.world；RigidWorld可能是真实内部动画单组，不按名字猜信任域。仅可信Game内部组本身含NaN／Inf时才允许必要IEEE cofactor／det旁路；不清sample矩阵、不重写finite inverse。VertexGroups内部normal派生上界不升级为新整帧拒绝；旧域／外部门保持。
- PRE2 DepthValue检查matrix和粒子p、Distance检查两端，防特殊值进big.Float；有限输入保原扩展精度。unordered比较、heap、CRT及完整quad／indices／queue／hash不改，不将NaN排序替成0／极值。
- Ribbon只对已核实际域的内生Position／PivotWorld窄旁路；UV、capacity／head／tail／WORD低16位／越界门及完整slot保持。
- 三个vertex shader仅对position输入／变换后clip非finite，把该顶点gl_Position设(0,0,2,1)。有限顶点、原index／queue／snapshot／digest不改；无GS、primitive mask、索引过滤或整GEOS／FX隐藏。不保证混合好坏triangle整片消失，不称原机NaN光栅等价。

只同步model／pre2／ribbon三个.vert及各自.spv；fragment、frame.glsl、model_native.glsl、材质／灯／雾、96B／32B push和页格式不扩。SPV必须在实施授权后按原target环境由实际发现工具生成并验证，和GLSL一同保存，Go embed不会自动编译GLSL。

## 6．真实布局、报价与持有图

无新node State／cursor／结果数组、第二controller或物理prototype。新枚举／bound虽可能利用padding，必须以实际unsafe.Sizeof／Offsetof核，不能凭预测零增长放行。Classic retained、PRE2 header／emitter／snapshot固定预扣、Ribbon Cost／Visitor／Quote及编译前双typed峰值均覆盖真实新Info／state／pub头；PRE2原528等固定项与实际private布局对照。仅实际上界不足才改已列预算文件的具体项，不普遍抬max budget。

选点仍旧二分，无新线性扫描或key数组；三轴／特殊值纯叶固定工作量，有限big.Float精度不增。核QuoteNew／Update现node／point项与实际循环／owned根覆盖，保现work单位；有缺口明列具体项。QuoteScalar的State／Result／Work合同不改。旧bundle／候选／flight同时保活仍依原owner，opaque snapshot只持自有正文，不新回指Definition或before链。

## 7．精确61路径候选白名单

下列A25＋B21＋C10＋Docs5=61条，路径不补凑、不由职责推额外授权。**本次仅Docs5可写，其余须根另授整批实施。** root协调／源审／集中验收及串行Git，不代写产品／维护。

### A：25条

- `internal/war3/mdx/classic_definition_types.go`
- `internal/war3/mdx/classic_definition.go`
- `internal/war3/mdx/classic_compile.go`
- `internal/war3/mdx/classic_track.go`
- `internal/war3/mdx/classic_node_arithmetic.go`
- `internal/war3/mdx/classic_sample.go`
- `internal/war3/mdx/pre2_sample.go`
- `internal/war3/mdx/ribbon_pose.go`
- `internal/war3/mdx/classic_sample_key.go`
- `internal/war3/mdx/classic_publication.go`
- `internal/war3/mdx/native_node_transform.go`
- `internal/war3/mdx/classic_group_kernel.go`
- `internal/war3/mdx/native_node_ieee.go`
- `internal/war3/mdx/pre2_types.go`
- `internal/war3/mdx/pre2_runtime.go`
- `internal/war3/mdx/pre2_publication.go`
- `internal/war3/mdx/pre2_snapshot.go`
- `internal/war3/mdx/pre2_spawn.go`
- `internal/war3/mdx/ribbon_types.go`
- `internal/war3/mdx/ribbon_runtime.go`
- `internal/war3/mdx/ribbon_ring.go`
- `internal/war3/mdx/ribbon_snapshot.go`
- `internal/war3/mdx/ribbon_budget.go`
- `internal/war3/mdx/model_publication.go`
- `internal/war3/mdx/classic_node_arithmetic_r37_test.go`

### B：21条

- `internal/render/types.go`
- `internal/render/model.go`
- `internal/render/model_classic.go`
- `internal/render/model_recovery.go`
- `internal/render/model_snapshot.go`
- `internal/render/model_bounds.go`
- `internal/render/math.go`
- `internal/render/pre2_frame.go`
- `internal/render/pre2_math.go`
- `internal/render/ribbon_frame.go`
- `internal/render/ribbon_geometry.go`
- `internal/render/assets/model.vert`
- `internal/render/assets/model.vert.spv`
- `internal/render/assets/pre2.vert`
- `internal/render/assets/pre2.vert.spv`
- `internal/render/assets/ribbon.vert`
- `internal/render/assets/ribbon.vert.spv`
- `internal/render/model_node_arithmetic_r37_test.go`
- `internal/render/model_node_arithmetic_r37_gpu_test.go`
- `scripts/build.ps1`
- `build/windows/version.rc`

### C：10条

- `internal/sceneimport/classic_resources.go`
- `internal/sceneimport/shore_resources.go`
- `internal/app/effect_frame.go`
- `internal/app/ribbon_runtime.go`
- `internal/app/shore_runtime.go`
- `internal/app/types.go`
- `internal/sceneimport/node_arithmetic_r37_test.go`
- `internal/app/node_arithmetic_r37_test.go`
- `internal/sceneimport/source_version_r30_test.go`
- `internal/sceneimport/scalar_r34_test.go`

### Docs：5条

- `docs/R37-GAME-NODE-ARITHMETIC-PLAN.md`
- `docs/CONSTRUCTION-PLAN.md`
- `docs/INTERFACES.md`
- `docs/RENDER-BEHAVIOR.md`
- `docs/EDIT-SAVE-DEPENDENCIES.md`

A私有新数值叶只服务具名几何特殊值；B model_definition.go物理比较及model pages不改；C不新增业务字段／DTO，不改model_budget或保存实现。C两个旧scene测试仅按新正式producer策略和真实目录增量适配，版本资格、物理单槽、typed共享、拒绝回滚与同域warm原语义保持。其它旧测试若实际需要变化，先由根扩大具名白名单，不默改。

临时施工候选仅在整批授予后形成：A本轮cpu／gpu／http三个expected、input-r0四Go＋README及implementation-facts；B run-related-r0.ps1／selection-r0.json／三shader短生成记录及implementation-facts；C http-r0五件run.py／launch-http.ps1／stop-http.ps1／clock-window.ps1／process-identity.ps1及implementation-facts。根保实际工具环境、来源／保护manifest、集中wrapper／命令／日志。当前不生成这些工具、输入或gold。

## 8．固定类型、CPU与fresh race

四包为mdx、render、sceneimport、app。CPU／fresh race固定20旧＋4新=24主，新增26直接子（A12／B6／C4＋4）。CPU全部所选包执行总预算180s，race600s，逐包只用剩余时间；编译另记。最终静态subselection在执行前按实际源码核，不能预填旧总子数或把skip算pass。

四新主及完整直接子字面：

**A：TestR37GameNodeArithmeticAndConsumerClosure（12）**

1. explicit_strategy_keys_and_legacy
2. selected_pair_delta_before_fallback
3. global_phase_and_sequence_span
4. ratio_f32_and_proof_false_hit
5. vector_mode0_and_mode1
6. hermite_bezier_slots_and_three_axes
7. empty_single_and_minus_one_compatibility
8. classic_pre2_and_mixed_common_pose
9. generated_ieee_nodes_groups_and_publication
10. fx_spawn_integrate_and_ribbon_ieee
11. policy_binding_clone_retry_and_warm_quotes
12. proof_cache_and_failed_candidate

**B：TestR37GameNodeArithmeticConsumersAndIEEE（6）**

1. ordinary_game_node_matrix_snapshot_and_ratio_proof
2. derived_and_mixed_node_domain_binding
3. ieee_snapshot_bounds_and_normal_are_not_author_inputs
4. pre2_ieee_depth_heap_quads_and_full_count
5. ribbon_ieee_ring_geometry_and_queue
6. old_flight_failed_candidate_and_warm_rebind

**C scene：TestR37SceneGameNodeDomainAndPhysicalIdentity（4）**

1. formal_game_classic_fx_and_shore
2. pure_fx_bidirectional_cache_views
3. logical_domain_and_shared_physical_identity
4. fresh_recovery_budget_and_rejected_source

**C app：TestR37HostGameNodePublicationAndRecovery（4）**

1. ordinary_pre2_and_mixed_real_publish
2. derived_time_and_minus_one_sequence
3. candidate_abort_pending_and_physical_rng
4. author_warm_cold_and_save_boundary

根已按源码函数声明核存在的20旧主全部保留，不再称建议集合：

| 包 | 精确旧main |
|---|---|
| mdx | TestR3ClassicDefinitionBinarySourceOwnership |
| mdx | TestR4ClassicKeyConsumerClosureAndTXANPresence |
| mdx | TestR13PRE2SharedTransformAndShoreWorldNativeLeaf |
| mdx | TestR16PRE2PublicationNodeAuthorityAndLegacyPath |
| mdx | TestR16ClassicPublicationKeyDoesNotRetainAndNilBehavior |
| render | TestR3RendererBoundsNormalBranchesAndSingular |
| render | TestR3RendererBoundsConservativeAnimatedGroups |
| render | TestR4RendererSnapshotDependenciesAndRuntimeIdentity |
| render | TestR4RendererSnapshotValidationAndAtomicFailure |
| render | TestR13PRE2LocalDepthHeapAndCommonQueue |
| render | TestR13PRE2XYQuadAndZeroStageReference |
| render | TestR16RibbonWorldStripWORDAndConstantColor |
| render | TestR16RibbonFlightsCompletionAndWarmRecovery |
| render | TestR36LocalScalarHistoryFrameConsumersAndRecovery |
| sceneimport | TestR30SceneImportSourceVersionConsumersAndRecovery |
| sceneimport | TestR34SceneImportScalarStrategyAndIdentity |
| app | TestR29EffectsMaterialDomainCrossSourceAndWarmRecovery |
| app | TestR34HostScalarOwnershipAndRecovery |
| app | TestR36HostLocalScalarHistory |
| app | TestR3ControllerPlaybackNoopAndControlFingerprint |

各main／直接子／包的exit、pass／fail／skip和原始DATA RACE须按实际计数；不跑整仓／FW、R16百主或旧GPU矩阵。generated IEEE从合法finite键触发，不手填NaN snapshot或用被测Sampler生成expected。PRE2多emitter后部预算失败必须覆盖bound的必要触发；新core布局和同Body／proof false-hit、三链实际消费、外部负例、旧flight／失败／暖恢复及物理抽数均按实际门核。

## 9．唯一GPU与最小真实公开链

唯一`TestR37GameNodeArithmeticGPU`，1主0子、512²、1scene／1copy／1PNG，执行180s、编译另记；最多6个9×9 patch即486点，位置／数量／RGBA由A运行前独立冻结，NativePixelGold=false。有限见证优先已交独立算式：local keys0／33554435、KGTR.x=+2^25／−2^25；Frame16777217为+4，下一帧为0，旧两次0。真实proof不能等价。另以实际发布／spawn／ring产生全部被引用顶点均坏的GEOS／PRE2／RIBB draw及相邻有限控制，核完整queue／run／pool／ring／WORD／上传bits和安全无覆盖；不拿图片证明混合triangle整裁。

产品HTTP／MCP沿现队列和已有playback／camera／Ready／Receipt／capture，0新DTO、endpoint或控制。公开JSON只见原时间／计数／digest／scalar uint32 bits，内生NodeWorld／粒子／环点／group矩阵不裸float投影；CPU／GPU直接核实际域／矩阵，HTTP不能冒观察了未有出口。B GPU receipt含NaN矩阵时转bits／分类，不marshal裸NaN。

有限产品见证采用独立候选local键−2e9／+2e9：同den与两目标Frame，Game分别−256／0、旧两次0。两个已有普通逻辑对象各真正seek一个合法目标，在同一次paused frame形成可区分位置；原DOO／WORLD／8作者保持，不放宽输入或扩大查询范围。A冻结真实raw、成员、全部正文、旧新算式、投影安全边距和图像控点，B／C不从got回填。具体新成员数按实际源方案冻结，不把旧24成员数预填为本轮事实。

固定公开预算：主流程1／900s＋冷流程1／600s，均是各流程总门，单wait只使用剩余时间；产品PNG2（每进程1）、主Save1、独立全成员audit1、同EXE新PID1、StrictStop2。完整height四态289×7、4096WPM／P1、后继M／Scope、Undo／Redo、实际作者与局部派生、同Doc新Scene暖恢复均保持。主暖图＋Save1后独立W3E／WPM／DOO及所有未写成员全文审计，再主严格Stop；新PID读保存副本、重新真正seek同两目标、cold Save0和第二图，再冷严格Stop。无新增自然loop前置，旧R36 local历史仍由固定旧主保回归。

真正seek若同帧noop，沿现合法中间帧再回目标；不新增seek语义或种子控制。三链内部特殊值要在实际产品中继续Ready和完成新帧，图片不承担原Game NaN光栅／payload结论。capture前后观察包围同Doc／revision／simulation／scene的新Receipt／Present；不冒跨Doc全部Time相同、DTO恰同SampleSerial或观测唯一F0。

## 10．直接复用成本、来源保护与检查点

复用[R36根HTTP入口](../tmp/r36-local-scalar-cursor-20261028/root/run-http-r0.ps1)、[C五工具主驱动](../tmp/r36-local-scalar-cursor-20261028/c/http-r0/run.py)及[A四侧车](../tmp/r36-local-scalar-cursor-20261028/a/input-r0/README.md)，只新本轮槽。R36 helper曾漏改内部compile root，修复事实保原；本轮必须同时核两helper内部根及launch／stop所有实际消费者，按写后真实大小／PS Int64 ticks冻结，不伪造mtime或仅凭复制byte-equal判适用。

R36旧实测仅作成本依据，不当R37预计／通过：CPU编译合计8.5925204s／执行5.2586484s，race55.5492339s／11.8497687s，唯一GPU3.0446494s／3.0233677s。来源是[CPU](../tmp/r36-local-scalar-cursor-20261028/b/runs/r36-cpu-r0/summary.json)、[race](../tmp/r36-local-scalar-cursor-20261028/b/runs/r36-race-r0/summary.json)、[GPU](../tmp/r36-local-scalar-cursor-20261028/b/runs/r36-gpu-r0/summary.json)逐compile时间与executionBudget；GPU执行含进程／框架，不称纯硬件时间。未直接核定的HTTP耗时不填，沿短链适配，不建结果聚合／平行验证框架。

tmp本轮32MiB，根完整原始日志按明确例外；test.exe／go-work／EXE／PNG／Save副本统一bin/0.17.16新槽。收口仅按实际清单删除本轮test.exe及空work，保正式EXE、持久资源、PNG／receipt、输入工具、gold、保存副本、失败和旧轮次原件，不递归清理。

根整批授予后，先形成完整61路径源码／SPV、owner实现事实和独立CPU／GPU／HTTP输入期望，再串行源审保存完整实现检查点；不得未保存即功能运行。工具从PATH／明确配置发现，shader目标环境沿原工程；根隔离核实际Go与明确配置的64位C／CXX／windres target，不直接采用泛PATH首个gcc。实际Go／gofmt继承本轮任务TEST_TELEMETRY_DIR并前后核GOTELEMETRYDIR／off，具体可执行命令以实施授予和真实环境门为准。集中类型／CPU／fresh race／GPU／生产构建／公开链均记录真实命令、输入及结果；CLI／PE AMD64版本、复制字节、实际选源与SPV embed都核。

执行前具名冻结R34–R36计划／报告／gold／旧工具、R35已交原文快照及本轮三稿、根裁定和原地图；实际保护清单／path-size-ticks及前后字节核以根记录为准，不用旧成功替代新门。产品输入与测试／工具输入分域，不能只看HEAD或忽略dirty；后置文档保存不替代真实构建源，失败原件不回填通过。禁止配置内容／元信息／扫描、文件hash、第三方或原机／PE／IDA／客户端新取证；每次rg显式排除config.json，owner不Git／清理、不派生换模型，根串行Git不push／tag／改写历史。

本轮不证明原生cursor初值／clone／reset／非单调历史、完整Game时钟／F producer、全FP／NaN payload、原机配对像素、混合triangle整裁、GUI Close／device-loss、完整环境／PREM／附件／灯或KKWE编辑。M+18用户明确未交，不重复索取；雾连接和PREM等局部余项独立，不作全项目共同阻塞。


## 2026-10-29 整批实施授予附记

[正式计划根审](../tmp/r37-game-node-arithmetic-20261029/root/plan-review-r0.json)通过后，按[整批实施授予](../tmp/r37-game-node-arithmetic-20261029/root/implementation-grant-r0.json)开始61条白名单及本轮临时工具／独立expected施工。旧26975B正文保持；实际进度只见[当前状态](CONSTRUCTION-PLAN.md#当前状态)。owner仅在[实际工具环境](../tmp/r37-game-node-arithmetic-20261029/root/tool-environment-r0/summary.json)内核Go前后env与gofmt及PS／Python语法，B按授予生成／验证SPV，不编译、运行测试／产品／HTTP／GPU或生成实际地图。全部实现和事前gold交齐后停写，根源审串行保存后再集中验证；本附记不预填通过，R36实际clean7ff来源和旧证据不变。

## 2026-10-29 限定功能门与清理未闭附记

依据[根功能汇总](../tmp/r37-game-node-arithmetic-20261029/root/functional-acceptance-r0.json)及[本次维护授予](../tmp/r37-game-node-arithmetic-20261029/root/acceptance-docs-grant-r0.json)，本轮限定功能门通过；实际CPU／race、GPU／产品／HTTP与侧车来源、失败及独立期望修订分别见[0.17.16限定功能报告](ACCEPTANCE-0.17.16.md)，不改原合同或回填历史通过。[精确清理被自动审批拒绝](../tmp/r37-game-node-arithmetic-20261029/root/cleanup-blocked-r0.json)，执行未开始、0删除且不绕过，封口清理未闭，roundFullyClosed=false。原26975B审定前缀及实施附记逐字保持；当前状态只见[施工顶部](CONSTRUCTION-PLAN.md#当前状态)，完整目标仍active，KKWE未启动。
