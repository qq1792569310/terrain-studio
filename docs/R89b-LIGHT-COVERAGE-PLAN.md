# R89b：正午光照方向、Dalaran生命之树、Icecrown角点抬升

2026-11-01。worktree `tmp/wt/r89-ground-image`（分支codex/r89b-light-coverage），起点MAIN `9ca0cdd`（含R86、R87、R88、R88b）。本轮未提交；版本文件未改，CLI仍报0.17.52。尚待根集中验收：R73／R70 GPU门、race、产品构建脚本。

## 1. 范围

1. 正午偏暗：Lordaeron图正午关雾，地面渲染为RGB 24,17,11，贴图本身是145,101,54。
2. Dalaran图16DC2C51的生命之树：只见脚下splat和粒子，不见树体。
3. Icecrown图4913CAE9：用当前分支再试打开；能打开则实现角点`+12` bit3的Z＋20。

本轮没有新的IDA／原生取证，只复用下列已有记录与客户端只读核对。

## 2. 正午偏暗：根因是DNC灯方向含了节点平移

### 2.1 光照链逐环核对

地表片元输出＝贴图×clamp(ambient＋Σdiffuse·max(dot(n,−dir),0))，再按雾混合（`assets/frame.glsl`的`dncLight`，`terrain.vert`／`terrain.frag`）。用临时工具按产品同一mdx路径取样（`tmp/r89b-scratch/dnc`），逐环结果如下：

| 环节 | 实测 | 结论 |
|---|---|---|
| 小时→DNC帧 | MiscData ScaledAnimTime=60、DayHours=24，12时→帧30333（Stand 333..60333） | 正确 |
| 模型选择 | 三张图w3i的LightTileset都为0，按地图tileset选：l4为L→DNCLordaeron；DotA与R77图为C→DNCFelwood | 正确 |
| 颜色与强度 | Lordaeron地表：diffuse 253/255×1.3＝1.290，ambient (214,214,250)/255×0.2＝(0.168,0.168,0.196) | 与KKWE实测SetLight（diffuse 1.2898，ambient 0.1678,0.1678,0.1953）一致 |
| 雾关闭 | mode0不混雾 | 不影响亮度 |
| 方向 | 旧式对(0,0,−1,1)作含平移点变换（节点世界矩阵的平移全来自pivot），得R(d−p)+p＝(328.409,190.384,189.253)；归一化并XZY换轴后太阳朝上，平地dot(up,−dir)＝−0.446，diffuse为0 | **错误点** |

旧方向下平地只剩ambient：0.168×(145,101,54)＝(24,17,9)，蓝通道0.196×54＝11，与实测24,17,11逐通道吻合。

### 2.2 原生证据

- KKWE SetLight实测（`war3dll/work18_boundary_oracle/dnc-current-light-snapshot.json`）：地表slot0为type3方向光，dir＝(0.6755,0.4059,−0.6157)。光记录words2–4存同一向量。
- DNCLordaeronTerrain的LITE节点"FDirectSun"：pivot (30.4879,−24.1937,444.411)，单旋转键(0.3815389,−0.21586396,−0.4425869,0.78227085)。R·(0,0,−1)＝(0.675456,0.405856,−0.615662)，与实测逐分量一致；含平移结果R(d−p)+p＝(328,190,189)，与实测不符。
- 游戏asm（`work37_native_vs_kaiju_render/evidence/r69/a-dnc-callbacks-and-light-record.txt`第973–1213行）：77F1D0把记录置(0,0,−1)，复制48B栈顶，调`sub_6F780200(1)`（跳到`sub_6F87DCE0(栈顶,1)`，709B，内含sqrt，未逐行），再由`sub_6F1AAAF0`作点变换。R73据点变换推出“含平移”；实测说明进入1AAAF0的矩阵已无平移，即mode1去掉了平移。mode1是否另做基向量归一化未逐行（§5-1）。

### 2.3 修法

`internal/war3/mdx/dnc_light.go`的`dncLightPoint`只取节点世界矩阵线性部分，返回−第三列（R·(0,0,−1)）；平移与pivot不进方向。地表灯与单位灯同一路径，所以单位也改为按太阳方向受光，此前只有ambient。Lordaeron／Felwood／Dalaran／Ashenvale的地表与单位DNC共8个模型都只有同一个LITE节点，该节点只有单个旋转键，无平移轨、无缩放轨，所以非均匀缩放与平移轨的取舍在现有数据中都不出现。

