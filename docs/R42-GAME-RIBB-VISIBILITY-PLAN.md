# R42：Game RIBB Visibility完整消费计划

本页按[八文档授权](../tmp/r42-game-ribb-visibility-20261029/root/formal-plan-grant-r0.json)形成，最终接口以[根设计审定](../tmp/r42-game-ribb-visibility-20261029/root/design-review-r0.json)和[唯一选择清单](../tmp/r42-game-ribb-visibility-20261029/root/selection-plan-r0.json)为准；整批施工与功能另依流程授予。轮次、实际构建来源与实施／验收状态只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。目标版本0.17.21不表示已构建；R41已验来源、失败原件和计划／报告保持。

## 1. 范围与证据层

仅修Game RIBB的KRVS完整读侧执行和真实普通／派生消费，另闭合同mixed派生链合法冷010的渲染快照资格。其它五RIBB属性、PRE2七参数、节点／材质数学和KKWE编辑不扩。CompileRibbonGame仍仅源版本准入；低层默认Legacy0，执行域由可信producer和真实Publish显式选取。

原生链77F9D0→77A940与789EB0、local/global lookup、775990→7863A0→780270及四mode纯值叶按[A完整源审](../tmp/r42-game-ribb-visibility-20261029/a/design-r1.json)使用；KRVS对应source+0x14C是360B记录及其它五轨穷尽互认的布局推理，不冒原PE新增实测。合法Hermite中点Game +0.5／旧−0.125改变bit0，空窗F0默认1而旧值0是另一已证直接差异；另须保持单键F1 no-write及lookup先更新hint的KRVS调用者边界，不把它说成本轮新增差异，也不得套R41 KP2V“单键每pose复制”的合同。外部finite源准入保持，内部派生IEEE只作>0：NaN／−Inf／±0 false，+Inf true；不存新float状态或公开载荷。

完整链必须是资源／输入→作者事务→全部直接派生→局部实际draw→历史／暖恢复→Save审计／同EXE新PID冷开。数值、CPU geometry、独立GPU与公开HTTP各承本层事实，不能相互替代或冒原机配对像素／完整1:1。

## 2. KRVS caller、F、lookup与逐f32

新私有ribbon_visibility.go仅给publishProperties的slot0分派；其它五槽仍旧ribbonSample。复用已证classicGameScalarValue／classicScalarLocalLeft纯叶，不改classic_scalar／classic_track，不移植GEOS ScalarState或PRE2壳。

| 实际情况 | lookup／setter合同 |
|---|---|
| nil／compiledCount=0 | 不lookup、不改hint；caller总compiled键0使最终写1，F0／F1均置bit0。 |
| total>0但local window空 | hint不改；F0默认写1，F1 no-write保旧bit0。 |
| window Count=1 | 先lookup更新left／right／delta，再作F门；F0写Value，F1 no-write。 |
| Count>1 | 始终写；mode0或den0拷A，其余按本域纯值叶。 |

local F0从合法first，F1续有效left；失效索引只沿原RIBB first／forward防越界，不新二分兼容。先signed比较回first，末槽unsigned终界或前探；delta=int32(uint32(query)−uint32(A.Frame))在fallback前保存。before-first用当前SEQ.End重选left，保首次delta，right到末尾回first。

global直接用controller.globals[track.global]实际相位，不用previewGlobal总数或再取另一模；F0不重置旧left。before-first按实际GLBS period选left，仍保首次delta。den=int32(uint32(B.Frame)−uint32(A.Frame))；负den只加一次当前有效SEQS跨度，global亦不换成GLBS period。ratio=F(F(delta)/F(den))，每中间值f32，不clamp；den0转step。四mode的真实右槽为A.Value／A.Out／B.In／B.Value，保逐f32线性、Horner和store次序。

无compiled SEQS时合法local／global均compiled0；有compiled SEQS时原controller拒Sequence−1，不搬PRE2的该兼容分支或取seqs[-1]。raw零键只作现V3 Compile负断言，不外推原Game整资产硬拒。极端signed回绕／失效hint只按薄核算术层测试，不伪装成合法raw路径。

