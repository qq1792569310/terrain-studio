# 0.9.0 / R8 荒芜置清与直接派生限定验收

2026-10-24。根已按[验收裁决](../tmp/r8-20261024/root-coordination/acceptance-decision-r0.md)判定本批限定模块通过：普通干陆荒芜置清作者链、进程共享随机事务、动态View资格，以及直接暖派生、恢复和保存保护已在下述来源与支持域内闭合。**完整V3仍未完成。** 本报告保留首轮失败、两批窄修及各层实际来源；文档维护本身不重新执行测试、构建或窗口操作。

## 1. 权威记录与产品身份

| 根原件 | 长度 | SHA256 |
| --- | ---: | --- |
| [逐主分源覆盖](../tmp/acceptance-0.9.0/concentrated-results-final-r2.json) | 64151B | `c9226ea1203c43bb15807ea62ad42bfada62bb8c8b5652896f9c8822d77d40fe` |
| [真实窗口、保存及新PID汇总](../tmp/acceptance-0.9.0/window-summary-r0.json) | 56224B | `dccabbbaad15030b3c67974ce90322ef6101c7820c5216765538d6eb4c7f1da6` |
| [最终保护](../tmp/acceptance-0.9.0/final-protection-r0.json) | 2551B | `2c5275ca5b5176b956f353514904208c6086d9dbb0ac2ae43f2aa2c17876fe2d` |

实际产品为[0.9.0生产EXE](../bin/0.9.0/9930b9f928d04ec98af78dcfd9bb912189d6e492/r8-production-r0/terrain-studio-kaiju-v3-0.9.0.exe)，来源`9930b9f928d04ec98af78dcfd9bb912189d6e492`，17126912B，SHA256 `2844fe6b9225995d7088ba30fb872ed744ae69e756453c12b540dcb3274c2c01`。[构建原件](../tmp/build/r8-production-r0/build-result.json)核CLI `terrain-studio-kaiju-v3 0.9.0`、AMD64/PE32+、GUI子系统、文件与产品版本0.9.0、内嵌Vulkan loader及资源身份。后续`bee4363`仅改变两个合同文件，根核1987项实际编译输入长度/SHA全部保持，因此真实GUI继续使用上述EXE；没有将其写成`bee4363`重新构建产物。

固定新池为A `v3_math_fresh_sol`、B `v3_render_fresh_sol`、C `v3_integration_fresh_sol`，均**GPT-6.1 Sol/max**；根只协调、源审、集中验收及串行Git，新池不派生，旧池不唤醒。原[正式计划](R8-BLIGHT-BRUSH-PLAN.md)由`64c213cfa62ab5c1e1dc268134defe559ece412d`提交后另获实施授权，准确范围A20/B7/C25共52产品及合同路径。所有权、26新/63直接旧共89主与8包逐名选择器仍见[审定合并清单](../tmp/r8-candidate/root-coordination/unified-plan-r0.json)，本报告不扩为全项目验证。

## 2. 已实现的限定行为与证据层

| 行为 | 本批事实及边界 |
| --- | --- |
| 进程共享随机 | `--version`无资源副作用路径保持；接受命令及worker/observe启动前一次真实GetTickCount构造Process，所有Controller/Doc注入同指针。DWORD 0及回绕有效，不以残留lastError判失败；无seed1 fallback、无公开seed。事务、跨Doc共享和失败/Noop随机提交由受信合同核，真实产品不固定种子。 |
| 冷规则与身份 | 五DCT逐键胜出来源、完整原GroundIDs/fullN priority、RulesID、SameResources深语义及nil与已准备空值区别已接入。原缺section/key/元素取0；给定token首byte单引号按最多4字节rawcode，否则按Windows long32的ASCII base0/符号/前缀/尾停/无转换0/溢出饱和处理。底层I/O、坏容器和priority SLK资源门保持，不借DCT回退放宽。 |
| 作者资格与桥接 | 静态底表保非blight拒因，调用期真实before/after View核完整R6 halo；不保留借用、不重入Doc。两处7B桥保`0xd0`拒绝及纯`0x20`的GroundMaterial分类，整尾不截断，Blight实际准备门与渲染背压先于作者发布。高度遇尚未闭的荒芜消费者仍拒绝。 |
| 连续输入与显示 | 中文菜单工具、真实连续置笔、一笔多Stamp/一次作者提交、逐Stamp Shift、取消/排队/迟到事件由直接合同核；本次窗口实际置笔和公开API清除另分列。ShowBlight是独立显示状态，不授予作者能力，也不改变作者7B。 |
| 派生、恢复与保存 | 实际作者完整delta进入局部地表/荒芜/pathing派生、历史和恢复；CPU/race、唯一小GPU、真实窗口、独立保存副本审计及新PID冷重开分层证明。冷Prepared资源摘要不等于当前暖渲染完成态。 |

