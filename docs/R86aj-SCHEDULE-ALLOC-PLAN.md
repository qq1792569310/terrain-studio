# R86aj：调度键编码临时分配优化计划

2026-11-03。工作树为`tmp/wt/r86aj-schedule-alloc`，分支`codex/r86aj-schedule-alloc`，基线`11fec17dca5bbe4314822021349e3cf692c4f0cd`。本次仅提交此计划，产品、测试、benchmark和Go命令须等根审定；不修改当前状态表、共享合同或AGENTS。用户新分工由本工作树负责实现、定向正确性与独立中文检查点，根负责分派、性能测试、合并与清理；不派生代理。

## 依据与最小范围

主树`tmp/r86ah-alloc-space-20261103/loaded-minus-empty-flat.txt`及`reopened-minus-loaded-flat.txt`为自然`alloc_space`差分：`scheduleChunkBytes`的flat分别为583.08／387.05MB；`privatePageWriter[ChunkSchedule].set`的cum为688.74／496.74MB，内含该编码，不能相加。它们是采样估算的累计分配，不是同时驻留、可回收峰值或可预填的节省量；加载窗口也含正常维护与帧。主树`tmp/V3-PERF-MEM-LOAD-OPTIMIZATION-PLAN-20261103.md`只作候选参考，本计划以当前源码及原件为准。

[schedule.go](../internal/war3/cliff/schedule.go)的`317–334`从nil连续append编码；`privatePageWriter.set:295–312`每次叶更新依次编码全部256项。编码结果立即交SHA消费，不保存为页正文。直接消费者是`ColdSchedule:528/535`的pending及整页键、`scheduleSet:1499–1512`的dirty pending／私有写页／旧pageSet，以及`sealScheduleCoverageWithSeal:1413`的resident覆盖键；随后进入ScheduleSummary、State键、Doc计划及渲染scope/checkpoint。原[页实现](../internal/war3/cliff/state.go)的`pageSetAt/pageInstall`只在同步hash循环消费encode返回值，不持有回调或字节切片。

## 拟实施

- 唯一产品文件为`internal/war3/cliff/schedule.go`。将私有`scheduleChunkBytes`改为调用者提供目标缓冲的追加编码，保原写入顺序；不保一份旧生产算法。
- `ColdSchedule`、`scheduleSet`、`sealScheduleCoverageWithSeal`各用一个固定174B局部数组；pending的Sum256及现有页encode回调复用该数组。encode借用只到本次同步SHA消费结束，不挂到State、root、writer、页或外部回调；递归页写仍逐叶完成后才返回，不跨请求复用。
- `privatePageWriter.set`仅把`h.Sum(nil)`的32B临时输出改用节点自身key数组接收；保持全部256项／分支原序重hash。其余页复制、owned集合、allocated／copied累计、freeze位置和writer存续周期不改；不改`state.go`泛型页。
- 不改SHA算法、domain、消费者、缓存资格、浮点计算或有限值准入；不改schedule字段、DTO、ABI、预算／retained计量、dirty／pending／resident／tick／Order、Stage／lease、历史与保存。无池、全局或跨调用缓存、全图新增扫描、线程、GC参数或额外防御分支。

174B原字节合同如下；所有整数均LE，Dirty仍扩为U32，float32只取原bits，含负零、subnormal及内部NaN/Inf位型，不做规范化。

| 偏移 | 原字段 |
|---|---|
| 0／4／8／9 | ID U32／Dirty U32／Flags U8／LastUse U32 |
| 13／45／77／109 | BuiltPaletteKey／ExecutedWPMKey／StoredBoundsKey／CacheKey，各32B |
| 141／153 | StoredBounds.Min／Max，各三个F32Bits |
| 165／173 | PendingAuthorOrder U64／CachePresent U8，严格0或1 |

新缓冲只替代原编码临时正文，不成为返回根的所有者；不把少分配解释成较小Owned／Retained，也不降低预扣。按[接口](INTERFACES.md)的同体地形与成本、[D-01](RENDER-BEHAVIOR.md)的scope／checkpoint／旧flight、[D-02](EDIT-SAVE-DEPENDENCIES.md)的真实M、selector与保存合同，现8／24／32MiB及原候选／实例门保持。

## 白名单与编辑影响

审定后的唯一产品为上述`schedule.go`；新增正确性文件`internal/war3/cliff/schedule_alloc_test.go`，独立benchmark文件`internal/war3/cliff/schedule_alloc_bench_test.go`，以及此计划末的真实结果。其余产品、测试、共享文档、版本、标签、go.mod／go.sum、第三方／gitlink、主工作树和暂停worktree不改。

