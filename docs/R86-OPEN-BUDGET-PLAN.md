# R86：真实地图打开预算与GPU分配次数

2026-11-01。基于主线8f1a262（与根预检EXE源e134565只差文档），分支codex/r86-open-budget。目标：0D736B6F、4913CAE9、F177E9C7、87D32F77、3F515EEB五张真实图都能Open、出帧、截图。按项目政策只修把合法大图整图拒掉的固定小常量和真实分配方式，不新增防御分支，不改错误分类语义。证据均为本worktree的`bin/0.17.52/acceptance/r86-*`（summary.json＋PNG）与`tmp/r86-accept/work/r86-*/process.stderr.log`。

## 1. 各图根因与改法

| 图 | 原失败 | 实测根因 | 改法 |
|---|---|---|---|
| 0D736B6F（193×193，15198摆放） | 冷三CP构造额外峰值声明1386112911>536870912 | 合法大图；随后依次撞效果元数据64MiB（metadata=67209542）与单帧工作量1<<25（scalar=43887144） | 三个上限各自提高，见下 |
| 4913CAE9（97×193，5396摆放） | 冷三CP声明703122130>536870912 | 提上限后撞schedule-freeze：cap=25165824，live=14354082+meta=3384584+freezeOwned=32768+freezeScratch=7422848，超28458B | 统一候选预留提高 |
| F177E9C7（161×161，584摆放） | schedule-freeze信用不足（新进程复现） | 见§2 | 统一候选预留提高 |
| 87D32F77（481×481，7216摆放） | 效果元数据replacement窗口total=61220032 n=19862816 limit=67108864 | 单图自身元数据需求约81MB | effectMetadataLimit提高 |
| 3F515EEB（353×353，4715摆放） | vkAllocateMemory请求2052B即VK_ERROR_OUT_OF_DEVICE_MEMORY | 见§3 | V3侧地表族网格共享页 |

上限改动（全部是已有常量，无新分支）：

- `cliff.InstanceBudgetBytes` 512MiB→2GiB（`internal/war3/cliff/types.go`）。app/render/editdoc/sceneimport约54处引用同一常量，联动一致。崖坡调度与冷拓扑把该值原样传入`water.NativePointLimits`与`special.LayerLimits`，两处校验原写死`512<<20`，同步改为`2<<30`（`internal/war3/water/native_points.go`、`internal/war3/special/layer.go`），否则2GiB预算一传入就被判无效。
- 新增`cliff.CandidateBudgetBytes = 256<<20`，替换原散落7处的32MiB候选预留字面量：`app/recovery.go terrainCandidateBytes`、`app/terrain_plan.go MaxTraceBytes`、`editdoc/cliff_rules.go`与`editdoc/terrain_plan.go`、`editdoc/terrain_schedule.go`的上限门、`cliff/schedule.go`默认cap与preflight。纯核候选仍取3/4（192MiB）。每个渲染槽按此预扣，maxRenderTail=4时最多1GiB，仍在2GiB实例账内；首次Open的冷构造报价只做一次性检查、不持有，不与槽预扣叠加。
- `effectMetadataLimit` 64MiB→512MiB（`app/effect_frame.go`）。`effectFrozenLimit`未动：它与`process_runtime.go`里PRE2系统固定的`MaxSnapshotBytes: 64<<20`配对，单独提高会让每帧BeginStep超天花板；五张图都未撞它。
- `modelPublishMaxWorkSteps` 1<<25→1<<27（`app/ribbon_runtime.go`）。下游只有同常量比较，mdx无另一道夹值。

未动：`sceneimport.ModelColdLimitBytes`与`effectColdLimit`（R81b负责）。

## 2. F177E9C7：是cap太小，不是报价异常

在schedule-freeze失败处临时打印分项（已删，正式消息只保留数字分项）：

`cap=25165824 live=17671132 meta=2827892 reserve=1539064 markerExtra=1189128 freezeOwned=40960 freezeScratch=4682688 entries=63951`，上一阶段`prevLive=15177236 prevExtra=2520224`，失败点现场重算的真实held并集`realUnion=15538804`，此时已建370块（第1171号块，共1600块）。

- 三项点名报价都正常：freezeMemoryUpper=40960；scheduleMetadataReserve=1539064（1600块×128B＋7页目录）；memoryUnionWorkspace=512KiB+64×63951。
- 主项live由上一阶段真实并集15.2MB＋该块stage上界2.5MB组成；真实并集15.5MB对得上，不是虚报。冷首遍维护在一次候选内建完所有可见块，该图约42KB/块，370块时就逼近24MiB；按已走块比例外推，建完约需30–35MB（外推值）。4913CAE9同法实测：第1102/1152号块、已建551块时realUnion=12034782，约21.8KB/块。
- 结论：固定24MiB候选对整图冷首遍太小，按实测提高到192MiB候选。该图每块真实增量比87D32F77高一个量级（坡崖密集：坡道派生254、悬崖层边界1276），这是崖坡State本身的内存形态，不在R86范围。

## 3. 3F515EEB：64KiB分配粒度把小网格放大13.5倍

