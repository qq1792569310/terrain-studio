# 原机证据需求汇总：R78—R90（0.17.52批）

2026-11-01根汇总。R78—R90的缺证请求、冲突、V3已知缺口与用户裁决原先分散在各轮计划里，本页只做索引，每条的完整上下文以所链原文为准，不另立新结论。§1—§4需要原机或KKWE取证；§5是V3自身的产品问题，不需要取证；§6记用户裁决与待用户定的项。当前轮次与进度见[施工表](CONSTRUCTION-PLAN.md)“当前状态”。

标记：“V3政策，待原生证”指缺证时V3按“视觉大差不差”先定的做法，原机结果若相反再按原生改。方法代号沿[R90 §6](R90-KKWE-EDIT-SCOPE.md)：A＝在KKWE里对冻结小图实际操作后另存并逐成员diff，或原机截图；F＝按[work50 Frida取证计划](../../../war3dll/work50_kkwe_launch_modes/docs/01-Frida取证计划.md)在所列VA下hook；I＝IDA静态反编译所列VA。

## 0. 2026-11-01回传：IDA静态batch01—09

研究员按本页§1—§3交回Game.dll 1.27.0.52240的IDA静态取证（方法I，未运行war3），原件在`tmp/r78-r90-user-native-evidence/`（INDEX与batch01—09）；work37另有docs/529（撤回528“Billboarded才是柱面”）及535—539。下表只记结论与V3处置，逐条依据以原件为准；§1—§3原条目保留，与本表冲突处以本表为准。§3手册核对第8条（SPL `7646D0`不在Game.dll地址空间）与C4属KKWE侧，本次未答。

| 条目 | 回传结论 | V3处置 |
|---|---|---|
| P1／C1 LockZ | `6F77EA10`算术不出NaN：docs/261漏读了`mulss`前`movaps`保存的副本（Hex-Rays塌缩），源向量实为(−vx,+vy,0)，水平长h≠0时得绕Z的单位正交基，第三列(0,0,1)，严格柱面。但输入`ctx+0x4C`的写点都在`sub_6F77BE30`内，该函数全镜像零引用，静态不可达；若确无注册，输入恒0、h＝0、NaN不画 | 用户2026-11-01改判先合并：R88c柱面公告板已并入（a0b7a78），朝向待P1校正。原机在`0x6F77EA10`入口读`[ecx]..[ecx+8]`：非零则按实测定柱面基的朝向，全零则退回不画。R88d核对：r88c只在“M的三行即三轴且原生v＝相机方向”时与batch01 §1.2全同，v取反差180°，按列取轴则左右镜像，P1须同帧记相机eye／target与返回后栈顶48字节。另：Billboarded（`0x6F77E5A0`）读同一`ctx+0x4C`，若该槽恒为0，Billboarded也应NaN不画，与Billboarded部件常见可见不符，说明该槽运行期很可能有静态没扫到的写者；P1请在`0x6F77E5A0`读一个Billboarded节点作对照，研究员补扫`movss`以外的写法 |
| P5／C2、C3 | 三条路径（`CWeatherEmitter_ctor`、`sub_6F13E0F0`、`sub_6F77ECE0`）都做度→弧度；`[ebp-0x28]`就是lati/long散布向量，bit9（0x200）置位时不乘`+0x198`姿态矩阵；docs/387、388错。另：`sub_6F13E0F0`在源flags 0x20000未置位时经度取2π | V3现状正确；π/180、2π经度与PRE2 bit9已有测试，R88d补天气bit9不乘姿态矩阵的测试 |
| C13 | 水面draw前调`GxLights_ApplyForTerrainChunk` | R89d已按此改；`D3DRS_AMBIENT`仍缺 |
| C14／R78第3条 | `gx_bind_layer_texture2`内无按记录的混合分支，`Gx_SetLayerParam`第2参恒白；层8/9/13到D3D9状态的映射在运行期设备虚表后，静态不可达 | ubersplat BlendMode仍按V3政策，待原机抓状态 |
| C15 | `water_build_layer_mesh`判据是四角任一满足`+12` bit4且水深过阈值就建完整quad；496:241错 | V3现状正确，撤回“多一圈淡水边”的预案 |
| 手册核对1 | `terrain_draw_layer`（FVF3）唯一调用者`terrain_draw_all_layers`；`terrain_draw_layer_pass2`（FVF2）在`sub_6F737620`（terrain base包装）内 | role 8/1/6/4所指纹理仍需原机 |
| 手册核对2 | 水面不是独立pass：是`sub_6F737620`内的一个块，`CTerrain+0x970` bit4门控，外层水型倒序、内层chunk（batch02更正batch01）；坑#1“水在base阶段画”成立 | R89g核对：`0x6F737900`实为独立函数，`sub_6F737960`当场就画、不进排序队列，调用者未找到；证据不够，V3顺序不改。请研究员确认该函数的调用者与水面是否写深度 |
| 手册核对3 | batch01：`shadow_build_map`见`shl 5`、`cmp 0F0h`与`and 0FEh`，研究员推“7档、封顶0xF0”。batch05：增量stamp `sub_6F713920`算`min(32·(n+2),0xF0)`后按`v27^(v27^old)&0x1F`只并入bit5—7，n为投射计数，n＝1得0x60、封顶实为0xE0，与V3一致 | 两批推断不一致，V3不改；请研究员核`shadow_build_map`写回与读侧实际取哪几位 |
| 手册核对4 | `terrain_chunk_init_rec`的A[+0x38/+0x3C]取chunk覆盖区域的起始角点，不是盒心（最多差约256） | R89g已改（af3a9af）：选灯采样点取chunk起始角点XY、Z取盒高中值，地表、荒芜、shade、崖坡、水面与贴地图共用 |
| 手册核对5 | Game水面颜色只有两段：构建期深度LUT（`CTerrain+0x328`）与绘制期全局水色（`+0x324`），没有ObjectLUT，ObjectLUT属KKWE；过深色`+0x724`与`+0x728`／`+0x72C`是`sub_6F706CB0`读档写入的字段，代码不约束其等于LUT[255] | R89g已去ObjectLUT（af3a9af；KKWE阶段如需再按KKWE加回）。过深色：`+0x724`＝`0x328＋255×4`，正是LUT[255]的存储位，V3取LUT[255]与原生同址同义，batch03把同一块存储当成了独立字段；LUT的写入者与`+0x720`为何用另一种读原语待证 |
| 手册核对6 | 角点`+12`：分配时`&0xD6`清bit3；全镜像无`or`置位，地形簇内无按位测试（只查了or／and／test形式） | R89g已去（af3a9af）：special覆盖角点Z＋20及只为它服务的覆盖置脏；点记录里special覆盖位的维护留给KKWE编辑阶段 |
| 手册核对7 | `agent_applyZ_alongPath`取`Z_getSurface_maxTerrainWater` | R88d已改（78dedfb）：除地上物品外所有单位取max(地形,水面)，建筑与未知移动类型同改（V3政策）；水面仍取所在格湿角最高静水面，`Z_getSurface_maxTerrainWater`逐点算式与第三参待原生证 |
| 手册核对9 | 参考方向是eval ctx `+0x4C`的vec3；`sub_6F77C9D0`为a5＝cross(a1,a4)，a4＝(−dy,dx,0)归一，a1含dz且不归一，Billboarded随俯仰倾斜 | R88d核对：MAIN flags&8分支与`sub_6F77C9D0`同构，不改 |
| 手册核对10 | `world_render_pass`共21次（缺16）＋2次`rq_flush_all`，顺序0,1,13,19,9,2,3,8,17,14,5,10,12,11,4,7,6,20,15,18,21 | 与R85b普查一致，不改 |
| R78第1条 | 建筑影子是独立纹理`ReplaceableTextures\Shadows\<name>`加记录，几何按32单位子格±1 stamp进共享影子图`CTerrain+0x240`（与`shadow_build_map`同图同编码）；宽或高为0不画；anchor为子格单位；灰度按该子格投射计数，无LUT、无ShadowImageColor | 单个建筑影子与V3所用固定bshd单层shade同档；与树影重叠处原生累加计数、V3按层叠加，记为小偏差，不改 |
| R78第2条 | ubersplat＝image type 4，与splat同系统；Scale为半边长；颜色起→中→终两段插值，时长按1/256定点；`Terrain_Image_AllocInit`只分配槽；顶点构建`sub_6F740F10`按size/128分cell，Z直接取`CTerrain+0xE4`格记录`+0x18` | 半边长、逐cell贴地与V3一致；静态Middle与+1抬升仍是V3政策。batch09只给出该函数一条Z路径，与work63“水皮max、type偏移”的说法待研究员对齐；pause／decay与非建筑单位未查。R89g核对：+1抬升为避开两条管线的LEQUAL深度冲突而保留；UberSplatData.slk中BlendMode=1只有THND、NDGS、HFS1、HFS2四行，静态摆放只影响Demon Gate |
| R79第5条 | `sub_6F199E10`恒返回1.0 | R88d核对：PREM、PRE2 Density与天气EmissionQuality均为1，不改 |
| R81第2条 | `CMaterial_CreateFromLayers`对TextureID无边界检查，越界读相邻内存当句柄，不跳过该层 | 原生是未定义行为，V3维持1×1白 |
| R81第3条 | NRMS计数0时不分配不读，描述符{0,null}；模型顶点格式id是per-object字段，6种格式步长24—44逐4递增，不按有无法线区分 | 渲染侧仍开，V3不改 |
| R84第1条 | `Track_AdvanceWithLoop`以`a5>=轨道长`判跨圈（含端点）；一帧最多回调一次，循环轨道过冲钳到末尾；轨道时间为整数帧，全局时钟为毫秒，全局时间缩放1.0；seek经绝对时间入口`sub_6F77A4F0`变成大delta，同样只触发一次 | R88d核对：序列层（含端点、一帧一次）与V3一致，不改。batch06把轨道记录`[12]` bit0注为“循环标志”，按MDX SEQS它是NonLooping（钳到末尾的是非循环序列，循环序列取模），请研究员确认；逐事件键区间判定与seek补发证据未覆盖，V3保持现状 |
| R89第1条 | `sub_6F741330`：bit7写RGB；bit9与bit10同时置位才写alpha，只写第4字节，按顶点所在cell取水深查深度LUT调制；取不到水面量不写 | R89g已改（af3a9af）：水上影子alpha只取深度LUT的alpha、不乘全局水色，且须AboveWater与WaterAlpha同置；RGB不变 |

