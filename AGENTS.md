# V3 开发约定

R16／0.17.0 已按[根冻结](tmp/r16-20261026/root-coordination/implementation-freeze-r0/manifest.json)实施，当前为**全批静态及根类型编译已过、功能待集中验收**；最新已验仍是 0.16.0。102 必需路径与 B 4 条件路径、29 新／69 直接旧 CPU 主／5 包及唯一 GPU 保原边界；冷 allocation visitor 和独立工具分工见[补充 r0](tmp/r16-20261026/root-coordination/implementation-amendment-r0.json)、[补充 r1](tmp/r16-20261026/root-coordination/implementation-amendment-r1.json)。历史人员名单由当前用户指令覆盖，冻结原件不追改。

根最新[集中类型编译 r2](tmp/r16-20261026/root-coordination/typecheck-r2/summary.json)已通过 mdx／observe／render／app／sceneimport 五产品包，覆盖 A publication 峰值修复后的字节；独立 fixture 工具沿[类型编译 r0](tmp/r16-20261026/root-coordination/typecheck-r0/summary.json)通过结果，七文件与依赖未变。均为 `go test -c`，未执行测试主、产品或输入生成；CPU/race、唯一 GPU、HTTP/MCP、保存与新 PID 均待集中验收。C 删除唯一未用导入后的[依赖复编 r1b](tmp/r16-20261026/root-coordination/typecheck-r1b/summary.json)保留为历史修复链；r1 助手清单字段失败发生在产品编译前，属于根诊断工具失败，不记作产品失败。
2026-10-26 更新。用户已恢复推进完整 War3 真实渲染 1:1 与 KKWE 真实编辑；旧检查点后的暂停与“不开展 0.13”不再是当前指令。最新已验版本为 [0.16.0](docs/ACCEPTANCE-0.16.0.md)：R15受支持category-C特殊热作者、全部直接派生/历史/恢复、canonical尾保存与同EXE新PID冷开通过。此前R14深浅水及Native已证域继续有效；完整目标仍按下列边界推进。

当前 [R15／0.16特殊地形热作者](docs/R15-SPECIAL-AUTHOR-PLAN.md)已完成受支持闭环，根类型、CPU/race各91主/118子、受控GPU六图、真实HTTP/MCP八图及唯一保存独立审计通过。范围为真实category-C置放/删除、显式目标TypeID重置及V3原子位移、层变化自动清退、全部直接派生/历史/恢复与canonical尾保存；普通B类桥面top、完整GUI射线数值域和全图offset仍保留为独立全局待办，当前不新增SurfaceQuery或GUI编辑验收。

## 目标与当前边界

- 本项目是独立的 Terrain Studio Kaiju V3，主要用于地形预览与编辑。渲染与编辑要求冲突时，优先 KKWE 可编辑渲染方式；性能不能成为永久省略效果的理由。
- 已验范围、实际产品来源和限制以各版验收报告为准；当前能力见 [D-01](docs/RENDER-BEHAVIOR.md) 与 [D-02](docs/EDIT-SAVE-DEPENDENCIES.md)。完整 V3、零售客户端逐帧 1:1、完整环境与 FX 仍未完成。
- 地形编辑及其验收通过 HTTP/MCP 进入同一作者队列。保留已有 GUI；已取消的新 GUI 编辑控件和 GUI 编辑验收不恢复。0.4.0 的真实 GUI 动作内 seek 未验成仍是历史限制，不补写通过。
- WPM 和阻挡贡献是编辑派生与保存依赖，不扩为单位导航或游戏模拟；单位/物品编辑及整游戏 UI/脚本没有自动获授权。

## 固定所有权

根代理 `/root` 只负责协调、源审、集中验收和串行 Git。当前固定三名开发 owner 均为 GPT-6.1 Sol/max，按用户最新指令接续在途实现，复用且不得派生子代理。三个 Astra owner 已停止并退休，不恢复、联系或派发任务；旧交付的 Astra 来源和历史模型说明保留。

