# R14／0.15.0：完整深浅水作者施工计划

2026-10-26。**本阶段已完成实施、修复及受支持范围的集中验收，最新已验为[0.15.0](ACCEPTANCE-0.15.0.md)。**[原授权](../tmp/r14-20261025/root-coordination/implementation-authorization-r0.json)与[根验收r1](../tmp/r14-20261025/root-coordination/acceptance-r14-r1/summary.json)分别保施工/最终来源；起点为`c61cf44af0a890ed529b648ceeb9e406de9ef863`，R13及更早原件保持。完整目标仍未完成。

用户节奏为计划与完整实现一次提交、修复和验收完成再一次；不独立提交计划或维护。第一检查点`586672860757140681df6b934bac995ca1777a77`已形成；本计划及成果维护与修复/验收随第二检查点一并保存，提交身份以Git记录为准，不追改0.14历史节奏。

根要求见[requirements-r0](../tmp/r14-20261025/root-coordination/requirements-r0.md)，具体接口草案见[运行API](../tmp/r14-20261025/c-runtime-api/runtime-api-contract-r0.md)。根只协调、源审、验收和串行Git；固定A/B/C三名Sol/max，不派生。

## 1. 完整端点

本阶段从真正全干、目标CliffID尚不在作者头的地图进入：深/浅水作者→原三缓存/三段→普通cliff完整水尾及135→CliffID真追加→完整7B/WPM/水quad/shore/PRE2→局部帧、历史/恢复、唯一保存及新PID冷开。

- 深浅水入口必须实现，不能只做已有ID/已有水、只开water位、只留内部Apply或waves-off。
- 普通cliff五算子同时补水修复和湿点层限，保所有原尾顺序，不只允许水工具绕行旧cliff拒门。
- 运行水型Created与潜在冷资源分开；首次ensure激活，暖Undo全干不清类型/phase，新冷Doc才按保存旗重建。
- 真正CliffIDs全N首次匹配、miss append、byte投影、作者头与实际消费资源共同接通；不类推Ground palette政策。
- 大图低18冷loader/运行slot/writer目标按已证事实实现；不任意拒大图，不把未初始化域填零冒原生等效。
- 不新增GUI编辑、自由WaterID/Dee、水位/seed/rules或保留作者位输入；不扩其它FX研究。

## 2. 已闭原事实与保留边界

[A水尾原证](../tmp/r14-20261025/a-native-facts/water-repair-facts-r0.md)与[身份/追加/时序原证](../tmp/r14-20261025/a-native-facts/water-identity-append-facts-r0.md)绑定同一4378714B PE、SHA256 `78b857d6962bb50e8ee7262cf13eef6c455c2cd4026b2adbdb68012f7be1789a`。[原Go声明](../tmp/r14-20261025/a-native-facts/water-author-api-r0.md)及[B渲染闭包](../tmp/r14-20261025/b-render-facts/water-author-render-closure-r0.md)保形成时设计，实际接线沿实施补订；原证不单独证明产品通过，功能结论以最终验收来源为准。

| 已闭事实 | 实施约束 |
|---|---|
| 5F0510深5/浅6，a3为CliffID lookup | 不造独立WaterID；按原完整ID首匹配/追加 |
| 三缓存为目标layer、ground低14、water raw／无水时Ground7 | 首次锚只采一次；后续stamp、取消/历史不能重采或换类型高 |
| 水段→ensure→size+2 plateau(sample=0)→cliff operation2(sample=0) | 保全部子阶段、访问/写/stamp/dirty与原随机；最终net回原不删除过程证据 |
| 5F0990本体仅135 on执行，5F0BB0之后仍第二次57FF60 | off不等于跳整尾；按原Primary chunk顺序重复访问共享边界 |
| 有flag水Z严格小于G或邻flag raw不同才清旗 | 相等边界、epsilon、先FST32的G与未额外FST水Z保持原落点 |
| 干点有邻水复制raw而不置旗，水Z严格高才q+1修层/stamp | 干角水字不能丢；恰128仍+1，clamp无净变化也可真实stamp |
| 57E6F0逐点湿层下限 | 普通cliff水域资格必须同步，不只补末尾writer |
| ensure0类型已存在即return；冷无flag不建类型 | 不能扫描最终flag推断中段Created，也不能暖全干冷重置 |

A/B已窄闭：三段作者内部没有water/shore模型build；ensure只建水定义/纹理，cliff的5806B0→5804E0只做display/type。5EF710/5F0EC0由完整build或后续dirty dispatcher调用。因此本批**不需要在作者CRT事务中加入C消费者回调**，也不每作者子段人为构造shore。作者先保原cliff variation随机；外层后resident/Tick再按真正Actions消费shore/PRE2随机。

