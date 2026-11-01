# R89：贴地图完整性（水面影子、动态splat水上分支与footprints门、崖坡与亮地表看图）

2026-11-01。worktree `tmp/wt/r89-ground-image`（分支codex/r89-ground-image），起点MAIN `841b4d2`（R83看图修复、R84可视事件已并入）。计划与实现同一检查点保存；版本文件未改，CLI仍报0.17.52。尚待根集中验收（race、产品构建脚本、HTTP冷开／保存）。

## 1. 范围

1. shadowOnWater：非建筑单位在水上的第二张type0影子（R78 §8缺口）。
2. R84 E13的两项：SPL/FPT水上分支（SplatData Water别名行），FPT的Terrain.slk footprints地表门。splat Sound列仍不做。
3. 崖坡遮挡：在真实图上找跨崖坡或斜坡的影子／ubersplat，看是否被遮挡或穿插。
4. 亮地表：在非Felwood地表上核对影子与splat强度。

本轮没有新的IDA／原生取证，只复用下列已有反编译与客户端只读核对。

## 2. 原生证据（只读复用）

- [work63 §5](../../../war3dll/work63_ground_image/docs/00-结论汇总.md)与[02复核](../../../war3dll/work63_ground_image/docs/02-主代理复核与寻址闭环.md)：`SetImageAboveWater`的两参写flags bit9（0x200）与bit10（0x400）。填充器`0x6F740F10`没有type分支。0x200且terrain+780（水系统）非零时，角点Z＝max(角点高, 角点水皮＋2.0)，水皮＝`((corner+4>>9 & 0x7FFE00)|0x45800000)−6144＋waterRec[+264]`，不判该角水标志。随后角点flag(+12)&8时Z＋20，最后加type偏移（type0＋1.0）。0x400只在尾部调`0x6F741330`（未逐行，§9-4）。填充器不写顶点色。绘制`0x6F737310`按`dword_6FA585A0[type+above*6]`绑纹理层。
- `work9_war3exe/game_dll/z11_idecomp_6f640000.txt` `sub_6F64C1E0`：非建筑单位的陆上影子存`this+151`（obj+0x25C）。`sub_6F339450`（UnitUI+0x90 shadowOnWater）为真时，再以同名、同宽高、同原点建第二张type0，存`this+152`（obj+0x260），随后`sub_6F76F4E0(1)`。该函数即`sub_6F73C770`（置0x200）＋`sub_6F73CBE0`（置0x400）。建筑走`sub_6F76D720`，物品走`sub_6F638C20`，都不建水面影子（[docs/383](../../../war3dll/work37_native_vs_kaiju_render/docs/383-R79-对象影子真身-地形image-type0.md)）。
- [n1帧表](../../../war3dll/work37_native_vs_kaiju_render/docs/notes/n1-frame-backend-scene.md) §2.2（`CWorldFrameWar3::Render 0x6F3681C0`）：第8行passId3 `sub_6F737620(0,1,1)`在批次flush #1之前；第17行passId4 `sub_6F737620(0,1,2)`在模型类组（第11–15行）与flush #2之后。V3按mode1＝无0x200记录、mode2＝只画0x200记录解读（缺证3）。work63 §5称水在“pass9”之后，n1表第6行passId9是“网格/路径overlay组6”，两处说法未对齐。
- R89g更正：n1表第8行passId3在flush #1（第4行）之后、flush #2（第16行）之前。第6行passId9按docs/476 §1是splat×5，n1记作网格/路径overlay、work63记作水5层都不对。“陆上影子在模型之前”的结论不变。角点+12 bit3在Game里恒为0，Z＋20不触发（batch01 #6）；`0x6F741330`已有batch04 §2逐行。见[R89g](R89g-NATIVE-INTAKE-PLAN.md) §2、§5、§6。
- `z11_idecomp_6f760000.txt` `sub_6F7646D0`：先`sub_6F76E630(pos,&lvl)`。成立且`lvl>pos.z`时走水上分支：z＝lvl，朝向取单位阵，资源取本行Water列别名（前4字符＋结尾0，Storm_506/501拷贝），别名空或缺行不画。否则FPT（`sub_6F765130`“FPT”→a4＝1，“SPL”→a4＝0）在`!sub_6F76E7D0(pos)`时跳过。陆上朝向取父`sub_6F1859D0`。四角＝pos±Scale·row0±Scale·row1＋2·row2，是一张平面方块。
- [work52 §1、§9](../../../war3dll/work52_z_coordinates/docs/00-结论汇总.md)：`sub_6F76E630`＝`sub_6F771060`＋`terrain_water_level_at 0x6F72DF50`。越界返回0。水皮公式同上，`water_cell_level_test 0x6F72E430`先判。`sub_6F76E7D0`是14字节单例转调，正文未读。
- 客户端只读核对：UnitUI全部836行shadowOnWater＝1（物编ushr，布尔按整数存）。Terrain.slk footprints列123行为1、54行为0（岩石、砖、大理石、地砖等）。SplatData Water列为WSS0/1、WSL0/1（溅水，UV 128–151，Lifespan 0.5＋Decay 0.5）、W?L*/W?S*（水中血迹）、NULL（FWR0/1），别名行自身指向自己。Water.slk常见Smin_A 10、Smax_A 219、Dmin_A 219、Dmax_A 250，minZ＝maxZ＝0（无波动Z）。MiscData `[Water] MinDepth=10 DeepLevel=64 MaxDepth=72`，`[FogOfWar] ShadowImageColor=170,0,0,0`。

