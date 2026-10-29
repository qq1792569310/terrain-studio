# R41：Game PRE2 Visibility完整消费合同

本页依据[正式文档授予](../tmp/r41-game-pre2-visibility-20261029/root/formal-plan-grant-r0.json)、[根设计审定](../tmp/r41-game-pre2-visibility-20261029/root/design-review-r0.json)及[固定选择表](../tmp/r41-game-pre2-visibility-20261029/root/selection-plan-r0.json)形成；整批实施与功能另按流程授予，状态只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。接续基线为clean `7be04b7104ace580986d47130fe63b7388c5735b`。目标0.17.20未由本文构建；实际上一产品／功能仍为[0.17.19](ACCEPTANCE-0.17.19.md)的clean `3af9b8a1b9cf06c33a8cfb6e2762beb8cf929e8e`，后置维护7be不替换实际来源。本文没有预填本轮PASS。

## 1. 范围与原生依据

[候选源审](../tmp/r41-game-pre2-visibility-20261029/root/candidate-review-r0.json)和[A设计](../tmp/r41-game-pre2-visibility-20261029/a/design-r0.json)、[A选择补充](../tmp/r41-game-pre2-visibility-20261029/a/design-selection-r1.json)闭合77EC10→77D350→77A720／19F190、826DC0实际槽与789EB0、789960／7898C0历史。合法SEQ键0/2、Frame1、Hermite的A.Value=A.Out=B.Value=0、B.In=1产生Game **+0.5**，当前两旧入口为**−0.125**，翻转continuous的>0门。mixed单键KP2V每pose应复制，不能套其它属性的F no-write。只修PRE2 Visibility/KP2V，两真实入口均闭合；七其它PRE2属性、RIBB曲线、节点／TXAN／GEOS标量数学不自动扩展。

`CompilePRE2Game`继续只管Game源版本准入，与`CompilePRE2`共享物理编译；执行策略由正式producer与每次Publish显式输入选择。旧低层零值不自动Game。原机FP、完整tuple历史、配对像素及天气Game创建输入各保原域，M18尚未补交、不重索也不作共同前置。

## 2. KP2V数值、历史与布尔合同

- 每次实际pose先default1。nil、compiledCount0、local空window均为1且不清／伪推进cursor；无SEQS先早返，不能访问`sequences[-1]`。单键local/global均更新left并复制A.Value，不受preF阻止。
- local用现`modelTrackCache[7]`独立历史；F0从first，F1沿当前window旧left。先按原signed32回绕计算delta，first且key>query时用SEQ.End fallback，但delta不重算；right末槽回window.first。冷F1／跨window F1只用R36兼容seed一次，明确不是原机冷cursor证据。
- global沿789960／7898C0旧left查找，忽略F重置；冷／失效sentinel seed0。query早于旧键回0；before-first以GLBS period回退再查，delta仍取首次键，right末槽回0。plain取自身ClassicTime，mixed取opaque token实际单槽global，不能把PreviewGlobal当所有GLBS。
- den/delta保int32回绕；有有效SEQ时den<0只加一次SEQ跨度，即使global轨也不改用GLBS；den0复制A／mode0，其余先各落f32再除，不clamp。SEQ−1＋已有compiled global键的旧公开组合仅保原GLBS period兼容；local无window/default1，不冒原生currentSEQ等价。
- mode1逐f32两积后加；mode2实际槽为A.Value／A.Out／B.In／B.Value，mode3原四槽Bezier／Horner。只提取`classic_scalar.go`既有逐f32纯值叶，原GEOA/KMTA API／State／opacity／key不变，不把nodeVector／textureVector当KP2V。
- 源Value／真实切线等finite资格不变。只有Game第7槽的合法finite源派生IEEE免旧结果finite拒绝，直接`v>0`：NaN／−Inf／±0为false，+Inf为true。另七属性原数学、F与finite门不动；不clamp、正规化NaN或新增float读面。
- continuous仍要求Squirt0；rate零→正burst原合同保持。隐藏只停新出生，旧Live继续积分／衰老／draw；0Live emitter仍保原kind2 row，不加Visibility绘制裁剪。Freeze／renderer重试／重封不调用KP2V。