冷reader的真index OR、低18目标覆盖与packed坐标已闭；完整Cliff头首匹配/缺行/追加和磁盘全头保存已闭。原完整外层头Undo、未写高槽的真实heap值未完全闭，分别采用下述明确V3头策略与逐位未知资格，不把未知补成确定值，也不以无界heap追踪作为开工前置。

## 3. 严格作者入口与来源

本批实现入口：`BrushTool=deep/shallow`，`Water{CliffID [4]byte}`，唯一映射原op5/6；复用Size=1..8、circle/square、RulesID和同一StrokeID/Sequence。Water体与Texture/Cliff/Ramp互斥，非水工具出现Water（含显式null）拒绝。

原Shift对plateau没有绕尾含义；水工具也不新增自定义Shift、水高或强度语义。原first只缓存锚，不等于sample-only或必定Noop。

深浅与普通cliff水尾分别由受信`TerrainWaterOriginDeepShallow/TerrainWaterOriginCliffTail`及原历史来源授予实际水字权限，后者Kind仍Topology；不能用`Plan!=nil`、Topology枚举、History bool或客户端bool授权。raw Height保既有干陆域，保留位/未知来源仍拒，memo/CAS/Noop优先级不变。

HTTP/MCP继续同一作者队列和严格解码；已有choices需能发现完整可达CliffID资源池，不能只枚举原头导致miss分支永不可调用。choices按当前完整头＋Master缺项给FromMaster、ExpectedAppendIndex、StoredType与ConsumedCliffID，不接受上传资源自证资格。

## 4. 一个外层事务与有序前缀

外层Stamp仍一次公共author revision、一次命令/历史语义。内部三段占用既有TerrainOrder连续区间，外层AfterOrder取末段；不三次复用同Order，不新增公网epoch，不伪装maintenance夹带作者。

A在写锁/共享CRT事务中产生完整候选：三缓存、原作者前缀、每段真实7B写/dirty/stamp及根键、Created ensure事件、CliffIDs头增量和最终net。失败整体Abort作者、头、随机与历史；公开delta仍有限，不能截断内部正文。头净追加即使点净零也形成一次作者revision；Created-only、最终点/头回原时公网revision不增、Receipt.Noop仍保非nil Plan与真实Order/运行变化信号，C不能提前丢ensure、typed绑定或新帧。

`TerrainPlan.StageCount/Stage`返回最多三个自有opaque子Plan，`PointChanges`仅为各段完整7B净证明，不能替代trace。外层`StagesKey`串联Before/After作者及Native/Surface/Blight/Layer/Schedule键、Created/catalog/头、Order与成本；子Plan仅能在该受信batch接纳，不放宽普通same-rev维护门。中段同点重访、后段回原和无7B净变化的真实stamp保留；历史只回放已存正文，不重跑水/plateau/cliff作者或重抽作者variation。

子阶段不等于一次真实shore构造。没有原构造的阶段只更新受信前缀/脏态；C/B只沿实际Actions建更退。下一Tick仍为GlobalStep旧参数→真实维护→water/shore/object pose→只读snapshot；draw/capture/retry不重进逻辑。

## 5. CliffID头、资源与保存

作者CliffIDs、完整冷资源universe与实际byte类型消费分域。WaterInfo.FullCliffIndex保int32与-1：首lookup失败整次早退，不能对-1投影后冒类型15；后段target layer无效才只略cliff。真实非负full index超过nibble也不提前截成另一个查找键。full15落哨兵，full16/17写类型0/1并消费旧头相应槽；新增头行未必形成新mesh，但原完整比较、随机与头保存不能省。

资源只采用一次有限、可验证的冷universe：预冷真正可达Master行/模型/纹理，逻辑头前缀候选借相同正文编译新TopologyCatalog；`CompileCliffPrefix`验证旧头前缀、universe和旧ModelID/来源不改义，经内部BrushBegin.CliffPrefix交A，首Stamp安装。`ResourceUniverseKey`排除逻辑CliffIDs头，旧CP/flight延寿；不另保逐append上传资源方案。已有ID先命中，不因Master缺行误当新append；坏潜在行不废原不消费它的合法干工具，目标水能力仍须其全部真实消费者准备齐。

