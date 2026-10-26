# R15／0.16 特殊地形热作者完整施工计划

2026-10-26。R15／0.16受支持闭环已验，最新已验为[0.16.0](ACCEPTANCE-0.16.0.md)。首实现检查点为`39c8ebbef6590e737bdb10324519cd9672c3d4c5`；根类型、CPU/race各91主/118子、唯一受控GPU六图及真实HTTP/MCP/唯一保存/新PID通过，见[最终汇总](../tmp/r15-20261026/root-coordination/acceptance-r4-final/summary.json)。本计划保原记录域和实际实施收口，不追改R9/R14封存资料或把本阶段通过冒完整目标完成。

## 1. 本阶段完整范围

实现原生 category-C 热置放、可信句柄删除、显式目标 TypeID 重置，以及 delete＋hot1 place 组成的 V3 原子位移。所有真实层变化导致的自动特殊清退、整地、28B 原序点历史、Native 已知位、寻路、地表／崖坡、0x8000 后继结构 Build、普通水／岸浪／PRE2、历史／恢复／尾保存必须贯通。

命令为 `special.edit`，`Special.Steps` 按客户端原序逐项执行；每步唯一 Place、Remove 或 Reset。一笔一个外层作者 revision，内部真实原语／点写／删除 swap 保序。Reset 显式给 TargetTypeID 和 WorldXY，不按模型名推方向族，不给特殊尾虚构 Angle／Scale／Z。Reset 目标失败或 None 未 append 则整笔回滚，不能只留下删除；Place 单原语原准入拒绝／None 不 append 为 Noop、不 flip canonical。公有 Remove／Reset 只允许当前原生首 origin 的 Handle，非首条 typed 拒绝且无副作用，读取行明确 NativeFirstAtOrigin／可移除资格；内部冲突／层清退／历史保持原 origin 首匹配。

普通 category-B 桥的顶部、完整 GUI 射线数值域、全图 offset继续列全局缺口；本阶段不新增 SurfaceQuery，不做 GUI 编辑或 GUI 编辑验收。这是按已证实际记录域划分，不删减完整 War3／KKWE 总目标。

## 2. 原证与源事实

- A 的 [native-author-facts-r0](../tmp/r15-20261026/a-audit-r0/native-author-facts-r0.md)、[scope-and-canonical-contract-r1](../tmp/r15-20261026/a-audit-r0/scope-and-canonical-contract-r1.md) 为原 producer／保存裁决入口；同 SHA 原 PE 身份与完整窗均在其目录。
- 热 `5292F0→502640` 要求真实 category/fallback 与 DoodadCategories 的 C 登记；冷 `5F3900→5F2600` 不附加这条新门。固定冷资源覆盖“已有 raw 实际依赖 ∪ 可作者 C 候选”，二者不能强等。已有冷 active 非 C 若原路径合法继续支持，choices 可标不可新增。
- C 的 [只读四表](../tmp/r15-20261026/c-audit-r0/stock-tables-r0/sources.json)与 [class C 登记](../tmp/r15-20261026/c-audit-r0/class-directory-r0/sources.json)保真实源 SHA。50 个 C 模型 encoded 合 279725B、17 唯一足迹 7020B，只说明有限规模，未证明 decoded／目录／GPU 预算。
- 原 world 减 64、两次 `5724D0`、奇偶 footprint 对齐和 writer 低18身份由 A 纯核复用。World.Z 确实被复制，但此 special 作者入口没有其数值消费／持久化，HTTP 用 World[2]。
- 热准入先于副作用；先按原序收集完整冲突，再 origin 首匹配删除／swap-last；整地取真实中心 layer，末端顶点、ramp、工作字节、层尾和共享 CRT 不可省。
- `5F2DF0` 全清 record+0Ch coverage mask **0x08** 再按当前运行覆盖置位，须建立真实 Known0／Known1；热整地清 ramp mask **0x02**。未知位不得用盘 7B 回填，cold 空 Definition 没有真实 clear 事件时不虚构 coverage Known0。`5F34F0` 写高 byte 0x80，即 dirty WORD **0x8000**，后继 Tick 真 Destroy／Build，不降成低 byte Diagnostic 或 footprint 材质 patch。
- 作者内只 mark／coverage；后继真实 ScheduleBuild 才建退普通槽、水、shore／PRE2。沿同进程 FIFO／共享 CRT，不为每步多构造，不让 draw／capture／retry 抢执行。

