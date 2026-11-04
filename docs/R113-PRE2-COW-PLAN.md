# R113 PRE2首写分离实施计划

2026-11-05；[根审定](../tmp/r113-pre2-cow-20261105/approval-r0.json)已先行落盘并授权A整批实施，本文保存正式合同；集中CPU／race／GPU／正常对照待办，不预填candidate收益。

## 依据与完整范围
- 基线5ba6844634b4ffb590ac69ac11f35b6a132418fe，产品同正式actualf1a4feaf7caafcc61e8b886d370a5c33e758a54c；[A定案](../tmp/r113-pre2-cow-20261105/lanes/a-proposal-r0.md)／[C消费者审查](../tmp/r113-pre2-cow-20261105/lanes/c-consumer-review-r0.md)为必要边界，不改app／renderer／FW。
- [当前诊断](../tmp/r113-pre2-cow-20261105/profile-findings-r0.json)WarmClone累计alloc785.62MiB／10.31%，含cold＋steady；edit CPU cum290ms／10.58%。这是当前热点依据，不是wall、10s净驻留或正常FPS，更不沿用旧累计量预报本轮收益。
- 只使WarmClone的particles／live／free backing在首次真实写前共享；目录、model、emitter可写头仍独占，prototype／definition原只读共享不变。私有所有权位不入逻辑摘要，不新增API／引用计数／池／扫描／物理visitor。

## 所有writer、失败与计费合同
- WarmClone通过原2×Cost门后，source与clone各自emitter头都标shared；保各slice原len／实际cap。source反向写、多个sibling及再clone都必须隔离，不能只保护新候选；弃候选不把其它头擅自改回独占。
- spawnCount仅确将pop free／append live／写particle时，首写前完整分离三backing；stepEmitter仅确将写非空live池、取particle地址改Age之前分离，Stage／TTL／运动／live swap／free顺序和RNG不变。
- ensurePool增长仍先核原完整新三数组峰值，直接分配／拷贝得独占，不先detach后再增长；free随机释放／nil只改本头并清shared，retire／delete／目录变更不借写旧backing。
- disabled、0x40全局skip、微delta、绑定／参数／clock只写独占头，不为它们复制池；Step(0)有live仍会真写，不能当只读。getter／SnapshotForRender继续复制Live值，不借共享运行池给旧snapshot／bundle／renderer。
- 原Cost／sums／pre2EmitterBytes、WarmClone的2×准入、baseBytes=旧Cost、checkBudget的current＋base与Narrow保持；首写占用原已准入的新池，不另收第三份，也不因共享退款／缩额度或减增长预付。
- 当前PRE2没有allocation visitor；app beginEffects只扣原RIBB／冻结预留后给剩额，不新增信用协议。物理共享身份只在定向测试按backing与实际cap核，不以slice头／len代物理正文。
- globalStep、pose publisher、reframe、作者事务和DocClose仍走各自候选；publish非微delta会stepEmitter，不能省clone／合并两次事务。失败仅撤当前候选和未提交CRT，不回滚此前独立接纳globalStep；旧逻辑根／快照不污染。

## 精确写集（共5件）
| owner | 白名单 |
|---|---|
| A产品／测试2Go | internal/war3/mdx/pre2_runtime.go、internal/war3/mdx/pre2_cow_r113_test.go |
| C文档3件 | docs/R113-PRE2-COW-PLAN.md、docs/INTERFACES.md、docs/CONSTRUCTION-PLAN.md顶部／索引 |
- 无app产品或新框架，不改R112流／R107arena／R109声明门、作者、clock、随机序列、版本或pins；实现若真越白名单先交根裁定。

## 独立预期与根集中验证
- A按事前字面rate8／life2的len18／cap32／free顶17、rate100增长len229／cap256及旧Stage／TTL冻结预期；逻辑隔离比操作前旧source／sibling／snapshot，物理身份比无写共享和首写三backing分离，cap>0／len0仍核，不从got校准。
- CPU恰两包十完整父：新`TestR113PRE2WarmCloneFirstWriteIsolation`、`TestR113PRE2WarmCloneGrowthBudgetAndRetirement`。
- mdx旧六父：`TestR13PRE2PublicationPostorderAndNativeGlobalSkip`、`TestR13PRE2PoolLIFOAliveSwapStrictStageAndTTL`、`TestR13PRE2BudgetsPrecedeCRTAndWholeCandidateCopies`、`TestR13PRE2PoolGrowthReservesWholeNewArrays`、`TestR86iPRE2BudgetSumsMatchCost`、`TestR16PRE2PublicationNodeAuthorityAndLegacyPath`。
- app旧两父：`TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort`、`TestR13ShoreLocalRebuildPureGeometryAndBudgetRollback`；另只race前一FIFO共享owner完整父，不扩整包race／全仓。
- GPU仅旧`TestR101FXLocalLightGPU`一父三图，保原oracle／RGBA与真实capture身份，无新GPU框架。根正常同机位10s预热／20s，以同Scene累计present差／实长报FPS，另Windows自然Private／WS和九点begin／stamp／end／undo、原图一新PNG／Save0。
- profile窗口不冒正常窗口；活跃池可能在global／pose都首写，留存或临时复制可升，正常收益／自然内存与作者／客户端等待均按实际报告，不承净驻留、p95或全面编辑无退化。

## 保护与交付
- .52／FW7bcb／libs14ec固定；root256MiB含运行私有base、owner16MiB，沿完整22／off环境的新槽与实际记录；A仅受改两Go唯一格式，所有测试／race／GPU／性能／构建由根集中。
- 单次诊断PID333520及旧正式335168已精确停止并Wait，两自有base暂保留，当前无保活正式；新正式源与预览由根验证后再记，不把旧PID写仍运行。
- C只3docs静态受改链接／白名单核及中文检查点；不Go／产品／config／hash／原机取证／派生／清理，不动旧六处／pausedWT／nul／用户分析／R112历史或cee性能表正文。
- 本批保存审定合同和完整A源于同一实施阶段；根集中收齐结果后另存限定验收，当前无R113正确性／性能通过结论，整体渲染与内存／编辑目标继续，本批不重开黑面调查。

## 2026-11-05追加：既有增长台架与六件写集更正
- 根在未合COW的src5ba基线先跑旧TestR13PRE2PoolGrowthReservesWholeNewArrays，已因旧expected229、实际len230／cap256失败，原始baseline-growth-result-r0／jsonl保留；这是现V3旧台架纠错，不是COW产品失败或新原生事实。
- [事前独立更正](../tmp/r113-pre2-cow-20261105/expected-growth-correction-r1.json)冻结factor位型0x3f933333、f32(100×factor)=115、再f32(115×2)=230；不改ensurePool数学／原expected-r0／native原件。前文len229保形成时原文，本批增长预期以230／cap256为准。
- 根仅补授权A第三件internal/war3/mdx/pre2_runtime_test.go，更正该旧断言及中文说明；A3Go＋C3docs＝6件，原两新父、其余旧父和race／GPU／正常对照预算不变，无新产品范围。
- 本次仅计划末尾追加与施工表同步，C不Go／产品；其余隔离／Cost／峰值合同不变，集中验收仍待根收齐，不预填通过。
