# R91 GEOA静态wire颜色限定验收

2026-11-03。本批纠正静态GEOA源颜色归一化，右下棕面在正式同场图像中恢复蓝色、地板／圆盘可见；黑矩形仍有差异，非全部渲染完成。原图Save0，整体目标继续进行。

## 来源与改动

- [计划](R91-GEOA-STATIC-WIRE-COLOR-PLAN.md)a2c2e04、A实现bd7、B注释0f6已同一首检查点合入561a144ca5aeaa8a9bed3a3183b4f6141f2db4ad；本报告不把维护HEAD替代实际EXE来源。
- MDX静态wire RGB在解析时一次归一到typed BGR，配套删除MDL静态预交换；typed消费、Game／Legacy数值量化、KGAC、PRE2、水表／参数和保存链不改。
- 旧R31 GPU第四`opaque_rgb`的wire／旧oracle及原验收冻结，本批未复用或改写；新字面wire回归独立于CompileMDL生成的颜色正文。

## CPU与正式产品

根集中CPU首遍exit0：三个完整父、16子、0fail／skip；[结果](../tmp/r91-geoa-static-20261103/cpu-result-r0.json)、[环境](../tmp/r91-geoa-static-20261103/cpu-go-env-r0.json)、[jsonl原件](../tmp/r91-geoa-static-20261103/cpu-r0.jsonl)。

1. `TestR91StaticGEOAWireRGBNormalization`。
2. `TestR31ClassicGameAppearanceQuantization`。
3. `TestR31GameGeosetAppearanceConsumersAndRecovery`。

[正式构建](../tmp/r91-geoa-static-20261103/product-build-r0/build-result.json)readytrue／exit0，实际source561a144，版本0.17.52，FW7bcb／libs14ec不变。PID314868保运行，6146 placements，原图只读Save0。

[正式同场观察](../tmp/r91-geoa-static-20261103/visual-product-r0.json)completed，三张[同旧机位PNG](../bin/0.17.52/acceptance/render-errors-r91-r0/)根已逐张查看：右下棕面恢复蓝色，地板／圆盘可见，南侧R90尺寸修复保持，整体接近用户无灯KKWE参考；不冒逐像素或全种类一致。

## 独立诊断包与证据层级

- 另以同561源加既有ignored只读overlay构建r3诊断，见[构建](../tmp/render-submit-20261103/build-result-r3.json)、[runtime](../tmp/render-submit-20261103/runtime-r3.json)、[提交包](../tmp/render-submit-20261103/geos-submit-r3.json)；它不是正式EXE。
- [事前expected对照](../tmp/r91-geoa-static-20261103/packed-observer-review-r0.json)：同captureIdentity=true，Token10／Sample12／6命中；D03W slots1972／6096／6143的实际packed唯一值为`bf6389c9`，吻合事前冻结期望。
- 该值来自诊断CPU提交包；正式PNG承可见变化，二者分层，不能称独立GPU值读回。未新增大GPU矩阵。
- r0／r1／r2均为旧4c531加诊断，保原来源；r1仅去ordinary water后棕面仍在，支持D03W的GEOS来源定位。本批没有修改普通水表或参数。

## 剩余问题与边界

D041／slot6019已锁定固定黑alpha遮罩；源BLP、材质NoDepthTest／priority与现已交KKWE／Game原体一致。[Rect原体结论](../tmp/r91-geoa-static-20261103/lanes/rect/d041-native-state-review-r0.json)闭合两端都支持Shading0x40→disable4→ZFUNC ALWAYS、PriorityPlane signed升序，D041实际材质／贴图正是如此。正式图像与用户参考仍有可见差异，不能据此称缺纹理或深度bug；不盲改深度／priority、不隐藏对象或改作者。

本轮未跑race、旧GPU oracle或保存／恢复重验，没有新增编辑／Save矩阵。KGAC loader未闭等边界保持；局部颜色修复不外推全部水色、渲染覆盖或整体性能达标。

旧R90正式进程和r2诊断已严格核身份停止、WaitExit并仅清其自有base，见[记录](../tmp/r91-geoa-static-20261103/previous-stops-r0.json)。[r3／PID313976](../tmp/r91-geoa-static-20261103/diagnostic-stop-r0.json)已核身份停、WaitExit并仅清自有60,657,685B base；正式PID314868保留。

A／B／C实现worktree已实归档移除，见[串行集成及清理](../tmp/r91-geoa-static-20261103/worktree-merge-cleanup-r0.json)；[Rect整个只读prefix](../tmp/r91-geoa-static-20261103/rect-archive-r0.json)归档lanes/rect后正常移除其worktree。[本轮10处新GoWork](../tmp/r91-geoa-static-20261103/root-work-cleanup-r0.json)逐项NoForce removed=true，旧6处拒绝残留及暂停worktree未触碰。

下一步继续比对黑矩形的真实native提交差异，再补未完成可见渲染；性能只随修复／实现穿插，不扩独立优化或无关矩阵。
