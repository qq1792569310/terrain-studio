# V3 施工计划与当前路线

## 当前状态

本表是唯一当前状态入口；README、接口、协议、D-01／D-02及当前阶段计划只引用本表，不自行维护另一份进度。历史报告与下文历史构建来源仍按形成时范围使用；新维护提交不替换实际验证或产品构建来源。

| 字段 | 唯一当前记录（2026-10-27） |
|---|---|
| 轮次 | 用户本次明确接续的[R25组合笔刷](R25-COMPOSITE-BRUSH-PLAN.md)限定闭环运行门已通过；随后先使渲染实施与War3 1.27一致，达成一致后再做KKWE真实编辑，编辑阶段必要时可调整渲染与KKWE一致。 |
| 版本 | 最近有限已验产品为[R25／0.17.5](ACCEPTANCE-0.17.5.md)，本次接续未另升版；历史[R24／0.17.4](ACCEPTANCE-0.17.4.md)范围保持。 |
| 阶段 | R25限定验收报告已落，static／types、CPU并集、首次race、实际构建、独立gold、最终HTTP／MCP／新帧／PNG／Save审计及新PID冷开均已过门；[最终2111选源](../tmp/r25-resume-20261027/root/final-product-source-r0.json)保持。待根暂存核对与独立Git检查点。临时构建收口未完成，自动审批审查外部阻止，16个test.exe共398542121B及10槽保持，详[回执](../tmp/r25-resume-20261027/root/temporary-build-release-blocked-r0.json)；不混同产品验收失败。完整渲染／编辑总目标未完成。 |
| 基线提交 | R25接续R24修复＋限定验收`db53f16054d073771c896d826f939558c05e505f`；计划＋完整实现检查点`5d491905aee2ce1cc92ff3ea6ac043b80463a8ee`。实际0.17.5产品构建来自`adee87e891630201f51a82396eaf3939aed9b0c8`加形成时四文档／六测试共10dirty，2111项选源保持，EXE20939776B；后续fixture／driver维护未重建产品，不以未来提交替换该来源。 |
| 允许的未提交改动 | 六测试窄修保留：`internal/app/history_budget_test.go`、`internal/editdoc/composite_save_test.go`、`internal/observe/composite_brush_test.go`、`internal/render/terrain_composite_test.go`、`internal/render/terrain_noth_marker_test.go`、`internal/war3/cliff/native_pathing_schedule_test.go`；现行维护仅AGENTS／README／本表／R25计划及新增0.17.5报告。根按实际暂存白名单保存，不回滚无关改动。 |
| 本批白名单 | 保[r19实现范围](../tmp/r25-composite-root/coordination-r0/implementation-scope-r19.json)与[r30测试窄修范围](../tmp/r25-composite-root/coordination-r0/cpu-repair-scope-r30.json)来源，本次收口不新增产品或编辑施工。维护原八件仅必要触点，加`docs/ACCEPTANCE-0.17.5.md`；tmp新证据归`tmp/r25-resume-20261027/`各owner槽，既有runner／freeze沿原合同目录。新增tmp证据／冻结／日志合计上限512MiB，既有共享tool-cache沿原所有权复用；旧失败、输入与现行引用证据不删，超预算先核实际用量与责任。A／B／C沿GPT-6.1 Sol／max，不派生孙代理；根协调、源审、集中验收与串行Git。 |
| 下一步 | 根完成本检查点暂存／Git收口并如实交代临时释放外部阻止，不绕自动审批审查。随后按用户渲染优先顺序，只读检索消费`E:/_Project/war3/war3dll`多个work已有原生调研、当前V3源码及直接依赖，形成下一渲染轮范围。具体缺证才列需求；未经范围审定不广扩产品或新增编辑施工。 |
| 禁做项 | owner不执行测试或启动产品；根按审定门集中执行。禁止扩大无关整仓／FW矩阵、沿旧R16入口替代当轮集合、越白名单广扩产品、修改第三方或读取／修改`config.json`、计算文件hash、改历史验收及旧封件、清理现行引用证据、新做原机／PE取证、push／tag。上次纯文档维护不运行的限制仅属其形成时范围，本次接续不沿用为禁令。 |
| 待证假设 | 既有未证域保当轮计划及D-01／D-02的具名边界。R25之后的渲染路线先检索消费`E:/_Project/war3/war3dll`多个work已有原生调研与入账索引，具体缺证才列需求；不把渲染调查假设提前授为产品写入。旧qualified普通DOO必然nilPlan的前提已撤回，不由未额外验该流重新立为必修。 |
| 最近验证 | 详[0.17.5正式报告](ACCEPTANCE-0.17.5.md)：新static／types ready／exit0，修CPU8主23子／5包全pass；63旧pass＋8新并集latest71主253子／6包全pass，累计79主run、superseded8，原首CPU失败保留；首次race新71主253子全pass、无DATA RACE。实际production build ready／exit0。最终main-r4 20作业／10强新帧、PNG1／Save1与独立全成员审计通过，cold-r0新PID 2动作／1强帧、Save0／PNG0通过，六个自启PID均Strict Stop。旧main-r3独立Save失败不回填，本次累计PNG2／Save2；两次fixture前提与A审漏、driver及根编排更正均分域保原件。 |

