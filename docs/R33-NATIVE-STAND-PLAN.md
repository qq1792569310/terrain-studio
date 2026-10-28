# R33：Game有限Stand权重与完整选择链计划

2026-10-28。依据[根规划授予](../tmp/r33-native-stand-20261028/root/planning-grant-r0.json)、[模式／版本裁定](../tmp/r33-native-stand-20261028/root/planning-decision-r0.json)、[数学／维护裁定](../tmp/r33-native-stand-20261028/root/planning-decision-r1.json)、[raw非有限边界裁定](../tmp/r33-native-stand-20261028/root/planning-decision-r2.json)及[Game Range极值裁定](../tmp/r33-native-stand-20261028/root/planning-decision-r3.json)，以干净7ac13b8b40e284b4cfb887ddc1804622e0d033f3为规划基线。R32收口及其真实执行来源保[0.17.12报告](ACCEPTANCE-0.17.12.md)与[保存核验](../tmp/r32-native-shore-20261028/root/closing-check-r0.json)，不拿保存提交替代dfac加当时dirty的实际构建。本批版本0.17.13；完整实施及限定执行按[整批授予](../tmp/r33-native-stand-20261028/root/implementation-grant-r0.json)完成，实际来源／失败／修复与限定结果见[验收报告](ACCEPTANCE-0.17.13.md)。[实施保存状态](../tmp/r33-native-stand-20261028/root/implementation-saved-r0.json)与[修复验收保存状态](../tmp/r33-native-stand-20261028/root/acceptance-saved-r0.json)由根维护，不能代替真实构建／运行来源；下文保原合同，不作再次运行或新增施工授予。当前授权、阶段和最近验证只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。本计划是有限合法输入选择域的完整流程，不宣称全部Game Stand、原机配对像素或完整渲染目标已闭合。

## 范围、原生链与数学出口

[A精确提案](../tmp/r33-native-stand-20261028/a/planning-proposal-r0.json)承接[R32已封候选](../tmp/r32-native-shore-20261028/a/next-render-candidate-r0.json)：Game已编译SEQS目录按byte有效数量及源序形成，Stand取前5字节原大小写前缀，成功岸浪load／clone后才选动作。运行权重依次为pow二进制64→f32→倒数f32，选择器再乘100落f32、向0转int32，随后32位模加total／cumulative、按Game回绕span判断抽数、picked<=sum首命中及slot0 fallback。不能只修pow叶而保旧扩展乘100，也不能压缩0权候选、饱和总和或改均匀概率。

已交原指令证明libm_sse2_pow_precise调用、CVTSD2SS及DIVSS存储点；乘100再f32来自已交完整反编译的显式表达式。纯数学叶只提取现pre2_native_float.go的同一个384位ln2／Taylor中间计算，不造通用数学框架。Legacy从384直接落64有效位，再做原倒数、最终f32及扩展乘100；Game从384直接落53有效位（二进制64），再f32，随后倒数和乘100各自显式f32。禁止先经Legacy64再53的双重舍入。已有Legacy finite／指数界及错误、SelectClassicStand／PRE2SelectStand输出全部保持。

独立有理数1+2^-53+2^-65直接53得0x3FF0000000000001，经64再53得0x3FF0000000000000，只说明出口必须分开，不冒它来自某真实rarity。独立数学pow64期望不是原机libm返回采样，不能据数学正确舍入算法宣称任意Intel libm边界全域逐bit已验。具体位型、源地址和适用层级以A提案为准，不恢复原机／PE新取证。

| 有限源rarity位型 | Game整数权 | Legacy整数权 | 区别 |
|---|---|---|---|
| 0x40A1E275 | 3 | 2 | pow先f32与倒数f32改变1ULP，Game乘100落3.0 |
| 0x3FF8C1DF | 26 | 25 | 双方权重同0x3E851EB8，仅乘100的f32存储即改变截断 |

只对实际消费的Compiled Stand参数检查新支持域。有限rarity>=128时pow32=+Inf、倒数0是合法0权，可在转whole前等价早退；<=-150时pow32 RNE为0，返回ErrPRE2Input。-149／-128的倒数非有限、-24.5的scaled=2372656640超int32等也在Range前拒绝；weight／scaled须有限且单项截断可表示。合法单项之后total／cumulative仍允许32位回绕，不把sum回绕当预算或格式错误。无有效序列返回-1，无Stand候选或累计未命中保slot0；Game仅在wrappedSpan<=0时退化不抽。

