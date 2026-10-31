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

## 7. 2026-10-31追加compact marker修复

以上第1—6节保计划形成时事实，不追写后续结果。原完整实现已保存为`85417f805380fe6b0339c2bf3b8738d804a3752c`；后续验证、实际构建与修复进度只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)，不以维护提交替换各记录的真实dirty来源。此次新增合同依据为[marker整批修复批准r1](../tmp/r75-unit-item-preview-20261031/root/marker-repair-approval-r1.json)及[A](../tmp/r75-unit-item-preview-20261031/a/repair-plan-r1.md)、[B](../tmp/r75-unit-item-preview-20261031/b/marker-repair-plan-r1.md)、[C](../tmp/r75-unit-item-preview-20261031/c/repair-plan-r1.md)修复计划。

原DotA的[main-r0](../tmp/r75-unit-item-preview-20261031/b/http-r0/invoke/main-r0/report/failure.json)与[main-r1](../tmp/r75-unit-item-preview-20261031/b/http-r0/invoke/main-r1/report/failure.json)均在Open失败，分别保[严格停止r0](../tmp/r75-unit-item-preview-20261031/b/http-r0/stop/r75-main-r0/summary.json)和[r1](../tmp/r75-unit-item-preview-20261031/b/http-r0/stop/r75-main-r1/summary.json)原件。r1确认marker中间前缀持有真实Native法线页，候选超过原预算；不是并集哨兵，也不据此归因单位资源或宣称最终全景必能低于上限。原CPU／race和受控GPU只按各自来源适用范围保留，不代真实地图或本修复后验收。

新合同以`TerrainPlan.MarkerRefreshC0(uint32) (*TerrainMarkerC0Snapshot,error)`替代旧`MarkerRefreshNative`完整根getter。每个真实call在原读取时点，以实际Set矩形行优先从`Record`捕获私有32B／格正文：C0值及全部七个KnownMask；`Info()`只给真实Key／SourceSHA／InitializationKey／尺寸／矩形纯值，`C0(slot)`不返回可写借用。ReadNativeKey、PrefixIndex来源目录、实际调用序与Clear／Set矩形仍保；不伪造Native键、不保Native指针或uintptr身份账，不提供任意快照公开构造。

捕获不提前Require；renderer仍在原ShadowEnabled门后才检查C0，保原`NativePointUnknownError`全部字段及disabled语义。ScheduledBuild／Material、NothingImmediate及CompositeHistoryTarget均捕获当次真实源，父composite共享child已封正文，不重读最终根；Undo／Redo不借旧forward快照。封存时生成正文封印，TraceKey／Seal核来源／数量／封印与原Doc／Command／Revision／ParentStages／Layout／Order门；消费沿只读typed正文，不逐层重复解析或复制。

只移除marker对完整中间Native前缀的保活，原root／叶端点、Surface、旧flight及暖尾真引用照常保留。按实际Set面积、快照头、来源／引用目录、真实cap及扩容旧新并存分配前收费；共享正文按物理身份一次计，父子目录各自计，RetainedBytes／ExportBytes及现holder成本同步。沿原额度链，不抬阈值、不改scope或预造批次／续游标；已有自然tick不等于成功的部分维护，未完成全scope不能签完成帧。完整ABI／消费／暖Save合同分别维护于[INTERFACES](INTERFACES.md)、[D-01](RENDER-BEHAVIOR.md)、[D-02](EDIT-SAVE-DEPENDENCIES.md)。

| owner | 本次追加修复白名单 |
|---|---|
| A6 | `internal/editdoc/terrain_marker_trace.go`、`terrain_schedule.go`、`terrain_composite_batch.go`、`brush_composite.go`、`terrain_composite_history.go`、`terrain_marker_trace_r75_test.go` |
| B2 | `internal/render/shadow_bitmap.go`、`terrain_noth_marker_test.go` |
| C2 | `internal/app/playback.go`、`effect_frame.go`；只在原错误处包阶段／已算拒绝数值，保`%w`链，不增门／吞错／重试或预算框架 |
| 正式5稿 | 本节及`docs/INTERFACES.md`、`docs/RENDER-BEHAVIOR.md`、`docs/EDIT-SAVE-DEPENDENCIES.md`、`docs/CONSTRUCTION-PLAN.md` |

内部marker合同变化随完整10产品／测试路径及5稿冻结后，先独立保存“完整实现待验”检查点，再由根集中定向CPU／fresh race：9个完整父主为`TestR75TerrainMarkerC0Snapshots`、`TestR11TerrainScheduleColdScopeOrderAndPNStages`、`TestR25CompositeForwardAtomicStagesAndLeafPolicies`、`TestR25CompositeHistoryReplaySealAndEndLease`、`TestR25NothingMarkerHotClearSetAndWarmCompatibility`、`TestR25NothingMarkerCheckpointTraceAndSourceKnown`、`TestR25CompositeCheckpointTailAndFrozenOldFlight`、`TestR75UnitItemGroundedLifecycle`、`TestR75UnitItemWarmRecoveryAndSave`；函数预算CPU120秒／race360秒，子项／终态按实际记录，不预填通过。