## 3. 显式载体、绑定及现有摘要

A定义`PRE2VisibilityDomain uint8`，`PRE2VisibilityLegacy=0`、`PRE2VisibilityGame=1`，字段统一`VisibilityDomain`。载体为B的`ModelAsset`，A的`PRE2PublishInput`、`ModelPoseInput`、`ModelNodePublicationInfo`、`ModelPublicationInfo`、`PRE2EmitterSnapshot`、`RibbonModelSnapshot`；plain另有`VisibilityPreF bool`。无PRE2正式资源为0，不借NodeDomain／材质域／轨道presence猜策略，也不把GEOS ScalarState搬进pureFX。

PRE2 model／emitter与RibbonModelState独立绑定，首次Publish在目录／flags／calls／COW／hook等首副作用前检查enum与既有绑定。prototype未绑定；真实clone首次选择，已有普通clone／warm/candidate保绑定，失败后不能以published=false换域。snapshot必须等可信asset域，mixed token／publication／Ribbon snapshot也等同域；NodeDomain对World／velocity／位置的原资格不被Visibility放宽。old flight／packet只持自己的冻结域与引用，不原地覆盖。

以下序列化是审定合同，**全部仅Game1写入，Legacy0不多写任何0字节**。ASCII tag均包含末NUL，整数均Little Endian；`T(tag)=LE64(UTF8字节数)∥UTF8(tag)`。每段就在相应记录现节点策略字段之后，未改字段原顺序保持。System只在现emitter循环写e的策略／hint，由e.model查m读取model自己的独立Visibility绑定／域，不新增model遍历，也不把model bound误写成emitter自有字段。

| 既有摘要 | Game1新增段 |
|---|---|
| PRE2System.logical digest，每实际Game emitter | `T("pre2-visibility/1\x00") ∥ LE32(emitter域) ∥ LE32(model Visibility已绑定0/1) ∥ LE32(model域) ∥ LE32(uint32(cache[7]))`；hint是32位词，−1为ffffffff，不用机器int字宽 |
| RibbonModelState.hash | raw `"pre2-visibility/1\x00" ∥ u8(域) ∥ u8(已绑定0/1)` |
| ModelPublication.VisualKey | raw `"pre2-visibility/1\x00" ∥ LE64(域)`；原Digest包含VisualKey自然承接 |
| renderer pre2DrawHash | `T("pre2-visibility/1\x00") ∥ LE32(snapshot域)` |
| renderer modelCatalogHash | raw `"pre2-visibility/1\x00" ∥ LE64(asset域)`，recovery integrity自然包含catalog |

Publication只拥有既有world／time／proof与新域，**不复制PRE2私有hint正文**；clockHash不掺执行策略。Ribbon snapshot总Digest自然含各model hash，现FrameHash／PRE2SampleHash／receipt沿原链；不另建第三digest。新增字段实际layout、旧新并存及引用费用由集中CPU核，预测padding不算实测。

## 4. PV1完整逻辑身份与物理共享

`PV1(B)=SHA256(UTF8("game-pre2-visibility-source-v1") ∥ 00 ∥ 01 ∥ B32)`，helper为`GamePRE2VisibilitySourceKey`。只对真实Game＋PRE2最外包一次：

| 正式资源 | 完整逻辑source |
|---|---|
| GEOS＋PRE2 | `PV1(N2(S1(M3(L))))` |
| pureFX＋PRE2 | `PV1(N2(L))`，不制造Classic定义 |
| 无PRE2 GEOS／RIBB-only | 原M3／S1／N2组合，Visibility0 |

PRE2CompilerABI1、SourceAssetParseABI2、ClassicCompilerABI1及M3／S1／N2 tag保持。**同一raw**的PRE2 Definition.Info.Key、SourceSHA、RuntimeSourceKey、Classic SharedKey、canonical物理AssetKey、纹理与prototype不因Visibility拆分；Legacy0 key／hash原流保持。pureFX现单canonical0缓存和Game-only源准入槽保持，Game请求返回独立1 view；双顺序及连续warm不得重复包装、重复定义或重计正文。现Game请求已隔离，无旧binary语义共存触发，不加cache suffix或新缓存框架。

