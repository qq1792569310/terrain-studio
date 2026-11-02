# R86ad：连续冷信用数值基数复用限定验收

2026-11-02。产品、测试、两构建、诊断与正式观察actualsource均为`1f950eb9b8d0e929a57312b364d930b0c94b28a2`，无修复，原`?? nul`保留。按[R86ad计划](R86ad-COLD-CREDIT-REUSE-PLAN.md)完成限定验收，整体goal仍active，保持既有优化组合。

本批仅`internal/app/model_cold_credit.go`与`ribbon_lifecycle_test.go`原R16父：同credit连续成功Set只复用已验证基数字节数，其它FIFO事件或失败断连续；每次仍核其它credit与自身cost，keep完整扫描／身份合并。只保3个数值memo字段，不保活allocation map，不改run本体、公开合同、作者、Save或lease／Close。

## 定向验证与构建

[verification-summary.json](../tmp/r86ad-cold-credit-reuse-20261102/verification-summary.json)：CPU预算120秒为完整`TestR16ControllerRibbonCrossDocOwnersAndWarmRecovery`，12个含父PASS；race预算360秒另含原`TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort`，13个含父PASS。均exit0，无FAIL／SKIP／DATA RACE，无测试后修复；原FIFO测试文件未改。

新子项覆盖连续／交错credit、差1字节预算、scene安装及最后holder归还、keep完整报价，以及失败FIFO事件后typed身份冲突；独立期望不读memo字段，无产品命中计数、注入或AllocsPerRun。

[实际环境](../tmp/r86ad-cold-credit-reuse-20261102/actual-go-env-r0.json)的GOENV为空，GOWORK／GOTELEMETRY为off，GOTELEMETRYDIR仍为r76原TEST目录。[production构建](../tmp/r86ad-cold-credit-reuse-20261102/product-build-r0/build-result.json)ready=true／exit0，main-only CPU构建exit0，均同source；维护HEAD不替实际来源。

## 单次重开CPU

[reopen-after-r0.json](../tmp/r86ad-cold-credit-reuse-20261102/reopen-after-r0.json)记录cold17.860／install11.329／Ready16.360秒；profile只从reopen前至新Doc安装，Ready不纳窗口。诊断old token3→4，Step4→4、pose6→6；末个已开始帧符合预期，不宣称0调用。

| 单次诊断 | R86ac／0f5aa72 | R86ad／1f950eb |
|---|---:|---:|
| 窗口／总CPU秒 | 15.93／18.68 | 11.40／13.19 |
| currentColdCounter累计CPU秒 | 4.83 | 0.08 |

[after-counter](../tmp/r86ad-cold-credit-reuse-20261102/after-counter-r0.txt)保0.08秒；本轮worker10.71／load10.54／prepare8.57／JPEG decode4.85 CPU秒互相包含，不相加，不作wall／GPU独占收益、稳定A-B或实际命中率结论。

前三项top／focus后处理有效；JPEG -list的r0参数拆项失败、r1源定位失败原件保留且valid=false，r2 block／bits／idct成功。huffman-r2标准库同名段缺源，本项目段有效；修正均复用同profile、未重采地图，不混作产品失败或把exit0等同所有行有效。

[after-r0-stop-cleanup.json](../tmp/r86ad-cold-credit-reuse-20261102/after-r0-stop-cleanup.json)记PID303756停止前已核路径、pathMatchedBeforeStop=true，WaitForExit后精确清本轮base60,657,685 B，之后才正式。actualExe为退出后读取的null，原值及note保留，不能据此称停止前未比路径。

## 正式原图与自然Windows

[load-product-r0.json](../tmp/r86ad-cold-credit-reuse-20261102/load-product-r0.json)与[observation-summary.json](../tmp/r86ad-cold-credit-reuse-20261102/observation-summary.json)同source、completed=true，PID304624保留可见，Save0。cold17.360／reopen15.422／install11.329秒，对R86ac17.313／20.078／15.953为单次观察，冷开接近，不作稳定A-B或独占归因。

cold token3／sample4，repeat新Doc token2／sample3，far camera2／token8／sample10／order3、error=null。[三PNG目录](../bin/0.17.52/acceptance/r86ad-load-product-r0/)含cold.png、repeat.png、first-unseen.png；根亲看cold／far整体保持，未逐像素。

加载截图Busy429；正式oldLoading token7→8、Step／pose各＋1。本轮未追加failedOpen，失败回旧Doc证据仅沿[R86ac原source](ACCEPTANCE-R86ac-LOAD-DRAW-IDLE.md)，不称本轮重验；未修旧presentation提示，不称全时无错。

[windows-product-r0.json](../tmp/r86ad-cold-credit-reuse-20261102/windows-product-r0.json)为本地22:58:16远景完成后、未追加失败Open的自然快照，forcedGC=false：WS980,123,648／Private1,537,630,208／PeakWS1,246,945,280 B。与R86ac远景及失败恢复后的阶段不同，未证内存改善或原生达标。

[末次tmp记录](../tmp/r86ad-cold-credit-reuse-20261102/tmp-size-product-r0.json)为63,909,962 B／131文件＜134,217,728 B，排除config、非全时峰值；文档owner未另运行产品或清理。

无新heap／GPU门／FPS／全仓／HTTP编辑Save／KKWE；旧R86aa GPU、R86z heap等保原source，不改FW／GC／版本、暂停worktree或无关nul。下一只读JPEG解码候选由既有owner核查，未授新产品；pure ClassicDefinition继续暂缓，阶段与下一授权只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。
