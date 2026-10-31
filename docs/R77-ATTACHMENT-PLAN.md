# R77：真实附件模型与正常嵌套预览

2026-10-31。计划起点b3ecda8663da31f83e1dff8b277376f2f7bc615c clean，拟版本0.17.51；实际产品仍是[R76／0.17.50限定验收](ACCEPTANCE-0.17.50.md)的55db／r5，不由本轮计划替换来源。[根接口裁定](../tmp/r77-attachments-20261031/root/interface-decision-r0.json)及五稿已审定，[完整实现已授权](../tmp/r77-attachments-20261031/root/implementation-approval-r0.json)，范围38路径／20完整父；尚待实现与集中验收，不预填通过。阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 1. 范围与冷资源

覆盖全面第一、视觉大差不差第二。非空ATCH.Path冷载真实child模型并支持正常嵌套；空Path只保挂点，不造模型。合法纯ATCH父可提供共同姿态而不伪造GEOS；child沿现模型／纹理来源和材质／PRE2／RIBB入口，不用默认网格或清动画代替附件。

源ordinal关联挂点与child，不能把AttachmentID／Path当实例身份。冷图按源序递归；缺资源、坏源和循环边保具名诊断，不抹合法兄弟。父有效队色沿R75传给child自己的TEXS／PRE2／RIBB绑定，不继承父TextureID／TextureFile覆写。物理编译正文与颜色逻辑view分开，模型身份覆盖附件定义及有序子绑定，不能静默复用同键异绑定。

## 2. 单次冷聚合、共同姿态与独立时钟

Game冷body未命中时，先沿现QuoteGameNativeKRTX8Compile预扫预付，再调用唯一聚合入口`mdx.CompileGameModelNativeKRTX8(source []byte, options ClassicCompileOptions, budget RibbonCompileBudget) (GameModelDefinitions, error)`。结果固定为Classic／PRE2／Ribbon／Attachments四定义及NodePose；一次完整parse后私有from-Model核共借同一个NodePoseDefinition指针，不再串联三次源编译后另加ATCH。预扫不冒完整parse或只遍历字节一次；保原Target／Game／Legacy／native8／版本／结构错误门，DNC不切换。

无对应消费者返回nil；四者均无才ErrNoGeometry，坏段不降格为缺段。纯ATCH含空Path也有真实metadata／共同根，无假GEOS／FX。普通Game实际有ATCH槽时才加game-attachment-needed-v1及源序root身份；无ATCH普通计划、DNC与Legacy原key保持。AttachmentDefinitionInfo含CompilerABI uint32，由新attachment.go的AttachmentCompilerABI常量（初版1）给C canonical取consumer ABI，不借ClassicCompilerABI；Info.Key仍为独立附件tag／真实源／共同pose。Attachments提供自有getter、`Sample(*NodePoseResult) ([]AttachmentSample,error)`及`SampleQuote() (resultBytes, workspaceBytes, workSteps uint64, err error)`，C先付结果／scratch／work再Sample。Sample只借同源已发布Game pose，回源序Ordinal／raw War3 World48／raw KATV，不自行Prepare、换轴、持clock或native left／F。

ATCH节点及祖先进入同一个NodePose needed域。每个真实父样本只Prepare一次共同NodePose，附件只借其已接纳结果；child自己的GEOS／PRE2／RIBB及下级ATCH再共用该child一次姿态，按父到子拓扑展开，不另推父时钟或重采节点。

最终子World沿父真实NodeWorld展开，不重乘父World／DefinitionScale／pivot；只到现DerivedModelFrame及observer边界调一次war3ModelWorld。EffectiveScale仅取最终世界列长作normal提示。child复用现playbackAnchor，首次取实际发布的文档timeline，选自己的Stand／默认有效序列，不复制父动作或新增clock参数。按已排序普通根→原岸浪根→各源ordinal DFS，共用既有派生DrawOrdinal；DrawnShoreInstances在追加附件前取值，shore身份／family／scalar只数真实chunks。

## 3. KATV与现消费者

