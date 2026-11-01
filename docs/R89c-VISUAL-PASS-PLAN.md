# R89c：光照修正后的整体看图、modelscale对PRE2／RIBB、special覆盖位dirty

2026-11-01。分支codex/r89c-visual-pass，基于MAIN a4ec245（含R86b、R87b、R79b），worktree `tmp/wt/r89-ground-image`。未提交；版本文件未改，由根统一升。本文件只记本轮实际看图与实测，不预填根验收结论。

## 1. 结论

| 项 | 结论 | 改码 |
|---|---|---|
| 1 整体看图 | 修方向后，DotA、Ashenvale、busiwufu、Dalaran受光正常：正午不过曝（全帧饱和像素≤1.2%），午夜不全黑（近黑像素由最多75%降到≤0.8%，地图外黑区除外）。发现一处明显错误：Lordaeron 0D736B6F地表、路面与屋顶正午、黄昏、午夜三时完全相同（地表比1.00）。原因是英雄H008的`remilia.mdx`带Type 2（Ambient）LITE，I=10；R80按无衰减方向光发布，全图朝上表面全天夹到1。已改为普通模型LITE一律点光（R80 P1改判） | `war3/mdx/local_light.go` |
| 1 其余 | Dalaran穹顶夜间绿色硬边矩形：由R80选灯键的aI项不衰减与每chunk 7槽造成，按现规则即如此，不改，列缺证。busiwufu云雾与蓝块不随时间变暗：模型层Unshaded（0x11），属原生应有 | 无 |
| 2 modelscale对PRE2／RIBB | V3与原生资料一致，无漏项：实例缩放进PRE2发射器世界（出生范围、速度），不进quad大小与重力；RIBB宽随节点世界矩阵（含缩放）。Dalaran n001粒子比树体大两个数量级按原生也如此。153图中带非1缩放且含PRE2或RIBB的对象34,035个，在123张图 | 无 |
| 3 special覆盖位dirty | HTTP实测：只清覆盖位的Remove及其撤销重做能触发重建，但只重建与`ChangedSurfaceCells`相交的记录，footprint外、只经覆盖角点相接的影子漏重建，Z＋20残留。已补按覆盖位差置脏 | `render/ground_image.go` |

## 2. 第1项：整体看图

### 2.1 方法

- 三个EXE同一驱动同一镜头：dark＝a4ec245上恢复9ca0cdd的`dnc_light.go`（R89b前方向，含平移）；lit＝a4ec245（R89b方向修法）；fix＝lit＋本轮两处改码。均放`bin/0.17.52/r89c-visual-pass/{dark,lit,fix}/`。
- 临时驱动与工具不入产品，放worktree外的`tmp/wt/r89-ground-image-temp/tools/`（`r89cshots.py`看图、`r89cspecial.py`第3项、`r89bratio.py`逐像素比、`r89csheet.py`拼板）；只读扫描源码在本worktree `tmp/r89c-scratch/`（objscale、litemodel、dncmap、specplan、sizes）。
- 每图暂停全局钟900ms，镜头固定（目标、距离、俯仰、偏航见`r89cshots.py`）。条件：正午12、黄昏18.5、午夜0（三者关雾），fog＝正午开地图默认雾，fogx＝正午强制线性雾600–3000。fogx在lit跑次开始后才加，lit无fogx图；dark与fix五个条件齐全。
- 加fogx的原因：五图默认雾都来自MiscData `TerrainZFog`（黑色、线性3000–5000；地图w3i雾自动接入仍属R17，未做）。本轮镜头距离1000–2600，20组fog／noon里16组逐像素相同（md5一致）；其余4组（ashen-center、busi-center、busi-fx、dota-sentinel）只有画面上沿远处被黑雾压暗（差>4的像素2.3%–36.6%）。fogx取默认雾色，默认雾为黑或关时用灰(0.55,0.6,0.68)，让近处也能看到雾。
- 指标：`r89bratio.py`逐像素lit÷dark亮度比中位（只计dark三通道≥8且lit<255的像素）；全帧近黑（max≤6）与饱和（max≥250）像素比例；中心30%窗中位RGB。
- 镜头：Lordaeron 0D736B6F（plaza月井＋灯、heroes英雄与建筑、lamps D006灯池、falls瀑布崖坡、water岸）；DotA（braziers火盆湖、torch坡上火把、sentinel、scourge、mid河道）；Ashenvale F177E9C7（shore、center）；busiwufu（water、fx缩放PRE2群、center）；Dalaran 16DC2C51（braziers、dome）。

