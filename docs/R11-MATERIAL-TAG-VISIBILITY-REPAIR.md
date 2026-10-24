# 0.12.0本版相关验收通过；本检查点后暂停（2026-10-25）

[最终验收报告](ACCEPTANCE-0.12.0.md)及[根实际汇总](../tmp/r11-20261024/root-coordination/material-tag-final-concentrated-results-r0.json)确认本版已知阻断关闭：CPU/race本轮各6主／6子／3包全过，保143旧实际来源合并149唯一主；不是本SHA全149重跑。唯一GPU20copy＋4nocapture、HTTP15阶段／12PNG、一次Save／独立审计／同EXE新PID均通过，产品实际来源0cab8fb及精确身份见报告。

保存逻辑写集以P13 SaveReceipt为据，离线字节审计另核八非写成员与512B前缀；其层次声明false不等于失败。当前八文档仅短前置，以下历史正文按形成时保留，不据旧“待验”段落否定本次结果；原像／字节后缀及Git LF说明见[C交付](../tmp/r11-20261024/c-final-acceptance-r1/handoff-r1.md)。

本报告随正式验收提交保存；按用户要求，该检查点后由根暂停目标，不开展0.13；实际暂停状态由任务记录确认。固定三人池保持、不派生。完整V3／原生1:1仍未完成，旧路线属于暂停后范围，不作当前待办，取消的GUI编辑不恢复。本次文档维护不重建或重跑产品。

## 本次最终验收维护前形成时原文（以下完整字节与顺序保持）

# 0.12.0 材质标签与控制像素可见性修复计划

日期：2026-10-25。当前仅授权新增本计划，根审定并提交后另授A/B完整实施；未运行本批Go、工具、GPU或HTTP，不预填修复通过或未来提交身份。固定A/B/C同一Sol/max池继续复用，根负责协调、集中验收和串行Git。

## 1. 已知事实与本批目标

[最近集中记录](../tmp/r11-20261024/root-coordination/direction-and-http-concentrated-results-r0.json)保留实际来源：CPU/race共148唯一主已按各来源通过，非当前SHA全148重跑；唯一GPU实际G00–G03提交、完成、复制并通过控制点，G04复制后像素不符，整主尚未通过。HTTP r2只完成P00/F00和十个格式负例，无地形编辑或保存；同Doc错CAS为202后原Job failed，产品按现有协议拒绝，原助手误期待同步409。[全新r3助手](../tmp/acceptance-0.12.0/http-helper-repair-r3/ready-manifest-r3.json)已完整静态交付，尚未实际HTTP。

根与[A独立原体／几何核验](../tmp/r11-20261024/a-gpu-control-visibility-r0/conclusion-r0.md)区分两个问题：

- 原62D9A0正常primitive的材质tag直接保存index，角mask独立；现`ground_publication`的`(index<<4)|mask`会将合法index15/mask0误造为F0，被真实消费者跳过。正常tag须为0F，越表stock0保FF，原空组F0语义保持。
- 原52个控制点中，仅G04两点被更近的ground/cliff三角遮挡；其余50点本次静态核未找到严格前景。这不是产品渲染通过。修独立选择算法并另出可见性证明，不能把实际黑色回填为expected，也不能靠换点掩盖tag产品偏差。

## 2. 精确实施边界

| owner | 预定路径 | 必须完成的改动 |
|---|---|---|
| A | [ground_publication.go](../internal/war3/cliff/ground_publication.go) | 正常tag=index；保stock FF、独立CornerMask、variation、旧built-palette与缓存时序。 |
| A | [types.go](../internal/war3/cliff/types.go) | 仅补字段中文注释，不新增字段或第二套协议。 |
| A | [state_test.go](../internal/war3/cliff/state_test.go)、[material_reference_test.go](../internal/war3/cliff/material_reference_test.go) | 原主订正正常tag期望；核index15/mask0和mask15均0F，旧越表缓存FF、纯append不提前重绑及旧根保全。 |
| B | [terrain_ramp_test.go](../internal/render/terrain_ramp_test.go)、[renderer_r11_gpu_test.go](../internal/render/renderer_r11_gpu_test.go) | 现G15以合法Texture variation7→0触发真实重建，核tag0F/mask0与实际draw；只对像素偏差用Errorf汇总，身份、几何、资源、票据及读回错误仍Fatal。 |
| B | [verify-related.ps1](../scripts/verify-related.ps1) | 将新像素目录与原fixture目录分开，保native／pixel双SHA事前门及唯一GPU选择器。 |
| B | 新`tmp/r11-20261024/b-acceptance-fixture-r3/`九文件 | 完整保留r2来源，当前预定改main.go、raster.go、README.md并增加独立generate-pixels；三JSON必要语义修订待B列明、根确认冻结。 |
| C | 本新计划与已冻r3 HTTP助手 | 本次不前置七当前文档，不改产品／测试／地图或独立金值。 |

