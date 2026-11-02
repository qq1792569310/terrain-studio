# R86p：模型JPEG保留与单次维护计量

2026-11-02。本批完整实现及实际构建源为`6cfb511defc5e6cf4aa976b6e026831e818a2149`，根集中定向验收已通过，无测试后产品修复；后置维护提交不替产品来源，原`?? nul`保留。比较基线为R86o实际产品`e83501a7452bf53b67eea7b37d4e2dc02962cb69`，其[已封验收](ACCEPTANCE-R86o-MEMORY-LOAD.md)不改。两项加载／纹理内存限定优化已验，用户整体目标尚未完成；用户加载／内存主线继续，KKWE及其它覆盖worktree暂停，状态见[当前表](CONSTRUCTION-PLAN.md#当前状态)，结果见[本批验收](ACCEPTANCE-R86p-LOAD-MEMORY.md)。

## 模型编码源与单场景解码额度

classicTexture仅对明确`.blp`＋BLP1＋KindJPEG考虑编码保留：先完整冷解码，沿原完整RGBA及全sampler算旧Key，保所有级／尺寸／顺序与坏源白替代。仅`len(encoded)<全部RGBA总len`才移交胜出raw，释放该候选RGBA；新建小mip描述符保宽高、Pixels=nil，不改原Levels，仅带新私有源者可如此。其它格式、天空冷RGBA及不合经济条件的tiny／1×1仍原路。不路径重读／全局cache／降画质／丢mip／强制GC或新增硬限。

B拥有TextureAsset私有`*modelJPEGSource`（raw＋workspace），唯一构造器与只读接口为：

```go
func TakeModelJPEGTexture(asset TextureAsset, encoded []byte, decodeWorkspace uint64) TextureAsset
func (asset TextureAsset) ModelJPEGAllocation() (identity any, bytes uint64)
func (asset TextureAsset) ModelJPEGDecodeWorkspace() uint64
```

构造器只消费C已全解／已算旧Key候选；原encoded所有旧别名转只读。Allocation返回私有owner identity及源对象＋encoded backing真实bytes，mip描述符仍由原账独立计；无源nil／0，不暴露raw。Take场景沿R86o唯一首绑定点仅decode实选原级，再原FW CreateTexture；未Take但带私有源的普通Open仍同步decode＋eager复制，原RGBA分支／首用错误／有效ref／旧lease退休保持。

C只在billModel／effectColdCounter原本已计RGBA的FX／shore等tracked纹理处换计编码，保持原账域；纯Classic原不进1GiB effectColdCounter，不借此扩接纳域，仍归原renderer／Prepared目录。最终Prepared.Scene.Textures的全部源求单场景最大decodeWorkspace；沿既有modelTextureHeaderQuote累加此前选级RGBA，取各级retained／workspace报价的实际最大峰值。modelColdCredit.keep发布前counter.add该max，沿现credit持至最后Close，currentColdCounter每credit只计一次，旧renderer与新后台Prepare共同计。预留不是物理常驻，可能影响原联合门，不新增上限。

## 单次M内精确增减计量

A仅在一次prepareSchedule／M栈内建可增减计量器：before固定登记一次，current及真实pinned／borrowed／executions按引用保留；同receipt指针止步，仅0↔1更新叶allocation(address,bytes)。current精确Owned包含与before共享正文，live保原exclude-before语义，不拿live填Owned；sealM／checkPeak／Stage切根共用该次计量，删根释放指针。目录／增长仍先预付并计真实scratch容量，不跨M、不加State／Plan字段、不跳预算；最终Retained独立union一次。

依据既有f5诊断，allocationSet.insert＋receiptSet.find共8.63 CPU秒／59.48样本约14.5%，不保证是墙钟多数。保原地形来源、writer／consumer与错误原子性；不顺带改其它纯核候选。

## 精确白名单

| owner | 产品 | 测试 |
|---|---|---|
| A | `internal/war3/cliff/state.go`、`internal/war3/cliff/schedule.go` | `internal/war3/cliff/state_union_r87c_test.go`、`internal/war3/cliff/schedule_reference_test.go` |
| B | `internal/render/types.go`、`internal/render/model_material.go`、`internal/render/renderer.go`、`internal/render/resources.go` | `internal/render/model_texture_lazy_r86o_test.go`、`internal/render/renderer_r16_gpu_test.go` |
| C | `internal/sceneimport/classic_resources.go`、`internal/sceneimport/model_budget.go`、`internal/app/model_cold_credit.go`、`internal/app/effect_resources.go` | `internal/sceneimport/classic_resources_test.go`、`internal/sceneimport/ribbon_budget_test.go`、`internal/sceneimport/ribbon_recovery_test.go`、`internal/app/ribbon_lifecycle_test.go` |

合计10产品／8测试；施工合同四文档为本计划、施工表、INTERFACES、D02。C不新增mirror父；旧4×4 JPEG不进经济分支，使用更大、已知多mip输入核真实经济分支。计划与完整实现已由根保存为`6cfb511`第一检查点，集中验证后仅本计划／施工表及新验收报告作后置维护，接口合同不变。

## 根集中直接验证

按包CPU120秒／race360秒，完整父及全部子项，不全仓／FPS矩阵，共13父：

| 包 | 完整父 |
|---|---|
| cliff（4） | `TestR11RampTopologyDependenciesSurfaceAndCOW`、`TestR11RampSpecialGroundStageIndependentBits`、`TestR21NativePathingPhysicalPassPolicyAndBuildOrder`、`TestR87cMemoryUnionMatchesMapWalk` |
| render（4） | `TestR86oModelTextureOwnershipAndLazyBinding`、`TestR3RendererClassicPersistentDefinitionAndSourceTokens`、`TestR3RendererRecoveryColdBaseCatalogAndOwnership`、`TestRendererSingleSamplerBindings` |
| sceneimport（4） | `TestR3SceneImportColdDefinitionRetainsHiddenLayersAndReachableTextures`、`TestR3SceneImportFormatPriorityAndCorruptReadStayDistinct`、`TestR16SceneImportRibbonCreditBeforeReadAndDecode`、`TestR16SceneImportRibbonRecoveryCatalogAndOwnedCopies` |
| app（1） | `TestR16ControllerRibbonCrossDocOwnersAndWarmRecovery` |

A扩独立map oracle核增减／alias／重复根／borrow退出／少付；B／C核旧Key与全flags不变、完整原级像素、经济分支、原tracked域及逐credit单次max额度、失败原子／暖尾／旧新owner共存，不回填got。

GPU180秒仅沿R86o的`TestR3RendererActualVulkanClassicPipeline`／`TestR16RibbonActualVulkanStripMaterialsFlightsAndRecovery`，不跑R13文件hash门。R16在既有夹具构造后，把PRE2 ID134所用1×1 white原资产换成测试生成白JPEG封装BLP1：先decode逐字核RGBA等于原冻结white，再TakeModelJPEGTexture／TakeScene，保尺寸／Key／全flags／顺序。此为B构造器直接覆盖，C经济政策不因此放宽；不改oracle文件／G00／G01独立expected，不从GPU got回填，不能等价构造须报告。R3保原Take回归，不冒新JPEG绘制覆盖。

根新同源正式构建，同图冷首帧／重开／首次远景实际帧与PNG；主函数唯一overlay沿同空服务→首次Open→同进程重开采自然Windows与诊断GC后heap。基线／诊断／正式产品口径分开，不相加Windows／Go／VRAM，不预填内存或时长收益；原图Save0，保存写集不变。

本轮`tmp/r86p-load-memory-20261102/`上限64MiB，根工具复用既有入口。owner完整实现后仅一次完整off gofmt，类型／函数／产品／Git由根集中操作，不清理／派生／触及config或文件hash。

## 限定验证结果

实际源`6cfb511`的13完整父CPU／race全过（render4＋sceneimport4＋app1＋cliff4，无FAIL／SKIP），R3／R16两GPU完整父全过。R16白JPEG先逐字核RGBA等价，再实际进入PRE2首绑定断言；五PNG保存在`bin/0.17.52/acceptance/r86p-gpu-r0/`。正式与唯一main overlay诊断构建均成功，0.17.52新源使用独立产物槽，未封存／tag／push。

正式PID219692冷首帧26.046秒、同进程新Doc重开30.719秒，对R86o的41.547／48.344秒明显改善；旧加载Step／pose各0，远景cameraRev2／token10／error null，三PNG齐，根已看cold／far整体构图一致，Save0、产品保持可见。诊断独立口径为24.516／31.141秒，不与正式startup计时混表。

同口径诊断loaded自然Windows WS由1,977,995,264降至1,335,431,168字节、private由2,532,888,576降至1,884,028,928字节；GC后Go live由807,094,664降至489,262,344字节。重开及其它阶段详见[验收表](ACCEPTANCE-R86p-LOAD-MEMORY.md)。GC仅用于诊断，pprof采样不当逐字总量，Windows／Go／GPU不相加。

加载与内存仍有余量，War3约200MB仅用户参考，未建立同口径达标结论。未跑全仓／FPS矩阵／新CPUprofile／编辑Save／KKWE／其它覆盖，R13文件hash GPU门仍未跑；下一步保持加载主线，候选尚未审定，不把本批限定验收写成全部目标完成。
