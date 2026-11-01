# R85e：0.17.52集中验收驱动准备

起点f0d7c6d（MAIN），分支codex/r85e-accept-prep。本轮只备驱动与计划并试跑新增部分一次，正式验收由根在最终SHA上跑。产品代码与版本文件未改。

## 1. 驱动与计划位置

驱动和计划在`tmp/`（git忽略），不入库：

- `tmp/accept-0.17.52/accept.py`：由`tmp/r86-accept/accept.py`复制后增改；原件与`plan-r0.json`未动。工作目录改为`tmp/accept-0.17.52/work/<run>`。
- `tmp/accept-0.17.52/plan-r0.json`：原样复制。
- `tmp/accept-0.17.52/plan-r1.json`：plan-r0的12图原视图不变，追加§2的视图与`bigedit`段（大图编辑目标2FA382DA）。
- `tmp/accept-0.17.52/plan-r1-dota-bigedit.json`：与plan-r1只差`bigedit`段，大图编辑改用DotA（见§4.3）。
- plan由worktree内`tmp/r85e/mkplan.py`从plan-r0生成。

同目录另有`gpu-gate-tests.py`、`gpu-gates.sh`、`mirror-frozen.py`、`runs/`，不是本轮所写，未动。

## 2. 新增选项与步骤

视图选项（`stage maps`）：

- `fogSource`（none/map）、`lighting`、`showSky`：与`hour`、`fogOff`合成一条terrain.view。`fogSource`不与`fogOff`同用。
- `showMapWeather`：按R85d契约单独提交一条terrain.view；打开时等到`Weather.AliveCount>0`再取景。
- `focusType: "wet"`：最大水域选点。整图读点，取可见水点（水标志0x40且水皮高于地面）的4连通最大分量；目标为该分量内离包围盒中心最近的点；距离取`clamp(跨度×0.8, 1500, 6000)`。水皮按产品`WaterCorner`公式：水字低14位×0.25−2048＋类型height×128。类型height取LSha的−0.7，是近似；4913CAE9实为YSha。
- 每张截图的`display`段记录读面：FogSource、FogMode、MapFogOrigin、MapFog、Lighting、ShowSky、SkyModel、Render.Sky.Hidden／Draws、MapWeatherCount、ShowMapWeather、Weather.MapWeatherShown／RegionCount／EmitterCount／AliveCount。wet视图另记`wet`段（分量点数、包围盒、可见水与标志水总数）。

命令行：

- `--views a,b`：只跑这些视图名，无剩余视图的地图不打开。视图名有重名（wet-max、brazier-night），须配合`--only`。
- `--out`：产物目录，须在项目`bin`下。
- `--stage bigedit|bigreopen`，`--edit composite|water`：见下。

大图编辑（`stage bigedit`）：

- 选块：`dry_blocks`列出12×12点无水、无荒芜、无斜坡且同为常见层的干地块，按离中心距离排序。常见层只在干地点上统计（2FA382DA水点过半，全图常见层是水底层）。离线核对：DotA、3F515EEB、C24C20F0三图的`pick_rect`与原驱动结果相同，原edit阶段选点不变。
- 第一块做复合笔刷，`Structure`为shallow＋CliffID，`Material`为ground＋GroundID＋Variation，`Height`为raise，size 2，一笔。
- 相距至少16点的另一块做水批（Tool shallow＋Water.CliffID），一笔。
- 每笔依次：前后截图、撤销、重做、恢复，再存成`big-<名>.w3x`，记WrittenMembers。第二笔接在第一次保存后的同一文档上。
- `stage bigreopen --edit <名>`：新进程冷开该次保存。该笔及之前各笔的矩形须等于编辑后点值，放置数不变。两次保存各开一个新PID。

## 3. 试跑

EXE：`bin/0.17.52/verification/r85e/terrain-studio-dev.exe`，由f0d7c6d源码`go build`而得，SHA256为`045e83967e451f40b13af4917a58e9cae49663cb675a0169273235f5c773f226`。12图旧视图未重跑。产品EXE同一时间只开一个。

### 3.1 新视图（maps-new，ok）

产物在`bin/0.17.52/verification/r85e/maps-new/`：

- `0D736B6F-fog-map.png`／`0D736B6F-fog-none.png`：同机位。map时FogSource=map、FogMode=1、MapFogOrigin=w3i（线性，3000—5000，0.5，黑），远处林地被雾吞成黑；none时远处可见。
- `4913CAE9-map-weather-snow.png`：MapWeatherShown=true，RegionCount 8，EmitterCount 815，AliveCount 66521，雪花可见。
- `0A7FC06D-brazier-night.png`：R89d机位，eye(4576,−1826.8,766.0)、target(4576,−1184,0)，hour 0，FogSource none。
- `F177E9C7-wet-max.png`：最大分量为全图外海（19460点），截到海与岛岸。

首轮4913CAE9 wet-max只按水标志选点，落在西南角一片标志有水、实际水皮低于地面的雪地（标志水2681点，可见水仅705点）。改为可见水规则后，在`maps-4913CAE9-r2/`重跑map-weather-snow与wet-max，ok：`4913CAE9-wet-max.png`截到东南部湖面（196点）。离线复核：用原始w3e点按只看水标志的规则重算，两图结果与试跑一致，说明`/v1/terrain`点即w3e原字节。F177E9C7新旧规则选点相同，无需重跑。

