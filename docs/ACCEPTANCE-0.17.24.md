# 0.17.24 限定验收：R45 Game RIBB KRTX原生整数wire

日期：2026-10-30。R45功能范围限定验收通过，本轮临时构建产物清理未闭；War3 1.27原生视觉一致目标继续，KKWE真实编辑尚未启动。当前状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)，具体合同和选择见[R45计划](R45-GAME-RIBB-NATIVE-WIRE-PLAN.md)。本报告记录已发生的验证，验收维护提交尚待保存，不预填其提交号。

## 范围与实际来源

普通Game及Game岸浪生产源对二进制RIBB KRTX mode2／3明确采用每键8B的原生读取及同策略报价；不按扩展名、解析失败或来源猜测切换。现有`ParseSource`、`QuoteRibbonCompile`和旧Game编译入口继续保typed16语义，真实MDL走原16B内部桥，KMTF及其他整数轨不随此改变。特殊岸浪选中`.mdl`候选时仍按既有二进制分派。`SourceAssetParseABI`由2变3，不以其替代Ribbon定义键区分。

实际RIBB属性KRTX可能出现两种版式时，原生定义Key使用版本化分域，纯FX缓存不跨reader借用；raw0／1、无KRTX和MDL等无版式差异的输入保原有共享。普通／岸浪同一Game源继续共享RuntimeSourceKey、PRE2原型和CRT过程；本轮没有开放同一RuntimeSourceKey下两种reader定义并行，也未放宽渲染联合身份门。

[计划＋完整实现检查点](../tmp/r45-game-ribb-native-wire-20261029/root/execution-source-r2.json)为`37c3e018a3a39448b048f48447bd22ac05ba98be`。首轮CPU来源为`5d50c95ba3979a5e64c92dc51bd4220e53434943`；三项测试修复及相关文档另存后，复验、fresh race、GPU、[产品构建](../tmp/r45-game-ribb-native-wire-20261029/root/product-build-r0/build-result.json)、独立侧车及HTTP使用实际来源`fa4cb6fa62b684b84e687cc1c9bed5581c066f17`，构建时工作区clean、前后来源保持。后置报告或清理维护不替换实际构建来源。

产品EXE为[terrain-studio-kaiju-v3-0.17.24.exe](../bin/0.17.24/fa4cb6fa62b684b84e687cc1c9bed5581c066f17/r45-product-r0/terrain-studio-kaiju-v3-0.17.24.exe)，21186048B、UTC ticks 639288892881907552；CLI为`terrain-studio-kaiju-v3 0.17.24`，PE为AMD64、文件与产品版本0.17.24。构建结果核新槽、实际来源和路径守卫，主包、COFF对象与临时候选放本版verification，最终EXE和资源留产品目录。独立输入侧车[构建记录](../tmp/r45-game-ribb-native-wire-20261029/root/http-input-tool-build-r0/summary.json)为exit0；侧车用于归档与保存审计，不代替产品运行。

## 集中CPU、race与有限GPU

事前冻结的[唯一选择](../tmp/r45-game-ribb-native-wire-20261029/root/selection-plan-r0.json)为四包、25主97直接子、122个主／直接子终态，分9组；[24例持久夹具](../internal/war3/mdx/testdata/r45_krtx_native8_reference.json)及独立预期在首次执行前由[根审定](../tmp/r45-game-ribb-native-wire-20261029/root/independent-fixture-and-selection-review-r0.json)，没有用产品got生成预期。

| 集中门 | 实际结果与来源 |
|---|---|
| CPU首轮 | [cpu-r2](../tmp/r45-game-ribb-native-wire-20261029/root/cpu-r2/summary.json)在5d50c95执行全部9组，22／25主、94／97直接子通过，3主3子失败、0 skip；执行13.9987001秒，编译另计。三处失败原始日志保留。 |
| CPU限定复验与归并 | [cpu-retest-r0](../tmp/r45-game-ribb-native-wire-20261029/root/cpu-retest-r0/summary.json)在fa4cb6f重跑三个主及其12个直接子，3主12子通过。按主重置，保留首轮107个不受影响终态，替换15个终态；[归并核对](../tmp/r45-game-ribb-native-wire-20261029/root/cpu-merge-verification-r0.json)和[根来源差异裁定](../tmp/r45-game-ribb-native-wire-20261029/root/cpu-merge-root-decision-r0.json)认定最终25主97子全通过、0 fail／0 skip。两次来源不同，**不是一次完整全跑**；原3主3子失败不删除。 |
| fresh race | [race-r0](../tmp/r45-game-ribb-native-wire-20261029/root/race-r0/summary.json)在fa4cb6f重新编译四包，9组25主97子全通过，0 skip、无DATA RACE；执行37.0566545秒，编译另计。 |
| 唯一GPU | [gpu-r0](../tmp/r45-game-ribb-native-wire-20261029/root/gpu-r0/summary.json)在fa4cb6f为1主0子、exit0；512²、1 scene／1 copy，162个固定控点通过，执行2.9041566秒，编译另计。 |

