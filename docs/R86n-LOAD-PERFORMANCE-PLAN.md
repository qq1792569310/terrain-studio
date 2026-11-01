# R86n：地图冷加载与首帧等待性能

2026-11-02。基线`ec7f92985c8003ccff93ccec20d754d0019d6c3c`，原产品`2c7d150`，沿0.17.52。用户要求优先打地图加载基础；实现与验证分批来源、诊断／正式产品的限定结果见末节。生产r3实际来源`2e5a086`，冷首帧38.593秒／同进程重开45.875秒，两PNG根已看整体画面一致；本轮限定检查点已验并保存实现，整体加载仍偏慢，主线继续，不代表全部目标完成。其它目标／worktree不恢复，状态只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 实际责任与整批白名单

[冷开基线](../tmp/r86n-load-performance-20261102/load-baseline-r0.json)首个Presented为64.844秒，scene安装17.578秒后等待至首帧，首sampleSerial6344。[CPU累计](../tmp/r86n-load-performance-20261102/baseline-cum.txt)共112.59 CPU秒：PlanMaintenance44.53、freezeMemory22.67、prepareModelFrame32.04、reframeEffects26.41、freezeOwnerTerrainSchedule7.79／QuoteTerrainRecovery7.65；sceneimport12秒中JPEG解码8.17，render冷Open资源约1.5秒。各项包含不相加，sampleSerial是attempt，不冒真实pose次数。先改已证大头，不重复完整性证明，不少画效果或降覆盖。

| owner | 产品路径 | 测试路径 |
|---|---|---|
| A | `internal/war3/cliff/schedule.go`、`internal/war3/cliff/state.go` | `internal/war3/cliff/schedule_reference_test.go` |
| C | `internal/app/playback.go`、`internal/app/effect_frame.go`、`internal/app/terrain_schedule.go` | `internal/app/big_followup_r86i_test.go`、`internal/app/terrain_schedule_test.go` |

