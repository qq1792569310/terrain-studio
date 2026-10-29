# R55：PRE2共用运动核逐f32修复计划

目标版本0.17.30，基线`baf5283d6bef77cfa0a997ae330b15102011367c`、clean。本计划定义完整运动叶及直接消费闭包；授权、阶段和实际结果只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。计划与完整实现同一检查点保存，集中验收另记；[0.17.29报告](ACCEPTANCE-0.17.29.md)及旧gold／失败原件保持，完整War3视觉目标继续，KKWE后置。

## 1. 完整原核与直接差异

[A源审](../tmp/r55-native-pre2-motion-20261030/a/candidate-r0.md)基于已交`pre2-particle-step.json`完整19DDE0、19D9C0实际调用阶段，以及旧`pre2-native-oracle.py`真实执行19DDE0和`native-pre2-core.json`结果。旧oracle的RNG／libm stub未替换运动核；既交32个运动样本／4个完整步骤只证其有限输入与旧容差，不含本轮消去或内部IEEE金值。

当前`pre2_runtime.go:539–554`对有限XY延迟落f32，Z改写为半重力式；NodeGame已有非有限P／V时又走f64重排。两分支都不同于原共同SSE叶。根／A已接受完整正文和显式float／xmm落点，不因未另交逐条ASM增共同阻点；不外推原机FP／FTZ／DAZ／NaN payload或配对像素。

R55独立修完整运动核，不是R54七scalar有限子集。R52两叶与R54三类精确缺证沿[R17原账日期附记](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-30-r52r54续记仅追加五项具名缺叶)，不阻已闭的19DDE0，也不借本轮回填七参数已闭。

## 2. 唯一算术与输入／消费合同

下表f表示该步显式落f32，Vz0为进入函数时的旧Z速度；不融合乘加、不代数重排、不因有限输入换extended或f64：

| 写点 | 原运算 |
|---|---|
| Px／Py | `f(f(Vx*dt)+Px0)`、`f(f(Vy*dt)+Py0)`。 |
| Pz | 依序`vd=f(Vz0*dt)`、`gd=f(g*dt)`、`gdd=f(gd*dt)`、`half=f(gdd*.5)`、`dz=f(vd-half)`、`Pz1=f(dz+Pz0)`。 |
| Vz | `f(Vz0-f(g*dt))`；不改Vx／Vy／Age／Stage。 |

所有PRE2共用该叶，不保可选旧运动算法；共享p2叶不全局替换。原global／plain／mixed均进stepEmitter，保0x40／0x80、有限秒数／dt夹取、出生与原age／stage／TTL先后、free／live顺序、退休尾、RNG、pool／Squirt数量和first／preF，不新增domain／clock／struct／字段／公共API。

[B直接消费审计](../tmp/r55-native-pre2-motion-20261030/b/candidate-r0.md)确认opaque PRE2RenderSnapshot由正常系统冻结，外部读出的Emitter是复制值。运动可从合法有限P／V产生IEEE；renderer只对该可信P／V独立准入，保原Doc／源定义／实例代／完整stamp／绑定门。NodeWorld／SortCenter继续原Node域准入，Age有限及外部WORLD／相机／源／stage／索引门不放宽；shader沿现逐坏顶点clip，不承诺混合triangle整裁或原D3D像素等价。

## 3. 身份、冷链与成本

同进程不并存旧／新后端，不新建PRE2Motion域或升级CompilerABI、SourceKey、SystemDigest／draw／packet版本。typed定义、RuntimeSourceKey、SharedKey、canonical缓存与prototype不拆；现particle bits、pool及实际geometry自然进入现摘要／lease。暖恢复保同Doc旧根，失败重送不再积分／出生，旧flight仍持自身快照；新PID冷建，不造跨二进制运行pool迁移。

[C宿主／冷缓存结论](../tmp/r55-native-pre2-motion-20261030/c/candidate-r0.md)确认globalStep、plain与mixed已共用后端，scene冷cache只存编译资源；本轮C产品仅Version，不改host／API／clock／构造或R54 latitude。只替换每live固定次数算术，不加存储／遍历／wallet；原pool／runtime／snapshot与旧新flight峰值预算保持，不能以坐标变小减报价。

## 4. 精确白名单