仍需原机：P1入口`[ecx]`；role 8/1/6/4纹理；`+0x724`／`+0x728`／`+0x72C`实际值；水面与天空DIP时的`D3DRS_AMBIENT`；层8/9/13的D3D9状态；NRMS缺失时的顶点法线；ubersplat pause／decay与非建筑单位；`ctx+0x4C`的运行期写者（原机读或补扫，见P1行）；单位水面逐点算式；逐事件键区间判定与seek补发；`0x6F737900`的调用者与水面是否写深度；水面干角判据与默认色v7；深度LUT的写入者与`+0x720`的读原语；chunk `+0x40/+0x44`的含义与1024格缓存。§1 P2—P4、§4 Q01—Q15与§3其余条目本次未覆盖。

## 1. 优先查

| # | 事项 | 方法 | 为什么先查 | 原文 |
|---|---|---|---|---|
| P1 | 在原1.27运行时，对带BillboardedLockZ节点（MDX节点flags 0x40）的模型（如WatchTower），读`6F77EA10`返回后的栈顶48字节，看是否为NaN，并看rope是否实际可见 | F＋A（截图） | 静态结论是NaN、不画。真实资源中有25个模型、87个节点受影响；34个GEOS蒙皮到这些节点，其中20个在Stand可见，例如WatchTower的rope、HeroDemonHunter的heroglowtall、Revenant的ArmLowerRight09／10、Mercenary的ShrunkenHead、FarmScorched的SmokeStack00、Lightningbolt的Plane04与glow；HeroBloodElf和Kael的Sprite First／Second／Third Ref挂点同样为NaN。用户裁决（2026-11-01）原为“等本项结果、此前保持NaN不画”，当日改判先合并：MAIN自a0b7a78起Game域LockZ画绕Z柱面公告板，本项结果用于校正朝向或退回不画 | [R88b §1](R88b-NODE-RIBBON-PLAN.md)、work37 docs/261 |
| P2 | KKWE能否无损读回V3保存的图（Q01） | A | V3只写有变化的成员，KKWE每次全量重写；影响已交付的全部作者功能 | [R90 §6](R90-KKWE-EDIT-SCOPE.md) |
| P3 | 地形编辑后非固定Z对象的高度（Q04） | A＋F＋I | KKWE读DOO时flags&4==0的条目用地形高度覆盖Z，V3保留原Z；牵涉已交付的高度、悬崖、水编辑。手册核对引work37 docs/528：Game运行时不按地形重算doodad／destructable的Z（负结果），游戏里的Z就是doo里的Z，所以KKWE另存时是否写回覆盖后的Z（Q04第1、2问）直接决定玩家看到树是贴地还是悬空，宜最先取 | [R90 §6、E16](R90-KKWE-EDIT-SCOPE.md) |
| P4 | KKWE新放doodad／destructible的默认字节（Q02） | A＋I | V3默认Flags=6找不到依据；R91、R92的Add默认值依赖它 | [R90 §6](R90-KKWE-EDIT-SCOPE.md) |
| P5 | 复核work37第387、388两页所涉汇编（见§2 C2、C3） | I | 这两页与已封原件冲突，被引用就会把天气粒子速度改错；V3现与原件一致 | [R85 §2](R85-RENDER-POLISH-PLAN.md) |

