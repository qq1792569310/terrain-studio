# R76：Game无BONE模型的WORLD预览政策

2026-10-31。起点`9188b2b25ea1f1d164b87859294b86a86b23b3de` clean，拟版本`0.17.50`。根已审定本批13路径及3包10完整父主合同，各owner完整实施中。共享r2输入已在首次函数前生成／独立审计并冻结；产品与输入准备可并行，独立expected不得由新产品got回填。计划与完整实现同一检查点，最终验收另记，不预填产品构建、测试或draw通过。实际产品及进度只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)，R75实际来源保[.49报告](ACCEPTANCE-0.17.49.md)。

## 1. 范围与证据层

覆盖全面第一、视觉大差不差第二，细微差异可略。本轮针对明确`ClassicNodeGameArithmetic`且实际BoneCount为0的GEOS，按V3政策复用现`ClassicNoAnimationTree`，由实例WORLD变换几何；不伪造Bone／HELP palette，不清HANIM，也不省主mesh或FX。

本轮原[编译入口](../internal/war3/mdx/classic_compile.go)在有HANIM而无BONE时拒绝GEOS。按[真实资源分域](../internal/sceneimport/classic_resources.go)，`i.model`为GameD3D9／true，`i.modelRequest`为显式Legacy／false，后者的exact参数不选择Game。C旧`TestR16SceneImportRibbonPureMixedAndSpecializedSources`中`CompileClassic`与`i.modelRequest`两项均为Legacy负控，原源及断言完整保留；只在同父主另加正式`i.model`的Game WORLD＋FX正控，不替换旧负断言。原生471DB0特殊构造及空MTGC不能证明本政策：A已核该输入来自全局palette，不能由源BoneCount0推出原生WORLD。新规则明确是**V3覆盖政策，非原生WORLD等价已证**。

