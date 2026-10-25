# V3 当前接口与所有权

2026-10-26 更新。最新已验接口基线为[0.15.0](ACCEPTANCE-0.15.0.md)：深浅水、普通cliff水尾、首水、Cliff头、Native已证域及全部直接历史/恢复/保存闭环通过。本文保当前依赖与协议约束，类型全文直接链接源码，旧声明与形成时差异由Git/原阶段计划追溯。

[R15／0.16](R15-SPECIAL-AUTHOR-PLAN.md)已整批静态交付，根类型静态已过，功能待集中验收；本页新增签名均是已接源码的施工合同，根整批类型静态已过、功能未验，最新已验仍为0.15。

## R15冻结接口与所有权（静态已交付/功能未验）

完整声明见[A exact r1](../tmp/r15-20261026/a-interface-r1/api-r1.md)和[C跨层合同](../tmp/r15-20261026/c-audit-r1/runtime-api-contract-r1.md)。Action为`special.edit`，`Command.Special.Steps`有序且每步唯一Place/Remove/Reset：Place{TypeID,World[2]}、Remove{Handle}、Reset{Handle,TargetTypeID,World[2]}，不加Angle/Scale/Z/seed/raw+4。Place拒绝/None是Noop不flip；Reset失败整笔回滚，公有Remove/Reset只授当前原生首origin Handle。

A定义`SpecialEdit`、`ApplySpecial`、唯一动态`special.Definition`与`TerrainPlan.SpecialTransition()`，C实现固定完整cold universe和`SpecialCatalogProvider`三法（ResourceUniverseKey/QuoteSpecialCatalog/CompileSpecialCatalog）、同FIFO桥和纯DOO encoder；B沿同体Plan验证/Quote/Build/CP，不增平行SpecialPlan或普通Object链。cold先纯admission探测实际active，再准备资源与唯一CompileCold；不把热C类门反加旧冷尾，也不从盘补Native未知。

只读为`ReadSpecial`/`ReadSpecialChoices`，A定义DTO及observe路由，C实现controller；分页绑Doc/revision/TerrainOrder。A在同一Doc State头新增只读TerrainOrder，C透传，客户端先读`state.Document.TerrainOrder`；作者已提交/GPU失败时不拿落后的render scope或LastJob猜ExpectedOrder。GET `/v1/special`、`/v1/special/choices`与MCP `v3_special_read`/`v3_special_choices`已接源码、尚未验收，旧Snapshot.Special仍保冷事实。Definition.AuthorKey/B SpecialAuthorKey为runtime canonical尾SHA；Doc effective/saved尾键另域，纯canonical规范化可作者变版而B两键未变。普通B桥top/完整GUI射线/全图offset继续全局待办，不新增SurfaceQuery。

普通MDX与shore共用真实消费者，独立PRE2Definition允许纯效果；五height接完整水/邻水约束。Open profile登记on/off，Brush不接任意bool/rules。资源预冷、实例创建、三域随机、phase及GPU退休分别持有；R14受支持源/作者/派生/恢复/保存身份已验，完整目标及未覆盖域仍分开。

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
- `HistorySource`在接纳作者入栈时封存，Undo/Redo只回放既有net；scheduled的Topology维护Kind不能代替原操作来源。仅HeightMaterial来源且完整7B合法可获水高度消费者资格，Topology/Ramp/RawHeight/Unknown不获该例外。
- Apply/Undo/Redo在任何作者页、历史游标、随机状态或贡献发布前，完整核意图、实际点、全部halo、政策与预算；未支持真实消费者整事务拒绝。
- 作者稳定Handle与运行slot/generation分别表达。RuntimeAngle为权威运行角，冷兼容只做一次；运行态角变化不冒DOO作者字段变化。

已验工具为五height、texture/blight、cliff五算子/ramp及deep/shallow。Noise复用low14/共享随机事务并忽略Shift，无公开强度/seed；deep/shallow仅通过受信Water{CliffID}与opaque Origin授水word/WaterFlag，普通cliff水尾亦核真实Origin。当前0.15独立special作者无入口；R15已接源码待集中验收，renderer能力不自行授写位。

## 同体地形计划与暖态

[TerrainPlan](../internal/editdoc/terrain_plan.go)封存真实前后Surface/Blight/Layer/Author/Palette键、事件Order、Scope、Schedule、路径依赖和资源成本；opaque计划由A生成，公网不能填自证键。C消费同体计划适配B，不凭工具名重推近似变化，B独立核7B净证和真实接纳边界。

