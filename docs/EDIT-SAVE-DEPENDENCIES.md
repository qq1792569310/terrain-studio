# D-02：当前编辑、派生与保存依赖

R16／0.17.0 已实施待验的普通 RIBB 生命周期沿现 DOO Add／Transform／Remove／UndoRedo 与 CAS／memo。Transform 保同 model 代与已出生 world 带；销毁再 Undo 走新 clone。运行环／lastTick／F／GLBS 不进入作者历史或保存。保存只取实际作者写集，逻辑 Written 与独立 ByteChanged 分开；新 PID 只恢复作者／冷定义，新合法 phase 不要求旧暖图字节相同。当前目标与计划已停止，全部子代理退休；恢复条件见[停工交接](HANDOFF-2026-10-26-R16.md)。

首实现提交 `6f0da4d2772c2c69b22be20869a9413f49634c84` 的[五包类型编译](../tmp/r16-20261026/root-coordination/typecheck-r2/summary.json)已过；根 [CPU r0](../tmp/r16-20261026/root-coordination/cpu-r0/summary.json)和 [race r0](../tmp/r16-20261026/root-coordination/race-r0/summary.json)各 89 主过／9 主失败、123 子过／4 子失败、0 skip，均 exit 1，未报告 DATA RACE。九主按 A1＋B2＋C6（app2＋sceneimport4）分工；当前目标和计划已停止，全部 owner 退休，仅在用户明确恢复后使用 GPT-6.1 Sol/max。维修字节待集中复验，不能将首提交类型通过当维修后通过，最终状态见[停工交接](HANDOFF-2026-10-26-R16.md)。

[GPU 独立生成 r0](../tmp/r16-20261026/root-coordination/gpu-input-generation-r0/summary.json)和 [HTTP 独立生成 r0](../tmp/r16-20261026/root-coordination/http-input-generation-r0/summary.json)均实际失败，原空目录与五个部分源保留；完整输入／gold 尚未生成冻结。0.17 产品 EXE、GPU、真实 HTTP/MCP 作者、唯一 Save 及同 EXE 新 PID 冷开尚未执行。完整维修、保存审计和真实验收维护随第二检查点保存。

通用 shore 用真实 Water.slk 族／variant、W3I 门和 wet mask；cliff／ramp／special 继续静态 GEOS 链。冷 256MiB 联合账按实际 definition／RGBA／目录 backing 与候选 encoded／workspace 并集计，信用保到对应 B Close 返回，暖旧新 Prepared 并存计账。原图／特殊尾／其它成员由 [A 独立审计工具](../tmp/r16-20261026/a-http-fixture-r0/README.md)覆盖，HTTP 驱动只消费事前冻结投影，不从 got 造 gold。
2026-10-26 更新；最新已验为[0.16.0](ACCEPTANCE-0.16.0.md)，R15受支持category-C热作者及全部直接派生、两profile、原序历史/暖恢复与canonical尾保存冷开通过。本文区分作者→派生→呈现→历史→保存，原生源码、V3策略、产品合同与实际运行证据分别识别。

[R15／0.16](R15-SPECIAL-AUTHOR-PLAN.md)的有序Place/Remove/Reset、显式TargetTypeID/V3原子位移、全层自动清退、真实后继Build与特殊尾写出已通过受支持闭环。此前已验工具继续有效，不把本阶段完成表述为完整War3/KKWE目标完成。

R15结果以[根最终汇总](../tmp/r15-20261026/root-coordination/acceptance-r4-final/summary.json)及[0.16.0验收报告](ACCEPTANCE-0.16.0.md)为准：十包CPU/race各91主（26新＋65直接旧）/118子、0skip，唯一受控Vulkan六copy＋一次实际旧无图包/十控点通过且六图已看。真实客户端main八phase五图、新PID一图、off六phase两图全部通过，根逐张看过八图；唯一Save与完整独立审计通过。r4只修独立引用/助手和维护，沿用未变产品源的r3 CPU/race/GPU与同一EXE，不虚构重跑。

## 当前作者矩阵

