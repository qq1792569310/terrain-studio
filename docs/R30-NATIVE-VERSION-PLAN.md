# R30：Game普通模型源版本资格与LITE报价计划

2026-10-28。本计划依据[根规划授予](../tmp/r30-native-version-20261028/root/planning-grant-r0.json)、[根整批实施授予](../tmp/r30-native-version-20261028/root/implementation-grant-r0.json)、[根源码复核](../tmp/r30-native-version-review-20261028/root/source-review-r0.json)、[根纯效果缓存审查](../tmp/r30-native-version-review-20261028/root/pure-fx-cache-review-r0.json)、[A原生与编译审计](../tmp/r30-native-version-review-20261028/a/version-source-and-admission-review-r0.md)、[B消费者定稿](../tmp/r30-native-version-review-20261028/b/renderer-version-review-r1.md)及[C宿主调查与更正](../tmp/r30-native-version-review-20261028/c/ready-r1.json)形成；实施、版本与验证状态只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。R29已保存检查点`08669042b701dccb85911e92a8da717d13cf3ddf`，其实际0.17.9构建仍为`c28f4bd5fe595d565714dbc12537dac079360dfc`加当时三个测试dirty，见[0.17.9报告](ACCEPTANCE-0.17.9.md)，不以后续提交替代。先推进War3 1.27真实渲染一致，达成后再做KKWE真实编辑；完整目标仍在进行。

## 差异与模块边界