### 2.2 dark→lit亮度比中位

| 镜头 | 正午 | 黄昏 | 午夜 |
|---|---|---|---|
| ashen-center | 3.50 | 2.62 | 1.77 |
| ashen-shore | 2.49 | 2.39 | 1.44 |
| busi-center | 5.50 | 7.84 | 4.84 |
| busi-fx | 1.10 | 1.10 | 1.06 |
| busi-water | 4.74 | 6.56 | 3.69 |
| dala-braziers | 5.52 | 1.50 | 1.23 |
| dala-dome | 4.27 | 1.60 | 1.37 |
| dota-braziers | 1.18 | 1.20 | 1.20 |
| dota-mid | 4.02 | 3.40 | 3.46 |
| dota-scourge | 2.85 | 1.48 | 1.50 |
| dota-sentinel | 1.85 | 1.56 | 1.34 |
| dota-torch | 2.96 | 2.65 | 1.94 |
| lord-falls | 1.70 | 1.37 | 1.15 |
| lord-heroes | 1.00 | 1.00 | 1.00 |
| lord-lamps | 1.00 | 1.00 | 1.00 |
| lord-plaza | 1.00 | 1.00 | 1.00 |
| lord-water | 2.73 | 1.00 | 1.00 |

比值1.00的Lordaeron镜头不是“方向修法无效”，见§2.4：该图朝上表面在dark与lit两版都被remilia的LITE（按方向光发布）夹到1；lord-water黄昏／午夜的1.00同因。busi-fx约1.1是因画面主体为Unshaded云雾。

### 2.3 近黑与饱和像素（全帧，max≤6为近黑，max≥250为饱和）

| 镜头 | dark近黑 | lit近黑 | lit饱和 |
|---|---|---|---|
| dota-scourge-night | 75.0% | 0.6% | 0.0% |
| dota-torch-night | 44.6% | 0.8% | 0.0% |
| ashen-center-night | 41.1% | 0.3% | 0.0% |
| dota-sentinel-night | 31.0% | 0.4% | 0.0% |
| dota-mid-night | 20.0% | 0.3% | 0.0% |
| dota-braziers-night | 14.2% | 0.6% | 0.1% |
| dala-braziers-night | 7.4% | 0.6% | 0.0% |
| dota-scourge-noon | 7.6% | 0.2% | 0.1% |
| lord-falls-noon／night | 7.0%／7.3% | 6.4%／6.5% | 0.0% |

其余镜头两版近黑都≤1.5%、饱和≤1.2%。lord-falls的6.4%是镜头左侧地图外黑区，不是受光问题。lit全部34张正午／午夜图全帧饱和≤1.2%（最高为lord-plaza月井光），没有过曝；背光面不再全黑（单位ambient保底，午夜Lordaeron单位ambient约(0.09,0.16,0.24)）。

### 2.4 Lordaeron 0D736B6F：一盏英雄灯照满全图（已修）

