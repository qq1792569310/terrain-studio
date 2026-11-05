# R90 KKWE真实编辑范围与施工排期

本页是R90调研轮的产出：只读调研、不改产品代码，供根派发编辑阶段的实现轮次。当前轮次、版本与阶段只见[施工计划顶部状态表](CONSTRUCTION-PLAN.md#当前状态)，本页不维护进度。编辑阶段只做HTTP／现有MCP编辑，不做GUI编辑（[状态表](CONSTRUCTION-PLAN.md#当前状态)“轮次”行、[CONSTRUCTION-PLAN.md:113](CONSTRUCTION-PLAN.md)）。

记号：

- 证据层级：`[实证]`＝KKWE静态VA／IDA转储；`[源]`＝V3源码文件:行；`[推测]`＝由实证推断；“未确认”＝缺证，后附所缺内容及§6请求号；“V3政策，待原生证”＝缺证时按“视觉大差不差”定的V3规则。
- 代码位置省略`internal/`前缀，写成`包/文件:行`，行号对应基线f07b61c。
- 调研文件缩写如下表（文件在仓库外层`E:\_Project\war3\war3dll\`）。本页所有相对链接（含`../tmp/`）都按本页并入MAIN/docs后的位置给出。

| 缩写 | 文件 | 本页引用的段 |
|---|---|---|
| S1 | [work43 n1保存生命周期](../../../war3dll/work43_v3_kkwe_readiness/notes/n1-kkwe-save-lifecycle.md) | W3E写侧映射89-106；成员writer表144-172；工具→写集179-186；19步保存201-223；删除255；变换／setter294-327；U1-U6 498-536 |
| S3 | [work43 n3输入／工具／Undo](../../../war3dll/work43_v3_kkwe_readiness/notes/n3-kkwe-input-tools-undo.md) | N+2 group 25、无回滚31、七核表212-219、伪id 221-223、MiscBrushes 266-273、非笔刷入口345-353、U4-U9 361-367 |
| S4 | [work43 n4保存字段](../../../war3dll/work43_v3_kkwe_readiness/notes/n4-kkwe-save-fields.md) | .doo头85-87、记录93-104、读侧与z覆盖116-124；.wpm 164；.shd 191-202；.w3i 204-217；U1-U7 401-407 |
| S4r | [n4-03 DOO读侧转储](../../../war3dll/work43_v3_kkwe_readiness/ida/n4-03-doo-reader-w3d.txt) | 146 v≥6读flags字节v68；156 `sub_62BA10(...,v68)` |
| S4c | [n4-18 SHD／DOO转储](../../../war3dll/work43_v3_kkwe_readiness/ida/n4-18-shd-doo-map.txt) | 93-125 `sub_62BA10`：`(a4&4)==0`时`a2[4]=sub_5A5B20(a2+2,7)` |
| T1 | [work40 n1地形编辑](../../../war3dll/work40_kkwe_vs_kaiju_terrain_edit/notes/n1-kkwe-terrain-edit.md) | smooth核与INI权25／231、高度算子216-217、全图工具284／429、贴地模型z重算299／409、U0-U7 455-476 |
| P2 | [work39 n2放置](../../../war3dll/work39_kkwe_terrain_placement/notes/n2-kkwe-placement.md) | 新增链54-60／87-91、392B记录字段167-176、类别判定282-291、未定项340-353 |
| M0 | [work43 需求与覆盖矩阵](../../../war3dll/work43_v3_kkwe_readiness/docs/00-KKWE需求与覆盖矩阵.md) | 新增结论43-48、更正50-57、仍未闭合58-67 |
| W381 | [work37 381 W3E逐位对位](../../../war3dll/work37_native_vs_kaiju_render/docs/381-R77-W3E-7B与引擎28B逐位对位.md) | 引擎读侧34-40、对照表68-72 |
| L50 | [work50 启动方式](../../../war3dll/work50_kkwe_launch_modes/docs/00-KKWE启动方式与关键路径.md)、[Frida取证计划](../../../war3dll/work50_kkwe_launch_modes/docs/01-Frida取证计划.md) | 原机路径与动态取证方法（§6用） |

work66／work67（JASS VM、KK地图脚本链）与本阶段无关，只在§7引用。

## 0. 结论

1. **地形**：五种高度算子、原palette前16项的地面纹理、荒芜、五层悬崖算子及CliffID追加、坡道、深浅水、Nothing／Unnothing边界都已有HTTP／MCP作者链和保存冷开验收（[EDIT-SAVE-DEPENDENCIES.md:199-211](EDIT-SAVE-DEPENDENCIES.md)）。缺地面／崖palette替换删除、全图工具和自由水位；坡道／水／崖层边界格及固定bshd接收域的部分编辑被能力门拒绝（§2 E01-E10）。
2. **对象**：doodad／destructible可从完整定义目录选择本图未用类型／变体，经`profile.prepare`取得Editable后Add／Remove；当前实现与限定验收只见施工表。Update仍只改Position／Angle／Scale，Variation／Life／Flags作者链继续按R92实施（E11-E15）。
3. **单位／物品、区域、镜头、地图尺寸／W3I**：V3没有这些作者入口。单位只读，无writer；w3r已有地图天气读取所用解析，区域作者／writer及w3c仍缺；W3I只读环境字段（E18-E23）。
4. **已证行为差**：KKWE读DOO时，flags bit2为0的条目用地形高度覆盖Z（`[实证]` S4r:146／156、S4c:114）；V3保留DOO原Z，不跟随局部地形（`[源]` sceneimport/import.go:833-837，[RENDER-BEHAVIOR.md:18](RENDER-BEHAVIOR.md)）。进入对象编辑前须先定政策（§5 R95）。
5. **保存**：KKWE每次保存全量重写所有成员并重建MPQ（S1:29-31、186）；V3只写变化成员，保留未知成员与512B前缀（editdoc/save.go:39-124）。字段语义可以对齐，字节不同；KKWE能否无损读回V3保存的图未确认（§6 Q01）。

## 1. 现有HTTP／MCP编辑面与保存写集

HTTP／MCP是唯一编辑与验收入口（[AGENTS.md:18-19](../AGENTS.md)）。以下均为`[源]`。

| 面 | 现状 | 位置 |
|---|---|---|
| 命令 | POST `/v1/commands`返回202，Job经queued→running→author_committed→completed；CAS用ExpectedRevision，CommandID幂等。Action为open、edit、special.edit、undo、redo、save、recover、brush.begin／stamp／end、playback、terrain.view、weather | observe/routes.go:76-97、294；app/controller.go:174 |
| 非作者命令 | playback、terrain.view、weather单独排队，不改作者Revision，不进保存写集；weather不写W3I | app/controller.go:321-332；[EDIT-SAVE-DEPENDENCIES.md:42](EDIT-SAVE-DEPENDENCIES.md) |
| 笔刷 | raise、lower、plateau、noise、smooth、texture、blight、cliff、ramp、deep、shallow、composite；Size 1..8，circle／square；一个Begin…End手势记一条外层历史 | editdoc/types.go:159-172；observe/brush.go:68-94；editdoc/brush.go:66-227、571 |
| 对象编辑 | `Edit{Add,Remove,Update,Height}`；Update只有Handle、Position、Angle、Scale、SetAngle | editdoc/types.go:84-89、116-123；editdoc/placement.go:159-228 |
| 特殊地形 | special.edit有序Steps：Place{TypeID,World}、Remove{Handle}、Reset{Handle,TargetTypeID,World} | editdoc/special.go:14-30；[INTERFACES.md:482](INTERFACES.md) |
| 读面 | `/v1/state`、profiles、placements、terrain、pathing、terrain-choices、jobs、captures／png；MCP八工具 | [PROTOCOL-AND-EVIDENCE.md:84-97](PROTOCOL-AND-EVIDENCE.md)；observe/mcp.go:472-479 |
| 上限 | Add／Remove／Update各128，HeightEdits 64，HeightPoints 4096，PathingCells 4096，PageSize 256 | observe/types.go:29-31；observe/routes.go:323-336 |
| 能力门 | 每格拒绝原因：坡道、水、崖层边界；有固定bshd的destructible锁其接收矩形，投影未知时锁全图；对象须为Editable profile且Life≠0。统计只写冷日志，没有HTTP汇总 | sceneimport/capabilities.go:213-251、254-280、486-503；app/controller.go:1402-1403 |
| 保存写集 | 只可能写war3map.w3e（palette或点变化）、war3map.doo（对象或special变化；原包没有时可新建）、war3map.wpm（pathing被触及），其余成员和512B前缀保持原字节；实际写集由SaveReceipt.WrittenMembers报告 | editdoc/save.go:39-124、67-99；editdoc/types.go:391-398 |
| 打开 | Document只读w3e／doo，单位由sceneimport另行解析；MPQ层能扩哈希表新增成员（`SetMaxFileCount`），但w3r／w3c／Units.doo没有任何写路径 | editdoc/document.go:203-260；mpq/archive.go:36-44 |

## 2. 编辑操作清单

列说明：“KKWE行为”给证据；“V3现状”标已实现／部分／缺失；“保存成员”是改动后应写的成员；“需重建的渲染部分”指暖态局部派生。

### 2.1 地形

| # | 操作 | KKWE行为（证据） | V3现状 | 保存成员 | 需重建的渲染部分 |
|---|---|---|---|---|---|
| E01 | 高度：抬／降／平台／平滑／噪声 | 核`sub_5A54D0`；平台取`ct[594]`，噪声为旧值＋`sub_5A51F0(100)`，平滑核`[[1,2,1],[2,0,2],[1,2,1]]`配INI权（T1:25、216-217、231）；脏位0x103不触发pathing（S1:181）`[实证]` | 已实现：editdoc/brush_height.go:128-147、editdoc/brush_noise.go；raw高度钳在0..16383（editdoc/height.go:53-108）；INI规则取自客户端（sceneimport/resources.go:200-225）；水格只放行干陆高度（sceneimport/capabilities.go:228-229） | w3e；KKWE是否同时同步贴地doodad在doo里的z为`[推测]`（S1:181、U6 533-536） | 地表几何、法线、ShadeReceiver、Bounds、岸线（app/terrain_changes.go:123-142）；单位镜像跟随Z（app/unit_item_preview.go:32-96），DOO对象不跟随（E16） |
| E02 | 地面纹理（含数量上限与替换） | 核`sub_55EE30`：`desc[3]`为纹理id 0..15，`desc[7]`为变体（S3:200、212）；record[8]低4位写盘，palette取`CTerrain+240/+244`，mask 4触发pathing（S1:95、182）`[实证]`；Modify Tileset的替换／删除及超过16种的行为未确认（Q09） | 部分：纹理笔刷只认原palette前16项，表外ID返回ErrUnsupported（editdoc/brush_texture.go:12-28）；变体-1..31（observe/brush.go:79-82）；palette只经composite／ramp追加（editdoc/terrain_plan.go:906-941），没有替换／删除 | w3e（palette变化时整表重写，editdoc/save.go:39-64）；wpm | 地面材质、贴地对象、CPU pathing；追加的材质须已在Universe内 |
| E03 | 悬崖层级与崖型 | 核`sub_57F870`：`desc[3]`只有0..4有效，是层级操作；`desc[4]`为崖组id（S3:214）`[实证]`；崖palette替换未确认（Q09） | 已实现五算子（observe/brush.go:91-94）；CliffID须在palette内或经前缀追加（editdoc/brush_cliff.go:48-58、editdoc/terrain_cliff_palette.go:78-108）；没有崖palette替换 | w3e；wpm | 拓扑、崖模型、几何、材质、岸线、水尾、贴地对象 |
| E04 | 坡道 | 核`sub_5A8FD0`：a2区分加／清，不用尺寸和形状（S3:215）；写`+12` bit1，落盘为0x10（S3:314、S1:95）`[实证]` | 已实现：native／composite两入口，保留伪id（editdoc/brush_ramp.go:147、observe/brush.go:122-125） | w3e；wpm | 坡道拓扑、几何、材质、pathing |
| E05 | 深浅水 | 核`sub_5F0510`：a2为5深／6浅，a3为水组id；与plateau(size+2)、cliff(2)串成一个group内3个action（S3:216、M0:48）；水工具写0x40（S1:183）`[实证]` | 受支持域已实现：Water正文只有CliffID，不接受自由水型或水位（observe/brush.go:87-90；editdoc/brush_water.go:71、102） | w3e；wpm；shd不变（S1:183） | 水面、岸线、PRE2岸浪、pathing、几何 |
| E06 | 全图水位／WaterID | 现有KKWE资料未找到全图水位入口，未确认（Q10） | 缺失：协议没有任意水位／WaterID入口（[PROTOCOL-AND-EVIDENCE.md:99](PROTOCOL-AND-EVIDENCE.md)） | w3e水字低14位 | 全水面、岸线、pathing |
| E07 | 荒芜 | 核`sub_5EDEA0`：a2区分置／清（S3:217）；纹理伪id 1112295751＝BLIG（S3:221）`[实证]`。S3:315把荒芜记作`+12` bit6（`\|0x40`），与S1:95的bit2→0x20对位不符；原生纠错把荒芜writer定为disk 0x20（[EDIT-SAVE-DEPENDENCIES.md:259](EDIT-SAVE-DEPENDENCIES.md)），V3按此实现并已验（同文件:205） | 已实现：editdoc/brush_blight.go:12；须Doc荒芜资源就绪（app/deltas.go:211-213） | w3e；wpm | 荒芜材质、地面材质、pathing |
| E08 | 地形边界Nothing／Unnothing | MiscBrushes含Blight、Nothing、Unnothing、DeepWater、ShallowWater、Ramp（S3:266-273）；伪id 1313821768／1313821778置／清纹理bit6（S3:221-222），落盘为byte4的0x80（S1:95），引擎读侧称“编辑器边界”（W381:40、72）`[实证]` | 已实现：composite用`Structure:none`＋`Material:nothing/unnothing`（editdoc/brush_composite.go:463-464、652）；ramp材质置／清`v[4]`的0x80（editdoc/brush_ramp.go:351-354） | w3e；wpm | 边界tile显示、pathing |
| E09 | 水字0x4000边界位 | 写侧在`record[12]&0x80`时OR上0x4000（S1:94）`[实证]`；引擎读侧把该位当“边界格”（W381:34、68），与S1:94“有水”的注释冲突，以W381和war3/w3e/w3e.go:27为准。S1:183把0x4000归入水工具写集，但所附写点只有`\|=0x10`（bit4→0x40）；哪个工具或对话框设置此位未确认（Q13） | 缺失：byte1／byte3高2位的变化被拒（app/terrain_changes.go:99；app/deltas.go:207） | w3e | 边界显示；PathModel／CTerrainBounds四边显示未闭（[RENDER-BEHAVIOR.md:387](RENDER-BEHAVIOR.md)） |
| E10 | pathing笔刷 | 七核（纹理／高度／悬崖／坡道／水／荒芜／区域）中没有pathing核（S3:212-219）`[实证]`；pathing只由地形和对象派生；KKWE／YDWE插件是否另有pathing入口未确认（Q15） | 不做：WPM只作编辑派生与保存依赖（[AGENTS.md:20](../AGENTS.md)；editdoc/save.go:97-99） | wpm（派生） | — |

### 2.2 doodad／destructible

| # | 操作 | KKWE行为（证据） | V3现状 | 保存成员 | 需重建的渲染部分 |
|---|---|---|---|---|---|
| E11 | 放置本图已有类型 | `sub_5292F0`→`sub_550140`（经`sub_54FD10`由调色板项造392B模板并选类别位）→`sub_549620`（调`sub_564900`在表尾追加，index取当前count，随即设life% 0x64）（P2:54-60、87-91）；doodad与destructible同表（P2:282-291）`[实证]`；默认variation／角度／缩放／Z／flags未确认（Q02） | 部分：edit.Add新条目ItemTable=-1，UniqueID取nextCreation（editdoc/placement.go:198-221）；Add要求Flags／Life等于profile默认值（app/controller.go:418-425），默认Flags=6、Life=255，destructible Life=100（sceneimport/import.go:658、686），该默认值自首个提交c0158fc起就在，未见文档依据；Z由调用方给出，不取地形高度 | doo | 对象实例、固定影子、footprint→pathing |
| E12 | 放置本图没有的类型 | 调色板项经`sub_54FD10`取字段（P2:54）；原调色板构成未确认不阻断V3全表政策 | 已有对象类型目录、`profile.prepare`与renderer同Scene资源追加，限定验收见施工表；客户端只选类型，资源仍由宿主解析和授予资格 | doo；已有w3d／w3b只读，不新增物编定义 | 模型／纹理、实例、影子、footprint及保存冷开 |
| E13 | 移动／旋转／缩放 | 统一拆分器`sub_565C60`→`sub_563E10`（近零缩放置1.0）→重挂（M0:44、S1:294-327）；三个具体setter未逐字段核实（S1 U2:507-513） | 已实现：edit.Update（editdoc/placement.go:173-196、312-329） | doo | 实例变换、影子、footprint→pathing |
| E14 | 删除 | `sub_564D90`用swap-with-last压紧，没有空闲链（S1:35-38、255）`[实证]` | 已实现：edit.Remove；保存保持创建序（editdoc/placement.go:162、246-255），与KKWE行序不同（§3） | doo | 移除实例、影子、pathing |
| E15 | 变体／生命／flags | 写盘时flags现算：bit0=`sub_5E73A0(&rec+12)==0`，bit1=`!vtbl[50]`，bit2=`rec+132&8`；life%取`rec+332`（S4:102-104）`[实证]`；属性面板各项写哪个字段未确认（Q05） | 缺失：PlacementTransform没有Variation／Life／Flags（editdoc/types.go:116-123）；CheckPlacement与桥接都拒Life=0（sceneimport/capabilities.go:498；app/deltas.go:232-240） | doo | 变体换模型；Life过0切换死亡外观与destructible影子；flags实心位若有消费者则涉pathing（未确认） |
| E16 | 地形变化后对象Z | 读DOO时（v≥6）取磁盘flags字节，`(flags&4)==0`时用`sub_5A5B20(xy,7)`覆盖Z（S4r:146、156；S4c:93-125）`[实证]`；编辑期高度笔刷是否即时改记录Z未确认（S1:533-536、Q04） | 缺失（既定政策）：DOO保原作者Z，局部地形和Undo/Redo不跟随（[RENDER-BEHAVIOR.md:18](RENDER-BEHAVIOR.md)；sceneimport/import.go:833-837）；render侧对DirtyGroundedObjects只做校验，本轮未找到消费者（render/terrain.go:507-523） | 若跟随，保存时须把新地高写入doo的Z | 对象World、影子、footprint |
| E17 | 特殊地形doodad（category-C） | 见R15证据与[R22](R22-KKWE-DELIVERED-EVIDENCE.md) | 受支持域已实现：special.edit（[EDIT-SAVE-DEPENDENCIES.md:210](EDIT-SAVE-DEPENDENCIES.md)）；未覆盖组合与category-B桥top另域（[CONSTRUCTION-PLAN.md:107-108](CONSTRUCTION-PLAN.md)） | doo special尾 | special层 |

### 2.3 单位／物品

| # | 操作 | KKWE行为（证据） | V3现状 | 保存成员 | 需重建的渲染部分 |
|---|---|---|---|---|---|
| E18 | 放置／移动／旋转／删除 | 与doodad同392B表、同新增链；`sub_54F970`按uDNR／bDNR／iDNR／sloc判类别（P2:282-291）；同一writer `sub_62BB10`以a3选版本7／9或8／11（S4:85-86；不按文件名硬定，见[EDIT-SAVE-DEPENDENCIES.md:258](EDIT-SAVE-DEPENDENCIES.md)）`[实证]` | 缺失：只读解析8／11（war3/units/units.go:43-78），跳过掉落、扩展、库存、技能、随机块，没有writer；明确不授权单位编辑（[EDIT-SAVE-DEPENDENCIES.md:20、213](EDIT-SAVE-DEPENDENCIES.md)；[CONSTRUCTION-PLAN.md:113](CONSTRUCTION-PLAN.md)）；显示句柄数量固定（editdoc/document.go:403-456） | war3mapUnits.doo | 单位实例、贴地影子／ubersplat、队伍色、HP0 Death锁帧 |
| E19 | 属性：玩家、朝向、HP%、MP%、自定义色、英雄等级、库存、掉落 | 单位扩展块经slot54虚调用和`sub_62C390`（`rec+188`起的子容器）写出（S4:103、113），逐字段未展开，未确认（Q06） | 缺失：只读Owner、HitPoints等定长字段（war3/units/units.go:169-170） | war3mapUnits.doo | 队伍色、死亡外观、ubersplat |
| E20 | 起始位置（sloc） | 与doodad同表的类别（P2:290-291）；是否同步W3I玩家起点未确认（Q06） | 缺失：只读，作为编辑器标记不生成模型（sceneimport/unit_item_resources.go:319-321） | war3mapUnits.doo；可能涉w3i | 无模型 |

### 2.4 区域、镜头、地图与全局

| # | 操作 | KKWE行为（证据） | V3现状 | 保存成员 | 需重建的渲染部分 |
|---|---|---|---|---|---|
| E21 | 区域增删改 | 核`sub_5AAC60`：`Storm_401(336)`建region对象，名字`"%s %03d"`，rect来自两个世界点，不建20B action（S3:218、351）；writer `sub_62ACF0`→`sub_62AD10`为保存第15步（S1:156、219）`[实证]`；字段与默认值未确认（Q07） | 缺失：internal/下没有w3r解析；R71天气不写W3R（[EDIT-SAVE-DEPENDENCIES.md:42](EDIT-SAVE-DEPENDENCIES.md)） | war3map.w3r | KKWE视口是否画区域框未确认（Q07）；V3政策，待原生证：不画 |
| E22 | 镜头增删改 | writer `sub_5AEBB0`直接`fopen "wb"`，为保存第16步（S1:157、220）`[实证]`；创建入口与字段未确认（Q08） | 缺失：没有w3c解析；`/v1/camera`只是视口相机，不是w3c对象（[PROTOCOL-AND-EVIDENCE.md:91](PROTOCOL-AND-EVIDENCE.md)） | war3map.w3c | 不画镜头gizmo（V3政策，待原生证）；可选“视口跳到该镜头” |
| E23 | 地图尺寸与初始参数（W3I） | writer `sub_4E1200`→`sub_4DFDB0`，版本25（TFT）／18（RoC）由a3选；8个float镜头边界在`info+1060`（S4:204-217）`[实证]`；改尺寸时各成员的重排规则未确认（Q11） | 缺失：W3I只读环境字段及原镜头四点、补边、可玩尺寸（war3/w3i/environment.go:20-43）；`PatchWeatherID`只在测试中引用（war3/w3i/environment.go:107） | 改尺寸牵连w3e、doo、Units.doo、w3r、wpm、shd、w3i、小地图 | 整场景冷重建 |
| E24 | 全图工具（Randomize、全图Smooth N次） | `sub_5A4F10`多次调`sub_5A54D0(…,4,…)`后`sub_56D880(0x8000)`给全部chunk置位，不靠delta回滚（S3:349、T1:284、429）`[实证]`；菜单参数与撤销未确认（Q10） | 缺失：HeightPoints上限4096不够全图（observe/types.go:29-31） | w3e | 全图几何及派生 |
| E25 | 地面／崖palette替换、删除 | 写侧palette来自`CTerrain+240/+244`（S1:182）；替换／删除入口和点重映射没有调研，未确认（Q09） | 缺失：只有追加（E02、E03） | w3e整表 | 引用被换索引的所有chunk材质 |
| E26 | 影子烘焙（war3map.shd） | .shd无头，值只有0x00／0xFF，源`CTerrain+0x240`（S4:191-202），每次保存都写（S1:213）；count来源与计算时机未确认（S4 U4:404、Q12） | 缺失：读侧保留原SHD（sceneimport/resources.go:418-424）；dshd只在显式GenerateShadows时bake，不自动（[EDIT-SAVE-DEPENDENCIES.md:234](EDIT-SAVE-DEPENDENCIES.md)） | war3map.shd | ShadeReceiver |
| E27 | 小地图预览 | 保存第11步写Map.tga／blp及.mmp（S1:161-162、215）；算法未确认（Q12） | 不做：保留原字节 | — | — |
| E28 | 撤销粒度 | 一次拖动＝N+2个24B group，每group一个20B action（水位3个）；没有事务和回滚（S3:25、31、183；M0:48） | V3政策：一个Begin…End手势记一条历史，失败整笔不提交（editdoc/brush.go:66-227、571；editdoc/edit.go:351-352）；不按KKWE粒度对齐（[EDIT-SAVE-DEPENDENCIES.md:201](EDIT-SAVE-DEPENDENCIES.md)） | — | — |

## 3. 保存兼容性

| 项 | KKWE | V3 | 结论 |
|---|---|---|---|
| 整包 | 19步把各成员写进`<mapdir>Temp\`，按28项成员名表收集后重建MPQ，再替换原图（S1:29-31、201-223、229-240） | 只写变化成员，保留未知成员与512B前缀（editdoc/save.go:39-124、176-256） | 不追求整包字节相等，目标是成员语义一致（V3政策，待原生证）；名表外成员在KKWE里的去留未确认（Q01） |
| W3E保留位 | 高度字取`&0x3FFF`，水字取`>>18`后按`record[12]&0x80`或上0x4000（S1:93-94）；byte6高4位原样写（S1:97） | 保留原字节，只改已授权位，高位变化被拒（app/terrain_changes.go:99；app/deltas.go:207）；写回原尾字节（editdoc/save.go:59-61） | 已授权字段一致。原图高度字bit14-15或水字bit15非0时，KKWE重存会清零（由S1:93-94公式推得`[推测]`）；实际读回见Q01 |
| DOO版本 | version=`(a3!=0)+7`，subversion=`2*(a3!=0)+9`（S4:85-86） | 保留原版本，接受7/9和8/11（war3/doo/doo.go:21-22、117） | a3在两个成员上的取值未确认（Q14）；[EDIT-SAVE-DEPENDENCIES.md:258](EDIT-SAVE-DEPENDENCIES.md)已更正为“不按文件名硬定” |
| DOO行序 | 删除用swap-with-last，存盘序即新数组序（S1:185） | 保持创建序（editdoc/placement.go:246-255） | 条目集合一致、行序不同；KKWE重存是否改尾部int32（rec+344）编号未确认（Q14） |
| DOO flags字节 | 写盘时现算3位（S4:102） | 保留原字节；新条目用profile默认6（sceneimport/import.go:658） | 默认6的依据未确认（Q02） |
| DOO Z | `(flags&4)==0`时读侧用地高覆盖（S4c:114） | 保留原Z | V3地形编辑后KKWE重开会改变对象高度；政策见R95 |
| SHD／小地图 | 每次保存都写（S1:213-215）；SHD是保存时重算还是只写上次“计算阴影”的结果未确认（Q12） | 保留原字节 | V3改地形后SHD与小地图可能过期；KKWE再存时的结果见Q12 |

## 4. 差距矩阵

难度：S＝单包、接现有链；M＝跨2-3包、新作者域；L＝跨A／B／C或整场景冷重建。证据充分度：足＝静态已证且公开格式明确；部分＝写侧已证、默认值或交互语义缺；缺＝入口或算法未定位。

| # | 缺口 | 难度 | 依赖 | 证据充分度 | 轮次 |
|---|---|---|---|---|---|
| G01 | 本图未用doodad／destructible选型（目录＋按需准备） | M-L | 已接入显式资源追加，不替换整场景；实际接纳范围见施工表 | V3全定义目录政策；原调色板Q03不作共同前置 | R91合同保留，实施已转当前表 |
| G02 | 对象属性编辑：Variation／Life／Flags | M | G01（换变体要有该变体的profile） | 部分：flags／life写侧已证（S4:102-103），属性面板setter缺（Q05） | R92 |
| G03 | 区域（w3r）读写与HTTP编辑 | M | 无 | 部分：writer入口已证（S1:156），字段未展开（Q07） | R93 |
| G04 | 镜头（w3c）读写与HTTP编辑 | M | 无，与G03同轮 | 部分：writer入口已证（S1:157），字段未展开（Q08） | R93 |
| G05 | 单位／物品放置与Units.doo writer | L | 用户已定纳入，只放置、不改物编属性（2026-11-01）；新类型依赖G01；save.go与G03串行 | 部分：版本与子容器入口已证（S4:85-86、113），单位扩展字段缺（Q06） | R94 |
| G06 | 非固定Z对象跟随地形 | M | 用户定：等Q04查明KKWE处理方式再定政策；G02同改placement.go／deltas.go | 部分：读侧覆盖已证（S4c:114），编辑期行为缺（Q04） | R95 |
| G07 | 能力门：坡道／水／崖层边界格、固定bshd接收域、荒芜格高度（R87c实测DotA天灾一侧raise被`sceneimport/topology_policy.go:139`“荒芜高度作者消费者未闭”拒绝） | M（每门） | 0.17.52冷日志实测拒绝分布 | 部分：门来自V3派生消费者未接（sceneimport/capabilities.go:231-238、279）；所开门的原生派生证据在R96开工时逐门核对 | R96 |
| G08 | 全图工具与全图水位 | M | 全图预算 | 缺：参数、撤销、水位入口（Q10） | R97 |
| G09 | 地面／崖palette替换、删除 | M | 全部引用chunk的材质重绑 | 缺：入口与点重映射（Q09） | R98 |
| G10 | W3I镜头边界、地图尺寸 | L | 整场景冷重建；E09的0x4000写者 | 部分：w3i布局已证（S4:204-217），重排规则缺（Q11、Q13） | R99 |
| G11 | 显式影子烘焙（SHD） | M | dshd caster资格（[EDIT-SAVE-DEPENDENCIES.md:234](EDIT-SAVE-DEPENDENCIES.md)） | 部分：格式已证（S4:191-202），算法与count缺（Q12） | R100 |
| G12 | KKWE读回V3保存图的修正 | 未知 | Q01实测 | 缺 | R101（条件轮） |
| G13 | 小地图重生成 | M | 渲染下采样 | 缺（Q12） | 本阶段不排（§7） |
| G14 | pathing笔刷 | — | — | KKWE没有该核（S3:212-219） | 不做（§7） |

## 5. 施工排期

### 5.1 派工规则

- owner按[AGENTS.md](../AGENTS.md)目录划分：A＝`war3/`原生纯核、editdoc、observe；B＝render、构建／验证脚本；C＝app、sceneimport、host、共享底层、docs。表中“主改”是主owner及包，“配合”是同轮少量接线。
- 每轮是一个“实现＋owner直接测试”检查点；根审源、串行并入并集中做HTTP验收；子轮次不改版本文件、不提交Git。
- 一批最多4个subagent，同批写集不交叠。下列热点只许按行追加接线，核心逻辑放新文件；同批两轮都碰热点时由根按轮次号串行合并：

| 热点 | 只许追加的位置 |
|---|---|
| observe/routes.go | 路由switch 18-141（新GET）、能力串28、action表294、上限323-336 |
| observe/mcp.go | Action枚举463、工具表472-479 |
| app/controller.go | Submit白名单174、worker switch 415起的新case |
| editdoc/save.go | serialize 39-124末尾的新成员块 |
| editdoc/document.go | Open 203-260的新成员读取 |

### 5.2 轮次总表

| 轮 | 名称 | 主改（owner：文件） | 配合 | 依赖 | 批 |
|---|---|---|---|---|---|
| R91 | 对象类型目录与按需准备 | sceneimport `object_catalog.go`／`profile_prepare.go`，app `profile_prepare.go`，render `object_resources.go`显式暖追加；不复用整场景PrepareRecovery | observe HTTP／MCP目录与typed命令；editdoc仅追加placement寻路规则 | 现行合同与限定验收见施工表，不再列未实现前置 | 1 |
| R93 | 区域与镜头作者 | A：新`war3/w3r`、`war3/w3c`纯parse／build；editdoc新`regions.go`、`cameras.go`；document.go、save.go接线；observe新`regions.go` | C：app桥接；docs | 无 | 1 |
| R96 | 能力门实测与首门开放 | C：sceneimport新policy文件，capabilities.go改对应门 | A：editdoc对应派生（视门而定） | 根在0.17.52集中验收时留冷日志`拒绝分类`（app/controller.go:1403） | 1 |
| R92 | 对象属性：Variation／Life／Flags | A：editdoc/types.go:116-123、editdoc/placement.go:173-196、editdoc/edit.go；observe/routes.go validateCommand | C：app/controller.go:418-425放宽Add门；app/deltas.go:232-240、286-303 | R91 | 2 |
| R94 | 单位／物品放置与Units.doo writer（只放置，不改物编属性） | A：war3/units新`build.go`；editdoc新`units.go`、save.go接线、document.go:403-456显示句柄改作者句柄；observe新DTO | C：app/unit_item_preview.go由只读镜像改作者upsert／remove（deltas.go:280调用点不变）；B：确认render.Object增删已覆盖 | 用户已定纳入（2026-11-01）；R93（save.go、document.go串行）；新类型依赖R91 | 2 |
| R95 | 非固定Z对象跟随地形 | A：editdoc新`placement_ground.go`（TerrainPlan提交时对flags&4==0条目派生Z） | C：sceneimport/import.go:833-837冷开同规则；app/deltas.go Position更新 | 政策待Q04查明KKWE处理方式后定；R92（同改placement.go、deltas.go）；Q04 | 3 |
| R97 | 全图高度工具与全图水位 | A：editdoc新`terrain_global.go`、独立预算；observe新action | C：app | Q10 | 3 |
| R98 | 地面／崖palette替换与删除 | A：editdoc palette表与点重映射（editdoc/terrain_plan.go:906-941、editdoc/terrain_material.go） | B：引用chunk材质重绑；C：sceneimport Universe | Q09 | 3 |
| R100 | 显式影子烘焙 | A：editdoc新`shadow_bake.go`、save.go写war3map.shd | C：sceneimport复用固定影子位图；B：ShadeReceiver刷新 | Q12 | 3 |
| R99 | W3I镜头边界与地图尺寸 | A：新w3i writer（war3/w3i）、editdoc resize | C：整场景冷重建路径；B：边界显示 | Q11、Q13；R93、R94（w3r、Units.doo要随尺寸平移） | 4 |
| R101 | KKWE读回修正（条件轮） | 按Q01差异定 | — | Q01 | 4 |

### 5.3 批次与冲突

- R91按当前合同收口；R93、R96及后续模块先由根核定范围，再按当前最多三个实施子代理分派。observe/routes.go、observe/mcp.go、app/controller.go等热点由根串行集成，不沿旧四槽排程施工。
- 批2：R92、R94并行。两轮都改app/controller.go（R92改418-425，R94追加case），且都改observe/routes.go的validateCommand（281-353）。R92改的是函数体，不是追加，由根先合R92，R94再变基。
- 批3：R95、R97、R98、R100按证据到位情况核定，每批最多三个实施子代理。R95须等R92并入；R98与R100若都改render的同一材质／shade文件则串行。
- 批4：R99、R101。R99的尺寸平移要覆盖R93、R94新加的成员，必须最后做。

### 5.4 验收

共同链沿[0.17.51验收](ACCEPTANCE-0.17.51.md)：输入审计→冻结manifest→启动→invoke-budget→严格Stop→audit-save→同EXE新PID冷开。原件为[根流程](../tmp/r77-attachments-20261031/root/flow-r0.ps1)、[工具说明](../tmp/r77-attachments-20261031/b/README.md)（输入工具generate／audit／audit-save三模式）、`tmp/r77-attachments-20261031/b/http-r0/`下的launch-http.ps1、invoke-budget-r1.ps1、run-budget-r1.py、process-identity.ps1、stop-http.ps1，以及[保存审计样例](../tmp/r77-attachments-20261031/b/save-audit-main-r1-r0.json)。各轮复制改名使用，不改原件。每轮按下列8步验收，各轮小节只写与此不同之处：

1. GET `/v1/version`、`/v1/state`：EXE构建身份、DocID、revision与冻结manifest一致。
2. POST `/v1/commands {Action:"open"}`，轮询GET `/v1/jobs/{id}`到completed。
3. 本轮命令逐条带ExpectedRevision和唯一CommandID提交，轮询到completed，再经本轮读面读回作者值。
4. POST `/v1/captures`取PNG，绑定新帧身份。
5. undo后读面回到前值并出新帧；redo后回到后值。
6. save到副本：SaveReceipt.WrittenMembers等于本轮期望集合。
7. 独立audit-save：只有期望成员变化，成员内只有期望条目／字段的字节变化；其余成员和原512B前缀逐字节相同。
8. 严格Stop后，同EXE新PID冷开副本：读面等于第3步的值，并出新帧PNG。

**R91**　2026-11-05按当前06ba568源码重新核定：`PrepareRecovery`仍重做场景准备，不能作为热追加实现；本批补充显式资源追加，不替换renderer、不重建地形。V3政策：目录列Doodads.slk、DestructableData.slk全部行加本图w3d／w3b自定义行，不按tileset过滤。第3步：GET `/v1/object-catalog`分页→`profile.prepare`本图没有的一个TypeID／Variation→GET `/v1/profiles`显示Editable→`edit.Add`→新帧可见该模型。准备本身不修改作者revision／历史／存盘成员。第6步选无footprint实际对象时WrittenMembers={war3map.doo}；有实际寻路变化时按既有依赖加入WPM，不为固定旧集合伪造无变化。第7步DOO恰多1条，字段等于Add正文，其余成员保全；第8步冷开时该类型由placements准备到Ready。

#### R91当前施工合同（2026-11-05）

- 根统一调查、合同、测试、集成及清理，最多三个Sol／max子代理各在新tmp worktree实施。基线06ba568，.52／FW7bcb／libs14ec不动；root临时512MiB、每子代理16MiB，产品／保存副本进入既有版本bin，新GoWork验证后清理。
- C只改`internal/sceneimport`：开图读取现有四表时建立轻量`ObjectCatalog []ObjectCatalogEntry`，条目含`TypeID [4]byte`、`Name`、`Kind`、`Variations int32`，按原字节ID稳定排序，保自定义覆盖、种类和变体数量；不预载目录中的模型。新`PrepareProfile(ctx, doc, previous, id, variation, credit...) (*Prepared, error)`只读取选中类型与直接模型／纹理／footprint／固定影子依赖。返回候选体与旧地形／规则根共享，旧Prepared不被修改；已有profile返回原体，非法类型／变体及准备失败不发布半套资格。候选合并模型、纹理、影子、资源来源及模型内存收据；Manifest只替换profile目录，保原地形准入事实。`PolicyHolder.ReplaceProfiles(previous, next *CapabilityManifest) error`仅以当前清单身份交换同文档对象目录，不放宽其它规则。
- B只改`internal/render`：新`PrepareObjectResources(input InitialScene) (commit func(), abort func(), err error)`接收候选完整资源目录，检查当前Doc／Revision，在GPU owner线程中仅登记新增纹理／模型来源／固定影子；复用已存在内容，不替换旧正文、对象、token、时钟或flight。成功commit更新目录／modelCatalog及资源统计；失败／abort沿原退休链释放新增引用，不丢旧引用。准备本身不制造呈现帧或新作者版本。
- 宿主与作者实施者只改`internal/app`、`internal/observe`及必要`internal/editdoc`：新增`ProfilePrepareControl{TypeID [4]byte, Variation int32}`与`Command.ProfilePrepare`，Action=`profile.prepare`；HTTP／MCP同队列、同Doc／ExpectedRevision与generation检查。worker解析依赖，owner接纳资源后发布Prepared、能力、追加寻路profile及现有FX／播放资源目录；不重建运行实例，不重置当前动画、天气或地形。通过现有命令ID重放规则处理重放，完成Job保Doc／Revision且无需伪造新帧；真正Add仍等待其完成新帧。
- 只增加同Doc当前revision的placement寻路规则，不重算／替换原WPM四层或既有贡献，不改变作者历史／保存状态；原图只读。HTTP `GET /v1/object-catalog`沿现profiles的分页／docId规则，MCP同能力可见。目录可列出尚未准备的类型，不能据此宣称模型可编辑。
- 子代理仅实施与gofmt，不运行测试／产品／性能、不写文档、不清理。根集中CPU最多五个新增完整父（目录、目标资源、renderer追加、命令、寻路规则）及不超过三个直接旧父；不跑全仓／race／独立GPU矩阵。以实际刷刷刷地图准备本图未用类型、同Scene新增、Undo／Redo、完成PNG、Save副本独立成员审计及同EXE新PID冷开为主；必要受控坏资源只检失败后旧状态不变。FPS只作同机位正常成功Present观察，不把本功能承诺为帧率提升。
- 计划／完整实现与修复／限定验收分别保存中文检查点；不新增一套轮次验收文档，结果收回施工计划与现有合同。其它编辑缺口及具名渲染限制继续保留。

**R92**　按用户2026-11-05明确的非游戏内预览／编辑范围，本轮只实现Variation与Flags属性。Life保原记录及已有静态显示，不增加主动修改、生命跨0或死活切换，不作为本轮待恢复功能。Flags只改低三位、保原高位，沿现消费，不推断未证的可见／实心／Z勾选位。当前footprint没有按Flags切换，实际验证明确记录不变；原Z跟随仍按R95等待Q04。Add省略Flags／Life时取既有profile默认，Life显式值仍受原默认门约束。DOO写入只涉及指定变体／Flags字节，实际寻路变化沿既有规则写WPM。

#### R92当前施工合同（2026-11-05）

- 基线9b23b1b，.52／FW7bcb／libs14ec不动；最多三个Sol／max子代理，本批两个分别实施作者／协议与宿主，新tmp worktree互不交叉；根调研、合同、审源、集中测试、串合及清理。root临时512MiB、每子代理16MiB。子代理仅实施／gofmt，不运行测试、构建、产品、性能，不写文档／调研／清理。
- 作者／协议实施者只改`internal/editdoc`及`internal/observe`必要Go：在现`PlacementTransform`增加可选`Variation *int32`、`Flags *byte`，保当前完整Position／Angle／Scale更新合同。Variation非负；Flags输入0..7，替换旧字节低三位并保旧高位。未提供属性保旧值，输入null拒绝。指纹包含两属性的存在性与值，槽记录／差分／Undo／Redo／保存均更新这些字段，保Life、原创建号、掉落、扩展及特殊尾；不增加Update.Life。
- `PlacementSpec`保现byte字段，增加`UseDefaultFlags bool`、`UseDefaultLife bool`且`json:"-"`，仅表示传输省略字段到宿主解析的意图；Go直接构造的既有byte仍视为显式值。HTTP／MCP共用解码仅在Add缺字段时置标志，显式0保留、null拒绝；宿主在入作者指纹前以profile补默认值，不额外发命令。公开MCP Edit schema列出Add／Remove／Update／Height及新属性，Flags／Life的Add默认值依profile而非schema常数。
- 宿主实施者只改`internal/app`必要Go：深复制两属性指针，入作者指纹前解析并清掉Add默认意图；放开原Add.Flags必须等profile的旧门并限0..7，Add.Life仍必须等profile默认。目标profile须已准备且Editable，沿现模型来源替换、Definition mask、时钟及FX路径实现变体；同资产Flags改变保原实例与时钟，不重建Scene／全图／其它实例，不增加Life0绘制域转换。
- sceneimport与render复用现资源和来源替换接口，不改原Life编辑资格／静态外观，Update热路不解析模型／纹理／footprint／影子。如有实际缺陷由根协调对应owner修复。Document内部PlacementSpec保原byte构造合同，公开HTTP／MCP及宿主约束新Flags；不为内部原始数据另加限制。
- 精简新增父限定`TestPlacementAttributes`（作者／历史／字段保存）、`TestPlacementAttributeProtocol`（HTTP／MCP形状与缺省）、`TestPlacementAttributeBridge`（换源、指针隔离、默认与clock／FX）；根另选最多三个直接旧父，不跑整仓、race或独立GPU矩阵。实际刷刷刷地图优先：蘑菇变体切换、Flags低三位及当前寻路不变、Undo／Redo、暖恢复、完成PNG、副本保存独立成员／属性字节审计及同EXE新PID冷开。期望事前冻结，Life及未改字段须保全，不从结果回填。
- 计划／完整实现与修复／限定验收分中文提交；根沿施工表及现D-01／D-02／接口维护，不新建轮次归档。正常成功Present FPS、加载及编辑延迟仅作本次功能观察，不承诺未经对照的优化收益。

**R93**　开工先查：原图没有w3r／w3c时，经mpq.SaveChecked新增成员能否成功（mpq/archive.go:36-44能扩表；save.go目前只对doo有新建分支，见67-94）。V3政策，待原生证（Q07、Q08）：公开格式字段全保留；新区域按KKWE命名`"%s %03d"`；不画区域框和镜头gizmo，不播区域天气／声音。第3步：region.edit与camera.edit的Add／Update／Remove与GET `/v1/regions`、`/v1/cameras`一致。第6步WrittenMembers={war3map.w3r}或{war3map.w3c}；第7步按公开格式逐字段比对。第4步改为编辑前后视口PNG相同（本轮没有渲染影响）。

**R94**　范围（用户2026-11-01定）：单位、物品可以放置到地面，不提供物编属性修改。Add取类型、玩家、位置、朝向；Update只改位置与朝向；Remove删除。不开玩家、HP%、MP%、英雄等级、库存、掉落等实例字段的修改。最大风险是显示句柄由固定数改为作者句柄（editdoc/document.go:403-456）。V3政策，待原生证（Q06）：英雄、库存、技能、掉落、随机块保持原字节；新增单位只复制同类型已有条目的这些块，本图没有同类型条目时取KKWE新放默认。第3步：Add后新帧出现该单位且队伍色正确；Update后新帧位置与朝向变化；Remove后实例与影子消失。第6步WrittenMembers={war3mapUnits.doo}；第7步只有目标条目的目标字段变化。一轮做不完时拆成R94a（writer、作者、保存，只开Update／Remove）和R94b（Add与新类型）。

**R95**　前置：用户定（2026-11-01）等Q04查明KKWE的处理方式，再决定是否改[RENDER-BEHAVIOR.md:18](RENDER-BEHAVIOR.md)的“保DOO原作者Z”；在此之前V3保持原Z，本轮不开工。候选政策，待原生证（Q04）：flags&4==0的条目Z随地形派生，并在保存时写回。这应与KKWE读后再存的结果一致`[推测]`：依据是S4c:114加上Z写自`rec+20`（S4:97），但param→rec的搬运尚未展开（S4 U2:402）。第3步：两棵树分别为flags&4==0和flags&4==4，在其下raise；前者跟随新地形帧，后者不动。第6步WrittenMembers={war3map.w3e, war3map.doo}；第7步只有flags&4==0条目的Z变化，值等于新地高。

**R96**　第0步：从0.17.52冷日志`拒绝分类`统计各门的拒绝格数，按影响排序。只开第一门（候选：崖层边界、坡道格、水格、固定bshd接收域），其余门留给后续轮。第3步：在被开放类别的格上重放原被拒命令，结果变为completed，派生（材质、岸线、影子）正确。

**R97-R101**　开工前先把对应Q的结论写成V3规则：R97的全图预算独立于局部上限（observe/types.go:29-31不放宽），WrittenMembers={war3map.w3e, war3map.wpm}；R98的w3e头palette与点索引按重映射规则重写；R99的尺寸变化牵连成员全部重写并走整场景冷建；R100的war3map.shd与KKWE同图同操作的输出逐字节对比；R101按Q01的差异逐项修，最后由用户在KKWE中打开、另存并逐成员diff，确认没有语义差异。

## 6. 待调研需求

下列请求交给用户或研究员执行，本轮不做原生取证。方法代号：A＝用户在KKWE（L50所列`WorldEditKKWE.exe`，4,378,714 B）里对冻结小图做指定操作后另存，逐成员二进制diff；F＝按L50的Frida取证计划在所列VA下hook；I＝IDA静态反编译所列VA（样本同S4第3行）。

| # | 要观察的KKWE行为 | 方法 | 影响 |
|---|---|---|---|
| Q01 | KKWE打开V3保存的图（含高度、纹理、doodad增删改，R93之后再加w3r／w3c），分别做“不改直接另存”和“做同样编辑后另存”，逐成员diff。报告KKWE能否打开、是否报错，以及未授权位、DOO行序、名表外成员的去留 | A | 全部作者功能；R101 |
| Q02 | 用调色板新放doodad和destructible各一个，各重复3次。记录DOO新条目的variation、角度、缩放、Z、flags字节3位、life、byte37、尾部int32（rec+344）分配规则，以及`sub_550140`、`sub_563EF0`内的默认值来源 | A＋I | R91、R92 |
| Q03 | doodad／destructible调色板是否按tileset过滤，是否含本图w3d／w3b自定义行；每项变体数从哪来（`sub_54FD10`） | A（调色板截图）＋I | R91 |
| Q04 | 两棵树分别为flags&4==0和flags&4==4，在其下用高度笔刷抬升：视口里是否跟随；不重开直接另存时doo里的Z是否变化；Game.dll 1.27读DOO是否也按flags&4覆盖Z | A＋F（`sub_609860`、`sub_62BA10`断点）＋I（Game.dll DOO读侧） | R95 |
| Q05 | 属性面板改变体、生命%以及可见／实心／固定Z等勾选项后，各写doo哪个字段哪一位；`sub_60B9E0`、`sub_60BF50`、`sub_60C210`分别是哪个setter（S1 U2:507-513） | A＋I | R92 |
| Q06 | 新放普通单位、英雄、物品、起始位置各一个，再移动、旋转、删除：war3mapUnits.doo各字段（玩家、朝向、HP%、MP%、自定义色、英雄等级、库存、掉落）的新放默认值与逐字段diff；slot54虚调用与`sub_62C390`的字段表；移动起始位置是否同时改w3i。R94只做放置（用户2026-11-01定），不需要改属性后的diff | A＋I | R94 |
| Q07 | 区域新建、改名、改rect、设天气／声音／颜色、删除后的w3r diff：版本号、字段顺序、默认名与颜色、删除后的编号；视口是否画区域框，是否播区域天气（`sub_62AD10`） | A＋I | R93 |
| Q08 | 镜头新建（是否取当前视角）、改名、删除后的w3c diff：版本、字段、默认值（`sub_5AEBB0`） | A＋I | R93 |
| Q09 | Modify Tileset替换一种纹理、增删纹理（是否限16种）、改崖型后：w3e头palette与点索引的diff，删除纹理时点如何重映射，是否可撤销 | A | R98 |
| Q10 | 全图Randomize／Smooth的菜单入口、参数与撤销（`sub_5A4F10`）；是否有全图水位调整入口 | A＋I | R97 |
| Q11 | 地图扩大／缩小及改镜头边界后：w3e尺寸与中心，doo／Units.doo／w3r坐标是否平移，wpm／shd是否重算，w3i边界与可玩区的diff | A | R99 |
| Q12 | 放一棵带影子的树，分别在“计算阴影”前后另存：war3map.shd的diff与count（S4 U4:404）；纯地形编辑后另存时Map.blp／tga与.mmp是否变化 | A＋F（`CTerrain+0x23C`写断点） | R100；小地图（§7） |
| Q13 | 谁写W3E水字的0x4000（运行记录`+12` bit7）：地图尺寸或镜头边界对话框，还是其它工具 | I（反查`+12`上`\|=0x80`的写点）＋A | R99 |
| Q14 | TFT图另存后war3map.doo与war3mapUnits.doo的version／subversion（a3取值）；删除中间一个doodad后的行序，以及尾部int32是否重编号 | A | §3结论；R101 |
| Q15 | KKWE／YDWE插件是否另有pathing笔刷或菜单 | A（菜单截图） | 只用于确认§7 |

最关键的3项：

1. **Q01**：决定V3只写变化成员的保存方式能否被KKWE接受，影响已交付的全部作者功能。
2. **Q04**：决定地形编辑后对象高度是否正确，牵涉已交付的高度、悬崖、水编辑。
3. **Q02**：决定新放对象的默认字节，R91、R92的Add默认值都依赖它。

交付沿[R17交付约定](NATIVE-EVIDENCE-REQUEST-R17.md)：报告／JSON放`tmp/r90-user-kkwe-edit-evidence/<batch>/`，冻结地图和PNG放`bin/r90-user-kkwe-edit-evidence/<batch>/`；标明已证／未证、PE、地址或调用链、样本范围；原机gold在V3比较前冻结。

## 7. 范围外（本阶段不做）

| 项 | 说明与依据 |
|---|---|
| GUI编辑 | 已有GUI保留，不扩编辑控件（[AGENTS.md:19](../AGENTS.md)）；app/controller.go:1626的SetTool只供已有GUI |
| 触发器与脚本 | .wtg、.wct、war3map.j／.lua保持原字节；JASS VM与KK脚本链（work66、work67）不进编辑阶段 |
| 物编表 | w3u、w3t、w3b、w3d、w3a、w3h、w3q只读，用于profile（sceneimport/import.go:443-458），不写，不新建自定义类型 |
| 其它成员 | .w3s、.imp、.wts、war3mapExtra.txt保持原字节 |
| W3I非地形字段 | 玩家、势力、载入画面、选项等不编辑；镜头边界与尺寸只在R99做 |
| 单位导航与游戏模拟 | WPM只作编辑派生与保存依赖（[AGENTS.md:20](../AGENTS.md)） |
| 区域天气／声音播放 | R93只读写字段，不播放 |
| 桥top与地图平移 | category-B桥top另域；special全表偏移的父流程未知，不造平移API（[CONSTRUCTION-PLAN.md:108](CONSTRUCTION-PLAN.md)） |
| 与KKWE整包字节相同的保存 | 不做全量重写或MPQ重建，目标是成员语义一致（§3） |
| pathing笔刷 | KKWE七核里没有（E10） |
| 小地图重生成 | Map.blp／tga与.mmp保持原字节，等Q12有结论后再定 |
| 逐事件撤销 | 不按KKWE的N+2 group对齐，一个手势记一条历史（E28） |
