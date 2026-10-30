# R66：公共PRE2 EmissionRate与构造RGB

目标0.17.40，基线`4c5dc6624971205d1ed6d2019ef76caeba369bce`、根交付clean；实际产品仍[0.17.39](ACCEPTANCE-0.17.39.md)／`cff663a9c0344fcbd45634663f88ae7e437f7a4e`，维护不替代构建来源。完整合同按[根整批批复](../tmp/r66-native-pre2-rate-rgb-20261030/root/batch-approval-r0.json)及[实施前静态补授](../tmp/r66-native-pre2-rate-rgb-20261030/root/batch-approval-addendum-r1.json)批准20路径实施；即时阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)，完整实现后根统一源审保存再集中验收，计划不单独提交。完整War3视觉目标继续，KKWE未启动。

## 1. 新交付与完整模块

[接收记录](../tmp/r66-native-pre2-rate-rgb-20261030/root/received-facts-r0.json)冻结研究`d65a432cf21df4b0b5b83968a225e29c4232a263`的[328 Rate](../tmp/r66-native-pre2-rate-rgb-20261030/root/received-r0/328-R65-PRE2-Rate与burst资格.md)及[329 RGB](../tmp/r66-native-pre2-rate-rgb-20261030/root/received-r0/329-R65-PRE2构造RGB九site.md)。328内标题仍为326，按准确路径识别；新交付结束相应具体缺叶的等待，不等于产品已实现或功能通过。

依据[A最终计划](../tmp/r66-native-pre2-rate-rgb-20261030/a/plan-r0.md)与[B冻结计划](../tmp/r66-native-pre2-rate-rgb-20261030/b/plan-r0.md)，本轮完整修公共EmissionRate的plain／mixed采样、真实F／hint、setter与pool／Squirt／连续消费，以及九处构造RGB至已闭stage／snapshot／draw。Legacy0同样改变，不借Node／PV域保旧数学，不特判有限小值或单一Hermite样本。原六公共参数、出生位置／速度、运动／Age／TTL／stage采样／绘制与shader不扩。

## 2. Rate原caller、数量与消费

槽4沿现sampleParameter默认0壳、独立write／低32hint与真实local／各GLBS相位，本体／私有签名不改。nil／compiled0不lookup／setter／raw fallback，F1空窗／single无写保已经构造或已写runtime值，不读旧值或置新burst；多键／四mode及兼容边界沿原壳。静态有限负值／−0构造归+0、正值保原，有13E213／13E21E／13E220／13E22B→19EF00／19EF08正证；无轨静态Squirt正Rate不另造burst。

**实际write且新采样值>0才调用19D7D0读取旧+A8；旧值为±0且compiled+1A4的Squirt资格非零时才置pending20。** 归零／NaN不新置20，也不清已有pending。+1A4的raw Squirt→compiled字段桥与+AC寿命源已闭，不能称未完成计数或再索新共同前置。328§2末“新rate==0触发burst”总结错误，不作为实施／expected。

77F408／77F460的COMISS＋JBE使NaN或非正值（含−Inf／±0）走+0写入，正值含+Inf保原；实际no-write须保原参数和该次副作用边界，不能因temp默认值伪造setter。pool目标为`F(F(rate*1.15f)*life)`，常数3f933333，每乘先f32，再走既有p2ftouiLow32；只扩不缩，目标长度／分配容量／实际出生数分开。

该转换的有效域是`[-2^63,2^63)`，向零截断signed64后取低EAX；NaN／Inf／域外消费异常低32=0，**不能把所有负有限或≥2^32输入统称0**，例如2^32+512仍得512。Squirt按原density返回与x87乘、一次store f32后接相同low32，仍服从20／80／100、free及实际spawnCount；连续R56的rateDT／acc落点和按真实k回减保持。有限操作数沿现p2精度，内生Inf／NaN就近承接同一乘加的IEEE类别，不能把NaN送入big.Float导致panic，也不归零accumulator；不新建helper／转换框架、clamp或大循环来绕预算。现pool／字节／工作上界与失败候选边界保留。

