# R3经典动态主网格施工规格与限定检查点（0.4.0）

2026-10-23。计划08e38e0后的完整源码、集中修复和相关运行证据已形成cfb6116限定检查点，详[0.4验收](ACCEPTANCE-0.4.0.md)。GUI动作内毫秒定位输入未验成，不能称全部GUI门或完整V3已完成；本稿保留施工规格，实际通过范围按分源报告解释。文档维护未自行运行测试、类型检查、构建、产品、API、GUI、基准、原生程序、新worker、代理或Git。

## 1. 实施起点和本批完整模块

R2 / 0.3.0已有限阶段验收并封存，产品来源`44a07187615ec5a618e91023344583370578db1c`，维护提交`165fa852d1a9d5ae01e8f182abbcc7f1a77fe5ed`。封存清单SHA256为`bac1014e1a8bb1e7bfe2424dc80e62da32d76f84ae915bff2d69733bad804da6`，见[0.3验收报告][r2-acceptance]。不把R2历史失败当当前未解决问题，也不声称R2等于完整War3/KKWE。

本批冻结一条完整链：真实模型与全可达纹理冷准备 → 不可变经典定义 → 单一编辑器播放时钟与明确动作控制 → 每实例节点/矩阵组、GEOA、层/贴图/TXAN采样 → 原模型材质/20B与24B生产排序 → 自有冻结帧 → 实际completion和present → 播放、暖编辑及同Doc恢复。真实BTtw0..9作为第一组无FX动态资产，不用固定Stand放行。

长期目标继续为War3原生渲染与WE编辑；冲突优先KKWE可编辑渲染。本批不扩单位/物品编辑或游戏脚本状态机。PRE2/PREM/RIBB、附件、局部灯、事件/声音等尚未实现消费者仍在总路线，不能通过丢掉这些定义把完整资产改称已支持。R2四层阻挡/可通行派生网格与WPM仅作为编辑和保存一致性依赖保留，不另开单位导航或游戏模拟方向。

本批保R2明确的编辑器环境：Terrain/Unit DNC固定12:00、预览Fog=None、SavedSHD与固定bshd；模型时钟不偷偷推进昼夜/天气/游戏雾。完整环境时钟仍是后续模块。本批不修改editdoc的地形自动variation随机策略；全进程共享RNG、rarity与游戏动作选择不是本次无RNG sampler的必要输入，作为后续编辑随机一致性明确待办。正式计划需修正此前笼统“全进程RNG留R3”的范围承诺，不能删掉该目标或虚报本批覆盖。

## 2. 已核证据及其边界

| 依据 | 本次采用内容 | 不作的外推 |
| --- | --- | --- |
| [A接口r1][a-interface]、[TXAN原writer][a-txan] | 不可变ClassicDefinition、三种节点身份、全部轨道冷编译、原矩阵组/48B TXAN、每实例借用sample | 不是原生动态像素oracle；不能把旧6f UV或懒编译Model直接当新定义 |
| [B材质与队列事实][b-facts]、[两项上游][b-upstream] | 实例定义RGB与opacity分开；有效scale原提示；源色、GEOA、LUT整数次序；模型20B与24B分域 | 不把Life当destructible类型，不合并成一次float Tint，不把FX sorter泛化模型 |
| [work43 n2][work43-frame]的4D2580→43F3B0(dt)、[work44 n5:22–24/118–147][work44-anim] | 时间推进与渲染采样分层；局部与global时间独立 | 游戏状态机、暂停位、默认Stand/最小化政策没有因此变成现场真值 |
| [BTtw原资源只读报告][bttw] | 10真实MDX，全部来自实际客户端war3.mpq；3节点、TRS/GEOA、无FX；源SEQS有独立区间/flags | 不用HasAnimatedTracks一个bool预测所有资产已支持，不把“静态解析过”称实际动画已呈现 |
| [V2颜色小实现][v2-color]及实际元数据 | 父链覆盖、一基W3D Level、字段名、稀疏白色默认可作明确V2兼容参考 | 不是已证明KKWE缺定义全局81FCF0等于白色；不导入V2应用数据链 |

A接口r1 SHA256=`4287f8dfd07825b7930f246ce41ce6598bfe22daca0e824b1a0676566c3fb3eb`，TXAN稿=`68934e61301151bcde21a1e50b0570a99beb387e30377366a104753499cc0e19`。B facts-r1=`7aa600e61cd4b77eca7de7b2260414beef1db9a8d680aab18357818b1bd5f54d`；upstream-r0=`c37cec48d5f9e358f7b1889a6a1996f6216ceb09c19529bcd4997c3d1c9ad40c`。这些是同SHA KKWE静态与既有原始证据，不是新增原客户端运行验收。

实际BTtw的四动作：Stand 167..1167、Stand Hit 1300..1600、Death 1833..3333、Birth 6667..66667，均flags=1（nonloop）。验收不能让Stand无限循环、将Birth当1秒动作，或用统一人为时长覆盖原SEQS。

## 3. 冷资源闭包、定义色与资格

### 3.1 完整定义与资源身份

