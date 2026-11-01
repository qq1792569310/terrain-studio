# R80：模型LITE一般局部灯

2026-11-01。起点4fd30cd（R77实现检查点）clean，worktree `tmp/wt/r80-lights`；版本文件未改，由根统一升。本文件与实现同一检查点保存，尚待根集中验收，不预填通过。

## 1. 范围

覆盖全面第一、视觉大差不差第二。普通Game模型（doodad、单位物品、附件子模型、岸浪派生）的LITE节点按实例共同NodePose逐帧采样，作为点光或方向光照亮附近经典模型GEOS与地表（ground、shade叠层、荒芜）。DNC两槽日时光（R70／R73）原样保留并先占设备灯槽。不扩PRE2、RIBB、水、cliff受光，不另造选灯框架。

## 2. 原生证据（只读，`E:\_Project\war3\war3dll\work37_native_vs_kaiju_render\`）

| 事实 | 来源 |
|---|---|
| CLight环境灯、模型LITE、DNC三供给者共用44B GxuLight池；`0CC650`衰减→每桶最大堆取前N→≤8个D3D槽，余槽显式禁用 | `docs/375` §0、§3 |
| `0CC650`位置实参=局部点经48B矩阵（含平移）世界化；gate(+4)=0不衰减；(0,0,1)哨兵整条跳过；键=`rec+0x20/(d²·quad+d·lin+1)+rec+0x1C` | `docs/377` B1 |
| LITE只供7个轨块；Type、AttenuationStart、AttenuationEnd无reader进44B | `docs/377` B2 |
| 系数`0E3440(0,0x3a03126f)`：linear 0、quadratic≈0.0005，全部灯共用 | `docs/377` B1、`V3-0.17.46` §2 |
| D3DLIGHT9：gate?POINT:DIRECTIONAL；Range 10000、Falloff 1、A0 1、A1/A2取全局 | `docs/293` §1—§3 |
| SetLight/LightEnable双层缓存，8灯（vt 0xCC/0xD4） | `docs/292` |
| `77F2D0`：KLAV门Type；两组RGB字节clamp01·255+512截断；两强度只夹下界 | `docs/370` A5 |
| 强度落点按原始转储：desc+0x134→rec+0x20、desc+0x16C→rec+0x1C（`docs/370` A5.2伪码两者写反，以转储为准）；结合容器序与V3 DNC已审读口，推定0x134=KLAI、0x16C=KLBI，即键=KLAI/den+KLBI（B级） | `evidence/r69/a-dnc-callbacks-and-light-record.txt` 77F250 |
| KKWE域地表：`0x5E5590→0x697180(8,chunkCenter)`按chunk中心选近灯，地表LIGHTING=1，Terrain/Unit分槽 | `work18_boundary_oracle/native-ground-contract.md` Normal Pass |

## 3. V3政策裁决（待原生证）

| # | 项 | 裁决 |
|---|---|---|
| P1 | gate(+4)来源 | 普通模型LITE的`+4`写入者未证（DNC路径从不置）。按源Type：0(Omni)=点光衰减；1/2=无衰减方向光，方向取节点-Z世界轴归一。客户端MPQ只读统计：250条LITE中普通doodad、单位、建筑、技能全为Type 0，Type 1/2只见于DNC、天空、UI及1个过场doodad。R89c起改为不论Type一律点光衰减，见[R89c](R89c-VISUAL-PASS-PLAN.md) |
| P2 | 与DNC并存 | 每个接收者8槽先扣对应DNC槽（模型Unit、地表Terrain）的方向灯数，其余按原键给局部灯；方向族优先、同键保采样序 |
| P3 | 选灯粒度 | 原生按1024格／8191桶首查询缓存；V3按接收者自身点求选：模型取实例世界包围盒中心，地表取4×4格chunk盒心（同KKWE chunk中心）。只在>8盏竞争时边缘取舍不同。R89g起地表改取chunk起始角点XY（Game `terrain_chunk_init_rec`，batch01 #4），见[R89g](R89g-NATIVE-INTAKE-PLAN.md) §3 |
| P4 | 受光范围 | 经典模型GEOS（普通、派生、附件）与地表ground、shade叠层、荒芜；cliff、水、PRE2、RIBB不受局部灯。R83看图后改：cliff／ramp与贴地图（ubersplat、type0影子）随所在chunk受同组局部灯，见[R83](R83-VISUAL-CHECK.md)。“水不受局部灯”：KKWE侧，Game结论不同，R89d已按Game改，Water.slk lighting为真的水型随所在chunk受同组局部灯；崖坡上限同地表8盏，见[R89d](R89d-LIGHT-COVERAGE-PLAN.md)（手册核对M19、M24、M40） |
| P5 | 采样 | 逐帧无状态：KLAV缺轨或窗空按1（同R77 KATV），色与强度缺键回静态值（原生窗空保旧record值）。可见性<=0或实例opacity 0的灯不发布；屏外实例照常发布 |
| P6 | 非有限 | Game节点算术在billboard父下可合法产出NaN世界（`VoodooAura.mdx`实测），该灯不发布，不拖垮整帧 |
| P7 | 光学 | per-vertex D3D固定功能：点光`1/(1+0.0005·d²)`、d>10000截断，ambient与diffuse同乘衰减，N·L不另归一。模型局部项并入同一光和后乘材质再夹[0,1]；地表在DNC结果上加局部项再夹。AttenuationStart/End不使用 |
| P8 | 纯灯源模型 | 无GEOS/PRE2/RIBB/ATCH的纯LITE模型仍ErrNoGeometry；客户端仅DNC源属此类，走R73专用入口 |

## 4. 数据流

