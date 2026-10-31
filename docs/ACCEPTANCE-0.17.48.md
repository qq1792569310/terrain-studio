# 0.17.48 限定验收：Game普通模型准入与MDL材质词

2026-10-31。[R74合同](R74-MODEL-COVERAGE-PLAN.md)的限定门已通过，原件汇总见[根最终核对](../tmp/r74-native-parity-20261031/root/final-verification-r0.json)，阶段只见[唯一施工表](CONSTRUCTION-PLAN.md#当前状态)。本轮解除部分Game普通模型的整件拒载；单位／物品真实输入和多类效果仍待补，全面覆盖与整体视觉目标未完成，KKWE真实编辑未启动。

## 实际改动与构建来源

sceneimport与renderer在明确Game普通材质域接受父RenderMode原uint32，保留原字及来源身份，Legacy父／层资格不变。MDL增加Material Unfogged=4、Layer WrapWidth=4／WrapHeight=8，仍只写对应原word；不映射父位到层、雾、灯、blend或排序，也不猜Layer Wrap采样。既有Unshaded、Layer Unfogged、Bitmap Wrap与其它消费者分域，shader／SPV／FX排序未改，无新API／writer／身份版本或替身几何。

实际实现、CPU／race／GPU和[正式构建](../tmp/r74-native-parity-20261031/root/product-build-r0/build-result.json)来源均为`535a5e8fb286b2635375e784af3fe62a1917dd6a` clean。EXE为`bin/0.17.48/535a5e8fb286b2635375e784af3fe62a1917dd6a/r74-product-r0/terrain-studio-kaiju-v3-0.17.48.exe`，21614080B／UTC ticks639290182088239551，CLI／PE／RC 0.17.48，AMD64／PE32+。各集中运行前后源码保持，构建选源按路径／大小／mtime核对，requested／actual go-work相同；后续验收维护提交不替换实际构建来源，不计算文件hash。

构建实际argv为`build -trimpath -buildvcs=false -ldflags "-linkmode=external -s -w -H=windowsgui" -o bin/0.17.48/verification/r74-product-r0/terrain-studio.compiled.exe ./bin/0.17.48/verification/r74-product-r0/main-package`；工具绝对路径、主包／RC与选源原件保上述build-result。

## 固定CPU／race与GPU

按[最终直接选择r2](../tmp/r74-native-parity-20261031/root/direct-validation-addendum-r2.json)，三包七组、8父主／8直接子／16终态，CPU及fresh race均首次通过、exit0，无失败／修复重跑。R3／R6父2／3旧Game拒绝断言按新合同改正例；R6 Sphere原调用是Game、旧拒断言在R72后失效，本次明确改为Legacy负控并加入该一子，不能称旧调用本来Legacy。未整跑旧R6或无关矩阵。

| 门 | 实际结果及原件 |
|---|---|
| CPU | [r74-cpu-r0](../tmp/r74-native-parity-20261031/root/runs/r74-cpu-r0/summary.json)：16／16，actualTestsExecuted=true，函数6.2924604秒 |
| fresh race | [r74-race-r0](../tmp/r74-native-parity-20261031/root/runs/r74-race-r0/summary.json)：同16／16，函数13.847167秒 |
| 独立GPU | [r74-gpu-r0](../tmp/r74-native-parity-20261031/root/runs/r74-gpu-r0/summary.json)：`TestR74GameModelCoverageGPU`首过，actualGPUExecuted=true，1scene／1copy／5点，函数3.3154469秒 |

各模式每包实际`go test -c -o`一次，race另带`-race`；随后`go tool test2json -t -p`执行冻结test.exe，`-test.count=1`，按七组精确`-test.run`及剩余timeout运行。完整逐条argv／日志／实际off环境在各summary的commands／runs中；编译另计，不与函数时间混算。覆盖完整MDL词桥、真实MPQ公开Prepare／Ready／冷收据／同源恢复、Game原word及高位准入、Legacy负控与同帧四run／纹理／push。

[唯一事前表](../tmp/r74-native-parity-20261031/b/gpu-expected-r0.json)保持6597B／UTC ticks639290167683840380，未从got回填。两份真实MDL／白TGA经实际Game编译／节点采样到同帧draw；[GPU回执](../bin/0.17.48/verification/r74-gpu-r0/model-coverage-receipt.json)记录：

| 消费者及像素 | 事前RGBA | 实际RGBA |
|---|---|---|
| 父0／3f受光层 `(256,112)`／`(128,112)` | `[26,51,102,255]` | 均`[25,51,102,255]` |
| 父0／3f Unshaded层 `(256,240)`／`(128,240)` | `[128,128,128,255]` | 均`[127,127,127,255]` |
| 地表 `(64,400)` | `[9,77,13,255]` | `[9,77,13,255]` |

均在原容差`[1,1,1,0]`内，原预期保持。线性黑雾与非白Unit ambient区分受光／Unshaded及父位错误下放；NativePixelGold=false，不冒原机逐像素相同。

## 真实资源、作者、暖恢复及保存冷开

[输入生成](../tmp/r74-native-parity-20261031/a/input-generation-r0.json)与[运行前独立审计](../tmp/r74-native-parity-20261031/a/input-audit-before-r0.json)均passed。依[输入补授r1](../tmp/r74-native-parity-20261031/root/http-input-addendum-r1.json)，派生图154658B，仍29成员＝27正文＋2内部／8普通对象／512B前缀；相对.47只改R006 `R16/mixed0.mdx`（2536B）及R008 `R16/plain0.mdx`（2092B）的全部MTLS父word为3f，其余字节／长度／几何／轨道／纹理／FX／摆放保持。R005仍是game来源NagaBirth.MDX的原源对照，不在地图成员内；未写game、SLK／W3D或新增listfile成员。母本与旧gold保持。

[main-r0](../tmp/r74-native-parity-20261031/b/http-r0/invoke/main-r0/report/result.json)PID264976／Doc`f5b491676329202739bf33b9aabb4017`，13事件完成、Save1；两改位源及原game对照实际Ready，保主mesh与现PRE2／RIBB共同生命周期。公开Stamp／Undo／Redo分别得到Revision2／3／4及sample173／217／259完成新帧；同Doc暖恢复Scene1→2，Revision4、来源与现时钟保持。

同r0 EXE的[reopen-r0](../tmp/r74-native-parity-20261031/b/http-r0/invoke/reopen-r0/report/result.json)新PID210120／新Doc`685d383912db50b49fc9e5f8c9742c0f`，6事件完成、Save0。两次实际命令见[主command](../tmp/r74-native-parity-20261031/b/http-r0/invoke/main-r0/command.json)及[冷command](../tmp/r74-native-parity-20261031/b/http-r0/invoke/reopen-r0/command.json)：使用记录的python执行本轮复用run.py，分别`--mode main`／`reopen`，绑定冻结fixture／独立audit／既有静态expected；冷开另绑定主结果／Stop与Save审计，均exit0。HTTP未公开回读逐层父字，源改位由独立审计、真实run由CPU／GPU分层承证，不冒HTTP使用两份GPU MDL。

Save副本154815B，[独立审计](../tmp/r74-native-parity-20261031/a/save-audit-r0.json)passed：logicalWritten与正文byteChanged均仅W3E／WPM；两改位MDX完整保留，全部保存正文与独立expected一致，DOO及512B前缀／特殊尾保持。metadataByteChanged仅`(attributes)`，只消费布局字段，不独立重算checksum。主／冷[严格Stop](../tmp/r74-native-parity-20261031/b/http-r0/stop/r74-main-r0/summary.json)、[Stop](../tmp/r74-native-parity-20261031/b/http-r0/stop/r74-reopen-r0/summary.json)均controlled_stop、identityMatched／serviceSessionVerified=true，不冒正常GUI Close或device-loss。

根已逐看[GPU图](../bin/0.17.48/verification/r74-gpu-r0/model-coverage.png)及HTTP的[source](../bin/0.17.48/acceptance/r74-main-r0/source.png)、[recovered](../bin/0.17.48/acceptance/r74-main-r0/recovered.png)、[reopened](../bin/0.17.48/acceptance/r74-reopen-r0/reopened.png)，共四图，复核见最终核对原件。HTTP黑色场景继承实际源雾，证明本轮真实入口／新帧／生命周期及保存冷开，不能称广泛视觉验收；截图后统计也不冒截图同sample逐对象证明。

## 未验边界与后继覆盖

本轮没有失败／修复重跑，运行前R005来源及Sphere选择更正不是运行失败。未跑整仓／FW／无关旧矩阵、旧DNC小时playing／Fog控制大组、原机逐像素配对或KKWE真实编辑；没有新Wrap sampler、NoBone替身或单位编辑。

后继优先补单位／物品真实摆放／类型／模型的只读输入，PREM子模型粒子、实际附件、一般局部灯、NoBone特殊源／死亡状态及对象影子等覆盖缺口；不把已有PRE2／RIBB、显式天气、雾和显式DNC整类列缺失。维持覆盖全面第一、视觉大体接近第二，细微差异可略，不恢复ULP／逐像素前置。

根最终统计本轮tmp387文件／12309965B＜256MiB，不含公共cache及bin产物。清理尝试0／删除0，R51历史清理审批拒绝只保原范围、不重试；清理仍未闭。完整渲染目标未完成，KKWE未启动。
