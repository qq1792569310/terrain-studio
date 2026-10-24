# R9现存特殊地形模型与高度派生施工计划

## 当前 R9 / 0.10.0 限定模块已验收（2026-10-24）

根已完成本计划的现存 DOO 特殊地形冷预览及既有 low14 高度派生/恢复/保存限定验收，详[0.10.0 报告](ACCEPTANCE-0.10.0.md)。CPU/race 各 103 主按 43@8409d29＋58@41c7f5e＋2@25915fd 闭合；GPU 实际恢复 3/4，GUI 实际 10/0，唯一 SaveAs/独立完整审计/同 EXE 新 PID 通过。产品沿 41c7f5e 的 0.10.0 EXE，1996 编译输入保持；原失败与修复来源不删。

本节只同步验收现状，不重写 b11620c 审定正文、原实施/修复历史或 R8 及更早封存。完整 V3、特殊顶部拾取、新 special 作者、原生 Shift/旧 GUI seek、现场环境/G3 等未闭门保持。七文档维护待根独立提交与新封存，不预填其身份。

## R9 实施、修复与计划形成时历史（以下原文及顺序保持）

以下“当前/待验证”描述属于记录形成时点；现状以本节和验收报告为准。

## 当前 R9 / 0.10.0 开发完成，待根集中验证（2026-10-24）

[正式计划](R9-SPECIAL-TERRAIN-PLAN.md)已由根提交为 `b11620cb40d8998f596246ba2d168668cd45d3ee`，并获[整批实施授权](../tmp/r9-20261024/root-coordination/implementation-authorization-r0.md)。A22、B5、C21 共 48 路径及 B 独立工具均已完整交付源码；相关 CPU/race 各 103 主/8 包、GPU 6 捕获请求＋2 独立 probe 均待根执行，尚无本批通过结论。0.10.0 为已写版本常量，尚未构建新产品。

真实 typed 字段/独立来源、MaxHeight、active-only 模型、完整动态 halo、恢复和有界摘要已落源；支持域与未闭事项仍以正式计划为准。

C 只做本人 gofmt、文本/声明/链接和长度 SHA 静态核对；19 新＋28 直接旧主共 47 个声明齐备，不表示编译或运行通过。当前来源见[实施 READY](../tmp/r9-20261024/c-implementation-r0/ready-manifest-r0.json)。R8 原报告/计划和933项封存、R7更早证据保持；特殊顶部拾取、special作者、原生Shift组合、现场环境/G3及完整V3仍未闭。

## b11620c 审定计划及更早形成时记录（以下原文保持）

2026-10-24，目标版本 **0.10.0**。**计划待根提交，产品未开工／未验证。** 当前授权仅维护本计划及五份当前入口；根保存独立计划提交后，另给A/B/C整批产品、合同和独立fixture实施授权。本文件不授权提前改源码、版本常量、脚本或生成地图，不预填开发提交、测试通过或0.10封存身份。

当前已验产品仍为`9930b9f928d04ec98af78dcfd9bb912189d6e492`的0.9.0，R8验收提交为`948d5ca67e360ec397842781973860596c23bdc8`。R8[实际封存清单](../bin/0.9.0/9930b9f928d04ec98af78dcfd9bb912189d6e492/r8-production-r0/acceptance-manifest-r0.json)的SHA256为`dc0f6f24e40c1e6805fcb006a3b9394669df27c852ef511bd322d58a86047c9a`，933项证明和七份冻结文档；[R8原计划](R8-BLIGHT-BRUSH-PLAN.md)、[0.9报告](ACCEPTANCE-0.9.0.md)、R7及更早原件和封存保持。当前入口以新增文首说明现状，下方历史原文、字节及顺序不追改。

## 1. 审定输入、证据层次与完整目标

本批完成**既有DOO特殊地形模型的冷预览，以及既有low14高度编辑的完整局部暖派生、Undo/Redo、同Doc恢复和保存保全**。不新增special放置、删除、旋转或作者位；ground-only点击不冒特殊模型顶面／桥面拾取已完成。完整原生渲染＋WE编辑仍是V3目标，冲突时优先KKWE可编辑方式；本批边界不取消后续工具或效果。

根的[正式计划维护授权](../tmp/r9-candidate/root-coordination/formal-plan-authorization-r0.md)及[精确合并清单](../tmp/r9-candidate/root-coordination/unified-plan-r0.json)是范围裁决。合并清单93360B，SHA256 `974b6dc3e3df920ad847135581bc2b9a034a4d82b05d992147badb41e99a07e5`：**48路径＝A22/B5/C21；103个CPU/race相关主＝33新＋70直接旧，8包，归属冲突0**。五份READY的138项冻结载荷逐项身份通过，只是静态审定，不是实现或测试通过。

根已建立[施工前保护基线](../tmp/r9-candidate/root-coordination/protected-inputs-before-r0.json)，1143个去重项，413074B，SHA256 `472f1787bcb913db32ac1f8115956b4371ae7e2b2b6c817f450ee1eb99b37922`；含原63项、R8的933项封存、真实客户端原件与R9冻结候选等，旧身份已核相符。这是事实完整性检查，不冒产品验证；六份当期可维护文档不在禁止修改集合。

| 冻结输入 | 本计划采用的范围与身份 |
| --- | --- |
| [A原特殊地形闭证](../tmp/r9-candidate/a-special-native-r0/closure-r0.md)／[READY](../tmp/r9-candidate/a-special-native-r0/ready-manifest-r0.json) | 原盘第二uint与冷runtime0、端点／alpha／高度准入、原32偏移。READY SHA `8de2899a894e7cd16e29591516bb717501928ff6994aee8eb3ed703f5f112bb5` |
| [B实际派生getter](../tmp/r9-candidate/b-special-getter-r0/closure-r0.md)／[路径合同](../tmp/r9-candidate/b-special-getter-r0/path-contract-r0.json)／[READY](../tmp/r9-candidate/b-special-getter-r0/ready-manifest-r0.json) | file/numVar独立两层来源、typed I/F/S及单byte后缀；路径合同SHA `99cd657dad083f164794a88993472047b14e61b210d952fb09a64a689bb3ed26`，READY SHA `0701471de2d0a0283e8812f32b93b9c9dee785e55340d2a213a640ca84d43621` |
| [A最终API](../tmp/r9-candidate/a-api-r0/api-candidate-r0.go.txt)／[合同](../tmp/r9-candidate/a-api-r0/contracts-r0.md)／[READY](../tmp/r9-candidate/a-api-r0/ready-manifest-r0.json) | API6551B，SHA `d4bb731fe38dfb6b67f704f2d99dd62be028a9dac883f043bdfe3a102e46768e`；READY SHA `1f58d774b70bbfecfc1984cd168c62ee073cfffebf7607ac5ae557bf4ad9e548` |
| [B最终交界评审](../tmp/r9-candidate/b-interface-review-r0/review-r0.md)／[READY](../tmp/r9-candidate/b-interface-review-r0/ready-manifest-r0.json) | 渲染生产／公开DTO零扩口、唯一小GPU。READY SHA `b2e8a0d9529f7243443616e960c48379ab748ea1b86148dd17bcb73ed87badbc` |
| [C完整范围](../tmp/r9-candidate/c-scope-r0/scope-r0.md)／[API](../tmp/r9-candidate/c-scope-r0/api-candidate-r0.go.txt)／[合同](../tmp/r9-candidate/c-scope-r0/contracts-r0.md)／[READY](../tmp/r9-candidate/c-scope-r0/ready-manifest-r0.json) | 真实资源／字段／政策／有界摘要和GUI保存分层。READY6501B，SHA `ca6d823c5948e8b8481aa4ab09449fa8e285141d7acb95e1caf4416cad2202b7` |
| [A真实41点独立表](../tmp/r9-candidate/a-api-r0/real-control-literals-r0.json) | 60593B，SHA `ca5c9770a2b4f647207e5830f264fc82d28fa93f6f3f90cb48f8566a2728ec92`；独立RNE64/f32位置／Ground读域，不是产品或原机运行 |
| [C权威GUI/Save oracle](../tmp/r9-candidate/c-scope-r0/gui-save-oracle-r0.json)／[执行门说明](../tmp/r9-candidate/c-scope-r0/gui-save-plan-r0.md) | 35169B，SHA `268a4cb9e1d6ecfd2aeb75ab30209b73687cc1cd774a4e5ecdc9358265619285`；原图字节、全点／全格与唯一固定保存态 |

原字节／现存反汇编闭证、既有R6数学与ABI推论、V3容器兼容裁决、独立实物读取、待实施合同及真实窗口是不同层次。原证没有提供的producer或现场DLL语义，不由V2字符串结果或本机运行补成“原生已证”。本次只读实物是根另授的独立StormLib检查，四原客户端归档当时前后完整长度／SHA／mtime保持；不等于产品loader、实际呈现或保存已通过。

## 2. 固定所有权与48条准确路径

