# 0.11.0／R10 限定模块验收报告

2026-10-24，根判定本批**原完整 CliffIDs 内普通干陆层级五算子，以及 HTTP/MCP 编辑、局部派生、真实新帧、历史、恢复和保存冷开闭环通过**。五算子为降低两层、降低一层、匹配层级、升高一层、升高两层；它们的作者合同与集中选择器闭合，真实产品窗口另执行升降、重复同点、Undo/Redo、恢复、唯一保存及冷开流程。完整 V3 仍未完成，零售客户端逐帧 1:1 仍为目标。

执行与裁决属于根，依据[七文档维护授权及验收裁决](../tmp/r10-20261024/root-coordination/acceptance-document-authorization-r0.md)。固定新 A `/root/v3_math_next_sol`、B `/root/v3_render_next_sol`、C `/root/v3_integration_next_sol` 均为 GPT-6.1 Sol/max；继续固定复用，不派生、不退役、不唤醒旧池。C 本次只维护七文档，执行文本、链接、原像和长度 SHA 静态核，未重跑 Go、构建、产品、API、GPU、GUI、地图工具或 Git。

## 1. 实际来源与产品身份

[R10 正式计划](R10-CLIFF-EDITING-PLAN.md)提交为 `d24941c6b844065be19e36a6e39aec5e122c9abb`。[最终修复范围 r5](../tmp/r10-20261024/root-coordination/scope-repair-r5.json)为 A35／B15／C28 共 78 路径；CPU/race 各 180 主、9 包，40 新＋140 直接旧，A89／B30／C61。增加的 B 旧合同是 `internal/render/terrain_derived_test.go`，不是恢复已取消的 GUI 集合。原工具七路径独立保留。

三模块开发提交为 A `5a13ccaa825c08d5c0ae16c04cf77b82eae097ad`、B `406e1b633eb8675005635daaca7e55e3f403f079`、C `349fc1885e5d1cd9c65f0b0f7f5727e2b74cc7eb`；首轮集中来源为 `98fd5204d82fc297744f036f4281f536def99282`。修复提交分别为 A `136c208437872d063e2f5aaca14e012561ca4e8a`、B `bc33e539af85aa9141346eefaabe21fe2056e3ee`、**C `018ff191b16c83bffd762c4c3f1eec6bcf424598`**。维护后的实际复验及 EXE 来源为 **`480aab6dd36c49d68212f1d37f84561e41b113a2`**。该维护提交正文误写的“Cff”是根的记录文字错误，不能当 C 提交身份；历史不改写。

以下为本次直接核长度与 SHA256 的权威原件。

| 原件 | 字节 | SHA256 |
| --- | ---: | --- |
| [集中 CPU/race、GPU 与产品汇总](../tmp/acceptance-0.11.0/concentrated-final-r1.json) | 719997 | `99749a679fe6bfeaf013d2c56cbc20c0387d41d5a0d2f78d977e7ebf4343ff2c` |
| [真实 HTTP/MCP、帧、保存与重开汇总](../tmp/acceptance-0.11.0/window-summary-r1.json) | 85575 | `8e44a1f6e37f48aa028ab68d0e8aad80e5c3b8b4fd909bffe584f5ea9173fbd9` |
| [独立保存副本审计](../bin/0.11.0/acceptance/audit-save-r1.json) | 52079 | `10fe4723f612436e34f162bb3780b2a5d56f62e19a6e5c22e8963058d6243d2b` |
| [原件及旧候选保护复核](../tmp/r10-20261024/root-coordination/protected-after-acceptance-r1.json) | 503 | `72877f45331ab04efdd9ac0540824f77b26f725af066fd4658150d9b6f39d54a` |

