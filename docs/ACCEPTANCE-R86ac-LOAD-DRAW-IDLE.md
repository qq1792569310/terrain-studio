# R86ac：安装前旧图空包与代际门限定验收

2026-11-02。5产品／2测试实际source为`0f5aa727b6fded7a2192f26851dd50ef11b8709c`，无测试后修复，原`?? nul`保留。按[R86ac计划](R86ac-LOAD-DRAW-IDLE-PLAN.md)完成限定验证；整体性能／内存目标仍未完成，goal保持active，保持既有组合。

## 定向验证与实现范围

[verification-summary.json](../tmp/r86ac-load-draw-idle-20261102/verification-summary.json)记录原两个完整父CPU120秒／race360秒及全部子项均exit0，每模式24个含父PASS行，无FAIL／SKIP／DATA RACE；app-cpu-r0／app-race-r0的result及log保同目录来源。

统一安装前谓词接入五门；history保ownerWindow后空包，截图身份先行再Busy，lifecycle完成／superseded、准备失败尾与维护失败尾只由本代非空bootstrap清全局flag。lifecycle原receipt→jobs块私有提取，原轮询资格／锁时序／唯一生产调用保持；旧job／goal／lastError与c.fail路径不变，scheduleFailure原bootstrap空时不清loading。CPU覆盖连续open、旧完成、当前M、失败尾、截图与idle；冻结receipt字面不当GPU票据。

[actual-go-env-r0.json](../tmp/r86ac-load-draw-idle-20261102/actual-go-env-r0.json)记录真实GOENV为空、GOWORK／GOTELEMETRY为off，GOTELEMETRYDIR仍为r76 TEST目录。维护HEAD不替构建或旧证据来源。

## 构建与单次重开CPU

[production构建](../tmp/r86ac-load-draw-idle-20261102/product-build-r0/build-result.json)ready=true／exit0，[main-only CPU构建](../tmp/r86ac-load-draw-idle-20261102/profile-build-after-r0.json)exit0，均actualsource 0f5。诊断[reopen-after-r0.json](../tmp/r86ac-load-draw-idle-20261102/reopen-after-r0.json)为completed=true／profileReady=true，cold17.265／install15.891／Ready20.110秒；CPU仅安装前，之后Ready不纳窗口。

| 单次诊断 | R86ab／fb620（产品d5） | R86ac／0f5 |
|---|---:|---:|
| 窗口／总CPU秒 | 17.82／41.61 | 15.93／18.68 |
| old loading token增量 | ＋1565（3→1568） | ＋1（3→4） |
| old Step／pose增量 | ＋1／＋1 | 0／0 |
| Capture路径累计CPU秒 | 13.17 | 0.01 |

[pprof-after-r0.json](../tmp/r86ac-load-draw-idle-20261102/pprof-after-r0.json)三条后处理exit0；[after-cum](../tmp/r86ac-load-draw-idle-20261102/after-cum-r0.txt)为worker14.98／load14.73／sceneimport12.81／currentColdCounter4.83 CPU秒，[after-host](../tmp/r86ac-load-draw-idle-20261102/after-host-r0.txt)保Capture路径0.01秒。各项inclusive不相加，不把CPU减少当wall／GPU独占节省；末次已开始的一帧符合预期，不宣称0调用。R86ab保原source与窗口。

诊断PID300060已由根核EXE后停止，[after-r0-stop-cleanup.json](../tmp/r86ac-load-draw-idle-20261102/after-r0-stop-cleanup.json)仅精确清本轮base60,657,685 B，之后才正式观察。

## 正式原图与失败恢复

[load-product-r0.json](../tmp/r86ac-load-draw-idle-20261102/load-product-r0.json)source=0f5／completed=true、far.error=null，PID287584保留可见，Save0。cold17.313／reopen20.078／install15.953秒，对R86aa正式17.875／22.610秒单次下降，不作稳定A-B或独占归因；正式oldLoading Step／pose各1、oldTokenDelta1仅本次采样值。

cold为token5／sample6，repeat为新Doc token2／sample3，far为camera2／token10／sample12／order3、error=null。[三PNG目录](../bin/0.17.52/acceptance/r86ac-load-product-r0/)含cold.png、repeat.png、first-unseen.png；根用view_image亲看cold／far整体保持，未逐像素。

新增HTTP实际路径：loadingCaptureBusy.status=429、reply为editdoc忙；本轮不存在的missing-map.w3x Open已accepted后job failed，同旧Doc恢复、loading=false，previousToken12→resumed token13／sample15，实际新帧成功。运行观察只证同Doc／新帧；“不补钟”主要由原CPU冻结时钟断言支撑，不从约几毫秒失败推任意等待时长。

加载samples仍保旧token1／sample2 presentation、RecoverRequired=false；本轮未修旧提示，不称全时无错。未变Win32窗口一般保最后呈现，未做遮挡／resize／交换链重建后的旧画面保证测试。

## 自然Windows与后续边界

[windows-product-r0.json](../tmp/r86ac-load-draw-idle-20261102/windows-product-r0.json)为本地22:33:40“正式远景及预期开图失败恢复后”的自然快照，forcedGC=false：

| 自然Windows单次快照 | R86aa远景后 | R86ac远景及失败恢复后 |
|---|---:|---:|
| WorkingSet | 975,630,336 B | 951,492,608 B |
| Private | 1,576,947,712 B | 1,508,466,688 B |
| PeakWorkingSet | 1,255,829,504 B | 1,179,938,816 B |

观察阶段不同，不归独占贡献或原生达标；Windows／CPU采样／旧Go堆分域，不因一次坏测量回滚组合。[末次tmp记录](../tmp/r86ac-load-draw-idle-20261102/tmp-size-product-r0.json)为63,963,295 B／121文件＜134,217,728 B，排除config、非全时峰值，文档owner未新测量或清理。

无新heap／独立GPU门／全仓／FPS／HTTP编辑Save／KKWE，旧R86aa GPU／R86z heap保原source，不改FW／GC／版本或暂停worktree。下一优先只读核currentColdCounter剩余累计4.83 CPU秒（总18.68的约26%，不可另相加），纯ClassicDefinition缓存继续暂缓；尚未授新产品，具体方案与授权只见[当前表](CONSTRUCTION-PLAN.md#当前状态)，不预建接口或下一轮。
