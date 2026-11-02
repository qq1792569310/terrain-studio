# R86q：成功纹理请求缓存前移

2026-11-02。本批已审定并授权完整实现，待根集中验收。主树HEAD为`5a5969f`，实际继承产品为`6cfb511defc5e6cf4aa976b6e026831e818a2149`，原`?? nul`保留；维护HEAD不替产品来源。[R86p已封验收](ACCEPTANCE-R86p-LOAD-MEMORY.md)不改，其它覆盖／KKWE／worktree继续暂停，唯一当前状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 依据与功能合同

根已采main-only诊断，来源5a5969f／同产品6cfb511：`tmp/r86q-load-cache-20261102/baseline-cpu-{flat,cum-500,fork}.txt`，29.63秒窗口共41.69 CPU秒，classicTexture5.89／textureLevels5.22／PlanMaintenance11.36 CPU秒，resourceFork仅0.02 CPU秒；包含项不相加，不冒GPU耗时。仅实施成功未替代请求缓存前移，大规模delta-journal不实施，原fork回退保持。

缓存键为规范化base＋完整sampler flags，值只存原content key／胜出扩展／ResourceSource。首次仍沿TGA→BLP优先、完整原mip解码及旧Key计算。后续命中先检查取消，沿原modelRead元数据预扣后补当前modelStage.sources，恢复胜出来源记录；按本次request／rawFlags／replaceable重算LogicalSource。完整asset从i.textures复用，含R86p私有JPEG源，不复制像素或改变内容Key。

只缓存成功且未替代的结果；missing／bad substitute／I/O／取消／credit失败仍走原路且不cache。范围仅单次Prepare及其现有nested-fork，新的Prepare重新解析；新map沿原fork复制／接纳及既有fork信用公式计量，nested或外层失败按原fork整体退回，来源与信用不泄漏。缓存不进Prepared／sceneCold，最后模型请求完成后清除；不跨Open、不加全局cache／文件热监测／新hardlimit／防御层或像素Key版本。

## 精确白名单

| 类别 | 路径 |
|---|---|
| 产品（4） | `internal/sceneimport/import.go`、`internal/sceneimport/classic_resources.go`、`internal/sceneimport/shore_resources.go`、`internal/sceneimport/model_budget.go` |
| 测试（2） | `internal/sceneimport/classic_resources_test.go`、`internal/sceneimport/ribbon_budget_test.go` |
| 文档（4） | 本计划、`docs/CONSTRUCTION-PLAN.md`、`docs/INTERFACES.md`、`docs/EDIT-SAVE-DEPENDENCIES.md` |

仅在旧父增加真实业务断言：资源读次数、多mip／JPEG私有源复用、differentFlags隔离、逐请求LogicalSource、TGA优先、取消及失败fork的来源／信用；不新增字段镜像父。不改B／FW／shader、作者／Save写集／clock／recover／lease，原图Save0。

## 根集中验证

sceneimport仅以下5完整父及全部子项，CPU120秒／race360秒；不扩全仓／FPS矩阵：

- `TestR3SceneImportColdDefinitionRetainsHiddenLayersAndReachableTextures`
- `TestR3SceneImportLogicalSourcesKeepEncounterOrderAndRecoverCatalog`
- `TestR3SceneImportFormatPriorityAndCorruptReadStayDistinct`
- `TestR16SceneImportRibbonCreditBeforeReadAndDecode`
- `TestR32SceneImportGameShoreRequestsSlotsAndRecovery`

不另重跑GPU夹具，6cf旧GPU结果只保原来源，不冒新源通过；本轮图形路径由同图新源正式冷首帧／同进程新Doc重开／首次远景新帧及PNG承证。根复用R86p构建／加载／内存main-only入口，同图墙钟与自然Windows＋诊断heap按原口径分别记录，不预填收益、不将诊断GC当产品优化。

`tmp/r86q-load-cache-20261102/`上限64MiB。计划与完整实现一起第一检查点，集中验证后维护检查点；owner仅一次完整off gofmt，不Go类型／函数／产品／Git／清理／派生／config或文件hash，根统一集中操作。本批已审定并授权完整实现，待根集中验收。
