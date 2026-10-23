# R7 / 0.8.0：现存荒芜地表冷预览与直接暖派生正式待施工计划

## 当前限定验收完成记录（2026-10-24）

根已判本计划限定模块通过，产品来源`380cd5b10d0aef0901baf4c0136e3ec6dc885073`、版本0.8.0，完整V3未完成；完整事实与未验门见[0.8验收报告](ACCEPTANCE-0.8.0.md)。原标题和下方914728e初版正文保留其计划身份，历史各段“当前/待验”只指各自记录时点，后续状态以本节为准。本次正式授权仅维护原六文档并新增ACCEPTANCE-0.8.0七路径，不重开产品施工或验证，R6及更早报告/计划/封存不动。

初版计划提交914728e后，60路径按固定新A19/B24/C17完整实施，初次来源d68b4cf；r1来源1596939补真实R6 layout点/cell显式上限及terrain.view发现性，并在原预算主补实际prepareBlight全入口；r2来源c4c6954将该私有fixture普通ground修为4×4有效atlas；r3来源380cd5b再完整核资源链，修mock字典为规范小写反斜线键。原断言、主名、数量与原子性未放松，首轮及r1/r2失败均保留。[逐名汇总](../tmp/acceptance-0.8.0/concentrated-results-final-r0.json) SHA256 `add7ae7c9ad27b0914ce9d926f8c7dc21ef4053995a021e606d30c43171c4f19`：CPU/race各78主按75@d68、2@159、1@380最后实际通过闭合，不冒最终SHA全套重跑。GPU沿原d68一主18子：29次图像复制8/11/10；36次observer完成12/13/11含7无复制帧；2次独立无截图probe另计。

独立fixture r1工具已编译/生成/另次审计，17×17真实Open已核Ordinary真实来源Lords_Blight.blp512×256 Extended=true及完整flags/Profile/CatalogHash、9quad；摘要CPU Prepared与同Doc实际completed/presented Receipt、BlightSampleHash及PNG分别对齐。[窗口汇总](../tmp/acceptance-0.8.0/window-summary-r0.json) SHA256 `e82aed1e4077437fb934e8529db022310fb7bc961bd1b2aa831bcaeaeddb15d0`：12PNG、11次完整289点7B，菜单关/开、合法14,14高度/纹理、UndoRedo、ShowOff热恢复与ShowOn热PNG通过。实际恢复为RestoreRevision5/ReplayCount0，未冒GUI四尾回放，完整tail沿CPU/GPU来源。

原计划有两项验收预期失败并保留：clean(13,13)遗漏完整±129/H7资格闭包，首拒绝cell3,2；根执行前另存声明改14,14，不修改产品或旧fixture。最终原289点/PNG已精确还原但clean=false，Dirty/DerivedDirty=true来自原全0WPM与native冷核不同及首次物化义务，符合原R2合同；不能强改产品或新增SaveAs清脏。A/C只读诊断与两格Save3说明见报告，不称完整WPM oracle。原marked/halo负例作者前拒绝、作者保持。

可见PID181936正常exit0/crash0、剩余0；隐藏助手exit-1、near-off绑定/退出UIA工具失败及初次token1旧呈现错误分列，非全程零错误。[最终保护](../tmp/acceptance-0.8.0/final-protection-r0.json) SHA256 `c92f1134ae7c3bcf779749e6dee24e8ebc7c482bb8073de39acba251e24e9d4c`核492产品输入、54原件/旧封存保持。根先前缺import误判及shader DateTime工具误判已澄清，实际原件保持，不追改提交。

本批无SaveAs、完整WPM逐格oracle、保存后新PID重开、普通FPS或原D3D8整帧等效。固定新三人**GPT-6.1 Sol/max**仍为A `v3_math_fresh_sol`、B `v3_render_fresh_sol`、C `v3_integration_fresh_sol`，旧三人退役、不派生，根只协调/验收/串行Git。R8只有tmp规划/补证，尚未授权产品或正式计划施工；完整V3、旧GUI seek、special/shore/层坡水/完整FX/局部灯/anchor globals/现场数值环境与开关/全局sort/进程共享随机生命周期及G3等长期未完成项继续保持。

## r1窄验结果与合同夹具r2追加记录（2026-10-24）

r1修复已保存为`159693944b2c048971a3e9e15a12e69e52e67971`，根收齐3主窄[CPU](../tmp/verification/r7-cpu-r1/summary.json)/[race](../tmp/verification/r7-race-r1/summary.json)：各2主通过、1主失败，14子通过、2子失败、0跳过。`TestR7BlightRecoveryCatalogAndFullTail`及`TestR7TerrainViewCommandValidation`通过；唯一失败为预算主两个正例的前置ground夹具仅1×1，被R6 ground-atlas四行4/8列规格拒绝，尚未进入prepareBlight，随后increment仍0。初次失败与r1失败按各自实际来源保持，不据此放松生产门或伪记完整冷准备通过。

根按[集中修复r2授权](../tmp/r7-20261024/root-coordination/repair-authorization-r2.md)仅授权C修改internal/sceneimport/blight_catalog_test.go及原六当前文档。r2将grounddir/ground.tga改为完整4×4四行四列atlas，独立荒芜x.tga仍为1×1；原25点/16quad上界、25点/零quad、联合目录恰好/差一字节、canonical形状拒绝及不发布半资源/作者修改断言保持。静态逐段核r6CliffPrepared的5×5/三份完整点数组、builder预算/目录、TGA完整正文与ground atlas、预装Ldrt runtime对象、平坦R6选择及cold State、同layout/同stamp的prepareBlight资源/显式数量/联合预算入口。该复核是源码层，运行结果仍待根；不改生产、工具或其它合同主名。

独立fixture r1已由根[编译/生成/另次审计通过](../tmp/verification/r7-fixture-r1/summary.json)，productExecuted=false且前后来源保持1596939，产物在bin/0.8.0/acceptance/synthetic-r1；[独立审计](../bin/0.8.0/acceptance/synthetic-r1/fixture-independent-audit-r0.json)核原289点7B、9mask及六成员。工具从真实客户端冻结的[输入声明](../bin/0.8.0/acceptance/synthetic-r1/fixture-manifest-r0.json)为Lords_Blight.blp、512×256、Extended=true、war3.mpq、SHA256 `29d7194683dd2346172b06cf9a0157b32548f825e98be5853b4e94cc9893d35d`；不是产品实际Open已选来源，仍须Snapshot.Blight与同Doc真实completed/presented Receipt、BlightSampleHash及PNG。原r0失败、r1源码、全部产物及本计划初版/R6旧封存保持。

当前r2修复源码已写，仅本人gofmt、尚未复验。根保存后按[一主冻结选择器](../tmp/acceptance-0.8.0/selection-r2.json)仅集中`TestR7BlightBudgetPreflightAtomicity`一主CPU/race；恢复与observe按1596939、其余未改已过合同及实际GPU按d68b4cf来源沿用，不冒最终SHA全套重跑。产品构建与真实GUI仍待根，0.8未验产品；完整V3、旧GUI seek、special/shore/FX/G3等长期未完成项保持。以下r1交付及初次实施记录保留当时待验语态，当前状态以本节为准，914728e初版正文身份保持。

## 首轮与r1源码交付记录（该时点尚未窄复验）

