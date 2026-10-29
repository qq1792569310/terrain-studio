# 0.17.29 限定验收：R53 Game RIBB Alpha低字节

日期：2026-10-30。R53限定功能门通过，清理未闭，[根收口原件](../tmp/r53-game-ribb-alpha-20261030/root/closure-r0.json)保实际范围。完整War3 1.27原生视觉目标仍在进行，KKWE真实编辑未启动；当前状态只见[施工表](CONSTRUCTION-PLAN.md#当前状态)，范围见[R53计划](R53-GAME-RIBB-ALPHA-PLAN.md)。[R51失败记录](ACCEPTANCE-0.17.28.md)冻结，本轮结果不回填旧失败。

## 改动与实际来源

Game KRAL实际write保原两次f32：finite且q在signed64域内向零截断后取low8，异常哨兵消费字节0并继续发布；私有alpha函数改单值、publishProperties改void。原source有限性、其它错误门、Legacy、F／hint／插值／KRCO与时钟保持；逻辑RS source升v3，原state布局、物理FX／RuntimeSourceKey／原型及预算不拆。

第一实现为`bcb94412b1c940f9026d9c1a63634ae9985d27e1`。两份B测试及当时施工表的纠错检查点为`92bf250158a3619a33f09311d62908495619796b`，保存时明确待复验；产品逻辑未修。最终CPU-r1／race-r0／正式产品及HTTP的产品／测试源码均为92bf2501，执行时clean、前后来源保持。tmp运行器、HTTP脚本与独立侧车按各实源／回执另记，不算入该Git提交，后置维护不替代实际构建。

[正式构建](../tmp/r53-game-ribb-alpha-20261030/root/product-build-r0/build-result.json)exit0；[EXE](../bin/0.17.29/92bf250158a3619a33f09311d62908495619796b/r53-product-r0/terrain-studio-kaiju-v3-0.17.29.exe)为21270016B、UTC ticks 639289026539314814，CLI／PE均0.17.29、AMD64。

## 集中短集与首轮纠错

[固定selection](../tmp/r53-game-ribb-alpha-20261030/b/selection-r0.json)与[A唯一独立expected](../tmp/r53-game-ribb-alpha-20261030/a/expected-r0.json)事前冻结；沿[现runner](../tmp/r53-game-ribb-alpha-20261030/root/run-related-r0.ps1)执行，不扩旧整套或从got回填。

| 门 | 实际结果 |
|---|---|
| CPU | [cpu-r1](../tmp/r53-game-ribb-alpha-20261030/root/cpu-r1/summary.json)：4包7组7主8直接子／15终态通过；执行5.85081秒，编译另计。 |
| fresh race | [race-r0](../tmp/r53-game-ribb-alpha-20261030/root/race-r0/summary.json)：同集合通过，无DATA RACE；执行15.2034382秒，编译另计。 |
| 独立GPU用例 | 本轮未新增独立GPU测试；HTTP真实呈现／PNG按下节另记，不声明alpha244特定控点像素。 |

同R45实际KRAL轨的875独立见证为Game alpha244、Legacy255；白RGB经实际非空strip的snapshot与32B push分别为F4FFFFFF／FFFFFFFF，旧packet／flight保持。合法finite MaxFloat32派生qInf的两旧源现在真实ReadTick继续、alpha0接纳，原作者／暖冷／候选边界由所选现R43用例承证。旧R43／R47／R51 GPU只沿各自原输入使用，不补本轮244像素、原Game配对图或CRT进程异常副作用。

[首CPU原件](../tmp/r53-game-ribb-alpha-20261030/root/cpu-r0/summary.json)在clean bcb94412收齐6主8子／14终态通过、1新B主失败，执行5.9543667秒。[B夹具审计](../tmp/r53-game-ribb-alpha-20261030/b/cpu-r0-fixture-audit-r0.md)确认旧r43Publish在两实例循环内各增PoseSerial，导致同sample的NodePose与聚合Frame PPS不等，后续R16重封又要求严格新sample。修复仅将PoseSerial按batch增一次，并使world0／F0先真实Prepare，再Apply world1／F1取得旧packet，随后world2／875保持；source／ticks／frames／expected／目标断言及产品Reframe强门未改。92bf2501保存后再按原短集复验，没有dirty来源豁免或新复用框架。

## 公开流程、保存与冷开

HTTP复用R45已封地图／expected及根适配工具，[14文件manifest](../tmp/r53-game-ribb-alpha-20261030/root/http-frozen-manifest-r0.json)保具体tmp实源。[主HTTP](../tmp/r53-game-ribb-alpha-20261030/c/http-r0/invoke/main-r0/report/result.json)由PID228632完成作者四态Revision1→2→3→4、相应新帧、同Doc暖恢复Scene1→2和Save1。

[独立保存审计](../tmp/r53-game-ribb-alpha-20261030/a/save-audit-r0.json)实际通过：26成员、8作者、512B前缀，逻辑Written与正文ByteChanged仅W3E／WPM，内部`(attributes)`单列；不声称独立重算checksum。侧车[构建](../tmp/r53-game-ribb-alpha-20261030/root/save-audit-build-r0/summary.json)为bcb94412及本轮六份tmp源；后续仅测试／表纠错，未重编工具，[实际audit-command](../tmp/r53-game-ribb-alpha-20261030/root/save-audit-build-r0/audit-command.json)保运行依据，不把编译当审计。

[同EXE冷开](../tmp/r53-game-ribb-alpha-20261030/c/http-r0/invoke/reopen-r0/report/result.json)为新PID239516，完成Save0／newPIDColdCount1。根已查看[主恢复图](../bin/0.17.29/acceptance/r53-main-r0/recovered.png)与[冷开图](../bin/0.17.29/acceptance/r53-reopen-r0/cold.png)，不冒逐像素原机配对或HTTP逐值alpha读回。[主停止](../tmp/r53-game-ribb-alpha-20261030/c/http-r0/stop/main-r0/summary.json)和[冷停止](../tmp/r53-game-ribb-alpha-20261030/c/http-r0/stop/reopen-r0/summary.json)均identityMatched／serviceSessionVerified=true、controlled_stop；不是正常GUI Close。

## 环境、清理与边界

工具显式继承本轮telemetry／off、tmp/tool-cache、TMP／TEMP及.29新verification槽；[根实际环境](../tmp/r53-game-ribb-alpha-20261030/root/environment-r0/result.json)和各静态／集中回执按其所录范围使用，不外推每个构建子进程都逐项回读。A的gopls仅继承根environment与自有GOTMPDIR，未设／记录GOPLSCACHE或XDG_CACHE_HOME，其filecache位置未核；A的go-env仅证明所录Go cache／telemetry／work，B／C按各自原件使用。

[本轮清理回执](../tmp/r53-game-ribb-alpha-20261030/root/cleanup-result-r0.json)为attempted=false、未派发、删除0、cleanupComplete=false。此前R51同类删除在CreateProcess前被policy拒绝，本轮未重复尝试，不能写成本轮再次被拒；本轮12个test.exe及1个构建中间EXE共363612832B留存，旧拒清目标未触碰／绕过。[tmp快照](../tmp/r53-game-ribb-alpha-20261030/root/tmp-budget-r0.json)形成时11334629B／128MiB，共享cache除外、非实时。

未运行全仓／FW全套或无关旧矩阵；未证明完整CRT／FP环境、原机配对像素、KRCO完整setter精度、正常Close／device-loss或完整War3视觉。R51缺失的现场失败实例／frame／q不由本轮875离线见证补造；总目标继续，KKWE未启动。
