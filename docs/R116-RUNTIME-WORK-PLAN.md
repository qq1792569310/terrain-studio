# R116 运行时岸浪WORLD与最终PRE2绘制实施计划

2026-11-05；根先行落盘[岸浪审定](../tmp/r116-memory-load-20261105/approval-shore-r0.json)与[renderer补充审定](../tmp/r116-memory-load-20261105/approval-render-r0.json)，完整实现及[限定验收](ACCEPTANCE-R116-RUNTIME-WORK.md)已收口。[总汇](../tmp/r116-memory-load-20261105/verification-summary-r0.json)限接纳固定计算／拒绘几何简化与当前单图／暖态样本；实际产品、分源CPU／GPU与保留预览只见[当前表](CONSTRUCTION-PLAN.md#当前状态)，不承整体加载／物理内存／全部编辑目标完成。

## 目标、证据与保留边界

- 基线d7f91ae236157c08a55acbf7019748231e0f376d，产品与形成时已验actual69cf34efe52f4bf652882bebd3e85fca08aa5966同源；根正常基线已测；各会话／最终预览只按新票据，[profile停止](../tmp/r116-memory-load-20261105/profile-stop-r0.json)／[正常基线停止](../tmp/r116-memory-load-20261105/normal-baseline-stop-r0.json)按真实身份，旧R115预览不据历史记录推存活。
- 根[current memory](../tmp/r116-memory-load-20261105/memory-baseline-r0.json)及[累计分配](../tmp/r116-memory-load-20261105/heap-alloc_space-cum-r0.txt)证WarmClone／detachPool与重复ShoreModelWorld热点；10s分配增5,296,569,952B／GC16，ShoreModelWorld累计2044.19MB含cold＋steady，不冒窗口净驻留／可直接节省量，嵌套cum不相加。
- [C冷归属](../tmp/r116-memory-load-20261105/lanes/c-proposal-r0.md)已核R86请求cache／编码BLP源／BorrowGeometry／冷信用叶收据与成功fork退场；body变体小候选撤回。A头数组／原型小项不施工，不另加缓存／ledger／延期首编辑或改质量／mip。
- globalStep独立候选成功先提交，pose另候选到完整出版成功才接纳；不能合一次clone、删池写或随pose失败撤已接纳globalStep。pending／reframe原同身份重送快路保持。

## 最薄接线及失败原子性

- [A纯核定案](../tmp/r116-memory-load-20261105/lanes/a-shore-basis-proposal-r2.md)／[C调用定案](../tmp/r116-memory-load-20261105/lanes/c-runtime-proposal-r2.md)锁唯一内部Go出口：`mdx.RepositionShoreModelWorld(world [16]float32, position [3]float32, zRotation float32) ([16]float32,error)`。
- 可信前提是world由同rotation的ShoreModelWorld产生，selection.Rotation在槽生存期只读；保原初构入口，不重验basis或给effectModel加字段／身份／cache，恢复／编辑重建沿原owner与Source／代次。
- helper余13字按位保留，仅更新平移；保finite(position＋rotation)和原zero／error返回。abs(rotation)低于0x34800000直接赋position保-0；否则按原右矩阵三项+0后加position的p2ieeeStore更新，保阈值／负零／float落点，不重做p2sincos或改为近似矩阵算法。
- C仍每pose执行完整ShorePose，校验当前ground／view／TypeHeight／phaseZ；本次三position与world[12:15]的Float32bits相同直接保原WORLD，否则调helper。动态phaseZ、地形水位变化同样免重算旋转，不只覆盖静态命中。
- world只写本chunk候选副本；后续Node／Scalar／PRE2／RIBB／附件／灯／事件、SampleSerial／clock／工作量上界、联合quote／Narrow／快照／最终提交及全部错误尾原样。失败保旧chunk／bundle，旧flight不覆写，不降预算或退信用。

## B完整校验与最终绘制分离

- [B源审方案](../tmp/r116-memory-load-20261105/lanes/b-runtime-proposal-r1.md)按根选择只前置实际错误条件：完整snapshot／代／绑定／ABI／来源／目录、全部Live Age／长度门与原head／tail／Stage／Atlas首错保原PRE2阶段；不新finite门或通用校验框架，不让后续Times错误抢原坏粒子错误。
- 原收集10000前缀、不回填、晚R109过滤与排序都保持；最终仅accepted构造原quad／WORD／stream与geometry hash，未接受项V/I空且不伪造旧geometry hash。完整snapshot digest仍在私有completed v2中，加来源／绑定／eligible／collected／accepted目录、View／uniform／projection及原q24序。
- 主ModelSampleHash缺无receiver slots项也可改变，不声称所有旧私有hash逐字等价；资产Key／ABI、公开DTO、shader／灯数学／保存不变。复用原denied map，仅去拒绘普通自身或无实际几何的PRE2 receiver choose，混合RIBB／非普通／shore／derived／世界尾迹与全部LocalLight生产者、Terrain／Unit额度／评分／R106格cache保留。
- arena只为accepted真实cap及增长旧新并存付费，完整逻辑目录／Live getter工作区、旧current／spare／全部GPU页held照计；不新额度／退款／virtual账。reserve后移所需极端峰值错误晚于Times的差异获批；失败归还候选spare、不发布，旧packet／lease／released＋finished退休全保。

## 精确总白名单（15件）

| owner | 文件 |
|---|---|
| A 2Go | internal/war3/mdx/pre2_sample.go、pre2_sample_test.go |
| C 2Go | internal/app/effect_frame.go、shore_game_r32_test.go |
| B 8Go | internal/render/model_sample.go、pre2_frame.go、pre2_geometry.go、doodad_visibility.go、local_light.go、pre2_qualification_r116_test.go、pre2_qualification_r116_gpu_test.go、pre2_storage_r107_test.go |
| C 3docs | 本计划、docs/INTERFACES.md必要窄合同、docs/CONSTRUCTION-PLAN.md顶部／唯一R116索引 |

## 独立expected与根集中验收

- A扩既有完整父`TestR13PRE2SharedTransformAndShoreWorldNativeLeaf`，原ShoreModelWorld作逐16字参考；只承实际三个代表子项的非零旋转连续位置／phase、阈值两侧／±0、NaN／Inf同错及零alloc辅助；不承极大角／subnormal／大位置矩阵，不为扩文案补跑，不从got回填。
- C扩既有`TestR32ShoreSlotsRandomLifecycleAndRecovery`业务子例，核真实ShorePose随phaseZ／地形水位变化、多pose／暂停／重送／恢复及失败旧包；另复原`TestR13ShoreLocalRebuildPureGeometryAndBudgetRollback`，不新计数hook／observer／框架。
- 岸浪3完整父／2包；B新增TestR116PRE2FinalDrawQualification及旧TestR108RendererDoodadDeclaredVisibility、TestR13PRE2FrameIdentityAndFailureAtomicity、TestR107PRE2FrameStorageReuse、TestR115SnapshotDigestByteIdentity共5父；全批8完整父／3包，不扩整仓。
- GPU仅TestR116PRE2FinalDrawQualificationGPU，一host／一PNG，输入／ROI／RGBA首根运行前冻结，实际仅普通拒绘与同源非普通正控两actor／五控制块125像素；普通可见由旧R108 CPU与整图承，不冒第三GPU actor，不新增observer／台架。根另集中构建、正常实际FPS／自然Private与WS／加载、一次原九点Undo后同PID五暖态、整图目视／诊断归因，原图Save0；profile不当正常FPS，不强制GC。
- 岸浪无shader／geometry／保存变化；B仅按上述受控提交／私有摘要与实际cap差异施工。不额外GPU矩阵／race／整仓／Redo／Save冷开／GUI生命周期或原机取证，具体票据按实际source，不预填改善或整体完成。

## 环境与检查点

- .52／FW7bcb／libs14ec、作者／时钟／质量／mip／保存／GC策略保持；root tmp256MiB含运行base／owner16MiB，原配置／用户分析／nul／旧WT／六旧GoWork保护。
- 各owner仅受改Go一次原22seed／off格式及actual go env工具元数据；C用main bin/.52/verification/r116-c-format-r0/go-work，[两Go格式／actual env](../tmp/r116-memory-load-20261105/lanes/c-run-r0/format-result-r0.json)均exit0；GOENV空、GOWORK／telemetry off、r76实目录、GC变量清空。未编译／test／build／产品或HTTP，根统一验收／串合／新槽清理。
- 实现与本计划／合同第一检查点已保存；本次仅按实际三个代表子项／GPU两actor校正覆盖并以根最终票据收口，不改已封历史／AGENTS／D-01，不将后置维护HEAD替EXE。整体加载／内存／编辑目标继续active。
