# R95 PREM粒子子模型自身效果树计划

2026-11-04，基线5f743203dc96511140d43c023863eea0dd098aaf。根已审定并整批授权，完整实现待根集中验收。实际正式仍96edc12／0.17.52、FW7bcb／libs14ec、PID324264及原图Save0；进度只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 完整范围与生命周期

1. 冷入口沿现Game一次聚合／来源／预算／PREM与附件加载栈切环，允许粒子模型自己的GEOS／PRE2／RIBB／ATCH／嵌套PREM／LITE及无GEOS纯FX根。纯EVTS／SND不能凭metadata冒PREM可绘资格；混源仍保原信息，但不自动注册PREM槽及其下树的可视／声音callback，不扩多层SPN。
2. [原生374](../../../war3dll/work37_native_vs_kaiju_render/docs/374-PREM一代粒子运行时全链契约.md)及[427](../../../war3dll/work37_native_vs_kaiju_render/docs/427-R123-子实例不继承父颜色.md)的槽实例跨死活复用保持：首次物化才construct root及附件树，ModelInstanceID／Generation1不变；复生只随机选序列并重锚，不Retire＋Clone、不重抽seed或清PRE2池／RIBB ring／未证carry。死槽已物化根、附件、FX仍保有并计费，活槽且沿原可见门才draw；父池退出／DocClose才退整树，旧flight／bundle保持只读。
3. 随机顺序固定为PREMSpawn三词→仅首次构造所需的PRE2／RIBB及附件种子→Picker至多两词（无有效SEQS沿现0词）；复用没有构造词，原纯GEOS五词／原根先后保持。World沿原粒子位置／缩放政策，不猜未证emitter缩放。首次／复生anchor取当前timeline，ownFX首发为所选序列Start、delta0，其钟不追补startAge或死期，粒子本身原物理预积分保持；之后按合法dt推进。附件钟与嵌套PREM在复生时同样重基、不补未更新间隔，不清正文；这是明确V3时钟政策，不冒原机精确dt。
4. child实例默认DefinitionRGB白／Opacity255，冷profile不传parent.teamColor；unset沿现合同，不发明native默认队色，也不改源GEOA／KMTA／贴图自身颜色。父alpha0／隐藏／未pose的整体可见与发射门保现政策；非零父tint／opacity不再乘入粒子外观。附件从这个中性root继续原KATV逐层量化，不重写普通／岸浪／SPN的外观合同。

## 一个候选的七个接点

1. 在原普通／岸浪／附件准备之后、PREM之前，只前移现eventFrame的候选初始化；PREM与后续SPN共用同一PRE2候选、目录、nextModel／nextPrototype、CRT与bank。原ordinary scalar／EVTS越键顺序保持；NoEvents快路返回同frame，不重新构造或丢掉晚生目录／状态。
2. premFrame逐实际根／槽接入现visit，不每tick重建普通／岸浪森林。首次物化前用现构造报价付slot数组、附件及模型峰值；实际root／目录先进入birthModels等同候选拥有集合，再做下一次Narrow。复生借原状态；嵌套PREM与附件按实际拥有关系保树／差集退休，不用资产路径猜scope。
3. 实际需要发表的PREM RIBB（首物化、复生或后续活槽）若本plan未报价，先QuoteUpdate(1)，沿原dr／df算法登记quote／pending，补PRE2 visibility与RIBB visibility／scalar／texture work、snapshotReserve基项／增量，收窄后才publish。出生显式FrameMS=start及IncrementMS0，同帧进入publication／目录／提交；自然零strip可以，不把整model硬迟一帧。已报价模型复用，visited仍一次。
4. late报价同时付实际ClassicScalarState／Result、LIGHT及附件sample／work；RIBB的NodePose已在QuoteUpdate中，不重复报价。就近复用单模型标量报价叶，不另建budget族。全旧roots／旧bundle＋新slots／附件／prototype／候选clone按实际峰值核银行；余额0先拒。构造／发表／snapshot预留转actual后消费对应预留，不双扣，不回扩核心额度；最终Snapshot／可信bindings及状态目录按实际candidate Cost和新目录数刷新冻结收据，不以首帧reserve冒actual。
5. PREM-origin附件只进Node／FX／LIGHT。以最小内部实例来源标记或实际slot拥有关系过滤prepareEvents的initialAttachments与late prepared两处；同源同时作ordinary与PREM时，仅过滤PREM那棵树。ParentKind仍derived，不新增公共DTO／renderer标志／模式，原普通／岸浪／SPN回调政策保持。
6. 所有物化slot的RIBB／scalar／node及附件根进拥有量／counts，只有本帧实际活跃／发表者进快照与draw名单，dead不伪装成可画derived。重送只为已接纳活树重封帧头／不pose发表，不积分或抽随机；死树仍保有。新增树按原父／源ordinal／live数组顺序增量续入，不改既有根的先后。
7. 旧池写时复制、新slot／附件／prototype、system、ID、RNG、snapshot及可信binding在唯一接纳点一起提交；任一失败只退本次pose候选／CRT，保该候选基线的系统、旧包和作者，不撤此前独立已接纳的globalStep。父池差集或Doc退出退休所有物化状态（含死槽）；旧持有者不被原地覆盖。

