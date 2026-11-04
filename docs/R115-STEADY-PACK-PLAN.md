# R115 稳态打包、目录借用与局部集合实施计划

2026-11-05；[首批审定](../tmp/r115-steady-pack-20261105/approval-r0.json)／[expected-r0](../tmp/r115-steady-pack-20261105/expected-r0.json)及[目录借用补充审定](../tmp/r115-steady-pack-20261105/approval-r1.json)／[expected-r1](../tmp/r115-steady-pack-20261105/expected-r1.json)已落。首批C→a4fa5c2、A→ee93b14、B→bbe397e已串合；B2补模块实施／全批集中验收待办，不预填通过或收益。

## 依据、目标与保留合同
- 诊断基线379b7295c1063dd812b0817758749ddebac28ea2，正式baseline产品actual711e47a4ef9ebdd2ed0b52c71770d694d3712f12；当时app／render／mdx与0dea同组件，cliff差异不冒同源性能。首批源bbe397e已含A／B／C改动，不冒已验EXE。
- [A](../tmp/r115-steady-pack-20261105/lanes/a-proposal-r0.md)／[B](../tmp/r115-steady-pack-20261105/lanes/b-proposal-r0.md)／[C](../tmp/r115-steady-pack-20261105/lanes/c-proposal-r0.md)／[B2](../tmp/r115-steady-pack-20261105/lanes/b2-proposal-r0.md)为范围原件；[steady](../tmp/r115-steady-pack-20261105/steady-cum-r0.txt)10.03s／10.54CPU只支持热点候选，嵌套cum不相加，R113 cold＋steady alloc_space不是10s净驻留／FPS。
- 仅减重复序列化／打包／目录复制与集合恒true值；矩阵／浮点／WORD／颜色／顺序／摘要字节／身份／原失败优先级、quota、可见覆盖、作者和clock保持。无跨帧cache／池／新ledger／API／IFC／D-01／FW／版本变化。

## 完整接线与旧帧隔离
- A：BodyKey按原InstanceWorld→stacks→worlds源序，以固定64B LE32矩阵块批Write及固定32B Sum目标，保全部Float32bits／长度域／负零和NaN载荷；不共享可写hint／结果body，不新增定义缓存。Node访客仅bool集合改空值，原hint／typed key／访问顺序／首错保持。
- B：同blob同sampledGeoset复用group palette与normal，最终每run两份UV仍写；每run旧logical len(groups)×48＋144及原分片／额度仍走，跨旧blob重写，不跨对象／World或Ref合并。两primitive×三层×两group六run的1440logical／720actual只是冻结结构例，不冒原图重复比例。
- B保原两遍扫描，仅一个短命map[*sampledGeoset][2]uint32，跨blob及写出前清；预扫仅每blob actual bytes，按compact量一次reserve，不造逐run plan／常驻scratch。原资源／绑定检查时点及晚超限顺序、nonoffset push和primitive均保持。
- B的modelSnapshot／PRE2摘要仅固定块按原记录／字段序批写，保domain、长度前缀、raw Live／NodeWorld／binding／几何及最终SHA；不借旧Digest／sample冒等价，不改shader／GPU算术／R112流或R113 COW。
- C：仅scalarOwnedBytesForCount局部map[any]bool改map[any]struct{}，保int(count)×4 hint、全roots／强typed身份、Scalar／Node访客顺序／首错、sum溢出和1024×count＋4096工作区门；不减费用／退信用／缓存冷账或复写可变pose目录。
- B2：prepareDerivedModels顶层tokens及stage入口只按值借四图，next随值头独立；本stage遇首个未登记models[SourceKey]，在source()写前用局部bool控制完整clone一次。已登记来源即使新增实例只改私有实例／next，不复制；空来源也有models登记，不按纹理／几何len决定分离。
- B2已核source()四图writer及嵌套RIBB纹理写，source／编号／写序不改；中途失败只留私有图。旧scene／CP／冻结帧保全，CP原clone／深拷、各成功发布点保持；多次调用各新来源仍各复制，不新永久flag、cache或跨调用所有权框架。
- compact Source每packet独占、buffer保原高水位；原页released＋finished、旧包冻结／失败归还／resize／Close及native scratch清引用保持，FW必要复制不改。实际缩小不退旧logical信用或假称释放GPU容量，短命map／借用收益须实测。

