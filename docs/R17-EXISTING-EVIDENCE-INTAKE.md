# R17 已有封存证据入账

2026-10-27 R22更新。当前有限已验仍[R21／0.17.3](ACCEPTANCE-0.17.3.md)；本页消费用户已交work37／25、24§7与work50现存资料，撤下“KKWE实际139／141尚须取证”等重复需求。完整来源、原始复核与矛盾裁决见[R22报告](R22-KKWE-DELIVERED-EVIDENCE.md)。早前22／n10的Game端点仍按该PE分域；R22不改产品／测试／版本或V3桥，不重新运行原机，不恢复取消预检。

## 已入账，不重复索取

下表“已封”指原报告记载的范围，未对原软件重新验证；各行引擎／后端／factory边界必须保留。

| 结论 | 适用引擎／后端 | 已封出处 | 当前可用于什么 | 还缺什么 |
|---|---|---|---|---|
| 139=AMBIENT、141=COLORVERTEX、143=NORMALIZENORMALS、145=DIFFUSEMATERIALSOURCE、147=AMBIENTMATERIALSOURCE；147不是167，167才是INDEXEDVERTEXBLENDENABLE | Game与KKWE各自枚举；写入分支另分域 | [21§3](../../../war3dll/work37_native_vs_kaiju_render/docs/21-V3丝带与取证分工-2026-10-26.md)、[Game n2§2.4](../../../war3dll/work44_v3_war3_readiness/notes/n2-war3-skinning-verdict.md)、[KKWE R3§4.3](../tmp/r3-20261023/b-research/facts-r1.md) | 修正状态号和字段解释，无需重推枚举 | 指定KKWE样本139=0／141=1及默认继承已交；未覆盖PE／factory不外推 |
| Game D3D9的145／147都随FVF是否带DIFFUSE同切：format0/2/4为MATERIAL，1/3/5为COLOR1；KKWE R3所封format分支另有同值规则 | Game.dll 1.27.0.52240 D3D9；KKWE指定PE／D3D8另域 | [n10§2.3](../../../war3dll/work37_native_vs_kaiju_render/notes/n10-r17-model-draw-endstate.md:84)、[R3§4.3](../tmp/r3-20261023/b-research/facts-r1.md) | 以22／n10更正早期材质来源条目；不重推六项FVF | KKWE实际FVF／状态／Material／灯样本已交；仍缺资源绑定、真实全VB／IB及未覆盖场景 |
| CPU刚性路径每顶点一字节索引选一个矩阵，权重1；该geoset组0矩阵数大于1走CPU，否则走唯一WORLD，无硬件palette。六项FVF为0x12／0x52／0x112／0x152／0x212／0x252，对应stride24/28/32/36/40/44，无XYZB；两槽是TEXTURE0/1，不是第二WORLD | Game.dll 1.27 D3D9／GL的已封路径；KKWE单／多组末端另由R3§5约束 | [Game n2§1/3/6](../../../war3dll/work44_v3_war3_readiness/notes/n2-war3-skinning-verdict.md)、[10§5](../../../war3dll/work37_native_vs_kaiju_render/docs/10-V3对比-2026-10-22.md)、[R3§5](../tmp/r3-20261023/b-research/facts-r1.md) | 算法／布局已有，只取场景实际选项。KKWE多组normal直接3×3，单组走WORLD及实际RS143末端 | 实际顶点／矩阵／有效scale和最终normal／驱动精度，不据Game表推全部KKWE factory |
| Game D3D9材质束具八槽SetLight／LightEnable端点，按dirty／缓存条件应用；0xCC为51，0xD4为53。KKWE已封灯链独立保留 | Game.dll 1.27 D3D9，不扩GL或KKWE factory | [22§3.1](../../../war3dll/work37_native_vs_kaiju_render/docs/22-R17静态回填与必须原机-2026-10-26.md)、[n10§3.1](../../../war3dll/work37_native_vs_kaiju_render/notes/n10-r17-model-draw-endstate.md:128)、[R3§5](../tmp/r3-20261023/b-research/facts-r1.md) | 灯应用端点已有，不再拿白材质或旧漏扫缩为无光；不要求重证Game是否有setter | Game DNC到通用八记录挂接仍未闭；KKWE有限灯0实值／顺序已交，不冒其它槽与完整环境 |
| PRE2提交36B顶点的normal为常量+Z；RIBB的20B源无normal流，交错器缺normal时默认+Z | Game.dll 1.27 D3D9的已封PRE2／RIBB端点 | [n10§5.3/5.4](../../../war3dll/work37_native_vs_kaiju_render/notes/n10-r17-model-draw-endstate.md:213)、[22§3.3](../../../war3dll/work37_native_vs_kaiju_render/docs/22-R17静态回填与必须原机-2026-10-26.md) | 明确VIEW正交转置为V3光照桥，不能当Game原生提交协议；不把Game端点套KKWE | KKWE的PRE2+Z及有限W/V/P／137／灯／RT已交；最终灯域须可区分lit输入，完整出生／RNG历史仍缺 |
| Terrain／Unit两独立DNC槽；21汇总水色链为深度LUT×全局水色×ObjectLUT后用Unit DNC | 按21汇总和10§6的Game／KKWE分域：Game CPU顶点色路径不等编辑器固定管线灯 | [21§3](../../../war3dll/work37_native_vs_kaiju_render/docs/21-V3丝带与取证分工-2026-10-26.md)、[10§6](../../../war3dll/work37_native_vs_kaiju_render/docs/10-V3对比-2026-10-22.md) | 接受已封两槽／水色定义，不再要求重推公式；本次未扩读更深引用 | 具体场景实际DNC样本／时刻、两槽值及同帧绑定，不能混用不同采样时刻 |
| Clear(N+1)在Present(N)之后；清TARGET和ZBUFFER，D16无stencil，所封present参数无MSAA；Interval=0是DEFAULT，不是IMMEDIATE | Game.dll 1.27 D3D9帧尾路径，不外推KKWE | [Game n3§1/2](../../../war3dll/work44_v3_war3_readiness/notes/n3-war3-frame-endpoints-identity.md)、[10§5纠错](../../../war3dll/work37_native_vs_kaiju_render/docs/10-V3对比-2026-10-22.md) | 帧尾函数和语义已有，不重证；不由DEFAULT断言现场等待时长 | KKWE实际D3D8／RT／MSAA／Present另见R22；不拿该样本覆盖Game实际运行 |
| 环境固定功能雾与战争迷雾mask／四组材质替换分域，所封代码未交叉 | Game.dll 1.27 D3D9／GL对应路径 | [Game n3§1/5](../../../war3dll/work44_v3_war3_readiness/notes/n3-war3-frame-endpoints-identity.md)、[21§3](../../../war3dll/work37_native_vs_kaiju_render/docs/21-V3丝带与取证分工-2026-10-26.md) | 接受两系统定义，不再笼统索取雾的重新分类 | KKWE有限场景／fog数据已交；其它更新点仍未封，Game与KKWE不互相覆盖 |

R21入账形成时只读22全文及n10的状态／灯／normal相关正文，未沿链接重新取原PE或扫描原软件；本轮R22另消费上列用户KKWE交付。Game引擎Gx通道在该报告界定范围内对139／141／146／148为零写入，不等运行有效值或所有第三方写者已穷尽；**该Game静态范围不采用未校核API默认值，也不把141断为FALSE**；KKWE指定样本的141=TRUE／146=COLOR2现已另有运行交付。22／n10的SetLight序号说明有自相矛盾，本次按32位4B表项只登记0xCC／51与0xD4／53，不跟抄错误序号，原报告封存不改。

R3§4.3只在其已封有限静态指令范围未见139／141写入，**不是现场0，也不是已穷尽所有写者**。21§3的WEGeoset `FVF=0x112/stride32B`同样只承接汇总所指路径，不能外推全部消费者。静态已知仍不等实际HRESULT、输入流数值、FX历史或同帧像素已验。

## 新入账的KKWE样本与冲突裁决

[work37／25后段](../../../war3dll/work37_native_vs_kaiju_render/docs/25-KKWE静态回答139-141与PRE2-2026-10-27.md)、[24新增§7](../../../war3dll/work37_native_vs_kaiju_render/docs/24-V3修复A1与入账-2026-10-27.md:101)和[work50覆盖表](../../../war3dll/work50_kkwe_launch_modes/docs/02-R17覆盖对照.md)已交指定WorldEditKKWE.exe／D3D8运行数据：139=0、141=1、146=2、148=0，145／147成对；FVF／stride、W/V/P、Material／灯0／调用顺序、同帧rawRT与Present、部分顶点／clock／资源信息均已有。不能再把这些大组整体列为缺证，也不把引擎零写入直接等同默认值证明；后段设备实测和静态写口分别支持各自结论。

- 25头表和n2早期“141默认FALSE／146默认MATERIAL”被后段141=TRUE／146=COLOR2更正；Game端点和KKWE实测按具体PE／后端分开。137由modeflag，捕获内与格式索引奇偶的相关不提升普遍因果。
- [n2的PRE2生产链](../../../war3dll/work50_kkwe_launch_modes/notes/n2-kkwe-pre2-view-normal.md)及样本给常量+Z；这只定normal生产／提交端点，不定最终WORLD／VIEW／Light联合域。现V3 VIEW桥仍是显式策略，本轮不改代码、不称已同构或新bug。
- 覆盖表把FVF82／28B黄色线归RIBB，与后段“yellow line”及静态RIBB fmt3=338／36B、源20B缺normal流冲突；不将黄色line当RIBB实测。索引3与编码338另分，实际82／274／338均为偶整数，不能混列。
- [n12](../../../war3dll/work50_kkwe_launch_modes/notes/n12-isolated-draw-pixels.md)给draw54的512×512／10levels与draw119的256×256／9levels，早期UI样本1level不能外推模型／粒子或全部纹理；本轮不重查产品mip实现。
- n12跳过其它DIP，仅是侵入式单draw贡献证据，与正常全帧／其它PID／其它frame分开；已交rawRT不是本轮V3配对像素验收。资源到draw、完整VB／IB、可区分lit FX及确需完整FX重放时的出生事件／RNG初态等未覆盖项按[R22报告](R22-KKWE-DELIVERED-EVIDENCE.md)收窄。

## 汇总与旧代码快照的边界

21是汇总，不是本轮新增原机验证。[work45 A](../../../war3dll/work45_v3_consistency_audit/A-渲染-地形域.md)与[work45 B](../../../war3dll/work45_v3_consistency_audit/B-渲染-模型帧结构域.md)审计对象均为V3 **0.12／e97ac19**；其“当前代码”只指形成时快照。R3文字中cofactor／无条件normalize／额外背面灯等旧V3源码描述也不能原样套当前版本，不据旧文自动宣称当前缺陷。

**A-1维修前源审（HEAD 78616c9）：B的[专项源审](../tmp/r17-existing-evidence-intake-b-r0/audit.md)确认当时代码差异仍在。** 该快照的`terrain.go:328`已保存tag，`:354–357`仍按chunk首组取Opaque，`frame.go:65–78`消费该blend；当时既有测试也锁了全palette1唯一组Opaque。R11修tag不等于修blend。B仅承接work45§2.3限定KKWE排序路径的record+4规则；work45旧行号过期，核心源码线索在这次维修前源审中未过期，因此不再沿用21形成时的“未复核”。那次C只入账该结论、不改产品、不重新采原机像素；[B READY](../tmp/r17-existing-evidence-intake-b-r0/ready-r0.json)给出该次只读范围，旧行号与限制不作为本批维修后的当前源码结论。

