# R89f：GPU门全集与race排查

2026-11-01。worktree `tmp/wt/r89-ground-image`，分支`codex/r89f-gate-sweep`，起点MAIN f0d7c6d（其后MAIN 3767cc5只改`docs/CONSTRUCTION-PLAN.md`，未合入）；版本文件未改，由根统一升。本文件记GPU门全集结果、每项失败的判明与改法、race结果和未完成项，尚待根在最终SHA上集中验收，不预填通过。

## 1. 结论

| 项 | 失败点（f0d7c6d） | 判明 | 引入轮次 | 改法 |
|---|---|---|---|---|
| R11 Vulkan主 | `renderer_r11_gpu_test.go:295`“Draw未使用真实CreateGeometry返回Ref” | 过时测试 | R86（9a9c7ed），本批 | 共享页run还原为登记虚Ref再比（同R89e对R10） |
| R12 Vulkan主 | `renderer_r12_gpu_test.go:183`“Draw没有实际登记几何Ref” | 过时测试 | R86，本批 | 同上 |
| R14 Vulkan主 | `renderer_r14_gpu_test.go:225`“真实冻结包水索引不等独立旗位格数 0 96 0 4” | 过时测试 | R86，本批 | 同上 |
| R15 Vulkan主 | `renderer_r15_gpu_test.go:361`“实际特殊源未进入packet draw 0 2” | 过时测试 | R86，本批 | 同上 |
| R13 Vulkan主 | `renderer_r13_gpu_test.go:385`“PRE2实际节点域与逻辑来源不同” | 过时测试 | R37（f463afc，0.17.16） | 测试运行时按资产域发布shore源 |
| R40 GPU | `texture_matrix_r40_gpu_test.go:171`“R40当前M3不等A独立完整身份” | 过时测试 | R46（d160b60，0.17.25） | 冻结hex按独立协议的v2节点标记核，实际记录按当前标记核 |
| R45 GPU | `ribb_native_integer_wire_r45_gpu_test.go:160`“R45原生报价不等事前夹具” | 过时测试 | R46（d160b60，0.17.25） | 新预期＝冻结报价＋由夹具计数推得的R46增量 |
| R64 GPU | `pre2_size_r64_gpu_test.go:88`“R64真实单次PRE2采样工作报价不同 0 296” | 过时测试 | R66（f1476ce，0.17.40） | 两处报价各加三键EmissionRate的152 |
| PersistentEdits | `renderer_gpu_test.go:217`“高度变化未进入实际图像或错误扩大dirty” | 过时测试 | R3（1d67957，0.4.0） | 镜像检查后暖恢复正scale，再比高度 |
| R1Ground | `terrain_r1_gpu_test.go:459`“实际暖World/镜像/UndoRedo图像不符 0” | 过时测试 | R3（1d67957，0.4.0） | 镜像步改为应整体剔除 |

十项都是过时测试，没有产品回归，本轮未改产品代码。R11、R12、R14、R15由本批R86引入；其余六项在0.17.51已失败。修后GPU门全集69项全部通过，race未见DATA RACE。

## 2. 全集与事前冻结预期

