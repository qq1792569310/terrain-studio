# R44：Game RIBB KRTX与单位矩形UV完整施工合同

本页按六页正式文档授权形成；实施与验收状态只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。目标版本为0.17.23；计划与完整实现应在同一第一检查点保存，集中功能验证在其后另行执行，不单存本页冒实现。来源为[三owner设计接收](../tmp/r44-game-ribb-krtx-20261029/root/design-intake-closeout-r0.json)、[根消费者边界](../tmp/r44-game-ribb-krtx-20261029/root/consumer-boundary-decision-r0.json)及[A](../tmp/r44-game-ribb-krtx-20261029/a/design-audit-r0.json)、[B](../tmp/r44-game-ribb-krtx-20261029/b/design-audit-r0.json)、[C](../tmp/r44-game-ribb-krtx-20261029/c/design-audit-r0.json)只读事实。R43实际产品与成功功能仍取7573c7232dc0dfa4f061cd9b3f4fd6b3cef5ca43；维护基线ba6ba2611c0c7cb00a5f179660d414e9534cbcff不替换该来源。

## 1. 证据与限定行为

本轮闭合原KRTX caller→DWORD槽→现V3 unitRect UV→完整Ribbon条带→实际上传、队列与draw，并沿正式ordinary、pureFX、mixed及真实岸浪派生、作者／历史／暖恢复／保存冷开验证。它不扩大KRVS或三scalar域。KRTX是DWORD32整数轨；几何索引仍是原WORD16，两者不得混用。

已交原文表明：775990／786320／780AF0的KRTX编译强制effective interpolation0，原键值按DWORD保留；77F970仅在77D290报告write时调用19C500。raw0／1的8B键是直接native wire见证。当前公共reader对raw2／3的16B typed布局保持，其KRTX也按本域effective0执行，但这仅证明类型层，不证明原机raw2／3整数reader已经接纳；不新增拒绝或Legacy fallback，不修改共享classicTrack、Info、物理Key或ABI。

13E9A0传19B0E0的0x6F95D430矩形16B裸值未见。已交19B0E0／19ADE0完整反编译与19C520 age SSE足以限定算式顺序，本轮只在既有V3 unitRect合同内实现，不称该矩形等于原Game常数或全DWORD像素等价。两个精确待证和[有界既有交付检索](../tmp/r44-game-ribb-krtx-20261029/root/existing-evidence-search-r0.json)见[R17入账](R17-EXISTING-EVIDENCE-INTAKE.md)与[请求](NATIVE-EVIDENCE-REQUEST-R17.md)最新附记；不重复索整RIBB，不作为其它完整模块的共同阻断。普通type0／3 M18已足以设计，持久hint实现及非单调历史验收留后继，不再索用户。

## 2. 独立执行域与真实caller

A定义`RIBBTextureSlotDomain uint8`、`RIBBTextureSlotLegacy=0`／`RIBBTextureSlotGame=1`，统一字段`RibbonTextureSlotDomain`只在ModelAsset、ModelPoseInput、ModelPublicationInfo、RibbonModelSnapshot及现RibbonState私有domain／bound。无PRE2 token／EmitterSnapshot字段、GEOS ScalarState、新State／clock／DTO。CompileRibbonGame只源准入；正式producer和真实Publish显式选择，低层默认0不自动Game。

首次真实Publish在任何binding／calls／COW／hint／hook／Tick前共同核原身份、预算、相机以及Node／PRE2 Visibility／Ribbon Visibility／Scalar／TextureSlot五域，全部通过才统一绑定。constructor、prototype、no-pose Freeze不预绑；首次Legacy也绑0，已绑定后换域拒绝。CloneNative依原reset保绑定、F0、六hint0；warm保历史；Abort／Freeze与旧flight持有的不可变根门完整。

| KRTX条件 | Game写入合同 |
|---|---|
| nil／compiledCount0 | no-write，保静态或前值 |
| 局部空窗 | F0写DWORD0；F1无写 |
| 单键 | 先lookup更新hint，再按原F门决定copy原DWORD；不改成KP2V单键每pose复制 |
| 多键 | 复用已验Game pair、真实global槽与local F0 reset／原序hint，取left原DWORD32；effective0不走float叶或alpha转换 |
| pose=false／仅重封 | 不触发setter、UV重算或新quote；保冻结结果 |