## 3. 实现

### 3.1 水面第二张影子

- sceneimport（`ground_image_resources.go`）：非建筑单位影子没有Reason时，再读`ushr`／UnitUI `shadowOnWater`（物编优先）。为真时，在陆上影子后追加一张同名、同矩形、同色的GroundImage，`AboveWater=WaterAlpha=true`。建筑与物品不追加。
- render字段：GroundImage增`AboveWater`、`WaterAlpha`，`GroundImageStats`增`WaterShadows`（AboveWater记录数）。
- 水面查询：新`ground_water.go`用`water.GroundDefinition.WaterCorner`和当前GroundView取角点静态水皮、湿判与水面alpha。alpha＝深度LUT×GlobalRGBA.a，与水面网格`waterVertexColor`同式。
- 网格：AboveWater角点Z＝max(地形, 水皮＋2)＋1。WaterAlpha顶点alpha取该角水面alpha。四角全干的cell不建；没有水系统时这类记录整张不建，也不计入Meshes。
- shader：新`assets/groundimage.vert`＝terrain.vert另加location 4顶点色，输出`vec4(light, Color.a)`，局部灯解码同terrain.vert。`glslc --target-env=vulkan1.1 -fshader-stage=vert`生成`.spv`，spirv-val通过；同参复现既有terrain.vert.spv与groundimage.frag.spv逐字节一致。陆上图顶点色为白，结果不变。
- 次序：陆上type0与ubersplat仍在R78位置（模型／水队列之前）。AboveWater记录由`appendWaterGroundImages`画在`appendNativeModels`之后、天气之前（frame.go）。
- 重建：Open在水系统建好之后建贴地图；普通Apply与调度Apply都用编辑后地形和水面view规划。高度编辑与首次加水（调度路径）各有测试。

### 3.2 动态splat水上分支与footprints门

- sceneimport（`event_resources.go`）：SPL/FPT行的`Water`列去空白后取前4字符作别名，按`table.Row`精确取行（同E1）。别名有效时登记`EventResourceBinding.WaterSplat/HasWaterSplat`。坏别名只关闭水上分支，不拒绝整条事件。canonical只在有别名时追加`water-splat/1`及参数。
- sceneimport（`import.go`）：`Prepared.GroundFootprints`按W3E地表序取Terrain.slk `footprints`列，值不为“0”即允许。
- app（新`event_ground.go`）：从Prepared取地图原点（有崖坡布局时取`NativeOrigin`，否则Terrain.Center）、`water.CompileGround`规则、首个水类型HeightOffset与GroundFootprints。冷建和暖恢复都随新Prepared替换。`eventWaterLevel`按最近格点取`WaterCorner`，湿时给StaticZ。`eventFootprintAllowed`按该格点投影tile查表，越界或缺表按允许。
- app（`event_runtime.go`）出生顺序同原7646D0：先判水，有水且水皮高于事件Z时，有别名就用别名行参数建水上splat（轴(1,0)，半边长取别名Scale，z＝水皮），没有别名则不画。不在水上时，FPT遇footprints＝0的地表不画。其余照R84陆上splat（父朝向、逐tile贴地）。
- render（`ground_splat.go`）：水上splat建单张平面方块，Y＝水皮＋2，法线朝上，UV沿轴，不逐tile贴地。普通pass跳过它，`appendWaterGroundSplats`与水面影子同在模型之后。`prepareGroundSplats`拒绝非SPL层或Z非有限、|Z|>65536的水上输入。