固定新池继续为A `v3_math_fresh_sol`、B `v3_render_fresh_sol`、C `v3_integration_fresh_sol`，均 **GPT-6.1 Sol/max**。不派生、不唤醒旧池；根仅协调、源审、集中验收及串行Git。A独占纯规则和editdoc/cliff，B独占render及版本／构建脚本，C独占其余资源、宿主、共享格式和维护；跨界先协调，不代写对方类型。历史R6归属不追改。

| owner | 产品／构建路径 | 合同路径 | 合计 | 新CPU主 | 直接旧主 |
| --- | ---: | ---: | ---: | ---: | ---: |
| A | 16 | 6 | 22 | 11 | 31 |
| B | 3（版本资源／两脚本；渲染生产0） | 2（CPU／唯一GPU） | 5 | 3 | 11 |
| C | 13 | 8 | 21 | 19 | 28 |
| 合计 | 32 | 16 | 48 | 33 | 70 |

### 2.1 A（22路径）

| 路径 | 变更／性质 | 准确职责 |
| --- | --- | --- |
| `internal/war3/special/types.go` | 新增／生产 | 唯一raw/runtime/Height/来源/预算/错误DTO和不可变所有权；不引入宿主、资源IO或随机流 |
| `internal/war3/special/height.go` | 新增／生产 | 真实MaxHeight float32及SourceKey编译；唯一复用water.GroundDefinition和InitialMinLayer |
| `internal/war3/special/runtime.go` | 新增／生产 | 原序准入/原signed端点/alpha诊断/覆盖/TouchesPoint/原序首runtime/PathingPixel；身份与预检成本 |
| `internal/war3/special/path.go` | 新增／生产 | B已闭typed file/numVar冷路径核；runtime0，不使用kkwerand |
| `internal/war3/special/height_test.go` | 新增／合同 | 真实MaxHeight源绑定及唯一Ground规则、非法输入边界 |
| `internal/war3/special/runtime_test.go` | 新增／合同 | Q01..Q10独立字面期望、原序激活/覆盖/所有权/预检容量/身份 |
| `internal/war3/special/path_test.go` | 新增／合同 | 独立路径字面期望、byte后缀/反斜线/空file、输入错误；不抽随机 |
| `internal/war3/cliff/types.go` | 修改／生产 | SpecialRuntime/SpecialModels与NeedTexture公开增量；ModelRequest保持原形 |
| `internal/war3/cliff/selection.go` | 修改／生产 | 同Definition实际覆盖/display/reasons；原点唯一chunk及原runtime序追加；真实ID11纹理域需求 |
| `internal/war3/cliff/special.go` | 新增／生产 | special选择私有plan、原始ordinal/runtime关联、独立请求域、SpecialModelIDs与getter |
| `internal/war3/cliff/source.go` | 修改／生产 | instance私有base仅一次XY偏移，不污染SourceDefinition，完整GEOS/layer/UV/primitive保持 |
| `internal/war3/cliff/cold.go` | 修改／生产 | 保存同Definition，实际special槽矩阵/Ground/cold-hot计划完整纳入现有循环 |
| `internal/war3/cliff/seam.go` | 修改／生产 | 57F790先首runtime再同时重定位chunk与range查询到origin，维持原slot首序 |
| `internal/war3/cliff/state.go` | 修改／生产 | 共享不可变Definition及完整语义身份，保持Clone/COW/几何Key域分离 |
| `internal/war3/cliff/cost.go` | 修改／生产 | 新私有plan和实例成本预检；共享Definition不重复归State，保512MiB联合上限 |
| `internal/war3/cliff/special_test.go` | 新增／合同 | 原序/一次偏移/57F790/完整Ground逆依赖/COW与恢复/预算/几何身份五主 |
| `internal/editdoc/types.go` | 修改／生产 | PathingRules仅新增同一不可变SpecialRuntime字段，原raw DTO和作者协议不变 |
| `internal/editdoc/pathing.go` | 修改／生产 | 保留共享runtime引用；旧legacy私有覆盖与R9事实分型，不改变历史/Save3公式 |
| `internal/editdoc/pathing_rules.go` | 修改／生产 | 冷Bind逐raw身份及实际origin layer校验；R9拒混图/禁止全raw旧覆盖；失败不发布 |
| `internal/editdoc/pathing_terrain.go` | 修改／生产 | 地形寻路覆盖首runtime和真实像素读取；六类别/selector/sticky/局部COW复用 |
| `internal/editdoc/special_pathing_test.go` | 新增／合同 | 同Def路径事实、准入/实际RGB分型、合法low14/历史/失败/legacy边界 |
| `internal/editdoc/special_save_test.go` | 新增／合同 | 真实归档完整members预读/DOO尾/rawuint/fullN/前缀/唯一W3E-WPM写集及新Doc冷重开 |

### 2.2 B（5路径）

| 路径 | 变更／性质 | 准确职责 |
| --- | --- | --- |
| `internal/render/cliff_special_test.go` | 新增／直接CPU合同 | 直接CPU合同 |
| `internal/render/renderer_r9_gpu_test.go` | 新增／windows唯一实际GPU小主及本人助手 | windows唯一实际GPU小主及本人助手 |
| `build/windows/version.rc` | 修改／目标版本资源0.10.0 | 目标版本资源0.10.0 |
| `scripts/build.ps1` | 修改／版本与bin/0.10.0完整来源/产物规则 | 版本与bin/0.10.0完整来源/产物规则 |
| `scripts/verify-related.ps1` | 修改／未来根统一准确主名单直接嵌入；当前不改脚本 | 未来根统一准确主名单直接嵌入；当前不改脚本 |

### 2.3 C（21路径）

| 路径 | 变更／性质 | 准确职责 |
| --- | --- | --- |
| `internal/war3/slk/slk.go` | 修改／产品 | 原K追加typed I/F元数据，旧查询语义保持 |
| `internal/sceneimport/import.go` | 修改／产品 | 完整special准备阶段及恢复建State前复用原Definition |
| `internal/sceneimport/resources.go` | 修改／产品 | SameResources比较special完整不可变语义/源 |
| `internal/sceneimport/special_fields.go` | 新增／产品 | 独立typed字段/直接W3D影响域/来源键 |
| `internal/sceneimport/special_resources.go` | 新增／产品 | 真实pathTex尝试/读取/预算及模型资源上下文 |
| `internal/sceneimport/special_rules.go` | 新增／产品 | 真实Height/raw/A唯一Compile及active模型规则 |
| `internal/sceneimport/r2_resources.go` | 修改／产品 | 同Definition的runtime寻路；完整raw身份而非旧全raw图像 |
| `internal/sceneimport/cliff_resources.go` | 修改／产品 | 同Definition进selection/state，实际ID11目录与规范hash |
| `internal/sceneimport/capabilities.go` | 修改／产品 | 仅完整R9资源解除已闭special高度限制，保其余门 |
| `internal/sceneimport/terrain_policy.go` | 修改／产品 | 同Doc真实special准备和完整View/halo资格 |
| `internal/app/types.go` | 修改／产品 | Version0.10.0及有界CPU Snapshot.Special |
| `internal/app/controller.go` | 修改／产品 | 同State锁/Doc/loading下复制自有冷摘要 |
| `internal/app/special_view.go` | 新增／产品 | CPU摘要数组/文本限额及冷热分层 |
| `internal/war3/slk/special_typed_test.go` | 新增／合同 | 新增直接合同：TestR9SLKTypedCellPreservesIAndFWithoutStringCoercion、TestR9SLKTypedMetadataKeepsLegacyQueriesAndErrors |
| `internal/sceneimport/special_fields_test.go` | 新增／合同 | 新增直接合同：TestR9SpecialFieldSourcesRemainIndependent、TestR9SpecialFieldMissingEmptyAndUnsupportedTypes、TestR9SpecialObjectOverrideInfluenceIsExplicit |
| `internal/sceneimport/special_resources_test.go` | 新增／合同 | 新增直接合同：TestR9SpecialFootprintSelectionAndFailureContext、TestR9SpecialModelSourceAndReplacementClosure、TestR9SpecialResourceBudgetPrecedesDecodeAndPublication |
| `internal/sceneimport/special_rules_test.go` | 新增／合同 | 新增直接合同：TestR9SpecialMaxHeightUsesActualSources、TestR9SpecialRuntimeCompilesOnceBeforePathingAndSelection、TestR9SpecialInactiveRecordsDoNotReadModelFields |
| `internal/sceneimport/special_policy_test.go` | 新增／合同 | 新增直接合同：TestR9SpecialHeightPolicyUsesActualFullHalo、TestR9SpecialPolicyKeepsUnclosedConsumersBlocked |
| `internal/sceneimport/special_integration_test.go` | 新增／合同 | 新增直接合同：TestR9SceneImportSpecialColdEntryIsComplete、TestR9SceneImportSpecialRawRuntimeAndGEOSAreSeparate、TestR9SceneImportSpecialRecoveryComparesContentAndSources |
| `internal/app/special_recovery_test.go` | 新增／合同 | 新增直接合同：TestR9ControllerSpecialRecoveryKeepsCheckpointAndTail、TestR9ControllerSpecialFailureKeepsAuthorAndRetry |
| `internal/app/special_view_test.go` | 新增／合同 | 新增直接合同：TestR9SpecialSnapshotOwnsBoundedColdFacts |


