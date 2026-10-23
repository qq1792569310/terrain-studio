# R5 / 0.6.0 普通水完整模块施工计划

2026-10-23。**根已判R5 / 0.6.0限定普通水模块通过；完整V3仍未完成。**计划来源`f798985b29fe598b1655d2bcc15fd64cd0617fba`，开发4173792、集中修复7dc716a与最终仅颜色测试夹具修复`8f2c711206ac9c8e81130015c032cf2ad3361d30`分源登记。实际CPU/race、shader、GPU、生产构建和Western窗口见第13节及[0.6.0验收](ACCEPTANCE-0.6.0.md)，不冒最终SHA全套重跑。版本仍0.6.0，以下保已采纳规格与历史失败。

上一已验封存产品为0.5.0，来源`e6b6ce753082cab4c2053fde657d66a3636fcb39`，验收维护提交`a0414fd58a69fdf310fa78e4b6b543b426175a1d`。[145项封存清单](../bin/0.5.0/e6b6ce753082cab4c2053fde657d66a3636fcb39/r4-production-r0/acceptance-manifest-r0.json) SHA256 `e879573763da8bcd2cd8371cf8e52aa0bc608a1da8e4c69eecce2286f02811ff`；[0.5报告](ACCEPTANCE-0.5.0.md)与旧产物不追改。完整V3未完成，0.4真实GUI动作内定位未验项继续保留，API不能代替。

## 1. 完整端点与原目标

本批接通：真实冷水定义和全声明帧槽 → 原静态ground/layer/ramp、格/角深度及颜色 → 原UV/Z/纹理类型相位 → 共同24B队列与实际普通水绘制 → 单一wall输入/场景暂停 → 联合模型和水的冻结sample/capture/恢复 → 现有合法height对水派生的局部原子一致性。

项目主线是地形预览＋编辑。既有阻挡/可通行贡献与WPM只服务编辑/保存一致性。本批不改作者editdoc/Save核，不新增深浅水、水位、崖坡、岸浪作者工具或游戏模拟；不为了能画水开放尚需岸线/复杂消费者的作者域。静态layer/ramp是普通水深度的真实输入，不因solid悬崖模型未画便全图拒水。完整水编辑、岸浪、专用崖坡、局部灯/运行形变、FX、完整环境和共享RNG继续总路线，不能永久省略。

## 2. 原文、V2补充与本批裁决

主输入是同SHA KKWE静态原码，不把旧摘要、Game目标公式、V2画面或本Vulkan结果冒原机像素oracle。精确来源见[A水时基](../tmp/r5-20261023/a-water-clock/water-clock-facts-r0.md)、[A纯核事实](../tmp/r5-20261023/a-water-math/water-math-facts-r0.md)、[A静态ground最终接口](../tmp/r5-20261023/a-water-math/ground-interface-r0.md)、[B完整绘制候选](../tmp/r5-20261023/b-water-design/renderer-water-candidate-r0.md)、[B数学/时钟对齐](../tmp/r5-20261023/b-water-design/math-api-alignment-r0.md)、[B active-list补充](../tmp/r5-20261023/b-water-design/active-list-contract-r1.md)、[C资源事实](../tmp/r5-20261023/c-water-resource/water-resources-r0.md)和[C完整集成候选](../tmp/r5-20261023/c-water-design/water-integration-candidate-r0.md)。候选旧段落与下列最终裁决不同时，以本计划为准。

| 层 | 已闭事实与采用边界 |
| --- | --- |
| 冷水行 | W3E主tileset→`<字母>Sha`，真缺行才LSha；W3I LightTileset不选水行。5EEBA0后续重新查原Sha的全局字段不随首类型回退泛化 |
| 字段/相位 | 5EED50、5EFC90已闭：cells归一XY；Z/UV严格越界及单次wrap、f32落位、两次_ftol/signed余数；texRate是帧/秒，不是毫秒/帧 |
| 深度 | KKWE 5EEFE0/572BC0/5EFC00：任意split两段inclusive、后段覆盖split、逐通道x87/整数转换；不套Game的中间f32与乘除顺序 |
| 有效ground | 608880/608930 flags7→静态raw/layer/ramp完整原叶；128步高由5A7D20→5A7D30原writer及常量实读闭合，不取BSS或猜值；MaxHeight仍取真实Misc |
| 资源补充 | 原工厂去扩展TGA→BLP/NULL槽不压缩已闭。map-first、TGA缺级生成及NULL常量的明确V2实现是补充，不冒原Storm挂载/全部757CE0像素/构造ABI新实测 |
| 参考环境 | 固定RNE/64位有效数的可移植x87模型、坏值整笔拒绝是显式V3策略；原运行FPCW/CRT全域尚无动态oracle |
| 控件/时钟 | 场景暂停冻模型＋水；速度仅模型；模型seek不重置水。根采纳的V3编辑器兼容政策，不冒完整KKWE菜单setter/隐藏轨迹已证 |

