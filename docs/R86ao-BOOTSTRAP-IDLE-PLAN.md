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
