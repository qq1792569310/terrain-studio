# 0.3.0 / R2验收记录（进行中）

2026-10-23维护。本批普通地表纹理笔刷、四层pathing/footprint编辑保存及固定bshd链已完成整批源码开发并进入集中验收。**首轮CPU/race各有两项原失败，测试修复已提交、窄复验待执行；实际GPU单门与production构建通过，尚未执行GUI、SaveAs审计、新PID重开及最终保护核对，不构成0.3.0整体完成或封存交付。**当前已验封存版本仍为[0.2.0 / R1](ACCEPTANCE-0.2.0.md)。

## 来源与源码交接

| 项目 | 本轮身份/出处 |
|---|---|
| 施工计划 | `7a79ead8a44616431cfaa054ea6da12baea3321d`；[范围与验收映射](CONSTRUCTION-PLAN.md)、[接口](INTERFACES.md)、[编辑保存依赖](EDIT-SAVE-DEPENDENCIES.md) |
| A作者/历史/pathing/observe | 开发提交`8be14eb34939ff83de65a0b86db0c31dc9de3a1b`；[最终30路径](../tmp/r2-20261023/a-edit/implementation-files-r0.json)、[最终交接](../tmp/r2-20261023/a-edit/implementation-ready-r0.md) |
| C资源/桥接/宿主 | 开发提交`ccfbfde3d698d7ff4ddc9ed4df3bcb442ca23f18`；[最终路径、合同及助手清单](../tmp/r2-20261023/c-integration/implementation-ready-r0.json) |
| B渲染/构建入口 | 开发提交`a1eae82a8580f24956a33291b8ed0f30d0b23ffb`；[最终源码与精确选择器](../tmp/r2-20261023/b-render/implementation-ready-r2.json) |
| 首轮共同运行来源 | `532ccdb35592e51112c1750bdb94f9f560c8847f`；FW`7f68f14cca44633ca5b85c2193262bd2bedddab8`、libs`14ec049b64064ce7a2abd4679acbd2b5b00ba3ae`。这是下列回执绑定来源，不冒后续修复已复验 |

## 已执行门

| 门 | 实际结果与范围 | 回执 |
|---|---|---|
| CPU首轮 | 选中97主：95通过、2失败、0跳过；116子通过；7包中5通过、2失败；源码前后保持，整组`ready=false` | [r2-cpu-r0](../tmp/verification/r2-cpu-r0/summary.json) |
| race首轮 | 同样97主：95通过、2失败、0跳过；116子通过；7包中5通过、2失败；源码前后保持，整组`ready=false` | [r2-race-r0](../tmp/verification/r2-race-r0/summary.json) |
| 实际Vulkan | `TestR2RendererLocalTexturesAndBitmapShadow`：1主通过、0跳过，覆盖局部纹理/固定影子、延迟旧包及新owner暖checkpoint＋未Apply尾部恢复；不是原生完整帧像素oracle | [r2-gpu-r0](../tmp/verification/r2-gpu-r0/summary.json) |
| production r0 | 构建、CLI/PE版本核对通过，源码前后保持；未启动GUI | [构建回执](../tmp/build/r2-production-r0/build-result.json) |
| 输入保护起点 | 原图及6项V2保护文件与既有基线匹配，`configContentRead=false`；仅是本轮验收前保护，最终复核尚未执行 | [protected-inputs-before-r0](../tmp/acceptance-0.3.0/protected-inputs-before-r0.json) |
| 独立Save助手 | `save-audit-r2`编译通过，`executedTool=false`；没有执行prepare/audit，也未生成真实保存结论 | [save-audit-build-r0](../tmp/acceptance-0.3.0/save-audit-build-r0/build-receipt.json)、[输入规格](../tmp/r2-20261023/c-integration/save-audit-r2/README.md) |

CPU与race是同组合同的两种运行方式，不相加为194个独立主合同；GPU单门不替代实际地图GUI。原始stdout、stderr、失败及覆盖错误保留在各回执目录，不因静态定位而改写。

候选[EXE](../bin/0.3.0/532ccdb35592e51112c1750bdb94f9f560c8847f/r2-production-r0/terrain-studio-kaiju-v3-0.3.0.exe)为15,503,360B，SHA256 `2681b10183ea8768ed8301d37502909ddd12f9c37cfa936ca3ccf78b6d742cf8`；CLI/PE为0.3.0，固定版本0.3.0.0。它是待窗口验收候选，不能按一次构建称发布完成。

## 两项原失败与修复状态

| 原失败主合同 | 静态定位与当前状态 |
|---|---|
| `TestR2PathingArchiveWholeGridPreservesUnknown` | A定位未知成员夹具的路径分隔符与实际归档寻址不一致；仅测试夹具修复已提交`8c71a3a0daa64eb580d13bdebad5535840756614`。窄CPU/race复验待执行，首轮失败保持 |
| `TestR2ShadowBitmapFailureFreezeAndRetirement` | B定位旧成功receipt仍应保留，原测试却期待nil；仅测试断言修复已提交`5940fcbb91880d4b4ebcaf58974db08e3eea6960`。窄CPU/race复验待执行，首轮失败保持 |

两项修复已由根源审并分别保存，生产代码未变；根仅计划复验这两个主合同的CPU/race，不重跑首轮95个已通过主合同及实际GPU。提交不等于运行通过，窄复验结果须另列来源，不覆盖首轮失败。

## 尚未执行与完成边界

下一集中门为两项修复复验、真实Western窗口/新纹理及对象编辑的新revision画面、UndoRedo、暖恢复与局部资源诊断、唯一新路径SaveAs、独立完整W3E/DOO/WPM写集审计、新PID重开及最终输入保护。原地图只读，SHA256基线为`62aa60a66f802d79567d9600913f75ee75a12af90f7e728340c426515404bfee`。

WPM期望须在保存前绑定DocID/revision冻结完整selector3纯cells；该值来自产品只读API，独立助手验证头部/整grid序列化和成员保全，不能冒独立原生重算算法。bshd保原3bit热历史，暖恢复和新文档冷重开可能有不同原生端点，不强制不同状态PNG相同；RuntimeAngle不作为DOO磁盘字段。规则详[协议与证据](PROTOCOL-AND-EVIDENCE.md)。

本轮只验R2限定完整模块及直接依赖，不声明完整War3/KKWE 1:1、原生像素oracle、FPS或所有地图能力已达成。完整动态主网格/材质与clock等仍按总路线紧接R3，不把当前固定Stand或未实现消费者永久化。
