# R86r：维护首帧资格元数据限定验收

2026-11-02。实际产品、四完整父CPU／race及正式／main诊断构建源均为`b6cf23717a1b692a9cbf3699f473a2af82116766`；后置维护HEAD不替产品来源。范围为[计划](R86r-FIRST-FRAME-PLAN.md)中的M临时qualification减负，2产品／1测试，普通作者wrapper仍完整构造资格。State.Cost／patch.Owned／AfterKey保持，仅临时TopologyPlan的PlanBytes／RetainedMetadataBytes随少建正文减少。

## 定向验证与构建

四完整父及其子项CPU／race均PASS、无SKIP、exit0，CPU120秒／race360秒；原件为[cliff-cpu-r0结果](../tmp/r86r-first-frame-20261102/cliff-cpu-r0-result.json)、[cliff-race-r0结果](../tmp/r86r-first-frame-20261102/cliff-race-r0-result.json)及同名log。父名与独立true参考／false after、patch、deps、Native键及旧根对照沿计划，不扩全仓矩阵。

[正式构建](../tmp/r86r-first-frame-20261102/product-build-r0/build-result.json)及main诊断构建成功；后者原件为`profile-build-after-r0.json`、`profile-build-cpu-r0.json`，命令／产物来源沿各JSON，不把维护提交替换为构建源。

## 同图正式与诊断观察

原图`D:\dzclient\Game\Warcraft III Frozen Throne\Maps\dz\other\一起刷刷刷!_地形2.w3x`，Save0。

| 口径 | R86q／aeb冷首帧／重开（秒） | R86r／b6cf冷首帧／重开（秒） |
|---|---:|---:|
| 正式新进程＋`--map`，再同进程新Doc | 26.454／30.750 | 24.375／28.156 |
| main-only空服务→Open→同进程重开诊断 | 24.844／30.547 | 25.437／28.625 |

正式[load-product-r0](../tmp/r86r-first-frame-20261102/load-product-r0.json)的PID292724单次冷／重开约减少7.9%／8.4%，不声称稳定收益或native parity。根pprof后处理约3秒与正式冷开窗口重叠，存在测量干扰，未重跑。

oldLoading Step／pose各1，如实保留，不写0或归因为某一调用。firstUnseenView实际camera.Revision2、identity.Token10／SampleSerial12／Order3、error null；[cold](../bin/0.17.52/acceptance/r86r-load-product-r0/cold.png)、[repeat](../bin/0.17.52/acceptance/r86r-load-product-r0/repeat.png)、[first-unseen](../bin/0.17.52/acceptance/r86r-load-product-r0/first-unseen.png)三PNG齐，根已看cold／far整体同前，不冒逐像素或原客户端全一致。

[memory-after-r0](../tmp/r86r-first-frame-20261102/memory-after-r0.json)的诊断PID264416，Windows统一取各阶段windowsBeforeGC，Go取afterGC堆，单位字节：

| 阶段 | 自然WorkingSet | 自然Private | Go afterGC |
|---|---:|---:|---:|
| loaded | 1,319,243,776 | 1,874,141,184 | 485,103,856 |
| reopened | 1,318,825,984 | 1,883,430,912 | 486,891,328 |

正式远景后另阶段[product-memory-r0](../tmp/r86r-first-frame-20261102/product-memory-r0.json)为自然WS1,447,964,672／private1,971,302,400／peakWS1,979,719,680字节，不混入诊断冷表。GC仅诊断，empty未专等GPU，Windows／Go／GPU不相加。

## CPU定位与证据边界

新源b6cf的[load-cpu-r0](../tmp/r86r-first-frame-20261102/load-cpu-r0.json)及同目录`after-cpu*.txt`为22.38秒窗口／30.01 CPU秒；基线5a主树／6cf产品为29.63秒／41.69 CPU秒。

| inclusive CPU项（秒） | 基线5a／6cf | 新源b6cf |
|---|---:|---:|
| PlanMaintenance | 11.36 | 6.48 |
| prepareTopologyWithSealNative | 7.01 | 2.42 |
| scheduleCamera | 1.17 | 0.71 |

窗口不同，inclusive项不相加，profile不当正式墙钟；比较跨有R86q，不能把全部下降归于R86r。新采样未出现Query不等于全程零调用，源码仅明确M绕过临时资格Query；scheduleCamera仍重复，可作为后续候选。

工具首轮load-probe after-r0因memory-probe已建`work-after-r0`，在产品启动前FileExistsError；失败原件保留。改唯一cpu-r0仅让构建记录指向同EXE，未改产品、未重构建、未删文件。

本批限定优化已验，加载仍需继续；下一候选待根启用，当前不授新源码。未跑GPU夹具／全仓／FPS／编辑Save／KKWE；旧R86p GPU保原source，本批图形范围为新源真实Vulkan冷／重开／远景三帧。原图Save0，其它覆盖／worktree保持暂停；唯一当前状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。
