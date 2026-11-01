# R86o：地图加载与纹理内存

2026-11-02。用户继续加载专项并补充War3实开同图约增加200MB的参考；该值不是V3新硬限。基线产品`2e5a086`／诊断`1ab2b14`，本轮实际构建`e83501a7452bf53b67eea7b37d4e2dc02962cb69`。纹理待登记副本优化已过限定验证，内存下降、正式加载时长未改善；结果见[限定验收](ACCEPTANCE-R86o-MEMORY-LOAD.md)，不表述整体目标完成。其它覆盖路线与worktree保持暂停，状态只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 基线与口径

根以新PID11332完成空服务→首次Open→同进程重开，采自然Windows内存及诊断GC前后Go stats／heap；原件为[memory-baseline-r0.json](../tmp/r86o-memory-load-20261102/memory-baseline-r0.json)。下表Windows为GC前快照，Go live为GC后HeapAlloc，均列原始字节：

| 阶段 | WorkingSet | PrivateBytes | GC后Go live |
|---|---:|---:|---:|
| empty早期样本 | 17,678,336 | 52,674,560 | 2,397,632 |
| loaded | 2,807,832,576 | 3,310,616,576 | 1,129,914,000 |
| reopened | 2,979,151,872 | 3,475,869,696 | 1,171,093,184 |

empty是在观察服务就绪时即测，尚未单独等所有GPU初始化；其GC后Windows样本为38,830,080／71,663,616字节，不能冒相同GPU初始化终点或与War3相同内存口径。Windows总量、Go live、pprof采样及显存分别看，不相加；GC只为诊断采堆，不作为产品强制GC修复。

[loaded-flat](../tmp/r86o-memory-load-20261102/loaded-flat.txt)／[loaded-cum](../tmp/r86o-memory-load-20261102/loaded-cum.txt)的inuse_space总1081.07MiB，jpegToRGBA413.49MiB、FW CreateTexture373.86MiB合计72.83%，优先追这两处的实际来源与副本；cloneClassicGeometry17.53MiB非本轮优先。重开采样1083.48MiB、Go live约1.171GB，与首次接近，不能据单次差额判泄漏；累计调用栈与flat也不重复相加，不预报可释放全部采样字节。

## 完整实现合同（本轮限定副本优化已验）

