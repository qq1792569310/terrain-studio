# R86ad：连续冷信用 Set 复用已验证基数

2026-11-02。维护基线`670b48f`，继承产品`0f5aa727b6fded7a2192f26851dd50ef11b8709c`，原`?? nul`保留。根已审定本计划并整批授权1产品／1测试完整实现，集中验收待做；阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)，整体goal保持active，其它覆盖／KKWE／worktree暂停。

## 依据与边界

[R86ac限定验收](ACCEPTANCE-R86ac-LOAD-DRAW-IDLE.md)单次重开18.68总CPU秒中，currentColdCounter累计4.83秒、约26%；inclusive不另相加，不当wall／GPU时间或预报收益。sceneimport add／release触发modelColdCredit.Set，现每次setOwned均重扫场景、Doc、retained和prototype资源并集。

沿[现冷信用接口](INTERFACES.md)与[D-02](EDIT-SAVE-DEPENDENCIES.md)原合同，仅内部数值复用；不改公开API／DTO、allocation identity、预算／typed拒绝、作者／Doc／时钟、Save／lease／Close。INTERFACES／D02本轮不预改，若实际方案改变合同须先报根。

B窄源码核查未发现可信生产路径在相邻Set间于r.run外改冷账目录／identity／容量；renderer首用只改私有映射或新像素，已移交输入沿原只读合同，非Go类型强制只读。metadataQuote不读候选credit.cost；不把此资格扩大到违背移交合同的外部可写调用者。

## 最小实现

首次Set完整currentColdCounter扫描；仅同一credit上次成功Set票号＋1恰为本次serving时，复用已验证基数字节数。只在credit保少量数值与有效性，不保存allocation map或保活资源根；字段开销沿原sizeof元数据报价，不加全局dirty／pool／缓存框架。

沿既有r.run所有权，短持现r.mu读取serving，不改run／票号分配／等待／广播。任何其它owner事件（包括其它credit、失败或取消事件）自然断连续；首次、断连续均走原完整扫描，不另维护失效目录。

每次保原顺序先modelColdCost，再取得完整或复用基数，仍枚举所有其它在途credit并加本次cost、按原counter.add核预算／溢出。全部成功才发布cost和Set memo；失败不发布memo或候选cost，下一事件不能借失败跳过扫描，错误优先顺序保持。

keep必须沿原完整setOwned及currentColdCounter身份合并，不消费或发布Set命中；共享identity同bytes去重、异bytes typed拒绝，场景最大首用信用、目录入账、retain／release及最后Close规则保持。

## 白名单与有意义断言

唯一产品`internal/app/model_cold_credit.go`；唯一改测试文件`internal/app/ribbon_lifecycle_test.go`，扩原完整父`TestR16ControllerRibbonCrossDocOwnersAndWarmRecovery`，不新建父／harness或生产观测计数器。

独立数值期望先定：连续快路与其它owner事件中断后的预算、其它credit成本、拒绝不发布候选cost；保多owner共享、identity尺寸冲突、恰好／差1字节预算、keep完整合并及release到最后Close。不逐字段镜像memo、不加产品命中计数／测试注入或AllocsPerRun，收益只由本轮profile观察；内部夹具同提交中文注明来源，不从got回填。

## 根集中验证与观察

CPU120秒仅上述R16完整父；race360秒跑该父及原FIFO完整父`TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort`（effects_integration_test.go不改），保全部子项，不扩全仓。

production与同main-only单reopen CPU各构建一次，复用R86ac入口；先首开原图，再从reopen前采至新Doc安装，之后Ready不纳窗口。记录actualsource、old token／Step／pose、CPU包含关系与实际观察，不预填连续命中率或wall收益。

根测前按EXE核旧正式PID287584再停；诊断结束核EXE停止并精确清本轮base后，才正式cold／reopen／far三PNG与自然Win，原图Save0。`tmp/r86ad-cold-credit-reuse-20261102/`上限128MiB，`bin/0.17.52/`新source槽；复用现入口，不建框架。

无新heap／GPU门／FPS／HTTP编辑Save／KKWE，不改FW／GC／版本或暂停worktree；旧R86aa GPU、R86z heap及R86ac CPU／正式图保各自source。本批已整批授权完整实现，计划与完整实现同检查点保存，验后另按计划末／施工表顶部／新报告三维护收口。

当前C仅按白名单改1产品／1测试与2文档，完整修改后仅一次full-off gofmt两个Go文件，沿既有工具配置及完整环境；不做其它Go／编译／test／build／run／Git／清理／派生／config读写stat或文件hash。完成冻结，由根源审及集中验收，不提前写下一接口。

## 2026-11-02限定验收

actualsource统一为`1f950eb9b8d0e929a57312b364d930b0c94b28a2`，1产品／1测试无修复；CPU一R16父12、race R16＋原FIFO两父13个含父PASS，均exit0、无FAIL／SKIP／DATA RACE。production ready=true／exit0与main-only CPU构建exit0均同source，Set数值复用、keep完整并集及既有生命周期限定通过。

改后reopen窗口11.40秒／13.19 CPU秒，对R86ac15.93／18.68；currentColdCounter累计4.83→0.08 CPU秒，inclusive不相加，不推wall独占收益／稳定A-B或命中率。诊断old token3→4、Step／pose不增，停止前核路径、WaitForExit后精确清本轮base，再正式观察；后处理失败与有效范围保原件，不重采地图。

正式cold17.360／reopen15.422／install11.329秒，三PNG齐、根亲看cold／far整体保持，Busy429，Save0、PID304624可见；未追加failedOpen，沿R86ac原source失败恢复证据。自然Win远景后WS980,123,648／Private1,537,630,208／PeakWS1,246,945,280 B，与前轮阶段不同，未证内存改善。末次tmp63,909,962 B／131文件＜128MiB、非全时峰值；原件及未验范围见[限定验收](ACCEPTANCE-R86ad-COLD-CREDIT-REUSE.md)。整体goal仍active，本次仅三维护，下一只读候选与授权见[当前表](CONSTRUCTION-PLAN.md#当前状态)。
