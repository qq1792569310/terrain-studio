# R86x：冻结几何借用与客户端地表紧凑编码

2026-11-02。维护基线`aebf963`，继承产品`ef4b35b6260d1590f571043eabcc64a166676bb9`，原`?? nul`保留；维护HEAD不替实际source，[R86w报告](ACCEPTANCE-R86w-GROUND-FIRST-USE.md)不改。根已审定、整批授权实现，待集中验收；goal仍active，仅渲染／编辑，保持既有组合，其它覆盖／KKWE／worktree暂停。

## 冻结几何的显式只读借用

A新增`BorrowGeometry() ClassicGeometry`：返回结构值、共享冻结嵌套正文，调用者禁止写或append；Go不强制只读，靠明确合同及本批全部生产调用源审，沿既有TextureView／Take模式。原ExportGeometry深拷保留，冻结定义／compiler ABI／Key／字段不变；定义原强引用／source／snapshot及slice保活，不删data或建新owner／池／逐项防写getter架构。

B的modelGeometry改Borrow，validateModel复用同helper；modelGPU.data结构保留、全部生产读者只读，sky／恢复沿helper覆盖，仅修正旧“独占／深导出”注释。C的classic_resources材质只读消费者改Borrow并修旧注释；原exportUpper及4／6倍保守Open报价保持，不冒实际常驻或runtime预付。

A原冷所有权父核独立字面／地址共享／input及Export变动隔离／Borrow零分配，不写borrow。B核真实Open不同Key共Definition的底层共享与旧包；R29故意异GEOS试件先Export自有body，保原冲突断言。旧同源heap的r86w-clone-callers.txt中15.46MiB均经Open／registerClassicGeometry，不能与必要compileClassicGeo19.18相加或全预报收益。

## 经济客户端ground保选中原级编码

仅已满足现rawCap+M<P的新经济ground BLP1-JPEG，且已锁定客户端源：ResourceSource.Source为实际归档路径，非空且不等于map，不是字面client。原完整全部mips冷解／坏尾／来源／旧Key先完成；map／空来源／非经济／stock／非JPEG／多级cliff原路。

新独立小backing只复制160B固定头＋共享JPEG头＋所选scan；清16偏移／长度表后只填原sourceMip槽，保width／height／flags／sourceMip。DecodeMip不依赖连续MipCount，runtime仍仅解选中原级，沿原Take／Getters，不新增API或source类型，不改源文件／SHA／Save写集。

R=rawCap，Q为紧凑backing长度（固定make同cap）；仅Q<R且剩余额度够Q+M才分配，先另预付Q+M；兑现实际source＋descriptor，退旧P及metadata差额，inputKept=0、外层退全H。额外峰值不足或Q>=R仍当前整raw路径，不新增资源失败或切换；M仍256＋descriptor、原256MiB域不变，不双扣。实际cap／原级退款与来源／去重保持。

## 精确白名单

| owner | 产品 | 测试 |
|---|---|---|
| A | `internal/war3/mdx/classic_definition.go`、`internal/war3/mdx/classic_definition_types.go`（后者注释） | `internal/war3/mdx/classic_definition_test.go` |
| B | `internal/render/model_definition.go`、`internal/render/model.go`、`internal/render/model_classic.go`、`internal/render/cliff_recovery.go`（后两者仅注释） | `internal/render/model_geometry_lazy_r86v_test.go`、`internal/render/model_uv_r29_test.go` |
| C | `internal/sceneimport/classic_resources.go`、`internal/sceneimport/cliff_textures.go` | `internal/sceneimport/cliff_textures_test.go`、`internal/sceneimport/cliff_budget_test.go` |

合8产品／5测试，配套本计划／施工表／INTERFACES／D02四文档。C R3材质父及其它现有回归文件只执行不改，不添镜像父；客户端输入沿真实r8Archive→gamedata.Open链，覆盖源级0／1、共享头／大JPEG裁取、旧Key／来源／去重／map原路／坏尾、Q+M恰差一及Q>=R、原级退款／实际cap账。

## 根集中验证

CPU120秒／race360秒，仅9完整父及全部子项：

| 包 | 完整父 |
|---|---|
| mdx（2） | `TestR3ClassicDefinitionColdOwnershipAndAllLayers`、`TestR3ClassicSampleConcurrentDefinitionAndGlobals` |
| render（4） | `TestR86vClassicGeometryFirstUse`、`TestR3RendererClassicPersistentDefinitionAndSourceTokens`、`TestR3RendererRecoveryColdBaseCatalogAndOwnership`、`TestR29GameDefaultUVTextureMatrixEntriesAndSnapshots` |
| sceneimport（3） | `TestR6SceneImportCliffOriginalMipsAndSourcesRemainWhole`、`TestR6SceneImportCliffBudgetPrecedesDecodeCloneAndRegister`、`TestR3SceneImportColdDefinitionRetainsHiddenLayersAndReachableTextures` |

GPU180秒仅原`TestR3RendererActualVulkanClassicPipeline`；新Ground GPU仅保ef4来源、不冒本源。紧凑Ground原级像素由C独立CPU及正式原图cold／reopen／far承证，不造镜像GPU fixture。

完整实现第一检查点后，根集中上述验证、production／main-only heap各构建、原图新PID三PNG＋自然Windows／heap各一次；默认无新CPUprofile／全仓／FPS／HTTP编辑Save／KKWE，Save0。tmp/r86x-cold-source-sharing-20261102上限128MiB，先诊断停清临时base再正式、不并行观察，bin/0.17.52新source槽，旧诊断保来源；验后三维护另存。

三owner完整后各一次full-off gofmt，无自行Go／test／build／run／Git／清理／派生／config或文件hash，根统一操作。根已审定、整批授权实现，待集中验收，唯一状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。
