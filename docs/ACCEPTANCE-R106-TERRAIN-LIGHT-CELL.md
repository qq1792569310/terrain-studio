# R106：地形局部灯格首查询限定验收

2026-11-04。本批通过集中CPU、Dalaran候选实际图接纳及正式原图常规呈现检查点；整体渲染目标继续，非完整原生灯collector或D041修复。入口为[根汇总](../tmp/r106-terrain-light-cell-20261104/verification-summary-r0.json)，范围沿[冻结计划](R106-TERRAIN-LIGHT-CELL-PLAN.md)。

## 改动与来源

- 唯一产品`local_light.go`以1024格`cells`替换逐chunk排名map；同格首query按原XYZ排名，后续chunk复用。保choose／4096灯／八槽DNC剩额、模型与FX锚、逐chunk行／追加前缀／旧flight；每Prepare新建帧缓存，不冒全原生共享collector或纯帧号stamp复刻。
- 完整三Go为`fa508be9048ba632130c22dcc4510451e62c0cce`，计划／现行说明为`14cd5ef5af717d6a542358dc50c6900f331c9f03`，根接纳后合为`0f692e2b66c874b55410f65cbac05e0fcb4b05af`。
- CPU为主仓`c7aa8b9`加fa三Go overlay；候选构建为c7aa加fa产品overlay、exit0。两者没有在0f直接重跑；[源审与图像裁决](../tmp/r106-terrain-light-cell-20261104/visual-review-r0.json)的`productDiffFromTestedCandidate=[]`确认正式产品Go等同已验候选。后维护SHA不替代EXE来源。

## 集中CPU与实际图

- [CPU原件](../tmp/r106-terrain-light-cell-20261104/cpu-result-r0.json)：首遍四完整父16子／20PASS、0FAIL／0SKIP、exit0。父为`TestR106TerrainLocalLightCellCache`、`TestR89gChunkLightSamplesStartCorner`、`TestR97WaterLocalLightBudgetsAndFrozenRows`、`TestR80LocalLightPacketModelAndTerrain`。
- 新父核格键边界／同格双首query／邻格、旧packet与新Prepare刷新；R97仅适配原私有cache读侧，原灯序／bytes／pixel expected保持。CPU槽不替代实际像素。
- [before](../tmp/r106-terrain-light-cell-20261104/visual-before-r0.json)为aa6fcb6旧正式源，[after](../tmp/r106-terrain-light-cell-20261104/visual-after-r0.json)为候选overlay；同一Dalaran dome／1298摆放、午夜fogoff／pause900及同机位，均有实际完成新帧。根亲看两图：突兀青绿矩形消失、树灯周围更自然，未见明显恶化，因此接纳。
- [before PNG](../bin/0.17.52/acceptance/r106-terrain-light-cell-r0/before-dalaran-dome-night.png)与[after PNG](../bin/0.17.52/acceptance/r106-terrain-light-cell-r0/after-dalaran-dome-night.png)只承本场可见改善，不冒原机同像素或所有随机相位相同；1024格边及完整跨模型collector仍有边界。

## 正式构建与原图

- [正式构建](../tmp/r106-terrain-light-cell-20261104/product-build-r0/build-result.json)实际来源0f692e2b66c874b55410f65cbac05e0fcb4b05af，0.17.52／22,615,040B，ready=true／exit0，两来源守卫true；FW7bcb／libs14ec保持。
- [原图新帧](../tmp/r106-terrain-light-cell-20261104/visual-product-r0.json)：PID331044，Doc4894866565ff7d30851961b82c23cf9e／rev1／cam2／env1／sim1，sample10>9，6146摆放／renderError=null／paused=false／Save0。根亲看[正式PNG](../bin/0.17.52/acceptance/r106-terrain-light-cell-r0/formal-original-lit-right-lower.png)，常规显示正常，D041黑覆盖仍在。
- 原图PNG仅承正常呈现；Dalaran接纳图与正式图分源。没有把普通图当全部灯域、原机像素或编辑性能验收。

## 清理与保留边界

- 根回执已记[旧正式328640](../tmp/r106-terrain-light-cell-20261104/old-formal-owned-cleanup-r0.json)、[before323828](../tmp/r106-terrain-light-cell-20261104/before-owned-cleanup-r0.json)、[候选325600](../tmp/r106-terrain-light-cell-20261104/candidate-owned-cleanup-r0.json)按精确EXE停止，仅清各自base；新331044／base保留。
- [四新GoWork](../tmp/r106-terrain-light-cell-20261104/owned-gowork-cleanup-r0.json)已清，A／B新WT已归档移除；本C维护WT由根合后清，不预填已清。旧六处拒绝残留／暂停WT／nul及用户ANALYSIS文件保持。
- 未跑race／整仓／新synthetic GPU／性能／新增编辑存盘冷开；无性能百分比、净内存或完整编辑时延结论，所有实际地图会话Save0。
- [R105水后置负结果](../tmp/r105-water-order-20261104/verification-summary-r0.json)与D041未知仍独立；后继按具名可见差异推进。R104 profile中的PRE2几何重复分配仅可作穿插候选，本批不扩实现。