## 3. 固定完整冷资源方案

Open 一次发现真实分类与 Map 物编的可作者候选，同时准备所有旧 raw 真实依赖。category、file、numVar、pathTex、MaxHeight 逐字段保存实际 typed 值／来源；热资格不反渗旧冷记录。未用坏候选给 typed unavailable，合法旧图／无关工具仍可打开；实际请求必须全部消费者 Ready 才能提交。

资源 universe 排除位置、raw 数量、作者 revision、saved 状态；包含真实 class、字段、足迹／Height、已选模型与材质纹理／编译 ABI。源 MDX／GEOS／RGBA 唯一正文共享，逻辑 ModelRequest 与 ID11 组合按原来源分域。当前和可追加 CliffIDs 的实际资源组合一次准备，不提前修改逻辑 Ground／Cliff 头。

C 实现唯一 `SpecialCatalogProvider`，从固定冷池按 AfterDefinition／AfterNative／真实当前头纯构造小目录；Quote 在分配前，Compile 无 I/O、无 CRT、不得重入 Document。旧 ModelID／源／纹理含义严格稳定，新请求只 append；A 的单一 opaque transition 封同笔 Cliff prefix＋特殊清退的完整链。不给 B 加热授纹理或普通 Object 旁路。

所有成员先核同 winning source 的 Size／有界 header 与输入副本峰值，才读取／解码／hash／复制。坏覆盖不回退客户端，选源漂移拒绝。固定 RGBA／GEOS只计一次冷账；D/R 包含当前、候选、历史、旧 CP／四 tail、GPU flight 的真实共享根并集及工作区，失败不发布半目录或消耗作者随机。decoded／mip／全局 normal／覆盖 known 平面均按实际量报价，不能用本次 encoded 小数字代信用。

## 4. 唯一接口与源所有权

完整签名以同目录 [跨层合同r1](../tmp/r15-20261026/c-audit-r1/runtime-api-contract-r1.md) 为准；A/B/C 各自确认后由根冻结。Document 仅绑定 C 内部构造的 ResourceUniverse 与只读 provider，公网不能上传 grant、path、raw+4、任意 rules 或 seed。

| owner | 必须完整交付 |
| --- | --- |
| A `/root/v3_native_sol` | special 动态 Definition／热原语／Native／层清退／Catalog transition；Document 有序作者、CAS／memo、28B／special 历史、sticky canonical 语义、Save 调用；observe 严格 DTO／REST／MCP与读类型 |
| B `/root/v3_render_sol` | 唯一 TerrainPlan.SpecialTransition 校核；typed Quote／局部真 Build／资源旧 flight／CP-tail；实际 GPU 与版本 rc／构建验证脚本 |
| C `/root/v3_integration_sol` | 源／冷 universe／provider／能力；app FIFO／完整派生／暖恢复／只读列表；纯 DOO encoder；独立输入／oracle／HTTP／保存审计；版本 app 与当期维护 |

`special.Definition` 继续唯一动态根：Info.Key 为 RuntimeKey，AuthorKey() 为当前 runtime canonical 编码 SHA，供 B 的 SpecialAuthorKey；它不包含 Document latch。Document.CurrentEffectiveTailKey 在 PreserveRaw 为原 tail，否则才用 canonicalKey；SavedTailKey 另属成功保存基线。纯首次 canonical 规范化可使 Doc AuthorChanged=true／revision 变化，而 B canonicalKey／运行根未变，不能互相推断。`TerrainPlan.SpecialTransition()` 是唯一跨层 opaque 根，不增加平行 ChangeSet.SpecialPlan，不由净7B猜特殊事件。