## 本次维护更正记录

2026-10-27：原规则把“提交前无未提交改动”与保留既有改动并列、同因失败默认归责harness、将假设排除出一切计划，并未区分多人产品轮次与纯评审／文档维护；六份现行入口还重复首CPU前旧状态。现改为暂存白名单与保存完整性检查、先定位失败责任层、允许具名调查／验证假设，并集中到顶部唯一状态表；多人产品分工与R25原批准范围保持。依据为用户本次授权、[本次范围原件](../tmp/rules-review-20261027-09a921d2/scope.json)、现有规则／脚本源码及上表验证回执。既有两文档修改已作为基础保留，六测试修复不入维护提交。

受影响文件仅为`AGENTS.md`、`README.md`、`docs/CONSTRUCTION-PLAN.md`、`docs/INTERFACES.md`、`docs/PROTOCOL-AND-EVIDENCE.md`、`docs/RENDER-BEHAVIOR.md`、`docs/EDIT-SAVE-DEPENDENCIES.md`、`docs/R25-COMPOSITE-BRUSH-PLAN.md`。本次验证范围仅文档静态核对：检查规则一致性、状态原件关键字段、入口／链接与白名单及受保护改动；实际结果由维护提交说明记录，不预填通过数字，不产生产品验收结论。

## 已验范围沿用说明

2026-10-27：[R24／0.17.4历史容量补全](ACCEPTANCE-0.17.4.md)完成限定验收，[25件实现计划](R24-HISTORY-BUDGET-PLAN.md)的限定门全部通过。固定10旧＋5新＝15主／3包，CPU按11＋3＋1逐主重置归并15主63子，race首次15主63子；真实HTTP完整四阶段289×7B和四完成新帧通过，Save0／PNG0／冷重开0。parser／类型、实际构建及严格Stop已核，修复与限定验收由根保存第二检查点；不冒完整1:1或物理内存峰值。

R24只补history真实存储／End lease／纯值policy／owner窗口，不包含Composite。560480用户报告已交，A限定源审已封；marker外扩重同步、0008独立tile-byte消费者、NOTR descriptor／tile rawcode和F0 writer证据分域已入当前事实，不再列等待用户报告。R25按已交27／n4及28／n5接续限定模块，R21已验保持。

旧qualified普通DOO必然nilPlan而必须另修bridge／tail／恢复的前提，已由[根源码复核](../tmp/r24-history-budget-root/coordination-r0/doo-noplan-premise-review-r15.json)及[A审计](../tmp/r25-doo-qualified-a-r0/ready.json)撤回：正式load绑定runtime，DOO真实作者变化已有StampOnly。早期Growth还无Plan不能推最终缺Plan；当前只保“R24未额外验qualified成功尾／呈现／恢复”的范围，不据此自动安排独立必修或新增用户取证。

