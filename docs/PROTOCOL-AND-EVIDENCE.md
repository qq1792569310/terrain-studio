# V3 当前协议与证据

2026-10-26 更新；最新已验为[0.14.0](ACCEPTANCE-0.14.0.md)。[R13岸浪及必要PRE2](R13-SHORE-PRE2-PLAN.md)、既有五height水域/profile、HTTP/MCP新帧、历史/暖恢复、唯一保存和新PID冷开在受支持域内通过。原计划与验收报告保历史原件，当前协议以源码和本文为入口。

R13有效CPU/race各96唯一主分源合并，唯一真实GPU保原r1输入来源；最终HTTP以新fixture-r2/HTTP-r3闭合。[R14／0.15](R14-WATER-AUTHOR-PLAN.md)已实现深浅水、普通cliff水尾、首水、Cliff头与Native已证域，源码/助手静态交付但功能尚待根集中验收；完整War3/KKWE目标未完成。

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

已验 BrushTool 为 raise/lower/plateau/smooth/noise/texture/blight/cliff/ramp；noise沿同一高度DTO且忽略Shift，不提供强度或seed。0.15候选增加deep/shallow，唯一Water正文为CliffID四字节并与Texture/Cliff/Ramp互斥，Size/Shape/RulesID复用；任意水位、WaterID和special新作者仍无入口。普通笔刷 Size=1..8、Shape=circle/square；cliff 操作0..4。Ramp 独立使用 native 或 composite 正文，不接受 Size/Shape/Texture/Cliff 混入；composite 显式选择 keep/ground/blight/nothing/unnothing，ground 必须给非保留四字 GroundID 和 variation。公网不上传规则、MaterialGrant、模型或资源来授予能力。

## 命令与完成语义

R13 Open可省略`EditorProfileID`采用`kkwe-water-limits-on`，或显式选on/off；非Open出现该字段（含空/null）拒绝，未知ID不进入作者队列。State只读ID/值/来源，Brush不上传Enforce bool。raw `edit.Height`继续限制干陆/完整局部halo，五原height笔刷才进入135水约束；memo/CAS/Noop仍先由Document处理。

`Camera.FOV`沿既有接口使用弧度；独立fixture的48度声明由[r3助手](../tmp/r13-20261025/c-http-acceptance-r3/README.md)在请求处转换，旧冻结输入不改。scheduled历史维护计划不能仅按`Kind=Topology`判成cliff；本次修复以Document封存的原始`HistorySource`和真实7B资格分类，仅HeightMaterial来源获既有水高度消费者资格，RawHeight/Topology/Ramp/Unknown不获该例外。完整资源与实际所需岸浪族仍须准备，历史不重算作者。

commands/captures POST精确为202，PNG POST落盘为201，DELETE capture为204，成功GET为200。R13助手保持这些路由状态码，不接受任意2xx。

- `CommandID` 由 app 的 `ID` 传入作者 Meta；最近1024成功/Noop命令先做幂等 memo 再 CAS。同 ID 同请求可返回 Replayed，有限 delta 为空，不重投 renderer；同 ID 不同请求冲突。外部不能因旧 ExpectedRevision 一律提前否决合法 memo。
- Begin 仅固定手势；Stamp 携 StrokeID 与连续 Sequence，即时发布有限变化；一手势一个外层历史，取消结束但保已提交可 Undo。这是 V3 策略，不冒 KKWE 外层 Ctrl+Z 树已完整实测。
- 入口格式/未知或重复字段/非法分支同步拒绝；未来或旧 CAS 等执行态冲突可能先返回202，再由原 Job failed 表达。调用方须读取终态，不能把同步 HTTP 状态当全部作者结果。
- Noop、纯作者表变化、作者变化与仅 Maintenance 分别表达；作者 revision、运行 Order、Scope/Coverage 和呈现身份不能混用。合法 append 可只改表而无点历史；Undo 不自动收缩 sticky palette。
- 作者已提交而 Apply/绘制失败时保作者及错误；旧图不标新 revision。未独立呈现的中间目标可为 superseded，不伪造成功帧。恢复不重发作者命令。
- Save 在后台执行，活动手势/忙状态明确拒绝；失败不标 saved。实际写集来自 SaveReceipt，离线字节相等不能反推运行时逻辑未写入。

## 帧与运行态

有效呈现必须核 DocID、作者 revision、Scene/Token/View/ViewEpoch、CameraRevision、EnvironmentRevision、SimulationRevision/SampleSerial，以及匹配的真实 completion＋present。模型、水、崖坡、荒芜和地形派生摘要分别绑定实际采样；冷 Prepared 来源摘要不代替热 Applied 内容。

R13新增实际完成包`PRE2SampleHash`，PNG JSON的`pre2SampleHash`与`X-V3-PRE2-Sample-Hash`必须匹配同一Receipt。State的Effects/SystemDigest是逻辑系统身份，不能冒完成图；动态Undo/Redo和冷开核拓扑、合法phase与新票据，不要求历史PNG字节或随机世代相同。

固定VIEW法线经相机正交转置到Unit light域是V3光照桥，原Gx传输尚未完整闭证。合法零时长段保NaN sample/quad/hash后由shader安全裁非有限primitive；RuntimeSourceKey缓存归一与最后Doc资源owner释放也属明确V3策略，原缓存Doc卸载精确门仍未闭。这些均不由当前GPU通过推出原D3D逐像素等效。

