# R89g：原生静态回传落实（贴地图／水面／选灯）

起点78dedfb（MAIN），分支codex/r89g-native-intake；版本由根统一升，本文件不填构建来源。依据是研究员交回的Game.dll 1.27.0.52240 IDA静态取证（方法I），原件在MAIN `tmp/r78-r90-user-native-evidence/`，结论与处置见[原机证据汇总§0](NATIVE-EVIDENCE-REQUEST-R78-R90.md)；另引work37 docs/476、479、496、507、521，work63 `evidence/decomp-fill-and-draw.txt`。

九项里第1、2、3、6项改产品代码；第4、5、7、8、9项核对后不改，原因与缺证写在各节。未改shader，无SPV重生成；未改冻结gold和夹具文件。新增3个测试文件，删除2个断言已去行为的旧测试。

## 1. 去ObjectLUT（手册核对5，batch03 §2；手册审计M18）

- 原生：水面顶点色只有两段。构建期`water_build_layer_mesh`写`LUT(waterZ−terrainZ)`（`CTerrain+0x328`），绘制期`sub_6F72F6E0`逐顶点乘`CTerrain+0x324`全局水色再/255，顶点循环里只有这一次颜色运算（docs/521 §2）。ObjectLUT出自work20，那是KKWE PE（docs/520）。
- V3原状：`waterVertexColor`乘完全局色后，再乘`waterObjectRGBChecked`取的shade LUT Object行。开ShadowEnabled且该点有边界位（点记录第5字节0x80或水位字0x4000）取行3，否则行2；点落在cell网格外（含地图末行末列格点）取255项，否则取0项。
- 改动：`render/water_color.go`只留深度LUT×GlobalRGBA；删`waterObjectRGB`、`waterObjectRGBChecked`（无其它调用者）；`render/water.go`去掉调用。模型／PRE2用的`shadeData.objectRGBChecked`是另一条路径，未动。
- 视觉变化：Object行由MiscData [FogOfWar]两段插值而来（`sceneimport/resources.go` `shadeLUT`）：行2的0项固定为白、255项为`blackmaskedobject`（暗遮罩图为`darkmaskedobject`），行3的0项为`boundaryobject`。内部普通格本来乘白，不变。固定影子下的边界位格不再乘`boundaryobject`，地图末行末列不再乘masked色，这两处水面变亮。V3对水面的地图边界压暗只靠这一乘：shade叠层画在水之前，`water.frag`不采shade。
- 冻结件：R14、R67等GPU冻结预期的场景Object行全白，水色不变，不需要新期望（R14夹具`terrain_water_author_test.go:330-339`；R67经`r5Scene`→`testScene`，`renderer_test.go:108-112`）。
- R5 GPU门：`TestR5WaterActualVulkanCompositeAndLifetime`的“原整数色与原限幅次序”控点特意用非白Object行，期望值写在测试代码里，不是冻结文件。期望值由(180,27,9,182)改为(180,34,40,182)，推导写在测试注释里；Object行仍填非白，作“不再乘”的反证。
- 测试：新`TestR89gWaterVertexColorIgnoresObjectLUT`（`water_native_r89g_test.go`）：Object行2/3全填(117,203,51)，开固定影子并给一点置边界位，64个水面顶点色都等于独立参考“深度LUT×全局水色”。`TestR5WaterColorDepthAndMaterial`去掉三处Object行断言，`r5ReferenceColor`去掉lut参数。

## 2. 去special Z＋20（手册核对6，batch01 #6；M44）

