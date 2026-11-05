# R117 帧内存与加载减工实施计划

2026-11-05；根已先行落盘[整批审定](../tmp/r117-frame-memory-load-20261105/approval-r0.json)，A／B完整实现已根源审串合，C JPEG与原父增强完整实现；集中correctness／构建／实际性能待办。先计划／合同后完整源码，一并中文待验提交，不预填候选收益。

## 来源、目标与不变边界

- 基线3acf1be5938ea78e1ff1c5d0da6e7cf4789f8a56，产品同已验actuala38e10f8af2a5f1fde31149d5e8eaac0610868d8；旧预览329772已[Stop＋Wait](../tmp/r117-frame-memory-load-20261105/previous-preview-stop-r0.json)，Open profile328256亦已停，不沿历史PID推存活，本轮正常基线PID332584亦已停，当前无运行预览，候选预览待根。
- 本轮[Open采样](../tmp/r117-frame-memory-load-20261105/open-baseline-r0.json)11.875s／约3.299GB分配／35GC；[CPU](../tmp/r117-frame-memory-load-20261105/open-cpu-cum-r0.txt)总13.04s，JPEG decodeScan2.81s／decodeBlock2.76s为包含成本，不能相加或冒可省上界。含采样不作正常FPS，heap累计不当净驻留。
- 本轮[正常基线](../tmp/r117-frame-memory-load-20261105/paired-baseline-r0.json)实际a38为11.9333FPS，原九点Undo一次＋[五暖态](../tmp/r117-frame-memory-load-20261105/focused-baseline-r0.json)已成，不能以R116旧平均或Open采样代替本轮正常基线。
- 沿R86完整冷验证／移交／lazy纹理／单次full parse／BorrowGeometry／冷叶收据，R116岸浪／最终绘制与R107 arena所有权保持；本轮不做body／quote缓存／探针／LRU额度／质量／mip／预算／作者／保存／clock／FW或shader变更，不移工作到首编辑。

## A：NodePose访客同次去重复

- 同次只读根中仅避重复State／Result／body下钻，保原typed身份、首次尺寸／alias／actual cap、回调顺序和首错；单根固定8个局部any身份槽，多根保原map容量，不新常驻cache／接口／ledger或共享可写state。
- 原root集合／rootCount／workspace／quote均保持，物理共享不得按逻辑引用重复计，也不以减少遍历退款或降低额度；旧冻结结果、候选失败与回调失败边界沿原合同。

## B：PRE2生产CPU顶点紧凑体

- 生产draw／current／spare直接36B Position3／UV2／Color4，不留108B镜像，旧rendering.Vertex展开只在测试参考；保原quad／WORD／顺序／坏浮点／完整校验及R116 final资格，不多剔模型或变化生产数学。
- 旧v1 draw hash每顶点48B仍按原字段序补固定Normal(+0,+0,1)位型，独立oracle保其它IEEE／边界；只收窄原不可能生产的可变Normal合成输入，不换资产ABI／Key或私有摘要版本。
- GPU stream／页Source／FW shadow／PerFlight／lease、weather／Classic不变；真实CPU cap及完整增长旧新峰值按36B，旧current／spare／GPU页全held照计，额度不改、不造virtual费用，失败旧packet与退休双门保持。

## C：JPEG唯一熵循环的可选系数输出

- [C定案](../tmp/r117-frame-memory-load-20261105/lanes/c-proposal-r0.md)仅将现DC／AC循环提取为私有可选block输出；Validate与原越界padding传nil，在局部64项block声明前返回，省无消费者的清零／zigzag／去量化／store／ac位图；真正Decode块仍原完整系数／IDCT／平面像素。
- 两路同一熵循环，完整Huffman／DC与AC幅值／dcPred／原ZRL／EOB／首错保持，量化0也完整读幅值；bitReader／8bit前缀／FF00／restart／marker／standard回退不动，不新decoder／flag／cache或宽松坏输入。
- 原BLP全级验证／选mip／像素与encoded或RGBA Key／解码语义版本、峰值预扣／失败回退／首用lease保持；不重复宣称R86ae已省的planes／IDCT收益，不以系数少物化改workspace报价。

