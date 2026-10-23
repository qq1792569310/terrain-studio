# V3 0.2.0 / R1限定模块验收

2026-10-23。R1相关源码、合同、真实窗口、净编辑、独立SaveAs审计与同EXE新PID重开已经闭环。结论仅覆盖下述模块，不代表完整War3/KKWE 1:1、原生像素oracle、FPS或完整冷加载响应指标通过。完整原生渲染＋WE编辑仍为总目标，冲突优先KKWE可编辑渲染。全部实际文件入口见[31项证据索引](../tmp/acceptance-0.2.0/acceptance-index-r0.json)，SHA256 `b2df78cc8937f14313dbdb4280fa0667d704f89fcde29662810090278461c52f`。

## 来源与范围

| 项目 | 实际身份 |
|---|---|
| 审定计划 | c69b437f；完整模块先开发和收齐合同，根集中验收，失败集中修复后复验 |
| 最终产品源码 | `33e03439a958b00163eaa3beaa708f71d1560e6e` |
| FW / libs | `7f68f14cca44633ca5b85c2193262bd2bedddab8` / `14ec049b64064ce7a2abd4679acbd2b5b00ba3ae` |
| 最终EXE | [r1-production-r4](../bin/0.2.0/33e03439a958b00163eaa3beaa708f71d1560e6e/r1-production-r4/terrain-studio-kaiju-v3-0.2.0.exe)，15,222,272B，SHA256 `ad5991d21863c7e2934c0436269cfa8bc25878bf77237354f0421509e6bab40a` |
| 构建 | [build-result.json](../tmp/build/r1-production-r4/build-result.json)：CLI/PE 0.2.0，固定File/Product 0.2.0.0；产品、主包、runtime和宿主资源输入前后保持 |
| 唯一实图 | 西方世界的劫难7 1.7.6；原图232,905,738B，SHA256 `62aa60a66f802d79567d9600913f75ee75a12af90f7e728340c426515404bfee`，始终只读 |

本批为连续Raise/Lower/Plateau/Smooth、普通地表材质/UV/质量选级/采样/分层alpha、实际DNC两槽固定12:00及SavedSHD receiver子链、安全已载DOO对象增删/移/旋/缩，以及有序输入和窗口生命周期。显式配置KKWEEditorD3D8/Quality2/UV cache0(S64)/Fog=None不是原生现场默认或实时昼夜；LegacyMaxDimension512只约束BLP选级，TGA保原尺寸mip0。W3I作者雾及原SHD不被预览策略写回。

冷准备报告201988/230400格及19/512可编辑profile。该格数不保证任意笔刷、外扩松弛或halo范围通过；TerrainPolicy按实际完整意图核未支持复杂域，PlacementPolicy要求pathing明确none且无未支持派生消费者。dshd是显式生成阴影的caster布尔，保原SavedSHD时不全图拒高度；本批仍拒其对象写，未冒“当前阴影一定缺失”。bshd固定bitmap/动态投影另属未接入消费者。

## 开发、修复与相关验证

完整模块开发检查点为A ec48adda、C dbc08762及B整批源码/五SPV；原始批次集中输入29d8d7e，法线零符号修复后a5a1685。下表分别登记实际来源，**不相加为独立覆盖数，也不声称所有矩阵在最终HEAD重跑**。未改域按原证据沿用，最后只复验直接影响。

| 来源/范围 | 实际结果 | 回执 |
|---|---|---|
| a5a1685，原R1六包 | CPU/race各90主72子通过，0失败，2个明确GPU条件跳过；来源保持 | [CPU](../tmp/verification/r1-cpu-r1/summary.json)、[race](../tmp/verification/r1-race-r1/summary.json) |
| a5a1685，真实Vulkan综合门 | 1主通过、无跳过，16次真实读回；是组件/fixture绘制，非Western原生像素oracle | [GPU](../tmp/verification/r1-gpu-r1/summary.json) |
| 290de1b→105b7f9，冷导入及夹具修复 | 首轮四包有1主合同失败，手造obj.Table缺Find索引；夹具改真实Build→Parse/Reindex，sceneimport CPU/race各15主7子通过。生产bool路由未为夹具放宽 | [首轮CPU](../tmp/verification/r1-c-repair-cpu-r0/summary.json)、[race](../tmp/verification/r1-c-repair-race-r0/summary.json)、[复验CPU](../tmp/verification/r1-shadow-fixture-cpu-r0/summary.json)、[race](../tmp/verification/r1-shadow-fixture-race-r0/summary.json) |
| 冷输入聚合 | auditComplete/productCompatible为true、issues为空；原图和源码保持，规则/DNC/LUT/SHD、17地表与能力域一并核查 | [修复后冷输入](../tmp/verification/r1-cold-inputs-r1/report/cold-inputs.json) |
| c3eb892 / B fc5964e，输入/错误/空链恢复 | 三包CPU/race各53主27子通过，0失败、2个GPU条件跳过；来源保持 | [CPU](../tmp/verification/r1-window-repair-cpu-r0/summary.json)、[race](../tmp/verification/r1-window-repair-race-r0/summary.json) |
| 8b782299，尺寸/版本发布 | app CPU/race各7主12子通过、0失败/跳过；实机仍发现下述相机循环 | [CPU](../tmp/verification/r1-resize-cpu-r0/summary.json)、[race](../tmp/verification/r1-resize-race-r0/summary.json) |
| 33e03439，导航及统一drawable | app/nativehost CPU/race各17主35子通过、0失败/跳过；来源保持。含新增6主12子和相关旧合同 | [CPU](../tmp/verification/r1-navigation-cpu-r0/summary.json)、[race](../tmp/verification/r1-navigation-race-r0/summary.json) |

