# R86as：同帧普通模型结果发布与计量

草案待根审定后实施。工作树 `tmp/wt/r86as-frame-publication`／基线db5c1a8，产品等价实际1eb；只在此工作树写入，不碰已清旧树。全局阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)，不另维护当前表。本批没有产品、Go、测试、bench或运行，未建立工具；tmp暂64MiB。禁止FW、config任何read／stat、文件hash、清理与派生。

## 1. 证据与保留边界

复用实际1eb的after样本：主树 `tmp/r86ap-frame-cost-20261103/steady-cpu-{flat,cum}-after-r0.txt`，10.09s／11.86 CPU秒，Renderer.PrepareModelFrame 3.84s、ProcessRuntime.publishEffectsForScope 2.79s，GC1.54／malloc1.32各inclusive不相加。其中prepareOrdinaryNodes .65s、prepareOrdinaryScalars .43s、frozenModelTimes.ResolveClassicTime .19s是实际消费者；样本不证明这些时间都可省，也不与旧窗口按对象／时点相等强比。已闭合的排序／proof编码不再小修，不新增profile工具或采样。

已排除伪副本：`effect_frame.go:233-237` 仅浅拷贝clock头并清水／观察字段，没有逐帧复制objects／assets；`frozenModelTimes`只有clock指针与两个时标。prepareOrdinaryScalars修改并返回prepareOrdinaryNodes同一候选states，不是第二张state map。候选与d.scalarObjects分离保障后续失败不发布，不能原地复用；不为省计量保留可写state到旧frame。冻结时标与完整时间／来源检查保持，不加时间缓存。

普通states还供event与localLight只读消费，成功后才接纳到d.scalarObjects。标量／节点结果另投影到ModelFrameInput两个Resolver，renderer消费完整ObjectID代次、Asset／Source及结果自身stamp，lastBundle与reframe继续持有其只读结果。新方案必须保持这些消费者与旧frame别名计量，不能只换类型漏掉Root／Owned／Workspace。

## 2. 审定方向的三项局部施工

1. **一份不可变索引。** 当前scalar阶段创建frozenScalarResults，最终freezeNodePoses再建frozenNodePoses；二者都存ObjectID和64B playbackAsset。改为同次独占的ObjectID→行号及完整asset/source索引，Node／Scalar各持自己的不可变result指针列，共用索引但不互相持有另一列；这样旧reframe替换Node目录时，Scalar视图不会隐含pin住旧Node。现有两Resolver接口不变，不存Hint／Scalar可写state，不借旧state map。missing、nil、仅Scalar、仅Node、完整source／generation错误语义保原。旧reframe类型保留并继续识别，普通新视图与旧类型混用时预算遍历均须完整。
2. **Observation私有值返回。** scalarObservation当前返回临时指针，普通路径立即解引用写map，shore路径再复制进独立holder；改私有值返回，保验证、字段、错误顺序与readout内容。只去中间指针，不减少观察分母或搬求值到HTTP。是否真省heap／多少alloc须实际bench，不先称0alloc。
3. **同次rootCount只算一次。** measureScalarBytes先计数，随后Workspace和OwnedBytes各重算一次；复用该次同一不变候选的count，收费数学、overflow／错误及根集合不变。不把current、proposed、旧frame或另一frame的计数互借，不建缓存、不加锁／预算。

以amd64字段作逻辑payload示例：旧两种binding value各72B，加两份8B key共160B；新索引key8＋行号8＋asset64＋两列指针16共96B，共同对象差64B（另有常数视图头）。此数不是Go bucket／alloc或Private净省；真实entry分布、map容量及GC效果另测。Observation的可测量为每个实际scalar的临时值／逃逸成本；计量项为同一调用三次根计数变一次，根的真实分配并集不能减少。既有预算上界继续覆盖原峰值，不调常量、阈值或漏报持有者。

## 3. 最小白名单与验证预算

产品仅 `internal/app/effect_frame.go`、`internal/app/node_runtime.go`、`internal/app/scalar_runtime.go`。直接测试只新增 `internal/app/frame_publication_r86as_test.go`，加本计划共5件；不改PRE2、mdx、render、时钟／作者事务、协议或全局表。D的PRE2 WarmClone消费链独立，不在本白名单。

拟固定app七父，CPU／race各一遍，先完整实现中文检查点再执行、结果另存，不全包／整仓矩阵：

- 新：`TestR86asFrameResultDirectoryAndRoots`，核双Resolver、nil／missing／单类、完整键／代、旧frame和reframe混合目录／共享body的Root与Owned等价。
- 新：`TestR86asObservationAndMeasureAtomicity`，核观察全字段／错误与同次计量、失败保持原state／bundle。
- 旧：`TestR46HostNodeHintHistoryAndConsumers`、`TestR46HostNodeHintAcceptanceAndRecovery`、`TestR34HostScalarOwnershipAndRecovery`、`TestR43HostGameRIBBScalarLifecycle`、`TestR13EffectsIntegerClockPauseWarmAndFrozenInput`。

根统一同一个冻结bench入口 `BenchmarkR86asOrdinaryFramePublication`，经未变的publishEffectsForScope入口测固定128个普通Game Node／Scalar实例；合法源／owner／初始安装在计时外，只测连续暖帧发布，无PRE2／RIBB／磁盘或HTTP。夹具只从公开编译／安装链准备，不造伪result或放宽生产资格；新直接测试也依赖未变入口及Resolver，不依赖新目录具体类型，以便同一fixture在新HEAD叠旧三源overlay作before、当前三源作after。ReportAllocs并保实际输入规模，不推整帧／Private收益；若该合法夹具适配超出小范围，先报根缩减基准，不另造框架。