- 现象：lit版plaza草地、heroes路面、lamps路面中心窗正午／黄昏／午夜完全相同（如heroes三时都是(166,166,166)），只有水面与建筑侧墙随时间变。dark版同样如此，问题与R89b方向修法无关。
- 排查：该图无自带DNC，地表灯为客户端`DNCLordaeronTerrain.mdx`。全图LITE共79个对象（objscale只读统计）：D006路灯47、LObz火盆20、YOlb 4、YOr2 4、LOtz 2、ncop 1，均为Type 0；唯一例外是英雄H008（`war3mapImported\remilia.mdx`，坐标(5848,9832)），其LITE为Type 2（Ambient），静态I=10、aI=0。
- 机制：R80 P1把Type 1/2发布为无衰减方向光，方向取节点−Z（War3朝下）。选灯时方向族优先，于是每个地表chunk与每个模型都分到这盏灯：朝上表面N·L≈1，diffuse＝颜色×10，地表与屋顶全天夹到1；竖墙N·L≈0，只剩DNC，所以夜里墙变蓝、屋顶与地面不变；水不受局部灯，所以只有水正常变暗。（“水不受局部灯”：KKWE侧，Game结论不同，R89d已按Game改，Water.slk lighting为真的水型随所在chunk受同组局部灯，见[R89d](R89d-LIGHT-COVERAGE-PLAN.md)；此句描述R89c当时的画面。）
- 改判（**V3政策，待原生证**）：普通模型LITE不论Type一律点光，位置＝NodeWorld·pivot，衰减同Omni。依据：`docs/377` B2载LITE的Type、AttenuationStart/End都没有reader进44B记录，点／方向只由44B的gate(+4)决定；同一写入者下火把（Type 0）必为点光（原机火把只照近处），所以普通模型LITE应同为点光。R80 P1“按源Type分”与此证据不合。客户端MPQ里Type 1/2只见于DNC、天空、UI与1个过场doodad（R80统计），DNC走R73专用入口，不经此路。
- 影响面：153图1,317,285个对象中，模型带非Omni LITE的只有这1个（objscale `非Omni LITE=1`）。
- 实现：`war3/mdx/local_light.go`去掉`point`字段与方向光分支，Sample恒发布点光；`LocalLightCompilerABI` 1→2（编译语义变化，恢复key随之变化）。render侧方向灯路径（选灯方向族优先、shader w=0分支）保留不动，现无生产者。

lit→fix（Lordaeron，中心窗中位RGB）：

| 镜头 | lit 正午／午夜 | fix 正午 | fix 黄昏 | fix 午夜 | fix÷lit亮度中位 正午／午夜 |
|---|---|---|---|---|---|
| heroes路面 | (166,166,166)／同 | (160,160,165) | (129,142,162) | (52,88,133) | 0.97／0.50 |
| plaza草地 | (32,114,22)／同 | (32,111,22) | (26,99,22) | (11,62,18) | 0.98／0.53 |
| lamps路面 | (228,219,211)／同 | (142,148,130) | (116,131,127) | (61,93,106) | 1.00／0.91 |
| water水 | (42,48,147)／(15,28,119) | (41,47,146) | (32,41,142) | (13,26,117) | 0.98／0.80 |

lamps中心的浅色方块是放大11.25倍的`City_LowWall_ShortEndCap`（D00P），路面是放大17.9倍的`DML.mdx`（D00V，一个GEOS受光、一个Unshaded），车道线`center_line4.mdx`（D013）为Unshaded。这些是模型，受单位DNC（正午ambient约0.25），lit版被remilia灯照到贴图原色，fix版按单位DNC取约0.62倍。该镜头fix÷lit全帧亮度中位为1.00、P10为0.66（正午）／0.39（午夜），即变暗的像素是少数，集中在浅色方块等受光模型上；其余像素两版相同，未逐个归因。

### 2.5 Dalaran 16DC2C51穹顶：夜间绿色硬边矩形（不改，列缺证）

