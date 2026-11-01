# R87：暂停静置的空维护与"崖坡cost：加法溢出"

2026-11-01。分支codex/r87-idle-maintenance，基于c3c999a。计划与实现同一检查点保存；实际阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 1. 现象

0.17.51打开DotA（`E:\temp\TerrainCopy\testmaps\DotA open全英雄未加密开源v2.6.3311.w3x`）、暂停静置约62分钟后，日志出现`地形维护失败：崖坡cost：加法溢出`（r83会话s0 04:32:54；s1第二次打开 04:28:52）。此后renderBlocked，/v1/state的LastError含"画面恢复未完成"，相机请求不再出帧，重开地图恢复。两次失败前分别已有约505、489笔"点=0"空维护。暂停中Order每tick推进（0.17.51验收"未验证边界"：5s内24→37）并触发FX重发布。

## 2. 根因

每笔空维护累加的是调度根tick（与Order同步+1）。溢出的不是某个累计cost，而是票据去重表满时的哨兵值。

1. owner每个HostActive tick都经`freezeOwnerTerrainSchedule`投递维护机会。worker`runTerrainSchedule`无条件进`PlanMaintenance`；维护Plan固定`NativeMaintenance=true`，`terrainNeedsRender`恒真。所以没有作者变化、没有待办时，每tick仍有一笔：预扣、Order+1、`prepareSchedule`里`root.tick++`并重写矩形内LastUse、发delta、apply里`maintainEffects`按新TerrainOrder重发布FX、打印"局部编辑已接纳…点=0"。
2. tick无界增长。越过200后，200帧内没用过的块（从未进矩形的块LastUse=0）都满足原生淘汰条件`uint32(tick-LastUse)>200`，每笔维护逐一对它们调`destroy`。`destroy`不论块是否构造过都先调`checkPeak`；`checkPeak`重冻当前根票据，并用`memoryUnionEntries`（`state.go:819`，固定32768槽线性探测表）遍历当前根、阶段根与前驱的票据并集。DotA构造后约2.7万张票据（表82–84%满），每次遍历都重，每笔空维护约千次。离线DotA探针：tick>200后单笔空维护17–30s、约470次GC。产品日志：#1–#201每笔约0.5s，此后20–40s与2–4s分段，失败前每笔30–45s。
3. 并集超过32768张时表满：`memoryUnionEntries`返回哨兵，`memoryUnionWorkspace`返回MaxUint64，`checkPeak`里`checkedAdd(memoryUnionWorkspace(...), (pages*8+8)*16*64)`（`schedule.go:842`）报`崖坡cost：加法溢出`。PlanMaintenance路径上只有这一处`checkedAdd`以未包装原文到达日志（build错误带"维护拓扑阶段"，终态带"维护终态"）。错误经`scheduleFailure`置renderBlocked，此后不再维护、相机不出帧。

未复现：离线探针并集峰值27414张，未越过32768；产品会话把票据推过上限的具体构造／淘汰历史未定。两会话失败的那一笔分别耗时121s、161s（此前每笔30–45s），与线性探测表接近满时探测链变长一致。修正后空闲不再进入这条路径，不依赖该历史。

## 3. 修正

1. `internal/war3/cliff/schedule_idle.go`新增`(*State).ScheduleIdle(camera, policy)`，逐项对应`prepareSchedule`分支，判定下一笔维护是否只剩tick/Order/LastUse记账。任一成立即非空闲：scope或bootstrap键与根不同；有待消费高度来源、visible≠required或上笔消费过tile查询；矩形内有未构造块；按矩形与视锥算出的驻留与Flags&1或CachePresent不符；矩形外块超200帧且仍构造（下一笔会销毁）；任一块有0x0008，或寻路开启时有0x0100；驻留块有0x80f7内的脏位，或CacheKey与现算不同。
2. `internal/app/terrain_schedule.go`：`runTerrainSchedule`在预扣前调`scheduleIdle`，空闲即返回：不预扣、不推进Order/Tick、不发delta，因而apply不跑、FX不重发布、不打日志。渲染器在每个宿主帧自行出帧（`CaptureSceneFrame`不等维护事件）。首可用Open/恢复在绑定首维护目标前照常维护：同相机同尺寸的同Doc恢复得到与现根相同的scope，若当作空闲，`armBootstrapGoal`永远等不到维护事件。读当前根失败时交原路径重读并报告。
3. `internal/war3/cliff/schedule.go`的`destroy`：未构造且无cache的块直接返回，不为不分配、不写目录的空销毁调`checkPeak`。原生淘汰扫描保留，其代价只随实际销毁/构造计。R86的schedule-freeze报价（:842附近）与各常量未动。

## 4. V3政策