[Range极值补审](../tmp/r33-native-stand-20261028/a/range-extreme-review-r0.json)从现成work9具名Game记录0x6F704EE0的相邻SUB→TEST→JG闭合了谓词：TEST清OF，判断的是32位回绕差值的符号，不能用max<=min替代。只在新Game Stand分支对所有total统一计算span=int32(uint32(total)-1)，调用同一Transaction.Range(0,span)，成功结果按uint32加1后解释int32。span>0的跨度不超过MaxInt32，准确消费一次并得到1+rand%span；span<=0经原Range验证事务后返回0且不抽，再加1就是原min。不写MinInt32单值补丁，不增加新API或随机流，Legacy仍原Range(1,total)，共享Range不改。

32个Compiled Stand各rarity=-24，单权1677721600＝0x64000000，模和0x80000000＝MinInt32，wrappedSpan=MaxInt32；seed0必须消费38、选slot0，后续peek7719。再在同Process接权50／100的普通选择，Game应使用7719、pick121而选slot1；漏掉极值抽数会用38、pick39选slot0。并入既有signed_total_and_cumulative_wrap与range_boundaries_and_shared_process子，不增主／子分母，GPU小正总和控制不变。root r1关于退化的泛称按r3精化，旧proposal／候选原件冻结；保既有Legacy行为不等于宣称共享Legacy Range已覆盖原KKWE全部signed溢出域。

必须分开raw文件与API实参：现animation.go:212–220记录raw NaN／Inf的sequenceRarityError并兼容为0；classic_compile.go:52只复制该0，Classic未消费旧错误；PRE2／Ribbon已有编译入口消费旧错误。新selector真正收到非有限Compiled Stand参数时ErrPRE2Input且不抽，不等于所有GEOS-only raw坏rarity文件必拒。本批不新增Info字段、第二解析、普通Classic／DOO严格加载门，也不把它标成NativeBinaryRejected或跳声明槽。GEOS raw错误信号丢失、Game pow／CVTT异常分支仍是完整目标待核范围；有限正式见证不受此限制阻断。

## 精确接口与生产调用点

```go
func SelectClassicStandGame(sequences []ClassicSequenceInfo, random *kkwerand.Transaction) (int32, error)
func (s *PreparedShore) UsesGameStand() bool
```

新Game入口与原SelectClassicStand／PRE2SelectStand签名、行为分域；允许共用一个私有选择流程，仅权重／整数化与Game wrappedSpan分支不同。UsesGameStand只读现私有mode，恰为shoreRequestGame时true；nil、零值、无效模式和明确Legacy均false，不增加字段／布局／Key／公网DTO／setter。它不是资源准入：正式prepareWaterAndShoreWithMode继续在fork前拒invalid，Ready和完整族门保原，不为手造旧测试放宽。禁止由MaterialDomain、SourceVersion、后缀或Target猜Stand域。

app只改constructShore原成功点：按声明Slots先Range→拒槽立即跳过→Ready原World和模型／PRE2／RIBB构造及clone→按UsesGameStand恰调用一次新或旧selector→原metadata／sequenceByID→保存sequence／sequenceStart。不能先调用Legacy再用Game覆盖，也不能在读资源、报价或预扣时选择。普通DOO仍DefaultSequence→playbackClock.add，不新增weighted出生、随机或动作合同；显式播放和混合效果共同消费所选序列保持。

raw SEQS、全部Definition／Info／Quote布局、FullKey／SharedKey／RuntimeSourceKey和物理prototype身份不因选择域拆分，不预存权重或增加持久分配。新增双SEQS真实正文及编译目录继续走原冷报价／收据／keep／scene退休真实计账，不能把结构头不变写成资源字节不增。纯数学中间量仅原构造调用期暂存，原选择候选及工作区沿既有有限合同。

sceneimport内部新主必须用正式Game与明确Legacy生产函数得到完整目录／Asset后验证模式。由于Legacy生产入口私有，app新主用正式Game Prepare证明构造和可见样本；旧手造零mode app夹具只证明既有Legacy分支兼容，不能称正式Legacy producer，不为跨包单测开放后门。

