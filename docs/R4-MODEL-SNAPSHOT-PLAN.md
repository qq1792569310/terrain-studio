# R4模型正文快照复用施工计划（0.5.0）

2026-10-23。正式计划`b5a0de271ce00d5456fbf840b6fbdc0c4dcf2af2`后的18路径已完整实现；最终候选来源`e6b6ce753082cab4c2053fde657d66a3636fcb39`已有分源CPU/race、唯一实际GPU与生产构建，两组件结果保首轮来源。**Western代表门与保护验收均已完成，根判R4限定模块通过；完整V3及GUI seek未验项保持。**运行事实与首轮失败见[0.5验收报告](ACCEPTANCE-0.5.0.md)，不把窄复验冒最终来源全套重跑；提交及封存身份详见报告所指清单。下列第1–12节保原施工规格，具体门的执行状态以上述报告为准。

## 1. 起点、目标和范围

产品起点为`cfb61165d285a1e22562575edc1dbec41632f34a` / 0.4.0，验收维护提交`498e972c70fa59ec9d6be6133258580838d8c8a2`。R3已封存[153项清单](../bin/0.4.0/cfb61165d285a1e22562575edc1dbec41632f34a/r3-production-r1/acceptance-manifest-r0.json)，SHA256 `09af7ffd19c9e181e19dc29a85eb98221c35f1cf5672a28f20b166649628252b`；[0.4验收](ACCEPTANCE-0.4.0.md)的GUI动作内毫秒定位未验项继续保留，API不替代该GUI门。

本批完整链是：每次取得并验证真实当前输入 → A证明已支持主网格采样正文等价 → B复用自己拥有的成功不可变实例正文 → 每次重建新header、当前时间、原序可见队列/CRT和v2帧摘要 → 原冻结页与completion＋present。目标是减少实际模型准备冗余及改善编辑新帧成本，不能只用key小基准声称整帧变快。

本批不提前cull、不用旧动态bounds或源extent跳过采样资格、不跳不可见clock、不降采样频率；保当前保守bounds、shader、排序、两队列Native10000前缀、flight和capture门。不新增用户cache开关或空状态代，不改C时钟/资源/作者/保存生产链。源码、构建与本批限定验收为0.5.0；0.4封存历史保持，不能把本批结果扩大为完整War3/KKWE像素或调度等效。

## 2. 证据来源与原生边界

| 输入 | 冻结身份和用途 |
| --- | --- |
| A最终设计 | [有效采样proof候选](../tmp/r4-20261023/a-research/sample-reuse-candidate-r0.md)，SHA256 `f35eb4eac4c4eac93e6e2725a084631166463411aad46b8a7939d6eb6577a252`；精确API、完整消费者、验证顺序、6路径与独立参考 |
| B详细设计 | [正文/预算/hash/验收候选](../tmp/r4-20261023/b-research/renderer-snapshot-candidate-r0.md)，SHA256 `cd9a401f251b62d2254b4c59c5ba17b2da8748183ce023701dc72b7e26d9f7f0` |
| B最终短补 | [最终接口与范围](../tmp/r4-20261023/b-research/renderer-snapshot-final-r0.md)，SHA256 `44d132d2cd840d7d00d9068bab33fcfff179a3b49252b3a05e5c5b7fb51c7604`；[设计回执](../tmp/r4-20261023/b-research/design-ready-r0.json)，SHA256 `053a2fb3f6b5b16537fc04690e71ae05368ff052078c761f1825168c725382e2` |
| C直接接线核对 | [只读依赖](../tmp/r4-20261023/c-integration/c-dependencies-r0.json)：State整值复制r.Status，观察整值JSON，新增值类型统计无需C逻辑或fake改动；唯一产品改动为Version常量0.5.0 |

[work39原始可见表](../../../war3dll/work39_kkwe_terrain_placement/ida/n2-14-io.txt):44–62先清manager可见计数、扫描可视tile并去重；113–173经vt+396、vt+456包围输入及5ECDA0/5ECDF0接纳，175–179另有离屏卸载入口。[后续更新](../../../war3dll/work39_kkwe_terrain_placement/ida/n2-16-world.txt):19–37将dt换毫秒，只遍历该manager列表，依次568BC0、条件566570、466480，39–57另处理子对象。可见候选与后续更新分开已有静态依据；**vt114/566480包围来源、566570/4674F0完整时钟及不可见时钟语义仍未闭**，不能据列表直接实现“不可见动画冻结/不求值”。