### P1取样与判定

样本取Stand可见、依赖LockZ的部件：

| 模型 | 节点 | 部件 |
|---|---|---|
| WatchTower | rope | GEOS0 绳 |
| HeroDemonHunter | heroglowtall | GEOS14 光柱 |
| Revenant | ArmLowerRight09／10 | GEOS0／1 手臂 |
| Mercenary | ShrunkenHead | GEOS3 缩头 |
| FarmScorched | SmokeStack00 | GEOS0 烟 |
| Lightningbolt | Plane04、glow | GEOS1／2 闪电与光晕 |
| FrozenThrone | connectingEnergy | GEOS0 光效 |

现有测试图里没有WatchTower摆放；B26B66C6的CrystalLamp在两种做法下画面有可见差异，可作原机截图对照。

每个样本在Stand起帧、斜俯视相机下记录：
1. `6F77EA10`入口处xmm5的值、三个分量的来源（相机方向、节点矩阵或其它），以及当帧相机方向。
2. 传给`6F780070`的三列。
3. `6F77EA10`返回后的栈顶48字节，以及该节点最终的顶点矩阵。
4. 该GEOS当帧是否实际画出（截图）。

另外用正俯视相机取一次，看水平投影为零时的实际行为。

判定：
- 结果为NaN且部件不画：退回R49静态结论（Game域LockZ写两NaN列、不画）。
- 结果有限，且等于facing水平投影的绕Z基：MAIN现行（a0b7a78并入的R88c柱面公告板）即原生，不改。
- 结果有限但列序或符号不同：按实测改基（R88d指出v取反差180°、按列取轴左右镜像）。
- 若不等实测、由用户选择偏离为柱面：取batch01 §1.2的柱面基（r88c方向），不走flags&8分支；Billboarded（`sub_6F77C9D0`）随俯仰倾斜，与LockZ的基不同。[手册核对](MANUAL-AUDIT-2026-11-01.md) L3改走flags&8的建议依据docs/528，528已由docs/529撤回。

## 2. 冲突

| # | 冲突 | 现行处理 | 需要谁核 | 原文 |
|---|---|---|---|---|
| C1 | work37 docs/261的A级逐寄存器追踪认定`6F77EA10`处理的旋转模式0x20把基向量算成NaN（docs/261称“未实现的退化路径”）；但真实资源中蒙皮到LockZ骨、Stand可见的20个部件因此全都不画，美术不太会做永远看不见的部件 | 用户裁决（2026-11-01）原为等P1、此前保持NaN不画；静态回传（§0）证算术不出NaN、只剩输入源写者未证，R88d指出Billboarded读同一槽，用户当日改判先合并：R88c柱面公告板已并入（a0b7a78），朝向待P1 | 研究员动态取证，见P1 | [R88b §1](R88b-NODE-RIBBON-PLAN.md) |
| C2 | work37第387页§1、§5-1、§7称“radians在任何路径上都不该存在”；V2期构造器取证显示`sub_6F744680`在`sub_6F19FA50`／`sub_6F19FA70`两个调用前乘了`flt_6FB6A70C`（π/180） | 保留V3现有的乘π/180，加守护测试；§0已证V3正确 | 研究员复核这两处`fmul/mulss`汇编 | [R85 §2](R85-RENDER-POLISH-PLAN.md) |
| C3 | work37第388页§0-2与§3表“lati/long”行称天气路径不用lati/long；387原转储§3b显示`[ebp-0x28]`就是lati/long散布向量，bit9只决定乘不乘姿态矩阵 | 保留V3现有lati/long散布；§0已证V3正确 | 研究员补`0x6F19F92C..0x6F19F974`汇编 | [R85 §2](R85-RENDER-POLISH-PLAN.md) |
| C4 | work43 S1:94把W3E水字0x4000注为“有水”；work37 381与V3 `war3/w3e/w3e.go:27`都是“边界格” | 以引擎读侧381为准 | 研究员核写侧（并入Q13） | [R90 E09](R90-KKWE-EDIT-SCOPE.md) |
| C5 | work43 S3:315把荒芜记为运行记录`+12`的bit6；S1:95为bit2，落盘0x20 | 以已经原生纠错的磁盘0x20为准 | 研究员订正S3笔记 | [R90 E07](R90-KKWE-EDIT-SCOPE.md) |
| C6 | R80规定崖坡不受局部灯；R83在真实GPU看图时发现火把立在ramp或崖格上时，光池中心成硬边暗块 | V3政策：崖坡、ramp、贴地图随所在地表chunk受同组局部灯。手册核对：Game画崖坡前对每个chunk调`GxLights_ApplyForTerrainChunk`，最多8盏，崖坡按chunk受灯得证；V3崖坡原只取同chunk前4盏，R89d已并入（b418189），改为与地表同上限；贴地图是否设灯手册未写 | 原机截图，见§3 R80第3条 | [R83 §4](R83-VISUAL-CHECK.md)、[手册核对](MANUAL-AUDIT-2026-11-01.md) M24 |
| C7 | mdx测试`TestR37GameNodeArithmeticAndConsumerClosure/fx_spawn_integrate_and_ribbon_ieee`断言出生速度不受平移污染；R65（cff663a）起出生速度有意复用`1AA660` w0形式，有限基加Inf平移时速度成NaN | 已解决：测试按R65语义修正（9404c66），在MAIN通过 | 不需原机证 | [R88b §1.4](R88b-NODE-RIBBON-PLAN.md) |
| C8 | 单位HP0且模型无Death序列时仍画默认动作（R85）；Life0 doodad无Death序列时不画（R82） | 两条V3政策各自保留 | 原机证，见§3 R82第5条 | [R85 §6](R85-RENDER-POLISH-PLAN.md) |
| C9 | KKWE读DOO时flags&4==0的条目用地形高度覆盖Z；V3保留原作者Z，地形编辑和Undo/Redo不跟随 | 现行保留原Z；用户裁决等P3查明KKWE处理方式再定（R95） | 原机证，见P3 | [R90 E16](R90-KKWE-EDIT-SCOPE.md) |
| C12 | R80 P1按LITE源Type分灯：Type 0点光衰减，Type 1／2无衰减方向光；R89c在Lordaeron 0D736B6F发现英雄H008的remilia.mdx带一盏Type 2、强度10的LITE，按方向光处理后整图朝上的表面全天被照满，正午、黄昏、午夜三时相同 | V3政策：普通模型LITE不论Type一律点光衰减（依据docs/377 B2：Type没有reader进原生44B记录）；153张图里带非Omni LITE的对象只有这一个 | 原机截图，见§3 R89c行第1条；若原机远处路面夜里也不变暗，R89c的改判须撤回 | [R89c §1](R89c-VISUAL-PASS-PLAN.md) |
| C11 | R73定DNC灯方向对(0,0,-1)做含平移的点变换（77F1D0／1AAAF0）；KKWE实测DNCLordaeronTerrain太阳的SetLight方向(0.6755,0.4059,-0.6157)等于R·(0,0,-1)，与含平移的结果(328,190,189)不符 | V3政策：只取节点矩阵线性部分（R89b）；正午整帧偏暗约1/6随之消失，Lordaeron地面亮度与按原生数据的预测吻合 | 研究员核`sub_6F87DCE0` mode1逐行，见§3 R89b行 | [R89b §2](R89b-LIGHT-COVERAGE-PLAN.md) |
| C10 | V2注记与R84 E2：SPN子模型不注册自身事件；R79b：SPN子模型自身EVTS展开一层。旁证是这些中立建筑的父模型自身可视事件只有SPN，地面贴花只在子模型里，原机若不注册，死亡时就不留任何贴花 | V3政策：展开一层 | 原机证，见§3 R79b行 | [R79b §3](R79b-SUBMODEL-PLAN.md) |
| C13 | R80 P4、R83 §4与R89c定水面不受局部灯；手册496:263-271与docs/521:23-37：原生水面绘制`sub_6F737960`前先调`GxLights_ApplyForTerrainChunk(chunk)` | 已按原生改：R89d已并入（b418189），Water.slk中lighting为真的水型随所在chunk受同组局部灯（DSha、CSha、GSha为0，不受影响）；水面用Terrain还是Unit DNC未证，暂沿Unit DNC；水面法线按`gx_DrawIndexed13`传入的常量{0,0,1}取朝上，属B级推断 | 研究员取水面DIP时启用的灯与D3DRS_AMBIENT（F或A），以及`gx_DrawIndexed13`第4、5参是否为法线（I） | [手册核对](MANUAL-AUDIT-2026-11-01.md) M19、M39 |
| C14 | R78、R84定ubersplat BlendMode=1加性、其余alpha；手册496:383-384与527:39-64：overlay绑定`gx_bind_layer_texture2(tex,T2[layer+6·bit9],T1[layer])`只按层取常量（层4为8、T1为2），没有按记录的混合分支；R84自己也记UBR不读BlendMode | 待确认，V3暂不改；§0：该层无按记录分支，状态映射静态不可达，待原机 | 研究员取层4状态8对应的D3D9混合（I），并统计1.27 UberSplatData中BlendMode=1的行数 | [手册核对](MANUAL-AUDIT-2026-11-01.md) M29、V6 |
| C15 | V3按KKWE合同（R5:190）任一角湿就建完整四角水面quad；手册496:241称原生`water_build_layer_mesh`要四角cell都有水（来源work16 IDA注释，docs/479:125说未逐行重验） | §0已证V3正确：原生判据是四角任一满足，预案撤回 | 研究员逐行核`0x6F718A70`与`water_cell_has_water_at_type`，以及是否另判深度（I） | [手册核对](MANUAL-AUDIT-2026-11-01.md) M14 |

