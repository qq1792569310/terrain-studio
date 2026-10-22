# V3首期施工计划（2026-10-22）

状态：**相关CPU/race及真实Vulkan门已通过；Western r2已实际打开、呈现并完成局部编辑/撤销。宿主选择器、标题状态与历史帧错误窄修已保存354ec1b并定向复验，r3候选已构建；r3真实GUI工具、单SaveAs审计和新PID重开仍待根结果，不预填首期完成**。用户已授权在独立目录开展V3，不再沿用研究审查时“尚未授权实施”的历史状态。首版0.1.0，分支由根建立为`codex/v3-foundation`。

## 目标与范围

首期做出可见、可编辑、可保存的独立主链：W3E普通地表＋DOO普通装饰物/可破坏物固定Stand主网格，局部升降高度、已载模型摆放、Undo/Redo，实际Open/SaveAs对话框、相机和有界本地观察接口。只读DOO不等于整图单位/物品已呈现；新数据链采用常驻作者状态→局部patch→持久GPU资源，不能只是V2换名。

水、岸浪、专用悬崖几何、动态骨骼、粒子、局部灯及未调研工具不在首期实现；当前0.65环境＋0.35方向光不等于原生DNC，雾/阴影/荒芜替换亦未接入。单位/物品编辑、整游戏UI和脚本模拟不加入当前任务。GUI简短显示首期范围和“基础光照、复杂效果未接入”。原生全流程与KKWE响应是长期对照目标，首期不以已有窄研究或V2画面冒充完整等效。

首次Western冷加载可慢，但在后台执行并有加载状态/错误，主窗口保持可交互；加载结果必须按请求代次发布，不能让过期结果覆盖新地图。编辑不再次整包解析或把成本挪到无提示首捕获。请求入队、作者提交、renderer Apply、真实completion及present分别观测；PNG另列，不承诺未测毫秒数或FPS。

## 来源、依赖与隔离

- V2只读参考起点f3633f9，低层归档/格式代码可以独立复制后改模块导入，并逐包记录来源。禁止导入其`service`、`mapdoc`、`terrain.Loader`和`nativerender`建立热路；V2原`config.json`不读内容，全部旧tmp/bin及研究仓只读。
- 新模块`terrainstudiokaijuv3`、Go1.26；Kaiju初始b1b31c8，F6后固定`7f68f14cca44633ca5b85c2193262bd2bedddab8`；`src/libs`仍固定`14ec049b64064ce7a2abd4679acbd2b5b00ba3ae`。根负责独立gitlinks及`.gitmodules`，不引用或修改V2工作树。
- C导入归档低层完整闭包`mpq`11、`stormlib`6、`pathidentity`6、`memberbody`1个生产Go文件；保原安全SaveAs能力。按实际首期依赖导入`war3/w3e`、`doo`、`mdx`、`slk`、`blp`及其`dds/jpegscan`依赖，其他格式仅在实际依赖明确后纳入。不复制旧全地图派生管线。
- 保留固定内嵌StormLib/VC运行库/Vulkan loader和原文许可、完整bundle哈希/锁/提取/绝对路径核验；V3采用私有runtime目录名与发现身份。loader不替代显卡驱动，不引入软件ICD。
- 配置、工作根、缓存、连接文件均V3独立。原图只读，诊断/运行scratch仅`tmp/`；EXE/冻结主包/PE资源/PNG/SaveAs副本仅`bin/`，版本目录采用`bin/0.1.0/<来源短SHA>/`或等效唯一新路径。内嵌DLL沿EXE邻接提取为V3私有持久资源，不误称tmp scratch；CreateNew保护旧产物。两目录忽略，源码及必要固定第三方输入另记录身份。
- 唯一真实验收输入为`D:/dzclient/Game/Warcraft III Frozen Throne/Maps/dz/other/西方世界的劫难7 1.7.6.w3x`，232,905,738字节，SHA256 `62aa60a66f802d79567d9600913f75ee75a12af90f7e728340c426515404bfee`；客户端为其上层Warcraft III Frozen Throne 1.27.0.52240。根已记录`tmp/foundation-20261022/input-before.json`和`v2-protection-before.json`；不加载其他地图，SaveAs只写V3 bin新路径。