维护仅本计划、`docs/EDIT-SAVE-DEPENDENCIES.md`／`docs/INTERFACES.md`一条发布延期例外及`docs/CONSTRUCTION-PLAN.md`顶部。五产品、三测试、四文档；不改版本／API／ABI／摘要版本，不纳B深导出、JPEG、资源缓存、尾部重基／Bind或旧稳态提案。详细源证见[A稿末尾审定范围](../tmp/r86n-load-performance-20261102/a-plan.md#根审后范围与stage票据核实)及[C稿](../tmp/r86n-load-performance-20261102/c-plan.md)。

## 完整实现合同

A冷Schedule按连续256项页一次构造chunk／pending页，末页零尾保持；逐项bounds、bootstrap、键和顺序不变，封存后才发布，保现预扣／最终成本及后续COW。Stage只在checkPeak刚完整冻结、页／Native／layer／special尚未改变的词法段浅封存：替换State／scheduleRoot／resident／memory／receipt及allocations backing等顶层身份，共享pages／children和真实正文。resident用精确len容量，仅单根Owned同步resident实际cap差额；根receipt.exported与共享chunk导出量保持原值。原预算在分配前、writer.freeze在同步consumer前，后续写入COW／真实checkPeak／失败原子性保持；不跨consumer缓存或改tail／Bind。

C保第一次真实发布完整；只有已接纳、按原Doc／Revision／Order／Camera／Simulation／weather门可重送的pending／暖bundle，且renderer当前TerrainScope未Ready，才延期本次重封。不创建候选／快照／DNC或调用必然ScopePending的renderer准备，不消费新SampleSerial，不覆盖当前逻辑时间／effects／weather或伪造Ready／job完成。首次无bundle或原身份不匹配仍走完整发布及错误链；普通scope的globalStep／weather原流程不改，下一批bootstrap加载冻结例外见末节。scope真正Ready后沿原重封、DNC、renderer和回执链消费此时真实system，保RNG算法、暖恢复、旧flight及错误契约。scope资格只由同owner实际renderer提供，非HTTP输入。

C的OwnerQuote窄门仍先Freeze并更新原wanted／目标；在c.mu内核当前尚未被worker取走的schedulePending具有相同Doc／generation／Camera／Policy时，只刷新其最新CycleSerial，省重复Quote／wake。slot已take、身份不符或wanted改变则原Quote→cache→offer，首个机会仍完整报价；已开始M不取消，取走仍是线性化点，Order／Tick由worker真实前驱分配。作者／维护Apply沿原实际quote刷新，不增缓存／额度／队列或弱化CAS。

## 根集中十一个完整父主

按现r86j完整off环境，owner完整实现后一次gofmt，不另做类型编译；根统一中央编译／检查，两包各一次CPU120秒／race360秒，包含全部子项，不跑整仓或旧稳态大矩阵。

| 包 | 完整父主 |
|---|---|
| cliff | `TestR11RampTopologyDependenciesSurfaceAndCOW` |
| cliff | `TestR11RampSpecialGroundStageIndependentBits` |
| cliff | `TestR21NativePathingPhysicalPassPolicyAndBuildOrder` |
| cliff | `TestR87cMemoryUnionMatchesMapWalk` |
| app | 新`TestR86nScopePendingDefersFrozenFrame` |
| app | `TestR86iBootstrapOpenFailsBeforeFirstMaintenance` |
| app | `TestR11ControllerRampScopePendingDoesNotAdvanceReadyState` |
| app | `TestR13EffectsIntegerClockPauseWarmAndFrozenInput` |
| app | `TestR46HostNodeHintAcceptanceAndRecovery` |
| app | 新`TestR86nPendingScheduleCoalescesBeforeOwnerQuote` |
| app | `TestR11ControllerRampScheduleOwnerInputAndScopeQueue` |

A用原逐项构造及独立map核冷页／Stage真实拥有量、页尾、旧根、collect／同步consumer、预算拒绝。C用既有真实FX安装和clock核首发及错误、连续延期无新attempt／假完成、原步进与恢复、Ready后真实新帧；OwnerQuote核同pending更新最新机会、worker取走／wanted变化后的原路径和串行身份，不造假pose／粒子或新框架。九个既有父名已rg核定，两新父在白名单测试文件新增，expected不从got回填。

## 冷开收口

根源审后新构建，同图新PID一次冷计时、HTTP阶段、首个同身份Presented和截图，再做一次同进程重新打开观察开发周转。原图`D:\dzclient\Game\Warcraft III Frozen Throne\Maps\dz\other\一起刷刷刷!_地形2.w3x`只读不保存；保coverage、正确错误和旧flight，不以少效果／缩输入换速度，不追百分百原生数值。以新冷测量评价本批，不拿旧稳态FPS代替加载时间或预填收益。

tmp本轮`tmp/r86n-load-performance-20261102/`上限64MiB，EXE／profile／截图在版本bin新槽，复用既有工具。首批结果及下一批授权状态见下节，不预填通过；owner不执行函数／产品／Git，不接触config、文件hash、清理、派生或原PE新采，不恢复其它工作树。

## 2026-11-02首批冷测与下一完整批

`565445e`的after-r0首Presented66.593秒、scene16.406秒，较64.844秒基线未变快；首sampleSerial从6344降至4，延期门已有效。[新冷CPU](../tmp/r86n-load-performance-20261102/after-cum-r0.txt)中重封26.41秒消失，但globalStep约34.87／WarmClone22.92、PlanMaintenance47.65／union28.87 CPU秒成为大头，inclusive不相加。原分批证据保持；新scope父的Live0是夹具未走完40/80周期，按原R13的0→250迁Active→global500清门＋500发布真实2粒修前置，再测750／1000／1250，保普通scope的继续Step断言，不改产品或手造粒子。

下一批A沿[a-union-plan](../tmp/r86n-load-performance-20261102/a-union-plan.md)：checkPeak重建票据后不再单独量n.owned，用同次census与已付工作区联合产单根nOwned及exclude-before后的live。before先登记，n用独立receipt visited与allocation-slot own位图保共享before仍计入nOwned，held根只进live；两位图按实际slots预付scratch后才分配，回填owned前不外露，最终Retained仍独立量测。产品仍`state.go`／`schedule.go`，本次新增测试白名单`internal/war3/cliff/state_union_r87c_test.go`，扩原独立map oracle，A四父不变，不提高预算或建缓存。

下一批C仅当`c.loading && c.bootstrapJob != "" && !r.TerrainScopeReady()`时沿已有frozen机制暂停模拟；普通运行及非bootstrap scope等待仍按原globalStep。实际playback clock在等待时调用现`installed(now)`重基模型／water并保类型phase，prepare候选同时使用该冻结资格；effect owner内同步pending／暖bundle私有clock的wall基点，避免Ready重封从`b.clock`拷回旧lastNow。已有冻结globalStep只重设lastNow／poseSuspended、天气沿frozen处理，不clone／补跑加载时长；Ready后正常恢复。首次完整发布与错源／预算错误仍检查，旧flight／frozen input、相位及同身份门不变，不新增时钟缓存／sleep／模式。RNG算法与每次调用消费规则保持，但加载等待不推进模拟，不承诺与旧加载期间随机词数相同。

第二批已由根审定并授权完整实现：C产品仅原`internal/app/playback.go`／`effect_frame.go`，测试仅`big_followup_r86i_test.go`；bootstrap冻结→Ready不追时放原`TestR86nScopePendingDefersFrozenFrame`内，普通scope仍保真实2粒前置及继续Step断言，不加父主。A／C实现待根集中验收；原十一父、CPU120／race360和一次新PID冷测／同进程重开范围不变，本批owner只格式化，不编译、运行函数或产品。

## 2026-11-02第二批限定验证与冷测

第二批完整来源`3292f6222503265e695036b86ebf97f76809fd45`：app／cliff两包原十一完整父CPU／race全部PASS、exit0，无SKIP／FAIL／DATA RACE，含修复后的40/80夹具与bootstrap子项；原件为本轮`app/cliff-*-r2.log`及对应result。[生产r1](../tmp/r86n-load-performance-20261102/product-build-r1/build-result.json)ready=true、exit0，[诊断after-r1构建](../tmp/r86n-load-performance-20261102/profile-build-after-r1.json)exit0。

[实际诊断冷开](../tmp/r86n-load-performance-20261102/load-after-r1.json)首Presented49.297秒、scene安装16.454秒；对原64.844秒减少约24%。[本次CPU](../tmp/r86n-load-performance-20261102/after-cum-r1.txt)中PlanMaintenance31.00、联合量测12.76、insert flat10.08、sceneimport11.50／JPEG8.01 CPU秒，包含不相加；原globalStep／WarmClone加载忙循环已消失。

这只证明定向父主、构建与诊断冷首帧；生产实开截图及同进程重新打开尚未运行，原图未保存。整体加载仍偏慢，当前继续评审下一最小减负与纹理解码提案，尚未授后续源码，不把约24%的局部改善表述成地图加载任务完成。

## 2026-11-02下一批纹理合同（六父已验，待合批冷测）

- 白名单仅`internal/sceneimport/assets.go`／`assets_test.go`，已完整实现并保存`a1a7a32`，根集中六父CPU／race全部PASS、exit0；以[纹理提案](../tmp/r86n-load-performance-20261102/c-texture-plan.md)为源证，以下六父取代其较宽候选集。
- 仅明确`.blp`（大小写不敏感）且魔数BLP1时，首级直接一次`decode(0, true)`；其它分派沿旧流程，原mips、错误分类、JPEG裁切及内容身份不变，无新helper／缓存／解码模式。
- 沿原stage单次真实预付，去掉废弃首级像素高峰；少数仅被旧冗余峰值拒绝的输入可因此成功，不承诺旧拒绝阈值逐值相同；原预算、保活和失败回滚保持。
- 新父：`TestR86nTextureBLPFirstLevelNative`、`TestR86nTextureBLPFirstLevelCredit`。
- 旧父：`TestSceneImportKeepsOriginalMipsAndIdentity`、`TestR3SceneImportFormatPriorityAndCorruptReadStayDistinct`、`TestR16SceneImportRibbonCreditBeforeReadAndDecode`、`TestR81ClassicTextureUndecodableSubstitutesAndKeepsModel`。
- 根沿现off环境集中sceneimport六完整父CPU120秒／race360秒，不扩全JPEG矩阵；预期独立事前固定，不从got回填。
- 首次decode逐行归因2.91 CPU秒包含非目标输入，不预报墙钟收益；仍由后续同图冷测与截图评价。公共API及保存合同不改，INTERFACES／D02无需新增。
- 纹理验证原件为本轮`sceneimport-cpu-r0.log`／`sceneimport-race-r0.log`及result，未为纹理单独冷开；前批app七父保`3292f62`来源，不重复已过集合。A同步Stage另获授权见下节，SoA／哈希不纳本批。

## 2026-11-02同步Stage窄方案（已实现，待根四父验证）

- 纹理`a1a7a32`六父CPU／race已过保原来源；A两路径已完整READY并经根初审，白名单仅`internal/war3/cliff/schedule.go`／`schedule_reference_test.go`，预算细节与边界以[a-stage-plan](../tmp/r86n-load-performance-20261102/a-stage-plan.md)为准。待根独立保存并集中原四cliff父验证，随后合并冷测，不预填验证或性能收益。
- 仅Topo刚完整封存、其后仅`set(v)`的紧邻同步Build／Height、非collect，且holder本身nil或当次返回空Native前缀时走局部快路；实际Doc holder返回空前缀、仅持marker元数据。Stage仍真实`rebuildMemory()`更新schedule分配身份，精确owned只按resident实际cap差额调整；ColdSchedule两页树形／票据cap不变，root.resident每M从nil累积、空Stage不带旧cap。
- consumer前沿原`advance`真实核验Native边际并入owned，随后预扣构造upper、Native building信用、Stage头与`freezeMemoryUpper`，均先于分配。非空holder、其它Stage、collect或临界保守额度均走原完整`checkPeak`精确路径，不提高预算、不跨consumer复用measured，不弱化Native前缀生命周期。
- 保`writer.freeze→consumer`、真实同步Stage、其余路径与最终Retained；SoA／哈希不改。原四个cliff完整父CPU120秒／race360秒不扩矩阵，和纹理模块一起做新同图冷测。

## 2026-11-02资源安装前冻结旧场景（已完整实现，待根四父验收）

- 根实开正式生产r2：冷开40.0秒、同进程重开52.594秒，两张PNG已看整体画面一致。[另一次同PID直接重开](../tmp/r86n-load-performance-20261102/reopen-evidence-r0.json)共54.625秒，旧Doc在Loading的27.859秒内额外159次Step＋159次pose，28.359秒才安装新Doc，随后M26.266秒，与冷开安装后M25.734秒相近；新增负担集中资源准备段，不归因为M回退，不预报新收益。
- 产品仅`internal/app/playback.go`，测试仅`internal/app/big_followup_r86i_test.go`；源码依据见[最小方案](../tmp/c-reopen-plan.md)。根已授完整实现，两路径已落，owner仅一次off格式化，待根集中验收，未运行新函数或产品。
- `preinstallWaiting := c.loading && c.bootstrapJob == ""`时沿现frozen暂停FX／weather，调用现installed机制重基实际模型／水及owner私有bundle clock；prepare在复制候选／DNC／发布与renderer准备前早退，保旧已接纳modelFrame继续沿原Draw身份门，不标新sample或作业完成。
- 安装成功后由原非空bootstrap且scope未Ready冻结门接续；首次完整发布与错误链不变。失败退回旧图不补等待时长，模型／水相位、旧flight／lease及保存写集保留。此安装前资格也覆盖recover；不擅清连续Open旧bootstrapJob／goals，不绕相机／view／epoch／Doc门，不新增公开API、缓存或模式。
- 已在原新父内用实Controller补Loading前置与真实finishLoadError后的250ms恢复，不冒GPU成功；待根集中四完整父：`TestR86nScopePendingDefersFrozenFrame`、`TestR86iBootstrapOpenFailsBeforeFirstMaintenance`、`TestR13EffectsIntegerClockPauseWarmAndFrozenInput`、`TestR11ControllerRampScopePendingDoesNotAdvanceReadyState`，CPU120秒／race360秒。不重跑已过纹理／cliff集，来源各保原件；根不另做诊断构建，直接新生产同图冷开／重开，核旧资源等待期Step／pose零增量、新首帧及PNG，不新增profile重启框架。

## 2026-11-02限定验证与实际生产观察（本轮收口）

各集按完整父及全部子项在原CPU120秒／race360秒预算内集中验证，来源分开复用，未冒全仓重跑。最近四app／四cliff／六sceneimport父的CPU／race日志已确认无FAIL／SKIP／DATA RACE：

| 范围 | 实际来源与结果 |
|---|---|
| cliff四父r4 | 实跑`558c03a`＋当时单行fix，CPU／race全PASS、exit0；fix随后保存`f5a1dc8`。历史r3的cap遮蔽编译失败保原件，r4未削弱断言。 |
| sceneimport六父r0 | `a1a7a32`，CPU／race全PASS、exit0，保原件而未随app重跑。 |
| app四父r5 | `2e5a086`，CPU／race全PASS、exit0，无源码修复。 |
| 早批app七父 | 保`3292f62`原验证来源，未冒作r5再次执行。 |

诊断同口径首Presented从64.844秒降到`f5a1dc8`的39.359秒，总CPU采样从112.59降至59.48秒；这是诊断冷开比较。正式r2冷开39.984秒（前记40.0为取整）／重开52.594秒，以及另次54.625秒并多159次旧Step／pose，均为安装前冻结之前的旧阶段，不与r3混成同次结果。

新生产r3 ready=true，实际来源`2e5a086c39c5a1581cf402b6bc5e51bb5db37014`，后置维护提交不替代此产品来源。[本次正式观察](../tmp/r86n-load-performance-20261102/load-product-r3.json)completed=true、未报error：PID178124冷首Presented38.593秒；同进程以不同Doc身份重开首Presented45.875秒，repeatInstalled20.516秒、安装后约25.359秒。oldLoadingSteps=1／oldLoadingPoses=1，较旧159／159明显下降；不能写0，也未证明剩余这一次的来源。实机严格零增量未达，仅确认持续重复更新已大幅消除；CPU在门内零增量断言通过，不能替代实机结论。

根已亲看[cold.png](../bin/0.17.52/acceptance/r86n-load-product-r3/cold.png)与[repeat.png](../bin/0.17.52/acceptance/r86n-load-product-r3/repeat.png)，整体画面一致；不冒动画／水相位逐像素或全时一致。生产进程保留可见。

本轮限定检查点已验、实现已保存；原图Save0，未跑全仓、FPS矩阵、编辑／Save或其它覆盖路线。冷开约39秒、重开约46秒仍偏慢，余安装前约20.5秒／地形段约25.4秒；既有`f5a1dc8`诊断profile的M23.54／union6.47／Topology11.44 CPU秒仍是后续定位线索，包含不相加，未冒r3新profile或瓶颈全消除。下一步继续削减已证加载开销，其它覆盖路线与worktree保持暂停。