首轮法线合同曾因省略叉积中的零乘项而丢失IEEE零符号，修复恢复原运算顺序并保逐bits断言；[首轮失败](../tmp/verification/r1-cpu-r0/summary.json)和[B修复说明](../tmp/research-adoption-20261022/b-render/r1-repair-ready-r0.json)保留。571CE0普通非ramp静态规格没有执行原指令或形成原生像素oracle，不能把产品GPU通过倒记为该层证据。

## 真实窗口与失败保留

- gui-r0冷导入被11张实际TGA挡住，窗口随后无响应。原TGA路径不能套BLP cap512；普通dshd bool不能按bshd文件名解析并全图拒高度。线程等待链由ConcurrentUpdater worker调用owner操作静态定位，未取得现场goroutine堆栈。[原冷输入](../tmp/verification/r1-cold-inputs-r0/report/cold-inputs.json)、[原打开失败](../tmp/acceptance-0.2.0/gui-r0/initial-observation.json)保留。
- 105b7f9 gui-r1已实际打开Western，GUI两次drag各仅1 stamp且Cancelled=true，不能称连续手势成功。gui-r2四种API工具各3 stamp＋单Undo、安全D06Z增删/变换和PNG恢复通过；但旧错误黏住、min恢复白屏、显式recover失败和约151.7MB重复日志均为原失败。[修复前分域汇总](../tmp/acceptance-0.2.0/gui-r2/r1-before-window-repair-summary.json)保留，净0作者不冒画面恢复。
- c3eb892 gui-r3真实按/移/放各1、worker接纳2 stamp、Cancelled=false；Ctrl+Z/Y有新job、新帧和PNG精确恢复。原D06Z slot10071真实点选/旋转一次并Undo精确恢复；错误profile正确拒绝后，后续成功及匹配新帧清除当前标题，原failed Job保留。min→作者rev7→restore有新token8662双门、LastError空且无日志风暴。但[最大化同相机版本失败](../tmp/acceptance-0.2.0/gui-r3/maximize-failed.json)仍保留。
- 8b782299 gui-r4虽画面已铺满，Camera无输入逐帧到34868，View和票据落后，截图等待30秒超时；还原后Camera39320三次稳定、旧错自然清空，作者始终rev1/dirty=false。[窗口汇总](../tmp/acceptance-0.2.0/gui-r4/window-resize-summary.json)保留。静态确认零增量Navigate重算并无条件SetCamera的缺口，与一代落后吻合；旧实机未采HID持按值，不冒raw/非客户区具体来源已证。

最终[gui-r5窗口汇总](../tmp/acceptance-0.2.0/gui-r5/window-navigation-summary.json)绑定同EXE/PID90504：最大化Camera3、1707×869，六次采样稳定并有真实新帧；还原Camera4的PNG与基线完全一致；实际浏览drag到Camera5且停止后稳定，API复位Camera6再次完全恢复基线。相机测试期间作者净0。代表图为[最大化](../bin/0.2.0/acceptance/r1-r5/resize-maximized.png)、[还原](../bin/0.2.0/acceptance/r1-r5/resize-restored.png)、[真实浏览拖动](../bin/0.2.0/acceptance/r1-r5/browse-drag.png)。

修复没有放宽B的旧版本保护或currentRenderError：零位移不发布，同值SetCamera幂等，真实尺寸只由owner drawable发布。仅当前身份/尺寸及真实completion＋present票据可把旧非致命错误降为历史，未知Token0/RecoverRequired仍按原规则处理。HTTP接纳、作者提交、renderer Apply和双门成功是不同端点；公开UTC只定位，外部单调计时含HTTP/轮询，PNG编码在主计时外。本轮没有普通FPS、无感更新或完整冷加载时延结论。

## 净编辑、独立保存与新PID重开

最终只留两项作者修改：[高度命令](../tmp/acceptance-0.2.0/gui-r5/final-height-command.json)将点(340,110)增加256 raw；[对象命令](../tmp/acceptance-0.2.0/gui-r5/final-object-command.json)将原D06Z row10071的X增加32。两项各有实际新帧，[净状态](../tmp/acceptance-0.2.0/gui-r5/final-net-state.json)为revision3、17258行；未增加对象。一次连续手势一个外层Undo是V3策略，不冒已证KKWE外层历史树完全一致。

