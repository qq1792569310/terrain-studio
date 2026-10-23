# V3研究基线与证据裁决（2026-10-22）

## 当前产品与R3新增证据（2026-10-23）

当前0.4.0限定检查点来源cfb6116已完成分源相关CPU/race、完整实际GPU及代表GUI/API动态编辑、保存审计/新PID重开，见[0.4验收](ACCEPTANCE-0.4.0.md)；GUI动作内定位输入仍未验成，不能称全GUI门或完整原生完成。0.3/R2来源44a0718、维护165fa852与封存SHA `bac1014e1a8bb1e7bfe2424dc80e62da32d76f84ae915bff2d69733bad804da6`保持历史。原r0/r1与66文件清单均保各自时间点，不称全研究库已读完；R3静态原链/[明确编辑器裁决](R3-CLASSIC-MODEL-PLAN.md)不因产品测试通过而变成新原PE或像素oracle。

- [A经典定义/采样接口r1](../tmp/r3-20261023/a-research/interface-classic-runtime-r1.md)及[TXAN writer](../tmp/r3-20261023/a-research/facts-txan-writer-r0.md)：源节点序/视觉ID/Bone槽分域、原MTGC组核、全轨道和独立48B TXAN；纠正将4AD870误当TXAN writer，实际4AB900→4AB970已闭，type3空stub只限已知caller初值。
- [A KGRT caller补证](../tmp/r3-20261023/a-research/facts-kgrt-caller-r0.md)（SHA256 `023f5edf297fbe3c16cd1fb4eb6ac00714c0f5df4e16aaf8f0f871bf4aaf620f`）：普通KGRT的4AD4D0→4AD110每调用置identity，多键mode3没有写出分支；它与TXAN caller专用4AC460不是同一路。该静态闭合不等于运行原指令或原生像素验收，无BONE但有HANIM特殊构造仍保持准确unsupported。
- [B材质/原色/队列](../tmp/r3-20261023/b-research/facts-r1.md)、[必要上游](../tmp/r3-20261023/b-research/upstream-r0/facts-upstream-r0.md)和[最终裁决r2](../tmp/r3-20261023/b-research/r3-interface-plan-r2.md)/[勘误](../tmp/r3-20261023/b-research/r3-interface-errata-r0.md)：定义RGB与Life分型无关；Object LUT/255→GEOA带偏置/256→opacity分域；effectiveScale的2^-20提示、SetMaterial及RS143/145/147不能用旧摘要替代。API后端normal、singular与容差另明确为本次映射，不冒原驱动现场精度。
- [实际BTtw只读输入](../tmp/r2-20261023/c-integration/bttw-readonly-r1/bttw-consumers.json)绑定原资源SHA；Stand/Stand Hit/Death/Birth均flags1、Birth6667..66667，不统一loop/时长。V2颜色字段/一基Level/稀疏默认仅补充来源，严格坏值门不降格。

R3是无FX经典动态主网格完整链，不是游戏状态机/RNG。此前“全进程随机留R3”调整为后续编辑随机一致性模块，仍保目标；最小化冻结、默认精确Stand/首Compiled、新运行体重启等明确为编辑器裁决。D-01/D-02当前入口已同步0.4限定检查点及GUI定位未验项，R2封存与更早阶段表格另标历史。


本轮将work43/work44及直接引用材料纳入V3总路线。用户要求完整复刻War3原生渲染与WE编辑，冲突优先KKWE可编辑渲染；允许从资料充分部分分批完整实施，不表示允许永久省略效果。R1已完成限定模块分源验收，最终产品33e03439/0.2.0经真实编辑、独立SaveAs审计和新PID重开；见[0.2验收报告](ACCEPTANCE-0.2.0.md)。R2/0.3.0已在44a0718完成限定验收，维护165fa852与119项bin清单封存，见[0.3报告](ACCEPTANCE-0.3.0.md)；旧研究输入身份不冒当前产品状态。R3/0.4.0计划08e38e0后的实际进展以上方检查点及分源报告为准；下列R2/R1裁决表保当时研究与行动约束，不能把其中“后续”或“未验证”语态冒作当前产品状态。