[TerrainRuntimeBinding](../internal/editdoc/cliff_rules.go)把受信冷Catalog、Surface及预算接口一次绑定作者；[app/terrain_plan.go](../internal/app/terrain_plan.go)、[deltas.go](../internal/app/deltas.go)接入同一尾链。首次logical cold、PN-up/bounds bootstrap和后续Maintenance分别识别；完成帧须覆盖真实目标scope，不能把旧scope结果当新执行完成。

完整MaterialUniverse由C冷准备。作者GroundIDs可合法append且保完整原序/重复/首匹配；每块BuiltPalette与Executed缓存独立。纯表变化可有作者revision/保存头变化而无空点历史，Undo不缩sticky表。真实normal tag直接取index，stock0为FF，CornerMask与F0空组标记分域。

成本区分累计分配、同时峰值、返回后保留与导出；候选/实例限额、共享根并集、三checkpoint与四尾信用按真实生命周期预扣，不用提高限额或清空旧尾逃避。详细冻结合同与实测限制见[0.12报告](ACCEPTANCE-0.12.0.md)及其两份修复计划。

R14具体实现桥见[运行API补订](../tmp/r14-20261025/c-runtime-api/runtime-api-contract-r1-implementation.md)：InitialScene统一持NativePoints与WaterResources；ChangeSet传A opaque NativeDelta，TerrainPlan含Native双根、Stage与连续Order、WaterInfo/Ensures和CliffPaletteDelta。Stage仅受信外层batch消费，不放宽普通same-rev维护门。TerrainWaterOrigin/原HistorySource与完整7B共同授位，Origin0 readonly信息不授位。

完整Cliff头发现由既有v3_cliff_choices分页当前头＋Master缺项，给FromMaster/ExpectedAppendIndex/StoredType/ConsumedCliffID；资源universe与逻辑头分域。CompileCliffPrefix核真实旧头与ModelID/来源不改义；CP保自己的旧catalog/hash/native，tail逐前缀到最终目录，不用最终Catalog覆盖旧CP。

Dormant clock仅保同宿主整数tick游标，真实ensure后沿原增量接续，暖全干不清相位。Native D/旧CP根物理页并集、活动prefix候选D、私有catalog元数据与共享冷GEOS/纹理分账；首次水Quote按AfterCreated type1预扣，旧flight引用保真实生命周期。

Native只经opaque已知视图读取，原盘保全不补运行未知；Deferred高度作者不抢PN，Plan.AfterSurface.Native与NativeAfter封存/验证同体，后续维护再更新normal。原字段实际所需未知会typed拒绝，不由全图尺寸自证或拒绝。

## 受信资源与能力

[Prepare/PrepareRecovery](../internal/sceneimport/import.go)在后台准备独立候选；地图优先，明确缺失才进入客户端归档优先序，坏读/坏容器不换来源。每份已消费定义/纹理/模型保实际路径、来源、长度/SHA和字段状态；缺、空、稀疏、坏值不混淆。没有新模块消费者的未来字段不半接。

[CapabilityManifest](../internal/sceneimport/capabilities.go)、[TerrainPolicy](../internal/sceneimport/terrain_policy.go)、[topology政策](../internal/sceneimport/topology_policy.go)核同Doc、真实调用期View、完整实际闭包、已准备资源与消费者。借用View同步只读、调用后失效，不retain、不重入Document、不做I/O；HTTP客户端bool不能授予能力。

Profile只有实际主网格/全部消费者、pathing/footprint与固定shadow已知且完整准备后才Editable；不再沿用R1“只能pathing=none”的旧限制。unknown和未支持FX继续明确拒绝。Special pathing footprint不能替代实际模型XY读取范围。

冷摘要是来源事实，不是当前热几何全文。潜在完整水/shore资源预冷与真实类型创建分开，count0不读无用stem。作者政策按真实View的H7读取核当前所需族，无关潜在坏资源不阻断合法干陆工具；0.15首水及水word受支持链已验，special新作者仍未完成。

[cliff getter](../internal/sceneimport/cliff_catalog.go)保Field/Raw/Effective及fallback-groundTile来源：Upper已知空/首byte`_`回Ground，Ground同空返回零，字面NOTH才标Nothing。55EDC0(0)返回−1且不append/取纹理，结果F与字段类型分域；缺、坏、模型stem与纹理严门不放宽。

