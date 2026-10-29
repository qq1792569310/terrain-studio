# 0.17.25 限定验收：R46 Game普通节点持久hint

日期：2026-10-30。R46限定功能验收通过，临时构建产物清理未闭；完整War3 1.27视觉一致目标继续，KKWE真实编辑尚未启动。当前状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)，合同见[R46计划](R46-GAME-NODE-HINT-PLAN.md)。本报告不预填随后验收维护提交。

## 范围与实际来源

GameArithmetic视图中有证BONE／HELP节点采用两bank、各T／R／S三个left的持久历史；保源序，local F0从窗口首、F1沿旧left，global保自身历史。一次逻辑pose生成共同冻结矩阵供Classic／PRE2／Ribbon消费，缓存命中不替换下一历史。普通无Ribbon复用现目录，带Ribbon沿原candidate，派生沿真实schedule；retry／暖恢复保hint与最后真实pose，pose=false允许只重封较新事件头。三left限本批编译可达域，不扩CLID、其它节点或Legacy语义。

Node1完整定义与逻辑source用v3，PRE2／Ribbon物理定义、RuntimeSourceKey、原型和CRT不拆。ModelAsset.NodePose只借现Definition正文，不增加第四编译／owner；节点预算计新state／result／body与数组，借用DocID字符串由原身份根计一次。运行hint不写地图，新进程按作者／资源冷建。

计划＋完整实现检查点为`d160b605e7e3ffb475c6a89b098127ea429f9749`；CPU／race／GPU、正式产品及HTTP所用产品／测试源码均为该提交，执行时工作区clean、来源前后保持。独立侧车与运行器另按具体tmp源码及各自回执记来源，不将未跟踪工具归入该提交。实际[产品构建回执](../tmp/r46-node-hint-20261030/root/product-build-r0/build-result.json)为exit0；[EXE](../bin/0.17.25/d160b605e7e3ffb475c6a89b098127ea429f9749/r46-product-r0/terrain-studio-kaiju-v3-0.17.25.exe)为21267456B、UTC ticks 639288923862124053，CLI／PE为0.17.25、AMD64。主包、对象及requested／actual go-work在本版新verification槽；后置维护提交不能替代该构建来源。

## 集中CPU、race与有限GPU

[固定选择](../tmp/r46-node-hint-20261030/b/selection-r0.json)及[GPU独立预期](../tmp/r46-node-hint-20261030/b/gpu-expected-r0.json)在执行前冻结，不从got回填。CPU／race仅选四包直接短集，不外推未选集合。

| 集中门 | 实际结果 |
|---|---|
| CPU | [cpu-r1](../tmp/r46-node-hint-20261030/root/cpu-r1/summary.json)：10组19主32直接子全通过，51个终态、coverageErrors为空；执行7.242695秒，编译另计。是一次有效完整短集，无产品或测试修复后复验。 |
| fresh race | [race-r0](../tmp/r46-node-hint-20261030/root/race-r0/summary.json)：同10组19主32子全通过，无DATA RACE；执行18.4927198秒，编译另计。 |
| 唯一GPU | [gpu-r0](../tmp/r46-node-hint-20261030/root/gpu-r0/summary.json)：1主、exit0，双实例实际GEOS／PRE2／RIBB，162控点、1scene／1copy；执行2.7178229秒，编译另计。 |

确定性轨迹使用SEQ `[0,200]`、KGTR源序`(0,0),(128,128),(32,64),(160,64)`：同实例F0 seek64为x64，F1自然到150仍x64而left推进到2，再loop到50保x64；另一实例同帧F0 seek50为x50。定向CPU另覆盖T／R／S、两bank、clone／暖态、预算／失败、普通四消费者、重送和真实Schedule中pose=false／true并存。相同可见正文可以复用，未来历史仍各自保留。

[GPU receipt](../bin/0.17.25/verification/r46-gpu-r0/node-hint-receipt.json)记录两个实际GEOS组、两个PRE2与两个Ribbon模型及真实顶点／索引；最终捕获包`ReusedSnapshots=2`、`SamplerCalls=0`。根已查看[GPU PNG](../bin/0.17.25/verification/r46-gpu-r0/node-hint.png)。这是指定样本的有限消费，NativePixelGold=false，不是原Game配对像素。

## 公开作者、新帧、保存与冷开

