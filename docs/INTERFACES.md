# V3接口约定与阶段历史

## R6 / 0.7.0既有接口与r3合同修复边界

完整签名/所有权及原113路径/158主合同见[R6计划](R6-CLIFF-RAMP-PLAN.md)。本批签名/预算/作者路由不变，三项实际实现与错误旧注释/映射的纠正在计划末尾显式追加，不覆盖冻结设计。

r2提交已保存：A `c0a8392`、B `1e93e4a`、最终C/完整来源 `a63a58061007da4dd08ba91c07f2ac3efd564c42`。根集中CPU/race各26主全部有终态，24主29子通过、2主1子失败、0skip，运行期间源码保持。失败为`TestR6CliffJointApplyFailureAndRetry`（含“cliff与water后绑定”子例）及`TestR2ShadowBitmapEventsAndShadowOnlyGuards`。

本批GPU真实设备/三flight及client128×96成立；serial=1/slot=0已完成fence并复制49152B。随后交换链重建导致`Present=false`，**CaptureCompleted双门回执为0，像素断言及后续门未执行**。原综合汇总“0完成读回”的不精确表述由[GPU分层澄清](../tmp/acceptance-0.7.0/gpu-r1-layer-clarification-r0.md)（SHA256 `4ed83afc65efd4dd072d3d3ede63875b1566e0e3953b718f7f4bb8a895d8ffe7`）更正，原件保持；不能称0 GPU读回，也不能把一次读回冒成画面通过。旧5a7475f/r1的37次失败读回独立保留。综合原件 `tmp/acceptance-0.7.0/combined-findings-r2.json` SHA256 `4afeee2b3cf99942329c505424f4f3f2164052352477c9ac1aec5224c1ab757e`。

根已按[r3整批授权](../tmp/acceptance-0.7.0/repair-authorization-r3.md)批准：B仅改`internal/render/`下`cliff_lifecycle_test.go`、`shadow_bitmap_test.go`、`renderer_r6_gpu_test.go`三个既有合同，C仅维护当前六文档，总9路径；A及所有生产、公共harness、FW、shader/SPV、版本和API保持。全部READY并由根保存来源后，按[两主选择器](../tmp/acceptance-0.7.0/repair-selectors-r3.json)集中CPU/race两个失败主及完整唯一GPU，不预记通过；已过且不受影响的结果保原来源。

r3只修实际前提：晚绑定夹具先有真实水色变化/候选，ShadowOnly转drawable具合法Appearance；原回滚/退休/事件/GEOS资格保持。三次固定尺寸调整后显式RemakeSwapChain并核真实Extent/Images，新View/target身份建立后以无CaptureRequest的真实准备探针核同identity fence+Present。探针单独记录，不算PNG/42控点/三flight覆盖；失败即失败，不吞CaptureFailed或靠固定睡眠/失败截图重试。之后所有真实捕获仍严守CaptureCompleted双门及既定控点/容差。原失败、旧READY与R6历史全部保留，完整V3未完。

三项真实生产纠正以原体及输入映射为依据：保完整Query/原访问/法线写集，仅实际Position/Normal位变点及GroundCellPublication改变发布surface，17×17中心仍只重建5/6/9/10；5808B0仅辅助线先按z²+y²+x²及原存储序归一，实体normal不变；专用原indices只做XZY而不换序，须CCW+BackCull，ground/Classic已有三角索引交换仍用公共CW。原冻结API“不归一”和专用CW映射假设的明确更正、完整坐标链及原证在R6末尾追加，旧冻结包保历史身份。

C合同保合法无HANIM静态源CompileClassic成功对照；独立RenderMode=1与sphere Shading=2源同时要求专用raw保原字段、全部层/UV/法线/PTYP-PCNT-PVTX及实际 `i.model` 拒发布且无半登记。结构编译成功、ModelAsset.Unsupported的附带消费者说明与作者许可分层，不用nil error解除发布门；不增主或改B selector。

| 边界 | 唯一计划合同 |
| --- | --- |
| A raw source / cliff | mdx.CompileTerrainSource在Classic筛选/修复前保原GEOS/NRMS/全层UV/PTYP-PCNT-PVTX；cliff.CompileLayout/PlanSelection及有序存在机/CompileCold/HeightUpdate/immutable State共用，B/C不再复制数学 |
| C资源 | 原CliffIDs全N、实际Fields按需严格SLK；原.mdl→.mdx连续存在与选中正文MDX优先分开；实际.mdl以初始MDLX魔数分派，无parse后换资源。map-first只真缺失才客户端，typed error保来源/attempt/实际SHA |
| B scene / delta | InitialScene.Cliffs/CliffRecovery/PendingCliffChanges；CliffSource含State、真实Ground、ColdCatalogBytes、Textures、Profile、RuntimeGround/RuntimeGroundObjects、实际需要的GroundFallback；ChangeSet.TerrainChanges准确HeightLow14/GroundMaterial净证，Dirty逐字段映射 |
| 空间与地表 | A唯一AuthorOrigin/NativeOrigin/PointXY/ObjectCell/GroundCell/SurfaceTriangle；E仅回author、F仍15、真越目录stock0；surface命中Cell/tri/重心经AuthorBrushPoint回作者坐标。0-slot生产仍有State，不能省完整ground派生 |
| 恢复与输入 | B TerrainState仅owner返回已applied O(1)Clone；C成功mirror边界接view/局部BVH。cliff checkpoint含同base canonical7B及热state，三checkpoint同base/全tail，作者后失败保历史/尾部与背压，不重cold seam |
| 回执 | Receipt新增CliffSampleHash/TerrainDerivedHash；PNG JSON及X-V3-Cliff-Sample-Hash/X-V3-Terrain-Derived-Hash只转同completed receipt，不读latest。无prepared/completed scene才零域，0-slot真实State仍有DerivedKey/规范空draw hash |

实施补全由根单独批准并在计划末尾登记：`CliffSource.Ground *water.GroundDefinition`由实际Rules.MaxHeight冷编译，dry无水图也传同一规则，恢复比较bound/minLayer等语义，不比指针、不猜默认；`State.Cost() cliff.Cost`为O(1)缓存getter，B在Export前核完整实例声明；`CliffSource.ColdCatalogBytes uint64`由C最终冷目录/BVH账本给出，非0且≤256MiB，纳B目录/恢复和真实状态统计，不由B倒猜私有资源。C源catalog key与B完整canonical catalog hash分域；后者由真实cold checkpoint签发缓存，恢复核同值。

作者资格明确双表：新height仅完整准备dry普通崖坡且实际patch与NativeVisit∪ValueReverse完整闭包合格；material原门保持，special/shore/blight/active/unknown等仍拒，不新增作者位或路由。A低层0x2F bit5兼容不授blight权。GroundStamp为DocID+冷原W3E成员SHA+真实author revision，不每笔整图hash；空terrain对象事务可同步版本，真Noop不增代。

实施期根补充裁决：任意实际 special 记录（包括 KnownNone）都不据 pathing footprint 开放本批新增的 cliff/ramp height 许可；尚未加载 5F2FD0 源模型，不能证明远端 vertex/alias 读取范围。该补证不追溯收紧 R5 原合法干陆 height：有记录时回用旧高度表/halo/dirty 门；material 原门保持。实际打开必须核完整记录数，不能按样例猜零。