## 3. 渲染缺证请求（按轮）

以下各条V3均已按“V3政策，待原生证”先实现。2026-11-01静态回传已答R78第1—3条（第2、3条部分）、R79第5条、R81第2—3条、R84第1条、R89第1、8条（第3条部分）、R89b第2条与手册核对新增第1—7、9、10条，状态以§0为准，下表原文不改。

[手册核对](MANUAL-AUDIT-2026-11-01.md) §4按work37 docs/496、527、528逐条对过本节与§1、§2：C6、R78第1—3条、R80第2—3条、R84第2、5、6条、R89第2、3、5、8条、R89b第2条、R89c第2条、R85b第3条、P3与Q12已有部分答案或线索，取证时可先看该表，只补其中写明的缺口。

| 轮 | 条目 | 关键VA／样本 | 原文 |
|---|---|---|---|
| R78对象影子／ubersplat | 1. 建筑影子写入共享影子图还是独立image记录；尺寸、anchor、32单位texel与颜色（shade LUT或ShadowImageColor）各取自哪里；第三参1的语义。2. ubersplat创建链：Scale是半边长还是全边长，是否逐tile贴地及Z偏移，BlendMode 0/1/2对应的D3D9混合，建成后颜色取middle还是end，pause／decay对已放置建筑是否生效，非建筑单位是否创建。3. image层8/9/13的D3D9状态（V3假设alpha混合、不写深度、LEQUAL）。4. shadowOnWater第二张影子的aboveWater两位语义与绘制位置（R89已按V3政策实现，细项见R89行）。5. HP0或死亡单位是否保留影子与ubersplat；影子是否乘摆放或定义scale（V3不乘） | `sub_6F76D720(name,&pos,1)`→`sub_6F713B20`→`sub_6F713920`；work63 §9-1、§9-4 | [R78 §5](R78-OBJECT-SHADOW-PLAN.md) |
| R79 PREM | 1. 出生纬／经角的完整算式（映射、先后及缩放）。2. 104B emitter `+0x0C`（门2）与`+0x20`（粒子缩放）的写入者，对应哪个MDL字段或节点标志。3. EmitterUsesTGA（0x10000）置位而Path为.MDL时，按扩展名还是按标志建实例。4. 粒子子实例是否继承父实例的颜色、队色、不透明度。5. `sub_6F199E10`是恒为1.0，还是随粒子密度画质变化 | `sub_6F1985F0`、`sub_6F199400`、`sub_6F198560`、`sub_6F12A5C0`、`sub_6F199E10` | [R79 §7](R79-PREM-PLAN.md) |
| R80局部灯 | 1. LITE实例44B记录`+4`门控的写入者及其与LITE Type的关系。2. DNC Terrain／Unit灯与模型LITE是否同堆排序；ambient型DNC记录是否占设备槽。3. KKWE按chunk选灯后，cliff、shade overlay与image层8/9/13绘制时是否开D3D光照、是否沿用该chunk最后一次SetLight／LightEnable；最好附火把立在ramp上和火把贴近建筑的原机截图（R83扩写）。4. 实例屏外剔除或opacity为0时，其LITE是否仍入池 | KKWE `0x697180`、`0x5E5590`、`0x5806F0`、`0x562430`；Game `0CC650`、`77F2D0`、`6F13D9C0`族 | [R80 §8](R80-LOCAL-LIGHTS-PLAN.md)、[R83 §4.3](R83-VISUAL-CHECK.md) |
| R81／R81b加载容错 | 1. 解码失败时默认纹理的像素与实际绘制（V3用1×1不透明白）。2. 层TextureID越界时句柄数组尾部内容，该层是画成未绑纹理stage还是跳过。3. NRMS计数为0时原顶点法线与光照。4. w3u的umdl为""或".mdl"时是否回落基础UnitUI file。5. PRE2 FilterMode>4的实际绘制（V3按Gx模式0画成不透明）。6. 贴图文件打不开、未进`197450`工厂时，是否同样得到默认纹理。7. PRE2 LifeSpan<0时池容量回绕后的实际表现，Rows或Columns为0时粒子是否完全不可见（V3停用该发射器）。8. 引用不到的资源：事件引用的SplatData行（如4913CAE9的FPL02／FPR02）不存在时是否完全不画；SPN引用的模型文件缺失时是否什么都不画；单位shadowW／H非正（如B351B5BF的H03I）时影子是否不画（V3三者都不画） | `197ED0/197F80`、`sub_6F1941B0(0)`、`6F13CA00`、`197450`；样本：rpg\0D736B6F的war3mapImported\LampPillar2.mdx第二GEOS、war3.mpq的PillarsRuined.mdx、DotA的ewsp系、B351B5BF的etol | [R81 §6、§8.5](R81-LOAD-ROBUSTNESS-PLAN.md) |
| R82／R85预置死亡外观 | 1. 预置LifePercent为0的destructible冷创建时选哪个序列（death、death alternate或其它，是否加权随机），跳到哪一帧（End、End−1或播一次后停），是否无视循环标志；HP0单位同问，且animProps为alternate时是否选Death Alternate。2. Life0普通doodad同问，以及CDoodads `+0x148`／`+0x14C`的写入语义。3. 锁定后GLBS与PRE2／RIBB是否继续推进，附件child是否切到自身death。4. 选择圈、预选、血条是否保留，R78 type0影子是否创建。5. Life0且模型无Death类序列（如YTlb LOSBlocker）时画stand、隐藏还是其它 | CDestructable、KKWE `sub_54C910`、CUnit、CDoodads `+0x148／+0x14C` | [R82 §5](R82-PREPLACED-DEATH-PLAN.md)、[R85 §3](R85-RENDER-POLISH-PLAN.md) |
| R84可视事件 | 1. CAnimEventObj触发判定：跨键是否含端点，一帧跨多圈触发几次，seek后是否补发，GLBS键用哪个时间域。2. 隐藏或不可见单位是否仍执行事件callback，岸浪／环境精灵是否注册。3. SPN／SPL的朝向与缩放取自实例矩阵还是节点矩阵，row0/row1是否含缩放。4. SPN“播一次”所播序列、销毁时机、PRE2／RIBB是否留尾。5. CSplatEmitter逐帧的两段格序插值（含Repeat）、颜色插值、BlendMode、贴地网格与Z偏移。6. type4 ubersplat与splat的先后、混合与过滤。7. 水位来源与FPT所用的Terrain.slk列 | `765130`上游、`7646D0`、`76C710`（`sub_6F1859D0／185A40`）、`76F800`、`76E630`、`76E7D0` | [R84 §7](R84-VISUAL-EVENTS-PLAN.md) |
| R88节点挂点 | `77DA20`末尾所减的`a1+56..64`是否为实例原点，SPN与SPL消费端是否再加回 | `77DA20` | [R88 §9](R88-NODE-PIVOT-PLAN.md) |
| R89水面影子／splat水上分支 | 1. `0x6F741330`逐行：bit10写不写顶点alpha或颜色，取哪个水面量，无水或全干cell怎么处理。2. `sub_6F64C1E0`调`sub_6F76F4E0(1)`时的this与实参，`sub_6F73C770`与`sub_6F73CBE0`是否都以1调用。3. `sub_6F737620`的a4＝1／2与0x200记录的对应，原生画水的passId（n1表与work63 §5不一致）。4. 原生水面是否写深度，陆上影子在水下是否可见。5. `dword_6FA585A0[type+above*6]`各层的D3D9状态，特别是type0 above层。6. 事件取水位与地表时取哪个角点（最近、左下或插值）及事件Z的来源；`sub_6F76E7D0`读Terrain.slk哪一列，荒芜是否参与。7. splat水上分支的贴地方式、深度状态与帧内次序。8. 角点`+12` bit3的语义；若为special doodad覆盖，Z＋20是否对所有image type生效 | `0x6F741330`、`0x6F740F10`、`sub_6F64C1E0`、`sub_6F737620`、`sub_6F76E630`、`sub_6F76E7D0` | [R89 §7](R89-GROUND-IMAGE-PLAN.md) |
| R89b DNC灯方向与地表混合 | 1. `sub_6F87DCE0(栈顶,1)`（mode1）逐行：是否清平移行，是否把3×3基向量归一化；以DNCLordaeronTerrain正午为例，给出进入`sub_6F1AAAF0`时的48字节矩阵。2. 角点`+12` bit3：原生运行时除5F2DF0外是否还有其它写者；Z＋20对type0影子与建筑ubersplat是否都生效。3. 对象modelscale对PRE2发射器与RIBB的作用：同一单位modelscale=0.01时，原生粒子是否同比缩小（Dalaran图16DC2C51的n001，对照原机截图）。4. 原生地表pass的颜色混合是MODULATE（×1）还是MODULATE2X（目前只有修后实测与×1预测吻合这一旁证） | `sub_6F87DCE0`、`sub_6F1AAAF0`、`0x6F740F10` | [R89b §5](R89b-LIGHT-COVERAGE-PLAN.md) |
| R85b天空与绘制通道 | 1. `CWorldFrameWar3+0x18C..+0x197`每帧写的是什么：在Update 0x6F368480里找写点，在多个相机位置下与Eye／Target对比（读者0x6F36EA70）。2. passId 0时启用了哪些灯，天空DIP处的`D3DRS_AMBIENT`是多少。3. passId 0是经`sub_6F139620`立即画，还是排到flush #1。4. `this[214]`、`this[215]`由谁置位。5. 天空sprite在6、12、18时的动画时间是否与DNC同帧。6. `GxScene_BeginAndClear`处的`dev+0xE0`与`dev+0xE2&0x40`，“Color”选项路径`sub_6F0E3390`是否改写清屏色。7. group 5（`CTerrain+0x1F0`对象）与passId 15（`sub_6F367980`）画什么。8. 原生世界投影的远裁面far值：它决定抬高相机后远处地形被裁掉、露出天空，还是一直画到地图边（V3驱动用30000）。另：R85b推断`this[206]`更像地形DNC，与work37 docs/334标的“DNC Unit”相反，属B级推断 | `0x6F368480`、`0x6F363350`、`sub_6F139620`、`sub_6F36D620`、`0x6F0ECF88`、`sub_6F367980`；样本4913CAE9、LordaeronSummerSky | [R85b §5](R85b-PASS-CENSUS-PLAN.md) |
| R89c局部灯与modelscale | 1. 普通模型LITE实例44B记录gate(+4)的写入者及其是否读源Type。请给Lordaeron 0D736B6F午夜原机截图两张：英雄H008（remilia.mdx）近处，以及离它万余的(2325,−806)路面。2. 选灯键两项的对应：`docs/370` A5.2伪码与原始转储对desc+0x134／0x16C写入rec+0x20／0x1C的方向相反，请逐行确认rec+0x1C是否为KLBI（不衰减项）。并给Dalaran 16DC2C51穹顶(4608,−4608)午夜原机截图，看四棵新年树周围是否出现按chunk对齐的青色方块及其边界位置（512还是1024对齐）。3. Dalaran n001（modelscale 0.01）原机截图，确认粒子出生范围随缩放而quad大小不随缩放。4. special Remove后，原生0x6F741570的置脏矩形是否覆盖footprint外、与覆盖角点相接的cell | `6F13D9C0`族、`77F2D0`、`0x6F741570`；样本0D736B6F、16DC2C51 | [R89c §5](R89c-VISUAL-PASS-PLAN.md) |
| R79b SPN子模型事件 | 1. 让一座以`buildings\other\Merchant\Merchant`为模型的中立建筑（如dota的`ngme`）死亡，看死亡处是否出现UBRxDHLB地面贴花，寿命是否约为淡入0.2秒、保持5秒、淡出20秒。出现即说明`76C710`所建的SPN精灵给自身EVTS注册了callback。2. 若注册，第2层SPN子模型是否继续注册、有无层数上限（1.27资源里没有第2层可视事件，只影响地图自带模型） | `76C710`（A截图＋F hook） | [R79b §8](R79b-SUBMODEL-PLAN.md) |
| R85f开图机位 | KKWE开图VIEW的目标点取w3e点阵中心、世界原点还是出生点：在三者不重合的图（如4913CAE9、busiwufu）上读开图VIEW的eye与target；FOV、Near、Far是否随图而变 | work50 n4 §9、n6 §2的取法（A）；样本4913CAE9、busiwufu | [R85f](R85f-DEFAULT-VIEW-PLAN.md) |
| 原机截图对照 | 影子方向、splat尺寸、光池范围目前只按数据与贴图推断“大体一致”，没有原机截图对照 | R83所用机位与地图 | [R83 §6](R83-VISUAL-CHECK.md) |
| 手册核对新增 | 1. `terrain_draw_layer`三层：手册称地面chunk四纹理槽硬编码(8,3)(1,3)(6,3)(4,1)、与tileset无关，顶点z＝地高＋2.5，质量档决定画0—3层；V3按W3E逐tile画，没有这三层。请给运行时role 8/1/6/4句柄所指纹理，以及`terrain_draw_layer`与`terrain_draw_layer_pass2`各自的调用者和所画内容。2. 水面绘制位置：坑#1“水在base阶段画”的依据已被推翻，请给`sub_6F737960`的调用者与所在pass。3. 固定影子档位：Game式`min(32·(n+2),0xF0)`（0x00无影、7档）与V3沿KKWE（n＝1为0x60、封顶0xE0）差在n＝0与封顶；请给Game侧n的定义与写回掩码。4. chunk选灯采样点：A[+0x38]取的是chunk哪个cell角（V3取盒心，最多差约256单位）。5. 水面ObjectLUT是否只在KKWE（V3在边界格乘它）；过深色`CTerrain+0x724`是否等于LUT[255]。6. 角点`+12` bit3：分配时`&0xD6`清掉，5F2DF0之外是否还有写者（决定special Z＋20在游戏里是否生效）。7. 步行单位在浅水里出生／站立Z：原生出生取max(地形,水面)，V3步行单位只取地形。8. SPL“2.0”：`7646D0`里row2是否单位向量（V3按四角＋2·row2，即抬2单位）。9. LockZ：docs/260参考方向z分量的来源；`sub_6F77C9D0`叉积实参顺序。10. 手册称23次`world_render_pass`，docs/462只列21个passId | I为主；1、7另需F或A | [手册核对](MANUAL-AUDIT-2026-11-01.md) §6、§7 |

