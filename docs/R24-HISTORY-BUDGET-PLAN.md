# R24 全作者历史存储预算计划与实现边界

本阶段按根冻结25件白名单完成计划与实现，检查点46a06e35f833a69042fd09fd98c016de9ff1bedf；最新有限已验为[0.17.4／R24](ACCEPTANCE-0.17.4.md)。根限定parser／类型通过，CPU按11＋3＋1逐主重置归并15主63子、首次race15主63子／3包通过；真实HTTP完整四阶段289×7B及四完成新帧通过，Save0／PNG0／冷重开0、唯一实例严格Stop。本次修复／验收另成第二检查点，不冒完整1:1或物理内存峰值。

核心接口以 [A 最终件](../tmp/r24-history-budget-a-r1/interface.json)为准；B 成本和异步边界以 [B 最终件](../tmp/r24-history-budget-b-r1/findings.json)为准。来源路径及size/mtime见[冻结合同](../tmp/r24-history-budget-plan-c-r1/contract.json)。R24 完全不含 Composite，也不以用户已交 560480 报告为前置。

## 修复口径

修复前 D 漏普通 history 各切片正文及 history backing 目录；C 实例没有另一永久 H 或 64MiB quota reserve，B/CP/tail 不替代清尾后的历史。h.cost/historyUsed 是独立逻辑 quota，不能再叠作 storage。redo 已 clear 后截 len，不称指针泄漏修复。

`H_stored=cap(history)目录+全部可Undo/Redo条目的真实unique backing+unique special树`；`H_active=stroke self+已持map模型高水位+特殊缓冲+CliffPrefix`；`H_managed=H_stored+H_active+未兑换End租约`；`D=D_nonHistory+H_managed`。替换原 special/stroke 子项。TransferLease 是 Managed 分项，不再相加。只按实际对象／有类型 backing 区间及 owner 转移去重，同内容不同分配分别计。所有乘加、目录、遍历工作区、Ordinal/K+1 checked；求成本不得先配未持信用的 inventory。此为受管逻辑 CPU 上界，不冒 Go heap、GC 或 driver 物理峰值。

保原 quota／HistoryBytes 语义、Apply 与 Special 原不同准入、空历史 predicate、取消可 Undo、Water 三段、TerrainRoots16、外层 tail4 和原保证域。计量覆盖所有当前作者，legacy／!RampReady 不升级为完整 512MiB 保证。

## A 唯一接口、守卫与 End

新 `internal/editdoc/history_budget.go` 提供：

```go
type HistoryBudgetSnapshot struct {
    DocID string
    Revision, HistoryEpoch uint64
    Costs TerrainBudgetCosts
    HistoryManagedBytes, HistoryTransferLeaseBytes uint64
}
func (d *Document) ReadHistoryBudgetSnapshot(docID string) (HistoryBudgetSnapshot, error)
type HistoryBudgetPolicy func(HistoryBudgetQuote) error
func (d *Document) BindHistoryBudgetPolicy(docID string, revision uint64, workspaceCeilingBytes uint64, policy HistoryBudgetPolicy) error
```

快照一次 Doc RLock 读实际当前值，无 State 前读、第二 getter 或 heap inventory；Costs 保现四个 uint64。全新 Doc 无条件冷绑定，原 RampReady 完整保证域 K=512MiB，legacy 计量域 K=MaxUint64-1；不按剩余额改变 K。快照错误为 ErrClosed／错 Doc ErrRevisionConflict／非法或溢出 ErrHistoryBudget；正常生命周期和全 guard 保证 finally 可读真实值。

Quote 为纯值，精确字段：DocID/CommandID/StrokeID string；BaseRevision/Revision/Sequence、BeforeHistoryEpoch/AfterHistoryEpoch uint64；HistoryBudgetMutation（Begin/Apply/Stamp/End/Undo/Redo/Special）；HistoryBudgetPhase（Growth/Final）；Ordinal/WorkspaceCeilingBytes；Before/After TerrainBudgetCosts；HBefore/HPeakAbsolute/HAfter；EndLeaseBefore/EndLeaseAfter；HasTerrainPlan；PlanRetainedBytes/PlanExportBytes。没有 Doc/View/getter、可写数组、资源指针或客户端信用。