- 原生：分配时`*(WORD*)(corner+12) &= 0xD6`，清bit0、bit3、bit5。全镜像`or [reg+0Ch],8`（字节或字）0处、`test word [reg+0Ch],8` 0处，字节测bit3的2处都不在地形簇，地形簇只有整字`movzx`读。只有KKWE `5F2DF0`置bit3，Z＋20在游戏里不触发。
- V3原状：`groundImageMesh`对`Words[3]&0x08`的角点Z＋20（R89b §4.2）。R89c另加`groundImageCoverageDirty`，覆盖key变化时逐点比bit3置脏，只为让Z＋20随覆盖增删。
- 改动（`render/ground_image.go`）：删`groundImageSpecialLift`与读Native根的抬升；删`groundImageCoverageDirty`及其在`planGroundImages`的调用；`groundImageDirtyPoint`保留。`water.WithSpecialCoverage`等点记录维护属KKWE侧数据，留给编辑阶段，不动。R89b §4.2、R89c §4已加更正注。
- 视觉：R89b §4.3核过测试图中唯一带special的Icecrown 4913CAE9，贴地网格都不碰覆盖格点，无可见变化。
- 测试：删`TestR89bGroundImageSpecialCoverLift`、`TestR89cGroundImageCoverageOnlyDirty`。新`TestR89gGroundImageIgnoresSpecialCoverage`（`ground_image_special_r89g_test.go`）：覆盖格点确有bit3，影子64顶点全为地面＋1；只清覆盖位、dirty为空时不重建。

## 3. chunk选灯采样点（手册核对4，batch01 #4；M34）

- 原生：`terrain_chunk_init_rec`（`0x6F73D9F0`）经`terrain_layer_region_bounds`取区域起始行列，由起始角点`corner[v19+a3·(W+1)]`首dword的位段拼出`+0x38/+0x3C`世界XY。`GxLights_ApplyForTerrainChunk`经`terrain_chunk_world_pos`取X＝+0x38＋偏置、Y＝+0x3C＋偏置、Z＝(+0x40＋+0x44)×0.5（docs/496 §11.1）。
- V3原状：`chunkLightSlots`取chunk盒心，同KKWE 0x5E5590的chunk中心。
- 改动（`render/local_light.go`）：XY取盒的min X／min Z，即起始格点(4·col, 4·row)的War3 XY；Z仍取盒高中值。盒只由该chunk自身格点建（`terrain.go` `buildDerivedChunk`）。结果经`terrainLightWorld`（地表组、荒芜、shade、贴地图）与`chunkLightWord`（崖坡、水面）共用，所以崖坡、水面、贴地图沿用同一采样点。R80 P3、RENDER-BEHAVIOR崖坡行已注。
- 影响：采样点比盒心在X、Y各偏256，只在超过8盏灯竞争时改变选中的灯。
- 未改：1024格／8191桶首查询缓存（M35）；贴地图仍按图像中心cell归chunk（V3政策）。`+0x40/+0x44`是两角高还是min/max，docs/507:86仍未判，V3取盒高中值。
- 测试：新`TestR89gChunkLightSamplesStartCorner`（`local_light_r89g_test.go`）。9×9图chunk0，8盏同强度灯在盒心正上，第9盏在起始角点正上。按角点选得{8,0,1,…,6}，按盒心选得{0,…,7}（反证）；地表push与崖坡／水面灯序行都等于前者。

## 4. 过深色（手册核对5后半，batch03 §3；M16）

- 原生：`water_depth_color_lookup`（`0x6F742F80`，docs/479 §2）：深度≤`+0x728`取LUT[0]，≥`+0x72C`取`+0x724`，否则`(depth−min)×255/(max−min)`查LUT。LUT是256项×4B，起于`+0x328`，末项地址＝0x328＋255×4＝0x724，所以`+0x724`就是LUT[255]的存储位置。batch03说代码“不约束其等于LUT[255]”，是把同一存储当成了独立字段。
- V3：`war3/water/depth.go` `Color`：≤min取lut[0]，≥max取lut[255]，否则查表，与原生同址同义。min、max、DeepLevel取`UI\MiscData.txt` [Water]的MinDepth、MaxDepth、DeepLevel（`sceneimport/water_resources.go:305`）；LUT取`TerrainArt\Water.slk`的`Smin_R/G/B/A`、`Smax_*`、`Dmin_*`、`Dmax_*`共16列（同文件`:285`），按KKWE 5EEFE0/572BC0两段插值，首项为Smin、末项为Dmax。
- 处置：不改。原生查表式按反编译先乘255再除范围，V3按KKWE 5EFC00先除后乘；f32下个别深度可能差一格，视觉不可辨，也不改。
- 缺证：新开图时`+0x328..+0x72C`由谁写、读的是哪些数据列，静态未见（`sub_6F706CB0`是读档路径）。`sub_6F706CB0`对`+0x720`与`+0x724`用了两种读原语（`sub_6F04D460`、`sub_6F04D520`），与“同一LUT相邻两项”不完全吻合，请研究员核该函数的ebx是否就是CTerrain。

