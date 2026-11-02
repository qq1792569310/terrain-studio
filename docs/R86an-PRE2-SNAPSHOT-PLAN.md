# R86an PRE2 暖克隆只读目录复用计划

2026-11-03。本文只提议复用当前源码已证构造后不可变的 PRE2 emitter ID 目录，不改粒子池、模拟或快照正文。阶段与总体目标沿[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。本检查点仅计划与源码核对，根审定前不改产品、不执行 Go／测试／bench／产品。

## 1. 来源与调查边界

- 独立工作树为 `tmp/wt/r86an-model-resident`，分支 `codex/r86an-model-resident`，接手基线 `172414ce85add96487718dea06ccbba46c92ba9b`；接手时跟踪改动为空。
- 既有组合实际 build／bench／画像／正式产品来源仍为 `69ade14baa090f20f1c4913c6dcfff9f1e5c5bb8`，见[组合限定报告](ACCEPTANCE-R86ai-PARALLEL-PERF.md)。后续维护 HEAD 不替换实际产品来源。
- 根主树 `tmp/r86al-residency-20261103/natural-far-inuse-flat.txt`／`natural-far-inuse-cum.txt` 是已有自然 allocs 选择 `inuse_space` 的后处理：sample total 268.53MB，其中 `WarmClone` flat 10.10MB、`compileClassicGeo` 10.80MB、`prepareModelSnapshot` 9.01MB。采样最多滞后两个 GC 且含尚未回收对象，不能称精确 live、泄漏或可全部省掉的正文。
- 根主树 `tmp/r86ai-parallel-perf-20261103/far-minus-reopened-flat-after-r0.txt` 的 `WarmClone` flat 78.91MB 是混有正常帧、placements 与相机的累计周转；不作为一次相机成本或驻留收益。原报告的 Private 约 1.4–1.55GB 未改善事实保持。
- 本轮只审 `WarmClone`、直接调用者和 ID 目录的生产写入；不泛查 MDX parser、GEOS、GPU、所有效果或其它分配热点。三份只读参考只作候选背景，本计划的可实施事实均由下列当前源码支撑。

## 2. 直接调用与实际持有

`PRE2System.BeginStep` 在 [pre2_runtime.go](../internal/war3/mdx/pre2_runtime.go) 90–128 行统一调用 `WarmClone`，其生产宿主入口为 [ribbon_runtime.go](../internal/app/ribbon_runtime.go) 207–232 行的 `beginEffects`。PRE2 system 属进程 FIFO owner，包含所有 Doc 的原型、模型与退役尾，不能按当前可见 Doc 或 live 数量截断。

| 直接消费者 | 当前行为与不能合并的边界 |
|---|---|
| [process_runtime.go](../internal/app/process_runtime.go) 119–149 行 `globalStep` | 克隆候选、真实 `Step(seconds)` 完整成功后接纳 `r.system`、推进 stepSerial 与 wall 基点。 |
| [effect_frame.go](../internal/app/effect_frame.go) 204–230、443–525 行 | 真实 pose 只建一次候选，所有发布、快照及计量成功后接纳；此前全局 Step 已独立接纳，pose 失败不能撤销它。 |
| [scalar_runtime.go](../internal/app/scalar_runtime.go) 455–607 行 `reframeEffects` | 重送仍 `beginEffects`，以新 stamp 重封独立快照，最终接纳候选；本轮不改此入口或引入共享可写 system 的特例。 |
| [shore_runtime.go](../internal/app/shore_runtime.go) 299–310、606–617 行 | 冷安装与热作者变化分别建候选，构造／退休及 CRT 事务成功尾共同接纳；不缓存跨事务候选。 |
| [effect_resources.go](../internal/app/effect_resources.go) 513–558 行 | 关闭 Doc 时候选退休实例、释放不用原型；旧退役粒子与来源继续按实际引用保活。 |

`r.system` 持当前可写模拟根；`effectDocument.lastSnapshot` 和 `lastBundle.input.PRE2` 持独立 `PRE2RenderSnapshot`。[pre2_snapshot.go](../internal/war3/mdx/pre2_snapshot.go) 235–250 行复制实际 live 粒子到快照，29–35 行 getter 再复制 `Live`；[pre2_frame.go](../internal/render/pre2_frame.go) 80–126 行由 renderer 读取此冻结出口。旧 frame／flight 继续持原自有正文，不借 live system。画像中的 `prepareModelSnapshot` 是另一条 GEOS 采样／缓存链，本轮不修改。

## 3. 已核写集与最小改法

### 3.1 仅可复用的正文

| 正文 | 当前全部生产写入与后续读者 | 提议 |
|---|---|---|
| `pre2Prototype` 头及 `emitters []uint64` | `RegisterPrototype` 286–294 行先构造完整新头、顺序 append 新 ID，最后发布到 map；此后仅由 clone、Cost、Release 等读取。 | `WarmClone` 保独立 prototypes map，值直接引用原不可变头，不逐次新头／复制 ID 数组。 |
| `pre2Model.emitters []uint64` | `CloneInstance` 319–331 行先构造完整新目录后发布；PublishParams、PublishModelNode、RetireInstance、ModelReferences 与摘要仅读取 ID。 | `WarmClone` 仍逐个复制可写 model 头，沿其 slice 头复用只读 ID 数组，删除重复 append-copy。 |

已额外核对重复 ID、替换及出口：`RegisterPrototype` 270–274 行同 ID／同 DefinitionKey 直接成功返回，异 Key 拒绝，不改已有头或目录；`CloneInstance` 306–307 行同模型 key 在构造前拒绝。`ReleasePrototype` 397–401 行只读取目录、退休本候选 emitter 并删除本 map 项；之后相同 ID 再注册仍创建新头／新数组，不原地覆盖旧头。模型退休只改各自 model 头、emitter 与所属 membership，不改 model 的 ID 数组。

这些 ID 目录无公开 slice 出口，也不含 system、emitter 或粒子池指针。[pre2_definition.go](../internal/war3/mdx/pre2_definition.go) 57–87 行定义 getter 另分配返回值；快照 getter 保原复制。共享 ID 数组由普通强 Go 引用保活，不引入租约、池、COW、跨 Doc 缓存或旧 root 的反向引用。

### 3.2 保持完整复制的正文

- 三个 map 仍各自新建，models／emitters 的所有可写头仍独立；`pre2Model` 的 retired、time、published、域绑定及 emitter 的参数、hint、flags、world、accumulator、局部 RNG 均不共享。
- held／active／retired membership、particles／live／free 仍按原 len／cap 分配、复制，并保原目录顺序、粒子槽和空闲链。定义指针原本已经共享，不重复建设定义缓存。
- [pre2_snapshot.go](../internal/war3/mdx/pre2_snapshot.go) 172–181 行逻辑摘要包含 particles 的 len、cap、全部 len 内槽（包括已 free 的旧记录）及 live／free 顺序。因此不能把池压成 live 正文、缩 cap、清旧槽或弱化摘要。原实现已只 `copy` len，不是在复制未存在的 cap 正文。
- 不合并 globalStep／pose，不降低更新率、精度、效果数量或预算，不改真实时钟、RNG 消费、身份、来源、代次、候选失败／接纳、旧 flight／recovery／retirement。

### 3.3 预算与预期收益的界限

`WarmClone` 的原 `2*Cost.RuntimeBytes` 预拒绝、`out.baseBytes`、`sums`、`Cost`／`budgetCost`／owned 口径全部保持。这是原保守双份准入上界；共享后也不据物理复用下调计量或扩大可接纳输入，不把该逻辑值称为实际分配或容量下降。

若 P 个原型、M 个模型且各 ID 目录非空，源码层面每次 clone 可取消 `2P+M` 次分配请求，省下两类 ID 数组与 P 个 prototype 头；数值仅为源级操作数，不含 allocator rounding 或 GC。粒子池和 emitter 头的大部分开销仍在，不能承诺省掉样本中 10.10MB，更不能等量外推 Private。是否有可接受的实际收益，由根的同输入 before／after bench 判定；无收益就如实收口，不扩成新框架。

## 4. 写入白名单与编辑影响

本次审定前仅新增本文件。根审定后的完整产品／测试白名单仅为：

| 文件 | 实际改动 |
|---|---|
| `internal/war3/mdx/pre2_runtime.go` | 在两处类型／clone 就近注明构造后 ID 目录只读；WarmClone 共享 prototype 头和 model ID 目录，其余复制与预算原样。 |
| `internal/war3/mdx/pre2_warm_clone_r86an_test.go` | 一个直接行为测试与一个完整克隆／推进／旧快照消费 bench；复用现有合法 PRE2 文本与公开编译／构造接口，不另造框架。 |
| `docs/R86an-PRE2-SNAPSHOT-PLAN.md` | 计划与后续实际有限结果、来源及未运行边界。 |

不需要 app、render、公开接口、D-01／D-02 合同变化；若实际实施需要跨 owner 修改，先交根裁定，不自行扩白名单。主树只读，不改 AGENTS、全局施工表、第三方／gitlink／go.mod／版本，不初始化本工作树的 Kaiju。

作者热编辑经过的 BeginStep 同样减少重复目录分配，不新增 I/O、锁、全图重建或额外扫描。局部增删仍只改本候选 map／可写头，新对象目录新建，旧候选及历史／恢复持有保持；Save 写集与原资源保护不变，原图只读 Save0。基准与定向 correctness 不能代表全部编辑无退化，真实产品及编辑观察仍归根。

## 5. 审定后最小验证集

### 5.1 定向 CPU／race

新增 `TestR86anPRE2WarmCloneImmutableDirectories` 只验证共享引入的行为风险：合法两 emitter 源真实构造并出生后冻结旧 snapshot；从同一根各建候选，覆盖重复原型同／异 Key、重复模型 key 的原拒绝／零额外 CRT 抽词，候选独立退休／释放并重注册原型与构造新模型。随后通过公开 getter 消费原根及旧 snapshot，确认原 DefinitionKey、模型引用和冻结粒子不受影响；新候选仍能实际推进。复用原 getter 隔离断言，不逐字段镜像整个私有结构。

固定直接父测试如下，各包精确锚定 `-run`，CPU／race 各一遍，共 9 父；不匹配其它 PRE2 数学／GPU 父，不扩全仓：

| 包 | 必需父测试 |
|---|---|
| `./internal/war3/mdx`（5） | `TestR86anPRE2WarmCloneImmutableDirectories`；`TestR13PRE2ConstructorCloneHeldAndSharedCRT`；`TestR13PRE2RetiredLifetimeAndWarmCandidateIsolation`；`TestR13PRE2BudgetsPrecedeCRTAndWholeCandidateCopies`；`TestR86iPRE2BudgetSumsMatchCost`。 |
| `./internal/render`（2） | `TestR13PRE2FlightCopyOnWriteAndReceipt`；`TestR13PRE2DerivedRecoveryAndRetirement`，承旧 packet／模拟完成／lease 与暖恢复直接边界。 |
| `./internal/app`（2） | `TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort`；`TestR13ShoreLocalRebuildPureGeometryAndBudgetRollback`，承共享来源、候选失败与局部编辑构造／退休。 |

owner 只在根明确审定上述集合与执行窗口后运行；首轮失败收齐、定位后只复验直接受影响项，保留原失败，不以无 DATA RACE 代替 exit0。

### 5.2 根统一执行的一个完整链基准

提议 `BenchmarkR86anPRE2WarmCloneStepFrozenConsumer`：固定 389 个模型、每模型两个 emitter、一个真实编译原型，规模仅借根既有正式状态的模型数作背景，不冒实际地图 emitter 分布。用公开构造／发布真实出生，预先清除本次 pose 的 global-skip 标记并冻结旧 snapshot；保 source、活粒子、空闲槽与退休尾混合。setup 在计时外，固定源、seed、事件序及实际规模；不手写私有池或替代模拟。

每次迭代从同一已冻结起点调用 `BeginStep`（真实 WarmClone）、`Step(.125)`、`SnapshotForRender`，再由旧 snapshot 的 `Emitter` getter 读取至少一个真实 live 粒子，并保存新摘要／旧粒子值到消费槽；末尾核旧 snapshot 不变。选定 source 年龄须使 `.125` 真正改变位置或年龄，不能只清 0x40 造成空推进。该基准包含真正克隆、实际推进与旧冻结消费者，既不把 make-only 当实际链，也不宣称渲染／GPU／FPS。

根用同一 bench 源在基线与实现源分别运行 `-run=^$ -bench=^BenchmarkR86anPRE2WarmCloneStepFrozenConsumer$ -benchmem -benchtime=300ms -count=3`，报告全部三次及中位 ns/op、B/op、allocs/op，必要 setup 规模同步记录。性能与产品均由根统一执行，owner 不自行跑 bench；实际链的剩余大头可使时延重叠，按实记录。根可沿已授权编辑 bench 与真实原图观察核直接影响，不因此新增普通 FPS 大矩阵、独立 GPU 夹具、heap／CPUprofile 或保存冷开矩阵。

### 5.3 工具、产物与执行环境

工具仅从根主树 `tmp/r77-attachments-20261031/root/environment-r0/tools.json` 和 `tmp/r86j-remove-512m-20261102/environment.json` 发现；沿原共享 GOCACHE，不另建缓存或强制冷编译。根已提供 ignored `tmp/perf-env/local.mod`／`local.sum`／`environment.json`，仅 replace 到主树只读 Kaiju pin `7f68f14cca44633ca5b85c2193262bd2bedddab8`。

审定后所有 Go 加 `-modfile=tmp/perf-env/local.mod -mod=readonly`，继承 TEST_TELEMETRY_DIR，保持 GOENV／GOWORK／GOPROXY／GOSUMDB／GOTELEMETRY 的 off 政策、GOTOOLCHAIN=local 及 Windows／amd64／v1。首次执行记录实际 `go env` 的 GOTELEMETRY／GOTELEMETRYDIR 和其余相关字段；环境变量声明不冒隔离证明，不调整 GOGC／GOMEMLIMIT。

脚本、日志与临时 scratch 仅写本工作树 `tmp/r86an-pre2-snapshot/`，单轮上限 128MiB，不复制既有 profile。build work／test.exe／对象仅放根主树分配的 `bin/0.17.52/verification/r86an/` 独立子槽；根负责归档与有范围清理，owner 不自动删除。每次执行记录命令、实际提交／工作区、UTC 时间、退出码、父测试及未运行项；超过 5MB 的日志按规则保头尾及统计。

## 6. 当前检查点的已做与未做

已读当前 AGENTS、施工表、接口／D-01／D-02 相关合同、源码直接链和根给定画像文本；已核重复 ID／删除后重注册与公开 slice 出口，未发现要求跨 owner 改动的必要。本文提交前只做文档 diff、源码行号／路径、引用与暂存白名单静态核对。

本检查点未改产品／测试、未运行 Go／gofmt／编译、CPU／race／bench、产品／HTTP／GPU／图像／Save／恢复冷开，未读取或 stat `config.json`，未计算文件 hash，未启动原客户端或读取原 PE，未清理既有暂停工作树。审定前保持此边界，不把计划保存或源审当优化验收。

## 7. 2026-11-03 根审定与完整实现检查点

根已审定计划提交 `474ed54601d25b17a3ec407ec0b3987d4997077a`，授权 §4 三文件完整实施及 §5.1 固定 9 父的三包 CPU／race 各一次；性能与产品仍归根。本节以后为实施记录，§6 保留计划形成时的未运行事实。

实现仅让 `WarmClone` 的独立 prototypes map 借不可变 prototype 头、独立 model 头借构造后只读 ID 数组；其它 map、membership、可写头、完整池 len／cap／free 槽、摘要、RNG 与原保守 2× 准入／owned 计量保持。新增一个公开行为测试覆盖两候选独立退休／原型重注册、重复 ID 拒绝和原根／旧冻结消费者；未镜像全部私有字段。

唯一新增的 `pre2_warm_clone_r86an_test.go` 已含完整链基准，2026-11-03 向根交付后冻结语义；文件当时 8,197B、mtime UTC `2026-11-02T19:35:26.5806368Z`，不计算文件 hash。before 由根把此唯一文件 overlay 到未含本轮产品变化的源；计时外 probe 确认实际推进，计时内保完整克隆／推进／冻结／旧 snapshot 消费，规模指标在计时结束后报告。owner 不执行 bench，不在根 before 后默改冻结语义。

本实现检查点完成两 Go 文件格式化与三文件 diff／白名单静态核对，尚未运行 CPU／race、bench、产品、GPU、HTTP 或保存。本轮 ignored 环境／执行脚本已就绪；下一步仅在根性能 before 窗口之外记录实际环境并执行上述定向 correctness，结果另作中文检查点。

## 8. 2026-11-03 定向正确性结果与归档交接

实际测试源为实现提交 `d2726532fba1e341ea797b45684f28d6f514698a`，执行工作树仍为本独立工作树；六次命令记录的 docs／internal 跟踪改动均为空。根 before 窗口期间 owner 未启动 Go／env／CPU-race，收到放行后才记录实际环境并运行。此后结果维护提交仅追加本文，不替换实际测试源。

| 包 | CPU 首遍 | race 首遍 | 本轮原件前缀 |
|---|---|---|---|
| `mdx` | 5 父／0 子，exit0 | 5 父／0 子，exit0 | `cpu-mdx-r0`／`race-mdx-r0` |
| `render` | 2 父／0 子，exit0 | 2 父／0 子，exit0 | `cpu-render-r0`／`race-render-r0` |
| `app` | 2 父／0 子，exit0 | 2 父／0 子，exit0 | `cpu-app-r0`／`race-app-r0` |

CPU 与 race 各为 §5.1 精确 9 父／9 终态，六命令全部 exit0、0 fail、0 skip、0 DATA RACE，零修复／重跑；没有新增或扩大矩阵。新增用例真实构造、出生、退休、释放后重注册及两候选／原根／旧 snapshot 消费均已到达目标断言。render 的完成仍为既有模拟票据，不冒真实 GPU。

执行入口为 ignored `tmp/r86an-pre2-snapshot/run-correctness.ps1 -Mode cpu|race -Package mdx|render|app`，实际 Go 参数为 `test -modfile=tmp/perf-env/local.mod -mod=readonly -p=1 -work -json -count=1 -timeout=180s -run <§5.1各包精确锚定表达式> [-race] <对应包>`。逐次参数、UTC、提交、工作区、退出码及父测试在六个同名前缀 `.json`，Go JSON 流在六个 `.log`；汇总另核通过父集合与原冻结名单完全相等。

`go-env-r0.json` 记录实际 Go1.26.0、GOTELEMETRY=off，GOTELEMETRYDIR 与继承 TEST_TELEMETRY_DIR 同为主树 `tmp/r76-preplaced-dead-20261031/telemetry`；GOENV 请求 off、实际查询为空字符串，GOWORK／GOPROXY／GOSUMDB=off、GOTOOLCHAIN=local、Windows／amd64／v1。沿原共享 GOCACHE、根提供 local.mod 与只读 Kaiju pin；GOGC／GOMEMLIMIT／GODEBUG 未设置，未调整 GC，未初始化 gitlink 或改依赖。

精确保留清单为本工作树 `tmp/r86an-pre2-snapshot/archive-list-r0.json`：两执行／环境脚本、六组 log／result、实际 Go env、完整本轮环境、correctness 汇总、清单自身及 `tmp/perf-env/` 三文件，共 21 件、46,677B；本轮两个 ignored 目录当次合计同值，低于 128MiB，非连续峰值，单日志均未超过 5MB。根按清单映射归档到主树 `tmp/r86al-residency-20261103/lanes/r86an/`，原绝对执行位置保留，不由 owner 复制主树。

build work／test.exe／对象仅在主树 `bin/0.17.52/verification/r86an/correctness-r0/go-work/`，当次共 498 文件、462,212,043B；不纳入产品或上述证据归档。owner 未清理，根在归档、合并后按本轮唯一目录受控收口，不触碰旧暂停工作树或此前受阻的 Go work。

## 9. 根统一性能结果与尚未验证边界

根已执行同一冻结文件的 before／after，均首次编译／运行 exit0，各三次 300ms；owner 只读核原件，未运行 bench。before 实际源 `3640941cb54d137db531f07533bf44f670084c8d` 只增加计划，产品等价已验 `69ade14`，使用唯一 8,197B 新文件 overlay，status 仅 `?? nul`；after 为本工作树 `d272653`、status 为空，显式 local.mod。实际完整参数与时点见主树 `tmp/r86al-residency-20261103/edit-bench-pre2-before-r0-result.json`／`edit-bench-pre2-after-r0-result.json`，同名前缀 `.log` 保原三次输出。

| 指标 | before 三次 | after 三次 | 各自中位 |
|---|---|---|---|
| ns/op | 2,949,270／2,607,839／3,071,799 | 3,213,309／2,606,004／2,691,536 | 2,949,270 → 2,691,536；区间重叠，仅作观察。 |
| B/op | 1,575,960／1,575,964／1,575,924 | 1,569,699／1,569,688／1,569,650 | 1,575,960 → 1,569,688，减少 6,272B，约 0.40%。 |
| allocs/op | 三次均 5,469 | 三次均 5,078 | 减少 391，约 7.15%。 |

两边规模均为 389 models／780 emitters／3,104 live／24,832 slots，不靠少画、减少粒子、缩池或改预算换收益。该完整克隆／实际推进／旧冻结消费链证明了本小项的分配请求下降，不能据时延中位宣称稳定加速，更不能外推整图 Private、FPS 或全部编辑性能。收益有限按实收口，不扩范围或追加 bench。

本批尚待根主线串行集成及必要真实产品观察；owner 未运行产品、GPU、HTTP、图像、Save、恢复冷开或全仓，原图 Save0、原客户端／原 PE、配置禁读写与无文件 hash 边界保持。CPU／race 与局部 bench 不冒整体加载、驻留内存目标、完整视觉或 KKWE 编辑完成。