驱动实测（`bin/0.17.52/verification/r86-open-budget/vkprobe/probe.c`，RTX 3070 Laptop，驱动610.47）：`maxMemoryAllocationCount=4294967295`，即不限次数；对设备本地类型逐个分配到失败，2112B/4096B/64KiB三种大小都恰好成功125938次，256KiB成功31484次，1MiB成功7871次，合计都约8.25GB。即每次分配至少占64KiB，耗尽的是heap0字节，不是次数上限。

V3侧在资源owner外临时套计数（已删），首帧时登记的FW分配：

| 类别 | 几何/资源数 | vkAllocateMemory次数 | 原始字节 | 按64KiB取整 |
|---|---|---|---|---|
| cliff | 40044 | 80088 | 90MiB | 5005MiB |
| chunk（地表纹理组） | 17008 | 34016 | 63MiB | 2126MiB |
| shade-geometry | 7744 | 15488 | 45MiB | 968MiB |
| classic-geo＋默认UV | 698＋698 | 1396＋698 | 56MiB | 165MiB |
| 其它（water/blight/纹理/缓冲） | — | 2879 | 399MiB | 549MiB |
| 合计 | — | 134565 | 653MiB | 8818MiB |

heap0容量8407482368（约7.83GiB），失败时本进程专用显存峰值7255MiB（typeperf GPU Process Memory）。busiwufu（321×321）首帧GeometryCreated=19569，约3.9万次分配、取整约2.4GiB，所以能出帧；不能只按几何数判断，要按“次数×64KiB＋大资源实际字节”算。

改法：新文件`internal/render/geometry_pack.go`，在`New()`里包住FW owner。key为`v3/<scene>/{chunk,shade-geometry,cliff,water,blight,ground-image}/...`的地表族小网格（≤32768顶点且≤98304索引）按登记顺序拼进共享页：同页顶点相接，索引按页内基点改写，返回虚Ref；`frame.go`在固定资源前把各run换成页几何并加页内FirstIndex（加1处调用）。页在首次被帧引用或写满时才登记为一个FW几何；页内成员全部退休后，以成员最大退休序号退休页。模型geoset不进页：`model.vert`用`gl_VertexIndex`取原UV storage，改写索引会错位。地表族着色器（terrain/cliff/water/groundimage）都不读`gl_VertexIndex`。

结果（同图新进程）：首帧FW分配134565→7539次、取整8818MiB→1075MiB，地表族65437个网格进57页（原始201MiB）；专用显存峰值2145MiB；能Open、出帧、截图。不需要改kaiju。剩余最大的小几何类是逐帧按内容hash登记的pre2粒子几何（该帧存活1867个、3734次分配、取整233MiB），本轮未打包，见§7。

## 4. 连续Open同一小图

最终EXE同一进程连续Open F177E9C7五次（run `r86-h-rss`，计划`tmp/r86-accept/plan-r86-rss.json`，旁路每秒采样私有字节/工作集/GPU专用显存）：

| 次 | 稳定后私有字节MiB | 窗口峰值MiB | GPU专用显存峰值MiB | GeometryCreated |
|---|---|---|---|---|
| 1 | 986–1150 | 1302 | 330 | 511 |
| 2 | 1109–1155 | 1416 | 332 | 511 |
| 3 | 1097–1183 | 1434 | 332 | 511 |
| 4 | 1098–1162 | 1415 | 332 | 511 |
| 5 | 1098–1174 | 1370 | 332 | 511 |

第1次后约多100MB（首轮后的一次性缓存），之后四次回落到同一水平，Render.Stats、模型快照缓存1627980B、PRE2 OwnedBytes均逐次相同；不存在逐次累积。最终7图同进程运行中各图峰值私有字节分别为：dota 2128、busiwufu 2907、F177E9C7 2808、87D32F77 5399、0D736B6F 5234、4913CAE9 3767、3F515EEB 5139MiB，换图后会回落（如0D736B6F峰值5234、稳定在2784）。峰值随图大小上下波动而非单调增长，与根预检“第10张OOM是该图自身问题”一致；根预检的6.6GB读数来自旧EXE和更多图，本轮未复现该数。

## 5. 改动文件

- 预算：`internal/war3/cliff/types.go`、`internal/war3/cliff/schedule.go`、`internal/war3/water/native_points.go`、`internal/war3/special/layer.go`、`internal/editdoc/cliff_rules.go`、`internal/editdoc/terrain_plan.go`、`internal/editdoc/terrain_schedule.go`、`internal/app/recovery.go`、`internal/app/terrain_plan.go`、`internal/app/effect_frame.go`、`internal/app/ribbon_runtime.go`。
- GPU：`internal/render/geometry_pack.go`（新）、`internal/render/renderer.go`（New里包owner、加packer字段）、`internal/render/frame.go`（固定资源前translate）。
- 测试：`internal/render/geometry_pack_r86_test.go`（新）。

## 6. 测试

新测试（`internal/render/geometry_pack_r86_test.go`，通过）：

