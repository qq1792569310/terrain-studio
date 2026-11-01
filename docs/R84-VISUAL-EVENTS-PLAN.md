# R84：模型可视事件（MDX EVTS）

起点d29ec07（MAIN，R79合并检查点），分支codex/r84-events；版本由根统一升，本文件不填构建来源。目标是覆盖面优先，视觉大差不差其次：doodad、单位、附件child、岸浪的EVTS键被动画时间越过时，SPN生成一次性子模型，SPL/FPT与UBR画带生命周期的贴地splat。计划与实现在同一检查点保存，尚待根集中验收（race、产品构建、HTTP新帧／PNG）。在验收之前，不能说视觉效果已经画出。

## 1. 范围

mdx编译EVTS定义，可视事件节点并入共同NodePose needed域。sceneimport解析三张Splats表，冷载SPN子模型和splat贴图。app对每个父实例按游标判越键，生成SPN子实例并维护splat生命周期。render新增每帧动态贴地splat列表（`ModelFrameInput.GroundSplats`），复用R78 image层的逐tile贴地网格与`groundimage.frag`。SND等声音事件不渲染。

## 2. 原生证据（只读）

- 分派：`work9_war3exe/game_dll/z11_idecomp_6f760000.txt` 765130按`*(DWORD*)name&0xFFFFFF`取前三字节，区分大小写，第4字节跳过，`name[4:]`为资源ID。各类去向：SPL→7646D0(…,0)；FPT→7646D0(…,1)；SND→6F33B210；SPN→76C710；UBR→764AC0后接76F800(handle,1)；MRF→769380；MRD→7693C0。
- SPL/FPT：762EF0由SplatData行建两段key。key0为[0,Lifespan]，Start→Middle，UV LifespanStart→End，带LifespanRepeat；key1为[Lifespan,Lifespan+Decay]，Middle→End，UV DecayStart→End，带DecayRepeat。另含Scale、BlendMode、Water与Sound。贴图与行列只取INIT行（76C4A0/765660）。7646D0四角为pos±Scale·row0±Scale·row1+2·row2，朝向取父sub_6F1859D0；水面分支与FPT地表门分别是76E630与76E7D0。
- UBR：763420取BirthTime/PauseTime/Decay/Scale/Dir\file与三色，不读BlendMode。
- SPN：76C710读CSpawnModel的Model列建精灵，朝向／缩放取父（6F1859D0/185A40），平移为事件位置，然后播一次。
- 布局：`work15_model_format_engine/docs_source/mdx-format.md` §7.6（KEVT：count＋GlobalSeqId＋count×int32帧，无插值）；贴地网格`work63_ground_image/docs/00-结论汇总.md`（NX=2+⌊W/128⌋，type Z偏移）。
- V2注记（最低优先级）：`terrain-studio-kaiju-v2/internal/terrain/model_events.go`“原ordinary Sprite注册callback；仅ATCH继承同一userdata，PREM/环境/SPN不自动注册”；shoreline归water域。
- 真实1.27客户端探查：529个单位模型中513个带EVTS，键数FPT 835、SND 1001、SPL 926、SPN 161、UBR 93、其它3，GLBS事件0；Stand内只有FPT 10、SND 39。SplatData INIT为16×16 `ReplaceableTextures\Splats\Splat01Mature`；SPN子模型多为PRE2-only单序列NonLooping，少数带GEOS、RIBB或自身EVTS。

## 3. V3政策裁决（未注明者均待原生证）