[30项施工前保护基线](../tmp/r5-20261023/root-coordination/protected-inputs-before-r0.json) SHA256 `7defcdd56fa3a0d928a07e15e8b50e2925a21e0f479b070d362b374c4e7c9172`是事前身份，不能当事后通过。V2只读，config内容禁止读取，只能哈希；研究原件/封存产物不改。

## 3. 冷资源有效域与错误分类

只有W3E存在WaterFlag才创建普通首类型；没有标志时Water=nil，不读取无消费资源或造空clock。普通首类型TypeIndex=0，不能从`Dee`字符串推断深水编辑/自定义类型。输入来自完整原W3E，不只可编辑普通格。

每个请求路径执行地图优先，仅明确成员缺失回客户端；客户端patch→xlocal→x→base。坏读、CRC、解包或权限错误不换同名来源。Misc沿UI/MiscData再war3mapMisc逐键覆盖，不做稀疏SLK整表/客户端合并。

| 必需输入 | 完整规则 | 缺失或损坏策略 |
| --- | --- | --- |
| Water.slk/首选Sha/LSha | 格式有效，保请求行和实际选中行 | 缺表、坏表、双缺行错误；不造默认水行 |
| height | 真实finite float32×128后落f32世界偏移 | 缺/空/坏/溢出错误，不回0 |
| cells / numTex | 实际正int32；全N槽，整数分配/索引可表示 | 缺/0/负/坏错误，不回2/1；不拿V2的512当原格式上限截帧 |
| texRate / texOffset | 真实finite rate>0；offset int32，交A核实际有符号运算/索引 | 不默填15，不把rate0变静止水，不正模修补负索引/绕溢出 |
| min/max/rate XYZ | 每列finite float32，min<=max，rate可负；只XY按cells×128归一 | 缺/坏不造(0,0,0)/(8,8,1)，不统一取abs |
| revX/revY / lighting | 实际int32，!=0 | 缺或坏不猜true/unlit |
| alphaMode | 实际int32；0..4映射2/3/4/5/1，其它合法整数按原branch到0并诊断 | 非法类型与缺失错误，不当有效mode0 |
| 四组深浅RGBA | Smin/Smax/Dmin/Dmax各通道实际整数0..255 | 缺/坏不借样本色或V2数字默认 |
| `[Water]` MinDepth/MaxDepth/DeepLevel | 实际float32，Min<Max，原split在1..254 | 缺/坏、零长段、越界等原无防御域显式错误，不回10/64/72 |
| `[Terrain]` MaxHeight | 真实finite float32，交A CompileGround | 缺/坏不造数字；原固定layer/ramp步长另由A原核持有 |
| texFile | 必需列，实际声明字符串；每槽prefix+`%02d` | 声明列内空/省略按空prefix请求`00`等并诊断；真缺列/坏类型不伪装空 |

缺表/行/列、缺单元、显式空、合法零、非法非空、坏读/坏解析分别记录，附真实归档、路径、行/列、SHA。V2原查看器数字默认保留为研究边界，本批不采纳为成功数值来源。原Sha重新查询的CT+800/+1844/+1848及岸浪字段未消费默认不猜；既有R2 pathing真实规则不从显示回退重写。

### 每声明帧槽与mip

原0..N-1全槽按声明序保留，不能只收成功项或首缺帧便截断。每槽分别执行TGA→BLP，保实际源和typed阶段：

1. 明确缺成员继续格式候选；同路径坏读错误，不落客户端或伪造缺失。
2. 可定位的头/格式构造NULL可继续下一格式，保原因。已选非NULL对象后的像素/mip/设备错误必须失败，不换来源、不省略槽。
3. 全部构造NULL的原槽采用已定位V2兼容：8×8 RGBA(0,0,192,64)，实际Gx flags1。诊断标V2NullConstructorCompatibility，不冒KKWE完整尺寸/ABI现场已验。
4. 正常槽最终Gx0x0E，linear min/mag、nearest mip、双wrap。BLP保当前明确Quality2/legacy cap512选级及全部有效原mip；TGA保原尺寸，不套512门。有效TGA外部`_mipN.tga`和真正缺级生成按V2明确整数alpha加权规则补充，生成来源独立标记；坏覆盖不靠生成抹去。
5. 槽profile、实际flags、全有效mip尺寸/像素/sourceMip入身份；GPU内容可去重，原槽序不能合并。CPU登记不等于首次可见GPU已热，无任意预算悄悄丢内容。

## 4. 唯一A纯核与B/C公共DTO

A独占新包`internal/war3/water`，不在C/B复制第二套原数值数学：

