# R6 / 0.7.0 普通崖坡预览与低14位高度更新施工计划

2026-10-23。本文件是完整模块的正式设计，供根审定并独立保存；**尚未授权产品实施，未运行本批任何验证，当前产品版本仍为0.6.0，0.7.0仅是本批实施目标。**根保存计划后再一次授权完整白名单施工。API声明、测试名字、静态原指令和独立参考设计均不表示产品或真实画面已经通过。

R5/0.6.0限定普通水模块已独立验收，维护提交`c9a983e1a4863bc14358b97681eb73bda26495e8`；331项SEALED清单SHA256为`1af5505b9ef61088d0e1c8d644221a715ffee4aa2df0b92e4a1ac0fb6d3ce39d`，见[清单](../bin/0.6.0/8f2c711206ac9c8e81130015c032cf2ad3361d30/r5-production-r0/acceptance-manifest-r0.json)。[R5计划](R5-WATER-PLAN.md)、[0.6验收](ACCEPTANCE-0.6.0.md)、0.5/0.4及更早封存均不改。本批不把完整V3或旧GUI动作内seek输入标为完成。

## 1. 冻结范围与作者边界

本批完整实现现存W3E普通cliff/ramp的独立冷预览，以及现有高度工具的完整直接更新链：ground H7/point normal/runtime显示tile、专用崖坡geometry/normal/bounds、ground与cliff shade receiver、水的直接依赖。保原作者7B、原GroundIDs/CliffIDs全N/顺序/重复/尾项与既有保存路由，不生成新层、坡、水或专用崖坡作者工具，不扩G3或纹理拓扑编辑。

初始设计曾要求完全保原作者资格；根现已明确审定本批的窄扩展，以下为当前规则：

| 作者净变化 | 必需资格 | 保留的拒绝门 |
| --- | --- | --- |
| raw low14 height | `heightAllowed/reasons`；完整R6 prepared；实际patch及`NativeVisit ∪ ValueReverse`完整资格闭包全部合格 | 新放行仅干燥、固定拓扑、全部已知消费者的普通cliff/ramp；水岸线/荒芜/active deformation/所有实际special及其height消费者/unknown对象投影、grounded或pathing等仍拒 |
| 既有GroundMaterial | 原`materialAllowed/reasons`完整复杂halo | 不因renderer支持崖坡就解除旧材质门；不热增长/重排原palette |
| mixed height/material | 分别通过两表 | 任一不合格整笔拒绝，不靠Dirty摘要授权限 |
| layer/ramp/CliffIndex/崖variation高位/palette/water字节或其它作者位 | 本批不支持 | 原工具只写low14；不扩保存头/CliffIDs或新Save路由 |

资格检查在完整实际patch与递归relax结果形成后执行，不只核最初刷框。R5原有合法干陆height及对应普通水派生域，水/岸线作者门保持；新dry崖坡门不借机扩大或缩小该域。A低层为旧renderer clear/Undo保留byte4 `0x2F`及byte5 `0x1F`的material净证兼容，**不是C作者blight授权**。原R2 pathing大图绑定门保持，R6大图冷显示不等于新增大图作者资格。

特殊DOO原尾记录是普通producer的直接遮蔽输入，必须准备原字段与真实footprint；本批不画5F2FD0特殊模型。已知footprint或KnownNone不证明该模型height消费者已闭，不能据此授height权限。WPM仅是编辑保存派生，不扩单位导航或游戏模拟。

## 2. 唯一所有者、设计来源与证据层

根只协调、集中验收及串行Git。固定复用新三名GPT-6.1 Sol/max：A `v3_math_sol`、B `v3_render_sol`、C `v3_integration_sol`；不再使用旧组，三人不得派生。跨owner只读协调，产品类型和实现归对应owner。

| owner | 完整交付 |
| --- | --- |
| A | 新`internal/war3/cliff/**`唯一layout/surface/normal/selection/冷变形/seam/merge/热plan/值反向依赖；mdx专用原数组出口；water新增薄桥；editdoc只读has与dry热pathing合同；observe完成回执两hash |
| B | 独立崖坡/receiver/normal GPU适配、native topology/材质/顺序、ground真实发布与runtime目录、持久资源和旧flight、joint Prepare/Capture、空间直接接线、cliff恢复、版本资源和两构建验证脚本 |
| C | CliffTypes严格字段/原palette、存在与选中正文读取、全部源/纹理逻辑对象目录、预算/错误链、special只读适配、app作者双表/完整净证桥/拾取相机/保尾恢复、根元文件与当前文档 |

| 冻结设计/原证索引 | 字节 | SHA256 |
| --- | ---: | --- |
| `tmp/r6-20261023/a-design/ready-r0.md` | 3912 | `c8a7bea3eb61b62061de01f1a0b29472429f6903c70bd87b37d36346c4ae4f3f` |
| `tmp/r6-20261023/a-design/ready-manifest-r0.json` | 5389 | `4de65012e386f4cb9d59b41486e893ee30d376a54339474986c7ae02ac775180` |
| `tmp/r6-20261023/a-design/api-cliff-r0.go.txt` | 13514 | `e83b8b5a351262a6d31831ac00f82b1e7d2bd88ccf80a693e7634b8596922406` |
| `tmp/r6-20261023/a-design/api-mdx-r0.go.txt` | 2703 | `3f2b6726def382d1c519eb3aba8622b3514b40996b677efd65a5b25cea4a562e` |
| `tmp/r6-20261023/a-design/source-index-r0.json` | 20280 | `59720d3bc5ae132bbd65d922aca3f86768dc67310f3718ae675e678db7ebd87b` |
| `tmp/r6-20261023/b-design/ready-r0.md` | 5544 | `7237eaa82c56c8e4f8a3790225d1277dcc12e2c32f640f7fc2552f1a97f9863e` |
| `tmp/r6-20261023/b-design/ready-manifest-r0.json` | 3244 | `47173b82e39333edeabf9dce75df3b1201c8df49622cbde86e37eb3ee2e19987` |
| `tmp/r6-20261023/b-design/api-render-r0.go.txt` | 3814 | `85e1b2a73467718c3527d3d4e269030c3fad32ec857a54dfb247493495d5ee96` |
| `tmp/r6-20261023/b-design/selectors-r0.json` | 20547 | `b853f2674db19630bc5114bd82d61b4a96b48b0395e5b9a9f184773d2ef9c159` |
| `tmp/r6-20261023/b-design/source-inputs-r0.json` | 13873 | `f006a062611d0944d8db13cce780a9551fac705d06d63b3bd20bc3e80e574a28` |
| `tmp/r6-20261023/c-design/c-design-r2.md` | 18944 | `5eca66ab97ae7418b4d426931ae37107ea9cc5c353dae8a529bcf1238eddf3cc` |
| `tmp/r6-20261023/c-design/c-contracts-r1.md` | 8024 | `686ccd7273ccdb32b4e7f345a6c14ce07625a876a8b2c25b13dd3108b544d659` |
| `tmp/r6-20261023/c-design/c-whitelist-r0.json` | 2364 | `bfcbe885b4e778a17e6423fe3e3b58610399f9b80c0907a3e192efd83c42a285` |
| `tmp/r6-20261023/c-design/c-test-mains-r0.json` | 4218 | `4c96bb5847e1e847645f96b9cb08469c3de455ef6b617f392924d58ec425adc5` |
| `tmp/r6-20261023/c-design/c-related-mains-r0.json` | 13408 | `3d291f11c0ac6af3f1b7fd98154b697a4f4e731a9f13db76aaa928fb4141f4f6` |
| `tmp/r6-candidate/new-a-native-closure-r1/math-interface-r0.md` | 21885 | `e3bdf3626992e47c76b19fe2d0f989cae752d06c8aff60a34d0c9d29a12db42b` |
| `tmp/r6-candidate/new-b-native-closure-r0/native-closure-r0.md` | 12192 | `b2d0baff65e6173e2c6446f02d3c4f06e855f7687378e20d90e43d0631ed7de9` |
| `tmp/r6-candidate/new-c-native-closure-r0/native-closure-r0.md` | 4876 | `327311fdba3652a21dede5c4a974f3dd60782afe0cc490c6e2e1912ef2ad52ef` |

同SHA KKWE静态目标为`78b857d6962bb50e8ee7262cf13eef6c455c2cd4026b2adbdb68012f7be1789a`。原指令证据与原始字节优先于旧摘要；本批只按已闭入口采用，不称原D3D8实测。C三串物化闭包、A最终math/packed补证、B模型/stock/draw原叶与本批ground/shade直接旧叶分别绑定来源索引。

根施工前[36项保护](../tmp/r6-20261023/root-coordination/protected-inputs-before-r0.json)SHA256为`132d8a344f148d6b0768bffb4fb27268f564151e55f38c8bec0c2bf26c21bcce`，含30原件与6项R5新封存身份。这是施工前保护，不是R6运行验收。V2 config只允许长度/SHA，不读取内容；原图、V2、研究原件、PE/IDB、FW/libs和gitlinks均不修改。

## 3. C冷资源链与原palette

保持现后台ReadOpenRules/Open/Prepare：地图原包read-only，真实UI/MiscData及war3mapMisc规则先就绪。C即使全图无水也用真实`p.Rules.MaxHeight`和Rules.ID编译GroundDefinition，不能因prepareWater早退而给ramp填1280、最低层15等默认。形变显式Inactive，脚本存在与否不能代判。

C用A `CompileLayout`取得唯一空间核，再适配已解析DOO special原序/TypeID/uint32 Variation/有符号X,Y/footprint尺寸及SHA/KnownNone；不二次解析、不按普通可绘DOO profile丢特殊记录，不新增Seed/作者或special模型。

`PlanSelection`先按全量原GroundIDs/CliffIDs与真实7B计算`RequiredCliffTypes`及四项Fields。C仅为实际读取的palette index准备准确行和字段；未用尾项仍保raw ID，不因无关缺行/坏纹理拒冷Open，不载全模型库。`TerrainArt\CliffTypes.slk`沿现地图整表override，只有成员明确缺失才客户端；没有客户端补单元或混表。SLK复用已实现`Table.Cell`原K元数据，K"123"为合法字符串，K123/KTRUE不当路径；缺列、稀疏省略、显式空、非法类型、坏引号分层。未消费字段不强迫资格，oldID/行序/name/version/InBeta不参与palette索引。

原`4F73D0→4F7110`及直接物化器已闭：

| 字段 | 唯一物化 | 原消费者 |
| --- | --- | --- |
| cliffModelDir | `field\field`，例如`Cliffs\Cliffs` | row+0x128，50A480 |
| rampModelDir | 同式，例如`CliffTrans\CliffTrans` | row+0x22C，50A4D0 |
| texDir/texFile | `texDir\texFile.blp` | row+0x24，50A420；无MainTileset/CliffID前缀 |
| groundTile/upperTile | tagged`CliffTileField{Kind,ID,Raw}` | 仅按Fields实际消费；`_`/`NOTH`→Nothing为本批明确V3输入兼容，四字ID原样，不伪FourCC或冒已闭原getter |

`WESTRING_`保持typed unresolved及用户可见诊断，本批不伪路径或猜本地化挂载；当前36标准行目录不命中不等于完整自定义域已完成。TexturePath仅选中源实际引用replaceable11时才严格验证/读取，不提前强迫无关替代图。

`BeginSelection/AdvanceSelection`每步最多一probe。普通key为TL/TR/BR/BL相对最小层键，路径`Doodads\Terrain\<物化stem><key><variant>.mdl`；variant从0连续最多4，各号.mdl缺才探.mdx，首个双缺即停止，盘variation `% count`，不跨孔/向下找。ramp按原16模式/原四角/R→L键及固定0；不以整个CliffTrans库C/X文件名限制reachable ABHL producer。C只执行I/O与回Present/Missing，不复制数学或将parse成功当存在。

地图存在性由A新增`Document.HasOriginalMember`受原readMu/dead/name规则保护；originalReader必需接口不改，私有optional has缺失typed unsupported，不Read正文/改LRU。C新增`Client.HasSource(name)(bool,string,error)`保客户端归档优先序、真实named existence与错误，存在错误不能变false或换归档。存在收据没有正文SHA。

## 4. 唯一选中正文、专用MDX与纹理

存在计数严格原.mdl→.mdx；已选请求的正文读取才采用必要V2补充：同stem MDX优先，只有明确缺失才原MDL。V2 `internal/terrain/model_resource.go:23–45`（3846B，SHA256 `54ae59a4b5605f6284afdaece221194c32db755d235d417ed00c8cbf799dca0e`）原三候选首次Read成功使第三解析路径不可达，不复制不可达parse fallback。V3明确分派裁决：实际.mdx只按MDX；实际.mdl开头精确`MDLX`按MDX，否则按现严格MDL文本桥。**先选一份正文再按魔数/扩展分派；解析失败即报错，不换parser、资源、变体或归档。**source extension、dispatched format、SourceVersion、实际原SHA分别保留，不以规范MDL编码SHA冒原正文。

A `CompileTerrainSource`在Classic GEOS发布筛选及repairNormals之前分流共享结构reader，保全部源GEOS、VRTC、原NRMS、UVSets、MTLS全静态layer/TextureID/CoordID、TEXS和原PTYP/PCNT/PVTX顺序。缺/非有限NRMS返回typed fault，有限零normal保值；不造BONE、Stand、普通Classic过滤后的伪源或tri展开。Classic原发布/normal修复/noBONE+HANIM unsupported不放宽。PTYP4→native3、PTYP5→native4，其它→native0；PCNT按段切原u16索引，层与GEOS保持顺序。该专用回调不采layer alpha、KMTA/KMTF/TXAN/visibility或普通动态可达集，静态未消费字段不无依据拒资源。

MDL bridge前以不分配token计数及保守上界预留词法树/字符串/规范输出/专用定义，不能先make后查预算。源Definition immutable，Info保CompilerABI1/原SourceSHA/格式/原SourceVersion/精确保留量；Export为自有深副本，A State不retain作者Points/Patch。

C为每个ModelID的全部TextureRequirements准备完整静态闭包，ModelID按(typeIndex,path,替换域)区分，同原正文Definition可共享，不同replaceable11绑定不合并。源TEXS非空走generic TGA→BLP，flags0x0E；只对实际ID11作类型替换，未命中层保原对象。类型替代flags严格`((paletteIndex & 0xFFFFFFD0)^1)|0x10`，当前0..14域0x11。源路径空/构造全部NULL才stock2；归档坏读、选中对象后置像素/mip坏立即失败，不丢层/换对象。TGA头构造NULL与后置坏像素不是同一层。

| stock/用途 | 原ARGB / RGBA | 尺寸 | 完整NativeFlags | 适用域 |
| --- | --- | --- | --- | --- |
| 0/档3 | FF000000 / (0,0,0,255) | 8×8 | FF000001 | 真实runtime ground index越count；显式GroundFallback，SamplingNativeGroundSingleLevel，不造GroundID |
| 2/档3 | FFFF0000 / (255,0,0,255) | 8×8 | FFFF0001 | 专用模型/类型构造NULL |
| 12/档3 | FF8080FF / (128,128,255,255) | 8×8 | FF8080C1 | A DebugNormals真开启时的辅助线 |