原静态字节闭证、Microsoft CRT/ABI语义推论与V3容器兼容裁决仍依[计划输入](R8-BLIGHT-BRUSH-PLAN.md)分层。A14独立向量与C24给定token例属于受信CPU/race合同；本次通过不补成原INI producer完整语法或任意现场locale的闭证，也不将原DCT整数转换泛化给SLK数值。

## 3. CPU/race的原失败、窄修及最终覆盖

三开发提交为`6f56ea9`、`0f007c2`、`0fe9baa`。首轮来源`0fe9baaafe006a7bc5c9b822cb6f24f10447540f`的CPU/race各89主中82通过、7失败；原日志、失败子项和输入身份均保留。

| 实际轮次 | CPU与race各自的主结果 | 各自子结果 | 本轮来源 |
| --- | --- | --- | --- |
| 首轮r0，8包89主 | 82过、7败、0skip | 175过、1败、0skip | `0fe9baaafe006a7bc5c9b822cb6f24f10447540f` |
| r1，2包10主 | 8过、2败、0skip | 3过、0败、0skip | `9930b9f928d04ec98af78dcfd9bb912189d6e492`，含A修复`d513f09` |
| r2，1包2主 | 2过、0败、0skip | 0子项 | `bee4363e1c270f88897ddd2fd30768689a9fa61d` |

最终CPU与race**各89个逐名主通过，来源为79@0fe9baa＋8@9930b9f＋2@bee4363**，逐项见权威覆盖中的`modes[].coverage`。这是各主最后实际通过来源的并集，不是最终SHA整89主重跑；子项也不把多轮重复运行相加冒作唯一覆盖。包分布为cmd/terrain-studio 2、app 22、editdoc 24、nativehost 2、observe 3、render 11、sceneimport 22、war3/kkwerand 3。

首轮失败及修复均保原目标和生产门：

- A的`TestR8BlightPathingSaveAndReopen`在低层构造MPQ成员时分隔符不符合该写入层，`d513f09`只修合同创建键、保逻辑正斜杠读取覆盖，并在Bind/编辑前逐一核原成员；生产保存/MPQ语义未改。
- C的六项失败包含旧cliff合同未进入真实非空作者候选、水域缺完整寻路输入、NULL fixture fullflags不符真实资源合同。r1仅修`terrain_policy_test.go`及`cliff_capabilities_test.go`：NULL使用既有`0x80ff0001`，补受信完整Water规则，真实非Noop载体取得A完整净证/View，并观测Begin/Stamp/Apply/End全部返回错误。故意非法位负例须命中指定语义门，不能以净证不符或提前Noop代替原拒因。
- 旧双域合同改为真实height View附GroundMaterial dirty，核两域资格；**没有验证同点height+material混合作者写入**。纯`0x20`以真实A荒芜候选到未准备资源门；其它禁止位保持。共有helpers的全部9个直接sceneimport主加A保存主组成r1的10主，未只复验原6失败。
- r1剩余两主为`TestR6SceneImportCliffHeightPolicyKeepsMaterialAndUnsafeConsumersBlocked`和`TestR8SceneImportHeightFullHaloAndResourceReadiness`。完整row-major邻点low4变化的after View已含中心`0x20`，未准备资源会先在cell(7,7)返回“荒芜作者消费者未闭或资源未准备”，早于中心本点资源门。r2只修这两主内部的精确拒因断言，保typed ErrUnsupported、完整真实候选、资源未准备前置、作者不变及全部后续断言，不改排序、点集、helpers或产品政策。