原生每帧推进tick，块离开矩形200帧后销毁。V3只在真实维护（相机变化、作者编辑、待办）时推进tick：静置不计帧，离开视野的块在空闲期间保持构造，直到此后再有约200笔真实维护。越过阈值的那一笔仍按原生销毁，`ScheduleIdle`不会吞掉它（测试覆盖LastUse+200/+201）。静置期间占用不增加，这些块在静置前已构造并已计费。

## 5. 测试

新增：
- `internal/war3/cliff/schedule_idle_r87_test.go` `TestR87ScheduleIdleMatchesMaintenance`（33点64块）：冷根非空闲；全域首维护后判空闲，同相机真实维护零动作，scope/派生/驻留/待办/块目录（除LastUse）不变；相机离开非空闲，退cache后再判空闲；LastUse+200仍空闲、+201非空闲，该笔销毁全部64块后回到空闲；驻留块置material位非空闲。
- `internal/app/terrain_schedule_idle_r87_test.go` `TestR87ControllerIdleMaintenanceIsNoop`（真实17点fixture，worker入口）：收敛后连续5000次同相机机会无delta，Doc（含TerrainOrder）、queuedOrder、预扣与尾都不变，无renderBlocked/LastError；换相机恰一笔维护、Order+1，再5000次空闲；作者高度编辑后的后继维护Order=作者Order+1，再5000次空闲；首可用恢复未绑定目标时仍维护，绑定后空闲。

调整（同相机clean维护现在不再发起）：
- `TestR11ControllerRampScheduleOwnerInputAndScopeQueue/真逻辑冷%d点及连续clean维护`：每步换相机版本，原逐步Order/Tick/LastUse/零Build/R不累计断言不变。
- 同测试`已开始维护的预算拒绝有明确阶段`：fixture已按相机1维护，改用相机2。

运行（只跑新增与直接受影响者，未跑全包、未跑race），全部通过：
- cliff：`TestR87ScheduleIdleMatchesMaintenance`、`TestR11RampTopologyDependenciesSurfaceAndCOW`（含200/201淘汰）、`TestR21NativePathingPhysicalPassPolicyAndBuildOrder`（含resident 8000销毁重建）。
- app：`TestR87ControllerIdleMaintenanceIsNoop`、`TestR11ControllerRampScheduleOwnerInputAndScopeQueue`、`TestR21ControllerPathingMaintenanceAndWarmTail`。
- `go build ./internal/... ./cmd/...`。

## 6. 实图前后（DotA，暂停，同一驱动同一相机）

驱动`tmp/r87-idle/idle.py`（由`tmp/r86-accept/accept.py`裁剪，tmp未入库）：启动→Open→设r83会话相机（eye[-6800,-6850,1500]、target[-6800,-6350,1024]、FOV 50°，resident16/pending64）→暂停→每10–15s读/v1/state的Document.TerrainOrder、TerrainScope、LastError并数native.log→截图→移相机等新帧→可选连续小步移相机。产物在`bin/0.17.52/verification/r87-idle-maintenance/<run>/`（summary.json与png）。修正后用该目录下`go build`的开发EXE；修正前用已封0.17.51 EXE。

| 项 | 0.17.51（before-0.17.51-cam） | 修正后（after-r3-cam） |
|---|---|---|
| 静置时长 | 240s | 300s |
| TerrainOrder增量 | +213：tick200前约1.34/s，之后约0.26/s（每笔约3.8s） | 0 |
| 空维护日志 | +213条 | 0 |
| 维护失败 | 0（未到62分钟） | 0 |
| 静置期间新帧（token） | +522 | +1047 |
| 移相机到新帧 | 5.8s，Order+2 | 1.52s，Order+1 |
| 移相机后Order | 30s内+8（仍每tick维护） | 60s内0 |

连续小步移相机（每步一笔真实维护）：
- 0.17.51在tick>200后3步：平均8.51s、最大9.88s出新帧。
- 修正后230步（tick 5→235，after-r4-moves）：tick≤201的197步平均1.23s、最大2.08s；越过200的33步平均1.51s、最大2.92s；结束后30s Order不变。
- 默认相机（after-r2，resident0）：静置300s Order 0、新帧+963；移相机0.44s出新帧、Order+1。

## 7. 未解决

1. 票据去重表固定32768槽，DotA构造后约2.7万张已近上限。在已大量构造的图上大幅跳转相机做真实构造时，并集仍可能越限并报同一错误。该表与schedule-freeze报价属R86预算范围，本轮未改。
2. 产品会话越过32768的具体历史未复现（见§2）。
3. 实图只静置5分钟，未跑满1小时；静置期间Order零增长，按机制不再进入失败路径。
4. "FX不重发布"由"无delta即不跑apply/maintainEffects"推得，未单独计FX发布次数。
5. 连续230次移相机，出帧耗时由前10次平均1.06s升到末10次1.53s，tick200前已出现，原因未查。
6. 开发EXE用`go build`直接构建，不含build.ps1资源；版本文件未改，仍报0.17.52。
