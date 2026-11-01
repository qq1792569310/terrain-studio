# R85f：开图默认视图与关闭地图天气后计数归零

起点dae6767（MAIN），分支codex/r85f-default-view，单个检查点提交。版本文件、accept.py、冻结gold与夹具未动。

## 1. 默认视图全黑的原因

复现：HEAD dev EXE（`exe\ts-r85f-head.exe`，dae6767原样）开图，默认相机下：

| 图 | 默认相机 | 可见chunk／物体 | 画面 |
|---|---|---|---|
| DotA | 眼(0,−358.4,409.6)看(0,0,0) | 0／0，剔除1024 | 全黑，单色 |
| 4913CAE9 | 同上 | 0／0，剔除1152 | 天空穹顶内壁白、下方清屏黑，两色 |

原点附近地面高：DotA 768—896，4913CAE9 737.5—1161.75。眼高409.6在地面以下。

机制：
- 旧`fitTerrainCamera`取已发布地表的包围盒。带地形调度的图（RampReady、Scheduled）冷首帧还没有执行任何格，`GroundCell`全不可见，`terrainSurface`叶子padding为0，根包围盒是零盒。
- 零盒中心为原点、跨度0，`fitDistance`取下限512，眼落到(0,−358.4,409.6)，在DotA、4913CAE9原点附近的地面以下，地形与物体全被剔除。
- DotA没有天空模型，只剩黑色清屏。4913CAE9有BlizzardSky，以眼为中心画出穹顶内壁（白）和开口下方的清屏（黑）。