属性→world／pivot→ReadTick→step、postorder混排、成功尾F1和隐藏后旧尾继续积分／衰老／绘制均保持。renderer不采KRVS，不加visibility draw gate删尾，零几何仍保原完整kind3 row。

## 3. 独立域、绑定与既有摘要

A定义`RIBBVisibilityDomain uint8`：`RIBBVisibilityLegacy=0`、`RIBBVisibilityGame=1`；统一字段`RibbonVisibilityDomain`只放四公开载体：

| 类型／所有者 | 用途 |
|---|---|
| render.ModelAsset／B | 正式可信view与renderer接纳域 |
| mdx.ModelPoseInput／A | 每真实Publish显式策略 |
| mdx.ModelPublicationInfo／A | 共同publication与既有摘要 |
| mdx.RibbonModelSnapshot／A | 冻结state getter和render校验 |

state私有域／bound放现PRE2绑定段后；不添ModelNodePublication token、PRE2 system、EmitterSnapshot或HTTP DTO的无消费者字段。ModelNodePublication仍为PRE2 hook，现`VisibilityDomain`继续仅指PRE2。

Publish与Node／PRE2同处，先校enum／已有绑定，再绑定，早于calls／COW／hook／tick／cache。prototype未绑定；构造、Clone和无pose Freeze不提前绑域。已绑定不可换域，失败／Abort保旧root，不能以published=false误认允许改绑。正常COW先复制全full rings，再lookup私有slot0 hint；同candidate多pose复用已拥有环。

合法公开RIBB定义必须非空；NativeAnimationHandleRetained初值含RIBB且后续不清false，New保0x80，控制和Clone不清full。成功Publish才置F1，New／Clone／seek／sequence／global控制清F；所以不存在已证公开simple→full或首Game冷F1。newRing／CloneNative六cache全0，ring.hash六cache原LE64保持；无sentinel、init位、firstBind cache初始化或R36／PRE2二分支路。M18未知冷初值不冒原生已证，仍不重问。

摘要扩展只Game1，Legacy0完全旁路。令`T(s)=LE64(len(s)) ∥ s`，tag为含末NUL的ASCII `ribb-visibility/1\x00`，精确18B，与RV1 source tag分开。

| writer位置 | Game1新增字流 | 增量 |
|---|---|---:|
| RibbonModelState.hash：现PRE2段后、DocID前 | raw tag18＋u8域＋u8 bound | 20B |
| ModelPublication.rehash：Node／PRE2段后、VisualSequence前 | raw tag18＋LE64域 | 26B |
| modelCatalogHash：现PRE2段后 | raw tag18＋LE64域 | 26B |
| ribbonDrawHash：w.bytes(pubDigest)后 | T(tag)＋LE32可信model域 | 30B |

以上为语义字流长度，非struct Sizeof预测。publication外层继续包含VisualKey；clockHash原流不动，不复制ring hint。Ribbon snapshot仍沿state digest／既有Frame／packet／receipt，旧flight持自身冻结域和引用；snapshot／publication／可信asset逐一同域，错源／域／Doc／generation仍拒绝。

## 4. RV1、canonical与物理共享

B提供`render.GameRIBBVisibilitySourceKey(base LogicalSourceKey)`：

```text
RV1(B) = SHA256(UTF8("game-ribb-visibility-source-v1") ∥ 00 ∥ 01 ∥ B32)
GEOS+RIBB       = RV1(N2(S1(M3(L))))
GEOS+PRE2+RIBB  = RV1(PV1(N2(S1(M3(L)))))
pure RIBB      = RV1(N2(L))
pure PRE2+RIBB = RV1(PV1(N2(L)))
```

仅实际Game＋RIBB在最外包一次，PV1在内；无RIBB新域0且不包空RV1，Legacy原链。下文旧PV1“最外”仅指其PRE2形成时链，当前有RIBB时由RV1再外包。M3／S1／N2／PV1 tag及ParseABI2／ClassicABI1／Ribbon typed ABI保持，无新cache suffix。

