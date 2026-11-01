# V3 施工计划与当前路线

## 当前状态

本表是唯一当前状态入口；README、接口、协议、D-01／D-02及当前阶段计划只引用本表，不自行维护另一份进度。历史报告与下文历史构建来源仍按形成时范围使用；新维护提交不替换实际验证或产品构建来源。

| 字段 | 唯一当前记录（2026-11-02） |
|---|---|
| 轮次 | 用户专项[R86j取消效果512MiB固定配额](R86j-EFFECT-MEMORY-PLAN.md)由主代理亲自实现，待定向验证与原图预览；其它暂停轮次不启动。原渲染覆盖进度：渲染覆盖并行批：R77已验收（0.17.51）；[R78对象影子／ubersplat](R78-OBJECT-SHADOW-PLAN.md)、[R79 PREM](R79-PREM-PLAN.md)、[R80局部灯](R80-LOCAL-LIGHTS-PLAN.md)、[R81／R81b加载容错](R81-LOAD-ROBUSTNESS-PLAN.md)、[R82预置死亡外观](R82-PREPLACED-DEATH-PLAN.md)、[R83真实GPU看图与崖坡／贴地图局部灯修复](R83-VISUAL-CHECK.md)、[R84模型可视事件](R84-VISUAL-EVENTS-PLAN.md)、[R85渲染小修](R85-RENDER-POLISH-PLAN.md)、[R88节点挂点](R88-NODE-PIVOT-PLAN.md)、[R88b RIBB锁帧与SPN子模型RIBB](R88b-NODE-RIBBON-PLAN.md)、[R87暂停空维护](R87-IDLE-MAINTENANCE-PLAN.md)、[R86真实大图打开预算与地表小网格共享页](R86-OPEN-BUDGET-PLAN.md)、[R89水面影子与splat水上分支](R89-GROUND-IMAGE-PLAN.md)、[R79b SPN子模型自身事件](R79b-SUBMODEL-PLAN.md)、[R87b票据去重表随票据数增长](R87b-UNION-TABLE-PLAN.md)、[R86b PRE2几何按页合并与边长大于161的荒芜图首帧修复](R86b-COVERAGE-PLAN.md)、[R89b DNC太阳方向修正（正午整帧偏暗）](R89b-LIGHT-COVERAGE-PLAN.md)、[R87c崖坡并集字节遍历提速](R87c-UNION-GRANT-PLAN.md)、[R85b原生绘制通道普查与天空](R85b-PASS-CENSUS-PLAN.md)、[R89c普通模型LITE一律点光与special覆盖重建](R89c-VISUAL-PASS-PLAN.md)、[R86c截图回执竞态与RIBB／天气／splat几何按页合并](R86c-CAPTURE-PACK-PLAN.md)、[R85c显示项可调与默认值](R85c-VIEW-CONTROLS-PLAN.md)、[R86d荒芜多根去重工作区按布局计](R86d-BLIGHT-ROOTS-PLAN.md)、[R89d水面随chunk受局部灯与崖坡8盏](R89d-LIGHT-COVERAGE-PLAN.md)、[R85d地图天气预览、光照开关与地图雾取值](R85d-MAP-DISPLAY-PLAN.md)、[R89e渲染相关测试门排查](R89e-GATE-TRIAGE-PLAN.md)、[R88d原生静态回传落实：步行单位Z取max(地形,水面)](R88d-NATIVE-INTAKE-PLAN.md)、[R86e地面表重复TileID与图集高不整除4不再拒图](R86e-OPEN-SWEEP-PLAN.md)、[R85e验收驱动准备](R85e-ACCEPT-PREP.md)、[R89f验收前测试门：GPU门全集与race](R89f-GATE-SWEEP-PLAN.md)、[R88c Game域LockZ画绕Z柱面公告板（用户改判先合并，朝向待P1）](R88c-LOCKZ-PLAN.md)、[R89g原生静态回传落实：水面去ObjectLUT、去special Z＋20、选灯改起始角点](R89g-NATIVE-INTAKE-PLAN.md)、[R86f大图打开：PRE2目录与负载池、效果冷构造计步、预算类失败让作业失败](R86f-BIG-OPEN-PLAN.md)、[R86i大图后续：PRE2预算检查改读维护的和、首次维护前的预算失败让作业失败](R86i-BIG-FOLLOWUP-PLAN.md)、[R85f开图机位照KKWE实测、关闭地图天气后计数归零](R85f-DEFAULT-VIEW-PLAN.md)已并入MAIN待集中验收；[R90 KKWE编辑范围](R90-KKWE-EDIT-SCOPE.md)已入库（只读调研）。进行中：R86g大图崖坡／Ramp冷目录预算（R85e查≥257×257荒芜图9张中7张被崖坡预算前置拒绝，复合笔刷走不到）、R86h测试图库渲染覆盖普查（140张出帧图共1766条渲染侧Unsupported、103条Unsupported，按类分出地形上该画而没画的并修；附0D736B6F红屋顶黑斑点）、R89h CPU整包旧失败定性（render／app／sceneimport／war3整包35个顶层失败测试，分过时测试与产品回归）、R83b崖格地面（DotA等图崖边地面画成按格对齐的平色阶梯块、没有地表过渡，水盖在上面呈紫色；R83基线截图已有）。研究员已交IDA静态batch01—09，结论与V3处置记在[汇总页](NATIVE-EVIDENCE-REQUEST-R78-R90.md)§0。[手册核对](MANUAL-AUDIT-2026-11-01.md)已完成（只读）：被推翻与待确认的项记为[汇总页](NATIVE-EVIDENCE-REQUEST-R78-R90.md) C13—C15与§3“手册核对新增”行，确定要改的两项已由R89d完成。覆盖全面第一／视觉大差不差第二，完整渲染未完成、KKWE未启动；编辑阶段只做HTTP/MCP，不做GUI编辑。 |
| 版本 | MAIN已由根升0.17.52（0de7e38，`internal/app/types.go`、`build/windows/version.rc`、`scripts/build.ps1`三处）；已验产品仍为0.17.51（4fd30cd clean，见[0.17.51验收](ACCEPTANCE-0.17.51.md)）。0.17.52产品构建与验收待本批收齐，子轮次不改版本文件。 |
| 阶段 | MAIN f613b0e＝R77＋R78＋R80＋R79＋R82＋R81＋R85＋升版＋空切片冷账修复＋R90文档＋R81b＋R83＋R84＋R88＋R88b＋R87＋R86＋R89＋R37断言修正＋R79b＋R87b＋R86b＋R89b＋R87c＋R85b＋R89c＋R86c＋R85c＋R41—R44过时测试修正＋R86d＋R89d＋R85d＋R89e＋R88d＋R86e＋R85e（只入文档，驱动在`tmp/accept-0.17.52/`）＋R89f（只改测试）＋R88c＋R89g＋R86f＋R86i＋R85f，均为“实现＋owner直接测试”检查点；根在MAIN补跑R81b／R83／R84／R86／R87／R89／R79b及R79／R80相关测试通过（非race）。根用dev EXE与轻量HTTP驱动`tmp/r86-accept/accept.py`预检：DotA／塔防／busiwufu出帧截图；DotA笔刷raise→Undo／Redo／暖恢复／Save（W3E／WPM）／同进程重开一致。新进程复现打不开或不出帧的F177E9C7、0D736B6F、4913CAE9、87D32F77、3F515EEB由R86修复，owner在同一进程依次打开这5张与dota、busiwufu均出帧截图。产品构建、GPU实画集中验收待进行中的轮次并入后做。 |
| 基线提交 | R76验收b3ecda8已保存clean，为本计划起点；实际.50构建／分批验证及PNG仍按[旧报告](ACCEPTANCE-0.17.50.md)来源，不重贴本轮SHA。 |
| 允许的未提交改动 | MAIN仅R86j计划、施工表及app/effect_frame.go、effects_integration_test.go、render/pre2_frame.go、pre2_directory_r86f_test.go六路径；R86g（codex/r86g-ramp-budget，worktree `tmp/wt/r86g-ramp-budget`）、R86h（codex/r86h-coverage-census，worktree `tmp/wt/r86h-coverage-census`）、R89h（codex/r89h-cpu-triage，worktree `tmp/wt/r89h-cpu-triage`）、R83b（codex/r83b-cliff-ground，worktree `tmp/wt/r83b-cliff-ground`）在`tmp/wt/`各自worktree，完成后由根审源串行并入。不动AGENTS／旧封存／版本标签。 |
| 本批白名单 | 并行轮次各自计划文档列写集：[R78对象影子](R78-OBJECT-SHADOW-PLAN.md)；R79／R80／R81计划随实现落盘。版本文件只由根在合并后统一升到0.17.52。 |
| 下一步 | 先完成R86j用户原图新帧／截图，以下原排期保持暂停：收齐进行中的R86g／R86h／R89h／R83b并入MAIN；集中验收补2FA382DA默认视图截图（R86i见偏暗，R85f未单独复核，很可能同为冷首帧零盒）；集中验收须跑全部GPU门（R89e、R89f查明共15项自R3、R11、R17、R37、R46、R66、R86起就失败，当时各轮只跑了本轮新增的GPU测试，均已修测试）：`bash tmp/accept-0.17.52/gpu-gates.sh <CHECKOUT>`，CHECKOUT不能是MAIN根，须对最终SHA建临时worktree；根在MAIN上补跑CPU测试的冻结预期变量见`tmp/root-merge-env.sh`；editdoc四项旧失败与observe R15留到KKWE编辑阶段随相关改动处理；build.ps1构建0.17.52，用`tmp/accept-0.17.52/`驱动（plan-r1：plan-r0的12图视图＋显示项视图＋大图编辑往返，见[R85e](R85e-ACCEPT-PREP.md)；大图编辑目标按R86f／R86g结果定，跑不通时退DotA）与`gpu-gates.sh`全部GPU门集中验收。随后据[R90](R90-KKWE-EDIT-SCOPE.md)进入KKWE真实编辑（只做HTTP/MCP）：批1 R91对象类型目录与按需准备、R93区域与镜头（w3r/w3c），批2 R92对象属性、R94单位／物品放置（用户已定：只放置到地面，不提供物编属性修改）；R95非固定Z跟随地形等Q04查明KKWE处理方式再定；Q01（KKWE能否无损读回V3保存图）等15条待调研见R90 §6；R78—R90的缺证、冲突与用户裁决汇总在[NATIVE-EVIDENCE-REQUEST-R78-R90](NATIVE-EVIDENCE-REQUEST-R78-R90.md)。 |
| 禁做项 | 产品owner仅在已授路径完整实施，维护owner不改源、不运行Go／格式／函数／产品／Git，根串行Git与集中验收。无config读写stat／hash／清理／原PE新采／派生；不改旧证据／产物，不造框架／假网格／shader GPU大矩阵，不预填新构建／验证通过。 |
| 待证假设 | R78建筑影子尺寸与ubersplat出生／衰减按V3政策，缺证见R78计划§5；水面第二张影子由R89按V3政策实现。单位父附件超出前8观察窗，只由CPU与PNG承证。PREM／局部灯／加载容错等原生边界随各计划列出，汇总见[NATIVE-EVIDENCE-REQUEST-R78-R90](NATIVE-EVIDENCE-REQUEST-R78-R90.md)；带RIBB且Death循环的模型已由R88b锁末帧。旧`Edit.Height`对带水标志格整格拒绝（busiwufu约98%点带水，整图不可用该路径改高），交R90列差距。 |
| 最近验证 | R86j尚待执行：原dev EXE已把指定257²地图加载至渲染阶段，不将瞬时presentation错误冒作512MiB拒绝。以下为既有结果：2026-11-01：MAIN并入R85f（f613b0e，cherry-pick c7ee8f3，无冲突）后build与app vet通过；render／app／sceneimport／war3整包CPU测试并入前后失败集相同（77条），新增TestR85f三项通过（非race）。R85f：带地形调度的图冷首帧已发布地表包围盒是零盒，旧取景退化到原点、眼在地面以下（DotA全黑；4913CAE9只剩天空穹顶内壁白与清屏黑）。开图机位改照KKWE map2开图实测VIEW（work50 n4 §9、n6 §2）：距离1650、俯角56°、朝北，目标取w3e点阵中心点的实际地表位置（V3政策，待原生证）；FOV 45°、Near 1、Far 30000保持V3默认（KKWE实测竖直约34.6°、Near 100、Far 5000，根定不跟：远裁剪按用户裁决默认30000，FOV可经/v1/camera改）。大图默认视图由整图远景变为近景，用默认相机量的开销数字前后不可比。地图天气预览打开时若天气系统尚未建立，关闭时全部发射器退役、计数归零（4913CAE9修前剩发射器7个）。截图`bin/0.17.52/verification/r85f/before|final`（DotA、4913CAE9、busiwufu、0541A0C1）。2026-11-01：MAIN快进并入R86i（282557b，基于dae6767，其间MAIN无新提交）后build通过；render／app／sceneimport／war3整包CPU测试并入前后失败集相同（77条，含子测试），新增TestR86iBootstrapOpenFailsBeforeFirstMaintenance（5子例）、TestR86iPRE2BudgetSumsMatchCost通过（非race）。R86i只改CPU侧预算记账与作业生命周期，未重跑GPU门。R86i：PRE2预算检查不再每次全表扫描`Cost()`，发射器字节、已分配粒子数与模型／原型目录字节在增删与扩池处累加维护，接受与拒绝不变；211D8012每帧13.4—20.7秒降到2.2—2.7秒（效果发布12.3—19.2秒降到1.06—1.30秒），60秒内新帧2FA382DA 54→147、C813AFB5 14→30、EEC2DCB6 65→110、211D8012 4→33。R85e报PRE2候选门卡死的2FA382DA、C813AFB5、EEC2DCB6在dae6767（含R86f）上已持续出帧，未另改代码。带地形调度的图首次维护前的预算失败现在让open作业失败，同`scheduleFailure`结束loading。另：当前整包CPU有35个顶层测试失败（含子测试77条），多为R46节点姿态、R66报价与布局合同变动后未跟的过时测试，交R89h定性。2026-11-01：MAIN并入R89g（af3a9af，cherry-pick 0938af6）与R86f（65595ad，cherry-pick a220c0d），无冲突；build与render／app／sceneimport vet通过。render／app／sceneimport／war3整包CPU测试（跳过需显式启用的Vulkan主，设`tmp/root-merge-env.sh`）并入前618b405失败79条、并入后77条：R86f把R10 OptionalBundle一子项判为过时测试并修好，R89g删去断言已去行为的TestR89bGroundImageSpecialCoverLift、TestR89cGroundImageCoverageOnlyDirty，其余失败集相同，新增TestR89g四项、TestR86f四项通过（非race）。临时worktree在65595ad上跑GPU门全集69项一次全过（`tmp/accept-0.17.52/runs/full-65595ad/`，截图`bin/0.17.52/verification/root-merge/gates-full-65595ad/`）。R89g：水面顶点色去ObjectLUT（固定影子下的边界位格与地图末行末列水面不再压暗）、去special覆盖角点Z＋20、chunk选灯采样点由盒心改为起始角点、水上影子alpha只取深度LUT且须AboveWater与WaterAlpha同置，R5 GPU控点期望在测试代码内按新算式重推。R86f：PRE2帧目录单独报价，粒子负载池由64MiB扩到512MiB（V3政策，根接受；大图上约占地形2GiB预算中200—300MB编辑余量），冷构造scalar／node按字节计步（97EFDDCD首帧144260704→78006568），publishEffects预算类错误让等帧作业失败，壳包报错写明缺war3map.w3e；211D8012、9632A935、97EFDDCD开图出帧并持续出新帧。2026-11-01：用户改判LockZ先合并，MAIN并入R88c（a0b7a78，cherry-pick -n 123c947）。根补：R49 GPU门的Game NaN断言改为有限，改读另建独立预期`tmp/r88c-game-lockz-cylinder-20261101/b/gpu-expected-r0.json`（Game三角处由地面改为红色GEOS，按R49 r0投影手算；r0原件不动），`gpu-gates.sh`同步。build与render、mdx vet通过；mdx整包与render／sceneimport／app的R49／R37／R38／R46／R51／R88／LockZ／Node／R78／R75测试并入前后失败集相同（mdx 30条、其余10条，均为旧失败），新增TestR88c通过（非race）。临时worktree跑GPU门R37、R38、R46、R49、R51共5项通过（`tmp/accept-0.17.52/runs/r88c-merge/`，截图`bin/0.17.52/verification/root-merge/r88c-gates/`）。朝向（180°或镜像）待P1。2026-11-01：MAIN并入R89f（b1ef7a5，cherry-pick 0c01196，只改测试，与R86e／R88d／R85e文件不重叠）后build与render vet通过，render R39／R64／R45／Terrain*／R40／R86／R13 CPU测试（设`tmp/root-merge-env.sh`的冻结预期）除R45 `same_game_raw_mixed_pre2_identity`旧失败外通过（非race，未跑GPU门）。owner在f0d7c6d上跑GPU门全集69项：失败10项均为过时测试（R11、R12、R14、R15 Vulkan主由R86共享页引入，R13由R37，R40、R45由R46，R64由R66，PersistentEdits、R1Ground由R3），修测试后69项一次全过；race覆盖R85c—R89e相关8包50个顶层测试及R6、R7、R10、R71 GPU门，无DATA RACE。见[R89f](R89f-GATE-SWEEP-PLAN.md)。2026-11-01：MAIN并入R85e文档（432c9c7，cherry-pick 58d18d5）。驱动在`tmp/accept-0.17.52/`（accept.py、plan-r1.json、plan-r1-dota-bigedit.json，不入库）；owner试跑：0D736B6F地图雾开关、4913CAE9地图天气（8条、815个发射器）、0A7FC06D火盆夜景、F177E9C7与4913CAE9最大水域通过；大图编辑在3F515EEB被“完整Ramp冷目录未准备”挡住，在2FA382DA开图数秒后被PRE2候选门卡死；DotA上复合笔刷与水批的撤销／重做／恢复／Save／新PID冷开通过，两次Save都只写w3e与wpm。2026-11-01：MAIN并入R86e（03ee951，cherry-pick 98317fa，无冲突）后build通过，render与sceneimport的R86e／R86／R10Terrain／Terrain*／R78／R88d测试共28项（含子测试56条）通过（非race，未跑GPU门）。owner扫测试图库156张：修复前20张失败，修复后12张（加密壳包9、PRE2完整目录预算2、效果发布工作量1），后两类与加密壳包报错交R86f；整库扫描用的是只含重复TileID修复的构建，最终源码只重跑5张。2026-11-01：MAIN快进并入R88d（78dedfb，基于125162e，其间MAIN无新提交，树与owner所测相同，根未重跑）。owner验证：新增TestR88dSceneImportWalkingUnitTakesWaterSurface、TestR88dGameBillboardedBasisFollowsC9D0、TestR88dWeatherBit9SkipsPostureMatrix（各有负对照），直接受影响的sceneimport R75／R78／R89与app R75／R85单位测试及mdx／weather／app既有核对测试通过，build与vet通过（非race）。产品只改`sceneimport/unit_item_resources.go`：除地上物品外所有单位取max(地形,所在格湿角最高静水面)，步行、马匹、建筑与未知移动类型在浅水格改取水面；建筑同改由根接受（V3政策：原生出生与移动路径不分移动类型，待原生证）。事件、Billboarded、LockZ、C2／C3、`sub_6F199E10`核对后不改，见[R88d](R88d-NATIVE-INTAKE-PLAN.md)。2026-11-01：MAIN并入R89e（6cef6c4，无冲突，只改测试）后build通过，app TestR41HostGamePRE2VisibilityLifecycle、TestR33GameShoreStandSelectionAndRecovery与render R10／R86系列共66条通过；`TERRAIN_V3_GPU_TEST=1`下GPU门TestR6CliffActualVulkanCompositeAndLifetime、TestR7BlightActualVulkanCompositeAndLifetime、TestR10TerrainTopologyActualVulkanAuthorRecoveryAndLifetime通过（非race）。R89e判明五项都是过时测试、没有产品回归：R10由R86共享页引入（测试仍按虚Ref查登记表），R6由R17 A-1起首组按tag选档引入，R7由R11起复制输入7B引入，R41与R33由R46起纯PRE2带节点姿态进scalarObjects、DerivedModelFrame带NodePose引入。2026-11-01：MAIN并入R85d（bf8e48a代码、059d200文档，RENDER-BEHAVIOR自动合并）后build通过，app的R85d／R85c／R71／R16／R7x／R67／Camera／TerrainView、sceneimport的R85d／R68／R72／R85b／R73、render的R85b／R85c／R71天气、w3r、nativehost、observe测试共223条通过（非race）。原被夹具TerrainZFog Style为空挡在开图的TestR16ControllerRibbonDOOLifecycleHistoryAndSaveBoundary、TestR32ShoreSlotsRandomLifecycleAndRecovery、TestR10ControllerTopologyCatalogSnapshotIsBoundedAndOwned现已通过；TestR41HostGamePRE2VisibilityLifecycle（“纯PRE2被制造GEOS ScalarState”，`pre2_visibility_r41_test.go:345`）与TestR33GameShoreStandSelectionAndRecovery（“渲染失败重送重抽或重建”，`shore_stand_r33_test.go:438`）能过开图，在后段失败，此前被开图失败掩盖，交R89e；R77、R76缺冻结输入目录（环境项），observe R15为旧基线。R85d产品截图：4913CAE9打开ShowMapWeather后8条地图天气（1条全图雪＋7个区域），815个发射器、约6.4万个存活粒子，满屏落雪。2026-11-01：MAIN并入R89d（b418189，无冲突）后build通过，render的R89d／R83／R80／R5水面／R89／R89c／R86c／R85c与局部灯、水面测试，mdx局部灯，sceneimport水面测试共187条通过（非race）；render TestR14WaterAuthorActualVulkan需显式Vulkan门。R89d在worktree跑GPU门：R5水面通过；R6“alpha0首组mode0且写Z”一项、R7、R10失败，换回旧内容同样失败，属旧基线；R11、R14需根冻结oracle未跑。产品截图（0A7FC06D火盆，午夜关雾）改后溪水整段变亮、崖面变亮、地表不变；选灯没有距离限制（R80 P3），多灯夜景的水面集中验收时要看一眼。`r3GPUObserver`对局部灯缓冲读回会报错（缓冲没有transfer-source用途），现有GPU门不带局部灯，未暴露。2026-11-01：MAIN并入R86d（1c937e0，无冲突）后build通过，blight与editdoc整包、app的R10／R11／R21／R24／R25／R76控制器测试、render R11 Ramp／Palette测试共2571条（含子测试）通过（非race）。失败项均非本轮：editdoc的TestR10CliffSupportDomainAndNativeTail、TestResidentSerializePreservesUntouchedRecordsAndNetUndo（保存写集期望3个成员，实得doo与w3e）、TestResidentArchiveSaveAndReopen、TestR9SpecialSharedRuntimePathingAndHistory，根在0.17.51（4fd30cd）上同样失败；app TestR10ControllerTopologyCatalogSnapshotIsBoundedAndOwned是夹具TerrainZFog Style为空，与R16／R33同类，待R85d的地图雾坏值不阻断开图；render TestR11TerrainRampActualVulkan需显式Vulkan门。R86d未用产品EXE在257×257及更大的真实图上复验，集中验收时补复合笔刷与水批。2026-11-01：8d2cee0修正R41—R44过时测试（R46起Game节点域要求同源NodePose，测试辅助未补；R44不再锁ModelAsset总尺寸），render TestR41／R42／R44共21条、TestR43／R53共8条、TestR47／R67共5条在MAIN通过（非race，GPU门未跑）。2026-11-01：MAIN并入R85c（0baab21，无冲突）后build通过，app的R85c／R7x／R67／Camera／TerrainView测试47条、render天空、observe的R85c／TerrainView、sceneimport的R68／R72／R85b测试在MAIN通过（非race）；app TestR76因冻结输入目录缺fixture.json未过，属环境项。事前冻结的预期路径：R53_ALPHA_EXPECTED＝`tmp/r53-game-ribb-alpha-20261030/a/expected-r0.json`，TERRAIN_V3_R67_EXPECTED_PATH＝`tmp/r67-native-fog-evaluation-20261030/b/gpu-expected-r0.json`，TERRAIN_V3_R71_EXPECTED_PATH＝`tmp/r71-native-weather-20261030/b/gpu-expected-r1.json`，TERRAIN_V3_R72_EXPECTED_PATH＝`tmp/r72-native-input-consumption-20261031/b/gpu-expected-r0.json`，TERRAIN_V3_R76_INPUT_DIRECTORY＝`bin/0.17.50/acceptance/r76-dead-input-r1`；GOTMPDIR须为绝对路径。2026-11-01：MAIN并入R86c（6a6e886，无冲突）后build通过，render的R86c／R86b／R86／R84／R89／R85b与Ribbon、Weather、Capture测试45条通过，blight整包、editdoc调度子集、app Capture／R87测试通过，observe 94条通过（非race）。失败项根在0.17.51（4fd30cd）上逐个核过：R42、R43、R45与observe R15同样失败，属旧基线；R44的ModelAsset布局断言（尺寸224）因本批R78—R85b给该结构加字段而过时，不是产品问题（R41—R44已由8d2cee0修正）；R53、R71缺事前冻结的预期文件，属环境项。2026-11-01：MAIN并入R89c（20227ca，无冲突）后build通过，mdx R80／R89c／R89b／R77／R85b、render R80／R83／R89c／R89b／R89／R78／R85b／R86、app R80／R77、sceneimport R80／R85b测试在MAIN通过，共36条，无skip（非race）。天空走DNC路径，不受这次LITE改动影响。2026-11-01：MAIN并入R85b（92a913c，无冲突）后build通过，render的R85b、经典模型、单采样器绑定、R86／R89／R73／R70／R75／R78／R83与环境所有权测试，sceneimport的R85b／R73／R70／FixedDNC／R89测试，app的Camera／R73测试，mdx的R89b／R73／R70测试在MAIN通过（非race，两个DNC GPU门未跑）。2026-11-01：MAIN并入R87c（7eacbbb，无冲突）后build通过，cliff整包与app的R87／R11／R21控制器、editdoc的R11／R21测试在MAIN通过（非race）。2026-11-01：MAIN并入R89b（f178980，无冲突）后build通过，mdx R89b／R73／R70／R80／R77、render R89b／R89／R78／R73／R70／R75／R80与环境所有权、sceneimport R73／R70／FixedDNC、app R73／R75／R77测试在MAIN通过，按R73、R70、R75冻结预期路径与客户端目录运行（非race）。GPU门TestR73DNCTimeGPU、TestR70DNCColorGPU、TestR75UnitItemGPU未跑；R89b推翻R73“含平移点变换”，这两个DNC GPU门在集中验收时按表内withoutTranslationRGBA重跑。2026-11-01：MAIN并入R86b（68d18fb，无冲突）后build通过，blight整包与render的R86b／R86／R13／R41／R58—R61及PRE2消费者测试在MAIN运行，42条通过；失败的只有下行列出的旧基线与需预期路径或Vulkan门的环境项（非race）。2026-11-01：MAIN并入R87b（e7f00d1，无冲突）后build通过，cliff整包测试在MAIN通过（非race）。2026-11-01：MAIN并入R79b（5bbc6cd，无冲突）后build通过，R79b新测试与受影响的sceneimport R84／R89／R88／R77、app R84／R88b／R89／R77测试在MAIN通过，共16条，含真实客户端与真实输入测试，无skip（非race）。2026-11-01：MAIN并入R88c的R37过时断言修正（9404c66），`TestR37GameNodeArithmeticAndConsumerClosure`在MAIN通过，移出已知基线失败；R88c的LockZ柱面公告板按用户裁决不并入，保存在codex/r88c-lockz（123c947）。2026-11-01：MAIN并入R89（c9104b7，无冲突）后build通过，R89计划§9所列新测试与受影响的R78／R83／R84／R77测试，连同R86／R87／R88／R88b测试在MAIN通过，共27条，含真实客户端测试，无skip（非race）。2026-11-01：MAIN并入R86（9a9c7ed，无冲突）后build通过，R86计划§6所列受影响测试（cliff、water、special、sceneimport、render、editdoc、app）连同R83／R84／R87／R88b测试在MAIN通过（非race，未跑GPU测试）。2026-11-01：MAIN并入R87（cef466a，无冲突）后build通过，cliff与app的R87新测试及受影响的R11／R21测试在MAIN通过（非race）。2026-11-01：MAIN并入R81b（c3c999a）、R83（f924e9d）、R84（841b4d2，classic_resources／model_budget两处冲突由根保留双方）后build通过，R81b／R83／R84及R79／R80新测试在MAIN通过。2026-11-01：e134565修复空非nil切片按0字节入冷账（busiwufu整图打开失败），只读探针坏条目1→0、dev EXE实开出帧，未跑包级测试。2026-11-01：MAIN上R78（render／sceneimport／slk）、R80（render／mdx／app）、R79（四包）、R82（sceneimport／app）新测试race均通过，无DATA RACE。已知基线失败（R77前即存在，非本批回归，不必重查）：mdx R30布局与R45报价断言；sceneimport TestR3SceneImportUnsupportedMaterialCannotPoisonWholeScene的Game标量检查；mdx TestR13PRE2PoolGrowthReservesWholeNewArrays、TestR45SceneGameKRTXNativeWireLoading（R81b以overlay回HEAD核为旧失败）；mdx TestR65PRE2VelocityParameters/quote_formula_and_single_payment（期望432 WorkSteps实得584，R88d在HEAD核为旧失败）；mdx TestR30的ClassicDefinition布局（实为568字节，合同写560）；render TestR45GameRIBBNativeIntegerWireConsumersAndIdentity的`same_game_raw_mixed_pre2_identity`、R37 `derived_and_mixed_node_domain_binding`、R38 `rotation_fullkey_source_alias_and_warm_rebind`三个子测试报缺节点姿态（R46后CPU助手链，R89f修报价后其余R45子测试已通过），observe TestR15SpecialStrictProtocolAndDiscovery，editdoc TestR10CliffSupportDomainAndNativeTail、TestResidentSerializePreservesUntouchedRecordsAndNetUndo、TestResidentArchiveSaveAndReopen、TestR9SpecialSharedRuntimePathingAndHistory（均在0.17.51的4fd30cd上同样失败）。render的R55、R63—R67 PRE2消费者测试与R67雾测试需要事前冻结的独立预期路径，未设时报“缺唯一独立预期路径”，不是代码失败。 |