## 3. RGB构造与已闭下游

九site `13E51F／13E535／13E54B／13E56E／13E584／13E59A／13E5BD／13E5CF／13E5E4`均先`q=F(src*255)`，CVTTSS2SI向零截断signed32后只取低byte；q在`[-2^31,2^31)`时消费低8，NaN／±Inf／域外integer-indefinite低8为0。原源finite门保持，合法有限乘法生成Inf不新增拒绝；不clamp／饱和，不加0.5，不复用R53带0.5的ftoui3 setter。

三alpha仍源byte直读；三色进入13E609／13E624的1A1270两段颜色差与首尾word。329表中的2147483647不可表示为f32，先存会变+2^31／AL0，不能照抄FF；最大有效正f32为4effffff／AL80，−2^31仍有效但低byte0。R59完整采样、R60 duration与R58 quad／UV／WORD／材质／draw已有合同，329末节旧“待查”不重新索证，也不因此宣称其它constructor全部改动。原stage布局／ABI／外部Age门不变，旧flight保旧冻结正文；旧报告／gold／expected及R65封存计划／验收不回填。

## 4. 身份、报价、宿主与写集

原Gravity→Length→Width→Speed→Variation→Latitude六段字节不动，其后追加`pre2-rate-hint/1\x00`＋LE32(cache4)，标识含实际NUL。仅实际模型、node／visibility双bound且本Rate轨compiled>0才写，不按域值或published过滤；prototype／cold unbound／nil／compiled0不写，高word不入身份。cache4低32入口、count>0后规范低32输出，nil／compiled0不规范化、count0不seed；有效空窗保旧hint，失败候选published=false不漏段。物理DefinitionKey／RuntimeSourceKey／SharedKey／Node v6／PV／CompilerABI／typed布局及原型保持，构造word、参数／hint／粒子／几何自然进现字流；不恢复跨进程旧84B或新增迁移服务。

quote槽序`[3,5,6,0,1,2,4]`，`Q_R66=Q_R65+128*G4+8*K4`，单位**WorkSteps，非字节**；逐实际编译轨绑定、不按pointer去重，不等bound／published才预付。static／nil／compiled0增0，2键144／4键160；E1仅本四键时Legacy160／PVGame416。保现PV／旧六项／溢出守卫／wallet，不在QuoteUpdate／hook／spawn二付，无pose重封不采样或付此项。

宿主现VisibilityPreF已对所有实际PRE2生效，普通anchor／globalRevision改变清F、成功发布才存锚置F；mixed沿opaque controller preF／逐globals。planRibbonFrame在无Ribbon早返前每次actual pose沿QuoteVisibilityWork单一入口预付，mixed不二付；无新State／clock／API／预算银行。WarmClone保真实参数／hint／RNG及粒子根，既有live／retired尾继续原有限Age／TTL；参数只影响后继出生。完整事件失败丢候选保接纳根，pending快返／prepared重封不再Advance或出生；同Doc暖态保根，新Doc／新PID冷建，运行Rate／hint／F不进Save。

| owner | 建议整批路径与当前边界 |
|---|---|
| A／7 | `internal/war3/mdx/pre2_sample.go`、`pre2_publication.go`、`pre2_runtime.go`、`pre2_stage.go`、`pre2_snapshot.go`、`pre2_visibility.go`六产品；新`pre2_rate_rgb_r66_test.go`。A不改旧test、native_float／definition／parser／spawn，无新产品helper。 |
| B／5 | 新`internal/render/pre2_rate_rgb_r66_test.go`、`pre2_rate_rgb_r66_gpu_test.go`；`scripts/build.ps1`、`build/windows/version.rc`仅.40；补授现行`internal/render/pre2_velocity_r65_test.go`仅公共helper两报价与中文注释，见下文。无renderer／shader产品改动。 |
| C／8 | `internal/app/types.go`仅Version .40及本计划／施工顶部／INTERFACES／RENDER-BEHAVIOR／README／R17入账／R17需求，均在整批批复内。无host／scene cache／clock／State／app测试。 |

