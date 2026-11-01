# R85c：显示项可调（雾、远裁剪、天空）与显示项清点

起点1fbea23（MAIN），分支codex/r85c-view-controls，worktree未提交，由根合并。版本文件未动。

## 1. 用户裁决

V3要的是渲染。小时、雾、天空、裁剪距离等是可调显示项，不是定死项。开图默认：正午、无雾、显示地图自身天空（未设天空为黑）、远裁剪30000。不静态执行war3map.j的JASS初始化状态。

## 2. 改动

### 2.1 雾

- `sceneimport/resources.go` `prepareEnvironment`：只改雾默认那几行（`terrainFog()`之后、DNC准备之前）。`terrainFog()`照旧逐键解析，失败照旧报错；结果存进新字段`Prepared.MapFog`（`sceneimport/import.go`），开图`Env.Fog`为零值，即无雾。
- `app/view_controls.go`（新）：
  - `TerrainViewControl.FogSource`取`none`、`map`、`custom`。none把Fog置零值；map取`MapFog`原值；custom必须带完整`Fog`。none或map同时带Fog正文、custom缺Fog、其它字符串都拒。只给`Fog`不给开关时，照R67整体替换。
  - `acceptTerrainView`在`planTerrainView`之前用`resolveFogSource`把none和map换成完整Fog，之后的no-op、CAS和`SetEnvironment`仍只走原Fog一条路。
  - 读面`TerrainViewSnapshot`增`MapFog`和`FogSource`。FogSource由当前Fog推出，不另存状态：Mode=None为none，与MapFog逐位相同为map，否则为custom。这样恢复、memo和`SameResources`不用多同步一份状态。地图雾的Mode不会是None（TerrainZFog Style余数只映射Linear／Exp／Exp2），所以推出没有歧义。自定义雾恰好等于地图雾时，读面显示map。
- `observe/terrain_view.go`：至少一项的检查加上FogSource和ShowSky。
- `planTerrainView`的逐位比较抽成`sameFog`，行为不变。

### 2.2 远裁剪与默认相机

- `app/camera.go`：`FitCamera`和`fitTerrainCamera`的Far改为`DefaultCameraFar=30000`。取景距离`fitDistance=min(max(512, 跨度×1.05), 15000)`，Near仍为`max(1, 距离×0.0001)`。
- 取法：
  - 眼在目标后上方`(0, −0.7d, +0.8d)`，俯角约48.8°，FOV 45°。
  - 屏幕上沿射线的着地视深＝0.8d×cos22.5°／sin(48.8°−22.5°)≈1.67d。d≤Far/2＝15000时约为25000，小于30000，整屏都是地形。
  - 眼到目标为1.063d≈15945，小于滚轮外推上限0.9×Far＝27000，还能外推。
- 256×256图：
  - 旧值d≈34406，眼到目标约36600，旧Far≈216000（随距离增长）。
  - 新值d＝15000，眼高12000，默认能看到地图中部约2万单位纵深，其余经平移或外推可见。
  - 宽高不超过112个点的图（如96×96格），取景距离不变。
- `camera.go:136`滚轮判断：原条件是`distance < 16 || distance > camera.Far*.9`。在新默认下不卡，因为冷开眼距不超过15945。但客户端把Far改到眼距以下时，原条件两个方向都拒，连拉近都不行。现改为`zoomAllowed`，只拦越界方向。
- 拾取：`app/input.go:42/46`射线长度用`camera.Far`。默认30000覆盖整屏地形；Far改小后，超出部分本来也不画，拾取不到与画面一致。

### 2.3 天空

- `render/types.go`：`EnvironmentState.HideSky`。零值表示显示，所以未经terrain.view的环境和现有测试夹具照旧画天空。
- `render/sky.go`：HideSky时`prepareSkyFrame`不采样，`appendSkyRuns`不提交。状态写`Hidden=true`、`Draws=0`，不留上一帧的计数。
- app：`TerrainViewControl.ShowSky`；读面增`ShowSky`和`SkyModel`（可画天空的路径，空表示地图没有可画天空）。`planTerrainView`把ShowSky映成HideSky，同值为no-op。

## 3. 显示项清点

