# R85b：原生绘制pass普查与补缺（天空优先）

起点93525fa，分支codex/r85b-pass-census，worktree未提交，由根合并。版本文件未动。原生结论只读已有调研，本轮没有做新的IDA或原软件取证。

证据缩写：n1＝work37 `docs/notes/n1-frame-backend-scene.md`；n4＝work44 `notes/n4-war3-true-culling.md`；464／475／476／334＝work37 `docs/`下同号文件；Z04＝work9 `game_dll/Z04_D3D图形.md`。行号写作“文件:行”。

## 1. 普查表

一帧`CWorldFrameWar3::Render`（0x6F3681C0）按下表顺序经`sub_6F363020`分发（n1 §2.2；pass→group映射经464审计）。可见性组不是可见集合，而是4个固定根的开关：先把`this[206]`、`this[207]`、`this[213]`三个根detach，再按pass逐个attach（n1:113）；`WorldFrame_SetVisGroup`（0x6F363350）的case 0挂Sky根`this[213]`，case 1挂`this[206]`，case 2挂`this[207]`。

“默认相机”指大俯角视角，屏幕上沿低于地平线；“抬高相机”指俯角减到接近水平、露出地平线以上。

| 序 | passId | 原生内容 | 原生证据 | V3现状 | 默认／抬高相机的可见影响 | 地形上的东西 |
|---:|---:|---|---|---|---|---|
| 1 | 0 | Sky根`this[213]`：`sub_6F186300`，门`this[214]&&this[213]&&this[215]` | n1:88；464:24；334 | 原无；本轮`render/sky.go`、`sceneimport/sky_resources.go` | 默认几乎全被地表盖住；抬高后占地平线以上整片 | 是（脚本选定的背景） |
| 2 | 1 | group 0：地面三角形`sub_6F7376E0`＋`cliff_draw_all_layer_slots`＋image层4 | n1:89；476 §1；n4:78 | `render/terrain*.go`、`cliff*.go` | 全屏主体 | 是 |
| 3 | 13 | `sub_6F368E30(2)`：`this[93]`列表 | n1:90；475 §5 | `appendNativeModels`（对应关系为推断） | 场景对象 | 是 |
| 4 | — | flush #1 `sub_6F139800`，20B／24B队列排空 | n1:91 | `model_order.go`排序队列 | — | — |
| 5 | 19 | group 14：ubersplat tick＋image层4 | 476 §1；464:43 | `ground_splat.go`（GroundSplatUber） | 建筑脚下贴花 | 是 |
| 6 | 9 | group 6：splat×5（`sub_6F766910`→`sub_6F87CE90`，门`+0x970` bit13） | 476 §1；n4:84 | `ground_splat.go`、`ground_image.go` | 地面贴花 | 是 |
| 7–8 | 2／3 | group 1／2：地形base层`terrain_draw_layer_pass2`＋image层0（门`+0x970` bit8） | n1:94-95；475 §3 | `terrain*.go`；image层0含义未展开 | 全屏主体 | 是 |
| 9–10 | 8／17 | group 10／11：image层2／3，`overlay_draw_all_tileset_grids`，160B记录门`bit0&&bit2&&(bit5\|\|bit6\|\|全局)`；层3另需`this[201]` | n1:96-97；475 §2 | `ground_image.go`画地图数据决定的阴影／贴花；JASS运行时`CreateImage`无 | 开图静态通常无 | 是（多为运行时） |
| 11 | 14 | group 7：悬崖／装饰物队列`sub_6F714040`，按chunk×层排序插入`sub_6F1390C0` | n1:98；n4:85 | `cliff*.go`、`water*.go` | 主体 | 是 |
| 12 | 5 | group 5：`CTerrain+0x1F0`对象`vtbl+0x24`（门bit10、bit11） | n1:99；476 §1 | **未判**：对象未识别 | 未知 | 是（地形组） |
| 13 | 10 | group 4：CDoodads（`sub_6F770FE0`→`vtbl+0x24`） | n1:100；n4:82 | doodad／可破坏物模型，`appendNativeModels` | 主体 | 是 |
| 14 | 12 | `sub_6F368E30(1)`：`this[92]`列表（条件`this[192]!=-1`） | n1:101 | `appendNativeModels`（推断） | 场景对象 | 是 |
| 15 | 11 | group 12 CSpawn＋`this[91]`列表 | n1:102；475 §4；n4:88 | R84 SPN事件 | 事件出生特效 | 是 |
| 16 | — | flush #2 | n1:103 | 同序4 | — | — |
| 17 | 4 | group 3：base＋image层0（mode 2，水面位置位） | n1:104；475 §2-3 | 同序7–8 | 同序7–8 | 是 |
| 18 | 7 | group 9：image层1 | n1:105 | 同序9–10 | 同序9–10 | 是（多为运行时） |
| 19 | 6 | group 8：`CTerrain+0x78C`→`0x6F746A00`（门bit12），摘要称“粒子列表” | n1:106；476 §1；work37 `docs/00-结论摘要.md`:8477 | 推断落在PRE2／水面，V3都有 | 主体 | 是 |
| 20 | 20 | group 15：ribbon／闪电，`sub_6F87A9D0`逐段生成四边形带 | n4:91；476 §1 | 模型RIBB有（`ribbon_*.go`）；JASS `AddLightning`和技能闪电无（运行时） | 开图静态一般无闪电 | 否（运行时） |
| 21 | 15 | `sub_6F367980`收尾组（`!lodFlag`） | n1:108 | **未判**：内容未展开 | 未知 | 未知 |
| 22 | 18 | `sub_6F3597C0`／`sub_6F3C4330`／`sub_6F3ACFF0`，天气／环境 | n1:109 | `weather_frame.go`（环境部分的对应为推断） | 天气 | 是 |
| 23 | 21 | group 13 text tag（`"TextTagFont"`，52B记录按深度排序）＋`sub_6F76F190`＋地图对象 | n1:110；n4:89 | 漂浮文字无（JASS运行时创建） | 开图静态无 | 否（UI／运行时） |
| 24 | — | `sub_6F3ACCF0(this+0x254)`，2D收尾 | n1:111 | UI，范围外 | — | 否 |
| 25 | 16 | `sub_6F368A90`带纹理精灵批 | 464:40 | n1 §2.2的帧序列里没有passId 16 | — | — |
| 26 | 帧外 | 清屏色：设备工厂`sub_6F0E3790(-16777216)`＝0xFF000000 | Z04:43、Z04:1085 | 原`(.13,.16,.19)`蓝灰；本轮改为不透明黑（`app/camera.go`） | 默认：地图外；抬高且无天空：地平线以上 | 是（背景） |
| 27 | 帧外 | D3D固定雾 | work44 `notes/n3-war3-frame-endpoints-identity.md` | frame uniform雾段，已有 | 全屏 | 是 |
| 28 | 帧外 | 战争迷雾／黑色遮罩 | 同上 | 无（游戏状态） | — | 否 |

