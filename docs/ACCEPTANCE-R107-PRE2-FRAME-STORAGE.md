# R107：PRE2整帧几何存储限定验收

2026-11-04。根接纳为有限的每pose分配／Token吞吐改进；窗口总分配、GC及多项内存指标上升，不能称总体内存下降。整体渲染／优化目标继续，唯一状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 范围与验证来源

[冻结计划](R107-PRE2-FRAME-STORAGE-PLAN.md)的五产品／两测试／两文档完整检查点为`6d9dfced4371090c56538e6ff91ba351a8c6ac02`（B七Go为父3fd34d0）。整帧V／I及order／depth arena与唯一spare替代逐draw分配，保算术／索引／hash、整次Prepare失败回退、View保旧／显式退场、实际cap及全量增长峰值；R104页scratch／FW同步copy／旧lease退休与原限额不变，无app／公共合同扩张。

[CPU首轮](../tmp/r107-pre2-storage-20261104/cpu-result-r0.json)实际6d：一包六完整父／14子＝20PASS，0fail／skip、exit0。新存储父及五直接旧父按计划执行，未扩大回归矩阵。

[GPU首轮](../tmp/r107-pre2-storage-20261104/gpu-result-r0.json)同源，仅既有`TestR101FXLocalLightGPU`三图；原输入／像素／身份门保持，[根亲看](../tmp/r107-pre2-storage-20261104/gpu-image-review-r0.json)局部灯关灰／开绿／全局关白。不是全GPU或原机像素验收。

## 单次同机位窗口与自然内存

[对照原件](../tmp/r107-pre2-storage-20261104/comparison-r0.json)：baseline实际d6／PID322108，candidate实际6d／PID321708，分别10.0672／10.0807s各一次，pose85→90、Token85→91；未重复采样。自然Heap／Windows均在steady停止并导出自然heap后、edit前取值，无强制GC净驻留结论。

| 指标（内存／分配以B计） | baseline → candidate | 变化 |
|---|---|---|
| 每pose分配 | 75,417,538.54 → 71,990,782.40 | -4.54% |
| 窗口TotalAlloc | 6,410,490,776 → 6,479,170,416 | +1.07% |
| 窗口GC次数 | 21 → 22 | 增加1次 |
| TokenHz（不是FPS） | 8.4433 → 9.0272 | +6.92% |
| Windows Private | 1,202,118,656 → 1,459,699,712 | +21.43% |
| Windows WS／PeakWS | 967,389,184／967,675,904 → 1,096,298,496／1,113,391,104 | +13.33%／+15.06% |
| Heap Alloc／Inuse | 580,001,216／608,567,296 → 388,503,784／442,597,376 | -33.02%／-27.27% |
| HeapSys | 699,236,352 → 804,028,416 | +14.99% |

有限分配改进指每pose指标；不把较少活跃堆、arena容量或约970MB历史累计热点当净省。Windows及HeapSys上升如实保留，吞吐只为Token推进率，不能推广成真实FPS或整体性能百分比。

四动作begin／stamp／end／undo等待为15→172／891→859／156→125／859→750ms，总1921→1906ms；begin明显增加。均仅单样本，九点／Undo恢复相同、Save0，无Redo，不报p95或广泛编辑无退化。

## 正式产品与实际图

[正式构建](../tmp/r107-pre2-storage-20261104/product-build-r0/build-result.json)actual6d／0.17.52／22,626,816B，ready／exit0及两来源守卫true，FW7bcb／libs14ec固定；维护HEAD不替换该EXE来源。

[正式原图](../tmp/r107-pre2-storage-20261104/visual-product-r0.json)PID323428、6146摆放、renderError=null／paused=false／Save0，一完成新[PNG](../bin/0.17.52/acceptance/r107-pre2-storage-r0/formal-original-lit-right-lower.png)。[根对照before0f与after6d](../tmp/r107-pre2-storage-20261104/visual-review-r0.json)：水底地面／草木／地标／粒子整体相近，无明显新增缺失；播放相位不同，非原机配对像素。D041黑覆盖仍在，非本优化修复门。

## 清理与剩余边界

[根清理回执](../tmp/r107-pre2-storage-20261104/candidate-owned-cleanup-r0.json)：诊断321708与旧正式324812按精确EXE停止／Wait，两份各60,657,685B自有base及五新GoWork均一次NoForce清理，无重试；新323428／base保留。[B／C已合WT](../tmp/r107-pre2-storage-20261104/merged-worktree-cleanup-r0.json)已归档移除，本维护WT待根合后处理；旧六处残留／暂停WT／nul及用户分析不动。

完整22seed／off及actualgoenv沿已归档B唯一七Go格式与根集中运行记录；本维护未Go／格式／运行／清理。[根汇总](../tmp/r107-pre2-storage-20261104/verification-summary-r0.json)保来源及未运行项；无race／整仓／性能大矩阵／新增保存冷开／原机对照。

下一步R109独立接回普通DOO通用声明盒，正确D041应保留，不设消黑门；旧R108候选未接纳及读序更正保持。性能仅穿插，未宣称整体目标完成。
