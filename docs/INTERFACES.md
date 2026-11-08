# V3 当前接口与所有权

model.import通过同一作者队列创建普通doodad/destructible类型；ModelImport.SourcePath或ModelPath二选一，DependencyRoot仅配SourcePath，Kind、BaseTypeID、Name为选项，Kind默认doodad且拒绝unit/item。返回TypeID供现edit.Add放置，模型外形不决定物编域。外部依赖及w3d/w3b/imp作为一笔资源作者事务，准备无效时不提交作者；GPU失败仍沿现作者保留/显式恢复。同Doc特殊地形固定资源仍消费真实原始定义，普通导入不扩成Special作者类型。实现与验收状态见施工计划当前表，未验实现不冒通过。

连续导航保留最新累计相机意图；同尺寸的新View在当前renderer View实际呈现后接纳，避免不断使地形维护scope过期。首View、同View生命周期重送及尺寸变化立即沿原入口；等待期间继续当前View的维护和模型准备。Camera为最新意图，Render.View及LastPresented如实报告已接纳和实际呈现的相机，不给旧帧重标身份。

PlaybackObject.NonLooping表示实例当前实际预览方式；ModelSequence.Flags保原源标志。仅普通存活且无RIBB、唯一可用非循环Birth默认启用私有循环，显式Sequence/FrameMS（包括同值）退出默认循环。方式位进入既有锚点共享键/节点标量投影，不新增时钟、接口字段或保存成员。

当前节点向量及共享标量Hermite叶使用Value/OutTan/InTan/Value对应h00/h10/h11/h01。此行为纠正旧Game算术合同对V3源TrackKey右端槽的错配，不增加接口或域；历史R34/R37/R38的旧裸槽要求不再约束当前视觉输出。选窗、时间、提示状态与发布来源仍沿原合同。

已进入author_committed/state_accepted且有frame goal的作业，可每owner轮消费已存在的真实完成呈现回执；无实际待帧目标仍保原空闲读取节拍。消费频率不改变goal匹配、GPU完成/Present门和Receipt原时间戳，准备完成不能冒作呈现。

地形完整资格cell可按原Cells→Points邻格→Chunks邻格顺序去重收集，并以有界只读批次并行；每批join后仍取最早原序错误。合法政策调用内可借已有不可变Native前后根，完整作者净证、实际水创建态及Doc/Revision保持，所有worker须在View失效前结束，不向外暴露新的长期读面。

