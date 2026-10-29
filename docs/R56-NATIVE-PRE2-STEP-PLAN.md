# R56：PRE2共同步次与连续出生数计划

目标版本0.17.31，基线`405f09d157cd9c6377ce4a14c90a6fbadd391e00`、clean。本计划限定共同stepEmitter的年龄判定、pending20消费及连续出生数闭包；授权与阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。[R55报告](ACCEPTANCE-0.17.30.md)、旧gold／expected与失败原件保持，完整War3视觉目标继续，KKWE真实编辑后置。

## 1. 已交原证与精确合同

[A候选](../tmp/r56-native-pre2-step-20261030/a/candidate-r0.md)与[实现设计](../tmp/r56-native-pre2-step-20261030/a/design-r0.md)对应已交完整19D9C0、连续路径19DACE–19DB7C、19F390和docs304的ftoui返回合同。[B直接消费者](../tmp/r56-native-pre2-step-20261030/b/candidate-r0.md)闭合正常源／原型／Clone／plain或mixed发布至snapshot／quad／packet；不借本轮补R54未知数量转换或七scalar。

| 项目 | 唯一合同 |
|---|---|
| Age／Stage／TTL | 先`age=f32(oldAge+dt)`并写Age，再只用同一age做原strict `age>stage.end`、`life<=age`及stage≥2删除判断。保stage循环、TTL先于运动、free-append／live-swap及替换项重访；R55四运动写点保持。 |
| pending20 | 清20只在`20 && !80 && !100`真实出生分支内、完成原出生调用后发生；即使请求数0或free0也消费。80或100抑制时保20，原40跳过／清c0、首用迁active及退休尾保持。 |
| 连续累积 | 先`rateDT=f32(rate*dt)`；再沿原p2的64位有效数乘法算density×rateDT、加旧acc，store f32得r并先写acc。以r的原ftoui3返回EAX请求出生，按free限制后的实际出生数k写`acc=f32(r-f32(k))`，不减请求数。内生+Inf返回计数0后仍继续、保+Inf；空Live随机回收尾不额外清acc。 |
| 私有低32叶 | 就近在原PRE2数值文件加`p2ftouiLow32(value float32) uint32`：`q:=float64(value)`；NaN、`q < -0x1p63`或`q >= 0x1p63`返回0，否则`uint32(int64(q))`。这是原signed64向零截断／异常哨兵的EAX合同，不是新输入拒绝门；不位拆、不复制异常上报或改Ribbon转换。 |
| 私有出生计数 | `spawnCount(e *pre2Emitter, count uint32, seconds float32) (uint32,error)`，参数和返回均为u32，保LIFO／live顺序。现Squirt仍先原`p2trunc`得int32，再显式`uint32(n)`接入；其错误与未知19DA3E／pool算法不扩。 |

所有PRE2共用该步次；不新增domain、字段、clock、公共API、CompilerABI、SourceKey／digest版本或预算框架，不全局替换p2／p2trunc。现源／参数门、finite dt及[0,.5]夹取保持；合法有限源可形成+Inf acc，转换叶对NaN的返回覆盖不代表放开上游NaN。原FP／FTZ／DAZ、异常上报及NaN payload不外推。

## 2. 真实发布、生命周期与消费

global Step、plain PublishParams及mixed同步node hook沿现共同后端和真实正delta；不手填private粒子、旗标或伪造节点token。系统现正文已含acc／flags／粒子bits，实际变化自然进现摘要；资源／原型／缓存不拆，旧snapshot与flight持各自冻结正文，WarmClone／候选丢弃／退休沿现根和预算。

B复用现`R13TestRuntime.Step`成功后递增的StepSerial及`R55TestGlobalStep`，借已有`r55BeginParticles`／plain／mixed发布。R41旧input的固定StepSerial须用真实`rt.particles.StepSerial`经现BeginStep／Snapshot重封，聚合输入填实际`rt.pose`；mixed仍核同源NodePose、实例代与当前事件，不多Advance、不再次积分或出生。CPU完成票据沿现模拟完成，不能冒真实GPU fence／present。

renderer／shader无产品改动。实际Age／Stage决定HeadCell及完整四角UV／WORD；TTL／pending／连续出生数决定是否存在geometry／run。空Live仍可有kind2队列行，不等于无目录；Inf极短life的空packet也不能证明无中间出生，须由A同包核acc位型与实例局部RNG不前进，aux随机尾可变化。退休100抑制保20不意味着退休模型可再出生或应绘制尾粒。

## 3. 精确白名单

根负责整批审定、集中验收及串行Git；A／C为gpt-6.1-sol／max，B为gpt-6.1-terra／max，不派生。完整批次12路径，当前写入授权只见施工表。

| owner | 路径 | 限定改动 |
|---|---|---|
| A／3 | `internal/war3/mdx/pre2_runtime.go`、`pre2_native_float.go`；新`pre2_step_r56_test.go` | 三项共同步次、私有low32返回及u32实际出生数；3新主6直接子。 |
| B／3 | 新`internal/render/pre2_step_r56_test.go`；`scripts/build.ps1`、`build/windows/version.rc` | 真实消费者1新主3子与.31构建资源；无renderer／shader／GPU测试产品路径。 |
| C／6 | `internal/app/types.go`；本计划、`CONSTRUCTION-PLAN.md`顶部、`INTERFACES.md`、`RENDER-BEHAVIOR.md`、`README.md` | 产品仅Version .31，另五份合同／入口，无host／API／clock／cache变更。 |

