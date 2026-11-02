# R86ag：四阶段自然Go／Windows内存调查

2026-11-03。维护基线`16b3602`，产品实现沿3a5f381、已验构建沿253bec1；原`?? nul`保留。根已审定本计划并获授ignored工具适配、一份main-only构建与一次四阶段自然采样，当前待根执行；仍无产品／接口／GC策略／测试授权，阶段只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。goal仍active，原图Save0，其它覆盖／KKWE／worktree暂停。

B已确认V3现入口未接bootstrap Debug注册的profiler_console自然ReadMemStats，FW既有stat也不提供成功Vulkan总字节；先建立自然分域证据，不据Private或旧堆先定native／GPU归因。

根仅按已授范围改ignored临时工具：最小复用r86z memory-build.ps1／main-only request-done／既有启动及Windows API probe，hook只自然runtime.ReadMemStats；不调用GC、不写pprof堆，不调GOGC／MemoryLimit，不建新framework／source inventory工具或生产endpoint，不改变产品source。

仅一份main-only诊断构建、一次同源新PID会话；empty→原图loaded→reopened→far各采一次。CLI不带--map，empty必须未开图，采后才用现HTTP Open原图；loaded／reopened／far等待当前新帧身份，保Doc／token／sample，不用旧图冒新帧。

每阶段记录Go采样UTC及NumGC／LastGC／HeapAlloc／HeapSys／HeapInuse／HeapIdle／HeapReleased／Sys等自然值；同PID Windows在Go采样前后各取一次并记时点。窗口与时间配对保源，不把不同瞬间或口径当同一账本。

HeapIdle−HeapReleased仅表示Go idle尚未归还的范围；Private与GoSys不能直接精确差算native／GPU，FW统计缺口不靠推算补齐。旧R86z afterGC堆保旧source、不可冒当前自然状态；不把调查当内存改善或原生达标结论。

根诊断前核实际EXE停止旧正式PID308340并记录；失败保进程／原件，不擅重启。成功后核EXE停诊断、WaitForExit，仅精确清本轮base；调查未承诺留新formal窗口，已有正式图像／Go产品仍沿253／3a5来源、不重标，需窗口可用既有EXE。

`tmp/r86ag-natural-memory-20261103/`上限128MiB；EXE及构建Go work在`bin/0.17.52/`新诊断槽，运行work／样本／日志在本轮tmp，CLI既有工作目录规则保持，不把运行Doc workspace放bin。工具继承既有TEST／off环境，记录实际构建source／工具输入；不预填数值，不追加新PNG门，像素沿[R86af既验范围](ACCEPTANCE-R86af-PATHING-FLAGS-REUSE.md)。

无新production构建／CPU／race／GPU／FPS／全仓／HTTP编辑Save／KKWE，不改产品／接口／GC策略／版本／AGENTS／旧报告或暂停worktree。先证据后实现，prewarmSpecial3.33 CPU秒仅后备，后续仍由根审定。

C当前只写2文档后冻结，不碰ignored工具，不Go／gofmt／test／build／run／Git／清理／派生；原图只读Save0，config任何读写stat与文件hash均禁，不动第三方／gitlink／无关nul。调查由根执行，最后另授本计划末／当前表两维护收口，不单建报告或预建下一产品／接口。

## 2026-11-03自然采样结果

诊断buildsource为`16b36028380519a8fd73612aebb35edd8bd2e2c4`，形成时维护M仅本计划／当前表及原`?? nul`；一次main-only构建exit0、PID308160四阶段completed=true。loaded13.219／reopened12.375秒仅诊断观察，不冒新production速度；产品／已验图像仍沿3a5／253，不重标。

下表直接取[natural-summary.json](../tmp/r86ag-natural-memory-20261103/natural-summary.json)，除NumGC外均为B；UTC、LastGC、其它Heap字段与身份原件见[memory-natural-r0.json](../tmp/r86ag-natural-memory-20261103/memory-natural-r0.json)。

| 字段 | empty | loaded | reopened | far |
|---|---:|---:|---:|---:|
| WinPrivate前 | 54,063,104 | 1,370,390,528 | 1,395,482,624 | 1,387,962,368 |
| WinPrivate后 | 68,014,080 | 1,378,856,960 | 1,410,084,864 | 1,391,308,800 |
| HeapAlloc | 2,890,368 | 440,501,544 | 544,500,072 | 505,767,024 |
| GoSys | 12,152,832 | 680,976,384 | 1,010,001,920 | 1,010,001,920 |
| HeapIdle−HeapReleased | 335,872 | 195,436,544 | 95,477,760 | 118,824,960 |
| TotalAlloc | 3,243,616 | 10,150,203,424 | 20,184,666,120 | 21,063,369,048 |
| NumGC | 1 | 76 | 106 | 109 |

每次开图累计约10GB是分配周转，不是同时占用／live；自然HeapAlloc含尚未回收对象。Idle未还范围及Private−GoSys均不能精确归native／GPU，未定位具体分配者／泄漏或独立优化收益。Win前后／Go各有时点，PS部分+08:00与原UTC等价，不当精确同账；GOGC／GOMEMLIMIT均记录为空字符串，forcedGC=false、无策略调整，旧afterGC堆不冒当前。

empty无图／identity；loaded首开Doc token3／sample4，reopened新Doc2／3，far同新Doc camera2／token7／sample9。实际环境见[actual-go-env-natural-r0.json](../tmp/r86ag-natural-memory-20261103/actual-go-env-natural-r0.json)：GOENV空、GOWORK／GOTELEMETRY off及原r76目录。临时脚本初次PS here-string创建在执行前语法失败，改apply_patch后单次构建／会话成功，不计产品／采样失败，也不称所有工具首遍。

旧正式308340已核EXE停；诊断308160成功后核实际EXE停／WaitForExit，仅清本轮base60,657,685 B，见[natural-r0-stop-cleanup.json](../tmp/r86ag-natural-memory-20261103/natural-r0-stop-cleanup.json)，未留新formal窗口，Save0。[末次tmp统计](../tmp/r86ag-natural-memory-20261103/tmp-size-natural-r0.json)为443,253 B／31文件＜128MiB，成功停清后时点、排除config、非连续峰值；无新production／CPU／race／GPU／FPS／HTTP编辑Save／pprof堆／KKWE。goal仍active，下一定位及授权仅见[当前表](CONSTRUCTION-PLAN.md#当前状态)。
