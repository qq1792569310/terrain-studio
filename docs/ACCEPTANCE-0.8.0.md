# 0.8.0 / R7现存荒芜显示与直接暖派生限定验收

2026-10-24。根已判本批限定模块通过：`limitedModuleAccepted=true`、`fullV3Complete=false`。产品来源为 `380cd5b10d0aef0901baf4c0136e3ec6dc885073`，CLI/PE版本0.8.0、固定版本0.8.0.0；本次文档维护不重建产品。完整V3、旧GUI动作内seek输入及后续未完成域继续保留。

原验收有两项预期失败：预选clean点(13,13)被完整资格闭包正确拒绝；最终作者净Undo后`clean=false`。两项均保留原失败及源解释，再纠正验收预期，不称原计划全无失败，也不改产品追求`Dirty=false`。真实窗口实际覆盖及来源边界如下。

## 1. 权威汇总与产品身份

| 根汇总原件 | SHA256 | 可证明范围 |
| --- | --- | --- |
| [逐名分源结果](../tmp/acceptance-0.8.0/concentrated-results-final-r0.json) | `add7ae7c9ad27b0914ce9d926f8c7dc21ef4053995a021e606d30c43171c4f19` | CPU/race各78主按最后实际通过来源闭合；GPU沿原d68b4cf |
| [实际窗口汇总](../tmp/acceptance-0.8.0/window-summary-r0.json) | `e82aed1e4077437fb934e8529db022310fb7bc961bd1b2aa831bcaeaeddb15d0` | 可见PID181936、12张PNG、11次完整289点7B核对、来源摘要/完成帧、退出和失败边界 |
| [最终保护](../tmp/acceptance-0.8.0/final-protection-r0.json) | `c92f1134ae7c3bcf779749e6dee24e8ebc7c482bb8073de39acba251e24e9d4c` | 492个产品输入匹配实际构建，54项原件/旧封存保持，剩余进程0 |

[产品构建回执](../tmp/build/r7-production-r0/build-result.json)绑定来源380cd5b与构建前后输入指纹 `4d98db975dd213c7c4045298a2e1afbe8e1ca22515dce6e8803bf28ae96df34c`。实际[验收EXE](../bin/0.8.0/380cd5b10d0aef0901baf4c0136e3ec6dc885073/r7-production-r0/terrain-studio-kaiju-v3-0.8.0.exe)为17,067,008B，SHA256 `1ddbe2c1687a16180e85260463c344580b52a6162577812c076fe5acd4e93afa`，AMD64、PE32+、Windows GUI subsystem2。文档维护提交由根另存，不能冒产品重新编译来源。

## 2. 实施范围与固定owner

[R7正式计划](R7-BLIGHT-PLAN.md)初版已保存为 `914728e0fe392490c3d8729b611ceb6b0a1fc6ae`，原审定正文及追加历史保留。整批60个产品/合同/构建路径按A19/B24/C17实施，三模块提交为ebcf59e、8ed6023、d68b4cf，初次完整开发来源 `d68b4cf92bb25739218c6870449f39cb50e828a1`。固定新池均为**GPT-6.1 Sol/max**：A `v3_math_fresh_sol`、B `v3_render_fresh_sol`、C `v3_integration_fresh_sol`；旧三名源审实例退役，新池不派生，根 `/root` 只协调、审定、集中验收与串行Git，历史R6归属不追改。

本批接通W3E v11现存荒芜独立冷显示、既有合法地表编辑的局部直接派生、中文ShowBlight菜单、typed `terrain.view`命令、完成帧BlightSampleHash及同Doc暖恢复。资源按真实TileSets字段1、TGA→BLP两阶段构造和锁源后硬失败、原尺寸Extended、全NULL stock2/档1、完整mips/profile与R6/R7联合预算处理；初始容器与待用基级eager构造为明确V3适配。独立fragment保持原bias、逐chunk普通地表→荒芜与union bounds；暖态沿完整R6闭包局部COW，不改FW。

显示不授予新的荒芜作者权限。heightAllowed/materialAllowed双表、完整halo、app完整7B作者门及原pathing/保存核保持；荒芜置/清画笔未开放。精确接口、owner与源码合同见[接口文档](INTERFACES.md)及初版计划，不由本报告扩展。

## 3. 集中失败、修复与逐名最后通过来源