R41 HTTP真正改raw后，SourceSHA／物理key／Runtime自然重建，不能冒跨R40／R41数值相等。目录仍`{Asset,Source}`；`retainModelSourceOrder`／`sameEffectCatalog`及renderer恢复加域比较，拒绝旧source或伪同key换策略，不授PV0→PV1暖迁移。

GEOS token配对保持Shared／Runtime／几何序号强门。PV0/PV0旧具名边保；PV1正式111对PV0已知000／100／110，从已知base重构原M3→S1→N2后才外包PV1。同Classic完整Info、同PRE2物理源，仅Visibility不同可具名核`PV1(PV0.SourceKey)==PV1.SourceKey`。不递归剥壳、不反演hash、不造双PV1内层通配alias；`sameModelDefinitions`仍物理Key门，pureFX不借GEOS配对机制拆槽。

## 5. 宿主F、时间、候选与预算

ordinary无RIBB的`effectModel`只增独立`pre2VisibilityF bool`，复用该互斥分支已有anchor／anchored／globalRevision控制元数据：冷F0，实际sequence／frame anchor或global代改变给F0，成功PublishParams才F1并接纳控制元数据。不能由first／published／frame大小、自然loop、pause／speed或GEOS scalarF推F。derived无RIBB新实例F0后F1，保sequenceElapsed／water视觉global，无关普通preview global不能重置它。mixed始终用opaque node.flags&1的**原preF**，不拿Publish出口postF或plain F替代。

新增F只变当前对象／chunk候选，hint只变自有PRE2候选；与原System、Ribbon、publication、bundle共同接纳。失败／Abort／预算拒绝不更新已接纳F/hint、旧bundle、源目录或RNG。Publish不新增抽数，实际Step出生仍按原随机合同。warm保实例／原型、hint/F、逐GLBS与clock；pending／新Scene／reframe不重推进逻辑pose／Advance／PrepareScalar／Stand／KP2V，renderer必要无状态几何Sample与按Eye重建queue仍可做。新Doc冷建F0／冷hint，不从SaveAs持久化执行态。

`QuoteVisibilityWork(domain) (uint64,error)`：Game为`128*(1+E)+8*K`，E实际emitter数、K逐emitter compiled KP2V键数之和，重复求值不按指针去重，乘加查uint64溢出；Legacy0。host在`planRibbonFrame.add`的无Ribbon早返**之前**，对每真实pose且有PRE2的实例加至原c.work，再与scalarWork共守`1<<24`，beginEffects／BeginUpdate／Publish之前失败。schedule非pose、construction／clone及reframe false不sample，不重复计费；mixed不按每hook再算整model。仅新增KP2V增量，不冒旧PRE2整链工作总账，不加core工作counter或新银行。

保原128MiB runtime、64MiB frozen、模型／emitter／point数量与retained预算；真实Sizeof／Offsetof、旧新root并存、typed／纹理／引用及cold计账需集中检查。合法资源恢复按Native→Pathing→完整TerrainRuntime（含实际Water／Special）→回读accepted Surface／Blight，普通作者双policy／Manifest沿正式入口。ordinary用R36合法母本；derived三族真实完整slot，不删R33 guard或制造空槽接纳。

## 6. HTTP输入、作者、保存与冷开

复用[R40最终driver](../tmp/r40-game-txan-20261029/c/http-r1/run.py)、原四PS和父R28→R26→R16及A四Go容器／审计骨架。A独立KP2V算式／raw／三份expected作必要最小新增，不另建聚合或资源框架。新policy为`r41-game-pre2-visibility-height-metadata-bytes-r0`，候选map为`bin/0.17.20/acceptance/r41-http-input-r0/r41-game-pre2-visibility-http.w3x`。未创建路径只作候选，不作可点击证据。

原26总＝24正文＋2内部、原18正文、8作者／特殊尾／512B前缀保持，member／作者不扩。原R40 MTLS0两层、MTLS1可见Layer2／隐藏3、TGA82B、TXAN及两finite identity KGRT保持。只三份模型变化：