stock保真实纯色像素/来源及全word，不写1冒原flags，不经图像NoAlpha分支，不套R5水NULL像素。`SamplingNativeCliff`仅加旧枚举末尾：native mode0 nearest，其余linear，mode3 mip-linear，wrap U/V bit2/3；mode≤1或bit4只上传level0，否则完整合法链，不放宽其它sampling旧门。正常runtime ground仍沿地表原profile。

纹理保BLP cap512/质量2选中真实源级及原连续mip，TGA保原尺寸、连续外挂后首缺才整数生成；坏外挂必须验证并报错，不能以生成掩盖。24bpp/alpha8仅派生输入修正。必要V2低层补充只限原格式与级来源，`model_texture_source.go` SHA256 `b5c3048f84c0b4e92dc677e99657408d6cb3492f9428ef138512ee81108dc774`、`model_texture_policy.go` SHA256 `c37ca71f329ca95e2aaf9c0765b57ec3e53860060caf57ea19018923b411adbd`；不复制旧应用链。每级actual source/level/kind/SHA入目录，不重采样/截级。

`TextureObjectKey`是本冷目录显式逻辑对象身份，按locator、实际来源SHA、full flags、profile intern；stock按ID/档共享。这是V3所有权裁决，不冒裸pointer/cache观测。相同RGBA可共享物理Texture AssetKey，不能自动合逻辑key；A merge/B相邻ground组只比该key。恢复核完整object表/顺序。错误链保stage/字段/类型/探针attempt/requested/selected/归档/实际SHA及Unwrap，errors.As到read/mdx/cliff/budget故障；读不到bytes不伪SHA，候选失败不留半Prepared。

## 5. A唯一空间、surface与显示发布

`CompileLayout`按5B07C0原完整packed算术逐实际点算XY，不独立mask Y或新增InverseExact9拒图。NativeOrigin取首packed点解码；AuthorOrigin保作者元信息。根明确安全导入保原7B/实际index，不重放原低18位目的覆盖与高index污染water；大图不声称原进程内存等价。非有限、原_ftol不可证明域或checked溢出typed拒绝，不能以>512新一律拒绝回退R5已接纳范围。

`GroundStamp={DocumentID,冷ReadOriginalMember(war3map.w3e)实际原成员SHA,真实authorRevision}`。SourceSHA不随编辑改变，不用archive BaseSHA或每笔重序列化全图。对象net事务可仅同步rev而几何共享，真正Noop不推进。B无doc独立旧夹具仅可用明确synthetic source hash，不能冒真实原成员。

| 直接消费者 | 唯一空间与值来源 |
| --- | --- |
| ground/water静态XY | 实际PointXY；ground Z为原H7(actual record,7)，R5GroundHeight/WaterCorner原输入域不变 |
| normal | 原571CE0缺端初值/ramp分支/packed跨度/signed zero/不对称FST32；不复制到B |
| 专用崖坡变形 | A NativeOrigin、NativeCell/ID18 alias四角和原矩阵；不再加作者Center平移 |
| Object LUT | A ObjectCell，NativeOrigin减64/magic65536/short及边界字段；物件绝对world不平移 |
| 固定bshd投影 | NativeOrigin及既有独立_ftol投影；checkpoint纳LayoutKey，不借ObjectCell |
| shade ground UV | 逻辑corner/实际partial chunk tile宽高，倒数先FST32；scale .9375/bias .0390625 |
| shade cliff UV | finalXY−NativeChunkBase乘已存reciprocalSpan、同scale/bias；本批512/512为显式V3四tileprofile，非821DEC/E8现场读回 |
| active footprint | NativeChunkBase连续full4tile±128与原H7+type0静态水Z；不换folded geometry tight bounds或wave AABB |
| GUI/相机groundHeight | 同applied State实际发布SurfaceTriangle命中；Cell/triangle/重心经AuthorBrushPoint回作者坐标 |

runtime显示分三层：5804E0写最终byte高nibble；62D900只有E回退作者低4，F仍15；62D9A0仅index>=runtimeCount用stock0。完整allocated index16写code0后实际读runtime0，14/E回退author、15/F实际读15或stock0；完整allocation仅诊断，不绕截位绑full16资源。GroundIDs/CliffIDs保存不增长。

`State.GroundCell`是57E210唯一整格发布门：special运行bit3、ramp 5A7D70→5A8650、无ramp四角layer差分别判断skip；E/F本身不隐藏。对发布格A给62D6D0实际index排序/去重、Ordinal/CornerMask/Variation。B ground/ground receiver和C SurfaceTriangle/BVH统一消费此结果；隐藏格NoSurface，不能纹理alpha或DisplayKind猜面。RuntimeGround按A完整原索引/重复准备，独立于作者InitialScene.Ground；RuntimeGroundObjects严格同长同index，决定相邻逻辑对象分组；只实际需要时建stock0 GroundFallback。

## 6. 冷几何、profile和完整热读计划

冷chunk跨图采用V3 row-major profile，chunk内部保原X外/Y内及slot/GEOS/node/layer/primitive原序；不冒原相机驻留加载序。源定义只读共享，各slot深复制base/current/normal/UV/材质绑定；53A540 move与539AF0 clone分开。

57EEC0按原float32初始化角/平移，R*M行向量矩阵与1−cos先FST32；Z矩阵项不强写1。冷rotateNormals=1，热0并保已有normal，后原角点门可重写；57F0C0保NativeCell/ID18 alias格原点、flags4与normal真实读、u/v容差/距边<4/epsilon2^-22。原不安全/非有限输入typed预检，不伪up normal。ColdSeam按左/下/距离平方≤4及原求和归一顺序，热不重跑。

默认几何profile为`ColdSeam=true,EditorTerrainMode=1,MergeFlag5未绑定且不消费,DebugNormals=false,CliffReceiverSpan=(512,512)`；Mode1是明确V3编辑预览选择，不冒820000现场值。Mode0才消费4D5CC0(5)，缺绑定typed unsupported，Known false/true两门完整实现/独立合同，不永久删除merge。许可合批保不合批slot在前/combined尾、逻辑对象/topology首遇序、rebased base与current/normal区别；原u16溢出前置拒绝，不悄改数学。原strip连接/奇偶/退化索引保留，不展开或插现代restart。DebugNormals由A唯一产2N端点/长度32/原索引/常量normal与UV，B不另normalize。

数值采用明确理想RNE64参考、原表达式与float32落点/signed zero；sin/cos对实际float32角以独立高精度区间固定同一舍入值。不能称未知原机FPCW、CPU FSIN/FCOS内部近似逐bit相同；不以普通float64/FMA重排替代。现场FPCW/原共享rand/现场开关是后续独立域。

冷编译同时构建cold及未来hot rebased XY的实际读计划。`State.HeightDependencies().Query(orderedActualPointIDs)`不读GPU/资源/7B，给NativeVisits/ReverseVisits/Execution及QualificationPoints/Cells/Chunks。NativeVisit保持608AC0→572800 packedXY±129四探针及首次去重序，执行完整4tile chunk/全部slot/顶点热语义；ValueReverse补真实raw/H7/normal/alias远端值消费者，稳定chunk ID追加。这是根审定V3一致性决定，不称原KKWE全局逆索引。全chunk角点normal原写语义保留，值不变normal不无谓递归全图，但资格闭包含原实际读写全部域。

`HeightUpdate`完整Before/After7B、dup/范围/身份净证后只COW受影响页/目录，先候选point normal再专用消费者，返回HeightPatch及ChangedSurfaceCells/DisplayDelta。纯material不跑height数学；热不重选择/资源I/O/整图seam。派生内容树仅rehash局部及固定深度祖先，DerivedKey不混纯authorRevision，StateKey另绑Stamp。OwnedBytes是完整候选量，CopiedBytes才是实际COW复制量。

## 7. B draw、地表分组与独立shade receiver

B用A ExportChunks(Touched)组每node/material的final position/normal/所选UV成108B StandardVertex，原u16仅零扩展GPU uint32，保源层/primitive及native triangleStrip/point/line语义；不能让Classic enum只有0..3限制专用Gx4。点大小1/线宽1显式，WC3→宿主XZY只一次。

专用实体descriptor严格`[disableMask0,stage0=1,stage1=0,texture0,texture1=0,nativeBlend2]`。draw profile为KKWEEditorD3D8/baseFlags0x7F/MaterialARGB FFFFFFFF/DNCPreview。有效flags按base&~disable，LEQUAL/Z-write1/back-cull/CWfront、RGB与alpha均SRCALPHA/INVSRCALPHA，alpha GEQUAL byte4。不能套普通Classic Filter2的关Z-write。shader直接消费final world/normal/UV，无骨/world/cofactor或额外normalize；材质RGB先乘原光系数再clamp、alpha保packed值，随后纹理/fog/blend。

ground真实发布按A GroundCell最终index/ordinal，保原24B comparator逻辑字段/byte序和相邻TextureObjectKey分组；首个实际已发布group blend0，其余2，不能palette==0当首组。规范padding0/逻辑token是明确V3适配，不冒原堆地址/padding。该直接修正用于产品全部路径，旧错误夹具按原叶纠正，不保bug当legacy。

pass顺序ground→专用cliff/每实体后可选normal→ground shade及cliff shade→原模型/共同water队列。地面/旧ground-shade保持现visible(chunk.box,VP)，专用cliff用原连续terrain active footprint，不能合成一个集合或tight bounds取代。原5624A0 shade先ground，再每slot/node原primitive一次，final position/normal与Node.ShadeUV独立于material；多层不重复叠影、0-layer node不能漏receiver。cliff receiver复用两新cliff shader/native topology/disable0 blend2，不能塞固定triList旧ground-shade pipeline。现chunk shade image不新增C I/O或烘作者色。

两新shader复用未改frame.glsl的672B Frame布局和同packet uniform页，uniform binding0/image binding1、StandardVertex=true。32B push为8个little-endian word：effectiveFlags、MaterialARGB、stage0=1、stage1=0、nativeBlend=2、alphaRef=4、normalAux(实体0/辅助线1)、reserved0；句柄经binding，不把GPU Ref塞push。全局LightingEnabled=false先清有效bit0，Fog=None独立override；未知profile/未定义flag位typed拒绝。正常局部geometry key只含本chunk最终正文/源序/拓扑/逻辑绑定及后端ABI，不把全图StateKey/revision混入而迫无关Ref重建。

本批灯仅显式CliffLightingDNCPreview接既有Ambient/Directional，LocalPoolUnbound/AnchorGlobalsUnbound显著公开；实际非空point/spot池而无完整绑定typed unsupported，不能少灯后冒成功。5E5590→697180真实每层8槽与823204/823208 anchor初始化仍留完整路线；未知anchor不填0冒值，DNC域未消费。现场Fog/全局MaterialARGB等初始化兼容值与已观测现场值分层。

## 8. app净证、拾取与热交互

app先逐7B净证归类`TerrainChangeHeightLow14`/`TerrainChangeGroundMaterial`，每个Dirty字段明确映射，不强转A/B整数mask；CPU Pathing剥离，Shoreline只有policy已证无实际consumer才剥离，未知变化拒绝。B再复核声明/Before/范围，Dirty不是可信精确失效集合，无空epoch。现共同Supported统计保旧口径，新HeightSupportedCells/HeightRejected/HeightSupportedExamples单列，现高度工具用height表、纹理用material表，无新GUI工具。

`Renderer.TerrainState()`只同步owner返回当前applied State.Clone(O(1))，失败仍旧版。C在Open/成功Apply/同Doc恢复接纳的同mirror边界保留view，不从Prepared冷State冒当前热几何，mousemove不调用owner/clone大数组。冷建确定性BVH只含真实Visible ground三角；同world多fold格按最近hit/稳定CellID+triangle破同距，携PointIDs/重心，经A AuthorBrushPoint回作者世界。禁止world除128或NativeCell当GUI逆映射。专用墙/坡模型不新增作者mesh拾取；相邻实际发布ground原刷域/relax可影响合格崖坡点。

C在Apply前以当前依赖Query.SurfaceCells预留有界BVH候选并完成可失败预检，B成功后取同版State，仅在预留无失败发布段更新相关Z/bounds和树祖先、远端alias消费者，复用未变leaf，材质只换stamp。B内部独用HeightPatch.ChangedSurfaceCells，C不声称从error-only Apply拿到私有patch。groundHeight/camera Fit读同实际surface view；作者对象绝对world与同Doc camera保持。非对齐/折返/Western域均独立合同，不每mousemove扫描整图或每height复制大数组。

## 9. 三层失败、同Doc恢复与完成回执

| 层 | 失败处理 |
| --- | --- |
| 作者之前 | 现资格、实际完整patch闭包、输入与四槽容量预留失败先拒，作者/历史不变 |
| 私有冷/数学/GPU候选 | 任一失败不发布该候选的部分目录、state/Ref/统计/ready；旧accepted保持。冷候选失败不替换旧Doc |
| 作者已提交之后 | 桥/Apply/GPU失败保作者与历史、完整有序tail及背压；不回滚作者、不丢尾、不把旧画面标新revision，不造跨CPU/GPU事务 |

初次owner/GPU创建前准备shadow/model/cliff完整CPU冷base。cliff checkpoint内含immutable A State.Clone、目录/profile/object/layout/Doc/base身份及同base canonical7B自有副本；仅New/低频Export复制整base，热Apply不导出全图，A State仍不持第二mutable作者7B。三checkpoint须同Doc/base，携同一完整tail；Open私有候选逐笔核Before/连续性/完整base，并最终逐7B等于fresh最终作者Terrain。不能把tail终点当base或只留Job摘要。

恢复保现有hot normal/cold-hot读plan/phase/历史/camera，不从最终7B重cold seam；目录/源ABI/原palette/object表/format+SHA/runtime ground/profile漂移、tail丢失/重放/跨Doc或预算失败全部拒，可原样重试。renderer新指针完整成功后才换C mirror/surface view；作者ahead时旧view保旧rev并背压。固定bshd counts/原贴图与Object LUT XY/Boundary不随low14重盖，receiver几何必须变；未知grounded等仍由作者门拒。

Apply的地面/崖/receiver/water/必要shadow候选一次完整接纳；随后Prepare model/cliff/ground/water联合成功才发布ready/sample/hash、phase与R4cache变更。GPU候选失败只退休候选，旧packet页/uniform/push/uploads/Ref原样；真实flight/RetainSceneFrame lease结束才退物理资源，至少3真实flight门。不新增时钟或第二epoch。

Receipt新增CliffSampleHash/TerrainDerivedHash（后者对应State.Info.DerivedKey），均由完成packet冻结。observe PNG JSON/header/file/cache只转抄本CaptureResult实际Receipt，禁止latest/current/请求身份冒完成。无已准备/完成scene的零域与已准备0 slot场景必须区别：生产始终有Cliffs.State，即使无独立cliff slot仍有真实DerivedKey及规范空draw目录hash；观察层不能按slot数自行归零。保R5 WaterSampleHash/serial/phase语义、completion+present双门和旧GUI seek未验项。