1. C只在冷prepare调用`mdx.CompileClassic(source, options)`；A拥有全部`internal/war3/mdx/**`定义/采样实现。Definition成功后只读并自有source；C不向B传`*Model/*Track`。C使用Info/Sequences/TextureRequirements的自有冷元数据，不在热帧调用ExportGeometry或重新归档读取。
2. 保全部源GEOS、原材质层、UV套及动作/GLBS可达贴图；初态alpha0或隐藏不能删。当前[assets.go:128–282][assets]的Stand烘焙/过滤路径应整段由新链替换，不加动画时钟补丁去驱动已经丢失的正文。
3. 每个TextureRequirement按原TextureID保绑定。完整目录覆盖静态TEXS、所有已编译KMTF窗口及GLBS可达ID、已支持replaceable、profile替换。缺一个未来会用的合法资源应在冷阶段给精确资产/层/ID原因，不能运行到Death才读包或用当前Stand纹理代替。
4. `render.ModelAsset{Key, SourceKey, Definition, Textures, Unsupported}`；统一字段`Definition`，不保Stand/Native双别名。AssetKey覆盖DefinitionKey、目标/编译ABI、实际TextureID绑定及像素/源mip/采样身份。相同模型路径换内容不复用旧资源。定义可以共享，实例色/时钟/矩阵scratch不能共用。
5. 逻辑排序来源与GPU内容去重分开：新增`LogicalSourceKey [32]byte`，`ModelAsset.SourceKey`、`ModelTextureBinding.SourceKey`、`Object.ModelSourceKey`；ShadowOnly可为零。C按实际map-first来源域、规范请求/解析路径、声明或replaceable及采样profile生成稳定源身份，不只hash解码像素。模型目录按`(AssetKey,SourceKey)`寻址；不同源相同像素/几何可共享GPU Ref，但逻辑token不因此合并。同源重复声明是否共享由显式同SourceKey决定，不能按内容推断。
6. 冷逻辑目录按原DOO稳定遇见顺序，在每个逻辑源首次遇见时登记；其下纹理/几何保源TEXS/GEOS ordinal。当前import.go按内容Key排序的结果只能用于GPU内容目录，不能决定逻辑token；并行完成序、Go map range、SourceKey哈希大小均不得成为登记序。暖变化按ObjectEvents和源ordinal。无全目录资源冷载的新功能，当前已载集合仍按真实来源完整准备。

### 3.2 资源优先级与格式回退

保[importer.read:94起][import]的地图优先与明确缺失语义：同候选地图明确ErrMemberNotFound才读当前客户端归档优先链；坏读、坏解析不能当缺失。来源记录实际归档路径/成员/SHA，不从最终合成像素倒推来源。模型MDX/MDL、大小写与variation候选按已有明确路由，必要格式细节可引用V2并标补充来源，不整表合并、不复制旧service/mapdoc/terrain.Loader/nativerender。

普通模型纹理要按已证4EFCA0格式候选去已识别扩展后尝试TGA→BLP；候选各自走map-first。坏TGA不得悄悄落BLP。BLP保合法原mip链及R1重复1×1尾边界，TGA保原维度和通道。模型sampler flags使用B已证原Texture flags解释，不能继续把原MDX flags直接等同现`RepeatU/V`两个低位。地表R1/R2显式Quality2/TGA原mip0/BLP折叠规则不因模型模块被改写。只有有证据/已明确V2参考的replaceable才可解析，未知不填白图冒支持；team color/glow固定编辑器选择须可追来源，不与游戏玩家状态混称。

### 3.3 定义RGB和有效scale

实际元数据：普通doodad [dvr1/dvg1/dvb1→vertR/G/B、repeat10][doodad-meta]；destructible [bvcr/bvcg/bvcb→colorR/G/B][destruct-meta]。原54ABF0按类型分派：doodad取variation+1；destructible读字段槽22/23/24。字段槽根为767C80，旧从767C78含header计数所得24不能当colorR槽号；现存[原查询:124][schema-query]的767CD8相对真实根正是22。类型来自真实schema/profile Kind，与Life无关。

V2 [doodad_color.go:21–124][v2-color]可补稀疏单元255、一基Level及父链覆盖：base SLK→祖先到子W3D/W3B→实际variation，byte颜色范围0..255。V3需保当前错误分型：缺/placeholder可按明确V2参考取白色并记每通道来源；合法typed覆盖优先；非空坏数字、坏类型、成环及非法Level给资格错误，不能把Parse失败统统255并标完整支持。SLK header/row缺失与已知列省单元分开记录；无原定义资格时未知全局fallback不猜。V2参考原文件SHA256=`ddbda2617d3cd8451388ea0ed63c5f5c44c6eea78481e38c7172c1797e292205`。

给B的实例值为`ModelAppearance{DefinitionRGB [3]byte, Opacity uint8, EffectiveScale [3]float32}`。默认普通编辑器opacity=255；不开放任意Tint/opacity编辑工具。B依实际隐藏/淡出输入消费字节，不从Life造alpha。有效scale各轴按`float32(DefinitionScale * placement.Scale[i])`，独立于最终World；B按原2^-20比较生产normal提示，不由det/cofactor猜测。原normal/cull分工沿根裁决：源normal消费及原cull状态保留，负scale不自动翻cull；GPU坐标P反射处理只做一次。

B每帧按真实位置Object LUT2/3：定义byte×LUT byte /255 → 与GEOA byte按((a*b+255)>>8) → opacity/KMTA与材质分类，不能合并浮点相乘。LUT/环境仍是明确输入，GEOA不误作DNC。C提供原War3 Camera Eye/Target/Direction；A采样原War3 XYZ，模型GPU边界由B唯一转换；现地表/相机P合同保持。

