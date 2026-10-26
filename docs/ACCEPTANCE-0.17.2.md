# 0.17.2／R18 C-1 正向高度保暖WPM兼容行为有限验收报告

2026-10-27。**0.17.2通过的是V3正向高度保持暖WPM缓存、实际几何更新及恢复／保存链的有限兼容行为验收；原生terrain layer0等价尚未证明。** [最终核对](../tmp/r18-c1-root/coordination-r0/final-verification-r0.json)为ready：CPU按27＋2分批归并29主45子、race首次29主45子、HTTP四张真实新帧、两份保存及同EXE新PID首开均通过，根实际查看四图。其后[R19消费者事实纠错](R19-CALLBACK-DOMAIN-REVIEW.md)撤回“同步对象回调即原history层0即时刷新”的推论，不撤回实际结果。完整目标仍在进行，前版范围保[0.17.1](ACCEPTANCE-0.17.1.md)与[0.17.0](ACCEPTANCE-0.17.0.md)，R18未重跑R16大集合。

## 实际改动与构建来源

[正式计划](R18-C1-PLAN.md)及[实施冻结](../tmp/r18-c1-root/coordination-r0/implementation-freeze-r0.json)限定25路径、4包29主（7新／22直接旧）。受信正向高度沿内部HeightAuthor抑制本次即时地形pathing重算及延迟新增0x0008请求，保当前四层／计数、touched／diff／saved及最近实际WPM；几何／PN／bounds与scope照常推进，已有合法0x0008／0x8000和其它真实工作保留。raw Height与五高度工具沿原能力门；不改公开端点、冷绑定、保存架构、帧强门、渲染生产、历史Source／Trace／预算。Undo／Redo继续完整Build及真实维护M后按当时作者刷新。

计划＋实现检查点为 **`ef07aecbb5a4033073de44c6dae0d70ec1d76a2d`**。[实际产品构建](../tmp/r18-c1-root/product-build-r0/build-result.json)来自该提交加构建时三项dirty：`docs/PROTOCOL-AND-EVIDENCE.md`、`internal/app/terrain_changes_test.go`、`internal/editdoc/height_pathing_native_test.go`。[已测EXE](../bin/0.17.2/ef07aecbb5a4033073de44c6dae0d70ec1d76a2d/c1-product-r0/terrain-studio-kaiju-v3-0.17.2.exe)为20402176B，mtime UTC ticks `639286338265074196`，CLI／PE版本均0.17.2。后续提交不能替代这个真实来源；R18修复＋验收已保存为`e4e8daddc6e4cc9e5da3db16d2231db998df6b70`，本次R19事实纠错检查点另按Git日志记录。

R18验收形成时最终核对记录2103项生产选源以及冻结数据／工具的路径、大小、mtime保持，sourcePreserved=true。本次R19纠错另修topology.go一行说明性注释，文件大小／mtime因此变化；该历史元信息结论不冒当前全保持，旧EXE不重建，注释静态证据见[R19报告](R19-CALLBACK-DOMAIN-REVIEW.md)。两份测试维修分别纠正C既有Shoreline桥旧断言的漏写want，以及A本阶段新测试夹具的MPQ名称，不改生产；未因后续输入／HTTP工具维修重跑未受影响CPU或重建EXE。不计算文件hash。

## 根集中门

| 层 | 实际证据与结果 | 范围 |
|---|---|---|
| 类型编译 | [types r0](../tmp/r18-c1-root/types-r0/summary.json)四包、[维修types r1](../tmp/r18-c1-root/types-r1/summary.json)两包通过 | 直接相关包，不是整仓验证 |
| CPU | [最新归并](../tmp/r18-c1-root/coordination-r0/cpu-latest-union-r0.json)：29主／45子pass，0fail／0skip | 保[cpu r0](../tmp/r18-c1-root/cpu-r0/summary.json)原27个通过主，完整重置两个失败主及其5子终态后纳入[cpu r1](../tmp/r18-c1-root/cpu-r1/summary.json)复验；没有重新整跑29主 |
| race | [race r0](../tmp/r18-c1-root/race-r0/summary.json)：首次29主／45子pass，0fail／0skip，无DATA RACE | 相同四包精确集合，实际执行，无独立GPU矩阵 |
| 主HTTP | [main r2](../tmp/r18-c1-root/http-main-r2/result.json)：PID188096 completed，四图、Save2、完整历史链通过 | 真实V3／Vulkan，固定单场景与HTTP作者，不做GUI编辑或R16全量 |
| 新PID冷读 | [cold r0](../tmp/r18-c1-root/http-cold-r0/result.json)：PID205124 completed，真正新Doc第一次Open S0，Save0／PNG0 | 现V3冷策略回归，不冒KKWE冷加载顺序原证 |