## 10. 唯一预算与分配前置

| 账本 | 固定上限与计费 |
| --- | --- |
| ColdCatalogBytes | `cliff.CatalogBudgetBytes=256<<20`；实际目录/存在账本、唯一immutable模型源、唯一RGBA完整级、C冷BVH；共享opaque只计一次 |
| InstanceBytes | `cliff.InstanceBudgetBytes=512<<20`；A slot base/current/normal、每层UV/u16索引、slot/node/layer/primitive目录和cold/hot/reverse计划、A本次自有Export副本及完整候选B interleave/index声明 |

统一checked uint64公式：

```text
Cost.OwnedBytes + Cost.ExportBytes
 + 108 × (LayerVertexCount + ReceiverVertexCount + NormalLineVertexCount)
 +   4 × (IndexCount + ReceiverIndexCount + NormalLineIndexCount)
 ≤ cliff.InstanceBudgetBytes
```

108为27个float32的FW StandardVertex，4为GPU u32 index。receiver/normal分别计一次；GPU候选按全体当前资源累计加减Touched，不能只计新Touched漏余项，也不把Owned/Export各给512MiB。C逐资源传剩余额度到MDX limits和每级decode，所有make/clone/export/decode/生成/register之前检查尺寸、乘加/host int/u16并预留；重复1×1尾仍先临时预留验证再归还。超限完整组拒，禁止截slot/layer/mip、缩放或降stock。小注入预算/步骤计数验证前置，不做256/512MiB大分配。

这两本是声明逻辑预算，不是压缩输入、总heap/RSS、全部显存、旧flight重叠或瞬时峰值保证；低频checkpoint/旧flight寿命按实际所有权另报。CliffFrameStats是本Prepare逻辑消费，CliffUpdateStats是上次成功Apply工作，不冒实际GPU draw数、上传字节或FPS。

## 11. 预登记合同与集中验证

| 包 | CPU与race各自主数 | skip |
| --- | ---: | ---: |
| `./internal/war3/cliff` | 17 | 0 |
| `./internal/war3/mdx` | 9 | 0 |
| `./internal/war3/water` | 7 | 0 |
| `./internal/editdoc` | 2 | 0 |
| `./internal/observe` | 3 | 0 |
| `./internal/gamedata` | 1 | 0 |
| `./internal/sceneimport` | 26 | 0 |
| `./internal/app` | 38 | 0 |
| `./internal/render` | 55 | 0 |

57个新增主（A24/B11/C22）加101个直接旧主（A14/B44/C43），CPU及race各158主、9包，skip必须0。唯一实际GPU`TestR6CliffActualVulkanCompositeAndLifetime`另计。准确包/主名完整列在附录；目前只是计划，不表示源中已声明或执行。脚本每包先核实际唯一声明全命中，再exact selector、`-json -count=1`，保原stdout/stderr/exitCode/主子结尾、编译未到测试阶段及来源前后守卫。只测改动与直接依赖，不跑旧全仓/FW、水未改phase/LUT、旧对象全矩阵、普通FPS/ABBA或benchmark。

A独立参考不调被测生产PointXY/normal/matrix/merge/HeightUpdate产expected：packed有理/整数原writer；原surface/normal落点；独立高精度矩阵证书；原冷seam/merge/strip连接；cold∪future-hot不同XY、NativeVisit与值reverse分别独立；完整4tile角点normal、COW/checkpoint。C用手写K类型/原路径/真实存在与Read计数、坏选中正文、静态全层不同CoordID、stock完整字节、预算步骤0次和旧state不污染。B从真实专用源→A→生产Renderer，不能用伪opaque State绕核心或以fake当GPU。

dry热pathing新增唯一独立reference：固定拓扑dry raw14相对已绑定冷派生基线，逐完整grid六terrain bits/四层及counts/selector3不变，覆盖真实原height工具/松弛/UndoRedo/失败与物化WPM；reference不能调用生产分类来生成期望，并用wet阈值/layer/ramp反例证明非硬写常量。原R2 pathing生产不改。PathingTouched单调，原手工WPM可与冷基线不同，首次SaveAs可能替换，不能审成原WPM byte恒等。

GPU第一轮前固定fixture字节SHA/真实source、原primitive/UV/push/phase、相机/视口/手写几何normal、固定内点/光雾/边带/设备与shader SHA。单层每通道≤1 code、双层≤2、独立投影边带最多2px；alpha/通道/descriptor/顺序/Ref/hash/票据exact。不得从首次readback反推期望、事后增容差/删点或扩边带。至少真Vulkan/生产Open Apply Prepare Capture/readback、三flight、晚段真实分配失败/绑定失败、joint回滚、同Doc热恢复；无GPU或任一skip整门失败。

预定控例含tri/strip/point/normal、全层UV的二维非对称图与V-only区别、0x11/0x0E sampler、alpha3/4和blend2写Z遮挡、非单位normal不额外normalize、材质先乘光再clamp、E/F/stock0/无palette0首实际group、ground/cliff shade的partial UV、0-layer receiver与多layer不重复影、水直接依赖及旧packet所有权。独立数值/容差和故障反证完整保留B预登记附件，不拿V3实际Vulkan当KKWE D3D8像素oracle。

## 12. 真实窗口、暖height与唯一保存审计

根沿选定Western原图只读、同SHA EXE完成：普通cliff/ramp真实ROI及原ground/水直接对照；新dry资格从实际发布ground命中的GUI原height工具与既有API仅改low14，等匹配新revision/completion+present+PNG，核geometry/normal/bounds/receiver/水直接链。若无可达合法点须记具体消费者阻断，不能人工直调renderer冒作者入口通过。

**事前固定cold/hot期望：**作者Undo/Redo完整7B及保存写集必须精确；cold seam→hot normal原链可使Undo回同7B而不回首次cold像素。按独立cold/hot参考验实际差异，禁止重跑cold seam凑PNG或失败后放宽。sameDoc恢复必须保现有hot State/同条件PNG；新PID只核保存作者数据对应cold态，不要求等旧hot PNG。模型clock/水phase等按同状态控制，不用额外暂停掩盖漂移。

真实暖height保现有分阶段回执、外部Stopwatch边界与NativeVisits/ReverseVisits/Touched/CopiedBytes/GeometryCreated/Reused/Retired，以核是否局部更新；不新增计时端点。API入队→frame/截图外部观察含HTTP/轮询/截图，不当鼠标到光子、纯CPU/GPU或FPS；冷Open/同Doc冷恢复单列，不混一个“快”结论。

本域只新增一次SaveAs到bin全新副本：独立审W3E仅实际low14写集、全部其余7B/头/原palette保持；完整selector3 WPM对独立预先冻结期望、非写集成员/前缀/资源保护保持，再同EXE新PID重开核对应cold态。原手工WPM初次物化允许按现策略不同，PathingTouched不回退；不重跑旧对象/整保存矩阵。清理临时作者变化、正常exit/crash/窗口与36项原件后置保护均分证据登记。

## 13. 全批施工、受控静态资产与提交顺序

1. 根审定并独立提交本计划/当前入口文档；产品仍0.6.0。之后根另授权本批所有精确白名单，A/B/C一次完成源码、全部合同与GLSL，不逐小改跑验证。
2. 各owner完整源码READY附每文件长度/SHA/实际声明。根在`bin/0.7.0/shaders/<唯一运行>/`集中生成两新shader并spirv-val，保存工具/原件/输出身份；B仅将根指定同字节已验SPV导入两个固定go:embed输入，不新造overlay/staging架构、不重编未改旧shader。受控SPV完整后根保存开发来源。
3. 根集中CPU→race→唯一必要实际GPU，完整收集失败；A/B/C一次完成必要修复再集中直接复验，失败原件与来源保留。不能以名字存在、fake或源码自洽代相应门。
4. 同来源0.7.0生产构建/CLI及PE版本检查→真实Western上述新域/暖height/UndoRedo/同Doc hot恢复→一次保存独立审计/同EXE新PID→清理退出/原件保护。
5. 根独立保存限定验收报告与提交，再封存bin清单。当前不预填未来产品SHA/运行通过数/验收commit/manifest SHA，不覆盖旧产物、不push/tag或改写历史。

## 14. 本批以外仍需完成的V3域

原局部灯池/最多8槽排序与anchor globals、现场FPCW和CPU三角近似/调试及编辑开关绑定、共享rand生命周期、完整WESTRING挂载与自定义资源、5F2FD0特殊模型/完整覆盖、G3/层坡水荒芜作者工具、岸浪/完整FX/附件/灯及全部环境等继续总路线。本批显式profile与typed未覆盖不是永久删效果，更不等于全V3完成。旧GUI动作内seek输入仍未验，API不能代替。

## 15. 精确施工白名单

以下只在根另行实施授权后生效；未列路径不暗扩。A43+B39+C31共113个产品/合同/静态输入路径，正式当前文档另6项。源码或公有签名确需新路径时先报告根，不跨owner代写。R5封存计划/报告和所有旧封存不在本批写集。

### A：新增38路径

```text
internal/war3/cliff/types.go
internal/war3/cliff/numeric.go
internal/war3/cliff/layout.go
internal/war3/cliff/surface.go
internal/war3/cliff/ground_publication.go
internal/war3/cliff/selection.go
internal/war3/cliff/source.go
internal/war3/cliff/cold.go
internal/war3/cliff/matrix.go
internal/war3/cliff/merge.go
internal/war3/cliff/seam.go
internal/war3/cliff/height.go
internal/war3/cliff/dependencies.go
internal/war3/cliff/state.go
internal/war3/cliff/export.go
internal/war3/cliff/normal_lines.go
internal/war3/cliff/receiver.go
internal/war3/cliff/cost.go
internal/war3/cliff/layout_test.go
internal/war3/cliff/surface_reference_test.go
internal/war3/cliff/selection_test.go
internal/war3/cliff/source_test.go
internal/war3/cliff/cold_reference_test.go
internal/war3/cliff/height_reference_test.go
internal/war3/cliff/state_test.go
internal/war3/cliff/normal_lines_test.go
internal/war3/cliff/receiver_test.go
internal/war3/cliff/cost_test.go
internal/war3/cliff/reference_test.go
internal/war3/cliff/testdata/native-reference-r0.json
internal/war3/mdx/terrain_source.go
internal/war3/mdx/terrain_source_types.go
internal/war3/mdx/terrain_source_test.go
internal/war3/water/ground_cliff.go
internal/war3/water/ground_cliff_test.go
internal/editdoc/member_exists.go
internal/editdoc/member_exists_test.go
internal/editdoc/r6_height_pathing_test.go
```

### A：修改5路径

```text
internal/war3/mdx/mdx.go
internal/war3/mdx/mdl.go
internal/observe/types.go
internal/observe/png.go
internal/observe/png_test.go
```

### B：修改16产品/构建路径

```text
internal/render/types.go
internal/render/renderer.go
internal/render/resources.go
internal/render/frame.go
internal/render/model_sample.go
internal/render/model_pages.go
internal/render/terrain.go
internal/render/terrain_normal.go
internal/render/terrain_shade.go
internal/render/shadow_bitmap.go
internal/render/terrain_profile.go
internal/render/water.go
internal/render/water_color.go
build/windows/version.rc
scripts/build.ps1
scripts/verify-related.ps1
```

### B：新增8产品/GLSL路径

```text
internal/render/cliff_types.go
internal/render/cliff.go
internal/render/cliff_frame.go
internal/render/cliff_material.go
internal/render/cliff_recovery.go
internal/render/terrain_derived.go
internal/render/assets/cliff.vert
internal/render/assets/cliff.frag
```

### B：根统一生成并校验后同字节导入2静态输入

```text
internal/render/assets/cliff.vert.spv
internal/render/assets/cliff.frag.spv
```

### B：新增8合同路径

```text
internal/render/cliff_test.go
internal/render/cliff_order_test.go
internal/render/cliff_height_test.go
internal/render/cliff_lifecycle_test.go
internal/render/cliff_material_test.go
internal/render/terrain_derived_test.go
internal/render/cliff_reference_test.go
internal/render/renderer_r6_gpu_test.go
```

### B：维护5直接旧合同路径

```text
internal/render/terrain_profile_test.go
internal/render/terrain_test.go
internal/render/terrain_shade_test.go
internal/render/terrain_normal_test.go
internal/render/terrain_material_patch_test.go
```

### C：新增22产品/合同路径

```text
internal/sceneimport/cliff_catalog.go
internal/sceneimport/cliff_catalog_test.go
internal/sceneimport/cliff_selection.go
internal/sceneimport/cliff_selection_test.go
internal/sceneimport/cliff_resources.go
internal/sceneimport/cliff_resources_test.go
internal/sceneimport/cliff_textures.go
internal/sceneimport/cliff_textures_test.go
internal/sceneimport/cliff_texture_levels.go
internal/sceneimport/cliff_budget.go
internal/sceneimport/cliff_budget_test.go
internal/sceneimport/cliff_capabilities_test.go
internal/sceneimport/cliff_special.go
internal/sceneimport/cliff_special_test.go
internal/gamedata/member_presence.go
internal/gamedata/member_presence_test.go
internal/app/terrain_changes.go
internal/app/terrain_changes_test.go
internal/app/cliff_recovery.go
internal/app/cliff_recovery_test.go
internal/app/terrain_space.go
internal/app/terrain_space_test.go
```

### C：修改9路径

```text
internal/sceneimport/import.go
internal/sceneimport/resources.go
internal/sceneimport/capabilities.go
internal/app/controller.go
internal/app/deltas.go
internal/app/recovery.go
internal/app/types.go
internal/app/camera.go
internal/app/input.go
```

### 本次正式文档新增1项

```text
docs/R6-CLIFF-RAMP-PLAN.md
```

### 本次当前文档修改5项

```text
AGENTS.md
README.md
docs/CONSTRUCTION-PLAN.md
docs/INTERFACES.md
docs/PROTOCOL-AND-EVIDENCE.md
```

A的editdoc仅新只读has及新合同，不改document.go、required originalReader、作者/保存/pathing/brush生产。water只新增桥，原ground.go/types.go/ground_test.go冻结。B不改renderer_test.go共享fake；C无cmd/nativehost或共享slk/mpq/texture修改必要，不顺带扩大。Version/PE/脚本0.7.0只在另获产品实施授权后统一。

## 16. 精确CPU/race与唯一GPU主名

### `./internal/war3/cliff`：17主

```text
TestR6PackedGridWriterReference
TestR6GroundSurfaceNormalReference
TestR6GroundPublicationReference
TestR6AuthorBrushSurfaceReference
TestR6CliffSelectionReference
TestR6CliffSelectionPresenceMachine
TestR6CliffSourceBindingIdentity
TestR6CliffColdMatrixReference
TestR6CliffColdSeamAndMergeReference
TestR6CliffHeightNativeAndValueReverseReference
TestR6CliffHeightColdHotReadPlanReference
TestR6CliffHeightWholeChunkNormalReference
TestR6CliffHeightCOWFailureAndCheckpoint
TestR6CliffHeightMaterialAndStampCompatibility
TestR6CliffDebugNormalLineReference
TestR6CliffGroundAndNodeReceiverReference
TestR6CliffCapacityBeforeAllocation
```

