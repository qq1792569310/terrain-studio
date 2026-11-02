# R86ac：安装前停止旧图出包与统一加载代际门

2026-11-02。维护基线`613c9926abc4e8013293f386013ee4b0fcec3ff2`，继承产品`d5d6a647f2db565984be5a957d9358cd631a87ba`，原`?? nul`保留。根已审定本计划与合同、整批授权C的5产品／2测试完整实现，集中验收待做；阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)，goal保持active，其它覆盖／KKWE／worktree暂停。

## 已测依据

[R86ab](R86ab-REOPEN-CPU-PLAN.md)actualsource为fb620、产品仍d5，仅main-only overlay；安装前17.82秒窗口／41.61 CPU秒，old token＋1565，Step／pose各＋1。Host.Render15.56／Capture13.17／appendNative12.74／nativeExecutables7.52 CPU秒互相包含，不能相加或将13 CPU秒预报为13 wall秒；GPU时间未测。currentColdCounter只保次候选，纯ClassicDefinition缓存暂缓。

## 统一私有谓词与消费

playback.go只加锁内`loadingBeforeInstallLocked()`，返回`loading && (bootstrapJob=="" || jobs[bootstrapJob].generation!=generation)`，复用现job代字段；连续open保旧job／goal，本代已安装bootstrap放行，不加字段或借Recovery.previous。loading中的recover原本不能再Submit；同代正常recover仍在安装后沿原M继续。

advanceModels、prepareModelFrame、historyFrameSource出包、OwnerFramePending及RequestCapture五处同源；advance保`helper || (loading && !scopeReady)`，原scope等待／首次完整发布／错误门不删。安装前沿原installed重基wall，不推进Step／pose／sample，不补加载时长。帧源保begin／defer endHistoryOwnerWindow后返回nil包，OwnerFramePending用同谓词复用现16ms idle；Host.Render／完成轮询、UI消息与安装继续。

RequestCapture先保当前Doc／revision／相机／环境／模拟身份校验，再于安装前返回现editdoc.ErrBusy，不登记新pending；已有pending不主动清，沿原completion／Close。安装后及非loading保持原RequestCaptureAfter新采样下限；Busy是明确行为变化，按现观察层映射写入D02。

lifecycle两处完成／superseded、playback.failFrameGoals和terrain_schedule.scheduleFailure，仅在非空bootstrap所属job.generation等于当前generation时清全局bootstrap／loading；旧job／goal终态、lastError及原c.fail路径保持。scheduleFailure原bootstrap为空就不清loading，继续保持；不传新参数，不泛化丢弃旧worker错误。入口早退之外也保护旧attempt已开始、随后新open加代的真实失败尾。lifecycle原receipt→jobs块就近提取为私有锁内状态转换，tick保持原Status／LastPresented外层资格、唯一生产调用与原锁时序；原父以注明来源的冻结receipt／status走同一产品块，不添renderer mock或测试专用入口。

不调用SetSceneFrameSource(nil)／SetSuspended，不缓存packet或造新票据。现Win32无Drawings不主动清屏，未变窗口通常保最后呈现；不承诺遮挡／resize／交换链重建后旧画面保全。公开DTO／API／作者／Save／lease、FW／线程／GC／版本保持。

## 精确白名单

| owner | 产品 | 测试 |
|---|---|---|
| C | `internal/app/history_budget.go`、`internal/app/playback.go`、`internal/app/controller.go`、`internal/app/lifecycle.go`、`internal/app/terrain_schedule.go` | `internal/app/big_followup_r86i_test.go`、`internal/app/playback_test.go` |

合计5产品／2测试；配套仅本计划、施工表顶部、INTERFACES／D02对应R86n现段。产品及测试已整批授权，集中验收待做；不改D-01、AGENTS、旧报告或暂停worktree。

## 集中验证与观察

计划＋完整实现检查点后，根集中CPU120秒／race360秒，仅`TestR86nScopePendingDefersFrozenFrame`、`TestR3ControllerNoFrameAndFailedSampleRequestBoundedOwnerIdle`两个完整父及全部子项。

同父补连续open旧bootstrap、旧完成／superseded及预算／准备失败尾、旧M失败与bootstrap空／非空、当前代M放行、失败回旧Doc、截图身份优先／Busy、旧completion与idle同源；独立expected先定，不改旧job／goal终态。若现夹具不能真实到达新断言，先报根，不造大框架或新父。

production与同main-only reopen CPU各构建一次；改后仅一次沿R86ab入口先首开原图，再从reopen前采到新Doc安装，随后Ready不纳profile，记oldTokens／Step／pose和CPU包含，不预填收益。停诊断并精确清本轮base后，才正式cold／reopen／far三PNG与自然Windows；沿现HTTP另加一次invalid-path Open失败，核旧Doc新完成帧恢复且不补钟，Save0。

无额外GPUfixture／门／heap／全仓／FPS／HTTP编辑Save／KKWE；旧R86aa GPU、R86z堆及其它CPU保各自source。`tmp/r86ac-load-draw-idle-20261102/`上限128MiB，`bin/0.17.52/`新source槽；旧正式303512及诊断207884已停，复用原停止记录，不重停不存在PID。

当前文档owner不Go／gofmt／test／build／run／Git／清理／派生／config读写stat或文件hash。完整授权后C只按根许可一次full-off gofmt七个Go文件，工具／完整off环境沿既有来源，根集中其它工具与Git；不预填实际构建source或通过结果。

完整实现与计划同存第一检查点，集中验收及必要修复后再以本计划末／施工表顶部／新验收报告三维护另存；本批限定通过不能冒整体加载／内存或渲染一致性完成。

## 2026-11-02限定验收

实际source为`0f5aa727b6fded7a2192f26851dd50ef11b8709c`，5产品／2测试无测试后修复，两完整父CPU／race每模式24含父PASS、exit0、无FAIL／SKIP／DATA RACE。统一五门、三类失败／完成尾代门与私有lifecycle回执块提取保持原owner／终态规则；production ready=true／exit0与main-only CPU构建exit0均同source。

改后重开窗口15.93秒／18.68 CPU秒，对R86ab原17.82／41.61；old token＋1、Step／pose0／0，对原＋1565／＋1／＋1，Capture累计0.01对13.17 CPU秒。inclusive不相加、不当wall／GPU独占节省，不宣称0调用。正式cold17.313／reopen20.078／install15.953秒，三PNG齐、根亲看cold／far整体保持，未逐像素；加载截图HTTP429、invalid-path Open失败后同旧Doc token12→13／sample15新帧恢复，不补钟由CPU时钟断言支撑，不从短失败外推任意等待。PID287584保留可见、Save0，旧presentation提示未修。

自然Win在远景及预期失败恢复后为WS951,492,608／Private1,508,466,688／PeakWS1,179,938,816 B，forcedGC=false，与前轮阶段不同不归独占。诊断300060已核EXE停并精确清本轮base后才正式；末次tmp63,963,295 B／121文件＜128MiB、非全时峰值。原件／字段与未验范围见[限定验收](ACCEPTANCE-R86ac-LOAD-DRAW-IDLE.md)，无新heap／独立GPU门／全仓／FPS／HTTP编辑Save／KKWE；整体goal保持active，下一只读候选及授权见[当前表](CONSTRUCTION-PLAN.md#当前状态)，本次仅三维护，产品／测试／接口及旧报告保持。
