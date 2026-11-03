# R90 doodad定义比例字段修复

2026-11-03。基线668d206dd9979764342be9ef824f8fbd761ef8f5；根已审定最窄字段选择并授权完整实现，本检查点待根验证。唯一阶段见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

- 冻结[客户端元数据](../tmp/r2-20261023/c-integration/cold-definition-audit-r0/result-r1/02-Doodads_DoodadMetaData.slk)第132–141行明确`ddes→defScale`，类型`unreal`；现import以`prefix+"sca"`误查doodad的`dsca`。
- 产品只改`internal/sceneimport/import.go`字段选择：doodad读`ddes`，destructible保`bsca`。沿用SLK默认、原物编继承与typed数值处理、现finite／正数校验；不加别名、parser或防御机制。
- `ObjectFor`现有DOO.Scale×DefinitionScale一次乘法、EffectiveScale及World换轴不变；不改作者、编辑、保存或接口／D-01合同。
- 测试仅`internal/sceneimport/r2_resources_test.go`新增`TestSceneImportDoodadDefinitionScaleUsesMetadataField`：真实obj Build→Parse父链继承ddes=.5、忽略dsca、保bsca，并用独立字面非均匀World及Placement原值核一次乘法。
- 文档仅本计划及施工表顶部；四文件为完整白名单。实现与计划同一中文提交，明确待根验证；C只做一次full-off gofmt及静态diff／暂存范围检查，不运行Go测试、产品或性能。
- 根集中CPU四完整父：新增父、`TestR2SceneImportObjectConsumesAuthoritativeRuntimeAngle`、`TestSceneImportCaseInsensitiveModelExtensionAndAxes`、`TestR3SceneImportDefinitionColorUsesActualVariationAndTypedInheritance`。不扩race／全仓／性能／内存矩阵。
- 根按实际构建同场图像验收，原图只读Save0；旧90fa／8480图像及测试来源保持，不冒本批已构建或已通过。自有tmp≤32MiB，不触config、文件hash、第三方、旧wt或清理。
- 根r4探针已见D06O的ddes=.5，但该模型高度仍不足解释用户所指巨棕榈；A继续有界定位。本修复独立纠正已证字段错误，不等同超大树根因闭合或两项渲染错误已修。

当前代码与窄测试已完整实现；两Go文件唯一一次full-off gofmt退出0，完整继承既有22项环境及TEST目录，未执行测试。尚待根定向CPU及实际图像结果；后续验收另存，不预填通过。
