# 0.14.0 验收：真实岸浪、必要PRE2与水域高度闭环

2026-10-25。**R13受支持端点已验收通过；完整War3真实渲染1:1与KKWE全部编辑目标仍未完成。**根的[最终汇总](../tmp/r13-20261025/root-coordination/final-acceptance-r0/rollup.json)记录`stageAccepted=true/fullObjectiveComplete=false`。本报告与[R13计划](R13-SHORE-PRE2-PLAN.md)、实现及修复按同一阶段提交，不预填未来提交SHA。

## 实际产品与输入

| 项目 | 实际身份 |
|---|---|
| 产品 | 19168768B，AMD64、GUI、版本0.14.0；[production-r2](../tmp/r13-20261025/root-coordination/production-r2/build-result.json) |
| EXE SHA256 | `7154a86b529fbd1e5ff98d0e5ca5ec041236a9404f953c18557a3597c4de3a6d` |
| 编译来源 | 基线`c354c8f00aaf5b74b62fda9bc7f85a0128a8a81d`加实际工作树；2046项真实编译选源保持，不把基线HEAD冒完整源码 |
| 产品文件指纹 | 653文件，`6eae853199f1c4c277ce31394db473ccaa85889ad018ebbf76a994e1bfde598c` |
| HTTP原图SHA256 | `c39916f4890d0565a80bcac0daafb628c274db7fd04455b64c575a46b90d4923` |
| 唯一保存副本SHA256 | `f3127f635408a815edaf957a9515542565faef2053ac85cd30a80fe49617590b` |

最终HTTP使用[fixture-r2工具](../tmp/r13-20261025/c-acceptance-fixture-r2/README.md)与[HTTP-r3助手](../tmp/r13-20261025/c-http-acceptance-r3/README.md)。[独立生成及原图审计](../tmp/r13-20261025/root-coordination/independent-inputs-r2/summary.json)通过后才[冻结新输入](../tmp/r13-20261025/root-coordination/http-input-freeze-r2.json)并启动新PID；未用产品got生成期望。

17×17小图有289个完整7B点、64×64共4096格WPM。中心9×9已有WaterFlag，未标水ground初高0，采样平台独立设64；全部水字仍为实际RawWater8550，Water.slk类型height及StaticZ余量保持。plateau只改已有flag区域内部3×3的ground，岸浪独立拓扑由36变48。

## 本版实现

- 同KKWE目标的三族shore资源、实际mask/旋转/变体、weighted Stand、实例建更退、局部Schedule消费与水/模型pose；没有把岸浪写成DOO作者实体。
- 普通MDX、混合模型与纯效果共用独立PRE2定义及真实模拟/动画、逐emitter纹理、材质、common24B kind2排序和GPU quad消费者；不要求虚构主网格。
- 宿主进程唯一FIFO串行作者与FX事件，保共享CRT、实例局部流和共享aux三域。GlobalStep先于维护及pose；原Publish可立即Step，暂停跳过Step，draw/capture重试不推进。
- 既有Raise/Lower/Plateau/Smooth/Noise接完整水/邻水135约束；Open只选择登记的on/off profile，缺省on明确采用原fallback，未读取原机配置。raw `edit.Height`仍限原干陆及完整halo。
- Document封存原笔画`HistorySource`，区分高度/材质、Topology、Ramp、RawHeight和Unknown；scheduled的Topology维护分类不再误挡高度历史，也不授予普通cliff水尾资格。
- 同Doc暖恢复保water phase、shore实例、粒子/池/membership/随机与尾链；实际帧`PRE2SampleHash`绑定packet/flight完成票据，与逻辑SystemDigest分域。

## CPU、race与唯一GPU

[逐名有效覆盖r2](../tmp/r13-20261025/root-coordination/cpu-race-effective-coverage-r2.json)为CPU/race各**96唯一主、0 skip**。前驱79按29＋43＋6＋1实际来源收口；历史来源修复集中23主各54子全过，其中替换6主、新增覆盖17主。结果按真实来源合并，没有在最后源码整套重跑96主；race无DATA RACE。

直接合同覆盖定义/原生浮点/三域随机、Held→Active→Retired、原发布顺序、预算/旧正文、实际资源和坏资源资格、两profile、作者来源/历史/保存、局部派生及恢复。完整名单和各次诊断以覆盖记录为准，本次没有全仓测试或无关大矩阵。

[唯一Vulkan主](../tmp/verification/r13-pre2-gpu-r0/summary.json)`TestR13PRE2ActualVulkanSourcesMaterialsAndFlights`实际执行通过，5copy＋1nocapture。G00/G01/G02/G03/G04与N00覆盖generic合法零段、world/fog、实际shore模型、退休、暖GPU恢复及旧packet寿命。

[事前独立GPU输入](../tmp/r13-20261025/root-coordination/gpu-input-freeze-r1.json)含9控制点，RGB±2、alpha严格；实际三槽flight配置及相应slot票据通过，不冒三份物理同时在途。该GPU结果保原r1输入和源码来源，未因后续资格/输入工具修复重复执行，也不冒新HTTP夹具已跑同一GPU矩阵。

## 真实HTTP/MCP、新帧与保存

