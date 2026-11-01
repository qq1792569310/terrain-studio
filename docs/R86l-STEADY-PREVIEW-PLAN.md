# R86l：指定原图稳态PRE2预览性能

2026-11-02。基线`ccf0aa4439f46357908ad4d34765cc69e718c4b0`，沿0.17.52。只处理用户指定原图的稳态热点，其它广目标／worktree保持暂停。最小方案已审定并整批授权A／B完整实现，待十九父集中验收；本批实际函数尚未运行，状态只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 实采依据与数值政策

[R86k限定结果](R86k-PREVIEW-PERFORMANCE-PLAN.md#2026-11-02限定结果与后续责任)表明过渡开销下降但稳态无明显提升。真正settled首帧后暖15秒、采30秒的[profile-r2](../tmp/r86k-preview-performance-20261102/profile-process-r2.json)为约4.8335次Presented／秒、33.12 CPU秒；[累计原件](../tmp/r86k-preview-performance-20261102/cpu-cum-r2.txt)定位PrepareModelFrame 13.25、preparePRE2Frame 7.04、pre2QuadGeometry 5.06、PublishParams 3.03 CPU秒，inclusive不相加。实现依据为[A发布稿](../tmp/r86k-preview-performance-20261102/a-pre2-steady-plan.md)与[B绘制稿](../tmp/r86k-preview-performance-20261102/b-steady-plan.md)。

依据用户视觉大差不差目标，由根审定实用float64方案：中间运算采用float64与现f32落存，接受末位、极端抵消、阈值和极近排序微差；不追全域IEEE分类或bit等价，不加高精度fallback、模式、范围防御或额外取证。保原算序／明确store、现比较器及heap tie；RNG词数、时钟／真实pose、粒子数量／池顺序、head／tail、stage／UV、Doc／代次／lease、旧flight、既有失败原子性和预算不变。

## 精确整批白名单

| owner | 产品路径 | 测试路径 |
|---|---|---|
| A | `internal/war3/mdx/pre2_sample.go`、`internal/war3/mdx/ribbon_pose.go`、`internal/war3/mdx/pre2_spawn.go` | `internal/war3/mdx/pre2_sample_test.go`、`internal/war3/mdx/ribbon_publication_test.go` |
| B | `internal/render/pre2_math.go`、`internal/render/pre2_geometry.go`、`internal/render/pre2_frame.go` | 新`internal/render/pre2_float64_r86k_test.go` |
| C | 无产品变更 | 无测试变更 |

维护仅本计划、`docs/RENDER-BEHAVIOR.md`、`docs/INTERFACES.md`相关局部例外、`docs/R86k-PREVIEW-PERFORMANCE-PLAN.md`末尾实测补记及`docs/CONSTRUCTION-PLAN.md`顶部，共五文档；合计六产品、三测试、五文档，不改版本／API／ABI／SourceKey或摘要版本。

A将固定旋转包用原`p2zRotation`初始化一次，plain／mixed在原调用位置按值复用同矩阵和错误，保原12字而不替换理想正交值。仅局部`p2multiply48`／`p2sortCenter`改float64算序、末尾原f32出口，包含其真实ShoreWorld／RIBB pivotWorld共享消费者；不复制专用核，不动全局p2算术、RNG／transcendental、节点TRS、stage及三个导出逐f32绘制核。

B仅改PRE2深度／距离、平方长度／归一化、XY角点及阈值比较的选中算术；保现f32落存位置、零向量行为、原非有限支路，PRE2／RIBB共同距离消费者同受新数值政策。Tail角点、普通Head变换、索引／WORD／atlas与排序策略不改。`pre2DrawHash`用局部固定块batch：粒子36B、顶点48B，索引按块及实际尾长裸写；原domain、标记、段长、小端顺序严格不变，不以`bytes`额外写长度。同输入摘要精确相同，实际近似数值产生的新正文自然进入原摘要。旧flight保原正文，getter所有权／合页／计量不改，不建新缓存银行。

## 根集中直接验证

沿现已证off环境，以下十九个完整父主及其全部子项，各包一次CPU120秒／race360秒，不跑整包或GPU全集。编译与函数执行分层记录；owner仅在已授路径内做格式及必要类型编译。新B父／文件名沿其冻结稿保留R86k命名，不另造同义父主。

| 包 | 完整父主 |
|---|---|
| mdx | `TestR13PRE2TracksTRSPivotAndCurrentDrawWorld` |
| mdx | `TestR13PRE2SharedTransformAndShoreWorldNativeLeaf` |
| mdx | `TestR13PRE2PublicationPostorderAndNativeGlobalSkip` |
| mdx | `TestR16RibbonMixedPublicationSharesPoseAndInterleavedPRE2` |
| mdx | `TestR16PRE2PublicationNodeAuthorityAndLegacyPath` |
| mdx | `TestR38GameNodeRotationArithmeticAndClosure` |
| render | `TestR13PRE2FrameIdentityAndFailureAtomicity` |
| render | `TestR13PRE2DerivedRecoveryAndRetirement` |
| render | `TestR13PRE2QuadNativeReference` |
| render | `TestR13PRE2XYQuadAndZeroStageReference` |
| render | `TestR13PRE2LocalDepthHeapAndCommonQueue` |
| render | `TestR13PRE2FlightCopyOnWriteAndReceipt` |
| render | `TestR37GameNodeArithmeticConsumersAndIEEE` |
| render | `TestR41GamePRE2VisibilityConsumersAndIdentity` |
| render | `TestR58PRE2DrawConsumersAndOldFlight` |
| render | `TestR61PRE2TailNativeAndConsumers` |
| render | `TestR16RibbonCommonQueueAcceptanceAndSourceOrdinals` |
| render | 新`TestR86kPRE2Float64MathAndGeometry` |
| render | 新`TestR86kPRE2DrawDigestOldSequence` |

测试保独立事前输入／期望、固定旋转完整字、普通矩阵／中心、真实plain／mixed发布、数量／后序／权限及旧帧；新摘要oracle独立沿旧串行字节写法，核空段、多记录、索引块边界和原始f32位。未改叶的精确断言保持；若旧极端位型受本批许可微差影响，先列实际输入及合同关系交根审，不从got回填或批量放宽。未列旧父／GPU门记为未复跑，不声称通过。

## 同图收口与边界

根源审后沿现构建入口在0.17.52新槽生成产品，使用只读原图`D:\dzclient\Game\Warcraft III Frozen Throne\Maps\dz\other\一起刷刷刷!_地形2.w3x`；相同机位／scope，确认settled首帧后暖15秒，再连续观察／采样30秒。记录真实Presented增长／耗时、截图、粒子／效果计数和错误，复核热点及分配／GC，区分包含时间与独立收益。不省粒子、少画效果、改时钟或缩覆盖换性能，不保存原图，不关闭用户查看窗口；定向观察不冒整仓FPS矩阵或完整渲染验收。

tmp沿现`tmp/r86k-preview-performance-20261102/`共用64MiB上限，EXE／profile／截图放版本bin新槽，复用现入口，不另造验收工具。无config接触、文件hash、清理、派生、原软件／PE新采或其他暂停任务。本批已授权完整实现，尚无集中函数或新产品同图验证结论；完成条件为直接合同通过且同图实际观感／稳态收益有证据。

## 2026-11-02限定结果与后续责任

实现已保存为`e71789e`，生产product-build-l0 ready。CPU／race各十七／十九个完整父通过：mdx五父通过，R38除旧`api_domain_identity_and_finite_source`子外其余通过（该子硬写definition-v3，未改ClassicCompile当前为v7）；render十二父通过，R37除已入账的缺node混合夹具子外其余通过。两新父均通过，无DATA RACE；不把两个仍失败的父记作完整通过，不为旧夹具改产品或回填期望。

同一原图稳态[profile-r3](../tmp/r86k-preview-performance-20261102/cpu-cum-r3.txt)共32.48 CPU秒，Presented约4.8335→6.478次／秒，pre2QuadGeometry 5.06→1.36、preparePRE2Frame 7.04→2.64 CPU秒，inclusive不相加。根已查看新产品同图，整体观感相近，但仍卡，性能目标未收口；不冒完整渲染／原生等价验收。后继[R86m](R86m-VIEWPORT-SUBMISSION-PLAN.md)只处理PRE2合页预分配与GEOS末端视野提交，app残余根计量提案不实施，其它暂停目标／worktree不恢复。