```go
type PhaseRules struct {
    Cells int32
    Min, Max, Rate [3]float32
    Reverse [2]bool
    TextureCount, TextureOffset int32
    TextureRate float32
}
type PhaseState struct {
    Offset [3]float32
    Direction [3]int32
    TextureTime float32
    TextureIndex int32
}
func SecondsFromMilliseconds(uint32) float32
func CompilePhase(PhaseRules) (*PhaseDefinition, error)
func (*PhaseDefinition) InitialState() PhaseState
func (*PhaseDefinition) Advance(PhaseState, float32) (PhaseState, error)

type DepthRules struct {
    MinDepth, MaxDepth, DeepLevel float32
    SMin, SMax, DMin, DMax [4]uint8
}
func CompileDepth(DepthRules) (*DepthDefinition, error)
func (*DepthDefinition) Color(float32) ([4]uint8, error)
func (*DepthDefinition) LUT() [256][4]uint8

type GroundRules struct { MaxHeight float32 }
type GroundDeformation uint8
// Unknown=0、Inactive=1、Active=2；只有显式Inactive可用。
type GroundView struct {
    Width, Height uint32
    Points [][7]byte
    Deformation GroundDeformation
    Patch map[uint32][7]byte // 实施期批准的可选同步只读overlay
}
type CornerSample struct { GroundZ, StaticZ, Depth float32; Wet bool }
func CompileGround(GroundRules) (*GroundDefinition, error)
func (*GroundDefinition) GroundHeight(GroundView, uint32) (float32, error)
func (*GroundDefinition) WaterCorner(GroundView, uint32, float32) (CornerSample, error)
```

实际GroundDeformation常量名为`GroundDeformationUnknown`、`GroundDeformationInactive`、`GroundDeformationActive`。Definition私有不可变；GroundView仅同步只读借用、A不得保留。实施期根批准`Patch`增量：所有原点/邻点读取先核overlay，不写入或retain；B先验证完整patch键域/7B事务，A按维度/query及每次实际访问点做O(1)核验，不让每个水角扫描整patch。GroundZ供原bounds消费，不由Depth反推；Wet保原未落位ST0比较，StaticZ先f32后Depth，避免B自行拼近似。正常静态layer/ramp完整纳入，不改solid崖坡作者核。608930的ramp查询坐标来自`index & 0x3ffff`，但base/layer仍取原point记录；5EF710的Depth查询采用真实角坐标，两路不能合并。大于18位源点序号时必须覆盖索引别名的反向失效，不能只普通±2 halo；允许B对该域保守重算完整water/bounds，不重建全包/renderer。正常未别名域按原实际±2依赖，保边缘NULL与原3×3邻域序，不填虚构邻层。

当前V3没有运行形变producer，C显式传Inactive；不按地图有脚本便猜活跃，也不把所有地图拒载。Unknown或Active而无实际provider明确unsupported，不能默认零。完整62F2B0效果生成仍留总路线。

B公共DTO按下列冻结规格落types并由C接线，实际分源验收边界见第13节：

```go
type WaterMotion struct { Min, Max, Rate [3]float32; ReverseUV [2]bool }
type WaterSlotProfile uint8
// WaterSlotOrdinary=1；WaterSlotNullFallbackV2=2。
type WaterTextureSlot struct { Texture AssetKey; Profile WaterSlotProfile }
type WaterDefinition struct {
    Key AssetKey
    TypeIndex uint32
    RowID string
    Frames []WaterTextureSlot
    HeightOffset float32
    Cells uint32
    TextureRate float32
    TextureOffset int32
    Motion WaterMotion
    MinDepth, MaxDepth, DeepLevel float32
    DepthRGBA [4][4]byte
    GlobalRGBA [4]byte
    Lighting bool
    FilterMode uint32
    NativeSamplerFlags uint32 // normal0x0E，不覆盖单槽fallback1
}
type WaterPhaseState struct {
    Definition AssetKey
    UpdateSerial uint64
    Offset [3]float32
    Direction [3]int32
    TextureTime float32
    TextureIndex int32
}
type WaterFrameInput struct { CatalogHash AssetKey; Types []WaterPhaseState }
type WaterDeformationMode uint8
// WaterDeformationNoneInPreview=1；WaterDeformationUnsupportedActive=2。
type WaterSource struct {
    Definitions []WaterDefinition
    GroundRules water.GroundRules
    Deformation WaterDeformationMode
    Phase WaterFrameInput
}
// InitialScene.Water *WaterSource
// ModelFrameInput.Water *WaterFrameInput
// Receipt.WaterSampleHash AssetKey
```

Deformation的0或UnsupportedActive拒绝；NoneInPreview对应A显式Inactive。WaterSource深复制，C真实MaxHeight传GroundRules；每个定义key、全槽profile和源目录形成由`render.WaterCatalogHash(WaterSource)`唯一编码的catalog，排除Phase自身；C的WaterDefinition.Key覆盖typed定义及实际来源manifest，不能另造一套catalog算法。C冷Prepared.Water自有A Phase/Depth定义、原始字段和来源manifest，热路无I/O。类型状态和UpdateSerial由C持有，不塞进A的纯核；B验证、复制并冻结，不调用Advance。