### 3.4 能力发布

冷能力manifest一次同步发布，仍同时保护TerrainPolicy和PlacementPolicy。ClassicDefinition可用、全部可达纹理/材质/节点消费者均支持、已有pathing/bshd输入闭合后才开放对象写；不再仅因HasAnimatedTracks拒绝。PRE2/其它FX、附件、局部灯、事件/声音、未支持RenderMode/sphere、未知实际消费者分别给原因，不能漏assets.Unsupported。纯FX或无合法主网格不能假称可见；实际隐藏帧不等于缺定义。

BTtw0..9的动态节点/GEOA与固定bshd需完整闭环才可开放；其它profiles按实际消费者重新统计。R2 ShadowOnly仍独立：不能因主mesh未支持漏掉已资格固定投影。Native10000两队列实际截断与“资产可编辑”分栏，不能因模型支持就宣称当前全场景全部记录都已绘制。

## 4. 单一播放时钟与明确编辑器政策

以下是根已采纳的编辑器策略，不冒已证原游戏状态机。

| 事件 | 时钟与对象状态 |
| --- | --- |
| 成功新Doc Open | 文档逻辑时间0、global0、速度1、未暂停；每实例默认动作Start。旧Doc可继续显示直到候选完整安装，失败不替换旧Doc/时钟 |
| 默认动作 | Compiled序列中源顺序首个trim/case-insensitive精确名Stand；没有则首个Compiled；无有效SEQS为-1。由A Info.DefaultSequence表达，C不再另猜；不模糊选Stand Hit，不用rarity/RNG |
| 普通播放 | 只一个owner单调时基与全局速度；每对象稀疏动作/局部帧锚点。A/B不读wallclock，不按capture次数积分 |
| loop / nonloop | 按真实SEQS flags解析；nonloop到End停，loop按原区间长度折回。倒置/越界序列在编译或命令预检给错误；Start=End单帧动作保持该端点，不除0；局部输出保signed int32绝对FrameMS |
| 暖Add、Undo恢复删除、Redo再次Add | 作为新的运行体，从当前文档时刻的新默认动作Start开始；global继续。公开Handle可相同，但不假装旧malloc实例或旧播放相位仍存活；不保无界被删对象时钟墓碑 |
| 移动/旋转/缩放及其Undo/Redo | 活对象保动作和锚点，只更新原RuntimeAngle/World、appearance与相关派生；不能重启Stand。definition实际变化才按新实例规则重建 |
| 删除 | 移除活对象锚点/sampler；bshd与派生仍按原ObjectEvents发生，不因动态帧重复写作者/寻路/影子计数 |
| 最小化/交互resize/显式暂停 | 停止逻辑时间推进；恢复重设walltime基点，不补隐藏大dt，不丢作者队列。正drawable恢复后产生真实新sample/token，不能假present |
| 同Doc renderer/device Recover | 保已接受控制、逻辑时间、global域及活锚点；保A暖寻路和R2 bshd checkpoint+有序tail，不重Bind。新Scene与更高SampleSerial重采，成功前保持可重试输入 |
| 新PID重开副本 | 新Doc冷时钟与默认动作，不承诺未保存的预览播放相位持久化 |

owner使用`time.Time`单调部分计算一次dt，内部保有界int64微秒与小数余量，速度只作用一次；UTC仅日志定位。离散控制先将旧速率积分到本轮固定时刻，再改速率/暂停/锚点；暂停/恢复/seek重基不能产生重复dt。采样用整毫秒`TimelineMS int64`，global独立u32毫秒域，按u32自然回绕；局部sequence不能由global或SEQS.Start反推。长暂停/同Doc失败恢复不制造突跳。容量/数值饱和在发布前明确拒绝，不回绕SimulationRevision/SampleSerial。

本批一个全局速度，冻结合法域为有限(0,8]；暂停另用bool。局部seek只设置某对象绝对source FrameMS并重新锚定，不暗改GLBS；需要全局跳时必须显式指定GlobalElapsedMS。控制动作与缺省锚点不消耗地形RNG，也不触A作者revision、Undo、Dirty或Save checkpoint。

## 5. App与observe冻结合同

```go
type PlaybackControl struct {
    ExpectedSimulationRevision uint64
    Paused *bool
    Speed *float64
    GlobalElapsedMS *uint32
    Objects []ObjectPlaybackControl
}
type ObjectPlaybackControl struct {
    Handle editdoc.Handle
    Asset render.AssetKey
    Sequence *int32
    FrameMS *int32
}
// app.Command新增 Playback *PlaybackControl，Action固定为"playback"。
// Command.DocID + ExpectedRevision继续是显式文档/作者CAS。
```

对象项最多256、ID不可重复，Asset必须精确匹配当前已载活实例；sequence为该Definition的编译有效索引，无名字猜配。Sequence改变而无FrameMS时取该动作Start；显式FrameMS须在目标动作闭区间内，按真实flags继续后续播放；无有效SEQS只允许-1静态路径，不伪造动作。空patch或实际同值是Noop，不增SimulationRevision、不重新seek。对象局部seek不影响未选对象。GUI只显示真实动作列表、播放/暂停、倍率和当前动作内进度，不提供未接半个FX/全游戏控制器。

