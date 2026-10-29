# 0.17.33 限定验收：R59 PRE2完整阶段采样

日期：2026-10-30。R59限定功能门通过，清理未闭，实际范围见[根收口回执](../tmp/r59-native-pre2-stage-20261030/root/closure-r0.json)。完整War3 1.27视觉目标仍在进行，KKWE真实编辑未启动；即时阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)，合同见[R59计划](R59-NATIVE-PRE2-STAGE-PLAN.md)。旧报告／gold／expected保持。

## 改动与实际来源

完整1A1040采样的ratio、ARGB四byte、scale及repeat两分支按原逐f32落点；signed DWORD先转f32，_CIfmod前乘积及返回均先落f32。保外部Age finite门，内部IEEE沿同一算法，不新拒绝或规范化NaN。duration／RGB构造两项另留，不冒完整84B构造已闭；原ABI、字段、时钟、缓存、renderer／shader及预算保持。

基线为`3b96841a87198174c04917724243edf2d525b924`；CPU／race／GPU测试及正式产品实际来源均为`317f14744747238a591784f326bd532d8fa4650e`，执行clean、来源前后保持，HTTP运行该产品。tmp运行器、HTTP／审计临时源按各实源回执另记，不冒成Git源码；后置维护不替代实际构建。

[正式构建](../tmp/r59-native-pre2-stage-20261030/root/product-build-r0/build-result.json)ready；[EXE](../bin/0.17.33/317f14744747238a591784f326bd532d8fa4650e/r59-product-r0/terrain-studio-kaiju-v3-0.17.33.exe)为21262848B、UTC ticks639289106968953627，CLI／PE均0.17.33、AMD64。

## 集中短集与独立GPU

沿[集中入口](../tmp/r59-native-pre2-stage-20261030/root/run-related-r0.ps1)及[固定selection](../tmp/r59-native-pre2-stage-20261030/root/selection-r0.json)执行。CPU使用事前字面预期，GPU使用唯一[独立表](../tmp/r59-native-pre2-stage-20261030/a/gpu-expected-r0.json)及[根事前算术／几何复核](../tmp/r59-native-pre2-stage-20261030/root/scalar-geometry-review-r0.json)，未从got回填。

| 门 | 实际结果 |
|---|---|
| CPU | [cpu-r0](../tmp/r59-native-pre2-stage-20261030/root/cpu-r0/summary.json)：2包2组6主5直接子／11终态全过，执行2.0353294秒。 |
| fresh race | [race-r0](../tmp/r59-native-pre2-stage-20261030/root/race-r0/summary.json)：同11终态全过，执行4.13299秒。 |
| 独立GPU | [gpu-r0](../tmp/r59-native-pre2-stage-20261030/root/gpu-r0/summary.json)：1主、1scene／1copy、18／18控点通过，执行3.3829789秒；根已查看[图像](../bin/0.17.33/verification/r59-gpu-r0/pre2-stage.png)。 |

各功能门首轮通过，无修后重跑；编译另计，时间不相加为原机收益。CPU承完整采样叶及真实Both源Age0／1至完整quad／UV／颜色／WORD／packet，Age1目标ratio3eddbb7e、scale418eddbf、ARGBffc8ffff；旧flight完成为模拟票据，零速Tail不冒可见宽度。GPU另用Head恒白／scale4源，九红点区别旧UV绿行，九黑点仅作背景，不能把18点都称差异点；实际同token完成另记于[receipt](../bin/0.17.33/verification/r59-gpu-r0/pre2-stage-receipt.json)。输入原始粒子位型核同token packet正文，不冒回执有额外字段或GPU全量顶点读回。该GPU不承全部ARGB／scale类别像素或原机配对图。

## 公开流程、保存与冷开

[实际manifest](../tmp/r59-native-pre2-stage-20261030/root/http-frozen-manifest-r0.json)保14件来源事实；复用R58／R45十二临时源及原冻结地图／expected，只适配版本／轮次，无新MPQ。[主HTTP](../tmp/r59-native-pre2-stage-20261030/c/http-r0/invoke/main-r0/report/result.json)completed=true，PID242552完成13个事件、作者Revision1→2→3→4及相应呈现2／3／4；同Doc `b9f3957209eeb979ecd795ac1025b40c`暖恢复Scene1→2、PNG及Save1完成。旧HTTP输入承公开接线／持久化，不冒其逐值读回本轮目标采样。

[独立保存审计](../tmp/r59-native-pre2-stage-20261030/a/save-audit-r0.json)通过：26成员、8普通作者、512B前缀，作者／地形／路径匹配；逻辑Written与正文ByteChanged仅W3E／WPM，`(attributes)`元数据单列，未独立重算checksum。

[同EXE冷开](../tmp/r59-native-pre2-stage-20261030/c/http-r0/invoke/reopen-r0/report/result.json)由新PID244132完成，newPIDColdCount1／Save0。根已查看[主恢复图](../bin/0.17.33/acceptance/r59-main-r0/recovered.png)与[冷开图](../bin/0.17.33/acceptance/r59-reopen-r0/cold.png)。[主停止](../tmp/r59-native-pre2-stage-20261030/c/http-r0/stop/main-r0/summary.json)与[冷停止](../tmp/r59-native-pre2-stage-20261030/c/http-r0/stop/reopen-r0/summary.json)均identityMatched／serviceSessionVerified=true、controlled_stop，不是GUI正常Close／device-loss。

## 静态、环境、清理与边界

A首次格式因路径解析未启动，随后实际格式／生产build通过；唯一gopls exit0但伴继承TMP／TEMP目录不存在的环境诊断。根漏建目录及[补建回执](../tmp/r59-native-pre2-stage-20261030/root/environment-r0/tmp-repair-r0.json)保原，未重跑gopls，最终两个受改测试由集中编译覆盖，不把该exit0写成无诊断的类型检查。B单次合并gopls exit0、日志空；PS解析工具返回0但无独立原始输出，不补称原始日志已留。C仅Version字面量／文档[source-review](../tmp/r59-native-pre2-stage-20261030/c/source-review-r0.json)，无Go，实际产品构建覆盖。

工具显式继承本轮telemetry／off及.33新verification槽；[根实际环境](../tmp/r59-native-pre2-stage-20261030/root/environment-r0/result.json)与各工具回执只按所录范围使用，不外推逐子进程或gopls filecache全观测。

[清理回执](../tmp/r59-native-pre2-stage-20261030/root/cleanup-scope-r0.json)为unattempted、删除0、清理未闭。沿R51同类递归删除曾在CreateProcess前被自动审批以blocked by policy拒绝的限制，本轮未重试／绕过、无新增拒绝；6个测试／构建中间二进制候选共176094532B保留，审计工具另保留。[tmp快照](../tmp/r59-native-pre2-stage-20261030/root/tmp-budget-r0.json)形成时10646424B／351文件／128MiB，共享cache除外、非实时。

未运行无关全仓／FW矩阵；未证明完整84B构造、原FP／FTZ／DAZ／NaN payload、原机配对像素或完整War3视觉。duration／RGB两构造项及R52／R54／环境灯桥原边界保持，后继候选未授产品；完整目标继续，KKWE未启动。