## 精确白名单（20件）

| owner | 文件 |
|---|---|
| A 2Go | internal/war3/mdx/node_pose.go、node_pose_r115_test.go |
| B 13Go | internal/render/pre2_geometry.go、pre2_frame.go、pre2_compact_r117_test.go、pre2_storage_r107_test.go、pre2_growth_r110_test.go、pre2_qualification_r116_test.go、pre2_stream_r112_test.go、frame_workspace_r104_test.go、pre2_page_pack_r86b_test.go、pre2_lifecycle_test.go、pre2_visibility_r41_test.go、classic_pack_r115_test.go、pre2_float64_r86k_test.go |
| C 2Go＋3docs | internal/jpegscan/jpeg.go、jpeg_test.go；本计划、docs/INTERFACES.md必要合同、docs/CONSTRUCTION-PLAN.md顶部／唯一R117索引 |

## 独立预期与根集中范围

- A四完整父：TestR115NodePoseBodyKeyAndAllocationVisit、TestR46NodePoseBudgetAndAllocationOwnership、TestR86axStaticNodeBodyReuseAndConsumers、TestR86asFrameResultDirectoryAndRoots；保旧typed visitor参考、alias／重复根／真实cap／首错，不新增计数hook。
- B七完整父：TestR117PRE2CompactVertexStorage、TestR107PRE2FrameStorageReuse、TestR110PRE2GrowthCapacity、TestR116PRE2FinalDrawQualification、TestR112PRE2StreamUploadAndFreeze、TestR115SnapshotDigestByteIdentity、TestR86kPRE2DrawDigestOldSequence；独立旧108B参考、固定Normal的v1字节流与全生命周期不改。
- C三完整父：TestJPEGDecodeIDCTPreservesPixels、TestJPEGValidatePreservesDecodeOutcome、TestBLPValidateNativeJPEGMipPreservesDecodeOutcome；扩原Validate父核nil输出逐块位流／dcPred同、非零AC与零量化完整幅值，原独立像素及坏流／padding／restart／ErrUnsupported负控全保，不从got回填。
- C新增六块/DC预测器／首块18位／非零AC与零量化幅值的[事前字面预期](../tmp/r117-frame-memory-load-20261105/lanes/c-jpeg-expected-r0.json)已落，不以物化支路got反填，原独立像素参考保持。
- 合计14完整父／5包，根集中；唯一GPU复用TestR116PRE2FinalDrawQualificationGPU的原两actor／五ROI／125像素／一host一PNG，根仅临时test overlay换新输出槽，旧输入／颜色预期不改，原GPU测试无tracked diff，不新台架／observer。
- 根测实际Open、正常PresentedFrames差／真实时长FPS、自然Private／WS与Go heap、logical Owned分层，固定九点Undo及必要原图新帧／Save0；所有不利项及失败原件保留，不把Token／pose／pprof率冒正常FPS或Owned冒RSS。

## 环境与检查点

- .52／FW7bcb／libs14ec固定；root256MiB含运行base／owner16MiB，原配置／用户分析／nul／旧WT／六残留／封存产物保护。R116五WT已根清，本轮A／B实现WT已根NoForce清，当前C完整提交后由根串合清理，不预填本WT已删。
- owner仅各自受改Go一次原22seed／off格式与actual go env元数据，GOGC／GOMEMLIMIT清空、r76真实telemetry目录；C新bin/.52/verification/r117-c-format-r0/go-work，[两Go唯一格式／actual env](../tmp/r117-frame-memory-load-20261105/lanes/c-run-r0/format-result-r0.json)均exit0，GOENV空、GOWORK／telemetry off。未compile／test／build／产品／HTTP／清理／派生，根统一验证。
- 不扩race／整仓／Redo／Save冷开／GUI矩阵／原机取证；完整实现与计划一起保存待验检查点，来源／接纳由后置票据收口，整体加载／物理内存／编辑目标active，不预报净省或全场景达标。