D02／AGENTS／R17、旧报告／gold／expected冻结，R52两叶与R54三类需求继续沿原R17台账；不新需求页、MPQ、外部expected容器或验证器。

## 4. 独立见证与集中短集

新期望为执行前写定的字面位型／数量／UV，不从got或产品新叶生成。少量公开源与步序见[A设计](../tmp/r56-native-pre2-step-20261030/a/design-r0.md)：TTL的`.1f+.2f`先落life3e99999a后删除；stage的`.3f+.1f`落cut3ecccccd、strict比较仍Stage0，Rows1／Columns2左半格UV为`[(0,0),(0,1),(.5,0),(.5,1)]`；pending在0／500／1000ms跨80后补生；连续rate4479ffff×dt3a83126f先落1、首粒／acc0。free不足例须按实际k回减；一槽有限源在第8个有效连续步自产+Inf、第9步及rate回0后继续，候选／WarmClone保历史而不写回旧根。低32叶表含负值、跨u32、signed64边界及异常返回，不扩全float矩阵。

固定CPU／fresh race为**2包3组9主10直接子／19终态**，不另加整套或无关矩阵：

| owner | 冻结主／直接子 |
|---|---|
| A新 | `TestR56PRE2AgeBoundaryPublication/{ttl_rounded_equal,stage_rounded_equal_atlas}`；`TestR56PRE2PendingSquirtPublication/first_zero_delta_and_retired_gate`；`TestR56PRE2ContinuousBirthArithmetic/{stored_rounding_birth,actual_spawned_remainder,signed64_low32_and_inf_continuation}`。 |
| A直接旧 | 三整主`TestR13PRE2PublicationPostorderAndNativeGlobalSkip`、`TestR13PRE2PoolLIFOAliveSwapStrictStageAndTTL`、`TestR13PRE2ModelSpaceAndSquirtZeroStageThroughPublicSystem`；只选`TestR55PRE2NativeMotionPublicationClosure/candidate_warm_and_frozen_tail`，不跑其余R55子。A合7主7子／14终态。 |
| B新及直接旧 | `TestR56PRE2StepConsumersAndIdentity/{stage_and_ttl_packet_flight,pending_squirt_after_80_clear,continuous_first_birth_and_infinite_history}`；旧整主仅`TestR13PRE2FlightCopyOnWriteAndReceipt`。B合2主3子／5终态，不选QuadReference或R55全套。 |

沿[复用集中入口](../tmp/r56-native-pre2-step-20261030/root/run-related-r0.ps1)及[具名selection](../tmp/r56-native-pre2-step-20261030/root/selection-r0.json)执行，各包各模式一次编译；旧R55一子仅只读绑定`R55_MOTION_EXPECTED`至[原R55 CPU表](../tmp/r55-native-pre2-motion-20261030/a/cpu-expected-r0.json)，不修改旧表或造本轮外部expected。B核真实snapshot→完整quad／UV／WORD／绑定／packet及模拟完成票据，保新空几何与旧flight。

不新增独立GPU夹具；[R55 GPU](ACCEPTANCE-0.17.30.md)只沿原运动／18点范围引用，不冒R56新像素。新.31真实产品HTTP／作者四态／同Doc暖恢复／Save审计／同EXE新PID冷开复用R55／R45六份HTTP与六份审计临时源、原冻结输入，只适配版本／轮次。HTTP承公开接线和持久化，新语义确值由直接CPU承证，不冒原机配对图或完整视觉目标完成。

本轮tmp上限128MiB、共享cache除外；二进制／持久raw／PNG／Save仅bin/0.17.31新槽，test.exe／buildwork在verification新槽。整批实施后owner仅继承[root本轮环境](../tmp/r56-native-pre2-step-20261030/root/environment-r0/result.json)做必要格式／生产包build／受改test一次gopls，实际telemetry／cache按回执范围，不外推逐子进程或gopls filecache全部观测。根集中功能验收；R51旧拒清不触碰／重试／绕过，不文件hash，不读写或stat配置，不取原PE／IDA／原软件新证。

## 5. 实际验收入口与记录

实际执行沿[root入口](../tmp/r56-native-pre2-step-20261030/root/run-related-r0.ps1)和[固定selection](../tmp/r56-native-pre2-step-20261030/root/selection-r0.json)，新期望为测试内事前字面值，R55暖尾单子只读原表；公开流程沿[root实际manifest](../tmp/r56-native-pre2-step-20261030/root/http-frozen-manifest-r0.json)复用十二临时源和原R45冻结输入。

实际来源、首轮CPU／race、新语义消费与模拟完成票据、HTTP真实呈现／保存冷开、静态证据限制及清理边界见[0.17.31限定验收报告](ACCEPTANCE-0.17.31.md)和[根收口原件](../tmp/r56-native-pre2-step-20261030/root/root-closure-r0.json)；即时阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)，本计划不另复制进度。