宿主可在完整当前帧之后启动至多一个CPU预览候选，与当前渲染提交重叠；候选在逻辑FIFO内准备，宿主确认后才接纳pose/模型/随机和参数序号。新的owner完成入口须先解决候选，再进入UI阻塞、目标更换或退出；renderer/DNC与全部GPU操作仍在宿主线程。过期候选在GPU准备前放弃，已交GPU准备的输入按原失败重送语义接纳，不能漏驻留增量。具体施工和验证见[当前状态](CONSTRUCTION-PLAN.md#当前状态)。

已接纳作者请求或真实相机/窗口变化可取消尚未ready的私有CPU候选，在粗计算阶段边界沿原回滚退出，不必完成整帧后再丢弃。ready后的owner握手不由取消抢占；任何已尝试GPU的输入仍完整接纳并确认。早判只读捕获身份，GPU前仍核实际当前来源，所有退休仍先join。

PRE2暖候选的模型/发射器指针列各自独立，未写小头可共享；首次实际写入才分离目标头，源根、兄弟及再克隆均适用，参数状态与池继续原首写隔离。只读快照不拆头，头分配槽不回收复写已外借正文；公开身份、错误次序和摘要字流不变。此合同更新下文早期“每候选立即复制可写小头”的实现方式。

普通效果的owner私有过程值列允许使用一个spare缓冲：候选成功前不动活列，成功后旧活列可在后继事件复用，失败只回收未接纳候选。其长期只读消费者必须持独立冻结结果，不借该过程列；publication/节点/标量/粒子及GPU旧帧寿命不变。作者目录变化仍独立freeze，本规则不扩到作者状态或外部WarmClone根。

普通Game节点可显式选择EffectsOnly：只发布PRE2/ATCH/PREM/LITE/可视EVTS根及祖先的紧凑矩阵，Info和只读查询报告范围。各效果读者保完整来源校验并使用映射；Classic/可见网格只接完整姿态，renderer在身份检查后对部分姿态返回ErrTerrainScopePending。隐藏普通非RIBB按真实cull选择，入镜及静态范围扩大须完整Prepare；RIBB/DNC/派生模型和原节拍保持。

普通屏外节点延期时保实际取样结果，冻结NodePose视图持当前完整帧stamp；Resolve才按需要生成当前帧头。候选准备和重送仍用ValidateReframe核原Doc/发布序号边界，不为成功校验分配结果；真实Time/Camera/LastPoseStamp与hint不变，入镜仍先实际Prepare。普通标量观察沿原Frame/LogicalPoseSerial分列，RIBB和派生消费者保持。

地形维护新增只读批入口PrepareScheduleMarkerReadBatchConsumed：只把早期0100块集合以原ColdChunkOrder和同一冻结Source交给同步batch，全部成功后原序消费返回结果；后续resident/Build仍用其实际source串行消费。原只读/串行API及延期合同保持。批执行不改变作者Revision/Order、保存写集或各块执行键的编码域。

普通PRE2驻留接口由mdx冻结真实身份目录和有序参数更新，render.ModelFrameInput.PRE2Resident传递同候选的完整stamp；驻留实例不再有CPU粒子池，CPU投影显式Resident标记。每更新Serial代表真实一次参数推进，Reframe保原更新，不重放已经提交的GPU模拟。GPU持续状态以独立owner与真实lease/提交完成管理，同Doc同设备恢复接续store；作者输入仍逐flight冻结。GPU统计只从对应完成Token的小型回执取得，与CPU逻辑数量分列。精确接口、白名单及验证范围只见[施工计划](CONSTRUCTION-PLAN.md#当前状态)。

PRE2暖候选的参数状态按实际首次写入分离，未触发射器继续共享旧只读状态。系统私有的分批写槽不跨WarmClone继承写游标、不回收复写旧槽；原池首写、随机/时钟/目录、完整帧提交与快照/兄弟根隔离保持。

寻路/作者的isRampTile只消费R/S类，按原四角顺序先读真实ramp位；无标记角无需展开只会得到A/B的邻域分类。标记角保完整原类算法和坏读错误，不缓存可变pointPlan，不改变冻结Stage、WPM反馈或公开协议。

效果维护按真实实例生命周期执行：无普通成员/来源变化且受影响岸浪块新旧均无实例时，只更新独占对象值、标量作者值与天气/地形接纳，不建立空PRE2候选或重建原型/绑定/附件目录。原FIFO及Doc/Revision/Order/Native前态保持；实际发布、全局步与退休仍先创建完整stamp候选，旧系统/快照不冒新作者帧。真实构造或退休沿原完整路径，公开接口不变。

普通播放锚与节点/标量/效果目录可按冻结索引建立私有对齐关系；实际锚写入、源/成员布局变化或clock clone使旧关联退出当前使用。缓存只持锚值和只读目录/槽号，不持运行状态或当前Time；节点、标量与PRE2仍消费本帧候选及原错误/完整身份检查。旧关联与结果不复写，公开协议不变。

作者与预览持独立随机流：Options.Random仍是作者Process，ProcessRuntime以此身份复用，并只在首次构造时Fork当前已提交状态为FX私有流。Fork不消费词或重新取seed；Open/Recover不重置。作者按原worker/Document事务运行，不占FX FIFO；真实FX/天气/资源生命周期仍由原FIFO串行。旧“作者与FX同一随机指针/整笔占FX票”合同在此替代，MSVCRT算法与两域各自抽词次序、作者回滚和保存写集不变。

模型准备结果的确认由原Doc宿主同步完成，只按既有sample/simulation匹配更新私有bundle重试标记，不再为此进入FX进程FIFO。原ctx取消、进程关闭、帧身份与最终呈现回执保持；该标记不开放后台写入，不新增异步任务或修改冻结正文。实际作者、预览随机流、效果发布及资源退休沿各自所有权。

地形资格以同一View/Native前缀已读的四角water位分别判断Before/After岸浪消费者。基础目录门仍先行；无湿角的阶段不再额外读取岸浪layer/height/PackedXY，湿阶段的原选择、必需族与坏读错误保持。该事实仅在当前cell调用中传递，不改变其它资格、作者历史或公开协议。

NodePoseResult.PublishedAt(sampleSerial, posePublishSerial)只读Published与本帧两个序号，nil返回false，不触发完整Info/BodyKey；完整摘要及来源验证入口不变。宿主普通效果可复用同次成功节点候选已核的锚/实际Time，延期旧Time不得进入实际PRE2更新。工作量按冻结源目录计数，真实附件根按原槽序冻结，不持可写作者或跨帧时钟缓存。

作者调度页可在单次prepareAuthor最终updates循环内使用既有私有页写器，封口撤销写权后发布同身份不可变根；维护WPM仅在同一次冻结Stage中复用普通2×2细格的六许可结果，特殊terrain纹理仍逐像素。实际逐格访问/selector反馈、错误、旧根与作者历史/保存写集保持，缓存不跨Stage或进入可变作者核。

## 综合性能优化合同（2026-11-07）

无RIBB/实际附件树/PREM/灯/事件逐帧消费者的普通对象，允许节点、标量与其PRE2共享250ms/16相位屏外节拍；入镜及真实作者/播放控制改变先完整准备再绘制。延期节点沿原Reframe保实际Time/LastPoseStamp及正文，标量保实际取样Time和每槽LogicalPoseSerial，观测Frame可为当前帧；不把保留的值改写成当前取样。旧冻结结果与来源/代次/真实退休边界保持，无新公开字段。

brush.stroke作者批次由同一worker完整执行，内部Begin/有序Stamp/End及Commit或Abort保持原事务含义，逐点保取消检查。第一渲染槽预留在作者段前，回执发布、delta尾交付及GPU/槽等待在段后；预览FX可并行消费自己的已接纳状态，不能读取笔内未提交作者正文。笔刷自身随机次序、Doc/Revision/generation和最终新帧完成语义保持。

高度依赖Query允许用本次局部、按实际网格数量定长的位集合替代临时map与结果排序；公开HeightClosure不变。NativeVisits保持首次原序，ReverseVisits与其它集合保完整升序、Execution保native前缀；资格只从初始种子展开原低18位与二级别名区域，旧State/查询结果不被改写，不缩读写依赖。

渲染器内部可按实际scene对象目录及View.Revision冻结有序元数据/工作列表，供普通收集、取样计划、RIBB准备、DOO过滤和FX灯接收槽复用。对象成功事件与视图改变使之失效，失败不发布新资格；对外DoodadCullSelection仍不持scene或GPU资源。每帧映射、时间、姿态、效果与帧身份不缓存，屏外RIBB及完整输入过滤保原行为；可见性摘要只复用原逐对象字流，主帧身份、资源退休与旧冻结正文所有权保持。

当前工作范围与验证只见[施工计划](CONSTRUCTION-PLAN.md#当前状态)。PRE2 出生随机浮点转换、出生 Age 与 density／rate 累计允许 Go float64 中间值，保既有 float32 存储点、随机抽词与步进顺序；不再要求这些中间算术模拟 x87 的 64 位有效数。共享 DNC／RIBB、未触及的冷权重和其余阶段按现有实现。全量／render Snapshot 的摘要字流与冻结正文保持，批量哈希和连续切片分配不改协议身份。渲染器可共享每源冻结定义和帧内连续 draw 正文，不能覆盖仍被旧帧／lease 持有的内容。

第二批合同：Game节点曲线与条带几何／步进可用float64中间值并保原f32存储点，不要求x87逐位一致。普通节点staticBody与Classic静态scalar资格独立，附带效果本身照常更新。PRE2 `Snapshot`继续表示完整逻辑摘要；`SnapshotForRender`改用独立render域摘要实际冻结正文和完整stamp，Effects.SystemDigest跟随该已发布快照，不再承诺空闲池与随机续态全文；不改变公开字段形状或作者保存格式。渲染摘要域为`V3-PRE2-RENDER-1`加单NUL。T表示LE64字节数加原字节：T(域)→完整stamp[T(DocID)+七个LE64]→LE64发射器数；逐项写DefinitionKey原32B、ModelInstanceID／EmitterInstanceID／Generation三个LE64、SourceOrdinal／NodeDomain／VisibilityDomain三个LE32、NodeWorld十二个f32bits、SortCenter三个f32bits、RuntimeFlags与Retired(0/1)两个LE32、LE64 Live数，再按顺序写每粒子的LE32 PoolSlot和既有32B Particle字流。全部f32bits小端，不含闲槽或未发布续态。

第三批允许按renderer同帧普通声明盒结果选择PRE2渲染投影。`SnapshotForRenderModels(input, models)`显式空选择为空快照，选中的同Doc同代模型仍按真实EmitterInstanceID排序，保pristine规则及完整冻结字段；全量两个旧入口不变。投影省略不修改全局或实例运行态。实际可画记录源序保持，普通屏外模型的提交前检查随消费者一同省去，可见对象的来源／完整stamp及GPU资源生命周期仍验证。Render.PRE2统计只描述该次快照，Effects.Runtime仍是完整系统。

第四批PRE2私有槽布局改为live前缀＋free栈顶→栈底的反向后缀，只有一个uint32目录backing；粒子池容量、可见live顺序、逻辑free LIFO与全部随机/步进顺序不变。完整Snapshot仍按旧逻辑free底→顶序写摘要，不把物理分区方式写入身份。候选头可连续分配，首写隔离与旧系统分支继续有效。普通结果的ObjectID/asset身份索引按作者目录生命周期冻结复用，每帧结果列独立，不能持有整个可写作者或hint根。

候选独占emitter小头与参数状态正文可分离；仅清flags的全局步不复制参数正文，实际参数／hint／world／随机／池首写前分离共享状态头，粒子与槽backing仍独立COW。普通结果索引可共享每源只读定义目录，node/scalar准备与冻结用同一候选索引；完整帧成功接纳后发布。作者目录或来源成功变更使索引失效，失败不得提前替换活索引。原clock、完整源key、Doc／代次及旧冻结结果所有权保持，不新增公共字段。

第五批普通节点允许在同定义、实际采样TRS／rotationWrite及实例／相机位型输入均未变时共享只读矩阵和原BodyKey。节点hint照常采样推进，GLBS及发布头仍是本次值；私有采样摘要不替代公开矩阵身份。临时采样槽不外借到结果，非Ordinary／RIBB／DNC和输入变化保持原求值路径；作者、保存与渲染接口不变。

PRE2发射器私有身份索引允许在候选间共享，只有真实插入／删除时分离；候选小头与紧凑列仍各自拥有。紧凑列删除换槽不改变EmitterID、membership顺序、随机或完整／render快照按ID排序的字流，不能把存储下标暴露为协议身份。原状态正文和粒子池首写隔离继续保持。

第六批普通状态与scalar观测采用冻结身份布局及独立连续值列。冷构造／成功作者事务形成布局，成员、资格或完整来源变化才替换；每帧只接纳成功的候选值列，替代第四批首个成功帧才建立索引的私有缓存时机。旧状态、观测与renderer两类结果列仍各自保活，结果视图不持运行状态或hint根。观测重送只更新Frame，缺项语义、LogicalPoseSerial和HTTP字段保持；灯／事件仍按原普通槽与派生顺序。可见性摘要只复用固定域临时正文，原摘要字流不变。

第七批地形调度视锥平面点积使用Go float64逐项中间算术及原float32存储点，允许近边界末位差异，不要求big.Float的64位有效尾数。角点选择、六面顺序、有限性与符号位门（+0拒绝／-0接纳）保持；不加epsilon，不改变scope身份、调度生命周期或作者／保存接口。

第八批scalar查询头共享已冻结的scalar结果列及身份布局，完整ScalarObservation按实际查询构造，JSON与缺项语义保持，错误由查询传播；prepare仍验证clock／完整源／publication。每次接纳更新公共Frame与逻辑pose，重送只改Frame并共享原结果，不回指运行状态／node结果／hint根。`EventDefinition.EventGlobalClock(ordinal)`只对冷验证的源序号返回全局编号和周期两个值，非全局周期为0；旧复制getter不变，不导出事件Frames的可写别名，不改越键或事件能力。

PRE2有已成功准备且与本次定义／域／Time／World／Camera匹配的NodePose时，私有节点采样视图可按plan→visual映射只读借用其冻结矩阵，省重复根分解及整列复制；无NodePose仍原本地求值。WORLD／序列／相机及绑定门保留，坏已给姿态不自动回退。发布源序、固定轴、sort center、delta、随机和旧根隔离保持。

第九批标量求值保原顺序，状态及geos／layers只在实际值或hint变化时分离；无变化可共享旧冻结状态，每次仍发布当前Time／PreF／Publication结果头。输出BodyKey随状态缓存，仅输出raw位型或packed变化才重算，单独opacity／hint变化不改其原字流。节点输入／矩阵摘要采用局部缓冲批量写入，SHA-256与原小端字流不变。固定池非ground纹理的客户端scratch分支也沿现具体Doc只读纹理入口，地图正文不能用作scratch；未知读者保持原独占读取。

第十批普通DOO剔除选择由独立可写map改为仅Contains/Count的冻结只读集合，同scene对象目录及View.Revision可复用；成功对象事件清引用，失败Apply保留，View改变产生新集合，旧集合不被覆盖。app只消费该读面作PRE2投影，renderer仍以自身当前scene/View结果决定真实收集；不接受外部标记为资格。空集合沿原完整快照语义，存在剔除时空drawModels仍为显式空投影，完整屏外运行保持。

第十一批普通效果对象运行目录使用冻结ObjectID槽布局和每候选独占的连续effectModel列；热发布/重送共享索引，按原Slot/Generation顺序直接遍历，真正按ID访问保缺项零值/false语义。冷构造/作者事件仍保原顺序和事务接纳点，实际成员变化才重建索引，暖恢复保同Doc状态。此表不进入renderer只读结果，不改变附件/PREM/RIBB、派生顺序、退休绑定、随机或保存合同。

第十二批NodePose Prepare仍全量按原顺序取样，只在实际left变化时分离hint状态及对应bank，未变可共享旧不可变根；显式Ribbon/DNC Clone仍深克隆，LIGHT bank由原DNC候选独占。普通scalar/node运行表另持固定作者数据头，实际作者变化才新建；结果视图仍不持该头。历史锚只保实际序列/帧/时间/hold，当前完整asset/source门与源变更清历史保持，F/global/重送及公开字段不改。

岸线mask/instance摘要可按每模型局部固定108字节缓冲批量写入：共同前24字节仍为chunk、CellX、CellY、Mask、Family、Rotation位型六个LE32；实例尾为ID/Generation两LE64、asset key/source各32原字节及sequence的LE32。两个原域、chunk升序与块内顺序不变，不缓存或省略实际目录。

第十三批PRE2发射器固定id/definition/ordinal/model/prototype可共用不可变身份头，域绑定/flags/共享位和状态正文保原独占/COW边界。模型完整身份索引仅随真实插删分离，每候选仍复制可写模型头；物理槽可变但完整key、EmitterID摘要顺序、随机、发布与真实退休时机保持。删除换槽只移动指针，不挪正文；旧根和兄弟候选均不能被索引或头写入污染。

普通效果身份索引可持ModelInstanceID冻结成员集，随原作者目录/来源变化重建，热候选共享。binding保留由该普通集合、本次完整派生集合和真实PRE2退休尾引用共同决定；不从draw集合推存活，事件/附件/PREM绑定及接纳时机保持。

第十四批NodePoseResult公开Info保持完整原字段，私有头可从已有冻结definition读取定义元数据、从矩阵body读取InstanceWorld与BodyKey，避免逐帧重复保存。实例/域与帧状态仍独占，旧头/旧正文不写，摘要字流和来源验证保持。普通非Ribbon节点成功准备后，同一帧标量阶段可复用已核clock来源、锚变化结果和新节点Time；无节点/Ribbon仍走原完整路径，不增时间缓存或放宽外部身份门。

第十五批PRE2每个粒子池的particles和slots可为同一无指针uint32底层块中的两段不重叠视图；经典粒子仍32字节、各逻辑len/cap及PoolSlot不变。原增长/首写候选独占、live/free顺序、完整摘要与真实释放时机保持；不同发射器不共用底层块，公开快照不外借可写池。

第十六批PRE2容量策略改为真实增长时cap=原1.15倍公式得到的desired，不再取2次幂；len、有效PoolSlot、出生/回收顺序及数值不变，rate下降不缩高水位池。Cost和完整Snapshot如实报告新cap，独立粒子条数限制仍按真实已分配槽计算；render快照字段和字流保持，不承诺原生分配容量复刻。

NodePose矩阵BodyKey可在实际Info请求时按原字流计算，通过body内原子指针记忆不可变摘要；矩阵正文仍不可变，静态共享body、动态复用与publication深克隆只分享已完成摘要值，不持旧结果回链。公开Info字段/值和来源校验保持；Quote包含32字节最大预留，实际allocation visitor仅计已存在摘要且按身份去重，读统计不触发计算。标量同帧Time沿已有ClassicInput读面取得，不请求未消费的摘要。

第十七批新增PRE2System.PublishParamsUniformDelta(key,input,seconds)：seconds统一用于该模型所有发射器并取代input.Deltas，有限值只校验一次；旧PublishParams逐槽输入和校验语义保留。两者共享同一真实发布流程，不改变时钟、随机、域绑定、postorder与失败候选边界。app不再持有重复的delta列。NodePose新矩阵的stacks/worlds可共享同一个无指针分配中的两段，完整cap隔离且同body寿命；公开矩阵值、摘要、报价总量和按各视图统计的身份顺序保持。

第十八批PRE2的held/active/retired目录增长可使用标准Go slices.Grow以复用后续append预留；WarmClone仅复制有效ID并令候选cap=len，源与兄弟仍隔离。目录cap不属于完整摘要或数量Cost，原目录顺序、随机、退休及身份不变；粒子池继续按第十六批实际槽数容量，不随此目录策略变化。

第十九批HeightDependencies.Query资格扩展可按扫描行区间求原区域的精确并集，保初始点、18bit双别名、裁剪和最终升序集合；未发生第二别名变化的半径2子区域已包含于首层半径4，允许省重复插入。Native/Reverse执行序、实际法线/高度、QualificationPoints/Cells/Chunks及未知读资格不变，不以包围盒补洞或缩小读域。

作者纯核PrepareAuthor（含AuthorBatch）只生产实际after/patch/调度，不保留没有策略读者的私有资格目录；公开PrepareTopology完整目录行为保留，元数据成本按实际持有计算。真实编辑资格由editdoc.TerrainPlan以原改点、QualificationPoints与PathingPoints在前后依赖上构造。前后为同一不可变HeightDependencies时可复用一次完整Query；不同根仍求完整前后并集，不放松TerrainPolicy或未知位校验。无chunk变化时已有paged依赖根保持，不新增跨笔缓存。

第二十批新增SchedulePathingSource八个只读面及SchedulePathingReadExecution/Consumer、PrepareScheduleMarkerReadConsumed入口。它捕获同次不可变作者/表/Native/special来源，供同步WPM计算与原执行摘要，不暴露调度页或完整State身份；可保留其读面而不受后续状态修改。原完整阶段接口保持，Build/Height/Material仍冻结；新WPM来源不撤销schedule私有页写权，但最终反馈、执行顺序、Doc/Revision/Scope/来源门及真实保存结果保持，复制统计按实际变化。

宿主窗口owner可在Controller.Tick重计算前非阻塞轮询既有GPU完成接口，使已完成回执在同次Tick被消费；原Render阶段轮询保留，不等待、不重置fence或提前标完成。Job/Receipt/FrameStatus、goalMatches全部身份和成功Present条件、旧flight资源退休保持，早轮询错误不阻止原Tick/恢复事件处理。

第二十二批`NodePoseSampleBatch.Prepare(d,before,input)`为一帧普通节点准备共享纯取样，零值可用，允许nil before按原NewState创建。动态Ordinary且无显式GlobalFrames时，以完整definition、原before根、Time和PreF分组，同键并发只取样一次；其它路径沿原完整实现。World/Camera/Stamp/模型Key各自验证并生成矩阵/结果头，不进入纯取样键。共享样本和hint根不可变、后继变化COW，结果不持批次或样本列；原Prepare/Clone、来源与数值字流、派生/RIBB/DNC及实际接纳点保持，不把内容相等的不同历史根自动合并。

第二十三批按用户允许的视觉近似，普通非RIBB PRE2可在屏外按250ms/16相位错峰更新，替代此前逐帧屏外发布要求；可见、首次、暂停/挂起及锚/全局来源变化仍走原发布。`PRE2System.DeferModelUpdate(key)`只置候选发射器原0x40一轮标记，抑制下一全局fallback，保参数/时基/池不动；到期/入镜沿原累计PRE2PublishDelta和0..0.5s步进，在可画快照前更新，屏外相位不承诺旧逐帧随机/粒子一致。节点/标量与其它效果本批仍逐帧，旧纯核入口、同版新帧、作者保存及真实资源退休保持；原历史轮次“完整屏外”按当时范围解释。





轮次、版本、修复进度及验证结果只维护在[唯一当前状态表](CONSTRUCTION-PLAN.md#当前状态)，本文件维护源码接口合同与历史已验边界。[R25](R25-COMPOSITE-BRUSH-PLAN.md)新增`BrushComposite`与`BrushBegin.Composite *CompositeBrush`，字段以[唯一Go合同](../tmp/r25-composite-core-a2-r1/shared-abi.md)及[实际DTO](../internal/editdoc/brush_composite.go)为准；不增BindTerrainRuntime参数、InitialScene公共字段、P时钟或公网证明上传口。REST／MCP沿同一`app.Command`和worker，客户端只提供结构／材质／可选高度，CliffPrefix与MaterialGrant由worker在真实Doc当前表上签发并在attempt出口清除。


## 内存使用与资源身份（2026-11-06）

现行政策是优化实际内存占用，不按内部字节额度拒绝打开、作者事务、资源准备或渲染。当前执行不再以纯字节报价、预扣、并集票据或准入忙重试作为拒绝条件，历史也不按字节裁剪；残留统计与旧参数不代表容量门，验证范围见施工表。下文引用旧轮次时，其预算数字只属于当时的历史验收边界，不再授予现行字节准入语义。

- `State.HistoryBytes`继续作历史占用统计，`OpenOptions.HistoryBytes`容量输入已删除；Undo／Redo、CAS／memo、失败回滚和真实句柄引用保持。
- Doc锁、进程FIFO、GPU Completion／Lease、Native端点、来源／快照／发布身份仍保留。单位／对象资格在宿主读锁内取资源，进入Doc前释放宿主锁；不再包围整个Tick等待预算窗口。
- 实际格式／索引／RGBA尺寸和输入长度校验、既有独立数量／工作量策略继续适用；由字节额度换算的数量门同样删除。资源缺失、坏读和真实GPU失败仍按各自语义返回。
- `Renderer.TerrainIdentity()`和`ColdTerrainIdentity(InitialScene)`返回`TerrainRuntimeIdentity`，只描述真实根身份；`Renderer.TerrainApplyIdentity(ChangeSet)`返回前后身份。它们取代恢复／Apply内存报价，不再扫描CPU／GPU正文计费。
- 普通节点与标量独立判断静态资格：节点沿NodePoseDefinition.StaticBody，标量沿ClassicDefinition.StaticPose；实例世界矩阵和透明度变化走原失效路径，RIBB publication对象不走独立静态复用。附带PRE2／PREM／附件／事件／灯不排除不变的节点或标量正文，其效果仍逐帧更新。共享冻结正文、更新当前发布头，作者与时钟变更沿既有准备链。
- `special.Limits`／`LayerLimits`仅保留`MaxValidationPoints`，`water.NativePointLimits`仅保留`MaxWorkSteps`，`blight.Limits`仅保留`MaxPoints`／`MaxQuads`；`cliff.Limits`暂保空参数形状。独立工作量字段的0表示不设该额度，正值限制实际访问工作。`CheckTerrainPlanBudget`暂保旧名，当前只校验真实计划终点与身份。
- `doo.EncodeSpecialProjection(count, reader)`与`MeasureSpecialProjection(count, reader)`不再接收字节上限，仍核真实数量、输出长度与记录格式；失败不返回半份特殊尾。少量冷Info统计、旧字节Quote／visitor及零值兼容字段尚在，不将本轮改动表述为全源码零计量。
- 同一Plan／View中的重复资格格只在完整消费者与岸线检查成功后复用结果；每次调用和每个组合叶前缀独立，Undo／Redo重新检查。冻结维护Stage可复用该阶段点投影，动态作者核不缓存；维护净变化与Dirty在安装前从COW源页比对，最终WPM键按页封存。真实错误、旧根与执行身份保持，维护完成时机不因这项优化推迟。

## 编辑R93 区域与地图镜头合同

[当前合同](R90-KKWE-EDIT-SCOPE.md#r93当前施工合同2026-11-05)补经典W3R 5／7和W3C 0完整编解码及静态作者。`region.edit`携`Command.Region`，`camera.edit`携`Command.MapCamera`，两者复用现队列、CAS、指纹、Native发布和历史；`GET /v1/regions`／`/v1/cameras`及MCP的`v3_regions`／`v3_cameras`按同Doc／revision分页读取。地图镜头数据不改变当前视口，原`/v1/camera`保持视口语义。

两域只修改受影响作者槽，`ChangeSet.MetadataChanges`低位1为区域、2为地图镜头；元数据修改也须提交同Doc的新revision并由真实完成新帧承证。区域目录供已有地图天气预览消费：关闭时更新目录，开启时沿原资源准备与owner事务刷新；暖恢复读取当前作者数据。坏布局只使对应编辑域不可用，未改原成员照常保全；不新增声音播放、脚本或游戏状态逻辑。实际实施和验收来源只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

区域`AmbientSound`在Add或Update实际改值时，只接受空串或同图`war3map.w3s`版本1已定义的完整声音名（如`gg_snd_xxx`）；无效值提交前返回`ErrUnsupported`，revision不变，错误列出可用名（最多32项）或“图中无声音”。冷Open只读一次声音表，不新增声音、改写w3s或生成脚本。未改的原环境音不追溯校验；w3s坏读／坏布局会保留错误，只有空串及未改原值可继续使用。

## R97 全图／矩形高度工具合同

`terrain.global`携`Command.TerrainGlobal{Op, Rect?, Passes?, Amplitude?, Offset?, Shift?}`，HTTP与MCP `v3_command`共用解码，正文独占、不得为null、无未知字段，形状错误返回400，数值越界在文档层判为ErrInvalidEdit（Job failed）。

- `Rect`为点坐标闭区间`[x0,y0,x1,y1]`，省略即整图。
- `smooth`：`Passes` 0..64（0或省略为1次），`Shift`改用反向平滑权；`randomize`：`Amplitude` 0..1024世界高度（省略为64），每点增量`(j×6.4−64)×A/64`，j取现有随机源`Range(0,20)`；`offset`：非零世界高度，|v|≤4096。不适用当前Op的参数须为0或false。
- 语义等同笔刷一次stamp：每个pass冻结整轮输入后统一写回，再对矩形覆盖的块做与笔刷相同的坡度、层高与水限松弛，只写高度低14位。逐点门与笔刷高度准入相同，不放行的点冻结为原值后整笔重算，不整笔拒绝，回执`Job.TerrainGlobal{Op,Rect,Passes,Selected,Changed,Skipped}`。
- 一条命令一条历史，历史来源同高度笔刷；装饰物Z跟随并入同一历史；不主动刷新地形寻路。候选仍用原COW、同一事务和失败回滚，不按每点折算字节报价或历史容量拒绝；历史占用只作统计。整图与Rect使用相同作者语义。
- 维护按真实阶段顺序生成几何、荒芜与寻路结果，不再预扣寻路页、按Doc字节信用分笔或分档准入历史；既有实际工作量／执行顺序约束保留。保存前由worker补完未完成的真实WPM维护依赖。
- 刷刷刷原wpm与V3重派生差11712格，全部在可玩区上沿地形行248–250：w3i上沿补边为8，原wpm按补边5生成（推测改过可玩区未重生成wpm）。保存wpm按格增量写：打开时记每格派生基线与原字节，保存只写派生相对基线变化的格，其余格保原字节，旧带不编辑就不改，整图工具Undo后Dirty=false；尺寸／可玩区变化与原wpm缺失或无效时整份重派生。
- 调度表面的历史回放只置脏位，块重建与寻路留给维护；真实作者COW与整图净变化的Undo／Redo保持。

## brush.stroke 一次调用笔画合同

`brush.stroke`携`Command.BrushStroke`：与BrushBegin相同的笔刷参数（Tool、Size、Shape、Texture／Cliff／Water／Composite／Ramp、RulesID），不带StrokeID（手势身份为命令ID），加`Points`（1..256个，每点`World[2]`与可选`Shift`）。HTTP与MCP `v3_command`同一严格解码，带其它命令正文或StrokeID拒绝；原begin／stamp／end不变。

- 语义等同begin＋按序N次stamp＋end：一条历史；同随机状态下作者点、寻路、HistoryBytes与分开调用逐字节相同；revision推进次数等于有变化的stamp数。
- 任一点失败整笔取消、不进历史，revision、HistoryBytes与笔前Redo分支不变，作业返回该点的错误；已执行stamp消耗的随机数不退回，与分开调用一致。
- 回执同brush.end：`Job.Brush{StrokeID,NextSequence,Ended,Cancelled}`，`Job.Delta`为整笔净变化（BaseRevision为笔前），超256项按原规则截断；作业到最终revision新帧呈现后completed；同ID同正文重放返回Replayed。
- 文档侧整笔一次事务，中间stamp不各留memo、不各发布State；提交后各stamp的delta按序交给渲染，中间stamp不各等帧。
- 已知缺口：补交渲染期间发生失败且超出四项渲染尾的恢复能力时，recover仍可能报前缀不符；作者终态可保存后重开，但重开不保留撤销历史。中间Plan已不参与字节预算判断。

## R98 地面／崖表增换删合同

`terrain.palette`携`Command.TerrainPalette`，只含`Ground`或`Cliff`之一，一条命令一个操作、一条历史；HTTP与MCP `v3_command`同一严格解码（未知字段、null、其它正文拒绝）。ID为4字节数组，`Index`／`Replacement`取0..15，用不到的字段省略。

- 操作：`add{GroundID|CliffID}`追加到表尾；`replace{Index, GroundID|CliffID}`换该行定义，目标ID已在表内时拒绝；`remove{Index, Replacement}`要求两者不同，引用Index的点改指Replacement，下标高于Index的前移一位。地面表至多16项，崖表至多15项（崖型15为哨兵，remove不移动它），崖表只剩一行时不能删。
- 纹理笔刷遇表外GroundID且地面表未满时自动追加，与该笔同一历史；表满时拒绝。
- 读面：地面`GET /v1/terrain-choices?subject=ramp_materials`，当前行带`ListedPaletteIndex`，表外候选带`ExpectedAppendIndex`，`CliffTile:true`的行（当前崖型的GroundTile／UpperTile）不能replace或remove；崖表走MCP `v3_cliff_choices`，当前行无`ExpectedAppendIndex`，表外候选带该字段，只有`Selectable:true`可add或replace。
- 错误：ID不是Terrain.slk／CliffTypes真实行、开图时未冷备、表满、CliffTile行、场景未调度为ErrUnsupported；形状、下标、重复为ErrInvalidEdit。整表纯下标改动与高度改动均不按每点字节报价拒绝。
- 派生：点重映射走局部patch；地面行的可走／可飞／可建规则变化时重派生WPM；崖型含义改变的块按destroy、pathing、build重建崖模型。保存写变化的w3e表头与点；WPM序列化后与原成员相同则不进入写集。
- 崖表操作（含Undo／Redo）需要的崖GroundTile／UpperTile在同一作者Plan内按display同序预先追加进地面表，与崖表操作同一revision、同一历史；崖表历史项记前后地面表。
- 已知缺口：开图时已满15项崖型的图上崖表replace返回ErrUnsupported。

## R99 地图尺寸与可玩区合同

- `map.resize`：正文`MapResize{Edges{Left,Right,Bottom,Top}, Playable?}`。Edges为整数格（-480..480，正扩负缩）；Playable可选，为四边不可玩绝对格数，省略时各边不可玩宽度随该边增量平移（可玩区世界范围不变，钳到0）。
- `map.bounds`：正文`MapBounds{Left,Right,Bottom,Top}`，四边不可玩宽度，尺寸不变。
- 两者需DocID／ExpectedRevision，正文独占、四边必填、null拒绝；HTTP与MCP `v3_command`同一解码和队列。`GET /v1/state`的`Document.Map`给`Tiles, Center, Unplayable, PlayableSize, CameraBounds[4], BoundsKnown`。作业回执`Job.Resize`含新旧DocID、前后MapInfo、删除计数（DOO、特殊、单位、区域、镜头）、裁剪区域数和改写成员；无变化时Noop且不换文档。
- 两个命令都走整场景冷重建：候选文档经与Open相同的准备和安装路径，得到新DocID、revision 1、空Undo/Redo（与经典WE一致）；安装成功前旧文档、场景和历史不变。笔刷规则按新成员重算。
- 尺寸限制：每轴32..480格、可玩区至少9×5，新原点须通过`cliff.CompileLayout`，W3I须可读；不要求32的倍数。

| 成员 | 规则 |
|---|---|
| w3e | 新角点复制最近旧角点（清坡道位）；0x4000按四边不可玩宽度重写，最后一行／列清零 |
| w3i | 只补镜头边界、补边与可玩尺寸（HiveWE公式，三张实图原值可复现） |
| doo | 新图外条目删除；特殊尾按左／下增量平移，按原点格过滤 |
| Units.doo／w3c | 图外单位、目标在图外的镜头删除 |
| w3r | 区域裁到新图内，裁空的删除 |
| shd | 按4×格分辨率平移，新区域无影子 |
| wpm | 按新边界整图重派生，图外不可走／飞／建 |

- 脚本：war3map.j与`scripts\war3map.j`只改`main`里第一处`SetCameraBounds`的八个数字字面量（W3I新镜头四点按原序外扩X 512、Y 256，`GetCameraMargin`等表达式不动），实际变化才进写集；`Job.Resize.CameraScripts`列出改写的脚本，`ScriptNote`写明未改原因（无脚本、找不到WE生成的调用、已一致）。八个参数逐个解析，负号可与数字隔空格（DotA写作`- 7552.0`），连同负号一起替换；值不变的字面量保留原写法，原为负数时沿用原负号写法。
- 起点：W3I玩家起点或Units.doo `sloc`落到新可玩区外时提交前拒绝，报错写来源、玩家号（WE从1编号）、坐标与新可玩区；通过时三处坐标不变。

保存只写实际变化的成员加wpm。未做：脚本里按坐标`CreateUnit`的预放单位不随缩图删除改写，小地图与预览图不重生成，特殊装饰物只按原点格过滤，扩出的地面变体沿用边缘角点（不随机）。

## 编辑R100 显式影子烘焙合同

`shadow.bake`只带DocID与ExpectedRevision，HTTP与MCP `v3_command`同一解码和队列，按当前地形与全部DOO重算整张war3map.shd（每格4×4，值0x00／0xFF）。

- 一条命令一条历史，Undo恢复烘焙前SHD，文档Dirty；结果与当前SHD逐字节相同为Noop、不进历史。普通地形与装饰物编辑不自动烘焙，SHD保持上次烘焙或原包的值。
- 回执`Job.ShadowBake{Width,Height,Casters,Skipped,Shadowed,Terrain,Doodad,Changed}`：Terrain为地形自遮挡像素，Doodad为仅被装饰物遮挡的像素，两者之和为Shadowed；模型未就绪的dshd类型计入Skipped。`ChangeSet.Shadow`给像素净变化（行主序Index、Before、After），超过256项按既有规则截断。
- 算法（V3政策）：光自西南（方位225°）、仰角正切0.58；地形按角点双线性可视高度做对角地平线扫描；dshd装饰物（profile.ModelShadow）取所选模型bind pose全部三角，按RuntimeAngle与缩放摆放，沿光向剪切投到地面后光栅化，与地形结果取并。destructible固定bshd不属本域，仍由渲染端独立叠加。
- 保存只在当前SHD与原包成员不同时写war3map.shd；map.resize／map.bounds平移当前SHD。渲染端只翻SavedSHD位并局部重算强度、接缝平均与chunk贴图，Recover与checkpoint回放同链。
- 与WE所存SHD逐字节一致约97%；原图SHD全零（WE未计算）的图烘焙后会明显变暗。

## R95 普通DOO地面Z合同

flags&4（固定Z位）为0的普通DOO条目，Z始终取所在XY的地面高；固定Z条目保持作者Z。地面高与渲染同一套H7规则和格内对角线插值（`fx+fy<=1`取左下三角），不含水面；绑定Native的文档经本事务之后的Native视图取值。

- 地形作者变化（笔刷、raw `edit.Height`、special.edit）：受影响格所在空间桶内的普通DOO条目随新地面，记入同一历史项，Undo／Redo回放保存的前后值。高度变化的影响半径为一格，坡道位或层变化为三格。本事务已显式修改或删除的条目、对象政策不放行的条目不动。
- `edit.Add`／`edit.Update`的`Position`接受`[x,y]`或`[x,y,z]`，其它长度和null拒绝。更新后flags&4为0时Z取地面，给出的Z不用；为1时三元用给出的Z，两元在Add取地面、在Update保持当前Z。图外XY没有地面，按给出的Z（两元为0或当前Z）。同一请求ID下`[x,y]`与`[x,y,0]`指纹不同。
- 新放置装饰物省略Flags时默认2（原6）。冷开直接读文件Z，不按地面覆盖；IceCrown原图5819条非固定条目文件Z与地面差全部小于256。

## 编辑R92 变体与低位Flags合同

[当前合同](R90-KKWE-EDIT-SCOPE.md#r92当前施工合同2026-11-05)在现`Edit.Update`完整变换参数上追加可选`Variation *int32`与`Flags *byte`；省略保原值、null拒绝。Variation非负并须由既有`profile.prepare`准备；Flags输入0..7，只替换作者byte低三位，保原高位。指纹包含存在性和值，宿主队列深复制指针；沿现换源、局部派生和时钟，不增第二队列或GUI编辑控件。

HTTP／MCP Add省略Flags／Life时以`PlacementSpec.UseDefaultFlags`／`UseDefaultLife`传递意图（均`json:"-"`），宿主解析为已准备profile默认并清除后才入作者事务；显式0不等于省略。公开新Add.Flags为0..7，Add.Life仍受原默认门约束；Document内部byte构造合同不变。不增加Update.Life、生命跨0或死活运行行为，既有静态数据和显示保全。进度及实际来源只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## R91 对象类型目录与按需准备合同

[当前施工范围](R90-KKWE-EDIT-SCOPE.md#r91当前施工合同2026-11-05)为现HTTP／MCP补`GET /v1/object-catalog`分页读面与`profile.prepare`命令。目录只保类型元数据，不等于可编辑profile；`Command.ProfilePrepare`含`TypeID [4]byte`和`Variation int32`，沿当前Doc／ExpectedRevision、generation及命令ID语义执行。准备完成不增加作者revision／历史，不伪造呈现票据；后续`edit.Add`仍由真实新帧承证。

sceneimport只解析选中类型及直接依赖，返回不修改旧体的Prepared候选，保地形／规则准入与未改资源；manifest只追加已准备profile。renderer的`PrepareObjectResources(InitialScene)`在现GPU owner线程事务式追加纹理、模型来源及固定影子，不替换现Scene／对象／token／时钟／flight。宿主只追加寻路规则、FX及播放资源目录，提交失败保原作者与旧资源；不从原WPM反推新贡献，不全图重建。实际来源、测试与保存冷开边界只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

同Doc暖恢复继承原作者Manifest身份，保恢复后下一次profile追加的CAS连续；资源依然沿现来源一致性与完整恢复检查。准备后的完成Job不含作者／呈现票据，命令重放沿既有新Job标记Replayed的语义，不把Job ID相同作为协议要求。

## R86au V3仅场景初始化合同

[实施计划](R86au-SCENE-ONLY-IMPLEMENTATION-PLAN.md)定义Host.RequestSceneOnlyRendering() error显式预初始化请求：V3在原关闭defer安装后、container.Run前调用；Host沿现renderConfigMutex，GPU已有效／GPUApplication已有instance时拒绝。instance初始化复制固定sceneOnly，不在运行中切换或存进临时swapchain；未请求默认false、原初始化路径不变，不扩Options或环境模式。

仅请求者跳FontCache.Init／SetupLightMaterials预热及初建／有效重建中的独立legacy Color／Depth／FrameBuffers。cache构造／SetupCaches、SetupRenderPass、真实Images／views／sync／UBO／fallback／Scene提交与原销毁／旧flight链保持；水／透明／地表对象阴影仍用原Scene资源。资格限当前无Host.Drawings／字体消费者的V3；自定义stock或未来legacy消费者须重审，不能靠运行中补建。作者／Key／编辑／Save合同不变；阶段只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## R93 Scene深度目标格式合同

[R93计划](R93-DEPTH-PRECISION-PLAN.md)将本批共同Scene目标深度请求设为`gpu_types.FormatD32Sfloat`，只改`buildView`的附件格式；首建、resize与恢复沿原同一入口、能力失败和旧flight退休。camera／Near／投影及native矩阵、全部材质depth／透明／排序、清除与布局／生命周期保持，无新API／模式／回退／FW或pin改动；实施与验证阶段只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

原R28交付的Game1.27主设备D16申请及历史oracle的D16字段保持为形成时证据；新产品为用户视觉近似目标选择32位，不宣称原机物理精度或旧GPU矩阵已重验。只适配当前执行代码对真实target的格式合同，原JSON／gold／expected pixels／报告不改。

## R113 PRE2候选首写隔离合同

[R113计划](R113-PRE2-COW-PLAN.md)只允许WarmClone三粒子数组的backing延迟到首写分离；目录／model／emitter可写头独占，source／clone双向、sibling／再clone各自首写都隔离。spawnCount与非空live步进在首次写之前保原len／cap完整分离；增长直接沿原完整新三数组路径获独占，释放／nil及只改头的skip不复制旧backing。私有所有权标记不入逻辑摘要，RNG／slot／Stage／TTL／运动及旧snapshot值不变，不把Step(0)或publish泛判只读。

原R113计划中的2×Cost、baseBytes、current＋base、增长峰值与Narrow字节准入现已退出执行链；实际条数／工作量策略、首写隔离和GPU长度边界继续适用。global／pose／作者／Close各候选失败隔离保留，旧冻结快照仍复制粒子值，失败不回滚此前独立接纳的globalStep。实施与验证仅见[当前状态](CONSTRUCTION-PLAN.md#当前状态)。

## R112 PRE2页映射流存储合同

[R112计划](R112-PRE2-STREAM-PLAN.md)仅将PRE2页的GPU几何消费改为HostVisible＋PerFlight SceneBuffer／SceneUpload及binding9 vertex pulling；每unique vertex按Position3／UV2／Color4的9个raw word与原WORD解析索引保位型，空Geometry direct run保原triangle／顺序。112B push仅复用state.w，原arena／quad数学／hash／材质／光照／clock不改，weather继续旧标准顶点shader／SPV；无公共API／FW变化。

每页独立stream Ref和CPU Source；Source直到原CPU lease归还保持不可变，页仍须released＋finished双门才重写，PerFlight不替代同primary不同token的正文隔离。固定完整cap上传／尾清零，内容版本不能以sample／token代替；新Ref／range纳binding身份，增长／resize／失败／Close沿原owner与旧flight退休，零quad不提交旧draw但不强退busy页。

真实MaxStorageBufferRange分块保全部triangle及原序；容量按cap(Source)＋FW shadow cap＋SceneMaxFramesInFlight×GPU buffer cap纳held／恢复辅助账与旧＋新增长峰值，物理映像懒建也不减已知份数，仅driver头／对齐／驻留另列。一次核峰值后分配，无二次预算回退；不承逻辑payload即RSS／VRAM，不预报收益。实施及验证只见[当前状态](CONSTRUCTION-PLAN.md#当前状态)。

## R111 成功呈现FPS度量合同

[R111计划](R111-RENDER-FPS-PLAN.md)仅在`render.Status`增加`RenderFPS float64`、`PresentedFrames uint64`，现状态读口／GUI复用，不加API路由或FW字段。成功SceneFramePresented且SceneError=nil、含本renderer.sceneID真实包时，每宿主回调累计一次；同回调多packet只1，同token／姿态真实重呈现继续计。失败、无scene／异Scene、关闭后不计；与原progress／lease／回执循环独立，非pose／token／GPU完成／scanout计数。

首真实present立单调采样基数，后续elapsed≥1s按累计差／实际秒更新约1s RenderFPS；Status／FrameStatus查询只给副本，无场景／未采样／Closed／Suspended／PresentationPending或末present超1s返回FPS0，不推进累计／基数。累计按renderer／Status.Scene生命周期，新renderer从0，作者／view／环境／暂停不重置累计；暂停切换／pending(true)仅清FPS与私有采样起点、保累计，恢复首present重立基数；Close保最终累计／FPS0；旧身份／完成／错误／页退休合同不改。

GUI只读RenderFPS，沿现200ms刷新在版本后、工具前固定一位小数，无效采样0.0；原标题状态保留，不加编辑控件／计时器／提交。正常性能窗口以同Scene累计差／真实单调时长算成功呈现FPS，Token／pose另列；公平场景／配置／预热与采样开销如实标注，pprof运行不冒正常值，成功Present不等GPU timer／显示器扫描。旧报告不追算、无本轮优化收益承诺，阶段只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## R109 普通DOO通用声明绘制资格合同

[R109计划](R109-DOODAD-DECLARED-VISIBILITY-PLAN.md)以共同NodePose同次parse保存的raw MODL值与nil安全`RootExtent() (ModelExtent,bool)`保Game／Legacy纯FX物理共享；`GameModelDefinitions`／`ModelAsset`的`HasRootExtent`／`RootExtent`按值穿result／body／canonical／命中／source／catalog及恢复，不拆cache、重复parse或改ABI。头原位型纳同源与CP完整性；无头保原绘制域，不补零／排序或以GEOS代声明。

`Object.DoodadVisibility`只标Game普通DOO来源，doodad／destructible自身GEOS／PRE2／RIBB同门；signed EffectiveScale沿原DOO轴×定义缩放，World平移回XYZ，无旋转基反解／abs／重复字段。ShadowOnly原跳主draw优先，非普通同源、unit/item、shore、派生及flattened灯／clock／模拟不扩。完整采样校验后按既有q20／q24资格筛自身，随后仍执行finish，GEOS实际盒晚裁剪仍在；对象bool纳缓存／CP／摘要，失败保旧view／frame／packet／lease，R107 arena所有权／cap与旧GPU页边界不改。

普通声明门有独立静态依据，实际D041声明正序，不设消黑门或具名隐藏。普通DOO的World由`sceneimport.ObjectFor`统一按T*S*R生成；signed EffectiveScale、声明盒和来源位保持原合同，冷建／热变换／历史／暖恢复共用同一入口。已交同实例矩阵及黑色遮罩成因见[D-01](RENDER-BEHAVIOR.md#普通摆放世界矩阵次序)。不复刻空间列表／停tick，不承原机最终成员或总体内存净省。实施／实际验证只见[当前表](CONSTRUCTION-PLAN.md#当前状态)，旧R108形成时原件不改。

## R106 chunk族局部灯格缓存合同

[R106计划](R106-TERRAIN-LIGHT-CELL-PLAN.md)仅将逐chunk排名cache替为`cells map[uint32]localLightSlots`。起始角点XY／盒高中值仍是首query原receiver；XZY只以X、Z各经`floor(f32(f32(512+axis)*0.0009765625))`取格，再将两轴uint16打入uint32完整键。同格首个真实chunk按原`choose`与`max(unit,terrain)`冻结八槽以内完整前缀，后续chunk共享；不按8191桶号混合不同格，高度不入键。

Terrain／Unit各取自身`8-DNC方向灯数`，评分／稳定源序与4096灯保持；`words`／`rows`仍逐chunk追加16B行，保16384行、独立count、旧前缀及PerFlight。每Prepare新建`localLightFrame`刷新cache，旧packet／capture只用自身冻结输入；模型／FX所属实例锚不扩，未复刻全原生共享collector或灯池代数stamp，不称纯帧号。无新公共字段／shader／ABI／API／producer，实际阶段只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## R103 DNC两键PROFILE读侧合同

[R103计划](R103-DNC-PROFILE-PLAN.md)只为`[Misc]ScaledAnimTime/DayHours`定义首token标量：公共INI单次遍历对这两键保首见，引号内逗号不拆、重复section不重置；显式空也是已存在的坏winner，不能用后声明修补。其它Misc键、其它section的旧冲突错误及TerrainZFog值链保持，不泛化整个Misc或全局放宽parseINI。

基础四源依Units\MiscData、UI\MiscData、UI\MiscUI、UI\SoundInfo\MiscData顺序首值胜；其后Units\MiscGame、war3campaignMisc、war3mapMisc逐键覆盖，缺键才保低层。沿现profile／read／record和完整来源，不增加常驻目录或再建解析链；坏读、非有限、缺必需键及DayHours≤0保持原失败，不回退低层／后token。

实际Config仍进入原DNC定义／Key和冷收据；同Doc恢复按既有完整源及Config位比较复用，新Doc按原身份重建。公开Prepare之前的ReadOpenRules／brushRules／misc也适用相同两键准入，不能只修末端helper。序列选择、小时／global时钟、CLight、Fog消费、API／ABI／版本与保存链均不扩；当前实施／验证只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## R102 普通LITE Type与方向合同

[R102计划及设备层更正](R102-LITE-TYPE-GATE-PLAN.md)据已交writer纠正原全点光政策：raw采样私有point取Type==0；Type0沿共同NodeWorld×pivot含平移，非0直接Point=false及{-world[6],-world[7],-world[8]}，不加t／pivot、不归一化，不新增枚举拒绝。色／两强度／五轨／visibility、共同节点、DNC专用入口与R101 owner槽保持。

LocalLightCompilerABI 2→3沿原定义域／ABI盐纳Key；sceneimport现canonical保实际Key／CompilerABI，Quote及typed账用原聚合／Info.RetainedBytes，app保Point并仅XYZ→XZY一次。renderer在原设备pack循环将每盏非Point非零方向单位化一次后入原GPU灯表，保input与冻结raw记录；零向量保原ambient语义，Point位置／色强度不变。此设备层依D3D9方向变换规则，与raw Sample不归一分层，不用raw长度放大N·L。

无新公共字段／API、shader／FW、存储或预算域；旧packet保自身raw与设备字流，不回查活动输入。r0 blue255仅原V3实现验证，设备规范目标为blue159，实际来源／r1验收只见[当前表](CONSTRUCTION-PLAN.md#当前状态)；旧R89c记录及原R102计划主体不重写。

## R101 PRE2／RIBB所属模型局部灯设计合同

[R101合同](R101-FX-LOCAL-LIGHTS-PLAN.md)沿现同帧LocalLights／模型slots给PRE2与RIBB补局部受光，普通、岸浪、附件、SPN与PREM子实例均按效果自身owner取槽。复用Unit DNC占槽后的模型预算，八槽直接push，不新增／占用chunk行或扩cap，不逐粒子／emitter／条带点重选；纯FX无GEOS不因此缺资格。此为V3视觉近似政策，原生FX不独立选灯不等于所有递归提交始终继承最初父模型灯组。

保现`requested & ~disableMask` bit0、PRE2自有材质与RIBB逐层Unshaded门，全局关灯／无灯及原DNC行为不变。PRE2保NativeCamera／正交View门、projection×VIEW quad／normal／geomhash，96B push追加uvec4至112B、state.z=count；RIBB用现world顶点，32B追加uvec4至48B、textureState.z=count。PRE2每页64B正交inverseView UBO用binding8恢复world点，逆与origin从冻结View求而非Eye，binding7沿现world灯表；64页／4KiB仅逻辑payload上界，PerFlight的实际复制／对齐、资源头和driver另计，不作GPU物理上界。沿原page预算、owner Destroy／退休，不扩descriptor系统。weather只适配112B布局、slots／count0和合法7／8绑定，保cfg9不受光；内部GLSL／SPV同步，无公共字段或输入API变化。

owner槽、灯表和view同帧冻结，旧packet／flight只用自己的前缀、页、绑定及push；不借未来capture或活动clock回填，预算与资源真实退休沿原链。sceneimport／app／纯核输入已有，不新建producer／灯池／模式；源审、实际GPU和正式图分层，实施／验证状态只见[当前表](CONSTRUCTION-PLAN.md#当前状态)，旧R80／R83范围不回写。

## R99 动态UBR局部受光一致性设计合同

[R99计划](R99-DYNAMIC-UBER-LIGHT-PLAN.md)仅让GroundSplatUber的私有mesh保存本次实际裁剪覆盖cell中心归chunk的lightChunk，append调用现terrainLightWorld后保Atlas。static／dynamic各用原实际覆盖、采用同一归chunk公式，不改mesh／nx／UV，不承相同矩形跨chunk一定同灯。保R97同chunk一次max排名、Terrain前缀与冻结行，不强拆或改评分／衰减／分域；Atlas、+1高度偏移、一run、出生／层顺序及原页／旧flight生命周期保持。无灯／全局Lighting关闭保原零灯行为，SPL／FPT及水上分支不装新局部灯，原+2／pass／UV保持。

这是V3静／动态UBR一致性政策，不证明C14原机逐记录灯状态，不将work72 R01一揽子建议授给SPL／FPT。现producer的LocalLights与GroundSplats已同帧冻结，CP／恢复沿原链；无新公共字段、API、shader／SPV、ABI、FW或缓存框架。阶段及实际验证只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## R98 水面ObjectLUT消费恢复设计合同

[R98计划](R98-WATER-OBJECT-LUT-PLAN.md)据2026-11-04已交Game读取链更正旧“仅KKWE有ObjectLUT”结论：先逐通道`floor(depthRGBA*GlobalRGBA/255)`，再仅RGB逐通道乘ObjectRGB／255并截断，alpha保第一段；不合并两次除法，不将共享LUT端点alpha改255。旧R89g计划／报告／gold冻结，实施与验证只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

私有objectRGBForViewChecked共用现shade Object行2／3、index0／255 preview与冻结GroundView；Game+21E0 reader已证，而现ShadowEnabled映射仍为V3政策，BoundaryEnabled仍只控制Terrain行0／1，不据此宣称完整modelFog。S关闭只跳内部边界读取，末行／列与出界仍取row2／255，Lighting不等同S；model wrapper、nativeObjectCell、量化器及原typed未知门保持，groundWater影子alpha仍depth-only。

每实际水顶点私有保第一次Depth×Global后的4B基色，入digest／CP integrity与实际预算，slice共享去重；冷建／normal／scheduled候选用已有冻结view，合法CP新LUT／开关重绑只复制旧cache、按CP前缀view与旧顶点XY再查Object，不能以最终作者深度重建旧geometry或二次乘旧最终色。基色共享增量／候选峰值沿原银行，不改额度与调度；保原候选接纳／失败不发布，不写旧packet／flight，无新producer、公共字段、shader／ABI／API或恢复框架。

## R97 水面局部灯独立八槽设计合同

[R97计划](R97-WATER-LIGHT-SLOTS-PLAN.md)保水面Unit DNC、地表／崖坡Terrain，各自局部额度为8减本域方向灯数；这是V3政策修正，不证明M39原生组选组。合法两源DNC可有不等方向灯数，既有producer与公开输入不扩；实施／验收只见[当前表](CONSTRUCTION-PLAN.md#当前状态)，封存R89d D1与旧报告不重写。

同chunk在原采样点／评分／稳定行序只排名一次，缓存两域较大额度的最多八索引。Terrain返回截断值副本并清超额packed位，保旧前缀／push正文；16B行首次含完整较大前缀，缓存只记低位地址，各receiver独立拼高位count。行只append，先后receiver／重复capture不改旧上传前缀；沿同modelFrame冻结环境／灯记录、sample revision、PerFlight与16384行上限。任一域零额度不锁另一域，水Lighting=false不请求行／两个push字段保持0；无灯与全局关闭保原无上传，有记录但零额度的原行为不扩改。不新增shader／SPV／ABI／buffer用途／公共字段或排名框架。

## R96 完成回调与恢复门合同

[R96计划](R96-RENDER-COMPLETION-PLAN.md)沿原Scene／Token／Revision／View／ViewEpoch精确身份，将已证GPU完成的ReadbackFailed接入lease finished门；released与finished仍须齐全才归还非nil GPU页，顺序无关且幂等。标记仍先于progress查找，已删progress的旧回调只可还页，不发布成功或改该capture已有失败；SubmissionFailed／未知状态不授finished，沿原Close teardown。

首个RecoverRequired全局记录的完整身份／提交／错误保至旧renderer关闭，后续setError／failFrameLocked非fatal不降级；每capture仍记自己本次错误。普通／调度Apply及SetSuspended成功尾只清非fatal，成功帧不撤恢复门。已有fatal的SetSuspended会被ownerReady拒绝，本批处理的是入口检查后实际回调窗；首Open无合法旧packet，原clear保持。真正替换renderer后才从新实例空错误状态恢复；不新增API／flag／恢复框架，作者、旧flight、时钟、材质与排序不变。实施／验收范围只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## R95 PREM粒子子模型自身组件合同

[R95计划](R95-PREM-OWN-EFFECTS-PLAN.md)将模型路径PREM粒子子实例的GEOS／PRE2／RIBB／ATCH／嵌套PREM／LITE及纯FX根接入现共同消费者，沿原Game聚合、真实来源、加载栈切环及资源预算。纯EVTS／SND不凭metadata授PREM可绘资格；新PREM槽及其下树不自动注册视觉或声音callback，多层SPN不扩。实施／已验范围只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

slot首次物化构造，ModelInstanceID／Generation1跨死活复用；PREMSpawn三词→仅首次construct及附件种子→Picker至多两词，无有效SEQS沿现0词。复生不clone／重抽seed／清池或ring，只选随机序列并以当前timeline重锚；ownFX首发表FrameStart／delta0、不补startAge／死期，原粒子物理预积分保持，附件与嵌套PREM同样重基是V3钟政策。所有物化slot与树始终保有／计费，活槽及原可见门才进derived／draw；父池退出／DocClose退树，旧包保持。

child默认白DefinitionRGB／Opacity255，冷profile不传parent.teamColor，unset沿原来源合同，不造默认队色；源材质／贴图本色保持。父alpha0／隐藏／未pose门不因未证语义放开，普通／岸浪／SPN外观政策不改。PREM-origin附件沿中性root继续原KATV与World；来源为实例的私有拥有关系，不按asset path猜，同源ordinary附件仍走原callback。过滤接点是prepareEvents的initialAttachments及late prepared两个循环，ParentKind仍derived，无新公共DTO或模式。

只前移现eventFrame初始化，普通／岸浪／ATCH／SPN的PREM入口共用唯一system候选、CRT、ID／prototype目录与bank；NoEvents不重建frame。实际晚生RIBB在构造付费／实际根登记后另付QuoteUpdate／work／scalar／LIGHT／附件及snapshot增长，再Narrow后同帧publish；已付NodePose不重复收，预留转actual不双扣、不回扩。冻结收据含实际candidate Cost及最终binding目录，含已构造未pose的晚生FX；R92e两直接expected各补其一个binding的128B。旧clone与新slots／树、目录、随机、快照、可信名单在唯一接纳点一起发布，失败只退本次pose候选／CRT，保此前独立已接纳globalStep的基线；不造预算族／核心API／renderer字段。

## R94 SPN出生动作选择合同

[R94计划](R94-SPN-SEQUENCE-PLAN.md)只将SPN出生选择定为有效序列索引0，现无有效SEQS时仍以-1保持原零跨度／一帧静态政策；所选值同写模型sequence／sequenceStart与出生anchor，finished按该序列跨度退休。所有GEOS／PRE2／RIBB／ATCH／PREM／LITE及现EVTS provider共用此点，RIBB首publish仍原迟帧并按所选索引seek，共同pose／快照／旧包生命周期保持。

modelPlaybackDefinition及各Info.DefaultSequence仍保原Stand默认，普通／岸浪／附件动作与PREM粒子随机挑序不变；无新字段／API／key／ABI／预算／renderer接口。此选择不授权多层视觉事件或PREM粒子自身新效果树；实施与限定验证只见[当前表](CONSTRUCTION-PLAN.md#当前状态)，旧报告不追改。

## R92f Game无网格可视提供者合同

[R92f计划](R92f-VISUAL-PROVIDER-PLAN.md)扩Game模型的实际消费者集合：原GEOS／PRE2／RIBB／ATCH／PREM或真实LITE、VisualCount>0的EVTS可提供可视贡献；SPL／FPT／UBR／SPN沿现分类，纯SND／unknown仍拒，不以Events非nil或EventCount冒视觉资格。一次完整parse／共享needed／祖先及同源NodePose保持，Legacy／target／版本门与专用DNC入口不扩，不造GEOS。此合同的实施／已验范围只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

唯一新增纯核公开口为`LocalLightDefinition.Sequences() []ClassicSequenceInfo`（nil安全，复制返回）及`LocalLightDefinitionInfo.DefaultSequence int32`，默认取同次shared.defaultSequence；Events沿已有Sequences／Info.DefaultSequence口。C序列数取len，普通、SPN、附件共同pose与原clock消费同一metadata；Life0／Death资格补两类，不加第二时钟。仅纯LIGHT无原五类及任何EVTS时补共同NodePose retained，LIGHT＋EVTS由Event既有口径承担根，其余混源保持原计费；沿原预算，ABI／旧五类key／默认时钟不变。

C新纯provider限定Game-only缓存；每次命中前仍真实Read及正文来源SHA／长度／格式，SourceKey覆盖实际请求／域。Light body已有字段与命中取回保持，只补只有LIGHT时的复用／保存资格；同根核验纳Lights，canonical纳真实provider Key／ABI与已有有序资源。只对新无五类provider补cold目录／来源账，不重划旧混GEOS预算，坏段／坏读／坏值及typed拒绝／失败零发布保持，不跨Prepare建缓存。

普通提供者沿现scalar节点目录，生成实例借原独立anchor／共同pose／late报价／退休；不为这两类另扩普通FX d.objects，不扩PREM粒子子效果。B的实际消费者门、Game NodePose候选和cold recovery报价同认真实provider，保完整Asset／Source／root及漂移拒绝；零GEOS目录／恢复格式、LocalLights／GroundSplats冻结提交沿现链，无新DTO／shader／管线／FW。LIGHT若照灰网格，后者是独立receiver，不能充提供者几何资格。无新增作者／Save writer。

## R77 附件模型与共同姿态（计划合同）

[R77计划](R77-ATTACHMENT-PLAN.md)与[根裁定](../tmp/r77-attachments-20261031/root/interface-decision-r0.json)明确非空ATCH.Path真实child／正常嵌套，空Path仅挂点，纯ATCH父不造几何；根已审定并授38路径完整实现，以下合同尚待实现与集中验收，不冒当前已画。

Game冷body预扫预付后唯一调用`mdx.CompileGameModelNativeKRTX8(source []byte, options ClassicCompileOptions, budget RibbonCompileBudget) (GameModelDefinitions, error)`。固定结果Classic／PRE2／Ribbon／Attachments／Lights／PREM／Events／NodePose；一次完整parse后from-Model核共享同一个NodePoseDefinition指针，不再各编一份后覆盖。缺消费者为nil，坏段不当缺段，纯空挂点也有真实metadata；原Target／版本／native8／Legacy门与DNC入口保持。仅普通Game实际含ATCH槽的needed计划追加game-attachment-needed-v1／源序roots，无ATCH与DNC原key保持。

AttachmentDefinition的Info含Key／SourceSHA、CompilerABI uint32、Format／Target／SourceVersion、Slot／SEQS／GLBS及compiled计数、DefaultSequence／CameraDependent／Dependencies／RetainedBytes。CompilerABI由新attachment.go的AttachmentCompilerABI常量给定（初版1），C纯ATCH canonical从该Info取consumer ABI，不借ClassicCompilerABI；Info.Key仍为独立附件tag／真实源／共同pose。Slots／Sequences／GlobalSequences给自有副本，NodePoseDefinition给共同不可变根。`AttachmentSlot{Ordinal, NodeIndex, AttachmentID uint32; Path string}`保源序；`AttachmentSample{Ordinal uint32; World ClassicMatrix48; Visibility float32}`由`Sample(pose *NodePoseResult) ([]AttachmentSample,error)`回本次自有slice，只借同源已发布Game pose的NodeWorld／Time／GLBS，不自行Prepare或证明外层事件身份。`SampleQuote() (resultBytes, workspaceBytes, workSteps uint64, err error)`沿现票据先付后分配；缺轨／compiled0／当前序列无键按V3政策raw1，A不持新时钟／native left／F。

render.ModelAsset加`Attachments *mdx.AttachmentDefinition`及`AttachmentModels []AttachmentModelBinding`，binding为`SourceOrdinal uint32; Asset AssetKey; SourceKey LogicalSourceKey`。按源序只绑成功非空child，冷校验核实际模型／Source全目录，拥有副本并参与身份／恢复报价；不新增DerivedModelFrame字段或假三角。body cache不存颜色绑定，canonical含有序child Asset／Source，RuntimeSourceKey仍父实际源；R75有效色逐层传给child自己的三贴图绑定，不继承父纹理覆写。

每父每事件只一次共同NodePose供四消费者；child复用现playbackAnchor，首次取实际发布timeline，独立Stand／默认有效序列。AttachmentSample.World已含父World，展开后不重乘父／DefinitionScale／pivot；DerivedModelFrame与observer才一次war3ModelWorld换轴，EffectiveScale只作列长normal提示。按[R92e](R92e-SPN-ATTACHMENT-PLAN.md)扩普通根→原岸浪根→SPN出生顺序，各树源ordinal稳定DFS；DrawnShoreInstances与shore身份／family仍只取岸浪子集。普通移动保child身份／anchor，隐藏保状态；删除／换代退休，Undo按现add生成新child，不复活旧FX；独立SPN树不随原作者父Move／Delete重建或销毁，只随自身finished／Doc退出退休。同Doc暖／重送只Reframe，不重积分／抽随机。

finite raw KATV先clamp[0,1]，effectiveOpacity按`byte(float32(parentEffectiveOpacity)*clamped)`逐层截断（255×.5=127，再×.5=63），同byte给scalar与Appearance，不重复烘焙RGB。KATV<=0、祖先附件隐藏、父有效Appearance.opacity==0或本级effectiveOpacity==0时排除DerivedModels／PRE2DrawModels／RibbonDrawModels，逻辑ID／generation／clock／pose／FX继续；GEOA／KMTA自身透明不等于全父隐藏，renderer token不作稳定身份。非finite失败保旧接纳，中间值只承GEOS、FX连续全blend非首版前置。

R92e的SPN自身附件只在birth增量构造，旧普通／岸浪作者sync须保留存活SPN树；本帧已付费且可late接的GEOS／PRE2分支可出生发布，未报价RIBB模型及依赖其共同pose的下树按原迟帧边界下一帧发布。不得整树迟帧而漏掉无SEQS一帧SPN的静态附件，也不延长SPN原寿命。派生／可信bindings／两FX名单／快照／现有PREM和视觉EVTS在同候选闭合，沿原depth1与出生界，不扩PREM粒子自身子效果；任何中途失败不接纳目录、ID或随机流，不改旧包。

唯一新增纯核入口为`func (s *PRE2System) NarrowStepBudget(stamp PRE2ClockStamp, upper PRE2Budget) error`，仅同完整stamp的未接纳独占候选调用。upper非零项与当前options取小，当前零项可收窄为有限非零值，upper零保持；runtime／snapshot有效上限必须有限非零。临时预算复用checkBudget核emitter／particle／当前runtime＋原baseBytes，失败零写；成功只更新options.Budget，configuredBudget、baseBytes、stamp、目录、ID和RNG不改，不clone／回扩。snapshot限额只约束后续Snapshot，C须冻结前收窄。C在新树分配前合并旧roots／旧bundle、本帧实际RIBB候选、candidate prototype目录及未消费构造／发布预留；物理union去重、逻辑ID／代去重，混P2/RIBB一个model。预留转实际不双算，不重扣核心已计的旧PRE2；余额0先typed拒绝，不传零继承、不新造银行或用BeginStep代setter。

现EffectSnapshot仅加以下定长纯值；稳定DFS前8／有效前缀及显式截断，总数不截。8不是实际子树上限，World／Drawn不冒GPU读回；沿现Doc／Revision／Order／PosePublishSerial与完成票据核同事件，不增route／token：

```go
AttachmentInstances, DrawnAttachmentInstances uint64
AttachmentSampleCount uint32
AttachmentSamples [8]AttachmentObservation
AttachmentSamplesTruncated bool

type AttachmentObservation struct {
    ParentKind string
    ParentHandle editdoc.Handle
    ParentModelInstanceID, ParentGeneration uint64
    SourceOrdinal uint32
    ModelInstanceID, Generation uint64
    Asset render.AssetKey
    SourceKey render.LogicalSourceKey
    World [16]float32
    Sequence, FrameMS int32
    GlobalElapsedMS uint32
    Visibility float32
    Opacity uint8
    Drawn bool
}
```

ParentKind为ordinary／derived，SPN根及嵌套附件父均属derived，不新增枚举或观察字段；World是实际已接纳Y-up值，Visibility保本槽raw KATV。精确新定义与目录均先付后分配，隐藏实例也入roots／work，state/result逐实例、串行scratch按阶段峰值，inclusive Retained不冒唯一物理内存，不建预算族。Save无child／clock writer；冻结H＋Move(+128X)→Delete→Undo→Redo→Undo后的净写集为DOO／W3E／WPM，保其余units／模型贴图与未写成员，实际字节由独立审计判定。跨SaveAs不强等逻辑键，当前阶段只见施工表。

## R76 Game无BONE的WORLD预览政策

[R76合同](R76-NOBONE-PREVIEW-PLAN.md)仅对明确`ClassicNodeGameArithmetic`且实际BoneCount0的GEOS复用现`ClassicNoAnimationTree`→实例WORLD。蒙皮路径选择语义为`HasAnimationHandle && (BoneCount != 0 || NodeDomain != ClassicNodeGameArithmetic)`；有BONE及Legacy／其它原域的严格绑定检查不变，不从材质域、版本或文件扩展名猜Game。

资源入口`i.model`明确选择GameD3D9／true，`i.modelRequest`仍为显式Legacy／false，exact参数不是Game开关。旧`CompileClassic`与`i.modelRequest`无Bone负控完整保持；同父主另加`i.model`正式Game WORLD＋FX正控，不借本政策改变Legacy行为。

Game骨0时源MTGC／MATS／GNDX仍保冷导出，但不作蒙皮；不伪造Bone／HELP palette、不清HANIM。原材质／GEOA／TXAN／NodePose、HELP的真实PRE2／RIBB及现时钟／global保持。无新字段／API／布局／ABI／key／tag；原成功定义不变，旧拒绝候选无成功Definition可迁移，不建alias。本项是V3覆盖政策，不能把471DB0或空MTGC从全局palette取输入的事实解释成原生WORLD已证。

资源、作者／暖恢复／Save沿原入口，无新增公开World读面。`/v1/placements`回DOO作者全值，playback现Handle／Asset／Source／Sequence／Frame不冒DOO render.World；实际WORLD由真实生命周期测试读scene／renderer对象，HTTP由资源／锚、完成receipt和聚焦PNG承证。DOO PositionZ按R95地面Z合同派生，暖保资源／时钟／尾，Save保原DOO／模型／纹理；不增D02 writer合同。[0.17.50限定验收](ACCEPTANCE-0.17.50.md)只承本政策与闭环，原DotA三条LOSBlocker不作NoBone具名漏例，当前路线只见施工表。

## Maintenance并集的已付工作区

[R76追加合同](R76-NOBONE-PREVIEW-PLAN.md#6-2026-10-31追加维护并集的已付工作区修复)区分并集工作区不足哨兵与实际owned正文：旧`memoryUnion`／`OwnedUnionBytes`／`NewOwnedBytes`无grant，仍守8MiB。新私有`memoryUnionWithWorkspace`只消费本次已付实际workspace；导出`cliff.NewOwnedWorkspaceBytes(before,after *State) uint64`给报价／Max，`cliff.NewOwnedBytesWithWorkspace(before,after *State,workspaceLimit uint64) uint64`给测量／Max。overflow、32768表满、少付和alias规则保持，Max不作实际正文量，也不能靠无限workspace参数绕过预扣。

schedule的并集checkPeak与最终Retained仅用本次预检已付workspace，原24MiB同时峰值总cap不变。Maintenance且并集quote＞8MiB时，Doc用`after.Cost().OwnedBytes`新增正文安全上界，加bnew／meta、既有Native端点／compact及该workspace，在原32MiB预算逐项预扣后才测量。此M路径delta grant保持；有预算Author／Composite按下文§9传真实新增上界，raw无grant入口仍守原默认边界。

### 单根封存与后置Bind

[R76单根补充合同](R76-NOBONE-PREVIEW-PLAN.md#7-2026-10-31追加maintenance单根封存与后置bind信用)以M栈内瞬时回调接通真实单根计量。State新增私有`freezeMemoryWithWorkspace(check func(uint64) error) error`与`sealWithWorkspace(check func(uint64) error) error`；旧void入口以nil保持默认8MiB。先沿现stage upper／checkPeak预扣freeze票据和目录元数据，再在动态map的make前将真实single workspace quote交回调核预算，成功才分配并填真实owned；overflow、Max及预算拒绝沿原错误链返回，不能把Max当正文或填预算上界冒实际值。

topology私有`prepareTopologyWithSealNative`将M栈内sealer传至next封存，原public／default与costWithin不变。schedule保原guard，并将checkPeak、topology、freezeStage、终态及coverage的全部freeze纳入同一已付链；原24MiB同时持有峰值、Native边际与目录收费不变。

后置绑定`cliff.BindSchedulePathingWithWorkspace(p SchedulePatch, keys map[ChunkID]Key, check func(addedUpper, workspace uint64) error) (SchedulePatch, error)`在新增clone／pageSet／票据make前先通过addedUpper预扣。M路径single quote＞8MiB时，以fullAfter安全上界、docLive、Native双根边际和真实workspace在原32MiB内核付；有预算Author按下文§9捕原真Retained＋addedUpper后再封，raw旧Bind保持nil／默认边界。回调仅当前栈内使用，不写入State／Work／Plan持久credit字段；共享去重与有限拒绝保持，无ABI／key／Root数或框架变化，不抬8／24／32MiB阈值。

### 宿主持有地形根的已付工作区

[R76 §8](R76-NOBONE-PREVIEW-PLAN.md#8-2026-10-31追加宿主持有地形根的已付工作区)新增`cliff.OwnedUnionWorkspace(states []*State) (uint64, error)`，先用固定32768项receipt表报价，不先make大map，保32根／冻结／Max规则；`cliff.OwnedUnionBytesWithWorkspace(states []*State, workspaceLimit uint64) (uint64, error)`仅用已付workspace测量。旧`OwnedUnionBytes`仍默认8MiB。

`editdoc.TerrainRootsOwnedBytesWithWorkspace(roots []TerrainBudgetRoot, check func(workspace uint64) error) (uint64, error)`与旧入口共用一次身份收集，用固定[32]Surface／[16]Blight／[32]Native目录；Surface＋Blight.SurfaceRoot顺序、alias与Native来源保持。真实cliff quote＋原2MiB先交回调，通过才测量；旧10MiB常量与无grant入口保持默认。

app既有恢复收费点将原parts＋upper＋真实workspace核原Instance 512MiB；纯held-root helper先合tailR／reserved／extra，再以原单根Surface／Blight、必要借根及去重Native摘要上界预扣并付workspace，量测后只加真实owned。两条现调用`prepareColdModelState`／`prepareRenderRecovery`及其签名保持；scratch不入owned／cache，也不加进tail.After。无新字段／阈值或框架，阶段与通过范围只见施工表。

### 有预算Author的完整封存链

[R76 §9合同](R76-NOBONE-PREVIEW-PLAN.md#9-2026-10-31有预算author的完整封存链)闭合topology next.seal、PrepareAuthor末seal、后置Bind两次seal、普通／Composite／NewOwned与water三段。cliff接口为：

- `PrepareTopologyWithWorkspace(before *State, in TopologyInput, check func(addedUpper, workspace uint64) error) (*TopologyPlan, error)`。
- `PrepareAuthorWithWorkspace(before *State, in TopologyInput, order uint64, check func(addedUpper, workspace uint64) error) (*TopologyPlan, SchedulePatch, error)`。
- `(*AuthorBatch).PrepareWithWorkspace(in TopologyInput, order uint64, check func(addedUpper, workspace uint64) error) (*TopologyPlan, SchedulePatch, error)`。

旧三入口nil/default8MiB、guard／原Limits保持；非Scheduled但Doc work!=nil的Topology也接paid。check的addedUpper为现cow／实际COW新页及源构造上界＋freeze元数据，不是净Owned差或fullAfter，单根quote在map前收费。Doc私有`sealTerrainBudgetWithUpper(p *TerrainPlan, surfaceUpper uint64) error`首由planTerrain传构造前upper；Bind捕原真RetainedBytes＋addedUpper后再封，旧重封用真Retained，history仅重H不造根。Composite用stage真Retained之和作upper，upper只作分配前W，最终R真实paidNewOwned／OwnedUnion，已H旧整根不重计R。

Water在stage R加入batchRetained后、外层defer清账前调用paid gate，只计batchRetained＋outer自有meta＋真实cliff quote＋原2MiB，不能重复加metaBytes内同一stage R；保states／Native端点与返回门。Composite返回后history／brush再封时外层defer已清batchRetained；净零replan旧草案loan真活扣费保持。

旧raw 8／10MiB、512／32MiB总限及根数／Source／Native／alias保持，无新State／Plan字段或框架。[.50报告](ACCEPTANCE-0.17.50.md)记录分批直接验证与真实H／UndoRedo／暖保存冷开闭环，不从原M-only路径缺口推导原生Author必拒；当前状态只见施工表。

## R94 单位／物品放置作者合同

单位文件仍按[R92b准入](R92b-ROC-UNIT-PREVIEW-PLAN.md)解析精确7/9与8/11无skin布局。`units.Build`与之对称，未改记录逐字节写回原Raw，变长块（掉落、扩展、库存、技能、随机）不展开。作者域复用R93静态表（`staticTable[units.Record]`），共用稳定槽、CAS／memo、Undo/Redo、历史预算与保存检查点，不进DOO寻路与WPM派生。单位有独立`{Slot, Generation}`句柄，渲染对象ID为`UnitSlotBase(1<<31)+Slot`，DOO增删不影响单位身份。R75在DOO槽尾预留显示句柄的机制（`DisplayHandlesReserveBytes`／`ReserveDisplayHandles`）已删除。

- 命令：`Action:"unit.edit"`，正文`Command.Unit`独占，与其它正文或null并存即拒绝。`Add:[{TypeID:[4]byte, Owner:0..15, Position:[x,y], Facing?}]`前三项必填，Facing为弧度、省略取0。`Update:[{Handle, Position?:[x,y], Facing?, Owner?}]`只改给出字段，null拒绝。`Remove:[Handle]`。数组长度精确、多余字段拒绝，与`region.edit`同规则。
- 读面：`GET /v1/units?docId=&revision=&offset=&limit=`与MCP `v3_units`同参数，limit 1..256，按revision做CAS。页为`docId, revision, offset, limit, total, items, hasMore`；条目为`Handle, Ordinal（当前保存序）, TypeID, Kind（unit／item／startloc／unknown）, Owner, Position[3], Facing, Ready, Reason?`。已显示单位的`Position[2]`取显示World Z，否则取记录Z。
- 类型准备：`profile.prepare`追加可选`ProfilePrepare.Owner`（0..15，省略按中立12）。`GET /v1/object-catalog`同时列出unit／item（Variations=1，名称w3u／w3t自定义优先）；起始位置与随机占位不列。DOO类型带Owner拒绝。
- 作者门：Add与改Owner要求该类型在新有效色下已准备，否则在提交前拒绝。有效色依次取摆放CustomColor、类型customTeamColor、玩家0..11、中立12；物品固定中立。`sloc`只能改Position（Facing／Owner拒绝，不能Add／Remove）；uDNR／bDNR／iDNR不能新增，已有的可移动、删除。
- 新增记录：本图有同TypeID记录时复制第一条的变长块及Variation／Scale／Flags；没有时用经典空默认（无掉落、库存、技能，随机模式-1，金币12500，警戒-1，英雄等级1，Flags 2）。HP%、MP%、自定义色、传送门目标写-1；CreationNumber取最大值+1，Undo不回退编号。
- 地面Z：已绑定地形运行面时按真实三角面插值，否则按W3E四角视觉高度；不叠水面或飞行高度。显示仍按R75（取水面较高值并加飞行高度）。
- 起始位置：sloc新位置须在可玩区内（含边界），W3I边界未知或没有该玩家记录时拒绝。历史只记Units.doo的sloc；保存时由当前sloc派生W3I该玩家起点X、Y与war3map.j（含`scripts\war3map.j`）`config`里`DefineStartLocation(序号, x, y)`的坐标（序号为W3I玩家记录序，逐参数替换保原写法），只改相对原图移动过的起点，撤销回原位后三处都不写；脚本找不到该调用时只改Units.doo与W3I。回执`Job.Delta.Units[i].StartLocation{Player, Index, Before, After, Scripts, Note}`，Undo时前后已交换。
- 内部：`ChangeSet.Units []UnitChange{Handle, Before, After, BeforePresent, AfterPresent}`，`MetadataUnits`为4；`render.ChangeSet.GroundImageOwners／GroundImages`按owner整组替换贴地影子与ubersplat。热新增单位用模型默认动作，冷开才按R75选Stand变体。

R75的只读显示链（有效色、replaceable绑定、HP0 Death末帧、`PlaybackObject.UnitItem`）保持；新增条目走同一Scene的Upsert／Updated／Remove，不重建场景。保存与冷开边界见[D-02](EDIT-SAVE-DEPENDENCIES.md#r94-单位物品放置的派生暖恢复与保存)。

## 共享模型发布工作量合同

按[R75发布政策追加](R75-UNIT-ITEM-PREVIEW-PLAN.md#8-2026-10-31追加共享模型发布工作量政策)，`modelPublishMaxWorkSteps uint64 = 1 << 25`，即33554432个逻辑WorkSteps，为同次模型发布的公共有限额度。GEOS scalar、PRE2、RIBB及DNC沿现报价／c.work与原联合比较共享该额度，分配／begin／Publish前的原预检、重送与真实pose计价条件保持；不按子系统另开一份额度，不省略对象或FX。下文R41／R42／R43／R44等工作项均引用此公共政策，不各自固定旧发布上限。

此值只限制单次逻辑工作量，不改变metadata／Runtime／Frozen字节限、marker预算、Native算法、scope、原错误链及作者／帧接纳边界，也不新增预算或诊断框架。历史已封计划与验收保形成时额度和实际来源，当前实施／验证状态只见施工表。

## 模型帧串行scratch报价合同

按[R75帧scratch修复](R75-UNIT-ITEM-PREVIEW-PLAN.md#10-2026-10-31追加模型帧串行scratch报价修复)，`scalarFrameQuote`与`nodeFrameQuote`分别对本阶段实际资格内实例的`WorkspacePeakUpper`取最大值，并在阶段末加一次。现Prepare同步串行完成，私有临时scratch不被返回state／result／publication持有；不得逐实例把这些不同时存活的临时窗口累加。两个阶段的峰值仍相加，保留保守余量，不改成跨阶段全局max。

原State（含cold两份）、Result、绑定／目录、整个候选root workspace、旧／新候选并存与owned按原计法保留；工作量仍逐实例sum，不能因scratch取max而删去常驻正文或改其公式。实际Prepare／采样／发布／冻结及原资格、错误／事务接纳不变，不扩double-owned解释或全仓预算审计，不加helper／池／并发／API／guard。metadata及frozen64MiB、runtime128MiB、共享工作33554432、marker24MiB与scope均保持；报价修正不代表物理heap／RSS或真实全景已验证。

## Game RIBB独立消费者准入

按[R75独立准入修复](R75-UNIT-ITEM-PREVIEW-PLAN.md#9-2026-10-31追加game-ribb独立消费者准入)，父`Dependencies`中的PREM／附件／局部灯／事件／声音presence只表明源中存在对应描述；既有`ClassicNodeGameArithmetic`域不因这些非依赖描述拒绝整次RIBB／混合PRE2发布。只有原五项presence总拒门限定于非Game节点域，其余域的原准入与域校验保持。正式DOO／单位物品／shore传真实NodeGame域，不从错误文字推测为另一条LegacyNode非有限分支。

Game沿已有节点姿态、PRE2真实token回调与RIBB tick／publication执行；hook消费、执行域绑定、source／stamp／instance身份、预算、candidate reject／Abort／Freeze和旧flight强门保留。Legacy presence拒绝、畸形SNDS／节点／轨道拒绝、相机／WORLD及专门非有限支均不删除，不吞错或跳过FX。不新增策略轴、API／字段／布局／ABI／key／时钟／额度；原成功Game运算不变，先前被门拒绝的Game候选无成功publication可迁移。

`Dependencies`及Scene.Unsupported说明继续保留：该准入修复本身不新增PREM、附件、一般局部灯、事件或声音消费者。PREM、附件、可视事件与局部灯现有能力见[D-01](RENDER-BEHAVIOR.md)，不能用本节历史范围判定整类缺失。NoBone不混入本修复；实际构建与验证范围只见施工表。

## R74 Game普通模型覆盖设计合同

[R74计划](R74-MODEL-COVERAGE-PLAN.md)已获整批实施授权，尚待集中验收；不新增公共接口、策略、身份版本或writer。MDL共享解析器在Material上下文读Unfogged=0x04、Layer上下文读WrapWidth=0x04／WrapHeight=0x08，仍输出原RenderMode／Shading uint32；Layer Unfogged=0x20、Bitmap Wrap=0x01／0x02保持分域，不把层wrap转为sampler状态。

正式sceneimport `model`的ClassicMaterialGameD3D9入口与renderer现`gameClassicMaterial`域同批撤父RenderMode整件拒门，原父word保留，不清零／mask或下放成层、blend、排序、雾、灯、PriorityPlane。Legacy原父／层资格保持，不按EditorProfile、扩展名或Node域猜材质domain；其它factory／纯效果资格不扩。

资源仍经Size／原bytes／完整编译及纹理需求到同asset／source目录，成功分支沿现Ready／注册／非ShadowOnly对象；无新默认资源或替身。raw不同仍由既有源身份区分，旧合法输入key与ABI不变。同Doc资源核对、时钟／effects暖clone、generation／lease及旧flight保持；Save不改模型或纹理，不增成员，D02合同无变更。实际源到Ready／draw与HTTP作者／暖Save冷开的分层门、已授21路径及未运行范围见计划与[唯一施工表](CONSTRUCTION-PLAN.md#当前状态)。

## R73 显式DNC日时与本帧双槽设计合同

[R73计划](R73-NATIVE-DNC-TIME-PLAN.md)沿现`terrain.view`增`TerrainViewControl.TimeOfDayHours *float32`及读面同名float32，保有限`0<=h<24`、位型no-op、原Doc／作者／Env CAS、memo、Blight允许域及Fog／ShowBlight原子组合。observe只扩typed presence／strict解码，HTTP／MCP同队列；不新增操作、GUI、任意RGB／方向、seq或第二global输入口。实际阶段只见施工表。

A新`CompileDNCGame(parsed Model,真实source,现ClassicCompileOptions,DNCCompileConfig)`建立真实LITE／祖先roots专用定义；Game由入口／定义key区分，旧ordinary Node ABI／Target保持。`DNCDefinition.Prepare(before,DNCPrepareInput{Stamp,Hour,GlobalElapsedMS,EnvironmentRevision})`返回独立next和不可变snapshot；clock／flags／hint/no-write暖保。Info冻结定义／来源、实际Time／Hour／控制代／Stamp；SourceType仅源LITE类型，rec0仅enable。构造／控制允许Sample0等CPU header，非实际帧票据；Reframe仅同逻辑输入重贴Stamp，不改global／hint／控制代。

C Prepared常驻真实两源／已解析Misc及定义，冷一次parse／compile，同源定义可共享而state独立；热只采样。`InitialScene.DNCBindings [2]DNCBinding{DefinitionKey,SourceSHA}`绑定Terrain0／Unit1，`ModelFrameInput.DNC [2]*mdx.DNCSnapshot`借同sample结果。B共用`DNCEnvironment(base,snapshots)`唯一XYZ→XZY、不提前normalize；Open／SetEnvironment／本帧ownEnvironment保device-equivalent归一化，672B／shader／SPV ABI保持。

计量沿`QuoteDNCGameCompile(RibbonCompileQuote,maxWorkSteps)→DNCCompileQuote{WorkspacePeakUpper,RetainedUpper,WorkStepsUpper}`及`definition.Quote()→DNCQuote{NewStateBytes,SnapshotBytes,PreparePeakBytes,CloneBytes,ReframeBytes,LightingCopyBytes,WorkStepsUpper}`；前者O(1)复用原结构counts，按WorkspacePeakUpper一次hold覆盖parse／compile并存，不叠加已含的ParseWorkspace／RetainedUpper，encoded仍由modelRead预扣。`VisitDNCAllocations([]DNCBudgetRoot{Definition,State,Snapshot},yield)`以typed实际allocation／同一NodePose visitor去重；编译后Definition-only将hold兑retained再退workspace，冷Info.RetainedBytes入现receipt，热Definition=nil不重扫cold。分配前按现credit／恢复quote预扣，PreparePeak含next＋snapshot＋临时，不重复相加，before／旧snapshot不再计入额外量；详细转实际／释放时机见计划，不另造quota。

独立global必须取`prepareModelFrame`推进后`publishEffects`最终返回的`input.GlobalElapsedMS`（底层`globalOffset+uint32(timelineUS/1000)`）；pending／reframe可复用旧clock，不从hour拼Elapsed或假0。显式控制取当前已接纳global，两源及Env同owner原子接纳；普通playing tick保持小时／EnvironmentRevision，只换同sample双槽和f.uniform，不每tick SetEnvironment。B核双源／Doc／作者／TerrainOrder／Sim／sample／pose／accepted camera／global／hour／控制代；Scene／ViewEpoch仍由renderer绑定。暖冷与Save见[D-02](EDIT-SAVE-DEPENDENCIES.md#r73-dnc运行态暖恢复与保存设计)，细节／候选白名单／未运行门见计划，不把设计当通过。

## R72 雾值链与Game材质输入设计合同

[R72计划](R72-NATIVE-INPUT-CONSUMPTION-PLAN.md)的限定实际消费见[.46报告](ACCEPTANCE-0.17.46.md)，各次来源／修复保留，当前阶段只见施工表。沿既有资源读取／完整来源记录，私有共用INI遍历为TerrainZFog累积引号感知逗号token链；原parseINI签名及其它section冲突规则不变。基础四文件同键按文件序append，随后MiscGame／campaign／map逐key选胜出整链；标量索引0、Color0..3可跨同链声明续满，绝不跨层补齐或高层坏值回退。既有Style／低byte／有限数值门及初始Table保持，不新增通用解析API。

普通Game材质入口允许任意raw Filter与unknown Shading字，交原有descriptor／UV／shader消费者；不归一化源字，不加0xff门／Unsupported。Legacy原三门、Unshaded bit0、父RenderMode、RIBB资格保持。现定义／SourceKey／RuntimeSource／Node v7／ABI及缓存目录不升版；视觉等价不合并raw来源。新范围只由已证入口选择，不从EditorProfile／格式／姿态推域。

同Doc资源核对、现EnvRevision／Simulation／代／lease及旧flight冻结不变；真实Prepare／恢复／冷建与HTTP Save按D-02，不增加宿主状态／队列／clock／writer。R68形成时base4后载政策及旧结果保原件；R72已按新原证修当前读侧，限定结果与旧未运行矩阵分开，不回填R68原件。

## R71 Native天气运行输入与所有权

[R71计划](R71-NATIVE-WEATHER-PLAN.md)仅在既有Command增加Action=weather及Weather typed正文，HTTP／MCP共用Submit／worker／owner和memo；现state只加只读Weather摘要，不新增第二API／队列／时钟、地图writer或GUI。Observe归A，app typed正文及资源归C，完整字段见[C接口稿](../tmp/r71-native-weather-20261030/c/plan-r0.md#1-一个command与现有state读面)。

WeatherControl带ExpectedSimulationRevision及Add／Enable／Remove／Host四选一。首次Initial明确EmptyPoolSeed／TextureRelativeQuality，0 seed合法；Add为RectNative原四槽、四原字节EffectID和逐真新建NewEmitterSeeds，区域handle为同Doc opaque uint64而非PE句柄ABI。Host带ManagerGate／有序PresentedGridIDs／EmissionQuality／UseOwnerStep及Step *float32；默认外部重放，nil≠0，UseOwnerStep=true与显式Step互斥。true只复用当前Active owner轮现hostWall的原f32秒差，不经shore ms桥／MDX speed／seek／paused、不另lastNow。camera／capture／reframe无Step；ManagerGate=false既不推进也不画oldAlive，且不改引用／随机／pool。

A纯包按[A接口](../tmp/r71-native-weather-20261030/a/a-kernel-plan-r0.md#2-最小内部类型与api草案)提供Compile现gamedata值、New、DescribeAdd、ApplyCall、Host、RebaseTerrain、Clone、Freeze／BuildGeometry、Info／Close。只有真新建消费私有seed，另共享空池流独立；Clone保实际两RNG／slot／free／carry／数组序，不能用seed重生。C描述needs后只准备实际源；B单preparedBind暂存资源，A当前态先核后局部Apply，再按真实Created／Retired无错交换，不每Call全clone或装回旧oldAlive。同作者／generation／实例前态允许M次序单调前进，首次未接纳空scope按当前视觉根及原seed重建，已接纳system保持；接纳后SetModelState同步共同Sim，不提前发布或放宽renderer门。

只读ModelFrameInput.Weather带原grid／emitter／alive顺序及Doc／作者／TerrainOrder／generation／Simulation／sample／输入位置，B用同View成对12＋16矩阵消费VIEW四角，禁止重复World／View。WeatherSampleHash与最小统计沿现实际packet／completion／Present发布，Prepare不冒run／token；旧flight持旧正文，逻辑Remove不立即销毁其资源。无模型也采样天气，不新增天气时钟或来源hash版本。

地形取旧surface与新AfterSurface，候选四角逐Z bits过滤后Rebase，新HeightAt不可捕获旧d.schedule；完整warm与Save／冷重放边界见[D-02](EDIT-SAVE-DEPENDENCIES.md#r71-天气派生恢复与保存边界)。限定接纳、同包新帧和保存冷重放证据见[.45报告](ACCEPTANCE-0.17.45.md)，实际阶段只见施工表。

## R70 DNC Game／Legacy颜色内部入口

[R70计划](R70-NATIVE-DNC-COLOR-PLAN.md)保`mdx.SampleLightColor`原签名及KKWE语义，新增同签名`SampleLightColorGame(track *Track, pose PreviewPose, globals []uint32, fallback [3]float32, intensity float32) [3]float32`。二者共用原取样／插值、静态RGB、动画BGR、强度系数与输出循环，只对Game动画六通道用原比较后F(F(v×255)+512)取`low8(bits>>14)`；旧动画x87叶保持，不新增NaN替身、外部源资格或通用packer替换。

C原`sampleDNC(model,hour,scaled,day)`为Legacy薄入口，私有`sampleDNCSource(model,hour,scaled,day,gameColor bool)`共用原完整循环，按bool只选一次采样fn。旧入口false，正式prepareEnvironment的Terrain／Unit两槽明确true，不由EditorProfile／模型名／Node域推断；bool不入State／Info／source轴。固定时基、静态／强度／方向／灯序与资格保持，无新HTTP／Environment DTO／时钟／writer、node v8／ABI／缓存版本。

真实资源Prepare与B直接MDL解析／实际Game采样到GPU分层，双方用同一事前源与独立位字，不注入expected环境或声称GPU调用Prepare。实际Env自然进入现672B页／frame摘要，旧flight、同Doc资源比较／整Env暖克隆、Save原写集及新PID冷建沿原代／lease门。[0.17.44限定验收](ACCEPTANCE-0.17.44.md)记录此合同的实际来源与边界，阶段只见施工表；动态DNC同实例帧交接仍独立，不外推完整昼夜或原机视觉。

## R69 Game二／三成员组与v7完整身份

[R69计划](R69-NATIVE-SMALL-GROUP-PLAN.md)在现classicGroupForNodeDomain私有签名内，仅对Game合法N2／3的全部12分量依成员槽A／B／C作`F(F(B+A)*0.5f)`／`F(F(F(B+A)+C)*frombits(3eaaaaaa))`；不交换源序、不去重、不用double连算／除3／最近三分之一。N1、Game N≥4、Legacy、现零组／越界与源资格保持，可信内部IEEE不加finite门／替身；按值返回不新增任意指针重叠API。

当前Classic Game FullKey、Game逻辑source、scene冷suffix同期v7，原分隔／域／包装顺序不改；固定协议字面见[根独立身份表](../tmp/r69-native-render-bridge-20261030/root/identity-expected-r0.json)。NodePose仍raw source＋plan v3，采样正文／hint／clock未变；SharedKey／CompilerABI／RuntimeSourceKey、纯FX物理定义／原型保持，不新建状态／public轴／布局或预算框架。旧v6不获v7完整来源资格，原sample proof／snapshot／页正文摘要和generation／lease门承接新组字，旧flight不原地覆盖。

同Doc重准备仍比较完整source／各定义Info及源顺序，宿主保clock clone／tail与对象代；组scratch不入Save，原作者写集／同EXE冷开沿现链。九旧scene只机械更新当前v7字面／说明，R49补拒旧v6且保历史对照，无新C主或接口。[0.17.43限定验收](ACCEPTANCE-0.17.43.md)记录此合同的实际来源与消费范围，并保GPU函数通过／运行器后处理失败的区别；阶段只见施工表，不外推完整视觉。

## R85d 地图雾取值、光照与地图天气开关合同

[R85d计划](R85d-MAP-DISPLAY-PLAN.md)在R85c之上：

- **地图雾取值（V3政策，待原生证）。** w3i勾选地形雾（`w3i.HasTerrainFog`）时，`MapFog`取w3i五值，`MapFogOrigin="w3i"`：
  - FogStyle 0／1／2对应Linear／Exp／Exp2；
  - Start、End、Density原值；
  - 颜色为FogBGRA的B、G、R字节÷255，与WE在main生成的`SetTerrainFogEx`一致。

  否则取TerrainZFog链，`MapFogOrigin="TerrainZFog"`。取不到时开图照常：`MapFogOrigin`为空，记`Unsupported{TypeID:"MapFog"}`；只有`FogSource="map"`报错，none／custom照常。
- **光照。** `TerrainViewControl.Lighting *bool`接`EnvironmentState.LightingEnabled`，默认开，沿环境CAS和位型no-op。
- **地图天气。** `TerrainViewControl.ShowMapWeather *bool`，默认关，只能单独提交，不推进环境版本，推进Simulation版本。
  - 打开时按`Prepared.MapWeather`经现有天气运行态Add＋Enable：w3i全图天气用w3e整图矩形排在前，w3r区域天气按文件序。
  - 宿主开门、呈现全部格、owner自动步进。私有种子按（条目序号，发射器序号）固定派生。
  - 关闭时移除这些区域，恢复打开前的宿主输入。
  - 天气系统未初始化时由它以EmptyPoolSeed 0、纹理相对质量0建立，之后显式`weather`命令不再接受Initial。
- **读面。** TerrainView增`MapFogOrigin`、`Lighting`、`MapWeatherCount`、`ShowMapWeather`；Weather增`MapWeatherShown`。显式`weather`命令语义不变。

## R85c 显示项默认值与调法合同

[R85c计划](R85c-VIEW-CONTROLS-PLAN.md)按用户裁决：V3要的是渲染，小时、雾、天空、裁剪距离都是可调显示项。开图默认是12时、无雾、显示地图自身天空（未设天空为黑）、远裁剪30000；不静态执行war3map.j的JASS初始化状态。

- `TerrainViewControl`在原`TimeOfDayHours`／`ShowBlight`／`Fog`之外增两项，至少带一项：
  - `FogSource *FogSource`，取值`"none"`／`"map"`／`"custom"`。none把Fog置零值，map取`MapFog`逐位原值，custom必须带完整`Fog`。none／map同时带Fog正文、custom缺Fog、其它字符串都拒。只给`Fog`不给开关时，照R67整体替换。
  - `ShowSky *bool`：开关地图自身天空。
- `TerrainViewSnapshot`增：
  - `MapFog`：TerrainZFog逐键胜出的地图雾，开图不应用；
  - `FogSource`：由当前Fog推出，Mode=None为none，与MapFog逐位相同为map，否则custom；
  - `ShowSky`；
  - `SkyModel`：可画天空的路径，空表示地图没有可画天空。
- 关天空时`Render.Sky.Hidden=true`、`Draws=0`。
- 所有显示项沿原Doc／环境CAS、memo、位型no-op及组合一次环境代。不增加作者revision，Save不写。
- `/v1/camera`照旧可改Eye／Target／FOV／Near／Far。冷开相机：
  - FOV π/4，`Far=DefaultCameraFar=30000`；
  - 取景距离`min(max(512, 跨度×1.05), 15000)`，`Near=max(1, 距离×0.0001)`。
- 滚轮只拦越界方向：距离<16时不再拉近，>0.9×Far时不再推远，反向仍可动。

## R68 自动TerrainZFog来源合同

[R68计划](R68-NATIVE-TERRAIN-FOG-SOURCE-PLAN.md)已获[13路径整批批复](../tmp/r68-native-terrain-fog-source-20261030/root/batch-approval-r0.json)，以sceneimport私有`terrainFog() (render.EnvironmentFog, error)`接冷prepareEnvironment；复用read／profile／INI与record／sourceList，不增公共API、状态、身份版本或writer。每键按map Misc→现reader可达campaign Misc→MiscGame→基础四文件PROFILE选源；基础组沿mergeINI后载覆盖是明确项目政策，原生同键不同值分支仍独立未证，不加拒绝门或全局前置。

五键必须来自实际资源，高层坏值不回退；Style为int32有符号%3后映射合法余数，Color整键四int32各取低byte再将RGB归一化，Start／End／Density复用有限f32解析。源A保原文而不扩Fog结构；W3I／DefaultZFog不补键、不决定Mode或enable。自动源初始Evaluation按[根r1裁定](../tmp/r68-native-terrain-fog-source-20261030/root/plan-draft-authorization-r1.json)为Table，表示默认设置且支持像素雾的配置；公共零值仍Vertex，不查询注册表／cap，不更改R67封存合同。

初始EnvRevision1后沿原快照／CAS／memo／队列；暖恢复核SameResources后保整份当前Env，Save不改Misc／W3I，真正冷开重新构造自动来源。ModeNone显示覆盖不新增Reset语义。R85c起自动来源只填`Prepared.MapFog`，开图`Env.Fog`为零值（无雾），取用改走`FogSource="map"`。普通独立w3x为本批范围，外层w3n挂载独立；宿主、gamedata、W3I、render／shader无需新逻辑。授权／阶段只见施工表。

本轮[实际候选读取](../tmp/r68-native-terrain-fog-source-20261030/root/source-input-r0/result.json)与[独立五值预期](../tmp/r68-native-terrain-fog-source-20261030/root/native-fog-expected-r0.json)首函数前冻结：六份存在、campaign缺失，仅UI/MiscData有目标五键；Mode1／Table1、Start3000／End5000／Density0.5／RGB0。该无冲突资产范围不等于任意base冲突已证，预期不由新helper或got生成。

## R67 雾求值与terrain.view显示合同

[R67计划](R67-NATIVE-FOG-EVALUATION-PLAN.md)在现`render.EnvironmentFog`增`Evaluation FogEvaluation`，公开值Vertex=0／Table=1；原Mode保持None=0／Linear=1／Exp=2／Exp2=3，二者不是同一枚举。RGB及Start／End／Density沿现字段／合法域，只有renderer `ownEnvironment`增加Evaluation两值边界，不重复解析／clamp或加Density<=1门；>1为项目扩展。具体授权与实际阶段只见施工表。

`TerrainViewControl.Fog *render.EnvironmentFog`可选，ShowBlight亦可选，至少一项且可同次提交。Fog出现为完整替换，子字段按Go零值，不作patch／逐项必填DTO；省整个Fog保旧。HTTP／MCP沿原Command／队列，正文六字段为Mode、Evaluation、Color[3]、Start、End、Density；示例和验收显式传全值，Table为1，颜色归一化RGB。Mode=None不强制改Evaluation，切换求值／投影不自动换距离单位。

冻结复制bool／Fog值，Mode／Evaluation与六个float32按bits判no-op，保+0／-0区别；沿原Doc／generation／作者revision／环境CAS，组合只增一次环境代。先SetEnvironment成功再prepared接纳，失败保两显示项原态；无操作／memo不自造sample。Snapshot仅增加已接纳TerrainView.Fog，原Pending／同环境代真实完成票据承呈现，Status无需另一Fog副本。显示不增加作者revision，同Doc整Env暖保，Save不写W3I／作者fog，冷进程按原source重建，无运行override持久化。

672B冻结页保持：652零，668为内部selector0Vertex／1TableW／2TableZ，由本次Evaluation和冻结Projection[11]派生；公开仍仅0／1，不暴露GPU selector或cap。旧flight保旧View／Env／页，现binding和push大小不变。GLSL／14份真实SPV同步，blight profile／目录身份沿实际嵌入正文自然变动，不改hash协议。地图自动source／CFog两叶仍在R17，本接口不冒已接入原地图雾；原W／Z、smooth及项目扩展层级见计划／D-01。

## R66 公共PRE2 Rate与构造RGB设计合同

[R66计划](R66-NATIVE-PRE2-RATE-RGB-PLAN.md)设计plain／mixed及Legacy0公共Rate，沿现sampleParameter／共享preF／逐globals／cache4，不借Node或PV域选算法。静态有限≤0构造+0有原证；nil／compiled0／F1 no-write保构造或runtime，不raw fallback或burst。实际write新>0才读旧+A8，旧±0且compiled Squirt非0置20；NaN及非正写+0但不清已有pending。pool两次SSE乘先各落f32再p2ftouiLow32，Squirt为原density返回与x87乘后一次store；low32有效域[-2^63,2^63)，signed64截断后只取低EAX，不能将负有限或≥2^32一律清0。原free／80／100／实际k与预算守卫保持；连续R56次序不变，只就近承接内生Inf／NaN，不把NaN送big.Float或归零acc。

九处构造RGB先F(src*255)再CVTTSS2SI取AL：有效signed32域[-2^31,2^31)，其余异常低byte0；源finite保，合法乘法生成Inf不新拒，不clamp／加0.5，三alpha仍源byte。329的2147483647先f32成为+2^31／AL0；−2^31有效，不能用abs阈值冒异常类别。R59／R60已闭下游保持，物理Key／Node v6／PV／ABI不增策略轴，无新公开API／State／clock。原六hint段后追加`pre2-rate-hint/1\x00`＋LE32(cache4)，实际NUL；仅同node／visibility双bound且本轨compiled>0有效，不按域值／published过滤，高word不入身份。quote槽序[3,5,6,0,1,2,4]，只增128G4+8K4 WorkSteps，逐实际绑定一次预付，static／nil／compiled0增0，无新helper或费用银行。

宿主现共享F、无Ribbon早返前单次QuoteVisibilityWork、候选丢弃／接纳、Legacy快返／prepared重封、同Doc暖态与冷建均沿用；参数／hint／F不保存。R66已由[根整批批复](../tmp/r66-native-pre2-rate-rgb-20261030/root/batch-approval-r0.json)批准实施，完整实现／根保存与集中验收阶段只见施工表，不由授权冒完成或通过。原R65速度math.Sin／Cos局部选择和原库FP／payload边界保持，不恢复全CRT共同前置。

[首函数前静态补授](../tmp/r66-native-pre2-rate-rgb-20261030/root/batch-approval-addendum-r1.json)使全批A7／B5／C8共20路径：现行R65TestCompileAssets四source各三键Rate，helper报价144／400各+152成296／552，ieee仍减144。仅该两报价及中文注释，输入／表／其它want与R65封存原件保持；25终态／新表不动，不记功能失败／重跑。

## R65 公共PRE2速度与局部数学原语合同

[R65计划](R65-NATIVE-PRE2-VELOCITY-PLAN.md)使Speed槽0／Variation槽1／Latitude槽2在plain／mixed及Legacy0沿现sampleParameter独立write／低32hint，签名／本体不变。Variation再Speed按write落值，Latitude构造与实际write用F(F(degree*π32)/180)，no-write保runtime弧度；全部finite源含负值／±0保持，派生Velocity IEEE不再拒绝。六词、R64位置、外部World／Camera／Age及source／代／lease门保持，无新公共API／域／State／clock。

完整出生速度按原角／随机速度／四三角返回store／分量顺序逐f32，非ModelSpace直接复用现PRE2TransformDirection的1AA660 w0，零乘平移不省略。仅此caller改用四次math.Sin／Cos，输入f32无损提升f64、返回先落f32；现spawn原p2sincos非Go math，故为正面原语变化。全局p2sincos／p2zRotation及其它caller不改，原两libm的特殊返回位／FP／payload仍未现场证明，不建完整CRT或fallback／有限子集。

原Gravity→Length→Width有效段不动，之后Speed／Variation／Latitude分别写`pre2-speed-hint/1\x00`＋LE32(cache0)、`pre2-variation-hint/1\x00`＋LE32(cache1)、`pre2-latitude-hint/1\x00`＋LE32(cache2)；实际模型双bound及本槽compiled>0才写，不按域值／published过滤。quote槽序[3,5,6,0,1,2]，只增128*(G0+G1+G2)+8*(K0+K1+K2) WorkSteps、逐绑定一次预付。物理Key／Runtime／Shared／ABI／Node v6／PV标签与布局／原型保持，宿主／暖冷／保存沿原机制。

旧R64 Speed2／Variation M拒门断言本批明确改合法IEEE，原报告／已封计划不回填；不能宣称所有旧want不变。完整范围／固定测试及授权见R65计划和唯一当前表。

## R64 公共PRE2 Width／Length与出生Position合同

[R64计划](R64-NATIVE-PRE2-SIZE-PLAN.md)将现默认0私有壳改名sampleParameter供Gravity／Length槽5／Width槽6共用，R65再接三速度属性而不改本体，不保wrapper或新公开接口。尺寸在plain／mixed与Legacy0同义，nil／compiled0保构造／前值且不碰hint、空窗F0写+0／F1无写、单键先left后F、多键总写；低32有效hint、local／global及原兼容边界沿R63。源finite保留，合法尺寸／Position IEEE不拒；Velocity／Speed／Variation／Latitude现按R65，EmissionRate原门保持。

所有当前plane包括static／nil／compiled0均逐f32形成X=f32(f32(width*r3)*.5)、Y=f32(f32(length*r2)*.5)，保六词顺序；非ModelSpace出生位置调用私有p2spawnPosition按真实1AA660 w1逐乘／逐加，零项仍算，不改draw w0／其它4BA caller。原cache[5]/[6]在已有模型双bound及本槽compiled>0时，于Gravity段后先写`pre2-length-hint/1\x00`＋LE32(cache5)，再写`pre2-width-hint/1\x00`＋LE32(cache6)，无效槽不写占位段；原物理Key／Runtime／Shared／ABI／Node v6／PV标签及prototype保持，无新域／字段／State／clock／缓存迁移。

尺寸quote项仍128*(G5+G6)+8*(K5+K6)，R65再加三速度槽，均WorkSteps而非字节、逐实际绑定一次付，static／nil／compiled0无增量；不重复mixed费用。宿主共享preF／anchor／globalRevision、WarmClone／候选／重封／同Doc与冷建已由R63接好，不改app行为；参数／hint／F仍不保存。授权与阶段只见施工表。

## R63 公共PRE2 Gravity与共享preF合同

[R63计划](R63-NATIVE-PRE2-GRAVITY-PLAN.md)将77F500／77A940／19EE50的Gravity caller用于plain／mixed及Legacy0，Node／Visibility域不作开关。默认0壳按R64共享为sampleParameter，Gravity仍复用cache[3]／pair与逐f32值叶：nil／compiled0保构造／前值且不碰hint，空窗仅F0写+0，单键先接left再按F决定写，多键总写；local F0重置／F1续hint，global取实际槽并不因F0重置。源finite保持，Gravity派生IEEE不拒；Width／Length按R64、三速度属性按R65、EmissionRate原门保持，Legacy0本属性数值／F／续态明确改变。

现VisibilityPreF／pre2VisibilityF推广为所有实际PRE2共享preF，字段名／布局不变。普通anchor或globalRevision改变清F，成功发布才置F及存锚；派生沿现时基，mixed仅opaque controller preF。WarmClone、同Doc、候选丢弃／接纳、pending快返与Game重封沿既有路径，无新State／clock／API。直接Publish失败候选可留先前副作用，不承诺全面rollback；宿主完整事件失败保旧接纳根。

有效槽3compiled>0且模型存在并已有node／visibility绑定时，现logical流追加`pre2-gravity-hint/1\x00`及LE32 hint低word；不以域值／m.published开关，prototype／冷unbound／nil／compiled0不加段，机器int高word及其它槽不纳本段，槽5／6按R64、槽0／1／2按R65另写。物理DefinitionKey／RuntimeSourceKey／Node v6／NodePose／PV等标签、SharedKey／ABI／原型保持，不新建digest版本。Gravity工作项仍128G3＋8K3，R64增尺寸项、R65增三速度项；逐实际绑定、无Ribbon早返前每actual pose一次付，mixed不二付，无公共轨旧报价与原溢出守卫保持。

## R62 Game≥4成员组平均接口合同

[R62计划](R62-GAME-GROUP-AVERAGE-PLAN.md)仅在现classicGroupForNodeDomain的Game合法N≥4分支，按成员源序／重复项对全部12分量逐f32相加，再真f32除以现f32 count；私有签名不变，不冻结倒数再乘、不加finite结果门或NaN替身。Legacy／KKWE、1／2／3及外0／内0现资格保持，不新增策略轴／API／字段／状态／clock／预算。

ClassicDefinition当前Game FullKey、现逻辑source及scene冷suffix同步v6；NodePose独立raw source＋plan v3未变，SharedKey／ABI1／RuntimeSourceKey／物理FX原型保持。现sample proof／snapshot完整定义、source、token／lease及恢复Info门承接结果，旧packet持旧正文，组scratch不进Save。未访Bone scratch、未改分支／原FP不升本模块共同前置；授权与阶段只见施工表。

## R61 PRE2 Tail调用算序合同

[R61计划](R61-NATIVE-PRE2-TAIL-PLAN.md)仅统一现私有pre2TailCorners的完整19E1D0调用算序，签名不变。先逐f32形成远端中心，各XY平方先f32、相加再f32并保+0；19F4E0以raw DWORD和3f800000比较选择1或原平方值，不能替换成普通浮点max。沿既有math.Sqrt计算后先落f32长度，再分别落f32的scale／length、两个宽积及四角末加减；所有输入同次序，不保finite旁路、新fallback或NaN规范化。

原6F771F7A仅已证为MSVCR120的IAT thunk，原callee特殊返回／FP／NaN payload未现场承证；本批复用现数学原语，不复制CRT，也不把其最终body未定位设caller修复的共同前置。XYQuad、其它helper、R58方向、出生／节点发布、stage及材质／WORD保持；无新API／字段／domain／clock／ABI／SourceKey／digest版本／缓存／预算，新角点自然入现摘要／lease。外部输入门保持，内部IEEE不额外拒绝或替身；授权与阶段只见施工表。

## R60 PRE2 duration倒数构造合同

[R60计划](R60-NATIVE-PRE2-DURATION-PLAN.md)仅在两段各自word9先`duration=F(end-start)`再`inverse=F(1/duration)`，F为逐步f32；移除Sign零值强制+Inf，合法−0／零段／极小段按同一IEEE除法处理。cut／start／end／其余20word、R59完整采样及现Age／Stage选择保持，不加内部拒绝或NaN规范化。

原21word／ABI1／签名／域／clock／SourceKey／缓存／原型／预算不变，不为刷新定义重建原型消耗RNG。RGB异常低byte现由R66新交付补齐，其构造修正另按R66合同／整批批复，不能重索整数宽度或回填R60形成时报告；原账／旧gold保持。授权与阶段只见施工表。

## R59 PRE2完整阶段采样合同

[R59计划](R59-NATIVE-PRE2-STAGE-PLAN.md)只改现1A1040采样算术，PRE2Stage／Sample签名及21word构造保持。ratio依次f32(age−start)、乘reciprocal、乘.99f、加.005f；同一量化叶先将signed DWORD base／delta转f32，再逐f32乘、加base、加512后取`(Float32bits>>14)&255`，用于四个ARGB byte及两cell；scale先f32乘再加。repeat1直接用t，其它先f32(repeat×t)，无损扩f64交fmod模1，返回先f32再量化，不能把_CIfmod前后延迟store。

保原外部Age finite／ErrPRE2Input门，不加负Age或超段拒绝；内部Inf／NaN沿完整算术继续，不新拒或规范化NaN。R59形成时未改的duration倒数与RGB构造分别按R60／R66分域，stage布局及采样不借此重写；无新ABI／domain／字段／API／clock／SourceKey／缓存／预算。现Age／Stage及事件序号沿R56，几何摘要自然含新输出，CPU与GPU资源／时钟各用真实前态；实施授权只见施工表。

## R58 PRE2绘制48B纯变换合同

[R58计划](R58-NATIVE-PRE2-DRAW-PLAN.md)只改三个现有绘制export的算术，签名不变：`PRE2MultiplyMatrices(left,right)`对应原1AA2B0的a3=left/View、a2=right/NodeWorld，全12项每乘／每加落f32；`PRE2TransformDrawPoint`按完整1AA530，X先Y积+X积、其余轴先X积+Y积，再Z、最后translation；`PRE2TransformDirection`按1AA660同轴序，末项仍算f32(0×translation)并相加，不能代数删去IEEE传播。无新公共API、字段、domain、clock、ABI、SourceKey／hash版本、策略或预算。

私有p2transform、现GEOS gameGEOSSortKey及未改出生／节点发布叶保持；p2multiply48／p2sortCenter及其ShoreWorld／RIBB共享消费者、render选中深度／距离／归一化／XY叶按[R86l](R86l-STEADY-PREVIEW-PLAN.md)的实用视觉float64中间运算与现f32落存政策，接受该计划列明的微差，不新增API／模式／fallback。列距3与4分清，不反向import render或拆服务。1AA530已R17／R39入账，前期局部未定位的缺证／新请求判断撤回；旧测试原4BA point／direction值保给私有叶，draw export另核1AA值，旧gold／报告不改。未改的三个draw export、Tail及R52／R54／R57原边界保持，XY的R86l例外只限已列叶。阶段与授权只见施工表。

## R56 PRE2共同步次与低32返回合同

[R56计划](R56-NATIVE-PRE2-STEP-PLAN.md)在原共同stepEmitter内先存`age=f32(oldAge+dt)`，随后stage strict比较及TTL只用同一age；pending20只在`20 && !80 && !100`真实分支完成原出生调用后清除，抑制则保请求。原40／80、退休100、live／free顺序、TTL先于R55运动及随机尾保持，不加公共API／字段／clock。

连续计数先`rateDT=f32(rate*dt)`，沿原p2乘／加得store f32的r并写acc，再消费私有`p2ftouiLow32(value float32) uint32`：无损扩成float64，NaN或不在`[-2^63,2^63)`时返回0，否则`uint32(int64(q))`取原EAX。`spawnCount(e *pre2Emitter, count uint32, seconds float32) (uint32,error)`接u32并返回实际k，最后`acc=f32(r-f32(k))`；+Inf继续保历史，不拒绝／清零。R56形成时未改的Squirt／pool转换后按R66新交付独立修正，连续只补同算术IEEE承接；不位拆、抽象通用转换或改Ribbon。

无新策略域／ABI／SourceKey／digest版本／布局／预算框架；现系统正文、Clone／候选及snapshot自然保acc／flags／粒子bits。测试桥只经现BeginStep／Snapshot携真实StepSerial、实际rt.pose及同源NodePose，不伪造事件或多推进。R52／R54需求沿原R17，实施授权及阶段只见施工表。

## R55 PRE2共用运动核合同

[R55计划](R55-NATIVE-PRE2-MOTION-PLAN.md)按已交完整19DDE0纠正所有PRE2共用的运动后端：XY分别先落f32速度×dt再加原位置；Z保存旧Vz，依次落f32的Vz×dt、gravity×dt、再乘dt、再乘0.5、差及加原Z；Vz另按旧Vz减f32(gravity×dt)。仅写Px／Py／Pz／Vz，不改VX／VY／Age／Stage、原步次／出生／死亡／RNG。原finite extended与按NodeDomain分支的f64重排不作为可选旧策略保留；共享p2叶不全局替换。

无新domain、clock、struct、字段、公共API、CompilerABI、SourceKey或digest版本；typed定义／RuntimeSourceKey／prototype与原缓存不拆，实际粒子bits及geometry沿现摘要／lease区分结果，同进程无两个运动后端。renderer保NodeWorld／SortCenter原Node域与Age有限门，仅将opaque正常系统冻结的粒子P／V运动IEEE资格独立；来源／实例／代／完整stamp强门保留，不开放外部WORLD或相机。R52／R54缺叶另见原R17台账，不借本核修复宣布七scalar闭合；授权与阶段只见施工表。

## R53 Game KRAL低字节转换合同

[R53计划](R53-GAME-RIBB-ALPHA-PLAN.md)仅将私有`ribbonGameAlphaByte(v float32) uint32`按既交304／305闭合：保`q=f32(f32(v*255)+.5)`，finite且`−2^63≤q<2^63`时向零截断signed64再取low8，否则消费异常哨兵low8=0。KRAL实际write才转换；单键F1等no-write保旧ARGB。`publishProperties(...)`改void，pose原位直接调用；原source有限性门、依赖／ReadTick／NodeLegacy高度拒绝及其它轨道／值叶不改，无新公开API、字段、enum、State、Info、clock或预算。

当前RS逻辑source marker为v3，现`ribb-scalars/1` state／VisualKey／catalog／draw布局、物理定义／RuntimeSourceKey／SharedKey／canonical缓存／原型及Quote／visitor保持；scene正式普通／岸浪自动借既有source函数，节点v5／plan v3不变。旧R43／R47下述v1／v2与q窄域拒绝为形成时合同；四旧ID当前预期只按R53独立规则适配，原gold／历史结果保留，不暖迁移旧逻辑策略。授权与阶段只见施工表。

## R51 Game节点退化归一限定合同

[R51计划](R51-GAME-NODE-NORMALIZATION-PLAN.md)只在现ClassicNodeGameArithmetic内修Full／LockX／LockY归一及直接DNI Reset2。nativeNodeUnit／nativeNodeReset／nativeNodeRestorePrepared同文件私有链传已有domain，现Billboard／Transform／NodePose／Classic／PRE2／Ribbon跨文件签名不变；Legacy公开薄入口显式Legacy，Root外部门／零列抽取及CameraAnchored签名／distance0原分域保持。无新公共API、State、Info、enum、clock、载体、digest段或预算字段。

Game Full复制负ref首轴，只归一perp.xy、固定perp.z=0；X／Y用原负ref、主列与cross两次无保护归一，不额外normalize参考方向。DNI2零列继续原IEEE，原reset／右乘与R49 rotationWrite不变。当前策略身份为fullnode v5、共同plan v3、逻辑node source与scene suffix v5；SharedKey／物理PRE2及RIBB／RuntimeSourceKey／原型不拆，Quote／visitor字节与128/节点＋8/键Work上界保持。下述旧轮v4等保形成时合同，状态只见施工表。

## R49 Game普通节点LockZ限定合同

[R49计划](R49-GAME-LOCKZ-PLAN.md)在现ClassicNodeGameArithmetic内只修源0x40／compiled mode0x20的LockZ及直接旋转应用门，Full／LockX／LockY优先及Legacy有限路径保持。无新enum、Info、State、clock、DTO、公共API或预算字段；沿现Camera／World、共同NodePoseResult及三消费者强门。私有nodeRotationSample／hintRotation同一次选键返回值加rotationWrite，真实pair的a!=nil为true；缺轨／compiled0／local空窗为false，单键／多键含mode3为true。原nodeRotation保值签名，TXAN不换应用门；Game先DNI restore后依bool跳过无写identity乘，Legacy薄入口传true，不加T／S门或公开carrier。

当前设计身份为Game完整node definition v4、共同NodePose plan三left tag v2、GameClassicNodeSourceKey v4及scene冷view suffix v4；格式与包装顺序保持，PRE2／Ribbon物理key、RuntimeSourceKey／SharedKey、canonical／prototype与CRT不拆。NodePose结果仍只按实际矩阵形成BodyKey；无新分配，原字节Quote／visitor和128/节点＋8/键Work上界保持。旧轮下述v3等为形成时合同，不作当前策略入口；实施授权与进度只见施工表。

## R47 KRCO local F0 hint限定合同

[R47计划](R47-KRCO-LOCAL-HINT-PLAN.md)只扩现RIBBScalarGame的KRCO选择职责：compiled local轨、F0、有效非空窗口时，在原ribbonSample前把trackCache[4]设window.First；F1／global／空窗／无compiled／Legacy不新增重置。单键也先重置，原ratio／四mode值叶／packer／旧alpha副作用不改，无新API、enum、字段、clock或carrier。

GameRIBBScalarSourceKey的逻辑marker为v2，原包装顺序、同源物理Key／原型／RuntimeSourceKey保持；state／VisualKey／catalog／draw的ribb-scalars/1及现enum值1不改，无新digest。QuoteScalarWork在原Game式加128*Ec＋8*Kc，只计实际compiled local KRCO绑定，沿现wallet与pose-only一次报价，无Color／global／Legacy不增。

端点色与alpha80的mode0真seek150→50给出独立ARGB800000FF／旧8000FF00见证，不依赖19C140完整167B指令。该setter的实际RGB／旧alpha舍入落点与常数另见[既有台账](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-30-r47续记krco选择修复与19c140单叶精度边界)，不以306“C8闭合”标题外推全部精度。阶段与授权只见施工表。

## R46 Game普通节点持久hint接口

[R46计划](R46-GAME-NODE-HINT-PLAN.md#3-跨-owner-接口合同)冻结NodePoseDefinition／NodeHintState／NodePoseResult／NodePosePrepareInput，复用现三个定义的受信节点正文；hint为type0／3两bank、每节点T／R／S三个uint32 left。普通无Ribbon实例复用scalarObjects目录，准入与ScalarDomain解耦并补真实World；派生无Ribbon沿effectModel，有Ribbon的hint只归现Ribbon候选，普通目录借结果，避免双carry或平行clock。当前编译零SEQS不发布local键，旧tuple不刷新分支不从本批入口到达，三left不冒原低层全域等价。

共同结果不要求Ribbon存在；原ModelPublication.MatchesSource非零RibbonDefinitionKey及RIBB token／domain／来源门保留，无Ribbon不伪造key。input显式NodeDomain、frame stamp、Key、Ordinary、Time／global槽、World／Camera及PreF；Ordinary仅非RIBB普通为true／Slot+1／对象代，所有RIBB与派生false／真实model key，RIBB借原publication＋object绑定核同。结果Info及B外层逐项核Doc／revision／order／simulation／sample／pose／camera和真实输入；resolver目录检查不能独立冒跨Doc完整守卫。

一次真实pose只推进一份节点历史，所有消费者、key／Equivalent／Sample和proof只借已冻结结果；可见正文相同可复用，真实next仍按实例接纳。pre-F不借plainF／scalarF／PRE2 visibility F，Ribbon沿实际controller，非Ribbon沿现playback控制代接线。retry／暖恢复只重封attempt，保pose／F／hint／时间／矩阵；真实调度事件可给pose=false模型封新事件头，LastPoseStamp／body不变。Quote四字段与VisitNodePoseAllocations覆盖实际根和每实例线性选键工作。Node1完整definition／逻辑source用v3，PRE2／Ribbon物理key／RuntimeSourceKey不拆；ModelAsset.NodePose只读借现定义，不添第四owner。NodePose BodyKey只含实际矩阵，不含carry／F／时间／attempt，原材质／TXAN proof保持。

### R86ax 静态NodePose正文复用

[计划](R86ax-STATIC-NODE-PUBLICATION-PLAN.md)只给NodePosePrepareInput加可选Previous *NodePoseResult，方法签名保持；definition私有staticBody在compile实际order上一次摘要globals空、各节点TRS为nil或compiledCount0且flags&0xf8==0。完整原输入／State验证及cloneHints之后，仅Ordinary、staticBody、Previous.definition同d、有效InstanceWorld逐位同才共享旧body／BodyKey；否则原完整Prepare，不加Doc／Generation／Key重复拒绝。

Previous仅借本次，不存链、不写旧body或slice。新结果仍原公共Info尾，更新当前Time／Stamp／Key／Camera／PreF及LastPoseStamp=input.Stamp，不是Reframe；Quote保完整上界，visitor按真实identity去重并计新头／旧holder。app只原ordinary非RIBB调用传before.nodeResult，derived／RIBB／DNC不接；ABI／Key／预算域／冷finite／LRU不变，阶段只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## R45 Game KRTX原生wire接口

[R45计划](R45-GAME-RIBB-NATIVE-WIRE-PLAN.md)提供显式Game原生8B报价与Classic／PRE2／Ribbon编译入口；普通及岸浪Game生产请求使用该合同，旧`ParseSource`、`QuoteRibbonCompile`及现有`Compile*Game`保typed16行为。仅RIBB的KRTX二进制mode2／3按每键8B读取，true MDL沿现typed16内部桥，KMTF及其它轨道不改；不依后缀猜reader、不按失败回退。名称和签名沿已接入实现，实际范围见[当前表](CONSTRUCTION-PLAN.md#当前状态)，不再以实施前静态审定描述当前接口未实现。

报价中返回受信版式分歧标志：只在原生二进制RIBB属性区实际扫到KRTX mode2／3时为真，且仅报价成功后可用；它不是完整解析通过证明。纯FX只在解释相同的受信条件下借共同正文；可能分歧时Game与typed各走独立缓存槽。原生受影响Ribbon定义Key按原Key和具名marker确定性分域，raw0／1、无KRTX和MDL不变；原RuntimeSourceKey／PRE2／CRT共享、同runtime不兼容Ribbon定义强拒绝。未授同源双reader并行、额外原型或排序重构。

按`source_asset.go`既有规则，R45目标`SourceAssetParseABI`从2增至3；这不能代替Ribbon物理Key分域。下文R39／R40／R41等`ParseABI2`均为各轮形成时合同，不代表R45目标；Classic／PRE2／Ribbon编译ABI及无差异定义Key不因该常量全量变化。状态只见施工表。

## Game RIBB KRTX与单位矩形UV独立合同

[R44合同](R44-GAME-RIBB-KRTX-PLAN.md)定义`RIBBTextureSlotDomain uint8`、`RIBBTextureSlotLegacy=0`／`RIBBTextureSlotGame=1`，统一字段`RibbonTextureSlotDomain`只在ModelAsset、ModelPoseInput、ModelPublicationInfo、RibbonModelSnapshot及现state私有域／bound。CompileRibbonGame仅准入，producer／真实Publish显式选；构造／prototype／no-pose不预绑。Node／PRE2 Visibility／Ribbon Visibility／Scalar／TextureSlot五域及原身份／预算／相机须在binding／calls／COW／hint／hook／Tick前全核后共同bind，CloneNative六hint0／F0保绑定、warm保历史，Abort／Freeze／旧flight门保持。无PRE2 token／EmitterSnapshot、新State／clock／DTO。

R44形成时Game KRTX仅执行effective compiled0，不改共享classicTrack／Info／Key／ABI：nil／compiled0 no-write，空窗F0零／F1无写，单键先lookup再F，多键沿Game pair／真实global槽／local F0 reset取left原DWORD32。KRTX no-write不等于pose=false；真实pose仍step旧尾UV／年龄并照实际pose报价。形成时raw0／1的8B键有直接native见证；公共reader和源准入不变，typed raw2／3仅按effective0执行。其后整数reader与95D430矩形裸值已[入账](R17-EXISTING-EVIDENCE-INTAKE.md#2026-10-29晚间-r44-krtx补证已收与后继边界)，R45后继合同见上节，不回填R44验收。Game UV纳同RT域：现V3 unitRect内q／rem先F32，Rows／Cols先F32再倒数，age依次vStep／invLife／base各落F32；Legacy旧分支保持，不扩rect API／clamp／finite幅度门或ring数组／额外遍历。

`GameRIBBTextureSlotSourceKey`固定RT1=SHA256(UTF8("game-ribb-texture-slot-source-v1")∥00∥01∥base32)，34B prefix，仅实际Game+RIBB在RS／RV／PV／N／S／M外一次；无RIBB为0。R44形成时同raw且仅RT执行轴变化时typed／Runtime／Shared／canonical／物理cache／prototype／ABI不拆，pureFX canonical0＋值view1双顺序；R45可能存在reader版式分歧时按[上节](#r45-game-krtx原生wire接口)分定义与缓存，不拆同源PRE2／Runtime。known-base前向alias及retain／catalog／所有snapshot／pub／source域强门完整。下文RS／RV等最外表述均指RT1内层。

20B含NUL marker `ribb-texture-slot/1\x00`仅Game1：state在RS后／Doc前raw20＋u8域＋u8bound=22B；VisualKey／catalog在RS后raw20＋LE64域=28B，catalog实际writer为model_recovery.go；draw在RS后T20＋LE32=32B，T=LE64长度＋正文。Legacy0不加新0字节；ring六LE64、clock／PRE2摘要保持，无第三digest／hint复制。

`QuoteTextureSlotWork(domain)`为Game checked128*(1+E)+8K、Legacy0，K逐emitter slot3 compiledCount；E1K0／1／2=256／264／272，每真实pose同c.work一次，按[共享模型发布额度](#共享模型发布工作量合同)在begin前preflight，无新bank。Pose尾RT108使112，World4／Camera68保；State284／285、Info166／Sequence168、Snap157等为[待actual布局](R44-GAME-RIBB-KRTX-PLAN.md#5-布局报价与峰值)，不写已测。两真实SnapshotForRender冻结点、冷010／111、status.View与作者失败边界沿原合同，实施／验收只见唯一当前表。

## Game RIBB 三scalar独立策略与身份合同

[R43审定合同](R43-GAME-RIBB-SCALARS-PLAN.md)只覆盖KRHA/KRHB/KRAL普通Game kind4；实施与验收只见唯一当前表。loader flags&4会选kind1并降最高linear，未暴露该char/profile的V3不从Target、Node、版本或F推断，不把该分支/旧kind0混入本域。CompileRibbonGame仅源准入，低层零值仍Legacy，正式producer/实际Publish显式选择。

A定义`RIBBScalarDomain uint8`／Legacy0／Game1，统一字段`RibbonScalarDomain`只在ModelAsset、ModelPoseInput、ModelPublicationInfo、RibbonModelSnapshot及现state私有域/bound；不加PRE2 token/EmitterSnapshot、GEOS ScalarState或HTTP DTO。首次Publish在任何新binding/COW/hint/hook/Tick前共同核原身份/预算/相机及对应域，全部通过才绑定；构造/prototype/no-pose不预绑。Clone/暖态保原规则，六cache0及ring六LE64不改，不为M18增sentinel或冷F1机制。

三caller slots1/2/5：nil/compiled0保前值，local空窗F0写0/F1无写，单键先lookup/hint后F0复制/F1无写，多键每pose逐f32；不套KRVS缺席1或KP2V单键每pose写。local/global原历史、signed delta/fallback/den与裸槽值叶见计划。KRAL仅write计算q=f32(f32(v*255)+.5)，q finite且[0,2^32)时向零uint32/low8，不clamp v；域外typed Unsupported/Abort，不fallback，no-write不转换。新ScalarGame+Node0+flags3+world后ready+非finiteheight仅在该node ReadTick前受控拒绝；Node1 IEEE、hidden/旧尾不扩拒。

B helper `GameRIBBScalarSourceKey` 固定RS1=SHA256(UTF8("game-ribb-scalars-source-v1")∥00∥01∥base32)，prefix29B，仅实际Game+RIBB在RT1内一次；RV1/PV1依实际消费者在内。GEOS+混合为RS1(RV1(PV1(N2(S1(M3(L))))))，pureFX为RS1(RV1(PV1(N2(L))))，无PRE2去PV，无RIBB不包RV/RS。下文旧轮最外表示其内层。同raw仅RS差不改物理Key/ABI/Runtime/Shared/canonical/prototype；pureFX缓存canonical0、Game值view1，不新suffix或反演/递归alias。retain/catalog显式比新轴。

15B含NUL marker `ribb-scalars/1\x00` 仅Game1写：state原PV/RV后/DocID前raw15+u8域+u8bound=17B；publication VisualKey原RV后/VisualSequence前raw15+LE64域=23B；catalog实际writer **model_recovery.go** 原RV后raw15+LE64域=23B；draw原pubDigest/RV段后T(tag15)+LE32可信域=27B，T为LE64长度+正文。Legacy0不新写0，outer Digest自然含VisualKey，clock/ring/原遍历顺序保持，无第三digest或private hint复制。snapshot/pub/可信asset域逐一同，旧flight持自身冻结根。

`(*RibbonDefinition).QuoteScalarWork(domain)`：Legacy0，Game128*(1+3E)+8K，K逐emitter slots1/2/5 compiledCount之和，不去重/不数raw keys。E1/K0=512、K6=560；checked溢出。每真实pose一次入现c.work，连同原RV/PV/QuoteUpdate/GEOS scalarWork先守[共享模型发布额度](#共享模型发布工作量合同)再begin；false-pose/构造/重封不加。新域拟放padding的0增量须actual Sizeof/Offsetof及原8峰值leaf验证，详见[布局与报价](R43-GAME-RIBB-SCALARS-PLAN.md#5-布局报价及根成本)。

## Game RIBB Visibility独立策略与冷快照合同

[R42审定合同](R42-GAME-RIBB-VISIBILITY-PLAN.md)仅KRVS及同mixed冷010资格。A定义`RIBBVisibilityDomain uint8`／Legacy0／Game1，字段`RibbonVisibilityDomain`只在B ModelAsset和A ModelPoseInput／ModelPublicationInfo／RibbonModelSnapshot及state私有域／bound；ModelNodePublication是PRE2 hook，无RIBB消费者不添字段，PRE2 system／HTTP DTO也不加。CompileRibbonGame只源准入，正式Game producer／实际Publish显式1；无RIBB域0，不借NodeDomain／GEOS ScalarState或plain PRE2 F。

首次Publish与现Node／PRE2门同处，在calls／COW／hook／tick／cache前校enum和独立绑定；构造／prototype／Clone／no-pose Freeze不提前绑。合法RIBB恒full，newRing／Clone六cache0和ring.hash六LE64原样；无sentinel／init／二分兼容或公开首冷F1新机制。KRVS nil／compiled0由caller写1，空窗F0写1/F1保，单键先lookup再F门，多键始终写；与KP2V单键每pose复制分域。

B提供`GameRIBBVisibilitySourceKey`：RV1=SHA256(UTF8("game-ribb-visibility-source-v1")∥00∥01∥base32)。实际Game＋RIBB最外一次，PRE2的PV1在内：GEOS RV1(PV1(N2(S1(M3(L)))))／pureFX RV1(PV1(N2(L)))，无PRE2去PV1，无RIBB旧链。物理typed键／ABI／Runtime／Shared／canonical／prototype同raw共享，pureFX canonical0＋正式view1双缓存顺序；同FullKey与具名base alias强门保持，不反演hash或递归剥壳。retain／catalog显式比新域。

Game1摘要tag为含末NUL18B的`ribb-visibility/1\x00`：state在PRE2段后／DocID前raw18＋u8域＋u8bound；publication在PRE2段后／VisualSequence前raw18＋LE64域，catalog在PRE2段后同26B；draw在w.bytes(pubDigest)后T(tag)＋LE32域共30B，T为LE64字节数＋正文。Legacy0全旁路，clock／ring旧流保持，不复制hint到publication，不造第三digest；精确writer见[序列化表](R42-GAME-RIBB-VISIBILITY-PLAN.md#3-独立域绑定与既有摘要)。

`(*RibbonDefinition).QuoteVisibilityWork(domain)`沿原wallet：Legacy0；Game128*(1+E)+8*K，K=sum逐emitter track[0].compiledCount，不是len(keys)，无SEQS E1/K0=256。checked溢出，每真实pose一次加入c.work，与PRE2／scalarWork共守[共享模型发布额度](#共享模型发布工作量合同)，先于begin／Publish；false-pose不加工作，不改旧QuoteUpdate。

PRE2新增`SnapshotForRender(input PRE2SnapshotInput)`，Input／默认Snapshot完整语义及旧位置式保持；仅effect_frame／scalar_runtime两冻结点显式用窄方法。只省当前Doc owner已知、未pub／两bound false／非retired、无live／flags无0x900、ordinal归属正确的pristine冷row；未知／半失败／已发布／active／retired／live保留。原完整预算和cap不减；真省略才同hasher包装Dfull32＋T(含NUL24B的KKWE-PRE2-RENDER-COLD-1)＋LE64实际输出N＋有序LE64 IDs，共72+8N；零省略原Dfull，仍单Info.Digest。Ribbon只省未submitted且无PosePublished的pristine derived；普通objects与已发布旧尾强门保留，不提前绑域／迟构造／弱renderer门。状态只见唯一当前表。

## Game PRE2 Visibility显式策略与身份合同

[R41审定合同](R41-GAME-PRE2-VISIBILITY-PLAN.md)覆盖standalone PublishParams与mixed opaque PRE2 node两入口；实施与验收状态只见唯一当前表。A定义`PRE2VisibilityDomain uint8`／Legacy0／Game1，统一字段`VisibilityDomain`贯穿B的ModelAsset、A的PRE2PublishInput／ModelPoseInput／ModelNodePublicationInfo／ModelPublicationInfo／PRE2EmitterSnapshot／RibbonModelSnapshot；plain另传`VisibilityPreF bool`。CompilePRE2Game仍只源版本准入，正式producer/Pub输入显式1；无PRE2为0，不借NodeDomain／GEOS ScalarState、presence或文件名选策略。该域只选择KP2V；六公共属性及共享preF按R63／R64／R65，EmissionRate原数学／写门保持。

PRE2 model／emitter及RibbonModelState首次在任何目录／flags／calls／COW／hook副作用前校enum与独立绑定；prototype未绑定，已有clone／candidate／warm保绑定，失败后不以published=false换域。snapshot／pub／token与可信asset域逐一匹配；Visibility1不放宽原World／velocity／位置或lease资格。KP2V每pose默认1、空／compiled0为1、单键不套F no-write；local原preF/hint与global忽略F重置按计划完整选点，源finite派生IEEE只直接>0，不持久新增visibility数值读面。

`PV1(B)=SHA256(UTF8("game-pre2-visibility-source-v1")∥00∥01∥B32)`，B提供`GamePRE2VisibilitySourceKey`。仅实际Game＋PRE2最外一次：GEOS为PV1(N2(S1(M3(L))))，pureFX为PV1(N2(L))；无PRE2仍旧链。下列M3/S1/N2章节的source只述此既有内层。PRE2CompilerABI1／ParseABI2／ClassicABI1、同raw physical Definition／Runtime／Shared／canonical及prototype不拆，pureFX单canonical0＋正式view1；不加cache suffix或旧策略暖迁移。GEOS配对只从已授base重构后包PV1，或同完整Info的PV1(base)具名直接边，保Shared／Runtime强门，不递归剥壳／造通配alias，sameModelDefinitions仍物理键门。

KP2V摘要段只Game1新增，Legacy0旁路该段；七公共属性另按R63／R64／R65／R66在两域纳各自有效hint，Rate实施授权仍见施工表。KP2V独立digest marker为ASCII含末NUL的`pre2-visibility/1\x00`，与PV1 source tag不同；Little Endian字宽和长度前缀固定见[计划序列化表](R41-GAME-PRE2-VISIBILITY-PLAN.md#3-显式载体绑定及现有摘要)。System在现emitter循环从e写域／hint，并由e.model查m读取model的bound／域，hint固定LE32、−1为ffffffff；不新增model遍历或误把model bound当emitter字段。Publication.VisualKey只扩域，原Digest自然包含它，不复制PRE2私有hint；Ribbon snapshot／FrameHash／receipt沿原链，clockHash不改，无第三digest。

C共享plain F依真实anchor/global代、成功发布后F1，按R63用于所有实际PRE2，R64／R65／R66不改此接线；mixed只取node.flags&1原preF；派生保water视觉时间，不能以first／published／frame大小／scalarF猜F。QuoteVisibilityWork的PV项仍Game128*(1+E)+8K7／Legacy0，公共槽[3,5,6,0,1,2]按R66在尾追加4，逐绑定128G＋8K，均为WorkSteps；在planRibbonFrame无RIBB早返前按真实pose一次加入原c.work，与scalarWork共守[共享模型发布额度](#共享模型发布工作量合同)且先于begin／Publish，不加core工作银行。原布局及旧Sizeof合同保持，不用padding预测冒实测。

## Game TXAN完整采样与证明合同

[R40合同](R40-GAME-TXAN-PLAN.md)在既有`ClassicMaterialGameD3D9=1`内选择TXAN新数学，100／110／111入口统一，Legacy0保原；不从NodeDomain、维数、文件后缀或presence猜策略。以下为本轮审定合同，实施与验收状态只见唯一当前表。无新公开域、API、Info字段、State、DTO、controller、clock或第三套digest；SourceAssetParseABI2／ClassicCompilerABI1保持。

私有`classic_texture_arithmetic.go`提供texturePair／textureVector／textureRotation薄分派，Game借已证nodePair／nodeVector／nodeRotation纯数学但不改Definition.NodeDomain。sampleTextureMatrixTimes的三个count／value、Equivalent与publicationProof同步用途；私有classicSampleTextureRotation保枚举值3，末尾新增TextureVector用途，RGB／节点原用途不变。pair保既有window／fallback／回绕，负den只补一次有效当前SEQ跨度，den0为mode0/t0，其余先各落f32再除；publication按R/S/T各轨道真实global时钟。

KTAT／KTAS为逐f32两乘后加及原Horner，cubic槽序固定A.Value／A.Out／B.In／B.Value；KTAR保signed阈值、nlerp归一、Slerp/SQUAD、mode3 caller identity与single／den0复制优先。现±0.5中心与R→S→T矩阵核不重写。三presence、实际ratio／维数、Scalar BodyKey、Definition指针及借用终结规则与数值同步，不只修matrix留旧proof。

实际Game私有Sampler派生IEEE仅免生成matrix有限拒绝与renderer旧UV幅度门，Legacy及raw／外部输入／来源／lease门保原；真实bits进入现snapshot／digest／两48B／旧packet／draw。stage0实际启用TXAN，stage1仍identity且descriptor关闭；default输入不解引用自身TAID并保entry继承，不新增第二stage能力、shader／SPV或矩阵readout。特殊／超未知D3D9 cap像素不立gold，完整原机1:1仍未证。

## Game普通GEOS排序中心与材质语义合同

[R39完整合同](R39-GAME-GEOS-SORT-KEY-PLAN.md)复用现`ClassicMaterialDomain`选择Game源中心与逐f32排序核，不新增公开API、Info字段、State、DTO或clock。parser只从六个finite主extent分量生成私有16B纯值中心／present；Game编译填既有`ClassicGeoset.HasSortCenter/SortCenter`，Legacy仍读原公开有限中心。源运算可生成±Inf，NaN只在后续WORLD可达；raw非finite无私有资格但不新增全局reject，透明仍守现HasSortCenter门。共享parser保原警告触发、删无实际fallback的近似文字。

`M1Full=SHA256(SourceSHA32 ∥ LE32(1) ∥ format ∥ target ∥ 01)`；R39内层为`M2Full=SHA256(UTF8("classic-game-material-definition-v2") ∥ 00 ∥ 01 ∥ M1Full32)`；R40目标为`M3Full=SHA256(UTF8("classic-game-material-definition-v3") ∥ 00 ∥ 01 ∥ M2Full32)`，不从旧N2Full外包。Legacy0完整键／SharedKey及ClassicCompilerABI1保持，SourceAssetParseABI保持2；无生产SourceAsset缓存消费，不建立新框架。原scalar S1与node N2完整键tag保持，正式定义自内向外承接M3。所有Game GEOS含无TXAN／default UV统一M3。

`GameClassicMaterialSourceKey`目标tag为`game-geos-material-source-v3`，按`SHA256(tag ∥ 00 ∥ 01 ∥ Lsource32)`直接包原L；S1／N2 source tag保持，正式GEOS为N2(S1(M3(L)))。Game材质cache后缀为`|material=game-d3d9-v3`，后接原scalar／node后缀；canonical已有Definition.Key／ABI、snapshot／catalog／帧身份自然传递，不加MetaKey。pureFX仍N2(L) view及原canonical node0物理槽，不套M3/S1；同raw RuntimeSourceKey／SharedKey／PRE2／Ribbon／prototype和随机共享不拆。具名paired边只承接当前M3，不登记M2↔M3／N1↔N2或递归alias，物理sameModelDefinitions仍核FullKey相等；新raw摘要自然重建不冒跨轮相等。

Geoset事前240→256B及SourceAsset真实cap／警告39W收费、common Quote源项6n→7n按R39页取整加性组件保守延展；不是旧Quote全域新证明或物理heap峰值，Classic导出／renderer／GPU结构保持。普通与派生同producer保原24B／compare／CRT／draw及packet／flight门。HTTP只用现Handle／Asset／Source／Time／Scalar／Ready／capture，0矩阵或排序word出口；精确算式、分组与证据边界见计划，阶段只见唯一当前表。

## Game节点算术策略与实际域合同

[R38完整节点旋转合同](R38-GAME-NODE-ROTATION-PLAN.md)沿已有`ClassicNodeDomain uint8`（`ClassicNodeLegacy=0`、`ClassicNodeGameArithmetic=1`）与两参`CompileClassicGameNodeArithmetic(source []byte, options ClassicCompileOptions) (*ClassicDefinition,error)`。同Node1显式组合Game源准入／材质／标量／KGTR、KGSC和KGRT；旧三个Classic入口保持node0及原签名／Options，Game完整键承接上节M3（内含R39 M2），Legacy0／CompilerABI保持。不以材质名、后缀或版本猜节点策略，不新增公开API、字段、State或clock。

Node1 FullKey为`SHA256(UTF8("classic-game-node-arithmetic-definition-v2") ∥ 00 ∥ 01 ∥ scalarKey32)`；`GameClassicNodeSourceKey(base LogicalSourceKey) LogicalSourceKey`返回`SHA256(UTF8("game-model-node-arithmetic-source-v2") ∥ 00 ∥ 01 ∥ base32)`，两者输出32B；节点cache后缀保持`|scalar=game|node=game-arithmetic-v2`。GEOS为N2(S1(M3(L)))，纯FX为N2(L)／domain1 view；同raw SharedKey／RuntimeSourceKey、PRE2／Ribbon物理定义与prototype保原。只保已有具名组合到当前N2的严格同源／目录有向alias，不登记N1↔N2／M2↔M3，不递归剥壳；catalog／sample／snapshot已有完整键与SourceKey，不增第三套格式版本。

`render.ModelAsset.NodeDomain mdx.ClassicNodeDomain`仍归可信资源装配；`PRE2PublishInput.NodeDomain`与`ModelPoseInput.NodeDomain`选实际执行域。核心只读`PRE2EmitterSnapshot`、`ModelPublicationInfo`、`ModelNodePublicationInfo`、`RibbonModelSnapshot`同名字段保存实际域，B与逻辑source／定义／帧身份联合核同；单独手填资产域不能放行。`MatchesSource`原三参不变，其消费点另核NodeDomain。

KGRT私有用途`classicSampleNodeRotation`与TXAN rotation分开，nodePair、Equivalent／presence、四分量及publication proof同步真实数学，每次只跑实际域pair。保`ClassicSampleKey.definition`依赖和原Scalar／Publication借用清除规则。KGTR／KGSC四mode与KGRT mode2 SQUAD／mode3 identity分别按计划，不将vec3规则套旋转；Sequence=-1沿既有period／空window兼容，不新增cursor或源排序拒绝。

PRE2首目录／cache／节点／粒子写入前绑定私有domain／bound，m.published不能代替半候选资格；非法或变域在副作用前拒。Ribbon在calls／COW／tick／hook前核并绑定候选。未发布prototype保持unbound，已发布clone／warm／Freeze保域；host仍一次逻辑接纳。纯FX槽保canonical node0，Game返回view；{Asset,Source}目录、fresh恢复核实际域和v2完整键，物理sameModelDefinitions不按实例域拆分，不把旧N1pose迁移成新语义。

仅三条私有核心调用从已校验finite键生成的Game KGRT q／prepared matrix沿可信内部IEEE通路消费；公开NativeNodeTransform、源／外部WORLD／Camera／pivot／root保持严格。三处继续classicQuaternion48准备矩阵，不据C730／1AAC70摘要重写store或加0.5枢轴。Quote／Visitor按现真实布局与共享根计账，没有新持久布局；精确算法及CRT／矩阵末位边界见计划。HTTP／MCP仍0新DTO、endpoint或控制，查询不Sample；阶段与结果只见唯一当前表，历史R37原件冻结。

## Game标量模块合同

[R36 local历史修复合同](R36-LOCAL-SCALAR-CURSOR-PLAN.md)不增加公开签名、DTO、Info、ABI、源域或Key。只在opaque geo／layer项内增加私有uint32 left，MaxUint32表示未建立local历史；raw／left／byte实际sizeof和cap进入既有Quote／Visitor，State仍不含F、clock、Definition或before链。WorkStepsUpper改按128×(1+G+L)+8×K保守报价，K逐实际local绑定完整keys长度累加；分配前核溢出。

正常local F0从window起点前向搜索，F1沿旧hint；count1先更新left再决定raw no-write，count0／无compiled不seed。冷PreF=true或旧hint越当前window仅一次沿旧完整无状态pair输出并存seed，明确是V3兼容，不冒原Game冷节点cache。global／Legacy及R34四mode后级保持。BodyKey不含left，renderer可按同可见正文reuse；host仍接纳新State，原三路readonly结果、source／Time／pub／attempt强门不改。精确私有签名及失败／暖冷合同按R36计划，阶段与通过项只见唯一当前表。

[R34完整合同](R34-NATIVE-SCALAR-PLAN.md)显式新增`ClassicScalarDomain`（Legacy0／Game1）与两参`CompileClassicGameScalar(source []byte, options ClassicCompileOptions) (*ClassicDefinition,error)`，同时选Game材质／标量。旧`CompileClassic`／`CompileClassicGame`保scalar0和原签名，Game键依R40承接M3（内含R39 M2）；Legacy0、Format／Target、ClassicABI和源资格不扩。`ClassicDefinitionInfo.ScalarDomain`保存策略，不从材质名、后缀、SourceVersion或RIBB猜测。

`NewScalarState()`、`ClassicScalarPrepareInput{Time,Opacity,PreF,Publication}`、opaque State／Result、`ClassicScalarResultInfo`及getter精确声明按计划：DefinitionKey是命名类型`ClassicDefinitionKey`，BodyKey／PoseKey才是`[32]byte`。正式方法为`PrepareScalar(before *ClassicScalarState,in ClassicScalarPrepareInput)(*ClassicScalarState,*ClassicScalarResult,error)`。State不含F／clock／Definition／pub或before链；Result只引用next。plainF归宿主，mixed只取publication私有`scalarPreF`，在pose前捕获并随Freeze保存。

FullKey、逻辑源`S1(M3(L))`与只允许的`L→S1(M3(L))`／`M3(L)→S1(M3(L))`严格alias承接当前材质语义；S1自身tag不变，不给旧M2增加迁移alias。同raw SharedKey、RuntimeSourceKey与物理FX保原；纯FX不造标量状态或源。A的`ClassicSampleInput.Scalar`、B的`ClassicScalarResultSource.ResolveClassicScalarResult(ObjectID,AssetKey,LogicalSourceKey)(*mdx.ClassicScalarResult,error)`、`ModelFrameInput.ScalarResults`及`DerivedModelFrame.ScalarResult`保持。C冻结同Doc／revision／simulation的真实对象来源目录，B守现frame、FullKey／Time／Opacity／mixed PoseKey，不新增scope框架或声称三参resolver能拒任意伪造跨Doc替换。

宿主逻辑候选是唯一carry owner，沿effect_frame既有完整接纳点提交。此前失败回滚；此后renderer／GPU失败保已接纳bundle。重送／同Doc新Scene仅pose=false／Freeze重封outer，满足新的attempt序号，不Advance／PrepareScalar／tick／Stand／抽随机。Result不含current attempt；SampleKey仅清新增Scalar及现Pub引用，保既有definition指针和Equivalent依赖。body／pose证明与原source／camera／generation门不放松。

[R86n](R86n-LOAD-PERFORMANCE-PLAN.md)对TerrainScope未Ready且原同身份pending／暖bundle可重送的调用仍只内部延期，不创建新attempt／候选／DNC，保首次完整发布／身份／错误门；[R86ac合同](R86ac-LOAD-DRAW-IDLE-PLAN.md)将安装前等待统一为锁内`loading && (bootstrapJob=="" || jobs[bootstrapJob].generation!=generation)`。advanceModels／prepareModelFrame／historyFrameSource出包／OwnerFramePending／RequestCapture五处同源，advance保原loading且!scopeReady分支，本代已安装bootstrap沿原M放行。帧源保begin／defer endHistoryOwnerWindow后返回nil包，复用现16ms owner idle；不调用SetSceneFrameSource(nil)／SetSuspended或缓存packet，Host.Render／完成轮询／消息及安装继续，旧flight／lease与真实票据不变。当前截图身份校验先行，安装前新请求返回现ErrBusy且不登记pending，已有pending仍沿completion／Close；其余原新采样下限保持。lifecycle两处完成／superseded、playback失败尾及scheduleFailure只在非空bootstrap所属job代为当前时清全局bootstrap／loading，旧job／goal终态、lastError及原c.fail路径不变；原bootstrap空时不清loading的分支保持。原receipt→jobs块就近私有提取，tick的Status／LastPresented外层资格、唯一生产调用与锁时序不变。等待仍用installed／串行owner重基wall、保phase，不补钟；不改作者／RNG算法及逐次消费规则／Save／公开API或线程，等待不推进且不承诺旧等待随机词数相同；未变窗口通常保最后呈现但不保证遮挡／resize／交换链重建后旧画面。阶段仅见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

`QuoteScalar()`及`VisitClassicScalarAllocations`按真根并集计State／Result共享正文、候选峰值与实际header；访问者回调owner按allocation identity去重，预测sizeof不是免计。现playback页可选`Scalar`及Effects三family首条`ShoreScalars`只读冻结bits／byte，精确DTO见计划，不在查询时Sample、不新endpoint／控制／数组dump；逻辑接纳pending不能冒作已呈现，须与既有Ready／capture绑定。实施及验证只按唯一当前表和根整批授予。

## 有限Game Stand与既有接口

[R33有限Game Stand接口合同](R33-NATIVE-STAND-PLAN.md)新增`SelectClassicStandGame([]ClassicSequenceInfo,*kkwerand.Transaction)(int32,error)`与只读`(*PreparedShore).UsesGameStand() bool`。Game从384位中间值直接落53有效位再f32，倒数／乘100各f32；单项合法后total／cumulative仍32位模加，新Game专用wrappedSpan=int32(uint32(total)-1)借同事务Range(0,span)再加1，保共享Range及Legacy入口。只在Ready原构造／clone之后的原Stand点按现mode恰调用一次；nil／零值／无效／明确Legacy不授Game，正式Prepare invalid仍在fork前拒绝。普通DOO保默认序列；无新字段／Key／布局／DTO／setter，不从材质域或后缀猜模式。正式Legacy producer由scene内部证明，旧零mode app回归不冒正式来源。限定证据及两夹具修复见[0.17.13报告](ACCEPTANCE-0.17.13.md)，当前进度只见唯一当前表。

R33合同区分API参数与raw：实际消费的非有限Compiled Stand参数返回ErrPRE2Input且Range前失败，但现raw MDX parser会记录错误并给普通GEOS兼容Rarity0，Classic未消费旧错误，PRE2／Ribbon沿原资格。该信号丢失及Game原pow／CVTT异常仍未闭，不新增普通Classic严格加载门、Info字段或第二解析，也不把它当NativeBinaryRejected。本批有限合法流程、极值Range与真实维护重建条件见计划，实施状态只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。
[R32岸浪内部接口合同](R32-NATIVE-SHORE-PLAN.md)以唯一`ShoreFamily.Slots`保存三族原声明数、有序Ready／已证NativeRejected及真实来源；正常Prepare明确Game请求二进制分派、Game源资格与Game材质域，旧Legacy入口保持。`QuoteGameShoreCompile`与旧Quote共用单遍core，common源项按R39作7n保守延展；私有模式及有序槽事实进入目录键和恢复比较，模型缓存另含实际Format。严格来源读、冷叶信用及精确私有签名见计划，不新增公网DTO或作者动作。证据与边界见[0.17.12报告](ACCEPTANCE-0.17.12.md)，当前进度只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

## R117 同次访客与生产紧凑体

[R117合同](R117-FRAME-MEMORY-LOAD-PLAN.md)的VisitNodePoseAllocations仅在同次只读输入内去重复State／Result／body下钻；单根固定8个局部any身份槽，多根保原map容量。typed身份、首次尺寸／alias／实际cap、回调顺序与首错、root集合／quote／workspace均保持，不缓存跨次结果／共享可写state或退信用。

PRE2生产CPU draw／current／spare直接36B Position3／UV2／Color4；旧108B展开仅测试参考，不保镜像。原v1逐顶点48B hash仍补固定Normal(+0,+0,1)，其它IEEE／字段序与原quad／WORD／排序／R116最终资格不改，仅收窄不可能生产的可变Normal合成输入。真实cap与增长旧新峰值按36B且旧held全计；GPU stream／页Source／shadow／PF／lease、weather／Classic／FW／shader保持，额度不变。阶段与实际验证只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## R116 PRE2完整验证与最终提交

[R116 renderer合同](R116-RUNTIME-WORK-PLAN.md#b完整校验与最终绘制分离)保原PRE2阶段完整snapshot／代／来源／绑定／ABI／目录／Age／长度校验及head／tail／Stage／Atlas首错，只按已审实际错误条件前置，不新finite门。原收集10000前缀、晚R109过滤与排序保持，不回填拒绘位置；最终accepted才构造原quad／WORD／stream并计算geometry hash，未接受项不伪造旧hash。

私有completed域升v2，仍含完整snapshot digest、来源／绑定／eligible／collected／accepted目录、View／uniform／projection和原q24序；主ModelSampleHash可因无receiver slots消失而改变。资产Key／ABI、公开API／DTO及实际接受者shader／灯数学不变。arena按accepted实际cap与增长旧新峰值预付，完整目录／getter工作区、旧current／spare／全部GPU页held仍计；reserve后移所需极端预算错晚于Times的变化获批，不新额度／虚拟账。失败不发布并归还候选，旧packet／lease／真实GPU退休保持。

仅复用原denied map去无用普通自身receiver或无几何PRE2 receiver选择；混合RIBB、非普通／shore／derived／世界尾迹及全部光源生产者不撤，Terrain／Unit额度／评分／R106格cache不改。实施与实际验证只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。
## R116 岸浪WORLD重定位

[R116合同](R116-RUNTIME-WORK-PLAN.md)新增内部纯核`mdx.RepositionShoreModelWorld(world [16]float32, position [3]float32, zRotation float32) ([16]float32,error)`：调用者只传由同rotation的ShoreModelWorld生成且槽内rotation未变的可信WORLD。初构仍走原入口，不重验basis或新增cache／状态。helper只按原finite／0x34800000阈值分支更新平移，保±0与原错误zero返回，其余13字原样，不改旋转算法／Key／ABI或公网输入。

宿主每pose仍完整ShorePose，保当前地形水位／phaseZ及view校验；三position与现world平移位型相同沿用，不同借旧basis重定位。候选world及全部Node／Scalar／PRE2／RIBB／子树／灯／事件／快照在原接纳点提交，联合预算／工作量门不减，失败保旧包及此前独立已接纳globalStep，旧flight不覆写。实施状态与实际验证只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。
[无RIBB派生时基窄修](R32-NATIVE-SHORE-PLAN.md#2026-10-28首轮真实open失败后的派生时基修复追加)允许逻辑owner冻结的岸浪实例Time与文档scalar global分域；保原waterIncrement／sequenceElapsed及local／GLBS适配，不向生产者硬写文档global。renderer保相机、Doc／scene／simulation／sample、实例／generation／source／ordinal、PrepareSampleKey／Sample及digest校验，普通DOO原同域约束和RIBB publication强绑定保持。该V3兼容合同不宣称一般Game GLBS原机producer已证。

[R31普通GEOS外观接口合同](R31-NATIVE-APPEARANCE-PLAN.md)复用既有`ClassicMaterialGameD3D9`限定GEOA RGB／alpha、实例opacity及KMTA层字节的Game逐步float32打包；Legacy保现有x87近似。材质域与源版本资格保持独立，不新增Target／Domain／Info／公网DTO；共同raw publication、FullKey／SharedKey及效果物理源继续按原合同。实际实施与验证状态只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

[R30源资格接口合同](R30-NATIVE-VERSION-PLAN.md)独立于R29材质域：新增`CompileClassicGame`、`CompilePRE2Game`、`CompileRibbonGame`三入口，旧入口及共同Target保持。共享`RibbonCompileQuote.GameVersionAdmissible`仅摘要版本／顺序，Game查缓存前必须核验；二进制须见合法VERS且首VERS前无非空LITE，MDL沿原文本桥。纯效果仅真实满足Legacy资格才复用旧槽，Game独有源用资格槽而不机械拆实际Asset／SourceKey／RuntimeSourceKey；具体签名、共同LITE报价纠错及边界见计划，实施状态只见唯一当前表。`TerrainSource`、岸浪Legacy和DNC不因本合同扩域。

[R29内部合同](R29-NATIVE-UV-PLAN.md)：普通GEOS材质执行域与既有`ClassicTarget`分开，`ClassicMaterialDomain`显式区分Legacy和Game D3D9；`CompileClassic`保原两字段`ClassicCompileOptions`及原两参调用的Legacy含义，Game调用明确指定域，定义Info和完整键保存该域；`Info.DefaultUVBytes`预先摘要仅Game需要的独立完整零UV buffer，用于首开／恢复构造前报价。renderer以defaultUV引用置换可从已校验不可变GEOS重建的旧UV字节数和顶点数缓存，结构静态预测等尺寸，原S／N边界和实际Sizeof须集中实核。两域的原层字段均保留，共同Classic／PRE2／RIBB动画Target、publication与同源强门不放松。域进入普通／岸浪loader、资源cache和逻辑源；[已裁定](../tmp/r29-native-uv-20261028/root/material-key-decision-r0.json)共同动画身份用受信`SharedKey`、物理效果`RuntimeSourceKey`保原，以便同源跨域共享实际原型且不额外消耗随机。Game完整逻辑源从含原请求／来源／替换声明的Legacy源确定派生；只有两域对应且物理源、SharedKey和GEOS目录严格相符，才登记相同的逻辑GEOS token值，原有同域不同声明保持分离。各自完整Key、同Doc恢复及既有联合守卫继续严格检查。具体签名和实施写集按计划及根整批授予，不增加HTTP／MCP DTO、作者动作或新编辑入口。

组合只读出口为`ValidateCompositeSeal()`、`CompositeInfo()`、`CompositeStageInfo(i)`、`CompositeReplayPoint(i)`；前置seal不分配、无Doc／I/O借用，不能替代`TerrainPlan.Validate`的真实前驱门。StageInfo绑定实际Source／Outcome／parent、Doc／Command／Sequence／共同revision、Order及Native／Surface／Blight／Catalog／Palette／special／P端点。Forward每实际叶按本槽真实作者差授位；历史仅一个HistoryReplay Stage，逐target／source／WriteRole／七DWORD位证授信，不以anyWater或History布尔授权整root。root PaletteDelta.Grants为空，叶grant按实际BeforePalette私有重签并严格fold。

M出口为`ValidateMarkerTraceSeal()`、`MarkerTraceInfo()`、`MarkerRefreshAt(i)`及`MarkerRefreshC0(i uint32) (*TerrainMarkerC0Snapshot,error)`。按[R75修复合同](R75-UNIT-ITEM-PREVIEW-PLAN.md#7-2026-10-31追加compact-marker修复)以窄只读getter替代旧`MarkerRefreshNative`完整根getter：每个真实回调在原时点封存Set矩形内的C0及全部七个KnownMask，不再为marker持有完整Native前缀。`Info() TerrainMarkerC0Info`纯值返回真实读取根的`Key`、`SourceSHA`、`InitializationKey`、`Width/Height/PointCount`和`SetSourceCellRect`；`Key`仍是该call的`ReadNativeKey`，不是compact正文伪造的Native键。`C0(slot uint32) (uint32,error)`只读本次捕获，不借可写slice，不从最终根补值。

每格私有typed正文为C0值及`[7]uint32`已知掩码，共32B；捕获用真实`Record`，不提前`Require`。B在原`ShadowEnabled`门后才消费C0；未知时保持`water.NativePointUnknownError`的原Slot、Required与完整KnownMask，关闭影子不新增未知位拒绝。`PrefixIndex/PrefixCount`保来源次序与目录含义，目录按真实Key／两来源key／尺寸纯值去重，不持Native指针或uintptr身份账；各call仍有独立矩形快照。Ordinal／LeafOrdinal／Source／前后Order／SourceTraceKey／ReadNativeKey及Clear、Set矩形全保。捕获封存时生成正文封印，TraceKey／Seal核来源、数量、封印及原Doc／Revision／Order门；消费复用已封typed体，不逐层重读或复制正文，不提供任意快照公开构造。

ScheduledBuild／Material、NothingImmediate及CompositeHistoryTarget均在各自真实时点捕获；父composite按原序共享child已封正文，历史目标从该次真实目标根捕获，不用最终Native重读替代。原root／叶的真实Native端点、Surface及旧flight仍按原生命周期持有。实际Set面积、快照头、来源／引用目录、容量扩增旧新并存均分配前沿现信用计价；共享正文按物理所有权一次入账，父子目录各按真实cap计，RetainedBytes／ExportBytes及暖尾账同步反映实际持有，不抬限额或扩大scope。

[n5补订](../tmp/r25-560280-delivery-a2-r0/contract.md)规定Set halo向矩形内部扩，空Clear仍执行Set。P只从现`cliff.State.NativeTileQueryInfo()`取得Mode1正常rules-null的KnownUniform00纯值来源、逻辑target／query角色和dirty／producer／consume顺序，不构造2N数组；cold取现Cliffs.State、CP取现CliffRecovery.state、tail取Plan.AfterSurface，不新增宿主冷注入口。`ScheduleTileQueryProduce=12`、`Consume=13`追加原1..11；P pass在low/build之后，仅消费尚pending8，Build清8只记reset。

宿主[固定目录](../internal/app/recovery.go)覆盖八个work各四retired加现尾四条，最多36 holder。按`*TerrainPlan`唯一计完整R、按`*ChangeSet`另计真实公开正文；同Plan的不同正文不互相抵扣。两组36指针与两int的实际`unsafe.Sizeof`在64位为592B，另计唯一Controller的C常驻；所有return清引用。M实际warm CP／逻辑P各守同Doc／layout／definition／Order身份；SourceKnownWarm与CanonicalProof分开，无refresh旧height／M只推进bound Native／Order，unknown CP不放宽原强门。这些源码合同不能代替CPU／race或恢复新帧证据。

2026-10-27：R24／0.17.4新增内部Go `ReadHistoryBudgetSnapshot(docID)`、四参 `BindHistoryBudgetPolicy(docID, revision, workspaceCeilingBytes, policy)` 和纯值HistoryBudgetQuote，见[精确声明](R24-HISTORY-BUDGET-PLAN.md)。snapshot一次Doc锁返回实际DocID／Revision／HistoryEpoch、原四uint64 TerrainBudgetCosts、HistoryManagedBytes及HistoryTransferLeaseBytes；TransferLease已含Managed。没有新HTTP／MCP字段或B成本struct字段。所有新Doc绑定，原RampReady域K=512MiB，legacy只checked计量K=MaxUint64-1。

旧CAS合法memo由Doc先裁决，baseline不提前拒绝；fresh quote再核实际基线／请求CAS，重放零callback／Final／epoch／新H信用。宿主同job至多3attempt，仅Busy在实际finally后1ms／4ms ctx退避，原写动作一槽、Begin／End零槽；中间不发布失败／authorCommitted／尾。限定CPU11＋3＋1归并15主63子、首次race15主63子／3包及HTTP四完成新帧已通过，详见[0.17.4报告](ACCEPTANCE-0.17.4.md)。CPU owner夹具renderer=nil，真实Tick／Capture源码接线与HTTP新帧分别承证，不冒全部公开接口／qualified DOO成功流额外验成。

2026-10-27：前版有限已验[R21／0.17.3](ACCEPTANCE-0.17.3.md)。内部SchedulePathingResult／Consumer、严格PrepareSchedulePathingConsumed及Stage只读ProjectAuthorPoint已接线；真实Pathing门遇nil typed拒绝，逐call返回selector1与最后实际键，末尾仅Bind，合法legacy不回退live Doc。延迟HeightAuthor plumbing已退休，即时height/raw guard仍为V3兼容裁决；无新增公网DTO／history／Trace或预算架构。六包／29主、真实HTTP／恢复／Save与新PID门通过，[R20分域](R20-NATIVE-CONSUMERS.md)不授PREM／对象重选。

R22只维护[既有交付事实](R22-KKWE-DELIVERED-EVIDENCE.md)，无新增公有DTO／动作／版本。KKWE样本状态、矩阵／灯和rawRT已有，仍缺的资源绑定／完整FX历史等不扩大接口；现V3桥代码不改。导入Center与非对齐空间映射已实现，原5F37A0 special全表偏移所属完整父流程未证，不能据leaf发明地图平移命令。

2026-10-27：前版已验[R18 C-1／0.17.2](ACCEPTANCE-0.17.2.md)，该版内部HeightAuthor当时实现V3正向高度保暖WPM兼容策略，未新增公开字段、端点、history／Trace／预算架构。raw Height与五工具保原能力门，Undo／Redo仍完整Build／真实M后刷新；CPU按27＋2归并及race首次各29主45子、HTTP四图／两Save／新PID冷读通过。[R19纠错](R19-CALLBACK-DOMAIN-REVIEW.md)明确原CT523是manager this，54A650是对象桶扫描及条件虚回调；不能据此立原terrain layer0即时差异，原机新采与取消预检不恢复。

前版R18 C-1沿既有worker／cloneJob／boundedJob公开合同：Brush.Change清空，Brush仅返回笔画元信息；Job.Delta才是有界变化正文，T超worker合计256时为nil／true。HTTP验收在活动笔画同版本额外全读作者／selector3，不增加作者、Save或capture；End不虚构帧receipt，Save使用实际保存receipt，Recover使用新安装帧目标。接口未为测试扩展，完整数据流与完成门见[该版报告](ACCEPTANCE-0.17.2.md)。

前版已验[0.17.1／R17 A-1](ACCEPTANCE-0.17.1.md)，只修内部地表tag分档与object／blend分组；HTTP／MCP、渲染ABI和保存接口保持。根CPU／race各8主16子、120×64单scene单copy Vulkan及现有队列的一次texture单stamp＋Undo两新帧通过，完整289×7和4096 WPM匹配，Save0。实际EXE来自干净e7ad497，后续维护提交不替代构建来源。

前版[0.17.0／R16](ACCEPTANCE-0.17.0.md)接口基线沿用，本批未重跑R16：普通CModel／通用shore的RIBB、GEOS／PRE2混合发布、全静态层、作者／暖恢复与保存冷开在受支持域通过。该版修复验收检查点为`105c6faed3b1e9d5b75cbf584f8e84bfcadea744`；该版EXE实际来源为其报告记录的a75852e加构建时dirty，不以后版来源追改。类型全文以下列V3源码链接为准，旧失败与阶段差异见正式报告和历史报告。

**原软件一手事实与原机取证由用户交付。** 代理只消费用户证据及既有已封事实做V3实现、修复与集中验收；缺证时提出[明确数据需求](NATIVE-EVIDENCE-REQUEST-R17.md)，不自行重新取证。隔离／自建D3D8／driver原证预检已取消，旧tmp/bin计划与部分源码只作历史保留，不自动恢复。当前分工与约束见[AGENTS](../AGENTS.md)、[施工入口](CONSTRUCTION-PLAN.md)和[协议与证据](PROTOCOL-AND-EVIDENCE.md)；R16成果和总产品目标保留。

[ModelFrameInput／DerivedModelFrame](../internal/render/types.go)带Ribbon snapshot／bindings／object ID／draw目录／ModelPublications，派生模型借同体Publication。Classic key只封强验小值／Digest，不持大publication；B frame／page／progress只持自身几何／GPURef／小值摘要。当前、旧缓存Input及候选的共享根沿[A的RibbonRootsOwnedBytes消费桥](../internal/app/ribbon_runtime.go)计入128MiB model运行银行与64MiB publication／snapshot联合银行，实际所有权和生命周期不由最终可见集合代替。

冷准备使用[ModelPreparationCredit／ModelColdLimitBytes／VisitModelColdAllocations](../internal/sceneimport/model_budget.go)：1GiB联合信用（R81b由256MiB提高，与app进程级冷账`effectColdLimit`同额；原生无此硬上限，上限只拦病态输入）覆盖编码源、编译工作区、实际保留正文、可达纹理／mip及目录。入口[PrepareWithProfile／PrepareRecovery](../internal/sceneimport/import.go)末尾单一可选credit，在Size／同源Read／quote／decode前授信；visitor按稳定allocation identity／bytes去重，同identity异bytes typed拒绝，私有非零leaf／收据不回指bank／credit／Prepared，目录入账。冷holder到对应B Close返回才退，跨Doc同SHA不假定共享。

[PRE2 BeginStep](../internal/war3/mdx/pre2_runtime.go)可选预算仅相对最初配置收窄本事件，零继承有限配置，C零剩余先拒。上述为显式owned预算，不冒Go heap／driver实测峰值或原机完全等效；产品Identity／Digest保原语义，文件来源不计算文件hash。

此前[R15／0.16](ACCEPTANCE-0.16.0.md)的特殊热作者及更早受支持接口继续有效，形成时验证和限制保原报告，不作为当前版本或暂停状态。

## 仍有效的R15接口与所有权（受支持闭环已验）

完整声明见[A exact r1](../tmp/r15-20261026/a-interface-r1/api-r1.md)和[C跨层合同](../tmp/r15-20261026/c-audit-r1/runtime-api-contract-r1.md)。Action为`special.edit`，`Command.Special.Steps`有序且每步唯一Place/Remove/Reset：Place{TypeID,World[2]}、Remove{Handle}、Reset{Handle,TargetTypeID,World[2]}，不加Angle/Scale/Z/seed/raw+4。Place拒绝/None是Noop不flip；Reset失败整笔回滚，公有Remove/Reset只授当前原生首origin Handle。

A定义`SpecialEdit`、`ApplySpecial`、唯一动态`special.Definition`与`TerrainPlan.SpecialTransition()`，C实现固定完整cold universe和`SpecialCatalogProvider`三法（ResourceUniverseKey/QuoteSpecialCatalog/CompileSpecialCatalog）、同FIFO桥和纯DOO encoder；B沿同体Plan验证/Quote/Build/CP，不增平行SpecialPlan或普通Object链。cold先纯admission探测实际active，再准备资源与唯一CompileCold；不把热C类门反加旧冷尾，也不从盘补Native未知。

只读为`ReadSpecial`/`ReadSpecialChoices`，A定义DTO/observe，C实现controller；Doc和Controller提供`StateForRead()`，只外部state调用。[R75读取合同修复](R75-UNIT-ITEM-PREVIEW-PLAN.md#11-2026-10-31追加state读取与special小头发布修复)将现atomic view作为私有`documentStateView{state State; special specialReadHead}`成对发布：`publishState`在原`d.mu`内封同版纯值小头，外部`StateForRead`取已发布配对值，仅经短`specialReadMu`登记原八窗，不再为捕头等待整M的长Doc锁。公共State DTO、HTTP／MCP路由与app／observe产品入口不变；不以TryLock跳capture、假成功或另建异步缓存替代。

八窗只登记真实外部已发头，同头去重／满窗驱逐保持；未来未发头拒绝，精确绑Doc／revision／order与私有作者边界，0不作通配。special查询仍持`d.mu`核真实当前domain，再短锁查窗；Bind／Close沿Doc锁→短锁清窗，短锁不得反向取Doc锁。`BindNativePoints`成功尾就近`publishState()`，随State发布实际Native小头；PathingRules／TerrainRuntime／SpecialUniverse保原成功尾发布，不登记绑定前无Native的旧头。正常M跨越的已发头保持原`SpecialViewInfo.ReadFrozen`语义，作者及同rev运行Noop的requiredOrder仍使旧头失效；不把分页查询改成不校当前域的缓存。内部／GUI State不捕头，作者已提交／GPU失败不借render scope猜Order。

新增固定小值成本只在原Doc账一次计，窗口不保活Surface／Definition／Native根、不扩槽或额度。R15既有REST／MCP结果按原报告范围保留，本修复实际验证只见施工表。Definition.AuthorKey/B SpecialAuthorKey为runtime canonical尾SHA，Doc effective/saved另域；普通B桥top另域；Center导入／非对齐映射已有，special全表偏移完整父流程仍UNKNOWN。

普通MDX与shore共用真实消费者，独立PRE2Definition允许纯效果；五height接完整水/邻水约束。Open profile登记on/off，Brush不接任意bool/rules。资源预冷、实例创建、三域随机、phase及GPU退休分别持有；R14受支持源/作者/派生/恢复/保存身份已验，完整目标及未覆盖域仍分开。

## 依赖方向与 owner

nativehost/observe调用app，app分别调用editdoc、sceneimport和render；editdoc只依赖相应原生纯核，sceneimport可产出render DTO。observe只接app.Observation，app是宿主桥；editdoc不依赖render，原生纯核不读取资源或宿主状态。sceneimport提供受信冷定义、资源和能力，render只消费已准备输入。

| V3职责 | 范围与接口入口 |
|---|---|
| A | 原生纯核、[editdoc/types.go](../internal/editdoc/types.go)、[Document](../internal/editdoc/document.go)、[TerrainPlan](../internal/editdoc/terrain_plan.go)、[observe](../internal/observe/types.go) |
| B | [render/types.go](../internal/render/types.go)、局部 Apply/调度/恢复、GPU资源/旧flight与构建PE接口 |
| C | [app/types.go](../internal/app/types.go)、[sceneimport.Prepared](../internal/sceneimport/import.go)、资源/能力/桥接/宿主及文档 |

此表只说明V3职责，不表示这些owner正在施工或获得本批写入／取证授权。根只协调、源审、集中验收和串行Git；实际阶段白名单另行冻结，新增跨界类型先定签名、所有权、错误和预算，再由所属owner实现。地形编辑及验收继续HTTP／MCP，不恢复取消的新GUI要求。

## 权威作者与历史

Document唯一持有DocID、作者Revision/SavedRevision、完整W3E 7B点/原表、DOO作者身份、历史、四层pathing及原包保护。公开核心为 Open、InitialScene、Apply、BeginBrush/StampBrush/EndBrush、Undo/Redo、State、矩形查询、SaveAs与Close；当前签名见[作者实现](../internal/editdoc/document.go)、[笔刷](../internal/editdoc/brush.go)、[查询](../internal/editdoc/query.go)、[保存](../internal/editdoc/save.go)。

- Meta为CommandID与ExpectedRevision；app另核DocID。成功/Noop命令先memo后CAS，同请求重放不重放delta；失败不消费成功memo。
- TerrainPointChange保存完整Before/After [7]byte；DirtyMask描述类型化潜在派生域，不授予写位权限。对象Updated保存前后正文，ObjectEvents保实际拆挂顺序。
- 一个手势分多Stamp即时发布，外层一次历史；取消只终止输入、保已提交可Undo。历史预算整事务预检，不能截断既有历史。
- `HistorySource`在接纳作者入栈时封存；普通点历史回放已封净记录，special按原父/子组的hot0原语和origin首匹配回放，不能只reverse最终写集。scheduled维护Kind不代替原作者来源；水高度/普通cliff水尾分别由可信来源、Origin和完整7B授位，不凭History布尔放行。
- Apply/Undo/Redo在任何作者页、历史游标、随机状态或贡献发布前，完整核意图、实际点、全部halo、政策与预算；未支持真实消费者整事务拒绝。
- 作者稳定Handle与运行slot/generation分别表达。RuntimeAngle为权威运行角，冷兼容只做一次；运行态角变化不冒DOO作者字段变化。

已验工具为五height、texture/blight、cliff五算子/ramp、deep/shallow及独立`special.edit`。Noise复用low14/共享随机并忽略Shift，无强度/seed；deep/shallow仅经Water{CliffID}与opaque Origin授水word/WaterFlag，普通cliff水尾亦核真实Origin。special有序Steps不混普通Edit/Brush，renderer能力不自行授写位。

## 同体地形计划与暖态

[TerrainPlan](../internal/editdoc/terrain_plan.go)封存真实前后Surface/Blight/Layer/Author/Palette键、事件Order、Scope、Schedule、路径依赖和资源成本；opaque计划由A生成，公网不能填自证键。C消费同体计划适配B，不凭工具名重推近似变化，B独立核7B净证和真实接纳边界。

[TerrainRuntimeBinding](../internal/editdoc/cliff_rules.go)把受信冷Catalog、Surface及预算接口一次绑定作者；[app/terrain_plan.go](../internal/app/terrain_plan.go)、[deltas.go](../internal/app/deltas.go)接入同一尾链。首次logical cold、PN-up/bounds bootstrap和后续Maintenance分别识别；完成帧须覆盖真实目标scope，不能把旧scope结果当新执行完成。

完整MaterialUniverse由C冷准备。作者GroundIDs可合法append且保完整原序/重复/首匹配；每块BuiltPalette与Executed缓存独立。纯表变化可有作者revision/保存头变化而无空点历史，Undo不缩sticky表。真实normal tag直接取index，stock0为FF，CornerMask与F0空组标记分域。

成本区分累计分配、同时峰值、返回后保留与导出；候选/实例限额、共享根并集、三checkpoint与四尾信用按真实生命周期预扣，不用提高限额或清空旧尾逃避。详细冻结合同与实测限制见[0.12报告](ACCEPTANCE-0.12.0.md)及其两份修复计划。

R14具体实现桥见[运行API补订](../tmp/r14-20261025/c-runtime-api/runtime-api-contract-r1-implementation.md)：InitialScene统一持NativePoints与WaterResources；ChangeSet传A opaque NativeDelta，TerrainPlan含Native双根、Stage与连续Order、WaterInfo/Ensures和CliffPaletteDelta。Stage仅受信外层batch消费，不放宽普通same-rev维护门。TerrainWaterOrigin/原HistorySource与完整7B共同授位，Origin0 readonly信息不授位。

完整Cliff头发现由既有v3_cliff_choices分页当前头＋Master缺项，给FromMaster/ExpectedAppendIndex/StoredType/ConsumedCliffID；资源universe与逻辑头分域。CompileCliffPrefix核真实旧头与ModelID/来源不改义；CP保自己的旧catalog/hash/native，tail逐前缀到最终目录，不用最终Catalog覆盖旧CP。

Dormant clock仅保同宿主整数tick游标，真实ensure后沿原增量接续，暖全干不清相位。Native D/旧CP根物理页并集、活动prefix候选D、私有catalog元数据与共享冷GEOS/纹理分账；首次水Quote按AfterCreated type1预扣，旧flight引用保真实生命周期。

Native只经opaque已知视图读取，原盘保全不补运行未知；Deferred高度作者不抢PN，Plan.AfterSurface.Native与NativeAfter封存/验证同体，后续维护再更新normal。原字段实际所需未知会typed拒绝，不由全图尺寸自证或拒绝。

## 受信资源与能力

[Prepare/PrepareRecovery](../internal/sceneimport/import.go)在后台准备独立候选；地图优先，明确缺失才进入客户端归档优先序，坏读/坏容器不换来源。每份已消费定义/纹理/模型保实际路径、来源、长度/SHA和字段状态；缺、空、稀疏、坏值不混淆。没有新模块消费者的未来字段不半接。

[CapabilityManifest](../internal/sceneimport/capabilities.go)、[TerrainPolicy](../internal/sceneimport/terrain_policy.go)、[topology政策](../internal/sceneimport/topology_policy.go)核同Doc、真实调用期View、完整实际闭包、已准备资源与消费者。借用View同步只读、调用后失效，不retain、不重入Document、不做I/O；HTTP客户端bool不能授予能力。

Profile只有实际主网格/全部消费者、pathing/footprint与固定shadow已知且完整准备后才Editable；不再沿用R1“只能pathing=none”的旧限制。unknown和未支持FX继续明确拒绝。Special pathing footprint不能替代实际模型XY读取范围。

冷摘要是来源事实，不是当前热几何全文。潜在完整水/shore资源预冷与实际类型创建分开，count0不读无用stem；无关潜在坏资源不阻合法干陆工具。special完整fixed universe包含legacy active与可作者C候选，热类门不反加旧冷尾；当前作者目录、冷provenance与按需typed unavailable分域，见[0.16](ACCEPTANCE-0.16.0.md)。

[cliff getter](../internal/sceneimport/cliff_catalog.go)保Field/Raw/Effective及fallback-groundTile来源：Upper已知空/首byte`_`回Ground，Ground同空返回零，字面NOTH才标Nothing。55EDC0(0)返回−1且不append/取纹理，结果F与字段类型分域；缺、坏、模型stem与纹理严门不放宽。

R13实际桥见[实施接口收口](../tmp/r13-20261025/c-native-facts/runtime-api-contract-r1-implementation.md)：独立PRE2Definition允许纯效果；逐emitter纹理保源TextureID/TEXS/ownID，真实profile替换保sampler。RuntimeSourceKey与AssetKey、LogicalSourceKey分域，当前缓存归一和最后Doc owner释放属明确V3策略，不能冒原缓存完全1:1。

PRE2固定VIEW法线经相机正交转置到Unit light域为V3光照桥，原Gx传输未完整闭证；合法零段NaN保原sample/quad/hash后由shader安全裁去非有限primitive。两者不以产品控制点通过替代原D3D像素对照。

## app、renderer 与宿主

[app.Command/Job/Snapshot/Observation](../internal/app/types.go)是唯一公开桥；队列64、Job元数据128，公开delta最多256项并标截断，作者事务正文保持完整。观察协议和MCP工具见[协议](PROTOCOL-AND-EVIDENCE.md)，类型实现仍归A的observe。

worker执行Open/Save/恢复；R13由[ProcessRuntime](../internal/app/process_runtime.go)统一串行作者和FX CPU事件，宿主线程保GPU安装/Apply/绘制。原序为GlobalStep旧参数→实际Schedule建退→water/shorepose→对象pose→Snapshot；Publish可按原立即Step，重试不再推进。冷候选按generation接纳，同Doc恢复保现运行体和完整尾。

Open仅选择`kkwe-water-limits-on/off`，省略on明确采用原fallback；State给ID/值/来源，RulesID绑定同值。raw `edit.Height`保原干陆/完整halo入口，宿主仅在真正新Apply政策期标记，Document的memo/CAS/Noop优先级保持；Brush五工具走135，Undo/Redo不包raw标记。

只读PRE2 Snapshot绑定Doc/Revision/TerrainOrder、SimulationRevision/SampleSerial、两phase与CameraRevision；`PRE2DrawModels`明确本帧可提交集合，非resident Active不因仍活就全图Draw。实际完成包`Receipt.PRE2SampleHash`直通PNG，State逻辑Effects/SystemDigest与它分域。

[render.InitialScene/ChangeSet/FrameIdentity/Receipt](../internal/render/types.go)区分DocID、作者revision、Scene/Token/View/ViewEpoch、相机、环境、SimulationRevision/SampleSerial。ApplyAccepted不等于完成；真实completion和present齐全且身份匹配才发布新帧。共享backing仍由旧flight/lease持有时不可覆盖。

[R86o](R86o-MEMORY-LOAD-PLAN.md)唯一Go入口`TakeSceneModelTextures(scene InitialScene) InitialScene`零分配设置私有inline标记，将目录／mip／pixel backing全部旧别名转只读；普通未Take Open保原eager复制隔离，三个Prepare仅完整成功尾部Take。B原sourceTextures改TextureAsset值并按真实布局报价，可信`SamplingExistingModel && ModelSampler`独立保asset强引用，eager／首用成功仅清值保key，shade看exists；无新opaque对象／pending目录／C信用字段／全局cache或sceneCold整源回指。冷Open保原key／重复／sampler与实际选中mip校验；mesh／天空／PRE2／RIBB／贴地image／splat首用才原FW登记，有效ref才进binding／packet。登记错误由Open移至首用帧，沿现RecoverRequired=true与同Doc原recover，不改FW／frame／completion／旧flight退休；清B引用不等于其它owner立即释放共享像素。

[R86z合同](R86z-MODEL-BLP1-PLAN.md#模型blp1的最小接入)沿[R86p](R86p-LOAD-MEMORY-PLAN.md)单纹理源扩模型BLP1 palette：私有源／Go入口统一为modelBLP1Source与`TakeModelBLP1Texture(asset TextureAsset, encoded []byte, decodeWorkspace uint64) TextureAsset`，不留旧JPEG兼容wrapper或新增格式／接口字段。只消费已完整冷解／按原RGBA及全sampler算旧Key的候选；JPEG保`len(raw)<Σlen(RGBA)`，palette用`cap(raw)+256+len(levels)*sizeof(TextureMipRGBA)<Σcap(RGBA)`，不经济保像素。encoded旧别名只读，新小mip描述符保尺寸／顺序、Pixels=nil、不改原Levels。`ModelBLP1Allocation()(identity any, bytes uint64)`只读报私有owner及真实对象／编码cap，`ModelBLP1DecodeWorkspace() uint64`报首用额度，不暴露raw；modelBLP1Workspace复用原header quote，真实JPEG SOF helper modelJPEGQuote及TakeGroundJPEGTexture／ground资格保持，ground／water／TGA／DXT／天空不扩。未Take普通Open同步解码／eager复制，Take沿原唯一首绑点decode实选原级再FW登记；成功仅清本renderer源值，Prepared／恢复owner可继续保活。C沿原lease原子移交／真实cap兑现退款与tracked域，纯Classic不扩入1GiB effectColdCounter，transfer不足仍预算失败／整fork回滚；全部源首用解码与几何workspace沿最终scene取max，keep前预付、逐credit单计并持至最后holder Close，不冒物理常驻。首用错误／旧flight／lease／恢复保持。R86p的cliff单次M增减计量仍保before／current／真实held、精确Owned／exclude-before live与scratch预付，最终Retained独立union；不跨M或增State／Plan字段。实施与验证状态仅见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

[R86ae合同](R86ae-MODEL-JPEG-VALIDATION-PLAN.md)仅给classicTexture内经济BLP1 JPEG另立编码纹理域，接替上段该子集的旧RGBA Key与冷像素物化要求；主mesh／PRE2／RIBB及普通附件等实际消费者同源使用，非经济JPEG／palette／TGA／天空／地表／水／天气原路。新Key固定为SHA256依次输入：ASCII `classic-model-blp1-jpeg-encoded-v1`及单NUL字节、LE32解码语义版本1、LE32完整sampler flags、LE32逻辑mip数、按级序各LE32宽及LE32高、LE64完整raw长度、raw全部字节；不含路径或cap。尺寸为原native裁取后的目标，版本1绑定现DecodeNativeMip像素语义，未来像素语义变须另换该版本；不升MDX ParseABI／ClassicCompilerABI。相同编码与采样可共享；同像素不同编码或未读尾字节不同允许拆分，不证明raw与旧RGBA身份等价，不设规范化／alias或跨Prepare缓存。1×1后槽及尾字节仍不解析／不拒绝，但完整raw使它们参与新Key。纹理binding自然进入ModelAsset canonical及恢复CatalogHash，R86q成功请求cache在该子集承接新域Key；逻辑SourceKey／RuntimeSourceKey保持原来源规则，同Doc恢复仍核完整目录，不给旧RGBA目录暖迁移资格；地表MaterialUniverse与作者／Save无变化。

内部`jpegscan.Frame`仅含Width／Height／Components三个int字段，`Validate(data []byte)(Frame,error)`复用原parse／MCU熵／完整幅值／DC预测器／边缘块／restart；[R117](R117-FRAME-MEMORY-LOAD-PLAN.md#cjpeg唯一熵循环的可选系数输出)沿唯一DC／AC循环以nil输出省验证及原padding的64系数物化／反量化／ac位图，原顺序全分量单扫描仍不建分量缓冲／IDCT／像素；实际Decode系数与像素保持，bitReader／首错／零量化完整幅值不变；渐进或子scan保原decodeStandard完整回退，不扩拒绝或顺带优化算术。`blp.ValidateNativeJPEGMip(data []byte,level int)(width,height int,err error)`返回原native逻辑尺寸、无Pixels；仅拼接候选验证失败才试独立scan，胜出后分量／尺寸覆盖错误不重试。C经济预判复用Probe及MipCount，按逻辑尺寸到1×1求Σw*h*4，异常仅回旧路、不提前报错；原目录预扣、连续级／缺尾／空洞、逐级quote与128MiB顺序保持，坏正文冷发现后仍白替代，I/O／来源／取消／信用失败不替代。每级q.Retained只作原Workspace内临时准入预留，非实际像素持有：原峰值预扣后验证，保留该虚拟额度至transfer或duplicate分支全部退款；最终仅计真实source／encoded cap／descriptor，不能因Pixels=nil跳账。原Size-Read、lease原子移交、实际cap退款、成功请求cache／nested整体回退及首用完整selected-mip decode max／keep到最后Close保持；首用仍原DecodeNativeMip与FW登记、旧flight／lease不变，公开DTO／字段与FW不扩。阶段与验证仅见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

[R86q](R86q-LOAD-CACHE-PLAN.md)在单次Prepare及现nested-fork内缓存成功未替代纹理请求：规范化base＋完整sampler flags映射原content key／胜出扩展／ResourceSource。命中仍检查取消、沿原modelRead元数据预扣补当前modelStage.sources，并按本次request／rawFlags／replaceable重算LogicalSource；asset从i.textures复用，保完整mip／旧Key／R86p私有JPEG源。首次TGA→BLP及missing／替代／I/O／取消／credit失败原路，失败不cache；新map沿原fork复制／接纳／信用及整体回退，不实施delta-journal。末次模型请求后清cache，不进Prepared／sceneCold、不跨Prepare／Open，不新增公开API。

[R86t](R86t-RESOURCE-COMPOSE-PLAN.md)沿原Take全纹理目录只读合同，将`SamplingNativeWater && !ModelSampler`纳入原首用待登记目录；普通未Take Open保eager复制隔离，冷Open仍执行textureSampler／FW等价完整mip及水asset校验。sceneTexture原唯一登记点返回实际冻结水帧有效ref后，appendWaterRun才消费；不改水相位／当前帧／资源身份或FW。水首用错误沿原RecoverRequired与同Doc恢复，旧flight／lease／退休保持，不扩大Take所有权范围或新增公开API。

[R86u](R86u-SHARED-SOURCE-MAINTENANCE-PLAN.md)新增一次M内不透明blight.ScheduledMaintenance：BeginScheduledMaintenance预付后量Owned，第二返回值仅scratch进Doc.docLive；Apply第二值为相对M.before新增。仅meta／chunks两root均同一指针才复用账并精确调整State头／DocumentID，真COW／Records／几何变化完整刷新，成功才切current；RebindSurface封键、Plan前退scratch、Retained独立union，原API保持。另新增`Document.ReadOriginalTextureView(name string) ([]byte, error)`，仅私有originalReader成功独占body可入cache后按真实cap只读借用；普通读取及W3E／DOO仍Clone，Close／驱逐不覆写。classicTexture仅对具体*editdoc.Document类型断言成功者opt-in；泛Map／未知wrapper／fake（含嵌入Doc的方法提升）仍原ReadOriginalMember，不用同名可选结构接口绕过来源或失败语义；强Go slice保JPEG／旧flight，不加通用lease／State或Plan字段，不扩公共Map接口。

[R86v](R86v-COLD-ASSET-MEMORY-PLAN.md)新增ClassicDefinition.GeosetGeometryCounts(index uint32)(vertices,indices uint64)，调用者保证冻结GEOS序号在Info.GeosetCount内，零分配返回lenVertices/3与全部Draw.Indices计数，不暴露slice或改compiler ABI／Key。纯QuoteClassicGeometryWorkspace(InitialScene)(uint64,error)遍历Models／Sky.Model，取逐GEOS实际Vertex／uint32转换最大workspace，不深导出或借Retained倍数。经典Open保深导出、box／UV及完整冷校验，转换／CreateGeometry只在原屏外门后或sky首用；成功才存ref，第0项自身成功才同步旧geometry，GeometryCreated仍Open逻辑目录计数，首用错误沿RecoverRequired／同Doc恢复。新增TakeGroundJPEGTexture(asset TextureAsset,encoded []byte,sourceMip uint32,decodeWorkspace uint64) TextureAsset，复用原私有JPEG source保存原级／宽高及旧RGBA流式baseDigest；model源级0、decode取sourceMip+i，terrain key先核描述符／原级，再按旧GroundProfile格式重组旧Key，plainRGBA仍同stream。Ground仍eager解码／FWcopy及冷错误，不扩ground lazy／stock／water／天空；app单标量renderWorkspace取全部纹理解码与几何quote的max，跨scene单计、最后release归还，两workspace顺序不交叠，FW pending不重复计。

[R86w](R86w-GROUND-FIRST-USE-PLAN.md)仅对已Take、SamplingNativeGroundSingleLevel、!ModelSampler且具私有ground JPEG证书者，复用原sourceTextures／textures零ref目录延后Open解码与FWcopy；Key／采样／单级无pixels／frozen宽高及validateModelTextureLevels完整描述符检查保留，普通eager／RGBA／stock／非ground不变。shadowPatch.stageBinding仅四同key、candidate p.textures无覆盖且为当前pending Ground JPEG时，本次不预建或发布该物理binding，实际draw首用再创建；mixed／missing／其它源仍原验证，不在stage热化scene；实际frame.buildPass resident／visible集合经sceneTexture解原sourceMip，有效ref后建绑定、成功清source，不承诺逐像素可见。首用错误由Open及该binding的Apply延至Capture，沿原RecoverRequired／同Doc恢复，旧帧ref／Key／ColdWork max不改，无新loader／cache／owner／FW／页flags。

[R86x](R86x-COLD-SOURCE-SHARING-PLAN.md)新增ClassicDefinition.BorrowGeometry() ClassicGeometry，结构值共享冻结嵌套正文，调用者禁止写或append；Go不强制只读，生产消费者必须源审，原ExportGeometry仍深拷。定义／compiler ABI／Key／字段及原强引用／source／snapshot不变，modelGPU.data保结构并只读，validate／sky／恢复沿同helper，不删data或添owner／池／逐项防写getter；exportUpper与原4／6倍保守Open报价保持，非实际常驻或runtime预付。经济客户端ground仅在Source为已锁定非空归档路径且不等于map、原rawCap+M<P时可裁取160B头＋共享JPEG头＋原sourceMip scan，清表只填原槽、保原尺寸／flags／原级，原全部mips／坏尾／Key／来源先验证。新backing Q<R且Q+M额外峰值先付才沿原Take／Getters保留；不足仍整raw原路，不新API／source类型或资源失败，源文件／SHA／Save写集不改。

[R86m](R86m-VIEWPORT-SUBMISSION-PLAN.md)保完整准备、身份门、20B／24B各10000前缀／排序和帧摘要，仅末端GEOS run消费同帧uniform前64B冻结VP及现visible；明确屏外少生成blob／push／binding／run，unknown／非有限保画，不改逻辑队列统计或PRE2／RIBB／water等提交。PRE2合页按现扫描合计真实顶点／索引总长，通过原字节／旧flight预算门后精确预分配，保次序／去重／索引／复用／退休，不新增fallback、模式或预算。无API／ABI／摘要版本变化，旧packet／flight／lease不原地改写，边界视觉政策和实际验证范围见计划。

模型/水时钟、PRE2系统及shore实例、Surface/Blight暖态、饱和bshd、调度checkpoint与未Apply有序尾在同Doc恢复保持；新Doc重开才冷建。Pause跳过FX Step，不以Step(0)冒冻结；模型seek/倍率不改水相位，联合sample整帧成功后发布。

## 保存与生命周期

A.SaveAs管理原包、未知成员和实际写集，C提供ProtectedPaths并在后台调用。原地图及客户端归档只读；保存不持State锁做大I/O，State可读Saving，编辑可ErrBusy，活动手势先明确结束。

W3E在标准支持布局内以完整作者7B和原表序列化，未知尾部布局拒绝；DOO保版本与未编辑普通行，special未触结构保原尾、触及后按有效canonical尾写出。WPM按格增量写（打开时的派生基线与原字节），保存前补完未处理的分笔寻路维护；尺寸／可玩区变化时整份重派生。SHD只在显式shadow.bake后与原包不同时写。序列化后与原包逐字节相同的成员不写、不进WrittenMembers（整图重排照写）。SaveReceipt逻辑WrittenMembers与独立实际字节审计分层，不能互证。

新EXE/PNG/SaveAs验收副本写bin，日志/诊断/scratch写tmp，不覆盖旧产物。关闭先observe.Server.Close再Controller.Close，GPU资源由owner线程依真实flight退休。完整保护约定见[AGENTS](../AGENTS.md)。

## 当前证据边界

当前SPN资源合同由实际依赖图决定，不按顶层／第几层生成不同缓存或逻辑来源；同请求、来源、编译域、纹理和队色共用完整只读资源。真实循环边沿原加载栈具名，运行实例仍独立ID／generation、时钟、游标与寿命，不改出生／存活额度。声音未播放是非视觉诊断，不再单独写入Profile.ConsumerReason阻断编辑；坏SNDS、其它真实未实现消费者及资源／路径／投影门保持。实际进度与证据只见施工表。

[0.17.3正式报告](ACCEPTANCE-0.17.3.md)记录R21六包类型、CPU28＋1归并29主64子、首次race29主64子、真实后继M全P1与touched、Scene换代但LoadGeneration同代、唯一恢复图／Save1和真新PID冷读。公开仍只有selector3／聚合Scope与匹配receipt，四层计数／逐call键由CPU核；没有为验收新增端点。

[0.17.2正式报告](ACCEPTANCE-0.17.2.md)记录R18形成时CPU分批归并29主45子、首次race29主45子、四图HTTP／两Save和新PID冷读，所有自启PID严格身份受控Stop。前版[0.17.1报告](ACCEPTANCE-0.17.1.md)记录该版一包8主／16子CPU与race、唯一Vulkan一copy和HTTP两新帧，Save0；三个失败预检／窗口原件保留，两个自启PID均严格身份受控Stop。前版[0.17.0报告](ACCEPTANCE-0.17.0.md)的各100主／140子、五copy＋N00、HTTP14作者／八图和保存新PID冷开沿用原范围，本批未重跑；该版Save逻辑Written为DOO／WPM、ByteChanged仅DOO、主Save1／冷开Save0。各版均不冒正常GUI Close／device-loss或完整V3验收。

阶段优先级依施工表，完整编辑按作者数据、局部派生、历史、保存及冷开闭合；渲染保障对象可见与结果可正确观察，罕见兼容或精细原生缺证不作统一前置。单位／物品、PREM、附件／可视事件、一般局部灯与type0对象影子已有消费者，范围见[D-01](RENDER-BEHAVIOR.md)，舍弃原生1:1要求。主仓测试不读取历史验收／归档正文作预期；当前任务与结果只见施工表，整体目标仍未完成。

## 静态Game GEOS轴心修复与已处理诊断

`ClassicDefinitionInfo.SourcePivotsRepaired bool`标识D-01限定的静态Game二进制GEOS源轴心兼容；默认false，实际发生非有限分量置0才为true。与原SourceNormalsRepaired同样仅报告源处理，源字节身份和当前模型／资源生命周期保持，无新HTTP命令或renderer字段。非静态／FX／结构坏读与Legacy仍按原门拒绝。

sceneimport将该标记转成“模型静态轴心修复”诊断；声音未播放、源法线修复、该轴心修复、源TextureID白替代及贴图缺失／坏读白替代只报告已处理事实，不单独阻断Profile.ConsumerReason或岸浪资格。普通Profile仍阻断其它真实未支持消费者及子资源，Ready／路径／投影门保持；岸浪保原附件／PREM／事件资源缺项只取消单项的资格，不改整槽政策。不以len(Unsupported)推导缺消费者。实际进度与验证来源只见施工表。

## 未显式绑定的可替换纹理

sceneimport内部`modelReplaceablePath(id uint32) string`返回D-01限定的非队色默认基础路径，未知返回空串。`classicTexture`仅在最终名为空时接默认资源或白替代，已有显式名的来源和缓存键不变。未知绑定复用“模型源值替代”已处理诊断；其逻辑来源标未绑定、原replaceable、rawFlags及gx sampler，不造实际资源来源。GPU白像素继续共享，逻辑身份保持可区分。

GEOS、PRE2、RIBB各自原覆盖／队色判定先执行；PRE2沿现已决定的有效replaceable预填缺省名，TEXS来源与ownID仍分别进入原绑定身份，不改其它材质语义。无新公共命令／renderer字段，原读错／预算／取消与资源退休门保持；实际验证只见施工表。