Game.dll的[对象可见域](../../../war3dll/work44_v3_war3_readiness/notes/n4-war3-true-culling.md):3–24、[动画/粒子域](../../../war3dll/work44_v3_war3_readiness/notes/n5-war3-anim-attach-light.md):14–44各按目标阅读，不与KKWE混为同一调度证明。[work43端点](../../../war3dll/work43_v3_kkwe_readiness/notes/n2-kkwe-frame-endpoints-identity.md):25–31、88–93及335–346也不能推出纯dirty渲染或默认GL。R4正文复用是V3可证明等价的后端策略，不冒完整原生地址/分配顺序、可见性或调度复刻。

R3实图局部视野约138 visible、全实例准备16321及PaletteBytes约7.66MB仅是选题背景；后者属于CPU全实例正文复制/逐word摘要域，GPU页只编码队列draw，不能当7.66MB实际上传或显存。原暖HTTP样本约0.28–0.34秒也不能据此分摊瓶颈或承诺倍速。

## 3. A：有效采样proof接口

```go
// 字段由mdx私有拥有；无可写slice，不借sampler scratch，不能以Go ==代替Equivalent。
type ClassicSampleKey struct { /* 不透明值 */ }
func (d *ClassicDefinition) PrepareSampleKey(input ClassicSampleInput) (ClassicSampleKey, error)
func (key ClassicSampleKey) Equivalent(other ClassicSampleKey) bool
```

`PrepareSampleKey`是完整输入验证及proof构造，不执行Sample、不发布正文、不授予成功cache资格。验证顺序与原Sample相同：Time → 完整World有限/仿射及根列长准备 → 必需相机；只要Camera.Present，Eye/Target/Direction全部有限性仍须验证，即使某字段无实际数学消费。保无SEQS及原signed/global时间特殊范围，不能为命中省略旧错误。

Key私有持同一不可变Definition及按值输入，不借外部可变slice或scratch、不懒写definition；依赖plan在冷编译时生成并纳RetainedBytes。zero key、异Definition指针、未知/未初始化plan均不等价；不以digest碰撞证明等价，必要浮点按f32 bits比较并保±0区别。

充分证明须覆盖完整已编译节点/祖先/TRS和组消费者、实际启用GEOA alpha/color、全部输出层KMTA/KMTF、全部TXAN及每个R/S/T的count>0路径。相同Time可短路时间域；不同Time依真实窗口、fallback、单键、step平台/零分母、同端点/切线身份与同f32 ratio证明。Hermite/Bezier相同端值不自动等价，type3必须分KGRT/TXAN已证caller与step/单键，不能只看局部FrameMS或“有无动画”。保守miss允许，不要求key=false时正文必不同。

Prepare查询成功或失败都不构成Sample尝试，不终结上次采样借用；原Sample任意尝试（含验证失败）与Reset仍终结借用。Key不延长ClassicSample借用。A不加body cache、clock/RNG或BodySerial，也不返回旧Time重新标记的Sample。

## 4. B：完整消费键与自有不可变正文

按活ObjectID查找，每活实例只留一份当前正文，不跨实例合并。命中同时满足A充分proof及以下B域；未知不能命中，但须继续原完整Sample，不改成删对象或不支持。

| B域 | 必须覆盖的实际身份 |
| --- | --- |
| 目录/来源 | 当前owner/scene及不可变modelSourceGPU、Definition指针/Key/ABI、AssetKey、ModelSourceKey、完整几何/材质/纹理目录；GPU内容去重不合并SourceKey |
| 活体/排序 | ObjectID、私有runtime token、geo/descriptor/model/texture逻辑token；Remove→Undo公开Handle相同仍是新运行体，不能复活旧资格 |
| 作者与外观 | 完整Object、World各f32 bit、ShadowOnly/ShadowMask、Opacity、DefinitionRGB、EffectiveScale各f32 bit；坏输入先拒绝 |
| 实际LUT | 当次shade.objectRGB得到的3字节，不只看本对象Updated或EnvironmentRevision；其它地形/LUT变化也必须按实际结果核 |
| A采样证明 | 本轮PrepareSampleKey与已成功保存Key的Equivalent；不从旧wrapper借Time |