## 5. 唯一wall输入与相位生命周期

单owner Tick只读一次now。模型沿现有micro/nanosecond积分与模型Speed；水有独立单调anchor，先算累计整数毫秒tick再相减，不逐轮floor(dt)丢亚ms余数，不读模型Timeline或GlobalElapsedMS：

```text
elapsedMS = floor((now - waterAnchor)/1ms)
deltaMS = elapsedMS - previousElapsedMS
waterSeconds = water.SecondsFromMilliseconds(uint32(deltaMS))
```

A converter精确整数乘`8589935`后乘2^-33并一次RNE，不能先float64秒双舍入。原两钟min在本V3唯一输入政策下取同值，不冒原现场双钟全部复刻。倒退/溢出/单次delta超uint32明确失败，不秘密截断或取低位。

| 端点 | 规定 |
| --- | --- |
| 新Doc构造 | Offset/TextureTime/index原0、Direction全+1、UpdateSerial0；install建立基点，不消费后台冷加载时长 |
| 首次实际update | 构造态与首update分开：新Doc第一active owner更新以dt0调用一次Advance，应用原边界/texOffset；不为了首frame把构造态伪称已update |
| 暂停 | 统一冻结模型和水，更新计时基点但完全跳过Advance；Advance(0)非恒等，不能冒暂停 |
| 新Doc已暂停 | 保构造0态，第一次恢复active才执行一次首update；暂停重复capture不会应用offset |
| 模型速度/seek | 速度只模型；seek/sequence/global-offset不改水state。Pause的范围在菜单和标题写清 |
| minimize/resize/pending | 沿现生命周期更新基点、不推进、不补隐藏dt；恢复重基点 |
| A Advance失败 | 全type候选不提交，旧phase/serial保持，保存实际未接纳step输入并阻断后续更新；不得用恢复悄丢该失败delta或部分推进某type |
| B Prepare失败 | 已被C接受的ahead phase保留；旧ready body/receipt不重标，新推进阻断；重试用同phase，不再Advance |
| 同Doc renderer恢复 | 保原state所有bits/UpdateSerial及是否已首update，核同catalog；成功重基点，安装不额外Advance0或追恢复耗时 |
| 新Doc Open | 新phase；旧命令/capture不跨图，旧Doc未关闭前的候选失败仍保旧作者 |

正常active实际update即使dt0也不可擅自省掉；每type按原序算私有候选，全部成功才接受一次并增各UpdateSerial。正常活跃阶段累计anchor不丢亚ms；暂停/恢复的显式重基点是生命周期策略。GPU安装使用本轮唯一now并标记下一实际tick先换基点，冷登记或恢复的同步耗时不补入动画；新Doc仍只在首个实际active更新执行一次dt0。

作者Apply/UndoRedo只改相关静态水几何，不重建类型或补相位tick。恢复继续原FixedShadowState＋ModelRecoveryState和唯一完整PendingShadowChanges，保持四槽作者前置背压；不另造水作者tail或重Bind A暖pathing。首次GPU Open失败也保真实CPU base与冷phase，失败重试不消费这些输入。

## 6. 几何、颜色、原active集合与共同队列

- 每格四角任一WaterFlag角满足静态水高减有效ground严格>0，生成完整四角quad；等0不选，不删“干角”。StaticZ为原water low14/4-2048+SLKoffset；不重复加ground layer。
- 静态UV保原tile `% cells`、倒数及f32落位；相位只在draw加U/V/Z，不逐帧CreateGeometry。波动Z不重算depth色或Object LUT查询原点。
- 深度RGBA先逐byte乘全局水RGBA/255，再RGB乘Object LUT/255；alpha独立。Unit DNC在源RGB乘raw灯和后才clamp，不套现有先clamp灯和的helper。Fog仍按明确环境输入，当前编辑器Fog=None不冒游戏雾已呈现。
- 水mask8/9禁depth-write，LEQUAL/单面；mode0无alpha test、mode1 ref192、mode2..5 ref4；完整混合按原水合同，mode2为SrcAlpha/OneMinusSrcAlpha，不借模型additive策略改状态。
- 新水shader两入口，frame uniform/每包相位push和单选纹理Count1，不能N张descriptor table强求可选扩展。真实资源/旧flight退休沿FW现有owner，不改第三方。

### 共享24B原序输入

必须按B r1原两级active算法，不可任选modern water AABB缩前缀：

