# 0.3.0 / R2限定模块验收记录

2026-10-23收口。**R2完整模块已按分源相关CPU/race、实际Vulkan、Western真实GUI/API编辑、新帧、唯一SaveAs独立审计及同EXE新PID重开完成有限阶段闭环。完整War3原生渲染＋WE编辑仍未完成；本报告不声明原生像素oracle、FPS或所有地图能力。**后续根独立保存本维护并生成bin清单，不因此重建EXE。旧[0.2.0](ACCEPTANCE-0.2.0.md)、[0.1.0](ACCEPTANCE-0.1.0.md)证据原件保持。

## 来源与分源验证

最终已验来源`44a07187615ec5a618e91023344583370578db1c`；[production r2](../tmp/build/r2-production-r2/build-result.json)为0.3.0/固定PE0.3.0.0，15,505,920B，SHA256 `391f094b0e3ca9a294aecedf6f45eeb05bdc7bcd9180a896fa534820deb72a9c`。FW`7f68f14cca44633ca5b85c2193262bd2bedddab8`、libs`14ec049b64064ce7a2abd4679acbd2b5b00ba3ae`未扩改。正式计划见[施工入口](CONSTRUCTION-PLAN.md)，协议见[接口](INTERFACES.md)/[证据状态](PROTOCOL-AND-EVIDENCE.md)。

| 来源/改动 | 实际相关验证与出处 |
|---|---|
| A作者/历史/pathing/observe | `8be14eb34939ff83de65a0b86db0c31dc9de3a1b`；[30路径](../tmp/r2-20261023/a-edit/implementation-files-r0.json)、[最终交接](../tmp/r2-20261023/a-edit/implementation-ready-r0.md) |
| C资源/桥接/宿主 | `ccfbfde3d698d7ff4ddc9ed4df3bcb442ca23f18`；[最终交接](../tmp/r2-20261023/c-integration/implementation-ready-r0.json) |
| B渲染/构建入口 | `a1eae82a8580f24956a33291b8ed0f30d0b23ffb`；[最终交接r2](../tmp/r2-20261023/b-render/implementation-ready-r2.json) |
| 首轮共同来源532ccdb | [CPU](../tmp/verification/r2-cpu-r0/summary.json)/[race](../tmp/verification/r2-race-r0/summary.json)各97主：95通过、2失败、0跳过，116子通过；来源保持，原失败保留 |
| 两项仅测试修复8c71a3a0/5940fcbb | `TestR2PathingArchiveWholeGridPreservesUnknown`为归档夹具分隔符；`TestR2ShadowBitmapFailureFreezeAndRetirement`为旧成功receipt错误期待nil。26ca3b29[窄CPU](../tmp/verification/r2-repair-cpu-r0/summary.json)/[race](../tmp/verification/r2-repair-race-r0/summary.json)各2主2子通过、0失败/跳过 |
| 实际Vulkan，532ccdb | [r2-gpu-r0](../tmp/verification/r2-gpu-r0/summary.json)唯一`TestR2RendererLocalTexturesAndBitmapShadow`：1主通过、0跳过；含局部材质/固定影子、延迟旧包、新owner暖checkpoint及未Apply尾部恢复 |
| 稀疏SLK修复d41f8bc3，维护44a0718 | [完整窄修交接](../tmp/r2-20261023/c-integration/cold-definition-repair-r0/repair-ready-r0.json)；44a0718[CPU](../tmp/verification/r2-sparse-slk-cpu-r0/summary.json)/[race](../tmp/verification/r2-sparse-slk-race-r0/summary.json)各7主27子通过、0失败/跳过、来源保持；4新主＋3旧直连 |

CPU/race是相同合同的两种运行方式，不相加为独立覆盖；7主包含旧直连，也不与原97直接相加。未改renderer域沿用532ccdb实际GPU，未宣称所有矩阵在44a0718重跑。production r0/r1/r2及每轮失败日志均保原件。

## 冷导入失败与兼容裁决

26ca3b29/[production r1](../tmp/build/r2-production-r1/build-result.json)首开原Western在“BTtw/6完整寻路定义未知”失败，DocID空/rev0、无编辑或Save；[原状态](../tmp/acceptance-0.3.0/gui-r0/cold-open-failure-r0.json)、[exit0/crash0](../tmp/acceptance-0.3.0/gui-r0/exit.json)保持。

只读[全512条诊断](../tmp/r2-20261023/c-integration/cold-definition-audit-r0/result-r1/cold-definitions.json)绑定原图及4客户端归档前后SHA。地图DestructableData.slk为42,792B/SHA `e130aa2b7a77692c518f68e22511c2510051cdd6180e1c403a945e699ba59119`：walkable列X18存在，42个TypeID/86条destructible的单元省略，另6条显式合法；无坏非空、无真缺列，W3B/W3D明确缺失。其余17种地表51整数、水YSha及18权重见[required汇总](../tmp/r2-20261023/c-integration/cold-definition-audit-r0/required-fields-r0.json)。独立助手r0误写DoodadData.slk路径而未完成汇总，r1纠正，原件保留，不冒产品故障。

