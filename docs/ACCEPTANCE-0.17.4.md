# 0.17.4：R24 全作者历史容量与宿主准入限定验收

2026-10-27。根已集中执行全部限定门，最新有限已验为 **0.17.4／R24**。完整范围见[R24计划](R24-HISTORY-BUDGET-PLAN.md)，最终事实以[根验收门件](../tmp/r24-history-budget-root/coordination-r0/acceptance-gates-r21.json)为准。本轮闭合全作者history存储／End租约／actual H与宿主owner窗口的限定合同；完整War3真实渲染1:1与KKWE真实编辑总目标仍active。

## 范围与含排

普通history与redo正文、cap(history)目录、unique有类型backing及special树、活动stroke高水位与未兑换End lease统一进入D；HistoryBytes仍是原64MiB逻辑quota，redo原已clear后截len，不将本修复称指针泄漏。TransferLease已含HistoryManagedBytes，不能再次加一份。相同内容的不同分配各计，真正共享按对象／有类型backing身份计，不按相似key减账。

Stamp在发布前保障End maps／目标slices／排序及新旧history目录共存峰值；End将lease兑换为真实转存，失败保活动stroke、已提交Stamp、随机／Sequence／memo。空Begin／净零仍保固定事务头lease，不造不存在的entry／目录。所有作者的新Growth与唯一Final均在persistent发布前；Doc解锁后以同锁actual snapshot归D/H并原子撤本H信用，保accepted根与CP／tail／其它B Peak的最后holder边界。

宿主保纯值policy、c.mu.TryLock和最多3总attempt；仅ErrHistoryAdmissionBusy在actual finally后作1ms／4ms ctx退避。同Job原render-writing动作至多一槽、Begin／End仍0，重试不重复排尾。原memo先于CAS优先级保持，合法旧CAS重放不再callback／Final／epoch／新H信用。全部新Doc冷绑定，512MiB完整保证仍只限原合格域，legacy仅checked计量。

这是一份受管逻辑CPU存储上界合同，不是Go heap、GC或driver物理峰值测量。R24不含Composite、普通NOTH／NOTR新编辑功能、新GPU／shader／ABI矩阵、公网H字段或GUI编辑施工，未提高TerrainRoots16／外层tail4等原帽。

## 语法、类型、CPU与race

固定集合为10直接旧＋5新＝15主／3包：editdoc9、app5、render1。没有跑整仓、R16大集合或普通FPS矩阵。

| 门 | 实际结果与原件 |
|---|---|
| 限定语法／类型 | [static-r0](../tmp/r24-history-budget-b-verify-r0/runs/r24-static-r0/summary.json)及[compile-r0](../tmp/r24-history-budget-b-verify-r0/runs/r24-compile-r0/summary.json)通过；维修后相应测试的parser／定向类型由维修流实际执行，最终三包race再次编译覆盖。 |
| 首轮CPU | [cpu-r0](../tmp/r24-history-budget-b-verify-r0/runs/r24-cpu-r0/summary.json)15主：11pass／4fail；子55pass／8fail，exit1、0skip，保失败原件。 |
| 四失败主复验 | [repair-r0](../tmp/r24-history-budget-b-repair-verify-r0/runs/r24-repair-r0/summary.json)4主：3pass／1fail；子43pass／1fail，exit1、0skip。 |
| 中间Ledger复验 | [repair-r1](../tmp/r24-history-budget-b-repair-verify-r1/runs/r24-repair-r1/summary.json)1主仍fail、子2pass／1fail；真实DOO已author_committed，但fixture仍绑runtime而产生Plan。 |
| 最后Ledger复验 | [repair-r2](../tmp/r24-history-budget-b2-repair-verify-r0/runs/r24-repair-r2/summary.json)1主／3子全pass，parser／app compile通过，exit0、0skip，source保持。 |
| 最新CPU并集 | [11＋3＋1归并](../tmp/r24-history-budget-root/coordination-r0/cpu-latest-union-r0.json)15主／63子最新全pass、0fail／0skip；每主新Run先重置该主旧子项，**不是一次新15主全跑**，也不直接相加各流子项。 |
| 首次race | [race-r0](../tmp/r24-history-budget-b-verify-r0/runs/r24-race-r0/summary.json)首次15主／63子／3包全pass，exit0、0skip、无DATA RACE，source保持。 |