只读 current list／choices 用 A 定义的有界分页 DTO，绑定 Doc／revision／TerrainOrder；C 实现 controller，A expose REST／MCP。旧 Snapshot.Special 仍仅冷事实。无新 SurfaceQuery／GUI 工作流。

只对外`/v1/state`和MCP `v3_state`经optional `StateForRead()`捕获最近8个不同真实Doc/revision/order小值头；内部/GUI `State()`纯读，不挤占窗口。ExpectedOrder仍显式：过去正Order必须确实发出且当前revision、RequiredAuthorOrder、runtime/U/canonical、Native.AuthorKey、coverage和Persistence仍等价，返回捕获Info及`ReadFrozen=true`，不冒当前normal根；0仅实时0、未来/未发/驱逐头拒绝。同revision真实Noop作者也使旧头失效，memo没有新作者事件。正常M/Tick/LastUse继续，不加endpoint/epoch、不借RenderOrder、不pin大根。

## 5. 保存与历史：sticky canonical

未触真实特殊结构时保持原特殊尾。首个整笔通过并真实接纳的 add／remove／reset／自动层删除才进入 CanonicalRuntime；失败、CAS、prepare、memo、无真实结构事件不能翻模式。

Canonical 写 version0＋当前 runtime count＋当前 runtime 原序的 TypeID／+4／X/Y，inactive raw 不写回。原 raw／第二非零字段仍保来源诊断，不能为字节保护使冷开复活。无 Angle／Z／scale，未知特殊尾布局不假造 version0。

latch 不 Undo；Undo 全退仍按当前 runtime canonical。翻模式若改变有效尾字节，就是持久变更，即使7B／存活数不变；若有效尾恰相同则可作者 Noop，但真实运行事件仍保 Plan／Order／新帧。原语／点历史与 latch 分域，不重跑热准入／随机。

Dirty 由 current effectiveTailKey 与 savedTailKey 比较，并入既有 terrain／普通对象／pathing／palette dirty；不能看 newAlive／removed 数量猜清洁。仅 Save 成功推进 savedTailKey／SavedRevision；失败不动。C 纯 encoder 流式测键／长度，A 决定投影与接纳，不在 State 查询分配整尾。新 PID 原 tail 已 canonical，不需格式外 latch 才能正确加载。

DOO 重写需保普通 entries 原 bytes、普通 Angle／scale、版本／子版本与所有其它成员；W3E、WPM 只按真实作者／PathingTouched 写。逻辑写集、独立实际字节改变分别报告，不预填三者必写，也不误报只有尾变更。

## 6. C 逐文件白名单候选

本表已纳根冻结白名单；实际必要额外拆分仍先报根，完整路径清单由[C逐文件与验证映射](../tmp/r15-20261026/c-audit-r1/path-and-validation-map-r1.json)给机器可读映射。