Cliff头采用明确V3 sticky-prefix策略：成功append保留，取消/Undo/Redo只回点，失败候选不append；不声称原全部外层头Undo已证。独立Cliff palette key、原/已存头、Dirty、SaveAs快照及预算同时维护，纯头追加不伪造空point历史或清已有Redo。保存核完整标准W3E头/7B、selector3全WPM、DOO/其它非写成员及512B MPQ前缀；未知W3E尾部布局仍由既有严格门拒绝，不列支持或验收范围。

## 6. Dormant→Created与时基

已同B确认`InitialScene.WaterResources *TerrainWaterBinding`为私有完整预备目录；现`Water *WaterSource`仍只表示活动Created。构造binding不I/O、不抽随机、不激活；干图坏潜在资源不废合法干工具，新增水能力必须完整准备。

A在原ensure位置封可信BeforeCreated/AfterCreated及匹配catalog，C候选接纳后才激活；即使后尾最终清光flag，也保中段已创建事实。初始Created由Native.HasWaterFlag证明，确定flag即true；无确定flag但仍有未知时不能冒Dormant，而应typed未知拒该能力。GPU失败保已接纳作者、类型及待恢复尾。

Dormant只保宿主整数tick游标，phase不提前推进；ensure时初始化原相位，并沿同一逻辑帧增量接续，不从Open累计假phase、不因激活重设全局时基。暖Undo/取消后全干保Created/phase，CP也区分Dormant与Created全干。

候选报价必须使用AfterCreated的0/1类型、完整帧槽/phase/binding/首quad及新旧并存成本；不以当前nil水的0类型报价后偷建。B的Quote/Apply/Prepare签名保原，精确新增字段见运行API。

## 7. 低18冷域与可证性

必须分别保原盘7B、真迭代坐标、原运行slot/packed身份、writer低18目标；不能把最终写目标强改成外层XY。原冷reader的word1先OR真index，后取低18目标并复制28B；高index也可能改变water高位，不能只修热writer。水quad的XY必须来自实际record.packedXY，不能仍从dense layout猜坐标。

对已证写过的运行字段，按原冷顺序和覆盖完整重现；对原分配后未初始化/尚未闭写者的字段，保明确有效性与诊断，不以dense作者值或零填充代替原内存。未知是字段/访问域，不是整图大小开关；不得因W×H跨2^18就拒整图。

`water.NativePointView`用七DWORD与逐位`KnownMask`保身份，`Require/AuthorPoint/WriterID/PackedXY/Apply`只接纳实际required已知位，未知经copy/覆盖传播。完整7B Before、实际派生或保存所需字段未证时明确拒资格；原盘正文保全不等于Native运行投影均可序列化，禁止以disk或零补值重写W3E。未变原成员仍可原字节保全；未知原heap及后载入写者未完整1:1，不以产品error/小图通过消除此限制。

## 8. 所有权与实际接线

| owner | 本批必要范围 |
|---|---|
| A | editdoc的types/brush/水原核/普通cliff尾/Plan与Stage/头/历史/保存/预算，observe严格路由/MCP/choices；war3 water/cliff原核和低18冷投影 |
| B | render types/cliff_types、terrain/derived/schedule、水激活/quad/phase、cliff catalog/CP/tail与typed预算；版本PE/build/verify；不预设改水或PRE2 shader |
| C | sceneimport import/water/shore/cliff_catalog/cliff_topology、能力/政策/资源池；app队列/Plan桥/shore_runtime/water_clock/恢复/版本，独立fixture/audit/HTTP及当前文档 |

C已核必要既有路径：`internal/sceneimport/{import,water_resources,shore_resources,cliff_catalog,cliff_resources,cliff_topology,capabilities,terrain_policy,topology_policy}.go`与`internal/app/{controller,terrain_plan,terrain_changes,shore_runtime,water_clock,recovery}.go`。已登记新增sceneimport/native_runtime.go、cliff_universe.go，app/water_activation.go、cliff_catalog_view.go及三直接合同；cliff_budget.go、cliff_recovery.go、effect_frame.go/effect_resources.go为根批准必要路径。完整SHA/静态与逐名名单由owner READY记录，新增共享路径仍先报根。

## 9. 有限验收闭包

owner完成源码、合同、助手与语法后由根保存第一提交；根已按下列直接闭包集中验收，完整逐名来源见最终汇总。有效CPU/race各72主＝26新＋46直接旧，本轮各64主/98子通过、沿8个未变纯核原证，不冒最终整体重跑。