- 现象：dome午夜，四棵新年树（D002）围成的区域被一块按chunk对齐的青绿方块盖住，内(30,57,50)、外(26,33,40)；黄昏内外仅(60,57,49)／(57,51,48)，正午看不出。
- 来源：D002＝自定义ZPsh，`dfil newyeattree.mdl`，一盏Omni，Color／AmbColor按全局序列动画（暂停900ms约RGB(0.1,0.6,0.9)），I=100、aI=1。I=100时d=400衰减后仍×1.23，G、B在约450内夹到1。
- 硬边原因：地表每chunk一次选灯（chunk盒心），7槽（8减DNC地表1盏）。R80键＝I/(d²·q+1)＋aI，aI项不衰减。全图aI≥2的灯有41个（DOme 36、ZOrc 1，aI=2；D003 4，aI=5）。树灯键在d≈445外低于2、d≈219外低于5，所以离树稍远的chunk，7槽全给了远处这些aI≥2的灯，树灯落选；近树的chunk选中树灯，整个chunk被染青。边界即chunk边。
- 判断：这是R80现行选灯规则在本图的直接结果，渲染侧无打包或取数错误。原生是否同样出现，取决于键里哪项不衰减（R80把`rec+0x1C`推定为KLBI，B级）与原生选灯粒度（1024格缓存），都未证。正午、黄昏被DNC盖住，只有夜里显出。本轮不改，列缺证（§5-2）。

### 2.6 busiwufu与其余

- busiwufu的云雾、蓝色方块正午与午夜几乎同色（云(116,127,134)→(110,123,132)，蓝块(75,147,195)→(74,146,194)）。fx镜头900内对象：`wj_ZS3.mdx`（D0FJ×6，各层filter 2、shading 0x11）、`dimianwuqi2.mdx`、`diaoxiamg (4).mdx`、`gaoqingzhuangshi (19).mdx`等都是Unshaded（0x11）；受光的`st_shitou02/06.mdx`（shading 0）随时间正常变暗变蓝。原生Unshaded层不受光，属应有。
- DotA（tileset C，WorldEditData取`DNCFelwoodTerrain／Unit`）：地表、崖坡、水、建筑都随时间变化；午夜整体偏青，火盆与坡上火把夜里有光点。braziers右侧崖面中位dark正午(46,37,18)／午夜(14,22,10)近黑9.0%，lit正午(137,97,55)／午夜(42,74,37)近黑0.7%。正午中心窗饱和0%。
- Ashenvale F177E9C7：center草原与林地、shore岸与水正常三档变暗；该图无缩放、无FX对象。

### 2.7 Lordaeron补拍：remilia所在处与RIBB

另拍三镜头（dark／lit／fix各15张）：remilia(5848,9832)、phoenix U009(−3919,2549，×2.5，RIBB)、paladin H000(2325,−806，RIBB)。中心窗中位RGB（正午／午夜）：

| 镜头 | lit | fix |
|---|---|---|
| remilia中心 | (38,31,19)／(35,31,19) | (38,31,19)／(30,28,18) |
| remilia画面边（离灯远） | (38,30,18)／(36,30,18) | (37,29,18)／(12,16,14) |
| paladin路面 | (168,168,168)／同 | (161,161,166)／(52,89,133) |
| paladin石地 | (105,108,121)／同 | (105,108,121)／(36,63,106) |
| phoenix砖地 | (149,136,118)／同 | (145,133,117)／(48,74,95) |

fix后remilia的灯只在其近处保持亮度，离开即随夜变暗，成为局部光池；离它一万多的paladin、phoenix处地面不再全天不变。phoenix的RIBB与PRE2三时同亮：其7个材质共8层shading都含0x1（Unshaded），属应有。本轮镜头里没有受光（非Unshaded）的RIBB实例，RIBB走单位DNC这一支未直接看到。

### 2.8 分类检查