- 清单：`tmp/accept-0.17.52/gpu-gate-tests.py`按包扫描含`TERRAIN_V3_GPU_TEST`的54个文件（全在`internal/render`），列出其中全部Test，并沿调用闭包补入经`startGPU`／`startGPUScene`等助手间接受门控的测试，共69项。其中含读GPU夹具变量的CPU测试（R11的9项、R75 RenderConsumers）。
- 预期路径按施工表“最近验证”行与各轮根回执设置：R29—R61用`TERRAIN_V3_R??_GPU_ORACLE_PATH`（R31 r1、R37 r2、R41 r1、R44 r1，余为r0），R45用仓内`internal/war3/mdx/testdata/r45_krtx_native8_reference.json`，R62—R75用`TERRAIN_V3_R??_EXPECTED_PATH`（R70 `tmp/r70-native-dnc-color-20261030/b/gpu-expected-r0.json`、R71 r1、R73 `tmp/native-render-resume-20261031-r73-r74/b/gpu-expected-r0.json`、R75 `tmp/r75-unit-item-preview-20261031/b/gpu-expected-r2.json`），另设`R53_ALPHA_EXPECTED`、`R55_MOTION_EXPECTED`。
- R11、R14：施工表记“需根冻结GPU oracle”，但根已验收的GPU回执里有事前冻结输入，不是现造：R11取`tmp/verification/r11-material-tag-gpu-r0/summary.json`的`independentGPUInputs`（`bin/0.12.0/acceptance/r11-schedule-fixture-r0`、`r11-material-tag-pixels-r1`及三个SHA-256，exitCode 0、actualGPUExecuted true）；R14取`tmp/verification/r14-water-gpu-r1/summary.json`的`independentGPUInputs`（`bin/0.15.0/acceptance/r14-gpu-input-r3`，SHA-256 `1f19bbd3…`）。R12、R13、R15、R16、R17同样取各自根回执。因此本轮没有“缺事前冻结预期，未跑”的项。
- 与要求的路径写法不同之处：用户要求预期路径用MAIN根下的绝对路径，但测试把路径钉在本checkout：R62—R75的读表助手要求路径EqualFold等于`<checkout>/tmp/...`，R29—R61的读取助手多数同样按`..\..\tmp`求绝对路径比对；R62—R75的输出槽名由测试固定（如`bin/0.17.38/verification/r64-gpu-r0`）并以O_EXCL写入，而MAIN的bin里这些槽已有封存产物。所以脚本不在MAIN根跑，而是把MAIN根下的冻结文件逐字节镜像到被测worktree的同一相对路径（核大小、mtime、SHA-256，不改原件），变量指向镜像。R14、R15、R16的冻结oracle内嵌MAIN根绝对路径并按项目bin／tmp核域，只能以MAIN根编译运行：脚本用`go test -overlay`把被测worktree相对MAIN HEAD的`.go`差异叠到MAIN根路径上，输出写MAIN bin的新槽（名含RUN，不覆盖旧槽）；有非`.go`构建差异（如着色器）时记NEEDS-MAIN。

## 3. 全集结果

| 运行 | 代码 | 通过 | 失败 | 缺预期未跑 | 说明 |
|---|---|---|---|---|---|
| r89f-base | f0d7c6d | 59 | 10 | 0 | 失败即§1十项；R14、R15经MAIN根overlay编译运行 |
| r89f-4fd30cd | 4fd30cd（0.17.51） | — | — | — | 只跑10项失败：R11、R12通过；R13、R40、R45、R64、两R1期项失败，消息同base；R14、R15因着色器等非`.go`差异记NEEDS-MAIN |
| r89f-fix-all | f0d7c6d＋本改动 | 69 | 0 | 0 | 每项一次通过，无device lost或超时重跑；R14、R15、R16经MAIN根overlay |

- base通过的59项：R2—R5、R6—R10、R11的9项CPU夹具测试、R16、R17、R18、R26、R28—R31、R33、R34、R36—R39、R41—R44、R46、R47、R49、R51、R55、R58—R63、R65—R67、R69—R75（含R75 RenderConsumers）、R78。
- 两个DNC门：`TestR73DNCTimeGPU`、`TestR70DNCColorGPU`在base与修后都通过。R73的`R73TestReadOracle`（`internal/render/dnc_time_r73_test.go:83`）自R89b起把GPU控点改取表内`withoutTranslationRGBA`（terrain [255,0,0,255]、unit_lit [0,0,255,255]，unit_unshaded无此字段保持白），本轮按此比对。R70冻结表没有该字段：其两盏夹具灯pivot为原点、无平移与旋转轨，含平移的点变换与只取线性部分结果相同，R89b未改R70读表，GPU门按表内`rgba`比对。
- 记录：`tmp/accept-0.17.52/runs/<RUN>/`下`results.tsv`、`summary.md`、`env.txt`、`logs/`。

## 4. 二分