KATV缺轨／compiled0／当前序列无键按V3政策返回1。raw值<=0、祖先附件隐藏、继承父有效Appearance.opacity==0或本级截断effectiveOpacity==0时，整子树不进入DerivedModels／PRE2DrawModels／RibbonDrawModels；GEOA／KMTA自身透明独立，不能当全父隐藏。逻辑child ID／generation、clock／pose／FX仍推进，再显不重生；renderer token不要求跨显隐稳定。

finite raw KATV先clamp[0,1]，`effectiveOpacity=byte(float32(parentEffectiveOpacity)*clamped)`，父→子逐层截断：255×.5=127，再×.5=63，1保父byte。非finite具名失败并保旧接纳。同事件Game scalar Prepare与Appearance必须使用同一byte，不重烘焙RGB。首版只承GEOS中间alpha与FX 0／1门控，不把PRE2／RIBB全部blend连续淡化设为前置，不新增shader或GPU大矩阵。

## 4. 完整生命周期与预算

冷body仅存不可变四定义／共同根，颜色child绑定只在逻辑view，不回写body cache；规范正文纳源ordinal及child Asset／Source，RuntimeSourceKey仍为父实际源。新增定义／绑定／实例／hint／观察值先quote／hold后分配，沿现目录计量；inclusive RetainedBytes不冒唯一物理内存，不另造去重框架。隐藏实例也入node／scalar／ribbon roots、quote、snapshot及work；state／result逐实例收，串行scratch按阶段峰值。候选树／系统／快照在同一接纳点提交，失败保旧树／旧flight。

父移动保child ID／anchor；删除或换代退休子树，旧PRE2尾／flight按原边界保活；Undo恢复父沿现add构造新child身份，不复活退休FX。未删除的同Doc暖树保原身份／相位，重送／pose=false只Reframe旧正文，不重采KATV、积分或抽随机。Doc关闭覆盖全部子树及旧尾。

Save不新增附件writer或写child／anchor／KATV状态。最终作者流程冻结为H＋Move(+128X)→Delete→Undo→Redo→Undo，净保存预期写集DOO／W3E／WPM；父作者变动之外的units／ATCH／模型／纹理及未写成员保全，实际字节变更由独立审计判定。EffectSnapshot沿现state提供前8条定长纯值观察、总数／截断，精确DTO见接口；8只限观察，不限子树，World为已接纳Y-up值，Drawn仅逻辑提交。与Doc／Revision／Order／PosePublishSerial同事件核对，再联合完成receipt与PNG承draw，不增route／token体系。跨SaveAs按内容与各自来源比较，不强等逻辑Source／含绑定Asset。

## 5. 接口与38路径白名单

精确ABI、目录与直接依赖采用[A接口稿](../tmp/r77-attachments-20261031/a/interface-r0.md)、[B接口稿](../tmp/r77-attachments-20261031/b/interface-r0.md)、[C接口稿](../tmp/r77-attachments-20261031/c/interface-r0.md)及根裁定。A7＋B10＋C16＋正式5＝38已获整批完整实现授权；列入已批写集不代表实现或验证已完成。

| owner | 已批完整实现写集，尚待实现与验收 |
|---|---|
| A7 | 产品6：internal/war3/mdx/game_model_compile.go（新）／attachment.go（新）／classic_compile.go／pre2_definition.go／ribbon_compile.go／node_pose.go；测试1：internal/war3/mdx/attachment_r77_test.go |
| B10 | 产品7：internal/render/types.go／model.go／model_definition.go／model_classic.go／model_recovery.go／shadow_bitmap.go／cliff_recovery.go；版本2：scripts/build.ps1／build/windows/version.rc；测试1：internal/render/attachment_r77_test.go。覆盖纯ATCH准入／空几何、绑定副本／全目录身份／冷暖引用及真实报价，不加shader或DerivedModelFrame字段 |
| C16 | 产品14：sceneimport/import.go／classic_resources.go／attachment_resources.go（新）／model_budget.go／shore_resources.go；app/attachment_runtime.go（新）／shore_runtime.go／effect_frame.go／model_metadata.go／scalar_runtime.go／node_runtime.go／ribbon_runtime.go／effect_resources.go／types.go（Version51）。测试2：sceneimport/attachment_resources_r77_test.go、app/attachment_runtime_r77_test.go |
| 正式稿 | 本文件、INTERFACES、RENDER-BEHAVIOR、CONSTRUCTION、README；不改AGENTS、旧封存、D02或版本标签 |

