# 0.17.37 限定验收：R63公共PRE2 Gravity

日期：2026-10-30。限定功能门首轮收齐，清理未闭；总览见[根收口](../tmp/r63-native-pre2-gravity-20261030/root/closure-r0.json)，合同见[R63计划](R63-NATIVE-PRE2-GRAVITY-PLAN.md)，阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 改动与实际来源

公共Gravity两入口恢复caller／四mode、真实preF与hint低32续态，有效hint进入现logical流；现quote沿一次入口加公共128G＋8K3，宿主共享preF推广到所有实际PRE2。Legacy0本属性数值／F／续态也改变；其它六参数、已闭运动／绘制／出生、物理Key／Node v6／PV等身份保持，无新域、API、State或clock。

基线`d565db53dc88c77698237bdaed5af3e1257df181`；CPU／race／GPU测试及正式产品实际来源均为`def1932b80d00c5be868717c06c77fb099c134ea`，执行时clean，来源前后保持；HTTP运行该产品。临时运行器／HTTP／审计源按[实际manifest](../tmp/r63-native-pre2-gravity-20261030/root/http-frozen-manifest-r0.json)及各回执另记，后置维护不替代构建来源。

[正式构建](../tmp/r63-native-pre2-gravity-20261030/root/product-build-r0/build-result.json)ready；[EXE](../bin/0.17.37/def1932b80d00c5be868717c06c77fb099c134ea/r63-product-r0/terrain-studio-kaiju-v3-0.17.37.exe)为21262336B、UTC ticks639289185077562854，CLI／PE .37、AMD64，选源2124保持。

## CPU、fresh race与唯一GPU

沿[集中入口](../tmp/r63-native-pre2-gravity-20261030/root/run-related-r0.ps1)／[固定selection](../tmp/r63-native-pre2-gravity-20261030/root/selection-r0.json)，B三模式共用同一[事前独立表](../tmp/r63-native-pre2-gravity-20261030/b/gpu-expected-r0.json)，A／C用事前字面；旧R55只读原表，不复制或回填。[根几何复核](../tmp/r63-native-pre2-gravity-20261030/root/geometry-review-r0.json)与[GPU首函数前冻结](../tmp/r63-native-pre2-gravity-20261030/root/gpu-oracle-freeze-r0.json)保事前依据。

| 门 | 实际结果 |
|---|---|
| CPU | [cpu-r0](../tmp/r63-native-pre2-gravity-20261030/root/cpu-r0/summary.json)：3包6组10主21直接子／31终态首轮全过，执行4.4693261秒。 |
| fresh race | [race-r0](../tmp/r63-native-pre2-gravity-20261030/root/race-r0/summary.json)：同31终态首轮全过，执行10.8644432秒。 |
| 唯一GPU | [gpu-r0](../tmp/r63-native-pre2-gravity-20261030/root/gpu-r0/summary.json)：1主／1scene／1copy／4点首轮全过，执行3.0791281秒；根已看[图像](../bin/0.17.37/verification/r63-gpu-r0/pre2-gravity.png)。 |

真实plain Legacy0 local与mixed Game slot1各出生一粒，Gravity3对应局部Pz−.375／Vz−1.5，旧8为−1／−4；CPU另承四mode／F／hint／内生IEEE、旧flight／退休尾与宿主候选／快返／暖冷态。独立GPU四点为两新位置红、两旧位置黑，全部区别旧结果，同token完成见[receipt](../bin/0.17.37/verification/r63-gpu-r0/pre2-gravity-receipt.json)。

输入原始粒子位型只核同token packet正文，CPU完成为模拟票据，不冒GPU全量顶点读回或原机配对像素。以上均为执行时间，编译另计，CPU／race与GPU时间不相加为原机收益。

## 公开流程、保存与冷开

[主HTTP](../tmp/r63-native-pre2-gravity-20261030/c/http-r0/invoke/main-r0/report/result.json)completed=true，PID247512／13事件，含3次作者动作与对应新帧；同Doc `e57e3f4aa055ee04536f4fa8807dc303`暖Scene1→2、Save1。十二临时源沿原工具和R45冻结地图适配版本／轮次，无新MPQ；旧地图只承公开接线／持久化，不冒动态Gravity确值。

[保存审计](../tmp/r63-native-pre2-gravity-20261030/a/save-audit-r0.json)通过：26成员／8普通作者／512B前缀，逻辑Written与普通成员正文ByteChanged仅W3E／WPM，`(attributes)`元数据另列，未独立重算checksum。工具构建／运行来源见[构建回执](../tmp/r63-native-pre2-gravity-20261030/root/save-audit-build-r0/summary.json)与[运行回执](../tmp/r63-native-pre2-gravity-20261030/root/save-audit-run-r0/summary.json)。

[同EXE冷开](../tmp/r63-native-pre2-gravity-20261030/c/http-r0/invoke/reopen-r0/report/result.json)由新PID249140完成，Doc `fedb6f180bab6917546618b84fcad250`、Save0／newPIDColdCount1；主／冷exeFile的实际路径、bytes及ticks一致。根已看[暖恢复](../bin/0.17.37/acceptance/r63-main-r0/recovered.png)与[冷开](../bin/0.17.37/acceptance/r63-reopen-r0/cold.png)两PNG。

[主停止](../tmp/r63-native-pre2-gravity-20261030/c/http-r0/stop/main-r0/summary.json)及[冷停止](../tmp/r63-native-pre2-gravity-20261030/c/http-r0/stop/reopen-r0/summary.json)均identityMatched／serviceSessionVerified=true、controlled_stop，不是GUI正常Close或device-loss验收。

## 静态、统计更正与边界

A五Go单次格式后仅按根裁删除nil-cache防御；B两Go格式／版本PS解析、C两文件格式各获准一次并exit0。owner无独立build／gopls／函数，最终源码由根集中编译覆盖；[环境](../tmp/r63-native-pre2-gravity-20261030/root/environment-r0/result.json)只按实际所录范围，不外推逐子进程或cache全观测。

tmp／cleanup的r0对PowerShell有序字典使用Measure-Object得到错误零和；r1只按已冻结sourceFacts显式累加更正，未重扫或删除，原0汇总撤回，不需功能复验。其余准备／展示偏差见根closure，未写入验收数字。

[tmp-r1快照](../tmp/r63-native-pre2-gravity-20261030/root/tmp-budget-r1.json)形成时10721461B／410件，低于128MiB，共享cache除外、非实时。[cleanup-r1](../tmp/r63-native-pre2-gravity-20261030/root/cleanup-r1.json)为unattempted／删除0／未闭，八候选246090173B保留，审计工具另保；沿R51同类CreateProcess前自动审批blocked by policy的旧限制，本轮未重试／绕过，无新增拒绝。

只闭公共Gravity及其实际续态／消费链，不由此宣布七参数、原FP／NaN payload／CRT特殊返回或完整War3视觉已闭。RGB／R47／R52／R54／环境灯桥原边界及旧报告／gold／R17保持；完整目标active，KKWE未启动。
