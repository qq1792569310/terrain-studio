# R38：Game节点KGRT完整旋转核与消费闭环计划

本计划依据[根最终源审与裁定](../tmp/r38-game-node-rotation-20261029/root/design-review-r0.json)及[正式文档授予](../tmp/r38-game-node-rotation-20261029/root/formal-plan-grant-r0.json)，设计基线为20929d2e407e59c560e2b50a9f9cec422b4df730。A的[完整纯核稿](../tmp/r38-game-node-rotation-20261029/a/design-r0.md)、B的[消费者稿](../tmp/r38-game-node-rotation-20261029/b/render-design-r0.md)、C的[宿主稿](../tmp/r38-game-node-rotation-20261029/c/host-design-r0.md)保留形成时建议；根裁定覆盖其旧预算和C七子建议。本阶段只授权七份正式文档，不授权产品、测试、工具、gold或运行。版本拟0.17.17；真实产品、来源与进度只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)，不将旧R37通过迁移为本轮通过。

## 1. 完整范围与已交证据

同一个`ClassicNodeGameArithmetic=1`内补齐真实KGRT的已选键比例、mode0／1／2／3、两叶数学、三条节点消费者、SampleKey／publication proof及可信内部IEEE消费。没有新Domain、公开API、State、controller、clock、DTO或端点。旧Node0、TXAN、GEOA-RGB、scalar local／global及其它FX属性轨道保持各自合同；M+18冷初始化／clone／reset及非单调节点历史不纳入，不以排序、去重、单位四元数或幅值限制避开合法源。

[十件同字节交付冻结](../tmp/r38-game-node-rotation-20261029/root/received-freeze-r0.json)记录研究库6990a40d823f1b66a681050d93f180855b4806ec。两叶[54篇](../tmp/r38-game-node-rotation-20261029/root/received-r0/54-R38-KGRT旋转两函数.md)、[55篇](../tmp/r38-game-node-rotation-20261029/root/received-r0/55-R38续-KGRT旋转链收口.md)及[767B／121B完整正文与常数](../tmp/r38-game-node-rotation-20261029/root/received-r0/kgrt-quaternion-slerp-squad.txt)已收，不再请求；56—58及其附件按实际调用域消费，不照摘要标题改节点。

[实际消费者补冻结](../tmp/r38-game-node-rotation-20261029/root/consumer-freeze-r0.json)保留四件同字节副本，实际节点链有正面正文：[77B560](../tmp/r38-game-node-rotation-20261029/root/consumer-snapshot-r0/0x6F77B560.json)的code字段18—23、40—41行先identity，以node+32旋转轨道、每节点cache+12采样tuple及输出位置调用77AE30，有值才调1AAC70；[已封77AE30全文](../tmp/r38-game-node-rotation-20261029/root/consumer-snapshot-r0/z11_idecomp_6f760000.txt:4344)给单键复制、signed分母、den0令mode0／t0、mode1→883CA0、mode2→883FA0及其它多键mode保identity。源KGRT普通键20B、含切线键52B；已有parser／compile只按既定布局和finite资格复制，不因两键值相同而合并或归一。

56—58的D460→D180、record+0x1C／固定(.5,.5,0)的E4F0和C730、shared+56/+60／84B描述符／40B步进／48B目标的C4F0属于另一调用域，与现centered TXAN矩阵布局对照；它们不能替代实际节点装配主链的PIVT／父PIVT处理，不据“逐节点”标题添加0.5枢轴或照搬外循环。140B记录是shared+0x18下由currentSEQ byte+0x58选择的SEQS，不是GLBS记录；ctx[5]是global-sequence选择，不重建成“实例覆盖”生命周期。

三处现调用继续使用`classicMatrix16(classicQuaternion48(q))`。1AAC70的新公式摘要没有完整逐store ASM，故不重写现矩阵构造、落存、乘法次序或有限normal兼容政策。原生数学指令、兼容CRT调用约定、当前矩阵近似与实际GPU／产品图像分别承证，不称Game矩阵／MSVCR120末位、FP环境、NaN payload或原机配对像素已闭。

## 2. 不变接口与v2身份

