# V3 当前协议与证据

R16／0.17.0 当前已实施待验，复用 REST／MCP 同队列，无新增 tick／seed／flags／路径授信或 RIBB 写动作。Effects.Ribbon 是有界逻辑 Digest／ClockDigest／Runtime／Owned，Render.Ribbon 为准备计数；实际完成与 PNG 新增 RibbonSampleHash／ribbonSampleHash，必须来自匹配 flight，不以最新 CPU 摘要替代。ReadPlayback 对含 Ribbon 模型返回最近已接纳 controller 小值，visual 来源与 presented sample 另域。当前目标与计划已停止，全部子代理退休；恢复条件见[停工交接](HANDOFF-2026-10-26-R16.md)。

首实现提交 `6f0da4d2772c2c69b22be20869a9413f49634c84` 的[五包类型编译 r2](../tmp/r16-20261026/root-coordination/typecheck-r2/summary.json)已过；根 [CPU r0](../tmp/r16-20261026/root-coordination/cpu-r0/summary.json)和 [race r0](../tmp/r16-20261026/root-coordination/race-r0/summary.json)随后实际执行，各 89 主过／9 主失败、123 子过／4 子失败、0 skip，均 exit 1，未报告 DATA RACE。九主按 A1＋B2＋C6（app2＋sceneimport4）分工；当前目标和计划已停止，全部 owner 退休，维修字节尚未集中复验。用户明确恢复后仅用 GPT-6.1 Sol/max，以[停工交接](HANDOFF-2026-10-26-R16.md)为准。

[GPU 独立生成 r0](../tmp/r16-20261026/root-coordination/gpu-input-generation-r0/summary.json)因投影函数被路径变量遮蔽失败，[HTTP 独立生成 r0](../tmp/r16-20261026/root-coordination/http-input-generation-r0/summary.json)因真实 MPQ member 路径读取不一致失败。原空目录和五个部分源保留，完整输入／gold 尚未生成冻结；0.17 产品 EXE、唯一 GPU、HTTP/MCP、Save 和同 EXE 新 PID 尚未执行。维修和集中验收随第二检查点保存，不因人员切换单独提交。

A [峰值修复说明](../tmp/r16-20261026/a-frozen-peak-repair-r1/repair-notes-r0.md)记录 `QuoteUpdate` 按最大 pose 次数 0／1／至少 2，分别预扣同时存活的新 header／pose 正文 1／0、2／1、2／2，另含旧 publication 和未增加的原 512B 元数据裕量。尺寸与报价组合使用 checked 加乘，第三次以后不累计历史正文；只在原两文件和既定预算主内窄修，已随首个“计划＋完整实现”检查点保存。实际合同结果按上列 CPU/race 原记录分项读取，不能由其中局部通过推导 R16 完成。

[A 独立输入与审计 r1](../tmp/r16-20261026/a-http-fixture-r1/README.md)负责普通作者、完整 7B／WPM／特殊尾与全成员的生成和审计修复；现行 [C HTTP 驱动 r1 说明](../tmp/r16-20261026/c-http-acceptance-r1/README.md)及[执行脚本](../tmp/r16-20261026/c-http-acceptance-r1/run.py)核投影、REST／MCP memo、新帧、pause／resume、暖恢复、唯一保存、同进程换 Doc 与同 EXE 新 PID 冷开，独立审计调用已补齐 `--project`，旧 r0 原件保留。计划主七图＋冷开一图尚未执行；受控 Vulkan 五图另域。原机 D3D、正常 Close、device-loss、heap／driver 峰值不由这些计划或静态检查证明。
2026-10-26 更新；最新已验为[0.16.0](ACCEPTANCE-0.16.0.md)：R15受支持category-C完整HTTP/MCP作者、全部直接派生/原序历史/恢复/canonical尾保存与新PID通过。原报告、旧失败和封存输入保持，当前协议以源码和本文为入口。

0.15及以前的分批验证和限制保各版原报告，不以R15结果追改。完整War3/KKWE目标仍未完成；原生事实、V3兼容裁决、合同、实际GPU、真实客户端图像和独立保存审计分层。

