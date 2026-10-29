# R43 Game RIBB 三 scalar 完整实施与验收合同

日期：2026-10-29。目标版本 **0.17.22**。本页按[八页正式文档授权](../tmp/r43-game-ribb-scalars-20261029/root/formal-plan-grant-r0.json)形成，依据[根设计审定](../tmp/r43-game-ribb-scalars-20261029/root/design-review-r0.json)、[消费者裁定](../tmp/r43-game-ribb-scalars-20261029/root/consumer-boundary-decision-r0.json)及[A](../tmp/r43-game-ribb-scalars-20261029/a/design-r0.json)／[B](../tmp/r43-game-ribb-scalars-20261029/b/design-r0.json)／[C](../tmp/r43-game-ribb-scalars-20261029/c/design-r0.json)三份已审设计。施工、修复及实测状态只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)，本页不另维护进度或预填通过。

接续维护基线为dede7fea104a14c01d9380236af9c251e67f1dc6；实际已验仍[0.17.21／R42](ACCEPTANCE-0.17.21.md)，全部产品、CPU／race／GPU、侧车及HTTP实际来源为16403cc80a6854814900b893da910de7b4ec7591。dede7fe或未来维护HEAD不替换实际构建来源。0.17.22尚未构建或执行功能。完整Goal active，KKWE未启动。

## 1. 范围与来源资格

只为真实RIBB的KRHA、KRHB、KRAL三个float1 caller接入普通Game scalar策略，覆盖源准入、调用者/F/hint、值叶、上下沿与PackedARGB消费、完整身份、候选/Clone、普通和真实派生、作者/历史/暖恢复、保存审计及新PID冷开。合法有限Hermite两键中点，A/B值1、切线0，Game裸槽得3/8而旧叶得1；组合64/32/1进入实际几何及alpha后为24/12/96，对比旧64/32/255。不是只换纯值helper。

已交774930／774A60／776010默认传**kind4**，loader char的flags&4则转kind1并把插值降至最高linear。本域1明确选择普通Game kind4；当前V3未暴露该char/profile，不从Target、SourceVersion、Node.Flags或运行F猜flags&4，不暗中clamp raw Interpolation或Legacy fallback。flags&4降级profile与kind0不在本合同。三个27B编译中转体的已交头/唯一callee特征及780570/784EA0复制报告按其证据层采用，不冒每条ABI机器码已闭；具体来源和旧文件误名见[R42后继审计](../tmp/r42-game-ribb-visibility-20261029/a/next-native-gap-audit-r0.json)。

KRVS保持[R42](R42-GAME-RIBB-VISIBILITY-PLAN.md)独立默认1壳；KRCO、KRTX、PRE2其它七属性、节点/TRS、GEOS scalar、TXAN均不扩修。原parser finite准入、静态初值、原序key、六cache0/Clone reset、六槽LE64 ring hash、ring推进/WORD/UV/后序及原CRT时机保持。普通type0/3的M18材料已足以进入限定TRS持久hint设计，V3实现与非单调历史验收未做；不再称外部未交、不再索取，也不作R43前置。无新State类型/controller/clock、资源/结果框架、GUI或公网证明读面。

## 2. 三 caller、选点与值叶

A新增`ribbon_scalar.go`，机械复用已验R42 pair主体为`ribbonGameScalarPair`；KRVS只换私有调用名，默认及布尔门不改。三scalar caller签名为`ribbonGameScalar(t,c,seqs,periods,cache)(float32,bool)`，slots1/2/5分别为Above/Below/Alpha；不是移植GEOS ScalarState或套PRE2 KP2V caller。属性顺序仍KRVS→Above→Below→KRTX→KRCO→Alpha，KRCO先前写入的alpha只在KRAL自身write时再覆盖。

| 实际选中输入 | 三scalar动作 |
|---|---|
| nil或compiledCount0 | write=false，保静态/前值，不lookup；合法无SEQS但raw非空轨也可能compiled0，不能用公开count0 wire伪造。 |
| local空窗 | F0写各自float0；F1无写。 |
| 单键 | pair先把hint改为window.First，再按F0复制/F1无写；不套KP2V单键每pose复制。 |
| 多键 | 不以F提前return，每pose选pair并四mode写入。 |

local F0从first forward、F1续valid hint；global取controller.globals的实际slot，不拿previewGlobal再取模，也不因F0重置hint。失效内部hint只沿原first/forward防越界，不增sentinel或公开冷F1兼容。delta先按uint32减后转int32保存；before-first改fallback frame而不重算delta；right越窗回first，den负仅补一次当前local SEQ跨度，global也不改用GLBS周期。den0复制左值；否则ratio=`f32(f32(delta)/f32(den))`，不x87、不clamp。