所有控制经现有单worker→owner有序消息，不由HTTP goroutine写clock或调用GPU。worker核DocID/作者CAS，owner接纳前再核完整目标，且与此前作者Apply事件按队列顺序串行。GUI可信输入可在此队列绑定实际前态；外部API仍显式CAS，不接受客户端自动授权bool。

先复制有限控制候选并全量校验，B desired头接纳成功后C一次发布控制/锚点。验证失败不改状态、不消耗ID；相同CommandID先memo核完整请求再CAS，成功重试只返原元数据，不二次seek。接纳后采样/GPU失败是“控制已保留但画面失败”，不伪回滚控制或作者，不把失败后重试当另一条成功控制。实际控制代只在离散变化时+1，自动tick永不改变CAS。

Job分别记录入队/运行态接纳/Apply或准备/完成/呈现的UTC事件；端到端耗时由根外部单调计时。播放Job完成必须有匹配Doc、author、Scene、view/camera/env、SimulationRevision的新sample双门receipt。后续控制/作者先显示使原目标未独立观察时，明确superseded，不能用另一状态票据补旧Job。

`Snapshot`加小型Playback状态：SimulationRevision、最后尝试LastSampleSerial与ReadySampleSerial、TimelineMS/GlobalElapsedMS、Paused/Speed、宿主冻结原因、desired是否待采样；不每帧复制全对象列表。A observe新增有界`GET /v1/playback`与`GET /v1/model-sequences`，两页均最多128。动态播放页绑定Doc、author、SimulationRevision及当时desired TimelineMS/global/最后尝试与ready sample；它不是已呈现pose，也不能把跨sample页拼成原子历史快照。静态序列页只绑定Doc/AssetKey/LogicalSourceKey，不附没有实际动态消费的sample代。实际窄签名为`ReadPlayback(docID string, expectedRevision, expectedSimulationRevision uint64, offset, limit int) (PlaybackPage,error)`及`ReadModelSequences(docID string, asset render.AssetKey, source render.LogicalSourceKey, offset, limit int) (ModelSequencePage,error)`；仅读冷metadata/owner发布缓存，不I/O、矩阵大数组或base64。作者已有未Apply尾部时动态页拒绝跨镜像版本。

## 6. B同步接口、最小身份与capture

按根最新裁决，不加无实际独立setter的ModelColorRevision、ResourceGeneration、ClockEpoch。不可变AssetKey与恢复catalog hash覆盖源定义/纹理；环境保EnvironmentRevision；GEOA/KMTA/实际packed结果由SampleSerial覆盖。未来真热目录/颜色策略另审定原子接口，不本批预留空代。

```go
type ModelState struct {
    DocID string
    SimulationRevision uint64
}
type ModelTimeSource interface {
    ResolveClassicTime(ObjectID, AssetKey) (mdx.ClassicTime, error)
}
type ModelFrameInput struct {
    DocID string
    SimulationRevision, SampleSerial uint64
    TimelineMS int64
    GlobalElapsedMS uint32
    Times ModelTimeSource
}
func (r *Renderer) SetModelState(ModelState) error
func (r *Renderer) PrepareModelFrame(ModelFrameInput) error
```

`SetModelState`只原子接纳desired头并使未绑定旧状态请求过期；它不是ready frame。`PrepareModelFrame`取当前author/view/env/对象/源资源的完整状态，全部采样/材质/边界准备成功才一次发布自有header+body。失败保上一冻结body与LastPresented原身份，desired仍明确pending/error，禁止把旧body标新SimulationRevision或SampleSerial。

C只在owner同步Prepare前分配单调SampleSerial，失败可留空洞但不能复用。时基与稀疏锚点此时冻结；Times无I/O、不重入、不修改map、不持C锁做GPU工作。B只在这次调用借用接口，每当前实例解析一次完整ClassicTime，返回后不保closure；后续CaptureSceneFrame/flight/callback只用B自有冻结数据。任一resolver/asset/generation/采样失败均不发布半新frame。A借用sample在下一次Sample尝试即失效，B必须事先冻结旧body。

FrameIdentity保DocID/Scene/Token/author Revision/View/ViewEpoch/CameraRevision/EnvironmentRevision，新增SimulationRevision和SampleSerial。Receipt回实际TimelineMS/GlobalElapsedMS、可核sample摘要；采样数据和time摘要必须同一冻结体，不能回调时读取当前clock回填。ViewState加原War3 `NativeCamera mdx.ClassicCamera`，与实际View/Projection属于同一相机快照；相机/author/env变化后旧准备结果过期，下一owner调用重采。

capture请求必绑Doc、author、camera、env、SimulationRevision；接受时记录当前sample边界，预订之后首个符合状态的成功sample。**一旦绑定，就保留其冻结body和精确SampleSerial到GPU完成及present，不随正常播放追latest，也不因后续当前时钟前进改写票据。** 未绑定遇控制/Doc等变化明确过期；旧绑定包可以以旧真实身份完成，不能倒退当前状态或重标新seek。capture不推进时钟。暂停/seek后的定帧审计仍需真实新token双门，暂停相同time可以新SampleSerial。沿既有4 pending、8结果、4096 ID与显式release有界规则，不保存无界旧帧。

## 7. Owner调度、安装与同Doc恢复

保[Tick/install][controller]现有候选原子安装、有序作者事件和[4槽完整tail][recovery]；不换成FW ConcurrentUpdater，也不跨线程Win32/GPU。owner每轮计划顺序：

