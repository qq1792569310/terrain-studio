# R21：native0100维护与同步层0反馈（0.17.3限定验收完成）

2026-10-27。本计划已按[根冻结](../tmp/r21-native-pathing-root/coordination-r0/implementation-freeze-r0.json)完整实施，并完成[0.17.3限定验收](ACCEPTANCE-0.17.3.md)。实现检查点600e82aa9ff80e2730f0750d96700854203c961a；六包类型、CPU28＋1归并29主64子、首次race29主64子／6包、独立输入／真实HTTP恢复后一图／Save1／新PID冷读均通过。[根最终门件](../tmp/r21-native-pathing-root/coordination-r0/acceptance-gates-r0.json)为实际判据，本模块不再待验；完整War3渲染／KKWE编辑目标仍active。31路径实现不变；后置报告加根补授既有intake纠错使累计33件，本次13MD收口不增加生产／测试集合，修复＋限定验收随报告同一检查点保存，具体提交见Git日志；本次只做文档静态收口。

## 目标、依据与不扩范围

依据[R20消费者收口](R20-NATIVE-CONSUMERS.md)、[A完整范围](../tmp/r20-schedule-a-r0/audit.md)、[B维护门／矩形](../tmp/r20-ground-consumer-b-r0/maintenance-link-r0.md)、[B渲染边界](../tmp/r20-render-b-r0/audit.md)及根已审定的[A最终接口](../tmp/r21-native-pathing-a-r0/interface.md)／[接口静态READY](../tmp/r21-native-pathing-a-r0/interface-ready.json)，已对齐维修前全部0008生产组合、全physical0100读／清、resident8000独立调用、真实selector1反馈OR20、维护low6写域及逐call实际执行键／预算。不能仅换reader、只删延迟HeightAuthor，或保Schedule结束后批量重算。

CT523／54A650为对象桶回调域，不能作本路径依据；PREM／类型缺件及已问用户的问题见[归档](NATIVE-EVIDENCE-REQUEST-R20.md)，不阻塞本阶段。原global820000实际配置、this524／5545B0通知及完整其它writer仍UNKNOWN，不新增伪通知或声称全原生同构。原height／raw即时P0 guard仍为V3兼容策略，不能由M正证推原整条作者不存在即时writer。

## 完整语义及内部接口

### 标记与顺序

- 普通DirtyRebuild组合8008→8100；HeightChunks／height净差000b（原延迟HeightAuthor为0003）→0103；material／cliff／layer组合801c→8114；blight0018→0110。special-only8000、palette-only0004、Cold初始8000保持；所有mark仍OR旧dirty，不迁移或抹除旧0008。
- Schedule dirty WORD的0008／0100、editdoc.DirtyPathing=128、render.DirtyWater=8各属独立命名空间，禁止全局数值替换。只退休延迟HeightAuthor plumbing，即时pathing guard保持。
- 原Rect／Cold FullBuild顺序及**Build全WORD清0**保持。未built＋Rect前置Build合法吞100；不造sticky100、不移动Build、不补标记来凑pathing。
- physical扫描：policy允许且到门仍有100时，同chunk同步调用真实consumer。成功清100、真Selector1Changed才OR20，再继续物理／resident低位分派。独立resident built2／8000仍destroy→条件pathing→Build／cache；100＋8000条件都成立时可有两次真实call，不能去重。
- 常规低位1／4／10／20／2／40／80保原序。失败整笔候选丢弃，不半清dirty、不半装WPM；this524未知，不为OR20虚构下游通知。

### 严格同步通道（冻结签名，已实现并有限验收）

