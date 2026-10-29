# 0.17.31 限定验收：R56 PRE2共同步次

日期：2026-10-30。R56限定功能门通过，清理未闭，实际范围见[根收口回执](../tmp/r56-native-pre2-step-20261030/root/root-closure-r0.json)。完整War3 1.27视觉目标仍在进行，KKWE真实编辑未启动；即时阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)，合同见[R56计划](R56-NATIVE-PRE2-STEP-PLAN.md)。旧报告／gold／expected保持。

## 改动与实际来源

共同stepEmitter让存储后的唯一f32 Age供strict stage及TTL判断，pending20只在未受80／100抑制的实际分支消费；连续计数先落f32(rate×dt)，沿原p2密度乘加存r，再消费signed64截断的low32，以实际出生数k回减。内生+Inf保历史并继续。私有出生计数接u32，现Squirt仍原p2trunc int32后显式衔接；R55运动、renderer／shader、时钟／字段、源身份及未知pool／七scalar边界不扩。

基线为`405f09d157cd9c6377ce4a14c90a6fbadd391e00`；本轮CPU／race测试、正式产品和审计工具构建来源均为`e97a3d1d1dd0d4abdcbd8b3b37fd089fe4be9a2e`，执行clean、前后来源保持，HTTP运行该产品。tmp运行器、六份HTTP与六份审计临时源按各实源回执另记，不冒成Git源码；后置维护不替代实际构建。

[正式构建](../tmp/r56-native-pre2-step-20261030/root/product-build-r0/build-result.json)ready、exit0；[EXE](../bin/0.17.31/e97a3d1d1dd0d4abdcbd8b3b37fd089fe4be9a2e/r56-product-r0/terrain-studio-kaiju-v3-0.17.31.exe)为21267456B、UTC ticks639289070920980637，CLI／PE均0.17.31、AMD64。

## 集中短集与证据边界

沿[集中入口](../tmp/r56-native-pre2-step-20261030/root/run-related-r0.ps1)及[固定selection](../tmp/r56-native-pre2-step-20261030/root/selection-r0.json)执行，新期望为事前字面位型／数量／UV；旧R55仅选暖尾一子，只读原`R55_MOTION_EXPECTED`，未改旧表或新增expected容器。

| 门 | 实际结果 |
|---|---|
| CPU | [cpu-r0](../tmp/r56-native-pre2-step-20261030/root/cpu-r0/summary.json)：2包3组9主10直接子／19终态全过，执行2.4323075秒。 |
| fresh race | [race-r0](../tmp/r56-native-pre2-step-20261030/root/race-r0/summary.json)：同19终态全过，无DATA RACE，执行5.745056秒。 |
| 独立GPU用例 | 本轮未新增；[R55 GPU](ACCEPTANCE-0.17.30.md)仅沿.30运动18点原范围引用。实际.31 HTTP有真实GPU呈现／PNG，按下节另记，不冒本轮新时间点原机配对像素。 |

编译另计，执行时间不相加为原机收益。首轮均通过，无夹具纠错或产品修复。CPU以真实发布／snapshot至完整Stage UV、TTL新空几何与旧flight、pending补发、连续首粒及packet承证，完成票据为模拟完成。Inf极短life的空Live／空packet不独证无中间出生；同包acc位型与实例局部RNG核实际k为0，aux回收不清acc。没有新增GPU像素或原机FP／异常上报副作用结论。

## 公开流程、保存与冷开

实际用[manifest-r0](../tmp/r56-native-pre2-step-20261030/root/http-frozen-manifest-r0.json)，复用R55／R45十二临时源，只适配版本／轮次，原R45冻结地图与expected不变。[主HTTP](../tmp/r56-native-pre2-step-20261030/c/http-r0/invoke/main-r0/report/result.json)completed=true，PID222676完成13个事件、作者Revision1→2→3→4，对应新呈现Revision2／3／4；同Doc Scene1→2暖恢复、PNG及Save1完成。旧HTTP输入承公开接线和持久化，目标步次确值由直接CPU承证。

[独立保存审计](../tmp/r56-native-pre2-step-20261030/a/save-audit-r0.json)通过：26成员、8普通作者、512B前缀，作者／地形／路径匹配；逻辑Written与正文ByteChanged仅W3E／WPM，`(attributes)`元数据单列，未独立重算checksum。侧车[构建回执](../tmp/r56-native-pre2-step-20261030/root/save-audit-build-r0/summary.json)与[实际audit-command](../tmp/r56-native-pre2-step-20261030/root/save-audit-run-r0/audit-command.json)均记录e97a3d1d来源及本轮临时源，不把工具构建当审计。

[同EXE冷开](../tmp/r56-native-pre2-step-20261030/c/http-r0/invoke/reopen-r0/report/result.json)由新PID169932完成，Save0／newPIDColdCount1。根已查看[主恢复图](../bin/0.17.31/acceptance/r56-main-r0/recovered.png)和[冷开图](../bin/0.17.31/acceptance/r56-reopen-r0/cold.png)。[主停止](../tmp/r56-native-pre2-step-20261030/c/http-r0/stop/main-r0/summary.json)与[冷停止](../tmp/r56-native-pre2-step-20261030/c/http-r0/stop/reopen-r0/summary.json)均identityMatched／serviceSessionVerified=true、controlled_stop，不是GUI正常Close。

## 静态、环境、清理与未验范围

A必要静态通过；B单次gopls的输出／退出码遗失，记unverified且未补跑，根集中编译已实际覆盖整个新render测试。C仅Version字面量／合同[source-review](../tmp/r56-native-pre2-step-20261030/c/source-review-r0.json)，未运行Go自检，最终产品构建覆盖。工具显式继承本轮off环境及.31新verification槽；[根实际Go环境](../tmp/r56-native-pre2-step-20261030/root/environment-r0/result.json)与A／B各回执只按所录范围使用，未全面观察gopls filecache，不外推逐子进程或cache全验证。

[清理回执](../tmp/r56-native-pre2-step-20261030/root/cleanup-result-r0.json)为本轮未尝试删除、删除0、未闭；沿R51同类删除曾在CreateProcess前被自动审批以blocked by policy拒绝的限制，不写成本轮新拒绝。4个test.exe及1个构建中间EXE共136086646B保留，审计工具另保留。[tmp快照](../tmp/r56-native-pre2-step-20261030/root/tmp-budget-r0.json)形成时10616158B／128MiB，共享cache除外、非实时。

未运行无关全仓／FW矩阵；未证明R56新时间点原机配对像素、原FP／FTZ／DAZ／NaN payload、正常Close／device-loss或完整War3视觉。R52／R54原R17五项缺叶及环境／灯桥边界保持，不据本轮宣布完整Squirt、pool或七scalar闭合；完整目标继续，KKWE未启动。
