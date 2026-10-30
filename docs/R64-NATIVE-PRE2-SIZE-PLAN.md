# R64：公共PRE2 Width／Length与完整出生位置

目标0.17.38，基线`efc927f167b37babb0d01d342fa6f486a8083cad`、根交付clean；最近实际产品与限定证据仍为[0.17.37](ACCEPTANCE-0.17.37.md)／`def1932b80d00c5be868717c06c77fb099c134ea`，维护不替代构建来源。授权与阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)，本计划不自行授权产品或函数执行；完整War3视觉目标继续，KKWE后置。

## 1. 完整公共属性与出生位置

[根范围裁定](../tmp/r64-native-pre2-size-20261030/root/scope-decision-r0.json)、[已交后继事实](../tmp/native-render-next-20261030/a-pre2-parameters/next-after-r63-r0.md)、[A完整计划](../tmp/r64-native-pre2-size-20261030/a/plan-r0.md)、[B消费者草稿](../tmp/native-render-next-20261030/b-width-length/plan-draft-r0.md)和[C临时合同](../tmp/r64-native-pre2-size-20261030/c/plan-r0.md)闭合现plane kind1：Width `77EF70→77A940→19FA90`、Length `77EDD0→77A940→19FA30`均默认／输出+0，write时才按DWORD写参数。plain／mixed与Legacy0采用同一公共修正，不借Node／PV域选算法，不保仅有限小值或ModelSpace单支。

R63默认0私有壳仅改名`sampleParameter`供Gravity／Length／Width三caller共用，不留sampleGravity wrapper；Gravity规则与want保持。槽5／6分别沿低32hint：nil／compiled0不lookup／不setter，count0仅F0写+0且不seed，单键先left后F门，多键四mode总写；local F0重选／F1续态、global实际槽／不因F0重置、signed差／fallback／den0及现冷F1兼容不变。源finite保持，合法派生Width／Length IEEE不再由结果门拒绝。

**所有当前plane实例均用同一出生核，包括raw静态、nil轨与compiled0。** 原第2随机词给Length／Y，第3词给Width／X，六词及局部随机续态不变；`X=f32(f32(width*r3)*.5)`、`Y=f32(f32(length*r2)*.5)`、Z=0。ModelSpace直接存局部位置；非ModelSpace调用私有`p2spawnPosition(m ClassicMatrix48,p [3]float32) [3]float32`，按完整1AA660的w1叶每乘／每加f32，X先Y积＋X积，其余先X＋Y，再Z、最后wT，零乘项仍执行。只就近实现出生w1，不改已闭draw w0或其它4BA600 caller，不手填粒子／随机词或按轨存在选算序。

仅撤Position派生IEEE拒门：Game局部Position门移除，Legacy末端复合条件只去Position；Game局部Velocity、Legacy Velocity及原方向变换保持。Speed／Variation／Latitude／EmissionRate、构造静态值、共同运动／Age／stage／TTL、外部WORLD／Camera和source／代／token／lease门不扩，不把本项解释成Velocity IEEE通行证或七参数全闭。

## 2. 真实续态、身份与WorkSteps

槽5／6仅在本槽非nil／compiled>0、实际模型存在且node／visibility双bound时向现logical流纳各自低32hint；不以域值或m.published开关，prototype／冷unbound／nil／compiled0不加段，高word不影响入口／摘要。固定接在原Gravity段后，先`pre2-length-hint/1\x00`＋LE32(cache5)，再`pre2-width-hint/1\x00`＋LE32(cache6)；原Gravity段条件／tag／词保持，不新增全局digest版本。WarmClone沿现值复制和粒子／live／free深拷贝，native clone保prototype静态Width／Length及冷cache0，无新字段／State／布局／原型。

现单一`QuoteVisibilityWork`的上界为`Q_R63+128*(G5+G6)+8*(K5+K6)`，单位为**WorkSteps，非字节**；G／K逐实际compiled>0绑定计，重复指针不去重，static／nil／compiled0不加。PV／Gravity项、原溢出守卫／2^24 wallet保持；宿主在无Ribbon早返前每actual pose一次预付，mixed不在hook／spawn／renderer二付，不新增API／阈值或预算框架。

R63宿主共享VisibilityPreF／pre2VisibilityF、普通anchor／globalRevision、mixed opaque controller与派生时基保持；pending Legacy快返、Game prepared重封、候选丢弃／成功接纳、同Doc重绑／WarmClone／新Doc冷建仍沿已验路径。**本批不改宿主／clock／State，不为Version增加app CPU／race包或测试。** 直接后置失败仍可留未接纳候选内已有副作用，不造全面rollback。

