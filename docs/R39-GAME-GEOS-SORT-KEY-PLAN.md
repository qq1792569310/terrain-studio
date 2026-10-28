# R39／0.17.18 Game 普通 GEOS 完整数值排序键计划

日期：2026-10-29。当前阶段、版本与写入授权只见[施工顶部唯一状态表](CONSTRUCTION-PLAN.md#当前状态)。本计划依[根最终设计审定](../tmp/r39-game-geos-sort-key-20261029/root/design-review-r0.json)冻结完整候选；[正式文档授予](../tmp/r39-game-geos-sort-key-20261029/root/formal-plan-grant-r0.json)只允许八份文档，不能由本计划自行授予产品、测试、版本、工具、gold或功能执行。接续基线为 `11cc22dd0b1dd325c28fac2e788fa28d06207d4d`；既有0.17.17实际构建来源仍为clean `ed70a1c0e916142875b6a5f2ec3604736f72c943`，按[R38报告](ACCEPTANCE-0.17.17.md)保形成时范围，不以接续或维护提交替换。

## 1. 目标、来源与完整边界

本模块贯通有限源主extent→中点及可信内部IEEE→Game逐f32 WORLD→Eye差／距离→既有24B kind0／比较器／CRT→真正whole-GEOS draw、冻结packet／flight→同Doc暖恢复／保存审计／同EXE新PID冷开。只改distance末行或漏掉源中点溢出都不完整。长期目标仍先War3 1.27真实渲染一致、后KKWE真实编辑，本局部不代表完整1:1。

证据来自[普通GEOS完整审计](../tmp/native-render-gap-audit-20261029-r1/c/ordinary-geos-sort-audit-r0.md)及[事实](../tmp/native-render-gap-audit-20261029-r1/c/facts-r0.json)，研究时点由根绑定为 `6990a40d823f1b66a681050d93f180855b4806ec`。[原文接收](../tmp/r39-game-geos-sort-key-20261029/root/native-intake-r0.json)已封九件核心原文，不要求再取原PE／IDA／原机。直接原文为13B940主extent中点store、1375C0@13761A–137637普通GEOS+10C／WORLD+64／priority+120／kind0实参、1AA530完整核、137AF0数学及24B写入、1378D0与z05_bulk的COMISS→SETNB、138210的qsort／kind0实际消费者。旧R3 KKWE数学、早期“AABB中心稳定排序”文字不覆盖这条Game SSE链。

既有首raw可见层／priority、20B与24B形状、各自producer前10000、原compare20／compare24／CRT、层／primitive顺序、source／instance token、packet／lease／完成＋Present保持。Legacy原数学／资格、PRE2／RIBB各自数学与物理槽、shader／SPV、公共HTTP／MCP／作者／保存协议不扩改。共享parser只删除不实的“透明排序使用几何范围近似”警告后缀，保原触发条件；没有新增fallback。

根最终审定覆盖三个r0稿的局部旧建议：[A Quote r1](../tmp/r39-game-geos-sort-key-20261029/a/quote-review-r1.md)替代无效的liveCap<3g证明；[B夹具适配r1](../tmp/r39-game-geos-sort-key-20261029/b/fixture-adapter-r1.md)替代R37三helper直接套用；[C跨Doc事实r1](../tmp/r39-game-geos-sort-key-20261029/c/facts-r1.json)保原32字段允许集。B不改`model_snapshot.go`诊断文字或资格；该文件不在白名单。

## 2. 源中心、资格与内存

在`mdx.Geoset`尾部增加私有、无指针16B值`{center [3]float32; present bool}`，建议名`gameSortCenter`。只有parser读取的六个主min／max分量全finite才设置present和派生值；公开`SortCenter`不能伪造此资格。逐轴计算`F(F(lo+hi)*0.5)`，显式f32落值，不改成lo/2+hi/2、double连算、顶点范围或当前SEQS extent。六finite经这两步只会产生finite或±Inf，NaN只在后续WORLD可达，不造私有中心直接NaN的用例。

Legacy仍仅在原三轴中点结果全finite时赋公开中心并按原消费者处理；Game编译只按实际`MaterialDomain==ClassicMaterialGameD3D9`从私有present复制到既有`ClassicGeoset.HasSortCenter/SortCenter`，包括材质1／scalar0／node0入口。无私有资格则Has=false，仍由既有透明消费者决定拒绝；raw NaN／Inf不新增parser或compile全局reject。radius、额外SEQS extent不参加六值资格；零／反向extent、顶点／法线／UV、PIVT、外部WORLD／Eye及坏结构资格保持。

AMD64事前布局为Geoset240→256B，旧公开SortCenter offset232保持、私有值offset240；ClassicGeoset224B、ClassicDefinitionInfo184B、ClassicDefinition560B、Model728B、SourceAsset24B保持，集中CPU门再实核。无新逐GEOS堆对象／目录／GPU buffer或per-frame分配，私有值不与公开指针数组别名。

SourceAsset visitor按真实cap和Size收费；相同cap C的元素差为16C，fresh parse完整差在其它正文不变时为`256*Cnew−240*Cold−39*W`，W是原警告触发次数，39B来自删除13个中文字符。不能报16len或把两个upper之差冒actual差。Snapshot按len新建slice，元素差才为16len，并同样减警告39W；原cloner对私有纯值直接拷贝足够，不新增特判，两个snapshot与原图不得串改。

`SourceAssetParseABI`按现注释1→2，ClassicCompilerABI仍1。当前生产sceneimport／app没有SourceAssetParseABI缓存消费者，只有声明和R30固定断言；只改常量／直接断言，不建新缓存、格式或迁移。

## 3. common Quote 的保守延展

依[A Quote r1](../tmp/r39-game-geos-sort-key-20261029/a/quote-review-r1.md)，只将common Quote现parse源字节项6n→7n；ParseWorkspaceUpper／WorkspacePeakUpper各加n，tokens80及typed／retained／WorkSteps和公开结构保持。其依据限定当前Windows AMD64、含指针Geoset元素s=240或256、空slice逐条append成功的实际路径，只计逻辑所有者及本次扩容旧新backing，不计早已无引用但未GC的更早数组。

取整前目标T≤2C，考虑8B header和8192B页，`roundupsize(T*s,false)<T*s+8192`，由此统一组件上界`U_s(g)=3*s*g+s*ceil(8192/s)`。旧`U240=720g+8400`；新组件加128B固定逻辑值槽为`V256=768g+8320`。128B只覆盖具名纯值payload，不冒stack frame／spill／ABI home或逃逸布局。两上界表达式差48g−80，MDX必需段n≥128g、MDL必需语法n≥55g（不依赖Normals或Groups括号，含后续拒绝输入），故新增n可保守延展该组件；g75 oldcap74／newcap160的反例已覆盖，旧<3g理由撤回。

这只是现有common Quote合同上的R39页取整组件延展。现合计6n没有逐GEOS独立账本，本推导不是旧Quote其余解析项／MDL AST／所有失败分支的全域新证明，更不是物理Go heap／GC／allocator／driver／WorkingSet峰值。保原65536与其它分项，不为此造预扫、报价框架或全仓调查。真实SourceAsset actual和正式资源actualTyped≤现峰值仍各按原visitor／定向门承证，专用TerrainSource工作区不由此升级。

## 4. Game 语义身份与现有传播

所有tag为UTF8 ASCII，分隔为一个00字节；SourceSHA保原产品语义，以下是协议公式，不计算文件hash。

```text
LegacyFull = SHA256(SourceSHA32 ∥ LE32(1) ∥ formatByte ∥ targetByte)
M1Full = SHA256(SourceSHA32 ∥ LE32(1) ∥ formatByte ∥ targetByte ∥ 01)
M2Full = SHA256(UTF8("classic-game-material-definition-v2") ∥ 00 ∥ 01 ∥ M1Full32)
S1Full = SHA256(UTF8("classic-game-scalar-definition-v1") ∥ 00 ∥ 01 ∥ M2Full32)
N2Full = SHA256(UTF8("classic-game-node-arithmetic-definition-v2") ∥ 00 ∥ 01 ∥ S1Full32)
```

Game材质1／scalar0／node0为M2Full；Game scalar1为S1Full，正式node1为N2Full。M2包装旧M1的32B摘要，不能直接包旧39B或另取d3d9 tag。Legacy0完整键／SharedKey不变，SourceAssetParseABI2不进入ClassicABI1或Legacy键。

逻辑源M2为`SHA256(UTF8("game-geos-material-source-v2") ∥ 00 ∥ 01 ∥ Lsource32)`；现S1的`game-geos-scalar-source-v1`及N2的`game-model-node-arithmetic-source-v2`tag不变，自内向外承接。正式GEOS为N2(S1(M2(L)))，纯FX仍N2(L)。Game cache后缀为`|material=game-d3d9-v2`，后接原`|scalar=game|node=game-arithmetic-v2`；Legacy、game-only资格槽和pureFX canonical node0借槽保持。

sceneimport canonical已有Definition.Key／ABI、实际FX定义和纹理绑定；snapshot／body digest、catalog／恢复和FrameHash已有完整键与source依赖，自然传播M2，不加MetaKey／第三套digest schema。body可随同Time复用，queue每次Prepare按当前Eye重建，不把距离塞进warm正文。

paired仅保已有具名L↔M2、L／M2→S1(M2)、L／M2／S1→N2(S1(M2))严格来源边，不加M1↔M2、N1↔N2或递归剥壳。逻辑配对不等于物理`sameModelDefinitions`放行，后者仍核FullKey相等及PRE2／Ribbon。撤回的跨域物理共享bug不造额外机制／测试。RuntimeSourceKey、PRE2／Ribbon key／ABI、pureFX物理槽／prototype、构造随机和Next15不改。

## 5. WORLD、距离与真正消费

以`war3World`轴排列后的16f列主矩阵w及可信center c为输入，三基列为w[0..2]／w[4..6]／w[8..10]，平移w[12..14]；F为每步f32。Game producer用冻结Definition的MaterialDomain选核，不按node／文件名／caller bool猜策略。Legacy原float64 block和累加次序保持。

```text
px=F(F(F(F(w4*cy)+F(w0*cx))+F(w8*cz))+w12)
py=F(F(F(F(w1*cx)+F(w5*cy))+F(w9*cz))+w13)
pz=F(F(F(F(w2*cx)+F(w6*cy))+F(w10*cz))+w14)
dx=F(px-eye.x); dy=F(py-eye.y); dz=F(pz-eye.z)
D=F(F(F(dy*dy)+F(dx*dx))+F(dz*dz))
```

X首加y项＋x项，Y／Z首加x项＋y项，不能交换统一，不FMA、不借PRE2的x87 helper。Eye保现NativeCamera的f32三分量，外部WORLD／Camera门不放宽。有限源运算生成的Inf／NaN不夹值或统一payload，原Float32bits写入24B。

普通`model_sample.go`与真正`pre2_derived.go`共同调用`appendNativeRecords`；派生仍守ModelInstanceID／Generation／DrawOrdinal／source／World／publication和真实ScalarResult。首raw visibility非零层blend<2走20B，否则整GEOS走24B；隐藏／无层不生产，缺中心透明资格原门不变。24B为`{0,priorityBits,D_bits,instanceGeoToken,0,0}`，原kind0末两word未写且消费者不读，V3零值仅为规范化。

priority按signed升序；同priority ordered aD≥bD返回−1，否则＋1，含NaN unordered＋1；相等−1，无稳定次级键。原compare20、nativeCRT及共同前10000保持。nativeExecutables先q20后q24、whole-GEOS按原层／primitive嵌套，24B优化final-alpha0门不动，Runs经FW顺序freeze与Vulkan连续indexed draw，不再按材质重排。排序特殊键不等于坏顶点，不借shader裁剪它，也不丢finite几何／物理槽。

Prepare失败保旧frame／snapshot；复用body仍重算queue，新World触原miss。完整作者／Camera／environment／simulation／view epoch／terrain门、sample／submission／flight／lease／completion＋present保原，旧upload／packet不可变，不重标旧帧。fresh同Doc按M2完整目录重绑，pending／新Scene只Freeze重封新attempt，不能重Advance／Publish／PrepareScalar／Stand／抽数；新Doc冷建，不迁移旧语义。

## 6. 精确27件候选写集

共12生产＋7测试＋8文档；当前是否获产品写入只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)与具名grant。下列新源路径是拟新增代码路径，未用链接冒称已经存在。