1. 处理窗口消息、真实drawable/lifecycle与有界swapchain bootstrap；取得一次单调now并决定本轮是否推进逻辑时钟。
2. 有界消费按顺序的作者Apply及播放控制事件；锚点在该轮逻辑时刻设定。暂停/最小化仍消费作者/End/Save/Recover，不等每stamp独立present。
3. 发布所需View/Environment/desired model头；active且交换链可用时，用唯一冻结时基调用Prepare，再由原host Render捕获packet。
4. completion/present回调只核已冻结完整identity；状态/标题与错误日志沿既有新成功清理及有界去重。pending/suspended保有界owner等待，无日志/CPU忙泵。

同Doc恢复同时保存C的clock/锚点/已接纳控制、B的模型实例逻辑token/next计数checkpoint、R2 FixedShadowState与未Apply完整作者tail。新renderer先核Doc、cp作者revision→tail连续性、定义/纹理catalog hash、最终活对象与appearance；同Doc重新读取发现catalog不同必须拒绝，不能默默换定义/重置锚点。A暖pathing/rules/history/save checkpoint复用同Document，不再次Bind或发布PolicyHolder。

恢复重放作者tail仍按ObjectEvents真实顺序，Add/Remove/Update逐事件同步C锚点与B实例token/bshd，不按最终目录冷归一。若事件已Apply成功而仅呈现失败，不重复Add或再次重启动作。控制与作者事件的接受顺序必须保留到owner确认；不能只保存Job裁剪摘要。已接受控制失败保C状态，未接受控制失败不纳checkpoint。恢复成功后SampleSerial高于所有已分配号，Scene为新会话，逻辑time与锚点不倒退；首个真实准备成功后才可供新回执。

第一次GPU Open失败也要保真实冷clock基线/模型定义目录和后续有序tail，不从最终作者集合重猜初始播放相位。恢复输入只读借用，失败可重试；成功后才能摘已消费tail。Close/切图唤醒所有等待，旧Doc控制/capture不得转投新Doc同rev。

## 8. 计划文件白名单与跨owner边界

此处保留08e38e0保存后根授权的整批白名单；完整交付以A/B/C最终READY清单为准，已执行结果、夹具修复和alpha生产修复按[0.4验收](ACCEPTANCE-0.4.0.md)追溯，不把所有合同冒称最终HEAD全跑。原owner目录内直接消费新DTO的fake/fixture一并适配，新增路径向根登记，不能跨owner。A全mdx目录所有权转交，editdoc本批原则不改。B初定40路径及根登记的直接fixture增量见第11节，不能泛改地表shader或FW。

| owner | 拟实际范围 |
| --- | --- |
| A | 整个`internal/war3/mdx/**`新不可变定义/经典sampler及直接合同；`internal/observe/**`播放/序列页/capture新身份与原fake适配。保持旧DNC解析API可用，不改editdoc作者模型 |
| B | `internal/render/**`动态geometry/palette、原层材质、20B/24B队列、byte颜色、normal、bounds、冻结页/capture/recovery；0.4版本rc/build/verify按原owner。确切文件以B最终清单冻结 |
| C 修改 | `internal/sceneimport/{assets.go,import.go,capabilities.go,resources.go}`；`internal/app/{types.go,controller.go,lifecycle.go,recovery.go,deltas.go,camera.go,frame_errors.go,operation_errors.go,input.go}`；`internal/nativehost/{host_windows.go,ui_windows.go}`；`cmd/terrain-studio/main.go`仅必要版本/接线 |
| C 新增 | `internal/sceneimport/{classic_resources.go,definition_color.go,classic_resources_test.go}`；`internal/app/{playback_types.go,playback.go,playback_clock.go,playback_query.go,playback_test.go}`；`internal/nativehost/{playback_windows.go,playback_controls.go,playback_controls_test.go}` |
| C 直接依赖 | 以上旧app/nativehost/sceneimport的真实fake/fixture与receipt适配按最终精确清单列出，不扩大旧全suite。若需其它低层格式源，先报根；不得跨A的mdx或B范围写 |

08e38e0计划阶段的原施工门是：同步AGENTS新owner与计划入口，将D-01/D-02/RESEARCH-BASELINE校正为当时已封存0.3、旧表标历史，并在产品完成和实际验收后维护README及新报告，不把计划接口冒作已发布功能。当前该维护已完成，实际通过范围及GUI定位未验项按[0.4验收报告](ACCEPTANCE-0.4.0.md)阅读。

## 9. 相关验收映射（实际结果及GUI未验项见0.4报告）