复用既有`classicGameScalarValue`：mode0复制A.Value；linear逐f32算(1-r)、B*r、(1-r)*A、两项相加。cubic每Horner乘加独立f32，项累加保原叶顺序；真实槽A.Value/A.Out/B.In/B.Value，Hermite块为h00/h10/h01/h11，Bezier块为[-1,3,-3,1]、[3,-6,3,0]、[-3,3,0,0]、[1,0,0,0]。不据旧报告冲突文字重写已验裸表；SEQ/GLBS窗、signed wrap/fallback/den0均由独立CPU承证。

## 3. 独立域、身份及既有摘要

`mdx.RIBBScalarDomain uint8`：`RIBBScalarLegacy=0`、`RIBBScalarGame=1`；字段统一`RibbonScalarDomain`，只加于ModelAsset、ModelPoseInput、ModelPublicationInfo、RibbonModelSnapshot与现state私有domain/bound。ModelNodePublication/PRE2 token/EmitterSnapshot没有RIBB scalar消费者，不添字段。CompileRibbonGame仍只源准入，低层默认0仍Legacy，可信producer与实际Publish显式1。

首次Publish先核原身份/预算/相机/root与四域enum、已有绑定冲突，全通过才共同绑定、calls/COW/hint/hook/Tick。首次Legacy也绑定0，不能以后换域。prototype、构造、no-pose Freeze不预绑；NativeClone保原F0/六cache0并继承既有绑定，warm保真实hint。合法RIBB恒full，成功pose末才置F1；不借普通节点M18材料增RIBB初始化方案。

B提供`GameRIBBScalarSourceKey`：
`RS1(B)=SHA256(UTF8("game-ribb-scalars-source-v1") || 00 || 01 || B32)`，prefix共29B。所有实际Game+RIBB统一最外一次RS1，包括无三轨/compiled0；无RIBB保持旧链。四形态为：

- GEOS+RIBB：RS1(RV1(N2(S1(M3(L)))))。
- GEOS+PRE2+RIBB：RS1(RV1(PV1(N2(S1(M3(L))))))。
- pureRIBB：RS1(RV1(N2(L)))。
- purePRE2+RIBB：RS1(RV1(PV1(N2(L))))。

下文旧轮所称最外只指其当轮内层。L是既有完整logicalSource，不是反包旧N2 Full。只切RS且其它输入/域相同时，不改同raw物理typed Key/ABI、Classic Full/Shared、RuntimeSourceKey、canonical AssetKey、纹理或prototype。pureFX缓存仅canonical0，双加载顺序从值副本构Game view1；先核Game版本/格式资格再借缓存，不把view倒写canonical，不新增suffix或M4。HTTP新raw改变SourceSHA后物理身份自然重建，不能冒跨轮原值相等。

GEOS alias保原完整Info/Shared/Runtime/实际typed键强门：同其它域时仅RS1(已知RS0.Source)==RS1.Source具名边；需PV/RV/M/S/N时只从受信未包对应壳的已知base前向重组，再最外RS1。不递归剥壳、反演hash、跨raw或把两个未知RS1内层通配。pureFX Definition=nil仍绕GEOS alias而物理共享。retainModelSourceOrder/sameEffectCatalog显式比新域，错误域不暖迁移。

digest marker为含末NUL15B的`ribb-scalars/1\x00`，与29B source prefix不同。T(x)=LE64字节数＋正文；仅Game1写新段，Legacy0不写额外0，旧字节流保持：

| writer与位置 | 新段与字宽 |
|---|---|
| `ribbon_runtime.go` state hash，原PV/RV段后、raw DocID前 | raw15＋u8域＋u8 bound，共17B。 |
| `model_publication.go` VisualKey，原PV/RV后、VisualSequence前 | raw15＋LE64域，共23B。原outer Digest自然含VisualKey，不另加段。 |
| `model_recovery.go` modelCatalogHash，原RV后 | raw15＋LE64 ModelAsset实际域，共23B。真实writer是model_recovery，不是model_classic。 |
| `ribbon_frame.go` ribbonDrawHash，w.bytes(pubDigest)及原RV T段后 | T(tag15)＋LE32可信snapshot域，共27B。 |

原字段/资产/层遍历顺序、Definition/Runtime/纹理键、顶点/index流不重排；catalog不新加count。ring六cache全部原LE64，slots1/2/5真实hint自然进ringHash；clockHash不加策略，publication不复制私有hint。Ribbon snapshot仍原Doc/stamp/有序modelDigest流；PRE2完整/条件mode digest均不改，沿原frame/packet/RibbonSampleHash/Receipt及恢复身份，无第三digest。

