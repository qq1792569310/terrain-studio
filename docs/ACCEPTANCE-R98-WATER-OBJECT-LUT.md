# R98 水面ObjectLUT消费恢复限定验收

2026-11-04。[计划及入口更正](R98-WATER-OBJECT-LUT-PLAN.md)限定范围已通过CPU完整复验、单GPU父首跑及正式原图常规呈现；来源分层保留，不冒全部同源或首轮全过。原图Save0，整体渲染目标继续，性能仅穿插。

## 改动与实际来源

计划5d178a2与完整50aa2dd合为产品`4891fa93546350e409280a36d89dc602bb556d66`。[正式构建](../tmp/r98-ground-receivers-20261104/product-build-r0/build-result.json)readytrue／exit0、0.17.52／22,595,584B，source.preserved与runtimePackage.sourcePreserved均true，FW7bcb／libs14ec固定。4891至GPU源15f3之间仅两测试与两文档更正，五生产Go不变、EXE未重建；tracked产品diff空、原??nul保持。

水色先逐通道DepthRGBA×Global／255，再仅RGB×ObjectRGB／255，保第一段alpha，复用冻结view的共同Object读口。私有基色仅在实际保留CPU水正文时增加4B／vertex及slice头，普通非scheduled登记后vertices／baseColors仍沿原策略清除；共享字节账、CP完整性及候选峰值已闭合，不冒固定全景常驻或内存收益。ground_water的depth-only影子alpha、model wrapper、nativeObjectCell／量化器保持，无shader／producer／API／ABI／版本变化。

更正依据为work45[1]的新交付Game读取链，其文本未跟踪，身份见[原件回执](../tmp/r98-ground-receivers-20261104/water-research-provenance-r0.json)，不能只由研究HEAD绑定。现ShadowEnabled映射仍属V3政策，BoundaryEnabled只控Terrain0／1，完整modelFog未做；旧R89g计划／报告／gold冻结。

## 首轮失败与分源复验

| 批次／实际源 | 结果 | 责任与处理 |
|---|---|---|
| CPU R0／4891fa9 | 四父四子＝6PASS、2FAIL、0skip，exit1 | 仅新R98父及冷网格子失败：普通无TerrainPlan的ChangeSet清b4.80被原terrain资格门拒绝。夹具／计划审定漏门，不改生产准入；[原结果](../tmp/r98-ground-receivers-20261104/cpu-result-r0.json)及jsonl保留，GPU此时未跑。 |
| CPU R1／461210766aa98f025fc841fcd0fad77b04f41436 | 四父四子＝8PASS、0fail／skip，exit0 | B两测试29b74bb修正合法入口，四完整父重跑，非拼接。冷网格子用两份独立合法Open与旧packet冻结，第三checked口承候选patch、第四真实R14 CP子承warm／延期／重绑。 |
| GPU首次／15f3b3686f83fa86caa626e15fefd155107a122a | 唯一父1PASS、0fail／skip，exit0 | C入口更正2f7fdd5合入后执行，产品Go仍同4891；一个host两合法冷Open，不再称GPU暖Apply。 |

[稳定汇总](../tmp/r98-ground-receivers-20261104/verification-summary-r0.json)绑定各source／exit及未变产品差异。CPU四父为`TestR98WaterObjectPaletteColorAndWarmReplay`、`TestR89gWaterShadowAlphaDepthLUTOnly`、`TestR5WaterGeometryCornersGroundAndLocalPatch`、`TestR5WaterColorDepthAndMaterial`；旧R5大GPU只窄改现执行控点expected，本轮未运行该大矩阵。

## 独立GPU水色与正常原图

唯一`TestR98WaterObjectPaletteGPU`沿事前[r1 expected](../tmp/r98-ground-receivers-20261104/lanes/b-fixture-r1/gpu-expected-r1.json)，r0原件保留、未按got调D／Global／Object／ROI／阈值。实际窗口120×64（请求96×64），两个中心RGBA分别为[非白Object图](../bin/0.17.52/acceptance/r98-water-object-lut-r0/object-row3.png)的(79,78,8,142)与[白Object重开图](../bin/0.17.52/acceptance/r98-water-object-lut-r0/object-row2-after-reopen.png)的(174,99,41,142)，ROI RGB／alpha容差2通过。CPU精确区分错误一次合乘的(80,79,8,142)，不以GPU±2冒1LSB量化已证。

[完整回执](../bin/0.17.52/acceptance/r98-water-object-lut-r0/actual-r0.json)：Doc“R98水面Object调制”、Scene901→902，两次rev1／cam1／env1／sim1，sample1→2、submission1→2、epoch1、FlightCount3、slot0→1，均completed＋presented。根亲看两PNG；只承两合法冷源的Object行／真实水色，暖功能由CPU分层，不冒GPU暖Apply或原机像素。

[正式目视回执](../tmp/r98-ground-receivers-20261104/visual-review-r0.json)actual4891／PID300620，Doc65fbb01a3b815d33900b803af5b331c7、rev1／cam2／env2／sim1、sample12>11／6146摆放、error null／paused=false／Save0。根亲看[右下一图](../bin/0.17.52/acceptance/r98-water-object-lut-r0/formal-original-right-lower.png)：水底地面与装饰在，D041黑覆盖仍在。此图仅承正常显示，不替代Object分支或原机像素；本批共三PNG根亲看。

## 环境、清理与边界

新Go与两次格式均沿完整22项／off；实际CPU／GPU／格式环境保GOENV空、GOWORK／GOTELEMETRY off、r76实际TEST telemetry目录，未设GC变量。沿既有无app配置加载入口，不增TransferSource或采样buffer，不改原图。

[清理回执](../tmp/r98-ground-receivers-20261104/owned-cleanup-r0.json)：旧268352经exact EXE Kill＋Wait退出，ExitCode原值null，仅旧owned base60,657,685B删除；新300620及base保留。六新GoWork一次NoForce全清、0错误，旧6处拒绝残留／暂停wt／nul不动。A只读／C计划／B实现／B两测试修正／C入口更正五完成wt已归档移除，本维护wt待根合后处理，不预填已清。

未跑race／全仓／大R5 GPU／性能／新增编辑Save冷开矩阵，根round128MiB、owner16MiB沿计划。[R01分系统源审](../tmp/r98-ground-receivers-20261104/lanes/b-design-r0/proposal-r0.md)撤回整类漏灯必修前提，UBR仅候选；[尾块源审](../tmp/r98-ground-receivers-20261104/lanes/a-shade-water-review-r0/source-conclusion-r0.md)不列本轮必修，原件保tmp，不加防御框架。D041原异步请求待新事实，不新做PE／客户端取证，也不阻其他具体渲染错误与覆盖；整体目标未完成。