```go
type SchedulePathingResult struct {
    VisitedCells uint32
    Selector1Changed bool
}
type SchedulePathingConsumer func(ScheduleExecution) (SchedulePathingResult, error)
func PrepareSchedulePathingConsumed(before *State, in ScheduleInput, snapshot GroundSnapshot,
    limits Limits, consume ScheduleStageConsumer, pathing SchedulePathingConsumer) (SchedulePatch, error)
func (s *State) SchedulePathingUpperBound(in ScheduleInput) (uniqueChunks, calls uint32)
func (s *State) ProjectAuthorPoint(id PointID, mask [7]byte) ([7]byte, error)
func (p *pathingPlan) rebuildTerrainMaintenanceChunk(view *pointPlan, stage *cliff.State,
    id cliff.ChunkID) (cliff.SchedulePathingResult, error)
func (d *Document) executedPathingStageKey(stage *cliff.State, plan *pathingPlan,
    id cliff.ChunkID) (cliff.Key, error)
func (d *Document) preflightTerrainCandidate(points []TerrainPointChange,
    work *cliff.TopologyWork, maintenance *cliff.ScheduleInput) error
```

本批新增／调整接口已按上述冻结签名实施；形成时既有API与新增项的区分见A接口记录。ProjectAuthorPoint在既列`cliff/topology.go`实现：校验State／PointID及作者根资格；有Native委托现`NativePointView.ProjectAuthor(uint32(id),mask)`，`Native=nil`时只读该State.authorPages，保原mask／unknown准入。维护kernel显式传stage，只在维护点读分支使用新getter；合法legacy不得回退live Doc，也不得被新增拒绝。作者即时kernel原样，不能借新getter扩大作者位准入。

Doc私有preflight改为可选`*cliff.ScheduleInput`，作者传nil、维护传`&in`。旧PrepareSchedule／PrepareScheduleConsumed保签名；没有consumer而实际到达policy允许的100或独立8000 Pathing门，返回`*cliff.Error{Code: IdentityMismatch, Stage: "schedule-pathing-consumer"}`。不会到门的纯几何／意图／policy off可沿旧入口；不得把nil当执行且changed=false、清100或造键。Standalone测试必须接具名声明参考consumer，不能用默认常量结果冒真实层核。

### 维护专用low6、feedback与执行键

每次SchedulePathing以当时Surface冻结最小Stage。Doc同步借`step.Surface.NativePoints()`、该Stage的palette和special view；前16项通过现`RuntimeGroundCount／RuntimeGround(i)`读，不分配全GroundIDs slice。维护点读显式使用该Stage的ProjectAuthorPoint，在本M已有私有WPM候选上执行实际裁剪细格，按x外／y内访问：层0改为`(oldLow & 0xc0) | (flags & 0x3f)`，高c0、其它三层和两计数逐值保留。旧作者即时rebuildTerrain策略不在本批顺带改写。

Selector1Changed必须比较`pathingMerged(oldLayers,1)`与写后的同getter：层0含40时低位可变而getter不变；其它层40可遮Save3而selector1仍变。VisitedCells按实际访问记，不是净delta长度；空域能清100但不冒非空touched，同值访问也不得被“没有Save3变化”吞掉。

每次非空实际消费成功后立即从**该call实际Stage输入及当前输出**取执行键；瞬时`lastKeys[id]`保每块最后一次真实call。末尾仅`BindSchedulePathing(sp,lastKeys)`，删除批量重算和从M末根重造键；空域不绑定无实际格消费的键。相同实际输入／输出可同键，未执行块、旧CP／flight原键不追写。

固定编码以[A接口15段原表](../tmp/r21-native-pathing-a-r0/interface.md)为合同：domain为ASCII `R21/ExecutedWPMStage/1`，无NUL或长度；U32／I32／F32Bits均LE，bool为U8的0／1，I32二补码，F32保原位；字符串为U32 UTF-8字节长＋原字节，溢出typed拒绝。随后严格依序编码：