2026-10-27：前版有限已验[R21／0.17.3](ACCEPTANCE-0.17.3.md)，本模块不再列待办。[计划](R21-NATIVE-PATHING-PLAN.md)的31路径实现不变；后置报告及[补授既有intake纠错](../tmp/r21-native-pathing-root/coordination-r0/docs-evidence-addendum-r1.json)累计33件，新增范围仅文档；直接29主＝24旧（含3更名）＋5新，六包类型、CPU28＋1归并29主64子、首次race29主64子和真实HTTP／恢复／一图／Save1／新PID冷读通过。0100／同步selector1反馈／low6／逐call键与预算已闭有限合同；FullBuild全WORD清0及原顺序保留，global820000／this524／其它writer等仍UNKNOWN，完整目标继续active。

R22阶段仅做[交付证据纠错](R22-KKWE-DELIVERED-EVIDENCE.md)：work37／25、24§7和work50既有样本已收到，不再将KKWE实际139／141或所有同帧数据笼统列为待取证。该阶段没有生产／测试／版本／GUI施工，528F30组合形成时仅候选；其case6现由R25限定实施。R22的0.17.3／9a7c919及实际EXE来源保形成时事实，完整目标active。

2026-10-27前版已验[R18 C-1／0.17.2](ACCEPTANCE-0.17.2.md)：25路径实现V3正向高度保暖WPM兼容策略，几何／PN／bounds继续更新。类型四包及维修两包、CPU按27＋2归并29主45子、race首次29主45子、四图HTTP／两Save／新PID冷读均通过。[R19事实纠错](R19-CALLBACK-DOMAIN-REVIEW.md)撤回“原history同步terrain layer0而V3延M”的已证差异及即时层0方案；54A650直接对象域不证明地形层0策略，完整副作用仍UNKNOWN。该候选已移出当前待办，未立产品实施；完整目标继续进行。

既有规则附带汇编可按用户许可按需只读复核，非每条规则强制重证；R18形成时实际范围为根／A[回放入口r1](../tmp/r18-current-audit/root-coordination/session-r0/attached-history-review-r1.json)，其原层0解释现由[R19消费者补充](R19-CALLBACK-DOMAIN-REVIEW.md)纠正。原软件一手新采、取消的预检不恢复。B-1仅Game普通loader与KKWE／专用factory分域审计，未实施，不增加用户取证清单。

已收到用户指向的work37／21及直接引用已封文字，状态枚举、刚性蒙皮／FVF、DNC／水色链、Game帧尾和雾分域等静态结论已[入账](R17-EXISTING-EVIDENCE-INTAKE.md)，不再广泛请求重推。A-1据已封规则和维修前V3源审完成地表tag分档／分组修复，[0.17.1有限验收](ACCEPTANCE-0.17.1.md)已通过：CPU／race各8主16子、120×64单scene单copy Vulkan五点、HTTP单stamp＋Undo两新帧，Save0。后续KKWE实测已按[R22](R22-KKWE-DELIVERED-EVIDENCE.md)入账；剩余只保资源到draw、真实顶点／索引、FX完整历史及可区分lit灯域等未覆盖项；不把这些缺口写成全局blocked，也不把静态语义或本批通过写成原机配对像素已验。