## 模块、owner与完成边界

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

## 顺序与交付门

1. 根审定并保存F0；冻结A/B/C接口、固定依赖和文件边界后，分别授权完整模块。
2. A/B实现各自常驻编辑/renderer全路径和合同源码；C导入低层、搭新宿主与静态资源桥接，不能先以空窗口宣称主链完成。
3. C整合实际GUI、观察、保存和版本/构建入口；A/B/C各交源码READY、准确测试选择器、依赖与已知限制。此时仍不填测试通过。
4. 根串行运行直接相关CPU/race、必要真实GPU与构建；按失败派回owner窄修，保原日志，未变域不反复扩大测试。
5. 根用同候选EXE进行唯一Western代表编辑/新revision画面/单SaveAs独立审计/新进程首开；记录错误、范围和原图保护，不扩大旧全矩阵。
6. 只有相应门实际完成后更新协议事实/验收文档、保存独立中文检查点和同SHA产物；不预填首期完成或长期1:1已实现。

## 改动→验证映射（实际范围与来源见末节及验收记录）

| 改动或直接依赖 | 最小相关验证与实证 | 不证明什么 |
|---|---|---|
| A常驻页/slot/历史/序列化 | 高度与暖资产摆放、身份/generation、空间桶、UndoRedo/分支/失败原子性、只读视图/旧lease、原W3E/DOO独立期望；相关CPU/race | 不冒所有KKWE工具或V2全编辑矩阵 |
| B局部GPU资源与固定Stand | 初建/局部patch/尾增删、容量/取消/错误、旧flight/资源退休、真实completion/present；必要实际Vulkan读取/绘制与代表PNG | 不冒完整原生灯雾/动态动画/粒子或普通FPS净益 |
| C导入及Open/SaveAs | 固定runtime身份/实际加载、原包只读、已知授权成员写集/未知成员保留/前缀、对话框取消与失败、保存快照与后续编辑隔离 | 不重复无关loader攻击/完整FWsuite，不覆盖原图 |
| C宿主/异步/观察 | 后台加载阶段/错误/过期结果丢弃，GUI相机/选工具/UndoRedo，观察与GUI同一命令链、revision/帧匹配，失败旧图不标新代 | HTTP成功或占位画面不等于新模型呈现 |
| 实际Western闭环 | 普通地表/固定模型实际窗口；代表局部升降和暖资产摆放/UndoRedo；对应新帧与关键PNG；单SaveAs独立成员审计＋新PID重开；正常退出、保护旧文件 | 不测普通FPS/ABBA、多图/多开、旧整仓或完整FWsuite |
| 热编辑耗时 | 请求入队/作者提交/Apply/completion/present分列，PNG在外；几何dirty数量、资源新建/复用可诊断 | 不把inclusive CPU/GPU相加或虚构KKWE等速阈值 |

## 已执行事实与修复来源

F0 ebcb923、独立依赖c13cb6c、底层导入910a68b、A作者89b53fc、B renderer03835b7、朝向修复9a416ce、观察855297d、C集成c0158fc及构建入口均已保存。首轮来源`0a6746e2c2d9e1b4472b8695af842388cae83f5b`，FW初始b1b31c8；[CPU](../tmp/verification/foundation-cpu-r0/summary.json)/[race](../tmp/verification/foundation-race-r0/summary.json)各41主6子通过、1个GPU条件skip、7包通过，源码前后保持。后续按直接影响定向重验，不把这些不同来源结果写成最终HEAD全套重跑。