## 精确写集（13路径）
| owner | 白名单 |
|---|---|
| A 2Go | internal/war3/mdx/node_pose.go、node_pose_r115_test.go |
| B首批5Go | internal/render/model_pages.go、model_snapshot.go、pre2_frame.go、classic_pack_r115_test.go、classic_pack_r115_gpu_test.go |
| B2补充3Go | internal/render/model_classic.go、pre2_derived.go、model_tokens_r115_test.go |
| C 1Go＋2docs | internal/app/scalar_runtime.go；docs/R115-STEADY-PACK-PLAN.md、docs/CONSTRUCTION-PLAN.md顶部／唯一R115索引 |
- 首批10路径由approval-r1补至13；旧oracle／gold／费用／BodyKey／摘要格式不改，额外编译依赖先报根。不提前R109裁剪、不改D041／冷账或其它框架，本次C只两docs。

## 独立预期与根集中预算
- A以旧逐word流／typed visitor参考比字节、身份、顺序和首错；B以旧串行四offset／logical分片及摘要oracle核跨blob、不同g、−0／NaN和原前序失败；C保r86asExpectedOwned／r110 bool参考。B2按旧token编号／next前缀、空来源登记及拒绝后重试独立核旧scene／CP／帧，不从got冻预期。
- CPU三包共15完整父。mdx五父：TestR115NodePoseBodyKeyAndAllocationVisit、TestR46NodePoseBudgetAndAllocationOwnership、TestR46NodePoseOutputCacheKeepsDistinctHistory、TestR86axStaticNodeBodyReuseAndConsumers、TestR73DNCGame。
- render原五父：TestR115ClassicCapturePacking、TestR115SnapshotDigestByteIdentity、TestR3RendererPagesOwnedUniformAndLeaseReuse、TestR3RendererPagesRangesLimitsAndFailedPreparation、TestR13PRE2FrameIdentityAndFailureAtomicity；补三父：TestR115ModelTokenBorrowAndFork、TestR3RendererClassicPersistentDefinitionAndSourceTokens、TestR13PRE2DerivedRecoveryAndRetirement。
- app两父：TestR86asFrameResultDirectoryAndRoots、TestR86asObservationAndMeasureAtomicity；不新mirror测试、不race／全仓／Save冷开或扩大其它旧矩阵。
- GPU仍唯一TestR115ClassicCapturePackingGPU一host一PNG；[根首跑前像素冻结](../tmp/r115-steady-pack-20261105/gpu-expected-freeze-r0.json)引用独立字面oracle，五个3×3控区45像素、两对象12run／logical2880actual1440，保全部原shader与RGBA／ROI门，不从got选点／校色，不冒native像素。
- 根正常两对同机位10s预热／20s，以同Scene累计PresentedFrames差／实长报FPS，Private／WS自然点，无pprof／GC覆盖。首baseline actual711e约6.8933FPS／client2.265s／Save0及附五轮均已完成，已停336772，不冒candidate或写未测。
- r0原一次固定9点Undo后，同PID附5轮计时暖态，不新PID／额外warm；r1保fresh一次。保全部client／author／Apply→Present／Undo原值，正常原图与唯一GPU按真实capture／读图分层，不挑单样本好值。

## 环境与检查点
- .52／FW7bcb／libs14ec固定，root256MiB含base／owner16MiB；各owner仅受改Go唯一格式及原22／off实际env，C一Go[既有记录](../tmp/r115-steady-pack-20261105/lanes/c-run-r0/format-result-r0.json)exit0、GOENV空／r76实际telemetry off。B首批格式原件已归lanes/b-run-r0；B2仅三Go格式／actualenv用r115-b2-format-r0，根集中CPU／GPU／构建／性能／合并／清理。
- A／B／C首批三WT已根NoForce清理，基线／最终keep身份及base按根票据；不沿用旧PID存活推断。原配置／用户分析／nul／旧WT／六GoWork／原图及历史保护，不新PE／hash／派生／GUI／Redo／Save或自行清理。
- 本C仅两docs中文补充待验提交，不Go或产品；首批源码已齐、B2待集中，格式／源审不冒correctness通过或分配／FPS／Private／编辑收益，根合齐后集中裁定，整体目标继续。
