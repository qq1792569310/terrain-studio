# 0.17.34 限定验收：R60 PRE2阶段时长倒数

日期：2026-10-30。R60限定功能门通过，清理未闭，实际范围见[根收口回执](../tmp/r60-native-pre2-stage-compile-20261030/root/closure-r0.json)。合同见[R60计划](R60-NATIVE-PRE2-DURATION-PLAN.md)，即时阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。完整War3 1.27视觉目标继续，KKWE真实编辑未启动；旧报告／gold／expected保持。

## 改动与实际来源

完整1A1340的duration先将end−start落f32，再以该值求倒数并落f32；两段仅word9变化。移除Sign()==0强制+Inf，保合法−0、零段及极小段的内部IEEE。cut／start／end、其余构造、R59采样、R56步次、R58绘制及原API／时钟／缓存／预算保持。RGB异常转换低byte类别另留，整数宽度本身非阻塞，不冒完整84B构造已闭。

基线为`76011d491872a05c4d2a2f40521ce2df55f5027d`；CPU／race／GPU测试及正式产品实际来源均为`ba492dacae166d23efabe06bd2eab18cc8a27637`，执行clean、来源前后保持，HTTP运行该产品。tmp运行器、HTTP／审计临时源按各实源回执另记，不冒成Git源码；后置维护不替代实际构建。

[正式构建](../tmp/r60-native-pre2-stage-compile-20261030/root/product-build-r0/build-result.json)ready；[EXE](../bin/0.17.34/ba492dacae166d23efabe06bd2eab18cc8a27637/r60-product-r0/terrain-studio-kaiju-v3-0.17.34.exe)为21262848B、UTC ticks639289116655612652，CLI／PE均0.17.34、AMD64。

## 集中短集与独立GPU

沿[集中入口](../tmp/r60-native-pre2-stage-compile-20261030/root/run-related-r0.ps1)和[固定selection](../tmp/r60-native-pre2-stage-compile-20261030/root/selection-r0.json)执行。CPU以事前字面核两段完整21word及真实消费，GPU用唯一[独立表](../tmp/r60-native-pre2-stage-compile-20261030/a/gpu-expected-r0.json)，依据[根事前数学](../tmp/r60-native-pre2-stage-compile-20261030/root/duration-math-review-r0.json)，未从got回填。

| 门 | 实际结果 |
|---|---|
| CPU | [cpu-r0](../tmp/r60-native-pre2-stage-compile-20261030/root/cpu-r0/summary.json)：2包2组6主5直接子／11终态全过，执行2.0415467秒。 |
| fresh race | [race-r0](../tmp/r60-native-pre2-stage-compile-20261030/root/race-r0/summary.json)：同11终态全过，执行4.331058秒。 |
| 独立GPU | [gpu-r0](../tmp/r60-native-pre2-stage-compile-20261030/root/gpu-r0/summary.json)：1主、1scene／1copy、18／18控点通过，执行2.9618851秒；根已查看[图像](../bin/0.17.34/verification/r60-gpu-r0/pre2-duration.png)。 |

所有功能门首轮通过，无修后重跑；编译另计，时间不相加为原机收益。life1／tiny middle使Stage1 inverse为3f800001，Age.5 ratio为3f000000，repeat200落cell0。CPU真实Head／slot0先冻结Age0旧packet，再到Age.5／Stage1／StepSerial2，核scale8、完整UV／颜色／WORD／绑定及旧flight；CPU完成为模拟票据。

GPU恒scale4源走正差出生，实际Age.5／Stage1／slot0／StepSerial1，不能与CPU StepSerial2混填。九红点区别旧cell2绿行，九黑点仅背景；实际同token完成见[receipt](../bin/0.17.34/verification/r60-gpu-r0/pre2-duration-receipt.json)。输入原始粒子位型只核同token packet正文，不暗示回执有额外字段或GPU全量顶点读回。该GPU不承全部构造类别或原机配对像素。

## 公开流程、保存与冷开

[实际manifest](../tmp/r60-native-pre2-stage-compile-20261030/root/http-frozen-manifest-r0.json)记录工具及输入来源；复用R59／R45十二临时源及原冻结地图／expected，只适配版本／轮次，无新MPQ。[主HTTP](../tmp/r60-native-pre2-stage-compile-20261030/c/http-r0/invoke/main-r0/report/result.json)completed=true，PID244124完成13个事件、作者Revision1→2→3→4及相应呈现2／3／4；同Doc `7120aecb88fde8cb0fa1d74279526238`暖恢复Scene1→2、PNG及Save1完成。旧HTTP输入承公开接线／持久化，不冒其逐值读回本轮倒数及atlas目标。

[独立保存审计](../tmp/r60-native-pre2-stage-compile-20261030/a/save-audit-r0.json)通过：26成员、8普通作者、512B前缀；逻辑Written与正文ByteChanged仅W3E／WPM，`(attributes)`元数据单列，未独立重算checksum。

[同EXE冷开](../tmp/r60-native-pre2-stage-compile-20261030/c/http-r0/invoke/reopen-r0/report/result.json)由新PID202312完成，newPIDColdCount1／Save0。根已查看[主恢复图](../bin/0.17.34/acceptance/r60-main-r0/recovered.png)与[冷开图](../bin/0.17.34/acceptance/r60-reopen-r0/cold.png)。[主停止](../tmp/r60-native-pre2-stage-compile-20261030/c/http-r0/stop/main-r0/summary.json)与[冷停止](../tmp/r60-native-pre2-stage-compile-20261030/c/http-r0/stop/reopen-r0/summary.json)均identityMatched／serviceSessionVerified=true、controlled_stop，不是GUI正常Close／device-loss。

## 静态、环境、清理与边界

A格式／mdx生产build／新测试单次gopls均0；B格式／两新测试单次gopls／版本PS解析均0，原日志先留。C仅Version字面量及五文档[source-review](../tmp/r60-native-pre2-stage-compile-20261030/c/source-review-r0.json)，无Go，实际产品构建覆盖。GPU表首次字段自检在创建文件前退出，修完整字段上下文后独立生成；未用got，不计产品或GPU功能失败。

工具显式继承本轮telemetry／off与.34新verification槽；[根实际环境](../tmp/r60-native-pre2-stage-compile-20261030/root/environment-r0/result.json)记录TMP／TEMP目录先于Go准备。环境只按各回执所录范围使用，不外推逐子进程或gopls filecache全观测。

[清理回执](../tmp/r60-native-pre2-stage-compile-20261030/root/cleanup-scope-r0.json)为unattempted、删除0、清理未闭。沿R51同类递归删除曾在CreateProcess前被自动审批以blocked by policy拒绝的限制，本轮未重试／绕过、无新增拒绝；6个测试／构建中间二进制候选共176492977B保留，审计工具另保留。[tmp快照](../tmp/r60-native-pre2-stage-compile-20261030/root/tmp-budget-r0.json)形成时10643581B／350文件／128MiB，共享cache除外、非实时。

未运行无关全仓／FW矩阵；未证明完整84B构造、原FP／FTZ／DAZ／NaN payload、原机配对像素或完整War3视觉。RGB及R52／R54／环境灯桥原边界保持；R61 Tail仍仅只读候选审定，未授产品、无功能结果。完整目标继续，KKWE未启动。
