# R86ae：经济模型JPEG冷验证与编码身份限定验收

2026-11-03。6产品／4测试文件、两构建、诊断与正式观察actualsource均为`d4e70b398649a1feb40c3662f4970548f5577886`，无修复、原`?? nul`保留。按[R86ae计划](R86ae-MODEL-JPEG-VALIDATION-PLAN.md)完成限定验收；证据目录仍为`tmp/r86ae-model-jpeg-validation-20261102/`，跨日不迁，整体goal仍active。

仅经济classicTexture BLP1 JPEG启用完整冷验证及独立编码Key；相同编码共享、同像素不同编码／未读尾不同可拆分，raw尾参与Key是已审合同。10父覆盖虚拟Workspace预留最终退款、真实cap／transfer／duplicate、错误分类、nested回退／恢复与原ownership；不把新域称旧RGBA等价，原其它格式／消费者入口保持。

## 定向验证与构建

[verification-summary.json](../tmp/r86ae-model-jpeg-validation-20261102/verification-summary.json)记录CPU／race各10个完整父与全部子项首遍exit0，每模式217个含父PASS，无FAIL／SKIP／DATA RACE；范围为计划列明的JPEG二父／BLP一父／sceneimport六父／render一父，不扩全仓。

[实际环境](../tmp/r86ae-model-jpeg-validation-20261102/actual-go-env-r0.json)的GOENV为空，GOWORK／GOTELEMETRY为off，GOTELEMETRYDIR仍为r76真实原TEST目录。[production构建](../tmp/r86ae-model-jpeg-validation-20261102/product-build-r0/build-result.json)ready=true／exit0，[main-only CPU构建](../tmp/r86ae-model-jpeg-validation-20261102/profile-build-after-r0.json)exit0，均同source；维护HEAD不替构建来源。

## 单次重开CPU

[reopen-after-r0.json](../tmp/r86ae-model-jpeg-validation-20261102/reopen-after-r0.json)记录cold15.547／install10.015／Ready14.250秒；profile仅reopen前至新Doc安装，Ready不纳窗口。诊断old token3→4、Step3→4、pose5→6，末个已开始帧符合预期，不称0调用。

| 单次诊断 | R86ad／1f950eb | R86ae／d4e70b3 |
|---|---:|---:|
| 窗口／总CPU秒 | 11.40／13.19 | 10.09／12.03 |
| 完整JPEG解码累计CPU秒 | 4.85 | 1.32 |
| IDCT累计CPU秒 | 1.87 | 0.43 |

本轮worker9.39／load9.23／prepare6.88／classicTexture1.93、ValidateNativeJPEGMip1.49／jpegscan.Validate1.47、currentColdCounter0.09 CPU秒；新验证分支被真实采到，完整decodeJPEGMip仍有1.32秒。各项inclusive不相加，不能将原4.85秒全当节省，不作稳定A-B、wall独占或GPU时间结论。

[pprof-after-r0.json](../tmp/r86ae-model-jpeg-validation-20261102/pprof-after-r0.json)三条后处理均exit0且有效，本轮无后处理失败或重采。R86ad及更早CPU保各自source，不把本轮结果回填旧原件。

[prior-product-stop.json](../tmp/r86ae-model-jpeg-validation-20261102/prior-product-stop.json)保旧PID304624核EXE后停止来源；[after-r0-stop-cleanup.json](../tmp/r86ae-model-jpeg-validation-20261102/after-r0-stop-cleanup.json)保诊断PID287160实际EXE有值并匹配，WaitForExit后仅清本轮base60,657,685 B，之后才正式观察。

## 正式原图

[load-product-r0.json](../tmp/r86ae-model-jpeg-validation-20261102/load-product-r0.json)与[observation-summary.json](../tmp/r86ae-model-jpeg-validation-20261102/observation-summary.json)同source、completed=true，PID281528保留可见、Save0。cold15.265／reopen13.312／install9.250秒，对R86ad17.360／15.422／11.329为单次观察，不作稳定A-B或独占归因。

cold token5／sample6，repeat新Doc token1／sample2，far camera2／token10／sample12／order3、error=null。[三PNG目录](../bin/0.17.52/acceptance/r86ae-load-product-r0/)含cold.png、repeat.png、first-unseen.png；根亲看cold／far整体保持，未逐像素。

cold模型统计与R86ad相同：SampledInstances5945、VisibleGeosets119，Q20 collected／accepted均5026，Q24 collected／accepted均5266，两truncated均0。只证这些统计及图像，未量化新域GPU拆分或纹理数。

正式截图Busy429；old token8→9、Step／pose各0。本轮未新测failedOpen，仅沿[R86ac原source](ACCEPTANCE-R86ac-LOAD-DRAW-IDLE.md)失败恢复证据，不称本轮重验或全时无旧presentation提示；遮挡／resize／交换链重建旧画面边界未扩验。

## 自然Windows与边界

[windows-product-r0.json](../tmp/r86ae-model-jpeg-validation-20261102/windows-product-r0.json)为本地11-03 00:26:04远景后、未追加failedOpen的自然快照，forcedGC=false；对前轮同名阶段：

| 字段 | R86ad | R86ae |
|---|---:|---:|
| WorkingSet | 980,123,648 B | 954,830,848 B |
| Private | 1,537,630,208 B | 1,460,789,248 B |
| PeakWorkingSet | 1,246,945,280 B | 1,193,615,360 B |

Private单次约少73MiB，未作稳定归因或原生达标结论；无新Go堆，不差算native。[末次tmp记录](../tmp/r86ae-model-jpeg-validation-20261102/tmp-size-product-r0.json)为64,033,932 B／122文件＜134,217,728 B，排除config、非连续峰值。

无新heap／GPU门／全仓／FPS／HTTP编辑Save／KKWE，不改FW／GC／版本、旧报告或暂停worktree。整体目标未完成，阶段与后续授权只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。