| owner | 分类 | 准确路径与必要目的 |
|---|---|---|
| A | 生产6 | `internal/war3/mdx/mdx.go`：私有中心／准确警告；`internal/war3/mdx/classic_compile.go`：按MaterialDomain复制；`internal/war3/mdx/classic_definition.go`：M2；`internal/war3/mdx/classic_definition_types.go`：只修域中文语义；`internal/war3/mdx/source_asset.go`：ParseABI2；`internal/war3/mdx/ribbon_compile.go`：parse7n。 |
| A | 测试3 | 新`internal/war3/mdx/classic_geos_sort_key_r39_test.go`；`internal/war3/mdx/classic_material_r29_test.go`独立M2期望；`internal/war3/mdx/version_r30_test.go`固定ABI2／n*7期望。 |
| B | 生产4 | `internal/render/model_order.go`：Game同核；`internal/render/model_classic.go`：M2 source；`scripts/build.ps1`：0.17.18及实际inventory按名字排config后才取元信息；`build/windows/version.rc`：0,17,18,0及文本／EXE名。 |
| B | 测试2 | 新`internal/render/geos_sort_r39_test.go`、`internal/render/geos_sort_r39_gpu_test.go`，窄桥／capture仅test文件内。 |
| C | 生产2 | `internal/sceneimport/classic_resources.go`：cache材质v2；`internal/app/types.go`：Version0.17.18。现宿主身份／恢复逻辑无需新增产品文件。 |
| C | 测试2 | 新`internal/sceneimport/geos_sort_r39_test.go`、`internal/app/geos_sort_r39_test.go`，正式资源与作者／恢复闭包。 |
| C | 文档8 | `docs/R39-GAME-GEOS-SORT-KEY-PLAN.md`、`docs/INTERFACES.md`、`docs/RENDER-BEHAVIOR.md`、`docs/EDIT-SAVE-DEPENDENCIES.md`、`docs/CONSTRUCTION-PLAN.md`、`README.md`、`docs/NATIVE-EVIDENCE-REQUEST-R17.md`、`docs/R17-EXISTING-EVIDENCE-INTAKE.md`。 |