相同raw及其它M/S/N/PV条件固定，RV0→1不改Definition、RuntimeSourceKey、SharedKey、canonical AssetKey、纹理或prototype。pureFX canonical保全零域，Game返回值copy依次装饰N2／PV1／RV1；双load顺序各验一次，不把已包装cache再包。Game-only源仍先过原准入门。完整Game／Legacy GEOS仍会因M3/S1/N2 FullKey有不同AssetKey，不能据FX物理共享放宽sameModelDefinitions。

GEOS alias仅从已知base重构原M/S/N/PV具名边后再包RV1，或在同完整Info／相同PRE2域与Shared／Runtime强门下认直接RV1(base)↔base；不递归剥壳／hash反演／通配跨源。两个RV1未知内层不凭共同物理授token别名。pureFX Definition=nil绕过GEOS token配对，仍保完整物理definition／prototype门。retainModelSourceOrder与sameEffectCatalog显式比新域；新raw加KRVS后摘要自然重建，不要求与R41原值相等。

## 5. 一次预扣与旧root成本

`(*RibbonDefinition).QuoteVisibilityWork(domain) (uint64,error)`：nil／坏域返回riberr，Legacy0为0，Game为`128*(1+E)+8*K`。E=len(emitters)，**K是逐emitter track[0].compiledCount之和**，不是len(keys)，共享指针不去重。逐uint64乘加溢出检查并返回ErrRibbonBudget；无SEQS但raw非零键时compiled0，E1/K0=256；E1/K2=272，E2/K4=416。

C在planRibbonFrame.add对每实际pose且m.ribbon!=nil计一次，和既有PRE2 quote／QuoteUpdate.WorkStepsUpper入同c.work，再与scalarWork共守2^24；整候选费用通过后才beginEffects／BeginUpdate／Advance／Publish。false-pose、construction、Clone、reframe(false)不新采KRVS或计不存在的pose；不改QuoteUpdate验真／签名，不加工作银行。

旧root＋candidate COW rings／冻结headers仍用原真实sizeof／容量quote。原128MiB Ribbon、65536 model／emitter、4194304 point、256MiB cold、2^26 compile门保留；实际layout／Offsetof／并存峰值后续测，不预填padding。既有install／maintain construction quote、CRT／ID／RNG与作者事务时机保持；后续pose失败不冒已提交GlobalStep／作者操作从未发生。

## 6. 冷010混合快照完整资格

真实schedule Rectinside但frustumoutside可Flags2=1／Flags1=0：已构造并注册mixed PRE2＋RIBB，尚未pose／submit。若全收其冷0域正文，两个renderer在eligible前的强域门都会拒绝，不能仅省RIBB或提前绑Game躲门。完整设计见[A cold-r2](../tmp/r42-game-ribb-visibility-20261029/a/design-cold-r2.json)。

新增`(*PRE2System).SnapshotForRender(input PRE2SnapshotInput)`，不改Input struct、默认Snapshot签名／完整语义或旧位置式字面。二者共用私有snapshot(input,renderOnly)，只两宿主render冻结点effect_frame与scalar_runtime显式换方法，其它调用保持。

仅当前Doc且owner model存在，`!published && !nodeDomainBound && !visibilityDomainBound && !retired`，emitter `len(live)==0 && flags&0x900==0`，ordinal有效且model.emitters[ordinal]==emitter.id，才是可省pristine cold。未知owner／错误归属、任一bound、半失败／published、active、retired或live均保。仅校验即拒且无副作用调用与从未调用同态；不加attempt追踪、F／init状态或外部skip predicate。

原默认／render零省略均用原Dfull。只有本Doc确省行才复用**同一个**p2hash.Reset，写：

```text
Dfull32 ∥ T("KKWE-PRE2-RENDER-COLD-1\x00") ∥ LE64(N) ∥ LE64(ID0) ... LE64(IDN-1)
```

tag含末NUL24B，精确`72+8*N`，N0亦72B；N和有序ID只取实际输出正文升序，不能用全System IDs／map遍历／未过滤count。覆盖既有Info.Digest，无第三公开digest、第二hasher／资格map／ID数组；原full writer机械抽出复用，默认完整字流不变，外Doc冷项不能触发本Docmode包。