## 4. V3政策，待原生证

| # | 裁决 | 依据／缺证 |
|---|---|---|
| P1 | 水面影子AboveWater与WaterAlpha两位同置 | 6F64C1E0调`sub_6F76F4E0(1)`，实参与this未逐行（缺证2） |
| P2 | WaterAlpha顶点alpha＝该角水面网格alpha，四角全干的cell不建 | 填充器不写顶点色，0x6F741330未逐行（缺证1）。R89g按batch04 §2改为只取深度LUT的alpha、不乘全局水色，且须与AboveWater同置；四角全干不建仍为V3政策，见[R89g](R89g-NATIVE-INTAKE-PLAN.md) §6 |
| P3 | 无水系统时AboveWater记录不建网格 | 原生无水时Z退回角点高，与陆上影子重叠；WaterAlpha在无水时的行为未证（缺证1） |
| P4 | 水皮与alpha只取首个水类型的HeightOffset与LUT | 同V3水面系统；原生是否按tileset另取未核 |
| P5 | 陆上type0保持R78位置（模型／水队列之前），水面影子与水上splat在模型批之后 | n1表第8／17行。V3水面不写深度（`water_material.go`），水下陆上影子透过水面alpha可见；原生水是否写深度、陆上影子是否画在水之后未定（缺证3、4） |
| P6 | 水面影子用与陆上影子同一alpha管线 | 原按`dword_6FA585A0[type+above*6]`另取纹理层，层状态未证（缺证5） |
| P7 | 事件水位与footprints取最近格点（四舍五入） | 76E630／72DF50／72E430、76E7D0的取角未逐行（缺证6） |
| P8 | 水上splat为单张平面方块、水皮＋2、无朝向、画在模型之后 | Z与四角式同7646D0；贴地方式、深度与次序未证（缺证7） |
| P9 | 水上splat的Scale、颜色与两段key取别名行，贴图与格行列仍取INIT行 | R84 E8称76C4A0只读INIT；别名行取用为外推 |
| P10 | 水上判定只在出生时做一次，splat存活期间不跟水位 | 7646D0出生时取z＝lvl；逐帧更新是否重判未证（缺证7）。运行时无原生路径改水位（work52 §3） |

## 5. 崖坡遮挡（第3项）：未见问题，本轮不改

- 找例：临时只读扫描（不入产品）在DotA找出24处贴地图矩形跨两层或含斜坡点的建筑影子／ubersplat。能出帧的测试图里只有DotA有这类摆放：TD与busiwufu无预放单位。B351的etol三处只含斜坡标、层相同，另有nico (−10304,9472)真跨3–4层，但该图开图后不出新帧；0D736B6F与Icecrown开图失败（§10）。
- 逐格核对：另一临时工具逐cell求“崖格（四角层不同且无斜坡标）／斜坡格”上的ubersplat texel alpha（只读SLK默认值），再逐个查war3map.w3u。ngme、ngad、ndrg、nmer的w3u把`uubs`（nmer、ndrg另把`ushb`）置空，产品正确不画。品红诊断版（§8）在ngme六个近景机位与正常版逐像素相同，证实这些splat确实没画。真正跨崖又有不透明texel的是emow (−5344,−3936)（cell(22,34) alpha最大0.73、覆盖均值0.01）和uzig (2720,4704)（cell(83,100) alpha最大0.13）。两处图像矩形只擦过崖格靠台地一侧14–52单位的窄条。
- 看图：品红诊断版中，emow与uzig的splat都止于台地崖沿，没有一片上到崖岩面，也没有被崖岩遮掉一半的悬片（`diag-diff/e-emow-cell-top-pair.png`、`e-emow-cell-sw-pair.png`、`e-uzig-cell-top-pair.png`）。
- 机制：贴地网格每cell四角取`State.Point`，与地表同对角线。斜坡格与地表共形，只抬+1。崖格的quad在两层高之间斜拉，与原0x6F740F10一致（填充器无崖格分支）。网格不写深度、LEQUAL，画在崖岩之后，被崖岩挡住的部分自然不显示，与原生同理。因此不加崖格裁剪或压平。
- 未实现：原角点(+12)bit3的Z＋20。它对应V3 `NativePointRecord.Words[3]&0x08`（special terrain doodad覆盖位）。测试图中只有Icecrown 4913CAE9有special doodad（YCr2×1、YCr3×2），但前后两版都打不开，无法看图验证，本轮不动。

