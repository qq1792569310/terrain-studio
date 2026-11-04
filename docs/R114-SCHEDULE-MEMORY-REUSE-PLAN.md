# R114 Schedule终态计量复用实施计划

2026-11-05；[根审定](../tmp/r114-edit-meter-20261105/approval-r0.json)已落，本文保存最小正式计划，A实施／根集中验收待办；不预填候选性能或接纳结论。

## 依据与唯一优化范围
- 基线f85e99595e9ab3b6aec9746cb568725866b0a38e，产品同actual0dea445073e59d6992c7f6d4da03367180940024；[A定案](../tmp/r114-edit-meter-20261105/lanes/a-proposal-r0.md)／[C消费者审查](../tmp/r114-edit-meter-20261105/lanes/c-consumer-review-r0.md)闭合调用与成本消费者，不改app／editdoc产品。
- [当前edit采样](../tmp/r114-edit-meter-20261105/current-edit-cum-r0.txt)wall1.87s／CPU3.10s，prepareSchedule680ms cum及PlanMaintenance740ms／runTerrainSchedule820ms相互嵌套，不能相加或承诺对应wall节省；不拿5ba旧采样冒当前来源。
- scheduleMemoryTally已是Before／Current／Held三域增量，本批仅替prepareSchedule末尾重建receipt／allocation并集目录；顺序扫描仍在栈内的现有两表，不改哈希／三域维护，不加常驻字段／累计计数／缓存／ledger。

## 等价返回、实际报价与全部门
- retained仅选allocation的Before==0且(Current非0或collect时Held非0)；streaming的held-only pinned仍占真实峰值，不能混入返回，collect的Executions纳返回一次。身份沿(address,bytes)，同地址不同bytes不合并。
- receipt实际quote仍含Before、Current及仅collect的Held；root entries仍为2＋len(Executions)，保重复根的entry规则，每receipt只计一次自身allocations＋1。沿原32768槽／7⁄8翻倍及memoryUnionQuote，产出与旧census完全相同的实际workspace，不只取较小上界。
- 保最终checkPeak(0)→finalWorkspace上界预扣→recheckPeak(0,0)，随后仍核实际workspace>paidUnionWorkspace与retained==MaxUint64出口；只在读完账后退出／清tally，不提前退真实borrowed／pinned根。
- out.RetainedBytes仍在原位置加同一schedulePatchBytes，Cost／Receipt／Key／Stage／消费回调／RandomDraws／Order／Tick不变。原candidate／instance／export额度、增长前预扣、Native marginal／Many、held marker元数据、costWithin及全部错误门保持；不因少分配目录退信用或放宽成功集合。
- Doc后置Bind／seal仍另算snew＋bnew＋meta＋nativeExtra，app按真实Plan身份扣R并回补rootUpper；不能将cliff R替Doc总R、省真实根并集或把workspace混入retained。失败保旧源／作者／完整前缀，旧flight／恢复边界不变。

## 精确写集（共5件）
| owner | 白名单与最小改动 |
|---|---|
| A产品2Go | internal/war3/cliff/state.go：终态私有只读筛值／实际quote；internal/war3/cliff/schedule.go：仅末尾计量调用替换，原门不动 |
| A测试1Go | internal/war3/cliff/state_union_r87c_test.go：复用独立旧oracle／census，扩现父并加TestR114ScheduleReturnedMemory |
| C文档2件 | docs/R114-SCHEDULE-MEMORY-REUSE-PLAN.md、docs/CONSTRUCTION-PLAN.md顶部／唯一R114索引 |
- 内部等价，无公共API／合同／IFC／D-01／FW／shader／版本变化；保cee性能表与R112／R113历史，真越白名单先报根裁定。

## 独立预期与集中验证
- [事前独立expected](../tmp/r114-edit-meter-20261105/expected-r0.json)沿r87cUnionOracle／旧memoryUnionWorkspace和真实schedule的r86kScheduleSealAndRetained；核collect／streaming、Before排除／held-only／重复根／同地址异bytes／40000票据及报价翻倍，重复只读测量不改两表／计数。
- 真实collect／streaming经原入口核最终R／单根Cost／同Key与coverage、consume失败保源及原PeakBytes−1／1024B拒绝，不用新方法生成expected或改原额度。
- 根仅四完整CPU父／三包：cliff的TestR87cMemoryUnionMatchesMapWalk、TestR114ScheduleReturnedMemory；editdoc的TestR11TerrainScheduleColdScopeOrderAndPNStages；app的TestR11ControllerRampScheduleOwnerInputAndScopeQueue。不race／GPU／全仓／Save冷开，不扩idle或其它旧矩阵。
- [首个正常baseline](../tmp/r114-edit-meter-20261105/paired-baseline-r0.json)已测约6.34167FPS／20.026s，固定九点＋Undo总等待2.313s／Save0；这是对照来源，不是candidate结果，不能写baseline未测。
- 根完成两对新PID同机位10s预热／20s正常窗口，以各窗同Scene累计PresentedFrames差／实长报FPS，另自然Private／WS；正常不启pprof或GOGC／GOMEMLIMIT覆盖，不把Token／pose当FPS。
- 固定9点begin／stamp／end／undo核完整恢复与等待，author／Apply→Present／client总等均保原值；每来源一次原图新PNG／Save0，根集中读图，不另造GPU台架。若收益不稳定或编辑变慢按实报告，不预报净驻留／p95／所有编辑无退化。

## 环境、保护与检查点
- .52／FW7bcb／libs14ec固定，root256MiB含运行私有base／owner16MiB；仅A按原22环境／实际telemetry off做三Go唯一gofmt及实际记录，GoWork r114-a-format-r0；correctness／构建／正常性能／合并／清理由根集中。
- baseline PID336504已严格停止并Wait，自有base暂保；后继运行与最终正式源由根票据记录，不冒新PID已成功。原配置／用户分析／nul／旧WT／六处残留及原图不动。
- C仅两docs静态链接／暂存核对并中文保存，禁止Go／格式／测试／产品／HTTP／新取证／hash／派生／清理；本批不修D041，整体渲染／编辑性能目标继续，A完整源与集中结果后再存限定验收。
