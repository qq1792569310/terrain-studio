# R83：R78对象影子／ubersplat与R80局部灯的真实GPU看图

2026-11-01。worktree `tmp/wt/r83-visual`（分支codex/r83-visual），起点MAIN `21956b28b978f413e2453c7c949c09e90beb4733`（R77附件＋R78＋R80已并入）clean。按“War3 1.27大体一致”逐张看图；不是原机逐像素对照。版本文件未改，CLI仍报0.17.51。

## 1. EXE与进程

| 名 | 来源 | 产物（`bin/0.17.52/r83-visual/`） |
|---|---|---|
| dev | 21956b2未改动 | `terrain-studio-dev.exe` 39826627B |
| fix1 | 21956b2＋崖坡局部灯 | `terrain-studio-dev-fix1.exe` 39837108B |
| fix2 | fix1＋贴地图局部灯（本轮终态源码） | `terrain-studio-dev-fix2.exe` 39837108B |
| base | 已封存0.17.51（4fd30cd，R78／R80之前），只读运行作对照 | `bin/0.17.51/4fd30cd…/r77-product-r0/terrain-studio-kaiju-v3-0.17.51.exe`，复用其已完整的runtime目录，不写入 |

构建：`go build -trimpath -buildvcs=false -ldflags=-linkmode=external -o <产物> ./cmd/terrain-studio`（`scripts/build.ps1`的Go编译步，无windres；开发版缺版本资源仍可运行）。环境为`tmp/r77-resume/env.sh`，TMP／TEMP＝`tmp/wt/r83-visual-temp`，GOTMPDIR＝`bin/0.17.52/verification/r83-visual/go-work`。

启动参数`--project MAIN --work <私有会话目录> --game "D:\dzclient\Game\Warcraft III Frozen Throne" --width 1280 --height 800`，隐藏窗口；画面1280×780。工具与会话记录在`tmp/wt/r83-visual-temp/`（`tools/proc.py`按PID＋创建FILETIME＋镜像路径启停，`tools/client.py`走HTTP open／camera／terrain.view／playback／capture，`tools/img.py`做增益、并排、差分）。四个实例s0(base)／s1(dev)／s2(fix1)／s3(fix2)均由本工具启动，结束时按同身份停止（见`sessions/*/stop.json`）。

## 2. 截图与参数

全部PNG在`bin/0.17.52/r83-visual/`，前缀：`base-`＝0.17.51，无前缀＝dev，`fix1-`／`fix2-`＝修复版；`view/`下为看图用并排、增益与差分。所有截图暂停于GlobalElapsedMS 900，FOV 50°（`dota-day-zig-close`为40°），Near 8、Far 20000，雾保持地图默认（线性3000–5000、黑）。白天`TimeOfDayHours=12`，夜晚`0`。坐标为War3世界XYZ。

| 名 | Eye | Target | 用途 |
|---|---|---|---|
| sentinel-base／sentinel | (-5300,-7300,2300) | (-5300,-5700,1024) | 近卫基地总览 |
| etol-close | (-5760,-6850,1850) | (-5760,-6144,1024) | 生命之树近景 |
| ancients | (-6300,-5500,1750) | (-6300,-4800,1024) | 远古建筑与月井 |
| aow-top | (-6080,-4800,2400) | (-6080,-4608,1024) | 俯视影子／splat形状 |
| dragons | (-6800,-6850,1500) | (-6800,-6350,1024) | 酒馆英雄排与火坑 |
| satyr-top | (3063,-3880,1700) | (3063,-3781,1024) | 单位影子（nsat） |
| scourge-top／scourge | (4640,2800,2900)／(4700,2300,2500) | (4640,3100,1024)／(4700,3800,1024) | 天灾基地 |
| braziers | (2520,-1450,1650) | (2520,-650,768) | 四火盆与uktn |
| torch-satyr | (1290,2250,1900) | (1290,3000,1024) | 火把群透视 |
| torch-top | (1320,3450,2300) | (1320,3662,1000) | 火把(1320,3662)俯视，立在ramp／崖格上 |
| mid | (-400,-1300,1700) | (-400,-500,900) | 中路河道水面 |
| tower-mid-* | (-1440,-2150,1900)／(1024,-450,1900) | (-1440,-1824,896)／(1024,-128,896) | 坡边防御塔 |

地图：`r77-`＝`bin/0.17.51/acceptance/r77-attachment-input-r0/r77-attachments-0.17.51.w3x`（冷准备191张贴地图：影子104＝单位13＋建筑91，splat 87，全部建网格）；`dota-`＝`E:\temp\TerrainCopy\testmaps\DotA open全英雄未加密开源v2.6.3311.w3x`（原图只读打开，189张：影子103，splat 86）。两图都是Felwood光照与荒芜，正午本身就很暗；base同机位同样暗，不是R78／R80引入。

## 3. 观察结论

跨进程比较时模型动画相位不同（每进程随机起相），差分里的模型轮廓不作证据；地表、贴地图与灯池只在同机位比较。

