# R13／0.14.0：完整岸浪及其所需PRE2消费者施工计划

2026-10-25。**本阶段0.14.0真实岸浪、必要通用PRE2及水域高度闭环已验收通过**，见[验收报告](ACCEPTANCE-0.14.0.md)及[根最终汇总](../tmp/r13-20261025/root-coordination/final-acceptance-r0/rollup.json)。完整War3/KKWE目标仍未完成；下一完整阶段继续深浅水作者与普通cliff水尾产品接线。

根已审定[运行API合同](../tmp/r13-20261025/c-native-facts/runtime-api-contract-r0.md)并保存[整批授权](../tmp/r13-20261025/root-coordination/implementation-authorization-r0.json)。计划、实现、修复和实际验收最终按阶段一起中文提交，不独立提交计划，不预填未来SHA。0.13验收、R12计划与全部R12证据保持。

实际接口与V3裁决见[实施收口r1](../tmp/r13-20261025/c-native-facts/runtime-api-contract-r1-implementation.md)。[有效逐名覆盖r2](../tmp/r13-20261025/root-coordination/cpu-race-effective-coverage-r2.json)为CPU/race每模式96唯一主、0 skip：前驱79加历史修复23主中的新增17／替换6；23主各54子全过，未在最后源码整套重跑96主。[唯一GPU](../tmp/verification/r13-pre2-gpu-r0/summary.json)一主实际执行通过，保其[事前冻结r1输入](../tmp/r13-20261025/root-coordination/gpu-input-freeze-r1.json)来源，不冒新fixture-r2已重跑。

[r2产品](../tmp/r13-20261025/root-coordination/production-r2/build-result.json)19168768B、SHA256 `7154a86b529fbd1e5ff98d0e5ca5ec041236a9404f953c18557a3597c4de3a6d`，2046项编译选源及653产品文件指纹保持。最终以新fixture-r2／HTTP-r3完成main八阶段/5PNG、off2PNG、唯一Save独立审计及新PID冷开第6张主PNG。旧P02失败是135正确共尾归一化暴露夹具初高前提错误，原图/金值/失败保持；当前结果不沿用该错误预设。

## 1. 完整交付端点

真实Water.slk岸浪资源→同目标湿mask/模型与变体选择→实例/序列/随机→必要PRE2真实动画与模拟→原材质/24B排序/quad提交→现有合法地形HTTP编辑的局部派生→历史/暖恢复、实际新帧与保存冷开闭合。

普通MDX与shore共用真实PRE2消费者，不硬编码三份岸浪资源或只画主网格。岸浪是运行实例，不冒DOO作者实体；冷资源登记、逻辑实例创建、模拟推进、帧采样和GPU退休分别表达。

| 本阶段必须完整 | 本阶段不开放 |
|---|---|
| 岸浪及实际模型所需PRE2、通用共同运行/绘制路径、普通模型必要接线 | 深浅水新作者、水位/waterraw自由写入、新WaterID/Dee工具 |
| 既有height完整水/邻水约束及Enforce135两profile、真实HTTP生成/销毁shore、全部局部更新与暖恢复 | 用waves-off、内部Apply-only或静态替身规避真实效果 |
| 真实GPU、HTTP/MCP新帧、保存保护和新PID冷建 | PREM/RIBB/附件等其余完整FX、天气、单位/物品编辑、GUI地形编辑和完整游戏模拟 |

未在本阶段开放深浅水，并不撤销完整目标；第11节保后续原水作者路线和已闭事实。任何新发现的必需消费者先按真实依赖裁定，不能半接后写完成。

## 2. 原目标与已闭原生事实

目标PE为4378714B，SHA256 `78b857d6962bb50e8ee7262cf13eef6c455c2cd4026b2adbdb68012f7be1789a`。原文件与项目外资料只读；静态字节、产品合同、真实GPU和原机整帧对照分别记账。

