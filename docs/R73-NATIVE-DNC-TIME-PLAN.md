# R73：显式原生DNC日时与真实双槽消费计划

2026-10-31。目标 `0.17.47`，主基线 `c30d34dc4416f45bf91655a1664d29b4ab57d5fc`，研究 `1edc705a82433b6b202014075c51b9ed63531cbc`。本合同由[仅设计授权](../tmp/native-render-resume-20261031-r73-r74/root/plan-only-grant-r0.json)形成，现已获根[整批实现授权](../tmp/native-render-resume-20261031-r73-r74/root/batch-approval-r0.json)及[直接依赖补授r1](../tmp/native-render-resume-20261031-r73-r74/root/direct-dependency-addendum-r1.json)，共37路径，完整实现及对应固定测试源码按表分工；尚待根集中验收，不预填构建／功能通过。实际产品、阶段与验证只见[唯一施工表](CONSTRUCTION-PLAN.md#当前状态)，R72封存来源不替换。

直接接口和白名单由[A纯核计划](../tmp/native-render-resume-20261031-r73-r74/a/kernel-plan-r0.md)、[B渲染计划](../tmp/native-render-resume-20261031-r73-r74/b/render-plan-r0.md)、[C宿主计划](../tmp/native-render-resume-20261031-r73-r74/c/host-plan-r0.md)共同限定；来源审计分别见[A真正LIGHT](../tmp/native-render-resume-20261031-r73-r74/a/dnc-consumption-review-r0.md)、[B PREM](../tmp/native-render-resume-20261031-r73-r74/b/prem-consumption-review-r0.md)及[C局部灯／宿主](../tmp/native-render-resume-20261031-r73-r74/c/local-light-host-review-r0.md)。

## 1. 完整模块与准确边界

本轮闭合“真实两源冷解析／编译→显式日时与独立global→同HMODEL时钟及真正LIGHT→同sample的Terrain／Unit→真实draw／完成呈现→同Doc暖恢复→Save保真／新PID冷12h”。只落77BA30数学叶或只把12常量改成hour均不构成完成。

沿既有标准DNC的Stand／实际序列选择、合法Type1/2及非相机依赖准入，不扩任意LIGHT。sprite+0x2C的signed word大于−1时作为setter索引，否则回0；同sprite+0xA0相位先MULSS×1000再CVTTSS2SI，ECX取sprite+0x20的同HMODEL，进入12F500→HMODEL+0x98的CAnim→77A370／77BA30。789EB0从同CAnim+8的16B槽、按当前序列BYTE读取实际int32 frame，再供77F2D0／77A940／77D350消费。R74的77C2F0／77C560是Camera域，不接本链，不新增外证。

clock+4绝对位型为0时置钟不写frame；NonLooping bit0为夹取，越界OR符号位，loop按signed整数规则回绕（负整周期可落duration）；写后通知失败不倒退已写frame。原返回状态不是V3事务错误。A保完整整数、flags、node／LIGHT hint和no-write，不能每次从raw／默认值重生。

真实LITE节点及祖先作为新geometry-free定义的根，复用Game节点轨道／算术与NodePoseResult.NodeWorld；其已含一次−pivot，不再用NodeStack漏补或重复pivot。77F1D0的mode1后以 `(0,0,-1,1)` 作含平移点变换，不能用归一化负第三列。原record无normalize仅是记录层；最终保B现device-equivalent normalize／shader符号。局部点灯、自动世界昼夜速度／DayLength／Game VM、Camera属性、PREM／附件／父材质及原机配对视觉均不扩入。

## 2. 唯一接口与两源拥有权

外部仅扩现 `terrain.view`：`TerrainViewControl.TimeOfDayHours *float32`，读面 `TerrainViewSnapshot.TimeOfDayHours float32`。沿有限 `0<=hour<24`、f32位型no-op、ExpectedEnvironmentRevision、Doc／作者CAS、memo、现Blight允许域及Fog／ShowBlight原子组合；无新操作／GUI／任意灯RGB或方向输入。observe原typed门必须接纳hour-only正文；HTTP／MCP进入同Command／worker，数值与实际接纳仍归C owner。

| 所属 | 锁定内部合同 |
|---|---|
| A冷定义 | `CompileDNCGame(model *Model, source ClassicDefinitionKey, options ClassicCompileOptions, config DNCCompileConfig) (*DNCDefinition,error)`；config含真实Misc的ScaledAnimTime／DayHours。`Info()`至少含Key／SourceSHA、Format／Target、Game NodeDomain、Config、DefaultSequence、LightCount、RetainedBytes。沿现Target=ClassicKKWEEditorD3D8，由专用Game入口与DNC key隔离，不增Target轴或升旧ordinary Node ABI。 |
| A运行 | `NewState() (*DNCState,error)`；`Prepare(before *DNCState, input DNCPrepareInput) (*DNCState,*DNCSnapshot,error)`。Input含Stamp RibbonFrameStamp、Hour、独立GlobalElapsedMS、EnvironmentRevision；state.Clone深拷可写暖态，Prepare不改before。 |
| A冻结结果 | Info含Stamp、DefinitionKey／SourceSHA、Time ClassicTime、Hour、EnvironmentRevision、RecordCount。Record返回真实enable／positioned、原XYZ向量、两组packed颜色／强度及发布值；SourceType明确只表原LITE Type，不是rec0／rec4。Lighting返回自有双组结果；Reframe只重贴Stamp共享不可变body，不改clock／global／hint／环境控制代。 |
| C资源／状态 | `Prepared.DNC *PreparedDNC`持两槽真实ResourceSource／Format／Config／不可变定义及冷seed；同一实际源冷一次parse／compile，两槽可共定义但state独立。Controller持同Doc dncRuntime及最近逻辑输入／双snapshot，热路径不读MPQ／MDL、不重编。 |
| B来源绑定 | `InitialScene.DNCBindings [2]DNCBinding`，项为`{DefinitionKey,SourceSHA mdx.ClassicDefinitionKey}`；0 Terrain、1 Unit，可同源、不得半槽。`ModelFrameInput.DNC [2]*mdx.DNCSnapshot`借本样本双结果；双零绑定保旧静态环境入口。 |
| B共用消费 | `DNCEnvironment(base EnvironmentState, snapshots [2]*mdx.DNCSnapshot) (EnvironmentState,error)`只读Lighting自有值，在唯一代码处XYZ→XZY，不提前归一化；供C冷／控制及B帧内复用。Open／SetEnvironment／本帧ownEnvironment各在实际设备接纳点保一次原归一化。 |

冷Prepare沿真实WorldEditData两模型选源、MDX／MDL缺失回退与坏资源不回退。新Game编译承担本消费者LITE roots／Type1/2／相机资格，不先为同消费者重复BuildSceneLightRig；Legacy旧入口不变。定义、冷seed、snapshots及候选内存纳现冷credit／receipt／恢复报价，按真实identity去重；不加预算框架或伪造GEOS／PRE2凑NodePose入口。

冷构造用真实Doc／作者／Sim1及12h／global0；Sample0／Pose0／Camera0允许作为CPU构造header，不能人为分配Sample1冒帧票据。B只收最终真实ModelFrameInput stamp重贴后的结果。

计量接口也纳入本批：`QuoteDNCGameCompile(source RibbonCompileQuote,maxWorkSteps uint64) (DNCCompileQuote,error)` 给WorkspacePeakUpper／RetainedUpper／WorkStepsUpper；仅O(1)消费现原字节结构quote，不重扫raw／Model。`DNCDefinition.Quote() (DNCQuote,error)`给NewStateBytes／SnapshotBytes／PreparePeakBytes／CloneBytes／ReframeBytes／LightingCopyBytes／WorkStepsUpper；`VisitDNCAllocations(roots []DNCBudgetRoot,visit func(identity any,bytes uint64)error) error` 的root为Definition／State／Snapshot三个指针。A冷一次持typed allocation目录、缓存Info／Quote，按实际指针／切片backing＋cap及同一NodePose visitor yield去重，不按key合并独立state。

C复用modelRead先Size／encoded预扣、既有结构quote，再核DNC compile的RetainedUpper／WorkStepsUpper，并以WorkspacePeakUpper一次hold覆盖Parse→Compile并存峰值（已含ParseWorkspace，不再叠加ParseWorkspace或RetainedUpper）；不以GameVersionAdmissible额外改变标准DNC源资格。编译成功先以Definition-only实际visitor将hold原子兑retained，再释放parse／compile workspace，definition不回持Model/raw；NewState／初始Prepare各在相应quote独立预扣后执行，最终mixed visitor转冷receipt。热两槽PreparePeak已含next＋snapshot＋临时node/globals，不能再加NewStateBytes／SnapshotBytes；before／旧snapshot已记resident，不加到额外量。clone／reframe／Lighting各用相应额外上界，经现clock／恢复／terrainWorkspaceCredit核算，成功只访`Definition=nil`热根转实际retained，不每tick重扫cold；State／Snapshot只存definition key／值，不回持旧Prepared冷Model图。暖恢复沿既有旧resident加额外双CloneBytes／候选后再Clone；共享body／旧flight沿真实引用退场。不增quota、反射或预算框架。

## 3. 实际global、控制代与逐帧时机

权威独立global是 `playbackClock.globalMS() = globalOffset + uint32(timelineUS/1000)`。现 `PlaybackControl.GlobalElapsedMS` 改offset；暂停、倍率、installed／suspended均由原clock管理。ProcessRuntime.globalStep的物理dt／stepSerial／animationNow不是这个global，不从hour转换。

正式runtime路径在 `Controller.prepareModelFrame` clone候选clock、`candidate.advance(c.ownerNow,frozen)` 后调用 `runtime.publishEffects`；必须取其**最终返回** `input.GlobalElapsedMS`及实际stamp。pending／reframe可能复用lastBundle的旧clock，不提前按now另算。无runtime的既有fallback也从该函数创建的input取值。

普通playing tick保持已接纳小时，按两源各自GLBS处理该真实global；输出进入本sample双snapshot和同一672B uniform。**EnvironmentRevision仅随显式terrain.view控制变化，不随每tick递增；不每帧SetEnvironment。** 新global可在相同控制代产生不同光正文，现frame digest已有uniform／global／sample，不建平行hash或计数器。

`publishEffects`沿私有可选尾参`dncFrameWork`接本次两源工作量／可复用global的小值，旧调用省略时为0。其原scalar＋RIBB preflight加入本帧需要的DNC工作后共守同一modelPublishMaxWorkSteps；pending／reframe在选中旧bundle实际global后只计新增DNC输入，同逻辑输入纯Reframe不重计pose。没有第二quota、公开计量字段或回调框架，也不回滚此前已接纳globalStep。

复用键为同源两binding、EnvironmentRevision、hour bits和独立global。仅实际header变化调用Reframe，不能重复置钟／推进hint；global、hour或环境控制代变化须真实Prepare。C控制候选不分配真实frame sample，B只接最终返回input对应的真实header。

## 4. 原子接纳、失败及暖冷

显式 `acceptTerrainView` 先原CAS／memo及完整变化判定。变化时取当前已接纳 `c.playback.globalMS()`，对同来源两state准备候选，再用共用DNCEnvironment形成next Env；一槽失败、适配／预算／资格失败均丢全部候选，不改双state／旧Env／控制代。一次SetEnvironment成功后，再核Doc／Prepared／renderer／generation，C同owner一次换入双next、snapshot与Prepared.Scene.Environment，沿现markFrameGoal。

同tick后的真实frame若最终global不同，再Prepare一次是不同输入；相同则Reframe。根已接受这个控制事件＋普通frame次序，不扩延迟ack／新队列。普通frame也先收齐双源候选；一槽失败不推进另一槽、不准备新DNC页。双源CPU已接纳后若B／GPU失败，保暖态及冻结结果供重送／恢复；不回滚此前已接纳FX globalStep，不读时钟重算，不把旧图标新sample。

B按InitialScene binding分别核双源key／SourceSHA、Doc／作者Revision／TerrainOrder／SimulationRevision／SampleSerial／PosePublishSerial／accepted CameraRevision、global、hour和EnvRevision；不匹配不回退旧光。Scene／ViewEpoch由renderer当次绑定，非A stamp自带。ground／shade camera上传及模型页都取同一f.uniform，保PerFlight及旧lease，不只更新模型。

同Doc恢复先原SameResources及DNC definition/config/binding一致，再clone双clock slots／flags、node／LIGHT left、no-write和已接纳复用键／不可变snapshots；不按12h／seed或最终颜色重建。下一真实sample按实际global重贴或重采。新Doc／新PID冷一次重建12h／独立global0；显示override不写作者，不增Undo历史，不增W3I／Misc／模型或状态writer。Save仍原作者／派生写集，独立审计保未授权成员与原资源正文。

## 5. 整批37路径授权

下表29产品路径及8文档已由根base＋r1批准，按各owner完整实现，不先做数学／版本子集或扩大白名单；测试执行／产品运行仍归根集中授权。

| owner | 精确候选路径 |
|---|---|
| A8 | 新`internal/war3/mdx/dnc_game.go`、`internal/war3/mdx/dnc_clock.go`、`internal/war3/mdx/dnc_light.go`、`internal/war3/mdx/dnc_clock_r73_test.go`、`internal/war3/mdx/dnc_game_r73_test.go`；改`internal/war3/mdx/node_pose.go`（仅DNC私有roots／额外LITE hint银行，旧ordinary key／算法／ABI不改）；改`internal/observe/terrain_view.go`；新`internal/observe/dnc_time_r73_test.go`。 |
| B8 | `internal/render/types.go`、`internal/render/renderer.go`、`internal/render/lighting.go`、`internal/render/model_sample.go`；新`internal/render/dnc_time_r73_test.go`、`internal/render/dnc_time_r73_gpu_test.go`；`scripts/build.ps1`、`build/windows/version.rc`（后续获授时才改.47）。 |
| C13 | `internal/sceneimport/import.go`、`internal/sceneimport/resources.go`、`internal/sceneimport/model_budget.go`；新`internal/sceneimport/dnc_resources.go`、`internal/sceneimport/dnc_time_r73_test.go`；`internal/app/blight_view.go`、`internal/app/controller.go`、`internal/app/playback.go`、`internal/app/recovery.go`、`internal/app/types.go`（仅Version.47）；新`internal/app/dnc_runtime.go`、`internal/app/dnc_time_r73_test.go`；补授`internal/app/effect_frame.go`仅合入同帧DNC工作预检，旧调用0额外工作。 |
| C设计8 | `docs/R73-NATIVE-DNC-TIME-PLAN.md`、`docs/CONSTRUCTION-PLAN.md`、`docs/INTERFACES.md`、`docs/RENDER-BEHAVIOR.md`、`docs/EDIT-SAVE-DEPENDENCIES.md`、`README.md`、`docs/R17-EXISTING-EVIDENCE-INTAKE.md`、`docs/NATIVE-EVIDENCE-REQUEST-R17.md`；后两仅日期追加。 |

shader／SPV、frame.go／model_pages.go、普通几何／材质、旧表、封存报告／计划和旧失败不改。没有新GUI、Game VM、外证工具、通用灯setter或验证框架。接口若发现新的直接依赖，先向根给出实际调用点再纳整批。

## 6. 固定CPU／fresh race与唯一GPU

待集中执行的CPU与fresh race各同一5包9整主／4直接旧子／13终态记录：

| 包 | 精确主名 |
|---|---|
| mdx | 新TestR73DNCClock、新TestR73DNCGame |
| observe | 新TestR73DNCTimeTransport |
| sceneimport | 新TestR73SceneImportDNCTime、旧TestR70SceneImportDNCGameColor |
| app | 新TestR73DNCEnvironmentOwner、旧TestR67TerrainViewFogControl |
| render | 新TestR73DNCTimeRenderConsumers、旧TestR70DNCColorConsumers |

新6主不以T.Run造矩阵；必要具名case在主内覆原置钟边界、真正LIGHT／roots／hint/no-write、source冷一次与坏槽、typed两transport、CAS／memo／组合、playing真实global和旧flight／暖clone。旧TestR70SceneImportDNCGameColor与TestR67TerrainViewFogControl各有2直接子，整主及原4子完整保留，不裁子；旧R70主沿原独立输入环境绑定，不能改旧表。直接9主的重跑成本小于新聚合／复用机制，沿现定向run，每包每模式一次编译，不跑无关全仓／旧GPU大矩阵。

唯一 `TestR73DNCTimeGPU`：1scene、1 image copy、3点。复用R70/R3现Scene／页／shader／completion，B直接真实ParseMDLSource→CompileDNCGame→NewState→Prepare，不冒调用C公开Prepare；C真实MPQ／Prepare另验同一两源正文。两geometry-free源均VERS800、Stand[0,60000]、Directional、强度1／ambient0、zero pivot；Scaled=2、Day=24。KGTR在0为 `(3,0,-3)`、1000为0，Terrain动画BGR在0红／1000绿，Unit在0蓝／1000红；Unit KLAV用独立GLBS period2000、0关／1000开。

目标0h/global1500给原XYZ向量 `(3,0,-4)`、XZY `(3,-4,0)`，设备归一化后上法线点积0.8；12h/frame1000方向点积1。事前目标表：地表 `(130,143)` RGBA `[204,0,0,255]`，Unit受光GEOS `(256,240)` `[0,0,204,255]`，真实Unshaded `(128,240)` 白255，容差 `[1,1,1,0]`。固定12h会换色，w0丢平移为255，global0使Unit黑，三个反例各有区分力。具体源／独立几何／推导按B计划，根首函数前独立复核，不从got移动点或回填。

实施获授后才由B写唯一 `b/gpu-expected-r0.json`（policy=`r73-native-dnc-time-independent-r0`）；A只读交叉、根首相关函数前冻结bytes／UTC ticks，不算文件hash。环境 `TERRAIN_V3_R73_EXPECTED_PATH`；GPU新槽 `bin/0.17.47/verification/r73-gpu-r0/{dnc-time.png,dnc-time-receipt.json}`。标准回执明确ActualGPUExecuted／Passed、1scene／1copy／3检查及NativePixelGold=false；未运行不写通过。

## 7. 真实HTTP／保存冷开与执行门

沿现R45/R71侧车及真实派生输入，不新地图框架。两源／Misc采用同一事前正文；通过现playback Pause＋独立GlobalElapsedMS=1500到达稳定目标，再发日时0／12、位型no-op、旧CAS拒绝及与Fog组合原子拒绝／成功。普通playing再证明hour和EnvironmentRevision不变、实际global／sample／双槽光正文变化；错误一槽、重送和warm保态由CPU及真实owner分层，不以注入expected替代来源。

限定真实链还含作者改动／Undo／Redo各新帧、同Doc暖恢复、Save1独立审计、同EXE新PID冷12h／global0和Save0。每次显示／作者作业核Doc／作者／Env／Sim／sample／Scene／ViewEpoch及真实completion／present；PNG按本轮事前目标由根查看。Save独立核原资源／非写成员保真，作者Written／ByteChanged／attributes元数据按实际分列，不冒未重算checksum。精确HTTP调用和图数由根在首运行前据现工具冻结，不扩天气／Fog大组或正常Close矩阵。

根已审三owner完整路径、接口／独立输入及base＋r1共37路径并整批批准；[实际off环境](../tmp/native-render-resume-20261031-r73-r74/root/environment-r0/result.json)仅授owner在逐项导入environment.json后用所列gofmt格式化白名单Go文件。owner不自行编译／函数／产品运行；完整实现源审及第一提交后，根集中固定CPU／fresh race、必要GPU和HTTP保存冷开。目标.47须由实际构建再确认；实现及修复验收各独立中文提交，由根串行Git，不push／tag／覆封存。

owner实施阶段仅静态源审及上述off环境gofmt，编译／函数／产品／HTTP／GPU运行0、删除0；不Git修改／文件hash／config／注册表／原PE或IDA新采／派生。根整批tmp预算≤256MiB（公共tool-cache不重复计），Go／test.exe／build工作仅根指定bin/.47/verification新槽，旧拒清不重试。完整视觉继续推进、未完成，KKWE未启动。