B的脚本字段、工具参数、三JSON是否需要语义修订及逐名相关主，由根接收B精确清单后冻结；本表不提前授产品实施，不把形成中方案记为已完成事实。B生产`terrain.go`保持，作者算法、保存写集、预算、native维护顺序、Scope/Coverage与帧因果门保持。新工具九文件为main.go、generate.go、audit.go、resources.go、raster.go、expected-r0.json、catalog-r0.json、gpu-cases-r0.json、README.md；旧r0–r2全件不覆写，数值与来源不得从got反推。

## 3. 独立像素输入与输出

generate-pixels只读[原事前冻结输入](../tmp/r11-20261024/root-coordination/frozen-independent-gpu-inputs-r0.json)对应的111个原模型、完整GEOS和原expected／catalog／gpu-cases，按同投影、viewport、作者态与实际发布几何独立求深度。固定候选顺序同时满足三角内部距离与无严格前景条件，不能只测目标内部距离。G04原两三角没有安全候选，须按原候选列表继续选择可见控制面，并记录目标primitive、重心、边距及所有遮挡判定。

输出必须是全新目录中的r1像素参考与visibility-proof，根在首次消费前审读并冻结长度／SHA。保原r0参考、失败图像与所有源输入；不调用产品decoder／renderer，不读取GPU got或截图生成expected，不重取归档或重建原地图。20copy＋4nocapture、52控制点、111模型范围及主41点几何分层不扩；其余50控制点和既有独立源保持，G15测试变体0单独说明，不称所有作者正文完全相同。

## 4. 直接相关检查与执行次序

A侧明确五个既有主／两包：`cliff.TestR6CliffHeightMaterialAndStampCompatibility`、`cliff.TestR11RampPaletteEpochAndDeferredFallbackReference`、`cliff.TestR6GroundPublicationReference`、`cliff.TestR10TopologyColdRebuildAndPublicationReference`、`editdoc.TestR11TerrainScheduleColdScopeOrderAndPNStages`。前两主补／改断言，后三主为真实publication直接回归；承载新增断言的主不等于全部生产影响。根待A/B完整实现按实际调用合并冻结CPU/race逐名集合，未受影响通过保原来源，不机械全148重跑，不新增主或普通FPS矩阵。

1. 根提交本计划后另授A/B整批实现，三路完整静态READY前不执行任何功能验证；全部旧证据和失败原件保持。
2. 根审完整diff、实际影响和工具来源后串行保存模块；发现生产tag变更后，按实际修复来源新构建0.12.0 EXE。旧15ead EXE只属历史，不能作为最终验收产品。
3. 根构建全新r3独立工具，仅生成新像素／证明并先审定冻结，再运行直接相关CPU/race及唯一GPU完整20copy＋4nocapture。每项保真实设备提交／完成／复制、Ref／lease、几何与像素证据；汇总像素失败不改成通过。
4. 新产品与整批前置齐备后，由根用[已冻r3 CLI](../tmp/acceptance-0.12.0/http-helper-repair-r3/handoff-r3.md)另起新blank PID及全新record／artifact，完成15phase／12PNG、全289点／4096WPM、真实对应新帧和一次HTTP Save；独立保存审计后，用同一新EXE的新PID冷开。错CAS等待对应失败Job，重放核新Job备忘；后台帧推进不冒失败命令自己的呈现，API接纳不代替新帧。

编译器与工具路径从项目配置或PATH发现；所有执行、产品与验证产物由根按既有bin／tmp规则管理，失败保现场，不自动重试保存或覆写旧目录。当前没有本批功能通过结论；完整结果收齐后再统一维护当期文档。

## 5. 完成边界

完成本批产品偏差与独立参考修复、直接相关验收、保存审计和同EXE新PID后，由根审定并正式提交0.12.0，再暂停当前任务／目标。完整V3和原生1:1仍未完成；不开展0.13或后续模块，取消的GUI编辑不恢复。
