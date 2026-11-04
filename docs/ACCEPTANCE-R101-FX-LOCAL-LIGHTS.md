# R101 PRE2／RIBB局部受光集中验收记录

2026-11-04。CPU按父并集、GPU r1、正式构建及原图一新帧完成限定验收；入口失败与清理路径纠错原件保留，不冒首遍全绿或全图正确。整体渲染目标继续，D041黑覆盖未修；当前阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 来源与实现范围

[完整计划](R101-FX-LOCAL-LIGHTS-PLAN.md)与R101A说明集成源`1cf53d5b27f2a24e67de0bddc74f947b7a7a548d`共29件；CPU actual1cf。A唯一GPU测试合法输入修复2631fa1合为`f154d91158c2e126e63f4bdb8168fa330134270c`，GPU与正式build actualf154；B产品与1cf相同。[验证汇总](../tmp/r101-fx-local-lights-20261104/verification-summary-r0.json)分域记录，维护HEAD不替换实际来源。

PRE2／RIBB按所属模型owner复用现Unit额度与八槽，直接push、不占chunk行，不逐粒子／emitter重选；这是V3政策，不冒完整原生设备状态继承。保PRE2 disable bit0、RIBB逐层Unshaded、全局Lighting与原DNC／法线桥／颜色alpha／blend／排序模拟。

PRE2 push112B／RIBB48B；每页64B inverseView由冻结View求而非Eye，binding8复原world点、binding7沿现灯表；原quad／projection×VIEW／geomhash保持。64页4KiB仅逻辑payload，PerFlight实际复制／对齐、头及driver另计，沿原owner Destroy／预算。weather只适配布局与合法绑定、count0／cfg9仍不受光，无C输入／公共API／FW改动。

## CPU实际结果

[最终按父并集](../tmp/r101-fx-local-lights-20261104/cpu-final-union-r0.json)：actualsource1cf53d5，四完整父／11子＝15PASS、0FAIL／SKIP。

- r0四父中根漏`TERRAIN_V3_R71_EXPECTED_PATH`，R71在readOracle入口失败；其余三父通过。原件保留，不将入口失败归产品或宣称四父首遍全绿。
- r1只补原期望路径并完整复跑`TestR71WeatherRendererConsumers`通过，产品与expected均未改；其他三父保r0来源，没有重跑整四父。
- 范围为新`TestR101FXLocalLightOwnershipAndFreeze`，直接旧R13 PRE2材质、R16 RIBB材质与R71 weather父；承owner／旧包／View逆及旧weather消费者，不冒GPU实际像素。

## GPU入口失败与实际三图

[GPU r0原件](../tmp/r101-fx-local-lights-20261104/gpu-result-r0.json)失败于MDL非法static Translation语法，尚未创建host／capture或产生got；不是像素产品结果。[事前expected冻结](../tmp/r101-fx-local-lights-20261104/independent-expected-freeze-r0.json)保留。

A仅修唯一GPU输入文件的合法Stand0..10000及两条constant单键Translation，位置offset／expected保持；[预跑批准](../tmp/r101-fx-local-lights-20261104/gpu-fixture-r1-approval.json)与修复源审保留。根只执行GPU r1，未重CPU：唯一父1PASS、0FAIL／SKIP、exit0，一host三actual PNG，首次真实运行通过，不冒无入口失败。

实际[GPU目录](../bin/0.17.52/acceptance/r101-fx-local-lights-r0/actual-r0.json)记录Doc“R101两族效果局部灯”／Scene901／rev1／Cam2／sim1、Env1→1→2，sample／token／submission1→2→3，epoch1／flights3／slot0→1→2，320×240，completed／presented均非零。文件槽名r0不表示失败的GPU r0有图。

根亲看local-off／local-on／global-off三图，四FX区与背景的expected／center全等：off受光区32灰、Unshaded白；on受光区(32,159,32)、Unshaded仍白；global-off四区皆白。承两族实际receiver与资格门，不承完整native设备组继承或原机像素；旧flight由CPU覆盖。

## 正式原图与清理

正式EXE actualf154，0.17.52／22611456B，readytrue／exit0，source.preserved与runtimePackage.sourcePreserved均true，FW7bcb／libs14ec固定。PID328260保留，Doc8398d911cdd420d49b86077cd79d224f／rev1／cam2／env2／sim1／sample12>11，6146摆放、error=null、paused=false、Save0。

[读图回执](../tmp/r101-fx-local-lights-20261104/visual-review-r0.json)承根亲看第4张formal-original-right-lower.png：水下地面与装饰正常，D041黑覆盖仍在；仅一机位常规呈现，不代FX目标分支、全图或原机配对。前三张GPU图与正式图分层，不以维护提交重建产品。

[旧正式／base回执](../tmp/r101-fx-local-lights-20261104/formal-owned-cleanup-r0.json)：旧326156已不存在，ExitCode未取得；首轮误拼work根base，目标不存在、未删除文件，后按rg发现的真实自有documents路径删除60657685B旧base，新正式／base保留，不写成全程无清理错误。

[GoWork回执](../tmp/r101-fx-local-lights-20261104/owned-gowork-cleanup-r0.json)为八项一次NoForce／无重试全删除、0失败，旧6拒绝残留不动；三初始实施WT、GPU修复WT及09专门源审WT均已归档移除。本维护WT由根合后处理，不预填已清。

## 环境与未运行范围

原格式／shader／独立expected及源审原件沿根稳定lanes保留；当前C只做四文档静态维护，不运行Go／测试／build／产品／HTTP或新采样。R101计划、R101A入账、R100追加及旧验收冻结。

未race／整仓／旧大GPU矩阵／性能／新增编辑Save冷开或原机逐像素配对；不新取PE／客户端事实、访问配置、计算文件hash、清理或派生。根round128MiB／owner16MiB、0.17.52／FW7bcb／libs14ec及原图Save0边界保持，旧6处拒绝残留／暂停WT／nul不动。
