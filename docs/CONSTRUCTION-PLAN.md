# V3 施工计划与当前路线

**已停止执行。** 2026-10-26 用户要求停止目标与计划，自动目标为 `paused`，全部子代理退休，无当前施工待办。下文保留停工前范围和证据；步骤仅供用户明确恢复后参考，最终模型为 GPT-6.1 Sol／max。以[停工交接](HANDOFF-2026-10-26-R16.md)覆盖旧人员安排和继续施工指令。

R16／0.17.0 当前已暂停，停工前为**首轮集中验收失败后的整批修复，维修字节未集中复验**，范围见 [R16 计划](R16-RIBB-PLAN.md)。首个“计划＋完整实现”提交为 `6f0da4d2772c2c69b22be20869a9413f49634c84`；根冻结 102 必需路径、B 4 条件路径，CPU 共 98 主／5 包，只验实际改动与直接影响。A 独占 [a-http-fixture-r1](../tmp/r16-20261026/a-http-fixture-r1/README.md) 的输入生成与原包／保存独立审计修复，原 r0 保留；C 独占现行 [c-http-acceptance-r1](../tmp/r16-20261026/c-http-acceptance-r1/README.md) 驱动。整批修复＋集中验收为第二提交，不因人员切换创建零碎提交。

首提交[五包类型编译 r2](../tmp/r16-20261026/root-coordination/typecheck-r2/summary.json)已过；根 [CPU r0](../tmp/r16-20261026/root-coordination/cpu-r0/summary.json)和 [race r0](../tmp/r16-20261026/root-coordination/race-r0/summary.json)随后各实际执行 98 主，89 过／9 失败，子各 123 过／4 失败、0 skip，均 exit 1，未报告 DATA RACE。九主按 A1＋B2＋C6 分工，C 为 app2＋sceneimport4；当前维修不能沿用首提交字节的通过结论。

[GPU 独立生成 r0](../tmp/r16-20261026/root-coordination/gpu-input-generation-r0/summary.json)因投影函数名被路径变量遮蔽失败，[HTTP 独立生成 r0](../tmp/r16-20261026/root-coordination/http-input-generation-r0/summary.json)因真实 MPQ member 路径读取不一致失败；空目录与五个部分源保留。完整输入／gold 尚未生成冻结，0.17 产品 EXE、GPU、HTTP/MCP、Save 与同 EXE 新 PID 尚未执行。用户明确恢复后的接续关口为三方完整维修及适用静态 READY、根类型与受影响 CPU/race，再独立生成／源审冻结、真实 GPU／HTTP／保存重开。
2026-10-26：最新已验为[0.16.0／R15特殊地形热作者受支持闭环](ACCEPTANCE-0.16.0.md)。完整War3真实渲染1:1与KKWE真实编辑目标尚未完成，现已按用户最新要求停止目标与计划；下列缺口仅保留交接参考，不在当前执行。

[R14深浅水闭环](ACCEPTANCE-0.15.0.md)及更早已验范围继续有效，原计划/报告与封存材料保持形成时字节。

当前 [R15／0.16特殊地形热作者](R15-SPECIAL-AUTHOR-PLAN.md)已通过受支持闭环：真实category-C有序place/remove/reset、显式TypeID方向/V3原子位移、层变化自动清退、28B/Native/0x8000后继Build、水岸浪PRE2及历史/恢复/canonical尾保存。普通B桥top、完整GUI射线和全图offset仍为独立全局未完成范围（当前不执行），本阶段不新增SurfaceQuery。

R15结果以[根最终汇总](../tmp/r15-20261026/root-coordination/acceptance-r4-final/summary.json)及[0.16.0验收报告](ACCEPTANCE-0.16.0.md)为准：十包CPU/race各91主（26新＋65直接旧）/118子、0skip，唯一受控Vulkan六copy＋一次实际旧无图包/十控点通过且六图已看。真实客户端main八phase五图、新PID一图、off六phase两图全部通过，根逐张看过八图；唯一Save与完整独立审计通过。r4只修独立引用/助手和维护，沿用未变产品源的r3 CPU/race/GPU与同一EXE，不虚构重跑。

## 当前基线

0.16.0已测EXE为20042752B、SHA256 `f1e5a11e903862e39966c8e82b35a9b83181d061aad612c7be91548c5e96eb11`；实际来源为实现HEAD`39c8ebbef6590e737bdb10324519cd9672c3d4c5`加已录32项dirty修复、2080项构建选源。功能执行指纹`207ac8c66f69ff21c6c673e217ee48ee0666cdb32b1ed08eca7a22db9ee81b8b`保持；提交前唯一verify脚本LF规范化后，最终716项指纹为`d75ce631f43ded0899f2320b48db5e1491047ae103cea91f4627c088f0cd91c5`，其余715项及全部构建选源原字节保持，见[等价证明](../tmp/r15-20261026/root-coordination/final-source-equivalence-r0/summary.json)。同字节封存manifest不替代原构建来源。

