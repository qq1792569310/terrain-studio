# R87b：票据并集去重表按实际票据数增长

2026-11-01。分支codex/r87b-union-table，基于cef466a。未提交，待根审源。

## 1. 问题

`internal/war3/cliff/state.go`的`memoryUnionEntries`用固定32768槽线性探测表给多根票据去重。表满时返回`^uint64(0)/64`，`memoryUnionWorkspace`转成MaxUint64，`checkPeak`里`checkedAdd(memoryUnionWorkspace(...), ...)`（`schedule.go:842`）报`崖坡cost：加法溢出`，经`scheduleFailure`置renderBlocked。R87修掉了静置空维护这条触发路径，表容量上限仍在（R87计划§7第1条）。

实图复现（§5）：DotA全图构造约2.6万张票据。相机在北缘停留越过200笔维护，其余块整批淘汰；再跳回西南整批重建约830块时，前驱、当前根与阶段根的票据并集越过32768。原代码在这一笔报`崖坡cost：加法溢出；画面恢复未完成`，与用户所见相同。重建会重写所触各点的依赖列表（`updateChunks`），旧根和新根各持一份，并集因此大于单根。

## 2. 修正（只改state.go）

1. 去重表改为`receiptSet`：线性探测，插入后装载超过7/8即翻倍并重排，容量只由实际不同票据数决定，没有表满出口。初始32768槽与原表同大。槽号取`地址×11400714819323198485`的高位（原式取低15位，只由地址第4–18位决定）。去重语义不变：每张不同票据计`len(allocations)+1`，每个非空State计1。
2. `memoryUnionCount`返回entry数与终槽数；`memoryUnionEntries`保留为取entry数的包装（schedule.go诊断仍调用）。
3. 报价`memoryUnionQuote(entries, slots) = 1<<19 + 16×(slots−32768) + 64×entries`。1<<19原已含32768槽表；翻倍后各代旧表成为垃圾但未必已回收，与终表按同时持有计，超出初始的部分每槽合计16B。终槽32768时与原式逐字节相同。
4. `memoryUnionWithWorkspace`的授信比较改为`quote(entries, slots) > grant`；终槽32768时与原`entries > (grant−1<<19)/64`等价。默认8MiB授信数值不变，表变大后同一授信可容entry数随之减少，不另设上限。
5. 删去只为表满哨兵存在的两处分支：`freezeMemoryWithWorkspace`的"单根票据目录溢出或表满"、`OwnedUnionWorkspace`的"并集有限目录工作区溢出或表满"。授信不足的Max返回与其报错保留。
6. schedule.go、types.go未动。schedule.go里"表满或信用不足"等文本现在只剩信用一义，留给R86。

装载阈值的选择：先用1/2实跑，§5的重建一笔停在R86的`schedule-freeze`信用检查（终槽65536即+512KiB报价，越32768后需131072槽）。改7/8后，不超过28672张票据的并集与原式同槽同报价（DotA跳转阶段峰值26450张仍为32768槽），只在原表已近满时才翻倍。各次实跑中计数遍历只占并集总耗时6–8%（§5、§6探针），较高装载的探测代价可忽略。

## 3. 同类哨兵扫查（cliff包）

- `memoryUnionEntries`固定32768槽：本轮已改。
- `ownedUnionInputs`超32根拒绝：按held根数，与图规模无关，现测试钉住32根边界，不改。
- `memoryUnion`/`OwnedUnionBytes`/`NewOwnedBytes`的默认8MiB授信：未付路径的预算门，不是表，不改。DotA实测单根峰值26069张/150258 entry，超过默认8MiB可容的122880 entry；按代码推得：未付`seal()`（如`heightUpdateNative`的`next.seal()`）在全图构造后的根上会把Owned缓存为MaxUint64（本轮未实测该路径）。这与R76计划§6记录的"单根freeze默认8MiB仍将Max缓存给Cost"同一机制，属R76审定设计；作者编辑是否因此失败本轮未验证。
- `scheduleNativeScratchBytes`的尺寸溢出、`appendRuntime`的uint32计数、作者版本溢出：按需计算或计数上限，真实图到不了，不改。
- blight的`ownershipWorkspace`有64根表：每State至多2根，入口限16个State，到不了，不改。

## 4. 测试

新增`internal/war3/cliff/state_union_r87b_test.go` `TestR87bMemoryUnionBeyond32768Receipts`：40000张叶票据分给两根（各30000、共享20000），并集40002张。验证states与exclude间、重复State的计数；报价按终槽65536计入；足付量测得真实不同分配字节，少付一字节拒绝；100张的小并集报价等于原式。

调整`internal/war3/cliff/state_test.go`：删去"32768子票据必表满报错"三条断言（该路径已不存在），超容计数由上项覆盖。