本批不改FW、gitlink、shader、普通ground UV、R8共享Process生命周期或作者／保存公共路由。独立fixture后续归B，唯一建议实现目录为`tmp/r9-20261024/b-acceptance-fixture-r0/`；它是临时工具源码，不计产品48路径，当前也未授权实施。正式维护仅本计划及AGENTS、README、CONSTRUCTION-PLAN、INTERFACES、PROTOCOL-AND-EVIDENCE六份；验收报告由根后续另授，不预写。

## 3. 唯一Definition、三层身份与实际消费者

新增A纯包`internal/war3/special`只依赖既有water不可变GroundDefinition，不依赖资源I/O、cliff、editdoc、render、宿主或随机流。C在普通表／物编表齐后、R2寻路准备之前完成：完整DOO原尾读取→全部raw的pathTex独立字段解析／图像物化→真实MaxHeight→A一次Compile→仅ActiveTypes的file/numVar→实际模型／纹理闭合。全部成功才发布作者许可与renderer，不发布半套Prepared。

1. **raw层**保全部DOO记录原序和第二raw uint32，slice索引是唯一Ordinal；不能排序、去重、截byte或按盘值选模型。保存保护完整原尾，准入失败不删raw。
2. **runtime层**按原盘顺序紧排通过项，冷Variation恒0，分别保RawOrdinal；分型为NoRuntimePathTexNone、NoRuntimeBounds、NoRuntimeHeight、RuntimeActive。范围失败未读origin层时HasOriginLayer=false；不填0冒实际读取。
3. **几何层**只由真实下游模型编译决定。有效零GEOS、无runtime、坏模型是三件事；不能因零几何删除runtime/raw，也不能把坏读降None。所有GEOS、原primitive/normal、静态层及各CoordID UV都保真，不走普通Stand替代。

原非None图的范围按signed尺寸除4向零构成`[X,Y,X+W/4-1,Y+H/4-1]`，四端点按unsigned cell边界核，不clip。正尺寸小图／非4倍图不自动拒绝；小于4可形成倒向范围，原完整点采样与cell覆盖循环分域，A独立Q01..Q10矩阵锁住行为。零／负／溢出尺寸、正文长度错误或无法安全解释的原索引仍typed错误，不能越界访问，也不冒旧`%4==0`门等价于原生。

准入取真实origin低4层，X外/Y内访问包含末端点的完整点域；alpha按`max(4*d-1,0)`和原底行翻转。<=10偏移0、120..130偏移1、>=250偏移2，其它先诊断返回-1，再核originLayer+偏移在0..MaxLayer。未知alpha不是整条无条件失败；base1可抵消-1，base0则拒。全零alpha或全零RGBA的有尺寸正文仍是Image。None只来自已建立字段语义的已知无图；坏源和读取失败不能造None。

一份不可变Definition自有完整raw、唯一RGBA页、准入／诊断／覆盖；调用后不保Points或可变输入。初次同一次Compile的原对象同时进PathingRules.SpecialRuntime、SelectionInput.SpecialRuntime及最终State。raw数0可nil；raw>0即使全inactive也必须非nil，不能回legacy或用空Image绕门。R9 TerrainDoodads只保全部raw身份，Image空；pathing所有特殊覆盖切到Definition的真实runtime与原序首覆盖，不能继续铺全部raw。

每chunk先原ordinary/ramp顺序，再按runtime原序追加**origin落本chunk**的special槽，半开4cell归属和最后残块保持；跨chunk footprint不复制槽。实例私有base只施加一次X=`H*32*(-0.5)`、Y=`W*32*(+0.5)`偏移，再原矩阵／Ground／normal；warm不累计偏移，源prototype不改。

原57F790查询命中special覆盖时，先5F2F50取首runtime origin，**chunk选择和后续range查询坐标都改origin**；只换chunk不换坐标是错误。显示资格按四incident cell事实，active覆盖格沿原57E210为NoSurface，拒绝raw不能隐藏ground。原生活跃footprint范围、模型tight bounds、receiver／ground bounds各自保语义，不互相冒充或为了GUI重新显示隐藏ground。

每个实际模型顶点建立原R6 cold/hot Ground读取计划：NativeCell、18bit alias、clamp四角、inside门及normal门，失败inside的读取资格事实也保留。HeightDependencies.Query完整纳入NativeVisits∪ValueReverse、normal反向、真实reads与H7/alias资格halo；不得按footprint、刷头半径、模型tight bounds或origin裁剪，不开4096等截断，不在每笔全图／全模型重扫。

## 4. typed字段、真实MaxHeight与资源准入

### 4.1 SLK和物编的支持域

原派生getter从Doodads\\Doodads的file/index2与numVar/index9分别查询实际两层槽，字段可独立胜出；fallbackID分派不是递归继承。现CellInfo.Kind的CellNumber合并I/F，不能直接当原I。

C只追加typed NumericInfo，保旧Kind/Get/Row/Fold、原K/token和旧Parse接纳域。完整有符号十进制int32词法是本批明确I适配域，其它可物化合法F保F32 bits／token／来源；这属于V3 SYLK容器适配，V2只参考X/Y/K、引号和物编v1/v2布局，不整搬应用链或递归lookup。

| 已建立真实表／精确行列后的输入 | 本批裁决 |
| --- | --- |
| file原S | 保原字串；显式空与省略各记状态；不trim、不猜本地化 |
| file合法非S／有效省略 | getter有效空输出仍交路径核，可形成`.mdl`／`0.mdl`，不是KnownNone |
| numVar原I | 直接int32，含0／负数／边界，不clamp |
| numVar原S（含数字S）、Boolean、逻辑缺cell | 原合法非I/F或逻辑缺cell结果0，但来源状态不同 |
| numVar原F | 保type/token/bits/源，**typed Unsupported**；外部_ftol正文未闭，不声称原生同样拒绝F |
| CellUnknown、坏K、无法物化类型、整数溢出、非有限数值 | typed错误／Unsupported，不当合法非数值0 |
| 缺文件／坏读／坏表／未建立行列包装、坏引号、嵌NUL、未解WESTRING或超安全表述域 | 指定阶段／字段原因，不吞成逻辑空、0或None |

W3D本批支持**无歧义单一直接typed字段**，不是原两层producer完整闭合：

- 读物理Entries及真实Original／Custom Block，不用Reindex后的单map吞重复。NewID非零作有效键，否则OldID；只匹配目标有效键，不因别的custom条目OldID等于目标就误判影响。
- 直接支持仅有效键＝目标且OldID＝目标，无继承；Block不按NewID倒猜。所需dptx/dfil是ValueString，dvar是ValueInt，Level=0/DataPtr=0；每目标字段只能有一个物理直接修改。
- file与numVar/pathTex可分别来自不同Entry／Block，各自绑定完整来源；单字段无竞争时顺序不影响。重复或跨层同字段即使同值也typed Unsupported；相关继承、相关坏类型、非零level/data或影响未知tail明确拒，不递归追父。
- absent、present-empty、存在但无关、相关字段胜出是不同源状态。合法无关记录／name修改不全图误拒。坏I/O或坏容器不能等同逻辑无字段。
- 先解析全部raw的pathTex并交A激活，再只为ActiveTypes读取file/numVar。inactive的模型F／缺file／冲突／缺模型不提前失败；相关pathTex坏源不能借inactive跳过。

字段Key保真实表／W3D SHA、行列或Block/Entry/Mod原序、OldID/NewID/FieldID、typed值bits／字符串、Level/DataPtr/EndMarker与适配ABI；缺值与显式空不能合并。V2配置正文始终不读。

### 4.2 MaxHeight与下游模型、纹理

MaxHeight锁真实UI/MiscData的Terrain字段及地图war3mapMisc逐键覆盖，记录base/map存在性、字段缺／空／坏、有效值float32 bits和有效字段SourceKey。不能只取同名BrushRules值、15或8191。A CompileHeight唯一复用water.CompileGround/InitialMinLayer，同一HeightDefinition.Ground供cliff snapshot。原存储先落f32，再`(Value+256)/128`调用外部_ftol写+988；实物1536→14商精确。非整数向零属于既有water数学／ABI推论，原现场32位DLL正文／locale未闭，不能写成本次原字节证明。

冷模型名由A ColdModelPath唯一核：Variation=0，不抽共享随机；numVar signed>1才加一个byte `'0'`，先拼后反扫遇点去扩展／反斜线停止，再固定`.mdl`，正斜线不当停止符。不trim、不降variation、不在getter内探测模型。C现下游请求MDL时先同stem MDX再MDL，成功读取后锁格式；坏读或选中后坏解析硬失败，不改走普通对象、Stand或空模型。

special专用pathTex剥扩展后TGA→BLP构造保完整尝试链，初始BadRead/BadDecode可续下一suffix，但坏地图覆盖不转同suffix客户端。两候选均失败是V3 typed错误；**原冷reader可跳过单条而整体继续，与本严格策略不同**。普通R2入口不因此放宽。成功锁对象后的mip／profile错误不再选源。