| 操作 | 当前完整链与已验来源 | 保存及未闭边界 |
|---|---|---|
| 连续手势 | Begin固定设置，Stamp有序即时发布，End/取消结束，一手势一外层历史；[0.2](ACCEPTANCE-0.2.0.md)及后续工具 | CommandID幂等/CAS、StrokeID/Sequence、Noop/Redo分支/预算整事务；外层粒度是V3设计，不冒KKWE完整Ctrl+Z树已证 |
| Raise/Lower/Plateau/Smooth/Noise | low14、松弛/完整halo、地表/法线/bounds/receiver/cliff/water/special直接派生；五工具含135水/邻水约束及真实岸浪生灭；[0.14](ACCEPTANCE-0.14.0.md) | Open登记on/off，规则和实际所需资源预提交核验；Noise每选点一次共享随机、忽略Shift；原水字/flag不由此开放 |
| raw `edit.Height` | 保既有干陆/完整局部halo及memo/CAS/Noop优先级 | 不冒原5A6020工具，不借历史来源修复放宽水域写入 |
| 普通texture | 原palette普通纹理与variation、地表及四层pathing联动；[0.3](ACCEPTANCE-0.3.0.md) | GroundID按完整原表首匹配，固定variation0..31或-1随机；不再把普通纹理列未实现 |
| 荒芜 | 干陆置清、真实选图/完整7B/局部显示/pathing/历史/恢复/保存；[0.8](ACCEPTANCE-0.8.0.md)/[0.9](ACCEPTANCE-0.9.0.md) | ShowBlight仅显示，不改作者；任意荒芜高度与未闭混合域仍拒绝 |
| 普通cliff五算子 | 降两层/降一层/匹配/升一层/升两层及完整水尾/湿层min/135；完整Cliff头首匹配/真append、作者/派生/历史/保存；[0.15](ACCEPTANCE-0.15.0.md) | 原资源universe与逻辑头分域，不按预冷资源预追加作者头；其余组合不由此泛化 |
| deep/shallow | 原三缓存/三段有序作者、单外层revision与Order span、完整7B/WPM/水/shore/PRE2、历史/恢复/保存；[0.15](ACCEPTANCE-0.15.0.md) | Water正文仅CliffID，无任意水位/WaterID/seed；首次ensure与最终flag分域，暖Undo全干保Created/phase |
| native/composite ramp与材质 | 原生0/-1、完整N、keep/ground/BLIG/NOTH/NOTR、合法append、logical cold/维护/Scope与恢复；[0.12](ACCEPTANCE-0.12.0.md) | 作者表与BuiltPalette/执行缓存分开；append可纯表变更，作者revision/保存头变化但不造空历史；Undo不缩sticky表 |
| 已载普通DOO对象 | 合格经典模型增删/位移/旋转/缩放、空间桶、footprint/bshd事务、实例时钟/恢复；[0.3](ACCEPTANCE-0.3.0.md)/[0.4](ACCEPTANCE-0.4.0.md) | Profile须全部真实消费者准备且可编辑，不再限pathing=none；DOO保版本、原行/字段和Special尾。未支持FX/未知资格明确拒绝 |
| special热作者 | C类place/remove/reset、显式TargetTypeID/V3原子位移、层清退、原序历史/Build/保存冷开；[0.16](ACCEPTANCE-0.16.0.md) | 非首origin公有句柄拒绝；Place拒绝/None为Noop，Reset失败整笔回滚；特殊尾无普通Angle/Scale/Z |
| 顶部/桥面、区域及其它组合 | 普通B类桥是普通DOO记录域，现ground树不代表桥面top | 普通桥top、完整GUI射线、全图offset、区域独立作者与其余组合继续全局未完成范围（当前不执行）；R15不新增SurfaceQuery。岸浪仍是运行实例，不写DOO作者 |

WPM是编辑/保存派生，不是单位导航产品；单位/物品编辑、整游戏UI/脚本不自动扩入。地形作者及验收继续HTTP/MCP，已有GUI保留；已取消的新GUI编辑要求不恢复。

[R14／0.15](R14-WATER-AUTHOR-PLAN.md)已完成受支持闭环。Cliff头采用V3 sticky-prefix，实际完整头/7B/WPM和唯一Save经独立审计；Native未知字段在实际Before/派生/保存需用时拒绝，原盘保全不能补运行未知，未知W3E布局未支持。

## 原子事务、资源与暖态

