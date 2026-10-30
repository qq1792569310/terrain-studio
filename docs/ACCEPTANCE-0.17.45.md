# 0.17.45 限定验收：R71 Native天气视觉消费者

日期：2026-10-31。限定CPU／race／GPU及真实资源、作者、暖恢复、保存冷重放门已收齐；经历修复，非整组首过。合同见[R71计划](R71-NATIVE-WEATHER-PLAN.md)，当前阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)，维护范围见[七文件授权](../tmp/r71-native-weather-20261030/root/acceptance-document-grant-r0.json)。

## 改动与实际来源

新增显式有序Add／Enable／Remove／Host视觉消费：真实Weather.slk／纹理、512格共享与末引用退休、两随机流、完整粒子／头尾、独立draw、局部视觉高度重基和完整暖checkpoint。沿现HTTP／MCP队列及Simulation身份，不新增地图天气writer、JASS事件producer或第二时钟；nil与0、ManagerGate与单实例Enable分开。

56路径实现检查点为`1136bac89fad436151997cc3483e1c1ac6bb48cb`，后续修复保存为`2be3c094281bded1423325eb553243b22437b203`／`e4d685c0cc56b5156f5d22d546ecf749aad339a9`／`2dcf43e7893aa543ff60a0d51f5950e6cb2595f8`。实际产品及成功HTTP来自最后一项clean源；CPU／race逐项保各自形成时源码和工作树，GPU保2be3c09来源，不回填为最终整组重跑。

[正式构建r2](../tmp/r71-native-weather-20261030/root/product-build-r2/build-result.json)的[EXE](../bin/0.17.45/2dcf43e7893aa543ff60a0d51f5950e6cb2595f8/r71-product-r2/terrain-studio-kaiju-v3-0.17.45.exe)为21530624B／UTC ticks639289742463592392，CLI／PE .45／AMD64。新增本报告后本轮总写集57路径；维护提交不替代实际产品来源。

## 分层验证与原失败

固定集合仍为五包15主15直接子／30终态。最新有效集合如下，父主按最后定向结果更新，不重复计算旧父主或把各次时间相加：

| 门 | 最新有效来源 |
|---|---|
| CPU 30 | [cpu-r2](../tmp/r71-native-weather-20261030/root/cpu-r2/summary.json)其余24项＋[cpu-app-r6](../tmp/r71-native-weather-20261030/root/cpu-app-r6/summary.json)四个非ordered子＋[cpu-app-r7](../tmp/r71-native-weather-20261030/root/cpu-app-r7/summary.json)ordered子及父主两项 |
| fresh race 30 | [race-r1](../tmp/r71-native-weather-20261030/root/race-r1/summary.json)其余24项＋[race-app-r3](../tmp/r71-native-weather-20261030/root/race-app-r3/summary.json)四个非ordered子＋[race-app-r4](../tmp/r71-native-weather-20261030/root/race-app-r4/summary.json)ordered子及父主两项；无DATA RACE |
| 独立GPU | [gpu-r1](../tmp/r71-native-weather-20261030/root/gpu-r1/summary.json)，2be3c09来源，一主／两scene／三图像copy／13检查全过，执行2.4816746秒，编译另计 |

[CPU r0](../tmp/r71-native-weather-20261030/root/cpu-r0/summary.json)编译失败、0函数；[r1](../tmp/r71-native-weather-20261030/root/cpu-r1/summary.json)18／30、r2为28／30。新app夹具先缺完整雾五键，高度子又缺完整Topology资源／真实M前置及nil／0发布区分；[height-r3](../tmp/r71-native-weather-20261030/root/cpu-height-r3/summary.json)仍失败，[height-r4](../tmp/r71-native-weather-20261030/root/cpu-height-r4/summary.json)两项通过，真实point20为coldZ0／DeferredZ0／M后Z25。原失败、修补和数值期望均保留，未把资源缺口改成产品默认。 同轮另修齐实际产品Clone的nil／空slice与len／cap保留及独立buffer复制，并按原合同适配旧matrix、矩形槽及公开TerrainPolicy夹具。

[race-r0](../tmp/r71-native-weather-20261030/root/race-r0/summary.json)误替R67旧表路径，未编译／运行函数；[cpu-app-r5](../tmp/r71-native-weather-20261030/root/cpu-app-r5/summary.json)／[race-app-r2](../tmp/r71-native-weather-20261030/root/race-app-r2/summary.json)漏绑定R71表，读表前置失败。原件保留，之后仅定向受影响项。