R15结果以[根最终汇总](../tmp/r15-20261026/root-coordination/acceptance-r4-final/summary.json)及[0.16.0验收报告](ACCEPTANCE-0.16.0.md)为准：十包CPU/race各91主（26新＋65直接旧）/118子、0skip，唯一受控Vulkan六copy＋一次实际旧无图包/十控点通过且六图已看。真实客户端main八phase五图、新PID一图、off六phase两图全部通过，根逐张看过八图；唯一Save与完整独立审计通过。r4只修独立引用/助手和维护，沿用未变产品源的r3 CPU/race/GPU与同一EXE，不虚构重跑。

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

R15当前MCP有八工具：`v3_state`、`v3_cliff_choices`、`v3_terrain_read`、`v3_command`、`v3_job`、`v3_terrain_choices`、`v3_special_read`、`v3_special_choices`，真实P00已核发现与双读。声明和REST命令共用严格解码，见[mcp.go](../internal/observe/mcp.go)、[routes.go](../internal/observe/routes.go)。当前没有独立REST cliff-choices路由，不能从MCP名称推造端点。

已验BrushTool为raise/lower/plateau/smooth/noise/texture/blight/cliff/ramp/deep/shallow；noise无强度/seed，deep/shallow只接受Water{CliffID}四数值字节，Size/Shape/RulesID复用。R15以special.edit提供有序Steps，不混普通Edit/Brush，完整受支持HTTP/MCP/保存冷开已过。任意水位/WaterID无入口，公网不上传rules、MaterialGrant、模型或资源授予能力；既有Size1..8、circle/square、cliff0..4及Ramp严格正文保持。

## R15当前协议与保存裁决（受支持闭环已验）

原证、确切字段及owner见[正式计划](R15-SPECIAL-AUTHOR-PLAN.md)、[A API r1](../tmp/r15-20261026/a-interface-r1/api-r1.md)、[C运行合同](../tmp/r15-20261026/c-audit-r1/runtime-api-contract-r1.md)。`special.edit`的Special载1..256个有序Steps，每步恰一个Place/Remove/Reset，FourCC恰4数值bytes，World恰2有限数；完整presence/重复字段/未知字段严格校验。C按原序进唯一worker，A按现CAS/memo优先级执行；无公网grant/路径/seed/raw+4，旧普通Edit/Brush不混装。

Place走真实热准入，拒绝/None未append是Noop、不flip；Reset为delete+hot1 place的V3原子组合，显式TargetTypeID/World，目标失败整笔回滚。公有Handle只指当前origin首runtime，非首明确拒绝；内部冲突/层清退/历史仍origin首匹配+swap-last。普通B类桥与特殊尾分域，无普通Angle/Scale/Z；不从模型名猜方向，不新增SurfaceQuery或GUI编辑验收。

固定资源集为旧冷实际所需与全部可作者C候选并集；热category/C登记不反加冷尾，unused坏候选typed不可用而不破坏合法旧图。纯cold admission探测不写coverage/不产Definition/不I/O/CRT，最终同一不可变输入独立复核后唯一CompileCold。真实Native ramp mask0x02、coverage mask0x08与dirty WORD0x8000分开；空cold无真实clear不造Known0，后继Build才按原序建退水/shore/PRE2，不能每Step抢构造。

首次真正特殊结构接纳后sticky canonical写5F39E0当前runtime序/count/type/+4/XY，inactive不写回；未触结构仍保原尾。latch不Undo，失败/CAS/prepare/memo不flip；Doc effectiveTailKey与savedTailKey决定特殊Dirty，Save成功才推进saved/SavedRevision。Definition.AuthorKey和B SpecialAuthorKey仅runtime canonical SHA，PreserveRaw时Doc有效尾仍原tail，三键不得混名；纯规范化可持久变版而B键未变。该V3裁决已由[完整独立审计](../tmp/r15-20261026/root-coordination/audit-save-main-r4/audit-r0.json)和新PID核对。

