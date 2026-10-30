# R63：公共PRE2 Gravity采样与真实续态

目标0.17.37，基线`d565db53dc88c77698237bdaed5af3e1257df181`、根交付clean；最近实际产品及限定验收仍为[0.17.36](ACCEPTANCE-0.17.36.md)／7f9b3e4，维护不替代构建来源。授权与阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。本计划覆盖公共Gravity完整采样及直接生命周期，完整War3视觉目标继续，KKWE后置。

## 1. 公共属性与原生分支

依据[已审候选](../tmp/native-render-next-20261030/a-pre2-parameters/candidate-r0.md)、[A计划](../tmp/r63-native-pre2-gravity-20261030/a/plan-r0.md)、[B最终方案](../tmp/r63-native-pre2-gravity-20261030/b/plan-r0.md)及[C宿主草案](../tmp/r63-native-pre2-gravity-20261030/c/plan-draft-r0.md)，闭合`77EC10→77F500→77A940→19EE50`：caller默认／输出+0，仅write时原样写Gravity DWORD。plain／mixed、CompilePRE2／CompilePRE2Game及Legacy0采用同一修正；**Legacy0的Gravity数值、F及续态正面改变**，不借Node／PV域选择，也不宣称Legacy兼容不变。

两入口就近共用私有`sampleGravity(t *classicTrack, time ClassicTime, preF bool, cache *int) (float32,bool)`。nil／compiled0不lookup、不规范化hint或setter，保真实构造／前值；count0仅F0写+0、不seed；count1先接纳left，F0按DWORD复制、F1不setter；多键总写。local F0从window.First、F1续原left；global不因F0重置，mixed只取opaque token的实际GLBS槽。保raw序／重复帧、signed差、保存delta后fallback、一次补span、right回绕及den0左值复制；ratio先各转f32再除，四mode沿已有逐f32值叶，不clamp或重排。现冷F1／跨窗和plain SEQ=-1的V3兼容分支保持，不冒原生冷cursor已证。

原键值／切线finite源门保持，仅移除Gravity合法派生结果的finite拒绝；±Inf／NaN继续进入既有运动／live／retired／TTL和可信snapshot消费。另六参数、R55运动、R56步次、出生／pool／libm及已闭绘制不改，R54原缺叶不升为本项共同前置。

## 2. 现存状态、宿主与单次报价

只复用cache[3]：lookup入口取`uint32(cache[3])`，count>0后存规范低32，nil／compiled0／count0不改hint。现logical字流仅对槽3非nil且compiled>0、实际模型存在并已有nodeDomainBound／visibilityDomainBound的emitter追加`pre2-gravity-hint/1\x00`和LE32低word，不按域值或m.published筛选。prototype／未绑定冷clone／nil／compiled0不增段；机器int高word和其它六hint不入本段。不新增digest版本、物理DefinitionKey／RuntimeSourceKey／Node v6／NodePose／PV等标签、SharedKey／ABI、typed布局或原型。

WarmClone沿现完整emitter值复制及particles／live／free深拷贝保参数／hint／RNG；新CloneInstance仍从prototype静态参数及冷cache开始。同Doc宿主重绑保原document、实例与时钟，新Doc／generation冷建；不暖迁移旧算法或消耗额外构造RNG。直接Publish后置失败可留未接纳候选的已有绑定／hint副作用，不新增全面rollback；宿主只在完整事件成功后接纳候选，失败保旧根，逻辑接纳后renderer失败保bundle重送。

C仅把`effect_frame.go`三个现门推广到所有实际PRE2：普通无Ribbon的anchor／ribbonGlobalRevision清F及成功存锚不再限PVGame，`publishEffectModel`成功后无条件置现pre2VisibilityF。继续传现`PRE2PublishInput.VisibilityPreF`，其含义为实际PRE2共享preF；派生plain沿真实冷建／成功续F与原时基，mixed仅controller preF，不造GravityF、接口、State或clock。纯Legacy0 pending沿原bundle快返；Game prepared重封只换attempt，不采样／推进hint。不能把Legacy GEOS误作hasPreparedModels或为测试伪造GameScalar域。

现唯一`QuoteVisibilityWork(domain)`保PV项`Game:128*(1+E)+8*K7／Legacy:0`，加公共`128*G+8*K3`。G／K3逐实际compiled>0槽3绑定计，重复指针逐绑定算，nil／compiled0加0；一份两键Gravity为144，无Gravity旧R41的272／416／Legacy0不变。`planRibbonFrame`在无Ribbon早返前每个actual pose仅付一次，mixed也在此付；不改QuoteUpdate或在hook／renderer二付。原溢出守卫及2^24 wallet保持，不新造超量／重复Sizeof检验，已选旧R41 layout子承原合同。

## 3. 精确拟写集