## 6. 亮地表强度（第4项）：与原式一致

- 选图：弓箭手小塔防与busiwufu无预放单位，改用rpg里的Lordaeron 9108F70D（Ldrt土地上的农民／步兵／骑士）、Lordaeron 236DB6DA（狼群、英雄与地毯）、Dalaran Ruins 16DC2C51（生命之树EMDA）。
- 量法：关雾、正午、暂停全局时钟900ms。正常版与“不画任何静态贴地图”诊断版同机位逐像素相除，只取三通道比一致（差≤0.06～0.08）的像素。
- 单位影子：骑士影子核心沿线的地面亮度比为0.50–0.59。一致变暗像素的p25–中位数，9108正午为0.52–0.59，斜看为0.51–0.56，236D狼群p10–p25为0.51–0.56。理论值：Shadow.blp中心alpha 191，ShadowImageColor alpha 170，1−170/255×191/255≈0.50。夜景地面亮度中位约10，量化噪声过大，不作数。
- ubersplat：Dalaran生命之树EMDA按贴图覆盖草地，边缘渐隐正常（`ratio/f-x1-etol-crop.png`）。236D狼群影子在土地上形状、深浅自然（`ratio/f-l3-creeps-crop.png`）。
- 域外观察（未查成因）：诊断版正午关雾时，9108地面平均RGB为(24,17,11)，而该点Ldrt贴图首格平均为(145,101,54)，整帧约为贴图亮度的1/6。DotA（Felwood）地面亮度中位只有5–10。正常版与诊断版同样暗，与贴地图无关，不影响上面的比值结论。成因应在DNC／地表光照域，本轮未查。

## 7. 缺证请求

1. `0x6F741330`逐行：bit10是否写顶点alpha或色，取哪个水面量（深度LUT、GlobalRGBA或其它），无水或全干cell怎么处理。
2. `sub_6F64C1E0`调`sub_6F76F4E0(1)`时的this与实参；`sub_6F73C770`与`sub_6F73CBE0`是否都以1调用。
3. `sub_6F737620`的a4＝1／2与0x200记录的对应（mode1只画无0x200记录、mode2只画0x200记录的解读）；原生画水的passId（n1表与work63 §5不一致）。
4. 原生水面是否写深度；陆上type0影子在水下是否可见或被水挡住。
5. `dword_6FA585A0[type+above*6]`各层的D3D9状态，特别是type0 above层。
6. `sub_6F76E630`／`0x6F72DF50`／`0x6F72E430`取哪个角点（最近、左下或插值）以及事件Z的来源；`sub_6F76E7D0`单例正文、读Terrain.slk哪一列，荒芜是否参与。
7. splat水上分支的贴地方式、深度状态与帧内次序；splat Sound列的消费者。
8. 角点(+12)bit3的语义；若为special doodad覆盖，Z＋20是否对所有image type生效，原生运行时是否改写该位。

## 8. 看图

本轮获准构建并启动产品，只用于看图。构建命令同R83（`go build -trimpath -buildvcs=false -ldflags=-linkmode=external`）。

| 名 | 来源 | 产物（MAIN `bin/0.17.52/r89-ground-image/`） |
|---|---|---|
| after | 本轮终态源码 | `terrain-studio-dev.exe` |
| before | R83 fix2（0.17.51，不含R84） | MAIN `bin/0.17.52/r83-visual/terrain-studio-dev-fix2.exe`，只读运行 |
| diag-splat | 终态＋临时补丁：静态ubersplat染品红 | `diag-splat/terrain-studio-dev.exe` |
| diag-noimg | 终态＋临时补丁：不画任何静态贴地图 | `diag-noimg/terrain-studio-dev.exe` |

两个诊断补丁都在构建后立即还原，`ground_image.go` SHA256还原前后同为`a4dbe644…dfd`，产品源码不含诊断代码。

截图在worktree `bin/0.17.52/r89-ground-image/shots/`：`before/`、`after/`为同参前后对照，`diff/`为前｜后｜差×4拼图，`diag/`与`diag-diff/`为品红对照，`noimg/`与`ratio/`为比值热图与裁切，`enh/`为增益图。驱动与统计脚本在`tmp/wt/r89-ground-image-temp/tools/`（`r89shots.py`、`r89diff.py`、`r89ratio.py`）。每次只停自己Popen的PID，PID与退出码记入各组`summary-*.json`。