## 5. 水面与贴地图先后（手册核对2，batch02 §2；M20）

- 原生水面：`0x6F737900`有自己的序言与`retn`，是独立函数，不是`sub_6F737620`内的一块：`sub_6F737620`止于`0x6F737684`（size 0x64），`0x6F737900`尾部`jmp loc_6F737690`的目标也在它之外（work37 `ida/raw/n2-case14_block.asm.txt`、`n2-layer_render.decompile.c`）。
- 门是`+0x970` bit4，外层水型从`+0x30C`−1倒序，内层`+0x110`个chunk（`+0x114`表）逐个调`sub_6F737960`。后者当场`gx_DrawIndexed13`后`gx_flush_batch_ranges`，未见进排序队列（docs/521 §1）。`sub_6F76F060`的17个case都不直接跳到`0x6F737900`（`n2-case0.asm.txt`），调用者未知。
- 原生贴地图：splat在passId 9（group 6，splat×5，docs/476 §1），ubersplat在passId 19（group 14）。陆上type0在passId 3（group 2，`sub_6F737620(0,1,1)`，mode1只画无0x200记录），位于flush #1之后、模型组与flush #2之前（n1 §2.2第8行；batch01 #10第7个调用）。水面影子在passId 4（group 3，mode2），位于flush #2之后。
- V3：sky→地表／荒芜→崖坡→ubersplat→动态splat→shade→receiver→陆上type0→模型→水面影子与水上splat→天气（`frame.go:80-214`）。模型里q20不透明在前；q24按优先级升序、距离降序，水面固定−100（`water_frame.go:244-259`、`model_order.go` `compare24`），依据KKWE合同（`R5-WATER-PLAN.md:203`）。splat与ubersplat在陆上影子之前，陆上影子在水之前，水面影子在水之后，与原生和R89两张影子的位置自洽。
- 判定：证据不够，不改。原生水在哪个passId画，在陆上影子、模型之前还是之后，都没定；原生水是否写深度也未证（R89缺证4；V3不写）。若原生水在passId 3之前画，陆上影子会盖在浅水面上，V3是水盖影子。V3水进共同24B队列按距离排，原生按水型×chunk数组序当场画，两者先后要等原生水位置定了才能判断。
- 文档更正：R89 §2称“第8行passId3在批次flush #1之前”，与n1表不符，第8行在flush #1（第4行）之后、flush #2（第16行）之前。work63 §6把passId 9记为“水5层”，docs/476 §1逐条反汇编为splat×5（门`+0x970` bit13），以后者为准。“陆上影子在模型之前”的结论不受影响；R89 §2已加更正注。
- 缺证请求：`0x6F737900`的xref（数据引用、虚表或函数指针）与`loc_6F737690`的内容；它在`CWorldFrameWar3::Render`的哪个passId内执行；水面draw时的ZWRITEENABLE。

## 6. bit10 alpha（R89第1条，batch04 §2）

