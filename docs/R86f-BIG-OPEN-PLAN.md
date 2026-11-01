# R86f：大图打开（PRE2目录与负载池、效果发布工作量、预算类失败时作业挂起）与加密壳包报错

2026-11-01。分支codex/r86f-big-open（worktree `tmp/wt/r86f-big-open`），基于MAIN ae337f9（含R86e）。实际阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。版本文件未改。

## 1. 结论

- [R86e](R86e-OPEN-SWEEP-PLAN.md) §6.2、§6.3未修的3张大图（211D8012、9632A935、97EFDDCD）用本轮最终源码的dev EXE都能打开、出帧、截图，打开后停留期间继续出新帧。
- 211D8012、9632A935原报“PRE2完整目录与旧flight同时峰值”。拆掉目录后还会在第4帧撞64MiB负载池，所以本轮做了两处改动：PRE2目录移出负载池、按发射器数单列报价；负载池改为独立常量512MiB。
- 97EFDDCD原报“效果新发布工作量”。原因是冷对象的冷构造被按第二份Prepare上界计步，首帧时所有对象都是冷的，标量与节点工作量都多计一倍。改为按状态字节计步后，首帧从144260704降到78006568，上限1<<27不变。
- 效果发布出预算类错误（`mdx.ErrPRE2Budget`、`mdx.ErrRibbonBudget`）时，等帧作业像`finishModelFrame`一样失败，不再停在author_committed直到驱动超时。身份类错误仍保pending。
- 加密壳包缺war3map.w3e时，open报错写明成员名并提示可能是受保护或加密的地图。这类图仍按testmaps README单列跳过，不修打开。
- sceneimport R10“目录Export临时正文单独前检”是过时测试，不是产品回归：5866728（R14）去掉了Export深拷贝，阶段改名，测试未跟。已改测试，并删掉产品里随之失去调用方的`topologyExportBytes`。

## 2. 各项原因、改法与取舍

### 2.1 PRE2完整目录（211D8012、9632A935）

原因：`render/pre2_frame.go`把新帧目录`1360+1600n`字节与上一帧同布局目录一起计入`pre2RenderByteLimit`（64MiB）。新帧发布前旧帧仍是回退帧，两份目录同时存在。n超过约20970就过不了，211D8012的n=23641，9632A935的n=21588。

两种改法的取舍：
- 建新目录前先退旧目录：不可行。`PrepareModelFrame`失败时`r.modelFrame`仍是旧帧，`CaptureSceneFrame`只要`matches`仍画旧帧，重截到另一页时还要读旧draw的顶点。先退旧目录会破坏flight回退语义。
- 目录从负载池拆出、按布局单列报价：采用。目录字节只随本帧发射器数定，放在`pre2Frame.directory`。`pre2HeldBytes`只计旧帧负载与各页GPU几何，不计旧目录。目录的上限只是已有的发射器数门（`n≤64MiB/sizeof(pre2Draw)`，约11.6万；app侧`modelMaxEmitters`为65536，更紧）。`stats.OwnedBytes`仍是目录＋负载，B辅助账（`terrainAuxiliaryBytes`）不变。

拆掉目录后的诊断（临时诊断EXE，见§5）：211D8012第3帧负载55168684B（108157粒子）；第4帧旧帧负载59607716B加新帧负载，超过64MiB，报“PRE2候选与旧flight同时峰值”。open作业在第1、2帧已完成，之后渲染阻塞，截图一直pending。所以负载池也太小。

负载池改法：新增`pre2PayloadByteLimit`＝512MiB（V3政策，原池8倍）。用到它的是`pre2_frame.go`的旧flight门、getter峰值门、quad门、候选峰值门，以及`pre2_material.go`的页几何两门。发射器数门、getter自身上限，以及`pre2_derived.go`、`ribbon_frame.go`的派生模型目录门不需要动，仍用`pre2RenderByteLimit`（64MiB）。用512MiB诊断：211D8012约26万粒子时峰值270013064B（旧帧负载＋页＋新帧负载），增长已放缓；9632A935峰值124552132B。原生没有对应的固定池，这里取实测峰值约2倍余量，缺原生证。

