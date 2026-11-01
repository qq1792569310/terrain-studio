# R86i：大图后续（PRE2候选门复验、首次维护前失败、出帧慢）

2026-11-01。分支codex/r86i-big-followup（worktree `tmp/wt/r86f-big-open`），基于MAIN dae6767（含R86f、R88c、R89g、R89f）。实际阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。版本文件未改。

## 1. 结论

- PRE2候选门复验：用当前构建打开2FA382DA、C813AFB5、EEC2DCB6，打开后停留90秒都一直出新帧，不再报“PRE2候选与旧flight同时峰值”。是R86f拆目录、扩负载池后解决的，本轮未改候选门。
- 首次维护前的失败：带地形调度的图，open作业在首次维护前遇到效果发布预算失败或模型完整准备失败时，作业失败、loading结束、bootstrapJob清空。零View身份错误与ScopePending仍保pending与loading。
- 出帧慢：211D8012的帧时几乎全花在CPU效果发布上。PRE2的`checkBudget`每次调用`Cost()`全表扫描约2.4万发射器、8千模型，每帧约1.6万次，占帧时八成以上。改为按增删维护预算三项和，检查变为O(1)：
  - 每帧从13–21秒降到2.2–2.7秒。
  - 打开到首帧从132秒降到56–64秒。
  - 60秒内新帧从4帧增至25–33帧。
  - 另3张图同样变快（§5）。
- 修后剩余帧时一半在效果发布，一半在模型准备，都随PRE2粒子数与对象数线性增长。捕获、提交与GPU合计每帧不到0.1秒。方向见§2.3。
- 97EFDDCD稳态工作量占上限54%：只记录，本轮未改。

## 2. 各项原因、改法与数据

### 2.1 PRE2候选门复验（2FA382DA、C813AFB5、EEC2DCB6）

R86f期间没有收到补这3张图的要求，所以R86f报告未涉及，本轮补测。

[R85e](R85e-ACCEPT-PREP.md) §4.2用的EXE由f0d7c6d构建，不含R86f。当时PRE2目录与负载共用64MiB池，新旧两帧同时计入，开图数秒就报错。R86f把目录移出负载池，负载池扩到512MiB（[R86f](R86f-BIG-OPEN-PLAN.md) §2.1），这条比较不再触发。

用base EXE（dae6767，不含本轮改动）各开一张，每张一个进程，同一时间只开一个。打开后停留90秒，三张都持续出新帧（§5）。本轮未改候选门。

### 2.2 首次维护前的预算失败

原因：RampReady图安装后只设`bootstrapJob`与`loading`。`armBootstrapGoalStatus`要在首次维护delta接纳后才把它`markFrameGoal`。`failFrameGoals`只遍历`goals`，所以这段窗口内效果发布预算失败或模型完整准备失败时，open作业停在author_committed，loading不结束，驱动只能等到超时。

改法（`internal/app/playback.go failFrameGoals`）：
- 同时检查`bootstrapJob`：仍为author_committed或state_accepted且未进goals时，一并让它失败。
- 不论是否已进goals，都同`scheduleFailure`那样结束loading、清bootstrapJob。原来已进goals的bootstrap作业失败后loading仍为true，非open命令被ErrBusy拒绝；现在改由renderBlocked拒绝，与`scheduleFailure`一致。
- `publishEffectsFailed`（预算类错误）与`finishModelFrame`（非ScopePending错误）都走这条路径。零View身份错误不调`failFrameGoals`，`ErrTerrainScopePending`仍提前返回，R41零View语义不变。

### 2.3 出帧慢（211D8012）

诊断：临时计时EXE（不入库，见§7），用`go build -overlay`在本轮源码上打点。
- 打点覆盖Tick各段、publishEffects各段、PrepareModelFrame各段、CaptureSceneFrame各段、owner帧回调与Host.Render各段，并统计`Cost()`调用次数与耗时。
- 设`R86I_GPU_SPIN=1`时，提交后每1ms做一次非等待轮询，直到本帧fence交付，得到GPU执行墙钟。
- 211D8012每次单独开一个进程。改前用623e713，改后用本轮最终源码。

逐帧耗时（毫秒）：两轮都取第3帧起到停留结束，改前8帧，改后51帧，期间PRE2活粒子从约11万增到约27.5万。

