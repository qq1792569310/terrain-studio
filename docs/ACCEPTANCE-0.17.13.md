# 0.17.13／R33 有限Game Stand选择链限定验收

2026-10-28，R33限定门已通过：首五包类型编译，修复后的CPU与首次fresh race各9主46子／4包、22个新直接子，单一512×512 GPU见证，以及真实产品HTTP的四态维护、同Doc恢复、Save独立审计、同EXE新PID冷开和两张PNG。两处首次CPU夹具失败、一次单子诊断及根的两次纯静态审计误判均保留。总事实见[根汇总](../tmp/r33-native-stand-20261028/root/verification-facts-r0.json)，当前进度只见[施工计划顶部](CONSTRUCTION-PLAN.md#当前状态)。完整War3 1.27渲染一致尚未完成，KKWE真实编辑阶段尚未启动。

## 行为合同与证据层级

[R33合同](R33-NATIVE-STAND-PLAN.md)新增`SelectClassicStandGame`，Game权重从共享384位中间值直接落53有效位，再依次经pow后f32、倒数f32、乘100f32和int32截断。Legacy从同一中间值直接落64有效位，原`SelectClassicStand`与`PRE2SelectStand`行为保持；不先经Legacy出口再转53位。仅实际消费的Compiled Stand参数受新有限单项域检查，合法单项之后total／cumulative继续32位模加。

Game分支对所有total统一计算`span=int32(uint32(total)-1)`，经同一事务`Range(0,span)`后按uint32加1；共享Range和Legacy入口不改。既有Game指令的SUB→TEST→JG证明回绕差值谓词，32个rarity=-24的合法单项可使total为MinInt32，仍须抽一次并影响后继选择。该极值及后继共享Process选择已由本轮核心用例通过，证据与计算边界见[极值审查](../tmp/r33-native-stand-20261028/a/range-extreme-review-r0.json)及[根裁定](../tmp/r33-native-stand-20261028/root/planning-decision-r3.json)。

`PreparedShore.UsesGameStand`只读既有私有mode；app只在成功Ready模型原构造／clone之后的原Stand点恰调用一次对应selector。声明槽Range、拒槽跳过、物理RuntimeSourceKey／prototype、事务Abort和旧冻结bundle保持。普通DOO仍默认序列，不新增weighted出生。暖恢复／重冻／重送和无新实例路径不抽；真实ScheduleBuild／Water／Shore重建新实例仍在原位置重新选一次，不能泛称所有维护不重选。

独立数学出口及受控差异不等于原机libm任意输入逐bit实测。raw GEOS的NaN／Inf rarity现会记录错误并兼容为0，Classic未消费该错误；新API实际收到非有限参数时拒绝，不等于所有raw坏rarity资源已拒，更不能记成NativeBinaryRejected。该信号丢失、Game pow／CVTT异常、共享Legacy完整signed溢出等未闭边界继续保留。

## 实际来源与保存

规划基线为干净7ac13b8b40e284b4cfb887ddc1804622e0d033f3；[完整实施检查点](../tmp/r33-native-stand-20261028/root/implementation-saved-r0.json)为8ccd972ae1f1d83978b5116a97e2e2b1e17bcdd1，16条跟踪路径。[生产构建r0](../tmp/r33-native-stand-20261028/root/product-build-r33-product-r0/build-result.json)发生在该提交clean时，之后没有产品源码修改。

[实际EXE](../bin/0.17.13/8ccd972ae1f1d83978b5116a97e2e2b1e17bcdd1/r33-product-r0/terrain-studio-kaiju-v3-0.17.13.exe)为21008384B、UTC ticks639287627803727109，AMD64／PE32+／GUI，CLI和File／Product版本0.17.13。2111项实际生产选源含0测试；[B来源复核](../tmp/r33-native-stand-20261028/b/actual-http-source-review-r0.json)确认现件路径／大小／mtime仍与构建选择相等，零漂移。未因测试夹具修复重新构建未变产品，也不以之后HEAD替代真实构建来源。

最终CPU／race／GPU的执行来源是8ccd972加以下两条测试dirty，不能写成clean实施点的原样测试结果：

- `internal/sceneimport/shore_stand_r33_test.go`：来源路径按既有规范化合同核验，并加强精确资产登记断言。
- `internal/app/shore_stand_r33_test.go`：补冷准备失败事实，将混合夹具PRE2整块重排为有效Game二进制节点顺序，并核真实raw／正式Asset映射。

修复和本报告维护共八路径＝两新测试＋六文档，两检查点去重17路径。实际修复与限定验收保存状态见[根状态记录](../tmp/r33-native-stand-20261028/root/acceptance-saved-r0.json)；由根串行保存后更新真实提交，不预写不存在的SHA。维护或保存提交不能替换clean8ccd产品来源，也不能替换带两测试dirty的实际运行来源。

## 类型、CPU、race与失败保留

[首五包类型r0](../tmp/r33-native-stand-20261028/b/runs/r33-types-r0/summary.json)编译mdx、sceneimport、app、kkwerand和render，不执行测试函数。修复后sceneimport／app在实际CPU与race中重新编译；其余未变三包沿用原类型证据，没有声称另跑一轮修后五包类型。

[CPU r1](../tmp/r33-native-stand-20261028/b/runs/r33-cpu-r1/summary.json)和[首次fresh race r0](../tmp/r33-native-stand-20261028/b/runs/r33-race-r0/summary.json)各9主46子／4包全部pass，零fail／skip、exit0，原始stdout／stderr的DATA RACE标记均0。[A只读终审](../tmp/r33-native-stand-20261028/a/actual-cpu-race-review-r0.json)逐终结事件、810项输入库存、前后来源和实际telemetry off复核一致。

| 包 | 主 | 子 | 直接范围 |
|---|---:|---:|---|
| mdx | 2 | 17 | 新Game数学／目录／回绕选择12子＋旧Legacy选择5子 |
| sceneimport | 2 | 13 | 新正式Game／Legacy模式及恢复4子＋R32来源槽9子 |
| app | 4 | 16 | 新选择到Classic／FX／Abort／暖恢复及局部重建6子＋旧FIFO、RIBB和R32生命周期 |
| kkwerand | 1 | 0 | 既有进程MSVCRT与seed来源主 |

三个新主12＋4＋6＝22直接子，六个直接旧主共24子；没有扩整仓、FW或无关矩阵。CPU夹具从完整MPQ／Open／Prepare取得真实Game模式和Asset，局部安装／维护只隔离既有非scheduled消费者，不冒逐stage调度证据；本版真实HTTP另承scheduled后继M／Scope／四态／P1和新帧。

[首CPU r0](../tmp/r33-native-stand-20261028/b/runs/r33-cpu-r0/summary.json)为7主pass／2主fail、44子pass／2子fail，两包pass／两包fail。scene子在已Ready之后把生产保存的正斜线路径与反斜线字面直比；修复采用既有normalizedResource，仍核固定请求／选中／胜出来源及同一注册定义，没有放宽Game或二进制门。

app混合FX子最初只报Complete泛错。[首次来源审查](../tmp/r33-native-stand-20261028/c/cpu-failure-review-r0.json)明确尚未裁出fixture或产品；只补诊断并保Complete。根[单子诊断](../tmp/r33-native-stand-20261028/root/app-diagnostic-r0/summary.json)exit1，不计九主验收，实见Game=true、BaseReady=true、水complete，三族均在完整定义阶段报“节点0父链成环”，尚未到运行构造和Stand。原日志保留，未原样再跑同因失败。

旧R16文本夹具先遇见PRE2(fileId3／Parent0)，再RIBB0／1／2，最后Bone4。文本入口保显式ID；把其CompileMDL.Binary直接当Game raw后，二进制按遇见序号重编号而保Parent整数，首PRE2成为visual0／Parent0自环。最小修复只把PRE2整块移到三RIBB之后、Bone4之前，保节点属性、父ID、PIVT及GEOS不变。新增强门核真实ParseSource的0..4目录、父图[1,-1,0,0,-1]、PRE2／RIBB索引、两个Rig、原PIVT，以及正式Asset的MTGC{1}／MATS{0}／Bone槽0→visual4；完整Prepare／Complete和实际FX、抽数及采样门均保持。见[C修复事实](../tmp/r33-native-stand-20261028/c/cpu-fixture-repair-facts-r0.json)与[A源审](../tmp/r33-native-stand-20261028/a/mixed-fixture-source-review-r0.json)。

此前owner格式／语法及交叉静态审查漏核了路径表示与文本／二进制编号差异。静态ready只证明所列静态检查，不能替代真实来源准入和执行；本次通过以修复后的实际CPU／race为准。产品读取器对有环raw拒绝正确，本轮没有修改MDL编译器或产品资格来迁就夹具。

根另保两次纯静态工具失败：[实施审计r0](../tmp/r33-native-stand-20261028/root/implementation-review-failure-r0.json)把libs路径错写为`third_party/kaiju/libs`，实际为`third_party/kaiju/src/libs`；修正脚本后的[实施审计r1](../tmp/r33-native-stand-20261028/root/implementation-review-r1.json)通过。[oracle审阅r0](../tmp/r33-native-stand-20261028/root/oracle-review-failure-r0.json)误要求整份brush对象与R32相等，未区分预定StrokeID由r32到r33；r1先显式核两个ID，再仅在内存规范该差异，[审阅结果](../tmp/r33-native-stand-20261028/root/oracle-review-r1.json)通过。旧脚本／失败原件、正式gold始终不覆；两者均为集中编译／测试／产品执行前的纯静态审阅失败，不是产品或数学失败。

## 单一GPU选择与可见姿态

[GPU r0](../tmp/r33-native-stand-20261028/b/runs/r33-gpu-r0/summary.json)的`TestR33GameStandSelectionGPU`为1主0子、零skip／exit0，512×512、1scene、1次图像copy和1PNG。实际[receipt](../bin/0.17.13/verification/r33-gpu-r0/native-stand-receipt.json)以同1369B raw、一次Game编译的同Definition／Asset和两相同identity World对象承证：两个受控seed20事务真正选择Game index0／Start0、Legacy index1／Start1000，各draw1，再按实际返回index读取元数据驱动resolver。

原KGTR两姿态为{0,0,0}与{128,48,32}；两原材质层及NativeSamplerFlags6／10保留，两TextureID各绑定不透明红[220,20,30,255]。两个9×9控区共162像素逐分量容差0；packet实际20B队列0、24B队列2，4model＋4ground＝8runs，SourceUV24B／DefaultUV0。selector返回、真实index→Start和对象身份门同时成立，不仅凭两个同红patch推断选择标签。

根已实际查看[GPU图](../bin/0.17.13/verification/r33-gpu-r0/native-stand.png)，独立源／数学／像素及GPU终结复核见[B GPU审查](../tmp/r33-native-stand-20261028/b/actual-gpu-review-r0.json)。[事前GPU金值](../tmp/r33-native-stand-20261028/a/gpu-expected-r0.json)38230B、UTC ticks639287613442997180在执行前冻结，未从got回填。该单受控Vulkan场景不是原War3配对像素或全域libm实测。

## 真实HTTP维护、保存与冷开

[独立生成](../tmp/r33-native-stand-20261028/a/input-generate-r0.json)、[输入前审计](../tmp/r33-native-stand-20261028/a/input-audit-before-r0.json)与[A实际输入审查](../tmp/r33-native-stand-20261028/a/actual-input-review-r0.json)核原R16图／fixture／Water来源和正文。新图固定`bin/0.17.13/acceptance/r33-http-input-r0/r33-stand-http.w3x`，保原18正文及512B前缀，只新增Water、538B原文本拒绝槽和1369B binary-in-mdl成功槽，23总＝21正文＋2内部。成功槽只扩SEQS为Stand Edge 0..999／rarity40A1E275和Stand Main 1000..1999／rarity0，其余chunk保全；两个同名MDX在地图及客户端有序归档严格缺席，查询错误不当缺席。

[HTTP金值](../tmp/r33-native-stand-20261028/a/http-expected-r0.json)235521B、UTC ticks639287613442981988同样事前冻结，policy为r33-stand-height-metadata-bytes-r0。普通R006仍原1457B mixed，R008仍原1237B plain。实际进程没有上传或固定seed，也未预言选中哪个动作；精确Game／Legacy差异由受控CPU／GPU证明，公开链承证真实资源到产品、维护、新帧和保存冷开。

[主流程](../tmp/r33-native-stand-20261028/root/http-main-r0/result.json)使用PID194760／FILETIME134376396446807912，Open后核8作者、完整分页及每Doc exact Handle／profile／播放Asset／ModelSourceKey。公开plateau／size2／square仅一次Stamp，Sequence1、World[512,768]、Shift=false，End LastSequence1／Cancelled=false，再Undo／Redo。三个完整7B点234／251／268改变，四个DirtyShoreline块为(2,2)、(3,2)、(2,3)、(3,3)；四态完整289×7地形和4096格P1均等事前预期。

| 状态 | revision | 独立几何族投影 | 实际Ready实例族 | Chunk15实际Kind／Order／Cells |
|---|---:|---|---|---|
| cold | 1 | 8／0／4 | 0／0／4 | 首开，无本表后继维护事件 |
| after | 2 | 6／0／4 | 0／0／4 | 10／32／10 |
| undone | 3 | 8／0／4 | 0／0／4 | 1／52／12 |
| redone | 4 | 6／0／4 | 0／0／4 | 1／68／10 |

四态DrawnShoreInstances均4；后三行ActionOrdinal为3／22／22，Created=true。实际后继M／Scope／History和pathing.touched已核，真实完成作者帧样本分别为30／50／65。geometryFamilies来自独立完整cell／mask投影，公开DTO未直接吐出私有槽、内部选择域或全部逐stage状态，不能把expected复制字段冒现场实采。

同Doc恢复保revision4和既有实例，由Scene1转Scene2，新恢复Receipt sample99；唯一暖图另有自己的截图身份。Save1写[独立副本](../bin/0.17.13/acceptance/r33-http-main-r0/saved.w3x)139134B。SaveReceipt逻辑Written与[独立保存审计](../tmp/r33-native-stand-20261028/a/save-audit-r0.json)的正文ByteChanged均只W3E＋WPM：2068B W3E的六个预期字节、4112B WPM的48格变化及其余全文均匹配冻结Redo；其余19正文，包括460B DOO、8作者／ItemSets／特殊尾和双Stand模型，均保全。512B前缀相等，内部(attributes)有对应变化，不冒整个归档原样。主result形成时saveAuditPending=true是历史时序，后续独立passed审计另封，不改原result。

主实例严格Stop后，[同EXE冷开](../tmp/r33-native-stand-20261028/root/http-reopen-r0/result.json)为真新PID109604／FILETIME134376396941890474、新service session和新Doc，revision1／Scene1。冷开实际保存副本，完整地形／P1、8作者和0／0／4成功实例保持，Save0。三profile各32字段：R005无差，R006实际仅Asset／ModelSourceKey不同，R008仅ModelSourceKey不同且Asset相等；每Doc内部播放及SourcePath仍强绑，不要求跨Doc键必须变化。

| 图像 | 完成／Present截图身份 | PNG | 截图后较新样本 |
|---|---|---|---|
| [暖恢复图](../bin/0.17.13/acceptance/r33-http-main-r0/recovered.png) | Scene2／revision4，token15／sample112 | 1280×780，566800B | LastPresented115／Ready116 |
| [冷开图](../bin/0.17.13/acceptance/r33-http-reopen-r0/cold.png) | Scene1／revision1，token12／sample14 | 1280×780，566692B | LastPresented17／Ready18 |

两图Camera／Environment／Simulation revision均2／1／1，服务重复返回与落盘PNG逐字节相等。根已实际查看两张产品图，共连GPU查看三图；截图同样本与后继较新Ready／LastPresented分别记账，不用后状态冒截图身份。没有原Game配对截图，也未把不同动画时刻的两图要求为像素相同。

[主Stop](../tmp/r33-native-stand-20261028/c/http-r0/stop/r33-main-stop-r0/summary.json)和[冷Stop](../tmp/r33-native-stand-20261028/c/http-r0/stop/r33-reopen-stop-r0/summary.json)均核真实PID／创建FILETIME／系统与服务session后受控终止，identityMatched、serviceSessionVerified和terminatedByThisTool均true。受控退出码−1不冒正常GUI Close、宿主析构或device-loss验收。

[B HTTP／来源审查](../tmp/r33-native-stand-20261028/b/actual-http-source-review-r0.json)独立重核上述四态、作者、32字段、实际保存全文、帧和停止。其fullR33AcceptanceReady=false明确只审HTTP／来源范围，形成时记录的首CPU失败不回填；CPU／race由A最终回执、GPU由B另件及根汇总合并，不把单份局部审查冒全部门。

## 保护、范围与后续

[输入后审计](../tmp/r33-native-stand-20261028/a/input-audit-after-r0.json)通过，根汇总确认11个受保护原件及两正式oracle保持。汇总时tmp为11666222B，低于100663296B（96MiB）上限；本轮未清理，bin资源／EXE／图／保存副本另计，不冒Go heap、驱动或物理显存峰值。来源核对使用提交、路径、大小和mtime，没有计算文件hash或访问config.json及其元信息，没有原机／PE新取证或第三方修改。

本轮没有执行原War3配对像素、普通FPS比较、物理峰值、正常Close／device-loss、无关整仓／FW或单独MCP测试。raw非有限信号、原Game异常转换、任意libm全域逐bit、普通DOO原生出生、完整控制器／GLBS、PREM／DNC／雾等仍未闭。有限合法Stand选择链通过不代表完整Game Stand或全部原生渲染一致。

后续只对原生渲染未闭差异消费既有证据并作源审，未授新产品轮次或R34施工。项目继续先达成War3 1.27真实渲染一致，再进入KKWE真实编辑；完整目标保持active。