| member | 旧→新字节 | 唯一raw变化与真实路径 |
|---|---|---|
| `R16\plain0.mdx` | 1753→2092（+339） | 新PRE2记录319＋chunk8＋pivot12；96B node ObjectID1／parent0，追加零pivot。正式ordinary无RIBB→PublishParams |
| `R16\mixed0.mdx` | 1973→2312（+339） | 新PRE2 ObjectID2／parent0，同样+339；原Ribbon node1／MTLS0两层保持。正式ordinary opaque hook |
| `R34\ReadyShore\ReadyShore0.mdl` | 2368→2416（+48） | 原PRE2 node2／parent1、Ribbon3与层／节点不改；仅补48B KP2V并校inclusive。实际derived opaque hook |

新记录独立重建节点／ObjectID／parent／flags／PIVT，不盲搬旧ID；171B物理属性**整字节保原Ready**：speed2、variation.25、latitude30、gravity1、life2、rate16、length6、width4、filter0、rows/cols1、headTail2、alpha255×3、scale1×3、Texture0、Squirt0。不采用早期未冻life8／Head-only思路。双Hermite键0/1000、global−1，A.Value=A.Out=B.Value=0、B.In=1、其它切线0，共48B；Frame500作符号见证，原SEQ0..2000。A独立walker在生成时逐chunk／record／真实绑定核上述尺寸、finite资格、PRE2/RIBB presence及完整slot；不能从产品got生成期望。

公开Speed范围`(0,8]`，**Speed0拒绝**。普通两对象Frame500 seek后用短真实非暂停正增量，让后继Frame仍在正Visibility区并产生Live，再pause capture；纯暂停seek不能证spawn。低层GPU Speed0的合法组合不扩HTTP资格。精确数学／flags／hint／逐对象quad由CPU／GPU；HTTP只用现Effects.Runtime总Live、真实帧票据／Present／图像与完整来源，计数可能晚于capture，不能冒同sample逐对象KP2V数值。公开Scalar只Layer0，不冒Visibility或HTTP Layer2数值，0新DTO／matrix或word出口。

同轮跨Doc逐项32字段：R005差集空；R006、R008仅`{Asset,ModelSourceKey}`。Profile.Asset是实际ModelAssetKey；新增R008 PRE2纹理Binding.SourceKey进canonical，map origin含SourcePath／BaseSHA，因此保存副本Asset可变。这是[源依赖设计](../tmp/r41-game-pre2-visibility-20261029/c/design-r0.json)及根审定的事前例外，不从got扩；余30字段严格相等，各Doc播放Handle→Asset／Source独立匹配。同Doc四态／历史／warm仍保Handle、Asset及Source稳定。

主流程完成四态289×7、P1真实000／其它111与4096WPM、后继M／Scope／History／UndoRedo、同Doc新Scene暖恢复及完成且Present新帧，Save1→独立26成员audit→StrictStop。audit的logicalWritten与ByteChanged分别只W3E／WPM，DOO八作者、三新模型／TGA、全部未写正文、内部成员及前缀保新输入。相同实际EXE新PID／创建FILETIME／session／新Doc冷开只核最终redone／P1、实际控制后新帧与Save0，再第二PNG／StrictStop；冷流程不重演作者四态历史。State Ready、旧实例或旧图不能代新帧。

## 7. 41路径完整候选白名单

根审定33实现路径＝24生产／构建＋9测试，加本文等8文档，共41；本阶段只8文档，未授下列实现。跨owner字段由所属owner实现，根只协调／源审／集中验收／串行Git，不代写产品或维护。