## 本次维护更正记录

2026-10-27：原规则把“提交前无未提交改动”与保留既有改动并列、同因失败默认归责harness、将假设排除出一切计划，并未区分多人产品轮次与纯评审／文档维护；六份现行入口还重复首CPU前旧状态。现改为暂存白名单与保存完整性检查、先定位失败责任层、允许具名调查／验证假设，并集中到顶部唯一状态表；多人产品分工与R25原批准范围保持。依据为用户本次授权、[本次范围原件](../tmp/rules-review-20261027-09a921d2/scope.json)、现有规则／脚本源码及上表验证回执。既有两文档修改已作为基础保留，六测试修复不入维护提交。

受影响文件仅为`AGENTS.md`、`README.md`、`docs/CONSTRUCTION-PLAN.md`、`docs/INTERFACES.md`、`docs/PROTOCOL-AND-EVIDENCE.md`、`docs/RENDER-BEHAVIOR.md`、`docs/EDIT-SAVE-DEPENDENCIES.md`、`docs/R25-COMPOSITE-BRUSH-PLAN.md`。本次验证范围仅文档静态核对：检查规则一致性、状态原件关键字段、入口／链接与白名单及受保护改动；实际结果由维护提交说明记录，不预填通过数字，不产生产品验收结论。

## 已验范围沿用说明

