# Terrain Studio Kaiju V3

这是独立的Terrain Studio Kaiju V3，当前候选版本为**0.1.0**。相关CPU/race与真实Vulkan门已执行；Western已在真实窗口打开，局部高度与已载装饰物摆放/撤销已取得匹配新帧。宿主界面窄修已定向复验并构建r3，真实GUI工具、SaveAs独立审计及新进程重开仍由根验收中，尚不声明首期闭环完成。

首期闭环：打开原地图→后台解析W3E普通地表及DOO普通装饰物/可破坏物固定Stand主网格→相机查看→局部升降高度和已载模型摆放→Undo/Redo→实际SaveAs对话框→独立成员核对及新进程重开。只读DOO不代表单位、物品或所有MDX场景已经显示。首期固定0.65环境＋0.35方向基础光，不实现War3 DNC、雾、阴影、荒芜替换、水、岸浪、专用悬崖几何、动态骨骼、粒子和局部灯，不声明完整原生等效。

窗口使用系统中文菜单、装饰物筛选窗和真实Open/SaveAs文件对话框。先选择包含war3.mpq的经典客户端，再打开地图；命令行也可提供`-game`和`-map`。浏览时左拖旋转、右/中拖平移、滚轮缩放；工具菜单选升高/降低后单击地表，选择已载装饰物后单击摆放，编辑菜单提供撤销/重做和画面冷恢复。保存只写本项目bin中的新副本。

“已载模型”指CPU资源已经准备并登记，FW仍可能在首次实际可见引用时上传；不等于GPU预热完成。冷加载在后台解析并显示阶段/错误，不按任意对象预算悄悄丢内容。模型原BLP有效连续mip保留，TGA无原mip则单层；附带未支持效果与不可画对象公开原因及数量。

- [施工计划](docs/CONSTRUCTION-PLAN.md)：模块owner、交付顺序和改动对应验证。
- [接口约定](docs/INTERFACES.md)：常驻编辑文档、持久renderer和宿主桥接的边界。
- [协议与证据状态](docs/PROTOCOL-AND-EVIDENCE.md)：拟观察字段、时序、失败语义及尚未验证事项。
- [0.1.0验收记录](docs/ACCEPTANCE-0.1.0.md)：逐轮来源、失败与修复、已测范围和当前待验门。
- [低层导入来源](docs/DEPENDENCY-IMPORTS.md)：逐文件源/导入SHA与运行库许可。

V2仅作只读参考和低层代码来源；本项目不经过V2的service/mapdoc/terrain.Loader/nativerender链。配置、工作目录、runtime及连接发现均采用V3独立身份，不能复用V2的可变文件。

构建工具从PATH或脚本显式参数发现，入口为`scripts/build.ps1`，根集中运行的相关验证入口为`scripts/verify-related.ps1`。构建目录采用`bin/0.1.0/<来源SHA>/<独立运行名>/`，构建主包/资源/PNG/保存副本均写`bin/`；内嵌DLL沿EXE邻接释放为私有持久资源。日志/诊断/运行scratch写`tmp/`；二者均忽略。开发时自动找V3仓根；独立单EXE没有go.mod时以安装目录为私有工作根，也可用绝对`-project`指定。`--version`不提取DLL或创建工作目录。当前r3候选来源`354ec1b908ca81b6fd195e3617769ba121075129`，CLI/PE为0.1.0，构建身份见[实际回执](tmp/build/foundation-production-r3/build-result.json)；未以普通FPS或跨语义对比宣称性能净益。