该已封KKWE排序规则为record+4等于0取mode0，否则取mode2，分组也须尊重档位。A-1现已按[有限计划](R17-A1-PLAN.md)完成修复并通过[0.17.1集中验收](ACCEPTANCE-0.17.1.md)：CPU／race各8主16子、120×64单scene单copy Vulkan五点、HTTP单stamp＋Undo两新帧及完整7B／WPM通过；上述维修前源审保形成时事实。当时C未重新采原机像素，不把V3有限通过写成原机配对已验；R22收到的用户图像也不自动形成V3配对通过。无需用户重证该已封规则；KKWE状态动态交付现已收到，完整场景与像素配对仅补R22列明的未覆盖项。

当前请求只保[尚未覆盖的输入及配对事实](NATIVE-EVIDENCE-REQUEST-R17.md)，不再重复已有状态／矩阵／灯／RT大组。原机gold在V3比较前冻结，不从V3 got回填；用户负责新取证，代理只消费指定已有交付。

## 2026-10-29附记：R37新增交付与KGRT候选分域

前10830B保形成时事实。本附记依据[根裁定](../tmp/native-render-next-audit-20261029/root/audit-decision-r0.json)与[具名交付范围](../tmp/native-render-next-audit-20261029/root/intake-scope-r0.json)入账，研究库时点为a96eefc6；没有修改外部原文、重采原机或运行产品。当前进度只见[施工顶部](CONSTRUCTION-PLAN.md#当前状态)，KGRT最小请求仅追加[既有需求页](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-29附记r37补交已收仅补game-kgrt两叶)。

### 正面已证与候选撤回

- [52回应](../../../war3dll/work37_native_vs_kaiju_render/docs/52-R37回应-撤回镜像与t反向.md)与[Hermite寄存器图](../../../war3dll/work37_native_vs_kaiju_render/evidence/r37/vector-hermite-register-map.txt)确认实际项为A.Value×b0、A.Out×b1、B.In×b2、B.Value×b3并逐f32累加；旧“左右镜像／t反向”说撤回，与R37既有实现一致，不据标题改产品。
- [53逐条确认](../../../war3dll/work37_native_vs_kaiju_render/docs/53-R37-A设计逐条确认.md)正面支持signed32 den为负时只加一次SEQS D、delta／den分别落f32及四mode。其第40行仅解释AD36的t=0；已有trace止AD2B且该附注未给完整AD36 mode处理，不能推出den0仍继续原mode。既有[77AAD0完整正文](../../../war3dll/work9_war3exe/game_dll/z11_idecomp_6f760000.txt:4313)在4313–4323行明确den0令v31(mode)=0、v32(t)=0，switch0复制左键。当前nodePair.step及三链／proof复制门正确，global_phase子已有合法den0覆盖；撤回这项候选，不改代码、不加新用例或缺证请求。
- 53末尾“Horner待证”已由同页§4与[horner-sse-path](../../../war3dll/work37_native_vs_kaiju_render/evidence/r37/horner-sse-path.txt)闭合：`0x6F7897F3..0x6F789817`的19行SSE运算／store给出逐步路径，`0x6F78981C`的fld只承担返回。它支持R37既有落点，不再索同一尾部正文。

这些是已交静态正文与当前合同的对照，不是新增原Game运行／配对像素验收。R37本轮的真实来源与限定功能门仍按[0.17.16报告](ACCEPTANCE-0.17.16.md)使用，不用本次维护替换0520产品／GPU／HTTP、33fd CPU／race或9292侧车来源。

### KGRT补充检索的范围与十个JSON候选

前回合结论只覆盖md／txt／asm七处命中，均为caller／digest／目录；不能把该格式范围写成穷尽所有原件。本次在54个work目录补查json／c／h／log得到十个JSON候选，根已按身份与完整性裁定，仍未取得两叶完整体。下表逐件说明，不把机器码字串当目标VA，不把KKWE或其它路径混作Game同地址证据。

| 准确既有路径 | 本次命中归属及可用范围 |
|---|---|
| `work9_war3exe/game_dll/z12_feat_all.json` | Game：789780／789B40／789C20的callee与六条head，具名条目$[281]／[297]／[302]，不是883CA0／883FA0完整体。 |
| `work9_war3exe/game_dll/z12_feat_0x6f78.json` | Game：同组caller／head候选，不以其callee列表代两叶正文。 |
| `work9_war3exe/game_dll/z11_feat_6f760000.json` | Game：$[961]为77AE30，.c[3]／[4]给两callee；h／tl／mc不是两叶完整ASM。 |
| `work9_war3exe/game_dll/dump_funcs.json` | Game：$[68329]／[68330]仅address／长度767或121／name目录。 |
| `work24_mip_audit/static-stage09.json` | `references[21].window.bytes`机器码hex误命中。 |
| `work25_ground_uv/stage13-kkwe.json` | `references[9].window.bytes`机器码hex误命中，另属KKWE。 |
| `work25_ground_uv/stage03-kkwe.json` | `candidates[4].window.bytes`机器码hex误命中，另属KKWE。 |
| `work20_water_oracle/water-original-disassembly.json` | `fragments[30].bytes`机器码hex误命中，归属WorldEditKKWE。 |
| `work16_terrain_render/model-depth-offset-round33-01/numeric-static01.json` | `windows[1].rawBytes`机器码hex误命中。 |
| `work16_terrain_render/depth-ground-round32-01/depth-static05.json` | `windows[0].rawBytes`机器码hex误命中。 |

上述十件的完整外部路径、大小／mtime和时点已列在具名交付范围，直接复用，不为这次维护再扫外仓。后六项仅是跨机器码字节的目标字串，既不是目标地址／函数名称，也不是指向目标的call。

Game `0x6F77AE30`完整体、mode0复制／mode3 identity已交，mode1／2调用`0x6F883CA0`／`0x6F883FA0`。剩余仅这两完整体及其实际必要ABI／比较／符号／短分支／插值归一化、舍入与常数／直接callee，不重复77AE30、九体、后端、Horner或已交大组。不先改ratio、不以vec3代KGRT，也不因此授产品。

M18用户明确尚未交，不重问，不作KGRT、局部算术或整个目标的共同前置；其它Game渲染继续按各自已有资料独立审计。此次只是既有两台账的日期维护，不新建请求页、平行进度、产品轮次、版本、API或预算。完整目标active，KKWE阶段未启动；R37功能过而清理拒绝未闭的既有状态保持。

## 2026-10-29续记：R38完整旋转交付与语义分域

前15858B完整前缀保形成时事实，旧“两叶未交”请求由本日期更新解决。[入账事实](../tmp/r38-game-node-rotation-20261029/root/intake-r0.json)与[同字节冻结](../tmp/r38-game-node-rotation-20261029/root/received-freeze-r0.json)记录研究库6990a40d、54—58五报告和五附件；不是再用目录／callee冒完整体。883CA0为767B、883FA0为121B，完整ABI、分支、常数和store已经正面收到，不再重复索取。原十JSON候选及早期格式范围仍保历史，不把它们重写成曾有正文。

### 实际节点主链与另一调用域

[77B560原正文](../tmp/r38-game-node-rotation-20261029/root/consumer-snapshot-r0/0x6F77B560.json)的code字段18—23／40—41行给先identity，以node+32旋转轨道、每节点cache+12采样tuple及输出位置调77AE30，有值才调1AAC70；[77AE30全文](../tmp/r38-game-node-rotation-20261029/root/consumer-snapshot-r0/z11_idecomp_6f760000.txt:4344)给单键／mode0复制、signed den负差只补一次当前SEQS跨度、den0强制mode0／t0，mode1直接883CA0、mode2直接883FA0、多键mode3保identity。因此完整KGRT可在已准入V3选键边界内闭合，不只改半个ratio。

56—58的D460→D180与E4F0 record+0x1C／固定(.5,.5,0)、C730 R/S/T和C4F0 shared+56/+60／84B描述符／40B步进／48B目标，应与实际参数和目录一并分域；该布局可对照现centered TXAN，不能按“节点矩阵”标题替换实际节点装配主链的PIVT／父PIVT路径。本轮不改TXAN、不加0.5节点枢轴。140B记录来自shared+0x18与currentSEQ byte+0x58，是SEQS而非GLBS；ctx[5]是global-sequence选择，不按“实例覆盖”错名推生命周期。

### 算法、CRT和矩阵精度各按证据层级

[两叶附件](../tmp/r38-game-node-rotation-20261029/root/received-r0/kgrt-quaternion-slerp-squad.txt)支持先signed dot阈值再处理负号、COMISS unordered分支、nlerp逐f32归一、slerp的abs radicand／epsilon与sin store、SQUAD切线和三次叶顺序。有限qA=qB=(0,0,1,1)多键非step时新归一为非零3f3504f3、旧仍1；有限Max／±Max双键可生成内部NaN。它们是合法源差异，不新增单位或幅值门，NaN不冻原机payload。

[CRT兼容源审](../tmp/r38-game-node-rotation-20261029/root/ciatan2-source-review-r0.json)把先fld S再fld absDot与Wine FPU桥的ST1第一参数／ST0第二参数对应，推断为atan2(S,absDot)；微软官文只证x86专用约定，不给该ST顺序，不是acos或无出处的参数交换；公开兼容推断不冒原机MSVCR120末位／FP控制字。1AAC70现仅新增公式摘要，不是完整逐store证据；三处真实V3调用仍用classicQuaternion48，原有限矩阵／normal兼容政策不因代数相同重写。此精度边界不是重新索整矩阵或CRT／PE的前置。

[根裁定](../tmp/r38-game-node-rotation-20261029/root/design-review-r0.json)与[R38计划](R38-GAME-NODE-ROTATION-PLAN.md)据此界定同Node1的完整KGRT核、proof与三消费者／内部IEEE，以及v2 FullKey／N(source)隔离；没有新Domain／State／DTO。只有正式文档获授，尚无本轮产品、正式gold或功能通过；旧R37实际来源、失败和清理拒绝保持。M18仍是用户明确未交的独立cursor边界，不再提问，也不作本轮或全项目共同阻断；其它Game域独立继续，完整目标active，KKWE未启动。

## 2026-10-29续记：R39 GEOS完整排序键与TXAN、天气分域入账

前19310B完整前缀保持形成时事实。[根原文接收](../tmp/r39-game-geos-sort-key-20261029/root/native-intake-r0.json)绑定研究库6990a40d及本轮九件核心原文，完整旧前缀另已封存；此次只消费既有文本／JSON与当前源码，不新原机、PE、IDA、hash或配对像素取证。裁定见[根最终设计审定](../tmp/r39-game-geos-sort-key-20261029/root/design-review-r0.json)，动态阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

### TXAN补充：撤回D070未交，剩余两linear短体

[初审](../tmp/native-render-gap-audit-20261029-r1/a/txan-module-review-r0.md)与[原事实](../tmp/native-render-gap-audit-20261029-r1/a/txan-review-facts-r0.json)不覆盖；按[窄检索r1](../tmp/native-render-gap-audit-20261029-r1/a/txan-narrow-dedup-r1.json)日期纠正：旧项目 terrain-studio/tmp/models-stage2/evidence/runtime-flags-search-6f77d070.json 的 $.result.code 已有Game 77D070完整反编译体。它按78A1B0结果作den，非零执行f32(delta)/f32(den)，den0令mode0／t0；mode0从key+4复制12B，mode1／2／3分别交789BF0／789B10／789A60。地址／七个callee与work9目录相符，文件本身不提供新的PE身份验证。撤回“D070分派／零分母／ratio交接未闭”，不能追改原r0为曾已收到。

只余789BF0的38B wrapper及7895C0的114B三轴linear叶，实际参数／寄存器与逐f32乘加／store仍只有head，最小请求只追加[既有需求页](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-29续记r39-geos候选与txan最小两体天气输入边界)，根已异步排队，不重复D070、R38两叶、九体／loader或整后端。KTAR同非unit qZ的新旧差异不等于完整TXAN模块已可交付；可信内部特殊UV与GPU消费政策仍须完整设计，不沿节点clip外推。Compact48列表示与通常行矩阵的转写更正按r1保留，不改算法结论。

### 天气补充：正面正文与Game生产输入分开

[天气审计](../tmp/native-render-gap-audit-20261029-r1/b/weather-gap-audit-r0.md)及[事实](../tmp/native-render-gap-audit-20261029-r1/b/weather-gap-facts-r0.json)确认已有Game区域创建／分格／类别复用／各流播种、实际资源／模拟／顺序draw原文和旧项目有限验证；旧结果不移作V3通过。V3当前W3I WeatherID及WeatherDefinition解析存在但无生产消费者，W3R／天气模拟和独立draw未接线，是源码层真实缺口。

具体Game输入尚未闭：1DA650→76D8E0→7453F0支持所见创建桥，脚本接口名到注册指针及指定地图实际调用未由现原文证明；746150记录流不证明读W3R，76E960环境读取不证明W3I天气字段触发，编辑器区域路径6FFBF0不能替换Game生产链。创建顺序影响同格同类ID、各流种子和透明draw，不能任定文件顺序。完整区域／资源／数值／draw正文按已收使用，不重复索大组；单W3I或W3I先／W3R后静态文件预览只是未授V3策略，不替Game一致目标，不在R39授天气模块或脚本。

### GEOS补充：完整源到draw候选与身份纠错

[GEOS审计](../tmp/native-render-gap-audit-20261029-r1/c/ordinary-geos-sort-audit-r0.md)及[事实](../tmp/native-render-gap-audit-20261029-r1/c/facts-r0.json)闭合主extent六分量、13B940逐f32中点直接store，1375C0@13761A–137637以GEOS+10C／实例WORLD+64／priority+120和kind0调用；1AA530逐乘加WORLD、137AF0逐f32差／平方及(y²+x²)+z²写24B，现V3旧double数值不同。合法finite主extent同号大数能生成±Inf源中心，NaN只在后续WORLD派生，不能把它当raw非finite或坏顶点。

z05_bulk的COMISS→SETNB支持当前compare24同priority ordered≥为−1、unordered为＋1，原相等−1／CRT及138210 kind0 whole-GEOS真实消费者已存在；旧“AABB中心稳定排序”不能覆盖当前代码。普通和派生共producer、各表前10000、层／primitive／Runs到Vulkan draw均有现源码闭包，未因此新增运行通过或原机像素结论。跨域不同FullKey物理共槽的推断撤回：逻辑paired不放松sameModelDefinitions完整键，不造不可达防御或拆FX物理槽。

[R39合同](R39-GAME-GEOS-SORT-KEY-PLAN.md)据此冻结私有finite-source中心、Game完整数值核和M2完整定义／逻辑source／cache传播；S1／N2tag、ClassicABI1／Legacy键、SharedKey／RuntimeSource／FX物理保持。ParseABI2和7n仅按实际源解析与Quote组件证据层使用，不冒全域物理峰值或完整1:1。共享parser的近似fallback警告没有真实fallback，应准确更正文案，Legacy消费资格不变。

M18明确尚未交，不重问，也不作为本轮／全项目共同blocked；PREM／Fog／KGAC无新研究不重复同条件大搜。R38／R37已封计划、实际来源、失败与被拒清理保持；本日期入账不是产品验收，完整Game渲染目标active，KKWE真实编辑未启动。

## 2026-10-29续记：59篇与TXAN两linear叶已收后的缺项更正

前24295B完整历史前缀保持。[根接收事实](../tmp/r39-game-geos-sort-key-20261029/root/txan-next-intake-r0.json)绑定研究库8dc91d666a884e13a09ad1802ec87226c81ae2d2（前时点6990a40d）：新增[59篇](../tmp/r39-game-geos-sort-key-20261029/root/txan-next-intake-r0/work37_native_vs_kaiju_render/docs/59-R39-KTAT-KTAS三轴linear.md)5128B及[789BF0／7895C0完整附件](../tmp/r39-game-geos-sort-key-20261029/root/txan-next-intake-r0/work37_native_vs_kaiju_render/evidence/r39/ktat-ktas-linear-789bf0-7895c0.txt)6513B已同字节接收，包含38B wrapper与114B三轴linear正文。根已只读Git查收该提交；补核代理未运行Git，均未新跑原PE／IDA／原软件或文件hash。

[补充r2正文](../tmp/native-render-gap-audit-20261029-r1/a/txan-supplement-r2.md)与[事实](../tmp/native-render-gap-audit-20261029-r1/a/txan-supplement-facts-r2.json)据新两体及已收D070／cubic／KTAR／RST闭合当前界定的TXAN算术输入：key+4真实值与t／out交接，s=F(1−t)，out[i]=F(F(A[i]*s)+F(B[i]*t))；仅写三分量12B，不写out+0xC，无clamp／mod／normalize／finite过滤。不能改成FMA或A+(B−A)*t；789720另一caller不替TXAN比例。r1已撤D070未交，现在再撤r1所余两叶算法缺证，旧r0／r1原件不回填。

当前外部算法缺项为空，足够进入完整设计；这不等于产品对齐。只读源审确认旧TXAN pair比例、vector double重写式及旧rotation仍不同，已有±0.5中心与R→S→T顺序不能再报缺失。三个全finite独立推导区分linear乘加、先分子分母f32比例和KTAR归一姿态，未执行新产品／测试或生成raw／gold，更未取得新配对PNG。

下一步内部完整设计必须同步可信UV IEEE消费、pair／Equivalent／publication proof、matrix／digest／上传正文／恢复身份；现world／clip安全门不证明非有限UV采样政策。矩阵全store末位、原机FP／NaN payload及更大TXAN tuple历史仍按各自声明保未证，不能把它们混成当前算术修正的共同外部阻断，也不新增carry State或整资源链。

[R39排序限定验收](ACCEPTANCE-0.17.18.md)及本轮清理已闭其范围，TXAN尚未实现／验收；天气Game生产输入、M18及其它域继续原分域边界。M18用户尚未补交，不重问；完整目标fullGoalComplete=false，KKWE未启动，当前状态只见[施工顶部](CONSTRUCTION-PLAN.md#当前状态)。

## 2026-10-29 R40续记：已收TXAN与实际右槽的合同归并

前26805B完整历史前缀保持。59篇及两linear完整体的研究提交8dc91d666a884e13a09ad1802ec87226c81ae2d2、大小和接收范围沿[根既有入账](../tmp/r39-game-geos-sort-key-20261029/root/txan-next-intake-r0.json)，补充r2的linear逐f32结论不变；TXAN外部算法缺项为0，不再请求这些正文。根既有只读Git接收与本轮代理只消费已封资料分开，不新增原PE／IDA／原软件或文件hash取证。

[根实际槽复核](../tmp/r40-game-txan-20261029/root/design-source-review-r0.json)补明R35先push B+4再push B+0x10，实际arg0=B.In、arg4=B.Value，var14／var10／varC／var8依次为b0／b1／b2／b3；故四项为A.Value／A.Out／B.In／B.Value，现nodeVector无需数学修补。R40 GPU的特殊P5据此固定前三槽Max、B.Value=−Max；原候选符号不入正式gold。该更正不是对旧冻结oracle回填。

[最终设计审定](../tmp/r40-game-txan-20261029/root/design-review-r0.json)与[R40正式合同](R40-GAME-TXAN-PLAN.md)把已收算法接到既有MaterialDomain1、逐轨proof、M3包M2 material键及原S1／N2；同raw物理FX不拆，新HTTP raw变化则摘要自然重建。Game可信派生IEEE／大finite UV进入现shader，不新增域、State、API、clamp或shader；当前实际stage1采样关闭，不能把两48B上传冒成双stage TXAN。特殊或超未知设备cap像素无确定gold，GPU有限2×2、HTTP4×4及公开Layer0／真实Layer1分别承证。

本附记仅归并已收事实、右槽解释与内部消费政策，不授实现或运行；状态只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。原机FP／NaN载荷、矩阵全store末位、较大tuple历史与配对像素不冒已证，天气Game生产输入保原未闭边界。M18尚未补交，不重问、不阻断TXAN；完整War3渲染与KKWE目标按原范围推进。

## 2026-10-29 R40 r2更正：区分HTTP双层与minimal层号

前28736B完整前缀保持。[C独立逐层事实](../tmp/r40-game-txan-20261029/c/cpu-failure-review-r2.json)由既有R39／R40冻结raw解出三份76B MTLS0均LAYS2，每层28B、无KMTA/KMTF，原全局0/1的alpha1/0。MTLS1副本仅改首层TextureID2／TAID0，新增全局2/3，故HTTP可见见证为Layer2、3隐藏，Classic共4层，RIBB仍消费MTLS0原2层。mixed无PRE2而有RIBB，Ready才两者都有；+508原raw、数学bits、TGA颜色与26成员均不需更改。

[根合审](../tmp/r40-game-txan-20261029/root/cpu-failure-audit-review-r2.json)据此将新pub资格更正为真实RIBB-only及publication_layer2，default新测试使用slot5单24B kind0入口后再核继承；CPU／GPU独立minimal Layer1与已过C测试不全局改号。前附记的Layer1仅按这些真实minimal输入使用，公开Layer0不冒HTTP Layer2数值。新r1候选及原结论／新结论／影响范围见[R40日期更正](R40-GAME-TXAN-PLAN.md#2026-10-29首cpu失败后的夹具与实际层id更正)，[完整29件r0保护索引](../tmp/r40-game-txan-20261029/root/historical-inputs-complete-before-r2.json)保原失败、工具、期望及facts。

本更正依据已交原wire与现源消费，不是新原机取证或产品通过；不将内部资格误判转成新的外部算法缺项，TXAN当前界定外部算法缺项仍0。M18不重问、不作前置，原机FP／特殊UV像素／完整1:1及天气Game创建输入保原分域；状态只见[施工顶部](CONSTRUCTION-PLAN.md#当前状态)。


## 2026-10-29 R41续记：KP2V两真实消费者与已收历史闭合

前30318B完整前缀保持。[根候选审定](../tmp/r41-game-pre2-visibility-20261029/root/candidate-review-r0.json)及[A源审](../tmp/r41-game-pre2-visibility-20261029/a/design-r0.json)核77EC10→77D350→77A720／19F190、826DC0实际Value/In/Out槽与local/global查找历史；合法Hermite中点Game+.5对旧−.125改变continuous门，mixed单键不应套F no-write。当前只据这些已交原文设计KP2V，不把七其它属性中转链自动当本轮完整实现授权，也不新增PE／IDA／原软件或文件hash取证。

[根完整设计裁定](../tmp/r41-game-pre2-visibility-20261029/root/design-review-r0.json)与[R41正式合同](R41-GAME-PRE2-VISIBILITY-PLAN.md)固定独立VisibilityDomain0/1、两Publish入口与真实preF/hint、Game派生IEEE仅>0布尔、PV1最外一次及同raw物理FX共享。Legacy0原key/hash流、既有clock及GEOS ScalarState分域；publication只承域不复制PRE2私有hint，源finite门不扩大。HTTP原171B物理体整保，26成员／8作者及原保存审计骨架复用；本文是资料归并与审定合同，不是本轮功能通过。

当前KP2V设计所需77D350／19F190及lookup／编译槽正文已收，不为此重索整套PRE2或CAnim；M18尚未补交不重问、不共同阻断。原机FP／配对像素、七其它属性剩余链及天气Game创建输入继续各自边界；完整Goal active、KKWE未启动，实施／验收只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 2026-10-29 R42续记：KRVS既交调用链与冷010消费资格

前31875B完整旧前缀保持。[根合审](../tmp/r42-game-ribb-visibility-20261029/root/design-review-r0.json)依据[A执行链](../tmp/r42-game-ribb-visibility-20261029/a/design-r1.json)入账77F9D0→77A940、789EB0、local/global历史与775990编译链。KRVS source+0x14C来自360B记录和其余五轨穷尽互认，属于布局推理，不冒新增原PE实测。合法Hermite中点Game+.5／旧−.125和单键先lookup后F门no-write已足以形成完整候选；R41 KP2V单键每pose复制的合同保原，不混用。

[R42审定合同](R42-GAME-RIBB-VISIBILITY-PLAN.md)只显式RibbonVisibilityDomain0/1、四有效载体与RV1最外一次；同raw物理FX／canonical共享。合法RIBB恒full，无公开首冷F1反例，六cache0／Clone reset及ring六LE64保持，不为未交M18造sentinel或初始化机制。K按逐emitter compiledCount计，原wallet一次预扣；其它五属性不自动扩授。

[A冷快照源审](../tmp/r42-game-ribb-visibility-20261029/a/design-cold-r2.json)和C宿主链核现V3合法010已构造mixed却未pose，PRE2／RIBB两render门都需闭合。SnapshotForRender仅省pristine冷正文、默认完整Snapshot保原，真省才72+8N包既有Digest；这是当前V3消费资格修复，不反推原Game拥有该API或历史保存机制。

本附记只归并既交资料与审定合同，没有新增原机／PE／IDA／hash或产品验收。KRVS当前算法链不重索整套RIBB；M18尚未交不重问、不共同前置，原机FP／配对像素、其它五RIBB／七PRE2属性及天气Game创建输入仍按各域未证边界。完整Goal active、KKWE未启动，状态只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。


## 2026-10-29 R43续记：KRHA／KRHB／KRAL既交链与普通kind4限定

前33644B完整旧前缀保持。[根候选审定](../tmp/r43-game-ribb-scalars-20261029/root/candidate-review-r0.json)、[R42后继源审](../tmp/r42-game-ribb-visibility-20261029/a/next-native-gap-audit-r0.json)及[A完整设计](../tmp/r43-game-ribb-scalars-20261029/a/design-r0.json)归并已交77F9D0→77F8B0两height独立写门、77F7A0 alpha caller、77A940／77A720选点/值叶及19C0D0／19C120／19C0F0真实setter。83B440 tag和775990→7862E0／786300／7862A0的头/唯一callee特征，与780570／784EA0字段复制报告按各自层级采用；三段27B完整正文仍不冒逐条ABI机器码已闭。旧effects-stage2误名按JSON实际result.address/code辨认，代理没有新跑原PE／IDA／原软件或文件hash。

合法finite Hermite中点Game3/8与旧1实际进入上下沿及alpha96/255，已足以审定本轮受限完整模块。已交774930／774A60／776010默认kind4、flags&4转kind1并降最高linear；本域只普通kind4，不从Target／Node／SourceVersion猜未知loader char，也不扩flags&4 profile或kind0。R34裸表与旧报告文字冲突时保已封原字节/实参槽，不据后者改裸表。KRVS仍独立默认1，KRCO/KRTX未随三个scalar自动授修。

[根消费者裁定](../tmp/r43-game-ribb-scalars-20261029/root/consumer-boundary-decision-r0.json)明确：KRAL仅实际write按q=f32(f32(v*255)+.5)，q finite [0,2^32)截断low8，域外typed Unsupported/Abort；这不是原Game异常ftoui全域实证。Node0仅新ScalarGame＋flags3＋world后ready＋非finiteheight在该node ReadTick前受控拒绝，Node1 IEEE／hidden旧尾保原。失败不回滚已提交作者或先行globalStep，旧图不标新revision。

[R43正式合同](R43-GAME-RIBB-SCALARS-PLAN.md)固定独立Scalar域四有效carrier、RS1在RV/PV外一次、同raw物理共享、现wallet报价与真实ordinary/derived/混合、作者/恢复/保存冷开链；纸面合同不冒本轮功能。M18尚未补交不重问、不共同前置；完整ftoui异常、三短compiler全文、KRCO/KRTX余链、原机FP/配对像素及天气Game创建输入仍按各域边界。完整Goal active，KKWE未启动，状态只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。


## 2026-10-29 R43新交付更正：限定M18已收与后继候选分域

前35934B完整前缀（包括此前R43追加）保持。依据[新交付根裁定](../tmp/r43-game-ribb-scalars-20261029/root/new-delivery-decision-r0.json)、[根Git索引](../tmp/r43-game-ribb-scalars-20261029/root/war3dll-git-intake-r0.json)及[逐文件历史](../tmp/r43-game-ribb-scalars-20261029/root/war3dll-file-history-r0.json)，研究HEAD现e5e513ba6e0ea4e242b356e466b83beb4c91a03f；8dc91d6宽起点至该HEAD累计395提交／241文本，原394／240和14工作区文本索引保原。根与A/B/D只读核143行来源metadata、319旧保护无差；e5e较已审605a新增的三路径仅V3复述／入口，没有新原机证据。其沿旧草稿复述“M18未交”不能反向覆盖本更正；C未运行Git，均未新跑原PE／IDA／原软件或文件hash。

原“普通type0/3 M18尚未补交”的状态现更正：788B20新增元素清9 DWORD＋WORD（明确范围见既有docs80/89，由93/94映射接上）、93/94元素映射、788710→788810→8210/8270→7781C0 clone链、选择性复制跳过+0x20及reset保数组清F均已收，足以进入限定TRS持久hint设计。这不等于40B记录全部清零，compiled TrackSlot未初始化padding或80B结果记录也不能替代该状态。当前V3仍无持久节点cursor，产品实现及非单调历史验收未做；不能把实现未做再记为用户外部未交，不再索用户，也不作R43前置。此结论不外推全部M18类型已闭。

KRTX新增静态可达候选：234/238/241给786320→780AF0硬compiled interp0、784E70按word复制，77F970→77D290→77CF60→19C500→19ADE0已闭UV消费。合法纯RIBB、keys0/2、values1/2、Frame1、SEQ0..2、Rows1/Columns4、raw mode1/gid−1时，原机compiled0取slot1/v0=1/4，V3保mode1的空叶取slot0/v0=0。旧R42后继“非零mode空叶故无差异”的总括只按编译资格收窄，低层空叶事实保持；原审计／计划／报告不改，本候选另轮设计，不生成raw/test/GPU或扩大R43。

PREM 775850→785D30 compiled槽及775B60→786040 ID注册补齐源到编译对象；AddWeatherEffect名字／签名→1DA650→76D8E0→7453F0正证已收，撤销名字到pointer小缺项。199E10完整getter及默认1已收，不重索、不称RNG。所选PREM Path同实例factory/runtime/draw/释放、Game天气创建／启用条件及顺序、Fog上游／动态FoW、局部灯／附件与lit FX实际draw空间仍分域保留。D3D8灯端点与137/139/141分域已收；dirty材料只按工作区层入账。

176/193系数、261锁Z恒NaN、283四表／40B和48B实参及根列其余冲突只登记，不据相冲文字改产品或覆盖原表。受影响现行页仅[R43计划新交付更正](R43-GAME-RIBB-SCALARS-PLAN.md#12-2026-10-29新交付复核与范围更正)、[施工顶部](CONSTRUCTION-PLAN.md#当前状态)与[请求台账本次更正](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-29-r43新交付更正撤销已闭小缺项与限定m18外部未交状态)。R43仍只KRHA/KRHB/KRAL普通kind4、40路径、33主100直接子／四包7组／133terminal及唯一486点GPU；当前仅文档待根复审，尚无实施或功能授权。完整Goal active，KKWE未启动。

## 2026-10-29 R44续记：KRTX编译、写门与UV证据分域

前39163B完整历史前缀保持。[根边界裁定](../tmp/r44-game-ribb-krtx-20261029/root/consumer-boundary-decision-r0.json)、[A纯核审计](../tmp/r44-game-ribb-krtx-20261029/a/design-audit-r0.json)与[B渲染审计](../tmp/r44-game-ribb-krtx-20261029/b/design-audit-r0.json)仅归并已交资料和现源静态候选；根已核A/B共73行metadata、60个唯一源，没有新功能执行。研究HEAD为b19b9186bbf8b452596fa2fa037870a3f9677e49，相对已采e5e513ba6e0ea4e242b356e466b83beb4c91a03f仅一提交、两份说明文本（work37入口与V2/V3对照），不是独立原机复算。历史395提交／241文本／14工作区索引保原统计范围，不推算当前宽总数。

KRTX是原DWORD32图集slot，不是几何WORD16：775990／786320进入780AF0强制compiled interpolation 0，784E70按原DWORD写键；77F970经77D290／77CF60，只在返回write时调用19C500。缺席或compiled0及单键F1均不能因局部temp初始化为0就推成每pose清0。合法raw mode1双键在当前V3整数空叶得到word0，而原compiled0选择left得到word1，是可达静态差异；尚未实施或产生独立expected。

已收19B0E0／19ADE0完整反编译及19C520完整218条SSE指令；age计算先乘vStep、再乘invLife、最后加base。可以在现V3 unitRect合同内设计相应精度适配，但13E9A0传入的0x6F95D430四float矩形原bits在已查交付中仍未见。前一R43新交付续记所称“原机v0=1/4”现明确收窄为已知slot1在V3 unitRect下的推演，不证明原Game矩形等于unitRect或全DWORD像素一致；原文不改。

[有界既有交付检索](../tmp/r44-game-ribb-krtx-20261029/root/existing-evidence-search-r0.json)中，根的限定Git检索仅命中ec70特征目录，不冒全历史穷举。[请求台账](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-29-r44-krtx限定精确待证)只增两项KRTX精确待证：整数reader正文及原矩形16B裸值或既有交付路径，不重索已交编译器、dispatcher、setter或UV正文。两项不作全项目共同阻断；普通type0/3的M18资料已足以设计，V3持久cursor实现与非单调历史尚未施工，不再索用户。完整Goal active、KKWE未启动；当前阶段见[施工顶部](CONSTRUCTION-PLAN.md#当前状态)。


## 2026-10-29晚间 R44 KRTX补证已收与后继边界

前41493B完整历史前缀保持，并已先冻结到本轮c/r17-before-append-r0。按[根晚间补授](../tmp/r44-game-ribb-krtx-20261029/root/late-intake-maintenance-grant-r0.json)，固定接收窗口b19b9186bbf8b452596fa2fa037870a3f9677e49..8d70fa01ca84c5e48a36ae710f37d42437b8b28d，共24提交／30文本（25增5改），不追后续HEAD。此前[零增量接收](../tmp/r44-game-ribb-krtx-20261029/root/research-delivery-delta-r2.json)及其更早统计保持形成时范围；晚间结论由根及A／Terra只读核交付取得，C仅消费已封裁定，不另查Git或新跑PE／IDA／原软件／文件hash。

撤回上一R44续记中两项“待用户补交”状态。c4fac1d4的work37_native_vs_kaiju_render/evidence/r44/krtx-int-readers-and-rect.txt已给83A360／83BAB0／83B970逐条全文，正常路径无interp分支、按count×8读整数键；原生raw2／3的8B wire不再缺reader正文。95D430的16B裸值已交为(0,0,1,1)，DWORD bit字为00000000／00000000／3F800000／3F800000；附件的0000803F是小端字节展示误标，不能作为f32 bit字或继续列helper常数UNKNOWN。三体、矩形及已交UV/helper不再重索。

新证据暴露native raw2／3每键8B与V3当前typed16B的后继parser设计差异，转内部只读完整模块设计，不改、不重验[R44 raw1已验范围](ACCEPTANCE-0.17.23.md)。原unitRect推演现有了裸矩形常数的静态支撑，仍不冒原机配对像素、全DWORD或任意矩形颜色等价；原计划、原失败及历史结论不回写。当前两项请求撤项见[同日晚间请求更正](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-29晚间-r44撤销两项krtx外证待交状态)。

其它有用增量按证据层入账，不照抄“全闭”：PREM七槽新增仅证源读取／加载，不补齐同实例runtime／draw全链；普通type0／3 M18已有资料，继续不重索。局部灯已到D3DLIGHT9端点，对象桥未闭；附件只到加载／名称校验，位置消费者未闭。FoW span与环境雾分域，天气具体创建条件／顺序仍各自未闭。C4／C8仅作限定语义／精度佐证，不扩大R43异常alpha／height域。

材质308的错表已由0e5fb9f的309撤回；309新表与当前V3 model_pages既有blend／alphaRef相符，不据旧表列产品必修。310的20B推论与其自身伪码实际比较24B不符，也不列必修bug。上述静态材料不自动授权新字段、GUI、reader改动或功能矩阵。

下一步先审native整数wire差异的内部完整模块设计，随后可进入普通type0／3持久hint限定设计；产品实现及非单调历史仍未做。完整Goal active，KKWE未启动，当前只说明维护，不授R45实施；状态只见[施工顶部](CONSTRUCTION-PLAN.md#当前状态)。


同一固定窗口的补核与原字节来源见[30条文本快照](../tmp/r44-game-ribb-krtx-20261029/root/late-delivery-snapshot-r0/manifest.json)：根以git show 8d70fa01:路径保全原字节，窗口24提交／30文本（25增5改）；复核为提交标题／路径、专题关键段及对应更正，不是活动工作区全文审计。298／299与当前native_track_windows一致，不改R43／R44；306把第三DWORD／+14标为nkeys是命名冲突，该处应为seqId／globalSeq，不能照表改代码。305的分量化区间方向写反，当前ribbon_scalar有限q的两次f32、截断low8合同保持，不扩异常域。

## 2026-10-30 R65后说明：已交事实与当前断口归并

以上历史原文保持。本次仅消费[参数后继](../tmp/native-render-next-20261030/a-pre2-parameters/next-after-r65-r0.md)、[环境桥](../tmp/native-render-next-20261030/d-environment-bridge/candidate-r0.md)、[附件](../tmp/native-render-next-20261030/e-attachment-render/candidate-r0.md)、[标量／cursor](../tmp/native-render-next-20261030/a-scalar-cursor/candidate-r0.md)四份有界报告，具体补项归并到[同日需求附记](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-30-r65后说明当前具体补项与已闭撤项)，不另立台账或授产品。

- **PRE2已实现与缺叶分开。** R63—R65六公共参数已实施；连续数量转换已有p2ftouiLow32，不能仍按R54形成时的signed p2trunc记现状。Rate的两处无序Jcc、pool／Squirt转换及RGB九处异常LowByte仍按具体调用点待补；整数32／64位宽不是RGB独立缺项。R65速度局部项目math.Sin／Cos选择保持，原两libm末位／特殊返回／FP／payload边界不升级为完整CRT共同前置。
- **环境已有下游，不重索设备大组。** 普通GEOS已有灯／雾开关、冻结uniform和真实shader／draw消费者；setter／requested五参／八灯端点已交。326篇给Gx雾表前三项0／1／2→LINEAR(3)／EXP(1)／EXP2(2)，紧邻0x6FB66D64为像素雾许可，故本页及原请求的邻接六DWORD“六模式”解释按此更正，旧文不改。仍缺实际Game producer到requested／enable、日时到Terrain／Unit DNC采样及实际36B灯记录／同draw的连接。
- **附件295基址解释更正。** 13C570中v17=record+164，故v17+284读的是record+448的AttachmentID；Storm_506检查record+164的Path，不能改述为节点名字查重或record+284索引。已交非空Path分支调用12A3C0并把返回挂入LINKUNIQUE，只证该行为；其ABI／Path参数／返回对象归属，以及ATCH→type2／77DAA0→同一子实例world→draw仍未闭，不能据295标题或“C7已闭”推成子模型已创建绘制。
- **普通scalar／节点cursor已完成。** [R36](R36-LOCAL-SCALAR-CURSOR-PLAN.md)已实现local scalar left；[R46／0.17.25验收](ACCEPTANCE-0.17.25.md)已完成普通BONE／HELP type0／3 TRS持久hint、共同pose及限定消费／暖冷闭环。本页R43／R44的“尚未施工”只保形成时历史，不再作为当前请求；不外推其它M18类型、CLID或任意低层状态。

[根交付范围记录](../tmp/native-render-next-20261030/root/research-intake-r0.json)只界定所读新增汇总与具名材料，不能把汇总标题当作上述缺叶的新正文；有界未见不等于全库未交或全项目已无可实现项。本次无Go／功能／产品／原机取证，旧验收不由后来的外部清理回填，完整目标active、KKWE未启动。

## 2026-10-30 R66新交付：Rate与构造RGB缺叶已收

按[冻结接收记录](../tmp/r66-native-pre2-rate-rgb-20261030/root/received-facts-r0.json)，研究d65a432cf21df4b0b5b83968a225e29c4232a263已交[328 Rate](../tmp/r66-native-pre2-rate-rgb-20261030/root/received-r0/328-R65-PRE2-Rate与burst资格.md)与[329 RGB](../tmp/r66-native-pre2-rate-rgb-20261030/root/received-r0/329-R65-PRE2构造RGB九site.md)。328内标题仍为326，按准确路径识别，不与既交Gx雾326混同；以上历史原文保持，本次仅追加新到与更正。

**Rate具名三叶已收。** 77F408／77F460为COMISS＋JBE，NaN／非正写+0；19F206两次mulss各落f32后调用ftoui3、只消费EAX，19DA32同callee／19DA3E消费低EAX，前置为原density返回的x87乘后一次f32 store。low32有效域为[-2^63,2^63)，signed64截断后取EAX，不能把所有负有限或≥2^32统称0。根核原caller更正328§2末总结：**新采样>0才读19D7D0旧+A8，旧±0且compiled+1A4 Squirt非0才置20**，不是“新rate==0触发”。+1A4的reader／writer及+AC寿命源已闭，不称未完成计数或新增等待。

**RGB九site异常LowByte与桥已收。** 329给F(src*255)→CVTTSS2SI→AL，有效signed32域[-2^31,2^31)，NaN／±Inf／域外integer-indefinite低byte0；无+0.5、不饱和，三alpha仍byte直读。三色经13E609／13E624交1A1270两段；它不同于19C0F0的+0.5／ftoui3 setter。R59／R60已有下游stage与构造合同，不因329末节旧“待查”重索布局／draw链。

相应当前等待在[本次请求撤项](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-30-r66新交付rate与构造rgb缺叶已收)解除；[R66计划](R66-NATIVE-PRE2-RATE-RGB-PLAN.md)按完整模块另行审定，不把报告级原事实当实现／功能通过。原libm／FP、R47／R52、环境／附件等独立边界保持，不回填R65已封报告／计划或旧验收，阶段只见施工顶部。

329表项的f32解释另按[A最终稿](../tmp/r66-native-pre2-rate-rgb-20261030/a/plan-r0.md)更正：2147483647先存f32即+2^31，AL为0而非FF；最大有效正f32为4effffff／AL80，−2^31仍在有效域、低byte也0。静态有限负Rate／−0构造+0已有13E213／13E21E／13E220／13E22B→19EF00／19EF08正证；nil／compiled0及F1无写保持该构造或前值，不回退raw或制造burst。以上不改冻结报告原文。

## 2026-10-30 R66后新交付：环境与附件分域

以上历史原文保持。本次环境部分按根采用的[新交付r1](../tmp/native-render-next-20261030/d-environment-bridge/new-delivery-r1.md)归并，研究形成时为305139eb；只记所列材料的静态事实，不冒产品或同帧像素已验。

| 已收范围 | 正面事实与解释边界 |
|---|---|
| [331五键](../../../war3dll/work37_native_vs_kaiju_render/docs/331-R65-Game环境前半TerrainZFog五键.md) | 36EB20／40／60／80／A0已读TerrainZFog的Color／Density／End／Start／Style；DefaultZFog为另一同形设置节。getter端点已收，名称与字段同义不能替代caller数据流，也不能自动把节归为W3I、war3mapMisc.txt或UI/MiscData.txt。 |
| [332双模型](../../../war3dll/work37_native_vs_kaiju_render/docs/332-R65两槽即DNC双模型与36B记录.md)／[334三槽](../../../war3dll/work37_native_vs_kaiju_render/docs/334-R65三槽族与Sky槽.md) | SetDayNightModels为两个string参数(SS)V，366F10建立Unit／Terrain两槽、注册回调并传seq=4；Sky另槽。seq4只是实际调用实参，不能擅解为文件SEQS[4]；双模型不证明设备只有两灯，既有八灯／36B记录合同保持。 |
| [333回调骨架](../../../war3dll/work37_native_vs_kaiju_render/docs/333-R65-DNC采样即节律标量加vec3.md)／[335日时控制](../../../war3dll/work37_native_vs_kaiju_render/docs/335-R65日时权威值写入路径.md) | 标量／vec3回调、通用clamp与SuspendTimeOfDay／SetTimeOfDayScale入口已收，撤“没有Game日时写入口”等笼统状态；回调输出含义、时基及LIGHT到实际灯记录setter仍须直接连接，不用模型Playback时钟代替。 |
| [336同draw](../../../war3dll/work37_native_vs_kaiju_render/docs/336-R65普通GEOS同draw收尾.md)／[339](../../../war3dll/work37_native_vs_kaiju_render/docs/339-R65几何到draw的桥与两处偏移冲突.md)／[340更正](../../../war3dll/work37_native_vs_kaiju_render/docs/340-两处偏移冲突全解与336修正.md) | 同函数先ApplyDeviceMaterial后DIP已闭；按340定案+71C为BaseVertexIndex、+70C为StartIndex、+6D8为IB，339旧冲突不再沿用。不再索同draw／设备灯雾大组，也不据此制造现Vulkan索引必修。 |

[已交35EFB0完整父体](../../../war3dll/work44_v3_war3_readiness/ida/n3-frame-tail-chain.txt)已正面调用36C390，不再索该父调用。当前独立雾只优先补36C390或同族实际分支怎样把五值及同作用域enable送Gx虚槽36／0E5140，并闭实际来源／覆盖；DNC时基／回调→LIGHT→36B记录setter桥独立保留，不阻该静态雾模块。具名剩余连接见[同日请求](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-30-r66后新交付环境与附件分域)，有界未见不等于全库未交。

**附件新到与旧泛称更正。** 按根采用的[附件r1 §2／3／6](../tmp/native-render-next-20261030/e-attachment-render/new-delivery-r1.md)，非空Path→13C570逐ATCH局部关联HMODEL已收：Path为record+164，AttachmentID在+448，HMODEL写本次LINKUNIQUE+8，另1A0E00返回入本次8B项。342已纠正12A3C0唯一显式栈参为CStatus*，不能再写char* Path；模型标识的寄存器／上下文通道另按E1。337已闭ATCH源→运行type2；既交91→96已明type2状态+0x28为hint三元组、+0x34为KATV float输出，撤“只有矩阵、无scalar副作用”的泛称，不再索该采样器。

343／341的sprite持HMODEL及通用序列块是已收机制和DNC／Sky用例，不能固化ATCH必sprite、继承父clock或初态seq4。348通用GEOS→device draw、349两级0..255 alpha、351同用途材质合并／分流、352矩阵层非颜色、355三参数槽非三色的最终更正均收，不重索整组，不拿材质旁支未知字段阻附件。348示意图仍不能代替同一child的附件专属矩阵连接。

附件只保[请求页E1—E3](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-30-r66后新交付环境与附件分域)：Path实际选源到逐ATCH HMODEL的运行child；同child初始化／clock与已交KATV输出消费者；父对象world已参与的Attachment本帧矩阵从已知槽reader到该child root／palette／顶点及自身GEOS。child为sprite或内嵌CModel依正证定，不索“官方world名称”或全部hidden／clock大组。

本次研究时点采用根报告的305139eb35b11c15be8cf46cf382aa954379c540，只消费上述具名文本及两r1有界静态结论；它们尚未形成可独立可见、可直接授予产品的子模块，不预授新R号／版本。具体未见不等于全库／全历史未交，已有交付指出准确路径即可；R66封存验收与实际产品保持，完整目标active、KKWE未启动。

## 2026-10-30 恢复接续：356至367增量入账

历史前缀保持。新资料按两批冻结：[356—362接收事实](../tmp/native-render-next-20261030/root/resumed-delivery-facts-r0.json)的研究入口为5bfecb53442c27dfa4e2ec4865874bacffa2ee1d，362初收时未提交；[363—367接收事实](../tmp/native-render-next-20261030/root/resumed-delivery-facts-r1.json)的研究入口为0f606936205ef7ec6352b2861c21abc5e979a13e，不回填首次来源。以下采用根审的具名增量，不表示已审研究全库或产品已验。

| 已收增量 | 采用的事实与必要更正 |
|---|---|
| 环境356 | 按[环境r2](../tmp/native-render-next-20261030/d-environment-bridge/new-delivery-r2.md)，36C390五键经18EBC0／18ED90／18ED50以准确指针／整型／float实参写入191320所建雾属性容器（CFrame+0x334），再由0A25B0注册FOGNODE、mask7。撤本体／35EFB0父call未交请求；属性容器不等于dev requested，mask7不等于fog enable。 |
| DNC357 | 已新增0CC650选取caller→0E3410／0E33F0设备写包装；DNC LIGHT结果到该条目生产／选域仍未闭。前8 scalar DWORD解释与旧整36B摘要冲突，不能按一条寻址或数量认灯；连续DWORD假设下第8起点为0x248、第9为0x24C，撤246／248末址解释，不改既有八灯。 |
| 附件358／359 | 按[附件r2](../tmp/native-render-next-20261030/e-attachment-render/new-delivery-r2.md)，139060全局48B槽及两级读地址、186A90通用sprite选源ABI／零源不加载已收；这些端点不等于13C570逐ATCH的实际child绑定，也不证明写侧W与读侧R、槽k与b+s在同child相同。 |
| 附件360归属 | 77F9D0→77F7A0→19C0F0早已在本账R17原条目164／175归RIBB KRVS／KRAL caller、tag与编译链；116B恰同Light缓存大小不能定case6为Light或接type2 KATV。排除另case不等于找到type2 status+0x34的同child消费者。 |
| 361／362采样 | 按[公共sampler r1](../tmp/native-render-next-20261030/a-pre2-parameters/new-sampler-delivery-r1.md)，77A940四栈参依次为descriptor（owner／data）、三DWORD cursor、默认值地址、唯一value out；789EB0形参顺序为cursor／descriptor，返回实际count。外壳先count>1插值，<=1才F门；789EB0的F0仅初始化cursor，789830在if外，F1仍定位。现sampleParameter已对应，不采纳“禁全部动画”“两个value输出”或“ctx分时复用”。 |
| 363—366再核 | 按[公共sampler r2](../tmp/native-render-next-20261030/a-pre2-parameters/new-sampler-delivery-r2.md)，三元组／两定位器已在现pair实现；366两数组读取已见旧n5:82，索引为track.globalSeqId，不改成local SEQ或341时长。实际槽相位、ref2的既有GLBS回退、负分母补当前SEQ跨度分别保持；789960保fallback前键指针，现pair先存delta正确，不据示意式按最终left重算。没有新增可达PRE2差异或writer／动态dump请求。 |

运行owner解引用后的current-sequence BYTE、源节点DWORD+0x58→run+B1、运行记录80B拷贝起点分属不同宿主／producer，不能按相同偏移或140B大小合并。367为总述，未新增FOGNODE消费或同child连接，不采用“全部闭合5／6”“静态已尽／必须新原机动态”的泛化。

剩余只沿[同日精确请求](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-30-恢复接续356至367增量入账)：实际FOGNODE消费到Gx五值／enable及所选来源必要覆盖、独立DNC条目桥、附件E1—E3同实例值传递；不再索已交本体／父call、采样器或通用设备大组。当前不授产品、新R号／版本或测试；完整目标已恢复active但未完成，KKWE未启动，实际产品仍见施工表。

## 2026-10-30 work9既存雾链：具名消账与最后两叶

1828fed保存的历史前缀保持。本次只追加根采用的[A具名雾链](../tmp/native-render-next-20261030/d-environment-bridge/new-fog-entry-search-r0.md)、[C输入source](../tmp/native-render-next-20261030/c-environment-source/source-candidate-r0.md)与[B条件消费者](../tmp/native-render-next-20261030/b-environment-render/candidate-r0.md)结论；work9为既存交付正文，不是原机新取证。

| 新闭范围 | 实际事实及撤项 |
|---|---|
| FOGNODE遍历与阶段 | 0A2800／0A1400遍历雾链，按`(a2 & node[3]) == a3`选节点；0A2270／0A2300在真实阶段传0,0，因此匹配全部已有雾节点。1914D0／191300完整跳板分别调fog对象slot4／slot3，注册mask7仍非设备enable。不再泛索consumer或CFrame父流程。 |
| 类型与设备出口 | 191320→1904F0的HFOG／CFog工厂族及964ADC具名CFog类型已收；0E3370→0E50F0、0E3390→Gx虚槽36完整出口已收。候选1911A0／191560的head、callee与真实xref不冒完整body，类型已知也不代替slot3／4表项。 |
| 输入getter与覆盖入口 | 02A2F0／02A380先查CMiscCustom双槽键命中，再走Hprofile fallback，局部缺键初值0；022420／0222D0已建campaign／map容器，02A260按四int低byte打包。撤这些接口未交泛称，但文件表实参与胜出TerrainZFog来源尚不能由V3现misc合并／W3I字段或五个文件名共存反推。 |

静态雾现只保[同日两条具体叶](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-30-work9既存雾链具名消账与最后两叶)，不重复索上述端点／父流程。DNC、附件原同身份请求独立保持，不作静态雾共同前置；有界未闭不等于全库／全历史未交。

B现顶点雾能消费常规有限参数，TABLE／VERTEX完整分支与GPU见证仍为条件方案；设备实际cap不作source共同前置。若后续确改受雾shader家族，GLSL与嵌入SPV须按实际依赖同步，blight SPV语义身份沿现机制自然变化；本次不改shader、不建表／gold或新版本。三owner静态候选完成但尚不足授完整产品，目标active、完整原生视觉未完成，KKWE未启动。

## 2026-10-30 368至369自动雾来源与CFog闭合

历史前缀保持。研究`31cd4a07dbbe662fd6d6b116ac5451cdc8cc0dd4`的新368／369两文与四份转储已[冻结接收](../tmp/native-render-next-20261030/root/received-368-369-r0/delivery-facts-r0.json)，根采用[A原生自动雾合同](../tmp/native-render-next-20261030/d-environment-bridge/native-auto-fog-contract-r0.md)。原work9“source与CFog最后两叶”已具体闭合，不再列等交；[R67限定验收](ACCEPTANCE-0.17.41.md)仍是显示输入与消费者，自动source产品尚未接入。

| 已闭连接 | 实际合同与必要更正 |
|---|---|
| 四层逐键source | map `war3mapMisc.txt`→campaign `war3campaignMisc.txt`→独立`Units/MiscGame.txt`→基础PROFILE；基础四文件依次为`Units/MiscData.txt`、`UI/MiscData.txt`、`UI/MiscUI.txt`、`UI/SoundInfo/MiscData.txt`。每键独立命中，高层缺键才下选；Color同一个获胜键取完整ARGB，不逐通道拼层。 |
| 参数转换 | 四个Color int各取低byte后拼ARGB，设备雾只混RGB。Style是`cdq/idiv 3`有符号余数，非负余数0／1／2对应Linear／Exp／Exp2；负余数可为−1／−2，撤“任意Style总落0..2”。Start／End／Density沿已交float读取，不把Style直接强转项目FogMode。 |
| CFog实际draw | 964ADC slot3／4确为1911A0／191560，Push保存并提交五值、Pop还原；0E3390→Gx slot36及材质应用、pass1／2／4共用世界CFog已闭。mask7是选择掩码，enable另按requested／抑制位1及NoFog，不等于Lighting或mask7。 |
| 默认与W3I | `6FB66D64`明确初值1，368“默认0／Vertex”无据；R67零值Vertex保为项目政策。W3I fog块是WE／序列化数据，未接Game CFog，不作Game自动雾来源，也不按其flag推enable。 |

唯一source余缺为基础四文件**同键不同值**时`6F1897F0`实际赋值／替换分支及其必要callee；装载顺序不证明merge胜出。它不阻五键由上层给齐、基础唯一或重复同值的合法链，不新增冲突拒绝门或全设置／解析器前置，见[收窄请求](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-30-368至369自动雾来源与cfog闭合)。完整DNC／附件及原机视觉边界保持，不由本次新证外推完成；完整目标active，KKWE未启动。

## 2026-10-30 R68自动雾来源限定验收

上述形成时“自动source尚未接入”保持历史。[R68／0.17.42](ACCEPTANCE-0.17.42.md)现已实施普通独立w3x的七候选逐键来源、四int32 ARGB低byte与Style有符号余数合法映射，冷构造接现EnvironmentFog；W3I fog块不参与Game来源，显示override／暖恢复／Save不写原fog／新PID重建已走真实公开链。正式产品为d4200eb，CPU／race每模式按原7pass＋R8／R9修复短集归并9，不将夹具修订回填首过。

[实际原文](../tmp/r68-native-terrain-fog-source-20261030/root/source-input-r0/result.json)六份存在、campaign缺失，仅UI/MiscData（Game War3Patch.mpq）含目标五键；[独立预期](../tmp/r68-native-terrain-fog-source-20261030/root/native-fog-expected-r0.json)为Linear／Table、3000／5000／0.5／黑色，真实初始与冷开均匹配。该资产范围无base4目标键冲突，不再为它索胜出规则；任意同键不同值仍按项目mergeINI后载覆盖，原生分支未证。

自动Table对应默认设置且支持TABLE／WFOG的配置，公共零值Vertex不变，不概括所有旧设备或注册表覆盖。外层campaign容器／JASS、完整DNC／附件与原机视觉仍独立；renderer／shader未改，R67三图20点保.41／5027410来源。本批不追加新取证组，精确余缺沿[原请求](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-30-r68自动雾来源限定验收)，完整目标active、KKWE未启动。

## 2026-10-30 DNC标准域与天气生命周期消账

保历史前缀，采用[A DNC r1](../tmp/native-render-next-20261030/d-environment-bridge/dnc-consumer-contract-r1.md)与[B当前消费r1](../tmp/native-render-next-20261030/b-environment-render/candidate-r1.md)的具名结论，不将报告标题或V3路由当原机采样。

| 已闭内容 | 更正及撤项 |
|---|---|
| DNC两槽／标准pass | 206／+338=Terrain，207／+33C=Unit；332标签写反。标准未强制group3的地表group1／普通模型group2及185450→1331D0→0CC610逐灯enable已闭，与当前V3资源域一致，不构成整体换槽bug。 |
| 实际GxuLight容器 | 0CC450创建44B条目并注册BBA154指针数组，0CC530移末项补洞；0CC650取同条目指针选择并提交设备，不能再把前8 DWORD解释为8个scalar影响值。设备36B记录／八灯保持。 |
| 实际查询caller | 地形块位置与13A510普通项经1AA530取位置后调用0CC650的正文已交；不再泛索标准域、注册容器、位置caller或设备setter。 |

仍需同DNC回调输出怎样成为该HMODEL实际采样帧／值，再生产同LIGHT条目的完整字段；77EFE0／77F250／77F1D0等head／callee不冒完整body。Cliff／Water／FX原生独立选域、强制group3和完整时基各自保未证，不由标准两域外推，也不设为已闭自动雾共同前置。具体收窄见[同日请求](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-30-dnc标准域与天气生命周期消账)；本次不授产品／时钟／接口或新验证组。

天气按[完整复审](../tmp/native-render-next-20261030/e-weather-game-source/weather-game-source-review-r0.md)和[实际事实](../tmp/native-render-next-20261030/e-weather-game-source/weather-game-source-facts-r0.json)消账：

| 已收天气链 | 必要纠错与范围 |
|---|---|
| Add／初始状态／区域Enable | 1DA650→76D8E0→7453F0名字、实参／返回已交；区域+40=0、19EF20(0)初始disabled，以及746F30／746EE0传播完整，不再索整组Add／setter。区域未激活时存在reset alive分支，不泛称disable永不清alive。 |
| 帧／模拟／draw | 745840→19F190／19F390／19F360的epsilon、0x40防重复、0x80抑出生及dt clamp0..0.5已交，资源／模拟独立draw、reset／析构／整网格重建也已交。199E10完整getter默认1不是RNG，不重索。 |
| 区域Remove | 旧native-weather-manager-submit-candidate.json的request／address误写7469B0，但name／code实际为746910完整体，与work9独立172B／四callee互认；逐覆盖格退出、末记录交换填洞顶层已收，不能称整个Remove未交。 |

特定地图Native调用时间／参数／返回句柄关系与顺序属于运行输入，不是算法缺失；没有现成producer／API不单独否决显式有序Native消费者。它是有价值的条件方向，当前未授产品因同句柄Enable／Remove及共享类别／记录退休四叶未齐，不用W3I先／W3R后查看器政策代Game。docs60由零直接xref与单loader未见推“全PE无W3I路径”的排他结论撤回，只保具名范围内未见；不恢复原PE检索。四叶见同日请求，不扩大为完整天气组或原机像素；本次产品写集空，完整目标active、KKWE未启动。

## 2026-10-30 后继筛选与二三成员组平均

上一维护已保存01915884，历史前缀保持。根采用[B有界筛选r2](../tmp/native-render-next-20261030/b-environment-render/candidate-r2.md)与[C资源／实例筛选r3](../tmp/native-render-next-20261030/c-next-candidate-r3.md)，裁定见[根审原件](../tmp/native-render-next-20261030/root/next-candidate-review-r3.json)：当前未授新产品，不能把“当前无producer／API”单独当原生算法缺失，也不由此宣称全项目无可实施项。

Game N≥4矩阵组已R62完成。work37／128对12E200的报告级N2平均／N3常数加权算法已收；当前N2仍用double中间量，N3仍以double作a+c+b后乘冻结f32常数0x3eaaaaaa，再写f32。是否与原生有差异，取决于两个原特化分支实际加乘顺序／宽度、中间store及常数语义，不能从摘要表达式推定，也不把所有原生规则一律升级为逐条ASM前置。

根补查work9 z05_profiles/part_11.txt:757–765只见8条head；work37 evidence／ida、work44 ida及work9具名读集未得两分支完整运算正文，是有界结论而非全库绝对未交。只补[同日精确叶](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-30-后继筛选与二三成员组平均)的已交语义文字或指令定位；B条件数值线索不作gold或合法可见draw证明。DNC／天气／附件原请求保持不复制，本次无新状态／API／测试或版本，实际产品仍.42／d420，完整目标active、KKWE未启动。

## 2026-10-30 370新交付与R69二三成员组

研究`8d70d8ca680b19f37ef0aeae97baf91e6f4cf70c`的[370与三组原始转储](../tmp/r69-native-render-bridge-20261030/root/received-and-scope-r0.json)已收，旧前缀保形成时范围。根已[整批批准R69](../tmp/r69-native-render-bridge-20261030/root/batch-approval-r0.json)二／三成员组完整分支实施，尚不据此宣称功能通过；实际产品来源见唯一施工表。

| 本次消账 | 准确事实与边界 |
|---|---|
| 12E200 N2／N3 | 新完整运算／store已闭：Game全12字N2=F(F(B+A)×0.5)，N3=F(F(F(B+A)+C)×原字3eaaaaaa)。后者不是最近f32三分之一3eaaaaab，不能改成除3。此前两个精确等待撤回，v7完整身份与真实单WORLD／palette消费进入[R69实施合同](R69-NATIVE-SMALL-GROUP-PLAN.md)；N1／≥4／Legacy及原资格不顺改。 |
| 天气四叶 | [天气复审](../tmp/r69-native-render-bridge-20261030/e-weather-review-r0.md)已闭1F3000／1E0090 wrapper尾跳、746850共享退出、746D70末记录退休及必要同handle桥。原Enable是ecx=handle／edx=bool；区域rec+10是覆盖格指针数组data，不是单个emitter。可审显式有序Native输入的完整天气后继，不借W3I／W3R文件序替代，也未授权本批天气产品。 |
| DNC回调与LIGHT | [DNC复审](../tmp/r69-native-render-bridge-20261030/c-dnc-review-r0.md)已收回调绑定／求值及77EFE0颜色、77F250强度、77F1D0方向写者；rec+0是enable，+4才参与点／方向判据。206／+338为Terrain、207／+33C为Unit，不采新摘要日／夜标签；方向原变换含平移。六通道动画RGB先F(v×255)再F(+512)可独立作完整后继，不混PRE2构造CVTT。 |

全动态DNC仅保属性0实际值→同HMODEL真实序列／采样帧→该次sampler消费这一交接，不重索已闭写器／回调或整个时钟。天气原四叶不再列外部待交；附件等独立原请求保持。新证解除原样等待，完整视觉目标仍未完成，KKWE未启动，不由有界候选推全项目已闭。

## 2026-10-31 371至376输入消费与分域更正

研究bd30fc445c38fca7aefc1f41a3679cd84782dcea的371—376已收；只消费具名正文，不由标题推出全模块或全库结论。R71封存结果保持，[R72合同](R72-NATIVE-INPUT-CONSUMPTION-PLAN.md)已整批获授实施，尚无本轮运行结果。

| 新到／更正 | 本次准确入账 |
|---|---|
| [371雾INI](../../../war3dll/work37_native_vs_kaiju_render/docs/371-雾INI重复键读侧胜出判定.md) | 18BDE0引号感知拆token、189B20文件序追加、1897B0索引读取已闭；base4前文件在前，Color取0..3且短首行可续满。撤base4同键胜出未证；报告“后续整行无效”不适用于索引未满。层间逐key顺序保持。 |
| [373层消费](../../../war3dll/work37_native_vs_kaiju_render/docs/373-RenderMode-FilterMode-Shading原生语义与V3硬失败门对照.md) | Game Filter default0／Shading已知消费者之外无高位承接已闭，按[A r1](../tmp/r72-native-input-consumption-20261031/a/native-layer-highbits-addendum-r1.md)删除Game未知位门；bit0现shader、Legacy／父RenderMode／RIBB不由局部ctor标题推翻，不加Unsupported或新身份。 |
| [372 DNC](../../../war3dll/work37_native_vs_kaiju_render/docs/372-DNC相位消费链与属性系统全景.md) | 新闭每帧回调求值／驱动、attr值区及日钟载体；仍差attr0实际值到同HMODEL LIGHT采样帧一跳，不重索已闭写器／整个clock。 |
| [374 PREM](../../../war3dll/work37_native_vs_kaiju_render/docs/374-PREM一代粒子运行时全链契约.md)／[375灯](../../../war3dll/work37_native_vs_kaiju_render/docs/375-局部灯LocalLights全链静态契约.md) | 已收tick／物理／容量／随机次序及灯记录／选择事实；PREM模板字段／槽创建／门写者／子模型真实消费仍具体未齐，局部灯衰减上游／属性块／排序与字段归属仍分开。375 rec+0称Type与已闭enable原体冲突不得照抄，命名或设备八灯不据摘要改。 |
| [376 case／140B](../../../war3dll/work37_native_vs_kaiju_render/docs/376-case映射定案与E3-140B直证.md) | 新直证case4=PREM128B、case5=PRE2／CPlaneParticleEmitter140B、case6=RIBB116B；撤140B归case5数字对应等待。其E1／E2闭合仍借360错误case6归类，不能据此撤同child绑定／输出消费；不把数字归属当附件本帧world同child值传递已闭。 |

必要余叶只见[同日请求](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-31-371至376具名余叶与已闭撤项)，不索整组或新原机；独立余缺不阻R72已闭输入，完整视觉继续推进、未完成，KKWE未启动。

## 2026-10-31 R72输入消费限定验收

371的Fog追加链／首索引与373的Game Filter默认／Shading实际忽略已在[R72](R72-NATIVE-INPUT-CONSUMPTION-PLAN.md)实施，限定结果见[.46报告](ACCEPTANCE-0.17.46.md)：CPU／race原9＋定向2、GPU整个入口首过5点及真实保存冷开，产品仍b4322a1，test-only修复不重建。此前日期节保形成时原文；独立父位／PREM／局部灯／同child余叶不由本轮输入通过泛化闭合，不重索已收整组。

另据[A后继有界结论](../tmp/r72-native-input-consumption-20261031/a/dnc-next-review-r0.md)，372将十进制148／160误标hex，实际sprite+0x94／+0xA0即attr0槽+0x84的cb+0x10／current+0x1C，已闭同槽当前值×1000→12F500首跳。该分支不走12EF70轨组fn；当前只余77A370 actual-this／置钟写入到同HMODEL LIGHT既有descriptor读时连接，不宣称全动态DNC已闭。仅R38快照及work15五个具名候选有界未见该正文，非全库未交结论。

## 2026-10-31 PREM、父材质与局部灯有界复审

依[三文档授权](../tmp/native-render-next-20261031/root/document-grant-r0.json)及[根源审](../tmp/native-render-next-20261031/root/source-review-r0.json)追加更正，历史前缀与R72封存材料不回写；本次无产品／版本／测试授权。

| 具名复审 | 已交事实、撤项与准确边界 |
|---|---|
| [A PREM](../tmp/native-render-next-20261031/a/candidate-r0.md) | 源616B七轨KPEE／KPEG／KPLN／KPLT／KPEL／KPES／KPEV及六静态float的0xBC／D8／F4／110／230／24C布局已交，撤“七轨／六静态全缺”。834910按616B调834630，错误串ParticleEmitter；r41同616B登记链互认，旧KP2E误称不采用。这不证明104B复制源／128B状态绑定。 |
| PREM状态／门校正 | case4从128B状态末+0x7C**取指针**交1991A0，目标是另一104B emitter，不能把状态记录当tick的this。198560已有this[2]=a2[2]、this[3]=a2[3]写+8／+12，撤“完全无writer”；仍需复制输入身份、动态更新与同实例绑定。1991A0 dt≤0钳0后继续；spawn首随机乘传入dt，序列选择也非恒定四随机，不能照374摘要反写。 |
| [B父材质](../tmp/native-render-next-20261031/b/candidate-r0.md) | 文件RenderMode raw+8落源材质+160、priority落+156，源项步长164B；源section与运行HMATERIAL不是同一结构。已见层构造／draw不读+160不能证明其它路径忽略；仍缺+160到真实实例／入队／绘制reader及完整位语义，不放宽父门。 |
| [C局部灯](../tmp/native-render-next-20261031/c/candidate-r0.md) | 原027E20成功创建设备后0E3440(00000000,3a03126f)已交；getter／setter对应dev+876 linear、+880 quadratic，原初始化分别0／约0.000500000024，撤系数producer泛缺，不造质量API／项目默认。z04完整0CC0E0升堆与已交pop成对，按rec+4及+40、含原等值分支，撤整个登记／堆排序未交。 |

375另须按原体更正：191210写rec+0=1是**enable**，rec+4运行类型门保留；QWORD+1及v2[4]写向量到+8／12／16，不是+4起。空间key与BBA1B8 stamp相同只承桶选择列表的cache复用，应用端另有last-key／dirty；不证明sqrt输入是方向长度。0CC650伪码的v14标double、sqrt无实参，变量casts／公式只保静态伪码层，不升级为原SSE全部中间宽度已证。

当前Light已有Type／AttStart／End和七轨；77F2D0的明确写口是visibility→rec0、两组颜色／强度及方向／位置，不能把未见的Type／AttStart／End读口凭命名接上rec4或全局系数。确切余叶见[本次请求](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-31-后继具名余叶收窄)，属性语义命名不作共同阻断；有界未得正文不等于全库未交。

## 2026-10-31 PREM既交正文与粒子对象归属更正

按[本次三文档授权](../tmp/native-render-next-20261031/root/prem-body-document-grant-r1.json)、[A新体复审](../tmp/native-render-next-20261031/a/prem-new-body-r1.md)及[根源审](../tmp/native-render-next-20261031/root/prem-body-source-review-r1.json)追加；此前日期原文／报告保持形成时边界，本次只撤已交请求和纠正对象归属，不授产品。

| 本次已收与撤项 | 准确事实 |
|---|---|
| 77EEB0完整体 | work44 n5-b:72–90已交：同CAnim+0x94的128B状态S，77A940采样及条件覆可见门；仅采样返回非零或desc[50]==0才调198880(v6>0)，否则保持。之后原序调用77F5E0→77F6C0→77F490→77F570→77EE40→77ED60，撤“77EEB0本体未交”，但六callee的具体字段写体不由调用名推定。 |
| 198880 writer | n5-k:57–62已交，仅目标对象+8写bool，不改+12／清alive；调用伪码省略thiscall目标，不能以此补造S+7C的同对象绑定。活粒子循环在产能门外，不把关门等同全部停积分。 |
| 粒子+32／+36 | 原1985F0／1991A0已有：**p+32只是从emitter+32复制并交12F270的opaque实参**，不能称共享模型句柄；**p+36才是每粒子子实例字段**，为空时由12A5C0创建，随后有模型更新／12F270调用。仅这些调用尚不闭合同child位置／scale／朝向到实际draw。 |

work15新命中的13DF20条目只给addr／name／size目录，不能升级为运行构造；[C新命中复审](../tmp/native-render-next-20261031/c/light-existing-body-r1.md)也只补0CC650 caller传参，不补内部sqrt／LITE记录桥。最低PREM余叶见[本次请求](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-31-prem已交撤项与最小对象连接)：六更新实际体、S+7C非零绑定与104B复制输入、p+36同child实际消费，未另索整个生命周期。DNC／局部灯／父／附件范围不扩大；实际产品与R72原验证不变。

## 2026-10-31 R73至R74交付与分域更正

历史前缀／封存报告保持。研究`1edc705a82433b6b202014075c51b9ed63531cbc`的[377](../../../war3dll/work37_native_vs_kaiju_render/docs/377-R73-PREM叶子-局部灯sqrt-LITE读口-DNC置钟.md)、[378](../../../war3dll/work37_native_vs_kaiju_render/docs/378-R74-PREM真驱动与CAnimEmitter负结论.md)及r73三／r74两原始文本已收；采用[A真正LIGHT复审](../tmp/native-render-resume-20261031-r73-r74/a/dnc-consumption-review-r0.md)、[B PREM复审](../tmp/native-render-resume-20261031-r73-r74/b/prem-consumption-review-r0.md)和[C局部灯复审](../tmp/native-render-resume-20261031-r73-r74/c/local-light-host-review-r0.md)，不按摘要标题推出全PE负结论。

| 范围 | 已闭撤项及必要纠错 |
|---|---|
| 真正DNC置钟／reader | 12F500 actual-this为HMODEL，77A370取其+0x98的CAnim；work15既交182300 caller已给sprite+2C signed选择、负sentinel回0、同HMODEL及phase×1000／CVTTSS2SI。77BA30以整数写同clock+0；789EB0从同CAnim+8／当前seq读同frame再供77F2D0。撤整条置钟交接外证请求，不把所有seek固定seq0。NonLooping是夹取，越界OR符号、loop保signed负整周期规则，±0状态不写frame；写后回调失败不回滚frame。 |
| Camera尾纠错 | R74的77C2F0／77C560使用CAnim+AC的56B Camera状态及HANIMDATA+78的220B Camera源；#7/#8/#5属性不是本轮LIGHT读时，不据220B或TManaged同形拼接。显式标准DNC可按[R73完整计划](R73-NATIVE-DNC-TIME-PLAN.md)推进，尚非产品／功能通过。 |
| 局部灯sqrt | 新SSE原体已闭query减rec+8/0c/10，按dy²+dx²后+dz²各f32，转double sqrt再回f32；二次项**重新平方舍入后的d**，不是复用sqrt前平方和。rec0为enable、rec4控制类型／位置分支；原设备linear0／quadratic3a03126f、堆／八灯沿既交，不再索。 |
| LITE编译纠错 | 8319F0／831740的376B Light数组与776010→7755C0已互认；不是PREM616B或wire44B。377七轨顺序表错误：既存helper指令头及R69 reader给source+E0→desc+118 RGB、+104→134强度、+120→150 ambient RGB、+144→16C强度；raw显式+160→desc+C4 visibility。不能套PREM六scalar；rec0来自visibility是enable，不是Light.Type。+A8/C4双轨的完整helper／reader及同实例44B类型初始化仍独立，展示编译链未读不推全PE无消费者。 |
| PREM六更新／绑定 | 六callee真实体及同desc+AC索引到128B状态／104B emitter已交，撤这些泛缺。S+7C是movss读取的float dt，不是emitter指针；case4实际三栈参为dt及两个上下文值，push占位被movss覆写，不另传idx×128。77EEB0仅采样成功或失败且desc+C8==0才按输出>0覆门，其余保前门，377伪码将失败条件写反。198560只证从实参同偏移拷+4..28／+2C实例化，不证明实参必为616B源。 |
| PREM真驱动／draw | 19A2F0两PREM指针表倒序tick的dt来自caller arg0；逐粒子p+0x24（十进制36）同child、p+0x20缩放／位置→矩阵基→kind1队列／198C00→同child139620→GEOS draw已闭。12F0A0有限有序scale接近1时清mask0x4、较大时置mask0x4，377伪码反写。不能把child当普通kind0；也不能以constructor初始+7C为0或store-pattern扫描推全生命周期dt恒0，clone整128B复制等边界仍在。 |

PREM最低余叶收窄为同父资源／descriptor→104B实例初始构造／登记→两driver表加入／更新／退出及case4真实先后，不索已闭六callee／同child draw。父材质+160、一般LITE初始化／双衰减轨及附件E1—E3独立保持；标准DNC本轮不增外证前置。原record无normalize不提升为最终D3D无normalize，最终device归一化沿根裁定；当前仅设计，无新CPU／GPU／HTTP或原机验收。

## 2026-10-31 R75至R92复审与覆盖优先

本节仅日期追加，前缀形成时结论及失败不回写。主基线35472b3、研究HEAD4247c315由根绑定；本次采用[B材质／提交复审](../tmp/r74-native-parity-20261031/b/render-intake-r0.md)、[A天气原体复审](../tmp/r74-native-parity-20261031/a/weather-intake-r0.md)、[A覆盖简记](../tmp/r74-native-parity-20261031/a/coverage-note-r0.md)、[C场景盘点](../tmp/r74-native-parity-20261031/c/scene-coverage-r0.md)及[C影子分域](../tmp/r74-native-parity-20261031/c/shadow-intake-r0.md)。R89—R92运行类说法依新范围声明不作产品／原机验收，静态报告标题不自动覆盖其后更正。

用户现以渲染种类覆盖全面为第一、视觉大体接近为第二，细微差异可略；先渲染后KKWE保持。FX排序末位与逐位／逐像素原机配对退出当前完成前置，但不将既有数值事实改写成相同，也不从V3 got回填native gold。

| 原行或容易混同的说法 | 本次按原体采用的结论 | 产品／请求影响 |
|---|---|---|
| 普通Game父RenderMode必须等全域reader才可放行 | R75已交限定经典普通CModel构造／实例／实际层消费者链保父word而不据它改层；现C／B两处`&^1`会拒整对象 | 普通Game按[R74完整计划](R74-MODEL-COVERAGE-PLAN.md)同批解门，保raw及Legacy，不扩成所有factory已证忽略；撤该普通Game共同等待 |
| MDL三词缺失或同名位可互用 | 828240／6F828369的Material Unfogged为0x4；8284B0 Layer WrapWidth／Height为0x4／0x8（473／472按R75更正） | 三词可读原word；Layer Unfogged0x20、Bitmap Wrap1／2分域，Wrap sampler余叶不阻本批准入，不猜消费 |
| R75旧Unshaded“不消费” | R80／379追加与13C1B0→13A180正文已更正：层bit0改变Diffuse／Emissive颜色消费；当前shader逐层旁路灯已具备 | 不删现Unshaded，不解释成整个模型关闭照明；R70／R73已有实际分域见证 |
| R76／R77理由可删高度派生门、rec+0B应入W3E | rec+4低18位是索引；file byte5是variation；+0B是运行保留字节，setter保它仍有邻域通知／dirty | 现low14作者及W3E其余位保留已有；不新增writer／作者字段，不据旧reason删完整水／崖坡／受影依赖 |
| R78 ClickHelper可作运行caster／受影扫描 | docs382逐次追加已将kilc／ClickHelper链归拾取并撤caster／逐texel／bit25推论 | 不建caster扫描器，不推翻独立已证WE destructible固定bshd，不以有限扫描声称数学上全PE无调用 |
| R79单位／物品影子等于现固定bshd | unit profile九个12B槽与item Misc三键→同实例type0→737400／737310 draw已有静态链；WHXY为世界float，解析器是73CA20，不是误列7130C0 | 128网格／signed trunc／颜色／陆水分域与32单位SHD texel不同；当前缺unit／item producer及image consumer，不能改固定bshd门冒完成 |
| R81—R85要求删radians／角向分布或dt0不发帧 | 744680 caller实际乘0x3c8efa35；19F640分支汇合后共同角向计算；+0x200而非+0x80；48B复制在dt阈值门前；1AA660系数／w0已明确 | 现R71资源／Host／随机／完整draw已有这些消费者，本支无已证产品差异，不另造clock／转置／换轴／天气重构 |
| R86五组可排除PRE2／RIBB共同队列 | 1374C0／137790 caller产生kind2／3的137AF0记录，既存dispatch再到19DFF0／19BC20 | 保共同队列；局部浮点排序差异只保事实，不进入当前覆盖实施／测试预算 |

当前场景只读war3map.doo及doodad／destructible类型，尚未导入war3mapUnits.doo／unit／item资源；此缺口不在原Unsupported分母内。后继先做真实只读摆放／类型／模型到draw、地形联动、暖Save冷建，单位编辑另域。PREM、真实附件、一般局部灯、预置死亡／NoBone特殊源及对象影子按实际缺类继续；已画的PRE2／RIBB、天气、雾和R73显式DNC不重列整类未实现。

影子剩余只约束相关后继：unit槽+25C运行位置刷新、建筑713B20→713920、shadowOnWater附加741330及必要实际sampler状态；不重索完整影子／PE组。PREM同父装配、一般LITE两处桥及附件同child连接沿前节具名边界，旧sqrt／DNC时钟／六update／child draw已闭不回索。受影响当前文档为R74计划、AGENTS目标、施工表、README、接口／D01及请求日期追加；D02无writer变化不改。本节为静态复审，R74现已整批授完整实施，尚未集中运行／验收，不宣称总覆盖或KKWE完成。