| 门 | 应证明内容 |
| --- | --- |
| C `TestR3SceneImport*` | 全动作隐藏GEOS/layer不丢、KMTF全可达、map-first/坏读区分、MDX/MDL与replaceable、完整纹理Key；typed定义色/Level/父链/缺省来源、实际effectiveScale与RuntimeAngle |
| C `TestR3Controller*` | 单一时基、全真实nonloop/loop区间、独立global/u32、同轮控制重基、暂停/seek/速度、Noop/重试/CAS/旧Doc、有限分页；播放不改作者Dirty/历史/保存正文 |
| C `TestR3ControllerModelRecovery*` | 同Doc保锚点与控制、cp+有序tail一次重放、首次GPU失败、catalog漂移拒绝、失败可重试、旧callback/旧capture不标新状态 |
| C `TestR3NativeUI*` | owner调度与最小化/resize/resume、真实默认动作列表/控制、输入切换不误走作者工具、非owner不触GPU/窗口 |
| A/B | 按各自最终经典定义/group/track/TXAN、材质/producer/排序/边界/颜色与冻结页合同；必要实际GPU含旧packet延迟和sameDoc恢复，不以C resolver单测冒实际消费 |
| 根实际窗口 | BTtw真实动作Stand/Stand Hit/Death/Birth的范围和显隐；有姿态变化的新sample与相机/作者/环境身份，暂停/seek/速度、最小化恢复、同Doc Recover；记录静态/动态资格原因，不能只看API成功 |
| 根暖编辑 | 动态对象暖Add/变换/UndoRedo保持局部链；记录请求→作者→Apply/准备→completion→present分段及实际新姿态/资源变化，不做普通地形FPS矩阵或重跑整grid寻路性能 |
| 根保存 | 播放控制净零作者写，Dirty/历史/保存字节不变；必要新增DOO及其编辑派生WPM沿R2独立审计、未改W3E保全。API冻结selector3是外部作者预期，不冒原生算法oracle；新PID新clock按冷语义验，不强求播放中的跨PID PNG相同 |

R2已过门仅按未变域来源沿用，不能声称所有旧矩阵在0.4最终源重跑。像素oracle、历史驱动末端精度、CRT相等项跨进程地址顺序仍是独立证据边界；有界token/Native10000/V3保守剔除等明确后端设计不隐藏为完全原生。

## 10. 已采纳决定、施工门与后续边界

1. 根已采纳默认动作、暖新增/恢复删除重启动作、固定全局速度域、最小化冻结等编辑器政策；它们不等于原游戏随机动画控制器。
2. 单`playback` typed patch、256对象/128分页与最小状态代已采纳；A/B/C不加空颜色/资源/clock代，只保SimulationRevision+SampleSerial与实际时间。
3. RS139/141采用第11节明确profile兼容值；RenderMode/sphere未闭实际消费者仍准确拒绝，不因缺历史现场而无限延后已闭BTtw链。A TXAN writer已静态闭合，不再把其列未找到。
4. 逻辑pointer token、固定CRT/Native10000与动态保守bounds是明确后端映射；SourceKey另保源等价类，限制声明不扩大为原生逐像素真值。

以上不阻塞已闭实现的设计整合；未知源不填0冒ready，不为历史未定无限扩调查。根提交正式计划并放行后，整批源码与直接合同全部齐备再一次集中验收，修复整批收齐后复验。

## 11. 绘制后端、恢复和事前验证域

依据[B最终r2](../tmp/r3-20261023/b-research/r3-interface-plan-r2.md)（SHA256 `5aa744de768fb2161df346497466b4331a93f23702bce2da65cc020841b79b11`）及[短勘误](../tmp/r3-20261023/b-research/r3-interface-errata-r0.md)（SHA256 `2fbf2f0c2f48874cc828cf59dead585b82a8b7f5cb5f50cb5edb5812f4aeb7e8`）；勘误优先于r2残缺Go块和旧shader职责。下列保留根在08e38e0计划提交时采纳的施工规格；“尚无本批运行结果”仅指该计划时点，当前分源运行结果及限制见[0.4验收报告](ACCEPTANCE-0.4.0.md)。

### 11.1 完整公开输入

```go
type LogicalSourceKey [32]byte
type ModelTextureBinding struct {
    TextureID uint32
    Texture AssetKey
    NativeSamplerFlags uint32
    SourceKey LogicalSourceKey
}
type ModelAsset struct {
    Key AssetKey
    SourceKey LogicalSourceKey
    Definition *mdx.ClassicDefinition
    Textures []ModelTextureBinding
    Unsupported []UnsupportedFeature
}
type ModelAppearance struct {
    DefinitionRGB [3]byte
    Opacity uint8
    EffectiveScale [3]float32
}
```

Object保原ID/Asset/ShadowOnly/ShadowMask/World，新增ModelSourceKey，Appearance替换任意float Tint。World继续为Kaiju XZY的P·Wwar3·P，B仅位值换轴还原A原W；palette已含实例World时GPU不重复乘。ViewState.NativeCamera与同版View/Projection同快照。InitialScene.ModelState提供Doc匹配、SimulationRevision非零的冷desired头。Status最小新增DesiredSimulationRevision/ReadySimulationRevision/ReadySampleSerial；模型统计为采样实例/可见GEOS/palette bytes、两队列Collected/Accepted/Truncated、NormalFallbackMatrices，不冒GPU物理内存或FPS。

### 11.2 队列、材质和页

20B与24B各按原producer前缀独立收集、分别取前10000、固定CRT排序及draw；不先按对象共同裁10k，不分批画完，不加ExpandedAll产品选项。SourceKey逻辑模型/纹理token与GPU内容Ref分域；32bit非零token按明确登记序分配、活实例稳定且不复用，溢出发布前拒绝。删除/Undo重加新运行体分配新token，同Doc恢复保next与活映射。desc为原24B unsigned-byte memcmp，不偷换六word值序。

MTLS全部源层保留；Filter0..6→nativeBlend0,1,2,3,3,4,5，非零blend同时GEQUAL alphaTest，ref为192/4/4/4/4，因子及depth/fog/cull/two-stage/TXAN setter/reset按原36/44/24记录执行。PriorityPlane/源extent排序点不改动态AABB中心；GEOA/定义RGB/LUT/opacity量化与blend提升分开。完整TXAN48B不降6f兼容UV。未知RenderMode/sphere实际消费仍明确unsupported，不填0凑资格。

