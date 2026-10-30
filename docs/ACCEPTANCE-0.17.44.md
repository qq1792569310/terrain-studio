# 0.17.44 限定验收：R70 Game DNC动画RGB

日期：2026-10-30。本轮限定门全部首轮通过，无产品、测试或运行器修复；清理未闭。事实见[根验收原件](../tmp/r70-native-dnc-color-20261030/root/acceptance-facts-r0.json)，合同见[R70计划](R70-NATIVE-DNC-COLOR-PLAN.md)，阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 改动与实际来源

新增同签名Game颜色入口，仅将77EFE0动画六通道按原比较后F(F(v×255)+512)量化；原SampleLightColor保KKWE／x87语义。正式Prepare两DNC槽明确选Game，旧sampleDNC仍为Legacy薄入口；原静态RGB、动画BGR、强度、取样／时基／方向／资格保持，不借EditorProfile猜域，不升node v8／ABI／source轴或修改renderer／shader。

基线`3c79a57d1ad77fe1eb884559488ad294528a6c71`；14路径实现、CPU／race／GPU及正式产品源码均为`64d9eb715604ccf633b5f4e2f37d27b534f45585`，执行前后clean保持。HTTP运行该产品，临时HTTP／审计工具按各自实源回执另记；后置维护不替换实际来源。

[正式构建](../tmp/r70-native-dnc-color-20261030/root/product-build-r0/build-result.json)的[EXE](../bin/0.17.44/64d9eb715604ccf633b5f4e2f37d27b534f45585/r70-product-r0/terrain-studio-kaiju-v3-0.17.44.exe)为21292544B／UTC ticks639289602312189577，CLI／PE .44／AMD64。[唯一独立表](../tmp/r70-native-dnc-color-20261030/b/gpu-expected-r0.json)按[事前冻结](../tmp/r70-native-dnc-color-20261030/root/input-freeze-r0.json)消费；两真实MDL、颜色位字与控点未由got回填。

## 分层验证

| 门 | 实际结果 | 执行时间 |
|---|---|---:|
| [CPU r0](../tmp/r70-native-dnc-color-20261030/root/cpu-r0/summary.json) | 三包5主6直接子／11终态首轮通过 | 3.0645639秒 |
| [fresh race r0](../tmp/r70-native-dnc-color-20261030/root/race-r0/summary.json) | 同11终态首轮通过，无DATA RACE | 6.1775529秒 |
| [GPU r0](../tmp/r70-native-dnc-color-20261030/root/gpu-r0/summary.json) | 函数与运行器均首轮exit0，1scene／1图像copy／三点全过 | 2.6226212秒 |

编译另计，时间不相加为原机收益。A核边界字／六通道／原比较及旧域负控；C以同两源经真实MPQ／ReadOpenRules／公开Prepare、同Doc恢复／新Doc冷建核两槽Env和资源身份。旧r1静态／Legacy直接主保持，无旧want修订。

B独立从同源MDL解析、FixedDNCPose和实际Game采样返回值送Environment；这条GPU路径未调用C私有导入，也未把expected直接赋给环境。[回执](../bin/0.17.44/verification/r70-gpu-r0/dnc-color-receipt.json)与[图像](../bin/0.17.44/verification/r70-gpu-r0/dnc-color.png)核Terrain[195,65,0]／Unit[0,195,130]两差异点和Unshaded白控，容差[1,1,1,0]，NativePixelGold=false。模型页合法buffer观察与地表真实像素／绑定分层，camera不冒GPU字节回读；根已查看图像。

## 公开流程、保存与冷开

[主HTTP](../tmp/r70-native-dnc-color-20261030/b/http-r0/invoke/main-r0/report/result.json)PID247160／17事件完成，三次作者Revision2／3／4及新帧、同Doc暖Scene1→2、Save1通过。原R69工具／冻结地图复用，自动雾仍为Linear／Table、3000／5000／0.5／黑；R68雾表保原来源。该原图无本轮区别单键，只承接线与生命周期，不冒颜色65确值gold。

[独立保存审计](../tmp/r70-native-dnc-color-20261030/b/save-audit-r0.json)首轮通过：26成员／8个普通对象／512B前缀，逻辑Written及普通成员ByteChanged仅W3E／WPM；`(attributes)`元数据另列，未独立重算checksum。作者／保存内容／原源及特殊尾保持匹配，未新增DNC或运行数据writer。

[冷开](../tmp/r70-native-dnc-color-20261030/b/http-r0/invoke/reopen-r0/report/result.json)同EXE新PID239860／6事件、newPIDColdCount1／Save0，Scene1／Env1回原自动source。根已查看[source](../bin/0.17.44/acceptance/r70-main-r0/source.png)、[暖恢复](../bin/0.17.44/acceptance/r70-main-r0/recovered.png)、[冷source](../bin/0.17.44/acceptance/r70-reopen-r0/cold.png)三张真实产品图，不作暖冷同相位像素等价。

[主停止](../tmp/r70-native-dnc-color-20261030/b/http-r0/stop/main-r0/summary.json)／[冷停止](../tmp/r70-native-dnc-color-20261030/b/http-r0/stop/reopen-r0/summary.json)均controlled_stop，identityMatched／serviceSessionVerified=true；不冒GUI正常Close或device-loss验收。

## 保留边界

owner仅必要格式／PS解析，C两Go一次格式见[静态回执](../tmp/r70-native-dnc-color-20261030/c/static-r0/result.json)；最终集中编译覆盖类型。Go off按[实际环境](../tmp/r70-native-dnc-color-20261030/root/environment-r0/result.json)范围使用，不外推所有子进程或cache全面观察。shader／14SPV／布局未变、未重编，旧雾GPU证据保原来源，不冒本轮重验。

根事实的tmp形成时快照为11423388B／10.894MiB／336件，低于128MiB，共享cache除外且非实时；清理未尝试、删除0，R51旧自动审批拒清不重试，无新增拒绝。

只闭固定可达Game动画量化叶及当前资源／renderer消费，不冒完整动态DNC属性0同实例时基、天气／附件、FP／NaN payload或原机配对视觉。R71完整Native天气仍只tmp设计，未授产品；完整目标继续推进、未完成，KKWE未启动。