GET `/v1/special`、`/v1/special/choices`与MCP `v3_special_read`、`v3_special_choices`已接入并通过直接CPU/race及真实P00；分页显式绑docId/expectedRevision/expectedTerrainOrder/offset/limit。旧Snapshot.Special保冷事实，当前列表与冷来源不混。普通桥top/完整GUI射线/全图offset仍为后续模块。

只对外`/v1/state`和MCP `v3_state`经optional `StateForRead()`捕获最近8个不同真实Doc/revision/order小值头；内部/GUI `State()`纯读，不挤占窗口。ExpectedOrder仍显式：过去正Order必须确实发出且当前revision、RequiredAuthorOrder、runtime/U/canonical、Native.AuthorKey、coverage和Persistence仍等价，返回捕获Info及`ReadFrozen=true`，不冒当前normal根；0仅实时0、未来/未发/驱逐头拒绝。同revision真实Noop作者也使旧头失效，memo没有新作者事件。正常M/Tick/LastUse继续，不加endpoint/epoch、不借RenderOrder、不pin大根。

### R15独立Redo参考纠错

[原序Redo原窗](../tmp/r15-20261026/a-readonly-redo-r0/facts-r0.md)，SHA256 `9b94f38159900ea802d1fbb8b97e367283232c326923a985bcd9d8b025fda909`，证明父group为AddN→PointChild→DeleteA→DeleteB，Undo逆、Redo正，608240重加hot0且删除只按origin首匹配。因此Place[C,N]→Undo[C,A,B]→Redo[C,B]。YCx2多覆盖pathing x24..27/y16..23的32格：无special为64，B透明足迹覆盖后为0。旧r2助手错误参考和失败保留；r3在真实HTTP-r4严格核独立RedoPlace完整7B/WPM/runtime/整尾，再显式Place N2回[C,N2]继续跨TypeID Reset及全部后续，现已通过，不改产品迎合旧gold。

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

## R14同体作者与运行边界

0.15由原三缓存和水→ensure→扩展plateau→cliff形成单外层revision、连续TerrainOrder span；受信Origin和HistorySource授实际水字/旗写位，readonly WaterInfo不授写。首笔真实Noop如有运行事件仍带Plan/Order与新帧目标；CommandID memo保持Replayed空delta/Terrain=nil，不再推进序号、CRT或ensure。

WaterResources是潜在资源，Water只表示Created；干图预冷不构造实例/不抽CRT，首ensure激活，暖Undo全干保持类型/phase。Cliff完整N首匹配、真miss append及低4投影保留，头采用明确V3 sticky-prefix；未知原外层头Undo不冒等效。NativePointView保28B/known/source/packed身份，原盘保护不授运行未知，实际Before/派生/保存所需未知明确拒绝，不按点数一刀切拒整图。冷normal0与真实维护normal1为不同完整Native根，旧CP不回填最新normal。

[真实dispatcher窄证](../tmp/r14-20261025/c-native-facts/shore-dispatch-r0.md)限定Build/Water/Shore触发岸浪，Height无伪调用；三作者内部不建shore。只读ShoreMaintenance最多256小值，含Order/ActionOrdinal/Kind/Chunk/Created/Cells及截断标志，仅真实逻辑接纳后发布，不提供seed或可写控制。独立首笔候选和第二笔完整7B分别在提交前冻结；第二笔共享流以实际维护输入推算，不冒独立整调度oracle。

[独立工具r3](../tmp/r14-20261025/c-acceptance-fixture-r3/README.md)、[main/off助手r3](../tmp/r14-20261025/c-http-acceptance-r3/README.md)及[冷开助手r4](../tmp/r14-20261025/c-http-acceptance-r4/README.md)共同闭合R14。r0的CLgr前提失败、r1未知尾P00拒绝、r2真实Upper/PN缺陷和r3冷开助手wx重名均保原件。r2首Lower作者8已Apply，失败在后续维护；r3冷开亦已真实Open而未完成当时验收。修原语义和助手命名后集中复验通过，C桥接严门保持。