完整授权与诊断分别见[r1窄修授权](../tmp/r8-20261024/root-coordination/repair-authorization-r1.md)、[C r1只读诊断](../tmp/r8-20261024/c-repair-r1/diagnosis-manifest-r0.json)、[r2窄修授权](../tmp/r8-20261024/root-coordination/repair-authorization-r2.md)及[C r2交付](../tmp/r8-20261024/c-repair-r2/repair-ready-r0.json)。根只为r2集中两主CPU/race，已过8主、原79主与GPU沿其实际来源，不重复构建相同生产输入。

## 4. 唯一实际GPU门

来源`0fe9baa`的`TestR8BlightAuthorDeltaActualVulkanAndHotRecovery`实际执行Vulkan，**1主3子通过、0skip**，见[原GPU汇总](../tmp/verification/r8-gpu-r0/summary.json)，SHA256 `421477bc615844a8278f75c6629088bec2cdb02ed0ea7e77bb3f2e9b31f76f02`。它由真实A作者生成完整delta进入B，未复制C的桥接算法；C桥、政策和宿主背压另有直接合同及真实窗口证明。

实际**8次图像复制**，slot0/1/2为**2/4/2**；**9次observer完成**为**2/4/3**，其中1次没有图像复制；另有**2次独立无截图probe**。这三层分别计数，不相加成复制数。实际checkpoint恢复为**RestoreRevision3/ReplayCount4**，current7、Cliff/Shadow与Surface等字段及新owner/fence/present/receipt按原合同核；没有新增Model/Blight ReplayCount公开字段，也不靠新Scene或epoch数值大小证明owner。

实施期普通ground夹具依[r1澄清](../tmp/r8-20261024/root-coordination/implementation-clarification-r1.md)为每槽单个256×256已选原级Clamp，Blight仍完整256→1普通0E；无新shader或旧R7大GPU矩阵/FPS重跑。GPU3/4恢复事实不移记到真实GUI。

## 5. 独立小图与真实窗口

独立fixture工具依[归属r2](../tmp/r8-20261024/root-coordination/implementation-clarification-r2.md)由固定B交付，[READY](../tmp/r8-20261024/b-acceptance-fixture-r0/ready-manifest-r0.json)为6730B、SHA256 `eebd694e2b221c1af31ea054d771588e45ece39043320b0f772061053a5a7210`。`generate`、`audit`、`audit-save`三CLI独立；根沿首轮来源编译、生成并另次审计原图均通过，见[fixture执行汇总](../tmp/verification/r8-fixture-r0/summary.json)。工具不调用产品作者、荒芜/pathing或C planner生成golden。

事前[GUI/Save oracle](../tmp/r8-candidate/c-scope-r0/gui-save-oracle-r0.json)声明17×17 v11/289点、原palette `Ldrt/Ldro`、真实priority 2/1、正确W3I相机Bounds、64×64共4096格WPM全`0x40`及地图五DCT=100；中心(8,8)/world(0,0)，置笔后[6..10]²共25点选低4=1、仅中心置`0x20`，WPM仅[30..33]²共16格为`0x60`。资源仍真实读取，产品仍正常消费真实Tick随机，确定性golden来自输入约束；没有产品公开seed或默认1。合成图为132553B、SHA256 `c9278b1e9c5b4c56b3a966652af623d7d4dae3ef82e30c99232f337535b8bddb`，有8成员及512B前缀，是明确合成预览图，不宣称零售可运行地图。

主可见窗口为**PID175932**、Doc `339745036666b14ed693f81af7038ecf`。原生菜单选择荒芜工具、方形尺寸1短拖实际产生**3个Stamp、一次作者revision1→2**，全25点及16格符合独立golden。同态公开API set为Noop；set态高度请求由实际作者政策在提交前拒绝，错误为“地块7,7：荒芜作者消费者未闭或资源未准备”，全状态未变。此为预声明负例，不是产品回归。

实际完整状态与新帧按下表逐层核；13次状态检查每次全289点7B及4096格Save3，不用抽样点或产品结果倒造预期。