| 文件 | 改动目的 |
| --- | --- |
| `internal/sceneimport/import.go` | 固定 universe 冷准备／恢复入口与原 typed 选源接线 |
| `internal/sceneimport/special_fields.go` | 热 category／旧冷资格分域，实际物编 producer 来源 |
| `internal/sceneimport/special_rules.go` | 原冷诊断与动态 current 分离，同 Native 根／资源等价恢复 |
| `internal/sceneimport/native_runtime.go` | CompileCold最终Native根的单次安装／真实根并集与cold账，不补空coverage |
| `internal/sceneimport/special_resources.go` | 选源尺寸前置信用、实际足迹／模型源和失败分型 |
| 新 `internal/sceneimport/special_universe.go` | 一次完整候选／旧冷所需资源并集及 ready／unavailable |
| 新 `internal/sceneimport/special_catalog_provider.go` | 单一 Quote／Compile，固定池纯 metadata provider |
| `internal/sceneimport/cliff_resources.go` | 新特殊源／ID11全部实际组合，保旧请求稳定 |
| `internal/sceneimport/cliff_topology.go` | 冷与后继特殊 Catalog 接入 |
| `internal/sceneimport/cliff_universe.go` | 同一固定资源 universe 与真实前缀共存 |
| `internal/sceneimport/cliff_budget.go` | cold／metadata／临时峰值及保活根分账 |
| `internal/sceneimport/capabilities.go` | 独立特殊 grant、旧普通资格不替代 |
| `internal/sceneimport/terrain_policy.go` | 当前同体特殊／Native 资格 |
| `internal/sceneimport/topology_policy.go` | 受信特殊与 Cliff prefix／层历史组合来源 |
| `internal/sceneimport/r2_resources.go` | 寻路规则与当前特殊根同体，不从原 raw 重造 |
| `internal/gamedata/member_presence.go` | SizeSource 同 winning archive／坏覆盖身份 |
| `internal/app/types.go` | Command.Special、Observation 读桥和 app 0.16 版本 |
| `internal/app/controller.go` | 独立有序 special.edit 进入同 worker／FIFO |
| `internal/app/deltas.go` | 特殊命令深复制／互斥正文／bounded Job 复制 |
| 新 `internal/app/special_author.go` | 受信绑定、候选信用与原子当前根接纳 |
| `internal/app/special_view.go` | 保冷快照原义，不以 current 替冷事实 |
| 新 `internal/app/special_author_view.go` | current list／choices 有界同身份读取 |
| `internal/app/terrain_plan.go` | 特殊根 D/R／typed Quote 与 author-noop 运行事件 |
| `internal/app/terrain_changes.go` | 仅可信 transition 授真实写域，不放宽 raw入口 |
| `internal/app/cliff_recovery.go` | 原 CP＋完整 tail 的特殊／Native／Catalog 校链 |
| `internal/app/recovery.go` | 当前 capsule／CP-tail／资源保活接纳 |
| 新 `internal/war3/doo/special_projection.go` | 纯 version0 流式键／长度／编码，不持 latch |

若旧 BuildSpecial 需代理新纯核，`internal/war3/doo/special.go` 仅作同语义委托；不改 opaque 原尾保全。A 新增原成员尺寸口归其 Document 文件，C 不跨写 A 文件。effect_frame 的真实 Build／shore 消费沿既有入口，若完整源审发现确需改产品字节先报根，验收必须含该真实依赖。

直接合同候选：新 `special_projection_test.go`、sceneimport `special_universe_test.go`／`special_catalog_provider_test.go`、app `special_author_test.go`／`special_author_view_test.go`；实际旧合同仅按影响修改，不预填通过。

## 7. 独立实际输入与 HTTP 验收范围

新工具／脚本只放 `tmp/r15-20261026/` 后续全新版本目录；静态地图／oracle／PNG／SaveAs 放新 `bin/0.16.0/`。新r3工具由根在声明/源身份审定后生成并事前冻结；owner不自行执行。

输入为完整标准 W3E／DOO 特殊 version0：active raw 至少一条 +4=FEDCBA98、至少一真实 Bounds／Height inactive、两条原序重叠 active、普通原 entries／其它成员／512B 前缀。另有非空普通水、实际岸浪／PRE2，避免无水 GPU 代完整 C 宿主链。

至少两个明确实际 stock TypeID，或明确 Map 覆盖的非对称 C 型；显式 TargetTypeID 而非按名字推族。所有实际字段／pathTex／MDX／纹理源 SHA 事前冻结。独立核只读原格式／源字节和已闭原式，不调用产品 special／planner／pathing 造金值，不读保存 got 生成预期。