| owner | 路径 | 用途 |
|---|---|---|
| A | `internal/war3/mdx/pre2_visibility.go` | 新增Game KP2V pair／值薄核与QuoteVisibilityWork |
| A | `internal/war3/mdx/pre2_types.go` | 显式Visibility域、plain preF及冻结载体 |
| A | `internal/war3/mdx/pre2_sample.go` | standalone第7槽Game分派与独立绑定，保另七槽 |
| A | `internal/war3/mdx/pre2_publication.go` | opaque第7槽Game分派，消费真实preF／时间 |
| A | `internal/war3/mdx/pre2_runtime.go` | 实例／emitter策略绑定、cursor与clone所有权 |
| A | `internal/war3/mdx/pre2_snapshot.go` | 冻结域与现SystemDigest Game续态段 |
| A | `internal/war3/mdx/classic_scalar.go` | 提取既有逐f32纯值叶，原scalar合同不变 |
| A | `internal/war3/mdx/ribbon_types.go` | 混合pose／publication／snapshot显式域 |
| A | `internal/war3/mdx/ribbon_pose.go` | 首副作用前绑定并向真实node token传域 |
| A | `internal/war3/mdx/ribbon_runtime.go` | 混合实例绑定、clone及现state hash |
| A | `internal/war3/mdx/model_publication.go` | VisualKey域分离，原proof／Digest自然传递 |
| A | `internal/war3/mdx/ribbon_snapshot.go` | 只读model snapshot承载域 |
| A | `internal/war3/mdx/pre2_visibility_r41_test.go` | 1新主14直接子，独立raw／数学与生命周期 |
| B | `internal/render/types.go` | 可信ModelAsset.VisibilityDomain |
| B | `internal/render/model_classic.go` | PV1具名source及限定配对／view接纳 |
| B | `internal/render/model_recovery.go` | catalog域摘要与恢复完整接纳 |
| B | `internal/render/pre2_frame.go` | snapshot策略匹配与draw hash；不加可见性draw门 |
| B | `internal/render/ribbon_frame.go` | 混合publication／snapshot域匹配 |
| B | `internal/render/pre2_visibility_r41_test.go` | 1新主6直接子，真实Live→draw及身份 |
| B | `internal/render/pre2_visibility_r41_gpu_test.go` | 唯一1主0子GPU／405点 |
| B | `scripts/build.ps1` | 版本0.17.20及本版构建入口 |
| B | `build/windows/version.rc` | Windows文件／产品版本0.17.20 |
| C | `internal/sceneimport/classic_resources.go` | PV1一次性producer／pureFX view／retain域门 |
| C | `internal/app/shore_runtime.go` | 独立plain F与warm完整catalog门 |
| C | `internal/app/effect_frame.go` | 真实plain控制／显式发布与候选接纳 |
| C | `internal/app/ribbon_runtime.go` | mixed域输入及2^24原wallet工作预扣 |
| C | `internal/app/types.go` | 应用Version0.17.20 |
| C | `internal/sceneimport/pre2_visibility_r41_test.go` | 1新主2直接子，正式资源／共享／恢复 |
| C | `internal/app/pre2_visibility_r41_test.go` | 1新主2直接子，宿主作者／暖冷／原子性 |
| C | `internal/sceneimport/node_arithmetic_r37_test.go` | 当前PRE2 source链及pureFX一次PV1适配 |
| C | `internal/sceneimport/node_rotation_r38_test.go` | 当前mixed／purePRE2 source身份适配 |
| C | `internal/sceneimport/geos_sort_r39_test.go` | 当前mixed／purePRE2 source身份适配 |
| C | `internal/sceneimport/txan_r40_test.go` | 当前mixed source身份适配，冻结数学oracle不改 |

C文档8路径：`docs/R41-GAME-PRE2-VISIBILITY-PLAN.md`、`docs/INTERFACES.md`、`docs/RENDER-BEHAVIOR.md`、`docs/EDIT-SAVE-DEPENDENCIES.md`、`docs/CONSTRUCTION-PLAN.md`、`README.md`、`docs/R17-EXISTING-EVIDENCE-INTAKE.md`、`docs/NATIVE-EVIDENCE-REQUEST-R17.md`。R17两页只在完整旧前缀后日期追加；README只合同入口，施工表只顶部十字段，未新增R41验收历史行。R40计划／报告／oracle、旧失败与工具均冻结。

## 8. CPU／race固定31主65直接子

