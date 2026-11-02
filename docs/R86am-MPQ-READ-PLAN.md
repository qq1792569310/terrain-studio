# R86am 冷固定崖纹理客户端读取缓冲计划

2026-11-03。基线 `172414ce85add96487718dea06ccbba46c92ba9b`，branch `codex/r86am-mpq-read`；根已审定计划 `0f889d3` 并授权完整实现及定向自验，实现source `5450818`，根性能／产品观察待做。旧正式／自然画像仍沿实际69ade14，不用维护重挂；唯一阶段见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 实际调用与最小资格

- 根的[ReadBuffer分配调用树](../tmp/r86al-residency-20261103/loaded-mpq-alloc-tree.txt)来自既有69ade自然profile：1.09GB中Client.ReadSource约1.01GB，普通 `cliffBuilder.texture → cliffBudgetRead → specialRead` 约0.90GB；不是驻留或可承诺净收益。
- 同profile的[far inuse](../tmp/r86al-residency-20261103/natural-far-inuse-flat.txt)约268.53MB，ReadBuffer flat64.37MB含采样／未回收且最多滞后2GC，不能直接认作泄漏。Doc原成员cache／ReadOriginalTextureView以及经济普通模型BLP1编码源确有强持链，本项排除，不把64.37MB全部当可释放。
- `mpq.stormArchive.Read`已有独占语义，实际调用 `ReadBuffer(name,nil)`；后者明确允许复用caller缓冲。Client.ReadSource目前仍一律Archive.Read。普通cliff注册仅保RGBA／来源／描述符，TGA组装另建RGBA，BLP原级解码同步完成；只有ground注册可能Take编码raw。
- 仅 `prewarmFixedModel` 的私有 `prewarmBase` 候选、`fixedInputs`、`ground=false`、具体 `*gamedata.Client` 及实际客户端源显式启用，fake／嵌入wrapper不扩信任域。地图／Doc视图、普通model、天空、ground、水、special footprint／表／模型正文及所有热编辑读取均原路；不改消费者资格，不推迟到首用／编辑／Undo／Save。
- 参考已交work68资源生命周期建议、主树 `tmp/V3-PERF-MEM-LOAD-OPTIMIZATION-PLAN-20261103.md` F03／M06与work72审计，仅借鉴减少短命重复分配；当前源码及上述profile是本项证据，不引原生54MB／200FPS目标，不重做原机取证。

## 接入与所有权

1. Client增加可选 `ReadSourceBuffer(name string, buffer []byte) ([]byte,string,error)`，沿原同锁／归档优先序／最高覆盖错误，向支持的Archive.ReadBuffer透传，否则原Read。原Read／ReadSource继续独占返回、nil不借旧缓存，Client不持scratch，不改MPQ实现或公开DTO／ABI。
2. 原 `specialRead` 保签名并复用同一私有读取主体；新增仅客户端读取回调的内部入口，地图分支不消费回调。本次Has／Size／预算前检／真实Read／实际来源／len／prior SHA及sourceBase漂移门保持，不缓存正文命中或跳真实读取。
3. cliffBuilder只持单个冷scratch及本候选新增cap信用；只在上述普通cliff顶层texture调用传缓冲。完整当前mip消费期间不复用，sidecar仍旧独占read，RGBA和所有发布目录不得指向scratch。失败可覆盖私有scratch字节，但没有已发布读者，不靠回滚这些字节保护资源状态。
4. scratch仅跨串行冷候选，成功合并才交出新增所有权。最后一次prewarm完成立即断引用／退款，再sealPool及CompileSpecial；同一释放逻辑defer覆盖取消／早退，释放后后续编译预算和最终Catalog不含scratch。不进入Prepared／pool／Scene／旧owner，不跨Open，无全局池／缓存／线程／框架。

## 真实cap与失败账

- `H`为原客户端input预付，`C0`为父scratch已付cap，`X`为本候选此前自有scratch已付cap，`N`为新allocation真实cap；原fork临时上界仍在任何候选读前预留，scratch是另有实际正文的临时workspace，不冒实际RGBA或常驻资源。
- 每次仍先付原H再Read；复用同一allocation时不再转留，H沿原消费末退款，既有cap信用继续持有。新allocation只在 `N<=H` 时从H转留N，其余H−N沿原时点退；被替换的候选自有X先断引用再退，父C0继续付到接纳。N超出已付H则不保新scratch，原输入照常消费／退款，不新增错误或重跑。
- 成功：models与capture全成功后，在R86ai原无失败点合并中替换父scratch；若新持有N，清旧父引用后退C0，候选新增标记归零，最终只持当前实际cap。失败：新增N及候选资源随原fork丢弃，不改父目录／slot的分配身份和C0账；父scratch内容无公开语义。
- 全冷scope结束退当前cap一次并置nil，最终账不留scratch。临时保留确有workspace成本，不宣称每个旧Remaining阈值逐值不变；保原限额／typed错误／实际先读门，不吞预算失败、不为省分配削资源域或引失败重跑降级。

## 白名单与定向检查