KRTX no-write仅表示本次setter不调用；只要是真实pose，原step仍更新旧尾UV／年龄，并照真实pose报价，E1K0仍256，不能把no-write当no-pose。

KRTX不加slot clamp、浮点finite或UV幅度拒绝。高DWORD按uint bits执行；Rows／Cols／life的现有默认、RS alpha实际write异常、Node0窄height守卫和Node1 IEEE原合同不扩。

## 3. Game unitRect UV次序

记F为每一步float32。现V3 unitRect的精确式为：

`uStep=F(1/F(Rows))`，`vStep=F(1/F(Columns))`，`invLife=F(1/life)`；整数`q=slot/Columns`、`rem=slot%Columns`；`u0=F(F(q)*uStep)`，`u1=F(u0+uStep)`，`v0=F(F(rem)*vStep)`，`v=F(F(F(age*vStep)*invLife)+v0)`。原一对顶点U分别为u0／u1，V均为v，不交换Rows／Columns。

在现有循环内显式分域，Legacy旧分支保持。Game把Rows／Cols先落F32再求倒数，把uint q／rem先落F32后参加乘加；age先乘vStep、再乘invLife、最后加vStart，每一步F32。不新增rectangle API、ring字段／数组或第二遍循环，不修改索引、strip生命周期或其它属性。

no-pose不预绑意味着首Game pose不能误复用newRing中Legacy double倒数。Game叶按当前rows／cols／life取上述系数；warm／reframe只消费冻结结果，不重算UV或推进逻辑pose。20B是mdx.RibbonVertex的纯核／快照元素；GPU仍沿ribbonGeometry扩为既有rendering.Vertex，并按真实unsafe.Sizeof核上传成本，不能把20B写成GPU stride。

## 4. 逻辑身份、物理共享与摘要

B提供`GameRIBBTextureSlotSourceKey(base LogicalSourceKey)`：

`RT1(B)=SHA256(UTF8("game-ribb-texture-slot-source-v1") ∥ 00 ∥ 01 ∥ B32)`。

prefix含NUL和byte1共34B；只实际Game+RIBB最外一次，位于RS／RV／PV／N／S／M之外，不按track presence／frame／value变key。完整GEOS mixed为RT1(RS1(RV1(PV1(N2(S1(M3(L)))))))；pureFX为RT1(RS1(RV1(PV1(N2(L)))))；无PRE2去PV，无RIBB不包RT／RS／RV。

同raw且仅RT轴变化时物理typed Key／FullKey、RuntimeSourceKey、SharedKey、canonical AssetKey、cache／prototype／CompilerABI／ParseABI保持。pureFX双登记顺序仍canonical0加值view1；GEOS原M／S／N域差异与不同raw自然摘要更新不能冒全部Game／Legacy键相等。retainModelSourceOrder、sameEffectCatalog、可信asset／publication／snapshot所有model及source域门显式核新轴；具名known-base alias只前向组合，不反演hash、递归剥壳或凭同physical放通未知RT1。

含末NUL20B marker为`ribb-texture-slot/1\x00`。只Game1增加下列字节，Legacy0旁路全部新增段，不额外写0：

| 既有writer | 新段位置与序列 | 增量 |
|---|---|---:|
| RibbonState hash | RS后／DocID前，raw20＋u8 domain＋u8 bound | 22B |
| Publication VisualKey | RS后／VisualSequence前，raw20＋LE64 domain | 28B |
| catalog，实际model_recovery.go | RS后，raw20＋LE64 domain | 28B |
| Ribbon draw hash | RS T段后，T(tag20)＋LE32 domain；T=LE64长度＋正文 | 32B |

outerDigest自然含VisualKey。ring六hint的LE64字流、clock、PRE2摘要不加新段，不造第三公开digest，不复制私有hint到publication。

## 5. 布局、报价与峰值

`(*RibbonDefinition).QuoteTextureSlotWork(domain) (uint64,error)`：Legacy0；Game checked `128*(1+E)+8*K`。E为实际emitter数，K为逐emitter slot3 compiledCount之和，不数raw keys、不去重；E1K0／1／2分别256／264／272。