2026-10-27：[R24／0.17.4历史容量补全](ACCEPTANCE-0.17.4.md)完成限定验收，[25件实现计划](R24-HISTORY-BUDGET-PLAN.md)的限定门全部通过。固定10旧＋5新＝15主／3包，CPU按11＋3＋1逐主重置归并15主63子，race首次15主63子；真实HTTP完整四阶段289×7B和四完成新帧通过，Save0／PNG0／冷重开0。parser／类型、实际构建及严格Stop已核，修复与限定验收由根保存第二检查点；不冒完整1:1或物理内存峰值。

R24只补history真实存储／End lease／纯值policy／owner窗口，不包含Composite。560480用户报告已交，A限定源审已封；marker外扩重同步、0008独立tile-byte消费者、NOTR descriptor／tile rawcode和F0 writer证据分域已入当前事实，不再列等待用户报告。R25按已交27／n4及28／n5接续限定模块，R21已验保持。

旧qualified普通DOO必然nilPlan而必须另修bridge／tail／恢复的前提，已由[根源码复核](../tmp/r24-history-budget-root/coordination-r0/doo-noplan-premise-review-r15.json)及[A审计](../tmp/r25-doo-qualified-a-r0/ready.json)撤回：正式load绑定runtime，DOO真实作者变化已有StampOnly。早期Growth还无Plan不能推最终缺Plan；当前只保“R24未额外验qualified成功尾／呈现／恢复”的范围，不据此自动安排独立必修或新增用户取证。

