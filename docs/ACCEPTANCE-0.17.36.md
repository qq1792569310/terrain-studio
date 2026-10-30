# 0.17.36 限定验收：R62 Game≥4成员组平均

日期：2026-10-30。限定功能门收齐，CPU经夹具纠错后按整主归并通过，清理未闭；总览见[根收口](../tmp/r62-native-group-average-20261030/root/closure-r0.json)，合同见[R62计划](R62-GAME-GROUP-AVERAGE-PLAN.md)，阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 改动与实际来源

仅Game合法N≥4／全12分量按成员原序逐f32相加后真除以f32 count，保重复项／内部IEEE；Legacy、1／2／3及零资格保持。完整定义／逻辑source／冷suffix同步v6，NodePose v3／SharedKey／ABI／物理FX不变，不称整个12E200或normal原实现已修。

基线`bebf82e00c3e7a886ec38bc2dcd78ca27c746ea9`；实现为`734b5220d9afa52ab283af946733aba177c4e634`，R39单测试夹具纠错为`7f9b3e4b868ad2aff84389abeac42a23408da9e1`，产品源码未变。首CPU用前者；R39复验、完整fresh race／GPU及正式产品实际用后者，各次执行clean且来源前后保持，HTTP运行该产品。

tmp运行器／HTTP／审计源按各实源回执另记，不冒成Git源码；后置维护不替代构建。[正式构建](../tmp/r62-native-group-average-20261030/root/product-build-r0/build-result.json)ready；[EXE](../bin/0.17.36/7f9b3e4b868ad2aff84389abeac42a23408da9e1/r62-product-r0/terrain-studio-kaiju-v3-0.17.36.exe)为21260800B、UTC ticks639289155202547316，CLI／PE .36、AMD64。

## CPU归并、fresh race与唯一GPU

沿[集中入口](../tmp/r62-native-group-average-20261030/root/run-related-r0.ps1)／[固定selection](../tmp/r62-native-group-average-20261030/root/selection-r0.json)，三模式绑定同一[事前独立表](../tmp/r62-native-group-average-20261030/b/gpu-expected-r0.json)，[几何复核](../tmp/r62-native-group-average-20261030/root/geometry-review-r0.json)与设备结果分开，未从got回填。

| 门 | 实际结果 |
|---|---|
| CPU归并 | [cpu-union-r0](../tmp/r62-native-group-average-20261030/root/cpu-union-r0.json)：3包3组9主22直接子／31终态通过，来自首轮保留24及R39修后7。 |
| fresh race | [race-r0](../tmp/r62-native-group-average-20261030/root/race-r0/summary.json)：完整31终态首轮通过，执行6.8296774秒。 |
| 唯一GPU | [gpu-r0](../tmp/r62-native-group-average-20261030/root/gpu-r0/summary.json)：1主、1scene／1copy、20／20首轮通过，执行3.2018619秒；根已看[图像](../bin/0.17.36/verification/r62-gpu-r0/group-average.png)。 |

[首CPU](../tmp/r62-native-group-average-20261030/root/cpu-r0/summary.json)执行3.0445122秒，31终态中25通过／6失败（R39父主及五子）。根源码确认旧fixture缺NodePose；B只在R39文件接真实普通／派生／重帧姿态，保断言与产品强门，原失败保留。

[CPU-r1](../tmp/r62-native-group-average-20261030/root/cpu-r1/summary.json)只复验R39完整七终态，7／7、1.3493454秒。按整主重置剔除其首轮全部结果（含一已过子），复用24＋修后7＝31；不是25＋7或一次完整31首轮全过。

7f9b提交正文“其它24个终态”的短句不精确：首轮总25过，剔除R39一旧pass后才复用24；以原始回执／归并表为准，不改写历史。

GPU实测同source两GEOS的RigidWorld／VertexGroups、矩阵页与真实run，20点为18差异红／一共同红／一背景绿，同token完成见[receipt](../bin/0.17.36/verification/r62-gpu-r0/group-average-receipt.json)。CPU旧flight完成为模拟，不冒实际GPU或全量顶点读回；单场图不证明整个蒙皮／normal空间或原机配对像素。

上述均为执行时间，编译另计，不将两次CPU、race及GPU时间相加为原机收益。

## 公开流程、保存与冷开

[实际manifest](../tmp/r62-native-group-average-20261030/root/http-frozen-manifest-r0.json)保复用工具及冻结输入来源，无新MPQ。[主HTTP](../tmp/r62-native-group-average-20261030/c/http-r0/invoke/main-r0/report/result.json)completed=true，PID244184／13事件，作者Revision1→2→3→4及呈现2／3／4；同Doc `f1dc5fb7196de2912c7c119fe18a3f79`暖Scene1→2、Save1完成。旧地图只承公开接线／持久化，五成员确值由直接CPU／GPU承证。

[保存审计](../tmp/r62-native-group-average-20261030/a/save-audit-r0.json)通过：26成员／8普通作者／512B前缀，逻辑Written与普通成员正文ByteChanged仅W3E／WPM，`(attributes)`元数据另列，未独立重算checksum。

[同EXE冷开](../tmp/r62-native-group-average-20261030/c/http-r0/invoke/reopen-r0/report/result.json)由新PID227536完成，Save0／newPIDColdCount1；根已看[暖恢复](../bin/0.17.36/acceptance/r62-main-r0/recovered.png)与[冷开](../bin/0.17.36/acceptance/r62-reopen-r0/cold.png)两PNG。

[主停止](../tmp/r62-native-group-average-20261030/c/http-r0/stop/main-r0/summary.json)与[冷停止](../tmp/r62-native-group-average-20261030/c/http-r0/stop/reopen-r0/summary.json)均identityMatched／serviceSessionVerified=true、controlled_stop，不是GUI正常Close／device-loss。

## 静态、清理与未验边界

A／B获准格式及B版本PS解析通过，C仅源码／字面量／文档复核，无owner build／gopls／函数，类型由根集中编译覆盖。格式入口、环境目录、补丁上下文及日志提取的小问题按根closure单列，未改功能结果；[实际环境](../tmp/r62-native-group-average-20261030/root/environment-r0/result.json)只按所录范围，不冒逐子进程／cache全观测。

[清理](../tmp/r62-native-group-average-20261030/root/cleanup-scope-r0.json)为unattempted／删除0／未闭，9候选273889314B保留、审计工具另保。沿R51同类CreateProcess前自动审批blocked by policy的限制，本轮未重试／绕过，无新增拒绝。

[tmp快照](../tmp/r62-native-group-average-20261030/root/tmp-budget-r0.json)形成时10758050B／460文件，低于128MiB，共享cache除外、非实时。旧失败／gold／reference／报告与R17保持，本批不新增需求。

只闭合法N≥4完整分支；A有界未定位小组完整体不代表全库无或全项目已无可做项。原Game WORLD／CPU palette与V3 shader选组分层，未访Bone scratch／原FP／FTZ／DAZ／NaN payload及其它原账边界保持。完整War3视觉未完成，KKWE未启动。
