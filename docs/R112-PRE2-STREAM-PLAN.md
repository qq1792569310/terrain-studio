# R112 PRE2页映射流实施计划

2026-11-05；根的rootapprovedPlan／[approval](../tmp/r112-pre2-stream-20261105/approval-r0.json)（16:01Z）已先行落盘审定，B整批实施中，根集中验收待办；本提交仅计划／当前合同，不预填候选通过。

## 依据与目标
- 基线dbb6f19841061e2f525864821089a437cb2f4f02，产品Go沿已验dada54e；[B定案](../tmp/r112-pre2-stream-20261105/lanes/b-proposal-r0.md)与[生命周期源审](../tmp/r112-pre2-stream-20261105/lanes/lifecycle-review-r0.md)为本批边界。
- 只替PRE2页CreateGeometry消费为HostVisible＋PerFlight SceneBuffer／SceneUpload及vertex pulling；普通／附件／SPN／PREM共用原页路径，不改FW／API／作者／clock／R109声明门。
- 原108B Vertex arena、quad算术／WORD绕回／排序／hash及R107 current＋spare所有权不改；R104页合并GPU消费侧换流，仍有Source／shadow／mapped复制，不预报FPS或内存净省。

## 存储、身份与失败边界
- 每unique vertex用9个raw uint32保存Position3／UV2／Color4，索引word存原WORD解析后重定位uint32顶点索引（shader再×9读取），逐bit保负零／NaN／Inf；普通quad逻辑紧凑正文168B，不含cap余量和复制份数。
- 新pre2_stream.vert／SPV仅替输入加载，binding9只读SSBO；112B push不变，state.w为索引段word起点；空Geometry、VertexCount=原IndexCount、FirstVertex=原FirstIndex，保原投影／灯／色乘／alpha／fog／坏顶点clip。
- weather继续旧pre2.vert／SPV、StandardVertex及原布局，不混新流；不改旧shader／SPV或给weather加buffer。
- 按真实MaxStorageBufferRange分stream，优先整draw；过长draw只按triangle切索引段，必要重复WORD可达的≤65536顶点前缀，保全部triangle顺序，不套人工1MiB上限或丢draw。
- 每modelPacketPage独立Ref和冻结CPU Source；真实页released＋finished后才能重写，不借current arena／scratch。PerFlight只提供现FW映射快路，不代表同primary内可覆盖旧token正文。
- 同Ref始终上传完整cap span、尾部清零；内容／范围改变递增页版本，同正文复用Revision，不用sample／token代内容版本。binding身份纳实际stream Ref/range，扩容／resize退休旧依赖。
- 原首次／大跳精确和25%增长策略就近复用；held／辅助账与增长峰值计cap(Source)＋shadow cap＋SceneMaxFramesInFlight×GPU buffer cap，即使flight懒建也按全已知份数计；driver头／对齐／驻留另列。
- 分配前一次核旧全部保有＋完整新容量峰值，不二次降预算回退；新Ref／依赖准备和旧退休成功才交换。失败沿原fatal／lease门，Prepare保旧frame合同、旧packet冻结与R96 sticky不变。
- 零quad不提交旧draw，安全页保高水位cap至退场；busy旧页不提前归还。Close仍等待teardown后owner Destroy；CPU→GPU沿FW现HostWrite／TransferWrite barrier，不改FW。

## 精确写集与owner（共23件）
| owner／类型 | 白名单路径 |
|---|---|
| B产品5Go | internal/render/pre2_material.go、model_pages.go、pre2_frame.go、renderer.go、cliff_recovery.go |
| B shader2件 | internal/render/assets/pre2_stream.vert、internal/render/assets/pre2_stream.vert.spv |
| B新测试2Go | internal/render/pre2_stream_r112_test.go、internal/render/pre2_stream_r112_gpu_test.go |
| B既有测试11Go | internal/render/renderer_test.go、pre2_page_pack_r86b_test.go、frame_workspace_r104_test.go、pre2_storage_r107_test.go、pre2_growth_r110_test.go、pre2_lifecycle_test.go、pre2_material_test.go、pre2_gpu_contract_test.go、pre2_visibility_r41_test.go、model_prefix_test.go、fog_evaluation_r67_test.go |
| C文档3件 | docs/R112-PRE2-STREAM-PLAN.md、docs/INTERFACES.md、docs/CONSTRUCTION-PLAN.md |
- renderer_test仅补真实buffer描述／失败记录；旧测试只将Geometry／布局消费断言适配stream解码，原数学／颜色／排序字面、历史gold／oracle／报告保持。其它精确编译依赖须先报根裁定。