以[B稿最上“最终审定候选”](../tmp/r86o-memory-load-20261102/b-plan.md#最终审定候选内联所有权标记与原位纹理目录)取代其历史草案；[C源证](../tmp/r86o-memory-load-20261102/c-plan.md)只支持成功出口与共享正文事实，不纳CPU纹理共享提案。[真实inventory](../tmp/r86o-memory-load-20261102/profiles-texture-r0/texture-import-r0.jsonl)为646 keys／443,619,652像素字节，其中modelSampler455 keys／376,990,940字节；跨wrap重复仅524,284字节，99次已有key重复decode约42MB也暂不纳。停止低占比几何／PRE2候选，先做最大FW登记副本；不预报373MiB必省。

唯一新增Go入口为`TakeSceneModelTextures(scene InitialScene) InitialScene`：只设置InitialScene包私有inline所有权标记，零分配、无目录／描述符复制。调用表示scene纹理目录、mip描述符及像素backing的所有旧别名转只读；未Take的普通Open仍原eager复制隔离。C仅在`Prepare`、`PrepareWithProfile`、`PrepareRecovery`各自全部尾校验成功后Take，恢复须先核完整来源／保序及天气／cliff尾；失败不移交。

B把原`sourceTextures map[AssetKey]bool`原位改为`map[AssetKey]TextureAsset`。可信且`SamplingExistingModel && ModelSampler`的未登记项持asset强引用，其它eager项／首用成功项保key、值清零；shade只看exists。renderer独立保活到真实登记或Close，原B报价按TextureAsset真实value布局预付；不新增opaque对象、pending目录、C信用字段或全局cache，不让sceneCold leaf回指整份纹理源。清B持有值不等于其它owner已释放原像素。

冷Open仍按原顺序核key／重复／sampler与原flags选级，仅对原FW实际选中的mips做等价冷校验，未选高mip不新增拒绝；完整逻辑资源／mip／身份保留。第一次实际绑定才调原FW CreateTexture，成功缓存有效ref后清B持有值；零ref不得进入binding／packet。普通mesh、天空、PRE2、RIBB、贴地image／splat全部实际入口接通，保原draw顺序、旧页／flight／lease与退休，不改FW／frame／completion。

首用FW冷登记／目录错误由Open移至真实首用帧，沿既有`RecoverRequired=true`和同Doc原recover；不吞错、不主动重试、不伪造完成。selected mip坏值仍冷拒，保存写集／原包保护、同Doc来源／时钟与旧资源保活不变。不删mip／降分辨率或画质、不省模型／效果，不以强制GC或200MB参考作硬预算。

## 精确写集

| owner | 产品路径 |
|---|---|
| B | `internal/render/types.go`、`internal/render/model_material.go`、`internal/render/renderer.go`、`internal/render/resources.go`、`internal/render/model_pages.go`、`internal/render/sky.go`、`internal/render/pre2_material.go`、`internal/render/ribbon_material.go`、`internal/render/terrain_shade.go`、`internal/render/cliff_recovery.go` |
| C | `internal/sceneimport/import.go` |

B测试仅新增`internal/render/model_texture_lazy_r86o_test.go`及适配既有`internal/render/renderer_r3_gpu_test.go`、`internal/render/renderer_r16_gpu_test.go`、`internal/render/ribbon_gpu_contract_test.go`；最后一份仅补R16 G00／G01真实非空PRE2 q24、有效ref与对应Run断言。C不新增测试或reflect标记镜像测试。实施为11产品／4测试／4合同文档，与完整实现一起保存第一检查点；owner仅gofmt，根随后集中验证，实际来源与结果见末节及限定验收。当前收口只维护本计划、施工表与新增验收报告，接口合同未变。

## 直接验证与实测

根沿现完整off环境按包集中CPU120秒／race360秒，全部子项，不扩全仓矩阵。B九完整父：

1. 新`TestR86oModelTextureOwnershipAndLazyBinding`
2. `TestR3RendererClassicPersistentDefinitionAndSourceTokens`
3. `TestR3RendererRecoveryColdBaseCatalogAndOwnership`
4. `TestR13PRE2PureAndMixedSources`
5. `TestR16RibbonPureMixedSourcesAndStaticLayerBindings`
6. `TestR85bSkyRunsFirstWithOwnUniformAndEye`
7. `TestRendererSingleSamplerBindings`
8. `TestR2ShadowBitmapFailureFreezeAndRetirement`
9. `TestR84GroundSplatMeshAtlasDrawAndValidation`

C只沿两个旧父：`TestR32SceneImportGameShoreRequestsSlotsAndRecovery`（`shore_game_r32_test.go`）、`TestR3SceneImportLogicalSourcesKeepEncounterOrderAndRecoverCatalog`（`classic_resources_test.go`），核真实Prepare／Recovery，不新建镜像断言。

真实GPU仅两完整父：`TestR3RendererActualVulkanClassicPipeline`、`TestR16RibbonActualVulkanStripMaterialsFlightsAndRecovery`，分别在上述R3／R16夹具完整scene构造后、`startGPUScene`前显式Take。R3自建输入无文件hash，R16仅沿path／size／mtime；R13旧GPU入口计算来源文件SHA，本轮不执行、不迁移且不在测试白名单。R16 G00／G01合有ordinary／RIBB与须新增实证的非空PRE2，G02的mesh／PRE2已截断，不冒覆盖；`fresh := scene`只改对象／状态／环境，不写textures。新CPU父须真实覆盖所有改动绑定入口、普通Open写入隔离、成功值清零但key保留、选级校验、真实失败恢复／旧lease，不能把parse成功冒绘制。

R16事前冻结：triple ID134，G00安全点(142,210)为白(255,255,255,255)；G01点(174,210)由白粒子z256、f=256/400及雾RGB(10,20,30)独立算得(167,170,174,255)，容忍3。历史图只证明输入可达，不当新验证结果，不从新got回填预期。

R16本次输出根随`app.Version`（0.17.52），原0.17.0封存输入与mtime不动。

根新同源产物按同一空窗口→map口径采自然Windows与诊断GC后Go heap／pprof，分别评价；核冷首帧、首次转相机触达先前未登记资源、同进程重开与两PNG。原图Save0，不预填内存／墙钟收益。完整实现后owner仅一次off gofmt，不类型编译、函数或产品；根统一CPU／race＋两GPU。

## 2026-11-02限定结果与下一步

实际源`e83501a`：11完整父CPU／race与R3／R16两GPU完整父全部通过；正式构建成功。首次Windows统一取loaded.windowsBeforeGC：WorkingSet2,807,832,576→1,977,995,264、Private3,310,616,576→2,532,888,576字节；GC后Go live1,129,914,000→807,094,664。FW待登记拷贝堆采样373.86→60.86MiB，after JPEG仍402.86MiB，不相加不同口径或把诊断GC当产品优化。

诊断冷首帧41.625→38.203秒／重开47.703→50.031秒；正式新PID270744冷41.547／重开48.344秒，对上一正式38.593／45.875未改善。正式新Doc／新帧、首次相机rev2远景与三个PNG已记录，根看cold／far，Save0、产品保持可见。根源记录`?? nul`无产品diff，后置维护不替构建源；命令、结果及未跑范围见[限定验收](ACCEPTANCE-R86o-MEMORY-LOAD.md)。

本轮只收口纹理待登记副本优化，未达用户200MB参考或加载速度目标。下一步候选仅压缩保留模型BLP1-JPEG与cliff账集合CPU，尚未审定／授产品，不列已实现。其它覆盖路线与worktree保持暂停。

本轮`tmp/r86o-memory-load-20261102/`上限64MiB。本次owner只维护计划／当前表／验收报告，不运行Go／测试／产品／Git，不清理、派生或触及config／文件hash／原PE新采。