工具仍沿既有full-off、原TEST／GOCACHE与根给本地modfile；当前未Go。性能复用1eb资料，后续真实新帧／编辑由根按实际源统一执行，未验证前不预填通过／帧率／时延改善。此计划只求减少同帧目录、中间值与重复计数，完整NodePose／Scalar／sample键、Doc／generation、精度、可见覆盖、旧frame／flight、失败原子性和更新节奏均为保留合同。

## 4. 2026-11-03实施检查点（待验）

根已批准上述5件及七父预算。三源实现共享只读身份索引／独立结果列、Observation值返回、同次rootCount复用；保留旧reframe的map类型，根遍历同时识别两种载体。目录仍按原metadata逐实例保守上界和首分配frame quote覆盖：共享索引只持身份，Node／Scalar各列按自身cap保活；MDX的Owned访问者只计正文真实分配并集，不能把目录逻辑payload再冒充MDX正文或Go bucket费用，预算数字未调整。

新两父从公开编码／Game编译和真实owner安装发布得到结果，覆盖单类nil、完整键／代、旧frame与只换Node的reframe持有关系；反射只观察通用持有形状，不依赖新目录类型。Owned expected另用公开MDX访问者构造同份根并集；失败发生在节点准备之后的标量定义校验，核全部候选state／bundle／时钟／RNG保原，另核工作区拒绝与释放。此CPU夹具不证明冷导入、GPU或HTTP编辑。

ignored `tmp/r86as-frame-publication/bench/{frame_publication_bench_test.go,overlay.json}`冻结一个`BenchmarkR86asOrdinaryFramePublication`：128个合法普通实例，先编译／安装／首发，计时仅连续16ms逻辑时标的真实publishEffectsForScope及同owner成功回执，不含GPU、HTTP、磁盘或加载。bench供根以新HEAD叠旧三源作before、同fixture当前三源作after；本owner不运行。correctness脚本复用既有环境入口，仅七父CPU／race各一遍并编译此bench定义；实现检查点尚未执行正确性、性能或产品。

2026-11-03根审定夹具修正：首遍r0的CPU／race各5父20子通过，两处历史相对expected缺失使R46部分／R43未达产品；只读路径适配后r1的R46完整通过，R43实际到消费者后遇旧`len(scalarObjects)==0`前提及缺`R53_ALPHA_EXPECTED`。db5原scalarObjectFor已接纳node-only状态，故白名单增至6件，仅新增`internal/app/ribb_scalars_r43_test.go`的一处断言：无GEOS定义时只禁目标对象的scalar state／result，保node状态和全部gold／后续消费者检查；三产品保持e87da15等价。路径overlay只换为主树只读原件，继续保size／mtime／schema门；R53共同expected沿已封计划，4926B、mtime2026-10-29T20:17:55.7742924Z不改，只在本轮测试环境设置。夹具修正先独立提交，再仅R43一父CPU／race r2；已过另6父不重跑，r0／r1原件不覆盖。

## 5. 2026-11-03定向结果

实现e87da15；f0293dc只修R43夹具与计划，三产品自e87未再改动。CPU／race分别由e87的r0五父、r1完整R46及f029的r2完整R43按名称去重覆盖7父23子（含一个嵌套中间子，不称终态数），不是一次首遍全绿。r0失败是历史相对输入缺失、相应分支未达产品；r1的R43已到真实消费者，分别因旧目录长度predicate和后续缺R53环境失败；r2仅R43一父两子，两模式exit0，其余已过父未重跑。所有原始失败／通过记录保留，未将它们笼统记成同一层harness失败。实际full-off环境沿原cache／TEST目录，`go env GOENV`为`""`而进程设置为off；唯一gofmt调用后回执脚本误用空PSScriptRoot中断，格式exit未保存，不补造exit。后续定向Go编译与测试覆盖不能替代该格式回执。

根统一[同fixture对照](../tmp/r86as-publication-perf-20261103/ordinary-publication-comparison-r0.json)实际两组均f029／status[]、首遍exit0；before为同HEAD叠Git db5旧三产品正文，after为当前正文，128实例合法publish＋成功回执。三值中位876610→827201 ns/op，区间703817–1104349与683519–898187重叠，不能称稳定加速；432167→377387 B/op，少54780 B/op约12.7%；2012→1886 allocs/op，少126。这只证明本夹具机制，不能推整帧／FPS／Private或HTTP呈现收益，也不与R86at另一case的字节数相加。原始log／result由根保存于旧round的`edit-bench-r86as-{before,after}-r0.*`。

执行原树为`tmp/wt/r86as-frame-publication`；ignored精确清单`tmp/r86as-frame-publication/correctness/input-files-r0.json`实际33条／232414B并包含自身，涵盖三轮原件、脚本／路径overlay／本地mod环境及冻结bench输入，不含scratch／GoWork／cache。根按清单归档后统一给最终入口，本段不冒归档已完成。B未运行产品／GPU／HTTP，最终组合、真实编辑与呈现仍待根验证，未预填整体达标或视觉／编辑无退化。