## 随机、失败、维护与暖态

沿唯一进程MSVCRT事务，不新增私流、重播种或公网seed。纯核直接seed20首rand103，Game total103／pick2→序列0，Legacy total102／pick3→序列1，各一次draw；后续peek26079是额外验证读，不计入选择draw。纯GEOS单槽岸浪seed387先用1302选槽0，再用5816选Stand，Game pick3→0、Legacy pick60→1，各在peek前两draw、peek20624；有PRE2原型／clone时必须另按真实次序独立冻结，不能照搬该两draw表。

错误候选／元数据先校完再Range；事务失败走现Abort，候选、原型、运行目录及旧冻结bundle按既有事件保持。作者已提交后GPU失败保作者与CPU事件，不能把它与提交前随机回滚混同。现Doc／Revision／generation／来源／相机／sample／publication守卫继续严格，renderer不补走时钟或重抽。

2026-10-28具名更正旧候选“同Doc恢复／维护不重选”的泛称，旧候选原件不覆：同Doc暖恢复复用old，重复冻结／重送及没有新实例的路径不新增Stand抽；真实ScheduleBuild／Water／Shore等操作仍调用constructShore重建新实例，并在原成功位置重新选一次。未受影响块保原，旧bundle／旧flight仍持原冻结正文，不将真实局部重建抹成零抽数。

## 16路径候选写集与检查点

以下原候选现已由根整批实施授予为精确16路径；各owner按各自白名单完成产品／新测试与工具源，版本三处同步0.17.13。owner仅格式、语法与独立字节／数学核，集中运行不由本计划或静态ready自动通过。

| owner | 候选跟踪路径 |
|---|---|
| A，3 | internal/war3/mdx/pre2_native_float.go、internal/war3/mdx/pre2_sample.go、新internal/war3/mdx/stand_game_r33_test.go |
| B，3 | scripts/build.ps1、build/windows/version.rc、新internal/render/stand_game_r33_gpu_test.go |
| C，3生产／版本 | internal/sceneimport/shore_resources.go、internal/app/shore_runtime.go、internal/app/types.go（仅版本常量） |
| C，2新测试 | 新internal/sceneimport/shore_stand_r33_test.go、新internal/app/shore_stand_r33_test.go |
| C，5维护 | 本计划、docs/CONSTRUCTION-PLAN.md、docs/INTERFACES.md、docs/RENDER-BEHAVIOR.md、README.md |

不改renderer生产、shader／SPV、FW、普通DOO出生、作者协议或保存writer。临时独立输入／审计、定向runner及HTTP侧车只在本轮tmp，正式资源／EXE／PNG／保存副本进入bin/0.17.13新槽。root已审五文档和A／B提案并授完整实现；完整模块与静态核闭合后串行保存计划＋完整实现首检查点，再集中验证，修复与限定验收另存第二检查点。不先把计划单独提交，不push／tag／改写历史或替换旧产物。

## 固定CPU／race与类型预算

[B定向预算及GPU提案](../tmp/r33-native-stand-20261028/b/planning-proposal-r0.json)及[Range预算补订](../tmp/r33-native-stand-20261028/b/planning-addendum-r1.json)固定3新主＋6直接旧主＝9主／4包；新主直接子12＋4＋6＝22。CPU精确包主数为mdx2、sceneimport2、app4、kkwerand1，fresh race同集合。类型仅编译这四包加render，共5包，不执行测试函数。CPU每包上限3分钟，fresh race每包10分钟；须核精确主集、22新直接子、逐包终结、退出码、零skip及原始双日志无DATA RACE，不只看summary布尔。不继承R32的SNDS／LITE／版本等无关主或整仓／FW矩阵。

