# R116 运行时岸浪WORLD与最终PRE2绘制限定验收

2026-11-05；依据[总汇](../tmp/r116-memory-load-20261105/verification-summary-r0.json)与[本轮计划](R116-RUNTIME-WORK-PLAN.md)，限定接纳固定计算／拒绘几何简化、当前单图FPS与暖态样本改善；不承所有地图／编辑／QoS均不退，整体目标active。

## 范围与实际来源

- 岸浪初构保原ShoreModelWorld，动态ShorePose逐pose执行；可信basis重定位保原finite／阈值／±0／错误，未新增状态／cache，不撤全局step或任何publication／预算／旧包边界。
- PRE2保完整snapshot／目录／来源／代次／Age／headtail／Stage／Atlas验证、原10000前缀及晚R109过滤／排序，最终accepted才造quad／hash；私有completed v2及无receiver slots主摘要变化按根审定，实际accepted cap／旧held峰值照计，不新额度／虚拟账。
- 正式EXE actuala38e10f8af2a5f1fde31149d5e8eaac0610868d8／.52／22,692,864B，[product-build-r0](../tmp/r116-memory-load-20261105/product-build-r0/build-result.json)ready／exit0、source与runtimeSource两守卫true；ec296d9e5cf036f567e70f02d491c2e8cec5cb92仅测试未用import更正，产品不重建，维护HEAD不替EXE。
- [CPU按完整父分源并集](../tmp/r116-memory-load-20261105/verification-summary-r0.json)：A actual9014318一父三子、C bc2815a两父八子、B ec296d9五父二十六子，共8父37子／0FAIL／SKIP。最初a38编译因未用import未到任何测试，原件保留，不写8父一次首过或全在ec重跑。
- A只承实际三个代表子项：非零旋转连续位置／phase、阈值两侧／±0、NaN／Inf同错及零alloc辅助；不冒极大角／subnormal／大位置矩阵。C核phase／水位维护与旧包，未新hook或框架。
- GPU实际ec296d9唯一一父／125像素／一PNG首PASS，[独立预期](../tmp/r116-memory-load-20261105/lanes/b-gpu-expected-r0.json)在首跑前冻结；两actor是普通拒绘与同源非普通正控，根看两白形及五控制块。普通可见由旧R108 CPU与整图承，不冒本GPU第三普通可见actor；原UV／颜色／shader／灯数学保持。

## 两组正常与编辑结果（保留全部正负样本）

[两组正常／fresh汇总](../tmp/r116-memory-load-20261105/comparison-r1.json)：同原图6146／固定相机／光雾／1280×780，各10s预热后20s正常窗，无pprof／强制GC；同Scene实际present差／时长合计8.9960834→11.1897987FPS（+24.385226%），不是TokenHz／GPUtimer。

| 指标（相对变化） | 第一组 | 第二组（candidate→baseline） |
|---|---|---|
| 正常FPS | +32.4596% | +16.7441% |
| Open | -4.1767% | -2.3783% |
| Windows Private | -1.4123% | -1.8381% |
| Windows WS | -0.8650% | -2.5098% |
| fresh client总等待 | -15.7858% | -9.6801% |

各原一次九点Undo后同PID五计时；[首组](../tmp/r116-memory-load-20261105/focused-comparison-r0.json)及[交换次序第二组](../tmp/r116-memory-load-20261105/focused-comparison-r1.json)中位如下，后组不覆盖前组：

| 指标（相对变化） | 第一组 | 第二组 |
|---|---|---|
| client总等待 | -4.4906% | -10.3876% |
| active client | -7.8647% | -12.8384% |
| server Queued→Present | -6.6566% | -12.8432% |
| Apply→Present | -8.3409% | -13.3068% |
| author | +15.4297% | -13.5171%（371.034→320.881ms） |

- [首组实际阶段](../tmp/r116-memory-load-20261105/phase-breakdown-r0.json)exec中位278.488→317.883ms，不挑后组改善抹作者不利样本。第二组按[审定](../tmp/r116-memory-load-20261105/approval-qos-repeat-r1.json)交换candidate先／baseline后，首组作者正向未呈持续一致方向，不承全部编辑／QoS不退或统计显著性。
- server／Apply为每周期stamp＋undo合计，client另含begin／end、HTTP／settled等待；不是单动作CPU时间，不改轮询／harness／作者事务过门。Open小差不承明显加载改善，Private／WS只自然点小降，不承稳定净驻留；加载／物理内存大差距仍在。

## 诊断、图像与接纳边界

- [10s诊断](../tmp/r116-memory-load-20261105/diagnostic-comparison-r0.json)含采样开销：近pose分配-21.94%、窗口分配总增量-2.62%、PRE2Owned-22.56%、GC16→17，非正常FPS或稳态净省，不把重叠cum相加或全部big.Float累计归岸浪。
- 核心4份heapTop＋CPUtop已解析；可选compileClassicTrack无采样匹配exit1的原stderr保留，不是产品失败／函数零体量，不写全部工具通过。
- [目视记录](../tmp/r116-memory-load-20261105/visual-review-r0.json)：根看baseline／candidate整图与本GPU，无明显宏观恶化，D041保持；不冒原机配对像素。
- [正式保留预览](../tmp/r116-memory-load-20261105/kept-preview-r0.json)actuala38／PID329772可见播放、renderError null、6146／Save0；[只读状态](../tmp/r116-memory-load-20261105/preview-state-r0.json)Dirty=false。标题初热2.8、后只读10.8均为异步瞬时值，不替正常均值。
- [清理回执](../tmp/r116-memory-load-20261105/owned-cleanup-r0.json)：六个本轮已停base均清（含前票）、13新GoWork NoForce清理，四开发／修复WT已删；唯一正式预览base保留，当前维护WT待根合后处理，不预填已删。[tmp可扫描口径](../tmp/r116-memory-load-20261105/tmp-budget-r0.json)68,455,511B＜256MiB，排除禁读config且含预览base；原配置／用户文件／nul／旧WT／六残留、.52／FW7bcb／libs14ec保持，原图Save0。
- 本次仅本报告、未封计划及施工表三docs；无Go／格式／运行／HTTP／产品／清理。未race／整仓／额外GPU矩阵／Redo／Save冷开／GUI生命周期或新原机取证。
- 本批仅接纳上述简化与当前单图／固定暖态样本；加载仅小差、物理内存大差距及其它地图／全部编辑矩阵未验，继续加载／内存与运行热点，不写完整性能／编辑或黑面目标完成。
