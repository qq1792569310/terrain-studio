# R86at：PRE2 冻结 Live 的只读消费计划

2026-11-03。当前仅源审／草案，不是产品授权。唯一阶段沿[当前表](CONSTRUCTION-PLAN.md#当前状态)。工作树 `tmp/wt/r86at-pre2-publication`，分支 `codex/r86at-pre2-publication`，基线 `db5c1a8d6464ddbdc7979d4883363c068bc275d0`，接手时跟踪改动为空；根已确认产品仍为正式 `1eb`。R86ap最终报告维护 `3692c2d` 不替换旧profile或产品来源。

## 1. 结论与证据边界

首批只建议消除 **已冻结 snapshot.Live → renderer 的 Emitter getter 再复制**。保原 `Emitter` 独立副本语义，新增明确只读借用，生产仅换一个调用点。Mutable system→snapshot 的必要隔离仍在，不改 WarmClone、pose／globalStep、RNG、时钟、作者checkpoint、暖恢复或旧flight。

根已有实际1eb自然稳态原件位于主树 `tmp/r86ap-frame-cost-20261103/`：`profiles-after-r0/steady.cpu.pprof` 的既有后处理 `steady-cpu-{flat,cum}-after-r0.txt` 显示10.09s窗口／11.86s CPU samples、publish累计2.79s、GC累计1.54s、preparePRE2Frame累计0.86s。它们为inclusive CPU，不能相加，也不能将整个publish／PRE2准备时间归因于一个getter；本轮不重采profile或跑bench。

根给定现成 `tmp/r86al-residency-20261103/load-r86ap-final-product-r0.json` 的 `effects.Runtime` 为全进程 PRE2Cost：Prototype40／Model413／Emitter1268／AllocatedParticles47640／LiveParticles4087／RuntimeBytes2639808，`effects.FrozenBytes=540144`。全系统可含其它Doc／retired，不等于当前Doc snapshot 的 Live 总数。当前帧实际N未知，不新增采样，不把全系统数或FrozenBytes当本项可省值；实际Private仍约1.49GB未达目标。

## 2. 当前真实调用与持有链

生产共六个 `beginEffects` 调用点，统一由 [ribbon_runtime.go](../internal/app/ribbon_runtime.go) 207–232 行进入 [pre2_runtime.go](../internal/war3/mdx/pre2_runtime.go) 93–166 行；每次成功进入 `BeginStep` 恰有一次 `WarmClone`，不在每模型循环另clone：

| 路径 | 每次该路径的完整clone／snapshot数及边界 |
|---|---|
| [process_runtime.go](../internal/app/process_runtime.go) 119–149 行 globalStep | 初次wall／frozen为0；有效推进1 clone、0 render snapshot，成功后独立接纳system／stepSerial。 |
| [effect_frame.go](../internal/app/effect_frame.go) 204–230、443–525 行新pose | 1 clone、1 SnapshotForRender；plain PublishParams及mixed node Publish均会进入实际stepEmitter，不是纯draw候选。 |
| [scalar_runtime.go](../internal/app/scalar_runtime.go) 455–607 行reframe | 1 clone、1 SnapshotForRender；该路径不做pose，但仍涉及完整stamp／预算／提交，本批排除。 |
| [shore_runtime.go](../internal/app/shore_runtime.go) 300／607 行冷安装、热作者变化 | 每次各1 clone，属于独立构造／退休事务，不按帧复用。 |
| [effect_resources.go](../internal/app/effect_resources.go) 521 行Doc关闭 | 每次1 clone，保实际退休尾与其它Doc。 |

同一owner轮若既有效globalStep又新pose，静态链为两次独立clone；不是采样测得的每帧固定次数，暂停／等待／重送分支不同。不能把它们合并成一次接纳：pose失败必须保此前已接纳的globalStep。[effect_frame.go](../internal/app/effect_frame.go) 162–179 行的scope延期或直接借已接纳bundle分支可为0次。

[pre2_snapshot.go](../internal/war3/mdx/pre2_snapshot.go) 235–250 行只为当前Doc冻结metadata和实际Live粒子，每行 `make(...,0,len(e.live))`，自有cap=N；不导出完整pool／free／RNG。完整逻辑摘要仍读全部有效槽、cap、live／free及随机续态，不能因draw字段不展示就删除。`d.lastSnapshot`／`lastBundle.input.PRE2` 持此不可变快照。

唯一生产PRE2 getter是 [pre2_frame.go](../internal/render/pre2_frame.go) 113 行：每次 `preparePRE2Frame` 对每个snapshot row调用一次 `Emitter(i)`；[pre2_snapshot.go](../internal/war3/mdx/pre2_snapshot.go) 29–35 行为每个非空Live再 `append` 整份复制，然后 `pre2Draw.emitter` 保持该副本。重复Prepare尝试也会重复该复制，和system候选clone不同域。

## 3. 单调用点最小接口

拟新增 `(*PRE2RenderSnapshot).BorrowEmitter(index int) (PRE2EmitterSnapshot, error)`：保持原nil／索引错误，metadata结构值返回，Live slice只读共享已冻结正文，禁止调用者写元素或append。原 `Emitter` 仍返回独立Live副本，可由它调用新校验出口后照旧复制；不新增状态、registry、cache、lease、clock、ABI、Key或DTO。

生产只将 `preparePRE2Frame` 的这一处getter换为Borrow。已核全部后续生产消费者：`pre2ParticleOrder` 新建 `[]int`／`[]pre2Depth` 排序；`pre2QuadGeometry` 取粒子结构值并写新vertices／indices；`pre2DrawHash` 顺序只读Live；`sort.Slice(p.byModel[..])` 只排序draw指针，不原地改Live。其它PRE2 geometry／收集／完成摘要也只读；RIBB、weather getter不改。

renderer复制metadata后持有的Live slice本身强持对应冻结数组，即使publisher换下一snapshot、旧snapshot头退出，当前draw及尚被消费者引用的旧draw仍可读原正文。它不指向ProcessRuntime可写pool；下一Step／发布仍创建新冻结Live。packet已有顶点／索引、资源ref、push及原lease／completion边界不变，不为了借用另加快照owner或延长旧flight。

## 4. 字节规模与归账

令本次输入snapshot所有row的Live总数为N（包括retired和未实际draw条目），其中非空row为E。当前这一完整getter扫描会额外复制 `36*N` 字节粒子记录，并有E次源级数组分配请求；Borrow去掉这一层数据copy。实际B/op还受append容量／allocator rounding影响，N未测则不报真实每帧定量收益，也不以CPU父热点或上轮0.4%结果预测FPS／Private。

| 既有账／持有 | 本批政策 |
|---|---|
| `PRE2Cost.RuntimeBytes`、WarmClone 2×峰值与baseBytes | 完全不改；仍按完整真实pool／目录cap。 |
| C的快照预留、`EffectSnapshot.FrozenBytes` | 完全不改，仍保原冻结／metadata额度；借用不冒publisher零持有。 |
| B的 `pre2Frame.stats.OwnedBytes`／`pre2HeldBytes` | 仍计B强持的Live backing和原quad／工作区／GPU页；借用不是0字节。当前冻结Live cap=len，原 `len*Sizeof(PRE2LiveParticle)` 项即真实slice容量，不需改变表达式或预算常量。 |
| C／B同时持同一Live | 沿既有各域保守准入，重叠计费不称物理并集；不引入跨owner去重账或凭省copy释放旧frame信用。 |

作者／热编辑／Undo／恢复继续同一冻结输入与原资源，不新增读包、重解码或重模拟；旧公开getter的写隔离保留。性能收益仅待根决定如何沿已有观察承证，不新建profile／bench矩阵。

## 5. 待根审定的五文件范围与直接验证

| 文件 | 首批范围 |
|---|---|
| `internal/war3/mdx/pre2_snapshot.go` | 新只读BorrowEmitter及中文合同；保原Emitter独立copy。 |
| `internal/render/pre2_frame.go` | 唯一生产调用点改Borrow；预算和其它消费者不改。 |
| `internal/war3/mdx/pre2_runtime_test.go` | 原隔离父中加两次Borrow同正文、旧getter副本可写、后继Step／退休不改旧借用、错误索引断言；不写borrow正文。 |
| `internal/render/pre2_lifecycle_test.go` | 原旧flight父中核实际renderer持冻结Live，后续发布／准备及旧包完成仍保原粒子／几何／hash；不加GC或新GPU。 |
| `docs/R86at-PRE2-PUBLICATION-PLAN.md` | 本文冻结接口／只读合同、预算及实际限定结果。 |

跨MDX／render由根先协调审定，不动B的ordinary nodes／scalars文件、app、全局施工表、第三方或版本。首批不扩reframe事务、合并clone、COW池或冻结框架；上轮只读目录及Doc读缓存保持。

拟只做两包5个完整父CPU／race各一次：mdx的 `TestR13PRE2RetiredLifetimeAndWarmCandidateIsolation`；render的 `TestR13PRE2FrameIdentityAndFailureAtomicity`、`TestR13PRE2FlightCopyOnWriteAndReceipt`、`TestR13PRE2DerivedRecoveryAndRetirement`、`TestR13PRE2BudgetAndGPUPrepareRetry`。包内精确锚定 `-run`，`-count=1 -p=1 -json -timeout=180s`；旧flight完成仅沿既有模拟票据，不冒真实GPU。失败保原件、定位后仅复验受影响项，不扩全仓或数学矩阵。

审定前不执行上述命令。若后续获授，沿根提供的工具／full-off环境、原共享GOCACHE／TEST_TELEMETRY_DIR与ignored `-modfile=tmp/perf-env/local.mod -mod=readonly` 固定只读依赖，不初始化FW／gitlink。日志／scratch仅本wt `tmp/r86at-pre2-publication/`、上限64MiB；buildwork／test.exe仅根给定 `bin/0.17.52/verification/r86at/` 新槽。根统一性能／产品、合并与受控清理，owner不清理／派生。

本草案只做当前源码、现成profile与根给定规模口径核对；保存前核链接、diff及单文档暂存白名单。未改产品／测试，未Go／gofmt／test／bench／run／采样，未读取或stat配置、计算文件hash、触碰FW或已清旧wt。

## 6. 2026-11-03 根审定与完整实现检查点

根已审定草案 `2e4cc672fe3ae8e4e54be5214e491fb25d51ebd9` 的五文件整批范围，D承接唯一render接线，B只做app普通nodes／scalars。实现仅新增只读 `BorrowEmitter`、让旧Emitter继续复制Live，并替换唯一生产getter；WarmClone／reframe、C／B预算原表达式及保守准入均未改。

mdx原父增加两次借用同冻结正文、cap=len、nil／越界错误、旧getter独立副本及候选后继推进不改旧借用的断言；render原旧flight父实际核draw引用来自冻结Live、后继发布／准备和旧packet完成／归还后的原值保持。未写借用元素，不增加父、类型、GC或GPU夹具。

根另要求的最小成对bench仅为 ignored `tmp/r86at-pre2-publication/bench/pre2_borrow_r86at_bench_test.go`，不入产品提交，不新增runner。它复用原 `r86anPRE2Setup`，固定同一真实冻结snapshot；`BenchmarkR86atPRE2FrozenEmitterScan` 两子项分别用旧Emitter／新BorrowEmitter扫描全部row并消费相同粒子字段，ReportAllocs且计时外报告实际rows／nonempty／N／输入Live字节。该规模不是实图N，owner不执行bench；根统一使用既有overlay入口。

根临时内存观察窗口内owner只完成源码／测试／夹具定义与格式化，没有Go CPU／race；根已通知该窗口结束，之后才可按既定五父首遍执行。临时软内存目标实验与本源码优化分开，不引入或继承GOMEMLIMIT产品策略。本实现检查点仅完成四Go产品／测试文件及ignored夹具格式化、五文件diff／暂存核对，尚待correctness及根成对基准。

## 7. 2026-11-03 限定 correctness 首遍结果

本次接手保留D的完整实现来源 `7323ff8c49b1148e1af781560cbe8748a19ba2de`，执行前及四命令记录的跟踪改动均为空；未重做实现或格式化。前owner保存实现后因远程上下文整理报 `Selected model at capacity` 终止，根移交前已核尚未启动Go、没有结果或实际环境JSON，不是测试失败。新owner沿原 `enter-env.ps1`／`run-correctness.ps1`，根仅批准后者增加可选Overlay参数；四命令均以根给定 `tmp/r86as-publication-perf-20261103/r86at-bench-overlay-r0.json` 编译冻结bench定义，未执行bench。夹具仍为2,963B、mtime UTC `2026-11-02T22:27:44.6066192Z`。

| 首遍命令 | 通过父／子 | 失败／跳过 | 退出码 |
|---|---:|---:|---:|
| CPU mdx | 1／0 | 0／0 | 0 |
| CPU render | 4／0 | 0／0 | 0 |
| race mdx | 1／0 | 0／0 | 0 |
| race render | 4／0 | 0／0 | 0 |

筛选精确沿第5节五父，各包均为 `test -modfile=tmp/perf-env/local.mod -mod=readonly -p=1 -work -json -count=1 -timeout=180s -run <原锚定筛选> [-race] -overlay <根overlay> <原包>`，没有重跑。CPU／race各5父0子，日志无 `DATA RACE`；执行窗口UTC为 `2026-11-02T22:41:16.2646213Z` 至 `22:41:59.2384614Z`，四命令结束即向根报告本owner Go静默。

实际Go环境为windows／amd64／v1、CGO1、共享原GOCACHE与 `TEST_TELEMETRY_DIR`、GOWORK／GOPROXY／GOSUMDB off，实际 `GOTELEMETRY=off`、`GOTELEMETRYDIR=tmp/r76-preplaced-dead-20261031/telemetry`（主树绝对路径见原件）；继承的GOMEMLIMIT／GOGC／GODEBUG均空。依赖沿只读main FW `7f68f14cca44633ca5b85c2193262bd2bedddab8` 的既有local.mod，四个Go buildwork留在根给定 `bin/0.17.52/verification/r86at/correctness-r0/go-work/`，未清理。实际argv、环境、源状态、完整JSON日志及外部overlay来源由[精确归档清单](../tmp/r86as-publication-perf-20261103/lanes/r86at/tmp/r86at-pre2-publication/archive-files-r0.json)逐件列出，清单自身也在files内；本wt本轮scratch及perf-env合计低于64MiB。
根已实际归档18件、30,228B，包含清单自身；[归档回执](../tmp/r86as-publication-perf-20261103/lanes/r86at/root-archive-receipt.json)位于同一归档lane目录。

根统一成对bench首遍退出0，实际源仍为 `7323ff8`、status为空，汇总原件为主树 `tmp/r86as-publication-perf-20261103/pre2-borrow-comparison-r0.json`，raw／result保根原 `edit-bench-r86at-paired-r0.*` 来源。两项同一冻结snapshot扫描778行、776非空row、3,104Live、输入Live111,744B；旧Emitter三次ns/op为82,624／126,966／149,490，Borrow为50,952／41,433／36,841；中位126,966→41,433ns/op，111,746→0B/op，776→0allocs/op。此结果只证该扫描层机制，不外推实图N、FPS、Private或整帧零分配。

此处仅限定离线correctness及根给定扫描层bench；没有产品构建／真实GPU／HTTP／Save／PNG／冷重开，owner未自行运行bench或采样。旧flight只为既有模拟票据，最终组合产品及编辑收益尚待根集中承证；旧1eb EXE与自然profile保持其原来源，不迁挂至本源码。