- A主TestR33GameStandWeightsAndSelection，12子：game_pow_and_reciprocal_rounding、game_multiply100_rounding、selection_differs_from_legacy、compiled_directory_and_original_order、stand_prefix_and_fallback、zero_and_one_totals_without_random、signed_total_and_cumulative_wrap、range_boundaries_and_shared_process、pow_overflow_and_subnormal_weight、invalid_weights_do_not_draw、legacy_and_pre2_entrypoints_unchanged、raw_mdx_mdl_metadata_unchanged。有效正例经真实MDX／MDL编译取SEQS，非法参数层与raw兼容层明确分开。
- scene主TestR33SceneImportShoreStandModeAndRecovery，4子：formal_game_requests_bind_mode、explicit_legacy_requests_bind_mode、nil_zero_and_invalid_do_not_grant_game、recovery_and_catalog_keep_mode_without_rekey。核正式源／目录、fork前invalid、模式／Key／布局和同Doc恢复，不只手填布尔。
- app主TestR33GameShoreStandSelectionAndRecovery，6子：formal_game_selection_reaches_classic_sample、ordinary_default_sequence_does_not_draw、native_rejected_slot_does_not_select_stand、effect_clone_and_runtime_keys_keep_order、failed_transaction_preserves_random_and_old_bundle、warm_recovery_and_local_rebuild_lifecycle。正式Game producer必须确到实际Classic样本；包括旧零mode Legacy兼容、普通默认不抽、拒槽不进Stand、FX原型／clone先后、异常事务、旧帧及真实重建条件。CPU fixture从正式Game Prepare取完整mode／Asset，局部安装和重建仅隔离既有非scheduled消费者；不冒逐stage ScheduleBuild／Water／Shore实测，完整scheduled M／四态／P1及新帧由本轮真实HTTP承担。

六个直接旧主固定如下，不再另加R29材质域回归：

| 包 | 主与直接理由 |
|---|---|
| mdx | TestR13PRE2WeightedStandNativeRarityAndDrawCount：共享数学中间量及Legacy整数化／抽数 |
| sceneimport | TestR32SceneImportGameShoreRequestsSlotsAndRecovery：Game／Legacy真实生产、拒槽及恢复 |
| app | TestR32ShoreSlotsRandomLifecycleAndRecovery：原Stand位置、零／拒槽、随机和旧bundle |
| app | TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort：共享Process、prototype／clone和Abort |
| app | TestR16ControllerRibbonCrossDocOwnersAndWarmRecovery：所选序列进入混合RIBB、跨Doc和暖恢复 |
| kkwerand | TestR8ProcessRandomMSVCRTAndSeedSource：根指定的现seed主，原MSVCRT／Range语义 |

## 单一GPU可见选择见证

仅新TestR33GameStandSelectionGPU，1主0直接子、512×512、1scene、1次RGBA图像copy和1PNG，沿现D16实际target／RequestCapture／Receipt／Completion／Present门。A已在集中执行前独立冻结[机器oracle](../tmp/r33-native-stand-20261028/a/gpu-expected-r0.json)；测试共用同一个1369B raw、一次CompileClassicGame、一个Definition／Asset及两个identity World对象。两独立受控Process seed20各真实调用Game／Legacy selector一次，断返回0／1及各draw1，再只按实际返回index查同Definition元数据Start送Time.Sequence／FrameMS，Global0；不得由expected硬填动作或每轮捕获重抽。

沿gpuView(512,512)、原GEOS三点(0,0,0)／(96,0,0)／(0,64,48)、原KGTR两pose。两个原TextureID分别用各自1×1同红RGBA[220,20,30,255]资源，保NativeSamplerFlags6／10、原两层Blend／shading1／alpha1；不能用旧flags2红纹理冒实际sampler。控点中心(244,264)与(180,288)，各±4整点9×9共162像素，逐分量容差0。独立像素中心有理数预核最小重心9/64、边距4.5px、两三角X包围间隔16px，控区均在地面前；不是产品或原设备实测。

计划真实packet门为SampledInstances2／VisibleGeosets2、一源一GEOS、SourceUV24B／DefaultUV0、20B队列0／0／0、24B队列2／2／0、4model＋4ground＝8runs。两个红patch本身不能区分对象标签互换，所以selector返回、实际index→metadata及packet对象身份门不能省。原h.capture硬填DefaultSequence，B仅在新GPU文件内复用其有界capture控制流、替换Prepare的选择绑定resolver，保旧helper，不造通用框架或双Prepare绕路。GPU编译与执行分记，执行上限3分钟；首次capture失败即失败，不增截图重试或弱化Present。

## 独立raw双SEQS输入与正式gold