## 精确十五件白名单

| 范围 | 文件 |
|---|---|
| 冷入口1 | `internal/sceneimport/prem_resources.go` |
| 宿主7 | `internal/app/prem_runtime.go`、`attachment_runtime.go`、`event_runtime.go`、`effect_frame.go`、`ribbon_runtime.go`、`effect_resources.go`、`scalar_runtime.go`（均该app目录） |
| 测试3 | `internal/sceneimport/prem_resources_r79_test.go`、新`internal/app/prem_own_effects_r95_test.go`、`internal/app/event_attachment_r92e_test.go`仅两处冻结账expected与说明 |
| 文档4 | 本计划、`docs/CONSTRUCTION-PLAN.md`顶部、`docs/INTERFACES.md`当前PREM／附件范围、`docs/RENDER-BEHAVIOR.md`对应能力段 |

无mdx／renderer／nativehost产品写集，不改公共API／字段／key格式／ABI／pins／版本／GC；现Quote／BeginUpdate／Narrow接口足够。共享候选的最终binding目录统一计冻结收据，R92e两夹具各晚生一个真实FX binding，独立补128B，不为PREM／SPN分两套漏计公式；旧出生／迟帧断言不改。旧计划／报告不追改。

## 有辨别力的限定验证

CPU拟固定八完整父：新`TestR95PREMOwnEffectsLifecycle`、`TestR95PREMOwnEffectsBudgetAtomicity`；旧`TestR79SceneImportPREMChildClosureAndPolicy`、`TestR79PREMEmitPauseHideReuseReframeAndRemove`、`TestR77AttachmentNestedLifecycleAndRecovery`、`TestR92dEventSpawnPREMChild`、`TestR92eEventSpawnAttachments`、`TestR92fVisualProviderPublication`。R77只复用现冻结输入目录，不改gold；无race／全仓／旧大GPU／性能／新增保存矩阵。

冷父补真实Game闭包、纯FX／LITE、循环切边和中性来源；新宿主两父用少量独立源锁同出生RIBB publication／零delta、ID／Gen1复生与独立LCG顺序、死槽持有但不draw、同源ordinary／PREM附件callback负控、父RGB偏色／Opacity128及队色不继承、alpha0原门、pause／reframe与旧包、额度争用和中途失败零接纳、父退与Close。expected事前独立冻结，不从got回填，不加产品计数／测试注入。

B最小一图三区：A无GEOS的PRE2＋真实RIBB，B无GEOS的ATCH＋下层PREM，C纯LIGHT照独立灰receiver；父DefinitionRGB偏色而child白／自身颜色。各父EmissionRate在50000由0到2，复用seek与两个完成新capture，首物化delta0由CPU承、后续合法dt的真实贡献由根目视。实例Opacity128／队色仅CPU承，普通DOO无公开opacity口，不拿LayerAlpha.5冒实例128，不新增observer。另正式原图只读一机位／Save0，不外推全类原机像素。

根round `tmp/r95-prem-own-effects-20261104`≤128MiB，C／B各≤16MiB，bin沿0.17.52；新GoWork由根指定并仅清本轮，旧6处拒绝残留／暂停wt／??nul不动。C只对十一件改动Go做一次full22／off格式与实际go env，不自跑CPU／产品／HTTP／清理／派生／config任何访问／文件hash／新原机取证；计划与完整实现一待验检查点，中央八父／实际新帧及限定验收由根另存。
