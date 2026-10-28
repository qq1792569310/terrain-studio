# R34 Game GEOA-alpha／KMTA 完整模块施工计划

轮次、版本、阶段及实际验证只维护在[唯一当前状态表](CONSTRUCTION-PLAN.md#当前状态)。本计划由[根八文档授予](../tmp/r34-game-scalar-20261028/root/plan-docs-grant-r0.json)落盘，基线为`a03e9886b46901344bf4aa40baebac5638d90f26`；现按[已审整批实施授予](../tmp/r34-game-scalar-20261028/root/implementation-grant-r0.json)落实完整合同，尚待保存后的集中验收。实际已验产品仍为0.17.13，0.17.14为本批源码版本，尚无新版生产构建。本计划与完整实现一并保存检查点，不另作一轮只有维护的产品完成声明。

## 范围与已收证据

完整闭合范围为正式Game普通纯GEOS、普通GEOS＋PRE2／RIBB混合及Ready岸浪派生的GEOA-alpha／KMTA：资源策略→逻辑实例carry→原时钟与preF→全部0..3标量模式→只读冻结结果→真实renderer与缓存→作者／历史／失败恢复→公开新帧／保存审计／新PID冷开。不是只修linear、GLBS period或一个AlphaRef例子。GEOA RGB、节点TRS、TXAN、PRE2／RIBB自身轨道和时间producer各保原域。

依据按形成层级使用：

- [r2五文件快照事实](../tmp/r34-native-intake-20261028/root/source-snapshot-r2/facts.json)、[根第二次裁定](../tmp/r34-native-intake-20261028/root/intake-decision-r1.json)与[三方补记](../tmp/r34-native-intake-20261028/root/second-intake-complete-r0.json)。外部提交`46ed0c4b2701fab97e83fa374675794ee3b076b6`、`ffacce80cb0c3902ce3b320095e647f57fd79571`由根绑定；五份交付复制均逐字节相等。826DC0字段装载与CAnim冷init／clone／reset两项旧缺证已撤，不再请求八体、置1口或零售模型端点实验，旧连续blocked计数不沿用。
- [A第二次入账](../tmp/r34-native-intake-20261028/a/second-intake-r0.json)、[B第二次入账](../tmp/r34-native-intake-20261028/b/second-intake-r0.json)、[C第二次入账](../tmp/r34-native-intake-20261028/c/second-intake-r0.json)分列当前源码影响与未扩域事项。
- [A完整核合同](../tmp/r34-game-scalar-20261028/a/full-module-contract-r0.md)、[B渲染设计](../tmp/r34-game-scalar-20261028/b/render-state-design-r0.md)、[C宿主设计](../tmp/r34-game-scalar-20261028/c/host-state-design-r0.md)及[根接口裁定](../tmp/r34-game-scalar-20261028/root/interface-decisions-r0.json)是本合同的会合来源。精确类型以A为准，publication私有字段统一`scalarPreF`；C稿的`prePoseF`只是文字简称，不是另一字段。
- [r1快照](../tmp/r34-native-intake-20261028/root/source-snapshot-r1/facts.json)保20736B报告和12136B原始转储，八体合计541B，含Horner后单个CC为542B，243／245各10B identity。首读19292B没有本地全文快照；当时70B／global-t／c0..c2冲突已由新版51B、栈t／c0..c3撤回，不能继续作为当前错误。

本轮不宣称原机配对像素、所有MXCSR／x87异常环境、一般Game GLBS时间生产、完整Game播放控制器或全部渲染一致。CDoodads的factory／真实dispatch／148与14C／析构／this与arg0归属仍独立；DNC／Fog、PREM、附件、局部灯不作本标量模块共同前置，也不在本轮施工。

## 显式策略、完整键与源身份

```go
type ClassicScalarDomain uint8

const (
    ClassicScalarLegacy ClassicScalarDomain = iota
    ClassicScalarGame
)

func CompileClassicGameScalar(source []byte, options ClassicCompileOptions) (*ClassicDefinition, error)
```

唯一新组合显式选择Game材质和Game标量；复用单次parser／私有compile core及R30 Game源资格。不增加`ClassicCompileOptions`字段、Target或CompilerABI，不按后缀、SourceVersion、MaterialDomain名称或是否RIBB猜执行域。旧`CompileClassic`／`CompileClassicGame`签名、scalar0、原有键及Legacy算法不变，包括旧显式GameMaterial调用。新`ClassicDefinitionInfo.ScalarDomain ClassicScalarDomain`紧随MaterialDomain；不能用预测padding代替实际布局计费。

正式sceneimport Game普通及Game岸浪的`Definition != nil`走新入口；明确Legacy继续旧入口。纯FX没有GEOS定义，不为它造ScalarState、S源、FX ID或额外prototype。资源cache含实际Format、源资格、MaterialDomain和ScalarDomain；ModelAsset canonical继续含完整DefinitionKey。坏读、zero-key文件、非有限源键等沿既有资格，不能因原生reader曾写半成品就接纳坏资源。

```text
scalar0 FullKey = 原classicMaterialKey
scalar1 FullKey = SHA256(UTF8("classic-game-scalar-definition-v1") || 00 || 01 || materialKey[32])
SharedKey       = 原classicKey的38B输入算法，仍不纳材质／标量域
M(L)            = 既有GameClassicMaterialSourceKey(L)
S(M)            = SHA256(UTF8("game-geos-scalar-source-v1") || 00 || 01 || M[32])
正式逻辑SourceKey = S(M(L))
```

B提供`GameClassicScalarSourceKey(material LogicalSourceKey) LogicalSourceKey`。上述是产品身份协议，不对文件计算hash。零域不追加零字节重键。`RuntimeSourceKey`、PRE2／RIBB共同raw与物理FX原型、随机源身份全部保原；FullKey不同不能借SharedKey混用标量结果。

只授实际有向`L→S(M(L))`或`M(L)→S(M(L))`的sourceGeo token对应关系，严格核策略、同raw物理来源、SharedKey、GEOS目录／ordinal。注册先后均可得同token；同域不同请求／替换声明仍分离。禁止通用传递alias、仅凭RuntimeSourceKey合并或S向旧执行域降级。

## 纯核最小类型与方法

以下类型归`mdx`，State／Result正文opaque且不可变，不含Definition指针、clock、Doc、pub或before回链。

```go
type ClassicScalarPrepareInput struct {
    Time        ClassicTime
    Opacity     uint8
    PreF        bool
    Publication *ModelPublication
}

type ClassicScalarResultInfo struct {
    DefinitionKey ClassicDefinitionKey
    BodyKey       [32]byte
    PoseKey       [32]byte
    Time          ClassicTime
    Domain        ClassicScalarDomain
    Opacity       uint8
    PreF          bool
    HasPublication bool
}

func (d *ClassicDefinition) NewScalarState() (*ClassicScalarState, error)
func (d *ClassicDefinition) PrepareScalar(before *ClassicScalarState, in ClassicScalarPrepareInput) (next *ClassicScalarState, result *ClassicScalarResult, err error)
func (r *ClassicScalarResult) Info() ClassicScalarResultInfo
func (r *ClassicScalarResult) Geoset(index uint32) (rawBits uint32, alphaByte uint8, err error)
func (r *ClassicScalarResult) Layer(index uint32) (rawBits uint32, alphaByte uint8, err error)
```

State仅存FullKey、上次opacity及每GEOA的raw／alpha byte、每layer的raw元数据／visibility byte。无GEOA的geoset冷值raw1／白；其余用同定义静态值和opacity255，保既有R31 pack。layer raw是最近成功写入／静态值的V3只读元数据；原生真实持久消费为layer byte，不据此虚构另一原生raw buffer。getter只复制bits和byte；数量从同FullKey的Definition.Info取，不复制数组或额外目录。

Prepare先核GameScalar、before完整键／规模、合法Time及publication真实源／visual时间；同FullKey的fresh Definition可消费旧state，不强绑旧指针。plain用`in.PreF`，mixed只用publication保存的`scalarPreF`。每次成功候选新建next数组，Result只引用next，失败不改before。opacity变化先依134760语义用carried raw重新pack，然后只有轨道返回写才覆盖；不能F1 no-write时继续旧opacity的byte，也不能为opacity清F。

`ClassicSampleInput`只加`Scalar *ClassicScalarResult`。GameScalar的Sample／PrepareSampleKey必须有匹配结果，Sample只复制GEOA alpha／RawAlpha与layer visibility／RawAlpha，不推进F／时钟，不抽随机。其他轨道、RGB与矩阵仍走原consumer。Legacy0不要求新结果。

## 完整Game读域与四种模式

### 字段装载、窗口与F

826DC0读key count／interp／gid，81D760每次写当前float槽后加4。合法raw顺序`frame, Value, InTan, OutTan`进入compiled固定16B的`+0,+4,+8,+C`；mode0／1文件每key8B，mode2／3每key16B。829930默认`{0,1,0,0}`不是补截断输入的理由。243／245 identity不做字段转换。mode2／3 wrapper实传A+4、A+C、B+8、B+4；不能按课本交换右两项。

共同编译前置保持：没有SEQS不发布键、有效SEQS／GLBS目录、global frame减首帧、signed查询资格和窗口pair选择。读取实际冻结local／逐GLBS槽；当前SEQS跨度`D=End-Start`也用于global pair，不能换成GLBS period或统一文档时钟。

轨道无编译键返回不写。所选窗口count0／1时F1返回不写、目的槽保前值；F0空窗口写默认1，单键按位复制左值。多键不走这个F返回门。合法空窗口与parser拒绝的zero-key文件不同。单键、mode0及零den都保左值bits，不把临时out清零当真实目的槽初值。

F是CAnim runtime+0x54 bit0，+0x58为currentSEQ byte；当前SEQ来自140B SEQS，不是GLBS表，track+0x14才是gid。780F50／7811A0冷构造flags0／0x80；785B30 clone按源bit7选class，实际ECX=dest、push Src，尾7781C0清`0x41`即bit0／bit6。77CF50置bit0、CAB0／CC30尾调用的事实已收。bit1 clear不等bit0，64／512池模板参数不当轨道容量。

R+18颜色descriptor／data+20、R+48层byte descriptor／data+50／granule+54与R+98 CAnim指针分域；外层R+54拷贝不是CAnimF。130CD0的136000／1360C0处理各自实际数组，16B实例记录不等16B immutable compiled key。本轮按正面ctor／clone／reset／目的槽链实现，不要求证明全Game绝无其他writer。

### 算术顺序

所有delta、den、D先按32bit回绕。78A1B0对负den仅加一次D，不取模、不循环补period；结果为0强制mode0。77A720先将signed delta和den分别舍入f32，再f32除法。每个SUBSS／MULSS／ADDSS／落dword边界独立舍入，禁止f64展开、重排或融合。

| mode | 原生函数／实际表达式 |
|---|---|
| 0 | 复制左值bits；单键和零den同样处理 |
| 1 | 789B90／789510：78951B先`1-t`，789524先算`B.Value*t`，78952C再算`(1-t)*A.Value`，789530按左积＋右积相加，各步f32；最终表达式仍`(1-t)*A.Value+B.Value*t` |
| 2 | 789AB0／7891D0：`H00*A.Value + H10*A.OutTan + H01*B.InTan + H11*B.Value`，按原四项次序逐f32累加，保实际右槽quirk |
| 3 | 789A00／788E90：`B0*A.Value + B1*A.OutTan + B2*B.InTan + B3*B.Value`，同样逐f32 |

7897F0是51B的栈t Horner，后有1B CC：`(((c0*t+c1)*t+c2)*t+c3)`，每次乘加落f32，存f32再FLD、caller FSTP dword。basis系数按四行顺序：

| basis | c0 | c1 | c2 | c3 |
|---|---:|---:|---:|---:|
| H00 | 2 | -3 | 0 | 1 |
| H10 | 1 | -2 | 1 | 0 |
| H01 | -2 | 3 | 0 | 0 |
| H11 | 1 | -1 | 0 | 0 |
| B0 | -1 | 3 | -3 | 1 |
| B1 | 3 | -6 | 3 | 0 |
| B2 | -3 | 3 | 0 | 0 |
| B3 | 1 | 0 | 0 | 0 |

### 值域与后级

合法finite key也可在逐f32算术中产生Inf／NaN，不新增finite采样拒绝或改f64避开行为。GEOA B710的COMISS／JA：小于0为+0，大于1为1，unordered两JA不取而NaN透传，-0保符号，再进raw store与R31 opacity／255／512／位提取。矩阵、相机、输入源原有finite门不放宽；只把Game scalar旧错误门分域。

KMTA沿已交完整伪码的两独立比较及真正byte消费者：两比较未命中保原值，再Game pack。raw元数据不等原生GEOA raw槽。当前没有独立完整C440 COMISS ASM或全NaN payload金值，expected必须标推导层；不冒原机所有FP环境，也不回避该直接caller。R31逐步opacity量化、layer独立byte和最终整数combined保持，renderer不改shader／AlphaRef。

独立算术见证仅指方向：SEQ`[0,33554435]`、query16777217、values0与bits3d008040，新ratio3efffffe／raw3c80803f／byte3，旧为3f000000／3c808040／byte4。D701、P1000、两key frame0／700均MaxFloat32、global900可得den1／t200，两乘为-Inf与+Inf并相加NaN；不能统一finite失败。这些不是已冻结正式oracle或原机像素；特殊NaN符号／payload只在声明的位型层承证。

## 唯一宿主状态、时钟与逻辑接纳

C是唯一carry owner，持于既有逻辑模型候选与冻结bundle，renderer／Sampler／共享Definition／FX prototype均不拥有历史。私有记录按实际ObjectID／generation＋Asset＋SourceKey＋FullKey绑定：

- `effectDocument.scalarObjects map[render.ObjectID]scalarObjectState`覆盖所有普通Game GEOS，含无FX纯GEOS与混合。记录含asset、FullKey、不可变state／result、实际opacity、plainF、已有playbackAnchor与显式globalRevision。纯GEOS遍已有clock.objects，不登记FX模型或多抽随机；ordinary mixed也只在此持一份carry。
- 岸浪沿已有`effectModel` id／generation附`scalarState`、`scalarResult`及只对plain有效的`scalarF`。拒槽没有实例／状态；不新增RNG、声明Range、Stand调用或FIFO步骤。
- `frozenScalarResults`只读目录保存现asset绑定与result，lastBundle.input持该resolver与derived结果。readonly的`clock.scalarPublished`只是小型观察副本，不成为第二历史owner。

冷记录先持完整来源、实际opacity和F0；静态数组在首个实际pose预扣报价后才由NewScalarState与Prepare一同形成候选，尚无pose时nil表示源的静态冷值，不是另一个可写状态。普通纯GEOS因此不走FX构造；隐藏／未发布实例不为查询临时采样。

plain冷实例F0，成功逻辑pose后F1；事务COW和同Doc暖恢复保F／carry。实际native clone清F0与事务clone不同，不新增无正式调用者的Clone API。mixed取本次真实publication的`scalarPreF`，捕获在Publish开始、末尾`flags|=1`之前；Freeze／clone重封保原visual、LastPoseStamp与preF，不能读postF1倒填。

普通plain使用原clock和anchor，混合使用原共同controller和逐GLBS publication；岸浪无RIBB保water增量秒转整数local累计与原GLBS适配。保R32相机／帧／来源门，不强塞doc global。原SetPlayback兼容合同保持：有效Sequence／Frame变更更新anchor，显式global seek比较globalRevision；pause／speed、noop、memo、CAS失败不因普通revision改变误清F。same-source变换保carry；opacity真实改变不清F但必须用新opacity Prepare，不能全填255。新source／FullKey或新generation才冷建。

| 实际边界 | 接纳与失败行为 |
|---|---|
| effect_frame.go:109–124 pending复用 | 借已有逻辑结果，不重算scalar；需要新attempt时只重封头 |
| :125–338候选与报价 | 所有scalar准备与effects候选同事务；失败保活state、F、目录、RNG与旧bundle |
| :339–353统一逻辑接纳 | 一次发布system、objects／chunks、snapshots、clock、scalar目录／结果与lastBundle |
| playback.go:352→361→362 | 先publishEffects逻辑接纳，再renderer Prepare，再modelFrameResult |
| ribbon_runtime.go:593–599 | 只标该bundle的pending，不做第二次提交／Abort |
| B Prepare／GPU失败 | 保已接纳新bundle数值；旧GPU帧仍保旧身份，不能标新revision |
| 同pose重送／新Scene | 沿现pose=false／Freeze重封pub、snapshot、resolver外头，满足新的attempt SampleSerial；不Advance／PrepareScalar／tick／Stand／RNG |

`model_sample.go:77–81`每次尝试占号，失败号不回收、不放宽≤last门。Result不含current attempt serial；重封保原逻辑pose，外头按实际新attempt更新。mixed的同事件sample／camera强门继续，不通过改Result字段伪造同次数值。`finishModelFrame`仍只在真实成功后推进ready，不能把逻辑已接纳pending叫作已画新帧。

## 结果身份、缓存与renderer合同

```go
type ClassicScalarResultSource interface {
    ResolveClassicScalarResult(ObjectID, AssetKey, LogicalSourceKey) (*mdx.ClassicScalarResult, error)
}
```

`ModelFrameInput.ScalarResults ClassicScalarResultSource`用于全部ordinary Game GEOS；`DerivedModelFrame.ScalarResult *mdx.ClassicScalarResult`用于已有派生身份。B先形成实际Time／Opacity／pub，再取只读结果交Core核FullKey、Domain、Time、Opacity、HasPublication和PoseKey。保source／Format／Target、共同raw、相机、generation、Doc／revision／simulation／sample、GEOS ordinal及现pub联合门。

C按同Doc／revision／simulation冻结真实对象来源目录，resolver核ObjectID代、Asset和SourceKey；B独立守现frame与结果数学绑定。plain Result不携Doc，不声称B可单凭三参resolver拒任意伪造的同值跨Doc替换；沿现Times可信producer边界，不新建scope框架。

BodyKey／PoseKey规范如下，整数小端，byte不补齐，string为u32 UTF8字节长度后正文：

```text
BodyKey = SHA256("classic-game-scalar-body-v1" || 00 || FullKey32 ||
                 u32(G) || 每geo[u32(rawBits),byte(alpha)] ||
                 u32(L) || 每layer[u32(rawBits),byte(visibility)])
plain PoseKey = 0
mixed PoseKey = SHA256("classic-game-scalar-pose-v1" || 00 ||
                 p.SourceSHA32 || p.RibbonDefinitionKey32 || p.VisualKey32 ||
                 string(p.Key.DocID) || u64(p.Key.ModelInstanceID) || u64(p.Key.Generation) ||
                 string(LastPoseStamp.DocID) ||
                 u64(Revision,TerrainOrder,SimulationRevision,SampleSerial,PosePublishSerial,CameraRevision) ||
                 byte(scalarPreF))
```

其中LastPoseStamp.SampleSerial是原逻辑pose，不是current attempt。BodyKey按真实NaN／有符号零bits覆盖实际值；时间／F不同但正文相同可以复用，不永久禁cache。PrepareSampleKey清其自有input新增Scalar指针及现Pub引用，只存hasScalar与body／pose证据；保既有`ClassicSampleKey.definition`指针及原Equivalent依赖，不宣称整个key没有Definition引用，也不为此重做key框架。State／Result自身不得持Definition；既有source／snapshot／key图仍归原owner账。

Game Equivalent／publicationProof用结果BodyKey，不再回走旧标量pair；其他track／TXAN证明继续。缓存命中也不能返回旧Time元数据。renderer不转移carry，ModelRecoveryState不再序列化一份scalar；旧packet／flight不可变，新Sampler不冷置C状态。

## 作者、暖恢复、冷开与保存

| 正式事件 | 状态映射 |
|---|---|
| 冷Open／DOO Add／新generation | 正式Game资源新策略，建静态State与plainF0；按原控制器时间执行，不给普通DOO加weighted出生 |
| Remove／Undo／Redo | 沿现PlacementEvents创建、退休或同代更新；旧冻结bundle可继续只读持根，不能在删除时原地改它 |
| same-source Update | 保carry／F；世界矩阵、RGB、LUT不进scalar数学。opacity变化走旧raw重包后的新结果；source／FullKey变更新建 |
| ScheduleBuild／Water／Shore真实局部重建 | 新实例按原构造后一次Stand并新F0，未受影响实例保状态；不能泛称所有维护不重选 |
| 同Doc恢复 | installEffects:169–188保原逻辑目录；fresh同FullKey重绑旧State／Result，恢复耗时不加动画时间。原controller、clock、FIFO及lastBundle数值保原，仅按需重封attempt头 |
| B恢复／CP与尾部重放 | 既有model recovery仍管catalog／tokens／attempt序号，scalar根归C；CP可能记失败号，不能复用已消费的serial |
| Save1／新PID冷开 | runtime carry／F不入DOO、W3E、WPM或作者history；同EXE新PID／新Doc从资源重建冷状态，不能偷搬前Doc运行根 |

作者事务与图像失败层分开：保作者及可诊断错误，旧图不得标新revision；runtime不成为新存盘writer。不要求Game拥有V3 Undo／HTTP／SaveAs，原生只证明其自身构造／clone／reset／实例目的槽。

## 最小只读投影

只扩现`/v1/playback`分页与`State.Effects`，不新endpoint、控制字段、opacity setter、派生seek或全数组dump。Legacy字段可缺省。读取已冻结值，不再Sample，不读取live controller推导expected。

```go
type ScalarObservation struct {
    Frame                      mdx.RibbonFrameStamp
    LogicalPoseSerial          uint64
    Result                     mdx.ClassicScalarResultInfo
    HasGeoset, HasLayer         bool
    GeosetRawBits, LayerRawBits uint32
    GeosetAlpha, LayerAlpha     uint8
}

type ShoreScalarObservation struct {
    ModelInstanceID, Generation uint64
    Asset                      render.AssetKey
    SourceKey                  render.LogicalSourceKey
    Scalar                     ScalarObservation
}
```

`PlaybackObject.Scalar *ScalarObservation`复用已有Handle／Asset／SourceKey外层；`EffectSnapshot.ShoreScalars [3]*ShoreScalarObservation`每family稳定顺序首条。首索引0须由同FullKey定义实际count验证，Has标记无该项，不复制counts。Frame绑定冻结attempt，LogicalPoseSerial保原逻辑transition，Result无attempt；重封只更新outer。raw用uint32 bits，避免JSON NaN／-0丢失。

投影可先于呈现，必须再与作业完成、Render.Ready、同身份captureReceipt及PNG对照；只读字段本身不是新帧／Present证明。固定读面与目录元数据归C真owner计费，删除已有外层足以替代的冗余字段，不增加第二套scope或observer历史。

## 计账与有界工作

```go
type ClassicScalarQuote struct {
    StateBytes         uint64
    ResultBytes        uint64
    WorkspacePeakUpper uint64
    WorkStepsUpper     uint64
}
type ClassicScalarBudgetRoot struct {
    State  *ClassicScalarState
    Result *ClassicScalarResult
}
func (d *ClassicDefinition) QuoteScalar() (ClassicScalarQuote, error)
func VisitClassicScalarAllocations(roots []ClassicScalarBudgetRoot, visit func(identity any, bytes uint64) error) error
```

沿现metadata／frozen／workspace allowance预留，不造新bank。StateBytes为实际State头＋G×geo元素＋L×layer元素；ResultBytes只含Result头，Result引用next不再含一遍State。NewState前预扣StateBytes，Prepare前在仍存old roots之外预扣StateBytes＋ResultBytes＋workspace；乘加溢出失败在分配前。

设计预测amd64 State88B、Info112B、Result120B、Input24B及geo／layer各8B，Definition.Info184B／header560B可能利用padding；所有数字须实现后Sizeof／offset核，不是已测或免计。workspace上界2048B、逻辑步`128*(1+G+L)`覆盖有界pair二分与0..3固定运算，实施须核实际算法，根集中门冻结。C将各实例Prepare、冷构造及原Ribbon逻辑步合并检查现发布上界，不能只报价bytes而丢弃work；不冒CPU时间／heap／driver峰值。

Visitor以真实allocation identity枚举State头、slice backing的cap bytes及Result头；Result访问其next，回调owner以comparable identity集合去重。C对live／candidate／lastBundle／pending／重封目录和仍持有旧frozen结果取根并集，同State／Result共享正文计一次；失败峰值新旧并存不能漏计。根数组首分配前数实际非空普通／模型／lastBundle roots，cap和workspace同源，不用chunk数乘猜测容量。state无before链、D／pub指针；不为报价先复制大正文。新Info、ClassicSampleInput／SampleKey、C map／binding／readout／wrapper及B实际新增header分别归真实holder，B借host结果不重复计payload，旧图归原账。

## 候选实施写集与所有权

以下触点按[整批精确白名单](../tmp/r34-game-scalar-20261028/root/implementation-grant-r0.json)实施，未实际需要的路径保持原样。新增字段归类型owner实现，越表或接口变化先根裁定；不改第三方、shader、旧R33计划／报告／gold和失败原件。

| owner | 精确候选路径／用途 |
|---|---|
| A核心 | `internal/war3/mdx/classic_definition_types.go`、`classic_compile.go`、`classic_definition.go`：显式域、入口、FullKey与报价元数据；`classic_scalar.go`新文件：State／Prepare／getter／quote／visitor及Game pair／四mode；`classic_sample.go`、`classic_sample_key.go`、`classic_publication.go`：只读消费／proof；`model_publication.go`、`ribbon_pose.go`：私有scalarPreF及clone／Freeze保存。最终精确写集须由根整批授予逐项核。 |
| A测试与输入 | 新`internal/war3/mdx/classic_scalar_r34_test.go`；新槽`tmp/r34-game-scalar-20261028/a/input-r0/main.go`、`archive.go`、`authors.go`、`save.go`、`README.md`复用旧侧车最小适配；独立事实为同轮`a/cpu-expected-r0.json`、`a/gpu-expected-r0.json`、`a/http-expected-r0.json`，真实资源／输入清单纳这些facts与版本bin，不改旧原件。 |
| B渲染 | `internal/render/types.go`、`model_sample.go`、`pre2_derived.go`、`model_classic.go`：readonly结果、源S／有限alias、真实sample／cache。现model_snapshot／ribbon_frame保持既有机制，无实际必要不扩文件。 |
| B构建与验证 | `scripts/build.ps1`、`build/windows/version.rc`只同步拟版0.17.14；新`internal/render/model_scalar_r34_test.go`、`internal/render/model_scalar_gpu_r34_test.go`及`tmp/r34-game-scalar-20261028/b/run-related-r0.ps1`，沿现compile／execute分记与包cwd，不改shader或另造框架。 |
| C资源 | `internal/sceneimport/classic_resources.go`、`shore_resources.go`、`model_budget.go`：正式GameScalar策略、cache／恢复比较及新quote归账；纯FX与Legacy保原。 |
| C宿主 | `internal/app/shore_runtime.go`、`effect_frame.go`、`ribbon_runtime.go`、`playback_clock.go`、`playback.go`、`deltas.go`、`controller.go`、`recovery.go`、新`scalar_runtime.go`：目录／候选／reset／接纳／重封／暖冷；`playback_types.go`、`playback_query.go`只加冻结投影；`types.go`只版本常量。 |
| C测试 | 新`internal/sceneimport/scalar_r34_test.go`与`internal/app/scalar_r34_test.go`，4／8直接子，正式producer／合法raw父图，保完整Prepare门，不加setter／测试后门。旧`internal/sceneimport/appearance_r31_test.go`、`internal/sceneimport/shore_game_r32_test.go`、`internal/app/shore_stand_r33_test.go`只作新Scalar输入／显式域／S源与必要新attempt头适配，原数值、身份和随机断言保持。 |
| C工具候选 | `tmp/r34-game-scalar-20261028/c/http-r0/run.py`、`launch-http.ps1`、`stop-http.ps1`、`clock-window.ps1`、`process-identity.ps1`；复用R33原件，必要适配新版本／原始模型／只读值断言。根复用公开链wrapper，不由C运行。 |
| 根集中入口 | `tmp/r34-game-scalar-20261028/root/run-phase-r0.ps1`与`root/run-http-r0.ps1`仅最小复用现wrapper，根持来源库存／执行／审查，不归owner运行授权。 |
| 维护 | 本8文档；验收报告仅真实验证后另授，不能预写通过。旧R34入账／需求页只日期追加，其他入口不复制当前进度。 |

## 固定CPU／race与GPU范围

根已核旧名存在。type仅编译`./internal/war3/mdx`、`./internal/render`、`./internal/app`、`./internal/sceneimport`四包，不执行测试函数。CPU／race各同一并集24主＝4新＋20旧；新增直接子28＝12＋4＋4＋8，旧子数量以真实terminal归并，不预填。不跑整仓、FW全套、R26两万实例或额外GPU矩阵。

| 新主 | owner | 直接子 |
|---|---|---:|
| TestR34ClassicGameScalarExecution | A／mdx | 12 |
| TestR34GameScalarFrameConsumersAndRecovery | B／render | 4 |
| TestR34SceneImportScalarStrategyAndIdentity | C／sceneimport | 4 |
| TestR34HostScalarOwnershipAndRecovery | C／app | 8 |

A的12个直接子固定为：`explicit_policy_and_legacy_key`、`wire_slots_and_cold_defaults`、`empty_single_and_pref_no_write`、`global_seq_span_and_zero_den`、`signed_wrap_and_f32_ratio`、`linear_sse_rounding`、`hermite_raw_slot_quirk`、`bezier_horner_order`、`finite_overflow_nan_and_negative_zero`、`carry_opacity_and_private_instances`、`publication_pref_result_and_proof`、`immutable_state_quotes_and_recompiled_definition`。每子走真实合法compile与独立事前位字面，不用同一被测helper生成expected。

B的4子固定为：`ordinary_result_binding_and_snapshot_reuse`、`derived_local_time_and_mixed_publication`、`failed_prepare_keeps_old_packet_and_warm_rebind`、`scalar_source_token_alias_and_special_bits`。覆盖真实普通／派生／mixed Prepare、反例、旧push／upload／回调和fresh同FullKey重绑，特殊bits不弱化矩阵门。

Cscene的4子固定为：`formal_game_plain_mixed_and_shore_policy`、`legacy_keys_and_qualified_source_aliases`、`runtime_shared_identity_and_no_duplicate_fx`、`recovery_budget_and_owned_scalar_metadata`。正式Game纯／混合／岸浪及明确Legacy生产者证明策略和资源，不以手造mode或材质域猜Game。

Capp的8子固定为：`plain_cold_pref_carry_and_public_readout`、`mixed_publication_pref_and_shared_clock`、`logical_abort_budget_and_rng_rollback`、`accepted_bundle_renderer_failure_and_retry`、`playback_noop_seek_global_and_opacity`、`author_lifecycle_and_local_shore_rebuild`、`warm_rebind_pending_and_old_bundle`、`new_doc_cold_state_and_save_boundary`。到真实publishEffects消费者，覆盖接纳前rollback／接纳后pending、new attempt不转移、anchor／global reset与opacity setter等价、作者和warm／cold，不以API接纳或静态分支冒真实帧。

20旧主按包锁定：

| 包 | 旧主 |
|---|---|
| mdx（6） | `TestR3ClassicDefinitionBinarySourceOwnership`、`TestR3ClassicTrackInterpolationReference`、`TestR4ClassicKeyBodyMetadataAndOwnership`、`TestR31ClassicGameAppearanceQuantization`、`TestR16ClassicPublicationKeyDoesNotRetainAndNilBehavior`、`TestR16RibbonMixedPublicationSharesPoseAndInterleavedPRE2` |
| render（4） | `TestR31GameGeosetAppearanceConsumersAndRecovery`、`TestR29GameDefaultUVTextureMatrixEntriesAndSnapshots`、`TestR4RendererSnapshotDependenciesAndRuntimeIdentity`、`TestR32DerivedClassicTimingContract` |
| app（8） | `TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort`、`TestR13EffectsIntegerClockPauseWarmAndFrozenInput`、`TestR16ControllerRibbonPauseHiddenFailureAndFrozenBundle`、`TestR16ControllerRibbonCrossDocOwnersAndWarmRecovery`、`TestR16ControllerRibbonDOOLifecycleHistoryAndSaveBoundary`、`TestR3ControllerPlaybackNoopAndControlFingerprint`、`TestR3ControllerModelRecoveryPreservesClockAndWholeTail`、`TestR33GameShoreStandSelectionAndRecovery` |
| sceneimport（2） | `TestR31SceneImportGameAppearanceDomainsAndRecovery`、`TestR32SceneImportGameShoreRequestsSlotsAndRecovery` |

唯一独立GPU主`TestR34GameScalarAppearanceGPU`，0直接子，512²、1scene／1copy／1PNG，沿R31真实Prepare／packet、D16、同身份Receipt／Present。四三角候选为D700／P1000负差零den、Hermite右槽quirk、正den ratio byte3／4及静态控制；现有Filter5／Unshaded黑纹理在绿地上区分AlphaRef4丢弃与通过。A按最终合法raw、投影和材质独立冻结4×81＝324控点、安全边距、字面RGBA、queue及run等，不用got补。候选三条非零GEOS／模型3run＋地面4run只作设计，准确计数须以事前oracle绑定，不能从执行结果补。特殊NaN／负零主要由CPU位型与proof承证，不新增设备矩阵或payload像素金值。

## 公开维护、Save与工具复用

复用[R33根HTTP入口](../tmp/r33-native-stand-20261028/root/run-http-r0.ps1)、[C现有驱动](../tmp/r33-native-stand-20261028/c/http-r0/run.py)及同目录launch／stop／clock-window／process-identity，A复用[input侧车说明](../tmp/r33-native-stand-20261028/a/input-r0/README.md)的`main.go`、`archive.go`、`authors.go`、`save.go`。所有旧原件冻结，只在R34新tmp槽最小适配，沿原CLI generate／audit／audit-save、wrapper来源守卫、真实工具发现及TEST_TELEMETRY_DIR／off，不建立结果合并／另一个HTTP框架。

完整公开链必须由拟0.17.14实际EXE执行，不能用R33通过替代：

1. R16原地图只读保护，A独立生成合法scalar raw与事前HTTP／保存gold；核普通pure／mixed、真实岸浪新策略、资源完整门及每Doc实际Handle／Asset／Source／FullKey。事前[HTTP gold](../tmp/r34-game-scalar-20261028/a/http-expected-r0.json)保原18正文，加4新正文，合24总／22正文／2内部。Ready源1437B为双Stand加常值global GEOA；R008新增1321B的R16/plain0.mdx，原plain1237B后追加84B Hermite GEOA，两键0／700值1、In／Out0；不覆盖原模型。保原纹理／节点父图／Pivot／MTGC资格，不由编译错误夹具拖低Complete门。
2. 复用现pause、普通Sequence／FrameMS及GlobalElapsedMS公开控制；核simulation CAS。正式公开控制R008 Sequence0／Frame350并pause，独立新数学为raw3ec00000／byte95，旧标准式为raw1／byte255；R006原mixed控制为raw1／255，真实岸浪为raw.5／127，首layer均1／255。随后height四态完整289×7B、M／Scope／P1完整4096及已有DOO作者动作／UndoRedo／真实局部岸浪重建后，核冻结rawBits／byte、Time／opacity／preF、Body／Pose与原逻辑pose，不只核新API成功。派生只按其真实冻结water时间独立核，不加派生seek或固定进程seed预言。
3. 将ordinary页与三family首条投影绑定真实作业、Ready及captureReceipt，覆盖mixed同publication、未受影响实例保持与新重建F0。同Doc恢复前后核值／历史身份，attempt可变但逻辑pose／正文不冷置；完成暖恢复后的产品PNG并实际查看。
4. 仅Save1：A独立全文审计24归档成员、W3E／WPM、DOO原正文及所有未写成员，runtime scalar不入保存。22正文中只改W3E／WPM，另20正文包括4新输入均逐字保护，原8作者／460B DOO保持，不从got改gold。
5. 同EXE新PID／新Doc冷开Save0，核冷状态重建、独立归档结果和新帧；第二产品PNG实际查看。暖／冷各StrictStop核PID＋service session／EXE身份，不泄漏连接token，不以PID单项判断。

CPU／race与独立GPU只支撑模块，不能替代公开链、保存或图像查看；PNG也不代WPM、F历史或原Game像素。HTTP正常进程随机只核现事务及真实结果，不上传seed／F／proof。原失败及后续修复、运行层来源分别冻结，不能回填通过。

## 集中门、成本与实施顺序

| 门 | 固定上界／记录 |
|---|---|
| type compile | 四包，180s；只编译，不执行测试 |
| CPU | 24主／四包，执行180s；编译另记 |
| race | 同24主／四包，执行600s；编译另记，exit与DATA RACE均核 |
| GPU | 唯一1主0子，执行180s；编译另记，1scene／copy／PNG |
| 临时目录 | 本轮tmp总100663296B＝96MiB；bin按0.17.14新槽，build work／test.exe归verification |

不把inclusive CPU与独立GPU时间相加。[R33 GPU实际审查](../tmp/r33-native-stand-20261028/b/actual-gpu-review-r0.json)记录单GPU编译2.9928641s／进程执行2.9879937s，只作复用成本参考，不是本轮预算实测；未直接核的HTTP时间与适配工时估计不入本计划。缺少收益依据，继续现wrapper和侧车，不建设新合并工具。所有Go环境与telemetry实际输出由根集中核，不能只设同名环境变量宣称隔离。

执行顺序为：根审本计划／接口→另发逐owner完整源码／测试／工具与独立oracle授予→各owner静态自检／完整ready停写→根源审与串行首检查点保存→根集中四包type／24主CPU和fresh race／唯一GPU／实际构建／公开维护保存冷开→失败收齐并按责任层修复→定向复验及最终验收文档／第二检查点。实际构建提交与当时dirty必须原样记录，后续修复或维护提交不能替代真实来源。

owner仅按整批白名单实现及gofmt／PS／Python语法／静态自检，跨owner相关源齐后只作不执行测试函数的类型编译。功能测试、产品／HTTP／GPU留根保存完整实现后集中执行；禁止原机PE新取证、config含元信息、文件hash、第三方、清理、owner Git、派子或换模型。完整目标保持active，KKWE真实编辑尚未启动；本轮完整模块通过也不等于整体目标完成。