初版计划提交`914728e0fe392490c3d8729b611ceb6b0a1fc6ae`后，全组三模块已保存为`ebcf59e`、`8ed6023`、`d68b4cf`，初次完整开发来源`d68b4cf92bb25739218c6870449f39cb50e828a1`。下方“初次实施交付记录”保留源码交付时尚未运行的历史语态；当前状态以本节为准，914728e初版审定正文及R6报告、原计划、旧封存保持。源码版本0.8.0，最后已验产品仍0.7.0，R7真实GUI尚未执行。

根已集中收齐[CPU原件](../tmp/verification/r7-cpu-r0/summary.json)、[race原件](../tmp/verification/r7-race-r0/summary.json)及[实际GPU原件](../tmp/verification/r7-gpu-r0/summary.json)：CPU/race各78主中77通过、1失败，2145子通过、0跳过；唯一失败`TestR7BlightRecoveryCatalogAndFullTail`，原因是显式MaxPoints/MaxQuads缺省0。唯一实际GPU1主18子通过、0跳过，observer三flight成功完成12/13/11（含不复制图像的帧）；实际图像fence复制29次，slot0/1/2为8/11/10，另2次独立source无截图宿主准备probe不计observer；LOD/二维UV/wrap、alpha/depth、逐chunk顺序、空批/显示、暖态/完整tail、旧包/resize按首轮前独立期望执行。以上均绑定d68b4cf，不冒后续SHA全套重跑、原D3D8整帧等效或普通FPS结论。

根源审另确认生产prepareBlight也漏填数量上限，原资源合同只走loadBlight/算术而漏完整冷准备入口。现按[集中修复r1授权](../tmp/r7-20261024/root-coordination/repair-authorization-r1.md)，C仅修改blight_catalog.go、blight_catalog_test.go、app/blight_recovery_test.go三路径：以同份已编译R6 layout的Width×Height和CellWidth×CellHeight给显式MaxPoints/MaxQuads，0仍是实际0上限；原字节及R6/R7联合预算保持。在原`TestR7BlightBudgetPreflightAtomicity`补真实R6冷准备→实际prepareBlight的全25点/16quad上界、25点/零quad正例、联合目录恰好/差一字节、canonical形状拒绝及不发布半资源/目录/作者修改合同。A仅在原observe两路径补version capabilities的terrain.view发现性及原主子合同，B源不动，不加主名或路由。当前修复源码已写且只做本人gofmt，集中修复窗口尚未闭合。

更正根源审记录：此前“blight_texture_levels.go缺render导入”判断不成立，原文件、READY及开发提交实际已有导入，首轮实际编译亦通过；撤回该项，不改该文件、不改写历史提交信息。根shader工具r0还曾将JSON自动解出的DateTime转字符串再Parse而丢时区/亚秒，错误拒绝保护检查；原件实际未变，[shader工具r1](../tmp/verification/r7-shader-r1/result.json)按原DateTime核54项通过并生成/校验受控SPV。旧工具失败与全部原件保持。

[独立fixture r0](../tmp/verification/r7-fixture-r0/summary.json)已由根编译成功，但首次生成中HasSource规整slash后命中、ReadSource不规整收到slash候选而失败，尚未生成地图或运行产品GUI；这不是产品gamedata资源缺失。C完整复制五文件到[r1工具目录](../tmp/r7-20261024/c-acceptance-fixture-r1/README.md)，仅统一HasSource和ReadSource的反斜线成员名传参；Requested/Selected逻辑名、实际members、全部原7B、四点/九cell mask/UV事前期望、近远相机及clean作者点不变。[原expected-r0.json](../tmp/r7-20261024/c-acceptance-fixture-r1/expected-r0.json)保持同字节；r1未编译、生成或审计，r0源码/失败日志/bin失败目录不覆盖重用。

全组修复READY后由根串行保存，再仅集中CPU/race窄复验变化或失败的`TestR7TerrainViewCommandValidation`、`TestR7BlightBudgetPreflightAtomicity`、`TestR7BlightRecoveryCatalogAndFullTail`三主；未改已过合同和实际GPU按d68b4cf来源沿用。根随后构建0.8产品，在bin全新目录运行独立工具/另次审计，再执行真实GUI冷显示、ShowBlight菜单关/开新env/new sample、原作者不变、既有合法域编辑/拒绝保护、同Doc保hot和正常退出。实际Open必须核Snapshot.Blight的CPU资源事实，再关联同Doc真实completed/presented Receipt与BlightSampleHash/PNG；不以离线预期代实际来源。上述窄复验、产品构建、r1生成/独立审计及GUI均尚未执行。Western全WPM/SaveAs/FPS不重开，完整V3、旧GUI seek和长期未完成项保持。

## 初次实施交付记录（2026-10-24，该时点尚未运行验证）

根已将以下1–12节初版审定计划保存为`914728e0fe392490c3d8729b611ceb6b0a1fc6ae`，并以[整批实施授权](../tmp/r7-20261024/root-coordination/implementation-authorization-r0.md)授权当前固定新A/B/C的60路径、C独立fixture工具及原六文档维护。以下初版的“仅文档授权/产品冻结/新主未编写”等表述保留其提交时历史；当前施工状态以本追加记录为准，原规范和未完成长期目标保持。源码版本目标0.8.0，最后已验产品仍0.7.0；没有已验0.8产物。

C17生产/合同路径、12个新主及独立合成图生成/审计工具源码现已编写；仅格式化本人Go，未运行Go/type/test/build/vet/list、shader/GPU/GUI/API或目标/IDA/CRT。A/B按各自owner实施，C不代签全组三方READY。工具源码及事前期望见[夹具说明](../tmp/r7-20261024/c-acceptance-fixture-r0/README.md)和[完整独立声明](../tmp/r7-20261024/c-acceptance-fixture-r0/expected-r0.json)，当前未执行或生成地图。其四点/九cell与两mode PackedUV绑定[根事前手算表](../tmp/r7-20261024/root-coordination/gui-mask-oracle-r0.json)，SHA256 `4c107e5a37e39014f17e089d7cef9ec78482dfca436af5cb538d35df7bfdf326`；所有实际原尺寸/客户端源与SPV SHA必须在根生成阶段从真实输入冻结，再由真实Open资源摘要核对。

根另已审定[实际资源只读摘要补充](../tmp/r7-20261024/root-coordination/implementation-clarification-r1.md)，SHA256 `f10f4dbe191b6835d48997a0d2775e060e7a36f0442df124042cfd0ac1973d58`。在C原17路径内增加`Snapshot.Blight *BlightResourceSnapshot`：所属DocID、十六进制CatalogHash、Outcome、NativeObjectPresent、Requested/Selected、实际constructor-selected ResourceSource（stock为空）、完整NativeSamplerFlags、OriginalWidth/Height、Extended、完整BlightProfile及PreparedQuadCount。该自有有界摘要只复制同State锁下已安装CPU Prepared；无prepared、错Doc或loading为nil，不做I/O、不含pixels/大mip列表、不加route/Observation方法、不进入用户GUI流程，也不另造Applied bool。它不是GPU接纳/呈现证明，根仍须另关联现Render.Status、同Doc实际completed/presented Receipt、BlightSampleHash及PNG。所有权/stock空源/错Doc与恢复分层子合同加入原`TestR7TerrainViewCompletedFrameAndRestore`，60路径和78主数量不变。

根仍只协调、审定、集中验收和串行Git。C交付后冻结本人文件等待根审定；全组三方READY后由根集中shader生成/val、相关CPU/race、唯一GPU、构建、夹具生成/独立审计和真实GUI。R6报告、原R6计划、原图/V2 config/研究原件及旧封存不改；本追加记录不将源码完成写成运行通过。

