# R65：公共PRE2 Speed／Variation／Latitude与完整出生速度

目标0.17.39，基线`07aeea6e3727f1e04ebe294bec9510114ca67009`、根交付clean；最近实际产品与限定证据仍为[0.17.38](ACCEPTANCE-0.17.38.md)／`f5fc07bf1d96fd3432b98dafef2066810619aed9`，维护不替代构建来源。授权与阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)，本计划不自行授权产品或函数执行；完整War3视觉目标继续，KKWE后置。

## 1. 三公共参数、构造与完整速度

依据[已审后继事实](../tmp/native-render-next-20261030/a-pre2-parameters/next-after-r64-r0.md)、[A完整计划](../tmp/r65-native-pre2-velocity-20261030/a/plan-r0.md)、[B消费者计划](../tmp/r65-native-pre2-velocity-20261030/b/plan-r0.md)及[C草案](../tmp/r65-native-pre2-velocity-20261030/c/plan-r0.md)，所有现plane、plain／mixed、静态／动画、两空间及Legacy0共用一个修正核，不借Node／PV开关保旧算术。Speed槽0／77F650→19F150、Variation槽1／77F730→19F170按DWORD直写；Latitude槽2／77ECE0→19FA50只在write时转换`F(F(degree*π32)/180)`，F为本步f32。

三槽沿现sampleParameter及独立write／低32hint，默认0／nil／compiled0／空窗／single／multi、local／global／真实preF与现兼容边界不改。Variation先于Speed各自条件setter，Latitude无写保runtime弧度，不再每pose把raw静态值重转。prototype静态Latitude也用同一两次F，native clone直接复制；原base Variation0.1仍被实际MDX源覆盖，不能冒静态缺省。负值／±0／subnormal与全部finite源保持资格，不abs／clamp；raw及必要键切线非finite仍拒，合法执行生成IEEE继续。

原六词顺序Age／Length／Width／latitude／longitude／speed保持。按精确f32随机数形成`a=F(r4*latitude)`、`b=F(r5*longitude)`，`S=F(F(F(r6*variation)+1)*speed)`；四三角返回分别先F，再依次`R=F(F(sin(a))*S)`、`Vz=F(F(cos(a))*S)`、`Vy=F(F(sin(b))*R)`、`Vx=F(F(cos(b))*R)`。不能合并store、改用SinCos组合API或因Speed0跳过三角／0乘Inf。ModelSpace直接存局部V，非ModelSpace复用现PRE2TransformDirection的完整1AA660 w0，零乘平移仍算；删除本速度路径的4BA／nodeTransformIEEE分流及Game局部／Legacy末端Velocity派生finite拒门，保R64位置及全部外部／身份门。

## 2. 明确的数学原语变化

**出生速度caller局部改用项目math.Sin／math.Cos：f32角无损提升f64，返回立即落f32，再进入上述原SSE顺序。** 当前spawn的p2sincos是扩展级数及FSIN／C2假设，并非原先已用Go math，不能把本批写成原语未变。原实际调用为`_libm_sse2_sin_precise@771FB6`／`cos_precise@77212E`；已交体闭合接口／提升／返回store／后续运算，没有证明最终原libm逐位返回或原FP环境。

按根裁定对所有输入使用上述项目原语，不复制CRT、不规范化payload，不加fallback、小角／finite旁路或双核。原两叶的大角／Inf／NaN返回位、FP／FTZ／DAZ／异常及NaN payload仍保未现场承证边界，不由未来CPU／GPU通过外推。全局p2sincos、p2zRotation及其余FSIN／rotation相关caller保持；不新增完整CRT或其它模块共同前置／平行取证账。

## 3. 现存续态、身份与WorkSteps

cache[0]/[1]/[2]分别服务Speed／Variation／Latitude，低32入口、count>0后规范低32输出，nil／compiled0不规范化，count0不seed。有效条件仍为实际模型存在、node／visibility双bound且本槽compiled>0，不按域值或m.published过滤；prototype／冷unbound／nil／compiled0不加段。原Gravity→Length→Width字节不动，之后顺序固定`pre2-speed-hint/1\x00`＋LE32(cache0)、`pre2-variation-hint/1\x00`＋LE32(cache1)、`pre2-latitude-hint/1\x00`＋LE32(cache2)，标识含实际NUL，高word不入身份。

现quote槽序自然扩为`[3,5,6,0,1,2]`，`Q_R65=Q_R64+128*(G0+G1+G2)+8*(K0+K1+K2)`，单位**WorkSteps，非字节**。G／K逐实际编译轨绑定计、不按pointer去重，不等运行模型bound／published才收费；static／nil／compiled0增0、空选窗仍付完整K。原PV／公共项／overflow／wallet保持，R63宿主每actual pose在无Ribbon早返前一次预付，mixed不在hook／spawn二付，不新造巨量count／Sizeof矩阵。

