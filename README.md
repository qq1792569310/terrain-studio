# Terrain Studio Kaiju V3

**2026-10-26：目标与施工计划已按用户要求停止，自动目标为 `paused`，全部子代理已退休。** 当前没有执行待办；状态、未验修复和恢复条件见[停工交接](docs/HANDOFF-2026-10-26-R16.md)。用户明确恢复后仅使用 GPT-6.1 Sol／max 开发子代理。

停工前开发阶段为 [R16／0.17.0](docs/R16-RIBB-PLAN.md)，首个“计划＋完整实现”提交为 `6f0da4d2772c2c69b22be20869a9413f49634c84`，状态为**首轮集中验收失败后的整批修复，维修字节待集中复验**，最新已验仍为 [0.16.0](docs/ACCEPTANCE-0.16.0.md)。本轮补普通 CModel／通用 shore 的纯 RIBB 与 GEOS／PRE2 混合消费者、全静态材质层、唯一 controller、共同队列与 flight 完成身份；原环和时钟不进入地图保存。State 逻辑摘要与实际 PNG 的 ribbonSampleHash 分层，完整 V3／零售逐帧 1:1 仍未完成。当前目标与计划已停止，全部子代理退休；恢复条件见[停工交接](docs/HANDOFF-2026-10-26-R16.md)。

根 [CPU r0](tmp/r16-20261026/root-coordination/cpu-r0/summary.json)和 [race r0](tmp/r16-20261026/root-coordination/race-r0/summary.json)已实际执行，各 89 主过／9 主失败、123 子过／4 子失败、0 skip，均 exit 1，未报告 DATA RACE；九主为 A1＋B2＋C6（app2＋sceneimport4）。首提交的[五包类型编译](tmp/r16-20261026/root-coordination/typecheck-r2/summary.json)不能替代当前维修复验。全部既有负责人已退休，恢复时模型和职责以[开发约定](AGENTS.md)为准；旧 Sol/Astra 交付保历史来源。

[GPU 输入生成](tmp/r16-20261026/root-coordination/gpu-input-generation-r0/summary.json)与 [HTTP 输入生成](tmp/r16-20261026/root-coordination/http-input-generation-r0/summary.json)的 r0 尝试均失败，旧空目录和五个部分源保留；完整输入／gold 尚未生成冻结。0.17 产品 EXE、唯一 GPU、真实 HTTP/MCP、Save 与同 EXE 新 PID 尚未执行，整批修复和集中验收随第二检查点保存。

独立的 Warcraft III 地形预览与编辑器。目标是完整 War3 真实渲染 1:1 与 KKWE 真实编辑，冲突时优先 KKWE 可编辑渲染方式。

2026-10-26。最新已验版本是 **0.16.0**；[R15特殊地形热作者](docs/R15-SPECIAL-AUTHOR-PLAN.md)的受支持category-C编辑、全部直接派生/历史/恢复、canonical尾保存与新PID冷开通过。地形编辑及验收通过 HTTP/MCP，已有 GUI 保留。

本阶段实际来源、验证层次和限制见[0.16.0验收报告](docs/ACCEPTANCE-0.16.0.md)与[根最终汇总](tmp/r15-20261026/root-coordination/acceptance-r4-final/summary.json)。完整V3与原生逐帧1:1仍未完成。

## 最新已验范围

[0.16.0验收报告](docs/ACCEPTANCE-0.16.0.md)确认有序Place/Remove/Reset、显式TypeID方向与V3原子位移、全部层变化自动清退、Native/28B原序历史、真实0x8000后继Build、水/岸浪/PRE2及保存冷开闭环。已测EXE为20042752B，SHA256 `f1e5a11e903862e39966c8e82b35a9b83181d061aad612c7be91548c5e96eb11`；实际构建来源为实现提交`39c8ebbef6590e737bdb10324519cd9672c3d4c5`加已录32项dirty修复，维护提交不替代编译来源。

| 已有能力 | 范围与限制 |
|---|---|
| 地形作者 | 五height水/邻水135约束、deep/shallow三段、普通cliff五算子及完整水尾、普通纹理/干陆荒芜、native/composite坡道；raw高度保干陆域 |
| 材质与调度 | 完整作者表、真实可达材质准备、合法 append、逐块 BuiltPalette/执行态、延迟维护及同 Doc 恢复；作者表与运行缓存分开 |
| 地形显示 | 普通地面、SavedSHD receiver、固定bshd、普通水与真实岸浪、cliff/ramp、荒芜及现存/热编辑特殊地形的直接局部派生 |
| 模型与宿主 | 合格经典动态主网格、纯效果/混合模型PRE2共同消费者、实例时钟/材质、有限资源缓存、后台加载和有身份的新帧 |
| 编辑与保存 | 同一作者队列、CAS/幂等/原序历史、特殊尾sticky canonical、按真实写集保存、独立审计与同EXE新PID重开 |

0.16.0十包CPU/race各91主＝26新＋65直接旧、118子全部通过且0skip；唯一受控Vulkan六copy＋一次实际旧无图包/十控点与六图查看通过。实际客户端main五＋冷开一＋off二共八图通过且根逐张查看；on/off15Lower分别为raw地高解码值−64/−97.5，不含cliff层/水型偏移。Save恰一次，逻辑Written与独立ByteChanged均为DOO/W3E/WPM，仍分层核对完整7B/WPM/尾、普通DOO、512B前缀和其它成员。r4复用未改产品的r3 CPU/race/GPU及同EXE；测试进程受控Stop，不列正常GUI关闭/析构验收。

完整V3、零售逐帧1:1、PREM、RIBB真实验收、附件/局部灯/完整环境、未覆盖地形组合仍未完成。特殊尾没有普通Angle/Scale/Z，方向由显式TargetTypeID表达；普通B类桥面top、完整GUI射线与全图offset仍为独立全局未完成范围（当前不执行）。VIEW法线光照桥、有限缓存归一、NaN primitive安全消费及特殊尾sticky保存为明确V3裁决；Native未初始化字段保未知，未知W3E布局编辑未支持，不声称原heap峰值或整图1:1。R16普通模型／通用shore RIBB已落源，首轮CPU/race存在上述失败，整批修复与真实图像验收已暂停。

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
