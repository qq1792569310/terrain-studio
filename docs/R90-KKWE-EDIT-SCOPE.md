# R90 KKWE真实编辑范围与施工排期

本页是R90调研轮的产出：只读调研、不改产品代码，供根派发编辑阶段的实现轮次。当前轮次、版本与阶段只见[施工计划顶部状态表](CONSTRUCTION-PLAN.md#当前状态)，本页不维护进度。编辑阶段只做HTTP／现有MCP编辑，不做GUI编辑（[状态表](CONSTRUCTION-PLAN.md#当前状态)“轮次”行、[CONSTRUCTION-PLAN.md:113](CONSTRUCTION-PLAN.md)）。

2026-11-08范围更新：用户随后单独授权外部模型导入与非单位物编创建。原E12和§7中“w3d／w3b只读、不新建自定义类型、imp保全”的限制仅属于R90原范围；现`model.import`可导入实际模型依赖、生成doodad／destructible定义并更新imp，实例仍写普通doo，单位／物品物编不扩入。依据为本批源码和西方世界保存成员审计，现行接口见[调用示例](PROTOCOL-AND-EVIDENCE.md#导入模型并创建装饰物)、[D-02](EDIT-SAVE-DEPENDENCIES.md)，实现与限定验收只见[当前状态](CONSTRUCTION-PLAN.md#当前状态)。下文原调研记录保持。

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

1. **地形**：五种高度算子、原palette前16项的地面纹理、荒芜、五层悬崖算子及CliffID追加、坡道、深浅水、Nothing／Unnothing边界都已有HTTP／MCP作者链和保存冷开验收（[EDIT-SAVE-DEPENDENCIES.md:199-211](EDIT-SAVE-DEPENDENCIES.md)）。地面／崖表的增、换、删（`terrain.palette`，点下标随之重映射）（R98）与整图／矩形高度工具（R97）已合入并经实图验收；自由水位尚未实现，KKWE入口也未确认；中文字符串表未命中不能证明入口不存在。固定bshd接收域仍被能力门拒绝，五张实测图都碰不到（§2 E01-E10、E24、E25）。
2. **对象**：doodad／destructible可从完整定义目录选本图未用类型／变体，经`profile.prepare`取得Editable后Add／Remove；Update支持Position／Angle／Scale及可选Variation／Flags低三位。Life只保全，不作新增作者编辑或游戏行为；当前实现与限定验收只见施工表（E11-E15）。
3. **单位／物品、区域、镜头、地图尺寸／W3I**：单位／物品可增删、移动、转向、改玩家（R94，`unit.edit`），物编实例属性不改，起始位置可移动（同改W3I与脚本）；区域与地图镜头可增删改（R93，`region.edit`／`camera.edit`）；`map.resize`／`map.bounds`改尺寸与可玩区并重排相关成员，war3map.j的`SetCameraBounds`随之改写（R99）。游戏里的预放单位、区域、镜头与起点由WE生成的war3map.j创建（LostTemple原脚本117处`CreateUnit`、4处`DefineStartLocation`，DotA脚本有`CreateRegions`），V3不重新生成脚本，这几类编辑要经KKWE另存重新生成脚本后才在游戏里生效；地形、装饰物由游戏直接读成员，不受此限（E18-E23）。
4. **已证行为差**：KKWE读DOO时，flags bit2为0的条目用地形高度覆盖Z（`[实证]` S4r:146／156、S4c:114）；V3（R95）在地形作者变化和Add／Update时按同一规则给普通条目取地面Z并在保存时写回；冷开仍直接读文件Z，未经编辑的条目与KKWE读后的Z可能不同（IceCrown原图差值全部小于256）。
5. **保存**：KKWE每次保存全量重写所有成员并重建MPQ（S1:29-31、186）；V3只写变化成员，保留未知成员与512B前缀（editdoc/save.go:39-124）。字段语义可以对齐，字节不同；现有样本的KKWE读回结果见G12与[交接§4](HANDOFF.md#4-kkwe读回测试r90-g12)，区域环境音缺陷正在修复，未验证范围不外推。

## 1. 现有HTTP／MCP编辑面与保存写集

HTTP／MCP是唯一编辑与验收入口（[AGENTS.md:18-19](../AGENTS.md)）。以下均为`[源]`。

| 面 | 现状 | 位置 |
|---|---|---|
| 命令 | POST `/v1/commands`返回202，Job经queued→running→author_committed→completed；CAS用ExpectedRevision，CommandID幂等。Action为open、edit、special.edit、region.edit、camera.edit、unit.edit、terrain.palette、terrain.global、shadow.bake、map.resize、map.bounds、profile.prepare、undo、redo、save、recover、brush.begin／stamp／end、brush.stroke、playback、terrain.view、weather | observe/routes.go:76-97、294；app/controller.go:174 |
| 非作者命令 | playback、terrain.view、weather单独排队，不改作者Revision，不进保存写集；weather不写W3I | app/controller.go:321-332；[EDIT-SAVE-DEPENDENCIES.md:42](EDIT-SAVE-DEPENDENCIES.md) |
| 笔刷 | raise、lower、plateau、noise、smooth、texture、blight、cliff、ramp、deep、shallow、composite；Size 1..8，circle／square；一个Begin…End手势记一条外层历史 | editdoc/types.go:159-172；observe/brush.go:68-94；editdoc/brush.go:66-227、571 |
| 对象编辑 | `Edit{Add,Remove,Update,Height}`；Update有Handle、Position（[x,y]或[x,y,z]，Z按R95）、Angle、Scale、SetAngle及可选Variation、Flags；单位、区域、地图镜头另走`unit.edit`、`region.edit`、`camera.edit` | editdoc/types.go:84-89、116-123；editdoc/placement.go:159-228 |
| 特殊地形 | special.edit有序Steps：Place{TypeID,World}、Remove{Handle}、Reset{Handle,TargetTypeID,World} | editdoc/special.go:14-30；[INTERFACES.md:482](INTERFACES.md) |
| 读面 | `/v1/state`、profiles、placements、units、regions、cameras、object-catalog、terrain、pathing、terrain-choices、jobs、captures／png；MCP十七个工具覆盖以上读面（截图为`v3_capture`，视口相机为`v3_camera`），另有`v3_cliff_choices` | [PROTOCOL-AND-EVIDENCE.md:84-97](PROTOCOL-AND-EVIDENCE.md)；observe/mcp.go:472-479 |
| 上限 | Add／Remove／Update各128，HeightEdits 64，HeightPoints 4096，PathingCells 4096，PageSize 256 | observe/types.go:29-31；observe/routes.go:323-336 |
| 能力门 | 每格拒绝原因：坡道、水、崖层边界；有固定bshd的destructible锁其接收矩形，投影未知时锁全图；对象须为Editable profile且Life≠0。统计只写冷日志，没有HTTP汇总 | sceneimport/capabilities.go:213-251、254-280、486-503；app/controller.go:1402-1403 |
| 保存写集 | 按净变化写war3map.w3e（palette或点变化）、war3map.doo（对象或special变化；原包没有时可新建）、war3map.wpm（pathing被触及）、war3mapUnits.doo、war3map.w3r、war3map.w3c，尺寸／可玩区变化另写war3map.w3i、war3map.shd及脚本的SetCameraBounds，显式影子烘焙写war3map.shd，移动起点写war3map.w3i与脚本的DefineStartLocation；其余成员和512B前缀保持原字节；实际写集由SaveReceipt.WrittenMembers报告 | editdoc/save.go:39-124、67-99；editdoc/types.go:391-398 |
| 打开 | Document读w3e／doo及w3r／w3c／Units.doo静态表，W3I供尺寸重排；MPQ层能扩哈希表新增成员（`SetMaxFileCount`） | editdoc/document.go:203-260；mpq/archive.go:36-44 |

## 2. 编辑操作清单

列说明：“KKWE行为”给证据；“V3现状”标已实现／部分／缺失；“保存成员”是改动后应写的成员；“需重建的渲染部分”指暖态局部派生。

### 2.1 地形

| # | 操作 | KKWE行为（证据） | V3现状 | 保存成员 | 需重建的渲染部分 |
|---|---|---|---|---|---|
| E01 | 高度：抬／降／平台／平滑／噪声 | 核`sub_5A54D0`；平台取`ct[594]`，噪声为旧值＋`sub_5A51F0(100)`，平滑核`[[1,2,1],[2,0,2],[1,2,1]]`配INI权（T1:25、216-217、231）；脏位0x103不触发pathing（S1:181）`[实证]` | 已实现：editdoc/brush_height.go:128-147、editdoc/brush_noise.go；raw高度钳在0..16383（editdoc/height.go:53-108）；INI规则取自客户端（sceneimport/resources.go:200-225）；水格只放行干陆高度（sceneimport/capabilities.go:228-229） | w3e；KKWE是否同时同步贴地doodad在doo里的z为`[推测]`（S1:181、U6 533-536） | 地表几何、法线、ShadeReceiver、Bounds、岸线（app/terrain_changes.go:123-142）；单位镜像跟随Z（app/unit_item_preview.go:32-96），普通DOO对象Z跟随（E16） |
| E02 | 地面纹理（含数量上限与替换） | 核`sub_55EE30`：`desc[3]`为纹理id 0..15，`desc[7]`为变体（S3:200、212）；record[8]低4位写盘，palette取`CTerrain+240/+244`，mask 4触发pathing（S1:95、182）`[实证]`；Modify Tileset的替换／删除及超过16种的行为未确认（Q09） | 已合入：纹理笔刷遇表外GroundID在表未满16项时自动追加；`terrain.palette`可增、换、删地面表行，点下标随之重映射（E25）；变体-1..31（observe/brush.go:79-82） | w3e（palette变化时整表重写，editdoc/save.go:39-64）；wpm | 地面材质、贴地对象、CPU pathing；追加的材质须已在Universe内 |
| E03 | 悬崖层级与崖型 | 核`sub_57F870`：`desc[3]`只有0..4有效，是层级操作；`desc[4]`为崖组id（S3:214）`[实证]`；崖palette替换未确认（Q09） | 已实现五算子（observe/brush.go:91-94）；CliffID须在palette内或经前缀追加（editdoc/brush_cliff.go:48-58、editdoc/terrain_cliff_palette.go:78-108）；崖表增、换、删经`terrain.palette`（E25） | w3e；wpm | 拓扑、崖模型、几何、材质、岸线、水尾、贴地对象 |
| E04 | 坡道 | 核`sub_5A8FD0`：a2区分加／清，不用尺寸和形状（S3:215）；写`+12` bit1，落盘为0x10（S3:314、S1:95）`[实证]` | 已实现：native／composite两入口，保留伪id（editdoc/brush_ramp.go:147、observe/brush.go:122-125） | w3e；wpm | 坡道拓扑、几何、材质、pathing |
| E05 | 深浅水 | 核`sub_5F0510`：a2为5深／6浅，a3为水组id；与plateau(size+2)、cliff(2)串成一个group内3个action（S3:216、M0:48）；水工具写0x40（S1:183）`[实证]` | 受支持域已实现：Water正文只有CliffID，不接受自由水型或水位（observe/brush.go:87-90；editdoc/brush_water.go:71、102） | w3e；wpm；shd不变（S1:183） | 水面、岸线、PRE2岸浪、pathing、几何 |
| E06 | 全图水位／WaterID | 未确认：WE 1.27中文串表搜索只找到“初始水位”与“强制水的高度限制”，未核实际菜单／命令覆盖，不能由此断言入口不存在（2026-11-06更正） | 尚缺任意水位／WaterID入口；本轮不扩实现，保留待证 | w3e水字低14位 | 全水面、岸线、pathing |
| E07 | 荒芜 | 核`sub_5EDEA0`：a2区分置／清（S3:217）；纹理伪id 1112295751＝BLIG（S3:221）`[实证]`。S3:315把荒芜记作`+12` bit6（`\|0x40`），与S1:95的bit2→0x20对位不符；原生纠错把荒芜writer定为disk 0x20（[EDIT-SAVE-DEPENDENCIES.md:259](EDIT-SAVE-DEPENDENCIES.md)），V3按此实现并已验（同文件:205） | 已实现：editdoc/brush_blight.go:12；须Doc荒芜资源就绪（app/deltas.go:211-213） | w3e；wpm | 荒芜材质、地面材质、pathing |
| E08 | 地形边界Nothing／Unnothing | MiscBrushes含Blight、Nothing、Unnothing、DeepWater、ShallowWater、Ramp（S3:266-273）；伪id 1313821768／1313821778置／清纹理bit6（S3:221-222），落盘为byte4的0x80（S1:95），引擎读侧称“编辑器边界”（W381:40、72）`[实证]` | 已实现：composite用`Structure:none`＋`Material:nothing/unnothing`（editdoc/brush_composite.go:463-464、652）；ramp材质置／清`v[4]`的0x80（editdoc/brush_ramp.go:351-354） | w3e；wpm | 边界tile显示、pathing |
| E09 | 水字0x4000边界位 | 写侧在`record[12]&0x80`时OR上0x4000（S1:94）`[实证]`；引擎读侧把该位当“边界格”（W381:34、68），与S1:94“有水”的注释冲突，以W381和war3/w3e/w3e.go:27为准。S1:183把0x4000归入水工具写集，但所附写点只有`\|=0x10`（bit4→0x40）；哪个工具或对话框设置此位未确认（Q13） | 已实现（R99，2026-11-05）：0x4000为不可玩边缘位，由`map.bounds`／`map.resize`按四边不可玩宽度整图重写（最后一行／列清零），与HiveWE `corner_map_edge`一致；热编辑仍拒绝改该位 | w3e | 边界显示；PathModel／CTerrainBounds四边显示未闭（[RENDER-BEHAVIOR.md:387](RENDER-BEHAVIOR.md)） |
| E10 | pathing笔刷 | 七核（纹理／高度／悬崖／坡道／水／荒芜／区域）中没有pathing核（S3:212-219）`[实证]`；pathing只由地形和对象派生；KKWE／YDWE插件是否另有pathing入口未确认（Q15） | 不做：WPM只作编辑派生与保存依赖（[AGENTS.md:20](../AGENTS.md)；editdoc/save.go:97-99） | wpm（派生） | — |

### 2.2 doodad／destructible

| # | 操作 | KKWE行为（证据） | V3现状 | 保存成员 | 需重建的渲染部分 |
|---|---|---|---|---|---|
| E11 | 放置本图已有类型 | `sub_5292F0`→`sub_550140`→`sub_549620`追加模板，life%置0x64（P2:54-60、87-91）；doodad与destructible同表（P2:282-291），原默认variation／角度／缩放／Z／flags未确认（Q02） | 新条目ItemTable=-1、UniqueID取nextCreation；Flags省略默认2（R95，原6），显式0..7可用；Life省略取profile默认（doodad 255／destructible 100，V3政策）；Z按R95取地面，固定Z位为1时用给出的Z | doo | 对象实例、固定影子、footprint→pathing |
| E12 | 放置本图没有的类型 | 调色板项经`sub_54FD10`取字段（P2:54）；原调色板构成未确认不阻断V3全表政策 | 已有对象类型目录、`profile.prepare`与renderer同Scene资源追加，限定验收见施工表；客户端只选类型，资源仍由宿主解析和授予资格 | doo；已有w3d／w3b只读，不新增物编定义 | 模型／纹理、实例、影子、footprint及保存冷开 |
| E13 | 移动／旋转／缩放 | 统一拆分器`sub_565C60`→`sub_563E10`（近零缩放置1.0）→重挂（M0:44、S1:294-327）；三个具体setter未逐字段核实（S1 U2:507-513） | 已实现：edit.Update（editdoc/placement.go:173-196、312-329） | doo | 实例变换、影子、footprint→pathing |
| E14 | 删除 | `sub_564D90`用swap-with-last压紧，没有空闲链（S1:35-38、255）`[实证]` | 已实现：edit.Remove；保存保持创建序（editdoc/placement.go:162、246-255），与KKWE行序不同（§3） | doo | 移除实例、影子、pathing |
| E15 | 变体／Flags及Life保全 | 原写盘flags现算三位、life%取rec+332（S4:102-104）；具体勾选位义未确认（Q05） | Update已有Variation／Flags可选输入、指纹和槽记录写回；Flags保原高位，Life及既有静态显示保持，范围见当前合同 | doo | 变体换模型；Flags沿现消费，当前寻路不变；不增加生命切换 |
| E16 | 地形变化后对象Z | 读DOO时（v≥6）取磁盘flags字节，`(flags&4)==0`时用`sub_5A5B20(xy,7)`覆盖Z（S4r:146、156；S4c:93-125）`[实证]`；编辑期高度笔刷是否即时改记录Z未确认（S1:533-536、Q04） | 已实现（R95，2026-11-05）：地形作者变化后flags&4==0的普通DOO条目Z随新地面，与地形同一历史项，保存写新Z；固定Z条目不动；Add／Update的Z也由地面派生，见[INTERFACES](INTERFACES.md#r95-普通doo地面z合同) | 若跟随，保存时须把新地高写入doo的Z | 对象World、影子、footprint |
| E17 | 特殊地形doodad（category-C） | 见R15证据与[R22](R22-KKWE-DELIVERED-EVIDENCE.md) | 受支持域已实现：special.edit（[EDIT-SAVE-DEPENDENCIES.md:210](EDIT-SAVE-DEPENDENCIES.md)）；未覆盖组合与category-B桥top另域（[CONSTRUCTION-PLAN.md:107-108](CONSTRUCTION-PLAN.md)） | doo special尾 | special层 |

### 2.3 单位／物品

| # | 操作 | KKWE行为（证据） | V3现状 | 保存成员 | 需重建的渲染部分 |
|---|---|---|---|---|---|
| E18 | 放置／移动／旋转／删除 | 与doodad同392B表、同新增链；`sub_54F970`按uDNR／bDNR／iDNR／sloc判类别（P2:282-291）；同一writer `sub_62BB10`以a3选版本7／9或8／11（S4:85-86；不按文件名硬定，见[EDIT-SAVE-DEPENDENCIES.md:258](EDIT-SAVE-DEPENDENCIES.md)）`[实证]` | 已实现（R94，2026-11-05）：`unit.edit`增改删、`GET /v1/units`／MCP `v3_units`，作者域复用R93静态表，按净变化写出Units.doo；合同见[INTERFACES](INTERFACES.md#r94-单位物品放置作者合同) | war3mapUnits.doo | 单位实例、贴地影子／ubersplat、队伍色、HP0 Death锁帧 |
| E19 | 属性：玩家、朝向、HP%、MP%、自定义色、英雄等级、库存、掉落 | 单位扩展块经slot54虚调用和`sub_62C390`（`rec+188`起的子容器）写出（S4:103、113），逐字段未展开，未确认（Q06） | R94只开玩家（`unit.edit` Update的Owner，新色须已准备）；HP%、MP%、自定义色、英雄等级、库存、掉落按用户2026-11-01决定不改，原字节保全 | war3mapUnits.doo | 队伍色、死亡外观、ubersplat |
| E20 | 起始位置（sloc） | 与doodad同表的类别（P2:290-291）；是否同步W3I玩家起点未确认（Q06） | 可移动（2026-11-06）：`unit.edit`改sloc的Position，同事务改W3I该玩家起点与war3map.j的`DefineStartLocation`；不能新增、删除、改朝向或玩家；重排使起点落到可玩区外时拒绝（R99） | war3mapUnits.doo；可能涉w3i | 无模型 |

### 2.4 区域、镜头、地图与全局

| # | 操作 | KKWE行为（证据） | V3现状 | 保存成员 | 需重建的渲染部分 |
|---|---|---|---|---|---|
| E21 | 区域增删改 | 核`sub_5AAC60`：`Storm_401(336)`建region对象，名字`"%s %03d"`，rect来自两个世界点，不建20B action（S3:218、351）；writer `sub_62ACF0`→`sub_62AD10`为保存第15步（S1:156、219）`[实证]`；字段与默认值未确认（Q07） | 已实现（R93）：`region.edit`增删改、`GET /v1/regions`／MCP `v3_regions`；经典W3R 5／7编解码与尾正文保全，区域天气由当前作者区域导出；合同见[INTERFACES](INTERFACES.md#编辑r93-区域与地图镜头合同) | war3map.w3r | KKWE视口是否画区域框未确认（Q07）；V3政策，待原生证：不画 |
| E22 | 镜头增删改 | writer `sub_5AEBB0`直接`fopen "wb"`，为保存第16步（S1:157、220）`[实证]`；创建入口与字段未确认（Q08） | 已实现（R93）：`camera.edit`增删改、`GET /v1/cameras`／MCP `v3_cameras`，经典W3C v0；`/v1/camera`仍是视口相机（[PROTOCOL-AND-EVIDENCE.md:91](PROTOCOL-AND-EVIDENCE.md)） | war3map.w3c | 不画镜头gizmo（V3政策，待原生证）；可选“视口跳到该镜头” |
| E23 | 地图尺寸与初始参数（W3I） | writer `sub_4E1200`→`sub_4DFDB0`，版本25（TFT）／18（RoC）由a3选；8个float镜头边界在`info+1060`（S4:204-217）`[实证]`；改尺寸时各成员的重排规则未确认（Q11） | 已实现（R99，2026-11-05）：`map.resize`四边扩缩与`map.bounds`可玩区，整场景冷重建、新DocID、清空历史；w3e／w3i／doo／Units.doo／w3r／w3c／shd／wpm按规则重排，合同见[INTERFACES](INTERFACES.md#r99-地图尺寸与可玩区合同)；war3map.j的SetCameraBounds随新镜头边界改写，起点会落到新可玩区外时提交前拒绝 | 改尺寸牵连w3e、doo、Units.doo、w3r、wpm、shd、w3i、小地图 | 整场景冷重建 |
| E24 | 全图工具（Randomize、全图Smooth N次） | `sub_5A4F10`多次调`sub_5A54D0(…,4,…)`后`sub_56D880(0x8000)`给全部chunk置位，不靠delta回滚（S3:349、T1:284、429）`[实证]`；菜单参数与撤销未确认（Q10） | 已实现（R97，2026-11-05）：`terrain.global`整图或矩形smooth／randomize／offset，一条命令一条历史，与同域方形笔刷一次stamp逐点相同；合同见[INTERFACES](INTERFACES.md#r97-全图矩形高度工具合同)；刷刷刷257²整图smooth／randomize／offset实图通过 | w3e | 全图几何及派生 |
| E25 | 地面／崖palette替换、删除 | 写侧palette来自`CTerrain+240/+244`（S1:182）；替换／删除入口和点重映射没有调研，未确认（Q09） | 已合入（edit-tileset）：`terrain.palette`的Ground／Cliff各有add、replace、remove，remove把引用改指Replacement、高位下标前移；LostTemple实图地面与崖表的add、replace、remove（崖型1→0约2.5万点重映射）、表外纹理自动追加、逐步Undo／Redo、recover、保存冷开通过；合同见[INTERFACES](INTERFACES.md#r98-地面崖表增换删合同) | w3e整表 | 引用被换索引的所有chunk材质 |
| E26 | 影子烘焙（war3map.shd） | .shd无头，值只有0x00／0xFF，源`CTerrain+0x240`（S4:191-202），每次保存都写（S1:213）；count来源与计算时机未确认（S4 U4:404、Q12） | 已实现（编辑R100，2026-11-06）：`shadow.bake`按当前地形与全部dshd装饰物重算整张SHD，一条命令一条历史，普通编辑不自动烘焙；与WE所存SHD逐字节一致约97%，合同见[INTERFACES](INTERFACES.md#编辑r100-显式影子烘焙合同) | war3map.shd | ShadeReceiver |
| E27 | 小地图预览 | 保存第11步写Map.tga／blp及.mmp（S1:161-162、215）；算法未确认（Q12） | 不做：保留原字节 | — | — |
| E28 | 撤销粒度 | 一次拖动＝N+2个24B group，每group一个20B action（水位3个）；没有事务和回滚（S3:25、31、183；M0:48） | V3政策：一个Begin…End手势记一条历史，失败整笔不提交（editdoc/brush.go:66-227、571；editdoc/edit.go:351-352）；不按KKWE粒度对齐（[EDIT-SAVE-DEPENDENCIES.md:201](EDIT-SAVE-DEPENDENCIES.md)） | — | — |

## 3. 保存兼容性

| 项 | KKWE | V3 | 结论 |
|---|---|---|---|
| 整包 | 19步把各成员写进`<mapdir>Temp\`，按28项成员名表收集后重建MPQ，再替换原图（S1:29-31、201-223、229-240） | 只写变化成员，保留未知成员与512B前缀（editdoc/save.go:39-124、176-256） | 不追求整包字节相等，目标是成员语义一致（V3政策，待原生证）；名表外成员在KKWE里的去留未确认（Q01） |
| W3E保留位 | 高度字取`&0x3FFF`，水字取`>>18`后按`record[12]&0x80`或上0x4000（S1:93-94）；byte6高4位原样写（S1:97） | 保留原字节，只改已授权位，高位变化被拒（app/terrain_changes.go:99；app/deltas.go:207）；写回原尾字节（editdoc/save.go:59-61） | 已授权字段一致。原图高度字bit14-15或水字bit15非0时，KKWE重存会清零（由S1:93-94公式推得`[推测]`）；实际读回见Q01 |
| DOO版本 | version=`(a3!=0)+7`，subversion=`2*(a3!=0)+9`（S4:85-86） | 保留原版本，接受7/9和8/11（war3/doo/doo.go:21-22、117） | a3在两个成员上的取值未确认（Q14）；[EDIT-SAVE-DEPENDENCIES.md:258](EDIT-SAVE-DEPENDENCIES.md)已更正为“不按文件名硬定” |
| DOO行序 | 删除用swap-with-last，存盘序即新数组序（S1:185） | 保持创建序（editdoc/placement.go:246-255） | 条目集合一致、行序不同；KKWE重存是否改尾部int32（rec+344）编号未确认（Q14） |
| DOO flags字节 | 写盘时现算3位（S4:102） | 保留原字节；新条目省略Flags时默认2（R95） | KKWE新放默认未确认（Q02） |
| DOO Z | `(flags&4)==0`时读侧用地高覆盖（S4c:114） | R95：地形作者变化与Add／Update时普通条目取地面Z并写回；冷开读文件Z | 编辑过的条目一致；未编辑条目的文件Z与地高之差在KKWE重开时被覆盖 |
| SHD／小地图 | 每次保存都写（S1:213-215）；SHD是保存时重算还是只写上次“计算阴影”的结果未确认（Q12） | SHD：显式`shadow.bake`后写重算结果，否则保留原字节；小地图保留原字节 | 不烘焙时V3改地形后SHD可能过期，小地图总会过期；KKWE再存时的结果见Q12 |

## 4. 差距矩阵

难度：S＝单包、接现有链；M＝跨2-3包、新作者域；L＝跨A／B／C或整场景冷重建。证据充分度：足＝静态已证且公开格式明确；部分＝写侧已证、默认值或交互语义缺；缺＝入口或算法未定位。

| # | 缺口 | 难度 | 依赖 | 证据充分度 | 轮次 |
|---|---|---|---|---|---|
| G01 | 本图未用doodad／destructible选型（目录＋按需准备） | M-L | 已接入显式资源追加，不替换整场景；实际接纳范围见施工表 | V3全定义目录政策；原调色板Q03不作共同前置 | R91合同保留，实施已转当前表 |
| G02 | 对象属性：Variation／Flags，Life保全 | M | G01已提供变体profile准备；两属性现链路见施工表 | 原位义可继续参考Q05，不扩生命作者目标 | R92合同 |
| G03 | 区域（w3r）读写与HTTP编辑 | M | 无 | 部分：writer入口已证（S1:156），字段未展开（Q07） | R93已完成 |
| G04 | 镜头（w3c）读写与HTTP编辑 | M | 无，与G03同轮 | 部分：writer入口已证（S1:157），字段未展开（Q08） | R93已完成 |
| G05 | 单位／物品放置与Units.doo writer | L | 用户已定纳入，只放置、不改物编属性（2026-11-01）；新类型依赖G01；save.go与G03串行 | 部分：版本与子容器入口已证（S4:85-86、113），单位扩展字段缺（Q06） | R94已完成（2026-11-05） |
| G06 | 非固定Z对象跟随地形 | M | 已按读侧覆盖规则实施，KKWE编辑期行为（Q04）仍未证 | 部分：读侧覆盖已证（S4c:114），编辑期行为缺（Q04） | R95已完成（2026-11-05） |
| G07 | 能力门：坡道／水／崖层边界格、固定bshd接收域、荒芜格高度。2026-11-05已修崖/水笔刷在坡道、岸、水、崖边格“作者提交后渲染拒绝”，并删除荒芜高度门；三图实测零拒绝。固定bshd接收域仍在提交前拒绝；无水干图Duskwood坡道格崖／水笔刷实测全部成功 | M（每门） | 0.17.52冷日志实测拒绝分布 | 部分：门来自V3派生消费者未接（sceneimport/capabilities.go:231-238、279）；所开门的原生派生证据在R96开工时逐门核对 | R96 |
| G08 | 全图工具与全图水位 | M | 全图作者与派生 | 高度工具已实现；KKWE全图水位入口未证 | R97高度工具已完成（2026-11-05）；自由水位尚缺，本轮不扩实现 |
| G09 | 地面／崖palette替换、删除 | M | 全部引用chunk的材质重绑 | 缺：KKWE入口与点重映射未证（Q09），V3按下标前移实施 | R98已完成（2026-11-06） |
| G10 | W3I镜头边界、地图尺寸 | L | 整场景冷重建；E09的0x4000写者 | 部分：w3i布局已证（S4:204-217），重排规则缺（Q11、Q13） | R99已完成（2026-11-05） |
| G11 | 显式影子烘焙（SHD） | M | dshd caster资格（[EDIT-SAVE-DEPENDENCIES.md:266](EDIT-SAVE-DEPENDENCIES.md)） | 已实现（编辑R100）：格式已证（S4:191-202）；算法为V3政策（西南光、地形地平线扫描加dshd三角投影），与WE所存SHD逐字节一致约97%；count与KKWE计算时机未证（Q12） | R100 |
| G12 | KKWE读回V3保存图的修正 | 未知 | Q01实测（用户2026-11-06允许用KKWE打开副本测试） | 已测（[KKWE读回](HANDOFF.md#4-kkwe读回测试r90-g12)）：LostTemple九类样本另存后w3e／wpm／shd与V3逐字节相同，KKWE按w3i重新生成的起点与镜头边界与V3所写相同；不死武夫整湖编辑另存后保留；DotA两图、不死武夫的失败或重写与原图副本相同，属图本身；区域AmbientSound未限于w3s已定义声音的缺陷已修，HTTP保存冷开通过；新刷刷刷副本在KKWE已打开，但桌面工具读树／截图失败，保存未验 | R101（修复已合入，KKWE保存复验受阻） |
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
| R92 | 对象属性：Variation／Flags | A：editdoc类型／指纹／记录，observe共用解码及Edit schema | C：app默认值与指针隔离，复用现换源桥；不扩Life编辑 | R91资源准备 | 2 |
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

**R93**　78af9f5源码已核：MPQ通用保存预扩容后逐成员Upsert并回读，支持新成员；需在Document静态数据分支补expected／missing和保存检查点，不改底层MPQ。W3R现仅最小只读子集，W3C缺；采用本地HiveWE `regions.ixx`／`game_cameras.ixx`的盘布局，保War3世界单位，不复制其坐标归一、固定v7写法或颜色alpha读取。范围为区域／地图镜头静态作者，不画区域框或镜头gizmo，不跳转视口，不播放环境音，不生成JASS。已打开的地图天气预览随区域数据同步，未打开时不自动播放。具体合同如下，结果只见施工表。

#### R93当前施工合同（2026-11-05）

- 基线78af9f5，.52／FW7bcb／libs14ec不动；三个Sol／max子代理分别只实施codec、作者／协议、宿主／导入，各在独立新tmp worktree。根调研、合同、审源、集中测试、串合及清理；root临时512MiB、每子代理16MiB。子代理只实施／gofmt，不运行测试／构建／产品／性能，不写文档、调研、归档或清理。
- Codec只改`internal/war3/w3r`及新`w3c`：W3R保现`Parse([]byte)([]Region,error)`调用，补`File{Version uint32, Regions []Region, Tail []byte}`、`ParseFile`与`(*File).Build`。Region保原Rect／Name／CreationNumber／WeatherID，加`AmbientSound string`、`ColorBGRA [4]byte`、`BlockCamera uint32`、`MinimapColor uint32`；版本5／7及盘序、原字符串字节、浮点位和尾正文保全。W3C只按1.27经典v0：`Camera{Target [2]float32; ZOffset,Rotation,AngleOfAttack,Distance,Roll,FOV,FarZ,NearZ float32; Name string}`、`File{Version uint32,Cameras []Camera,Tail []byte}`、`Parse`／Build；不猜1.31额外字段或v3。结构解析只做一次格式边界校验，作者层对不支持布局保留原成员并明确拒相应编辑，不误当缺失或阻断地形打开。
- 作者／协议只改`internal/editdoc`与`internal/observe`：公共`Region{Handle; w3r.Region}`、`MapCamera{Handle; w3c.Camera}`。`RegionSpec`含Rect、Name（空则自动Region %03d）、WeatherID、AmbientSound、可选ColorBGRA（缺省盘序红色0/0/255/255）；Update含Handle及上述各字段指针。AmbientSound在Add或Update实际改值时须为空或同图w3s版本1已定义的完整声音名，原值未改不追溯，w3s只读（2026-11-06修正）。创建号由原最大值＋1分配，原重复／特殊值不重写，v7额外字段只保留。`MapCameraEdit.Add`取经典Camera全部数值字段（不引入隐含相机默认）；空Name自动Camera %03d，Update为Handle及各字段指针，Remove为Handle。输入数组长度／数值／NUL在边界校验，不加任意资源硬上限。
- 公共方法冻结为`ApplyRegions(Meta,RegionEdit)`、`ApplyCameras(Meta,MapCameraEdit)`及`ReadRegions(docID,revision,offset,limit)`／`ReadCameras(...)`，返回具docId／revision／offset／limit／total／items／hasMore的页；为导入提供`ReadRegionTable(docID,revision)([]Region,error)`。冷Open读两静态成员一次，缺失为空；坏或不支持仅使对应作者读写报错，未改成员仍原样保全。纯核fixture允许显式冻结成员，不能以假缺失掩盖坏读。
- 复用现Apply／Undo／Redo／CAS／memo／预算／Native发布强门。内部`Edit.Regions *RegionEdit`、`Edit.Cameras *MapCameraEdit`均`json:"-"`供typed入口共用事务，`ChangeSet.MetadataChanges`低位1为区域、2为地图镜头；指纹含完整操作与字段存在性，所有历史重放保静态数据。作者槽和历史只改受影响条目，不按命令重建全目录／序列化成员；新增／删除／恢复保稳定Handle、顺序与generation。静态根、字符串及历史加入现预算报价；Save时才组完整目标成员，保存检查点与Undo回到已存状态精确对应。原不存在成员的新增与净撤销须正确处理，未知成员／前缀保全。
- HTTP `GET /v1/regions`、`GET /v1/cameras`按docId／revision分页；MCP追加`v3_regions`、`v3_cameras`。`Action=region.edit`携`Command.Region *RegionEdit`，`camera.edit`携`Command.MapCamera *MapCameraEdit`，其余正文互斥；HTTP／MCP同队列和typed解码，数组不能截断或零补，null不冒省略，不增加GUI控件。视口`/v1/camera`保持原语义。
- 宿主／导入只改`internal/app`／`internal/sceneimport`：深复制typed输入，进入现历史预算与队列，metadata-only作者也推进同Doc镜像及真实完成新帧，保当前Scene、视口、地形、对象与时钟。delta复制／计量／恢复包含metadata mask，暖恢复读当前作者静态区域而非倒退原W3R。MapWeather保W3I全图项，按当前区域顺序导出区域天气；关闭时只更新目录，开启时沿现资源准备／owner weather事务替换原map-owned区域，保显式天气与原开关前宿主快照、种子政策、帧／退休边界，编辑失败后沿原作者与渲染错误合同处理。不新增游戏逻辑或声音播放。
- 精简新父限定`TestRegionFilePreservation`、`TestMapCameraFilePreservation`、`TestStaticMapAuthor`、`TestStaticMapProtocol`、`TestStaticMapHostBridge`，根另选三个直接旧父（保存检查点、MCP、地图天气开关），不跑整仓／race／独立GPU矩阵。实际刷刷刷地图优先，按原元数据事前冻结：两域Add／Update／Remove、UndoRedo／暖恢复、Save副本独立逐字段／成员审计及同EXE新PID冷开；paused同视口／同环境metadata无可视变化时PNG字节相同，天气开启的区域变化另按新帧／现预览状态承证。缺失成员创建用一实际派生副本验证，不改原图、不生成脚本。正常FPS只作功能观察，不承诺优化收益。

**R94**　已完成（2026-11-05），现行合同见[INTERFACES](INTERFACES.md#r94-单位物品放置作者合同)。范围（用户2026-11-01定）：单位、物品可放置到地面，不提供物编属性修改；Update改位置、朝向与玩家。

**R95**　已完成（2026-11-05），按读侧覆盖规则实施：flags&4==0的条目Z随地面并在保存时写回，固定Z条目不动；KKWE编辑期行为（Q04）仍未证。现行合同见[INTERFACES](INTERFACES.md#r95-普通doo地面z合同)。

**R96**　第0步：从0.17.52冷日志`拒绝分类`统计各门的拒绝格数，按影响排序。只开第一门（候选：崖层边界、坡道格、水格、固定bshd接收域），其余门留给后续轮。第3步：在被开放类别的格上重放原被拒命令，结果变为completed，派生（材质、岸线、影子）正确。

**R97-R101**　开工前先把对应Q的结论写成V3规则：R97的全图预算独立于局部上限（observe/types.go:29-31不放宽），WrittenMembers为w3e、wpm及跟随的doo；R98的w3e头palette与点索引按重映射规则重写；R99的尺寸变化牵连成员全部重写并走整场景冷建；R100的war3map.shd与KKWE同图同操作的输出逐字节对比；R101按Q01的差异逐项修，最后由用户在KKWE中打开、另存并逐成员diff，确认没有语义差异。

## 6. 待调研需求

下列请求交给用户或研究员执行，本轮不做原生取证。方法代号：A＝用户在KKWE（L50所列`WorldEditKKWE.exe`，4,378,714 B）里对冻结小图做指定操作后另存，逐成员二进制diff；F＝按L50的Frida取证计划在所列VA下hook；I＝IDA静态反编译所列VA（样本同S4第3行）。

| # | 要观察的KKWE行为 | 方法 | 影响 |
|---|---|---|---|
| Q01 | KKWE打开V3保存的图（含高度、纹理、doodad增删改，R93之后再加w3r／w3c），分别做“不改直接另存”和“做同样编辑后另存”，逐成员diff。报告KKWE能否打开、是否报错，以及未授权位、DOO行序、名表外成员的去留 | A | 全部作者功能；R101 |
| Q02 | 用调色板新放doodad和destructible各一个，各重复3次。记录DOO新条目的variation、角度、缩放、Z、flags字节3位、life、byte37、尾部int32（rec+344）分配规则，以及`sub_550140`、`sub_563EF0`内的默认值来源 | A＋I | R91、R92 |
| Q03 | doodad／destructible调色板是否按tileset过滤，是否含本图w3d／w3b自定义行；每项变体数从哪来（`sub_54FD10`） | A（调色板截图）＋I | R91 |
| Q04 | 两棵树分别为flags&4==0和flags&4==4，在其下用高度笔刷抬升：视口里是否跟随；不重开直接另存时doo里的Z是否变化；Game.dll 1.27读DOO是否也按flags&4覆盖Z | A＋F（`sub_609860`、`sub_62BA10`断点）＋I（Game.dll DOO读侧） | R95 |
| Q05 | 属性面板改变体及可见／实心／固定Z等勾选项后，各写doo哪个字段哪一位；既有三个setter的对应（S1 U2:507-513）。Life仅保原字段，不请求新增修改或生命行为 | A＋I | 静态属性语义参考，不作R93前置 |
| Q06 | 新放普通单位、英雄、物品、起始位置各一个，再移动、旋转、删除：war3mapUnits.doo各字段（玩家、朝向、HP%、MP%、自定义色、英雄等级、库存、掉落）的新放默认值与逐字段diff；slot54虚调用与`sub_62C390`的字段表；移动起始位置是否同时改w3i。R94只做放置（用户2026-11-01定），不需要改属性后的diff | A＋I | R94 |
| Q07 | 区域新建、改名、改rect、设天气／声音／颜色、删除后的w3r diff：版本号、字段顺序、默认名与颜色、删除后的编号；视口是否画区域框，是否播区域天气（`sub_62AD10`） | A＋I | R93 |
| Q08 | 镜头新建（是否取当前视角）、改名、删除后的w3c diff：版本、字段、默认值（`sub_5AEBB0`） | A＋I | R93 |
| Q09 | Modify Tileset替换一种纹理、增删纹理（是否限16种）、改崖型后：w3e头palette与点索引的diff，删除纹理时点如何重映射，是否可撤销 | A | R98 |
| Q10 | 全图Randomize／Smooth的菜单入口、参数与撤销（`sub_5A4F10`）；是否有全图水位调整入口（未证；WE 1.27串表搜索未命中不等于入口不存在） | A＋I | R97 |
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
| 区域新增播放系统／环境声音 | R93只将当前区域接到已有地图天气预览开关；不另建天气系统，不播放环境声音 |
| 桥top与地图平移 | category-B桥top另域；special全表偏移的父流程未知，不造平移API（[CONSTRUCTION-PLAN.md:108](CONSTRUCTION-PLAN.md)） |
| 与KKWE整包字节相同的保存 | 不做全量重写或MPQ重建，目标是成员语义一致（§3） |
| pathing笔刷 | KKWE七核里没有（E10） |
| 小地图重生成 | Map.blp／tga与.mmp保持原字节，等Q12有结论后再定 |
| 逐事件撤销 | 不按KKWE的N+2 group对齐，一个手势记一条历史（E28） |