| # | 裁决 | 依据／状态 |
|---|---|---|
| E1 | 前三字节分派，ID=name[4:]，SLK行按Row精确匹配（不折叠大小写） | 原765130／strncmp |
| E2 | 触发入口：普通对象（Game节点域scalar目录）、附件child、岸浪；PREM粒子子模型与SPN子实例不触发 | V2注记；岸浪按任务要求纳入（V2归water域不注册），缺证2。R79b起SPN子实例自身EVTS展开一层，见[R79b](R79b-SUBMODEL-PLAN.md) |
| E3 | 时间域为当前序列：锚点帧相对Start＋锚点后timeline，NonLooping钳在End，循环展开不取模。新锚点（首见、换序列、seek、换代）窗口为[锚点帧,本次]含端，同锚点为(上次,本次]；每键每帧至多一次，重复键各算一次；GLBS键按该槽已接纳全局帧展开。seek跳过的键不补发 | 缺证1 |
| E4 | 暂停冻结时间轴，窗口为空；暖恢复／重送走reframe只重封帧头，游标与splat只在publishEffects唯一接纳点提交 | 沿R77/R79 reframe |
| E5 | 父隐藏（opacity 0、附件未画、岸浪不可见）时只推进游标不触发，恢复后不补发；父本帧未pose时游标标stale，下次pose只建基线。已生SPN与splat不随父隐藏或移除 | 缺证2 |
| E6 | 事件位置＝节点已接纳世界矩阵·PIVT（同R80局部灯）；SPL/FPT朝向取父实例World X列XY归一，UBR轴对齐；SPN子实例World＝T(位置)·父3×3 | 缺证3 |
| E7 | SPN取SpawnData.slk Model列，接GEOS和／或PRE2子模型；含RIBB或两者皆缺者具名不画；子模型自身EVTS/ATCH/PREM不展开（`eventChild`切断递归）。播默认序列一次，展开时间>End−锚点帧即退休（循环序列同），PRE2随之RetireInstance；队色沿父profile | 缺证4 |
| E8 | SPL/FPT：贴图与行列取INIT行；本行Scale为半边长。格序沿PRE2 stage核first＋⌊count·frac(repeat·t)⌋，末端钳到last，倒序区间反向走格；格行优先、首行在顶。BlendMode=1加性，否则alpha；贴地+2 | 原762EF0；格式与blend缺证5 |
| E9 | UBR：Dir\file、Scale半边长；Birth段Start→Middle，Pause段保Middle，Decay段Middle→End；BlendMode=1加性（原不读该列，沿R78静态外观）；贴地+1 | 原763420；缺证6 |
| E10 | 上限：每Doc活SPN≤128、单帧新生≤32，超出丢弃并计SpawnsDropped；splat≤1000（原池容量），超出逐出最旧并计SplatsEvicted；render另设1024硬门 | V3上限 |
| E11 | 绘制序：地表→崖坡实体→静态ubersplat→动态UBR→动态SPL/FPT→shade→receiver→type0影子→模型 | 缺证6 |
| E12 | 标记：可视事件有消费者后“事件=false”；SND并入“声音”；MRF/MRD等计“其它事件=N” | 任务要求 |
| E13 | 不实现：水面分支（Water别名行、水上单位朝向）、FPT的Terrain.slk footprints地表门、splat Sound列 | 已知缺口；R89已补水面分支与footprints门，Sound列仍缺（见[R89](R89-GROUND-IMAGE-PLAN.md)） |

## 4. 接口

- mdx：`EventDefinition`（Info／Events／Position／Crossed）、`EventKind`、`ClassifyEventName`、`EventWindow`；`GameModelDefinitions.Events`；`compileNodePoseRoots`增eventRoots（hash标签`game-event-needed-v1`，只在Game聚合含可视EVTS时加入，纯声音源原key不变）；预扫报价计EVTS对象与键。
- render：`ModelAsset.Events/EventResources`、`EventResourceBinding`、`EventSplatParams`、`EventUberParams`；`ModelFrameInput.GroundSplats []GroundSplat`进帧摘要；同形状CPU网格沿上一成功帧复用，页几何按网格hash修剪；`groundimage.frag`在params.z=1时按world[2]图集子矩形采样，静态image不变。
- app：`eventState`（游标、SPN、splat、计数）随`effectDocument.events`；`prepareEvents`排在PREM与普通标量之后、局部灯采样之前，并与PREM共享kkwerand事务；`EffectSnapshot.EventSpawns/EventSplats/EventCounters`。

## 5. 改动文件

