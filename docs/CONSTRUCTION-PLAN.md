# V3 施工计划与当前路线

2026-10-26：用户已恢复完整War3真实渲染1:1与KKWE真实编辑工作，旧暂停及“不开展0.13”已被覆盖。最新已验为[0.14.0／R13真实岸浪及必要PRE2闭环](ACCEPTANCE-0.14.0.md)，已封存为`c61cf44af0a890ed529b648ceeb9e406de9ef863`；[release](../tmp/r13-20261025/root-coordination/release-r0/summary.json)沿实际已验EXE原字节。完整目标仍有下列缺口。

[R13](R13-SHORE-PRE2-PLAN.md)已完成通用PRE2模拟/材质/排序、水域高度/profile及保存冷开。[R14／0.15.0完整深浅水作者计划](R14-WATER-AUTHOR-PLAN.md)及运行接口已由根审定，本批源码、直接合同与完整独立输入/HTTP助手已实现并交静态核，涵盖三段有序作者、普通cliff水尾、CliffID追加、首次水型激活与低18已证身份域；0.15尚未集中功能验收。

## 当前基线

0.14.0实际EXE为19168768B，SHA256 `7154a86b529fbd1e5ff98d0e5ca5ec041236a9404f953c18557a3597c4de3a6d`；基线`c354c8f`与本批工作树共同构成2046项真实编译选源，653产品文件指纹与保护核对见[根最终汇总](../tmp/r13-20261025/root-coordination/final-acceptance-r0/rollup.json)。有效CPU/race各96主分源合并，不冒最终源码全套重跑；唯一GPU及HTTP/保存各保实际输入来源。

已验能力及限制以 [D-01](RENDER-BEHAVIOR.md)、[D-02](EDIT-SAVE-DEPENDENCIES.md) 和各版报告共同阅读。完整 V3 与原生整帧等效仍未完成；原资料中的规则、产品合同、真实图像和零售客户端对照分别记账。

## 本轮施工顺序

1. 固定 A/B/C 只读审计原生证据、当前源码、直接依赖与资源，提出有限且完整的下一模块；现行入口先消除旧状态套叠。
2. 落盘阶段计划，冻结来源、字段/运算、作者与运行态、跨 owner 接口、路径白名单和改动到验证映射，由根审定后整批实施。
3. owner 完成本批全部源码、合同、资源/宿主接线及适用语法/格式静态核；根审源并把计划与完整实现保存为第一提交，明确功能尚待集中验收，计划不单独提交。
4. 根集中执行直接相关CPU/race、必要GPU、HTTP/MCP新帧、保存审计与重开；收齐失败后由各owner完整修复、再集中直接复验。修复与验收完成后保存第二提交，不穿插无关全量套件。
5. 当前维护说明随相应实现/验收检查点提交，不独立meta提交；由根串行Git核暂存白名单，不push/tag、不改写历史或覆盖封存产物。此前已封存阶段保原形成时节奏。

R13的[根最终汇总](../tmp/r13-20261025/root-coordination/final-acceptance-r0/rollup.json)闭合有效CPU/race各96主、唯一GPU5copy＋1nocapture/9控制点、HTTP主/冷开6PNG及off2PNG、唯一Save、独立审计和同EXE新PID。历史来源修复23主各54子；全部来源分开，旧失败保持。测试进程受控Stop不算正常GUI关闭/宿主析构验收，具体限制以[0.14报告](ACCEPTANCE-0.14.0.md)为准。

## 所有权与跨层闭包

| owner | 完整职责 |
|---|---|
| A `/root/v3_native_sol` | 原生数学与纯核、editdoc 作者/历史/保存/派生计划、observe HTTP/MCP；受信规则和完整 before/after 的预提交检查 |
| B `/root/v3_render_sol` | 渲染资源、局部 Apply、调度/旧 flight/恢复、真实帧身份与必要 GPU 合同；构建及版本 PE 接线 |
| C `/root/v3_integration_sol` | 冷资源及来源、能力清单、app 单一队列/桥接/生命周期、宿主、版本常量与现行文档 |
| 根 `/root` | 范围/接口裁定、源审、集中验收与串行 Git；不代写开发或维护文件 |

固定三 owner 均 GPT-6.1 Sol/max，复用且不派生。长期所有权见 [AGENTS](../AGENTS.md)，每阶段仍需白名单，跨界实现归类型 owner。

完整模块必须闭合“资源与有效输入 → 作者事务 → 全部直接派生 → 局部渲染 → 历史/恢复 → 写集/独立审计/冷开”。作者已提交后渲染失败保作者；缺少必需消费者时在提交前明确拒绝，不用静态替身或删效果冒模块完成。

## 尚未完成的路线

下列是当前缺口，不是对既有能力的重置；先后顺序由完整直接依赖核定，不机械沿用旧版本计划。