## 独立预期与集中验收预算
- 运行前冻结[独立预期](../tmp/r112-pre2-stream-20261105/expected-r0.json)，CPU核首quad索引0,1,2,3,2,1／次quad4,5,6,7,6,5、9word原位型与WORD绕回，真实Prepare／Capture、完整span／版本／分块／峰值／失败旧Ref／页双门／零quad／resize／Close。
- 根集中一包internal/render恰九完整父，不扩race／整仓／旧大GPU矩阵：
  `TestR112PRE2StreamUploadAndFreeze`、`TestR86bPRE2PagePacksDrawsIntoOneGeometry`、`TestR13PRE2FrameIdentityAndFailureAtomicity`、`TestR13PRE2FlightCopyOnWriteAndReceipt`、`TestR104RendererCaptureWorkspaceReuse`、`TestR107PRE2FrameStorageReuse`、`TestR110PRE2GrowthCapacity`、`TestR13PRE2MaterialsAndBindingIdentity`、`TestR71WeatherRendererConsumers`。
- 新唯一窄GPU父`TestR112PRE2VertexPullingGPU`一host最多两彩图，2×2红绿蓝白atlas＋非白RGB(128,64,192)，独立UV／索引中心预期红(128,0,0,255)与绿(0,64,0,255)；ROI／阈值运行前冻结，不从got校色。另直接旧`TestR101FXLocalLightGPU`三图承灯／关灯，根仅适配旧输出槽。
- B受改18Go仅一次完整22seed／off格式与actualgoenv；唯一新shader从工具入口发现glslc／spirv-val并编译验证，不编译旧weather，不自行CPU／GPU／产品。根另用全新versioned GoWork集中执行。
- [基线正常窗口](../tmp/r112-pre2-stream-20261105/paired-baseline-r0.json)与[九点Undo](../tmp/r112-pre2-stream-20261105/edit-baseline-r0.json)已测，不能写未测；后续candidate同机位预热10s／正常20s，无pprof，以同Scene PresentedFrames差／真实时长报FPS，Token／pose另列。
- 根观察正常窗口Windows自然Private／WS；本批不另启pprof／Heap分配采集。四步begin／stamp／end／undo与九点／Save0，不跑Redo／存盘冷开／性能大矩阵；正式原图6146摆放一completed新PNG，来源与capture身份各自冻结，不以普通PNG代stream像素。

## 保护与交付
- .52／FW7bcb／libs14ec固定；root256MiB含运行私有base、owner16MiB。旧两自有会话及base已由根停止清理，目前无保活正式；新源成功后由根开正式预览，不把旧PID写仍运行。
- config／hash／新原机取证／旧六处GoWork／pausedWT／nul／用户分析不动，根统一清新槽与自有进程；不改R111真实FPS口径／GUI，不重验GUI，不把成功present当scanout。
- 按根授权独立保存本3docs审定检查点，B并行完整实现；根源审／CPU／GPU／candidate／formal齐后另存限定验收。当前仅计划静态核与来源审查，尚无R112产品效果或收益结论；本批不重开D041无证修改。

## 2026-11-05追加：显式设备能力合同与写集更正
- 根审B初稿时发现pre2StreamLimit为fake而可选断言Capabilities、缺失时回退math.MaxUint32，不符合本批直接消费既有设备能力的范围；不以测试替身需求在产品加防御回退。
- [根审定原件](../tmp/r112-pre2-stream-20261105/approval-r0.json)已批准新增唯一产品文件internal/render/resources.go：resourceOwner显式列出FW已有Capabilities，生产直接消费；原renderer_test.go提供合法能力，不改FW或公共API。
- 本批由B20＋C3＝23件更正为B21＋C3＝24件；B为6产品Go＋13测试Go＋2shader，受改Go共19件，原其余路径／九完整CPU父／两类GPU及容量、失败、旧packet双门合同不变。前文保形成时原件，以本追加为当前写集。
- 此次仅计划末尾追加与施工表白名单维护；B整批实施、集中验收待办，不预填通过。正常内存仅Windows自然Private／WS，本批不做Heap或pprof采集。