原DotA没有本轮具名NoBone漏画实例；先前三条YTlb实际为无Death的LOSBlocker，见[已封事实更正](ACCEPTANCE-0.17.49.md#2026-10-31事实更正三条ytlb来源)。本轮以独立合法受控源验证真实pipeline，不宣称修复了原图已发现漏例；不实施预置死亡方案或完整游戏死亡状态机。

## 2. 唯一准入差异与现有消费者

`classic_compile.go`仅调整蒙皮路径选择，语义条件为：`HasAnimationHandle && (BoneCount != 0 || NodeDomain != ClassicNodeGameArithmetic)`。BoneCount指实际Bone槽数，HELP或其它节点不冒BONE。除这一个条件外，原结构／几何／材质／轨道校验不动。

| 域与实际源 | 行为 |
|---|---|
| Game节点域、BoneCount0、有GEOS | 保`ClassicNoAnimationTree`，真实顶点／法线／索引经现实例WORLD；源MTGC／MATS／GNDX保冷导出，但不作蒙皮消费 |
| 有BONE | 原严格Bone槽／MATS／GNDX与组检查和实际蒙皮路径保持，不借本政策放行坏绑定 |
| Legacy或其它原域 | 原资格／拒绝及NoAnimationTree条件保持，不从版本、材质域或扩展名猜Game |

HasAnimationHandle不清零；材质、GEOA、TXAN、NodePose、真实PRE2／RIBB、global与现时钟照常编译／采样／发布。HELP动画可以驱动其真实FX，不能把HELP矩阵伪装成GEOS骨调色板。没有新策略轴／字段／接口／布局／CompilerABI／key／tag，原成功定义的运算与来源公式不变；此前被拒的候选无成功Definition可迁移，不建alias或补缓存版本。

正式资源仍经现map／client来源、Parse／compile及真实纹理到Ready、注册、同sample publication与draw，不造替身或任意灯／材质setter。无新增sceneimport／app产品行为路径；C只改版本、在既有父主追加正式Game正控并新增真实入口测试，原Legacy负控不动。D-02保存合同不变：DOO权威PositionZ保持原政策，局部高度／UndoRedo应保持其World与动画锚，不新增单位式地高跟随；暖恢复保真实资源／时钟／尾，Save原DOO／模型／纹理保全，新PID按保存源冷建。

## 3. 独立输入与实际闭环

根已完成r2工具格式／构建／[生成](../tmp/r76-preplaced-dead-20261031/root/nobone-input-build-r2/generate-result.json)与[独立audit](../tmp/r76-preplaced-dead-20261031/a/nobone-input-audit-r2.json)，均exit0，audit passed=true；[首次函数前冻结](../tmp/r76-preplaced-dead-20261031/root/input-freeze-r0.json)7件实际输入的路径／size／mtime，beforeAnyTestFunctions=true。预期来自事前源与独立算术，不从新产品got、回执或截图反造；C只消费同一份源，不另造假Bone样本。工具r0编译签名误用、r1生成SLK一基索引错误保[原件r0](../tmp/r76-preplaced-dead-20261031/root/nobone-input-build-r0)／[r1](../tmp/r76-preplaced-dead-20261031/root/nobone-input-build-r1)，不是产品失败；本次输入成功亦非产品渲染通过。

实际目录为`bin/0.17.50/acceptance/r76-nobone-input-r2`，唯一环境入口`TERRAIN_V3_R76_INPUT_DIRECTORY`；[fixture.json](../bin/0.17.50/acceptance/r76-nobone-input-r2/fixture.json)→[expected.json](../bin/0.17.50/acceptance/r76-nobone-input-r2/expected.json)，schemaVersion1、policy仍`r76-game-nobone-world-input-and-save-r0`。共享[source/nobone](../bin/0.17.50/acceptance/r76-nobone-input-r2/sources/nobone.mdl)、[bone](../bin/0.17.50/acceptance/r76-nobone-input-r2/sources/bone.mdl)、[grid.tga](../bin/0.17.50/acceptance/r76-nobone-input-r2/sources/grid.tga)由`expected.noBonePreview.profiles[].sourcePath`及统一texturePath绝对路径读取；[派生实际map](../bin/0.17.50/acceptance/r76-nobone-input-r2/r76-nobone-world-0.17.50.w3x)10033987B，连同audit正好是冻结7件，不读旧r0／r1输入槽。

profiles为nobone／bone，rawcode R76N／R76B、模型R76/NoBone.mdl／R76/Bone.mdl；BoneCount0／1、NodeCount3／4、SkinMode1／2、GEOS各2。NoBone为HELP0→PRE2 1／RIBB2、MTGC0；骨对照另有静态BONE3槽0／PIVT4、GEOS MATS0，合法GNDX各GEOS4项全0。

固定观察为Stand seq0[0,1000]／Flags0、paused／独立global0，显式frame250与750。frame250时材质0 KMTA与GEOA0 Alpha均为1，frame750时两者均为.5；材质1 TXAN的X平移0→.5令右板橙→青，HELP平移仅驱真实FX、NoBone GEOS保持实例WORLD。源／两时点独立数学预期保持，只消费上述冻结expected，不自行补算或回填；输入通过不替代相应函数、实际新帧与draw。

原图及R75封存输入保持；派生图明确列新增／改写成员与实际DOO实例，保未授权成员。B复用R75 HTTP／budget／launch／strictStop，最小适配版本／来源／输出范围和新观察，不新建框架、不运行旧大矩阵。

实际路径为公开Open／Prepare→同身份完成／呈现receipt与聚焦PNG承draw→一次合法局部高度与UndoRedo（DOO World保持原作者Z）→同Doc暖资源／时钟与新帧→Save1独立成员审计→严格Stop→同EXE新PID冷开Save0／新帧／PNG→严格Stop。CPU的Ready／采样不能冒GPU可见，PNG非原机配对；不加独立GPU大矩阵，实际draw由这条公开HTTP链承证。

观察分层：现`/v1/placements`提供DOO作者全值，playback保Handle／Asset／Source／Sequence／Frame，但不返回DOO render.World；不新增公开World接口。实际WORLD矩阵由C新生命周期测试读取真实scene／renderer对象承证；HTTP只核作者全值、真实资源／锚及完成新帧／PNG，不把作者推算冒矩阵回读。

## 4. 已审定13路径与测试映射

| owner | 已审定完整写集 |
|---|---|
| A2 | `internal/war3/mdx/classic_compile.go`、新`classic_nobone_r76_test.go` |
| C4 | `internal/app/types.go`仅Version.50；`internal/sceneimport/ribbon_resources_test.go`同父主仅追加`i.model`的Game WORLD＋FX正控，`CompileClassic`／`i.modelRequest`两Legacy负控及原源正文完整保持；新`internal/sceneimport/nobone_preview_r76_test.go`、`internal/app/nobone_preview_r76_test.go` |
| B2 | `scripts/build.ps1`、`build/windows/version.rc`仅.50版本接线 |
| 正式5稿 | 本文件、INTERFACES、RENDER-BEHAVIOR、CONSTRUCTION、README；不改R75已封计划／验收、D02或AGENTS |

最终选择为3包10个完整父主，不裁旧子项；子项与终态按实际源／执行收集，不相加复用结果冒一次全跑。

| 包 | 完整父主与直接目的 |
|---|---|
| `internal/war3/mdx` | 新`TestR76GameNoBoneWorldGeometryPolicy`：Game无Bone WORLD／完整动画与FX资格、源组导出及Legacy／有Bone负控；旧`TestR3ClassicDefinitionRejectsBadBindingsAndClassifiesUnsupported`、`TestR3ClassicDefinitionThreeIdentityAndBoneSlots`、`TestR3ClassicDefinitionDefaultSequenceAndNoTree`、`TestR3ClassicDefinitionGNDX255AndAllGroups`保原绑定／无树边界 |
| `internal/sceneimport` | 新`TestR76SceneImportNoBoneWorldPreview`：真实map公开Prepare、源／纹理／冷信用／WORLD与真实FX；旧`TestR16SceneImportRibbonPureMixedAndSpecializedSources`新增正式`i.model`正控，完整保`CompileClassic`／`i.modelRequest`两Legacy负断言 |
| `internal/app` | 新`TestR76NoBoneWorldAuthorRecoveryAndSave`：真实准备安装、局部作者／UndoRedo／World不联地高、动画及暖Save冷开；旧`TestR16ControllerRibbonPostorderTickAndMixedPublication`保共同真实发布与Legacy负控，`TestR3ControllerModelRecoveryPreservesClockAndWholeTail`保原clock／整尾 |

每包每模式一次编译，编译另计；全部选中组共用CPU120秒／fresh race360秒函数预算。无无关R74／整仓／FW／普通FPS或独立GPU大矩阵，无新镜像公式测试。若发现额外直接产品文件或输入前置不合法，先由根具名补授，不默改旧gold／guard或扩矩阵。

## 5. 环境、禁做与停点

沿已实证[R76 off环境](../tmp/r76-preplaced-dead-20261031/root/environment-r0/result-off-r2.json)，授权后每进程完整继承同目录environment.json／tools.json；B父进程首次New-V3Context／Go前亦全量继承，仅TMP／TEMP／GOTMP使用其专属槽。actual GOENV为空、GOPROXY／GOTELEMETRY=off，GOTELEMETRYDIR为本轮telemetry。两个早期探针及mode修正记录保留，不以仅设置环境变量替代actual证据。旧`r76-preplaced-dead-20261031`历史槽保名，tmp上限128MiB（commoncache／bin除外）；EXE／冻结资源／PNG／Save与build-work用新`bin/0.17.50`槽，工具从现记录／PATH发现。

根已审定本批完整实现，产品与共享输入准备可并行；相关输入生成／audit及expected冻结前不得执行验证，集中验证由根执行。维护owner只维护文档，不运行Go／gofmt／测试／工具／产品／Git；其它owner的执行仍以根各自授权为界，不因本条扩权。无文件hash、config读写／stat、原PE新采、清理、派生代理或新框架。原Death调查不恢复成产品任务，NoBone政策不扩大到死亡状态机／桥面承载／自动日时；完整覆盖与视觉未完成，KKWE未启动。

## 6. 2026-10-31追加维护并集的已付工作区修复

第1—5节保形成时13路径／NoBone政策范围。该实现已保存为`d6b1919d367517f76b0e01614d9391d0b6064c7a`；实际r0产品为d6 clean，当前仅app新生命周期测试有合法前置修复：在原四尾窗口内先于Revision2完整三尾暖恢复，再继续Undo／Redo；跨SaveAs不要求逻辑来源键相等，保实际编译／几何／纹理内容检查。[该完整父主CPU修复r2](../tmp/r76-preplaced-dead-20261031/root/runs/r76-cpu-repair-r2/summary.json)已通过，与原CPU-r1九父主32个通过项各保实际来源；fresh race尚未运行。实际构建和当前状态只见施工表，不以test dirty或维护提交替换r0产品来源。

[HTTP main-r0](../tmp/r76-preplaced-dead-20261031/b/http-r0/invoke/main-r0/report/failure.json)在Open／Fog完成后首M失败。[真实live状态](../tmp/r76-preplaced-dead-20261031/root/main-r0-live-state-r0.json)的LastError确认并集workspace8391936B超过默认8MiB的3328B：122932项比固定门122880项多52。schedule已按原24MiB总cap预扣该实际workspace，但内部并集仍用固定8MiB而返回Max哨兵；**Max不是实际正文大小，不能据此认定真实正文超过24MiB**。R75／R76崖块数相同，本次Camera scope不同，不归因NoBone材质，也不冒同输入复现。180秒观察超时不证进程死亡；当时PID260728存活，后因明确产品修复[受控停止](../tmp/r76-preplaced-dead-20261031/b/http-r0/stop/r76-main-r0-product-repair/summary.json)，作者Revision1、Save0／PNG0。

### 已付workspace的窄合同

- 原`memoryUnion`、`OwnedUnionBytes`、`NewOwnedBytes`没有grant，仍守8MiB；单根`freezeMemory`、普通作者与Composite边界不变。
- 新私有`memoryUnionWithWorkspace`只接受本次已付实际workspace；导出`cliff.NewOwnedWorkspaceBytes(before,after *State) uint64`报价／Max，以及`cliff.NewOwnedBytesWithWorkspace(before,after *State,workspaceLimit uint64) uint64`测量／Max。overflow、32768表满、少付及alias规则保留；quote／测量Max仍拒绝，不当正文实数或绕过检查。
- schedule的checkPeak与最终Retained计算只传本次预检已计入的实际workspace，原24MiB总cap及全部同时持有正文／metadata／Native端点／compact收费保持；不默认提高8MiB常量或传无限授权。
- Doc只在Maintenance且quote＞8MiB时走新入口：先以`after.Cost().OwnedBytes`作新增正文安全上界，连同bnew／meta、既有Native端点和compact、实际workspace在原32MiB预算内逐项预扣，成功后才分配并集测量；不能先测量再补账。普通作者／Composite不取得此grant，原测量与封存路径不变。

无新State字段／ABI／key／Root数量、预算框架或阈值变化，不改NoBone几何／材质／FX与已冻结source／expected。原8／24／32MiB分别守各自原边界，新增的是已付临时workspace的显式测量接线，不是豁免或统一抬额。

### 追加写集与集中验证

根同意追加A五路径：`internal/war3/cliff/state.go`、`schedule.go`、`state_test.go`；`internal/editdoc/terrain_plan.go`、`terrain_schedule_test.go`。累计白名单18＝原13＋本次5，其余文件不扩。本节／接口／唯一表由维护owner先落，根审定后才授A五路径完整施工；A仅按根off环境做格式／类型编译，不自行运行函数或产品。

本修复单独定向四完整父主、CPU120秒／fresh race360秒：`TestR6CliffHeightCOWFailureAndCheckpoint`（同主新增paid／未付／少1／alias子）、`TestR11TerrainScheduleColdScopeOrderAndPNStages`（Maintenance大并集合法预扣／前缀）、`TestR75TerrainMarkerC0Snapshots`、`TestR25CompositeForwardAtomicStagesAndLeafPolicies`。子项／终态按实际执行收集；原NoBone十父主CPU按来源沿用，fresh race十主与新增四主分别记，**不冒一次十四主全跑**。修复后产品源码改变须新build，再用原冻结受控map走实际HTTP全链；r0产物／失败／停止记录保留，不预填修复成功或新构建来源。无清理／hash／config／原PE新采／派生或其它矩阵。

### 2026-10-31追加cost诊断与后续停点

上述修复已保存为969ef8faff9c3f9e0d08d216e705266a2b72090d，[产品r1](../tmp/r76-preplaced-dead-20261031/root/product-build-r1/build-result.json)保该clean来源。[main-r1真实状态](../tmp/r76-preplaced-dead-20261031/root/main-r1-live-state-r0.json)记录Open／Fog完成后首M改报“崖坡cost：实例或导出预算不足”，Save0／PNG0；180秒观察终止不证明进程死亡，PID277512随后因明确产品修复[受控Stop](../tmp/r76-preplaced-dead-20261031/b/http-r0/stop/r76-main-r1-product-repair/summary.json)，身份／session及终止回执均通过。现有错误尚不能判定OwnedMax或真实512MiB上限超额，单根freeze缓存Max亦须先取实际字段。

根补授第19路径`internal/war3/cliff/cost.go`，只扩原同一fault的Owned／Export／MaxOwned／MaxExport／OwnedMax值上下文；已授`schedule.go`只在原两错误出口补`%w`阶段上下文，由A完整实施。控制流、阈值、单根默认与本节已付workspace合同均不变，不先授单根paid信用。根将诊断与C新app测试六个自然阶段耗时log一同保存，再新build一次实际取数；log不改变测试功能／数据／expected。

原[NoBone十主race-r0](../tmp/r76-preplaced-dead-20261031/root/runs/r76-race-r0/summary.json)总360秒耗尽，app仅余263秒；mdx＋sceneimport七父主25终态通过，新app父主仅RUN，另两旧app父主未跑。无DATA RACE不能记作race通过；B复用独立app三完整父主fresh race360秒入口，待根源冻结后执行，已过七主不重跑。上述未完成项与真实draw／HTTP闭环继续待验，当前不创建正式.50验收报告。

诊断与测试log已保存为b208d8070136ec350f160a3d739421d14ebd5c23。[独立app三主race](../tmp/r76-preplaced-dead-20261031/root/runs/r76-app-race-repair-r0/summary.json)保该clean来源，ready=true／exit0、8终态，306.108秒＜360；新父主303.128秒，首Prepare安装76.795秒、两时点1.381秒、暖／UndoRedo93.836秒、Save0.254秒、冷建130.863秒，确认原剩263秒不足，未发生挂起或数据竞争。原七主25终态＋本次三主8终态为十父主分批最新33通过项；并集四主CPU／race各15终态仍保969来源，不冒一次十四主全跑。

[产品r2](../tmp/r76-preplaced-dead-20261031/root/product-build-r2/build-result.json)实际b208 clean／preserved=true，21723136B／UTC ticks639290441177531998。[main-r2取数](../tmp/r76-preplaced-dead-20261031/root/main-r2-live-state-r0.json)为PID278824、Doc f438f07b066f330107f6a14d2c5c805a／Revision1，首M的Owned=MaxUint64、Export=104、MaxOwned／MaxExport=536870912、OwnedMax=true，维护拓扑kind1／chunk112。单根freeze默认8MiB仍将Max缓存给Cost，并非512MiB实际正文超额；Save0／PNG0，已因明确错误[受控停止](../tmp/r76-preplaced-dead-20261031/b/http-r0/stop/r76-main-r2-product-repair/summary.json)，identity／session／terminated均true，driver随根受控停止退出，不冒主流程完成。

当前仅待A只读给出Maintenance已付单根信用的完整方案，尚无新行为写权／产品修复。NoBone编译／真实Prepare／CPU全生命周期与race已证；实际GPU／PNG／HTTP Save冷开仍未闭，原失败及产物不重写，正式.50验收报告、完整渲染／KKWE均不冒完成。

## 7. 2026-10-31追加Maintenance单根封存与后置Bind信用

第1—6节保形成时范围、失败和来源。本补充落盘起点23f66243d0a02d59eac92739d258101cc14e64a9 clean；根已审定本节、接口及唯一表，授A四产品源＋两现测试源整批实现，尚未集中验证。实际产品仍为§6所记b208 clean的r2；OwnedMax已证单根默认工作区缓存哨兵，不能据此当实际正文超512MiB，亦不先抬任何阈值。

### 单根freeze与M调度内的封存

State新增私有`freezeMemoryWithWorkspace(check func(uint64) error) error`及`sealWithWorkspace(check func(uint64) error) error`，旧void入口经nil保持默认8MiB。先沿现stage upper／checkPeak付freeze票据和目录元数据，再在动态map的make前报真实single workspace quote，由当前栈内回调核预算；获付后才分配、测量并填真实owned。overflow／Max／拒绝仍返回错误，不用Max作实际正文，也不把安全上界写成真实owned。

freeze元数据上界保持现页窗口，小头按当前receipt／页目录cap给上界并以8KiB保底。stageUpper不冒single scratch，真实single quote仍在动态map的make前单独核付，不能用元数据上界替代该瞬时工作区。

topology新增私有`prepareTopologyWithSealNative`，将M栈内sealer传至原next.seal位置；原public／default及costWithin不变。schedule保原guard，覆盖checkPeak、topology、freezeStage、终态与coverage的全部freeze。原24MiB并持峰值、Native边际、目录收费及真实保活／共享去重保持，先付票据再付动态single workspace，不漏掉前后态与阶段结果。

### 后置Bind先付后分配

导出`cliff.BindSchedulePathingWithWorkspace(p SchedulePatch, keys map[ChunkID]Key, check func(addedUpper, workspace uint64) error) (SchedulePatch, error)`，由M Doc调用。新clone／pageSet／票据make之前，以addedUpper沿现信用链预扣；single quote＞8MiB时，再按fullAfter安全上界＋docLive＋Native双根边际＋真实workspace，在原32MiB总预算内核付后测量。不能先make再补账，回调拒绝不得接纳未闭合的SchedulePatch。普通作者保旧Bind入口，不获该grant。

回调只在本次M栈内传递，无State／Work／Plan持久credit字段，无ABI／key／Root数量或新预算框架；无grant默认8MiB、schedule总24MiB、Doc总32MiB均不抬。`internal/editdoc/terrain_plan.go`在969已有的delta grant保持不动，不借此扩普通作者／Composite或其它scope。

### 追加写集与验证停点

累计21路径＝原19＋`internal/war3/cliff/topology.go`、`internal/editdoc/terrain_schedule.go`。本批产品四源为`cliff/state.go`、`schedule.go`、`topology.go`、`editdoc/terrain_schedule.go`；测试只用已授`cliff/state_test.go`与`editdoc/terrain_schedule_test.go`，维护只用本计划／INTERFACES／CONSTRUCTION。无其它源、README、旧封存报告或验收文件变更。

仍用现四完整父主：`TestR6CliffHeightCOWFailureAndCheckpoint`、`TestR11TerrainScheduleColdScopeOrderAndPNStages`、`TestR75TerrainMarkerC0Snapshots`、`TestR25CompositeForwardAtomicStagesAndLeafPolicies`，CPU120秒／fresh race360秒。直接覆盖默认边界、足付／少付／拒绝及后置Bind计量闭合，子项与终态按实际源／执行收集；已过NoBone组不重跑，不冒一次十四主全跑。根审源保存完整实现后集中函数、新build，再用原r2冻结map走实际HTTP新帧／聚焦PNG、作者UndoRedo／暖、Save审计及同EXE新PID冷开。当前未跑，不预填新提交、构建、修复或draw通过；off环境、128MiB tmp、无清理／hash／config／派生等原边界沿用。

## 8. 2026-10-31追加宿主持有地形根的已付工作区

§7已保存为24c8402d053d252df2e03c689674597c583012d8 clean，四父主CPU／race各16终态通过。[产品r3](../tmp/r76-preplaced-dead-20261031/root/product-build-r3/build-result.json)保24c实际来源；[main-r3](../tmp/r76-preplaced-dead-20261031/root/main-r3-live-state-r1.json)已Present Order14／token11，但focus CameraRev3后Order17在app收费→TerrainRootsOwnedBytes→cliff.OwnedUnionBytes默认8MiB拒绝，非单根freeze／cost错误。原[stdout](../tmp/r76-preplaced-dead-20261031/b/http-r0/launch/r76-main-r3/process.stdout.log)／失败与[严格Stop](../tmp/r76-preplaced-dead-20261031/b/http-r0/stop/r76-main-r3-product-repair/summary.json)保留；Save0／PNG0，不冒NoBone目标draw已验。根接受以下方案落盘审定，审后才授源。

- cliff新增`OwnedUnionWorkspace(states []*State) (uint64, error)`，用固定32768项receipt表报价，不先大map，保32根／冻结／Max；`OwnedUnionBytesWithWorkspace(states []*State, workspaceLimit uint64) (uint64, error)`测量已付workspace，旧入口仍默认8MiB。
- editdoc新增`TerrainRootsOwnedBytesWithWorkspace(roots []TerrainBudgetRoot, check func(workspace uint64) error) (uint64, error)`，与旧入口共用一次身份收集及固定[32]Surface／[16]Blight／[32]Native目录，Surface＋Blight.SurfaceRoot次序／alias／Native来源保持。真实cliff quote＋原2MiB先交回调，通过才测量；原10MiB常量与无grant默认保持。
- app原恢复收费点以parts＋upper＋真实workspace核原Instance 512MiB；纯helper先合tailR／reserved／extra，再以原单根Surface／Blight、必要借根及去重Native摘要上界预扣＋workspace，测量后只加真实owned。闭合`prepareColdModelState`／`prepareRenderRecovery`，不改原签名；scratch不入owned／cache／tail.After，无新字段／阈值／框架。

累计23＝原21＋`internal/app/recovery.go`、`internal/app/topology_recovery_test.go`。本批A产品`cliff/state.go`／`editdoc/terrain_plan.go`，测试`cliff/state_test.go`／`editdoc/terrain_schedule_test.go`；C产品／测试为上述新增两路径。维护仅本计划／INTERFACES／CONSTRUCTION，不改README或旧封存，不建正式验收报告。

三包固定四完整父主：`TestR6CliffHeightCOWFailureAndCheckpoint`、`TestR11TerrainScheduleColdScopeOrderAndPNStages`、`TestR10ControllerTopologyRecoveryRejectsCatalogOrPlanBoundaryDrift`、`TestR11ControllerRampScheduleOwnerInputAndScopeQueue`，CPU120秒／fresh race360秒，复用B定向入口；其它已过组按原来源保留，不重跑NoBone／旧R75或R25。完整实现由根源审保存后集中函数、新build，再用原r2冻结map走HTTP／PNG／Save冷开；未跑不预填通过。版本仍.50，off环境／tmp128MiB／config禁触／无hash、清理、派生等原边界沿用。

2026-10-31实际结果：§8已保存e0f226b8ff277cb177efcedf9184ec39a5638cb2 clean，held四父[CPU](../tmp/r76-preplaced-dead-20261031/root/runs/r76-held-cpu-r0/summary.json)／[race](../tmp/r76-preplaced-dead-20261031/root/runs/r76-held-race-r0/summary.json)各ready=true／exit0／19终态，race43.268758秒；[产品r4](../tmp/r76-preplaced-dead-20261031/root/product-build-r4/build-result.json)实际e0 clean／preserved=true，21741568B／UTC ticks639290483128341637。main-r4两时点近景PNG已由[根查看](../tmp/r76-preplaced-dead-20261031/root/png-visual-review-r0.json)，限定NoBone draw成立，非原机金图。随后工具把publication.Time.Global0硬等DocGlobal900而失败；A／B独立源核确认既定分域，B新r4驱动修正，产品／冻结r2输入／expected不改，原失败与[严格Stop](../tmp/r76-preplaced-dead-20261031/b/http-r0/stop/r76-main-r4-tool-repair/summary.json)保持。

main-r5同e0／r4 EXE＋新r4工具，已过近景／DocGlobal900，到edit job3be064f68fd559867d73f61b3cab2c63失败。[实际状态](../tmp/r76-preplaced-dead-20261031/root/main-r5-live-state-r0.json)为Owned=MaxUint64、Export=0、MaxOwned=536870896、MaxExport=536870912，Doc28dbe69453e6b8e04a2a8ad769fcff9b仍rev1未提交，Save0／冷开未执行；driver86712 exit1，[严格Stop](../tmp/r76-preplaced-dead-20261031/b/http-r0/stop/r76-main-r5-product-repair/summary.json)controlled_stop且三真，失败原件保留。M-only政策不能推成合法Author原生必拒结论；两时点draw已证保持，完整H／暖／Save／新PID冷开未闭，不作正式验收或完整渲染结论。

A最短只读方案已交并冻结：普通Author还经拓扑next.seal、deferred作者终seal、oldBind两次coverage seal及最终普通NewOwned默认8MiB；Composite另经author_batch.go旧PrepareAuthor及terrain_plan旧OwnedUnion。待根裁将既有cow／新增页upper传首次预算与后置重封，优先栈参数／已有真delta＋addedUpper，不添字段、不重复H。author_batch.go仍是未授候选，当前累计23，不落§9或产品；根审定后另授完整施工，不原样重跑。

## 9. 2026-10-31有预算Author的完整封存链

本补充起点19c9bfb clean，实际产品与失败停点仍为§8所记e0／r4及main-r5。根已审定以下合同并正式授A九源整批实现（七产品＋两现测试）；计划／接口／当前表随完整实现一并保存，本补充尚未集中验收，不预填通过或新SHA。

目标一次贯穿有预算Author的topology next.seal、PrepareAuthor末seal、后置Bind两次seal、普通／Composite／NewOwned及water三段旧OwnedUnion，兼顾UndoRedo。旧raw入口8／10MiB、Instance 512MiB／Doc 32MiB总限、根数／Source／Native／alias保持，不添State／Plan字段或框架。

cliff公开paid入口固定如下，旧三入口均传nil、默认8MiB，保guard及原Limits；非Scheduled但Doc work!=nil的Topology也走paid，raw public不变：

- `PrepareTopologyWithWorkspace(before *State, in TopologyInput, check func(addedUpper, workspace uint64) error) (*TopologyPlan, error)`。
- `PrepareAuthorWithWorkspace(before *State, in TopologyInput, order uint64, check func(addedUpper, workspace uint64) error) (*TopologyPlan, SchedulePatch, error)`。
- `(*AuthorBatch).PrepareWithWorkspace(in TopologyInput, order uint64, check func(addedUpper, workspace uint64) error) (*TopologyPlan, SchedulePatch, error)`。

check的addedUpper是现cow／实际COW新页及源构造上界＋freeze元数据，不是净Owned差或fullAfter；单根真实quote在map前收费。Doc私有`sealTerrainBudgetWithUpper(p *TerrainPlan, surfaceUpper uint64) error`由首planTerrain显式传构造前cow／新增页upper；Bind捕原真RetainedBytes＋addedUpper后再封，旧sealTerrainBudget重封沿已存真Retained，history仅重H、不造根。已H旧整根不得重计R；Composite最终stage真Retained之和作upper，临时upper仅作分配前W，最终R一律真实paidNewOwned／OwnedUnion量测，无新State／Plan字段。

Water的stage R已在terrain_water_batch.go:109加入batchRetained，:198调用仍处于外层defer清账前；paid gate只计batchRetained＋outer自有meta＋真实cliff quote＋原2MiB，不能再把metaBytes内同一stage R加一次。原states／Native真实端点及返回检查保持，不删预算门。Composite组装返回后history／brush再封时，外层defer已清batchRetained；净零replan期间旧草案loan真活仍扣费。

累计已存23，现授批25仅新增授权路径`internal/war3/cliff/author_batch.go`与`internal/editdoc/terrain_water_batch.go`。A本批七产品源＝上述两源＋既有`cliff/state.go`／`schedule.go`／`topology.go`、`editdoc/terrain_plan.go`／`terrain_schedule.go`；测试仍仅`cliff/state_test.go`与`editdoc/terrain_schedule_test.go`。九源＋本计划／INTERFACES／CONSTRUCTION三稿共12路径；不改README、旧封存或创建正式验收。

固定四完整父主为`TestR6CliffHeightCOWFailureAndCheckpoint`、`TestR11TerrainScheduleColdScopeOrderAndPNStages`、`TestR25CompositeForwardAtomicStagesAndLeafPolicies`、`TestR14WaterThreeCachesStagesAndNativeReference`，CPU120秒／fresh race360秒。根已核R14真实StampBrush／StageCount3直达水三段消费者，现brush_water_reference_test.go仅运行不改；R75Marker仅compact snapshot、不触该消费者，本批不重跑。已过NoBone／held app等组保原来源。A完整交付、根源审保存后集中验证；新build沿原r2冻结map／r4 HTTP工具，不改camera／scope／expected，重走作者／暖／Save／新PID冷开。未验不预填通过；维护owner不运行函数／产品／Git，off／tmp128MiB／config禁触／无hash、清理、派生等原边界保持。

2026-10-31首验证与重跑原因：§9已保存55db2825f7f281e0f0da5a840089bd9345182b2f。[CPU](../tmp/r76-preplaced-dead-20261031/root/runs/r76-author-cpu-r0/summary.json)／[race](../tmp/r76-preplaced-dead-20261031/root/runs/r76-author-race-r0/summary.json)各14通过／2失败终态，仅R6新子夹具在catalog.PrefixInput缺同次冷输入，未进入paid Author；R11／R25／R14三个Doc父主各通过，保55db来源不重跑。[实际产品r5](../tmp/r76-preplaced-dead-20261031/root/product-build-r5/build-result.json)为55db clean／preserved=true，21754368B／UTC ticks639290531079735393，CLI／PE .50／AMD64；七产品源仍为55db原字节。

A仅state_test.go责任修复：删除r76LargeAuthorCold及MDL／PrefixInput扩充，复用r10TopologyFixture小输入＋ColdSchedule核两次paid封存／拒绝／与raw键一致；原dense freeze／held跨8MiB子不变。gofmt与cliff类型编译通过，未跑修后函数；根保存该test＋本计划／施工表三路径后，只复验完整R6 CPU／race，原失败冻结。不声称大作者CPU已过；跨8MiB完整Author须由原r2 MPQ实际H／UndoRedo／暖／Save／同EXE冷开承证，新主流程尚未启动，不创建正式验收或预填修复通过。

## 10. 2026-10-31限定验收收口

[0.17.50限定报告](ACCEPTANCE-0.17.50.md)记录最终闭环。R6夹具修复已存28b7d5d5b9b7e3698db600315efc275e9fe28cf0，完整R6 CPU／race各4终态通过；与55db三个Doc父各12组成最新四父各16，旧14通过含旧R6子项，不能再加新4。其它NoBone／M／held批次保原来源，不冒一次全源执行。

实际EXE仍是55db clean的产品r5；28仅test／docs而复用，不重建或重贴来源。main-r6完成H／UndoRedo至rev4、同Doc暖／Save1，1147成员独立审计通过；同EXE新PID冷开completed=true、rev1／Save0，独立global／两时点／World比较通过。根查看六PNG，e0／r4初两图与55db／r5暖／冷四图分域保来源；所有本轮自启进程严格停止，清理0、冻结产物保留，旧失败不改写。

结论只承Game骨0 WORLD明确V3政策、材质／FX及上述作者保存闭环，不证原生factory WORLD、全原机像素、性能或完整覆盖；R76源码冻结。下一步仅审附件合同／范围，尚无后继源授权或R77版本，完整渲染与KKWE未完成；当前路线只见施工表。