根裁接口、源审、集中验收与串行Git；A／C为gpt-6.1-sol／max，B为gpt-6.1-terra／max，不派生。合计14跟踪路径（A2／B5／C7），实施授权与阶段只见当前表。

| owner | 路径 | 限定改动 |
|---|---|---|
| A | `internal/war3/mdx/pre2_runtime.go`；新`pre2_motion_r55_test.go` | 单一共同f32运动核；两新主六直接子，真实plain／mixed及阶段／生命周期，不改共享p2、spawn／rate／pool。 |
| B | `internal/render/pre2_frame.go`；新`pre2_motion_r55_test.go`、`pre2_motion_r55_gpu_test.go` | 可信P／V IEEE与WORLD／center原Node门分离，Age有限及强门保持；真实packet／旧flight及唯一小场GPU。 |
| B／构建 | `scripts/build.ps1`、`build/windows/version.rc` | .30版本／EXE／PE一致。 |
| C／产品 | `internal/app/types.go` | Version .29→.30，无其它host或scene产品变化。 |
| C／六维护文档 | 本计划、`CONSTRUCTION-PLAN.md`顶部、`INTERFACES.md`、`RENDER-BEHAVIOR.md`、`README.md`、`NATIVE-EVIDENCE-REQUEST-R17.md`仅日期追加 | 当前合同／入口与原账五项精确缺叶；D02／AGENTS、已封报告与旧gold不改。 |

## 5. 独立见证、短集与公开流程

主见证dt=.5／g8／Vz=2^27／Pz=−2^26，原逐f32目标Z为+0（00000000），旧extended重排为−1（bf800000），Vz均4d000000。辅XY见证dt=3dcccccd、V=4dc00000、P=cc19999a：速度积先f32再加P为+0，旧延迟舍入为−1。只固定本叶输出及IsNaN类别，不冻结原机payload。

真实资源采用已支持finite参数和有限World，经实际原型／Clone／发布出生形成前态，不手填private粒子冒公开通路。共同plain／mixed raw使用Life4／TimeMiddle.5、Squirt1、小EmissionRate mode0只0→1；静态Speed134217744、Gravity8、非ModelSpace、Latitude／Variation／Width／Length0，现四分之一旋转zz3f7fffff可给出生Vz2^27，World Z=−2^26。按各入口真实0x80抑制／global清40和目标正delta核tuple，不能直接从算式宣称已运行。GPU几何与CPU前态要分开独立冻结；若两份raw落二进制文件，只放`bin/0.17.30/verification/r55-input-r0/`等本版新槽，JSON审计／SourceBase64留本轮tmp，不在tmp/a/raw冻结MDX。

A新主：`TestR55PRE2NativeMotionCore/{finite_xy_and_gravity_cancellation,native_write_set_and_zero_delta,existing_ieee_operand_classes}`，`TestR55PRE2NativeMotionPublicationClosure/{plain_public_squirt_birth,mixed_public_squirt_birth,candidate_warm_and_frozen_tail}`。直接旧主仅`TestR13PRE2PublicationPostorderAndNativeGlobalSkip`、`TestR13PRE2PoolLIFOAliveSwapStrictStageAndTTL`、`TestR13PRE2RetiredLifetimeAndWarmCandidateIsolation`、`TestR13PRE2ModelSpaceAndSquirtZeroStageThroughPublicSystem`、`TestR16PRE2PublicationNodeAuthorityAndLegacyPath`及`TestR37GameNodeArithmeticAndConsumerClosure/fx_spawn_integrate_and_ribbon_ieee`；A合8主7直接子，不跑无关旧整套。[A精确设计](../tmp/r55-native-pre2-motion-20261030/a/design-r0.md)给唯一CPU独立表拟路径`a/cpu-expected-r0.json`及测试变量`R55_MOTION_EXPECTED`，两份合法plain／mixed raw、完整词及操作序列在首执行前冻结，不调用产品生成expected。