所有 actual 增长及唯一 Final 都在 persistent 作者/history/stroke/Sequence/RNG/memo 安装前。Growth 只在绝对 H_peak 增至少 1 byte 时回调，Ordinal 正且严格增；checked K 次 Growth 加唯一 Final，K+1/计数均防溢出。fresh 成功含合法 noop/Begin/End/空 Undo，epoch 初值 1、checked 推进一次；成功 actual 快照逐项等 Final 的 After/HAfter/EndLeaseAfter/AfterHistoryEpoch。失败候选私有丢弃；若确有真实留 cap，锁内 checked 更新 actual cache/epoch，finally 不拿预测值冒 actual。

各作者入口保持原 memo 优先：先走原 beginFingerprint 的 memo/CAS 裁决，`err!=nil||replayed` 返回之后才启动新 arena/hook。C baseline 绑定实际 snapshot，不能因为旧请求 CAS 不等当前 revision 提前拒绝合法 memo。fresh Quote 再核 BaseRevision 同实际 snapshot 且同原请求 CAS；合法 Replayed 路径零 callback／零 Final／零 epoch 增长／零新 H 信用。fresh noop 仍有一次 Final。

每 Stamp 发布前预留 End 的 maps、目标 points/native slices、排序和新旧 history 目录共存峰值，`endHistoryCredit` 已含 D。End 分配 T 时把未花 lease T 兑换成真实 transfer loan，不双收；特殊树只转 owner。Final 前保旧 stroke、作者、历史、随机、Sequence、锚点和 memo；成功才封 entry、释放 maps/lease。A 在政策前重封 Plan.BudgetAfter.DocumentOwnedBytes 中真实 H_after，保既有 nonHistory 变化，不能只修 getter。无 Plan DOO、End 也走同一 hook；Native/Surface/Blight、Plan.R/E 与 Doc 外工作不入 H。

## C 唯一 owner 窗口

新增 `internal/app/history_budget.go` 承载私有 scope、有限 vector、policy、owner 请求和 FrameSource adapter。controller/recovery 只接线；不改 nativehost、playback、ProcessRuntime 或 B Go。

真实增长窗口固定为 `Controller.Tick` 的完整 820–906（所有 Process 调用、Apply/Open、prepareModelFrame），以及 adapter 转发的完整 `Renderer.CaptureSceneFrame`。安装处以 adapter 替代直接 `host.SetSceneFrameSource(r)`；adapter 嵌入原 Renderer，保持其余接口转发及原 packet Completion/Lease 身份。只包 Tick 或 nativehost 的 frame 闭包均不足。

同 c.mu 保护 `ownerBusy/ownerEpoch`、一个 pending history preparation request、一个 H preparation/scope lease、quoteValid/quoteEpoch 和唤醒通道。窗口开始前仅短锁宣告，退出对所有早退均 defer 清理。H lease 活动时，Tick/Capture 在 owner 端、进入 ProcessRuntime/GPU/renderer 之前，释放 c.mu 后 ctx-aware 等待该 lease finally；正常恢复后执行真实 Tick/Capture，绝不返回空 packet 形成空白或假 present。取消只走原关闭／错误通道，不制造新帧身份。

报价仅按需：worker 在任何 `runtime.run` 和 Doc 写锁之前登记当前 attempt 的准备请求并在锁外等待。owner 在 Tick 全部 Process 调用已返回或 Capture 已完成的安全出口，只有 pending H 请求才取一次真实 QuoteTerrainRecovery，校真实 renderer/Doc/generation/Q 后同锁发布报价并把 owner 窗口原子转交 H lease。若 ownerEpoch 未变且仍有最近真 quote，可以原子复用该上界；每个 attempt 最多一次新报价，不每 Tick/Capture 无条件遍历。worker 不调用非线程安全 B getter。

B 已证 CompleteSceneFrame 与 modelPageLease.Release 只退 terrainOwned 相关引用／busy 状态，不扩地形/FX正文；H lease 内沿最近 owner 真 quote 的保守上界有效，不提前 free 原 flight 或其它 Peak。截图 pixels 仍归原 capture 域，不进 H，不泛称所有异步 CPU 内存只减。

无 FIFO 互等：worker 等 owner 时没有 Process 票、Doc 锁或 c.mu；owner 只能在 Tick 的所有 Process 调用已返回后交 H lease。H 活动时 owner 在创建下一 Process 票之前等待，不持 c.mu/GPU 锁；worker 可完成 Doc、快照和 finally 并唤醒 owner。原 Process FIFO 本身不覆盖 Capture，不能冒此窗口。

