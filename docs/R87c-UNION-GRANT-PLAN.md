# R87c：MAIN上重跑压力场景、核对默认授信、并集字节遍历去掉两个Go map

2026-11-01。分支codex/r87c-union-grant，基于MAIN a129585（含R86、R87、R87b、R89、R79b）。未提交，待根审源。

## 1. 背景

R87b的压力场景（DotA全图构造后东北角小步停留210次，其余块整批淘汰，再跳回西南整批重建）在R86之前的分支上停在`schedule-candidate`，超24MiB上限8336B。R86把候选预留改为`CandidateBudgetBytes`=256MiB（纯核取3/4），本轮在MAIN上重跑。R87b还记下两件事：默认`OwnedUnionWorkspaceBytes`=8MiB只容122880个entry，未付`seal()`在全图构造后可能把Owned缓存成MaxUint64；每步移相机约0.63–1.06s花在`memoryUnionWithWorkspace`的两个Go map上。

## 2. 压力场景（MAIN，未改代码）

驱动`tmp/r87c-union/r87c.py`（jumps模式，与R87b序列相同），产物`bin/0.17.52/verification/r87c-union-grant/main-jumps-r0/`。EXE为MAIN的`go build`开发构建加临时探针（§6）。

| 阶段 | 结果 |
|---|---|
| 中心与四角3轮15跳 | 无错；首轮西南建约416块57.6s；峰值26450张/152592 entry/32768槽 |
| 东北停留210步 | 第213步（tick217）整批淘汰37.5s，无错 |
| 末轮西南整批重建 | 156.5s，无错。票据并集峰值39657张、216995 entry，去重集65536槽 |
| 其后西南起2轮跳转 | 无错，每跳0.7–1.3s |
| 南缘朝北一跳 | 补齐第0—1行，1024块全部构造，待办0，16.8s |

R87b分支在同一笔中途停住时峰值为33289张；现在整笔建完，峰值是39657张。

## 3. 默认授信核对（MAIN，未改代码）

实测（main-edits-r0：首轮跳转加南缘一跳完成全图构造，再编辑）：
- 全图构造后单根峰值28029张票据、162268 entry，超过默认8MiB可容的122880 entry。
- 三处平地各raise一笔（尺寸2、3次落点，各改5点）：SW[20,18,23,21]、SE[94,22,97,25]、NW[10,24,13,27]。每次落点3.7–4.6s。
- 撤销3次后三处都回到原值，重做3次后都回到编辑后值；撤销/重做每步2.4–7.0s。随后相机回三处，待办由10降到0。全程无维护失败、无LastError、无卡住。
- 探针：未付freeze共2次，都是冷根（≤695 entry），缓存Max为0次；默认授信拒绝0次。

原因（读代码）：V3已调度地表的作者编辑走`planTerrain`→`PrepareAuthorWithWorkspace`，拓扑与终态封存都经已付的`checkAuthor`回调（`sealWithUpper`）；撤销/重做经`moveHistory`重放同一路径；渲染侧对V3 delta直接取TerrainPlan带来的已付后继。未付的`HeightUpdate`→`next.seal()`只在未调度（非V3）地表上用。R87b报的风险对raise/撤销/重做不成立，本轮不改授信。

仍有未付封存的V3路径：`prepareTopologyWithSealNative`里调色板换代的`RebindCliffPrefix`与特殊目录的`rebindSpecialCatalog`（`n.seal()`）。全图构造后的根（约16万entry）在这两条路径上是否把Owned缓存成Max，本轮未测。

另：第一次实跑把中心选作编辑点，被`sceneimport/topology_policy.go:139`的"荒芜高度作者消费者未闭"拒绝（落点格角带0x20荒芜位，属另一能力缺口）。改选三处20×20点内无水/荒芜/斜坡且同层的平地，避开天灾一侧。

## 4. 字节遍历改动（只改state.go）