原完整snapshot预算`256+8*Eall+192*Ddoc_full+36*Ldoc_full`、检查顺序、ids cap Eall与out cap Ddoc_full保持，不按省略减额；每row O(1)资格，增量O(Ddoc+N)，不作O(E²)。固定预算例Eall3/Ddoc2/L0=664，663两方法拒／664均可，render N1/cap2；Eall2/Ddoc1/L0=464且render N0。这里只是后续独立断言合同，未运行。

C Ribbon snapshot仅省derived未submitted且无PosePublished的已知pristine冷state；普通objects、已发布非pose旧尾／重封均保完整目录与域门。010→111在原ID上首次真实F0绑定并采样，无二次构造／RNG／延迟注册；warm／Abort／candidate失败共验。构造时机、held／active／retired引用、System／RNG／全预算和renderer门保持。

## 7. 宿主与合法输入前提

普通与derived正式producer均传独立新域；原node preF只由真实controller给，不新宿主RIBB F。PRE2 plain独立F仍原anchor/global代，GEOS ScalarState和NodeDomain不参与KRVS策略。作者Transform／UndoRedo、三族完整声明slot、真实Stand、water视觉时间／GLBS及失败共同接纳保原。

pending／warm新Scene／reframe不重推逻辑pose、Advance、PrepareScalar或Stand，不新采KP2V／KRVS；renderer必要无状态几何Sample／按Eye重建queue仍可做。实际View必须取R41已接纳status.View，不回退desired相机或宽高重构；旧R41确定性交错子沿唯一集合复用。

新正夹具沿合法R16 BONE/PIVT/GEOS/MATS母本，NoBone原源仍明确负例。ordinary用合法R36母本，不复用R33 ordinary清槽后又要求每族一槽的矛盾配置；derived三族完整slot不缩。Open双BrushRules／TerrainPolicy／Manifest，绑定Native→Pathing→完整TerrainRuntime Catalog/Surface/Materials/Schedule/Blight/CliffRules/Limits，必要SpecialUniverse，并回读accepted Surface/Blight。

canonical反斜TGA键写原pixels，关闭RW后通过公开MPQ重开与Document Has/Size/Read完整核模型／纹理bytes；DOO／作者255与Profile Ready/Error/ConsumerReason/实际路径、Scene Asset/Source正前提必须先于索引，失败Fatal，不跳case／伪造Ready。四consumer形态及无Ribbon邻居、plain/mixed/derived、作者历史、warm/newDoc cold和冷010均在既定直接子内闭合。

## 8. 后续整批白名单

未来完整39件＝20生产／构建＋11测试＋8正式文档；本页形成阶段仅八文档获写，31实现路径须根另授。各owner只写自己的路径，根源审／集中验收／串行Git，不代写产品或维护。原依赖指针与第三方工作树保持。

### A：10件

- `internal/war3/mdx/ribbon_visibility.go`
- `internal/war3/mdx/ribbon_visibility_r42_test.go`
- `internal/war3/mdx/ribbon_types.go`
- `internal/war3/mdx/ribbon_track.go`
- `internal/war3/mdx/ribbon_pose.go`
- `internal/war3/mdx/ribbon_runtime.go`
- `internal/war3/mdx/ribbon_snapshot.go`
- `internal/war3/mdx/model_publication.go`
- `internal/war3/mdx/ribbon_native_reference_test.go`
- `internal/war3/mdx/pre2_snapshot.go`

### B：8件

- `internal/render/types.go`
- `internal/render/model_classic.go`
- `internal/render/model_recovery.go`
- `internal/render/ribbon_frame.go`
- `internal/render/ribb_visibility_r42_test.go`
- `internal/render/ribb_visibility_r42_gpu_test.go`
- `scripts/build.ps1`
- `build/windows/version.rc`

### C：13件

- `internal/sceneimport/classic_resources.go`
- `internal/app/ribbon_runtime.go`
- `internal/app/shore_runtime.go`
- `internal/app/effect_frame.go`
- `internal/app/scalar_runtime.go`
- `internal/app/types.go`
- `internal/sceneimport/ribb_visibility_r42_test.go`
- `internal/app/ribb_visibility_r42_test.go`
- `internal/sceneimport/node_arithmetic_r37_test.go`
- `internal/sceneimport/node_rotation_r38_test.go`
- `internal/sceneimport/geos_sort_r39_test.go`
- `internal/sceneimport/txan_r40_test.go`
- `internal/sceneimport/pre2_visibility_r41_test.go`