在临时worktree `tmp/wt/r89f-bisect`中逐提交跑同一脚本，用完按根流程删除。
- R11、R12：51e069a通过，9a9c7ed（R86）失败；其间无其它提交。R14、R15只能以MAIN根编译，旧提交与MAIN有着色器等非`.go`差异（4fd30cd即如此），未逐提交复跑；失败处与R11、R12同为按登记Ref查draw（§5.1），按源码定位到同一提交，修后两项通过。
- R13：5a55050通过；f463afc（R37）render测试包编译不过；9292f28（只修R37新测试读帧）起失败，消息同HEAD。§5.2说明f463afc引入此检查。
- R40、R45：7551bd7（R45）两项通过，d160b60（R46）两项失败，两提交相邻。
- R64：4c5dc66通过，f1476ce（R66）失败，相邻。
- 两R1期项：根最后一次实跑是`tmp/verification/foundation-gpu-r2`（d7931ba，PersistentEdits）与`r1-gpu-r1`（a5a1685，R1Ground），均exitCode 0。2aa9359通过；1d67957（R3模型材质）render测试包编译不过，提交说明记“首次统一模型着色器生成因GLSL常量初始化失败，原SPV保持……未运行Go合同、产品或实际GPU”；94d2fc7两项以另一种消息失败（“单面正常朝向的实际模型未绘出 0”“shade后未消费真实固定Stand主网格”，即模型整体没画出）；37e806f修GLSL常量后两项即以HEAD消息失败（`renderer_gpu_test.go:214`、`terrain_r1_gpu_test.go:227`），此后至HEAD不变。
- 未被及时发现的原因与R89e相同：这些轮次只跑各自新加的GPU主（如0.17.25跑冻结的20主选择，0.17.40跑R66新主），旧GPU门没有复跑。R1期两项自R1之后再没有根回执。

## 5. 各项依据与改法

### 5.1 R11、R12、R14、R15：共享页后run是页Ref

- 机制同R89e §3.1的R10：R86 `geometryPacker`对地表族小网格返回虚Ref，`CaptureSceneFrame`经`translate`把run的Geometry换成页Ref、`FirstIndex`加成员页内起点。四个GPU门的助手按登记虚Ref查run，故查不到；实际draw正确（`TestR86PackedFrameMatchesUnpacked`）。
- 改`internal/render/geometry_pack_r86_test.go`：新增测试助手`R86TestLogicalRun`，按页Ref找到页，取起点不超过`run.FirstIndex`的最后一个在册成员，还原为该成员的虚Ref与成员内起点；无打包器或run不在页上时原样返回。页封存后不留索引，助手不核成员长度，由调用方按自己登记的几何核Ref、起点与索引数。
- 接入：R11 `R11TestWatchGeometry`（`terrain_ramp_reference_test.go`）与`renderer_r11_gpu_test.go`里G15对entry15几何Ref的直接比较；R12 `R12TestWatchGeometry`（`terrain_noise_test.go`）；R14 `R14TestInspectPacket`（`terrain_water_gpu_contract_test.go`）；R15 `R15TestPacketSources`（`terrain_special_transition_test.go`）。原“run不得带虚Ref”等断言保留。

### 5.2 R13：shore源自R37起为Game节点域

- f463afc（R37）在`internal/render/pre2_frame.go`加“发射器NodeDomain须等于资产NodeDomain”的检查，并让sceneimport的shore源按Game节点域出资产；产品由`internal/app/effect_frame.go`按资产填`NodeDomain`／`VisibilityDomain`发布。R13测试运行时`PublishAt`一直发零值域，所以真实shore源在G02处被拒。
- 改`internal/render/pre2_fixture_test.go`：`R13TestRuntime`加`Domains`，只由`Add`按资产登记，`PublishAt`取用。`R13TestRuntimeFor`建的实例仍发零值域：Legacy资产与旧发布逐字节相同，且R37的负例`model_node_arithmetic_r37_test.go:582`“手填Game域放过实际Legacy snapshot”正靠它核Game资产拒收Legacy发布（先把登记放在`R13TestRuntimeFor`时此负例失败，已收窄）。

### 5.3 R40：节点协议标记从v2升到v7

- A冻结的`ExpectedFullKeyHex`／`ExpectedSourceKeyHex`是0.17.19时的当前M3，那时`classic-game-node-arithmetic-definition`与`game-model-node-arithmetic-source`标记为v2；此后d160b60（R46）v3、5451c49（R49）v4、f29588a（R51）v5、734b522 v6、f465fcb起v7。与738de6f相比，`r39MaterialProtocol`除标记外不变。R39的GPU门不受影响，因为R39只按独立协议核“历史M2”与“当前M3”，不拿冻结hex当当前值。
- 改`internal/render/geos_sort_r39_test.go`：协议抽出`r39MaterialProtocolNode(..., node int)`，原函数取v7。改`internal/render/texture_matrix_r40_test.go`：`R40TestCompileAsset`用同一独立协议的v2版核冻结完整key与逻辑source，SharedKey不含节点标记仍按原式核实际值；`R40TestCheckOraclePacket`的队列记录带当前标记，按独立协议的当前版核。不改oracle，不取被测值。