排除项（`probe-dota-1\`、`probe-2\`）：
- 同一相机改Near 16、Far 200000、距离×0.5、×0.25，仍全黑，可见chunk 0。
- 默认雾Mode 0（不显示）、光照开、正午，与远近裁剪、雾、光照、曝光无关。
- 同为距离544、俯角48.8°，只把目标z抬到896，两图都正常出图；目标z为0但眼抬到2825.4也正常。所以是眼在地面以下。

busiwufu、0541A0C1冷首帧包围盒正常，不黑，但按整图跨度取景：busiwufu距离15000，地形很小；0541A0C1（33×33）距离4300.8，地图缩在画面中间，约43%像素是图外黑。

## 2. 默认机位政策与改法

KKWE开图机位有现成实测，照做（`E:\_Project\war3\war3dll\work50_kkwe_launch_modes\notes\`）：
- `n6-map2-frame-trace.md` §2：map2地图VIEW `[1,0,0,0, 0.82904,0.55919,0,0.55919,-0.82904,0, -65.9848,1747.82629,0]`；`n4-map2-rawrt-states-pre2.md` §9（更正节）：开图初始VIEW即稳态VIEW，平移(0,−65.98,1747.83)。
- 解出右(1,0,0)、上(0,0.829,0.559)、前(0,0.559,−0.829)，眼约(0,−922.7,1485.9)，视线落在地面(0,0,118)：距离1650、俯角56°、朝北。
- map2为257×257，地图矩形±16384，唯一单位`sloc`在(0,0,118)（`n5-map2-scene-mcp.md`），眼正好在出生点正南上方。
- n4 §5与n7把同一矩阵的平移读成(−65.98,1747.83,0)，按此解出的眼z≈−977，在地面以下，不取。
- 与游戏相机默认一致：TargetDistance 1650、AOA 304°（即俯角56°）、FarZ 5000、NearZ 100（`work51_effect_creation_async\docs\03-追加-特效超距不渲染-范围与强制渲染.md`）。

V3开图机位：
- 距离1650、俯角56°、朝北（眼在目标正南），照上述证据。
- 目标取w3e点阵中心点（偶数边长取靠下一点）的实际地表位置。有崖坡资源时取`cliff.State.Point`的Position（含层级与坡道，逻辑冷态也有效）；无崖坡资源时取w3e作者高度。**V3政策，待原生证**：map2上点阵中心、世界原点与出生点重合，分不出原生取的是哪一个。
- FOV 45°、Near max(1, 距离×0.0001)＝1、Far 30000，保持现有V3默认（Far见R85c），不照KKWE实测（竖直约34.6°、100、5000）。
- 同Doc恢复照旧沿用原camera，不重新取景。
- 平地上屏幕上沿射线俯角33.5°，着地视深约2290，远小于Far，整屏是地形。

改动：
- `internal/app/view_controls.go`：删`fitDistance`，加`DefaultCameraDistance=1650`、`DefaultCameraPitch=56`。
- `internal/app/camera.go`：`defaultCamera(target)`按上述机位出相机；`FitCamera`取中心点作者高度；`fitTerrainCamera`取中心点实际地表位置，不再读已发布地表。
- `internal/app/controller.go`：`install`里的调用去掉surface参数，一行。

## 3. 关闭地图天气后计数归零

原因（`internal/war3/weather/regions.go`，本轮未改）：
- Add按类别（效果id首字母R、S、F或W、其他）复用格内发射器，只加引用；Remove与Enable按区域自己的EffectID找发射器。
- 同一格里同类别、不同id的两个区域共用先建的发射器。后一个区域Remove按自己的id找不到（`effect_id_not_found`），引用不减。区域全部移除后这些发射器引用仍大于0，留在格里。按代码只有这种情形会在区域全移除后留下发射器。
- 4913CAE9有全图SNbs与7个区域天气，关闭后剩7个发射器，具体是哪几格、哪几个id未逐格核对。关闭又恢复了打开前的宿主（门关、owner不步进），所以冻结。门关时Freeze不输出发射器，画面不受影响。
- R85e §4.4写的“Remove后退役发射器仍在排空”不符代码：引用归零的发射器在Remove里当场移出。

改法（只改`internal/app/map_weather.go`，`weather_runtime.go`与weather包未改）：
- `mapWeatherSaved.created`：打开预览时天气系统为nil（此前没有显式weather建过）记为true。
- 关闭且created：不逐区域Remove，把系统全部发射器作为retired交渲染侧，关闭克隆与原系统，`effectDocument.weather`置nil，读面全部归零，含Initialized。
- 资源目录`Prepared.Weather`同样回到nil（`mapWeatherCatalog`）。若留下质量为0的空目录，之后显式Initial另选纹理相对质量会撞上PrepareWeatherResources“同scope不能隐式替换质量”。回到nil后与从未建过天气的图相同。此时渲染侧发射器全退役、profile全清，ProfileID从1重新分配不撞旧身份；旧帧天气输入按InputOrder判过期，不会发布。
- 关闭且非created：照R85d，移除这些区域并恢复打开前的宿主。
- 显式weather命令语义未改。预览建的系统在预览期间若又收到显式区域，关闭时一并丢掉；之后显式weather照首次规则需带Initial。

真实图实测（4913CAE9，开→关→开→关，每步即时与1.5秒后各记一次）：

| 构建 | 关闭后Weather读面 | 渲染侧 |
|---|---|---|
| HEAD | Initialized true，RegionCount 0，EmitterCount 7，AliveCount 5（第二次关为7），1.5秒后不变 | Emitters 0，LiveParticles 0 |
| 本提交 | Initialized false，RegionCount 0，EmitterCount 0，AliveCount 0，两次关都是 | 全0 |

两构建每次打开都是RegionCount 8、EmitterCount 815，1.5秒后AliveCount约6.0万—6.6万。

## 4. 测试

新增`internal/app/default_view_r85f_test.go`：
- `TestR85fFitCameraKKWEPose`：5×6点阵，中心点作者高度118。期望从n6 §2的VIEW平移(−65.9848, 1747.82629)按D3D观察矩阵换算，不从产品输出回填；另核目标、FOV、Near、Far与距离1650。
- `TestR85fColdScheduledFitTargetsGround`：17×17带地形调度的冷首帧夹具，前置核地表根为零盒；开图目标为中心点实际地表，眼高出目标不少于1300。
- `TestR85fMapWeatherCloseDropsPreviewSystem`：
  - 预览建的系统：打开后owner步进出粒子；关闭后读面全零，fx.weather与Prepared.Weather为nil，退役引用等于创建引用；重复关闭no-op；再开ProfileID从1分配，再关仍归零；显式weather不带Initial报错，带Initial（纹理相对质量1）可用。
  - 显式weather先建的系统：打开后区域2；关闭后系统保留，区域1，发射器数与门同打开前，不走owner步进。

旧测试只删被本轮取代的断言，新期望在新文件：
- `view_controls_r85c_test.go`的`TestR85cFitCameraFar`：删按跨度取景的眼高断言（12000与65×65两处），种子补点阵；保留Far、视深小于Far、眼距小于0.9×Far与`zoomAllowed`表。
- `map_display_r85d_test.go`的`TestR85dMapWeatherShowHide`：目录同步改用`mapWeatherCatalog`；关闭后的显式Add带Initial，因为预览建的系统已丢掉。

结果（日志在`bin\0.17.52\verification\r85f\logs\`）：
- `go build ./internal/... ./cmd/...`、`go vet ./internal/app/`通过，gofmt已过。
- `go test ./internal/app/ -run 'TestR85f|TestR85c|TestR85d' -count=1 -v`：全过，`test-app-r85f-2.log`。
- `go test ./internal/app/ -run 'TestR71|TestR41HostGamePRE2VisibilityLifecycle|TestControllerNavigation|TestControllerCamera|TestControllerViewport|Camera|Navigate|TerrainView|FogView' -count=1 -v`：全过，含R71天气5个子测试、R41两个子测试与相机、导航、视口、terrain view，`test-app-regress-2.log`。R41要用MAIN `tmp\r41-game-pre2-visibility-20261029`夹具，测试时在worktree `tmp\`下临时做了目录联接，不入库。
- 未跑：整包、race、GPU矩阵、accept.py全量。

## 5. 截图

`E:\_Project\war3\model\terrain-studio-kaiju-v3\bin\0.17.52\verification\r85f\`，1280×780，开图后默认相机：
- 修前`before\`：`exe\ts-r85f-head.exe`。天气对照在`before-weather\`。
- 修后`final\`：`exe\ts-r85f-final.exe`（本提交源码，见`exe\final-source-status.txt`），含4913CAE9天气开关序列。`after\`是中间构建fix1的同组截图，相机代码与final相同，以`final\`为准。
- 每个目录有`probe.json`与`*-default-state.json`。截图为`DotA open全英雄-default.png`、`4913CAE9AFE8-default.png`、`busiwufu_bas-default.png`、`0541A0C1C3E9-default.png`。

| 图 | 修前 | 修后 |
|---|---|---|
| DotA（129×129） | 全黑，1色，可见chunk 0 | 目标(0,0,896)，河道、崖岸、草地与树，184011色，chunk 31、物体60 |
| 4913CAE9（97×193） | 白与黑2色，chunk 0 | 目标(2048,0,1359.75)，雪松林、崖台与雪地，432029色，chunk 35、物体133 |
| busiwufu（321×321） | 整图远景，眼高11872，地形很小，chunk 2002 | 目标(−512,4096,−128)，可玩区北端石台，左侧与上沿是浮岛、雾与深渊布景（黑约13%），chunk 30 |
| 0541A0C1（33×33） | 地图缩在中间，约43%图外黑 | 目标(0,0,0)，地图铺满画面，只有上方两角在图外 |

## 6. 已知缺口

1. 目标取点阵中心是V3政策，待原生证。需KKWE在点阵中心、世界原点、出生点互不重合的图上取开图首帧VIEW，例如4913CAE9（中心(2048,0)）或busiwufu（中心(−512,4096)）。
2. FOV 45°、Near 1、Far 30000未照KKWE（竖直约34.6°、100、5000）。改FOV会连带所有未显式给FOV的截图，交根定。
3. busiwufu一类图的点阵中心在可玩区边上，开图一侧是布景空洞。地形能看清，但未必是作者想要的开图位置。
4. 默认视图由整图远景或退化机位变为近景：busiwufu可见chunk 2002→30，DotA、4913CAE9由0→31、35。用默认相机量开图或帧开销的数字（如R86i）前后不可比。
5. 打开前已有显式weather的系统，关闭仍逐区域Remove，跨id共享的发射器仍会留下。规则要求这一情形照原做法，未改。
6. 预览建的系统在预览期间收到的显式区域，关闭时随系统丢掉（按规则字面）。若要保留显式区域，需改判定，交根定。
7. accept.py未改。plan视图的目标、距离、俯角与Near、Far都由驱动显式给出，只有FOV沿用当前相机（仍为45°），不受本轮影响。驱动的默认距离1650、俯角56°与新开图机位相同。
8. R85c §2.2的取景公式、R85d §3与§6第3条的关闭语义、R85e §4.4的原因说法由本文件取代，旧文件未改。
