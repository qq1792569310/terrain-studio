# R32：Game岸浪请求分派与声明槽计划

2026-10-28。依据[根规划授予](../tmp/r32-native-shore-20261028/root/planning-grant-r0.json)形成，基线为 R31 验收检查点 `376867aaf3547f03149b7055f01e08d7faa52c18`；R31 实际构建仍来自干净 `f43664badf43e77fd5680cfee506d4576b1b2b23`，见[0.17.11报告](ACCEPTANCE-0.17.11.md)。实施授权及验证状态只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。目标版本拟0.17.12；完整 Game 1.27 渲染和后续 KKWE 真实编辑均未完成。

## 原生范围和当前差异

[Game岸浪模型目录](../../../war3dll/work16_terrain_render/shore_evidence/0x6F6E4D10.json#L22)按 Water.slk 三族的原声明数和顺序构造 `dir\stem\stem%1d.mdl`；[实际选择链](../../../war3dll/work16_terrain_render/shore_evidence/0x6F718780-asm.json#L670)先用原 count 抽一个槽，[路径在 ECX 传入模型入口](../../../war3dll/work16_terrain_render/shore_evidence/0x6F718780-asm.json#L756)，[返回空时只跳该格](../../../war3dll/work16_terrain_render/shore_evidence/0x6F718780-asm.json#L770)。count=1 仍抽一次；失败不构造 world、模型、PRE2/RIBB 原型或 Stand。count=0 保早退，count<0/>2 按现固定族容量不可用，不截断或改概率。

[Game公共分派](../../../war3dll/work15_model_format_engine/notes/mdl_engine.md#L48)对岸浪的原请求 X.mdl 先试 X.mdx，再试 X.mdl，选中任一正文都走二进制；有胜出文件后坏正文不再回退。若两候选均经真实来源确认缺失则该槽原生失败；非 MDLX 文本会被二进制门拒，合法 MDLX 即使装在 .mdl 中也走二进制。实施前的[正常准备](../internal/sceneimport/import.go#L413)到[岸浪生产者](../internal/sceneimport/shore_resources.go#L216)调用 Legacy `modelRequest`，按胜出文件后缀选格式；整族任一失败则标 unavailable。完整差异、证据和真实消费链见[C审查](../tmp/r32-native-shore-20261028/c/planning-review-r0.md)和[B审查](../tmp/r32-native-shore-20261028/b/planning-review-r0.md)，不能只改后缀而漏槽、随机或资源生命周期。

Game 的一般 Stand rarity 权重运算仍有具体差异：已交[原指令](../../../war3dll/work15_model_format_engine/particle_evidence/compiled-sequence-weight-disasm.json#L22)为 `libm_sse2_pow_precise → cvtsd2ss → divss → movss`，当前[旧归权](../internal/war3/mdx/pre2_native_float.go#L42)及[岸浪Stand选择](../internal/war3/mdx/pre2_sample.go#L11)保持原 Legacy 合同。本批只在成功后保现有调用顺序和已证随机事务，不声称任意 rarity、全部 Game 动作或全局 basename 缓存一致；该具体权重/求和/Range是后续完整渲染候选。ordinary DOO出生、雾、DNC、PREM和旧水回调缺口各自分域，不作本批共同前置。

## 精确内部类型、生产入口和拒绝分类

`internal/sceneimport/shore_resources.go` 的唯一目录拟定如下；名称和字段是跨 owner 合同，不新增公开 HTTP/MCP DTO：

```go
type ShoreSlotState uint8
const (
    ShoreSlotInvalid ShoreSlotState = iota
    ShoreSlotReady
    ShoreSlotNativeRejected
)
type ShoreRejectKind uint8
const (
    ShoreRejectNone ShoreRejectKind = iota
    ShoreRejectBothMissing
    ShoreRejectNativeBinary
)
type ShoreSlot struct {
    Ordinal uint32
    State ShoreSlotState
    Reject ShoreRejectKind
    Requested, Selected string
    Format mdx.ClassicFormat
    Source ResourceSource
    Asset render.ModelAsset
}
type ShoreFamily struct {
    DeclaredCount int32
    CountKnown bool
    Fact PreparationFact
    Slots []ShoreSlot
}
// PreparedShore.Families [3]ShoreFamily
// PreparedShore在GatesKnown与Ground之间保存私有 mode shoreRequestMode
```

完整族要求 CountKnown、0≤DeclaredCount≤2 且 `len(Slots)==DeclaredCount`，槽 `Ordinal==index`；不可用族不能暴露可消费的半套。零值状态无效，不能作为成功或原拒。Ready 要求 RejectNone、真实胜出 Selected/Source、合法非零 Format 和已登记的有效 Asset；NativeRejected 的 Asset 必须为空，BothMissing 要求 Selected/Source 为空且 Format=0，NativeBinary 要求真实 Selected/Source、Format=ClassicBinaryMDX。ModelAsset 的 Definition/PRE2/Ribbon 可依法为纯效果，不能只以有无 GEOS 判断 Ready；合法但 V3 未实现的实际消费者仍为 unavailable。Family Fact 的 count 未知、合法0、容量外和资源失败不混同。删除旧并行 `PreparedShore.Models` 和只服务其内部/旧测试的 `ShoreModelSource` 死类型；键、相等比较与测试直接访问这一张有序 Slots，不新增 visitor、第二份持久表或投影分配。

请求分派、源资格和材质域是三个不同输入。建议冻结以下私有签名，并由根审其实现前最终细节：

```go
type modelDispatch uint8
const (
    modelDispatchSelectedExtension modelDispatch = iota
    modelDispatchGameShoreMDL
)
type modelRequestEvidence struct {
    Requested, Selected string
    Format mdx.ClassicFormat // 0 = 未选定
    Source ResourceSource    // 未选定为零值
}
func (i *importer) modelRequestDomain(
    profile *Profile, exact bool, domain mdx.ClassicMaterialDomain,
    gameSource bool, dispatch modelDispatch,
) (render.ModelAsset, modelRequestEvidence, error)
func (i *importer) loadModelRequest(
    profile *Profile, exact bool, domain mdx.ClassicMaterialDomain,
    gameSource bool, dispatch modelDispatch,
) (render.ModelAsset, modelRequestEvidence, error)
func (i *importer) modelGameShore(profile *Profile) (render.ModelAsset, modelRequestEvidence, error)
func (i *importer) modelReadShore(name string) ([]byte, func(), error)
type shoreRequestMode uint8
const (
    shoreRequestInvalid shoreRequestMode = iota
    shoreRequestLegacy
    shoreRequestGame
)
func (i *importer) prepareShore(p *Prepared, mode shoreRequestMode) *PreparedShore
func (i *importer) prepareWaterAndShoreWithMode(
    p *Prepared, progress func(string), mode shoreRequestMode,
) error
```

现 `model(profile)` 继续独立明确普通Game源、Game材质及现有按选中后缀分派；`modelRequest(profile,exact)` 仍明确Legacy源/材质及旧分派；两者对内部新增 evidence 可丢弃。`modelGameShore` 固定 exact、Game源、Game材质和 Game岸浪分派，正常 `prepareWaterAndShore` 固定调用 `shoreRequestGame`；`shoreRequestLegacy` 仅为明确旧域调用与现有历史测试，不从GUI或配置选择。真实生产入口在任何资源fork/水岸准备前拒绝 `shoreRequestInvalid`，`prepareShore` 对正常Game或显式Legacy都写入私有 mode；该字段占现有 `GatesKnown` 与 `Ground` 指针间的对齐空位，静态预测不增结构头，根须实际实核。源资格不由材质域推断。Game现有三编译入口、共同ClassicTarget和已有FullKey/SharedKey保持。Evidence在内部 fork 退出时带回该次真实请求、已选路径、格式与来源；在外层接纳可证拒绝槽之前，按新槽实际持有的独立内存重新报价，不能让失败模型的 cache/texture/model/source 半成品留在bank。旧两参调用的外部源码合同不变，这些生产函数均为私有内部入口。

`modelReadShore` 仅给Game岸浪模型候选，`modelRead` 和普通纹理路径原合同保留。地图`OriginalMemberSize` 必须明确 not-found 才查客户端；客户端顺序为 `HasSource→SizeSource→ReadSource`，且同一胜出归档/size/正文真实一致。坏查询、关闭、坏覆盖、来源漂移、取消或能力缺失都不能变缺席；读取时不能再走会隐去错误的 bool `Has`。只有两个模型候选都经上述链明确缺失才在Game岸浪分派循环末端产生私有 `errShoreBothMissing` 标记，并形成 `ShoreRejectBothMissing`；绝不将通用 `ErrMissing`（包括后续纹理缺失）按字符串或 `errors.Is` 一概转槽。只有原始模型正文的已证 `mdx.ErrNativeBinaryRejected` 才形成 NativeBinary；后续纹理/资源错误仍按自己的失败域。内部 Game 生产先作该入口的源/格式资格后查 cache；已命中地图或客户端的坏正文不按缺失回退。

A实现专用 `QuoteGameShoreCompile(source []byte, options ClassicCompileOptions, maxWorkSteps uint64) (RibbonCompileQuote, error)`：仅Game岸浪原模型预报价使用该入口。它与原 `QuoteRibbonCompile` 共享同一私有单遍core，以私有 classify 标志分别为 true/false，不复制parser；[根增量裁定](../tmp/r32-native-shore-20261028/root/planning-decision-r0.json)要求旧入口签名、128B Quote结构、输出/错误和时序全保，包括[R27先报价成功后reader拒绝坏SNDS](../internal/war3/mdx/snds_r27_test.go#L224)。新入口只允许 `ClassicBinaryMDX`，非Binary/无效Target、零源/短于4B及预算失败保持未标记拒绝；现有错误guard发marker时保其原Error文字，新增专用guard给明确中文原因。只对已到达且有原生证据的二进制硬拒发 `mdx.ErrNativeBinaryRejected`：[容器/固定块表](../../../war3dll/work15_model_format_engine/notes/mdx_chunks_engine.md#L11)的完整四字节非MDLX魔数、外层跨度/残尾，以及**非零** VERS≠4、MODL≠372、SEQS非132倍、GLBS非4倍、TEXS非268倍、SNDS非272倍、PIVT非12倍。零 section 原生跳handler，恰四字节 MDLX 自身是有效容器，但其余 V3 消费资格并未因此成立。缺VERS、首VERS前非空LITE本身不标原拒；仅在Quote正常返回后检查 `GameVersionAdmissible=false`，该资格判断自身不得升级为NativeReject。Quote已返回error时按实际到达的具证guard分类，不拿尚未形成的q默认false否决sentinel：例如非零坏VERS可先触发已证marker。Compile其它不支持、取消、坏读、未闭格式及预算不发该标记；有未闭错误先发生时保真实错误，不扫描后面内容伪造原拒。保旧Legacy入口和未知tag跳过。

## 缓存、信用和恢复

[现有缓存](../internal/sceneimport/classic_resources.go#L116)的键不含实际解析格式：同一 `X.mdl` 内为合法 MDLX800 的纯效果，Game按Binary成功、Legacy按Text本应拒，若先把结果放Legacy槽则后者绕过资格。内部缓存键必须包含实际Format；Game每次命中前过自己的版本/顺序和请求格式门。只有原请求/实际来源相同、实际格式相同且满足双方资格的纯效果才共享旧槽、typed指针与bank；Game独有源保独立资格槽。`X.mdx` 胜出或旧文本合法的可共享路径不因新策略多注册；两先后顺序、warm hit、失败回滚都核。原物理 `RuntimeSourceKey` 不因请求策略机械拆分；逻辑 SourceKey/FullKey、替换声明、SharedKey联合门和R29/R30已有正确域继续保留，不能删除守卫来凑共享。该方案不实现 Game 全局 basename cache。

静态按当前 amd64 布局预测，旧三组 slice头72B＋三个 Fact144B＋Models slice头24B，共240B；新三组各含 count/known及对齐8B＋Fact48B＋Slots slice头24B，也为240B。这只是字段布局预测；根的类型阶段和新CPU必须实核实际 Sizeof 与 retained，不能假定现有4096余量足够。若结构实际增大须据真实持有根计账；不为此新建回指 Prepared/Ground 的大叶或第二权威表。Slots backing及独立字符串始终按下述真实leaf另计。

每族外层 fork、每模型内层 fork继续严格接纳/退还；Ready 才注册模型/纹理/来源。已证 reject 只把该槽独立事实写入外层，失败 sibling 不改变原目录和随机范围；其它错误仍按当前 family unavailable/实际所需族错误与取消合同处理。引用目录和slot/source字符串归现有[model bank与receipt](../internal/sceneimport/model_budget.go#L43)：在 make/copy 前预扣真实 workspace，按 `cap×Sizeof`、独立字符串存储和叶身份入 retained，checked溢出/限额；成功typed与纹理已入账的真实分配去重，同内容不同实际分配不合并。`freezeModelColdReceipt → VisitModelColdAllocations → modelColdCredit.keep → sceneCold → currentColdCounter` 将叶带入真实首开、暖恢复和scene退休；旧新真实目录并存各计一次，不把错误正文常驻。

app 的 `preparedEffectModels`、`checkPlannedCold`、冷/暖 `quoteRibbonConstruction` 只枚举 Ready，绝不能把空Asset送入旧报价。`planChunk` 借 Slots，声明数非零的格必须保留，即使全部为 reject；`constructShore` 先 `Range(0,len(Slots))`，选中 reject 即 continue，成功才 World/construct/Stand。预扣不为报价先抽签；取消或预算失败在事务提交前退回随机，作者已提交后的GPU失败沿既有作者及CPU事件合同处理，两个失败域不混同。

`shoreCatalogKey/sameShoreResources` 显式将私有mode序列化并比较（JSON不会自动包含私有字段），再按族count/known/Fact、槽ordinal/state/reject/请求/胜出/格式/来源及Ready资产身份有序比较；`sameEffectCatalog`、Scene源/代次和联合定义守卫保持。相同Doc暖恢复复用原 effectDocument、clock、随机和原型，不重选；状态/来源或count改变拒绝并保旧态/旧flight。effectDocument仅借同一不可变shore目录、plannedShore仅借slice头，不在 `effect_frame.metadataBytes` 二次计cold叶；若实际改为复制，必须先增加实际元数据报价并重新裁路径。真实信用测试须走producer→receipt→keep，手造 `PreparedShore` 只能验证局部随机。

## 25个跟踪路径与分工

[根整批实施授予](../tmp/r32-native-shore-20261028/root/implementation-grant-r0.json)限定以下25路径；版本三处同步0.17.12，实施进度与验证结果只见唯一当前表。

| owner | 精确候选路径 |
|---|---|
| A，3 | `internal/war3/mdx/ribbon_compile.go`、`ribbon_types.go`、新`ribbon_native_load_r32_test.go` |
| B，3 | `internal/render/renderer_r13_gpu_test.go`（旧槽访问类型迁移）、`scripts/build.ps1`、`build/windows/version.rc` |
| C，7生产/版本 | `internal/sceneimport/classic_resources.go`、`model_budget.go`、`shore_resources.go`、`terrain_policy.go`；`internal/app/effect_resources.go`、`shore_runtime.go`、`types.go` |
| C，2新测试 | 新`internal/sceneimport/shore_game_r32_test.go`、新`internal/app/shore_game_r32_test.go` |
| C，5旧测试迁移 | `internal/sceneimport/shore_resources_test.go`、`shore_height_history_test.go`；`internal/app/effects_integration_test.go`、`ribbon_publication_test.go`、`special_author_test.go` |
| C，5维护 | 本计划、`docs/CONSTRUCTION-PLAN.md`、`docs/INTERFACES.md`、`docs/RENDER-BEHAVIOR.md`、`README.md` |

旧真实文本岸浪高度历史夹具显式走 `shoreRequestLegacy`，不改文本为MDX冒旧合同；普通Prepare测试另直接证Game默认。R13 GPU文件只迁移目录读取，不运行其大矩阵或旧hash守卫。局部新fake放新测试文件实现严格三项来源能力；若确需改共享fake或增邻文件，先报告根。无renderer生产、shader/SPV、FW、作者协议或编辑功能改动。

## 13主及真实producer门

四包类型为mdx/render/sceneimport/app；CPU与race仅三包、精确3新＋10旧＝13主。各新主直接子字面：

- `TestR32GameBinaryLoadRejectionClassification`：`binary_magic`、`binary_container_span_and_tail`、`nonzero_fixed_sections`、`empty_and_zero_section_boundaries`、`game_version_and_consumer_rejections`、`budget_and_target_precedence`、`text_quote_legacy_boundary`、`valid_geos_pre2_ribbon_and_legacy_errors`，共8。
- `TestR32SceneImportGameShoreRequestsSlotsAndRecovery`：`dispatch_mdx_priority`、`binary_mdl_game_legacy_and_two_orders`、`text_mdl_native_reject_legacy`、`strict_absence_and_bad_source`、`native_reject_vs_unavailable`、`pure_effect_format_cache_and_identity`、`ordered_slots_fork_and_credit`、`formal_prepare_and_recovery`、`explicit_legacy_shore_contract`，共9。须有真实loader/fork与正式Prepare/Native/规则接纳/同Doc恢复，信用从真实receipt而非手造Prepared取证。
- `TestR32ShoreSlotsRandomLifecycleAndRecovery`：`zero_count_no_draw`、`one_reject_consumes_range_only`、`two_slots_draw_before_qualification`、`ready_fx_shares_prototype_and_stand`、`budget_failure_and_transactions`、`dirty_shore_history_and_old_bundle`、`same_doc_recovery_and_catalog_guards`，共7。旧frame与作者已提交后GPU失败分别验证，不把CPU事务失败混为一类。

直接旧主：mdx `TestR30GameSourceVersionAdmissionAndOrderedLightQuote`、`TestR27SNDSSourceFailurePropagationAndValidConsumers`（新专用入口与旧Quote共同core提炼的直接兼容门）；sceneimport `TestR13ShoreColdZeroVariantsDryFailureAndOriginalGlobals`、`TestR13PureEffectsEmitterTexturesRuntimeSourceAndMeshReplacement`、`TestR13TrustedProfilesAndActualNeededShoreFamilies`、`TestR16SceneImportRibbonCreditBeforeReadAndDecode`；app `TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort`、`TestR13ShoreLocalRebuildPureGeometryAndBudgetRollback`、`TestR16ControllerRibbonCrossDocOwnersAndWarmRecovery`、`TestR29EffectsMaterialDomainCrossSourceAndWarmRecovery`。旧纯FX格式/原型共享和真实信用是直接依赖，renderer生产未改，不扩其旧CPU/GPU集合。

独立CRT字面先按已有`state=state×214013+2531011`、`(state>>16)&32767`推导并由A复核：seed0前两数38、7719；seed1前三数41、18467、6334。单reject count1先消费38、后续peek7719；双槽[reject,ready]的seed0选reject、seed1选ready。ready用仅GEOS且唯一Stand rarity0、无FX的明确夹具时，除首次选择外成功Stand另抽一次，后续peek6334；不能让这些字面复用被测函数算expected。FX原型/clone的独立抽数另按真实受信夹具核，失败槽不新增它们。Game一般rarity位级差异不借该控制例冒已修。

根在完整实现和静态复核后，串行保存计划＋完整实施首检查点，再集中执行四包类型、精确13主/3包CPU和fresh race；CPU上限3分钟、race10分钟，逐包原始终态、逐主/子、0skip、失败保原。仅真实产品帧/PNG承证，未改renderer生产不新增GPU主；不能以测试/图片冒Game原机配对或完整目标通过。

## 独立新图、公开岸格维护、保存和冷开

[R16冻结fixture](../bin/0.17.0/acceptance/r16-http-input-session-r1/fixture.json)及[Water.slk原文](../bin/0.17.0/acceptance/r16-http-input-session-r1/sources/0000.slk)保原，Water.slk为客户端实际胜出原文12863B；W3E主tileset L、LSha原三族count=1，原岸格12个、族8/0/4。原map已有三条shoreline0.mdx，不可用旧stem伪造.mdl反例。

A后续以冻结正文为基础，仅改LSha的shoreDir及S/OC/IC stem：S使用新文本stem，OC/IC共用另一新二进制stem，count仍1/1/1。新图只添 `TerrainArt\Water.slk`、文本 `S0.mdl` 和含有效MDLX的 `IC0.mdl` 三正文；具体目录/stem由事前oracle明确，原18正文与512B前缀保护，预计23总/21正文/2内部。文本来自既冻 `R16\text.mdl` 538B，二进制来自`R16\plain.mdx` 1237B及原贴图；后者只有一个Stand且rarity=0，不能推任意rarity。独立工具必须先核新同名MDX在map及**全部客户端**严格HasSource明确缺席、坏查询不冒缺席，并分别核MDL实际map胜出、正文、Size/Read来源及全文。source或输入未知即停止，不从产品got倒填。新增图和gold只由完整实施授权后的A在 `bin/0.17.12/acceptance/` 全新槽生成和审计。

公开流程复用R16侧车的既有笔刷及R31的身份、frame、Save与Stop工具，不增新框架：Open并完整分页核8作者、profile及每Doc exact Handle/Asset/SourceKey，`brush.begin` 用plateau/size2/square与当前真实RulesID，唯一 `brush.stamp` 的Sequence1、World=[512,768]、Shift=false；`brush.end` 的LastSequence1/Cancelled=false，随后Undo/Redo。同一Stamp的[原执行和封历史合同](../internal/editdoc/brush.go#L243)不要求第二次stamp。A独立复核旧事前冻结投影：该首次stamp只改变(13,13/14/15)三个完整7B点（index234/251/268），原岸格12→10、族8/0/4→6/0/4；按现height.go的直接dirty规则，涉及chunk为(2,2)、(3,2)、(2,3)、(3,3)，岸格均在(3,3)。R32 S槽全拒后对应构造实例仍为0/0/4，只是独立推导，实际scheduled动作与维护事件仍须本版执行核对。A须在产品运行前独立冻结 `289×7` 的cold/after/undo/redo四态、实际cell/slot/mask、DirtyShoreline及同chunk维护预期。不能再执行旧第二stamp把所有岸格变干，也不能用 `edit.Height` 的Legacy raw入口假定湿岸可写；真实source/资格、单stamp End/Redo与产品完成仍须本版执行。

待真实后继M/Scope/History维护完成、确认 `pathing.touched` 与同身份 P1 后，再按A事前独立计算的P1完整WPM预期执行同Doc recover、新Scene/Receipt及唯一暖PNG；逐状态核作者/岸浪目录和实际成功consumer，截图身份与较新Ready样本分域。Save1到新副本，独立审计 `Written` 与 `ByteChanged` 分别对照已冻W3E/WPM写集及全文，不预填WPM必变或只写W3E；原8作者/DOO及两个岸浪成员不变。不得从Save后got派生WPM expected，也不能照搬旧R16 partial投影中的DOO（当时已做别的作者动作）。

主实例完整OS/service身份StrictStop后，同一实际EXE真新PID/FILETIME/session冷开已审保存副本，核8作者、保存地形、当前Game岸浪新帧/唯一冷PNG，Save0并严格Stop。R005跨Doc profile全等，原R006混合RIBB的Asset/ModelSourceKey允许按实际归档变化，R008仅ModelSourceKey可变且Asset须等；不要求键必变，每Doc内 exact Handle与其 profile 的Asset/SourceKey强绑定，SourcePath必须是实际输入/保存副本。根查看两图，状态、截图和source证明分层；公开DTO不直接回读槽、格式或随机。

复用[R31侧车](../tmp/r31-native-appearance-20261028/c/http-r0/README.md)与原进程/时钟helper最小适配本轮目录及旧R30跨Doc混合资源合同，保旧原件和失败记录。以成功 `launch.json` 与 seed-window 身份推进，不把外层exec仍running误判为launcher卡住；见[R31更正](../tmp/r31-native-appearance-20261028/root/launch-observation-correction-r0.json)。历史R25两次清理审批只返回blocked by policy，本轮不重试、不绕过。

## 资源、成本和证据边界

本轮 tmp 全组上限96MiB；独立EXE、测试二进制、Go-work、派生图、保存副本和PNG分别入 `bin/0.17.12/` 全新槽并单独记账，不覆盖旧件。来源门按实际提交、路径、大小与mtime核对，不计算文件hash；工具环境须显式项目telemetry/off并核实际Go环境。输入/保存审计复用R31独立工具的只读原包→写句柄仅Upsert/Close→重开全文审查，另对新两个MDX候选做真实严格缺席证明。正式金值、输入、命令/耗时和实际结果只能在根执行前冻结并记录，不能从本计划预填。

[R31实际汇总](../tmp/r31-native-appearance-20261028/root/verification-summary-r0.json)：四包类型约2.12/12.24/6.02/6.41秒，10主CPU约8.90秒、race约52.19秒；GPU编译/进程约2.41/2.75秒，暖/冷HTTP约5.75/3.84秒，均是旧范围而非R32预测。B对三路径与runner最小适配估30–60分钟，C对槽/严格读取、测试和HTTP侧车适配估2–4小时，均未测人工估计；A独立输入、真实运行及峰值目前未知。不新造分批归并、GPU矩阵或新的作者/身份框架。

本合同不宣称原生实机配对像素、真实显卡物理内存峰值、正常GUI Close/device-loss、全局模型cache或完整 Game 动画。完整目标先继续渲染一致，之后才做 KKWE 真实编辑；局部待证不扩成全项目共同前置。

## 2026-10-28：首轮真实Open失败后的派生时基修复追加

本节是完整实现检查点之后、集中验证阶段的增量授权，依据[根修复授予](../tmp/r32-native-shore-20261028/root/renderer-time-repair-grant-r0.json)与[A时基审查](../tmp/r32-native-shore-20261028/a/shore-time-contract-review-r0.json)。前文原计划及旧13主／3包、renderer生产未改的记录保其形成时范围；以下仅替代本次修复所涉写集与后续集中验证范围，不回填通过。

首轮真实Open主作业失败，首因见[原始stderr第40行](../tmp/r32-native-shore-20261028/c/http-r0/launch/r32-http-main-r0/process.stderr.log#L40)与[失败后公开状态](../tmp/r32-native-shore-20261028/root/http-open-failure-state-r0.json)：无RIBB岸浪派生mesh的实例`Time.GlobalElapsedMS`被要求等于整帧文档global。实际相机Present为true，Ready样本3的global为267ms，失败样本4的文档global为300ms；33ms经原水float秒再乘1000截断可得32ms，实例局部累积可为299而文档为300。299是已核源码算术的可达解释，公开DTO未直接采到逐模型局部Time，不能写成实采值。stderr第42–43行的“已有未呈现作者尾部”是后继失败，不能替代首因或将failed记作通过。[原驱动失败](../tmp/r32-native-shore-20261028/root/http-main-r0/failure.json)与[C只读审查](../tmp/r32-native-shore-20261028/c/http-failure-review-r0.json)保原；失败实例已按[StrictStop原件](../tmp/r32-native-shore-20261028/c/http-r0/stop/r32-failed-main-stop-r0/summary.json)核OS／service身份后受控停止，该结果不冒正常GUI Close或device-loss验收。

本次保旧无RIBB岸浪以`waterIncrement`推进实例`sequenceElapsed`及原local／GLBS适配，不把文档global塞入`effect_frame.go`，不改水delta的float换算、动作、冻结、随机或暖恢复。B只撤销`derived.Time.GlobalElapsedMS == frame.GlobalElapsedMS`的错误统一假设，保`NativeCamera.Present`、当前Doc／scene／simulation／sample、模型id／generation／source／ordinal及全部`PrepareSampleKey`、`Sample`和digest校验；普通DOO原同域时基校验不改。实际含RIBB仍由已有model-owned publication及逐GLBS强绑定提供共同GEOS／PRE2／RIBB采样。保旧无RIBB适配是当前V3兼容合同，不等于一般Game GLBS原机producer已证；本修不扩成完整Game控制器／clone／pause／重置等价结论，也不以真实正例“没有GLBS”作为前提。

本次增量白名单仅B的`internal/render/pre2_derived.go`、新`internal/render/derived_timing_r32_test.go`，以及C对本计划的末尾追加；临时runner另为新`tmp/r32-native-shore-20261028/b/run-related-r1.ps1`。C不得修改app／sceneimport、原两份R32测试或其它维护文件。原[runner](../tmp/r32-native-shore-20261028/b/run-related.ps1)、所有旧结果、输入图、独立gold及首轮失败冻结；新runner使用新槽并如实记录来源，不覆盖或回填旧记录。

新增唯一renderer消费者主为`TestR32DerivedClassicTimingContract`，验证合法无RIBB派生模型可以保不同于文档global的实例时基，并核实际局部／GLBS轨道采样及相机、来源、代次、旧帧与普通DOO原同域拒绝门。后续集中CPU／fresh race由旧13主／3包加为14主／4包，类型仍为mdx／render／sceneimport／app四包；不加GPU新主或无关旧回归。owner只做格式及适用AST静态核，Go／测试／产品／HTTP／进程仍由根集中执行。修复和静态交接不代表集中验证通过；实际新构建、原公开维护／保存／冷开与帧证据仍待根执行并按真实来源记录。