整批**A7／B5／C8共20路径**已由根完整审定并批准。A／C sol max、B terra max，不派生；根源审、集中验收及串行Git。R17仅按日期追加新到及撤已闭请求、纠正328总结／329表项，历史前缀保持；环境／附件、R52及原libm／FP边界不混此批，CDoodads／单位tmp报告仍只候选。

## 5. 固定直接CPU／fresh race与唯一表

固定mdx／render**两包5组9主16直接子／25终态每模式**，A三组／17终态，B两组／8终态；C无app包，GPU另1主，不并作CPU26。各模式每包集中编译一次，不宽跑整仓／旧主大组。

- A新`TestR66PRE2EmissionRate/{caller_default_f_static_and_four_modes,ordered_burst_hint_and_work_identity,pool_and_squirt_low_word,continuous_ieee_and_actual_remainder,three_births_eighteen_words,warm_cold_retired_and_candidate_boundary}`；新`TestR66PRE2ConstructRGB/{nine_sites_store_cvtt_low_byte,packed_gradients_alpha_and_source_boundaries}`。旧仅`TestR56PRE2PendingSquirtPublication/first_zero_delta_and_retired_gate`、`TestR56PRE2ContinuousBirthArithmetic/{stored_rounding_birth,actual_spawned_remainder}`、`TestR59PRE2StageNativeSampling/finite_ratio_color_scale`。共5主12子／17终态；A旧test仅选择、不改断言。
- B新`TestR66PRE2RateRGBConsumersAndIdentity/finite_dual_space_stage_packet_flight_retire`；旧仅`TestR65PRE2VelocityConsumersAndIdentity/finite_dual_space_packet_and_flight`、`TestR56PRE2StepConsumersAndIdentity/pending_squirt_after_80_clear`、`TestR59PRE2StageConsumersAndOldFlight/age_one_color_scale_and_old_flight`。共4主4子／8终态。

B新CPU真实两入口从wire／九源位字／两段颜色至6粒snapshot、两stage、完整quad／UV／24顶点／36 WORD／push／run／packet与oldflight／退休；模拟完成不冒GPU票据。旧R65以TERRAIN_V3_R65_EXPECTED_PATH只读原9684B／ticks639289217137282837，见[原表绑定](../tmp/r66-native-pre2-rate-rgb-20261030/root/r65-parent-freeze-r0.json)，不复制或改写。

首函数前静态审定R65TestCompileAssets的四个原source各有三键Rate，故helper两处报价固定加`128+8*3=152`：144→296、400→552，ieee原减144保持。仅改两报价与中文依据注释，原输入／表／其它want和R65封存计划／验收不动，selection／25终态／新表不变；这是实施前静态纠错，不记作功能失败或重跑。

唯一新`b/gpu-expected-r0.json`由B事前独立写、A一次审、根首相关函数前绑定路径／bytes／UTC ticks；Policy=`r66-native-pre2-rate-rgb-independent-r0`，三模式TERRAIN_V3_R66_EXPECTED_PATH。A用事前字面、B共用此表，不从got或截图回填；实际冻结状态按施工表及原件记录，不由合同冒已完成。

## 6. 唯一GPU与公开闭环

另唯一`TestR66PRE2RateRGBGPU`，512²／1scene／1copy／4点，**两个内部差异点、两个背景负控**。同事件plain Node0／PV0 ModelSpace与mixed NodeGame／PVGame非ModelSpace，各一条Hermite Rate在1000中点原6／旧16；先真实Held→Active→Step清40／80，目标delta.5各生3粒，pool目标27／cap32，旧73／128／8粒。mixed按真实slot1；Preview模3000恰也相同，不能仅据此证明全局槽区别，A另承差分。