六包共78个CPU/race主（29新、49直接旧），唯一GPU另计。每次CPU/race选择器、主名、断言和原失败均保留；下表“子”指当次子测试，不能把跨次重复项相加成最终独立覆盖数。各次均0 skip。

| 实际来源及回执 | CPU / race各自主结果 | CPU / race各自子结果 | 失败与处理 |
| --- | --- | --- | --- |
| d68b4cf：[CPU](../tmp/verification/r7-cpu-r0/summary.json) / [race](../tmp/verification/r7-race-r0/summary.json) | 77过、1败 | 2145过、0败 | `TestR7BlightRecoveryCatalogAndFullTail`漏填显式MaxPoints/MaxQuads，0为实际上限；根另源审发现生产冷准备同漏填 |
| `159693944b2c048971a3e9e15a12e69e52e67971`：[CPU r1](../tmp/verification/r7-cpu-r1/summary.json) / [race r1](../tmp/verification/r7-race-r1/summary.json) | 2过、1败 | 14过、2败 | 恢复主及`TestR7TerrainViewCommandValidation`通过；预算主新增正例普通ground夹具1×1，被R6 atlas四行4/8列前置拒绝，尚未进入prepareBlight |
| `c4c695482b98dc5ca406d0be20b41566b6e3aa8a`：[CPU r2](../tmp/verification/r7-cpu-r2/summary.json) / [race r2](../tmp/verification/r7-race-r2/summary.json) | 0过、1败 | 0过、2败 | 普通ground改4×4后已过atlas门；mock字典WorldEditData键未小写规范，真实prepareBlight报tilesets-read；真实MPQ不受该夹具键问题影响 |
| `380cd5b10d0aef0901baf4c0136e3ec6dc885073`：[CPU r3](../tmp/verification/r7-cpu-r3/summary.json) / [race r3](../tmp/verification/r7-race-r3/summary.json) | 1过、0败 | 5过、0败 | 仅修`blight_catalog_test.go`私有fixture为mock接受的小写反斜线canonical键，并检查全部键；原数量、真实冷入口及失败原子性断言保持 |

r1生产修复以同份R6 layout的点数/cell数填写显式上限，原字节与联合目录预算保持；预算主补真实R6冷准备→ground→prepareCliffs→prepareBlight全入口的25点/16quad、25点/零quad、目录恰好/差一字节及形状拒绝，未放松生产校验。A在原observe两路径补terrain.view发现性，B源不动。r2/r3仅修合同fixture；完整静态资源闭包见[C r3说明](../tmp/r7-20261024/c-repair-r3/resource-closure-r3.md)。

最终CPU、race各为**75主@d68b4cf + 2主@1596939 + 1主@380cd5b = 78主**，逐名最后通过见权威分源汇总。r1的两主是恢复与observe，r3一主为`TestR7BlightBudgetPreflightAtomicity`；不是最终380cd5b整套重跑。不得删除前序失败或把未改GPU移记为后续来源执行。

### 实际GPU与shader

[唯一实际GPU主](../tmp/verification/r7-gpu-r0/summary.json) `TestR7BlightActualVulkanCompositeAndLifetime` 在d68b4cf下1主18子通过、0 skip，summary SHA256 `d2a35c98615cbe4ae9b8524e01f2b07d4f7fd990629de09c860b270537ca35ee`。实际图像fence复制**29次**，slot0/1/2为**8/11/10**；observer成功完成**36帧**，slot为**12/13/11**，含7次不复制图像的成功帧；另有**2次独立source无截图宿主准备probe**，不计observer或图像覆盖。

事前独立控例覆盖多mip与真实UV导数/bias跨级、二维atlas/wrap、stock alpha128、混合/depth、逐chunk顺序、空ordinary/bounds、显示开关、暖局部/完整tail、旧flight与resize。原D3D8整帧像素等效及普通FPS不在结论内。受控新shader沿[根shader r1生成/校验来源](../tmp/verification/r7-shader-r1/result.json)，实际embed/Profile的SPV SHA为 `da8bdf5a52fdded3947fde6429f303dfa340f4acc72e8c6543caecaf38e55866`；没有为本次文档重编shader或重跑GPU。

## 4. 独立合成输入与实际Open来源