依用户[V2参考规则](../AGENTS.md)，仅对“destructible行存在且walkable列已声明”的空/省略单元采用零默认；非空严格int32、合法bwal覆盖优先，坏类型/真缺行列/坏读仍拒绝。没有整表merge/客户端补单元，pathTex/pathTexDeath及41条doodad shadow省略语义未改。这是注明V2来源的窄兼容裁决，不冒KKWE通用schema缺值getter新实测。

44a0718的gui-r1/PID144992已成功冷开，DocID`7e455b45b967bec3381ce2d2b5df0097`、完整pathingReady，212441/230400可支持地块、186/512可编辑profile。余5878崖边界、12081水/岸线派生不开放；单格计数不表示任意笔刷/松弛/halo可用。见[冷就绪](../tmp/acceptance-0.3.0/gui-r1/cold-open-ready-r0.json)。首token1曾非致命presentation失败，后token2双门使Open completed；后续高层LastError清空而原Render.LastError保历史。[原记录](../tmp/acceptance-0.3.0/gui-r1/cold-first-present-failure-r0.json)与日志同刻交换链重建符合既有可恢复路径，未记具体VkResult，不能写零错误或确定驱动触发原因；重开会话也保留同类首帧历史。

## 真实GUI/API编辑与暖恢复

| 实际操作 | 已证作者、派生及新帧；输入方式不混用 |
|---|---|
| GUI纹理连续拖拽、GUI Undo/Redo | Size2/Circle、Dgrs variation0；rev1→3，4接纳序号含Noop、2次正文代变化，净10个完整7B点。End NextSequence5/Cancelled=false，本身Noop且无Receipt；rev3另有capture双门。Undo→4/Redo→5各10点＋160条Pathing；原/Undo、编辑/Redo PNG分别同SHA。见[手势](../tmp/acceptance-0.3.0/gui-r1/texture-stroke-after-r0.json)、[Undo](../tmp/acceptance-0.3.0/gui-r1/texture-undo-r0.json)、[Redo](../tmp/acceptance-0.3.0/gui-r1/texture-redo-r0.json) |
| NOft：GUI Add/Rotate/Undo/Move，API Remove/Undo | rev6/7/8/9/10/11；同Handle17258:1。新增16格贡献、移动32条Pathing delta；删除后局部寻路与Add前逐字节相同、画面回纹理后基线，Undo恢复移动后PNG。见[GUI新增](../tmp/acceptance-0.3.0/gui-r1/object-add-after-r0.json)、[旋转](../tmp/acceptance-0.3.0/gui-r1/object-rotate-r0.json)、[Undo](../tmp/acceptance-0.3.0/gui-r1/object-rotate-undo-r0.json)、[移动](../tmp/acceptance-0.3.0/gui-r1/object-move-r0.json)、[API删除](../tmp/acceptance-0.3.0/gui-r1/object-remove-r0.json)/[Undo](../tmp/acceptance-0.3.0/gui-r1/object-remove-undo-r0.json) |
| D007 dshd-only：API新增/位置缩放 | rev12/13；ModelShadow=true、无bshd/pathing，新增后实际可见变换；没有自动GenerateShadows。见[新增](../tmp/acceptance-0.3.0/gui-r1/dshd-only-add-r0.json)/[变换](../tmp/acceptance-0.3.0/gui-r1/dshd-only-visible-transform-r0.json)；后续归档审计证明非写SHD保持 |
| 既有B004/ShadowCrates接收面：API高度、GUI Recover/Undo | 9点+256raw→rev14、4 dirty chunks；木地板主网格遮挡处抬高后露出原地表，Undo→15恢复原图。该现象不是原生像素对照，也不冒创建新木板/重烘焙模型阴影。B004仍因动态主网格不可编辑，本项不冒其对象CRUD已开放 |
| 同Doc暖恢复 | rev14保持，Scene1→2、ShadowRestoreRevision14/ReplayCount0；完整selector3的3,686,400B前后同SHA `7c2f1ba20cff4f133364de0cb8e373864305515d24a730f434c306ed8e87ce0c`，PNG精确相同；新Scene/token2双门完成。该实机样本无未Apply尾部，尾部恢复另由上列CPU/GPU合同证明 |

固定接收面证据：[高度](../tmp/acceptance-0.3.0/gui-r1/fixed-shadow-height-r0.json)、[暖恢复](../tmp/acceptance-0.3.0/gui-r1/warm-recovery-result-r0.json)、[完整grid前](../tmp/acceptance-0.3.0/gui-r1/warm-before-r0-selector3.json)/[后](../tmp/acceptance-0.3.0/gui-r1/warm-after-r0-selector3.json)、[高度Undo](../tmp/acceptance-0.3.0/gui-r1/fixed-shadow-height-undo-r0.json)。实际操作及15组捕获身份/PNG散列交叉表见[阶段输入索引](../tmp/r2-20261023/c-integration/acceptance-draft-r0/acceptance-inputs-r0.json)；它保留保存前截点，不替代下列最终回执。

