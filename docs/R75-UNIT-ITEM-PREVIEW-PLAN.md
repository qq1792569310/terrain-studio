# R75：单位与地上物品只读预览完整计划

2026-10-31。根绑定起点`31a5ca440767287a2e29e84dfd2278f4cc29a069` clean，目标`0.17.49`；实际产品仍为.48、构建来源535a5e8，见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。本模块已获[31路径整批批准](../tmp/r75-unit-item-preview-20261031/root/batch-approval-r0.json)，完整实施中，尚待集中验收。计划与完整实现同一检查点，不单独先提交计划，不预填.49实际构建或运行通过。

## 1. 覆盖目标与实际输入

渲染覆盖全面第一，视觉大体接近第二，细微可略；先渲染后KKWE真实编辑。本轮将真实地图经典`war3mapUnits.doo`中的固定单位（含英雄／建筑）及地上item接入现主mesh／动画／PRE2／RIBB，再闭合局部地形World、Undo／Redo、暖尾、Save原成员保全及新PID冷建。只读显示目录独立于可编辑DOO，不增加单位编辑、导航／单位阻挡、JASS／VM、脚本spawn、库存／掉落展开、随机实例生成、type0影子或PREM。

按[A解码与句柄计划](../tmp/r75-unit-item-preview-20261031/a/placement-plan-r0.md)、[B实际消费者计划](../tmp/r75-unit-item-preview-20261031/b/render-plan-r0.md)、[C宿主计划](../tmp/r75-unit-item-preview-20261031/c/host-plan-r0.md)实施；研究d357229d的R93／R94静态纠错不增加本轮共同前置。

根已[只读提取实际DotA成员](../tmp/r75-unit-item-preview-20261031/root/real-map-intake-r0.json)：原图9862152B，units17229B、W3do8/11头声明155条，w3u286223B、w3t89999B、W3E116564B。这里只证真实成员／头及源size／mtime保持，**155不是已解码、Ready或实际显示数**。后续分别记录成功typed总条数、Ready／未显数及原因；受控GPU三实例与复杂地图目录分层，不互代。

## 2. 唯一冷解码与稳定显示身份

`units.Parse([]byte) (*units.File,error)`只读一次经典TFT8/11、无skin扩展的成员，File拥有按原序的值型Placements；保Ordinal、TypeID、variation、原XYZ／弧度／三轴scale、flags、owner、HP、custom color、creation及RandomMode。变长掉落／库存／技能／随机段仅限界跳过，不生成实体；dynamic尾位置由真实扫描得到，恰好耗尽文件。原creation允许负／重复，不作对象身份；结构／消费坐标坏值返回nil与具名错误，不发布半File，不增加writer。

同Doc首次准备按map-only Size／Read→Parse，明确缺失才空目录，坏读／坏布局不降成缺失或客户端回退。成功目录冻结持有，ordinary tick、地形作者、Undo／Redo及同Doc恢复均不重读／Parse；新Doc／新PID再冷建一次。

Document复用现DOO槽尾的两方法：`DisplayHandlesReserveBytes(count int) (uint64,error)`及`ReserveDisplayHandles(count int) ([]editdoc.Handle,error)`。count为全部原ordinal数，含marker／未Ready条；首次count固定，同count复用只读memo、不同count拒绝，count0亦记预留。尾槽全零、不alive、不进free／作者查询／history／Save；对应Handle的Generation为1，后继DOO新增越过预留段，原DOO句柄／creation／order／文件不重映射。同Doc内稳定，新Doc不承诺相同绝对Slot。

C按报价→现modelBank workspace hold→Reserve串行接入，hold保持到原冷准备退出／成本交接；不在Reserve返回立即释放仍存活信用。Doc成本仅增加本模块固定预留槽正文与memo；C不将它再记模型retained／cold visitor，不扩原DOO slots／free或历史预算审计。typed File、目录、颜色绑定和World镜像分别沿现真实owned roots／冷收据／局部及恢复workspace计量，不新建quota框架。

