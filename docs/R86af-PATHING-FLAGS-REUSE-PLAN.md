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