| 已闭事实 | 实施约束 |
|---|---|
| `5EF710`普通水chunk尾实际调`5F0EC0` | shore是真实水消费者，不是WPM六贡献或PathModel诊断叠加 |
| 总门`CT+964h && (968h || 96Ch)` | 同层/异层cell分别核滚岸/崖岸门，不无条件全建，也不固定全关 |
| 四角湿mask及原表 | `5EF2D0`按WavesDepth取湿值，权重2/1/8/4；0/6/9/15不建，其余原表选模型族和旋转 |
| 真模型建更退 | 实际加载/stand选择；`5F13E0`更新动画和水phaseZ+0.1，`5F1530`进入真实提交 |
| PRE2身份 | `45EA30→4602B0→4685F0→468340`读模型+E8/+EC，`46C700`原类型名明确ParticleEmitter2 |
| 共同排序/绘制 | `46DBC0`读同+E8/+EC并纳common24B kind2，经`46EB80→70B2E0`真实quad绘制 |
| PRE2随机分域 | `7098E0`构造从共享MSVCRT.rand取两词初始化实例局部流；`709400`spawn调该局部流，不能全用作者流或自造固定seed |
| step与第三随机域 | `706330→70AEB0→70AF70`的dt截[0,0.5]，step(0)非恒等；空池概率回收另吃共享8B表流，不混CRT或实例流 |

B原件见[shore与共同消费者审计](../tmp/r13-20261025/b-native-facts/shore-consumer-audit-r0.md)、[shore原体](../tmp/r13-20261025/b-native-facts/pass-r0/005f0ec0.asm)、[总门](../tmp/r13-20261025/b-native-facts/pass-r1/005f15e0.asm)、[PRE2构造链](../tmp/r13-20261025/b-native-facts/pass-r14/00468340.asm)及其后续同SHA模拟/绘制补证。A的[PRE2构造随机](../tmp/r13-20261025/a-native-facts/pre2-pass-r2/007098e0.asm)和[完整step](../tmp/r13-20261025/a-native-facts/pre2-pass-r7/0070af70.asm)继续闭全部依赖和状态。

原函数名、单个PRE2 chunk或Game oracle不足以证明完整KKWE模拟。本阶段所需发射、积分、衰老、动画、quad、材质、排序和生命周期已按A/B同SHA证据落源码、独立参考及直接分层验收；产品通过仍不冒原机整帧等效。

## 3. 水表、全局与三族模型资源

C的[资源/宿主只读审计](../tmp/r13-20261025/c-native-facts/water-integration-audit-r0.md)、[getter/schema补证](../tmp/r13-20261025/c-native-facts/pass-r0/evidence-r0.json)和[模型族路径getter](../tmp/r13-20261025/c-native-facts/pass-r1/evidence-r0.json)绑定同SHA原PE，未执行原指令。

| 资源字段 | 必须保持的真实合同 |
|---|---|
| 首Sha与类型槽 | W3E主tileset选Sha，整行不存在才LSha；保完整普通水字段/全部numTex槽、mip、采样profile、来源与预算 |
| 原Sha全局重查 | 首类型回退后仍重查原Sha，成功才写CT+800的mm色、+1844 shoreInFog、+1848 impassable及+1840 WavesDepth；不泛化LSha回退 |
| W3I/总门 | CT ctor总门1/崖岸1/滚岸0；W3I bit11/12经52A720→5F1630/50覆盖子门，setter发0x40维护；全局水色另按bit16 |
| 模型族0 | schema22 shoreSFile、23 shoreSVar，共用21 shoreDir |
| 模型族1 | schema24 shoreOCFile、25 shoreOCVar |
| 模型族2 | schema26 shoreICFile、27 shoreICVar |
| 原请求路径 | `dir\stem\stem{variation}.mdl`，源格式`%s\%s\%s%1d%s`及`.mdl`；resolver再记实际MDX/MDL来源，不能少中间stem目录 |
| 变体与坏值 | 508250读取原count无clamp；508180 count0返回，variation=-1才取随机。原族固定2×260B容量，超容量/坏值须明确安全策略，不借Game clamp冒KKWE行为 |