2026-10-27：前版有限已验[R21／0.17.3](ACCEPTANCE-0.17.3.md)，本模块不再列待办。[计划](R21-NATIVE-PATHING-PLAN.md)的31路径实现不变；后置报告及[补授既有intake纠错](../tmp/r21-native-pathing-root/coordination-r0/docs-evidence-addendum-r1.json)累计33件，新增范围仅文档；直接29主＝24旧（含3更名）＋5新，六包类型、CPU28＋1归并29主64子、首次race29主64子和真实HTTP／恢复／一图／Save1／新PID冷读通过。0100／同步selector1反馈／low6／逐call键与预算已闭有限合同；FullBuild全WORD清0及原顺序保留，global820000／this524／其它writer等仍UNKNOWN，完整目标继续active。

R22阶段仅做[交付证据纠错](R22-KKWE-DELIVERED-EVIDENCE.md)：work37／25、24§7和work50既有样本已收到，不再将KKWE实际139／141或所有同帧数据笼统列为待取证。该阶段没有生产／测试／版本／GUI施工，528F30组合形成时仅候选；其case6现由R25限定实施。R22的0.17.3／9a7c919及实际EXE来源保形成时事实，完整目标active。

2026-10-27前版已验[R18 C-1／0.17.2](ACCEPTANCE-0.17.2.md)：25路径实现V3正向高度保暖WPM兼容策略，几何／PN／bounds继续更新。类型四包及维修两包、CPU按27＋2归并29主45子、race首次29主45子、四图HTTP／两Save／新PID冷读均通过。[R19事实纠错](R19-CALLBACK-DOMAIN-REVIEW.md)撤回“原history同步terrain layer0而V3延M”的已证差异及即时层0方案；54A650直接对象域不证明地形层0策略，完整副作用仍UNKNOWN。该候选已移出当前待办，未立产品实施；完整目标继续进行。