原合格域应用该全实例窗口。无 Renderer 的真实 CPU 基底其 B owner 为零，可在 c.mu 内直接准备，不造产品测试钩子。legacy／!RampReady 仍安装同 policy 和实际快照，仅 checked H 计量，不要求不存在的完整 B terrain quote，不执行新的 512MiB 门。

## 有限纯值依赖 vector

准备 lease 到手后，Doc 锁外读取唯一 actual snapshot，在 c.mu 中按现 full-instance helper 建基线，再冻结以下固定有界值；callback 不调用该 helper 或任何 getter：

1. 当前私有 binding/token、Doc 指针身份值、generation/scene/mirrorRevision、accepted/queued order、closed/loading；固定 job/order、CommandID/CAS、stroke/sequence/mutation、attempt、snapshot revision/HistoryEpoch。
2. renderReserved；terrainBudget 的 documentOwned、documentNative/catalog 身份、baseRoot/cpRoot 身份、cpRetained、完整 owner 纯值 quote、clockOwned/clockFixed、rootOwned/rootUpper/rootCache 全值。initialCatalog 在同 binding 内不可变，换 binding 必失效。
3. work[8] 每槽身份及全部成本相关 bytes、roots[2]、retired[4]、committed/nextRoot/nextOwner、checkpoint/cpRoot/cpRetained/holders；tail[4] 的 delta/Plan/binding 身份、order/generation 和七数组 cap。
4. Prepared resident 的实际输入：GroundBytes、Scene.Terrain.Points、Terrain.GroundIDs、GroundTiles、Objects、Terrain.Points、TerrainMaterials.GroundIDs 的 cap，Placements len，SurfaceIndexBytes，以及 Points/GroundBytes 的真实 alias；当前 prepared/catalog/root 身份。
5. jobs≤128 的 ID/order/generation、Delta 身份及七数组 cap；所有真实不可变 root/Plan/catalog 的对象身份绑定其已算成本，不按相似 key 减账。

vector/单 scope 使用固定容量存储，按 unsafe.Sizeof 一次计入 C resident，排 H。超固定域 typed 拒绝，不在 callback 配 map/slice。新 H credit 独立于 work[8]，不在 vector 的非 H 输入内；自己的 Growth 不自失效。callback 成功 TryLock 后只比较上述当前标量／身份／cap 与基线，有任何非 H 依赖变化就 precommit Busy 全 abort 重备；不需要在 deltas.go 增另一全局 epoch 或 bank。

## H admission、finally 与有限重试

Doc 锁内 callback 只能 c.mu.TryLock；失败为 ErrHistoryAdmissionBusy。成功仍无 Doc getter、旧 acquire、全实例遍历、I/O、GPU 或其它阻塞，只验 scope/vector/Quote 和纯值 checked 求和后更新 H credit，立即解锁。

基线 D 已含 H_before，专用信用仅 `max(acceptedHPeakAbsoluteHighWater-H_before,0)`，只加新差额。合格域以基线全实例加该专用 H 差额核原帽；H 不含 R/E/Native/B/C，不叠同 lease。legacy 仅 checked 计量。Final precommit 唯一，发布后不再可能 Busy。

Final 另以纯值 checked 拆 `N_before=Before.DocumentOwnedBytes-HBefore`、`N_after=After.DocumentOwnedBytes-HAfter`，对现有 D_nonHistory 的正增长核完整候选 D 门：比较上界为 `I_base+H_credit+max(N_after-N_before,0)`。该额是现有 pointPages/palette/catalog 等 D 模型的候选见证，不增 DOO slot/free 堆账，不另注册成 H 信用。实际构造仍受原 A workspace/Plan guard 及本 job 尚持的 render 候选槽／Begin prefix 信用保障；原非 H 候选信用在 actual D finally 接棒前不退。其它 CP/B Peak 不可挪作本候选。没有原守卫／本 job 有效上界可证明覆盖的正增长必须在 commit 前 ErrHistoryBudget，不以最终 getter 增数放行。DOO-only/End 不因本轮新增其它 D 字段或获得新预算域。此为既有非 H 模型含排补清，不新建 bank，也不把 R/E/Native 二加进 H。

A 已按其已读源补清：局部 preflightDocWorkspace 为 MaxTraceBytes/4-batchRetained，原 MaxTraceBytes≤32MiB，故局部门≤8MiB；它不等于 C 独立32MiB命令信用，也不与后者再相加。pointPages/author/saved 的既有净规模沿原模型，palette/catalog 的后态由 sealTerrainBudget 精确替换并核总门，Prefix 沿既有显式信用到 H 接棒。新 H 不承担这些旧项。