自有body包含groups、冻结Object/token切片、每GEOS状态/normal/bounds、按源层序的draw/packed/descriptor/UV正文及规范内容digest。可变slice独立拥有且容量明确，只借当前owner不可变目录。sampler下次尝试、Reset、失败、编辑或相机变化不得改变旧body；不能append复用cached slice为新frame背板。

每次仍由C现resolver同步提供当前ClassicTime，B核global与本轮输入一致，按scene.order重建frame、按当前VP做原可见判定、按源GEOS/层序生产20B/24B、各自截原Native10000前缀再走原CRT。24B距离按当前eye重算，不能使用cache map顺序或按命中分组出队。World/实际LUT等变更须miss；相机/环境/Sim变化不机械清空全部cache，只有完整正文仍等价且新header/uniform/队列真实重建时才允许命中。

## 5. 原子发布、预算与恢复

固定当前cache逻辑owned正文/元数据预算为**64MiB（67,108,864字节）＋65536活entry，每活实例当前一份**，是V3后端策略，不是原生常量、总heap/RSS/PrivateBytes或显存上限。

- 计账按entry/key/GEOS等固定字段及自有token/group/layer容量×实际元素大小；map桶/allocator取整不冒物理实测，活entry另有硬上限。定义冷依赖plan的RetainedBytes另有来源，不把只读catalog或sampler scratch混为cache拥有量。
- 无资格、单体过大或预算不足均完整旁路原Sample/准备，不能截对象/组/层、删效果或报不支持。成功frame若无法保留新body，撤掉该对象旧cache，不存多历史版本、不靠LRU改变producer序。
- 整frame私有准备全部成功后，才一次发布frame和候选cache变更；resolver/Sample/normal/材质/TXAN/bounds/队列中途失败不提交部分cache，不重标旧ready。失败可重试、serial不退号，状态仅公布成功frame计数。
- Apply成功后才撤销Add/Remove/Updated相关entry；失败不动live cache。未直接更新的其它实例仍核实际LUT。新运行体按R3默认动作/锚点，活变换继续R3保锚点语义。
- cache不入作者历史、保存或恢复checkpoint。同Doc新renderer从空memo开始，继续原clock、模型/影子checkpoint及有序tail；失败重试不消耗这些输入。SetSuspended不虚发frame/receipt，恢复仍须新Prepare及真实双门。
- 当前完整frame、临时工作、sampler scratch、只读catalog、恢复checkpoint及旧合法frame持有量不属于cache预算；动态全miss时旧新正文可短时并存。没有旧raw snapshot跨frame历史目录，也不把raw cache挂GPU page lease。

原[`model_pages.go`](../internal/render/model_pages.go):65–71、330–404把实际draw矩阵/UV/uniform编码成packet自有字节；旧flight持该编码及Ref，非借cache backing。CPU旧frame有合法引用时按只读拥有期保活，旧packet仍按CPU归还且真实GPU完成双门回收。原每包64MiB、最多64 busy页等现有门不放宽；其逻辑理论量不是实测峰值，更不能与cache64MiB相加冒物理内存。

## 6. 每次新header与v2域ModelSampleHash

不增加SimulationRevision以外的新空代，不把正文命中当呈现完成。每次成功Prepare仍生成新SampleSerial/header，使用当前作者/相机/环境/模拟身份、实际TimelineMS/GlobalElapsedMS与uniform。

1. 每份成功body计算一次`instance-body/v2`规范digest，覆盖定义/源/内容Key、Object、逻辑token、实际LUT、groups/GEOS/normal/bounds/层descriptor/packed/UV等实际值；无Go指针地址，digest不代替严格命中证明。
2. 每frame重建`model-frame/v2`：完整Doc/Scene、作者/相机/环境/view epoch、SimulationRevision/SampleSerial、Timeline/global、当前uniform，再按原实例序写ObjectID、**本轮resolver的Sequence/FrameMS/GlobalElapsedMS**及body digest。变长内容有长度、字段宽度和顺序明确。
3. 允许A证明无关时间可略以复用body，但当前Time仍进入新hash。capture仍预订接纳边界之后的新Prepare并冻结到completion＋present，不能复用旧receipt、旧Time、旧hash或token。