## 914728e初版审定正文

2026-10-24。本计划由已审冻结草案正式落档；**本轮只获六份正式文档维护授权，仍未授权产品实现、版本更改、fixture工具编写或运行验证。** 产品仍为已封存0.7.0，产品来源`b6721a2ea7985c6b23278584852378d2079736ca`；0.8.0只为R7目标。根审定六文档并独立提交计划后，才另一次授权全部精确白名单实施；新A/B/C全部生产和合同READY后，由根集中执行相关验证，不逐改测。本文中的产品签名、路径、新测试和验收步骤均为待施工约定。文内`tmp/`、`bin/`和源码路径均以项目根为基准；可点击相对引用已按本文件位于`docs/`修正。

## 1. 基线、目标与边界

R6限定模块已经分源验收并封存：维护提交9b69d14aeeeafa94f69031bce8bf6e046bb1664d；1189项清单SHA256 3bf17b9d6a1fadc9e650c6b304154732ecc07c37ed245cfb4233415133832a13。R6验收报告、原R6计划、产品、9PNG/保存副本与最终汇总已入本批54项计划前保护，记录见[54项计划前保护](../tmp/r7-candidate/root-coordination/protected-inputs-before-r0.json)，SHA256 d7a1a4297eaa0bba5fb74b2b1b7554123b308ed4001264141dd44415e8d2b200。后续只写新R7计划和当前入口，不再追加R6文档或更动任何封存。

本批完整范围：现存W3E v11荒芜独立地表子批冷显示、既有合法height/material直接消费者的同笔暖更新、ShowBlight显示开关、三checkpoint内的暖态恢复、真实completed BlightSampleHash及小合成地图GUI正例。保既有作者7B/全N palette、height/material双表和完整halo、R2 pathing/保存核；不新增荒芜刷/0x20作者位、随机改邻/旧版迁移、puffs、热theme/资源替换、special/岸线/G3等工具，不扩大作者资格。

完整V3仍是总目标；局部灯/anchor globals、全局sort、现场FPCW/设备边表/开关、共享RNG、完整FX/环境/特殊模型等显著保留后续，旧GUI动作内seek输入未验项不由本批API替代。性能不成为永久省略效果的理由，本批也不产生FPS或原D3D8整帧像素等效结论。

## 2. 原生事实与明确V3裁决

| 项目 | 原证与采用边界 |
| --- | --- |
| 5EE470收集 | 独立遍历chunk cell，x外/y内；四角BL/BR/TL/TR的bit分别2/1/8/4，读B4的0x20，原mask非0即发布，不经普通GroundCell/SurfaceTriangle可见门。PackedUV=0仍可能有quad；空批classF0/无handle，非空FE。 |
| 几何/UV | 原四角Position/Normal按word复制全chunk主geometry，不重采H7、不加Z/normalize；UV由A保原mask/variation/Extended、quality、边表与FST落点，原indices=[0,1,2,2,1,3]。独立bounds/原序，不把record序当row-major tile map。 |
| 0x400与整体ground门 | 原per-chunk普通层后提交该chunk blight，固定blend2，普通group=0仍检查。当前显式profile整体ground=true，ShowBlight映射0x400；本批不加整体ground控件或全局sort。冷收集/热派生不受显示开关影响。 |
| 5ED480→508D70 | tileset单byte %c、TileSets第1字段、260字节输出；字段0是显示名。缺section/key/字段输出空buffer仍交loader；不是MiscData[Blight]Texture。 |
| 5ED540及原loader | TGA→BLP首非NULL；正常flags0000000E，模式取成功对象原尺寸signed(width)>height。NULL不改旧mode/平均色；冷ctor mode=false。 |
| NULL实际绘制对象 | stock2/档1：8×8 RGBA(255,0,0,128)，ARGB80FF0000/full flags80FF0001；不写回原+468、不按stock尺寸重算mode。 |
| 挂载/错误 | 原全局820004挂载与每个像素精确懒时点未重研；沿V3既有map-first/客户端归档顺序、typed整配置门。每suffix高优先命中坏不换同名低源，保BadRead/BadDecode后下一suffix。 |
| eager适配（根已审定） | 私有wrapper先完整初始容器+实际首个待用基级eager decode；失败可记录后下一suffix。成功锁源后其余原mip/外挂/生成/查询/容量/GPU失败硬失败，不改选。原叶含真实解析/回调，但本适配不冒原精确像素时序，也不以R6 probe等价代替。 |
| LOD映射（根已审定） | 原word BF004189；独立fragment的texture(s,uv,uintBitsToFloat(...))，物理sampler bias0。相同mip/filter/address/导数/设备约束下按Khronos LOD公式相加；不是D3D8整帧oracle，不改FW。 |

A原式和完整原叶见[A冻结源审](../tmp/r7-candidate/a-native-closure-r0/native-closure-r0.md)及[接口事实](../tmp/r7-candidate/a-native-closure-r0/interface-facts-r0.md)，其22个完整入口和7项常量为已闭静态源审范围；B纹理原链与后端候选见[B冻结源审](../tmp/r7-candidate/b-native-closure-r0/native-closure-r0.md)及[后端方案](../tmp/r7-candidate/b-native-closure-r0/implementation-candidate-r0.md)；C现源逐行审查与资源分层见[C源审](../tmp/r7-candidate/c-integration-scope-r0/scope-r0.md)及[52项来源索引](../tmp/r7-candidate/c-integration-scope-r0/source-index-r0.json)。LOD映射另绑定[根审定说明](../tmp/r7-candidate/root-coordination/vulkan-lod-bias-r0.md)。原始转储优先于旧摘要；5ED240不是texture loader，而是旧版/显式palette变化触发的全点blight后处理。v11不重放其5×5/RNG副作用。原研究正文留在冻结输入目录，不复制到docs。

## 3. C冷资源闭包与错误原子性

以真实`UI/WorldEditData.txt`源bytes按TileSets实际key物化字段1，保raw字段、明确missing/empty/value/unresolved及源SHA；不读config内容、不用gamedata旧静态映射、不回MiscData。配置整体坏仍typed拒绝，不把坏配置当Missing；合法字段不随意禁文件名字符或数值字符串。空路径仍实际尝试`.tga`和`.blp`。

每候选独立按map→war3patch→war3xlocal→war3x→war3优先。存在查询错误不当false；实际读到bytes才有SHA；BadRead保真实归档，BadDecode保初始容器/基级阶段与bytesSHA。相同suffix不跨坏覆盖回退。初始全部NULL成功返回明确NativeNullFallback、完整attempts与可见诊断，不能说普通纹理成功或把bad写Missing。context取消、算术/预算和来源身份漂移始终硬失败，不用下一候选绕限制。

首级构造成功即锁唯一selected/source。Extended独立取成功逻辑源原宽高的有符号比较，例如原2:1降到1×1仍保extended；不是用quality降级或stock尺寸算。其余mip/外挂/生成/查询/容量/登记/GPU失败保持selected/attempts/typed errors.As链，不换BLP、低优先源或stock。R5/R6严格资源入口不改。失败初始候选临时像素/声明释放后才进入下一suffix，保留attempt目录和真实源身份；预算/cancel从不变成NULL，首级成功的已预留像素直接交后置mip步骤，不重复解码/登记首级。