工具r0编译成功，但HasSource规整slash后命中、ReadSource收到原slash候选而失败；这是工具接线，不能冒产品资源缺失。原工具与失败保留。[r1五文件](../tmp/r7-20261024/c-acceptance-fixture-r1/README.md)只统一两次I/O的反斜线传参，Requested/Selected逻辑名、成员、7B、mask与相机不变。根[编译/生成/另次独立审计](../tmp/verification/r7-fixture-r1/summary.json)通过，该阶段`productExecuted=false`。

[合成地图](../bin/0.8.0/acceptance/synthetic-r1/r7-synthetic-17x17-v11.w3x)为17×17点、v11，131,908B，SHA256 `75a7cdae47ddb0328178261ed5b42249fec2efe40018742f1ada31f517e23e58`。点(2,2)/(3,2)/(2,3)/(3,3)置既存0x20，独立预声明9个非零mask cell；六成员与全289点原7B由[独立审计](../bin/0.8.0/acceptance/synthetic-r1/fixture-independent-audit-r0.json)核对，mask另绑[根手算表](../tmp/r7-20261024/root-coordination/gui-mask-oracle-r0.json)。工具未调用产品作者刷或A的blight生产公式反造expected；该图不是Western或零售可运行地图。原WPM是64×64全0合成输入，未声明与完整原生重算恒等。

工具的[生成前资源声明](../bin/0.8.0/acceptance/synthetic-r1/fixture-manifest-r0.json)与实际Open来源分层。根实际同Doc `9834b8d133a640925a472a2485fd94a6` 的 `Snapshot.Blight` 已核：

| 实际安装CPU Prepared摘要 | 值 |
| --- | --- |
| Outcome / NativeObjectPresent / QuadCount | Ordinary(1) / true / 9 |
| Requested / Selected | `TerrainArt\Blight\Lords_Blight` / `TerrainArt/Blight/Lords_Blight.blp` |
| constructor-selected Source | war3.mpq，193857B；源SHA256 `29d7194683dd2346172b06cf9a0157b32548f825e98be5853b4e94cc9893d35d` |
| 原宽高 / Extended / 完整flags | 512×256 / true / `0x0000000e` |
| Ground Profile | Target1(KKWEEditorD3D8)、TextureQuality2、LegacyMaxDimension512、UVQualityCache0 |
| LODBiasBits / Implementation | `0xbf004189` / 1；FragmentShaderSHA为前述实际SPV身份 |
| CatalogHash | `8bba1c745fe0f08d79ee3b0a228094d7481f6270f42bd957cc40c03b63ee83d4` |

摘要只证明同锁下自有CPU资源事实，不含pixels/mips、不增加Observation方法或GUI流程，未prepared/错Doc/loading为nil，stock源为空。GPU接纳与呈现另由同Doc当前Status及实际completed/presented Receipt、BlightSampleHash和PNG闭合，不由像素颜色或工具离线预期推断来源。本窗口实际来源为Ordinary；stock/失败分支按相应CPU/GPU合同证明，未冒真实GUI逐分支覆盖。

## 5. 真实窗口、新帧与两项预期修正

可见PID**181936**实际Open同一合成图，源EXE及Doc身份如上。中文菜单Off/On使EnvironmentRevision1→2→3，Off图不同、再次On图精确回原；作者、目录与几何计数保持。完成帧PNG JSON、HTTP `X-V3-Blight-Sample-Hash`和本地PNG身份与同completed receipt关联，未拿latest或旧画面冒新环境。

### 原选点失败与14,14续验

原声明clean(13,13)、index234、世界(640,640)的单点+256raw实际失败，见[原失败](../tmp/acceptance-0.8.0/synthetic-gui-r1/height-r0.json)。原±129访问得到NativeVisits `[10,11,14,15]`，chunk点(8,8)经normal候选(8,7)、H7半径4资格点(4,3)，incident含荒芜cell(3,2)，与实际首拒绝完全一致。失败前作者Revision1、Dirty=false、PathingTouched=false，未提交作者或派生；没有放宽产品门。