```go
type ClassicNodeDomain uint8
const (
    ClassicNodeLegacy ClassicNodeDomain = iota
    ClassicNodeGameArithmetic
)

func CompileClassicGameNodeArithmetic(source []byte, options ClassicCompileOptions) (*ClassicDefinition, error)
func GameClassicNodeSourceKey(base LogicalSourceKey) LogicalSourceKey
```

已有`ClassicDefinitionInfo.NodeDomain`、`ModelAsset.NodeDomain`、`PRE2PublishInput.NodeDomain`、`ModelPoseInput.NodeDomain`及四种opaque只读投影的同名字段不新增、不改类型。入口仍组合Game源／材质／scalar／node；旧`CompileClassic`、`CompileClassicGame`、`CompileClassicGameScalar`保持Node0、原签名／键／ABI／Options。现`MatchesSource`签名和其外层实际域联合检查保持。

| 身份层 | 固定合同 |
|---|---|
| Node1 FullKey | `SHA256(UTF8("classic-game-node-arithmetic-definition-v2") ∥ 00 ∥ 01 ∥ scalarKey32)`，输出32B |
| 逻辑源N2(base) | `SHA256(UTF8("game-model-node-arithmetic-source-v2") ∥ 00 ∥ 01 ∥ base32)`，输出32B |
| C Game cache后缀 | `|scalar=game|node=game-arithmetic-v2` |
| GEOS／mixed | N2(S(M(L)))；canonical已含FullKey，Asset自然随完整语义改变 |
| 纯FX | canonical node0 payload仍存原legacy／gameOnly物理槽，Game只返回N2(L)／Node1逻辑view |
| 不变物理层 | raw SourceSHA、SharedKey、RuntimeSourceKey、PRE2／Ribbon DefinitionKey／ABI、prototype及构造Next15不按节点算法拆分 |

以上为产品身份协议，不是文件hash验证。Node0不重键。仅保已有L／M(L)／S(M(L))→当前N2(S(M(L)))及纯FX L→N2(L)具名关系；不登记N1↔N2别名，不递归剥壳或建立通用传递alias。GEOS token授信仍核真实RuntimeSourceKey、SharedKey、完整目录与纹理；同Node1不等于同语义或同来源。catalog／sample／snapshot已含完整定义键、SourceKey和真实bits，不机械升级第三套格式tag。

Game版本／LITE／format资格仍在借纯FX槽前执行。`classic_resources.go`末段在definition=nil时先把最终cacheKey重定向到legacy／gameOnly，再存canonical；连续Game仍经view返回。不得重引已撤回的“第二次exact hit退回node0”判断或加假设性防御，不产生N2(N2(L))。逻辑view按{Asset,Source}登记；`sameModelDefinitions`保物理定义比较，不加实例域令共享pureFX互拒。

## 3. 完整旋转算法

所有下述`F(...)`表示对应原SSE／store边界显式落float32，操作数次序保持；不能借交换律、融合或double连算删除落点。sin／sqrt／atan2按原输入promote与返回store分层，不要求MSVCR120所有输入逐bit等同。

### 3.1 选键、ratio与四mode

复用已准入V3 `selectedPair`及R37 `nodePair`：不新增cursor／排序／去重／范围拒绝。保fallback改left前的delta、原window／right回绕／低8位索引；signed32 den=wrapped(B.Frame−A.Frame)，负时仅加一次有效当前SEQS End−Start，GLBS仍只供现选点相位。delta／den分别转f32再除；Sequence=-1保原period兼容，不虚构当前SEQS。

| 条件 | KGRT结果 |
|---|---|
| nil／compiled空／空window | caller identity `{0,0,0,1}` |
| 单键／mode0 | 原样复制A.Value，非unit合法finite值不归一 |
| 多键den0 | 同时mode0／t0，复制A，不继续原mode |
| 多键mode1 | 下述883CA0完整核 |
| 多键mode2 | 下述883FA0的三次完整核 |
| 其它合法多键mode3 | 不写，保caller先置identity；不拒绝、不保上一帧 |

这与KGTR／KGSC不同：vec3的mode2／3继续各自Horner及`(((A.Value*b0+A.Out*b1)+B.In*b2)+B.Value*b3)`，而KGRT mode2为SQUAD、mode3为identity。不能拿vec3替四元数，亦不改变TXAN自己的rotation／pair。

### 3.2 883CA0：signed阈值、nlerp与slerp

