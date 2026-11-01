# R86c：截图回执竞态、荒芜预扣按图尺寸、RIBB／天气／贴地splat几何按页合并

2026-11-01。分支codex/r86c-capture-pack（worktree `tmp/wt/r86-open-budget`），基于MAIN 49e4f78（含R86b、R87b、R79b、R89）。实际阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 1. 结论

| 项 | 结论 |
|---|---|
| 截图回执竞态 | 根因在产品：控制器先发布新采样序号（`/v1/state`可见），renderer到`PrepareModelFrame`入口才推进绑定下限；其间请求截图，renderer把该已发布序号的帧绑给截图，观察层按已发布序号核回执即判“完成边沿不匹配”。修为renderer绑定下限取“自身边界”与“控制器同锁内已发布序号”较大者。同一压力驱动两图共120次截图：修复前失败7次（都是`sample==after`），修复后0次；accept.py原流程再拍40张，0失败。 |
| 荒芜预扣 | `editdoc/terrain_schedule.go`两处固定2MiB改为按本图布局算的前后对去重工作区上界`blight.State.PairWorkspaceBytes()`：193×193为3040768B，17×17为38400B。 |
| 几何按页合并 | RIBB、天气、贴地splat同R86b的PRE2：每页一份合并几何，Run带页内`FirstIndex`，同集合复用、否则整页换新。截图帧首次上传几何：dota 76→2、87D32F77 23→2、4913CAE9 21→2、td加雨雪19→2；截图逐像素差在帧间噪声量级。`render/frame.go`未改。 |

## 2. 截图回执竞态

### 2.1 现象与定位

- R86b各次运行共4次“截图成功回执与请求身份或完成边沿不匹配”，都在F177E9C7、C39F6F4C，隔2秒重拍即成。
- `observe/capture.go:173`的回执核对里，DocID、作者、相机、环境、运行态版本与renderer绑定时的条件一一对应，唯一不同源的是`identity.SampleSerial <= entry.afterSampleSerial`：
  - 观察层边沿`afterSampleSerial = max(Playback.LastSampleSerial, Render.ReadySampleSerial)`，取自请求前读的控制器状态；
  - renderer绑定下限`minimumSampleSerial = r.sampleBoundary`（`render/completion.go`），取自自身状态。
- 两者不同时推进。控制器每owner轮在`prepareModelFrame`里先把新采样N写进`c.playback`（`app/playback.go:379`，runtime路径；无runtime路径在`:400`），随后才是`prepareDNCFrame`（DNC两槽采样、工作区授信）和`r.PrepareModelFrame`；renderer在`PrepareModelFrame`通过owner/scope/序号检查后才把`sampleBoundary`设为N（`render/model_sample.go:110`）。这段时间里State已显示`LastSampleSerial=N`，renderer边界仍是N−1。此时请求截图：观察层记边沿N，renderer记下限N−1；下一帧采样正是N，N>N−1被绑定，回执SampleSerial=N不大于N，观察层判失败。
- 探针（`tmp/r86-accept/probe_settle.py`，F177E9C7静置，每2秒读一次`/v1/state`，共150次）：116次（77%）`LastSampleSerial = ReadySampleSerial+1`，即读到时控制器已发布、renderer尚未完成本采样。领先一号是常态；其中只有“已发布、尚未进Prepare”这一段会触发竞态，命中率取决于这一段占owner轮的比例（下面压力实测约6%）。
- 诊断EXE（`ts-r86c-diag.exe`，只把`capture.go:174`的失败消息补上`identity.SampleSerial`、`afterSampleSerial`和各身份项比较结果，已还原）在压力驱动下复现，全部失败都是`sample==after`，其余身份项全为true，例如`sample=42981 after=42981 doc=true rev=true cam=true env=true sim=true`。

### 2.2 修法

