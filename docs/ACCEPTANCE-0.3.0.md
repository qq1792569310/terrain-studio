# 0.3.0 / R2验收记录（进行中）

2026-10-23维护。本批普通地表纹理笔刷、四层pathing/footprint编辑保存及固定bshd链已完成整批源码开发并进入集中验收。**首轮CPU/race两项原失败已在26ca3b29窄复验通过；实际GPU单门与production r1构建通过，但首次真实Western Open在BTtw/6完整寻路定义门失败。C本次冷定义窄修源码/合同已齐、运行待验；尚未执行编辑、SaveAs审计、新PID重开及最终保护核对，不构成0.3.0整体完成或封存交付。**当前已验封存版本仍为[0.2.0 / R1](ACCEPTANCE-0.2.0.md)。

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
| `TestR2PathingArchiveWholeGridPreservesUnknown` | A定位未知成员夹具的路径分隔符与实际归档寻址不一致；仅测试夹具修复已提交`8c71a3a0daa64eb580d13bdebad5535840756614`。已在26ca3b29窄CPU/race通过，首轮失败保持 |
| `TestR2ShadowBitmapFailureFreezeAndRetirement` | B定位旧成功receipt仍应保留，原测试却期待nil；仅测试断言修复已提交`5940fcbb91880d4b4ebcaf58974db08e3eea6960`。已在26ca3b29窄CPU/race通过，首轮失败保持 |

两项修复已由根源审并分别保存，生产代码未变；26ca3b29只复验这两个主合同，CPU/race各2主2子通过、0失败/跳过、来源保持，见[CPU](../tmp/verification/r2-repair-cpu-r0/summary.json)/[race](../tmp/verification/r2-repair-race-r0/summary.json)。未重跑首轮95个已通过主合同及实际GPU，也不覆盖首轮失败。

## 首次真实Open失败与本次冷定义修复

来源26ca3b29、[production r1](../tmp/build/r2-production-r1/build-result.json)，EXE为15,503,360B，SHA256 `8e05b787257c6fdd662cd1b0061fa2391998419c0170cb55bab19a33b9336119`。PID156668实际打开原Western后报“完整寻路对象BTtw/6的类型/footprint/walkable定义未知”；[原状态/作业](../tmp/acceptance-0.3.0/gui-r0/cold-open-failure-r0.json)显示DocID空、rev0、无场景/编辑。窗口随后正常关闭，[exit.json](../tmp/acceptance-0.3.0/gui-r0/exit.json)为exit0/crash0；未SaveAs。

获准只读[原资料诊断r1](../tmp/r2-20261023/c-integration/cold-definition-audit-r0/result-r1/cold-definitions.json)SHA256 `79b45160edb8f3d2713b27779e653aeba9ed55b8051edd07c0f61e7b8ad6d4f0`：512条完整扫描，原图及4客户端归档前后SHA保持，Errors=[]。地图覆盖DestructableData.slk为42,792B/SHA `e130aa2b7a77692c518f68e22511c2510051cdd6180e1c403a945e699ba59119`，walkable列存在而BTtw行省略单元，W3B/W3D明确缺失。92条destructible中86条（42个TypeID）同类省略、6条显式合法整数；420条doodad中41条shadow省略属原适配已接纳情况。未发现非空非法数字或所需列缺失。

[其余required字段离线汇总](../tmp/r2-20261023/c-integration/cold-definition-audit-r0/required-fields-r0.json)SHA256 `ab6b9754ecd96e020e796a1dd0c98dce0534a09a1c40c2f46cbb79303eb155cd`：17地表51整数、YSha height=-0.7/impassable=0、18纹理权重与DeepLevelPathing=52均有效。这只是原资料解析，不是修复版成功打开。诊断r0曾把Doodads/Doodads.slk误写为DoodadData.slk而未完成汇总，原件保留；r1仅校正独立助手路径，不冒产品故障。

本次C仅对“destructible行存在且walkable列已声明”的空/省略单元采纳V2参考零默认；非空int32、合法覆盖优先、坏类型/缺列/坏读仍严格。pathTex/pathTexDeath与shadow省略的既有解释不变，没有整表merge或客户端补单元。源码和四个直接主合同已齐，尚未运行相关CPU/race、构建或新候选；真实新Open及后续门仍待根集中执行，来源边界见[施工计划](CONSTRUCTION-PLAN.md)。

## 尚未执行与完成边界

下一集中门为本次冷定义修复相关CPU/race与新候选、真实Western窗口/新纹理及对象编辑的新revision画面、UndoRedo、暖恢复与局部资源诊断、唯一新路径SaveAs、独立完整W3E/DOO/WPM写集审计、新PID重开及最终输入保护。原地图只读，SHA256基线为`62aa60a66f802d79567d9600913f75ee75a12af90f7e728340c426515404bfee`。

WPM期望须在保存前绑定DocID/revision冻结完整selector3纯cells；该值来自产品只读API，独立助手验证头部/整grid序列化和成员保全，不能冒独立原生重算算法。bshd保原3bit热历史，暖恢复和新文档冷重开可能有不同原生端点，不强制不同状态PNG相同；RuntimeAngle不作为DOO磁盘字段。规则详[协议与证据](PROTOCOL-AND-EVIDENCE.md)。

本轮只验R2限定完整模块及直接依赖，不声明完整War3/KKWE 1:1、原生像素oracle、FPS或所有地图能力已达成。完整动态主网格/材质与clock等仍按总路线紧接R3，不把当前固定Stand或未实现消费者永久化。