根在续验前另存[修正声明](../tmp/acceptance-0.8.0/gui-sequence-continuation-r1.md)，将合法点改为(14,14)、index252、世界(768,768)，保原声明/失败。其NativeVisits仅 `[15]`、ValueReverse为空，normal/surface各25、资格point/cell各99、资格chunk9；C整chunk资格最低cell(4,4)，避开荒芜cell1..3。A/C完整只读诊断分别见[A说明](../tmp/r7-20261024/a-gui-diagnosis-r0/diagnosis-r0.md)与[C说明](../tmp/r7-20261024/c-gui-qualification-r4/qualification-diagnosis-r4.md)，不冒运行Query或反造事前oracle。

同窗口高度请求令点252从 `[0,32,0,0,0,0,2]` 到 `[0,33,0,0,0,0,2]`，仅raw8192→8448，Revision1→2；Undo到Rev3原PNG精确、Redo到Rev4热PNG精确。随后公开begin/stamp/end纹理请求使用Ldrt、固定variation1、size1方形，使点252 B5=1，Rev5，9个blight quad和目录保持；brush.end Noop只封笔，不计新作者变化。高度外部观察约47.303ms，仅为该次请求/等待观察，不是核函数、GPU时间或FPS。

### 同Doc热恢复及原始数据还原

Rev2高度、Rev3 Undo、Rev4 Redo、Rev5纹理构成恢复前四次真实作者变化。ShowOff后同Doc恢复保热作者Rev5、完整289点、环境、暂停态与相机，Scene1→2，热Off PNG、完整派生hash、BlightSampleHash与目录精确；ShowOn产生新env5及新帧，热On PNG精确。外部恢复观察约235.416ms。**实际使用RestoreRevision5、ReplayCount0**；这是Rev5 checkpoint恢复，不能称GUI四尾回放，完整四尾另由CPU/GPU合同证明。

最终Undo纹理到Rev6、Undo高度到Rev7，完整原289点7B与原far PNG精确；CanUndo=false、CanRedo=true、HistoryBytes320，不能称历史为空。原“最终clean必须true”预期实际失败，`Dirty=true`、`DerivedDirty=true`、`PathingTouched=true`，原记录[final-clean-summary](../tmp/acceptance-0.8.0/synthetic-gui-r1/final-clean-summary-r0.json)保持。

原因是冷原生四层寻路与原全0WPM分开保存，`BindPathingRules`已有diff，但未touched时不Dirty；首次真实地形编辑触发单调touched，Undo不恢复原WPM或清物化义务。根只读两格Save3：(0,0)=0x40、(56,56)=0xce，均与原0不同。后者由合成W3I相机第二点的y=-1024及原top2边距造成最终Bounds排除cell14；不是暖态计数残留。六次成功作者操作Rev2..7的`Delta.Pathing`均null、无PlacementEvents。已有R2 `TestR2PathingSaveTouchedCheckpointAndSecondSave`明确要求作者净Undo保首次物化义务，未发现本批Undo产品回归。详[C派生脏诊断](../tmp/r7-20261024/c-gui-qualification-r4/derived-dirty-diagnosis-r0.md)及[两格实际记录](../tmp/acceptance-0.8.0/synthetic-gui-r1/derived-dirty-two-cell-diagnosis-r0.json)。两格不是完整WPM oracle，未新增SaveAs把dirty清掉。

marked(2,2)与halo(1,1)负例均由作者政策在提交前拒绝，实际首拒绝cell(1,1)，作者状态保持；与原13,13预选失败分别记账。显示开关、恢复和外部编辑不改变荒芜作者资格。

### 图像与完整作者核对

窗口汇总逐项绑定**12张PNG**的完整Doc/Scene/Revision/Camera/Environment/Simulation/Sample、completed/presented双门、HTTP哈希和实际PNG字节，尺寸均1280×780；另有**11次每次完整289点7B**核对，均matches=true。下表列精确PNG对照，SHA为前12位，完整SHA及回执均在权威窗口汇总，不重复计图。

