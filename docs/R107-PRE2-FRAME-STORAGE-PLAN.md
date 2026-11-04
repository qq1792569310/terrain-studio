# R107：PRE2整帧几何存储计划

2026-11-04，当前基线`78dbb85eec14876a61277bd143efd9d96323c928`；根已核产品Go／cmd／scripts／依赖与pins等同既测`d6f6cb7e74891b23b4904db73411e2d009134863`。根已审定，B完整七Go已落`3fd34d023900f5d590ffb28a9cb88b70a20181d7`，本计划以该完整实现为父源保存第一待验检查点；集中CPU／GPU／candidate及正式验收待办，旧d6基线已测，不写成未测。唯一阶段与正式产品来源见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 选定范围与所有权

沿已冻[B设计](../tmp/r107-pre2-storage-20261104/lanes/b-storage-proposal-r0.md)与[C生命周期源审](../tmp/r107-pre2-storage-20261104/lanes/c-lifecycle-review-r0.md)，只改renderer内部等价存储。C／app产品、公共API、IFC／D-01、shader／FW／pins均不改，不新建池／模式或跨renderer缓存。

1. 以整帧连续V／I arena承全部非retired draw正文，附带最大单draw所需order／depth数值工作区；当前pre2Frame持一份，renderer仅持唯一spare。先按原emitter序建并验证目录、统计总量，再一次reserve，按原draw序切固定段且cap截到本段；禁止增长后让前段挂旧数组。
2. 保`pre2QuadGeometry`原wrapper，生产改Into写已付费段；head→tail、每draw从0起的索引、WORD回绕、深度堆相等顺序、逐float运算／hash／材质／clock保持。R104页scratch按原q24顺序复制及FW同步副本保持，仍生成每个顶点，不承诺去掉两道copy。
3. Prepare只借唯一spare，借出即移走；绝不借／写当前modelFrame正文。candidate归还的defer覆盖整次Prepare，PRE2后Ribbon／Weather／GroundSplats／Sky／finish任一失败均拆candidate V／I借片、归还数值arena，旧frame／样本身份／hash／Live不变。
4. 只有整frame成功发布才拆旧current的V／I借片并转spare，不持旧classicFrame／emitter／source。packet／progress已冻身份，GPU页／push／upload独立，成功后CPU arena可复用但不得提前退旧GPU Ref／页lease；released＋finished双门沿原链。
5. SetView成功也不清当前frame，旧camera的matches阻capture，旧arena保至真正成功替换或显式退场；失败／同View不动。新帧无PRE2／无quad、SetSuspended状态切换、presentationPending(true)、Close均沿原清帧边界将current及spare真置nil；暖恢复新renderer不跨owner借还。无app钩子或新CP字段。

## 实际容量与增长峰值

6. arena正文按`cap(V)*sizeof(Vertex)+cap(I)*4+cap(order)*sizeof(int)+cap(depth)*sizeof(pre2Depth)`计，不用len冒省。当前arena归原PRE2 OwnedBytes；唯一spare入`pre2HeldBytes`及`terrainAuxiliaryBytes(withFrame)`，cliff恢复只补spare，已计当前体不再重复加。
7. 借出spare仍计完整cap；reserve先付旧current／GPU页／R104scratch、candidate旧cap、全部新增长数组全量和其余正文／getter同时峰值，不只付差额。成功后记实际cap，无额度放宽；排序工作区不再逐draw虚计后又重复收arena。Close释放数值cap，不把逻辑账下降写成RSS下降。

## 精确七Go与两文档

| owner | 完整写集 |
|---|---|
| B五产品 | `internal/render/pre2_geometry.go`、`pre2_frame.go`、`model_sample.go`、`renderer.go`、`cliff_recovery.go` |
| B两测试 | 新`internal/render/pre2_storage_r107_test.go`；`pre2_directory_r86f_test.go`仅第二次Prepare的held等式补spare实际cap，原目录／payload限额与失败不发布门保持 |
| C两文档 | 本计划、`docs/CONSTRUCTION-PLAN.md`顶部／索引；其余现行合同／历史报告／R108更正及用户ANALYSIS不改 |

## 固定集中验证

CPU只一包`./internal/render`六完整父：新`TestR107PRE2FrameStorageReuse`；旧`TestR13PRE2QuadNativeReference`、`TestR86kPRE2Float64MathAndGeometry`、`TestR13PRE2FrameIdentityAndFailureAtomicity`、`TestR13PRE2FlightCopyOnWriteAndReceipt`、`TestR86fPRE2DirectoryOutsidePayloadPool`。

新父以三次同规模A／B／A、同slab分段cap、缩规模实际cap、增长全量峰值拒绝、PRE2后段真实失败及旧帧capture、零quad／暂停／pending／Close、SetView成功／失败和旧packet／lease独立为辨别点。复用现合法资源错误，不加产品注入；原R13字面顶点／索引／16385处WORD回绕／深度堆序及R86k IEEE门保持，Into与wrapper互比不替代独立expected。

唯一GPU复用`TestR101FXLocalLightGPU`三图，沿R104已合法的新输出槽适配，输入／ROI／像素及身份门不变；不新台架，不扩旧大GPU矩阵。GPU通过不能替代实际性能或原机像素。

根复用R104同工具，在已冻d6 baseline基础上只做candidate一次同机位10s＋brush.begin／stamp／end／undo（无Redo），九点／Undo恢复与Save0保留；自然内存取同阶段Windows／Heap观察，再新正式源原图一完成PNG及真实receipt，旧正式保至新源成功。原图PNG只承正常呈现，D041不作为本优化效果或已修事项。

结果按实列窗口TotalAlloc／每pose分配、GC、发布pose数／Token推进量、Windows及Heap字段和单样本编辑等待；TokenHz不是FPS，累计约970MB热点不预报全消失，不以cap／账面下降或异时RSS称净省，不报p95或全编辑性能无退化。

## 环境、来源与保护

根集中CPU／GPU／构建／实际性能与正式图，owner仅授权后受改七Go唯一全22seed／off格式及actualgoenv，用新versioned GoWork；沿r76真实telemetry／GOENV空／GOWORK与GOTELEMETRY off，不设GC变量。完整实现与本计划集成为第一待验检查点，实际验收后另保存限定收口。

round仍`tmp/r107-pre2-storage-20261104`≤128MiB，B／C各≤16MiB；0.17.52／FW7bcb／libs14ec固定。根负责新槽／临时进程清理，旧WT／六处残留／nul／用户分析不动；原图只读，禁止config访问／文件hash／PE／IDA／RPM／客户端／派生。无race／整仓／新存盘冷开／性能大矩阵，本批不恢复R108候选或重开D041。