[GPU r0](../tmp/r71-native-weather-20261030/root/gpu-r0/summary.json)为10／13。A／B／根首审漏核后绘Tail覆盖Snow-head控点；[r1冻结](../tmp/r71-native-weather-20261030/root/input-freeze-r1.json)仅将三图该点Y130改138并同步独立几何proof，源、几何、颜色及容差未改，原[r0表与审阅](../tmp/r71-native-weather-20261030/root/input-freeze-r0.json)保留。r1仍按独立几何计算预期，不从got回填颜色；NativePixelGold=false。后续仅改app宿主，未重跑或改写GPU来源。

## 实际HTTP、保存与冷重放

[main-r0失败](../tmp/r71-native-weather-20261030/b/http-r0/invoke/main-r0/report/failure.json)首Add报CAS冲突，各内部比较项未记录，不能声称实测命中唯一分项。源审及受控回归闭合了合法在途M误拒路径：保Doc／作者／generation／实例／Simulation与当前needs，允许M单调前进；首次未接纳空scope按当前视觉根及原seed重建，已接纳系统不重建。[main-r1失败](../tmp/r71-native-weather-20261030/b/http-r0/invoke/main-r1/report/failure.json)已state_accepted 6→7、Handle1，随后缺SetModelState导致新帧拒绝；现于逻辑接纳后发布共同Sim，错误保状态、不重放，未放宽renderer守卫。

[主main-r2](../tmp/r71-native-weather-20261030/b/http-r0/invoke/main-r2/report/result.json)PID267872／29事件完成。原R45地图与真实客户端RAlr／SNls经实际资源链，覆盖共享Add、Enable、显式Host、gate隐藏／重现、Remove，12粒保留至雨末引用退出后余雪2；作者Revision2／3／4及新帧、同Doc暖Scene1→2与Save1通过。实际来源准备见[资源原件](../tmp/r71-native-weather-20261030/root/native-weather-selected-r0.json)，合成GPU表不冒客户端原件。

[独立保存审计](../tmp/r71-native-weather-20261030/b/save-audit-r0.json)passed：26成员／8个普通对象／512B前缀，logical Written与普通正文ByteChanged均仅W3E／WPM；`(attributes)`元数据另列，未独立重算其checksum。W3I／W3R／天气资源无新增运行态写入。

[reopen-r0](../tmp/r71-native-weather-20261030/b/http-r0/invoke/reopen-r0/report/result.json)同EXE新PID265140／18事件完成，冷首次Initialized=false／ManagerCreated=false，随后明确重放外部天气输入，newPIDColdCount1／Save0。最终保存地形上的冷重放是独立起点，不声称与暖粒子同相位或像素等价。

[四次严格Stop](../tmp/r71-native-weather-20261030/root/http-image-review-r0.json)均controlled_stop、identityMatched／serviceSessionVerified=true：[main-r0](../tmp/r71-native-weather-20261030/b/http-r0/stop/main-r0/summary.json)、[main-r1](../tmp/r71-native-weather-20261030/b/http-r0/stop/main-r1/summary.json)、[main-r2](../tmp/r71-native-weather-20261030/b/http-r0/stop/main-r2/summary.json)、[reopen](../tmp/r71-native-weather-20261030/b/http-r0/stop/reopen-r0/summary.json)。main-r1／r2虽同PID267872，创建身份分别134378507145349766／134378510838789989，属于两个启动实例；不冒GUI Close／device-loss。

根已逐张查看[GPU三图](../tmp/r71-native-weather-20261030/root/gpu-image-review-r1.json)及[HTTP五图](../tmp/r71-native-weather-20261030/root/http-image-review-r0.json)，共8图。source／cold用自动雾，主天气／暖恢复用原FOG_COMBINED蓝雾，少量雨雪可见；肉眼核对不代替原机配对gold。

## 保留边界

Go off与必要格式／源码复核按[实际环境](../tmp/r71-native-weather-20261030/root/environment-r0/result.json)及各回执范围记录，最终集中编译覆盖类型；未变shader／SPV未重编，不冒旧雾GPU重验或全cache观察。tmp计划上限128MiB、共享cache除外；删除0、清理未闭，R51旧拒清不重试，不记本轮新拒绝或据此全局停工。

本轮闭合显式Native输入的天气视觉消费者；不等同自动JASS事件来源、完整动态DNC／附件、原FP／NaN payload、所有原机设备或逐帧配对视觉。完整目标继续推进、未完成，KKWE未启动。
