# V3 当前协议与证据

2026-10-25 更新；本轮已恢复，最新已验为[0.13.0](ACCEPTANCE-0.13.0.md)。[R12 Noise](R12-NOISE-EDITING-PLAN.md)在受支持域内完成HTTP/MCP作者、新帧、历史/恢复、唯一保存和新PID冷开闭环。原计划与验收报告保历史原件，当前协议以源码和本文为入口。

## 连接与身份

观察服务只监听 `127.0.0.1` 随机端口，协议标识为 `terrain-studio-kaiju-v3-observe/1`。独立 `tmp/` 会话连接文件包含 PID、进程创建 FILETIME/UTC、随机 session 和 Bearer；令牌不写日志、截图或 HTTP 回执，不共享 V2 连接槽。启动和限额定义见 [server.go](../internal/observe/server.go)、[types.go](../internal/observe/types.go)。

作者命令携 `ID`、`DocID`、`ExpectedRevision`、`Action` 及对应正文，经唯一 app worker 执行。Open 创建新 Doc；编辑、历史、保存与恢复双核文档和版本。State 的作者事实不等于 renderer 已完成，202 只表示异步 Job 已接纳。

## 当前入口

| 入口 | 用途 |
|---|---|
| GET `/v1/version`、`/v1/state` | 版本/进程能力、加载、作者、运行、资源与呈现状态；State 包在 `state` 字段 |
| GET `/v1/profiles`、`/v1/placements` | 有界已载资源目录与对象查询 |
| GET `/v1/terrain`、`/v1/pathing` | 同 Doc/revision 的有界矩形完整 7B 点或 pathing 正文 |
| GET `/v1/terrain-choices` | `ramp_entries`/`ramp_materials` 小页，绑定当前完整作者表和真实可达来源 |
| POST `/v1/commands`；GET `/v1/jobs/{id}` | Open、edit、brush.begin/stamp/end、undo、redo、save、recover、playback、terrain.view 及各 Job 终态 |
| POST `/v1/camera` | 实际相机代；没有原子相机 CAS 承诺 |
| GET `/v1/playback`、`/v1/model-sequences` | 有界运行体/动作查询 |
| POST `/v1/captures`；GET/DELETE `/v1/captures/{id}` | 显式截图请求、结果与释放 |
| GET/POST `/v1/captures/{id}/png` | PNG 读取/落盘，结果绑定完整新帧身份 |
| `/mcp` | Streamable HTTP MCP，协议版本 `2025-11-25` |

MCP 有六工具：`v3_state`、`v3_cliff_choices`、`v3_terrain_read`、`v3_command`、`v3_job`、`v3_terrain_choices`。工具声明和 REST 命令共用严格解码与验证，见 [mcp.go](../internal/observe/mcp.go)、[routes.go](../internal/observe/routes.go)、[brush.go](../internal/observe/brush.go)。当前没有独立 REST cliff-choices 路由；不能从 MCP 名称推造端点。

已验 BrushTool 为 raise/lower/plateau/smooth/noise/texture/blight/cliff/ramp；noise沿同一高度DTO且忽略Shift，不提供强度或seed。水和special作者工具仍未开放。普通笔刷 Size=1..8、Shape=circle/square；cliff 操作0..4。Ramp 独立使用 native 或 composite 正文，不接受 Size/Shape/Texture/Cliff 混入；composite 显式选择 keep/ground/blight/nothing/unnothing，ground 必须给非保留四字 GroundID 和 variation。公网不上传规则、MaterialGrant、模型或资源来授予能力。

## 命令与完成语义

- `CommandID` 由 app 的 `ID` 传入作者 Meta；最近1024成功/Noop命令先做幂等 memo 再 CAS。同 ID 同请求可返回 Replayed，有限 delta 为空，不重投 renderer；同 ID 不同请求冲突。外部不能因旧 ExpectedRevision 一律提前否决合法 memo。
- Begin 仅固定手势；Stamp 携 StrokeID 与连续 Sequence，即时发布有限变化；一手势一个外层历史，取消结束但保已提交可 Undo。这是 V3 策略，不冒 KKWE 外层 Ctrl+Z 树已完整实测。
- 入口格式/未知或重复字段/非法分支同步拒绝；未来或旧 CAS 等执行态冲突可能先返回202，再由原 Job failed 表达。调用方须读取终态，不能把同步 HTTP 状态当全部作者结果。
- Noop、纯作者表变化、作者变化与仅 Maintenance 分别表达；作者 revision、运行 Order、Scope/Coverage 和呈现身份不能混用。合法 append 可只改表而无点历史；Undo 不自动收缩 sticky palette。
- 作者已提交而 Apply/绘制失败时保作者及错误；旧图不标新 revision。未独立呈现的中间目标可为 superseded，不伪造成功帧。恢复不重发作者命令。
- Save 在后台执行，活动手势/忙状态明确拒绝；失败不标 saved。实际写集来自 SaveReceipt，离线字节相等不能反推运行时逻辑未写入。