### 正式八页

- `docs/R42-GAME-RIBB-VISIBILITY-PLAN.md`
- `docs/INTERFACES.md`
- `docs/RENDER-BEHAVIOR.md`
- `docs/EDIT-SAVE-DEPENDENCIES.md`
- `docs/CONSTRUCTION-PLAN.md`
- `README.md`
- `docs/R17-EXISTING-EVIDENCE-INTAKE.md`
- `docs/NATIVE-EVIDENCE-REQUEST-R17.md`

R17两页分别保31875B／22134B完整旧前缀，仅日期追加。Construction仅顶部十字段，README仅合同入口；不改R41封存计划／验收。版本后续同步app/types.go、scripts/build.ps1、build/windows/version.rc为0.17.21；不以未来维护HEAD替换真实构建来源。

## 9. 固定CPU／race清单

唯一集合35主87直接子／四包七组，新4主24子＋旧31主63子；A12/26两组、B8/18三组、scene8/20一组、app7/23一组。CPU180s／race600s是执行共享总预算，编译另计；每包每模式编译一次，逐组计真实JSON结果。预算八个含斜杠的t.Run按完整terminal计，不能按Split深度漏数或虚构未输出中间父节点。

### ./internal/war3/mdx：12主／26直接子

#### mdx-full：11主／22直接子

整主执行；不扩大到未选子。

| 主入口 | 直接子数 | 精确直接子／terminal名称 |
|---|---:|---|
| `TestR42GameRIBBVisibilityExecutionAndClosure` | 14 | `explicit_policy_and_node_domain_independence`<br>`missing_compiled_zero_local_empty_and_raw_zero_rejection`<br>`single_key_lookup_before_f_no_write`<br>`local_hint_history_and_pref_reset`<br>`global_actual_phase_history_ignores_pref`<br>`fallback_delta_signed_wrap_and_den_zero`<br>`f32_ratio_linear_and_mode0`<br>`hermite_right_slot_and_bezier_horner`<br>`source_finite_and_derived_ieee_boolean_only`<br>`three_pose_births_hidden_tail_and_no_draw_gate`<br>`binding_before_side_effects_cow_abort_and_prototype`<br>`native_clone_zero_hints_warm_and_no_pose_freeze`<br>`logical_publication_snapshot_and_legacy_digest_boundaries`<br>`actual_layout_quotes_and_linear_work` |
| `TestR16RibbonNativeTrackPublicationStateGLBSAndKRTX` | 0 | 整主无直接子 |
| `TestR16RibbonControllerIntegerSequencePauseAndClone` | 0 | 整主无直接子 |
| `TestR16RibbonPublicationMutualLoopsPostorderAndTicks` | 0 | 整主无直接子 |
| `TestR16RibbonMixedPublicationSharesPoseAndInterleavedPRE2` | 0 | 整主无直接子 |
| `TestR16RibbonRuntimeCloneAbortAndWarmRoots` | 0 | 整主无直接子 |
| `TestR16RibbonSnapshotPhysicalSlotsKnownAndBorrowing` | 0 | 整主无直接子 |
| `TestR16RibbonBudgetsReserveBeforeClockAndUnionRoots` | 8 | `冻结峰值/未发布/pose0`<br>`冻结峰值/未发布/pose1`<br>`冻结峰值/未发布/pose2`<br>`冻结峰值/未发布/pose3`<br>`冻结峰值/保旧根/pose0`<br>`冻结峰值/保旧根/pose1`<br>`冻结峰值/保旧根/pose2`<br>`冻结峰值/保旧根/pose3` |
| `TestR13PRE2RetiredLifetimeAndWarmCandidateIsolation` | 0 | 整主无直接子 |
| `TestR13PRE2BudgetsPrecedeCRTAndWholeCandidateCopies` | 0 | 整主无直接子 |
| `TestR13PRE2AuxGlobalAcrossDocumentsAndSnapshotsAreReadOnly` | 0 | 整主无直接子 |