## 4. KKWE编辑缺证（R90 §6，Q01—Q15）

方法、所列VA、影响轮次与交付约定见[R90 §6](R90-KKWE-EDIT-SCOPE.md)原表，这里只列题目。

| # | 题目 |
|---|---|
| Q01 | KKWE打开V3保存的图后，分别不改另存和做同样编辑后另存，逐成员diff：能否打开、是否报错，未授权位、DOO行序、名表外成员是否保留 |
| Q02 | 从调色板新放doodad／destructible时写入的默认字节：variation、角度、缩放、Z、flags三位、life、byte37、尾部int32的分配规则 |
| Q03 | 调色板是否按tileset过滤，是否含本图w3d／w3b自定义行，变体数从哪来 |
| Q04 | flags&4为0和为4的两棵树，在高度笔刷下视口里是否跟随；不重开直接另存时doo里的Z；Game.dll读DOO是否同样按flags&4覆盖Z |
| Q05 | 属性面板改变体、生命%、可见／实心／固定Z后，各写doo哪个字段哪一位 |
| Q06 | 新放单位、英雄、物品、起始位置后各字段的默认值，以及移动、旋转、删除后war3mapUnits.doo的逐字段diff；移动起始位置是否同步w3i（R94只做放置，不需要改属性后的diff） |
| Q07 | 区域增删改、设天气／声音／颜色后的w3r diff；视口是否画区域框、是否播区域天气 |
| Q08 | 镜头新建（是否取当前视角）、改名、删除后的w3c diff |
| Q09 | Modify Tileset替换、增删纹理与改崖型后，palette与点索引的diff；删除纹理时点如何重映射，是否可撤销 |
| Q10 | 全图Randomize／Smooth的入口、参数、撤销；有没有全图水位入口 |
| Q11 | 地图扩大／缩小及改镜头边界后，各成员如何平移与重算 |
| Q12 | “计算阴影”前后war3map.shd的diff；纯地形编辑后小地图是否变化 |
| Q13 | 谁写W3E水字的0x4000（运行记录`+12`的bit7） |
| Q14 | TFT图另存后doo与Units.doo的version／subversion；删除中间一个doodad后的行序与尾部编号 |
| Q15 | KKWE／YDWE插件是否另有pathing笔刷或菜单 |