这推翻了R73“(0,0,−1,1)含平移点变换”的规则（R73计划第15、89行；R88计划第31行表中“R73 DNC灯…不动”）。R73夹具灯只有平移轨，修后午夜方向与正午同为−Z：

- mdx与app的R73测试期望改为(0,0,−1)，XZY为(0,−1,0)。
- render的`R73TestReadOracle`在读表后把午夜两样本改用正午方向，GPU控点改取表内已有的`withoutTranslationRGBA`：terrain [255,0,0,255]，unit_lit [0,0,255,255]；unit_unshaded无此字段，保持白255。oracle文件本身未改。根若要冻结新值，应另出r1表。

新测`TestR89bDNCSunDirectionMatchesKKWE`用真实FDirectSun的pivot与单个旋转键、另加一条平移轨编MDL夹具，按{60,24}编译、取12时，方向与KKWE实测(0.675456,0.405856,−0.615662)差在1e−5内。

### 2.4 预期亮度

平地法线(0,0,1)，修后dot(n,−dir)＝0.6157，地面系数＝ambient＋1.290×0.6157＝ambient＋0.794：

- Lordaeron：(0.962,0.962,0.990)，地面应为≈(139,97,53)；修后÷修前预期为5.73／5.73／5.05。
- Felwood：ambient (0.190,0.250,0.235)，系数＝(0.984,1.044→1,1.029→1)，修后÷修前预期为5.18／4.00／4.26（G、B在着色器里截到1）。

地表混合按×1（MODULATE）实现。项目内没有逐行原生证据区分×1与×2，§5-4列为缺证；下表Lordaeron实测与×1预测逐通道差≤2%，若为×2，平地会整片饱和。

### 2.5 修前修后（逐像素相除）

同参数（正午12时、关雾、暂停于全局900ms、1280×780），修前EXE为HEAD的`dnc_light.go`，修后EXE只换此修法。计入像素：修前三通道都≥8且修后都<255。中心窗取画面中央1/5×1/5的逐通道中位数。

| 图 | 镜头 | 比中位R/G/B | 亮度比P10/P50/P90 | 中心窗修前→修后 |
|---|---|---|---|---|
| Lordaeron l4 9108F70D | l4-noon（-110,-60） | 5.73／5.74／5.06 | 5.61／5.69／5.77 | (23,15,9)→(119,79,43) |
| Lordaeron l4 | l4-noon-wide | 5.74／5.74／5.07 | 5.62／5.69／5.77 | (24,17,10)→(137,95,51) |
| Felwood R77冻结图 | r77-sentinel（-5300,-5700） | 2.04／1.79／1.84 | 0.95／1.85／4.25 | (3,14,6)→(17,53,25) |
| Felwood R77冻结图 | r77-etol（-5760,-6144） | 2.96／2.36／2.46 | 0.95／2.49／4.22 | (29,29,13)→(62,50,21) |
| Felwood DotA | dota-scourge（4700,3800） | 3.83／2.78／3.88 | 1.00／3.00／4.34 | (4,10,7)→(23,39,29) |
| Felwood DotA | dota-cliff-slope（-5344,-3936） | 2.53／2.09／2.18 | 1.00／2.22／4.29 | (13,18,11)→(36,54,32) |

- Lordaeron平地整帧比集中在5.6–5.8，与预测5.73／5.73／5.05一致；wide中心窗(137,95,51)与预测(139,97,53)差≤2。l4-noon中心窗含单位与影子，不按平地比。
- Felwood两图的P90（4.2–4.3）与平地预测的亮度比一致。R77图由DotA派生，二者w3i相同，不算两份独立样本。DotA中心窗的G、B比为3.9、4.1，与预测4.00／4.26相符；R通道修前只有4，量化误差大。
- Felwood中位数较低、P10≈1，来源包括：背光崖壁（太阳在西南方天空，镜头从东北看去，看到的崖壁朝东北，修前修后都只有ambient）；无光照层与粒子；修前8–15的暗像素量化。
- 修后近饱和（任一通道≥250）占比≤0.17%（dota-scourge），没有冲白。
- dota-cliff-slope崖顶的棕／蓝灰锯齿是修前就有的地表层过渡，修后只是变亮可见。
- 前后对照图在`bin/0.17.52/r89b-light-coverage/shots/ratio/*-ratio.png`，依次为修前｜修后｜亮度比（×32灰度）。

