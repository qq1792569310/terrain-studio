# Terrain Studio Kaiju V3

独立的 Warcraft III 1.27 地图预览与编辑器：画出地形上的各类对象与效果，并让外部 AI 通过 HTTP／MCP 做 KKWE 地形编辑器能做的编辑。视觉与 War3 大体一致即可，不以逐位／逐像素复刻为目标；能用 Go／现代渲染做得更简单更快的地方直接采用。

当前阶段是综合性能优化，在保持整体视觉效果的前提下改善加载／保存、实际 FPS、内存与编辑延迟；渲染和编辑能力仅随优化就近完善。轮次、版本、进行中的批次和最近验证只维护在[施工计划顶部状态表](docs/CONSTRUCTION-PLAN.md#当前状态)；各版限定范围与实际构建来源见[验收索引](docs/CONSTRUCTION-PLAN.md#已验阶段与原件索引)。总目标仍未完成。

## 已有能力

| 范围 | 内容与限制 |
|---|---|
| 地形作者 | raise／lower／plateau／smooth／noise 五种高度笔刷（含 135 水／邻水约束）、raw `edit.Height`、地面纹理与变体（表外ID自动追加）、`terrain.palette` 地面／崖表增换删、干陆荒芜置清、普通 cliff 五算子与完整水尾、deep／shallow（含坡道、岸、水、崖边格）、native／composite 坡道、Nothing／Unnothing 边界、组合笔刷；荒芜格可改高度；`terrain.global` 整图或矩形 smooth／randomize／offset；`shadow.bake` 按当前地形与装饰物显式重算 war3map.shd |
| 特殊地形 | category-C 有序 Place／Remove／Reset、显式 TargetTypeID、层清退与 canonical 特殊尾保存 |
| 装饰物／可破坏物 | 全定义类型目录与 `profile.prepare` 按需暖准备，Add／Remove／Update（位置、角度、缩放、Variation、Flags 低三位），Life 只保全；非固定 Z 条目随地形编辑贴地、Add／Update 的 Z 由地面派生（固定 Z 位保持作者 Z），新放置默认 Flags 2 |
| 模型导入与物编 | `model.import` 导入外部 MDX／MDL 及引用依赖，或引用地图／客户端已有模型，自动创建装饰物／可破坏物类型；默认装饰物，返回 TypeID 后用 `edit.Add` 放置。资源与物编共用作者历史及保存；不创建单位／物品物编，[调用示例](docs/PROTOCOL-AND-EVIDENCE.md#导入模型并创建装饰物)，实际验证状态见施工计划 |
| 区域与地图镜头 | W3R／W3C 增改删、分页读面、历史与保存；区域天气同步到已开启的地图天气预览 |
| 地图尺寸与可玩区 | `map.resize` 四边扩缩、`map.bounds` 改可玩区，整场景冷重建并清空历史；w3e／w3i／doo／Units.doo／w3r／w3c／shd／wpm 按规则重排，图外对象删除；war3map.j 的 `SetCameraBounds` 跟随新镜头边界，起点会落到可玩区外时拒绝 |
| 单位／物品 | `unit.edit` 增改删（位置、朝向、玩家）、`GET /v1/units`、新类型经 `profile.prepare` 按玩家队色准备；保存写 `war3mapUnits.doo`。模型／队色／PRE2／RIBB、按地形派生 Z 与跟随、影子随增删改、暖恢复与冷建。不改物编属性；起始位置可移动，同改 W3I 与脚本 `DefineStartLocation` |
| 地形显示与材质 | 普通地面、水与岸浪、cliff／ramp、荒芜、特殊地形的局部派生；局部 BuiltPalette 与延迟维护 |
| 模型与效果 | 经典动态网格、PRE2／PREM／RIBB、附件树、视觉事件、无网格 LIGHT／UBR 提供者、默认可替换纹理 |
| 环境与显示 | 天空、天气、TABLE／VERTEX 雾、显式 DNC 日时、模型与 FX 局部灯、地表／水／UBR 受光、type0 对象影子 |
| 编辑与保存 | HTTP／MCP 单一队列、CAS／memo、一手势一条历史（`brush.stroke` 一次调用完成一笔）、Undo／Redo、recover 暖恢复；保存只写真实变化成员，未改成员与 512B 前缀保全，同 EXE 新进程冷开 |
| 性能度量 | 真实成功 Present 累计／FPS 与 GUI 实时显示；正常 FPS 与 Token／pose 分列，候选落实情况见[性能对照](docs/CONSTRUCTION-PLAN.md#性能候选与现有实现对照) |

剩余缺口（全图水位、桥面承载等）见[施工计划未完成路线](docs/CONSTRUCTION-PLAN.md#尚未完成的路线)和 [R90 编辑范围](docs/R90-KKWE-EDIT-SCOPE.md)。

## 使用与构建

显式预览配置为 KKWEEditorD3D8、Quality2、BLP cap512、UV cache0、实际 DNC 两槽固定 12:00 与 Fog=None；不冒现场默认或实时昼夜。

窗口提供中文原生菜单、模型／纹理选择、Open／SaveAs 对话框与浏览操作。外部 AI 通过有界 loopback HTTP／MCP 编辑和观察，界面内不内置聊天；接入方式见[协议与证据](docs/PROTOCOL-AND-EVIDENCE.md)。新增编辑能力与验收走 HTTP／MCP，不扩 GUI 编辑控件。

打开地图时优先使用显式指定或会话已选的客户端目录，否则从 Warcraft III 注册表、地图祖目录和常规安装目录自动发现；GUI 找不到时再手选。标准归档按 War3Patch→War3xLocal→War3x→war3 优先读取，其余同目录 MPQ 仅补充缺失资源，地图内资源仍优先。

构建入口为 [scripts/build.ps1](scripts/build.ps1)，工具从 PATH／明确配置发现，build work 与对象进入本版 bin 下的新 go-work 槽。EXE、冻结资源、PNG 和 SaveAs 副本只写 `bin/<version>/`；日志、诊断和 scratch 只写 `tmp/`，两者均被 Git 忽略。单 EXE 离开源码后以安装目录为工作根，或以绝对 `-project` 指定；`--version` 不释放 DLL 或创建工作目录。原地图与客户端只读，不共享 V2 的可变配置或输出。

“已载”表示 CPU 准备与目录登记，不代表 GPU 预热。冷加载后台进行，实际未支持的原因和数量公开；不以任意对象预算静默丢内容。

## 开发与证据入口

- [开发约定](AGENTS.md)：接手顺序、分工、流程与保护规则。
- [施工计划](docs/CONSTRUCTION-PLAN.md#当前状态)：唯一当前状态表、批次结论、参考资料采用／拒绝记录、性能对照与验收索引。
- [接口](docs/INTERFACES.md)、[协议与证据](docs/PROTOCOL-AND-EVIDENCE.md)：当前源码入口与验收层次。
- [渲染行为 D-01](docs/RENDER-BEHAVIOR.md)、[编辑保存依赖 D-02](docs/EDIT-SAVE-DEPENDENCIES.md)：现行渲染与编辑／保存合同。
- [R90 编辑范围](docs/R90-KKWE-EDIT-SCOPE.md)：KKWE 编辑操作清单、证据与差距。
- [研究基线](docs/RESEARCH-BASELINE-2026-10-22.md)、[低层来源](docs/DEPENDENCY-IMPORTS.md)：历史研究裁决、导入范围与许可证。

各轮计划（`docs/R*-PLAN.md`）与验收报告（`docs/ACCEPTANCE-*.md`）保形成时原文，只作历史与来源查询；旧版 README 的逐轮摘要可由 Git 追溯。验证须按当轮计划核定入口和适用范围，旧工具（如只适用于 R16 的 `scripts/verify-related.ps1`）不直接套用到当前 HEAD。