#### mdx-pre2-r41：1主／4直接子

只执行下列具名直接子；不扩大到未选子。

| 主入口 | 直接子数 | 精确直接子／terminal名称 |
|---|---:|---|
| `TestR41GamePRE2VisibilityExecutionAndClosure` | 4 | `single_key_written_every_pose_plain_and_opaque`<br>`binding_before_side_effects_candidate_abort_and_prototype`<br>`cold_clone_warm_recovery_and_hidden_cursor_identity`<br>`logical_source_snapshot_and_legacy_digest_boundaries` |

### ./internal/render：8主／18直接子

#### render-full：6主／12直接子

整主执行；不扩大到未选子。

| 主入口 | 直接子数 | 精确直接子／terminal名称 |
|---|---:|---|
| `TestR42GameRIBBVisibilityConsumersAndIdentity` | 6 | `visibility_domain_source_and_physical_sharing`<br>`three_pose_word_indices_and_runs`<br>`hidden_tail_and_empty_row_directory`<br>`snapshot_domain_and_atomic_rejection`<br>`ordinary_derived_and_mixed_publication`<br>`warm_old_flight_and_packet_receipt` |
| `TestR16RibbonPureMixedSourcesAndStaticLayerBindings` | 4 | `{false_false}`<br>`{true_false}`<br>`{false_true}`<br>`{true_true}` |
| `TestR16RibbonFrameBundleIdentityAndAtomicity` | 0 | 整主无直接子 |
| `TestR16RibbonFlightsCompletionAndWarmRecovery` | 0 | 整主无直接子 |
| `TestR16RibbonCommonQueueAcceptanceAndSourceOrdinals` | 0 | 整主无直接子 |
| `TestR16RibbonBudgetAndGPUPrepareFailure` | 2 | `完整候选限额加0`<br>`完整候选限额加1` |

#### render-partial-r41：1主／4直接子

只执行下列具名直接子；不扩大到未选子。

| 主入口 | 直接子数 | 精确直接子／terminal名称 |
|---|---:|---|
| `TestR41GamePRE2VisibilityConsumersAndIdentity` | 4 | `visibility_domain_source_and_physical_sharing`<br>`snapshot_domain_and_atomic_rejection`<br>`ordinary_derived_and_offscreen_directory`<br>`warm_old_flight_and_packet_receipt` |

#### render-partial-r37：1主／2直接子

只执行下列具名直接子；不扩大到未选子。

| 主入口 | 直接子数 | 精确直接子／terminal名称 |
|---|---:|---|
| `TestR37GameNodeArithmeticConsumersAndIEEE` | 2 | `derived_and_mixed_node_domain_binding`<br>`ribbon_ieee_ring_geometry_and_queue` |

### ./internal/sceneimport：8主／20直接子

#### scene-full：8主／20直接子

整主执行；不扩大到未选子。

| 主入口 | 直接子数 | 精确直接子／terminal名称 |
|---|---:|---|
| `TestR42SceneGameRIBBVisibilityViews` | 2 | `formal_views_canonical_cache_and_physical_sharing`<br>`warm_recovery_and_source_binding` |
| `TestR16SceneImportRibbonPureMixedAndSpecializedSources` | 6 | `无Bone原源MATS2未支持-false`<br>`无Bone原源MATS2未支持-true`<br>`{false_false}`<br>`{true_false}`<br>`{false_true}`<br>`{true_true}` |
| `TestR16SceneImportRibbonLayersReplacementMipsAndSourceIdentity` | 0 | 整主无直接子 |
| `TestR37SceneGameNodeDomainAndPhysicalIdentity` | 4 | `formal_game_classic_fx_and_shore`<br>`pure_fx_bidirectional_cache_views`<br>`logical_domain_and_shared_physical_identity`<br>`fresh_recovery_budget_and_rejected_source` |
| `TestR38SceneGameNodeRotationIdentity` | 2 | `formal_sources_and_v2_cache_views`<br>`old_semantic_keys_and_fresh_recovery` |
| `TestR39SceneGameGEOSSortKeyIdentity` | 2 | `formal_sources_material_v2_cache_and_ieee_center`<br>`current_semantics_warm_rebind_and_pure_fx_views` |
| `TestR40SceneGameTXANResourceIdentity` | 2 | `formal_m3_sources_canonical_cache_and_pure_fx`<br>`current_semantics_warm_rebind_and_rejected_sources` |
| `TestR41SceneGamePRE2VisibilityViews` | 2 | `formal_views_and_physical_sharing`<br>`warm_recovery_and_source_binding` |

