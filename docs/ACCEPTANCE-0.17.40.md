# 0.17.40 限定验收：R66公共PRE2 EmissionRate与构造RGB

日期：2026-10-30。限定验收通过，清理未闭；总览见[根收口](../tmp/r66-native-pre2-rate-rgb-20261030/root/closure-r0.json)，合同见[R66计划](R66-NATIVE-PRE2-RATE-RGB-PLAN.md)，阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 范围与实际来源

公共Rate的plain／mixed及Legacy0统一真实F／hint、ordered setter、pool／Squirt低EAX与连续IEEE承接；新>0、旧±0且Squirt非0才置pending，no-write保构造／runtime。九处RGB先F(src*255)再CVTTSS2SI取低byte，alpha仍源byte，不加0.5或clamp；既有stage／quad／shader、物理身份与宿主沿用，无新域／State／clock／API。

基线`4c5dc6624971205d1ed6d2019ef76caeba369bce`；完整实现保存为`f1476cec51572e25c724898b82ad52ab8f3a8be4`。CPU／race r0执行该clean源，r1／r2实际为f147加当时未提交A新test／施工说明，后保存夹具修复为`4a27b4e2df3a06e7b5593eead29ca5f71ff8652e`；不能把后置提交回填早先执行来源。

GPU测试及正式产品实际来源为clean的4a27，HTTP运行该产品，六产品及数值want未因夹具修订改变。[正式构建](../tmp/r66-native-pre2-rate-rgb-20261030/root/product-build-r0/build-result.json)ready；[EXE](../bin/0.17.40/4a27b4e2df3a06e7b5593eead29ca5f71ff8652e/r66-product-r0/terrain-studio-kaiju-v3-0.17.40.exe)为21262848B／UTC ticks639289300712224483，CLI／PE .40／AMD64，选源2124前后保持。临时运行器／HTTP／审计工具按[实际manifest](../tmp/r66-native-pre2-rate-rgb-20261030/root/http-frozen-manifest-r0.json)及各回执另记，维护不替代构建来源。

## CPU、fresh race与夹具修复

固定[selection](../tmp/r66-native-pre2-rate-rgb-20261030/root/selection-r0.json)为2包5组9主16直接子／25终态每模式；原入口见[run-related-r0](../tmp/r66-native-pre2-rate-rgb-20261030/root/run-related-r0.ps1)。实际归并以[related-union-r2](../tmp/r66-native-pre2-rate-rgb-20261030/root/related-union-r2.json)逐终态记录为准。

| 轮次与来源 | CPU／race实际结果 |
|---|---|
| r0，f147 clean | [CPU](../tmp/r66-native-pre2-rate-rgb-20261030/root/cpu-r0/summary.json)／[race](../tmp/r66-native-pre2-rate-rgb-20261030/root/race-r0/summary.json)各22／25通过；pool、continuous及其main失败，执行3.8141918／7.5707479秒，类型／包编译成功。 |
| r1，f147＋未提交test／施工说明 | 仅两个失败子及main复验；pool通过，continuous／main仍失败，原件保留。 |
| r2，同一产品源及数值want | 仅continuous＋main各2终态通过，CPU包0.364秒／race包1.528秒，无DATA RACE。 |

两模式各按r0的22＋r1的pool＋r2的continuous／main归并25通过，**不是首轮全过，也没有整组25重跑**。夹具仅修真实Held／Active／40门及连续位前置，未改原源、数值want或六产品；原失败不覆盖。以上执行时间编译另计，不相加为原机收益。

## 唯一GPU

[gpu-r0](../tmp/r66-native-pre2-rate-rgb-20261030/root/gpu-r0/summary.json)首次通过，执行2.9260882秒；1主／1scene／1copy／4点，其中**2个内部差异点、2个背景负控**，NativePixelGold=false。[事前独立表](../tmp/r66-native-pre2-rate-rgb-20261030/b/gpu-expected-r0.json)为8003B／ticks639289265830573051，旧R65原表未改，不从got回填。