候选峰值报错加了held、owned、getter、limit四个数，便于以后定位。

### 2.2 效果发布工作量（97EFDDCD）

原因：`app/scalar_runtime.go scalarFrameQuote`与`app/node_runtime.go nodeFrameQuote`对冷对象（state为nil）按`states=2`乘`WorkStepsUpper`计步。即把冷构造当成又一次完整Prepare。

依据：
- `mdx.ClassicDefinition.NewScalarState`只分配geos、layers两个数组，按静态alpha逐项填一次，不探键、不求值（`war3/mdx/classic_scalar.go:108`）。
- `mdx.NodePoseDefinition.NewState`只分配清零的type0、type3 hint数组（`war3/mdx/node_pose.go`）。
- `WorkStepsUpper`是Prepare的上界：每项128步，另加局部轨道每键8步。

改法：Prepare仍计一份`WorkStepsUpper`；冷构造改按`StateBytes`计步，按分配并写满状态各字节一次的上界。字节报价里冷值与next并存的两份`StateBytes`不变。

首帧（全冷）实测：

| 图 | 改前scalar | 改后scalar | 稳态（全热） |
|---|---|---|---|
| 97EFDDCD | 144260704 | 78006568 | 72194416 |
| 211D8012 | 90419832 | 51289912 | 45903512 |
| 9632A935 | 63610344 | 40469384 | — |

上限`modelPublishMaxWorkSteps`（1<<27＝134217728）不变。97EFDDCD稳态已占上限54%，比它大一倍左右的图在稳态仍会撞上限，届时再按布局报价。

### 2.3 预算类失败时作业挂起

原因：`app/playback.go prepareModelFrame`中publishEffects出错时只`blockRender`。`renderBlocked`只在下次安装时清掉，之后不再重试，pending作业停在author_committed。

改法：
- 抽出`failFrameGoals`，与`finishModelFrame`错误分支共用：只让`goals`里状态为author_committed或state_accepted的作业失败，不回滚作者状态，不伪造回执。
- 新增`publishEffectsFailed`：先`blockRender`。错误链含`mdx.ErrPRE2Budget`或`mdx.ErrRibbonBudget`时调`failFrameGoals`，消息为“效果发布失败，状态已保留：…”。返回的错误仍带“效果发布 publishEffects 阶段”前缀。
- 其余错误（Doc/相机身份、序号用尽等）仍只阻塞，保pending。R41零View拒绝（`pre2_visibility_r41_test.go:545-572`）不变。

已知缺口：只覆盖`goals`里的作业，与`finishModelFrame`相同。RampReady图（启用地形调度）的open作业在首次维护armBootstrapGoal之前不在`goals`里，那段窗口内的预算失败仍会挂起。3张目标图都是481×481，按[R86c](R86c-CAPTURE-PACK-PLAN.md) §7不启用调度，安装时即进`goals`（`controller.go`安装后`!RampReady`时`markFrameGoal`）。

### 2.4 加密壳包报错（9张）

改`sceneimport/blight_brush_rules.go originalBlightBrushRules`。读`war3map.w3e`得到`editdoc.ErrMemberNotFound`时，报“荒芜规则原W3E：地图包缺war3map.w3e，可能是受保护或加密的地图：editdoc: 原包没有该成员”，错误链仍含该哨兵。其它读错误照旧，不加受保护提示。不修打开。

### 2.5 R10“目录Export临时正文单独前检”定性

