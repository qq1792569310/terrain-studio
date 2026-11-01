# R89d：局部灯覆盖补齐（水面受局部灯、崖坡8盏）

2026-11-01。起点MAIN e0c87fd，worktree `tmp/wt/r89-ground-image`，分支`codex/r89d-light-coverage`；版本文件未改，由根统一升。本文件记实现、验证范围、未完成项与缺证项，尚待根集中验收，不预填通过。

## 1. 范围与依据

依据[手册核对](MANUAL-AUDIT-2026-11-01.md) M19、M24、M39与[缺证汇总](NATIVE-EVIDENCE-REQUEST-R78-R90.md) C6、C13。

- 水面：Water.slk `lighting`为真的水型随所在地表chunk受同组局部灯，选灯与衰减同地表。
- 崖坡／ramp：同chunk局部灯上限由4盏改为与地表相同（8减Terrain DNC方向灯数）。
- 不在本轮：chunk选灯采样点（M34）、1024格／8191桶缓存（M35），等原生证，代码保持R80 P3。

## 2. 原生证据（只读，`E:\_Project\war3\war3dll\work37_native_vs_kaiju_render\`）

| 事实 | 来源 |
|---|---|
| 水面draw `sub_6F737960`：顶点色后处理后先调`GxLights_ApplyForTerrainChunk(chunk)`，再设FVF 3、`gx_DrawIndexed13` | `docs/496:263-271`、`docs/521:23-37`（A级） |
| 崖坡与地表同样按chunk调`GxLights_ApplyForTerrainChunk`，每chunk最多8盏 | `docs/496:34-41`、`docs/527:270-279` |
| TerrainLights与UnitLights两套独立；原生水面用哪组未证 | `docs/527:472`（KKWE侧）、主表M39 |
| 水面`gx_DrawIndexed13`第4、5参为常量`{0,0,1}`、步长0；地表同位置传`b+0x18`、步长12。地表第6、7参是常量色步长0，水面是逐顶点色`v9`步长4，可见步长0表示全部顶点共用一值，提示水面法线恒朝上；`gx_DrawIndexed13`各参名称未逐行证 | `docs/521:32-33`对照`docs/496:180`（B级推断） |

## 3. 实现

- 灯表：binding 7同一块PerFlight storage，灯记录区（4096×48B）之后加chunk灯序行区`localLightRowOffset`＝196608，每行16B＝8个16位灯序，与地表push `world[0]`同格式；容量16384行（≥480×480图的14400个chunk），本帧用到的chunk超容时多出的chunk不受局部灯。缓冲共458752B／flight。
- 选灯：`chunkLightWord`复用地表`chunkLightSlots`（chunk盒心、8减Terrain DNC方向灯数），同chunk的地表组、荒芜、shade、崖坡与水面共用一次选择。capture按首次使用序追加行，同帧只增不改，多次capture的上传前缀一致；`appendLocalLightUpload`在灯记录（偏移0）之后另传行区，Revision同为本帧采样序，沿用原整缓冲vertex读屏障。
- push word：低16位为该行在binding 7中的vec4序（12288起），高16位为灯数，0为无灯。崖坡放`state.w`、`material.w`保0，删去`localLightCliffSlots`与`cliffLightWords`；水面放原空的`state.w`（字节28），只在水型`Lighting`为真时写。无灯、关灯或水型lighting为假时两种push都与旧版逐字节相同。
- 水面管线与绑定加binding 7（storage、vertex）；崖坡管线原已有。
- shader：`local_light.glsl`新增`chunkLocalLight(position,n,word)`读行后调原`localLight`；`cliff.vert`以它替换4盏循环，仍在材质乘之前并入光和；`water.vert`在Unit DNC光和后加`chunkLocalLight(position,(0,1,0),state.w)`，仍先求和、乘顶点色后夹。`glslc --target-env=vulkan1.1 -fshader-stage=vert`重编，`spirv-val`通过；HEAD的cliff／water同参重编与旧SPV逐字节一致，含同一include的terrain、model、groundimage重编后SPV不变。

## 4. V3政策，待原生证

| # | 项 | 裁决 |
|---|---|---|
| D1 | 水面DNC组 | 沿Unit DNC（M39未证）；选灯与地表同组同预算（8减Terrain DNC方向灯数）。Unit与Terrain方向灯数不同时，水面方向灯与局部灯合计不等于8；本轮未逐图核两组方向灯数 |
| D2 | 水面局部灯法线 | 常量朝上，同既有DNC项；与§2末行的B级推断一致，未逐行证 |
| D3 | 行容量16384 | 原生无此表，是V3表长上界 |

## 5. 验证（2026-11-01，worktree提交前）