常驻bind几何/原UV/GNDX，实例sample冻结到自有page/arena。普通storage binding与Count1纹理足够，不强求descriptor indexing或shaderFloat64，不改FW。每view/真实flight/page的Ref与完整range不交叉覆盖旧lease；旧packet在下一Sample/页grow/Undo后仍保原body/身份和真实结果。采样后才做动态保守bounds，独立逐顶点包含性参考；排序原点与剔除box分域。

### 11.3 normal、cull及finite安全

采用列向量。单组原WORLD的数学API参照为`transpose(inverse(V*W))*nSource`；当前View正交且灯在world域，可固定后端实现为`transpose(inverse(W))*nSource`后与world灯作用，再P换轴。任意非正交View不属这一等价前提。多组先按原软件支路`G_group[3x3]*nSource`，实际WORLD为identity；不得对G_group做inverse-transpose。单组W必须包含实际采样矩阵，不能只取作者Scale。

单组normal矩阵由CPU以f32输入W按明确float64 cofactor/determinant/division求值，各结果最后落f32并冻结；shader用明确f32无收缩。这是V3固定API后端映射，不冒原D3D8 runtime/driver中间精度。仅原effectiveScale提示使RS143为true时normalize，不用是否非均匀缩放或det猜提示。

finite安全裁决：det恰为0或逆矩阵分量落f32溢出，normal矩阵全零并计NormalFallbackMatrices；不以epsilon把非零det判奇异。位置仍按原W，方向漫反射为0，ambient/emissive保留。原normal零即保持零，即使RS143开启也不normalize(0)或换up轴；源NaN/Inf明确拒绝，有限运算溢出不能把NaN写GPU。该安全行为不是原native singular像素证据。

模型取消R1负World det自动翻frontFace，保一次P/投影补偿后的固定原cull；负scale自然改几何绕序，TwoSided只None，不额外翻背面normal。原4CE660已核draw无det输入，未核其它producer或旧驱动负scale现场仍保边界。RS139/141显式profile取globalAmbient黑0、COLORVERTEX=true；它是兼容/后端选择而非现场，DNC灯自己的Ambient仍保留。普通colorless RS145/147=MATERIAL已有源证，不能拿Vertex.Color=white冒原COLOR1。