KKWE编辑器视口独有、Game.dll帧里没有的元素，单列且不实现：PathModel、CTerrainBounds边线、区域框、镜头gizmo。

结论：一帧里影响地形画面、而V3完全没有实现的，只有Sky（passId 0）和清屏色两项，本轮都已补上。其余V3没有的项是JASS运行时状态（`CreateImage`、闪电、漂浮文字）或UI。group 5和passId 15内容未展开，是不是缺口要等原生证据（§5）。R86b已列的unsupported／renderUnsupported项不在此重复。

## 2. 天空：原生证据

- **怎么选。** Sky槽`this[213]`（`+0x354`）只有JASS `SetSkyModel`写：名字0x6F96D578，实现0x6F1F6650，调`sub_6F36D620`。`sub_6F36D620`释放旧模型，按新路径惰性建sprite，注册标量回调`sub_6F36EA90`和vec3回调`sub_6F36EA70`，再调`sub_6F186590(this[213], &seq=4, 1, 0)`（334:15-46）。`seq=4`只是调用参数，不是`SEQS[4]`（V3 `docs/R17-EXISTING-EVIDENCE-INTAKE.md`:254）。
- **w3i和地形集都没有天空字段。** WorldEditData `[SkyModels]` 00–13只是触发器动作“设置天空”的GUI候选列表。所以不调`SetSkyModel`的地图原生也不画天空，地平线以上是清屏色。
- **何时可见。** passId 0在地表passId 1之前（n1:88-89）。天空层全部NoDepthTest、NoDepthSet；Lordaeron系列（Summer／Fall／Winter／Felwood／Dalaran）是约±1950的立方体，shading 0xf0。所以天空先画，后面任何东西都会盖住它。默认大俯角下只在地图外和断崖缺口露出，抬到接近地平线才占上半屏。vec3回调`sub_6F36EA70`把`CWorldFrameWar3+0x18C..+0x197`的12字节原样拷给天空根，不做计算。
- **与雾的关系。** 天空受不受雾只看层自己的Unfogged位。Lordaeron系列0xf0含Unfogged，不受雾。BlizzardSky层0xd1＝Unshaded|TwoSided|NoDepthTest|NoDepthSet，不含Unfogged，所以白色`white.blp`照常受地图雾，形成白茫茫的效果。
- **与DNC的关系。** Sky槽和DNC两槽注册同一个标量回调`sub_6F36EA90`（334:44-46），天空动画帧跟随日时节律。LordaeronSummerSky的Stand是333..60333，SkyLight是30000..90000。passId 0只挂Sky根，DNC两根已detach（n1:113），所以地形／单位灯不照天空（推断）。天空自带LITE时由自己的灯照亮：LordaeronSummerSky有定向光“FDirectSun”，强度1.3，环境0.8。BlizzardSky和导入的skyLight.mdx没有LITE，且层全为Unshaded，不受光。