## 6. 独立输入与直接验证

源／数学expected须在首次相关函数／HTTP前独立冻结，不从got回填；产品与输入准备可并行，冻结前不验证。合法输入覆盖非空／空槽、纯父、正常嵌套、父子不同周期、有效队色、非均匀父scale与中间alpha、KATV 1→0→1及真实FX；坏源／循环用直接CPU样本，不扩成坏图验收矩阵。

根接受20完整父（6新＋14直接旧），子项／终态按实际源与执行收集，不预填0子。CPU120秒／fresh race360秒，编译另计；可按现runner分包，保每批来源／预算，不冒一次全源跑。

| 包／父数 | 精确完整父主 |
|---|---|
| mdx／9 | 新TestR77GameModelCompileAttachmentRoots、TestR77AttachmentSampleFromAcceptedPose、TestR77AttachmentOwnershipAndCompatibility；旧TestR30GameSourceVersionAdmissionAndOrderedLightQuote、TestR45GameRIBBNativeKRTX8WireAndIdentity、TestR46NodePoseCommonConsumersAndReframe、TestR46NodePoseHistoryCloneWarmAndFailure、TestR73DNCGame、TestR76GameNoBoneWorldGeometryPolicy |
| render／5 | 新TestR77RendererAttachmentSourceRecoveryAndDraw；旧TestR3RendererRecoveryColdBaseCatalogAndOwnership、TestR13PRE2ResidentDrawDirectory、TestR16RibbonFrameBundleIdentityAndAtomicity、TestR31GameGeosetAppearanceConsumersAndRecovery |
| sceneimport／3 | 新TestR77SceneImportAttachmentClosureAndLogicalColors；旧TestR75SceneImportUnitItemPreview、TestR16SceneImportRibbonRecoveryCatalogAndOwnedCopies |
| app／3 | 新TestR77AttachmentNestedLifecycleAndRecovery；旧TestR16ControllerRibbonPostorderTickAndMixedPublication、TestR16ControllerRibbonPauseHiddenFailureAndFrozenBundle |

共享合法MPQ输入入口TERRAIN_V3_R77_INPUT_DIRECTORY；真实ordinary可编辑父＋R75有效色unit父＋岸浪derived根及child→grandchild，保完整Fog／DNC／Topo／Native／pathing前置，不手造Prepared或沿非法旧稀疏helper。新父核同一pose指针／真实下游、递归源／颜色view／预算、非交换World、127→63／零opacity三名单、隐藏FX推进、移动／删／Undo／暖及Save冷建；不靠spy／性能工具证明单次parse。

HTTP复用R76 main／reopen／launch／严格Stop（main900秒、reopen600秒、socket30秒），固定相机／环境核显／隐／再显与中间值、新帧／PNG；最终作者段为H＋Move(+128X)→Delete→Undo→Redo→Undo，再暖、Save1审计净写DOO／W3E／WPM及同EXE新PID冷Save0。unit仅只读有效色父，独立输入／expected先冻；无关整仓／FW／FPS、shader／FX连续全blend与新GPU矩阵均不跑。

## 7. 环境与停点

沿根已备[R77实际off记录](../tmp/r77-attachments-20261031/root/environment-r0/go-env.json)，每进程全量继承同目录environment.json／tools.json，仅任务TMP／TEMP／GOTMPDIR用专属槽。tmp上限128MiB（commoncache／bin除外），EXE／冻结输入／PNG／Save及build-work放bin/0.17.51；工具仅最小适配R76，不建框架。

根已审定38路径／20父并授完整实现；各owner按批准路径及off环境实施，计划和完整实现同一检查点，不先单提计划。维护owner不运行Go／格式／函数／产品／Git；集中函数与产品由根执行。不读取／修改／stat config，不hash、清理、原PE新采或派生。尚待实现与集中验收，完整渲染／KKWE未完成，连续全blend FX淡化等另域不作首版前置。