ModelRequest保持原形ID/RequestedPath/CliffTypeIndex/Ramp/Variation。special实际origin cliff高nibble F退0，只决定原CliffIDs的ID11替换域；ordinal或TypeID绝不当索引。NeedTexture使真实需求进入RequiredCliffTypes，即使普通needs为空也读取texDir/texFile，不要求普通stem或CliffTypeRow.TexturePath。其它TEXS按实际源和完整flags/profile；NULL/stock、有效零GEOS及坏源各自分型。规则与资源失败均保typed Cause/来源链，不以任意错误或净证错误替原目标门过合同。

## 5. 真实实物、目录、预算与恢复

下表来自C独立[stage1](../tmp/r9-candidate/c-scope-r0/real-resources-stage1-r0.json)、[stage2](../tmp/r9-candidate/c-scope-r0/real-resources-stage2-r0.json)、[stage3](../tmp/r9-candidate/c-scope-r0/real-resources-stage3-r0.json)，完整归档／来源身份见[C来源清单](../tmp/r9-candidate/c-scope-r0/source-identities-r0.json)。读取证明实物与独立结构，产品真实selected来源、解码及呈现仍待后续核。

| 实物／用途 | 实际成员与归档 | 长度 | SHA256 |
| --- | --- | ---: | --- |
| 实际file/numVar/pathTex表 | `Doodads\Doodads.slk`，`War3Patch.mpq` | 403856B | `f5ad06d72286223ac010659ed760ae249ce85181d32caffff9c14acde3430574` |
| dfil/dvar/dptx映射 | `Doodads\DoodadMetaData.slk`，`War3Patch.mpq` | 7994B | `30715525db91e74233bde0e482618fa682527335d4584317229398854bb0ba5a` |
| Terrain.MaxHeight=1536 | `UI\MiscData.txt`，`War3Patch.mpq` | 9954B | `d097d3cbb4a03719a97591900b45ab42fdb847385819c3d5e7dd7b47d7d9b516` |
| CLdi真实替换纹理字段 | `TerrainArt\CliffTypes.slk`，`War3x.mpq` | 7573B | `200d75101bb0eaea4853d9f34df27c65e00513eb42af5fb11908dfd74eefa999` |
| YCx1专用模型 | `Doodads\Terrain\CliffDoodad\Ruinedfloor2x2_0\Ruinedfloor2x2_0.mdx`，`War3x.mpq` | 3419B | `02a0cfc1c1cf6b77f2d37a4a64ba6d355290753fa2481635dd015e7a0522e825` |
| 真实8×8蓝图／alpha0 | `PathTextures\8x8UnbuildableHeightA.tga`，`War3x.mpq` | 300B | `fabe9ecba151051f3d3742a9eda9a1dae3adbe65819e54f16c1dfaecb8a0dc98` |
| CrackedFloor原显式纹理 | `Textures\CrackedFloor.blp`，`War3x.mpq` | 569398B | `415442a0d52498f3f0f35049769cffae811f55ad0e1405858c3255c322aa4381` |
| Cliff0替换11纹理 | `ReplaceableTextures\Cliff\Cliff0.blp`，`war3.mpq` | 90592B | `8aa48aaf1e492ef27986bc89269300c1fe1a0295326dfb29261eb3cbbf1f97f1` |

实际YCx1为1GEOS、41顶点、141原索引、1材质2层、CoordID0/1两套41 UV；TEXS0是replaceable11空path，TEXS1为CrackedFloor。原8×8图RGBA的alpha全0、RGB全(0,0,255)，明确有图。两纹理的TGA候选均已只读确认缺失，BLP正文头／原mip范围有效；不能把独立结构检查说成产品已解码。地图Misc显式同值1536是未来合成输入，不能冒当前已生成地图。

冷目录单个 **256MiB联合账本**包含普通ground/cliff/blight、special raw/字段/覆盖索引、唯一RGBA/Definition、模型／纹理／来源与摘要事实。形状、长度、乘加溢出、record/pixel/准入工作上界、索引／诊断最大页和剩余预算必须在大图hash／遍历／copy前预检；A Limits每项显式正值，0不是无限。Decode和恢复临时copy峰值另预留；只有最终唯一体记长期账，不能把RGBA又留TerrainDoodads或manifest，也不能按raw重复计共享页。Estimate与成功Compile成本一致，所有失败不发布半表。

实例 **512MiB联合域**继续Owned＋本笔Export＋实际layer/receiver/normal GPU顶点和indices，包含实例base／cold-hot读计划／私有元数据，不能把特殊实例另拿满一个上限。共享不可变RGBA不在State重复收费；局部页COW、旧Export／flight引用和计数缓存保持。这些是逻辑预算，不冒Go heap／原程序峰值或总GPU驻留。

Definition语义Key含DocID、原W3E／DOO尾／尺寸、完整raw／字段／图像源、Height、真实准入layer／诊断／覆盖；CapturedRevision、当前low14/material不进冷语义Key。PathingRules.ID纳入同Definition及Height源／适配ABI，R8 BrushRules/随机不重置。CliffCatalogHash纳入完整规范special来源／资源；无special的旧模式保持原v1目录语义。

SameResources比较nil与已准备空runtime、不可变Definition语义及完整规范字段／来源内容；不能只看指针或可被保留的预存key。不同源同几何仍须恢复拒绝，Geometry/ChunkKey仅最终上传正文语义，不能把盘诊断或CapturedRevision混进几何缓存而强迫无效换Ref。

PrepareRecovery可私有重读／临时重编候选；完整Key、真实源、字段和激活事实等价后，**在新Selection/State建立前**丢临时体并复用原Definition，Doc不rebind policy/pathing/Process。最终仍一份RGBA；不能只换Prepared外壳指针或由冷重建覆盖旧热checkpoint。源／alpha／MaxHeight／原raw漂移失败，作者、旧CP与完整尾保持可重试；作者成功后的Apply/GPU失败不回滚作者。原三CP、同base、四槽完整有序尾及作者前背压保持，不造跨CPU/GPU事务或第四CP。

## 6. 精确接口、C观测及政策

完整类型以冻结[A API](../tmp/r9-candidate/a-api-r0/api-candidate-r0.go.txt)与[C API](../tmp/r9-candidate/c-scope-r0/api-candidate-r0.go.txt)原字节为准；以下签名和字段增量是正式接线入口，不把研究文件复制进docs。

```go
// A所有；special包。
func CompileHeight(HeightInput) (*HeightDefinition, error)
func (*HeightDefinition) Info() HeightInfo
func (*HeightDefinition) Ground() *water.GroundDefinition
func Estimate(Input) (Cost, error)
func Compile(Input) (*Definition, error)
func (*Definition) Info() Info
func (*Definition) ValidateBinding(Identity) error
func (*Definition) Raw(ordinal uint32) (RawInfo, error)
func (*Definition) Runtime(index uint32) (RuntimeInfo, error)
func (*Definition) Diagnostic(index uint32) (Diagnostic, error)
func (*Definition) ActiveTypes() []FourCC
func (*Definition) FirstAtCell(x, y int32) (RuntimeInfo, bool, error)
func (*Definition) TouchesPoint(x, y int32) (bool, error)
func (*Definition) PathingPixel(runtimeIndex uint32, px, py int32) (rgba [4]byte, inside bool, err error)
func ColdModelPath(ModelRule) (string, error)

// A所有；cliff包及editdoc字段增量。
const NeedTexture CliffFieldMask = 1 << 4
func (*Selection) SpecialRuntime() *special.Definition
func (*Selection) SpecialModelIDs() []ModelID
func (*State) SpecialRuntime() *special.Definition
// SelectionInput.SpecialRuntime *special.Definition
// SelectionInput.SpecialModels []special.ModelRule
// editdoc.PathingRules.SpecialRuntime *special.Definition
```

Input准确包含Identity、CapturedRevision、Points `[][7]byte`、Height、全量Records、对齐Footprints及显式Limits；ModelRule为TypeID、resolved File/NumVar及两条独立源键。PathingPixel接**全局32单位寻路像素**，反向Y与准入alpha采样分域；合法网格图外inside=false，非法索引typed错误。新Selection模式要求旧Special为空，SpecialModels刚好覆盖ActiveTypes，不多读inactive类型。现State.Clone/Info/Cost/ExportChunks、HeightPatch/HeightDependencies/HeightUpdate形状不扩，B无新DTO。

C在CellInfo追加NumericInfo，新增SpecialFieldSource／SpecialHeightSource／SpecialImageSource／SpecialCatalogManifest／PreparedSpecial，Prepared.Special指向自有不可变事实；SpecialFieldError与SpecialResourceError提供Error/Unwrap，保字段／阶段／raw序／requested-selected／Resource／attempts及Cause。CliffManifest.SpecialRuntime保规范special目录，旧Special只留legacy独立合同。实际字段定义、错误结构及全部文本identity绑定C冻结API，不由普通Profile递归lookup构造。