| 段 | 实际来源／固定编码 |
|---|---|
| 0 | 上述domain原字节。 |
| 1–3 | DocID、PathingRules.ID字符串，CliffRules.SourceKey原32B。冷规则是同Doc一次绑定／复制私有不变的身份，不冒跨Doc全规则指纹。 |
| 4–5 | Stage Layout.Info.Key、Width／Height／CellWidth／CellHeight／ChunkWidth／ChunkHeight、AuthorOrigin及NativeOrigin的X／Y F32Bits；再Stage.AuthorKey原32B。 |
| 6 | Native存在位＋Info.Key32B；缺省显式零32B，不拒合法legacy。 |
| 7–8 | Stage.PaletteKey、RuntimeGroundCount U32、PrefixCount U8=min(count,16)；逐index原FourCC4B、实际p.source.ground行存在位、Buildable／Walkable／Flyable三I32，缺行三值0。 |
| 9–10 | special存在位＋`SpecialRuntime().Info().Key`32B，缺省零32B；再BrushRules存在位＋实际MaxHeight F32Bits，无brush显式+0。不得用SourceKey代替实际kernel参数。 |
| 11–12 | Bounds按corner0..3／axis0..1的8个F32Bits；Water.Present、Height、DeepLevelPathing、Special，Present=false也编码实际绑定值。 |
| 13–14 | WPM width／height、ChunkID、半开x0／y0／x1／y1均U32；按y外x内row-major写当次plan.cell的layers／counts0／counts1三U32。clip以Stage.Layout的ChunkWidth求cx／cy，起点16cx／16cy，终点min(起点+16,WPM尺寸)。 |

writer按x外y内，键输出按y外x内，两者不混用；输出最多256格／3072B流式编码。排除ScheduleKey／Tick／Order／nonce／调用序号／时间／Surface.Info.Key／DerivedKey，不另加Doc revision；保现AuthorKey固有Revision语义。使用产品固有执行键计算语义，不计算文件hash；不重扫整图／规则／RGBA，不增whole-rule缓存或公网字段。

Stage仅在callback期间借用，不能留Native／palette指针到异步队列。BP仍可能持前一个geometry Stage；新增短借Pathing Stage不可覆盖原pinned持有体导致漏计。

### 上界与预算

`(*State).SchedulePathingUpperBound(in)`区分unique chunks／calls，尊重policy off、Rect未built先Build全清、全physical100及可到resident8000的独立call。policy off上界为0；内部宽整数累计，必要时饱和uint32作保守拒绝上界，不wrap。它不调consumer／改根，也不冒实际次数；PendingCount仍为wholeDirty块数，不是调用数。unique计页／格工作区，calls计每call票据／小暂存；每次geometry／pathing前合计BP live、WPM私页／before索引、palette／计数／小工作区；重复call计工作、同COW页只计仍活并集。

保1/4 Doc与3/4 Schedule候选信用、现32MiB门及首次分配前检查。Schedule并集包括当前根、BP仍持geometry Stage和当前pathing短借Stage／元数据；失败不改作者／Native／WPM／RNG／dirty／游标／键，可按同命令重试。不得加公网预算／history／Trace字段或以降低强门换通过。

## 精确跟踪白名单：实施31件，本次补授后累计33

下列31路径为已完成的实现检查点范围。全门通过后另授正式报告，并因新发现的既有22／n10资料补授docs/R17-EXISTING-EVIDENCE-INTAKE.md纠错，累计33件；额外两路径仅MD，六包29主及产品边界不变。

A共14件（7生产、5既有测试／helper、2新测试）：

```text
internal/war3/cliff/topology.go
internal/war3/cliff/schedule.go
internal/editdoc/terrain_plan.go
internal/editdoc/brush.go
internal/editdoc/edit.go
internal/editdoc/terrain_schedule.go
internal/editdoc/pathing_terrain.go
internal/war3/cliff/height_pathing_schedule_test.go
internal/editdoc/height_pathing_native_test.go
internal/war3/cliff/schedule_reference_test.go
internal/war3/cliff/special_plan_test.go
internal/war3/blight/ramp_test.go
internal/war3/cliff/native_pathing_schedule_test.go
internal/editdoc/native_pathing_maintenance_test.go
```

B共4件（render生产零改）：

```text
internal/render/terrain_schedule_test.go
internal/render/terrain_ramp_test.go
build/windows/version.rc
scripts/build.ps1
```

C共13件（仅版本声明与新宿主测试2Go＋本批11文档）：