| HTTP 阶段 | 真动作与独立核 |
| --- | --- |
| P00 | Open、暂停／相机／新帧；读完整原尾、两头、289×7B／全WPM与 current／choices，确认 PreserveRaw；数量最终按输入声明，不以289限制产品 |
| P01 | 严格DTO／旧未来CAS／坏目标／stale handle／后步失败原子回滚，Mode／RNG／Order不因失败翻动；空／真实Noop分域 |
| P02 | 真实 Place，REST／MCP同队列，完整事件／7B／Native已证根／特殊尾／WPM与0x8000后继Build；非空水岸浪PRE2新票据／图 |
| P03 | Reset 原子位移＋显式目标TypeID；原位置退场、新owner／ID11绑定、冲突删除／swap-last、步骤原序；不泄中间帧 |
| P04 | 真实层变化自动清退，含相邻层矛盾／完整删除集；Undo／Redo保原事件，Source／组合prefix强门不降 |
| P05 | Undo全退核 canonical sticky、原非零+4与inactive不复活、Dirty；再Redo到声明终点。memo空delta／不再Order或RNG |
| P06 | 同Doc暖恢复，取真实旧CP＋不超过4条实际ChangeSet（author和maintenance分别计）；核当前所有根、水phase／PRE2／新票据，不强求动态PNG相同 |
| P07 | 唯一SaveAs；独立读完整W3E头／两palette／full7B、全WPM、完整普通DOO entries／tail、其它成员／512B前缀；逻辑与实际写集分层 |
| P08 | 同EXE新PID／新Doc冷开已保存文件，完整作者／尾／WPM／源目录与新帧对照；不复用旧票据，受控清理不冒正常退出 |

若真实共享 CRT 不可从静态输入唯一确定，采用根已有 Win32 启动窗候选冻结：第一作者前冻候选，下一作者前冻后继。后半实际 ShoreMaintenance 可作明确观测输入，必须与独立作者数学分层，不冒整条 dispatcher oracle。完整7B不mask、不用got回填。

B 唯一 GPU 候选为六 copy＋一次真实旧无图包，十个事前独立像素/离散控点；验证新源／overhang／旧位置清除／新owner／目标TypeID轮廓／ID11／receiver／远端读域及原序。CP放 reset 的真实维护完成后，delete(A＋M)与UndoDelete(A＋M)四tail后暖恢复，不把四个command误算四tail。真实客户端 HTTP 另核完整 stock 资源、水／shore／PRE2与保存冷开。

## 8. 施工顺序与两次提交

1. 根已审计划、精确API和三路机器映射，实施/修复白名单沿真实依赖冻结；最终145路径中仅新增0.16验收报告，716项功能验收来源与提交前纯文本格式修复分层记录。当前受支持闭环已验，额外新模块仍须根另行授权。
2. 三 owner 完成本批全部生产、直接合同、独立fixture／audit／HTTP入口；先各自语法／格式及源身份核，交完整 READY。禁止边写边自行功能测试。
3. 根审源码、暂存白名单，把计划与完整实现保存第一检查点，明确功能未验；计划不单独提交，不独立 meta。
4. 根集中直接CPU／race、唯一GPU、HTTP／MCP新帧／唯一保存／独立审计／新PID；收齐后owner整批修复，再根定向复验。修复与验收完成保存第二检查点。
5. 维护文档逐项：`AGENTS.md` 仅当前事实／索引；`README.md`、`docs/CONSTRUCTION-PLAN.md`、`RENDER-BEHAVIOR.md`、`EDIT-SAVE-DEPENDENCIES.md`、`PROTOCOL-AND-EVIDENCE.md`、`INTERFACES.md`、新正式 R15 计划。拆清 C 类作者与 B 桥 top 全局待办，不把后者写成本阶段已接或前置。app版本C，rc／build／verify版本B。
6. 本报告、修复与验收随第二检查点一并保存，提交身份以Git记录为准；封存使用已测EXE同字节并由manifest记录，不替代原构建来源。旧0.15报告、R14计划及全部封存材料不改，不预填未来SHA，不推送／打标签／改写历史。