- 原生`sub_6F741330`（369B）：bit7置位，或bit9与bit10同置，才准备颜色数组，否则按0项。每顶点先写默认值v7（来源在该片段里未显示）；bit7分支再写`modulate(v18,顶点数据)`，v18由`sub_6F7261D0`取记录色（type0另乘ShadowImageColor，work63 §5）。
- bit9＆bit10分支：`sub_6F7231A0`由顶点XY定位cell，`sub_6F727CA0`从格记录（`CTerrain+0xE4`，28B/项）取深度；非0时alpha＝LUT.a×原alpha/255，只写第4字节；返回0时不写。查的是深度LUT本身，不含全局水色；全局水色只由`sub_6F72F6E0`乘到水面自己的顶点色上。
- V3原状：水面影子顶点alpha取`waterVertexColor`的alpha，即深度LUT.a×GlobalRGBA.a/255；只看WaterAlpha一位。
- 改动：`render/ground_water.go`的角点alpha只取深度LUT（`depth.Color`）的alpha；`render/ground_image.go`改为AboveWater与WaterAlpha（bit9、bit10）同置才写alpha，RGB保持白（V3没有bit7记录）。记录色alpha与贴图alpha仍由push tint和片元相乘，对应原生的“×原alpha”。R89 P2已注。
- 视觉：只有w3i自定义水色且其alpha≠255的地图，水上影子不再随全局水色alpha变淡；默认255时逐值不变。sceneimport总是两位同置（`ground_image_resources.go:439`），只置WaterAlpha的分支只是对齐语义。
- 不改，V3政策，待原生证：干角仍按该角深度查LUT（≤min取LUT[0]；客户端Water.slk常见Smin_A 10，见R89 §1核对，近乎透明）；四角全干的cell不建（R89 P2）。`sub_6F727CA0`的内部判据未展开：若它对有格记录的角点都给出深度，原生干角同样落在LUT[0]，与V3一致；若它按水标志门控，原生干角保留原alpha，全干cell按默认色画出、与陆上影子重叠，这时V3“全干不建”与原生不同。
- 测试：新`TestR89gWaterShadowAlphaDepthLUTOnly`（`water_native_r89g_test.go`）：全局水色alpha取128，水面影子四档alpha按手算深度LUT为156、94、32、10（/255），水面网格同角alpha不同；只置WaterAlpha的记录按陆上影子建满16格，alpha 1，贴地＋1。旧`TestR89WaterShadowMeshAlphaAndPass`（全局alpha 255）照旧通过。
- 缺证请求：`sub_6F727CA0`返回0的条件；v7的来源；`overlay_draw_tileset_grid`里`+0x88`颜色数组何时代替常量色生效（work63 §5的`rec+0x84`对`rec+0x54`代际判断）。

## 7. ubersplat（R78第2条，batch05 §2、batch09 §1）

- 半边长：原`UberSplat_Init`（`0x6F7290B0`）尺寸＝Scale×2；V3 `sceneimport/ground_image_resources.go:306`取Offset＝Scale、Size＝2·Scale。一致。
- 逐cell取Z：原`sub_6F740F10`按128分cell，顶点Z取`CTerrain+0xE4`格记录，与地表chunk同一份；V3 `groundImageMesh`逐cell四角取`state.Point`，与地表网格同源、同对角线。一致。
- +1抬升：保留。原生偏移见§8的冲突（batch09无偏移；work63 type4为0.78）。V3的+1用于避开与地表的深度冲突：贴地图与地表同顶点，但分属`groundimage.vert`与`terrain.vert`两条管线，LEQUAL不保证逐位同深度。`groundImageLift`注释已写明。
- 颜色：原生按起→中→终两段插值；V3静态取Middle（已放置建筑处于中段），不改。
- BlendMode：原生该层没有按记录分支（batch03 §1）。客户端`Splats\UberSplatData.slk`共53行，BlendMode＝1的4行都在`ReplaceableTextures\Splats`下，其余49行为0：

| 行 | 注释 | 贴图 | Scale |
|---|---|---|---|
| THND | ThunderClap | ThunderClapUbersplat | 280 |
| NDGS | DemonGateSplat | DemonGateUberSplat | 375 |
| HFS1 | HumanFlameStrike1 | FlameStrike1 | 300 |
| HFS2 | HumanFlameStrike1 | FlameStrike2 | 300 |

- UnitUI有179行带uberSplat，引用加性行的只有ndmg（demongate→NDGS）；HFS、THND是技能特效，不进静态贴地图。以上由临时只读测试扫描，用后已删。
- V3政策：保持BlendMode＝1加性、其余alpha，静态贴地图里只有Demon Gate加性；R84模型事件UBR读同表、同规则（`sceneimport/event_resources.go:217`）。层8/9/13的D3D9状态静态不可达，等原机抓状态（C14）后统一。不改。

## 8. Z路径冲突（batch09 §1对work63）