B新CPU为`TestR55PRE2MotionConsumersAndIdentity/{actual_birth_to_packet_plain_and_mixed,legacy_motion_ieee_and_input_separation,old_flight_warm_and_budget,failed_source_identity_and_atomicity}`。直接旧回归仅`TestR13PRE2FrameIdentityAndFailureAtomicity`、`TestR13PRE2FlightCopyOnWriteAndReceipt`、`TestR13PRE2BudgetAndGPUPrepareRetry`、`TestR13PRE2QuadNativeReference`；`TestR37GameNodeArithmeticConsumersAndIEEE/{ieee_snapshot_bounds_and_normal_are_not_author_inputs,pre2_ieee_depth_heap_quads_and_full_count,old_flight_failed_candidate_and_warm_rebind}`；`TestR41GamePRE2VisibilityConsumersAndIdentity/{pure_and_mixed_births_to_quads,snapshot_domain_and_atomic_rejection,warm_old_flight_and_packet_receipt}`。B CPU合7主10子，两包总15主17直接子／32终态；CPU／fresh race沿现集中runner，逐包逐模式一次编译，具名selection在首次执行前冻结，不扩大为R13／R37／R41整套。

唯一`TestR55PRE2MotionGPU`一主无子，512²、一scene／一copy／18控点：实际Camera.View取Eye(0,−64,64)、Target0、FOV=π/6、Near4／Far1024、Clear黑；平地War3 Z0为RGBA(20,180,30,255)，红纹理(220,20,30,255)，Head／Blend／Unshaded／Unfogged，白RGB／alpha255、三段scale均.5，深度LessOrEqual。native中心Z0投影(256,256)，边界250.7220829..261.2779171；旧Z−1整片低于地面、投影y258.1692375..268.6432435。x255..257／y252..254九点目标红、旧实现同点绿，x255..257／y262..264九点均绿仅作背景／遮挡控点。RGB容差1、A容差0；根独立复算上控边距1.777917px、最近深度差4.565011个D16单位，下控离native边1.222083px。保持原18点，(257,254)在同色两三角共边，按正常填充规则消费，不防御挪点。A／B在`a/gpu-expected-r0.json`一体冻结资源／quad／WORD／相机／点，禁止从got回填或增加第二GPU。

GPU复用现capture及小型observer闭包，先核实际tuple与同身份packet／fence／present／receipt。它是低层真实PRE2发布／真实Vulkan呈现，R41 plain helper直接给正delta而不经过Playback Speed；不冒宿主公开正倍率时钟已被该GPU证明，也不照搬mixed helper的speed0为此证据。公开控制链由本版实际HTTP另层承证。

新.30真实产品HTTP沿已验R53／R45六份HTTP及六份审计临时源，只适配.30与本轮槽；无新增A拟http-expected或HTTP资源容器，不生成新MPQ／框架，原冻结地图／expected保持。流程核公开live新帧、作者四态／暖恢复、Save1／独立审计及同EXE新PID冷开Save0。HTTP证公开接线及保存冷开，运动确值／目标几何由直接CPU／小场GPU承证，不冒原机配对图或全War3视觉已完成。

本轮tmp上限128MiB，共享cache除外，scratch／日志仅`tmp/r55-native-pre2-motion-20261030/`，buildwork／test.exe只用`bin/0.17.30/verification/`新槽。整批授权后owner仅继承根本轮显式off环境做必要格式／生产包build／受改测试一次gopls，实际Go cache／telemetry／work与各工具cache按各回执所录范围使用；不外推逐子进程全回读。功能／GPU／HTTP与Git由根集中，旧拒清目标不触碰／重试／绕过，不读或stat配置、不文件hash、不取原PE／IDA／原软件新证。

## 6. 实际验收入口与记录

实际执行使用[root集中入口](../tmp/r55-native-pre2-motion-20261030/root/run-related-r0.ps1)与[冻结selection](../tmp/r55-native-pre2-motion-20261030/root/selection-r0.json)，独立预期为[A CPU表](../tmp/r55-native-pre2-motion-20261030/a/cpu-expected-r0.json)及[A／B GPU表](../tmp/r55-native-pre2-motion-20261030/a/gpu-expected-r0.json)，[冻结回执](../tmp/r55-native-pre2-motion-20261030/a/oracle-freeze-r0.json)保事前来源。二进制输入仍只在本版bin新槽，旧HTTP输入／expected未改。

各次真实来源、两次夹具纠错、CPU／race／GPU及公开保存冷开结果与清理边界见[0.17.30限定验收报告](ACCEPTANCE-0.17.30.md)和[根收口原件](../tmp/r55-native-pre2-motion-20261030/root/root-closure-r0.json)；即时阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)，本计划不另复制进度。
