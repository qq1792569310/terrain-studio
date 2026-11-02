# R86z：模型BLP1编码保留与IDCT固定索引累加

2026-11-02。维护基线为`545cda411b20eb76f9b8d447597cfa27f45e6008`，实际继承R86y产品／测试源`dab5f43535d27968584ada3759c8aaf83e1d8f8a`，原`?? nul`保留；维护HEAD不替实际构建source。根已审定本计划及合同、整批授权B／C／C_jpeg_decode实施，集中验收待做；阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。保持既有优化组合，仅服务本项目渲染／编辑，其它覆盖／KKWE及暂停worktree保持。

## 依据与范围

用户交付的`work68_render_resource_execution/docs/01-资源管理全链.md`§3.3／§3.4支持按实际选级消费、资源共享与真实生命周期分域；`war3现代化优化.md`§5的异步、BC及LRU属于优化提案。本轮只借鉴减少冗余RGBA保留和共享不可变输入，不设54MB／200FPS目标，不引入异步占位、GPU压缩、全局缓存、池或游戏模拟。

现`classic_resources.go:747`是唯一带modelStage的textureLevels生产调用，完整冷解及全sampler旧Key先于经济保留，现JPEG分支已具编码移交、真实cap兑现和像素退款；`modelTextureHeaderQuote`与`blp.DecodeNativeMip`已有palette报价／解码能力，不改assets.go或另写decoder。R86x的loaded-flat中decodePalettedMip存活采样10.16MiB、modelPreparationStage／textureLevels 28.68MiB只作候选依据，不是可净省字节；原样本保`tmp/r86x-cold-source-sharing-20261102/`来源。

根已用ignored原型做秒级候选查证，原件为`tmp/r86z-model-blp1-20261102/idct-benchmark-r0.json`／`.log`及其overlay／prototype，actualsource为545cda4且产品未改。`-run '^$' -bench 'Current|Unrolled' -count 2 -benchtime 300ms`整test耗时1.736秒；当前24.67／26.43ns/op、全展开16.68／16.44ns/op，均0B／0alloc，单向量先核floatbits相等。此成本明显低于反复整产品试改，只支持微核候选选择，不是地图收益、产品测试结果复用工具或新增长期benchmark框架；旧dab5的pprof-disasm为exit2／no matches，不据此认定汇编、寄存器或栈搬运原因。R86y加载CPU继续保原source，本轮不再新CPUprofile。

## 模型BLP1的最小接入

沿classicTexture现完整冷解、坏尾、旧RGBA／全sampler Key、去重及来源流程，只将KindPaletted纳入现模型编码保留。JPEG保持既有`len(raw)<Σlen(RGBA)`经济门；新增palette仅在`cap(raw)+256+len(levels)*sizeof(TextureMipRGBA)<Σcap(RGBA)`时移交。256是现source元数据保守上界，新小mip描述符另计；不经济保原RGBA，不裁原级、不降画质、不改Key或Source，不重复边界解析。

统一将私有modelJPEGSource／modelJPEG及通用解码helper改名为modelBLP1Source／modelBLP1和decodeModelBLP1Levels，Go入口为：

```go
func TakeModelBLP1Texture(asset TextureAsset, encoded []byte, decodeWorkspace uint64) TextureAsset
func (asset TextureAsset) ModelBLP1Allocation() (identity any, bytes uint64)
func (asset TextureAsset) ModelBLP1DecodeWorkspace() uint64
```

不留旧JPEG兼容wrapper、不新增格式字段或公开接口字段；C私有modelJPEGWorkspace改名modelBLP1Workspace，真实JPEG SOF报价modelJPEGQuote保名。TakeGroundJPEGTexture及其独立ground资格、单级原sourceMip和旧baseDigest保持，ground／water／TGA／DXT／天空输入范围不扩；相关调用与测试只适配改名。

构造器只消费已全解／已算旧Key候选，encoded所有旧别名转只读；新小mip描述符保完整尺寸／顺序、Pixels=nil，不改原Levels。Allocation只报私有owner与对象／真实encoded cap，不暴露raw。普通未Take Open仍同步解码／eager复制；Take沿现唯一首绑点只解真实selected mips后原FW登记，有效ref才进binding／packet。成功只清本renderer的源引用，Prepared／effect恢复owner可继续持同一编码源，不冒全局释放；首用错误沿原RecoverRequired／同Doc恢复、旧flight／lease与退休。

## 来源、信用与失败边界