### ./internal/app：7主／23直接子

#### app-full：7主／23直接子

整主执行；不扩大到未选子。

| 主入口 | 直接子数 | 精确直接子／terminal名称 |
|---|---:|---|
| `TestR42HostGameRIBBVisibilityLifecycle` | 2 | `ordinary_derived_pref_and_author_history`<br>`candidate_abort_warm_and_new_doc_cold` |
| `TestR16ControllerRibbonPostorderTickAndMixedPublication` | 5 | `无Bone原源MATS0未支持-false`<br>`无Bone原源MATS0未支持-true`<br>`mixed-false`<br>`mixed-true`<br>`无SEQS仍沿真实factory` |
| `TestR33GameShoreStandSelectionAndRecovery` | 6 | `formal_game_selection_reaches_classic_sample`<br>`ordinary_default_sequence_does_not_draw`<br>`native_rejected_slot_does_not_select_stand`<br>`effect_clone_and_runtime_keys_keep_order`<br>`failed_transaction_preserves_random_and_old_bundle`<br>`warm_recovery_and_local_rebuild_lifecycle` |
| `TestR37HostGameNodePublicationAndRecovery` | 4 | `ordinary_pre2_and_mixed_real_publish`<br>`derived_time_and_minus_one_sequence`<br>`candidate_abort_pending_and_physical_rng`<br>`author_warm_cold_and_save_boundary` |
| `TestR38HostGameNodeRotationLifecycle` | 2 | `ordinary_pre2_and_mixed_real_rotation_publish`<br>`author_warm_cold_and_save_boundary` |
| `TestR40HostGameTXANLifecycle` | 2 | `ordinary_and_derived_publication_author_history`<br>`same_doc_reframe_and_new_doc_cold` |
| `TestR41HostGamePRE2VisibilityLifecycle` | 2 | `ordinary_derived_publish_f_and_author_history`<br>`warm_pending_abort_and_new_doc_cold` |

只选表中部分的旧主不运行未选子。旧R40 render pub partial已由根裁去，不引入CPU-r1／包级分派；旧R40_CPU_ORACLE_PATH继续r0、旧R41 CPU-r0冻结依赖保持。R41历史短集CPU10.1272651s／race29.7158065s可作成本比较，非本轮预测PASS；沿原runner最小改选择／来源门，不另造结果聚合框架或app-only runner。

## 10. 唯一GPU合同

`TestR42GameRIBBVisibilityGPU`一主0子，512×512单scene／单copy，180s。2物理raw H/N、3可信逻辑view HG/HL/N，隔离Node0和RIBB域，三真实pose tick0/250/500、WorldX0/32/64。q24=3完整kind3 row、q20=0，原shortsort完整结果N/HG/HL；2Ribbon＋4ground共6runs，0GEOS modelStorage。40vertices／12indices／64B push保持；三9×9确定patch共243点，tol0。

独立算真实WORD／strip三角及部分退化项，不以IndexCount或只两pose冒有限面积。旧尾与隐藏停出生不停止既有draw、空行／buffer／flight／receipt按B封设计验证；不增shader／SPV／readback面。[B完整设计](../tmp/r42-game-ribb-visibility-20261029/b/design-r0.json)负责确切像素／相机／顶点和run期望。GPU输入／gold先独立冻结，不从got回填，不冒原Game设备像素。

## 11. HTTP、保存与同EXE冷开

复用R41真实最终Python-r1、原四PS与R28→R26→R16 parent／容器／启动／审计框架；A独立KRVS算式与expected仅作本轮最小新增，不另建聚合／资源框架。后续helper/version与每文件实际bytes/ticks/mtimeNS强门完整保，不能复制旧ticks或用新文件冒旧来源。