运行（只跑新增与直接受影响者，未跑全包、未跑race），全部通过：
- cliff：`TestR87bMemoryUnionBeyond32768Receipts`、`TestR6CliffHeightCOWFailureAndCheckpoint`、`TestR87ScheduleIdleMatchesMaintenance`、`TestR11RampTopologyDependenciesSurfaceAndCOW`、`TestR21NativePathingPhysicalPassPolicyAndBuildOrder`。
- app：`TestR87ControllerIdleMaintenanceIsNoop`、`TestR11ControllerRampScheduleOwnerInputAndScopeQueue`、`TestR21ControllerPathingMaintenanceAndWarmTail`。
- `go build ./internal/... ./cmd/...`。

## 5. 实图（DotA，暂停）

驱动`tmp/r87b-union/jumps.py`（复用`tmp/r87-idle/idle.py`的启动与HTTP客户端，tmp未入库）。相机沿用r83会话的眼-目标偏移（FOV 50°，Far 20000），只平移目标。每步记出帧耗时、Tick、驻留/待办、LastError、native.log维护失败数。EXE内加了临时探针（验证后已删，不在改动中）：记每次并集的不同票据数、entry数、终槽数与耗时。产物在`bin/0.17.52/verification/r87b-union-table/<run>/summary.json`。

序列：中心→西南→东南→西北→东北跳3轮（15跳）；停东北±64小步210步，第213步（tick217）其余约830块整批淘汰；再按西南→东南→西北→东北→中心跳2轮。

| 阶段 | 原代码 old-jumps-r0 | 1/2装载 jumps-r1 | 最终7/8 jumps-r2 |
|---|---|---|---|
| 3轮15跳 | 无错，峰值26450张/152592 entry | 无错，峰值同，65536槽 | 无错，峰值同，32768槽 |
| 首轮西南（建约416块） | 97.0s | 70.2s | 116.7s |
| 整批淘汰一笔 | 48.4s，无错 | 36.8s，无错 | 54.8s，无错 |
| 末轮西南整批重建 | 103.7s后`崖坡cost：加法溢出` | 93.5s后`schedule-freeze`信用不足 | 138.2s后`schedule-candidate`超预留 |
| 并集峰值 | 探针末次落盘32736张（表满即越32768） | 探针末次落盘32736张 | 33289张/180755 entry，65536槽 |

三次运行耗时差主要在未改动的map遍历上（同一笔首轮西南map时间77–132s），计数遍历同笔6.0–8.4s。属同机多次运行波动，不作快慢结论。

最终版本在重建一笔的并集越过原表容量，表不再报错，停在R86的`schedule-candidate`检查：cap=25165824，live=8876456、meta=14651776、extra=1645928，合计超8336B。meta中并集workspace=12600128，其中按新表大小计入的翻倍字节为524288；不计这部分该检查可过。按本轮要求表字节按新大小计入、不另设上限，R86的报价与常量未动，所以该场景仍报错，须由R86/根裁定预算。即使过了这一检查，同一笔后续是否撞其它信用检查未验证。

用户指定的"四角与中心若干轮"（前3轮15跳）在原代码与新代码下都不报错，峰值26450张，未到原表上限。越限只出现在上面的"停留淘汰后整批重建"。

## 6. R87未解决第5条（连续移相机出帧逐渐变慢）

同一moves序列（R87 after-r4-moves：r83相机→暂停→静置20s→一次+900/+600→230步±64），各带探针跑一次：

| | 新表（1/2装载）moves-r0 | 原表 old-moves-r0 | R87 after-r4-moves（无探针） |
|---|---|---|---|
| 前10步均值 | 1.336s | 1.730s | 1.06s |
| 末10步均值 | 1.175s | 1.439s | 1.53s |
| 23步分窗均值 | 1.15–1.27s | 1.29–1.78s，起伏非单调 | — |

两次都没复现单调变慢；新旧表下每步去重计数0.05–0.08s，不随步数增长，与这张表无关。每步耗时主要在`memoryUnionWithWorkspace`的两个Go map遍历（每步约22次、约15万entry，0.63–1.06s/步）。该常数开销与这张表同一路径但不是逐渐变慢的原因，本轮未改，可作后续优化项。变慢原因未定。

## 7. 未解决

1. §5重建场景超R86 `schedule-candidate`预留8336B，待R86/根裁定。
2. 全图构造根上未付`seal()`缓存Owned=MaxUint64（§3），作者编辑后的影响未验证。
3. R87第5条逐渐变慢未复现，原因未定。
4. 实图EXE是`go build`的开发构建并含临时探针，不含build.ps1资源；moves对比用的是1/2装载版本，最终7/8版本只跑了jumps-r2。版本文件未改。