| 类别 | 结果 |
|---|---|
| 地表 | 五图三时正常变暗，Lordaeron经§2.4修后同样；正午无饱和 |
| 崖坡 | DotA braziers崖面三时变化，近黑由dark午夜9.0%降到0.7%；无全黑面 |
| 水 | 三时变暗，fogx下趋雾色（如lord-water水(40,46,147)→(58,65,152)） |
| 单位、建筑 | 侧面受方向光、夜里偏蓝，背光面保ambient不全黑；Lordaeron屋顶与路面模型过亮已修 |
| 局部灯光池 | DotA火盆、坡上火把夜里可见；Dalaran见§2.5；remilia修后为局部光池（§2.7） |
| 影子、ubersplat | 目视：三时与fogx都与周围地表一致，未见深度冲突或浮起（未逐像素量） |
| 粒子、RIBB | 加色粒子（火盆、树灯、月井光）三时常亮；busi缩放PRE2群不受光，与材质一致；RIBB另拍phoenix、paladin（§2.7） |
| 雾 | fogx 600–3000对地表、崖、水、模型、贴地图一致生效；默认雾只在4个远镜头的画面上沿可见（§2.1） |

## 3. 第2项：对象modelscale对PRE2／RIBB

### 3.1 原生资料

| 事实 | 来源 |
|---|---|
| `emitterWorld = Mskin·T(nodePivot)·Rz(+π/2)`，“Mskin already contains the instance world transform”（即含缩放） | work15 `particle_evidence/README.md` 第54–67行（`6F77DB20` case 5、`6F1AAE00`） |
| 出生`position = emitterWorld·[local,1]`，`velocity = emitterWorld·[v,0]`：出生范围（Width／Length）与初速随矩阵缩放 | 同上第89–90行 |
| 重力为世界−Z，不随节点旋转（非ModelSpace） | 同上第122–127行 |
| 段scale是quad半边长：`vertex = center + corner·scale`，矩阵缩放不进quad大小 | 同上第144–182行；`pre2-age-color-scale-uv.json`（`6F1A1040`） |
| RIBB点已是WORLD，不再乘ModelWORLD | [R16](R16-RIBB-PLAN.md)第61行 |

### 3.2 V3实现（逐处与上表一致）

- 实例世界：`sceneimport/import.go:842`（doodad）与`unit_item_resources.go:536`（单位物品）把EffectiveScale＝摆放scale×DefinitionScale写进World。
- PRE2发射器世界：`mdx/pre2_sample.go:332`为pivot栈∘四分之一转，根来自`nativeNodePrepareRoot(ModelWorld)`。
- 出生与速度：`mdx/pre2_spawn.go:199–218`在`flags&0x200==0`时`p2spawnPosition(e.world,…)`、`PRE2TransformDirection(e.world,…)`。
- quad大小：`render/pre2_geometry.go:142／152／170`角点＝center＋`s.Scale`·corner，`s.Scale`为段scale，不含矩阵缩放。
- RIBB：`mdx/ribbon_ring.go:57–62`上向量取节点世界矩阵m[3..5]原值（含缩放），宽随实例缩放；重力在世界空间。
- LITE：位置＝含缩放的NodeWorld·pivot＋平移；衰减按世界距离，不随缩放（docs/377 B1）。

结论：实例缩放进PRE2出生范围与速度、RIBB宽与LITE位置；不进PRE2 quad大小、PRE2重力、RIBB重力与LITE衰减。V3无漏项，不改码。Dalaran n001缩到0.01后，出生范围与速度缩到1%，quad仍按段scale，所以粒子比树体大两个数量级，按上表原生也应如此（原机对照截图仍缺，见§5-3）。

### 3.3 真实资源统计（153张测试图，objscale只读扫描）

- 对象（doodad、可破坏物、单位、物品）1,317,285个，有效缩放非1的1,167,420个。
- 模型含PRE2 44,487（其中缩放34,018）；含RIBB 1,114（缩放688）；含LITE 12,538（缩放10,143）。
- 缩放且含PRE2或RIBB：34,035个，分布在123张图；其中缩小（三轴都<1）10,473、放大或混合23,562；按种类doodad 31,393、可破坏物2,346、单位296、物品0。
- 数量最多的类型：可破坏物LTrc@0.80 1274、D011@2.04 682、D00F@7.20 662、D085@0.96 572、D02S@2.23 528。
- 本轮看图图：Dalaran 16DC2C51对象1303、PRE2 120（缩放20）、LITE 109；Lordaeron 0D736B6F对象15440、缩放且带FX 310、LITE 79（缩放69）；busiwufu对象632、PRE2 12全部缩放（D07U@0.11、D0FJ@0.41／0.86）；Ashenvale F177E9C7对象584、无缩放无FX。