不改model_snapshot、model_pages、model_crt、shader／SPV、旧R37／R38测试、第三方、go.mod／go.sum或配置。不改历史报告／旧失败／gold。版本C的常量与B的build／PE／目录／EXE统一0.17.18，未经完整实现授予不提前改版本。

## 7. 固定CPU／race与分组

根冻结CPU及fresh race同一26主52直接子／4包／16执行组；新4主16子，旧22主36子。每包只编译一次，full组只选根主不加`/`；每个具名partial-main组单独精确主／子matcher，避免分层regex笛卡尔误选。每组原test2json／exit／stdout／stderr独立留存，再按同次真实顺序核覆盖；package结束事件16不等于16个unique包。零fail／skip、无DATA RACE、所有所选主与直接子实际PASS且原exit0才过门，不用一组PASS抵消另一组失败。

以下逐字采用根审定的结构数据；full表示该列主完整执行，partial只执行所列直接子。

| 包／组 | 固定主 | 子选择／本组直接子数 |
|---|---|---|
| mdx／mdx-full | `TestR39GameGEOSSortCenterSourceAndIdentity`；`TestR3ClassicDefinitionBinarySourceOwnership`；`TestR3ClassicDefinitionMDLAndLegacyReadAPI` | full／6 |
| mdx／mdx-r29-identity | `TestR29ClassicMaterialDomainNullUVReferences` | `domain_arguments`；`legacy_and_shared_identity`；`shared_pose_and_retained_layout`／3 |
| mdx／mdx-r30-source | `TestR30GameSourceVersionAdmissionAndOrderedLightQuote` | `identity_snapshot_and_layout_budget`／1 |
| mdx／mdx-r34-identity | `TestR34ClassicGameScalarExecution` | `explicit_policy_and_legacy_key`／1 |
| mdx／mdx-r38-identity | `TestR38GameNodeRotationArithmeticAndClosure` | `api_domain_identity_and_finite_source`／1 |
| render／render-full | `TestR39GameGEOSSortKeyConsumersAndIdentity`；`TestR3RendererOrderNativeProducerAndDistance`；`TestR3RendererOrderComparatorAndWholeLayerConsumer`；`TestR3RendererCRTFullFixedAlgorithm`；`TestR26RendererGEOSPrefixOrdinaryAndDerived`；`TestR26RendererGEOSAuthorVisibilityQualification`；`TestR4RendererSnapshotOldFramesCaptureAndRecovery` | full／17 |
| render／render-r29-pairs | `TestR29GameDefaultUVTextureMatrixEntriesAndSnapshots` | `joint_shared_source_domains`；`joint_presence_and_foreign_reject`；`source_geometry_domain_pairing`；`source_geometry_interleaved_declarations`；`source_geometry_nonmatches`；`source_geometry_recovery`／6 |
| render／render-r38-identity | `TestR38GameNodeRotationConsumersAndIdentity` | `rotation_fullkey_source_alias_and_warm_rebind`／1 |
| sceneimport／scene-full | `TestR38SceneGameNodeRotationIdentity`；`TestR39SceneGameGEOSSortKeyIdentity` | full／4 |
| sceneimport／scene-r30-source | `TestR30SceneImportSourceVersionConsumersAndRecovery` | `game_and_legacy_mixed_geos`；`pure_fx_bidirectional_cache`；`same_doc_recovery_and_source_drift`／3 |
| sceneimport／scene-r34-source | `TestR34SceneImportScalarStrategyAndIdentity` | `legacy_keys_and_qualified_source_aliases`；`recovery_budget_and_owned_scalar_metadata`／2 |
| sceneimport／scene-r37-source | `TestR37SceneGameNodeDomainAndPhysicalIdentity` | `pure_fx_bidirectional_cache_views`；`fresh_recovery_budget_and_rejected_source`／2 |
| app／app-full | `TestR29EffectsMaterialDomainCrossSourceAndWarmRecovery`；`TestR39HostGameGEOSSortKeyLifecycle` | full／2 |
| app／app-r34-warm | `TestR34HostScalarOwnershipAndRecovery` | `warm_rebind_pending_and_old_bundle`／1 |
| app／app-r37-pending | `TestR37HostGameNodePublicationAndRecovery` | `candidate_abort_pending_and_physical_rng`／1 |
| app／app-r38-author | `TestR38HostGameNodeRotationLifecycle` | `author_warm_cold_and_save_boundary`／1 |

