# R86z：模型BLP1与IDCT限定验收

2026-11-02。本轮模型BLP1 palette经济编码保留、通用BLP1接口改名及IDCT固定索引展开已完成限定源码／定向CPU／race／构建／堆诊断和正式原图观察；总体加载／内存目标仍未完成，goal保持active。范围见[R86z计划](R86z-MODEL-BLP1-PLAN.md)，保持既有优化组合，其它覆盖／KKWE与暂停worktree不动。

完整实现为`e8cc82f98171b6f0461fed5066e21cdb2def2d67`，测试单修为`c584f55ebef5b0c0b40c21fd71d2c4d704a35e7d`，产品不变。正式和堆诊断实际source均c584，构建时只有原`?? nul`、产品diff为空；后置维护提交不替构建或旧证据来源。本轮不改FW／page flags、GC政策或版本，原图Save0。

## 定向验证与测试探针修复

仅计划内10完整父及全部子项，按包CPU120秒／race360秒。最终[验证汇总](../tmp/r86z-model-blp1-20261102/verification-summary.json)每模式220个含父PASS行，不是220个父；最终各父无FAIL／SKIP／DATA RACE。

| 包 | 完整父 | CPU实际来源与记录 | race实际来源与记录 | 每模式含父PASS行 |
|---|---:|---|---|---:|
| render | 2 | e8cc82f，[r0](../tmp/r86z-model-blp1-20261102/render-cpu-r0-result.json) | c584f55，[r1](../tmp/r86z-model-blp1-20261102/render-race-r1-result.json) | 159 |
| sceneimport | 6 | 5父保e8cc82f [r0](../tmp/r86z-model-blp1-20261102/sceneimport-cpu-r0-result.json)，R16 credit父按c584f55 [r1复验](../tmp/r86z-model-blp1-20261102/sceneimport-cpu-r1-result.json) | c584f55，[r1](../tmp/r86z-model-blp1-20261102/sceneimport-race-r1-result.json) | 43 |
| app | 1 | e8cc82f，[r0](../tmp/r86z-model-blp1-20261102/app-cpu-r0-result.json) | c584f55，[r1](../tmp/r86z-model-blp1-20261102/app-race-r1-result.json) | 10 |
| jpegscan | 1 | e8cc82f，[r0](../tmp/r86z-model-blp1-20261102/jpegscan-cpu-r0-result.json) | c584f55，[r1](../tmp/r86z-model-blp1-20261102/jpegscan-race-r1-result.json) | 8 |

sceneimport首轮整命令为exit1，[失败日志](../tmp/r86z-model-blp1-20261102/sceneimport-cpu-r0.log)与result保留，仅其中另外5个完整父的38条PASS沿原来源使用，不能将整包r0写为exit0。新增调色板移交拒绝探针错误要求总EncodedBytes归零；真实loadModelRequest的MDL encoded lease到装配返回才退，纹理transfer只减自身额度，总Encoded从MDL＋texture降到仍非零的MDL。c584仅将探针改为Encoded严格下降且Workspace严格上升，typed预算拒绝、必须恰1次、客户端0读及全部候选／来源／信用回退断言、独立expected和产品均保持。r1只复验受影响完整`TestR16SceneImportRibbonCreditBeforeReadAndDecode`父及全部子项，5条PASS覆盖其旧失败父；其它CPU不重复，race10父统一按c584执行。

独立palette输入覆盖全原级／完整sampler／旧Key、真实cap经济边界、未选坏尾、真实transfer拒绝、nested回退及恢复owner收据；旧tiny JPEG及ground资格保持。IDCT沿原floatbits、冻结dense oracle、像素与零堆断言。[actual-go-env-r0.json](../tmp/r86z-model-blp1-20261102/actual-go-env-r0.json)记录实际GOENV为空、GOWORK／GOTELEMETRY为off、GOTELEMETRYDIR为原r76 telemetry目录；完整环境及TEST_TELEMETRY_DIR保原环境来源，不以环境变量名冒实际值。

## 构建及正式原图观察

[production构建](../tmp/r86z-model-blp1-20261102/product-build-r0/build-result.json)为ready=true／exit0，[main-only heap构建](../tmp/r86z-model-blp1-20261102/memory-build-heap-r0.json)为exit0，两者actualsource均c584，使用0.17.52新source槽，不替换封存产物。本轮没有新CPUprofile，R86y CPU保[原来源](ACCEPTANCE-R86y-LOAD-KERNEL.md)；先前1.736秒微核仅支持候选选择，不当实际地图或单项贡献证据。