| 发现与独立检查点 | 已执行结果 | 证据 |
|---|---|---|
| GPU r0：普通设备创建的cgo嵌套Go指针未pin，尚未绘制；FW窄修7f68f14，主仓35e5a98 | FW mock CPU/race各3主19子通过；默认cgo检查保留，不强求descriptor扩展 | [原失败](../tmp/verification/foundation-gpu-r0/summary.json)、[FW CPU](../tmp/verification/framework-pinning-cpu-r0/summary.json)、[FW race](../tmp/verification/framework-pinning-race-r0/summary.json) |
| GPU r1：设备/交换链已成功，Count4采样表仍要求descriptor indexing；改4个Count1普通绑定，来源d7931ba | render相关CPU/race各12主2子通过、1个GPU条件skip；GPU r2真实1主通过、0 skip | [r1失败](../tmp/verification/foundation-gpu-r1/summary.json)、[CPU](../tmp/verification/render-samplers-cpu-r0/summary.json)、[race](../tmp/verification/render-samplers-race-r0/summary.json)、[GPU r2](../tmp/verification/foundation-gpu-r2/summary.json) |
| GUI r0：地图覆盖BLP的重复1×1尾级被误拒；导入修复9ea0ebd | 连续有效mip保留，额外尾级须完整验证后截为合法GPU链；相关CPU/race各3主7子通过 | [成员证据](../tmp/foundation-20261022/blp-audit/city-round-tiles-header-r0.json)、[CPU](../tmp/verification/blp-tail-cpu-r0/summary.json)、[race](../tmp/verification/blp-tail-race-r0/summary.json) |
| GUI r1：完整17项地面表被错误限制为≤16；render修复6049b14 | 保全17项，v11点仍按低4位取索引，未发明扩展位语义；terrain相关CPU/race各4主6子通过 | [W3E原始证据](../tmp/foundation-20261022/terrain-audit/w3e-header-points-r0.json)、[CPU](../tmp/verification/terrain-palette-cpu-r0/summary.json)、[race](../tmp/verification/terrain-palette-race-r0/summary.json) |
| GUI r2：原生Open/地表模型/局部编辑通过，但底部状态被覆盖、选择器未泵消息，历史非致命帧错被误报当前失败；宿主修复354ec1b | 标题承载必要状态、owner线程有界泵picker及输入屏障、按当前完整成功票据分类历史帧错；相关CPU/race各5主13子通过 | [r2实证](../tmp/foundation-20261022/gui-r2/summary.json)、[CPU](../tmp/verification/native-ui-cpu-r0/summary.json)、[race](../tmp/verification/native-ui-race-r0/summary.json) |

所有失败原件保留。FW最终固定`7f68f14cca44633ca5b85c2193262bd2bedddab8`，libs仍为`14ec049b64064ce7a2abd4679acbd2b5b00ba3ae`，不修改V2。shader编译/spirv-val、mock合同、实际Vulkan、真实窗口和存盘证据分别记账。

## 当前候选与剩余门

来源`354ec1b908ca81b6fd195e3617769ba121075129`的production-r3已构建，CLI/PE 0.1.0，EXE 14,873,088字节，SHA256 `d3b61f739eacd8facca97990cb49a0825d7cdf133ca48e0ff54fd4cb515cd1bc`；主包、runtime、host资产及产品输入前后保持，见[构建回执](../tmp/build/foundation-production-r3/build-result.json)。未改renderer直接沿用相应来源的实际GPU结果，不重复无关矩阵。

r2的暖摆放和局部高度已取得匹配新帧，净撤销后代表PNG与基线同SHA；这不是r3选择器可用性的证明，也不是普通FPS结论。剩余仅根正在执行的r3真实选择器/标题状态/GUI工具、单SaveAs独立成员及512B前缀审计、新PID首开和最终保护。取得实际结果后更新[0.1.0验收记录](ACCEPTANCE-0.1.0.md)，再保存维护检查点，不将待验项预填通过。