Ordinary完整flags0xE保mips、linear min/mag/nearest-mip、UV wrap和原alpha；NULL flags80FF0001仅一级MaxLod0/linear/clamp及alpha128，不能套ground0x11单级/NoAlpha、水蓝色或cliff opaque红。TGA实际外挂顺序、BLP所选source级/完整原mips、现有明确补充的缺级生成和误标alpha派生输入均保来源，不重排/裁剪atlas。后置坏资源不得被可生成级掩盖。

物理TextureAsset与逻辑对象/来源分开，profile与资源身份含实际源/SHA、outcome、完整flags、首保留级及逐mip、原尺寸/mode、UV质量、固定bias word/位置及实际受控fragment SPV SHA。C调用B `DefaultBlightProfile`、`BlightResourceKey`后给A Definition，不伪造shaderSHA/epoch，不按同RGBA合并ground/water/blight逻辑对象。

在`prepareCliffs`后、最终Scene.Textures枚举前物化。生产始终提供真实BlightSource/Definition/State，即使0quad也保规范空draw身份；没有source的旧内存夹具是模块未准备兼容域，不能让生产资源失败借nil绕开。冷候选失败不发布半Prepared、不改作者/历史或旧applied场景。

## 4. A唯一API、所有权与冷热更新

A拥有新`internal/war3/blight/**`。Definition只包含真实ResourceKey、独立Extended及UVQualityCache；C/B不得自己做mask/UV/packedXY/H7/normal公式。ColdInput借原canonical GroundSnapshot和同Stamp/Layout的R6全点State，输出不可变局部COW State。

A的Update接受Before、完整PointChange与**同笔真实cliff.HeightPatch**；Surface.Next是最终全点态。即使只material或对象-only空terrain变化，仍核所有Doc/Stamp/Layout/SurfaceKey/Definition；真Noop不造作者代。不得用可见普通SurfaceTriangle替全点几何，也不得只看ChangedSurfaceCells漏0x20/variation消费者。

热依赖保原访问/候选/实际输出三层：height按R6 NativeVisit∪ValueReverse全读写域与实际位变点更新incident blight；0x20影响最多四个cell，variation仅该point作为起点的一个cell，ground low4可能调用完整chunk但正文不变。same值geometry复用是V3所有权选择，不冒原KKWE跳过调用。空批移除要真实清几何/handle/范围贡献，不把旧容器count当仍可绘制。

暖Update、对象-only更新和Prepare hash严禁逐笔/逐帧扫描全图blight记录、全7B或导出完整数组。只沿同笔R6实际闭包＋净patch四邻/起点及chunk页COW，派生身份增量更新，完整Count/Owned缓存并局部调整；冻结帧hash组合预缓存chunk/draw身份，不每帧重hash全顶点。冷Compile/低频恢复可全量导出且单列成本，不能混成暖性能。

ExportChunks返回调用者自有切片，热只导出明确Changed/Removed chunks；State.Clone可O(1)共享只读root。State.Cost缓存完整Owned/全量Export及几何计数；EstimateUpdate/Patch.Cost只收窄本笔ExportBytes，不能污染State完整恢复预算。UV质量与同scene GroundProfile必须匹配。普通ground UV实现不迁移、不重构，blight独立实现原式。

## 5. B最小scene/draw/sampling与预算

B InitialScene新增Blight *BlightSource，字段为Definition、State、Texture{Texture,SourceKey,NativeSamplerFlags}、Outcome、Extended、Profile；无第二canonical7B。DefaultBlightProfile(GroundProfile)取实际embed shader SHA、BF004189和片元实施位置；BlightResourceKey在C构造Definition前调用，B Open/restore复算，不能信任任意ResourceKey。

新增独立SamplingNativeBlight、ModelSampler=false。复用现terrain.vert SPV，仅新增blight.frag及根生成/spirv-val的受控SPV。片元一致控制流用原bias word，物理FW sampler保持bias0/无aniso；NULL单级夹取仍使用同明确shader profile，不悄悄改正常bias0。不改FW/gitlink、公共sampler或普通ground/water/model shaders。

当前per-chunk路线每可见chunk为ordinary实际groups（首组blend0，其余2）→该chunk blight（blend2）→下个chunk；不改所有ground后再所有blight。独立blight.Bounds与普通原bounds并集参与chunk可见性，普通group=0/NoSurface不丢荒芜，空批无贡献。保持NativeChunkBase灯anchor及当前chunk次序，不能tight bounds改灯点。之后仍是独立cliff/normal线→原ground/cliff shade receiver→模型q20→模型与water共同q24；本批不重写原全局sort。

原材质blend2/disableMask0：SRCALPHA与INVSRCALPHA，RGB/alpha同因子；alpha GEQUAL4、深度LEQUAL并depth-write=true、BackCull、普通ground同XZY/换索引/CW。无抬Z/polygon offset/强制alpha1，不套cliff raw CCW。blight不另加shade receiver或作者拾取面；现receiver资格保持。

预算是联合声明上限，非heap/driver/旧flight峰值：

- 冷目录256MiB，沿原CliffSource.ColdCatalogBytes交最终R6+R7目录/唯一源/纹理/诊断/Definition账，BlightSource不另有一份全额。共享资源只计一次；C逐次decode/生成/目录保留前checked预留。
- 实例512MiB：`R6.Owned+R6.Export+108*(R6.LayerV+ReceiverV+NormalLineV)+4*(R6.Index+ReceiverIndex+NormalLineIndex)+Blight.Owned+Blight.Export+108*Blight.VertexCount+4*Blight.IndexCount`。共享R6 Surface root不再计一份正文。冷/恢复在Export与GPU前核完整Cost，热按本笔Estimate及实际需要导出计，旧flight重叠只统计不冒峰值上限。
- 超限整组拒绝，禁止截帧、跳quad、缩atlas或降NULL绕预算；私有候选失败依现退休机制清本次新Ref，旧frame/State/资源/phase保持。

## 6. app作者门、显示命令、回执与恢复

当前heightAllowed/materialAllowed及完整halo对blight均拒，app完整7B桥也拒0x20变化。原selected点或整chunk纹理尾链清0x20不因此授权；实际净patch/halo触及未闭域仍整笔拒，不删点或假Noop。新PreparedBlight不改这些表、拒绝原因、规则ID、作者位或Save写集。合法事务若实际影响blight共享几何，完整净patch与同笔A Surface产物必须闭合；私有渲染合同可覆盖0x20/variation，但不能据此称GUI可编辑荒芜。

ShowBlight默认true，仅提交门。C生产冷scene显式置true；旧内存夹具无BlightSource时保持未准备域，不把零值bool强制改成true来覆盖显式关闭。app.Command新增typed TerrainView{ExpectedEnvironmentRevision uint64,ShowBlight *bool}，Action=terrain.view，走现POST /v1/commands和同worker，保持外部DocID/ExpectedRevision/CAS。拒nil bool、0期望env、过期/错误Doc、混入Edit/Brush/Playback/Path、额外字段；GUI同队列受信任前态绑定。owner Tick只改不可变视觉快照ShowBlight并EnvironmentRevision+1，不改作者/Camera/Simulation、历史/Dirty、资源或数学；同值Noop不增代。没有新route或Observation方法、scene/epoch。当前整体ground=true，不添加新总ground控件。

SetEnvironment失败保原desired/applied；已接纳但present失败保持pending与原错误，不用旧PNG标新env。同Doc恢复保当前视觉快照/env版本和暖派生，不回冷默认true；资源same比较不混当前ShowBlight值。新env使旧未冻结capture失效，旧已完成PNG保其原身份。

