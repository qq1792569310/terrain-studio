# R115 稳态打包与局部集合实施计划

2026-11-05；[根审定](../tmp/r115-steady-pack-20261105/approval-r0.json)及[事前expected](../tmp/r115-steady-pack-20261105/expected-r0.json)已落，A／B／C整批实施、集中验收待办，不预填收益。

## 依据、目标与保留合同
- 基线379b7295c1063dd812b0817758749ddebac28ea2，正式产品actual711e47a4ef9ebdd2ed0b52c71770d694d3712f12；[A](../tmp/r115-steady-pack-20261105/lanes/a-proposal-r0.md)／[B](../tmp/r115-steady-pack-20261105/lanes/b-proposal-r0.md)／[C](../tmp/r115-steady-pack-20261105/lanes/c-proposal-r0.md)源审已闭，app／render／mdx与所给0dea同组件，cliff差异不冒同源性能。
- [当前steady](../tmp/r115-steady-pack-20261105/steady-cum-r0.txt)10.03s／10.54CPU的Node／Scalar Prepare及计量、hash／Write为候选依据，嵌套cum不可相加；R113 alloc_space含cold＋steady，不是本轮10s净驻留或正常FPS。
- 只减重复序列化／打包及集合恒true值；矩阵／浮点／WORD／颜色／顺序／摘要字节／身份／原失败优先级、quota、可见覆盖、作者与clock保持。无跨帧cache／池／新ledger／API／IFC／D-01／FW／版本变化。

## 完整三owner接线
- A：BodyKey按原InstanceWorld→stacks→worlds源序，以固定64B LE32矩阵块批Write及固定32B Sum目标，保全部Float32bits／长度域／负零和NaN载荷；不共享可写hint／结果body，不新增定义缓存。Node访客仅bool集合改空值，原hint／typed key／访问顺序／首错保持。
- B：同blob同sampledGeoset复用group palette与normal，最终每run两份UV仍写；每run旧logical len(groups)×48＋144及原分片／额度仍走，跨旧blob重写，不跨对象／World或Ref合并。示例两primitive×三层×两group六run仍在，旧logical1440B／actual720B只是冻结结构例，不冒原图重复比例。
- B保原两遍扫描，仅一个短命map[*sampledGeoset][2]uint32，跨blob及写出前清；预扫仅每blob actual bytes，按compact量一次reserve，不造逐run plan／常驻scratch。原资源／绑定检查时点及晚超限顺序、nonoffset push和primitive均保持。
- B的modelSnapshot／PRE2摘要仅固定块按原记录／字段序批写，保domain、所有长度前缀、raw Live／NodeWorld／binding／几何及最终SHA；不借旧Digest／sample冒等价，不改shader／GPU算术／R112流或R113 COW。
- C：只把scalarOwnedBytesForCount局部map[any]bool改map[any]struct{}，保int(count)×4 hint、全roots／强typed身份、Scalar／Node访客顺序／首错、原sum溢出和1024×count＋4096工作区门；不减费用／退信用／缓存currentColdCounter，也不复写可变pose目录。
- compact Source仍每packet独占；buffer保原高水位，不以len减少当GPU释放。原页released＋finished、旧包冻结／失败归还／resize退休／Close及native scratch清引用均保持，FW必要复制不改；短命map成本须实测。

## 精确写集（10件）
| owner | 白名单 |
|---|---|
| A 2Go | internal/war3/mdx/node_pose.go、node_pose_r115_test.go |
| B 5Go | internal/render/model_pages.go、model_snapshot.go、pre2_frame.go、classic_pack_r115_test.go、classic_pack_r115_gpu_test.go |
| C 1Go＋2docs | internal/app/scalar_runtime.go；docs/R115-STEADY-PACK-PLAN.md、docs/CONSTRUCTION-PLAN.md顶部／唯一R115索引 |
- 旧oracle／gold／费用／BodyKey和摘要格式不改；实际额外编译依赖先报根，不顺带提前R109裁剪、修改D041、冷账或其它框架。

## 独立预期与根集中预算
- A以旧逐word字节流及typed visitor参考比新流／身份／回调顺序和首错；B以旧串行四offset解码／逻辑分片及逐字段摘要oracle，比跨blob、不同g、不整块、−0／NaN／原前序失败；C保旧r86asExpectedOwned与r110 bool参考，不从got冻预期或新增镜像测试。
- CPU恰三包12完整父。mdx：TestR115NodePoseBodyKeyAndAllocationVisit、TestR46NodePoseBudgetAndAllocationOwnership、TestR46NodePoseOutputCacheKeepsDistinctHistory、TestR86axStaticNodeBodyReuseAndConsumers、TestR73DNCGame。
- render：TestR115ClassicCapturePacking、TestR115SnapshotDigestByteIdentity、TestR3RendererPagesOwnedUniformAndLeaseReuse、TestR3RendererPagesRangesLimitsAndFailedPreparation、TestR13PRE2FrameIdentityAndFailureAtomicity；app：TestR86asFrameResultDirectoryAndRoots、TestR86asObservationAndMeasureAtomicity。
- GPU唯一TestR115ClassicCapturePackingGPU一host一PNG，验证共享offset实际shader输入；B独立字面pixel／ROI／blend推导由根首跑前另冻，不从got选点或校色，不跑旧大GPU／race／全仓／Save冷开。
- 根两对正常同机位10s预热／20s，按同Scene累计PresentedFrames差／实长报FPS，Private／WS自然点、无pprof／GC变量覆盖。首baseline actual711e已测约6.8933FPS／client2.265s／Save0，原一次编辑与同PID附五轮均已完成、PID336772已停，不能冒candidate或写baseline未测。
- r0原一次固定9点Undo后，同PID附5轮计时暖态，不新PID／额外warm；r1保原fresh一次。保全部client／author／Apply→Present原值及Undo，不挑单样本好值；正常原图及唯一GPU按根真实capture／读图分层，目标是编辑不退并保FPS／视觉。

## 环境与检查点
- .52／FW7bcb／libs14ec固定；root256MiB含运行base／owner16MiB，根统一CPU／GPU／构建／性能／合并／清理。各owner仅受改Go唯一gofmt及原22／off实际env，C一Go用r115-c-format-r0/go-work，[实际格式／环境记录](../tmp/r115-steady-pack-20261105/lanes/c-run-r0/format-result-r0.json)在lanes/c-run-r0，一Go格式exit0，GOENV实际空／GOWORK与telemetry off／r76实际目录，GC变量未设。
- 原配置／用户分析／nul／旧WT／六GoWork残留、原图和历史验收保持；不新原机／PE／hash／派生或自行清理，不扩GUI／Redo／Save。基线／最终keep进程身份按根票据，不沿用旧PID存活推断。
- C三件保存中文待集中验收检查点，A／B随后根串行合批；当前只有源码／基线与格式静态结果，不承候选分配比例、FPS、Private净省或全面编辑无退化，整体目标继续。