ABI为dst=ECX、A=EDX、x=[ebp+8]、B=[ebp+0xC]、ret8，末尾写全16B或早退拷A。常数为1=`3f800000`、threshold=`3f666666`、−1=`bf800000`、符号位`80000000`、double绝对值掩码`7fffffffffffffff`、epsilon=`35000000`、2=`40000000`。

1. dot乘项保`B[i]*A[i]`；原先算B.y*A.y、B.x*A.x，按`((p.x+p.y)+p.z)+p.w`逐F累加。先对**signed dot**与threshold做COMISS／JB：ordered且dot≥threshold走nlerp，unordered进入slerp。不能先abs／flip再选分支，−.95与+.95路径不同。
2. nlerp先算各分量`F(B*x)`，再`s=F(1−x)`及`F(A*s)`，各分量`F(left+right)`。length²按`F(F(F(c.y²+c.x²)+c.z²)+c.w²)`；每个平方也F。promote double调sqrt，返回F；`inv=F(1/root)`，输出`F(c[i]*inv)`。不能省略归一化。
3. slerp仅ordered dot<0时翻dot符号位、令sign=−1；COMISS／JBE的unordered跳过翻转。`d2=F(dotAbs*dotAbs)`、`rad=F(1−d2)`；按原promote double清符号、回F、再promote调sqrt，回F得到S。保`sqrt(abs(1−dot²))`，不clamp，不换acos。
4. 仅ordered abs(S)<epsilon直接copy A；unordered按原JBE继续常规分支。先fld S再fld dotAbs；按下节兼容ABI，`theta=F(atan2(double(S),double(dotAbs)))`。
5. `invS=F(1/S)`、`s=F(1−x)`；第一角`F(s*theta)`，sin的double返回先F，再`F(sin*invS)`得wA。第二角严格`F(theta*x)`，sin返回先F、再乘invS落F、再乘sign落F得wB。输出保B*wB先积、A*wA后积，最终各分量`F(left+right)`；没有输入归一化、额外finite拒绝或slerp末尾统一归一化。

`_CIatan2`的参数解释按[已封CRT源审](../tmp/r38-game-node-rotation-20261029/root/ciatan2-source-review-r0.json)：微软官文只确认x86专用调用约定；第一C参数ST1、第二ST0由Wine `CREATE_FPU_FUNC2`公开兼容实现支持，结合原fld次序推断此处为atan2(S,absDot)。这不是微软官文给出的ST映射，也只是公开兼容约定推断，不替代原机MSVCR120 libm末位／FP控制字／NaN载荷证据；本轮不新PE／CRT取证。

### 3.3 883FA0：mode2切线与权重

ECX输出、EDX=A.Value，栈依次x、A.OutTan、B.InTan、B.Value，ret0x10。先`tmpTan=S(A.Out,B.In,x)`，再`tmpValue=S(A.Value,B.Value,x)`；`s=F(1−x)`、`twoX=F(x*2)`、`w=F(s*twoX)`，最后`S(tmpValue,tmpTan,w)`。保原raw到compiled In／Out实际槽，不能按课本改序或用double的`2*x*(1-x)`连算。回写按值栈参数x不是改变源轨道或实例历史。

## 4. SampleKey、publication proof和精度边界

私有新增用途`classicSampleNodeRotation`，与现TXAN `classicSampleRotation`分开。节点vec3／rotation且Node1才走nodePair；每处只执行一次对应实际域pair，不能先旧pair再覆盖。Equivalent／presence、四分量Value／In／Out、mode3 identity和publication proof的用途／维数同步。保现`ClassicSampleKey.definition`依赖，不借本批删指针；Scalar／Publication新增借用引用仍按既有规则清除。

独立合法反例keys0／33554435、A=(1,0,0,1)、B=(0,1,0,1)、query16777217／16777218：新ratio为`3efffffe`／`3f000000`，旧两次为`3f000000`；独立逐F核q分别为`[3ed105ed,3ed105e9,00000000,3f5105eb]`和`[3ed105eb,3ed105eb,00000000,3f5105eb]`。正式oracle实施前另冻，不能由Sampler生成expected；该输入须在Sample与Key／proof同时区分，防真实新姿态被旧ratio误合。

