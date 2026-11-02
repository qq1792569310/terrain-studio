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