无shader／绘制ABI变化，原受控单位四点保其来源，不重复GPU矩阵；新marker由直接CPU消费者与同一真实DotA公开Open／真实M／地形World新帧／UndoRedo／暖Save独立审计／同EXE新PID冷开承证。最终全景尚未证明，修复后验证与构建未执行；实际产品仍以r1回执为准，不预填未来SHA或r2构建。清理仍0，不改旧失败、旧验收与封存产物，完整渲染目标和KKWE边界不变。

## 8. 2026-10-31追加共享模型发布工作量政策

第1—7节保形成时事实。compact完整实现已保存为`990bd7e9963d7e702e6430cf1e0a2ceee85629ab`；其定向CPU／race及实际r2产品保各自来源，后续结果只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。[主r2原日志](../tmp/r75-unit-item-preview-20261031/b/http-r0/launch/r75-main-r2/process.stderr.log)明确Open未取得所需呈现：publishEffects的scalar16890032＋ribbon768936＋dnc0＝17658968，超过旧工作量上限16777216；metadata56688412仍低于67108864。该次是模型帧联合逻辑工作上限拒绝，不能再归为marker持根、metadata超额或已完成真实图。失败及[严格停止](../tmp/r75-unit-item-preview-20261031/b/http-r0/stop/r75-main-r2/summary.json)保原。

依据[发布政策补授r2](../tmp/r75-unit-item-preview-20261031/root/publish-work-policy-r2.json)，本次唯一产品写集为`internal/app/ribbon_runtime.go`：共享`modelPublishMaxWorkSteps`从`1<<24`改为`1<<25`（33554432）。继续按原scalar／PRE2／RIBB／DNC联合比较、分配前报价及有限拒绝，不改算法或跳过对象／FX；metadata／Runtime／Frozen字节限、marker24MiB、scope、unknown门及原事务／帧身份保持，不建新预算／诊断框架。正式仅维护INTERFACES当前公共额度引用、本节、CONSTRUCTION当前表；旧R41／R42／R43／R44等已封计划及验收不追改。

完整实现与三稿冻结后由根保存待验检查点，再集中app三个既有完整父主CPU／fresh race：`TestR73DNCEnvironmentOwner`（联合额度边界）、`TestR16ControllerRibbonPostorderTickAndMixedPublication`（真实混合发布）、`TestR75UnitItemWarmRecoveryAndSave`（单位暖恢复／Save）。不新增镜像测试／主子矩阵或GPU场景，compact九父主及原受控四点按各自实际源保留；本政策验证与后继构建尚未执行，不预填通过、未来SHA或新产品来源。

真实DotA沿同一公开Open／实际M／地形World新帧／UndoRedo／暖Save独立成员审计／同EXE新PID冷开继续，最终全景仍待证。owner不运行Go／测试／产品／Git，不清理、不读改config、不算文件hash；根集中验收并串行保存，原失败／工具／产物不覆盖。

## 9. 2026-10-31追加Game RIBB独立消费者准入

第1—8节及原失败保形成时事实。发布工作量政策已保存为`66e647c444c6d78dc0a5d25df95c8260e782d9b1`，实际r3构建与三主CPU／race保各自来源；最新阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。[主r3日志](../tmp/r75-unit-item-preview-20261031/b/http-r0/launch/r75-main-r3/process.stderr.log)首因为publishEffects的“RIBB实际消费者尚未支持”，Open未呈现作者尾发生在后；[严格停止](../tmp/r75-unit-item-preview-20261031/b/http-r0/stop/r75-main-r3/summary.json)原件保留。[真实状态分类](../tmp/r75-unit-item-preview-20261031/root/real-scene-state-r3.json)是目录及原因观察，不是实际显示数或全景通过。

按[A准入计划](../tmp/r75-unit-item-preview-20261031/a/ribb-independent-plan-r0.md)及[整批补授](../tmp/r75-unit-item-preview-20261031/root/ribb-independent-approval-r0.json)，正式DOO／单位物品／shore均传既有NodeGameArithmetic，可排除同字错误的NodeLegacy非有限高度支；首因是独立回调前的五项父presence总拒。唯一产品改动为`internal/war3/mdx/ribbon_pose.go`：将该门限定为`input.NodeDomain != ClassicNodeGameArithmetic && (原五项presence条件)`。Game进入原完整节点／PRE2／RIBB发布，不实现无关附带消费者；Legacy、畸形源、真实hooks、域／身份／预算／unknown／专门非有限支与错误传播保持。