- `render/completion.go`新增`RequestCaptureAfter(req, after)`：`minimumSampleSerial = max(r.sampleBoundary, after)`；原`RequestCapture(req)`等于`RequestCaptureAfter(req, 0)`，renderer直接调用方（各GPU/CPU测试）行为不变。
- `app/controller.go` `RequestCapture`在已持的读锁内传`clock.lastSerial`（即State里的`LastSampleSerial`）。
- 正确性：观察层边沿取自请求前的State，控制器`lastSerial`单调不减（含恢复路径`recovery.go:1236`取较大值），`ReadySampleSerial ≤ sampleBoundary`；故边沿 ≤ 请求时的`lastSerial` ≤ 新下限 < 绑定帧SampleSerial，观察层核对必过。
- 活性：已发布的N帧不再绑定，下一采样N+1绑定，最多晚一个owner轮；pending scope期间同序号重送也只是多等到下一新序号。
- 未改观察层核对，也未在驱动侧加重试。

### 2.3 验证

- 单测`TestR86cCaptureAfterPublishedSample`（`render/capture_after_r86c_test.go`）：已发布采样N而renderer未进Prepare(N)时，同时挂一个只按renderer边界的请求和一个带after=N的请求；前者绑到N帧（回执落在已发布采样上，即原失败形态），后者跳过N帧、绑N+1，回执SampleSerial严格大于N。
- 压力驱动（`tmp/r86-accept/capture_stress.py`，同accept.py的Client）：每图60次截图，偶数轮相机在对象包围盒中心与四象限中心轮转（远距大跳）、settled后固定等1.5秒再拍（accept.py同序），奇数轮原地连拍、随机等0–50ms；种子、图、次数前后相同。
- accept.py连续截图：`plan-r86c-capture.json`两图各20个视图（overview与近对象交替），走accept.py原`shoot`→`capture`，修复后EXE不带任何重拍。

| 运行 | EXE | 图 | 截图 | 完成 | “完成边沿不匹配” |
|---|---|---|---|---|---|
| r86c-c-diag（压力驱动） | 修复前（诊断） | F177E9C7 | 60 | 57 | 3（i=13、28、37） |
| | | C39F6F4C | 60 | 56 | 4（i=11、39、41、47） |
| r86c-d-fix（压力驱动） | 修复后 | F177E9C7 | 60 | 60 | 0 |
| | | C39F6F4C | 60 | 60 | 0 |
| r86c-e-accept（accept.py） | 修复后 | F177E9C7 | 20 | 20 | 0 |
| | | C39F6F4C | 20 | 20 | 0 |

修复前7次失败中5次在原地连拍（奇数轮），2次在相机远跳＋1.5秒后（偶数轮），都是`sample==after`。修复后两种驱动共160次截图无一失败，accept.py未加任何重拍。

## 3. 荒芜预扣按图尺寸

- `editdoc/terrain_schedule.go`两处按`blight.OwnedUnionWorkspaceBytes`（固定2MiB）给荒芜`NewOwnedBytes`去重工作区预扣：维护逐块`preflightDocWorkspace`（原`:93`）与候选总预检`preflightTerrainCandidate`的Doc份额（原`:503`）。该工作区只由布局决定，193×193前后对实需约2.9MiB（R86b已量），2MiB不足；17×17测试图只需37.5KiB，2MiB多扣。
- 改法：`war3/blight/topology.go`新增`(*State).PairWorkspaceBytes()`＝同布局前后对两状态头、两份meta根、两份块根全不共享时之和，与`ownershipWorkspace`同式（抽出`metaWorkspaceBytes`、`chunkWorkspaceBytes`共用）。两处预扣改为`r.blight.PairWorkspaceBytes()`。`OwnedUnionWorkspaceBytes`常量保留，仍用于多根`OwnedUnionBytes`门。
- 测试：`TestR86cPairWorkspaceBytesFollowsLayout`核193×193＝3040768B、17×17＝38400B，等于四根全不共享的`ownershipWorkspace`，且共享meta根的COW对严格小于它。editdoc `-run 'Schedule|Maintenance|Blight|TerrainPlan|R11|R14|R21|Brush|Budget'`通过；其中`MaxTraceBytes=1024`的“小候选拒绝”仍拒（Doc份额256B < 38400B）。
- 遗留：多根`blight.OwnedUnionBytes`（≤16根，复合笔刷、held根报价、水批）仍按固定2MiB门拒绝。193×193图只要两个不同块根即约2.9MiB，返回`CapacityExceeded`；改它需同时改`TerrainRootsWorkspaceBytes`（`editdoc/terrain_plan.go:126`、`:203`）与`terrain_water_batch.go:205`的预扣，超出本轮两处，列入§7。