| owner | 当前独占范围 |
|---|---|
| A `/root/v3_native_sol_r16` | `internal/war3/mdx/**`、`cliff/**`、`blight/**`、`water/**`、`special/**`、编辑所需原生纯核，以及 `internal/editdoc/**`、`internal/observe/**` |
| B `/root/v3_render_sol_r16` | `internal/render/**`、`build/windows/version.rc`、`scripts/build.ps1`、`scripts/verify-related.ps1` |
| C `/root/v3_integration_sol_r16` | 宿主、`internal/app/**`、`internal/sceneimport/**`、其余共享低层、根元文件与文档 |

跨边界类型与接口先协调，由所属 owner 实现。阶段实际白名单由根冻结，不能用长期所有权扩大当批范围；根不代写产品源码或维护文档。

## 实施、验证与提交

- 先分析并落盘完整施工计划和接口，根审定后实施。后续每阶段按两次检查点提交：计划与实现完成后一次；修复和验收完成后一次。计划不单独提交，维护说明随相应检查点；不追改已封存阶段的提交节奏。
- 完成本批全部生产路径、直接合同与跨层接线后，先做适用的语法/格式静态核，再交根集中执行直接相关 CPU/race、必要 GPU、HTTP/MCP 真实编辑、新帧与保存重开。失败集中收集，完整修复后集中复验。
- 只验证本批改动及直接影响；不跑旧整仓/完整 FW suite、无关大矩阵或普通 FPS 对比。开发 owner 不自行穿插功能测试或产品运行。
- 每个实现/验收检查点用独立中文提交记录实际改动、验证范围和未完成事项；实现提交明确尚未完成验收，不能把局部通过写成完整目标完成。只有根有 Git 写入权，提交前逐项核暂存白名单，保留用户无关改动。
- 新增/修改的注释、维护说明、提交信息和标签说明使用中文；标识符、协议字段和第三方自动内容保持格式，不追改历史。未经用户要求不 push/tag、不改写历史、不替换已有标签或封存产物。

## 数据、运行与资源约束

- 不复制 V2 的 `mapdoc`、`service`、`terrain.Loader` 或 `nativerender` 建立新数据链。V2 起点 `f3633f9` 和外部研究仓只读；用户 `config.json` 不读取内容、不修改、移动或删除。
- War3/KKWE 资料未闭合的格式、资源优先级或回退，可参考 V2 明确实现；分别注明原生证据、V2 参考和 V3 兼容裁决。明确缺失、稀疏单元、坏读和坏值必须区分，坏资源不能降格成缺失。
- 作者状态常驻，热编辑只产生局部 patch；不按命令解析整包、序列化全图或重建 renderer。A 管原包保护和保存写集，C 提供 ProtectedPaths 并后台调用；原地图始终只读。
- SaveAs 不持 State 锁执行大图 I/O；Saving 可读、写入可明确 ErrBusy。GPU 操作归宿主 owner 线程；仍被旧 flight 或只读视图持有的共享正文不可原地覆盖。
- 作者提交与渲染呈现分层：渲染失败保作者状态和错误，旧图不得标新 revision。恢复保同 Doc 暖态、操作顺序、时钟和真实资源退休边界。
- 冷加载后台执行，报告阶段和错误。产品 GUI 展示用户所需状态，不把令牌或内部协议变成用户流程。
- 临时工具、日志、诊断与 scratch 仅写本项目 `tmp/`；EXE、冻结主包/PE 资源、PNG 和 SaveAs 验收副本仅写 `bin/`。两目录忽略且不覆盖旧产物，不新增或修改项目外文件。
- 内嵌 DLL 在 EXE 邻接的 V3 私有目录释放，作为持久运行资源；不共享 V2 配置、缓存或输出。工具从 PATH 或明确配置发现，文档不硬编码个人工具路径。
- Kaiju/libs gitlink 由根固定，开发 owner 不改第三方工作树、依赖指针或 `.gitmodules`。

## 证据与历史

[协议与证据](docs/PROTOCOL-AND-EVIDENCE.md)区分源码、离线合同、真实 GPU、窗口图像和存盘层。API 接纳、冷摘要与 PNG 哈希都不能代替匹配的新帧票据；inclusive CPU 与独立 GPU 时间不相加。

现行入口直接维护当前规则和事实。旧“当前待验/暂停”叙述不整篇嵌套；阶段形成时内容由 Git、已有验收报告、R1–R11 原计划与原始证据承接，历史失败和封存原件不篡改。