冷目录256MiB/实例512MiB统一合计Owned+Export+108×(Layer+Receiver+NormalLine vertices)+4×对应indices，所有步骤预留先于分配。GPU计数是声明，状态统计是逻辑消费；暖Touched/CopiedBytes/几何创建复用退休不冒实际GPU字节/FPS。Undo/Redo作者精确，cold/hot PNG分参考；同Doc保hot，新PID核保存数据cold态。没有新增观察路由、空epoch或计时端点。

根另只读统计冻结Western W3E原件：231361点中RampFlag=0、水10841、blight=0（`tmp/acceptance-0.7.0/western-flags-r0.json` SHA256 `ae91056660b43a5614facfb2b4efd93c317b5decc08f7cb5ccbdbcdc54243279`，原W3E成员SHA `2234e5573fec4243e0f960bfc5fc134ae0a7251a5a2aa45de3a96238057b32f5`）。`western-candidates-r0.json` SHA256 `bf85e336b0eb23f3a3bed36231f90ac98bee6e58b877bcb072bc1f8d26ae4470` 仅列保守干崖候选，首(260,102)，不授真实作者资格。此图后续只可证明实际可达的新dry cliff域；ramp按独立CPU/既定覆盖层分别记，不能冒Western真实ramp画面已验。这是原件输入事实，没有新解包、产品Open或GUI通过。

根在r2验证前另批准 `tmp/acceptance-0.7.0/repair-authorization-r2-clarification-r0.md`（SHA256 `88152cf825b2ab51bfc1a1b8f99726e45868e30ac261e684d56ffbe0afc9152a`）：B追加第12路径 `internal/render/renderer.go` 窄接线。A的ChangedSurfaceCells保真实Position/Normal与材质发布差异并集，ground全部消费；保既有height receiver计划，额外receiver仅在旧/新既有SurfaceTriangle的Points身份、Position/Normal位模式（含正负零）或NoSurface可见性实际变化时更新。纯纹理/变体不变几何则复用，非NoSurface错误传播，比较与失败检查在资源分配前完成。不新增math/API，原26主名称及唯一完整GPU不扩大。

## R5 / 0.6.0接口与限定分源验收

R5-r1冷资源/SLK/错误链接口已在7dc716a集中CPU/race通过；最终8f2c711仅修水颜色测试的私有ShadeSource并窄复验1主。完整分源结果及真实窗口见[0.6.0验收](ACCEPTANCE-0.6.0.md)，不冒最终SHA全套重跑。水私有冷路径将声明目录与完整RGBA资源共用的剩余预算前置到每次decode/生成/登记，不宣称总heap/峰值上限。SLK的CellKind/CellInfo及只读Table.Cell保旧Rows/Get/Row语义，K"123"合法，MalformedQuote仅供实际消费者拒绝。WaterColdError/WaterBudgetError可沿errors.As查阶段/尝试/余额；ResourceReadError保失败当次来源/cause，未取正文不借旧SHA。water_mips.go已迁water_texture_levels.go；不扩State/路由或作者/Save入口。

