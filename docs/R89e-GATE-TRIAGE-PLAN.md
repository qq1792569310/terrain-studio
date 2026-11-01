# R89e：渲染相关测试门失败定性与修复

2026-11-01。起点MAIN 4bc8758（含R85d、R86d、R89d），worktree `tmp/wt/r89-ground-image`，分支`codex/r89e-gate-triage`；版本文件未改，由根统一升。本文件记每项判明结果、依据与改法，以及验证范围与未完成项，尚待根集中验收，不预填通过。

## 1. 结论

| 项 | 失败点（HEAD） | 判明 | 引入轮次 | 改法 |
|---|---|---|---|---|
| R10 GPU | “实际draw没有完整真实登记Ref” | 过时测试 | R86（9a9c7ed），本批 | 登记观察按共享页Ref＋页内起点对回虚Ref |
| R6 GPU | “alpha0首组mode0且写Z” | 过时测试 | R17 A-1（e7ad497，0.17.1），早于本批 | 该控点按R17已验tag分档另立预期 |
| R7 GPU | “崖坡恢复终点7B不同 40” | 过时测试 | R11坡道批（fc9a1a4，0.12.0），早于本批 | 恢复输入终点按同一tail独立重放 |
| R41 app | `pre2_visibility_r41_test.go:345`“纯PRE2被制造GEOS ScalarState” | 过时测试 | R46（d160b60，0.17.25），早于本批 | 整目录为空改为逐项核无GEOS标量 |
| R33 app | `shore_stand_r33_test.go:438`“渲染失败重送重抽或重建” | 过时测试 | R46（d160b60，0.17.25），早于本批 | NodePose单独核“仅SampleSerial随重封改变” |

五项都不是产品回归，本轮未改产品代码。只有R10由本批（R86）引入；其余四项在0.17.51已失败。

## 2. 定性与二分

- 0.17.51（4fd30cd）复跑：GPU门R10通过，R6、R7失败，失败消息与HEAD相同。app两项用`go test -overlay`只替换`internal/sceneimport/resources.go`中R85d那一处（`i.terrainFog()`出错时记Unsupported MapFog、雾取零值，不return）后开图通过，R41在345、R33在438失败，与HEAD相同。
- 二分在临时worktree `tmp/wt/r89e-bisect`中逐提交复跑，用完已按根流程删除。
  - R10：cef466a（R87）通过，9a9c7ed（R86）失败；两者之间只有文档提交51e069a。
  - R6：105c6fa（R16，0.17.0）通过，e7ad497（R17 A-1）失败；其间f50b238、78616c9、916fbfb只改文档。
  - R7：018ff19通过，5478cf4失败（R6在5478cf4仍通过）。其间0ab5be5、fc9a1a4、efd0830、ae43c95、8fa8a66编译不过（`editdoc/terrain_material.go:40:173: undefined: cliff.ColdBudgetBytes`），无法逐个复跑。按源码定位到fc9a1a4，见§3.3。
  - R41、R33：7551bd7（R45）两项都通过，d160b60（R46）两项都失败。两提交早于引入雾阻断的d4200eb，不需overlay。
- 未被及时发现的原因：0.17.25只跑冻结的20主选择（`tmp/r46-node-hint-20261030/b/selection-r0.json`），不含R41、R33；当天随后d4200eb使夹具TerrainZFog Style为空即挡在开图，至R85d才暴露。0.17.1只跑新GPU主`TestR17GroundTagActualVulkanAlphaDepth`，报告写明“不运行旧R1或R16 GPU矩阵”；0.12.0的唯一GPU主为R11材质tag门，不含R6、R7的GPU门。

## 3. 各项依据与改法

### 3.1 R10：共享页后draw的Geometry是页Ref

- R86 `geometryPacker`（`internal/render/geometry_pack.go`）对地表族小网格的`CreateGeometry`返回虚Ref（Epoch＝`packedEpoch`）。`CaptureSceneFrame`在Retain前用`translate`把run的Geometry换成页几何`v3/packed/N`，`FirstIndex`加成员页内起点。R10测试的`r10GeometryOwner`包住`r.resources`（即packer），按虚Ref登记，却以`run.Geometry`（页Ref）查表，所以查不到。实际draw内容正确（`TestR86PackedFrameMatchesUnpacked`按页内起点读到同一正文）。
- 改`internal/render/terrain_topology_test.go`：登记虚Ref时同时记下所在页指针与页内起点；比对时按（页Ref，FirstIndex）找回虚Ref，并要求实际run不再带虚Ref。成员退休后packer会删掉成员表项，而R10晚交的旧包仍要比对，所以页与起点在登记时就记下，页Ref在封页后才定，比对时再读。

### 3.2 R6：R17 A-1已改首组档位

- R17 A-1（e7ad497，0.17.1已验，`docs/R17-A1-PLAN.md` §依据与边界、`docs/RENDER-BEHAVIOR.md:349`）把“地表首组一律Opaque”改为按已发布tag选档：`record.order[4]`＝`layer.PackedMaterialByte`为0取BlendOpaque，否则取BlendAlpha（mode2，alphaRef 4）。该批只修了CPU测试中的相反旧断言，R6 GPU门未跑也未改。
- R6 `firstNonzero`夹具每点`[4]=1`，`cliff.GroundPublication`中`PackedMaterialByte`＝runtime地面索引（`internal/war3/cliff/ground_publication.go:143`），首实际组tag＝1，按R17取mode2。alpha0纹素`{100,40,20,0}`被alpha test丢弃，不写颜色也不写Z；遮挡模型后绘且更远（z＝-16），因此控点可见遮挡模型。
- 改`internal/render/renderer_r6_gpu_test.go`：该控点改名“非零tag首组mode2丢alpha0不写Z”，预期取`r6GPUOccluder`的绿纹素`{0,255,0,255}`（来自输入，不取读回），容差1不变，夹具与其它控点不动。tag0首组取Opaque并写Z的一面已由R17自己的GPU主`TestR17GroundTagActualVulkanAlphaDepth`覆盖。这是已封KKWE排序规则的直接推论，不新增V3政策。