## 3. 资源、颜色与World合同

`Prepared.UnitItems *UnitItemCatalog`为冻结File／Handles／Entries／Cells／Sources；Entries与原Placements同长同序，未Ready／marker保原因。`Prepared.UnitItemObjects []render.Object`是独占当前World镜像，与冷Scene.Objects不同backing；DOO对象先、单位按ordinal追加。唯一纯组装入口为`UnitItemObjectFor(*Prepared,uint32,*cliff.State,water.GroundView) (render.Object,string,error)`，只消费已解目录与同版真实surface，不I/O／Parse／编译。

| 项目 | 本版明确政策 |
|---|---|
| 类别与字段 | UnitData／ItemData精确FourCC分类，w3u／w3t的BaseID与最近父链覆盖；unit模型／缩放／RGB／颜色来自UnitUI，移动高度来自UnitData，animProps沿六族UnitFunc与物编；item模型／缩放／RGB沿ItemData与w3t，不按ID大小写猜类 |
| 来源边界 | 地图同名SLK／TXT优先，明确缺失才客户端；坏地图覆盖不退下层。可选缺省scale1／RGB255／高度0／无animProps，显式坏值不当缺省；单条无法分类／模型未显保原ordinal与原因，不造替身 |
| 固定与占位 | `sloc/uDNR/bDNR`按精确ID作标记，不展开随机；不单凭RandomMode=0隐藏固定类型，库存／掉落不算地上item |
| 有效色 | 摆放CustomColor0..11优先，其次类型customTeamColor启用且teamColor0..11，最后owner0..11；owner12..15及越界兼容用中立12并记原因。item不按owner造单位色；其实际replaceable用固定中立色 |
| 三绑定 | 同有效色接主mesh TEXS、PRE2各真实ReplaceableID／TEXS要求、RIBB各源层的TeamColorNN／TeamGlowNN；显式profile替换优先。实际replaceable1／2不被非空TEXS.Path屏蔽，PRE2 own0先继承TEXS标识再应用同色；真`.tga`优先同stem`.blp`，不伪装格式 |
| 共享与身份 | 两色共享不可变Definition／NodePose／PRE2／Ribbon及RuntimeSourceKey；颜色绑定view的SourceKey／实际绑定区分，旧未设色声明及key保持。不同AssetKey可能各有GPU几何，不新建renderer去重／材质覆写接口 |
| 位置 | 原XY／rotation／三轴scale×类型scale，经现P*W*P一次Y-up转换。地面unit／建筑／item取当前surface地高；fly／hover取地／静水较高基面加max(0,moveHeight,moveFloor)，float／amph取地／有效静水较高基面；未知moveType按地面并说明 |
| 原Z与动作 | 原Z保来源，不再叠地高／飞高；无地表／图外用原Z并说明。按源Stand及animProps选最早匹配序列；HP0优先Death，同属性无匹配则可见默认并记限制。沿源nonloop，不建死亡状态机 |

颜色、高度和可见fallback是本版V3预览政策，不冒Game所有运行分支真值。常规World更新保Asset／SourceKey及既有动画／FX锚；不因地形变化重编模型或重生随机原型。PREM／附件／局部灯等附带消费者仍按实际未实现原因分列，主mesh Ready不代表整效果完成。

## 4. 作者派生、分页、暖恢复与保存

沿原HTTP／MCP FIFO作者→TerrainPlan／ChangeSet→bridgeDelta。按catalog.Cells命中ChangedSurfaceCells及必要水邻域，使用Plan.AfterSurface／同来源After GroundView，只给实际变Z条目追加Position ObjectUpdate及对应ObjectEvent；不全场景重建，不造单位作者历史。clock.plan及maintainEffects消费同更新，renderer.Apply成功后才发布当前unit镜像；失败保作者、错误、旧镜像及原尾，不把旧帧标新revision。