实际产品为 [0.11.0 EXE](../bin/0.11.0/480aab6dd36c49d68212f1d37f84561e41b113a2/r10-production-r1/terrain-studio-kaiju-v3-0.11.0.exe)，17883136B，SHA256 `65dac609cf1999ac4414961d8e66438e83ead3bcd14596f9cc2b74cdb7bead74`。[构建记录](../tmp/build/r10-production-r1/build-result.json)及汇总核 CLI／PE 文件与产品版本 0.11.0，固定版本 0.11.0.0、AMD64、PE32+、GUI subsystem 2。根归纳时逐项确认 2009 项实际编译输入保持；本次仅文档维护，不因此重建产品。

内嵌 Vulkan Loader 为 1.4.362.0、999064B、SHA256 `1c054539d266d8257105addd5a7cb44dab9d992c9ed1fbdfed5332699af72eb6`。这是加载器交付身份，不是没有适用显卡驱动时的软件渲染能力证明。

## 2. CPU/race 的轮次、修复与最后来源

CPU 与 race 各按 **154@98fd520＋26@480aab6＝180 主、2326 子全部通过、0 skip** 闭合。逐名来源在集中汇总的 coverage；两种模式不能相加，也不能写成最终 SHA 的全部 180 主重跑。r1 只执行根按三路影响合并的 26 主／4 包，未改通过域保留首轮实际来源。

| 实际轮次 | 每种模式主结果 | 每种模式子结果 | CPU／race 原记录 |
| --- | --- | --- | --- |
| r0，`98fd520`，完整 180 主／9 包 | 170 过、10 失败、0 skip | 2302 过、3 失败、0 skip | [CPU](../tmp/verification/r10-cpu-r0/summary.json)／[race](../tmp/verification/r10-race-r0/summary.json) |
| r1，`480aab6`，相关 26 主／4 包 | 26 过、0 失败、0 skip | 44 过、0 失败、0 skip | [CPU](../tmp/verification/r10-cpu-r1/summary.json)／[race](../tmp/verification/r10-race-r1/summary.json) |

[首轮原汇总](../tmp/r10-20261024/root-coordination/first-concentrated-results-r0.json)为 8310B，SHA256 `e97a5cb0d787dbdb5e9c310e7d9e921fbb69776e2ddb5a9136ee8f758c456423`；[失败摘录](../tmp/r10-20261024/root-coordination/first-cpu-failures-r0.json)及原日志保持。race 原执行未报告 DATA RACE 警告；本批 Manifest 发布后共享写仍经静态归属审查修复，不能用没有警告代替不可变性依据。

A 修复两处 DFS 根 depth0→1、Close 私有运行根释放并保留 held 状态、BrushBegin 两可选指针保原大写字段名的 `omitempty`。B 保持严格资源门，只给裸输入错误具体原因，并纠正既有 kind 与 live 删除／退休／新 Prepare 统计时点合同。C 修复旧 height／texture／blight 和新 cliff 的共同 Begin 解码与原 25 项 Blight.DCT 受信夹具，保明确混合及 null 非法输入门；修复恢复 Manifest 只借不写、冷分叉前置预算及实际 Ground 来源登记。

三路完整交付分别见 [A READY](../tmp/r10-20261024/new-a-repair-r1/ready-manifest-r1.json)、[B READY](../tmp/r10-20261024/new-b-repair-r1/ready-manifest-r1.json)、[C 最终 READY r2](../tmp/r10-20261024/new-c-repair-r1/ready-manifest-r2.json)。C 的共同 Command 唯一性遍历仅在 REST/MCP 共享 `decodeRawCommand` 一次执行，对 typed 字段的同名／Go 大小写和 Unicode 折叠重复拒绝，并在容器进入前限 64 层；World／CliffID 各元素 null 拒绝。initialize capabilities／clientInfo 和 `_meta` 保持 RawMessage 语义，原 JSON 语法分类及业务门未扩大。

## 3. 接线与证据适用范围

H00 的可确定原错误链是 C 的 ground 对象已经登记到 `manifest.Objects`，原 pool 却只从不含 ground 的 `b.bindings` 取来源，导致 SourceKey 为零，B 严格消费门拒绝。修复按同一个真实 ObjectKey／Texture／Profile 从 Manifest 取 SourceKey，stock-ground fallback 也沿真实对象来源；B 门不放宽。初始 special ModelID 前缀与真实模型／纹理绑定保留，旧 current 显示资源不被可选完整目录重编号。