CPU核独立四层、两组计数、PathingChunks与逐chunk执行键；HTTP核实际公开完整289×7、4096格selector3、Touched、Scope／Order与真实receipt。两层证据不互相冒领，未为验收新增getter。所有开发owner先完整实现和适用语法静态，再由根集中执行。

## 事前输入与四张实际图

最终唯一输入为[c1-input-r2 fixture](../bin/0.17.2/acceptance/c1-input-r2/fixture.json)，经[A资格源审r2](../tmp/r18-c1-a-r0/review-c-reference-r2.md)、[完整gold复审r1](../tmp/r18-c1-a-r0/review-c-gold-r1.json)、[输入冻结r1](../tmp/r18-c1-root/coordination-r0/input-freeze-r1.json)和[HTTP冻结r2](../tmp/r18-c1-root/coordination-r0/http-freeze-r2.json)后才运行。A复核全部11阶段的完整作者／四层／计数及保存／回放／PC，issues=[]。修新W3E配方仅撤下C自加未知尾，49点／832格／全部数值参考与旧输入相等；gold未从产品got回填。

场景为17×17点／64×64 WPM，无普通DOO、special或footprint。沿已封LSha原行：`float32(-0.7)×128=-89.5999984741211`，DeepLevelPathing=64；rawWater8512所得水面约-9.6，中心rawGround8128→8256即-16→16。一次合法size5 circle raise单stamp改变49点，中心跨水面；Ldrt／Lgrs保相同寻路属性。三shorevar=0是项目派生受控值，走既有合法zero-variants门，不是stock原值或新增原生结论。正常DNC与水纹理保留，setup pause，未用白色／Unshaded替代。

| 图 | 实际sample | 根逐图查看与数据 |
|---|---:|---|
| [H0](../bin/0.17.2/acceptance/c1-http-main-r2/http/H0.png) | 98 | 首Scope真正Ready后平坦泥土地表，完整初始作者／P0，touched=false |
| [H](../bin/0.17.2/acceptance/c1-http-main-r2/http/H.png) | 364 | 中心隆起，明暗与纹理投影变化；49点精确匹配，P0保持、touched=false |
| [HR](../bin/0.17.2/acceptance/c1-http-main-r2/http/HR.png) | 727 | 同Doc暖恢复保H1／P0；与H完整PNG正文直接bytes相等，仍是独立新sample／flight |
| [T](../bin/0.17.2/acceptance/c1-http-main-r2/http/T.png) | 1853 | 隆起保留，中心出现绿色纹理；净改一个作者点并即时刷新832格至P1 |

四图均1280×780，源参考中心投影位移7.4185904059px／ROI[520,286,760,494]；各图绑定Doc／revision、camera／environment／simulation、scene／view、device／flight及完成／Present。跨水面由源规则、作者数值和全WPM证明，图像单独确认可见隆起与纹理，**不声称可辨岸线或原机配对像素**。

真实worker的有界摘要按合计256项计：H49的Job.Delta完整、Pathing空、DeltaTruncated=false；T832格加作者／chunk合计超限，因此**Job.Delta=nil、DeltaTruncated=true**，不是有序前256。Stamp后／End前按该Job.Revision与活动Stroke读取全289点／4096格，独立核相对差集49／0和1／832。公开Brush只保StrokeID／NextSequence／Ended／Cancelled，Change按controller协议清空，不是第二份Delta。End后的终态、四历史在真实M后、Scope可见≥required与新帧强门全部保留。

## 两次保存、冷读与生命周期

| 结果 | 逻辑Written／完整正文 | 独立审计 |
|---|---|---|
| [S0](../bin/0.17.2/acceptance/c1-http-main-r2/S0.w3x) | 仅`war3map.w3e`，H1；磁盘原WPM D0不写且正文不变 | [audit-S0](../tmp/r18-c1-root/http-main-r2/audit-S0.json)passed，ByteChanged仅W3E |
| [S1](../bin/0.17.2/acceptance/c1-http-main-r2/S1.w3x) | `war3map.w3e`＋`war3map.wpm`，T1／P1 | [audit-S1](../tmp/r18-c1-root/http-main-r2/audit-S1.json)passed，ByteChanged W3E／WPM |

完整13成员、512B前缀、W3E／WPM头及正文、普通DOO／特殊尾、opaque成员和未写metadata保真；原包audit-original亦通过。已写attributes只核布局与未写字段保护，不声称独立CRC／MD5有效性。两份输出仅新bin副本，源包未改。

