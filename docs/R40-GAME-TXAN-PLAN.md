# R40：Game TXAN完整算术、可信IEEE UV与真实消费者计划

2026-10-29。接续基线由根冻结为clean c1212970bc7048d837136fc0bcbebc448f33f679，候选版本0.17.19。[最终设计审定](../tmp/r40-game-txan-20261029/root/design-review-r0.json)及[正式文档授予](../tmp/r40-game-txan-20261029/root/formal-plan-grant-r0.json)批准本合同；本页按八页正式文档授权形成，整批施工与功能另依流程授予。形成时真实上版为0.17.18，实际构建／最终功能来源clean c8ac42788b4e95c8e685dde4014ba11ef87319ab，见[R39验收](ACCEPTANCE-0.17.18.md)。本轮接续基线与后续维护提交都不能冒作已构建来源。动态阶段只维护[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 1. 证据、目标与不重做项

[TXAN补核r2](../tmp/native-render-gap-audit-20261029-r1/a/txan-supplement-r2.md)、[根59篇接收](../tmp/r39-game-geos-sort-key-20261029/root/txan-next-intake-r0.json)及[根源审](../tmp/r40-game-txan-20261029/root/design-source-review-r0.json)确认当前界定的TXAN读侧数值→普通GEOS UV外部算法缺项0。研究交付身份为8dc91d666a884e13a09ad1802ec87226c81ae2d2；根只读Git查收，补核代理未运行Git，均未新采原机／PE／IDA或文件hash。

实际链必须一起闭合：finite源及真实用途→当前选点／每轨Time→三轨四mode算术→presence及既有RST→Sampler可信IEEE→Equivalent／publication proof→M3完整身份／canonical／cache→snapshot／旧packet→两份48B上传→实际启用的GEOS纹理采样；另闭普通／mixed／真正shore-derived、作者事务、暖恢复、保存审计及新PID冷开。不能只修ratio、KTAR或finite子集，也不以全帧失败、丢模型、clamp、统一NaN或改identity掩盖合法源的派生结果。

源parser、TrackKey／window／compiled记录、±(.5,.5,0)中心及R→S→T顺序已经存在。矩阵Translate／Scale／Quaternion／Multiply的既有混合f64/f32落位核不改，不据矩阵摘要重写全store精度。没有新公开域／API／Info字段／State／DTO／controller／clock、source cache或第三套digest。NodeDomain不是TXAN开关；RIBB保留TextureAnimationID不证明它须消费GEOS TXAN，不扩FX／GEOA-RGB／天气。

## 2. 精确33件候选与后续授权

33件＝15生产路径（含3个comment-only）＋10测试＋8文档。以下是整批实施候选，本页形成授权限八文档；新增私有源／测试／临时输入须依整批施工授予，代码路径不用可点击链接冒充已存在文件。

| owner | 生产路径 | 必要范围 |
|---|---|---|
| A | `internal/war3/mdx/classic_definition_types.go` | 仅材质用途中文注释，comment-only；无类型字段变化 |
| A | `internal/war3/mdx/classic_definition.go` | M3Full包旧M2 material摘要 |
| A | `internal/war3/mdx/classic_texture_arithmetic.go` | 新增私有texturePair／Vector／Rotation薄分派 |
| A | `internal/war3/mdx/classic_texture_matrix.go` | 三个count／value按Material分派，RST核不改 |
| A | `internal/war3/mdx/classic_sample.go` | Game可信TXAN结果免旧matrix finite拒绝，Legacy保原 |
| A | `internal/war3/mdx/classic_sample_key.go` | TXAN用途／pair／Equivalent／presence同步 |
| A | `internal/war3/mdx/classic_publication.go` | proof用途／维数／mode3同步，每轨时钟保原 |
| A | `internal/war3/mdx/classic_node_arithmetic.go` | 仅失效用途注释，comment-only；数学不改 |
| A | `internal/war3/mdx/classic_node_rotation.go` | 仅失效用途注释，comment-only；数学不改 |
| B | `internal/render/model_classic.go` | material逻辑source v3 |
| B | `internal/render/model_snapshot.go` | 可信Game UV幅度门分域 |
| B | `scripts/build.ps1` | 候选版本0.17.19，原来源／配置排除门保持 |
| B | `build/windows/version.rc` | Windows版本资源0.17.19 |
| C | `internal/sceneimport/classic_resources.go` | material cache suffix v3 |
| C | `internal/app/types.go` | 应用Version0.17.19 |

3个comment-only为classic_definition_types.go、classic_node_arithmetic.go、classic_node_rotation.go，仅更正中文用途说明，不夹带类型或节点数学变化；其余12生产路径分别按上述范围。B不改model_material/pages算法结构、Shader／SPV、FW或第三方，C不新加host业务逻辑。

| owner | 测试写路径 | 必要范围 |
|---|---|---|
| A | `internal/war3/mdx/classic_texture_arithmetic_r40_test.go` | 新增A完整算术／proof主 |
| A | `internal/war3/mdx/classic_material_r29_test.go` | 旧当前身份直接断言适配 |
| A | `internal/war3/mdx/classic_geos_sort_key_r39_test.go` | 历史M2／当前M3直接断言适配 |
| A | `internal/war3/mdx/classic_node_rotation_r38_test.go` | TXAN改由材质域选；节点原断言保持 |
| B | `internal/render/texture_matrix_r40_test.go` | 新增B真实consumer／identity主 |
| B | `internal/render/texture_matrix_r40_gpu_test.go` | 新增唯一GPU |
| B | `internal/render/geos_sort_r39_test.go` | 先验旧M2 oracle再验当前M3，不改原排序数据 |
| C | `internal/sceneimport/txan_r40_test.go` | 新增正式producer／资源与恢复主 |
| C | `internal/app/txan_r40_test.go` | 新增host／publication／作者与暖冷主 |
| C | `internal/sceneimport/geos_sort_r39_test.go` | 旧当前M3完整key/source/cache适配，原子名保留 |

8文档固定为本页、[接口](INTERFACES.md)、[D-01](RENDER-BEHAVIOR.md)、[D-02](EDIT-SAVE-DEPENDENCIES.md)、[施工表](CONSTRUCTION-PLAN.md)、[README](../README.md)、[R17需求](NATIVE-EVIDENCE-REQUEST-R17.md)及[R17入账](R17-EXISTING-EVIDENCE-INTAKE.md)。R17完整18117B／26805B前缀按[根副本](../tmp/r40-game-txan-20261029/root/formal-docs-before-r0.json)保持后只日期追加。旧R39计划／报告／oracle、历次失败和115件保护原件冻结；不提前增加R40已验索引行或验收报告。

## 3. 选点、四mode与既有矩阵核

F表示指定落点的float32；整数差仍依int32回绕合同。私有texturePair／textureVector／textureRotation只按实际MaterialDomain分派：Game1借现nodePair／nodeVector／nodeRotation已证纯数学，Legacy0借旧核；不会改Definition.NodeDomain或赋予publication／FX新域。100、110、111入口统一取得新TXAN，000及默认材质0保原算法。不能从四分量维数、SourceVersion、后缀、可见性或presence猜策略。

选点继续selectedPair：无compiled／空window无值，local依既有window；global按该轨道GLBS、编译首键偏移及实际相位，不能把三轨强制成一份普通global。before-first先保存delta再换left为末键，末键right保原回first，不新增排序、cursor、非单调拒绝或destination carry。有效当前SEQ的wrapped End−Start为负den补差D，不能机械换成GLBS周期；负den只补一次。Sequence=-1保原兼容period，不虚构SEQ。den0同时mode0／step／t0，其余t=F(F(int32(delta))/F(int32(den)))。

无值默认T=(0,0,0)、S=(1,1,1)、R=identity，count0不作对应中心操作。单键、mode0和den0拷A原三／四分量，不统一归一。vec3只返回3分量、写12B，不因out+0xC未写而新造W修复或上帧carry。

| 用途／mode | Game数学合同 |
|---|---|
| KTAT／KTAS mode1 | s=F(1−t)一次；right=F(B×t)、left=F(A×s)、out=F(left+right)。不改成A+(B−A)×t、f64连算或FMA。 |
| vec3 mode2 | 四基依次(2,−3,0,1)、(1,−2,1,0)、(−2,3,0,0)、(1,−1,0,0)，Horner各乘／加F。 |
| vec3 mode3 | 四基依次(−1,3,−3,1)、(3,−6,3,0)、(−3,3,0,0)、(1,0,0,0)，同逐F Horner。 |
| 两cubic槽序 | p0=F(A.Value×b0)、p1=F(A.Out×b1)、p2=F(B.In×b2)、p3=F(B.Value×b3)，F(F(F(p0+p1)+p2)+p3)。 |
| KTAR mode1 | 原signed-dot／.9 ordered分支；近分支逐F nlerp并归一，其余sqrt(abs(1−dot²))／epsilon copyA／atan2／sin／负号与unordered原序。不换acos或clamp。 |
| KTAR mode2 | tangent=Slerp(A.Out,B.In,t)，value=Slerp(A.Value,B.Value,t)，weight=F(F(1−t)×F(t×2))，再Slerp(value,tangent,weight)。 |
| KTAR mode3 | 多键空叶保caller identity；single／mode0／den0先拷A，不能被空叶覆盖。 |

R35实际先push B+4再push B+0x10，故叶arg0=B.In、arg4=B.Value；var14→var10／varC／var8依次落b0/b1/b2/b3。邻近伪名注释有反标，必须以地址／实际交接为准，不能把普通Hermite右端槽公式套回本核。

sampleTextureMatrixTimes仍identity→存在的R绕中心→存在的S绕中心→最后沿当前basis加T；presence而非值恰等默认决定是否执行。ordinary用实际ClassicTime，mixed／derived通过publicationTime分别取R/S/T真实轨道global。现SourceSHA／Format／Target、NodeDomain、同次Time／World／Camera／Scalar强门保持。

## 4. 证明、借用与完整身份

classicSampleRotation私有用途重命名为classicSampleTextureRotation，枚举值3保持；末尾新增classicSampleTextureVector。节点／RGB原用途和值不变。buildSamplePlan、用途有效范围、pair、Equivalent四维／三维比较、mode3 identity分支、publicationProof同步用途，preservePresence保持；不只换matrix函数留旧ratio证明。

同Definition指针及必需World／Camera／Opacity／Scalar BodyKey继续作充分证明。single／step核left bits，多键核实际A/B与ratio bits，各publication轨道取自己的Time；相同输入不借上轮Time，等价只借成功正文。ClassicSample.TextureMatrices借用仍到下一次Sample尝试／Reset，失败也结束旧借用；snapshot与旧packet持自有冻结正文。NaN数学gold只验分类；同attempt实际bits跨Sampler／snapshot／page及旧包不可变可逐位比，这是传输证明，不是从got生成数值gold。

H为产品既有SHA256语义；只对内存raw与协议求身份，不作磁盘文件hash取证。R=H(raw)，A=LE32(ClassicCompilerABI1)，F/T各1B：
- LFull=H(R32∥A4∥F1∥T1)，仍为Legacy0／SharedKey。
- M1Full=H(R32∥A4∥F1∥T1∥01)。
- M2Full=H(UTF8("classic-game-material-definition-v2")∥00∥01∥M1Full32)。
- M3Full=H(UTF8("classic-game-material-definition-v3")∥00∥01∥M2Full32)。
- 原classic-game-scalar-definition-v1包M3，再由原classic-game-node-arithmetic-definition-v2包S1；不能把旧N2 Full外包M3。

GameClassicMaterialSourceKey使用game-geos-material-source-v3∥00∥01∥Lsource32，直接包原含请求／替换声明的L；外层game-geos-scalar-source-v1／game-model-node-arithmetic-source-v2保持。cache为|material=game-d3d9-v3|scalar=game|node=game-arithmetic-v2。所有Game GEOS含无TXAN／全default统一M3；SourceAssetParseABI2／ClassicCompilerABI1不再升，parser／轨道compiled记录和结构无变化。

canonical已写实际Definition.Key／ABI与真实纹理；catalog／snapshot／frame自然承接。具名paired边只识别当前组合，sameModelDefinitions完整键门保留，无M2↔M3 migration／alias。pureFX Definition=nil不套M3/S1，保node0物理canonical＋N2(L)view；同raw Shared／RuntimeSource／PRE2／RIBB／prototype与构造RNG不拆。HTTP新raw本身改变SourceSHA／Shared／FX编译键是正常重建，不能把“同raw语义共享”写成跨R39/R40输入摘要相等。

## 5. 可信IEEE与真实GPU消费边界

现有限源门、真实维数／mode>1切线、布局／GLBS及实际非default引用资格不扩，不把未消费字段变成全局拒绝。仅Game实际私有TXAN生产链免classic_sample.go的生成matrix finite拒绝和model_snapshot.go的旧UV幅度门（MaxFloat32/4）；Legacy保原。旧NaN的普通大于比较可能漏过，不能把它称作已有可靠NaN guard。raw UV／coord／image/sampler／外部WORLD／Camera／完整来源／generation／lease等门保持。

普通和派生均从实际Definition私有Sampler取得同定义／proof样本，非caller任意bool授权；真实matrix bits继续写snapshot digest及每run的group×48+144B正文，tex0／tex1各48B、96B push offsets.z/w与实际绑定保持。stage0启用TXAN；stage1仍identity／descriptor关闭，上传与计算UV1不等于启用第二TXAN。

Game default CoordMAX／Sphere不解引用自己的TAID、不写stage pair，保同entry前一有效输入继承、entry reset、隐藏层不写不清、共享优化首输入和final-zero原合同。model.vert的precise UV运算、model.frag的现image sample及LOD bias0xbf004189原样；UV不成为buffer索引、descriptor选择或gl_Position，不套节点位置clip门。

[根规范裁定](../tmp/r40-game-txan-20261029/root/design-source-review-r0.json)结合B实际阅读的[Khronos纹理规范](https://raw.githubusercontent.com/KhronosGroup/Vulkan-Docs/main/chapters/textures.adoc)、[数值／一般要求](https://github.com/KhronosGroup/Vulkan-Docs/blob/main/chapters/fundamentals.adoc)、[SPIR-V精度](https://raw.githubusercontent.com/KhronosGroup/Vulkan-Docs/main/appendices/spirvenv.adoc)及[D3DCAPS9](https://learn.microsoft.com/en-us/windows/win32/api/d3d9caps/ns-d3d9caps-d3dcaps9)作有界结论：未发现当前sampler2D／ImplicitLod要求finite UV的前置VU；特殊结果未规定／undefined value不承诺RGBA或NaN payload，不据此造clip／clamp／鲁棒性框架或驱动特例。原D3D9 MaxTextureRepeat／设备cap未知，特殊或超cap像素不立原机gold。现shader／SPV／FW sampler不改。

## 6. 内存、源准入与独立期望

无新常驻字段、轨道实例State、result、借用根或缓存层；sample用途仍uint8且plan条目数／capacity不因改数学增长。classicSampleTrackUse16B、classicTRS24B、ClassicTextureMatrixSample52B是待根实核的布局断言，不冒本轮已运行Sizeof。R39已验结构布局与SourceAsset真实cap／Quote7n保原适用层级，不声称物理heap／driver峰值或零分配性能。

HTTP新增三轨／材质／纹理本来增加输入：原Quote按source长／track/key/layer计、retained visitor按真实allocation identity／cap计；不能由没有新增State推出fixture不增内存。C原ModelColdLimit256MiB、work steps1<<26及resourceFork私有准备→接纳保持；纯Classic与FX／shore冷收据／renderer预算仍分域。ordinary写作者必须真实双policy／Manifest冷安装；恢复完整接纳Native→Pathing→TerrainRuntime（真实Catalog/Surface/Materials/Schedule/Blight/CliffRules/Limits，水图带真实WaterBinding）→有则SpecialUniverse→回读accepted Surface／Blight并同步各视图，不能重犯只绑定Native的前提遗漏。

整批实现若获授，A才可在本轮tmp创建独立raw／三oracle／四Go侧车及离线generator；本页形成授权不含创建。不得导入产品求数学gold或读取got。独立wire／MDL源先核有效SEQ、BONE/PIVT、三顶点/normal/UV、非零WORD索引、GNDX/MTGC/MATS、非Sphere Coord0层和真实TXAN引用，再核四mode／global／publication／IEEE。MDL采用已验语法加TVertexAnimId与TextureAnims；不能仅有轨道而compiledCount=0就声称测到数学。

有限锚例至少包括：linear SEQ0..6/keys0,3/Frame1、A.x1/B.x−2，Game−2^-24而旧−2^-25；ratio keys0/16777218、Frame16777217，Game t=3f7ffffe而旧3f7fffff；KTAR双相同(0,0,1,1) mode1 at500，Game qz/qw=3f3504f3而旧1。cubic右槽／finite→Inf、矩阵组装溢出、finite大UV均另列独立例，不只给linear改名。raw／expected在功能前由根封真实path／bytes／ticks，失败原件和旧oracle不改。

## 7. 精确定向CPU／fresh race

固定27主75直接子／四包16执行组＝新4主22子＋旧23主53子。A9／16（新1／12）、B6／39（新1／6）、C12／20（新2／4）。GPU另1主0子，不纳CPU分母；没有整包／全仓／FW或未选旧子通过声明。

四个新主的直接子固定如下，不增加嵌套t.Run扩大矩阵：

- A `TestR40GameTXANArithmeticAndProofClosure`：`entrypoints_domains_identity_and_shared`、`source_finite_qualification_mdx_mdl`、`absence_empty_single_mode0_presence`、`local_pair_ratio_fallback_zero_signed_wrap`、`global_current_sequence_span_and_minus_one`、`vec3_linear_store_order_three_axes`、`vec3_cubic_slots_modes2_3_ieee`、`ktar_modes1_2_3_and_single_override`、`rst_center_nonunit_three_components`、`publication_per_track_globals_and_scalar_independence`、`sample_key_equivalent_proof_and_borrowed_ieee`、`layout_retained_quote_and_no_state`。
- B `TestR40GameTXANConsumersAndIdentity`：`finite_matrix_and_texture_upload`、`trusted_ieee_and_large_finite_uv`、`ordinary_derived_and_publication_proof`、`default_uv_entry_and_stage_one_reset`、`proof_snapshot_warm_and_old_flight`、`material_v3_source_and_legacy_identity`。
- C `TestR40SceneGameTXANResourceIdentity`：`formal_m3_sources_canonical_cache_and_pure_fx`、`current_semantics_warm_rebind_and_rejected_sources`。
- C `TestR40HostGameTXANLifecycle`：`ordinary_and_derived_publication_author_history`、`same_doc_reframe_and_new_doc_cold`。

实际执行分组如下，full表示完整主，partial只选列出的直接子；所有Test前缀及历史v2子名保原。

| 组／方式 | 精确主 | 直接子／范围 | 主／直接子 |
|---|---|---|---|
| A1 mdx-full／full | `TestR40GameTXANArithmeticAndProofClosure`、`TestR3ClassicTextureMatrixCenteredOrderReference`、`TestR3ClassicTextureMatrixNonUnitQuaternionReference`、`TestR3ClassicTextureMatrixType3CallerIdentityAndDefaults`、`TestR3ClassicTextureMatrixOverflowIsError` | 新A主12子＋四Legacy reference完整主各0子 | 5／12 |
| A2 mdx-partial／partial | `TestR29ClassicMaterialDomainNullUVReferences` | `legacy_and_shared_identity` | 1／1 |
| A3 mdx-partial／partial | `TestR38GameNodeRotationArithmeticAndClosure` | `mode3_identity_and_txan_isolation` | 1／1 |
| A4 mdx-partial／partial | `TestR39GameGEOSSortCenterSourceAndIdentity` | `material_v2_identity_closure` | 1／1 |
| A5 mdx-partial／partial | `TestR4ClassicKeyConsumerClosureAndTXANPresence` | `txan-presence-not-just-value` | 1／1 |
| B1 full-main／full | `TestR40GameTXANConsumersAndIdentity`、`TestR39GameGEOSSortKeyConsumersAndIdentity`、`TestR4RendererSnapshotValidationAndAtomicFailure`、`TestR4RendererSnapshotOldFramesCaptureAndRecovery` | 新B主6子＋R39完整主6子＋R4 validation完整主4子＋R4 old-frame完整主0子 | 4／16 |
| B2 r29-partial／partial | `TestR29GameDefaultUVTextureMatrixEntriesAndSnapshots` | `sphere_fmt2_default`、`sphere_fmt0_default`、`nonsphere_fmt0_default`、`default_own_reference_ignored`、`rigid20_entry_reset`、`groups20_inherit`、`transparent24_inherit`、`hidden_layer_no_write`、`hidden_layer_no_clear`、`geos_entry_reset`、`optimized_shared_first_input`、`optimized_final_zero`、`mixed_final_zero_still_actions`、`default_buffer_future_visibility`、`warm_snapshot_immutable`、`recovery_full_identity`、`joint_shared_source_domains`、`joint_presence_and_foreign_reject`、`source_geometry_domain_pairing`、`source_geometry_interleaved_declarations`、`source_geometry_nonmatches`、`source_geometry_recovery` | 1／22 |
| B3 r38-partial／partial | `TestR38GameNodeRotationConsumersAndIdentity` | `rotation_fullkey_source_alias_and_warm_rebind` | 1／1 |
| C1 scene-full／full | `TestR38SceneGameNodeRotationIdentity`、`TestR39SceneGameGEOSSortKeyIdentity`、`TestR40SceneGameTXANResourceIdentity` | `formal_sources_and_v2_cache_views`、`old_semantic_keys_and_fresh_recovery`；`formal_sources_material_v2_cache_and_ieee_center`、`current_semantics_warm_rebind_and_pure_fx_views`；`formal_m3_sources_canonical_cache_and_pure_fx`、`current_semantics_warm_rebind_and_rejected_sources` | 3／6 |
| C2 scene-r30-source／partial | `TestR30SceneImportSourceVersionConsumersAndRecovery` | `game_and_legacy_mixed_geos`、`pure_fx_bidirectional_cache`、`same_doc_recovery_and_source_drift` | 1／3 |
| C3 scene-r34-source／partial | `TestR34SceneImportScalarStrategyAndIdentity` | `legacy_keys_and_qualified_source_aliases`、`recovery_budget_and_owned_scalar_metadata` | 1／2 |
| C4 scene-r37-source／partial | `TestR37SceneGameNodeDomainAndPhysicalIdentity` | `pure_fx_bidirectional_cache_views`、`fresh_recovery_budget_and_rejected_source` | 1／2 |
| C5 app-full／full | `TestR29EffectsMaterialDomainCrossSourceAndWarmRecovery`、`TestR39HostGameGEOSSortKeyLifecycle`、`TestR40HostGameTXANLifecycle` | 0子完整主；`ordinary_derived_fullkey_and_author_lifecycle`、`same_doc_warm_and_new_doc_cold_bindings`；`ordinary_and_derived_publication_author_history`、`same_doc_reframe_and_new_doc_cold` | 3／4 |
| C6 app-r34-warm／partial | `TestR34HostScalarOwnershipAndRecovery` | `warm_rebind_pending_and_old_bundle` | 1／1 |
| C7 app-r37-pending／partial | `TestR37HostGameNodePublicationAndRecovery` | `candidate_abort_pending_and_physical_rng` | 1／1 |
| C8 app-r38-author／partial | `TestR38HostGameNodeRotationLifecycle` | `author_warm_cold_and_save_boundary` | 1／1 |

同包只编译一次；CPU全部组共享180s、fresh race同集共享600s、GPU执行180s，编译另如实记录，逐组只用总余量，禁止每组重置。full-main与各partial-main分开执行，避免层级regex笛卡尔扩大；逐组核真实JSON、退出和零skip。受影响旧身份测试先由独立raw验历史M2/S1/N2／v2-source，再从旧M2 material推当前M3/S1/N2／v3-source，不改旧expected、原排序／CRT／几何及完整槽断言。

复用R39实际r0 runner／selection及定向分组作最小适配。成本参照[R39实测](ACCEPTANCE-0.17.18.md)：CPU24.9488267s、race167.9125488s、GPU2.8071522s；这些不是本轮预测或PASS。直接小集重跑优于新结果拼接／等价证明框架，不跑旧大GPU／FPS。Host ordinary用合法R36(true,true)，derived用R36(true,false)单SEQ0..2000、三族各一完整slot，不向旧R33传effects=true/ordinary=true的矛盾组合或删guard。

## 8. 唯一GPU与确定性分母

唯一TestR40GameTXANGPU，1主0子，512²／1scene／1copy／1PNG，9资产／9对象／9单group单primitive单层GEOS，无额外FX／水。filter2、packed/alpha255及Unshaded/Unfogged/NoDepthTest/NoDepthSet；完整prefix与sorted均[P0:0,…,P8:0]，priority0..8，q20=0/q24=9，modelRuns9＋ground4=13，storage9×192=1728B。完整九项words／归属在事前expected，不以局部两项替整表。

真实View沿Eye=(-2^-12,0,0)、look+War3Y／up+Z；Kaiju View diag(1,1,-1)，Tx=2^-12，Projection diag(1/512,-1/512,-1/2000)，w1。九patch三列x96/256/416、三行y112/256/400，半宽/高≥20像素，控点中心±4且距边界≥16；A独立投影列明像素中心，不由got挪点。RGBA8_UNORM clear(0,0,0,255)、D16 clear1与实际附件／Present／copy身份绑定；无额外背景样点分母。

GPU独立单mip2×2、linear clamp／LOD0：TL=(16,32,64,255)、TR=(144,32,64,255)、BL=(16,160,64,255)、BR=(144,160,64,255)，raw flags0→NativeSamplerFlags2，Min/Mag Linear。每patch顶点UV相同，patch内控点同值。不能把1×1-only旧helper或Nearest假纹理当见证；P2/P3真实GEOS mat1／LayerID1，按material.Layers[0].ID取同Time的真实ScalarResult，其余可Layer0。Game111、Legacy000、MaterialOnly100均经真实公开compile／Info自检，不能从Game手改NodeDomain冒Legacy；Legacy不准备Game Scalar。

| patch | 事前输入 | 判定 |
|---|---|---|
| P0 Game111 | linear锚例、KTAS单(2^20,1,1)、无KTAR、UV(.5,.5) | m9=−524287.5625，u=.4375；RGBA(64,96,64,255)，tol1 |
| P1 真Legacy000 | 与P0同源与Time | m9=−524287.53125，u=.46875；RGBA(72,96,64,255)，tol1 |
| P2 Game111／Layer1 | KTAR双q(0,0,1,1)、0/1000 at500、UV(.5,.25) | 新UV近(.75,.5)，RGBA近(144,96,64,255)，A独立冻结精确finite落位，tol1 |
| P3 真Legacy000／Layer1 | 与P2同q | 原矩阵XY列(−1,2)/(−2,−1)、translation(2,0)，UV(1,.75)；RGBA(144,160,64,255)，tol1 |
| P4 Game default | 自身TAID越界但不解引用，无malformed TXAN record | entry初始identity/default零UV取TL(16,32,64,255)，tol0 |
| P5 Game111 | KTAT Hermite0/1000 at500，x的A.Value=A.Out=B.In=Max，B.Value=−Max；其余0 | 基(.5,.125,.5,−.125)，第三项累加先得+Inf；Translate的0×Inf派生NaN。核48B类别／真实copy／draw／receipt，无RGBA |
| P6 Game111 | KTAS单(Max,1,1)、KTAT单(2,0,0)、无R | m9+Inf，其余translation finite；实际上传／sample／receipt，无RGBA |
| P7 Game111 | KTAS单(2^126,1,1)、无T/R、原u1 | u'=2^125仍finite，原bound>Max/4；实际消费，无超cap texel gold |
| P8 Game有限邻居 | 无TXAN，UV(.25,.25) | identity取第一texel TL=(16,32,64,255)，tol0 |

P0–P3各9×9、P4/P8各9×9，六个确定patch共486点、hard486；P5–P7不含像素分母，不能用任意颜色相等冒通过或保证必定出色。P5早先普通Hermite右槽符号候选已撤，以上Max/Max/Max/−Max才是最终规范；P8不是旧口述末texel。没有生成过该错误候选gold或运行它来改期望。

capture薄旁录只取CaptureSceneFrame实际frozen frame/token的两48B／push offsets／descriptor／TextureID/image/sampler／完整queue/Runs/storage；receipt／submission／flight／completion＋Present／附件／source／View／sample同体，不用较新Ready冒同sample。普通Time与pub PreviewGlobal／逐GLBS分开、实际实例101、R37 Head-only8粒子32顶点48索引、恢复先复制原View等既有输入前提保留。旧packet／flight尚在时新样本变化不得改旧bits或lease；暖恢复／原子失败在CPU验证，不追加GPU捕获。

## 9. HTTP26成员、真实作者与保存冷开

沿原R16冻结fixture和R39实际独立容器，保原18正文、512B前缀、DOO460B／8作者全字段／特殊尾、相机和编辑profile。相对R39只变三个模型并加一纹理：

| member | 事前变化 | 大小 |
|---|---|---|
| R16\plain0.mdx | 原MTLS0全保；GEOS mat1，新MTLS1/TexID2/TXAN0 | 1245→1753B |
| R16\mixed0.mdx | 同上，RIBB.MaterialID0及原FX绑定不改 | 1465→1973B |
| R34\ReadyShore\ReadyShore0.mdl | 实际MDX；同上，根KGRT两键改finite identity(0,0,0,1) | 1860→2368B |
| R40\txan-grid.tga | 新4×4 BGRA／32bpp、type2／descriptor0x28，顶向四个2×2象限：左上红、右上绿、左下蓝、右下黄，alpha全255 | 82B |
| TerrainArt\Water.slk／R34\RejectedShore\RejectedShore0.mdl | R39正文与拒绝资格原样，后者538B文本 | 不变 |

三母本均无TXAN、SEQ0..2000、TEXS2、非Sphere Coord0、UV三点(0,0)/(1,0)/(0,1)；原RIBB都MaterialID0。直接改MTLS0会连带Ribbon，所以复制完整76B为MTLS1，只改副本TextureID2／TextureAnimationID0并令GEOS MaterialID1；PRE2原TextureID／MTLS0／RIBB0／原KMTA与GEOA不改。Classic层2不等于Ribbon层数增加。

每源增TEXS268B＋MTLS76B＋TXAN chunk164B＝508B；TXAN record156B=4+KTAT48+KTAS48+KTAR56，三轨双键0/1000、mode1／global−1，T恒0、S恒1、R恒(0,0,1,1)。新raw内容总增1606B不冒MPQ／fixture未来文件大小。最终26总／24正文／2内部＝18原＋6新增正文。Ready改finite是R40新事前声明，相关Node／FX有限分类与可见目录独立预推，旧R39 badKGRT gold不能全抄；原extent Max词／父图／geometry／UV不动。原非均匀HTTP4×4与GPU2×2分开gold。

公开ScalarObservation仍只Geoset0／Layer0；真实新GEOS Layer1 Scalar／UV由直接CPU/GPU按层ID核，不加DTO或matrix／UV readout。HTTP只按现Handle／Asset／Source／Time／Scalar全Definition头／Ready／Receipt承证非default可见TXAN与真实新帧。三轨local使见证不依赖未知Stand相位；其它mode／global／publication／特殊UV由CPU/GPU闭合，不拿常色纹理或仅State接纳代替消费。

同轮主图→saved→冷图原32字段允许集固定：R005无差，R006仅Asset／ModelSourceKey，R008仅ModelSourceKey且Asset必须相等。GEOS canonical不写纹理SourceKey，而RIBB写，新增地图grid不自动扩大R008例外；跨R39/R40换raw／M3不是同轮跨Doc差异。各Doc真实Handle／Asset／Source匹配不放松，不从got增例外。

主总900s、冷总600s，每wait≤180s且仅余量；主1／Save1／独立audit1／同EXE新PID1／cold Save0／PNG2／StrictStop2。主完成pause后不同中间Frame再真seek500、公共global900，height冷/after/Undo/Redo四态289×7、4096WPM/P1、点234/251/268与48cells、后继M／Scope／History／局部派生→同Doc新Scene暖恢复→完成且Present新PNG→Save1。pub视觉Time与公开global分开，不能回填900或称所有Time相同。

独立audit-save核26全成员：logicalWritten与ByteChanged分别只有W3E／WPM，W3E=redone、WPM=P1，DOO／8作者／特殊尾／512前缀、原18＋新6资源及全部未写正文保真，内部成员按既有独立布局／元信息规则核。主StrictStop后新PID／创建FILETIME／OS与service session／新Doc开saved，重新真seek目标、完成且Present第二PNG、Save0，再StrictStop。capture前后Scalar页可包围样本，不冒DTO与PNG恰同SampleSerial；IHDR／Receipt／服务尺寸匹配，根实际看图。正常Close／device-loss不由受控Stop证明。

## 10. 工具复用、顺序与保护

整批授予后，A可复用R39 a/input-r0四Go／README及独立三oracle；B复用实际r0 runner／selection；C复用实际最终c/http-r0五工具，根沿root/run-http-r2.ps1。R28→R26→R16父driver的精确bytes/ticks及加载前后门保持；复用既有容器／启动／审计框架，独立TXAN算式、raw与expected生成器仅作本轮最小新增，不另建聚合／资源框架。

拟policy为r40-game-txan-height-metadata-bytes-r0，容器槽bin/0.17.19/acceptance/r40-http-input-r0/r40-game-txan-http.w3x。工具适配限版本／轮槽／policy、三源结构及大小、26成员、Ready新finite声明、新oracle与来源；helper编译根bin/0.17.19/verification/r40-http-helpers。复制后封真实新helper bytes/ticks，launch／stop前后固定核；不得抄旧R39 ticks或运行时以got填expected。EXE／实际实现提交／CLI／PE、PID／真实创建／镜像／系统及服务session强门保留。

根审八页后另授完整33件实现和独立输入／最小工具。全部代码／测试／三oracle／工具齐且owners停写，根源审并把计划与完整实现一起保存第一检查点，之后集中类型、CPU／fresh race、唯一GPU、产品、HTTP／audit／冷开；不先单独保存计划。若失败，收齐后按源证区分产品／输入／环境，原件保留，同因不原样重跑，不改gold或弱化guard。生产／测试工具／维护文档来源分层，后置维护不冒实际构建。

本轮tmp上限32MiB；临时源／raw／gold／日志在tmp/r40-game-txan-20261029，EXE／test.exe／build work／helper编译／PNG／Save副本归bin/0.17.19新槽。保115旧输入，源地图／外部原文只读；配置不read/stat/scan、rg每次排config.json，inventory先名字过滤再元信息，不文件hash或新原机取证。Go/gofmt须以后根实际ready的本轮task telemetry/off再授，真实go env另记，不拿环境变量充证明。

根协调／源审／集中验收／串行Git，不代写产品或维护；owners不Git／派子／换模型，不push／tag／改写历史。R37被拒清理不碰不重试，清理须另授精确目标。本页形成授权不含Go或功能执行；原机FP／FTZ／DAZ／异常／NaN payload／CRT末位、矩阵全store末位／配对像素与完整1:1、更大40B tuple历史继续按各证据层声明未证。M18尚未补交不重问、不作共同前置；本合同不授KKWE实施，完整目标进度只见唯一当前表。

## 2026-10-29首CPU失败后的夹具与实际层ID更正

原31570B完整正文前缀保持。本附记按[39来源合审](../tmp/r40-game-txan-20261029/root/cpu-failure-audit-review-r2.json)及[六文档更正授予](../tmp/r40-game-txan-20261029/root/formal-correction-grant-r2.json)纠正输入资格与验证映射；原失败、r0工具／oracle及原形成时文字保留，不由got回填数值。实施与验收只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

| 原结论或失败前提 | 更正后的合同 | 直接依据及受影响范围 |
|---|---|---|
| 将旧HTTP的76B MTLS0当单层，复制后称mat1/Layer1、Classic总2层、原Ribbon单层 | 三旧raw均LAYS2，每层28B，无KMTA/KMTF。原层0为alpha1，层1为alpha0；完整复制后MTLS0仍全字节保持，MTLS1占全局Layer2/3，Classic总4层。Layer2可见，Texture2/TXAN0/Coord0；Layer3保Texture1/TAID-1/alpha0隐藏。RIBB仍消费MTLS0原2层。 | [根原wire逐层审计](../tmp/r40-game-txan-20261029/root/http-original-wire-review-r2.json)及[C独立解码](../tmp/r40-game-txan-20261029/c/cpu-failure-review-r2.json)。HTTP资格必须精确核两层及其完整字段，不删隐藏层或改MTLS0迎合错误前提；三源+508至1753/1973/2368、新TGA82B与全部raw保持。 |
| 从R39 mixed0派生的publication输入被当作含PRE2的单Layer1源 | mixed0实际GEOS+RIBB，无PRE2；Ready才含PRE2+RIBB。新版元数据名为publication_layer2，HasPRE2=false／HasRibbon=true，mat1明确层2/3及visibility255/0；真实发布使用RibbonModel的Publish/Freeze，按实际Layer2解析Scalar及矩阵。 | [A发布来源归因](../tmp/r40-game-txan-20261029/a/cpu-failure-review-r2.json)。不修改要求PRE2的旧helper、不伪填publication、不为过夹具向raw添加PRE2；底层数学bits／实际Time／完整来源和旧RIBB声明不改。 |
| 新default继承子把rigid20的两个entry当作一个共享entry | 只改新测试选择既有R29TestDefaultUVSource(5)：先核q20=0、q24=1、word0=0，即单个24B kind0 whole entry，再核其writer/default两run继承同矩阵及stage1 identity／关闭。slot0/3的两20B entry仍各自reset，结果identity是既有正确语义。 | [B实际entry归因](../tmp/r40-game-txan-20261029/b/cpu-failure-review-r2.json)。旧rigid20／groups20／transparent24子、产品reset／compare／CRT保持；P4自身无效TAID99不解引用合同和GPU r0不改。 |
| 把上述HTTP层号推为所有独立CPU/GPU输入都须改Layer2 | 按每份真实raw分配的层ID消费；C R36/scene和GPU P2/P3独立minimal的合法Layer1保持。只修复用HTTP两层raw的pub资格，不能全局替换Layer1。 | 同次根合审与原wire；C已通过新旧测试不动，GPU仍原9资产／13runs／1728B／486确定点，三个特殊patch仍无RGBA分母。 |

首层filter在plain/Ready为2、mixed为0，三源shading1；隐藏次层均filter2/shading1/Texture1/TAID-1/Coord0。新副本只在相对字节32及36..39变化，即首层TextureID0→2、TAID-1→0，保静态alpha1与第二层0；原GEOS三点UV仍(0,0)/(1,0)/(0,1)。因此新非均匀纹理的可见资格落在Layer2，不需改变raw或颜色。Ready有限根、骨槽／父链及FX chunk保持；整体raw变更后的编译摘要自然重建，不把跨R39/R40不同raw的FX key说成相等。该源资格不冒已取得HTTP图像。

公共ScalarObservation仍只Geoset0／Layer0，不新增DTO／matrix readout，也不冒其已经读到Layer2。HTTP实际图像与新帧须由完成且Present的capture承证；真实目标层数值按直接CPU/GPU的实际层ID核。保存仍26总／24正文／2内部、8作者及原18正文保护，32字段跨Doc允许集仍R005无差、R006仅Asset/ModelSourceKey、R008仅ModelSourceKey且Asset相等；Save1／独立audit／新PID冷Save0、两PNG／两StrictStop不变。

后续最小修订候选固定为`a/generate-independent-r1.py`、`a/cpu-expected-r1.json`、`a/http-expected-r1.json`、`a/input-r1/`、`b/run-related-r1.ps1`、`b/selection-r1.json`及`c/http-r1/run.py`，新policy为`r40-game-txan-height-metadata-bytes-r1`。20个数学Cases和21个Consumer数值、全部HTTP raw及`a/gpu-expected-r0.json`不改；pub名称／真实层号／RIBB-only和HTTP说明只在新r1元数据更正。C现有scene/app继续读取cpu-r0数值case，集中来源门同时冻结primary与carried oracle，不绕过旧依赖。

[r0完整保护索引](../tmp/r40-game-txan-20261029/root/historical-inputs-complete-before-r2.json)接续此前不完整索引，完整29件旧工具／期望／facts保原；不是覆盖旧清单。新driver继续严格核三个原parent及实际启动／helper来源，新建物理helper若发生复制须重新封真实metadata，不能拿旧ticks放行新文件。CPU／race仍27主75直接子／四包16组与原共享预算；本附记形成授权只含六文档，不提前创建上述候选或执行修复，根审后另授。