WarmClone保参数／三hint／RNG并深拷粒子目录，参数改变仅影响后续出生，不回改旧live；冷clone从新静态Latitude构造及冷hint开始，retired仍按有限Age／stage／TTL养尾释放。未接纳候选可留已有绑定／hint副作用，宿主丢弃候选保旧根，不加全面rollback。物理DefinitionKey／RuntimeSourceKey／SharedKey／typed ABI／Node v6／PV等标签、canonical／原型保持，无新API／域／字段／State／clock或旧算法暖迁移。参数／hint／F不进保存。

## 4. 精确拟写集与必要旧合同修正

根裁定、源审、集中验收及串行Git；A／C sol max、B terra max，不派生。整批**A8／B4／C6共18路径**按[根整批批复](../tmp/r65-native-pre2-velocity-20261030/root/batch-approval-r0.json)实施，即时阶段只见施工表：

| owner | 路径与范围 |
|---|---|
| A／8 | `internal/war3/mdx/pre2_sample.go`、`pre2_publication.go`、`pre2_runtime.go`仅p2latitude、`pre2_spawn.go`完整速度、`pre2_snapshot.go`、`pre2_visibility.go`；新`pre2_velocity_r65_test.go`；旧`pre2_size_r64_test.go`必要改名／语义修正。私有sampleParameter／p2latitude／spawn签名保持，不新增产品helper。 |
| B／4 | 新`internal/render/pre2_velocity_r65_test.go`、`pre2_velocity_r65_gpu_test.go`；`scripts/build.ps1`、`build/windows/version.rc`仅.39资源。无renderer／shader产品改动。 |
| C／6 | `internal/app/types.go`仅Version .39；本计划、施工顶部、INTERFACES、RENDER-BEHAVIOR、README五合同。无宿主／clock／State／scene cache或app测试改动。 |

旧R64的Speed2／Variation M是合法源，本轮必须将Velocity拒绝断言正面改为成功出生IEEE，子名`generated_ieee_position_and_velocity_gate`改为`generated_ieee_position_and_velocity`；原输入／事件／两Node域及其它尺寸want保持，不能宣称所有旧want不变。原R64报告／已封计划／外部expected及旧gold保形成时，不回填历史。原R13六词主有限字面3fd5edbc不改；R17／D02／AGENTS与其它产品冻结。

私有`sampleParameter(t *classicTrack,time ClassicTime,preF bool,cache *int) (float32,bool)`、`p2latitude(value float32) float32`及`(*pre2Emitter).spawn(seconds float32) (PRE2Particle,error)`签名保持；现w0只调用不修改，无新增产品helper／wrapper。

## 5. 固定CPU／fresh race

固定mdx／render**两包5组8主16直接子／24终态**，每模式每包集中compile一次；A新两整主＋旧R13整主一组、旧R64 Birth三子一组、旧R64 Parameters单子一组，B两组。GPU另1主，不并作CPU25终态，不为Version增加app包或普通回归矩阵。

- A新`TestR65PRE2VelocityParameters/{three_callers_default_f_and_constructor,four_modes_and_latitude_conversion,independent_hints_globals_and_effective_digest,quote_formula_and_single_payment}`及`TestR65PRE2VelocityBirth/{static_store_points_and_six_words,real_birth_spaces_and_w0,generated_ieee_and_source_boundaries,warm_live_retired_and_candidate_boundary}`。旧仅`TestR64PRE2SizeBirthPosition/{model_space_real_birth,world_space_real_birth,generated_ieee_position_and_velocity}`、`TestR64PRE2SizeParameters/single_work_quote_and_physical_identity`及整主`TestR13PRE2LocalRandomTableAndAllSixDraws`，共5主12子／17终态。
- B新`TestR65PRE2VelocityConsumersAndIdentity/{finite_dual_space_packet_and_flight,ieee_velocity_source_boundary}`；旧仅`TestR64PRE2SizeConsumersAndIdentity/finite_dual_space_packet_and_flight`及`TestR55PRE2MotionConsumersAndIdentity/actual_birth_to_packet_plain_and_mixed`，共3主4子／7终态。前两主精确子可合组，R55单子独立组，不宽跑旧IEEE或其它子。

B新表事前独立，A用原调用／项目原语字面，不从got回填；旧R55以`R55_MOTION_EXPECTED`只读原10802B／ticks639289052827628395，旧R64以`TERRAIN_V3_R64_EXPECTED_PATH`只读原9120B／ticks639289195229337442，各自原路径不复制。非零Latitude／构造／全类别由A CPU承证，B只补真实Velocity／Position IEEE到snapshot／完整quad／UV／WORD／run／push／packet与旧flight，不为非有限图元另造GPU gold。

## 6. 唯一GPU与公开闭环