首轮三处失败分别是scene新例的客户端夹具缺严格缺席查询、scene旧R30断言漏现行PV／RV／RS／RT包装，以及app新例未承接同体地形镜像造成Undo桥接版本冲突。[修复源审](../tmp/r45-game-ribb-native-wire-20261029/root/test-repair-review-r0.json)仅改这三份测试及两页维护文档，保严格来源、版本与原断言；独立夹具、旧gold和选择表未改。两个同源双解释及报价见证、旧typed／MDL／KMTF、普通／岸浪资源、PRE2原型与CRT顺序、作者历史、Abort及暖冷恢复均按固定选择的CPU／race范围检查，不延伸到未选测试。

GPU用两份1080B真实MDX输入，KRTX分别为mode2／3、各两条8B键，两个Game对象／两个实际源及对应原型；三pose、完整40顶点、12个WORD索引、两条六DWORD排序行、两条各32B push、实际纹理绑定和帧receipt按事前独立预期核对。[receipt](../bin/0.17.24/verification/r45-gpu-r0/ribb-native-integer-wire-receipt.json)记录FW纹理／sampler创建请求，返回纹理ref与两次draw绑定一致；**没有读取GPU驱动内部sampler状态**。[GPU PNG](../bin/0.17.24/verification/r45-gpu-r0/ribb-native-integer-wire.png)的(160,96)与(160,352)各9×9均为蓝色RGBA(0,0,255,255)，容差0，共162点。这是有限受控消费，不是原Game配对像素或全DWORD图像金样。

## 公开作者、新帧、保存与冷开

[输入审计](../tmp/r45-game-ribb-native-wire-20261029/a/input-audit-before-r0.json)以R44已封母包为基底：26成员＝24正文＋2内部、8作者、512B前缀。mixed的KRTX mode由1改2、Ready的mode由1改3，两条原8B键和其他成员正文保持；Ready虽为`.mdl`名称，实际为MDX二进制。原R16输入及R44母包按来源和全文保护。

[主流程](../tmp/r45-game-ribb-native-wire-20261029/c/http-r0/invoke/main-r0/report/result.json)使用PID 229240，通过公开HTTP完成打开、一次真实Stamp、Undo、Redo四态，每态核289个完整7B地形点、作者以及M／Scope／P1；Stamp、Undo、Redo和同Doc暖恢复都等待对应Doc／revision／scene／camera／simulation的完成与呈现新帧。主Doc作者版本依次为1、2、3、4，恢复保Doc与版本4并由scene 1进入scene 2。主流程Save1；其结果中的`saveAuditPending=true`是形成时状态，后续独立审计已完成。

[独立保存审计](../tmp/r45-game-ribb-native-wire-20261029/a/save-audit-r0.json)核真实Save回执逻辑写集为`war3map.w3e`、`war3map.wpm`，正文ByteChanged也仅这两项；内部`(attributes)`变化单列。DOO／W3E／WPM最终正文分别460／2068／4112B，8作者、特殊尾、最终地形及P1符合事前预期，原DOO、未写MDX／MDL与原包保持。attributes消费并核容器布局及未写成员原字段；**没有重算已写成员checksum的独立有效性**。