| 项 | 改前 | 改后 |
|---|---|---|
| Tick合计 | 13434–20729 | 2162–2707 |
| publishEffects | 12304–19191 | 1056–1303 |
| 其中PRE2模型发布（7905个） | 11494–18157 | 666–842 |
| 其中`Cost()`调用 | 每帧16099–16334次，10737–17440 | 每帧5次，4–16 |
| PrepareModelFrame | 1096–1922 | 935–1388 |
| CaptureSceneFrame | 65–123 | 53–71 |
| 提交与Present（renderCapturedFrame） | 19–54 | 15–57 |
| GPU（gpuSpin） | 1–18 | 1–11 |
| 全局步进globalStep | 27–51 | 19–42 |

- 改后的CaptureSceneFrame、提交与GPU三项取自每5秒均值行，帧快时这三项不逐帧打印。
- 上传每帧12项、5.4MB，改前改后相同。
- 首帧：安装事件12.3秒→5.2秒；前两次publishEffects 14.1秒、37.3秒→0.8秒、1.2秒。
- 打开到首帧：132.1秒→64.3秒，计时EXE测得；产品EXE测得55.6秒。
- 本轮测量期间，其他代理的产品进程也在开大图（启动计时轮前见到两个R86h进程），绝对时间只作量级参考。

原因：`war3/mdx/pre2_runtime.go checkBudget`每次调`Cost()`，逐个遍历全部发射器、模型、原型求和。下列入口都会调它：
- RegisterPrototype、CloneInstance、reserveDirectory、ensurePool、Step。
- PublishParams（每模型首尾各一次）、PublishModelNode、Snapshot。

大图每帧发布约8千个PRE2模型，开销为模型数×发射器数。首帧冷构造与扩池时，每个发射器还要再付一遍。

改法：`PRE2System`加`sums`，存三项和：发射器字节、已分配粒子、模型与原型目录字节。在以下各变化点更新：
- `newEmitter`、`retireEmitter`删除，`Step`删除退休发射器。
- `ensurePool`换池，`stepEmitter`清空池。
- `CloneInstance`加模型，`dropReleasedModels`删模型。
- `RegisterPrototype`、`ReleasePrototype`加删原型。

`budgetCost()`用三项和加固定头字节与目录容量，O(1)给出与`Cost()`同值的EmitterCount、AllocatedParticles、RuntimeBytes。`checkBudget`改用它。`Cost()`仍全表扫描，供状态、RIBB联合预算与WarmClone使用。RuntimeBytes公式不变：结构体头仍按`max(256, sizeof)`计，sizeof扣除`sums`字段本身，原值不变。预算的接受与拒绝、各报出值都不变。

修后剩余（211D8012，同上51帧，每帧2.2–2.7秒）：
- 效果发布1.06–1.30秒：
  - 逐模型PublishParams 0.67–0.84秒。含节点采样与发射器步进，粒子积分大部分在这里发生，不在全局步进。
  - 普通节点姿态72–96ms，SnapshotForRender 69–95ms，measureScalarBytes 31–61ms，普通标量26–58ms。
- 模型准备0.93–1.39秒：
  - preparePRE2Frame 0.33–0.77秒，逐粒子转绘制记录，随粒子数线性增长。
  - 派生模型0.19–0.40秒。
  - 普通对象循环0.21–0.31秒。19583个对象中约5300个要调采样器，其余命中快照缓存。
  - 局部灯41–57ms，q20/q24排序43–58ms。
- 捕获、提交与GPU合计不到0.1秒。

方向：两大项都随粒子数与对象数线性增长。
- 可按模型或发射器分片并行，前提是保住PRE2随机流与原生发布顺序的确定性。
- 屏外发射器跳过积分与转绘制，需原生证据。

本轮都未做。

### 2.4 97EFDDCD稳态工作量（只记录）

R86f测得稳态scalar工作量72194416，占`modelPublishMaxWorkSteps`（1<<27）的54%。本轮未改上限与报价。`checkBudget`改动只减墙钟，不改这个计数。

## 3. 改动