| 实际操作/状态 | 作者revision | 完整状态次数 | PNG数 | 结果 |
| --- | ---: | ---: | ---: | --- |
| 冷开base | 1 | 1 | 1 | 作者/WPM基线、空历史及真实资源已核 |
| 原生连续set | 2 | 1 | 1 | 25点、16格、4个热荒芜quad；同态API set另核Noop |
| 公开API `Shift:true`清除 | 3 | 1 | 1 | 仅中心清20，保25点底材，WPM回全40 |
| 清后合法高度+256raw | 4 | 1 | 1 | 全作者/WPM与真实新帧正确 |
| Undo高度、Undo清除、Undo置笔 | 5/6/7 | 3 | 3 | 顺次回clear/set/base；rev7 Dirty=false、DerivedDirty=false、CanUndo=false，PNG逐字节回原 |
| Redo置笔 | 8 | 1 | 1 | 回set热数据与PNG |
| 原生ShowOff | 8 | 1 | 1 | 仅显示状态变，热作者/派生保持 |
| 同Doc恢复、再原生ShowOn | 8 | 2 | 2 | Off恢复图精确保持、On热图精确恢复 |
| 唯一SaveAs后 | 8，SavedRevision8 | 1 | 0 | 保存后的完整set状态，Dirty/DerivedDirty=false |
| 同EXE新PID冷重开 | 1 | 1 | 1 | 保存热数据成为新冷基线、无旧历史、PNG精确相等 |
| 合计 | 分层见原件 | **13** | **12** | 另有**9组**实际资源/profile核对 |

rev7净Undo回clean基于本图预声明的正确WPM `0x40`基线；PathingTouched仍true，不伪造未编辑。R7原全0WPM导致首次物化义务、最终Dirty/DerivedDirty=true的历史保持。本批没有通过改生产dirty规则或额外SaveAs清除脏态。

同Doc GUI恢复实际**Scene1→2、RestoreRevision8/ReplayCount0**；环境revision、完整热作者/派生hash、资源目录与Off PNG保持，ShowOn后热PNG恢复。它证明热checkpoint恢复，不是GUI四尾回放；GPU独立门的3/4仍另记。

12份PNG原件在窗口汇总中逐项绑定同Doc/revision/environment、实际completed与presented时间、submission/flight/样本hash；API job完成不单独充当已呈现证明。代表性的[原生set热PNG](../bin/0.9.0/acceptance/r8-gui-r0/09-native-set.png)与[新PID重开PNG](../bin/0.9.0/acceptance/r8-reopen-r0/05-reopened-hot-data.png)均为324591B、1280×780、SHA256 `b4c92e5264c2230b7703e188e4a435ba9328d75d0a376b597b3cd406e8e00eb1`。同Doc Off恢复前后的PNG均为323743B、SHA256 `846264882105997a7e2699cef6fa512197d06fa7a7901e6772a9954d158e7961`。

## 6. 真实资源与冷/暖摘要

9组资源核对从实际安装的CPU Prepared摘要读取constructor-selected事实，不从像素颜色或离线候选推断来源：Outcome=Ordinary、NativeObjectPresent=true；Requested=`TerrainArt\Blight\Lords_Blight`，Selected=`TerrainArt/Blight/Lords_Blight.blp`，真实源为`war3.mpq`的`terrainart\blight\lords_blight.blp`，193857B、SHA256 `29d7194683dd2346172b06cf9a0157b32548f825e98be5853b4e94cc9893d35d`，原尺寸512×256、Extended=true、完整flags=`0x0000000e`。同资源CatalogHash为`8bba1c745fe0f08d79ee3b0a228094d7481f6270f42bd957cc40c03b63ee83d4`。

完整Profile为Ground Target1/TextureQuality2/LegacyMaxDimension512/UVQualityCache0、LODBiasBits `3204465033`（`0xbf004189`）、Implementation1、FragmentShaderSHA `da8bdf5a52fdded3947fde6429f303dfa340f4acc72e8c6543caecaf38e55866`。资源/source/profile经热编辑、显示切换及恢复保持绑定；新PID从保存副本重新准备并独立核对。

`Snapshot.Blight`仍只表示**所属Doc已安装的初始CPU Prepared资源**。主窗口最初PreparedQuadCount=0，热set时仍0；当前暖renderer实际4quad和BlightSampleHash由其实际状态/完成帧核。新PID以保存set态冷开时PreparedQuadCount=4。不能要求同窗口冷计数随热编辑变化，也不能把CPU摘要当GPU接纳/呈现或新增Applied字段。