### `./internal/war3/mdx`：9主

```text
TestR6TerrainSourceKeepsRawGeosetsAndLayers
TestR6TerrainSourceNormalFaultAndClassicIsolation
TestR6TerrainSourceFormatAndBudget
TestR3ClassicDefinitionColdOwnershipAndAllLayers
TestR3ClassicDefinitionBinarySourceOwnership
TestR3ClassicDefinitionMDLAndLegacyReadAPI
TestR3ClassicDefinitionRejectsBadBindingsAndClassifiesUnsupported
TestR3ClassicDefinitionGNDX255AndAllGroups
TestR3ClassicDefinitionGroupBoundsAndSourceNormalSafety
```

### `./internal/war3/water`：7主

```text
TestR6GroundCliffBridgeKeepsFrozenReadDomains
TestR5WaterGroundStaticAndStrictWet
TestR5WaterGroundRampReferenceAndBorders
TestR5WaterGroundRampOrientationLeaf
TestR5WaterGroundPatchFreezeAndInputFailures
TestR5WaterGroundLow18Coordinates
TestR5WaterGroundLow18NestedOrientation
```

### `./internal/editdoc`：2主

```text
TestR6OriginalMemberPresenceIsReadOnly
TestR6DryCliffRampHeightPathingHotReference
```

### `./internal/observe`：3主

```text
TestR6CliffPNGReceiptUsesCompletedHashes
TestR5WaterPNGReceiptUsesCompletedHash
TestObservePNGHTTPFileAndLease
```

### `./internal/gamedata`：1主

```text
TestR6GameDataPresenceKeepsArchiveOrderAndErrors
```

### `./internal/sceneimport`：26主

```text
TestR6SceneImportCliffRowsPreservePaletteAndTypedFields
TestR6SceneImportCliffDirectoryStemsAndUnresolvedLocalization
TestR6SceneImportCliffProbesPreservePresenceOrderAndHoles
TestR6SceneImportCliffSelectedBodyKeepsFormatAndBadRead
TestR6SceneImportCliffMDLDispatchUsesInitialMagicWithoutParseFallback
TestR6SceneImportCliffSpecialOverlayKeepsRawRecordsAndKnownFootprints
TestR6SceneImportCliffRawSourcesKeepAllStaticLayers
TestR6SceneImportCliffTextureProfilesAndStockRemainDistinct
TestR6SceneImportCliffTextureConstructionAndPostDecodeStayDistinct
TestR6SceneImportCliffOriginalMipsAndSourcesRemainWhole
TestR6SceneImportCliffBudgetPrecedesDecodeCloneAndRegister
TestR6SceneImportCliffNextResourceOverBudgetIsAtomic
TestR6SceneImportCliffErrorsKeepTypedSourceChain
TestR6SceneImportCliffHeightPolicyKeepsMaterialAndUnsafeConsumersBlocked
TestSceneImportNativeGroundSelectionAndSamplerIdentity
TestSceneImportNativeGroundTGAUsesOriginalSizeAndFormatOrder
TestSceneImportPolicyHolderAndPartialCoverageAreHonest
TestSceneImportPlacementEligibilityDoesNotTreatUnknownAsNone
TestSceneImportShadowPolicyBoundsUseActualBitmapAnchor
TestR2SceneImportTextureWeightsAndPolicyDoNotWeakenOtherConsumers
TestR2SceneImportColdRulesCoverFullPaletteAndNonDrawableShadows
TestR2SceneImportFootprintFormatAndMapReadFailuresStayDistinct
TestR3SceneImportLogicalSourcesKeepEncounterOrderAndRecoverCatalog
TestR3SceneImportFormatPriorityAndCorruptReadStayDistinct
TestR3SceneImportTextMDLFallbackKeepsActualFormat
TestR5SceneImportWaterHeightGateKeepsActualUnsupportedConsumers
```

### `./internal/app`：38主

```text
TestR6ControllerTerrainKindsMapActualSevenByteProof
TestR6ControllerToolEligibilitySeparatesHeightAndMaterial
TestR6ControllerTerrainSpacesKeepPickingAndAuthorBrushDistinct
TestR6ControllerSurfaceIndexUpdatesOnlyActualTouchedBounds
TestR6ControllerCliffRecoveryPreservesHotStateAndWholeTail
TestR6ControllerCliffRecoveryRejectsCatalogOrCheckpointDrift
TestR6ControllerCliffInitialGPUFailureKeepsRealColdBase
TestControllerHeightPreservesReservedBits
TestControllerExpiredRecoverDoesNotCloseCurrentDocument
TestControllerHeightBrushUsesClosedPointBounds
TestControllerPickingUsesActualTrianglesAndRawHeight
TestControllerTerrainAndObjectBridgeIsComplete
TestControllerPresentationNeedsFreshCompleteIdentity
TestControllerGUIStampBindsActualSerialState
TestControllerBrushPayloadOwnershipAndOpenOrdering
TestControllerPointerQueueKeepsStampBeforeNormalEnd
TestControllerPointerRealCancelKeepsQueuedEditsAndRejectsLateEnd
TestR2ControllerOrderedObjectEventsAndZOnlyShadowChange
TestR2ControllerTexturePatchPreservesOpaqueBitsAndCPUPathingDomain
TestR2ControllerTexturePayloadAndPathingResultsOwnTheirBodies
TestR2ControllerTextureSelectionKeepsBrushAndRejectsOutOfPalette
TestR2ControllerRecoveryKeepsWarmSaturationAndRetriesWholeTail
TestR2ControllerRecoveryRetainsAuthoritativeRuntimeAngle
TestR2ControllerRecoveryRejectsMissingForeignOrRepeatedTail
TestR2ControllerRecoveryBackpressurePrecedesAuthorAndKeepsCanonicalDelta
TestR2ControllerRecoveryWaitersExitOnFailureSwitchCancelAndClose
TestR2ControllerFirstGPUFailureRetainsRealBaseWithoutChangingOldDocument
TestR2ControllerRecoveryBlockedPhaseSurvivesNoopAndPreservesFailedJobs
TestR3ControllerModelRecoveryPreservesClockAndWholeTail
TestR3ControllerColdCPUBaseIsCompleteBeforeOwnerInstall
TestR5ControllerWaterRecoveryKeepsAcceptedPhaseAndWholeAuthorTail
TestR5ControllerWaterRecoveryRejectsChangedCatalogAndRejectedStep
TestR5ControllerWaterInitialGPUFailureKeepsRealColdBase
TestR5ControllerWaterPauseSpeedSeekAndSuspendKeepIndependentPhase
TestR5ControllerWaterJointFailureRetainsAcceptedPhaseWithoutReceipt
TestR5ControllerWaterColdInstallAndRecoveryTimeAreNotAnimationDelta
TestControllerFrameRecoveryPreservesAuthorFailureAndRawHistory
TestControllerNavigationStableViewAllowsStrictFrameRecovery
```

### `./internal/render`：55主

```text
TestR6CliffStaticSourceLayersPrimitivesAndReplacement
TestR6CliffNativeDrawOrderMaterialAndSampling
TestR6CliffColdHotGeometryAndLocalClosure
TestR6CliffNativeVisitsReverseAliasesAndFullChunk
TestR6CliffJointApplyFailureAndRetry
TestR6CliffAtomicFrameScopeAndCache
TestR6CliffOldPacketsFlightsAndRecovery
TestR6TerrainSpatialLayoutGroundWaterShadeObjects
TestR6TerrainHeightKindAndQualification
TestR6CliffBudgetAndDeclaredResources
TestR6CliffLightingScopeAndNormalLines
TestTerrainFullPalettePreservesUnaddressedEntries
TestTerrainInputErrorsIdentifyField
TestTerrainKKWENormalKernelAndEdges
TestTerrainKKWENormalSignedZeroInstructionOrder
TestTerrainHeightClosureRejectsUnsupportedDomains
TestTerrainSavedSHDReferenceHaloLUTAndSeams
TestTerrainSavedSHDPresenceObjectDomainAndOwnership
TestR2ShadowBitmapDefinitionsProjectionAndOwnership
TestR2ShadowBitmapNativeSaturationEventsAndCold
TestR2ShadowBitmapLocalReferenceAndSeam
TestR2ShadowBitmapFailureFreezeAndRetirement
TestR2ShadowBitmapEventsAndShadowOnlyGuards
TestR2ShadowBitmapLargeMapLocalWork
TestR2ShadowBitmapRecoveryCheckpointAndPendingTail
TestR2ShadowBitmapRecoveryScopeAndBrokenTail
TestR2TerrainMaterialPatchLocalColdConsumerAndUndo
TestR2TerrainMaterialPatchWholeChunkTailAndPalette
TestR2TerrainMaterialPatchGuardsAndAtomicFailure
TestRendererTerrainShadeOrderLocalPublicationAndFailure
TestRendererEnvironmentOwnershipAndFrameIdentity
TestRendererUpdatedWarmObjectsAndSuspension
TestRendererApplyAtomicLocalAndWarmAssets
TestRendererCompletionPresentationAndRevisionIdentity
TestRendererPresentationPendingKeepsFrozenState
TestRendererPresentationRecoveryRetainsAuthorAndDoubleGate
TestRendererPresentationReadinessKeepsRealErrors
TestR3RendererPagesOwnedUniformAndLeaseReuse
TestR3RendererPagesRangesLimitsAndFailedPreparation
TestR3RendererPagesCaptureReservationAndCompleteState
TestR4RendererSnapshotValidationAndAtomicFailure
TestR4RendererSnapshotHashCurrentHeaderAndTime
TestR5WaterDefinitionsProfilesAndOwnership
TestR5WaterGeometryCornersGroundAndLocalPatch
TestR5WaterColorDepthAndMaterial
TestR5WaterActivePredicatesAndCameraMapping
TestR5WaterSharedQueueNativePrefix
TestR5WaterAtomicFrameAndOwnership
TestR5WaterCompletionCaptureAndRecovery
TestR5WaterAliasInvalidationAndLocalBounds
TestTerrainNativeCellsUVAndWinding
TestTerrainOverlayMaskAndHeightBoundary
TestRendererFrustumAndBounds
TestTerrainOriginalUVGoldenAndSampling
TestTerrainIndependentLayerMaterialBoundaries
```

唯一GPU：`./internal/render` / `TestR6CliffActualVulkanCompositeAndLifetime`；只在该轮启用`TERRAIN_V3_GPU_TEST=1`，实际执行与全部子例零skip；CPU/race的158主不含此GPU主。

## 17. 冻结公共签名

以下是实施合同声明，不是已编译源码。共享类型只由对应owner实现，B/C不建立平行数学DTO；输入借用、不可变导出、GroundStamp与完成票据语义以上文为准。

### A / cliff唯一核

