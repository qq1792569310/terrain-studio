# R86ak：V3 逐帧状态读取分配收敛计划

本计划只覆盖 V3 的高频状态读取。先保存计划，待根审定后才实施；本次文档提交不授产品、Go、测试或运行，也不表示已有性能收益。全局阶段只见[施工计划](CONSTRUCTION-PLAN.md#当前状态)，其旧表不替代本轮根的明确授权。

## 1. 来源与本轮边界

- 本工作树为 `tmp/wt/r86ak-frame-alloc`，分支 `codex/r86ak-frame-alloc`，基线 `11fec17dca5bbe4314822021349e3cf692c4f0cd`。实际产品来源仍为 `3a5f38113570a20e8c927878cc4fc7ab2bdedfca`，既有正式构建／图像来源仍为 `253bec1a2e3b0be7a83f1ace0f79c7b984dc85a3`，维护提交不替换两者。
- 本轮 B 独占下表所列 render／app／nativehost 路径；根已裁定这一有限跨 owner 范围，C 只处理 sceneimport 与全局文档。B 不派生代理，不写主树，不改第三方、gitlink、AGENTS 或全局当前表。
- 目标是视觉无大差异地降低加载期间与稳态的分配周转，并保持编辑性能。本轮仅去掉消费者未使用的诊断目录复制；不降更新率、不跳帧、不删灯或效果，不改 GC／内存上限／预算／身份／lease／算法。
- 原地图与客户端只读，Save0。`config.json` 不读、不 stat、不写、不移动、不删除；不计算文件 hash，不 push／tag、不改写历史或替换封存产物，不自行清理。

### 已有自然分配原件

根的主树原件位于 `tmp/r86ah-alloc-space-20261103/`：`memory-natural-r0.json`、`alloc-summary.json`、`loaded-minus-empty-flat.txt`、`reopened-minus-loaded-flat.txt`、`far-minus-reopened-flat.txt` 和 `pprof-postprocess.json`。它们记录 source `11fec17`、诊断 PID `286288`、四阶段完成、自然 GC、采样率 `524288`；根已另核该 PID 停止并 WaitForExit，采样时的 `processRunning=true` 不作为当前进程状态。

| alloc_space 的 flat 热点 | loaded−empty | reopened−loaded | 本轮判断 |
|---|---:|---:|---|
| `Host.captureRenderLights` | 979.09 MB／9.92% | 945.24 MB／9.86% | FW 内部；本轮不能修改 |
| `cameras.NewSnapshotCamera` | 166.57 MB／1.69% | 151.56 MB／1.58% | FW 内部；本轮不能修改 |
| `Renderer.Status` | 132.06 MB／1.34% | 126.06 MB／1.31% | 有 V3 可控高频消费者 |
| `CapabilityManifest.Stats` | 86.02 MB／0.87% | 72.52 MB／0.76% | 完整 State 的副本成本，本轮从不需要目录的调用方避开 |
| `Prepared.GroundChoices` | 69.52 MB／0.70% | 74.03 MB／0.77% | 同上，不改 sceneimport 实现 |

这些数字是采样的累计分配周转，包含加载间的正常帧和查询，不是 live heap、单帧成本或可直接兑现的节省量。far 区间另含 placements 查询及正常帧，不归因于一次相机操作，也不以其 top40 未出现某函数断言零分配。尚无本轮优化后的收益数据。

## 2. 已核调用链与实际消费者

### 2.1 灯光／相机需要 FW 能力，保为后备

本轮只读核查的 FW 来源为主树 `third_party/kaiju/src`、pin `7f68f14cca44633ca5b85c2193262bd2bedddab8`：

1. `engine/host.go:492-508` 的正常 `Host.Render` 先调用 `captureRenderFrame`，之后才进入 `captureSceneFrame`。另一公开 `CaptureRenderFrame` 在 `engine/render_frame.go:87-92` 也使用同次序。
2. `engine/render_frame.go:96-115` 每次创建 primary／UI 相机快照、更新 lighting、捕获 lights 和 views；`:119-127` 用 `append([]rendering.Light(nil), Cache...)` 复制灯数组。`engine/lighting/lighting_information.go:18-23` 按传入容量建 Cache，`engine/host.go:161` 传 `rendering.MaxLocalLights`；`rendering/light.go:22` 当前值为 20。
3. `engine/cameras/snapshot_camera.go:33-38` 创建相机快照及 CSM 矩阵切片；`render_frame.go:130-139` 还会冻结显式 view camera。
4. 捕获结果直接进入 `Drawings.CaptureFrameDataWithThreads`、`ReadyFrame` 与 `Drawings.RenderWithThreads`。`rendering/global_shader_data.go:41-84` 读取相机矩阵、位置、CSM 和 lights，并按相机重算灯。不能把数组清空或借回原可写 Cache。
5. `engine/scene_frame.go:57-65` 才调用 V3 的 `SceneFrameSource.CaptureSceneFrame`。该入口既不能撤销已发生的灯／相机复制，也不拥有 FW 捕获缓存的生命周期。

结论限源码层：要在保持上述消费者、更新频率和捕获隔离的同时消除这些分配，需要 FW 提供受其帧生命周期约束的能力或修改 FW。本轮第三方只读，因此不绕过 Host.Render、不清空灯、不伪造相机、不使用 unsafe 或替代宿主。其后备优化须另获第三方授权，本轮转向已证的 V3 状态热点。

### 2.2 V3 完整状态复制在高频单标量读取中被放大

| 现入口／消费者 | 当前读取内容 | 源码事实 |
|---|---|---|
| 原生 owner 每轮 `ui.refresh` | 菜单只消费 `ShowBlight` 和 `EnvironmentRevision`；标题／错误仍每 200ms 更新 | `internal/nativehost/host_windows.go:196` 调 refresh；`ui_windows.go:563-579` 在 200ms 门前完整 State 一次，到期后又完整 State 一次 |
| `Controller.state` | 为公开快照拥有目录副本 | `internal/app/controller.go:1474-1489` 查询 GroundChoices／CapabilityStats，复制 app Unsupported，再调用 Renderer.Status；`:1435-1446` 等还有有界副本。菜单不消费这些目录 |
| `Renderer.Status` | 完整查询保回执、错误、Unsupported 的独占副本 | `internal/render/renderer.go:876-889` 在锁内复制 LastPresented／LastError，再复制 Unsupported 切片 |
| `advanceModels` | RecoverRequired、PresentationPending，另循原 TerrainScopeReady | `internal/app/playback.go:315-320` 每 owner round 读取完整 Status |
| `prepareModelFrame` | 接纳 View、帧暂停／错误与 scope 冻结判断 | `internal/app/playback.go:389-408,430` 读取完整 Status，无 Unsupported 消费 |
| `tickViewAndJobs` | 完成回执与严格同身份作业判定 | `internal/app/lifecycle.go:138-145` 原 20ms 轮询读取完整 Status，无 Unsupported 消费 |

完整 HTTP／MCP `StateForRead`／`State` 的诊断目录是既有合同，不通过返回共享切片来优化。`FrameError`／`Receipt` 也不能借可写别名。单凭源码不能将整项 Status 的采样字节全部分给某一个 caller；集中测量负责确定实际收益。

## 3. 最小闭合实现方案

### 3.1 菜单每轮只读必要标量，每次 refresh 只取一次状态

在 `internal/app/view_controls.go` 就近增加 `Controller.TerrainMenuState() (environmentRevision uint64, showBlight bool)`。它只在 `c.mu.RLock` 内按现 State 的资格读取：`prepared != nil && prepared.Blight != nil` 才导出当前 Environment 的这两个值，否则返回零值。不调用 State／Doc 查询／Renderer，不克隆资源目录，不缓存前一轮值。

`windowUI.refresh` 先判断现有 200ms 标题门是否到期：未到期只取上述两标量；到期仅取一次原完整 `State()`，菜单从同次 `s.TerrainView` 取值，后续标题／错误逻辑复用 `s`。两条分支都在本次 refresh 更新菜单，保原 `EnvironmentRevision==0` 禁用规则；不把菜单更新移到 200ms 门内。`lastRefresh`、`UIErrorScope`、Job 查询和错误 reconcile 继续按原 200ms 语义执行，其它按命令触发的 State 调用不扩改。

### 3.2 逐帧查询仅省诊断目录，不省身份或回执隔离

在 `internal/render/renderer.go` 增加仅供 V3 内部 owner 使用的 `FrameStatus() Status`。`Status()` 与 `FrameStatus()` 必须共用同一份锁内字段投影／clone 逻辑：都从同一 `r.status` 值快照得到所有现有固定字段，并独占复制非空 LastPresented／LastError；只有 FrameStatus 明确令 `Unsupported=nil`，完整 Status 仍复制该目录。不能维护两份字段清单、改变原 Status 的独占语义，或把 nil 解释为资源已支持。

仅替换 `playback.go` 的上述逐帧 advance／prepare 查询和 `lifecycle.go` 的原完成轮询。它们均不消费 Unsupported。Doc／Scene／Revision／Token／View／camera／environment／simulation／sample、Suspended／PresentationPending／Closed、统计与 TerrainScope 固定字段都按原值传递，回执和错误仍是本次独占副本。

各读取点仍在原逻辑位置、原锁外调用，不能跨 SetView／Prepare／完成回调复用旧状态；不把两次不同阶段查询合并成陈旧缓存。现 20ms 轮询、每帧相机、模型／水／DNC／FX 推进和失败接收节奏不变。短菜单查询不在锁内做分配、外部查询或 I/O；窄 renderer 查询沿原锁序，并减少锁内目录复制量。

### 3.3 视觉、编辑与保存影响

本轮不改变 render packet、shader、采样正文、相机／灯光值或绘制顺序；视觉预期保持，不能仅凭此源码判断宣称实图通过。所有状态判断和完成票据仍取当前 snapshot，不弱化 `terrainViewPresented`、frame goal、generation、Doc／Revision 或 lease 门。

编辑仍经现 HTTP／MCP FIFO、原局部派生／历史和作者接纳路径；不新增全图扫描、parse、renderer 重建或长锁，不将本轮工作推迟到首次编辑。作者正文、Undo／Redo、恢复和保存写集保持；本轮 Save0 不外推保存冷开已重验。

## 4. 文件白名单与交付

| 阶段 | 唯一可写路径 | 用途 |
|---|---|---|
| 当前计划 | `docs/R86ak-FRAME-ALLOC-PLAN.md` | 本文独立中文提交，根审定后继续 |
| 审定后产品 | `internal/render/renderer.go` | 共用状态 clone 与 FrameStatus |
| 审定后产品 | `internal/app/view_controls.go` | 菜单两标量查询 |
| 审定后产品 | `internal/app/playback.go` | 既有逐帧查询改窄读 |
| 审定后产品 | `internal/app/lifecycle.go` | 既有完成轮询改窄读 |
| 审定后产品 | `internal/nativehost/ui_windows.go` | refresh 单次状态读取 |
| 审定后直接夹具 | `internal/render/frame_state_r86ak_test.go` | 状态拥有性与一种固定输入的双路径 bench |
| 审定后直接夹具 | `internal/app/frame_state_r86ak_test.go` | 菜单资格／等价值与一种固定输入的双路径 bench |

产品实现保存为独立中文检查点，明确尚待根集中验收。不扩公共 HTTP／MCP DTO，不改 go.mod／go.sum、测试专用产品入口、版本／shader／脚本或已封报告。全局接口／状态说明由根协调文档 owner，B 不改这些文件。

## 5. 直接验证与性能范围

计划审定时仅核文档 diff、引用入口和暂存白名单，未执行 Go、构建、CPU、race、bench、GPU 或产品。2026-11-03 根已审定本计划：B 在本工作树定向执行下列 CPU／race 正确性集合，根只统一性能、真实集成与合并，不重复这组正确性矩阵；本节预算不预填结果。

### CPU／race 的固定直接集合

| 包 | 直接主测试 |
|---|---|
| render | 新 `TestR86akFrameStatusOwnership`；现 `TestRendererQueriesConcurrentAndClose`、`TestRendererCompletionPresentationAndRevisionIdentity` |
| app | 新 `TestR86akTerrainMenuState`；现 `TestR3ControllerClockRealFlagsPauseSpeedAndSuspend`、`TestR3ControllerFrameGoalsBindSimulationAndFreshSample`、`TestR86nScopePendingDefersFrozenFrame`、`TestControllerFrameErrorNeedsCurrentSuccessfulReceipt`、`TestControllerFrameRecoveryPreservesAuthorFailureAndRawHistory`、`TestControllerNavigationRealMovementStillPublishes` |
| nativehost | 现 `TestNativeUITitleKeepsToolStateAndFailures`、`TestNativeUIBrushAndSuspensionRemainVisible` |

新 renderer 用例从冻结的固定状态核全部值相同，只有 Unsupported 在窄读中省略；修改返回 Receipt／FrameError／完整 Unsupported 不得污染 renderer 或另一快照，并覆盖正在更新／关闭时的并发查询。新 app 用例覆盖空准备、缺 Blight、当前环境、loading、显示切换的同资格值，不用改 renderer／prepared 的私有状态取得断言资格。上述 12 主由 B 按精确 `-run` 分包执行 CPU 与 race，各一遍；不匹配 GPU 测试、不扩大历史矩阵。失败收齐后定位修复，只复验直接受影响集合，原失败保留。

### 最小性能测量

1. 仅新增 `BenchmarkR86akStatusSnapshot` 和 `BenchmarkR86akTerrainMenuState` 两个父入口，各用一份固定 CPU 输入作旧／新读取参考对照，`-benchmem -benchtime=300ms -count=3 -run=^$`。状态夹具固定诊断目录规模并明示该规模，不从它外推真实总收益；不新建 worker／竞争框架，不为复用仅接受 `*testing.T` 的旧大夹具做泛化改造。
2. 根已有 `tmp/r86ai-parallel-perf-20261103/edit-bench-before-r0*`：source `11fec17`、形成时两维护 dirty 与原 `nul`，现 `BenchmarkResidentEdit`／`BenchmarkKKWEContinuousHeight` 两父八项各三次 300ms，exit0。保原来源；必要的 after 同范围比较只承局部 CPU 编辑链，不冒完整渲染编辑验收。
3. UI 与真实编辑的竞争由根复用既有 HTTP 驱动，在正常 owner 刷新中做一组局部编辑→Undo，必要时 Redo；分别记录命令到作者接纳、到同身份完成新帧的时延和状态，Save0。它与上两项共同核编辑保护，不把人工短锁或平均 ns/op 冒真实尾延迟。
4. 根在既有四阶段自然测量入口上评估集成后的累计分配与内存，保自然 GC、不调 GOGC／MemoryLimit；按实际构建和工作区记录，对照采样口径一致。加载时间、稳态与编辑时延分开陈述；不把 alloc_space 减少直接称为 live heap／PrivateBytes／GPU 内存减少。信号接近已有波动时只做有原因的定向复验。
5. 源码无渲染正文改动，不单建 GPU 大矩阵或普通 FPS 比较。根对既有代表视角核一次实际新帧／必要聚焦实图，保持每帧相机及错误、旧回执不能冒新身份；这只承本轮影响，不宣称 V3 全覆盖或完整原生视觉已完成。

### 工具、目录与临时预算

工具只从主树 `tmp/r77-attachments-20261031/root/environment-r0/tools.json` 和 `tmp/r86j-remove-512m-20261102/environment.json` 发现，继承 `TEST_TELEMETRY_DIR` 与项目 off 环境。Go／gofmt 的实际 telemetry 以根当次 go env 为准，不能仅凭环境变量宣称隔离。

根已提供本工作树 ignored `tmp/perf-env/local.mod`／`local.sum`，仅将 Kaiju replace 到主树只读 pin，来源在 `tmp/perf-env/environment.json`。审定后所有 Go argv 使用 `-modfile=tmp/perf-env/local.mod`，不初始化空 gitlink 或修改依赖。工具／日志只放本工作树 `tmp/r86ak-frame-alloc/`，上限 64MiB，不复制已有 profile；build work／测试 EXE／对象只使用根分配的主树 `bin/0.17.52/verification/r86ak-frame-alloc-*` 唯一新槽。B 只运行已授权的定向正确性集合，不自行 bench、启动产品或清理；根负责性能／真实集成运行、合并及有范围的收口。

## 6. 三份用户参考的采纳范围

- `E:/_Project/war3/war3dll/work68_render_resource_execution/docs/` 的共享／池化／流式思想只作候选背景；其静态估算、原生帧预算和因果归纳不能换算成当前 V3 收益。本轮不扩资源池或游戏模拟。
- 主树 `tmp/V3-PERF-MEM-LOAD-OPTIMIZATION-PLAN-20261103.md` 的 F03／F07／E03–E06 支持按真实所有权缩小重复工作、保强身份及编辑锁边界；本文只接本轮已有 alloc 和当前调用链已证部分，不据总候选表授其它实现。
- `E:/_Project/war3/war3dll/work72_v3_render_asset_audit/docs/` 的错误／恢复／lease 风险只约束本轮不能弱化现门，不把旧行号问题自动扩为本批修复，也不以审计文字代替当前源审或验收。

## 7. 审定前检查点

当前仅完成规则、来源原件与上述调用链的只读核对及本文编写。灯光／相机分配保留为 FW 后备；V3 五源方案、两夹具和集中验证仍待根审定，未实施、未运行、无收益结论。

### 2026-11-03：审定后的实现检查点

根审定 `c69f26d` 后，B 已在本工作树完成五源与两直接夹具：Status／FrameStatus 共用锁内值快照与回执／错误 clone；只省窄读 Unsupported；原逐帧／20ms 查询保持位置。菜单在每次 refresh 读取本次两标量或到期的单次完整 State，标题／错误仍按原 200ms 路径。未改完整 State／StateForRead、HTTP／MCP、渲染正文、作者事务或 FW。

已执行七文件 gofmt 与 diff／白名单核对；本实现检查点尚未运行 CPU／race，未运行 bench、产品、GPU、HTTP 或保存。B 下一步只执行上列 12 主 CPU／race，根负责性能与真实集成，不能将本检查点记为优化验收完成。

两个 bench 父入口已随直接夹具实现，随包编译，不由 B 执行。`BenchmarkR86akStatusSnapshot` 固定 256 项诊断、非空 Receipt／FrameError，对照完整／逐帧状态；`BenchmarkR86akTerrainMenuState` 固定 16 地表项／256 项 app 诊断，对照完整 State 取菜单／两标量，不含 Doc／Manifest／renderer。它们只衡量相应 CPU 读取路径，不能按固定规模外推实际总收益或编辑竞争。

本轮 ignored 环境入口为 `tmp/r86ak-frame-alloc/enter-env.ps1`，正确性 build work 唯一新槽为主树 `bin/0.17.52/verification/r86ak-frame-alloc-correctness-r0/go-work`。`go-env-r0.json` 记录实际 telemetry 为 off，目录与继承 TEST_TELEMETRY_DIR 一致；GOENV 环境设 off、实际 go env 输出空字符串，GOWORK／GOPROXY／GOSUMDB 为 off，GOTOOLCHAIN 为 local，Windows／amd64／v1，GOGC／GOMEMLIMIT 空字符串，未调 GC。local.mod 仍引用根提供的只读依赖 pin，未改依赖或初始化 gitlink。

### 2026-11-03：B 定向正确性结果

实际测试源码为实现提交 `d1a8a5fa885b471b4bb160e322403b33b5d871e1`，分支 `codex/r86ak-frame-alloc`，原执行工作树为 `E:/_Project/war3/model/terrain-studio-kaiju-v3/tmp/wt/r86ak-frame-alloc`；六次执行时 docs／internal 跟踪改动为空。结果维护提交只追加本文，不替换实际测试来源。期间遵守根性能 before 窗口停开 Go，根放行后才执行下列矩阵。

| 包 | CPU | race | 原件文件前缀 |
|---|---|---|---|
| render | 首次 3 主／4 子，exit0 | 首次 3 主／4 子，exit0 | `cpu-render-r0`／`race-render-r0` |
| app | 首次 7 主／38 子，exit0 | 首次 7 主／38 子，exit0 | `cpu-app-r0`／`race-app-r0` |
| nativehost | 首次 2 主／0 子，exit0 | 首次 2 主／0 子，exit0 | `cpu-nativehost-r0`／`race-nativehost-r0` |

合计 CPU 与 race 各 12 主／42 子、三包各一次，共六命令 exit0，零失败／修复／重跑。主测试名单严格为 §5 固定集合；新两夹具含冻结状态拥有性、真实 Apply／Close 期间窄查询、菜单资格与同锁环境发布的直接断言。旧 CPU／race 不是本轮全仓验收，未运行 GPU 大矩阵。

命令入口为 `run-correctness.ps1 -Mode cpu|race -Package render|app|nativehost`：实际 Go 参数为 `test -modfile=tmp/perf-env/local.mod -mod=readonly -p=1 -work -json -count=1 -timeout=180s -run <§5该包精确锚定表达式> [-race] ./internal/<包>`，逐次完整参数、提交、UTC 时间与退出码在各 `.json`，原始 Go JSON 流在同名 `.log`。两个 bench 父入口已随 app／render 测试包编译；没有 `-bench` 参数，B 未执行基准或把编译成功当性能收益。

最终保留原件按[精确归档清单](../tmp/r86ai-parallel-perf-20261103/lanes/r86ak/archive-list-r0.json)映射到主树 `tmp/r86ai-parallel-perf-20261103/lanes/r86ak/`，共 21 件、合计小于 1MiB；[汇总](../tmp/r86ai-parallel-perf-20261103/lanes/r86ak/correctness-summary-r0.json)保留原执行工作树与实际来源。清单只含两脚本、六组 log／json、Go 实际 env、完整本轮环境、结果汇总、清单自身及原 perf-env 三文件；不归档 process-temp、整个测试 scratch／缓存或 build work。原 `.json` 的绝对路径继续表示形成时执行位置，归档后由清单定位副本。根负责在合并前按清单实际复制，再清理本新工作树和唯一正确性产物槽；B 未复制主树、删除文件或执行清理。

未运行／待根统一：两 snapshot 基准、集成后的加载与自然分配／内存比较、真实 HTTP 局部编辑与 Undo／必要 Redo、同身份新帧与必要聚焦实图。B 未启动产品、未运行 HTTP／GPU／普通 FPS／SaveAs／保存冷开，原图 Save0。当前只完成本批实现与定向正确性，视觉、编辑集成和实际性能收益仍待根验收；FW 灯光／相机后备未动。
