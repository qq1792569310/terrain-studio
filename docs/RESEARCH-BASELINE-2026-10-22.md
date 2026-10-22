# V3研究基线与证据裁决（2026-10-22）

本轮将work43/work44及直接引用材料纳入V3总路线。用户要求完整复刻War3原生渲染与WE编辑，冲突优先KKWE可编辑渲染；允许从资料充分部分分批完整实施，不表示允许永久省略效果。R1范围/DTO/owner已由根保存于c69b437f并授权0.2.0源码实施，运行验收尚未启动；下方静态裁决不因此提升为实机真值。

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
| V3-R05 Undo外层树（源P1-04） | [n3:23–34](../../../war3dll/work43_v3_kkwe_readiness/notes/n3-kkwe-input-tools-undo.md)证每事件内部group分配；[n5:160–166](../../../war3dll/work43_v3_kkwe_readiness/notes/n5-kkwe-input-lasthop.md)仍有out group/action及外层嵌套未决 | 不声称N+2次Ctrl+Z；本批拟一次手势一外层Undo、事件立即发布，取消结束但保已提交且可Undo，明确为V3设计待对照校准 |
| V3-R06 DOO版本/字段（源P0-04） | n4按文件名固定版本的摘要不可普适；[保存流:124–128](../../../war3dll/work43_v3_kkwe_readiness/ida/n1-13-save-flow.txt)两处传同参，[writer:38–45](../../../war3dll/work43_v3_kkwe_readiness/ida/n4-01-doo-writer.txt)以a3控版本，[doodad serializer:48–88](../../../war3dll/work43_v3_kkwe_readiness/ida/n4-02-doo-vtbl.txt)有v8 item表 | 保当前7/9、8/11 codec和原字段；不能把全部记录缩42B或将byte37泛称skin。见[D-02](EDIT-SAVE-DEPENDENCIES.md) |
| V3-R07 采样/缓存/缺资源（源P1-03） | [work44 n6:15–56、268–306](../../../war3dll/work44_v3_war3_readiness/notes/n6-war3-sampling-rebind.md)区分过滤flags、质量上传、缺纹理与路径缓存；“磁盘变更不热载”等含推测/运行期缺口 | 不把MDX位直接当Gx位，不虚构占位纹理；源读取失败、明确缺失与渲染降级分开，实际热重绑定另需对照 |
| V3-R08 旧性能归因（源K-07/K-08） | work40的600.8ms不是独立换代等待：CapturedUTC后置且含该次capture；GPU计时off不等于无GPU；HostVisible页不是逐页staging。work39整代换场景/43MB是旧V2时期 | 旧总观察与局部数字保原端点，不推广当前V3，也不加inclusive CPU/GPU；当前r2仅少量热编辑观察 |
| V3-R09 后端/整帧（源P0-01/P0-03） | [work43 n2](../../../war3dll/work43_v3_kkwe_readiness/notes/n2-kkwe-frame-endpoints-identity.md)给KKWE默认D3D8/条件GL、定时器→OsGui→3D链；[work44 n3](../../../war3dll/work44_v3_war3_readiness/notes/n3-war3-frame-endpoints-identity.md)给Game.dll不同帧尾/clear/Present链 | 静态默认不是当前进程后端；不能将KKWE GL glFinish端点和游戏提交端点直接等同 |
| V3-R10 WPM/荒芜（源P0-04/P1-04） | [WPM原始n4-15:111–137](../../../war3dll/work43_v3_kkwe_readiness/ida/n4-15-w3d-row-wpm-w3i.txt)为四个三元entry按selector门控折叠；常量真值、Save selector3及5E7BC0/54A650冷建重算输入未闭合。荒芜runtime位/保存映射与选图链亦有冲突 | R1不开放作者texture brush、荒芜及有footprint对象；缺口进入后续完整模块，不算用户取消 |
| V3-R11 法线（施工前补证） | [普通非ramp静态规格](../tmp/research-adoption-20261022/normal-kernel/normal-spec-r0.md)已取得完整208条指令/642B及PE字节同身份；两邻俱在才差分，否则该轴零坡度，非ramp用raw ground高度 | 静态补证由[回执](../tmp/research-adoption-20261022/normal-kernel/normal-ready-r0.json)绑定，根准采纳普通分支；B已纳入源码，未执行原指令或产品验收。坡道/额外形变叶函数仍未闭合 |
| V3-R12 Present参数（独立纠错） | work44 n3/矩阵把`PresentationInterval=0`解释为“无vsync”不成立；[微软D3DPRESENT](https://learn.microsoft.com/en-us/windows/win32/direct3d9/d3dpresent)说明DEFAULT近似ONE，二者尝试垂直同步，不等于IMMEDIATE | 只采纳静态参数值；现场驱动/窗口模式与实际等待另证，不从0推断已关闭同步，不沿用该错误归因 |

## 三份交付物与剩余动态证据

- **D-01渲染行为表**已由[RENDER-BEHAVIOR](RENDER-BEHAVIOR.md)承接：目标域、输入、阶段能力、当前候选与后续模块分开。
- **D-02编辑保存依赖表**已由[EDIT-SAVE-DEPENDENCIES](EDIT-SAVE-DEPENDENCIES.md)承接：作者字段、派生、历史和实际授权写集；不直接复制KKWE内部布局当磁盘codec。
- **D-03原生对照验收包**仍需实际产物：同二进制/插件生效身份、资源优先级/质量、相机与时间/序列/环境等输入、可重放操作、对应状态/截图oracle和端点记录。V3实际窗口不是Game.dll/KKWE的对照真值；原指令控例也不是完整帧截图。

运行清单、最终像素和同端点耗时不能纯静态闭合。它们不阻止按资料充分规则开展完整模块，也不允许提前宣布1:1交付。对照值未形成前不捏造性能阈值，不自动扩展单位/物品编辑或整游戏UI/脚本模拟。

最近已运行产品仍是0.1阶段检查点，r4因研究转向中止，未完成真实快捷键、SaveAs与重开。新批计划保存与实施授权已完成，整批源码/合同齐备后才由根集中相关验收；此处不预填任何0.2运行通过。

补充高度规格：[原初始化静态常量r1](../tmp/research-adoption-20261022/normal-kernel/slope-initializer-constants-r1.json)将原float32 PI与1/180相乘后存为bits0x3C8EFA36，A按此计算MaxSlope梯度。它不是执行样本；r0错误operand查询保留，不能代替r1。C读取实际[Terrain]MaxSlope和完整资源身份，不硬编研究样本值。