直接合同覆盖所有当前作者的真实history hook、capacity／alias／overflow独立inventory、redo存储与quota分域、End预留／兑换、增长与Final原子拒绝、实际D/H接棒、TryLock／三attempt／取消、End原ID续做、合法旧CAS memo，以及非H vector失效和owner gate／lease／Process互等原语。宿主普通DOO用独立ABI库存196B核D增量；Undo／Redo不退D／H／quota，未真分配512MiB来制造阈值。

## 失败与最小维修

[A首次维修](../tmp/r24-history-budget-repair-a-r0/repair.md)只改本阶段 `internal/editdoc/history_budget_test.go`：四DOO子项缺完整寻路profile，均在目标断言前被原门正确拒绝。新冷Doc补真实Bounds／Ground与明确doodad／variation0／none规则，调用真实BindPathingRules；没有清私有pathing、写产品profile或改政策。

[C首次维修](../tmp/r24-history-budget-repair-c-r0/repair.md)只改本阶段 `internal/app/history_budget_test.go`：DOO补冷寻路规则；争用goroutine持c.mu后调用真正取得Doc读锁的ReadHistoryBudgetSnapshot，让真实TryLock abort，而非从无锁State误取读或人工造Busy；196B、D增量及Undo／Redo D恒定断言补完整。[后续资格维修](../tmp/r24-history-budget-repair-c-r1/repair.md)为新冷Doc安装冻结R240受限PlacementPolicy，逐present前后态核TypeID／Variation／Editable／Life及Ready／已知none资格，未用恒真政策。

最后[C2绑定域维修](../tmp/r24-history-budget-repair-c2-r0/repair.md)保无Plan断言，仅让legacy ordinary新Doc不绑定TerrainRuntime、仍做完整Pathing／Placement资格；full合格域继续真实绑定runtime。!RampReady不等于未绑定runtime，已绑定DOO真实作者变化会产生StampOnly。原196B、UndoRedo、memo、qualified作者前预算拒绝及锁争用断言均保，未新增测试主、产品故障钩子或产品行为维修。中间失败在196B／UndoRedo／memo之前已Fatal，不能把断言源码在场当该失败流已运行通过；这些由最终Ledger及race实际覆盖。

构建阶段另有[B单脚本维修](../tmp/r24-build-work-repair-b2-r0/repair.md)：原New-V3Context把GOTMPDIR放在tmp，现尾部可选GoWorkDirectory保历史六参／LibraryOnly，正式build新建bin验收go-work，核真实go env GOTMPDIR并记录requested／actual／matchesRequested。TMP／TEMP／cache／log仍tmp；原CLI／PE、主包／选源与CreateNew发布守卫保持。B只做AST／UTF-8静态，实际构建结果由根执行承证。

## owner窗口的证据层级

CPU宿主夹具的renderer=nil，实际运行的是gate／lease／handoff／Process原语，并未在那里调用真实Tick或Capture。legacy普通DOO以独立worker运行，r24AwaitJob在author_committed即可返回，只证真实作者层提交、H、Undo／Redo和memo，不证明legacy渲染呈现／恢复全流通过。正式Tick完整窗口、Capture adapter和按需owner quote接线由[实现与根源码复核](R24-HISTORY-BUDGET-PLAN.md)承证；adapter保原Completion／Lease，不拿空packet制造present。下节真实HTTP只执行已冻高度Begin／Stamp／End／Undo／Redo，另证新帧；不能把CPU primitive升级成真实GPU接线已运行，也不由源码审查推正常Close或完整恢复矩阵。

## 独立冻结输入与真实HTTP四新帧

本轮复用根既有[R21冻结](../tmp/r21-native-pathing-root/coordination-r0/input-freeze-r0.json)：fixture11520744B／ticks639286515773735912，原map134138B／ticks639286515772695243，H0金值673637B／ticks639286515772794212，H_AUTHOR金值673622B／ticks639286515772852248。实际输入保持；没有重造动作或从got生成gold。

[唯一主流程](../tmp/r24-history-budget-b-http-r0/runs/r24-main-r0/result.json)PID205060，Doc为 `c303136ce0a660961626e1eb3ae31365`，Scene1／LoadGeneration1。按原profile和Height Begin／Stamp／End，再Undo／Redo，完整289个row-major 7B点依次匹配H0→H_AUTHOR→H0→H_AUTHOR。根已逐阶段核实际projection／冻结gold及强Receipt；后继WPM维护不冒新的作者7B金值。