新增测试仅`internal/war3/mdx/ribbon_independent_r75_test.go`，主名`TestR75GameRibbonIndependentDependencies`。沿既有合法混合源附真实272B SNDS，不伪造Dependencies；两子`game_mixed_publication`与`legacy_presence_rejected`分别核实际Game两次发布／PRE2 token消费／Ribbon与GEOS同publication，以及Legacy拒绝且两hook不调用／旧根不改。A共2路径，B／C产品0；正式只改INTERFACES、本追加节及CONSTRUCTION当前表。不改Compiled ABI、SharedKey／RuntimeSourceKey／NodeGame算术键、现RIBB域标签或预算，不新增轴／hook／clock。原成功Game运算保持，原拒绝候选无成功publication可迁移；Dependencies和Unsupported事实不清除。

完整实现及三稿冻结后，根保存待验检查点，再集中2包4完整父主CPU／fresh race：新`TestR75GameRibbonIndependentDependencies`、旧`TestR16RibbonMixedPublicationSharesPoseAndInterleavedPRE2`、`TestR27SNDSSourceFailurePropagationAndValidConsumers`、`TestR16ControllerRibbonPostorderTickAndMixedPublication`；CPU120秒／race360秒，实际子项及终态按执行收集。无B产品／shader变化，不新增GPU矩阵或原机补证；同一DotA公开Open／真实M／地形World新帧／UndoRedo／暖Save独立成员审计／同EXE新PID冷开继续。

本项完整实现待保存与集中验证，不预填成功、未来SHA或r4构建；实际产品仍为r3回执。PREM／附件／一般局部灯／事件／声音仍未由本项实现，NoBone方案不混入。无Go／测试／产品／Git执行，无config／hash／清理／派生；最终全景未证，KKWE未启动。

## 10. 2026-10-31追加模型帧串行scratch报价修复

第1—9节与旧失败保形成时事实。RIBB准入实现已保存为`5c41c959c1e7a5ea7dfd0085e572665fbdc2e219`，其四父主定向验证实际使用5c41c95＋单新测试的Scalar前置修复dirty；原CPU-r0夹具失败保留，不冒产品失败。[实际r4构建](../tmp/r75-unit-item-preview-20261031/root/product-build-r4/build-result.json)来自5c41c95 clean，后续test-only修复不要求重建，也不替换其真实来源。进度与运行结果只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

[主r4日志](../tmp/r75-unit-item-preview-20261031/b/http-r0/launch/r75-main-r4/process.stderr.log)中首M已形成完整Plan，随后模型帧在metadata窗口拒绝：total75582038、n14965114、extra75574502、ownerWorkspace0，limit67108864；不是工作步数或marker cap失败。[严格停止](../tmp/r75-unit-item-preview-20261031/b/http-r0/stop/r75-main-r4/summary.json)原件保留，首Plan不代替呈现帧、作者World或全景成功。

[C生命周期源审](../tmp/r75-unit-item-preview-20261031/c/frame-scratch-plan-r0.md)与A确认scalar／node Prepare返回根及visitor不保私有scratch，宿主同步串行调用；原quote却逐实例累加`WorkspacePeakUpper`。[整批修复补授](../tmp/r75-unit-item-preview-20261031/root/frame-scratch-approval-r0.json)只改`internal/app/scalar_runtime.go`的`scalarFrameQuote`与`internal/app/node_runtime.go`的`nodeFrameQuote`：各阶段对实际资格内scratch取max加一次；cold双State、Result、绑定／目录／root workspace、旧新并存与work仍保原sum／计法。scalar峰值与node峰值仍相加，不做跨阶段全局max。

不改返回签名、实际Prepare／轨道／hint／preF／矩阵／FX／随机／时钟／事务接纳，不扩double-owned或全仓预算框架，不加helper／池／并发／guard。metadata与frozen64MiB、runtime128MiB、共享33554432工作量、marker24MiB、scope及实例上限均不变；按临时生命周期修正报价，不冒heap／RSS实测或最终复杂图峰值通过。正式仅维护INTERFACES、本追加节与CONSTRUCTION当前表。

完整两产品路径与三稿冻结后，根保存待验检查点，再集中三个合法既有app完整父主CPU／fresh race：`TestR16ControllerRibbonPostorderTickAndMixedPublication`实际经两quote，`TestR75UnitItemGroundedLifecycle`与`TestR75UnitItemWarmRecoveryAndSave`保地形World／暖尾／Save，不冒quote规模证明。CPU120秒／race360秒，实际子项／终态按执行记录；不扩旧R34无效helper、不新增镜像公式测试或GPU矩阵，未改mdx不重复纯核。

