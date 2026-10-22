# V3施工计划与阶段记录（2026-10-22）

状态：**0.2.0 / R1限定模块已完成完整开发、集中修复与相关验收闭环。最终产品来源33e03439，导航两包CPU/race各17主35子通过、0失败/跳过；gui-r5最大化/还原/真实浏览拖动稳定，两项净编辑经真实GUI SaveAs、独立写集审计及同EXE新PID重开通过。旧矩阵按各自未变域来源沿用，并非全部在最终HEAD重跑；历史失败原件保持。**详[0.2.0验收报告](ACCEPTANCE-0.2.0.md)及[31项证据索引](../tmp/acceptance-0.2.0/acceptance-index-r0.json)。用户目标仍是完整War3原生渲染＋WE编辑，冲突优先KKWE可编辑渲染；固定Stand/固定环境不是最终范围。0.1.0历史来源与证据保留下文，不冒当前结果。

## 当前总路线与R1状态（限定模块已验，后续目标继续）

[研究基线](RESEARCH-BASELINE-2026-10-22.md)绑定r0的59份输入和r1的170项历史合同/原始转储清单及裁决；[D-01](RENDER-BEHAVIOR.md)管理原生渲染行为，[D-02](EDIT-SAVE-DEPENDENCIES.md)管理作者/派生/保存依赖。原始转储优先于摘要，bit8消费者、Undo外层树和DOO版本等冲突不直接写成实现常量。

