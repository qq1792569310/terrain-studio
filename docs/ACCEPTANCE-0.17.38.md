# 0.17.38 限定验收：R64公共PRE2 Width／Length与出生位置

日期：2026-10-30。限定功能门收齐，GPU包装器错误经只读后处理收口，清理未闭；总览见[根收口](../tmp/r64-native-pre2-size-20261030/root/closure-r0.json)，合同见[R64计划](R64-NATIVE-PRE2-SIZE-PLAN.md)，阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 改动与实际来源

公共Width／Length两入口沿默认0壳、各自低32hint／有效logical段及一次WorkSteps报价；所有plane含静态／nil／compiled0统一逐f32出生XY，非ModelSpace沿完整1AA660 w1。Legacy0同样改变，仅撤Position派生拒门，Velocity与其它参数原门保持；宿主沿R63共享preF，物理Key／Node v6／PV等身份不变，无新域／State／clock／API。

基线`efc927f167b37babb0d01d342fa6f486a8083cad`；CPU／race／GPU函数及正式产品实际来源均为`f5fc07bf1d96fd3432b98dafef2066810619aed9`，执行时clean、来源保持，HTTP运行该产品。旧R63测试只改实际两处私有调用名，不改want，见[次数澄清](../tmp/r64-native-pre2-size-20261030/root/batch-approval-addendum-r1.json)。临时运行器／HTTP／审计源按[实际manifest](../tmp/r64-native-pre2-size-20261030/root/http-frozen-manifest-r0.json)及各回执另记，后置维护不替代构建来源。

[正式构建](../tmp/r64-native-pre2-size-20261030/root/product-build-r0/build-result.json)ready；[EXE](../bin/0.17.38/f5fc07bf1d96fd3432b98dafef2066810619aed9/r64-product-r0/terrain-studio-kaiju-v3-0.17.38.exe)为21262848B、UTC ticks639289203380446567，CLI／PE .38、AMD64，选源2124保持。

## CPU、fresh race与GPU函数／汇总

实际执行沿[run-related-r0](../tmp/r64-native-pre2-size-20261030/root/run-related-r0.ps1)／[固定selection](../tmp/r64-native-pre2-size-20261030/root/selection-r0.json)；B三模式共用[事前独立表](../tmp/r64-native-pre2-size-20261030/b/gpu-expected-r0.json)，A用事前字面，旧R55只读原表。独立几何／表与got分开，不回填预期或移动控点。

| 门 | 实际结果 |
|---|---|
| CPU | [cpu-r0](../tmp/r64-native-pre2-size-20261030/root/cpu-r0/summary.json)：2包5组8主15直接子／23终态首轮全过，执行5.539976秒。 |
| fresh race | [race-r0](../tmp/r64-native-pre2-size-20261030/root/race-r0/summary.json)：同23终态首轮全过，执行9.0604412秒。 |
| 唯一GPU函数 | [gpu-r0原件](../tmp/r64-native-pre2-size-20261030/root/gpu-r0/summary.json)：函数1主首次exit0，1scene／1copy／4点全过，执行3.1855613秒；原包装器ready=false／exit1。 |

原runner末尾仍查pre2-gravity的PNG／receipt，真实函数已生成pre2-size原件并PASS，责任在汇总文件名。根[postprocess-r1](../tmp/r64-native-pre2-size-20261030/root/gpu-postprocess-r1/summary.json)只消费原PASS／原receipt，补齐遗漏的selection／oracle／旧R55表后验守卫后ready=true；编译／函数／GPU重跑均0，不覆盖r0或称整个GPU入口首次通过。

[run-related-r1](../tmp/r64-native-pre2-size-20261030/root/run-related-r1.ps1)仅修两个文件名、Parse0，未执行。GPU同事件ModelSpace Width local与非ModelSpace Length slot1真实出生到packet／run／完成，四点为两新位置红、两旧位置绿，全部区别旧结果；根已看[原图](../bin/0.17.38/verification/r64-gpu-r0/pre2-size.png)，同token完成见[原receipt](../bin/0.17.38/verification/r64-gpu-r0/pre2-size-receipt.json)。

CPU另承静态逐f32／w1、Position IEEE／Velocity原拒门、旧flight／退休及真实续态。输入原始粒子位型只核同token packet正文，CPU完成为模拟票据，不冒GPU全量顶点读回或原机配对像素。以上为执行时间，编译另计，不相加为原机收益。

## 公开流程、保存与冷开

[主HTTP](../tmp/r64-native-pre2-size-20261030/c/http-r0/invoke/main-r0/report/result.json)completed=true，PID249520／13事件／3次作者动作，Revision1→2→3→4、AppliedRevision2／3／4，新帧由驱动核验；同Doc `a52daa089cb28bc5c0974bc0baa223a7`暖Scene1→2、Save1。十二工具沿R63／R45冻结输入适配，无新MPQ；旧地图不冒动态Width／Length确值。

[保存审计](../tmp/r64-native-pre2-size-20261030/a/save-audit-r0.json)通过：26成员／8普通作者／512B前缀，逻辑Written及普通成员正文ByteChanged仅W3E／WPM，`(attributes)`元数据另列，未独立重算checksum；工具来源见[构建](../tmp/r64-native-pre2-size-20261030/root/save-audit-build-r0/summary.json)／[运行](../tmp/r64-native-pre2-size-20261030/root/save-audit-run-r0/summary.json)回执。

[同EXE冷开](../tmp/r64-native-pre2-size-20261030/c/http-r0/invoke/reopen-r0/report/result.json)completed=true，新PID249208／Doc `0ece5ef975a2b480a6ee5d4667cb802e`、Save0／newPIDColdCount1。根已看[暖恢复](../bin/0.17.38/acceptance/r64-main-r0/recovered.png)与[冷开](../bin/0.17.38/acceptance/r64-reopen-r0/cold.png)两PNG，不作同相位像素等价。

[主停止](../tmp/r64-native-pre2-size-20261030/c/http-r0/stop/main-r0/summary.json)及[冷停止](../tmp/r64-native-pre2-size-20261030/c/http-r0/stop/reopen-r0/summary.json)均identityMatched／serviceSessionVerified=true、controlled_stop，不是GUI正常Close或device-loss验收。

## 静态、清理与边界

A七Go单次gofmt、B两Go单次gofmt／版本PS单次Parse均exit0；A一次只读审B表／两test，C仅Version及合同源审，无Go／格式／app测试组。最终类型由根集中编译覆盖；[环境](../tmp/r64-native-pre2-size-20261030/root/environment-r0/result.json)只按所录范围，不冒逐子进程或cache全观测。调度占位等准备说明见根closure，不扩为功能失败或重复验证。

[tmp快照](../tmp/r64-native-pre2-size-20261030/root/tmp-budget-r0.json)显式累加形成时10688541B／399件，低于128MiB，共享cache除外、非实时。[清理](../tmp/r64-native-pre2-size-20261030/root/cleanup-r0.json)六候选178606340B保留，unattempted／删除0／未闭，审计工具另保；R51同类CreateProcess前自动审批blocked by policy的旧限制未重试／绕过，本轮无新增拒绝。

仅闭公共尺寸与完整出生Position；Velocity、其它参数及RGB／R47／R52／R54／环境灯桥原边界保持，不新增全CRT／FP／NaN payload或原机配对像素证明。旧报告／gold／expected／R17冻结；完整War3视觉目标active，KKWE未启动。