三处caller仍用`classicQuaternion48`准备旋转矩阵，不改为prepared=nil的另一近似；不据1AAC70摘要重写矩阵store／normal。有限qZ正例与有限keys生成NaN的分类可独立冻结；跨CRT超越函数末位不冒全域逐bit，NaN分类不升级为原机payload gold。宿主实际产物bits必须在publication／snapshot／upload／旧packet中不变，不统一NaN为固定值。

## 5. 三消费者、内部IEEE与现生命周期

普通Classic、独立PRE2、共同Ribbon的真实KGRT位置分别是`classic_sample.go`、`pre2_sample.go`、`ribbon_pose.go`。只在这三个私有核心入口，从已编译finite源实际选择的Node1执行新核；共同publication仍一次pose，GEOS与PRE2／RIBB消费同不可变矩阵，不另Sample／推进时间或随机。

私有变换处对内部KGRT q及其prepared matrix开放必要IEEE；公开`NativeNodeTransform`继续Legacy严格薄入口，source、外部quaternion、WORLD、Camera、pivot／parentPivot、root资格不放宽，不添加caller bool或公网证明输入。FX私有domain／bound首目录／cache写前绑定及半候选不能换域的R37合同保持。

B后级已有真实域／source／FullKey／frame／opaque绑定、内部snapshot palette与完整upload、unknown bounds、必要内部normal、PRE2 NodeWorld／Position／Velocity／SortCenter及RIBB Position通路。有限组singular／inverse落f32溢出→zero-normal兼容不改；仅可信内部组自身非finite才走IEEE normal。bounds三值仍empty=(false,false)、finite=(true,false)、unknown=(true,true)，unknown先保守visible，不冒AABB或整GEOS隐藏。Age／UV／slot／WORD／完整heap／queue／lease门保持。

现model／pre2／ribbon vertex shader只把该非finite位置／clip顶点放到固定(0,0,2,1)，保有限顶点、原index、draw、digest及全物理槽，不新GS／primitive mask，不保证混合triangle整裁。本轮B没有shader／SPV改动；构建仍核实际embed源，不以旧构建冒新EXE输入。有限FX纯叶保原扩展精度big.Float，仅真实内部特殊值沿现原序float64 IEEE支路，不重复副作用或统一NaN。

## 6. 宿主资源、作者、恢复与报价

C正式ordinary／shore producer继续同两参入口；pureFX只返回逻辑view。Asset／Source目录决定域，不从physical modelGPU最后登记值猜策略。原clock、R34 scalar State／preF、R36 local hint、普通defaultSequence、岸浪construct／clone后一次Stand、FIFO／Next15和水增量保持。

宿主仍在既有逻辑接纳点一次commit system／objects／chunks／snapshot／bundle；之前失败保旧根／RNG，之后B失败保接纳bundle。pending或同Doc新Scene只pose=false／Freeze重封新attempt，不能重新Advance／Publish／PrepareScalar／Stand。warm fresh资源按v2 FullKey／N2及既有完整catalog／slot／NodeDomain核对，不迁移旧N1pose；新Doc／同EXE新PID冷装配，不搬旧实例资格。旧flight、retired emitter／ring及cold资源按真实lease／引用完成边界退休，不新增节点历史或保存writer。

没有新持久布局／数组／目录／State，Quote／Visitor仍按现真实分配和共享typed／纹理／prototype去重；两逻辑view真实元数据不得漏账，同域warm不重计。采样选点成本沿现边界，旋转mode2最多三次常数叶，与原结构相同；不增加无界cache或隐藏工作区。若实施出现新实分配／结构或跨白名单缺口，先交根核报价／授权，不用“常数”口述免计。

## 7. 精确候选跟踪写集与临时工具

完整实施候选共26件＝A10＋B5＋C4＋文档7；当前只有文档7获授。生产14件、测试5件、文档7件，不外借白名单。逐owner如下：

**A（10件）**

- `internal/war3/mdx/classic_definition_types.go`
- `internal/war3/mdx/classic_definition.go`
- `internal/war3/mdx/classic_node_rotation.go`
- `internal/war3/mdx/classic_sample.go`
- `internal/war3/mdx/pre2_sample.go`
- `internal/war3/mdx/ribbon_pose.go`
- `internal/war3/mdx/classic_sample_key.go`
- `internal/war3/mdx/classic_publication.go`
- `internal/war3/mdx/native_node_transform.go`
- `internal/war3/mdx/classic_node_rotation_r38_test.go`

