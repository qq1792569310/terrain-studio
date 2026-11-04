# R112 PRE2页映射流限定验收

2026-11-05；根限定接纳PRE2流正确性、两对正常FPS及Private改善；总体性能、编辑等待与D041黑面目标继续。

## 范围与实际来源
- 依据[根汇总](../tmp/r112-pre2-stream-20261105/verification-summary-r0.json)、[计划及写集追加](R112-PRE2-STREAM-PLAN.md)与[生命周期审查](../tmp/r112-pre2-stream-20261105/lanes/lifecycle-review-r0.md)。完整B实现6ced782e4780b11b049f9dfd3958b0209f12878b；CPU／GPU／candidate及正式构建实际源f1a4feaf7caafcc61e8b886d370a5c33e758a54c。
- [正式构建](../tmp/r112-pre2-stream-20261105/product-build-r0/build-result.json)ready=true／exit0，source.preserved及runtimePackage.sourcePreserved=true；0.17.52／FW7bcb／libs14ec固定。后续cee仅README／D-01／施工表说明，产品diff=[]；本维护HEAD不替EXE来源。
- PRE2页改HostVisible＋PerFlight冻结流／binding9 pulling，保原arena／quad数学／WORD顺序／hash与112B push；weather原标准顶点路径不变。页独立Source／内容版本、released＋finished双门、全Source＋shadow＋全部flight容量及增长峰值按合同保留，无FW／API／作者时钟变化。

## CPU与真实GPU
- [CPU首轮](../tmp/r112-pre2-stream-20261105/cpu-result-r0.json)八父二十一子29PASS；R71Weather因根漏既有expected环境路径在readOracle失败，未进正文。[仅补路径重该完整父](../tmp/r112-pre2-stream-20261105/cpu-weather-result-r1.json)一父三子4PASS，产品／oracle未改；去重覆盖九父二十四子33PASS，最终0FAIL／0SKIP，不写九父首遍全绿。
- [GPU](../tmp/r112-pre2-stream-20261105/gpu-result-r0.json)两个完整父首跑通过，四PNG均根亲看：R112在首函数前简化为静态两cell同图两ROI，MDL色序按源码修输入且独立预期先冻；R101三灯图在独立r101子目录，原oracle／RGBA不改。不是原计划两张演化图、不是旧R58／大GPU矩阵。
- [R112两cell](../bin/0.17.52/acceptance/r112-pre2-stream-gpu-r0/two-cells.png)承实际UV／索引／非白顶点色；R101三图承原灯／关灯，旧flight／失败原子性由CPU分层，不冒全部设备或所有坏float像素。

## 正常性能与编辑限制
- 详见[两对比较](../tmp/r112-pre2-stream-20261105/comparison-r0.json)及[补对照事前计划](../tmp/r112-pre2-stream-20261105/paired-rerun-plan-r1.json)。各会话同机位预热10s／正常20s、无pprof／无其它产品；每窗内部同Scene累计present差／真实秒，非TokenHz、pose、scanout或GPU timer。

| 指标 | 第一对baseline→candidate | 第二对baseline→candidate |
|---|---|---|
| 正常成功呈现FPS | 6.298871→6.649052（+5.56%） | 5.644029→6.492038（+15.02%） |
| Windows自然Private | -4.79% | -5.15% |
| Windows自然WS | +0.20% | -9.33% |
| 加载秒 | 10.528→10.828 | 10.896→10.794 |
| 四动作客户端总等待秒 | 2.172→2.313 | 2.516→2.500 |
| stamp Apply→Present毫秒 | 666.084→661.762 | 723.969→718.469 |
| undo Apply→Present毫秒 | 620.685→583.292 | 673.830→652.767 |

- 合并各窗帧差／时长：239／40.024743秒＝5.9713→263／40.027382秒＝6.5705FPS（+10.03%）；不是跨Scene直接相减。两对自然Private下降，但WS方向不同、不作净驻留／长期内存／统计显著性结论；本批没有Heap／分配／pprof采集。
- 四会话九点及Undo均成功，原author／队列／客户端时间完整保留。stamp作者阶段137.534→168.813、164.398→167.094ms；undo作者129.177→190.935、118.078→155.538ms。总等待一增一减、加载无一致收益，不能因Apply→Present略降就宣称所有编辑无退化；后继继续定位作者等待，无p95承诺。

## 预览、清理与未运行边界
- [根读图](../tmp/r112-pre2-stream-20261105/visual-review-r0.json)含四GPU图与原图两张对照图，整体无明显画面恶化；动画相位不齐，非逐像素／原机配对，D041黑面仍在。
- [保留正式预览](../tmp/r112-pre2-stream-20261105/kept-preview-r0.json)actualf1／PID335168／原图6146／renderError=null／paused=false／Save0，已恢复右下camera；标题FPS9.0仅瞬时，不替正常窗口均值。Undo后标题仍有“*未保存”，不伪称作者clean；原图没有保存，不追加GUI最小化验收。
- [清理回执](../tmp/r112-pre2-stream-20261105/owned-cleanup-r0.json)两补对照自有base各60,657,685B已删，先前两份见[原base回执](../tmp/r112-pre2-stream-20261105/base-cleanup-r0.json)；五新GoWork一次NoForce全清、无重试，三已合新WT已清。PID335168及work-candidate-r1/base保留；本维护WT待根合后清，旧六处／pausedWT／nul／用户分析不动。
- round排除禁读config后64,545,659B＜256MiB，owner16MiB；沿完整22／off环境，B受改19Go唯一格式及新SPV编译／验证，不以逻辑容量账替Windows实测内存。
- 未race／整仓／FW矩阵／新原机取证／大GPU／Redo／编辑SaveAs或存盘冷开／Heap分配采样；R111度量／GUI、R107所有权、R109通用盒按本批直接覆盖范围沿用，不宣称全部旧套件重跑。下一步继续实际热点并关注作者／客户端等待，不重开黑面无证修改。
