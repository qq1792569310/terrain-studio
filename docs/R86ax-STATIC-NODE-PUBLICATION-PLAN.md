# R86ax：静态节点正文与当前发布头

2026-11-03。基线ad5c5bb0369a49fa66973ed53ebd96c9b1f7b245，实际EXE仍8480／PID311440；[R86au验收](ACCEPTANCE-R86au-SCENE-ONLY.md)保原来源。根已审定A纯核提案与本轮窄接口，实施阶段仅见[当前表](CONSTRUCTION-PLAN.md#当前状态)；本检查点只四文档，不提前产品／Go。

## 写集与顺序

| owner | 产品／直接测试白名单 |
|---|---|
| A | internal/war3/mdx/node_pose.go；新internal/war3/mdx/static_node_body_r86ax_test.go |
| C | internal/app/node_runtime.go；新internal/app/static_node_publication_r86ax_test.go |

先合计划及最小接口合同，再由根通知A整批实施／定向自验；根审合A接口实现后才另授C产品／定向自验。C只在prepareOrdinaryNodes原ordinary且非RIBB的Prepare输入加Previous: before.nodeResult，原NewState／Prepare包装不改；derived／RIBB／DNC不接。各owner只写本wt，不跨写或派生。

## 资格、不可变正文与当前外头

NodePosePrepareInput仅加可选Previous *NodePoseResult，方法签名不改。NodePoseDefinition私有staticBody在compileNodePoseRoots实际order定稿后摘要一次：globals空，order中每节点flags&0xf8==0，三条TRS各为nil或compiledCount==0；零SEQS的编译零键可成立，不拿raw键数或未参与order节点替代该资格。不改ABI／策略Key／公开Info／预算字段，原sizeof／反射报价覆盖真实布局。

Prepare先完整保留domain／before State／sequence／局部时间／globals／root／camera等原强验证及cloneHints，再判断Ordinary、staticBody、Previous非nil、previous.definition==d和有效InstanceWorld按classicSampleFloatBits逐位同（含±0）。不新增Doc／Generation／Key重复检查或拒绝；首帧／未给Previous、定义或world不同等不满足条件时走原完整Prepare。

命中仅共享previous.body与BodyKey，旧body头／globals／stacks／worlds及slice完全不写，包括同值写；不把Previous存进结果／State，不形成旧外头链。仍走原公共Info尾，生成新结果，更新当前Stamp／Key／Ordinary／NodeDomain／Time／InstanceWorld／Camera／PreF，LastPoseStamp=input.Stamp、Published=true；这不是保旧Time／LastPoseStamp的Reframe。

保原hint独立克隆、失败原子性、原Quote完整路上界及VisitNodePoseAllocations按body／slice identity计真实共享和各自新头；不漏旧bundle／flight或减预算换成功。动态分支保持原选时／hint／矩阵链。离屏采样、20／24前缀、FX／RNG／Events／Light／ATCH均不裁剪，原AABB不前置改完整队列；冷finite校验和LRU保留策略不变。

## 定向正确性预算

执行须等各owner明确授权，A在mdx、C在app各跑下列完整父CPU／race一遍；失败收齐后只复验受影响完整父，保原件及实际source，不冒一次全矩阵。

A新父：`TestR86axStaticNodeBodyReuseAndConsumers`、`TestR86axStaticNodeBodyFallback`。

A旧父：`TestR46NodePoseHistoryCloneWarmAndFailure`、`TestR46NodePoseCommonConsumersAndReframe`、`TestR46NodePoseBudgetAndAllocationOwnership`、`TestR46NodePoseOutputCacheKeepsDistinctHistory`。合计每模式6父。

C新父：`TestR86axStaticNodePublication`；旧父：`TestR46HostNodeHintHistoryAndConsumers`、`TestR46HostNodeHintAcceptanceAndRecovery`、`TestR13EffectsIntegerClockPauseWarmAndFrozenInput`。合计每模式4父。

A直接核合法编译／真实Prepare、独立矩阵expected、无轨／零SEQS、新Time／Camera／PreF／LastPoseStamp、旧body并发只读／hint独立与visitor去重；真实ancestor TRS／相机位／GLBS／world±0／定义／首帧／非ordinary保fallback，非法输入保旧错误与before。C用真实发布核当前身份新外头、旧bundle持有、世界变化fallback和失败原子性；内部观测须中文注明来源，不从got回填expected，不造新harness。

既有相对expected路径问题复用已封R86as最小只读映射及所需测试环境，不改gold／跳父／扩全仓。Go沿既有full-off／TEST目录、只读-modfile依赖和原GOCACHE；测试／编译不与根性能并发，未获根放行不启动。保存脚本／日志／env／source，根实际归档后再合并清新wt。

## 根统一机制与产品观察

根最小适配现普通128合法发布bench，固定同fixture前后对照，首次适配成本另记，不造新框架／产品API；随后实际构建、同图load／PNG、HTTP四动作stamp／Undo同输入49×7B恢复Save0。视觉与编辑性能为硬条件；保存／全部GPU矩阵未变，不重复扩大。

静态eligible比例未测，不把probes冒真实采样，不预报WS／Private／加载收益；先机制再实际地图。命中有限只收窄收益判断，不扩动态缓存、全局pool／registry、运行模式、GC策略或版本；LRU候选继续冻结，不转移到首编辑／Undo／Save补做工作。

round为tmp/r86ax-static-node-20261103≤128MiB，本wt自有tmp≤32MiB；EXE／build work沿根分配的bin/0.17.52独立新槽。计划、完整实现待验、真实修复／结果按范围独立中文提交，根串行审合／及时清已合新wt；原图只读Save0，config任何访问／文件hash、旧wt／原nul／既有受阻目录均不动。
