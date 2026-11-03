# R92d SPN内PREM展开限定验收

2026-11-03。本批补SPN的纯／混PREM消费；实际小MPQ纯PREM子源已画出分离粒子。原图Save0，整体可见覆盖与主目标继续进行，不把本检查点当全部渲染完成。

## 来源与CPU

[计划与完整实现](R92d-SPN-PREM-PLAN.md)9968746已根审合入e0a3dd7c2da9a9f267b55c503338cfe00d850afb。冷门只补PREM，原visit提为同premFrame方法，SPN本帧pose后按旧身份续池并同步派生；共享ID／RNG／信用和唯一接纳，finished未visit退休，不扩附件／粒子子效果／悬挂寿命或预算域。

[CPU首遍结果](../tmp/r92d-spn-prem-20261103/cpu-result-r0.json)退出0；[终态统计](../tmp/r92d-spn-prem-20261103/cpu-totals-r0.json)为6完整父10子、16含父PASS，0fail／skip，两包pass；[环境原件](../tmp/r92d-spn-prem-20261103/cpu-env-r0.json)保留。

六父为`TestR79SceneImportPREMChildClosureAndPolicy`、`TestR84SceneImportEventResourcesAndMark`、`TestR92dEventSpawnPREMChild`、`TestR79PREMEmitPauseHideReuseReframeAndRemove`、`TestR84EventCrossingSpawnSplatPauseSeekHideReframe`、`TestR88bEventSpawnRibbonChild`。CPU承纯／混源、独立LCG／World、续池、pause／reframe、真实消费失败零发布、旧bundle及退休／Close。

[正式构建](../tmp/r92d-spn-prem-20261103/product-build-r0/build-result.json)readytrue／exit0，actualsourcee0a3dd7c，版本0.17.52、FW7bcb／libs14ec不变；维护HEAD不替代EXE与已测来源。

## 受控实际粒子绘制

[首遍会话](../tmp/r92d-spn-prem-20261103/fixture-work-r0/summary.json)runtime与capture通过：elapsed1268ms，Fired／Spawned各增1，其余具名计数0；EventSpawns1、PREMEmitters1、Live8／Drawn8。运行只覆盖纯PREM，不能外推全部混合源场景。

capture completed：Doc2c72ae8668c06ebf84564e785d6705cc，revision1／camera2／env2／sim5，SampleSerial1120＞1118。[根读图记录](../tmp/r92d-spn-prem-20261103/root-visual-review-r0.json)确认[PNG](../bin/0.17.52/acceptance/r92d-spn-prem-r0/frames/spn-pure-prem.png)有8个分离青粒子；父小网格不能充粒子draw，计数也不替代图像。

## 正式原图与D041边界

[正式原图](../tmp/r92d-spn-prem-20261103/visual-product-r0.json)completedtrue，sourcee0a3dd7／PID322008／6146 placements／renderError null／Save0。根亲看[右下PNG](../bin/0.17.52/acceptance/render-errors-r92d-r0/right-down.png)，蓝色面／地板圆盘保持修复，黑矩形仍在；只承本轮一机位，不冒三机位或全图正确。

D041另行诊断实际source96ffb83＋ignored overlay、产品基线1b3，**不是e0a**。[上传前输入对照](../tmp/r92d-spn-prem-20261103/d041-input-review-r0.json)differences[]，只排所选地图BLP／9级mip／15个RGBA采样点及选项的CPU输入候选，不冒GPU读回、原机像素或native可见资格。六平面／scale片段新事实与三项最窄缺口见[精确需求](D041-NATIVE-VISIBILITY-REQUEST.md)，未证明声明extent导致D041真实cull，不作覆盖建设前置。

未跑race、全仓、大GPU、性能、编辑或保存冷开／恢复矩阵；不启游戏模拟、不更改原图、旧报告或合同。

## 归档与停止

[实现归档清理](../tmp/r92d-spn-prem-20261103/implementation-merge-r0.json)及[B工具归档](../tmp/r92d-spn-prem-20261103/event-frame-archive-r0.json)保持来源，新wt已正常清除。[cleanup-r0](../tmp/r92d-spn-prem-20261103/cleanup-r0.json)记录3处新GoWork与fixture owned133410B base清成功；PID309148成功后工具finally terminate＋wait导致exit1，不作产品失败，旧6处GoWork未动。

[D041诊断清理](../tmp/r92d-spn-prem-20261103/d041-cleanup-r0.json)已清其GoWork／base／probe wt。[旧正式PID320732](../tmp/r92d-spn-prem-20261103/previous-product-stop-r0.json)已核身份停、Wait并仅清自有60657685B base；最新正式PID322008保留，实际EXE仍e0a，不因本维护重建。
