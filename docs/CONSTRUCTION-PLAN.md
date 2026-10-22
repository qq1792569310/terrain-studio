# V3首期施工计划（2026-10-22）

状态：**首轮0a6746e的CPU/race通过；FW设备创建pinning已保存7f68f14，主仓集成35e5a98。真实GPU第二轮已创建设备/交换链，但固定采样表要求descriptor indexing而失败，进入普通纹理绑定窄修；尚未完成绘制/GUI/保存闭环**。用户已授权在独立目录开展V3，不再沿用研究审查时“尚未授权实施”的历史状态。首版0.1.0，分支由根建立为`codex/v3-foundation`。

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

## 改动→验证映射（CPU/race首轮已执行，其余按下述事实登记）

| 改动或直接依赖 | 最小相关验证与实证 | 不证明什么 |
|---|---|---|
| A常驻页/slot/历史/序列化 | 高度与暖资产摆放、身份/generation、空间桶、UndoRedo/分支/失败原子性、只读视图/旧lease、原W3E/DOO独立期望；相关CPU/race | 不冒所有KKWE工具或V2全编辑矩阵 |
| B局部GPU资源与固定Stand | 初建/局部patch/尾增删、容量/取消/错误、旧flight/资源退休、真实completion/present；必要实际Vulkan读取/绘制与代表PNG | 不冒完整原生灯雾/动态动画/粒子或普通FPS净益 |
| C导入及Open/SaveAs | 固定runtime身份/实际加载、原包只读、已知授权成员写集/未知成员保留/前缀、对话框取消与失败、保存快照与后续编辑隔离 | 不重复无关loader攻击/完整FWsuite，不覆盖原图 |
| C宿主/异步/观察 | 后台加载阶段/错误/过期结果丢弃，GUI相机/选工具/UndoRedo，观察与GUI同一命令链、revision/帧匹配，失败旧图不标新代 | HTTP成功或占位画面不等于新模型呈现 |
| 实际Western闭环 | 普通地表/固定模型实际窗口；代表局部升降和暖资产摆放/UndoRedo；对应新帧与关键PNG；单SaveAs独立成员审计＋新PID重开；正常退出、保护旧文件 | 不测普通FPS/ABBA、多图/多开、旧整仓或完整FWsuite |
| 热编辑耗时 | 请求入队/作者提交/Apply/completion/present分列，PNG在外；几何dirty数量、资源新建/复用可诊断 | 不把inclusive CPU/GPU相加或虚构KKWE等速阈值 |

## 当前事实与未完成项

F0 ebcb923、独立依赖c13cb6c、底层导入910a68b、A作者89b53fc、B renderer03835b7、朝向修复9a416ce、观察855297d、C集成c0158fc及构建入口均已保存，集中来源为0a6746e2c2d9e1b4472b8695af842388cae83f5b；FW b1b31c8a5691695a83c7207e03cb58f8a52c4b13、libs14ec不变。B四shader此前编译/spirv-val通过。根执行foundation-cpu-r0、foundation-race-r0，各41主/6子通过、1个GPU条件skip、7包通过，前后源码保持；这不是FW全集或GUI验证。

foundation-gpu-r0为1主失败、0 skip，`actualGPUExecuted=false`：普通设备创建触发cgo嵌套Go指针未pin检查，尚未进入renderer绘制。原日志与[GPU回执](../tmp/verification/foundation-gpu-r0/summary.json)保留；[CPU](../tmp/verification/foundation-cpu-r0/summary.json)、[race](../tmp/verification/foundation-race-r0/summary.json)分域记录，不把条件skip冒实际GPU通过。产品构建、真实Western窗口/编辑新帧、SaveAs审计与重开仍待根对应验收。

## F6设备创建修复与普通纹理绑定窄修

B在V3独立FW分支`codex/v3-device-create-pinning`新增设备创建pin helper及直接合同，替换两处普通创建调用，已独立保存`7f68f14cca44633ca5b85c2193262bd2bedddab8`；主仓gitlink及构建守卫保存`35e5a98c21f6892302075320019cf9f19e46b8c3`。调用期完整固定queues、priority、features、Go名字表及已知单层PNext，保默认cgo检查。framework-pinning-cpu-r0/race-r0各3主19子通过、0 skip、source保持；这是mock合同，不冒实际Cgo/Vulkan调用证明。

foundation-gpu-r1绑定35e5a98/FW7f68f14，真实设备及交换链创建已通过；随后B pipeline初始化报“固定完整采样表所需已启用descriptor indexing”，1主失败、0 skip，仍未完成绘制。r0未pin失败和[r1回执](../tmp/verification/foundation-gpu-r1/summary.json)均保留，不将设备创建成功扩大为GPU门通过。

下一窄修已授权、尚未通过：B仅改V3 `internal/render/**`，把4张固定地面纹理从Count4 table改为4个Count1普通绑定，同步两份fragment shader、配套SPV和必要layout合同。保持默认cgo检查，不强求可选descriptor indexing，不再改FW。完整READY后根集中render直接相关CPU/race与真实GPU重验，不扩大FW全集/普通FPS；真实GUI和保存仍是后续独立门。