## 3. 实现

- `internal/sceneimport/sky_resources.go`（新）：`prepareSky`从`war3map.j`（找不到再找`scripts\war3map.j`）静态取`SetSkyModel`的路径，按地图包优先、客户端其次读`.mdx`，没有再读`.mdl`。编译用`CompileClassicGame`（Game材质，Legacy标量和节点域）。缺纹理用1×1白替代。模型带LITE时用`CompileDNCGame`编出自身灯。任何失败只记`Unsupported{TypeID:"Sky"}`，不阻断开图。
- `internal/sceneimport/import.go`：在`prepareEnvironment`之后接一行`i.prepareSky(p)`，因为天空要用已定的DNC节律配置（`[Misc] ScaledAnimTime`、`DayHours`）。
- `internal/war3/mdx/sky_clock.go`（新）：`DNCStandFrame`沿DNC同一个`dncPhaseMS`＋`dncSetClock`写帧式求Stand帧，只读，不改DNC状态。
- `internal/render/sky.go`（新）：天空有私有的source／object token、uniform和storage，不进模型页和队列前缀。每帧：
  1. 按DNC时钟取Stand帧，把世界矩阵平移到本帧相机Eye；
  2. 走现有`Sample`→`prepareModelSnapshot`→`appendNativeRecords`；
  3. uniform清掉地形／单位灯；有自身LITE时，两组灯都换成天空自身的环境光和定向光；
  4. 层的Unfogged、NoDepthTest、NoDepthSet、TwoSided照现有原生模型管线解成flags；
  5. 生成的runs移到pass最前，上传uniform和storage。
- 小接线：`render/types.go`（`InitialScene.Sky`、`Status.Sky`），`render/renderer.go`（`sceneData.sky`、`openSky`），`render/model_sample.go`（`classicFrame.sky`、`prepareSkyFrame`），`render/frame.go`（`appendSkyRuns`和上传合并）。
- `internal/app/camera.go`：清屏色改为`{0,0,0,1}`，对齐原设备的0xFF000000。

## 4. V3政策，待原生证