C拟追加`Snapshot.Special *SpecialResourceSnapshot`，沿原Observation.State，同State锁与当前Doc/loading判断；无prepared、错Doc、加载／换图中返回nil。它只描述**初始已安装CPU Prepared冷事实**，包括DocID/CatalogHash/DefinitionKey、MaxHeight实际来源／bits／MaxLayer、raw/runtime/诊断总数、各raw第二uint和分型、file/numVar/pathTex独立来源、实际requested-selected模型格式／源SHA及现TerrainSourceInfo的GEOS/材质/层/纹理/编译ABI，以及真实纹理对象源/fullflags/profile。模型摘要不另Export整份GEOS；41点／两UV完整结构由实物与CPU合同证，不假装State已有顶点观察。

raw、字段、模型数组各最多32，整份纹理条目合计最多32；token／值至多256 UTF-8字节，path/source/profile至多1024 UTF-8字节，展示文本总计32KiB。截断保完整原bytes/SHA、typed值／源键／规范目录hash，并标逐项及总Truncated；冷准备时物化完整文本identity，State不重新hash巨长输入、不做I/O。不导出pixels/mips正文，不加route/Observation方法、Applied或epoch，不将实现诊断放入GUI用户流程。

政策仅凭真实同Doc完整prepared State／Definition／实际模型源解除已闭special高度限制；既有height/material双域、调用期真实View和完整halo、7B／fullN／DOO保护、两处d0桥和完整尾保持。不能把before/after净证造假或因carrier Noop未进policy而宣称拒因通过；View不保留、不重入Doc、不做资源I/O，不强等BaseRevision与旧renderer mirror。水岸线、blight高度、未知投影、未准备资源及拓扑作者位继续拒。冷摘要不代当前热Applied：热几何与hash取实际Render.Status、同Doc新completed/presented Receipt的CliffSampleHash/TerrainDerivedHash和PNG。

## 7. 103个CPU/race主与准确选择器

以下逐名由根冻结合并清单生成，owner、新／直接旧及8包计数完全一致；CPU和race用同集合，GPU另列，不扩大到全仓、旧整组或无关性能测试。新主当前尚未实现，旧主列入是直接受影响关系，不代表本轮已重跑。精确selector完整锚定主名，禁止前缀漏选、任意跳过或把子测试数充主数。

### 7.1 `./internal/app`（C：3新＋8直接旧＝11主）

新增主：

- `TestR9ControllerSpecialFailureKeepsAuthorAndRetry`
- `TestR9ControllerSpecialRecoveryKeepsCheckpointAndTail`
- `TestR9SpecialSnapshotOwnsBoundedColdFacts`

直接旧主：

- `TestR2ControllerRecoveryBackpressurePrecedesAuthorAndKeepsCanonicalDelta`
- `TestR2ControllerRecoveryRejectsMissingForeignOrRepeatedTail`
- `TestR6ControllerCliffInitialGPUFailureKeepsRealColdBase`
- `TestR6ControllerCliffRecoveryPreservesHotStateAndWholeTail`
- `TestR6ControllerCliffRecoveryRejectsCatalogOrCheckpointDrift`
- `TestR7BlightRecoveryCatalogAndFullTail`
- `TestR7TerrainViewCompletedFrameAndRestore`
- `TestR8ControllerProcessBindingAndRecovery`

准确选择器：

```text
^(TestR2ControllerRecoveryBackpressurePrecedesAuthorAndKeepsCanonicalDelta|TestR2ControllerRecoveryRejectsMissingForeignOrRepeatedTail|TestR6ControllerCliffInitialGPUFailureKeepsRealColdBase|TestR6ControllerCliffRecoveryPreservesHotStateAndWholeTail|TestR6ControllerCliffRecoveryRejectsCatalogOrCheckpointDrift|TestR7BlightRecoveryCatalogAndFullTail|TestR7TerrainViewCompletedFrameAndRestore|TestR8ControllerProcessBindingAndRecovery|TestR9ControllerSpecialFailureKeepsAuthorAndRetry|TestR9ControllerSpecialRecoveryKeepsCheckpointAndTail|TestR9SpecialSnapshotOwnsBoundedColdFacts)$
```

### 7.2 `./internal/editdoc`（A：2新＋12直接旧＝14主）

新增主：

- `TestR9SpecialArchiveSaveAndReopen`
- `TestR9SpecialSharedRuntimePathingAndHistory`

直接旧主：

- `TestR2PathingArchiveWholeGridPreservesUnknown`
- `TestR2PathingBindingAndColdInputOwnership`
- `TestR2PathingFullTerrainColdReference`
- `TestR2PathingLocalCOWReadsAndFailure`
- `TestR2PathingSaveFailureAndStickyAuthorNetZero`
- `TestR2PathingSaveTouchedCheckpointAndSecondSave`
- `TestR2PathingSelectorsAndPackedReference`
- `TestR6DryCliffRampHeightPathingHotReference`
- `TestR8BlightPathingSaveAndReopen`
- `TestR8TerrainPolicyViewAndFullHalo`
- `TestResidentArchiveSaveAndReopen`
- `TestResidentSaveFailuresAndProtectedIdentity`

准确选择器：

```text
^(TestR2PathingArchiveWholeGridPreservesUnknown|TestR2PathingBindingAndColdInputOwnership|TestR2PathingFullTerrainColdReference|TestR2PathingLocalCOWReadsAndFailure|TestR2PathingSaveFailureAndStickyAuthorNetZero|TestR2PathingSaveTouchedCheckpointAndSecondSave|TestR2PathingSelectorsAndPackedReference|TestR6DryCliffRampHeightPathingHotReference|TestR8BlightPathingSaveAndReopen|TestR8TerrainPolicyViewAndFullHalo|TestR9SpecialArchiveSaveAndReopen|TestR9SpecialSharedRuntimePathingAndHistory|TestResidentArchiveSaveAndReopen|TestResidentSaveFailuresAndProtectedIdentity)$
```

### 7.3 `./internal/render`（B：3新＋11直接旧＝14主）

新增主：

- `TestR9SpecialCheckpointTailAndCatalogIdentity`
- `TestR9SpecialRenderAllGEOSLayersAndOrder`
- `TestR9SpecialSparseDeltaCandidateAndFlightLifetime`

直接旧主：

- `TestR6CliffAtomicFrameScopeAndCache`
- `TestR6CliffBudgetAndDeclaredResources`
- `TestR6CliffColdHotGeometryAndLocalClosure`
- `TestR6CliffJointApplyFailureAndRetry`
- `TestR6CliffLightingScopeAndNormalLines`
- `TestR6CliffNativeDrawOrderMaterialAndSampling`
- `TestR6CliffNativeVisitsReverseAliasesAndFullChunk`
- `TestR6CliffOldPacketsFlightsAndRecovery`
- `TestR6CliffStaticSourceLayersPrimitivesAndReplacement`
- `TestR6TerrainSpatialLayoutGroundWaterShadeObjects`
- `TestR7BlightHotCheckpointAndOrderedTailRecovery`

准确选择器：

```text
^(TestR6CliffAtomicFrameScopeAndCache|TestR6CliffBudgetAndDeclaredResources|TestR6CliffColdHotGeometryAndLocalClosure|TestR6CliffJointApplyFailureAndRetry|TestR6CliffLightingScopeAndNormalLines|TestR6CliffNativeDrawOrderMaterialAndSampling|TestR6CliffNativeVisitsReverseAliasesAndFullChunk|TestR6CliffOldPacketsFlightsAndRecovery|TestR6CliffStaticSourceLayersPrimitivesAndReplacement|TestR6TerrainSpatialLayoutGroundWaterShadeObjects|TestR7BlightHotCheckpointAndOrderedTailRecovery|TestR9SpecialCheckpointTailAndCatalogIdentity|TestR9SpecialRenderAllGEOSLayersAndOrder|TestR9SpecialSparseDeltaCandidateAndFlightLifetime)$
```

### 7.4 `./internal/sceneimport`（C：14新＋18直接旧＝32主）

新增主：

- `TestR9SceneImportSpecialColdEntryIsComplete`
- `TestR9SceneImportSpecialRawRuntimeAndGEOSAreSeparate`
- `TestR9SceneImportSpecialRecoveryComparesContentAndSources`
- `TestR9SpecialFieldMissingEmptyAndUnsupportedTypes`
- `TestR9SpecialFieldSourcesRemainIndependent`
- `TestR9SpecialFootprintSelectionAndFailureContext`
- `TestR9SpecialHeightPolicyUsesActualFullHalo`
- `TestR9SpecialInactiveRecordsDoNotReadModelFields`
- `TestR9SpecialMaxHeightUsesActualSources`
- `TestR9SpecialModelSourceAndReplacementClosure`
- `TestR9SpecialObjectOverrideInfluenceIsExplicit`
- `TestR9SpecialPolicyKeepsUnclosedConsumersBlocked`
- `TestR9SpecialResourceBudgetPrecedesDecodeAndPublication`
- `TestR9SpecialRuntimeCompilesOnceBeforePathingAndSelection`