## 4. 实际消费者与失败边界

KRAL只在write时执行`q=f32(f32(v*255)+0.5)`。q finite且0≤q<4294967296时向零uint32再取low8；不先int32，不clamp v或byte。3/8→96，1→255，−1/512仍可得合法q/byte0，1.5→127，16777216位于uint上半区也受支持。q非finite、负或≥2^32，仅该实际write返回typed ErrRibbonUnsupported，candidate.reject/Abort；F1 no-write不转换。静态初值与旧ribbonByte/KRCO路径不改，不猜ftoui异常值或Legacy fallback，不扩source拒绝。

Above/Below经实际world与insert消费。只对**新ScalarGame＋NodeLegacy0＋flags&3==3＋world后ready＋高度非finite**，在该node ReadRibbonTick前typed拒绝。合法finite MaxFloat32 Hermite可溢出Inf，首tick dt0/IndexCount0仍会insert，故该窄门有真实触发。NodeGame1继续原nodeRibbonOffset/nodeCurveForDomain及renderer Node1 IEEE资格；hidden/readyfalse不insert时保高度与旧尾老化，不加全域finite门、ring字段、全局catch或删模型。

candidate失败只承诺该候选不接纳：before与已冻publication/snapshot/cache/ID保持，Freeze拒绝，Abort释放next。此前globalStep/作者维护、CRT或更早外部hook可已提交，不能声称整tick时钟/RNG回滚。已提交作者与错误保留，Controller沿原blockRender返回，旧图不标新revision，不用旧bundle假冒新完成。

B对全部已入Ribbon snapshot model而非仅eligible核Scalar域，并核pub/snapshot/asset同轴；未知域或Game1无RIBB先拒。原Node/PV/RV/Source/Definition/World/Camera/Doc/实例代/requested/Submit门完整。全槽20B指纯核/snapshot的mdx.RibbonVertex；GPU仍经ribbonGeometry扩为既有rendering.Vertex，上传stride及预算按其实际unsafe.Sizeof，不能写成GPU stride20。WORD零扩u32、每层32B push与24B kind3队列保原，无shader/SPV/buffer或读面新增。

## 5. 布局、报价及根成本

下表为AMD64布局设计；旧State/Publication/Pose/Snapshot/ring尺寸来自R42实际log，Info368仍属静态推导。必须在既定actual_layout直接子记录真实Sizeof/Offsetof和邻接位置后接受，不能把静态0增量冒实测，也不能借512裕量掩漏：

| 类型 | 原／拟尺寸B | 新域位置与不变邻接 |
|---|---|---|
| RibbonModelState | 288／288 | Scalar282、Bound283；原Node276/Bound277/PV278/Bound279/RV280/Bound281保持。 |
| ModelPublicationInfo／ModelPublication | 368／552，各拟不变 | Scalar165，Sequence168不移。 |
| ModelPoseInput | 108／108 | PV0/RV1/Node2后Scalar3，InstanceWorld4不移。 |
| RibbonModelSnapshot | 160／160 | 新域尾部156，EmitterFirst68不移；不得插RV67后把其推到72。 |
| ribbonRing | 280／280 | 不加字段、cursor数组或哨兵。 |

现unsafe.Sizeof计账自动覆盖实际字段，仍须完整峰值/旧根并集。新建公式保retained=S+8E+4G+512+Σ(R+capacity*(2V+4+8))，frozen=P+128N+4G+1024，workspace=128N+(16+6E)*128+4096，runtime=retained+workspace，additional=runtime+frozen+workspace，work=4*pointCapacity+8N+1024；S288/R280/V20/P552。E1/N1/G0/cap10的静态例为1608/1704/7040/8648/17392/1072。NativeClone、BeginUpdate、Snapshot与held/old-flight原并集公式和限额不减；pose0为一header零body、pose1两header一body、pose≥2两header两body，旧8个Budget slash leaf继续验真。

新增`(*RibbonDefinition).QuoteScalarWork(domain)(uint64,error)`：Legacy0为0；Game=**128*(1+3E)+8K**，K逐emitter slots1/2/5的compiledCount总和，不按raw key数或共享指针去重。nil/未知域typed错误，每次乘加checked。E1/K0=512、K3=536、K6=560；无SEQS的raw非空但compiled0不多扣key工作。