数学/API一手参照由根核读：[DirectX8原文](https://learn.microsoft.com/en-us/archive/msdn-magazine/2001/june/directx-8-0-enhancing-real-time-character-animation-with-matrix-palette-skinning-and-vertex-shaders)；[Camera Space Transformations](https://learn.microsoft.com/en-us/windows/win32/direct3d9/camera-space-transformations)为D3D9数学参照，不冒同KKWE/D3D8末端像素。

### 11.4 事前固定相关验收域

- CPU packed/visibility/材质state、20B/24B producer/CRT完整记录、原要求内存落f32位域：exact，无ULP放宽。
- GPU上传palette/normal矩阵/state word、提交/flight/完整身份、有效draw与alpha阈值两侧分类：exact；不得用颜色阈值掩错绑定、时间或队列。
- 固定UNORM attachment、已知mip/sampler、普通有限输入的受控单层单draw内点，每RGBA通道绝对误差≤1 code；预定双层叠加≤2 code。packed中间byte仍exact。
- 栅格边界事前排除2像素带，不得失败后扩大；动态姿态用事前选定内点覆盖/不覆盖分类exact，颜色容差不掩位置错误。
- 不冒全部GPU transformed-float中间word逐bit。以后新增直接浮点读回须先单独冻数值域/阈值；本自有GPU门不替代KKWE同域原生像素oracle。

CPU/race族为TestR3RendererClassic/Material/Order/CRT/Pages/Bounds/Recovery；唯一实际GPU主门为`TestR3RendererActualVulkanClassicPipeline`（TERRAIN_V3_GPU_TEST=1）。只跑本批与最终READY列明的旧直接合同，不跑普通FPS、旧FW或整仓矩阵。B在全部手写源码/合同齐备后，按根统一安排生成两份模型SPV并交完整模块；根只协调集中验收，不代写产品、不改地表shader。

### 11.5 B精确40路径

| 类别 | 路径 |
|---|---|
| 修改生产9 | internal/render/{types.go,renderer.go,model.go,frame.go,resources.go,completion.go,lighting.go,terrain_shade.go,shadow_bitmap.go}；最后一项只适配共同Object/恢复身份，不改R2饱和核 |
| 新增生产8 | internal/render/{model_classic.go,model_sample.go,model_material.go,model_order.go,model_crt.go,model_pages.go,model_bounds.go,model_recovery.go} |
| shader5 | internal/render/assets/{model.vert,model.frag,model_native.glsl,model.vert.spv,model.frag.spv}；仅model_native.glsl为新文件，不改地表shader |
| 新合同9 | internal/render/{model_classic_test.go,model_material_test.go,model_native_reference_test.go,model_order_test.go,model_crt_reference_test.go,model_pages_test.go,model_bounds_test.go,model_recovery_test.go,renderer_r3_gpu_test.go} |
| 既有直连合同6 | internal/render/{renderer_test.go,renderer_gpu_test.go,renderer_r2_gpu_test.go,renderer_recovery_test.go,terrain_shade_test.go,shadow_bitmap_test.go} |
| 原构建owner3 | scripts/{verify-related.ps1,build.ps1}、build/windows/version.rc；只0.4及真实直接依赖，不改FW硬pin/封存保护 |

A全mdx所有权转交不表示大扫旧兼容API，C DNC等旧调用须可用。A/C既有直接fake适配按各自owner列最终清单；额外路径根登记后实施，不能跨owner。根已在08e38e0保存后授权本批对应owner实施；所有运行验证仍由根在全批源码/合同完整后集中执行。

[r2-acceptance]: ACCEPTANCE-0.3.0.md
[a-interface]: ../tmp/r3-20261023/a-research/interface-classic-runtime-r1.md
[a-txan]: ../tmp/r3-20261023/a-research/facts-txan-writer-r0.md
[b-facts]: ../tmp/r3-20261023/b-research/facts-r1.md
[b-upstream]: ../tmp/r3-20261023/b-research/upstream-r0/facts-upstream-r0.md
[work43-frame]: ../../../war3dll/work43_v3_kkwe_readiness/notes/n2-kkwe-frame-endpoints-identity.md
[work44-anim]: ../../../war3dll/work44_v3_war3_readiness/notes/n5-war3-anim-attach-light.md:118
[bttw]: ../tmp/r2-20261023/c-integration/bttw-readonly-r1/bttw-consumers.json
[v2-color]: ../../terrain-studio-kaiju-v2/internal/terrain/doodad_color.go:21
[assets]: ../internal/sceneimport/assets.go:128
[import]: ../internal/sceneimport/import.go:94
[controller]: ../internal/app/controller.go:504
[recovery]: ../internal/app/recovery.go:15
[doodad-meta]: ../tmp/r2-20261023/c-integration/cold-definition-audit-r0/result-r1/02-Doodads_DoodadMetaData.slk:505
[destruct-meta]: ../tmp/r2-20261023/c-integration/cold-definition-audit-r0/result-r1/03-Units_DestructableMetaData.slk:701
[schema-query]: ../tmp/r2-20261023/a-edit/constants-schema-query-r0.txt:124

## 12. C本批源码接线与分源验收记录

冷导入已按`CompileClassic`保全部可达定义/贴图，隐藏源层不删；逻辑模型先按DOO首次遇见登记，纹理按源TEXS序，GPU内容目录可独立排序。同Doc恢复重新读取后先恢复原逻辑模型序，再由B核catalog hash；不允许目录漂移。材质RenderMode/sphere等不支持主网格记录为明确不可预览/不可编辑，已资格固定影子仍保ShadowOnly。附带FX可保完整受支持主网格预览，编辑门保持拒绝；选择预览本身不授权对象写。冷死亡对象不引游戏状态机，本批保持其作者记录与原阶段可见边界。

模型纹理显式`ModelSampler=true`，`NativeSamplerFlags=2|(raw&1)<<2|(raw&2)<<2`；完整实际mip与该profile同入内容Key。该TEXS映射参考V2 `internal/terrain/model_texture_policy.go`（SHA256 `c37ca71f329ca95e2aaf9c0765b57ec3e53860060caf57ea19018923b411adbd`），不是本次原生现场。定义颜色实际SLK使用`vertR/G/B01..10`，W3D按一基Level，W3B按bvcr/g/b整数；父链与稀疏白色参考V2 `internal/terrain/doodad_color.go`（SHA256 `ddbda2617d3cd8451388ea0ed63c5f5c44c6eea78481e38c7172c1797e292205`），不复制其非补零列拼写到原表，也不把坏非空值改白色。所有读取仍为map-first；明确缺失才回退，坏读/坏正文不换候选掩盖。

冷模型时钟/模型与影子恢复基线在load worker完成后整体交owner；初始空场景或已阻断采样沿宿主16ms有界等待，避免FW无包早退忙转。C owner先用单调now推进唯一clock，再按序消费作者/typed播放事件，发布View后同步Prepare；resolver仅借当前不可变锚点视图，无I/O且不跨flight保留。新对象从默认Start，活变换保锚点；GUI动作、暂停、六档倍率和动作内毫秒定位已接同队列，GUI定位显式暂停。模型运行态不调用作者Apply。`StateAcceptedUTC`记录控制接纳，`ApplyAcceptedUTC`只在完整Prepare后记录，最终仍等新sample completion+present。旧失败Job不回填，原非致命帧错只有当前完整模型身份成功后才降历史。

同Doc恢复在Close旧owner前导出同一作者代的模型/影子checkpoint，复用原完整tail；C时钟克隆按该tail重放，失败不消耗原锚点、checkpoint或tail。首次GPU Open失败亦保真实冷模型基线；成功换代后分配更高SampleSerial，不重新绑定A暖pathing。暂停/最小化/resize不补隐藏dt。首轮CPU/race的三个app失败共用旧恢复夹具：地表与模型误用仅Key声明；C分离采样身份并补五项严格拒绝反例，生产导入与B校验不变，19969dc的8主17子集中CPU/race已通过。cfb6116已实际证明BTtw动态播放、API暖变换/历史与同Doc恢复、唯一GUI SaveAs及新PID默认cold动作；GUI动作内定位仍未验成。完整来源、alpha数值域生产修复、先失败原件及通过限制见[0.4报告](ACCEPTANCE-0.4.0.md)，不能用API定位冒GUI输入通过。
