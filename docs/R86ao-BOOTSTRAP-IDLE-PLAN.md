# R86ao：首维护等待的有界 idle 与事件早醒

本计划由根再审后实施。连续使用 `codex/r86al-render-residency` 工作树，不另建工作树；当前只写计划，不改产品／冻结诊断工具。全局阶段只见[施工计划](CONSTRUCTION-PLAN.md#当前状态)，实测原件见[R86al结果](R86al-RENDER-RESIDENCY-PLAN.md#2026-11-03根首次四phase与回放结果)。

## 1. 已证问题与限定状态

R86al actualsource f604f52（产品等价69ade14）加诊断映射的一次四phase中，loaded区间99,571次捕获／99,565次空包，loading99,566轮但beforeInstall404／现pending406；reopened为94,213次捕获／94,210空包，loading94,212轮但beforeInstall／pending仅411。Drawings与SceneError均0。这证明空捕获超过现idle覆盖，累计计数不证明每个空包都来自同一状态，不当production FPS或本轮收益。

源码给出具体遗漏：安装后 `controller.go:1297-1301` 以RampReady保loading并绑定本代bootstrap；`advanceModels` 已以 `loading && !scopeReady` 冻结时钟；`publishEffectsForScope:160-166` 对同身份pending／reframe且scope未Ready直接deferred；`Renderer.PrepareModelFrame:102-104`、`CaptureSceneFrame:151-152` 也在scope未Ready早退。现 `OwnerFramePending` 只含关闭／无renderer／blocked／安装前，没有安装后的首维护等待。7.25–11.28s原观察已是“已打开”Stage但loading仍true，与该路径吻合；本轮只补这条明确资格。

## 2. 最小行为合同

原 `OwnerFramePending`、暂停／resize／交换链pending的16ms idle分支保持原行为与位置，不顺手改其语义。新增资格只在这些旧路径未命中时检查：

- 当前仍loading，bootstrap job非空且存在，job generation等于当前generation、动作属于已安装open／recover，当前renderer有效。
- GPU owner读取该renderer的真实 `TerrainScopeReady()==false`。不完整clone Status、不读取预算作资格，不按PendingCount判断；实测loaded的PendingCount1920但ScopePending=false，仍须立刻放行。
- owner实际事件队列 `c.events` 当前无待处理项；不是作者FIFO `c.queue`、不是给worker取走的 `scheduleWake`，也不从队列取消息代替原Tick。
- 宿主当前 `host.Drawings.HasDrawings()==false`，有有效FW Drawings时不因本新增条件等待。Scope一旦Ready，即使loading仍等首完成回执也不增加等待；普通编辑、动画与一般相机维护不扩用此guard。

该状态下scope未Ready已经阻止真实模型准备／packet，等待的是worker首维护，不是让每个GPU注册槽睡16ms。第一次合法新发布、身份核验、资源准备和原错误处理继续原路径；没有全loading sleep、Host veto、帧源取消或跳有效绘制。

### 等待位置与广播绑定

在 `host_windows.go` 原owner回调末端、原Tick／UI／指针／安装与完成轮询均执行后，原idle分支未命中且FW无Drawings时才进入新分支。它仍使用既有最长16ms预算，但可由当前ctx取消或真实事件广播提前结束；不移动 `Host.Render`、不改变 `RunNextFrame` 续排、Poll／resize／swapchain恢复顺序。Win32消息仍最长16ms得到下次owner服务，不新增无限等或新调度器。

内部小型idle／wake快照只在同一 `c.mu` 边界核当前generation／bootstrap／renderer、`len(c.events)` 并捕获当前renderWake；必要时沿现做法建立空广播通道。renderer的scope查询是原GPU owner纯读，不在此做I/O、clone目录、资源注册或GPU操作。此内部Go接线不增加HTTP／MCP动作、DTO字段或外部协议。

现 `recovery.go:829-834` 的 `wakeRenderLocked` 关闭旧channel后重建，是可供多方等待的广播；worker已沿此等容量，不会因owner等待抢走一条消息。`send` 和 `sendInstallation` 只在原 `c.events <- value` 实际成功之后，短锁内核该事件generation仍为当前，再调用已有广播；旧代事件仍由原Tick核验／释放，不借wake发布它；ctx失败／信用释放／reply等待与原错误结果保持。入队前不唤醒，阻塞发送时不持 `c.mu`，不持锁等待安装reply，不消费 `c.events`／`scheduleWake`。

这样：若事件先已入队，getter看到队列非空而不等待；若它在getter核队列后入队，producer随后的同锁广播关闭已捕获channel而早醒。新open改变generation使原首维护资格失效；原跨代Doc／Revision／lease判断不删、不补成功。

## 3. 施工白名单与检查点

| 文件 | 唯一用途 |
|---|---|
| `internal/app/playback.go` | 新首维护资格与小型idle／wake快照；原idle getter语义保持 |
| `internal/app/controller.go` | 原send／sendInstallation实际入队后的同代广播，原失败／锁顺序保持 |
| `internal/nativehost/host_windows.go` | 原idle之后的新限定等待，支持广播／ctx早醒与有效Drawings放行 |
| `internal/app/bootstrap_idle_r86al_test.go` | 新主 `TestR86alBootstrapIdleQualificationAndWake`，来源注明实际app字段与公开renderer资格 |
| `internal/nativehost/bootstrap_idle_r86al_windows_test.go` | 新主 `TestR86alOwnerWaitKeepsEffectiveDrawings`，只核新增等待边界与续排 |
| `docs/R86ao-BOOTSTRAP-IDLE-PLAN.md` | 本计划及实施／直接结果末附；独立计划、实现、结果中文检查点 |

不改Renderer／FW正文、gitlink、原作者／clock／history／保存写集或版本。R86al frozen工具保留给根归档，不合入产品，不顺手改235MB默认附件事项。`config.json`任何读stat写和文件hash禁止，原图Save0，不派生、run／stop或清理，B只在当前工作树施工。

## 4. 直接验证：七主／两包

新app主覆盖真实安装后scope等待、scopeReady即时放行、同代／旧代、队列已有事件不睡、send与sendInstallation成功入队广播、ctx失败不伪造wake／接纳；以原renderer公开准备路径获得scope，不向私有renderer状态塞gold。新nativehost主核无Drawings的限定等待、有效Drawings无新增等待、广播早醒／取消及最长16ms预算，不扩GUI操作或每资源等待矩阵。

固定旧五主：`TestR3ControllerNoFrameAndFailedSampleRequestBoundedOwnerIdle`、`TestR11ControllerRampScopePendingDoesNotAdvanceReadyState`、`TestR86nScopePendingDefersFrozenFrame`、`TestNativeUIIdleWaitOnlyDuringPausedOrPendingFrames`、`TestNativeUIOwnerFramesStaySerialAfterLoadFailure`。加新两主共7主、app／nativehost两包，审定实现后B各执行一次定向CPU／race；失败收齐定位，只复验实际受影响集合，不扩大回归。

工具从既有JSON发现，TEST_TELEMETRY_DIR与full-off、原GOCACHE／根给的 `tmp/perf-env/local.mod` 沿用；根分配新 `bin/0.17.52/verification/r86ao-*` 正确性槽，脚本日志只在当前工作树 `tmp/r86ao-bootstrap-idle/`（上限32MiB），不覆盖R86al原件。B不自行bench或产品run。根统一复用四phase计数／自然口径和既有HTTP局部编辑新帧入口，确认capture下降是否来自这个资格、scopeReady后原有效帧／编辑不退化；不预填TotalAlloc／Private／加载时间收益，不扩全仓、FW、FPS或GPU大矩阵。

当前仅完成此施工计划及静态调用链核对；尚未实施或运行上述七主，等待根审定。

## 2026-11-03：审定后的完整实现检查点（待验证）

根已授权本计划三源、两夹具与七主定向CPU／race。新增getter在owner本轮Tick之后读取真实 `renderer.TerrainScopeReady()`，同锁核本代open／recover bootstrap、实际events和广播；普通帧不读scope。宿主原idle分支保持，只有未命中且FW无Drawings时才作新增有界等待，事件或ctx可早醒。两个生产发送入口都在实际入队之后同代短锁广播，原信用、旧代核验、安装reply和失败路径继续原逻辑。

夹具范围经根明确审定更正：第4节原拟“公开准备路径获得未Ready scope”在app CPU层没有可达构造，零renderer公开scope为Ready，真实 `render.New` 需要GPUDevice。没有扩大render白名单、unsafe／反射塞gold或新增产品测试入口；就近私有locked谓词承载生产资格，冻结bool只核组合，getter传真实scope且不缓存。新app主重点核真实send／sendInstallation队列、捕获广播、当前／旧代、阻塞发送锁、reply失败和取消；public getter只核真实scopeReady立即排除。false-scope的真实renderer接线与实际收益仍由根新GPU诊断资格计数／空capture及scopeReady后的真帧、HTTP编辑验证，不能以布尔单测冒充。

本检查点尚未运行七主CPU／race、产品、bench或GPU；根统一性能与集成结果待补。R86al的26件before工具维持冻结，没有提前生成after工具。

## 2026-11-03：B定向正确性结果

实际执行源为实现检查点 `f50fbf699ee3eaa9fb65171da2742fda6b59aa7a`，原工作树为 `E:/_Project/war3/model/terrain-studio-kaiju-v3/tmp/wt/r86al-render-residency`；六件施工文件的执行前 `statusScope` 均为 `[]`，该范围不冒充全树状态。第4节固定七主首遍全部通过，无失败、修复或复验：

| 模式 | app | nativehost | 合计 | 退出 |
|---|---|---|---|---|
| CPU | 4主／40子项 | 3主／6子项 | 7主／46子项 | 两命令均0 |
| race | 4主／40子项 | 3主／6子项 | 7主／46子项 | 两命令均0 |

入口为当前工作树 `tmp/r86ao-bootstrap-idle/run-correctness.ps1 -Mode cpu|race -Package app|nativehost`。每命令用原工具JSON发现的Go，公共argv为 `test -modfile=tmp/perf-env/local.mod -mod=readonly -p=1 -work -json -count=1 -timeout=180s -run <精确锚定本包主名> ./internal/<包>`，race另加 `-race`；四份结果保存完整argv、七主名单、Git来源、状态范围、UTC时段、退出、WORK和原日志。CPU实际UTC为11月2日20:31:02–20:31:17，race为20:31:47–20:32:14；这是正确性命令含编译的会话时段，不是加载或渲染性能。

`environment-r0.json` 记录既有工具／环境JSON来源及实际 `go env`：GOENV／GOWORK／GOPROXY／GOSUMDB／GOTELEMETRY均off、GOTOOLCHAIN为local，实际GOTELEMETRYDIR等于既有 `tmp/r76-preplaced-dead-20261031/telemetry`；沿原GOCACHE，未改GOGC／GOMEMLIMIT。只用根给的本地modfile映射只读pin，未动go.mod／gitlink。一次gofmt exit0，临时进程目录在本工作树 `tmp/r86ao-bootstrap-idle/process-temp`；四个保留WORK在主树 `bin/0.17.52/verification/r86ao-bootstrap-idle-correctness-r0/go-work/` 各自Go生成子目录。

需由根实际归档的13件原件精确相对路径列于 `tmp/r86ao-bootstrap-idle/correctness-files-r0.json`：两份脚本、环境／格式结果及四命令各自jsonl／json，加该清单自身。R86al before26件沿旧tool-list另行冻结；process-temp、buildwork与cache不纳入这13件，B未清理。当前尚未创建after映射，根后续授权后才复制独立after目录并仅扩实际等待／事件早醒／timeout／ctx四个固定计数，原12计数语义保留。

这批结果只证明被列资格组合、实际队列与广播／旧代／取消／reply边界，以及旧scope、时钟与owner串行用例。false-scope真实renderer尚未在CPU夹具达到；没有运行产品、bench、GPU、HTTP编辑或保存，原图Save0。根仍须在组合源执行真实等待归因计数、scopeReady后的有效帧与HTTP编辑新帧验收；不得据此预填capture、TotalAlloc、Private或加载收益。

## 2026-11-03：根实际归档事实更正

上节“13件原件”是B交接时的待归档清单口径，并非根实际归档完成。原 `correctness-files-r0.json` 的 `files` 数组实际只有12行，清单自身另列在 `includeThisFile`；根仅按数组复制，实际保存12件、131,786B，随后已正常移除旧工作树，清单自身漏存。不得将13件／136,265B写成已归档，或重建并伪称原清单／原时间。

执行原件及大小／时间以根[实际归档回执](../tmp/r86al-residency-20261103/lanes/r86ao/root-archive-receipt.json)为准。根另生成[派生归档列表](../tmp/r86al-residency-20261103/lanes/r86ao/root-derived-correctness-list.json)，明确标为“非原清单”，只列现存原件。四份原日志与四份结果、环境／格式及两脚本均已保留；这是归档遗漏更正，不是产品失败或重测依据，七主CPU／race的原执行源及结果不变。

R86al before的26件输入已由根实际归档187,593B，见[before归档回执](../tmp/r86al-residency-20261103/lanes/r86al-before/root-archive-receipt.json)。旧 `r86al-render-residency` 工作树已移除，不再写入；后续after工具只在新 `tmp/wt/r86ao-after-diagnostic` 独立工作树内适配，主线组合源为 `150e29601b524916751280a5325c60a2eda01ae3`，不覆盖before。

## 2026-11-03：after首次诊断结果（实际源150e296）

B从上述before归档复制四脚本／三templates，在新工作树 `tmp/r86ao-bootstrap-idle/diagnostic-after/` 生成11映射。host及main正文均从本次BuildRoot主树读取，main只复用原四phase自然观察hook；没有拿旧host全文盖掉新idle。prepare、三Python静态解析、EmitOnly脚本解析及唯一一次11生成Go的gofmt均成功；B未build／test／run产品。根随后[首次诊断构建](../tmp/r86al-residency-20261103/memory-build-diag-after-r0.json)exit0，无工具修复，actualsource、prepare source与SourceWtHead均为 `150e29601b524916751280a5325c60a2eda01ae3`，两HEAD产品／维护diff及主树产品diff均空，FW pin仍为7f68f14。此处不能用后续维护或广播修复的HEAD替换实际来源。

新四计数从新wait真实进入及select实际返回分支采集；旧12名字／语义不动，replay按counterNames动态差量。`bootstrapEventWakes`表示捕获的renderWake被select选中，既有信用释放／新open也可能关闭该广播，不能冒唯一send事件数量。每次wait只多两次短诊断锁／固定整数加一，无逐轮JSON、时间戳或资源registry。

根[四phase原件](../tmp/r86al-residency-20261103/memory-diag-after-r0.json) completed=true；[首次回放](../tmp/r86al-residency-20261103/replay-diag-after-r0.json) completed=true／issues0／pendingFree0。实测phase差量及Vulkan API期末量为：

| phase | capture／空packet | wait／广播／timeout／ctx | beforeInstall／原pending | API outstanding B | matched scene B |
|---|---|---|---|---:|---:|
| empty | 2／2 | 0／0／0／0 | 0／1 | 235,216,256 | 0 |
| loaded | 553／547 | 157／1／156／0 | 385／390 | 333,686,080 | 98,469,824 |
| reopened | 553／548 | 158／1／157／0 | 390／390 | 330,626,624 | 95,410,368 |
| far | 35／29 | 0／0／0／0 | 0／0 | 358,171,520 | 122,955,264 |

before的loaded为99,571／99,565、reopened为94,213／94,210；after新增首维护等待已真实命中，空捕获显著减少，far新增等待0。after三个有场景区间分别仍有6／5／6次非空packet捕获，SceneErrors／Drawings全0。组合源也含C／D优化且各次采样端点／模拟时点不同，不能把全部差额唯一归因B、将非空捕获冒完整视觉／编辑验收，或当production FPS结论。

scene外API申请仍严格为235,216,256B；这仍是成功API申请／Free调用量，不是OS／GPU物理resident。自然WinPrivate在loaded／reopened／far为1,424,920,576／1,572,524,032／1,510,772,736B，far GoSys为1,184,792,824B，仍高；不能从capture下降推出Private已降低，更不作Private−GoSys的driver归因。诊断loaded／reopened 10.781／10.813s含观察构建与本会话节奏，不冒正式构建速度。raw结束时processRunning=true，之后根已[核精确EXE停止PID296552／WaitForExit](../tmp/r86al-residency-20261103/diag-after-r0-stop-cleanup.json)，只清该会话ownbase60,657,685B。

after输入在新工作树 `tmp/r86ao-bootstrap-idle/diagnostic-after/tool-list-r0.json` 冻结：26件核心输入加5件说明／复制与静态执行补充，共31件204,774B；`files`数组直接包括清单自身。核心26含11映射、四脚本／三templates、overlay／prepare／格式／build适配、三perf-env及清单；补充5件为README、copied-inputs、prepare执行json与log、static结果。根已按files实际保存这31件，见[after输入归档回执](../tmp/r86al-residency-20261103/lanes/r86ao-after-inputs/root-archive-receipt.json)，清单自身已保留。after源码和映射不再生成或格式，后续修复不覆盖它们。

full-off进程设置与实际Go值分开：root build实际GOTELEMETRY为off、目录为既有TEST_TELEMETRY_DIR、GOWORK为off，实际GOENV字段为空；进程GOENV设置off见构建environment。实际值见[actual-go-env](../tmp/r86al-residency-20261103/actual-go-env-diag-after-r0.json)，不把“设置off”泛写成所有同名go env输出均为字符串off。

同样更正前述B定向结果中“实际go env的GOENV均off”字面表述：已保存的原 `environment-r0.json.actual.GOENV` 实际也是空字符串，进程设置才为off，其余已记off与TEST目录保原实值；原件在上述R86ao根归档内。不改原证据或重跑env，本次只追加实际口径。

## 2026-11-03：普通事件广播源审与轮内修复（待验证）

直接消费者范围：`recovery.go:858-897` 的reserveRenderSlot和 `playback.go:527-536` 给native owner的新首维护wait读取renderWake；history_budget的等待用独立history.wake。唯一worker主循环 `controller.go:301-310` 只选ctx／scheduleWake／作者queue；四处send（controller:565、terrain_schedule:103、playback:200、blight_view:237）均在该worker同步路径。同一worker发送时不会同时阻塞reserveRenderSlot，未见renderWake直接唤模型循环；普通delta在既有queueRenderDelta末还已广播一次。新增同代send广播确有额外短c.mu锁及close／make通道成本，但未证明它放大普通worker／模型循环或造成时延差。

根正式会话同输入三笔stamp／presented为1.047／.860／1.000s，旧69ade control为.891／.860／.922s，中位数1.000对.891s；轮询100ms、渲染模拟与采样时点不等，区间有重叠而新中位数偏高，不能写“编辑无退化已证”，也不能把0.109s差归因上述源事实。原件为主树本轮 `edit-{after,after-confirm1,after-confirm2,control-before,control-before-confirm1,control-before-confirm2}-r0.json`，最终判断由根实际产品短对照承担。

根已授权本轮只改 `controller.go` 的wakeOwnerForEvent：同代条件再加 `c.loading` 门。所有新增owner等待本就要求loading=true；普通事件仍原样入events但不关闭／创建renderWake。保留原短锁、安装reply、旧代、取消与错误处理，不查worker无权读的GPU scope，不复用含len(events)的完整资格谓词（成功入队后该队列已非空），不加新状态或waiter。既有loading=true发送早醒用例保持，同一新app父扩普通loading=false且通道未建／已存在两种实际send，核通道身份不变、未关闭且事件仍接纳。

此修复只减少普通事件无用广播，不声称已解决时延因果。本实现检查点待同包原4父CPU／race各一次；nativehost三父及真实GPU矩阵不重复。150e296的计数／图像和after11映射继续保原源，不能改挂到修复源；根后续重建最终正式产品做同输入编辑短对照。当前没有追加产品run／bench、profile或保存，原图Save0。

## 2026-11-03：loading门修复的app定向正确性结果

实际执行源为独立修复检查点 `371f01bf25017ffbb9e668c79ff9e09539fc49d6`，工作树 `E:/_Project/war3/model/terrain-studio-kaiju-v3/tmp/wt/r86ao-after-diagnostic`；两源加本计划的执行前statusScope均为 `[]`。同包原4父CPU／race各一次，首遍均4主／43子项通过，两命令exit0／completed=true、failures0，无修复或复验。新增普通send用例实际达到成功入events分支，loading=false时未建通道保持nil、既有通道身份不变且未关闭；原同代loading=true入队早醒、旧代、取消及安装reply用例仍通过。未重跑nativehost三父或GPU矩阵。

复用已归档R86ao正确性脚本，仅改新工作树层级／独立WORK／app四主范围。入口为当前工作树 `tmp/r86ao-bootstrap-idle/wake-fix/run-correctness.ps1 -Mode cpu|race`，argv仍 `test -modfile=tmp/perf-env/local.mod -mod=readonly -p=1 -work -json -count=1 -timeout=180s -run <同包原四主精确锚定> ./internal/app`，race另加 `-race`。process full-off、TEST_TELEMETRY_DIR、原GOCACHE与只读FW pin沿既定环境，没有新采go env或改原证据；两Go源gofmt一次exit0。日志／结果保存实际argv、来源、状态范围、主／子项、UTC与各自WORK，新槽为主树 `bin/0.17.52/verification/r86ao-wake-fix-correctness-r0/go-work/`。

需根归档的脚本／来源／环境／格式、两命令jsonl／json及清单自身精确列在当前工作树 `tmp/r86ao-bootstrap-idle/wake-fix/correctness-files-r0.json`；这次清单自身直接位于files数组，不能仅按口头件数交接。after31件已另有上述root receipt且保持冻结。B不清理临时进程目录或WORK，不保整套scratch／cache。

正确性通过仅确认本修复的广播门及相关app边界。150e296的四phase、有效packet、API／Private及图像继续归原诊断／正式来源；本次未重建或运行产品、bench、HTTP编辑、保存或追加profile。根仍须用合并后的实际最终产品源做同输入编辑短对照，结果未到前不写“编辑无退化”或“已解决0.109s差异”。