每真实pose只在planRibbonFrame.add原RV／RS quote之后加同c.work一次，保PRE2、GEOS scalarWork、QuoteUpdate、旧根／full snapshot／held峰值成本。合守2^24 preflight在beginEffects之前；构造、false-pose、重封不加伪采样工作，无新bank或持久报价表。

| 类型 | 待actual验证的RT布局 |
|---|---|
| ModelPoseInput | 尾RT108，size108→112；World4／Camera68保持 |
| RibbonState | domain284／bound285，预计size288 |
| ModelPublicationInfo／Publication | RT166／Sequence168，预计368／552 |
| RibbonModelSnapshot | RT157，预计160；原EmitterFirst68不动 |
| ring | 预计280，六cache／LE64原样 |
| ModelAsset | 使用原padding，须B实际Sizeof／Offsetof核 |

这些是合同预期，不是已运行的actual结果。原八个Budget完整斜杠leaf及现unsafe布局子须覆盖。A两旧测试仅私有显式Legacy实参与Pose108→112机械适配；C七旧scene共12个独立source期望仅外包RT1，原RS helper不改义；两旧app无KRTX母本独立先验Quote256再精确加入work等式。旧gold／oracle不覆盖、不从got回填；若旧非dyadic UV断言确受数学影响，先交独立参考由根定，不放宽旧数值门。

## 6. 宿主、冷010与作者失败

正式ordinary／pureFX／mixed／真实三族derived沿既有完整路径。可信producer在RS后包RT，Publish携实际域；source retain/catalog恢复加同域门。构造ID／Generation／CRT／RNG和时钟、ordinary原preF、派生water本地／逐GLBS时间均不变。

冷010仍真实构造注册，不提前bind或延后构造。Ribbon仅依成功候选不变量省非nil publication且!PosePublished的pristine derived；nil仍原门失败。PRE2同时保effect_frame与scalar_runtime两个真实SnapshotForRender冻结点，默认完整Snapshot及条件72+8N摘要保持。ordinary、已发旧尾／live／retired／半失败资格保全；010→111同ID首次F0，不删renderer全model域门。

同Doc暖恢复重绑同完整来源与不可变根，保hint／clock／controller／FIFO／旧尾；newDoc冷开从资源重建。pending／reframe不重新推进pose／Advance／PrepareScalar／Stand／KRTX，renderer必要无状态几何Sample／按Eye重排仍可做。实际View唯一来自已接纳status.View，保R41相机交错修复，不回退desired相机。

候选失败只承诺当前Abort／旧state／bundle及身份；先行globalStep、已发生CRT或hook不冒全tick回滚。已提交作者与错误保留，旧完成帧不标新revision。合法夹具复用R36 ordinary、canonical反斜TGA经公开MPQ／Document全文回读、DOO／Profile／Scene完整正前提，以及七列CLIF、Native／Pathing／Terrain／Special／Materials／双policy／Manifest。维护按旧根bridge／planTerrainDelta、FX／clock.apply、Plan.NativeAfter／Surface／Blight完整接纳，不二次bridge、不造flags或Universe。

## 7. 精确40路径与owner

整批40=34实施／测试（A11＋B8＋C15，18产品构建＋16测试）＋本节六文档。下表即候选实施白名单；本页形成时只授六文档，整批代码／工具／raw／expected和功能依后续具名授权。新测试物理文件共5（A1、B2含GPU、C2），不把main计数当文件数。