三色九分量源word47800001，先乘落f32得4b7f0002，RGB byte2、旧延迟store为1；三粒重叠Additive／alpha1／白纹理依次2→4→6。内部(190,126)／(318,126)目标RGBA(6,6,6,255)、RGBtol1／A0，分别拒全旧8、只旧RGB3、只旧Rate16；背景(184,126)／(312,126)黑，仅负控。根[独立几何](../tmp/r66-native-pre2-rate-rgb-20261030/root/geometry-review-r0.json)已核角点／半平面／混合推导，内点外边距2.5px／对角2.1213px、背景距3.5px，地面侧视y256；这是事前数学，不是实际GPU通过。

GPU另用TERRAIN_V3_GPU_TEST=1／TERRAIN_V3_R66_GPU_OUTPUT_DIRECTORY；产物`bin/0.17.40/verification/r66-gpu-r0/{pre2-rate-rgb.png,pre2-rate-rgb-receipt.json}`。同token packet／附件／fence／Present／copy／receipt另验；原始粒子位型只核同token packet正文，不冒GPU全顶点回读或原机像素。真实.40产品另验HTTP作者对应新帧、同Doc暖恢复、Save独立审计、同EXE新PID冷开与严格Stop；旧R45地图不冒Rate／RGB精确值，无新MPQ／writer／公开读面。

## 7. 已备工具、环境与阶段边界

[十二临时源](../tmp/r66-native-pre2-rate-rgb-20261030/root/tool-source-preparation-r0.json)已由R65路径／版本适配；[集中入口](../tmp/r66-native-pre2-rate-rgb-20261030/root/run-related-r0.ps1)与[selection](../tmp/r66-native-pre2-rate-rgb-20261030/root/selection-r0.json)已按25终态及pre2-rate-rgb两产物名适配，[工具准备](../tmp/r66-native-pre2-rate-rgb-20261030/root/tool-preparation-r0.json)六PS唯一Parse0／HTTP Python AST0、函数0；旧R65唯一父表另按原件守卫，不冒已构建或执行。[环境](../tmp/r66-native-pre2-rate-rgb-20261030/root/environment-r0/result.json)实际Go1.26.0／本轮telemetry off／.40新work、TMP先建，包build／函数0；cache与子进程只按实际所录范围。

tmp上限128MiB共享cache除外，冻结二进制／EXE／PNG／Save只bin/.40，test／buildwork用verification新槽；R51旧拒清不重试／绕过。按批复owner静态仅A七Go同批一次gofmt、B两新Go同批一次gofmt／版本PS一次解析、A一次审B最终两test／唯一表；补授旧helper仅该受改Go一次gofmt，不重复两新Go或PS。C仅字面量／合同源审，无Go／格式，不独立build／gopls／函数。批复不等于实施完成或功能通过，实际实现／保存／验收只见施工表，不预填SHA。完整War3视觉未完，KKWE未启动。

## 8. 实际验收原件（2026-10-30）

实际来源、逐终态修复并集与限定结果见[0.17.40验收报告](ACCEPTANCE-0.17.40.md)及[根收口](../tmp/r66-native-pre2-rate-rgb-20261030/root/closure-r0.json)。本计划保形成时合同，后置维护不把4a27回填CPU／race r1／r2的未提交来源，不覆盖首轮失败或宣称整组首过。

原始[CPU r0](../tmp/r66-native-pre2-rate-rgb-20261030/root/cpu-r0/summary.json)／[race r0](../tmp/r66-native-pre2-rate-rgb-20261030/root/race-r0/summary.json)及修复选择／来源归[related-union-r2](../tmp/r66-native-pre2-rate-rgb-20261030/root/related-union-r2.json)；原[selection](../tmp/r66-native-pre2-rate-rgb-20261030/root/selection-r0.json)／[run-related-r0](../tmp/r66-native-pre2-rate-rgb-20261030/root/run-related-r0.ps1)保持。[唯一GPU](../tmp/r66-native-pre2-rate-rgb-20261030/root/gpu-r0/summary.json)／[正式构建](../tmp/r66-native-pre2-rate-rgb-20261030/root/product-build-r0/build-result.json)及公开保存冷开原件由报告统一引用；不在本计划复制当前进度。