判明为过时测试。
- 依据：5866728（R14，0.15.0）把`cliff.CompileTopologyCatalog`的`r.Source.Export()`深拷贝改为只读`VisitLayerTextures`。sceneimport的前检随之从`topology-export-workspace`（按RetainedBytes）改为`topology-texture-validation-workspace`（每模型256B＋每绑定128B）。
- 该子测试最后改于8fa8a66，早于5866728，仍按旧阶段名与RetainedBytes断言。产品里已没有这个阶段，`compileTopology`不报错，所以报`<nil>`。
- 二分（`git archive`导出两树，联接同一kaiju提交，只跑该测试）：
  - c61cf44（5866728的父）通过。
  - 5866728本身编译不过（`editdoc/brush.go:252: undefined: terrain`），其提交说明也写明当时未做Go类型编译。
  - 下一提交86d6c1d报相同的“额外Export预算不足仍调用或发布 <nil>”。

改法：
- 测试改为按现行报价算`want`，在metadata阶段把剩余预算设为`want-1`。核三项：报`topology-texture-validation-workspace`且`Required==want`、校核未开始、原State与CatalogHash不变。子测试名保留，便于对照已知失败表。
- 产品里`topologyExportBytes`自5866728起只剩这个测试调用，随测试改动删除。

## 3. 改动

产品：
- `internal/render/pre2_frame.go`：`pre2PayloadByteLimit`；`pre2Frame.directory`；目录单列，`pre2HeldBytes`不计旧目录；负载各门改用新常量；候选峰值报错带数字。
- `internal/render/pre2_material.go`：页几何两门改用`pre2PayloadByteLimit`。
- `internal/app/scalar_runtime.go`、`internal/app/node_runtime.go`：冷构造按`StateBytes`计步。
- `internal/app/playback.go`：`publishEffectsFailed`、`failFrameGoals`，`finishModelFrame`改用后者。
- `internal/sceneimport/blight_brush_rules.go`：缺war3map.w3e的报错。
- `internal/sceneimport/cliff_topology.go`：删`topologyExportBytes`。

测试：
- 新增`internal/render/pre2_directory_r86f_test.go`、`internal/app/big_open_r86f_test.go`、`internal/sceneimport/protected_map_r86f_test.go`。
- 修改`internal/sceneimport/cliff_topology_test.go`（§2.5）。
- `internal/render/pre2_lifecycle_test.go:244`、`pre2_motion_r55_test.go:351`只把占满负载池的页字节从`pre2RenderByteLimit`改为`pre2PayloadByteLimit`，测试原意（旧flight占满池时新帧前置拒绝并保原帧）不变。R89f也在修render旧测试，这两行是本轮唯一碰到的旧render测试，没有碰R89f点名的文件。

热点文件：未改`effect_frame.go`、`frame.go`、`renderer.go`。

## 4. 测试与结果

非race，未跑GPU门与整包。

- `TestR86fPRE2DirectoryOutsidePayloadPool`：
  - 目录按本帧发射器数报价，`pre2HeldBytes`不含旧目录。
  - 旧帧目录改到`64MiB/2+1`（模拟211D8012那样的大目录、零负载），新帧仍能准备。原门会拒。
  - 旧flight页占满负载池时新帧前置拒绝并保原帧。
- `TestR86fColdScalarNodeWorkCountsConstructionOnce`（R36普通R036对象，带Game标量与节点）：
  - 热帧工作量＝一份标量与节点Prepare上界加光源采样。
  - 冷帧比热帧只多两份`StateBytes`。
  - 冷帧字节峰值仍多一份冷状态。
- `TestR86fPublishEffectsBudgetFailsPendingFrameJobs`：
  - PRE2、RIBB预算错误让goals里的author_committed、state_accepted作业失败，消息含“状态已保留”。
  - 零View身份错误保pending。
  - 都不写回执、不改已完成作业，渲染阻塞。
