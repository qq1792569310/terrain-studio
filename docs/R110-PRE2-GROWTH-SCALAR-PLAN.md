# R110：PRE2余量增长与标量计量计划

2026-11-04，基线`78becab867afcac0857c075bfcf5e4f4e50b6ce6`。根已审定完整七件，五Go已集成`2bc0aac7142cfccafa65528b84994dae2d2546bb`，本计划以完整实现为父源保存第一待验检查点，集中CPU／GPU／candidate与正式验收待办；[本轮baseline](../tmp/r110-memory-copy-20261104/frame-cost-baseline-r0.json)已经完成，唯一当前状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 依据、取舍与冻结范围

[B定案r1](../tmp/r110-memory-copy-20261104/lanes/b-proposal-r1.md)与[宿主／Scalar源审](../tmp/r110-memory-copy-20261104/lanes/runtime-review-r0.md)锁两个可组合改动。正常非零quad／ready的持续呈现没有每pose必清arena证据；容量不足仍可重复精确申请。保R107 current／唯一spare、零quad／暂停切换／pending(true)／Close清退、SetView保旧及全Prepare失败归还，不能为保复用修改退场政策。

[旧heap读取](../tmp/r110-memory-copy-20261104/profile-read-r0.json)是actual6d累计且含冷加载，只供定位reserve／页scratch／计量热点，不是R109后当前稳态基线、不相加预测收益。余量可能增加实际retained／Private／WS；本批不预报RSS净省或总体内存下降，保R109通用声明门，不混WarmClone／粒子池共享或新GC策略。

## B：一次选cap与完整增长峰值

1. 一个私有整数增长式供arena四数组及页scratch V／I共用：need≤old保old；首次old=0精确need；其余`next=max(need,old+max(old/4,1))`，大跳仍精确。checked加法超int范围仅退need，不拒原可表达请求。
2. 先选一次完整新cap，再核旧current／spare／candidate旧cap／GPU页／R104scratch／getter与全部新增长数组同时峰值，然后make；不能仅付容量差，禁止预算失败后二次报价／回退精确need。失败沿原错误且旧base／cap／资源不变，不增quota或额外银行。
3. OwnedBytes／pre2HeldBytes／terrainAuxiliaryBytes仍按实际cap；draw段cap与所有len、逐float／WORD／深度序／hash／packing、FW同步copy／页lease保持。最多两arena与一scratch保高水位余量，原清退点才清，不新增池、模式、计数hook或缩容／drop策略。

## runtime_memory：仅删除Node第二次外层去重

4. `internal/app/scalar_runtime.go`保Scalar强类型身份外map；Node各根仍一次交既有Node visitor内部去重，输出直接进入同一带溢出检查的sum。两域强类型身份不相交；不删任何根／实际cap／共享去重／错误检查，不改变最终预算结论，不留计量cache／常驻ledger，不浅拷贝WarmClone或改随机／时钟。
5. runtime_memory按[Scalar定案](../tmp/r110-memory-copy-20261104/lanes/scalar-proposal-r0.md)只写`scalar_runtime.go`及既有`frame_publication_r86as_test.go`；根目录／A visitor／rootCount／workspace与外seen预分配均不改。本C只维护两docs，不写该lane产品。

## 写集与定向CPU

| owner | 已审写集／CPU范围 |
|---|---|
| B两产品＋一测试 | `internal/render/pre2_geometry.go`、`pre2_material.go`、新`pre2_growth_r110_test.go`；仅`TestR110PRE2GrowthCapacity`＋旧`TestR107PRE2FrameStorageReuse`、`TestR104RendererCaptureWorkspaceReuse`三完整父 |
| runtime_memory两Go | `internal/app/scalar_runtime.go`、`frame_publication_r86as_test.go`；完整父`TestR86asFrameResultDirectoryAndRoots`仅新增`r110_domain_sum_reference_and_overflow`子项，另保旧父`TestR86asObservationAndMeasureAtomicity` |
| 计划C | 本计划与`docs/CONSTRUCTION-PLAN.md`顶部／索引两docs；无A／FW／公共API／IFC／D-01写集，R107／R109历史与产品边界保持 |

全批B三Go＋runtime_memory两Go＋计划两docs＝七件；CPU仅render三父＋app两父共两包五完整父，均整父运行。Scalar新子项以既有`r86asExpectedOwned`旧式跨两域并集作独立参考，核重复根／共享body／actualcap／错误及溢出、失败原值不变；不从got／doc.scalarBytes反推，不作真实巨量分配。

B独立字面请求V `[32,36,40,44,48,52,56,60,64]`→cap `[32,40,40,50,50,62,62,62,77]`，I `[48,54,60,66,72,78,84,90,96]`→cap `[48,60,60,75,75,93,93,93,116]`；0／复用／大跳／int溢出与实际cap峰值不足一次拒绝均核，不从got回填。真实递增Live沿现合法资源Prepare／capture检查len／段cap／旧packet与FW副本；旧R107／R104原字面限额和失败门不放宽。

## 已测基线、candidate与正式验收

[基线计划](../tmp/r110-memory-copy-20261104/baseline-plan-r0.json)及[四动作记录](../tmp/r110-memory-copy-20261104/edit-profile-baseline-r0.json)：78be诊断overlay源已完成同机位10s与begin／stamp／end／undo、九点／Undo恢复／Save0；非正式EXE验收，不写baseline未测。根只再跑candidate各一次同入口／输入窗口及四动作，无Redo、新存盘冷开或性能大矩阵。

按实比较TotalAlloc／每pose分配／GC与pose／Token推进量，TokenHz不是FPS；自然Heap／Windows在相同阶段、不强制GC，保所有正负值与单样本编辑等待，不以cap／逻辑计费或旧6d累计heap推净省／p95／广泛无退化。限额和实际retained余量均如实列出。

根集中两包五完整CPU父、唯一既有`TestR101FXLocalLightGPU`三图及新正式源原图一完成PNG／真实receipt／Save0；旧输入／像素门保持，无新GPU台架／整仓／race。正式图只承正常呈现，D041黑面不是优化门，CPU字段不代实际像素／吞吐。

## 运行身份、环境与预算

[baseline PID327268已停并Wait](../tmp/r110-memory-copy-20261104/baseline-stop-r0.json)，base待根清；[旧正式6e／PID325984也已停并Wait](../tmp/r110-memory-copy-20261104/old-formal-stop-r0.json)，其base／EXE保留至新源成功。当前无保活正式预览，候选／正式新PID及实际源待根运行，不重用旧身份充新结果。

root `tmp/r110-memory-copy-20261104`≤256MiB，包含运行私有base及并存副本／scratch，owner≤16MiB；.52／FW7bcb／libs14ec固定。沿完整22seed／off及r76实际telemetry／GC变量清空，新versioned GoWork由根统一清理，owner仅整批授权后各自受改Go一次格式和actualenv。五Go完整源已快进，计划C仅保存两docs第一待验检查点，集中验收后另保存收口；本C不Go／产品／清理；禁config访问／hash／原PE／客户端／派生，旧六处残留／暂停WT／nul／原图／用户分析保持。