**B（5件）**

- `internal/render/model_classic.go`
- `scripts/build.ps1`
- `build/windows/version.rc`
- `internal/render/model_node_rotation_r38_test.go`
- `internal/render/model_node_rotation_r38_gpu_test.go`

**C（4件）**

- `internal/sceneimport/classic_resources.go`
- `internal/app/types.go`
- `internal/sceneimport/node_rotation_r38_test.go`
- `internal/app/node_rotation_r38_test.go`

**文档（7件，当前唯一跟踪写入授权）**

- `docs/R38-GAME-NODE-ROTATION-PLAN.md`
- `docs/INTERFACES.md`
- `docs/RENDER-BEHAVIOR.md`
- `docs/EDIT-SAVE-DEPENDENCIES.md`
- `docs/CONSTRUCTION-PLAN.md`
- `docs/NATIVE-EVIDENCE-REQUEST-R17.md`
- `docs/R17-EXISTING-EVIDENCE-INTAKE.md`

本轮临时工具只能在获整批实施授权后创建：A复用R37 `input-r0/{main.go,authors.go,archive.go,save.go,README.md}`及独立CPU／GPU／HTTP expected；B复用最终`run-related-r1.ps1`／`selection-r1.json`为本轮r0；C复用五件`http-r0/{run.py,launch-http.ps1,stop-http.ps1,process-identity.ps1,clock-window.ps1}`；根复用run-http wrapper和已有源守卫。全部新R38槽、0.17.17／真实来源门，旧R37工具／gold／失败／报告不覆盖。helper两个compile root及写后真实bytes／Int64 ticks必须换轮再绑定，不能沿用旧字面或假造mtime。根后续实际核工具／Go环境，owner不从设计授予自行运行。

## 8. 固定CPU／race集合

四包类型／compile；CPU与fresh race同一33主107直接子＝原24主84子＋5个直接受影响旧mdx主3子＋4新主20子。旧29主87子、新4主20子；A12／B4／C2＋2，C原稿7子已撤。逐包预期为mdx12主39子、render11主33子、sceneimport4主17子、app6主18子。执行前按实际源码静态核最终subselection，不靠旧结果预填PASS或将skip计通过。

**`./internal/war3/mdx`（12主）**

```text
TestR3ClassicDefinitionBinarySourceOwnership
TestR4ClassicKeyConsumerClosureAndTXANPresence
TestR13PRE2SharedTransformAndShoreWorldNativeLeaf
TestR16PRE2PublicationNodeAuthorityAndLegacyPath
TestR16ClassicPublicationKeyDoesNotRetainAndNilBehavior
TestR37GameNodeArithmeticAndConsumerClosure
TestR3ClassicRotationCallerDefaultsAndExistingReference
TestR3ClassicTextureMatrixNonUnitQuaternionReference
TestR3ClassicTextureMatrixType3CallerIdentityAndDefaults
TestR4ClassicKeyLocalGlobalAndQuaternionModes
TestR16RibbonMixedPublicationSharesPoseAndInterleavedPRE2
TestR38GameNodeRotationArithmeticAndClosure
```

**`./internal/render`（11主）**

```text
TestR3RendererBoundsNormalBranchesAndSingular
TestR3RendererBoundsConservativeAnimatedGroups
TestR4RendererSnapshotDependenciesAndRuntimeIdentity
TestR4RendererSnapshotValidationAndAtomicFailure
TestR13PRE2LocalDepthHeapAndCommonQueue
TestR13PRE2XYQuadAndZeroStageReference
TestR16RibbonWorldStripWORDAndConstantColor
TestR16RibbonFlightsCompletionAndWarmRecovery
TestR36LocalScalarHistoryFrameConsumersAndRecovery
TestR37GameNodeArithmeticConsumersAndIEEE
TestR38GameNodeRotationConsumersAndIdentity
```

**`./internal/sceneimport`（4主）**

```text
TestR30SceneImportSourceVersionConsumersAndRecovery
TestR34SceneImportScalarStrategyAndIdentity
TestR37SceneGameNodeDomainAndPhysicalIdentity
TestR38SceneGameNodeRotationIdentity
```

**`./internal/app`（6主）**