A唯一管理作者正文、历史、原包、派生与保存，C后台准备受信规则和CapabilityManifest并适配B。完整拟变更、实际松弛/halo、pathing增量、随机事务和预算先规划/预检，再一次发布作者页、贡献和历史。Apply/Undo/Redo都受相同政策约束，公网无rules上传或bool授权。

TerrainPolicy消费同Doc实际调用期View和同体TerrainPlan，不保留借用、不重入Doc、不做I/O；B独立核完整7B净证和派生闭包。DirtyShoreline仅描述潜在查询域，真实岸浪建退沿有序SchedulePatch.Actions，H7读取核前后实际所需族；缺必需消费者在作者提交前拒绝，无关潜在坏资源不误卡合法干图。

scheduled历史的Topology维护Kind不代替原笔画身份。Document封存HeightMaterial/Topology/Ramp/RawHeight/Water/Unknown来源及真实Origin，普通点历史回放已封记录，special按父/子组hot0原语和origin首匹配回放；仅高度/材质来源且完整7B合法可走水高度消费者，普通cliff历史须真实CliffTail Origin才授水尾，不能仅凭净低14或History bool放行。Plateau首stamp同高仍走原松弛尾，135可合法归一化未标水邻点，Shift不能绕过。Deferred作者不抢PN，Plan.NativeAfter与AfterSurface.Native同根，后续维护再生产normal。

进程共享KKWE随机事务已在0.9/后续工具接入，失败不消费随机，成功原序消费；不再沿用旧文档私有seed1说明。公网无seed后门，不能由实际结果倒造golden；跨PID绝对随机相位及现场种子值不属于已验保证。

作者成功而Apply/绘制失败时保作者与错误，旧图不标新revision；恢复重放真实有序尾/检查点，不重发作者命令。模型播放/暂停/倍率/seek只改运行态，不增作者revision/历史或写DOO/W3E/WPM；场景暂停同时冻水，模型控制不重置水相位。

## 四层贡献与影子

- pathing四entry为selector1/2/4/8、mask ff/ff00/ff0000/ff000000、shift0/8/16/24。Save selector3投影前两byte且含0x40抑制，不是无条件OR。Units只属层4/临时8，不新读/编辑Units或冒完整游戏runtime。
- 原WPM独立保存；冷层从完整W3E、DOO、terrain/pathTex/水/特殊footprint/边界等真实资源重建，不能从合成WPM反推layer1残差。首次真实依赖变化后按暖selector3整grid生成，可能替换原手工WPM；作者净Undo不抹PathingTouched或sticky31派生。
- bshd固定bitmap按实际对象资格与顺序拆挂。Position（含仅Z）/Definition先移旧后加新，纯Rotation/Scale不改bitmap；ShadowOnly不因主mesh不可画丢影子。3bit热饱和保原行为：8重叠删1热236、剩7冷238，不能改宽计数强求热冷一致。
- dshd是显式GenerateShadows的caster资格，普通Add/Delete/变换/Undo链不自动bake；不得仅因该bool拒全部对象编辑。未实现显式bake不扩大普通自动写集；SavedSHD保原字节，receiver和bshd独立。

## 保存写集与保护

R15采用V3 sticky canonical：未触真实special结构时保原尾；首次真实结构接纳后按5F39E0当前runtime原序/count/type/+4/XY写标准尾，inactive不写回，latch不Undo。Place原准入拒绝/None为Noop不flip，Reset失败整笔回滚；失败/CAS/prepare/memo不翻模式。Definition.AuthorKey是runtime canonical编码键，Doc有效尾键在PreserveRaw仍为原tail，SavedTailKey只随成功Save推进；三键不可混名。完整独立审计与新PID已核非零raw+4/重叠/非C冷记录及inactive不复活。DOO纯encoder归C，保存选择/历史/Dirty归A。

| 成员 | 当前写出规则 |
|---|---|
| W3E | 在支持的标准布局内保完整头/作者表及7B未改位；合法append改变表头/长度，不写28B运行结构或法线/point id；未知尾部布局拒绝编辑 |
| DOO | 普通作者继续保原版本、未编辑行/掉落与未知字段；未触special结构保原尾，触及后按有效canonical尾写出。RuntimeAngle不自动改普通作者Angle，特殊尾也无Angle；[0.16独立审计](ACCEPTANCE-0.16.0.md)核整尾及普通entry保护 |
| WPM | 首次真实依赖变化后从暖selector3序列化完整grid；原WPM与冷贡献保持可区分 |
| SHD及其它成员 | 未获对应编辑/派生授权时保原字节；不能因“地形编辑”泛化全部writer |
| 未知成员与512B前缀 | 原包保全，写集外独立审计；不丢用户数据或用新包重建替代保全 |