## 4. RIBB／天气／贴地splat几何按页合并

- 原状：三族都按draw内容hash在页上逐个`CreateGeometry`（每份顶点、索引各一次vkAllocateMemory）。RIBB strip随节点运动每帧重算、天气粒子每帧换位置，hash几乎全换，每页每帧约draw数份几何；RIBB非空strip每帧最多121条（87D32F77）。splat网格形状稳定，但原只对可见draw惰性建几何，相机移动露出新splat就新建。
- 改法（同R86b PRE2）：本页全部draw按冻结顺序合成一份几何，顶点相接、索引按页内顶点基址改写，页表项记`first`，SceneDrawRun带`FirstIndex`。`ribbon.vert`、`pre2.vert`（天气共用）、`groundimage.vert`都不读`gl_VertexIndex`（只有`model.vert`读）。每draw仍单独DrawIndexed，RIBB的triangle strip不跨draw相连。draw集合与页上完全相同即原样复用；否则退休整页旧几何（共用一个Ref，退一次）后整页新建。每页每帧每族最多一份几何。
  - RIBB（`render/ribbon_material.go` `prepareRibbonPage`）：`ribbonGeometryRef`加`first`；`ribbonRenderByteLimit`（64MiB）峰值门仍按“已持＋本页新增”核，复用时新增记0，换新时记整页（原只记新hash，现更保守）；实测最大一页是87D32F77的7354顶点、5742索引，约0.8MB，离门很远。原逐几何失败回滚随之去掉（只剩一次CreateGeometry，失败时页已清空，下帧整页重建）。
  - 天气（`render/weather_material.go`）：`appendWeatherRuns`先`packWeatherPage`整页打包再出Run，同hash只收一次。
  - 贴地splat（`render/ground_splat.go`）：`appendGroundSplats`先`packGroundSplatPage`，收本帧全部splat网格（含视锥外与水上），使相机移动不触发重建；可见性仍在`appendGroundSplatRun`逐draw剔除；`appendWaterGroundSplats`沿同页映射。代价是页几何含视锥外网格，上限由`groundSplatCapacity`与每网格cell上限约束，同CPU侧已持网格正文。
- `render/frame.go`未改：三处调用位置与顺序原样。
- 测试：`render/page_pack_r86c_test.go`三个单测（RIBB、天气、splat）核一页只登记一份几何、每draw经FirstIndex取回的段逐项等于自有正文（`pagedDrawMatches`）、同集合不登记不退休、换集合退休旧整页。旧测试中按`run.Geometry == ref`定位本draw的地方补上`FirstIndex`、按页内段核几何：`ribb_visibility_r42_test.go`（`R42TestInspectPacket`，R53经它）、`ribbon_gpu_contract_test.go`（`R16TestInspectPacket`）、`ground_splat_r84_test.go`、`ground_water_r89_test.go`。

实测（同一计划、同机先后两进程；“首次上传几何／ms”取产品日志该截图帧`draw_resources_prepared`的firstGeometry与耗时，每份几何为顶点、索引两次分配）：

| 图／视图 | 修复前 首次上传几何／ms | 修复后 | 本帧计数（修复后） |
|---|---|---|---|
| dota tree-day | 76／51 | 2／7 | PRE2 196、RIBB strip 75 |
| dota overview-day | 76／46 | 2／4 | PRE2 259、RIBB strip 75 |
| 87D32F77 overview-day | 23／24 | 2／17 | PRE2 1650、RIBB strip 127（layer run 133） |
| 4913CAE9 overview-day | 21／25 | 2／14 | PRE2 601、RIBB strip 14、动态splat 59（网格复用14） |
| td 加雨雪 weather-a | 19／22 | 2／5 | 天气run 18、存活粒子364、PRE2 148 |
| td 加雨雪 weather-b | 19／16 | 2／25 | 天气run 18、存活粒子360 |

