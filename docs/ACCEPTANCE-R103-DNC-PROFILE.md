# R103 DNC两键PROFILE限定验收

2026-11-04。本轮输入选择、真实Prepare／同Doc恢复／新Doc冷建、正式构建及常规新帧完成限定验收，见[根汇总](../tmp/r103-dnc-profile-20261104/verification-summary-r0.json)。整体渲染目标继续，当前状态仅见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 来源与改动

基线661ae7bb；[计划](R103-DNC-PROFILE-PLAN.md)提交6880bd8、完整实现e1e377a合为实际CPU／build／原图源`4b0cadc4105993f6f6aff14f315eb3eadef1dfb2`。本维护HEAD不替代实际来源，不因文档重建EXE。

唯一产品resources.go在原共享单pass只对`[Misc]ScaledAnimTime/DayHours`保引号感知首token／首见，重复section不重置，显式空不被后项修补。基础四文件先值胜，MiscGame→campaign→map逐键覆盖、缺键才保低层；坏winner／坏读不降格回落，其它键冲突及原Fog链保持。

沿现profile／read／record及DNC配置／身份／计费／恢复，无新增常驻目录、泛用parser或公共API；序列选择、时钟算法、CLight、Fog消费者、renderer／shader／ABI／版本不改。

[A既有文本源审](../tmp/r103-dnc-profile-20261104/lanes/a-native-r0/source-conclusion-r0.md)直接闭两键各index0与02A4B0逐section/key取层，结合371的PROFILE首链；不从雾getter单独外推。原件路径／大小／mtime见[输入身份](../tmp/r103-dnc-profile-20261104/native-input-identity-r0.json)，不以research HEAD代替原件或新增原机取证。

## 集中CPU与独立预期

actual4b首轮`./internal/sceneimport`四完整父／11子＝15PASS，0FAIL／SKIP、exit0：新`TestR103DNCProfileLayeringAndDuplicatePolicy`、`TestR103DNCProfilePrepareRecoveryAndColdReopen`及旧`TestR73SceneImportDNCTime`、`TestR72SceneImportNativeInputs`，无修复／复跑或并集换源。

[根事前字面合同](../tmp/r103-dnc-profile-20261104/independent-input-freeze-r0.json)承基础8／32、三层后4／16、重复逗号6／24、坏首值及非目标冲突拒绝；测试补齐七候选、重复节／引号／大小写，不从got回填expected。

公开链实际由ReadOpenRules→Document→Prepare穿过先行重复键读者，双DNC定义／快照入原目录；独立hour12、8／32与4／32分别得FrameMS3000／1500，跨2500颜色键呈白／黑LIGHT。恢复保同源定义／state／snapshot，新Doc身份独立、旧快照与原成员不变；此CPU范围承真实冷入口的配置与快照，不冒renderer冲突分支像素。

## 正式构建与实际新帧

actual4b EXE 0.17.52／22611456B，readytrue／exit0，source.preserved及runtimePackage.sourcePreserved均true，FW7bcb／libs14ec固定；产物位于`bin/0.17.52/4b0cadc4105993f6f6aff14f315eb3eadef1dfb2/r103-product-r0/`。

正式PID330100／Doc903407d2f0afb8fe801d34df3fbd9266／rev1／cam2／env1／sim1，6146摆放、sample10>9；completed／presented UTC均已记，renderError=null／paused=false／Save0。

[根目视回执](../tmp/r103-dnc-profile-20261104/visual-review-r0.json)承亲看[开灯／fogoff右下PNG](../bin/0.17.52/acceptance/r103-dnc-profile-r0/formal-original-lit-right-lower.png)：水底、地表与装饰正常，D041黑覆盖保持，非其修复。此一机位仅承常规呈现；冲突语义及真实LIGHT差值由CPU承，不冒原机配对、性能或保存冷开。

## 环境、清理与边界

两Go唯一gofmt与actualgoenv均exit0，继承完整22seed／off，实际r76 telemetry、GOENV空／GOWORK off，GOGC／GOMEMLIMIT清空；CPU／构建／产品由根集中执行，C本维护未Go或运行产品。

旧328184精确EXE Kill／Wait已停，仅其实际owned base60657685B删除；新330100及base保留。三个新GoWork一次NoForce全清、0失败，旧六拒绝残留／旧WT／nul未动。A只读WT已归档移除，本WT待根合维护后处理，不预填已清。

未race／整仓／新GPU或旧大GPU矩阵／性能／编辑Save／磁盘审计／保存副本冷开／原PE客户端新取证。所有原图会话Save0；根128MiB／owner16MiB及原图保护保持。CLight只保待证域，D041已交Game字段不重开、不作其它覆盖的前置；渲染错误与覆盖优先，性能仅穿插。