C在原planRibbonFrame.add的pose且实际Ribbon分支，原RV quote后把RS报价恰好一次加同c.work；构造、Freeze、非pose重封不加此项。原QuoteUpdate/PV/RV和旧根成本保留，plan.work与GEOS scalarWork合守2^24，先于beginEffects/首clone/BeginUpdate/Publish。它只报新增三scalar采样增量，不冒覆盖全部PRE2/RIBB工作；无新银行。

## 6. producer、作者、冷暖与两冻结点

GEOS正式producer在原RV后赋ScalarGame/包RS1；pureFX gameNodeFXView从canonical0依N2→PV（实际PRE2）→RV/RS（实际RIBB）构值副本。重复Game cache命中返回完整view不二次包装；Game-only源不伪造Legacy准入。canonical保原typed定义/纹理字段，不把logical source与物理内容混同。

唯一ribbonFrameContext.publish传可信asset.RibbonScalarDomain，ordinary及真实shore-derived、pure/mixed/GEOS均到同后序节点入口。原anchor/globalRevision、AnimationMS/host整数水增量与node preF保持；不从Node/Visibility/GEOS ScalarState或presence猜F。Freeze成功只写局部model，两个完整快照/目录/metadata成功后才一次接纳system/objects/chunks/bindings/poseSerial/lastBundle。

正常effect_frame的Ribbon冻结及PRE2 SnapshotForRender、scalar_runtime的pending/reframe两冻结点均复用。pose=false不重新推进逻辑pose/Advance/PrepareScalar/Stand或三scalar，renderer必要无状态几何Sample/按Eye重建队列允许。唯一View继续来自renderer已接纳status.View；期望相机/尺寸夹入留cameraPending下一tick，不回退desired相机。

010构造/ID/RNG时机不变，derived Ribbon仍只省publication非nil且!PosePublished的known pristine项，nil保原失败；PRE2仍SnapshotForRender严条件省冷正文、默认Snapshot完整，真省才原72+8N mode包装Digest。ordinary与所有已发布旧尾/live/retired/半失败强门保持。010→111同ID首次F0/共同域绑定，不提前bind或再次构造。sameDoc warm保原hint/clock/CRT/FIFO/旧flight，newDoc才冷建，不自动错域迁移。

宿主新夹具沿R42已修齐的合法R36母本、DOO R036/Life255、真实Profile Ready/Error/ConsumerReason/唯一Scene资产前提；纹理按canonical反斜TGA键写，关RW后公开MPQ与Document Has/Size/Read核原model/pixel。derived须真实七列CLIF、Topology/Ramp/Native/Terrain.Scheduled/Catalog/Materials=Ramp.Universe/Blight及双policy/Manifest，恢复按Native→Pathing→Terrain/Special→accepted Surface/Blight完整接纳。

调度走原Doc.PlanMaintenance，旧根bridge/planTerrainDelta→FX维护/clock→publishWaterMirror→Surface/Blight/update/Revision，末核Doc Runtime同Native/Surface/Blight/Order；不得再借漏Plan.NativeAfter的旧helper、手造flags/Universe或删门。ordinary真实Apply/Undo/Redo与暖/冷全部保留。合法alpha失败源采用SEQ[0,1001]、mode1 keys0/1000 value1/MaxFloat32；Frame0先合法byte255，作者提交后seek1000仍在窗口内，实际write qInf受控失败，不用SEQ.End循环/seek clamp冒可达。

## 7. 独立输入与GPU合同

A在整批实施授权后独立生成CPU/GPU/HTTP三oracle、raw与Go侧车：参考来自已交规则/纯wire，不调用产品got反推。CPU给四consumer真实BONE/GEOS/MATS/MTLS/texture与三pose，以及single/default/F/global/异常write/Node0窄守卫/Node1 IEEE、Clone/COW/完整预算。新值/tag/schema/文件metadata均事前冻结；旧R39 HTTP-r0、R40 CPU-r0、R41 CPU-r0、R42 CPU-r0等直接依赖保原，不偷换r1或新oracle。

GPU唯一`TestR43GameRIBBScalarsGPU`：1主0子，512²单scene/单copy，1raw/2逻辑view；Node0/PV0/RV1固定，仅RS1/0变化，同物理GPU/原型。合法VERS800 RIBB，SEQ[0,2]、Frame1 held，KRHA64/64、KRHB32/32、KRAL1/1、全tan0/mode2，无KRVS/KRCO/KRTX轨。低层Speed0/Pausedfalse只固定visual，不能扩为HTTP合法Speed0。