| owner／范围 | 精确路径 | 必要变化 |
|---|---|---|
| A／产品 | `internal/war3/mdx/ribbon_texture_slot.go` | 新建：独立RIBBTextureSlotDomain Legacy0/Game1、20B tag/valid、QuoteTextureSlotWork、ribbonGameTextureSlot；只复用Game pair选点。 |
| A／产品 | `internal/war3/mdx/ribbon_track.go` | 156-192：properties加显式RT实参，只分派slot3；其余五槽及Legacy路径不改。 |
| A／产品 | `internal/war3/mdx/ribbon_ring.go` | 135-196：uv/step显式RT，Game现unitRect逐f32叶；Legacy旧uv保留，不加ring字段/缓存/遍历。 |
| A／产品 | `internal/war3/mdx/ribbon_pose.go` | 24-47,117,130：五域先全验后bind、publication carrier、properties/step传RT。 |
| A／产品 | `internal/war3/mdx/ribbon_runtime.go` | 16-34,214-253：state RT/bound与RS后、DocID前22B段；Clone/Freeze按原值复制保语义。 |
| A／产品 | `internal/war3/mdx/ribbon_types.go` | 110-117,134-168：Pose尾RT108/预期112，Info RT166、snapshot RT157；旧offset保留。 |
| A／产品 | `internal/war3/mdx/ribbon_snapshot.go` | 94-103：Model getter带RT，既有snapshot/receipt链不另造摘要。 |
| A／产品 | `internal/war3/mdx/model_publication.go` | 78-96：RS后、VisualSequence前raw20+LE64 RT，仅Game写；Legacy不加零段。 |
| A／测试 | `internal/war3/mdx/ribb_texture_slot_r44_test.go` | 新建：以下唯一新主14直接子；独立before-got oracle另授后才生成。 |
| A／测试 | `internal/war3/mdx/ribbon_native_reference_test.go` | 40的properties及55/61/73/83/90/102的step仅加Legacy0实参，原断言/expected不改。 |
| A／测试 | `internal/war3/mdx/ribb_scalars_r43_test.go` | 409仅加RT Legacy0；634的Pose108→112机械适配，637-643旧RS offset/其余layout保持。 |
| B／产品／构建 | `internal/render/types.go` | 独立RT域／RT1／身份／目录／版本，见B正式合同。 |
| B／产品／构建 | `internal/render/model_classic.go` | 独立RT域／RT1／身份／目录／版本，见B正式合同。 |
| B／产品／构建 | `internal/render/model_recovery.go` | 独立RT域／RT1／身份／目录／版本，见B正式合同。 |
| B／产品／构建 | `internal/render/ribbon_frame.go` | 独立RT域／RT1／身份／目录／版本，见B正式合同。 |
| B／测试 | `internal/render/ribb_texture_slot_r44_test.go` | 完整consumer与身份新CPU。 |
| B／测试 | `internal/render/ribb_texture_slot_r44_gpu_test.go` | 唯一162点GPU。 |
| B／产品／构建 | `scripts/build.ps1` | 独立RT域／RT1／身份／目录／版本，见B正式合同。 |
| B／产品／构建 | `build/windows/version.rc` | 独立RT域／RT1／身份／目录／版本，见B正式合同。 |
| C／产品／版本 | `internal/sceneimport/classic_resources.go` | 正式Game+RIBB及pureFX返回view携RT1；retainModelSourceOrder加RT严格同域。 |
| C／产品／版本 | `internal/app/ribbon_runtime.go` | 真实pose quote同c.work预扣一次、Publish输入从可信asset携RT域。 |
| C／产品／版本 | `internal/app/shore_runtime.go` | sameEffectCatalog加RT域；构造/IDs/RNG/物理prototype不改。 |
| C／产品／版本 | `internal/app/types.go` | 实施时Version0.17.23与B构建脚本／Windows RC一致；当前文档阶段未实施／构建。 |
| C／测试 | `internal/sceneimport/ribb_texture_slot_r44_test.go` | 各1主2直接子；未创建。 |
| C／测试 | `internal/app/ribb_texture_slot_r44_test.go` | 各1主2直接子；未创建。 |
| C／测试 | `internal/sceneimport/node_arithmetic_r37_test.go` | 3个独立source期望只最外包RT1；原RS/RV/PV/N/M/S helper不改义。 |
| C／测试 | `internal/sceneimport/node_rotation_r38_test.go` | 3个独立source期望只最外包RT1；原RS/RV/PV/N/M/S helper不改义。 |
| C／测试 | `internal/sceneimport/geos_sort_r39_test.go` | 2个独立source期望只最外包RT1；原RS/RV/PV/N/M/S helper不改义。 |
| C／测试 | `internal/sceneimport/txan_r40_test.go` | 1个独立source期望只最外包RT1；原RS/RV/PV/N/M/S helper不改义。 |
| C／测试 | `internal/sceneimport/pre2_visibility_r41_test.go` | 1个独立source期望只最外包RT1；原RS/RV/PV/N/M/S helper不改义。 |
| C／测试 | `internal/sceneimport/ribb_visibility_r42_test.go` | 1个独立source期望只最外包RT1；原RS/RV/PV/N/M/S helper不改义。 |
| C／测试 | `internal/sceneimport/ribb_scalars_r43_test.go` | 1个独立source期望只最外包RT1；原RS/RV/PV/N/M/S helper不改义。 |
| C／测试 | `internal/app/ribb_visibility_r42_test.go` | 无KRTX E1/K0，独立assert QuoteTextureSlotWork=256，再精确加入原plan.work。 |
| C／测试 | `internal/app/ribb_scalars_r43_test.go` | 同样独立assert256后加入原RV/RS/PRE2/QuoteUpdate完整work等式，旧数值gold不改。 |