地图同名资源优先、坏读与缺失分开；构造NULL、已选后置解码失败、空/稀疏/非法单元保实际阶段和来源。所有声明的有效变体、模型、必要纹理/replaceable、序列和FX必须完整准备；不能只准备当前帧可见部分。

历史Water.slk原样本只有18个tileset Sha行，不表示同时18类型；三岸浪族也不是只许三份硬编码模型。原Sha缺行后三全局有效初态、通用schema坏值的未闭行为保未闭，不暗补零或LSha。

## 4. 资源预冷与实例创建分域

全干图也须具备本阶段后续合法操作所需的完整潜在水/shore资源准备。资源解析/验证可后台并行，逻辑实例构造必须按原事件顺序串行；冷预解析不能提前消费PRE2构造的共享CRT两词。

原冷Open读完整点后ensure1，无flag不创建；已有类型的ensure0立即返回，热全干不重置phase。本阶段已把资源预冷与真实运行类型分开，合法干图不会因未消费潜在水/shore错误失效，也不提前消费构造随机或推进不存在的phase。

类型/模型/纹理/发射器定义冷后不可变；每实例稳定generation、原序列/时钟、局部RNG和完整粒子状态有唯一owner。纯解析不执行构造。原prototype和clone每个PRE2槽都真实构造、各消费共享CRT两词；clone只复制定义，不复制prototype局部流，物理池复用不省真实构造。

恢复同一逻辑实例不重构造，须保局部状态；GPU重上传/重试不能冒新原生构造。进程仅一个A opaque系统保全部Doc及Held/Active/Retired原目录；C只有一个逻辑FIFO，B无第二可写系统。

同Doc恢复保已准备来源目录与会话已有类型/实例暖态，不从最终WaterFlag或最终实例集合冷建。新PID按保存作者和冷规则重新建，冷phase不冒旧进程暖phase。

定义、纹理、运行体、候选、checkpoint、导出和旧flight/lease同时保留的实际峰值都要预扣；资源不足完整拒绝或保持旧已接纳状态，不截发射器、变体、粒子或尾链来伪造正确。

## 5. 通用PRE2消费者和当前必要接线

| 层 | 现状与必须完成的接线 |
|---|---|
| A定义/纯核 | 解码/编译完整所需PRE2与动画节点/序列，明确原FP/随机/更新顺序；定义冷只读、实例状态自有 |
| C资源 | 独立PRE2Definition已接纯效果与混合模型；Classic可nil，逐emitter纹理保源TEXS/ownID/实际绑定，保其它未支持依赖准确拒绝 |
| 纹理/材质 | 按PRE2实际纹理/replaceable/原采样与材质完整准备，不盲用普通主网格采样；来源/格式/mip/profile入身份 |
| B运行/渲染 | 通用实例/粒子运行体、单次采样的不可变DrawBatch/摘要、实际head/tail/quad、原材质/深度/alpha和common24B kind2排序 |
| 普通模型 | 使用同一真实PRE2消费者与实例时钟/寿命，不写只服务shore的特殊替身；其它FX依赖继续独立、如实授信 |
| shoreline | native cell湿mask/原表/变体/stand挂真实模型实例，原20B逻辑记录和稳定身份不冒DOO作者Handle |

PREM/RIBB/附件、局部灯、事件/声音等未支持域不能因PRE2接通而全部标已支持；同样不能保留“所有带PRE2都不可编辑”的旧总门。能力按实际完整消费者和资源授信。

普通MDX与岸浪的定义可共用，实例随机/时钟和粒子正文不可错误共享。实例克隆、创建顺序、节点父变换/可见性、序列边界和粒子寿命按同KKWE原链核定，不把Game公式直接贴入。