实际冷规则日志核fullN=2、PriorityHash `3bc74b9a3464e9c0e90435cb3a19c04b919de77de9563ebd7ad38494a316d5d2`，五DCT均取地图`war3mapmisc.txt`的100，64B、SHA256 `46d3c606a336e55b33f8e07e085f4c6fbd249d89fde996a9f001604afe67c378`。保存后W3E来源变更可使新Doc RulesID不同；不强求跨Doc RulesID、随机绝对相位或样本hash相等，PNG/作者/资源各按本层实际身份核。

## 7. 唯一SaveAs、独立审计、新PID与退出

主窗口仅一次原生SaveAs写[新副本](../bin/0.9.0/acceptance/r8-gui-r0/saved-r8-r0.w3x)，132703B、SHA256 `29c19a4c7d01a1785d38a1b493b251d7a65f4614154535e55c258156e39fafa4`；逻辑写集仅`war3map.w3e`与`war3map.wpm`。保存job为completed、无重复提交，源合成图保持原长度/SHA/时间。

[独立保存审计](../bin/0.9.0/acceptance/synthetic-r8-r0/fixture-save-audit-r0.json)为9584B、SHA256 `6c544603010eb987f68426da2991dbc066f586ac7276a974edb06988050eca02`：核完整289点7B、25点set终态、全4096格WPM中的16格60/其它40、完整原Ground/Cliff palette；六非写集成员`war3map.doo`、`war3map.w3i`、`war3map.shd`、`war3mapMisc.txt`、`r8-fixture.txt`、`opaque/r8-preserve.bin`以及512B前缀逐字节保持。该审计独立读副本，不借产品保存回执或作者公式作golden。

同一SHA EXE以**新PID170080**、新Doc `eef04b6c7085461313dd7cae5324e044`冷重开副本；全作者/WPM、真实资源/profile和热PNG正确，revision/SavedRevision均1、Dirty/DerivedDirty=false、CanUndo/CanRedo=false、HistoryBytes=0。新进程仍真实时钟初始化，不宣称实测种子值或重用旧进程随机绝对相位。

PID175932与PID170080均正常**exit0、crashBytes=0**，受控进程与窗口剩余0。下列工具问题保原记录，不能写成产品失败或删掉首次失败：

- [Save UI缓存失效](../tmp/acceptance-0.9.0/gui-r0/55-save-ui-tool-error.json)：`set_value`的元素引用过期，根重新观察可见焦点后输入文件名路径；未额外提交保存。
- [根汇总工具r1失败](../tmp/acceptance-0.9.0/root-summary-tool-note-r0.md)：dot-source公共库的`Mode`参数验证属性与循环变量冲突，未运行Go/构建/产品或生成最终结果；工具r2仅改循环变量名，实际CPU/race及原失败保持。

## 8. 保护、未闭项与本次维护

根[最终保护](../tmp/acceptance-0.9.0/final-protection-r0.json)核**513项产品输入**匹配最后实际合同来源、**1987项实际编译输入**保持、**63项原件/旧封存**的长度/SHA/UTC ticks保持，原合成图不变，受控PID剩余0。V2 config只核长度/SHA/时间，未读正文；框架及原保存核不因合同修复改变。R7[报告](ACCEPTANCE-0.8.0.md)、[原计划](R7-BLIGHT-PLAN.md)及旧封存、R6及更早历史均不追改。

仍未执行或未闭的范围：真实GUI Shift＋鼠标清除组合；同点height＋material混合作者写入；原INI producer完整语法与任意现场locale；跨进程随机绝对相位/GetTickCount种子实值；普通FPS、Western大图完整矩阵、原D3D8整帧等效、零售地图运行。层/坡/水与岸浪、special、puff/完整FX、局部灯/全局排序、旧GUI seek、现场环境及G3等完整V3目标继续保留，不因本限定模块通过删除。

R9当前仅A/B在tmp中的静态补证候选，没有正式产品施工授权；不能写成已实现或已验。当前仅授权C维护AGENTS、README、CONSTRUCTION-PLAN、INTERFACES、PROTOCOL-AND-EVIDENCE、R8原计划的追加当前记录，并新增本报告七路径；只作文本/链接/哈希静态核对，源/工具与原计划历史不动，不重测/重建/运行/Git。七文档交根独立审定、验收提交后由根封存，本报告不预填尚未生成的0.9 seal身份。
