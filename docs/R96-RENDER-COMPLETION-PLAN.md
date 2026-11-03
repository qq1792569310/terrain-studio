# R96 完成回调、页lease与恢复门计划

2026-11-04，基线`b62840a62e0c5fe13cc97d6a5ef4532452d4fd97`。根已源审B提案方向；本检查点只落计划／现行合同，待根审后B整批实施，未运行Go或授予产品通过。实际正式仍7f2a609／0.17.52、FW7bcb／libs14ec、PID309760及原图Save0；阶段只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 真实路径与修复合同

1. FW7bcb的`SceneCompletionReadbackFailed`唯一生产路径已通过fence或device-idle完成门；V3当前completion未将其记为finished，非nil GPU lease即使Release仍会busy。本批仅把该状态接入原finished判断，保Scene／Token／Revision／View／ViewEpoch精确身份、released＋finished双门与幂等归还；动作仍在查progress之前，故已删progress的旧完成只可还页，不冒成功receipt。SubmissionFailed／未知状态不提前归还，沿原Close teardown；不把单次失败外推正常可连续耗尽64页。
2. 首个RecoverRequired全局记录的完整身份／提交／错误保持到旧renderer关闭。`setError`与`failFrameLocked`后来的非fatal不降级；各capture保自己的本次错误，不借全局旧fatal替代。普通／调度Apply的成功尾、SetSuspended成功尾只清非fatal，成功帧也不撤恢复门；保真实构造回调窗、候选成功／失败及作者AppliedRevision原行为。
3. 已有fatal的SetSuspended调用本来被ownerReady拒绝，可达细窗在检查之后；不声称已有fatal可直接调用成功，不靠随机并发／sleep伪造测试。首Open安装前无合法旧packet，work72旧Open重现前提撤回，Open clear保持。旧实例Close后新Renderer从空状态合法Open／完成／呈现恢复，不引新恢复flag、API、observer或框架。

## 精确七件白名单与分工

| owner／范围 | 文件 |
|---|---|
| B三产品 | `internal/render/renderer.go`、`internal/render/completion.go`、`internal/render/terrain_schedule.go` |
| B一测试 | 新`internal/render/completion_r96_test.go` |
| C三文档 | 本计划、`docs/CONSTRUCTION-PLAN.md`顶部、`docs/INTERFACES.md`最小错误／lease合同 |

不改model_pages／model_sample／Open clear／FW／pins／版本／相机／材质／排序／作者／时钟／旧flight身份；不扩惰性纹理等旁支。C提交计划后根协调FF至B工作树，B完整实现后根一次集成计划＋实现；修复与限定验收另存，不把计划提交当产品检查点已通过。

## 限定验证与运行边界

根集中一包`./internal/render`四完整CPU父：新`TestR96ReadbackCompletionLeaseRetirement`、`TestR96RecoverRequiredStickyUntilReplacement`，旧`TestRendererCompletionPresentationAndRevisionIdentity`、`TestRendererPresentationPendingKeepsFrozenState`。前者从合法packet及公开SceneLeaseToken验证两种Release／completion顺序、错epoch、已删progress及SubmissionFailed留待Close，不借gpu=nil捷径；后者在真实Apply构造中回调，覆盖候选成功／失败、首fatal不被后错清除、capture各错及替换renderer，保正常暂停／暂待。

CPU合成回调只证状态／身份／资源门，不冒真实GPU故障注入。无race／全仓／旧大GPU矩阵／故意破坏设备／性能或新增保存冷开矩阵。根仅一次正式构建，原图只读6146摆放、正常Open／camera及一个completed新PNG／Save0，确认常规呈现；新正式验证成功后才按精确EXE身份退旧309760及唯一owned base。

根round `tmp/r96-render-next-20261104`≤128MiB，C／B各≤16MiB；B四Go唯一full22／off格式及实际go env，GoWork为`bin/0.17.52/verification/r96-b-format-r0/go-work`，CPU／build另用根新槽。沿R95完整22项种子／r76实际TEST telemetry，GOENV实际空、GOWORK／GOTELEMETRY off，不设GC变量。根仅清本轮，旧6处拒绝残留／暂停wt／nul不动；config任何访问／文件hash／派生禁止。

[当前截图核对](../tmp/r96-render-next-20261104/reference-review-r0.json)仍属产品7f：原图无importUnsupported，余7项是sloc／声音／既定二层SPN，不据旧档误列可见缺失；右下水底地面／左下主体存在，D041黑覆盖仍在。D041已异步请求用户新事实，研究仍23b31900；不做PE／客户端取证或改作者／隐藏对象抹差异，不阻本批独立renderer修复，整体目标继续。