## 4. 第3项：special覆盖位dirty

> R89g更正：Z＋20原生不生效（batch01 #6）已去掉，本节为它补的覆盖位置脏`groundImageCoverageDirty`与测试同删，见[R89g](R89g-NATIVE-INTAKE-PLAN.md) §2。

### 4.1 HTTP实测（Icecrown 4913CAE9）

驱动`r89cspecial.py`：打开→`/v1/special/choices`取热C候选（64个，可作者放置50个，取YCr3 12×12）→`special.edit` Place→`/v1/special`取新句柄→Remove→undo→redo，每步记`Render.GroundImages`与作者点差、截图。Remove只清覆盖位：作者7B不回写（本矩形内作者点差在Place后为7、此后不变），Job Delta的Points为0。

| 放置 | EXE | Place 重建 | Remove | undo | redo |
|---|---|---|---|---|---|
| (6267,−5553)，footprint 79..81×51..53，hpea影子cell在footprint内 | lit（修前） | 182 | 10 | 10 | 10 |
| (6640,−5553)，footprint 82..84×51..53，hpea影子cell x=81只经角点x=82与覆盖相接 | lit（修前） | 176 | 3 | 3 | 3 |
| 同上 | fix | 176 | 9 | 9 | 9 |

重建数取GeometryCreated增量（Retired增量相同；`LastRebuilt`会被其后的计划性维护清零，不用）。修前Remove能触发重建，是因为删special同时改了footprint内cell的地表（拓扑），`ChangedSurfaceCells`只含这些cell；与覆盖角点共享、却在footprint外的cell不在其中，第二种放置下有6条贴地记录漏重建，其角点Z＋20残留。

### 4.2 修法

`render/ground_image.go`：`planGroundImages`在用dirty之前调用`groundImageCoverageDirty`，比较当前根`s.terrain.state.NativePoints()`与候选根`next.NativePoints()`的special覆盖key；不同时逐点比`Words[3]&8`，变化角点的四个相邻cell置脏。key相同时覆盖未变，作者写入引起的覆盖override已由作者点差覆盖。逐点只在覆盖key变化时做（special编辑及其撤销重做），普通笔刷不付O(N)。原角点置脏闭包提成`groundImageDirtyPoint`共用。未改`renderer.go`与`terrain_schedule.go`的调用处。

### 4.3 截图

`bin/0.17.52/r89c-visual-pass/special/{before,edge-before,edge-fix}/`，拼板`shots/sheet-special-edge.jpg`。Z＋20在俯视60°、700距离下约8像素位移，被单位遮挡；两进程间单位姿态与水相位不同（0-open两版即差7668像素），截图不能单独判别，以重建计数与单测为准。

## 5. 缺证请求

1. 普通模型LITE实例44B记录gate(+4)的写入者（CAnimLightObj实例化或`6F13D9C0`族）及其是否读源Type。请给Lordaeron 0D736B6F午夜原机截图两张：英雄H008（remilia.mdx，Type 2，I=10）近处，以及离它万余的(2325,−806)路面。若原机远处路面夜里也不变暗，则R89c改判须撤回，回到按Type分方向光。
2. 选灯键两项的对应：`docs/370` A5.2伪码与原始转储对desc+0x134／0x16C写入rec+0x20／0x1C的方向相反，R80按转储推定键＝KLAI/den＋KLBI（B级）。请逐行确认rec+0x1C是否为KLBI（不衰减项）。并给Dalaran 16DC2C51穹顶(4608,−4608)午夜原机截图，看四棵新年树周围是否出现按chunk对齐的青色方块及其边界位置（512还是1024对齐）。
3. 对象modelscale对PRE2 quad大小：Dalaran n001（modelscale 0.01）原机截图，确认粒子出生范围随缩放而quad大小不随缩放（即粒子相对树体放大约百倍）。
4. special Remove后，footprint外、与覆盖角点相接的cell上的影子：原生0x6F741570置脏矩形是否覆盖到这些cell。V3按“增量结果须等于冷重建结果”补置脏，原生时序不影响这一取法。