真实ReadRibbonTick/animation事件0/250/500与Increment0/250/250、World X0/32/64；G/L的War3 Y分别−80/48、Z256，三pose均实际Publish。末环head2/tail0/Index6/Vertex20，每view全20槽上传、WORD[0..5]零扩u32，保两退化tri；合40vertices/12indices/4有限面积tri/4退化tri。G上/下24/12及alpha96，L64/32/255；不能把末高度改写早期born槽。

相机Eye(0,0,1000)、Target(0,0,256)、Direction(0,0,−1)，一次XZY后看−Z；实际白1×1纹理，GX2 Filter2、Shading0x31、alphaRef4、flags5、Unshaded1。两32B push为[60ffffff,4,5,1,1,0,0,0]与[ffffffff,4,5,1,1,0,0,0]共64B。旁录实际pipeline/descriptor/附件，目标R8G8B8A8_UNORM、black A255、D16 clear1；G灰理想RGBA(96,96,96,195)，来自实际双alpha混合因子，不猜附件alpha或从got放宽。

| patch中心 | 独立RGBA | 每通道容差 |
|---|---|---|
| G上内(160,132)／G下内(160,84) | 96,96,96,195 | 1 |
| G上外(160,184)／G下外(160,60) | 0,0,0,255 | 0 |
| L上外(160,440)／L下外(160,316) | 255,255,255,255 | 0 |

每中心9×9共6×81=486，hard cap486，无额外背景样点。恰2条kind3 row×6DWORD，q20=0；G/L完整row为[3,0,4909b400,1,0,0]及[3,0,4908b400,2,0,0]（距离word十六进制），InputDirectory与snapshot目录G/L各独立核，原compare/shortsort后仍G/L。Prefix仅按真实输入目录重组排后行，不冒额外原始pre-sort旁录；Sorted两row每六word严格核。2Ribbon+4ground=6runs，modelStorage0B；receipt/上传/WORD/push/帧/样点同体，不新增copy或图省数值。此为独立V3 GPU合同，不是原Game配对像素gold。

## 8. 后续整批白名单

32实施/测试路径＋8正式文档共40；18产品/构建、14测试。新测试物理文件5（A1、B2含GPU、C2），新CPU主4与新直接子24不是文件数。owner只在根另授实施后写其路径，不因本页形成自动获代码权限：

| owner | 精确路径 | 类型 |
|---|---|---|
| A | `internal/war3/mdx/ribbon_scalar.go` | 产品／构建 |
| A | `internal/war3/mdx/ribb_scalars_r43_test.go` | 测试 |
| A | `internal/war3/mdx/ribbon_visibility.go` | 产品／构建 |
| A | `internal/war3/mdx/ribbon_visibility_r42_test.go` | 测试 |
| A | `internal/war3/mdx/ribbon_types.go` | 产品／构建 |
| A | `internal/war3/mdx/ribbon_track.go` | 产品／构建 |
| A | `internal/war3/mdx/ribbon_pose.go` | 产品／构建 |
| A | `internal/war3/mdx/ribbon_runtime.go` | 产品／构建 |
| A | `internal/war3/mdx/ribbon_snapshot.go` | 产品／构建 |
| A | `internal/war3/mdx/model_publication.go` | 产品／构建 |
| A | `internal/war3/mdx/ribbon_native_reference_test.go` | 测试 |
| B | `internal/render/types.go` | 产品／构建 |
| B | `internal/render/model_classic.go` | 产品／构建 |
| B | `internal/render/model_recovery.go` | 产品／构建 |
| B | `internal/render/ribbon_frame.go` | 产品／构建 |
| B | `internal/render/ribb_scalars_r43_test.go` | 测试 |
| B | `internal/render/ribb_scalars_r43_gpu_test.go` | 测试 |
| B | `scripts/build.ps1` | 产品／构建 |
| B | `build/windows/version.rc` | 产品／构建 |
| C | `internal/sceneimport/classic_resources.go` | 产品／构建 |
| C | `internal/app/ribbon_runtime.go` | 产品／构建 |
| C | `internal/app/shore_runtime.go` | 产品／构建 |
| C | `internal/app/types.go` | 产品／构建 |
| C | `internal/sceneimport/ribb_scalars_r43_test.go` | 测试 |
| C | `internal/app/ribb_scalars_r43_test.go` | 测试 |
| C | `internal/sceneimport/node_arithmetic_r37_test.go` | 测试 |
| C | `internal/sceneimport/node_rotation_r38_test.go` | 测试 |
| C | `internal/sceneimport/geos_sort_r39_test.go` | 测试 |
| C | `internal/sceneimport/txan_r40_test.go` | 测试 |
| C | `internal/sceneimport/pre2_visibility_r41_test.go` | 测试 |
| C | `internal/sceneimport/ribb_visibility_r42_test.go` | 测试 |
| C | `internal/app/ribb_visibility_r42_test.go` | 测试 |
| C | `docs/R43-GAME-RIBB-SCALARS-PLAN.md` | 正式文档 |
| C | `docs/INTERFACES.md` | 正式文档 |
| C | `docs/RENDER-BEHAVIOR.md` | 正式文档 |
| C | `docs/EDIT-SAVE-DEPENDENCIES.md` | 正式文档 |
| C | `docs/CONSTRUCTION-PLAN.md` | 正式文档 |
| C | `README.md` | 正式文档 |
| C | `docs/R17-EXISTING-EVIDENCE-INTAKE.md` | 正式文档 |
| C | `docs/NATIVE-EVIDENCE-REQUEST-R17.md` | 正式文档 |

