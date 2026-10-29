# 0.17.35 限定验收：R61 PRE2 Tail完整调用算序

日期：2026-10-30。R61限定功能门首轮通过，清理未闭，实际范围见[根收口回执](../tmp/r61-native-pre2-tail-20261030/root/closure-r0.json)。合同见[R61计划](R61-NATIVE-PRE2-TAIL-PLAN.md)，即时阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。完整War3视觉目标继续，KKWE真实编辑未启动。

## 改动与实际来源

现pre2TailCorners对所有输入统一完整19E1D0 Tail caller的逐f32平方／和／长度返回store／除法／宽积／角点，19F4E0保raw uint32选择；不保finite旁路、新fallback或NaN规范化。沿既有math.Sqrt，XY／其它helper、出生／stage、材质／shader、接口／时钟／缓存／预算保持，旧reference／gold未改。

基线`986b7cdb3aec12114f4c39cff0253f808707bf10`；CPU／race／GPU测试及正式产品实际来源均为`5933b32d70c19a7f1ff17961c9f6091e1b28ddf5`，集中执行clean、来源前后保持，HTTP运行该产品。tmp运行器、HTTP／审计临时源按实源回执另记，后置维护不替代构建来源。

[正式构建](../tmp/r61-native-pre2-tail-20261030/root/product-build-r0/build-result.json)ready；[EXE](../bin/0.17.35/5933b32d70c19a7f1ff17961c9f6091e1b28ddf5/r61-product-r0/terrain-studio-kaiju-v3-0.17.35.exe)为21260800B、UTC ticks639289133187403852，CLI／PE均0.17.35、AMD64。

## 集中短集与唯一GPU

按[集中入口](../tmp/r61-native-pre2-tail-20261030/root/run-related-r0.ps1)及[固定selection](../tmp/r61-native-pre2-tail-20261030/root/selection-r0.json)执行。GPU用事前[唯一独立表](../tmp/r61-native-pre2-tail-20261030/a/gpu-expected-r0.json)，[根几何复核](../tmp/r61-native-pre2-tail-20261030/root/tail-geometry-review-r0.json)与实际设备证据分开，未从got回填。

| 门 | 实际结果 |
|---|---|
| CPU | [cpu-r0](../tmp/r61-native-pre2-tail-20261030/root/cpu-r0/summary.json)：1包1组3主3直接子／6终态全过，执行1.39116秒。 |
| fresh race | [race-r0](../tmp/r61-native-pre2-tail-20261030/root/race-r0/summary.json)：同6终态全过，执行2.4108372秒。 |
| 唯一GPU | [gpu-r0](../tmp/r61-native-pre2-tail-20261030/root/gpu-r0/summary.json)：1主、1scene／1copy、11／11控点通过，执行3.1059054秒；根已看[图像](../bin/0.17.35/verification/r61-gpu-r0/pre2-tail.png)。 |

所有功能门首轮通过，无修后重跑；编译另计，执行时间不相加为原机收益。CPU核纯有限及内部IEEE类别、真实出生至packet与旧flight；真实源和GPU共用scale2^24／大平移，Age0／Stage0／slot0／StepSerial1，scale1仅pure。CPU完成为模拟票据，真实GPU同token完成见[receipt](../bin/0.17.35/verification/r61-gpu-r0/pre2-tail-receipt.json)。

本轮设备的大坐标裁剪已实跑；九红点区别旧黑、一点共同红、一点背景黑，不是十一点全部差异或全Tail空间证明。法线零符号沿既有ZeroSigns作数值等价，未改产品归一化；输入原始粒子位型只核同token packet正文，不暗示receipt有额外字段或GPU全量顶点读回。

## 公开流程、保存与冷开

[实际manifest](../tmp/r61-native-pre2-tail-20261030/root/http-frozen-manifest-r0.json)记录沿R60／R45复用的十二临时源与冻结地图／expected，无新MPQ。[主HTTP](../tmp/r61-native-pre2-tail-20261030/c/http-r0/invoke/main-r0/report/result.json)completed=true，PID215148完成13事件、作者Revision1→2→3→4及相应呈现2／3／4；同Doc `132603de9205d60cef68e41d8ed70dd9`暖恢复Scene1→2，PNG／Save1完成。旧HTTP输入承公开接线与持久化，不冒逐值读回本轮Tail目标。

[保存审计](../tmp/r61-native-pre2-tail-20261030/a/save-audit-r0.json)通过：26成员、8普通作者、512B前缀；逻辑Written及普通成员正文ByteChanged仅W3E／WPM，`(attributes)`元数据单列，未独立重算checksum。[同EXE冷开](../tmp/r61-native-pre2-tail-20261030/c/http-r0/invoke/reopen-r0/report/result.json)由新PID235244完成，newPIDColdCount1／Save0。

根已看[暖恢复图](../bin/0.17.35/acceptance/r61-main-r0/recovered.png)与[冷开图](../bin/0.17.35/acceptance/r61-reopen-r0/cold.png)。[主停止](../tmp/r61-native-pre2-tail-20261030/c/http-r0/stop/main-r0/summary.json)与[冷停止](../tmp/r61-native-pre2-tail-20261030/c/http-r0/stop/reopen-r0/summary.json)均identityMatched／serviceSessionVerified=true、controlled_stop，不是GUI正常Close／device-loss。

## 静态、清理与未验边界

A只审源／独立表，无Go；B三Go文件单次格式、两新测试同次gopls及版本PS解析均0、原日志保留，未另做生产包build，最终源码由集中编译覆盖；C仅Version／文档[source-review](../tmp/r61-native-pre2-tail-20261030/c/source-review-r0.json)，无Go。[环境回执](../tmp/r61-native-pre2-tail-20261030/root/environment-r0/result.json)按实际所录telemetry／off及新槽使用，不外推逐子进程或gopls filecache全观测。

[清理](../tmp/r61-native-pre2-tail-20261030/root/cleanup-scope-r0.json)为unattempted、删除0、未闭：4候选153658808B保留，审计工具另保留。沿R51同类递归删除曾在CreateProcess前被自动审批以blocked by policy拒绝的限制，本轮未重试／绕过、无新增拒绝。[tmp快照](../tmp/r61-native-pre2-tail-20261030/root/tmp-budget-r0.json)形成时10627258B／337文件，小于128MiB，共享cache除外、非实时。

6F771F7A已交事实仅为MSVCR120 IAT thunk；沿现math.Sqrt不证明原callee特殊返回、FP／FTZ／DAZ／NaN payload，也不恢复整组CRT共同前置。未跑无关全仓矩阵，未证原机配对像素或完整War3视觉。RGB异常低byte及R47／R52／R54／环境灯桥原边界保持；后继需求草稿本批未写入正式页，完整目标未完、KKWE未开。