```go
// 这是R6设计签名，不是已实施或已编译的Go源文件。
package cliff

import (
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 所有坐标、法线、范围均为WC3轴；B在上传边界只换轴一次。
type PointID uint32
type CellID uint32
type ChunkID uint32
type ModelID uint32
type TextureObjectKey [32]byte
type Key [32]byte
type FourCC [4]byte
type Vec2 [2]float32
type Vec3 [3]float32
type AABB struct { Min, Max Vec3 }

type ErrorCode uint8
const (
	InvalidInput ErrorCode = iota + 1
	IdentityMismatch
	UnsupportedDomain
	MissingResource
	MalformedResource
	CapacityExceeded
	NoSurface
)
type Error struct { Code ErrorCode; Stage string; Point PointID; Chunk ChunkID; Model ModelID; Cause error }
func (*Error) Error() string
func (*Error) Unwrap() error

// 冷原始W3E正文身份与实际作者revision组成版本戳；它不是每次完整正文的新hash。
// SourceSHA不随编辑改变。真正无net change的Noop不推进Revision。
type GroundStamp struct { DocumentID string; SourceSHA [32]byte; Revision uint64 }
type GroundSnapshot struct {
	Stamp GroundStamp
	View water.GroundView
	// 无ramp旧独立场景允许nil；实际走H7的ramp分支缺规则才UnsupportedDomain。
	Ground *water.GroundDefinition
}

type GridInput struct { Width, Height uint32; AuthorOrigin Vec2 }
type GridInfo struct { Key Key; Width, Height, CellWidth, CellHeight, ChunkWidth, ChunkHeight uint32; AuthorOrigin, NativeOrigin Vec2 }
type GridLayout struct { /* 不可变私有形状、原点和profile身份；不持作者7B */ }
func CompileLayout(GridInput) (*GridLayout, error)
func (*GridLayout) Info() GridInfo
func (*GridLayout) PointXY(PointID) (Vec2, error)
// 返回首word的XY高18位；低14位为零。消费XY时不从作者raw高度重造坐标。
func (*GridLayout) PackedXY(PointID) (uint32, error)
func (*GridLayout) AuthorOrigin() Vec2
func (*GridLayout) NativeOrigin() Vec2
func (*GridLayout) NativeChunkBase(ChunkID) (Vec2, error)
func (*GridLayout) ColdChunkOrder() []ChunkID
type NativeCellSample struct {
	SelectedActualPoint PointID
	ReturnedID18 uint32
	AliasOriginPoint PointID
	AliasOriginXY Vec2
	// 这是原alias四角采样格，不是GUI作者逆映射。
	AliasColumn, AliasRow uint32
}
func (*GridLayout) NativeCell(Vec2) (NativeCellSample, error)
func (*GridLayout) ObjectCell(Vec2) ([2]int16, error)
func (*GridLayout) GroundReceiverUV(ChunkID, PointID) (Vec2, error)

// 同步借用；调用返回后不保留Points/Patch，所有真实访问均先读overlay。
// Surface只含H7，不由water depth或flags4高度代替。
type SurfacePoint struct { ID PointID; Position Vec3; Normal Vec3; Display DisplayTile }
func PointSurface(*GridLayout, GroundSnapshot, PointID) (Vec3, error)
func PointNormal(*GridLayout, GroundSnapshot, PointID) (Vec3, error)

type SurfaceHit struct { Cell CellID; Triangle uint8; Barycentric [3]float32 }
type SurfaceTriangle struct { Cell CellID; Triangle uint8; Points [3]PointID; Position [3]Vec3; Normal [3]Vec3 }
func (*GridLayout) AuthorBrushPoint(SurfaceHit) ([2]float64, error)

// profile值由原静态初始化与本次V3预览裁决分别登记，不冒现场开关读回。
type OptionalBool struct { Known, Value bool }
type Profile struct {
	ColdSeam bool
	// 原820000冷caller门；非零不进入合批，零才查询4D5CC0(5)。
	EditorTerrainMode uint32
	MergeFlag5 OptionalBool
	DebugNormals bool
	// 5620B0专用receiver的821DEC/E8跨度输入；默认512/512为V3四tile预览选择，非BSS读回。
	CliffReceiverSpan Vec2
}
func (Profile) MergeSingleLayer() (bool, error)
// 显式V3编辑预览：ColdSeam=true，EditorTerrainMode=1，MergeFlag5未绑定且不消费，Debug=false，receiver跨度512。
func KKWEEditorPreviewProfile() Profile
const CatalogBudgetBytes uint64 = 256 << 20
const InstanceBudgetBytes uint64 = 512 << 20
type Limits struct { MaxOwnedBytes, MaxExportBytes uint64 }

// Special只适配已解析的DOO原尾记录，不重新解析或渲染特殊模型。
// Ordinal保原记录顺序；KnownNone与未知/缺坏footprint不能互换。
type SpecialTerrain struct {
	Ordinal uint32
	TypeID FourCC
	Variation uint32
	X, Y int32
	FootprintWidth, FootprintHeight uint32
	FootprintSHA [32]byte
	KnownNone bool
}

type SelectionInput struct {
	Layout *GridLayout
	Snapshot GroundSnapshot
	GroundIDs, CliffIDs []FourCC
	Special []SpecialTerrain
	Profile Profile
	Limits Limits
}
type CliffFieldMask uint8
const (
	NeedModelStem CliffFieldMask = 1 << iota
	NeedRampStem
	NeedGroundTile
	NeedUpperTile
)
type CliffTypeRequirement struct { PaletteIndex uint32; ID FourCC; Fields CliffFieldMask }
type SelectionPlan struct { /* 已拥有派生选择事实；不借用7B、输入palette或Special切片 */ }
// 先仅用点/拓扑计算真正读取的类型；不要求物化所有未用CliffIDs尾项。
func PlanSelection(SelectionInput) (*SelectionPlan, error)
func (*SelectionPlan) RequiredCliffTypes() []CliffTypeRequirement
type CliffTileKind uint8
const (
	CliffTileID CliffTileKind = iota + 1
	CliffTileNothing
)
type CliffTileField struct { Kind CliffTileKind; ID FourCC; Raw string }
type CliffTypeRow struct {
	PaletteIndex uint32
	ID FourCC
	GroundTile, UpperTile CliffTileField
	// C已按4F7110/50A420物化，A只消费；不能再补一层目录。
	TexturePath, ModelStem, RampStem string
}
type ModelProbe struct { ID uint32; Path string }
type ModelPresence struct { ProbeID uint32; Path string; Present bool }
type SelectionCursor struct { /* 不可变探针机；每步所有返回值均自有 */ }
type SelectionStep struct { Cursor *SelectionCursor; Probes []ModelProbe; Selection *Selection }
// 每步最多一个有序probe，便于保证mdl后mdx及首孔停止，I/O错误由C直接中止。
func BeginSelection(*SelectionPlan, []CliffTypeRow) (SelectionStep, error)
func AdvanceSelection(*SelectionCursor, []ModelPresence) (SelectionStep, error)
// ModelID按(CliffTypeIndex,请求stem/path,替换域)区分；不能只按pathname合并。
// 同正文TerrainSourceDefinition可共享，(ModelID,TextureID)的实例纹理绑定不可误并。
type ModelRequest struct { ID ModelID; RequestedPath string; CliffTypeIndex uint32; Ramp bool; Variation uint8 }
type RuntimeGround struct { Index uint32; ID FourCC }
type DisplayKind uint8
const (
	DisplayInvalid DisplayKind = iota + 1
	DisplayNothing
	DisplayRuntimeGround
)
type DisplayTile struct {
	Point PointID
	AuthorGroundIndex uint8
	// Code为5804E0最终高nibble0..15，保byte(index<<4)截位；它不直接决定面是否存在。
	Code uint8
	Kind DisplayKind
	// 62D900仅E回退AuthorGroundIndex，其它含F直接作为索引；越界绑定stock0。
	RuntimeGroundIndex uint32
	GroundID FourCC
	UsesStock0 bool
	// 分配值/请求ID仅保来源诊断；绝不借此绕过Code截位去绑定纹理。
	HasAllocation bool
	AllocatedRuntimeGroundIndex uint32
	RequestedGroundID FourCC
}
type GroundSkipReason uint8
const (
	GroundPublished GroundSkipReason = iota
	GroundSpecialCovered
	GroundRampCovered
	GroundCliffCovered
)
type GroundLayer struct {
	Ordinal uint8
	RuntimeGroundIndex uint32
	GroundID FourCC
	UsesStock0 bool
	// 原62D6D0层记录：首层按起点variation低位给0/F，后层按四角mask。
	CornerMask, Variation uint8
}
type GroundCellPublication struct {
	Cell CellID
	Visible bool
	Reason GroundSkipReason
	// 顺序BL,BR,TL,TR，已执行62D900；Layers按原index排序去重并保Ordinal。
	CornerIndices [4]uint8
	Layers []GroundLayer
}
type Selection struct { /* immutable：producer顺序、slot范围/模型请求、runtime palette、display */ }
func (*Selection) Key() Key
func (*Selection) ModelRequests() []ModelRequest
func (*Selection) RuntimeGrounds() []RuntimeGround
func (*Selection) DisplayTiles() []DisplayTile

type ModelResource struct { ID ModelID; Source *mdx.TerrainSourceDefinition }
type TextureBinding struct { Model ModelID; TextureID uint32; Object TextureObjectKey }
type Resources struct {
	Models []ModelResource
	// 完整源TEXS需求；replaceable11已经由C映射为实际对象，未命中项保源对象。
	Textures []TextureBinding
	// DebugNormals开启时必备的stock12逻辑对象；不冒源TEXS项。
	NormalLineTexture TextureObjectKey
}
type ColdInput struct { Layout *GridLayout; Snapshot GroundSnapshot; Selection *Selection; Resources Resources; Limits Limits }
type SurfaceInput struct { Layout *GridLayout; Snapshot GroundSnapshot; GroundIDs []FourCC; Limits Limits }
// OwnedBytes为完整候选A实例/派生/读plan逻辑总量；ExportBytes为本次自有CPU导出副本。
// SourceDefinition计256MiB目录账本；B先合计A两项+108*(Layer+Receiver+NormalLine顶点)+4*(对应indices)。
// GPU计数是完整候选R6几何总量，热时用缓存总数加减Touched，不扫描整图；ExportBytes热仅Touched。
// debug线/专用receiver各自给数，不得遗漏或重复计费，不能各给512MiB漏联合容量检查。
type Cost struct {
	OwnedBytes, ExportBytes uint64
	LayerVertexCount, IndexCount uint64
	ReceiverVertexCount, ReceiverIndexCount uint64
	NormalLineVertexCount, NormalLineIndexCount uint64
}
func EstimateCold(ColdInput) (Cost, error)
func CompileCold(ColdInput) (*State, error)
// 仅供旧无CliffSource/R1/R5独立场景；不造cliff源或默认GroundRules。
func CompileSurface(SurfaceInput) (*State, error)

type State struct { /* immutable+COW：不持第二套作者7B，不可把公开导出正文借回内部 */ }
type StateInfo struct {
	Key, LayoutKey, SelectionKey, ResourceKey, DerivedKey Key
	GroundStamp GroundStamp
	Profile Profile
	OwnedBytes, ChunkCount, SlotCount, NodeCount, LayerCount uint64
}
func (*State) Info() StateInfo
func (*State) Clone() *State // O(1)共享不可变页，保冷/热normal历史，不重跑cold seam
func (*State) Point(PointID) (SurfacePoint, error)
func (*State) GroundCell(CellID) (GroundCellPublication, error)
// 先执行与B ground完全相同的57E210发布门；跳过格返回NoSurface。
// E/F并非NoSurface门。只含实际发布地面，不虚构专用cliff墙/坡模型的作者拾取。
func (*State) SurfaceTriangle(CellID, uint8) (SurfaceTriangle, error)
func (*State) Layout() *GridLayout // 不可变借用；寿命由Go引用持有，不暴露切片
func (*State) HeightDependencies() *HeightDependencies

type PointChange struct { Index PointID; Before, After [7]byte }
type HeightDependencies struct { /* 固定topology的cold∪future-hot反向表；不可变 */ }
type HeightClosure struct {
	NativeVisits, ReverseVisits, Execution []ChunkID
	PointNormalWrites []PointID
	SurfaceCells []CellID
	QualificationPoints []PointID
	QualificationCells []CellID
	QualificationChunks []ChunkID
}
func PlanNativeVisits(*GridLayout, []PointID) ([]ChunkID, error)
func (*HeightDependencies) Query(ordered []PointID) (HeightClosure, error)
type UpdateInput struct {
	// Stamp为旧State的真实作者版本；View.Points是该版本完整base，Patch仅本次完整候选overlay。
	Before GroundSnapshot
	Next GroundStamp
	Changes []PointChange
	Limits Limits
}
type PointNormalChange struct { Point PointID; Before, After Vec3 }
type HeightPatch struct {
	Next *State
	NativeVisits, ReverseVisits, Touched []ChunkID
	PointNormals []PointNormalChange
	ChangedSurfaceCells []CellID
	DisplayDelta []DisplayTile
	OwnedBytes uint64 // 完整候选逻辑总量，同Next.Info；不是热复制字节
	CopiedBytes uint64 // 本次实际新建/COW私有页，供局部成本证据
}
func EstimateHeightUpdate(*State, UpdateInput) (Cost, error)
// 完整净证先验：允许raw low14；既存renderer GroundMaterial兼容byte4的0x2F、byte5的0x1F。
// 0x20仅旧私有blight clear/Undo兼容，不授权C作者policy放开blight；其余字段不许变。
// 纯material/空地形变化只做实际revision对齐和必要display低nibble，不触height数学。
func HeightUpdate(*State, UpdateInput) (HeightPatch, error)

type PrimitiveGeometry struct { SourcePrimitive uint32; SourceType uint32; NativeTopology uint32; Indices []uint16 }
type MaterialGeometry struct {
	SourceMaterial, SourceLayer uint32
	TextureID, CoordID uint32
	TextureObject TextureObjectKey
	UV []Vec2
	Primitives []PrimitiveGeometry
}
type NodeGeometry struct {
	NodeID uint32
	SourceModel ModelID
	SourceGEOS uint32
	Position, Normal []Vec3
	// node级原primitive独立于材质；0-layer node也不能从Materials[0]取代。
	Primitives []PrimitiveGeometry
	ShadeUV []Vec2
	Materials []MaterialGeometry
	NormalLines *NormalGeometry
}
// 5808B0原表达式一次产生两端点；不额外规范化normal，gate=false时整个指针为nil。
type NormalGeometry struct { Position []Vec3; Indices []uint16; Normal Vec3; UV Vec2; NativeTopology uint32; TextureObject TextureObjectKey }
type SlotGeometry struct {
	SlotID uint32
	// 原slot前四word严格为row0,col0,row1,col1。
	Range [4]uint32
	Ramp, Merged bool
	Nodes []NodeGeometry
}
type ChunkGeometry struct {
	Chunk ChunkID
	Key Key // 本chunk最终几何/normal/UV/primitive/材质身份的缓存摘要
	NativeBase Vec2
	// 原连续full4tile footprint与几何tight bounds分域。
	GeometryBounds AABB
	GroundZMin, GroundZMax float32
	Slots []SlotGeometry
}
// nil仅冷/恢复低频全量导出；非nil严格按给定id原序，重复/越界拒绝。
// 每次返回完整选中chunk的自有深复制，热路仅传Touched，不隐式复制整图。
func (*State) ExportChunks(ids []ChunkID) ([]ChunkGeometry, error)
```

### A / mdx原数组专用出口

```go
// 这是R6设计签名，不是已实施或已编译的Go源文件。
package mdx

const TerrainSourceCompilerABI uint32 = 1
type TerrainSourceKey [32]byte
type TerrainSourceLimits struct {
	// C传本次cold目录剩余额度；所有加乘溢出及最坏保留量在make/clone前检查。
	MaxSourceBytes, MaxRetainedBytes uint64
}
type TerrainSourceOptions struct { Format ClassicFormat; Limits TerrainSourceLimits }
type TerrainSourceInfo struct {
	Key, SourceSHA TerrainSourceKey
	CompilerABI uint32
	Format ClassicFormat
	SourceVersion uint32
	GeosetCount, MaterialCount, LayerCount, TextureCount uint32
	SourceBytes, RetainedBytes uint64
}
type TerrainNormalFault struct { GeosetID uint32; Vertex uint32; Missing bool; NonFinite bool }
func (*TerrainNormalFault) Error() string
type TerrainSourceError struct { Section string; Ordinal uint32; Cause error }
func (*TerrainSourceError) Error() string
func (*TerrainSourceError) Unwrap() error
type TerrainSourceDefinition struct { /* immutable；与ClassicDefinition及采样cache分域 */ }
func CompileTerrainSource(data []byte, options TerrainSourceOptions) (*TerrainSourceDefinition, error)
func (*TerrainSourceDefinition) Info() TerrainSourceInfo
func (*TerrainSourceDefinition) TextureRequirements() []TerrainTextureRequirement
// 完整自有深复制；C/B不得把切片改写后重新喂回共享源。
func (*TerrainSourceDefinition) Export() TerrainSource
type TerrainTextureRequirement struct { TextureID uint32; Source Texture; ReferencedBy []TerrainLayerID }
type TerrainLayerID struct { GeosetID, MaterialID, LayerID uint32 }
type TerrainPrimitive struct { Ordinal, Type, Count uint32; Indices []uint16 }
type TerrainLayer struct {
	Ordinal uint32
	TextureID int32
	CoordID uint32
	FilterMode, ShadingFlags uint32
	TextureAnimationID int32
	Alpha float32
}
type TerrainMaterial struct { Ordinal uint32; PriorityPlane int32; Flags uint32; Layers []TerrainLayer }
type TerrainGeoset struct {
	ID uint32
	MaterialID uint32
	Position, Normal [][3]float32
	UVSets [][][2]float32
	// 保原PTYP/PCNT/PVTX组与序；不借Classic PrimitivePlan/三角展开结果。
	Primitives []TerrainPrimitive
}
type TerrainSource struct { Info TerrainSourceInfo; Textures []Texture; Materials []TerrainMaterial; Geosets []TerrainGeoset }

// 实现边界：共享GEOS结构读取器增加私有profile，在Classic发布筛选与repairNormals之前分流。
// Terrain专用profile保全部源GEOS/PTYP/PCNT/PVTX/NRMS；源NRMS缺坏返回typed fault。
// Classic profile的normal修复、ErrUnpublishedGeoset及无BONE+HANIM unsupported原合同不变。
// Terrain不采Stand、KMTA/KMTF/TXAN，不伪骨槽，不从已修Model回猜源正文。
```

### B / render公开输入、恢复与统计