同Doc PrepareRecovery复用冻结File／catalog和真实资源；clone旧World镜像后沿原有序renderTail逐条同桥重放，最终核fresh目录／World。时钟沿原clone／checkpoint保持，不重选冷动作，不另建unit恢复队列。

只读观察沿现`/v1/playback`分页：PlaybackObject可选`UnitItem`，纯值给Ordinal、TypeID、Kind（unit／item）、Owner、EffectiveColor、OriginalZ及当前Y-up World；DOO为nil且omitempty，未Ready不造clock。保原Doc／Revision／Simulation／mirror门与128条上限，不新route或编辑API。原typed目录总数是覆盖分母，playback.Total不能替代它。

Save仅沿实际作者W3E／DOO／WPM写集，units／w3u／w3t、SLK／TXT、模型／纹理及未消费变长段从原包完整保全，不Build／重编号单位文件。新PID开唯一Save副本重新Parse／预留／组装；按ordinal／TypeID／类别／来源／颜色／World比较，不跨Doc比较绝对Slot或继承旧时钟。

## 5. 已授31路径与集中验证

| owner | 完整白名单 |
|---|---|
| A6 | `internal/war3/units/units.go`、`units_test.go`、`testdata/classic-8-11.doo`；`internal/editdoc/document.go`、`cliff_rules.go`、`display_handles_test.go` |
| B4 | `internal/render/unit_item_preview_r75_test.go`、`unit_item_preview_r75_gpu_test.go`；`scripts/build.ps1`、`build/windows/version.rc` |
| C15 | `internal/sceneimport/import.go`、`unit_item_resources.go`、`classic_resources.go`、`pre2_resources.go`、`ribbon_resources.go`、`model_budget.go`、`resources.go`、`unit_item_resources_r75_test.go`；`internal/app/unit_item_preview.go`、`deltas.go`、`recovery.go`、`types.go`仅Version.49、`playback_types.go`、`playback_query.go`、`unit_item_preview_r75_test.go` |
| 正式6稿 | 本文件、`docs/INTERFACES.md`、`docs/RENDER-BEHAVIOR.md`、`docs/EDIT-SAVE-DEPENDENCIES.md`、`docs/CONSTRUCTION-PLAN.md`、`README.md` |

拟CPU／fresh race均5包12完整父主＝7新＋5直接旧，**不选择旧子集**；实际子项与终态按源和执行记录收集，不预填0子或通过数。各包选择如下：

| 包 | 完整主名 |
|---|---|
| `internal/war3/units` | TestParseClassicPlacements；TestParseRejectsMalformedClassic |
| `internal/editdoc` | TestReserveDisplayHandlesStayOutsideAuthorState；TestResidentHistoryStableHandlesAndSpatialBuckets |
| `internal/sceneimport` | TestR75SceneImportUnitItemPreview；TestR3SceneImportLogicalSourcesKeepEncounterOrderAndRecoverCatalog；TestR13PureEffectsEmitterTexturesRuntimeSourceAndMeshReplacement；TestR16SceneImportRibbonLayersReplacementMipsAndSourceIdentity |
| `internal/app` | TestR75UnitItemGroundedLifecycle；TestR75UnitItemWarmRecoveryAndSave；TestR3ControllerModelRecoveryPreservesClockAndWholeTail |
| `internal/render` | TestR75UnitItemRenderConsumers |

每包每模式一次编译，函数总预算CPU180秒／fresh race600秒，编译另记；不扩历史预算审计／整仓／FW／无关旧矩阵。GPU另一个主TestR75UnitItemGPU，1scene／1copy／4点／180秒。复用现入口的成本低于另建工具框架，owner不自行执行。

## 6. 独立GPU与真实地图HTTP分层门