- 修复前dota每帧75个RIBB strip各新建一份（76＝75＋PRE2整页1），4913CAE9为20条strip＋PRE2整页1，td天气为18个run＋PRE2整页1；修复后每族每页一份（2＝RIBB或天气1＋PRE2 1）。修复前87D32F77的23小于其121条strip，是静止strip的hash跨帧不变、旧逐hash表命中；改为整页后只要集合有一项变就整页重建，上传字节随整页正文增加，分配次数降到每族每页一次。毫秒列受机器负载影响，只作参考。
- td天气：`tmp/r86-accept/pack_measure.py`在对象中心1200×1200原矩形加RAlr、SNls（各9格9个发射器），开管理器门、按owner步进；修复前后都是18个run。
- 截图对比（同视图前后两进程）：dota、4913CAE9、td天气的逐像素差均值0.02–1.07，与同进程相邻两帧的差（td 0.79–0.93）同量级；87D32F77为1.53，差异集中在一处旋转阴阳特效，裁图（`bin/0.17.52/verification/r86c-capture-pack/87D32F77-crop-before-after.png`）显示是同一特效的不同动画相位，未见缺块或错连。

## 5. 改动文件

产品：
- `internal/render/completion.go`：新增`RequestCaptureAfter`，绑定下限取`max(sampleBoundary, after)`；`RequestCapture`转调它（after=0）。
- `internal/app/controller.go`：`Controller.RequestCapture`同读锁内传已发布`lastSerial`。
- `internal/editdoc/terrain_schedule.go`：两处荒芜预扣改为`r.blight.PairWorkspaceBytes()`。
- `internal/war3/blight/topology.go`：新增`PairWorkspaceBytes`及`metaWorkspaceBytes`、`chunkWorkspaceBytes`（`ownershipWorkspace`改用它们，算式不变）。
- `internal/render/ribbon_material.go`、`internal/render/weather_material.go`、`internal/render/ground_splat.go`：几何按页合并。

测试：
- 新增`internal/render/capture_after_r86c_test.go`、`internal/render/page_pack_r86c_test.go`、`internal/war3/blight/pair_workspace_r86c_test.go`。
- 修改`internal/render/ribb_visibility_r42_test.go`、`ribbon_gpu_contract_test.go`、`ground_splat_r84_test.go`、`ground_water_r89_test.go`（按Ref＋FirstIndex定位、按页内段核几何）。

未动：`render/frame.go`（R85b）、`war3/cliff/state.go`（R87c）、光照／DNC文件（R89b）、`observe/`、`third_party/kaiju`、版本文件。

## 6. 测试

只跑新测试与直接受影响的旧测试；未跑整包、race、GPU矩阵。

- 新测试全部通过：`TestR86cCaptureAfterPublishedSample`、`TestR86cRibbonPagePacksStripsIntoOneGeometry`、`TestR86cWeatherPagePacksDrawsIntoOneGeometry`、`TestR86cGroundSplatPagePacksMeshesIntoOneGeometry`、`TestR86cPairWorkspaceBytesFollowsLayout`。
- render打包相关（`-run 'R86c|R16|R42|R43|R44|R53|Ribbon|RIBB|Ribb|R84|R89|Weather|R71|Splat|GroundWater|R30|R31|R34|R36'`）：R84、R89、R53、R71、R16各项、R30/R31/R34/R36通过。R53、R71需夹具：把主目录`tmp/`下R42、R43、R44、R53、R71的期望文件复制到worktree `tmp/`同路径，并设`TERRAIN_V3_R71_EXPECTED_PATH`、`R53_ALPHA_EXPECTED`。
- render截图／恢复（名字含Capture或Recovery的CPU测试，共22项）：除R77（缺“已审计的R77独立输入绝对目录”环境）外全部通过。
- 旧基线失败（三个改动文件换回HEAD后同样失败，与本轮无关）：R42三个子项、R43两个子项、R44、R45四个子项，均为“Game模型缺少同源节点姿态定义”、“R44独立CPU-r1来源不同”或“R45原生报价不等事前夹具”；observe的R15 `MCP schema未限定Special/action独占`。
- 最终源上把以上render两组合并复跑一次（`test-render-final.log`）：38项通过，失败只有R77（环境）与R42—R45（旧基线）。
- observe整包：除上述R15外37项通过。
- editdoc `-run 'Schedule|Maintenance|Blight|TerrainPlan|R11|R14|R21|Brush|Budget'`通过；blight整包通过。
- `go build ./internal/... ./cmd/...`通过；改动文件gofmt干净；render、app、blight的vet无输出，editdoc的vet只有本轮未动的special文件4处composites提示。

