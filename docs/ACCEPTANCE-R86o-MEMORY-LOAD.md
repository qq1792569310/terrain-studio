# R86o限定验收：模型纹理待登记副本

2026-11-02。本轮内联Take所有权移交、生产模型纹理首用FW登记已实现并通过限定验证；内存下降已证，加载速度未达目标，不能表述用户整体目标完成。实施合同见[R86o计划](R86o-MEMORY-LOAD-PLAN.md)，当前状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 来源与验证

实际构建来源`e83501a7452bf53b67eea7b37d4e2dc02962cb69`，[正式构建](../tmp/r86o-memory-load-20261102/product-build-r0/build-result.json)成功。根记录当时`?? nul`，无产品diff；不称工作区clean，不以后置维护HEAD替代产品来源，本次未操作该项。

| 完整父范围 | 根集中结果与实际参数原件 |
|---|---|
| render九父CPU／race | 全过、exit0；[CPU](../tmp/r86o-memory-load-20261102/render-cpu-r0-result.json)、[race](../tmp/r86o-memory-load-20261102/render-race-r0-result.json) |
| sceneimport两旧父CPU／race | 全过、exit0；[CPU](../tmp/r86o-memory-load-20261102/sceneimport-cpu-r0-result.json)、[race](../tmp/r86o-memory-load-20261102/sceneimport-race-r0-result.json) |
| R3／R16两完整GPU父 | 全过、exit0；[GPU](../tmp/r86o-memory-load-20261102/gpu-r0-result.json)，五PNG在`bin/0.17.52/acceptance/r86o-gpu-r0/`，根已看G00／G01 |

CPU120秒／race360秒、GPU180秒沿既有入口集中运行，完整父名见计划，命令／环境及日志关联保原result。GPU显式Take，覆盖实际mesh／PRE2／RIBB及旧flight／恢复；R16 G02截断部分不冒覆盖。R13计算来源文件hash的GPU入口未跑、未迁移。

## 同口径内存观察

[基线](../tmp/r86o-memory-load-20261102/memory-baseline-r0.json)诊断来源`1ab2b14`、产品代码`2e5a086`；[after](../tmp/r86o-memory-load-20261102/memory-after-r0.json)来源`e83501a`，两份均completed。Windows统一取`snapshots.<phase>.windowsBeforeGC`的自然值，Go统一取同phase诊断GC后HeapAlloc，单位均为字节：

| 阶段／指标 | 基线 | after |
|---|---:|---:|
| loaded WorkingSet | 2,807,832,576 | 1,977,995,264 |
| loaded PrivateBytes | 3,310,616,576 | 2,532,888,576 |
| loaded Go live（GC后） | 1,129,914,000 | 807,094,664 |
| reopened WorkingSet | 2,979,151,872 | 2,140,012,544 |
| reopened PrivateBytes | 3,475,869,696 | 2,657,132,544 |
| reopened Go live（GC后） | 1,171,093,184 | 807,879,688 |

[loaded-flat](../tmp/r86o-memory-load-20261102/loaded-flat.txt)与[after-loaded-flat](../tmp/r86o-memory-load-20261102/after-loaded-flat.txt)的FW CreateTexture待登记拷贝采样373.86→60.86MiB；after大头仍是jpegToRGBA402.86MiB。Windows总量、Go live、pprof及显存不相加，不把全部进程降幅归给同一堆项。GC只为诊断采堆，本轮没有产品强制GC修复；empty未等所有GPU初始化，不能冒与War3相同基线。用户War3约200MB是参考而非硬限，目前未达。

## 时长、真实新帧与看图

诊断同口径Open至首帧41.625→38.203秒，重开47.703→50.031秒。正式[新PID270744观察](../tmp/r86o-memory-load-20261102/load-product-r0.json)completed=true：冷首帧41.547秒／同进程新Doc重开48.344秒；上一正式`2e5a086`为38.593／45.875秒，本次正式时长未改善，不能据单次范围波动作因果承诺或称速度达标。

正式观察记录两新Doc／新帧、cameraRevision2的首见远景；[cold](../bin/0.17.52/acceptance/r86o-load-product-r0/cold.png)、[repeat](../bin/0.17.52/acceptance/r86o-load-product-r0/repeat.png)、[first-unseen](../bin/0.17.52/acceptance/r86o-load-product-r0/first-unseen.png)已保存，根已看cold与远景。产品保持可见；不冒逐像素或动画全时一致，原图Save0。

未跑全仓、FPS矩阵、本轮之外的编辑／Save或覆盖矩阵；其它覆盖路线与worktree保持暂停。下一步继续加载与内存主线，压缩保留模型BLP1-JPEG及cliff账集合CPU仅是待审候选，尚未审定或授产品写入，不列已实现。