| 流程 | 实际结果 |
|---|---|
| [main](../tmp/acceptance-0.14.0/r13-http-main-acceptance-r2/main-result-r3.json)，PID201336 | P00–P07八阶段、5PNG通过；默认on、严格负例/CAS/重放、真实岸浪生灭、Undo/Redo、暖恢复与唯一Save |
| [off](../tmp/acceptance-0.14.0/r13-http-profile-off-acceptance-r1/profile-off-result-r3.json)，PID198004 | 显式off、2PNG通过；同中心on下限−64，off十stamp至−97.25；不Save |
| [冷开](../tmp/acceptance-0.14.0/r13-http-reopen-acceptance-r0/reopen-result-r3.json)，PID136176 | 同EXE新PID、新Doc，P08/第6张主流程PNG；保存全作者/WPM、岸浪拓扑和合法冷phase通过 |

plateau由begin REST、sample/target真实MCP、end REST进入同一作者队列；sample严格Noop并推进Sequence，target才提交9点。每阶段核完整289点、4096格WPM、实际shore拓扑及匹配的新revision/frame票据，PNG的PRE2 hash与完成Receipt和响应头交叉核对。

主流程5PNG＋冷开1PNG＋off2PNG，共8PNG。根[实际看图记录](../tmp/r13-20261025/root-coordination/final-acceptance-r0/visual-qa.json)核6个不同场景：基线、岛升与新岸浪、Undo、暖恢复、冷开和off降低；岛升/退及岸浪泡沫可见。暖恢复PNG与Redo实际SHA相同；冷开按作者/拓扑/合法phase判断，不要求旧动态PNG字节一致。计数和hash没有替代看图或原生对照。

根独立扫描六个HTTP进程的实际提交记录，Save请求恰好1次。保存前Document.PathingTouched=true，真实SaveReceipt.WrittenMembers为W3E/WPM；[独立保存审计](../bin/0.14.0/acceptance/r13-http-main-r2/independent-save-audit-r0.json)通过：

- 完整W3E与保存前作者相同，暖selector3全4096格匹配。
- ByteChangedMembers为`war3map.w3e`、`war3map.wpm`，本版WPM字节确有变化。
- 原512B前缀、写集外成员与未知正文保持；唯一保存后才同EXE新PID冷开。

## 修复与原件

原编译阻断、A/B/C测试前提错误及助手问题均保原始失败；相关合同完整修复后由根集中直接复验，不用最后通过覆盖原失败。C首次import变参重名、相机度/弧度和Held80激活前提分别修复，未据测试got删真实粒子断言。

真实HTTP曾发现水域高度Undo被广义Topology分类误拒；A补受信入栈来源及预算，C保完整7B/资源/halo核验后按原来源准入，23主及新HTTP实证闭合。普通cliff即使只有低14净变也不因历史分类取得水作者资格。

旧fixture-r0曾错误要求水面精确0；r1保合法量化余量，但其低于原135邻水下界的39个干邻点使同高plateau共尾合法归一化。[独立原证](../tmp/r13-20261025/a-native-facts/plateau-sample-audit-r0/facts-r0.md)先算后比现场，r2改事前冷初高并重算全部独立期望；旧图、金值、失败及GPU输入未被替换。

[最终保护核对](../tmp/r13-20261025/root-coordination/final-acceptance-r0/preservation.json)确认2046项实际编译选源、42旧保护文件的尺寸/SHA/mtime、14旧独立输入及8新独立输入保持。

六个已记录HTTP临时PID均已受控结束；[最终三PID记录](../tmp/r13-20261025/root-coordination/http-final-controlled-stop-r0/stop.json)与前置记录均为exitCode=-1/crashBytes=0。本轮只验收了测试进程清理，没有把Stop列为正常GUI关闭、无崩溃完整运行或宿主析构验收。

## 兼容裁决与未完成范围

RuntimeSourceKey按可信实际源与内容归一、排除纹理覆盖；有限Doc资源owner释放prototype，Retired引用保冷定义/纹理及计账。这是明确V3缓存策略。原KKWE request去扩展键、hash/字符串比较与全局关闭已有静态证据，Doc卸载精确门仍不冒完全1:1。

PRE2固定VIEW法线经当前相机正交转置转入Unit light域，是本版明确采用的V3光照桥。原Gx光照传输尚未完整闭证，当前GPU控制点和真实图像不构成原D3D逐像素1:1证明。

合法TimeMiddle0/age0可产生原NaN sample/quad，正文和hash保持；PRE2 shader裁去非有限primitive是V3安全消费裁决，未实机证明与原D3D逐像素等效。

深浅水三段、普通cliff水尾、首次水型激活与低18写身份仍未完整接产品；[后续原PE补证](../tmp/r14-20261025/a-native-facts/water-repair-facts-r0.md)已静态闭5F0990等核心，不能把静态事实写成本版功能。未验大图冷加载低18alias边界，不把Sha行数类推为同时多类型要求；PREM/RIBB/附件、环境天气/局部灯、special独立作者及原生整帧对照仍须后续阶段。

本次没有GUI地形编辑验收、全量套件、普通FPS对比或大图峰值结论；没有零售War3/D3D逐像素1:1结论。阶段完成不等于完整目标完成。