| 图像 | Rev / Scene / Env | SHA256前12位 |
| --- | --- | --- |
| [near-on-r0](../bin/0.8.0/acceptance/synthetic-gui-r1/near-on-r0.png) | 1 / 1 / 1 | `38b84e03bdcc` |
| [near-off-r0](../bin/0.8.0/acceptance/synthetic-gui-r1/near-off-r0.png) | 1 / 1 / 2 | `d64057d59a46` |
| [near-on-again-r0](../bin/0.8.0/acceptance/synthetic-gui-r1/near-on-again-r0.png) | 1 / 1 / 3 | `38b84e03bdcc` |
| [far-baseline-r0](../bin/0.8.0/acceptance/synthetic-gui-r1/far-baseline-r0.png) | 1 / 1 / 3 | `e6e29cec9f46` |
| [height-r1](../bin/0.8.0/acceptance/synthetic-gui-r1/height-r1.png) | 2 / 1 / 3 | `68e3122ea6a1` |
| [undo-height-r0](../bin/0.8.0/acceptance/synthetic-gui-r1/undo-height-r0.png) | 3 / 1 / 3 | `e6e29cec9f46` |
| [redo-height-r0](../bin/0.8.0/acceptance/synthetic-gui-r1/redo-height-r0.png) | 4 / 1 / 3 | `68e3122ea6a1` |
| [texture-r0](../bin/0.8.0/acceptance/synthetic-gui-r1/texture-r0.png) | 5 / 1 / 3 | `9e443c594d18` |
| [hot-off-before-recovery-r0](../bin/0.8.0/acceptance/synthetic-gui-r1/hot-off-before-recovery-r0.png) | 5 / 1 / 4 | `25d629ea02b8` |
| [hot-off-after-recovery-r0](../bin/0.8.0/acceptance/synthetic-gui-r1/hot-off-after-recovery-r0.png) | 5 / 2 / 4 | `25d629ea02b8` |
| [hot-on-after-recovery-r0](../bin/0.8.0/acceptance/synthetic-gui-r1/hot-on-after-recovery-r0.png) | 5 / 2 / 5 | `9e443c594d18` |
| [final-baseline-r0](../bin/0.8.0/acceptance/synthetic-gui-r1/final-baseline-r0.png) | 7 / 2 / 5 | `e6e29cec9f46` |

### 工具失败、旧诊断与退出

隐藏助手PID179904因根错误设置隐藏窗口而由根按创建身份结束，exit-1、crash0，原件保留，不能冒正常退出或判作产品崩溃。near-off助手未声明`r7NearOff`绑定，但原capture已执行保存，根读取同次回执，没有重发截图；退出助手首次点击使用失效UIA缓存元素，根重新枚举并在可见确认框使用Alt+y处理本验收副本未保存变更。详[绑定记录](../tmp/acceptance-0.8.0/synthetic-gui-r1/helper-binding-note-r0.json)及[退出助手记录](../tmp/acceptance-0.8.0/synthetic-gui-r1/exit-ui-helper-note-r0.json)。

实际可见PID181936正常exit0、crashBytes0，最终剩余产品进程0；未保存、不覆盖源图。初次token1旧呈现错误仍保留，后续成功只认当前完整身份的真实双门，不能称全程零错误。

根此前“blight_texture_levels.go缺render导入”的源审判断已撤回：原文件、READY及开发提交实际有导入，首轮已编译；不修改该文件或历史提交信息。根shader工具r0将JSON DateTime转字符串再Parse丢失时区/亚秒而误拒保护，原件未变，r1按原DateTime核54项通过；旧工具失败保留。

## 6. 保护、未验范围与后续

最终保护核492个产品输入与实际构建指纹一致，54项原地图、客户端、研究原件、旧报告/计划及封存的长度/SHA/时间戳保持；V2 config仅元数据，不读正文。合成源地图SHA保持，R6验收报告、R6原计划及1189项seal（SHA256 `3bf17b9d6a1fadc9e650c6b304154732ecc07c37ed245cfb4233415133832a13`）和更早封存不更动。本报告记录限定验收，后续Git维护/封存身份由根另记，未以文档变更重建产品或覆盖旧产物。

本批未做SaveAs、完整WPM逐格oracle、保存后新PID重开或普通FPS；没有原D3D8整帧像素等效结论。GUI实际为checkpoint5/Replay0，未执行GUI四尾回放。完整V3、旧GUI动作内seek、special/shore/层坡水作者域、完整FX/局部灯/anchor globals/现场数值环境与开关/全局sort/进程共享随机生命周期及G3等仍未完成，不因本批限定通过永久删去。

R8仅有tmp规划与静态补证，尚未授权正式产品或计划施工，候选接口/随机规则不作为已实现事实。此次仅由C维护原六当前文档并新增本报告，精确七路径交根审定、串行Git；C不运行测试、构建或UI。