## 3. Dalaran生命之树：树体没有丢，按地图数据缩到0.01

- 对象是地图自定义单位`n001`“世界树”，只在地图`Units\UnitUI.slk`中定义（w3u无此条）：`file="thetree.mdl"`、`modelscale="0.01"`、`scale="-1"`、`ubersplat="EMDA"`、`buildingshadow="ShadowTreeofLife"`。
- `war3map.j`第118行`CreateUnit(p,'n001',4608.0,-4608.0,270.000)`；全文无SetUnitScale，也无其它对n001的调用。
- 图内`thetree.mdx`（886949B）可解析：36个geoset，extent (−348,−348,−206.1)–(348,348,527.6)。100根骨骼只在Birth（100000..160000）有缩放键，从0.01到1；预览姿态Stand（seq2，20000..23000）没有缩放键，骨骼缩放为1。
- 打开该图时unsupportedTotal为0，模型与材质都接纳。36个GEOA中33个在Stand窗（20000..23000）内无键，按默认alpha 1绘制；只有geoset 6、34、35在窗内有0键，Stand中隐藏。
- 近景看图（`x1-tree-close`／`x1-tree-close-side`，距120、FOV 12°）：粒子光团底部有一棵完整小树，高约5单位，即527.6×0.01；`x1-tree-mid`（距250）中只剩几个像素。

结论：V3没有在路径、模型字段、材质／层、冷预算或能力门上丢掉树体，而是按地图的modelscale 0.01画出约5单位高的小树。粒子与气泡仍比树体大两个数量级。对象modelscale是否同样缩放PRE2发射器与RIBB，本轮未查（§5-3）。本项未改代码。

## 4. Icecrown 4913CAE9：能打开；角点+12 bit3的Z＋20已实现

### 4.1 打开

R89修后EXE失败于`render/cliff_recovery.go`“冷三CP构造额外峰值声明725388679超过536870912”。当前分支的`cliff.InstanceBudgetBytes`为2GiB（R86），修后EXE冷开65.8s，unsupportedTotal为0，6张看图全部成功。打开问题本轮不需改码。

### 4.2 Z＋20

> R89g更正：Game.dll分配时清+12 bit3，全镜像无置位、无按位测试（batch01 #6），Z＋20原生不生效，已从渲染路径去掉，本节测试同删，见[R89g](R89g-NATIVE-INTAKE-PLAN.md) §2。

- 原生：`0x6F740F10`在水皮max之后读角点flag(+12)，bit3置位时该顶点Z＋20.0，最后加type偏移（work63 §5、02复核表）。work63没有确定该位的语义。
- V3：28B点记录中+12即`NativePointRecord.Words[3]`，其bit3（0x08）是5F2DF0写入的special doodad覆盖位（`water.WithSpecialCoverage`）。二者是同一位只按记录布局推得，**V3政策，待原生证**（§5-2）。
- 实现：`render/ground_image.go`的`groundImageMesh`读`state.NativePoints()`（Open时为含special覆盖的冷根，编辑时为候选后根），覆盖角点在`groundImageLift`之前加`groundImageSpecialLift`＝20。影子与ubersplat同一填充器，原式无type分支，所以两种都抬。旧dense夹具没有Native根，不抬。
- 新测`TestR89bGroundImageSpecialCoverLift`：9×9平地，special覆盖格点x,y∈[2,3]，影子cell[1,5)；16个覆盖顶点Z＝21，其余48个Z＝1。

### 4.3 看图

- 三处special：YCr3 tile(30,130)、YCr2 tile(10,180)、YCr3 tile(5,175)。pathtex（CaveCityCliff2base／3base.tga）都为12×12，footprint为3×3 cell，按`footprintRange`覆盖格点[X,X+2]×[Y,Y+2]。对应世界范围为[−256,4352]–[0,4608]、[−2816,10752]–[−2560,11008]、[−3456,10112]–[−3200,10368]。
- 贴地图只来自单位／物品（`sceneimport/ground_image_resources.go`）。全图223个placement、272个影子／ubersplat候选中，没有一个的贴地网格（按原拓扑取整tile）碰到覆盖格点；三处覆盖矩形1024以内也没有任何placement。
- 所以本图上Z＋20不改任何像素。带与不带Z＋20两版EXE同参看图（`shots/after`对`shots/after2`），四张special镜头的中央20%窗（special所在）逐像素相同；全帧差异在水面、单位姿态与粒子。暂停全局时钟后，Icecrown的水相位与部分单位姿态在两次进程间仍不同，本轮未查。
- Z＋20目前只有单元测试覆盖，测试图中没有可见实例。