A负责独立raw／GPU／HTTP金值，现[GPU金值](../tmp/r33-native-stand-20261028/a/gpu-expected-r0.json)和[HTTP金值](../tmp/r33-native-stand-20261028/a/http-expected-r0.json)已在任何集中执行前冻结；235521B HTTP与38230B GPU是事前独立期望，不是实测结果。复用R16冻结plain1237B，只将SEQS正文132B扩为264B，得到1369B；其它chunk正文原样平移。两记录保原moveSpeed／flags／sync／extents，Name各NUL填满80B：

| 序列 | 名称 | 窗口 | rarity bits | 持续KGTR pose |
|---|---|---|---|---|
| 0 | Stand Edge | 0..999 | 0x40A1E275 | {0,0,0} |
| 1 | Stand Main | 1000..1999 | 0x00000000 | {128,48,32} |

原KGTR count2／mode1／global=-1，每个窗口恰含一个key，真实TRS姿态持续不同，不以只换名称或未到消费者的序列号冒可见差异。旧1237B的KGTR头904，扩展后为1036；第二SEQS记录156、rarity252，原layer744／772移至876／904，旧新偏移不得混写。规划早先口述x256来自另一个helper，已在任何正式模型／gold形成前纠正；只用原raw实读的128／48／32，旧原件不改。

正式GPU sourceBase64、两动作元数据、矩阵／view和完整162坐标先于执行冻结。HTTP同样从只读R16原包派生：保原18正文及512B前缀，只添Water.slk、拒绝文本mdl、1369B双Stand binary-in-mdl三正文，事前23总／21正文／2内部，三族count仍1／1／1。新目录／stem与同名MDX严格缺席由A事前oracle和独立HasSource→SizeSource→ReadSource审计冻结；坏查询或来源不明不得冒缺席，不从产品got反推资源、mask或WPM。

## 公开维护、保存与真正新PID冷开

从已封[R32侧车合同](../tmp/r32-native-shore-20261028/c/http-r0/README.md)派生[本轮侧车](../tmp/r33-native-stand-20261028/c/http-r0/README.md)，仅适配版本／路径／源及双SEQS预期，不覆盖旧工具。成功输入还须从冻结原plain独立复核只扩SEQS和原两窗TRS，不能保旧1237B全文等式。公开Open全分页核8作者、profile和每Doc exact Handle／Asset／SourceKey。沿plateau／size2／square、现场RulesID，唯一Stamp Sequence1／World[512,768]／Shift=false，End LastSequence1／Cancelled=false，再Undo／Redo；不增第二stamp或借旧raw高度后门写湿岸。

A先冻结cold／after／undone／redone四态各289×7、完整4096格P0／P1、三变点234／251／268、四dirty块(2,2)／(3,2)／(2,3)／(3,3)、完整cell／mask及局部维护预期。几何族8／0／4→6／0／4→8／0／4→6／0／4，S拒槽后实际成功consumer预计各态0／0／4；这些是独立事前投影，实际Kind／Order／Cells、M／Scope／History和新帧须本版真实记录，不能复制expected字段冒现场逐stage实采。

真实后继维护及pathing.touched确认后同Doc恢复，保作者／时钟及原选择，新Scene／Receipt并唯一暖PNG；Save1写新副本，独立重开审计全部实际成员、W3E／P1全文、原460B DOO／8作者／特殊尾、两岸浪成员、写集外和512B前缀。逻辑Written与ByteChanged分别核，不从Save后got生成expected。主实例核OS创建FILETIME／系统与service session后StrictStop，同一实际EXE真新PID／新FILETIME／session冷开审定副本，核8作者、完整地形／P1与唯一冷PNG，Save0并StrictStop。

冷暖三profile各32字段仍按R32合同：R005全等，R006仅允许Asset／ModelSourceKey差异，R008仅允许ModelSourceKey且Asset等；不要求键必变，每Doc播放身份强绑，SourcePath为实际输入／保存副本。截图完成／Present身份与后续较新Ready／LastPresented样本分别记账，根查看两图。真实HTTP进程不上传seed，也不预言恰选0或1；精确选择差异由受控CPU／app与单GPU证明，公开链另外承证真实资源到app／帧、维护、恢复和保护，不能只跑核心测试替代产品。

## 工具复用、成本、资源与证据边界