| 范围 | 当前边界与实施门 |
|---|---|
| 其余地形工具与组合 | 完整528F30组合及未覆盖的混合作者语义仍需完整模块。当前已有含Noise的五种高度工具、干陆层级、荒芜和坡道不重复列为未实现 |
| 水作者与组合 | R13岸浪/PRE2及水域高度已验；R14／0.15已实现深浅水三段、普通cliff水尾、CliffID追加、首水及低18已证域，待集中验收；其余组合、运行形变和未知heap域仍未完成。[5F0990等原PE补证](../tmp/r14-20261025/a-native-facts/water-repair-facts-r0.md)已静态闭核心并接本批实现，尚未验收 |
| 特殊地形作者 | 现存 DOO 特殊地形与合法高度派生已验；新增/删除/旋转、顶部与桥面空间语义及其写集尚未闭 |
| 模型与完整场景 | 经典动态主网格、必要通用PRE2及纯效果已验。PREM、丝带、附件、局部灯、其余动画和完整场景排序/剔除/拾取仍未完成；有限缓存策略不冒原缓存完全1:1 |
| 环境与显示 | 现固定 12:00 DNC 和编辑器 Fog=None；实时昼夜、完整灯雾天气、动态影子/显式 bake、PathModel/CTerrainBounds 四边显示与运行形变未完成 |
| 原生对照 | 原目标二进制/后端/资源身份、现场 FP/CRT/locale、零售逐帧 1:1 与配对性能仍需独立真实证据；现有 GPU 合同不是完整原生 oracle |

单位/物品编辑、整游戏 UI/脚本模拟不自动扩入。已有 GUI 保留；地形作者与验收走 HTTP/MCP，已取消的新 GUI 编辑要求不恢复。0.4 GUI 动作内 seek 未验成按历史报告保留。

## 已验阶段与原件索引

| 版本 | 已验限定模块 | 原阶段计划 |
|---|---|---|
| [0.1.0](ACCEPTANCE-0.1.0.md) | 基础宿主、普通地形与静态模型检查点；保存/冷开限制按报告 | 形成时施工正文见 Git |
| [0.2.0](ACCEPTANCE-0.2.0.md) | R1 高度/对象事务、地表/环境、宿主与保存闭环 | 形成时施工正文见 Git |
| [0.3.0](ACCEPTANCE-0.3.0.md) | R2 普通纹理、四层贡献/footprint、固定 bshd 与保存 | 形成时施工正文见 Git |
| [0.4.0](ACCEPTANCE-0.4.0.md) | R3 经典动态主网格、材质/时钟/恢复；GUI seek 未验成 | [R3](R3-CLASSIC-MODEL-PLAN.md) |
| [0.5.0](ACCEPTANCE-0.5.0.md) | R4 模型快照与缓存 | [R4](R4-MODEL-SNAPSHOT-PLAN.md) |
| [0.6.0](ACCEPTANCE-0.6.0.md) | R5 普通水 | [R5](R5-WATER-PLAN.md) |
| [0.7.0](ACCEPTANCE-0.7.0.md) | R6 普通 cliff/ramp 预览与直接高度派生 | [R6](R6-CLIFF-RAMP-PLAN.md) |
| [0.8.0](ACCEPTANCE-0.8.0.md) | R7 现存荒芜显示和暖派生 | [R7](R7-BLIGHT-PLAN.md) |
| [0.9.0](ACCEPTANCE-0.9.0.md) | R8 干陆荒芜置清与共享随机事务 | [R8](R8-BLIGHT-BRUSH-PLAN.md) |
| [0.10.0](ACCEPTANCE-0.10.0.md) | R9 现存特殊地形与合法高度派生 | [R9](R9-SPECIAL-TERRAIN-PLAN.md) |
| [0.11.0](ACCEPTANCE-0.11.0.md) | R10 普通干陆五算子 HTTP/MCP 编辑闭环 | [R10](R10-CLIFF-EDITING-PLAN.md) |
| [0.12.0](ACCEPTANCE-0.12.0.md) | R11 坡道、材质、调度/恢复与保存冷开 | [R11](R11-RAMP-EDITING-PLAN.md)、[调度修复](R11-SCHEDULE-MEMORY-REPAIR.md)、[tag 修复](R11-MATERIAL-TAG-VISIBILITY-REPAIR.md) |
| [0.13.0](ACCEPTANCE-0.13.0.md) | R12 Noise受支持作者、全部直接局部派生、历史/恢复与保存冷开 | [R12](R12-NOISE-EDITING-PLAN.md) |
| [0.14.0](ACCEPTANCE-0.14.0.md) | R13真实岸浪、必要PRE2、水域高度/profile、历史/暖恢复与保存冷开 | [R13](R13-SHORE-PRE2-PLAN.md) |

报告、原计划、历次失败、tmp 原始回执和 bin 封存保持形成时原件；旧入口全文可由 Git 追溯，不在现行正文继续嵌套。研究起点见[时点基线](RESEARCH-BASELINE-2026-10-22.md)，其旧“当前”语态不代表当前产品。
