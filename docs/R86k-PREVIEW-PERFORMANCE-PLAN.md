# R86k：指定地图预览卡顿

2026-11-02。接R86j用户看到画面后的卡顿反馈，仅针对同一张`一起刷刷刷!_地形2.w3x`，其它暂停任务及worktree不动。产品源码基线2f419eee，版本沿0.17.52。

## 已定位的开销

仅在临时main overlay增加CPU采样，未改产品入口。诊断程序45秒后采30秒，样本60.42 CPU秒：地形维护`PlanMaintenance→PrepareScheduleMarkerConsumed`占47.38%，`memoryUnionWithWorkspace`占34%；`reframeEffects`占38.63%，其中节点／标量所有权visitor占较多。原件`tmp/r86k-preview-performance-20261102/{cpu-top,cpu-cum}.txt`，profile及诊断EXE在`bin/0.17.52/verification/r86k-profile-r0/`。

## 实现范围与合同

A的[崖坡方案](../tmp/r86k-preview-performance-20261102/a-plan.md)和C的[重送方案](../tmp/r86k-preview-performance-20261102/c-plan.md)已审定并获整批完整实现授权。本批产品四路径、测试三路径如下；集中定向验证与同图复测待根执行。

| owner | 产品路径 | 测试路径 |
|---|---|---|
| A | `internal/war3/cliff/state.go`、`internal/war3/cliff/schedule.go` | `internal/war3/cliff/state_union_r87c_test.go`、`internal/war3/cliff/schedule_reference_test.go` |
| C | `internal/app/ribbon_runtime.go`、`internal/app/scalar_runtime.go` | `internal/app/node_hint_r46_test.go` |

崖坡侧仅复用同次冻结根的局部计量：同一次census同时用于workspace报价和精确并集量测；build两次检查之间只有只读stage报价时，第二次按已知根账和新的extra／nativeBuild重新核原预算，不再freeze／完整去重。实际Topology、set／emit／borrow或consumer写入后不得沿用。末尾已checkPeak冻结且只改key／coverage的词法段分离键封存和内存冻结，保持原键算法与顺序。最终返回根仍精确量测；collect=false时不能把含pinned的峰值live当Retained。无持久census／State字段／新公开API。

宿主侧在原`effectFrameBundle`增加`reframeScalarBytes`与`reframeScalarBytesKnown`两个小值。同一逻辑pose第一次成功重送仍完整量测，包含普通节点原头和新重封头并存的真实成本；之后通过原身份门的同bundle重送复用该值，跳过重复scalar／node根扫描。真实新pose新建bundle使known自然失效，维护改变Revision／Order后不能复用旧bundle；同Doc暖恢复保持原catalog／根时可沿用。候选失败不修改旧known／字节，更新仍在原最终接纳点。保留实际节点重封，不省略真实Prepare、hint、RNG或帧头。

所有现预算及overflow错误保持：当前cliff实例上限2GiB、候选上限256MiB，Doc沿现3/4与1/4分配；默认OwnedUnion workspace 8MiB及实际paid quote原样。R86j已取消效果512MiB固定配额，元数据仍按uint64表示范围计量，不恢复提案历史额度。其余运行、快照与工作量限额不改。Native持根、marker、前后State、旧flight、Doc／代次／stamp／lease及真实来源保持；不减少对象或效果，不增加持久缓存银行、调度队列或防御框架。

## 集中定向验证

只运行下列十个完整父主及其子项，不跑整包或无关GPU矩阵。根沿现已证off环境集中执行，CPU总预算120秒、race总预算360秒；owner只在后续授权内格式和必要类型编译，不自行运行函数或产品。

| 包 | 完整父主 |
|---|---|
| cliff | `TestR87cMemoryUnionMatchesMapWalk` |
| cliff | `TestR87bMemoryUnionBeyond32768Receipts` |
| cliff | `TestR6CliffHeightCOWFailureAndCheckpoint` |
| cliff | `TestR11RampTopologyDependenciesSurfaceAndCOW` |
| cliff | `TestR21NativePathingPhysicalPassPolicyAndBuildOrder` |
| cliff | `TestR87ScheduleIdleMatchesMaintenance` |
| app | `TestR46HostNodeHintAcceptanceAndRecovery` |
| app | `TestR36HostLocalScalarHistory` |
| app | `TestR79PREMEmitPauseHideReuseReframeAndRemove` |
| app | `TestR84EventCrossingSpawnSplatPauseSeekHideReframe` |

cliff保独立map对照、别名／exclude、足付／少付、扩表quote、Stage／Native／coverage键、真实回调顺序、collect／pinned成本、旧根及失败原子性。R46原父就近补连续重送与独立慢量测一致、暖保留、新pose失效，并保旧输入可读及原身份／hint／RNG断言；其余父覆盖直接受影响的标量和派生子模型生命周期。

根在0.17.52新槽构建，并对同一只读原图`D:\dzclient\Game\Warcraft III Frozen Throne\Maps\dz\other\一起刷刷刷!_地形2.w3x`沿现采样入口做定向前后测量。保持相机、scope和观察阶段可比，核真实后续Presented帧、截图及维护／预算错误；复核维护墙钟及同长度CPU样本，区分新pose与同pose重送，inclusive CPU不相加。实现收口不代替集中验证，不预填性能收益。

根负责源审、集中验证、构建和同图比较，不合入其它工作树，其它暂停任务不恢复。tmp上限64MiB，EXE、profile、截图放版本bin。原图只读、不保存；不因诊断或观察暂时失败判产品终止，不关闭用户正在查看的窗口。不接触config，不计算文件hash，不清理或新取原软件／PE证据。

## 2026-11-02限定结果与后续责任

实现已保存为`ccf0aa4`，上述十个完整父主CPU／race最终通过。app首轮从根cwd运行test.exe，使R46内R42相对夹具路径错误；改用包cwd后仅复跑完整R46的CPU／race通过，产品／测试无改，其他父主保原来源。

生产r0在同一原图的观察为约4.798次Presented／秒，对前测约4.732次／秒无明显稳态提升，不能据此关闭卡顿任务。45秒启动触发的采样包含冷维护至首帧过渡；profile-r1的worker从28.63降至17.35 CPU秒，reframeEffects从23.34降至10.28 CPU秒，且scalar／node visitor退出前65，只能说明这些过渡开销降低，不能当作稳态性能收益。

根随后改为HTTP确认settled首帧，再暖15秒、采30秒：[profile-r2原件](../tmp/r86k-preview-performance-20261102/profile-process-r2.json)记录约4.8335次Presented／秒，[CPU累计原件](../tmp/r86k-preview-performance-20261102/cpu-cum-r2.txt)共33.12 CPU秒，PrepareModelFrame 13.25、preparePRE2Frame 7.04、pre2QuadGeometry 5.06、PublishParams 3.03 CPU秒。各项存在包含关系，不相加。稳态热点转入[R86l](R86l-STEADY-PREVIEW-PLAN.md)，保留R86k已实现的局部计量复用；不提前实施首轮帧头增量提案，不恢复其他暂停任务。