C 的冷预算修复覆盖 raw0 实际 CliffTypes.slk Parse／pool 构造前预扣、私有 maps/slices 与 A 临时 Export 副本的预留及退款。冷包 256MiB 与实例 512MiB 分属原账域，不能机械相加，也未提升上限掩盖漏项。这些属于逻辑预扣和适配合同；没有真实 heap 峰值实测结论。[最终独立依据](../tmp/r10-20261024/new-c-repair-r1/independent-basis-r2.md)保留具体分配及解码边界。

HTTP World 直接进入原 snap/clamp，沿真实 RulesID／fullN 和 CAS／受信队列；不依相机命中。MCP 固定 `2025-11-25`、五工具 `v3_state`／`v3_cliff_choices`／`v3_terrain_read`／`v3_command`／`v3_job`，沿 HTTP 复用观察、校验和提交。CPU 适配合同的“真实 Document＋受信测试队列”与下方实际产品 Controller／窗口流程分开。WPM 在本轮仅是编辑直接派生与保存，不扩大到单位寻路。

## 4. 独立 Vulkan 验收

[r1 GPU 原记录](../tmp/verification/r10-gpu-r1/summary.json)使用 `480aab6` 新执行，唯一主通过。六次真实图像 fence 完成并复制，每次 262144B（256×256 RGBA），实际槽为 **0／1／2／0／1／2**；另有两次 NoCapture 提交完成，合计 8 observer。不能把六图像复制、八 observer 和三 flight 槽当作同一计数。旧 packet 在新作者版本之后被实际消费，三 checkpoint 与四条尾链合同分别核对。

几何数值门是委托真实 `CreateGeometry` 的 CPU 入参、返回 Ref 及实际 draw 的同 Ref 核；固定 FW 公开回读不提供私有静态 VB／IB，因此不冒逐位静态 VB／IB fence 回读，也不改 FW／gitlink 或增加旁路缓冲。隔离 GPU 恢复是 CP3＋四尾到 7，即 RestoreRevision3／ReplayCount4；产品现场恢复的 10／0 单独记录。

## 5. HTTP/MCP 的 14 阶段与 12 张新图

事前独立 [HTTP 保存 oracle r2](../tmp/r10-plan-20261024/c-formal-plan-r0/http-save-oracle-r2.json)保持 61759B，SHA256 `7ecfbf5e169ef286a574945231dc20b7b6cc324c240dc54a4622b5661cb16fe6`；不是从产品 planner 或保存结果反造 golden。根实际完成 H00–H13 共 14 语义阶段，15 次全 289 点／4096 WPM 格核（H12 保存前后各一次，其余阶段各一次）。已有 GUI 保留，只用于观察和正常关闭，没有 GUI 地形编辑。

| 阶段 | 实际操作与完整数据结果 | 新图 |
| --- | --- | --- |
| H00 | 空窗口 MCP 初始化／五工具发现，HTTP 开原图，作者 rev1，全点／全 WPM 原态 | C0 |
| H01 | MCP Begin op3、seq1 World(32,32)，9 点／9 draw，作者 rev2 | H0 |
| H02 | 实际发送同 stroke／同 world seq2，Noop／0 draw／rev2 保持；HTTP End 正常且无补采点 | 无 |
| H03 | HTTP Undo，精确回全原作者及 WPM，rev3 | U0 |
| H04 | HTTP Redo，精确回 H01 全 7B 正文，rev4 | R0 |
| H05 | HTTP Undo，rev5，重复热态关系 U0／U1 | U1 |
| H06 | REST Begin／单 Stamp op3／End，9 draw，rev6；随机结果先过九点允许集合 | H1 |
| H07 | REST 新 stroke op1 降层，9 draw，rev7 | L0 |
| H08 | 撤销 H07 降层／去墙，恢复 H06，rev8 | HU0 |
| H09 | HTTP Redo，精确回 H07，rev9 | LR0 |
| H10 | HTTP Undo，精确回 H06，rev10，重复热态 HU0／HU1 | HU1 |
| H11 | HTTP recover，作者 rev10 保持，Scene1→2，真实 10／0 恢复 | HR |
| H12 | 唯一 HTTP save；保存前后各核全点／WPM，再执行独立副本审计 | 无 |
| H13 | 首 PID 正常退出，同 EXE 新 PID 仅 HTTP 开唯一副本，冷态 rev1／历史空，正常退出 | C1 |