1. 全4×4源chunk目录row-major；terrain footprint XY±128及原静态ground/type0水Z min/max，排序点仍原chunk中心与静态(minZ+maxZ)/2。最后不满块的源footprint和真实几何范围分开。
2. 先严格XY矩形相交，再原六平面/选角式：六个都<0接纳，切线0拒；保原追加序。不能把notes对return1的反注当实际函数。
3. camera scope从同包真实Vulkan VP和clip域反投构造：矩形为视锥角的XY范围、外平面和最小支持角表一次冻结；只有该上游camera数值发布是显式Vulkan后端映射，不冒原256B现场/全部可见集合逐项oracle。
4. type倒序×active原序无条件收水kind5/priority=-100项，空geometry也占共同24B前缀；再原调用顺序模型producer，共同Native10000和固定CRT；20B仍独立。不能尾画水、分水表10k、按water可见格/GPU驻留预过滤。
5. 旧packet持自己的scope、列表、队列、几何/纹理引用及页。新相位、height、相机或恢复不原地覆写；延迟提交旧包仍画旧样本。
6. 本批原双级active结果**只用于新增水的24B producer**；现普通地表/shade保持各自既有可见路线，不借水模块附带改变它们的像素/收集集合。两域仍用同一冻结camera输入。

B整model＋water成功后才一次发布冻结正文、当前header和R4 cache commit；水失败不能留下半新model/cache。同步借用C resolver/phase只在Prepare调用内有效，返回后无closure；C不持锁做GPU工作。

## 7. 帧、观察、能力和GUI

沿现Doc/Scene/author/Camera/Environment/SimulationRevision/SampleSerial，不加空WaterRevision/ClockEpoch/ResourceGeneration。Receipt.WaterSampleHash只编码本包实际水目录、phase、槽、源chunk/颜色和队列；无水为零，ModelSampleHash仍模型域。

capture仍预订接纳后的精确完整sample，冻结模型和水到真实completion＋present；重试/读State/编码PNG不推进clock，也不永追latest。旧receipt不能证明当前水状态。

C `Snapshot.Water`有界0/1类型，展示存在性、CatalogHash、显式Deformation、已接受phase及对应最后完整Prepare的phase/sample；实际present仍认Render.LastPresented。原逐槽来源/失败详情在显式诊断，不每帧全量格式化。没有新控制路由。

A实际observe直通：PNGReceipt新增`WaterSampleHash string json:"waterSampleHash"`，实际completed receipt编码64小写hex，无水也64零；GET PNG头`X-V3-Water-Sample-Hash`同值，POST PNGReceipt也同值。只能取该capture实际receipt，不读latest。请求字段/认证/预算/双门不变。

菜单段“预览动画”，暂停“暂停/继续场景动画”；动作/定位和速度明确模型范围，倍率“模型速度 ×…”。不增水定时器或owner回调，不重造picker/输入；0.4 GUI seek未验项不借这次改词或API消除。

冷能力分普通水可预览/无水、坏输入、fallback槽、静态ground支持和UnsupportedActive。**本批不放开水域作者资格。** TerrainPolicy仍核实际全点＋松弛/halo；因岸线/崖坡等尚未闭消费者拒绝时写具体依赖，不说“普通水未实现”。地图其它地方有水不全图拒编辑。

既有合法height仍须局部同步wet/深度色/几何/bounds与地面、法线、receiver，候选资源齐后一次提交；不只看water word/flag变没变。C传原full7B/typed dirty，不能删真实halo凑资格。phase和播放不改作者Dirty/history或Water.slk/Misc/W3I/Save写集。

## 8. 精确owner与文件白名单

按用户最新要求固定复用新三名Sol/max：A `v3_math_sol`、B `v3_render_sol`、C `v3_integration_sol`；不再使用或唤醒旧三人，新三人不得继续派生。根持Git/集中验收，A/B/C不跑验证、不改对方源，不改FW/gitlink或V2。所有产品路径已在f798985后获根明确授权，R5-r1增量见第12节；Git及全部运行仍归根。