- **选哪个天空。** V3不跑JASS，只取`war3map.j`里第一个`SetSkyModel("…")`字符串字面量；`null`、变量参数和后续切换都不跟。样本：4913CAE9在`Trig_Map_Initialization_Actions`设BlizzardSky，过场里再切；211D8012先`null`再设LordaeronWinterSkyYellow，按本规则取后者。
- **中心。** 天空平移到本帧相机Eye。原生只拷`+0x18C..+0x197`，这12字节是不是Eye未证。
- **帧。** Stand按DNC同一时钟取帧。依据是共用标量回调`sub_6F36EA90`；实际播放序列和帧未经动态核对。
- **受光。** 只受天空自身LITE；没有LITE就不受光。只有“Shaded层而无LITE”的自制天空会因此和原生不同。
- **节点域。** 天空走Legacy节点域；场景模型走Game算术域（`CompileGameModelNativeKRTX8`）。`billboardKind`按原生if/else链取最低位（`war3/mdx/skin_palette.go:20-28`，对应`sub_6F775D10`），所以skyLight的0x178解为Billboarded(8)，不碰LockZ裁决。9个已提取天空模型的节点flags只有0、0x100、0x200、0x1000、0x108、0x178，没有纯LockZ。若以后有天空带纯0x40节点，Legacy域会画成绕Z柱面公告板，与“LockZ保NaN不画”不一致，届时要改用Game算术域。
- **缺资源。** 3F515EEB的`war3mapImported\SummerSphereCT2.mdx`地图包和客户端都没有，原生同样载入失败。V3记Unsupported、不画；原生失败后的表现未证。

## 5. 缺证请求

均在原1.27运行时观察，本轮未做。

1. `CWorldFrameWar3+0x18C..+0x197`每帧写的是什么：在Update 0x6F368480里找写点，多个相机位置下与Eye／Target对比。读者是0x6F36EA70。样本4913CAE9或LordaeronSummerSky。
2. passId 0时启用了哪些灯，天空DIP处的`D3DRS_AMBIENT`是多少。链路：`SetVisGroup` 0x6F363350 case 0→0x6F185450→0x6F1331D0→0x6F0CC610。对比带LITE的天空和无LITE的Shaded自制天空。
3. passId 0是经`sub_6F139620`立即画，还是排到flush #1：看天空DIP相对passId 1地面DIP的顺序。
4. `this[214]`、`this[215]`由谁置位；`this[215]`在`sub_6F36D620`里清零。
5. 天空sprite在6、12、18时的动画时间（docs/341状态块），看是否与DNC同帧。
6. `GxScene_BeginAndClear`（Clear在0x6F0ECF88）处的`dev+0xE0`和`dev+0xE2&0x40`；“Color”选项路径`sub_6F0E3390`（work9 `game_dll/Z01_启动区.md`:117）是否改写清屏色。
7. group 5（`CTerrain+0x1F0`对象）和passId 15（`sub_6F367980`）画什么，以判定普查表序12、21是不是缺口。
8. 原生世界投影的远裁面：读设置投影时的far值。它决定抬高相机后远处地形被裁掉、露出天空，还是一直画到地图边。V3驱动用30000。

## 6. 测试

环境前缀同BRIEF-COMMON，GOTMPDIR在`bin\0.17.52\verification\r85b-pass-census\go-work`。

- `go build ./internal/... ./cmd/...`：通过。
- `go test ./internal/render/ -run 'TestR85b|TestR3RendererClassic|TestRendererSingleSamplerBindings' -count=1 -v`：10个PASS（含子测试），0 FAIL。
  - `TestR85bSkyRunsFirstWithOwnUniformAndEye`：首个run绑天空uniform；push+44的flags＝1（只开光照）；首个storage矩阵是平移到Eye的单位基；uniform单位环境≈0.8，单位灯数1，光照开；`FrameMS`等于DNC快照帧，18时在45000±5内；Draws＝1，Lit＝true。
  - `TestR85bSkyUnlitAndAbsent`：无LITE时flags＝0、Lit＝false，6时帧≈15000；无天空场景的`SkyStats`为零值，首个run是地形不透明管线。
- `go test ./internal/sceneimport/ -run 'TestR85b' -count=1 -v`：2个PASS。
  - `TestR85bScriptSkyModel`：4种脚本写法的解析。
  - `TestR85bPrepareSky`：路径、自身灯、节律`{60,24}`、材质／标量／节点域、纹理绑定（ModelSampler、宽2）；缺模型时Unsupported理由含“Missing”；无脚本时既无天空也无理由。
- `go test ./internal/app/ -run 'Camera' -count=1 -v`：12个PASS。没有测试断言旧清屏色。
- 未跑：整包、race、GPU大矩阵。

## 7. 截图