```text
internal/app/types.go
internal/app/native_pathing_schedule_test.go
AGENTS.md
README.md
docs/CONSTRUCTION-PLAN.md
docs/PROTOCOL-AND-EVIDENCE.md
docs/RENDER-BEHAVIOR.md
docs/INTERFACES.md
docs/EDIT-SAVE-DEPENDENCIES.md
docs/NATIVE-EVIDENCE-REQUEST-R17.md
docs/R21-NATIVE-PATHING-PLAN.md
docs/R20-NATIVE-CONSUMERS.md
docs/NATIVE-EVIDENCE-REQUEST-R20.md
```

`docs/ACCEPTANCE-0.17.3.md`已按[验收文档授权](../tmp/r21-native-pathing-root/coordination-r0/docs-acceptance-grant-r0.json)创建；既有`docs/R17-EXISTING-EVIDENCE-INTAKE.md`按[补授r1](../tmp/r21-native-pathing-root/coordination-r0/docs-evidence-addendum-r1.json)及时纠正Game D3D9灯／材质来源／normal静态条目，累计33件。两份根冻结原件保形成时范围，补授不新增产品功能或R22实施。无其它Go、shader／SPV、ABI／nativehost、sceneimport生产、生成内嵌物或gitlink修改。发现必要越界时先报精确路径。

## 六包精确29主：24旧（含3更名）＋5新

本表为已经运行的冻结精确选择器；**3个更名／5个新增均已实际声明**，六包类型及CPU／race按该集合执行。基线原名映射保留，不按前缀全包跑或用旧R16大集合。

### `./internal/war3/cliff`：10主

| 文件 | 冻结实际主名 | 性质／基线原名 |
|---|---|---|
| `internal/war3/cliff/height_pathing_schedule_test.go` | `TestR21HeightOriginSchedulesNativePathing100` | 更名自`TestR18HeightOriginSchedulesGeometryWithoutNewPathing` |
| `internal/war3/cliff/height_pathing_schedule_test.go` | `TestR21HeightOriginPreservesPendingAndBuildOrder` | 更名自`TestR18HeightOriginPreservesExistingPathingAndBuild` |
| `internal/war3/cliff/special_plan_test.go` | `TestR15SpecialCatalogTransitionPrefixAndDeferredBuild` | 直接旧主 |
| `internal/war3/cliff/special_plan_test.go` | `TestR15SpecialSlotsDependenciesAndRecoveryUnion` | 直接旧主 |
| `internal/war3/cliff/schedule_water_test.go` | `TestR14ScheduleWaterShoreSelectorsKeepNativeCallDomains` | 直接旧主 |
| `internal/war3/cliff/native_pathing_schedule_test.go` | `TestR21NativeSchedulePathingProducerMatrix` | 本阶段新增 |
| `internal/war3/cliff/native_pathing_schedule_test.go` | `TestR21NativePathingPhysicalPassPolicyAndBuildOrder` | 本阶段新增 |
| `internal/war3/cliff/ramp_topology_reference_test.go` | `TestR11RampTopologyDependenciesSurfaceAndCOW` | 直接旧主 |
| `internal/war3/cliff/ramp_topology_reference_test.go` | `TestR11RampSpecialGroundStageIndependentBits` | 直接旧主 |
| `internal/war3/cliff/material_reference_test.go` | `TestR11RampPaletteEpochAndDeferredFallbackReference` | 直接旧主 |

### `./internal/editdoc`：9主

| 文件 | 冻结实际主名 | 性质／基线原名 |
|---|---|---|
| `internal/editdoc/height_pathing_native_test.go` | `TestR21HeightPathingScheduleAndFailureAtomicity` | 更名自`TestR18HeightPathingPendingScheduleAndFailureAtomicity` |
| `internal/editdoc/height_pathing_native_test.go` | `TestR18HeightPathingPreservesWarmTerrainAcrossThresholds` | 直接旧主 |
| `internal/editdoc/height_pathing_native_test.go` | `TestR18HeightForwardAndReplayMaskDomains` | 直接旧主 |
| `internal/editdoc/height_pathing_native_test.go` | `TestR18HeightPathingWarmSaveAndReopenPolicy` | 直接旧主 |
| `internal/editdoc/terrain_schedule_test.go` | `TestR11TerrainScheduleColdScopeOrderAndPNStages` | 直接旧主 |
| `internal/editdoc/brush_ramp_test.go` | `TestR11RampAdmissionRollbackAndSharedRandom` | 直接旧主 |
| `internal/editdoc/brush_ramp_test.go` | `TestR11RampMixedNeighborhoodAndMaintenance` | 直接旧主 |
| `internal/editdoc/native_pathing_maintenance_test.go` | `TestR21MaintenancePathingBoundsLowSixAndSelectorFeedback` | 本阶段新增 |
| `internal/editdoc/native_pathing_maintenance_test.go` | `TestR21MaintenancePathingSaveRecoveryHistoryAndBudget` | 本阶段新增 |

