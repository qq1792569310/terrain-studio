# R31：Game普通GEOS外观量化计划

2026-10-28。依据[根规划授予](../tmp/r31-native-appearance-20261028/root/planning-grant-r0.json)形成，计划以R30验收检查点`82ad67fdec7074a8d12333f2398a1e0d35e2893a`为基线；实际0.17.10产品构建来源仍为干净`90d012a31a21961b5abe8a1f2e9e4b6f94d24c00`，见[0.17.10报告](ACCEPTANCE-0.17.10.md)。实施授予及验证状态只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。本计划限定Game普通GEOS外观，完整War3 1.27渲染及后续KKWE真实编辑均未完成。

## 问题与边界

已交Game 1.27普通GEOS路径对外观值按`mulss`／`addss`逐操作保float32结果；[Game外部opacity指令](../../../war3dll/work15_model_format_engine/geoa_evidence/external-alpha-set-disasm.json#L163)的`CVTDQ2PS → DIVSS 255 → store`及[后续乘加／落存](../../../war3dll/work15_model_format_engine/geoa_evidence/external-alpha-set-disasm.json#L278)也已由根复核。既有[KKWE x87连算](../tmp/r3-20261023/b-research/material-final-query-r0.txt#L908)近似与它不同。本计划形成时的[`ClassicSampler.Sample`](../internal/war3/mdx/classic_sample.go#L86)对所有材质域共用Legacy的`classicPackUnit`／`classicPackAlpha`：中间用float64连算，最后才转float32。合法float32 `0x3c808040`（约0.01568615436553955）在实例Opacity255时，Game逐操作结果为字节4，既有Legacy近似为3；[独立算术记录](../tmp/r31-render-review-20261028/a/appearance-arithmetic-r0.json)保每一步位型，未调用产品或GPU。现有[真实模型层](../internal/render/model_material.go#L69)再独立做整数GEOA×层alpha组合，`model.frag` 的[AlphaRef整数门](../internal/render/assets/model.frag#L21)令3丢弃、4通过；此差异能影响可见面，不只是日志或近似值。

[A的原生与当前消费者审计](../tmp/r31-render-review-20261028/a/candidate-review-r0.md)给出独立代码链：静态`0x6F13B660`分别打包GEOA RGB／alpha，动态`0x6F77B710`和`0x6F77B7A0`保动态clamp后各自逐float32；`0x6F13C890`和`0x6F77C440`分别给静态／动态层alpha出byte，之后才在[`0x6F137BD0`](../../../war3dll/work15_model_format_engine/culling_evidence/model-combined-color.json#L24)做既有整数合色。不能拿GEOA与层raw的浮点乘积一次量化替代两个byte；例如raw `0.05`／`0.25`分别为12／63，原整数合成为2，而提前浮点合并会不同。

只在既有`ClassicMaterialGameD3D9`定义域改变**普通GEOS**外观结果：静态／动态GEOA RGB、静态／动态GEOA alpha与实例opacity，以及静态／动态KMTA层字节均按已证Game逐步float32路径处理。Legacy维持现有公式及行为；这里称其x87近似，不声称所有x87位级差异均已复刻。材质域与R30 `gameSource`／VERS、共同ClassicTarget互相独立，不新增Target／Domain／Info、CompilerABI或HTTP／MCP DTO；不能把源版本或Game源资格当数值开关。普通导入当前已显式使用Game材质域；旧岸浪Legacy、DNC、专用TerrainSource和纯PRE2／RIBB不因本批扩域。

`RawAlpha`／非有限检查、静态值资格、动态值原clamp、轨道插值／GLBS、节点TRS、共同`ModelPublication`及效果随机状态保持；GEOA的实例opacity与每层KMTA各自量化后仍交给现有整数层色组合，不在float域提前相乘。原队列／可见资格、AlphaRef、shader及纹理保持；同源FullKey分域、SharedKey共同动画身份、物理RuntimeSourceKey和联合守卫不变，同Doc恢复不得重抽效果或错借旧域。不得将逐f32写成简单floor／round或重排等价的乘法。

Game单位区间`x`的位语义为 `uint8(bits(f32(f32(x*255)+512))>>14)`；GEOA alpha先按已证实例opacity因子相乘并保存float32，再走这一打包。此公式只描述经过原资格／动态clamp的输入，不替代解析、轨道或其他错误门。对于反例，`f32(x*255)`为位型`0x407fff80`，再加512得到`0x44010000`→4；旧连算最终为`0x4400ffff`→3。0、1及临界侧均以事前字面预期覆盖，不能从被测实现取得expected。实例opacity先以`f32(f32(opacityByte)/f32(255))`存储，再以`f32(rawAlpha*opacity)`存储并逐步乘255／加512；Game的除法不得改为乘近似倒数。Legacy保持原`0x3b808081`乘法和连算。[根独立复核](../tmp/r31-native-appearance-20261028/root/numeric-recheck-r0.json)另给`raw=0x3f010200`、opacity=127时Game 63／Legacy 64，明确两者都可能是较大值，不将改变简化为总是加一。每个实值边界须阻止编译器融合或重排。

## 拟定写集与分工

[根补充裁定](../tmp/r31-native-appearance-20261028/root/planning-decision-r1.json)确定A两路径且不为凑数字改无必要类型；以下**13个跟踪路径**已由[根实施授予](../tmp/r31-native-appearance-20261028/root/implementation-grant-r0.json)限定；进度只见唯一当前表：

| owner | 路径 | 责任 |
|---|---|---|
| A | `internal/war3/mdx/classic_sample.go`；新`internal/war3/mdx/classic_appearance_r31_test.go` | 既有材质域选择Game逐f32与Legacy近似；独立字面纯核验证 |
| B | 新`internal/render/model_appearance_r31_test.go`、新`internal/render/renderer_r31_gpu_test.go`、`scripts/build.ps1`、`build/windows/version.rc` | 实际packet／快照及唯一GPU验证；构建脚本与Windows资源同步0.17.11；不改renderer生产或shader |
| C | 新`internal/sceneimport/appearance_r31_test.go`、`internal/app/types.go` | 真实loader／正式Prepare和同Doc恢复验证；版本常量0.17.11 |
| C维护 | `docs/R31-NATIVE-APPEARANCE-PLAN.md`、`docs/CONSTRUCTION-PLAN.md`、`docs/INTERFACES.md`、`docs/RENDER-BEHAVIOR.md`、`README.md` | 本合同、唯一状态及必要入口；正式验收报告另行授予 |

不改`classic_definition_types.go`：现有`Info.MaterialDomain`已足够；不改`ClassicCompileOptions`、资源producer或公开协议。外观纯算术不新增定义／快照字段、持久目录或buffer，沿原quote／计费与资源生命周期，有限测试仍核旧预算和失败回滚。临时输入、独立expected、runner与HTTP侧车在各owner本轮`tmp/`新槽，不能成为跟踪产品文件。完整实现经独立源审与根保存实施检查点后，再集中运行验证；测试失败收齐定位并在原白名单修复，不预填后续提交号或通过。

## 定向CPU／race与真实producer

A新主 `TestR31ClassicGameAppearanceQuantization` 的十个直接子为 `legacy_default_and_explicit_domain`、`same_source_domain_identity`、`static_geoa_rgb_alpha`、`dynamic_geoa_rgb_alpha`、`static_layer_alpha`、`dynamic_layer_alpha`、`opacity_division_and_stores`、`defaults_and_visibility`、`finite_and_dynamic_clamp`、`publication_and_sample_key`。分别核默认／显式Legacy、同源两域身份、静动RGB／GEOA alpha／KMTA、opacity及每次float32存储、默认／可见门、非有限／动态clamp和共同publication／采样键。A事前金值源于既有原生指令与独立字面算术，不从`got`推算。

B新主 `TestR31GameGeosetAppearanceConsumersAndRecovery` 对真实`Renderer.Prepare`／packet和快照做四个直接子：`ordinary_static_dynamic_packet`、`opacity_lut_and_snapshot_reuse`、`mixed_publication_and_domains`、`old_packet_and_warm_recovery`。检查实际push里GEOA及层字节、原实例LUT与整数结合、不同opacity与缓存等价、共同效果publication、旧flight冻结及暖恢复；不以手调纯helper代替实际生产者。

C新主 `TestR31SceneImportGameAppearanceDomainsAndRecovery` 的两个直接子为 `same_source_loader_domain_and_cache` 与 `formal_prepare_and_same_doc_recovery`：同一合法二进制源分别经普通Game loader与显式Legacy loader准备，核`MaterialDomain`、FullKey／SharedKey／物理源、双顺序cache以及`RawAlpha`和Game4／Legacy3采样；再以正式规则源打开受控作者文档，经真实`Prepare`、宿主所需Native／Pathing／可用Terrain根接纳后`PrepareRecovery`，核相同Doc／revision、作者与profile、真实资源目录／Game样本保持。现有[R29真实同域／冷恢复夹具](../internal/sceneimport/material_domain_r29_test.go#L36)可复用其合法前置，不能只拼一个`Prepared`镜像helper或把未绑定Native根的夹具失败算产品失败。该测试不新增公开回读域接口。

CPU／race按根裁定的**10主／4包**，精确3新＋7旧；新主直接子分别10／4／2，共16：

| 包 | 新主 | 直接旧主 |
|---|---|---|
| mdx（3） | `TestR31ClassicGameAppearanceQuantization` | `TestR3ClassicSampleHiddenThenVisibleAndOpacity`；`TestR4ClassicKeySoundnessAgainstForcedR3` |
| render（4） | `TestR31GameGeosetAppearanceConsumersAndRecovery` | `TestR3RendererMaterialAlphaReferenceEncoding`；`TestR3RendererMaterialPackedAndNativeState`；`TestR4RendererSnapshotDependenciesAndRuntimeIdentity` |
| sceneimport（2） | `TestR31SceneImportGameAppearanceDomainsAndRecovery` | `TestR29SceneImportGameDefaultUVResourceDomainsAndRecovery` |
| app（1） | 无 | `TestR29EffectsMaterialDomainCrossSourceAndWarmRecovery` |

A新主publication子与app旧主已直接覆盖共同publication及效果暖恢复，未改的FX生产不额外扩大R16旧集。R4旧参考只验其Legacy合同，不能替代A新主的独立Game字面预期。类型仅编译mdx、render、sceneimport、app四包；根在实际完整检查点上统一执行，CPU命令上限3分钟、race命令上限10分钟，逐包／逐主核exit、零skip与race结果。任何失败的原stdout／来源保留，不能把无DATA RACE当通过；不跑整仓或FW矩阵。

## 单一真实GPU门

[B的消费者源审](../tmp/r31-render-review-20261028/b/candidate-review-r0.md)沿现有`startGPUScene`、`gpuView`和frame／packet观察路径建立新主 `TestR31GameGeosetAppearanceGPU`：512×512、一个场景、四个普通GEOS对象、一次RGBA图像copy及一张PNG；无shader或renderer生产改动。三个透明实例以原FilterMode5进入native blend4；共享路径白化RGB而保alpha，使用不透明黑纹理及不透明绿地面，实际pipeline的`Src=DstColor`、`Dst=Zero`能让通过／丢弃有明显区别。第四个不透明实例以白纹理见证RGB通道，源颜色按BGR为`[0.5,0x3c40c040,0x3c808040]`；`Q(0.5)=127`而不是普通四舍五入的128。

| 9×9中心 | 输入／作用 | 事前提议RGBA |
|---|---|---|
| `(384,112)` | World XY `(-256,-256)`，alpha bits`3c808040`→4，通过AlphaRef4 | `[0,0,0,4]` |
| `(128,112)` | World XY `(256,-256)`，alpha bits`3c40c040`→3，丢弃 | `[20,180,30,255]` |
| `(384,368)` | World XY `(-256,256)`，安全对照alpha bits`3c808081`→4，通过 | `[0,0,0,4]` |
| `(128,368)` | World XY `(256,256)`，不透明RGB三个通道边界 | `[4,3,127,255]` |

共324像素、逐分量容差0；目标Sampled／VisibleGeosets各4，q20=1／1／0、q24=3／3／0，地面4 run与模型4 run共8；四模型各3顶点、1合法UV套，源UV逻辑合计96B、默认UV0／无新增buffer，不将其冒作内存峰值。该表是根／B已核的计划提议，A须按真实pipeline、纹理及float32数值独立复算并在获授后正式冻结oracle，根复核并绑定实际源码；不能从GPU got回填。

GPU单主仅在与产品相同的实施源上独立编译和执行；执行上限3分钟另记编译耗时。核目标能力／提交／完成、匹配Doc／Scene／sample与Present、唯一图像copy和真实PNG，根实际看图。byte3／4由对应真实packet／预期和像素各自承证；不以显卡像素当原Game配对图或把测试进程时间叫纯GPU耗时。

## 实际输入、公开作者与保存

原[R16图](../bin/0.17.0/acceptance/r16-http-input-session-r1/r16-ribbon-http.w3x)与[冻结fixture](../bin/0.17.0/acceptance/r16-http-input-session-r1/fixture.json)只读，原20成员＝18正文＋2内部、512B前缀与8作者保全。A基于现有合法GEOS-only `R16\\plain.mdx` 准备一个具有静态GEOA临界值且其他使用层不会遮盖结果的新增模型成员；应确认实际过滤／纹理使该值到达AlphaRef4，允许用独立二进制literal追加合法GEOA，不由当前parser或got生成预期。按原`R16\plain.mdx` 1237B／含BONE的完整源，拟将首层FilterMode由2改5、保Shading1及TEXS0，将第二层alpha置0，并追加8B `GEOA`头与28B完整静态正文，得到1273B新`R16\mixed0.mdx`，原geoset 0、alpha位型`0x3c808040`；R006 variation0首选新成员，R008保原plain对照。原TEXS0 cyan全部16像素alpha255，可保门值4；TEXS1 orange alpha230，会把临界4压低到阈值下，不能误作此见证。原正文已只读确认首层filter偏移748为2、第二层alpha偏移796为`0x3f800000`；拟分别写`05 00 00 00`和`00 00 00 00`，尾追加`GEOA`／size28及七个小端word：`28,0x3c808040,0,0x3f800000,0x3f800000,0x3f800000,0`。预计21总＝19正文＋2内部，其余18原正文不变。完整正文、偏移和profile须由A独立冻结并由根审核；实际生成及验证状态只见唯一当前表。R005仍保原Naga资源提供既有效果对照；新源只证明受支持普通GEOS，不冒所有FX或原机一致。

A沿[R30独立MPQ输入／保存审计](../tmp/r30-native-version-20261028/a/input-r0/README.md)最小适配受控新正文、来源及完整expected，实际新图／fixture／expected放`bin/0.17.11/acceptance/`全新槽；分别在Open前后审计原图、派生输入、原成员全文和内部成员属性，独立审计Save副本。输入、gold及工具获正式实施授予后才形成，不以旧运行结果或文件路径冒已存在的本轮事实。

C沿[R30已修公开HTTP侧车](../tmp/r30-native-version-20261028/c/http-r0/README.md)最小适配新版本、来源和A输入：保无I/O构造、实际EXE／PID／FILETIME／session守卫、完整作者／profile分页、CAS、同Doc帧完成／Present、跨Doc32字段投影和Strict Stop。主实例只读Open新输入，核实际`Document.SourcePath`为该输入，再核8作者／实际profile／Handle及自身Asset／SourceKey，按受控对象做一次Transform、Undo、Redo，核每步作者与真实作业，再同Doc恢复、核新Scene和Receipt并留唯一暖PNG；同Scene才比较token，截图和更晚状态分域。公开DTO不吐材质域或量化字节，HTTP只能结合独立源审、真实producer及呈现证明接线，不能冒直接回读域。

主实例Save1至新副本，逻辑写集与独立归档审计核唯一DOO变化、完整作者／ItemSets／特殊尾与所有未写资源；严格停止原身份后，同一实际EXE另启真正新PID／创建时间／session，冷开已审副本，重新核作者、profile／播放源、完成新帧与唯一冷PNG，冷实例Save0并严格Stop；根实际查看两图。按[根纯GEOS冷开身份补订](../tmp/r31-native-appearance-20261028/root/planning-decision-r2.json)，冷暖三profile各32字段及键集合逐项比较：R005全部相等；R006和R008仅允许`ModelSourceKey`因保存归档上下文不同而变化，`Asset`必须相等，也不要求该键必然变化。R006本轮为纯GEOS，Classic纹理canonical仅含定义和TextureKey／flags，不含纹理逻辑SourceKey，不能沿用R30混合RIBB模型的Asset例外。各Doc均核`Document.SourcePath`分别指向指定输入或已审保存副本，并严格核本Doc exact Handle、profile与playback的非零Asset／SourceKey相互匹配；不回填失败。原图保持只读；Save／冷开证明既有生命周期，不代表另启KKWE编辑新功能。

## 成本与证据边界

[R30实际汇总](../tmp/r30-native-version-20261028/root/verification-summary-r0.json)记录当时四包类型分别约1.90／10.92／5.23／5.64秒，10主83子CPU进程约8.82秒、race约53.36秒，GPU独立编译约2.28秒、测试进程约2.78秒；仅比较旧范围和复用成本，不外推R31。沿用R30定向runner、source/size/mtime、独立输入审计、启动／Strict Stop及Python侧车，适配只涉及新主表、新输入事实／版本和受影响断言，不建立新框架。现阶段新CPU、race、GPU、构建及HTTP实际耗时未知，B对直接测试／GPU／runner和版本适配的人工粗估为1–2小时；C对公开HTTP侧车及输入审计最小适配各估30–60分钟，均未测量且不冒实际执行耗时。

本轮`tmp/r31-native-appearance-20261028/`全组上限96MiB；此前`tmp/r31-render-review-20261028/`调查32MiB另计。EXE、test.exe、go-work、PNG、派生图和保存副本入`bin/0.17.11/`新槽单独记账，逻辑估计不冒Go heap／驱动峰值。Go/gofmt使用[根实核的本轮项目telemetry目录与off](../tmp/r31-native-appearance-20261028/root/tool-environment-r0/summary.json)，仅设置本轮mode并核实际go env，没有新改全局mode；运行过程如实记录；不得读改`config.json`或计算文件hash。旧R25清理两次自动审批仅报`blocked by policy`，保原记录不重试、不绕过；不改FW／第三方或旧验收。

[Game岸浪加载与失败槽](../tmp/r31-render-review-20261028/c/candidate-review-r0.md)是后续单独候选，需保原变体随机域且不能把V3 unsupported冒原生拒绝；水回调、雾世界参数、普通DOO出生时钟、局部灯／DNC及未证格式各按已有具名边界分域，不作本批共同前置。正式验收如后续获授权应记录实际源及运行结果；无原Game像素配对、全游戏／完整FX或KKWE真实编辑完成声明。


## 2026-10-28 限定验收记录

实际限定门与失败更正见[0.17.11报告](ACCEPTANCE-0.17.11.md)：四包类型、CPU／race各10主62子、唯一GPU四控区324像素及公开作者／恢复／Save1／同EXE新PID冷开通过；实际产品与这些验证使用干净实施来源 f43664badf43e77fd5680cfee506d4576b1b2b23。首次helper目录错误和成功空实例被误判后停止的责任分域保原，不回填网络失败。验收检查点保存状态见[根回执](../tmp/r31-native-appearance-20261028/root/checkpoint-saved-r0.json)；不预填后续提交号，也不扩成原Game像素配对或完整目标通过。