### R78影子与ubersplat（`view/p-ancients.png`、`p-aow-top-zoom.png`、`d-aow-top.png`、`d-dota-scourge.png`）

- 方向与位置：所有建筑影子都向+X+Y（东北）伸出，单位影子同向。与数据一致：`ShadowHouse.blp` 9×9掩码的红anchor在(4,6)，实心区在anchor上方和右方；单位影子按shadowX/Y原点偏左下，也向东北。影子方向本身没有原机截图对照。
- 颜色：半透明暗色，没有黑块或白块。建筑影子按固定bshd shade色（约12,12,24,130）混合，约51%；单位影子`Shadow.blp`中心alpha 191×ShadowImageColor 170/255，约50%。Felwood草地很暗（正午约RGB 0,10,0），影子的绝对差很小，比例正确。
- 边缘：4–8倍增益下是低分辨率掩码线性过滤出的软边（十字形团块），没有1px外框或矩形框。UV越界discard，掩码与splat贴图边缘alpha都为0。
- 贴地：平地与坡边防御塔（`fix2-dota-day-tower-mid-*`）都贴地，没有浮起、穿插或z-fighting。
- ubersplat：每个建筑脚下居中一张，大小与建筑底座相称（ESMA 120／EMDA 200／USMA 170半边长）。橙褐外圈是`AncientUberSplat`、`NightElfUberSplat`贴图自带（`view/tex/splats-sheet.png`），不是伪影。天灾的`UndeadUberSplat`是暗色石圈，在Felwood上较淡。
- 层次：影子盖在splat之上，夜里两者都跟地表一起变暗。
- 单位：R77图的13个单位影子＝12个nsat＋1个uktn。酒馆英雄排（ndr*／n00*等）数据里没有unitShadow，脚下无影子是对的。

### R80局部灯（`view/p-night-torch-zoom.png`、`p-night-kt.png`、`p-day-torch.png`）

- 数据（客户端MPQ只读，`tmp/r83scan`）：TorchHumanOmni白光I=10、aI=0；brazieromni黄光(0.98,0.87,0.19)，KLAI动画9–10（War3x）；LanternPost0白光I=11。白火把照出灰白偏青的光池，原因是Felwood地表本身偏青，不是BGR错位。
- 范围与亮度：夜里火把光池约130单位内饱和、300单位处约0.2。没有整屏过曝，也没有全黑。火盆照亮近旁的大型中立模型（偏暖）和火盆碗本身，碗体只到橙色饱和，没有变白。
- 白天：光池还在，但淡，不会冲掉画面（`p3-dota-day-torch-top.png`）。
- 水：火盆在湖里，水面不受局部灯，湖底被照亮后透过半透明水面显得更亮，属正常。（“水面不受局部灯”：KKWE侧，Game结论不同，R89d已按Game改，Water.slk lighting为真的水型随所在chunk受同组局部灯，见[R89d](R89d-LIGHT-COVERAGE-PLAN.md)、手册核对M19、M40。此处DotA的湖是CSha、lighting=0，R89d后仍不受灯，这条观察不变。）
- 闪烁：fix2播放态同机位连拍4张，地表光池与崖格采样逐像素不变，只有火焰粒子本身变化（`view/d-torch-run.png`）。
- 原有画面：远离灯的地表、水面（`view/p-dota-mid.png`）、模型与base一致，没有破坏。

## 4. 发现并修复的视觉bug

### 4.1 火把立在ramp／崖格上，光池中心成暗块

现象：R80的P4让cliff不受局部灯，而War3的ramp与崖格整格由cliff模型画（含平顶）。火把(1320,3662)站在ramp格上，光池最亮处正好落在这块cliff上，成为硬边暗块；cliff格夜里约RGB 15,17,9，旁边地表约27,39,35。R77图与DotA原图同一位置都能复现。
- 前后：`view/p-fix1-torch-top.png`（dev｜fix1）、`view/p-fix1-torch-persp.png`、`view/p3-dota-night-torch-top.png`（base｜dev｜fix2）、`view/p3-dota-day-torch-top.png`。
- 修复后：cliff格约RGB 88,66,35，局部光因子约0.36，地表约0.30，两者一致。剩下的分界是cliff土色贴图比Felwood草地亮，不是光照断开。火盆照亮池壁（`view/p-fix1-braziers.png`）。差分（`view/d-fix1-torch-top.png`）只出现在灯附近的cliff格。
- 改动：`assets/cliff.vert`引入`local_light.glsl`（binding 7），在材质乘之前并入光和。cliff的32B push本来只剩state.w和material.w两个空word，每个放两个16位的“灯序+1”（0为空），所以cliff最多4盏，取同chunk选灯的前4盏。`cliff_material.go`给管线布局与绑定加binding 7；`cliff.go`的`cliffDraw`加`chunk uint16`（用原尾部填充，结构仍96B）；`cliff_frame.go`为实体与receiver写入chunk序；`local_light.go`新增`chunkLightSlots`按chunk缓存选灯，地表组、荒芜、shade与崖坡共用，另有`cliffLightWords`。无灯时两个word仍为0，与旧push逐字节相同。`cliff.vert.spv`用`glslc --target-env=vulkan1.1`重编（原文件先确认同参逐字节复现），`spirv-val`通过。（“cliff最多4盏”：Game结论不同，原生崖坡同地表每chunk最多8盏（手册核对M24），R89d已按Game改为与地表同上限，灯序移到灯表尾部chunk行，`cliffLightWords`已删，见[R89d](R89d-LIGHT-COVERAGE-PLAN.md)。4盏出自V3 push空间，不是KKWE结论。）

