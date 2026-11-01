# 手册核对报告：work37地形渲染实现手册与更正历史 对 V3 MAIN

> 本页是2026-11-01手册核对子代理的只读报告原文（原件`tmp/manual-audit-20261101/report.md`），按形成时HEAD f19e0ce的行号保留，不随后续提交改行号。据此新增的冲突、缺证与修复排期见[NATIVE-EVIDENCE-REQUEST-R78-R90](NATIVE-EVIDENCE-REQUEST-R78-R90.md) §2 C13—C15、§3“手册核对新增”行与[施工表](CONSTRUCTION-PLAN.md)。

2026-11-01，只读静态核对。核对对象MAIN `E:\_Project\war3\model\terrain-studio-kaiju-v3`，HEAD f19e0ce（核对期间R85b、R89c、R86c先后并入，行号以f19e0ce为准）。来源、范围与方法见§8。

记法：
- 文档：`496`＝`E:\_Project\war3\war3dll\work37_native_vs_kaiju_render\docs\496-R193-地形渲染实现手册.md`；`527`＝同目录`527-R226-手册更正历史.md`；`528`＝同目录`528-R228-答V3两问-对象Z跟随与LockZ柱面公告板.md`（527之后唯一涉及V3问题的新文档）。`docs/NNN`指同目录同号文件。`496:241`表示文件:行。
- 代码：`render/…`、`sceneimport/…`、`war3/…`、`app/…`均在MAIN `internal\`下；V3文档`docs\…`在MAIN下。
- war3dll轮次一律写“war3dll R2xx”，V3轮次写“R78”等，两套编号不混。
- 判定：一致／需随结论更新／有问题／缺失／不适用；没把握的另标“待确认”，并写缺什么。

## 1. LockZ（最先处理）

496与527只讲地形，没有LockZ或节点公告板内容。LockZ结论只来自528（war3dll R228）。

| # | 528结论及出处 | MAIN现状 | 判定 | 说明与建议 |
|---|---|---|---|---|
| L1 | 原生`BillboardedLockZ`(0x40)只点亮`+0xB1` bit5；`Transform_EvalPerSlot`(`sub_6F77FB40`) case 0x20调`sub_6F77EA10`，源向量恒0，归一得inf，0×inf得NaN，整个节点矩阵被NaN污染，节点不可用（528:13、89-97、99-109、130-142；纯静态，复述docs/261逐寄存器追踪） | `war3/mdx/native_node_transform.go:242-251`：Game域0x40产出两NaN列与001列，不画 | 一致 | 528没有新增运行时证据。P1、C1仍开着（`docs/NATIVE-EVIDENCE-REQUEST-R78-R90.md:11、50`），用户裁决（同文件:128）不变，MAIN不改 |
| L2 | 柱面公告板应挂在`Billboarded`(0x08)上，不是LockZ；若V3把柱面实现在LockZ分支，应移到Billboarded（528:148-149） | MAIN的flags&8分支已按C9D0实现（`native_node_transform.go:261-271`，依据`docs/R51-GAME-NODE-NORMALIZATION-PLAN.md:19`）：首轴＝负ref，次轴＝(−x.y,x.x,0)二维归一，第三轴＝叉积 | 一致 | MAIN无需移动。528第2条说的情形只存在于未并入的r88c草稿 |
| L3 | 选项③“降级为Billboarded（柱面）”是合理偏离，“正好就是V3现有做法”（528:150） | MAIN是NaN不画。柱面实现只在未并入分支codex/r88c-lockz（123c947）：去掉Game域0x40特例后走else分支，x＝norm(facing.xy,0)，z＝(0,0,1)，是真正绕世界Z的柱面基 | 需随结论更新 | 528对V3现状的描述不对。r88c基与C9D0基只在facing水平时相同，C9D0首轴带相机俯仰分量。若用户日后选③，Game域0x40应改走MAIN现有flags&8分支，不是并入r88c。这与P1判定第2条（实测结果等于facing水平投影的绕Z基才用r88c，`NATIVE-EVIDENCE-REQUEST-R78-R90.md:43`）不冲突：一条对应“实测”，一条对应“用户选偏离” |
| L4 | `Billboarded`“保留Z轴”，是柱面（528:111-128） | 同L2 | 待确认 | 528自己的伪码（528:116-120）首轴复制完整3D参考方向，只有次轴z写0。参考方向带z时，第三轴不是世界Z，结果是“无滚转的全朝向”，不是严格柱面。参考方向来自`obj+0x4C`（docs/260：两点差归一，两点由相机/目标给出），上游是否压平未证。只影响528措辞和③的语义，不影响MAIN代码。缺：docs/260参考方向z分量的来源 |
| L5 | 第三轴＝cross(a4,a1)（528:120） | MAIN第三轴＝cross(x,perp)（`native_node_transform.go:271`），即cross(a1,a4) | 待确认 | 叉积顺序相反，符号可能相反。528是Hex-Rays伪码转述，MAIN按R51寄存器级规格实现，暂以R51为准，不改代码。缺：`sub_6F77C9D0`叉积实参顺序的汇编复核 |
| L6 | 源flags到`+0xB1`的映射表，只列单标志（528:89-97） | `war3/mdx/skin_palette.go:20-28`的`billboardKind`按8→0x10→0x20→0x40取最低位，注明对应原`sub_6F775D10` if/else链 | 一致 | 528未覆盖组合标志，没有矛盾 |
| L7 | 语料318个节点用LockZ（528:87、151） | V3统计：真实资源25个模型、87个节点（`NATIVE-EVIDENCE-REQUEST-R78-R90.md:11`） | 不适用 | 528取work15语料，口径未复核（528:161）；V3只计1.27客户端资源。不是冲突 |
| L8 | — | 天空走Legacy域，纯0x40节点会画成柱面（`docs/R85b-PASS-CENSUS-PLAN.md:74、128`） | 不适用 | R85b已记，现有天空样本不触发，不是新缺口 |

## 2. 最需处理的问题（按视觉影响排序）

### 2.1 渲染类

下面的“中”指手册结论成立时的影响；把握程度见各条“待确认”说明和§6。

1. **水面quad触发判据（中，待确认；建议新开“水面构建核对”）。** 496:241称`water_build_layer_mesh`在“四角cell都有水”时才建quad，级别A；但来源是work16的IDA注释“四角有水判据：cell+12 & 0x10”（docs/479:94-95），docs/479:125明说未逐行重验。V3按KKWE合同（`docs/R5-WATER-PLAN.md:190`）任一角湿（WaterFlag且水高减地高>0）就建完整四角quad（`render/water.go:279-291`，`war3/water/ground.go:64-65`）。若原生要求四角，V3会在岸线外沿多画一圈LUT[0]色的淡水边；水面影子的cell集合也沿“任一角湿”（`render/ground_image.go:116`）。改前需研究员逐行核`0x6F718A70`与`water_cell_has_water_at_type`，并确认原生是否另判深度。
2. **ubersplat BlendMode=1加性（中，待确认，有反向迹象；建议新开“overlay层状态取证”）。** overlay绑定只按层取常量：`gx_bind_layer_texture2(tex, T2[layer+6·bit9], T1[layer])`，层4为T2＝8、T1＝2，没有按记录的混合分支（496:383-384；527:39-64）。R84自己也记UBR“不读BlendMode”（`docs/R84-VISUAL-EVENTS-PLAN.md:13、31`）。V3静态与事件ubersplat都按行BlendMode=1画加性（`render/ground_image.go:361-364`；`sceneimport/ground_image_resources.go:277`；`sceneimport/event_resources.go:217、288`）。若原生层4只有一种状态，BlendMode=1的建筑贴花在V3里偏亮。`gx_bind_layer_texture2`参数语义在496:473仍列为未定，不能直接改。缺：层4状态8对应的D3D9混合；1.27 UberSplatData中BlendMode=1的行数。
3. **`terrain_draw_layer`三层地表（中，待确认；R85b已并入，补缺证）。** 手册称地面chunk纹理硬编码role 8/1/6/4、variant 3/3/3/1，与tileset无关；顶点z＝地高＋2.5；质量档决定画0—3层（496:19-21、142-161、165-197）。V3按W3E逐tile选地表纹理（`render/terrain.go:258-378`，`render/terrain_profile.go:10-15`），没有这三层，也没有+2.5。手册自己说role名不在DLL内（496:161、475-476）。R85b普查把group 0—2对到V3地表（`docs/R85b-PASS-CENSUS-PLAN.md:16、21`），但没说明手册的哪条路径对应V3哪部分。它可能是另一张叠层，也可能是同一地表的另一种描述。缺：运行时role 8/1/6/4句柄所指纹理（dump或截图）；`terrain_draw_layer`与`terrain_draw_layer_pass2`各自的调用者。
4. **水面不受局部灯（中低，缺失；建议新开“局部灯覆盖补齐”）。** 原生水面绘制`sub_6F737960`先调`GxLights_ApplyForTerrainChunk(chunk)`（496:263-271；docs/521:23-37）。V3 `render/assets/water.vert:19-24`只算Unit DNC，没有局部灯。`docs/R80-LOCAL-LIGHTS-PLAN.md:30`（P4）、`docs/R83-VISUAL-CHECK.md:58`（“属正常”）和已并入的R89c（`docs/R89c-VISUAL-PASS-PLAN.md:69`“水不受局部灯”）都按旧政策，需改。建议Lighting为真的水型按所在chunk取同组局部灯，与地表同格式。原生水面用哪组DNC未证（主表M39）。火盆、火把在湖边时可见。
5. **水面绘制位置与次序（中低，待确认；补进R85b缺证）。** 496:453（坑#1）称“水是每个chunk自带的网格，在base阶段画”。该说法源自docs/477（war3dll R173）的pass2/+0x80推断，已被war3dll R211（docs/513）和R213（527:390-397）推翻；war3dll R219只找到`sub_6F737960`，没找到调用者。R85b普查则把V3 `water*.go`对到group 7悬崖／装饰物排序队列（`docs/R85b-PASS-CENSUS-PLAN.md:23`，属推断）。V3把水放进24B队列、优先级−100（`render/water_frame.go:259`，`render/model_pages.go:418-423`，依据KKWE合同`docs/R5-WATER-PLAN.md:203`）。两边都没有证据，V3暂不改。缺：`sub_6F737960`的调用者与所在pass。
6. **崖坡局部灯上限4盏（低，有问题；建议并入“局部灯覆盖补齐”）。** `cliff_draw_all_layer_slots`对每个chunk调`GxLights_ApplyForTerrainChunk`，与地表同为最多8盏（496:34-41；527:270-279）。V3崖坡受32B push空间限制，只取同chunk前4盏（`render/local_light.go:28、163-173`；`render/assets/cliff.vert:21-31`）。同一chunk有效灯超过4盏时，崖坡少灯。建议把崖坡灯序移出push（如按chunk查表），上限与地表一致。
7. **固定影子档位（低中，待确认；证据到位后建议新开）。** `shadow_build_map`等级＝`min(32·(n+2),0xF0)`，0x00＝无阴影，7档0x40—0xF0（496:434-445；docs/509:41-49）。V3沿KKWE（`war3dll\work18_boundary_oracle\shadowgate3-contract.md:90-96`）：n＝0为0，n＝1为0x60，只写高3位，封顶0xE0（`render/shadow_bitmap.go:411-431`，`render/terrain_shade.go:114-118`）。两式同形，差在n＝0与封顶。投射手条件`0x2000000`置位且`0x1000000`清零（496:440）在V3无对应。缺：Game侧n的定义（投射者数还是数减1）与写回掩码。
8. 其余低影响项：chunk选灯采样点（M34）、水面ObjectLUT乘法（M18）、过深色（M16）、角点+12 bit3的Z＋20可能在Game里永不触发（M44）、步行单位浅水Z（M42）、SPL的“2.0”是尺寸乘2而非抬升（M43）。见主表。

### 2.2 编辑类

1. **非固定Z对象地形编辑后的Z（高，待确认；R95，等Q04）。** 528 §1.4（528:56-61）：Game的34个`Z_getSurface_maxTerrainWater`调用点里没有CDoodads，doodad／destructable的Z来自地图文件，运行时不按地形重算。这让R95直接决定游戏里的结果。KKWE读DOO时，flags&4==0的条目用地形高度覆盖Z（`docs/R90-KKWE-EDIT-SCOPE.md:79`，E16）。若KKWE另存时也写回覆盖后的Z，KKWE编辑过的图进游戏贴地；V3保留原Z（`docs/RENDER-BEHAVIOR.md:18`），地形改高后另存，这类树进游戏会悬空或埋地。建议把Q04前两问（视口是否跟随、不重开另存时doo里的Z）列为KKWE取证最高优先。注意528:162：这是负结果，未排除装饰物用其它Z取用函数，Game读DOO一侧仍需单独确认。528 §1.5第2—3条（528:68-69）是运行时推论，不直接回答R95。
2. **预放单位的Z（低，待确认；R94）。** 原生`unit_spawn_placeAtGroundZ`出生取max(地形,水面)（528:26-47）。因此war3mapUnits.doo里的Z对游戏中地面单位大概不起作用，主要影响KKWE里的显示。R94写单位时的默认Z仍按Q06取证。
3. **Q12线索（低，待确认；R100）。** Game的`shadow_build_map`存储在`CTerrain+0x238/+0x23C/+0x240/+0x244`（496:441）；R90记.shd值为0x00/0xFF、来源CTerrain+0x240（`docs/R90-KKWE-EDIT-SCOPE.md:99`）。地址重合，但档位编码（0x40—0xF0对0x00/0xFF）不一致。只能当线索，仍需KKWE取证。
4. Q13（谁写W3E水字0x4000）：两份文档都未涉及。

## 3. 主表

| # | 文档结论及出处 | V3现状（文件:行） | 判定 | 差异说明 | 建议改法 | 视觉影响 | 归属 |
|---|---|---|---|---|---|---|---|
| M1 | “layer”就是chunk；chunk 4×4 cell，cols＝((W−1)>>2)+1，W为cell数（496:14、32-46、63-64；527:270-285） | `render/terrain.go:17`（chunkTiles＝4）、`:134`（(Width−2)/4+1，Width为顶点数） | 一致 | 两式等价（cell数＝顶点数−1） | 不改 | 无 | — |
| M2 | 两套148B数组A/B与76B记录，不要合并（496:48-77；527:407-441） | V3用自己的GPU结构 | 不适用 | 原生内存布局，V3不复刻 | 不改 | 无 | — |
| M3 | `+0x970`初值0x7D91；bit2路径覆盖层默认关；bit15强制可见默认关（496:84-105；527:571-590） | V3不画路径覆盖层，没有全局门 | 一致 | 默认态相同 | 不改 | 无 | — |
| M4 | 质量档0/1/2/3→模式0/1/3/7→画0/1/2/3层（496:107-123；527:613-634、653-664） | V3地表没有“层数”概念，只有一条路径 | 待确认 | 取决于这三层是什么（见M8） | 随M8结论再定 | 中（若适用） | R85b缺证 |
| M5 | `+0x944`＝W3E加载中，悬崖只在加载完成后画（496:125-128） | V3在Prepared就绪后建崖 | 一致 | 时序相同 | 不改 | 无 | — |
| M6 | 23次`world_render_pass`＋2次flush（496:134） | R85b普查按21个passId排次序（`docs/R85b-PASS-CENSUS-PLAN.md:13-37`） | 待确认 | docs/462:22-25列出的序列只有21个passId，docs/462:29却写“共23次”；pass 16不在序列里（R85b普查:37） | 不改V3；请研究员复数 | 无 | 仅文档 |
| M7 | pass→group映射与组内容：g0＝悬崖＋层4，g1/2/3＝base＋层0，g6＝splat×5，g14＝ubersplat＋层4（496:136-138；docs/464:22-45；docs/476） | `render/frame.go:47-139`：地表→崖坡→ubersplat→splat→shade→receiver→type0影子；模型后画水面影子（:196-204） | 一致 | 调用序与V3次序吻合；group 5、passId 15内容未展开，R85b已列（普查:24、33，§5第7条） | 不改 | 无 | R85b缺证 |
| M8 | 地面chunk四纹理槽硬编码(8,3)(1,3)(6,3)(4,1)，与tileset无关；`dword_6FBED4E0[22][4]`＝22角色×4变体，惰性缓存（496:18-19、148-150；527:67-122） | V3按W3E palette与tile选地表纹理（`render/terrain.go:258-378`；`render/terrain_profile.go:10-15`，GroundKKWEEditorD3D8 profile） | 待确认 | 原生这层与tileset无关，V3按tile画，两者可能不是同一张图层；496:161自认role名不在DLL内 | 先取证再定是否为缺失叠层 | 中 | R85b缺证 |
| M9 | 顶点z＝`terrain_height_sample()+2.5`（496:153） | V3地表取点高，无偏移（`render/terrain.go:258-378`）；贴地图抬+1（`render/ground_image.go:50`） | 待确认 | 若+2.5属于V3所画的那层地表，V3低2.5，贴地图+1也会低于地表。更可能这层不是普通地表 | 同M8 | 低 | R85b缺证 |
| M10 | 地面UV“预烘焙，直接拷”（496:155；坑#2 496:454） | `render/terrain_profile.go:87-92`按`64>>quality`自算 | 一致 | work25 Game列：实际写UV的原片段是Game `72A763`，592对UV跨PE float32逐字节相同（`war3dll\work25_ground_uv\README-原指令控例与矩阵边界.md:9-20`）。“预烘焙”指构建期已算好，V3同式自算，结果相同 | 不改；坑#2对V3不适用 | 无 | — |
| M11 | 斜坡插值`base+(neighbor−base)×0.25`，额外quad在`chunk+0xE4`（496:156-158） | V3的ramp由崖坡模型画；`render/terrain.go`没有0.25插值 | 待确认 | 可能是原生ramp的另一种画法，也可能是V3没有的过渡quad | 同M8 | 低 | R85b缺证 |
| M12 | stage2/3门恒0，不必实现（496:227-231；527:719-730） | V3未实现 | 一致 | — | 不改 | 无 | — |
| M13 | `terrain_draw_layer_pass2`（76B记录、FVF2），“V3都要实现”（496:199-225） | V3没有明确对应 | 待确认 | 手册没说这条路径画什么；496:224的纹理行（`chunk+0x4C`按`dword_6FA585A0[layer+6*bit9]`）与§9 overlay绑定（496:383）同式，疑为转写混入 | 先取证内容，不按“都要实现”施工 | 未知 | R85b缺证 |
| M14 | 水面quad触发：四角cell都有水（496:241，标A；来源docs/479:94-95，docs/479:125说未重验） | 任一角湿就建完整quad（`render/water.go:279-291`；`war3/water/ground.go:64-65`；依据`docs/R5-WATER-PLAN.md:190`，KKWE） | 有问题（待确认） | 若原生要求四角，V3在岸线外沿多一圈淡水边 | 逐行核实后，按原生判据改quad触发；水面影子cell集合（`render/ground_image.go:116`）同步 | 中 | 建议新开“水面构建核对” |
| M15 | quad＝4顶点＋6索引；角点序、X/Y、Z＝heightCode−6144＋水型+0x108、UV＝(corner+idx%N)/N、索引{b,b+1,b+2,b+2,b+1,b+3}（496:242-249；坑#3 496:455） | `render/water.go:311-320`；`war3/water/ground.go:58` | 一致 | V3索引{0,2,1,2,3,1}是XZY反射下的同一对角线（`render/water.go:320`注释） | 不改 | 无 | — |
| M16 | 深度色：≤min取LUT[0]，≥max取专用过深色`+0x724`（496:251-259） | ≥max取lut[255]（`war3/water/depth.go:47-65`） | 待确认 | 专用色是否等于LUT[255]未证 | 查`+0x724`写入点后再定 | 低 | 建议新开“水面构建核对” |
| M17 | 绘制期每通道乘全局水色`+0x324`再/255，默认白（496:273-289；坑#12 496:464；527:522-547、556-567） | `render/water_color.go:11-13`；`sceneimport/water_resources.go:215、339-342`（W3I自定义水色→GlobalRGBA，缺省白） | 一致 | — | 不改 | 无 | — |
| M18 | ObjectLUT未在Game地形水面链里找到，可能KKWE独有（527:549-551） | V3在全局色后再乘ObjectLUT（`render/water_color.go:14-16`；边界格才非白） | 待确认 | 只影响地图边界格的水色 | 研究员确认后再决定是否去掉 | 低 | 建议新开“水面构建核对” |
| M19 | 水面绘制前调`GxLights_ApplyForTerrainChunk`（496:263-271；docs/521:23-37） | `render/assets/water.vert:19-24`只有Unit DNC，没有局部灯 | 缺失 | 见§2.1第4条 | Lighting为真的水型按chunk受同组局部灯；改`docs/R80-LOCAL-LIGHTS-PLAN.md:30`、`docs/R83-VISUAL-CHECK.md:58`与`docs/R89c-VISUAL-PASS-PLAN.md:69` | 中低 | 建议新开“局部灯覆盖补齐” |
| M20 | 坑#1：水是chunk自带网格，在base阶段画（496:453） | 24B队列，优先级−100（`render/water_frame.go:259`；`render/model_pages.go:418-423`） | 待确认 | 依据已被war3dll R211/R213推翻（docs/513；527:390-397）；R85b普查推断水在group 7（普查:23） | V3暂不改；请研究员找`sub_6F737960`调用者 | 中低 | R85b缺证 |
| M21 | 水型记录380B/项：+0x108 Z偏移、+0x10C格数N、+0x154水纹理（496:261；527:301-303、539） | V3取首个水类型（`render/ground_water.go:25`） | 一致 | 单图通常只有一种水型；手册没写多水型情形 | 不改 | 无 | — |
| M22 | 悬崖平移x减、y/z加（496 §7:298-303；坑#4 496:456） | `war3/cliff/merge.go:79-83` | 一致 | — | 不改 | 无 | — |
| M23 | 每节点一次draw，材质在draw内切（496:310-314；坑#5 496:457） | `render/cliff.go:201-234`按节点×材质分draw | 一致 | 只差draw数，画面相同 | 不改 | 无 | — |
| M24 | 崖坡每chunk调`GxLights_ApplyForTerrainChunk`，最多8盏（496:34-41；527:270-279） | 崖坡只取前4盏（`render/local_light.go:28、163-173`；`render/assets/cliff.vert:21-31`） | 有问题 | 同chunk有效灯超过4盏时崖坡少灯 | 崖坡灯序移出push（如按chunk查表），上限同地表 | 低 | 建议并入“局部灯覆盖补齐” |
| M25 | 岸浪判据`waterZ−terrainZ > +0x730`；mask{2,1,8,4}；16项放置表（496:322-345；坑#7 496:459） | `war3/water/shore.go:31-34、75-85` | 一致 | — | 不改 | 无 | — |
| M26 | 岸浪位置与旋转（496:348） | `war3/water/shore.go:94-96、106` | 一致 | 旋转常量按π×(1/180)运行时求，与原生烘焙常量最多差1 ulp，可忽略 | 不改 | 无 | — |
| M27 | 岸浪是模型实例，经`Model_SetEventCallback`注册事件，不存在chunk里（496:349-350；docs/513:63-69） | 岸浪作事件父（`app/event_runtime.go:105、184`；`docs/R84-VISUAL-EVENTS-PLAN.md:24` E2） | 一致 | 证实R84 E2的岸浪部分 | 不改；R84缺证2可去掉岸浪部分 | 无 | — |
| M28 | overlay门：bit0且rec[0]==layer且bit2；mode1只画无0x200，mode2只画有0x200；bit5/6无效（496:375-381；527:19-36） | `render/ground_image.go:341-349`；`render/frame.go:132-135、201-204` | 一致 | 门的语义与V3解读相同；mode是否即`sub_6F737620`的a4未逐行（R89缺证3） | 不改 | 无 | — |
| M29 | 纹理绑定两张表T2[layer+6·bit9]、T1[layer]，层4为8、T1恒2，没有按记录的混合分支（496:383-384；527:39-64） | BlendMode=1加性（`render/ground_image.go:361-364`；`sceneimport/ground_image_resources.go:277`；`sceneimport/event_resources.go:217、288`） | 有问题（待确认） | 见§2.1第2条；参数语义496:473未定 | 先取证层4状态与BlendMode=1行数；原生若只有一种状态，统一按它画 | 中 | 建议新开“overlay层状态取证” |
| M30 | T2两半相同，bit9不改变层状态（496:384；527:57-62） | 水面影子与陆上影子同一alpha管线（`docs/R89-GROUND-IMAGE-PLAN.md:52` P6） | 一致 | 只到状态id层面；9/13/8各自的D3D9状态未证 | 不改 | 无 | — |
| M31 | overlay网格`gridW＝2−(int)(scaleX×−0.0078125)`，每单元128（496:373） | `render/ground_image.go:84-91`（nx＝2+int(Size/128)） | 一致 | 正尺寸下两式等价 | 不改 | 无 | — |
| M32 | 默认顶点色白`dword_6FB6A508`；只有层0加`ReplaceableTextures\Shadows\`前缀（496:365、385） | `render/ground_image.go:148`（白）；`docs/R78-OBJECT-SHADOW-PLAN.md:11、19`（前缀） | 一致 | WaterAlpha顶点alpha是V3政策，见§5 | 不改 | 无 | — |
| M33 | 路径覆盖层门`+0x970` bit2默认关；位→纹理索引表与20项role表（496:389-401） | V3不画（`docs/RENDER-BEHAVIOR.md:387`） | 不适用 | 游戏默认不显示；两张表可作日后KKWE pathing显示的参考 | 不改 | 无 | 日后KKWE编辑 |
| M34 | chunk世界坐标：X＝A[+0x38]＋原点X，Y＝A[+0x3C]＋原点Y，Z＝(A[+0x40]＋A[+0x44])×0.5（496:427-432；527:146-159） | 取chunk盒心（`render/local_light.go:128-147`） | 待确认 | A[+0x38/+0x3C]是`terrain_chunk_init_rec`按cell位拼的世界XY（527:223），可能是chunk角点而不是中心，相差约256单位；只在超过8盏竞争时影响选灯 | 确认+0x38取哪个cell角后再定采样点 | 低 | 建议并入“局部灯覆盖补齐” |
| M35 | 每chunk最多8盏；1024格、8191桶、偏置512；全局灯数0直接返回（496:405-425；527:125-143） | `render/local_light.go:11、45、59-107`（8减Terrain方向灯；注释说明不复刻1024/8191缓存） | 一致 | 不复刻缓存，超过8盏竞争时边缘取舍不同，R80 P3已记。R89c在Dalaran穹顶夜里看到按chunk对齐的青色方块（`docs/R89c-VISUAL-PASS-PLAN.md:87-90`）；按手册常量，原生若有同类方块，边界应在1024格（偏置512）上，不在V3的512单位chunk边上 | 不改；等R89c缺证第2条 | 低中（夜间多灯图） | R89c缺证 |
| M36 | 阴影图每32单位1字节，`min(32(n+2),0xF0)`共7档；投射手`0x2000000`置位且`0x1000000`清零；保留上一帧（496:434-445；527:193-209） | `render/shadow_bitmap.go:411-431`、`render/terrain_shade.go:114-118`（沿KKWE：n＝0为0，n＝1为0x60，封顶0xE0） | 待确认 | 见§2.1第7条 | 确认Game侧n的定义与写回掩码后按Game式统一 | 低中 | 证据到位后建议新开 |
| M37 | ALPHAREF＝`dword_6FB66618[mode]`＝{255,192,4,4,4,4,32,0}（496:25；坑#10 496:462；527:471；docs/518） | `render/model_pages.go:488-495`、`render/water_material.go:98-104`（0→256即不测试，1→192，其余4）；`render/assets/terrain.frag:12-13`（GEQUAL） | 一致 | mode 6/7在V3不可达。docs/309:71、121把ALPHAFUNC 7标为GREATER，D3DCMP 7实为GREATEREQUAL，V3的GEQUAL是对的 | 不改 | 无 | — |
| M38 | shade混合是mode2 SRCALPHA/INVSRCALPHA，不是乘法（527:470、475；KKWE侧） | `render/assets/shade.frag:11-14` | 一致 | — | 不改 | 无 | — |
| M39 | TerrainLights与UnitLights两套独立（527:472；KKWE侧） | 地表用Terrain DNC；模型与水面用Unit DNC（`render/assets/frame.glsl:16-26`；`render/assets/water.vert:20-23`） | 待确认 | 原生水面用哪组未证；R85b另推断`this[206]`更像地形DNC（`docs/R85b-PASS-CENSUS-PLAN.md:129`，B级） | 随M19一并取证 | 低 | 建议并入“局部灯覆盖补齐” |
| M40 | 引用纪律：work18/20/22/24/34属KKWE侧，不能当war3真值；work25只用Game列（496:483-494；527:480-519） | V3地表profile、shade LUT、R5水面合同出自KKWE（`docs/R5-WATER-PLAN.md:15`；`sceneimport/resources.go:363-401`）；`docs/RESEARCH-BASELINE-2026-10-22.md:41`已标目标域 | 需随结论更新 | 目标是war3 1.27画面；Game结论不同处（M14、M18、M19、M36）应以Game为准 | 在R5、R80、R83等计划里给这些条目加“KKWE侧，Game结论不同”的标注 | 无（文档） | 仅文档 |
| M41 | doodad／destructable的Z来自地图文件，运行时不重算（528:56-61；负结果，528:162） | 预览保DOO原作者Z（`docs/RENDER-BEHAVIOR.md:18`） | 一致 | 编辑侧影响见§2.2第1条 | 预览不改 | 无 | R95 |
| M42 | 单位出生贴地取max(地形,水面)（528:26-47） | 步行／马匹只取地形；fly/hover/float/amph取湿角水皮与地形较大者（`sceneimport/unit_item_resources.go:598-633`） | 待确认 | 浅水里的步行单位V3可能比原生低；528只讲出生，没分移动类型 | 原生按移动类型的处理确认后再定 | 低 | R94 |
| M43 | SPL的“2.0”是尺寸乘2，不是+2.0抬升（docs/462:35-53） | `render/ground_splat.go:21-22、63`：四角＋2·row2，SPL抬+2 | 待确认 | 若row2是单位法向，＋2·row2就是抬2单位，与462“没有加法”矛盾；R84:12按7646D0四角式 | 研究员核7646D0里row2是否单位向量 | 低 | R84缺证 |
| M44 | 分配时每cell四个角标志`&0xD6`，清bit0/3/5（527:232；docs/510:56-62） | V3把`Words[3]&0x08`当special覆盖位，贴地图Z＋20（`render/ground_image.go:52-55、133-141`；`docs/R89b-LIGHT-COVERAGE-PLAN.md:94`） | 待确认 | 分配时清bit3只说明初值为0；后续有没有写者（R89b缺证2问的5F2DF0）决定Z＋20在游戏里是否生效。&0xD6的操作宽度也没写明 | 补查Game侧bit3写者后再定 | 低 | R89b缺证 |
| M45 | 坑#6/#8/#9/#11：overlay销毁先减纹理引用、layer即chunk、两套148B不合并、bit1是“绘制启用”（496:458、460-461、463） | V3自有资源生命周期与结构 | 不适用 | 原生内部约定 | 不改 | 无 | — |

## 4. 缺证对照表（`docs/NATIVE-EVIDENCE-REQUEST-R78-R90.md`中已能回答或部分回答的条目）

| 条目 | 答案 | 出处 | 把握与缺口 |
|---|---|---|---|
| P1／C1（LockZ运行时） | 未答。528只复述静态NaN，没有`6F77EA10`返回后的栈顶48字节，也没有截图 | 528:130-142、157 | 判定规则（请求:41-44）仍有效 |
| P3／C9／Q04第3问（Game读DOO是否按flags&4覆盖Z） | 部分。Game不按地形重算doodad／destructable的Z，Z来自地图文件 | 528:56-61、162 | 负结果，未排除其它Z取用函数；KKWE侧两问未答 |
| C6（崖坡、ramp、贴地图是否受局部灯） | 部分。崖坡与水面绘制都按chunk调`GxLights_ApplyForTerrainChunk`，最多8盏。崖坡证实，但上限是8不是V3的4；水面与R80 P4相反。ramp由崖坡模型画，应同崖坡（推论） | 496:34-41、263-271；527:270-279；docs/521:23-37 | Game侧A级；贴地图（overlay §9）是否设灯手册未写；KKWE侧未答 |
| R78第1条（建筑影子） | 线索。Game有共享地形阴影图：每32单位1字节、7档、投射手`0x2000000`置位且`0x1000000`清零 | 496:434-445 | 建筑影子是否写入这张图未证 |
| R78第2条／R84第6条（ubersplat创建链；type4与splat先后） | 部分。层4在g0与g14画，绑定T2[4]＝8、T1＝2，只按层；调用序pass19（g14）在pass9（g6 splat）之前，与V3次序一致 | 496:136-138、383-384；docs/462:22-25；docs/464:33、43 | Scale、Z偏移、颜色、pause／decay未答；经队列的GPU实际次序、混合与过滤未答 |
| R78第3条／R89第5条（层8/9/13与type0 above层的D3D9状态） | 部分。只有状态id：层0/1＝9，层2/3/5＝13，层4＝8；bit9两半相同，above层与陆上type0同id | 496:383-384；527:57-62 | 实际D3D9状态未答；`gx_bind_layer_texture2`参数语义未定（496:473） |
| R80第2条（DNC与LITE是否同堆、ambient是否占槽） | 部分。`GxLights_ApplyToDevice`取min(8,全局灯数)，全局灯数为0直接返回 | 496:416-423；527:137-139 | 与“共享池”相容；排序与ambient占槽未答 |
| R80第3条（cliff、shade、image层是否开光照、是否沿用chunk灯） | Game侧部分：崖坡与水面绘制前都按chunk设灯 | 496:34-41、267 | 原问针对KKWE（0x5806F0等），未答；shade与image层未答 |
| R84第2条（隐藏单位是否执行callback；岸浪是否注册） | 部分。岸浪是模型实例，创建时调`Model_SetEventCallback` | 496:349；docs/513:63-69 | 隐藏单位部分未答 |
| R84第5条（splat贴地网格与Z偏移） | 线索。docs/462称`7646D0`里的2.0都是乘法（尺寸×2），没有+2.0抬升 | docs/462:35-53 | 与V3四角式＋2·row2的关系待确认（M43） |
| R89第2条（`sub_6F73C770`／`sub_6F73CBE0`） | 部分。两个setter分别置／清bit9、bit10，都置dirty(0x8) | docs/464:52-70 | `6F64C1E0`调用时的this与实参未答 |
| R89第3条（a4与0x200；水的passId） | 部分。overlay门mode1只画无0x200、mode2只画有0x200，与V3解读一致；pass9＝g6 splat，n1表把passId9写成“网格/路径overlay组6”是旧标签（`docs/R89-GROUND-IMAGE-PLAN.md:18`） | 527:19-36；496:136；docs/464:33 | a4即mode未逐行；水的passId未答，坑#1“base阶段”的依据已被推翻（M20） |
| R89第8条／R89b第2条（角点+12 bit3） | 部分。分配时角标志`&0xD6`清bit0/3/5 | 527:232；docs/510:56-62 | 只说明初值；5F2DF0之外的写者与语义未答 |
| R89c第2条（选灯键；穹顶方块按512还是1024对齐） | 部分。`GxLights_ApplyToDevice`按格宽1024世界单位、偏置512、8191桶取灯：格号＝floor((x+512)/1024)，格界在x＝1024k−512。原生若出现缓存方块，应按这套1024格对齐，不是512单位的chunk | 496:416-425；527:137-139 | 缓存是否首查询即定、x是否已含地图原点偏置未证；rec+0x1C是否KLBI未答 |
| R85b第3条（passId 0立即画还是排到flush #1） | 部分。调用序中pass0在pass1之前，也在第一次flush之前 | docs/462:22 | 立即画还是入队未答 |
| Q12（“计算阴影”前后.shd diff） | 线索。Game阴影图存储`CTerrain+0x240`与R90记的.shd来源地址重合 | 496:441；`docs/R90-KKWE-EDIT-SCOPE.md:99` | 档位编码不一致（0x40—0xF0对0x00/0xFF）；KKWE侧未答 |

未答（496、527、528都没有涉及）：P2、P4、P5；C2、C3、C4、C5、C8、C10、C11、C12；R89c第1、3、4条；R78第4—5条；R79全部；R80第1、4条；R81／R81b全部；R82／R85全部；R84第1、3、4、7条；R88；R89第1、4、6、7条；R89b第1、3、4条（第4条：`terrain_draw_layer`绑定的第2参“2”语义未定，不能据此推地表是MODULATE还是MODULATE2X）；R85b第1、2、4、5、6、7、8条（第7条手册只给group 5门位bit10/11与pass15→`sub_6F367980`，496:97、docs/464:39）；R79b全部；原机截图对照；Q01—Q03、Q05—Q11、Q13—Q15。

## 5. “V3政策，待原生证”核对表

结果分：证实／部分证实／推翻／反向迹象（待确认）／未覆盖／不适用。计划文档条目与代码注释按主题合并，出处列全。

| # | V3政策（出处） | 结果 | 依据 |
|---|---|---|---|
| V1 | 崖坡／ramp随所在地表chunk受同组局部灯，取同chunk前4盏（`render/local_light.go:163`；`docs/R83-VISUAL-CHECK.md:79`；`docs/R80-LOCAL-LIGHTS-PLAN.md:30`后半） | 证实按chunk受灯；“前4盏”与原生8盏不符（M24）；贴地图部分未覆盖 | 496:34-41；527:270-279 |
| V2 | 水面不受局部灯（`docs/R80-LOCAL-LIGHTS-PLAN.md:30` P4；`docs/R83-VISUAL-CHECK.md:58`） | 推翻 | 496:263-271；docs/521:23-37 |
| V3 | 选灯按接收者自身点，不复刻1024/8191缓存（R80 P3 `:29`；`render/local_light.go:59-60`） | 前提证实（常量相同），V3偏离属已记；采样点待确认（M34）；R89c问的512／1024对齐见§4 | 496:405-432 |
| V4 | 每接收者8槽先扣DNC方向灯（R80 P2 `:28`） | 部分证实：min(8,全局灯数)相容 | 496:420 |
| V5 | LITE gate(+4)来源与Type分派、Omni衰减、非有限灯、纯灯源（R80 P1、P5—P8 `:27、31-34`；`war3/mdx/local_light.go:86`；R89c起普通模型LITE不论Type一律点光，见C12 请求:59） | 未覆盖 | — |
| V6 | ubersplat BlendMode=1加性，其余alpha（`docs/R78-OBJECT-SHADOW-PLAN.md:26`；`sceneimport/ground_image_resources.go:277`；`sceneimport/event_resources.go:217、288`；`docs/R84-VISUAL-EVENTS-PLAN.md:30-31` E8/E9） | 反向迹象（待确认）：overlay绑定只按层取常量；R84:13另记UBR不读BlendMode。SPL的BlendMode未覆盖 | 496:383-384 |
| V7 | ubersplat只建筑画、Scale半边长、静态取Middle、不做出生／暂停／衰减、抬+1（R78 `:26`） | 部分证实：层4在g0/g14画；其余未覆盖 | 496:138 |
| V8 | 建筑影子按固定bshd解码、32单位texel（R78 `:25`；`sceneimport/ground_image_resources.go:26`） | 线索：Game共享阴影图同为每32单位1字节；建筑影子是否写入未证 | 496:438 |
| V9 | HP0单位不留影子／ubersplat（R78 `:27`；`sceneimport/ground_image_resources.go:144`） | 未覆盖 | — |
| V10 | 次序：地表→荒芜→崖坡→ubersplat→固定shade→receiver→type0影子→模型／水（R78 `:30`；R84 E11 `:33`；`render/ground_image.go:19`） | 部分证实：ubersplat（pass19）先于splat（pass9），陆上type0（pass3）在模型组之前；shade与receiver在原生帧里的位置手册未写；GPU实际次序经队列未证 | docs/462:22-25；496:136-138 |
| V11 | 水面第二张影子与水上splat画在模型批之后（R89 P5、P8 `:51、54`；`render/frame.go:201`；`render/ground_splat.go:297`；`render/types.go:327`） | 部分证实：mode2只画0x200记录，pass4在第二次flush之后；水上splat与原生水面是否写深度未覆盖 | 527:26-29；docs/462:25 |
| V12 | 水面影子与陆上影子同一alpha管线（R89 P6 `:52`） | 部分证实：状态id相同；D3D9状态未证 | 496:384 |
| V13 | 水皮与alpha只取首个水类型（R89 P4 `:50`；`render/ground_water.go:25`） | 部分证实：原生水型记录按类型分开；按tileset另取未覆盖 | 496:261 |
| V14 | WaterAlpha顶点alpha取该角水面alpha，cell集合沿“任一角湿”（R89 P2 `:48`；`render/ground_image.go:36、116`） | 未覆盖；cell集合可能受M14影响 | — |
| V15 | AboveWater与WaterAlpha同置；无水系统时不建（R89 P1、P3 `:47、49`） | 未覆盖 | — |
| V16 | 事件水位与footprints取最近格点，越界按允许（R89 P7 `:53`；`app/event_ground.go:17、34、62`） | 未覆盖 | — |
| V17 | 水上splat单张平面、只在出生时判一次、取别名行参数（R89 P8—P10 `:54-56`） | 未覆盖 | — |
| V18 | 角点+12 bit3↔`Words[3]&8`，Z＋20（`docs/R89b-LIGHT-COVERAGE-PLAN.md:94`；`render/ground_image.go:54`） | 反向迹象（待确认）：分配时清bit3；Game侧后续写者未证（M44） | 527:232 |
| V19 | 地表pass颜色混合按MODULATE×1（`docs/R89b-LIGHT-COVERAGE-PLAN.md:53`） | 未覆盖：绑定第2参“2”语义未定 | 496:473 |
| V20 | DNC方向只取节点矩阵线性部分（R89b；C11） | 未覆盖 | — |
| V21 | 岸浪纳入可视事件（R84 E2 `:24`） | 证实 | 496:349；docs/513:63-69 |
| V22 | 事件上限、每键每帧至多一次、父隐藏不触发、事件位置与朝向、SPL格序（R84 E3、E5、E6、E8、E10 `:25-32`；`app/event_runtime.go:13、302、520`；`render/ground_splat.go:14`；`war3/mdx/events.go:235`） | 未覆盖 | — |
| V23 | SPN子模型EVTS展开一层、播一次退休、接GEOS／PRE2（`docs/R79b-SUBMODEL-PLAN.md:35`；C10；`app/event_runtime.go:204、238`；`sceneimport/event_resources.go:21、83、150`） | 未覆盖 | — |
| V24 | PREM出生角展开、缺轨取静态值、池上限、只接.mdl/.mdx（`docs/R79-PREM-PLAN.md:22-37`；`war3/mdx/prem.go:194、275`；`app/prem_runtime.go:14`；`sceneimport/prem_resources.go:20`） | 未覆盖 | — |
| V25 | 加载容错：1×1白替代、NRMS重建、PRE2停用、umdl为空不回落（R81／R81b；`sceneimport/texture_substitute.go:17、64`；`sceneimport/classic_resources.go:573、582、718`；`war3/mdx/classic_definition_types.go:55`；`sceneimport/pre2_resources.go:18`；`war3/mdx/pre2_definition.go:226`；`sceneimport/unit_item_resources.go:408`） | 未覆盖 | — |
| V26 | 预置死亡：Life0无Death不画；HP0无Death画默认动作（R82；`docs/R85-RENDER-POLISH-PLAN.md:59-61`；`sceneimport/dead_appearance.go:12`；C8） | 未覆盖 | — |
| V27 | R88实例原点（77DA20）；R88b SPN RIBB迟一帧 | 未覆盖 | — |
| V28 | LockZ柱面候选（R88b §1；r88c 123c947） | 未证实：528仍是静态NaN；r88c基与528所说的Billboarded基不同（L3） | 528:130-150 |
| V29 | 天空：取首个SetSkyModel字面量、中心取Eye、按DNC取帧、只受自身LITE（`docs/R85b-PASS-CENSUS-PLAN.md:68-75`；`render/sky.go:20、129`；`sceneimport/sky_resources.go:19、103、132`） | 未覆盖 | — |
| V30 | R87空闲不推进tick（`docs/R87-IDLE-MAINTENANCE-PLAN.md:25`） | 不适用（维护／性能） | — |
| V31 | R90编辑政策（Undo粒度、整包、目录等） | 不适用（编辑域，手册不涉及） | — |
| V32 | R95非固定Z保原Z（`docs/R90-KKWE-EDIT-SCOPE.md:161、196`；请求:126） | Game侧部分回答：Z来自地图文件，运行时不重算；KKWE侧未答 | 528:56-61、162 |

## 6. 待确认汇总（缺什么、怎么取）

| 项 | 缺的证据 | 建议方法 |
|---|---|---|
| 水面quad触发（M14） | `0x6F718A70`与`water_cell_has_water_at_type`逐行；是否另判深度 | IDA（I） |
| 水面绘制位置（M20） | `sub_6F737960`的调用者与所在pass | IDA交叉引用 |
| 水面局部灯与DNC组（M19、M39） | 水面DIP时启用的灯和D3DRS_AMBIENT；用哪组DNC | Frida（F）或原机截图（A） |
| ubersplat混合（M29、V6） | 层4状态8的D3D9混合；1.27 UberSplatData中BlendMode=1的行数 | IDA追`gx_bind_layer_texture2`；客户端只读统计 |
| `terrain_draw_layer`三层（M4、M8、M9、M11、M13） | 运行时role 8/1/6/4句柄所指纹理；`terrain_draw_layer`与`_pass2`的调用者 | Frida dump纹理＋IDA交叉引用 |
| 固定影子档位（M36） | Game侧n的定义与写回掩码 | IDA逐行`0x6F7249C0` |
| chunk选灯采样点（M34） | A[+0x38]取的是哪个cell角 | IDA逐行`terrain_chunk_init_rec` |
| ObjectLUT（M18） | 对象水面路径里是否乘ObjectLUT | IDA |
| 过深色（M16） | `CTerrain+0x724`的写入点与值 | IDA |
| 角点bit3（M44、V18） | 5F2DF0之外的写者；`&0xD6`的操作宽度 | IDA |
| 步行单位浅水Z（M42） | 原生按移动类型的出生与站立Z | IDA＋原机截图 |
| SPL“2.0”（M43） | `7646D0`里row2是否单位向量 | IDA逐行 |
| LockZ（L4、L5） | docs/260参考方向的z分量来源；`sub_6F77C9D0`叉积实参顺序 | IDA逐行 |
| 非固定Z（§2.2第1条） | Q04第1—2问；Game读DOO是否用其它Z取用函数 | KKWE实操另存diff（A）＋IDA |
| pass计数（M6） | 23次与21个passId的差 | IDA复数`sub_6F3681C0` |

## 7. 手册与更正历史中的自相矛盾或过时处（供研究员订正；V3不据此施工）

1. 坑#1（496:453）“水在base阶段画”：依据docs/477（war3dll R173）已被war3dll R211（docs/513）与R213（527:390-397）推翻；war3dll R219（docs/521）只找到绘制函数，没找到调用者。正文未删。
2. 527:299（war3dll R209字段汇总）仍写“`+0x80` 岸浪数”，与war3dll R211（docs/513：+0x80/+0x84不是岸浪）和R213（527:394：stage3纹理）矛盾。496:52正文已不列该字段。
3. 496:224（§5.3）pass2的纹理行与§9 overlay绑定（496:383）同式，疑为转写混入。
4. 496:214“V3都要实现”没说两条路径各画什么，不能照做。
5. 496:134“23次`world_render_pass`”与docs/462:22-25所列21个passId不符；docs/462:29自身也写23。
6. docs/309:71、121把ALPHAFUNC 7标为GREATER；D3DCMP 7是GREATEREQUAL。
7. 496:241水面触发标A级，来源却是work16注释，docs/479:125说未逐行重验，级别偏高。
8. 528:111-128“Billboarded保留Z轴”与528:116-120伪码不完全吻合（L4）；528:150“正好就是V3现有做法”与MAIN不符（L3）。
9. 496 §13未定项（496:468-479）中与V3相关的：`gx_bind_layer_texture2`第2参语义（关系M29、V19）；`sub_6F73D9D0`唯一调用者，即谁改全局水色（关系M17）；水面`gx_DrawIndexed13`传a5=0/a7=4的模式（关系M20）。

## 8. 来源、范围与方法

- 主文档：496（war3dll R226重写版，正文已并入war3dll R196—R225的更正，496:4-5）；527（更正历史，与496正文冲突时以527更正块为准）；528。work37 docs中编号527之后只有528，没有其它更正手册的文档（目录核对）；`docs/00-结论摘要.md`末条为war3dll R228。
- 跟读：docs/309、462、464、476、477、479、484、489、500、502、506、507、509、510、513、518、521；`E:\_Project\war3\war3dll\work18_boundary_oracle\shadowgate3-contract.md`；`E:\_Project\war3\war3dll\work25_ground_uv\README-原指令控例与矩阵边界.md`。docs/260、261、195与n1表只经528、R85b、R89转述，未直接读。
- V3文档：NATIVE-EVIDENCE-REQUEST-R78-R90、CONSTRUCTION-PLAN、R5、R51、RENDER-BEHAVIOR、RESEARCH-BASELINE，以及R78、R79、R79b、R80、R82、R83、R84、R85、R85b、R87、R88、R88b、R89、R89b、R90计划。R81／R81b、R86／R86b、R87b、R87c只经NATIVE-EVIDENCE-REQUEST摘要核对。代码中的“V3政策”注释用`git grep -n "V3政策" -- internal`全量列出后归入§5。codex/r88c-lockz只用`git show 123c947`读。只核MAIN，未核worktree内容。
- HEAD：开始时4ad1692，核对期间MAIN新增e670bb9、92a913c（R85b并入）、47d3cea、1fbea23、20227ca（R89c并入）、2a9e6d7、6a6e886（R86c并入）、f19e0ce。三轮改动涉及的frame.go、types.go、ground_image.go、ground_splat.go、mdx/local_light.go以及NATIVE-EVIDENCE-REQUEST（新增C12与R89c行）、R80、CONSTRUCTION-PLAN已按f19e0ce复核，本报告行号以f19e0ce为准；结论没有因这三轮改变，只是R89c新增内容已并入报告（M35、§4、V5）。R85b、R89c、R86c都已并入，不再算进行中；施工表（`docs/CONSTRUCTION-PLAN.md:9、13`）记进行中的是R86d、R85c与本次核对。核对中途见过一次CONSTRUCTION-PLAN.md的未提交改动，那是他人正在写、随后作为f19e0ce提交的内容，本次核对没有动它。
- R89c计划（`docs/R89c-VISUAL-PASS-PLAN.md`）只读了与本报告相关的部分（:10、69、87-90、181）。R86c计划（`docs/R86c-CAPTURE-PACK-PLAN.md`）未读，只按提交文件列表确认它改了`render/ground_splat.go`等文件，并复核了所引行号。
- 方法：只读静态阅读。没有编译、测试、启动产品；没有改受跟踪文件、worktree、war3dll、config.json或原地图；git只用log、show、grep、diff、check-ignore，另跑过几次`git status --short`查看工作区（git可能顺带刷新index的stat缓存，不改内容）。唯一写入是本文件及其目录（`tmp/`被`.gitignore:2`忽略）。
- 已有裁决不作为新缺口：LockZ（请求:128）、单位／物品只放置（请求:125）、非固定Z等Q04（请求:126）、显示项可调（请求:127）。
