# Terrain Studio Kaiju V3

这是独立的新项目，首期计划版本为**0.1.0**。用户已授权实现资料充分的部分；当前仅落地初始计划和接口约定，尚无可运行产品或测试通过结论。

首期闭环：打开原地图→后台解析普通地表与普通MDX固定Stand网格→相机查看→局部升降高度和暖资产摆放→Undo/Redo→实际SaveAs对话框→独立成员核对及新进程重开。首期不实现水、专用悬崖几何、动态骨骼、粒子和动态灯，不声明完整原生等效。

- [施工计划](docs/CONSTRUCTION-PLAN.md)：模块owner、交付顺序和改动对应验证。
- [接口约定](docs/INTERFACES.md)：常驻编辑文档、持久renderer和宿主桥接的边界。
- [协议与证据状态](docs/PROTOCOL-AND-EVIDENCE.md)：拟观察字段、时序、失败语义及尚未验证事项。

V2仅作只读参考和低层代码来源；本项目不经过V2的service/mapdoc/terrain.Loader/nativerender链。配置、工作目录、runtime及连接发现均采用V3独立身份，不能复用V2的可变文件。

构建工具从PATH或已配置位置发现，具体命令在产品实现和工具入口完整后记录。所有构建/资源/PNG/保存副本写`bin/`，日志/诊断/runtime scratch写`tmp/`；二者均忽略。当前阶段不提供虚构的运行命令或可执行文件。