| 阶段 | 作者revision | sample／token | 接纳Scope Order | Receipt Order／RequiredAuthorOrder | submission |
|---|---:|---:|---:|---:|---:|
| Open／H0 | 1 | 85／82 | 55 | 56／0 | 82 |
| Height／H_AUTHOR | 2 | 178／174 | 114 | 116／82 | 174 |
| Undo／H0 | 3 | 247／242 | 158 | 160／136 | 242 |
| Redo／H_AUTHOR | 4 | 309／303 | 195 | 197／181 | 303 |

四阶段均等真实后继M／Scope与新的token／sample，并核同Doc／scene／view、作者／palette／universe／调度聚合根、required／visible及实际submission／device／flight／完成／Present。Scope与Receipt Order各记录其真实边界，不强迫和前一次非原子GET的瞬时维护Order相等。

实际 **Save0／PNG0／新PID冷重开0**，主实例恰1。没有拍新PNG或做0.17.4图像查看，最近实际查看图像仍属[0.17.3报告](ACCEPTANCE-0.17.3.md)。本轮不新增保存writer、SaveAs／冷开矩阵，也不以真实帧回执代独立像素或原机配对1:1。

唯一实例已[严格受控Stop](../tmp/r24-history-budget-b-process-r0/stop/r24-main-stop-r0/summary.json)：真实PID／创建FILETIME／image／系统与服务session身份匹配，identityMatched／serviceSessionVerified／terminatedByThisTool为true。不是正常GUI Close、宿主完整析构或device-loss验收。

## 实际构建来源与工具目录

计划＋完整实现检查点为 `46a06e35f833a69042fd09fd98c016de9ff1bedf`。[实际build](../tmp/r24-history-budget-root/product-build-session-r0/build-result.json)来自该提交加构建时恰三项dirty：`internal/app/history_budget_test.go`、`internal/editdoc/history_budget_test.go`、`scripts/build.ps1`。已测EXE为 **20583424B／mtime UTC ticks639286736684159850**，CLI／PE／RC／应用0.17.4，AMD64；[实际产物](../bin/0.17.4/46a06e35f833a69042fd09fd98c016de9ff1bedf/r24-product-build-r0/terrain-studio-kaiju-v3-0.17.4.exe)与发布副本逐字节核对，2105项实际选源前后保持。未来修复验收提交不能替换该构建来源，不计算文件hash。

正式build所请与实际GOTMPDIR相同，均在全新bin验收go-work；Go内部.test.exe／对象等也属bin，cache／log／手工scratch仍tmp。[根工具环境](../tmp/r24-history-budget-root/tool-environment-r0/ready.json)确认实际计数目录输入为TEST_TELEMETRY_DIR，GOTELEMETRYDIR／GOTELEMETRY是只读go env输出；不能以设置同名变量证明隔离。race／build父级显式继承本项目tmp目录及off模式，未记录的更早CPU实际计数目录不倒推已证。本次九MD收口只做静态，不重新运行Go或功能。

## 源码前提纠正与剩余边界

[根r15源码复核](../tmp/r24-history-budget-root/coordination-r0/doo-noplan-premise-review-r15.json)及[A限定审计](../tmp/r25-doo-qualified-a-r0/ready.json)撤回“qualified普通DOO必然nilPlan，bridge／tail／Apply／恢复必须另修”的旧前提。RampReady包含TopologyReady，正式load先绑定runtime再安装H，已绑定DOO真作者变化有StampOnly；早期Growth尚无Plan不能推出最终成功无Plan，合法memo重放及无运行态变化、无需NativeMaintenance的Noop不排渲染。本次没有据此确认新的产品修复写集或独立必修；只保qualified DOO成功尾／呈现／恢复本轮未额外验的范围，不由源码review冒成功验收。

560480用户报告已交且根已消费，marker外扩重同步、独立0008 tile-byte消费者、NOTR descriptor／实际tile rawcode及F0内存状态与file writer的分域见[既有源审](../tmp/r23-native-refresh-a-r1/audit.md)。本轮不实施这些新编辑功能，不重新索取该报告，也不把缺少对应V3实现写成用户欠证。

R21已验保持，旧报告／失败封件／冻结输入不追改。PREM／CT523、未覆盖场景／factory与lit FX最终灯域、普通B桥top、special全表偏移完整父流程、完整环境／零售逐帧1:1、物理heap／driver峰值和正常Close等真实未闭边界仍保；已交KKWE样本不再笼统列缺证。地形作者及验收继续HTTP／MCP，不恢复原软件／PE／IDA一手取证或已取消的新GUI编辑。

本轮修复＋限定验收随九MD、两测试和一build脚本由根串行保存第二检查点；首实现检查点单独保留，具体提交见Git记录，不预填未来SHA，不push／tag／改写历史。