## R2新增输入与裁决（2026-10-23，历史静态输入）

[本轮66份研究文件身份](../tmp/r2-20261023/c-integration/research-inputs-r0.json)SHA256为2bd40a18ae6ac1fd432bcc10cd8b65d9107b5cf7d2da22c0ac816a0f8f1966b1，包含work37最新[第11份复查](../../../war3dll/work37_native_vs_kaiju_render/docs/11-V3复查-2026-10-23.md)及第10份比较。相对旧r0/r1，53份匹配至少一旧快照、10份变化、3份未列入；这是限定目录盘点，不称全库读完。第11份自身只作源码/文档复查，未运行V3，0.77/0.81旧热点与当前0.2源码/验收不得混用。

| 新裁决号 | 现有证据与纠错 | R2约束 |
|---|---|---|
| V3-R13 KKWE地形DNC域 | work37/11由白材质及Game.dll零SetLight推unlit跨域；[work18:23–36](../../../war3dll/work18_boundary_oracle/native-ground-contract.md)、[实际DNC色发布](../../../war3dll/work18_boundary_oracle/dnc-color-contract.md)及[新base窗口](../tmp/r2-20261023/b-render/static-light-windows-r0.txt)闭合KKWE LIGHTING137与Terrain/Unit槽 | 不flip unlit。当前C已SampleLightColor原量化，B在vertex算灯；不能把这些已实现项当新缺失。局部灯/最终像素仍另证 |
| V3-R14 状态号纠错 | [D3D8枚举:776–784](../../../war3dll/work18_boundary_oracle/d3d8types-reference.h)为AMBIENT139、NORMALIZENORMALS143、DIFFUSEMATERIALSOURCE145；work18摘要把145命成NORMALIZENORMALS、work44按AMBIENT138扫描都不准 | 145=0证明Material来源，不证明禁normalize；不以错号否决当前数学，也不冒已完成原生normal/颜色等效 |
| V3-R15 rigid消费与group生成 | [work44 n2:154–164、375–383](../../../war3dll/work44_v3_war3_readiness/notes/n2-war3-skinning-verdict.md)证一顶点一索引/矩阵，但仍列池填充者/源字段待定；[work15:287–292](../../../war3dll/work15_model_format_engine/docs_source/mdx-format.md)记组平均 | 单索引可选择预先合成group矩阵，不能凭末端取消组生成或改第一骨。完整动态主网格＋材质/clock/身份留紧接R3 |
| V3-R16 模型/FX排序 | 20B模型6F1378B0→6F137D50与24B FX 6F1378D0不是同一比较器；KKWE46DE00/46DE90/46EB80另分调用域 | 不把work37/11的FX flags/distSq泛化为所有模型规则，后续完整排序模块用分域控例 |
| V3-R17 dshd对象编辑 | [原对象Undo/Redo链](../tmp/r2-20261023/a-edit/undo-chain-refs-r0.txt)、[60CFD0](../tmp/r2-20261023/a-edit/leaf-60cfd0-r0.txt)、[60D020](../tmp/r2-20261023/a-edit/leaf-60d020-r0.txt)及加删变换原链不自动走560A20；原同SHA显式GenerateShadows唯一用户命令链仍有效 | 根准R2解除仅dshd=true的作者写拒绝，保SavedSHD/caster及receiver；bshd/footprint/FX/其它consumer独立。静态完整链裁决，不冒新原生运行对照 |
| V3-R18 bshd热冷端点 | [固定bitmap合同:68–107](../../../war3dll/work18_boundary_oracle/shadowgate3-contract.md)及新加删/变换/Undo原链无额外clear/rebuild；8重叠删1热236，剩7冷建238，Undo238 | 保原3bit操作，不改宽计数强迫warm/cold一致。0/1/7/8、旧先remove再add及真实资格分开验；对象主mesh不Ready不能导致合格固定影子静默消失 |