每 attempt 无论成功、Busy、其它错误或调用前取消，都有 finally。Doc 已返回解锁、临时 history loan 已结束后，调用唯一 actual snapshot；随后同 c.mu 窗口只刷新 `terrainBudget.documentOwned` 和私有 H/lease/epoch 观测，原子撤／移交本 H credit，最后解除 H owner lease／唤醒。保 `.documentNative/.documentCatalog`、accepted roots、CP、其它 work/tail/render Peak，绝不绕旧 refresh 的 renderReserved gate 去全刷根。正常成功 finally 不再做预算／资格否决，不能 commit 后改报普通 failed；A checked cache/生命周期保证其真实读取与精确后态。

仅 ErrHistoryAdmissionBusy 可内部重试，从首次尝试起按时限重试到 historyAdmissionWait（5s，合入 admission-wait），超时返回原错误；必须实际 finally 成功后才 ctx-aware 1ms/4ms 退避。其它错误不重试，清理错误不得因 errors.Is 同时含 Busy 偷渡重试。ID/CAS/StrokeID/Sequence、job/order、原公共请求保持。原 render-writing 五类在整个 job 至多一份原槽，Begin/End 保持 0，retry 不重占。中间不 failed／author_committed／queue，成功只发布一次。耗尽/取消沿现 fail，保已发布 Stamp 和活动 stroke，不隐式 End/Cancel。

Begin 每 attempt 从原深克隆公共请求重备 CliffPrefix/Grant，失败私有指针清净后才退其独立 prefix 信用；成功先 H/D finally 接棒，再退其它临时信用。旧 End fail 仅改 Job/日志，不触 stroke，直接复用。memo 重放允许未见 quote/Final 的零 H 结算，不改变原 Doc memo/CAS 优先级。

## 精确写集和验证

首检查点冻结产品14件：A八核心、C行为三件为app/history_budget.go／controller.go／recovery.go，版本三件为app/types.go／build/windows/version.rc／scripts/build.ps1。三新测试文件是A两件及app/history_budget_test.go；七当前维护加本计划，共25件实现检查点。修复阶段只在原白名单内修改两测试及同一build脚本的GoWork目录处理，未改生产Go；真实门通过后根已补授正式验收报告，累计最多26路径。逐路径见[冻结合同](../tmp/r24-history-budget-plan-c-r1/contract.json)及[维护授权](../tmp/r24-history-budget-root/coordination-r0/maintenance-grant-r22.json)，白名单外仍须根另授。

全模块固定 10 旧+5新=15主／3包：editdoc 9、app 5、render 1；逐主及 regex 按[冻结合同](../tmp/r24-history-budget-plan-c-r1/contract.json)去重，不扩主。A 独立 inventory/cap/alias/overflow、所有现作者及 Growth/Final 拒绝；C 两新主以真实 Doc/worker、小逻辑 credit 阈值验证 TryLock、3次耗尽、取消、非 Busy 不重试、H/D 原子交接、无 Plan DOO、legacy、End 保态重试、合法旧 CAS memo；owner gate／lease／Process原语、报价按需及非H vector失效作为这两主子项；CPU renderer=nil，legacy DOO仅作者层，真实Tick／Capture接线属源码复核，HTTP只以已冻高度流程另证真实新帧。使用本包受信夹具/接口同步，不新增仅为测试的产品故障钩子，不真实分配 512MiB。B 旧 quote 主只证其 Peak/Retained/身份/先报价/overflow，不冒 H 数值 oracle。

实现完整后由根集中执行限定语法／类型／15主CPU与race及有限HTTP，结果见[正式报告](ACCEPTANCE-0.17.4.md)，未跑全量或新增GPU／shader／ABI矩阵。Go内部.test.exe／对象／语法工具EXE和正式build work均在全新bin验收槽；本次单脚本修复已核正式build的requested=actual GOTMPDIR，cache／日志／scratch仍tmp。后续Go／gofmt计数目录以TEST_TELEMETRY_DIR实际输入及off模式控制，不把只读go env同名变量当隔离证明，已核范围见[工具环境](../tmp/r24-history-budget-root/tool-environment-r0/ready.json)；不倒推更早CPU目录已证。

## 已冻 HTTP 投影

