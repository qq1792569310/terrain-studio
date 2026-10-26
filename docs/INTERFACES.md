# V3 当前接口与所有权

R16／0.17.0 接口已落源、待集中验收：[A 最终 API](../tmp/r16-native-api-proposal-r0/api-r1.md)、[B 接口](../tmp/r16-render-api-proposal-r0/api-contract-r1.md)、[C 运行合同](../tmp/r16-integration-api-proposal-r0/runtime-api-contract-r1.md)与[预算机表](../tmp/r16-integration-api-proposal-r0/budgets-r1.json)共同定义唯一发布链。当前目标与计划已停止，全部子代理退休；恢复条件见[停工交接](HANDOFF-2026-10-26-R16.md)。

首实现提交 `6f0da4d2772c2c69b22be20869a9413f49634c84` 的[五包类型编译](../tmp/r16-20261026/root-coordination/typecheck-r2/summary.json)已过；根 [CPU r0](../tmp/r16-20261026/root-coordination/cpu-r0/summary.json)和 [race r0](../tmp/r16-20261026/root-coordination/race-r0/summary.json)各 89 主过／9 主失败、123 子过／4 子失败、0 skip，均 exit 1，未报告 DATA RACE。九主为 A1＋B2＋C6（app2＋sceneimport4），现整批维修字节待集中复验。

[GPU 独立生成 r0](../tmp/r16-20261026/root-coordination/gpu-input-generation-r0/summary.json)和 [HTTP 独立生成 r0](../tmp/r16-20261026/root-coordination/http-input-generation-r0/summary.json)已实际失败，原空目录与五个部分源保留；完整输入／gold 尚未生成冻结。0.17 产品 EXE、GPU、HTTP/MCP、Save 和同 EXE 新 PID 尚未执行，维修及集中验收随第二检查点保存。

现 ModelFrameInput 带 Ribbon snapshot／bindings／object ID／draw 目录／ModelPublications；DerivedModelFrame 借同体 Publication。Classic key 仅封强验小值／Digest，不持大 publication；B frame／page／progress 只持自己几何／GPURef／小值 hash。C 对当前、旧缓存 Input 与候选按 A RibbonRootsOwnedBytes 计 128MiB model、64MiB publication／snapshot 联合银行；PRE2 BeginStep 可选预算仅相对最初配置收窄本事件，零继承有限配置，C 零剩余先拒。预算 ceiling 保持已入首实现提交，实际合同结果按上列原记录分项读取。

冷入口保末尾单一可选 ModelPreparationCredit，Size／同源 Read／quote／decode 前授信。Prepared.VisitModelColdAllocations 只读遍历稳定可比较 allocation，异 bytes 同 identity typed 拒绝；私有非零 leaf／收据不回指 bank／credit／Prepared，其目录入账。冷 holder 到对应 B Close 返回才退，跨 Doc 同 SHA 不是假共享。
2026-10-26 更新。最新已验接口基线为[0.16.0](ACCEPTANCE-0.16.0.md)：R15有序特殊热作者、全部直接派生/原序历史/恢复/canonical尾保存冷开通过；此前R14接口继续有效。类型全文链接源码，旧声明及形成时差异由Git/原阶段计划追溯。

[R15／0.16](R15-SPECIAL-AUTHOR-PLAN.md)当前接口已通过根类型、91主CPU/race、受控GPU和真实HTTP/MCP/保存新PID闭环；验证层次与实际来源见[验收报告](ACCEPTANCE-0.16.0.md)，不扩为原生全流程1:1。

## R15当前接口与所有权（受支持闭环已验）

完整声明见[A exact r1](../tmp/r15-20261026/a-interface-r1/api-r1.md)和[C跨层合同](../tmp/r15-20261026/c-audit-r1/runtime-api-contract-r1.md)。Action为`special.edit`，`Command.Special.Steps`有序且每步唯一Place/Remove/Reset：Place{TypeID,World[2]}、Remove{Handle}、Reset{Handle,TargetTypeID,World[2]}，不加Angle/Scale/Z/seed/raw+4。Place拒绝/None是Noop不flip；Reset失败整笔回滚，公有Remove/Reset只授当前原生首origin Handle。

A定义`SpecialEdit`、`ApplySpecial`、唯一动态`special.Definition`与`TerrainPlan.SpecialTransition()`，C实现固定完整cold universe和`SpecialCatalogProvider`三法（ResourceUniverseKey/QuoteSpecialCatalog/CompileSpecialCatalog）、同FIFO桥和纯DOO encoder；B沿同体Plan验证/Quote/Build/CP，不增平行SpecialPlan或普通Object链。cold先纯admission探测实际active，再准备资源与唯一CompileCold；不把热C类门反加旧冷尾，也不从盘补Native未知。