## 5. V3侧已知缺口（产品问题，不需原机证）

| 项 | 状态 | 原文 |
|---|---|---|
| 5张真实地图打不开或不出帧：F177E9C7、0D736B6F、4913CAE9、87D32F77、3F515EEB（3F515EEB是驱动64KiB分配粒度把首帧小网格取整到8818MiB，地表小网格拼进共享页后出帧，不需改kaiju） | R86已并入（9a9c7ed）。R86b已并入（68d18fb）：F177E9C7水面实际画出（R86“水面未画”是只看overview计数的误判）；PRE2粒子几何按页合并；修复边长大于161的荒芜图首帧不出（0F3A5842、C39F6F4C）；12张图均出帧 | [R86](R86-OPEN-BUDGET-PLAN.md)、[R86b](R86b-COVERAGE-PLAN.md) |
| plan-r0 12张图的renderUnsupported共326条，没有整类模型、地形或水不画。244条只是缺声音，43条是sloc编辑器标记，19条是物编里模型显式为空，按原值本就不画。地形上实际少画的：4913CAE9的SplatData缺FPL02／FPR02脚印行6条、SPN血／消散模型资源缺失3条；B351B5BF的H03I影子shadowW／H非正2个 | 原机核对见§3 R81／R81b第8条 | [R86b §5](R86b-COVERAGE-PLAN.md) |
| 观察层截图偶发“截图成功回执与请求身份或完成边沿不匹配”（`internal/observe/capture.go:174`），隔2秒重拍即成功；editdoc仍按固定2MiB预扣荒芜去重工作区；RIBB、天气、贴地splat每个draw单独建几何 | R86c已并入（6a6e886）：截图请求只认请求之后提交的帧；单根荒芜预扣按图尺寸算；三类几何按页合并。R86d已并入（1c937e0）：`blight.OwnedUnionBytes`去掉固定2MiB门，去重工作区按本图布局与不同根数报价，复合封存先把报价核入trace预算再量测。R86d更正R86c的描述：193×193图的复合笔刷与水批原本能过，原门实际挡住的是257×257及更大的图（单个块根即需2696192B，复合笔刷、水批、维护都报CapacityExceeded），以及193×193图维护后held根的报价。剩余：崖侧`cliff.OwnedUnionWorkspaceBytes`仍是固定8MiB；R86c压力驱动出现过两次“180秒内不出新帧”，无错误日志，未复现 | [R86b §6](R86b-COVERAGE-PLAN.md)、[R86c](R86c-CAPTURE-PACK-PLAN.md)、[R86d](R86d-BLIGHT-ROOTS-PLAN.md) |
| DotA暂停闲置约1小时后报“崖坡cost：加法溢出”，之后不再出新帧（0.17.51同样） | R87已并入（cef466a），静置不再空维护；R87b已并入（e7f00d1），票据去重表随票据数增长，不再有“表满”。R87c已并入（7eacbbb）：压力场景在MAIN上全程无错；默认8MiB授信对raise、撤销、重做不成问题（走已付路径），未改；并集字节遍历提速，移相机每步出帧1.37→0.98秒 | [R87](R87-IDLE-MAINTENANCE-PLAN.md)、[R87b](R87b-UNION-TABLE-PLAN.md)、[R87c](R87c-UNION-GRANT-PLAN.md) |
| 水面影子、splat水面分支与FPT地表门、跨崖坡贴地 | R89已并入（c9104b7）；跨崖坡贴地核对无问题未改；水面影子在真实图上还没有不被遮挡的看图证据 | [R89](R89-GROUND-IMAGE-PLAN.md) |
| R89看图时发现：Lordaeron图正午关雾整帧亮度约为贴图的1/6（地面RGB 24,17,11，贴图145,101,54），不画贴地图的诊断版同样暗，问题在光照；Dalaran图16DC2C51的生命之树只见脚下splat与粒子，不见树体；Icecrown图新旧两版都打不开，special doodad的Z＋20因此无法验证 | R89b已并入（f178980）：正午偏暗是DNC太阳方向混进了节点pivot的平移，改为只取线性部分（见C11）；生命之树是地图UnitUI.slk把modelscale设为0.01，V3照数据画，树体高约5单位；Icecrown（4913CAE9）在R86提高实例预算后已能打开，special覆盖角点Z＋20已实现。R89c已并入（20227ca）：整体看图修了Lordaeron地表全天被一盏Ambient灯照满（见C12）；modelscale对PRE2／RIBB的作用与原生资料一致，未改；special覆盖角点变化时贴地图漏重建已修。未改：Dalaran穹顶夜间青色硬边方块，是每个地表chunk 7个灯槽被41盏强灯挤掉树灯，列为缺证 | [R89 §10](R89-GROUND-IMAGE-PLAN.md)、[R89b](R89b-LIGHT-COVERAGE-PLAN.md)、[R89c](R89c-VISUAL-PASS-PLAN.md) |
| splat的Sound列 | 不做：V3只做画面预览，不播声音（同R93区域声音只读写字段） | [R89 §10](R89-GROUND-IMAGE-PLAN.md) |
| 手册核对：崖坡局部灯只取同chunk前4盏（原生同地表最多8盏，见C6）；水面不受局部灯（原生按chunk设灯，见C13） | R89d已并入（b418189） | [手册核对](MANUAL-AUDIT-2026-11-01.md) M19、M24 |
| 测试图库的Ashenvale图`rpg\CC3E37FE…`打开即失败：准备冷影子基线时报“渲染输入无效：重复地面纹理映射”（`render/terrain.go:102`，W3E地面表有重复TileID时拒绝） | R86e已并入（03ee951）：地面表重复TileID按下标逐项展开，图集高不整除4不再拒图（另修4张）。测试图库156张中144张出帧；其余12张：加密壳包9张（含`KKWE PLUG-IN ENC`成员，包内没有可读war3map.w3e，按testmaps README单列跳过），PRE2完整目录预算2张（新旧两份目录合计超64MiB），效果发布工作量超上限1张（且作业挂到1200秒超时），后两类与加密壳包报错交R86f。R86f已并入（65595ad）：211D8012、9632A935（PRE2帧目录单独报价、粒子负载池扩到512MiB）与97EFDDCD（冷构造按字节计步）开图并持续出帧，壳包报错写明缺war3map.w3e；加密壳包能否原生打开待原机。R86i已并入（282557b）：PRE2预算检查改读维护的和，211D8012每帧由13—20秒降到2.2—2.7秒，余下一半在逐模型PRE2发布、一半在模型准备，可按模型分片并行，未做 | [R86e](R86e-OPEN-SWEEP-PLAN.md) |
| R85e试跑：≥257×257带荒芜的真实图上复合笔刷走不到（已查9张中7张在`ramp-ground-decode-and-upload`被崖坡预算前置拒绝，如3F515EEB的City_Dirt.tga需12583000、剩8122263，完整Ramp冷目录未准备）；2FA382DA、C813AFB5、EEC2DCB6开图数秒后报“PRE2候选与旧flight同时峰值”，此后renderBlocked，编辑与播放都被拒；关闭地图天气后发射器与粒子计数不归零（不画，只影响读面）；0D736B6F红屋顶黑斑点雾开雾关都有 | 崖坡／Ramp预算交R86g；PRE2候选门：R86i复验，这3张在含R86f的dae6767上已持续出帧，不另改；天气计数不归零：R85f已修（f613b0e），预览建起的天气系统关闭时整体丢掉；weather包添加区域按天气类别复用发射器、移除按效果id查找，打开前已有显式weather时关闭仍可能留跨id共享的发射器，未排期；黑斑点并入R86h | [R85e](R85e-ACCEPT-PREP.md) |
| R85f修后截图：DotA崖边地面画成按格对齐的平色阶梯块（橙色土地纹理，与相邻地表没有过渡），水盖在其上呈紫色；R83基线截图（`bin/0.17.52/r83-visual/base-dota-day-mid.png`）已有，不是本批引入 | 交R83b | [R85f](R85f-DEFAULT-VIEW-PLAN.md) |
| 旧`Edit.Height`对带水标志的格整格拒绝（busiwufu约98%的点带水） | 已列入R90编辑差距 | [施工表](CONSTRUCTION-PLAN.md)“待证假设”行 |
| 子模型展开：PREM粒子子模型带PRE2／RIBB不画，自身ATCH／PREM不展开；SPN子模型的ATCH、PREM与自身EVTS不展开（SPN的RIBB已由R88b接上，出生帧迟一帧）；既无GEOS又无PRE2的纯RIBB SPN子模型不画；PREM的TGA／贴图路径不画 | R79b已并入（5bbc6cd）：按1.27客户端与plan-r0的12张图统计，只有SPN子模型自身EVTS有命中（客户端9个父模型、12张图18个摆放，中立建筑死亡时的废墟贴花），已展开一层；其余各项命中为0，只记数；SPN的RIBB出生帧迟一帧保持现状 | [R79b](R79b-SUBMODEL-PLAN.md) |
| 其它：贴地图不进帧Receipt的独立哈希；`QuoteTerrainApply`未计贴地图局部重建工作区；帧报价未预扣本帧新生SPN的工作；PathModel／CTerrainBounds四边显示 | 未排期 | [R78 §8](R78-OBJECT-SHADOW-PLAN.md)、[R79 §8](R79-PREM-PLAN.md)、[R84 §8](R84-VISUAL-EVENTS-PLAN.md)、[RENDER-BEHAVIOR.md:387](RENDER-BEHAVIOR.md) |
| 验收覆盖：R88／R88b的可见差在现有验收截图上看不出，驱动没有逐对象seek步骤；R83未查移动单位影子、地上物品影子、HP0单位、作者编辑与Undo后的GPU重建 | 并入0.17.52集中验收 | [R88 §9](R88-NODE-PIVOT-PLAN.md)、[R88b §6](R88b-NODE-RIBBON-PLAN.md)、[R83 §6](R83-VISUAL-CHECK.md) |