复用 root 冻结的 `bin/0.17.3/acceptance/r21-input-r0/fixture.json`（11520744B/ticks639286515773735912）、`r21-native-pathing-height.w3x`（134138B/ticks639286515772695243）、`expected-H0.json`（673637B/ticks639286515772794212）、`expected-H_AUTHOR.json`（673622B/ticks639286515772852248）；总 freeze 为 `tmp/r21-native-pathing-root/coordination-r0/input-freeze-r0.json`。

本 C 已解析真实 schema：fixture Schema=1、Actions.OpenProfileID=kkwe-water-limits-on；Actions.Height 为 Begin/Stamp/End 对象。Begin Tool=raise/Shape=circle/Size=5/StrokeID=r21-native-pathing-height，RulesID 解析真实 state.BrushRulesID；Stamp Sequence=1/Shift=false/World=[0,0]；End LastSequence=1/Cancelled=false。只替换本次真实 DocID/CAS/唯一 CommandID，原动作字段不重造。

两 gold 顶层为 Name/Points/Runtime/Touched/TerrainBase64/WPMBase64/WrittenMembers。Points 是完整 289 个 row-major [7]byte；TerrainBase64 解码为2072B W3E，不是裸points。流程为 Open/ScopeReady、原 Height Begin/Stamp/End、Undo、Redo，完整作者7B按 H0→H_AUTHOR→H0→H_AUTHOR 对比；每阶段等真实后继 M/Scope及强回执的新 token/sample，后继 WPM 不冒新的作者7B变化。Runtime 的 Cells/Selector3/Saved 等不套用为本轮历史数值金值。默认 Save0/PNG0/新PID0，内部 D/H 与锁由 CPU/race 证；不从 got 生成 gold。本次实际由根以保持的冻结输入运行一实例：PID205060／Scene1／LoadGeneration1，四阶段完整289×7B及强Receipt新sample85／178／247／309通过，Save0／PNG0／冷重开0；实际记录见[报告](ACCEPTANCE-0.17.4.md)，未从got生成gold。

## 维护与停止点

正式维护同步移除当前待办“等用户560480”旧表述：该契约已交，根已全文读 A 的 tmp/r23-native-refresh-a-r1；仅按已限事实记 marker 外扩重同步、0008 独立 tile-byte 消费者、NOTR descriptor 与 tile rawcode 分域、F0 正文无 file writer 证明。R24 不实现这些新增编辑功能，不撤销 R21 有限已验，也不恢复原软件/PE/IDA取证。

计划与完整实现已在46a06e3同一中文检查点保存；修复与限定验收随本轮九MD／两测试／一build脚本形成第二检查点，由根独占Git保存，不预填未来SHA、不push/tag/改历史。全部限定门及来源以[根验收门件](../tmp/r24-history-budget-root/coordination-r0/acceptance-gates-r21.json)与正式报告为准，失败原件保留；静态／源码不代运行实证。

## 本轮成功流与额外验证边界

A的全作者history容量／hook覆盖与C成功流范围分开：本轮legacy用例以renderer=nil／独立worker及明确无runtime的新Doc，仅验证作者层真实DOO无Plan提交／H／UndoRedo／memo；r24AwaitJob在author_committed即可返回，不代表渲染呈现／恢复全流，合格域用例仍绑定真实runtime并验证H在作者前拒绝。旧“qualified普通DOO必然nilPlan，因此尾／bridge／Apply／恢复必须另修”的前提由[根源码复核](../tmp/r24-history-budget-root/coordination-r0/doo-noplan-premise-review-r15.json)及[A审计](../tmp/r25-doo-qualified-a-r0/ready.json)撤回：RampReady包含TopologyReady，正式load先绑定runtime；真实DOO作者变化已有StampOnly，早期Growth无Plan不能推最终成功无Plan，合法memo重放及无运行态变化、无需NativeMaintenance的Noop不排渲染。本轮仅未额外验qualified DOO成功尾／呈现／恢复，不由源码审查冒成功验收，不列既定生产缺口／独立必修或用户欠证。原raw-height缺Plan强门不放宽。

空Begin／净零手势仍预留固定End事务小头lease，TransferLease可非零且已含Managed；没有真实entry时不造目标切片或history目录。End在该租约内兑换固定小头，可零Growth直接唯一Final；固定头与lease兑换路径的限定直接CPU／race已通过；不将该逻辑计量换算成物理heap或driver峰值。