冷建、暖维护、笔刷／UndoRedo与WPM后置Bind都会经过相同键链；本批只消编码临时分配，保局部COW及旧根。`prepareSchedule`在每次真实Stage后`writer.freeze()`撤销写权，后续必须复制；不得为少分配延长epoch。新编码不增加首次编辑工作，不改raw Height保暖P0、真实M刷新P1／touched、selector反馈、完整历史和保存写集。原地图Save0，根负责实际观察与清理。

## 定向正确性

新增两个父`TestR86ajScheduleChunkEncoding`、`TestR86ajSchedulePageEpochKeys`：前者使用事前固定174B字面expected，覆盖所有字段／整数高位、四Key、六个特殊F32Bits及CachePresent两值，并验证追加前缀不被覆盖；不从got回填。后者用未改的`pageSet/pageInstall`及独立冻结编码正文核页／pending键，覆盖ID255/256跨叶、同epoch重复修改、freeze后再写、零值／clean-dirty切换；检查旧根／已封Stage正文不变，页键和原Owned／Copied／Allocated口径不变。内部字段断言旁用中文注明当前源码来源，不复制旧编码器当oracle。

只复用以下九个完整原父及全部子项，连同两新父做CPU／race，不跑全仓或新增矩阵：

- cliff：`TestR11RampTopologyDependenciesSurfaceAndCOW`、`TestR11RampSpecialGroundStageIndependentBits`、`TestR11RampPaletteEpochAndDeferredFallbackReference`、`TestR21NativeSchedulePathingProducerMatrix`、`TestR21NativePathingPhysicalPassPolicyAndBuildOrder`、`TestR25NativeTileQueryMode1UniformAndMask8`、`TestR87ScheduleIdleMatchesMaintenance`。
- editdoc：`TestR11TerrainScheduleColdScopeOrderAndPNStages`、`TestR21MaintenancePathingSaveRecoveryHistoryAndBudget`。

批准后两包串行，CPU各`-count=1 -timeout=120s`、race各`-race -count=1 -timeout=360s`，run采用上述完整父的锚定并集；记录实际命令、源码与退出状态。失败收齐并定位，修齐后只复验相关父，保失败原件。原render／GPU／原图编辑Save不纳本批正确性矩阵；本层不冒实际帧或加载／内存收益。

## 一个代表性benchmark与接纳

建议`BenchmarkR86ajScheduleEpoch`独立放在bench文件，只使用基线已有的`pageGet`、`scheduleSet`、`scheduleWriter.freeze`等稳定入口与现字段，不调用新编码签名。由根将同一bench文件overlay到`11fec17`基线，避免复制旧实现或新框架。固定256个连续块，输入冷root在计时外准备；计时内clone小root，逐块模拟现首Build的Dirty清零／built key更新→真实Stage式freeze→resident／LastUse写入，末尾按现次序建cache。保每块freeze边界，不把一批256块合成一个写epoch；最终页键进入sink，报告ns/op、B/op、allocs/op。它覆盖反复256项叶hash及冻结后COW，代表画像中的调度键周转，不冒完整几何、Doc编辑尾延迟或整图加载。

根统一每版本仅一次`-bench '^BenchmarkR86ajScheduleEpoch$' -benchmem -benchtime=300ms -count=3 -run '^$'`；本工作树不自行运行benchmark或产品。比较三次分布，不选最好值；要求正确性逐字节／键／原子边界保持、分配可重复减少且无可重复CPU退化。若只改善分配则如实记录，整图自然内存与加载由根另按现入口观察，不从583MB或cum相加预报Private／wall改善。

## 环境、产物与当前状态

工具从主树`tmp/r77-attachments-20261031/root/environment-r0/tools.json`发现，继承`tmp/r86j-remove-512m-20261102/environment.json`的既定工具环境及TEST/off；执行前将会写入的临时／cache路径限定本工作树，buildwork／test.exe仅主树`bin/0.17.52/verification/r86aj/`独立槽。根已提供本树ignored `tmp/perf-env/local.mod`／`local.sum`，Go argv须带`-modfile=tmp/perf-env/local.mod`；只读主树Kaiju依赖pin为`7f68f14cca44633ca5b85c2193262bd2bedddab8`，来源见本树`tmp/perf-env/environment.json`，不初始化或修改第三方。

本轮工具／日志只写本树`tmp/`，总上限128MiB；根负责清理。config任何读写／stat及文件hash禁，协议／编码SHA原语义保持。不推送、不打标签、不改写历史。当前仅完成源码／既有画像／合同的只读核对与本计划；未运行Go、测试、benchmark、产品或新采样，未作性能结论。计划独立中文提交后冻结，等根审定再产品。

