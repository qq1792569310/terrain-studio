# R85d：地图雾取值、光照开关与地图天气预览

起点9e949bf（MAIN，含R85c、R86c及R41—R44测试修正），分支codex/r85d-map-display。检查点1为55c3b5a（代码与测试），本文件与截图在检查点2。版本文件未动。

## 1. 根的裁决

1. 日夜时钟自动走：不做，只保留小时可调，默认正午。
2. 地图天气：做成显示开关，默认关；打开后按地图数据建预览天气。
3. 光照开关：terrain.view加开关，默认开，接`EnvironmentState.LightingEnabled`。
4. 地图雾坏值：不阻断开图，MapFog记为不可用并记诊断，只有`FogSource=map`时报错。
5. GUI：不做，只走HTTP和MCP。
6. 地图雾取值：w3i勾选地形雾时取w3i五值，否则取TerrainZFog链。标为V3政策，待原生证。

## 2. 依据与静态核对（只读真实图，不做新的原生取证）

### 2.1 原生依据（work37，只读）

- docs/369：w3i雾五值在Game.dll里没有渲染消费者。游戏内的雾只来自设置文件、war3mapMisc.txt或`SetTerrainFogEx`。
- docs/368 §10.1：`SetTerrainFogEx`的颜色是0xFFRRGGBB，各分量×255。
- docs/60 C2、docs/385：天气只能由脚本`AddWeatherEffect`建立，没有从W3I／W3R自动创建的路径。WE侧的CWeatherArea只在编辑器路径上。

### 2.2 w3i五值与war3map.j的SetTerrainFogEx

样本是plan-r0加testmaps\rpg中勾选地形雾的图，探针读w3i和war3map.j，五个字段逐一相同。

| 图 | w3i（style／start／end／density／BGRA） | war3map.j |
|---|---|---|
| 0D736B6F | 0／3000／5000／0.5／[0 0 0 255] | `SetTerrainFogEx(0, 3000.0, 5000.0, 0.500, 0.000, 0.000, 0.000)` |
| 3F515EEB | 0／5000／25000／1／[128 128 128 255] | `SetTerrainFogEx(0, 5000.0, 25000.0, 1.000, 0.502, 0.502, 0.502)` |
| 87D32F77 | 0／0／20000／1／[128 128 128 255] | `SetTerrainFogEx(0,0.0,20000.0,1.000,0.502,0.502,0.502)` |
| 弓箭手小塔防 | 0／1／99999／0.1／[0 0 0 255] | `SetTerrainFogEx(0, 1.00, 99999.00, 0.100, 0.000, 0.000, 0.000)` |
| 3A281DE1 | 0／5000／10000／100／[255 255 0 255] | `SetTerrainFogEx(0, 5000.0, 10000.0, 100.000, 0.000, 1.000, 1.000)` |

彩色样本3A281DE1确认了字节序：参数r、g、b依次取FogBGRA的第2、1、0字节÷255。3F515EEB和87D32F77中的0.502＝128/255。

### 2.3 地图天气的矩形

- **区域天气。** 4913CAE9的w3r有7个带天气id的区域：#4、#16、#30、#144、#145、#153、#160。WE在`CreateRegions`里对每个区域生成`set we = AddWeatherEffect( gg_rct_X, 'id' )`和`call EnableWeatherEffect( we, true )`，按w3r文件序。矩形就是区域矩形。
- **全图天气。**

| 图 | w3i天气 | main里的调用 | w3e整图 | 相机边界 |
|---|---|---|---|---|
| 4913CAE9 | SNbs | `AddWeatherEffect( Rect(-4096.0,-12288.0,8192.0,12288.0), 'SNbs' )`，在`CreateRegions`之前 | [-4096 -12288 8192 12288] | x −2816..6912 |
| 556C228A | RAlr | `Rect(- 8192.0, - 8192.0, 8192.0, 8192.0)` | [-8192 -8192 8192 8192] | ±7680／±7936 |

  两张图的全图天气矩形都是w3e整图（`CenterX/Y`到`Center+(W−1,H−1)×128`），不是相机边界或可玩区。9632A935、CC3E37FE的w3i也有全图天气，但脚本里找不到全图`AddWeatherEffect`（疑为脚本经过处理），本轮不另行处理。

## 3. 实现

- **`internal/war3/w3r/regions.go`（新）。** 只读版本5和7，布局与HiveWE `regions.ixx`相同。只取矩形{left, bottom, right, top}、名字、创建序号、天气id；环境音、颜色、阻挡相机、小地图颜色只跳过，留给R93再扩。
- **`internal/sceneimport/map_display.go`（新）。**
  - `mapFog`：勾选地形雾时取w3i五值，否则取TerrainZFog链。失败时记`Unsupported{TypeID:"MapFog"}`，开图照常。
  - `mapWeather`：全图天气在前，用w3e整图矩形；区域天气按w3r文件序。w3r读坏时记`Unsupported{TypeID:"MapWeather"}`。
  - `resources.go` `prepareEnvironment`里，原来`terrainFog()`失败即返回错误的几行，改为调这两个函数。
