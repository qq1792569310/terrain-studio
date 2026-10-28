# R34 原生渲染精确资料需求

本页整理影响下一完整渲染模块审定的最小缺项，是说明性资料需求，不是产品施工计划，也不授予新 API、工具、预算、测试矩阵或版本。唯一当前状态见[施工计划](CONSTRUCTION-PLAN.md#当前状态)。版本保持 0.17.13；[R33 计划](R33-NATIVE-STAND-PLAN.md)、[限定验收报告](ACCEPTANCE-0.17.13.md)、原始失败和 gold 均按形成时范围冻结。

裁定依据为[根只读审计裁定](../tmp/r34-native-audit-20261028/root/audit-decision-r0.json)及[说明性维护授予](../tmp/r34-native-audit-20261028/root/evidence-maintenance-grant-r0.json)。分域审查分别见[A 原生采样与生命周期](../tmp/r34-native-audit-20261028/a/next-render-audit-r0.json)、[B 帧与可见性](../tmp/r34-native-audit-20261028/b/next-render-audit-r0.json)、[C 正式资源与宿主](../tmp/r34-native-audit-20261028/c/next-render-audit-r0.json)；本页消费三份已封原件，由根最终核对链接与保存范围。

## 主请求：Game GEOA-alpha／KMTA 完整标量采样链

### 已收到的正文与当前可达消费者

下列内容已经入账，不重复索取同一正文或整包原机数据。

| 已收内容 | 定位 | 已能确认的范围 |
|---|---|---|
| Game `0x6F77A940` | [geoa-alpha-track-sample.json](../../../war3dll/work15_model_format_engine/geoa_evidence/geoa-alpha-track-sample.json)第 24 行的 `structuredContent.code`；[n5-j-seqtime2.txt](../../../war3dll/work44_v3_war3_readiness/ida/n5-j-seqtime2.txt)第 92–121 行有重复完整体 | 多键路径把当前 SEQS 的 `End-Start` 传给 `77A720`，包括 global 轨道；数量 0／1 的 F 分支和返回 0 不写输出的分支已交。传入跨度本身已证，不能由此推出缺失 helper 如何返回分母。 |
| Game `0x6F77A720` | [scalar-track-interpolation.json](../../../war3dll/work15_model_format_engine/geoa_evidence/scalar-track-interpolation.json)第 24 行 | 调 `78A1B0` 得分母；零分母强制 mode0；非零时先分别把 delta 和分母转为 float32 再相除；分派 mode0、linear、Hermite、Bezier。 |
| Game `0x6F77AA80` | [scalar-single-key.json](../../../war3dll/work15_model_format_engine/geoa_evidence/scalar-single-key.json)第 24 行 | 单键直接复制 float 值。 |
| Game `0x6F77B710`／`0x6F77C440` | [geoa-alpha-and-color.json](../../../war3dll/work15_model_format_engine/geoa_evidence/geoa-alpha-and-color.json)、[layer-alpha-track-pack.json](../../../war3dll/work15_model_format_engine/geoa_evidence/layer-alpha-track-pack.json)第 24 行；[原报告说明](../../../war3dll/work15_model_format_engine/geoa_evidence/README.md)第 18–22、35–48 行 | 两个 caller 只在采样返回写入成功时更新；GEOA 的 raw、clamp／opacity／bytepack 与 KMTA 的独立 bytepack 已交。返回 0 时不更新的 caller 正文不必重交，仍缺真实外层前值和写者上下文。 |
| 八个小函数的目录与开头 | [z12_feat_0x6f78.json](../../../war3dll/work9_war3exe/game_dll/z12_feat_0x6f78.json) | 只有地址、长度、调用目录及首 6 条指令，不能当作全部函数体。既有 `dump_funcs.json` 也是目录。 |
| 后级外观量化与整数 AlphaRef | [R31 合同](R31-NATIVE-APPEARANCE-PLAN.md)、[0.17.11 限定验收](ACCEPTANCE-0.17.11.md) | 已有 Game GEOA／KMTA 字节量化、独立合色和 AlphaRef4 消费；本请求不重做这些后级。 |

当前正式资源可达读侧，不是只有一个孤立的插值 helper：

- [classic_sample.go](../internal/war3/mdx/classic_sample.go)第 95–115、131–142 行分别把 GEOA 动态 alpha 和 KMTA 送入共同取样后独立量化；[classic_track.go](../internal/war3/mdx/classic_track.go)第 65–150 行目前用 GLBS 周期修正负分母，以 float64 商后落 float32，并将标量借用 vector 通路。节点 TRS、RGB、TXAN 也使用相关通路，不能按名称盲改全部调用域。
- [classic_publication.go](../internal/war3/mdx/classic_publication.go)第 20–28 行的混合 publication 替换已发布 global 时间槽，仍经过相同取样；[classic_sample_key.go](../internal/war3/mdx/classic_sample_key.go)第 120–167 行和 publication 第 47–95 行的等价／proof 也消费共同 pair。只改取样、不改读域证明，会使缓存复用与实际值脱节。
- [model_sample.go](../internal/render/model_sample.go)第 151–190 行是普通模型的真实 `PrepareSampleKey`、快照复用和 Sample 入口；[pre2_derived.go](../internal/render/pre2_derived.go)第 68–84 行是派生模型入口。[model_snapshot.go](../internal/render/model_snapshot.go)第 88–110 行实际依赖 publication proof；[model_material.go](../internal/render/model_material.go)第 62–75、123–142 行及 [model_pages.go](../internal/render/model_pages.go)第 209–227 行继续消费外观字节和队列。

现有单键、step／mode0 复制左值，以及已算得零分母时走 mode0 的能力要保留；不能把所有 global 轨道一概写成错误。

### 需补交的八个 Game 小函数

请提供与上述已交 Game.dll 1.27 同 PE 的完整反汇编／反编译文本，包括所有返回路径、间接／尾调用目标、引用 float32 常量的原始位型，以及参数装载、左右键／切线、返回值和存储顺序。目录长度合计 **541 字节**；这是八个函数的索引长度总和，不是现有完整正文的证明，也不是文本文件大小。

| 地址 | 目录长度／字节 | 缺失影响 |
|---|---:|---|
| `0x6F78A1B0` | 22 | 负差如何使用传入跨度、补数／标志、零值和全部返回路径；决定回绕见证是否成立。 |
| `0x6F789B90` | 38 | linear 包装的参数、左右键和值布局。 |
| `0x6F789510` | 44 | linear 叶完整 SSE 运算、转换和存储顺序。 |
| `0x6F789AB0` | 46 | Hermite 包装及 value／tangent 装载次序。 |
| `0x6F7891D0` | 147 | Hermite 系数和求值顺序。 |
| `0x6F789A00` | 46 | Bezier 包装及 value／tangent 装载次序。 |
| `0x6F788E90` | 147 | Bezier 系数和求值顺序。 |
| `0x6F7897F0` | 51 | 共同三次多项式的乘加、临时值舍入和存储顺序。 |
| 合计 | **541** | 八个函数。 |

标准 linear／Hermite／Bezier 数学公式不能替代实际 SSE 的舍入顺序。KKWE 的 `4B86B0` 也不能替代 Game 的 `78A1B0`。根与 A 已按具名地址检查现存交付，当前命中的正文引用和目录没有补齐这些 body；不继续无边界全仓检索。若完整体还直接依赖未交的短 helper 或常量，只需标出具体地址、作用与缺项，不扩大成整引擎资料包。

### 同一主请求还缺 Game 的 F 与 no-write 前值上下文

八个叶函数齐备仍不足以审定完整模块。`77A940` 的 F／no-write 分支和 `77B710`、`77C440` 的条件更新正文已经收到；需要补的是它们与**实际 Game 外层输入和写者**的闭合：

1. 到达 GEOA／KMTA 调用的 F 从哪个实例／上下文字段产生，谁初始化、置位、清位；这些动作与构造、选序、推进、取样、重复发布的先后关系是什么。请给具名函数、字段偏移及实际调用片段，不以 KKWE 同名控制器推定 Game。
2. `77A940` 返回 0 时，两个 caller 保留的前值位于哪个字段／缓存，属于模型原型、实例还是一次调用临时存储；其首次值、后续写者、同实例跨帧和不同实例之间的归属如何保证。
3. F 的有效域、空／单／多键、local／global、重选序与缓存复用如何组合；若存在不同 caller 域，分别列出，不把某个已证域扩成全部 Game 动画。

当前 [ClassicTime](../internal/war3/mdx/classic_definition_types.go)第 133–137 行不带 F，[ModelPublication](../internal/war3/mdx/model_publication.go)第 11–18 行保存已发布的 worlds／globals 等快照，不提供 Game 的 F 写者；[ribbon_pose.go](../internal/war3/mdx/ribbon_pose.go)第 109 行将 controller F 置 1 的来源属于既有 KKWE 控制器证据。它们不能证明 Game 到上述两个 caller 的 F 全流程，也不能据此把 no-write 改成每帧重新写 default。本项请求不要求重交 `77A940`／`77B710`／`77C440` 相同正文。

### 算术已证与资源／像素条件分开

对已给的整数表达式输入，独立算术已能复核以下差别；它只比较两种转换／除法顺序，不证明实际资源经过 `78A1B0` 后必得该分母：

| 项目 | 值／位型 |
|---|---|
| delta／denominator | `16777217`／`33554435` |
| 分别转 float32 | `16777216`／`33554436` |
| Game 已交表达式先转 float32 再相除 | `0.4999999403953552`，`3efffffe` |
| 当前 float64 商后落 float32 | `0.5`，`3f000000` |

另一方向是**尚未冻结为原生 expected 的条件性可见见证**：local SEQS 跨度 D=700、GLBS 周期 P=1000，global KGAO 键 `{0:0,700:0.5}`，查询 global=900，另有静态 KMTA=0.04。按当前源码 pair 的 P 修正静态计算，raw 约 1／6，GEOA byte42、layer byte10、combined alpha1，经过 AlphaRef4 会丢弃；这不是本轮实际产品执行。

**只有** Game `78A1B0` 完整体证明负差按传入 D 修正，且实际 F／调用上下文确认进入该多键写入路径，才能将该例的零分母、左值 0.5、GEOA127／combined alpha4 及黑／绿片元差异赋予原生真值。现不能用 KKWE helper 代填此条件，也没有原机配对像素、正式 gold 或本轮 GPU 通过。根早先未附条件的 alpha4 预测已在[裁定](../tmp/r34-native-audit-20261028/root/audit-decision-r0.json)中纠正，原审查记录不回写。

### 补证后才审定的完整模块门

完整模块须同时闭合 F／no-write、取键 pair、空／单／多键、local／global、回绕与零分母、mode0..3 运算序，以及后级外观消费。Sample、`PrepareSampleKey` 等价和 publication proof 必须表达同一读域，保留旧 packet／flight、同体缓存和实例身份；不能禁缓存或放宽身份来掩盖不一致，也不能只替换 period。

由已证 caller 和根的后续裁定确定 Game 域，不能靠材质域、SourceVersion、文件后缀或 RIBB 是否存在猜测。Legacy、PRE2／RIBB、DNC、节点、TXAN、RGB 的不同原调用域不随本请求一并改写。正式纯 GEOS 普通模型、Ready 岸浪派生模型、含 PRE2／RIBB 的同源混合 publication 三类可达消费者都要核资源到帧；完整一般 Game 控制器／GLBS producer 不能借本读侧修复宣布已证。

补文后的职责仍是 A 审定原生取样和读域证明，B 核真实快照／packet／AlphaRef 可见消费，C 核正式 loader、宿主时钟与共同 publication、作者事务、同 Doc 暖恢复、保存审计和新 PID 冷开。可复用 R31 GPU 与 R33 公开资源／维护／保存冷开入口，另行事前冻结独立 expected；当前不预建 API、工具、预算或用例分母。

## 第二请求：CDoodads 的冷构造与完整生命周期

已收 [work51 默认动画报告](../../../war3dll/work51_effect_creation_async/docs/01-追加-默认动画与常驻视觉载体开销.md)第 22–32 行：Game CDoodads 的 vtable slot5=`0x6F7592A0`，state0 的 Birth 命中走 10 倍速、未命中走 1 倍速加权 Stand；state1 为 Stand；state2／3 为 death 后到 state4；state5／7 进入 `0x6F759430`。第 48–51 行区分 CDoodads、CDestructable、CSprite。状态表并未给出所有冷 DOO 的首 state，不能把所有普通 Object 都裁为 CDoodads。

[z11_feat_6f740000.json](../../../war3dll/work9_war3exe/game_dll/z11_feat_6f740000.json)现有 `759200`／`7592A0` 开头和调用目录，不是完整结束回调。请只补这条生命周期缺口：

| 缺项 | 需要闭合的实际链 |
|---|---|
| 冷构造首态与 factory | 地图 doodad／destructible 正式 factory、DOO Flags／Life 和构造／clone 如何到 state0、1、5 或 7；区分 Game 与编辑器入口。 |
| `0x6F759200` 结束通知 | Birth／Death 自然完成的注册、回调、状态写入，再到 `7592A0` 的调用顺序；循环、clamp、重复帧、隐藏或屏外时是否触发。 |
| 状态迁移与销毁 | 0→1、2／3→4 及实例退出的实际写者、重复通知和资源退休边界；`759430` 的编辑分支不能代替 Game 冷载。 |
| 原生实例归属与 V3 映射边界 | 原生侧只需补 CDoodads 实际构造／clone／销毁／再次实例的状态与随机归属。V3 既有作者事件、Undo／Redo、暖恢复与保存冷开的映射，待补文后由 C 按现有合同源审、实现与验证；不要求 Game 存在对应 Undo、HTTP 或 SaveAs 机制。 |

当前正式链已定位：[sceneimport/import.go](../internal/sceneimport/import.go)第 623–675 行保 profile 分类，799–822 行导出普通对象且 Life0 不模拟死亡；[recovery.go](../internal/app/recovery.go)第 1226–1260 行冷准备进入时钟，[playback_clock.go](../internal/app/playback_clock.go)第 50–69、154–203、236–314 行以 DefaultSequence 建锚并 loop／clamp，尚无完整 Birth→Stand 结束事件。[editdoc/edit.go](../internal/editdoc/edit.go)第 447–490 行和 [deltas.go](../internal/app/deltas.go)第 421、448–474 行才是真实作者事件入口；[ribbon_runtime.go](../internal/app/ribbon_runtime.go)第 450–515、593–600 行另有共同控制器与失败重送边界。

这些定位支持继续补闭调用链，不证明所有普通 DOO 默认序列都必错，也不授权把 R33 岸浪的 Stand 调用移到普通 add。R33 只闭有限合法权重／wrappedSpan 及岸浪原构造点；raw 非有限 rarity、普通出生、完整 Game GLBS 和 factory 生命周期仍按原报告分域。

## 环境、PREM、附件和局部灯分别保留边界

以下是独立能力／缺环，不提升为第三个当前产品候选，也不成为整个渲染目标的共同阻断。

| 分域 | 已有能力与当前限制 | 精确未闭范围 |
|---|---|---|
| DNC／雾 | [resources.go](../internal/sceneimport/resources.go)第 374–547 行真实读取 W3I／DNC 模型并取 Terrain／Unit 两槽，入口固定 12:00，未把 W3I terrain fog 装入运行环境。renderer 已有 typed 雾校验、环境版本、冻结常量及 ground／model／PRE2／RIBB 的 vertex factor、片元混雾和 unfogged 消费；Fog=None 不能写成 renderer 无雾。 | 正常地图到 CFog 五参／作用域的 producer，`1911A0`／`191560`、`36C390`／`36C730`，实际 table／vertex、range／fog coordinate 分支，以及 DNC 到八灯记录 writer／Terrain-Unit 切换尚未闭全。常量 DNC、禁雾或 Unfogged 材质不构成固定入口的差异见证。 |
| PREM | [legacy_effects.go](../internal/war3/mdx/legacy_effects.go)已有 Path、物理字段和轨道解析；[classic_resources.go](../internal/sceneimport/classic_resources.go)第 291–305、389–399 行明确缺完整消费者。 | [n5](../../../war3dll/work44_v3_war3_readiness/notes/n5-war3-anim-attach-light.md)第 336–379 行已交 type4／128B、rate×dt／floor 和 `1991A0`／`198730`／`198980`／`198860`、池及 kind1；仍缺与实际 PREM／child 模型资源、完整出生更新归还销毁的对应。不能把 PRE2 名称或一个 floor 分支当完整 PREM。 |
| 附件 | Path／可见性／Rig 已解析；n5 第 244–287 行已有 type3 可见性闸门、子树与矩阵事实。 | 闸门写者、Path 子对象 factory／实际资源和销毁链未闭；只显示一个节点不能宣称附件完成。 |
| 局部灯 | n5 第 290–334 行有轨道、可见位、场景节点矩阵；DNC directional／ambient 与局部灯是不同域。 | 局部节点到最终可见照明的真实消费者未闭，不能与 DNC 八记录等同，也不能只换 normal 或 shader 名称推定完成。 |

[work37 第 21 篇](../../../war3dll/work37_native_vs_kaiju_render/docs/21-V3丝带与取证分工-2026-10-26.md)中的旧“无 SetLight”口径已由[第 22 篇](../../../war3dll/work37_native_vs_kaiju_render/docs/22-R17静态回填与必须原机-2026-10-26.md)及本仓入账更正；Game 有 SetLight `51／0xCC` 与 LightEnable `53／0xD4` 端点。不能拿旧文档错误另造“全部光照未实现”。[n3 的环境雾段](../../../war3dll/work44_v3_war3_readiness/notes/n3-war3-frame-endpoints-identity.md)第 369–392 行也须与战争迷雾／FoW 分域。

普通 GEOS 预览可保 Ready 主 mesh而完整 Editable 被 ConsumerReason 阻止；岸浪族完整门不能把这些未支持消费者当 `NativeBinaryRejected` 或随机拒槽，也不能由此声称所有干陆 Open 必失败。具体正式准入与宿主路径见 C 审查原件。

## 交付范围与后续审定

用户侧只需交上述具名 Game 函数和实际上下文的文本及引用常量／字段定位；若某项已经存在，请给准确路径／地址，不重复整组报告、全图／GPU 原机材料或原 PE。未明处明确记未知，不由代理自行新取证、以 KKWE 补 Game 或用 got 回填 expected。

补齐后再由根审定一个完整产品模块及相应验证范围。本页不改变 R33 行为合同、不实施局部猜测；完整目标继续先使渲染与 War3 1.27 一致，再进入 KKWE 真实编辑。局部证据缺口不表示整个目标 blocked。

## 2026-10-28 补交审定附记

本节记录用户第 29 篇及其在线更正；本节之前的需求正文保留形成时事实。完整入账、来源和精确余项见[R34 Game 标量补交入账](R34-NATIVE-SCALAR-DELIVERED-EVIDENCE.md)、[根入账裁定](../tmp/r34-native-intake-20261028/root/intake-decision-r0.json)及[r1 快照事实](../tmp/r34-native-intake-20261028/root/source-snapshot-r1/facts.json)。

- 当前 r1 是20736B报告和12136B原始转储，根复制均copyByteEqual；首读19292B未留本地全文快照，只保当时工具输出／owner消息。旧70B／global-t／c0..c2 Horner描述已由用户撤回；当前51B栈t／c0..c3自洽。
- 八个完整函数合计541B已收，含Horner后1B CC填充为542B；243／245各10B identity、Game77CF50置F1及发布尾序、GEOA／KMTA实例no-write目标和静态初始化也已收。原“补八体”“完全无setter／无前值来源”的请求不再沿用，不重索这些正文。
- 原报告称140B为全局序列表、猜F来自track header gid的文字不采：实际为当前SEQS，F在runtime+0x54，+0x58是currentSEQ byte，track+0x14才是gid。bit1清除不等F bit0清除。
- 标量主请求准确收窄为两条：826DC0到compiled key的Value／左右切线装载交接；F bit0冷init／clear与跨R切换／clone的前值携带。只补影响这些点的具体正文，不只为线性绿测缩模块。
- CDoodads独立保留cold factory／Life-Flags、真实dispatch／注册、148／14C写者、bit24到析构和this／arg0 ABI；不作为标量共同前置，也不索Game不存在的作者Undo／HTTP／SaveAs机制。

本次只补证据说明，不授产品、测试、工具、API或预算，不产生Go／产品／GPU新通过。新资料触发重新审定，旧连续阻塞计数不沿用；唯一当前状态及0.17.13／R33真实执行来源仍见[施工计划](CONSTRUCTION-PLAN.md#当前状态)。

## 2026-10-28 r2补交闭合与请求撤回附记

本节之前19209B需求及r1附记保留形成时事实。[r2五文件快照](../tmp/r34-native-intake-20261028/root/source-snapshot-r2/facts.json)与[第二次三方封存补记](../tmp/r34-native-intake-20261028/root/second-intake-complete-r0.json)已收两条精确链：826DC0／81D760到compiled key的Value／InTan／OutTan顺序，以及CAnim冷分配／clone／7781C0清0x41。原“再补loader”和“再补F init／clear／跨R clone”请求撤回，不重索已交八体、243／245、置F1口或同组全文。

新增正面事实将CAnim+54与外层R的layer descriptor +54分开，785B30实际dest ECX／Src参数及尾reset按raw采纳；不沿30篇“没有clear／永久carry”概括，不把材料+54拷贝当F，不把64／512池模板数当容量，也不为未知helper全文或全部CModel factory追加共同前置。原no-write的实例目的槽及其carry继续保留，不能误当临时out清零。r1新版Horner51B栈t／c0..c3与八体541B已收，首读冲突更正史不重写。

详见[补交入账r2附记](R34-NATIVE-SCALAR-DELIVERED-EVIDENCE.md)、[A](../tmp/r34-native-intake-20261028/a/second-intake-r0.json)、[B](../tmp/r34-native-intake-20261028/b/second-intake-r0.json)、[C](../tmp/r34-native-intake-20261028/c/second-intake-r0.json)审查和[根裁定](../tmp/r34-native-intake-20261028/root/intake-decision-r1.json)。旧两请求现在由项目自身的[完整Game标量模块计划](R34-NATIVE-SCALAR-PLAN.md)承接资源／普通与派生／混合preF／唯一host carry／失败恢复／公开维护与保存验证，不再要求用户补相同原文。KMTA伪码／byte证据不冒完整ASM payload或全FP环境，也不以只支持linear回避直接消费者。

第二项CDoodads仍是独立原生请求：冷factory／Life-Flags／实际dispatch、148／14C写者、bit24到析构与this／arg0归属；原生只需自身构造／clone／销毁／再次实例链。V3作者Undo／HTTP／暖恢复／Save冷开映射由项目承担，不反索Game不存在的API。环境、PREM、附件、局部灯继续具名分域，不阻本标量完整模块。

本次只更新请求去重并衔接完整计划，不授产品／工具／测试或新运行。目标因新资料恢复active，旧三轮blocked计数不沿用；实际版本与后续根审／整批实施只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)，不更新R33原件或凭静态审查新增Go／产品／GPU通过。

## 2026-10-28 完整实施授权附记

前述r2两条旧缺证已撤的事实保持。根已按[完整计划](R34-NATIVE-SCALAR-PLAN.md)发出[整批实施授予](../tmp/r34-game-scalar-20261028/root/implementation-grant-r0.json)，项目承担正式Game纯／混合／派生的唯一host carry、全部标量模式、proof／恢复／计账及公开维护保存验证，不再向用户重复索原链。新增R008受控原始源和事前[HTTP expected](../tmp/r34-game-scalar-20261028/a/http-expected-r0.json)以24总／22正文／2内部保护原18正文，用已有pause／Frame350验证Hermite实际.375／95；派生常值.5与混合静态对照按各自证据层级使用。

这是授权与合同的日期补记，未把独立gold、owner格式／语法／只编译自检记为功能通过；原R33来源不替换。唯一当前实施与后续验收状态见[施工计划](CONSTRUCTION-PLAN.md#当前状态)，旧正文和失败原件不改。