| owner | 修改/新增路径 | 完整职责 |
| --- | --- | --- |
| A：8新纯核 | `internal/war3/water/{types.go,native_float.go,phase.go,depth.go,ground.go,water_test.go,ground_test.go,reference_test.go}` | 唯一有限数/舍入、phase、LUT、ground/ramp及独立参考 |
| A：3既有观察 | `internal/observe/{types.go,png.go,png_test.go}` | actual水hash元数据/PNG头，无新路由或作者修改 |
| B：10既有render | `internal/render/{types.go,renderer.go,terrain.go,terrain_profile.go,resources.go,frame.go,model_sample.go,model_order.go,model_pages.go,completion.go}` | DTO、冷拥有、联合原子发布、原active/共享队列、冻结页/双门 |
| B：4新生产 | `internal/render/{water.go,water_color.go,water_frame.go,water_material.go}` | 消费A、块/局部patch、材质/相位冻结，不另做原数学 |
| B：4新shader/产物 | `internal/render/assets/{water.vert,water.frag,water.vert.spv,water.frag.spv}` | 两入口及核准SPV，无旧shader改动 |
| B：6新合同 | `internal/render/{water_test.go,water_color_test.go,water_reference_test.go,water_order_test.go,water_lifecycle_test.go,renderer_r5_gpu_test.go}` | 原色/队列、失败原子、旧packet/flight和实际GPU |
| B：3既有构建 | `build/windows/version.rc`、`scripts/build.ps1`、`scripts/verify-related.ps1` | 0.6.0/0.6.0.0及真实相关选择器，不重旧性能矩阵 |
| C：7资源 | M `internal/sceneimport/{import.go,capabilities.go}`；N `water_resources.go,water_textures.go,water_mips.go,water_resources_test.go,water_textures_test.go`均在同目录 | 全冷资源/typed来源、profile、A规则、manifest与准确能力 |
| C：12 app | M `internal/app/{types.go,controller.go,playback_clock.go,playback.go,recovery.go,playback_test.go,recovery_test.go}`；N `water_types.go,water_clock.go,water_clock_test.go,water_integration_test.go,water_recovery_test.go`均在同目录 | Version0.6、唯一tick/相位、联合Prepare/恢复、有界State及直接fixture |
| C：5 nativehost | M `internal/nativehost/{playback_controls.go,playback_windows.go,ui_windows.go,playback_controls_test.go}`；N `internal/nativehost/water_playback_test.go` | 真实控件/标题scope，保既有输入/owner |

产品/合同/构建授权合计A11＋B27＋C24＝62路径；C实际为22个Go路径，既有`playback_test.go`和`recovery_test.go`保持原样，新增水合同直接复用它们的真实冷fixture。各owner最终实际集合以READY为准；本次正式文档仅AGENTS、README、本计划、CONSTRUCTION-PLAN、INTERFACES、PROTOCOL六路径。新增必要同域直接fake先登记根，跨owner由原owner改；不得借此扩作者工具、FX或其它模块。C复用V2只复制必要资源/格式规则并记源文件SHA/范围，不引旧mapdoc/service/terrain.Loader/nativerender。

## 9. 分阶段集中验证门

下列为原完整验证门，首轮失败与修复见第12节，最终实际分源结果见第13节。最终READY必须给真实主函数名、精确selector/文件SHA、未完边界；不能靠测试存根或只API声称GUI成功。

事前GPU口径固定：受控本Vulkan结果与独立参考比较，内点每通道≤1 code、双层合成≤2 code，边沿只按预先固定的2px带分域；原word、phase、整数颜色、queue字序/身份及alpha分类必须exact。不能在失败后扩大容差或边带，不能将这个后端控例冒成原D3D8 framebuffer对照。

| 门 | 包/建议选择器及事实端点 |
| --- | --- |
| A纯核CPU/race | `./internal/war3/water`，`^TestR5Water`；ms余数/RNE反例、x87存储/严格端点、dt0非恒等/负rate/两次_ftol、任意split、原ground/ramp/未知deformation、错误不部分提交；独立参考不调用生产核造期望 |
| A观察CPU/race | `./internal/observe`实际新增水hash主及直接旧PNG主；actual capture不等latest、无水64零、原预算/身份不放松 |
| B CPU/race | `./internal/render`，`^TestR5Water`与实际直接旧门；原色/材质/采样、0/1角wet、完整quad、原双谓词/空chunk共同前缀、合法height局部原子、joint cache失败、旧packet/三flight/恢复 |
| C CPU/race | `./internal/sceneimport` `^TestR5SceneImportWater`；`./internal/app` `^TestR5ControllerWater`；`./internal/nativehost` `^TestR5NativeWater`；覆盖缺失分类/格式/坏读/全槽/每级hash、累计毫秒/暂停/首update/Speed/seek、A与B失败边界、初GPU失败/恢复/catalog/有序tail、标签scope |
| shader | 全A/B/C手写源码＋合同READY后，根一次编译/spirv-val到新`bin/0.6.0/shaders/<唯一运行名>/`并保tmp日志；B核准后导入两SPV、交最终全路径READY；之后才集中CPU/race/GPU/构建/GUI，不逐小改编shader |
| 唯一实际GPU | `TestR5WaterActualVulkanCompositeAndLifetime`；真实水纹理/alpha边界/共同队列/两帧、局部height、延迟旧包/3flight/capture/新owner恢复；同设备控例不冒原机像素oracle |
| 构建 | version/CLI0.6.0、PE0.6.0.0，`bin/0.6.0/<来源SHA>/<唯一运行名>/`不覆盖；--version零提取，主包/临时PE仍bin、日志tmp |
| 真实窗口 | 同Western局部视角普通水实际动画/相位、统一暂停、模型×2/seek与水分离、min/resize/restore、同Doc精确phase/新sample/PNG；现有合法height真实revision→局部水派生→UndoRedo；固定pause/相机下做图像往返，播放中不强求PNG同 |
| 作者/保护 | 播放与phase不增Dirty/history或存盘写集，原图/V2/研究/旧封存哈希保护。作者/Save核未改则不重复全WPM/SaveAs/新PID或普通FPS；若出现直接保存依赖变更必须先报根重新界定门，不能默默省略 |