包汇总：`./internal/war3/mdx`7主12子／5组；`./internal/render`9主24子／3组；`./internal/sceneimport`5主11子／4组；`./internal/app`5主5子／4组。旧未选子仍报告未运行，不能借partial主PASS称其全部子重跑。

四个新主的直接子与覆盖固定如下，内部表循环不再加t.Run扩大分母：

| 新主 | 直接子 |
|---|---|
| `TestR39GameGEOSSortCenterSourceAndIdentity` | `main_extent_raw_and_authored_center`；`finite_midpoint_overflow_and_legacy`；`raw_nonfinite_consumption_eligibility`；`mdl_and_source_asset_private_copy`；`material_v2_identity_closure`；`metadata_layout_retained_and_quote` |
| `TestR39GameGEOSSortKeyConsumersAndIdentity` | `finite_native_stores_and_legacy`；`trusted_center_ieee_and_queue_words`；`ordinary_derived_and_prefix_order`；`snapshot_camera_world_and_old_packets`；`material_v2_source_pairs_and_warm_recovery`；`native_runs_and_fx_physical_slots` |
| `TestR39SceneGameGEOSSortKeyIdentity` | `formal_sources_material_v2_cache_and_ieee_center`；`current_semantics_warm_rebind_and_pure_fx_views` |
| `TestR39HostGameGEOSSortKeyLifecycle` | `ordinary_derived_fullkey_and_author_lifecycle`；`same_doc_warm_and_new_doc_cold_bindings` |