最终相关集合为十包91主＝26新＋65直接旧，根CPU/race各118子全过；不运行整仓或把局部范围表述成完整War3／KKWE总目标完成。逐层来源见[0.16报告](ACCEPTANCE-0.16.0.md)。

## 9. 已审精确接口与冻结入口

完整A初始声明见[api-r1](../tmp/r15-20261026/a-interface-r1/api-r1.md)，A逐文件/合同见[白名单](../tmp/r15-20261026/a-interface-r1/whitelist-r1.json)和[映射](../tmp/r15-20261026/a-interface-r1/contracts-r1.md)；C[跨层合同](../tmp/r15-20261026/c-audit-r1/runtime-api-contract-r1.md)/[机器映射](../tmp/r15-20261026/c-audit-r1/path-and-validation-map-r1.json)及B[接口](../tmp/r15-20261026/b-audit-r1/api-r1.md)/[唯一GPU计划](../tmp/r15-20261026/b-audit-r1/gpu-plan-r1.md)保形成时精确候选。实际冻结以根[r9授权](../tmp/r15-20261026/root-coordination/implementation-freeze-r9/authorization.json)及其继承白名单为准：145路径，A62/B18/C65，其中C32生产；本次仅九文档维护，产品Go/测试/版本/预算、独立工具和输入继续冻结，B另做verify脚本LF等价格式修复。

| owner/入口 | 已审签名与语义 |
| --- | --- |
| A ordered作者 | `Document.ApplySpecial(meta Meta, edit SpecialEdit) (ChangeSet,error)`；`SpecialEdit{Steps []SpecialStep}`，Place/Remove/Reset一of，保持原序，不接受公网grant |
| A cold探测/编译 | `ProbeColdAdmission(ColdAdmissionInput) (*ColdAdmissionProbe,error)`；`CompileResourceUniverse(ResourceUniverseInput) (*ResourceUniverse,error)`；`CompileCold(ColdInput) (*Definition,*water.NativePointView,error)`。最终AdmissionKey核同一Native/raw/footprint/Height并重验，不写两次coverage |
| A绑定/目录桥 | `Document.BindSpecialUniverse(docID string,revision uint64,u *special.ResourceUniverse,catalogs SpecialCatalogProvider) error`；provider三法为ResourceUniverseKey/QuoteSpecialCatalog/CompileSpecialCatalog，完整Input/Quote由A定义、C实现 |
| A唯一Plan | `TerrainPlan.SpecialTransition() *SpecialTransition`及`Validate(before *cliff.State,expectedUniverse cliff.Key) error`；child/outer同型，水原3段不变，组合prefix和最终特殊目录强核 |
| C只读 | `Controller.ReadSpecial(editdoc.SpecialQuery) (editdoc.SpecialView,error)`、`ReadSpecialChoices(editdoc.SpecialChoiceQuery) (editdoc.SpecialChoicePage,error)`；Limit1..256、显式Doc/rev/order，当前列表与冷摘要分域 |
| A/C读启动头 | `Document.StateForRead() State`、`Controller.StateForRead() Snapshot`仅对外捕8槽真实头，`ReadFrozen`响应捕获Info；内部State纯读，私有作者边界全核，0非通配 |
| C纯编码 | `doo.MeasureSpecialProjection(count uint32,at SpecialRecordReader,maxBytes uint64) (SpecialProjectionInfo,error)`、`EncodeSpecialProjection(count,at,maxBytes) ([]byte,error)`；流式hash/先信用后分配，不持latch |
| A/C输入尺寸 | A `Document.OriginalMemberSize(name string) (uint64,error)`；C `gamedata.Client.SizeSource(name string) (uint64,string,error)`，同winning source、不先Read假报价 |
| B当前/恢复键 | BudgetIdentity/CliffRecoveryInfo新增SpecialRuntimeKey、SpecialAuthorKey，Quote新增After两键，类型render.AssetKey。AuthorKey仅runtime canonical编码；Doc effective/saved另域，旧CP与最终当前各自核键 |

