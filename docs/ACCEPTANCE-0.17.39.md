# 0.17.39 限定验收：R65公共PRE2速度参数与完整出生速度

日期：2026-10-30。限定功能门首轮通过，清理未闭；总览见[根收口](../tmp/r65-native-pre2-velocity-20261030/root/closure-r0.json)，合同见[R65计划](R65-NATIVE-PRE2-VELOCITY-PLAN.md)，阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 改动与实际来源

公共Speed／Variation／Latitude两入口沿现参数壳、各自低32hint／有效logical段及一次WorkSteps报价；静态纬度与完整出生速度按已交f32落点，非ModelSpace沿1AA660 w0，合法执行生成Velocity IEEE继续。Legacy0同样改变，宿主与物理身份沿用，无新域／State／clock／API。

速度caller局部由原p2sincos改为项目math.Sin／Cos，f32角提升f64、返回立即落f32；全局p2sincos／rotation不改。原两libm最终返回末位／FP／FTZ／DAZ／异常／payload仍未现场承证，本轮不冒原库逐位复刻。旧R64目标子必要改名并将原拒门改为成功出生IEEE，其余尺寸want保持，历史报告／原表不回填。

基线`07aeea6e3727f1e04ebe294bec9510114ca67009`；CPU／race／GPU及正式产品实际来源均为`cff663a9c0344fcbd45634663f88ae7e437f7a4e`，执行时clean、来源保持，HTTP运行该产品。临时运行器／HTTP／审计源按[实际manifest](../tmp/r65-native-pre2-velocity-20261030/root/http-frozen-manifest-r0.json)及各回执另记，后置维护不替代构建来源。

[正式构建](../tmp/r65-native-pre2-velocity-20261030/root/product-build-r0/build-result.json)ready；[EXE](../bin/0.17.39/cff663a9c0344fcbd45634663f88ae7e437f7a4e/r65-product-r0/terrain-studio-kaiju-v3-0.17.39.exe)为21261824B、UTC ticks639289225035728878，CLI／PE .39、AMD64，选源2124保持。

## CPU、fresh race与唯一GPU

实际执行沿[run-related-r0](../tmp/r65-native-pre2-velocity-20261030/root/run-related-r0.ps1)／[固定selection](../tmp/r65-native-pre2-velocity-20261030/root/selection-r0.json)；B三模式共用[事前独立表](../tmp/r65-native-pre2-velocity-20261030/b/gpu-expected-r0.json)，首函数前绑定见[oracle冻结](../tmp/r65-native-pre2-velocity-20261030/root/gpu-oracle-freeze-r0.json)。A用事前字面，旧R55／R64只读各自原表，不从got回填或移动控点。

| 门 | 实际结果 |
|---|---|
| CPU | [cpu-r0](../tmp/r65-native-pre2-velocity-20261030/root/cpu-r0/summary.json)：2包5组8主16直接子／24终态首轮全过，执行3.6459672秒。 |
| fresh race | [race-r0](../tmp/r65-native-pre2-velocity-20261030/root/race-r0/summary.json)：同24终态首轮全过，执行9.1848339秒。 |
| 唯一GPU入口 | [gpu-r0](../tmp/r65-native-pre2-velocity-20261030/root/gpu-r0/summary.json)：整个入口首轮通过，1主／1scene／1copy／4点全过，执行3.527286秒，重跑0。 |

同事件两入口真实出生到packet／run／完成，四点为两新位置红、两旧位置黑，全部区别旧结果；根已看[原图](../bin/0.17.39/verification/r65-gpu-r0/pre2-velocity.png)，同token完成见[原receipt](../bin/0.17.39/verification/r65-gpu-r0/pre2-velocity-receipt.json)。该GPU采用零纬度／零角，不冒非零Latitude、大角或原libm全输入精度；非零及IEEE按已裁项目数学原语由CPU承证。

CPU另承参数／构造／六词／w0／IEEE、旧flight与live／退休续态。输入原始粒子位型只核同token packet正文，CPU完成为模拟票据，不冒GPU全量顶点读回或原机配对像素。以上执行时间编译另计，不相加为原机收益。

## 公开流程、保存与冷开

[主HTTP](../tmp/r65-native-pre2-velocity-20261030/c/http-r0/invoke/main-r0/report/result.json)completed=true，PID251816／13事件／3次作者动作，Revision1→2→3→4、AppliedRevision2／3／4，新帧由驱动核验；同Doc `85e887a5bc1a908331c4425625309b86`暖Scene1→2、Save1。十二工具沿R64／R45冻结输入适配，无新MPQ；旧地图不冒动态速度确值。

[保存审计](../tmp/r65-native-pre2-velocity-20261030/a/save-audit-r0.json)通过：26成员／8个普通对象／512B前缀，逻辑Written及普通成员正文ByteChanged仅W3E／WPM，`(attributes)`元数据另列，未独立重算checksum；工具来源见[构建](../tmp/r65-native-pre2-velocity-20261030/root/save-audit-build-r0/summary.json)／[运行](../tmp/r65-native-pre2-velocity-20261030/root/save-audit-run-r0/summary.json)回执。

[同EXE冷开](../tmp/r65-native-pre2-velocity-20261030/c/http-r0/invoke/reopen-r0/report/result.json)completed=true，新PID255424／Doc `f8fb5dcf83d0ae34d364398ce7fbebb8`、Save0／newPIDColdCount1。根已看[暖恢复](../bin/0.17.39/acceptance/r65-main-r0/recovered.png)与[冷开](../bin/0.17.39/acceptance/r65-reopen-r0/cold.png)两PNG，不作同相位像素等价。

[主停止](../tmp/r65-native-pre2-velocity-20261030/c/http-r0/stop/main-r0/summary.json)及[冷停止](../tmp/r65-native-pre2-velocity-20261030/c/http-r0/stop/reopen-r0/summary.json)均identityMatched／serviceSessionVerified=true、controlled_stop，不是GUI正常Close或device-loss验收。

## 静态、清理与边界

A八Go同批唯一gofmt、B两新Go同批gofmt／版本PS单次Parse均exit0；A一次只读完整审B两test／独立表，C仅Version字面量及合同源审，无Go／格式／app测试组。最终类型由根集中编译覆盖；[环境](../tmp/r65-native-pre2-velocity-20261030/root/environment-r0/result.json)只按所录范围，不冒逐子进程或cache全观测。

[tmp快照](../tmp/r65-native-pre2-velocity-20261030/root/tmp-budget-r0.json)形成时10689474B／398件，低于128MiB，共享cache除外、非实时。[清理](../tmp/r65-native-pre2-velocity-20261030/root/cleanup-r0.json)六候选179255754B保留，unattempted／删除0／未闭，审计工具另保；R51同类CreateProcess前自动审批blocked by policy的旧限制未重试／绕过，本轮无新增拒绝。

[环境有界调查](../tmp/native-render-next-20261030/d-environment-bridge/candidate-r0.md)仅保tmp候选结论，不新增产品或正式取证账，不外推全项目已无可实现项。其它参数、RGB／R47／R52／R54／环境灯桥原边界保持，完整War3视觉目标active，KKWE未启动。