直接旧主：

- `TestR2SceneImportColdRulesCoverFullPaletteAndNonDrawableShadows`
- `TestR2SceneImportFootprintFormatAndMapReadFailuresStayDistinct`
- `TestR2SceneImportSparseMapDefinitionsDoNotMergeClientTable`
- `TestR6SceneImportCliffBudgetPrecedesDecodeCloneAndRegister`
- `TestR6SceneImportCliffErrorsKeepTypedSourceChain`
- `TestR6SceneImportCliffHeightPolicyKeepsMaterialAndUnsafeConsumersBlocked`
- `TestR6SceneImportCliffMDLDispatchUsesInitialMagicWithoutParseFallback`
- `TestR6SceneImportCliffNextResourceOverBudgetIsAtomic`
- `TestR6SceneImportCliffRawSourcesKeepAllStaticLayers`
- `TestR6SceneImportCliffRowsPreservePaletteAndTypedFields`
- `TestR6SceneImportCliffSelectedBodyKeepsFormatAndBadRead`
- `TestR6SceneImportCliffSpecialOverlayKeepsRawRecordsAndKnownFootprints`
- `TestR7BlightBudgetPreflightAtomicity`
- `TestR7BlightCatalogLogicalIdentity`
- `TestR8SceneImportHeightFullHaloAndResourceReadiness`
- `TestR8SceneImportSameResourcesUsesRuleContent`
- `TestR8SceneImportViewIdentityAndSemanticFailures`
- `TestSceneImportPolicyHolderAndPartialCoverageAreHonest`

准确选择器：

```text
^(TestR2SceneImportColdRulesCoverFullPaletteAndNonDrawableShadows|TestR2SceneImportFootprintFormatAndMapReadFailuresStayDistinct|TestR2SceneImportSparseMapDefinitionsDoNotMergeClientTable|TestR6SceneImportCliffBudgetPrecedesDecodeCloneAndRegister|TestR6SceneImportCliffErrorsKeepTypedSourceChain|TestR6SceneImportCliffHeightPolicyKeepsMaterialAndUnsafeConsumersBlocked|TestR6SceneImportCliffMDLDispatchUsesInitialMagicWithoutParseFallback|TestR6SceneImportCliffNextResourceOverBudgetIsAtomic|TestR6SceneImportCliffRawSourcesKeepAllStaticLayers|TestR6SceneImportCliffRowsPreservePaletteAndTypedFields|TestR6SceneImportCliffSelectedBodyKeepsFormatAndBadRead|TestR6SceneImportCliffSpecialOverlayKeepsRawRecordsAndKnownFootprints|TestR7BlightBudgetPreflightAtomicity|TestR7BlightCatalogLogicalIdentity|TestR8SceneImportHeightFullHaloAndResourceReadiness|TestR8SceneImportSameResourcesUsesRuleContent|TestR8SceneImportViewIdentityAndSemanticFailures|TestR9SceneImportSpecialColdEntryIsComplete|TestR9SceneImportSpecialRawRuntimeAndGEOSAreSeparate|TestR9SceneImportSpecialRecoveryComparesContentAndSources|TestR9SpecialFieldMissingEmptyAndUnsupportedTypes|TestR9SpecialFieldSourcesRemainIndependent|TestR9SpecialFootprintSelectionAndFailureContext|TestR9SpecialHeightPolicyUsesActualFullHalo|TestR9SpecialInactiveRecordsDoNotReadModelFields|TestR9SpecialMaxHeightUsesActualSources|TestR9SpecialModelSourceAndReplacementClosure|TestR9SpecialObjectOverrideInfluenceIsExplicit|TestR9SpecialPolicyKeepsUnclosedConsumersBlocked|TestR9SpecialResourceBudgetPrecedesDecodeAndPublication|TestR9SpecialRuntimeCompilesOnceBeforePathingAndSelection|TestSceneImportPolicyHolderAndPartialCoverageAreHonest)$
```

### 7.5 `./internal/war3/cliff`（A：5新＋17直接旧＝22主）

新增主：

- `TestR9SpecialBaseGroundAndColdHotReference`
- `TestR9SpecialBudgetAndGeometryIdentity`
- `TestR9SpecialHeightDependenciesCOWAndRestore`
- `TestR9SpecialOriginSlotOrderAndReplacement`
- `TestR9SpecialSeamOriginLocatorReference`

直接旧主：

- `TestR6AuthorBrushSurfaceReference`
- `TestR6CliffCapacityBeforeAllocation`
- `TestR6CliffColdMatrixReference`
- `TestR6CliffColdSeamAndMergeReference`
- `TestR6CliffDebugNormalLineReference`
- `TestR6CliffGroundAndNodeReceiverReference`
- `TestR6CliffHeightColdHotReadPlanReference`
- `TestR6CliffHeightCOWFailureAndCheckpoint`
- `TestR6CliffHeightMaterialAndStampCompatibility`
- `TestR6CliffHeightNativeAndValueReverseReference`
- `TestR6CliffHeightWholeChunkNormalReference`
- `TestR6CliffSelectionPresenceMachine`
- `TestR6CliffSelectionReference`
- `TestR6CliffSourceBindingIdentity`
- `TestR6GroundPublicationReference`
- `TestR6GroundSurfaceNormalReference`
- `TestR6PackedGridWriterReference`

准确选择器：

```text
^(TestR6AuthorBrushSurfaceReference|TestR6CliffCapacityBeforeAllocation|TestR6CliffColdMatrixReference|TestR6CliffColdSeamAndMergeReference|TestR6CliffDebugNormalLineReference|TestR6CliffGroundAndNodeReceiverReference|TestR6CliffHeightColdHotReadPlanReference|TestR6CliffHeightCOWFailureAndCheckpoint|TestR6CliffHeightMaterialAndStampCompatibility|TestR6CliffHeightNativeAndValueReverseReference|TestR6CliffHeightWholeChunkNormalReference|TestR6CliffSelectionPresenceMachine|TestR6CliffSelectionReference|TestR6CliffSourceBindingIdentity|TestR6GroundPublicationReference|TestR6GroundSurfaceNormalReference|TestR6PackedGridWriterReference|TestR9SpecialBaseGroundAndColdHotReference|TestR9SpecialBudgetAndGeometryIdentity|TestR9SpecialHeightDependenciesCOWAndRestore|TestR9SpecialOriginSlotOrderAndReplacement|TestR9SpecialSeamOriginLocatorReference)$
```

### 7.6 `./internal/war3/slk`（C：2新＋2直接旧＝4主）

新增主：

- `TestR9SLKTypedCellPreservesIAndFWithoutStringCoercion`
- `TestR9SLKTypedMetadataKeepsLegacyQueriesAndErrors`

直接旧主：

- `TestR5SLKCellMetadataPreservesLegacyValues`
- `TestR5SLKMalformedQuoteMetadataPreservesLegacyAcceptance`

准确选择器：

```text
^(TestR5SLKCellMetadataPreservesLegacyValues|TestR5SLKMalformedQuoteMetadataPreservesLegacyAcceptance|TestR9SLKTypedCellPreservesIAndFWithoutStringCoercion|TestR9SLKTypedMetadataKeepsLegacyQueriesAndErrors)$
```

### 7.7 `./internal/war3/special`（A：4新＋0直接旧＝4主）

新增主：

- `TestR9SpecialColdModelPathReference`
- `TestR9SpecialHeightRuleSource`
- `TestR9SpecialRawRuntimeAdmissionReference`
- `TestR9SpecialRuntimeOwnershipBudgetAndIdentity`

直接旧主：

无。

准确选择器：

```text
^(TestR9SpecialColdModelPathReference|TestR9SpecialHeightRuleSource|TestR9SpecialRawRuntimeAdmissionReference|TestR9SpecialRuntimeOwnershipBudgetAndIdentity)$
```

### 7.8 `./internal/war3/water`（A：0新＋2直接旧＝2主）

新增主：

无。

直接旧主：

- `TestR5WaterGroundPatchFreezeAndInputFailures`
- `TestR6GroundCliffBridgeKeepsFrozenReadDomains`

准确选择器：

```text
^(TestR5WaterGroundPatchFreezeAndInputFailures|TestR6GroundCliffBridgeKeepsFrozenReadDomains)$
```


## 8. 唯一实际GPU计划

B唯一主为`TestR9SpecialActualVulkanDeltaRecoveryAndLifetime`，准确输入以[B权威r1](../tmp/r9-candidate/b-interface-review-r0/gpu-input-and-expected-r1.json)及[GPU计划](../tmp/r9-candidate/b-interface-review-r0/gpu-plan-r0.md)为准：56585B，SHA256 `fc50af3bd6aae913421636a2ea18f5d1b4d457e46c79a449d8206c8c4844183c`。使用**1GEOS／3点／2层、原PVTX021、默认0x7f和BackCull**；A r0仅供对应逐顶点字面参考，原PVTX012文件保历史，不能拿它覆盖B真正送入的索引。多GEOS／零层receiver只由新CPU结构合同覆盖，不冒这个GPU图像已覆盖。