### `./internal/war3/blight`：1主

| 文件 | 冻结实际主名 | 性质／基线原名 |
|---|---|---|
| `internal/war3/blight/ramp_test.go` | `TestR11RampBlightFourNeighborNativeReference` | 直接旧主 |

### `./internal/render`：5主

| 文件 | 冻结实际主名 | 性质／基线原名 |
|---|---|---|
| `internal/render/terrain_schedule_test.go` | `TestR18HeightPathingScopeRecoveryAndOldFlight` | 直接旧主 |
| `internal/render/terrain_schedule_test.go` | `TestR11TerrainSchedulePhysicalResidencyAndDirtyLifecycle` | 直接旧主 |
| `internal/render/terrain_schedule_test.go` | `TestR11TerrainScheduleOldNeighborSeamAndPending` | 直接旧主 |
| `internal/render/terrain_schedule_test.go` | `TestR11TerrainScheduleScopeRaceAndReplay` | 直接旧主 |
| `internal/render/terrain_ramp_test.go` | `TestR11TerrainRampCheckpointPaletteAndScheduleTail` | 直接旧主 |

### `./internal/app`：3主

| 文件 | 冻结实际主名 | 性质／基线原名 |
|---|---|---|
| `internal/app/terrain_schedule_test.go` | `TestR11ControllerRampScheduleOwnerInputAndScopeQueue` | 直接旧主 |
| `internal/app/topology_recovery_test.go` | `TestR10ControllerTopologyRecoveryKeepsMixedSameRevisionTail` | 直接旧主 |
| `internal/app/native_pathing_schedule_test.go` | `TestR21ControllerPathingMaintenanceAndWarmTail` | 本阶段新增 |

### `./internal/sceneimport`：1主

| 文件 | 冻结实际主名 | 性质／基线原名 |
|---|---|---|
| `internal/sceneimport/topology_policy_test.go` | `TestR10SceneImportTopologyPolicyReadsWholeAuthorPlan` | 直接旧主 |

29主按包为cliff10／editdoc9／blight1／render5／app3／sceneimport1。类型只编译六包通过；CPU首轮28主过、1主夹具两子失败，修完只复验该主，按28＋1最新归并29主64子，非新全跑；首次race29主64子／6包通过，0skip／无DATA RACE，显式GPU测试关闭。原始结果见[正式报告](ACCEPTANCE-0.17.3.md)。

### helper与只读直接测试边界

`schedule_reference_test.go`本身无Test主，但其直接PrepareSchedule helper必须接显式参考consumer；`special_plan_test.go`、`blight/ramp_test.go`和render的`terrain_ramp_test.go`对应Standalone调用同步适配。它们都在可改文件表内。新增3个helper入口主位于**只读**的`cliff/ramp_topology_reference_test.go`、`cliff/material_reference_test.go`，不因入选扩写权限；sceneimport旧主、两个app旧主及其它未列白名单的直接测试文件也只读。不得在验收时临场跳过nil严格资格。

### 已执行的有限覆盖