Receipt独立BlightSampleHash由实际冻结packet计算。A observe只薄转同completed receipt至PNG JSON/header/cache，header为X-V3-Blight-Sample-Hash，不读latest；TerrainDerivedHash仍R6 State含义。prepared空批/关闭显示有真实规范空draw hash，模块未prepared才零。相同作者rev的view切换必须用新env/new sample/严格completed+presented双门证明。

B将blight State/Definition/resource/profile并入既有CliffRecoveryState/base7B/tail，New/Export签名不变，不增加第四套checkpoint或第二可变地形正文。三CP同base/完整tail，逐笔先R6 HeightUpdate再blight.Update，最后逐7B等fresh输入；同Doc保hot normal/geometry，不重cold seam凑PNG。作者成功后的GPU/Apply失败保四槽完整尾/历史和背压，不回滚作者或造CPU/GPU事务；初次GPU失败保真实冷base，后段water/model失败也应退休已新建blight私有候选后同delta重试。

## 7. 精确文件白名单及固定owner

待施工产品/合同/构建共60路径：A19、B24、C17；[完整机器清单](../tmp/r7-candidate/c-integration-scope-r0/unified-paths-and-contracts-r0.json)绑定准确改动、主名和旧声明位置。当前仅六文档维护获授权，该60路径仍冻结。用户最新要求源审三人完成后退役，根已创建并固定复用下列全新实例，模型与努力级别均为**GPT-6.1 Sol/max**：

| 角色 | 当前固定实例 | 本批独占范围 |
| --- | --- | --- |
| A | `v3_math_fresh_sol` | 新`internal/war3/blight/**`及observe薄接，共19路径 |
| B | `v3_render_fresh_sol` | render、shader、两脚本与Windows版本资源，共24路径 |
| C | `v3_integration_fresh_sol` | sceneimport、app、nativehost共17产品路径；本轮另独占六正式文档 |

根`/root`只协调、审定、集中验收和串行Git；新三人不得派生，跨owner只协调不代写。`v3_math_sol`、`v3_render_sol`、`v3_integration_sol`完成本轮静态源审后退役，不再唤醒或作为复用池；更早旧池亦不复用。历史R6归属不追改。

- A：新war3/blight八生产、四合同、一手写reference JSON共13；observe的types/png/png_test加routes/terrain_view/terrain_view_test共6。不改现mdx/water/editdoc/pathing/save或普通ground UV。
- B：原22候选（十个现render薄接、verify-related入口、四个新blight生产、五个新合同、fragment GLSL及受控SPV），加0.8.0 version.rc及build.ps1两版本/输入薄接共24。不改FW、旧着色器或原公共完成协议。
- C：sceneimport9、app5、nativehost3共17。具体改动/新增、12新主和15直接旧主见[C文件与合同清单](../tmp/r7-candidate/c-integration-scope-r0/files-and-contracts-r0.json)。不改旧gamedata映射/共享INI接受集或作者桥掩码。

本轮已授权正式文档精确6路径：新`docs/R7-BLIGHT-PLAN.md`；修改`AGENTS.md`、`README.md`、`docs/CONSTRUCTION-PLAN.md`、`docs/INTERFACES.md`、`docs/PROTOCOL-AND-EVIDENCE.md`。由新C维护，Git写入仅根；R6报告/原计划及更早封存不动。根审定并提交这六份文档后，才另授权完整源码，不由正式计划落档自动启动产品施工。

施工期另交独立工具源码`tmp/r7-20261024/c-acceptance-fixture-r0/`，不计产品Git路径；当前只登记其输入/输出和期望，工具代码也等整批实施授权，不现在编写/执行。


### 7.1 逐路径待施工白名单