以下逐字取[选择表](../tmp/r41-game-pre2-visibility-20261029/root/selection-plan-r0.json)：新4主24子＋旧27主41子＝31／65，四包12执行组；GPU另1主0子。每包每模式只compile一次，full组与具名partial组分执行，禁止层级regex笛卡尔扩选。CPU共享180s、fresh race共享600s，编译另记；各组消耗同一剩余预算，不重新分满，也不把总计不符报成超时。未选直接子、整仓FW／旧大GPU均不运行。新raw／expected先独立冻结，再运行；失败收齐归因，禁止从got改oracle或缩断言。

### ./internal/war3/mdx

组 `mdx-new`，完整main，1主／14直接子。

| main | 固定直接子 |
|---|---|
| `TestR41GamePRE2VisibilityExecutionAndClosure` | `explicit_policy_and_node_domain_independence`<br>`missing_empty_and_no_compiled_sequences_default_one`<br>`single_key_written_every_pose_plain_and_opaque`<br>`local_hint_history_pref_reset_and_compat_seed`<br>`global_hint_history_ignores_pref`<br>`fallback_delta_signed_wrap_den_zero_and_minus_one_compat`<br>`f32_ratio_linear_and_mode0`<br>`hermite_right_slot_and_bezier_horner`<br>`source_finite_and_internal_ieee_boolean_only`<br>`continuous_squirt_and_hidden_live_tail`<br>`binding_before_side_effects_candidate_abort_and_prototype`<br>`cold_clone_warm_recovery_and_hidden_cursor_identity`<br>`logical_source_snapshot_and_legacy_digest_boundaries`<br>`actual_layout_quotes_and_linear_work` |

组 `mdx-scalar-r34`，完整main，1主／12直接子。

| main | 固定直接子 |
|---|---|
| `TestR34ClassicGameScalarExecution` | `explicit_policy_and_legacy_key`<br>`wire_slots_and_cold_defaults`<br>`empty_single_and_pref_no_write`<br>`global_seq_span_and_zero_den`<br>`signed_wrap_and_f32_ratio`<br>`linear_sse_rounding`<br>`hermite_raw_slot_quirk`<br>`bezier_horner_order`<br>`finite_overflow_nan_and_negative_zero`<br>`carry_opacity_and_private_instances`<br>`publication_pref_result_and_proof`<br>`immutable_state_quotes_and_recompiled_definition` |

组 `mdx-scalar-r36`，仅下列具名直接子，1主／2直接子。

| main | 固定直接子 |
|---|---|
| `TestR36ClassicGameLocalScalarCursor` | `fallback_delta_and_modes_preserved`<br>`global_legacy_and_publication_boundaries` |

组 `mdx-plain-legacy`，完整main，3主／0直接子。

| main | 固定直接子 |
|---|---|
| `TestR13PRE2ConstructorCloneHeldAndSharedCRT` | 0直接子 |
| `TestR13PRE2PublicationPostorderAndNativeGlobalSkip` | 0直接子 |
| `TestR13PRE2TracksTRSPivotAndCurrentDrawWorld` | 0直接子 |

组 `mdx-opaque-legacy`，完整main，3主／0直接子。

| main | 固定直接子 |
|---|---|
| `TestR16RibbonMixedPublicationSharesPoseAndInterleavedPRE2` | 0直接子 |
| `TestR16ClassicPublicationKeyDoesNotRetainAndNilBehavior` | 0直接子 |
| `TestR16PRE2PublicationNodeAuthorityAndLegacyPath` | 0直接子 |

### ./internal/render

组 `render-full`，完整main，9主／8直接子。

| main | 固定直接子 |
|---|---|
| `TestR13PRE2PureAndMixedSources` | `纯效果`<br>`混合网格` |
| `TestR13PRE2FrameIdentityAndFailureAtomicity` | 0直接子 |
| `TestR13PRE2FlightCopyOnWriteAndReceipt` | 0直接子 |
| `TestR13PRE2DerivedRecoveryAndRetirement` | 0直接子 |
| `TestR13PRE2BudgetAndGPUPrepareRetry` | 0直接子 |
| `TestR13PRE2ResidentDrawDirectory` | 0直接子 |
| `TestR16RibbonFrameBundleIdentityAndAtomicity` | 0直接子 |
| `TestR16RibbonFlightsCompletionAndWarmRecovery` | 0直接子 |
| `TestR41GamePRE2VisibilityConsumersAndIdentity` | `pure_and_mixed_births_to_quads`<br>`single_key_f_reset_and_existing_live_draw`<br>`visibility_domain_source_and_physical_sharing`<br>`snapshot_domain_and_atomic_rejection`<br>`ordinary_derived_and_offscreen_directory`<br>`warm_old_flight_and_packet_receipt` |