现行证据分工统一见[AGENTS规则](../AGENTS.md#证据与历史)。 首批所需内容见[原机数据需求](NATIVE-EVIDENCE-REQUEST-R17.md)。[用户撤销记录](../tmp/r17-20261026/root-coordination/session-r0/user-cancellation-r0.json)已撤下原证／隔离／自建D3D8／driver预检施工；旧tmp/bin计划和四个部分源保留为历史，不再作为当前待办或自动恢复授权。总产品目标与R16成果保留，没有将整个目标置为暂停或完成。

前版2026-10-26已验[0.17.1／R17 A-1](ACCEPTANCE-0.17.1.md)，计划见[R17 A-1](R17-A1-PLAN.md)。前版[0.17.0／R16有限闭环](ACCEPTANCE-0.17.0.md)及以下R16记录沿用其形成时范围和来源，本批未重跑R16；完成记录见[R16](R16-RIBB-PLAN.md)。A／B／C开发owner均为GPT-6.1 Sol／max，根负责协调、源审、集中验收和串行Git，不派生孙代理。

根[原五包类型](../tmp/r16-resume-20261026/root-coordination/typecheck-session-r1/summary.json)和[补充两包类型](../tmp/r16-resume-20261026/root-coordination/material-types-session-r1/summary.json)通过；补充两包是原集合的受影响子集。[CPU／race最终归并](../tmp/r16-resume-20261026/root-coordination/session-r1/cpu-race-final-union-r1.json)各100主／140子全部最新pass、0skip、无DATA RACE，来源保持；按主Run重置旧子项后分批归并，不是重新一次全跑100或整仓测试。100主＝29新／71直接旧，原98加已有R6Cliff和FrozenPacket主，新增主声明0。

[唯一GPU r5](../tmp/r16-resume-20261026/root-coordination/gpu-session-r5/summary.json)ready=true、exit0，1主pass／0fail／0skip、sourcePreserved=true；使用事前[input-freeze-r4](../tmp/r16-resume-20261026/root-coordination/session-r1/input-freeze-r4.json)的46模型／280控点／12组／182 FacingReferences，实际5copy＋N00旧nocapture包提交，G00–G04五图均由根逐张查看。仅两个背景控点XY调整，46源及全部物理槽／面参考保持；50个背景点均经独立闭面排除和至少2.5px边距核对，详见正式报告。

[HTTP主r2](../tmp/r16-resume-20261026/root-coordination/http-main-session-r2/result.json)PID206760完成初始8种profile全Ready／Editable（含R005）、14作者动作、7PNG、memo／CAS／暖恢复／跨Doc和Save1；[同EXE真正新PID冷开r3](../tmp/r16-resume-20261026/root-coordination/http-reopen-session-r3/result.json)PID208248完成最终9条ordinary／7种、1PNG和Save0。8张图均1280×780且根逐张查看；原包和主／冷audit-save均通过。全部自启PID已严格身份受控停止，不冒正常GUI Close／device-loss。

唯一Save逻辑Written为DOO／WPM，独立ByteChanged仅DOO；W3E完整7B恢复且未写，WPM正文原样但逻辑重写，DOO9条、普通字段／特殊尾／512B前缀／其它成员保真。R004已由冻结remove删除，最终冷目录必需7种；旧reopen错误要求8种的失败原件保留，c-http-r3只改两方法按initialProjection／finalProjection取事前必需集，R005仍实际Ready。attributes已写checksum仅消费布局，不声称独立有效性。

## 当前基线

R25来源与执行状态只维护在[顶部状态表](#当前状态)。下列保留既有版本的真实构建来源，测试修复或文档维护提交不能替换这些历史来源。

R24计划＋完整实现检查点为46a06e35f833a69042fd09fd98c016de9ff1bedf。[实际产品构建](../tmp/r24-history-budget-root/product-build-session-r0/build-result.json)来自该提交加当时internal/app/history_budget_test.go、internal/editdoc/history_budget_test.go与scripts/build.ps1三项dirty；EXE20583424B／mtime UTC ticks639286736684159850，CLI／PE／RC／应用0.17.4，AMD64，2105项实际选源前后保持。真实go-work在全新bin验收槽且requested=actual；后续维护提交不替换实际构建来源，详见[0.17.4报告](ACCEPTANCE-0.17.4.md)。

前版R21实现检查点600e82aa9ff80e2730f0750d96700854203c961a；[实际产品构建](../tmp/r21-native-pathing-root/product-build-r0/build-result.json)为该提交加构建时唯一native_pathing_schedule_test.go dirty，EXE20417024B／mtime UTC ticks639286522964669187，CLI／PE0.17.3，2103选源路径／大小／mtime保持；原结果保[0.17.3报告](ACCEPTANCE-0.17.3.md)。

前版[R18验收形成时实际构建](../tmp/r18-c1-root/product-build-r0/build-result.json)来源为`ef07aecbb5a4033073de44c6dae0d70ec1d76a2d`加当时三项dirty：PROTOCOL维护、app地形桥测试、editdoc高度合同测试。EXE20402176B、mtime UTC ticks639286338265074196、CLI／PE0.17.2。[R18最终复核](../tmp/r18-c1-root/coordination-r0/final-verification-r0.json)记录当时2103项生产选源及冻结数据／工具路径、大小、mtime保持。R19仅另修topology.go一行说明性注释，该文件大小／mtime随之变化；旧EXE不重建，不能将当时元信息保持扩写成当前仍全保持，静态证据见[R19纠错报告](R19-CALLBACK-DOMAIN-REVIEW.md)。不计算文件hash，不拿后续纠错提交冒构建来源。前版A-1的干净e7ad497／20401152B来源保[0.17.1报告](ACCEPTANCE-0.17.1.md)。

前版R16的[build-session-r2](../tmp/r16-resume-20261026/root-coordination/product-build-session-r2/build-result.json)已测EXE为20401152B、版本0.17.0，实际来源为`a75852e98c10deb784f0475536c6a8ef17c75738`加构建时已录18项dirty；首实现提交为`6f0da4d2772c2c69b22be20869a9413f49634c84`。其[最终生产选源核对](../tmp/r16-resume-20261026/root-coordination/session-r1/final-product-input-review-r1.json)保原形成时2103项事实，不计算文件hash，不以本轮来源追改。

前版R16原102加两份授权直接旧测试共104必需路径＝A26／B29／C49，B4条件未启用；100主＝29新／71直接旧，没有新增主声明。R16修复与验收检查点已保存为`105c6faed3b1e9d5b75cbf584f8e84bfcadea744`；其已测EXE仍以R16真实构建来源为准。

历史R15特殊地形热作者及更早已验域保各版报告，[0.16.0](ACCEPTANCE-0.16.0.md)为R16前版。[停工交接](HANDOFF-2026-10-26-R16.md)只记录形成时现场；R16接续基线为[HEAD a75852e／启动10dirty](../tmp/r16-resume-20261026/root-coordination/session-r1/initial.json)，前版A-1起点为f50b238、实施与实际构建检查点为e7ad497；本批C-1起点5515efa、计划＋实现检查点ef07aec。

完整War3真实渲染1:1与KKWE真实编辑总目标仍未完成。零售逐帧1:1、未覆盖场景／factory的实际输入与lit FX最终灯域、其它父材质位／factory、PREM／附件／局部灯／完整环境天气／实时昼夜、外层visibility／cache、普通B桥top、special全表偏移所属完整父流程、Go heap／driver峰值与正常Close仍未闭合。已交KKWE样本状态与图像不再笼统列缺证；地形编辑及验收继续HTTP／MCP，不恢复已取消的新GUI编辑要求。

## 阶段施工与提交节奏

下列为产品开发节奏，root／A／B／C称谓仅用于已明确启用或沿用的多人轮次；单代理按AGENTS承担所需职责，纯评审／独立授权的文档维护只做适用步骤。

1. 消费用户交付的原机证据与既有已封事实，核对V3当前源码、直接依赖与资源，列明缺证和受影响范围；不自行恢复原软件一手调研或造相关预检工具。
2. 落盘阶段计划，冻结来源、字段/运算、作者与运行态、跨 owner 接口、路径白名单和改动到验证映射，由根审定后整批实施。
3. owner 完成本批全部源码、合同、资源/宿主接线及适用语法/格式静态核；根审源并把计划与完整实现保存为第一提交，明确功能尚待集中验收，计划不单独提交。
4. 根集中执行直接相关CPU/race、必要GPU、HTTP/MCP新帧、保存审计与重开；收齐失败后由各owner完整修复、再集中直接复验。修复与验收完成后保存第二提交，不穿插无关全量套件。
5. 产品维护说明随相应实现／验收检查点提交；用户单独授权的纯文档维护可在适用静态核对后独立保存维护检查点，并记录更正及受影响清单。提交者核准暂存白名单、保既有无关改动，提交后核本任务应保存内容无遗漏；多人产品轮次由根串行Git，不push／tag、不改写历史或覆盖封存产物。此前已封存阶段保原形成时节奏。

R16及其后证据入账维护的检查点保留。A-1计划＋实现检查点e7ad497与修复＋验收检查点5515efa已保存，[0.17.1正式报告](ACCEPTANCE-0.17.1.md)保形成时有限证据。C-1计划＋实现检查点ef07aec、修复＋验收检查点e4e8dad已保存，[0.17.2有限兼容行为验收](ACCEPTANCE-0.17.2.md)实际结果保留；R19事实纠错与静态验收已保存为977dbb7；R21计划＋完整实现600e82a及修复＋限定验收9a7c919已保存；R24计划＋完整实现46a06e3和修复＋限定验收db53f16已分开保存。R25检查点进度见[唯一状态表](#当前状态)，不预填未来SHA、不恢复取消的预检。历史R14的分批72主与原关闭限制仍见[0.15报告](ACCEPTANCE-0.15.0.md)，不以当前来源追改。

## 所有权与跨层闭包

| owner | 完整职责 |
|---|---|
| A | 原生数学与纯核、editdoc 作者/历史/保存/派生计划、observe HTTP/MCP；受信规则和完整 before/after 的预提交检查 |
| B | 渲染资源、局部 Apply、调度/旧 flight/恢复、真实帧身份与必要 GPU 合同；构建及版本 PE 接线 |
| C | 冷资源及来源、能力清单、app 单一队列/桥接/生命周期、宿主、版本常量与现行文档 |
| 根 `/root` | 范围/接口裁定、源审、集中验收与串行 Git；不代写开发或维护文件 |

R25已批准的三个开发 owner 均为 GPT-6.1 Sol/max，不恢复旧代理或使用 Astra，不派生孙代理；本次接续沿用产品分工。上表适用于明确启用或沿用的多人产品轮次；未启用时单代理承担所需职责，不默认派生代理，纯评审／文档维护按[AGENTS](../AGENTS.md#目标与分工)执行。每阶段仍需实际白名单，跨界实现归类型owner；历史交付来源不追改。文件漂移用Git与大小／mtime，禁止文件hash比较；产品运行Identity和协议摘要保原语义。

完整模块必须闭合“资源与有效输入 → 作者事务 → 全部直接派生 → 局部渲染 → 历史/恢复 → 写集/独立审计/冷开”。作者已提交后渲染失败保作者；缺少必需消费者时在提交前明确拒绝，不用静态替身或删效果冒模块完成。

## 尚未完成的路线

下列是当前缺口，不是对既有能力的重置；推进顺序依[唯一状态表](#当前状态)与[目标规则](../AGENTS.md#目标与分工)，各域内部仍按完整直接依赖核定，不机械沿用旧版本计划。

| 范围 | 当前边界与实施门 |
|---|---|
| 其余地形工具与组合 | R25限定528F30 case6的已冻组合、M热尾及Mode1正常空rules域，执行状态见[唯一状态表](#当前状态)；其余未覆盖分支按真实依赖另核。已有含Noise的五种高度工具、干陆层级、荒芜和旧坡道不重复列为未实现 |
| 未覆盖的水与地形组合 | 深浅水、普通cliff完整水尾、CliffID追加与首型激活已在0.15受支持域通过；其余组合、运行形变、Native未知heap域仍未完成。原盘保全不能补运行未知，不把18行Sha误作同时多类型要求 |
| 未覆盖的特殊组合 | category-C热作者的完整直接链已在[0.16](ACCEPTANCE-0.16.0.md)受支持域通过；未覆盖组合仍需按真实依赖另核。特殊尾不新增普通Angle/Scale/Z，方向由显式TargetTypeID表达 |
| 桥面与未闭空间操作 | 普通category-B walkable桥top另域；Center导入／非对齐映射已有。5F37A0仅special全表格偏移leaf，其完整父流程未知，不据此造地图平移API或补写HTTP验成；见[R22](R22-KKWE-DELIVERED-EVIDENCE.md) |
| 模型与完整场景 | 经典动态主网格、必要通用PRE2及R16普通模型／通用shore RIBB已在受支持域通过；具体父材质／NoBone/HANIM能力边界查[R16验收报告](ACCEPTANCE-0.17.0.md)。PREM、附件、局部灯、其它factory／父材质位、其余动画和完整场景排序/剔除/拾取仍未完成；有限缓存策略不冒原缓存完全1:1 |
| 环境与显示 | 现固定 12:00 DNC 和编辑器 Fog=None；实时昼夜、完整灯雾天气、动态影子/显式 bake、PathModel/CTerrainBounds 四边显示与运行形变未完成 |
| 原生对照 | 既有静态协议已[入账](R17-EXISTING-EVIDENCE-INTAKE.md)，Game.dll D3D9／GL与KKWE D3D8按PE／factory分域。用户已交KKWE实际状态／同帧数据，后续只补[未覆盖项](NATIVE-EVIDENCE-REQUEST-R17.md)：资源绑定、完整顶点／索引、FX历史与lit区分样本等；现场FP/CRT/locale、零售逐帧1:1与配对性能仍未闭。现有GPU合同不是完整原生oracle，取消的原证工具不列当前施工 |

单位/物品编辑、整游戏 UI/脚本模拟不自动扩入。已有 GUI 保留；地形作者与验收走 HTTP/MCP，已取消的新 GUI 编辑要求不恢复。0.4 GUI 动作内 seek 未验成按历史报告保留。

## 已验阶段与原件索引

| 版本 | 已验限定模块 | 原阶段计划 |
|---|---|---|
| [0.1.0](ACCEPTANCE-0.1.0.md) | 基础宿主、普通地形与静态模型检查点；保存/冷开限制按报告 | 形成时施工正文见 Git |
| [0.2.0](ACCEPTANCE-0.2.0.md) | R1 高度/对象事务、地表/环境、宿主与保存闭环 | 形成时施工正文见 Git |
| [0.3.0](ACCEPTANCE-0.3.0.md) | R2 普通纹理、四层贡献/footprint、固定 bshd 与保存 | 形成时施工正文见 Git |
| [0.4.0](ACCEPTANCE-0.4.0.md) | R3 经典动态主网格、材质/时钟/恢复；GUI seek 未验成 | [R3](R3-CLASSIC-MODEL-PLAN.md) |
| [0.5.0](ACCEPTANCE-0.5.0.md) | R4 模型快照与缓存 | [R4](R4-MODEL-SNAPSHOT-PLAN.md) |
| [0.6.0](ACCEPTANCE-0.6.0.md) | R5 普通水 | [R5](R5-WATER-PLAN.md) |
| [0.7.0](ACCEPTANCE-0.7.0.md) | R6 普通 cliff/ramp 预览与直接高度派生 | [R6](R6-CLIFF-RAMP-PLAN.md) |
| [0.8.0](ACCEPTANCE-0.8.0.md) | R7 现存荒芜显示和暖派生 | [R7](R7-BLIGHT-PLAN.md) |
| [0.9.0](ACCEPTANCE-0.9.0.md) | R8 干陆荒芜置清与共享随机事务 | [R8](R8-BLIGHT-BRUSH-PLAN.md) |
| [0.10.0](ACCEPTANCE-0.10.0.md) | R9 现存特殊地形与合法高度派生 | [R9](R9-SPECIAL-TERRAIN-PLAN.md) |
| [0.11.0](ACCEPTANCE-0.11.0.md) | R10 普通干陆五算子 HTTP/MCP 编辑闭环 | [R10](R10-CLIFF-EDITING-PLAN.md) |
| [0.12.0](ACCEPTANCE-0.12.0.md) | R11 坡道、材质、调度/恢复与保存冷开 | [R11](R11-RAMP-EDITING-PLAN.md)、[调度修复](R11-SCHEDULE-MEMORY-REPAIR.md)、[tag 修复](R11-MATERIAL-TAG-VISIBILITY-REPAIR.md) |
| [0.13.0](ACCEPTANCE-0.13.0.md) | R12 Noise受支持作者、全部直接局部派生、历史/恢复与保存冷开 | [R12](R12-NOISE-EDITING-PLAN.md) |
| [0.14.0](ACCEPTANCE-0.14.0.md) | R13真实岸浪、必要PRE2、水域高度/profile、历史/暖恢复与保存冷开 | [R13](R13-SHORE-PRE2-PLAN.md) |
| [0.15.0](ACCEPTANCE-0.15.0.md) | R14深浅水、普通cliff水尾、真实CliffID追加、首水、Native已证域与全部直接闭环 | [R14](R14-WATER-AUTHOR-PLAN.md) |
| [0.16.0](ACCEPTANCE-0.16.0.md) | R15真实category-C热作者、层清退、原序历史/直接Build、水岸浪PRE2及canonical尾保存冷开 | [R15](R15-SPECIAL-AUTHOR-PLAN.md) |
| [0.17.0](ACCEPTANCE-0.17.0.md) | R16普通CModel／通用shore RIBB、全层共同队列、作者／暖恢复、唯一Save与新PID冷开；原机1:1仍未闭 | [R16](R16-RIBB-PLAN.md) |
| [0.17.1](ACCEPTANCE-0.17.1.md) | R17 A-1地表tag选档与object／blend分组；直接8主CPU／race、120×64五点单copy、HTTP单stamp＋Undo两新帧，Save0 | [A-1](R17-A1-PLAN.md) |
| [0.17.2](ACCEPTANCE-0.17.2.md) | R18 C-1正向高度保暖WPM；分批CPU／首次race各29主45子，HTTP四图／两Save／新PID冷读；原生layer0等价未证 | [C-1](R18-C1-PLAN.md) |
| [0.17.3](ACCEPTANCE-0.17.3.md) | R210100同步维护／selector1反馈／low6／逐call键与预算；CPU28＋1归并及首次race各29主64子，HTTP一图／Save1／新PID冷读 | [R21](R21-NATIVE-PATHING-PLAN.md) |
| [0.17.4](ACCEPTANCE-0.17.4.md) | R24全作者history容量／End租约／actual H和宿主owner窗口；CPU11＋3＋1归并及首次race各15主63子，HTTP四新帧／Save0／PNG0／冷重开0 | [R24](R24-HISTORY-BUDGET-PLAN.md) |
| [0.17.5](ACCEPTANCE-0.17.5.md) | R25 case6组合笔刷／真实M／独立0008／Mode1空rules；CPU63旧＋8新并集71主253子、首次race71主253子，最终主10强帧／PNG1／Save1／独立审计／新PID冷开，累计PNG2／Save2含旧失败 | [R25](R25-COMPOSITE-BRUSH-PLAN.md) |

历史验收报告、已封阶段计划、历次失败、tmp原始回执和bin封存保持形成时原件；当前未收口阶段计划可维护合同与状态引用，不另立进度。旧入口全文可由Git追溯，不在现行正文继续嵌套。研究起点见[时点基线](RESEARCH-BASELINE-2026-10-22.md)，其旧“当前”语态不代表当前产品。