| owner | 变动 | 路径 | 本批目的 |
| --- | --- | --- | --- |
| A | 新增 | `internal/war3/blight/types.go` | 最小公开DTO、typed错误及所有权合同 |
| A | 新增 | `internal/war3/blight/definition.go` | 不可变definition、真实资源Key与Extended/profile身份 |
| A | 新增 | `internal/war3/blight/uv.go` | 本链独立原mask/variation/atlas/FST32；不迁移普通ground UV |
| A | 新增 | `internal/war3/blight/cold.go` | 独立collector、x-major记录与全chunk原Position/Normal |
| A | 新增 | `internal/war3/blight/update.go` | 同笔净patch/R6产物、四邻与起点、局部COW和实际变化 |
| A | 新增 | `internal/war3/blight/state.go` | 不可变State、增量身份、Noop/对象-only与O(1)Clone/Cost |
| A | 新增 | `internal/war3/blight/export.go` | 有序局部/全量自有导出与空批 |
| A | 新增 | `internal/war3/blight/cost.go` | 完整owned/计数缓存、本笔export、checked联合预算前置 |
| A | 新增 | `internal/war3/blight/uv_reference_test.go` | 原整数分数独立UV期望，不调用生产核造expected |
| A | 新增 | `internal/war3/blight/cold_reference_test.go` | 独立发布、原序、原bits与bounds参考 |
| A | 新增 | `internal/war3/blight/update_reference_test.go` | 完整热依赖、净证/身份、alias与signed zero参考 |
| A | 新增 | `internal/war3/blight/state_test.go` | definition/limits、失败、COW/恢复、成本和导出所有权 |
| A | 新增 | `internal/war3/blight/testdata/kkwe-blight-reference-r0.json` | 纯手写独立固定向量，不提交原PE/地图/研究资料 |
| A | 修改 | `internal/observe/types.go` | PNGReceipt增加blightSampleHash；不新增Observation接口 |
| A | 修改 | `internal/observe/png.go` | 仅同completed receipt字段与X-V3-Blight-Sample-Hash透传 |
| A | 修改 | `internal/observe/png_test.go` | 实际冻结receipt与不同latest负对照 |
| A | 修改 | `internal/observe/routes.go` | 现commands白名单加terrain.view并薄接typed验证 |
| A | 新增 | `internal/observe/terrain_view.go` | 既有POST命令typed bool/env、正文互斥校验；不增路由/epoch |
| A | 新增 | `internal/observe/terrain_view_test.go` | 明确false/未知字段/混合正文/失败/Noop透传合同 |
| B | 修改 | `internal/render/types.go` | 冷Blight/TextureSampling/环境ShowBlight/completed Receipt字段 |
| B | 修改 | `internal/render/renderer.go` | Open/Apply联合预算、候选、原子接纳与回滚 |
| B | 修改 | `internal/render/terrain.go` | 独立blight cache接线、原ordinary bounds与union bounds分域 |
| B | 修改 | `internal/render/terrain_derived.go` | 联合R6/7预检与热实际HeightPatch交接 |
| B | 修改 | `internal/render/cliff_recovery.go` | 同一CP持blight、base7B及逐笔真实热tail，不加第四CP |
| B | 修改 | `internal/render/resources.go` | viewGPU独立blight pipeline/binding及退休 |
| B | 修改 | `internal/render/terrain_profile.go` | SamplingNativeBlight完整flags/mips校验与物理sampler |
| B | 修改 | `internal/render/model_sample.go` | joint Prepare冻结blight和ShowBlight，不重标旧页 |
| B | 修改 | `internal/render/frame.go` | per-chunk groups后同chunk blight、独立bounds/冻结hash |
| B | 修改 | `internal/render/lighting.go` | ShowBlight不可变视觉快照校验/现EnvironmentRevision |
| B | 修改 | `scripts/verify-related.ps1` | 正式准确相关CPU/race与唯一R7 GPU入口；当前不改 |
| B | 新增 | `internal/render/blight_types.go` | 上游唯一数学opaque State及资源/profile/统计DTO |
| B | 新增 | `internal/render/blight.go` | 冷/热私有GPU候选、局部geometry复用/移除/预算 |
| B | 新增 | `internal/render/blight_material.go` | 独立shader/pipeline，blend2/depth-write/alpha门 |
| B | 新增 | `internal/render/blight_frame.go` | 显式有序draw、固定ShowBlight/源及completed sample hash |
| B | 新增 | `internal/render/assets/blight.frag` | 唯一新增手写shader，fragment BF004189；复用terrain.vert |
| B | 新增 | `internal/render/blight_test.go` | 独立可见/顺序/bounds/字段及基本身份合同 |
| B | 新增 | `internal/render/blight_reference_test.go` | 独立原规格/精确UV/真实Point位值/热消费者参考 |
| B | 新增 | `internal/render/blight_material_test.go` | 完整sampler/outcome/LOD/profile/alpha/depth合同 |
| B | 新增 | `internal/render/blight_lifecycle_test.go` | 联合失败/候选退休/旧flight/cache/retry/CP合同 |
| B | 新增 | `internal/render/renderer_r7_gpu_test.go` | 唯一R7实际GPU主及事前固定多mip/atlas/顺序/寿命控例 |
| B | 受控静态输入 | `internal/render/assets/blight.frag.spv` | 仅根集中生成/spirv-val后授权B同字节导入 |
| B | 修改 | `build/windows/version.rc` | 仅待整批实施授权后将Windows版本资源更新为目标0.8.0 |
| B | 修改 | `scripts/build.ps1` | 待整批实施授权后薄接0.8.0目标和受控新shader输入，不重构FW/build |
| C | 修改 | `internal/sceneimport/import.go` | Prepared及冷prepareBlight顺序，最终纹理登记前 |
| C | 修改 | `internal/sceneimport/resources.go` | 仅SameResources纳入blight完整catalog |
| C | 新增 | `internal/sceneimport/blight_resources.go` | TileSets字段1/逐suffix初始构造/NULL显式诊断 |
| C | 新增 | `internal/sceneimport/blight_catalog.go` | manifest/真实身份/联合目录账 |
| C | 新增 | `internal/sceneimport/blight_texture_levels.go` | 私有初始基级eager及锁源后mip处理/预算 |
| C | 新增 | `internal/sceneimport/blight_resources_test.go` | 字段/来源/初始NULL与选中硬失败 |
| C | 新增 | `internal/sceneimport/blight_catalog_test.go` | 身份/预算完整预检 |
| C | 新增 | `internal/sceneimport/blight_texture_levels_test.go` | 完整mip/profile/源原mode |
| C | 新增 | `internal/sceneimport/blight_capabilities_test.go` | 新显示保持旧作者门及完整halo |
| C | 修改 | `internal/app/types.go` | 0.8.0目标及typed TerrainView Command/Snapshot |
| C | 修改 | `internal/app/controller.go` | 命令接纳/worker/owner/env及sameDoc视觉快照 |
| C | 新增 | `internal/app/blight_view.go` | 克隆/CAS/Noop/显示状态/job同帧目标 |
| C | 新增 | `internal/app/blight_view_test.go` | 视觉版本/Noop/新帧/失败与恢复 |
| C | 新增 | `internal/app/blight_recovery_test.go` | 完整catalog/基底/tail与初GPU失败 |
| C | 修改 | `internal/nativehost/ui_windows.go` | 中文显示荒芜菜单/勾选和同队列分派 |
| C | 新增 | `internal/nativehost/blight_view_controls.go` | 无GPU菜单/命令参数有界适配 |
| C | 新增 | `internal/nativehost/blight_view_controls_test.go` | 显示命令不动作者/时钟 |

## 8. 相关合同与事前实际GPU控例

计划新CPU主、直接旧主及唯一GPU主逐名绑定冻结机器清单。每主下列子门都须完整，不靠删主/skip/宽容差或改原素材凑通过；未来脚本只跑本批及直接依赖，不重跑旧158主或整个FW/普通FPS。

| owner | 必须覆盖的独立合同 |
| --- | --- |
| A纯核 | 原mask/variation/两mode全部分支、p0仍发布、quality0/1/原UV位；普通hidden/ramp/special仍收集、x-major/row-major map分开、末partial/跨chunk/真实packed alias Point；冷/热实体normal位复制、纯0x20/variation/material/height消费者、COW/空批/身份/Cost/导出所有权、失败不发布。 |
| A observe | typed terrain.view唯一正文/CAS/拒未知混合字段；prepared非空/空/关闭及未准备零域；不同latest作负对照，JSON/header/cache严格同完成hash。 |
| B CPU | 独立发布/顺序/bounds/零ordinary group；输入/联合预算；独立原参考与局部闭包；material尾/同值Ref复用；两个采样profile/BF word/shaderSHA；后段联合失败/退休/同delta重试；Show旧flight/Cache/hash；warm CP/完整tail。 |
| C CPU | 字段1/空path不回MiscData；每suffix最高源Missing/BadRead/初始BadDecode与锁源后硬失败；原尺寸Extended/完整mip/stock身份/前置预算；目录/SameResources与原作者门保持；view Noop/环境代/真实帧/恢复，菜单不改作者。 |

唯一实际GPU拟名`TestR7BlightActualVulkanCompositeAndLifetime`。运行前冻结真实client与VP、屏幕像素中心/ROI/容差、三flight和无截图宿主就绪probe（probe独立不算图像覆盖）；所有预期来自原式/独立矩阵、光/混合/LOD算术，不能看readback后移控点。

固定GPU子门：多色完整原mip链的近/远点；lambda约0.9时bias0选级1、加BF004189后约0.399选级0，避0.5边界；非对称atlas/linear/wrap；NULL红alpha128/clamp/单级；GEQUAL4与3反例；depth-write对后置遮挡；同chunk普通→blight交叠顺序反例；普通NoSurface但blight bounds可见；Show开/关、0ordinary/无scene；height/mixed/UndoRedo/hot恢复、联合失败与旧flight。pixel+fence+Present双门、完整真实flight覆盖都要实证，不以源码常量、status或测试fake代替GPU。

受控shader由根在全组手写READY后一次生成/spirv-val至bin新目录；B按授权同字节导入blight.frag.spv，并冻结实际shaderSHA进profile。其他已验shader不为本批重编；失败保原结果和来源，三方完整修复后集中相关复验。


### 8.1 精确主名与选择器

6包合计78个CPU/race主：29个新增候选均未编写，49个直接旧主仅静态确认声明。CPU与race使用相同逐名锚定选择器；唯一GPU主另选，不计入78。准确package/name/file/旧声明行与每主覆盖见[完整机器清单](../tmp/r7-candidate/c-integration-scope-r0/unified-paths-and-contracts-r0.json)；可直接移交脚本的完整表达式见[冻结选择器](../tmp/r7-candidate/c-integration-scope-r0/selectors-r0.json)。不能把这些候选名称记为已存在或已通过的新测试。