- `TestR86fMissingW3EReportsProtectedMap`：缺成员时报错含war3map.w3e与受保护提示，哨兵链保留；坏读不加提示。
- 直接受影响的旧测试，均通过：
  - app：`TestR41HostGamePRE2VisibilityLifecycle`、`TestR5ControllerWaterJointFailureRetainsAcceptedPhaseWithoutReceipt`、`TestR11ControllerRampScopePendingDoesNotAdvanceReadyState`。R41的冻结JSON用目录联接从MAIN tmp只读引入。
  - render：`TestR13PRE2*`（Vulkan主未设GPU开关，按设计失败）、`TestR86bPRE2PagePacksDrawsIntoOneGeometry`。
  - sceneimport：`TestR10SceneImportTopologyOptionalBundlePreservesPreviewAndBudget`（5子）、`TestSceneImportMapFailureCannotBecomeClientFallback`。
- 未跑：`TestR55PRE2MotionConsumersAndIdentity`。它按worktree内`tmp/r55-…/a/cpu-expected-r0.json`的固定相对路径找冻结预期，worktree里没有，报“R55缺唯一独立CPU预期路径”，属环境项。本轮只改了它一行页字节。
- 反证：用`-overlay`把`scalar_runtime.go`、`node_runtime.go`、`blight_brush_rules.go`换回HEAD后：
  - 工作量新测试报“冷构造仍按第二份Prepare上界计步 1408 704 112 92”。
  - 壳包新测试报原消息“荒芜规则原W3E：editdoc: 原包没有该成员”。
  - render与playback两个新测试引用本轮新增字段与函数，换回HEAD不能编译，没有做这种反证。PRE2目录与负载池的改前失败由真实图诊断给出（§2.1）。
- `go build ./internal/... ./cmd/...`通过；改动文件gofmt干净；render、app、sceneimport vet无输出。

## 5. 逐图结果

最终EXE `bin/0.17.52/verification/r86f/exe/ts-r86f-final.exe`由本提交的源码构建（构建时为ae337f9加本轮工作区改动，见`final-source-status.txt`；构建后只改了`scalar_runtime.go`一行注释与本文档），用默认参数`go build`出dev EXE，未走build.ps1。每张图一个产品进程（回归3张同一进程），最多两个进程并行，耗时不作性能结论。“打开到首帧”为POST open到同文档新帧呈现。

| 图 | 大小 | 打开到首帧 | 出帧 | 打开后停留 | PRE2活粒子（首帧→停留后） | 截图 |
|---|---|---|---|---|---|---|
| 211D8012 | 257MB | 295.6s | 是 | 120s，token 2→8 | 108234→260584 | `final-211d/211D80125A27F5FDEE6B52A76BC12CF5.png` |
| 9632A935 | 290MB | 217.9s | 是 | 120s，token 2→7 | 37226→103582 | `final-9632/9632A935D42AD5EF4AA96FD79103D130.png` |
| 97EFDDCD | 318MB | 211.4s | 是 | 120s，token 2→18 | 10626→41099 | `final-97ef/97EFDDCDDBD3B56156B958EA964907A5.png` |
| DotA | 9MB | 48.6s | 是 | 30s，token 2→67 | 2845→4236 | `views-final/dota-overview-day.png` |
| busiwufu | 16MB | 39.1s | 是 | 30s，token 1→285 | 0→1004 | `views-final/busiwufu-overview-day.png` |
| 4913CAE9 | 13MB | 73.4s | 是 | 30s，token 1→54 | 3135→8333 | `views-final/4913CAE9-overview-day.png` |
| 747EF95E（壳包） | 51MB | 0.7s失败 | 否 | — | — | 报“准备连续工具规则：荒芜规则原W3E：地图包缺war3map.w3e，可能是受保护或加密的地图：editdoc: 原包没有该成员” |

