# R29：Game普通GEOS默认UV输入与纹理矩阵计划

2026-10-28。本计划依据[规划授予](../tmp/r29-native-uv-20261028/root/planning-grant-r0.json)、[B的Game消费者审计](../tmp/r29-native-review-20261028/b/game-sphere-consumer-review-r0.md)与[实施提案](../tmp/r29-native-review-20261028/b/uv-implementation-proposal-r0.md)、[C资源域审计](../tmp/r29-native-review-20261028/c/sphere-import-domain-r0.md)及[官方D3D9坐标合同](../tmp/r29-native-review-20261028/root-d3d9-coordinate-contract-r0.json)形成，实施及验证状态只见[唯一当前状态表](CONSTRUCTION-PLAN.md#当前状态)。R28的真实0.17.8构建来源、限定验证与未完成边界保[原报告](ACCEPTANCE-0.17.8.md)，不以后续检查点替换。先使渲染实施与War3 1.27一致，达成后再推进KKWE真实编辑；本批不宣称整体目标完成。

## 已证差异和限定行为

Game 1.27 D3D9普通CModel／GEOS层中，Sphere的有效UV selector是`-1`；非Sphere的`CoordID=UINT_MAX`也进入同一无有效UV域。已有真实bind→interleave链与[Microsoft D3D9缺省坐标说明](https://learn.microsoft.com/en-us/windows/win32/direct3d9/d3dtexturestagestatetype)共同支持这两条路径的输入为`(0,0)`；[COUNT2纹理坐标变换](https://learn.microsoft.com/en-us/windows/win32/direct3d9/texture-coordinate-transformations)随后仍消费实际stage矩阵。Sphere不是球面反射或摄像机texgen。Sphere自身的原`CoordID`仍决定descriptor格式，不能把有效selector为`-1`误写成所有Sphere都为fmt0。原生地址、实际D3D9分派和安全边界见[B审计](../tmp/r29-native-review-20261028/b/game-sphere-consumer-review-r0.md)及[根补证](../tmp/r29-native-review-20261028/root-d3d9-coordinate-contract-r0.json)。

有效UV计数为零时，该层不调用纹理矩阵setter，也不消费自己的TXAN引用；它承接**当前实际entry**已有的矩阵，而不是总将矩阵归identity。普通有有效UV的层仍按原样消费合法TXAN；无动画／需重置时的identity仍按真实动作执行。模型保原`Shading/CoordID/TextureAnimationID`和完整源层、纹理、动画正文，不因跳过引用而篡改字段或吞掉坏TXAN块／轨道。有效selector的作者UV套及真实TXAN引用继续严格校验，Sphere／`UINT_MAX`被跳过的自身引用不应误判为必需引用。

矩阵初值与重置以真实队列entry为界：20B普通逐层entry各自回identity；20B的flags&3==3整GEOS及24B kind0整GEOS在同一个entry内按有效层顺序执行，entry尾回identity，不能跨entry／对象泄漏。逐层路径以raw layer visibility byte为零跳该层动作；24B优化分支`6F13A390`另有最终packed alpha非零门，20B优化`6F13A4A0`在`A710`前没有同一门，不能把两者或raw零与最终乘积零混成一条条件。先前关于`6F13A830`完整子体未见的表述更正为：现有[work15完整函数体](../../../war3dll/work15_model_format_engine/culling_evidence/optimized-material-draw.json#L22)显示，该体在层索引有效且raw layer byte非零时才调用`6F13ABA0`、绑定层descriptor并执行draw；它本身没有直接读取自身TXAN／UV、调用矩阵setter或另设final alpha门。[被调helper](../../../war3dll/work15_model_format_engine/culling_evidence/material-layer-color.json#L22)按shared层字段的bit0写Gx颜色槽，不操作UV／TXAN／纹理矩阵或以final alpha拒绝。[本轮补证](../tmp/r29-native-uv-20261028/root/optimized-material-evidence-addendum-r0.json)保24B A390调用前的final门与20B A4A0的无该门分域，不改变本批算法或有限验收集合。有限画面正例取raw／最终alpha255。共享输入资格比较有效selector与raw字节，Sphere的不同作者CoordID不能冒为不同有效selector。其他分支与地址见[B审计](../tmp/r29-native-review-20261028/b/game-sphere-consumer-review-r0.md)、[A独立核](../tmp/r29-native-review-20261028/a/sphere-native-core-review-r0.md)；旧材料形成时的“子体未见”保原，不回改历史。本批保现有作者／层资格、20B／24B前10000、排序、材质位和FX发布，不为支持默认UV重做队列。

当前共享[MDX几何解析](../internal/war3/mdx/mdx.go#L707)对普通非空GEOS要求合法UVAS／UVBS及正确顶点数，[MDL入口](../internal/war3/mdx/mdl_geometry.go#L249)也经编码后进入该解析。Game draw的零坐标不是证明**源缺UVAS**合法；无UVAS的原生源资格仍UNKNOWN，本批保解析门，不以手造无UV模型冒真实导入正例。已有[GL有限`ClassicLayerUV`](../internal/war3/mdx/classic_layer_uv.go#L5)保持其原指针／格式合同；岸浪、PRE2／RIBB自身材质、专用TerrainSource和其他factory不能被这条Game普通GEOS证据自动改写。若GEOS的Sphere层同时被RIBB实际引用，[RIBB独立材质门](../internal/sceneimport/ribbon_resources.go#L56)仍按旧资格拒绝，本批不为普通主网格放开它。

当前[普通资源冷门](../internal/sceneimport/classic_resources.go#L201)与[renderer登记门](../internal/render/model_classic.go#L264)拒绝Sphere；更后[快照层](../internal/render/model_snapshot.go#L224)也无条件索引作者CoordID，现有4字节空UV占位不足供[逐顶点双word读取](../internal/render/assets/model.vert#L24)。因此完整链必须同时处理冷资格、真实索引、实际packet及GPU读取，不能只删除两处拒绝或把4B占位冒充零流。

## 内部接口与身份

本批采用独立不可变普通GEOS材质域，不改共同Classic／PRE2／RIBB动画`ClassicTarget`。A拟增加`type ClassicMaterialDomain uint8`、`ClassicMaterialLegacy=0`及`ClassicMaterialGameD3D9=1`；保原两个字段的`ClassicCompileOptions`，`CompileClassic(source, options, materialDomain ...ClassicMaterialDomain)`零参或显式Legacy沿旧语义，恰一Game参数明确选择本局部域，未知值和多参拒绝。此签名改变Go函数类型，但既有两参直接调用及位置字面量保原；A已只读查现有调用，没有发现函数值用法。`ClassicDefinitionInfo.MaterialDomain`记录实际域，原层字段不变；`ClassicTarget`仍限定共同动画／pose来源，不因局部材质域宣称其它Game效果已闭。

Legacy的完整`Info.Key`保原38B键输入、`ClassicCompilerABI=1`及旧结果；Game的完整Key在同源、格式、共同Target和ABI的旧输入上追加材质域，从而不与Legacy混淆。新增`Info.SharedKey`表示仅排除材质域的共同定义身份：Legacy时等于旧完整Key；Game时仍绑定相同源正文身份、格式、动画Target和ABI。两域成功编译的共同globals、SEQS、TRS、节点／pose、GEOA、完整TXAN及效果源行为不变；不能用SharedKey代替材质FullKey进行资源、snapshot或恢复核对。新增`Info.DefaultUVBytes uint64`提供确定的默认UV字节上界：Legacy为0，Game按静态绑定材质含任一null selector层的每个GEOS各计一次`8×vertexCount`并求和，多个null层不重复、无GEOS引用的材质不计；不按raw alpha、GEOA、opacity或时间漏掉之后可见的层，乘加显式检查溢出。此摘要直接由已验证顶点和材质构造，供构造前报价只读使用，不能借Export分配正文后再报价。SharedKey的32B、域、字节数及对齐均按实际反射所有权计费，不预设结构大小不变；先前报价及`actualTyped`上界必须覆盖真实结果。[A的补审](../tmp/r29-native-uv-20261028/a/material-default-uv-budget-addendum-r0.md)另区分结构体预测布局与正式实现后的实际Sizeof，D正文归B资源账，不重复计入mdx定义。

现有`RuntimeSourceKey`代表选中物理来源并供进程级PRE2／RIBB原型使用，应继续保原。单纯为材质域拆开它会重复构造同源PRE2原型；[每个PRE2发射器构造](../internal/war3/mdx/pre2_runtime.go#L195)消耗两次进程随机，不能为了通过联合键守卫改变粒子随机次序。[根的材质键裁定](../tmp/r29-native-uv-20261028/root/material-key-decision-r0.json)及A／B源码核定要求[renderer联合目录](../internal/render/ribbon_frame.go#L98)仅将Classic共同部分比较受信`SharedKey`，继续严格比较`hasClassic/hasPRE2/hasRibbon`及PRE2／RIBB完整Key；[Classic publication](../internal/war3/mdx/classic_publication.go#L9)、[PRE2 node publication](../internal/war3/mdx/pre2_publication.go#L6)的源／格式／Target／代次门不变。GPU内容、各个`AssetKey`／`SourceKey`、采样snapshot、冷目录及同Doc恢复仍用完整材质Key和域，不能以共享键掩盖逐资产变化。与之相比新建平行`EffectPrototypeSourceKey`会扩大现有生产和生命周期接口，本计划不采用。

`SharedKey`还有第二个有因消费者：原[modelTokens.source](../internal/render/model_classic.go#L126)按完整`SourceKey`各分配GEOS token，而[compare20](../internal/render/model_order.go#L41)将`sourceGeo`纳入原比较。普通与岸浪因材质域有不同FullSourceKey后，不能让同一既有逻辑声明的对应GEOS被误当两个来源。按[根的几何匹配更正](../tmp/r29-native-uv-20261028/root/geometry-key-matching-addendum-r0.json)，先按旧算法取得完整Legacy逻辑源`L`，保请求、实际来源、源／归档身份、格式、共同动画Target、ABI及替换声明；Game的SourceKey为`SHA-256(UTF8("game-geos-material-source-v1") || 0x00 || 0x01 || L[32])`，由C和B共用内部纯函数`GameClassicMaterialSourceKey(L)`计算。仅当两个来源**跨材质域**，且Game SourceKey确为该Legacy L的派生，再核非空物理`RuntimeSourceKey`、受信完整`SharedKey`、GEOS ordinal／ID及目录规模均相符，才为新FullSourceKey登记相同的逻辑GEOS token值；不同声明、物理源或共同键不别名，既有目录异常按原冲突门拒绝。先前仅凭Runtime与SharedKey匹配的提议过宽，不能采用：同一物理文件的原profile和替换贴图profile本来就是不同逻辑源，现成[替换来源合同](../internal/sceneimport/ribbon_resources_test.go#L128)及[来源注释](../internal/render/types.go#L217)不允许按内容合并它们。

该派生只处理产品已有的32B内存逻辑身份，不是执行文件hash或读取原图／客户端做摘要。相同非域声明的两种材质域仅对应GEOS的sourceGeo值相等；model／descriptor／texture各守原身份，GPU／材质结果、snapshot和同Doc强门仍分别核，已有同纹理源的合法共享不因材质域机械拆开。B沿现有目录为各FullSourceKey保独立小slice，不增平行持久map；核同域不同替换、两种声明跨域交错、其他物理源、非法目录、clone／旧flight所有权、CRT比较顺序与恢复，不能靠map遍历碰运气选择peer。此身份不复用材质正文或放松任何完整键守卫。

C拟保现有内部`modelRequest(profile, exact)`的Legacy含义，再由普通`model(profile)`显式经带域的内部请求选择Game，岸浪继续显式Legacy；`exact`只控制文件候选，不充当域。请求域须在[modelCache查找](../internal/sceneimport/classic_resources.go#L109)前进入缓存键，含Classic的普通Game逻辑SourceKey由旧声明`L`按上述函数派生；Legacy声明与原身份保持。无Classic／GEOS的纯PRE2／RIBB资产没有本批材质语义，保持原缓存／SourceKey及物理runtime来源；若共用已读来源的纯效果缓存，须先核真实来源、格式、替换且确为`Definition==nil`，不能将含GEOS的Legacy缓存误作为Game。源读取首成功即停止候选、resourceFork失败不污染模型／贴图／信用／作者的既有原子门保留。

两域同字节但完整Classic Key不同，因此可形成各自材质资源；同物理效果来源仍共享已验原型，不新消费随机。`retainModelSourceOrder`、`sameEffectCatalog`、`ModelRecoveryState`和frame／publication保原Doc、revision、源、代次与完整内容校验；同Doc恢复沿原域，不跨域复用已有snapshot，也不改变原有flight／资源退休。若确定的实现还需新增可见字段或改这些守卫，须先回到根做接口裁定，不以删除校验代替。

## 实施分工和精确跟踪路径

本表是根审定并[整批授予](../tmp/r29-native-uv-20261028/root/implementation-grant-r0.json)的精确跟踪写集；根负责集中运行和串行Git。实际实施与验证状态只见唯一当前表。A／B为GPT-6.1 Sol／max，C为GPT-6.1 Terra／max，均不派生代理。

| owner | 精确跟踪路径 | 责任 |
|---|---|---|
| A | `internal/war3/mdx/classic_definition_types.go`、`classic_definition.go`、`classic_compile.go` | 材质域、兼容入口、完整／共享身份、无分配默认UV报价摘要及仅null selector跳过无消费引用。 |
| A | `internal/war3/mdx/classic_material_r29_test.go`（新增） | 独立编译资格、旧域和共同身份的定向主。 |
| B | `internal/render/model_classic.go`、`model_material.go`、`model_snapshot.go`、`model_pages.go`、`ribbon_frame.go`、`cliff_recovery.go` | 私有完整零UV套、真实entry矩阵动作／packet、联合共同身份和冷／暖真实报价；旧shader、SPV及GL helper不改。 |
| B | `internal/render/model_uv_r29_test.go`、`renderer_r29_gpu_test.go`（均新增） | 真实Prepare／快照／entry直接主与唯一实际GPU主。 |
| B | `scripts/build.ps1`、`build/windows/version.rc` | 与实际产品构建一致同步`0.17.9`。 |
| C | `internal/sceneimport/classic_resources.go` | 普通Game与岸浪Legacy显式分流、资格、cache和逻辑源，保物理runtime来源与fork。 |
| C | `internal/sceneimport/classic_resources_test.go`、`material_domain_r29_test.go`（后者新增） | 旧Sphere负例限定Legacy；真实共享loader／Prepare／恢复及域身份新主。 |
| C | `internal/app/material_domain_r29_test.go`（新增）、`internal/app/types.go` | 同物理来源双域效果原型及暖恢复新主；版本同步`0.17.9`。 |
| C | `docs/R29-NATIVE-UV-PLAN.md`、`CONSTRUCTION-PLAN.md`、`INTERFACES.md`、`RENDER-BEHAVIOR.md`、`README.md` | 计划、唯一状态、直接接口／行为合同及入口；正式报告另授。 |

写集为**19个产品／测试／版本路径和5个维护路径，共24个跟踪路径**，以根整批授予为准。阶段性修复不得越该白名单；不得修改`ClassicLayerUV`、共享parser、固定FW、shader／SPV、RIBB／PRE2自身材质、原图、客户端或历史报告。owner仅做获准的静态格式／语法核，完整实现后由根审源、保存实施检查点，再集中类型、CPU／race、GPU与真实产品门；实际失败先定位并保原件。

## 有限类型、CPU及race

根在保存完整实现检查点后于同一真实来源集中类型编译`internal/war3/mdx`、`internal/render`、`internal/sceneimport`、`internal/app`四包；随后CPU与race各执行以下**12主／4包**，每主及其全部子项pass、零skip、包与进程退出0，race另核无`DATA RACE`。CPU包上限3分钟、race包上限10分钟；具体预期、命令、真实工作区与退出、实际耗时分别留原件，不以无race文本代替包通过。

| 包 | 精确主名 | 内容 |
|---|---|---|
| mdx | `TestR29ClassicMaterialDomainNullUVReferences` | 新主；[17个直接子项](../tmp/r29-native-uv-20261028/a/material-api-and-math-proposal-r0.md#有限cpu主与17个直接子项)覆盖MDX／MDL两域、Sphere与非Sphere UINT_MAX未消费字段、有效引用负例、原TXAN结构坏值、Legacy键兼容、同源SharedKey／完整Key及publication；元信息核三顶点24B、两GEOS 48B、多null不重复、隐藏／未绑定／0／溢出和真实报价上界。 |
| mdx | `TestR3ClassicDefinitionBinarySourceOwnership` | 旧源正文所有权与定义契约。 |
| render | `TestR29GameDefaultUVTextureMatrixEntriesAndSnapshots` | 新主；[24个直接子项](../tmp/r29-native-review-20261028/b/uv-implementation-proposal-r0.md#七新cpu主的直接子项与旧集)核真实Prepare／snapshot／entry、两队列、null与有效层、raw／优化alpha、初始隐藏后可见的默认输入、冷／暖报价、结构实际Sizeof及原S／N边界、原样字段、暖缓存及跨域联合身份；同域不同替换、跨域各自声明配对和交错CRT排序／恢复。 |
| render | `TestR3RendererMaterialTextureMatrixResetAndNormalHints` | 旧合法材质矩阵和normal合同。 |
| render | `TestR4RendererSnapshotDependenciesAndRuntimeIdentity` | 原snapshot依赖、来源／runtime身份。 |
| render | `TestR4RendererSnapshotOldFramesCaptureAndRecovery` | 旧frame所有权与恢复隔离。 |
| render | `TestR16RibbonPureMixedSourcesAndStaticLayerBindings` | 旧RIBB纯源／混合源、静态层与同runtime联合存在性强门。 |
| sceneimport | `TestR29SceneImportGameDefaultUVResourceDomainsAndRecovery` | 新主；真实loader／fork及正式Prepare，含GEOS的Game与Legacy按完整原声明派生并可正确配对、不同替换声明不合并，纯效果原身份共享、被使用字段负例、无UVAS结构拒绝、冷资源及同Doc恢复。 |
| sceneimport | `TestR3SceneImportColdDefinitionRetainsHiddenLayersAndReachableTextures` | 原隐藏层和未来可达纹理。 |
| sceneimport | `TestR3SceneImportUnsupportedMaterialCannotPoisonWholeScene` | 仅把旧Sphere拒绝断言限定为Legacy，其他未支持父位及失败回滚保持。 |
| app | `TestR29EffectsMaterialDomainCrossSourceAndWarmRecovery` | 新主；同一真实编译源生成两材质域，受信Prepared夹具验证共享物理PRE2／RIBB原型、两实例、精确随机消费、publication、同Doc暖恢复和异域错误拒绝；不冒真实importer，上一主独立证明真实producer。 |
| app | `TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort` | 现有进程原型、同源冲突、失败事务与退休。 |

早期候选的旧`TestR3ClassicTextureMatrixType3CallerIdentityAndDefaults`因纯计算器未改，已由直接覆盖`ribbon_frame.go`联合守卫的`TestR16RibbonPureMixedSourcesAndStaticLayerBindings`替代；A新主同时覆盖MDX／MDL两域及默认Legacy入口，旧`TestR3ClassicDefinitionMDLAndLegacyReadAPI`本批不改、不额外扩成第13主。唯一执行集合以上表为准。

新app夹具可复用R16的一个PRE2与三个RIBB的合法含BONE混合源，实例共用一个物理runtime源，首prototype与两个clone按既有规则各发射器合计六次`Next15`，不能因材质域重建第二prototype；同域同Doc warm保环、时钟及random，错误的同Doc异域目录拒绝且旧态不变。sceneimport新主须使用真实`model()/modelRequest`、资源fork及正式Prepare／恢复，既核跨域键分离，又核共同物理runtime来源，并保非本批坏资源／其它实例隔离；不能用手造资产绕过producer。

## 唯一真实GPU及事前预期

新增`TestR29GameDefaultUVTextureMatrixGPU`，复用R28／R26已有真实scene、observer、WSI排空／Poll／重建、submit／fence／receipt／Present及一份RGBA读取，使用七个普通模型实例、512×512、一个scene、一次有效图像copy和一张PNG；根实际看图。B对每个需要默认输入的GEOS最多建立一份独立、完整零UV buffer，长度`8×vertexCount`，按其真实buffer范围绑定且默认push偏移为0；作者原UV buffer另保，新增默认输入的FW上传只复制该独立零buffer，不把原UV正文再拼接一遍。shader／SPV不改，ref、旧flight和退休沿原所有权。该数是逻辑buffer正文，不冒Go heap／驱动峰值。

A／B／根按直接消费者确定的[同尺寸结构替换及事实补订](../tmp/r29-native-uv-20261028/root/planning-facts-addendum-r0.json)：`classicGeometryGPU`删除冗余`uvBytes` 8B及`vertexCount` 4B加padding 4B，原位增加16B的`defaultUV` ref；其他字段顺序／偏移保持，当前amd64静态布局预测仍为120B，实际`sizeof`须由根的集中CPU核实。原两个缓存仅在[model_pages](../internal/render/model_pages.go#L431)读取，实际run使用已校验、不可变的源GEOS在O(1)重建`N=len(Vertices)/3`及原UV range `S=max(4,len(uvMax)×N×8)`，并保既有溢出、buffer范围及push边界；不重新Export或扫描顶点。没有默认输入时不新建buffer、扩`uvMax`或分配新目录，旧4B占位仍只是内部旧路径，不证明源缺UVAS合法。新主须实核原S／N、零默认输入、默认ref边界及结构大小，不靠预测大小充通过。

A／B已独立复算同一控点：128宽左右分色纹理、clamp／线性／单mip，颜色R为`[220,20,30,255]`、B为`[20,30,220,255]`；在七个中心各取坐标±4的9×9区域，逐分量容差0。控点与对象的预期如下，须在真正执行前连同各case、源层、纹理字节及几何由A另存独立oracle、根审核，不能从V3 got回填：

| pixel中心 | World `[12]/[14]` | 事前RGBA | 直接见证 |
|---|---|---|---|
| `(416,80)` | `(-320,-320)` | R | 无HANIM单层Sphere，源Coord17／自有越界TXAN，fmt2零UV与identity。 |
| `(256,80)` | `(0,-320)` | R | 无HANIM单层非Sphere，CoordUINT_MAX／自有负TXAN，fmt0零UV与identity。 |
| `(96,80)` | `(320,-320)` | R | 一组矩阵刚体20B逐层，普通写TA后另一Sphere entry回identity。 |
| `(416,240)` | `(-320,0)` | B | 两组矩阵flags3整GEOS的20B entry，普通写TA后Sphere继承。 |
| `(256,240)` | `(0,0)` | B | 首可见层Blend的24B kind0整GEOS，普通写TA后Sphere继承。 |
| `(96,240)` | `(320,0)` | B | 两组矩阵整GEOS内，写TA后原始alpha0的普通identity层不执行，Sphere仍继承TA。 |
| `(416,400)` | `(-320,320)` | B | 两组矩阵整GEOS内，写TA后非Sphere UINT_MAX层不消费自身TB而继承TA。 |

普通写者为独立1×1绿色纹理`[20,180,30,255]`，地面沿`gpuScene`同绿色；红蓝纹理是128×128，每行`x<64`为R、`x>=64`为B。三角形源顶点为`(-96,-96,128)`、`(96,-96,128)`、`(0,96,128)`，PVTX为0／1／2、法线`(0,0,1)`、所有作者UV为`(0.75,0.75)`；实例World除`[12]=X`、`[14]=Y`外为单位阵。既有`gpuView`的View非零项为`[0]=-1/[6]=1/[9]=-1/[14]=-1000/[15]=1`，Projection对角为`(1/512,-1/512,-1/2000,1)`；Eye为`[0,0,1000]`、Direction为`[0,0,-1]`、Target为零，clear为`[0.1,0.1,0.1,1]`，控点源局部为`(0,-32,128)`。TA和TB按48B排列分别为`[1,0,0,0,1,0,0,0,1,0.75,0,0]`、`[1,0,0,0,1,0,0,0,1,0.25,0,0]`。零UV加identity／TB落左侧R，加TA落右侧B，采样点不在半色边界；故错误消费自身TB或跨entry误继承可由色块区分。七实例对应q20 collected／accepted／truncated为7／7／0、q24为1／1／0，现场应有12个model runs及4个ground runs，共16；七个9×9区为567个RGBA控点，原UV与默认UV各七份24B，逻辑正文分别168B、合计336B。同样是事前预期，执行前不得标通过。输入须带合法UVAS，并使用非0顶点索引；CPU真实Prepare另以源GEOA alpha和layer alpha均为`1/128`、对象opacity为255形成两个raw byte均1而最终乘除为0，按所选24B共享／逐层分支核实际门，不因对象半透明改变descriptor分类。GPU可见层取255。编译和执行分开计时，单GPU测试进程上限3分钟；维持真实提交、完成／Present和文件身份，不能把CPU正文、目录或单独copy当实际画面。

## 独立输入与公开产品完整闭环

输入以[R16冻结fixture和原图](../bin/0.17.0/acceptance/r16-http-input-session-r1/fixture.json)为只读来源，原图136207B、fixture 2613671B、512B前缀、20成员及8条普通作者保形成时事实。A拟复用[R27已修写入侧车](../tmp/r27-native-snds-20261028/a/input-r1/README.md)的只读原成员快照、写句柄仅Upsert／Close和只读重审、R16现成独立容器与保存审计算法，正式授予后在全新`bin/0.17.9/acceptance/r29-http-input-r0/`生成**不同的派生图**、原文冻结fixture和expected；不复制相同输入作为新产物，不覆盖原包或原成员。

两新成员由R16已冻结1237B `R16\plain.mdx`合法GEOS源独立修改层字段，保原UVAS／UVBS、节点、几何和纹理正文：R006 variation0首候选`R16\mixed0.mdx`首层`Shading=3`、`CoordID=99`、`TXAN=-2`，见证Sphere无消费引用；R008首候选`R16\plain0.mdx`首层`Shading=1`、`CoordID=UINT_MAX`、`TXAN=3`，见证非Sphere默认输入；两个新源第二层alpha设0，均保持合法结构且各1237B。A与C独立只读核同一源MTLS起点为716、body为76B，两个层记录起点为744／772；零基绝对偏移752／760／764／796分别为首层Shading／TXAN／Coord及第二层alpha，按上值写little-endian 32位，其余字节原样。其余18个原内容成员和512B前缀逐字节保留、完整8作者逐字段核；两个内部成员的结构用独立原算法检查，新增成员所致listfile／attributes变化另审，不冒原属性新计算。原R005 Naga仍是已知PRE2／RIBB独立对照，受控两新源本身为GEOS-only；不修改RIBB独立材质门。新图／期望全文、文件fact与前后独立审计须由A事前冻结，不调用被测parser或从运行got回填。

产品侧沿[R28公开强帧工具](../tmp/r28-native-depth-20261028/c/http-r0/README.md)、[R16作者与保存工具](../tmp/r16-resume-20261026/c-http-r3/README.md)和既有严格启动／Strict Stop做最小具名适配，保旧源码及来源门；必要的独立输入／保存审计只在本轮tmp侧车，不造新HTTP框架。根集中构建实际0.17.9，记录真实EXE、CLI／PE、生产选源及telemetry；以后续文档提交冒构建来源无效。

1. 首进程公开Open派生图，逐页核完整八作者、R006/R008 profile Ready／Editable、实际新成员来源与Handle／播放Asset身份，另核R005及普通GEOS／PRE2／RIBB直接消费者；将同Doc／revision／Scene／camera／environment／simulation下真正完成及Present的新帧与该来源绑定。原画面源输入和原图前后按独立audit核全文／元信息。新profile错误不靠换客户端或跳过成员降级。
2. 对R006原entry5／CreationID105使用公开Transform：Position保`[240,0,64]`、Scale保`[1,1,1]`，`Angle=0.5`、`SetAngle=true`；随后一次Undo、一次Redo。A事前冻结完整八作者的冷、变换、撤销和重做投影；每次核真实job、准确作者、同身份完成／Present新帧及公开Asset／SourceKey未漂移。0.5非整数，避免冷角度整数兼容与该材质验收混域；若真实资格有阻塞，保失败并报根裁定，不换模型绕过。
3. 使用现有公开recover同Doc、相同作者revision与新Scene，核真实job Receipt和重做后的完整作者／两个资源身份及新帧；按同一强身份capture并输出**一张恢复PNG**，根实际查看。之后状态可较截图采样更新，仅作为消费者接线旁证，不能冒截图同样本逐实例证明。
4. 真实Save1到新槽；该受控变换的R006源SLK为`pathTex="_"`／`shadow=0`，现有无footprint路径不触WPM，事前预期SaveReceipt逻辑写集和独立ByteChanged均只有`war3map.doo`，WPM／SHD、两个新模型及其余内容成员保全；内部metadata另审。按事前冻结作者投影独立审计原始／派生图、全成员、未写正文、内部metadata、512B前缀及保存副本，区分逻辑写入与实际字节变化。原图和输入派生图始终只读。受控停止首进程后，用**同一实际EXE的新PID与创建时间**首次Open该保存副本，核完整作者、两profile与公开资源身份、无丢失ItemSets及同身份新完成／Present帧，输出**一张冷开PNG**并由根查看；该进程Save0。两个实例各以PID／FILETIME／EXE／session独立Strict Stop，不冒正常GUI Close或device-loss。

公开profile／playback有Asset、ModelSourceKey、Ready及Editable，但不直接暴露`MaterialDomain`；HTTP应核这些真实可见字段和两个独立冻结的新成员正文，不能声称现场回读了域。域的具体值、对应源派生和Legacy对这两类字段组合的拒绝由真实sceneimport／mdx定向主证实，再与普通loader入口、公开来源身份和画面联合说明接线，不增调试DTO。恢复PNG和冷开PNG是产品接线／持久化证据；小GPU事前RGBA控点负责区分identity与继承，不将HTTP纯色模型或历史R16图冒成Game原机像素配对。此轮不增编辑API、不操作GUI、不扩大成完整R16作者矩阵。

## 工具、成本及预算

B拟以[R28定向runner](../tmp/r28-native-depth-20261028/b/run-related.ps1)和`scripts/build.ps1 -LibraryOnly`为基础，在`tmp/r29-native-uv-20261028/b/run-related.ps1`仅适配四包类型、上述12主CPU／race及单GPU；保精确主／子、零skip、来源／工具／telemetry和单次新槽守卫，不跨HEAD复用test.exe，不复跑R16百主或R26两万对象。A侧车及C HTTP适配使用同一tmp根下各自目录，只有整批授予后才写工具，由根保存完整实施后执行，不改旧原件。

默认UV新增资源按每个**唯一AssetKey**的定义计账，不按对象或同Asset的多个逻辑SourceKey重复。令`D=Info.DefaultUVBytes`；`D>0`时取`G=Info.GeosetCount`作为固定头数的保守上界，`D=0`时不创建新buffer／目录，且依上述同尺寸结构替换使新增P／U为0，而非假定旧固定头报价吸收额外结构。[根的预算裁定](../tmp/r29-native-uv-20261028/root/default-uv-budget-decision-r0.json)采用`P=3D+2048G`作为新owner构造峰上界，`U=2D+2048G`作为新owner的FW初值／引用／目录持有上界：`P`包括builder的一份D与预留至多2D的[FW初值副本](../third_party/kaiju/src/rendering/scene_buffers.vk.go#L76)，2048G覆盖新增ref及固定目录头。该副本在[提交后](../third_party/kaiju/src/rendering/scene_submission.vk.go#L311)仍随资源存活；2D是按拟用Go工具链审核的容量上界，不冒为实际分配或驱动峰值。原UV的S与`uvMax`保持旧合同；独立默认ref不为原S另建副本。乘法、加法及汇总须先检查溢出，实际构建使用的Go及FW行为与该上界不符时须重新核预算。

首次[冷报价](../internal/render/cliff_recovery.go#L495)的`RecoveryRetainedBytes`仍只计原三CP／镜像根，work按唯一Asset加P，不把新FW资源冒充CP持有；原信息摘要只读即可报价。宿主的[quoteColdTerrainBudget](../internal/app/recovery.go#L725)属首冷，由[controller冷加载](../internal/app/controller.go#L764)调用；暖同Doc恢复则在[controller恢复入口](../internal/app/controller.go#L968)取得并预扣暖报价，之后执行[新owner Open](../internal/app/controller.go#L1116)。[事实补订](../tmp/r29-native-uv-20261028/root/planning-facts-addendum-r0.json)更正了旧预算裁定中的冷／暖源码标签，不改变报价结果。暖owner的`terrainAuxiliaryBytes(true/false)`各按唯一Asset计一次U，当前旧owner进入`TerrainOwnedBytes`；[恢复Open工作区](../internal/render/cliff_recovery.go#L377)以旧owner的`terrainAuxiliaryBytes(false)`估候选基数，已包含对应目录的一份U，只需再加一份builder D，使新增工作区为`U+D=P`，不能再将完整P重复叠加到该基数。原CP继续单独计入，旧owner、候选owner及旧flight按各自实际生命周期保留／退休。新CPU主直接核冷work增P但CP held不加U、暖当前owner增U而新Open work增P、同Asset跨逻辑源不重计、隐藏后可见、溢出与额度边界。几何token对应域的两个source各保独立`make(len)`小slice，容量按现有逐source token账与恢复拷贝计，不增持久map。

已有[R28实际summary](../tmp/r28-native-depth-20261028/b/runs/r28-types-r0/summary.json)的两次类型编译进程分别约8.118／6.219秒；其[CPU](../tmp/r28-native-depth-20261028/b/runs/r28-cpu-r0/summary.json)5旧主进程约3.278秒、[race](../tmp/r28-native-depth-20261028/b/runs/r28-race-r0/summary.json)约19.486秒，[GPU](../tmp/r28-native-depth-20261028/b/runs/r28-gpu-r0/summary.json)编译约2.439秒、测试进程约2.846秒；这些不是本批四包／12主或新GPU的预测。R16主会话真实排队到completed的transform／undo-transform／redo-transform／save分别约0.062／0.070／0.047／0.008秒，源见[原结果](../tmp/r16-resume-20261026/root-coordination/http-main-session-r2/result.json)，不包含完整新帧等待或本轮输入。B估本批render／两新测试约1.5–3小时、driver／版本约0.5–1小时；A估核心／测试／输入侧车约30–45分钟，均为形成时人工估算，C保存／冷开适配成本和本批真实运行耗时未知。复用依据是已有完整身份／合法输入与失败守卫，不声称已测节省时间。

本轮`tmp/r29-native-uv-20261028/`全组上限128MiB；[之前只读调查](../tmp/r29-native-review-20261028/intake-and-scope-r0.json)的32MiB另计。新的实际EXE、测试程序、构建对象、go-work、派生图、保存副本及PNG放`bin/0.17.9/`对应新槽并分别记库存，不以tmp逻辑上限冒整个进程或driver峰值。原图与旧失败／封存原件保留；R25历史两次清理自动审批被阻，本轮不重试、不绕过。无原Game配对像素、其他factory、完整雾天气、音频或全目标完成声明。

## 2026-10-28实际结果与形成后更正

[0.17.9限定验收报告](ACCEPTANCE-0.17.9.md)记录真实来源和各项原件：完整实施检查点`c28f4bd5fe595d565714dbc12537dac079360dfc`；实际构建、CPU复验／race／GPU使用该提交加当时三件测试dirty，四包类型仅编译使用干净提交。首CPU的三个夹具前提失败保原，仅修正三件新测试，随后原12主CPU与首次race各12主69子通过；唯一GPU的七个控区共567点、一个scene及一次RGBA图像copy通过。公开作者变换／Undo／Redo、同Doc恢复、Save1独立审计、同EXE新PID保存副本冷开Save0及两张根查看的PNG通过，两个自启PID均严格受控停止。

计划形成时对冷门的拒绝描述是实施前事实；本批Game普通入口已实现限定域，Legacy及其余分域保持。独立派生图总22成员含20正文／2内部，20正文为18原内容加两项新模型；Save逻辑Written及正文ByteChanged只有DOO，`(attributes)`内部变化单独审计。实际记录在[根汇总r1](../tmp/r29-native-uv-20261028/root/verification-summary-r1.json)，r1仅更正r0派生秒数的取整，不改原进程日志或重跑。完整Game渲染与KKWE编辑目标未完成，当前状态仍只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。