R13实际桥见[实施接口收口](../tmp/r13-20261025/c-native-facts/runtime-api-contract-r1-implementation.md)：独立PRE2Definition允许纯效果；逐emitter纹理保源TextureID/TEXS/ownID，真实profile替换保sampler。RuntimeSourceKey与AssetKey、LogicalSourceKey分域，当前缓存归一和最后Doc owner释放属明确V3策略，不能冒原缓存完全1:1。

PRE2固定VIEW法线经相机正交转置到Unit light域为V3光照桥，原Gx传输未完整闭证；合法零段NaN保原sample/quad/hash后由shader安全裁去非有限primitive。两者不以产品控制点通过替代原D3D像素对照。

## app、renderer 与宿主

[app.Command/Job/Snapshot/Observation](../internal/app/types.go)是唯一公开桥；队列64、Job元数据128，公开delta最多256项并标截断，作者事务正文保持完整。观察协议和六MCP工具见[协议](PROTOCOL-AND-EVIDENCE.md)，类型实现仍归A的observe。

worker执行Open/Save/恢复；R13由[ProcessRuntime](../internal/app/process_runtime.go)统一串行作者和FX CPU事件，宿主线程保GPU安装/Apply/绘制。原序为GlobalStep旧参数→实际Schedule建退→water/shorepose→对象pose→Snapshot；Publish可按原立即Step，重试不再推进。冷候选按generation接纳，同Doc恢复保现运行体和完整尾。

Open仅选择`kkwe-water-limits-on/off`，省略on明确采用原fallback；State给ID/值/来源，RulesID绑定同值。raw `edit.Height`保原干陆/完整halo入口，宿主仅在真正新Apply政策期标记，Document的memo/CAS/Noop优先级保持；Brush五工具走135，Undo/Redo不包raw标记。

只读PRE2 Snapshot绑定Doc/Revision/TerrainOrder、SimulationRevision/SampleSerial、两phase与CameraRevision；`PRE2DrawModels`明确本帧可提交集合，非resident Active不因仍活就全图Draw。实际完成包`Receipt.PRE2SampleHash`直通PNG，State逻辑Effects/SystemDigest与它分域。

[render.InitialScene/ChangeSet/FrameIdentity/Receipt](../internal/render/types.go)区分DocID、作者revision、Scene/Token/View/ViewEpoch、相机、环境、SimulationRevision/SampleSerial。ApplyAccepted不等于完成；真实completion和present齐全且身份匹配才发布新帧。共享backing仍由旧flight/lease持有时不可覆盖。

模型/水时钟、PRE2系统及shore实例、Surface/Blight暖态、饱和bshd、调度checkpoint与未Apply有序尾在同Doc恢复保持；新Doc重开才冷建。Pause跳过FX Step，不以Step(0)冒冻结；模型seek/倍率不改水相位，联合sample整帧成功后发布。

## 保存与生命周期

A.SaveAs管理原包、未知成员和实际写集，C提供ProtectedPaths并在后台调用。原地图及客户端归档只读；保存不持State锁做大I/O，State可读Saving，编辑可ErrBusy，活动手势先明确结束。

W3E在标准支持布局内以完整作者7B和原表序列化，未知尾部布局拒绝；DOO保版本、未编辑行与Special尾。首次真实pathing依赖变化后由暖selector3生成完整WPM，不能净Undo后换回旧冷WPM。SHD未编辑保原字节。SaveReceipt报告逻辑WrittenMembers，独立审计另核实际内容和非写成员，两层不能互证。

新EXE/PNG/SaveAs验收副本写bin，日志/诊断/scratch写tmp，不覆盖旧产物。关闭先observe.Server.Close再Controller.Close，GPU资源由owner线程依真实flight退休。完整保护约定见[AGENTS](../AGENTS.md)。

## 当前证据边界

0.15有效CPU/race各72唯一主＝26新＋46直接旧，本轮64主/98子并沿8个未变纯核原证；不冒最终72整体重跑。唯一GPU5copy＋1实际旧无图包/3内部控点与五图查看通过，实际客户端main5＋冷开1＋off2共8图及唯一保存独立审计通过，见[验收报告](ACCEPTANCE-0.15.0.md)。逻辑与独立字节改变均为W3E/WPM，仍分层核验。进程按PID/创建FILETIME/镜像SHA受控Stop，不冒正常关闭/析构；同数值PID的失败与成功冷开按创建身份区分。原生整帧等效、完整目标与真实heap峰值仍未完成，历史接口和失败不反写。