双入口目标Rate6／旧16，各真实出生3粒，pool27／cap32；九RGB构造byte2／旧1，Additive每实例三粒得到灰6。两个内部点可拒全旧8、只旧RGB3、只旧Rate16，另两个黑点仅负控。根已看[GPU PNG](../bin/0.17.40/verification/r66-gpu-r0/pre2-rate-rgb.png)，同token实际完成见[receipt](../bin/0.17.40/verification/r66-gpu-r0/pre2-rate-rgb-receipt.json)。

CPU承完整参数／pool／free／实际出生、18词、两stage／quad／UV／WORD／push／packet、旧flight与退休尾；CPU完成为模拟票据。输入原始粒子位型只核同token packet正文，不冒GPU全量顶点读回或原机配对像素。

## 公开流程、保存与冷开

[主HTTP](../tmp/r66-native-pre2-rate-rgb-20261030/c/http-r0/invoke/main-r0/report/result.json)completed=true，PID224692／13事件／3次作者动作，Revision1→2→3→4、Applied2／3／4；同Doc `c280331537856698471efe0c3a2c9be2`暖Scene1→2，Save1。十二工具复用R65／R45冻结输入，无新MPQ；旧地图不充当本轮Rate／RGB数值oracle。

[独立保存审计](../tmp/r66-native-pre2-rate-rgb-20261030/a/save-audit-r0.json)通过：26成员／8个普通对象／512B前缀，逻辑Written及普通成员正文ByteChanged仅W3E／WPM，`(attributes)`元数据另列，未独立重算其checksum；工具来源及执行见[构建](../tmp/r66-native-pre2-rate-rgb-20261030/root/save-audit-build-r0/summary.json)／[运行](../tmp/r66-native-pre2-rate-rgb-20261030/root/save-audit-run-r0/summary.json)。

[冷开](../tmp/r66-native-pre2-rate-rgb-20261030/c/http-r0/invoke/reopen-r0/report/result.json)completed=true，同EXE新PID253844／Doc `9835d351219a82954ba19cbc972db320`、Save0。根已看[暖恢复](../bin/0.17.40/acceptance/r66-main-r0/recovered.png)与[冷开](../bin/0.17.40/acceptance/r66-reopen-r0/cold.png)两PNG，不宣称暖冷同相位像素等价。

[主停止](../tmp/r66-native-pre2-rate-rgb-20261030/c/http-r0/stop/main-r0/summary.json)及[冷停止](../tmp/r66-native-pre2-rate-rgb-20261030/c/http-r0/stop/reopen-r0/summary.json)均controlled_stop、identityMatched／serviceSessionVerified=true，不是GUI正常Close或device-loss验收。

## 工具、清理与未验边界

根closure保留两处准备错误：r2首路径准备生成空文件、未执行Go，实际使用r2a；首次union的Mode变量冲突仅修只读聚合，无额外功能重跑。原件及实际准备路径见根收口的tooling记录。C仅字面量／文档源审，无Go／格式；最终类型由集中编译覆盖，[环境](../tmp/r66-native-pre2-rate-rgb-20261030/root/environment-r0/result.json)按实际所录off与目录范围，不冒逐子进程或cache全观测。

[tmp快照](../tmp/r66-native-pre2-rate-rgb-20261030/root/tmp-budget-r0.json)形成时10820810B／615件，低于128MiB，共享cache除外、非实时。[清理](../tmp/r66-native-pre2-rate-rgb-20261030/root/cleanup-r0.json)10候选227854246B保留，unattempted／删除0／未闭，审计工具另保；R51同类CreateProcess前自动审批blocked by policy的旧限制未重试／绕过，本轮无新增拒绝。

原libm末位／完整FP环境／NaN payload、环境／附件、正常GUI Close／device loss、完整原机配对视觉与KKWE真实编辑仍未验证；原已封报告／计划／表不回填。完整War3视觉目标active，KKWE未启动。