## 2026-11-03 实现待验检查点

根审定后已完成一产品／两新增测试文件，改动限本计划白名单。174B字段与SHA输入原序、局部缓冲借用、writer周期和页／预算计量保持；独立bench只使用原稳定入口，其语义已由根冻结并在旧产品首编运行exit0，性能原件由根保管。本工作树没有运行benchmark或产品。

三Go文件gofmt一次exit0；实际`go env`记录GOTELEMETRY=off、GOTELEMETRYDIR为既有r76 telemetry、GOFLAGS含readonly与本树modfile、GOTMPDIR为主树bin的r86aj独立槽。根明确要求复用既定GOCACHE／GOMODCACHE，撤销另开冷cache的准备方向；仅buildwork／test.exe另槽，不抬预算。原执行环境／脚本暂在本树`tmp/perf-env/`与`tmp/r86aj-validation/`；最终由根归档到主树`tmp/r86ai-parallel-perf-20261103/lanes/r86aj/`，保留原工作树来源。

本检查点仅做格式／环境及源码和固定预期静态核对，尚未运行两包CPU／race；不称正确性验收或加载／内存优化完成。先独立保存实现待验提交，再按上列11父执行并追加实际结果。

## 2026-11-03 定向正确性结果

实现待验检查点及本次四项实际source均为`6340c758bbcc46810604fe43affaed7c4e8d3fd3`；执行前后工作树干净，无修复或复验。四项串行均完整首遍exit0，CPU／race各11父49项含父PASS，无FAIL／SKIP／panic／DATA RACE；不合并跨模式数字冒更多覆盖。

| 模式／包 | 完整父／含父PASS | 结果 |
|---|---|---|
| CPU／cliff | 9／40 | exit0；174B字面编码、跨叶、私有epoch／freeze与原直接回归通过 |
| CPU／editdoc | 2／9 | exit0；同体调度及维护历史／预算／夹具保存冷开通过 |
| race／cliff | 9／40 | exit0；同一完整范围，无竞态报告 |
| race／editdoc | 2／9 | exit0；同一完整范围，无竞态报告 |

确切argv、环境、source与父名单均在下列result原件；统一带本树modfile、count1，CPU timeout120s／race360s，test.exe与Go buildwork在主树`bin/0.17.52/verification/r86aj/`。bench文件随本次cliff包首编通过，但本工作树未执行benchmark、产品、GPU、原图编辑Save或新采样；性能由根统一比较，不凭本结果声称实际Private／加载或编辑尾延迟改善。

原执行工作树为`E:/_Project/war3/model/terrain-studio-kaiju-v3/tmp/wt/r86aj-schedule-alloc`。根合入前将以下15文件保留原相对目录归档到主树`tmp/r86ai-parallel-perf-20261103/lanes/r86aj/`；本代理不复制到主树或自行清理。精确保留文件共111286B＜128MiB，仅为这些文件的末次量，不冒连续峰值或所有build scratch。

- `tmp/perf-env/local.mod`
- `tmp/perf-env/local.sum`
- `tmp/perf-env/environment.json`
- `tmp/perf-env/validation.ps1`
- `tmp/perf-env/run-correctness.ps1`
- `tmp/r86aj-validation/environment-r0.json`
- `tmp/r86aj-validation/go-env-r0.json`
- `tmp/r86aj-validation/cliff-cpu-r0.log`
- `tmp/r86aj-validation/cliff-cpu-r0-result.json`
- `tmp/r86aj-validation/editdoc-cpu-r0.log`
- `tmp/r86aj-validation/editdoc-cpu-r0-result.json`
- `tmp/r86aj-validation/cliff-race-r0.log`
- `tmp/r86aj-validation/cliff-race-r0-result.json`
- `tmp/r86aj-validation/editdoc-race-r0.log`
- `tmp/r86aj-validation/editdoc-race-r0-result.json`

四项来源归档入口：[cliff CPU](../tmp/r86ai-parallel-perf-20261103/lanes/r86aj/tmp/r86aj-validation/cliff-cpu-r0-result.json)、[editdoc CPU](../tmp/r86ai-parallel-perf-20261103/lanes/r86aj/tmp/r86aj-validation/editdoc-cpu-r0-result.json)、[cliff race](../tmp/r86ai-parallel-perf-20261103/lanes/r86aj/tmp/r86aj-validation/cliff-race-r0-result.json)、[editdoc race](../tmp/r86ai-parallel-perf-20261103/lanes/r86aj/tmp/r86aj-validation/editdoc-race-r0-result.json)。归档后可删除本次新worktree及测试scratch，清理由根按新职责完成；旧暂停worktree、共享cache和其它会话不纳本批清理。
