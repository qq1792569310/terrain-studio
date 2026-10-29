# 0.17.32 限定验收：R58 PRE2绘制48B变换

日期：2026-10-30。R58限定功能门通过，清理未闭，实际范围见[根收口回执](../tmp/r58-native-pre2-draw-20261030/root/closure-r0.json)。完整War3 1.27视觉目标仍在进行，KKWE真实编辑未启动；即时阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)，合同见[R58计划](R58-NATIVE-PRE2-DRAW-PLAN.md)。旧报告／gold保持。

## 改动与实际来源

三个现有PRE2绘制export按已交1AA2B0／1AA530／1AA660恢复逐乘逐加f32；View／NodeWorld实参、point／direction各轴加序及方向w0的0×translation保原。私有4BA、出生／节点发布／ShoreWorld、GEOS、普通±1有限角点及其余数学不扩，无新策略域、时钟、字段或身份版本。1AA530早已R17／R39入账，此前缺证判断已撤回，本轮无新请求。

基线为`b7056e2b7d3bc9f2fd170ac171c60e21359c7665`；CPU／race／GPU测试及正式产品来源均为`e1e7eb68e7c4d72aada3c6deacf0f2329a784fdf`，集中执行clean、来源前后保持，HTTP运行该产品。tmp运行器、HTTP／审计临时源按各实源回执另记，不冒成Git源码；后置维护不替代实际构建。

[正式构建](../tmp/r58-native-pre2-draw-20261030/root/product-build-r0/build-result.json)ready；[EXE](../bin/0.17.32/e1e7eb68e7c4d72aada3c6deacf0f2329a784fdf/r58-product-r0/terrain-studio-kaiju-v3-0.17.32.exe)为21265408B、UTC ticks639289094426285891，CLI／PE均0.17.32、AMD64。

## 集中短集与独立GPU

沿[集中入口](../tmp/r58-native-pre2-draw-20261030/root/run-related-r0.ps1)及[固定selection](../tmp/r58-native-pre2-draw-20261030/root/selection-r0.json)执行。CPU期望为事前字面值，GPU使用唯一[独立表](../tmp/r58-native-pre2-draw-20261030/a/gpu-expected-r0.json)及[根事前几何复算](../tmp/r58-native-pre2-draw-20261030/root/gpu-geometry-review-r0.json)，未从got回填。

| 门 | 实际结果 |
|---|---|
| CPU | [cpu-r0](../tmp/r58-native-pre2-draw-20261030/root/cpu-r0/summary.json)：2包2组6主5直接子／11终态全过，执行2.1728935秒。 |
| fresh race | [race-r0](../tmp/r58-native-pre2-draw-20261030/root/race-r0/summary.json)：同11终态全过，执行4.444608秒。 |
| 独立GPU | [gpu-r0](../tmp/r58-native-pre2-draw-20261030/root/gpu-r0/summary.json)：1主、1scene／1copy、18／18控点通过，执行3.0142721秒；根已查看[图像](../bin/0.17.32/verification/r58-gpu-r0/pre2-draw.png)。 |

全部首轮通过，无修后重跑；编译另计，时间不相加为原机收益。CPU核三个原叶的有限消去／IEEE类别、真实出生至完整quad／UV／WORD／packet及相机变化后的旧flight；其完成票据为模拟完成。GPU以P0 ModelSpace源隔离compose差异，目标中心(0,−2,−90)，九红点与九黑点在旧结果下相反，实际同token完成另记于[receipt](../bin/0.17.32/verification/r58-gpu-r0/pre2-draw-receipt.json)。真实输入的原始粒子位型仅用于核对同token packet正文，不冒GPU全量顶点读回；极小非零point位型只由CPU承证，方向IEEE不冻结原机NaN payload。这是本轮独立几何控点，不是原机配对像素或旧R55点。

## 公开流程、保存与冷开

[实际manifest](../tmp/r58-native-pre2-draw-20261030/root/http-frozen-manifest-r0.json)保本轮工具实源；沿R56／R45六份HTTP与六份审计临时源适配版本／轮次，原冻结地图／expected不变，无新MPQ。[主HTTP](../tmp/r58-native-pre2-draw-20261030/c/http-r0/invoke/main-r0/report/result.json)completed=true，PID198140完成13个事件，作者Revision1→2→3→4及相应呈现2／3／4；同Doc `e01f2f29d61138b43ef90c1fe160c4ae`暖恢复Scene1→2，PNG及Save1完成。旧HTTP输入承公开接线／持久化，不冒其已逐值读回本轮目标矩阵。

[独立保存审计](../tmp/r58-native-pre2-draw-20261030/a/save-audit-r0.json)通过：26成员、8普通作者、512B前缀，作者／地形／路径匹配；逻辑Written与正文ByteChanged仅W3E／WPM，`(attributes)`元数据单列，未独立重算checksum。

[同EXE冷开](../tmp/r58-native-pre2-draw-20261030/c/http-r0/invoke/reopen-r0/report/result.json)由新PID216596完成，newPIDColdCount1／Save0。根已查看[主恢复图](../bin/0.17.32/acceptance/r58-main-r0/recovered.png)与[冷开图](../bin/0.17.32/acceptance/r58-reopen-r0/cold.png)。[主停止](../tmp/r58-native-pre2-draw-20261030/c/http-r0/stop/main-r0/summary.json)与[冷停止](../tmp/r58-native-pre2-draw-20261030/c/http-r0/stop/reopen-r0/summary.json)均identityMatched／serviceSessionVerified=true、controlled_stop，不是GUI正常Close／device-loss。

## 静态、环境、清理与边界

A生产build及两个受改测试gopls通过；B单次gopls先于两处局部夹具修正，最终测试源码由本轮集中CPU／GPU编译覆盖，不把早先静态外推到最终每字节。C仅Version字面量／文档[source-review](../tmp/r58-native-pre2-draw-20261030/c/source-review-r0.json)，没有Go自检，实际产品构建覆盖。[根实际环境](../tmp/r58-native-pre2-draw-20261030/root/environment-r0/result.json)记录本轮telemetry／off、共享cache与.32新verification槽；各工具只按回执所录观测使用，不冒逐子进程或gopls filecache全验证。

[清理范围回执](../tmp/r58-native-pre2-draw-20261030/root/cleanup-scope-r0.json)为unattempted、删除0、清理未闭。R51同类递归删除曾在CreateProcess前被自动审批以blocked by policy拒绝，本轮未重试／绕过，无新增拒绝；6个测试／构建中间二进制候选共175808521B保留，审计工具另保留。[tmp快照](../tmp/r58-native-pre2-draw-20261030/root/tmp-budget-r0.json)形成时10631002B／360文件／128MiB，共享cache除外、非实时。

未运行无关全仓／FW矩阵；未证明完整出生上游、原FP／FTZ／DAZ／NaN payload、原机配对像素或完整War3视觉。R52／R54、环境／灯桥及其它原账边界保持，后继候选不由本轮结果预授产品；完整目标继续，KKWE未启动。
