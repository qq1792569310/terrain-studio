# R12／0.13.0：Noise 高度工具完整编辑闭环

2026-10-25。根已按[整批实施授权](../tmp/r12-20261025/root-coordination/implementation-authorization-r0.json)完成原生Noise高度工具，经HTTP/MCP接入作者、全部直接局部派生、历史、恢复和保存冷开，[0.13.0受支持模块验收通过](ACCEPTANCE-0.13.0.md)。计划与实现、修复、实际结果按阶段一起提交，不预填未来提交SHA；完整War3/KKWE目标仍未完成。

## 1. 完整端点与排除范围

本批接通：原 `5A54D0` case3 与 `5A51F0(100)` → 进程共享真实随机事务 → 完整7B low14点与原松弛尾 → 同体TerrainPlan/四层pathing与地面/receiver/崖坡等实际直接消费者 → 单一app队列和真实新帧 → 一笔历史/同Doc暖恢复 → 唯一SaveAs、独立审计、同EXE新PID冷开。

只新增公开 `Tool:"noise"`，复用现有高度笔刷的 `RulesID/Size/Shape` 与 `StrokeID/Sequence/World/Shift`；Shift在Noise中忽略。没有强度、seed、随机状态或客户端规则上传。原水、荒芜等未知消费者资格不放宽，不新增水/shore/special作者、不新增shader或GUI编辑控件/验收。

选择Noise是补齐独立高度算子的完整闭包，不以岸浪缺失或错误函数命名阻断其它作者域。完整War3/KKWE目标保持，Noise本批通过也不等于完整V3或零售整帧1:1。

## 2. 同目标原生事实与采用边界

主证据为A的[完整静态事实](../tmp/r12-20261025/a-native-facts/noise-native-facts-r0.md)，绑定同SHA KKWE PE的[5A51F0原体](../tmp/r12-20261025/a-native-facts/005a51f0.asm)、[5A54D0调用体](../tmp/r12-20261025/a-native-facts/005a54d0.asm)、[初始化/导入/常量](../tmp/r12-20261025/a-native-facts/pass-r1/evidence-r0.json)和[原调用链接](../tmp/r12-20261025/a-native-facts/links-r0.json)；[旧工具全文](../../../war3dll/work43_v3_kkwe_readiness/ida/n3-03-tools.txt)用于交叉定位。[独立固定向量](../tmp/r12-20261025/a-native-facts/noise-fixed-derivation-r0.json)与产品计算分离；原PE、旧研究与旧封存保持只读。

| 原事实 | 本批实现约束 |
|---|---|
| 初始化 `5A4E50/80/B0` 及表 `7A64BC/C0/C4` 绑定正/负端与量化步长 | `k=f32(128*f32(0.05))=6.400000095367432`，原正/负端为+64/−64；不从Misc或公开请求取强度 |
| `5A51F0(100)` 得N=20，一次MSVCRT rand后取 `j=rand()%20` | 复用既有 `Transaction.Range(0,20)`，每实际选点一次；j为0..19，不是0..100均匀采样，也不包含+64端点 |
| bias为 `f32(−10*k)=−64`，返回x87表达式 `j*k−64` | 保末尾扩展算术后进入原高度setter，不能先额外f32截断随机偏移或改变取整/量化点 |
| 原X外/Y内、先圆/方选择闸再抽样 | 保每次实际调用顺序；越界裁剪/非选点不抽；Noise不读取Shift，不复用Raise反向含义 |
| case3共用原高度写回与松弛尾 | 不绕过现有low14位保全、坡度/层级约束、完整halo、TerrainPolicy、pathing与预算预检 |
| IAT75930C为MSVCRT.rand、75934C为_ftol，原半开helper已闭 | 不新增随机算法或公开seed；失败Abort不推进进程流，成功抽样按真实顺序提交，Noop/重放/UndoRedo分别核 |

本批参考环境和原有V3兼容边界仍按既有高度/随机实现，不把静态PE/产品CPU验证冒原现场FP/CRT/locale或零售运行证据。

## 3. 所有权与实际路径