正式文档仅新本页、[INTERFACES](INTERFACES.md)、[D-01](RENDER-BEHAVIOR.md)、[D-02](EDIT-SAVE-DEPENDENCIES.md)、[施工计划顶部十字段](CONSTRUCTION-PLAN.md#当前状态)、[README入口](../README.md)。R17全文41493／30120B、R43计划／报告／全部facts、AGENTS及496保护保持；本轮不重复追加R17。

## 8. 唯一执行选择与成本

精确CPU／race main、direct、terminal和group只采用根[唯一选择](../tmp/r44-game-ribb-krtx-20261029/root/selection-plan-r0.json)，不从owner局部名单推总数。四包每mode只compile一次，编译另计；所有组共享CPU180s／race600s／GPU180s执行上界，不按组重置。完整terminal与8个斜杠Budget leaf按选择表逐项比，不用regex深度冒direct数。

合同固定CPU／fresh race各38主107直接子、4包5执行组、145去重terminal；新4主24子＋旧34主83子。这些是待执行选择，不是通过结果。完整main／direct／Budget字面只以唯一JSON为准，不另建第二选择器。

| 组id | 包 | 方式 | 主／直接子 | terminal |
|---|---|---|---:|---:|
| mdx-full | `./internal/war3/mdx` | 整主 | 11／36 | 47 |
| mdx-r42 | `./internal/war3/mdx` | 具名partial | 1／5 | 6 |
| render-full | `./internal/render` | 整主 | 7／15 | 22 |
| scene-full | `./internal/sceneimport` | 整主 | 10／24 | 34 |
| app-full | `./internal/app` | 整主 | 9／27 | 36 |

新主为`TestR44GameRIBBTextureSlotExecutionAndClosure`（14直接子）、`TestR44GameRIBBTextureSlotConsumersAndIdentity`（6）、`TestR44SceneGameRIBBTextureSlotViews`（2）、`TestR44HostGameRIBBTextureSlotLifecycle`（2）。A实际受改旧测试整主、R42五个必要邻域子；B旧R43完整及R16真实WORD／材质／flight／预算；C旧scene9／22与app8／25整主保留。34旧main已由根按当前源码定位，未选子不冒执行。

R43实测CPU13.115786s／race45.8543342s只供成本比较：相关短集直接重跑优于新增聚合／结果复用框架。旧R39 HTTP-r0、R40／R41／R42 CPU各r0、R43 CPU-r1按真实consumer冻结，不错绑历史r1／当前轮或从got回填。未选子、整仓／FW、旧大GPU矩阵、正常Close／device-loss、原机FPS和配对像素均不由本集承诺。

## 9. 唯一GPU与可见证据

精确raw／相机／输入目录／完整顶点UV／采样器／管线／receipt合同固定为[B已封合同](../tmp/r44-game-ribb-krtx-20261029/b/final-contract-r0.json)的`GPU`字段，不能留到got后选择。采用B单scene／单copy、512²、1raw／2view、三真实pose／Tick0／250／500。固定Node0／PV0／RV1／RS1，仅RT1／0不同；KRTX rawmode1两8B键验证effective0。单mip4×4非均匀红蓝atlas由真实TextureRequirement绑定，不只改路径标签。

全40个快照vertices、12个geometry WORD→u32 indices、2条kind3 row×6DWORD、64B push、2Ribbon＋4ground=6runs、0modelStorage完整核；20B快照元素不冒GPU stride。Input目录与Sorted全row分别核，Prefix仅按真实目录重组排后行，不称额外pre-sort buffer。2个9×9 patch共162点，tol0，无额外背景样点；actual pipeline／sampler／附件／receipt和上传同体。精确词、相机及patch事前独立冻结，不为got改gold。

两实际draw的push均为`[0xffffffff,256,13,1,1,0,0,0]`（每次32B）；真实descriptor为`[18,1,0,actualTextureToken,0,0]`，纹理token按实际来源匹配。两完整6词row分别G=`[3,0,0x4909b400,1,0,0]`、L=`[3,0,0x4908b400,2,0,0]`，输入／Sorted均G、L，保独立快照目录。

| 控点 | 中心 | dx／dy | 期望RGBA | 点数／容差 |
|---|---|---|---|---|
| G slot1 blue | (160,96) | −4..4 | (0,0,255,255) | 81／tol0 |
| L slot0 red | (160,352) | −4..4 | (255,0,0,255) | 81／tol0 |

这只证明现V3 unitRect内DWORD→UV→非均匀纹理实际消费和有限面积，不证明95D430常数或全DWORD原Game像素；低层Speed0合法不扩大HTTP准入。

## 10. HTTP、保存审计与同EXE冷开

最小复用R43真正有效的`c/http-r0/run-r1.py`与原四PS，父工具精确R28 http-r0→R26 http-r1→R16 c-http；不全局替换r0／r1。容器／启动／审计沿旧框架，A独立KRTX算式／raw／expected只作本轮最小新增，不另造资源或聚合框架。未来所有新helper写后封真实bytes／ticks／mtimeNS，launch／stop加载前后与版本／目录／构建source／CLI／PE／PID＋creation／session强门保持，不能复制后抄旧ticks。

仅两个现RIBB源各加32B KRTX（header16＋两8B键，mode1／gid−1／frames0,1000／words1,2）；plain2092整保，mixed2504→2536／record392→424，Ready2608→2640／record344→376。原RS三×48B、KRVS／KRCO、171B PRE2／KP2V、52B物理、GEOS／BONE／Node／PIVT／SEQ／GLBS／MTLS／TXAN／TGA全保。26总／24正文／2内部、8作者、512B前缀，0新member／作者；旧三brush StrokeID仍r40-shore-plateau。

两RIBB原Material0／LAYS2：可见cyan Texture0、隐藏orange Texture1不改；R40 grid为GEOS Material1／Layer2，不拿它冒RIBB UV目标像素。独立输入先核全部4长度门和sourceBytes／profile／member／record逐字节重建，保原母本及171B相等门，确保合法输入能到目标断言，工具失败与产品失败分开。

主流程完成四态289×7、UndoRedo、M／Scope／P1、同Doc暖恢复和真正完成的新帧后Save1；独立26成员审计Written／正文ByteChanged及W3E／WPM、内部attributes分层。跨Doc32差集R005空、R006／R008只Asset／ModelSourceKey，map texture来源进入canonical给事前依据；同轮主／冷共RT1不扩allowlist，各Doc Profile／Handle／playback完整绑定严格。

同实际新EXE新PID只打开保存最终redone副本，核最终作者／P1／资源／控制与完成新帧、Save0；不复演主作者四态。两PNG根实际查看、两StrictStop，不冒GUI正常Close。HTTP仍拒Speed0，短真实正增量后pause；公共无逐对象slot／UV读面，State Ready或静止strip IndexCount不冒目标像素。精确值和有限面积由独立CPU／GPU证明，PNG非原Game gold。

## 11. 实施、验收与保护

按[AGENTS](../AGENTS.md#流程判定)先审定计划／接口，再具名授整批实现及事前独立输入；完整40件保存第一检查点后集中类型／CPU／fresh race／唯一GPU／产品与侧车／HTTP主保存审计／同EXE冷开。失败先收齐并定位来源、夹具、工具、环境或产品，修齐保存后以原短集复验；不得提前填未来PASS或SHA。

工具环境继承[根实际元信息](../tmp/r44-game-ribb-krtx-20261029/root/tool-environment-r0/summary.json)中的环境／路径／本轮task遥测off，owner执行仍须具名授权，不把个人工具路径写入长期规则。

临时上限128MiB；build／test work与EXE只放bin/0.17.23/verification本轮新槽，产品／PNG／SaveAs按同版本归档。收口只精确列本轮可删项及空work，无递归扩大清理；旧R37拒清理26件不动，旧496保护及所有引用原件保全。完整原生渲染目标继续；KKWE未启，本限定模块不冒完整目标完成。