计划`f798985b29fe598b1655d2bcc15fd64cd0617fba`已保存并获根授权完整实施，API源码接线不表示运行通过。唯一完整声明与字段来源见[R5规格第4节](R5-WATER-PLAN.md#4-唯一a纯核与bc公共dto)。A新water包独占`CompilePhase/InitialState/Advance`、`SecondsFromMilliseconds`、`CompileDepth/Color/LUT`与`CompileGround/GroundHeight/WaterCorner`；全部不可变定义、按值state、同步只读GroundView，不复制数学到B/C。实施期批准的可选`GroundView.Patch map[uint32][7]byte`只在同步调用内覆盖原点及邻点读取，不retain/写入；B预检全patch键域，不能缩掉18位别名的反向失效。Ground的18位wrapper坐标与直接Depth坐标分域；当前无形变producer必须显式Inactive，Unknown/Active拒绝。

B实际DTO为`InitialScene.Water *WaterSource`、`ModelFrameInput.Water *WaterFrameInput`和`Receipt.WaterSampleHash AssetKey`。WaterSource含完整Definitions、真实GroundRules、显式Deformation、冷/恢复phase；每声明Frames为`[]WaterTextureSlot{Texture,Profile}`，Ordinary0x0E与NullFallbackV2Flags1分开。WaterPhaseState字段为Definition/UpdateSerial/Offset[3]float32/Direction[3]int32/TextureTime float32/TextureIndex int32。无空WaterRevision或资源generation，现SimulationRevision＋SampleSerial冻结模型和水，同UpdateSerial正文不可变。

现有capture请求无新字段或路由，仍订一次精确未来sample并等真实双门。A在PNGReceipt与GET PNG头`X-V3-Water-Sample-Hash`透传本capture实际completed receipt的64字符小写hex，无水64零，禁止读latest拼接。C `Snapshot.Water`有界0/1类型，含CatalogHash、Deformation、ReadySampleSerial及Types中的TypeIndex/RowID/Accepted/Prepared；两套phase仅分别证明接受与完整Prepare，实际present仍以原Receipt为准。Pause控件明确场景动画、Speed仅模型、模型seek不改水，是本批编辑器政策。0.6.0已按来源完成限定模块验收：真实GUI暂停/模型×2、API模型seek/global-offset保水phase、同Doc冷恢复与合法height/UndoRedo有对应新票据和PNG；GUI seek输入旧未验仍保留。以下0.5接口是封存历史；R6首轮集中失败与r1修复状态见上方。

## R4 / 0.5.0已实现与限定验收增量

完整声明、消费键、所有权及负例在[R4计划](R4-MODEL-SNAPSHOT-PLAN.md)维护；计划b5a0de2后的下列API/统计已实现，候选来源`e6b6ce753082cab4c2053fde657d66a3636fcb39`已有分源CPU/race、完整实际GPU、组件及Western代表编辑新帧/恢复结果，根已判限定模块通过，详[0.5验收报告](ACCEPTANCE-0.5.0.md)。不把组件暖收益或窄复验扩大为完整V3、原生像素或FPS结论；GUI seek未验仍保留。A仅新增不透明值`ClassicSampleKey`、`(*ClassicDefinition).PrepareSampleKey(ClassicSampleInput) (ClassicSampleKey,error)`与`ClassicSampleKey.Equivalent(ClassicSampleKey) bool`。完整Time→World/root→Camera输入验证仍执行；Prepare不是Sample尝试、不终结旧借用，实际Sample尝试/失败及Reset借用边界不变。

B只能在A充分proof与完整定义/来源、Object/World/外观、活体逻辑token、实际LUT均匹配时复用自己拥有的成功正文；每次仍取本轮resolver Time、重建当前header/原序可见队列与CRT。整frame成功才原子发布cache变更；未知或预算不足完整Sample旁路。默认64MiB当前逻辑正文/元数据和65536活entry、每实例一份，不是总heap/旧flight或GPU内存上限；同Doc新renderer从空cache开始，保原clock/cp/tail，不把cache写入保存或恢复正文。

ModelSampleHash明确变为`instance-body/v2`＋每次`model-frame/v2`规范域；当前Sequence/FrameMS/global与完整header每轮真实重写，digest不替代命中证明。现Doc/作者/Scene/View/相机/环境/SimulationRevision/SampleSerial身份及精确capture冻结双门保持，不增加空代、播放端点或用户开关。

ModelFrameStats已增七个uint64：`SnapshotProbeCount`、`SamplerCalls`、`ReusedSnapshots`、`PaletteCopiedBytes`、`SnapshotCacheEntries`、`SnapshotCacheBytes`、`SnapshotBudgetBypasses`。成功frame有`SampledInstances = SnapshotProbeCount = SamplerCalls + ReusedSnapshots`；原PaletteBytes仍是全实例逻辑正文，CopiedBytes不是GPU上传。C State/观察整值复制已能承载新增标量，无需app/nativehost/observe逻辑或fake变更；唯一C产品改动为Version常量0.5.0；本批无作者/保存链改动，0.4 GUI seek未验项保持。

实际Western暂停稳态`SamplerCalls=0/ReusedSnapshots=16320/PaletteCopiedBytes=0`；Hit1450及暖变换/UndoRedo匹配receipt的sample各为`1/16320/96B`。GUI Add只捕到完整receipt及后续全命中稳态，未捕首sample计数；同Doc新renderer恢复首sample18074为16321次Sample、下一sample全命中。cache不进恢复checkpoint，clock/作者/姿态与精确capture身份保留，不能把后续稳态冒首帧或用旧receipt标新状态。

## R3 / 0.4.0已封存接口与有限验收边界

详细Go声明、所有权和生命周期只在[R3规格](R3-CLASSIC-MODEL-PLAN.md)维护。本批依赖方向为C冷资源→A不可变ClassicDefinition；B每实例sampler/冻结frame，C唯一clock。A sampler无wallclock/RNG；B同步Prepare内借time resolver，返回后不得持closure或借用slice。

- `ModelAsset.Definition`替代Stand烘焙；全部动作/材质/贴图可达资源冷驻留。LogicalSourceKey与内容AssetKey分域，GPU去重不能合并原逻辑排序身份。Object给字节DefinitionRGB/Opacity和原effectiveScale，保RuntimeAngle权威来源。
- 单worker `Command.Action="playback"`＋typed PlaybackControl；DocID/作者CAS与ExpectedSimulationRevision独立，最多256对象，metadata每页128；动态播放页带Doc/author/SimulationRevision与desired/ready sample信息，静态序列页仅绑定Doc/AssetKey/LogicalSourceKey。精确Stand/首Compiled默认、真实flags、速度(0,8]、新增运行体Start/活变换保锚点、最小化/resize冻结均是根采纳的编辑器政策。
- SetModelState只接desired头；Prepare全成功才发布自有header＋body。Frame/Receipt只增SimulationRevision和SampleSerial并回实际时间；不加无独立setter的ModelColorRevision/ResourceGeneration/ClockEpoch。capture预订一次精确sample后保冻结体，不追latest；completion＋present双门不变。
- 同Doc保clock/锚点、模型token、R2影子checkpoint和完整有序作者tail；catalog hash变化明确拒绝，不热换源、不重Bind暖WPM。新Doc才冷建。所有播放控制不调用作者Apply，不写DOO/W3E/WPM或作者历史。

上述接口已在cfb6116形成限定检查点：分源CPU/race、完整实际Vulkan及代表GUI/API播放/编辑、同Doc恢复、保存审计与新PID重开按[0.4验收](ACCEPTANCE-0.4.0.md)登记；GUI动作内定位输入未验成，API不能代替该GUI门。静态序列页只绑定Doc/Asset/SourceKey，动态播放页另核作者/SimulationRevision；capture绑定自己的精确未来sample并冻结，不要求正常播放时Receipt恒等latest。播放/seek/暂停不写作者历史或保存；新Doc默认clock与同Doc恢复保锚点分开。旧接口块按历史阶段阅读。


## R2 / 0.3.0已验接口及冻结时记录

R2公共类型、接线与来源闭包已在44a0718完成限定验收并封存，见[0.3报告](ACCEPTANCE-0.3.0.md)。下列保留其冻结时的规则与施工门表述；当时的输入门已按实际资源闭合，不代表当前R2仍未实现。保DocID＋CAS、同worker作者队列、完整before/after、真实completion＋present及owner线程；不加旧字段兼容别名，不把WPM交给renderer。

A增BrushTexture="texture"；BrushBegin增Texture *TextureBrush；TextureBrush{GroundID [4]byte;Variation int32}，只有普通texture工具接受该payload。Variation=-1走原自动18项权重，0..31固定；只选原palette首次匹配index0..15，表不增排。ChangeSet仍Points完整7B，增Pathing []PathingChange；PathingChange{X,Y int;Before,After byte}只公开selector3磁盘编码；DirtyMask尾增DirtyPathing，不暴露可写raw counter或缺Units的假全域Runtime7。ReadPathing返回PathingView{DocID string;Revision uint64;Width,Height int;Rect [4]int;Cells []byte}，同样只selector3。新增受信冷BindPathingRules(PathingRules) error和有界版本绑定ReadPathing；PathingRules结构见下；源列/helper未定分支作为同批施工门，未闭不能发布成功能力，外部客户端不得上传rules。

A冷规则精确结构：PathingRules{DocID string;Revision uint64;ID string;Bounds [4][2]float32;Ground []GroundPathingRule;Water WaterPathingRule;Placements []PlacementPathingRule;TerrainDoodads []TerrainDoodadPathingRule}；GroundPathingRule{ID [4]byte;Buildable,Walkable,Flyable int32}；WaterPathingRule{Present bool;Height,DeepLevelPathing float32;Special int32}；FootprintImage{Width,Height int;RGBA []byte;SourceSHA256 string}；PlacementPathingRule{TypeID [4]byte;Variation int32;Kind string;Walkable bool;Alive,Dead *FootprintImage}；TerrainDoodadPathingRule{TypeID [4]byte;Variation uint32;X,Y int32;Image FootprintImage}。字段源列与完整cold helper未闭不能填假0；C提供带实际资源优先级/SHA的自有值，A深拷贝校验，同DocID/currentRevision且未写R2时一次绑定，失败不部分ready。

BrushRules增TextureWeights [18]int32，取实际[TerrainCellRarity]00..17；PathingTouched/DerivedDirty与history cursor/author净diff分别追踪，Save冻结同revision已发布派生身份，不拿“作者净0”自动冒WPM从未dirty。ReadPathing公开selector3有界闭区间，与ReadTerrain一样双核DocID/revision；app.Observation.ReadPathing(docID string, expectedRevision uint64, rect [4]int) (editdoc.PathingView,error)，不开放规则上传。自动选择保原18项权重和半开随机算法；文档私有MSVCRT流初值1是本批V3隔离设计，非原进程GetTickCount初始化/共享rand序列，UndoRedo重放实际点不重抽。
B增type ObjectChangeMask uint8，常量ObjectChangePosition=1、ObjectChangeRotation=2、ObjectChangeScale=4、ObjectChangeDefinition=8；ObjectUpdate新增ChangeMask。C从A真实作者字段前后生成，不能从World矩阵猜；Position含Z，Definition绑定type/variation/实际资源定义。bshd仅Position/Definition触发旧remove→新add，单旋转/scale不动计数，B核未知位/缺失必需位与资源一致性。

B增FixedShadowMask{Key AssetKey;Width,Height uint32;AnchorX,AnchorY int32;Mask []byte}、InitialScene.ShadowMasks、Object.ShadowMask。零表示明确无或原getter未激活该固定consumer；非零绑定自有0/255 mask、anchor/尺寸和已核来源配置。Open接管独占正文；Upsert/Remove/Updated一次事务同时变对象与贡献，不增可漏同步的影子命令；dshd布尔不转为bitmap。Object另增ShadowOnly bool：原生合格固定影子不依赖主mesh Ready；ShadowOnly=true允许Asset零，核有限合法position/World及非零已资格ShadowMask，B明确跳主mesh验证/绘制，保同ID贡献及事务。普通对象默认false，不借alpha0伪装。

B ChangeSet另增ObjectEvents []ObjectEvent；ObjectEventKind为uint8，ObjectEventAdd=1、ObjectEventRemove=2、ObjectEventUpdate=3；ObjectEvent{Kind ObjectEventKind;ID ObjectID}只引用原Upsert/Remove/Updated正文。A对应PlacementEventKind的Add/Remove/Update值同为1/2/3，PlacementEvent{Kind;Handle}和ChangeSet.PlacementEvents恰覆盖各正文一次。Apply按Remove输入序→Add输入序→Update输入序，每个Update内部旧remove→新add；Undo逆事件序并交换Add/Remove和Update前后，Redo原序。C逐项映射，B禁止all-remove/all-add、重复/漏项及map排序。该外层顺序是V3公开事务设计，不冒整个KKWE多选外层树已证。

B Status增ShadowUpdate ShadowUpdateStats，字段Events、MaskPixels、TouchedCells、CombinedCells、TouchedChunks、TextureCreated、TextureReused、TextureRetired均uint64；表示最后成功Apply这一笔，非累计/物理GPU内存。TouchedCells为唯一候选runtime单元，CombinedCells为唯一seam闭包计算单元；失败不发布成功计数，Cold Open不冒warm，普通帧不为统计扫全图。
TerrainPointChange继续Index/Before/After[7]byte，R2扩普通纹理/variation与DirtyGroundMaterial；不把未知bit塞为荒芜。GroundTiles/纹理资源仍冷Open准备，热新增/重排须后续单独palette事务，不能低位截断。pathing四层/保存只在A/C，不把它伪成GPU已消费字段。

冷pathing来源是完整W3E＋全部DOO真实footprint/terrain依赖，不能读原合成WPM来猜各层。war3mapUnits.doo仅落层4/临时8、不入Save3，本批不新读/编辑Units，不宣称完整单位runtime。原WPM独立保存；未相关dirty保原字节，R2真实非Noop高度也按原尾链触PathingTouched/local layer1；首次实际依赖变化后selector3整grid生成并SaveAs，因此可能替换原手工WPM，需独立完整grid期望。此行为与原地图只读/未知成员保全并存。

固定影子原getter准入已静态闭合：CDoodads vtable76F5F0 slot80=54AD40，核类型516C20且非5495D0死态才503930取bshd名；slot81=54F710恒1，不能把+324门倒置为死态。5495D0要求destructible flag0x1000000且runtime rec+332 Life为0，runtime按原作者生命byte clamp0..100；不改作者原byte。无需主mesh Ready但未知类型/资格/坏资源不能冒空影子。无saved/boundary时0/1/7/8冷计数输出0/98/238/238，8重叠删1热236、剩7冷238、Undo238；按原热操作保存语义，不能宽计数或冷重放代替。
资源准备成功后一次发布同Doc不可变manifest与受信rules；所有Apply/UndoRedo仍作者前预检，未知consumer/真实坏读不降为none。dshd解除仅针对显式bake链已闭的caster门，不抹模型实际Unsupported、pathing/bshd/FX资格。R2未接模型clock；本次R3只新增实际消费的SimulationRevision＋SampleSerial，不沿用旧SimulationTick/ResourceGeneration占位；现Receipt身份不因texture/pathing/bshd变化放宽。

冷规则源已闭：Water.slk以MainTileset+Sha查行，缺行回LSha，Height为该行height×128世界偏移，Special为impassable!=0，DeepLevelPathing取实际合并Misc配置原值。destructible Walkable取walkable/bwal，普通doodad恒false；活/死pathTex分别解释，特殊terrain pathTex不拼variation后缀，known-none以零Image保全原表身份。图像去已给扩展后逐候选TGA→BLP、各自map-first，原尺寸RGBA不受renderer质量缩放。W3I parser只原样暴露CameraBounds/Complements/PlayableSize：flag0x400按原Left/Right/Bottom/Top补边与W3E中心/跨度构矩形；非零相机分支用CameraBounds[0]为min、[1]为max并扩实际CameraMargins×128；全abs<2^-22时用实际UnpathableMargins×128构默认最终矩形。所有值有限、矩形有效，缺键/坏读不猜0。

恢复增量：FixedShadowState{DocID;Revision;Width,Height;Center;DefinitionHash;Runtime;Objects;Integrity}；InitialScene.FixedShadowState *FixedShadowState、PendingShadowChanges []ChangeSet。NewFixedShadowState(InitialScene)(FixedShadowState,error)纯CPU；(*Renderer).ExportFixedShadowState()(FixedShadowState,error)仅owner、Close前，可在已有RecoverRequired时导出。cp/tail只读借用，返回自有深拷贝，恢复严格核来源/地图域/SavedSHD与boundary底位/完整性、连续版本及最终对象目录；Runtime按原事件重放，失败不改输入。Status.ShadowRestoreRevision/ShadowReplayCount供核本次恢复来源，非呈现票据。C四槽在作者调用前预留，完整未Apply delta独立于Job256摘要；owner Apply释放，满时后台等槽不等present。首错新作者写背压，End/Save/Recover可继续；同Doc不重Bind pathing/policy。首次GPU Open失败保真实冷base，恢复失败保cp/tail可再试，旧失败Job不回填成功。

C的BrushSettings增加GroundID/TextureVariation，Snapshot.Grounds保完整冷原表及不可涂原因；SetTexture只选首个可寻址ID并结束旧手势。GUI复用同一有界选择器、大小/形状与自动或固定变化0..31，输入仍同worker实际前态。A DirtyPathing仅CPU查询/保存域，C必须剥离后再转B DirtyMask，不能因bit7碰撞伪报Normals。

A的Placement新增只读RuntimeAngle float32，所有冷/热slot及history/seed/query持有该权威运行角。冷DOO只在A建立slot时执行62BA10兼容，热Add用弧度；作者Angle及DOO原字节独立。PlacementTransform末尾新增SetAngle bool：false且作者Angle位未变时移动/缩放保旧运行角；true或Angle位改变时将输入Angle按热弧度赋运行角。外部写正文不提供RuntimeAngle。GUI rotate以RuntimeAngle±15°并SetAngle=true，move/scale保原Angle且false；C对象World/旋转ChangeMask、完整恢复尾部校验用RuntimeAngle，不能重做冷转换。runtime-only变化仍是作者运行态事务和历史，不误算DOO持久净差。

以下保留0.2及0.1来源接口；其中R1“只高度/无pathing”等是当时运行边界，不能据此否定上方已验R2增量。


2026-10-23维护。前部保留0.1阶段源码合同及[历史验收](ACCEPTANCE-0.1.0.md)；后部为0.2.0 / R1实际接口，限定模块已按来源完成相关验证与真实窗口/保存/重开，见[0.2.0验收](ACCEPTANCE-0.2.0.md)。类型实现仍归各owner，后续路线字段不冒现有协议；本批通过不代表完整V3等效。

## 依赖方向

```text
GUI / 本地观察
       ↓ 同一有界命令入口
C app ──→ A editdoc（权威作者状态、历史、局部patch）
  │                ↓ 只读视图/变更
  └──── C适配 ───→ B render（持久GPU资源、局部应用、帧结果）
                       ↓
               Kaiju SceneFrameSource / SceneResourceOwner
```

A不导入B或Kaiju；B不导入A/V2 service/mapdoc；C只在边界转换DTO，不复制整份作者文档充当每帧输入。共享低层格式包无GUI/GPU依赖；接口新增必须避免循环导入。

## 通用身份与所有权

- 每个文档有独立`DocID`、单调作者`Revision`、`SavedRevision`和dirty/history状态。作者稳定ID与运行slot/generation分别表达；新进程重开不默认承诺复用运行ID。
- 每个作者命令有`DocID`、`CommandID`与`ExpectedRevision`；open独立选择新文档，不要求旧DocID。执行时双核身份，避免切图后相同revision误用旧命令。
- 局部变更以`BaseRevision/Revision`表达影响高度点/区域及对象增删。A先幂等memo再CAS，C不能因合法重试的旧ExpectedRevision提前拒绝。
- 交接只读视图/patch采用明确借用或lease协议：谁持有、何时释放、是否可跨帧必须写在实际签名注释。不能在GPU仍消费旧内容时原地改共享backing。
- `DocID/Revision`由作者侧决定，`Scene/Token/View/ViewEpoch`由renderer决定；相机与viewport代次单独核。Apply接受不等于实际呈现。

## A：0.1 editdoc源码接口（始于89b53fc）

```go
func Open(path string, opts OpenOptions) (*Document, error)
func (d *Document) InitialScene() (SceneSeed, error)
func (d *Document) Apply(meta Meta, edit Edit) (ChangeSet, error)
func (d *Document) Undo(meta Meta) (ChangeSet, error)
func (d *Document) Redo(meta Meta) (ChangeSet, error)
func (d *Document) State() State
func (d *Document) Placement(handle Handle) (Placement, bool)
func (d *Document) QueryPlacements(bounds [4]float32) []Placement
func (d *Document) ReadOriginalMember(name string) ([]byte, error)
func (d *Document) SaveAs(path string) (SaveReceipt, error)
func (d *Document) Close() error
```

| DTO | 已协调字段/含义 |
|---|---|
| OpenOptions | DocumentID、WorkDir、ProtectedPaths、HistoryBytes、ReadCacheBytes、Logf；WorkDir为C提供的项目tmp内私有绝对目录，保护路径含原图/当前游戏归档等 |
| TerrainSeed | Version/MainTileset、Width/Height格点数、CenterX/CenterY、GroundIDs/CliffIDs、行主序7字节Points；InitialScene只在Open/显式冷恢复调用，返回完整自有副本，不进热路 |
| SceneSeed | DocID、Revision、Terrain、Placements |
| State | DocID、Revision/SavedRevision、SourcePath/BaseSHA256、Dirty/CanUndo/CanRedo/Closed/Saving、PlacementCount、TerrainWidth/TerrainHeight、HistoryBytes；保存期间可非阻塞读 |
| SaveReceipt | DocID、Revision、Path、BaseSHA256/OutputSHA256、WrittenMembers |
| Meta/ChangeSet | Meta含CommandID和ExpectedRevision；结果含CommandID、DocID、BaseRevision/Revision、Replayed/Noop及有限Added/Removed/Heights/DirtyChunks；其条目类型按A后续完整字段声明实现 |

行为合同：

- A直接Open原地图、一次解析W3E/DOO并管理原包/未知成员保护及安全SaveAs；C不另维护一套权威归档或序列化正文。C提供ProtectedPaths，并在后台调用Open/SaveAs/Close。
- history/read-cache为0时分别默认64MiB，负数拒绝；历史不足整事务失败，不截断已有历史。读原成员LRU另有256项上限，大成员不缓存。
- CommandID非空且≤128字节，先查最近1024成功/Noop命令memo再CAS。同ID完整同请求返回Replayed元数据，原delta不重发、C不再投B；同ID不同请求冲突，失败不消费ID。窗口外不保证幂等，旧ExpectedRevision仍拒绝旧修改，调用方不复用ID。
- 真实Apply/Undo/Redo令revision加1；Noop不增revision、不进历史、不清redo。空Undo/Redo返回Noop；新实际分支清redo。
- HeightEdit.Rect是格点闭区间[x0,y0,x1,y1]，最大端width-1/height-1；高度只修改W3E v11 ground word低14位raw，范围0..16383、每世界单位4raw。C核完整7B中的低14位Before，合成After时保高2位和其余5字节；越界/非法事务拒绝。GUI笔刷右上端限制到合法格点，不传exclusive宽高。
- Handle为slot＋generation，不等DOO编号/数组ordinal；历史持有期间不复用slot，Undo/Redo恢复同Handle。DOO编号打开时扫描最大非负值后递增，Undo不回退分配器，Redo恢复原编号；原重复/-1与Special尾部原字节保留。缺DOO首次Add才建立经典8/11正文。
- 保存持独立操作锁串行写入/Close，不持State锁做序列化/MPQ I/O。State读缓存/不可变状态并暴露Saving；保存期间Apply/Undo/Redo可直接ErrBusy，不让GUI线程等I/O。查询和原成员读取与保存大锁分离，短数据锁只捕获引用/发布checkpoint。
- ReadOriginalMember返回原包正文自有副本，不是当前编辑正文；只有errors.Is(err,ErrMemberNotFound)才允许C回游戏库。读取/解析失败不冒缺失，不使用坏地图覆盖的客户回退。
- 公开错误至少ErrMemberNotFound、ErrClosed、ErrRevisionConflict、ErrCommandConflict、ErrInvalidEdit、ErrHistoryBudget、ErrUnsupported、ErrBusy。未实现字段编辑/导入/raw成员写入拒绝；PlacementSpec的Flags/Life由C按真实profile预检，ItemTable=-1、空掉落组。

当前精确入口已协调；A条目DTO的完整字段声明由A唯一实现，C不得凭猜测填充Handle/作者行。

## B：0.1 render源码接口（始于03835b7，修复/验证来源另列）

已核可复用的FW边界为`Host.SetSceneFrameSource(engine.SceneFrameSource)`；source实现`CaptureSceneFrame(engine.RenderFrame) ([]rendering.SceneFramePacket, error)`。`SceneResourceOwner`提供几何/纹理/管线/bindings/target创建及按真实submission退休的能力；这些不是V3已经实现的封装。

1. Attach在GPU就绪后、owner线程创建renderer。初始SceneData由C一次适配，普通地表与固定Stand网格上传后常驻。
2. Apply只消费局部patch和新增已驻留资产引用；容量/旧flight错误有明确结果，不能默默重标作者revision或只更新计数而不绘新对象。
3. 接收相机/viewport并产生实际帧packet。记录对应目标文档/作者代、scene/token/view代；completion与`SceneFramePresented`两个条件都成功后才产生可作为新revision结果的观察记录。
4. 错误后保留可展示旧画面时标为history/旧revision；保作者状态与失败原因，按合法资源边界重新应用或冷恢复。不倒退已提交token、不重发作者命令。
5. 截图接口绑定实际有效帧，捕获/编码/文件输出与首次呈现主端点分开；关闭在窗口/GPU销毁前完成资源释放与退休监督。

```go
func New(device *rendering.GPUDevice, sceneID uint64) (*Renderer, error)
func (r *Renderer) Open(scene InitialScene) error
func (r *Renderer) Apply(delta ChangeSet) error
func (r *Renderer) SetView(view ViewState) error
func (r *Renderer) RequestCapture(req CaptureRequest) error
func (r *Renderer) CaptureResult(id string) (CaptureResult, bool)
func (r *Renderer) ReleaseCapture(id string)
func (r *Renderer) Status() Status
func (r *Renderer) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error)
func (r *Renderer) CompleteSceneFrame(value rendering.SceneFrameCompletion)
func (r *Renderer) SceneFramePresented(frame engine.RenderFrame, presented bool)
func (r *Renderer) Close() error
```

| DTO | 已协调字段/含义 |
|---|---|
| AssetKey/ObjectID | AssetKey为[32]byte内容身份；ObjectID为Slot/Generation uint32。纹理Key含像素/mip与RepeatU/V，模型Key含Stand烘焙几何/parts/纹理Key，不能只用路径/fourcc |
| TerrainSource | Width/Height uint32格点数、Center [2]float32、Points [][7]byte、GroundTiles []uint32；C从A冷seed一次拥有性复制，B独占点缓存 |
| GroundTexture/TextureAsset | TileID、Texture Key、Columns只4或8且行4；每个ground条目须有映射，缺失报错。TextureAsset含Key、独立RGBA mip Levels和RepeatU/V |
| ModelAsset/ModelPart | Key、rendering.Vertex数组、uint32 Indices、Parts和Unsupported；part含FirstIndex/IndexCount/VertexOffset、Texture、Blend、Alpha/AlphaCutoff、TwoSided/Unlit。C按各part真实CoordID选择UV，固定Stand烘焙，不传骨骼/Effect运行体 |
| BlendMode | Opaque=0、Cutout=1、Alpha=2、Additive=3；其他源模式标Unsupported，不冒支持 |
| Object/InitialScene | Object含完整ID、Asset Key、列主序World [16]float32、Tint [4]float32；InitialScene含DocID/Revision、Terrain、Ground/Textures/Models/Objects及Unsupported |
| HeightPoint/ChangeSet | HeightPoint含Index及Before/After [7]byte；ChangeSet含DocID、BaseRevision/Revision、Height、Upsert、Remove，不带整场景或资产。高度低14位约束与A一致；Revision必须Base+1 |
| ViewState | 独立相机Revision、实际drawable Width/Height、列主序View/Projection及Clear；单主视角，GLSL projection*view*world，C负责Vulkan相机约定 |
| FrameIdentity/Receipt | DocID、Scene/Token/Revision/View/ViewEpoch/CameraRevision；Receipt另含Submission/DeviceEpoch、FlightSlot/Count、Width/Height、CompletedUTC/PresentedUTC。B主View=1，目标更换令ViewEpoch递增 |
| FrameError/Status | Error含Stage/Identity/Submission/Message/RecoverRequired；Stage区分apply/capture/recording/submission/readback/presentation/closed。Status含DocID/Scene/AppliedRevision/LastToken、View、LastPresented、LastError、Unsupported、Closed |
| CaptureRequest/Result | 必填DocID、请求ID≤128且会话唯一、精确作者Revision/CameraRevision；最多4 pending、总保留8结果（含pending预留），会话ID墓碑上限4096。结果含Receipt、尺寸及顶部首行紧密RGBA8；B处理BGRA转换，A观察编码PNG并主动ReleaseCapture |

接线与所有权：GPU-ready owner线程`New→SetView→Open→host.SetSceneFrameSource(r)`；Open只一次，冷恢复换renderer/sceneID。New/Open/Apply/SetView/Close限owner线程；Status/CaptureResult/RequestCapture/ReleaseCapture可并发，返回自有副本。Open成功接管其输入独占slice，C不得再改；Apply返回前复制有限delta，无跨调用借用。Apply先验身份/范围并准备局部Ref再发布，失败不得半发布renderer目录。

坐标为Kaiju X/Y-up/Z＝War3 X/Z/Y。模型顶点/normal换轴后每三角交换i1/i2，World=P×Wwar3×P；普通地表索引021/231。C相机RH lookat后补回right反射、保持up，唯一负责Vulkan投影Y翻转/Z[0,1]；B基准FrontFace=CW，负det World切CCW，单面Back/双面None。公开相机仍War3 XYZ，独立期望为+X投屏右、+Z投屏上；拾取沿同一PV反解。

ResourceStats.GeometryCreated/TextureAssets是目录登记，不等于GPU已上传/预热；Visible/Culled是CPU捕获计划而非GPU执行计数。基础shader仅固定0.65环境＋0.35方向光，尚无War3 DNC/雾/阴影/荒芜替换。普通未完成frameProgress上限64，异常超限明确要求冷恢复。

对象移除核slot＋generation，同slot新代先删除旧对象；同一ChangeSet重复/交叉ID拒绝。Apply未知模型Key明确失败，不把资源冷载藏进暖摆放。高度只更新共享角点/法线halo的局部4×4块；暖对象增删不重登模型资源。Close前C先SetSceneFrameSource(nil)，B监督自己的已录制提交/lease并Destroy，不销毁整个device。

## C：宿主、资源与桥接

- 原生宿主重新实现，不直接复制依赖Service的V2 WindowHost。复用Kaiju同线程窗口before/after/close骨架，GPU创建前提取并显式核验内嵌loader；`--version`不触发GPU/runtime提取。
- NewAssetDatabase只含54个FW启动资源，PrepareRuntime核完整bundle后显式加载实际绝对模块。中文菜单/筛选窗/状态与Open/SaveAs使用Win32系统控件。单EXE离开源码后以安装目录为工作根，不要求go.mod；显式-project须绝对，tmp/bin根及子路径均核实际身份。
- 工作线程执行归档/客户端资源读取与静态解析；owner线程消费有界结果，按加载请求代次接纳或丢弃过期结果。GUI可操作并报告阶段/错误，不在GUI回调里同步整图解析。
- 实际Open/SaveAs调用Windows文件对话框，取消不改文档；相机、工具选择和Undo/Redo按钮可真正操作。工具不在GUI显示认证、API字段或内部资源实现细节。
- C适配A的作者/资源输出为B DTO；原包保护和保存序列化由A负责，C后台调用A.SaveAs并传完整ProtectedPaths，不建立另一份权威保存链。目录、材质与普通MDX静态Stand解析是冷路径，不绕回V2全地图compile。冷加载不设任意对象预算静默丢内容；未支持资产列原因与数量，纯FX/无有效主网格不假装渲染成功。
- 本地观察为有界loopback接口，独立V3连接文件/鉴权和PID创建身份，令牌不进日志/截图/回执；不共享V2配置和连接槽。
- A完成F1后独占observe；Start(app.Observation,Options{ProjectDir,ConnectionDir,Logf})，窗口关闭先Server.Close再Controller.Close。C队列64、作业元数据128、小delta响应最多256项，超过明确DeltaTruncated，不截作者事务。加载generation丢弃过期独立候选；过期recover不关闭仍为当前的作者对象，成功GameDir随候选保存供后续恢复。

## 0.1合同与新批边界

0.1当时的类型及适配已有源码和分域验收，SaveAs/新PID重开未执行；后续R1成功单列新报告，不回填历史。源码完成或shader编译不代替实际GPU/GUI，不用`any`或旧V2整包作隐藏桥接。固定Stand及仅高度低14位是阶段限制，不是长期规格。

## R1接口（0.2.0已实施，限定模块分源验收）

计划c69b437f后完整实施下列DTO与接线，最终产品来源33e03439；相关CPU/race、原批实际GPU及代表真实编辑/保存/重开已执行，各自来源见新报告，不称最终同HEAD全套重跑。上方0.1的Heights/HeightPoint与固定光表属历史，R1以Points/Terrain和独立环境身份迁移，不提供旧字段别名。

### A作者与历史

- 单worker处理`brush.begin/brush.stamp/brush.end`；Begin不盖章/不增revision，Stamp序号从1严格连续并即时有限发布，End不额外盖章。重复CommandID先核原请求再CAS，返回memo元数据不重做；失败不推进序号，Noop可接纳序号但不增revision。
- `BrushRules{ID,MinHeight,MaxHeight,MaxSlope,SmoothNormal[2],SmoothReverse[2]}`由C按真实UI/MiscData、UI/WorldEditData与地图逐键覆盖准备，ID含实际来源和正文SHA。MaxSlope传原度数，由A按原初始化因子bits0x3C8EFA36及<85闸门计算松弛；该因子是静态证据，不是执行样本。首批Tool仅raise/lower/plateau/smooth，Shape circle/square、Size1..8；BrushBegin含StrokeID/Tool/Size/Shape/RulesID，Stamp含StrokeID/Sequence/World/Shift，End含StrokeID/LastSequence/Cancelled。
- BrushReceipt返回Change、StrokeID、NextSequence、Ended/Cancelled。State增ActiveStrokeID/StrokeSequence；手势期间普通Apply/Undo/Redo/Save/Recover明确ErrStrokeActive，由C排End再操作。
- 非空手势封成一项外层Undo；事件已经发布，取消仅结束且仍可Undo；同点合并首before与末after、净零不留历史，已耗revision不倒退。历史预算逐stamp预检；这是V3设计，非KKWE最终外层Undo树实证。
- ChangeSet以`Points []TerrainPointChange{X,Y,Before,After [7]byte}`迁移Heights，增加typed DirtyChunk与Updated before/after；Edit.Update仅Position/Angle/Scale，不改type/variation/flags/life/drop/创建编号或Handle。ReadTerrain(expected,rect)返回DocID/Revision/闭区间和自有7B点，最多4096点，不反复InitialScene。
- **PlacementPolicy已根确认**：OpenOptions接收只读`func(PlacementIntent)error`，Intent含Before/After及双方是否存在。A在完整计划之后、正文/桶/历史游标之前统一调用，覆盖Add/Remove/Update及UndoRedo；nil对象policy失败关闭，replay不重做。C每Doc冷准备完成后一次同步发布immutable manifest，未就绪拒写，不能I/O/重入Document或用客户端bool授权；前后对象都须pathing明确none且B支持其实际消费者。
- **TerrainPolicy已根确认**：`TerrainIntent{Points []TerrainPointChange;DirtyChunks []DirtyChunk}`及`type TerrainPolicy func(TerrainIntent)error`进入OpenOptions。A在全部实际点、松弛/法线/派生halo规划后、任何作者/历史/桶提交前统一检查，覆盖Apply及UndoRedo。切片只在调用期间只读借用，不保留/修改/I/O/重入；C同一冷manifest判断实际支持域，nil/未ready/unknown失败关闭，CPU夹具显式允许。触及未支持水/悬崖/坡道/岸线等域整命令拒绝，不能只查初始stencil或由客户端布尔值绕过。

### B地表、环境与局部接纳

- ChangeSet使用`Terrain []TerrainPointChange{Index,Before,After [7]byte}`、`Dirty []DirtyChunk{X,Y,Mask}`及`Updated []ObjectUpdate{Before,After}`，不与旧Height并用。R1合法字段只ground word低14位，保高2位及其余5B；B独立核实际闭包，A传空dirty不能省重算。
- GroundProfile选择显式`KKWEEditorD3D8/TextureQuality=2/LegacyMaxDimension=512/UVQualityCache=0(S64)`。这是V3本批兼容配置，非KKWE现场值。BLP选级依据capsFold/relativeMip；TGA本批仅质量2保原尺寸、SourceMip=0，不能套BLP的512折叠或人为拒绝1024原图，真实Vulkan能力/创建失败另报。地表先去已有扩展，再逐格式TGA→BLP，格式内部按地图/客户端读取；坏地图读取不伪装缺失。GroundTexture携SourceMip，TextureAsset区分三类采样；普通ground只交所选一层、linear min/mag＋clamp＋noMip，Key含像素/源级/采样配置。TGA质量0涉及外部/生成低级，质量1颜色创建/量化尚未闭合，均明确不开放；原BLP质量边界不变。依据[work24原创建与TGA独立域](../../../war3dll/work24_mip_audit/README.md)及[补核r1](../tmp/research-adoption-20261022/b-render/tga-ground-audit-r1.json)，不冒原D3D实机上传已证。
- InitialScene新增ShadeSource：原SHD独立bytes、SavedPresent、四行LUT及阴影/边界开关。C严格区分缺失/坏成员，按实际MiscData端点和明确目标选项构造；尺寸为4×tilesW乘4×tilesH。B负责已选阴影域的低位/6×6halo/饱和index/Y后X seam/每chunk shade及对象前独立mode2 pass；对象LUT按位置取色另域。根已裁决R1只做SavedSHD receiver子链，不冒全部地面阴影。[work18 bshd bitmap贡献](../../../war3dll/work18_boundary_oracle/shadowgate3-contract.md)与动态投影未作为完整模块纳入，C对象policy拒绝这些消费者，高度完整dirty若需要其重算亦预提交拒绝；不凭资源路径造bitmap投影，不静默改原字节。
- EnvironmentState含Revision、TimeOfDayHours、Terrain/Unit LightingState、Fog、LightingEnabled；LightingState含Ambient和Directional列表。C读WorldEditData的TerrainLights/UnitLights及原MDX LIGHT/节点轨道，按显式12:00固定采样，静态RGB/动画BGR、字节量化及强度分别消费。Direction是传播方向，C给-XZY(native world+Z)，B取dot(N,-D)。Terrain/Unit两槽不等于新增单位实例。当前KKWE编辑器显示策略显式Fog=None，W3I游戏雾声明/原字节保留，不冒游戏雾已显示；FogOfWar/LUT是另一系统。固定时间不冒实时昼夜。
- `SetEnvironment(EnvironmentState)error`限owner线程原子安装，不整图Prepare。FrameIdentity/Receipt/CaptureRequest新增EnvironmentRevision，截图同核DocID/作者/相机/环境和completion＋present；资源换代另域。本批不半接完整模型clock/FX。
- 原生法线kernel 571CE0普通非ramp静态补证已采纳，见[规格/边沿规则](../tmp/research-adoption-20261022/normal-kernel/normal-spec-r0.md)。该分支已纳入本批相关合同/GPU；首轮零符号失败后保留原叉积顺序及零乘项，实数代数简写不能作为IEEE逐bits等价。静态材料仍未执行原指令/像素oracle，额外坡道/形变分支未因此支持。

### C桥接与宿主

C提供源/SHA绑定的BrushRules、固定环境/SHD输入和不可变对象manifest；将A X/Y完整点变更转B Index，原GroundBytes镜像按成功delta更新，不拿零填充补未知。输入样本绑定DocID/作者镜像/cameraRevision，有序排Begin/Stamp/End，切图/失焦/工具切换/Save/Undo先结束活动手势；过期样本不重定向到新文档。

Command的公开笔刷正文为`BrushBegin *editdoc.BrushBegin`、`BrushStamp *editdoc.BrushStamp`、`BrushEnd *editdoc.BrushEnd`，只接受与Action对应的一项，不混其他Edit。GUI的可信自动前态标记私有，不经Observation；同worker执行时绑定实际作者代，连续stamp不依赖逐次present，不因预读同revision互相CAS失败。HTTP仍需显式DocID/ExpectedRevision。`Observation.ReadTerrain(docID,expectedRevision,rect)`核文档后调用A闭区间4096点读取；`Job.Brush`只保留笔刷元数据，大delta仍受256项摘要门。

Snapshot增加Brush、SelectedObject、HostLifecycle及Capabilities；能力统计为冷准备结果，含支持地块/示例点、拒绝原因和可编辑profile数。pathing活/死两域都须明确none，bshd只用已证真实bitmap/anchor界定拒绝范围，未知handler不猜主mesh半径。潜在Shoreline位经实际冷拓扑/完整halo核验，不作为全图拒绝开关。

`Profile.ModelShadow`保留普通doodad的dshd布尔资格，SLK整数/W3D整数覆盖按非零为真，空SLK为零；`Shadow`仅承载destructible bshd字符串，异常类型保持unknown。原链502740→54A9E0写caster位，560A20由确认后的用户“生成阴影”命令消费；高度562420→5620B0只重建receiver，不重写原SHD。因此dshd=true不全图封锁高度，保原SavedSHD与已支持receiver链；原SHD可能已有烘焙结果，不能把caster资格误称每帧缺少投影。本批未实现模型阴影重新生成，该caster对象写暂未开放；普通doodad编辑与手动烘焙的完整语义留后续完整模块。bshd实时固定bitmap贡献另未接入，仍按实际位图影响区拒绝；真正未知handler仍失败关闭。见[限定静态裁决r1](../tmp/research-adoption-20261022/doodad-shadow-audit/dshd-facts-r1.md)及[完整原链](../tmp/research-adoption-20261022/doodad-shadow-audit/native-closed-chain-r0.txt)76–81、129–135、157–417、442–684行，并非原客户端实机新增验证。

最小化/resize/resume通过`SetSuspended`统一处理真实drawable、等待呈现/失效状态和ViewEpoch；不丢作者、清作业或伪呈现。暂停不产新包，恢复必须新token/当前尺寸/相机/环境及真实双回调；过去author版本未独立呈现可明确superseded，不能借新帧冒旧job成功。指针按/移/放有序、队列63项并预留取消位，失焦或积压结束手势；导航可合并。观察只调用同一app队列，不直接改Document。新增文件由根最终白名单冻结，不扩A/B/FW。

宿主唯一持续入口为`Host.RunNextFrame`的owner帧队列，回调结束只续排一项，在Window.Poll之后执行；空文档、加载失败和暂停仍处理UI/队列。FW的`Host.Updater`为ConcurrentUpdater，不能从其worker调用Win32或renderer owner操作；不覆盖框架已有Updater回调，也不再挂第二个before-render入口。首次owner线程身份被冻结，错误线程不执行UI/GPU。原gui-r0不响应/AltF4未关闭为真实观察，线程等待链是静态定位、未取得现场goroutine堆栈；后续候选真实打开/响应及最终r5窗口链已证，范围见验收报告。

本轮冷输入[原r0](../tmp/verification/r1-cold-inputs-r0/report/cold-inputs.json)中17地表有11张TGA被旧门拒绝，普通dshd误合流使旧能力0/230400。该失败保持；[修复后r1](../tmp/verification/r1-cold-inputs-r1/report/cold-inputs.json)已完成聚合且issues为空，实际候选201988/230400格、19/512 profile可编辑，真实Western冷打开/呈现已证。单格统计不保证任意笔刷/松弛/halo通过，最终窗口恢复与保存边界按0.2报告单列。

作者纹理涂刷、荒芜、含footprint对象/WPM贡献合并、全目录冷载、动态模型/时钟等保留后续完整模块。参见[施工计划](CONSTRUCTION-PLAN.md)、[D-01](RENDER-BEHAVIOR.md)和[D-02](EDIT-SAVE-DEPENDENCIES.md)；全批源码/合同齐备后集中验证，集中完整修复再复验。

### 集中宿主修复与尺寸投影合同

本机PointerSample.InputID只在宿主/App之间识别手势，不是HTTP自动授权字段。Pressed先入队再调用可能同步重入的SetCapture；正常Up先排Released并撤active，再ReleaseCapture，后续空闲失焦/capture通知不能作为后来手势的Cancel。真实取消仍排带本机ID的终止，App拒迟到旧ID结束新手势；回调不再直接End越过已排按/移。菜单在旧输入终止之后由owner执行，本轮屏障不把后来点击套用旧工具；驻点补采样只Held，不制造Pressed。队列保63普通项＋1终止预留，每手势诊断有界；候选派发与worker实际接纳计数分开，取消不回滚已提交作者。

Job保留原失败；当前作者错误绑定同代作业顺序，较旧完成或跨图结果不清/覆盖新失败。后续成功可将已拒绝请求降为历史；作者已提交但桥接/呈现失败时，Noop或Begin不算恢复，必须新的真实匹配receipt。UI本地、帧和交换链错误用三个固定槽，同错/身份重复只计抑制数；新错误、身份或恢复状态仍记录，日志不每owner帧重写同错。

PresentationPending由B报告空链/零drawable的暂态，不耗新token、不假capture/completion/present。C在实际owner帧Tick前，仅HostActive、正drawable、logical有效且交换链invalid/Images0时调用既有RemakeSwapChain；nil返回还须后验IsValid且Images非空。失败250ms起至2s有界退避，不改FW；暂停/resize/空链在消息与队列服务后无锁等待16ms，普通可呈现帧不加等待，避免无包早退时空转。实际格式、尺寸/epoch和票据仍由B核验。c3eb892/fc5964e已有相关CPU/race与代表最小化恢复证据，具体范围见[协议事实](PROTOCOL-AND-EVIDENCE.md)。

Camera.Revision同时标识姿态和投影。HostState收到正尺寸实际变化时，与width/height在同锁内递增发布相机版本，保持姿态；重复正尺寸、零尺寸最小化、仅生命周期切换不递增。原生WM_SIZE/调整回调只记输入生命周期，实际owner帧是尺寸唯一发布者，始终用与renderer相同的drawable来源；客户区查询只用于暂停/调整和命中判断。SetCamera在同一锁内接续当前版本，不接受调用方自定代次；相同姿态/FOV/Near/Far请求幂等，不消耗版本，也不清掉已有cameraPending。uint64饱和后仍允许同值请求或同尺寸暂停/恢复，真实变化拒绝并保原状态，需要新会话才能继续发布。Navigate零dx/dy/wheel不执行三角运算或SetCamera，宿主也不派发零位移浏览；真实平移/环绕/滚轮保持原路径。B仍拒旧版本及同版本不同View，尺寸改变的target/ViewEpoch由B按原合同建立；只有新尺寸/相机身份的真实双门票据才是呈现事实。[尺寸合同](../internal/app/viewport_lifecycle_test.go)、[导航/稳定票据合同](../internal/app/navigation_test.go)与[原生回调合同](../internal/nativehost/viewport_windows_test.go)已在最终导航两包CPU/race范围通过；r5最大化/还原稳定相机、新帧与真实浏览拖动也已证。未扩未知Token0失败的降级规则，不将代表窗口扩大为所有环境的普遍保证。