[既存Game 1.27资料](../../../war3dll/work15_model_format_engine/notes/mdx_chunks_engine.md#L69)记录VERS必须是四字节、值本身无800门，LITE以读入时版本的700为界决定是否存在环境色／强度16B；其[版本读取分析](../../../war3dll/work15_model_format_engine/notes/mdx_chunks_engine.md#L411)及[根复核](../tmp/r30-native-version-review-20261028/root/source-review-r0.json)区分来源声明和真正的扩展结构。不能把显式任意uint32可读取描述为Reforged、v900/v1000新增字段或所有factory支持。原生缺VERS构造初值、首VERS前非空LITE的原生解释尚未闭；这两种binary源本批不新增Game准入，不把缺VERS等同显式0，也不把局部缺证升为其它已证渲染点的共同前置。

本批实施前，[普通生产加载](../internal/sceneimport/classic_resources.go#L90)先报价、再编译Classic；[Classic](../internal/war3/mdx/classic_compile.go#L17)在`ErrNoGeometry`之前拒绝非800，故经典结构的非800主网格及纯PRE2／RIBB均被挡；[PRE2](../internal/war3/mdx/pre2_definition.go#L87)和[RIBB](../internal/war3/mdx/ribbon_compile.go#L118)自身亦有800门。实施前[共享报价](../internal/war3/mdx/ribbon_compile.go#L322)对所有LITE按44B扫，而[共享reader](../internal/war3/mdx/lighting.go#L47)在当时版本小于700时读28B；合法短灯可在编译前被误拒或错计轨道。只删除版本检查并不能完成真实生产链，长度、节点、轨道、纹理、资源信用、版本顺序及渲染依赖仍分别成立。

本批仅新增显式Game普通源准入：有效四字节VERS后，任意uint32声明按已支持的经典布局处理；不重写源声明或以声明数字自动放行坏正文。普通DOO按Game入口，岸浪Legacy入口及专用[TerrainSource](../internal/war3/mdx/terrain_source.go#L117)的800门保持；不将Game普通模型证据外推cliff／special factory。DNC仍沿既有[lightModel](../internal/sceneimport/resources.go#L474)直接Parse／BuildSceneLightRig，不新增DNC功能或准入；损坏DNC的环境失败与普通profile隔离继续分开。SNDS错误、未知tag、UVAS／UVBS、材质、节点、可达纹理、FX依赖、保存／恢复及原历史合同不因版本变化放松。

## 内部接口、共享报价与资格

保留两个字段的`ClassicCompileOptions`、共同`ClassicTarget`、现有`CompileClassic`／`CompilePRE2`／`CompileRibbon`签名与Legacy最终内部800门；新旧调用共用私有编译实现，不以R29的`ClassicMaterialDomain`充源版本资格。新增三个明确Game入口：

```go
CompileClassicGame(source []byte, options ClassicCompileOptions, materialDomain ...ClassicMaterialDomain) (*ClassicDefinition, error)
CompilePRE2Game(source []byte, options ClassicCompileOptions) (*PRE2Definition, error)
CompileRibbonGame(source []byte, options ClassicCompileOptions, budget RibbonCompileBudget) (*RibbonDefinition, error)
```

普通`model()`明确选择Game源＋Game材质；岸浪`modelRequest()`明确Legacy源＋Legacy材质。现有私有`modelRequestDomain`／`loadModelRequest`仅由本文件调用，可沿独立的私有`gameSource bool`传递源资格；不能仅根据材质域倒推出源准入，不为假设的无调用组合新增持久schema。不新增动画Target、公开HTTP/MCP DTO或并行工厂。三Game入口均独立核真实parser结果，调用方绕开报价也不能绕过资格。

MDX共享`Model`在现有`terrainSource`后增加私有`sourceVersionSeen`、`lightBeforeVersion`两个bool：实际遇到合法size4 VERS才标前者；首VERS前出现**非空**LITE标后者。Game二进制需前者真且后者假；空LITE不冒非空。显式VERS=0是有效声明，遇到后的LITE按小于700支读28B；没有VERS与0分别断言。字段预计可放现有padding，必须在实际实现后的集中测试核`unsafe.Sizeof`与反射保留计费，不能预填尺寸或节省。多次VERS按遇见顺序影响其后的LITE，最后版本仍如实记录；不能只用最终数字重算先前灯。

`RibbonCompileQuote.GameVersionAdmissible bool`仅作源版本／顺序资格摘要：MDL为true，仍须通过真实文本语法与各编译门；二进制只有已见合法size4 VERS且首VERS前无非空LITE才为true。共享报价对已读有效VERS之后的LITE按当时值选择28／44B，保对真实跨度、轨道头、key／count、溢出及工作上界的检查；首VERS前沿原报价44B行为而不猜原生初值。原有效800源结果、引用和目标域继续保留。此项是共享预扫结构纠错：如先VERS699／短灯／后VERS800的合法源，旧预扫固定44可能曾误拒，修后Legacy在其他门成立时可通过；不得声称全部旧拒绝保持不变。

MDL按既有[文本桥](../internal/war3/mdx/mdl.go#L22)：内部规范编码800、保真实`SourceVersion`，按遇见时的`FormatVersion`处理旧节点／GEOS；不新增对缺`Version`文本的拒绝。源声明、内部布局、格式、实际正文身份各自保持。R16冻结fixture的R007文本摘要`model.Version=0`不等于其真实声明，原`R16\text.mdl`首行实际为`FormatVersion 800`；不追改旧摘要或以其数字作新gold。普通公开Profile／播放DTO不提供SourceVersion，验收需用编译测试和独立输入事实证明，不能声称HTTP直接回读。

## 资源缓存、报价和恢复

[根缓存方向复核](../tmp/r30-native-version-review-20261028/root/pure-fx-cache-review-r0.json)指出：如果Game独有非800纯效果也放进Legacy缓存槽，后续Legacy会在原800门之前直接命中。Game普通入口把共享报价移到每次cache查找前，先核`GameVersionAdmissible`，包括借用Legacy纯FX缓存之前；warm多一次有界源预扫，不创建AST或预扣编译工作区；miss复用本次报价，不重复扫描。Legacy按既有路径查找，除共享报价已证纠错外保持旧源门。真实资源读取、Size／Read同源、读取首成功即停止、损坏不得回退，成功前的资源fork与bank不污染原目录。

只在真实成功的纯FX中，MDL内部规范800或MDX最终`SourceVersion==800`可进入原Legacy共享槽；Game独有的非800 binary纯FX放独立源资格槽。Game查任何共享槽先满足自己的摘要门；800与原合格MDL两请求顺序仍共享同一typed指针、原bank和原单槽；不得把所有纯FX机械拆域或借单个`SourceVersion`反向证明Game可接受首VERS前LITE。具体错误和回滚由实际producer验证。[C缓存更正](../tmp/r30-native-version-review-20261028/c/pure-fx-cache-correction-r2.md)说明该方向的形成依据；本计划以根最终共同报价合同为准。

源资格槽不改变`Asset`、`SourceKey`、`RuntimeSourceKey`、实际纹理绑定和物理效果原型；不新增持久map、模型Info／asset字段或ABI，保R29完整键、SharedKey、物理来源与GEOS token关联。旧800同源原型不重复构造或额外消耗随机；[R29 app验证入口](../internal/app/material_domain_r29_test.go#L13)及新源资格两序共同约束。模型报价改动后的typed、work、retained与银行扣还按真实分配核上界；原有同Doc[恢复](../internal/sceneimport/classic_resources.go#L388)保原顺序、完整Info/源/消费者/纹理强门，不能删除身份校验来消化新资格。Save继续保护原图与未写模型成员。

## 实施分工与精确跟踪写集

[根范围与验证裁定](../tmp/r30-native-version-20261028/root/scope-and-validation-decision-r0.json)确定完整实现19件：A7＋B4＋C3＋维护5，已由[整批实施授予](../tmp/r30-native-version-20261028/root/implementation-grant-r0.json)授权。具体实施与验证状态只见唯一当前表。A、B为GPT-6.1 Sol/max，C为GPT-6.1 Terra/max，均不派生子代理；根负责集中类型／CPU／race／GPU／产品验证及串行Git。

| owner | 精确跟踪路径 | 责任 |
|---|---|---|
| A | `internal/war3/mdx/mdx.go`、`internal/war3/mdx/classic_definition.go`、`internal/war3/mdx/classic_compile.go`、`internal/war3/mdx/pre2_definition.go`、`internal/war3/mdx/ribbon_compile.go`、`internal/war3/mdx/ribbon_types.go` | 两个私有reader事实、三个显式Game入口与共享Quote摘要／有序LITE计数；保原Legacy签名、文本桥、TerrainSource及实际定义/身份。 |
| A | `internal/war3/mdx/version_r30_test.go`（新增） | 经典二进制／文本、声明时序、结构与直接编译入口独立新主。 |
| B | `internal/render/model_version_r30_test.go`、`internal/render/renderer_r30_gpu_test.go`（均新增） | 真实普通／混合／纯效果Prepare、packet与暖恢复；唯一两对象真实GPU。没有renderer生产版本分支。 |
| B | `scripts/build.ps1`、`build/windows/version.rc` | 既有构建与Windows版本资源同步`0.17.10`，根集中构建。 |
| C | `internal/sceneimport/classic_resources.go`、`internal/sceneimport/source_version_r30_test.go`（后者新增）、`internal/app/types.go` | 显式Game／Legacy源资格及cache／信用；真实producer与恢复新主；应用版本`0.17.10`。 |
| C | `docs/R30-NATIVE-VERSION-PLAN.md`、`docs/CONSTRUCTION-PLAN.md`、`docs/INTERFACES.md`、`docs/RENDER-BEHAVIOR.md`、`README.md` | 直接合同、唯一当前表及入口；不追改R29已封计划／报告。 |

A的静态AMD64布局预测为`Model` 728→728B、`RibbonCompileQuote` 120→128B；两私有位预计占原padding而`Version`偏移保持4。这里只是预测，不冒实际结果；集中实核`unsafe.Sizeof`、实际反射持有计费和`actualTyped≤Quote`。源资产clone应保私有标量，不能因复制丢失资格；若最终需要上表以外的产品路径或持久身份字段，先停并交根裁定。

## 精确类型、CPU／race范围

类型只编译`internal/war3/mdx`、`internal/render`、`internal/sceneimport`、`internal/app`四包；完成完整实现和静态核后由根先保存实现检查点，在同一实际来源集中执行。CPU与race采用相同10主／4包＝3新＋7旧，其中新主直接子项合计29＝A18＋B4＋C7；逐包核精确主名、子项、总数、进程／包exit及零skip，race另核无DATA RACE。CPU每包3分钟、race每包10分钟上限；若超限或失败保真实记录，定位后按直接影响集中复验，不把未完或无DATA RACE当通过。

| 包 | 新主 | 直接旧主 |
|---|---|---|
| `internal/war3/mdx` | `TestR30GameSourceVersionAdmissionAndOrderedLightQuote` | `TestR3ClassicDefinitionBinarySourceOwnership`；`TestR29ClassicMaterialDomainNullUVReferences` |
| `internal/render` | `TestR30GameSourceVersionConsumersAndRecovery` | `TestR29GameDefaultUVTextureMatrixEntriesAndSnapshots`；`TestR16RibbonPureMixedSourcesAndStaticLayerBindings` |
| `internal/sceneimport` | `TestR30SceneImportSourceVersionConsumersAndRecovery` | `TestR29SceneImportGameDefaultUVResourceDomainsAndRecovery`；`TestR27SceneImportSNDSRejectsCorruptSourceWithoutFallback` |
| `internal/app` | 无 | `TestR29EffectsMaterialDomainCrossSourceAndWarmRecovery` |

A新主固定18直接子：`explicit_0_classic`、`explicit_9999_classic`、`explicit_9999_pure_pre2`、`explicit_9999_pure_ribbon`、`explicit_9999_mixed_geos_ribbon`、`mdl_declared_and_missing_compatibility`、`missing_vers_game_rejected`、`lite_before_first_vers_game_rejected`、`lite_699_short_tracks`、`lite_700_long_tracks`、`lite_low_then_final_800`、`lite_high_then_final_0`、`vers_after_geos_and_empty_lite`、`malformed_vers_and_chunk_span`、`malformed_lite_properties_and_tracks`、`incompatible_mtls_layout`、`terrain_and_lighting_boundaries`、`identity_snapshot_and_layout_budget`。覆盖显式0与缺VERS分域、源数值和顺序、四字节VERS与真实扩展／坏轨道不放宽、MDL真实声明／内部800、旧Legacy与TerrainSource边界，以及源clone、原800键、布局／额度；DNC只作既有共享reader边界对照，不建设灯runtime。第8子必须先用无轨道或非零key的真实非空LITE证明共享reader结构合法，再核首VERS前Game拒绝；旧首前44B报价可因短体失败。共享reader明确拒绝零key轨道，不能用零key KLAV冒合法输入；若另举Legacy已缓存再借Game的例子，须先证明完整源真实通过旧报价和正式producer，不以尺寸巧合冒可达。详见[A定稿更正](../tmp/r30-native-version-review-20261028/a/version-source-and-admission-review-r0.md)。

B新主固定4直接子：`ordinary_game_version_and_default_uv`、`mixed_geos_pre2_ribb_packet`、`pure_effects_without_geos`、`warm_recovery_and_foreign_catalog`。沿已有真实render Prepare／publication／packet和效果生命周期生产者，分别核800与9999经典GEOS及R29零UV；GEOS＋PRE2＋RIBB混合；纯PRE2、纯RIBB及混合纯效果；同源暖恢复与不同版本源目录拒绝。不能把手造typed字段或空publication当实际消费；保完整来源、queue、快照、token、原采样及预算。

C新主固定7直接子：`game_and_legacy_mixed_geos`、`pure_fx_bidirectional_cache`、`explicit_zero_missing_and_order`、`malformed_source_fork_rollback`、`ordered_lite_quote_and_budget`、`real_cold_prepare_preserves_authors`、`same_doc_recovery_and_source_drift`。真实`i.model`／`modelRequest`、源Size／Read及正式Prepare分别验证Game成功与Legacy门；9999纯PRE2和纯RIBB在Game先／Legacy先均不绕门，800与合法MDL两序仍同typed指针、原单槽和bank；Game借Legacy槽前必须先核自身摘要。坏首选不回退、fork/bank不污染合法前驱或后继；有VERS的短灯与新版灯按遇见时序报价，显式0、缺VERS及首VERS前LITE分开；完整doc按正式宿主接纳Native与规则后同Doc恢复，保作者、目录、Info、来源和消费者。既有DNC／SNDS直接旧主与R29域／原型旧主按表复验，不重复大矩阵。

根给定可达性待证的Legacy先缓存反例：首VERS前放非空LITE，post-node固定28B后接实际`KLAV`、Hermite插值mode2、count2、global=-1。第1真实key的time为`1447119947`（小端字节`KLAV`），Value为`Float32frombits(2)`、InTan/OutTan均0；第2 key的time为`1447119948`，Value为1、InTan/OutTan均0，随后放显式VERS800。真实reader消费16B轨道头及2×16B key；旧首前44B报价从第1 key处读取，结构上将第1 key四word当`KLAV/count2/mode0/global0`，再把第2 key的16B当2×8B key。实际两个key非空、数值有限且时间单调；A已只读确认这段跨度及无compiledSequences下HANIM前置可行。完整夹具采用纯PRE2加独立LITE：无SEQS，Light为Node0、PRE2为Node1、两者Parent均−1，PIVT两项并绑定真实TEXS／纹理；[A独立补审](../tmp/r30-native-version-review-20261028/a/prefirst-lite-cache-fixture-addendum-r0.md)未发现源码上的其他必然阻挡。须在新测试中先核完整真实源、Legacy loader与编译成功并确实写入cache，再核Game报价资格false、拒绝复用且原缓存及bank不变。该夹具含尚未实现的局部灯依赖，不混入RIBB实际Publish，也不冒局部灯已渲染或要求Editable。不能只凭这段数学声称当前可达或已通过，也不能用零key代替。

临时验证入口拟`tmp/r30-native-version-20261028/b/run-related.ps1`，沿[R29 runner](../tmp/r29-native-uv-20261028/b/run-related.ps1)只替换版本／同源路径、四包10主、唯一GPU与事前oracle，保`compile/cpu/race/gpu`、同一来源前后守卫、独立go-work及逐主统计；GPU本次先编译后以包cwd执行test2json，单独编译时间与3分钟执行上限分开。不得跨HEAD复用旧test.exe，也不运行R26 20002实例或R16百主集合。工具按整批授予写入新临时槽，实际执行由根在完整实现检查点后集中进行。

## 唯一真实GPU与事前独立期望

新主`TestR30GameSourceVersionGPU`以一个512×512场景、两个GEOS实例与一次RGBA图像copy提交；两份合法经典binary仅VERS正文分别为800／9999，其余源正文相同，均经显式Game入口、R29 Game材质域，保完整原源身份。使用真实有效UVAS、三个顶点、单Sphere层，作者UV `(.75,.75)`，`CoordID=17`、自身`TXAN=17`且无TXAN表；按R29合同有效默认UV为`(0,0)`。该构造还约束已验材质域不被新源资格误绑；不扩真实无UVAS或其他FX资格。

纹理128×128每行左半红`[220,20,30,255]`、右半蓝`[20,30,220,255]`，clamp／linear／单mip，地面绿色、白LUT及ambient1；两个三角世界X为−192／+192，沿现有`gpuView(512,512)`，期望屏幕控点分别`(352,240)`、`(160,240)`。各检查中心±4的9×9区域，162个RGBA像素均须红、逐分量容差0；错误使用作者UV会落蓝。固定队列期望q20 collected／accepted／truncated＝2／2／0、q24＝0；2模型run＋4地面run＝6，来源UV总S48B、独立默认UV总D48B及2个ref，单套range24／push offset0。记录真实同target能力／绑定、submit／fence、单图像readback、完成Receipt与Present；既有必要WSI前置沿旧工具，不把upload buffer观察算第二次RGBA图像copy。

A已独立复算：左三角投影顶点为`(400,208)/(304,208)/(352,304)`，右三角为`(208,208)/(112,208)/(160,304)`；两片控区162个像素中心的最小重心权为`0.2630208333`，线性采样不跨纹理色块边界。A须在根运行前在 `tmp/r30-native-version-20261028/a/gpu-expected-r0.json` 独立冻结实际oracle、完整字面源和S／D／身份事实，根以事实及元信息绑定；不得从got回填。B的[只读renderer定稿补件](../tmp/r30-native-version-review-20261028/b/renderer-version-review-r1.md)形成时只支持此计划，并不冒已构造输入或GPU通过；任何控点变更须先由A／根复核。唯一GPU不证明原Game配对像素，也不能替代公开作者／保存冷开。

## 真实输入、作者与冷开

复用只读[R16原图](../bin/0.17.0/acceptance/r16-http-input-session-r1/r16-ribbon-http.w3x)及[冻结fixture](../bin/0.17.0/acceptance/r16-http-input-session-r1/fixture.json)：原20成员＝18内容＋2内部、512B前缀、8作者。原`R16\mixed.mdx`为1457B、真实VERS800、GEOS1＋RIBB1，无PRE2／LITE；仅增加 `R16\mixed0.mdx`，将偏移12–15的版本正文改为显式9999、小端`0F 27 00 00`，其余逐字节原样。R006 variation0首选该新增成员；R008保原800普通模型，R005保既有800实际PRE2／RIBB对照。预期21总成员＝19内容＋2内部，最终以独立审计实际目录为准；原18内容、512B前缀、资源及作者不覆盖。此见证限非800 Classic＋RIBB，不冒非800纯PRE2、LITE、专用地形或原Game像素。

输入及期望由A按整批授予独立冻结，不从产品got回填；拟在`tmp/r30-native-version-20261028/a/input-r0/`沿[R29输入／保存审计工具](../tmp/r29-native-uv-20261028/a/input-r0/README.md)最小适配单新成员、版本字节、21／19／2、输出目录和gold，实际新图／fixture／expected放`bin/0.17.10/acceptance/r30-http-input-r0/`，图名`r30-native-version-http.w3x`，事前HTTP oracle拟`tmp/r30-native-version-20261028/a/http-expected-r0.json`。仍逐全文核原图、源fixture、新图、独立expected及完整成员；内部listfile／attributes单独核其合法变化，不能声称未变化或以旧属性冒新checksum有效。临时工具使用新槽，旧报告、样本和失败原件不覆写。

C在`tmp/r30-native-version-20261028/c/http-r0/`按[R29 HTTP工具](../tmp/r29-native-uv-20261028/c/http-r0/README.md)最小适配版本、单成员输入／独立audit及实际生产身份；保无I/O构造、公开分页与CAS、有效句柄／来源、独立的新帧及PID／FILETIME／EXE／服务身份和Strict Stop。主进程Open后核8作者和R006/R008/R005真实profile及播放Handle／Asset／SourceKey，R006 Angle `0→0.5`，公开Undo／Redo，逐动作有同Doc／revision真实完成／Present；同Doc恢复后Scene递增、核同身份及新receipt，留唯一暖PNG。只在同一Scene比较token；截图与更晚状态分开记录。

真实Save1至独立副本；R006固定pathTex `_`、shadow0，Angle唯一变化的事前期望为公开SaveReceipt逻辑Written与独立内容ByteChanged均只含`war3map.doo`，不得为通过临时放宽。A另核DOO完整作者／ItemSets／特殊尾、其余18未写内容（包括新模型）、512B前缀与内部成员／属性变化；不把成功HTTP当存盘证明。首PID经严格身份受控停止后，以**同一实际EXE、真正新PID/FILETIME/session**冷开已审副本，重新核8作者、profile／播放来源和完成新帧、留唯一冷PNG，冷进程Save0后严格Stop；根实际查看两图。新Doc逻辑SourceKey可因路径变化而变，只要求其与自身播放源匹配并核内容身份。聚合q20/q24或较新状态不能单独证明截图同一sample逐实例渲染；原Game配对像素、正常GUI Close及完整编辑未包含。

## 成本、来源与未完成边界

[R29实际汇总](../tmp/r29-native-uv-20261028/root/verification-summary-r1.json)记录其12主69子／4包CPU Go进程18.8581504秒、首次race 54.4084141秒，GPU独立编译3.1304243秒、GPU测试进程2.6254499秒；后者含初始化／提交／收口，非硬件纯耗时。这些只作旧范围复用成本对照，不预测R30。C静态粗估单成员输入及保存审计适配30–60分钟、HTTP工具适配30–60分钟，B估其直接测试／GPU／runner和版本适配1–2.5小时，均未测量；新CPU、race、GPU、构建和真实HTTP耗时未知。优先复用R29新槽内精确名／来源守卫、R16原冻结输入和现有启动／严格Stop，不能硬套旧0.17.9来源门或新造大矩阵。

[根实际工具环境回执](../tmp/r30-native-version-20261028/root/tool-environment-r0/summary.json)形成时已核Go 1.26.0/windows/amd64、既定gcc 15.2和本轮实际telemetry目录off，且当时尚未编译或测试。首次`go telemetry off`只改全局off而未切到任务目录，原全局状态未捕获；随后根纠正本轮目录并核实际值，形成时副作用与纠正须在验收记录如实说明，不猜测全局原状态或恢复。owner获授后的gofmt及根集中执行均沿该实际环境记录。

本实施轮 `tmp/r30-native-version-20261028/` 全组上限96MiB；既有只读调查 `tmp/r30-native-version-review-20261028/` 32MiB另计。实际EXE、go-work、test.exe、PNG和保存副本入`bin/0.17.10/`的新槽并单独记账，不将逻辑预算冒物理内存峰值。保现有证据与旧产物；R25两次清理自动审批拒绝仅报`blocked by policy`，本轮不重试、不绕过。未证原机缺VERS初值、扩展模型布局、其他factory、完整FX／环境天气及原机配对画面不因本计划自动完成。

## 2026-10-28：首冷开侧车身份合同更正

实际实施与产品来源是干净检查点`90d012a31a21961b5abe8a1f2e9e4b6f94d24c00`，见[实施回执](../tmp/r30-native-version-20261028/root/implementation-saved-r0.json)及[实际产品构建](../tmp/r30-native-version-20261028/root/product-build-r30-product-r0/build-result.json)。根集中类型四包、CPU／race各10主83子和唯一GPU 162控点／6个run通过；[主流程](../tmp/r30-native-version-20261028/root/http-main-r1/result.json)完成作者、同Doc恢复及Save1，[独立保存审计](../tmp/r30-native-version-20261028/a/save-audit-r0.json)确认21总／19正文／2内部，除DOO外的成员全文保全。上述结果不能代替尚待完成的冷开重验或整个目标。

首次新PID冷开在截图前因侧车要求R006跨Doc `Asset` 恒等而失败，见[原失败](../tmp/r30-native-version-20261028/root/http-cold-r0/failure.json)和[根责任／原始状态更正](../tmp/r30-native-version-20261028/root/cold-failure-analysis-r0.json)。R006的RIBB纹理是地图内 `R16\cyan.tga`／`R16\orange.tga`，虽然两者及模型正文由独立保存审计确认未变，现行RIBB绑定的逻辑来源随归档身份进入Asset canonical；不能将它当跨归档纯正文恒等，也不要求其必然变化。首次失败源码已[全文保全](../tmp/r30-native-version-20261028/c/failed-contract-source-r0/preservation.json)，没有修改产品、已验测试或事前gold。

[根工具修正授予](../tmp/r30-native-version-20261028/root/cold-asset-contract-repair-grant-r0.json)要求冷暖R005整个profile相等，R008仅允许`ModelSourceKey`不同，R006仅允许`Asset`／`ModelSourceKey`不同，其他字段和键集合逐项相等；每Doc的exact Handle／profile／播放身份独立匹配，并记录实际旧新键和比较。Open必须核实际`Document.SourcePath`为指定派生图或已审保存副本；原主流程三个状态点已[静态补核](../tmp/r30-native-version-20261028/c/main-sourcepath-static-r0.json)，不重跑。输入与保存完整正文审计、同EXE新PID、同Doc恢复、Capture／Present、冷PNG及严格Stop门保持；根以新PID／新槽集中重验冷开，不预填结果。当前进度只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 2026-10-28：修正后的限定验收结果

根以实际0.17.10 EXE另启新PID，完成已审保存副本冷开、8作者／profile／播放绑定、匹配完成／Present的新截图及受控停止；主、首次失败冷及通过冷三个自启PID的原身份均已停止。[根实际摘要](../tmp/r30-native-version-20261028/root/verification-summary-r0.json)保留两次冷开分域、GPU和主流程的实际身份及时点；完整范围、来源、失败和未覆盖项见[0.17.10报告](ACCEPTANCE-0.17.10.md)。此结果不改变首冷失败原件，也不代表整个Game渲染或KKWE编辑目标完成；验收检查点保存状态只见[根回执](../tmp/r30-native-version-20261028/root/checkpoint-saved-r0.json)。