已验能力及限制以 [D-01](RENDER-BEHAVIOR.md)、[D-02](EDIT-SAVE-DEPENDENCIES.md) 和各版报告共同阅读。完整 V3 与原生整帧等效仍未完成；原资料中的规则、产品合同、真实图像和零售客户端对照分别记账。

当前停工与恢复约束以[停工交接](HANDOFF-2026-10-26-R16.md)为准，旧 Sol/Astra 来源不追改；人员切换 r2 只保留历史，不授予继续施工或 Astra 使用权限。

## 阶段施工与提交节奏

1. 固定 A/B/C 只读审计原生证据、当前源码、直接依赖与资源，提出有限且完整的下一模块；现行入口先消除旧状态套叠。
2. 落盘阶段计划，冻结来源、字段/运算、作者与运行态、跨 owner 接口、路径白名单和改动到验证映射，由根审定后整批实施。
3. owner 完成本批全部源码、合同、资源/宿主接线及适用语法/格式静态核；根审源并把计划与完整实现保存为第一提交，明确功能尚待集中验收，计划不单独提交。
4. 根集中执行直接相关CPU/race、必要GPU、HTTP/MCP新帧、保存审计与重开；收齐失败后由各owner完整修复、再集中直接复验。修复与验收完成后保存第二提交，不穿插无关全量套件。
5. 当前维护说明随相应实现/验收检查点提交，不独立meta提交；由根串行Git核暂存白名单，不push/tag、不改写历史或覆盖封存产物。此前已封存阶段保原形成时节奏。

本报告、修复与验收随第二检查点一并保存，提交身份以Git记录为准；封存使用已测EXE同字节并由manifest记录。历史R14的分批72主与原关闭限制仍见[0.15报告](ACCEPTANCE-0.15.0.md)，不以当前来源追改。

## 所有权与跨层闭包

| owner | 完整职责 |
|---|---|
| A（停用） | 原生数学与纯核、editdoc 作者/历史/保存/派生计划、observe HTTP/MCP；受信规则和完整 before/after 的预提交检查 |
| B（停用） | 渲染资源、局部 Apply、调度/旧 flight/恢复、真实帧身份与必要 GPU 合同；构建及版本 PE 接线 |
| C（停用） | 冷资源及来源、能力清单、app 单一队列/桥接/生命周期、宿主、版本常量与现行文档 |
| 根 `/root` | 范围/接口裁定、源审、集中验收与串行 Git；不代写开发或维护文件 |

当前全部 owner 已停止并退休。用户明确恢复后仅以 GPT-6.1 Sol/max 重新分配固定三角色，不恢复旧代理或使用 Astra，不派生；历史交付来源不追改。长期所有权见 [AGENTS](../AGENTS.md)，每阶段仍需白名单，跨界实现归类型 owner。

完整模块必须闭合“资源与有效输入 → 作者事务 → 全部直接派生 → 局部渲染 → 历史/恢复 → 写集/独立审计/冷开”。作者已提交后渲染失败保作者；缺少必需消费者时在提交前明确拒绝，不用静态替身或删效果冒模块完成。

## 尚未完成的路线

下列是当前缺口，不是对既有能力的重置；先后顺序由完整直接依赖核定，不机械沿用旧版本计划。

| 范围 | 当前边界与实施门 |
|---|---|
| 其余地形工具与组合 | 完整528F30组合及未覆盖的混合作者语义仍需完整模块。当前已有含Noise的五种高度工具、干陆层级、荒芜和坡道不重复列为未实现 |
| 未覆盖的水与地形组合 | 深浅水、普通cliff完整水尾、CliffID追加与首型激活已在0.15受支持域通过；其余组合、运行形变、Native未知heap域仍未完成。原盘保全不能补运行未知，不把18行Sha误作同时多类型要求 |
| 未覆盖的特殊组合 | category-C热作者的完整直接链已在[0.16](ACCEPTANCE-0.16.0.md)受支持域通过；未覆盖组合仍需按真实依赖另核。特殊尾不新增普通Angle/Scale/Z，方向由显式TargetTypeID表达 |
| 顶部/桥面与全图变换 | 普通category-B walkable桥面top、完整GUI射线数值语义、全图offset及其它真实空间域仍未完成；不能把普通DOO Angle混进特殊尾，也不作为已审C类作者的虚构前置 |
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
| [0.15.0](ACCEPTANCE-0.15.0.md) | R14深浅水、普通cliff水尾、真实CliffID追加、首水、Native已证域与全部直接闭环 | [R14](R14-WATER-AUTHOR-PLAN.md) |
| [0.16.0](ACCEPTANCE-0.16.0.md) | R15真实category-C热作者、层清退、原序历史/直接Build、水岸浪PRE2及canonical尾保存冷开 | [R15](R15-SPECIAL-AUTHOR-PLAN.md) |

报告、原计划、历次失败、tmp 原始回执和 bin 封存保持形成时原件；旧入口全文可由 Git 追溯，不在现行正文继续嵌套。研究起点见[时点基线](RESEARCH-BASELINE-2026-10-22.md)，其旧“当前”语态不代表当前产品。