`memoryUnionWithWorkspace`不再建`map[memoryAllocation]bool`与`map[*memoryReceipt]bool`：
1. `memoryUnionCount`拆出`memoryUnionReceipts`，返回计数阶段的票据去重集与entry数；字节遍历沿用这张去重集，已访问记在按槽号的位图（每槽1bit）。
2. 分配身份进新增的`allocationSet`：开放寻址线性探测，按`entries+len(states)`一次定长（装载不超过7/8），不扩容；零值即空槽。身份数上界：每张不同票据的allocations与每个非空State都计入entries，无票据的State另至多一个身份。
3. 遍历顺序、exclude先行、重复State与无票据State的计法都不变。报价公式不变：字节遍历仍按每entry 64B计（实际约18–37B）。

实图（moves模式，R87 after-r4-moves序列：r83相机→暂停→静置20s→+900/+600→230步±64）：

| | MAIN main-moves-r0 | 改后 final-moves-r0 |
|---|---|---|
| 230步出帧耗时均值／中位 | 1.372s／1.297s | 0.984s／0.859s |
| 前10步／末10步均值 | 1.752s／1.528s | 0.825s／0.891s |
| 每步字节遍历耗时 | 0.783s | 0.135s |
| 每次字节遍历 | 34.9ms | 7.6ms |
| 每步GC次数 | 2.37 | 1.37 |
| 开图后首次设r83相机（建矩形内块） | 91.5s | 27.7s |

改后压力场景与编辑（final-jumps-r0，同§2序列加§3编辑）全部通过，峰值与MAIN相同（39657张/216995 entry/65536槽；单根162268 entry），撤销/重做三处一致。耗时：首轮西南19.5s（MAIN 57.6s）、整批淘汰13.6s（37.5s）、末轮西南重建61.5s（156.5s）、南缘补齐7.6s（16.8s）、每次落点1.7–2.3s（3.7–4.6s）、撤销/重做1.3–2.7s（2.4–7.0s）。

两次moves每步的并集调用次数不同（MAIN每步49.0次计数、22.4次字节遍历；改后39.4、17.6），原因未查；上表同时给出每次调用耗时。两次都没有逐渐变慢（R87未解决第5条仍未复现）。

## 5. 测试

新增`internal/war3/cliff/state_union_r87c_test.go` `TestR87cMemoryUnionMatchesMapWalk`：以原两个map的遍历为对照，覆盖根内经两条路径共享的票据、跨票据同一分配身份、exclude、无票据State、重复State、nil与超32768张票据；6组输入逐字节相同，少付一字节拒绝。

运行（只跑新增与直接受影响者，未跑全包、未跑race），全部通过：
- cliff：`TestR87cMemoryUnionMatchesMapWalk`、`TestR87bMemoryUnionBeyond32768Receipts`、`TestR6CliffHeightCOWFailureAndCheckpoint`、`TestR87ScheduleIdleMatchesMaintenance`、`TestR11RampTopologyDependenciesSurfaceAndCOW`、`TestR21NativePathingPhysicalPassPolicyAndBuildOrder`。
- app：`TestR87ControllerIdleMaintenanceIsNoop`、`TestR11ControllerRampScheduleOwnerInputAndScopeQueue`、`TestR21ControllerPathingMaintenanceAndWarmTail`。
- editdoc：`TestR11TerrainScheduleColdScopeOrderAndPNStages`（held根量测与报价一致）。
- `go build ./internal/... ./cmd/...`。

## 6. 实图方法

驱动复用`tmp/r87-idle/idle.py`的启动与HTTP客户端（tmp未入库）；编辑命令形状取自R86驱动（brush.begin/stamp/end、undo、redo）。每步记出帧耗时、Order/Tick/驻留/待办、LastError与native.log维护失败数。EXE内加临时探针（验证后已删，不在改动中）：记每次并集的票据数、entry数、终槽数、计数与字节遍历耗时、GC，以及未付freeze缓存Max与默认授信拒绝的调用栈。MAIN与改后用同一组钩子位置。

## 7. 未解决

1. 调色板换代/特殊目录换代路径上的未付封存（§3）在全图构造后的根上未测。
2. 两次moves每步并集调用次数不同的原因未查。
3. 荒芜地表的高度作者门拒绝raise（§3），属其它能力缺口。
4. 实图EXE是`go build`开发构建并含临时探针，不含build.ps1资源；版本文件未改，仍报0.17.52。