C直接旧合同候选：`TestR3ControllerClockRealFlagsPauseSpeedAndSuspend`、`TestR3ControllerClockFractionGlobalWrapAndSaturation`、`TestR3ControllerModelRecoveryPreservesClockAndWholeTail`、`TestR3ControllerFrameGoalsBindSimulationAndFreshSample`、`TestR3ControllerColdCPUBaseIsCompleteBeforeOwnerInstall`、`TestR2ControllerFirstGPUFailureRetainsRealBaseWithoutChangingOldDocument`、`TestR2ControllerRecoveryKeepsWarmSaturationAndRetriesWholeTail`、`TestR3NativeUIPlaybackLabelsAndSeekUseActualSequence`、`TestR3NativeUIPlaybackMenuAndTitleReflectPreviewState`。以最终实际依赖收口，不先跑这些门或扩旧全集。

不重R4微基准/FPS矩阵；ModelFrameStats的palette/复制仍是CPU域，不冒水GPU上传或显存。所有运行时间分别说明请求/作者/Apply/真实completion＋present、外部HTTP/轮询和冷恢复包含项，不加总独立CPU/GPU区间。

## 10. 实施、修复和后续

根已核六文档/来源身份并保存f798985，已同时授权三owner完整实施。全部源码和合同READY后按上节统一shader/验证；失败集中收集，完整修完再集中复验。源码、离线参考、真实GPU、窗口、保存层分开，历史失败不抹除，不把局部通过冒完整V3。

0.6限定普通水模块现已按实际回执验收，最终产品来源8f2c711，分源结果及限制见第13节；第12节保首轮和修复历史。完整水作者链、岸浪/崖坡、运行形变/局部灯/完整环境/FX与原随机生命周期等下一完整模块仍在路线；本计划无永久取消，也不以性能为省略理由。

## 11. C首轮源码交付范围与来源边界（交付时未运行）

C已写齐真实Water行/配置/地图颜色、全N槽与逐级来源、逐槽14/1及不可变catalog；单owner累计毫秒时基调用A唯一数值核，Pause全跳过、倍率/seek只模型。同Doc恢复保已接受phase及原作者cp/完整tail，初GPU失败也保真实CPU基线；State分accepted/prepared，实际呈现仍认原双门与WaterSampleHash。菜单只改清晰作用范围，没有新增水作者工具、保存写集或输入代。

C完整输入使用256MiB冷解码/声明目录预算，超过时整组报错，不能截N帧或缩像素；这是V2参考的资源预算，不是原生格式上限或总heap上限。只复制必要的构造头判断、BLP派生选级视图、TGA外挂/24bpp输入和整数alpha缺级核、NULL常量规则，未移植旧Loader或应用链。[C复制来源清单](../tmp/r5-20261023/c-implementation/source-provenance-r0.json)逐项记源SHA、函数范围、实际导入处和本批严格坏读策略与V2差异。原构造NULL常量/缺级生成仍是注明来源的兼容补充，不冒原机新像素oracle。

C首轮新增主合同23项：sceneimport10、app11、nativehost2，沿`TestR5SceneImportWater`/`TestR5ControllerWater`/`TestR5NativeWater`三族；实际主名、18个直接旧主、22个Go及六文档SHA见[C首轮源码READY清单](../tmp/r5-20261023/c-implementation/source-ready-r0.json)。当时只完成gofmt和静态源审，不能把该交付写成通过。根后续首轮实际结果与R5-r1见第12节，原READY及来源清单保持历史身份。

## 12. R5-r1集中修复（交付时记录，后续已复验）

根在完整开发来源4173792首轮集中验证后授权本批。CPU/race各water包13主4子通过，其余五包因Go将`water_mips.go`视为MIPS限定而build-fail；没有相关断言结果。两水shader编译/spirv-val通过，当时实际GPU/build/GUI未执行；后续事实见第13节。旧日志和0.5/0.4封存保持，不把局部结果写成R5或完整V3完成。

C完整修复四项：将旧`internal/sceneimport/water_mips.go`删除并迁至`water_texture_levels.go`；整组剩余256MiB声明预算传入水私有冷路径，以真实header/选中BLP级的checked字节算术在每次decode/生成/登记前预留；SLK保原K类型/token，水拒绝非字符串texFile及坏引号，但合法`K"123"`、空串和列内省略保持；冷error链保留已有来源、typed阶段、尝试及所选路径，未取得bytes不伪SHA。外部mip坏读/坏尺寸/坏像素仍明确拒绝，不能因预算或可生成而换来源、缩图、截N或回NULL。