每张图均有独立 capture ID、completed／presented 时间和对应身份，PNG 为 1280×780。下表给出实际完成回执的 Scene／Token 与 SampleSerial；边界请求身份不能替代新完成身份。相机／环境／模拟 revision 在这批图均为 2／1／2。

| 图像原件 | 作者 rev | Scene／完成 Token | SampleSerial | 字节 | PNG SHA256 |
| --- | ---: | --- | ---: | ---: | --- |
| [C0](../bin/0.11.0/acceptance/window-r1/C0.png) | 1 | 1／358376 | 358376 | 422599 | `6ad90b3bcdce93719811b3c447bbaccd7a47318df04d7dd001a0ba8964407e3a` |
| [H0](../bin/0.11.0/acceptance/window-r1/H0.png) | 2 | 1／417763 | 417763 | 422318 | `8fa5d41d15ed330eb4339df1415ed4e0f5b8b6f4a2482a724cded5dd255acbd9` |
| [U0](../bin/0.11.0/acceptance/window-r1/U0.png) | 3 | 1／499401 | 499401 | 422599 | `6ad90b3bcdce93719811b3c447bbaccd7a47318df04d7dd001a0ba8964407e3a` |
| [R0](../bin/0.11.0/acceptance/window-r1/R0.png) | 4 | 1／499639 | 499639 | 422318 | `8fa5d41d15ed330eb4339df1415ed4e0f5b8b6f4a2482a724cded5dd255acbd9` |
| [U1](../bin/0.11.0/acceptance/window-r1/U1.png) | 5 | 1／499847 | 499847 | 422599 | `6ad90b3bcdce93719811b3c447bbaccd7a47318df04d7dd001a0ba8964407e3a` |
| [H1](../bin/0.11.0/acceptance/window-r1/H1.png) | 6 | 1／626327 | 626327 | 422310 | `9cab7bbe1779a5471eb5b64bc34df8946b49692b178ab011e4f75a46e1078e55` |
| [L0](../bin/0.11.0/acceptance/window-r1/L0.png) | 7 | 1／626545 | 626545 | 422599 | `6ad90b3bcdce93719811b3c447bbaccd7a47318df04d7dd001a0ba8964407e3a` |
| [HU0](../bin/0.11.0/acceptance/window-r1/HU0.png) | 8 | 1／626771 | 626771 | 422310 | `9cab7bbe1779a5471eb5b64bc34df8946b49692b178ab011e4f75a46e1078e55` |
| [LR0](../bin/0.11.0/acceptance/window-r1/LR0.png) | 9 | 1／626988 | 626988 | 422599 | `6ad90b3bcdce93719811b3c447bbaccd7a47318df04d7dd001a0ba8964407e3a` |
| [HU1](../bin/0.11.0/acceptance/window-r1/HU1.png) | 10 | 1／627180 | 627180 | 422310 | `9cab7bbe1779a5471eb5b64bc34df8946b49692b178ab011e4f75a46e1078e55` |
| [HR](../bin/0.11.0/acceptance/window-r1/HR.png) | 10 | 2／69 | 727242 | 422310 | `9cab7bbe1779a5471eb5b64bc34df8946b49692b178ab011e4f75a46e1078e55` |
| [C1](../bin/0.11.0/acceptance/reopen-r1/C1.png) | 1 | 1／187696 | 187696 | 422310 | `9cab7bbe1779a5471eb5b64bc34df8946b49692b178ab011e4f75a46e1078e55` |

