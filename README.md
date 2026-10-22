# Terrain Studio Kaiju V3

V3的长期目标是**完整复刻War3原生渲染与WE编辑**；冲突时优先KKWE可编辑渲染方式。允许从资料充分的完整模块分批实施，但性能不能成为永久省略效果的理由。当前0.2.0完成了R1限定模块验收，尚未达到完整原生等效。

最新已验源码为`33e03439a958b00163eaa3beaa708f71d1560e6e`。Western真实窗口已完成连续高度手势、Ctrl+Z/Y、安全对象变换、最小化编辑后恢复、最大化/还原和浏览拖动；最终两项净编辑经真实GUI SaveAs、独立成员/归档审计及同EXE新进程重开闭环。早期失败、修复与沿用结果按来源保留，见[0.2.0验收](docs/ACCEPTANCE-0.2.0.md)。没有把旧矩阵全部重跑在最终HEAD，也没有FPS或原生像素等效结论。

作者W3E/DOO常驻，热编辑只投递有限delta到持久renderer。R1包括连续Raise/Lower/Plateau/Smooth、普通地表材质/UV/质量选mip/采样/分层alpha、实际资源DNC两槽固定快照和原SavedSHD receiver子链；明确pathing=none且没有未支持派生消费者的已载普通对象可增删、移动、旋转和缩放。固定Stand仍是模型阶段能力，DOO不包含地图单位/物品全场景；未获授权的单位/物品编辑和整游戏UI/脚本模拟不自动加入。

显式预览配置为KKWEEditorD3D8、Quality2、BLP cap512、UV cache0、固定12:00和Fog=None，不冒原生现场默认或实时昼夜；TGA保原尺寸/源mip0，不套BLP折叠。真实冷统计为201988/230400格、19/512可编辑profile，不能将单格计数解读为任意笔刷/松弛/halo范围都可编辑。纹理涂刷、荒芜、WPM/含footprint对象、bshd/模型阴影重新生成、完整动态模型与FX、实时环境、水/岸浪、专用悬崖/坡道等仍在总路线，未被取消。完整模块与合同先实施，再由根集中验证和修复复验。

- [施工计划](docs/CONSTRUCTION-PLAN.md)：R1已验范围、owner与后续完整模块路线。
- [渲染行为表 D-01](docs/RENDER-BEHAVIOR.md)、[编辑保存依赖表 D-02](docs/EDIT-SAVE-DEPENDENCIES.md)：目标规则、阶段能力与待裁决项。
- [研究基线与裁决](docs/RESEARCH-BASELINE-2026-10-22.md)：固定输入清单、原始证据和动态缺口。
- [接口](docs/INTERFACES.md)、[协议与证据](docs/PROTOCOL-AND-EVIDENCE.md)：当前合同与分源验收；[0.1历史](docs/ACCEPTANCE-0.1.0.md)保留中止事实，不回填0.2成功。
- [低层来源](docs/DEPENDENCY-IMPORTS.md)：独立导入范围与许可证。

窗口使用中文原生菜单、模型选择器和Open/SaveAs对话框。先选择经典客户端再打开地图，也可传`-game`、`-map`。浏览左拖旋转、右/中拖平移、滚轮缩放；高度工具支持尺寸/形状和Shift，连续手势一次外层Undo是V3策略，未宣称KKWE外层历史树已经完全对齐。Ctrl+Z/Y已有真实新作业、新帧与PNG恢复证据。SaveAs只写新路径，原地图只读。

“已载”表示CPU准备和目录登记，不等于GPU预热；只有实际曾可见的同模型用于暖编辑观察。冷加载后台进行，未支持原因与数量公开，不按任意对象预算静默丢内容。V3不经过V2 service/mapdoc/terrain.Loader/nativerender链，不复用其可变配置、tmp或bin。

构建入口`scripts/build.ps1`，相关验证入口`scripts/verify-related.ps1`，工具从PATH/配置发现。EXE、冻结主包/PE资源、PNG与SaveAs副本只写`bin/`；日志、诊断和scratch只写`tmp/`，均忽略。内嵌DLL沿EXE邻接释放为V3私有持久资源。单EXE无源码时以安装目录为工作根，或用绝对`-project`指定；`--version`不释放DLL或创建工作目录。

最新[构建回执](tmp/build/r1-production-r4/build-result.json)：CLI/PE 0.2.0，固定版本0.2.0.0，15,222,272B，EXE SHA256 `ad5991d21863c7e2934c0436269cfa8bc25878bf77237354f0421509e6bab40a`。产物位于[独立版本/源码目录](bin/0.2.0/33e03439a958b00163eaa3beaa708f71d1560e6e/r1-production-r4/terrain-studio-kaiju-v3-0.2.0.exe)，未覆盖旧候选。最终验收清单由根在文档独立提交后绑定，不为纯维护重建EXE。