- mdx：`GameModelDefinitions.Lights *LocalLightDefinition`（`LocalLightCompilerABI=1`）。聚合入口把LITE节点及祖先并入共同needed，key加`game-local-light-needed-v1`与源序节点；无LITE、DNC和独立Game/Legacy入口原key保持（R30同800表示不重键）。`Sample(*NodePoseResult) ([]LocalLightSample, error)`只借同源已接纳pose；`SampleQuote()`。
- sceneimport：Game聚合结果写`ModelAsset.Lights`、canonical追加Key/ABI、body cache与模型预算；`附带消费者未实现`的局部灯只在`d.LocalLights && Lights==nil`（Legacy）时标记。
- app：`publishEffects`在普通标量后、接纳前调用`sampleLocalLights(scalarObjects, derived)`；普通按slot序、派生按原提交序；XYZ→XZY一次；`ModelFrameInput.LocalLights`。重送沿旧bundle正文；报价并入`scalarFrameQuote`，冷账并入`effectColdCounter`。
- render：`PrepareModelFrame`冻结`localLightFrame`（≤4096盏，每盏48B），全部GEOS收齐后按实例预选，模型摘要追加`local-lights/1`与灯表。capture把灯表前缀上传renderer自有PerFlight storage（binding 7，地表与模型同号）；模型push `source.w`=灯数、`reserved`=8个16位索引；地表push原不读的`world[0]`=索引、`world[1].x`=数量。无灯或关灯时push同旧值、不上传。
- shader：新`local_light.glsl`；改`terrain.vert`、`model.vert`，按`glslc --target-env=vulkan1.1`重编（未改shader重编逐字节同旧SPV），`spirv-val`通过；其余SPV未变。

暖恢复与Doc关闭：LITE定义随ModelAsset冷常驻，catalog hash追加`local-lights/1`；灯值每帧由已接纳pose重算，不新增运行态、clock或hint，沿现模型运行态，不另退休。Save无新写集。

## 5. 改动文件

- 新增：`internal/war3/mdx/local_light.go`、`internal/app/local_light_runtime.go`、`internal/render/local_light.go`、`internal/render/assets/local_light.glsl`、本文件；测试`internal/war3/mdx/local_light_r80_test.go`、`internal/render/local_light_r80_test.go`、`internal/app/local_light_runtime_r80_test.go`。
- 修改：mdx `game_model_compile.go`、`node_pose.go`；sceneimport `classic_resources.go`、`model_budget.go`；app `effect_frame.go`（接线5行）、`scalar_runtime.go`、`effect_resources.go`；render `types.go`、`model_sample.go`、`model_pages.go`、`resources.go`、`renderer.go`、`frame.go`（2行）、`blight_frame.go`（1行）、`model.go`、`model_recovery.go`、`renderer_test.go`（地表布局断言加binding 7）、`assets/terrain.vert(.spv)`、`assets/model.vert(.spv)`。

## 6. 验证（2026-11-01，worktree未提交态）

- 新测试通过：mdx `TestR80LocalLightCompileAndSample`；render `TestR80LocalLightSelectionRule`、`TestR80LocalLightPacketModelAndTerrain`；app `TestR80LocalLightRuntimeSampling`。
- 直接旧父通过：render `TestRenderer*`、`TestR3RendererPages*`、`TestR5Water*`、`TestR7BlightSampling…`、`TestR3RendererRecoveryCold…`、`TestR31…`、`TestR77RendererAttachment…`、`TestR70/R73/R67`，及shadow_bitmap、terrain_edit_pipeline、blight/cliff lifecycle、blight_brush_delta、model_classic各文件全部父；mdx R77三父、R46两父、`TestR73DNCGame`、R70；sceneimport R77、R75、R16；app R77、R16两父、R73。冻结expected按测试的相对路径复制到worktree忽略的`tmp/`，R77输入取`bin/0.17.51/acceptance/r77-attachment-input-r0`。
- 既有失败：mdx `TestR30…/identity_snapshot_and_layout_budget`的ClassicDefinition布局断言（568≠560），R77提交说明已记HEAD同样失败，非本轮。R76 mdx父需`TERRAIN_V3_R76_INPUT_DIRECTORY`，未跑。
- 客户端资源只读统计（`tmp/r80scan`，`D:\dzclient\...\*.mpq`）：243条LITE行经真实聚合编译与Stand首帧采样0失败；TorchHumanOmni I=10、Firepot I=10、brazierOmni动画强度、LanternPost0 I=11。
- 未跑：GPU像素、race、产品构建、HTTP新帧与保存冷开（根集中验收）。

## 7. 合并注意

r79-prem并行改同处：`compileNodePoseRoots`第12参数、`GameModelDefinitions`、`consumerBytes[4]`、classic_resources多值赋值与未实现标记行、render `ModelAsset`。合并时两组根并列（premRoots、lightRoots），`consumerBytes`扩为6，标记条件同时用`d.PREM && prem == nil`与`d.LocalLights && lights == nil`。PREM粒子子模型若要作光源，须在`sampleLocalLights`前并入`derived`；作为受光者不受顺序影响。

## 8. 缺证请求

1. 普通模型LITE实例44B记录`+4`门控的写入者（CAnimLightObj实例化或`6F13D9C0`族）及其与LITE Type的关系。
2. KKWE `0x697180`与Game `0CC650`选灯池：DNC Terrain/Unit灯与模型LITE是否同堆排序；ambient型DNC记录是否占设备槽。
3. KKWE `0x5E5590`chunk选灯后，cliff（`0x5806F0`）与shade overlay（`0x562430`）是否沿用最后一次选择。
4. 模型LITE在实例屏外剔除或opacity 0时是否仍入44B池（`77F2D0`调用是否受实例可见性门控）。
