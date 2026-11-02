# R86v：经典几何首用与地表编码保留

2026-11-02。维护基线`5aa4ee1`，继承产品`445be237597ce8713b00800f3f2dd4187a9ed610`，原`?? nul`保留；维护HEAD不替产品source，[R86u已封报告](ACCEPTANCE-R86u-SHARED-SOURCE-MAINTENANCE.md)不改。根已审定并整批授权实现，待集中验收。目标仍active，仅本项目渲染／编辑所需；保持既有组合，不扩游戏逻辑／FW全局池或页两flags状态机，其它覆盖／KKWE／worktree暂停。

## 经典几何的计数、冷校验与首用

A在mdx.ClassicDefinition新增`GeosetGeometryCounts(index uint32) (vertices, indices uint64)`；调用前提为index小于Info.GeosetCount，index是冻结GEOS序号而非ID。返回lenVertices/3与全部Draw.Indices之和，含点／strip／fan预展开余数；零分配、不暴露slice，不改冻结定义正文／compiler ABI／Key。原冷所有权父补多GEOS／多draw字面预期、输入／Export副本隔离、AllocsPerRun=0；Game用合法r3BinaryMesh及公开Game编译，不以缺VERS输入冒Game。

B只延迟stdVertex／uint32 index转换与CreateGeometry，modelGPU.data仍独占强持原深导出。Open保box／normalMax／uvMax／draws／UV／defaultUV及全部冷校验，补原FW非空索引检查与原逐索引范围；首用仅在appendNativeModels原屏外门之后或sky draw，`ensureClassicGeometry(source,index)`成功才存ref。只有第0项自身成功才同步旧modelGPU.geometry，不拿先见其它项冒0；Close／旧flight／恢复／顺序／前缀／输入隔离保持，首用错误沿RecoverRequired／同Doc恢复。

GeometryCreated保types.go既有逻辑目录口径：Open计lenGEOS，首用不再加，不改变对外时序，也不把它当实际FW调用数。新增纯`QuoteClassicGeometryWorkspace(scene InitialScene) (uint64,error)`，以A getter遍历Models及Sky.Model，逐GEOS取sizeof(Vertex)×vertices＋4×indices的max；无Definition跳过，不深导出／借Retained倍数／另设cap。converter固定make容量对应quote；纹理同步decode＋FWcopy与几何helper须完整顺序返回，局部workspace不交叠。FW pending仍原owner域，不把旧35.30MiB CPU pending说成显存或全省。

## 地表沿原JPEG source保留

B复用既有私有modelJPEG source，不新source类型／目录／cache：`TakeGroundJPEGTexture(asset TextureAsset, encoded []byte, sourceMip uint32, decodeWorkspace uint64) TextureAsset`仅消费C已完整解码／校验且旧Key已算的经济ground BLP1-JPEG。保存原sourceMip、从旧RGBA流式冻结的baseDigest及宽高；原Model构造sourceMip=0。decodeModelJPEGLevels取sourceMip+i；terrainMaterialTextureKey先核原描述符／原级，再用冻结baseDigest及原GroundProfile旧格式重组旧Key，plainRGBA仍同字节stream哈希，不跳像素身份核或额外再解码验证。

Ground Open仍eager实际解码＋原FWcopy／冷错误；不扩ground lazy／water／stock／多级cliff／天空。C仅在cliff_textures.go的地表register新物理asset，原完整cliffBLPMips／坏尾检查／selected单级／来源／Key不减，stock等原路，workspace按sourceMip原header quote，强slice只读／DocClose／恢复保持。

raw信用闭合：registerTexture尾加raw与inputHeld，返回(loaded,inputKept,err)，stock传nil/0，duplicate／普通RGBA的inputKept=0；texture外层用可变refundInput闭包defer，仅成功减inputKept。R=cap(raw)、P为选中RGBA已付正文、M=source元数据256上界＋新descriptor，严格R+M<P才移交，不按实际sizeof放宽资格。只新增预扣M，K=min(inputHeld,R)由输入转留，R-K从已付P平移；Take后兑现metadata、退P-(R-K)，外层退H-K，净R＋实际metadata。原256MiB域与fork回退保持，不额外raw双扣或全refund后无账。

cliff.GroundFallback仍直接验8×8黑RGBA，cliff.go不改：P=256而M>=256，严格经济门自然排除8×8，无新增尺寸防御分支；stock保持原RGBA，同内容Key去重亦安全。

## 单个运行期预付标量

C仅将app现私有decodeWorkspace重命名renderWorkspace，不加字段／owner。keep将全部Textures.ModelJPEGDecodeWorkspace与QuoteClassicGeometryWorkspace（含Sky）取max，经原counter.add，跨scene单计、最后release归还；FW pending／packer副本不重复计。原R16生命周期父的零基线同时去Models／Sky，不能只去Textures；核JPEG大／geom大／sky max、失败未held、跨Doc及最后release。

## 精确白名单

| owner | 产品 | 测试 |
|---|---|---|
| A | `internal/war3/mdx/classic_definition.go` | `internal/war3/mdx/classic_definition_test.go` |
| B | `internal/render/model_classic.go`、`model_pages.go`、`sky.go`、`types.go`、`model_material.go`、`terrain_palette.go`（均同目录） | 新`internal/render/model_geometry_lazy_r86v_test.go`、`internal/render/model_prefix_test.go`、`internal/render/shadow_bitmap_test.go`、`internal/render/model_texture_lazy_r86o_test.go` |
| C | `internal/sceneimport/cliff_textures.go`、`internal/app/model_cold_credit.go`、`internal/app/effect_resources.go` | `internal/sceneimport/cliff_textures_test.go`、`internal/sceneimport/cliff_budget_test.go`、`internal/app/ribbon_lifecycle_test.go` |