| package | 新主 | 直接旧主 | 合计 |
| --- | ---: | ---: | ---: |
| ./internal/app | 3 | 7 | 10 |
| ./internal/nativehost | 1 | 0 | 1 |
| ./internal/observe | 2 | 7 | 9 |
| ./internal/render | 8 | 27 | 35 |
| ./internal/sceneimport | 8 | 8 | 16 |
| ./internal/war3/blight | 7 | 0 | 7 |

A最终API/19路径/9新7旧、B最终补充8新27旧、C17路径/12新15旧逐包去重；分别由当前新A/新B/新C按上述固定实例实施。以下逐名列出78个计划CPU/race主；完整锚定表达式以冻结选择器为准，尚不表示新增主已经存在或已执行。

#### ./internal/app

```text
TestR7TerrainViewEnvironmentRevisionAndNoop
TestR7TerrainViewCompletedFrameAndRestore
TestR7BlightRecoveryCatalogAndFullTail
TestR6ControllerTerrainKindsMapActualSevenByteProof
TestR6ControllerToolEligibilitySeparatesHeightAndMaterial
TestR6ControllerCliffRecoveryPreservesHotStateAndWholeTail
TestR6ControllerCliffRecoveryRejectsCatalogOrCheckpointDrift
TestR6ControllerCliffInitialGPUFailureKeepsRealColdBase
TestR2ControllerRecoveryBackpressurePrecedesAuthorAndKeepsCanonicalDelta
TestControllerFrameErrorNeedsCurrentSuccessfulReceipt
```

#### ./internal/nativehost

```text
TestR7NativeBlightViewCommandKeepsAuthorState
```

#### ./internal/observe

```text
TestR7BlightPNGReceiptUsesCompletedHash
TestR7TerrainViewCommandValidation
TestObserveCommandsPagesAndRequestLimits
TestObserveKKWEBrushCommandsAndBounds
TestR3ObservePlaybackTypedPatchAndBounds
TestObserveKKWEEnvironmentCaptureIdentity
TestObservePNGHTTPFileAndLease
TestR5WaterPNGReceiptUsesCompletedHash
TestR6CliffPNGReceiptUsesCompletedHashes
```

#### ./internal/render

```text
TestR7BlightColdPublicationOrderAndBounds
TestR7BlightInputIdentityAndJointBudget
TestR7BlightNativeReferenceBodiesAndLocalClosure
TestR7BlightMaterialTailAndSameValueReuse
TestR7BlightSamplingBiasMaterialAndProfileIsolation
TestR7BlightJointFailureAtomicityAndRetry
TestR7BlightCompletedShowStateOldFlightsAndCache
TestR7BlightHotCheckpointAndOrderedTailRecovery
TestRendererSingleSamplerBindings
TestRendererApplyAtomicLocalAndWarmAssets
TestRendererPipelineFaceAndBlendContract
TestRendererViewFailureRetirementAndClose
TestRendererEnvironmentOwnershipAndFrameIdentity
TestRendererTerrainShadeOrderLocalPublicationAndFailure
TestTerrainOriginalUVGoldenAndSampling
TestTerrainIndependentLayerMaterialBoundaries
TestTerrainNativeCellsUVAndWinding
TestRendererFrustumAndBounds
TestTerrainHeightClosureRejectsUnsupportedDomains
TestR2TerrainMaterialPatchLocalColdConsumerAndUndo
TestR2TerrainMaterialPatchWholeChunkTailAndPalette
TestR2TerrainMaterialPatchGuardsAndAtomicFailure
TestR6CliffBudgetAndDeclaredResources
TestR6CliffColdHotGeometryAndLocalClosure
TestR6CliffNativeVisitsReverseAliasesAndFullChunk
TestR6CliffNativeDrawOrderMaterialAndSampling
TestR6CliffAtomicFrameScopeAndCache
TestR6CliffJointApplyFailureAndRetry
TestR6CliffOldPacketsFlightsAndRecovery
TestR6TerrainSpatialLayoutGroundWaterShadeObjects
TestR6TerrainHeightKindAndQualification
TestR5WaterAtomicFrameAndOwnership
TestR5WaterSharedQueueNativePrefix
TestR4RendererSnapshotOldFramesCaptureAndRecovery
TestRendererPresentationRecoveryRetainsAuthorAndDoubleGate
```

#### ./internal/sceneimport

```text
TestR7BlightTileSetFieldOneAndEmptyPath
TestR7BlightSuffixFailureDiagnosticsAndNativeNull
TestR7BlightSelectedObjectDoesNotRechooseSource
TestR7BlightMipProfilesAndOriginalMode
TestR7BlightInitialDecodeAndPostSelectFailureBoundary
TestR7BlightCatalogLogicalIdentity
TestR7BlightBudgetPreflightAtomicity
TestR7BlightPreviewKeepsAuthorCapabilities
TestSceneImportBrushRulesUseActualBodiesAndIdentity
TestSceneImportRulesBadMapDoesNotReadClientFallback
TestSceneImportNativeGroundSelectionAndSamplerIdentity
TestSceneImportNativeGroundTGAUsesOriginalSizeAndFormatOrder
TestR6SceneImportCliffTextureConstructionAndPostDecodeStayDistinct
TestR6SceneImportCliffOriginalMipsAndSourcesRemainWhole
TestR6SceneImportCliffHeightPolicyKeepsMaterialAndUnsafeConsumersBlocked
TestR6SceneImportCliffBudgetPrecedesDecodeCloneAndRegister
```

#### ./internal/war3/blight

```text
TestR7BlightDefinitionIdentityAndLimits
TestR7BlightMaskVariationUVReference
TestR7BlightIndependentCellPublicationReference
TestR7BlightChunkOrderAndGeometryReference
TestR7BlightHeightMaterialDependencyReference
TestR7BlightCOWFailureAndCheckpoint
TestR7BlightCostAndExportOwnership
```

## 9. GUI正例：独立合成v11小地图，不重跑Western矩阵

根已审定用独立合成v11小图作为真实产品GUI输入，明确合成身份，bin新产物，不修改原Western。当前没有已统计blight正例原图，不继续为寻图无限扩研究；Western现blight0只保原负例。

C施工期fixture工具优先复用已冻结最小模板/格式，独立装配W3E/DOO必要成员，不调用产品作者刷或A blight期望函数。建议17×17点，原GroundIDs最小合法L底图，raw高度/flags/layer固定，四个blight点(2,2)/(3,2)/(2,3)/(3,3)形成9个非零mask cell；原B5 variation=0，中心原mask15，即使nonextended PackedUV0也必须存在。独立期望列四点完整7B、九cell原mask/预声明两mode UV、源成员目录/SHA及正常资源字段1；更改模板其它成员必须逐名写入清单，不得默改。真实资源成功后Extended按原尺寸取值，失败NULL诊断不能伪Ordinary。

同图保远端干净区域供既有合法height/material（例如(13,13)，最终由实际旧policy核），以及blight拒绝域/halo；不为fixture放宽作者门。工具同时冻结近/远camera参数/期望显示区域和所有输入原件SHA；B多色GPU控例与GUI自然资源图层分清，二者不互相冒充oracle。工具源码和期望先READY，根等三方全READY后一次生成，并以独立格式/7B/成员/mask审计确认，不在当前设计时生成。