C产品/合同白名单为`internal/sceneimport/{water_resources.go,water_textures.go,water_resources_test.go,water_textures_test.go}`、旧`water_mips.go`删除/新`water_texture_levels.go`，以及新增授权`internal/war3/slk/slk.go`与新`slk_test.go`。已启用条件授权的`sceneimport/import.go`：仅以ResourceReadError保留失败当次路径、实际已知来源及原cause，使ReadSource返回的归档名能穿透；成功读/优先级/明确缺失回退不变。共享SLK旧Rows/Get/Row读取语义和数值列解释保持；不扩共享texture/BLP/TGA API，不改app/nativehost、作者/Save、FW或V2配置。

当时C源码和合同已写齐并gofmt，交付时尚未执行复验；后续分源通过事实见第13节。声明目录与各声明槽RGBA共用同一余额，预检失败不开始对应decode/生成；这不是总heap/编码源bytes上限。SLK新增CellKind/CellInfo及Table.Cell只读元数据，旧查询保持；WaterColdError/WaterBudgetError与ResourceReadError保留来源/阶段/余额及原cause，失败不借同名旧SHA。

新增最小直接合同七主：sceneimport的`TestR5SceneImportWaterBudgetRejectsBeforeDecodeAndGeneration`、`TestR5SceneImportWaterBudgetRejectsNextSlotAtomically`、`TestR5SceneImportWaterDeclared513SlotsRemainWhole`、`TestR5SceneImportWaterTexFileTypedCellsAndMalformedQuotes`、`TestR5SceneImportWaterFailuresKeepTypedSourceContext`，以及slk的`TestR5SLKCellMetadataPreservesLegacyValues`、`TestR5SLKMalformedQuoteMetadataPreservesLegacyAcceptance`。原10个水资源主保留，其中构造NULL/后置坏合同补失败尝试来源断言。主名在修复交付时已交B收口verify-related，随后由根集中CPU/race、唯一GPU、构建和窗口；开发代理未执行这些运行或Git。六文档当时同步首轮事实和固定新三人规则，版本仍0.6.0；历史文件身份见[tmp交付清单](../tmp/r5-20261023/new-c-repair-r1/ready-manifest-r0.json)，该清单不是运行验收，后续结果见第13节。

## 13. 0.6.0实际限定验收与分源沿用

最终产品`8f2c711206ac9c8e81130015c032cf2ad3361d30`，16,139,264B，EXE SHA256 `b92abe26e8a2c33f90882756e8b28134955b6e5b11b380eb8b611f3bef95eee0`；构建ready且来源保持。根判本限定普通水模块通过，完整V3未完成。完整原件、哈希和限制见[ACCEPTANCE-0.6.0](ACCEPTANCE-0.6.0.md)。

首轮4173792的CPU/race各13主4子通过、五包build-fail；修复7dc716a各70主179子通过、1主颜色夹具失败、0skip。失败是Object S行LUT控例临时开启ShadowEnabled而未隔离原无shade资源的夹具，生产正确拒绝零纹理key。8f2c711仅修私有ShadeSource，生产和其他合同未变；CPU/race仅该1主通过、0子0skip。唯一实际GPU在7dc716a完整1主通过、38次flight为13/13/12，原两shader沿既有编译/spirv-val来源；不能加为最终SHA全套已跑，不冒原D3D8 oracle。

最终EXE Western窗口的YSha为45槽0 fallback；该视角成功准备统计 Quads=751、ActiveChunks=132；实际可见水面由PNG证明；首次干镜头Quads0未算通过。水ROI17100像素中17034变化，GUI暂停整PNG一致；GUI模型×2和API模型global-offset/seek保水phase并恢复，旧GUI seek输入未验不由API替代。YSha实际UV/Z偏移均0，非零V/Z消费另由GPU固定控例覆盖。隐藏约2秒相位不动，恢复推进0.264s而外部观测0.672s；不据此报FPS/延迟。

合法干陆9点＋256raw与rev1→2→3→4→5的完整7B、PNG撤销重做精确；水bounds4块变动、geometry创建/退休0，未证水位作者或水深色变化。同Doc同PID scene1→2保作者rev4/history/phase/PNG，外部15.7917秒是冷恢复总观察。临时编辑已撤，Dirty/DerivedDirty=false、CanUndo=false、CanRedo=true、PathingTouched=true（单调物化资格）、17258对象不变；未SaveAs/未写原图。PID148408正常exit0/crash0、剩余窗口0，事后30项保护全部保持，V2 config仅hash/长度。

未跑普通FPS、R4组件或无关WPM/SaveAs/新PID矩阵。0.5/0.4封存不改；R6仅tmp静态窄门准备，普通cliff/ramp专用预览＋既有合法height局部更新还无正式计划/产品授权。根实际保存验收提交后再登记bin封存清单，本次不预填其SHA。
