# R86u：单次维护账与原纹理共享限定验收

2026-11-02。实际产品、8完整父CPU／race、正式及main诊断构建源均为`445be237597ce8713b00800f3f2dd4187a9ed610`，无测试后修复，构建时仅原`?? nul`。范围为[计划](R86u-SHARED-SOURCE-MAINTENANCE-PLAN.md)的8产品／5测试；本报告、计划末验收及施工表为后置维护，不替产品source，接口／D02不再改。

## 定向验证与构建

8完整父全部子项CPU／race全PASS，所有层级无SKIP／FAIL／DATA RACE，CPU120秒／race360秒。原件为以下result及同名log，精确父名沿计划；R86b原文件仅执行，新增会话／独立oracle对照位于原R11父。

| 包／父数 | CPU | race |
|---|---|---|
| blight／2 | [result](../tmp/r86u-shared-source-maintenance-20261102/blight-cpu-r0-result.json) | [result](../tmp/r86u-shared-source-maintenance-20261102/blight-race-r0-result.json) |
| editdoc／3 | [result](../tmp/r86u-shared-source-maintenance-20261102/editdoc-cpu-r0-result.json) | [result](../tmp/r86u-shared-source-maintenance-20261102/editdoc-race-r0-result.json) |
| sceneimport／3 | [result](../tmp/r86u-shared-source-maintenance-20261102/sceneimport-cpu-r0-result.json) | [result](../tmp/r86u-shared-source-maintenance-20261102/sceneimport-race-r0-result.json) |

[product-build-r0](../tmp/r86u-shared-source-maintenance-20261102/product-build-r0/build-result.json)ready=true、exit0，main-only CPU／heap诊断构建也成功。未额外跑GPU fixture，旧R86t R5 GPU保4abd原source；本源图形新证为正式真实Vulkan冷／重开／远景三帧。

## 同图正式观察

[load-product-r0](../tmp/r86u-shared-source-maintenance-20261102/load-product-r0.json)的PID296348已completed、正式窗口保留。原图`D:\dzclient\Game\Warcraft III Frozen Throne\Maps\dz\other\一起刷刷刷!_地形2.w3x`，Save0；以下均为正式单次口径：

| 产品源 | 冷首帧（秒） | 同进程新Doc重开（秒） |
|---|---:|---:|
| R86s／2c63d9e | 23.766 | 30.031 |
| R86t／4abd7e5 | 22.172 | 27.859 |
| R86u／445be23 | 18.312 | 22.750 |

本批重开安装18.125秒、oldLoading Step／pose各0，对4abd单次约快17%／18%，不称稳定收益或各单项贡献。far camera2／Token8／SampleSerial10／Order3、error null；[cold](../bin/0.17.52/acceptance/r86u-load-product-r0/cold.png)、[repeat](../bin/0.17.52/acceptance/r86u-load-product-r0/repeat.png)、[first-unseen](../bin/0.17.52/acceptance/r86u-load-product-r0/first-unseen.png)齐，根已看cold／far整体保持。cold末Presented4仍保旧token1 presentation LastError，不称全程无错。

[product-memory-r0](../tmp/r86u-shared-source-maintenance-20261102/product-memory-r0.json)为正式far后13:12:14自然Windows：WS1,352,925,184／private1,852,817,408／peakWS1,847,975,936字节，未强制GC。对4abd的WS1,417,789,440／private1,877,893,120小幅降低，但仍偏高，未建立War3约200MB增量的同口径达标结论。

## 独立堆与CPU诊断

[memory-heap-r0](../tmp/r86u-shared-source-maintenance-20261102/memory-heap-r0.json)的PID291300已completed，诊断冷16.969／重开21.984秒，不挑最快诊断数值当正式结果。Windows取windowsBeforeGC、Go取afterGC堆，单位字节：

| 阶段／来源 | 自然WorkingSet | 自然Private | Go afterGC |
|---|---:|---:|---:|
| loaded／4abd | 1,293,365,248 | 1,811,271,680 | 479,684,160 |
| loaded／445 | 1,238,892,544 | 1,800,048,640 | 480,226,456 |
| reopened／4abd | 1,418,809,344 | 1,920,278,528 | 506,790,816 |
| reopened／445 | 1,506,553,856 | 2,033,291,264 | 481,465,064 |

Go一增一减、Windows重开升高，不能称整体内存稳定下降。`loaded-flat.txt`采样454.48MiB（前446.50），ReadBuffer56.71／FWTexture67.80／Geometry44.01MiB，bytes.Clone未进前20；分配栈迁移不等于整份Clone归零或省33MB。采样不当实际逐字总量，Windows／Go／GPU不相加，GC仅诊断。

[load-cpu-r0](../tmp/r86u-shared-source-maintenance-20261102/load-cpu-r0.json)的PID293084已completed、profileReady=true，first24.859秒、窗口24.40秒／31.07 CPU秒；前4abd为19.98秒／26.67 CPU秒，本次整体诊断更慢，保留原件、未重跑挑优。M6.09→4.91 CPU秒；[cpu-blight-focus](../tmp/r86u-shared-source-maintenance-20261102/cpu-blight-focus.txt)全blight相关聚焦0.12 CPU秒且含初始构造，不能与旧walk2.64作同域比例对比。walk／NewOwned／OwnedUnion新未采到不等于函数为0，目标遍历开销明显缩小由源码、参考oracle与采样共同承证。

idct新2.69对前1.97 CPU秒，代码未变，反映单次／窗口／路径波动，不称JPEG退步、不撤回优化。包含项不相加、CPU非墙钟；诊断均为新槽main-only、无资源统计overlay，后处理在正式窗口前完成。

旧4abd heap后处理首用`geometryPacker[.]CreateGeometry`无匹配（接收者带右括号），`r86t-geometry-callers.txt`保留；改`geometryPacker.*CreateGeometry`一次的`r86t-geometry-callers-r1.txt`成功，35.30MiB均为registerClassicGeometry的CPU pending，不是GPU显存。此为旧堆查询修正，无新采样或产品改动。

## 范围与后续

本批限定收口，目标仍active，继续仅本项目渲染／编辑的性能内存主线。页私有uniform／storage单后备及35MB经典几何pending仅待选择候选，未授新源码；前者同lease独立捕获副本／完成门需根裁定，不能仅改两flags，不立产品修复或新增防御状态机／全局资源池。保持已有优化，不因单次波动判无效或撤回。

未跑全仓／FPS／HTTP编辑Save／KKWE；CPU保存fixture不等实际地图Save，原图Save0。其它覆盖／KKWE／worktree保持暂停，唯一状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。