- `go build ./internal/... ./cmd/...`、`go vet ./internal/render/`通过，改动文件`gofmt -l`无输出。
- 新测试：`TestR89dCliffLocalLightRowsMatchTerrain`（九盏同键，崖坡与同chunk地表都取前8盏，同chunk实体与receiver共用一行，行区字节数＝用到的chunk数×16、Revision＝本帧采样序）；`TestR89dWaterLocalLightByLighting`（lighting真：push字节28＝所在chunk行word、2盏；假：字节20、28为0且不传行区；水面管线与绑定有binding 7）。改测试：`TestR83CliffLocalLightChunkSlots`五盏改断言为同chunk 5盏灯序行（原为前4盏）。
- render：新测试与R83、R80、R5水面、R89水面影子／splat、R89c贴地图测试共20条通过，1条GPU门skip。render整包（非GPU，设CONSTRUCTION-PLAN四个冻结预期路径）本改动与HEAD逐条同：各35条失败，全为缺事前冻结预期路径、缺R77输入目录或GPU门未显式启用；本改动多出的只有两条新测试，均通过。
- GPU门（`TERRAIN_V3_GPU_TEST=1`）：`TestR5WaterActualVulkanCompositeAndLifetime`通过（水面新管线布局与SPV）；`TestR6Cliff…`仅“alpha0首组mode0且写Z”一项失败，R7“崖坡恢复终点7B不同”、R10“实际draw没有完整真实登记Ref”失败，三者在HEAD内容上同样失败；R11、R14需根冻结GPU oracle，未跑。
- mdx：`TestR80LocalLightCompileAndSample`、`TestR89cAmbientLiteIsPointLight`通过。sceneimport：`TestR5SceneImportWater*`、`TestR89SceneImport*`共17条通过；`TestR89SceneImportRealClientWaterRows`设`TERRAIN_V3_R78_GAME_DIRECTORY`读真实客户端Water.slk后通过。
- 临时GPU探针（未提交，副本在worktree忽略的`tmp/r89d/`）：R5水面夹具、Unit环境光0、两盏朝下方向局部灯。无灯[0 0 0]，红0.5为[90 0 0]，再加绿1.0为[90 80 0]；行未到位时两槽会都读灯0，应为[180 0 0]。实际GPU按行读到两盏各自的记录。

## 6. 产品截图

[改前](../bin/0.17.52/verification/r89d/r89d-before-dala2-brazier-night.png)／[改后](../bin/0.17.52/verification/r89d/r89d-after-dala2-brazier-night.png)，同目录`summary.json`记相机、EXE与PNG的SHA-256。地图`rpg\0A7FC06D…`（tileset X→XSha，lighting=1），LObz火盆(4576,-1184)立在溪水与崖坡之间，午夜0时、关雾、暂停900ms，1280×780。改前EXE由e0c87fd构建，改后由本提交内容构建。

- 改后溪水与灰色水道整段变亮：按改前图蓝色占优像素近似水面，其中85%有变化，平均约+15／+16／+11（RGB）；溪边崖面也变亮（崖坡由4盏增到最多8盏）；地表与道路不变。火盆、火阱与喷泉粒子的形状两图不同，是PRE2按GetTickCount种子随机，与本轮无关。
- 整段水面而不只火盆旁变亮：选灯没有距离门（R80 P3），该图全图34个LITE对象，每个chunk都分到按键最强的几盏，水面从此与同chunk地表受同一组灯。
- 选机位时另截了几张探索图（`bin/0.17.52/r89d-light-coverage/explore/`），未放进验证目录。DotA的湖不能用：DotA tileset C对应CSha，lighting=0，本轮对它无变化。Water.slk中lighting为0的只有DSha、CSha、GSha。

## 7. 未完成项

- 根集中验收（race、HTTP新帧与保存冷开）未做。施工表、缺证汇总C6／C13与R89d行由根并入时更新。
- 测试辅助`r3GPUObserver`对每个上传加读回，局部灯缓冲没有transfer-source用途，读回报错；现有GPU门都不带局部灯，所以不受影响。若根以后加带局部灯的GPU门，需给该缓冲加transfer-source用途或不挂读回。

## 8. 缺证请求

1. 水面DNC组（M39）：`sub_6F737960`的DIP时启用了哪些灯、D3DRS_AMBIENT取Terrain还是Unit组；Frida记SetLight／LightEnable／SetRenderState，或原机同图截图对照（F或A）。
2. 水面法线：`gx_DrawIndexed13`第4、5参是否为法线流与步长；水面传常量`{0,0,1}`、步长0时是否全部顶点同一法线（IDA逐行，或F记SetFVF与顶点流）。
3. M34、M35见[手册核对](MANUAL-AUDIT-2026-11-01.md)与R89c缺证，本轮不另提。