## 6. 时钟、RNG与一次帧发布

宿主进程单一FIFO已接作者与FX CPU事件；GPU与资源I/O不入随机事务。模型倍速/seek、水phase与原整数MS控制器分域，PublishDelta只经A helper，不能从renderer/capture或已乘倍率时间制造。

- 每逻辑事件只接纳一次，保全部原GlobalStep/Publish内部调用；暂停、挂起、恢复和重试保时基，不能把“只一次事件”误解成每事件只一次积分核。
- 暂停须跳过Step，不能以step(0)冒冻结；burst、flag复位和空池回收等零dt分支仍可能变化。
- PRE2构造的共享CRT初始化与每实例后续局部流分开；prototype/clone真实构造各取两词，clone不复制prototype局部流。
- alive=0的概率释放池另用原共享8B表流8570AC/B0，进程一次以seed0初始化；三随机域不能互换、按Doc重置或用系统rand替代。
- 原stand候选权重/变体选择及作者随机分域逐项记账；不能把所有消费合并成每粒子作者Process，也不能每Doc私有seed。
- 原序严格为GlobalStep旧参数→dirty/shore建退→water/shorepose→对象pose→只读Snapshot；Publish原70AEE0可立即Step并迁Held→Active，下次Global按40跳一次，不把Publish当纯赋值。全部真实调用完成后一次发布现SimulationRevision/SampleSerial及两相内部身份。
- GPU上传/旧packet提交/capture重试不重跑构造或再推进模拟，仍被旧flight/lease持有的正文不可原地改写。

具体Go签名已按A r1、B桥和C运行合同冻结：独立PRE2Definition、ModelReferences、原PublishDelta helper、Snapshot的Revision/TerrainOrder和实际packet PRE2SampleHash。本阶段没有新公众粒子编辑API。PublishDelta经原controller整数MS差/first/pause和0.001f得出，不乘动画倍率，不由renderer或capture制造。

shore XY先保原packed量化后+64，warm pose按原nearest/low18重采水高；World沿真实平移/四元数Z旋转/单位scale helper，不用C双精Sin/Cos+m22=1替代。Stand由原rarity归权和共享Range选择，prototype/clone先构造，随后ready回调选择Stand。

## 7. 岸浪局部更新与合法作者接线

根已将动态HTTP闭包的必要作者补足纳入0.14：完整接既有height的`5A6020`水/邻水约束与Enforce135开/关受信profile，连同全部water/shore消费者及严格policy，才允许现高度工具实际改变wet mask、生成/销毁岸浪。不能只删WaterFlag拒绝门，或只做内部Apply/冷图/开关。

| 有限profile接口语义（A/C已协调） | 约束 |
|---|---|
| Open的`EditorProfileID` | 只登记`kkwe-water-limits-on`与`kkwe-water-limits-off`，省略为on；非Open携字段拒绝，REST/MCP声明与准入一致 |
| 默认与来源 | on明确标V3采用原fallback1，不表示读取原机设置；不读config.json/外部registry，不新增GUI |
| 内部作者输入 | C持ProfileID/来源并绑定同次ReadOpenRules/Prepare与RulesID；A只消费内部受信EnforceWaterLimits bool和既有k，Brush不接bool或任意rules |
| 可观察与恢复 | State只读公开选定ID/值/来源，同Doc恢复保profile不变，新Open显式重选；最终类型签名由所属owner交根冻结 |

A已核`5A6020`仅判overlay WaterFlag：当前有flag下限-64；当前无flag且3×3首flag存在，下限-k/2。它不消费helper输出的waterZ，无需新增HeightOffset、DeepLevelPathing、Created或phase规则；精确k、FP/取整、顺序和所有共享height调用由A原核保持。