物理DefinitionKey／RuntimeSourceKey／SharedKey／typed ABI／Node v6／NodePose／PV等source标签、scene冷suffix／canonical及原型保持；同进程不存在新旧出生后端并存或跨版本暖迁移。新参数／hint／Position bits自然进入现logical／snapshot／draw正文，旧flight持原冻结输入。参数／hint／F不入保存，无新writer或来源门。

## 3. 精确拟写集

根裁定、源审、集中验收与串行Git；A／C sol max、B terra max，不派生。整批范围**A7／B4／C6共17路径**，按[根整批批复](../tmp/r64-native-pre2-size-20261030/root/batch-approval-r0.json)及[次数澄清](../tmp/r64-native-pre2-size-20261030/root/batch-approval-addendum-r1.json)实施，即时阶段只见施工表：

| owner | 路径与范围 |
|---|---|
| A／7 | `internal/war3/mdx/pre2_sample.go`、`pre2_publication.go`、`pre2_snapshot.go`、`pre2_visibility.go`、`pre2_spawn.go`；新`pre2_size_r64_test.go`；旧`pre2_gravity_r63_test.go`仅实际两处helper调用改名，不改want。 |
| B／4 | 新`internal/render/pre2_size_r64_test.go`、`pre2_size_r64_gpu_test.go`；`scripts/build.ps1`、`build/windows/version.rc`仅.38版本资源。无renderer／shader产品变更。 |
| C／6 | `internal/app/types.go`仅Version .38；本计划、施工顶部、INTERFACES、RENDER-BEHAVIOR、README五合同。无sceneimport／宿主／新app测试。 |

旧R63测试实际两处分别位于r63GravityCheck与高word子；不为临时稿的“三处”数字补行或改want，“三caller”仍指三属性共壳，路径／预算不变，冻结tmp草稿保原。R63报告／已封计划、旧gold／expected、R17／D02／AGENTS及其它产品保持；未改Velocity与相邻参数缺叶不升Width／Length共同前置。

## 4. 固定CPU／fresh race

固定mdx／render**两包5组8主15直接子／23终态**，每模式每包集中compile一次：A新两整主与旧R13整主合一组，两个旧R63精确父／子各一组；B两组。GPU另1主，不合并成CPU24终态，不跑app包、整仓或旧大矩阵。

- A新`TestR64PRE2SizeParameters/{both_callers_default_f_and_static,independent_hint_and_effective_digest,single_work_quote_and_physical_identity}`及`TestR64PRE2SizeBirthPosition/{model_space_real_birth,world_space_real_birth,static_size_and_sse_store_points,generated_ieee_position_and_velocity_gate,warm_flight_retired_and_candidate_boundary}`。旧仅`TestR63PRE2GravitySampling/{caller_default_and_pref_write,four_modes_ratio_and_zero_den}`、`TestR63PRE2GravityLifecycleAndIdentity/{effective_hint_low_word_digest_and_snapshot,quote_formula_and_single_payment}`及整主`TestR13PRE2LocalRandomTableAndAllSixDraws`，共5主12子／17终态。
- B新`TestR64PRE2SizeConsumersAndIdentity/{finite_dual_space_packet_and_flight,ieee_positions_and_velocity_boundary}`；旧整主`TestR13PRE2FlightCopyOnWriteAndReceipt`及仅`TestR55PRE2MotionConsumersAndIdentity/actual_birth_to_packet_plain_and_mixed`，共3主3子／6终态。R55单子独立选择，继续只读`R55_MOTION_EXPECTED`原表10802B／UTC ticks639289052827628395，不改或复制旧want。

新A事前字面覆盖完整公共壳／独立hint／静态共同出生／逐f32与w1／Position IEEE、Velocity原拒门及候选／退休；B以真实两源到完整snapshot／quad／UV／WORD／绑定／push／packet和旧flight承消费。CPU模拟票据不冒GPU；不因NaN payload或零符号未证新增规范化／fallback或防御门。

## 5. 唯一GPU与公开保存冷开

唯一`TestR64PRE2SizeGPU`，512²、1scene／1copy／4点。两合法源继承R63真实正倍率／0／500／1000事件，plain Node0／PV0为ModelSpace Width local中点3，mixed NodeGame／PVGame为非ModelSpace Length实际GLBS slot1中点3；另一维及Gravity／Speed为0。原40／80门后各生1粒，pool9／cap16／slot8、Age∈[.5,1)、Stage0；每共同事件只一个实际pose号，StepSerial沿真实Step，等待只重封，不多Advance／出生。