- 完整producer组合／OR旧pending、单独0008负控、policy off、全physical非resident100、resident8000及条件重复、前置未built Build合法清100、OR20发生在低位20分派前。
- 17×17／4096全四层及两计数；另18×14点／68×52格／5×4块，右下(4,3)只访问`[64,68)×[48,52)`16格，保域外stale-height哨兵。层0高00／40／80／c0、其它层遮Save3与真实selector1反馈分别判别。
- 每callback的实际Native／palette／special／输出键，重复call与同值call，callback／预算失败原子、BP＋WPM＋Stage完整活并集、旧CP／typed tail／旧flight不被新M改名。
- 新app主走真实Doc准备／能力安装与maintenance桥，不绕过能力门；作者返回P0、真实M后P1／触及、同体聚合根及暖尾／Scope合同。受控CPU收据不冒GPU通过；真实完成／呈现由下述HTTP匹配回执与唯一图补足。

## 已冻结临时工具精确白名单

| owner／目录 | 精确文件 |
|---|---|
| A `tmp/r21-native-pathing-a-r0/` | `check-syntax.go`、`static.json`、`ready.json`，另有根补授的最终接口确认`interface.md`、`interface-ready.json` |
| B `tmp/r21-native-pathing-b-r0/` | `run-related.ps1`、`check-static.ps1`、`syntax.go`、`static.json`、`ready.json` |
| C fixture `tmp/r21-native-pathing-c-fixture-r0/` | `main.go`、`schema.go`、`sources.go`、`binary.go`、`generate.go`、`reference.go`、`audit.go`、`spec.json`、`README.md`、`check-static.py`、`ready.json` |
| C HTTP `tmp/r21-native-pathing-c-http-r0/` | `run.py`、`check-static.py`、`README.md`、`ready.json` |
| C process `tmp/r21-native-pathing-c-process-r0/` | `launch-http.ps1`、`stop-http.ps1`、`process-identity.ps1`、`clock-window.ps1`、`README.md` |
| C协调 `tmp/r21-native-pathing-c-r0/` | `plan-static.json`、`plan-ready.json`、`check-static.py`、`static.json`、`ready.json` |

plan-static／plan-ready保形成时草案静态；工具已完整实现并交static／ready，执行前Scene／同LoadGeneration判据及块序修复另有增量记录，旧件不覆写。B runner只compile／cpu／race，固定29主六包和3更名映射；syntax.go提供通用只读Go parser给A／C复用，避免重复工具。运行时动态发现Go／Python／PowerShell，不硬编码个人路径。所有cache／temp／telemetry只项目tmp；工具EXE、产品、冻结input、Save／PNG只新`bin/0.17.3/<用途>/<RunName>/`，CreateNew，旧记录／EXE不覆盖。CLI中的ExpectedSourceSHA若沿用，仅指Git提交，不是文件hash。

只为V3验收制输入，不是原机取证工具。V3可以正常只读加载既有`D:/dzclient/Game/Warcraft III Frozen Throne`的MPQ运行资源，不增GameDir必须项目内限制；生成器只读项目已封来源，不读root config.json，不启动War3／KKWE／IDA或读取原PE。

## 独立输入、HTTP与保存冷读（已通过）

复用R18来源矩阵／数学，不原样执行旧工具或把旧兼容期望盖到新M。新受控canonical为v11／7B／17×17、2ground＋1cliff、49B头＋2023B点＝2072B／严格EOF0；MPQ写名统一反斜杠、归一化alias碰撞拒绝，不再附加合成尾。R17格式来源的1ground／45B头／2068B可独立核EOF0，不能为新2072门误拒原来源；原包／opaque／所有旧gold不改。

仍选无普通DOO／special／footprint、正常DNC／水纹理、项目派生三shorevar=0、固定非轴向相机和pause的R18合法高度场景。独立参考核完整289×7、4096四层／计数／selector、真实裁剪call／访问与保存前态；原盘D0和运行P0／P1分开。新H即时仍P0；**warm built实际M后必须P1／touched=true**。本次H0／PC触及由冷Build／全清规则在生成前独立冻结false，HTTP实际吻合；不能按got任选或给fixture补100。

