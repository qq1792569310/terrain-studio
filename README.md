# Terrain Studio Kaiju V3

独立的 Warcraft III 地形预览与编辑器。目标是完整 War3 真实渲染 1:1 与 KKWE 真实编辑，冲突时优先 KKWE 可编辑渲染方式。

2026-10-25 已恢复推进。最新已验版本是 **0.13.0**；[R12 Noise完整编辑闭环](docs/R12-NOISE-EDITING-PLAN.md)已在受支持域通过相关验收。地形编辑通过 HTTP/MCP，已有 GUI 保留。

## 最新已验范围

[0.13.0 验收报告](docs/ACCEPTANCE-0.13.0.md)确认Noise高度作者、直接派生、历史/恢复、HTTP/MCP新帧及保存冷开闭环通过。本版EXE SHA256为 `a83478a7b2ad3733daedd1b07821743baafb7594302309018732cb3fb759a48c`；实际来源绑定基线HEAD加本批工作树的2019项编译输入，维护提交不代替编译来源。

| 已有能力 | 范围与限制 |
|---|---|
| 地形作者 | Raise/Lower/Plateau/Smooth/Noise、普通纹理、干陆荒芜置清、普通干陆五种层级算子、native/composite 坡道；各工具仍核实际消费者与完整影响域 |
| 材质与调度 | 完整作者表、真实可达材质准备、合法 append、逐块 BuiltPalette/执行态、延迟维护及同 Doc 恢复；作者表与运行缓存分开 |
| 地形显示 | 普通地面、SavedSHD receiver、固定 bshd、普通水、普通 cliff/ramp、荒芜、现存 DOO 特殊地形模型及已支持的局部派生 |
| 模型与宿主 | 合格经典动态主网格、实例时钟/材质、资源缓存、后台加载、相机/窗口生命周期与有身份的新帧 |
| 编辑与保存 | 同一作者队列、CAS/幂等/历史、W3E/DOO/WPM 按真实改动写出、原包保护、独立审计与同 EXE 新 PID 重开 |

0.13.0 CPU/race每模式32主99子、四包通过，按23首轮＋8 render-r1＋1 receiver-r2的实际来源闭合，未在最后源码全32重跑；race无DATA RACE。唯一GPU为5copy＋1nocapture、8控制点，HTTP/MCP为8阶段/6PNG、唯一Save及新PID冷开。SaveReceipt逻辑写W3E/WPM，独立审计只有W3E字节变化、原WPM保持；精确身份、容差与失败关闭依据见报告，先前模块见[阶段索引](docs/CONSTRUCTION-PLAN.md)。

完整 V3、零售客户端逐帧 1:1、完整 FX/附件/局部灯/环境、岸浪、水位/深浅水作者、special 增删旋转及顶部空间语义等仍未完成。水和 special 参与当前直接派生不等于开放其独立完整作者工具；性能不能成为永久省略效果的理由。

## 使用与构建

显式预览配置为 KKWEEditorD3D8、Quality2、BLP cap512、UV cache0、实际 DNC 两槽固定 12:00 与 Fog=None；不冒现场默认或实时昼夜。TGA 保原尺寸/源 mip0，FogOfWar/LUT/SHD 分域处理。

窗口提供中文原生菜单、模型/纹理选择、Open/SaveAs 对话框与浏览操作。外部 AI 通过有界 loopback HTTP/MCP 编辑和观察，界面内不内置聊天；接入方式见[协议与证据](docs/PROTOCOL-AND-EVIDENCE.md)。新增地形作者能力和验收继续走 HTTP/MCP，不恢复已取消的 GUI 编辑要求。

构建入口为 [scripts/build.ps1](scripts/build.ps1)，相关验证入口为 [scripts/verify-related.ps1](scripts/verify-related.ps1)，工具从 PATH/配置发现。只有完整实施后由根集中执行适用的相关检查，不直接运行全仓套件。

EXE、冻结主包/PE 资源、PNG 和 SaveAs 副本只写 `bin/`；日志、诊断和 scratch 只写 `tmp/`，两者均忽略。单 EXE 离开源码后以安装目录为工作根，或以绝对 `-project` 指定；`--version` 不释放 DLL 或创建工作目录。原地图与客户端只读，不共享 V2 可变配置或输出。

“已载”表示 CPU 准备与目录登记，不代表 GPU 预热。冷加载后台进行，实际未支持原因和数量公开；不以任意对象预算静默丢内容。

## 开发与证据入口

- [开发约定](AGENTS.md)：固定 owner、分层与保护规则。
- [施工计划](docs/CONSTRUCTION-PLAN.md)：当前阶段、完整模块路线与历史报告索引。
- [接口](docs/INTERFACES.md)、[协议与证据](docs/PROTOCOL-AND-EVIDENCE.md)：当前源码入口与验收层次。
- [渲染行为 D-01](docs/RENDER-BEHAVIOR.md)、[编辑保存依赖 D-02](docs/EDIT-SAVE-DEPENDENCIES.md)：当前已验矩阵和精确未闭边界。
- [研究基线](docs/RESEARCH-BASELINE-2026-10-22.md)、[低层来源](docs/DEPENDENCY-IMPORTS.md)：历史研究裁决、导入范围与许可证；时点旧状态不作为当前产品结论。

旧版验收、阶段计划与失败证据保原件。现行入口不再整篇嵌套旧“当前/暂停/待验”正文；历史文字可由 Git 和相应报告追溯。