C四生产路径为producer/retain、原work/Publish、sameEffectCatalog和Version；effect_frame/scalar_runtime/playback/共享旧helper保持。旧六scene只在原11个RV1期望外包独立RS1，不改r42SceneRibbonSource定义或旧gold；旧app R42精确plan.work断言须加QuoteScalarWork独立项，保原QuoteUpdate/RV/PV，不弱成≥。R41纯PRE2预算分支无Ribbon不加RS。A旧R42 private pair调用及旧native reference属性调用仅机械签名适配。

## 9. 唯一CPU/race选择与预算

唯一完整main/direct/terminal名单是[根selection-plan-r0.json](../tmp/r43-game-ribb-scalars-20261029/root/selection-plan-r0.json)，不是A/B局部概念名单。固定33主100直接子、四包7组、133个package::完整TestName terminal；4新主24子＋29旧主76子。八个含斜杠Budget leaf按完整直接t.Run名计，不按深度漏记/补中间父节点。组id固定采用根的render-r42/render-r37，不另造-partial名单：

| 组id | 包 | 执行方式 | 主 | 直接子 |
|---|---|---|---:|---:|
| `mdx-full` | `./internal/war3/mdx` | 整主 | 9 | 36 |
| `mdx-pre2-r41` | `./internal/war3/mdx` | 具名partial | 1 | 4 |
| `render-full` | `./internal/render` | 整主 | 4 | 8 |
| `render-r42` | `./internal/render` | 具名partial | 1 | 4 |
| `render-r37` | `./internal/render` | 具名partial | 1 | 1 |
| `scene-full` | `./internal/sceneimport` | 整主 | 9 | 22 |
| `app-full` | `./internal/app` | 整主 | 8 | 25 |
| 合计 | 四包 | 七组 | 33 | 100 |

新main及直接子准确名称如下；其它完整名单与partial范围只读唯一JSON，不另维护第二选择器：

- `TestR43GameRIBBScalarExecutionAndClosure`（14直接子）：

  - `explicit_scalar_policy_source_kind_and_domain_independence`
  - `missing_compiled_zero_local_empty_and_default_zero`
  - `single_key_lookup_before_f_no_write`
  - `local_hint_history_and_pref_reset`
  - `global_actual_phase_history_ignores_pref`
  - `fallback_delta_signed_wrap_and_den_zero`
  - `f32_ratio_linear_and_mode0`
  - `hermite_right_slot_and_bezier_horner`
  - `alpha_f32_quantization_and_actual_consumer_boundaries`
  - `three_pose_height_geometry_and_argb_publication`
  - `binding_before_side_effects_cow_abort_and_prototype`
  - `native_clone_zero_hints_warm_and_no_pose_freeze`
  - `logical_source_publication_snapshot_and_cold010`
  - `actual_layout_quotes_and_linear_work`

- `TestR43GameRIBBScalarsConsumersAndIdentity`（6直接子）：

  - `scalar_domain_source_and_physical_sharing`
  - `height_edges_alpha_full_slots_and_real_runs`
  - `presence_pref_and_unchanged_color_slot_visibility`
  - `snapshot_domains_and_atomic_consumer_boundaries`
  - `ordinary_derived_mixed_and_cold_publications`
  - `warm_old_flight_and_full_receipt`

- `TestR43SceneGameRIBBScalarViews`（2直接子）：

  - `formal_views_canonical_cache_and_physical_sharing`
  - `warm_recovery_and_source_binding`

- `TestR43HostGameRIBBScalarLifecycle`（2直接子）：

  - `ordinary_derived_scalars_pref_and_author_history`
  - `candidate_abort_warm_and_new_doc_cold`