U0／U1、HU0／HU1、HU1／HR 三个事前热态关系实际逐 PNG 相等。CliffSampleHash 含身份等上下文，不能反要求跨 rev 或 Scene 全哈希一致。新 PID 的 C1 是独立冷态，验其全作者／全 WPM、来源及新完成图，不强制冷图与热图同 SHA。根已直接查看 C0、H1、HR、C1，确认完整地表、原现存 special 与中心新悬崖可见；C 本文维护未重新运行窗口或代作视觉裁决。

实际产品恢复的同版作者 rev10 在 Scene1→2 后发布，RestoreRevision10／ReplayCount0，TouchedChunks16、GeometryCreated11；不是隔离 GPU 的 3／4。重复同 world 仍真实发送，不以首 Stamp 造成 NoSurface 或 API 接纳代替无额外随机／新帧事实。

## 6. 唯一保存、独立审计与同 EXE 新 PID

[实际 H12 SaveReceipt](../tmp/acceptance-0.11.0/window-r1/H12-save.json)保存 Doc `4d21c255e5f63e888255590a3bd21b3b`、rev10 至[唯一保存副本](../bin/0.11.0/acceptance/window-r1/r10-http-save-r1.w3x)。原图 SHA256 `a75c1368edca49b7812bcc170f312a6098c443f25e744987c9ace1c688c19539`；副本 132855B，SHA256 `bc5c904fc811ec475e58ab0fed1108b0e27ee15472f3dd8ede2b06fbcec5df4a`。实际 WrittenMembers **恰为 `war3map.w3e` 与 `war3map.wpm`**；保存后 Dirty／DerivedDirty=false，PathingTouched=true。

[audit-save 执行记录](../tmp/verification/r10-fixture-audit-save-r1/fixture-command-result.json) ready=true／exit0，使用当前 `480aab6`，835 项独立工具实际编译输入保持。工具构建、原图生成与另次原包审计沿 `98fd520` 通过后冻结的原来源，见[原构建](../tmp/verification/r10-fixture-build-r0/fixture-command-result.json)、[原生成](../tmp/verification/r10-fixture-generate-r0/fixture-command-result.json)和[原包审计](../tmp/verification/r10-fixture-audit-original-r0/fixture-command-result.json)；没有为修复重新生成原图或 golden。

独立工具先核事前九点允许集合，再将保存前全 ReadTerrain 作者正文仅作为保全输入；核全部 289 点及 4096 WPM 格。原 DOO 三条 raw special 记录／一个活动实例、原尾及第二 uint 保留；七个非写成员 `war3map.doo`／`war3map.w3i`／`war3map.shd`／`war3mapMisc.txt`／`war3map.w3d`／`r10-fixture.txt`／`opaque/r10-preserve.bin` 精确一致，512 字节前缀保持，原图生成后与审计中均未变化。原 WPM 活动 special 64 格 08，原其余 4032 格 40；升层后中心墙 64 格 CA 与 special 不重叠，其余 3968 格 40。独立审计的 `LogicalWritesProvenByOfflineBytes=false` 明确表明字节审计不能证明调用过哪些逻辑写 API；实际逻辑写集由上面的 SaveReceipt 单独证明。

首个通过进程 PID185240 正常 exit0／crashBytes0 后，新 PID151344 使用同路径、同 EXE SHA 开唯一副本；新 Doc `afeb66d4b77491c7266408cdf121f51e`、rev1、CanUndo／CanRedo=false。新冷态作者正文 SHA256 `b6958df44ebc650c5f0a6c8c8cedf9bd005ff12e161e78105f2e9a2993458905`，等保存前作者；全 WPM 及 C1 新图另核。新 PID 也正常 exit0／crashBytes0，受控进程剩余 0，未用 GUI 保存或启动参数自动 Open 替代 HTTP。

## 7. 原失败、助手订正与保护

