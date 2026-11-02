# R86ai 冷固定模型目录增量事务计划

日期：2026-11-03。根已审定计划检查点 `dab7266`，整批授权本白名单实现及九父定向 CPU/race 自验，根集中性能／产品验收待做；总体目标仍 active，状态只维护在[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 依据与边界

- 分支 `codex/r86ai-topology-copy`，基线 `11fec17dca5bbe4314822021349e3cf692c4f0cd`；产品沿 `3a5f381`，正式图像构建沿 `253bec1`，不改挂新维护来源。
- 主树 `tmp/r86ah-alloc-space-20261103/loaded-minus-empty-forkTopology.txt` 定位逐模型完整目录复制；自然 alloc_space 首开／重开 forkTopology flat 3555.89／3550.18 MB，不是驻留、Private 或净收益。profile 默认采样、最多滞后两个 GC；inclusive 不相加。
- 实源链为 `prepareSpecialNative → prewarmSpecialOrdinaryPool／prewarmSpecialModel → prewarmFixedModel → forkTopology`。后者逐模型复制 textures、sources、四个 builder map 及累计 manifest，成功又整体替换父目录。
- 热 `CliffPrefix`／`CompileSpecialCatalog` 使用冷封固定池生成逻辑头，不调用 importer 或 fork；保原完整冷预备，不把目录复制、读资源或编译搬到首次编辑、Undo、Save、首用。
- 参考主树 `tmp/V3-PERF-MEM-LOAD-OPTIMIZATION-PLAN-20261103.md` 的 L03／E01–E06 和 `war3dll/work72_v3_render_asset_audit/docs`；报告只作候选依据，当前 source／R86ah 调用栈为本项证据。沿 [接口](INTERFACES.md)、[D-01](RENDER-BEHAVIOR.md)、[D-02](EDIT-SAVE-DEPENDENCIES.md) 的资源强身份、只读正文、失败零发布和保存合同，无公开合同变化。

## 最小实现

1. 仅 `prewarmFixedModel` 改用一次冷模型增量候选；原 `forkTopology` 及其余冷完整包／行／ground 分叉保原路径。
2. 候选独有 textures／sources、objects／textureCache／images／definitions，以及本次 bindings、manifest Objects／TextureRequests／Models；不复制累计目录，不修改父 map 或既存切片正文。未写的 Terrain／Special／Scene 仅只读借用，局部 CliffIDs 仍独立。
3. builder 只添单层私有冷预热基表引用，四类命中先本次、后父表；旧 source 身份通过候选 cliffBudget 的单层只读 source 基表在 `specialRead` 原 prior 检查处取得。实际本次 Size／Read／来源／内容 SHA、候选顺序和同名漂移拒绝全部保留，不按路径偷跳读取。
4. 沿原 `topologyForkBytes` 在候选构造前预留原保守临时上界及 `topology-private-fork` typed 失败顺序；它是准入工作区，不冒实际复制字节。每资源原预扣／cap 退款、去重信用和最终 catalog 账不改。
5. 原 models 和 `u.capture` 全成功后，才无后续可失败步骤地合并新增 map 项及 manifest／bindings 后缀，保持顺序、原 manifest.Models 和 pool 的实际 fact；接纳候选预算、退全额临时 fork 信用并断开两个基表引用。失败只丢本次目录／信用，不污染此前成功 pool、父预算、作者或旧根。
6. 不共享可写 map 给已发布 Prepared，不跨 Open 缓存，不新增全局池／通用事务框架／并发，不调 GC／预算能力，不降低有限域、来源或视觉覆盖。

## 写集与直接检查

- 产品仅 `internal/sceneimport/{cliff_budget,cliff_resources,cliff_textures,cliff_universe,special_resources}.go`；私有字段及定向查找／接纳逻辑就近实现。不触 app／nativehost／Renderer.Status、第三方、版本、公开 DTO／ABI。
- correctness 只扩 `internal/sceneimport/special_universe_test.go` 的两个原 R15 父：成功后源／对象／纹理／manifest 顺序与只读正文同体；重复命中实际仍读；同名来源／正文漂移拒绝；模型后段／capture／预算失败父表、pool、信用原子回退；成功接纳后无基表生命周期扩张。独立输入和 expected 先定，不镜像字段凑覆盖。
- 复用九个完整父 CPU120s／race360s：`TestR15SceneImportSpecialClassifiedUniverseAndSources`、`TestR15SceneImportSpecialReadyFailuresAndPeakCredit`、`TestR6SceneImportCliffBudgetPrecedesDecodeCloneAndRegister`、`TestR6SceneImportCliffNextResourceOverBudgetIsAtomic`、`TestR10SceneImportTopologyCatalogCoversFiniteDomainAndFullN`、`TestR10SceneImportTopologyOptionalBundlePreservesPreviewAndBudget`、`TestR10SceneImportTopologyCatalogStableAcrossSelectionAndRuntime`、`TestR10SceneImportTopologyPolicyReadsWholeAuthorPlan`、`TestR14SceneImportCliffUniverseAppendDiscoveryAndCredit`。授权前不执行。
- 性能夹具白名单另含新 `internal/sceneimport/topology_copy_bench_test.go`：`BenchmarkR86aiTopologyModelFork` 用同一冻结 1024 项目录，对照保留的原完整 fork 与新冷候选，ReportAllocs；不复制旧算法、不扩大产品 API，不冒实际预热事务或整图收益。根统一跑一次既有／新路径同 fixture 对照，真实预热仍由 R15 及组合原图检查。
- 编辑保护夹具仅 `internal/editdoc/brush_bench_test.go` 增 `BenchmarkTopologyCliffEditUndo`；复用现 `r10Fixture(testing.TB)` 的公开 Compile／Bind TopologyCatalog，计一次局部 Begin／Stamp／End＋Undo，冷建不纳计时。根用同夹具旧／新 source 各一次；它不是带整图资源的 HTTP 证据。

## 独立 worktree 与集中接纳

- 计划／规则三维护已独立提交并由根审定，当前完整白名单已授权；子代理只在本 worktree 写入、先交实现检查点，再按批准九父定向 correctness 自验并独立提交真实结果；不派生、不清理、不自行跑 bench／产品，根串行合并新 worktree。
- 后续 Go 显式使用 `-modfile=tmp/perf-env/local.mod`，只读主树 Kaiju pin `7f68f14`；沿既有 TEST／off 全环境。工具／日志／样本在本 worktree tmp，cap128MiB；build work／EXE 在主树 `bin/0.17.52/verification/r86ai` 独立槽，不把运行 Doc workspace 放 bin。
- 根统一：复用旧基础编辑 2 父8项各3×300ms 基线，组合后只跑对应后一轮；每 lane 必要实际路径 bench 同 fixture 前后各一次。旧基础项不冒带 TopologyCatalog 的编辑覆盖，不因一次噪声回滚组合。
- 组合合主线后根一次 main-only 四阶段自然 allocs／Win 画像及原邻差 top，再停诊断／WaitForExit／精确清本轮 own base 后，一次正式 cold／reopen／far 新帧、Busy、三 PNG 和自然 Win；沿 af 观察入口，原图 Save0。建议仅补一次既有 HTTP 局部抬崖＋Undo 各成功新帧，核真实冷目录接纳后编辑可用及旧作者恢复；不扩 GUI／Save／KKWE。
- 不新 CPU profile／堆／GPU 门／FPS 矩阵／全仓；结果不确定才定向追证。自然分配周转、Go live、Win Private 分述，旧正式 253／自然 11fec 各保来源，不预填新 source／速度／内存收益。
- config 任何读写 stat／文件 hash 禁止；原图只读，保暂停旧 worktree、第三方／gitlink 和无关 nul。当前实现／自验获批不等于性能或产品验收完成，整体目标未完成。

## 2026-11-03 定向 correctness 结果

- 实现检查点 `7030074e10f9f4ff4593f0302a9f321bdcb90a3b`，5产品／3测试文件；执行两模式时 worktree clean，无产品或测试修复。8 Go 一次 full-off gofmt exit0。
- 批准九个完整父 CPU／race 各首遍 exit0，各40含父 PASS（9父＋31子），无 FAIL／SKIP／DATA RACE；包含原两 R15 父的成功共享、实际重复读取、同名正文／来源漂移、后纹理 I/O 及 capture 预算失败零发布。结果只支持所列直接范围，不冒全仓或根产品验收。
- 两条 `go test` 均显式 `-modfile=tmp/perf-env/local.mod`，CPU120s／race360s；完整继承既有环境，TMP／build work仅换获批槽。真实 GOENV空、GOWORK／GOTELEMETRY off、GOTELEMETRYDIR为原 r76 TEST目录，详见两个 actual-go-env 原件。
- 原执行 worktree 为 `tmp/wt/r86ai-topology-copy`；10件脚本／格式化／环境／JSONL／结果／summary原件在其 `tmp/r86ai-topology-copy-20261103`，另保 `tmp/perf-env/local.mod`／`local.sum`。提交后由根实际归档到主树 `tmp/r86ai-parallel-perf-20261103/lanes/r86ai/`，保上述 tmp 内相对结构；归档尚待根复制及回执，不把即将移除的 worktree 当永久证据链接。
- 编辑 bench 冻结入口未改语义；根旧 source5353268 的唯一文件 overlay 前测 exit0，保其原范围／来源。本 owner 未跑 bench／产品构建运行／profile／GPU／Save，组合性能、真实原图编辑新帧及图像仍待根集中观察；整体目标 active。