产品：
- `internal/app/playback.go`：`failFrameGoals`兼顾未进goals的bootstrap作业，并结束loading、清bootstrapJob（§2.2）。
- `internal/war3/mdx/pre2_runtime.go`：`pre2BudgetSums`与各变化点维护，`budgetCost`，`checkBudget`改用它；`Cost()`拆出`fixedBytes`等小函数，值不变（§2.3）。

测试：新增`internal/app/big_followup_r86i_test.go`、`internal/war3/mdx/pre2_budget_sums_r86i_test.go`。

未改热点文件`effect_frame.go`、`frame.go`、`renderer.go`，也未碰R86g、R86h、R85f点名的文件。`pre2_runtime.go`是mdx的PRE2运行时，不属模型资源或observe读面。

## 4. 测试与结果

非race，未跑整包与GPU矩阵。

- `TestR86iBootstrapOpenFailsBeforeFirstMaintenance`：
  - 未绑PRE2预算、已绑PRE2预算、未绑模型准备三例：open失败，消息含“状态已保留”，loading结束，bootstrapJob清空。
  - 零View身份与ScopePending两例：保author_committed、loading与bootstrapJob。
  - 都不写回执，不动已完成或不等帧的作业。
  - 反证：用overlay把`playback.go`换回HEAD，三个失败例都失败。
- `TestR86iPRE2BudgetSumsMatchCost`：在以下每一步之后，`budgetCost()`三项都与`Cost()`同值：
  - 构造、clone、发布扩池。
  - warm候选、退休、逐步进到退休模型释放、释放原型。
  - 源系统不受候选影响。
- 临时对照（不入库）：用overlay让`checkBudget`每次另算`Cost()`，不同就打印。
  - 跑过mdx整包，以及下列render、app测试。
  - 只出现一次不同：`TestR42GameRIBBVisibilityExecutionAndClosure`的logical_publication子测试用`delete(ps.models, e.model)`直接删表，不走任何产品路径，差136B，正好是一个单发射器模型。该测试仍通过。
  - 结论：没有漏掉的变化点。
- 直接受影响的旧测试：
  - app，均通过：`TestR86f*`、`TestR41HostGamePRE2VisibilityLifecycle`、`TestR5ControllerWaterJointFailureRetainsAcceptedPhaseWithoutReceipt`、`TestR11ControllerRampScopePendingDoesNotAdvanceReadyState`、`TestR11ControllerRampScheduleOwnerInputAndScopeQueue`、`TestR87ControllerIdleMaintenanceIsNoop`、`TestR3ControllerNoFrameAndFailedSampleRequestBoundedOwnerIdle`、`TestR3ControllerFrameGoalsBindSimulationAndFreshSample`。R41的冻结JSON用目录联接从MAIN tmp只读引入。
  - mdx整包：新代码失败14项。用overlay把`pre2_runtime.go`换回HEAD并去掉新测试后，失败集完全相同，都是布局或报价合同等旧项。其中5项要worktree内tmp的冻结预期，联接后R42通过；R39、R40、R43、R44仍失败，HEAD上同样失败。
  - render：`TestR13PRE2*`、`TestR16Ribbon*`、`TestR42`、`TestR43`、`TestR44`、`TestR55`、`TestR86fPRE2DirectoryOutsidePayloadPool`、`TestR86bPRE2PagePacksDrawsIntoOneGeometry`通过。R55需把预期路径指到worktree内的联接目录。
  - render未通过的三项：`TestR37GameNodeArithmeticConsumersAndIEEE`在HEAD上同样失败；`TestR13PRE2ActualVulkan*`因Vulkan主未显式启用而失败，`TestR16RibbonActualVulkan*` skip，都需GPU门。
- `go build ./internal/... ./cmd/...`通过，改动文件gofmt干净。

## 5. 逐图结果

用默认参数`go build`出dev EXE，未走build.ps1。
- base：dae6767，不含本轮改动。
- fix：本轮最终产品源码，即623e713加`pre2_runtime.go`改动，见`fix-source-status.txt`。

每张图一个产品进程，同一时间只开一个，打开后停留90秒、每5秒采样。“打开到首帧”为POST open到同文档新帧呈现。其他代理的产品进程同时在跑，耗时只作量级参考。