- `TestR86GeometryPackerSharesPageAndRetiresLast`：三类地表族网格进同一页、模型geoset独立；首帧只封存一页；逐run解出的顶点序列与原网格一致；页在最后一个成员退休时才退休、序号取最大；重复退休报错；封存后新网格进新页。
- `TestR86PackedFrameMatchesUnpacked`：生产冻结入口（fake owner），冷帧与一次高度编辑后的帧，打包与独立分配逐run顶点序列相同；包内无虚Ref、编辑后不引用已退休页；FW几何分配28→2。

直接受影响的旧测试（只跑这些，均通过）：cliff `TestR6CliffCapacityBeforeAllocation`、`TestR21NativeSchedulePathingProducerMatrix`、`TestR21NativePathingPhysicalPassPolicyAndBuildOrder`、`TestR25MarkerRefreshGeometryAndTrace`、`TestR11RampTopologyDependenciesSurfaceAndCOW`、`TestR11RampSpecialGroundStageIndependentBits`；water `TestR14Native*`、`TestR15NativeSpecialCoverageAndWorkRecordHistory`；special `TestR10SpecialLayer*`；sceneimport `TestR6SceneImportCliffBudget*`、`TestR6SceneImportCliffNextResourceOverBudgetIsAtomic`；render `TestR7BlightColdPublicationOrderAndBounds`、`TestR7BlightInputIdentityAndJointBudget`、`TestR6CliffStaticSourceLayersPrimitivesAndReplacement`、`TestR6CliffBudgetAndDeclaredResources`、`TestR6TerrainHeightKindAndQualification`；editdoc `TestR11TerrainScheduleColdScopeOrderAndPNStages`、`TestR21MaintenancePathing*`；app `TestR24ControllerHistoryStorageLedgerAndCreditBoundary`、`TestR10ControllerTopologyRecovery*`、`TestR11ControllerRampRecoveryKeepsCompleteTailAndCapability`、`TestR73DNCEnvironmentOwner`（需`TERRAIN_V3_R73_EXPECTED_PATH`指向`tmp/native-render-resume-20261031-r73-r74/b/gpu-expected-r0.json`）、`TestR13ShoreLocalRebuildPureGeometryAndBudgetRollback`。未跑整包、race、GPU矩阵。

真实图驱动（`tmp/r86-accept/accept.py --stage maps`，产物`bin/0.17.52/acceptance/<run>`）：

| run | EXE改动 | 结果 |
|---|---|---|
| r86-a-budget | 实例2GiB＋元数据512MiB | 87D32F77通过；0D736B6F撞工作量1<<25；4913CAE9、F177E9C7撞schedule-freeze |
| r86-b-budget | ＋工作量1<<27、freeze分项诊断 | 0D736B6F通过；另两张给出§2分项 |
| r86-c-sched | ＋候选预留256MiB | 4913CAE9通过；F177E9C7出帧但截图一次失败（§7） |
| r86-d-f177 | 同c | F177E9C7通过 |
| r86-e-3f51diag | 同c＋分配计数 | 3F515EEB GPU OOM，得§3表 |
| r86-f-3f51pack | ＋几何打包＋分配计数 | 3F515EEB通过 |
| r86-g-final | 最终（无诊断） | 同一进程依次dota、busiwufu、F177E9C7、87D32F77、0D736B6F、4913CAE9、3F515EEB全部Open/出帧/截图，ok=true；dota与busiwufu截图和根预检基线目视一致 |
| r86-h-rss | 最终 | F177E9C7同进程连续Open五次，均通过，见§4 |
| r86-i-edit（`--stage edit`） | 最终 | dota抬高笔刷改5点，undo/redo/recover一致，保存（w3e、wpm）后重开地形一致、摆放5202不变；打包页在编辑退休/新建路径上正常 |

## 7. 未完成与观察

- r86-c-sched中F177E9C7有一次截图在observe层失败（错误被驱动截到800字，看不到具体子句），同EXE单独重跑与最终同进程运行均通过，未再复现，未深查。当时相机移动后有28次零点维护编辑与截图并发。
- F177E9C7水面未画：Water.ActiveChunks=85但GeometryCreated=0，与冷能力清单“普通水可预览；该高度域仍需岸线/复杂水地形作者消费者:19139”一致，是既有能力缺口，不属R86。
- pre2粒子几何逐帧按内容hash登记、未打包；3F515EEB该帧占3734次分配、取整233MiB。粒子极多的图可能再接近heap上限，可按同法另做环形/分页缓冲。
- `effectFrozenLimit`仍为64MiB，且与PRE2系统`MaxSnapshotBytes: 64<<20`成对；需要时两处一起提。
- F177E9C7的崖坡State每块真实增量（约42KB）明显高于大图，原因未分析，属崖坡内存形态问题。
- 打包按CreateGeometry的key格式`v3/<scene>/<kind>/...`识别类别；若以后改key格式，对应类别会退回独立分配（仍正确，只是不省分配）。
- 根预检pre-maps-r0里busiwufu、0F3A5842、C39F6F4C的`'NoneType' object is not subscriptable`不在本轮五张图内；busiwufu在本轮单独和同进程运行都通过，另两张未跑。

（待回填）