已执行独立窗口：完整reference源码→A审来源／量化／低6位／逐call反馈及完整访问／counts→修正连续物理块序并经A复核→根只生成→A核全gold／前态／P0≠P1／Save／PC→根按原文＋path／bytes／mtime冻结→真实作者。九输入／六投影／13成员均已独立全审，49点／832格／12call／3072访问不从got回填；详情见[输入冻结](../tmp/r21-native-pathing-root/coordination-r0/input-freeze-r0.json)。数值绝不从V3 got回填；protocol Identity／Receipt等固有摘要保原语义，不用PNG服务sha或文件hash作产物守卫。

| 阶段 | 实际证明（均通过） | 图／保存 |
|---|---|---|
| H0 | PID207700首次Open，camera／pause，真正Scope Ready，完整289点／4096 P0及事前touched=false。 | PNG0／Save0 |
| H返回 | 冻结49点、摘要总61项／Pathing空／未截断，AfterOrder99／Tick98；只证作者即时边界，完整P0由CPU核。 | 无PNG |
| H-M | 实际M Order134／Tick133、Required99及Visible覆盖，同体Author／Palette／universe／聚合根；全H1／P1／touched=true，再由恢复完成receipt覆盖该前缀。 | 无PNG |
| HR | 同Doc／revision2／saved1保P1及暖尾，Scene1→2／LoadGeneration1；receipt Order187／Sample474覆盖真实M。 | 唯一1280×780 PNG，根已实际查看；不冒原机1:1 |
| S | M／恢复闭合后SaveAs一次，完整独立审计通过。 | Save1，Written与ByteChanged均W3E＋WPM=P1 |
| PC | 同EXE真新PID181612／新Doc首次Open S；全PC=P1／touched=false、磁盘P1，再审计与严格Stop通过。 | Save0／PNG0 |

普通M没有可枚举HTTP job，不期待回填H.TerrainRuntime或虚构逐块WPM键端点。必须实际Order／Tick／聚合根＋全P1／touched与强receipt组合，不能仅以H completed或key变化通过。CPU证明WPM执行键进入同一schedule根；HTTP不冒四层计数／逐块键已公开。持续M使Order推进，禁止前次GET Doc.Order等值竞态；记录已接纳O_M，receipt.Order≥O_M，保同Doc／revision／scope／Author／Palette／universe、DerivedKey=TerrainDerivedHash、非零Schedule／Coverage及camera／environment／simulation、新sample／token／submission／device／flight和完成／Present。

Driver唯一NoRedirect／redirect override、17方法归属、close持live／journal及恢复换Scene／同LoadGeneration、物理块序的语义AST均已核，随后真实HTTP通过。全源／输入／EXE／PID／FILETIME／image／OS及服务session身份严格，错误全保留，不按PID补清理。Save审完整成员、512B前缀、W3E／WPM／DOO尾与opaque／未写metadata；已写attributes只消费布局，不冒独立checksum有效性。无GUI编辑、独立大GPU／R16四图重跑或正常Close／device-loss结论。

## 集中执行与检查点

开发owner只做适用语法／格式／结构静态；根完成六包类型、CPU首轮＋单主维修复验及首次race、工具构建／只生成／A全gold复审／原文冻结、产品CLI／PE与真实HTTP。执行前的11→6计数、连续块序、Scene换代资格及新宿主测试夹具维修均保原件，详见[正式报告](ACCEPTANCE-0.17.3.md)。旧工具README形成时“未运行／未验”不替代最终真实记录；本次MD收口用[根新授静态范围](../tmp/r21-native-pathing-root/coordination-r0/docs-acceptance-grant-r0.json)，不重跑生成器／产品或功能。

“计划＋完整实现”已保存为600e82aa9ff80e2730f0750d96700854203c961a。实际EXE来自该提交加构建时单一新app测试dirty，20417024B／mtime UTC ticks639286522964669187，CLI／PE0.17.3；2103选源保持，不拿未来验收提交冒构建来源。R21修复＋限定验收随本报告同一检查点保存，具体提交见Git日志；最终报告现已获授权创建。不push/tag、改历史或覆盖旧产物。原height/raw即时guard仍V3兼容，global820000／this524／完整其它writer等UNKNOWN保留，完整目标继续active，R21只闭本维护模块。