本版尚未接普通cliff水尾`5F0990`，普通cliff近水仍拒绝；该尾及相关算法已有[后续同PE静态补证](../tmp/r14-20261025/a-native-facts/water-repair-facts-r0.md)，不计本版产品能力。本版不开放深浅三段新工具、waterword/WaterFlag直写或其它未接作者位；已有合法层级/坡道按真实影响消费全部新派生。

按真实cell/相邻点/原chunk访问重算门、湿mask、族/旋转、变体、模型及实例重建/更新/退出。原波高和phaseZ、receiver/pathing/贴地等实际依赖一并进入同体Plan/Scope与预算，不只转一个DirtyShoreline位。

作者政策已按实时View的H7读取前后真正所需族，坏必需资源在提交前拒绝。raw `edit.Height`仍在原干陆/完整halo域；宿主只在真正新Apply政策期标记，Document的memo/CAS/Noop优先，Brush五工具及Undo/Redo不包此raw标记。

Scheduled冷未建块不构造；维护沿同体SchedulePatch.Actions原序Build/Height/Water逐次真实重建，Destroy退休，不按Dirty摘要省随机。shore pose按resident域，真实Draw再需cache；非resident Active仍归进程系统推进。作者已提交后的GPU失败保作者、已消费随机与逻辑运行态，旧图不标新revision。

局部shore COW、旧实例/粒子快照与GPU资源按真实flight退休，不能编辑一次整Scene重建、全图重解包或清空尾链逃避成本。

## 8. 历史、恢复和保存

Undo/Redo恢复作者和真实派生；shore重建、序列、随机和PRE2寿命依实际原生命周期。动态历史应核拓扑/合法phase/采样与新票据，不要求无条件回到过去PNG字节。

scheduled历史的`Kind=Topology`表示维护计划，不证明原笔画是cliff。Document在接纳作者入栈时封存`HistorySource`：HeightMaterial/Topology/Ramp/RawHeight/Unknown；仅可信高度/材质来源且完整7B没有水/保留/层级/cliff/ramp伪变的历史可走已准备的水高度消费者。其余来源不获此例外，原raw入口和尚未接入产品的cliff水尾资格门保持；历史只回放已存net，不重跑高度约束或作者随机。本次真实冷水/三族PRE2资源及Document单笔Undo/Redo回归已纳入根23主直接验证，真实HTTP P01亦已闭合。

同Doc换owner/Scene时保定义/来源、water phase、shore实例和完整PRE2暖状态、局部RNG、创建generation、检查点与完整有序尾。缺少任一状态不得用冷重建冒暖恢复；失败不借恢复丢delta或重seed。

新PID冷开保完整作者/资源/实例拓扑与真实新帧；冷相位与暖相位分开说明。新帧仍核Doc/revision/Scene/Token/View/ViewEpoch、相机/环境/SimulationRevision/SampleSerial及真实completion＋present。

岸浪/PRE2仅运行态不新增DOO/W3I/SHD写集；已有合法作者保存沿完整7B W3E和真实PathingTouched后的整selector3 WPM。SaveReceipt逻辑写集、独立字节改变、非写成员/512B前缀和冷开图分别留证，不能相互替代。

## 9. 固定owner与实施范围

固定A/B/C均GPT-6.1 Sol/max，复用且不派生。根只协调、源审、集中验收和串行Git，不代写产品或维护文件；跨界类型归所属owner。

| owner | 已实施范围，精确路径与SHA以静态READY为准 |
|---|---|
| A `/root/v3_native_sol` | `internal/war3/mdx/**`及必要shore/PRE2纯核/定义/随机；`internal/editdoc/**`同体Plan、资格/预算/历史与直接派生；`internal/observe/**`仅真实需要的观察/合同 |
| B `/root/v3_render_sol` | `internal/render/**`通用PRE2、common24B排序/材质、shore局部COW/旧flight/暖恢复、必要shader与GPU合同；PE/build/verify版本接线 |
| C `/root/v3_integration_sol` | `internal/sceneimport/**`水/shore/普通模型与PRE2资源/来源/能力；`internal/app/**`唯一时基/队列/Plan桥/暖恢复/版本；实际HTTP助手与当期文档 |