## 6. 改动文件

| 文件 | 改动 |
|---|---|
| `internal/war3/mdx/local_light.go` | 普通模型LITE一律点光；删`point`字段与方向光分支；`LocalLightCompilerABI` 1→2 |
| `internal/war3/mdx/local_light_r80_test.go` | R80夹具里Directional源"sun"改断言为点光，位置(100,200,0) |
| `internal/war3/mdx/local_light_r89c_test.go` | 新测`TestR89cAmbientLiteIsPointLight`：Type 2源按点光，位置NodeWorld·pivot＝(110,200,50)，diffuse＝10 |
| `internal/render/ground_image.go` | `groundImageCoverageDirty`：覆盖key变化时按`Words[3]&8`差置脏；`groundImageDirtyPoint`共用 |
| `internal/render/ground_image_coverage_r89c_test.go` | 新测`TestR89cGroundImageCoverageOnlyDirty`：只清覆盖位、dirty为空时，经cell(3,3)共享覆盖角的影子A重建且不再抬升，远处影子B不动；覆盖未变时不重建 |
| `docs/R89c-VISUAL-PASS-PLAN.md` | 本文件 |

未碰：R85b（天空与新绘制通道）、R86c（截图回执、几何按页合并、`ground_splat.go`、RIBB／天气几何）、R87c（`war3/cliff/state.go`）；热点共享文件`renderer.go`、`frame.go`、`effect_frame.go`、`terrain_schedule.go`、`classic_resources.go`、`import.go`未改；shader与SPV未改；版本文件未改。RIBB不需要改。

规则变更：R80 P1（LITE按源Type分点光／方向光）被本轮改判为一律点光，请记入汇总页冲突表。

## 7. 测试

- `go test ./internal/war3/mdx/ -run 'R80|R89c'`：通过。
- `go test ./internal/app/ -run R80`：通过。
- `go test ./internal/render/ -run 'R80|R83'`：通过。
- `go test ./internal/render/`贴地图与局部灯11项（R78两项、R83两项、R84、R89四项、R89b、R89c）：全部通过。
- 新测反证：去掉`planGroundImages`里的`groundImageCoverageDirty`调用，`TestR89cGroundImageCoverageOnlyDirty`失败（重建0条），恢复后通过。
- `go build ./internal/... ./cmd/...`、gofmt、`go vet ./internal/war3/mdx/ ./internal/render/`：通过。
- 既有失败（与本轮无关）：`TestR30GameSourceVersionAdmissionAndOrderedLightQuote/identity_snapshot_and_layout_budget`在a4ec245原样（撤回本轮mdx改动后）同样失败，实测`unsafe.Sizeof(ClassicDefinition{})`＝568，合同写560。
- 真实客户端：看图dark 100张、lit 83张、fix 100张；第3项HTTP三次（before、edge-before、edge-fix）。每次只停本驱动Popen出的产品PID，均已退出。

## 8. 未完成与限制

- Dalaran穹顶夜间方块未改（§2.5），待缺证2。
- 受光RIBB走单位DNC未直接看到（§2.7）。
- 地图w3i自定义雾未接入（R17范围），开雾看图用的是强制fogx。
- Z＋20在截图上不可单独判别，第3项以重建计数与单测为据；两进程间单位姿态与水相位不同的原因本轮未查。
- 只看了五张图的固定镜头，不是全图逐区检查。
