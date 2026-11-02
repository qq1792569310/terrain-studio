# R86q：成功纹理请求缓存限定验收

2026-11-02。实际实现／正式及main-only诊断构建源均为`aeb4eef005d3a2da1f9769de8f115fa8b77ecd57`，原`?? nul`保留、无产品diff；后置维护HEAD不替构建来源。范围为[计划](R86q-LOAD-CACHE-PLAN.md)中的单次Prepare／nested-fork成功未替代请求复用，4产品／2测试。原fork回退、内容Key、作者／Save写集／clock／recover／lease合同保持，无B／FW／shader变化。

## 定向验证

5完整父CPU／race全PASS，无SKIP，按CPU120秒／race360秒集中运行；原件为[sceneimport-cpu-r0结果](../tmp/r86q-load-cache-20261102/sceneimport-cpu-r0-result.json)、[sceneimport-race-r0结果](../tmp/r86q-load-cache-20261102/sceneimport-race-r0-result.json)及同名log，父名与范围沿计划。真实资源读次数、多mip／私有JPEG源、sampler隔离、逐请求来源及失败回退等业务断言通过，未新采真实map请求次数或after CPUprofile，不能按旧99次重复decode推算实际收益。

[正式product-build-r0](../tmp/r86q-load-cache-20261102/product-build-r0/build-result.json)为ready，main-only诊断构建亦成功，均为aeb4eef，0.17.52新源使用独立槽。未重跑GPU夹具，R86p的6cf GPU结果只保原来源，不冒本批新源通过。

## 同图实测

原图`D:\dzclient\Game\Warcraft III Frozen Throne\Maps\dz\other\一起刷刷刷!_地形2.w3x`，Save0。两种计时分别与R86p同口径比较：

| 口径 | R86p／6cf冷首帧／重开（秒） | R86q／aeb冷首帧／重开（秒） |
|---|---:|---:|
| 正式新进程＋`--map`，再同进程新Doc | 26.046／30.719 | 26.454／30.750 |
| main-only空服务→Open→同进程重开诊断 | 24.516／31.141 | 24.844／30.547 |

正式未见整图墙钟收益，不宣传加速。[load-product-r0](../tmp/r86q-load-cache-20261102/load-product-r0.json)为complete，PID124620冷／重开两新Doc与新帧齐；旧加载Step／pose各0，far camera2、token11、error null。[cold](../bin/0.17.52/acceptance/r86q-load-product-r0/cold.png)、[repeat](../bin/0.17.52/acceptance/r86q-load-product-r0/repeat.png)、[first-unseen](../bin/0.17.52/acceptance/r86q-load-product-r0/first-unseen.png)齐，根已看cold／far整体同构图一致，不冒逐像素或原客户端全一致。

下表Windows均取诊断`snapshots.phase.windowsBeforeGC`，Go取对应afterGC堆，单位字节；来源为[R86p诊断](../tmp/r86p-load-memory-20261102/memory-after-r0.json)与[R86q诊断](../tmp/r86q-load-cache-20261102/memory-after-r0.json)，两者complete。

| 阶段／来源 | 自然WorkingSet | 自然Private | Go afterGC |
|---|---:|---:|---:|
| loaded／R86p | 1,335,431,168 | 1,884,028,928 | 489,262,344 |
| loaded／R86q | 1,307,762,688 | 1,789,173,760 | 483,676,032 |
| reopened／R86p | 1,398,607,872 | 1,954,131,968 | 504,551,720 |
| reopened／R86q | 1,394,892,800 | 1,932,595,200 | 492,128,544 |

正式重开＋far后另阶段[product-memory-r0](../tmp/r86q-load-cache-20261102/product-memory-r0.json)为自然WS1,438,257,152／private1,938,833,408／peak1,881,059,328字节，不混首帧或上表。GC仅诊断，不是产品修复；empty未专等GPU，Windows／Go／GPU不相加。

## 证据边界与后续

基线main-only CPU来源5a5969f／同产品6cf，29.63秒诊断窗口／41.69 CPU秒，resourceFork仅0.02 CPU秒，因此未实施大规模journal，只缓存成功请求；不能将全部cgocall归GPU。此为优化前定位，不冒本批after profile或真实map命中统计。

本批首项限定功能已验，整体目标未完成；下一项首帧候选待根授启用。未跑全仓／FPS矩阵／新CPUprofile／编辑Save／KKWE，未另跑GPU夹具；原图Save0，其它覆盖／worktree保持暂停。当前状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。