独立raw walker事前核MDX跨度／count／主extent与序列extent，MDL同reader；expected不得用生产midpoint／WORLD／distance／Sample／nativeCRT回算。三个有限反例固定为：e=2^-23，c.x=1+e、WORLD x缩放1+e／平移−(1+2e)，Game px/D=0、Legacy px=2^-46／D=2^-92；identity c=(4096,1,1)的Game D=4b800000而Legacy4b800001；c=(4096,0,0)与Eye=(-2^-12,0,0)的先差舍入同样区分4b800000／1。另核raw Max／Max→源中心±Inf、有限center=(2^126,2^126,0)与有限WORLD中间±Inf相消→NaN；源中心本身不直接测NaN。

测试必须经正式compile→ModelAsset→Prepare→queue／nativeExecutables／实际Runs，不只孤立核；普通与真正derived都给同Definition／Time／Opacity的真实ScalarResult／publication。比较器、共同10000前缀由固定旧门承证，不复制大场景。NaN只冻类别及实际产物跨旧包位拷贝不变，不冻原机payload。

四包类型／编译另记，CPU全部组共享180s、fresh race共享600s，逐组只用余量，不能每组重置。复用R38实际`b/run-related-r0.ps1`／`selection-r0.json`适配本轮静态groups；不是旧计划中未用的r1，也不运行历史R16大GPU入口。R38旧33主107子CPU6.1000578s／race17.5651604s仅供重跑成本比较，不能预测本轮通过；直接小集重跑比新结果拼接／历史等价框架便宜。不跑全仓／FW、大旧矩阵或FPS。