[B工具方案](../tmp/r33-native-stand-20261028/b/planning-proposal-r0.json)以R32 run-related-r1的来源／库存／实际Go-work／telemetry／逐包强门为底，在tmp/r33-native-stand-20261028/b/run-related.ps1最小恢复R31单GPU编译与执行分记分支；GPU实际cwd为internal/render，oracle路径／大小／mtime由根按实际冻结件传入。C在本轮c/http-r0复用R32 run.py、launch／Stop与严格进程／时钟helper，只作版本、目录及独立输入合同适配；A复用R32独立容器／作者／保存审计。缺失的选择驱动TimeSource局部适配已有直接原因，不新造验证／分批归并框架。

[已知R32成本](../tmp/r32-native-shore-20261028/root/verification-summary-r0.json)为CPU7.9590433秒、race48.2594195秒、产品构建20.5001345秒、HTTP主5.201754秒／冷3.5745937秒；[R31单GPU](../tmp/r31-native-appearance-20261028/b/runs/r31-gpu-r0/summary.json)编译2.4126151秒、执行进程2.7501082秒，分别含其编译／进程开销，不是纯硬件计时。既有执行为秒级，无新框架能偿还维护成本的依据。B适配估1.5–3小时；C模式／接线／两主及侧车与文档估2–4小时，均是未测人工估计。这些是事前成本依据及人工估计；本轮实际执行结果见验收报告和根汇总，不沿旧结果预填，不从命令总耗时推出纯硬件性能或物理峰值。

本轮tmp全组上限96MiB；EXE／冻结raw／图／Save副本入bin/0.17.13新槽，Go-work、test.exe和对象只入同版本verification新槽，不覆盖原件。Go／gofmt沿根[实际工具和遥测记录](../tmp/r33-native-stand-20261028/root/tool-environment-r0/summary.json)，显式继承本轮TEST_TELEMETRY_DIR及off；仅设同名环境变量不证明生效。来源核对用真实提交／dirty路径／大小／mtime，不算文件hash，实际产品Identity／Receipt摘要保原语义。

所有集中运行必须保首次失败并先归责输入、工具、产品或环境，合法输入须真到目标断言；同因两次停止原样重跑。工具或测试变化只重验受影响证据，未改产品保其原实际构建身份；必要生产变更后真实重建，不回填旧通过。原图、gold、R32计划／报告／失败及R25清理拒绝均冻结，不重新清理或绕过。未验边界包括raw非有限信号／原Game异常转换、任意libm全域位精确、普通DOO出生、完整控制器／GLBS、PREM／DNC／雾、原机配对像素、物理显存峰值、正常Close／device-loss及完整KKWE编辑；这些具名边界不作有限合法模块共同前置。完整目标继续先渲染一致，再进入KKWE真实编辑。

## 2026-10-28限定验收后的夹具映射补记

两处修复只在本轮新测试，正式产品合同不变：scene用既有normalizedResource对声明／选中／胜出路径强绑，不能把加载器的正斜线保存表示误判为来源丢失。混合app夹具原为R16文本保显式ID的乱序源；转成Game binary后按遇见序号注册会使首PRE2自环。仅移动完整PRE2块到RIBB0／1／2之后、Bone4之前，保属性／父ID／PIVT，真实raw前置核0..4编号、父图[1,-1,0,0,-1]、两Rig、效果索引和原PIVT；完整Prepare后再核MTGC{1}／MATS{0}及Bone槽0→visual4。Complete、Game模式、共享原型／抽数、真实Classic／FX样本与旧帧门均保留。

首CPU与单子诊断原件、静态漏核责任及根两次纯静态审计误判不覆；修复后定向执行由[A实际CPU／race复核](../tmp/r33-native-stand-20261028/a/actual-cpu-race-review-r0.json)、[B实际HTTP／来源复核](../tmp/r33-native-stand-20261028/b/actual-http-source-review-r0.json)及[B实际GPU复核](../tmp/r33-native-stand-20261028/b/actual-gpu-review-r0.json)分域承证，总结论只按根汇总和限定报告。有限合法模块不闭合raw非有限信号、原Game异常转换、任意libm全域、完整控制器／GLBS或原机配对像素；后续只做既有证据与源审，不自动立新产品轮次。
