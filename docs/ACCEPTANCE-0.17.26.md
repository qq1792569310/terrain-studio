# 0.17.26 限定验收：R47 KRCO local F0 hint

日期：2026-10-30。R47限定功能验收通过，清理未闭；完整War3 1.27原生视觉目标继续，KKWE真实编辑未启动。当前状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)，合同见[R47计划](R47-KRCO-LOCAL-HINT-PLAN.md)，[根收口原件](../tmp/r47-game-ribb-color-20261030/root/closure-r0.json)保实际范围。

## 改动与实际来源

仅ScalarGame的compiled local KRCO在F0、有效非空窗口时，先将原slot4 hint设为window.First，再走原ribbonSample／packer；F1、global、Legacy、值叶／ratio及RGB／旧alpha副作用不改。RS逻辑source用v2，state／catalog／draw的`ribb-scalars/1`与物理定义／RuntimeSourceKey／原型保持；无新API、字段或clock。现QuoteScalarWork只增加实际compiled local KRCO的`128*Ec+8*Kc`，沿原wallet。

计划＋完整实现检查点及CPU／race／GPU／正式产品／HTTP所用产品与测试源码均为`8e0cd20c690067bed7db632c282097c1d2f58ddb`，执行时clean、前后保持，无验收期产品修复。临时运行器和侧车按各自tmp源码／回执单独记来源，不算入该提交。

[产品构建](../tmp/r47-game-ribb-color-20261030/root/product-build-r0/build-result.json)exit0；[EXE](../bin/0.17.26/8e0cd20c690067bed7db632c282097c1d2f58ddb/r47-product-r0/terrain-studio-kaiju-v3-0.17.26.exe)为21267456B、UTC ticks 639288945684239374，CLI／PE均0.17.26、AMD64。主包／对象及requested／actual go-work在本版新verification槽；后置维护提交不替代实际构建来源。

## 集中验证

[固定选择](../tmp/r47-game-ribb-color-20261030/b/selection-r0.json)及[GPU独立预期](../tmp/r47-game-ribb-color-20261030/b/gpu-expected-r0.json)事前冻结，不从got回填；仅相关短集，不外推未选测试。

| 门 | 实际结果 |
|---|---|
| CPU | [cpu-r0](../tmp/r47-game-ribb-color-20261030/root/cpu-r0/summary.json)：3组4主6直接子、10终态全通过，coverageErrors为空；执行3.0556641秒，编译另计。 |
| fresh race | [race-r0](../tmp/r47-game-ribb-color-20261030/root/race-r0/summary.json)：同集合全通过，无DATA RACE；执行7.808576秒，编译另计。 |
| 唯一GPU | [gpu-r0](../tmp/r47-game-ribb-color-20261030/root/gpu-r0/summary.json)：1主通过，50控点、1scene／1copy／2strips；执行2.9380419秒，编译另计。 |

mode0源帧`[0,128,32,160]`与alpha80提供不依赖setter精度歧义的见证：真seek150 F0、150 F1形成非空strip，再真seek50 F0，Game重设到First后末ARGB为`800000FF`，旧／Legacy沿原hint为`8000FF00`。定向CPU覆盖非目标分支、Abort／clone／warm／reframe与local绑定报价，真实消费者核emitter及32B push；[GPU receipt](../bin/0.17.26/verification/r47-gpu-r0/ribb-color-hint-receipt.json)与[PNG](../bin/0.17.26/verification/r47-gpu-r0/ribb-color-hint.png)均由根查看。50点只证该有限场景，NativePixelGold=false。

## 公开接线、保存与冷开

六份HTTP脚本及工具输入按[14文件冻结清单](../tmp/r47-game-ribb-color-20261030/root/http-frozen-manifest-r0.json)记录具体tmp实源，复用R45已封地图／expected，未改原输入或gold。[主HTTP](../tmp/r47-game-ribb-color-20261030/c/http-r0/invoke/main-r0/report/result.json)以PID221316完成四态作者Revision1→2→3→4、同Doc暖恢复Scene1→2及对应完成／呈现新帧，主Save1。

[独立保存审计](../tmp/r47-game-ribb-color-20261030/a/save-audit-r0.json)通过：26成员、8作者、512B前缀；逻辑Written与正文ByteChanged均仅W3E／WPM，内部`(attributes)`变化单列。最终作者／地形／P1、特殊尾及原包保护按事前预期核验；未独立重算已写成员checksum。侧车[构建来源](../tmp/r47-game-ribb-color-20261030/root/save-audit-build-r0/summary.json)与[实际命令](../tmp/r47-game-ribb-color-20261030/root/save-audit-build-r0/audit-command.json)另记，不以工具编译代替审计。

[同EXE冷开](../tmp/r47-game-ribb-color-20261030/c/http-r0/invoke/reopen-r0/report/result.json)为新PID238240，核保存副本最终作者／资源与新帧，Save0、newPIDColdCount1。根已查看[主恢复图](../bin/0.17.26/acceptance/r47-main-r0/recovered.png)及[冷开图](../bin/0.17.26/acceptance/r47-reopen-r0/cold.png)。[主停止](../tmp/r47-game-ribb-color-20261030/c/http-r0/stop/main-r0/summary.json)与[冷停止](../tmp/r47-game-ribb-color-20261030/c/http-r0/stop/reopen-r0/summary.json)均为核PID／创建时间／镜像和服务session后的controlled_stop，identityMatched／serviceSessionVerified为true，不是正常GUI Close验收。

HTTP旧fixture只证明本轮产品策略／作者／恢复／保存冷开接线，不证明非单调KRCO确值；确定性颜色与真实push／有限像素由上述CPU／GPU另证，截图不冒原机逐像素配对。

## 环境、清理与未验边界

工具显式继承本轮项目tmp telemetry／off、tmp/tool-cache、TMP／TEMP及0.17.26新verification槽，实际go-env按各回执所录范围使用；不外推为产品构建每个子进程都逐项回读telemetry。

[R47清理回执](../tmp/r47-game-ribb-color-20261030/root/cleanup-result-r0.json)记录本轮未尝试删除、命令未派发、删除0，7个测试二进制共208816311B及构建work目录保留，清理未闭。此前被自动审批`blocked by policy`拒绝的是[R46同类删除](../tmp/r46-node-hint-20261030/root/cleanup-result-r0.json)；R47没有再次尝试，不写成本轮删除又被拒。旧R46／R45／R37项、产品、侧车、图像／receipt、SaveAs及HTTP原件保持。[tmp快照r1](../tmp/r47-game-ribb-color-20261030/root/tmp-budget-r1.json)形成时10947210B／128MiB；r1只更正r0的上限字段并保原快照事实，非重新遍历或实时容量。

本轮不证明完整KRCO四mode算术或`0x6F19C140`RGB／旧alpha实际精度；唯一167B指令需求继续保[既有R17台账](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-30-r47续记krco选择修复与19c140单叶精度边界)，不重索已交反编译／306。未运行全仓／FW全套或无关旧矩阵，也未证明原Game像素、其它factory／效果、正常Close／device-loss或完整原生视觉一致。