## 8. 唯一GPU及夹具可达性

唯一`TestR39GameGEOSSortKeyGPU`，1主0子、512²、1scene／1imagecopy／1PNG、5个9×9 patch共405点，硬上限486，执行180s、编译另记。5资产／5对象／9GEOS，每GEOS一组／一个primitive range／一layer，全部Filter2；q20=0、q24=9、modelRuns9＋ground4=13、storage9×192=1728B，无额外FX／水q24。

真实Eye=(-2^-12,0,0)、look+Y／up+Z，View／Projection与NativeCamera同时匹配。位置烘入小finite源顶点，不通过额外WORLD平移移动对照。背景／clear RGBA(0,0,0,255)，事前证明地形／SHD不覆盖patch；不得由got补underlay、改clear alpha或增加run。

| patch | 真实输入与事前期望 | 四通道容差 |
|---|---|---|
| P0 | Game三域111；源[B蓝,A红]，c.x=457fffff，A.y/z=1/1、B.y/z=0/1.5，WORLD identity；A/B D=4b800000／1，最终[B,A]；RGBA(128,0,64,159)。 | 1 |
| P1 | 真Legacy三域000，同中心／源序，两D均4b800001，原CRT[A,B]；RGBA(64,0,128,159)。 | 1 |
| P2 | Game111，finite几何＋finite参考，N源主extent.x=Max／Max，中心Inf经WORLD生成NaN键；原[F,N]中N最后仍可见，alpha255 primary按独立源表冻结。 | 0 |
| P3 | Game111，有限center／WORLD中间溢出生成NaN，实际小顶点按WORLD逆置；原[F,N]后N红，旧double得Inf使F蓝最后。 | 0 |
| P4 | Game111，独立finite邻居，alpha255 primary按独立源表冻结，不因特殊key误剔有限本体或全scene。 | 0 |

P0／P1红纹理为(255,0,0,128)、蓝为(0,0,255,128)，raw层须真正引用两个TextureID；P2–P4纹理alpha255。材质为Blend2、Unshaded／Unfogged／NoDepthTest／NoDepthSet及必要TwoSided，packed／GEOA／layer alpha255。两次UNORM混合独立推导：第一alpha191、第二159，旧颜色余64／后色128；不是原Game像素gold。背景零容差，不由失败放宽。

完整source prefix为`[B0,A0,B1,A1,F2,N2,F3,N3,Q4]`，priority`[0,0,1,1,2,2,3,3,4]`，完整原CRT期望`[B0,A0,A1,B1,F2,N2,F3,N3,Q4]`；九项大区间pivot为F2，左右四项按原small分支。不能拿局部两项推导充全表gold，任何额外条目须功能前重冻trace／像素，不能got后挑源序。

[B适配r1](../tmp/r39-game-geos-sort-key-20261029/b/fixture-adapter-r1.md)强制P1从`CompileClassic(raw,options)`真实编译000；其它四patch用`CompileClassicGameNodeArithmetic`编译111，不从Game定义仅手改NodeDomain。CPU材质域正例可编译100验证按MaterialDomain选核，不增加GPU资产。逐源核Info／FullKey／source；每TextureID按事前目录给实际Texture／SourceKey／sampler／RGBA，不能把R37所有requirement固定到一张红纹理。

allTimes为全部普通对象提供独立显式Time；gameResults只放ScalarGame1实际NewScalarState／PrepareScalar结果，核Definition／Time／Opacity／PreF／publication。P1 result=nil且不调用scalar准备，不能从nil结果取零Time或给dummy result。派生Game也给真实同源ScalarResult，FX子例守现runtime实例101／真实publication，不复用曾误用102的台架。