真实A Doc产生低14／Undo/Redo，保完整canonical delta，再进现B Apply／实际Vulkan；不复制C两处bridge或政策算法，也不把B手工DTO当C真实接线通过。计划6个捕获请求对应rev1、3、4、5、7、恢复7，另2次独立无图probe。实际图像fence复制、observer完成、独立probe和flight分布由原始运行结果分别记录；不能把请求数或无图完成冒图像。

真实三CP取rev3，四条有序尾到current7；须同时核CliffUpdate RestoreRevision3/ReplayCount4、Shadow3/4、Surface stamp7、结果CP7与原CP3未变，不能因字节偶合就声称回放。没有公开Model/Special ReplayCount，不伪造字段或第四CP。迟交旧packet、held flight及same-device fresh owner必须实测；旧Closed、fresh绑定、完整新PresentTarget Ref不同和同packet fence/completed/presented receipt双门核身份。同GPUDevice的DeviceEpoch应相同且非零，Scene/ViewEpoch/Token可从1开始，不用其数值变大冒owner隔离。

此小GPU不代真实stock41点源、C真实政策／7B桥、GUI命中、SaveAs、独立审计或新PID，也没有原D3D8逐像素／FPS结论。新shader与旧shader重编均不在本批。

## 9. 独立小图、GUI、唯一SaveAs与新PID

### 9.1 事前原字节与完整基线

权威C oracle的九个显式成员如下；完整hex／SHA／保存终态在冻结JSON，独立工具不得据产品读回修期望。512B前缀每字节5a、MPQ始于offset512，是明确合成前缀，**不声称零售可运行地图**；容器(listfile)/(attributes)另记，不当显式用户成员写集。

| 原显式成员 | 长度 | 原SHA256 | 保存期望 |
| --- | ---: | --- | --- |
| `war3map.w3e` | 2072B | `4f15551cb61b8fb01aba2c6c8b0844c6babd5adc6a0b8440f806318451d90bed` | 仅point180固定+256raw，其余全字节不变 |
| `war3map.doo` | 72B | `4672c11b37fc7b1b4ef941939e71cbc6deeea40c7e4cecd04c5ce7008ec85608` | 非写集，原字节与SHA保持 |
| `war3map.w3i` | 169B | `924af84cd7e87d6dda6ca1f87e48ce86ab153a4f9e6a997c80146087e679b083` | 非写集，原字节与SHA保持 |
| `war3map.wpm` | 4112B | `b123a5d637ea6fa76ae06e9d9c7a22d3c41b32e14c17c30ea8b5e06060ea0870` | 逻辑写入，完整4096格与原正文同SHA |
| `war3map.shd` | 4096B | `ad7facb2586fc6e966c004d7d1d16b024f5805ff7cb47c7a85dabd8b48892ca7` | 非写集，原字节与SHA保持 |
| `war3mapMisc.txt` | 25B | `99c0fe8fcf9a249b8535be52c13346f52842edd971df42b5ca20098545ef7f4b` | 非写集，原字节与SHA保持 |
| `war3map.w3d` | 12B | `ca888f40c3caca805b37a5434c75de5550616e0795e7602fb91156f22dd90851` | 非写集，原字节与SHA保持 |
| `r9-fixture.txt` | 101B | `e46223e442a27e2e6293d19679a433f47c5606082fe8ddf766eef8d4907d6855` | 非写集，原字节与SHA保持 |
| `opaque/r9-preserve.bin` | 4B | `263cfd0e0977dcdcea479e137ce96d7a174a9d65e61063e403ca0e9347cdee57` | 非写集，原字节与SHA保持 |

W3E为v11／L／Custom1、GroundIDs=[Ldrt,Ldro]、CliffIDs=[CLdi]，17×17、原点(-1024,-1024)，49B头＋289×7B＝2072B。全点初值`002000000000f2`：raw8192、层2、高nibble F使special纹理索引退0。DOO v8/sub11普通count0、specialVersion0；三raw分别YCx1/FFFFFFFF@(8,8)、LWw0/17@(4,4)、YCx1/12345678@(16,16)，期望Active／None／Bounds拒，只有raw0成为runtime0/variation0。72B完整DOO／56B特殊尾及全部第二uint原样保全；有效空W3D 12B只证明present-empty且不相关，不触模型覆盖。

W3I v18为169B，正确八float顺序[-1024,-1024,1024,1024,-1024,1024,1024,-1024]，补边全0、playable16×16、Flags0x400；最终pathing Bounds明确[-1024,1024]²。mapMisc25B显式Terrain.MaxHeight1536，同值也须实际map源胜出。补边数值与最终Bounds分开，不以产品结果倒造边界。

完整64×64 WPM正文4096B：x/y均32..39的64格08，其余4032格40。手算原类别：全Bounds内平坦层2、无水／荒芜／坡崖、Ldrt/Ldro walk/fly/build均1；无special区只category4拒，投影40。runtime cells8..9用RGB(0,0,255)，覆盖替代普通分支，仅category2拒，投影08；alpha0仅使准入层偏移0，不删除RGB阻挡。None与Bounds拒raw不贡献。低14不改层／flag／材质／覆盖，所以全WPM保存仍零净差。这是独立原格式／类别手算，不调用产品pathing核；生成工具仍需真实源前检，不以R8同资源成功移记R9加载。

### 9.2 原生手势、固定数值与冷热图像

控点P=(10,10)/index180/world(256,256)，位于special覆盖cells8..9外；A独立41点表证明+256raw使10个模型顶点Z变化，vertex1 Z为`427ffff6`。旧vertex13猜P7,8已纠正，不作为输入。实际点击目标为已发布ground cell(10,10)内部world(260,260)，相机Eye=(260,-2340,2100)、Target=(260,260,0)、FOV≈1.0471975511965976、Near8/Far10000；名义1280×780仅布局，根按实际viewport换算并记录，不预填命中已通过。

先真实中文菜单选升高／Size1／圆笔，在该吸附域内短拖。每成功Stamp固定6.400000095367432世界步长量化25raw，N不预锁OS调度次数；按同Stroke成功End.NextSequence-1与成功非Noop stamp数独立选择事前N=1..24累计，完整允许点集仅180。最高150世界高度仍低于真实50度坡差界，不触邻点松弛。选择依据不得是最终7B；错误／Noop／异点／超声明序列先保失败，不能临时重造golden、注入测试开关或补PS按键绕过输入工具边界。

固定API数值门另列：原生手势Undo回原作者后，既有edit.Height的Rect=[10,10,10,10]、DeltaRaw=256；仅point180变为`002100000000f2`（raw8448），其余288点和全4096格不变。原生手势不能冒固定API已精确256，API也不能冒真实GUI输入。

图像顺序为初冷C0→原生hot Hn→首次Undo暖基线U0→Redo Hn→再次Undo U0→固定API hot H256→Undo U0→Redo H256→同Doc恢复H256。首次Undo核完整原7B并记录暖图，不先要求U0=C0；重复暖态相等必须由实际新帧／PNG核，记录图不是独立像素golden。原cold=1旋转源NRMS且可有序seam，warm=0不重跑冷seam、仅固定normal门命中处重算，其余保当前法线；相同最终W3E不证明任意冷暖normal／PNG等值。

同Doc恢复须保原热数据、完整热派生hash／目录／实际资源、历史和H256 PNG，不重bind作者或冷建覆盖checkpoint。GUI实际RestoreRevision/ReplayCount如实记录，若Replay0仍为0；不可移记B GPU的3/4。所有图像须关联当前Doc／作者／相机／env／模拟身份、实际新completed及presented receipt，不能用刷头、旧帧或CPU摘要当效果。

### 9.3 写集、审计及两进程

保存前严格hot态令originalDiff非0，真实point编辑令pathing.touched=true；现serialize因此逻辑写集**恰W3E/WPM**，即使WPM正文零净差仍会写。DerivedDirty只比较touched且header／正文diff；原作者净Undo可Dirty=false/DerivedDirty=false而PathingTouched=true，不能从Touched推脏。这里先声明与冷native一致的完整WPM基线，保原“不一致WPM首次物化”的独立旧合同，不为了验收强改产品清脏。

唯一原生SaveAs到本版bin不存在的新路径，不覆盖原图。独立副本审计重新完整读原图，再核严格终态289点、完整两Ground／一Cliff palette和头、4096格、七个非写成员、完整DOO及原特殊尾／第二uint和512B前缀；原图与客户端SHA／mtime保持。内容审计证明允许写域，实际SaveReceipt.WrittenMembers另证明逻辑写集；不能从MPQ压缩差分或WPM相同倒推没写。保存后Dirty=false/DerivedDirty=false，PathingTouched仍true；不靠第二次保存消脏。