- 产品仅 `internal/gamedata/gamedata.go` 与 `internal/sceneimport/{special_resources,cliff_resources,cliff_textures,cliff_universe,special_universe}.go`；内部可选借用契约在本计划及中文注释冻结，不改HTTP／模型／保存合同、render／nativehost／app效果链或第三方。
- 测试仅新 `internal/gamedata/buffer_read_test.go`（新窄父 `TestR86amClientReadSourceBufferKeepsOwnershipAndSource` 与一个bench）及原 `internal/sceneimport/special_universe_test.go` 两R15父补边界。必须用合法真实MPQ fixture贯通Client→新能力→specialRead→冷cliff，不仅测fake fallback；原Read持有体在后读后不变，真实重复读取／来源漂移、map／ground／encoded隔离、sidecar／像素／Key、cap增长／后段失败父账／最后释放均保独立expected。
- 拟11完整父CPU120s／race360s，每模式两包定向一次：gamedata新窄父、`TestR6GameDataPresenceKeepsArchiveOrderAndErrors`、`TestR15GameDataMemberSizeKeepsSelectedSource`；sceneimport `TestR15SceneImportSpecialClassifiedUniverseAndSources`、`TestR15SceneImportSpecialReadyFailuresAndPeakCredit`、`TestR6SceneImportCliffTextureProfilesAndStockRemainDistinct`、`TestR6SceneImportCliffTextureConstructionAndPostDecodeStayDistinct`、`TestR6SceneImportCliffOriginalMipsAndSourcesRemainWhole`、`TestR6SceneImportCliffBudgetPrecedesDecodeCloneAndRegister`、`TestR6SceneImportCliffNextResourceOverBudgetIsAtomic`、`TestR10SceneImportTopologyOptionalBundlePreservesPreviewAndBudget`。授权后先完整实现中文检查点，再定向自验／真实结果检查点；失败只复验受影响完整父。
- 根统一一个 `BenchmarkR86amClientMPQReadBuffer`：同真实MPQ固定256KiB成员、原ReadSource／显式复用对照，3×300ms与ReportAllocs，不复制旧实现、不冒完整加载／Private收益。合批性能沿既有自然allocs／Win及原图／局部cliff＋Undo入口由根裁定，不扩CPUprofile／GPU／FPS／全仓矩阵，本owner不跑bench或产品。

## 执行边界

- 仅本独立wt写入，Sol／max、不派生／清理／主树写。计划形成时B／R86al定位计划cffb3cd已审、准备ignored诊断未run，D／R86an目录复用计划474ed54已审且授3文件／9父实现；后续阶段只见当前表，互不抢写。C仍只维护全局当前表，不改AGENTS或旧报告。
- 获批Go沿主树已知tools.json与r86j完整full-off环境、原TEST目录及GOCACHE，显式 `-modfile=tmp/perf-env/local.mod` 只读Kaiju pin7f68f14；工具／日志在本wt/tmp cap128MiB，buildwork在主树bin/0.17.52/verification/r86am新槽。只执行下述格式化／定向正确性，bench／产品运行由根统一。
- 原图Save0；config任何读写stat／文件hash禁，旧暂停wt／nul／第三方保持。旧正式309904已根核EXE停／WaitForExit并精确清base60,657,685B，当前无formal窗口，不重启旧PID；上轮一处Go work删除自动审批拒绝已记录，不重试或视为本轮阻塞。整体goal active，内存目标未完成，不预填新source／收益。

## 2026-11-03 定向正确性结果

- 6产品／2测试实现检查点 `54508184f2356a0adf3eb04a9e617dabe46ad1c5`，8 Go仅一次full-off gofmt exit0；此后无产品／测试修复，两模式执行时worktree clean。
- 两条定向测试命令分别CPU120s／race360s，`-p=1 -count=1 -modfile=tmp/perf-env/local.mod`；每模式两包11完整父、55含父PASS（11父＋44子），首遍exit0，无FAIL／SKIP／DATA RACE。gamedata为3父4含父，sceneimport为8父51含父，未执行全仓。
- 真实Storm MPQ fixture已贯通Client→specialRead→cold cliff，断言同一allocation被实际后读覆盖、RGBA独立、父／候选cap增长信用、先读预算、完整SHA漂移和后段失败父身份／账保持；完整冷scope封口前清scratch，map／sidecar／ground保留编码源隔离。新paired bench随gamedata包正确编译，本owner未执行bench／产品／性能采样，不据此称Private已降。
- 完整继承22项原环境；真实GOENV空、GOWORK／GOTELEMETRY off、GOTELEMETRYDIR沿r76 TEST目录，原GOCACHE不变。原执行wt为 `tmp/wt/r86am-mpq-read`，实际source和参数／UTC／env保原件。
- 13件原件待根实际归档到主树 `tmp/r86al-residency-20261103/lanes/r86am/`：本wt/tmp内 `r86am-mpq-read-20261103/{verify.ps1,environment.json,format-r0.json,actual-go-env-cpu-r0.json,cpu-r0.jsonl,cpu-r0-result.json,actual-go-env-race-r0.json,race-r0.jsonl,race-r0-result.json,verification-summary.json}` 及 `perf-env/{local.mod,local.sum,environment.json}`，保上述相对结构。归档尚待根复制／回执；旧wt删除后不拿原执行路径作永久证据。
- 根随后实际执行[真实MPQ paired bench](../tmp/r86al-residency-20261103/edit-bench-mpq-paired-r0-result.json)首遍exit0，source5450818＋仅两维护dirty；不能改称bench clean，正确性仍5450818 clean。三次ns/op：ReadSource266310／274795／254061，Buffer213891／181210／181697；三次B/op：262349／262345／262347对200／200／200，allocs/op各12对11。中位266310→181697ns、262347→200B，只证同256KiB成员的读取机制，不冒完整cold或Private收益，本owner未自行bench。
