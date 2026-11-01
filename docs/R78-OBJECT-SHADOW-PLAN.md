# R78：type0对象影子与建筑ubersplat

2026-11-01。分支codex/r78-shadow，基于4fd30cd。计划与实现同一检查点保存；实际阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 1. 范围

只读单位目录（R75）中已Ready的单位、建筑、地上物品画贴地影子；建筑画ubersplat地面贴花。二者都是贴地image层：逐128单位tile取地形角点、随地形局部编辑重建，不进影子checkpoint或保存写集。DOO doodad／destructible的固定bshd位图（`shadow_bitmap.go`／`terrain_shade.go`）语义不变。`capabilities.go:279`的“固定bshd接收域尚未支持”编辑门属编辑阶段，本轮不改。

## 2. 原生证据

- [work37 docs/383](../../../war3dll/work37_native_vs_kaiju_render/docs/383-R79-对象影子真身-地形image-type0.md)：对象影子＝CTerrain image记录type0。`sub_6F64C1E0`非建筑取unitShadow＋shadowW/H（尺寸）＋shadowX/Y（原点），建筑取buildingShadow走`sub_6F76D720`；物品`sub_6F638C20`走`[Misc]ItemShadowFile/ItemShadowOffset/ItemShadowSize`；type0补`ReplaceableTextures\Shadows\`前缀；覆盖NX=2+⌊|W|/128⌋。
- [work63 00-结论汇总](../../../war3dll/work63_ground_image/docs/00-结论汇总.md)：逐tile角点贴地、UV线性外推、type0 Z偏移+1、type0色＝全局ShadowImageColor×image色、地形变化矩形置脏。
- [docs/382](../../../war3dll/work37_native_vs_kaiju_render/docs/382-R78-固定bshd接收域的原生形态.md)的texel位图结论已由383 §7作废，本轮不采用。
- 本轮只读客户端核对（非原PE取证）：`[FogOfWar]ShadowImageColor=170,0,0,0`；`Units\MiscData.txt [Misc] ItemShadowFile=Shadow、Size=120,120、Offset=50,50`；UnitMetaData字段ubdg／ushu／ushb／ushw／ushh／ushx／ushy／ushr／uubs；建筑影子贴图为9×9／13×13／18×18带红anchor的bshd同型掩码，Shadow.blp为64×64软alpha。

## 3. 裁决

原生已证：
- 来源分开：UnitBalance `isbldg`（物编ubdg）为真只取buildingShadow，否则只取unitShadow＋shadowW/H/X/Y；物品只读`[Misc]`，不读unit profile。名字补`ReplaceableTextures\Shadows\`，扩展名按纹理工厂先.tga后.blp。
- 网格：起始tile＝⌊(Min−地图原点)/128⌋，覆盖NX×NY个tile后裁到地图；每cell四角取`State.Point`，与地表同对角线；UV＝图像矩形映射[0,1]×[1,0]并外推；type0抬+1。
- 颜色：单位／物品影子＝ShadowImageColor（image色默认白）。
- 地形编辑：只重建与实际变化cell（ChangedSurfaceCells、净变化点及PointNormals相邻cell）相交的记录。

V3政策，待原生证：
- 建筑影子：按固定bshd同解码（alpha>128、底行优先红anchor），每texel 32单位，anchor落`trunc((pos−原点)/32)`；掩码外加1px透明边、线性过滤成软边；颜色取固定bshd单层的shade色（LUT行0索引98，即FoggedTerrain插值，实际客户端约RGBA 12,12,24,130）。
- ubersplat：建筑才画；`UberSplatData.slk`按uberSplat列选行，贴图`Dir\file`，Scale为半边长（矩形pos±Scale），BlendMode 1加性、其余alpha，静态取Middle RGBA；不做出生／暂停／衰减。抬升同type0的+1。
- HP0单位（死亡预览）不留影子／ubersplat。
- shadowOnWater的第二张水面影子未实现，水下仍是陆地影子，由水面覆盖。R89起已画，画在模型批之后，见[R89](R89-GROUND-IMAGE-PLAN.md)。
- 图像矩形外的外圈片元直接丢弃，不依赖边缘texel透明；对原图（透明边）结果相同。
- 次序：地表→荒芜→崖坡→ubersplat→固定shade→崖坡receiver→type0影子→模型／水队列。光照与雾沿地表vertex，加性雾向黑收敛；R83起另取中心cell所在chunk的局部灯（见[R83](R83-VISUAL-CHECK.md)）。

## 4. 生命周期与保存

冷目录`UnitItemCatalog.GroundImages`按原ordinal冻结，暖恢复共享同一目录与纹理，不重读。`prepareUnitItemObjects`末按真实地图原点生成`InitialScene.GroundImages`，未画项具名进`Scene.Unsupported`（明确缺失与坏读分开）。renderer在Open按当前终态地形一次建全部网格，Apply（普通与调度两路）在发布前创建全部候选几何，失败整批退休、不发布；成功后旧几何进pendingRetire。不入FixedShadowState、tail或任何writer；作者／Undo／Redo均经Apply自然重建。`render.Status.GroundImages`给目录与上次重建计数。

附带修复：`slk.Parse`对省略X的C记录沿用上一记录列（SYLK语义）。本图`Splats\UberSplatData.slk`覆盖表行首记录只写Y，旧实现丢弃整行首列致HSMA等行缺失；客户端所有已用SLK与本图其它覆盖表的无X记录计数为0，只有不被V3读取的`T_SpawnData.slk`另含2条。

## 5. 缺证请求

1. `sub_6F76D720(name,&pos,1)`→`sub_6F713B20`→`sub_6F713920`：建筑影子是写入共享影子图还是独立image记录；尺寸、anchor、32单位texel与颜色（shade LUT或ShadowImageColor）各取自哪里；第三参1的语义。
2. ubersplat运行时创建链：Scale是半边长还是全边长；是否贴地逐tile网格及Z偏移；BlendMode 0/1/2对应的D3D9混合；建成后颜色取middle还是end；pause／decay是否对已放置建筑生效；非建筑单位的uberSplat是否创建。
3. image层8/9/13的D3D9状态（ALPHATEST／ALPHAREF／SRCBLEND／ADDRESSU/V），即work63 §9-1；V3现假设alpha混合、不写深度、LEQUAL。
4. shadowOnWater第二张影子的aboveWater两位语义与绘制位置（work63 §9-4）。R89已按V3政策实现，余项见[R89 §7](R89-GROUND-IMAGE-PLAN.md#7-缺证请求)。
5. HP0／死亡单位是否保留影子与ubersplat；影子尺寸是否乘摆放或定义scale（V3现不乘）。

## 6. 改动文件

| 域 | 文件 |
|---|---|
| render新 | `internal/render/ground_image.go`、`assets/groundimage.frag`＋`.spv`（glslc --target-env=vulkan1.1，同参复现既有blight.spv逐字节一致） |
| render接线 | `types.go`（InitialScene／Status各一字段）、`renderer.go`（Open一次建、普通Apply计划／提交）、`terrain_schedule.go`（调度Apply计划／提交）、`resources.go`（两条管线）、`frame.go`（两处绘制点） |
| sceneimport新 | `internal/sceneimport/ground_image_resources.go` |
| sceneimport接线 | `unit_item_resources.go`（目录字段、冷路解析、对象后生成、同目录比较）、`model_budget.go`（目录计账） |
| 解析修复 | `internal/war3/slk/slk.go` |
| 测试 | `internal/render/ground_image_r78_test.go`、`internal/sceneimport/ground_image_resources_r78_test.go`、`internal/war3/slk/carry_r78_test.go` |

## 7. 测试

新测试：TestR78GroundImageMeshDrawOrderAndLocalRebuild（管线状态、tile覆盖与裁剪、贴地高度与UV外推、帧序、失败注入不发布、局部重建与远处不动）；TestR78GroundImageScheduledHeightRebuild（调度路径作者高度＋维护后重建）；TestR78SceneImportObjectShadowsAndUberSplat（三来源分开、建筑掩码与anchor、ubersplat行、物品[Misc]、缺图具名、HP0、暖恢复同目录、冷开相等）；TestR78SceneImportRealClientShadowRows（设`TERRAIN_V3_R78_GAME_DIRECTORY`时核真实hfoo／ShadowHouse／HSMA／ItemShadow行）；TestR78ParseCarriesColumnAcrossRecords。

直接受影响旧测试：render的SingleSamplerBindings、ApplyAtomicLocalAndWarmAssets、ViewFailureRetirementAndClose、R2ShadowBitmapFailureFreezeAndRetirement、R77RendererAttachmentSourceRecoveryAndDraw、R18HeightPathingScopeRecoveryAndOldFlight、R11TerrainSchedulePhysicalResidencyAndDirtyLifecycle；sceneimport的R75UnitItemPreview、R77AttachmentClosure（真实R77地图）；app的R75两父、R77AttachmentNestedLifecycleAndRecovery（含Save与新Doc冷建）；slk整包。R77真实地图冷准备得191张贴地图（单位影子13、建筑影子91、ubersplat 87），全部可画。

## 8. 已知缺口

- 水面影子（shadowOnWater）未画。R89已补，见[R89](R89-GROUND-IMAGE-PLAN.md)。
- 贴地图不进帧Receipt的独立哈希；身份随作者Revision。
- 调度Apply的`QuoteTerrainApply`未计入贴地图局部重建工作区；sceneimport纹理未入模型冷账。
- 未做race、GPU实画、产品构建或HTTP新帧／保存冷开验收。
