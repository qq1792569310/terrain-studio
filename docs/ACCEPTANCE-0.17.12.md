# 0.17.12／R32 Game岸浪请求与拒绝槽限定验收

2026-10-28，R32限定门已通过：四包类型编译，最终CPU／race各14主72子／4包，以及真实产品HTTP的岸格维护、Undo／Redo、同Doc恢复、Save独立审计、同EXE新PID冷开和两张PNG。首轮真实Open发现的无RIBB派生mesh时基冲突已作窄修。本轮没有新增独立GPU测试主；真实Vulkan帧由产品完成／Present回执承证。完整War3 1.27渲染一致尚未完成，KKWE真实编辑阶段尚未启动；当前进度只见[施工计划](CONSTRUCTION-PLAN.md#当前状态)，实际验收汇总见[根回执](../tmp/r32-native-shore-20261028/root/verification-summary-r0.json)。

## 行为与实际构建来源

[R32合同](R32-NATIVE-SHORE-PLAN.md)把Game岸浪原请求X.mdl按X.mdx、X.mdl顺序查找；真实胜出正文均走二进制入口，有胜出文件后坏正文不再回退。独立确认两候选均缺失或命中已证二进制原拒时，只把对应声明槽记为NativeRejected；坏来源、取消、预算、版本资格或未支持消费者仍保原错误域。原声明数量及槽序不压缩，count=1仍先消费一次Range；抽中拒绝槽立即跳过，不构造World、模型／效果原型或Stand。旧Legacy分派、旧Quote合同、实际格式缓存、物理效果源共享与冷叶信用分别保持。

[真实Open窄修追加](R32-NATIVE-SHORE-PLAN.md#2026-10-28首轮真实open失败后的派生时基修复追加)保旧无RIBB岸浪的waterIncrement／sequenceElapsed及local／GLBS适配，只撤销派生消费者要求实例scalar global等于文档global的错误假设。相机、当前Doc／scene／simulation／sample、模型id／generation／source／ordinal、PrepareSampleKey／Sample和digest门继续保留，普通DOO原同域校验不改；含RIBB仍用已绑定的model-owned publication。本修没有把文档global塞进岸浪生产者，也不宣称一般Game GLBS原机producer已闭合；原生证据与V3兼容边界见[A时基审查](../tmp/r32-native-shore-20261028/a/shore-time-contract-review-r0.json)及[根源码复核](../tmp/r32-native-shore-20261028/root/renderer-time-repair-review-r0.json)。

规划基线为R31验收检查点376867aaf3547f03149b7055f01e08d7faa52c18；完整实现检查点为dfac2849ce2401981008c0bb61787ea012e90cf3。最终[类型／CPU／race复核](../tmp/r32-native-shore-20261028/b/final-build-test-review-r0.json)及[实际产品构建](../tmp/r32-native-shore-20261028/root/product-build-r32-product-r1/build-result.json)的真实来源是该实施提交加以下五条dirty，不能称干净dfac构建：

- docs/R32-NATIVE-SHORE-PLAN.md：真实Open失败后的修复追加。
- internal/app/shore_game_r32_test.go：SYLK字符串夹具修复。
- internal/sceneimport/shore_game_r32_test.go：SYLK字符串夹具修复。
- internal/render/pre2_derived.go：派生mesh时基等式窄修。
- 新internal/render/derived_timing_r32_test.go：直接消费者用例。

本报告及后续维护／保存提交不替代上述真实执行源。首实施检查点覆盖25路径，本次修复与维护白名单为10路径，两检查点合计28条不同路径，不把25＋10冒去重后的文件数；修复与限定验收保存状态见[根状态指针](../tmp/r32-native-shore-20261028/root/acceptance-saved-r0.json)，该指针由根串行保存后更新，冻结执行汇总与旧失败原件不随之改写。构建前后工作区状态、实际选源及依赖门保原：2111项生产实选源，测试源0，路径／大小／mtime漂移0；Kaiju为7f68f14cca44633ca5b85c2193262bd2bedddab8、libs为14ec049b64064ce7a2abd4679acbd2b5b00ba3ae，当时第三方工作区均clean。相对原产品r0，归一化冻结main源与每槽版本资源后，生产源实际仅pre2_derived.go变化，不能把新测试或维护文档冒生产差异。

[根后续来源沿用核验](../tmp/r32-native-shore-20261028/root/product-source-carry-forward-r0.json)以race-r1实际806项产品／测试输入的路径、大小与mtime核到维护保存阶段，零漂移且两个固定依赖均clean；维护文档不入该库存，没有因此重复构建或Go验证，也不能用后续HEAD冒新执行来源。

[实际EXE](../bin/0.17.12/dfac2849ce2401981008c0bb61787ea012e90cf3/r32-product-r1/terrain-studio-kaiju-v3-0.17.12.exe)为21005824B、UTC ticks 639287575012871426，CLI／PE版本0.17.12、AMD64。实际Go-work为bin/0.17.12/verification/r32-product-r1/go-work，requested与actual一致；各运行回执记录本轮项目telemetry目录及实际off。产品构建进程约20.50秒，包含编译与进程开销，不作运行性能结论。

## 类型、CPU、race与保留失败

[最终类型r1](../tmp/r32-native-shore-20261028/b/runs/r32-types-r1/summary.json)只编译mdx、render、sceneimport、app四包，未执行测试函数。[最终CPU r2](../tmp/r32-native-shore-20261028/b/runs/r32-cpu-r2/summary.json)及[最终race r1](../tmp/r32-native-shore-20261028/b/runs/r32-race-r1/summary.json)各14主72子／4包全部通过、零fail／skip、exit0；race stdout与stderr全文DATA RACE均0。B按原始终结事件复算，包内主／子分别为mdx 3／46、sceneimport 5／12、app 5／10、render 1／4。

四个新主的直接子分别为8、9、7、4，共28；其余10个直接旧主按原预算复验。新的TestR32DerivedClassicTimingContract在无需GPU的真实消费者链中核各实例local／GLBS采样、旧packet与push／upload／回调冻结、相机／来源／代次／当前帧拒绝门和普通DOO原global约束；该CPU用例不冒真实显卡验证。CPU与race测试进程分别约7.96秒、48.26秒，均含各自编译和进程开销。没有扩整仓、FW或独立GPU矩阵；真实产品Vulkan帧另见公开链回执。

[首次类型r0](../tmp/r32-native-shore-20261028/b/runs/r32-types-r0/summary.json)与[首次CPU r0](../tmp/r32-native-shore-20261028/b/runs/r32-cpu-r0/summary.json)来自干净实施检查点，来源保原。首CPU为11主66子pass、2主2子fail，责任为两份新测试把Go的%q反斜线转义误用于SYLK字符串，导致合法水贴图路径前置不成立；修复使用SYLK引号规则并保留显式前置断言，没有修改产品来迁就夹具。两测试修复后的[CPU r1](../tmp/r32-native-shore-20261028/b/runs/r32-cpu-r1/summary.json)及[首次race r0](../tmp/r32-native-shore-20261028/b/runs/r32-race-r0/summary.json)各13主68子／3包通过，是窄渲染修复之前的来源和范围，不替代最终14主结果。

原[产品r0构建](../tmp/r32-native-shore-20261028/root/product-build-r32-product-r0/build-result.json)来自dfac加两测试修复，EXE21006336B仍保原。其[首轮Open失败](../tmp/r32-native-shore-20261028/root/http-main-r0/failure.json)属于真实产品集成失败：最早错误在[原始stderr第40行](../tmp/r32-native-shore-20261028/c/http-r0/launch/r32-http-main-r0/process.stderr.log#L40)，不是stdout；第42–43行“已有未呈现作者尾部”为后继失败。失败后[公开状态](../tmp/r32-native-shore-20261028/root/http-open-failure-state-r0.json)的相机Present为true、Ready样本3的global为267ms、失败样本4的文档global为300ms。33ms按原水float路径截断可得32ms，局部299／文档300是源码可达解释，公开DTO未逐模型实采299。根据[修复授权](../tmp/r32-native-shore-20261028/root/renderer-time-repair-grant-r0.json)重建产品r1并使用全新运行槽；旧失败、原runner和旧结果没有回填通过。

## 独立输入、四态与实际岸格维护

原[R16地图](../bin/0.17.0/acceptance/r16-http-input-session-r1/r16-ribbon-http.w3x)、冻结fixture及12863B Water.slk只读。A[独立生成](../tmp/r32-native-shore-20261028/a/input-generate-r0.json)的[新图](../bin/0.17.12/acceptance/r32-http-input-r0/r32-shore-http.w3x)为138927B，保原18个正文与512B前缀，仅新增Water.slk覆盖、文本岸浪及装在.mdl中的合法MDLX二进制岸浪三正文，共23成员＝21正文＋2内部。[新fixture](../bin/0.17.12/acceptance/r32-http-input-r0/fixture.json)为4557888B；客户端新MDX候选严格缺席、Water的Has／Size／Read同一胜出来源及全部正文由[输入前审计](../tmp/r32-native-shore-20261028/a/input-audit-before-r0.json)和[输入后审计](../tmp/r32-native-shore-20261028/a/input-audit-after-r0.json)分别核验。

[A事前独立预期](../tmp/r32-native-shore-20261028/a/http-expected-r0.json)235345B、UTC ticks 639287528812924193，在产品执行前冻结，执行后保持原件。只读[A终审](../tmp/r32-native-shore-20261028/a/final-input-http-save-review-r0.json)重核cold／after／undone／redone四态各289×7B、各4096格pathing及同一组8个公开作者全文；没有从产品got或Save结果回填expected。

[主HTTP流程](../tmp/r32-native-shore-20261028/root/http-main-r1/result.json)使用PID212644／FILETIME 134376343665871345、Doc a47befbf94bf6339bb6e6d621ab65269。公开Open核8作者、真实Ready／Editable及每Doc exact Handle／Asset／ModelSourceKey后，执行plateau／size2／square的唯一Stamp，Sequence1、World=[512,768]、Shift=false，End的LastSequence1／Cancelled=false；随后Undo、Redo。Stamp实际只改变point234／251／268，即(13,13)／(13,14)／(13,15)三个完整7B点，W3E净变6字节；四个dirty块为(2,2)、(3,2)、(2,3)、(3,3)，Stamp Mask241、Undo／Redo Mask247。

| 状态 | 作者revision | 事前几何族投影 | 实际成功实例族 | 实际维护Kind／Order／Cells |
|---|---|---|---|---|
| cold | 1 | 8／0／4 | 0／0／4 | 首开维护见原result |
| after | 2 | 6／0／4 | 0／0／4 | 10／28／10 |
| undone | 3 | 8／0／4 | 0／0／4 | 1／50／12 |
| redone | 4 | 6／0／4 | 0／0／4 | 1／67／10 |

后三行具名岸浪维护均为Chunk15＝(3,3)，ActionOrdinal为3／22／22，Created=true；后继M／Scope及pathing.touched=true已实核，完整地形与pathing逐状态等于冻结预期。几何cell／mask列表是由完整raw前置独立推导的金样，公开DTO并未直接回读全部槽、格式、随机或每个内部stage；不能把expectedShoreGeometry复制字段写成现场mask／stage逐项实采。

同Doc恢复保revision4、原时钟与岸浪实例，并由Scene1转Scene2，完成回执及P1完整4096格见主result与A终审。主流程Save1写[新副本](../bin/0.17.12/acceptance/r32-http-main-r1/saved.w3x)139084B；SaveReceipt逻辑Written及[独立保存审计](../tmp/r32-native-shore-20261028/a/save-audit-r0.json)的正文ByteChanged均仅war3map.w3e、war3map.wpm。完整23成员均比较：2068B W3E仅六个预期字节变化；4112B WPM的48格由10变64，余4048格及16B头保持；其余19正文（含460B DOO和两份岸浪模型）、8作者／ItemSets／CreationID／特殊尾及512B前缀保全。内部(attributes)也有对应更新，不能冒整个归档原样。主result形成时saveAuditPending=true是时序事实，后续实际passed审计另封，不改原result。

## 同EXE冷开、两张图与保护

主实例严格Stop后，[冷开流程](../tmp/r32-native-shore-20261028/root/http-reopen-r0/result.json)使用同一实际EXE、真新PID204700／FILETIME 134376345019773702和新service session，新Doc a1c2b9b1f39c0b0eb5571516399258ba／revision1。冷图完整地形等于已审Redo，4096格为保存P1，pathing.touched=false，8作者全文保持，实际成功岸浪仍0／0／4；冷实例Save0。主流程与冷开侧车外层命令分别为[5.201754秒](../tmp/r32-native-shore-20261028/root/http-main-r1-command-r0.json)和[3.5745937秒](../tmp/r32-native-shore-20261028/root/http-reopen-r0-command-r0.json)，不是纯GPU帧时间或性能对比。

冷暖R005／R006／R008各比较32字段：R005无差；R006实际仅Asset与ModelSourceKey不同；R008实际仅ModelSourceKey不同且Asset相等。每Doc内exact Handle与其profile的Asset／SourceKey绑定均核验，SourcePath为实际输入或保存副本；不要求跨Doc键必须变化。

| 图像 | 截图完成／Present身份 | PNG | 截图后较新状态 |
|---|---|---|---|
| [暖恢复图](../bin/0.17.12/acceptance/r32-http-main-r1/recovered.png) | 主Doc，Scene2／revision4，token14／sample107 | 1280×780，566765B | LastPresented sample110，Ready sample111 |
| [新PID冷图](../bin/0.17.12/acceptance/r32-http-reopen-r0/cold.png) | 新Doc，Scene1／revision1，token20／sample22 | 1280×780，566281B | LastPresented sample23，Ready sample24 |

两张截图的Camera／Environment／Simulation revision均为2／1／1，服务返回与落盘PNG逐字节相等。根已用view_image实际[查看两图](../tmp/r32-native-shore-20261028/root/visual-review-r0.json)，完整地形、水坑、模型和测试几何可见，无整幅空白或失败覆盖。截图回执与较新Ready／LastPresented样本分开记账，不把后状态逐实例统计冒截图同样本；不同动画时刻不要求两图像素相等，也没有原Game配对截图。

[运行后保护核验](../tmp/r32-native-shore-20261028/root/post-run-protection-r0.json)确认原图／fixture／Water.slk／独立预期及本次产品和工具来源保持。失败PID210388、正式主PID212644、冷PID204700分别按[失败Stop](../tmp/r32-native-shore-20261028/c/http-r0/stop/r32-failed-main-stop-r0/summary.json)、[主Stop](../tmp/r32-native-shore-20261028/c/http-r0/stop/r32-main-stop-r1/summary.json)、[冷Stop](../tmp/r32-native-shore-20261028/c/http-r0/stop/r32-reopen-stop-r0/summary.json)核OS创建身份与service session后受控停止，identityMatched与serviceSessionVerified均true，终核已知产品PID余0。这不是正常GUI Close、宿主析构或device-loss验收。

运行后时点本轮tmp为17812793B／813文件，低于96MiB上限；bin封存资源另计，不冒Go heap或驱动显存峰值。本轮未清理或再次尝试历史清理审批，R25拒绝原件不重试、不绕过。A终审只重核输入／四态／作者／保存／帧及生命周期原件，B终审只重核已封Go原始事件与构建来源，根汇总承担本轮限定验收；三者不冒新原机执行或各自未实施的视觉／GPU验证。

## 未运行边界与后续候选

本轮未执行原War3配对像素、独立GPU新主、普通FPS比较、物理显存峰值、正常Close／device-loss、无关整仓／FW全套或单独MCP运行。普通水回调、完整Game控制器／GLBS、DOO出生、全局basename缓存、PREM、DNC／雾及其它未闭域各自保留，不由本轮局部通过宣称完整渲染一致，也不扩为全部工作共同前置。

[A下一渲染候选](../tmp/r32-native-shore-20261028/a/next-render-candidate-r0.json)为Game Stand的pow后f32、归权、乘100再f32、int32求和／累计与半开Range完整选择链；目前只有只读候选及可见差异依据，尚未授产品、工具或正式oracle施工。现有Legacy选择、成功后的构造／Stand位置与随机事务保持。项目继续先达成War3 1.27真实渲染一致，再进入KKWE真实编辑；本报告只收口R32限定模块，完整目标仍进行中。