组 `render-partial-1`，仅下列具名直接子，1主／3直接子。

| main | 固定直接子 |
|---|---|
| `TestR30GameSourceVersionConsumersAndRecovery` | `mixed_geos_pre2_ribb_packet`<br>`pure_effects_without_geos`<br>`warm_recovery_and_foreign_catalog` |

组 `render-partial-2`，仅下列具名直接子，1主／1直接子。

| main | 固定直接子 |
|---|---|
| `TestR34GameScalarFrameConsumersAndRecovery` | `derived_local_time_and_mixed_publication` |

组 `render-partial-3`，仅下列具名直接子，1主／2直接子。

| main | 固定直接子 |
|---|---|
| `TestR37GameNodeArithmeticConsumersAndIEEE` | `derived_and_mixed_node_domain_binding`<br>`pre2_ieee_depth_heap_quads_and_full_count` |

组 `render-partial-4`，仅下列具名直接子，1主／1直接子。

| main | 固定直接子 |
|---|---|
| `TestR38GameNodeRotationConsumersAndIdentity` | `rotation_publication_and_fx_ieee_closure` |

### ./internal/sceneimport

组 `scene-full`，完整main，5主／12直接子。

| main | 固定直接子 |
|---|---|
| `TestR41SceneGamePRE2VisibilityViews` | `formal_views_and_physical_sharing`<br>`warm_recovery_and_source_binding` |
| `TestR37SceneGameNodeDomainAndPhysicalIdentity` | `formal_game_classic_fx_and_shore`<br>`pure_fx_bidirectional_cache_views`<br>`logical_domain_and_shared_physical_identity`<br>`fresh_recovery_budget_and_rejected_source` |
| `TestR38SceneGameNodeRotationIdentity` | `formal_sources_and_v2_cache_views`<br>`old_semantic_keys_and_fresh_recovery` |
| `TestR39SceneGameGEOSSortKeyIdentity` | `formal_sources_material_v2_cache_and_ieee_center`<br>`current_semantics_warm_rebind_and_pure_fx_views` |
| `TestR40SceneGameTXANResourceIdentity` | `formal_m3_sources_canonical_cache_and_pure_fx`<br>`current_semantics_warm_rebind_and_rejected_sources` |

### ./internal/app

组 `app-full`，完整main，4主／10直接子。

| main | 固定直接子 |
|---|---|
| `TestR41HostGamePRE2VisibilityLifecycle` | `ordinary_derived_publish_f_and_author_history`<br>`warm_pending_abort_and_new_doc_cold` |
| `TestR37HostGameNodePublicationAndRecovery` | `ordinary_pre2_and_mixed_real_publish`<br>`derived_time_and_minus_one_sequence`<br>`candidate_abort_pending_and_physical_rng`<br>`author_warm_cold_and_save_boundary` |
| `TestR38HostGameNodeRotationLifecycle` | `ordinary_pre2_and_mixed_real_rotation_publish`<br>`author_warm_cold_and_save_boundary` |
| `TestR40HostGameTXANLifecycle` | `ordinary_and_derived_publication_author_history`<br>`same_doc_reframe_and_new_doc_cold` |

## 9. 唯一GPU：5视图／405点

`TestR41GamePRE2VisibilityGPU`仅1主0子，共享180s，512×512、单scene／单capture／单copy／1PNG。3物理raw：H纯PRE2、M同轨PRE2＋RIBB无GEOS、N无KP2V邻居；5实际view／对象HG、HL、MG、ML、N，域1/0/1/0/1，Node均0隔离Visibility；CPU另核Node1/V0与Node0/V1正交。

