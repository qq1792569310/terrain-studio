# R71：完整Native天气视觉消费者

目标0.17.45，基线`bd6cd4bbc6ae7200310f730212c8befbc74e9030`。[根整批批复](../tmp/r71-native-weather-20261030/root/batch-approval-r0.json)已批准A22／B12／C22共56路径完整实施；计划与完整实现统一保存，验证由根集中执行。实际阶段／已验产品只见[唯一施工表](CONSTRUCTION-PLAN.md#当前状态)，R70及更早封存原件不改。

## 1. 完整范围与接口

以[已冻消费者合同](../tmp/r70-native-weather-20261030/a-consumer-contract-r0.md)、[A纯核及Observe计划](../tmp/r71-native-weather-20261030/a/a-kernel-plan-r0.md)、[B消费计划](../tmp/r71-native-weather-20261030/b/plan-r0.md)、[C资源宿主计划](../tmp/r71-native-weather-20261030/c/plan-r0.md)为详细依据。旧天气四叶已交，不再作为外部等待；本模块为显式有序Native运行输入→真实Weather.slk／纹理→区域／共享引用→完整运行→独立draw→高度派生／暖恢复／Save冷重放，不缩为Add-only或数学移植。

唯一公开操作为现Command的`Action="weather"`／`Weather *WeatherControl`，HTTP与MCP沿原单队列；只扩现state的Weather摘要，不新建查询服务、GUI、事件数据库或地图天气作者格式。四种typed正文Add／Enable／Remove／Host恰一：Add给RectNative四槽、四字节EffectID与逐真新建seed；Enable／Remove用同Doc opaque区域handle；Host给ManagerGate、有序PresentedGridIDs、EmissionQuality、UseOwnerStep与可选Step。首次构造另显式给EmptyPoolSeed和独立TextureRelativeQuality，seed0合法；原source／typed定义见[接口](INTERFACES.md#r71-native天气运行输入与所有权)。

RectNative保原Hrect四槽／WC3长度单位，不猜公开XY置换。A沿原Add类别复用，Enable／Remove仍按effectID查找；错ID未命中、共享退出、两层swap-last及末记录退休原样保留。ManagerGate=false同时不Step且不画oldAlive，但不改pool／随机／carry／ref或退休；true＋Step=nil可重新显示旧粒子，真正0步仍执行原分支。单emitter disabled不是删除或隐藏全部oldAlive。

A新纯包直接Compile现gamedata.WeatherDefinition值，不抄第二DTO；New(scope,EmptyPoolSeed)、DescribeAdd、ApplyCall、Host、RebaseTerrain、Clone、Freeze、BuildGeometry／Info／Close按A定稿。出生私有seed只在真正新建emitter消费；空池另一个共享流独立初始化／推进，暖态保实际两DWORD和全部slot／free／carry，不用seed重建，不混PRE2／作者CRT。原外部quality／资格／dt是输入，不冒Game整场随机历史／FOW／JASS producer。

## 2. 准备、接纳与帧所有权

C只为DescribeAdd的真新建needs在worker读现地图优先／坏覆盖不后备的Weather.slk和纹理；只解析所需行，不因未消费的坏行／纹理拒绝类别复用。既有gamedata.Open／ReadSource、资源record和解码复用；不每Call重读、不套水的固定512或模型固定quality策略。B持原格式／level／straight像素，在owner按实际设备cap和相对质量选base，物理纹理可按相同像素／base／mips／0xE共享，来源在各profile逻辑身份／摘要中独立区分；EmissionQuality不选LOD，不新建cap服务或预算钱包。

同一现job中，B单个preparedBind闭包先暂存必要资源；A再从**当前owner态**重核needs／seed／身份并局部Apply，返回真实Created／Retired后无错误共同交换。每Call不全量Clone，不装回worker前oldAlive；前置失败只退候选、不耗seed。接纳后的Prepare／Present失败保天气checkpoint与已完成作者，不重Step。hidden／inactive／alive0不退休，原错ID残留实例不按region数清掉；最后引用退出仍由旧flight lease保资源。

根采纳UseOwnerStep：默认false为明确外部重放，Step=nil≠0；true与显式Step互斥，只用现Active owner轮未乘speed／未套seek／MDX paused的原始f32秒差。C在既有beginHostRound的hostWall差值处缓存该轮输入，不经shore整数ms桥、不另lastNow或时钟。suspend／render-blocked／待呈现不伪造Step，camera／capture／reframe只冻结／重投影；空模型／无水／无PRE2不跳过天气。InputOrder取现owner FIFO位置，Simulation／sample／Doc／作者／generation及运行根门保持；同作者前态允许合法M的TerrainOrder单调前进，owner重核当前needs，首次未接纳空scope按当前视觉根和原seed重建，已接纳system不重建。逻辑接纳后再SetModelState发布共同Sim，不提前推进renderer、不自动重试；不建天气时钟或独立队列。

Freeze给B只读grid→emitter→alive原顺序、32B粒子／transform／ProfileID与同sample身份；B只加同View的成对WorldToNativeView[12]／NativeViewToClip[16]，A输出VIEW四角，禁止二次World／View。完整uint32索引按连续范围实际分批，不wrap或截效果、不进GEOS CRT或按材质重排。天气独立阶段用原cfg0=9／Unshaded／NoDepthWrite／LEQUAL、独立UseFog、0xE及0..5实际filter，不放宽PRE2的source门。

B的[LOD bias裁定](../tmp/r71-native-weather-20261030/root/bias-decision-r0.json)沿已交天气层descriptor到公共Gx applier推导原字bf004189；它是有据静态链推论，不冒原机像素，旧查看器bias0不覆盖该链。复用已封PRE2 shader／SPV，不改其正文或重编。WeatherSampleHash沿现摘要机制封真正快照／矩阵／资源／几何／run及Env；统计分Prepare接纳与实际packet token／run，Receipt只有completion＋Present后发布，空天气不沿用旧非空hash。

## 3. 高度、恢复与保存

C在同作者Plan维护中取旧surface及**新的TerrainPlan.AfterSurface**。ChangedSurfaceCells只作候选四角，去重后逐Position.Z bits筛真实变化；原height／topology已mark incident cell，故含坡道／崖扩展、共边／最大边界，过滤pure material／normal，不需新getter或全图扫描。Rebase的HeightAt必须捕获新surface，不能在切schedule前误读旧d.schedule。

A轴已与现NativePointView对齐：U=flat列、V=行，MaxU=Width−1／MaxV=Height−1，HeightAt(u,v)=新surface.Point(u+v×Width).Position[2]；NativeOrigin={PackedXY(0).Y,PackedXY(0).X}对应Q0/V、Q1/U。只更新真受影响512格均高／transform；world oldAlive不重生／统一平移、不抽随机，local沿实际transform消费。Undo／Redo／复合提交走相同最终Plan。

Clone只作完整暖checkpoint：所有区域／格／emitter顺序、inactive／错ID残留、两RNG、slot/free/carry、UseOwnerStep／资格／quality与输入位置均保持。新renderer重装同源和冻结状态，不重放已接纳调用；CloseDoc清整个scope而不清其它Doc随机。Save只沿既有作者写集，W3I WeatherID／W3R／Weather.slk／纹理和未知尾保原字节，不新增天气writer。

真实HTTP优先原R45冻结地图＋当前客户端天气资源，新增有序调用／两seed源／Host输入、局部高度／Undo／Redo、新帧／暖恢复／Save1独立审计；同EXE新PID先冷开确认无运行天气，再明确重放外部输入、Save0。只有同初始地形＋同序地形变化／输入才可比暖粒子；最终保存地形重新Add是另一个事前冷expected，不冒save-game或同相位像素。

## 4. 整批精确56路径

A22／B12／C22共56路径已获根整批批准；A／C sol max、B terra max，不派生。Observe归A，C不代写。各owner完整实现与必要静态后统一源审保存，实际验证由根集中执行。

| 编号 | 精确路径 |
|---|---|
| A01 | `internal/war3/weather/types.go`（新） |
| A02 | `internal/war3/weather/profile.go`（新） |
| A03 | `internal/war3/weather/random.go`（新） |
| A04 | `internal/war3/weather/regions.go`（新） |
| A05 | `internal/war3/weather/simulation.go`（新） |
| A06 | `internal/war3/weather/terrain.go`（新） |
| A07 | `internal/war3/weather/geometry.go`（新） |
| A08 | `internal/war3/weather/snapshot.go`（新） |
| A09 | `internal/war3/weather/native_float.go`（新） |
| A10 | `internal/war3/weather/random_test.go`（新） |
| A11 | `internal/war3/weather/profile_test.go`（新） |
| A12 | `internal/war3/weather/regions_test.go`（新） |
| A13 | `internal/war3/weather/simulation_test.go`（新） |
| A14 | `internal/war3/weather/terrain_test.go`（新） |
| A15 | `internal/war3/weather/geometry_test.go`（新） |
| A16 | `internal/war3/weather/snapshot_test.go`（新） |
| A17 | `internal/war3/weather/testdata/native_math_r71.json`（新） |
| A18 | `internal/war3/weather/testdata/native_geometry_r71.json`（新） |
| A19 | `internal/observe/weather.go`（新） |
| A20 | `internal/observe/weather_r71_test.go`（新） |
| A21 | `internal/observe/routes.go` |
| A22 | `internal/observe/mcp.go` |
| B01 | `internal/render/types.go` |
| B02 | `internal/render/renderer.go` |
| B03 | `internal/render/resources.go` |
| B04 | `internal/render/model_sample.go` |
| B05 | `internal/render/model_pages.go` |
| B06 | `internal/render/frame.go` |
| B07 | `internal/render/weather_frame.go`（新） |
| B08 | `internal/render/weather_material.go`（新） |
| B09 | `internal/render/weather_r71_test.go`（新） |
| B10 | `internal/render/weather_r71_gpu_test.go`（新） |
| B11 | `scripts/build.ps1` |
| B12 | `build/windows/version.rc` |
| C01 | `internal/sceneimport/weather_resources.go`（新） |
| C02 | `internal/sceneimport/weather_resources_r71_test.go`（新） |
| C03 | `internal/sceneimport/import.go` |
| C04 | `internal/sceneimport/resources.go` |
| C05 | `internal/app/weather_types.go`（新） |
| C06 | `internal/app/weather.go`（新） |
| C07 | `internal/app/weather_runtime.go`（新） |
| C08 | `internal/app/weather_r71_test.go`（新） |
| C09 | `internal/app/types.go` |
| C10 | `internal/app/controller.go` |
| C11 | `internal/app/process_runtime.go` |
| C12 | `internal/app/native_tick_windows.go` |
| C13 | `internal/app/playback.go` |
| C14 | `internal/app/effect_frame.go` |
| C15 | `internal/app/scalar_runtime.go` |
| C16 | `internal/app/shore_runtime.go` |
| C17 | `docs/R71-NATIVE-WEATHER-PLAN.md`（新） |
| C18 | `docs/CONSTRUCTION-PLAN.md` |
| C19 | `docs/INTERFACES.md` |
| C20 | `docs/RENDER-BEHAVIOR.md` |
| C21 | `docs/EDIT-SAVE-DEPENDENCIES.md` |
| C22 | `README.md` |

## 5. 固定直接验收与事前表

CPU／fresh race各五包15主15直接子／30终态，每包每模式只编译一次。A为weather七整主及Observe一主两子＝10；B为四主五子＝9；C为sceneimport／app三主八子＝11。精确选择如下，不扩旧大组或重复R18：

- A纯核七主无子：TestR71WeatherRandom、TestR71WeatherProfile、TestR71WeatherRegions、TestR71WeatherSimulation、TestR71WeatherTerrain、TestR71WeatherGeometry、TestR71WeatherSnapshot。Observe为TestR71ObserveWeatherCommand／typed_weather_clone_and_same_queue、doc_simulation_cas_and_frame_identity。
- B新TestR71WeatherRendererConsumers三子：resources_material_and_stage、paired_view_quad_and_order、height_old_flight_and_warm_recovery；旧只选TestR13PRE2MaterialsAndBindingIdentity／Blend、TestR67FogEvaluation／draw_gates及TestR18HeightPathingScopeRecoveryAndOldFlight整主。
- C新TestR71SceneImportWeatherResources三子：selected_rows_texture_sources_and_reuse、native_scope_and_original_levels、warm_catalog_and_cold_reload。新TestR71HostNativeWeatherLifecycle五子：ordered_calls_memo_and_current_need_commit、host_nil_zero_owner_time_without_models、rng_checkpoint_failure_and_close_scope、height_undo_redo_and_old_particles、external_cold_replay_without_map_writer。旧只选TestR13EffectsIntegerClockPauseWarmAndFrozenInput整主。

A两testdata由已收独立数字裁剪，不填got。最初[r0事前表](../tmp/r71-native-weather-20261030/b/gpu-expected-r0.json)（25357B／UTC ticks639289628826393975）及其[输入冻结](../tmp/r71-native-weather-20261030/root/input-freeze-r0.json)均为历史形成时原件，连同r0失败保留、不覆盖。当前唯一活动表为[r1事前表](../tmp/r71-native-weather-20261030/b/gpu-expected-r1.json)（25357B／UTC ticks639289725033529470），policy=r71-native-weather-independent-r0，入口TERRAIN_V3_R71_EXPECTED_PATH，见[r1冻结](../tmp/r71-native-weather-20261030/root/input-freeze-r1.json)。仅遮挡控点与proof修订，合法源、调用序、seed、quality、dt、矩阵、几何、颜色及容差保持；各轮实际来源和结果只见[限定报告](ACCEPTANCE-0.17.45.md)，不从got回填颜色。R67旧父主只读原TERRAIN_V3_R67_EXPECTED_PATH，14124B／ticks639289421605535083，保原范围、不复制或冒旧GPU已重跑。

唯一GPU主`TestR71WeatherActualVulkanConsumers`按B定稿，固定两scene／三图像copy／13检查，见高度后当前图、Remove后迟交旧包图、无重步暖恢复图；输入和像素由B事前写表、A／根审定冻结；原r0遮挡控点失败与r1实际通过分别保留，详见限定报告。实际通过GPU目录`bin/0.17.45/verification/r71-gpu-r1`，产物weather-height.png／weather-old-flight.png／weather-warm.png／weather-receipt.json；环境TERRAIN_V3_GPU_TEST=1与TERRAIN_V3_R71_GPU_OUTPUT_DIRECTORY。不拿old world粒子平移伪造差异，不将全部控制点称差异或原机gold。

## 6. 实施边界

[根实际环境](../tmp/r71-native-weather-20261030/root/environment-r0/result.json)记录本轮Go1.26／off；授权、当前阶段只见[唯一施工表](CONSTRUCTION-PLAN.md#当前状态)。owner仅必要格式与源码复核，根按固定集合集中编译／验证；原失败及各来源保持，不把后置维护冒运行通过。

tmp128MiB，共享cache除外；EXE／冻结资源／PNG／Save放.45新槽，test.exe／buildwork放verification；R51旧拒清不重试／绕过、删除0。不改shader／SPV、旧封存报告／计划、W3I作者格式或恢复原机新采。完整原生视觉继续推进、未完成，KKWE未启动。

## 7. 实际验收入口（2026-10-31）

实际源码、分项CPU／race复用、GPU遮挡控点纠错、两次HTTP宿主修复、成功资源／作者／暖保存／冷显式重放及严格Stop见[0.17.45限定报告](ACCEPTANCE-0.17.45.md)。本计划随本次收口封存，后续提交不替换原件或实际来源；进度仍只维护施工表。