根已收到整批静态交付，最终[类型r6](../tmp/r15-20261026/root-coordination/types-r6/summary.json)通过十个直接产品/测试包及新工具编译；`^$`不执行测试主或工具生成，功能另由根集中执行。[早期Archive.Size错误](../tmp/r15-20261026/root-coordination/typecheck-r0/summary.json)和[缺失slk导入](../tmp/r15-20261026/root-coordination/typecheck-r1/summary.json)均已修复，原件保留过程来源，不是当前阻断。


## 实施与集中验收收口（受支持闭环已验）

固定池普通/special资源、size-before-read、预扣/分叉退款与Native/动态Definition分账已由直接CPU/race验证。cold保持真实Native/raw/footprint/Height→纯Probe→资源目录枚举→实际已备源key→CompileUniverse→唯一CompileCold最终Native→Pathing/Selection/Surface；provider无热IO/CRT。动态Definition及唯一cold provenance归A D/R，固定U/RGBA留C冷账，不能把临时峰值写入存活CatalogBytes。

每Place独立原+B/真实margin0收集→该Place层尾→清+B；纯special无即时5804E0/WPM/FX调用，后继WORD8000 Build保序。结构接纳时按新Definition/最终Native局部物化当前selector并置PathingTouched，是V3缓存/保存策略。ramp前向只清，受信原28B历史以不可伪造AllowsRampChange逐点证明恢复，不借History布尔放shadow/水。

最终输入为[fixture-r3](../tmp/r15-20261026/c-acceptance-fixture-r3/README.md)与[HTTP-r3](../tmp/r15-20261026/c-http-acceptance-r3/README.md)。标准v25 W3I、真实字面路径、x13..15/y13..15独立湿区满足非空water/shore/PRE2前置；原25旗低地保留，扩展plateau与135尾的五点on/off差异完整事前推导。r3地图和九个旧References与r2相同，只新增RedoPlace，根已独立生成/审计/冻结；旧r0/r1/r2和失败全部保留。

[原序Redo原窗](../tmp/r15-20261026/a-readonly-redo-r0/facts-r0.md)确认origin删除不按TypeID/Handle筛选：Place[C,N]→Undo[C,A,B]→Redo[C,B]。真实HTTP-r4严格核独立RedoPlace全7B/WPM/runtime/尾，再显式Place N2回[C,N2]，继续原跨TypeID Reset、Remove/Undo与deep自动清退；不是跳过Redo或修改产品迎合旧参考。

根[最终汇总](../tmp/r15-20261026/root-coordination/acceptance-r4-final/summary.json)确认：CPU/race-r3各91主/118子/0skip，唯一gpu-r3六copy＋一次实际旧无图包/十控点及六图查看通过。HTTP-r4主八phase五图、新PID一图、off六phase两图全过且八图逐张查看；deep三段81词、两profile事前候选与15Lower通过，唯一Save及完整独立审计通过。

实际构建为首实现`39c8ebbef6590e737bdb10324519cd9672c3d4c5`加已录32项dirty修复、2080项构建选源，功能验收716项指纹`207ac8c66f69ff21c6c673e217ee48ee0666cdb32b1ed08eca7a22db9ee81b8b`。独立引用修复未改产品，复用r3 CPU/race/GPU和同一EXE；提交前verify脚本仅LF规范化后，最终716项指纹为`d75ce631f43ded0899f2320b48db5e1491047ae103cea91f4627c088f0cd91c5`，其它715项和全部2080构建选源保持，见[等价证明](../tmp/r15-20261026/root-coordination/final-source-equivalence-r0/summary.json)。准确二进制、写集、受控Stop及未完成边界见[0.16报告](ACCEPTANCE-0.16.0.md)，不填未来提交身份或声称正常Close/原生逐帧1:1。
