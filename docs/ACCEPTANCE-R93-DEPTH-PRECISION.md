# R93 Scene深度精度限定验收

2026-11-04。[计划](R93-DEPTH-PRECISION-PLAN.md)限定的D32产品构建、三CPU父及原图四完成新帧已形成；只承本场静态表面改善，整体渲染目标继续进行。本报告维护不替换实际EXE或历史证据来源。

## 改动与来源

实际CPU及正式产品source均为`3f3a4328a1f371e492e6378f97b049ec5ecbea93`，B实现9e3814已由根集成。产品只改`internal/render/resources.go`共同buildView深度请求D16Unorm→D32Sfloat；Near／camera／矩阵、所有材质depth／透明／排序、原生命周期保持，版本0.17.52及FW7bcb／libs14ec不变。

新`depth_precision_r93_test.go`加生命周期父，28个既有GPU Go只适配当前target格式／支持检查及文案，共30个Go；renderer_test.go未动。历史oracle的FormatD16Unorm元信息、JSON／gold／expected pixels／旧报告保原，不将当前类型编译冒旧GPU矩阵重验。

Game1.27主设备申请D16的原交付事实继续承认。R93为用户视觉近似目标选择32位，不推定原驱动物理精度；四源调查不锁绿台实际模型，也不授权修改D09Z两笔作者摆放。

## CPU与构建

[CPU汇总](../tmp/r93-reference-visual-20261104/cpu-totals-r0.json)：三完整父首次3PASS、0子／fail／skip、exit0、sourcePreserved=true；分别为`TestR93SceneDepthTargetLifecycle`、`TestRendererViewFailureRetirementAndClose`、`TestRendererPresentationRecoveryRetainsAuthorAndDoubleGate`。命令／日志见同轮cpu-result-r0.json与cpu-r0.jsonl。

[真实环境](../tmp/r93-reference-visual-20261104/cpu-actual-go-env-r0.json)为GOENV空、GOWORK／GOTELEMETRY off、GOTELEMETRYDIR沿r76实际TEST目录；本轮没有race或旧大GPU矩阵。

[正式构建](../tmp/r93-reference-visual-20261104/product-build-r0/build-result.json)首次readytrue／exit0，EXE22556160B；build.source.preserved及runtimePackage.sourcePreserved均true，实际source为上述3f3a432，不挂后续维护HEAD。

## 原图四完成新帧与根目视

旧D16严格[baseline](../tmp/r93-reference-visual-20261104/d16-baseline-r0.json)保sourceb009／PID324400、sample14548>14547、1280×780／FlightCount3／Save0；Near16→256[控制原件](../tmp/r93-reference-visual-20261104/ice-near-r0.json)只承同simulation诊断，不冒D32通过。

新[实际会话](../tmp/r93-reference-visual-20261104/visual-product-r0.json)为PID324044、Doc31ee21b98189db64f19c65d10dd280a3、6146摆放、Save0；四截图error空，完成receipt的camera分别2／3／4／5，environment2、simulation2，sample分别16>15、23>22、30>29、38>37。

四PNG在`bin/0.17.52/acceptance/r93-depth-r0/`，根已逐张亲看并记录[目视回执](../tmp/r93-reference-visual-20261104/visual-review-r0.json)：

- [ice](../bin/0.17.52/acceptance/r93-depth-r0/ice.png)：原Near16保持，宽横块消失、塔底正常。
- [green-platform](../bin/0.17.52/acceptance/r93-depth-r0/green-platform.png)：绿色平台与向下台阶层次连续，不把作者台阶当缺面。
- [stone-platform](../bin/0.17.52/acceptance/r93-depth-r0/stone-platform.png)：长石铺台米黄边带恢复；该对象不是屋顶。
- [ice-near-view](../bin/0.17.52/acceptance/r93-depth-r0/ice-near-view.png)：默认距离1650／俯角56°／Near1近景可见，不承FitCamera／Navigate的GUI路径验收。

新旧动画相位未对齐，只比较静态表面；未做原机配对或逐像素验收，D041黑矩形仍在，不外推全图／全种类正确。

## 成本、清理与未验边界

D32相对D16每像素多2B；以baseline的1280×780×3个flight估算，多5,990,400B，约5.71MiB。这是格式附着存储估算，不是实测Vk allocation／VRAM／resident／Private；本轮不称性能提升或整体内存改善。

[清理回执](../tmp/r93-reference-visual-20261104/cleanup-r0.json)：旧PID324400经EXE身份核对后Kill＋Wait退出，仅其owned base60,657,685B删除；本轮source／B格式／CPU／product四个新GoWork均一次普通删除成功，无Force／重试，旧6处拒绝残留不动。已合B实现及C计划wt已归档清理，本验收wt合后由根处理。

[正式交接](../tmp/r93-reference-visual-20261104/formal-handoff-r0.json)：新PID324044及只读base保留，恢复冰岛宽机位Near16／camera6并公开resume，paused=false、error空、Save0；验收四PNG仍分别camera2–5／simulation2，不被交接后的状态换挂。

未跑race、旧大GPU矩阵、全仓、独立性能、编辑／保存冷开新矩阵、原机像素全覆盖；原地图与实际会话Save0。后继继续具体渲染消费者与可见错误，D041沿[精确需求](D041-NATIVE-VISIBILITY-REQUEST.md)待新事实，不恢复独立性能深挖。