根裁定、源审、集中验收及串行Git；A／C sol max、B terra max，不派生。完整写集**A5／B4／C8共17路径**，按[根整批批复](../tmp/r63-native-pre2-gravity-20261030/root/batch-approval-r0.json)实施；即时授权与阶段只见施工表：

| owner | 路径与范围 |
|---|---|
| A／5 | `internal/war3/mdx/pre2_sample.go`、`pre2_publication.go`、`pre2_snapshot.go`、`pre2_visibility.go`；新`pre2_gravity_r63_test.go`。仅公共槽3／有效logical段／现quote，旧测试不改。 |
| B／4 | 新`internal/render/pre2_gravity_r63_test.go`、`pre2_gravity_r63_gpu_test.go`；`scripts/build.ps1`、`build/windows/version.rc`仅.37资源号。无renderer／shader产品改动。 |
| C／8 | `internal/app/effect_frame.go`上述三门；`types.go`仅Version .37；新`pre2_gravity_r63_test.go`；本计划、施工顶部、INTERFACES、RENDER-BEHAVIOR、README五合同。 |

不改D02／AGENTS／R17、旧报告／gold／expected；旧R41的独立KP2V域保留，当前合同只更正公共Gravity、共享preF及相应quote／logical段，不扩另六参数或作者保存写集。

## 4. 固定CPU／fresh race

固定**3包6执行组10主21直接子／31终态**。A新两整主与旧R13整主合一组，R41／R55各一组；B两组、C一组。每模式每包集中compile一次，按精确父／子选择避免宽跑R41／R55；新A／C断言为事前字面，B用唯一独立表，不增加验证框架。

- A新`TestR63PRE2GravitySampling/{caller_default_and_pref_write,four_modes_ratio_and_zero_den,local_history_reset_fallback_and_compat,global_actual_slot_and_history,source_finite_and_generated_ieee,entry_domains_remain_independent}`；新`TestR63PRE2GravityLifecycleAndIdentity/{plain_finite_and_ieee_live,mixed_finite_and_ieee_live,warm_clone_cold_instance_and_continuation,effective_hint_low_word_digest_and_snapshot,candidate_lease_and_failure_boundaries,quote_formula_and_single_payment}`。旧整主`TestR13PRE2TracksTRSPivotAndCurrentDrawWorld`，仅`TestR41GamePRE2VisibilityExecutionAndClosure/{single_key_written_every_pose_plain_and_opaque,actual_layout_quotes_and_linear_work}`及`TestR55PRE2NativeMotionPublicationClosure/{plain_public_squirt_birth,mixed_public_squirt_birth}`。共5主16子／21终态；最后新子按根收窄名，不沿临时稿旧名增预算。
- B新`TestR63PRE2GravityConsumersAndIdentity/{published_gravity_to_packet,warm_flight_and_retired_tail}`；旧整主`TestR13PRE2FlightCopyOnWriteAndReceipt`及仅`TestR55PRE2MotionConsumersAndIdentity/actual_birth_to_packet_plain_and_mixed`，共3主3子／6终态。R55单子独立选择，不运行同主其它子。
- C新`TestR63HostPRE2GravityLifecycle/{legacy_plain_anchor_and_global_f,abort_retry_warm_and_cold}`及旧整主`TestR13EffectsIntegerClockPauseWarmAndFrozenInput`，共2主2子／4终态。复用r13 prepared／r36 owner与真实控制／publish：核Legacy0公共quote144、冷F／成功续F、seek／global代、未接纳候选丢弃、已接纳bundle快返、同Doc暖保与新Doc冷建。snapshot不公开Gravity／hint，C不新增getter，也不冒此Legacy用例执行了Game prepared重封。

两包选中旧R55只读绑定原`R55_MOTION_EXPECTED`及`tmp/r55-native-pre2-motion-20261030/a/cpu-expected-r0.json`，根沿原cpu-r1回执固定10802B／UTC ticks639289052827628395，不复制／改旧表。原R41无Gravity报价／布局断言保持。新内生IEEE核类别和实际live，不放宽源／外部World／Camera／Age／lease门。

## 5. 真实消费者、唯一GPU与公开闭环

B同事件双实例：plain Node0／PV0取local Gravity，mixed NodeGame／PVGame经零发射透明Ribbon真实controller／opaque hook取GLBS slot1，不手造token／flags。frame0／500／1000、delta0／.5／.5，rate0／0／2、life4、density1；先Held／Active并实际Step清40／80，再各出生1粒。pool9／cap16／slot8，Age∈[.5,1)、Stage0；中点Gravity3得局部Pz=−.375／Vz=−1.5，旧8得−1／−4。mixed周期1200／3000、初global3000、正倍率推进500／500至slot0=400／slot1=1000／Preview4000；此例不单独证明Preview差分，A的回绕见证另承证。同一共同发布事件只取一个实际PosePublishSerial，StepSerial只随真实System.Step成功递增；等待只重封，不再推进／出生。