- **`internal/app/map_weather.go`（新）。**
  - worker上`prepareMapWeather`按条目备好天气纹理资源（`PrepareWeatherResources`）。
  - 控制器上`acceptMapWeather`经运行态`applyMapWeather`：在天气系统克隆上依次Add＋Enable，再开宿主（开门、呈现全部格、owner自动步进），全部成功才换入。关闭时移除这些区域，恢复打开前的宿主输入。
  - 推进Simulation版本，不推进环境版本，复用terrain.view的memo。
  - 种子`mapWeatherSeed(条目, 发射器)`固定派生。天气系统未建时以EmptyPoolSeed 0、纹理相对质量0建立。
- **app其它。**
  - `TerrainViewControl`增`Lighting`、`ShowMapWeather`；ShowMapWeather只能单独提交。
  - `resolveFogSource`多一个“地图雾是否可用”参数。
  - 读面TerrainView增`MapFogOrigin`、`Lighting`、`MapWeatherCount`、`ShowMapWeather`；Weather增`MapWeatherShown`。
  - `weatherDocument`增`mapHandles`、`mapSaved`，暖恢复随克隆保留。
- **`observe/terrain_view.go`。** 至少一项的检查加Lighting和ShowMapWeather。

## 4. 测试

环境：`GOTMPDIR`为`cygpath -aw`绝对路径；按docs/CONSTRUCTION-PLAN.md“最近验证”行设R53、R67、R71、R72事前冻结路径和R76输入目录。另有两个夹具按固定相对路径找，已临时复制进worktree tmp：render的R71表固定找`tmp\r71-native-weather-20261030\b`，R41表找`tmp\r41-game-pre2-visibility-20261029\a`。

- `go build ./internal/... ./cmd/...`、`go vet`（app、sceneimport、observe、w3r）：通过。
- `go test ./internal/app/ -run 'TestR85d|TestR85c|TestR71|TestR41…|TestR16…|TestR33…|FogView|R67|TerrainView|Camera' -v`：
  - 通过：`TestR85dLightingAndFogAvailability`、`TestR85dMapWeatherShowHide`。后者用R71真实天气夹具，覆盖打开→重复打开no-op→关闭恢复宿主→显式weather照常。
  - 通过：R85c三项、R71、R7、R67和相机旧测试。
- 根点名的三项（夹具TerrainZFog Style为空）：
  - `TestR16ControllerRibbonDOOLifecycleHistoryAndSaveBoundary`：通过。
  - `TestR41HostGamePRE2VisibilityLifecycle`（在app包，不在render包）：已过开图，在`pre2_visibility_r41_test.go:345`“纯PRE2被制造GEOS ScalarState”失败。
  - `TestR33GameShoreStandSelectionAndRecovery`：已过开图，在`shore_stand_r33_test.go:438`“渲染失败重送重抽或重建”失败。
  - 核对：用`git archive 9e949bf`快照只把坏雾改为不阻断，R41、R33在同两处失败，R16通过。所以这两处是开图失败此前掩盖的既有问题，与本轮无关。快照已删。
- `go test ./internal/sceneimport/ -run 'TestR85d|TestR68|TestR72|TestR85b' -v`：全过。R68 `public_prepare_and_w3i_independence`按新规则改了断言（勾选时期望w3i五值和来源w3i），没有删。
- render `TestR85b`、`TestR85c`、`TestR71WeatherRendererConsumers`，w3r，observe，nativehost：通过。
- 未跑：GPU（`weather_r71_gpu_test.go`需根显式Vulkan门）、整包、race、R73（需`TERRAIN_V3_R73_EXPECTED_PATH`）。

## 5. 截图

`E:\_Project\war3\model\terrain-studio-kaiju-v3\bin\0.17.52\verification\r85d\r85d-4913CAE9-map-weather.png`，产品`terrain-studio-r85d.exe`在同目录。

- 开图读面：`MapWeatherCount=8`（全图SNbs＋7个区域），`ShowMapWeather=false`，`Lighting=true`，`MapFogOrigin=TerrainZFog`，`FogSource=none`。
- 打开ShowMapWeather后：`MapWeatherShown=true`、`RegionCount=8`、`EmitterCount=815`、`AliveCount≈63787`、`ManagerGate=true`、`UseOwnerStep=true`。
- 画面：目标为LRma区域“Annihilate Base3A”中心的地面（z＝1205.25），距离2600，俯角45°，全屏可见落雪。

## 6. 未完成与缺证

1. **缺证（V3政策）。** 地图雾取w3i五值、全图天气用w3e整图矩形、种子派生规则、预览呈现全部格，都只做了静态核对：2.2节5张图、2.3节2张图。原生运行时未取证。
2. **预览成本。** 4913CAE9打开后有815个发射器、约6.4万存活粒子。原生只呈现相机所在的格，预览呈现全部格。要省，可改为按当前相机格呈现，交根定。
3. **与显式weather的交互。** 天气系统未建时，地图天气会以EmptyPoolSeed 0建立它，之后显式weather不能再带Initial。关闭预览会恢复打开前的宿主输入，预览期间显式改过的宿主会被覆盖。显式命令本身语义未改。
4. **脚本经过处理的图。** 9632A935、CC3E37FE的w3i有全图天气，但脚本里没有对应调用。V3照w3i预览，原生是否真有全图天气未证。
5. **R41、R33后段失败。** 属既有问题，见§4，需另排。
6. 环境音、区域颜色等w3r其余字段留给R93。