每模式每包只编译一次；同包full与具名partial依唯一结构逐组运行，保每组真实JSON、完整terminal/退出/0skip检查。CPU180s、fresh race600s、GPU180s为各模式全部执行组共享上限，编译另计，inclusive CPU/GPU时间不相加。不造partial/结果聚合新框架、不跑全仓/FW或旧大GPU/FPS。参考R42 CPU9.7865084s/race32.8420526s只作复用成本，不充本轮结果。

## 10. HTTP、保存与真实冷开

复用R42最终有效Python-r0/四PS-r0、根最终wrapper-r4与A容器/独立audit/wire骨架。三scalar算式/raw/expected是本轮必要最小新增，禁止平行资源/聚合框架。目标新槽在bin/0.17.22，临时总上限128MiB。新helper都编入bin/0.17.22/verification/r43-http-helpers，五新工具须各自真实bytes/ticks/mtimeNS前后严格门，不能拷旧ticks。

原R28 `tmp/r28-native-depth-20261028/c/http-r0/run.py`、R26 **`tmp/r26-native-render-20261027/c/http-r1/run.py`**、R16 `tmp/r16-resume-20261026/c-http/run.py`精确父来源不变，禁止全局r0/r1替换；原三个brush StrokeID仍r40-shore-plateau，原raw节点名不改。保实际EXE/CLI/PE/App0.17.22/AMD64、实际构建源/输入、PID/创建/session/Doc/Revision/generation/lease、两typed目录/Binding/Draw、Scene/Token/Simulation/Sample/Camera/Environment与capture完成flight门。

只改两个现RIBB输入，各追加三条48B合法KRHA/KRHB/KRAL与record/chunk inclusive，count2/mode2/global−1/keys0,1000/all tan0，Value A/B取原静态值。plain2092全字节不变：

| 原成员 | 原／新完整B | 原／新RIBB record B | 新轨端值／Frame500 Game结果 |
|---|---|---|---|
| R16\\mixed0.mdx | 2360／2504 | 248／392 | 12/8/1→4.5/3/alpha96 |
| R34\\ReadyShore\\ReadyShore0.mdl（实际MDLX） | 2464／2608 | 200／344 | 1/1/1→.375/.375/alpha96 |

原171B PRE2/KP2V/KRVS/KRCO、52B物理/rate/life/slot、Node/PIVT/SEQ/GLBS、MTLS0真实两层/RIBB两层、GEOS mat1可见Layer2/隐藏3、TXAN/TGA/其它chunk整保；不为截图改运动物理。仍26总=24正文+2内部、18原正文+6新增正文、8作者、512B前缀，0新member/作者/资源。A先独立列全部26保存成员/bytes预期，不从产品生成got回填。

HTTP仍完整32字段Profile，Asset是实际canonical Key。R005客户端来源全32字段相等；R006地图Ribbon纹理SourceKey进canonical，R008自R41有PRE2地图纹理来源同样进canonical，故各只允许Asset/ModelSourceKey差，余30字段严格。RS1在主冷同时采用不授额外差异；每Doc Profile↔Handle/playback/序列页同Asset/Source强门、同Doc四态/历史/warm完整资源一致，不从got扩例外。

主流程完整四态289×7B、Undo/Redo、实际后继M/Scope/P1（原000/111边界不变）、同Doc暖恢复及完成新帧，主Save1后独立26成员audit再StrictStop。相同新EXE真正新PID/创建/session新Doc只打开保存副本，核最终redone/P1/资源/控制后新帧、Save0及第二PNG/StrictStop，不重演主作者历史。两图1280×780由根实际查看；公开Speed0仍拒，Frame500后真实小正delta再pause，不把低层GPU held visual资格扩大为HTTP。Written与正文ByteChanged分层核W3E/WPM，内部attributes字节变化单列，Save不持久化F/hint/执行域/pose状态。

HTTP无逐对象三scalar数值，公开Layer0不冒实际Layer2；静止条带可退化，IndexCount不冒目标有限面积像素。三pose数值/面积由独立CPU/GPU承证，State Ready/目录接纳或旧图不代新帧，PNG不冒原Game gold，StrictStop不冒正常Close。

## 11. 施工、集中验收与未证边界

根先审本八页，另授完整实施/环境及独立输入生成。owner在精确白名单内齐全部源码、测试、最小工具和冻结期望后停写，根源审并把计划与完整实现40件一起保存第一检查点；不先单独保存孤立计划。随后根集中类型/CPU、fresh race、唯一GPU、新产品/侧车/input audit、HTTP保存/独立audit/同EXE新PID冷开。失败收齐分类、有证修复后再复验，保原失败与实际来源，不从got调数学、patch、容差或预算。