- 截图路径相对`bin/0.17.52/verification/r86f/`。
- 3张目标图截图为1280×780，颜色数11.5万–28.7万，各通道标准差不低于28.8。
- 产品日志无“界面当前失败”“操作失败”行。
- 停留前后`Render.LastError`都只是token1的“宿主未成功呈现此帧”（RecoverRequired=false），之后token照常递增。HEAD对照EXE上DotA同样有这一条。
- 回归3张：
  - 用默认相机截图（`final-regress/`）时，DotA全黑；4913CAE9只有纯白、纯黑两色，上白下黑，分界在y约400–500处呈弧形。
  - 用同样方式构建的HEAD对照EXE（`exe/ts-r86f-head.exe`，本轮7个产品文件经overlay换回HEAD）截出同样两张：DotA同为单色全黑，4913CAE9同为白黑各514641、483759像素。因此不是本轮改动引起。默认相机下这两张图不能看地表，原因本轮未查。
  - 按`tmp/r86-accept/plan-r0.json`的overview-day视图（图心、距离3200、俯角62、正午）重截（`views-final/`、`views-head/`），三张都正常。与HEAD对照逐像素差的通道均值为0.2–1.1。动画画面在不同时刻截取，差值属正常帧间变化。
- 二分与临时诊断的逐帧数字见§2.1、§2.2，来自`diag-*`、`diag2-*`两轮。诊断EXE在本轮源码上加stderr分项打印，其余与最终源码相同；diag一轮的负载池仍是64MiB。

## 6. 未做与已知缺口

- 512MiB是按实测峰值取的V3政策，缺原生证。PRE2负载另进B辅助账（`terrainAuxiliaryBytes`，2GiB实例账）。大图上PRE2常驻约两三百MB，会占地形编辑的实例余量；本轮未在大图上做编辑验证。
- 大图帧率很低：211D8012诊断时停留180秒，呈现token只从2到7（两进程并行时测）。属性能，本轮未查。
- §2.3所述RampReady图首次维护前的窗口未覆盖。
- 97EFDDCD稳态工作量已占上限54%；更大的图需要按布局报价（§2.2）。
- 加密壳包仍打不开；需原机证据确认单机原生能否打开这类图。
- 截图只用像素统计排除空帧，没有与原生或KKWE对照，未目视核对外观。
- 默认相机（未经`/v1/camera`设视角）下，DotA截图全黑，4913CAE9只有白黑两色。HEAD对照EXE完全相同，属旧问题，本轮未查原因。显式相机下正常。
- 未跑整包、race、GPU门与整体验收，未重扫整库。

## 7. 运行与证据

`bin/0.17.52/verification/r86f/`（不入库）：
- `exe/`：
  - `ts-r86f-final.exe`：本轮最终源码，无overlay。
  - `ts-r86f-head.exe`：HEAD对照，本轮7个产品文件经overlay换回HEAD。
  - `ts-r86f-diag.exe`、`ts-r86f-diag2.exe`：临时诊断，见下。
- 各轮结果：
  - `final-211d`、`final-9632`、`final-97ef`、`final-regress`、`final-shell`、`final2-dota`、`final2-4913`。
  - `views-final`、`views-head`（显式相机重截）、`head-dota`。
  - `diag-*`、`diag2-*`。
  - 各目录内含`results.jsonl`或`summary.json`，以及截图。
- 日志：
  - `logs/`：驱动输出。
  - `test-*.log`；反证`proof-*-head.log`。
  - `item5-head.log`、`item5-bisect.log`。
  - `build.log`、`build-head.log`、`vet.log`。
  - `final-source-status.txt`：最终EXE构建时的HEAD与工作区。
- 产品进程日志：`tmp/r86f/work/<轮次>/native.log`、`process.stderr.log`。诊断分项（R86F-WORK、R86F-PRE2行）在后者。

临时工具（`tmp/r86f/`，不入库）：
- `sweep.py`：由R86e的`tmp/r86e/sweep.py`改写，只换输出位置，另加三项：`--linger`、停留后再截一张、名称前缀匹配。
- `views.py`：复用`tmp/r86-accept/accept.py`的`stage_maps`，按plan-r0的overview-day视图截图。
- `table.py`：汇总逐图结果。
- `make_diag_overlay.py`：在worktree现源上插入stderr分项打印，生成`go build -overlay`用的overlay.json。worktree源文件不改。
- `make_head_overlay.py`：生成HEAD对照EXE的overlay。
- `bisect.sh`：§2.5的二分。
- `env.sh`。