保原Size预扣、同源Read与len守卫、仅具体*editdoc.Document专用只读View选择；泛Map／wrapper仍走原读取。源编码lease原子转入modelStage，source及新描述符按真实字节兑现，再按cap退RGBA；transfer信用不足仍原预算失败及整fork回滚，不新增保RGBA降级或白替代。只有明确缺失／textureContentError沿原白替代，I/O／取消／信用错误仍返回；成功未替代请求才进现cache，完整来源及nested成功／外层失败回退保持。

billModel只替换现FX／shore等tracked纹理正文账，纯Classic不扩入effectColdCounter；来源目录与source／descriptor分别真实计，allocation同身份去重及异bytes拒绝保持。modelBLP1Workspace复用现各级header quote，按真实sampler选级、此前级RGBA、描述符和本级解码峰值取max；palette的原级RGBA为w*h*4，既有workspace为0。app沿最终scene取纹理解码／几何workspace单标量max，keep前预付、每credit单计并持至最后holder Close，不当物理常驻；不新建信用或生命周期框架。

## IDCT固定索引展开

C_jpeg_decode仅将现idctDot8的u=0…7循环改为八组固定索引、共64条累加语句，两个调用点保持。每个输出仍按原u顺序、权重及逐项乘加，最后Round、DC／稀疏快路和返回[8]float64保持；不引FMA／对称重组或近似舍入。八次输入读取、64次乘法／累加和数组返回不减少，稠密块仍16次helper调用；源级只减少循环控制和动态u索引，实际地图收益待验。

## 精确白名单

| owner | 产品 | 测试 |
|---|---|---|
| B | `internal/render/types.go`、`internal/render/model_material.go`、`internal/render/renderer.go`、`internal/render/resources.go`、`internal/render/terrain_palette.go` | `internal/render/model_texture_lazy_r86o_test.go`、`internal/render/ground_texture_lazy_r86w_test.go`、`internal/render/renderer_r16_gpu_test.go` |
| C | `internal/sceneimport/classic_resources.go`、`internal/sceneimport/model_budget.go`、`internal/sceneimport/cliff_textures.go`、`internal/app/effect_resources.go`、`internal/app/model_cold_credit.go` | `internal/sceneimport/classic_resources_test.go`、`internal/sceneimport/ribbon_budget_test.go`、`internal/sceneimport/ribbon_recovery_test.go`、`internal/sceneimport/cliff_textures_test.go`、`internal/sceneimport/cliff_budget_test.go`、`internal/app/ribbon_lifecycle_test.go` |
| C_jpeg_decode | `internal/jpegscan/jpeg.go`，仅idctDot8 helper | 不改测试；执行原`internal/jpegscan/jpeg_test.go`父 |

合计11产品／9测试。C的cliff_textures／effect_resources／model_cold_credit及相关ground测试仅适配通用getter改名；R16 GPU文件只作编译所需机械改名，不扩fixture、不替换旧JPEG输入、不执行新R16 GPU门。新增palette合同子放现有ColdDefinition／FormatPriority／RibbonBudget／Recovery父，不新增镜像父或测试框架。配套四文档仅本计划、施工表顶部、INTERFACES对应现段和D02对应现段；旧已封计划／报告保持。

## 根集中验证与观察

完整实现并由根源审保存第一检查点后，按包集中CPU120秒／race360秒，仅10完整父及其全部子项：

| 包 | 完整父 |
|---|---|
| render（2） | `TestR86oModelTextureOwnershipAndLazyBinding`、`TestR86wGroundTextureFirstUse` |
| sceneimport（6） | `TestR3SceneImportColdDefinitionRetainsHiddenLayersAndReachableTextures`、`TestR3SceneImportFormatPriorityAndCorruptReadStayDistinct`、`TestR16SceneImportRibbonCreditBeforeReadAndDecode`、`TestR16SceneImportRibbonRecoveryCatalogAndOwnedCopies`、`TestR6SceneImportCliffOriginalMipsAndSourcesRemainWhole`、`TestR6SceneImportCliffBudgetPrecedesDecodeCloneAndRegister` |
| app（1） | `TestR16ControllerRibbonCrossDocOwnersAndWarmRecovery` |
| jpegscan（1） | `TestJPEGDecodeIDCTPreservesPixels` |