真实规模仍须同DotA、同一实际新构建公开Open→首M→连续模型帧，再按原World／UndoRedo／暖Save独立成员审计／同EXE新PID冷开闭合；本修复完整实现待保存、三主与实图待验，不预填新提交／构建或成功。原r4及历轮失败／工具／产物保留；owner不执行Go／测试／产品／Git，不读改config、不算hash、不清理／派生，完整渲染未完成、KKWE未启动。

## 11. 2026-10-31追加State读取与special小头发布修复

第1—10节及旧原件保形成时事实。scratch修复已保存为`f0cfefdd57d4c6fed95d624cd21142c64a130d37`，三主CPU／race按实际源保留；[产品r5](../tmp/r75-unit-item-preview-20261031/root/product-build-r5/build-result.json)来自f0 clean。[r5状态](../tmp/r75-unit-item-preview-20261031/root/real-scene-state-r5.json)及[播放目录](../tmp/r75-unit-item-preview-20261031/root/real-scene-catalog-r5.json)与真实Open／M／PNG已观察，根看见大量建筑、树木和FX；这些不冒全部单位或各类效果覆盖完成。后继阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

首height选中blight是工具输入错误；独立r1已[生成](../tmp/r75-unit-item-preview-20261031/a/input-generation-r1.json)并[审计](../tmp/r75-unit-item-preview-20261031/a/input-audit-before-r1.json)排除blight的22候选，产品未改。r6固定10秒socket的整体73秒、r7总180秒仅剩约7.6秒，均不能冒完整30秒Doc锁阻塞。足900秒／socket30秒的[r8](../tmp/r75-unit-item-preview-20261031/b/http-r1/invoke/main-r8/report/failure.json)在Open及fog完成后GET state整30秒超时，[事后活性](../tmp/r75-unit-item-preview-20261031/root/http-main-r8-liveness.json)确认PID260276、version／state仍健康；不把观察超时当自动重启理由。

按[state-read补授](../tmp/r75-unit-item-preview-20261031/root/state-read-approval-r0.json)及[Native绑定成功尾补授r1](../tmp/r75-unit-item-preview-20261031/root/state-read-native-bind-r1.json)，已证`StateForRead`仅为纯值special小头取`d.mu`，与整M同锁等待。A共五路径：`internal/editdoc/document.go`、`special.go`、`cliff_rules.go`、`special_test.go`、`native_points.go`。现atomic view改私有`documentStateView{state State; special specialReadHead}`，`publishState`在原Doc锁内成对封同版State／小头；外部读取已发布配对值，经独立短`specialReadMu`登记原八窗，不取长Doc锁。`BindNativePoints`成功尾只补就近`publishState()`，及时发布实际Native小头；PathingRules／TerrainRuntime／SpecialUniverse原成功尾已有发布，不修改。

special查询仍持Doc锁校真实当前域后短锁查窗；Bind／Close依Doc→短锁顺序清窗，不反向取Doc锁。同头去重、八窗驱逐、未来未发拒绝、同rev Noop requiredOrder失效、跨M ReadFrozen及只外部捕头全保持。固定小值新增成本沿原Doc账一次计，不pin Surface／Definition／Native根，不扩窗口／额度，不跳capture／TryLock假成功，不造异步缓存／新路由／框架；公共DTO与app／observe产品0改。正式仅改INTERFACES、本追加节及CONSTRUCTION当前表。

完整五产品／测试路径与三稿冻结后，根保存待验检查点，集中七完整父主CPU／fresh race：`TestR15SpecialOrderedStepsAtomicityAndPublicOrigin`、`TestR15SpecialPrimitiveHistoryAndStickyCanonical`、`TestR15SpecialLayerCleanupCliffWaterAndStrokeHistory`、`TestR15SpecialFirstRuntimeNoopAndBudgets`、`TestR15SpecialReadPagesOrderAndNativeKnown`、`TestR75UnitItemGroundedLifecycle`、`TestR75UnitItemWarmRecoveryAndSave`；CPU120秒／race360秒，子项／终态按实际执行。新并发子在真实M尚未发布且持写锁的policy barrier期间核读取配对已发布头；分页与M后旧头仍守原当前域／ReadFrozen规则，不扩旧复杂helper或锁全审。

根因明确产品修复安排受控停止旧PID，后续同DotA沿既有900秒模式完成读取、作者World新帧／UndoRedo／暖Save独立成员审计／同EXE新PID冷开；不抬socket／server／内存预算或原样重跑旧工具。当前修复完整实现待保存，七主与原图900秒闭环待验，不预填新SHA／构建或成功。NoBone／死亡状态不混入；无Go／测试／产品／Git／config／hash／清理／派生，完整渲染未完成、KKWE未启动。