唯一`TestR65PRE2VelocityGPU`，512²、1scene／1copy／4点。合法同事件两源分别为ModelSpace Speed local中点3、非ModelSpace Variation实际slot1中点3；LineEmitter／Latitude0使这组有限GPU三角实参为数值0／返回0或1，不冒非零Latitude或原libm全值域像素覆盖。真实0／500／1000、delta0／.5／.5与40／80清门后各生1粒，pool9／cap16／slot8、Age∈[.5,1)、Stage0；同事件一个实际pose号、Step随真Step，等待只重封不重复出生。

plain新局部Vz3／Pz1.5，旧8／4；mixed新w0后Vz=`bfe8bd71`、world Pz=`40e2e852`，旧`c0d07e4b`／`4097c0da`。World为War3 X±4／Z8、Head scale.25，直接Renderer侧视正交／黑底；红(191,102)／(319,141)，旧位置黑(191,62)／(319,178)，RGBtol1／A0。[根独立几何](../tmp/r65-native-pre2-velocity-20261030/root/geometry-review-r0.json)已核全部新旧quad／w0／运动与四点区分，最小外边距2.3766632px／对角距1.0933634px，地面侧视退化y256、原绕序可见；静态复算不是GPU运行或原机像素金图。

唯一`b/gpu-expected-r0.json`由B写、A审、根首相关函数前绑定路径／bytes／UTC ticks；Policy=`r65-native-pre2-velocity-independent-r0`，三模式`TERRAIN_V3_R65_EXPECTED_PATH`。GPU另用`TERRAIN_V3_GPU_TEST=1`及`TERRAIN_V3_R65_GPU_OUTPUT_DIRECTORY`，产物`bin/0.17.39/verification/r65-gpu-r0/{pre2-velocity.png,pre2-velocity-receipt.json}`；实际同token附件／copy／fence／Present／receipt另验。原始粒子位型只核同token packet正文，不冒GPU全量顶点读回，CPU模拟完成与实际GPU分层。

[十二工具源复制](../tmp/r65-native-pre2-velocity-20261030/root/tool-source-preparation-r0.json)后，[集中入口](../tmp/r65-native-pre2-velocity-20261030/root/run-related-r0.ps1)已从R64修正r1适配pre2-velocity两个产物名与[固定selection](../tmp/r65-native-pre2-velocity-20261030/root/selection-r0.json)；原[R55](../tmp/r65-native-pre2-velocity-20261030/root/r55-parent-freeze-r0.json)／[R64](../tmp/r65-native-pre2-velocity-20261030/root/r64-parent-freeze-r0.json)两表各自环境只读绑定，不复制。[工具准备](../tmp/r65-native-pre2-velocity-20261030/root/tool-preparation-r0.json)记6PS Parse0／Python AST0、build／函数／GPU／HTTP均0，不冒runner功能通过。真实.39产品另承HTTP作者新帧／同Doc暖恢复／Save审计／同EXE新PID冷开，旧地图不证本次动态速度确值，无新MPQ、writer或公开读面。

## 7. 环境与未验边界

[根环境](../tmp/r65-native-pre2-velocity-20261030/root/environment-r0/result.json)实际Go1.26.0／本轮off／.39新work及TMP先备，准备时包build／函数0；shell显式继承environment.json，工具／cache按所录范围，不重复发现或外推全观测。静态按整批批复：A八Go同批gofmt一次，B两新Go同批gofmt一次／版本PS解析一次，不独立build／gopls／函数；C仅Version字面量／合同，无Go／gofmt，产品构建覆盖其类型。

tmp上限128MiB共享cache除外，EXE／冻结资源／PNG／Save在bin/.39、test.exe／buildwork用verification新槽；R51旧拒清不重试／绕过。Rate／pool等具名原缺叶、RGB／R47／R52／R54／环境灯桥边界保持，不另立台账或升全CRT共同前置。功能／构建来源以后按真实回执记录，不由合同推导；完整War3视觉未完成，KKWE未启动。

## 8. 实际验收原件（2026-10-30）

实际来源、分层结果与未验边界见[0.17.39限定验收](ACCEPTANCE-0.17.39.md)及[根收口](../tmp/r65-native-pre2-velocity-20261030/root/closure-r0.json)；本计划保形成时合同，后置维护不替代构建来源或回填旧报告。

执行入口为[run-related-r0](../tmp/r65-native-pre2-velocity-20261030/root/run-related-r0.ps1)／[selection-r0](../tmp/r65-native-pre2-velocity-20261030/root/selection-r0.json)，原始结果为[CPU](../tmp/r65-native-pre2-velocity-20261030/root/cpu-r0/summary.json)、[fresh race](../tmp/r65-native-pre2-velocity-20261030/root/race-r0/summary.json)、[唯一GPU](../tmp/r65-native-pre2-velocity-20261030/root/gpu-r0/summary.json)及[产品构建](../tmp/r65-native-pre2-velocity-20261030/root/product-build-r0/build-result.json)；公开流程／保存冷开原件及清理边界由验收报告统一引用，不在本计划复制进度。
