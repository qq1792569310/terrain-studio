# 0.17.8／R28共同深度附件限定验收

2026-10-28，R28共同场景深度附件请求的限定验收通过：两包类型编译、五个直接旧主的CPU／race、唯一真实GPU场景，以及实际产品只读Open与同Doc恢复后的新帧均在首次集中运行通过。结果只覆盖下述请求、生命周期和现场证据；完整War3 1.27渲染一致及后续KKWE真实编辑仍未完成。当前状态见[施工计划](CONSTRUCTION-PLAN.md#当前状态)，合同与事前证据见[R28计划](R28-NATIVE-DEPTH-PLAN.md)。

## 差异与实际构建来源

[Game 1.27 D3D9已封设备创建／Reset链](../../../war3dll/work44_v3_war3_readiness/notes/n3-war3-frame-endpoints-identity.md#L123)使用`D3DFMT_D16`请求；V3本轮把[实际共同SceneTarget](../internal/render/resources.go#L89)深度附件请求从`FormatD32Sfloat`改为`FormatD16Unorm`，保留深度清除值1、per-flight、已有能力失败与旧资源退休链，未加格式回退或修改固定FW。ground、shade、blight、普通模型、PRE2、RIBB、水和cliff继续消费同一目标；没有因此改变ZFUNC、Z-write、材质、队列、bias、相机、灯雾或既有backend profile，普通模型编译仍为[`mdx.ClassicKKWEEditorD3D8`](../internal/sceneimport/classic_resources.go#L120)。完整来源与消费者边界见[B审计](../tmp/r28-render-review-20261028/b-game-target-audit-r0.md)。

计划与完整实现[检查点](../tmp/r28-native-depth-20261028/root/implementation-saved-r0.json)为`6d30d013dce0f4045e20cb70f54fa06810400195`。实际[产品构建](../tmp/r28-native-depth-20261028/root/product-build-r28-product-r0/build-result.json)、类型及各测试均使用该干净提交；[产品运行及Strict Stop后的源复核](../tmp/r28-native-depth-20261028/root/final-product-source-r0/summary.json)记录当时HEAD一致、工作区干净，2111项生产选源路径／大小／mtime保持，FW `7f68f14cca44633ca5b85c2193262bd2bedddab8`与libs `14ec049b64064ce7a2abd4679acbd2b5b00ba3ae`固定且干净。实际[EXE](../bin/0.17.8/6d30d013dce0f4045e20cb70f54fa06810400195/r28-product-r0/terrain-studio-kaiju-v3-0.17.8.exe)为20939264B、UTC ticks `639287259472462748`，CLI／PE版本均0.17.8、AMD64。后续验收维护提交不替代真实构建来源；R27真实构建的`a93eef9`加当时两项测试dirty仍按[0.17.7报告](ACCEPTANCE-0.17.7.md)保留。

Game申请D16不证明原驱动内部物理深度恰为16位：[Microsoft D3DFORMAT](https://learn.microsoft.com/en-us/windows/win32/direct3d9/d3dformat)允许除`D3DFMT_D16_LOCKABLE`外的深度格式消费更多深度位。[Vulkan浮点转定点规则](https://docs.vulkan.org/spec/latest/chapters/fundamentals.html#fundamentals-fpfixedconv)允许两个最近整数之一、nearest是should；其[深度测试](https://docs.vulkan.org/spec/latest/chapters/fragops.html#fragops-depth)未承诺参考深度总先按附件精度量化。本轮结果不冒Game原机物理精度、唯一近格像素gold或逐帧配对。

## 类型、CPU与race

[类型r0](../tmp/r28-native-depth-20261028/b/runs/r28-types-r0/summary.json)仅编译`internal/render`与`internal/app`两包、exit0，没有执行测试函数。首次[CPU r0](../tmp/r28-native-depth-20261028/b/runs/r28-cpu-r0/summary.json)和[首次race r0](../tmp/r28-native-depth-20261028/b/runs/r28-race-r0/summary.json)各执行render包的5主7子、全部通过、零skip、包及进程exit0；race无`DATA RACE`。五主覆盖候选失败与旧资源退休、completion／Present双门、截图所有权、恢复及drawable等待；它们使用fake资源，不能单凭其通过证明真实D16。精确主名及范围见[计划](R28-NATIVE-DEPTH-PLAN.md#类型cpu与race)。

各次集中命令及前后实际telemetry记录见[类型](../tmp/r28-native-depth-20261028/root/compile-r28-types-r0.json)、[CPU](../tmp/r28-native-depth-20261028/root/cpu-r28-cpu-r0.json)、[race](../tmp/r28-native-depth-20261028/root/race-r28-race-r0.json)和[GPU](../tmp/r28-native-depth-20261028/root/gpu-r28-gpu-r0.json)：使用项目明确的`TEST_TELEMETRY_DIR`，`go env`实际`GOTELEMETRY=off`，每次`GOTMPDIR`与新`bin/0.17.8/verification/`槽匹配。本轮各直接门首轮通过，没有待处理的产品／工具失败或R28修复。

## 唯一真实GPU及事前预期

[GPU r0](../tmp/r28-native-depth-20261028/b/runs/r28-gpu-r0/summary.json)实际执行`TestR28NativeDepthTargetGPU`，1主0子、零skip、exit0；单独test.exe编译约2.44秒，GPU测试进程执行约2.85秒，包含场景初始化、执行与收口，不是纯硬件GPU耗时或跨设备性能结论。[A事前oracle](../tmp/r28-native-depth-20261028/a/gpu-expected-r0.json)和[独立提案](../tmp/r28-render-review-20261028/a-depth-oracle-proposal-r0.md)在执行前冻结了输入、像素允许集与容差；未按got回填。[A最终证据复核](../tmp/r28-native-depth-20261028/a/final-evidence-review-r0.json)对GPU及原输入保护的24项检查均为true、无问题；A没有自行运行产品或查看图像。

[真实receipt](../bin/0.17.8/verification/r28-gpu-r0/native-depth-receipt.json)记录一个512×512 scene和一次有效RGBA图像copy，packet的Target与PresentTarget相同；目录描述为D16枚举124、per-flight、ClearDepth=1，现场depth-attachment能力支持。已审FW创建／pass链与真实submit、fence完成、Present及同目标读回共同支撑这一请求事实；不冒物理存储位数回读。实际7个run为4个地面及3个模型，20B collected／accepted／truncated为3／3／0，24B为空；GPU receipt的Scene901／token1／sample1、submission1、device epoch1、flight 0／3均有完成与呈现。R3原有upload／buffer观察不是第二次RGBA图像copy。

| 控点 | 事前允许RGBA，容差0 | 本次实际 |
|---|---|---|
| 近格 `(384,240)` | 蓝`[20,30,220,255]`或绿`[20,180,30,255]`，仅现场分类 | 蓝`[20,30,220,255]` |
| 前方 `(256,240)` | 蓝`[20,30,220,255]` | 蓝，严格通过 |
| 后方 `(128,240)` | 绿`[20,180,30,255]` | 绿，严格通过 |

[512×512 PNG](../bin/0.17.8/verification/r28-gpu-r0/native-depth.png)为2438B，[根实际查看](../tmp/r28-native-depth-20261028/root/gpu-visual-review-r0.json)确认绿色地面、前方及近格蓝三角可见，后方三角被地面遮挡。近格蓝只记录本机Vulkan分类，不是原D3D9物理恰16位或原机像素金样。

## 冻结原图与真实产品恢复

产品直接只读使用[R16原fixture](../bin/0.17.0/acceptance/r16-http-input-session-r1/fixture.json)及原图，无新地图、复制或重写。执行前[A独立输入审计](../tmp/r28-native-depth-20261028/a/r16-input-audit-r0.json)的14项检查均通过，冻结原图136207B、fixture 2613671B、八条普通作者、相机和九个profile摘要；C侧车前后核原fixture／审计全文及元信息，并把原图完整正文与事前冻结的Base64逐字节比较。根的[产品后独立保护复核](../tmp/r28-native-depth-20261028/root/input-protection-after-r0.json)再次核原图全字节及两文件元信息，确认没有复制或改写。A的[执行前源审](../tmp/r28-native-depth-20261028/a/pre-execution-review-r0.json)无阻塞，但它不代替实际HTTP执行。

[实际HTTP结果](../tmp/r28-native-depth-20261028/root/http-main-r0/result.json)的同Doc为`eee79617225445facd85d510948c1698`、revision1，完整分页核八条作者；R005真实Ready，其作者Handle、播放Asset／SourceKey与冻结来源对应。相机后的首次新呈现为Scene1／token6／Sample8。公开`recover`作业的真实完成／呈现receipt为Scene2／token2／Sample26；恢复后状态另见Scene2／token3／Sample27的新呈现。此处token只在同一Scene内比较，不要求跨Scene单调。

随后capture的真实receipt为Scene2／token7／Sample31、submission29、device epoch1、flight 0／3，Doc／revision及camera2／environment1／simulation1匹配，completion与Present均实际完成。[恢复PNG](../bin/0.17.8/acceptance/r28-http-main-r0/recovered.png)为1280×780／566067B，文件与服务重复读取的冻结正文一致，[根实际查看](../tmp/r28-native-depth-20261028/root/http-visual-review-r0.json)看到地表、崖坡水坑、模型及彩色效果。截图后状态的`LastPresented`为Scene2／token9／Sample33，而`ReadySampleSerial=34`；该较新状态报告16个模型采样、20B accepted 2、PRE2 draw 5、RIBB非空条带19、水队列accepted 16、cliff primitive run 2。这些是同身份后续采样的接线证据，**不是截图Sample31的逐primitive回执**；普通产品图也不替代独立深度控点或原机配对。HTTP公开状态并未直接回读产品附件格式，产品请求的依据是同一实际构建来源的创建链，真实D16目标描述与可辨读回由上述独立GPU门承担。

本次PID `183316`、创建FILETIME `134376028563385245`经[严格Stop](../tmp/r28-native-depth-20261028/c/http-r0/stop/r28-main-r0/summary.json)核实进程及服务身份后`controlled_stop`，最终复核进程已不存在；不冒正常GUI Close、宿主析构或device-loss。本批没有作者编辑和保存路径修改，实际Save0、新PID对保存副本冷开0，不把历史保存／重开通过冒成本轮实证。

## 预算与未覆盖范围

[临时库存](../tmp/r28-native-depth-20261028/root/temporary-build-and-budget-r0.json)在写库存回执前实测本轮tmp 6133039B／393文件，低于128 MiB；5个独立version verification槽及3个test.exe共99007559B保留并另计，不是Go heap、驱动或磁盘峰值。本轮未尝试删除，也没有新清理审批；R25历史两次临时清理自动审批仅给出`blocked by policy`，依旧保留原件，不重试或绕过。

此批只完成深度**请求格式**和上述受限验证；没有Game原机配对像素、全套场景验证、保存／新PID冷开、KKWE真实编辑，也没有宣布整体原生一致。[Game普通水候选资料需求](NATIVE-EVIDENCE-REQUEST-R28.md)仍须先确认`CT+780／0x6F743B20`的pass归属及必要纹理消费链；Birth、LITE／DNC、其他Z及雾等继续按各自具名证据推进，不把局部缺证设为共同前置。本报告随独立验收检查点保存，不预填其提交号。