| 显示项 | 现状 | 调法 | 默认 | 本轮 |
|---|---|---|---|---|
| 日时 | 可调 | `terrain.view` `TimeOfDayHours`（0≤h<24） | 12 | 不变 |
| 日夜时钟是否走 | 定死不走：渲染和capture不推进日时（`render/types.go` EnvironmentState注释） | 只能逐次设小时 | 不走 | 未改，见§6 |
| 雾 | 本轮可调 | `terrain.view` `FogSource`或`Fog` | 无雾 | 本轮 |
| 天空 | 本轮可调 | `terrain.view` `ShowSky` | 显示地图天空 | 本轮 |
| 远／近裁剪、FOV、眼、目标 | 可调 | `/v1/camera` | Far 30000，FOV 45°，Near max(1, d×1e-4) | 改Far默认和取景距离 |
| 荒芜 | 可调 | `terrain.view` `ShowBlight`；GUI菜单 | 显示 | 不变 |
| 天气 | 可调 | `weather`命令Initial／Add／Enable／Remove／Host，按区域句柄开关 | 无：不读w3r，地图自带天气区域不会自动出现 | 未改，见§6 |
| 模型动画播放 | 可调 | `playback`命令Paused／Speed／GlobalElapsedMS及逐对象Sequence／FrameMS | 沿现状 | 不变 |
| 光照 | 定死开（`prepareEnvironment` `LightingEnabled:true`） | 无 | 开 | 未改，属R89c光照链，见§6 |
| 清屏色 | 原生黑常量 | 无 | 黑 | 对齐原生，不是显示项 |
| 战争迷雾 | 未实现 | — | — | 游戏状态，不在此列 |
| 画质、BLP上限、KKWE画质档、窗口大小 | 产品配置 | — | — | 不在此列 |

## 4. 测试

环境前缀同BRIEF-COMMON，GOTMPDIR在`bin\0.17.52\verification\r85c-view-controls\go-work`。

- `go build ./internal/... ./cmd/...`和`go vet`（app、observe、render、sceneimport）：通过。
- `go test ./internal/app/ -run 'TestR85c|FogView|R67|Camera|Navigate|BlightView|TerrainView|TestR41' -count=1 -v`：21个PASS。
  - 通过：新增的`TestR85cFogSource`、`TestR85cShowSky`、`TestR85cFitCameraFar`，以及R7、R67的terrain.view和相机旧测试。
  - `TestR41HostGamePRE2VisibilityLifecycle`失败，报“真实冷资源前置 TerrainZFog Style不是int32”。在MAIN 20227ca（不含本轮改动）同样失败，属既有问题。该测试的夹具在`MAIN\tmp`下，本轮临时复制到worktree的tmp，跑完已删。
- `go test ./internal/sceneimport/ -run 'TestR72|TestR68|TestR85b' -count=1 -v`：
  - 改写的两处旧断言通过：R68 `public_prepare_and_w3i_independence`和R72 `public_prepare_recovery_and_cold_source`。现在断言`MapFog`等于地图雾，开图`Env.Fog`为零值；断言没有删。
  - R72 `game_material_raw_identity_and_scope`失败：它读环境变量`TERRAIN_V3_R72_EXPECTED_PATH`指定的事前独立源，本环境未设，与本轮无关。
- `go test ./internal/render/ -run 'TestR85c|TestR85b'`：`TestR85cSkyToggle`和R85b两项通过。
- `go test ./internal/observe/ -run 'TestR85c|FogView|DNCTime|TerrainView'`：`TestR85cTerrainViewPresence`和R7、R67、R73的传输测试通过。
- `go test ./internal/nativehost/ -run 'BlightView|BlightUI'`：通过（TerrainViewSnapshot加了字段）。
- 未跑：`TestR73DNCEnvironmentOwner`（需`TERRAIN_V3_R73_EXPECTED_PATH`）、整包、race、GPU、产品截图。

## 5. 对验收驱动的影响（不改accept.py）

- 相机：`accept.py`的`camera()`已传Far 30000，与新默认一致。
- 雾：开图默认无雾。原来靠开图默认得到地图雾的视角（如plan-r0的overview-day）现在无雾。要看地图雾，在`view()`的control里加`"FogSource": "map"`。`fogOff`现在与默认相同，单独使用时是no-op；这与已有的`hour: 12`同属no-op，现驱动已能走通。

## 6. 未完成，交根

1. **日夜时钟走动。** 要每个tick产生环境代并重备DNC，碰R89c的DNC槽位，也和环境CAS冲突。建议另排；默认保持不走。
2. **地图自带天气区域（w3r）自动导入。** 这是新导入功能，不是开关。默认保持现状。
3. **光照开关。** 属R89c光照链。若要做，加`TerrainViewControl.Lighting`即可，默认开。
4. **TerrainZFog坏值仍阻断开图。** 雾默认不显示之后，坏地图雾是否应降级为“无地图雾”（记Unsupported，开图照常），由根裁定；R41夹具正是这种情况。不改则维持R68“高层坏值不回退”合同。
5. **GUI。** GUI只有荒芜菜单；雾和天空开关本轮只经HTTP和MCP。

## 7. 合并说明

- MAIN已到20227ca（R89c）。本轮`sceneimport/resources.go`只改`prepareEnvironment`里雾默认那3行（`p.MapFog = fog`，Env去掉`Fog: fog`），位于DNC准备之前。R89c若也改了这段，按行合并。
- 热点：`render/types.go`加一个字段；`render/sky.go`两处；`app/controller.go`一行（快照改调`terrainViewSnapshot`）。
