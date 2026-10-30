# 0.17.42 限定验收：R68自动TerrainZFog来源

日期：2026-10-30。限定验收通过，清理未闭；实际事实见[根验收原件](../tmp/r68-native-terrain-fog-source-20261030/root/acceptance-facts-r0.json)，合同见[R68计划](R68-NATIVE-TERRAIN-FOG-SOURCE-PLAN.md)，阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 改动、来源与范围

sceneimport冷构造读取七个具名候选，按map／可达campaign／MiscGame／基础PROFILE逐键选择五值，Color四int32各取低byte，Style按有符号余数映射。五键必须有实际来源，高层坏值不回退；W3I雾声明不作Game来源。自动初始Table沿默认设置且支持像素雾的配置，公共零值Vertex不变，不查询注册表或增加cap前检。

基线`c6c9111aa6ec0c1ad40f79f43b4c2d98870ba96a`；13路径实现为`d4200eb85176c8ab8a5bfd005fe133587e9e1202`。CPU／race r0来自该clean源；修复短集实际为d420加当时未提交的两test前置补丁，不能回填为未来提交来源。Fog产品、原断言和数值expected未因修复改变。

[正式构建](../tmp/r68-native-terrain-fog-source-20261030/root/product-build-r0/build-result.json)及HTTP始终使用d420产品，无产品修复或因test重建。[EXE](../bin/0.17.42/d4200eb85176c8ab8a5bfd005fe133587e9e1202/r68-product-r0/terrain-studio-kaiju-v3-0.17.42.exe)为21289984B／UTC ticks639289467619427734，CLI／PE .42／AMD64；临时HTTP／审计工具分别来自本轮b/http-r0与b/save-audit-source-r0，不冒产品提交中的源码。

[原资源读取](../tmp/r68-native-terrain-fog-source-20261030/root/source-input-r0/result.json)为六份存在、campaign缺失，仅Game War3Patch.mpq的UI/MiscData含TerrainZFog；[事前独立expected](../tmp/r68-native-terrain-fog-source-20261030/root/native-fog-expected-r0.json)手写Linear／Table、Start3000／End5000／Density0.5／RGB0，未调用新helper生成want。实际资产无base4目标键冲突；任意同键冲突仍按项目mergeINI后载覆盖，原生胜出未证。

## CPU／race与夹具前置修复

固定sceneimport一包一组5主4直接子／9终态；R9仅主body，不执行41点位置子门。[逐终态最新并集](../tmp/r68-native-terrain-fog-source-20261030/root/cpu-race-union-r0.json)每模式为r0七项＋R8 r1一项＋R9 r2一项，**不是首轮全过，也不是修后整组9重跑**。

| 批次 | CPU／race实际结果与执行秒数 |
|---|---|
| r0，d420 clean | [CPU](../tmp/r68-native-terrain-fog-source-20261030/root/runs/r68-cpu-r0/summary.json)／[race](../tmp/r68-native-terrain-fog-source-20261030/root/runs/r68-race-r0/summary.json)各7／9通过，1.8774059／2.4435097秒；新主四子与FixedDNC／FogLUT保此来源。 |
| repair-r1，d420＋[两test补丁](../tmp/r68-native-terrain-fog-source-20261030/root/repair-input-r1.diff) | [CPU](../tmp/r68-native-terrain-fog-source-20261030/root/runs/r68-cpu-repair-r1/summary.json)／[race](../tmp/r68-native-terrain-fog-source-20261030/root/runs/r68-race-repair-r1/summary.json)仅两旧主：R8通过，R9失败，1.941756／1.7301957秒。 |
| repair-r2，d420＋[最终两test补丁](../tmp/r68-native-terrain-fog-source-20261030/root/repair-input-r2.diff) | [CPU](../tmp/r68-native-terrain-fog-source-20261030/root/runs/r68-cpu-repair-r2/summary.json)／[race](../tmp/r68-native-terrain-fog-source-20261030/root/runs/r68-race-repair-r2/summary.json)仅R9主body各1终态通过，1.4859305／2.5327626秒。 |

R8原旧主漏将冷Prepare的Native根绑定doc，作者修改后同Doc恢复被真实接纳门拒绝；补正式宿主同版BindNativePoints前置。R9公开Native入口实际读取BAD!的Replaceable11纹理行，原SLK缺行；r1全局补行又改变前半局部冷管线，首断言失败，尚未到公开入口。r2恢复r9ColdFiles原表，仅在首段原断言之后给后半公开doc完整行。palette／模型／纹理／原断言及expected均未改，原失败保留；七个已过项及R8通过项未重跑。race无DATA RACE，执行时间与编译分记，不相加为原机收益。

## 真实产品、保存与冷开

[主HTTP](../tmp/r68-native-terrain-fog-source-20261030/b/http-r0/invoke/main-r0/report/result.json)首次通过，PID259664／17事件／三次作者Revision2／3／4。自动源Env1的[source图](../bin/0.17.42/acceptance/r68-main-r0/source.png)实际token43／sample178／submission43且完成、呈现；原相机未改。随后显示覆盖、同值Noop、无效Fog＋ShowBlight原子拒绝及有效组合Env3通过，作者新帧和同Doc暖Scene1→2保覆盖、Save1。

[独立保存审计](../tmp/r68-native-terrain-fog-source-20261030/b/save-audit-r0.json)首次通过：26成员／8个普通对象／512B前缀，逻辑Written及普通成员正文ByteChanged仅W3E／WPM；`(attributes)`元数据另列，未独立重算其checksum，作者／内容／原源保持匹配。显示override不写Misc／W3I。

[冷开](../tmp/r68-native-terrain-fog-source-20261030/b/http-r0/invoke/reopen-r0/report/result.json)首次通过，同EXE新PID238992／6事件／Save0，Env1重新构造Linear／Table、3000／5000／0.5／黑色，未保运行覆盖。根已查看[暖覆盖](../bin/0.17.42/acceptance/r68-main-r0/recovered.png)及[冷source](../bin/0.17.42/acceptance/r68-reopen-r0/cold.png)，三张HTTP图均有真实GPU完成，不作暖冷同相位像素等价。

[主停止](../tmp/r68-native-terrain-fog-source-20261030/b/http-r0/stop/main-r0/summary.json)／[冷停止](../tmp/r68-native-terrain-fog-source-20261030/b/http-r0/stop/reopen-r0/summary.json)均controlled_stop、identityMatched／serviceSessionVerified=true，不冒GUI正常Close或device-loss验收。

## 保留边界

renderer／shader未改，本轮没有新增独立GPU数值矩阵；[R67三图20检查](ACCEPTANCE-0.17.41.md)只保.41／5027410原来源。HTTP三图证明本轮真实source与公开生命周期，不是原机配对金图。实际Go off及格式／集中编译按本轮回执范围使用，不外推所有子进程或cache已全面观察。

[tmp快照](../tmp/r68-native-terrain-fog-source-20261030/root/tmp-budget-r0.json)为11178943B／10.661MiB／538件，低于128MiB，共享cache除外且非实时；清理未尝试、删除0，旧R51自动审批拒绝不重试，无新增拒绝。

普通独立w3x及当前无冲突资产范围通过；任意base4冲突、外层campaign容器挂载、JASS运行、注册表覆盖／旧设备例外、完整DNC／附件和原机配对视觉仍未验。原libm／FP／NaN payload边界保持；完整目标active、未完成，KKWE未启动，现行资料边界见[R17本轮入账](R17-EXISTING-EVIDENCE-INTAKE.md#2026-10-30-r68自动雾来源限定验收)。