第一PID正常退出，同EXE新PID原生Open保存副本：新Doc rev1、无Undo/Redo、PathingTouched=false，保存原7B及全WPM精确，cold三raw一runtime／原序variation0、客户端模型／图像SHA/profile和实际GEOS核对。map字段源转为保存副本的同字节成员并报告实际容器；DocID／原W3ESHA／容器改变，Definition／字段／目录key可不同。41点的独立cold位置数值由C真实prepare相关CPU合同核；真实窗口只核可观测的完整作者／WPM、准入／源／GEOS摘要及真实完成、呈现的新帧／PNG C1，不冒窗口直接读回41点坐标，**不要求C1等旧热H256**。两PID正常exit0/crash0、受控剩余0；工具失败另列，不覆盖原失败或把不测项目写通过。

B后续独立工具须有generate、audit、audit-save三条可单独运行入口及最终准确README CLI，唯一建议目录`tmp/r9-20261024/b-acceptance-fixture-r0/`。只用底层归档、声明原字节、独立格式和真实源前检；不得调用产品作者／special／pathing／C planner生成golden，也不以本批新NumericInfo自己证明自己的I/F。原图审计不信生成成功替全读，保存审计不信先前audit替重新基线；所有新产物在本版bin，已有报告／旧失败原件不覆盖。当前未实现、编译、生成或审计该工具。

## 10. 全批施工、集中验证与失败修复节奏

1. 根审六文档文本／链接／原文保全／长度SHA，串行保存独立中文计划提交；此时仍没有产品验证结论。
2. 根另下A22/B5/C21及B独立工具完整实施授权；固定三owner按冻结API完成全部产品和直接合同。C维护当期状态，保本初版审定正文及R8更早冻结报告／计划／封存；不得用临时半包开始验证。
3. 三路源码／合同／工具均完整READY，根核准确路径、声明／签名、来源及保护基线后保存开发检查点；开发者只按授权本人gofmt与静态核对。源码手写、工具源码、后续生成产物分别列manifest。
4. 根集中执行本计划103主／8包的CPU与race、唯一小GPU、0.10产品构建、独立生成及原图审计、真实窗口／新帧／唯一SaveAs／副本审计／新PID。只做直接相关范围，不跑旧整仓／旧大GPU、普通FPS或无关地图矩阵；不跳主、不放宽生产门使夹具通过。
5. 首轮所有失败收齐后，A/B/C整批诊断；根批准最小完整修复范围，各owner全修完READY再串行修复提交，集中复验受影响域及共享helper直接调用者。已过且源码未变者保原实际来源，不冒最终SHA整套重跑；工具失败、夹具错误、预期拒绝与产品缺陷分列，原日志保留。
6. 根按各层真实来源审定限定验收后另授权维护验收文档、独立验收提交及bin封存。不预填通过或seal，不push/tag、改写旧历史、替换已封存产物。

所有新增注释、维护、提交及标签说明中文；标识符／协议字段保持原样。临时／调研／诊断仅tmp，发布EXE／PNG／SaveAs副本／封存仅bin。独立工具、外部程序、原地图不纳产品提交；Git写入只根，提交前暂存白名单检查，不清理无关用户文件。用户已有V3持续开发授权保持，本内部施工门不要求再次向用户索要许可。

## 11. 未闭项与当前事实

特殊顶部／桥面拾取、special新增／删除／旋转、层／坡／水作者工具、岸线／形变／完整FX、局部灯／全局排序、旧GUI seek、同点混合作者、原生Shift＋鼠标组合、动态两层producer全语法／极端字符串、本地化挂载、原现场32位CRT／FPCW／locale及G3等继续列总路线，不因本模块限定而删除。SLK F当前Unsupported是明确支持域，非原生本来拒绝；V2格式参考不是原动态getter重实现。原D3D8像素等效、零售地图可运行和普通FPS没有本批承诺。

当前完成范围仅六文档计划维护及文本／链接／身份静态核。R9产品／合同／版本资源／脚本／独立fixture均未开工，Go/gofmt/type/test/race/list/vet/build、shader、产品/API/GPU/GUI、原PE/CRT、地图生成／审计及Git均未在本维护批执行。既有A/B/C候选的静态补证与C独立只读资源记录保其自身事实，不移记产品实现。六文档READY后冻结，等根审定／提交，再另授权整批施工。

## 12. b11620c 后整批实施记录（2026-10-24，未验证）

根的[实施授权](../tmp/r9-20261024/root-coordination/implementation-authorization-r0.md)之后，固定 A/B/C 已完整落地各自 22/5/21 路径；[A READY](../tmp/r9-20261024/a-implementation-r0/ready-manifest-r0.json) SHA256 `ba0c73655c71c37b366581539c51f8e855d4296b7e560174a0485f498d7018ea`、[B READY](../tmp/r9-20261024/b-implementation-r0/ready-manifest-r0.json) SHA256 `b6ae85d5dc4702fcf152c79e4dd81f9bd6c48fc26db4c033704b76e68e4df1ea`冻结。本记录追加实施事实，不改上方初版审定范围、原证/适配裁决或未闭边界。

C 的 typed SLK 元数据、无歧义直接 W3D、pathTex 逐候选 eager 读取、真实 MaxHeight、active-only 模型及 ID11 替换域均接入联合目录预算。原全部 raw/盘第二 uint、runtime 激活和实际 GEOS 分层；一次 Definition 共用，恢复临时重核完整目录/语义后在新 selection/State 前复用旧体，不重 Bind Doc。完整动态 View/halo 和旧作者门保持。`Snapshot.Special`使用冷末端有界缓存与只读 `ColdFacts()`复制：raw/field/model各32、纹理总32、单token/值256 UTF-8字节、path/source/profile1024、展示文本总32KiB，原完整hash/bytes及类型/计数保留；不在 State 内I/O、hash长token或 Export GEOS。

[19 新＋28 直接旧主的静态声明清单](../tmp/r9-20261024/c-implementation-r0/main-declarations-r0.json)及源码/文档身份见[C完整 READY](../tmp/r9-20261024/c-implementation-r0/ready-manifest-r0.json)。独立真实41点输入/位置期望只从冻结 C stage2与A独立表逐位转录到 C prepare 合同，不调用作者/special/planner倒造黄金，也不冒窗口数值读取或冷暖法线相同。B的[独立工具 READY](../tmp/r9-20261024/b-acceptance-fixture-r0/ready-manifest-r0.json) SHA256 `dec2e09221f33c79a1bb13aab2b6e91d89872eeb297f842682c8fb80d4f32a71`列 generate/audit/audit-save 源码；C不写或运行该工具。

当前只完成源码、本人 gofmt 与静态核对。尚未 Go 编译/test/race/list/vet/type、shader、产品/API/GPU/GUI、原PE/CRT、地图生成/审计或 Git；6 GPU捕获请求＋2probe、实际回放数、真实原生输入序列 N、唯一 SaveAs及新PID独立冷态均未执行，不预填通过或 seal。三方交付冻结后由根按103主/8包集中验收；失败仍先整批收齐与诊断，再授权窄修。原生 Shift、同点混合作者、顶部拾取、producer/现场CRT与G3、完整V3待办不因本次源码交付删除。
## R9 首轮集中结果与 r1 修复记录（2026-10-24，待复验）

根[首轮结果与修复授权](../tmp/r9-20261024/root-coordination/repair-authorization-r1.md)记录初次开发来源 `8409d295019da4d78b17a51fb3c9ab80b0982369`：CPU/race各103计划主中43通过、3失败、57因包编译失败未实际执行；GPU编译入口阻断而未执行，产品Go编译失败，没有可验新EXE。独立工具构建、9个真实资源前检、原图生成及另次完整审计已通过，工具/原图和旧失败产物保持；这些不能移记产品/GPU/窗口通过。

按[符号零追加授权](../tmp/r9-20261024/root-coordination/repair-clarification-r1.md)，A的[完整四项独立参考订正](../tmp/r9-20261024/a-repair-r1/real-control-correction-r1.json)为62951B、SHA256 `77054f42a0b94a7a210158dc47fe48eb4a720cc46c39d48b3c0d6fcaf6c9d152`。第14点源(128,-128,0)偏移后全+0；保留m9*z与末尾anchor+0的完整求和后，Y及从属v应为`00000000`。164个冷XYZ/热Z项仅该Y一项订正、163项保持；全部41热Z、41组读域及126合成项保持。原r0参考、冻结候选和失败记录不改；这不是产品数学变更或现场CRT/FPCW新实测，也不放宽逐位门或归一所有零。

C r1完整修复共2源码/合同路径：`cliff_resources.go`仅将特殊Definition私有runtime改为specialRuntime，既有ground runtime切片和接线保持；`special_integration_test.go`仅将同一第14点Y的`80000000`转录改为`00000000`，逐位比较及got/want诊断保持。准确身份见[本批READY](../tmp/r9-20261024/c-repair-r1b/ready-manifest-r1b.json)。六当期文档仅追加本记录，原审定正文/历史、C r1先前READY及旧封存保持。当前尚未修复复验；本人仅gofmt/文本/长度SHA静态核，未Go/type/test/race/build/list/vet、产品/API/GPU/GUI或Git。根等三路修齐后集中复验，真实窗口/保存/新PID仍未执行。