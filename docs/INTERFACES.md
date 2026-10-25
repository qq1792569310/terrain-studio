# V3 当前接口与所有权

2026-10-25 更新。最新已验接口基线为[0.13.0](ACCEPTANCE-0.13.0.md)，[R12 Noise](R12-NOISE-EDITING-PLAN.md)复用既有高度DTO、队列、同体计划和保存接口，完整受支持闭环通过。本文保当前依赖与协议约束，类型全文直接链接源码，旧声明与形成时差异由Git/原阶段计划追溯。

## 依赖方向与 owner

nativehost/observe调用app，app分别调用editdoc、sceneimport和render；editdoc只依赖相应原生纯核，sceneimport可产出render DTO。observe只接app.Observation，app是宿主桥；editdoc不依赖render，原生纯核不读取资源或宿主状态。sceneimport提供受信冷定义、资源和能力，render只消费已准备输入。

| owner | 范围与接口入口 |
|---|---|
| A `/root/v3_native_sol` | 原生纯核、[editdoc/types.go](../internal/editdoc/types.go)、[Document](../internal/editdoc/document.go)、[TerrainPlan](../internal/editdoc/terrain_plan.go)、[observe](../internal/observe/types.go) |
| B `/root/v3_render_sol` | [render/types.go](../internal/render/types.go)、局部 Apply/调度/恢复、GPU资源/旧flight与构建PE接口 |
| C `/root/v3_integration_sol` | [app/types.go](../internal/app/types.go)、[sceneimport.Prepared](../internal/sceneimport/import.go)、资源/能力/桥接/宿主及文档 |

固定三owner均Sol/max、不派生；根只协调、源审、集中验收和串行Git。新增跨界类型先冻结签名、所有权、错误和预算，再由类型owner实现；不从长期所有权推导本批授权。

## 权威作者与历史

Document唯一持有DocID、作者Revision/SavedRevision、完整W3E 7B点/原表、DOO作者身份、历史、四层pathing及原包保护。公开核心为 Open、InitialScene、Apply、BeginBrush/StampBrush/EndBrush、Undo/Redo、State、矩形查询、SaveAs与Close；当前签名见[作者实现](../internal/editdoc/document.go)、[笔刷](../internal/editdoc/brush.go)、[查询](../internal/editdoc/query.go)、[保存](../internal/editdoc/save.go)。

- Meta为CommandID与ExpectedRevision；app另核DocID。成功/Noop命令先memo后CAS，同请求重放不重放delta；失败不消费成功memo。
- TerrainPointChange保存完整Before/After [7]byte；DirtyMask描述类型化潜在派生域，不授予写位权限。对象Updated保存前后正文，ObjectEvents保实际拆挂顺序。
- 一个手势分多Stamp即时发布，外层一次历史；取消只终止输入、保已提交可Undo。历史预算整事务预检，不能截断既有历史。
- Apply/Undo/Redo在任何作者页、历史游标、随机状态或贡献发布前，完整核意图、实际点、全部halo、政策与预算；未支持真实消费者整事务拒绝。
- 作者稳定Handle与运行slot/generation分别表达。RuntimeAngle为权威运行角，冷兼容只做一次；运行态角变化不冒DOO作者字段变化。

已验工具为Raise/Lower/Plateau/Smooth/Noise五高度、普通texture、blight、cliff五算子和ramp。Noise复用low14、共享随机事务、历史与原直接派生，忽略Shift，无公开强度或seed。水word/WaterFlag及独立special作者仍无授权入口；不能因renderer能消费原有数据而放开其写位。

## 同体地形计划与暖态

[TerrainPlan](../internal/editdoc/terrain_plan.go)封存真实前后Surface/Blight/Layer/Author/Palette键、事件Order、Scope、Schedule、路径依赖和资源成本；opaque计划由A生成，公网不能填自证键。C消费同体计划适配B，不凭工具名重推近似变化，B独立核7B净证和真实接纳边界。

[TerrainRuntimeBinding](../internal/editdoc/cliff_rules.go)把受信冷Catalog、Surface及预算接口一次绑定作者；[app/terrain_plan.go](../internal/app/terrain_plan.go)、[deltas.go](../internal/app/deltas.go)接入同一尾链。首次logical cold、PN-up/bounds bootstrap和后续Maintenance分别识别；完成帧须覆盖真实目标scope，不能把旧scope结果当新执行完成。

完整MaterialUniverse由C冷准备。作者GroundIDs可合法append且保完整原序/重复/首匹配；每块BuiltPalette与Executed缓存独立。纯表变化可有作者revision/保存头变化而无空点历史，Undo不缩sticky表。真实normal tag直接取index，stock0为FF，CornerMask与F0空组标记分域。