## 帧与运行态

有效呈现必须核 DocID、作者 revision、Scene/Token/View/ViewEpoch、CameraRevision、EnvironmentRevision、SimulationRevision/SampleSerial，以及匹配的真实 completion＋present。模型、水、崖坡、荒芜和地形派生摘要分别绑定实际采样；冷 Prepared 来源摘要不代替热 Applied 内容。

场景暂停冻模型和水；模型倍率/seek不重置水相位。作者、运行时钟、显示环境、相机和 viewport 分开识别。最小化/恢复/resize保原作者与作业，不把旧相机、旧尺寸或旧 sample 图标为新结果。

Job/Receipt 的 UTC 时刻用于定位，不是公开单调 duration。端到端耗时可由外部 Stopwatch 测量，须说明 HTTP/轮询和 PNG 范围；inclusive CPU 项与独立 GPU 时间不相加。故障分类见 [frame_errors.go](../internal/app/frame_errors.go)，真实新帧可解除当前已恢复提示，原始 renderer 历史记录保持。

## 有界预算

请求1MiB、JSON2MiB、并发8、连接32、分页256；Add/Remove/Update各128，HeightEdits64，地形点/Pathing格各4096。播放列表另有自己的页/对象限额，准确值以 [Limits](../internal/observe/types.go) 为准。

renderer capture最多4 pending/8保留/会话4096 ID；观察 capture最多8、单图32MiB/总像素128MiB、PNG40MiB、编码并发2。PNG只写 `bin/` 新路径，终态释放上游像素，DELETE释放服务正文；超限明确拒绝。作者完整事务不因公开小delta上限被截断，响应超过256项以 DeltaTruncated表达。

## 验收层次与最新事实

R12的[根最终汇总](../tmp/r12-20261025/root-coordination/final-concentrated-results-r0.json)和[逐名覆盖](../tmp/r12-20261025/root-coordination/cpu-race-final-coverage-r0.json)闭合CPU/race每模式32主99子、四包全过，race无DATA RACE；按23首轮＋8 render-r1＋1 receiver-r2实际来源组合，不冒最后源码全32重跑。实际产品绑定基线HEAD加工作树2019项编译输入，测试/助手修复未改生产或重建EXE/工具。

[唯一GPU](../tmp/verification/r12-noise-gpu-r0/summary.json)实际执行并通过5copy＋1nocapture/8控制点，RGB±2、alpha严格，独立输入事前冻结。HTTP/MCP完成8阶段/6PNG、真实begin REST/stamp MCP/end REST、重放/CAS、历史/恢复和新票据；唯一Save后独立审计及同EXE新PID新Doc冷开通过。SaveReceipt为WrittenMembers=W3E/WPM、PathingTouched=true，独立ByteChangedMembers只有W3E，原4112B WPM保持；不能用内容不变否认逻辑写入。

证据分为原生源码/字节、独立离线参考、产品 CPU/race、真实 GPU、HTTP/MCP 作者/新帧/PNG、保存逻辑写集、独立字节审计和同 EXE 新 PID 冷开。任何一层都不替代其余层；原生整帧等效还需要匹配目标二进制/后端/资源/输入的真实对照。

本版身份、图像、写集及失败关闭依据见[0.13报告](ACCEPTANCE-0.13.0.md)。r0助手拒绝正确的PNG POST 201，已有真实F00但尚未发Noise/Save；原失败保留，r1仅精确修状态码后用新PID/新输出完成。历次测试/助手失败和分源沿用均按报告保留，本轮文档维护不重跑功能。历史入口见[阶段索引](CONSTRUCTION-PLAN.md)，旧暂停/待验文字不作为当前工作状态。