真实GUI最低闭环：冷Open有实际Ordinary荒芜且正确source/profile，取得当前身份PNG；真实菜单显示关/开各新env/new sample/双门与可见区域变化；作者revision/History/Dirty和已读完整小图7B不变。现合法干净区height/material+Undo/Redo仍按旧权限与新帧，blight区/非法尾点整笔拒；同Doc恢复保Show/env及hot，正常退出/0crash和54保护保持。禁止把End Noop当编辑、旧token当新帧；首次错误/超时按实际job保留。无需新增SaveAs或全WPM矩阵；**未读取完整WPM就不声称全WPM一致**，view的作者不变仅由已读状态/7B和合同证明。

## 10. 一次施工、集中验收与最终交付

1. 本轮六正式文档维护已获授权；根核正式计划/API/60路径/78主名及54保护，审定六文档并保存独立计划提交。当前没有计划提交身份，不预写提交已完成。
2. 根另一次授权三owner全部源码/合同和fixture工具；当前产品仍冻结至该授权。先全批实现和gofmt，禁止逐改Go/type/test/build/shader/GPU/GUI/API。
3. 每owner完整READY：实际文件长度/SHA、新/直接旧主、未跑说明与原件保护；不凭源码自洽当GUI通过。根核路径互不重叠、声明与选择器一致，再按完整模块独立保存开发来源。
4. 根集中shader生成/val、相关CPU/race、唯一实际GPU、生产构建及小fixture真实GUI。所有阶段记录来源前后、失败/skip/未执行与真实读回/呈现层级；不合称最终SHA全套旧主重跑。
5. 若失败，先完整源审并统一批准最小修复，保原日志/图像/来源，三方全部修复READY后再集中相关复验；不删断言/skip/宽fallback/改控点或临时改作者门。
6. 根确认限定验收后，C按授权新建0.8验收并维护当前入口；根保存独立维护提交后bin封存。此前不预写不存在的验收commit、manifestSHA或“完整V3完成”。

## 11. 最终源审身份与新池交接

A最终API为082620aee616f0f1fd345e466624117ce0ccc3a9fdaf64c8c71a04c9843fa06e，合同1690e203a47ddcd4d3432474a963b6009ee59537f3793d33eb474a8553e9d921，19路径/主名清单04370506f5531856cba566a1552cb62ce9dfc5d114ae381c021347984684f533；最终manifest866081bcda4085fcfce74affa56f7d61f8b0dc53008613764825148d2594dbef。A的39项逐文件身份正确，但原清单PayloadBytes误填0，实际合计984974B，保原件；依[根静态复核](../tmp/r7-candidate/root-coordination/static-ready-review-r0.json)的元数据澄清，不让退役A追改。

B原静态包manifest8205c5a23604408e890b6e5499ff2b3e1590ced73c6fb3ff8b96644fe2f0bc0d，85项payload1161505B（加清单自身为86文件）；原来源索引里的A在途指纹保留历史，本文及新池统一采用A最终082620ae版。B准确合同补充manifest975a068a6748d65d36d43fac1c0e484abf72bda55fb72b180b3c81fcbbffa9df，合同6703931fbcd84c98e3cd1e832053d0b111c1597f2315ec18d9746f13acbb30de，选择器a6fcc839c4b93c2792442232ac762735f83c1e48d0fe7ae207f846aa8acb9edd。

C源审9项payload共130046B，完整[READY清单](../tmp/r7-candidate/c-integration-scope-r0/ready-manifest-r0.json)自身2904B，SHA256 `8c03830d8ab4e25a97f7b52a5b864a232cc82d98954b742679c62c8da5c938ba`；其[已审草案](../tmp/r7-candidate/c-integration-scope-r0/R7-BLIGHT-PLAN-draft-r0.md)27995B，SHA256 `135b7f58c181a09760cde8173b4b8dcac2e9b877d881d405da14a950acaf79eb`。本正式计划承接其全部边界、60路径及78主名，补当前固定池和正式文档状态；不改冻结候选原件或把源审READY记为运行通过。

[52项来源索引](../tmp/r7-candidate/c-integration-scope-r0/source-index-r0.json)绑定上述实际文件、C源审所读产品/原件和根已审裁决，SHA256 `6e8af0a03e0f831119ba7987fcd694b0fe4d82abe7b7d98e2b8dd0733d783f5b`。根[A/B静态复核](../tmp/r7-candidate/root-coordination/static-ready-review-r0.json)保持A原payload元数据更正及B在途指纹历史。R6维护提交、1189项seal与54保护见第1节，不修改R6报告、R6原计划或封存。

新池接手入口为[根统一交接](../tmp/r7-candidate/root-coordination/new-pool-handoff-r0.md)，再读[旧C交接](../tmp/r7-candidate/c-integration-scope-r0/handoff-new-c-r0.md)、本正式计划及冻结机器清单/选择器；当前三名实际实例以第7节为准，旧交接中的“新实例待创建”是当时状态。正式六文档由`v3_integration_fresh_sol`维护后交根审定，根提交前后都不自动授权产品或fixture源码。当前产品0.7.0/R6仍已封存，0.8.0只有规划；本轮无Go/type/test/build/shader/GPU/GUI/API、目标/IDA/CRT执行，无Git写入。

## 12. 冻结最小接口与引用身份

准确DTO和签名列于[接口文档的R7待施工节](INTERFACES.md)。它们仍是待实施声明，类型实现各归原owner；下列冻结参考文件保留完整不变式，不复制研究原体到docs，也不取B早期索引中的A在途版本。

| 冻结输入 | 字节 | SHA256 |
| --- | ---: | --- |
| [A最小API](../tmp/r7-candidate/a-native-closure-r0/api-blight-candidate-r0.go.txt) | 6302 | `082620aee616f0f1fd345e466624117ce0ccc3a9fdaf64c8c71a04c9843fa06e` |
| [A精确合同](../tmp/r7-candidate/a-native-closure-r0/api-contracts-r0.md) | 10917 | `1690e203a47ddcd4d3432474a963b6009ee59537f3793d33eb474a8553e9d921` |
| [B最小API](../tmp/r7-candidate/b-native-closure-r0/api-render-blight-candidate-r0.go.txt) | 2409 | `7c3452145ca9ab79aee78eaffa224d78c38c7e6cbeb3d2c0b239334a684c4cdc` |
| [B准确主名合同](../tmp/r7-candidate/b-plan-contracts-r0/contracts-r0.json) | 11636 | `6703931fbcd84c98e3cd1e832053d0b111c1597f2315ec18d9746f13acbb30de` |
| [C最小DTO](../tmp/r7-candidate/c-integration-scope-r0/api-c-candidate-r0.go.txt) | 3021 | `eccfef506d97c313105ae45b54f7922ed7f1f6e9106ac42cec6514611a783a10` |
| [60路径/78主完整清单](../tmp/r7-candidate/c-integration-scope-r0/unified-paths-and-contracts-r0.json) | 43799 | `4f90b15d096ec931e7da7fd280913d43c7e2871e53d33037469487ca8ff551e9` |
| [六包精确选择器](../tmp/r7-candidate/c-integration-scope-r0/selectors-r0.json) | 10697 | `4e0d31a00b41733ce2fbb73ab28bfbb88f4a2d776aeb12b96f4e21137890569f` |

本批未完成项包括所有产品与新增合同实现、fixture生成器/合成地图、实际SPV身份、相关CPU/race、唯一GPU、生产构建与真实GUI闭环。特殊模型、岸浪、层坡水、完整FX/局部灯/现场原数学环境/全局sort/共享RNG、旧GUI seek及G3等长期未闭项保持；本计划不是限定验收报告，也不预写0.8.0已通过或完整V3完成。
