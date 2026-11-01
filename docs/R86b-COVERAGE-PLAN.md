# R86b：渲染覆盖补缺（F177E9C7水面、PRE2粒子几何打包、plan-r0各图未支持汇总）

2026-11-01。分支codex/r86b-coverage（worktree `tmp/wt/r86-open-budget`），基于MAIN ce4ef64（含R81b、R83、R84、R86、R87、R88、R88b）。计划与实现同一检查点保存；实际阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 1. 结论

| 项 | 结论 |
|---|---|
| F177E9C7水面 | 一直在画，不是缺口，也不是打包丢计数。161×161图75%的点是水，中部是干荒芜岛；驱动overview正对岛，视域内本就没有水quad。相机移到岛边湿区，Water.Quads=375，截图可见水面与崖岸。未改代码。 |
| PRE2粒子几何 | 原来每页每帧每个draw各建一份几何（每份顶点、索引各一次vkAllocateMemory）。改为每页一份合并几何，Run带页内FirstIndex。87D32F77、3F515EEB每截图帧首次上传几何从1862–2169个降到1–17个，该帧资源准备从1.2–1.6s降到10–20ms。 |
| effectFrozenLimit／PRE2 MaxSnapshotBytes | 12图实测FrozenBytes最高1.43MB（87D32F77），离64MiB很远，未提高。 |
| plan-r0 12图 | 修正前0F3A5842、C39F6F4C整图不出帧（荒芜去重工作区固定2MiB门，见§4），已修。最终EXE下12图都能Open、出帧、截图，有水的10图都拍到画水的视图（0D736B6F、6D5C633C经新进程补拍最大湿区）。renderUnsupported共326条，其中244条是只缺声音消费者；没有整类模型、地形或水不画，明细见§5。 |

## 2. F177E9C7水面

- `/v1/terrain`实算：25921点中19460点带水旗且水面高于地面（75%）。湿区在四周与角部，地图中部是一块干荒芜岛；驱动overview以对象包围盒中心为目标（[-448,-512]），正落在岛上。
- 三个计数的口径：`Water.ActiveChunks`是视域内resident且cache的块数，与`Cliffs.ActiveChunks`同口径，干块也算；`Water.Quads`才是视域内水quad数；`Water.GeometryCreated`是最近一笔维护新建的水几何数，不是累计。overview的85/0/0三者都按此口径正确。水几何经`registerWaterChunk`自计数，R86打包器只换底层分配，不影响这些数。
- 同一EXE把相机移到离对象中心最近的湿区（[5440,960]，距离1600）：ActiveChunks=33、Quads=375、GeometryCreated=25；截图见`bin/0.17.52/acceptance/r86b-d-near/F177E9C7-water-near.png`（Ashenvale水面、崖岸、树林）。最终运行同一视图见§5。
- 冷能力清单“普通水可预览；该高度域仍需岸线/复杂水地形作者消费者”是编辑能力分类，渲染路径没有据此挡水。
- 相机直接跳到地图角的最大湿区（[-9280,-9280]）会触发R87b范围的“崖坡cost：加法溢出”（票据去重表32768槽满），之后renderBlocked、不再出帧（r86b-a-base、r86b-c-blight、r86b-d-near三次复现，4913CAE9的最大湿区视图同样）。本轮不改cliff/state.go；最终运行只拍近湿区视图。
- R86计划§7“F177E9C7水面未画”是只看overview计数得出的误判，以本节为准。

## 3. PRE2粒子几何打包

- 原因：`preparePRE2Page`按draw内容hash逐个`CreateGeometry`。粒子每帧运动，hash几乎全换：每页每帧约draws份几何（2×draws次vkAllocateMemory，64KiB取整），同时退休上一轮。base实测：87D32F77每帧PRE2 draw 1646–2006、截图帧首次上传几何2008–2011个、准备1.2–1.3s；3F515EEB分别为1865–2173、1862–2169、1.2–1.6s。
- 改法（`internal/render/pre2_material.go`）：本页全部PRE2 draw按冻结q24顺序合成一份几何，顶点相接，索引按页内顶点基址改写；`pre2GeometryRef`新增`first`（页内首索引），`appendPRE2Run`的SceneDrawRun带`FirstIndex`。`pre2.vert`不读`gl_VertexIndex`，改写索引不影响着色（同R86地表族）。本页draw集合与上次完全相同（暂停等）时原样复用；否则退休整页旧几何（共用一个Ref，退一次）后整页新建。每页每帧最多一份几何。`pre2RenderByteLimit`、`page.pre2Bytes`口径不变（逐draw字节和）。
- 实测见§5的“首次上传几何”列。
- RIBB（`ribbon_material.go`）、天气（`weather_material.go`）、地面splat（`ground_splat.go`，R89在改）是同一模式。最终运行RIBB非空strip每帧最多121条（87D32F77），dota每帧75条正是其剩余的75个首次上传几何；天气Run为0。本轮未改，列入§6。

