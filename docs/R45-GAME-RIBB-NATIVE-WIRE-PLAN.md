# R45：Game RIBB KRTX原生整数wire完整施工计划

目标版本0.17.24。本页、接口、指定白名单及25主97直接子／9组已由根审定；持久夹具与唯一测试选择已[静态审定冻结](../tmp/r45-game-ribb-native-wire-20261029/root/independent-fixture-and-selection-review-r0.json)。当前状态和实际构建来源只见[施工表](CONSTRUCTION-PLAN.md#当前状态)；计划与完整实现通过源审后保存第一检查点，修复与集中验收另存第二检查点，不单独提交计划冒实施。

## 1. 证据、问题与范围

[R44限定验收](ACCEPTANCE-0.17.23.md)证明raw1的KRTX实际消费，不能推出raw2／3的原生wire。R44后[已收的三整数reader及矩形](R17-EXISTING-EVIDENCE-INTAKE.md#2026-10-29晚间-r44-krtx补证已收与后继边界)给出83A360按count×8读键、83BAB0／83B970按8B分配和搬运；95D430矩形裸值为(0,0,1,1)。R44只读采纳形成时unitRect的有限验证，不回填原机配对像素或全DWORD结果。

当前`parseTracksWithBudget`及报价预扫按mode2／3为KRTX计算16B，原生Game的8B输入因此可能在正式编译前拒绝或错读后续轨。修复范围是**Game二进制RIBB的KRTX原生读取、同策略报价及真实资源到消费者闭包**；不能因共享reader扩到KMTF或其它整数轨。现`ParseSource`、`QuoteRibbonCompile`、`CompileClassicGameNodeArithmetic`、`CompilePRE2Game`、`CompileRibbonGame`及其typed16语义保留；旧R44 typed2／3测试和预期保留。普通Game与特殊Game岸浪生产明确选新原生策略，不靠文件扩展名、解析失败或来源猜测进行8B／16B回退。

true MDL由`CompileMDL`产生既有typed16经典中间表示，再由旧文本桥解析；新Game入口接收MDL时保该桥及原文本身份，不把内部字节误作原生8B。岸浪的特殊`.mdl`请求仍按其已有二进制分派规则执行，不能把它冒成普通文本MDL。

双解释的静态见证可直接置于合法RIBB属性区，小端DWORD顺序如下；`KRHA`为其四字节tag，`ffffffff`为−1，`3f800000`为float32的1：

```text
KRTX 3 2 ffffffff  fffffffe 1  ffffffff 2  0 3
KRHA 1 1 ffffffff  0 3f800000
```

native8为KRTX `[(-2,1),(-1,2),(0,3)]`及KRHA `[(0,1.0)]`，2轨4键；typed16为KRTX `[(-2,1),(0,3),(1,ffffffff)]`、无KRHA，1轨3键。改mode3同理。以VERS800、合法节点／PIVT／MTLS／TEXS、Stand−2..1和合法GLBS等完整母本构造后，frame−1的Game slot预计分别为2／1。此时仅为源码与布局推演，**完整模型双编译、公开链和消费尚未执行**；独立构造和验证均须事前冻结，不由got反求。

## 2. 接口、读取与身份

以下名称和签名已由根审定、尚未实现；旧接口原签名与行为不替换：

```go
QuoteGameNativeKRTX8Compile(source []byte, options ClassicCompileOptions, maxWorkSteps uint64) (RibbonCompileQuote, error)
CompileClassicGameNodeArithmeticNativeKRTX8(source []byte, options ClassicCompileOptions) (*ClassicDefinition, error)
CompilePRE2GameNativeKRTX8(source []byte, options ClassicCompileOptions) (*PRE2Definition, error)
CompileRibbonGameNativeKRTX8(source []byte, options ClassicCompileOptions, budget RibbonCompileBudget) (*RibbonDefinition, error)
```

普通Game报价、特殊`QuoteGameShoreCompile`及三个Game native8编译入口对同一二进制输入采用同一KRTX读取策略；特殊岸浪仍保R32已有已证native拒绝分类，不把一般解析失败降格为缺失。报价在分配前按所选策略扫真实记录跨度与键数，不吞掉短读、非法mode或后继轨；它沿现有预扫语义，**零count可能通过预扫而由后续parser拒绝**，不得提前改成另一层错误或用报价成功冒完整结构／消费者资格。编译沿同一次可信策略；坏RIBB沿既有HANIM／实际消费者门传播，不把错误变为缺失、可用PRE2或成功源。MDL选择仍由真实读取器及既有分派合同确定，不按魔数或请求后缀猜两种整数布局。

`RibbonCompileQuote`新增`NativeKRTX8Layout bool`：仅本次native二进制预扫在**真实RIBB属性轨区**遇到结构可读的KRTX mode2／3头时为真；旧typed报价、MDL、无KRTX及mode0／1为假。node、MTLS或其它section中的同名伪tag不置此标志、不按KRTX原生规则改stride；最终仍按该区原有tag资格拒绝并依既有错误边界传播。RIBB内即使零count被预扫接纳，也须由parser按旧门拒绝。仅报价成功后可消费该标志，表示**可能存在版式差异**，不证明完整解析成功、两reader均能接纳或两正文一定不同。native键循环每项只读frame和完整DWORD值，不读切线，保源raw mode；C在缓存查询前使用标志：真时不借typed纯FX槽，native结果也不放入可被typed借用的槽；假时维持既有共享和双请求顺序。不能将Game view写回Legacy canonical、因同源路径忽略真实字节身份，或以失败为理由尝试另一reader。

设R44现有Ribbon定义公式结果为`base32`。仅新native8 MDX且上述标志为真时，物理定义键为：

```text
SHA256(UTF8("game-ribb-krtx8-wire-v1") ∥ 00 ∥ 01 ∥ base32)
```

ASCII marker23B、前缀25B、完整输入57B；须依现产品Identity语义计算，禁止拿文件hash作来源核对。其它输入及旧typed定义键保持，不因解析ABI统一拆分raw0／1、无KRTX或MDL。`SourceAssetParseABI`依`source_asset.go`既有规则从2增至3，即使旧`ParseSourceAsset`默认不变；Classic／PRE2／Ribbon各编译ABI保持1，该常量不能替代上面的物理Key。R30一处、R39一处、R40两处旧固定ABI断言仅作2→3机械适配，其旧数学和gold不改。

同一native Game实际源的普通／岸浪仍共享真实RuntimeSourceKey、PRE2定义与原型；不能按reader标签整体拆RuntimeSourceKey，否则混合PRE2会重复注册原型并改变CRT。native定义Key不同的source自然进入canonical AssetKey；Game逻辑source、R44 RT1／RS1／RV1／PV1及同Doc目录仍依真实消费者生成。`retainModelSourceOrder`、`sameEffectCatalog`、renderer同runtime联合定义／publication／snapshot强门、原有排序与旧flight引用保持。本轮没有生产路径同时装入同源两reader：若将来需要该能力，另审纯FX缓存、GEOS排序、Ribbon物理原型及PRE2随机语义；本轮不得声称已经支持，也不提前重构。

## 3. 预算、作者与恢复

报价依实际native／typed扫描到的轨和键计入现`RibbonCompileQuote`，source和全部整数运算继续受长度、上界及溢出检查。新增bool拟复用现末尾padding，仍须实际核`RibbonCompileQuote` 128B及字段offset；R30／R32既有布局断言保留。新native差异Key额外57B摘要工作须在`WorkStepsUpper`加57并检查溢出；旧typed、MDL、无KRTX及mode0／1不加。上述双解释见证依现公式、相对typed的逻辑上界差为ParseWorkspace +168、Retained +432、WorkspacePeak +1032、WorkSteps +59（轨数+2及摘要+57）；这些是**逻辑报价**而非CPU实耗或物理内存。完整夹具经事前审定后以两种报价和实际分配核对，不改变峰值公式掩盖少报。

冷源沿已有`modelRead`尺寸／真实来源、resource fork、`modelStage`预扣和actualTyped上界；候选失败不接纳半成品，也不将坏资源降格为缺席。R44五域、实际pose报价、Node/PRE2/RIBB publication、构造顺序和CRT事务保持；native解析不应新增pose、抽样或随机数。

普通与真实岸浪引用相同实际源时，应在真正`ProcessRuntime`验证同一PRE2原型、每真实实例原有clone与随机调用顺序；B底层renderer helper不冒该证明。同Doc恢复保作者、完整来源／Key／域、clock／hint／旧尾及已接纳publication；pending／reframe不推进pose，旧flight按持有引用退休。跨新Doc或同EXE新PID从保存副本冷建，不要求复现暖态运行历史。现单目录候选复制、根访问、计费及释放保持，若直接测试发现实际生产触发与本合同不同，先交根裁定，不能放松强门。

## 4. 实现白名单与所有权

以下白名单已由根审定，夹具及选择已冻结；接口归A，renderer及构建归B，宿主／资源和文档归C；根裁接口、审源、集中验收并串行Git。进度只见施工表，变动超出表格先协调，不扩为整仓维护。

| owner | 路径 | 限定职责 |
|---|---|---|
| A／产品 | `internal/war3/mdx/animation.go`、`mdx.go`、`legacy_effects.go` | 按受信入口分派KRTX wire；旧公共reader、MDL内部桥、KMTF和其它轨保持。 |
| A／产品 | `internal/war3/mdx/classic_definition.go`、`pre2_definition.go`、`ribbon_compile.go`、`ribbon_types.go` | 新报价及三编译入口、单策略传递、差异标志、57B Key和准确预算；不改旧Game入口语义。 |
| A／产品 | `internal/war3/mdx/source_asset.go` | `SourceAssetParseABI` 2→3，旧默认入口行为不变。 |
| A／测试 | 新`internal/war3/mdx/krtx_native8_r45_test.go` | 新原生mode2／3、相邻轨／截断、双解释、报价、旧typed／MDL／KMTF及身份回归。主／直接子和持久独立expected已静态审定，实际执行见施工表。 |
| A／测试夹具 | 新`internal/war3/mdx/testdata/r45_krtx_native8_reference.json` | 沿项目testdata约定，提交本轮无法从已提交文件重建的精简合法样本和独立预期；不复制原地图或R44大原件。 |
| A／测试 | `internal/war3/mdx/version_r30_test.go`、`classic_geos_sort_key_r39_test.go`、`classic_texture_arithmetic_r40_test.go` | 四处SourceAssetParseABI固定断言机械改3，不改旧预期或历史原件。 |
| B／构建 | `scripts/build.ps1`、`build/windows/version.rc` | 0.17.24版本、EXE名及CLI／PE／路径守卫一致；保新槽与来源门。 |
| B／测试 | 新`internal/render/ribb_native_integer_wire_r45_test.go`、`ribb_native_integer_wire_r45_gpu_test.go` | 仅新增直接消费／身份与唯一GPU；生产renderer强门、排序、shader和旧R44测试不改。 |
| B／测试启动器 | `internal/render/renderer_gpu_test.go` | 只给既有`startGPUScene`增加可选Open前观察hook：R45需旁录真实CreateTexture传给FW的sampler请求并关联实际纹理ref；不设hook时保原启动行为，不改生产renderer。 |
| C／产品 | `internal/sceneimport/classic_resources.go`、`internal/app/types.go` | 生产Game新报价／三入口与纯FX缓存分域；应用版本0.17.24。现宿主原型目录和编辑保存代码不预先改。 |
| C／测试 | 新`internal/sceneimport/ribb_native_integer_wire_r45_test.go`、`internal/app/ribb_native_integer_wire_r45_test.go` | 两Game生产源、两个纯FX缓存请求顺序、源身份／预算、实际PRE2原型及CRT、作者／Abort／暖冷恢复。 |
| C／测试修复补授 | `internal/sceneimport/source_version_r30_test.go` | 仅给已选`game_and_legacy_mixed_geos`的同源逻辑身份断言补齐现行PV／RV／RS／RT包装，保共享源、版本及其他原有门；形成时`sourceRecords`不改。 |
| C／文档 | 本页、`docs/CONSTRUCTION-PLAN.md`、`docs/INTERFACES.md`、`docs/RENDER-BEHAVIOR.md`、`docs/EDIT-SAVE-DEPENDENCIES.md` | 本次仅更新上述五页状态；R17、R44及更早已封报告／计划只读。 |

本轮不改`internal/render`生产实现、`internal/app`原型／随机／恢复生产实现、GUI、HTTP／MCP协议或保存writer。若正式源审发现必需改动，先以实际调用链和失败后果交根审，不靠假想并行路径预加防御。

## 5. 事前输入与有限CPU／race

A独立冻结合法native mode2／3各两8B键、单／多键、邻接KRHA及末尾轨、截断和上面的双解释完整模型；先核实际长度、tag、signed frame、value、全局／序列与独立预期，合法输入必须到目标断言。按真实编译入口分别比较解析结果、Quote、经典／PRE2／Ribbon及最终slot；不得用一方got回填另一方。保留旧R44 `typed_mode2/3`、raw0／1、true MDL Hermite／Bezier内部桥、KMTF邻域与受影响原调用。

优先复用仓内已提交的R44公开测试入口及适用母本。由于R44现有独立表位于`tmp/`，新R45直接回归不得以它作为唯一不可重建的数据源：无法由已提交文件重建的少量完整mode2／3、typed及双解释原始样本与对应独立expected已置于上表testdata JSON，以base64表示MDX字节并记录字段、结构、参考来源与预期的独立形成方式；严格限定为本批所需，不复制大原件。源作者与根已在产品got之前静态审定该持久夹具，随计划和实现检查点保存；此审定不代表完整解析、产品消费或测试通过。新测试从仓内夹具读取，不锁特定机器mtime或依赖丢失的`tmp/`；运行时仍记录实际提交、路径、大小及mtime。旧R44测试保原来源和边界，不借新样本改写旧结论。GPU／HTTP单次输入与图像oracle仍须在各自首次执行前按工具、来源门独立冻结，不要求把大包或PNG纳入提交。

C通过同源普通／岸浪Game实际请求、pureFX两加载顺序及受影响／不受影响样本核缓存资格和物理Key；双reader测试只核隔离、不得将其拼装成已支持的生产同runtime场景。宿主定向核混合PRE2同源原型／CRT、真实作者／历史、Abort、pending、暖恢复与冷Doc。以下四包选择已由根审定：25主97直接子＝新4主19子＋旧21主78子，9组；[唯一选择表](../tmp/r45-game-ribb-native-wire-20261029/root/selection-plan-r0.json)和持久独立夹具已静态审定冻结，这是选择，不是执行结果。新直接子均不得新增嵌套；旧完整主保原直接子和更深叶，不重命名或放宽。

同一实际源的普通／首个按ModelInstanceID排序的岸浪，除共享原型及完整CRT总抽数外，另核[事前独立随机顺序预期](../tmp/r45-game-ribb-native-wire-20261029/root/pre2-random-order-oracle-r0.json)：安装前seed1的前12词与固定序列一致；500ms两实例均须有真实pose及一个Live、PoolSlot8，Age位字分别为`0x3ef3048a`／`0x3ea64735`。该预期由R13独立随机字节表及CRT公式推导；若Stand先于岸浪clone，后者位字为`0x3eda7089`而总抽数不变。前提是否实际可达留待集中执行核实，不能以got回填。

| 包／执行组 | 固定主与直接子 |
|---|---|
| mdx-full | 新`TestR45GameRIBBNativeKRTX8WireAndIdentity`，8子：`native_wire_modes_and_adjacent_tracks`、`section_scoped_policy_and_flag`、`quote_parser_boundaries_and_shore_classification`、`same_raw_dual_interpretation_and_key`、`work_quote_budget_and_layout`、`shared_readers_retention_and_dependencies`、`legacy_game_typed_mdl_and_kmtf`、`native8_ribbon_runtime_selected_value`；旧完整`TestR44GameRIBBTextureSlotExecutionAndClosure` 14子、`TestR32GameBinaryLoadRejectionClassification` 8子。 |
| mdx-partial-r30 | `TestR30GameSourceVersionAdmissionAndOrderedLightQuote/identity_snapshot_and_layout_budget`。 |
| mdx-partial-r39 | `TestR39GameGEOSSortCenterSourceAndIdentity/mdl_and_source_asset_private_copy`。 |
| mdx-partial-r40 | `TestR40GameTXANArithmeticAndProofClosure`仅`entrypoints_domains_identity_and_shared`及`layout_retained_quote_and_no_state`。三个partial组合计四子，覆盖四处ABI断言；每组只含一个主。 |
| render-full | 新`TestR45GameRIBBNativeIntegerWireConsumersAndIdentity`，4子：`native_8b_mode2_mode3_snapshot_and_draw`、`same_game_raw_mixed_pre2_identity`、`incompatible_runtime_source_is_rejected`、`publication_warm_recovery_and_old_flight`；旧完整`TestR44GameRIBBTextureSlotConsumersAndIdentity`、`TestR43GameRIBBScalarsConsumersAndIdentity`、`TestR16RibbonFrameBundleIdentityAndAtomicity`、`TestR16RibbonFlightsCompletionAndWarmRecovery`、`TestR16RibbonBudgetAndGPUPrepareFailure`、`TestR16RibbonWorldStripWORDAndConstantColor`、`TestR16RibbonGXMaterialStateAndSourceReplacement`，7主15直接子。 |
| scene-full | 新`TestR45SceneGameKRTXNativeWireLoading`，4子：`native_ordinary_and_shore_same_source`、`pure_fx_dual_reader_cache_two_orders`、`raw01_mdl_kmtf_legacy_sharing`、`source_budget_failure_and_warm_recovery`；旧完整`TestR44SceneGameRIBBTextureSlotViews` 2子、`TestR32SceneImportGameShoreRequestsSlotsAndRecovery` 9子、`TestR16SceneImportRibbonPureMixedAndSpecializedSources` 6子及`TestR16SceneImportRibbonLayersReplacementMipsAndSourceIdentity` 0子。 |
| scene-partial | `TestR30SceneImportSourceVersionConsumersAndRecovery`仅`game_and_legacy_mixed_geos`、`pure_fx_bidirectional_cache`、`malformed_source_fork_rollback`、`ordered_lite_quote_and_budget`、`same_doc_recovery_and_source_drift`。 |
| app-full | 新`TestR45HostGameKRTXNativeWireLifecycle`，3子：`mixed_ordinary_shore_pre2_prototype_and_crt`、`author_undo_redo_abort_pending_and_warm`、`new_doc_cold_resource_identity`；旧完整`TestR44HostGameRIBBTextureSlotLifecycle` 2子、`TestR33GameShoreStandSelectionAndRecovery` 6子及`TestR16ControllerRibbonPostorderTickAndMixedPublication` 5子。 |
| app-partial | `TestR37HostGameNodePublicationAndRecovery`仅`candidate_abort_pending_and_physical_rng`及`author_warm_cold_and_save_boundary`。 |

每包每mode只编译一次，CPU与fresh race各实际执行上述9组：四包full各一组、mdx的三个单主partial各一组、scene与app各一个单主partial。逐主／直接子／terminal核exit、fail、skip及race日志；完整旧主的具体叶与分层选择已由根静态审定，实际runner及matcher仍须按冻结选择和来源门核准，材料不齐不执行，不用跨层regex掩盖缺项。复验只针对实际失败及受影响范围，失败先收齐定位。沿R44预算CPU180s／race600s／GPU180s，编译另计；R44实测执行分别12.8963908s／58.9734754s／3.0395512s，仅供选择和复用成本比较，不作为R45通过或耗时预测。只跑直接受影响集合，不跑整仓／FW或旧大矩阵。

### 首轮CPU结果与限定修复

根以来源`5d50c95ba3979a5e64c92dc51bd4220e53434943`执行[CPU首轮9组](../tmp/r45-game-ribb-native-wire-20261029/root/cpu-r2/summary.json)：22／25主、94／97直接子通过，3主3子失败，skip为0；失败后续断言不视为通过。正式产品构建、fresh race、GPU、HTTP、保存及冷开仍未执行。唯一选择、旧sourceRecords、独立夹具及旧gold保持；修后根核实际来源并按三个失败主重置子项，限定复验失败及直接影响，不把两批拼成一次完整运行。

根已裁定仅修三个测试，不改生产门或删断言，实际进度见[施工表](CONSTRUCTION-PLAN.md#当前状态)：

- 新scene测试的`native_ordinary_and_shore_same_source`在`.mdx`缺席时调用的客户端夹具缺严格来源能力；fallback改用既有`r32ShoreImporter`，通过严格来源接口明确查询夹具中的客户端缺席，再按既有二进制分派核`.mdl`候选，保普通／岸浪同源和mode2／3断言。
- 旧`internal/sceneimport/source_version_r30_test.go`的`game_and_legacy_mixed_geos`仍将Game逻辑源期望停在N(S(M(L)))；按现行合同及已有独立helper依序补PV、RV、RS、RT，保SharedKey、RuntimeSourceKey、版本、缓存及其他原有断言。该源是冻结选择表所列旧文件，本次为白名单新增的限定变动。
- 新app测试的`author_undo_redo_abort_pending_and_warm`在首次作者更新后未承接完整同体地形镜像，Undo桥接触发版本冲突；保`TopologyReady`，沿既有CPU接纳顺序承接Terrain、Blight、Native及作者镜像，核同Doc／revision／Order与运行体一致，再继续Undo／Redo、Abort、pending及暖恢复原断言。此处只模拟CPU接纳，不冒真实GPU Apply。

## 6. GPU与公开作者、保存、冷开

B唯一GPU主`TestR45GameRIBBNativeIntegerWireGPU`、0直接子：两个A事前冻结的独立MDX raw，分别mode2／3、各两8B键 `(0,1)/(2,2)`、gid−1，Game RT1，Rows／Columns=2、rate4／life2、HA／HB各32、gravity0、白ARGB；SEQ0..2、held frame1。单scene／copy、512²，三真实pose的Increment0／250／250、Tick0／250／500，两对象Y−80／48、Z256，三pose X0／32／64；其余相机和物理输入按[R44冻结合同](../tmp/r44-game-ribb-krtx-20261029/b/final-contract-r0.json)，只将两raw改为native mode2／3、两Game及两蓝控点。各20顶点／6个WORD索引，总40／12；完整WORD→u32、两条6 DWORD排序行、实际纹理绑定／pipeline和receipt均按独立expected核。Open前透明旁录传给FW的真实纹理及sampler创建请求，将返回ref与实际draw纹理关联；该旁录不声称读取GPU驱动内部sampler状态。两条run各32B push，共64B；每条8 DWORD均为`[0xffffffff,256,13,1,1,0,0,0]`。沿R44现相机与4×4红／蓝／蓝／红atlas，slot1的U=[0,.5]、V=[.5,.5625]；(160,96)、(160,352)各9×9均为RGBA(0,0,255,255)、tol0，总162点。原输入与Sorted各按真实目录断言，不用排后值冒原顺序。

这两个GPU raw对应两个不同RuntimeSourceKey及正常两个原型，不是同runtime双reader并行。新GPU测试必须走`QuoteGameNativeKRTX8Compile`→`CompileRibbonGameNativeKRTX8`；旧`R44TestCompileAsset`使用typed报价／编译，不可用于新8B。R44 GPU入口锁0.17.23、1raw及G/L，其observer／checker亦固定1raw／1prototype，不能原样冒本轮；仅复用未锁旧语义的InspectPacket／capture，以本轮最小observer／checker核2raw、2Game、2prototype及同附件完整receipt。测试helper手造RuntimeSourceKey只承该受控夹具，真实普通／岸浪源身份和CRT由C宿主另核。新oracle／源／控点由A在首次GPU执行前独立冻结；该GPU仅证明有限真实消费，不证明全DWORD、任意矩形或原Game配对像素。

公开输入拟复用R44最终独立主包和工具链，在mixed及Ready两份现MDX中仅把KRTX header的mode1分别改为2／3，保header其余字段、两8B键及其它原始正文；plain与原171B PRE2等保持。独立核R44形成时26成员、8作者、512B前缀、各成员字节和完整record边界，不从产品got生成期望。实际输入变更仅模型内mode字，源摘要／资源身份自然重建，不承诺跨轮Key相同。

复用既有合法地形作者四态、Undo／Redo、M／Scope／P1、同Doc暖恢复，逐次等同Doc／revision／scene／camera／simulation的完成与呈现新帧；主Save1后独立审计实际逻辑写集与正文ByteChanged、内部attributes、未写MDX／MDL及原包保持。再用同一实际EXE和真正新PID冷开保存副本，核最终作者／资源与新帧、Save0；查看实际PNG，核PID／创建时间／session后StrictStop。HTTP没有逐对象slot／UV数值读面，PNG和State接纳均不代替CPU／GPU金值；不冒正常GUI Close／device-loss。

## 7. 来源门、命令与工具复用

本页起草基线0a0d7b0；实际旧产品／成功功能保f9bd70a，实施检查点、工作区及未来构建来源以当时事实记录。持久testdata的原始输入与独立expected须在首个被测运行及第一检查点之前形成、审定并冻结，随完整实现一同提交；根审完整实现与测试后保存第一检查点。GPU／HTTP一次性原始输入、expected与工具来源可在检查点后准备，但必须在各自首次实际执行之前独立审定并冻结，不能从got回填。产品、侧车、CPU／race／GPU、HTTP必须绑定各自真实来源。按Git提交／路径／diff及大小／mtime核源，不算文件hash；Identity／Receipt原有摘要语义不变。来源漂移时先定位并重绑受影响证据，不绕过门或用后置维护SHA冒实际构建。

[唯一选择表](../tmp/r45-game-ribb-native-wire-20261029/root/selection-plan-r0.json)的`sourceRecords`是形成时的实施前基线，不是未来运行时的元信息。A已审白名单允许R30／R39／R40三个旧测试文件只将四处`SourceAssetParseABI`断言由2机械改为3；B增授的`renderer_gpu_test.go`仅限上述可选Open前观察hook。首轮CPU后另补授`internal/sceneimport/source_version_r30_test.go`的上述唯一身份层修复。根须逐diff核实上述限定改动，并记录实际运行时提交、工作区及路径／大小／mtime；不改写旧`sourceRecords`或绕过来源门，其它漂移按真实依赖单独定位。

CPU前置运行器曾两次在测试和测试编译前退出：[r0](../tmp/r45-game-ribb-native-wire-20261029/root/cpu-r0/summary.json)错误拒绝带日期的telemetry off模式文件；[r1](../tmp/r45-game-ribb-native-wire-20261029/root/cpu-r1/summary.json)错误要求`go env GOENV`必须输出off，实际为空。两次均未执行测试；相应模式与子进程环境门修复后才执行上述r2首轮。根一次以`git diff --no-index`比较临时脚本时输出Git对象摘要，不符合本项目禁止文件hash约定，不能计为合规来源核验；随后改用[直接文本对照](../tmp/r45-game-ribb-native-wire-20261029/root/runner-mode-fix-review-r1.json)。

运行前逐项核所选旧测试及实际helper的来源：R44四包CPU入口读取`tmp/r44-game-ribb-krtx-20261029/a/cpu-expected-r1.json`，测试硬校1552209B及mtimeNS 1793279290783732400；R44 scene另调用R41原`tmp/r41-game-pre2-visibility-20261029/a/cpu-expected-r0.json`，其helper硬校107977B及mtimeNS 1793241244450467600。B旧R43 consumer读取`tmp/r43-game-ribb-scalars-20261029/a/cpu-expected-r1.json`；A的R39子读取`tmp/r39-game-geos-sort-key-20261029/a/cpu-expected-r0.json`，R40两子读取`tmp/r40-game-txan-20261029/a/cpu-expected-r1.json`。R39测试核绝对路径／Frozen结构，R40测试锁指定绝对路径／Frozen结构，不误称二者均硬校mtime；根另记录各实际大小和mtime。旧R44 runner对R40给过r0，不能复用该环境值冒本次A所需r1。新testdata只使新R45用例自足，不能让这些旧测试脱离原件；缺失／漂移按工具输入问题记录，不替换旧gold或称全套可无tmp重跑。适配runner须逐一核实际helper依赖，未选择旧项才可移除对应绑定，并记录依据。

`scripts/verify-related.ps1`固定R16/0.17.0及100主，不能直接当R45入口。[R44实际短链](../tmp/r44-game-ribb-krtx-20261029/root/run-related-r2.ps1)锁0.17.23、38主和其oracle；拟仅在本轮`tmp/`新槽最小适配其选择、版本及新oracle，保完整matcher、编译／执行分账、实际来源与GOTMPDIR／telemetry/off核验，不覆盖旧原件。R44已测CPU约12.9s、race约59.0s；重新运行相关短集的已知成本低于另造结果合并框架，适配成本须在工具源审时估计并记录，不能臆称节省。

集中执行命令模板，`<...>`均由根在批准并保存实现检查点后以实际值提供；本次冻结阶段不执行：

```powershell
pwsh -NoProfile -File <本轮已审短链> -Mode cpu -RunName r45-cpu-r0 -ExpectedSourceSHA <实际实现提交> -TelemetryDirectory <本项目已核off目录> -RecordDirectory <本轮新槽>
pwsh -NoProfile -File <本轮已审短链> -Mode race -RunName r45-race-r0 -ExpectedSourceSHA <实际实现提交> -TelemetryDirectory <本项目已核off目录> -RecordDirectory <本轮新槽>
pwsh -NoProfile -File <本轮已审短链> -Mode gpu -RunName r45-gpu-r0 -ExpectedSourceSHA <实际实现提交> -TelemetryDirectory <本项目已核off目录> -ExpectedOraclePath <事前冻结文件> -ExpectedOracleBytes <实际字节> -ExpectedOracleMTimeUtcTicks <实际ticks> -RecordDirectory <本轮新槽>
pwsh -NoProfile -File scripts/build.ps1 -Mode production -RunName r45-product-r0 -ExpectedSourceSHA <实际实现提交> -RecordDirectory <本轮新槽>
```

沿[R44成功http-r1](../tmp/r44-game-ribb-krtx-20261029/c/http-r1/)的`run.py`／`launch-http.ps1`／`stop-http.ps1`及其实际父链、独立输入和存包审计做最小本轮适配；R44工具绑定版本、路径、长度、metadata及原源，不能直接改旧文件或抄旧ticks。具体复用范围、工具源、输入准入、sidecar命令、HTTP journal和失败归因由根审后冻结；新工具必须先证明合法输入能到目标断言。工具／夹具变更按真实依赖复验，不要求无关产品重建，也不继承旧通过。

`TEST_TELEMETRY_DIR`沿项目task目录显式继承，实际`go env`核`GOTELEMETRYDIR`／off及新槽GOTMPDIR。临时证据预算拟128MiB，根审实际增量；产品／PNG／SaveAs放`bin/0.17.24/`，build work／test.exe放该版`verification/`新槽。验收后仅精确清本轮可删项和空目录，保护旧496、旧R37拒清原件、原地图及当前引用证据；不推送、打标签、改写历史或覆盖封存产物。

## 8. 未覆盖与审定事项

本次不覆盖KMTF原生整数reader、非本轮PREM／附件／局部灯／天气、普通type0／3持久hint及非单调历史、全DWORD或任意矩形像素、原机配对图、GPU／driver峰值、整仓／FW、普通FPS及正常Close／device-loss。既有R44输入和晚间交付按其各自时点保存，不向用户重复索取已交reader／矩形或M18资料。

根已审定接口、白名单、25主97直接子／9组、唯一选择及持久独立夹具；实际runner／matcher、后续sidecar及一次性输入仍须按实际来源核准，实施进度与验证状态只见施工表。完整War3 1.27渲染一致目标继续，达成后再进入KKWE真实编辑。