只读为`ReadSpecial`/`ReadSpecialChoices`，A定义DTO/observe，C实现controller；Doc和Controller提供`StateForRead()`，只外部state调用。8槽已发头精确绑Doc/revision/order与私有作者边界，响应`SpecialViewInfo.ReadFrozen`明确捕获身份；正常M继续，作者及同rev运行Noop仍使旧头失效，0不作通配。内部/GUI State不捕头，作者已提交/GPU失败不借render scope猜Order。REST/MCP完整流程已通过。Definition.AuthorKey/B SpecialAuthorKey为runtime canonical尾SHA，Doc effective/saved另域；普通B桥top/GUI射线/全图offset仍独立待办。

普通MDX与shore共用真实消费者，独立PRE2Definition允许纯效果；五height接完整水/邻水约束。Open profile登记on/off，Brush不接任意bool/rules。资源预冷、实例创建、三域随机、phase及GPU退休分别持有；R14受支持源/作者/派生/恢复/保存身份已验，完整目标及未覆盖域仍分开。

## 依赖方向与 owner

nativehost/observe调用app，app分别调用editdoc、sceneimport和render；editdoc只依赖相应原生纯核，sceneimport可产出render DTO。observe只接app.Observation，app是宿主桥；editdoc不依赖render，原生纯核不读取资源或宿主状态。sceneimport提供受信冷定义、资源和能力，render只消费已准备输入。

| owner | 范围与接口入口 |
|---|---|
| A（停用） | 原生纯核、[editdoc/types.go](../internal/editdoc/types.go)、[Document](../internal/editdoc/document.go)、[TerrainPlan](../internal/editdoc/terrain_plan.go)、[observe](../internal/observe/types.go) |
| B（停用） | [render/types.go](../internal/render/types.go)、局部 Apply/调度/恢复、GPU资源/旧flight与构建PE接口 |
| C（停用） | [app/types.go](../internal/app/types.go)、[sceneimport.Prepared](../internal/sceneimport/import.go)、资源/能力/桥接/宿主及文档 |

当前目标与计划已停止，所有 owner 均退休；仅在用户明确恢复后以 GPT-6.1 Sol/max 重新分配固定三角色，不使用 Astra、不恢复旧代理、不派生。最终状态见[停工交接](HANDOFF-2026-10-26-R16.md)，历史交付来源保留。根只协调、源审、集中验收和串行 Git。新增跨界类型先冻结签名、所有权、错误和预算，再由类型 owner 实现；不从长期所有权推导本批授权。

## 权威作者与历史

Document唯一持有DocID、作者Revision/SavedRevision、完整W3E 7B点/原表、DOO作者身份、历史、四层pathing及原包保护。公开核心为 Open、InitialScene、Apply、BeginBrush/StampBrush/EndBrush、Undo/Redo、State、矩形查询、SaveAs与Close；当前签名见[作者实现](../internal/editdoc/document.go)、[笔刷](../internal/editdoc/brush.go)、[查询](../internal/editdoc/query.go)、[保存](../internal/editdoc/save.go)。

- Meta为CommandID与ExpectedRevision；app另核DocID。成功/Noop命令先memo后CAS，同请求重放不重放delta；失败不消费成功memo。
- TerrainPointChange保存完整Before/After [7]byte；DirtyMask描述类型化潜在派生域，不授予写位权限。对象Updated保存前后正文，ObjectEvents保实际拆挂顺序。
- 一个手势分多Stamp即时发布，外层一次历史；取消只终止输入、保已提交可Undo。历史预算整事务预检，不能截断既有历史。
- `HistorySource`在接纳作者入栈时封存；普通点历史回放已封净记录，special按原父/子组的hot0原语和origin首匹配回放，不能只reverse最终写集。scheduled维护Kind不代替原作者来源；水高度/普通cliff水尾分别由可信来源、Origin和完整7B授位，不凭History布尔放行。
- Apply/Undo/Redo在任何作者页、历史游标、随机状态或贡献发布前，完整核意图、实际点、全部halo、政策与预算；未支持真实消费者整事务拒绝。
- 作者稳定Handle与运行slot/generation分别表达。RuntimeAngle为权威运行角，冷兼容只做一次；运行态角变化不冒DOO作者字段变化。

已验工具为五height、texture/blight、cliff五算子/ramp、deep/shallow及独立`special.edit`。Noise复用low14/共享随机并忽略Shift，无强度/seed；deep/shallow仅经Water{CliffID}与opaque Origin授水word/WaterFlag，普通cliff水尾亦核真实Origin。special有序Steps不混普通Edit/Brush，renderer能力不自行授写位。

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

冷摘要是来源事实，不是当前热几何全文。潜在完整水/shore资源预冷与实际类型创建分开，count0不读无用stem；无关潜在坏资源不阻合法干陆工具。special完整fixed universe包含legacy active与可作者C候选，热类门不反加旧冷尾；当前作者目录、冷provenance与按需typed unavailable分域，见[0.16](ACCEPTANCE-0.16.0.md)。