共10产品／8测试，配套本计划／施工表／INTERFACES／D02四文档。special_universe_test.go、renderer_r3_gpu_test.go及其它既有回归文件仅完整执行、不修改，不添镜像父。R86m冷ref断言移首用后；R2 ShadowOnly不登记，drawable首绘按独立0,2,1索引核；R86o父补Ground构造源级0／非0、旧Key／描述符及原模型兼容。

## 根集中验证

已rg核实际包／父名，CPU120秒／race360秒，仅15完整父及全部子项：

| 包 | 完整父 |
|---|---|
| mdx（1） | `TestR3ClassicDefinitionColdOwnershipAndAllLayers` |
| render（10） | 新`TestR86vClassicGeometryFirstUse`、`TestR3RendererClassicPersistentDefinitionAndSourceTokens`、`TestR3RendererRecoveryColdBaseCatalogAndOwnership`、`TestR86mGEOSViewportSubmission`、`TestR2ShadowBitmapEventsAndShadowOnlyGuards`、`TestR85cSkyToggle`、`TestR85bSkyRunsFirstWithOwnUniformAndEye`、`TestR86oModelTextureOwnershipAndLazyBinding`、`TestR11TerrainSchedulePhysicalResidencyAndDirtyLifecycle`、`TestR18HeightPathingScopeRecoveryAndOldFlight` |
| sceneimport（3） | `TestR6SceneImportCliffOriginalMipsAndSourcesRemainWhole`、`TestR6SceneImportCliffBudgetPrecedesDecodeCloneAndRegister`、`TestR15SceneImportSpecialReadyFailuresAndPeakCredit` |
| app（1） | `TestR16ControllerRibbonCrossDocOwnersAndWarmRecovery` |

R11／R18实际均在render/terrain_schedule_test.go，仅执行不改。GPU180秒仅`TestR3RendererActualVulkanClassicPipeline`，只证经典模型lazy真实GPU。原ground为256×256彩色[20,180,30,255]，现成JPEG夹具不能静态保证逐字等，因此renderer_r3_gpu_test.go只执行不改，不造复杂codec夹具或改oracle；ground encoded由正式原图cold／reopen／far承证，不冒该GPU夹具覆盖。无Sky GPU，由两Sky CPU packet父承证，不扩矩阵。

根source检查点后定向验证／正式构建／一次同图cold、reopen、far三PNG与natural Windows，以及main-only heap各一轮；本批主要内存、默认不重复CPUprofile。无全仓／FPS／HTTP编辑Save／KKWE，原图Save0；旧GPU／诊断保原source，不混Win／Go／GPU或把GC当产品修复。

旧445的r86u-jpeg-retained-paths.txt中ground78.61MiB（含special预冷64.67）不是全可省；旧4abd的r86t-geometry-callers-r1为35.30MiB经典CPU pending，非显存，getter／quote／credit不得借旧Open倍数作runtime预付，不预填收益。

`tmp/r86v-cold-asset-memory-20261102/`上限64MiB，旧445 heap查询保source，bin/0.17.52新槽。计划与完整实现第一检查点，验后三维护另存；三owner完整后各一次full-off gofmt，不Go／产品／Git／清理／派生／config或文件hash，根集中Git与验收。根已审定并整批授权实现，待集中验收；唯一状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 限定验收（2026-11-02）

正式产品／构建源为`2cac6912336b45a57e37430e97ae2ad43b049bcb`；完整实现b45179a，2cac仅13行新512级夹具额度合法化，expected／产品未改。CPU最终15完整父全部子项，mdx／render／app r0源b45179a、sceneimport r1源2cac；四包race r0均2cac，每模式147个含父PASS行，无FAIL／SKIP／DATA RACE。失败r0保原件，单R3真实GPU与正式/main heap构建通过；无Sky GPU、ground不冒该fixture，来源入口见[验收报告](ACCEPTANCE-R86v-COLD-ASSET-MEMORY.md)。

正式PID301028冷19.391／重开23.531秒、安装19.453，对445单次慢5.89%／3.43%，不称加载改善或挑优重跑。oldLoading Step／pose本次1／1不写0；cold Presented4、重开新Doc1，far camera2／token9／sample11／order3／error null，三PNG齐，根看cold／far整体相近，窗口保留、Save0。初始旧token1 presentation LastError仍在、RecoverRequired=false，不称全时无错。

正式far后自然WS1,167,253,504／private1,672,876,032／peakWS1,481,482,240字节，未强制GC，对445单次下降13.72%／9.71%／19.83%，不称稳定或单项贡献。堆诊断冷19.360／重开33.297秒也更慢；Go afterGC368,261,240／378,122,672字节下降23.32%／21.46%，自然Windows／Go／Sys／Released／pprof各自分域，GC仅诊断。

堆采样352.52MiB，jpegToRGBA8.43／ground链0.79MiB；ensureClassicGeometry未采到不写0调用或全省旧4abd35.30MiB，不冒显存。无新CPUprofile／全仓／FPS／HTTP编辑Save／KKWE；实际环境go-env原件为GOENV空、GOWORK／GOTELEMETRY off，后置维护不替构建源。

双runtime副本曾约125MB，根仅在诊断PID175064停后精确移除60,657,685B临时base、非原图或证据，收口round64,766,192B低于64MiB，不称全时未超；正式副本随活进程保留。目标仍active，下一地表重复解码／登记仅待消费者核实及计划、未授新产品，页两flags不碰，暂停覆盖／worktree不恢复。