既有规则附带汇编可按用户许可按需只读复核，非每条规则强制重证；R18形成时实际范围为根／A[回放入口r1](../tmp/r18-current-audit/root-coordination/session-r0/attached-history-review-r1.json)，其原层0解释现由[R19消费者补充](R19-CALLBACK-DOMAIN-REVIEW.md)纠正。原软件一手新采、取消的预检不恢复。B-1仅Game普通loader与KKWE／专用factory分域审计，未实施，不增加用户取证清单。

已收到用户指向的work37／21及直接引用已封文字，状态枚举、刚性蒙皮／FVF、DNC／水色链、Game帧尾和雾分域等静态结论已[入账](R17-EXISTING-EVIDENCE-INTAKE.md)，不再广泛请求重推。A-1据已封规则和维修前V3源审完成地表tag分档／分组修复，[0.17.1有限验收](ACCEPTANCE-0.17.1.md)已通过：CPU／race各8主16子、120×64单scene单copy Vulkan五点、HTTP单stamp＋Undo两新帧，Save0。后续KKWE实测已按[R22](R22-KKWE-DELIVERED-EVIDENCE.md)入账；剩余只保资源到draw、真实顶点／索引、FX完整历史及可区分lit灯域等未覆盖项；不把这些缺口写成全局blocked，也不把静态语义或本批通过写成原机配对像素已验。