成本区分累计分配、同时峰值、返回后保留与导出；候选/实例限额、共享根并集、三checkpoint与四尾信用按真实生命周期预扣，不用提高限额或清空旧尾逃避。详细冻结合同与实测限制见[0.12报告](ACCEPTANCE-0.12.0.md)及其两份修复计划。

## 受信资源与能力

[Prepare/PrepareRecovery](../internal/sceneimport/import.go)在后台准备独立候选；地图优先，明确缺失才进入客户端归档优先序，坏读/坏容器不换来源。每份已消费定义/纹理/模型保实际路径、来源、长度/SHA和字段状态；缺、空、稀疏、坏值不混淆。没有新模块消费者的未来字段不半接。

[CapabilityManifest](../internal/sceneimport/capabilities.go)、[TerrainPolicy](../internal/sceneimport/terrain_policy.go)、[topology政策](../internal/sceneimport/topology_policy.go)核同Doc、真实调用期View、完整实际闭包、已准备资源与消费者。借用View同步只读、调用后失效，不retain、不重入Document、不做I/O；HTTP客户端bool不能授予能力。

Profile只有实际主网格/全部消费者、pathing/footprint与固定shadow已知且完整准备后才Editable；不再沿用R1“只能pathing=none”的旧限制。unknown和未支持FX继续明确拒绝。Special pathing footprint不能替代实际模型XY读取范围。

冷摘要是来源事实，不是当前热几何全文。普通水当前按原WaterFlag创建完整首类型；干图首次加水尚需新模块完成资源准备。水/shore/special作者资格只按其完整实现授信，不随现有RampReady自动泛化。

## app、renderer 与宿主

[app.Command/Job/Snapshot/Observation](../internal/app/types.go)是唯一公开桥；队列64、Job元数据128，公开delta最多256项并标截断，作者事务正文保持完整。观察协议和六MCP工具见[协议](PROTOCOL-AND-EVIDENCE.md)，类型实现仍归A的observe。

worker持有作者顺序并执行Open/Save/恢复；宿主owner线程执行renderer安装/Apply/绘制/GPU操作。冷候选按load generation接纳，过期独立候选可丢弃，同Doc恢复不得误关仍被当前使用的Document。

[render.InitialScene/ChangeSet/FrameIdentity/Receipt](../internal/render/types.go)区分DocID、作者revision、Scene/Token/View/ViewEpoch、相机、环境、SimulationRevision/SampleSerial。ApplyAccepted不等于完成；真实completion和present齐全且身份匹配才发布新帧。共享backing仍由旧flight/lease持有时不可覆盖。

模型/水时钟、当前Surface/Blight暖态、饱和bshd、调度checkpoint与未Apply有序尾在同Doc恢复保持；新Doc重开才冷建。Pause不Advance(0)重置相位，模型seek/倍率不改水相位；联合sample整帧成功后发布。

## 保存与生命周期

A.SaveAs管理原包、未知成员和实际写集，C提供ProtectedPaths并在后台调用。原地图及客户端归档只读；保存不持State锁做大I/O，State可读Saving，编辑可ErrBusy，活动手势先明确结束。

W3E以完整作者7B和原表序列化；DOO保版本、未编辑行与Special尾；首次真实pathing依赖变化后由暖selector3生成完整WPM，不能净Undo后换回旧冷WPM。SHD未编辑保原字节。SaveReceipt报告逻辑WrittenMembers，独立审计另核实际内容和非写成员，两层不能互证。

新EXE/PNG/SaveAs验收副本写bin，日志/诊断/scratch写tmp，不覆盖旧产物。关闭先observe.Server.Close再Controller.Close，GPU资源由owner线程依真实flight退休。完整保护约定见[AGENTS](../AGENTS.md)。

## 当前证据边界

0.13相关CPU/race每模式32主99子、四包，唯一GPU 5copy＋1nocapture/8控制点，HTTP/MCP 8阶段/6PNG、唯一保存/独立审计和同EXE新PID冷开均通过；精确分源与未重跑域见[验收报告](ACCEPTANCE-0.13.0.md)。SaveReceipt逻辑写W3E/WPM而独立字节改变仅W3E，不能互换两层证据。这不是全量V3、完整KKWE编辑语义、原D3D8/零售客户端整帧等效或真实heap峰值结论。历史接口与失败不反写，阶段入口见[施工索引](CONSTRUCTION-PLAN.md)。
