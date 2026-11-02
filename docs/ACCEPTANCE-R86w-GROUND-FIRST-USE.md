# R86w：可信地表首用限定验收

2026-11-02。实现、CPU／race、新GPU、正式及main-only诊断构建source均为`ef4b35b6260d1590f571043eabcc64a166676bb9`，无测试后修复；原`?? nul`保留。范围为[计划](R86w-GROUND-FIRST-USE-PLAN.md)的2产品／4测试，接口／D02不再改；后置维护HEAD不替实际构建来源。

## 定向验证与构建

[verification-summary](../tmp/r86w-ground-first-use-20261102/verification-summary.json)及render-cpu-r0／render-race-r0各result/log：4完整父全部子项通过，每模式95个含父PASS行，无FAIL／SKIP／DATA RACE，CPU120秒／race360秒。真实scheduled维护及普通Apply→首绑、首用失败同Doc恢复与旧packet通过；R11 public签名／默认彩色oracle保持，仅private工厂生成独立灰度新Doc／Universe并一次Bind。

[gpu-r0](../tmp/r86w-ground-first-use-20261102/gpu-r0-result.json)的新`TestR86wGroundActualVulkanFirstUse`及白mip0／黑mip1两子通过；实际flight、同receipt及完成由既有R3 observer核对，不等于旧R3父重跑，旧R3只保2cac来源。

[product-build-r0](../tmp/r86w-ground-first-use-20261102/product-build-r0/build-result.json)ready=true、exit0，[正式EXE](../bin/0.17.52/ef4b35b6260d1590f571043eabcc64a166676bb9/r86w-product-r0/terrain-studio-kaiju-v3-0.17.52.exe)保独立source槽；[memory-build-heap-r0](../tmp/r86w-ground-first-use-20261102/memory-build-heap-r0.json)同源exit0，main-only、无resource overlay或新CPUprofile。

## 同图计时与新帧

原图`D:\dzclient\Game\Warcraft III Frozen Throne\Maps\dz\other\一起刷刷刷!_地形2.w3x`，Save0、无任何编辑Save。计时口径分列：

| 口径 | R86v／2cac冷首帧／重开（秒） | R86w／ef4冷首帧／重开（秒） |
|---|---:|---:|
| 正式新进程`--map`，再同进程新Doc | 19.391／23.531 | 18.422／23.594 |
| main-only heap诊断 | 19.360／33.297 | 16.953／23.515 |

正式[load-product-r0](../tmp/r86w-ground-first-use-20261102/load-product-r0.json)同ef4、completed=true／error=null，PID280528保留可见；重开安装18.516秒。单次冷快5.00%、重开慢0.27%基本持平，不称全面加载改善／稳定A-B或单项贡献，未挑优重跑。oldLoading Step／pose本次0／0，前1／1也仅观察值，不归为新增时钟修复。

首Presented token2／sample3，重开新Doc token3；far camera2／token12／sample14／order3、error null。[cold](../bin/0.17.52/acceptance/r86w-load-product-r0/cold.png)、[repeat](../bin/0.17.52/acceptance/r86w-load-product-r0/repeat.png)、[first-unseen](../bin/0.17.52/acceptance/r86w-load-product-r0/first-unseen.png)齐，根已看cold／far与上轮整体保持。初始cold samples仍保旧token1 presentation LastError“宿主未成功呈现此帧”、RecoverRequired=false，随后token2成功；不称全时无错、未修旧状态，不冒逐像素或原客户端全一致。

## 内存口径

[product-memory-r0](../tmp/r86w-ground-first-use-20261102/product-memory-r0.json)为正式far后本地16:01:08自然Windows，未强制GC，单位字节：

| 来源 | WorkingSet | Private | peakWS |
|---|---:|---:|---:|
| R86v／2cac | 1,167,253,504 | 1,672,876,032 | 1,481,482,240 |
| R86w／ef4 | 1,043,185,664 | 1,506,267,136 | 1,343,119,360 |

单次下降10.63%／9.96%／9.34%，不称稳定A-B或单项全部收益。

[memory-heap-r0](../tmp/r86w-ground-first-use-20261102/memory-heap-r0.json)completed=true／error无，WindowsBeforeGC与GoAfterGC分列，单位字节：

| 阶段 | 自然WS | 自然Private | Go afterGC |
|---|---:|---:|---:|
| loaded | 899,809,280 | 1,417,482,240 | 310,219,992 |
| reopened | 1,046,323,200 | 1,589,354,496 | 328,905,704 |

Go对R86v368,261,240／378,122,672下降15.76%／13.02%；同JSON Sys737,116,160／1,135,443,968，Released52,584,448／311,074,816。不混正式自然Win／Go／Sys／Released，不相加或把GC当产品修复。

`loaded-flat.txt`采样294.77MiB，`loaded-texture-paths.txt`的FWCreateTexture3.37（前59.14）为CPU像素pending、非显存；jpegToRGBA7.34、archiveReadBuffer80.03、compileClassicGeo19.18／cloneClassicGeometry15.46／TGA18.48MiB为较大项。pprof与实际Go分域、inclusive不加总，不称某一项独占全部收益。

## 顺序、环境与后续

诊断PID237912由根停止，并按[memory-heap-r0-stop-cleanup](../tmp/r86w-ground-first-use-20261102/memory-heap-r0-stop-cleanup.json)精确清其60,657,685B临时base，未碰原图／证据，然后才启动正式，没有两个观察进程并行。本轮tmp128MiB仅为已知runtime原包副本并存额度，不改产品预算；[temp-size-final](../tmp/r86w-ground-first-use-20261102/temp-size-final.json)收口64,683,133B低于128MiB（134,217,728B），未连续监控峰值，不写全时峰值已证。

go-env.json实际GOENV空／GOWORK=off／GOTELEMETRY=off，目录指TEST_TELEMETRY_DIR。无全仓／FPS／HTTP编辑Save／KKWE，不恢复暂停worktree。

本轮限定收口，整体goal仍active、仅本项目渲染／编辑。下一候选按新heap只读查archive原文与编译／几何副本持有，未授任何新产品；不扩页flags／全局池或预算框架，保持现组合。唯一状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。
