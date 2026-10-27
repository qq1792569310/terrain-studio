# 0.17.6／R26限定验收

2026-10-28，R26普通实例与派生模型GEOS队列前缀的限定验收通过。真实产品、CPU、race、GPU和HTTP的范围与来源分别如下；完整War3 1.27渲染一致与KKWE真实编辑目标仍未完成，继续先做渲染、达成一致后再做编辑。当前状态见[施工计划](CONSTRUCTION-PLAN.md#当前状态)，本轮合同见[R26计划](R26-NATIVE-MODEL-QUEUE-PLAN.md)。

## 差异与实际来源

[Game 1.27已封对象生产链](../../../war3dll/work44_v3_war3_readiness/notes/n4-war3-true-culling.md#L16)及[队列链](../../../war3dll/work44_v3_war3_readiness/notes/n4-war3-true-culling.md#L189)支持本轮局部修正：普通实例和派生模型的GEOS采样后，不再以相机AABB诊断结果决定入队，保作者与材质层可见门、Scene遇见序、20B／24B各自前10000项和排序。`VisibleObjects`／`VisibleGeosets`仍是原相机诊断；24B共享队列的占位结果可因GEOS入队变化。PRE2／RIBB原本没有该包围盒门，其资格不改。并未据此声称世界根／FoW／visGroup、所有factory、完整Game后端或原机逐帧像素已复刻。

计划与完整实现检查点为`91f574d3a559e47b5335381698c19162b28e42c1`；GPU夹具后续只修测试函数。实际[产品构建](../tmp/r26-native-render-20261027/root/product-build-r0/build-result.json)为该提交加当时唯一`internal/render/renderer_r26_gpu_test.go` dirty，生产选源前后保持；[末端复核](../tmp/r26-native-render-20261027/root/final-product-source-r0.json)核2111项路径／大小／mtime及EXE元信息无漂移。EXE为`bin/0.17.6/91f574d3a559e47b5335381698c19162b28e42c1/r26-product-r0/terrain-studio-kaiju-v3-0.17.6.exe`，20939776B、UTC ticks `639287155753261623`，CLI／PE版本0.17.6、AMD64。后续文档或验收提交不替代该实际来源。

构建命令及工具见[产品命令](../tmp/r26-native-render-20261027/root/product-command-r0.json)：Go 1.26.0、Windows／amd64、CGO及现有MinGW工具，独立`bin/0.17.6/verification/r26-product-r0/go-work`。构建前后实际`GOTELEMETRY=off`、`GOTELEMETRYDIR`均为项目`tmp/r24-history-budget-root/tool-environment-r0/telemetry`，见[前](../tmp/r26-native-render-20261027/root/product-telemetry-before-r0.json)／[后](../tmp/r26-native-render-20261027/root/product-telemetry-after-r0.json)回执。

[A实施前审定](../tmp/r26-native-render-20261027/a/implementation-ready-r0.json)与[事前独立期望](../tmp/r26-native-render-20261027/a/queue-prefix-oracle-r0.md)不代替运行结果。首次[B类型编译](../tmp/r26-native-render-20261027/b/runs/b-types-r0/summary.json)实际是`df46c6e423f12e29986cc7a3cfa04da5b37368e5`加形成时12项dirty，exit0、compile-only；GPU夹具修复后[新类型编译](../tmp/r26-native-render-20261027/b/runs/b-types-r1/summary.json)实际为`91f574d3a559e47b5335381698c19162b28e42c1`加上述唯一测试dirty，exit0、compile-only。旧编译与test.exe不追改来源。[A对夹具修复的独立复核](../tmp/r26-native-render-20261027/a/gpu-fixture-ready-r1.json)确认只加入WSI前置、四点和帧强门不变；[A最终有限范围审计](../tmp/r26-native-render-20261027/a/final-scope-r0/audit.md)独立核对原始事件与各层回执，结论为可保存限定检查点、无阻塞，不追加测试。

R25的[0.17.5报告](ACCEPTANCE-0.17.5.md)保留形成时事实：实际EXE来自`adee87e891630201f51a82396eaf3939aed9b0c8`加当时四文档／六测试共10项dirty，不以R26来源回填。

## CPU与race

[CPU r0](../tmp/r26-native-render-20261027/b/runs/r26-cpu-r0/summary.json)在干净`91f574d3a559e47b5335381698c19162b28e42c1`执行，来源保持、exit0，一包12主37子全部pass、零skip。两新主分别覆盖普通／派生×20B／24B的冷、暖和相机迁移直接入口及作者可见资格；另10主为直接相关旧回归，精确主名及独立期望见[R26计划](R26-NATIVE-MODEL-QUEUE-PLAN.md#集中验证与预算)。

[首次race r0](../tmp/r26-native-render-20261027/b/runs/r26-race-r0/summary.json)以3分钟上限执行同集合，6主22子pass、零skip，但在`TestR4RendererSnapshotReferenceBodiesAndQueues/prefix`超时，package fail／exit1；未见`DATA RACE`不代表该次通过。新前缀主当次耗时约143.88秒。根仅将时限延至10分钟，用[r2定向runner](../tmp/r26-native-render-20261027/b/ready-r2.json)整包重跑，未减少主或拆分归并。

[fresh race r1](../tmp/r26-native-render-20261027/b/runs/r26-race-r1/summary.json)实际为`91f574d3a559e47b5335381698c19162b28e42c1`加唯一GPU测试dirty，前后来源保持；UTC 16:32:33–16:37:43，12主37子、package均pass，零skip、无`DATA RACE`、exit0。CPU和两次race的实际参数分别见[CPU命令](../tmp/r26-native-render-20261027/root/cpu-command-r0.json)、[旧race](../tmp/r26-native-render-20261027/root/race-command-r0.json)和[新race](../tmp/r26-native-render-20261027/root/race-command-r1.json)。旧失败不合并冒单次通过。

## 真实GPU

[GPU r0](../tmp/r26-native-render-20261027/b/runs/r26-gpu-r0/summary.json)实际submit、fence及一次1048576B copy后Present=false，单主／package fail、exit1；未到四点核对和PNG。其`actualGPUExecuted=false`表示完整门未过，不抹去已发生的提交、完成及copy。A初次源审漏核该前置，见[失败与修复复核](../tmp/r26-native-render-20261027/a/gpu-failure-and-fixture-review-r1.md)。根按[修复授权](../tmp/r26-native-render-20261027/root/gpu-fixture-repair-grant-r0.json)仅补测试夹具resize／SetView后的既有WSI排空、Poll、Remake前置，未改产品、对象数、独立期望或Present门；失败原件保留。

[GPU r1](../tmp/r26-native-render-20261027/b/runs/r26-gpu-r1/summary.json)复用新类型编译的test.exe，唯一主和package pass、零skip、exit0，实际执行约5.20秒；一个512×512场景、20002对象，20B与24B各Collected10001／Accepted10000／Truncated1，真实submission1、completion／Present与一次有效copy。该时间只对应已编译GPU主，编译另记。[回执](../bin/0.17.6/verification/r26-gpu-r1/geos-prefix-receipt.json)和根的[实际目检](../tmp/r26-native-render-20261027/root/gpu-visual-review-r0.json)记录2512B PNG及事前四点，分量容差均为0：

| 队列／对象 | 像素 | 期望与实际RGBA |
|---|---|---|
| 20B第10000，接纳 | (352,144) | [220,20,30,255] |
| 20B第10001，截断 | (160,144) | [20,180,30,255] |
| 24B第10000，接纳 | (352,336) | [220,20,30,255] |
| 24B第10001，截断 | (160,336) | [20,180,30,255] |

该GPU测试是V3有限前缀与独立期望对照，不是Game原机配对像素；逻辑packet正文3840000B及push 1920000B是布局估计，不是Go heap或driver实际峰值。

## 实际产品HTTP与停止

[HTTP r0](../tmp/r26-native-render-20261027/root/http-command-r0.json)在任何请求前因旧父构造缺少`args`失败，未执行Open或捕获。独立[r1侧车](../tmp/r26-native-render-20261027/c/http-r1/README.md)只补无I/O对象构造，保来源／进程身份及帧强门；沿用同一已启动blank实例的首个Open，没有新PID或冷开。

[HTTP r1结果](../tmp/r26-native-render-20261027/root/http-main-r1/result.json)与[实际命令](../tmp/r26-native-render-20261027/root/http-command-r1.json)：PID `219144`、创建FILETIME `134375924811233769`，只读打开R16冻结主地图，1个Open job完成，R005 profile Ready且1个placement。捕获同Doc、Scene1／revision1／camera2／environment1／simulation1，sample10、token8／submission8，completion与Present均完成。截图后同身份状态为sample11、`SampledInstances=16`、`Queue20Accepted=2`；这证明同身份较新状态已有模型采样及GEOS入队，不是截图同样本的逐条队列回执。PNG 1280×780／565077B，服务正文与文件及重复读取一致；[根实际目检](../tmp/r26-native-render-20261027/root/http-visual-review-r0.json)看到地形、水、模型与效果。

本小图不证明踩中10000前缀，该边界由CPU及唯一GPU场景承担。本轮没有作者编辑，Save0／新PID冷开0；R25保存与冷开只沿用其原报告范围。[严格Stop](../tmp/r26-native-render-20261027/c/http-r0/stop/r26-stop-r0/summary.json)为`controlled_stop`、进程及服务身份均匹配，实例已停，[启动会话](../tmp/r26-native-render-20261027/root/launch-command-r0.json)exit0；不冒正常GUI Close或device-loss验收。

## 工具、临时预算与未覆盖项

来源库存旧JSON与新`OrderedDictionary`排序语义不同的误报由[执行前纠正](../tmp/r26-native-render-20261027/root/inventory-object-correction-r0.json)统一对象类型后，仍按786项路径／大小／mtime严格核对；GPU独立工作目录和runner适配记录见[B侧车](../tmp/r26-native-render-20261027/b/ready-r1.json)。没有放宽来源或覆盖旧结果。

[R26库存r1](../tmp/r26-native-render-20261027/root/temporary-build-and-budget-r1.json)记录tmp约7070292B／553文件，低于本轮128MiB上限；bin中8槽与两个test.exe共70673722B另计、保留。r0库存因OrderedDictionary求和得到null，已按键求和更正并保原件；未把null当零。R25同类清理的两次自动审批审查先前仅返回`blocked by policy`，16个test.exe共398542121B及10槽保留；本轮没有新增删除尝试，也未绕过，不冒本轮再次被拒。

未运行整仓／FW全套、R16旧大GPU矩阵、普通FPS对比、新Save／冷开或Game原机逐帧配对。其它factory、世界根／FoW／visGroup、完整日时／雾天气、Go heap／driver峰值和正常Close仍未闭合。当前编译profile仍为KKWEEditorD3D8，本轮只采用Game已封的局部对象队列规则。[SNDS结构错误传播](../tmp/r26-native-render-20261027/a/native-model-audit-r0.md)已据原生和当前正式消费链提出为下一独立窄候选，尚未实施或授予下一批写入。

原图、外部客户端与临时产物不纳产品提交；本轮不读改`config.json`、不计算文件hash、不push／tag或改写历史。修复与限定验收由根核对暂存白名单后独立保存，不预填未来提交SHA。