正交俯视图沿B唯一草稿，plain／mixed World平移−2／+2且War3 Z1、Head scale.125；新位置红(319,285)／(156,254)，旧位置地表绿(319,337)／(99,254)，RGBtol1／A0。[根独立几何](../tmp/r64-native-pre2-size-20261030/root/geometry-review-r0.json)已核全部角点、四点新旧区分，最小外边距2.4999959px／对角线距1.1567227px；旧mixed三角面积仅约−64，绕序符号一致，不称精确−64。实际gpuScene为Center(-512,-512)的9×9平地、覆盖±512、z0、ambient1，粒子z1的深度差约64个D16单位。ModelSpace经现View×NodeWorld，非ModelSpace先完整w1再View；quarterturn／六词RNG／上下游矩阵均进事前独立表，不能反填源。根复核是静态推导，不是GPU功能通过。

唯一`b/gpu-expected-r0.json`由B写、A审、根首相关函数前绑定路径／bytes／UTC ticks；Policy=`r64-native-pre2-size-independent-r0`，三模式`TERRAIN_V3_R64_EXPECTED_PATH`。GPU另用`TERRAIN_V3_GPU_TEST=1`及`TERRAIN_V3_R64_GPU_OUTPUT_DIRECTORY`，产物`bin/0.17.38/verification/r64-gpu-r0/{pre2-size.png,pre2-size-receipt.json}`；同token来源／参数后继／quad／run／96B push、附件copy／fence／Present／receipt分别核，不从got回填表或挪点，不冒原机配对像素或GPU全量顶点读回。

[十二临时源准备](../tmp/r64-native-pre2-size-20261030/root/tool-source-preparation-r0.json)沿R63复制适配版本／round，原R45冻结地图／expected不变；[集中入口](../tmp/r64-native-pre2-size-20261030/root/run-related-r0.ps1)、[固定selection](../tmp/r64-native-pre2-size-20261030/root/selection-r0.json)与[原R55表绑定](../tmp/r64-native-pre2-size-20261030/root/r55-parent-freeze-r0.json)已落，[工具准备](../tmp/r64-native-pre2-size-20261030/root/tool-preparation-r0.json)记6PS Parse0／Python AST0、Go build／函数／GPU／HTTP均0，不冒功能通过。真实.38产品另承HTTP作者新帧／同Doc暖恢复／Save独立审计／同EXE新PID冷开，旧地图不冒动态Width／Length确值，无新MPQ或公开读面。

## 6. 环境与未验边界

[根环境](../tmp/r64-native-pre2-size-20261030/root/environment-r0/result.json)实际本轮telemetry off、Go1.26.0、TMP先备及.38新work，准备时包build／函数0；shell显式继承environment.json，工具／cache只按所录范围。静态按整批批复：A七Go同批必要gofmt一次、B两新Go同批gofmt一次及版本PS解析一次，不独立build／gopls或测试函数；C仅字面量／文档不Go／gofmt，最终产品构建覆盖Version与宿主类型。

tmp上限128MiB、共享cache除外；EXE／冻结资源／PNG／Save在bin/.38，test.exe／buildwork用verification新槽。R51旧拒清不重试／绕过；RGB／R47／R52／R54／环境灯桥原边界保持，不加新取证账、全CRT／FP或NaN payload共同前置。功能结果及实际实现／构建来源另记验收报告，不能由本合同推导；完整War3视觉未完成，KKWE未启动。

## 7. 实际入口与结果引用

- [0.17.38限定验收报告](ACCEPTANCE-0.17.38.md)与[根收口](../tmp/r64-native-pre2-size-20261030/root/closure-r0.json)记实际f5fc07b来源、分层结果及边界，当前阶段只见施工表。
- 实际执行用[run-related-r0](../tmp/r64-native-pre2-size-20261030/root/run-related-r0.ps1)／[selection](../tmp/r64-native-pre2-size-20261030/root/selection-r0.json)；[GPU-r0](../tmp/r64-native-pre2-size-20261030/root/gpu-r0/summary.json)保函数PASS及包装器文件名失败原件，[postprocess-r1](../tmp/r64-native-pre2-size-20261030/root/gpu-postprocess-r1/summary.json)只读原件与补齐后验守卫收口，无编译／函数／GPU重跑。修正两文件名的[runner-r1](../tmp/r64-native-pre2-size-20261030/root/run-related-r1.ps1)仅Parse0，未执行，不替代原执行入口。
- [实际构建](../tmp/r64-native-pre2-size-20261030/root/product-build-r0/build-result.json)、[HTTP manifest](../tmp/r64-native-pre2-size-20261030/root/http-frozen-manifest-r0.json)、[tmp快照](../tmp/r64-native-pre2-size-20261030/root/tmp-budget-r0.json)及[清理范围](../tmp/r64-native-pre2-size-20261030/root/cleanup-r0.json)保实际来源／未闭状态；CPU／race、主／冷HTTP、保存审计及Stop由报告直达，不改旧原件／want。