[冷开](../tmp/r45-game-ribb-native-wire-20261029/c/http-r0/invoke/reopen-r0/report/result.json)以同一实际EXE的新PID 234296打开Save1副本，核最终作者／资源和新帧，Save0；不重演主历史。[主停止](../tmp/r45-game-ribb-native-wire-20261029/c/http-r0/stop/main-r0/summary.json)及[冷停止](../tmp/r45-game-ribb-native-wire-20261029/c/http-r0/stop/reopen-r0/summary.json)均核PID、创建时间、镜像及服务session后受控停止。根已查看[主PNG](../bin/0.17.24/acceptance/r45-main-r0/recovered.png)及[冷PNG](../bin/0.17.24/acceptance/r45-reopen-r0/cold.png)，细节与帧身份见[根复核](../tmp/r45-game-ribb-native-wire-20261029/root/http-save-cold-root-review-r0.json)。HTTP不直接回读逐对象slot／UV bits；截图和较新消费者统计不能代替同一采样的逐对象数值。

## 环境边界、保留原件与后继

CPU前置运行器的[r0](../tmp/r45-game-ribb-native-wire-20261029/root/cpu-r0/summary.json)误拒带日期的telemetry off模式，[r1](../tmp/r45-game-ribb-native-wire-20261029/root/cpu-r1/summary.json)误判`go env GOENV`为空；两次均在测试／测试编译前退出，修正后才执行cpu-r2。根一次用`git diff --no-index`对照临时脚本产生Git对象摘要，违反项目禁止文件hash约定，不计合规来源核验；已改用[直接文本对照](../tmp/r45-game-ribb-native-wire-20261029/root/runner-mode-fix-review-r1.json)。

[A自检](../tmp/r45-game-ribb-native-wire-20261029/root/owner-a-static-environment-boundary-r0.json)的Go build／gopls为exit0，但默认缓存与TEMP在项目tmp外、GOTMPDIR为空；[B自检](../tmp/r45-game-ribb-native-wire-20261029/root/owner-b-static-environment-boundary-r0.json)的两次gopls为exit0，实际go env未核且申报的GOTMPDIR不在verification；[C自检](../tmp/r45-game-ribb-native-wire-20261029/root/owner-c-static-environment-boundary-r0.json)的Go build为exit0，但缓存位于`bin/_cache`，TMP／TEMP位于bin内；[根静态类型诊断](../tmp/r45-game-ribb-native-wire-20261029/root/root-static-cache-boundary-r0.json)为exit0，但缓存位于`bin/_cache`。四者均只作非合规静态参考，不计入本次合规验收。C和根的`bin/_cache`记录不证明其中具体文件已被写入，也不因此清理该目录。

产品构建前后[独立telemetry探针](../tmp/r45-game-ribb-native-wire-20261029/root/product-telemetry-preflight-r0.json)和[后置记录](../tmp/r45-game-ribb-native-wire-20261029/root/product-telemetry-postflight-r0.json)显示指定项目内目录及off；前置探针的GOTMPDIR仍是侧车槽，不能作为产品构建工作目录证据。产品脚本记录的实际GOTMPDIR与后置探针均为本轮产品verification槽。探针与构建继承同一telemetry变量，但构建子进程没有直接回读telemetry项，不能把独立探针冒成子进程直接回读。

[本轮清理结果](../tmp/r45-game-ribb-native-wire-20261029/root/cleanup-result-r0.json)：已核准清单计划非递归删除21个临时文件及16个空目录；自动审批分别拒绝该批量删除和一个明确的单文件删除，均仅返回`blocked by policy`，命令未派发。已核21个计划文件仍在且元信息与计划一致，实际删除文件0、目录0，清理未闭，不尝试绕过审批。实际产品EXE、独立侧车、GPU PNG／receipt、SaveAs副本、HTTP结果及全部失败原件均保留；不涉及旧R37拒清项、旧产物或`bin/_cache`。[临时容量记录](../tmp/r45-game-ribb-native-wire-20261029/root/tmp-budget-r1.json)形成时，本轮tmp为32515894B，低于128MiB；先按文件名排除配置再读取其余文件元信息，范围不含共享tool-cache或bin。

本轮不证明全DWORD／任意矩形像素等价、原Game配对像素、驱动内部sampler状态、正常GUI Close、device-loss或完整War3视觉1:1，也未运行全仓／FW全套及未选择的大矩阵。根据[已收M18资料](R17-EXISTING-EVIDENCE-INTAKE.md#2026-10-29-r43新交付更正限定m18已收与后继候选分域)，后继进入普通type0／3节点持久hint的完整设计；其产品实现及非单调历史仍未完成，不再向用户重复索取已交资料。