## 4. 荒芜去重工作区门：0F3A5842、C39F6F4C整图不出帧

- 现象：ce4ef64下Open后冷维护失败“地形维护失败：editdoc: 历史容量不足”，renderBlocked，驱动等待新帧超时。临时诊断EXE（给editdoc各`ErrHistoryBudget`返回点加文件行号，已删）定位到`editdoc/terrain_schedule.go:102`：`blight.NewOwnedBytes(r.blight, part.Next) > MaxTraceBytes/4`。
- 根因：`NewOwnedBytes`先按`ownershipWorkspace`估去重表，超固定`blight.OwnedUnionWorkspaceBytes`（2MiB）即返回MaxUint64哨兵。前后一对State最多两份meta根、两份块根，工作区只由布局决定：193×193（2304块、37249点）在块表COW后为2×(2304×10+64)×64+(146×4+64)×64+512=2999296B。所以“已调度、有荒芜、边长大于161”的图，首笔改动荒芜块的维护必失败；161×161为2086912B，只差约10KB。
- 改法（`internal/war3/blight/topology.go`）：删除`NewOwnedBytes`这道固定门，照常按实际遍历计新增字节。常量不动：editdoc两处按它预扣（`terrain_schedule.go:93`、`:503`），固定提到8MiB时，32MiB trace的测试文档Doc份额8MiB被占满，R11/R14/R21一批editdoc测试报“历史容量不足”（已实测后撤回）。
- 遗留：193×193图维护时实际临时去重map约2.9MB，比editdoc预扣的2MiB多约0.9MB，在64MiB Doc份额内。要账实一致，可把上述两处预扣改为按布局算的实需；`terrain_schedule.go`是否与R89冲突请根判断，本轮未动。多根`OwnedUnionBytes`（≤16根，作者/水批路径）的同类门未动，本轮各图没撞。
- 结果：两图都能Open、出帧、截图（§5）。

## 5. plan-r0 12图前后

base＝ce4ef64 dev EXE（r86b-a-base）；最终＝本轮源（r86b-e-final，F177E9C7补拍r86b-f-f177，6D5C633C／0D736B6F补拍r86b-g-maxwater）。每图overview视图外，按`/v1/terrain`实算湿点另拍一张水视图：base拍最大湿区，最终拍离对象中心最近的湿区（避开R87b大幅跳转）。U/R＝`/v1/state`的unsupportedTotal／renderUnsupportedTotal（均<256，未截断，即全量）。“首次上传几何／ms”取产品日志该截图帧`draw_resources_prepared`的firstGeometry与耗时。

| 图 | base | 最终 | U/R | 水（湿点；画水视图的Water.Quads） | PRE2 draw／帧 | 首次上传几何／ms（overview） |
|---|---|---|---|---|---|---|
| dota | 出帧 | 出帧 | 1/64 | 956；373 | 183→192 | 321/375→76/65（余为RIBB 75条） |
| td | 出帧 | 出帧 | 1/1 | 无水 | 148 | 148/97→1/3 |
| busiwufu | 出帧 | 出帧 | 0/1 | 100737；340 | 208 | 208/133→1/2 |
| F177E9C7 | overview出帧；最大湿区撞R87b | 出帧 | 0/0 | 19460；375（近湿区） | 0–26 | 0/0→0/0 |
| 0F3A5842 | 不出帧（§4） | 出帧 | 0/17 | 28；54 | —→173 | —→1/2 |
| C39F6F4C | 不出帧（§4） | 出帧 | 0/17 | 无水 | —→170 | —→1/2 |
| 87D32F77 | 出帧 | 出帧 | 0/5 | 7721；900→355 | 1646 | 2008/1330→1/12 |
| 0D736B6F | 出帧 | 出帧（e-final近湿区撞R87b；g新进程最大湿区正常） | 0/42 | 2879；477→477 | 340 | 341/279→1/3 |
| 4913CAE9 | overview出帧；最大湿区撞R87b | 出帧 | 0/134 | 1835；76（近湿区） | 581→568 | 582/354→13/15 |
| 3F515EEB | 出帧 | 出帧 | 0/1 | 3986；565→197 | 1865 | 1862/1184→17/14 |
| 6D5C633C | 出帧 | 出帧 | 0/0 | 13561；624→624（g最大湿区） | 56 | 56/36→1/1 |
| B351B5BF | 出帧 | 出帧 | 0/44 | 3920；284→180 | 6→38 | 6/5→1/2 |