这是明确V3审计摘要v2域变更，不冒原生hash或与旧0.4逐float摘要字节兼容。独立规范编码reference核新hash，旧R3 evidence保原值；相同正文也不表示相同frame identity。

## 7. 唯一新增观察量

在既有`ModelFrameStats`增加以下7个`uint64`，不增加新端点、用户开关或C状态代：

| 字段 | 成功frame的实际语义 |
| --- | --- |
| SnapshotProbeCount | 实际做完整输入验证/依赖probe的可画实例数，ShadowOnly不属于主网格准备分母 |
| SamplerCalls | 实际完整ClassicSampler.Sample调用次数，含unknown/预算旁路 |
| ReusedSnapshots | 实际命中成功自有body次数 |
| PaletteCopiedBytes | 本frame从Sample复制进自有body的group字节，不含其它层/对象分配，不代表GPU上传 |
| SnapshotCacheEntries / SnapshotCacheBytes | 成功提交后当前cache entry及上述逻辑计账，不是累计alloc或物理RAM |
| SnapshotBudgetBypasses | 因保留上限未准入cache的body数，不能把所有动态miss计为预算旁路 |

成功frame须有`SampledInstances = SnapshotProbeCount = SamplerCalls + ReusedSnapshots`。原SampledInstances/PaletteBytes继续表示本帧逻辑正文，不能改小其口径冒节省。7字段名义56B之外仍有key/map/probe/旧新body成本，不承诺零开销。

C已核[`Controller.State`](../internal/app/controller.go):813–835直接复制r.Status，[`observe/routes.go`](../internal/observe/routes.go):27–41整值编码Snapshot，只裁Unsupported数组，因此无需C app/nativehost/observe逻辑或fake改动。GUI不添加诊断开关；现CLI/UI/观察版本统一取app.Version，只改该常量。

## 8. 精确产品文件白名单

所有路径相对V3根，M为修改、N为新增；b5a0de2已保存且根已授权按此白名单完整实施。

| owner | 路径与动作 |
| --- | --- |
| A：6路径 | M `internal/war3/mdx/classic_definition.go`、`classic_compile.go`、`classic_sample.go`；N `classic_sample_key.go`、`classic_sample_key_test.go`、`classic_sample_key_reference_test.go` |
| B：8个render路径 | M `internal/render/renderer.go`、`model_sample.go`、`types.go`；N `model_snapshot.go`、`model_snapshot_test.go`、`model_snapshot_reference_test.go`、`model_snapshot_bench_test.go`、`renderer_r4_gpu_test.go` |
| B：原3构建路径 | M `scripts/build.ps1`、`scripts/verify-related.ps1`、`build/windows/version.rc`；版本0.5.0/固定0.5.0.0及精确本批选择器 |
| C：1产品路径 | M `internal/app/types.go`仅Version常量0.5.0；无其它根版本文件或真实额外桥接依赖，不改app/nativehost逻辑、资源/保存或fake |

共18产品/合同/构建路径；C另维护本计划与AGENTS/CONSTRUCTION/INTERFACES/PROTOCOL/README入口。A不改observe/editdoc、轨道/节点/TXAN数学或格式ABI；B不改model_order/bounds/pages/frame/completion/recovery生产、shader或FW。若实现出现必要同域额外路径，先向根登记；跨owner仍由原owner改，不因优化另开研究worker或新代理。

## 9. 新合同、负例与直接旧门

下列为原计划要求的完整合同，已在A/B READY交付；实际首轮37主和后续窄复验按[0.5报告](ACCEPTANCE-0.5.0.md)分源记录。本批CPU/race只mdx/render改动及直接依赖，不用整仓或整目录大suite补数。

| owner | 新主合同拟名 |
| --- | --- |
| A | TestR4ClassicKeyValidationOrder；BodyMetadataAndOwnership；ConstantAndWindowStates；LocalGlobalAndQuaternionModes；ConsumerClosureAndTXANPresence；WorldCameraAndFloatBits；SoundnessAgainstForcedR3；ConcurrentDefinition（后七项同TestR4ClassicKey前缀） |
| B | TestR4RendererSnapshotReferenceBodiesAndQueues；DependenciesAndRuntimeIdentity；ValidationAndAtomicFailure；HashCurrentHeaderAndTime；BudgetOwnershipAndBoundedLifecycle；OldFramesCaptureAndRecovery（后五项同TestR4RendererSnapshot前缀） |