### 5.4 R45：R46改了RIBB报价

- d160b60把共同姿态并入RIBB定义并改`quoteRibbonCompile`（`internal/war3/mdx/ribbon_compile.go`）：保留字节每轨`seq*48+128`→`seq*64+160`、每节点512→640、另加`3*unsafe.Sizeof(NodePoseDefinition{})`；工作步每轨`seq+1`→`2(seq+1)`、另加每键4、每节点8。之后只加附件、PREM、事件项，本夹具都为零。
- 改`internal/render/ribb_native_integer_wire_r45_test.go`：冻结JSON不改；`R45TestCompileAsset`的新预期取冻结报价，加由夹具自身`TracksForDerivation`、`TrackKeyUpper`、`SourceNodeUpper`与SEQS块字节数／132推得的R46增量（typed同retained，峰值加两倍）。临时探针（已删）核得该式对夹具全部18个带报价的case精确成立，`NodePoseDefinition`为240字节；gpu_mode2为retained 76912→77808、峰值227544→229336、工作步8699→8717。
- 同一助手被CPU测试`TestR45GameRIBBNativeIntegerWireConsumersAndIdentity`共用。修后四个子测试中三个通过；`same_game_raw_mixed_pre2_identity`原先也停在报价，现停在`ribb_native_integer_wire_r45_test.go`“Game模型缺少同源节点姿态定义”。照8d2cee0对R42的修法补NodePose后又停在R44发布助手`ribb_texture_slot_r44_test.go:244`“节点pose重封身份不符”，属R46后CPU助手链的另一处，不在本轮GPU门范围，已撤回该补丁，交根定。

### 5.5 R64：R66把EmissionRate计入采样工作报价

- f1476ce（R66）把`QuoteVisibilityWork`（`internal/war3/mdx/pre2_visibility.go`）的公共参数槽序改为`[3,5,6,0,1,2,4]`，槽4 EmissionRate每条已编译轨加`128+8*键数`（`docs/R66-NATIVE-PRE2-RATE-RGB-PLAN.md:31`）。该计划第52行只静态改了R65助手（144→296、400→552），R64助手未改。
- R64冻结表的plain、mixed及两个IEEE变体的PRE2各有一条三键`EmissionRate 3 { DontInterp, 0:0, 500:0, 1000:2, }`（mixed里另一处`EmissionRate 0`属RIBB发射器）。改`internal/render/pre2_size_r64_test.go`：两处报价各加152，为296、552，并写明依据。

### 5.6 两R1期项：R3起负World det保原固定cull

- `docs/R3-CLASSIC-MODEL-PLAN.md:243`（08e38e0）：“模型取消R1负World det自动翻frontFace，保一次P/投影补偿后的固定原cull；负scale自然改几何绕序”。1d67957按此把PersistentEdits的镜像检查从“负det World误剔单面模型”改为`redPixels(mirror)==0`“负scale没有保原固定cull”，但后面两处仍假设镜像后的单面模型可见，且该提交未跑GPU。
- PersistentEdits：高度门在固定白环境下靠抬高地表遮挡模型证明高度消费（原注释），却拿镜像图作基线；镜像图里模型已整体剔除，抬高地表后图像不变。改`internal/render/renderer_gpu_test.go`：镜像检查后把同一对象暖恢复为正scale并截图，高度门改与这张模型可见的图比较；镜像检查、`ChangedChunks==4`与之后GeometryCreated＋4的断言不变（暖恢复不登记几何）。
- R1Ground：暖World循环的偶数步“移位＋镜像”要求着色像素≥8，与R3规则相反。改`internal/render/terrain_r1_gpu_test.go`：偶数步要求着色像素为0且与lit不同，奇数步撤销回原World须着色像素≥8且与lit逐字节相同；失败消息附着色像素数。
- 产品行为与R3计划一致，不是回归。

## 6. race