### 4.2 灯靠近建筑时，ubersplat在光池里成暗盘

现象：贴地图沿terrain.vert画，但push的world是单位阵，灯数为0。火把旁的建筑splat不受光，在亮地上成暗盘。R77图和DotA原图本身没有建筑靠灯（最近的是湖里的uktn），所以用s3内存Doc临时加一支LOtz于(-5930,-4560)复现。该修改未保存，随后重开地图丢弃。
- 前后：`view/p-fix2-aow-torch-zoom.png`、`view/p-fix2-aow-torch.png`（fix1｜fix2）。
- 改动：`ground_image.go`的push改为`terrainLightWorld(中心cell所在chunk)`，与该chunk地表同组灯、同格式。影子颜色近黑，受光几乎不变；splat与地表同亮。无灯时push仍为单位阵。远离灯的地方fix2与dev的地表、splat、影子像素一致（`view/d-fix2-aow-top.png`只剩模型相位差）。

### 4.3 V3政策（待原生证）

- cliff／ramp与贴地图都随所在地表chunk取同组局部灯；cliff受push空间限制只取前4盏，地表可取8减DNC方向灯数。只在同一chunk有超过4盏有效灯时两者才不同。（R89d已按Game改：cliff上限同地表，两者不再不同，见[R89d](R89d-LIGHT-COVERAGE-PLAN.md)。）
- 缺证请求：R80缺证第3条扩为：KKWE `0x5E5590`按chunk选灯后，cliff（`0x5806F0`）、shade overlay（`0x562430`）与image层8/9/13（work63 §9-1）绘制时是否开D3D光照、是否沿用该chunk的最后一次SetLight／LightEnable；最好附一组火把立在ramp上与火把贴近建筑的原机截图。

## 5. 测试

新增`internal/render/cliff_local_light_r83_test.go`：
- `TestR83CliffLocalLightChunkSlots`：结构大小96B；5盏同位灯时崖坡实体与receiver的push为`1|2<<16`、`3|4<<16`，同chunk地表灯数为5；崖坡管线有binding 7，绑定指向局部灯表。
- `TestR83GroundImageLocalLightChunkSlots`：无灯时贴地图push保持单位阵，有灯时带所在chunk的灯序与数量。

直接受影响旧测试一起跑（R67／R70／R73的冻结expected按测试相对路径复制到worktree忽略的`tmp/`）：render `TestR83*`、`TestR78GroundImage*`、`TestR80LocalLight*`、`TestR6Cliff*`（非GPU九个）、`TestR9Special*`（非GPU三个）、`TestR67FogEvaluation`、`TestR70DNCColorConsumers`、`TestR73DNCTimeRenderConsumers`、`TestR7Blight*`（非GPU八个）、`TestR3RendererPages*`、`TestRenderer*`。共48个PASS，2个SKIP为`TestRendererActualVulkan*`门控；`go vet ./internal/render/`通过。未跑整包、race或GPU测试矩阵。

## 6. 仍不一致或未查

- 既有缺陷，未修，与R78／R80无关：DotA原图打开后暂停闲置约1小时，地形维护报`地形维护失败：崖坡cost：加法溢出`，之后不再出新帧，`/v1/state` LastError带“画面恢复未完成”，相机请求等不到呈现。0.17.51（s0，开图后505次空维护，04:32:54）与dev（s1，489次，04:28:52）都出现，见各自`sessions/s*/work/native.log`。重开地图后恢复。fix2的s3会话未触发。这与0.17.51验收记录的“暂停时维护仍逐tick推进Order”相关，需另立任务定位哪项计数在累加。
- 没有原机截图对照：影子方向、splat尺寸、光池范围只按数据与贴图推断“大体一致”。
- 影子在水面（shadowOnWater）仍未实现。贴地图网格按点高贴地，在cliff格上可能被cliff几何遮住；本轮机位没有观察到明显问题，但没有专门检查。
- Felwood很暗，影子强度只能按比例判断；更亮的地形集（如Lordaeron）没有看。
- 未查：移动单位的影子、地上物品影子（两张图都没有地上物品）、HP0单位、作者编辑和Undo后在GPU上的重建、PRE2／RIBB受局部灯（政策本就不做）。
- 产物：`bin/0.17.52/r83-visual/`下3个开发版EXE、72张PNG、`view/`下46张看图辅助图；临时诊断程序`tmp/r83scan`、`tmp/r83splat`在worktree忽略的`tmp/`，不入产品。
