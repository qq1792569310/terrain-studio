# R102 普通LITE源Type门控限定验收记录

2026-11-04。raw采样／设备归一、定向CPU／GPU、正式构建与原图常规新帧完成限定验收，见[根汇总](../tmp/r102-lite-type-gate-20261104/verification-summary-r1.json)。整体渲染目标继续，范围见[计划日期更正](R102-LITE-TYPE-GATE-PLAN.md)，状态只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 来源与改动

原10件集成源`5a269cbc089e65993058690fe0ac543febf211e1`保raw采样CPU与r0记录；设备合同6052b33与B三Go d42a4cf集成源`433a26e8de144bdc8ebb4463c5dedc85788e2879`，承新增设备CPU／GPU r1、最终build与正式新帧。维护HEAD不替代任一实际来源，不因文档重建EXE。

A产品保Type0原world×pivot点光、非0负第三基raw方向且无t／pivot／归一，ABI3沿原盐；色／五轨／visibility不变。C canonical／Quote／typed账及Point／XZY桥已有，不改C产品。B只在原灯表pack对非Point非零方向每盏归一一次，保raw／Point／零方向既有ambient语义；不改shader／FW或新增存储／预算域。

## 分层CPU与GPU记录

[原CPU汇总](../tmp/r102-lite-type-gate-20261104/cpu-summary-r0.json)：四完整父／两包／三子＝7PASS、0FAIL／SKIP，exit0，首轮无复跑，沿actual5a保留且不重跑。A纯核与C原R80父分层承ordinary／derived、Point／XZY／隐藏／报价，不冒真实冷导入图库。

新增actual433两完整父`TestR102LocalLightDeviceDirection`／`TestR80LocalLightPacketModelAndTerrain`首遍exit0，承设备unit、raw不改、Point／零向量及旧packet冻结。[整父并集](../tmp/r102-lite-type-gate-20261104/cpu-final-union-r1.json)六父／三子＝9PASS、0FAIL／SKIP；原四父沿5a未重跑，不冒六父同源一次执行。

GPU r0按当时V3目标1PASS／exit0、三图原件保留；[r0记录](../bin/0.17.52/acceptance/r102-lite-type-gate-r0/actual-r0.json)的blue255仅证明旧raw-dot实现，不是native完整视觉通过。其后是规范层更正，不记作新增GPU失败。

GPU r1 actual433唯一`TestR102LocalLightSourceTypeGPU`首遍1PASS、0FAIL／SKIP、exit0；[r1实际记录](../bin/0.17.52/acceptance/r102-lite-type-gate-r1/actual-r1.json)一个host三图，源Sample仍ABI3／raw长2，独立expected先冻、不据got校准。

| 源Type／Point | War3 raw样本 | r0当时V3 Want＝Center | r1设备层 Want＝Center |
|---|---|---|---|
| Type0／true | (20048,30080,40056) | (32,32,32,255) | (32,32,32,255) |
| Type1／false | (0,0,-2) | (32,32,255,255) | (32,32,159,255) |
| Type2／false | (0,0,-2) | (32,159,32,255) | (32,159,32,255) |

据微软[设备方向变换](https://learn.microsoft.com/en-us/windows/win32/direct3d9/camera-space-transformations)与[Direction输入定义](https://learn.microsoft.com/en-us/windows/win32/direct3d9/d3dlight9)，raw可非单位、设备方向需归一；XZY桥后raw(0,-2,0)与新pack(0,-1,0)分层，Type1蓝(.125+.5)×255→159。零方向只是V3兼容，不作微软允许零向量的保证。

根已亲看r0／r1各三GPU PNG；r1实际120×64、中心5×5／±2，Doc“R102灯源类型实际GPU”／Scene901／rev1／cam1／env1／sim1，sample／token／submission1→2→3、epoch1／flights3／slot0→1→2。仅真实Compile／Sample→映射→terrain设备消费，不外推app冷导入全链、全部家族或原机像素。

## 正式构建、图像与资源收口

最终EXE actual433／0.17.52／22611456B，readytrue／exit0，source.preserved及runtimePackage.sourcePreserved均true，FW7bcb／libs14ec固定；位于`bin/0.17.52/433a26e8de144bdc8ebb4463c5dedc85788e2879/r102-product-r1/`。中间5a构建记录保留，不作最终来源。

正式PID328184／Docc9aaee21efc815f61e3349889cb1bcbd／rev1／cam2／env2／sim1，6146摆放、sample12>11、renderError=null／paused=false／Save0。[目视回执](../tmp/r102-lite-type-gate-20261104/visual-review-r1.json)承根亲看最终三GPU＋正式一图共四张；另曾看旧r0三GPU，合计七张，不含中间5a正式图。

正式一机位`formal-original-right-lower.png`水下地面／装饰正常，D041黑覆盖保持；此常规图不代三Type设备分支或原机像素。已有Game字段闭项不重开，D041不阻独立覆盖工作。

[旧正式清理](../tmp/r102-lite-type-gate-20261104/formal-owned-cleanup-r1.json)按精确EXE停328260、HasExited=true／ExitCode=null；[中间进程回执](../tmp/r102-lite-type-gate-20261104/intermediate-product-cleanup-r0.json)承315620停止。各仅删60657685B自有base，共121315370B，不触原图；最终328184及base保留。

## 环境与边界

原三owner及设备增量格式／actualenv和expected原件按根稳定lanes留存，完整22seed／off、r76 telemetry、GOENV空、GOWORK／GOTELEMETRY off，GC不设。[十个新GoWork](../tmp/r102-lite-type-gate-20261104/owned-gowork-cleanup-r1.json)全部一次NoForce删除、0失败／重试；旧六处拒绝残留不动。

初三WT、B设备WT及A设备源审WT均已根归档移除；本维护WT由根合后处理，不预填已清。旧暂停WT／nul保持，根128MiB／owner16MiB范围不扩。

未race／整仓／性能矩阵／旧大GPU／新增编辑Save冷开或原机配对；C仅本报告与施工表两文档静态维护，不Go／产品／HTTP／额外采样／配置访问／文件hash／清理或派生。已提交计划／当前合同及旧验收冻结，所有原图会话Save0；渲染错误与覆盖优先，性能仅穿插。