- 范围：R85c、R85d、R86c、R86d、R89c、R89d、R89e提交改动的测试文件里的全部Test，加app与render里weather、capture、view controls相关测试；清单由`tmp/r89f/race_list.py`生成。非GPU部分按包`go test -race -count=1`：app 8项（R33、R41、R71 Host、R85c三项、R85d两项）、observe 1、sceneimport 4、war3/w3r 1、war3/blight 3、editdoc 2、war3/mdx 2、render 29（R10 CPU五项、R16 Ribbon两项、R42、R83两项、R84、R85c、R86c四项、R89四项、R89c、R89d两项、R71 RenderConsumers及R3／R4／R5／Renderer两项capture测试）。变量沿用全集运行的冻结预期路径，去掉GPU开关与输出槽。
- GPU门部分（R6、R7、R10、R71 Vulkan主）用`RACE=1 bash tmp/accept-0.17.52/gpu-gates.sh`，测试二进制带`-race`编译（含ThreadSanitizer符号），四项通过。
- 结果：全部通过，没有DATA RACE；本轮无需修race。render首次运行里`TestR42GameRIBBVisibilityConsumersAndIdentity`因worktree缺CPU原件`tmp/r42-game-ribb-visibility-20261029/a/cpu-expected-r0.json`失败（与race无关），镜像该文件后单独以`-race`复跑通过。

## 7. 验证（2026-11-01，f0d7c6d加本改动）

- `go build ./internal/... ./cmd/...`、`go vet ./internal/render/`通过，改动的13个`.go`文件`gofmt -l`无输出。
- GPU门全集69项通过（§3 r89f-fix-all），race见§6。
- render整包非GPU运行（`go test ./internal/render/`，未设冻结预期变量）：与f0d7c6d同法运行相比没有新失败。余下35条失败f0d7c6d上同样存在：11条Vulkan主须显式启用GPU；18条缺冻结预期变量或CPU原件（如R62—R75 CPU消费者、R43、R44、R53、R55、R77）；R37 `derived_and_mixed_node_domain_binding`、R38 `rotation_fullkey_source_alias_and_warm_rebind`、R45 `same_game_raw_mixed_pre2_identity`三个子测试报缺节点姿态（含其三个父测试）。R39、R40、R41、R42镜像CPU原件后通过，R45由四个子测试全失败变为三个通过。
- 镜像原件后单独跑本轮改动助手的CPU消费者：R39、R40、R64 CPU主，R11—R15全部CPU测试，R13、R86系列，均通过。

## 8. 根复跑脚本

- `tmp/accept-0.17.52/gpu-gates.sh`（不入库）。在MAIN根下执行`bash tmp/accept-0.17.52/gpu-gates.sh <CHECKOUT> [RUN] [测试名正则]`；CHECKOUT不能是MAIN根本身（§2），最终SHA可按脚本头注释用R89e二分流程建临时worktree后跑，用完删除。脚本内含全部环境变量（Go工具链、`TERRAIN_V3_GPU_TEST=1`、冻结预期与夹具路径、SHA与ticks，旁注取自哪份根回执），每项单独进程运行，失败日志含device lost或超时时同项单独重跑一次；`RACE=1`时测试二进制带`-race`编译。结果写`tmp/accept-0.17.52/runs/<RUN>/`。
- 辅助：`gpu-gate-tests.py`列清单，`mirror-frozen.py`镜像冻结文件并核大小、mtime、SHA-256。
- 本轮在MAIN的bin新建的输出槽（被忽略目录，未覆盖旧槽）：`bin/0.15.0/verification/gpu-gates-r89f-{base,fix1,fix2,fix-all}-r14`、`bin/0.16.0/verification/gpu-gates-r89f-{base,fix1,fix2,fix-all}-r15`、`bin/0.17.0/verification/gpu-gates-r89f-{base,fix-all}-r16`。

## 9. 未完成与交根事项

- 最终SHA上的GPU门全集由根复跑；本轮结果基于f0d7c6d加本改动。最终SHA与MAIN HEAD若有非`.go`构建差异，R14—R16记NEEDS-MAIN，须在MAIN根检出最终SHA后再跑。
- `TestR45GameRIBBNativeIntegerWireConsumersAndIdentity/same_game_raw_mixed_pre2_identity`及R37、R38各一个CPU子测试报缺节点姿态，f0d7c6d上同样失败，属R46后CPU助手链，本轮未改（§5.4）。
- render整包CPU未在设全冻结预期变量的条件下跑全；未跑产品EXE。