A新族`^TestR4ClassicKey`；直接旧族`^TestR3Classic(Sample|Track|RotationCaller|TextureMatrix)`按实际声明收口。覆盖非法Sequence/Frame/World/根列长与Present相机的错误顺序、±0、不同definition/zero/unknown plan miss、当前Time不借旧wrapper、所有节点/轨道/全局回绕及TXAN存在门。key等价时，固定cfb旧完整Sample/validateTime参考的全部正文逐bit相等；参考不调用新proof或新共享验证helper。原Sample尝试/失败/Reset借用边界不变。

B新族`^TestR4RendererSnapshot`；原完整Prepare独立冻结cfb参考，不让新key/body builder制造期望。逐word/bits核groups/normal/packed/UV/bounds、20B/24B内容/前缀/CRT与顺序，v2 hash另用独立规范编码。负例须覆盖实际LUT/World/颜色/scale/token/SourceKey变化、Remove→Undo新runtime、resolver中途错误、后实例失败不发布前实例cache、预算旁路不截效果、旧frame/body不被下一次Sample失败或Reset修改、capture边界与恢复空memo。

B直接旧10主仅：`TestR3RendererClassicSampleFailureAndDesiredIdentity`、`TestR3RendererClassicFrozenPacketBody`、`TestR3RendererOrderNativeProducerAndDistance`、`TestR3RendererOrderComparatorAndWholeLayerConsumer`、`TestR3RendererBoundsNormalBranchesAndSingular`、`TestR3RendererBoundsConservativeAnimatedGroups`、`TestR3RendererPagesOwnedUniformAndLeaseReuse`、`TestR3RendererPagesCaptureReservationAndCompleteState`、`TestR3RendererRecoveryCheckpointAndOrderedTail`、`TestR3RendererRecoveryColdBaseCatalogAndOwnership`。C仅Version，无新app/nativehost/observe行为合同，不为凑范围重跑旧编辑/保存矩阵。

## 10. 唯一受控实际GPU门

`^TestR4RendererActualVulkanSnapshotsAndFrozenPages$`，独立显式`TERRAIN_V3_GPU_TEST=1`；CPU/race不选GPU，不能以条件skip冒通过。无需shader生成或扩大未改旧R1/R2/R3 GPU矩阵。

同设备两独立resource owner分别执行生产cache与未缓存固定cfb参考，参考仅经测试文件导出桥供外部render_test使用，不加产品选项；helper必须明确选择参考Prepare，不能被旧capture helper的自动生产Prepare覆盖。

- cold → hit → 动态/step/World/LUT miss → 新header，两侧实际palette/normal/UV/uniform words、push/队列/纹理内容与完整身份精确核。相同输入同设备的cache/reference图像exact比较；本轮实际门没有重新运行R3独立解析数值/alpha oracle，后者只沿0.4封存来源与原1/2 code、2px边带/exact分类规则，不能改容差或冒本轮原生像素对照。
- 每侧各自覆盖实际交换链全部flight槽并记录真实submission/epoch/count及双门时间，不靠两侧并集凑覆盖。
- 保留真实未提交旧packet，在新hit/替换/target后迟交，旧正文、uniform、身份与图像保持；排空新侧并冻结实际LastPresented完整基线后，迟回调不得倒退。capture的固定回执不能强求恒等正在播放的latest。
- 同Doc恢复从空memo重建，保原clock、cp、完整tail和已接受作者；失败不重标旧body，资源仍走原归还/真实完成门。

这是缓存相对固定V3参考的受控等价验证，不是KKWE同场景原生像素oracle。

## 11. 选定的组件基准与实际窗口门

根已选定集中执行A `^BenchmarkR4ClassicSampleReuse$` 与B `^BenchmarkR4RendererPrepareCapture$`。A至少ColdNoTracks、WarmPaused、WarmStep、Continuous64/128、Global64、Camera64；参考与proof两路须同完整Sample＋自有body冻结边界，不能拿纯key时间代整frame。B两路均完整Prepare＋实际fake Capture编码/释放，含冷、相同/暂停、随时间静态、step平台/边界、单编辑及全动态miss。