| 层 | 必需直接验证 |
|---|---|
| 原核/Document | deep/shallow三缓存/圆方/边界；三段顺序及相同net不同过程；135 on/off全尾；未置旗水字/相等与128边界/stamp无net；原子失败/预算/随机/取消/历史 |
| CliffID | 已有首匹配、重复、缺失真追加、full index/byte投影/特殊slot；头/来源/CP/保存冷开，不只已有ID |
| 低18 | 冷覆盖与热writer同体参考、真实位置/slot/ID分离、重复覆盖、字段有效性、局部别名反向闭包；不以小图替大图必要合同 |
| app/resources | 潜在失败不废干工具，首次ensure与最终flag分域；水clock/shore/CRT/阶段重试；暖全干/恢复/旧输入/冷资源上界 |
| render | 水字/旗净证严格反门，干角waterword影响quad；候选首型报价/资源/COW/旧flight，Dormant与Created CP及tail重放 |

GPU只设本阶段一个实际主：Dormant旧包→浅水首次真quad/shore→深水/必要cliff材质→暖Undo全干仍保类型→恢复/Redo，冻结独立输入/控点/容差。核实际Ref/Draw、Water/PRE2完成hash及旧包退休，不能只看CPU计数。

HTTP/MCP至少一张全干且缺目标CliffID的独立图，真实deep/shallow、两profile、连续/取消/Noop/CAS/历史/暖恢复；每次新帧核票据和完整作者/CliffIDs/WPM/shore，再唯一SaveAs、独立审计及同EXE新PID冷开。固定数学与真实无seed随机分层，不要求动态Undo回历史PNG字节。

不跑全仓、无关大矩阵、FPS或GUI地形编辑。root集中收齐失败，owner完整修复，再直接复验；修复与验收完成后第二提交，精确记录未重跑和未完成范围。

## 10. 当前状态

Stage、Cliff前缀、Dormant/Created与NativePointView沿[实施API补订](../tmp/r14-20261025/c-runtime-api/runtime-api-contract-r1-implementation.md)接通并已验。命令memo仍Replayed空delta/Terrain=nil，不重进Order/sequence/CRT/ensure；首次真实Noop运行Plan与既有CP/tail恢复分开。owner只做语法/格式，功能、构建和Git均由根集中执行；本计划、修复与验收随第二检查点保存，封存沿已测EXE同字节manifest，功能结论与完整目标未完成边界分别保留。

[独立输入/随机/审计r3](../tmp/r14-20261025/c-acceptance-fixture-r3/README.md)、[HTTP main/off r3](../tmp/r14-20261025/c-http-acceptance-r3/README.md)和[冷开r4](../tmp/r14-20261025/c-http-acceptance-r4/README.md)共同闭合，旧r0/r1/r2/r3失败均保持。完整标准W3E、全干缺CLgr、真实水/模型来源先冻结；首浅启动窗完整7B唯一匹配，第二deep在提交前以实际未截断ShoreMaintenance输入独立推全7B，保重复Actions/CRT。后半不冒独立整dispatcher oracle；动态材料tmp，静态UI输入/PNG/Save为bin。

唯一GPU按真实四尾上限完成5copy＋1实际旧无图包/3内部控点与五图查看。实际客户端main P00–P07为5图，冷开1图，独立off2图，共8图均根看过；on/off15Lower的raw地高解码值为−64/−97.5，不含cliff层/水型偏移。唯一Save及独立完整两头/7B/WPM/512前缀/其它成员审计、新PID同EXE冷开通过。全局未知heap、完整外层Undo、VIEW/cache/NaN V3桥、运行形变与完整目标仍据实保留限制。


实际构建为实现HEAD加已录dirty源，685项产品指纹`f5f27b8a7920b9e79097a7f594c3ea6c63cc075b4581ff5d576b09397f70f109`、2064编译选源，EXE SHA`64c69532685bbf2c3f238efab5cf504016efc702349e9e56d88e2d0170960ac6`；第二提交不代替编译来源。r0夹具前提、r1未知W3E尾拒绝、r2真实Upper/PN缺陷、r3仅冷开wx重名的原失败全部保留，分层见验收报告。

本轮据[50A3B0 getter订正](../tmp/r14-20261025/c-repair-r5/display-getter-facts-r0.md)修Upper空/首byte`_`回Ground，Ground同空为零，字面NOTH才标Nothing；55EDC0(0)返回−1，无append/纹理，B真实F消费不改。Deferred作者不抢PN，Plan/Surface/Doc Native同根严门保留；r2首Lower确已Apply8，失败是随后维护，不反写成未执行。实际黑区同ROI25937→0已闭合，不推广原生整帧1:1；新期望不改SLK、不退已有ID、不用got补金值。