## 7. 交根

- 多根荒芜门：`blight.OwnedUnionBytes`（`editdoc/terrain_plan.go:223` held根报价、`:1107`复合笔刷，`terrain_water_batch.go:214`水批）仍按固定2MiB拒绝；193×193图两个不同块根即约2.9MiB，返回`CapacityExceeded`，影响大图上的复合笔刷与水批编辑。改法同§3，需连同`TerrainRootsWorkspaceBytes`的固定预扣一起按布局算。
- 预扣随图变大：本轮实跑的已调度图最大是193×193（3040768B）；321×321、353×353、481×481三图未启用地形调度，不走这两处预扣。若以后启用，481×481的前后对预扣约18MiB（Doc份额64MiB），编辑预检会比原来更早报“历史容量不足”，那是按实需记账的结果。
- R42—R45在HEAD即失败（节点姿态定义、CPU-r1来源、原生报价夹具），本轮只顺带把R42的`R42TestInspectPacket`改成按页内段核对；这批测试本身的修复需另排。
- 设定外现象（未定位，未改）：修复前诊断EXE第一次压力运行（r86c-a-diag，随机远跳）里，F177E9C7打开后180秒内没等到settled、C39F6F4C在第5次远跳后180秒内没等到新帧，均无错误日志；当时同机在跑editdoc测试。之后同EXE的探针与两轮轮转压力都未复现。若R87c压力场景见到同类“长时间不出新帧”，可对照。
- 夹具：R42/R43/R44/R53/R71期望文件只存在于主目录`tmp/`，worktree里跑需复制并设环境变量（见§6）；根在MAIN跑无此问题。

## 8. 运行与证据

EXE与日志在`bin/0.17.52/verification/r86c-capture-pack/`（`exe/ts-r86c-diag.exe`＝MAIN 49e4f78仅加诊断失败消息，`exe/ts-r86c-fix.exe`＝本轮源；`drv-r86c-*.log`、`test-*.log`）；截图与summary在worktree `bin/0.17.52/acceptance/r86c-*`；进程日志在worktree `tmp/r86-accept/work/r86c-*`。驱动脚本`capture_stress.py`、`probe_settle.py`、`pack_measure.py`、`pack_report.py`及计划`plan-r86c-capture.json`、`plan-r86c-pack.json`、`plan-r86c-weather.json`在worktree `tmp/r86-accept/`，均为临时物，不入库。

| 运行 | EXE | 内容 | 结果 |
|---|---|---|---|
| r86c-a-diag | 诊断 | 随机远跳压力（首版驱动） | 两图各卡一次settled超时，见§7 |
| r86c-b-probe | 诊断 | F177E9C7静置探针 | 150读中116次LastSampleSerial=Ready+1 |
| r86c-c-diag | 诊断 | 轮转压力，两图各60 | 7次失败，均sample==after |
| r86c-d-fix | 修复 | 同上 | 0失败 |
| r86c-e-accept | 修复 | accept.py，两图各20视图 | ok，40张 |
| r86c-f-pack-before | 诊断 | dota、td、87D32F77、4913CAE9 | td加天气seed数不符（驱动问题），其余三图有数 |
| r86c-g-weather-before | 诊断 | td加雨雪两视图 | ok |
| r86c-h-pack-after | 修复 | 同f | ok |
| r86c-i-weather-after | 修复 | 同g | ok |

诊断EXE构建时`internal/observe/capture.go`临时改过失败消息，构建后即用`save/capture.go.orig`还原，`git diff`确认observe无改动。