固定A `/root/v3_native_sol`、B `/root/v3_render_sol`、C `/root/v3_integration_sol` 均GPT-6.1 Sol/max，复用不派生。根只协调、审定、集中验收与串行Git，跨界实现仍归类型owner。

| owner | 实际源码/合同/工具范围 |
|---|---|
| A | M `internal/editdoc/types.go`（BrushNoise）、`brush.go`（随机资格/事务）、`brush_height.go`（显式传tx及Noise分支）；N `brush_noise.go`（唯一原量化薄核）；M `internal/observe/brush.go`（高度准入）。MCP发现枚举 `internal/observe/mcp.go` 与能力声明 `routes.go` 已作为同能力必要接线审定纳入白名单。Save生产与kkwerand.Range无需改 |
| A合同 | N `internal/editdoc/brush_noise_test.go`、`brush_noise_reference_test.go`、`noise_save_test.go`、`internal/observe/noise_brush_test.go`；M `internal/editdoc/brush_reference_test.go`用于完整独立参考回调、`internal/observe/brush_test.go`把旧noise非法样本改为真正未知值。实际13路径及静态结果见[A READY](../tmp/r12-20261025/a-native-facts/code-ready-r0.json) |
| B | N `internal/render/terrain_noise_test.go`、`renderer_r12_gpu_test.go`；M `build/windows/version.rc`、`scripts/build.ps1`、`scripts/verify-related.ps1`；不改render生产或shader |
| B独立工具 | 新 `tmp/r12-20261025/b-acceptance-fixture-r0/` 下main/noise/terrain/pathing/raster/audit及README，只复用底层归档/格式；输入/地图/像素/保存审计产物在新bin候选目录 |
| C | M `internal/app/types.go`（Version=0.13.0）；N `internal/app/noise_integration_test.go`；本计划与AGENTS/README/CONSTRUCTION/INTERFACES/PROTOCOL/D-01/D-02七现行文档及新0.13验收报告。不改GUI工具列表或放宽sceneimport政策 |
| C验收助手 | 原 `tmp/r12-20261025/c-http-acceptance-r0/` 保留；成功流程用新 `tmp/r12-20261025/c-http-acceptance-r1/`，仅精确修PNG POST 201及核实际路由状态。实际PNG/唯一SaveAs仅新bin路径，旧助手/证据不覆盖 |

本阶段app的通用BrushBegin克隆/worker直达A，7B/Plan/派生/恢复没有新增Noise渲染位。实际范围按根冻结路径实施，不为测试方便扩作者域。

## 4. 随机、作者与资源合同

- Begin只固定设置、不抽样、不增作者revision；每Stamp用同进程随机事务，按原选点顺序抽样、写候选、松弛、计划完整派生/预算、核政策后一次发布。失败不推进随机/作者/历史；成功Noop的真实draw、手势序号和memo必须按原调用语义保存。
- 同CommandID同完整请求重放不重抽，返回有限空delta/原元数据；旧/未来CAS失败不静默改正文。Undo/Redo恢复完整前后点与真实派生，不重新运行Noise；不同Doc共享Process，不用文档私有seed。
- 公网Noise正文拒绝Texture/Cliff/Ramp及其它作者混入；普通Size/Shape/RulesID有效域不改。REST和MCP声明与实际准入一致，沿原严格重复/未知字段、null、身份和有界解码。
- 只写low14高度；其它6B/高度高位、完整Ground/Cliff表、DOO/Special与原资源保持。受信完整冷规则、真实消费者资格和全halo不因新工具放宽；坏读/坏值不降格。
- B消费真实作者净证和同体TerrainPlan；局部Maintenance、Scope/Coverage、旧flight/lease、失败重试、三checkpoint与完整tail沿0.12合同。恢复保作者与暖运行态，不重发Noise命令或冷重置随机/相位。

## 5. 改动到直接相关验证

全部实现和语法/格式核完成后，由根冻结有限直接集合。[逐名实际覆盖](../tmp/r12-20261025/root-coordination/cpu-race-final-coverage-r0.json)为CPU/race每模式32主99子、四包通过，包含下列10新主与22直接旧主；不运行全仓矩阵。