- mdx：新`events.go`；`game_model_compile.go`、`node_pose.go`、`ribbon_compile.go`。
- render：新`ground_splat.go`；`types.go`、`model_sample.go`、`model_pages.go`、`frame.go`、`model_classic.go`、`model_recovery.go`、`cliff_recovery.go`；`assets/groundimage.frag`＋`.spv`（`glslc --target-env=vulkan1.1`，未改的blight.frag同参复现逐字节一致，spirv-val通过）。
- sceneimport：新`event_resources.go`；`classic_resources.go`、`import.go`、`model_budget.go`、`unit_item_resources.go`（暖恢复登记SPN子模型）、`attachment_resources.go`（事件未就绪不取消岸浪槽资格）。
- app：新`event_runtime.go`；`effect_frame.go`、`effect_resources.go`、`prem_runtime.go`（共享事务`txn`）、`scalar_runtime.go`、`node_runtime.go`、`local_light_runtime.go`、`shore_runtime.go`（派生子实例访问统一为`visitDerivedChildren`）。

## 6. 测试（worktree未提交态）

- 新增8条：mdx `TestR84EventNameDispatch`、`TestR84EventDefinitionCompilePositionAndRoots`、`TestR84EventCrossingKernel`；render `TestR84GroundSplatMeshAtlasDrawAndValidation`；sceneimport `TestR84SceneImportEventResourcesAndMark`、`TestR84SceneImportRealClientEventResources`（设`TERRAIN_V3_R78_GAME_DIRECTORY`，60个带EVTS模型解析SPL 106、FPT 78、UBR 13、SPN 23；唯一未解析为`SPNxHBS0`指向的`HumanBloodSmall0.mdl`在包内缺失）；app `TestR84EventCrossingSpawnSplatPauseSeekHideReframe`、`TestR84EventSplatLifecyclePolicy`。
- 回归：mdx R77/R79/R80，render R77/R78/R79/R80/R3Renderer，sceneimport R77/R78/R79/R80，app R13/R77/R79/R80（设`TERRAIN_V3_R77_INPUT_DIRECTORY`），共49父全部通过，仅GPU门控的R3 Vulkan一条skip。R77 app恢复测试首跑暴露暖恢复漏登记SPN子模型，已修。
- build、gofmt与四包vet通过。另观察到下列失败，均不经R84路径，本次未处理：R30布局门（基线）、R37 `fx_spawn_integrate_and_ribbon_ieee`（PRE2系统NaN，基线状态未确认）、R32/R33/R38/R46（TerrainZFog Style空，同R16基线成因）、R46缺R42 metadata目录、sceneimport R3（基线）。

## 7. 缺证请求

1. CAnimEventObj触发判定（765130上游）：跨键含端与否、一帧跨多圈触发几次、seek后是否补发、GLBS键的时间域。
2. 隐藏或不可见单位是否仍执行事件callback；岸浪／环境精灵是否注册。
3. 7646D0与76C710中sub_6F1859D0/185A40的朝向／缩放来源（实例矩阵还是节点矩阵），以及row0/row1是否含缩放。
4. 76C710“播一次”的实现：所播序列、销毁时机、PRE2/RIBB尾留。
5. CSplatEmitter逐帧更新：两段格序插值（含Repeat）、颜色插值、BlendMode语义、贴地网格与z偏移。
6. 76F800 type4 ubersplat与CSplatEmitter splat的先后、混合与过滤。
7. 76E630水位来源；76E7D0所用Terrain.slk列。R89已按V3政策实现，余项见[R89 §7](R89-GROUND-IMAGE-PLAN.md#7-缺证请求)第6条。

## 8. 已知缺口

- E13三项未实现；SPN子模型的RIBB、ATCH、PREM与自身EVTS不画或不展开；带RIBB的岸浪与附件child不判越键（其时基来自ribbon发布）。
- 帧报价未预扣本帧新生SPN的节点／标量工作（同R79首版），只由事后测量与PRE2系统预算兜底。
- 事件位置用world·PIVT（同R80）；R79 PREM发射点与R77附件取NodeWorld平移列，两种语义不一致，建议根核对。本轮未改。
- 未跑GPU、race、HTTP或产品构建；动态splat未经真实Vulkan与新帧PNG验收。
