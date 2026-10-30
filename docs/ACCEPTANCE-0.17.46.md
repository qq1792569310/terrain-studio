# 0.17.46 限定验收：雾INI与Game材质输入消费

2026-10-31。按[九文档授权](../tmp/r72-native-input-consumption-20261031/root/acceptance-document-grant-r0.json)收口；[R72合同](R72-NATIVE-INPUT-CONSUMPTION-PLAN.md)与实际阶段分开，进度只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。原18路径加本报告共19路径，完整视觉未完成，KKWE未启动。

## 实际改动与来源

雾INI在共用行解析中保引号感知token链，普通读者不再先拒合法Fog重复；base4按文件序追加，标量取0、Color取0..3，短首行可续满，高层逐key胜出整链、不跨层补值。其它节原冲突／坏值政策保持。Game普通材质准入交既有Filter default0／实际Shading消费者，原始全DWORD及来源身份不归一化；Legacy三门、Unshaded bit0、父RenderMode／RIBB门保持。无新API／clock／writer／身份版本或shader改动。

实际产品与GPU来自`b4322a1dd1e114e4a6ea87247bcd74ad234e2c4f` clean；[正式构建](../tmp/r72-native-input-consumption-20261031/root/product-build-r0/build-result.json)CLI／PE .46／AMD64，21532672B／UTC ticks639289873054485998。后续仅一行测试SLK输入修复，产品无修复／未重建；维护提交不替换该来源。

## 固定验证与原失败

固定两包三组、五主六直接子／11终态，CPU与fresh race最新有效集合各为原9＋定向2，非整组首过或一次最终全跑：

| 门 | 原件与实际范围 |
|---|---|
| CPU | [r0](../tmp/r72-native-input-consumption-20261031/root/cpu-r0/summary.json)9／11；[target-r1](../tmp/r72-native-input-consumption-20261031/root/cpu-target-r1/summary.json)仅`game_material_raw_identity_and_scope`及父主2／2，sourcePreserved=true |
| fresh race | [r0](../tmp/r72-native-input-consumption-20261031/root/race-r0/summary.json)9／11；[target-r1](../tmp/r72-native-input-consumption-20261031/root/race-target-r1/summary.json)同2／2，sourcePreserved=true |
| 独立GPU | [整个入口r0](../tmp/r72-native-input-consumption-20261031/root/gpu-r0/summary.json)首过：1scene／1图像copy／5检查，执行3.5814022秒，编译另计 |

r0唯一失败子及其父发生在公开Prepare前：测试SLK的`r2SLK`用Go `%q`把反斜线写成双反斜线，SLK读侧不解Go转义，原路径校验正确拒绝。只将file输入改为合法`R16/plain.mdx`；独立MDX／三纹理、数值预期与产品未改，见[修复回执](../tmp/r72-native-input-consumption-20261031/c/slk-fixture-repair-r1.json)。r1实际为b4322a1加未提交测试修订，sourcePreserved表示该次执行前后保持，不冒b4322a1 clean；原9项及GPU未重跑，原失败保留。

[独立表](../tmp/r72-native-input-consumption-20261031/b/gpu-expected-r0.json)仍12034B／UTC ticks639289862592176268，未从got回填。五点承default7／0等价、4／3同槽及背景，非五个新旧差异点或原机gold。[深度数学更正r1](../tmp/r72-native-input-consumption-20261031/root/depth-order-correction-r1.json)区分逐次V→P与实际预合VP的1ULP差，不改表／像素／深度序，不重跑GPU，也不冒D16回读。

## 真实输入、作者、保存与冷开

复用旧原包侧车的[构建](../tmp/r72-native-input-consumption-20261031/root/input-tool-build-r0/summary.json)／[执行](../tmp/r72-native-input-consumption-20261031/root/input-tool-run-r0/summary.json)及[A输入生成](../tmp/r72-native-input-consumption-20261031/a/input-generation-r0.json)／[事前独立审计](../tmp/r72-native-input-consumption-20261031/a/input-audit-before-r0.json)均通过。派生图142114B，仍26成员／8普通对象／512B前缀：只改R008两低字节及原Misc追加，原地图／旧表不覆盖。

[main-r0](../tmp/r72-native-input-consumption-20261031/b/http-r0/invoke/main-r0/report/result.json)PID265576／17事件完成；作者Revision2／3／4及新帧、Fog控制、同Doc暖Scene2／Save1通过。Fog层优先由真实r8 CPU资源差值承证；HTTP新Fog数值与原UI相同，只证真实入口／新帧与生命周期，不冒来源差异像素gold。

[保存独立审计](../tmp/r72-native-input-consumption-20261031/a/save-audit-r0.json)passed：26／8／512，logical Written与普通正文ByteChanged均仅W3E／WPM；attributes元数据单列，未独立重算checksum。MDX／Misc在保存副本中等于本轮派生输入的完整字节，不把输入已派生写成原R45模型未改。

[reopen-r0](../tmp/r72-native-input-consumption-20261031/b/http-r0/invoke/reopen-r0/report/result.json)同EXE新PID249864／6事件完成、Save0，自动source冷回，运行显示覆盖不写作者；暖冷不冒同相位像素等价。[主Stop](../tmp/r72-native-input-consumption-20261031/b/http-r0/stop/main-r0/summary.json)与[冷Stop](../tmp/r72-native-input-consumption-20261031/b/http-r0/stop/reopen-r0/summary.json)均controlled_stop、identityMatched／serviceSessionVerified=true，不冒GUI Close或device-loss。

根已看[GPU一图](../tmp/r72-native-input-consumption-20261031/root/gpu-image-review-r0.json)及[HTTP三图](../tmp/r72-native-input-consumption-20261031/root/http-image-review-r0.json)，共四图；目视核对不代替原机配对像素。

## 保留边界

源审前B已修版本escaped-regex；环境r0辅助work已存在而明确拒覆盖，原件保留，[r1实际off](../tmp/r72-native-input-consumption-20261031/root/environment-r1/result.json)有效，未造成产品修复或额外功能重跑。格式／语法及集中编译按各原件范围，不冒全cache观察；renderer／shader／SPV不改，旧雾／天气矩阵未重跑。

tmp计划上限128MiB、共享cache除外；本次不重作统计，清理未尝试／删除0，R51旧拒清不重试、不记新增拒绝。动态DNC采样一跳、PREM／局部灯／同附件child、父RenderMode未闭行为、完整原机视觉等仍按R17具名边界保留，不作本轮已闭输入的共同前置。完整目标继续推进、未完成，KKWE未启动。