## 6. 用户裁决（2026-11-01）与待定项

| 项 | 裁决 | 原文 |
|---|---|---|
| 单位／物品（R94） | 可以放置到地面，不提供物编属性修改；已同步[EDIT-SAVE-DEPENDENCIES.md:213](EDIT-SAVE-DEPENDENCIES.md) | [R90 §5](R90-KKWE-EDIT-SCOPE.md) |
| 非固定Z对象（flags&4==0）地形编辑后是否跟随地高（R95） | 等P3（Q04）查明KKWE的处理方式再定；在此之前V3保持原Z | [R90 E16](R90-KKWE-EDIT-SCOPE.md) |
| 小时、雾、裁剪距离等显示项（R85b提出：是否静态执行war3map.j里的JASS初始化状态，如SetTimeOfDay、SetTerrainFogEx） | 用户定：V3要的是渲染，这些都应该是可调整项，不是定死项；默认正午、不显示雾、远裁剪距离30000。不静态执行JASS初始化状态。R85c已并入（0baab21）：terrain.view可调TimeOfDayHours、FogSource（none／map／custom）、ShowSky，`/v1/camera`可调Far与FOV；默认正午、无雾、Far 30000，默认眼距不超过15000。R85d已并入（bf8e48a）：terrain.view新增ShowMapWeather（默认关，只能单独提交）与Lighting（默认开）；地图雾在w3i勾选地形雾时取w3i五值，否则取TerrainZFog链，5张真实图w3i五值与war3map.j里SetTerrainFogEx字面值逐项一致；地图雾取不到时照常开图，只记一条Unsupported，FogSource=map时才报错。地图天气：区域天气按w3r在区域矩形上建，全图天气按WE生成的main取w3e整图矩形；预览呈现全部格（原游戏只呈现相机所在格），这一偏离由根定为保留，便于看全图分布；打开预览时若天气系统未建会顺带建好，关闭时恢复打开前的宿主输入。9632A935、CC3E37FE两张图w3i有全图天气但脚本里没有对应调用，按docs/60游戏里应不出现，V3仍按w3i显示，WE视口是否显示见Q07。以上取值与矩形均为“V3政策，待原生证” | [R85b §8](R85b-PASS-CENSUS-PLAN.md) |
| LockZ | 原裁决：与原生保持一致，等P1结果，此前保持NaN不画。改判（2026-11-01，静态回传后）：先合并柱面公告板，朝向等P1结果再校正；已并入MAIN（a0b7a78，取自codex/r88c-lockz的123c947） | §1 P1、§2 C1 |

## 7. 交付

沿用[R17交付约定](NATIVE-EVIDENCE-REQUEST-R17.md)。渲染类（§1 P1、P5，§2，§3）：报告、JSON、trace放`tmp/r78-r90-user-native-evidence/<batch>/`，PNG与冻结的map、model、texture放`bin/r78-r90-user-native-evidence/<batch>/`。KKWE编辑类（§1 P2—P4，§4）按R90 §6，放`tmp/`与`bin/`下的`r90-user-kkwe-edit-evidence/<batch>/`。每份请标明已证还是未证、PE、地址或调用链、样本范围；原机gold在与V3比较之前冻结。