## 5. 缺证请求

1. `sub_6F87DCE0(栈顶,1)`（mode1）逐行：是否清平移行；是否把3×3基向量归一化（sqrt所在）。以DNCLordaeronTerrain正午为例，给出进入`sub_6F1AAAF0`时的48B矩阵。
2. 角点(+12) bit3：原生运行时除5F2DF0外是否还有其它写者；Z＋20对type0影子与建筑ubersplat是否都生效。
3. 对象modelscale对PRE2发射器与RIBB的作用：同一单位modelscale=0.01时，原生粒子是否同比缩小。以Dalaran n001为例，对照原生截图。
4. 原生地表pass的颜色混合是MODULATE（×1）还是MODULATE2X。目前只有修后实测与×1预测吻合这一旁证。

## 6. 改动文件与测试

改动：

- `internal/war3/mdx/dnc_light.go`：`dncLightPoint`只取线性部分。
- `internal/war3/mdx/dnc_direction_r89b_test.go`（新）：真实FDirectSun夹具对KKWE方向。
- `internal/war3/mdx/dnc_game_r73_test.go`、`internal/app/dnc_time_r73_test.go`：R73午夜方向期望改为−Z。
- `internal/render/dnc_time_r73_test.go`：`R73DNCControl`加`WithoutTranslationRGBA`；`R73TestReadOracle`改午夜样本方向与GPU控点。
- `internal/render/ground_image.go`：special覆盖角点Z＋20。
- `internal/render/ground_image_special_r89b_test.go`（新）。

未碰R86b（`render/geometry_pack.go`、water相关文件、pre2粒子打包、`process_runtime.go`）与R87b（`war3/cliff/state.go`）范围。

测试（`-count=1`；冻结oracle与输入从MAIN只读复制到本worktree的gitignored `tmp/`、`bin/`）：

- mdx：`TestR89bDNCSunDirectionMatchesKKWE`、`TestR73DNCGame`、`TestR73DNCClock`、`TestR70GameDNCAnimatedColorNativeStores`、`TestR80LocalLightCompileAndSample`、`TestR77*`三条，通过。
- render：`TestR89bGroundImageSpecialCoverLift`、`TestR89Water*`四条、`TestR78GroundImage*`两条、`TestR73DNCTimeRenderConsumers`、`TestR70DNCColorConsumers`、`TestR75UnitItemRenderConsumers`、`TestR80LocalLight*`两条、`TestRendererEnvironmentOwnershipAndFrameIdentity`，通过。`TestR73DNCTimeGPU`、`TestR70DNCColorGPU`需根置`TERRAIN_V3_GPU_TEST=1`并预建GPU槽，本轮跳过。
- sceneimport：`TestR73SceneImportDNCTime`、`TestR70SceneImportDNCGameColor`、`TestSceneImportFixedDNCKeepsTwoDomainsAndRealColorRules`，通过。
- app：`TestR73DNCEnvironmentOwner`、`TestR75UnitItemGroundedLifecycle`、`TestR75UnitItemWarmRecoveryAndSave`、`TestR77AttachmentNestedLifecycleAndRecovery`，通过。
- 编译：`go build ./internal/... ./cmd/...`通过；改动文件gofmt无差异。

看图EXE：MAIN `bin/0.17.52/r89b-light-coverage/{before,after,after2}/terrain-studio-dev.exe`（before＝HEAD；after＝方向修法；after2＝方向修法＋Z＋20）。PNG与summary在本worktree `bin/0.17.52/r89b-light-coverage/shots/`。临时工具源码在`tmp/r89b-scratch/`，不入产品。

## 7. 已知缺口

- R73／R70 GPU门未在本轮执行，需根用新控点重跑；R73 oracle如需冻结新值，另出r1表。
- Z＋20在测试图上没有可见实例，只有单元测试覆盖。
- special doodad编辑只改覆盖位、不改作者7B时，贴地图能否收到dirty重建，本轮未核。
- Dalaran的粒子与树体比例差未查（§5-3）。