### 3.3 R7：R11起Open不再写穿输入7B

- 018ff19及以前，`newTerrain`直接保存调用方`TerrainSource`，`Points`与输入共用底层数组；`Apply`在`renderer.go`中写`s.terrain.source.Points[index]`时会写穿到测试的`in`和`h.initial`。R7 `r7GPUHotAndOldPackets`四次Apply后从`h.initial.Terrain.Points`复制恢复输入，碰巧得到rev5终点。
- fc9a1a4（R11坡道批）起`newTerrain`先复制`s.Points`和`s.GroundTiles`（注释“同步Open只借输入；后续Apply写自己的7B镜像，不穿透C正文或旧恢复输入”），`h.initial`停在rev1。`restoreCliffState`从CP重放delta、undo、redo、post四笔后与输入逐点比对，在首个改动点40（4×9＋4）报冲突。输入声明Revision 5却给rev1的7B，产品拒绝是对的。
- 改`internal/render/renderer_r7_gpu_test.go`：恢复输入的`Terrain.Points`改为在初始7B上按同一tail各笔After依序重放，不再借产品写穿；恢复后与`newer`的BlightSampleHash、TerrainDerivedHash、RGBA逐字节相等断言不变。

### 3.4 R41：纯PRE2按R46进入普通目录

- R46把`scalarObjectFor`（`internal/app/scalar_runtime.go:67`）的准入改为有Game scalar定义或有Game节点定义；`docs/R46-GAME-NODE-HINT-PLAN.md:19`写明普通无Ribbon（纯GEOS、纯PRE2、两者混合）“扩现`effectDocument.scalarObjects`；准入为有scalar或合格节点……无scalar不调用PrepareScalar”。纯PRE2对象因此有一项只带节点姿态的条目（fullKey为零，state、result为nil）。R41（34c3764，10-29）的“整个目录为空”断言写于R46之前。
- 改`internal/app/pre2_visibility_r41_test.go`：无GEOS定义时逐项核`fullKey`为零且`state`、`result`为nil，失败消息不变。原断言Fatal即中止该子测试，现五个id都跑完。

### 3.5 R33：重送须按新sample头重封NodePose

- R46给`render.DerivedModelFrame`加了`NodePose`。renderer `nodePoseInput`（`internal/render/model_sample.go:55`）要求`SampleSerial`等于本次sample头，所以重送时app经`NodePoseResult.Reframe`只换`RibbonFrameStamp`、保原姿态正文（`docs/R46-GAME-NODE-HINT-PLAN.md:116`“旧模型重封新事件头时保LastPoseStamp／body”）。
- HEAD上的临时探针（未提交）：重送err为nil，sample头1→2，CRT peek不变，36个派生模型除NodePose外逐字段相同；NodePose的Info只有SampleSerial 1→2，PosePublishSerial、LastPoseStamp、BodyKey不变。R33（8ccd972，10-28）对`retry.DerivedModels`做的`reflect.DeepEqual`会跟进指针，必然碰到这次合法重封。
- 改`internal/app/shore_stand_r33_test.go`：保留sample头递增、CRT不变的检查，另加模型数相同；逐模型核NodePose有无一致、重送SampleSerial等于新sample头、其余Info（含BodyKey）不变，去掉NodePose后整帧`reflect.DeepEqual`。

## 4. 验证（2026-11-01，HEAD 4bc8758加本改动）

- `go build ./internal/... ./cmd/...`、`go vet ./internal/app/ ./internal/render/`通过，改动文件`gofmt -l`无输出。
- GPU门（`TERRAIN_V3_GPU_TEST=1`），同一次运行：`TestR10TerrainTopologyActualVulkanAuthorRecoveryAndLifetime`、`TestR6CliffActualVulkanCompositeAndLifetime`、`TestR7BlightActualVulkanCompositeAndLifetime`三项通过。R7恢复点之后原先未执行的resize与无scene检查也已跑过并通过。
- app：`TestR41HostGamePRE2VisibilityLifecycle`（2子）、`TestR33GameShoreStandSelectionAndRecovery`（6子）通过。R41读冻结的`tmp/r41-game-pre2-visibility-20261029/a/cpu-expected-r0.json`，worktree内为从MAIN tmp按原大小与mtime复制的副本，不入提交。
- render CPU：R10五项CPU主与R86、R86b、R86c共12项通过（R10 Vulkan主未设GPU开关时按设计Fatal，已在上面的GPU运行中通过）。
- 未跑：整包与race、其余GPU门（R11、R14需根冻结GPU oracle）、HTTP与产品实例。定性与二分日志在worktree忽略的`tmp/r89e/`。

## 5. 未完成项

- 根集中验收未做。
- 不在本轮：editdoc四项旧失败与observe R15（留KKWE编辑阶段），mdx与render的报价、布局断言。