长期目录所有权不能扩大本批授权。实际生产/合同白名单与新旧直接影响由owner报根审定，最终测试逐名随完整实现收口，不为形式枚举阻塞进展。

新必要生产调用影响已定位：A的`internal/editdoc/types.go`/`brush_height.go`等共享高度核补受信135分支；`internal/observe/routes.go`/`mcp.go`接严格Open枚举。C的`sceneimport/resources.go`/`import.go`统一profile/RulesID、`terrain_policy.go`/`capabilities.go`及必要topology政策核完整水/岸线资格；`water_resources.go`/`classic_resources.go`接资源/真实PRE2能力；app的`types.go`/`controller.go`及clock/recovery接Open、观察和暖态。原水/shore Plan和render类型由A/B必要路径共同收口，不新增不必要的水深数值规则。

## 10. 实施与集中直接验收

1. A/B/C已按审定接口完成本阶段生产、直接合同、资源和宿主接线，分别静态READY；后续修复只依据集中诊断，不继续无限前置广审。
2. 根以实际源身份冻结完整输入，集中验证。静态READY、构建成功、CPU合同、真实GPU与HTTP图像各自记账，不预填通过。
3. C已完成32份Go格式/语法与2份Node助手语法核；无类型/编译、功能或产品执行。最终直接测试名单由根从实际影响小集冻结，不跑全量。
4. 根集中直接CPU/race、必要真实GPU、HTTP/MCP新帧/历史/恢复、唯一保存独立审计和同EXE新PID；失败集中收集、完整修复后直接复验。
5. 按最后真实来源合并已过证据，区分编译阻断/未执行/执行失败；生产输入未变不为测试/文档SHA机械重建或全重跑。
6. 计划/实现/修复/验收一起中文提交，准确记录未完成事项；根核暂存白名单，不push/tag、不改写历史或封存。

直接CPU/race覆盖下列真实合同；实际96唯一主及历史修复23主的逐名来源以[有效覆盖](../tmp/r13-20261025/root-coordination/cpu-race-effective-coverage-r2.json)为准：

- Sha/原全局重查/W3I门、三族/全有效变体/原路径、全部纹理与采样、坏读/坏值/缺资源/超容量/预算、干图预冷及恢复来源。
- 全湿mask/同异层门/原表/遍历顺序、变体和stand随机、实例建更退、跨chunk、原水phaseZ和普通MDX共同消费者。
- 必要PRE2解析/动画/局部RNG/spawn/积分/aging/head/tail/quad/材质/原24B排序、暂停/重试/序列/销毁/clone与暖快照。
- 五种既有height共享5A6020水/邻水约束、Enforce on/off、Open登记profile/RulesID/恢复身份；其它合法作者实际闭包、同体净证/Scope/Coverage、Noop/重放/CAS/历史、背压/资源失败、旧packet/lease/fence和完整tail恢复。
- 完整7B/WPM、未知/非写成员/前缀、实际Receipt写集及新PID冷建；独立expected不得调用产品核或读got回填。

唯一GPU按事前冻结r1输入实际通过5copy＋1nocapture/9控制点，覆盖generic PRE2与实际shore资源、材质/quad/采样、旧packet和暖GPU恢复。HTTP另以新r2图验证实际作者生灭/历史/暖恢复，资源计数或静态替身不代替这两层结果。

HTTP/MCP已用既有height实际改变wet mask并生成/销毁shore；两profile、开启shore分支、完整作者/pathing/拓扑、重放/CAS、Undo/Redo/恢复、唯一Save独立审计与同EXE新PID冷开通过。主/冷开6PNG及off2PNG匹配真实票据，根实看6个不同场景；固定数学、实际随机与动态图像仍分层。