目录`E:\_Project\war3\model\terrain-studio-kaiju-v3\bin\0.17.52\verification\r85b-pass-census\shots\`，文件名`{before|after}-{图}-{视角}.png`。before是93525fa构建，after是本worktree构建，驱动和相机相同。

- 视角：overview（距3200、俯角62°、12时），horizon（距1800、俯角8°、12时），horizon-dusk（同horizon、18.5时）。
- 目标为地图中心地面，FOV 45°，Near 16，Far 30000。
- `summary-before.json`、`summary-after.json`记录每张图的`Render.Sky`和天空Unsupported。

| 图 | 天空 | before（horizon顶行像素） | after |
|---|---|---|---|
| 4913CAE9 | BlizzardSky | 蓝灰(33,41,48) | 白(255,255,255)；Draws 1，不受光；12时帧30333，18.5时46583 |
| 0D736B6F | 导入skyLight.mdx | 蓝灰 | 12时蓝天白云；18.5时橙色天空，有星和月；Draws 9／10，不受光；帧60000／76250 |
| 3F515EEB | SummerSphereCT2.mdx（缺） | 蓝灰 | 黑；Unsupported“天空模型war3mapImported\SummerSphereCT2.mdx未画：资源明确缺失：地图与客户端均无…” |
| busiwufu | 不调SetSkyModel | 蓝灰 | 黑（原生清屏色） |

- overview（俯角62°）下天空仍提交draw，但被地表盖住；4913CAE9已目视核对。
- 2FA382DA（SkyLight.mdl）和211D8012（LordaeronWinterSkyYellow）在before和after都开图失败，原因分别是“崖坡blight.owned-union：held根或有限目录超过预留”和“PRE2完整目录与旧flight同时峰值”。失败与天空无关，本轮没有这两张图的截图。
- 4913CAE9远处的树木和建筑是黑剪影，before里也一样，来自地图雾。busiwufu整体偏暗，属R89b光照链。

## 8. 未完成事项（按影响排序，交根排期）

1. **远裁面。** V3用`distance*6+10000`（驱动30000），原生far值未取证（§5第8条）。若原生在较近处裁掉地形，抬高相机后原生露天空，V3一直画到地图边。这是抬高相机时最大的差异来源。
2. **JASS初始化状态没跑。** `main`或地图初始化里的`SetTimeOfDay`（如F177E9C7设20时，V3默认12时）、`SetTerrainFogEx`、`CreateImage`、漂浮文字、闪电都不生效。本轮只对天空做了静态扫描；是否对其余调用也做同类静态扫描，由根裁定。
3. **group 5、passId 15内容未展开**（普查表序12、21），可能藏着缺口。
4. **天空节点域。** 遇到纯LockZ天空节点时改用Game算术域（§4）；现有样本不触发。
5. **DNC槽映射提示（给R89b）。** JASS签名是`SetDayNightModels(terrainFile, unitFile)`，`sub_6F1F4940`把`a1`（地形文件）传进标为“unitModel”的参数。visGroup 1挂`this[206]`，并用在地形各pass。所以`this[206]`更像地形DNC，与334把槽0标为“DNC Unit”相反。这是B级推断；本轮没有改DNC和灯光文件。
6. 2FA382DA、211D8012开图失败属开图预算问题（R86b范围），不是本轮引入的。

## 9. 合并说明

- 本轮不提交。临时驱动、探针和工作目录都在worktree的`tmp\`下（git忽略）。
- MAIN HEAD已到a4ec245，含R89b光照链；本worktree基于93525fa。热点文件接线：
  - `render/model_sample.go`：`classicFrame.sky`；`prepareGroundSplats`之后调`prepareSkyFrame`。
  - `render/frame.go`：`appendWeatherRuns`之后调`appendSkyRuns`；`modelUploads`之后合并`skyUploads`。
  - `render/renderer.go`：`sceneData.sky`；`registerClassicModels`之后调`openSky`。
  - `render/types.go`：`InitialScene.Sky`、`Status.Sky`。
  - `sceneimport/import.go`：`prepareEnvironment`之后调`prepareSky`。
  - `app/camera.go`：清屏色。
- `render/sky.go`复用`ownEnvironment`、`encodeEnvironmentUniform`、`LightingState`和672字节frame uniform布局。如果R89b改了这些签名或布局，合并时要同步调整。
- `war3/mdx/sky_clock.go`放在owner A的包里，用到未导出的`dncPhaseMS`、`dncSetClock`。