[cliff getter](../internal/sceneimport/cliff_catalog.go)保Field/Raw/Effective及fallback-groundTile来源：Upper已知空/首byte`_`回Ground，Ground同空返回零，字面NOTH才标Nothing。55EDC0(0)返回−1且不append/取纹理，结果F与字段类型分域；缺、坏、模型stem与纹理严门不放宽。

R13实际桥见[实施接口收口](../tmp/r13-20261025/c-native-facts/runtime-api-contract-r1-implementation.md)：独立PRE2Definition允许纯效果；逐emitter纹理保源TextureID/TEXS/ownID，真实profile替换保sampler。RuntimeSourceKey与AssetKey、LogicalSourceKey分域，当前缓存归一和最后Doc owner释放属明确V3策略，不能冒原缓存完全1:1。

PRE2固定VIEW法线经相机正交转置到Unit light域为V3光照桥，原Gx传输未完整闭证；合法零段NaN保原sample/quad/hash后由shader安全裁去非有限primitive。两者不以产品控制点通过替代原D3D像素对照。

## app、renderer 与宿主

[app.Command/Job/Snapshot/Observation](../internal/app/types.go)是唯一公开桥；队列64、Job元数据128，公开delta最多256项并标截断，作者事务正文保持完整。观察协议和八MCP工具见[协议](PROTOCOL-AND-EVIDENCE.md)，类型实现仍归A的observe。

worker执行Open/Save/恢复；R13由[ProcessRuntime](../internal/app/process_runtime.go)统一串行作者和FX CPU事件，宿主线程保GPU安装/Apply/绘制。原序为GlobalStep旧参数→实际Schedule建退→water/shorepose→对象pose→Snapshot；Publish可按原立即Step，重试不再推进。冷候选按generation接纳，同Doc恢复保现运行体和完整尾。

Open仅选择`kkwe-water-limits-on/off`，省略on明确采用原fallback；State给ID/值/来源，RulesID绑定同值。raw `edit.Height`保原干陆/完整halo入口，宿主仅在真正新Apply政策期标记，Document的memo/CAS/Noop优先级保持；Brush五工具走135，Undo/Redo不包raw标记。

只读PRE2 Snapshot绑定Doc/Revision/TerrainOrder、SimulationRevision/SampleSerial、两phase与CameraRevision；`PRE2DrawModels`明确本帧可提交集合，非resident Active不因仍活就全图Draw。实际完成包`Receipt.PRE2SampleHash`直通PNG，State逻辑Effects/SystemDigest与它分域。

[render.InitialScene/ChangeSet/FrameIdentity/Receipt](../internal/render/types.go)区分DocID、作者revision、Scene/Token/View/ViewEpoch、相机、环境、SimulationRevision/SampleSerial。ApplyAccepted不等于完成；真实completion和present齐全且身份匹配才发布新帧。共享backing仍由旧flight/lease持有时不可覆盖。

模型/水时钟、PRE2系统及shore实例、Surface/Blight暖态、饱和bshd、调度checkpoint与未Apply有序尾在同Doc恢复保持；新Doc重开才冷建。Pause跳过FX Step，不以Step(0)冒冻结；模型seek/倍率不改水相位，联合sample整帧成功后发布。

## 保存与生命周期

A.SaveAs管理原包、未知成员和实际写集，C提供ProtectedPaths并在后台调用。原地图及客户端归档只读；保存不持State锁做大I/O，State可读Saving，编辑可ErrBusy，活动手势先明确结束。

W3E在标准支持布局内以完整作者7B和原表序列化，未知尾部布局拒绝；DOO保版本与未编辑普通行，special未触结构保原尾、触及后按有效canonical尾写出。首次pathing依赖变化后由暖selector3生成完整WPM，不能净Undo后换回旧冷WPM。SHD未编辑保原字节。SaveReceipt逻辑WrittenMembers与独立实际字节审计分层，不能互证。

新EXE/PNG/SaveAs验收副本写bin，日志/诊断/scratch写tmp，不覆盖旧产物。关闭先observe.Server.Close再Controller.Close，GPU资源由owner线程依真实flight退休。完整保护约定见[AGENTS](../AGENTS.md)。

## 当前证据边界

0.16十包CPU/race各91主（26新＋65直接旧）/118子、0skip，唯一GPU六copy＋一实际旧无图包/十控点与六图查看通过；真实客户端main五＋新PID一＋off二共八图及唯一Save独立审计通过，见[报告](ACCEPTANCE-0.16.0.md)。逻辑Written与ByteChanged均DOO/W3E/WPM，仍分层；r4沿不变源复用r3 CPU/race/GPU及同EXE。三进程按PID/FILETIME/镜像SHA受控Stop，不冒正常Close/析构；原生整帧等效、完整目标与真实heap峰值未完成，历史失败不反写。