两个新测试文件内作最小局部compile／frozen-input／capture桥，不改旧helper。capture只Request一次，至多64轮Prepare→Render→错误检查→PollCompletion→CaptureResult，保Present／receipt／release。旁录必须绑定实际capture对应冻结正文及同sample完整receipt身份，不能拿当前可变帧冒同SampleSerial。Receipt核原WORD／slot／texture／queue／Runs／storage与submission／flight／completion＋Present，ActualGPUExecuted=true、NativePixelGold=false；根实际看图。输出只在`bin/0.17.18/verification/<新槽>/`，PNG和receipt不是本计划预填通过。

## 9. HTTP维护、保存与冷开

沿原R16 fixture及R38独立输入：18原内容、512前缀、DOO／8作者／纹理保全，五新增仍为Water.slk、RejectedShore0.mdl文本、ReadyShore0.mdl实际MDX、plain0.mdx、mixed0.mdx；25总／23正文／2内部。相对R38只改两资源：plain0（1245B）首MTLS payload+24 Filter0→2及主extent.x lo／hi为finite Max；ReadyShore（1860B）仅同两个Max词，坏KGRT／父链／MATS／PRE2／RIBB保持。mixed0（1465B）和其余三新增正文不变。

独立walker按inclusive／subsection跨度定位唯一GEOS和主尾，核母本／六值／filter／原长度后补丁，不搜任意GEOS字串撞位；额外extent／顶点不变。Game Ready必须真实可达；HTTP不把ReadyShore既有节点NaN冒本轮排序数值证据。两ordinary保SEQ[0,2000]／keys[0,1000]、pause、先不同中间Frame再真seek500和GlobalElapsed900，scalar／node期望不因本轮重算。

主总900s、冷总600s、单wait最多180s且只用余量；固定主1／Save1／独立audit1／同EXE新PID1／cold Save0／产品PNG2／StrictStop2。主完整冷／after／Undo／Redo四态289×7、4096WPM／P1、三点[234,251,268]及48cells变化、真实后继M／Scope／History／派生→同Doc新Scene暖恢复→完成＋Present新PNG→Save1。A audit-save逐25成员核W3E／WPM唯一ByteChanged、逻辑Written独立核、DOO／8作者和所有未写正文及内部布局保护→主StrictStop。再新PID／创建FILETIME／service session打开saved新Doc，真seek同目标，cold Save0／第二PNG→StrictStop。

HTTP只按现Handle／Asset／Source／Time／Scalar冻结头／Ready／Receipt承证；不加矩阵／排序word／域readout，不称State与capture同SampleSerial或全部Time相同，数值／可见顺序由CPU／唯一GPU承证。实际IHDR／Receipt／服务尺寸相符，不能拿窗口客户区假设。StrictStop不冒正常GUI Close／device-loss。

依[C补证](../tmp/r39-game-geos-sort-key-20261029/c/facts-r1.json)，profile是原32字段，Asset确为model canonical key。跨Doc允许集保持R005无差、R006仅Asset／ModelSourceKey、R008仅ModelSourceKey；R008 Asset必须相等。R39补丁使相对R38键变化，却不造成同轮两Doc的相同raw／GEOS-only内容canonical差异；R006的地图Ribbon纹理SourceKey写入canonical才可改Asset。逐DocHandle／Asset／Source匹配保原，不从got加例外。

临时工具须获完整实施授权后才创建：A复用R38 `a/input-r0/{main.go,authors.go,archive.go,save.go,README.md}`及独立CPU／GPU／HTTP expected；B复用最终r0定向runner／selection作本轮静态groups；C复用R38五件`c/http-r0/{run.py,launch-http.ps1,stop-http.ps1,process-identity.ps1,clock-window.ps1}`。R28→R26→R16父driver保原精确来源，根wrapper复用R38 `root/run-http-r2.ps1`并核本轮实际实现、三oracle冻结门。旧文件／gold／失败不覆盖。

最小driver适配仅版本／轮槽／policy／来源门、R008 filter2而R006仍0、两资源extent和独立期望绑定，不改32字段允许集。process-identity及clock-window两个helper编译根都换`bin/0.17.18/verification/r39-http-helpers`，launch／stop根同步；真实bytes／Int64 ticks写后重绑，不复制旧mtime或hash字面。EXE来源、PID／FILETIME／OS-session／service-session严格核，token不输出，停止范围不扩大。

## 10. 执行、保护与收口

根审定正式合同后另授完整27件实现，owners在白名单完成整条链和独立raw／expected／最小工具，不交半模块。功能前由根冻结expected，不能从got回填。根独立源审并保存“计划与完整实现”检查点后，集中类型／CPU／fresh race／唯一GPU／实际生产构建／HTTP主／audit／冷开；修齐失败后按真实依赖复验并另存“修复与验收”检查点，维护提交不替实际构建来源，不预填未来SHA／PASS。

