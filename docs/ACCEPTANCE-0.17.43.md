# 0.17.43 限定验收：R69 Game二／三成员矩阵组

日期：2026-10-30。限定功能门已通过，GPU运行器r0后处理失败与原件保留，清理未闭。事实见[根验收原件](../tmp/r69-native-render-bridge-20261030/root/acceptance-facts-r0.json)，合同见[R69计划](R69-NATIVE-SMALL-GROUP-PLAN.md)，阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 改动与实际来源

Game合法N2／N3全部12字分别采用F(F(B+A)×0.5)与F(F(F(B+A)+C)×原字3eaaaaaa)，保成员次序／重复项及逐f32落点；不换double链、除3或最近三分之一。当前完整定义／逻辑source／冷suffix同期v7，NodePose v3、SharedKey／ABI、物理FX及N1／≥4／Legacy与原资格保持。

基线`806e8b25c569f4d590c958f74f1a44b5d72ca385`；31路径实现及实际CPU／race／GPU／产品源码均为`f465fcbabb3e5218002abec36f03427bc38d7136`，执行前后clean保持，无产品或测试修复。HTTP运行该产品；临时HTTP／审计源码按各工具原件另记，后置维护不替换实际来源。

[正式构建](../tmp/r69-native-render-bridge-20261030/root/product-build-r0/build-result.json)的[EXE](../bin/0.17.43/f465fcbabb3e5218002abec36f03427bc38d7136/r69-product-r0/terrain-studio-kaiju-v3-0.17.43.exe)为21290496B／UTC ticks639289567142915003，CLI／PE .43／AMD64。新表及三旧表按[事前冻结](../tmp/r69-native-render-bridge-20261030/root/input-freeze-r0.json)消费，未从got回填，旧表未复制或改写。

## CPU／race与实际GPU

| 门 | 实际结果 | 执行时间 |
|---|---|---:|
| [CPU r0](../tmp/r69-native-render-bridge-20261030/root/cpu-r0/summary.json) | 三包10主24直接子／34终态首轮通过 | 3.5836598秒 |
| [fresh race r0](../tmp/r69-native-render-bridge-20261030/root/race-r0/summary.json) | 同34终态首轮通过，无DATA RACE | 6.7973245秒 |
| [GPU原执行日志](../tmp/r69-native-render-bridge-20261030/root/gpu-r0/execute-render-gpu-r69.stdout.log) | 函数exit0、1 pass／0 fail／0 skip；同源两GEOS、1scene／1图像copy／六点全过 | 执行进程3.7573112秒 |

时间与编译分记，不相加为原机收益。CPU核真实N3两时点到单WORLD／palette、normal分路、页／push／run、暖恢复及旧flight；N2有限KGSC生成内部Inf只证可信CPU消费，不外推极端可见像素。

GPU的[真实回执](../bin/0.17.43/verification/r69-gpu-r0/group-small-receipt.json)与[图像](../bin/0.17.43/verification/r69-gpu-r0/group-small.png)为四差异点、共同红／背景绿两控制点，NativePixelGold=false。模型页沿同completion／tag／range实际buffer回读；camera不冒此能力，一次copy指图像。根已查看图像。

**[r0汇总](../tmp/r69-native-render-bridge-20261030/root/gpu-r0/summary.json)仍为ready=false／exit1**：后处理误取group-average文件名及20点守卫。[只读原件复核r1](../tmp/r69-native-render-bridge-20261030/root/gpu-artifact-review-r1.json)直接核原PASS、group-small回执及前后f465 clean，accepted=true；没有重跑GPU。[runner r1](../tmp/r69-native-render-bridge-20261030/root/run-related-r1.ps1)只改三字面并PS解析，未执行，不伪称r0整个入口首过。

## 公开流程、保存与冷开

[主HTTP](../tmp/r69-native-render-bridge-20261030/b/http-r0/invoke/main-r0/report/result.json)PID264760／17事件完成，三次作者Revision2／3／4及新帧、同Doc暖Scene1→2、Save1通过。原R45冻结地图与R68自动雾独立source表沿用，旧地图只承接线与生命周期，不作本轮N3数值gold。

[独立保存审计](../tmp/r69-native-render-bridge-20261030/b/save-audit-r0.json)通过：26成员／8个普通对象／512B前缀，逻辑Written和普通成员ByteChanged仅W3E／WPM；`(attributes)`元数据另列，未独立重算其checksum。作者与预期、原源和特殊尾保持匹配。

[冷开](../tmp/r69-native-render-bridge-20261030/b/http-r0/invoke/reopen-r0/report/result.json)同EXE新PID241064／6事件、Save0／newPIDColdCount1，Scene1／Env1回原自动source。根已查看[source](../bin/0.17.43/acceptance/r69-main-r0/source.png)、[暖恢复](../bin/0.17.43/acceptance/r69-main-r0/recovered.png)、[冷source](../bin/0.17.43/acceptance/r69-reopen-r0/cold.png)三张真实产品图，不作暖冷同相位像素等价。

[主停止](../tmp/r69-native-render-bridge-20261030/b/http-r0/stop/main-r0/summary.json)／[冷停止](../tmp/r69-native-render-bridge-20261030/b/http-r0/stop/reopen-r0/summary.json)均controlled_stop，identityMatched／serviceSessionVerified=true，不冒GUI正常Close或device-loss验收。

## 保留边界

A／B仅获准格式／PS解析，C仅字面量／文本静态；最终三包集中编译覆盖类型。Go off按[实际环境](../tmp/r69-native-render-bridge-20261030/root/environment-r0/result.json)范围使用，不外推逐子进程或cache全面观察。shader／14SPV未改、未重编，其[R67证据](ACCEPTANCE-0.17.41.md)保持.41／5027410原来源，不冒本轮雾矩阵复验。

[tmp快照](../tmp/r69-native-render-bridge-20261030/root/tmp-budget-r0.json)形成时13262437B／12.648MiB／341件，低于128MiB，共享cache除外且非实时；清理未尝试、删除0，R51旧自动审批拒清不重试，无新增拒绝。

仅闭本轮合法N2／3及当前真实消费者／v7身份；未做原机配对像素、完整FP／NaN payload、完整动态DNC／天气／附件或全视觉验收。新交独立DNC动画RGB逐f32叶与完整显式Native天气消费者进入后继设计，不再等待旧天气四叶；当前不预授其产品。完整目标active、未完成，KKWE未启动。