- 6D5C633C近湿区视图Water.Quads=0、截图是草地与石路：驱动的湿点只按水位与盘面高度比较，没算水类高度偏移与alias/native地面，该处在渲染器的原WaterCorner下本就是干的，不是漏画。
- 最终运行开图时间比base长（3F515EEB 113.9→223.3s），多出的时间全在`已常驻`到`冷能力清单`之间（sceneimport冷准备，3F515EEB 110→219s，481×481图41→67s），本轮改动不在该段，属机器负载波动。

### 5.1 renderUnsupported按原因（最终运行，共326条）

| 原因 | 条数 | 涉及图 | 地形上是否少画 |
|---|---|---|---|
| 附带消费者未实现：只缺声音（SND） | 244 | 4913CAE9 110、dota 39、0D736B6F 33、B351B5BF 22、0F3A5842 17、C39F6F4C 17、87D32F77 5、3F515EEB 1 | 否，模型照画，只是不出声 |
| 未显示只读单位／物品：sloc等编辑器标记 | 43 | dota 12、B351B5BF 12、4913CAE9 11、0D736B6F 8 | 否，原生游戏同样不画 |
| 未显示只读单位／物品：物编umdl显式为空模型 | 19 | dota 11、B351B5BF 8 | 否，原值即无模型（马甲／视野单位） |
| 模型事件资源未就绪：SplatData.slk缺FPL02/FPR02脚印行 | 6 | 4913CAE9 | 是，Huntress／MoonPriestess走动脚印不画 |
| 模型事件资源未就绪：SPN模型资源缺失 | 3 | 4913CAE9 | 是，事件触发的血／消散模型不画 |
| 模型事件资源未就绪：SPN子模型自身事件不注册 | 2 | dota、4913CAE9 | 是（V3政策，沿V2原注记） |
| 未画对象影子／ubersplat：shadowW/H非正 | 2 | B351B5BF（H03I） | 该单位无影子；原生多半同样不画 |
| 未显示作者对象 | 2 | dota（YTlb×3，Life0无Death序列，V3政策待原生证）、td（D001无任何消费者） | 是／否 |
| 模型源法线修复、模型源值替代 | 3 | busiwufu、4913CAE9、0D736B6F | 否，修复／白贴图后照画 |
| 单位动作兼容政策（无stand alternateex用默认动作） | 1 | 4913CAE9 | 否 |
| 附带消费者未实现：其它事件1＋声音 | 1 | 4913CAE9（BlackStagMale） | 该非可视事件不消费 |

base运行的同口径分类与此相同（0F3A5842、C39F6F4C各17条只缺声音在base已能读到）。R86运行（R81b并入前）4913CAE9前20条样本中有15条是单位因“PRE2完整候选超过预算”不显示；含R81b的ce4ef64起不再出现。没有“整类模型、整类地形或水不画”的原因；地形上实际少画的是：事件触发的脚印／血／消散模型11条（4913CAE9、dota），dota的YTlb预置死亡外观3个（V3政策），B351B5BF的H03I影子2个。

## 6. 交根排期（本轮未修）

| 项 | 数量／涉及图 | 说明 |
|---|---|---|
| R87b崖坡票据去重表满 | F177E9C7、4913CAE9最大湿区；0D736B6F近湿区（同进程第3个视图） | 相机大幅跳转后“崖坡cost：加法溢出”，renderBlocked且不自恢复；是否触发与该进程此前的相机历史有关（0D736B6F新进程跳最大湿区正常）。是本轮验证水面的主要阻碍；R87b并入后建议补拍F177E9C7、4913CAE9最大湿区。 |
| editdoc荒芜去重预扣 | 已调度且边长>161的荒芜图 | `editdoc/terrain_schedule.go:93`、`:503`按2MiB预扣，193×193实需约2.9MB（§4）。改为按布局实算需动该文件。 |
| RIBB／天气／地面splat逐draw建几何 | RIBB每帧最多121条（87D32F77）、dota 75条 | 与PRE2同一模式，可按§3同法每页合并；splat在`ground_splat.go`（R89）。 |
| Water计数口径 | 全部有水图 | ActiveChunks含干块、GeometryCreated只是最近一笔维护，易误读为“水没画”；可加“本帧有水quad块数”（`render/types.go`，R89在改）。 |
| SplatData.slk缺FPL02/FPR02行 | 6条，4913CAE9 | 原生是否另有脚印表或缺行回落，需核原生；未核前脚印不画。 |
| SPN模型资源缺失 | 3条，4913CAE9（NightElfBloodHeroMoonPriestess.mdl、HumanBloodSmall0.mdl、NightElfDissipate.mdl） | 待核这三个路径在客户端MPQ里的实际名或扩展名。 |
| SPN子模型自身事件不注册 | 2条，dota、4913CAE9 | V3政策沿V2原注记，待原生证。 |
| 声音消费者 | 244条，8图 | 不影响画面，属音频。 |
| 观察层截图回执身份竞态 | 本轮4次（F177E9C7、C39F6F4C） | `observe/capture.go:174`“截图成功回执与请求身份或完成边沿不匹配”，同一请求隔2s重拍即成功；驱动`accept.py`未重拍时整图记失败。原因未查。 |
| 既有测试失败 | `TestR64PRE2SizeConsumersAndIdentity`两子项、`TestR41GamePRE2VisibilityConsumersAndIdentity/visibility_domain_source_and_physical_sharing` | 在ce4ef64原样（换回HEAD的三个文件）即失败，与本轮无关；分别报“采样工作报价不同 0 296”“Game模型缺少同源节点姿态定义”。 |