[50A3B0来源及失败分层](../tmp/r14-20261025/c-repair-r5/display-getter-facts-r0.md)明确Upper已知空/首byte`_`递归Ground；Ground同空返回零，只有字面NOTH是Nothing，零ID55EDC0返回−1且不append/取纹理。资源与独立期望均保Raw/Effective/回退字段，修正旧`_`等同NOTH的错误；不改B真实F消费。新r3仍按原Primary预推两头/全部7B及81词，保512B MPQ前缀与其它成员，不用got补期望。动态启动窗/候选/作者/审计均tmp，静态地图/oracle/模型及PNG/SaveAs为新bin；未知W3E布局未获编辑支持。

## 有界预算

请求1MiB、JSON2MiB、并发8、连接32、分页256；Add/Remove/Update各128，HeightEdits64，地形点/Pathing格各4096。播放列表另有自己的页/对象限额，准确值以 [Limits](../internal/observe/types.go) 为准。

renderer capture最多4 pending/8保留/会话4096 ID；观察 capture最多8、单图32MiB/总像素128MiB、PNG40MiB、编码并发2。PNG只写 `bin/` 新路径，终态释放上游像素，DELETE释放服务正文；超限明确拒绝。作者完整事务不因公开小delta上限被截断，响应超过256项以 DeltaTruncated表达。

## 历史R14验收来源

R14有效72唯一主＝26新＋46直接旧；CPU/race本轮各64主/98子通过、0 skip，沿8个未变纯核原记录，不冒最终72主整体重跑或全仓验证。[唯一Vulkan](../tmp/verification/r14-water-gpu-r1/summary.json)为5copy＋1实际旧无图包/3内部控点，五张受控恒色图根已看；真实客户端main5＋冷开1＋off2共8图另由根查看。

main与独立off各有两次事前随机冻结，15Lower的raw地高解码值分别−64/−97.5（不含cliff层/水型偏移），完整7B不mask。Save恰1，逻辑WrittenMembers与独立ByteChangedMembers均W3E/WPM；[独立审计](../tmp/r14-20261025/independent-save-r3/audit.json)核完整两头/289×7B/4096格、512B前缀和其它成员。[0.15报告](ACCEPTANCE-0.15.0.md)绑定实际EXE与2064编译选源、685产品指纹和159旧原件保护，不用第二提交未来hash替代构建来源。

成功main/off/cold为PID202896/175556/185032；cold创建FILETIME为134374271184923705，与失败尝试虽数值PID相同，创建时间/session不同。所有测试进程按完整身份受控Stop，不列正常GUI关闭/析构或掉卡验收；冷phase/拓扑不要求暖PNG字节相同，实际看图和新帧票据分开。

证据分为原生源码/字节、独立离线参考、产品 CPU/race、真实 GPU、HTTP/MCP 作者/新帧/PNG、保存逻辑写集、独立字节审计和同 EXE 新 PID 冷开。任何一层都不替代其余层；原生整帧等效还需要匹配目标二进制/后端/资源/输入的真实对照。

前版历史误拒、fixture39点前提及Noise等身份/写集差异保原始来源，见[0.14报告](ACCEPTANCE-0.14.0.md)、[0.13报告](ACCEPTANCE-0.13.0.md)与[阶段索引](CONSTRUCTION-PLAN.md)。本次维护不重跑功能，历史失败不反写，旧“当前待验”不嵌套为现状。


R15实施细化：每Place单独保原登记层级和+B清理；纯special无即时5804E0/WPM/FX调用。结构接纳时物化新Definition/最终Native当前selector并置PathingTouched属于V3缓存/保存策略，后继实际8000 Build仍按原序。ramp前向只清，受信原28B历史由AllowsRampChange逐点允许恢复，不能借History放shadow/水。当前[独立工具r3](../tmp/r15-20261026/c-acceptance-fixture-r3/README.md)与[HTTP助手r3](../tmp/r15-20261026/c-http-acceptance-r3/README.md)已由根类型/生成/冻结并执行通过；其README形成时“尚未运行”不作为现验收状态，实际结果见[最终汇总](../tmp/r15-20261026/root-coordination/acceptance-r4-final/summary.json)。