R2普通texture、全图pathing资源与fixed bshd依赖见[D-02](EDIT-SAVE-DEPENDENCIES.md)/[接口](INTERFACES.md)。5E7BC0/54A650旧含义已纠正，不把旧缺口复述成永久阻断；后续原始leaf已补Water行/单位、Bounds三分支/实际margin、特殊known-none与DOO层归属，C适配已落源码并取得R2限定验证/实际Open与保存重开证据，范围按0.3验收报告。62B420→62BA10另证冷DOO角兼容，A统一保RuntimeAngle，作者Angle不改；同Doc恢复不重新冷转换。证据位于本项目[tmp/a-edit原始leaf](../tmp/r2-20261023/a-edit/)，不修改外部研究摘要。原生完整渲染/WE编辑目标不删，研究补证不是产品验收。

## 固定输入与适用范围

根已保存[59份Markdown输入清单](../tmp/research-adoption-20261022/input-manifest-r0.json)，SHA256 `2332ac3267a1e58543688745ad7d93a8ae5234ef2ab03f30f2aec8ee3e5a88c1`，逐项含路径、字节数和SHA。清单绑定产品`3186c260a97d7787a43c3a5717aed4071420ca3e`/0.1.0及当时验收状态，不代表研究全库全部读完，也不假定全仓HEAD永久不变。根随后补存[170条历史合同/关键原始转储清单r1](../tmp/research-adoption-20261022/input-manifest-r1.json)，SHA256 `f5ce2ca09bc2e573d0bd084b891a0f2237c4061215bbff412e2cd513ba8a6b81`，与r0共同引用；两清单有重叠，不相加为229份独立输入。新增法线静态材料另由其独立回执绑定。

| 来源 | 用途与证据层 |
|---|---|
| [work43矩阵](../../../war3dll/work43_v3_kkwe_readiness/docs/00-KKWE需求与覆盖矩阵.md)及n1–n5 | KKWE保存、输入/工具/历史、chunk、帧/身份/端点；以纯静态分析为主，矩阵部分“仍缺”早于后续note，不能只按旧栏重开已补项 |
| [work44矩阵](../../../war3dll/work44_v3_war3_readiness/docs/00-war3需求与覆盖矩阵.md)、[总索引](../../../war3dll/work44_v3_war3_readiness/docs/01-V3需求总索引.md)及n1–n6 | Game.dll 1.27分支、剔除/拾取/蒙皮裁决、帧、动画与资源采样；“指令级实证”仍不是实机完整帧 |
| work37/39/40 | 原有主链、KKWE工具与历史V2性能线索；按已纠正版本/端点使用，不作为0.82或V3所有热路现状 |
| [work18地面合同](../../../war3dll/work18_boundary_oracle/native-ground-contract.md)、[work20水合同](../../../war3dll/work20_water_oracle/native-water-contract.md)及直接引用work15/16等 | 局部真实读取/原指令oracle及公式可沿用；严格保目标域，不将KKWE/no-runtime-fog结果冒Game.dll完整游戏帧 |

治理优先级：原始指令/读写调用域→note的可定位事实→矩阵摘要；不同输入版本/分支先分开。冲突保留两侧，不凭“研究完成”删除不确定性。可实现的数据模型和状态schema是V3设计工作，不一律归为需要继续逆向。

## V3-R裁决与来源映射

本表使用独立V3-R编号，不改原研究就绪文档的K编号含义；源K-02仍是剔除/拾取，源K-03仍是蒙皮。