独立期望[save-expected-final.json](../tmp/acceptance-0.2.0/gui-r5/save-expected-final.json)在Save前冻结，SHA256 `417ff9dc279d635dd863ca1964772fcbafc211e6baef6ee3a4c219ec30938015`；[prepare执行](../tmp/acceptance-0.2.0/gui-r5/prepare-execution.json)于UTC18:08:52.092至18:08:53.283成功，明确saveNotStarted，未从未来Saved倒推。独立工具SHA256 `cf6c2e8a486048dcd229a87fe531cae762e4c14143a124be859fc9d536b94303`。

根随后经真实GUI选择新路径SaveAs：[提交](../tmp/acceptance-0.2.0/gui-r5/save-gui-submit.json)/[结果](../tmp/acceptance-0.2.0/gui-r5/save-gui-result.json)记录UTC18:12:00.150至18:12:02.065完成，非重放，SavedRevision3、Dirty=false，WrittenMembers仅war3map.doo/war3map.w3e。这是UTC事件定位，不将其差值冒单调性能测量。[副本](../bin/0.2.0/acceptance/r1-r5/western-r1-edited.w3x)233,473,818B，SHA256 `418a53677e60b7fb1b194bf5d2cc1ca7dee91cd52b8e1d7c2e6627f2595cfd5a`。

[save-audit.json](../tmp/acceptance-0.2.0/gui-r5/save-audit.json)为ok=true、errors=[]：W3E整成员精确等于独立期望，仅1个ground word变化，高2位/其余5B、其他点及头尾保持；DOO整成员匹配，仅1个变换行，其他17257行、被改行其他字段及8B特殊尾保持。归档3144非写项/未知块原字节、512B前缀保持，无内部改动。原地图前后SHA保持。gui-r5[正常退出](../tmp/acceptance-0.2.0/gui-r5/exit.json)exit0/crash0。

同SHA EXE以新PID102104只重开上述副本：[重开汇总](../tmp/acceptance-0.2.0/reopen-r0/reopen-summary.json)为新DocID `a4f51f296547bee3b21dcfc1d86c2864`、Revision=SavedRevision=1、dirty=false、history0、无Undo/Redo、17258行；独立高度7B及对象变换floatbits逐项匹配。相同相机的[高度图](../bin/0.2.0/acceptance/r1-reopen-r0/reopened-height.png)及[对象图](../bin/0.2.0/acceptance/r1-reopen-r0/reopened-object.png)均与保存前完全相同，根实际观察图像。新DocID不同正常，不承诺跨重开运行Handle相同。[退出](../tmp/acceptance-0.2.0/reopen-r0/exit.json)为UTC18:15:57.825、exit0/crash0。

## 保护与剩余目标

[最终保护](../tmp/acceptance-0.2.0/protected-inputs-final.json)SHA256 `4a50db0b27b6bf79283e7e004c194c80d19a39fd7f2c8e3ef38a8857979ead46`：6项V2保护文件长度/SHA不变，V2 HEAD f3633f939f77ee606bc84bf902fdd9e08d7b91b8不变、status仍仅`?? config.json`，config仅哈希且未读内容；原图SHA保持。最终gui-r5和reopen均正常退出；验收当时旧gui-r1 PID142776保留rev9，其额外作者修改来源不明，未再次Undo/Save/Close，不归因用户或产品，也不误称所有实例都已关闭。后续授权收尾见文末补记。

纹理涂刷、荒芜、WPM贡献合并/含footprint对象、bshd与模型阴影重新生成、完整动态模型/附件/FX、实时环境/灯雾天气、水/岸浪、专用悬崖/坡道、区域/其他工具、全目录资源冷载和原生整帧对照仍是当前总路线，未取消。本次没有新增单位/物品编辑或整游戏UI/脚本模拟授权。0.1历史失败与中止记录保持[原报告](ACCEPTANCE-0.1.0.md)，不回填本批成功。

本文件随独立中文维护检查点保存；产品来源仍33e03439，不为文档重建EXE。根在文档提交后生成最终bin验收manifest，分别绑定产品源码、实际证据与维护提交，不预填未来SHA。

### 2026-10-23补记：旧窗口授权收尾

用户迟到确认“没有，可以继续验收”后，根重核旧PID142776/105b7f9身份，将原doc rev9依次Undo至10/11，Dirty=false、CanUndo=false、CanRedo=true；[PNG](../bin/0.2.0/acceptance/r1-r1/user-confirmed-cleanup.png)与原始基准精确相同。未SaveAs，原图SHA保持；正常AltF4退出，UTC2026-10-23T00:03:53.3257960Z（上海08:03:53），exit0/crash0。见[收尾回执](../tmp/acceptance-0.2.0/gui-r1/user-confirmed-cleanup-summary.json)，SHA256 `a1bc476046d30f7328947acb4e2df0b62779a081caad93eac7b1e51e62c5e38f`。额外两次鼠标输入的具体来源仍未定；此补记只记录旧窗口授权收尾，不扩充最终33e03439验收范围，既有sealed acceptance-manifest-r0保持。