场景暂停冻模型和水；模型倍率/seek不重置水相位。作者、运行时钟、显示环境、相机和 viewport 分开识别。最小化/恢复/resize保原作者与作业，不把旧相机、旧尺寸或旧 sample 图标为新结果。

Job/Receipt 的 UTC 时刻用于定位，不是公开单调 duration。端到端耗时可由外部 Stopwatch 测量，须说明 HTTP/轮询和 PNG 范围；inclusive CPU 项与独立 GPU 时间不相加。故障分类见 [frame_errors.go](../internal/app/frame_errors.go)，真实新帧可解除当前已恢复提示，原始 renderer 历史记录保持。

## R14实现与待验交界

0.15候选由原三缓存和水→ensure→扩展plateau→cliff形成单外层revision、连续既有TerrainOrder span；受信Origin和HistorySource授予实际水字/旗写位，readonly WaterInfo不授写。首笔真实Noop若有运行事件仍带Plan/Order与新帧目标；CommandID memo仍Replayed空delta/Terrain=nil，不再推进序号、CRT或ensure。

WaterResources是潜在资源，Water只表示Created；干图预冷不构造实例/不抽CRT，首ensure激活，暖Undo全干保持类型/phase。Cliff完整N首匹配、真miss append及低4投影保留，头采用明确V3 sticky-prefix；未知原外层头Undo不冒等效。NativePointView保28B/known/source/packed身份，原盘保护不授运行未知，实际Before/派生/保存所需未知明确拒绝，不按点数一刀切拒整图。冷normal0与真实维护normal1为不同完整Native根，旧CP不回填最新normal。

[真实dispatcher窄证](../tmp/r14-20261025/c-native-facts/shore-dispatch-r0.md)限定Build/Water/Shore触发岸浪，Height无伪调用；三作者内部不建shore。只读ShoreMaintenance最多256小值，含Order/ActionOrdinal/Kind/Chunk/Created/Cells及截断标志，仅真实逻辑接纳后发布，不提供seed或可写控制。独立首笔候选和第二笔完整7B分别在提交前冻结；第二笔共享流以实际维护输入推算，不冒独立整调度oracle。

[独立工具](../tmp/r14-20261025/c-acceptance-fixture-r0/README.md)与[分段HTTP助手](../tmp/r14-20261025/c-http-acceptance-r0/README.md)已交付源码；动态启动窗/候选/作者/审计均tmp，静态地图/oracle/模型及PNG/SaveAs为新bin。当前没有0.15 CPU/race/GPU/HTTP/保存通过结论，仍须根首实现提交后集中执行直接集合。

## 有界预算

请求1MiB、JSON2MiB、并发8、连接32、分页256；Add/Remove/Update各128，HeightEdits64，地形点/Pathing格各4096。播放列表另有自己的页/对象限额，准确值以 [Limits](../internal/observe/types.go) 为准。

renderer capture最多4 pending/8保留/会话4096 ID；观察 capture最多8、单图32MiB/总像素128MiB、PNG40MiB、编码并发2。PNG只写 `bin/` 新路径，终态释放上游像素，DELETE释放服务正文；超限明确拒绝。作者完整事务不因公开小delta上限被截断，响应超过256项以 DeltaTruncated表达。

## 验收层次与最新事实

R13的[有效覆盖r2](../tmp/r13-20261025/root-coordination/cpu-race-effective-coverage-r2.json)为CPU/race每模式96唯一主、0 skip：前驱79加本次23中的新增17／替换6，23主各54子通过，未冒最后全套96重跑；[唯一Vulkan主](../tmp/verification/r13-pre2-gpu-r0/summary.json)实际执行通过，保r1独立输入来源。历史修复后真实HTTP P01通过，off旧输入亦有两PNG，中心on−64/off−97.25；不把计数或局部泡沫当完整岸线像素1:1证明。

[根最终汇总](../tmp/r13-20261025/root-coordination/final-acceptance-r0/rollup.json)核[r2产品](../tmp/r13-20261025/root-coordination/production-r2/build-result.json)与2046编译选源保持；新fixture-r2先独立生成/原图审计及冻结，最终main八阶段5PNG、冷开1PNG、off2PNG通过。独立扫描六个实际HTTP进程，Save恰1次；真实WrittenMembers和独立ByteChangedMembers均为W3E/WPM，完整289点/4096格、512B前缀及其它成员匹配，见[0.14报告](ACCEPTANCE-0.14.0.md)。

本版六个HTTP临时PID均受控Stop、exitCode=-1/crashBytes=0，未记正常GUI退出或宿主析构验收。42旧保护文件、14旧独立输入、8新输入与产品来源保持。暖恢复PNG与Redo实际相同；冷开核合法冷phase及拓扑，计数/hash不替代根实际看图或原机对照。

证据分为原生源码/字节、独立离线参考、产品 CPU/race、真实 GPU、HTTP/MCP 作者/新帧/PNG、保存逻辑写集、独立字节审计和同 EXE 新 PID 冷开。任何一层都不替代其余层；原生整帧等效还需要匹配目标二进制/后端/资源/输入的真实对照。

本版真实历史误拒及fixture39点前提修复均保原始失败；前版Noise等身份与写集差异见[0.13报告](ACCEPTANCE-0.13.0.md)及[阶段索引](CONSTRUCTION-PLAN.md)。本次维护不重跑功能，不把旧“当前待验”正文继续嵌套为现状。
