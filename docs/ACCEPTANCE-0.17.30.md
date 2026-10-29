# 0.17.30 限定验收：R55 PRE2共用运动核

日期：2026-10-30。R55限定功能门通过，清理未闭，[根收口回执](../tmp/r55-native-pre2-motion-20261030/root/root-closure-r0.json)保实际范围。完整War3 1.27视觉目标仍在进行，KKWE真实编辑未启动；当前阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)，合同见[R55计划](R55-NATIVE-PRE2-MOTION-PLAN.md)。旧报告／gold与失败原件冻结。

## 改动与实际来源

PRE2共同19DDE0运动叶恢复每步f32及原次序，只写Px／Py／Pz／Vz，保Vx／Vy／Age／Stage及出生、时钟、pool和退休顺序。renderer允许opaque粒子正文中由运动产生的IEEE值，WORLD／SortCenter仍沿原Node域门、Age仍须有限；不新增domain、ABI、SourceKey／digest版本、状态或缓存。

首实现为`66d6a4c39770bbb206f73367899f4fd9f0ee6a8b`；CPU夹具补实际姿态序号的检查点为`4dc83eb7c16926c873baa5eb250edfa58804af17`；GPU前置FOV比较常量纠错为`86efeb4e366bcc5b803066dc1d4eee1703d2cf17`，两次均未修产品。CPU-r1／race-r0测试及正式产品来源为4dc83eb7，HTTP运行该产品；GPU-r1测试来源为86efeb4e，各次clean及来源保持按原回执记录。GPU测试常量及维护不影响原CPU／race／产品，未重复执行或重建；tmp运行器、HTTP脚本与侧车按各实源回执另记，后置维护不替代实际构建。

[正式构建](../tmp/r55-native-pre2-motion-20261030/root/product-build-r0/build-result.json)ready、exit0；[EXE](../bin/0.17.30/4dc83eb7c16926c873baa5eb250edfa58804af17/r55-product-r0/terrain-studio-kaiju-v3-0.17.30.exe)为21267456B、UTC ticks 639289057709502137，CLI／PE均0.17.30、AMD64。

## 定向验证与两次夹具纠错

[selection](../tmp/r55-native-pre2-motion-20261030/root/selection-r0.json)、[CPU独立表](../tmp/r55-native-pre2-motion-20261030/a/cpu-expected-r0.json)与[GPU独立表](../tmp/r55-native-pre2-motion-20261030/a/gpu-expected-r0.json)在执行前冻结，沿[集中入口](../tmp/r55-native-pre2-motion-20261030/root/run-related-r0.ps1)运行，未从got回填。

| 门 | 实际结果 |
|---|---|
| CPU | [cpu-r1](../tmp/r55-native-pre2-motion-20261030/root/cpu-r1/summary.json)：2包5组15主17直接子／32终态全过；执行3.3596417秒。 |
| fresh race | [race-r0](../tmp/r55-native-pre2-motion-20261030/root/race-r0/summary.json)：同集合全过，无DATA RACE；执行9.5230313秒。 |
| 独立GPU | [gpu-r1](../tmp/r55-native-pre2-motion-20261030/root/gpu-r1/summary.json)：1主、1scene／1copy、18／18控点通过；执行2.6913567秒。根已查看[图像](../bin/0.17.30/verification/r55-gpu-r1/pre2-motion.png)。 |

编译另计，上述执行时间不相加为原机收益。直接CPU以真实plain／mixed出生和packet证实四写点、有限消去及可信IEEE消费，保旧flight／候选／暖态与预算。主见证dt=.5、g8、Vz=2^27、Pz=−2^26的目标Z为+0，旧重排为−1。GPU实际用低层PRE2发布和Vulkan呈现，上方九红点区分目标粒子与旧位置，另九绿点仅为背景／遮挡控点；不是原Game配对像素，也不由该低层用例证明公开Playback倍率。

[首CPU-r0](../tmp/r55-native-pre2-motion-20261030/root/cpu-r0/summary.json)在clean 66d6a4c3收齐30／32终态通过，失败为新render主及`actual_birth_to_packet_plain_and_mixed`子，执行3.7006395秒。[B诊断](../tmp/r55-native-pre2-motion-20261030/b/diagnosis-and-repair-r0.json)确认mixed Game已有同源NodePose，夹具却未把真实`rt.pose`送入聚合输入的`PosePublishSerial`。仅修新测试接线及同源核对，产品强门、独立表与选择保持，保存4dc83eb7后原短集复验通过。