| 单元 | 候选范围及owner | 完整边界/当前状态 |
|---|---|---|
| G0 规则/规格/证据 | C：AGENTS、README、docs | 审定c69b437f后完整开发；分源登记已执行范围和原失败，不扩大为全原生等效 |
| G1 编辑内核与历史 | A：internal/editdoc/** | 连续Raise/Lower/Plateau/Smooth及安全已载普通对象增删/移/旋/缩；完整7B点、typed dirty、Updated before/after、事件历史/保存。所有对象写入口含UndoRedo在作者提交前核C权威PlacementPolicy，pathing明确none且无未支持派生消费者；unknown失败关闭，不静默保旧WPM |
| G2 地表与对象显示 | B：internal/render/**及内部shader/合同 | 原生普通地表材质/UV/质量选mip/采样/分层alpha、已知DNC和SavedSHD receiver叠加子链（不是全部阴影）；精确消费本批点及安全对象delta、保旧flight。原批实际GPU含16次读回；空链/恢复及后续尺寸导航按相关合同与代表窗口验收，B身份保护未放宽 |
| G3 资源规则/桥接 | C：internal/sceneimport/**、必要gamedata及app适配 | 提供实际来源/SHA的BrushRules、安全对象manifest、原DNC/[FogOfWar]/SHD/边界输入；适配有限delta。显式KKWEEditorD3D8配置Quality2/cap512/UV0和固定12:00，不冒现场默认/实时昼夜；本批不扩全目录冷载或半接clock/FX |
| G4 输入/宿主生命周期 | C：internal/nativehost/**、internal/app/** | 有序手势/即时stamp、参数与对象选择变换、当前mirror拾取；最小化/resize/恢复、真实drawable、pending/superseded和恢复提示。保持owner线程，不把旧图标新代 |
| G5 观察接口 | A：internal/observe/**；C声明app窄桥 | 只接同一作者队列，支持本批有界事件/状态和准确呈现身份，不在HTTP绕开worker直接改Document |
| G6 集成与相关验收 | 根唯一Git/执行；A/B/C按owner完整修复 | 本批相关验收已闭环；维护独立提交后根绑定最终验收manifest，不为纯文档重建产品。下一批仍完整开发后集中验收 |

接口分层：app继续双核DocID/CAS；A的BeginBrush/StampBrush/EndBrush序号连续、每stamp即时有限发布、一次手势一个外层历史、取消只结束而保已提交可Undo；这是V3设计，不宣称KKWE最终Ctrl+Z粒度已证。A输出完整TerrainPointChange、typed DirtyChunk和PlacementChange；本批不写WPM；C适配B，不让A依赖render。两项policy在完整意图/实际点和松弛/halo计划后、任何作者/历史/桶改变前检查，覆盖Apply和UndoRedo；C冷manifest一次同步发布，nil/未ready/未知域失败关闭，无I/O/重入/客户端bool。高度若实际影响未支持域整命令拒绝；潜在Shoreline查询位不等于已有岸线，须核实际冷拓扑。类型见[接口](INTERFACES.md)。

实施收口：C实际读取UI/MiscData、UI/WorldEditData和地图逐键覆盖，RulesID绑定来源/SHA；MaxSlope保原度数，A按原静态初始化因子0x3C8EFA36及阈值消费。环境固定12:00/Fog=None，W3I游戏雾声明和原字节保留，FogOfWar四行LUT与SHD另域。可信GUI事件只在同worker绑定实际前态，不暴露自动CAS给HTTP；外部仍显式CAS。冷统计报告支持地块/示例点、拒绝原因和可编辑profile，不以全部拒绝冒完成可用性；修复后的实际候选已报告201988/230400格、19/512 profile，不能冒全部域开放。

集中窗口修复来源：C以本机手势身份隔离按/移/放与取消，菜单遵守旧输入顺序；候选派发与worker接纳数分开。错误保留原Job、当前显示分域更新，同错同身份日志去重。B处理空交换链暂态，C在正drawable的owner帧、Tick前bootstrap并后验有效图像，250ms至2s退避；暂停/调整/空链服务消息后无锁等待16ms，普通可呈现帧不加等待。上述c3eb892/fc5964e已集中验证；[原gui-r2失败汇总](../tmp/acceptance-0.2.0/gui-r2/r1-before-window-repair-summary.json)仍保留，不能用后续成功抹除。

最终相机修复33e03439：正drawable尺寸变化同锁递增；原生回调仅记录生命周期与取消，owner统一发布drawable。零增量导航与同值SetCamera不耗代，真实变化仍单调、饱和整次拒绝；B身份与严格receipt分类不改。相关两包CPU/race及[gui-r5](../tmp/acceptance-0.2.0/gui-r5/window-navigation-summary.json)最大化Camera3六次稳定、还原Camera4与原PNG相同、真实拖动Camera5和复位Camera6已证。后续高度点(340,110)+256raw及原D06Z row10071 X+32各有实际新帧，真实SaveAs仅DOO/W3E、独立审计及新PID重开均通过；不重复旧四笔刷或材质GPU矩阵。gui-r3和[gui-r4失败/还原原件](../tmp/acceptance-0.2.0/gui-r4/window-resize-summary.json)全部保留。

作者纹理涂刷、荒芜、含footprint对象及WPM完整贡献合并、bshd/动态投影、完整动态模型/附件/FX、实时昼夜/完整灯雾天气、专用悬崖/坡道、水/岸浪、区域/其余工具、全目录资源准备和原生整帧对照留在后续模块路线中，不永久排除。后续实现需成套定义/运行态/编辑/保存与显示，而非先塞未消费字段。单位/物品编辑及整游戏UI/脚本模拟没有因此自动获授权。

B已取得[571CE0普通非ramp静态规格](../tmp/research-adoption-20261022/normal-kernel/normal-spec-r0.md)及208条指令/PE同字节证据：只在同轴两邻都在时差分，边沿该轴零坡度，非ramp用raw ground高度。普通分支已纳入本批相关合同/GPU；首轮IEEE零符号失败后恢复原叉积运算顺序，不能省略零乘项。静态补证没有执行原指令/像素oracle，产品通过不改变该证据层；坡道/额外形变仍是后续域。

R1阴影范围明确为SavedSHD receiver子链，不冒全部原生影子。bshd bitmap贡献与动态/模型投影暂未纳入完整合同，C对象policy拒绝相关未支持消费者；高度完整dirty若需要它们重算也预提交拒绝，保原字节，不凭路径造投影。

WPM后续缺口是四个三元entry按selector门控折叠的实际常量、Save selector3选择项，以及5E7BC0冷建/54A650重算输入；不是只缺名称。荒芜还缺5ED8C0/5ED910/5ED9E0与纹理分配者链，runtime位归类和writer存在冲突，不凭单个位开放编辑。详[D-02](EDIT-SAVE-DEPENDENCIES.md)。

本批顺序：冻结规格/DTO/owner并保存计划→各owner完整实施全部生产路径和合同→根冻结来源并集中相关CPU/race/必要GPU/真实输入与保存门→集中收集失败、完整修复后复验→维护实际证据。只验证改动及直接影响，不跑旧全suite或普通FPS；不把早期逐项窄验的历史节奏延续为新批规则。

## 0.1基础阶段范围（历史，不是永久排除）

首期做出可见、可编辑、可保存的独立主链：W3E普通地表＋DOO普通装饰物/可破坏物固定Stand主网格，局部升降高度、已载模型摆放、Undo/Redo，实际Open/SaveAs对话框、相机和有界本地观察接口。只读DOO不等于整图单位/物品已呈现；新数据链采用常驻作者状态→局部patch→持久GPU资源，不能只是V2换名。

水、岸浪、专用悬崖几何、动态骨骼、粒子、局部灯及未调研工具不在首期实现；当前0.65环境＋0.35方向光不等于原生DNC，雾/阴影/荒芜替换亦未接入。单位/物品编辑、整游戏UI和脚本模拟未在0.1阶段获授权；未实现原生效果仍列于上方总路线。GUI简短显示首期范围和“基础光照、复杂效果未接入”。原生全流程与KKWE响应是长期对照目标，首期不以已有窄研究或V2画面冒充完整等效。

首次Western冷加载可慢，但在后台执行并有加载状态/错误，主窗口保持可交互；加载结果必须按请求代次发布，不能让过期结果覆盖新地图。编辑不再次整包解析或把成本挪到无提示首捕获。请求入队、作者提交、renderer Apply、真实completion及present分别观测；PNG另列，不承诺未测毫秒数或FPS。

## 0.1历史来源与依赖、通用隔离约定

- V2只读参考起点f3633f9，低层归档/格式代码可以独立复制后改模块导入，并逐包记录来源。禁止导入其`service`、`mapdoc`、`terrain.Loader`和`nativerender`建立热路；V2原`config.json`不读内容，全部旧tmp/bin及研究仓只读。
- 新模块`terrainstudiokaijuv3`、Go1.26；Kaiju初始b1b31c8，F6后固定`7f68f14cca44633ca5b85c2193262bd2bedddab8`；`src/libs`仍固定`14ec049b64064ce7a2abd4679acbd2b5b00ba3ae`。根负责独立gitlinks及`.gitmodules`，不引用或修改V2工作树。
- C导入归档低层完整闭包`mpq`11、`stormlib`6、`pathidentity`6、`memberbody`1个生产Go文件；保原安全SaveAs能力。按实际首期依赖导入`war3/w3e`、`doo`、`mdx`、`slk`、`blp`及其`dds/jpegscan`依赖，其他格式仅在实际依赖明确后纳入。不复制旧全地图派生管线。
- 保留固定内嵌StormLib/VC运行库/Vulkan loader和原文许可、完整bundle哈希/锁/提取/绝对路径核验；V3采用私有runtime目录名与发现身份。loader不替代显卡驱动，不引入软件ICD。
- 配置、工作根、缓存、连接文件均V3独立。原图只读，诊断/运行scratch仅`tmp/`；EXE/冻结主包/PE资源/PNG/SaveAs副本仅`bin/`，当前通用构建目录为`bin/<版本>/<来源SHA>/<运行名>/`。0.1历史产物保持原路径不迁移；内嵌DLL沿EXE邻接提取为V3私有持久资源，不误称tmp scratch；CreateNew保护旧产物。两目录忽略，源码及必要固定第三方输入另记录身份。
- 唯一真实验收输入为`D:/dzclient/Game/Warcraft III Frozen Throne/Maps/dz/other/西方世界的劫难7 1.7.6.w3x`，232,905,738字节，SHA256 `62aa60a66f802d79567d9600913f75ee75a12af90f7e728340c426515404bfee`；客户端为其上层Warcraft III Frozen Throne 1.27.0.52240。根已记录`tmp/foundation-20261022/input-before.json`和`v2-protection-before.json`；不加载其他地图，SaveAs只写V3 bin新路径。

## 0.1历史模块、owner与完成边界

| 单元 | 唯一owner与路径 | 完整实现要求 |
|---|---|---|
| F0 项目约定/接口 | C：根元文件、`docs/**`；Git归根 | 本计划、接口、证据状态先审定保存；接口不冒现有产品事实 |
| F1 常驻编辑状态 | A：`internal/editdoc/**` | Open(path,opts)一次解析W3E/DOO并保护原包，常驻页/slot＋generation/空间桶、局部patch/历史；SaveAs串行写新副本但State读不等大图I/O，Saving/ErrBusy明确；失败不半提交 |
| F2 精简GPU renderer | B：`internal/render/**`及其内部assets/合同 | 直接用FW SceneFrameSource/SceneResourceOwner；持久几何/纹理/管线及有界动态数据，地表与固定Stand普通网格；局部Apply、旧flight安全、目标revision真实completion＋present、错误与冷恢复 |
| F3 底层导入与静态资源 | C：共享归档/格式/客户端资源代码、`thirdparty/**`、新导入适配 | 最小依赖闭包；通过A.ReadOriginalMember按地图优先解析，只有明确ErrMemberNotFound才回游戏库；像素/采样与固定Stand烘焙内容进入AssetKey，全部支持对象在冷建登记，不按任意预算静默丢内容，未支持列原因与数量 |
| F4 可见宿主与桥接 | C：`cmd/**`、`internal/app/**`、`internal/nativehost/**`；A完成F1后独占`internal/observe/**` | 新宿主及真实对话框/相机/工具/UndoRedo/SaveAs；C预检已载profile并转A操作，再将ChangeSet转B DTO，在owner线程应用；保存后台调用A.SaveAs，后台任务有界、结果带代次；观察仅调用app窄接口 |
| F5 构建与集成 | B接管`build/windows/version.rc`、`scripts/build.ps1`、`scripts/verify-related.ps1`；C主包及app版本/文档，根执行构建/Git | 版本统一0.1.0，工具动态发现，bin冻结主包/资源、tmp日志/回执，输入前后身份；不在cmd散落syso，不重用旧配置/产物 |
| F6 集中相关验收 | 根唯一执行，A/B/C按owner修复 | 全模块源码/合同完整后再集中运行，下表对应检查；失败原件保留，必要修复独立检查点 |

A/B公开DTO和函数由各owner提供并在[接口约定](INTERFACES.md)统一；C负责适配，不代写A/B类型。签名或所有权变化先报根，避免两边同时编辑共享文件。根只协调/验收/Git，现有Sol/max实际开发，不派子代理。

## 0.1历史施工顺序与交付门

1. 根审定并保存F0；冻结A/B/C接口、固定依赖和文件边界后，分别授权完整模块。
2. A/B实现各自常驻编辑/renderer全路径和合同源码；C导入低层、搭新宿主与静态资源桥接，不能先以空窗口宣称主链完成。
3. C整合实际GUI、观察、保存和版本/构建入口；A/B/C各交源码READY、准确测试选择器、依赖与已知限制。此时仍不填测试通过。
4. 根在全批完整后集中运行直接相关CPU/race、必要真实GPU与构建；集中收集发现、按owner完整修复后再复验，保原日志，不逐小改跑测试，未变域不反复扩大测试。
5. 根用同候选EXE进行唯一Western代表编辑/新revision画面/单SaveAs独立审计/新进程首开；记录错误、范围和原图保护，不扩大旧全矩阵。
6. 只有相应门实际完成后更新协议事实/验收文档、保存独立中文检查点和同SHA产物；不预填首期完成或长期1:1已实现。

## 0.1历史改动→验证映射（实际范围与来源见末节及验收记录）

| 改动或直接依赖 | 最小相关验证与实证 | 不证明什么 |
|---|---|---|
| A常驻页/slot/历史/序列化 | 高度与暖资产摆放、身份/generation、空间桶、UndoRedo/分支/失败原子性、只读视图/旧lease、原W3E/DOO独立期望；相关CPU/race | 不冒所有KKWE工具或V2全编辑矩阵 |
| B局部GPU资源与固定Stand | 初建/局部patch/尾增删、容量/取消/错误、旧flight/资源退休、真实completion/present；必要实际Vulkan读取/绘制与代表PNG | 不冒完整原生灯雾/动态动画/粒子或普通FPS净益 |
| C导入及Open/SaveAs | 固定runtime身份/实际加载、原包只读、已知授权成员写集/未知成员保留/前缀、对话框取消与失败、保存快照与后续编辑隔离 | 不重复无关loader攻击/完整FWsuite，不覆盖原图 |
| C宿主/异步/观察 | 后台加载阶段/错误/过期结果丢弃，GUI相机/选工具/UndoRedo，观察与GUI同一命令链、revision/帧匹配，失败旧图不标新代 | HTTP成功或占位画面不等于新模型呈现 |
| 实际Western闭环 | 普通地表/固定模型实际窗口；代表局部升降和暖资产摆放/UndoRedo；对应新帧与关键PNG；单SaveAs独立成员审计＋新PID重开；正常退出、保护旧文件 | 不测普通FPS/ABBA、多图/多开、旧整仓或完整FWsuite |
| 热编辑耗时 | 请求入队/作者提交/Apply/completion/present分列，PNG在外；几何dirty数量、资源新建/复用可诊断 | 不把inclusive CPU/GPU相加或虚构KKWE等速阈值 |

## 0.1历史执行事实与修复来源

F0 ebcb923、独立依赖c13cb6c、底层导入910a68b、A作者89b53fc、B renderer03835b7、朝向修复9a416ce、观察855297d、C集成c0158fc及构建入口均已保存。首轮来源`0a6746e2c2d9e1b4472b8695af842388cae83f5b`，FW初始b1b31c8；[CPU](../tmp/verification/foundation-cpu-r0/summary.json)/[race](../tmp/verification/foundation-race-r0/summary.json)各41主6子通过、1个GPU条件skip、7包通过，源码前后保持。后续按直接影响定向重验，不把这些不同来源结果写成最终HEAD全套重跑。

| 发现与独立检查点 | 已执行结果 | 证据 |
|---|---|---|
| GPU r0：普通设备创建的cgo嵌套Go指针未pin，尚未绘制；FW窄修7f68f14，主仓35e5a98 | FW mock CPU/race各3主19子通过；默认cgo检查保留，不强求descriptor扩展 | [原失败](../tmp/verification/foundation-gpu-r0/summary.json)、[FW CPU](../tmp/verification/framework-pinning-cpu-r0/summary.json)、[FW race](../tmp/verification/framework-pinning-race-r0/summary.json) |
| GPU r1：设备/交换链已成功，Count4采样表仍要求descriptor indexing；改4个Count1普通绑定，来源d7931ba | render相关CPU/race各12主2子通过、1个GPU条件skip；GPU r2真实1主通过、0 skip | [r1失败](../tmp/verification/foundation-gpu-r1/summary.json)、[CPU](../tmp/verification/render-samplers-cpu-r0/summary.json)、[race](../tmp/verification/render-samplers-race-r0/summary.json)、[GPU r2](../tmp/verification/foundation-gpu-r2/summary.json) |
| GUI r0：地图覆盖BLP的重复1×1尾级被误拒；导入修复9ea0ebd | 连续有效mip保留，额外尾级须完整验证后截为合法GPU链；相关CPU/race各3主7子通过 | [成员证据](../tmp/foundation-20261022/blp-audit/city-round-tiles-header-r0.json)、[CPU](../tmp/verification/blp-tail-cpu-r0/summary.json)、[race](../tmp/verification/blp-tail-race-r0/summary.json) |
| GUI r1：完整17项地面表被错误限制为≤16；render修复6049b14 | 保全17项，v11点仍按低4位取索引，未发明扩展位语义；terrain相关CPU/race各4主6子通过 | [W3E原始证据](../tmp/foundation-20261022/terrain-audit/w3e-header-points-r0.json)、[CPU](../tmp/verification/terrain-palette-cpu-r0/summary.json)、[race](../tmp/verification/terrain-palette-race-r0/summary.json) |
| GUI r2：原生Open/地表模型/局部编辑通过，但底部状态被覆盖、选择器未泵消息，历史非致命帧错被误报当前失败；宿主修复354ec1b | 标题承载必要状态、owner线程有界泵picker及输入屏障、按当前完整成功票据分类历史帧错；相关CPU/race各5主13子通过 | [r2实证](../tmp/foundation-20261022/gui-r2/summary.json)、[CPU](../tmp/verification/native-ui-cpu-r0/summary.json)、[race](../tmp/verification/native-ui-race-r0/summary.json) |
| 快捷键边沿，3186c26 | 同轮Ctrl按放保Z/Y边沿，相关CPU/race各3主4子通过、0 skip；真实快捷键未验成 | [CPU](../tmp/verification/shortcuts-cpu-r0/summary.json)、[race](../tmp/verification/shortcuts-race-r0/summary.json) |

所有失败原件保留。FW最终固定`7f68f14cca44633ca5b85c2193262bd2bedddab8`，libs仍为`14ec049b64064ce7a2abd4679acbd2b5b00ba3ae`，不修改V2。shader编译/spirv-val、mock合同、实际Vulkan、真实窗口和存盘证据分别记账。

## 0.1历史：r4中止检查点

当前产品`3186c260a97d7787a43c3a5717aed4071420ca3e`，production-r4、CLI/PE 0.1.0，14,873,088B，SHA256 `947d8b80b2d28baffb0d003a3a2bf3aab830c9c564ee3d4708df332b405a8456`，见[构建回执](../tmp/build/foundation-production-r4/build-result.json)。未变域按对应来源沿用，不声称最终同HEAD全套重跑。

r3已证标题恢复、近景拖拽/滚轮、选择器文字/筛选/双击/关闭/无穿透、鼠标摆放、菜单Undo及第二次新高度点击；首次Ctrl+Z/首次height点击未出新作业，原件保留，不将旧job当成功。r3仅有正常关闭/PID消失/crash空，无可查询退出码，见[r3汇总](../tmp/foundation-20261022/gui-r3/summary.json)。

r4只取得预热木箱新增到rev2的新帧；用户转向研究后中止。cleanup Undo回rev3/dirty=false/count17258；最小化期间曾因drawable mismatch等待/报错，随后关闭前回执取得rev3/token58147成功票据。这是清理记录，不提升为快捷键/最小化恢复功能验收。r4监督取得exitCode=0、crashBytes=0，见[中止原因](../tmp/foundation-20261022/gui-r4/research-steering-checkpoint.json)、[清理终态](../tmp/foundation-20261022/gui-r4/cleanup-before-close.json)、[退出](../tmp/foundation-20261022/gui-r4/exit.json)。

SaveAs独立审计、新PID首开及真实快捷键仍未执行通过，留待审定批次完成后的集中门，不在研究整合期间继续碎片测试。完整历史和r2小样本观察见[验收记录](ACCEPTANCE-0.1.0.md)。