### 3.2 大图编辑（plan-r1目标，未跑通）

- 3F515EEB（353²，带荒芜）：`brush.begin`被拒，报“完整Ramp冷目录未准备”，见`bigedit-3F515EEB-ramp-unready/`。
- 2FA382DA（257²，荒芜1196点）：开图约2秒后渲染器报“PRE2候选与旧flight同时峰值”，此后不再出帧，截图与settled都超时。按规则重跑一次，结果相同；不动相机重跑也相同。打开后暂停时钟也不行：renderBlocked后播放命令被拒，报“画面恢复前不能改变模型播放状态”。见`bigedit-2FA382DA*`。其中`-default`与`-pause`两次用了临时的“不动相机”“开图即暂停”选项，无效，已从驱动删去。

### 3.3 大图编辑步骤改在DotA试跑（ok）

为验证驱动的bigedit／bigreopen与真实图写集，用plan-r1-dota-bigedit在DotA（129×129，带荒芜）上跑一次。产物在`bigedit-dota/`、`bigreopen-dota-composite/`、`bigreopen-dota-water/`：

| 笔 | 矩形 | 变点 | 撤销／重做／恢复 | Save修订 | WrittenMembers | 新PID冷开 |
|---|---|---|---|---|---|---|
| 复合 | [70,30,73,33] | 16 | 均相符 | 4 | war3map.w3e、war3map.wpm | 相符，放置5202 |
| 水批 | [28,66,31,69] | 16 | 均相符 | 7 | war3map.w3e、war3map.wpm | 两笔矩形都相符，放置5202 |

编辑、两次冷开分属三个PID（272976、270412、215192）。`big-composite-after.png`可见浅水池与土地沿。

## 4. 发现的问题（只记录，未修）

### 4.1 大图荒芜图上复合笔刷不可用

全库共15张≥257、带荒芜的图。对其中9张开图读`CliffCatalog.Preparation`：

- 7张为unavailable／`ramp-ground-decode-and-upload`，报“崖坡预算前置拒绝”：3F515EEB、C24C20F0、045E5D49、67B0DF38、76D29758、C813AFB5、EEC2DCB6。例：3F515EEB的City_Dirt.tga需12583000、剩8122263。
- D1FE4C13开图失败：“地表Frok尺寸不符合原4行4/8列”（崖坡冷准备ground-atlas，Lordf_Rock.tga）。
- 只有2FA382DA（11种地表）拓扑就绪，但它撞上§4.2。

所以R86d修的“257及以上复合笔刷CapacityExceeded”，在已查的真实大图上走不到；R86d的测试用的是合成193／257夹具。大图上的水批是否可达未单独试：bigedit先做复合，复合被拒即中止。

### 4.2 PRE2预算门使画面停在失败态

2FA382DA、C813AFB5、EEC2DCB6开图后数秒内报“PRE2候选与旧flight同时峰值”（`internal/render/pre2_frame.go`，64MiB门），之后renderBlocked，编辑与播放都被拒。

为排除R85c，做了一个对照EXE`terrain-studio-dev-oldfit.exe`：把camera.go两处fit公式回退为R85c前的写法后构建，源码已还原。用它开2FA382DA同样失败。开图时机位为中心近景（eye(0,−358.4,409.6)），两版只差Far值；另外移到编辑点近景的运行也失败。据此判断与R85c的远裁剪／fit改动无关。

### 4.3 正式验收的bigedit目标待根定

plan-r1按要求取2FA382DA，在§4.2修复前跑不通。plan-r1-dota-bigedit可跑，但DotA不足257，不覆盖R86d那一类。

### 4.4 关闭地图天气后计数残留（R85d代码，未改）

4913CAE9关闭地图天气后，Weather读面为RegionCount 0、EmitterCount 7、AliveCount 6—7，不归零。原因：Remove后退役发射器仍在排空，而关闭时恢复了打开前的宿主（门关、owner不步进），它们冻结。门关时Freeze不输出发射器，画面无影响；只是读面会让人误读为仍有天气。若要归零，需定“预览建的天气系统在关闭时是否整体丢弃”，这涉及与显式weather的交互，本轮未改。

### 4.5 其他

- Save写集随编辑类别而定：Save只有三个写点（w3e、doo、wpm）。复合与水批写w3e＋wpm，不写doo。根所见raise写doo＋w3e。旧editdoc用例`TestResidentArchiveSaveAndReopen`断言写3个成员，对应它同时加放置、改高度并触发寻路，不是真实图的通则。
- 0D736B6F红屋顶的黑斑点在雾开与雾关两张里都有，与雾无关，未查。
- 2FA382DA在R85b开图失败，现在能开（R86d后）。

## 5. 未完成

- plan-r1的bigedit在2FA382DA上未跑通（§4.2）。
- `lighting`、`showSky`两个视图选项已接线，但本轮没有试跑视图用到它们。
- 正式验收（12图旧视图、edit／reopen、GPU门）由根跑。
