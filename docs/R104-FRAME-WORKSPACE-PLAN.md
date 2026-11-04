# R104 帧工作区与既有计量缓存计划

2026-11-04，基线`fbe83a37447d0e3aa132354b7dbca92222117637`。A/B/C方向已根审，十一件／十父预算据根裁定锁定，本计划检查点待根最终审后才整批施工；阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。内部等价优化，无公共合同变化，不增INTERFACES／D-01轮次段落。

根[baseline构建](../tmp/r104-frame-profile-20261104/profile-build-baseline-r0.json)为fbe＋main-only诊断overlay，Go产品与正式4b无diff，不改挂正式来源。steady约10s的TotalAlloc增8,278,674,408B／29GC；[CPU cum](../tmp/r104-frame-profile-20261104/analysis-baseline-r0/steady-cpu-cum70.txt)总11.57s，publishEffectsForScope2.55s、scalar计量.57s、terrain并集链.54s互含不相加。[heap alloc_space](../tmp/r104-frame-profile-20261104/analysis-baseline-r0/steady-heap-alloc.txt)是进程累计采样，不把855MB等直接归本窗口／单叶或预测RSS净省。

## 精确十一件写集与不变边界

| owner | 产品／测试或文档路径 |
|---|---|
| A | internal/war3/cliff/layout.go；layout_test.go |
| B | internal/render/renderer.go；model_pages.go；pre2_material.go；pre2_frame.go；新frame_workspace_r104_test.go |
| C | internal/app/recovery.go；新terrain_accounting_r104_test.go |
| C文档 | docs/R104-FRAME-WORKSPACE-PLAN.md；docs/CONSTRUCTION-PLAN.md顶部 |

A仅ObjectCell三式改显式float64运算后原三处float32落点，保先减64、NativeOrigin、abs／magic65536和short位提取、两轴顺序／原有限门／错误／部分结果；不改numeric.go、数学目标、Key或存储。九组独立字面覆盖微负、127.5邻字、负边界两邻字不对称、±128、非对齐作者与Native原点、两端原点、short回绕、最大finite及少量原错误门；不从got回填，不推广全float域原机逐位声明。

B唯一renderer复用native executable输出及PRE2合页vertices／indices三份CPU切片，不每页／flight留一份。native保原wrapper／枚举层序，省whole临时ids；输出完成后所有退出路径按cull前完整len清引用。PRE2逐draw quad／算术／geomhash保原，合页按原q24去重顺序／索引重定位；FW CreateGeometry同步复制合同不改，工作区不挂到page／draw／旧packet。相同集合保原Ref复用与无新增Create，GPU页lease／退休不变。

B PRE2 scratch实际cap×sizeof(Vertex)＋cap×4入原pre2HeldBytes；增长时旧cap仍held、新数组全字节另计同时峰值，不能只算新旧差。native是普通CPU目录，实际cap×sizeof(modelExecutable)留存不塞PRE2负载池；Close清三切片，不进CP或跨Doc共享目录，不新增quota。B事前字面锁b/a十二顶点／十八索引、原R3两种枚举顺序、完整退场清引用／旧lease与failPipeline真失败；原gold不改，根归档独立expected。

C仅最终holder、rootCount==0／retiredN==0／!committed／!checkpoint的纯workspace归还保既有rootCache，信用本体仍清；完整动态parts每次照算。带根、退休、commit、CP释放及install／替换／Close沿原失效；指针＋Key身份仍核，cache不持正文。带addedRoots申请失败时清cache，避免最终总门前量测留下未接纳候选弱身份。无新ledger／模式；union／alias／exclude-before／pinned／COW／旧flight、额度与失败码不变。Scalar真实新pose根会变、同pose重送已有known缓存，本批不加count／visitor缓存或持久scratch。

## 根集中验证：十完整父／三包

| 包 | 完整父（不只匹配子例） |
|---|---|
| ./internal/war3/cliff | TestR104ObjectCellBoundaryQuantization |
| ./internal/render | TestR6TerrainSpatialLayoutGroundWaterShadeObjects；TestTerrainSavedSHDPresenceObjectDomainAndOwnership；TestR98WaterObjectPaletteColorAndWarmReplay；TestR104RendererCaptureWorkspaceReuse；TestR86bPRE2PagePacksDrawsIntoOneGeometry；TestR3RendererOrderComparatorAndWholeLayerConsumer |
| ./internal/app | TestR104TerrainWorkspaceCacheLifetime；TestR10ControllerTopologyRecoveryRejectsCatalogOrPlanBoundaryDrift；TestR25ControllerCompositeRecoveryOwnerWindowAndBudget |

C新父用现R10合法Controller核纯信用反复归还保cache且与完整visitor同Owned，动态预算仍拒；clone同Key不同头／带根失败与退出必须失效。B新父核同容量复用、FW副本／旧push上传不变、真实cap／增长峰值、Close清退；复用已有失败管线，不加产品测试hook，R96 fatal至Close规则保持。A新父含九组字面及唯一BenchmarkR104ObjectCell，无其它数学核扩测。

根另只跑既有唯一GPU父`TestR101FXLocalLightGPU`三图，不建新GPU框架或重跑大矩阵。预期与各lane源审先冻结，旧flight由CPU承；同父只计一次，不把GPU少数图冒全覆盖。

根沿冻结工具candidate-r0一次同机位10s＋brush.begin／stamp／end／undo（无Redo），保九点／Undo、Save0；baseline脚本不回写，输入／新slot不覆盖原件。报告窗口分配率／GC及pose发布数或Token推进量，TokenHz不当FPS；自然内存baseline采得较晚，仅观察，不能作严格RSS净省或强制GC对照。新正式EXE另开原图正常新帧／PNG，非性能或原机像素证明。

ObjectCell唯一微基准根以`git show fbe83a3:internal/war3/cliff/layout.go`临时test overlay作before、当前源after，同BenchmarkR104ObjectCell各一次1s／benchmem，不常驻旧实现；ns/B/alloc按实留，不预填百分比或其它两项收益。

## 执行与保护

根协调／源审／集中CPU／GPU／性能／产品／merge／清理；各owner只在整批授权后受改Go一次full22/off格式及actualgoenv，沿r76 telemetry、GOENV空／GOWORK off、GC不设和各自新versioned GoWork槽。当前仅计划两docs，产品未授；计划／完整实现及修复／验收按检查点分别保存，不预填通过。

根round`tmp/r104-frame-profile-20261104`≤128MiB，owner scratch≤16MiB，版本0.17.52／FW7bcb／libs14ec固定。正式4b／PID330100已按同EXE停供独占测量，当前327148是诊断非新正式；不补编退出码／base清理。原图Save0，旧WT／六拒绝GoWork／nul不动；不访问config／计算hash／派生／自行清理／新原PE取证，不race／整仓／性能矩阵／编辑Save冷开。