[load-product-r0.json](../tmp/r86z-model-blp1-20261102/load-product-r0.json)为completed=true，正式far.error=null，source=c584；PID305924保留可见，原图Save0。

| 正式同图单次观察 | R86y／dab5 | R86z／c584 |
|---|---:|---:|
| cold首Presented | 17.875秒 | 17.297秒 |
| 同进程新Doc reopen首Presented | 23.422秒 | 22.281秒 |

分别单次下降3.23%／4.87%，不是稳定A-B或独占归因；不因一次坏测量回滚组合。重开安装18.172秒，oldLoading Step／pose各0只为本次采样值。cold为token2／sample3，repeat为新Doc token2／sample3；far为camera2／token11／sample13／order4、error=null。[三PNG目录](../bin/0.17.52/acceptance/r86z-load-product-r0/)含cold.png、repeat.png、first-unseen.png，根用view_image亲看cold／far，整体保持，未逐像素核对。

samples仍保旧token1／sample2 presentation提示、RecoverRequired=false；17.297秒lastError已空而renderError仍保旧头。本轮未修此状态，不称全时无错。

[windows-product-r0.json](../tmp/r86z-model-blp1-20261102/windows-product-r0.json)为本地20:22:54远景后的自然快照，forcedGC=false。

| 自然Windows单次快照 | R86y | R86z |
|---|---:|---:|
| WorkingSet | 970,256,384 B | 976,732,160 B |
| Private | 1,558,892,544 B | 1,481,097,216 B |
| PeakWorkingSet | 1,237,704,704 B | 1,256,022,016 B |

Private单次下降4.99%，WS／PeakWS略升，不能称全部内存域均降或已达原生口径。

## 独立堆诊断与字段口径

[memory-heap-r0.json](../tmp/r86z-model-blp1-20261102/memory-heap-r0.json)为completed=true／source=c584，诊断loaded15.922秒、reopened22.765秒，不能替换正式计时。empty／loaded／reopened的WindowsBeforeGC Private分别为52,506,624／1,371,238,400／1,515,937,792 B；以下字段为各自GoAfterGC：

| 阶段 | HeapAlloc | Sys | HeapSys | HeapReleased |
|---|---:|---:|---:|---:|
| loaded | 279,021,616 B | 697,895,160 B | 674,234,368 B | 23,044,096 B |
| reopened | 293,344,472 B | 1,054,673,144 B | 1,030,619,136 B | 295,403,520 B |

对[R86x原诊断](ACCEPTANCE-R86x-COLD-SOURCE-SHARING.md)的GoAfterGC HeapAlloc 290,694,456／292,017,632 B，分别为−4.02%／＋0.45%，首次下降而重开略升。WindowsBeforeGC与GoAfterGC在不同时点，不能相减推native；Sys、HeapSys、HeapReleased和HeapAlloc分别保原字段，不混称保留、归还或物理驻留。GC仅诊断，不是产品修复。

[pprof-heap-r0.json](../tmp/r86z-model-blp1-20261102/pprof-heap-r0.json)三条后处理exit0、同source；[loaded-flat](../tmp/r86z-model-blp1-20261102/loaded-flat.txt)的inuse_space采样269.14MiB，其中ReadBuffer64.73、compactGround13.85、compileClassicGeo15.53、TGA18MiB。decodePalettedMip不在top40，不等于0调用或净省；旧10.16MiB也是存活采样，不能据此计算精确收益。Go存活、pprof采样、自然Windows及GPU不相加。

## 进程、临时目录与未验范围

诊断PID228820已由根核EXE后终止，[heap-r0-stop-cleanup.json](../tmp/r86z-model-blp1-20261102/heap-r0-stop-cleanup.json)记录stopped=true并仅精确移除本轮临时base 60,657,685 B，之后才开始正式观察。旧PID280000停止事实见本轮[previous-product-stop.json](../tmp/r86z-model-blp1-20261102/previous-product-stop.json)，R86y旧报告保形成时可见状态，不追改。

[正式观察后末次tmp记录](../tmp/r86z-model-blp1-20261102/tmp-size-product-r0.json)为64,697,730 B／154文件，小于134,217,728 B；排除config、未连续测峰值，不冒全时达标。文档owner只引用既有记录，未新运行、测量或清理。

未跑新独立GPU门／R16 GPU／全仓／FPS／HTTP编辑Save／KKWE，旧GPU保原来源，新source实际图形证据仅为三PNG、帧身份和根看图。完整渲染一致性、编辑与总体性能／内存目标仍未完成；后续候选和授权只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)，不据本批局部通过自动实施下一产品。