A.SaveAs在工作线程持操作锁，State/查询可并行读Saving，不持作者State锁执行大图I/O；活动手势拒绝，忙状态ErrBusy。C提供ProtectedPaths，拒原地图、客户端归档和文档基底，失败不标saved。验收副本只写bin新路径，scratch只写tmp，不覆盖既有产物。

[0.16独立审计](../tmp/r15-20261026/root-coordination/audit-save-main-r4/audit-r0.json)中，唯一Save逻辑WrittenMembers为DOO/W3E/WPM，独立ByteChangedMembers同为三者；逐层核完整头、289×7B、4096格selector3、完整特殊尾、普通DOO、其它成员和512B MPQ前缀，同EXE新PID新Doc冷开通过。shore/PRE2本身仍是运行实例，不因其维护新增DOO/W3I/SHD作者写集；本次DOO变化来自真实special作者。

## 持续有效的原生纠错

| 裁决 | 约束与直接依据 |
|---|---|
| V3-R04 chunk bit8 | [同work原始转储](../../../war3dll/work43_v3_kkwe_readiness/ida/n1-20-tick-mask.txt)在条件下读取chunk+77 bit0并调5E8830，反证旧“无读者”；[R11原体纠错](../tmp/r11-candidate/b-readiness-r0/candidate-r0.md)另证5E87B0/5E8830是WPM六贡献，5E8B20是PathModel诊断叠加，不能统称岸浪或据此删派生 |
| V3-R05 Undo树 | [最后输入链](../../../war3dll/work43_v3_kkwe_readiness/notes/n5-kkwe-input-lasthop.md)外层仍有语义待对照，内部group不证明N+2次Ctrl+Z |
| V3-R06 DOO版本 | [writer](../../../war3dll/work43_v3_kkwe_readiness/ida/n4-01-doo-writer.txt)由a3选版本，[doodad serializer](../../../war3dll/work43_v3_kkwe_readiness/ida/n4-02-doo-vtbl.txt)有v8 item表；不按文件名硬定7/9、8/11，不缩全部42B或把byte37泛称skin |
| V3-R10 WPM与荒芜 | [原常量/caller](../tmp/r2-20261023/a-edit/tables-callers-r0.txt)、[footprint写者](../tmp/r2-20261023/a-edit/leaf-567ec0-r0.txt)：5E7BC0分配清零、54A650区域对象通知，不是通用WPM重算。荒芜writer disk0x20/选图与其它伪id分开，按后续实际工具闭包授信 |
| V3-R17/18 影子 | [Undo原链](../tmp/r2-20261023/a-edit/undo-chain-refs-r0.txt)、[固定bitmap合同](../../../war3dll/work18_boundary_oracle/shadowgate3-contract.md)支持显式dshd/热bshd分域，不重烘焙或强求热冷相同 |
| Smooth原核 | [n3-03-tools](../../../war3dll/work43_v3_kkwe_readiness/ida/n3-03-tools.txt)同Stamp先读旧输入到scratch再写，不是Stamp内部Gauss-Seidel；事件之间才累积 |

原裁决编号和其余引用保在[时点研究基线](RESEARCH-BASELINE-2026-10-22.md)，该文旧“当前R3”等状态不作为现状。D-01保渲染/目标域纠错，现行接口见[INTERFACES](INTERFACES.md)。

## 后续完成判据

每个新作者域须连同真实资源、全部子动作/随机顺序、消费者、局部渲染、历史/恢复和写集整体实施验收。R12 Noise、R13岸浪/PRE2/水域高度、R14深浅水/普通cliff水尾及R15特殊地形热作者已完成各自受支持闭环；未覆盖组合与完整目标仍未完成。

原报告与原计划保形成时失败、未执行门和关闭依据，不反写通过；历史入口见[施工索引](CONSTRUCTION-PLAN.md)。文档维护只做静态核对，不冒产品实现或新增功能验证。