| owner | 新CPU/race主 |
|---|---|
| A | `TestR12NoiseNativeReference`、`TestR12NoiseStencilEdgesAndShift`、`TestR12NoiseRandomTransactionsAndDualDocument`、`TestR12NoiseHistoryReplayNoopAndBudgets`、`TestR12NoiseSaveWholeGridAndUnknownMembers`、`TestR12ObserveNoiseStrictBodiesAndMCP` |
| B | `TestR12NoiseHeightConsumerIndependentReference`、`TestR12NoiseScheduledCheckpointTailAndRetry` |
| C | `TestR12ControllerNoiseQueueOwnsPayloadAndPublishesPlan`、`TestR12ControllerNoiseBackpressureAndRecoveryKeepAuthorState` |

A按共享高度/随机/MCP接线核6新＋11旧，B按low14消费者/调度/receiver核2新＋7旧，C按队列/背压/恢复核2新＋4旧。各模式沿23首轮＋8 render-r1＋1 receiver-r2的最后真实来源闭合，未在最后源码全32重跑；race无DATA RACE。逐名、包、实际来源和执行身份统一以覆盖文件为准，旧设计候选不代替最终集合。

CPU固定seed原随机序列与独立原体参考验证精确Noise数学、原选点/边界/Shift、松弛、非low14保全、成功/失败/Noop随机、双Doc、幂等/历史/预算和完整保存。新测试不能调用产品Noise核生成expected，旧共享独立参考的修订范围须显式登记。

## 6. 唯一必要真实GPU门

唯一主 `TestR12NoiseActualVulkanAuthorDerivedRecoveryAndLifetime` 已实际通过[5copy＋1nocapture/8控制点](../tmp/verification/r12-noise-gpu-r0/summary.json)，RGB±2、alpha严格。使用真实Vulkan与present observer，输入/独立像素在首次产品GPU之前由根[冻结](../tmp/r12-20261025/root-coordination/gpu-input-freeze-r0.json)；未跑R11二十图矩阵或重编无改动shader。

| 阶段 | 真实行为 |
|---|---|
| G00 copy | 固定seed、普通干陆、暂停与同相机；logical cold后真实维护，基线完整身份与独立控点 |
| G01 copy | 真实Noise作者先比独立7B金值，再Apply/维护；新revision被真实scope coverage覆盖，图像证明高度/normal结果 |
| N00 nocapture | G01前冻结、保lease并实际提交旧packet，随后Noise/维护/G01；G01后核旧packet自身fence完成与冻结上传字节，不在新图后提交旧图 |
| G02 copy | Undo完整回基线，新revision/新票据/新图，不复用G00 receipt |
| G03 copy | Redo回冻结Noise after，不重抽随机，图像与G01对应 |
| G04 copy | 同Doc新owner/Scene，真实checkpoint和完整tail恢复；新completion＋present与图像证明，不重放作者 |

独立工具不得导入产品Noise/cliff/pathing/render生成金值，不读got反补expected；保primitive/输入SHA/可见性与安全边距证明，容差事前裁定。此门证明本Vulkan消费者，不冒原D3D8/零售整帧等效。

## 7. HTTP/MCP、保存与新PID

真实产品保持正常GetTickCount初始化，无seed API或种子窗口反推。固定seed的CPU/GPU数学证明与真实HTTP编辑闭环分层；HTTP实际after是持久化/历史观测基线，不能冒精确随机数学golden。

B独立生成小型普通干陆图，无水/special/荒芜/caster等额外域，真实冷资源仍完整读取，另一次audit-original独立全读原包。原图只读，所有新产物在新bin候选目录，不覆盖旧图/证据。

