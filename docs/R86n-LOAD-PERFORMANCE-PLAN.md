# R86n：地图冷加载与首帧等待性能

2026-11-02。基线`ec7f92985c8003ccff93ccec20d754d0019d6c3c`，原产品`2c7d150`，沿0.17.52。用户要求优先打地图加载基础；本批最小方案已审定并授权A／C完整实现，待十一父集中验收，其它目标／worktree不恢复，状态只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 实际责任与整批白名单

[冷开基线](../tmp/r86n-load-performance-20261102/load-baseline-r0.json)首个Presented为64.844秒，scene安装17.578秒后等待至首帧，首sampleSerial6344。[CPU累计](../tmp/r86n-load-performance-20261102/baseline-cum.txt)共112.59 CPU秒：PlanMaintenance44.53、freezeMemory22.67、prepareModelFrame32.04、reframeEffects26.41、freezeOwnerTerrainSchedule7.79／QuoteTerrainRecovery7.65；sceneimport12秒中JPEG解码8.17，render冷Open资源约1.5秒。各项包含不相加，sampleSerial是attempt，不冒真实pose次数。先改已证大头，不重复完整性证明，不少画效果或降覆盖。

| owner | 产品路径 | 测试路径 |
|---|---|---|
| A | `internal/war3/cliff/schedule.go`、`internal/war3/cliff/state.go` | `internal/war3/cliff/schedule_reference_test.go` |
| C | `internal/app/playback.go`、`internal/app/effect_frame.go`、`internal/app/terrain_schedule.go` | `internal/app/big_followup_r86i_test.go`、`internal/app/terrain_schedule_test.go` |

维护仅本计划、`docs/EDIT-SAVE-DEPENDENCIES.md`／`docs/INTERFACES.md`一条发布延期例外及`docs/CONSTRUCTION-PLAN.md`顶部。五产品、三测试、四文档；不改版本／API／ABI／摘要版本，不纳B深导出、JPEG、资源缓存、尾部重基／Bind或旧稳态提案。详细源证见[A稿末尾审定范围](../tmp/r86n-load-performance-20261102/a-plan.md#根审后范围与stage票据核实)及[C稿](../tmp/r86n-load-performance-20261102/c-plan.md)。

## 完整实现合同

A冷Schedule按连续256项页一次构造chunk／pending页，末页零尾保持；逐项bounds、bootstrap、键和顺序不变，封存后才发布，保现预扣／最终成本及后续COW。Stage只在checkPeak刚完整冻结、页／Native／layer／special尚未改变的词法段浅封存：替换State／scheduleRoot／resident／memory／receipt及allocations backing等顶层身份，共享pages／children和真实正文。resident用精确len容量，仅单根Owned同步resident实际cap差额；根receipt.exported与共享chunk导出量保持原值。原预算在分配前、writer.freeze在同步consumer前，后续写入COW／真实checkPeak／失败原子性保持；不跨consumer缓存或改tail／Bind。

C保第一次真实发布完整；只有已接纳、按原Doc／Revision／Order／Camera／Simulation／weather门可重送的pending／暖bundle，且renderer当前TerrainScope未Ready，才延期本次重封。不创建候选／快照／DNC或调用必然ScopePending的renderer准备，不消费新SampleSerial，不覆盖当前clock／effects／weather或伪造Ready／job完成。首次无bundle或原身份不匹配仍走完整发布及错误链；globalStep／weather原流程不改。scope真正Ready后沿原重封、DNC、renderer和回执链消费此时真实system，保RNG、时钟、模拟／粒子、暖恢复、旧flight及错误契约。scope资格只由同owner实际renderer提供，非HTTP输入。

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

tmp本轮`tmp/r86n-load-performance-20261102/`上限64MiB，EXE／profile／截图在版本bin新槽，复用既有工具。本批已授权完整实现，尚无集中函数／新构建／加载结果，不预填通过；owner不执行函数／产品／Git，不接触config、文件hash、清理、派生或原PE新采，不恢复其它工作树。
