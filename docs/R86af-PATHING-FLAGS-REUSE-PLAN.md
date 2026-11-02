# R86af：单次地形flags内复用只读输入

2026-11-03。维护基线`a24a6b3`，继承产品`d4e70b398649a1feb40c3662f4970548f5577886`，原`?? nul`保留。根已审定本计划并整批授权A一产品／两测试完整实现，集中验收待做；阶段只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。goal仍active，原图Save0、保持既有组合，其它覆盖／KKWE／worktree暂停。

依据[R86ae](ACCEPTANCE-R86ae-MODEL-JPEG-VALIDATION.md)同source profile：BindPathingRules累计约1.97／allowed1.91／point1.38 CPU秒inclusive不相加；flags原按0→5六次allowed重复查询。本轮只消同次输入重复，不重做高度核／新groundKernel，不预填耗时或内存收益。

flags栈内tile／nearest两固定槽，各含ready／[7]byte value／error；坐标分别(px/4,py/4)与((px+2)/4,(py+2)/4)。边界纯值一次，Special FirstAtCell／PathingPixel在原可达分支惰性一次，像素值／inside／error一同保存，stage原会写的非nil错误原位重放，成功命中不清旧错。

A已闭、根认可point纯同步链：首次仅围一次k.point保存oldErr→view.err暂置nil→捕获本次slot.err→成功恢复oldErr；每次逻辑读取仅重放非nil slot.err，成功命中不动view.err，防继承E伪装本次错误而覆盖后来F。链内不读旧err、无policy／外部／异步回调，不扩至waterClass／physicalCliff／visualHeight，不改point／project签名。

保原0→5类别及可达门，不提前读不可达点／Special／cliff；类别3仍nearest绕其它门，water special／普通水类／Special越界许可与RGB位／cliff及4-5位／ground palette均原样。projection mask、水位第二次project、Stage getter、冷／局部尾及维护错误拒接、COW／预算／失败零发布保持；allowed原仅一个生产caller，体并入flags局部判定，不留双算法。

仅一次flags有效：brush_blight可同kernel写pointPlan，故不跨flags，不加map／kernel字段／counter／harness。拟A唯一产品`internal/editdoc/pathing_terrain.go`，仅`pathing_reference_test.go`／`native_pathing_maintenance_test.go`扩现父；不改terrain_patch.go、其它测试或[原接口](INTERFACES.md)／[WPM编辑派生保存合同](EDIT-SAVE-DEPENDENCIES.md)，不是单位导航／游戏模拟。

根集中CPU120秒／race360秒，仅以下8原完整父及全部子项：

- `TestR2PathingFullTerrainColdReference`
- `TestR2PathingBindingAndColdInputOwnership`
- `TestR2PathingLocalCOWReadsAndFailure`
- `TestR6DryCliffRampHeightPathingHotReference`
- `TestR9SpecialSharedRuntimePathingAndHistory`
- `TestR21MaintenancePathingBoundsLowSixAndSelectorFeedback`
- `TestR21MaintenancePathingSaveRecoveryHistoryAndBudget`
- `TestR18HeightPathingWarmSaveAndReopenPolicy`

两现父只补tile≠nearest／类别组合、真实Native读取错误捕获／重放、成功保继承err及失败零发布；独立expected与原reference不从got回填，不加测试注入。其余父仅复用；普通干平格allowed直接point约10→2仅源码可能性，不冒全核两读／实测收益。

根各一次production／main-only构建，沿R86ae入口先完整首开原图，再采reopen前→新Doc安装，Ready不纳窗；记actualsource／old token／Step／pose与CPU包含，不预填新source。计时观察前核EXE停旧PID281528；诊断核路径停、WaitForExit并精确清本轮base后，才正式cold／reopen／far三PNG／自然Win。Save0，`tmp/r86af-pathing-flags-reuse-20261103/`上限128MiB，`bin/0.17.52/`新source槽，复用现工具。

无新heap／GPU门／全仓／FPS／HTTP编辑Save／KKWE，旧证据保原source，不改FW／GC／版本／AGENTS／旧报告／暂停worktree或nul。A完整实现后仅最后一次full-off gofmt三Go，根在全批完成后保存检查点并集中验收；C仅维护本计划首末／施工表顶部后冻结，不Go／gofmt／test／build／run／Git／清理／派生／config读写stat或文件hash，不写产品／测试／接口。

## 2026-11-03首轮失败归属与必要测试修复

首轮CPU／race实际source为`3a5f38113570a20e8c927878cc4fc7ab2bdedfca`：8父中6父通过，R2／R9失败，无DATA RACE。R2新子在Bind前独立reference得到1c／期望1d，输入漏设Ground[1].Walkable=0；A已补该输入，独立want1d不改，不归新flags产品错误。

R9既有子在special_pathing_test.go:198要求Touched失败；根以旧a24a6b3产品的单文件overlay仅跑该R9，同处同失败，原件在本轮tmp的baseline-r9-r0-result／log。源码确认此raw Height走skipTerrain=true且夹具未BindTerrainRuntime，不能把它当真实M；该overlay只作基线归属，不是额外产品采样。

根必要扩A测试白名单至`internal/editdoc/special_pathing_test.go`，仅原R9该子将Touched期望改为此未绑定M夹具的不触碰，并中文注明证明范围；far／dirty／revision／UndoRedo及全部WPM期望保持。产品／API／INTERFACES／D02不改，原计划正文不重写。

必要测试修复已完成，根按R2／R9两个完整父CPU／race保留复验原件，原6父通过保3a5f381来源；复验详细结果留最终三维护统一收口，不把首轮失败改写为整8父首遍通过。当前待根保存修复检查点后构建／观察，其余范围沿原计划；C仅追加本节与当前表，不碰测试或执行Go／测试／产品工具。

## 2026-11-03最终限定验收

产品来源`3a5f38113570a20e8c927878cc4fc7ab2bdedfca`无产品修复，必要两测试修复及维护保存`253bec1a2e3b0be7a83f1ace0f79c7b984dc85a3`；两构建／诊断／正式actualsource为253bec1。CPU／race按名称组合最新各8父49含父PASS，无最新FAIL／SKIP／DATA RACE：6父保r0，R2／R9为3a5＋两测试输入M的r1，首轮exit1与旧baseline原件保留，不冒整8同次／首遍通过。

两构建exit0且production ready=true；reopen profile8.42秒／9.93 CPU秒，BindPathingRules0.83／point0.48对原1.97／1.38，inclusive不相加、不作独占wall或稳定A-B结论。旧allowed已并入flags，不按旧名消失推0调用；诊断核EXE停、WaitForExit后精确清本轮base再正式，三项后处理有效。

正式cold14.782／reopen12.828／install8.734秒，三PNG／根看cold-far整体保持、模型统计同前，Busy429、Save0、PID308340可见；自然Private1,463,209,984 B基本持平，未证内存改善。末次tmp63,984,040 B／130文件＜128MiB、非连续峰值；来源组合、Native Record→Apply未知位与Stage成功读边界及未验范围见[限定验收](ACCEPTANCE-R86af-PATHING-FLAGS-REUSE.md)。本次仅三维护，产品／测试／合同／旧报告保持，goal仍active，后续授权见[当前表](CONSTRUCTION-PLAN.md#当前状态)。