| 图 | 大小 | 打开到首帧 base→fix | 60秒内新帧 base→fix | 90秒停留新帧（fix） | PRE2活粒子（fix，首帧→停留后） | 截图（fix） |
|---|---|---|---|---|---|---|
| 2FA382DA | 84MB | 46.1s→17.4s | 54→147 | 211 | 44130→55581 | `fix-2FA382DA/2FA382DA60DD7B2F28F96EABCEF228E9.png` |
| C813AFB5 | 432MB | 97.2s→52.5s | 14→30 | 43 | 31010→56854 | `fix-C813AFB5/C813AFB5C5992CB8333A76C4FEF3186D.png` |
| EEC2DCB6 | 257MB | 50.4s→39.7s | 65→110 | 166 | 9400→50168 | `fix-EEC2DCB6/EEC2DCB643BA1C1EA46B9D3FFCE38679.png` |
| 211D8012 | 270MB | 132.1s→55.6s | 4→33 | 48 | 108356→273795 | `fix-211D8012/211D80125A27F5FDEE6B52A76BC12CF5.png` |

- 截图路径相对`bin/0.17.52/verification/r86i/`，各目录另有`-after.png`（停留后）。base截图在`base-*/`。
- 211D8012的base列取自改前计时EXE（`timing-211d/`）。该轮每帧13–21秒，计时打点开销可忽略。
- 截图均为1280×780，颜色数4.8万–26.7万，排除空帧。2FA382DA默认相机下整体偏暗（通道均值8.5–12.5），base相同。
- 同图同相机的fix与base截图逐像素差，通道均值0.1–4.3。同一进程首帧与停留后的差为3.4–5.7（EEC2DCB6），属正常帧间变化。
- 停留前后`Render.LastError`都只是token1的“宿主未成功呈现此帧”（RecoverRequired=false），与R86f相同。产品日志无“界面当前失败”“操作失败”行。

## 6. 未做与已知缺口

- 211D8012修后仍2.2–2.7秒一帧，剩余构成与方向见§2.3，本轮未做。
- §2.2只用直接测试覆盖，没有在真实图上复现：当前构建下已知带调度的图不再撞预算。
- 97EFDDCD稳态工作量仍占上限54%（§2.4）。
- C813AFB5、EEC2DCB6在R85e §4.1的“崖坡预算前置拒绝”（Ramp冷目录unavailable）属R86g范围，本轮未查当前状态。
- 截图只做像素统计与base对照，没有与原生或KKWE对照。2FA382DA默认相机偏暗，原因未查。
- 未跑整包、race、GPU门与整库重扫。
- `pre2_runtime.go`是mdx的PRE2运行时，别的分支若改同一文件，合并时需对照§2.3的变化点清单。

## 7. 运行与证据

`bin/0.17.52/verification/r86i/`（不入库）：
- `exe/`：
  - `ts-r86i-base.exe`：dae6767。
  - `ts-r86i-fix.exe`：本轮最终产品源码，无overlay。
  - `ts-r86i-timing.exe`：改前计时，623e713加计时overlay。
  - `ts-r86i-timing2.exe`：改后计时，加计时overlay。
  - 构建状态见`base-source-status.txt`、`timing-source-status.txt`、`fix-source-status.txt`。
- 各轮结果：`base-*`、`fix-*`、`timing-211d`、`timing2-211d`。各目录含`results.jsonl`与截图；计时两轮另有`timing-stderr.log`（R86I分项行）。
- `logs/`：驱动输出。`build-*.log`：构建输出。
- 产品进程日志：`tmp/r86i/work/<轮次>/native.log`、`process.stderr.log`。

临时工具（`tmp/r86i/`，不入库）：
- `env.sh`：先source根合并环境，再把TMP/TEMP与GOTMPDIR改回本轮。
- `sweep.py`：由R86f的sweep改写，停留期间每5秒采呈现token与渲染错误，算60秒内与停留全程新帧数。
- `chain-fix.sh`：fix EXE逐图各一进程顺序跑。
- `make_timing_overlay.py`：生成计时overlay（§2.3）。worktree与third_party/kaiju源文件不改；kaiju的`host.go`副本转为LF。
- `sumcheck/make.py`：§4的预算和对照overlay。
- `table.py`：汇总逐图结果。
