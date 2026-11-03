# R90 doodad定义比例限定验收

2026-11-03。本批纠正doodad定义比例覆盖字段，并形成定向CPU、正式构建与同场图像检查点。原图Save0；水色、建筑黑矩形及其他未完成渲染仍待处理，整体目标继续进行。

## 来源与改动

- [实施计划](R90-DOODAD-DEFSCALE-FIX-PLAN.md)基线668d206；完整实现c01420ef153f8bea1a1be578daea99fd34b42dd0，根合入后的实际构建source为4c531334e6131567d33944362ab93a0fad11e1e7。后续维护提交不替代该来源。
- doodad读取冻结元数据对应的`ddes→defScale`，destructible保`bsca`；保原SLK默认、typed继承与有限正数校验。没有增加`dsca`兼容别名或新parser。
- DOO.Scale×DefinitionScale现有一次乘法、EffectiveScale与World换轴、作者数据及保存链均未改；接口／D-01合同不变。

## 定向验证

根集中CPU四完整父首遍exit0、0skip：[结果](../tmp/r90-doodad-defscale-20261103/cpu-result-r0.json)、[原始jsonl](../tmp/r90-doodad-defscale-20261103/cpu-r0.jsonl)。

1. `TestSceneImportDoodadDefinitionScaleUsesMetadataField`：真实obj Build→Parse父链继承ddes=.5、忽略dsca、保W3B的bsca；字面非均匀World与作者Placement核一次乘法。
2. `TestR2SceneImportObjectConsumesAuthoritativeRuntimeAngle`。
3. `TestSceneImportCaseInsensitiveModelExtensionAndAxes`。
4. `TestR3SceneImportDefinitionColorUsesActualVariationAndTypedInheritance`。

C实现阶段仅做一次full-off两文件gofmt，退出0；本次没有扩race、全仓、独立GPU门、性能或内存矩阵。

## 正式产品与图像

- [正式构建](../tmp/r90-doodad-defscale-20261103/product-build-r0/build-result.json)readytrue／exit0，实际source4c531，版本0.17.52，依赖不变。PID304268保运行在右下视角，6146条placements，原图只读Save0。
- [同场观察](../tmp/r90-doodad-defscale-20261103/visual-product-r0.json)completed；三张同旧机位[PNG](../bin/0.17.52/acceptance/render-errors-r90-r0/)由根逐张查看。
- 原先异常高的三棕榈不再出现；南侧巨岩／棕榈整体尺寸接近用户正下参考，右下绿色地板与圈纹更清楚。这是本场观察，不冒逐像素或全类型一致。
- [单项真实API](../tmp/r90-doodad-defscale-20261103/profile-target-r0.json)确认D01H的DefinitionScale=.1、Readytrue、Error空；[原W3D字段](../tmp/render-compare-20261103/palm-fields-source-r0.json)同为ddes=.1，解释旧比例1相对实际定义放大10倍的问题。
- 早期D06O=.5及另四type未命中真正目标，不能代替D01H证据；A的有界对象／高度结果由根归档在本轮lanes/tree-scale-trace，保形成时来源。
- 水仍棕橙，建筑仍有黑矩形；不能将尺寸修复或地板更清楚表述成两项视觉问题全部解决。

## 边界与后续

本轮未运行编辑／保存／恢复矩阵，没有新增HTTP作者变更或Save验收；原CPU与实际图像范围各自成立，不外推完整渲染或性能达标。

旧90fa PID312288由根核身份后停止、WaitExit并仅移除其自有base，见[记录](../tmp/r90-doodad-defscale-20261103/previous-stop-r0.json)。C实现worktree已归档并正常NoForce移除，见[c-merge记录](../tmp/r90-doodad-defscale-20261103/c-merge-r0.json)。

A全部自有分析前缀已实归档至本轮lanes/tree-scale-trace，其新worktree正常NoForce移除，见[a-archive记录](../tmp/r90-doodad-defscale-20261103/a-archive-r0.json)。[本轮9处新GoWork](../tmp/r90-doodad-defscale-20261103/root-work-cleanup-r0.json)逐一正常清成功；此前6处拒绝残留未触碰，不写全仓清理完成。

下一步继续定位水色和建筑黑矩形的真实消费者／绘制链，随后补未完成可见渲染；性能只在修复／实现中穿插。不恢复独立优化深挖，不改原图、FW或GC策略。