```go
// 这是R6设计签名，不是已实施或已编译的Go源文件。
package render

import "terrainstudiokaijuv3/internal/war3/cliff"

type CliffTarget uint8
const CliffKKWEEditorD3D8 CliffTarget = 1

type CliffLightingScope uint8
const CliffLightingDNCPreview CliffLightingScope = 1

type CliffProfile struct {
	Target CliffTarget
	BaseFlags uint32
	MaterialARGB uint32
	Lighting CliffLightingScope
}
// Target=1，BaseFlags=0x7F，MaterialARGB=FFFFFFFF，Lighting=DNCPreview。
// A State.Profile.DebugNormals是唯一normal线段门，不在本结构复制。
func DefaultCliffProfile() CliffProfile

type CliffTextureBinding struct {
	ObjectKey cliff.TextureObjectKey
	Texture AssetKey
	NativeSamplerFlags uint32
	SourceKey LogicalSourceKey
}
type CliffSource struct {
	Key AssetKey
	State *cliff.State
	Textures []CliffTextureBinding
	Profile CliffProfile
	// 完整runtime索引目录，独立于作者InitialScene.Ground；不写原GroundIDs。
	RuntimeGround []GroundTexture
	// 与RuntimeGround严格等长/同index，保逻辑对象身份，不按RGBA合组。
	RuntimeGroundObjects []cliff.TextureObjectKey
	// 仅真实consumer越runtimeCount时要求stock0，不将F直接判为无面。
	GroundFallback *CliffTextureBinding
}

type TerrainChangeMask uint8
const (
	TerrainChangeHeightLow14 TerrainChangeMask = 1 << iota
	TerrainChangeGroundMaterial
)

// 既有InitialScene新增以下字段，不另建一份scene类型：
// Cliffs *CliffSource
// CliffRecovery *CliffRecoveryState
// PendingCliffChanges []ChangeSet
// 既有ChangeSet新增TerrainChanges TerrainChangeMask。
// 既有TextureSampling末尾新增SamplingNativeCliff，不修改旧枚举值。
// 既有Receipt新增CliffSampleHash AssetKey、TerrainDerivedHash AssetKey。
// TerrainDerivedHash直接采用AssetKey(State.Info().DerivedKey)。

type CliffRecoveryInfo struct {
	DocID string
	Revision uint64
	CatalogHash AssetKey
	LayoutKey AssetKey
	StateKey AssetKey
	Integrity AssetKey
}
// 私有正文：A State.Clone、同base完整7B自有副本、catalog/profile/object目录身份；不持GPU Ref。
// 仅New/低频Export制作base副本，A State不持第二mutable7B；热Apply不导出整图。
type CliffRecoveryState struct { /* 私有不可变正文 */ }
func (*CliffRecoveryState) Info() CliffRecoveryInfo
func NewCliffRecoveryState(InitialScene) (*CliffRecoveryState, error)
func (*Renderer) ExportCliffRecoveryState() (*CliffRecoveryState, error)
// 仅同步owner；无scene返回nil。返回当前applied immutable Clone，O(1)共享不可变COW页。
func (*Renderer) TerrainState() *cliff.State

// 本次成功Prepare的逻辑消费，不能冒真实draw/GPU字节或FPS。
type CliffFrameStats struct {
	ActiveChunks, Slots, Nodes, Layers uint64
	PrimitiveRuns, NormalRuns, ShadeRuns, TextureObjects uint64
	ColdCatalogBytes, InstanceBytes uint64
	LocalPoolUnbound, AnchorGlobalsUnbound bool
}
// 上次成功Apply的直接工作；失败不覆盖成功统计。
type CliffUpdateStats struct {
	NativeVisits, ReverseVisits, TouchedChunks uint64
	CopiedBytes uint64 // 上次成功Apply实际新建/COW页，不是当前OwnedBytes总量。
	GeometryCreated, GeometryReused, GeometryRetired uint64
	RestoreRevision, ReplayCount uint64
}
// 既有Status新增Cliffs CliffFrameStats、CliffUpdate CliffUpdateStats。

// 两本账本名字为ColdCatalogBytes/InstanceBytes。
// 常量唯一使用cliff.CatalogBudgetBytes=256<<20、cliff.InstanceBudgetBytes=512<<20。
// B在Compile/Export/GPU分配前checked合计：
// A Cost.OwnedBytes + Cost.ExportBytes
// +108*(LayerVertexCount+ReceiverVertexCount+NormalLineVertexCount)
// +4*(IndexCount+ReceiverIndexCount+NormalLineIndexCount) <= InstanceBudgetBytes。
// receiver及normal线不漏计或重复，不能把共享源Definition重复计实例账。
```

### A / C只读桥与完成回执

```go
// A / water：只新增薄桥，不改R5核。
func GroundBaseHeight(view GroundView, index uint32) (float32, error)
func GroundSurfaceHeight(view GroundView, index uint32, rules *GroundDefinition) (float32, error)
func (d *GroundDefinition) RampClassAt(view GroundView, x, y uint32) (byte, error)
func (d *GroundDefinition) InitialMinLayer() (int32, error)
// A / editdoc：原reader必需接口不扩，私有optional has。
func (d *Document) HasOriginalMember(name string) (bool, error)
// C / gamedata：保归档序和存在错误，不读正文模拟存在。
func (c *Client) HasSource(name string) (bool, string, error)
```

water桥只显式Inactive/同步overlay借用，MaxHeight与minimum来自真实已编译规则。nil rules只允许真正不消费ramp规则的旧普通子域；不造默认。完整overlay在入口一次预检，单点查询不遍历Patch。

observe新增完成回执字段`cliffSampleHash`/`terrainDerivedHash`，HTTP头`X-V3-Cliff-Sample-Hash`/`X-V3-Terrain-Derived-Hash`；只来自同CaptureResult.Receipt，文件/缓存/HTTP同源。生产0-slot State仍有规范hash，不能按slot数归零。C现State包装可承载B两统计及新height能力，不新观察路由、epoch或计时端点。

## 18. 事前独立GPU控例附件

以下附件来自B冻结的预登记，保字面几何/颜色/UV/容差/真实门边界；仍是待实施与待执行计划。

这是实施前固定的验证设计。当前没有新增测试源码，也未运行任何测试/Go/shader/GPU/GUI；不能把下列名字、期望或静态来源当成已通过。根在整批完整实施与来源冻结后集中执行。结果按源审、独立CPU、race、实际Vulkan、真实窗口/保存分层。

### B-1. 精确CPU/race入口

B新增11主：

| 准确主名 | 核心合同 |
| --- | --- |
| TestR6CliffStaticSourceLayersPrimitivesAndReplacement | 实际手写MDX/MDL源→专用出口→A冷state→B真实资源登记；全GEOS/全layer/CoordID、源顺序、replaceable11、PTYP4/5/其它映射，保Classic拒绝。 |
| TestR6CliffNativeDrawOrderMaterialAndSampling | 真实捕获packet的ground/cliff/normal/ground-shade/cliff-shade/model/water序，native topology、full flags、单/全mip、descriptor/push、blend2且Z-write，物理纹理去重不合逻辑object；cliff shade每node primitive一次，0-layer node仍receiver，多layer不重复叠影。 |
| TestR6CliffColdHotGeometryAndLocalClosure | 独立字面坐标/normal比冷与hot；低14同时更新ground/display/normal、崖几何/范围、receiver、水；保存作者非写字段。 |
| TestR6CliffNativeVisitsReverseAliasesAndFullChunk | 原有序NativeVisits在前，远端ValueReverse稳定追加；冷/热plan不同的首hot、18位alias远端、整4tile中所有slot/顶点，局部无关Ref保持，hot不重cold seam。 |
| TestR6CliffJointApplyFailureAndRetry | 精确名称/第几次分配命中cliff，至少一个cliff私有geometry已成功后下一cliff失败；另cliff+water准备后后段binding失败。检查旧revision/7B/state/Ref/phase/ready/stats/cache、候选完整退休与同delta重试。 |
| TestR6CliffAtomicFrameScopeAndCache | 实际PrepareModelFrame入口的坏scope/错误profile/晚段model失败，保旧joint frame与R4cache；成功后同帧scope/hash/phase/ready，不能仅测私有helper。 |
| TestR6CliffOldPacketsFlightsAndRecovery | 真实CPU packet内容自有、旧页不复用、迟到完成不冒新呈现；hot normal checkpoint同base/tail、损坏/tail孔洞/错目录拒，失败重试且无cold seam替代。此主不是实际GPU门。 |
| TestR6TerrainSpatialLayoutGroundWaterShadeObjects | Western对齐、非对齐和大图：地面/水PointXY、NativeOrigin ObjectCell/bshd、实际point H7与ID18、ground原发布门/receiverUV逻辑角和partial分母、独立cliff ShadeUV、绝对对象world、连续water active footprint独立。 |
| TestR6TerrainHeightKindAndQualification | HeightLow14/GroundMaterial实际净证、声明不符/未知dirty拒、DirtyMask逐字段，不以renderer能画扩作者；双表窄准入/texture继续拒、special/shore/unknown consumers保门。 |
| TestR6CliffBudgetAndDeclaredResources | 两本声明预算的整边界/下一项失败、checked overflow、预留先于解码/导出/GPU分配、全层/slot不截断；source与instance去重计数不同。 |
| TestR6CliffLightingScopeAndNormalLines | DNC显式scope、未绑定local pool/anchor回执、实际point/spot无实现拒；非单位normal不额外归一、材质RGB先乘光再限幅；normal gate默认关/显式开、2N与stock12。 |

另保44个直接受改动影响的既有render主，完整exact数组见JSON。它们覆盖原normal、地表材质/原UV/绕序/overlay/首实际group、shade/bshd投影与恢复、帧所有权、R4原子cache、R5实际水几何/取色/active/queue/lifetime。只选这些直接依赖，不重跑水phase/LUT或普通模型采样的无关族，不跑FPS/benchmark。B render CPU/race各55主，GPU函数不混入。A/C各自负责的精确主在其冻结设计登记后并入script计划，不用某包同名前缀掩盖另一包未执行。

`scripts/verify-related.ps1`后续只更新本批版本/相关exact计划/唯一GPU名。每包先核源声明唯一且全命中，再按exact正则分别跑；预期主数来自冻结列表，不从最终pass数倒算。保 `-json -count=1`、原始每包stdout/stderr/exitCode、CPU/race分开、所有skip=0、包与主/子结尾计数、未执行到测试/编译错误的准确阶段、前后完整源码/工具/依赖来源守卫和非零退出。GPU实际执行旗标只能由下述唯一主完整成功得出。

### B-2. 事前独立期望

参考代码独立放 `cliff_reference_test.go` / `renderer_r6_gpu_test.go`，只用手写源、数学规格字面/精确整数与固定fixture。禁止调用生产CompileCold/HeightUpdate/PointNormal/merge/颜色/采样/排序来生成期望；这些函数只可用于实际被测路径。测试源必须可解析且本身有独立源数组断言，不能让renderer测试用伪造opaque State绕过真实生产链。

以下数值可在第一轮运行前直接冻结：

- flat raw8192/layer2 为地表Z0；raw8240/layer2为Z12。静态水raw8320/typeOffset0为Z32，waveZ不改变深度色或ObjectCell。普通surface与水沿A R5核，不在参考中反推StaticZ-Depth当H7。
- AuthorOrigin=(-1000.25,-513.75) 的正打包商依原逐项算术截零，首point的PointXY/NativeOrigin=(-1024,-640)，第(1,1)点=(-896,-512)。不改作者origin或物件world；NativeOrigin的f32 bits及ObjectCell半单位边沿由独立bit oracle列值。不得把旧Center加整数步长的(-872.25,-385.75)当该点原XY。
- 宽513、AuthorOrigin=(-32768,-32768)时point col511/512的X为32640/-32768，跨9位字段折返；Y大/负商的OR污染不能独立mask成两个uint9。A另有原writer独立字节oracle；B只固定接线结果和空间域，不造第二writer。
- 大图actual index与`index & 0x3FFFF`必须构造不同raw/layer/ramp值；H7保actual原记录而ramp查询走ID18，cliff NativeCell再读alias四角是另一分域。控制点同时含cold/hot首次rebased XY分岔；必须证明远端实际消费者被包含，不能只断言返回列表含全图。
- 源PTYP `[4,5,0,6]` 对应native `[3,4,0,0]`，原PCNT切片和PVTX逐项相等；normal辅助为native1。strip连接独立字面向量：旧长度4的 `[0,1,2,3]` 接新 `[4,5,6]` → `[0,1,2,3,3,4,4,5,6]`；旧长度3的 `[0,1,2]` 接新 `[3,4,5]` → `[0,1,2,2,3,3,3,4,5]`。预算与u16溢出策略先验，不运行后删退化段。
- merge按逻辑object首次序，两个不同key但同像素不能合；同key不同native topology按首次type分组。多个source GEOS/layer各自有不同UVSet，期望用手写数组，不复制导出的实际UV作expected。
- 显示code E回退作者low4，F是15，index16的缓存code0实际读runtime0，不能从DisplayKind直接隐藏。原GroundCell三个skip分支与可发布ramp分别有字面bool/skip reason；stock0只在真实layer越runtimeCount时需，RGBA(0,0,0,255)、8×8、flags FF000001。一个chunk全是非0palette、首纹理alpha0时首实际group仍mode0输出RGB且写Z，不能被palette0判断或alpha test丢掉。
- partial chunk实际tile宽2/高1：ground receiver逻辑左下UV=(.0390625,.0390625)，右上=(.9765625,.9765625)，中间X一步=(.5078125,.0390625)；对应原纹理像素布局要一同核配套。独立cliff receiver默认跨度512，point距NativeBase=(256,128)时UV=(.5078125,.2734375)，即使所在尾chunk只有2×1也不偷换该worldSpan。UV逐f32 bits exact，原span是显式profile映射限制。
- 每个实体draw descriptor正好为 `[0,1,0,objectHandle,0,2]`；有效标准低五位31，LEQUAL、Z-write=1、back-cull。cliff push见接口文档，alphaRef4为整word，非归一float；source order/hash/queue与phase/UV/Z words均exact。

颜色控例背景RGBA `(20,40,80,255)`、材质白、环境ambient白、第一层直RGBA `(180,80,40,128)`，按原RGB/alpha双方SRCALPHA/INVSRCALPHA，单层期望 `(100,60,60,191)`。第二层 `(40,160,220,128)` 同Z、LEQUAL、同序叠加期望 `(70,110,140,159)`。alpha3弃掉回背景；alpha4通过时单层约 `(23,41,79,251)`，另以深度遮挡验证接受与写Z，不能仅靠微小RGB差。上式固定每层UNORM存储取整，不以生产blend函数得期望。

UV二维图固定4×4，texel(x,y)的RGBA为 `(32+48x,24+40y,16+16x+8y,128)`；UV取texel中心(0.125/0.375/0.625/0.875)，另有>1/<0的clamp/repeat点。x/y方向颜色独立、非对称，CoordID1在V上反向而U保持；必须有V-only可辨控制，不可只用1×1或U条带。两层与sourceUV真实不同，TextureObjectKey同/不同两组分开。

normal控例使用孤立源非单位normal WC3 `(0,0,2)`、diffuse0.25、ambient0且光向 `(0,0,-1)`，在原不重写/不seam归一的内点期望系数0.5；若实现额外normalize会变0.25。另一有色材质+大于1光系数用来区分先乘后clamp。选点必须在冷核已独立证明的内点；不能失败后移动控制点到方便位置。