NOft单次GUI新增的QueuedUTC→CompletedUTC差约28.5965ms，只是公开UTC事件差的单样本，不是外部单调/鼠标到光子时间，不可换算FPS或稳定性能分位数。PNG独立请求/编码在该Job窗口之后；CPU/GPU包含项不相加。没有完整冷加载响应或KKWE等速承诺。

## 唯一SaveAs与独立审计

保存前净作者rev15：10个纹理点、NOft/D007两新行；9点高度及原对象变换均已Undo，原17258行无净修改。根先冻结[外部期望](../tmp/acceptance-0.3.0/gui-r1/save-expected-final-r0.json)，SHA `6c94b3f7b6a0643a00d81766f6374961b01e3277815d90e307c594e952b34adc`，再于04:08:13Z完成[prepare](../tmp/acceptance-0.3.0/gui-r1/save-audit-prepare-r0.json)。真实GUI File→另存为在04:12:16Z提交、04:12:17.982Z完成，见[意图](../tmp/acceptance-0.3.0/gui-r1/save-gui-intent-r0.json)/[Save Job](../tmp/acceptance-0.3.0/gui-r1/save-result-r0.json)。这不是重发typed Save请求；savedRevision15、Dirty=false、DerivedDirty=false。

唯一[新副本](../bin/0.3.0/acceptance/r2-r1/western-r2-edited.w3x)为233,564,205B，SHA256 `d37902fc6c253fbc9062ae54c5407364cf738003ea209d3dce4fb17c611dc394`。[独立audit](../tmp/acceptance-0.3.0/gui-r1/save-audit-result-r0.json)为ok=true/errors=[]：

- 授权写集仅war3map.w3e/doo/wpm。W3E整成员匹配期望、净10纹理点；高度word实际净变化0，未列点、保留位、头尾保持。
- DOO整成员匹配，原17258行逐字节保持、2新行50B编码及持久floatbits一致、8B特殊尾保持；RuntimeAngle不写盘。
- WPM头精确、全部3,686,400 cells与保存前绑定DocID/rev15的API冻结值逐字节相同。该cells期望来自产品运行态，独立工具核序列化和归档，不冒独立原生寻路算法oracle；不能据保存样本抹掉原生饱和热/冷差异。
- 3143个非写项raw/未解析哈希项逐字节保持（同一批项，不相加）；512B前缀、无名块集合保持，internalChanges=[]。writtenFlagChanges仅属于3个授权写项，不冒其它用户成员变化。SHD未获写授权并在非写项保全内。

保存原进程PID144992[正常exit0/crash0](../tmp/acceptance-0.3.0/gui-r1/exit.json)。

## 同EXE新PID重开与保护

gui-r2/[PID152588启动身份](../tmp/acceptance-0.3.0/gui-r2/attach-identity.json)绑定相同EXE SHA。新DocID`a715e86f86c005a8f3794ecda139f279`、rev=saved1、Dirty=false、history0、无Undo/Redo、17260行；[作者与新帧](../tmp/acceptance-0.3.0/gui-r2/reopen-author-r0.json)核两新对象持久floatbits和10点地表一致。新文档身份不要求沿用旧Handle。

[完整冷grid](../tmp/acceptance-0.3.0/gui-r2/reopen-cold-selector3-r0.json)仍为3,686,400B/SHA `7c2f1ba20cff4f133364de0cb8e373864305515d24a730f434c306ed8e87ce0c`，与保存暖grid相同。这是本次状态事实，不强制所有3bit/5bit饱和历史冷暖必相等。根实际观察两视角，新帧PNG分别与保存前及固定影子高度原图精确相同：

- [保存后对象视角](../tmp/acceptance-0.3.0/gui-r2/reopen-control-r0-capture.json)：`0693df7c7a62b8ceb0cacbdae37aaf49eac1e836f02729de280d481a81e722ce`。
- [固定影子接收面视角](../tmp/acceptance-0.3.0/gui-r2/reopen-fixed-shadow-r0-capture.json)：`5866e98d29fb9dafa59f9e6f974e85ef890e4fc6be2daed24481075b43ade2fc`。

PID152588[正常exit0/crash0](../tmp/acceptance-0.3.0/gui-r2/exit.json)。最终[14项保护](../tmp/acceptance-0.3.0/protected-inputs-after-r0.json)SHA `da972b2cbb31cf9c7287c6859eea244e10205f8491bdbebbaabdca77c07ccdaf`、allPreserved=true：原图SHA仍`62aa60a66f802d79567d9600913f75ee75a12af90f7e728340c426515404bfee`，V2及旧产物保持；configContentRead=false，仅散列。保护回执时V3为44a0718且工作区干净，本文档维护不改产品。

## 完成边界与下一模块

本轮闭合的是普通纹理、四层pathing/footprint与WPM、固定bshd CPU/GPU/接收面及恢复，以及实际合格静态对象编辑保存。完整动态主网格/材质、clock、相应可编辑bshd资产、KKWE队列/源色光照精度紧接R3；未获支持的FX/附件/灯、水/岸线/悬崖/坡道、荒芜、模型阴影生成等仍在当前总路线，未取消。手势一外层Undo、隔离随机序列与固定12:00环境是已公开的V3阶段策略，不冒原生全流程完全一致。