本轮复用R45已封合法输入地图／expected及独立审计母本，没有新造MPQ输入；实际依赖见[冻结清单](../tmp/r46-node-hint-20261030/root/http-frozen-manifest-r0.json)。[主HTTP](../tmp/r46-node-hint-20261030/c/http-r0/invoke/main-r0/report/result.json)以PID237628完成打开、真实播放控制、Stamp／Undo／Redo四态与同Doc暖恢复，作者版本1→2→3→4，恢复保版本4、Scene1→2；各态核完整289×7B、作者与M／Scope／P1，并等待对应身份的完成／呈现新帧。主Save1；结果形成时的saveAuditPending不替代后续审计。

[独立保存审计](../tmp/r46-node-hint-20261030/a/save-audit-r1.json)通过：26成员、8作者、512B前缀；逻辑Written与正文ByteChanged均仅`war3map.w3e`／`war3map.wpm`，内部`(attributes)`变化单列。最终作者／地形／P1与事前预期一致，特殊尾、未写模型成员及原包保护通过。attributes只核布局与未写原字段，不声称独立重算已写成员checksum。

[冷开HTTP](../tmp/r46-node-hint-20261030/c/http-r0/invoke/reopen-r0/report/result.json)使用同EXE的新PID141544，打开Save副本、核最终作者／资源及新帧，Save0；不重演主历史。根已查看[主恢复PNG](../bin/0.17.25/acceptance/r46-main-r0/recovered.png)和[冷开PNG](../bin/0.17.25/acceptance/r46-reopen-r0/cold.png)。HTTP不回读逐节点矩阵，也不保证精确86／100ms；公开接线与新帧不冒确定性逐值或原机像素证明。

[主停止](../tmp/r46-node-hint-20261030/c/http-r0/stop/main-r0/summary.json)与[冷停止](../tmp/r46-node-hint-20261030/c/http-r0/stop/reopen-r0/summary.json)均核PID／创建时间／镜像及服务session后受控停止，identityMatched、serviceSessionVerified为true；不是正常GUI Close／宿主析构验收。

## 失败原件、环境与清理

首CPU入口的dot-source覆盖请求参数，mode退为development、runName为空，环境／来源门在编译及测试前拒绝覆盖既有verification目录；[原件](../tmp/r46-node-hint-20261030/b/runs/summary.json)的commands／runs为空、actualTestsExecuted=false。根仅在[实际入口r1](../tmp/r46-node-hint-20261030/root/run-related-r1.ps1)保存并恢复请求参数，selection／gold和产品未改，随后执行上述完整短集。

首[审计失败](../tmp/r46-node-hint-20261030/root/save-audit-failure-r0.json)来自复用侧车的Save副本目录仍限定0.17.24，在正文比较前拒绝合法0.17.25路径。原r0工具／源码保留；[r1构建](../tmp/r46-node-hint-20261030/root/save-audit-build-r1/summary.json)只修副本归属门为0.17.25，R45母本、产品、保存副本及独立expected不改，随后audit-save通过。工具失败不记成产品失败。

本轮显式继承项目tmp内telemetry／off、`tmp/tool-cache`、本轮TMP／TEMP及0.17.25新verification槽，实际go-env范围按各回执记录；未将环境继承外推为产品构建每个子进程都逐项回读telemetry。owner静态结果限编译／类型检查；C首gopls的remote参数错误保[失败原件](../tmp/r46-node-hint-20261030/c/test-types-r0/result.json)，未到诊断，后续本地类型诊断保[r1](../tmp/r46-node-hint-20261030/c/test-types-r1/result.json)。静态结果不代替上述功能门。

[清理回执](../tmp/r46-node-hint-20261030/root/cleanup-result-r0.json)为自动审批`blocked by policy`，命令未派发，删除文件／目录均0。计划中的9个测试二进制共276431237B及本轮正式构建work目录保留，清理未闭，不重试绕过；产品、侧车、PNG／receipt、SaveAs、HTTP和失败原件受保护，R45／R37旧拒清项不碰。[tmp容量快照](../tmp/r46-node-hint-20261030/root/tmp-budget-r0.json)形成时为11962614B／256MiB，不含共享cache，非实时容量。

本轮未运行全仓／FW全套或无关旧矩阵，不证明任意节点／低层控制状态、全部factory／效果、原机配对像素、物理Go heap／driver峰值、正常Close／device-loss或完整War3视觉1:1。下一步审定另一项有直接证据的原生渲染差异；不将本次限定验收表述成完整目标完成。