319旧保护和R37拒清理26保原，不清附近产物。新build work/.test.exe只进本版verification新槽；未来根只按具名清单清本轮测试EXE和空目录，不删被合同/证据引用正文。正式历史/R42计划报告原件冻结；R17两旧前缀只日期追加；AGENTS不写进度，不Git/hash/config或新原机/PE/IDA取证，不派生换模型。

原机FP/FTZ/DAZ/异常/NaN payload、完整ftoui非常规域、三短compiler全文ABI、flags&4加载profile、KRCO泛型叶/精度、其它PRE2与天气真实创建输入、正常Close/device-loss/配对像素及完整原生1:1均不冒已闭。KRTX编译/UV新候选与普通type0/3节点持久hint按下节更正分域，只进入各自后续设计，不扩R43。完整目标继续，KKWE未启动。

## 12. 2026-10-29新交付复核与范围更正

本节依据[新交付根裁定](../tmp/r43-game-ribb-scalars-20261029/root/new-delivery-decision-r0.json)、[Git接收索引](../tmp/r43-game-ribb-scalars-20261029/root/war3dll-git-intake-r0.json)及[逐文件历史](../tmp/r43-game-ribb-scalars-20261029/root/war3dll-file-history-r0.json)。根与A/B/D只读复核143行证据metadata，319旧保护无差。8dc91d6至当前研究HEAD e5e513ba6e0ea4e242b356e466b83beb4c91a03f累计395提交／241文本；原394提交／240文本及14工作区文本索引保原。比已审605a5a8e多出的e5e513ba仅为V3复述与入口三路径，不是新原机证据；其中沿旧草稿的“M18未交”不能反向覆盖以下裁定。

- 普通type0/3的TRS持久hint：788B20新增元素清9 DWORD＋WORD（明确范围见既有docs80/89，由93/94映射接上）、93/94元素映射、788710→788810→8210/8270→7781C0 clone链、选择性复制跳过+0x20及reset保数组清F均已收到，足以进入限定设计。该38B明确范围不等于40B记录全部清零，compiled TrackSlot未初始化padding或80B结果记录不能替代此状态。当前V3无持久节点cursor仍是近似，产品实现及非单调历史验收未做；撤回该限定范围“外部未交”的状态，不再索用户，不作R43前置，也不外推全部M18类型已闭。
- KRTX另轮候选：234/238/241给出786320→780AF0硬compiled interp0及784E70按word复制；77F970→77D290→77CF60→19C500→19ADE0闭合UV消费者。合法纯RIBB、keys0/2、values1/2、Frame1、SEQ0..2、Rows1/Columns4、raw mode1/gid−1时，原机compiled0选slot1/v0=1/4，当前V3保mode1的空叶为slot0/v0=0。旧R42后继审计“非零mode空叶故无差异”的总括须按编译资格收窄，低层空叶事实不变。这里只登记静态可达候选，没有新raw／测试／GPU，不修改冻结R42原件或扩修本轮KRTX。
- 系统资料：PREM 775850→785D30 compiled槽及775B60→786040 ID注册已补齐源到编译对象；AddWeatherEffect名字／签名→1DA650→76D8E0→7453F0正证已收，撤销名字到pointer小缺项。199E10完整getter与默认1已收，不称RNG也不重索。仍保所选PREM Path同实例factory/runtime/draw/释放、具体Game天气创建／启用条件与顺序、Game Fog上游连接／动态FoW、局部灯／附件消费者及lit FX同draw空间边界。
- 冲突只登记：176/193系数、246把F泛称全局禁用、261“锁Z恒NaN”、283四表／40B与48B实参解释、212容器偏移、258/286标题外推、63–65及86/87种类归属、dirty n5灯／Emitter2混称，均按根裁定保原字节和各自证据层；不据相冲文字改矩阵、锁轴、编译器或其它产品。D3D8灯端点及137/139/141分域已收，dirty材料只按工作区证据入账。

上述更正不改KRHA/KRHB/KRAL普通Game kind4、RS1／布局／报价／消费边界、40路径、唯一33主100直接子／四包7组／133terminal及唯一486点GPU合同。完整ftoui common/error与两8B常数、19C0F0实际KRAL精度现场、三27B编译体全文及KRCO泛型叶/精度仍按原范围保未证，不追加索证。当前仅四页文档更正，根正式文档复审后才可另授整批实现；未授产品／测试／工具／raw／expected、Go或功能。完整目标active，KKWE未启动。