0F3A5842、C39F6F4C截图右侧大片暗区是点带0x4000／0x80边界旗、按原shade LUT第3行着色（`render/terrain_shade.go:318`），区内树木仍可见，属原生边界暗化，不是缺画。

## 7. 改动文件

- `internal/render/pre2_material.go`：`preparePRE2Page`整页合并几何；`pre2GeometryRef`加`first`；`appendPRE2Run`的Run带`FirstIndex`。
- `internal/war3/blight/topology.go`：`NewOwnedBytes`删固定工作区门。常量`OwnedUnionWorkspaceBytes`不变。
- `internal/render/pre2_gpu_contract_test.go`、`internal/render/pre2_visibility_r41_test.go`：按Ref找Run时同时比`FirstIndex`（同页多draw共用一个Ref）。
- 新增`internal/render/pre2_page_pack_r86b_test.go`、`internal/war3/blight/owned_pair_r86b_test.go`、本文档。
- 未动：R89所列文件、`cliff/state.go`、kaiju与gitlink、版本文件、`effectFrozenLimit`、PRE2 `MaxSnapshotBytes`。

## 8. 测试

只跑新增与直接受影响者；未跑整包、race、GPU矩阵。
- 新增：`TestR86bPRE2PagePacksDrawsIntoOneGeometry`（同模型两发射器：一页一次`CreateGeometry`；逐draw按Run的FirstIndex取回顶点与draw自有quad相同；在途旧页几何不改写、不提前退休；复用首页时旧整页几何退休），`TestR86bNewOwnedBytesLargeLayoutPair`（193×193布局前后对去重工作区>2MiB时仍返回真实新增字节）。均通过。
- render PRE2相关（给R55、R63–R67从MAIN tmp复制只读期望表到worktree tmp后运行）：R13（除需显式Vulkan门的GPU项）、R55、R56、R58–R61、R63、R65–R67、R81b、R86两项、R41其余子项通过；R64两子项、R41一子项为§6所列既有失败；`-run`正则顺带选中的R62（模型组平均，非PRE2）因缺期望表失败，未处理。
- `go test ./internal/war3/blight`通过；editdoc `-run 'Schedule|Maintenance|Blight|TerrainPlan|R11|R14|R21'`与`'Blight|Brush'`通过。
- `go build ./internal/... ./cmd/...`、改动文件`gofmt -l`为空、`go vet ./internal/render ./internal/war3/blight`无告警。

## 9. 运行与证据

产物在`bin/0.17.52/acceptance/<run>/`（summary.json与png），产品日志在`tmp/r86-accept/work/<run>/`。驱动用根的`accept.py`加临时包装`tmp/r86-accept/accept_full.py`（记全量unsupported、按`/v1/terrain`算湿点加水视图、截图身份竞态重拍一次）；汇总脚本`tmp/r86-accept/r86b_report.py`。tmp与bin不入库。

| run | EXE | 内容 |
|---|---|---|
| r86b-a-base | ce4ef64 | 12图base |
| r86b-b-diag | ce4ef64＋PRE2打包＋editdoc返回点行号（临时） | 定位§4门在`terrain_schedule.go:102` |
| r86b-c-blight | 本轮早期源（荒芜常量8MiB试改，已撤回） | 0F3A5842、C39F6F4C修正后出帧；F177E9C7最大湿区撞R87b |
| r86b-d-near | 同上 | F177E9C7近湿区画水375 quad |
| r86b-e-final | 最终源 | 12图 |
| r86b-f-f177 | 最终源 | F177E9C7补拍（截图竞态重拍后ok） |
| r86b-g-maxwater | 最终源 | 6D5C633C、0D736B6F最大湿区补拍 |
