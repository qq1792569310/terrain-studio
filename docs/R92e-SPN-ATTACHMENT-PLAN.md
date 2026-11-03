# R92e SPN自身附件与候选预算

2026-11-04。基线c622906ebd91bb25a43b8162ebd4758befbcdadf；已验实际EXE仍e0a3dd7c／0.17.52、FW7bcb／libs14ec不变。根已审定全批14件并授权A／C完整实现；A纯核已落c7bc40f并由根合15db185，C完成六产品／两测试接线，尚待中央验证；阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。[B已归档末端复核](../tmp/r92e-spn-attachments-20261103/lanes/render-review/提案-r0.md)确认可复用Derived／GEOS／PRE2／RIBB现管线，不改renderer。

## 冷入口、构造与七个时序接点

1. 冷Attachments／AttachmentModels、来源与共同NodePose已齐；eventSpawn仅在原门再接Attachments，纯／混源均可，空Path仍只挂点，不造假几何。既有循环切边、坏读分类、source／Key与credit保持。
2. 复用syncAttachments的build为私有`appendAttachmentTree`，新SPN只在birth增量构造本树，共用candidate system／prototype目录、nextPrototype、premFrame.nextModel与随机事务。普通→shore原顺序／旧身份不变；作者sync在两组之后保住存活SPN根，不因原父Move／Delete误销毁独立SPN树，不每tick重建整个森林。
3. 复用原walk为本次publication的`attachmentFrame.walk`：候选instances／derived／samples及必要late准备目录只活本帧；eventFrame借同frame并持原joint-work余额。ribbonFrameContext的visited改存实际effectModel候选，供联合银行取得已发布普通／shore／SPN真实root，不建跨帧cache或统一effects框架。
4. SPN本帧共同pose后展开，根按出生顺序、树内源ordinal稳定DFS。Sample.World已含祖先；child独立anchor取首次实际发布timeline，pivot／类型scale不重乘，只在原边界换轴一次。KATV逐层byte截断及隐藏保clock／pose／FX复用；ParentKind继续ordinary／derived，SPN父为derived，不增DTO／枚举。
5. GEOS／PRE2在已付本帧构造／发布额度后可birth late接；未报价RIBB模型连同依赖它姿态的下树按原迟帧边界次帧pose，已接纳状态进入下一帧报价。不能整树迟帧而永久漏无SEQS一帧SPN的静态附件，也不延长该SPN寿命。late派生、可信bindings、P2/RIBB draw名单／snapshot／观察与既有PREM／视觉EVTS接回同候选，按原有界时序不漏不重；PREM共用同frame，视觉事件仍depth1／32出生限制，不扩PREM粒子自身新子效果。
6. attachmentSampleQuote补SPN根；节点／scalar／light和构造引用使用实际候选目录。finished根不walk，其树不入next，由私有`finishAttachments`复用旧差集退休PRE2，其他状态退出当前引用；现全附件reframe／Doc关闭遍历继续覆盖SPN树，不重抽词／积分／anchor，不写旧bundle／flight。
7. metadata、cold、work与FX银行都在原域付真实成本，全部成功后才一次接纳system／map／ID／RNG／目录；任何中途失败保已接纳原值。普通／shore分母不混SPN，Save无附件或clock writer，不新增版本／ABI／GC策略或游戏模拟。

## A纯核入口与C银行接线

```go
func (s *PRE2System) NarrowStepBudget(stamp PRE2ClockStamp, upper PRE2Budget) error
```

只用于同完整stamp的未接纳独占候选，不clone、不增状态flag。upper各非零项与当前options取更小值；当前零项遇有限非零上界收窄为该值，upper零则保持当前。有效runtime／snapshot必须有限非零。临时预算复用checkBudget(0,0,0)核emitter／particle／当前runtime＋原baseBytes；失败零写，成功只换options.Budget，configuredBudget／baseBytes／stamp／目录／ID／RNG不动，不回扩。snapshot上限只约束之后Snapshot，必须冻结前收窄，不能追认先分配后报价。

C在新树实际分配前预付构造／发布；按已接纳旧roots／旧bundle、本帧实际RIBB候选和candidate prototype目录调用现ribbonOwned union，逻辑按ID／代去重、混P2/RIBB一个model。未消费预留转为实际root后不重复累加；Ribbon snapshot成功后消费对应snapshot预留，PRE2冻结目录按最终candidate.Cost增长更新收据，不退款／扩额；同笔旧PRE2不由C再扣，核心current＋原base负责。C余额0先typed拒绝，剩额传Narrow；f.system／plan.system／最终candidate始终同指针，不每birth BeginStep／WarmClone。构造与共同pose工作共享原modelPublishMaxWorkSteps余额，复用现Quote算法，不另建预算族。

