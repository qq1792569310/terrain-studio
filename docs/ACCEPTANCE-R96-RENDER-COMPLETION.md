# R96 完成回调与恢复门限定验收

2026-11-04。[计划](R96-RENDER-COMPLETION-PLAN.md)限定范围已通过CPU、正式构建与原图常规呈现；整体渲染目标继续，性能仅穿插。所有实际原图会话Save0，维护HEAD不替代实际产品来源。

## 改动与实际来源

C计划f622d55由根FF至B，B完整实现cffd合为产品`c280345976494a9d33326e001609655028cbe9ec`。三产品补五处sticky写／清门与ReadbackFailed终结状态：首RecoverRequired全局身份／提交／错误保持，每capture仍记自己本次错误；ReadbackFailed沿exact identity接finished，非nil GPU lease保released＋finished双门，SubmissionFailed／未知状态不早返。

Open clear、model_pages／model_sample、正常材质／排序与FW不改。已有fatal的SetSuspended本来被ownerReady拒绝，修复的是检查后的callback窗；work72旧Open回调重现前提已撤回，不再当实际复现，见[冻结提案](../tmp/r96-render-next-20261104/lanes/b-proposal-r0/proposal-r0.md)。旧实例关闭／替换renderer才恢复，不增API／flag／恢复框架。

[正式构建](../tmp/r96-render-next-20261104/product-build-r0/build-result.json)readytrue／exit0，actualsourcec280345、0.17.52／22,588,928B，source.preserved与runtimePackage.sourcePreserved均true；FW7bcb／libs14ec固定。tracked产品diff空、原??nul保留，不称整个工作区clean。c280至1ac仅一个测试文件修正，EXE未重建。

## CPU失败分层与完整复验

| 批次／实际源 | 结果 | 责任与处理 |
|---|---|---|
| R0／c280345 | 四父／15子＝17PASS、2FAIL、0skip，exit1 | 仅新Sticky父及调度成功子失败：合法Height作者Apply没有CreateGeometry，callbacks为0，未到目标回调窗，不是产品失败。原jsonl／result保留。 |
| R1／1acda9019110eb4c8ed93cb2dfd27b22e7919e9c | 四父／15子＝19PASS、0fail／skip，exit0 | e802单测试修正：先正常作者Height Apply进入pending，再冻结合法维护ChangeSet进入真实scheduled Apply构造回调；完整四父重跑，非拼接，见[汇总](../tmp/r96-render-next-20261104/cpu-summary-r1.json)。 |

修正保callbacks1及所有fatal／capture断言，独立核维护Order／Key／GroundStamp／ScopeReady及真实提交，不以维护伪造作者版本增长；产品和旧gold不动。

四完整父为`TestR96ReadbackCompletionLeaseRetirement`、`TestR96RecoverRequiredStickyUntilReplacement`、`TestRendererCompletionPresentationAndRevisionIdentity`、`TestRendererPresentationPendingKeepsFrozenState`，一包`internal/render`。

CPU承公开非nil LeaseToken的双门／错epoch／旧progress只还页／保守失败状态、后Cancel与后fatal各capture自身错误、首fatal完整保留及替换renderer恢复。真正的中途回调是普通Apply成功、维护scheduled Apply成功、普通Apply候选失败三路；SetSuspended检查后细窗仅由源码承证，CPU只验已有fatal被入口拒绝及健康实例正常暂停／暂待往返，未用随机并发或hook重现该细窗。CPU合法合成回调与FW源码分层，不冒真实GPU故障注入。

完整22项／off环境；B四Go一次格式及窄修一Go一次格式与各actual env已归档`lanes/b-implementation-r0`、`lanes/b-testfix-r0`。GOENV实际空、GOWORK／GOTELEMETRY off、telemetry沿r76实际TEST目录，未设置GC变量；CPU／构建另保实际环境。

## 正式原图常规呈现

[正式会话](../tmp/r96-render-next-20261104/visual-product-r0.json)actualc280／PID319544，Doc8d1f2cca779c370a70162bb2e89ee4ab、6146摆放、cam2／env2／sim1、sample12>11，renderError null／paused=false／Save0。根亲看[右下一图](../bin/0.17.52/acceptance/r96-completion-r0/formal-original-right-lower.png)：水底地面、法阵与装饰主体在，D041黑覆盖仍在，见[目视回执](../tmp/r96-render-next-20261104/visual-review-r0.json)。仅承正常Open／camera／完成新帧一机位，不代故障场景或全类覆盖。

[旧7f两区域核对](../tmp/r96-render-next-20261104/reference-review-r0.json)及current-map-reference／current-unsupported原件仍保7f来源，不挂新EXE；动画未对齐，不冒逐像素／原机配对或把旧档剩余项重列为新漏绘。

## 清理与未运行边界

[清理回执](../tmp/r96-render-next-20261104/owned-cleanup-r0.json)：新319544及只读base保留；旧309760经exact EXE Kill＋Wait已退出，ExitCode原值null，只删旧owned base60,657,685B。五新GoWork一次NoForce全清、0错误；旧6处拒绝残留／暂停wt／nul不动。C计划／B实现／B窄修三新wt已归档移除，本维护wt待根合后处理，不预填已清。

未跑race、全仓、旧大GPU、性能、真实设备破坏／故障注入或新增编辑／保存冷开矩阵；根round128MiB、C／B各16MiB沿计划，版本／pins及原图保护保持。D041已异步请求新事实，研究Git仍23b31900；不重做原PE／客户端预检，不以隐藏对象、作者数据或深度／排序擦掉差异，也不设为独立修复前置。后继继续具体渲染错误与可见覆盖，整体目标未完成。