### B-3. 唯一实际GPU主

准确名 `TestR6CliffActualVulkanCompositeAndLifetime`，`-run ^TestR6CliffActualVulkanCompositeAndLifetime$ ./internal/render`，环境 `TERRAIN_V3_GPU_TEST=1`。必须真的创建Vulkan设备、调用生产Renderer/Open/Apply/Prepare/Capture、GPU绘制和readback；没有GPU或任何子例skip均整门失败。复用现gpuHarness和completion观察器；不添加第二个GPU主、独立渲染器、stub Ref或shader软件重放冒实际执行。

该主内部完整覆盖：

1. 实际专用源全GEOS/多layer/CoordID以及PTYP tri/strip/其它点的producer→A→B→真实GPU。独立固定投影的反射/front/back成对样例检查一次XZY、cull和原拓扑；triangle strip未展开，检查真实pipeline/packet同时核像素。
2. 上述单层/双层/alpha3与4/blend2写Z、两个同色不同逻辑纹理对象源序、多层uv、0x11 clamp与0x0E repeat/mip的实际shader/采样。后绘的已知远方模型必须被半透明cliff写Z遮住；错关Z-write会出现固定绿色反例。另含无palette0且首ground纹理alpha0的真实mode0控例、F真实runtime15或stock0二分支，不能把首ground隐藏。
3. ambient/directional、非单位normal、MaterialARGB有色乘光、environment fog、normal gate启用的真实线段。DNC-only结果与local-light未覆盖声明分层，不冒697180全池oracle。
4. 原始冷/current与首次hot：raw low14控例跨已知遮挡高度阈值，斜视、离轴、非正方视口下同时验证ground/cliff/ground receiver/cliff receiver/water颜色/遮挡；Undo/Redo不重置phase。以多材质node的同一primitive施一次shade、0-layer node独立receiver、旧flight仍旧shadeUV为独立控点，防重复叠影/漏影。水U/V/Z预设bits在运行前冻结，确保变化只来自既定输入和高度，静态XY取PointXY。保至少一个非对齐源与一个partial尾块实际GPU样例，不仅Western对齐图。
5. 延迟旧packet→Apply→新packet，至少3个真实flight slot及不同帧ticket；旧push/uploads/runs/Ref/hash不变，旧资源待最后lease完成；新图/同Doc恢复/Hide→Show/resize后仍能捕获本revision的hot normal、旧完成不冒新呈现。用真实fence+presented Receipt，PNG/像素从同ticket读回。
6. 原视图scope由可解析透视、离轴、非方视口显式矩阵构成，near/far六面及native连续full4tile partial尾块留CPU exact合同；GPU只据该真实VP给独立已固定屏幕内点，不从生产makeWaterScope取期望。

Undo/Redo的作者7B、原保留字段与保存写集必须精确；像素则按独立cold/hot参考分别给期望。原cold seam→hot normal链允许Undo回同7B而不回首次cold像素，不能为PNG相同重做cold seam。同Doc恢复必须保已接纳hot state/同条件PNG；SaveAs新PID核保存数据对应的新cold态，不要求等旧hot PNG。此区别在第一轮运行前固定，不在失败后改解释或扩大容差。

**第一次GPU运行前固定：** fixture字节SHA、完整source/材质/primitive/UV/phase/push words、相机矩阵、视口、手写最终几何/normal向量、每个控制点坐标/分类/期望、光/雾参数、设备要求、边沿带。根可将其另存bin期望清单；不得以初次readback反推期望。shader source及已验SPV SHA同时绑定。

容差固定为单层内点每通道≤1 code、双层≤2 code；边沿带最多2 px且事前由独立三角投影/边距离形成，不能用实际差异像素反向膨胀。alpha阈值、RGBA通道次序、push/descriptor/phase/源序/queue/票据/Ref/hash全部exact。normal线段不借2px带排空全部控点：另用事前固定线内部/背景二值像素证明。失败后不增容差/边带、不删点、不把不符改成统计相似度。仅真实修复fixture或产品并解释根因后，用新冻结来源集中复验。

### B-4. 真实地图与保存只验新直接域

沿根选定Western真实地图及同SHA EXE：完整cold显示普通cliff/ramp、原水动画/暂停/隐藏恢复直接对照；根已采纳的新heightAllowed挑一处无shore/blight/special/unknown consumer的dry普通崖/坡邻域，经GUI与现有API只改raw low14并等新receipt/图，Undo/Redo保phase与hot normal。API成功/Ready/源码断言不能代替真实画面。

新准入域只做一次SaveAs→独立W3E/selector3 WPM/非写集审计→同EXE新PID reopen。核原CliffIDs/GroundIDs、非low14字段、资源正文/未写地图成员不变；dry固定拓扑low14的selector3沿A独立参考保持与冷派生baseline一致，R2生产不改。暖height记录现有分阶段回执、外部单调观察耗时、局部Touched与geometry新建/复用/退休，cold/recover单列；不新端点、FPS或ABBA。无新layer/ramp/texture工具、无旧对象全矩阵或无关FPS。若无可达合法点/对象消费者仍未知，必须记录具体阻断与真实范围，不能拿人工调用renderer代替作者入口验收。


## 实施澄清（2026-10-23，根逐项批准的追加记录）

本节仅登记 `bd3f55af77ca1711700402ed5a29e8e9955fa002` 保存原审定计划后，开发中发现并获根明确批准的最小补全；不覆盖原设计/tmp冻结来源，不把追加字段冒成初始已具备。原计划SHA256为 `4199992176b6534a88e91d77510db4230a4c497252b3d6cbd7ba8bf89a0a8bf4`。113产品路径/158主CPU与唯一GPU范围不增加；源码目标0.7.0，完整实现后仍由根集中验证，本节不是通过回执。

1. `render.CliffSource.Ground *water.GroundDefinition`：C传与冷State同次实际Rules.MaxHeight编译的不可变规则，解决dry无水ramp热H7不能从WaterSource取得规则的问题。不能nil后默认MaxHeight，不加作者字段；目录/恢复以bound及InitialMinLayer等真实语义核身份，不用地址。
2. `(*cliff.State).Cost() cliff.Cost`：A提供O(1)只读缓存getter；B在任何Export/纹理GPU分配前核Owned+Export+108×(LayerVertexCount+ReceiverVertexCount+NormalLineVertexCount)+4×(IndexCount+ReceiverIndexCount+NormalLineIndexCount)≤512MiB，避免先Export后拒。
3. `render.CliffSource.ColdCatalogBytes uint64`：C提供实际目录/唯一源/需解码RGBA/mip/冷BVH声明账本，B在Export/GPU前拒0或>256MiB，并纳完整catalog、恢复身份及状态统计。C不把声明账本称heap/GPU/瞬时峰值；B不倒猜私有资源或用0占位。C源catalog与B对全部handoff的canonical catalog各保独立身份。
4. 保存独立期望：原save-audit-r2独立的是WPM头、整格编码与归档比较，cells来自公开selector3，不能称原生全图冷算法独立重算。本批在真实图任何临时修改前冻结完整selector3冷基线，A独立dry低14热reference预定零派生delta，再比较编辑后全grid与SaveAs完整WPM/非写集；不从编辑后产品值反造expected，不扩旧R2冷矩阵。PathingTouched照旧单调，冷派生不变不等原手工WPM字节相同。
5. special高度准入的分层：5F3050通过5F29B0取得footprint矩形后改源base XY，再57EAD0→57F0C0逐真实模型vertex最终XY取5725A0/alias四角；完整体未把height读取裁剪到pathing footprint。已知footprint/KnownNone都不证明5F2FD0模型height消费者闭合。本批未加载这些special源，任意实际special记录时不增加新的dry普通cliff/ramp low14许可；同时根明确不以新资料追溯收紧R5原合法干陆height，回用旧表/原halo/dirty资格，material旧门不变。未知/坏footprint仍按已有R2冷错误处理，不降None。无special记录时才按完整prepared及NativeVisit∪ValueReverse资格开放本批新域。同一现有新资格主合同覆盖两分支，不增工具/矩阵。

special直接冻结原叶：`tmp/r6-candidate/new-a-native-closure-r0/pass-r7/005f2fd0.asm:26–42`；`pass-r8/005f3050.asm:62,83–117`；`tmp/r2-20261023/a-edit/leaf-5f29b0-r0.txt:5–8`；同A包`pass-r0/0057ead0.asm:99`、`pass-r1/0057f0c0.asm:30–33,61–91`。这些是已存同SHA离线原叶，未新增目标执行或研究。

根复用的实际Western旧输入证据：封存`tmp/acceptance-0.3.0/gui-r1/save-audit-prepare-r0.json`，SHA256 `9983223d06ec9e908bc1d575c8a3318366ef1f3ad0f980224f620f158b174a69`，原图SHA `62aa60a66f802d79567d9600913f75ee75a12af90f7e728340c426515404bfee`；DOO specialBytes=8，specialSHA256=`af5570f5a1810b7af78caf4bc70a660f0df51e42baf91d4de5b2328de0e83dfc`。根只读核该SHA对应八个零字节，即version0/count0；不作为R6新Open/GUI通过，实际新打开仍核完整原记录。


### 首轮集中结果与r1修复状态（源435bb13，追加事实）

完整三方READY已由根独立保存开发提交：A `7730bb21486158ce478828d56c9492e01863a259`、B `350e9b68d3a6e67fea6f05b14601dc04dc07c3b1`、C `435bb131b4629584ea8e8b01724f526cb0f8e9ed`。完整源为435bb131b4629584ea8e8b01724f526cb0f8e9ed，36项保护及FW/libs指针保持。

完整相关首轮来源为 `435bb131b4629584ea8e8b01724f526cb0f8e9ed`。根集中CPU与race各35主/15子通过、1主water桥失败、0跳过；observe/sceneimport/app/render四包的122主因同一C编译错误均未执行。不是158主已经跑完断言，也不是四包122项断言失败。

两崖坡shader的顶点/片元编译和各自spirv-val共4步骤均已真实通过；这只证明着色器编译校验，不是实际GPU执行。唯一GPU、产品构建、GUI/API新验收与本域保存/重开尚未运行。

原始发现见`tmp/acceptance-0.7.0/initial-findings-r0.json`（SHA256 `afa9e15edb5c56534e7cbd828021d3bb36a123e07948c6c9e137ce4f16af6772`）；CPU/race汇总分别为`tmp/verification/r6-related-cpu-r0/summary.json`（`fc6ccdde225805b5485cc1c3d512fe8b3a04d1b7c0fe2b803c7afb334724eef4`）及`tmp/verification/r6-related-race-r0/summary.json`（`227ecffb33b314ce9b913ebb8e9ca3edc4aa9cbc7ab57982d1ddf517d38bb8b7`）；shader回执`tmp/verification/r6-shader-r6-r0/result.json` SHA256 `d737ad2649d9de20b37fafb4470f5d3a2987f46cfc779f973bf89fd3f4b3e1f4`。

本批集中修复r1只由C改`internal/sceneimport/cliff_textures.go`预算失败错误作用域/阶段分型，A改water桥夹具；不删或弱化主合同。C预算前置拒绝尚无selected/实际来源/SHA，登记失败保实际selected/source/attempts及errors.As链。待A/C两方完整修复READY后，根拟集中复验water失败1主及前述四包122主，共5包123主；其余已过35主按435bb13原来源沿用，不冒后续最终SHA158主全重跑。

C修复只允许`internal/sceneimport/cliff_textures.go`及当前五入口/本追加段：texture-request-directory预算失败发生于I/O前，仅保请求/预算，selected/实际资源/SHA均空；registerTexture在真实登记失败时由其实际参数保全selected/source/attempts，Unwrap保预算等原cause。本轮不改7B净证、metadata成功语义、资源/格式优先序、坏源拒绝或任一合同主；不触R5报告/旧封存。A并行修桥接夹具。该段记录首轮事实与修复授权，不宣称修复已编译或复验通过，后续来源由根实际提交和运行回执再绑定。

### r1实际集中结果与r2整批修复授权（2026-10-24，追加事实与纠正）

本节在原审定正文及r0/r1历史追加段之后记新裁决，不覆盖 `bd3f55af77ca1711700402ed5a29e8e9955fa002` 保存的原计划或tmp冻结设计。当前修复基底为 `5a7475fe3c3b96482c66c493f625fe5f3bebc998`。根已保存 `tmp/acceptance-0.7.0/repair-authorization-r2.md`，SHA256 `c8ae6d663bb19a2a6c6306d11e38d26ae28af2dbd198dac7a6ff533133085aa0`；本文先登记该授权再实施本批修复，不是运行通过记录。

**已执行的来源与结果。** 三开发提交仍分别为A `7730bb21486158ce478828d56c9492e01863a259`、B `350e9b68d3a6e67fea6f05b14601dc04dc07c3b1`、C `435bb131b4629584ea8e8b01724f526cb0f8e9ed`。r0 CPU/race各35主15子通过、water桥1主失败，四包122主被C编译错误阻断。r1修复为A `da30c926e1f2c6d39e3f308b45ce51357365e060`、C `5a7475fe3c3b96482c66c493f625fe5f3bebc998`，编译错误与water桥已实际通过。r1原跑因render panic中止27主，同一来源另跑完整尾部后，CPU/race各113主120子通过、10主3子失败、0skip，123主均有终态；原35主15子通过仍沿435bb13，不能合称最终SHA158主全重跑或已通过。综合原件 `tmp/acceptance-0.7.0/combined-findings-r1.json` SHA256 `b79e7b8258c26fe31baacc4faf8f543d478160af733d0d0f696c8a5b72890512`。

两崖坡shader编译及各spirv-val共4步骤保持原来源通过。首次实际GPU已经创建3flight并完成37次真实读回（slot分布14/14/9）；主失败、2子通过/10子失败、0skip。真实client resize期望128×96而实际144×135，中止后续联合水/空间门；不能写成GPU未执行、全门已覆盖或已通过。真实0.7产品/GUI/API作者编辑及本域SaveAs审计/新PID重开尚未执行；已验EXE仍封存0.6.0。

**根批准的三项生产纠正。**