| 阶段 | 直接验收与证据 |
|---|---|
| P00 | 同一新EXE空进程，核PID创建身份/选源；HTTP Open、暂停/固定相机、完整7B与selector3 WPM基线、新PNG |
| P01 | REST/MCP发现Noise及严格格式负例；真实begin/stamp/end，核终态/实际净证/维护coverage/新completion＋present/Noise PNG。若合法Noop记录原件，按事前有界策略继续同一手势；不能把全Noop冒可见编辑通过 |
| P02 | 同CommandID重放与旧/未来CAS执行终态核；正文/手势保持，不因轮询或助手失败重复作者写入 |
| P03 | Undo整笔回完整基线，取新revision基线PNG；Dirty/DerivedDirty按真实暖派生，不硬写全false |
| P04 | Redo逐字回P01 after并取新图，不重抽随机 |
| P05 | 同Doc恢复，新Scene/新帧票据及PNG，作者/历史/暖派生保持 |
| P06 | 唯一一次HTTP SaveAs到新bin副本，核SaveReceipt实际逻辑写集；W3E必写、WPM仅按真实PathingTouched决定。独立audit-save始终核完整W3E/WPM、非写成员/未知成员与512B前缀，内容不变不能替逻辑写入证据 |
| P07 | 正常关首进程，同EXE新PID冷开副本，新Doc核完整作者/WPM、固定相机暂停下新PNG；退出/crash与剩余进程另记 |

实际P00–P07共8阶段/6PNG、一次Save通过，begin REST/stamp真实MCP/end REST。独立保存工具把P01完整7B作为明确持久化观测基线，从原包/副本独立重算selector3 WPM；不调用产品pathing/planner或借SaveReceipt冒字节审计。PNG比较为基线↔Undo、Noise↔Redo/同Doc恢复及冷开，均核各次真正新票据，不以相同哈希替代；实际身份见[验收报告](ACCEPTANCE-0.13.0.md)。

## 8. 版本、保护与结果维护

C的app.Version与B的PE/build/verify同步0.13.0；构建和验收以真实selected-input fingerprint/主包和实际EXE身份记账，不预填未来提交SHA。阶段最终提交后只核同源输入；没有新变化不为维护SHA重复构建或重测。

临时脚本、日志、诊断仅本项目tmp；EXE/冻结包/PNG/SaveAs/独立审计仅新bin目录，均忽略。不新增/修改项目外文件，不动原地图/客户端、旧报告/R1–R11计划、历史失败与封存产物。修复按owner完整实施，根集中直接复验、串行中文Git，不push/tag或改写历史。

岸浪/PRE2仍是明确后续范围，但`5E87B0/5E8830`已证为WPM六贡献，`5E8B20`为`CT+2416&4`下PathModel诊断叠加，不能继续混称岸浪或据此证明其为水/ramp作者先决；[现有原体纠错](../tmp/r11-candidate/b-readiness-r0/candidate-r0.md)保来源。水作者的实际资源、类型生命周期和必需消费者留独立完整核定，本批不施工。

本计划已按审定范围完整实施、先静态再集中相关验收；结果与实现/修复共同提交。后续新增域继续采用完整模块、直接相关验证与实际证据，不自动扩本阶段。

## 9. 实际验收与失败关闭

[根最终汇总](../tmp/r12-20261025/root-coordination/final-concentrated-results-r0.json)闭合本版受支持模块。实际EXE为18702336B、SHA256 `a83478a7b2ad3733daedd1b07821743baafb7594302309018732cb3fb759a48c`；产品2019项、独立工具830项编译输入保持，测试/助手修复没有改生产或重建。基线HEAD加工作树输入才是实际源码身份，不以目录基线SHA冒干净源码构建。

首轮`undefined native`使render9主未执行；修后八主过、一receiver临时返回数组误读由仅测试修复关闭。r0 HTTP助手误拒正确PNG POST 201，已产生真实F00但未发Noise/Save；r1精确修复后新PID/新输出完成。原失败、旧报告/R1–R11计划和25项保护原件保持，不能回写为未失败或未渲染。

唯一SaveReceipt逻辑WrittenMembers=W3E/WPM、PathingTouched=true；独立ByteChangedMembers只有W3E，原4112B WPM保持。完整289点/4096格及同EXE新PID新Doc冷开通过，三个受控PID均exit0/crash0、残留0。精确分源、票据、独立审计及尚未完成范围见[0.13.0报告](ACCEPTANCE-0.13.0.md)，不冒全量V3或完整原生1:1完成。