首轮 `98fd520` 真实 H00 在 MCP initialize／五工具发现成功后，HTTP Open 作者 rev1 已接纳，但 Renderer 报“渲染输入无效”；没有 H00 图，H01–H13 未执行，地形编辑／PNG／保存均 0，同 EXE 新 PID 冷开未验。[Open 原记录](../tmp/acceptance-0.11.0/window-r0/H00-open.json)、[最终失败态](../tmp/acceptance-0.11.0/window-r0/H00-open-failure-final-state.json)与[stderr](../tmp/acceptance-0.11.0/window-r0/stderr.log)保持。PID184324 也正常 exit0／crash0；原 UIA 关闭 geometry 失败后重新观察并 Alt+F4 正常退出，不把关闭辅助错误写成产品崩溃。

根验收助手的三项错误分别有原件与订正，均在同一个现存 Doc 继续，没有重复 Open 或作者写入：

- [r1](../tmp/acceptance-0.11.0/helper-correction-r1.md)：MCP 成功数据在 `structuredContent`，`content.text` 为人类提示；原助手误按 JSON 解析提示。
- [r2](../tmp/acceptance-0.11.0/helper-correction-r2.md)：ordinary 配置合法空页为 total0／items=null／hasMore=false，special 在独立 Snapshot.Special；原助手误展开 null。订正只接纳此明确空页，其余分页门保持。
- [r3](../tmp/acceptance-0.11.0/helper-correction-r3.md)：H13 初始页与 stateAndFrame 使用相同 profiles 文件名，CreateNew 正确拒绝 EEXIST；保首记录后改初始记录名，在现存冷态完成 C1 并正常关闭。

这些是助手格式／记录名错误，不是产品失败；原助手及错误记录不删。输入保护曾要求重观察，继续的是同 Doc 已保存状态、没有新作者命令，不能冒额外产品失败。根范围 r0 误将 GPU 计一组、scope-repair-r4 ownerCounts 装配失败及 B 未公布 READY 列表装配失败均保原件，准确入口使用后续 r1／scope r5／B READY r1，不覆盖错误原件。

根的保护复核分两组：2280 项原件／旧封存与 94 项冻结候选，共 **2374 项**长度、SHA、mtime 无变化，0 失败。V2 配置未读正文；旧 R9 及更早计划、报告、候选与封存保持。保护身份不是产品运行结论，FW／gitlink 没有改动。

## 8. 限定结论、未闭域与封存职责

本轮通过范围是普通干陆五算子、当前支持资源与政策、HTTP/MCP 事务、直接派生／历史／恢复／保存与真实新帧闭环。完整 V3、原生／KKWE 可编辑语义及零售客户端渲染 1:1 仍为目标；冲突优先 KKWE 可编辑实现，不以性能永久删能力，也不以普通 Stand 替换未闭原生语义。

原视口离屏／延迟 Dirty／懒初建完整时序、ramp／water 作者、special 删除／新增／旋转及顶部空间语义、完整 FX／局部灯／全局 sort、现场 FP／CRT／locale／G3 等仍未闭。该批没有普通 FPS 测试或零售客户端逐帧比较，也没有真实 heap 峰值结论。已取消新 cliff GUI 控件与 GUI 编辑验收，不将它们重新列待办；AI 继续通过 HTTP/MCP，已有 GUI 保留。

本报告及六份当前文档由 C 交根审定，根独占后续验收维护提交与 CreateNew 封存，身份不预填。计划封存入口为 [acceptance-manifest-r0.json（待根实际生成）](../bin/0.11.0/acceptance/acceptance-manifest-r0.json)，七文档将由根复制到 `bin/0.11.0/acceptance/acceptance-docs-r0/`；生成前不把清单列作已核证据，实际身份、数量及链接以落盘清单为准。根随后再核 2009 编译输入保持。本轮原像、七文档长度 SHA 和静态链接结果见 [C 验收维护交接](../tmp/r10-20261024/new-c-acceptance-r0/handoff-r0.md)，不需要为自引用 SHA 改写历史报告。