```text
TestR29EffectsMaterialDomainCrossSourceAndWarmRecovery
TestR34HostScalarOwnershipAndRecovery
TestR36HostLocalScalarHistory
TestR3ControllerPlaybackNoopAndControlFingerprint
TestR37HostGameNodePublicationAndRecovery
TestR38HostGameNodeRotationLifecycle
```


新增主的直接子字面固定如下：

**`TestR38GameNodeRotationArithmeticAndClosure`（12）**

```text
api_domain_identity_and_finite_source
nil_empty_single_and_mode0
local_ratio_zero_den_and_wrap
global_seq_span_and_minus_one
signed_threshold_and_nlerp
negative_dot_abs_radicand_and_epsilon
slerp_stores_and_generated_ieee
squad_tangent_order_and_weight
mode3_identity_and_txan_isolation
sample_key_and_publication_proof
classic_pre2_and_shared_pose
ieee_fx_transactions_and_recovery
```

**`TestR38GameNodeRotationConsumersAndIdentity`（4）**

```text
ordinary_rotation_matrix_bounds_normal_and_upload
rotation_publication_and_fx_ieee_closure
rotation_fullkey_source_alias_and_warm_rebind
rotation_failed_candidate_keeps_old_flight
```

**`TestR38SceneGameNodeRotationIdentity`（2）**

```text
formal_sources_and_v2_cache_views
old_semantic_keys_and_fresh_recovery
```

**`TestR38HostGameNodeRotationLifecycle`（2）**

```text
ordinary_pre2_and_mixed_real_rotation_publish
author_warm_cold_and_save_boundary
```


C Host第二子只集中核新q经作者更新／暖恢复后同来源新矩阵及冷建边界，真实Save由HTTP承证。原预算失败、pending、Stand／seq−1、RNG与完整事务已有选中R37／R36／R34旧主，不为本轮再造新组。

CPU全部四包实际执行总预算180s、race600s，逐包只用剩余时间；类型／编译另记。须按main／直接子／包原始exit／pass／fail／skip及DATA RACE核计，零skip且所有所选通过才能过本门。不跑整仓／FW或无关旧GPU矩阵。复用[R37 CPU真实5.9589145s](../tmp/r37-game-node-arithmetic-20261029/b/runs/r37-cpu-r2/summary.json)和[race16.6532209s](../tmp/r37-game-node-arithmetic-20261029/b/runs/r37-race-r0/summary.json)的定向工具，直接扩固定集合比新增结果聚合／历史等价工具便宜；这些耗时保旧来源，不预测本轮耗时。

## 9. 唯一GPU与事前oracle

唯一`TestR38GameNodeRotationGPU`，1主0子、512²、1scene／1imagecopy／1PNG，执行180s、编译另记。预计5个9×9 patch共405点，硬上限486点；不重跑旧GPU主。复用R37最终正确observer、UV和native packet链，仍核同sample的真实上传／身份、完成／Present／capture，不重演把完整FX目录索引当GEOS的已修harness错误。

两源四对象：有限qZ算术差、第二有限控制、坏draw相邻有限控制，以及真实KGRT-Max mixed。沿两RIBB层的独立静态计数为4ground＋4GEOS＋1PRE2＋2RIBB＝11runs；不能把alpha0层当不存在或一strip只计一run。raw／World／Time／矩阵或特殊类别、采样器／UV、全部run／pool／ring物理slot／WORD、storage和每点RGBA均由A实施前独立freeze，B按实际冷定义核全层结构，不从got回填。控制区须区分新qZ与旧非unit矩阵，排除其它draw覆盖并给边距。

坏源A=(MaxF32,MaxF32,0,0)、B=(MaxF32,−MaxF32,0,0)，合法finite双键的dot为+Inf+(−Inf)→NaN，经COMISS unordered进入slerp，生成内部q／矩阵特殊值；不借旧KGSC溢出冒本轮覆盖。真实发布先Speed0+1ms激活，再实际Step和后续500ms产生非零PRE2／RIBB，不手清flags或用live0假样本；公共controller global从PreviewGlobalElapsedMS读，ClassicInput.Time.Global仍按其实际0，不能回填900。坏GEOS保unknown而非empty，真实非空FX保全部被引用坏顶点和未引用物理槽，有限邻居仍可见。只冻结NaN分类及实际bits传输，不冻结原机payload；receipt不用裸NaN JSON。NativePixelGold=false，不用图像证明混合primitive整裁或原机末位。