B核独立palette像素、真实selected mip首绑、普通Open隔离、有效ref／失败恢复及旧owner；C核完整原级／sampler／旧Key／来源、经济与不经济分支、真实cap账、credit拒绝、nested回退、同Doc恢复与最后Close额度。夹具用独立字面构造，不从got回填expected；JPEG沿原floatbits／冻结dense oracle／像素和零堆断言，不改旧expected。没有额外GPUfixture，旧GPU保原source；新source图形范围由正式原图cold／reopen／far三PNG与根看图承证，不冒旧GPU已在新源通过。

production与main-only heap各构建一次；先做单诊断cold／reopen的Go／自然Windows与heap观察，确认诊断停止并仅按本轮base实际路径精确清理后，再正式新PID cold／reopen／far三PNG及自然Windows。旧正式PID280000已由根核EXE后停止，记录在本轮`previous-product-stop.json`，旧报告保形成时可见状态。不同source／正式／诊断、自然Windows／GoAfterGC／pprof分别陈述，不相加、不以诊断GC作产品修复；原图Save0，不因单次坏测量回滚既有组合。

`tmp/r86z-model-blp1-20261102/`上限128MiB，`bin/0.17.52/`用新source槽；无全仓／FPS／新CPUprofile／HTTP编辑Save／KKWE，不动暂停worktree、FW flags、GC调参、版本、标签、第三方／gitlink或无关nul。各owner完整交付后仅按根单独授权对各自Go白名单一次full-off gofmt：工具取`tmp/r77-attachments-20261031/root/environment-r0/tools.json`的gofmt字段，逐属性完整继承`tmp/r86j-remove-512m-20261102/environment.json`及TEST_TELEMETRY_DIR／off；不运行其它Go／test／build／run／check.ps1／Git／清理／派生／config读写stat或文件hash。根集中源审／验证与Git，计划与完整实现同存第一检查点，修复／验收另存，不预填来源或通过结果。

## 2026-11-02限定验收

完整实现为`e8cc82f98171b6f0461fed5066e21cdb2def2d67`，测试单修为`c584f55ebef5b0c0b40c21fd71d2c4d704a35e7d`，产品不变。最终10完整父及全部子项CPU／race通过，每模式220个含父PASS行（render159／sceneimport43／app10／jpeg8）。CPU9父保e8来源，仅R16 credit完整父于c584复验；race10父全c584。sceneimport-cpu-r0整命令exit1原件保留，仅另外5完整父保其范围，不把整包写exit0；首因是MDL lease尚存时纹理transfer令Encoded总值下降而非归零，测试探针改严格下降＋Workspace上升，typed拒绝／恰1次／完整回退、expected及产品不改。

production ready=true／exit0与main-only heap构建exit0，实际source均c584，构建时仅原`?? nul`。正式completed=true、far.error=null，cold17.297／reopen22.281／install18.172秒，对R86y单次降3.23%／4.87%，不称稳定A-B或单项贡献；oldLoading Step／pose各0只为采样值。cold与新Doc repeat均token2／sample3，far camera2／token11／sample13／order4，三PNG齐，根亲看cold／far整体保持、未逐像素；PID305924保留可见、Save0。旧token1／sample2 presentation头／RecoverRequired=false仍见samples，本轮未修、不称全时无错。

正式远景后自然WS976,732,160／Private1,481,097,216／PeakWS1,256,022,016 B，forcedGC=false；Private单次降4.99%而WS／Peak略升，不称全部内存域均降或原生达标。独立堆诊断loaded15.922／reopened22.765秒、GoAfterGC HeapAlloc279,021,616／293,344,472 B，对R86x原290,694,456／292,017,632 B分别−4.02%／＋0.45%；Sys／HeapSys／HeapReleased守各字段，WindowsBeforeGC与GoAfterGC分时点、不差算native。loaded采样269.14MiB，decodePalettedMip未进top40不等于0调用／净省；无新CPUprofile，旧R86yCPU保原source，微核只作候选依据。

诊断PID228820已核EXE后停止，仅精确清本轮base60,657,685 B后才正式；末次tmp64,697,730 B／154文件＜128MiB，排除config、非全时峰值。构建、来源分拆、环境、字段与原件入口见[限定验收](ACCEPTANCE-R86z-MODEL-BLP1.md)。未跑新独立GPU／R16 GPU／全仓／FPS／HTTP编辑Save／KKWE，旧GPU保原来源，新source图形范围为三PNG及身份／根看图。整体goal保持active，后续只读候选及授权见[当前表](CONSTRUCTION-PLAN.md#当前状态)；本次仅收口三维护，源码／测试／接口及旧报告保持。