真实snapshot到完整quad／UV／WORD／纹理／run／push／packet与旧flight由B承证；WarmClone后真实清40及Step／Retire保旧根，退休尾从当前draw目录移除。renderer／shader不重采Gravity，既有opaque运动IEEE路径直接消费。

另唯一`TestR63PRE2GravityGPU`，512²、1scene／1copy／4点，直接Renderer正交视图、黑底、1×1红纹理、两World X=−2／+2、scale.125。四点为红(191,267)／(319,267)、黑(191,287)／(319,287)，RGBtol1／A0，全部区别旧算法。[根独立几何](../tmp/r63-native-pre2-gravity-20261030/root/geometry-review-r0.json)已按f32／半平面复算quarterturn `3f7fffff`、新上下角Y `be7ffffe/beffffff`及旧`bf5fffff/bf900000`，仅事前推导，不是实际GPU。输入原始粒子位型只核同token packet正文，不冒GPU全顶点读回、原机配对图或新Host相机资格。

唯一`b/gpu-expected-r0.json`由B事前独立写、A审、根在CPU／race／GPU首相关函数前绑定同一路径／bytes／UTC ticks；Policy=`r63-native-pre2-gravity-independent-r0`，三模式`TERRAIN_V3_R63_EXPECTED_PATH`。GPU另用`TERRAIN_V3_GPU_TEST=1`及`TERRAIN_V3_R63_GPU_OUTPUT_DIRECTORY`；产物`bin/0.17.37/verification/r63-gpu-r0/{pre2-gravity.png,pre2-gravity-receipt.json}`，checked4，同token／摘要／附件copy／fence／Present／receipt真实匹配，不从got回填表。

根沿R62／R45复用十二HTTP／Save审计临时源与原冻结地图／expected，仅适配版本／轮次；[工具准备](../tmp/r63-native-pre2-gravity-20261030/root/tool-preparation-r0.json)记6PS解析0／Python AST0，[固定selection](../tmp/r63-native-pre2-gravity-20261030/root/selection-r0.json)为三包六组31终态及另1主4点，集中runner随原工具复用；准备时函数／包build0，不冒产品通过。真实.37产品另承作者四态及新帧、同Doc暖恢复、Save1独立审计、同EXE新PID冷Save0和严格Stop。旧地图不冒本项动态Gravity确值；参数／hint／F不入地图，无新MPQ、writer或公开读面。

## 6. 环境与未执行边界

[根环境回执](../tmp/r63-native-pre2-gravity-20261030/root/environment-r0/result.json)记录实际Go1.26.0、本轮telemetry off、先备TMP及.37新work，准备时包build／函数0。实施shell显式继承environment.json；owner仅必要受改Go同批格式、B版本PS解析，不独立生产build／gopls／测试函数，根集中三包compile覆盖最终类型；授权与静态上限见唯一当前表及整批批复，不外推cache全观测。

tmp上限128MiB、共享cache除外；二进制／冻结资源／PNG／Save在bin/.37，test.exe／buildwork用verification新槽。R51旧拒清不重试／绕过。原RGB／R47／R52／R54／环境灯桥边界保持，不增加共同FP／NaN payload前置或新取证账。本合同不代表产品、CPU／race／GPU或保存冷开已经验收。

## 7. 实际入口与结果引用

- [0.17.37限定验收报告](ACCEPTANCE-0.17.37.md)与[根收口](../tmp/r63-native-pre2-gravity-20261030/root/closure-r0.json)记实际def1932来源、首轮分层结果及边界，当前阶段只见施工表。
- [集中入口](../tmp/r63-native-pre2-gravity-20261030/root/run-related-r0.ps1)／[selection](../tmp/r63-native-pre2-gravity-20261030/root/selection-r0.json)、[唯一独立表](../tmp/r63-native-pre2-gravity-20261030/b/gpu-expected-r0.json)／[GPU冻结](../tmp/r63-native-pre2-gravity-20261030/root/gpu-oracle-freeze-r0.json)保实际选择与事前依据；CPU／race／GPU原始summary由报告直达，不从事前几何推导通过。
- [实际构建](../tmp/r63-native-pre2-gravity-20261030/root/product-build-r0/build-result.json)、[HTTP manifest](../tmp/r63-native-pre2-gravity-20261030/root/http-frozen-manifest-r0.json)与报告中的主／冷流程、保存审计及Stop各保来源。统计更正沿[tmp-r1](../tmp/r63-native-pre2-gravity-20261030/root/tmp-budget-r1.json)与[cleanup-r1](../tmp/r63-native-pre2-gravity-20261030/root/cleanup-r1.json)，不覆盖r0或冒已清理。