1. A保完整Query、NativeVisits/ValueReverse、Execution/Touched与normal写集；实际 `ChangedSurfaceCells` 由Position/Normal的float32位值真正改变点之incident cells，以及实际GroundCellPublication改变的材质消费者形成。候选读取上界不冒实际发布集；正负零按位区分，纯material/混合不能漏，17×17中心例仍只重建四块5/6/9/10，不扩大旧局部断言。
2. 原完整5808B0优先于旧API注释。`tmp/r6-candidate/new-b-native-closure-r0/pass-r0/005808b0.asm:105–150`（5809DE–580A53）明确先按z²+y²+x²、FSQRT和倒数归一辅助线normal；y/z先落float32、x留栈，线长与端点依原存储顺序计算。A修该辅助分支及独立参考，零长/非有限结果typed拒绝，gate=false不消费。**明确更正本计划嵌入API第937行附近“normal不额外规范化”的旧说法：辅助线必须归一；实体normal仍保源值，实体shader不增normalize。** 旧冻结API/JSON包保留历史身份，不能拿旧错误端点反推原生期望。原体和B旧原证报告的归一结论并未改变。
3. B仅专用raw cliff/同node receiver管线映射CCW，继续BackCull、原PTYP/PVTX/strip、flags/depth/blend/alpha。**明确更正原第144行附近“back-cull/CWfront”的专用映射假设，原生BackCull状态保持。** WC3→Kaiju一次XZY的det=-1；ground已将012/213换为上传021/231，Classic也在 `internal/render/model_classic.go:260–263` 每三角交换i1/i2，所以公共CW有额外一次索引奇偶补偿。专用raw没有该交换，不能沿用其CW或翻源indices凑结果。

坐标映射依据由B冻结诊断第5节给全链，根已复读：原首tri A=(-16,16,32)、B=(-16,64,32)、C=(-96,16,32)，PVTX012与源+Z normal同向；原矩阵后约为(-112,16,Pz)、(-64,16,Pz)、(-112,96,Pz)。XZY上传为q=(X,Z,Y)，该固定独立控例的eye=(-X,-Y,Z-1000)、clip=(-X/256,+Y/256,(1000-Z)/2000,1)，正高度viewport得到screen=(W*(1-X/256)/2,H*(1+Y/256)/2)。128×96下三个点约(92,51)/(80,51)/(92,66)，D=det(B-A,C-A)约-180，按屏幕向上有向面积-D/2为正，对应CCW；反向021或反射View[0]各翻一次符号。小于1e-4的源矩阵残项不改此符号。原 `5620B0@56229A–5622C1` receiver与Classic索引交换是交叉证据，首次GPU背景/正反颠倒仅是相符运行症状，不能从readback定义正面。B诊断 `tmp/r6-20261024/b-diagnosis-r2/diagnosis-r0.md` SHA256 `0dd33604a5ffe40870234d7dbda49aabf8e3bc3bf5a6056e9556ad01ccb302d9`。

**本批白名单及合同边界。** A七、B十一、C一共19产品/合同路径按根授权精确列项，C仅改 `internal/sceneimport/cliff_resources_test.go` 的既存raw主。合法无HANIM静态源CompileClassic成功是有效对照；独立RenderMode=1及sphere Shading=2负例同时证明专用raw保原字段/全层/UV/primitive，以及普通 `i.model` 实际拒发布。CompileClassic结构成功、ModelAsset.Unsupported说明与作者资格分层，不能据nil error解除发布门。reader、坏源策略、生产作者/保存均不改，不增主/工具/API。另仅维护五当前入口和本末尾段；shader/SPV、版本、scripts、FW/gitlink、原件、R5及旧封存全部保持。

**待执行复验。** 根已冻结 `tmp/acceptance-0.7.0/repair-selectors-r2.json`，SHA256 `0a16491058d2990e9c35089af6cb0e471628468fa9f74312894035d662810201`，4包26主（cliff6、render17、sceneimport1、app2）CPU/race及唯一完整GPU主。GPU夹具先固定真实client128×96→192×128→128×96，test-local操作其实际HWND并核client/outer/WM_SIZE，不能借FW SetSize缓存outer覆写改期望；正反/反射、点/归一线内部及邻点等在运行前冻结，容差/边带不放宽。全部三方修复和合同READY后由根保存来源并集中运行；当前没有r2运行通过。源码目标0.7.0，完整V3及旧GUI seek未验项保持。

根另只读统计冻结Western W3E原件：231361点中RampFlag=0、水10841、blight=0（`tmp/acceptance-0.7.0/western-flags-r0.json` SHA256 `ae91056660b43a5614facfb2b4efd93c317b5decc08f7cb5ccbdbcdc54243279`，原W3E成员SHA `2234e5573fec4243e0f960bfc5fc134ae0a7251a5a2aa45de3a96238057b32f5`）。`western-candidates-r0.json` SHA256 `bf85e336b0eb23f3a3bed36231f90ac98bee6e58b877bcb072bc1f8d26ae4470` 仅列保守干崖候选，首(260,102)，不授真实作者资格。此图后续只可证明实际可达的新dry cliff域；ramp按独立CPU/既定覆盖层分别记，不能冒Western真实ramp画面已验。这是原件输入事实，没有新解包、产品Open或GUI通过。

**C修复源码收尾状态。** 既存 `TestR6SceneImportCliffRawSourcesKeepAllStaticLayers` 已保原raw导出/两纹理逻辑绑定断言，增加完整手写positions/normal/每层UV/材质与primitive数组期望、合法ClassicNoAnimationTree对照，以及RenderMode/Sphere两个独立原字段负例。两负例先核专用raw完整保留，再要求Classic结构成功和实际 `i.model` 精确发布错误、零model/cache/texture登记及唯一实际源读取。只改该合同文件并gofmt，生产reader、资格、真实错误链与另一个typed资源错误主保持；无新主/selector。当前六文档已维护实际r1/GPU失败与本r2授权，不预记A/B全部READY、修复提交或集中运行通过；根在三方完整READY并保存来源后才启动已冻结26主CPU/race及唯一完整GPU。本阶段没有运行Go/type/test/build/shader/GPU/GUI/API或Git。
### r2 receiver几何边界与最终范围（2026-10-24，追加澄清）

根在任何r2验证开始前批准 `tmp/acceptance-0.7.0/repair-authorization-r2-clarification-r0.md`，SHA256 `88152cf825b2ab51bfc1a1b8f99726e45868e30ac261e684d56ffbe0afc9152a`。本节追加原r2授权之后的窄接线补全，原授权、冻结设计、上方原19路径记录及三方旧READY均保留历史身份；当前最终范围以本节为准。

A的 `ChangedSurfaceCells` 保实际Position/Normal位变与实际GroundCellPublication材质发布差异的并集，ground必须消费全部这些格，不能从A删除材质消费者以省receiver。B在原十一条之外追加第十二条 `internal/render/renderer.go`：保原height receiver计划；对由ChangedSurfaceCells带来的额外receiver，仅比较同cell既有旧/新 `SurfaceTriangle` DTO，只有Points身份、Position/Normal位模式（包括正负零）或NoSurface可见性实际改变才额外更新。纯纹理/变体未改变接收阴影几何时仍复用receiver。非NoSurface错误必须传播，所有比较及失败检查在资源分配前完成；不新增math或API，不放宽旧局部/原子性合同。

最终为A7+B12+C1共20产品/合同路径，另C六文档，总26路径。根已冻结的CPU/race4包26主名称和唯一完整GPU主保持，不扩大验证；其中已有三材质与两shade合同覆盖该边界，`renderer_test.go`四块期望仍不改。shader/SPV、版本、scripts、FW/gitlink、R5及旧封存保持。

此次C只同步六文档，已READY的 `internal/sceneimport/cliff_resources_test.go` 7883B、SHA256 `8ef59f422110846d85d8568b982d2fa4aa0f6cd3014f531b7245fddd0ee9e636` 原字节保持。旧ready-r0/manifest-r0保留，新文档另交ready-r1/manifest-r1；本次不运行测试/构建/GPU/Git，尚无r2运行通过。
### r2集中实际结果（来源a63a580，2026-10-24，追加事实）

r2三方提交已保存：A `c0a8392`、B `1e93e4a`、最终C及完整来源 `a63a58061007da4dd08ba91c07f2ac3efd564c42`。根按冻结26主集中CPU/race，各26主全部终态，24主29子通过、2主1子失败、0skip，源码保持。两失败主为`TestR6CliffJointApplyFailureAndRetry`（“cliff与water后绑定”子例）和`TestR2ShadowBitmapEventsAndShadowOnlyGuards`。

本次唯一GPU真实设备/三flight已创建，client128×96实际核对通过；serial1/slot0已完成fence并复制49152B，随后交换链重建导致Present=false。未形成任何CaptureCompleted双门回执，像素断言及后续门均未执行；不能称0 GPU读回，也不能把一次读回冒成功画面。根[GPU分层澄清](../tmp/acceptance-0.7.0/gpu-r1-layer-clarification-r0.md) SHA256 `4ed83afc65efd4dd072d3d3ede63875b1566e0e3953b718f7f4bb8a895d8ffe7`更正原汇总“0完成读回”的不精确说法，原件保持。GPU运行目录为`r6-related-gpu-r1`，不要与修复批编号混淆；旧5a7475f/r1批的37次读回和失败独立保留。

综合原件 `tmp/acceptance-0.7.0/combined-findings-r2.json` SHA256 `4afeee2b3cf99942329c505424f4f3f2164052352477c9ac1aec5224c1ab757e`；CPU/race summary分别为`a4d5d8d8be1c09ec81deddf18a1c0db465ae961e97bd45b843270edc7f17b698`、`efe8e6ad265f7b1ddee025dab3de4f4c349534cd492f77da3c5ef9ff051bcf68`，GPU summary为`73974423da3c1673b003e7c03403f619c0f27baf3e1e93b69f53e695df54f78e`。全部失败原件/旧READY及前序来源保持，不合称最终SHA158主全重跑/通过。

当前A/B只作三处静态诊断，尚未批准新修复；本次C仅维护六文档事实，待根给最终r3范围后合并一次READY。r2原20产品/合同+六文档范围与澄清是已实施历史，不自动扩为r3权限。真实0.7产品/GUI/API作者、SaveAs审计/新PID验收未执行；已验EXE仍封存0.6.0，完整V3/旧GUI seek未验边界保持。本节不覆盖任何原历史或宣称修复通过。
### r3整批合同修复授权与待验（2026-10-24，追加记录）

根已保存 `tmp/acceptance-0.7.0/repair-authorization-r3.md`，SHA256 `cddd2cf61d97ffd6a1aa0a6ed22a07cefecd8d32f3fae0ce1718436301f101ef`，基底仍为 `a63a58061007da4dd08ba91c07f2ac3efd564c42`；此为上节静态诊断之后的新授权。B只改`internal/render/cliff_lifecycle_test.go`、`shadow_bitmap_test.go`、`renderer_r6_gpu_test.go`三个既有合同，C仅原六文档，总9路径。A及生产、公共harness、FW、shader/SPV、版本和接口保持，不把夹具修复称生产修复。

CPU两合同只补实际前提：晚绑定先形成真实浅水RGB梯度/候选，再命中目标绑定失败，原回滚/退休/同delta重试保持；ShadowOnly变drawable提供合法白色/Opacity255/scale1 Appearance，保原驻留GEOS/材质run、可见对象和事件拒绝。

GPU三次固定client调整后显式RemakeSwapChain，核返回、正drawable、真实Extent/Images；新View/客户区/离屏目标身份建立后，无CaptureRequest提交真实准备探针并核同identity fence完成与Present成功。探针独立记录，不算PNG、42控点或三flight覆盖；失败立即失败，不用固定睡眠、吞CaptureFailed或失败截图重试。之后完整真实capture的双门、原MDX/控点/容差/phase/队列/旧包/恢复及联合空间门不变。一次GPU读回不冒双门画面成功。

全部修复与文档READY、根提交并冻结来源后，按 `tmp/acceptance-0.7.0/repair-selectors-r3.json`（SHA256 `aa5547205987fbcf7d7c5bb53c4db31cab54a30713c009674e0e3d7b17dc0326`）集中CPU/race两主：`TestR6CliffJointApplyFailureAndRetry`、`TestR2ShadowBitmapEventsAndShadowOnlyGuards`，及完整唯一GPU主。已过且未受影响的24主及其它历史相关结果沿原来源，不拼成新来源全套重跑；当前不预记r3提交/通过。r2原件及GPU分层澄清、旧READY/事实稿/本计划全部历史保留，完整V3仍未完成，真实GUI/保存及旧seek未验边界保持。
## R6 / 0.7.0限定模块最终分源验收（2026-10-24追加）

根判本批限定模块通过，完整V3未完成。最终产品来源`b6721a2ea7985c6b23278584852378d2079736ca`、版本0.7.0、EXE16799744B/SHA256 `f3d58a418963c5a66ec048ecf42f2610cef3077f302fb68ea68a52bdc0c939f5`。[0.7验收报告](ACCEPTANCE-0.7.0.md)为本节完整事实入口；本计划原审定正文、实施澄清和r0/r1/r2/r3失败与授权全部保留，不反写历史。

[最终逐名覆盖](../tmp/acceptance-0.7.0/concentrated-results-final-r0.json) SHA256 `6fbbaf577cbcbf6e6648b2e13a303fdbc601d325f2946bed15de91ea3f1327f7`：CPU/race各158主按最后实际来源均闭合，不是最终SHA全套重跑。r3两主各2主9子全过；完整唯一GPU1主12子全过，44次图像fence复制slot0/1/2为17/13/14，3个无截图准备probe独立列记、不计像素/flight覆盖。两shader沿原四步通过来源；生产构建ready/source preserved。原失败保留，特别r2实际49152B读回但Present=false的独立澄清不能倒改成0GPU工作或通过。

[真实窗口汇总](../tmp/acceptance-0.7.0/window-summary-r0.json) SHA256 `8368a3703c8d4be04bbc82df1ed963a4bfd61810e7bb7b4254e960fd64a11a90`绑定9张PNG的实际字节、新sample、双门和三派生hash。Western原RampFlag0，仅实际验dry cliff：(260,102)low14+256/Undo/Redo原7B与hotPNG精确；GUI拖动Rev4→6确改5点，brush.end Noop只封笔，Rev7整笔Undo回API热图。同Doc Scene1→2保hot；助手30s超时未重发，原Job36.962s成功，与约209ms暖外部含HTTP/轮询观察分列；Touched/CopiedBytes/新建复用退休详报告，不冒纯GPU/鼠标出光或FPS。

唯一GUI SaveAs仅W3E/WPM，独立归档/写集/WPM审计通过；修改前Rev1、Rev7与新PID冷态完整3686400格selector3零差，期望在编辑前冻结。cells来自公开冷基线及独立dry热reference零delta，不冒原生全图冷算法oracle/原手工WPM byte恒等。新PID145384同EXE重开副本，保存SHA与点7B精确、作者clean/历史0、真实cold PNG通过；不要求它复现旧Doc热normal历史。两PIDexit0/crash0、剩余0，460来源输入/36保护保持。[最终保护](../tmp/acceptance-0.7.0/final-protection-r0.json) SHA256 `ca007c8e90e46c70d3aa72d794e44523e48ea7d8465bda57a13ea1f332d70877`。初次token1呈现旧诊断保留，成功按当前完整身份双门核定，不称全程零错误。

完整V3与旧GUI动作内seek输入、局部灯/anchor globals/现场数值环境和开关、WESTRING自定义资源、特殊模型/岸浪/完整环境/G3等继续后续总路线。R7仅只读候选，尚未授权实施。本次仅维护七文档，不改产品/合同或重跑验证；根后续保存维护提交与bin封存清单，当前不虚构身份。R5及旧封存不改。