产品inventory先枚举名字排basename config.json，再取已过滤文件元信息，最小适配留B既有build脚本；不扩新扫描器或调用历史LibraryOnly hash分支。真实工具从PATH／明确配置发现，Go／gofmt显式继承根实际TEST_TELEMETRY_DIR及off，actual go env另核，当前文档阶段不运行。版本目录／EXE／PE／CLI同0.17.18，实际三SPV embed仍核，不重新生成未变SPV。

本轮tmp总32MiB；encoded raw／gold／日志／临时工具进本轮tmp，EXE／test.exe／build work／helpers／PNG／Save副本进`bin/0.17.18/`新槽。102件保护输入由根守卫，原图／外部原文只读；不配置read／stat／scan、不文件hash、不新原机／PE取证，rg每次显式排config.json。根协调／源审／集中验收／串行Git，不代写产品或维护；owners不Git、不派子换模型，不push／tag／改写历史。R37被拒清理0删除保持，不重试／绕过；清理另按精确授权，不删证据。

来源／夹具未到断言与产品失败分别收据；错误域、Time／Scalar／纹理／capture身份不符先定台架责任，不能改生产guard或gold消失败。同因两次停原样重跑，修齐后根集中相关复验，保失败原件／已接纳作者／旧flight。报告列未选全仓／FW／旧GPU矩阵、未验正常Close／device-loss、MXCSR FTZ／DAZ／异常／NaN payload／原CRT末位／原机配对像素；不将逻辑预算或局部GPU升为完整渲染结论。TXAN最小两体／天气实际创建输入／M18边界按R17既有两台账日期追加，不作本轮或整个目标共同blocked。

## 2026-10-29附记：R39限定验收、输入前提纠正与收口

前28169B正式计划完整保留。本轮按[限定验收报告](ACCEPTANCE-0.17.18.md)与[根功能汇总](../tmp/r39-game-geos-sort-key-20261029/root/functional-acceptance-r0.json)完成所列闭包：最终CPU／fresh race各26主52直接子、四包16组，24.9488267s／167.9125488s；唯一GPU405点在事前P0／P1容差1、其余0内通过，1scene／1copy、13runs／1728B。主Save1、25成员独立审计、同EXE新PID冷开Save0、两张1280×780产品PNG及两次StrictStop均通过，根已看三图；NativePixelGold=false。

首类型和输入侧车实际来源仍clean c4eaf5751dd6fe9a30b53bab83e35c6c15a1c396；首CPU23主47子过、第二CPU24主50子过的失败原件保留。修复限新输入前提：恢复view、publication与普通global分域、合法普通母本、Native／完整TerrainRuntime接纳和单Head完整槽推导；另修本轮helper固定metadata来源门。产品门、三oracle和完整断言保持，不把计数合并错误解释成超时。首修复来源0fa42b861fe6b288adc49c88325ca7b39fb65cf2，最终功能及21130752B／ticks639288253132567767的0.17.18 EXE来自clean c8ac42788b4e95c8e685dde4014ba11ef87319ab，后置维护不替换实际来源。

[精确清理](../tmp/r39-game-geos-sort-key-20261029/root/cleanup-result-r0.json)及[收口复核](../tmp/r39-game-geos-sort-key-20261029/root/closeout-input-check-r0.json)确认本轮21测试EXE／560637802B、9空go-work已清，旧102＋新13保全；R37拒清理原件与0删除边界不动。未选旧子、全仓／FW、大旧GPU、正常Close／device-loss、原机FP／NaN载荷／CRT末位与配对像素等仍按报告明确未验。

计划形成时TXAN两体待交状态由[59篇新接收](../tmp/r39-game-geos-sort-key-20261029/root/txan-next-intake-r0.json)及[补充r2](../tmp/native-render-gap-audit-20261029-r1/a/txan-supplement-r2.md)日期更正：研究8dc91d6所交两体已齐，当前界定算法外部缺项0；下一步只做内部UV IEEE／proof／身份完整设计，未实现。M18尚未补交不重问；完整目标fullGoalComplete=false，KKWE未启动。当前状态只维护[施工顶部](CONSTRUCTION-PLAN.md#当前状态)。