| ID | 裁决或冲突 | 实施约束/状态 |
|---|---|---|
| V3-R01 剔除/拾取（源K-02） | [work44 n1](../../../war3dll/work44_v3_war3_readiness/notes/n1-war3-cull-pick-verdict.md)裁决`0x6F0D18C0`为线段/三角最近命中核，不能沿旧work37写成geoset视锥测试；真剔除另见[n4](../../../war3dll/work44_v3_war3_readiness/notes/n4-war3-true-culling.md) | 已采用归类纠正；不要求V3复制同一加速结构，但目标可见/拾取规则需明确 |
| V3-R02 蒙皮/矩阵（源K-03） | [work44 n2](../../../war3dll/work44_v3_war3_readiness/notes/n2-war3-skinning-verdict.md)区分CPU变换模式、世界矩阵与纹理矩阵，纠正旧硬件palette推断 | 按具体版本/分支实施数学与输出；原生CPU位置不是禁止V3 GPU加速的理由 |
| V3-R03 时序与状态（源P1-02） | [work44 n5:14–44、393–438](../../../war3dll/work44_v3_war3_readiness/notes/n5-war3-anim-attach-light.md)给节点先于geoset、局部/全局时间、隐藏与积分；部分暂停位/写入者/生命周期仍列未定 | 完整动态模块保持总路线，本批不半接clock/FX；外部显式状态设计不冒游戏脚本已实现 |
| V3-R04 chunk bit8（源P1-05新增冲突） | [n4:280–309](../../../war3dll/work43_v3_kkwe_readiness/notes/n4-kkwe-save-fields.md)声称无读者；但[同work转储:18–25、354–360](../../../war3dll/work43_v3_kkwe_readiness/ida/n1-20-tick-mask.txt)在`dword_820000`条件下读`byte[chunk+77]&1`并调用`sub_5E8830` | “无读者”不可采用；消费者及适用条件须回到原始函数核定。此争议不允许成为删派生/删测试的理由 |
| V3-R05 Undo外层树（源P1-04） | [n3:23–34](../../../war3dll/work43_v3_kkwe_readiness/notes/n3-kkwe-input-tools-undo.md)证每事件内部group分配；[n5:160–166](../../../war3dll/work43_v3_kkwe_readiness/notes/n5-kkwe-input-lasthop.md)仍有out group/action及外层嵌套未决 | 不声称N+2次Ctrl+Z；R1已实现并验收代表手势的一次外层Undo、事件立即发布，取消结束但保已提交且可Undo，明确为V3设计；KKWE外层树仍待对照校准 |
| V3-R06 DOO版本/字段（源P0-04） | n4按文件名固定版本的摘要不可普适；[保存流:124–128](../../../war3dll/work43_v3_kkwe_readiness/ida/n1-13-save-flow.txt)两处传同参，[writer:38–45](../../../war3dll/work43_v3_kkwe_readiness/ida/n4-01-doo-writer.txt)以a3控版本，[doodad serializer:48–88](../../../war3dll/work43_v3_kkwe_readiness/ida/n4-02-doo-vtbl.txt)有v8 item表 | 保当前7/9、8/11 codec和原字段；不能把全部记录缩42B或将byte37泛称skin。见[D-02](EDIT-SAVE-DEPENDENCIES.md) |
| V3-R07 采样/缓存/缺资源（源P1-03） | [work44 n6:15–56、268–306](../../../war3dll/work44_v3_war3_readiness/notes/n6-war3-sampling-rebind.md)区分过滤flags、质量上传、缺纹理与路径缓存；“磁盘变更不热载”等含推测/运行期缺口 | 不把MDX位直接当Gx位，不虚构占位纹理；源读取失败、明确缺失与渲染降级分开，实际热重绑定另需对照 |
| V3-R08 旧性能归因（源K-07/K-08） | work40的600.8ms不是独立换代等待：CapturedUTC后置且含该次capture；GPU计时off不等于无GPU；HostVisible页不是逐页staging。work39整代换场景/43MB是旧V2时期 | 旧总观察与局部数字保原端点，不推广当前V3，也不加inclusive CPU/GPU；0.1的gui-r2仅少量历史观察；0.2结果按实际验收报告分源使用 |
| V3-R09 后端/整帧（源P0-01/P0-03） | [work43 n2](../../../war3dll/work43_v3_kkwe_readiness/notes/n2-kkwe-frame-endpoints-identity.md)给KKWE默认D3D8/条件GL、定时器→OsGui→3D链；[work44 n3](../../../war3dll/work44_v3_war3_readiness/notes/n3-war3-frame-endpoints-identity.md)给Game.dll不同帧尾/clear/Present链 | 静态默认不是当前进程后端；不能将KKWE GL glFinish端点和游戏提交端点直接等同 |
| V3-R10 WPM/荒芜（源P0-04/P1-04） | 原R1清单缺四entry常量/完整写者；本轮[A原始常量与caller](../tmp/r2-20261023/a-edit/tables-callers-r0.txt)、[567EC0 footprint写者](../tmp/r2-20261023/a-edit/leaf-567ec0-r0.txt)已补。5E7BC0只是分配/清零，54A650是区域对象通知而非通用WPM重算；Save3选前两byte并有0x40抑制，不能仅OR | R2接普通texture＋四层/footprint完整链；全图cold kernel分支与完整资源/层归属仍作为本批施工门，不猜原WPM残差。荒芜位/选图的新补证独立记录，未直接扩大本批工具 |
| V3-R11 法线（施工前补证） | [普通非ramp静态规格](../tmp/research-adoption-20261022/normal-kernel/normal-spec-r0.md)已取得完整208条指令/642B及PE字节同身份；两邻俱在才差分，否则该轴零坡度，非ramp用raw ground高度 | 静态补证由[回执](../tmp/research-adoption-20261022/normal-kernel/normal-ready-r0.json)绑定，根准采纳普通分支；B已纳入R1并完成相关产品CPU/实际GPU门；未执行原指令/原生像素对照。普通IEEE叉积零乘项须保原运算顺序，不能只以实数代数简式改符号零；坡道/额外形变仍属后续闭包 |
| V3-R12 Present参数（独立纠错） | work44 n3/矩阵把`PresentationInterval=0`解释为“无vsync”不成立；[微软D3DPRESENT](https://learn.microsoft.com/en-us/windows/win32/direct3d9/d3dpresent)说明DEFAULT近似ONE，二者尝试垂直同步，不等于IMMEDIATE | 只采纳静态参数值；现场驱动/窗口模式与实际等待另证，不从0推断已关闭同步，不沿用该错误归因 |

## 三份交付物与剩余动态证据

- **D-01渲染行为表**已由[RENDER-BEHAVIOR](RENDER-BEHAVIOR.md)承接：目标域、输入、阶段能力、当前候选与后续模块分开。
- **D-02编辑保存依赖表**已由[EDIT-SAVE-DEPENDENCIES](EDIT-SAVE-DEPENDENCIES.md)承接：作者字段、派生、历史和实际授权写集；不直接复制KKWE内部布局当磁盘codec。
- **D-03原生对照验收包**仍需实际产物：同二进制/插件生效身份、资源优先级/质量、相机与时间/序列/环境等输入、可重放操作、对应状态/截图oracle和端点记录。V3实际窗口不是Game.dll/KKWE的对照真值；原指令控例也不是完整帧截图。

运行清单、最终像素和同端点耗时不能纯静态闭合。它们不阻止按资料充分规则开展完整模块，也不允许提前宣布1:1交付。对照值未形成前不捏造性能阈值，不自动扩展单位/物品编辑或整游戏UI/脚本模拟。

0.1历史r4因研究转向中止，当时未完成真实快捷键/SaveAs/重开；当前0.2/R1限定闭环已真实完成，不能继续沿用“最近仍0.1/0.2未验收”的旧口径。R2已完成其限定验收，R3仍须整批源码/合同齐备后集中验证；不得提前填0.4通过，也不把任一V3产品窗口冒Game.dll/KKWE对照oracle。

补充高度规格：[原初始化静态常量r1](../tmp/research-adoption-20261022/normal-kernel/slope-initializer-constants-r1.json)将原float32 PI与1/180相乘后存为bits0x3C8EFA36，A按此计算MaxSlope梯度。它不是执行样本；r0错误operand查询保留，不能代替r1。C读取实际[Terrain]MaxSlope和完整资源身份，不硬编研究样本值。