GPU独立输入为SEQ0..2／Frame1、Squirt0／rate4／life2／dt.5／density1，零速度／宽长／gravity，head-only scale48，1×1白纹理／全stage白alpha1／scale48，原合法Unshaded／Unfogged及Blend。此GPU体不同于HTTP原171B，不能把GPU head-only倒写HTTP。mixed低层Sequence0/Frame1/Speed0/Pausedfalse后Increment500ms保持visual1而delta.5，首次Ribbon tick0；两原ring为空但各保kind3 row。

独立预期HG／HL／MG／ML／N Live=2/0/2/0/2，共24 head顶点／36索引。q20=0；q24=7＝5kind2＋2空kind3，prefix为HG,HL,MG,RMG,ML,RML,N；原shortsort等距compare返回−1而非0，完整sorted为**RML,MG,RMG,ML,HG,HL,N**。真实words固定：

| ID | 六个24B word |
|---|---|
| HG | 2,0,48400000h,1,0,0 |
| HL | 2,0,48000000h,2,0,0 |
| MG | 2,0,48400000h,3,0,0 |
| RMG | 3,0,48400000h,1,0,0 |
| ML | 2,0,48400000h,4,0,0 |
| RML | 3,0,48400000h,2,0,0 |
| N | 2,1,48000000h,5,0,0 |

War3 WORLD中心HG(−256,256,256)、HL(0,256,256)、MG(256,256,256)、ML(−256,256,−256)、N(0,256,−256)先按现XZY转Kaiju。固定view diag(1,1,−1,1)、projection diag(1/512,−1/512,−1/2000,1)，投影中心依次(128,128)/(256,128)/(384,128)/(128,384)/(256,384)。目标R8g8b8a8Unorm、clear RGBA(0,0,0,255)及实际depth附件旁录；terrain只投影row256。五中心各±4的9×9＝405确定点，tol0，HG/MG/N白、HL/ML黑；不另加背景样点，quad边距至少19.5px。这是本API确定有限点的事前独立预期，不是原机像素gold。

packet为PRE2三run＋ground四run＝7，RIBB零run，0 GEOS／0 modelStorage，PRE2 push每run96B／总288B；不能套R40的13run／1728B。source/runtime去重3prototype、clone5，真实node／Head/Tail／ordinal、pool及纹理逐项核，不靠后来Ready目录回填。最多64次公开Prepare／Render／Poll，仅换共同头并Snapshot／Freeze已有结果，不重复Advance／Publish／Step／出生；额外copy失败。fence＋Present、target、receipt、sample／packet hash、geometry及旧flight引用必须同实际capture token；[B设计](../tmp/r41-game-pre2-visibility-20261029/b/design-r0.json)保具体独立推导。

## 10. 施工、复用及证据边界

先根审本8页→另授整批33实现／本轮最小临时工具及独立raw／expected→齐件源审后将计划与完整实现一起保存第一检查点→集中四包type／CPU／fresh race／唯一GPU→本版产品／侧车及HTTP主冷→独立audit／严格Stop／精确清理→实际验收维护。未因本文先单存文档检查点，也不在静态阶段运行功能。

临时工具候选为C新1Python＋4PS，继承R40最终有效root wrapper、三parent真实来源门，A沿四Go容器／保存审计侧车。新helper真实写后bytes／ticks／mtimeNS封存，加载前后核；不可复制新文件而抄旧ticks，不改旧helper或父driver。工具编译根仅`bin/0.17.20/verification/r41-http-helpers`，所有build／test／PNG／saved归本版新槽，tmp本轮32MiB。旧129唯一保护＋历史29、原输入／失败／oracle和R37被拒清理均保持；不为合并证据新造框架，现直接定向执行成本与最小适配已足够。

所有功能须记录实际clean源码／构建输入、命令、环境、逐组JSON及source前后门；后置维护SHA不替实际产品与功能SHA。只允许授权工作；不读／stat／扫config，不文件hash或新原机取证，不push／tag／改历史或派子换模型。限定KP2V通过也不等于完整War3渲染1:1、正常Close／device-loss或KKWE真实编辑完成；完整Goal仍active。