- batch09 §1：`sub_6F740F10`顶点Z＝`*(v46+0x18)`，“无额外偏移（不做+20、不做+2.5）”，只给出这一条Z路径。
- work63 `decomp-fill-and-draw.txt` §2（同一函数）：常量高度／贴地分支之后，`flags&0x200`且水系统存在时Z＝max(Z, 水皮＋2)；角点`+12` bit3时Z＋20；最后Z＋`dword_6FB6A680[type]`（type0 1.0、type4 0.78）。
- V3：水皮max与type偏移（统一+1）不动。Z＋20按§2去掉，与两说都不矛盾，因为batch01已证bit3恒0。
- 缺证请求：请研究员对`sub_6F740F10`逐指令列出Z的全部写点，确认`flags&0x200`分支与`dword_6FB6A680`加法是否存在。若以batch09为准，水面影子Z＝max(地,水＋2)与type0的+1都要重新找依据。

## 9. 建筑影子（R78第1条，batch05 §1）

- 原生：纹理与形状是独立记录（`ReplaceableTextures\Shadows\<name>`）；几何由`sub_6F713920`按32单位子格±1 stamp进共享影子图`CTerrain+0x240`，与`shadow_build_map`同图同编码。字节＝min(32·(n+2),0xF0)，n为该子格投射计数，无LUT、无ShadowImageColor。
- V3：建筑影子是独立GroundImage层，颜色取固定bshd单层的shade色（LUT行0索引98，即计数1，R78）。单个建筑影子与原生计数1同档；与树影（固定shade）重叠处，原生累加计数，V3按两层alpha叠加，有小偏差。记录，不改。

## 10. 改动文件

| 域 | 文件 |
|---|---|
| render产品 | `water_color.go`、`water.go`、`ground_water.go`、`ground_image.go`、`local_light.go` |
| render新测 | `water_native_r89g_test.go`、`ground_image_special_r89g_test.go`、`local_light_r89g_test.go` |
| render改测 | `water_color_test.go`、`water_reference_test.go`、`renderer_r5_gpu_test.go`（期望像素与注释） |
| render删测 | `ground_image_special_r89b_test.go`、`ground_image_coverage_r89c_test.go` |
| 文档 | 本文件；`RENDER-BEHAVIOR.md`崖坡、普通水两行；R80 P3，R89 §2与P2，R89b §4.2，R89c §4更正注 |

未碰R86e（`render/terrain.go`、`sceneimport/cliff_textures.go`）与R89f所改测试文件。

## 11. 验证

- `go build ./internal/... ./cmd/...`、`go vet ./internal/render/`通过；改动文件`gofmt -l`无输出。
- 新增4个测试通过。变异检查：采样点改回盒心、影子alpha改回乘全局水色、写alpha改回只看WaterAlpha、恢复Z＋20、水色再乘Object行，五处各还原一次，对应新测试都失败，还原后通过。
- 直接受影响的旧测试（render，非GPU）通过：`TestR5Water*`8条；`TestR14Water*`与`TestR14NativePointRequiredReadsAndPackedXY`共6条；`TestR78GroundImage*`2条；`TestR80LocalLight*`2条；`TestR83CliffLocalLightChunkSlots`、`TestR83GroundImageLocalLightChunkSlots`、`TestR84GroundSplatMeshAtlasDrawAndValidation`；`TestR89Water*`4条；`TestR89d*`2条。
- GPU：只跑期望值被本轮改动的一条，`TERRAIN_V3_GPU_TEST=1`下`TestR5WaterActualVulkanCompositeAndLifetime`通过。`TestR14WaterAuthorActualVulkanStagesActivationAndRecovery`需根预建的GPU目录与SHA，本轮未跑；未设GPU变量时它按设计报“必须显式执行”。
- 未跑整包、race、GPU门全集；未构建EXE，未跑HTTP，未看图。

## 12. 缺口

- 视觉变化只有单测，没有真实图截图：边界与末行末列水面变亮，自定义水色alpha下水上影子变浓。
- 待原生证：§5水面帧内位置与写深度；§6干角判据与v7；§4 LUT写入者与`+0x720`读原语；§8 Z路径；§3 `+0x40/+0x44`含义与1024格缓存。
- 根集中验收：GPU门全集复跑（R5期望值已改）、race、HTTP新帧；施工表、汇总页§0与手册审计M16/M18/M20/M34/M44状态由根更新。
