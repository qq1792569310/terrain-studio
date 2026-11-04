# R104 帧工作区限定验收

2026-11-04。本轮等价分配／重复工作削减完成限定检查点，见[根汇总](../tmp/r104-frame-profile-20261104/verification-summary-r0.json)；整体渲染目标继续，性能仅穿插，状态仅见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 来源与改动

基线fbe83a3；[计划](R104-FRAME-WORKSPACE-PLAN.md)00a63a5，A 62ccc2f／B 87f761d／C 3947e1b完整实现及test-only1083d2b集成为正式实际源`aa6fcb6195981facbe4d4c6844116ce4006ac86d`。维护HEAD不替代CPU／诊断／基准或EXE各自来源，不因文档重建。

- A保ObjectCell原三个f32落点、magic／short及错误，替换临时大数表达式；不改数学目标或Key。
- B单renderer复用native输出与PRE2合页CPU数组；cap真实计入既有held，增长保新旧同时峰值，完整退场清引用／Close清退；原quad、hash、FW副本及旧flight不变。
- C无根纯workspace归还保既有cache，AddedRoot失败／真实根退出与重基照失效；动态预算parts、完整union／alias／pinned／COW不删，Scalar不改，无新框架／公共合同。

## CPU与实际GPU

[CPU整父并集](../tmp/r104-frame-profile-20261104/cpu-final-union-r1.json)十父／28子＝38PASS、0FAIL／SKIP：cliff／app四父保source`4c97f052ce2e4c7b971a234a1f424956e6d2081b`，render六父actualaa；不是十父同源首遍全绿。

首轮两处合页夹具Key0在目标断言前被资格门拒；1083仅补现存Key2，产品／原预期不改。CPU r1脚本单值索引生成错误未收窄run，实际重跑已批准render六父、非预定两父；原失败与真实范围保留，不再为改统计重跑。

actualaa唯一`TestR101FXLocalLightGPU`实际r1三PNG通过、根已亲看；r0止于旧输出槽门，尚无GPU。r1仅[test输出槽overlay](../tmp/r104-frame-profile-20261104/gpu-output-adaptation-r1.json)，精确路径／像素门全部保留，非产品修复或新GPU框架。

r1脚本误写旧摘要文件名，原r0摘要被覆盖；现按真实GoWork移为gpu-result-r1，见[路径纠错](../tmp/r104-frame-profile-20261104/gpu-summary-path-correction-r1.json)。r0日志／脚本仍在，原摘要不可再复读，不声称全部r0原件完整。

## 性能与适用范围

[分项比较](../tmp/r104-frame-profile-20261104/performance-compare-r1.json)为fresh PID各一次同机位10.0467／10.0441s，before fbe＋诊断overlay、after aa；pose推进74→87、Token73→87。GB／MB为十进制：

| 指标 | before→after | 当前样本变化 |
|---|---|---|
| 窗口分配 | 8.2787→6.6567GB | −19.6% |
| 每pose分配 | 111.87→76.51MB | −31.6% |
| GC | 29→22 | 按实记录 |
| Token推进／秒 | 7.266→8.662 | ＋19.2%，不是FPS |

begin／stamp／end／undo四步总等待2.015→2.000s，九点／Undo一致、Save0，无Redo；单步有观察调度噪声，不冒p95或全面编辑无退化。加载14→13.672s仅单次观察。HeapAlloc／Inuse／Sys瞬时值未下降，较晚RSS采样不同时间，未证明净驻留降低。

[ObjectCell基准](../tmp/r104-frame-profile-20261104/bench-r0/result-r0.json)actual4c97，同一基准各一次1s，before仅git旧layout临时overlay：2366→12.27ns/op、1871→0B/op、57→0allocs/op；只承此机制，不推广全程序倍率或全浮点域原机等价。

## 正式图、清理与未运行项

正式actualaa／0.17.52／22614016B，readytrue／exit0、两来源守卫true，FW7bcb／libs14ec固定。PID328640／Doc487bb9f27db58d789e02f53969523448／rev1／cam2／env1／sim1，6146摆放、sample12>11、error=null／paused=false／Save0，进程与base保留。

根亲看[原图一PNG](../bin/0.17.52/acceptance/r104-frame-workspace-r0/formal-original-lit-right-lower.png)，与GPU三图共四图；常规呈现正常、D041黑覆盖保持，本轮未改水序或修复D041。旧330100及诊断327148／324784按EXE停止，三个owned base共181973055B删除；十三新GoWork一次NoForce全清、0失败，四实现WT已归档移除，本维护WT待根合后处理。

未race／整仓／大GPU或性能矩阵／编辑Save／磁盘审计／保存副本冷开／新原PE客户端取证／原机配对像素；全22/off及root128MiB／owner16MiB沿计划。C本维护仅两docs静态，无Go／运行／自行清理；用户独立ANALYSIS、nul／旧六拒绝残留／旧WT不动。下一步优先D041水后置只读对照，静态资料有域冲突，不直接断言Game顺序错，不以隐藏／改作者抹差异。