[GPU-r0](../tmp/r55-native-pre2-motion-20261030/root/gpu-r0/summary.json)在Camera／宿主／Vulkan之前因前置FOV比较相差1ULP失败，缺receipt为次级异常。[B纠错回执](../tmp/r55-native-pre2-motion-20261030/b/gpu-diagnosis-and-repair-r0.json)保逐字段依据：比较式只改为`float64(math.Pi)/6`，实际Camera始终读取原oracle，expected／投影bits／18点均未改变。保存86efeb4e后仅复验GPU，不回填首次GPU实际执行或通过。

## 公开流程、保存与冷开

HTTP复用R53／R45六份HTTP与六份审计临时源及原冻结地图，实际执行用[manifest-r1](../tmp/r55-native-pre2-motion-20261030/root/http-frozen-manifest-r1.json)记录4dc83eb7产品与工具实源；r0为未使用的66d6a4c3来源首冻结，无新MPQ或HTTP expected。[主HTTP](../tmp/r55-native-pre2-motion-20261030/c/http-r0/invoke/main-r0/report/result.json)completed=true，PID231440完成13个事件、作者Revision1→2→3→4及相应新帧；同Doc `baa686797ebb5903a8ae95fbc307fb7b`从Scene1→2暖恢复，PNG及Save1完成。HTTP承证公开时钟／作者／保存接线，不冒其旧输入已逐值验证本轮运动见证。

[独立保存审计](../tmp/r55-native-pre2-motion-20261030/a/save-audit-r0.json)通过：26成员、8普通作者、512B前缀，作者／地形／路径匹配，逻辑Written与正文ByteChanged仅W3E／WPM，`(attributes)`元数据单列；未独立重算checksum。侧车在66d6a4c3及本轮六份tmp源上[构建](../tmp/r55-native-pre2-motion-20261030/root/save-audit-build-r0/summary.json)，后续仅测试／维护变化、生产依赖及六源不变，[audit-command](../tmp/r55-native-pre2-motion-20261030/root/save-audit-run-r0/audit-command.json)记录实际复用及运行，未把构建当审计。

[同EXE冷开](../tmp/r55-native-pre2-motion-20261030/c/http-r0/invoke/reopen-r0/report/result.json)由新PID235224完成，Save0／newPIDColdCount1。根已查看[主恢复图](../bin/0.17.30/acceptance/r55-main-r0/recovered.png)和[冷开图](../bin/0.17.30/acceptance/r55-reopen-r0/cold.png)。[主停止](../tmp/r55-native-pre2-motion-20261030/c/http-r0/stop/main-r0/summary.json)与[冷停止](../tmp/r55-native-pre2-motion-20261030/c/http-r0/stop/reopen-r0/summary.json)均identityMatched／serviceSessionVerified=true、controlled_stop；不是正常GUI Close。

## 环境、清理与边界

工具显式继承本轮telemetry／off、共享tmp/tool-cache、TMP／TEMP及.30新verification槽；[实际Go环境](../tmp/r55-native-pre2-motion-20261030/root/environment-r0/result.json)和集中回执按其所录范围使用，不外推每个构建子进程逐项回读。B静态未独立回读子Go环境，gopls实际filecache位置未核；A／C按各自静态原件使用。

[清理回执](../tmp/r55-native-pre2-motion-20261030/root/cleanup-result-r0.json)为本轮未尝试删除、删除0、未闭。依据是R51同类删除曾在CreateProcess前被自动审批以blocked by policy拒绝，本轮未重试／绕过，不能写成本轮再次被拒；8个test.exe及1个构建中间EXE共262529730B保留，审计工具另保留。[tmp快照](../tmp/r55-native-pre2-motion-20261030/root/tmp-budget-r0.json)形成时10811242B／128MiB，共享cache除外、非实时。

未运行全仓／FW全套或无关矩阵；未证明原机FP／FTZ／DAZ／NaN payload、原机配对像素、正常Close／device-loss或完整War3视觉。[R17原账](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-30-r52r54续记仅追加五项具名缺叶)的R52／R54五项精确缺叶保持，本轮不回填七scalar已闭；完整目标继续，KKWE未启动。
