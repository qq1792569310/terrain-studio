# R110：PRE2余量增长与Scalar计量限定验收

2026-11-04。根接纳限定分配／自然内存优化；两组编辑总等待方向相反，stamp观察均较慢，不称广泛编辑无退化或长期内存净省。整体目标继续，唯一状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 范围与定向验证

[冻结计划](R110-PRE2-GROWTH-SCALAR-PLAN.md)的五Go＋两docs完整源为`601b09f029e6c86707a3cdad373165441219f326`。arena／页scratch小增长仅一次选实际cap并付完整峰值，Scalar保外map而Node visitor直接进同溢出sum；根／actualcap／workspace／原额度保持。保R107所有权与R109声明门，不改作者事务、WarmClone、API／FW或GC策略。

[CPU](../tmp/r110-memory-copy-20261104/cpu-result-r0.json)同源首轮两包五完整父23子＝28PASS，0fail／skip、exit0；[唯一GPU父](../tmp/r110-memory-copy-20261104/gpu-result-r0.json)仍`TestR101FXLocalLightGPU`，首轮三图原像素／身份门通过，[根亲看](../tmp/r110-memory-copy-20261104/gpu-image-review-r0.json)开绿／关灰／全局关白，非全GPU矩阵或原机像素。

## 一次组合前后窗口

[对照](../tmp/r110-memory-copy-20261104/comparison-r0.json)：baseline实际78becab／PID327268→candidate实际601b／PID331896，各一次同输入10.0855／10.0879s，pose115→122、Token116→122。只比较本轮组合，不用旧6d累计heap替代，也不拆归因到某一个改动。

| 指标（内存／分配单位B） | baseline → candidate | 变化 |
|---|---|---|
| TotalAlloc | 5,864,573,600 → 4,740,279,576 | -19.17% |
| 每pose分配 | 50,996,292.17 → 38,854,750.62 | -23.81% |
| GC次数 | 20 → 17 | 减少3次 |
| TokenHz（非FPS） | 11.5017 → 12.0937 | +5.15% |
| Windows Private | 1,019,183,104 → 982,659,072 | -3.58% |
| Windows WS | 851,394,560 → 813,449,216 | -4.46% |
| Heap Alloc／Inuse | 564,457,536／591,036,416 → 486,609,336／515,186,688 | -13.79%／-12.83% |
| HeapSys | 690,814,976 → 653,131,776 | -5.45% |
| HeapIdle／Released | 99,778,560／6,602,752 → 137,945,088／6,586,368 | +38.25%／-0.25% |

自然Heap／Windows均在steady停止并导出自然heap后、edit前同阶段取值，没有强制GC；只是一次窗口与单点，不承长期／广泛内存下降。余量仍可能增加retained，Token推进率不当真实FPS。

## 两组编辑及有效阶段值

首组四步总等待增加93ms后，根按[事前追加范围](../tmp/r110-memory-copy-20261104/edit-check-plan-r1.json)仅追加baseline／candidate各一次无CPU采样、同10s预热，仍原九点／Undo／Save0；不按结果重复直至有利，不替换首组性能窗口或原件。

| [两组观察等待](../tmp/r110-memory-copy-20261104/edit-coverage-r1.json)（ms） | begin | stamp | end | undo | 四步合计 |
|---|---|---|---|---|---|
| 含CPU采样 | 156→156 | 656→719 | 125→140 | 719→734 | 1656→1749 |
| 追加无CPU采样 | 156→140 | 687→735 | 141→109 | 656→610 | 1640→1594 |

[追加stamp原始阶段](../tmp/r110-memory-copy-20261104/stamp-phase-r1.json)：Queued→Presented为559.797→569.331ms，Apply→Presented为412.475→410.934ms；只承Job阶段观察，不称纯GPU耗时或stamp无退化。[阶段适用更正](../tmp/r110-memory-copy-20261104/edit-phase-scope-r1.json)排除begin／end等NoOp零日期派生负值，它们不是时延；仅采有效client等待及stamp非零时间戳。

两组总等待方向相反，未见稳定整套编辑回退，但两组client stamp均较慢；不报p95／广泛无退化。九点与Undo均相同，无Redo／新增保存冷开，不能以作者事务代码未变代替性能证明。

## 正式产品、图像与清理

[构建](../tmp/r110-memory-copy-20261104/product-build-r0/build-result.json)actual601b／0.17.52／22,652,416B，ready／exit0、两来源守卫true，FW7bcb／libs14ec固定；维护HEAD不替EXE。[正式原图](../tmp/r110-memory-copy-20261104/visual-product-r0.json)PID330412／6146摆放／播放中／error=null／Save0，一完成[新PNG](../bin/0.17.52/acceptance/r110-memory-copy-r0/formal-original-lit-right-lower.png)。

[根对照before6e与after601b](../tmp/r110-memory-copy-20261104/visual-review-r0.json)整体无明显新增缺失，播放相位不同；D041黑覆盖仍在，不作原机像素或黑面修复证明。

诊断327268／331896、追加复测311348／311968及旧正式325984均按精确EXE停止／Wait；[先清诊断两base](../tmp/r110-memory-copy-20261104/profile-base-cleanup-r0.json)，[后清复测两份与旧正式共三base及八新GoWork](../tmp/r110-memory-copy-20261104/owned-cleanup-r0.json)，一次NoForce／无重试，新330412／base保留。B／runtime_memory／计划三已合WT已清，本维护待根合后处理；旧六处残留／暂停WT／nul／用户分析保持。

沿256MiB含运行base／owner16MiB预算及完整22seed／off环境。C首次工具发现失败在Go前，唯一实际格式／actualenv成功，lane原件保留；本维护未Go／格式／运行／清理，历史计划／IFC／D-01／产品冻结。

[根汇总](../tmp/r110-memory-copy-20261104/verification-summary-r0.json)限定本批：无race／整仓／性能大矩阵／新保存冷开／原机像素配对。后继按真实热点继续削减FW几何副本与资源执行开销，须另行审定；WarmClone不直接浅拷贝，不重开黑面无证修改，整体内存／渲染目标继续。