- DotA前后对照：`dota-cliff-ngme`逐像素相同；`dota-ramp-ndfl`变化0.62%，呈带状，不在贴地图上；四个水面机位变化4–10%，亮暗混杂，来自Roshan姿态与粒子（只固定了全局时钟）。uktn (2457,−599)的水面影子被Roshan本体盖住，`diff/dota-water-uktn-low-crop.png`与`dota-water-uktn-side-crop.png`裁切看不出差别。水面影子只能由§9的网格与alpha测试证明。
- 贴地图统计（DotA）：before Records 189／Shadows 103／Meshes 189；after Records 202／Shadows 116／Meshes 190／WaterShadows 13。13张水面影子中只有uktn一张落在湿cell上建了网格。
- 236DB6DA有WaterShadows 30，9108F70D有3，16DC2C51有3，均无湿cell，不建网格。

## 9. 改动文件与测试

| 域 | 文件 |
|---|---|
| render新 | `ground_water.go`、`assets/groundimage.vert`＋`.spv`、`ground_water_r89_test.go` |
| render改 | `ground_image.go`、`ground_splat.go`、`frame.go`、`renderer.go`、`terrain_schedule.go`、`types.go` |
| sceneimport改 | `ground_image_resources.go`、`event_resources.go`、`import.go`；新`ground_water_r89_test.go` |
| app新 | `event_ground.go`、`event_ground_r89_test.go` |
| app改 | `event_runtime.go`、`shore_runtime.go` |
| 文档 | 本文件；R78／R84两处指针 |

新测试：render `TestR89WaterShadowMeshAlphaAndPass`（统计、陆上16 cell／水上12 cell、4种alpha、陆上在模型／水队列前而水面影子在其后、(2,2)抬到40后顶点41与alpha 10/255）、`TestR89WaterShadowScheduledFirstWater`（R14夹具浅水笔刷，调度路径水面影子顶点36、水皮抬起36）、`TestR89WaterShadowWithoutWaterSystem`、`TestR89WaterGroundSplatQuadAndPass`；app `TestR89EventSplatWaterBranchAndFootprintGate`；sceneimport `TestR89SceneImportShadowOnWaterAndFootprints`、`TestR89SceneImportSplatWaterAlias`、`TestR89SceneImportRealClientWaterRows`（设`TERRAIN_V3_R78_GAME_DIRECTORY`：带EVTS模型60，SPL/FPT绑定184，其中有Water别名行180）。

直接受影响旧测试：render `TestR78GroundImageMeshDrawOrderAndLocalRebuild`、`TestR78GroundImageScheduledHeightRebuild`、`TestR84GroundSplatMeshAtlasDrawAndValidation`、`TestR83CliffLocalLightChunkSlots`、`TestR83GroundImageLocalLightChunkSlots`；app `TestR84EventCrossingSpawnSplatPauseSeekHideReframe`、`TestR84EventSplatLifecyclePolicy`、`TestR77AttachmentNestedLifecycleAndRecovery`（设`TERRAIN_V3_R77_INPUT_DIRECTORY`，覆盖`installEffects`暖恢复）；sceneimport `TestR84SceneImportEventResourcesAndMark`、`TestR84SceneImportRealClientEventResources`、`TestR78SceneImportObjectShadowsAndUberSplat`、`TestR78SceneImportRealClientShadowRows`。全部通过，无skip。`go build ./internal/... ./cmd/...`、gofmt与render／app／sceneimport三包vet通过。未跑race、整包回归与`scripts/build.ps1`。

## 10. 已知缺口

- splat Sound列不做；角点bit3的Z＋20未实现（§5）。
- 陆上影子与水的先后、水是否写深度未按原生定（P5）。
- 水面影子在真实图上没有不被遮挡的看图证据，只有测试证明。
- 未做race、产品构建脚本、HTTP冷开／保存验收。
- 开图失败：Icecrown 4913CAE9前后两版都失败，after报冷三CP构造峰值725388679>536870912，before报“崖坡schedule-freeze：票据/目录freeze首次分配前信用不足”；B351前后两版开图后都等新帧超时，日志为同一schedule-freeze信用不足。0D736B6F只在after试过，冷预算1386884968>536870912，已从计划移出。R89使`EventResourceBinding`由196B增至260B，冷账按每模型绑定数计，量级为KB，不足以造成上述百MB级超出；R79／R84对冷账的影响本轮未拆。
- 域外观察：整帧亮度偏暗（§6）；Dalaran 16DC2C51的etol在截图里只见EMDA与粒子、不见树体，w3u对etol无修改，成因未查。
