# R86aa：模型storage页限定验收

2026-11-02。产品1／测试1实际source为`d5d6a647f2db565984be5a957d9358cd631a87ba`，无测试后修复，原`?? nul`保留。按[R86aa计划](R86aa-MODEL-STORAGE-PLAN.md)完成限定源码／定向CPU／race／单R3实际Vulkan／构建及正式原图观察；总体性能／内存目标仍未完成，goal保持active，保持既有组合。

## 定向验证与来源

[verification-summary.json](../tmp/r86aa-model-storage-20261102/verification-summary.json)记录两完整父CPU120秒／race360秒及全部子项一次通过，每模式5个含父PASS行、exit0，无FAIL／SKIP／DATA RACE。单`TestR3RendererActualVulkanClassicPipeline`实际Vulkan完整父exit0、1条PASS，范围沿原old packet／恢复／flight门；三项均为d5d6，render／gpu的result与log原件保同目录。

直接测试证明192 B需求取4KiB capacity、4416 B需求取8KiB；设备limit5000时分片实际上传4992＋192 B、capacity5000＋4096 B。同packet后续draw不换Ref、旧lease、归还后growth／高水位、错误优先顺序及失败退busy均保持。此为受控输入结论，本源未量实际地图blob数、实际flight数或Vk allocation，不由4KiB／1MiB单测推全图Private。

[actual-go-env-r0.json](../tmp/r86aa-model-storage-20261102/actual-go-env-r0.json)记录实际GOENV为空，GOWORK／GOTELEMETRY为off，GOTELEMETRYDIR仍为r76的TEST目录；维护HEAD不替这些实际来源。

## 构建与正式原图观察

production仅构建一次，[build-result.json](../tmp/r86aa-model-storage-20261102/product-build-r0/build-result.json)为ready=true／exit0、source=d5d6，0.17.52新source槽未替换旧产物。本轮无新heap／CPUprofile，旧R86z堆、R86y CPU及其它GPU保原source。

[load-product-r0.json](../tmp/r86aa-model-storage-20261102/load-product-r0.json)为completed=true、正式far.error=null，source=d5d6，PID303512保留可见、原图Save0。cold17.875／reopen22.610／install17.985秒，对R86z正式17.297／22.281秒单次均略慢，不预填加速、稳定退化或独占归因，不因一次坏测量回滚组合。oldLoading Step／pose为1／1，仅为本次采样。

cold为token4／sample5，repeat为新Doc token3／sample4，far为camera2／token11／sample13／order3、error=null。[三PNG目录](../bin/0.17.52/acceptance/r86aa-load-product-r0/)含cold.png、repeat.png、first-unseen.png；根用view_image亲看cold／far整体保持，未逐像素核对。

17.359秒samples仍见“画面更新失败：宿主未成功呈现此帧”，renderError为旧token1／sample2 presentation、RecoverRequired=false；本次成功cold为4／5，far.error=null。本轮没修旧提示，不称全时无错。

## 自然Windows观察

[windows-product-r0.json](../tmp/r86aa-model-storage-20261102/windows-product-r0.json)为本地21:11:04远景后的自然快照，forcedGC=false：

| 自然Windows单次快照 | R86z | R86aa |
|---|---:|---:|
| WorkingSet | 976,732,160 B | 975,630,336 B |
| Private | 1,481,097,216 B | 1,576,947,712 B |
| PeakWorkingSet | 1,256,022,016 B | 1,255,829,504 B |

Private上升、WS／Peak微降，不能称整体内存下降或已达原生。storage是device-local，PerFlight机制不等于实际flight数；请求capacity、Vk allocation、Go存活与自然Windows分别陈述，不从本轮结果量化Private的分配来源。

## 进程、临时目录与未验范围

旧PID305924已在测前由根核EXE后停止，见[previous-product-stop.json](../tmp/r86aa-model-storage-20261102/previous-product-stop.json)；R86z旧报告保形成时可见状态。本轮没有heap诊断或精确删base动作。

[tmp-size-product-r0.json](../tmp/r86aa-model-storage-20261102/tmp-size-product-r0.json)记录末次63,954,639 B／107文件，小于134,217,728 B；排除config、非全时峰值，文档owner未新测量或清理。

未跑全仓／FPS／HTTP编辑Save／KKWE，不改接口／D-01／D-02、FW flags、GC政策或版本，不动暂停worktree及无关nul。后续优先只读核纯ClassicDefinition跨Prepare复用，候选尚未授产品；确切资格、可复用数量及授权只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)，不提前写下一接口或轮次。