现行证据分工统一见[AGENTS规则](../AGENTS.md#证据与历史)。 首批所需内容见[原机数据需求](NATIVE-EVIDENCE-REQUEST-R17.md)。[用户撤销记录](../tmp/r17-20261026/root-coordination/session-r0/user-cancellation-r0.json)已撤下原证／隔离／自建D3D8／driver预检施工；旧tmp/bin计划和四个部分源保留为历史，不再作为当前待办或自动恢复授权。总产品目标与R16成果保留，没有将整个目标置为暂停或完成。

前版2026-10-26已验[0.17.1／R17 A-1](ACCEPTANCE-0.17.1.md)，计划见[R17 A-1](R17-A1-PLAN.md)。前版[0.17.0／R16有限闭环](ACCEPTANCE-0.17.0.md)及以下R16记录沿用其形成时范围和来源，本批未重跑R16；完成记录见[R16](R16-RIBB-PLAN.md)。A／B／C开发owner均为GPT-6.1 Sol／max，根负责协调、源审、集中验收和串行Git，不派生孙代理。

根[原五包类型](../tmp/r16-resume-20261026/root-coordination/typecheck-session-r1/summary.json)和[补充两包类型](../tmp/r16-resume-20261026/root-coordination/material-types-session-r1/summary.json)通过；补充两包是原集合的受影响子集。[CPU／race最终归并](../tmp/r16-resume-20261026/root-coordination/session-r1/cpu-race-final-union-r1.json)各100主／140子全部最新pass、0skip、无DATA RACE，来源保持；按主Run重置旧子项后分批归并，不是重新一次全跑100或整仓测试。100主＝29新／71直接旧，原98加已有R6Cliff和FrozenPacket主，新增主声明0。

[唯一GPU r5](../tmp/r16-resume-20261026/root-coordination/gpu-session-r5/summary.json)ready=true、exit0，1主pass／0fail／0skip、sourcePreserved=true；使用事前[input-freeze-r4](../tmp/r16-resume-20261026/root-coordination/session-r1/input-freeze-r4.json)的46模型／280控点／12组／182 FacingReferences，实际5copy＋N00旧nocapture包提交，G00–G04五图均由根逐张查看。仅两个背景控点XY调整，46源及全部物理槽／面参考保持；50个背景点均经独立闭面排除和至少2.5px边距核对，详见正式报告。

[HTTP主r2](../tmp/r16-resume-20261026/root-coordination/http-main-session-r2/result.json)PID206760完成初始8种profile全Ready／Editable（含R005）、14作者动作、7PNG、memo／CAS／暖恢复／跨Doc和Save1；[同EXE真正新PID冷开r3](../tmp/r16-resume-20261026/root-coordination/http-reopen-session-r3/result.json)PID208248完成最终9条ordinary／7种、1PNG和Save0。8张图均1280×780且根逐张查看；原包和主／冷audit-save均通过。全部自启PID已严格身份受控停止，不冒正常GUI Close／device-loss。

唯一Save逻辑Written为DOO／WPM，独立ByteChanged仅DOO；W3E完整7B恢复且未写，WPM正文原样但逻辑重写，DOO9条、普通字段／特殊尾／512B前缀／其它成员保真。R004已由冻结remove删除，最终冷目录必需7种；旧reopen错误要求8种的失败原件保留，c-http-r3只改两方法按initialProjection／finalProjection取事前必需集，R005仍实际Ready。attributes已写checksum仅消费布局，不声称独立有效性。

## 当前基线

R25来源与执行状态只维护在[顶部状态表](#当前状态)。下列保留既有版本的真实构建来源，测试修复或文档维护提交不能替换这些历史来源。

R24计划＋完整实现检查点为46a06e35f833a69042fd09fd98c016de9ff1bedf。[实际产品构建](../tmp/r24-history-budget-root/product-build-session-r0/build-result.json)来自该提交加当时internal/app/history_budget_test.go、internal/editdoc/history_budget_test.go与scripts/build.ps1三项dirty；EXE20583424B／mtime UTC ticks639286736684159850，CLI／PE／RC／应用0.17.4，AMD64，2105项实际选源前后保持。真实go-work在全新bin验收槽且requested=actual；后续维护提交不替换实际构建来源，详见[0.17.4报告](ACCEPTANCE-0.17.4.md)。

前版R21实现检查点600e82aa9ff80e2730f0750d96700854203c961a；[实际产品构建](../tmp/r21-native-pathing-root/product-build-r0/build-result.json)为该提交加构建时唯一native_pathing_schedule_test.go dirty，EXE20417024B／mtime UTC ticks639286522964669187，CLI／PE0.17.3，2103选源路径／大小／mtime保持；原结果保[0.17.3报告](ACCEPTANCE-0.17.3.md)。

前版[R18验收形成时实际构建](../tmp/r18-c1-root/product-build-r0/build-result.json)来源为`ef07aecbb5a4033073de44c6dae0d70ec1d76a2d`加当时三项dirty：PROTOCOL维护、app地形桥测试、editdoc高度合同测试。EXE20402176B、mtime UTC ticks639286338265074196、CLI／PE0.17.2。[R18最终复核](../tmp/r18-c1-root/coordination-r0/final-verification-r0.json)记录当时2103项生产选源及冻结数据／工具路径、大小、mtime保持。R19仅另修topology.go一行说明性注释，该文件大小／mtime随之变化；旧EXE不重建，不能将当时元信息保持扩写成当前仍全保持，静态证据见[R19纠错报告](R19-CALLBACK-DOMAIN-REVIEW.md)。不计算文件hash，不拿后续纠错提交冒构建来源。前版A-1的干净e7ad497／20401152B来源保[0.17.1报告](ACCEPTANCE-0.17.1.md)。

前版R16的[build-session-r2](../tmp/r16-resume-20261026/root-coordination/product-build-session-r2/build-result.json)已测EXE为20401152B、版本0.17.0，实际来源为`a75852e98c10deb784f0475536c6a8ef17c75738`加构建时已录18项dirty；首实现提交为`6f0da4d2772c2c69b22be20869a9413f49634c84`。其[最终生产选源核对](../tmp/r16-resume-20261026/root-coordination/session-r1/final-product-input-review-r1.json)保原形成时2103项事实，不计算文件hash，不以本轮来源追改。

前版R16原102加两份授权直接旧测试共104必需路径＝A26／B29／C49，B4条件未启用；100主＝29新／71直接旧，没有新增主声明。R16修复与验收检查点已保存为`105c6faed3b1e9d5b75cbf584f8e84bfcadea744`；其已测EXE仍以R16真实构建来源为准。

历史R15特殊地形热作者及更早已验域保各版报告，[0.16.0](ACCEPTANCE-0.16.0.md)为R16前版。[停工交接](HANDOFF-2026-10-26-R16.md)只记录形成时现场；R16接续基线为[HEAD a75852e／启动10dirty](../tmp/r16-resume-20261026/root-coordination/session-r1/initial.json)，前版A-1起点为f50b238、实施与实际构建检查点为e7ad497；本批C-1起点5515efa、计划＋实现检查点ef07aec。

当前优先全面显示地形上的实际对象与效果，其次使整体视觉接近War3 1.27；细微差异可略，逐位／逐像素配对不作完成前置。R75只读单位／物品与R76明确Game骨0 WORLD政策均已限定通过；后继先审附件合同／范围，PREM、附件／可视事件、一般局部灯与type0对象影子仍未实现，不把E1—E3精细缺证作整体绘制前置。预置死亡外观按实际源核，不从Life0或三条LOSBlocker推出漏画，不升级完整死亡状态机；已有天气／雾／显式DNC不重列缺失。桥面承载／自动日时另域，完整覆盖与视觉未完成、KKWE未启动，地形编辑及验收继续HTTP／MCP。

## 阶段施工与提交节奏

下列为产品开发节奏，root／A／B／C称谓仅用于已明确启用或沿用的多人轮次；单代理按AGENTS承担所需职责，纯评审／独立授权的文档维护只做适用步骤。

1. 消费用户交付的原机证据与既有已封事实，核对V3当前源码、直接依赖与资源，列明缺证和受影响范围；不自行恢复原软件一手调研或造相关预检工具。
2. 落盘阶段计划，冻结来源、字段/运算、作者与运行态、跨 owner 接口、路径白名单和改动到验证映射，由根审定后整批实施。
3. owner 完成本批全部源码、合同、资源/宿主接线及适用语法/格式静态核；根审源并把计划与完整实现保存为第一提交，明确功能尚待集中验收，计划不单独提交。
4. 根集中执行直接相关CPU/race、必要GPU、HTTP/MCP新帧、保存审计与重开；收齐失败后由各owner完整修复、再集中直接复验。修复与验收完成后保存第二提交，不穿插无关全量套件。
5. 产品维护说明随相应实现／验收检查点提交；用户单独授权的纯文档维护可在适用静态核对后独立保存维护检查点，并记录更正及受影响清单。提交者核准暂存白名单、保既有无关改动，提交后核本任务应保存内容无遗漏；多人产品轮次由根串行Git，不push／tag、不改写历史或覆盖封存产物。此前已封存阶段保原形成时节奏。

R16及其后证据入账维护的检查点保留。A-1计划＋实现检查点e7ad497与修复＋验收检查点5515efa已保存，[0.17.1正式报告](ACCEPTANCE-0.17.1.md)保形成时有限证据。C-1计划＋实现检查点ef07aec、修复＋验收检查点e4e8dad已保存，[0.17.2有限兼容行为验收](ACCEPTANCE-0.17.2.md)实际结果保留；R19事实纠错与静态验收已保存为977dbb7；R21计划＋完整实现600e82a及修复＋限定验收9a7c919已保存；R24计划＋完整实现46a06e3和修复＋限定验收db53f16已分开保存。R25检查点进度见[唯一状态表](#当前状态)，不预填未来SHA、不恢复取消的预检。历史R14的分批72主与原关闭限制仍见[0.15报告](ACCEPTANCE-0.15.0.md)，不以当前来源追改。

## 所有权与跨层闭包

| owner | 完整职责 |
|---|---|
| A | 原生数学与纯核、editdoc 作者/历史/保存/派生计划、observe HTTP/MCP；受信规则和完整 before/after 的预提交检查 |
| B | 渲染资源、局部 Apply、调度/旧 flight/恢复、真实帧身份与必要 GPU 合同；构建及版本 PE 接线 |
| C | 冷资源及来源、能力清单、app 单一队列/桥接/生命周期、宿主、版本常量与现行文档 |
| 根 `/root` | 范围/接口裁定、源审、集中验收与串行 Git；不代写开发或维护文件 |

R25三个开发owner的GPT-6.1 Sol／max配置只适用于该轮；R26由A／B使用GPT-6.1 Sol／max、C使用GPT-6.1 Terra／max，均不派生代理。上表适用于明确启用或沿用的多人产品轮次；未启用时单代理承担所需职责，不默认派生代理，纯评审／文档维护按[AGENTS](../AGENTS.md#目标与分工)执行。每阶段仍需实际白名单，跨界实现归类型owner；历史交付来源不追改。文件漂移用Git与大小／mtime，禁止文件hash比较；产品运行Identity和协议摘要保原语义。

完整模块必须闭合“资源与有效输入 → 作者事务 → 全部直接派生 → 局部渲染 → 历史/恢复 → 写集/独立审计/冷开”。作者已提交后渲染失败保作者；缺少必需消费者时在提交前明确拒绝，不用静态替身或删效果冒模块完成。

## 尚未完成的路线

下列是当前缺口，不是对既有能力的重置；推进顺序依[唯一状态表](#当前状态)与[目标规则](../AGENTS.md#目标与分工)，各域内部仍按完整直接依赖核定，不机械沿用旧版本计划。

| 范围 | 当前边界与实施门 |
|---|---|
| 其余地形工具与组合 | R25限定528F30 case6的已冻组合、M热尾及Mode1正常空rules域，执行状态见[唯一状态表](#当前状态)；其余未覆盖分支按真实依赖另核。已有含Noise的五种高度工具、干陆层级、荒芜和旧坡道不重复列为未实现 |
| 未覆盖的水与地形组合 | 深浅水、普通cliff完整水尾、CliffID追加与首型激活已在0.15受支持域通过；其余组合、运行形变、Native未知heap域仍未完成。原盘保全不能补运行未知，不把18行Sha误作同时多类型要求 |
| 未覆盖的特殊组合 | category-C热作者的完整直接链已在[0.16](ACCEPTANCE-0.16.0.md)受支持域通过；未覆盖组合仍需按真实依赖另核。特殊尾不新增普通Angle/Scale/Z，方向由显式TargetTypeID表达 |
| 桥面与未闭空间操作 | 普通category-B walkable桥top另域；Center导入／非对齐映射已有。5F37A0仅special全表格偏移leaf，其完整父流程未知，不据此造地图平移API或补写HTTP验成；见[R22](R22-KKWE-DELIVERED-EVIDENCE.md) |
| 模型与完整场景 | 动态主网格、PRE2／RIBB、时钟／暖恢复及R74／R75已有；R76明确Game骨0 WORLD政策与作者／暖Save冷开限定通过。后继附件先审合同／范围；PREM、附件／可视事件、一般局部灯、type0影子及未覆盖factory仍分域。预置死亡按源核，三条YTlb是无Death的LOSBlocker，Life0不证漏画，不要求完整死亡状态机 |
| 环境与显示 | R71显式有序天气、R67／R68完整雾及R73显式小时／独立global的DNC两槽已验，非仍仅固定12h／FogNone。自动脚本／世界日时producer、一般局部灯、单位／物品type0及建筑影子、动态投影／显式bake、边界显示与运行形变另列实际范围 |
| 原生对照 | 既有静态协议已[入账](R17-EXISTING-EVIDENCE-INTAKE.md)，Game.dll D3D9／GL与KKWE D3D8按PE／factory分域。用户已交KKWE实际状态／同帧数据，后续只补[未覆盖项](NATIVE-EVIDENCE-REQUEST-R17.md)：资源绑定、完整顶点／索引、FX历史与lit区分样本等；现场FP/CRT/locale、零售逐帧1:1与配对性能仍未闭。现有GPU合同不是完整原生oracle，取消的原证工具不列当前施工 |

单位／物品只读显示已按R75完成限定闭环，不等于授权单位／物品编辑或整游戏UI／脚本模拟；真实图无地上item，实际item绘制由受控GPU另证。已有GUI保留，地形作者与验收走HTTP／MCP；取消的新GUI编辑要求不恢复。0.4 GUI动作内seek未验成按历史报告保留。

## 已验阶段与原件索引

| 版本 | 已验产品0.17.51（4fd30cd clean，见[0.17.51验收](ACCEPTANCE-0.17.51.md)）；本批合并完成后由根统一升0.17.52并构建，子轮次不改版本文件。新计划／维护提交不替换实际来源。 |
|---|---|---|
| [0.1.0](ACCEPTANCE-0.1.0.md) | 基础宿主、普通地形与静态模型检查点；保存/冷开限制按报告 | 形成时施工正文见 Git |
| [0.2.0](ACCEPTANCE-0.2.0.md) | R1 高度/对象事务、地表/环境、宿主与保存闭环 | 形成时施工正文见 Git |
| [0.3.0](ACCEPTANCE-0.3.0.md) | R2 普通纹理、四层贡献/footprint、固定 bshd 与保存 | 形成时施工正文见 Git |
| [0.4.0](ACCEPTANCE-0.4.0.md) | R3 经典动态主网格、材质/时钟/恢复；GUI seek 未验成 | [R3](R3-CLASSIC-MODEL-PLAN.md) |
| [0.5.0](ACCEPTANCE-0.5.0.md) | R4 模型快照与缓存 | [R4](R4-MODEL-SNAPSHOT-PLAN.md) |
| [0.6.0](ACCEPTANCE-0.6.0.md) | R5 普通水 | [R5](R5-WATER-PLAN.md) |
| [0.7.0](ACCEPTANCE-0.7.0.md) | R6 普通 cliff/ramp 预览与直接高度派生 | [R6](R6-CLIFF-RAMP-PLAN.md) |
| [0.8.0](ACCEPTANCE-0.8.0.md) | R7 现存荒芜显示和暖派生 | [R7](R7-BLIGHT-PLAN.md) |
| [0.9.0](ACCEPTANCE-0.9.0.md) | R8 干陆荒芜置清与共享随机事务 | [R8](R8-BLIGHT-BRUSH-PLAN.md) |
| [0.10.0](ACCEPTANCE-0.10.0.md) | R9 现存特殊地形与合法高度派生 | [R9](R9-SPECIAL-TERRAIN-PLAN.md) |
| [0.11.0](ACCEPTANCE-0.11.0.md) | R10 普通干陆五算子 HTTP/MCP 编辑闭环 | [R10](R10-CLIFF-EDITING-PLAN.md) |
| [0.12.0](ACCEPTANCE-0.12.0.md) | R11 坡道、材质、调度/恢复与保存冷开 | [R11](R11-RAMP-EDITING-PLAN.md)、[调度修复](R11-SCHEDULE-MEMORY-REPAIR.md)、[tag 修复](R11-MATERIAL-TAG-VISIBILITY-REPAIR.md) |
| [0.13.0](ACCEPTANCE-0.13.0.md) | R12 Noise受支持作者、全部直接局部派生、历史/恢复与保存冷开 | [R12](R12-NOISE-EDITING-PLAN.md) |
| [0.14.0](ACCEPTANCE-0.14.0.md) | R13真实岸浪、必要PRE2、水域高度/profile、历史/暖恢复与保存冷开 | [R13](R13-SHORE-PRE2-PLAN.md) |
| [0.15.0](ACCEPTANCE-0.15.0.md) | R14深浅水、普通cliff水尾、真实CliffID追加、首水、Native已证域与全部直接闭环 | [R14](R14-WATER-AUTHOR-PLAN.md) |
| [0.16.0](ACCEPTANCE-0.16.0.md) | R15真实category-C热作者、层清退、原序历史/直接Build、水岸浪PRE2及canonical尾保存冷开 | [R15](R15-SPECIAL-AUTHOR-PLAN.md) |
| [0.17.0](ACCEPTANCE-0.17.0.md) | R16普通CModel／通用shore RIBB、全层共同队列、作者／暖恢复、唯一Save与新PID冷开；原机1:1仍未闭 | [R16](R16-RIBB-PLAN.md) |
| [0.17.1](ACCEPTANCE-0.17.1.md) | R17 A-1地表tag选档与object／blend分组；直接8主CPU／race、120×64五点单copy、HTTP单stamp＋Undo两新帧，Save0 | [A-1](R17-A1-PLAN.md) |
| [0.17.2](ACCEPTANCE-0.17.2.md) | R18 C-1正向高度保暖WPM；分批CPU／首次race各29主45子，HTTP四图／两Save／新PID冷读；原生layer0等价未证 | [C-1](R18-C1-PLAN.md) |
| [0.17.3](ACCEPTANCE-0.17.3.md) | R210100同步维护／selector1反馈／low6／逐call键与预算；CPU28＋1归并及首次race各29主64子，HTTP一图／Save1／新PID冷读 | [R21](R21-NATIVE-PATHING-PLAN.md) |
| [0.17.4](ACCEPTANCE-0.17.4.md) | R24全作者history容量／End租约／actual H和宿主owner窗口；CPU11＋3＋1归并及首次race各15主63子，HTTP四新帧／Save0／PNG0／冷重开0 | [R24](R24-HISTORY-BUDGET-PLAN.md) |
| [0.17.5](ACCEPTANCE-0.17.5.md) | R25 case6组合笔刷／真实M／独立0008／Mode1空rules；CPU63旧＋8新并集71主253子、首次race71主253子，最终主10强帧／PNG1／Save1／独立审计／新PID冷开，累计PNG2／Save2含旧失败 | [R25](R25-COMPOSITE-BRUSH-PLAN.md) |
| [0.17.6](ACCEPTANCE-0.17.6.md) | R26普通及派生模型GEOS队列前缀；限定CPU／race、真实GPU与只读HTTP新帧／PNG | [R26](R26-NATIVE-MODEL-QUEUE-PLAN.md) |
| [0.17.7](ACCEPTANCE-0.17.7.md) | R27共享MDX的SNDS错误传播与普通profile／DNC失败分域；限定CPU／race、只读HTTP新帧／PNG，Save0／新PID冷开0 | [R27](R27-NATIVE-SNDS-PLAN.md) |
| [0.17.8](ACCEPTANCE-0.17.8.md) | R28共同target的D16请求、限定CPU／race、真实GPU控点及只读Open／同Doc恢复PNG；Save0／新PID保存副本冷开0 | [R28](R28-NATIVE-DEPTH-PLAN.md) |
| [0.17.9](ACCEPTANCE-0.17.9.md) | R29普通GEOS默认UV与entry矩阵、材质域和共同效果身份；限定CPU／race、真实GPU及作者／恢复／Save1／新PID冷开 | [R29](R29-NATIVE-UV-PLAN.md) |
| [0.17.10](ACCEPTANCE-0.17.10.md) | R30普通模型Game源版本资格、有序LITE报价与纯效果缓存；限定CPU／race、真实GPU及作者／恢复／Save1／新PID冷开 | [R30](R30-NATIVE-VERSION-PLAN.md) |
| [0.17.11](ACCEPTANCE-0.17.11.md) | R31普通GEOS Game外观量化与Legacy分域；限定CPU／race、真实GPU及作者／恢复／Save1／新PID冷开 | [R31](R31-NATIVE-APPEARANCE-PLAN.md) |
| [0.17.12](ACCEPTANCE-0.17.12.md) | R32 Game岸浪二进制请求分派、原声明拒绝槽及无RIBB派生时基窄修；限定CPU／race与真实岸格维护／恢复／保存冷开，无独立GPU新主 | [R32](R32-NATIVE-SHORE-PLAN.md) |
| [0.17.14](ACCEPTANCE-0.17.14.md) | R34 Game GEOA-alpha／KMTA全模式、宿主carry／preF／结果发布及暖冷恢复；限定CPU／race、324点GPU与公开维护／Save1／新PID冷开 | [R34](R34-NATIVE-SCALAR-PLAN.md) |
| [0.17.15](ACCEPTANCE-0.17.15.md) | R36 Game GEOA-alpha／KMTA local hint历史；限定CPU／race、162点GPU、真实自然loop与暖恢复／Save1／新PID同local目标冷seek | [R36](R36-LOCAL-SCALAR-CURSOR-PLAN.md) |
| [0.17.16](ACCEPTANCE-0.17.16.md) | R37 KGTR／KGSC算术与三链内部IEEE；限定CPU／race、405点GPU、主冷维护／保存功能门通过，封口清理未闭 | [R37](R37-GAME-NODE-ARITHMETIC-PLAN.md) |
| [0.17.17](ACCEPTANCE-0.17.17.md) | R38 Game KGRT完整旋转核、三链／proof与v2身份；限定CPU／race33主107子、405点GPU、主冷维护／Save审计与本轮精确清理 | [R38](R38-GAME-NODE-ROTATION-PLAN.md) |
| [0.17.18](ACCEPTANCE-0.17.18.md) | R39 Game普通GEOS完整排序键与M2身份；限定CPU／race26主52子、405点GPU、四态／暖恢复／Save1审计／新PID冷Save0与本轮精确清理 | [R39](R39-GAME-GEOS-SORT-KEY-PLAN.md) |
| [0.17.19](ACCEPTANCE-0.17.19.md) | R40 Game TXAN完整算术／可信IEEE UV／M3及真实层消费；限定CPU／race27主75子、486点GPU、公开维护／Save1与26成员审计／新PID冷Save0、首次失败更正与精确清理 | [R40](R40-GAME-TXAN-PLAN.md) |
| [0.17.20](ACCEPTANCE-0.17.20.md) | R41 Game PRE2 Visibility独立策略／PV1逻辑view与同raw物理共享；限定CPU／race31主65子、405点GPU、作者／暖恢复／Save1审计／同EXE新PID冷Save0、首次失败／宿主View修复与本轮精确清理 | [R41](R41-GAME-PRE2-VISIBILITY-PLAN.md) |
| [0.17.21](ACCEPTANCE-0.17.21.md) | R42独立KRVS／RV1与同raw共享、冷010双快照；CPU／race35主87子、243点GPU、作者／暖恢复／Save1审计／新PID冷Save0；三次新增夹具及HTTP前置适配失败按报告保留 | [R42](R42-GAME-RIBB-VISIBILITY-PLAN.md) |
| [0.17.22](ACCEPTANCE-0.17.22.md) | R43 Game KRHA／KRHB／KRAL独立域、上下沿／ARGB真实消费及普通／派生作者保存冷开 | [R43](R43-GAME-RIBB-SCALARS-PLAN.md) |
| [0.17.23](ACCEPTANCE-0.17.23.md) | R44独立KRTX／RT1与unitRect UV；CPU／race38主107子、162点GPU、Save1审计／同EXE新PID冷Save0，静态标签／新Node夹具及工具失败按报告保留 | [R44](R44-GAME-RIBB-KRTX-PLAN.md) |
| [0.17.24](ACCEPTANCE-0.17.24.md) | R45 Game RIBB KRTX原生8B；CPU两批按主归并25主97子、fresh race同范围、162点GPU、Save1审计／同EXE新PID冷Save0；本轮清理受自动审批拒绝而未闭 | [R45](R45-GAME-RIBB-NATIVE-WIRE-PLAN.md) |
| [0.17.32](ACCEPTANCE-0.17.32.md) | R58 PRE2绘制三原叶逐f32；首CPU／race各6主5子、18点单场GPU、作者／暖恢复／Save1审计／同EXE冷Save0，清理未闭 | [R58](R58-NATIVE-PRE2-DRAW-PLAN.md) |
| [0.17.33](ACCEPTANCE-0.17.33.md) | R59完整1A1040采样；首CPU／race各6主5子、18点GPU含9背景点、作者／暖恢复／Save1审计／同EXE冷Save0，构造两项另留、清理未闭 | [R59](R59-NATIVE-PRE2-STAGE-PLAN.md) |
| [0.17.34](ACCEPTANCE-0.17.34.md) | R60两段duration／inverse word9；首CPU／race各6主5子、18点GPU含9背景点、作者／暖恢复／Save1审计／同EXE冷Save0，RGB另留、清理未闭 | [R60](R60-NATIVE-PRE2-DURATION-PLAN.md) |
| [0.17.35](ACCEPTANCE-0.17.35.md) | R61完整Tail caller逐f32／raw DWORD选择；首CPU／race各3主3子、11点GPU及实际大坐标裁剪、作者／暖恢复／Save1审计／同EXE冷Save0，原CRT边界保留、清理未闭 | [R61](R61-NATIVE-PRE2-TAIL-PLAN.md) |
| [0.17.36](ACCEPTANCE-0.17.36.md) | R62 Game合法N≥4全12分量平均；CPU经R39夹具纠错整主归并31终态、fresh race31首过、双GEOS20点GPU、公开作者／暖恢复／Save审计／同EXE冷开，清理未闭 | [R62](R62-GAME-GROUP-AVERAGE-PLAN.md) |
| [0.17.37](ACCEPTANCE-0.17.37.md) | R63公共Gravity两入口／hint低word／共享preF及一次报价；CPU／race31终态与4点GPU首过，公开作者新帧／暖恢复／Save审计／同EXE冷开，Legacy0本属性改变、清理未闭 | [R63](R63-NATIVE-PRE2-GRAVITY-PLAN.md) |
| [0.17.38](ACCEPTANCE-0.17.38.md) | R64公共尺寸／全plane逐f32出生XY及非ModelSpace w1；CPU／race23首过、GPU函数4点首过而包装失败经只读收口／0重跑，公开作者／暖恢复／Save审计／同EXE冷开，清理未闭 | [R64](R64-NATIVE-PRE2-SIZE-PLAN.md) |
| [0.17.39](ACCEPTANCE-0.17.39.md) | R65公共Speed／Variation／Latitude与完整出生速度／w0／内部IEEE；CPU／race24终态及GPU整个入口4点均首过，公开作者／暖恢复／Save审计／同EXE冷开，局部math原语及原库精度边界明确、清理未闭 | [R65](R65-NATIVE-PRE2-VELOCITY-PLAN.md) |
| [0.17.40](ACCEPTANCE-0.17.40.md) | R66公共Rate／pool／Squirt与九RGB构造；CPU／race经夹具前置修订逐终态并集25、唯一GPU首次四点（2差异／2负控）、公开作者／暖恢复／Save审计／同EXE冷开，原失败／来源保留、清理未闭 | [R66](R66-NATIVE-PRE2-RATE-RGB-PLAN.md) |
| [0.17.41](ACCEPTANCE-0.17.41.md) | R67八片元家族TABLE／VERTEX雾与显示控制；CPU／race13首过、唯一GPU三copy／20检查首过，Fog CAS／no-op／原子拒绝、作者新帧／暖恢复／Save审计及同EXE冷回源None／Vertex，自动地图source未实现、清理未闭 | [R67](R67-NATIVE-FOG-EVALUATION-PLAN.md) |
| [0.17.42](ACCEPTANCE-0.17.42.md) | R68自动TerrainZFog逐键来源与初始Table；CPU／race按7＋R8＋R9最新并集9、原失败与两阶段夹具修订保留，实际source／暖覆盖／冷source三图、作者／Save独立审计／同EXE冷开首次通过；任意base冲突未证、清理未闭 | [R68](R68-NATIVE-TERRAIN-FOG-SOURCE-PLAN.md) |
| [0.17.43](ACCEPTANCE-0.17.43.md) | R69 Game N2／3全12字原生落点与v7完整身份；CPU／race34首过、GPU函数六点首过而r0后处理失败经只读原件收口／0重跑，真实作者／暖Save审计／同EXE冷开完成，清理未闭 | [R69](R69-NATIVE-SMALL-GROUP-PLAN.md) |
| [0.17.44](ACCEPTANCE-0.17.44.md) | R70 Game DNC动画六通道逐f32量化，旧KKWE入口保持；CPU／race11与GPU整个入口三点均首过／0修复，真实双槽Prepare／恢复／冷建及公开作者／暖Save审计／同EXE冷开完成，清理未闭 | [R70](R70-NATIVE-DNC-COLOR-PLAN.md) |
| [0.17.45](ACCEPTANCE-0.17.45.md) | R71完整Native天气视觉消费者；CPU／race按原通过项及定向复验各30有效终态、GPU修正遮挡控点后13／13，真实资源／天气／作者／暖Save审计／同EXE冷显式重放完成，原失败和来源保留、清理未闭 | [R71](R71-NATIVE-WEATHER-PLAN.md) |
| [0.17.46](ACCEPTANCE-0.17.46.md) | R72雾INI链／首索引及Game材质输入；CPU／race原9＋定向2各11有效终态、GPU整个入口首过5点、派生真实资源／作者／暖Save审计／同EXE冷开通过；test-only夹具修复与原失败保留，清理未闭 | [R72](R72-NATIVE-INPUT-CONSUMPTION-PLAN.md) |
| [0.17.47](ACCEPTANCE-0.17.47.md) | R73显式原生DNC日时／独立global／本帧Terrain及Unit；CPU／race原13＋定向4各最新13、原GPU三点、真实HTTP主26冷8事件／作者／暖Save审计／同EXE冷12h通过；工具及冷收据Open失败、修复和真实dirty构建来源保留，清理未闭 | [R73](R73-NATIVE-DNC-TIME-PLAN.md) |
| [0.17.48](ACCEPTANCE-0.17.48.md) | R74 Game普通父材质准入／MDL三词；CPU／race各16终态及GPU5点首过、两实际MDX改父字的HTTP主13冷6／作者新帧／暖Save审计／同EXE冷开通过；535a5e8 clean来源、无失败／重跑，HTTP源雾黑图不冒广泛视觉，清理未闭 | [R74](R74-MODEL-COVERAGE-PLAN.md) |
| [0.17.49](ACCEPTANCE-0.17.49.md) | R75单位／物品只读输入、三绑定／World／历史／暖Save冷建限定通过；分批CPU／race各保来源，受控GPU4点含item，真实主Save1／新PID冷Save0与1143成员审计通过。r7实际519eb7c＋三dirty，目录5331／unit Ready132不冒全绘制；失败原件、非原机配对及清理未闭保持 | [R75](R75-UNIT-ITEM-PREVIEW-PLAN.md) |
| [0.17.50](ACCEPTANCE-0.17.50.md) | R76明确Game骨0 WORLD政策、材质／FX及作者／历史／暖Save冷开限定通过；分批CPU／race保来源，Author最新四父各16，1147成员审计／六PNG根查看／严格Stop。产品55db clean，28仅test／docs复用r5；非原生factory／全像素／性能验收，清理0未闭 | [R76](R76-NOBONE-PREVIEW-PLAN.md) |
| [0.17.51](ACCEPTANCE-0.17.51.md) | R77真实附件child／grandchild、KATV显隐与逐级截断opacity、逐级身份／World及作者／暖恢复／Save审计／同EXE新PID冷开限定通过；产品4fd30cd clean，两处HTTP工具断言修于r1副本，单位父附件超出前8观察窗只由CPU与PNG承证，非原机逐像素 | [R77](R77-ATTACHMENT-PLAN.md) |

历史验收报告、已封阶段计划、历次失败、tmp原始回执和bin封存保持形成时原件；当前未收口阶段计划可维护合同与状态引用，不另立进度。旧入口全文可由Git追溯，不在现行正文继续嵌套。研究起点见[时点基线](RESEARCH-BASELINE-2026-10-22.md)，其旧“当前”语态不代表当前产品。