## 10. 正式HTTP维护、保存与冷开

保持0新DTO／控制。A在原R16地图上保18原正文、8作者及DOO全文，仍5新增成员槽／25总／23正文／2内部；两ordinary新增raw为R006 mixed和R008 plain，SEQ[0,2000]、keys[0,1000]、mode1、同qZ=(0,0,1,1)，alpha1固定可见，正式Frame500／paused。ReadyShore使用同非step窗口的KGRT-Max mixed，保合法父链／MATS／GEOS／PRE2／RIBB，内部非finite来自KGRT，不预言水phase／真实进程随机。精确raw长度／成员路径及期望在任何功能运行前由A独立freeze；当前尚无正式本轮gold或新通过。

复用现Handle／Asset／Sequence控制先不同中间Frame再真seek500，public GlobalElapsedMS900沿原合同；不得机械沿R37 16777217／18／大平移字面、R36自然loop或暖冷值不同断言。只用现source／Time／Ready／Scalar冻结头／Receipt／capture证明实际正式产品接线，矩阵bits由CPU／GPU另证；不声称HTTP有矩阵／域readout、所有Time相同、DTO同SampleSerial或原Game配对像素。

总预算主1／900s、冷1／600s；单wait上限180s且只用全流程剩余时间，不每次重置总门。主流程完整冷／after／Undo／Redo四态289×7、P1／4096WPM、后继M／Scope、作者和真实派生→同Doc新Scene暖恢复→完成／Present新PNG1→Save1。A独立audit-save覆盖25全成员、W3E／WPM唯一实际Changed、逻辑Written独立核、DOO／8作者及所有未写成员全文不变→主StrictStop。再同EXE新PID／新FILETIME／新session打开saved、真seek同目标→cold Save0／PNG1→StrictStop。固定Save1、audit1、新PID1、产品PNG2、Stop2，不扩GUI或要求Game具有V3 Undo／Save机制。

跨Doc来源允许差异按原32字段具名规则并逐Doc实核Handle／Asset／Source；任何新增例外须在输入freeze前有来源依据，不能由got放宽。捕获尺寸用实际IHDR／Receipt／服务尺寸相符，不把窗口客户区假设当产品尺寸。进程工具仍强核EXE版本／真实build来源、PID／创建时间／OS-session／service-session，不暴露token，不扩大停止范围。

## 11. 源保护、执行与收口

完整实现由根源审并独立保存后，集中按同源门执行类型／CPU／fresh race／唯一GPU／实际生产构建／HTTP主冷／独立保存审计。工具、测试、维护与生产输入分账；后置维护提交不替代实际构建来源，未变产品不因文档变化重跑。所有命令、真实选源／当时dirty、工具版本／TEST_TELEMETRY_DIR及actual go env off、计数和失败原件保全；不将编译、静态合同或旧功能当本轮新功能通过。

tmp本轮32MiB；encoded raw／gold／日志和必要临时工具放本轮tmp，EXE／test.exe／PNG／saved按bin/0.17.17版本槽。当前阶段不Go／gofmt／编译／测试／产品／HTTP／GPU，不准备或执行侧车／工具，不配置read／stat／scan或文件hash，rg显式排除config.json。仍用原Sol／max，不派生或换模型；不改第三方或外部原文。owner不Git，根串行保存且不push／tag／改写历史。

R37清理被自动审批拒绝，26test EXE／688661928B及空目录范围保留、0删除，禁止重试／绕过，不将其冒作已闭。本轮清理只有后续精确授权才可另行审定，不删除任何计划／报告引用原件。完整1:1仍active，先War3真实渲染后KKWE编辑；M18未交不重问、其它Game域独立继续，不把此局部范围说成全目标完成或共同blocked。

## 2026-10-29限定验收附记

原25695B完整前缀保持形成时合同与预算。本轮真实来源、执行命令／结果、首夹具与工具层纠正、公开维护／保存冷开和精确清理按[0.17.17限定验收报告](ACCEPTANCE-0.17.17.md)记录，不回填原计划或旧失败。本附记不增加API／状态／算法范围，也不把CRT兼容推断、现矩阵近似、NaN分类与安全位置消费升级为原机逐位／配对像素证明。动态阶段仍只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。
