# R25／0.17.5：case6组合笔刷与真实M／P接线

本文件维护R25冻结合同、产品分工及验证门；基线、实现／修复进度、当前授权和最近验证只维护在[唯一当前状态表](CONSTRUCTION-PLAN.md#当前状态)，不在本计划另存进度快照。实际限定验证与构建来源见[0.17.5报告](ACCEPTANCE-0.17.5.md)；阶段源码／版本声明本身不授验收结论，完整War3真实渲染1:1与KKWE真实编辑总目标继续active。

原三组资料、560480以及560280完整producer均已交。不恢复War3／KKWE／PE／IDA或原程序新采，不向用户重复索取已有资料；所有旧候选、失败和READY保形成时事实。当前规范依次采用[最终冻结r13](../tmp/r25-composite-root/coordination-r0/contract-freeze-r13.json)、[560280内向halo增量](../tmp/r25-560280-delivery-a2-r0/contract.md)、[顺序／恢复r17](../tmp/r25-composite-root/coordination-r0/order-and-restore-clarification-r17.json)与[r19范围](../tmp/r25-composite-root/coordination-r0/implementation-scope-r19.json)。A的[shared-abi.md](../tmp/r25-composite-core-a2-r1/shared-abi.md)是唯一共享Go字段声明，B的[abi-r2对齐](../tmp/r25-composite-render-b2-abi-r2/alignment.md)不另立字段集；后交n5补订覆盖旧ABI说明中的global-clip语句，不改已封原件。

## 目标与实际支持域

新增`Tool="composite"`与`BrushBegin.Composite`第四正文arm，经原REST／MCP进入同一个作者FIFO。一个Stamp内先结构，再材质，最后可选尾Height；同一Doc／CommandID／StrokeID／Sequence、一个候选／CRT事务、一次作者发布、一个外层ChangeSet和一个render尾槽。case6内实际叶最多5、基线加叶最多6逻辑状态；这不是放宽外层tail4、Native全局根帽或旧工具入口。

| 输入 | 本阶段合同 |
|---|---|
| Structure | none、cliff、deep、shallow、ramp；cliff需要CliffID与Operation0..4；deep／shallow只带CliffID；none／ramp不带二者 |
| Material | keep、ground、blight、nothing、unnothing；仅ground带精确四字节GroundID和Variation−1..31；不把NOTR descriptor当tile rawcode |
| Height | 省略才跳过；出现时只含raise、lower、plateau、noise、smooth的Tool；显式null拒绝 |
| 公共参数 | Size1..8、circle／square、当前RulesID；none＋keep＋无Height为空程序而拒绝；旧Ramp的Size／Shape限制保持 |

Water沿真实write→内部plateau→cliff flatten三段，内部plateau与尾Height分source、anchor和guard。ramp在其内部执行Material，跳过外层Material，尾Height继续；局部ramp失败不自行吞掉合法尾高度。目标跳过只保程序结果，不造假Stage；真正同值调用、header-only、ensure或运行工作可形成实际Stage，不能仅凭最终净点为空删掉真实调用。

保原工具、共享CRT、memo先于CAS、原子失败、资源准入和保存保护。公网不上传rules、grant、Native根、marker trace、proof、时钟或P网格；不新增调试端点、GUI编辑要求、强度／seed或自由WaterID。Mode0、非空外注rules、非零query的精确dt／rate和其它未覆盖writer属具名后继域，不作为本期必修或新增拒绝理由。

## 已交资料与纠正

1. 用户[27原三组](../../../war3dll/work37_native_vs_kaiju_render/docs/27-0008链三组资料-2026-10-27.md)及[n4摘要](../../../war3dll/work40_kkwe_vs_kaiju_terrain_edit/notes/n4-0008-chain-three-groups.md)闭合正常PE的615空域与621／625生命周期、初始化、逐frame逼近和query／显示链。该PE构造615=0，唯一5B1710 setter三caller全传0；不再把非空rules扩展列原机必修。旧5B1590完整ASM还确认620／624是used／fill count，摘要cap标签不作新缺件。
2. 621是target、625是平滑query，角色不同；5B2010读625，5B2120的Object LUT和water RGB consumer已有保存ASM。0008与普通WPM／pathing四层、PathModel可视覆盖、NOTH marker10分域，不发明导航或新overlay。
3. 当前产品选择`KKWEEditorPreviewProfile.EditorTerrainMode=1`，并非声明原机现场模式。正常rules-null、冷00、后续target只写00，故target／query数值恒00；保逻辑双角色、来源／尺寸、dirty与producer／consume元数据，值缓冲为0字节，不引入无用2N数组、GetTickCount桥或周期job，不冒原机周期call实际已执行。S bit9门与21E0／820000仍各守原域。
4. 用户[28完整契约](../../../war3dll/work37_native_vs_kaiju_render/docs/28-560280契约-2026-10-27.md)及[n5完整体](../../../war3dll/work40_kkwe_vs_kaiju_terrain_edit/notes/n5-560280-full-contract.md)闭合560280真实420B。Clear／Set的精确规则如下；资料gate不再开放。
5. 已交561840边界LUT producer、21E0／21E4模式门及shade callback不再列缺证。marker10不能直接当GroundCell隐三角；62E0A0→62D9A0→57E210链未由本期资料证明，不由它扩大几何语义。F0内存状态与file writer分域保持，不能补写已证落盘。

各侧源审入口为[A intake](../tmp/r25-0008-delivery-a2-r0/ready.json)、[B intake](../tmp/r25-0008-delivery-b2-r0/ready.json)、[C intake](../tmp/r25-0008-delivery-c2-r0/ready.json)和上列M短增量；旧r0／r1里“等待非空链／420B”“净零待冻”等形成时残句不再是实施要求。

## 作者、阶段与历史

`CompositeInfo`、`CompositeStageInfo`、`CompositeReplayPoint`和`ValidateCompositeSeal`只读封存真实程序结果／实际来源。每叶绑定同parent、Doc／Command／Stroke／Sequence、原BaseRevision与外层最终Revision，Native／Surface／Blight／Catalog／Palette／special／P连续键及Order。首叶BeforeGroundStamp为外层前态；后叶Before与全部After均为共同Next。root完整7B净差必须是各叶真实首旧末新的严格fold，不能从公开返回字段倒造授权。

Stamp作者谓词为root净7B、Native四作者mask下KnownPair／known值差、有效special尾变化或真实Ground／Cliff头append。四mask为`{0x3fff,0xfffc0000,0x00ffff0f,0xd6}`，作用于七DWORD记录，**不是七字节mask**。控制root AuthorChanged／Noop／Revision最多一次；中间叶确有变化却最终回同态时，不能凭中间touch增版。header／Created／marker／RNG各保自己的域，合法运行Noop仍可有RuntimeChanged／NativeMaintenance与新Order。

End正文另看整stroke净points、真实Native作者差或实际有序special replay原语。只有seal／空group／touch不成entry；header-only虽可增作者版，sticky头不造空点历史。实际special移除／追加树即使作者端点同态仍可能有真实回放正文，不能仅用端点或“End有entry”倒推Stamp作者变化。Native-only扩展限BrushComposite／其ordinary私有子程序，旧Water／Ramp不泛改。

公开作者写入前要求完整作者Known，Known-only且7B不变的Native-only目前公网不可达；对应End／H的[可信内部活动会话消费单测代码](../tmp/r25-composite-history-supplement-a2-r0/ready.json)仅是该层验证来源，不称HTTP端到端，执行结果按唯一状态表所引回执判定。

Undo／Redo只产生一个HistoryReplay Stage，不重跑forward作者、CRT或原五叶。每个实际target逐条核SourceSlot／TargetSlot／SourceKind／WriteRole／ActualAuthorBits／WaterOrigin，按私有proof授精确位；不凭History、anyWater或旧WaterInfo把整root水权放开。Plan自有拷贝proof，不借Document history正文。合法memo返回空计划，零新callback／Final／epoch／CRT／Order；失败ID可保持原请求重试。

worker从当前Doc真实palette与完整Master／CliffPrefix来源签发外层准备grant；提交clone复制所有嵌套指针并清客户端私有指针。实际叶在真实BeforePalette重签私有grant，root grants为空；B严格fold／append／重复项／首匹配，保原完整N与sticky头，不为低4投影截表。prepared可能落后，不能替代当前Doc表或提前拒合法旧CAS memo。

## M热调用与P后继

M仅保真实调用trace及其时点Native前缀，A不新增全图marker根。只读四出口为`ValidateMarkerTraceSeal`、`MarkerTraceInfo`、`MarkerRefreshAt`、`MarkerRefreshNative`，前置seal零分配／无Doc／无I/O；实际Plan.Validate仍核真实前驱。Build／Material callbacks可以在一Plan产生多次真实prefix，必须在每次构造前核trace／并集预算，不能只在最终R补计。

560280输入顺序为`{rowStart,colStart,rowEnd,colEnd}`，先signed／checked扩一tile，再clamp到coarse w／h。共享Set为`{c0,r0,c1,r1}`半开；Clear为fine`[4c0+3,4r0+3,4c1−3,4r1−3)`。任一Clear轴空时共享Clear为零矩形，只跳清理，不跳Set或删除实际trace。

Set外row内col，读stride=w+1的28B记录+0C C0；每命中以4×4为基块，只向Set矩形内部延一fine pixel。等价于`[4c−1,4c+5)×[4r−1,4r+5)` clip到`[4c0,4c1)×[4r0,4r1)`；不是仅global clip，也不clip回Clear。只改runtime bit16，保其它位。报价上界`area(Clear)+36*area(Set)`保守有效；空Clear面积0，不把原说明中的错误边界不等式当证明。

NOTH／UNNOTH真实逻辑调用生产dirty8及M；Build／Material的marker尾不自动生产8。按已交5E54B0父链，`56D8C0(low/build维护)→5E4180→5B1F70`，P pass位于low/build之后，只消费届时仍pending8的chunk；Build清dirty=0导致pending取消只记reset，不能虚计ConsumeCount或声称5B1760执行。原ScheduleAction1..11保持，Produce12／Consume13追加，不插入low-bit列表。

P从现`cliff.State.NativeTileQueryInfo()`取纯值：Doc／SourceSHA／layout／profile／state key、target／query不同角色键、Mode1／rulesAbsent／KnownUniform00、coarse尺寸／stride、pending8与producer／consume trace／order／count及实际descriptor字节。cold取现InitialScene.Cliffs.State，CP取现CliffRecoveryState.state，tail取Plan.AfterSurface；不新增Bind、InitialScene、Frame或公网H ABI。值正文为0字节，descriptor／COW dirty／trace实际计量。

## warm CP、顺序和预算

B使用现shade runtime bit16，SourceKnownWarm与CanonicalProof分别记录，另保BoundNativeKey／Order、LastRefreshNativeKey／WarmChainKey、layout／profile／definition／grid及独立P角色来源。CP保存实际Runtime／basis，按同一Plan的实际trace Native前缀逐tail推进；不普遍以最终Native冷marker比对旧CP。旧height／M／其它无refresh计划只推进BoundNative／Order，不改marker bytes、LastRefresh或链，不因此全图重建或新增拒绝。

ShadowEnabled／BoundaryEnabled与GeometryMode独立，合法手工选项不为Uniform00受限；disabled cold不能伪签M已知，但逻辑P来源仍可独立KnownUniform00。unknown CP仍unknown，原sameDoc／layout／definition／Order强门保持，禁止借flags变化新增跨definition恢复例外；全新无CP Cold Open仍按真实Native资格。三CP同一实际基底、四条外层ChangeSet完整保留，不截叶凑tail4、不重发作者命令或回填最新cold到旧CP。

H沿R24现API／bank／active高水位／End proof slices租约。新增来源proof与真实容量进入A的H成本；唯一Final在完整候选及既有policy之后、persistent安装之前，actual finally快照在Job发布前接棒，TryLock／三attempt与owner窗口保持。M trace／P descriptor／Plan.R／B Peak和C桥工作分别计量，不借H、retained或旧flight额度互相抵扣。

C的引用上界由源码八个work、每work最多四retired、现tail最多四推得`8×4+4=36`。固定两组36指针、两int目录分别对`*TerrainPlan`与`*ChangeSet`按identity去重：同Plan.R全体只计一次，同Plan下不同正文各计一次；不另把tail.After加入R。实际`unsafe.Sizeof`64位为592B，另计唯一Controller的C常驻，在首次cold／实例总报价中一次计入，旧镜像恢复不重复算同一目录。每条return都清全部强引用；越界holder／rootCount／retiredN／tail明确拒绝，不能静默截断。

Plan.R包括outer、真实子Plan、M前缀和自有proof；规范getter E、C Replay纯ordinal索引和B峰值分别预扣。A具名Native Many并集仅覆盖可能超过64的真实Build／Material marker前缀，保旧64入口、五完成叶／基线六逻辑端点和全局root帽，不把Many当上调总预算。声明的逻辑CPU内存模型不冒物理Go heap／GPU driver峰值。

## 实际写集与分工

唯一[r19白名单](../tmp/r25-composite-root/coordination-r0/implementation-scope-r19.json)共72路径，owner分别GPT-6.1 Sol／max，不派生孙代理。root只协调、源审、集中验收与串行Git；阶段所有权不自动扩大到其它文件。

| owner | 路径与数量 |
|---|---|
| A生产33 | `internal/editdoc/{types,brush,brush_height,brush_texture,brush_blight,brush_ramp,brush_water,brush_composite,terrain_composite_batch,terrain_composite_history,terrain_water_batch,terrain_water_plan,terrain_plan,terrain_material,native_points,document,edit,terrain_patch,special_history,history_budget,terrain_marker_trace,terrain_schedule,brush_cliff,brush_cliff_tail}.go`；`internal/war3/cliff/{author_batch,topology,schedule,marker_refresh,native_tile_query}.go`；`internal/observe/{brush,mcp,routes}.go`；`internal/war3/water/native_points_cow.go` |
| A测试10 | `internal/editdoc/{brush_composite_reference,brush_composite,composite_save,history_budget_reference,terrain_material}_test.go`；`internal/observe/{composite_brush,mcp}_test.go`；`internal/war3/cliff/{author_batch,marker_refresh,native_tile_query}_test.go` |
| B共11 | `internal/render/{terrain_batch,terrain_water_binding,terrain_palette,terrain_schedule,shadow_bitmap,terrain_shade,types}.go`；`internal/render/{terrain_composite,terrain_noth_marker}_test.go`；`build/windows/version.rc`；`scripts/build.ps1` |
| C行为7 | `internal/app/{deltas,terrain_changes,water_activation,ramp_catalog_view,recovery}.go`；`internal/sceneimport/{topology_policy,terrain_policy}.go` |
| C版本／测试3 | `internal/app/types.go`；`internal/app/composite_brush_test.go`；`internal/sceneimport/composite_policy_test.go` |
| C维护8 | `AGENTS.md`、`README.md`、`docs/{CONSTRUCTION-PLAN,PROTOCOL-AND-EVIDENCE,RENDER-BEHAVIOR,INTERFACES,EDIT-SAVE-DEPENDENCIES,R25-COMPOSITE-BRUSH-PLAN}.md` |

A的三个窄hook捕获真实M callback Native时点及writer Source／Target／Role，不改变旧算法；新Many仅为具名多前缀计量。C不改controller、history_budget、terrain_plan、cliff_recovery、native_tick_windows、播放／水时钟、sceneimport/cliff_resources或cliff_topology，不新增宿主cold注入。新增tmp工具／日志仅写各方全新tmp槽；EXE、输入地图、PNG、Save与Go buildwork只写bin全新槽。config.json不读改、第三方gitlink不动、无hash核文件，路径／大小／mtime与Git diff保来源。

## 直接验证与提交门

[冻结有限集合r14](../tmp/r25-composite-root/coordination-r0/finite-verification-plan-r14.json)共71测试主＝50直接旧＋21新、6包；不是整仓测试或旧FW全矩阵。修复选择、旧pass复用、阶段授权和实际结果见[唯一状态表](CONSTRUCTION-PLAN.md#当前状态)及其正式报告。原[run-related.ps1](../tmp/r25-composite-repair-verifier-c2-r1/run-related.ps1)、[README](../tmp/r25-composite-repair-verifier-c2-r1/README.md)与[grant-interface](../tmp/r25-composite-repair-verifier-c2-r1/grant-interface.md)保形成时source gate；本次接续按[新来源Grant](../tmp/r25-resume-20261027/root/source-transition-execution-grant.json)及[repair-verifier-r2](../tmp/r25-resume-20261027/b/repair-verifier-r2/ready.json)，采用新static／types、CPU8＋63有据复用并集、首次race71的门序，不直接重用旧r32命令或静态结果。入口或门缺失／不适配即阻止相关验证，不能退回固定R16集合的`scripts/verify-related.ps1`或旧硬72入口。Go进程显式继承项目tmp下实际TEST_TELEMETRY_DIR与off，bin新槽承接buildwork；只读go env结果不能倒推更早目录已证。

C共17主＝14直接旧＋3新。新主分别为`TestR25ControllerCompositeCloneGrantAndAtomicHistory`、`TestR25ControllerCompositeRecoveryOwnerWindowAndBudget`、`TestR25SceneImportCompositeEveryPrefixQualification`，覆盖嵌套clone／真实grant、FIFO Water3＋Ground＋Height、严格root位证、单Replay／memo、Final整笔拒绝与原ID重试、真实同值运行Noop／空End、36identity与592B实计／错误return清引用、owner→End lease、三CP／四外层尾、每叶真实资格和四种合法手工flags。CPU renderer=nil只证作者／H／原语；直接B热operator为离线消费，不冒真实GUI／GPU或恢复新帧。

旧C直接主保R10地形桥／Noop／背压三主、R10／R11 topology恢复三主、R5 water恢复两主、R10／R11 sceneimport政策三主、R24 H两主和R21暖尾一主；名称与去重以r14逐项列表为准。A独立参考／净零／特殊有序历史／保存与B真实M／P消费者另各守冻结用例，不把C局部测试冒完整case6。

HTTP／MCP限定输入为一张canonical图、最多五叶、单Replay UndoRedo、NOTH／UNNOTH真实热operator、普通raise无即时refresh保持warm后sameDoc recover、匹配强Receipt的新帧、最终主实例PNG1／Save1及同EXE真正新PID cold1。独立fixture／reference和runner先准备并过审，7B／palette／Native／marker／顺序expected由独立参考事前生成并审定，M遵n5内向halo，LUT两行可区分且无对象；private P／proof留CPU与源码，不扩公网debug口。保持root审批源码→root构建／生成→A审gold→root冻结→root运行的门序；执行授权和结果见唯一状态表，准备完成不能当产品通过。旧失败实例的实际PNG／Save与最终主分列，不能称整轮唯一。

最终参考输入的stage14为已有普通raise Size1／circle、World[-896,-896]的Begin／Stamp／End三请求，一次作者增版／StageCount0／OrderDelta1、0CRT；GH独立量化点18 raw8192→8217。旧raw能力门不变，净点干不能代替完整资格halo干。W3I走flags0x400且四CameraBoundsComplements=0的原补边分支，17×17／Center[-1024,-1024]导出最终Bounds[-1024,1024]²，256粗格及4096fine全在内，0x800／0x1000岸浪位仍0。[最终工具源](../tmp/r25-resume-20261027/c/http-reference-r3/ready.json)、[原图审计](../tmp/r25-resume-20261027/root/original-audit-r2/audit.json)及[A全候选／边界审核](../tmp/r25-resume-20261027/a/full-gold-r4/ready.json)绑定该前置；独立WPM六贡献算法不据got改变。旧raw资格与旧flags0失败、两次前审漏及driver更正只追加入报告，原件不追写。

最初reference准备的[语法门](../tmp/r25-composite-root/reference-syntax-r0/summary.json)、[工具编译](../tmp/r25-composite-root/reference-build-r0/summary.json)与[原图审计](../tmp/r25-composite-root/original-audit-r0/audit.json)保形成时输入范围；最终新工具／输入及独立保存结果另见[0.17.5报告](ACCEPTANCE-0.17.5.md)。参考构建不冒产品构建，各次启动窗GF与金票只绑定其真实实例，不沿失败旧票授新进程。

R25产品保持“计划与完整实现”“修复与限定验收”两个检查点，当前进度只见唯一状态表。root提交前核准当次实际暂存白名单、保既有无关改动，提交后核本任务应保存内容无遗漏，不push／tag、不改写历史或旧封件，不预填未来commit SHA。用户独立授权的纯文档维护可另存维护检查点，仅按其八文档白名单及静态核对收口，不改变本计划已批准的多人产品分工或授予产品写入／运行范围。

## 沿用验收与未覆盖边界

R24的CPU15主63子来自11＋3＋1逐主重置并集，非一次新15全跑；首次race15主63子／3包，已冻高度HTTP完整四阶段289×7B及四完成新帧通过，Save0／PNG0／冷重开0，唯一实例已严格Stop。renderer=nil CPU legacy DOO只证真实作者提交、H及UndoRedo／memo；真实Tick／Capture接线属源码审，HTTP实际新帧仅高度流程，PNG0不冒0.17.4视觉查看。qualified普通DOO必然nilPlan的旧必修前提已撤回，R24只保未额外验该成功尾／呈现／恢复的范围。

已测0.17.4 EXE实际来源仍是`46a06e35f833a69042fd09fd98c016de9ff1bedf`加构建时两测试与build脚本dirty，20583424B、mtime UTC ticks639286736684159850、2105项选源保持；db53或未来R25提交不能替换该构建来源。R21／0.17.3图像范围保其报告，R25各层执行状态仅见唯一状态表；不得从这些旧结果推出本版构建／截图／Save／冷开或原机配对像素验收。

R25限定实现不宣称全部528F30分支、零售逐帧1:1、其它factory／父材质、PREM、完整环境／灯雾天气、外层visibility／cache、普通B桥top、special全表偏移所属完整父流程、物理Go heap／driver峰值或正常Close已闭合。Mode0／外注非空rules后继域如需开放，须另定真实输入和时钟合同，不修改本期旧API行为，也不把已交三组笼统列回缺证。