每形状单列ns、alloc/bytes、实际calls/reuse/copied及定义plan/cache驻留；cold、probe+miss双重验证、异时O(消费者×log键)和旧新body并存等负成本必须与热命中收益同报。无收益/退化也保首轮结果，不自行叠其它微缓存。CPU组件不代替GPU/窗口，不相加包含项或把计数换算普通FPS。

真实Western使用既定同一局部视角，记录实际SamplerCalls/ReusedSnapshots/PaletteCopiedBytes、逻辑实例/PaletteBytes、cache保留与预算旁路；播放/暂停、相机变化和暖Add/变换/UndoRedo必须取得新作者或模拟状态、新sample及真实completion＋present，并观察实际姿态。请求入队/作者/Apply、准备与提交、completion/present、外部HTTP轮询和PNG各按实际端点分域，不从不同帧/时基相减归因，不用visible比例预填收益。

本批无作者/资源/保存生产改动，**不重复整WPM、完整SaveAs独立审计或新PID矩阵**，同域保存事实沿[0.4报告](ACCEPTANCE-0.4.0.md)，注明沿用而非重验。该范围以根最新裁决为准，覆盖A只读稿第7节较早的宽建议；A原稿不追改。GUI seek未验项继续保留，不为本缓存批新增无证产品修复。

## 12. 实施与验收顺序

根已预先保存[相关验收范围](../tmp/acceptance-0.5.0/scope-plan-r0.json)和[25项保护基线](../tmp/acceptance-0.5.0/protected-inputs-before-r0.json)，两者仅为事前计划/输入身份，非本批运行结果。原21项沿紧邻R3验收后回执复核身份，本轮另登记0.4 EXE、manifest、保存副本及验收报告，不冒本次全部原件重读。

1. 根已审定并保存本计划/接口为b5a0de2，已明确授权整批实施；此门已完成，不表示任何运行验证通过。
2. A/B/C按18路径及owner完成全部生产、直接合同、独立参考与组件源码，gofmt可用，不提前测试、类型检查、构建或开产品。各READY含完整实际路径/SHA、精确selector和未完边界。
3. 根全批源审/串行提交后，统一相关CPU/race、两个组件基准、唯一实际GPU和代表Western暖编辑；集中收齐失败，整批修复齐后再集中复验。
4. 根据实测计数/成本决定是否接受该限定检查点，维护来源及负结果；不把source READY或命中计数冒实际新帧/收益，也不写未执行的门。

更完整的原生可编辑视口调度/安全提前可见性仍需闭合上述caller/时钟/包围证据。水、专用悬崖/坡道、岸浪、荒芜、FX/附件/灯、完整环境、共享RNG和其它原生编辑目标均继续总路线；单位/物品编辑、整游戏脚本不自动扩大。


## 13. 实际交付与限定验收（2026-10-23）

A六路径、B十一和C唯一Version常量已交付，根按模块保存开发检查点后完整源审；[C源审](../tmp/r4-20261023/c-review/review-r0.md)发现两GPU owner借同一Terrain.Points的问题，仅夹具在a58752e前修复。首轮CPU/race和实际GPU的失败集中收齐后，A修anchor-only无HANIM的错误预期，B修垂直相机及非法B4输入/实际LUT注入夹具；均测试文件，生产与benchmark正文保持。最终窄3主8子CPU/race、完整实际GPU已通过，完整计数、来源与所有组件正负成本见[验收记录](ACCEPTANCE-0.5.0.md)。

候选EXE来源`e6b6ce753082cab4c2053fde657d66a3636fcb39`、SHA256 `a9f90bebcd6141da42d80a4c143ffba888550ee83310ae9723044f036e7734fc`。Western实际播放/暂停、相机、暖编辑新帧、删除重挂与同Doc空cache恢复均有完整票据/PNG：暖变换/UndoRedo匹配sample各只1次Sample，冷恢复首sample则完整重建，不能省略其约14.270s代价。净0退出及25项保护保持，根已判限定模块通过；具体提交与封存身份详见[0.5报告](ACCEPTANCE-0.5.0.md)所指清单，不预填未知值。0.4保存/新PID与GUI seek未验项按原报告沿用；未额外运行原生客户端、完整保存或普通FPS。普通水资源/时基仅有后续只读候选，不因研究闭合自动获得产品施工授权。