S0前不Undo，确保判别正向高度保暖P0及touched=false；S1后Undo texture／Undo height／Redo height／Redo texture，各步实际M后完整作者／selector3匹配独立期望，未恢复旧WPM快照。真正新PID205124首次Open S0得到H1、冷建PC=P1、touched=false，磁盘仍D0：这是当前V3冷绑定两域回归，不能把PC当暖P0或原盘D0，更不能外推原机冷顺序。

全部四个自启进程按原launch的真实handle／PID／创建FILETIME／image／OS及服务session核验后受控停止：[22312](../tmp/r18-c1-c-process-r0/stop/c1-main-stop-r0/summary.json)、[208276](../tmp/r18-c1-c-process-r0/stop/c1-main-stop-r1/summary.json)、[188096](../tmp/r18-c1-c-process-r0/stop/c1-main-stop-r2/summary.json)、[205124](../tmp/r18-c1-c-process-r0/stop/c1-cold-stop-r0/summary.json)。均identityMatched、serviceSessionVerified、terminatedByThisTool=true；不按PID单独补杀，不冒正常GUI Close／device-loss。

## 保留的失败与维修

1. [input-r0](../tmp/r18-c1-root/input-r0/generate.json)报NameCoverage=5：生成器以正斜杠名称Upsert。新构造统一canonical反斜杠并拒归一化碰撞，完整覆盖与未知成员保护未放宽；失败包保留。
2. [HTTP-main-r0](../tmp/r18-c1-root/http-main-r0/failure.json)只在Open拒绝：C编码器自行加22B `R18-C1-preserve-tail\x00\xff`，并非R14或用户原尾。0作者／0PNG／Save0，PID22312严格停止。按[canonical维修冻结](../tmp/r18-c1-root/coordination-r0/canonical-repair-freeze-r0.json)重建新canonical v11／7B／2072B／EOF0，既有R17实际2068B／EOF0仅作格式来源；原输入、R14和opaque原件均不删改。
3. [HTTP-main-r1](../tmp/r18-c1-root/http-main-r1/failure.json)已通过新canonical Open、H0图及49点高度Job.Delta，工具随后误要求Brush.Change重复Delta。controller主动清空Change，按真实元信息／空Change和权威Job.Delta修工具；当次1张基线图／0Save、笔画未End，PID208276严格停止，原件保留。
4. T“前256”假设仅在源码审查时纠正，**没有发生实际T失败**；worker前置合计上限会先整体去掉Delta，路由再限长不能恢复正文。最终采用nil／true加同版本活动全网格读取，未改输入／gold或降低门。
5. 重复NoRedirect、Driver方法错误归属和close资源所有权是**执行前静态源审发现**；完整修复并补结构AST守卫后才启动相应HTTP，不把它写成产品运行失败。一份既有旧断言与一份本阶段新测试夹具的首轮CPU失败及维修亦保原日志；只定向复验两个受影响主，没有把旧失败直接计为通过。

## 尚未闭合的范围

本批只验V3受信正向高度兼容行为。[R18回放附件r1](../tmp/r18-current-audit/root-coordination/session-r0/attached-history-review-r1.json)保8000→8100／8014门及同步调用事实；[R19补充](R19-CALLBACK-DOMAIN-REVIEW.md)已证明54A650直接消费对象桶并条件调用虚槽，不是地形细格循环。撤回“原history调用内层0刷新而V3延M”的已证差异及施工待办；完整虚调用副作用、现场类与60D7C0仍UNKNOWN，不能反称绝无WPM副作用。全water／special／ramp、原生layer0等价、GUI／正常Close／device-loss等未由此验成；本批未做独立GPU矩阵。

原机139／141实际值、VIEW-normal末端、逐帧1:1、其它材质位／factory、PREM及完整环境等总目标继续保留。原软件一手新采由用户提供；既有交付报告与附带汇编可按需复核并记录范围，取消的预检不恢复。数据需求保[既有入口](NATIVE-EVIDENCE-REQUEST-R17.md)，B-1仍为分域候选而未实施，不将其或动态缺证写成全部V3工作的统一阻塞。

R18修复＋验收检查点e4e8dad包含本报告及形成时九文档、一新一旧两份测试维修；上述真实结果和失败原件保持。本次消费者事实纠错、十文档与A的一行兼容策略注释静态验收另随同一检查点保存，具体提交见Git日志；没有重跑功能、改输入／gold／封存原件、计算文件hash或对外写入。
