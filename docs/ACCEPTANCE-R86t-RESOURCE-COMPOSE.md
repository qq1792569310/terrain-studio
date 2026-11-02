# R86t：JPEG稀疏变换与水首用限定验收

2026-11-02。实际产品、6完整父CPU／race、R5实际GPU、正式及main诊断构建源均为`4abd7e52272472285bea9d37e73909157c6f4211`，无测试后修复，构建时仅原`?? nul`。范围为[计划](R86t-RESOURCE-COMPOSE-PLAN.md)中的4产品／3测试；实现检查点已保存，三份后置维护不替产品来源，INTERFACES／D02合同不再改。

## 定向验证

6完整父含全部子项CPU／race全PASS，所有层级无FAIL／SKIP／DATA RACE；CPU120秒／race360秒。原件为下列result及同名log，精确父名沿计划：

| 包／父数 | CPU | race |
|---|---|---|
| jpegscan／1 | [result](../tmp/r86t-resource-followup-20261102/jpegscan-cpu-r0-result.json) | [result](../tmp/r86t-resource-followup-20261102/jpegscan-race-r0-result.json) |
| sceneimport／3 | [result](../tmp/r86t-resource-followup-20261102/sceneimport-cpu-r0-result.json) | [result](../tmp/r86t-resource-followup-20261102/sceneimport-race-r0-result.json) |
| render／2 | [result](../tmp/r86t-resource-followup-20261102/render-cpu-r0-result.json) | [result](../tmp/r86t-resource-followup-20261102/render-race-r0-result.json) |

[gpu-r0](../tmp/r86t-resource-followup-20261102/gpu-r0-result.json)的`TestR5WaterActualVulkanCompositeAndLifetime`通过，约2秒真实Vulkan、非SKIP，保原像素／flight／恢复断言。[正式构建](../tmp/r86t-resource-followup-20261102/product-build-r0/build-result.json)ready=true、exit0；main-only heap及CPU诊断构建也成功。旧R86p GPU保原source，本批只将新源R5 GPU单独落账，不冒其它GPU通过。

## 同图正式观察

原图`D:\dzclient\Game\Warcraft III Frozen Throne\Maps\dz\other\一起刷刷刷!_地形2.w3x`，Save0。[load-product-r0](../tmp/r86t-resource-followup-20261102/load-product-r0.json)的正式PID248776窗口保留，冷／重开两新Doc新帧齐；以下均为正式单次口径：

| 产品源 | 冷首帧（秒） | 同进程重开（秒） |
|---|---:|---:|
| R86r／b6cf237 | 24.375 | 28.156 |
| R86s／2c63d9e | 23.766 | 30.031 |
| R86t／4abd7e5 | 22.172 | 27.859 |

本批安装19.265秒，oldLoading Step／pose各0；本次两项计时均比R86s快，但不称稳定收益或各单项贡献。R86r后处理重叠边界保留在[旧报告](ACCEPTANCE-R86r-FIRST-FRAME.md)，不重写；本次正式窗口前pprof已处理完、没有后处理重叠。

far camera2／Token11／SampleSerial13／Order3、error null；[cold](../bin/0.17.52/acceptance/r86t-load-product-r0/cold.png)、[repeat](../bin/0.17.52/acceptance/r86t-load-product-r0/repeat.png)、[first-unseen](../bin/0.17.52/acceptance/r86t-load-product-r0/first-unseen.png)齐，根已看cold／far整体保持。cold末呈现token4成功，但LastError仍保旧token1 presentation“宿主未成功呈现此帧”，不写全程无错、不冒逐像素或原客户端全一致。

[product-memory-r0](../tmp/r86t-resource-followup-20261102/product-memory-r0.json)是正式重开far后12:07:09的自然Windows：WS1,417,789,440／private1,877,893,120／peakWS1,870,614,528字节，未强制GC。R86s同阶段WS1,408,974,848／private1,914,781,696，一增一减，不称显著内存下降。

## 独立诊断口径

[memory-heap-r0](../tmp/r86t-resource-followup-20261102/memory-heap-r0.json)的PID292104已completed，诊断冷21.797／重开26.953秒。Windows取windowsBeforeGC、Go取afterGC堆，单位字节，不混正式快照：

| 阶段 | 自然WorkingSet | 自然Private | Go afterGC |
|---|---:|---:|---:|
| loaded | 1,293,365,248 | 1,811,271,680 | 479,684,160 |
| reopened | 1,418,809,344 | 1,920,278,528 | 506,790,816 |

对旧b6cf的Go loaded485,103,856／reopened486,891,328字节也是一降一升。`loaded-flat.txt`采样446.50MiB，FW CreateTexture62.32MiB，旧6cf为60.61MiB；这是非水专域，不能把全部省为水或据此判水方案无效。采样不当实际逐字总和，Windows／Go／GPU不相加，GC仅诊断。

[load-cpu-r0](../tmp/r86t-resource-followup-20261102/load-cpu-r0.json)的PID278028为19.98秒窗口／26.67 CPU秒、诊断首帧20.437秒；原件`cpu-flat.txt`／`cpu-cum-500.txt`。对比旧b6cf的22.38秒窗口／30.01 CPU秒：

| CPU项（秒） | b6cf | 4abd |
|---|---:|---:|
| decodeBlock | 5.31 | 4.52 |
| idct | 2.68 | 1.97 |
| idctDot | 0.98 | 0.77 |
| PlanMaintenance | 6.48 | 6.09 |
| blight walk | 2.86 | 2.64 |

包含项不相加，窗口不同且中间跨R86s相机改动，不报JPEG独占整图收益。诊断均沿旧main-only overlay，没有sceneimport／资源统计overlay，不冒资源计数实测或GPU耗时。

本批限定收口，目标仍active，加载／内存仍为优先方向。后续同根blight账复用和窄原成员共享仅候选，未授新源码；保持已有优化组合，不因单次波动撤回。未跑全仓／FPS／编辑Save／KKWE，原图Save0，其它覆盖／worktree暂停。唯一状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。