## 全批白名单14件

| owner／范围 | 精确路径 |
|---|---|
| A产品／测试2 | `internal/war3/mdx/pre2_runtime.go`、`internal/war3/mdx/pre2_narrow_r92e_test.go` |
| C产品6 | `internal/sceneimport/event_resources.go`；`internal/app/{attachment_runtime,event_runtime,effect_frame,shore_runtime,ribbon_runtime}.go` |
| C测试2 | `internal/sceneimport/event_resources_r84_test.go`；新`internal/app/event_attachment_r92e_test.go` |
| C现行维护4 | 本计划、CONSTRUCTION-PLAN顶部、INTERFACES当前R77段、RENDER-BEHAVIOR对应R77段 |

不改旧R77计划／验收、D-02、AGENTS、renderer／FW／pins或其他产品；A不代写app，C不越写mdx。计划与完整实现保存第一中文待验检查点，限定验收另存，本次不单独提交计划。

## 独立输入与中央验证

新C父`TestR92eEventSpawnAttachments`的源／expected事前冻结：纯ATCH及混合SPN根；War3父T(100,200,0)·S(2,3,4)、SPN pivot(0,0,50)得root(100,200,200)；ATCH pivot(10,0,0)＋T(5,0,0)得child(130,200,200)，孙pivot(0,7,0)得(130,221,200)，输出Y-up一次换轴。KATV .5／0／1及下层.5锁127／0／255与63，不从got回填。核独立clock／身份、无SEQS静态birth／RIBB迟帧、隐藏再显、作者维护保独立SPN、失败旧池／ID／随机流、旧bundle／reframe、退休／Close；GEOS/P2/RIBB与已支持下级PREM／视觉事件按层承证，不造大harness。R84原父另核真实SpawnData→纯ATCH→子目录冷闭包。

A父`TestR92ePRE2NarrowStepBudgetCandidate`锁已增长候选当前runtime＋原base临界成功／少1B失败、成功保持目录／池引用、失败与零／更大upper不能扩额或改旧根／ID／RNG。根中央CPU共10完整父：该A父、新C父、`TestR77SceneImportAttachmentClosureAndLogicalColors`、`TestR84SceneImportEventResourcesAndMark`、`TestR77AttachmentNestedLifecycleAndRecovery`、`TestR84EventCrossingSpawnSplatPauseSeekHideReframe`、`TestR79bEventSpawnChildOwnEvents`、`TestR88bEventSpawnRibbonChild`、`TestR92dEventSpawnPREMChild`、`TestR77RendererAttachmentSourceRecoveryAndDraw`。旧R77沿`TERRAIN_V3_R77_INPUT_DIRECTORY=bin/0.17.51/acceptance/r77-attachment-input-r0`既有冻结输入，不改gold／跳父；不race／全仓／大GPU／性能／保存矩阵。

根正式build与已冻结双兄弟MPQ：纯ATCH SPN、青／品红双面Unshaded网格，两槽KATV1／0与非零pivot／translation／scale；完整Prepare→runtime→新frame，根亲看右青可见、左品红不可见，父小暗红三角不充draw。复用AttachmentSamples核derived父／ordinal／稳定ID／World／Opacity／Drawn，统计不代图像；实际图只承该纯根两兄弟显隐，多层FX由CPU分层承证。另开原刷图正式一机位保持现修复，均Save0，不增endpoint、编辑或恢复矩阵。

日期按实际11-04；已建证据槽`tmp/r92e-spn-attachments-20261103`保持不迁，根总槽≤128MiB，A／C自有scratch各≤16MiB，bin沿0.17.52。C仅受改八Go一次full-off格式及实际go env，中央CPU／正式产品尚未执行；禁自行测试／产品／HTTP／额外验证／config任何访问／文件hash／清理／孙代理／第三方或跨wt写。D041缺项另页不作本覆盖块前置。

2026-11-04 第一待验检查点：C八个受改Go仅一次full-off gofmt退出0，真实go env退出0（GOENV空、GOWORK／GOTELEMETRY off、TEST实际r76目录，GOGC／GOMEMLIMIT未设）；原件own tmp/r92e-c-format-r0。静态diff／受改链接／白名单核对，不代中央10父或产品新帧。