首份[事前表r0](../tmp/r75-unit-item-preview-20261031/b/gpu-expected-r0.json)6684B／UTC ticks639290204495441310及[path-only r1](../tmp/r75-unit-item-preview-20261031/b/gpu-expected-r1.json)6684B／UTC ticks639290214267388830均保形成时原件。r0发生[工具名称装配失败](../tmp/r75-unit-item-preview-20261031/root/gpu-input-generation-failure-r0.json)，r1在产品／测试前因多余缩容调用[再次生成失败](../tmp/r75-unit-item-preview-20261031/root/gpu-input-generation-failure-r1.json)；均为输入工具层，不记产品函数失败，原工具／表／失败产物保留，最终验收再分层记录。

当前唯一待验入口为[path-only r2表](../tmp/r75-unit-item-preview-20261031/b/gpu-expected-r2.json)，6684B／UTC ticks639290219482174009，fixtureMap为`bin/0.17.49/acceptance/r75-gpu-input-r2/r75-unit-item-gpu.w3x`；仅路径数字变动，模型／数值／颜色／几何／控点gold原字节保持，不回填got。policy仍为r75-unit-item-preview-independent-r0，沿`TERRAIN_V3_R75_EXPECTED_PATH`指定r2。根已实际[生成](../tmp/r75-unit-item-preview-20261031/a/gpu-input-generation-r2.json)并[独立审计](../tmp/r75-unit-item-preview-20261031/a/gpu-input-audit-before-r2.json)passed：受控图38成员／512B前缀、3条原unit记录／DOO0、WPM1040B／SHD1024B；这不是复杂地图155条的显示数，也不是本轮产品／函数通过。

根[几何复核](../tmp/r75-unit-item-preview-20261031/root/geometry-review-r0.json)沿r0保持，属于标准算术／来源静态审，无需因路径变动重推，不是GPU运行。合法9×9受控输入的两个同源unit owner0／1和一地上item须由公开Open→Prepare得到，不能手填Object。真TeamColor00／01 TGA为红／蓝，item白，实际Unshaded／Unfogged层；本小源无PRE2／RIBB，三组FX绑定由C定向真实Prepare承证，零发射不冒已有粒子。r2输入已闭，产品完整源审／首次集中验收仍待根执行。

| 控点 | 事前RGBA |
|---|---|
| `(192,198)` unit owner0 | `[255,0,0,255]` |
| `(320,198)` unit owner1 | `[0,0,255,255]` |
| `(256,298)` 地上item | `[255,255,255,255]` |
| `(16,16)` 图外clear | `[0,0,0,255]` |

RGB容差1／alpha0，同真实sample的DNC／NodePose／run与copy票据承证，NativePixelGold=false。输出到`bin/0.17.49/verification/r75-gpu-r0`；实际完成才记actualGPUExecuted。控点不从got移动或回填。

复杂地图复用已冻结DotA成员与现HTTP／launch／Stop／独立MPQ审计入口：先读真实typed目录及分页，区分原总数／Ready／未显原因；选实际地面单位附近一次地形作者→新帧及同ordinal World回读→Undo／Redo→同Doc暖恢复及原时钟／尾→Save1原成员审计→严格Stop→同EXE新PID开Save副本、冷目录／World及Save0→严格Stop。必要时沿现terrain.view关闭源雾作明确观察状态，不改源或用黑图冒视觉通过。未有真实item／第二颜色等样本才补针对缺域的既有候选图，不凭名称或155头数宣称显示覆盖。

当前仅源审／已授格式与PS解析，无本轮CPU／race／GPU／HTTP或.49实际构建通过。tmp上限256MiB、公用cache除外，Go对象／test.exe／EXE／PNG／地图均`bin/0.17.49`新槽；无清理／文件hash／config／原PE新采。正式维护代理不改产品、不跑工具函数／Go／测试／产品／Git；完整31路径由根源审、集中验证及串行保存检查点。总渲染目标未完成，KKWE未启动。