不恢复GUI地形编辑，不跑全仓/完整FW suite、无关大矩阵或普通FPS/配对性能。三槽配置不冒三份物理同时在途，产品Vulkan与原静态字节不冒零售原生逐帧1:1。

## 11. 后续紧接的深浅水作者路线

A的[原作者审计](../tmp/r13-20261025/a-native-facts/water-author-audit-r0.md)已闭CliffID lookup、5深/6浅、目标layer/ground低14/水raw三sample、完整三段顺序、共享随机/历史与ensure/reset。后续应沿原cliff组、同一HTTP/MCP手势完整接入，不公开自由WaterID/Dee。

原WorldEdit选项135=`Enforce Water Limits`、fallback1，5A6020高度与5F0990水修复均消费。0.14已完整接高度分支和受信profile；后续[水尾原证](../tmp/r14-20261025/a-native-facts/water-repair-facts-r0.md)已静态闭核心，仍须把水修复、逐点minLayer、完整三段及其直接消费者接入产品，不能因原证或高度分支已验而跳过实施。

本前置完成后继续全部水尾、真实受信设置、作者/随机/预算/历史、全部直接消费者与水保存冷开全链，不把0.14岸浪/PRE2前置冒完整深浅水作者通过。

## 12. 版本、产物与未闭状态

目标0.14.0的app常量/PE/build/verify已同步源码，产品通过以根集中结果为准。新脚本/补证/日志仅`tmp/r13-20261025/`，EXE/冻结输入/PNG/SaveAs仅全新`bin/0.14.0/`候选，不新增或修改项目外文件。

本阶段membership/三随机域、真实相位、PublishDelta、资源资格/预算及跨owner接口已完成实施和直接验收。深浅水与普通cliff水尾产品接线、完整场景及原机对照按后续范围继续；Game输入仍不自动成为KKWE金值。

缓存RuntimeSourceKey采用明确V3实际源归一并排texture override，最后Doc资源owner释放prototype，Retired继续强持并计冷账至引用归零。原request去扩展键与全局关闭已闭，Doc卸载精确门仍未闭；[原缓存补证](../tmp/r13-20261025/a-native-facts/cache-cleanup-r0/facts-r0.md)不等于当前V3缓存策略原生1:1。

固定VIEW法线经当前相机正交转置到Unit light域是本版V3光照桥；原Gx传输尚未完整闭证，产品GPU/图像通过不冒原D3D逐像素等效。

FX运行峰值128MiB含A旧/候选/临时池/本次snapshot；C元数据64MiB、已发布新旧snapshot合计64MiB，运行域峰值≤256MiB。实际FX/shore及退休强持冷源另限256MiB，物理副本不按相同hash免计；无关Classic和未消费潜在岸浪沿原Prepared冷账。合法零段NaN保sample/quad/hash，shader裁非有限primitive是V3安全裁决，未原D3D逐像素实测。

现行[fixture工具r2](../tmp/r13-20261025/c-acceptance-fixture-r2/README.md)独立生成/原图审计已过并事前冻结，全部水字仍是实际RawWater，未标水ground初高0，完整7B/WPM/shore事前重算。[HTTP-r3](../tmp/r13-20261025/c-http-acceptance-r3/README.md)已完成严格Noop采样、完整正文及票据、唯一Save、独立保存审计和冷开。保存逻辑写集与字节改变均为W3E/WPM，原512B前缀和其它成员保持。六个HTTP临时PID均受控Stop，未算正常GUI关闭或宿主析构验收；完整身份和失败来源见[0.14报告](ACCEPTANCE-0.14.0.md)。

本计划是当前唯一R13主计划；此前未提交水作者草稿留本项目tmp诊断。0.13与历史报告/原计划/失败证据保原件，后续只按真实实施和验收回填本阶段，不提前宣称完整War3/KKWE目标完成。