26成员＝24正文＋2内部，保18原正文／6added、8作者与512B前缀，不新增member或作者。plain0全2092B不动；mixed0为2312→2360B、RIBB record200→248（原KRCO48B全保），Ready为2416→2464B、record152→200；各仅追加48B KRVS和对应inclusive长度。KRVS两键0/1000、interp2/global−1：A(value/in/out)=0/0/0，B=0/1/0，全LE；不改原171B PRE2物理体、R41 KP2V、ObjectID／Parent／PIVT、其它五RIBB属性、MTLS0两层／GEOS mat1可见Layer2隐藏3、TXAN／TGA。

候选policy `r42-game-ribb-visibility-height-metadata-bytes-r0`，地图`r42-game-ribb-visibility-http.w3x`，新槽`bin/0.17.21/acceptance/r42-http-input-r0/`。A独立预推全部raw/sourceBytes／26成员保存期望；原oracle/raw保护不覆盖。三个brush StrokeID仍`r40-shore-plateau`，仅外层CommandID等轮标可更新。公开Speed0拒绝，沿0.01正速在Frame500后真实小正delta再pause，旧实测Frame504不当新expected。

同轮跨Doc完整32字段：R005无差；R006与R008只允许Asset／ModelSourceKey。Asset是真实render.AssetKey，map来源L含Doc SourcePath/BaseSHA，实际PRE2／RIBB map texture Binding.SourceKey亦写canonical；R008虽无RIBB仍有R41 PRE2纹理依赖。其余30字段严格、每Doc Profile↔playback Handle／Asset／Source必须匹配，不因跨轮raw变化扩大例外。

主流程完成四态289×7／UndoRedo／M／Scope／P1真实000（其它111）／4096WPM／同Doc暖恢复／完整新帧；Save1后独立26成员audit，逻辑Written与ByteChanged分别只W3E＋WPM，DOO、模型、TGA及未写正文保新输入。StrictStop后同一新EXE新PID／creation/session／新Doc冷开只核最终redone／P1／资源身份／实际新帧与Save0，再第二1280×780PNG／StrictStop；冷流程不冒作者四态复演，两图由根查看。

HTTP原静止Ribbon可退化，IndexCount不证明该对象像素可见；它承资源／作者／derived／实际新帧／保存恢复，精确KRVS及三pose有限面积由CPU／GPU承证。不新增逐对象visibility、matrix、WORD、hint或排序读面，不从State Ready或旧图推新帧，不为取图改物理运动。

## 12. 施工、来源与未证边界

按AGENTS第4类，正式文档审定→另授整批实现→先保存计划与完整实现第一检查点→根集中types／CPU／race／GPU／真实产品／HTTP／audit／Stop。owner仅在具名环境内格式／语法自检，不自行功能；错误收齐按源／输入／夹具／环境分类，同因两次先停原样复跑。

新epoch与构建来源分别绑定真实上一来源：R41实际产品a87effb4d31d52af8d50be88cef675db0932383d，GPU／侧车9cfa032ce3bf5304bbab9fe4d9f77cf010a42cce；bb4825646fca312c20a5ebf84cd35577335ff267是接续文档基线，不能冒前版构建。新oracle、tools与build输入必须具名冻结真实metadata；后续维护SHA不回填实际来源。

临时单轮上限128MiB，tools／日志／cache只tmp，EXE／test.work／test.exe／独立raw／PNG／Save副本只bin/0.17.21既定新槽；实际工具按发现路径、TEST_TELEMETRY_DIR与实际go env telemetry-off前后核，设置同名变量本身不算证明。来源守卫按真实生产／测试／工具依赖分开，218旧保护及R37拒清理26不重试。

本页形成只消费已有原文与当前源码，没有新raw/gold／产品验证。完整War3 1.27渲染一致仍active，KKWE未启动；M18尚未交不重问不共同前置。原机FP／配对像素、其它五RIBB／七PRE2属性和天气Game创建输入各保未证域，不把本限定闭包当完整目标完成。
