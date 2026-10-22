# Terrain Studio Kaiju V3

V3的长期目标是**完整复刻War3原生渲染与WE编辑**；冲突时优先KKWE可编辑渲染方式。允许从资料充分的完整模块分批实施，但性能不能成为永久省略效果的理由。当前0.1.0是基础阶段，并未达到该全量目标。

最近已构建的0.1.0源码为`3186c260a97d7787a43c3a5717aed4071420ca3e`。r4候选已在Western取得预热新帧；用户提供新研究后验收中止，清理撤销回原作者状态并退出。快捷键只有相关CPU/race通过，**尚无真实快捷键通过、SaveAs审计或新PID重开结论**。见[阶段验收记录](docs/ACCEPTANCE-0.1.0.md)。

0.1.0已实现常驻W3E/DOO作者状态、普通地表和固定Stand主网格、局部高度与已载装饰物/可破坏物摆放、历史、相机、原生菜单/选择器与有界本地观察。固定0.65环境＋0.35方向光不等于War3 DNC；动态模型、附件/粒子/灯、原生雾/阴影、水/岸浪、专用悬崖、荒芜替换等仍在总路线中，不能将当前省略当作最终能力。只读DOO不代表单位、物品或全部MDX场景已显示；未获授权的单位/物品编辑和整游戏UI/脚本模拟不自动加入。

R1计划已由根保存为`c69b437f`，版本0.2.0源码实施中，相关运行验收尚未执行：连续Raise/Lower/Plateau/Smooth；原生普通地表材质/UV、质量选mip、采样、分层alpha、已知DNC与保存SHD叠加子域；明确pathing=none且无未支持派生消费者的已载普通对象增删/移/旋/缩；有序输入和最小化/resize/resume。显式目标为KKWEEditorD3D8、Quality2/cap512/UV cache0、固定12:00及运行时Fog=None，不冒当前原生现场默认或实时昼夜。纹理涂刷、荒芜、含footprint对象、bshd/动态投影和完整动画等保留后续完整模块。整批源码与合同齐备后，由根集中相关验收；不逐小改测试。

- [施工计划](docs/CONSTRUCTION-PLAN.md)：当前候选、owner与后续完整模块路线。
- [渲染行为表 D-01](docs/RENDER-BEHAVIOR.md)、[编辑保存依赖表 D-02](docs/EDIT-SAVE-DEPENDENCIES.md)：目标规则、阶段能力与待裁决项。
- [研究基线与裁决](docs/RESEARCH-BASELINE-2026-10-22.md)：固定输入清单、原始证据和动态缺口。
- [接口](docs/INTERFACES.md)、[协议与证据](docs/PROTOCOL-AND-EVIDENCE.md)：区分0.1历史证据与0.2源码合同，源码完成不冒运行通过。
- [低层来源](docs/DEPENDENCY-IMPORTS.md)：独立导入范围与许可证。

当前窗口使用系统中文菜单、模型选择器和Open/SaveAs对话框。先选择经典客户端，再打开地图；也可传`-game`、`-map`。浏览左拖旋转、右/中拖平移、滚轮缩放。已测的菜单Undo与鼠标操作不能替代尚未验成的Ctrl+Z。实际GUI状态和已知失败均按阶段记录。

“已载”表示CPU准备和目录登记，不等于GPU预热；只有实际曾可见的同模型用于暖编辑观察。冷加载后台进行，未支持原因与数量公开，不按任意对象预算静默丢内容。V3不经过V2 service/mapdoc/terrain.Loader/nativerender链，不复用其可变配置、tmp或bin。

构建入口`scripts/build.ps1`，相关验证入口`scripts/verify-related.ps1`，工具从PATH/配置发现。EXE、冻结主包/PE资源、PNG与SaveAs副本只写`bin/`；日志、诊断和scratch只写`tmp/`，均忽略。内嵌DLL沿EXE邻接释放为V3私有持久资源。单EXE无源码时以安装目录为工作根，或用绝对`-project`指定；`--version`不释放DLL或创建工作目录。

当前[r4构建回执](tmp/build/foundation-production-r4/build-result.json)：CLI/PE 0.1.0，14,873,088B，EXE SHA256 `947d8b80b2d28baffb0d003a3a2bf3aab830c9c564ee3d4708df332b405a8456`。这是中止验收候选，不是完整V3发布或整体性能结论。
