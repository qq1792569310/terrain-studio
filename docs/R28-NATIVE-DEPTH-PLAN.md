# R28：共同场景深度附件请求计划

2026-10-28。本计划依据[规划授予](../tmp/r28-native-depth-20261028/root/planning-grant-r0.json)及[整批实施授予](../tmp/r28-native-depth-20261028/root/implementation-grant-r0.json)形成；实际实施及验证状态只见[唯一当前状态表](CONSTRUCTION-PLAN.md#当前状态)。R27实测范围及真实构建来源见[0.17.7报告](ACCEPTANCE-0.17.7.md)；先使渲染实施与War3 1.27一致，达成后再做KKWE真实编辑，完整目标尚未完成。

## 已证差异与直接链

[Game 1.27 D3D9帧端点](../../../war3dll/work44_v3_war3_readiness/notes/n3-war3-frame-endpoints-identity.md#L123)及[原函数体](../../../war3dll/work9_war3exe/game_dll/z04_decomp.txt#L7340)记载主设备创建参数`EnableAutoDepthStencil=1`、`AutoDepthStencilFormat=80`，即`D3DFMT_D16`；`0x6F0EC400`的CreateDevice与`0x6F0ECB40`的Reset都使用同一参数构造。创建失败的两次尝试只更换行为标志，该已封调用段无其他深度格式回退；Clear含ZBUFFER、深度1、不含STENCIL。这些事实限定Game 1.27 D3D9主设备，不外推KKWE D3D8、Game GL或所有离屏目标。

本轮修改前的[buildView](../internal/render/resources.go#L89)以`FormatD32Sfloat`创建共同SceneTarget，目标含深度1及per-flight附件；本合同将唯一深度请求改为`FormatD16Unorm`。固定FW已有该枚举、Vulkan映射和物理设备depth-attachment能力检查；[真实附件／render pass](../third_party/kaiju/src/rendering/scene_targets.vk.go#L189)沿目标描述创建，[实际framebuffer/image](../third_party/kaiju/src/rendering/scene_assets.vk.go#L43)及pipeline消费同一目标。ground、shade、blight、普通模型、PRE2、RIBB、水、cliff均挂当前target；[实际packet](../internal/render/frame.go#L179)的pass与PresentTarget沿该目标。完整链及逐消费者源行见[B审计](../tmp/r28-render-review-20261028/b-game-target-audit-r0.md)。

仅对齐**申请格式**，不以枚举改名冒实际资源更改；设备不支持时保既有具名能力失败，不静默回退D32。不改固定FW、shader、ZFUNC／Z-write、材质位、混合、alpha、队列、几何、bias、灯、雾、相机或backend profile。[SetView](../internal/render/renderer.go#L169)仍只在完整候选建立后发布，并按原生命周期退休旧目标和缓存；旧flight由FW实际last-use与pins保护。初始Open、尺寸／clear重建及同Doc恢复新renderer均走同一buildView，不能只修首帧。现行其他KKWE与Game分域不因本项自动合并。

[Microsoft D3DFORMAT](https://learn.microsoft.com/en-us/windows/win32/direct3d9/d3dformat)允许除`D3DFMT_D16_LOCKABLE`外的深度格式由驱动使用更多深度位，故Game请求D16不证明原机物理存储恰为16位。[Vulkan浮点转定点](https://docs.vulkan.org/spec/latest/chapters/fundamentals.html#fundamentals-fpfixedconv)允许选两个最近整数之一，round-to-nearest是should；[定点转浮点](https://docs.vulkan.org/spec/latest/chapters/fundamentals.html#fundamentals-fixedfpconv)是另一转换方向，其[深度测试](https://docs.vulkan.org/spec/latest/chapters/fragops.html#fragops-depth)没有承诺参考深度总先按附件精度量化。因此不把某个近格结果列为所有实现唯一pixel gold，也不声称Game原机逐像素配对或完整渲染一致。

## 分工与精确写集

只读审计基线为根已记录的`44c8c8f10afebed626547f6582200b11792f4512`；其后执行须按当时实际来源守卫核对，不用未来检查点替换既有0.17.7构建来源。根负责审定范围／接口、完整源审、集中验收与串行Git；A／B为GPT-6.1 Sol／max，C为GPT-6.1 Terra／max，均不派生代理。下表依[整批实施授予](../tmp/r28-native-depth-20261028/root/implementation-grant-r0.json)列出精确写集。

| owner | 跟踪路径 | 直接职责 |
|---|---|---|
| B | `internal/render/resources.go` | 共同target唯一深度格式请求改D16；原创建、失败、生命周期与所有消费者不扩改。 |
| B | `internal/render/renderer_r28_gpu_test.go` | 一个真实GPU主，按事前独立oracle核实际目标、画面、完成与呈现。 |
| C | `internal/app/types.go` | 仅同步版本`0.17.8`，无公开DTO／接口变化。 |
| B | `scripts/build.ps1`、`build/windows/version.rc` | 沿现有版本构建与Windows资源入口同步`0.17.8`。 |
| C | `docs/R28-NATIVE-DEPTH-PLAN.md`、`docs/CONSTRUCTION-PLAN.md`、`docs/RENDER-BEHAVIOR.md`、`README.md` | 本计划、唯一当前表、直接合同与入口；正式验收报告须在真实结果齐后另授。 |

合计**五个产品／测试／版本路径加四个维护路径**。A只负责独立gold、R16冻结输入审计及协助根验收，不写产品；B负责render／GPU、构建资源与定向验证工具；C负责app版本、文档与HTTP侧车。任何新增路径、接口或行为另行裁定。

## 类型、CPU与race

完整实现前各owner只做允许的格式／语法等静态核，不编译、不运行测试或产品；根源审并保存完整实现检查点后，在同一实际来源集中类型编译`./internal/render`与`./internal/app`，再执行以下**同一组五旧主、一个render包**的CPU与race，逐主及原子项pass、0 skip、包和进程退出0；race另核无`DATA RACE`：

| 精确主名 | 直接验证的原有合同 |
|---|---|
| `TestRendererViewFailureRetirementAndClose` | 目标候选失败原子性、旧目标／绑定退休、旧冻结正文和关闭后迟到回调。 |
| `TestRendererCompletionPresentationAndRevisionIdentity` | completion／Present双门的两种顺序、失败及revision身份。 |
| `TestRendererCaptureDocumentBindingAndOwnedResult` | 同Doc截图身份、读回结果所有权与相机变化边界。 |
| `TestRendererPresentationRecoveryRetainsAuthorAndDoubleGate` | resize后目标、等待真实drawable、旧回调与恢复后的作者／双门。 |
| `TestRendererPresentationPendingKeepsFrozenState` | drawable／交换链未就绪时不消耗冻结身份、不提前退休。 |

这些是旧fake资源与生命周期合同，不证明实际D16。**不新增只镜像格式常量的CPU测试**；真格式由下述GPU目标和实际创建门验证。CPU单次上限3分钟，race单次上限10分钟；记录命令、精确选择、当时源码／工作区、逐主结果、真实耗时和退出状态。未知设备能力、失败或超时均保原结果，不以无race文本冒包通过。

## 唯一GPU：真实目标与事前独立控点

新增单主`TestR28NativeDepthTargetGPU`，**一个scene、一次有效RGBA图像copy、512×512及一张PNG**。复用现有`gpuScene`、`gpuClassicAsset`、`gpuAppearance`、`startGPUScene`与R3 observer，采用[R26已修的WSI排空、Poll、client／drawable与RemakeSwapChain前置](../internal/render/renderer_r26_gpu_test.go#L87)，不靠失败capture排空，不增加探针图像copy或R26的2万对象矩阵；R3 observer原有upload字段／buffer观察不算第二张图像copy。根实际查看PNG；编译与单次GPU执行分开计时，后者上限3分钟。

[A独立oracle](../tmp/r28-render-review-20261028/a-depth-oracle-proposal-r0.md)已事前给定：81个地形点height word均10240、cliff为2，地面War3 Z=512，绿色`[20,180,30,255]`；一个1 GEOS／1 None层的蓝模型`[20,30,220,255]`使用源顶点`(-96,-96,128)`、`(96,-96,128)`、`(0,96,128)`并实例化三次，无水、派生、PRE2、RIBB或额外层。Eye Z=1024、View非零项`[0]=-1、[6]=1、[9]=-1、[14]=-1024、[15]=1`，Projection非零项`[0]=1/512、[5]=-1/512、[10]=-1/2048、[15]=1`；三个实例的`World[12]`为-256／0／256，`World[13]`为383.998046875／640／128，`World[14]`均0，对应War3 Z分别511.998046875／768／256。地面深度为0.25，三个三角的深度依次为0.2500009536743164／0.125／0.375。地面先画；不靠重排材质、关深度测试或depth write造覆盖。

| 像素坐标 | 事前冻结预期，RGBA分量容差0 | 含义 |
|---|---|---|
| `(384,240)` | 蓝`[20,30,220,255]`或绿`[20,180,30,255]` | 近格诊断，仅记录分类，两色均允许。 |
| `(256,240)` | 蓝`[20,30,220,255]` | 明显前方三角必须可见。 |
| `(128,240)` | 绿`[20,180,30,255]` | 明显后方三角被先画地面遮挡。 |

三个实例经真实Classic source／asset／object、Prepare与draw进入20B队列，期望collected／accepted／truncated为3／3／0，24B为空。目标硬门从**实际packet的Pass.Target**复用FW现有`TargetDescription`核同一目标尺寸、per-flight及D16描述，并绑定物理设备能力、实际附件创建／render pass、同目标PresentTarget、真实submit／fence、合法flight、完成／Present和同身份唯一读回。目录描述与成功提交通过已审FW创建链相连，不冒驱动物理存储格式或位数回读；仅目录字段或CPU fake通过不够。能力不足或Present失败按真实失败记录。近格结果不能从首次got反推舍入规则或修改允许集，也不增加D32对照产品路径。

唯一RGBA读回正文为`512×512×4=1,048,576 B`，只是逻辑正文，不代表Go heap、驱动分配或峰值。此门证明当前Vulkan现场格式请求与两个明确遮挡控点，不是原D3D9物理精度、原机像素gold或完整模型／水目标的证明。

## 产品HTTP、同Doc恢复与冻结输入

验收输入直接只读复用[R16冻结主fixture](../bin/0.17.0/acceptance/r16-http-input-session-r1/fixture.json)及同目录原图，由A独立核路径、大小／mtime、冻结全文和原图身份；产品直接Open该原图。前后核旧图／fixture的元信息和完整字节，不复制同一输入、不改原归档、不重写MPQ、不生成新地图或换客户端源。输入路径及R26现有fixture守卫保持，实际本轮EXE、PNG和验证构建使用`bin/0.17.8/`新槽。

C拟在`tmp/r28-native-depth-20261028/c/http-r0/`最小适配[R26已修构造及身份守卫](../tmp/r26-native-render-20261027/c/http-r1/run.py)、R16公开命令与强帧工具、既有启动和Strict Stop；旧件保留，不重造HTTP框架。来源、版本、EXE路径／大小／mtime、进程PID／创建FILETIME／session及loopback服务身份须一致。实际产品经公开接口执行：

根集中构建实际`0.17.8`产品并记录构建命令、实际提交／dirty、选源前后路径／大小／mtime、EXE身份与CLI／PE版本，以及项目telemetry实际值；以下HTTP必须使用该构建产物，后续维护提交不替换真实构建来源。不预填未来构建通过或提交号。

1. 唯一只读Open冻结图并使用R16相机；以完整分页核八条作者、R005真实profile Ready及其Handle／播放源身份，并在同身份状态核`SampledInstances>0`、`Queue20Accepted>0`，及原图的PRE2／RIBB、水和cliff实际可见消费者。由`/v1/state`保存相机动作前token，再等待`Render.LastPresented`中同Doc／revision／Scene／camera／environment／simulation及更新token的真实Receipt：submission、device epoch、flight、完成和Present均有效。该Receipt由[双门](../internal/render/types.go#L451)发布，不必为第一帧额外copy或PNG；统计若来自后续采样，应明确分域。
2. 取同Doc与实际revision，向`POST /v1/commands`提交`Action="recover"`、唯一`ID`、`DocID`及`ExpectedRevision`，经`GET /v1/jobs/{ID}`等实际completed；不得带Path或GameDir。公开入口无需先伪造故障：其[真实worker](../internal/app/controller.go#L358)执行[PrepareRecovery](../internal/app/controller.go#L561)并核资源来源，[安装](../internal/app/controller.go#L1099)创建新renderer并SetView／Open。保同Doc／revision、Scene较恢复前加1，核job内Receipt同新身份且完成／呈现，不把completed单独冒新帧，也不把跨Scene token当同一计数器。原作者和既有水／模型时钟、恢复尾及旧flight沿现有合同，结果仍须真实等待。
3. 恢复完成后，重核八条作者与R005 Handle／源身份，依据当前Doc／revision／Scene／camera／environment／simulation及该Scene当前token／sample请求新的capture，核新token／sample、真实submission／flight、completion与Present，再按同一receipt导出**唯一一张HTTP PNG**，核文件和服务字节与身份一致，由根实际查看。另取同身份后状态核GEOS及其他直接消费者；其采样可较新，仅作为接线证据，不冒截图同样本逐对象结果。该普通场景图不替代上述深度控点GPU图。
4. 前后核原图及冻结fixture完整正文／元信息；无论成功失败，按实际启动EXE、PID、创建时间和服务session严格Stop并记录实果。不冒正常GUI Close或device-loss。失败原件保留，不用新身份或改预期回填通过。

本批不改作者事务、地图资源或保存路径；本门只读Open／状态／恢复／新帧，故**Save0／新PID冷开0**，不以历史保存通过代替本轮新验证。也不另造视口／resize命令或GUI操作；五旧CPU主覆盖原有resize／退休合同，公开recover的真实新renderer与后继新帧覆盖本批产品重建接线。只有集中执行并通过这些门才可写限定验收，不能由源码或既有R16通过推导。

## 工具、成本与未闭范围

B拟在`tmp/r28-native-depth-20261028/b/run-related.ps1`复用[R27定向driver](../tmp/r27-native-snds-20261028/b/run-related.ps1)与`build.ps1 -LibraryOnly`的工具发现、显式`bin/0.17.8/verification/<RunName>/go-work`、真实telemetry／GOTMPDIR、来源元信息和逐主零skip守卫，仅适配两包类型及单包五旧主，并以具名GPU单主另记执行；不复用跨HEAD二进制、不合并旧大矩阵。真实场景和HTTP工具成本在实施时记录，不把估算当实测或节省结论。

历史[R1 CPU](../tmp/verification/r1-cpu-r1/go-test.stdout.log)／[race](../tmp/verification/r1-race-r1/go-test.stdout.log)的三个旧主逐主Elapsed分别为completion 0／0.01秒、capture 0／0秒、view-retirement 0／0秒，该次汇总通过；历史[R6 CPU](../tmp/verification/r6-related-cpu-r1/go-test-05-render.stdout.log)／[race](../tmp/verification/r6-related-race-r1/go-test-05-render.stdout.log)的另外两主逐主pass，pending为0.05／0.22秒、recovery为0.01／0.04秒，但两次整体汇总均失败，不能冒整包通过。上述数值为不同来源的单主日志精度，显示0不代表真实零耗时，不能相加冒作五主总用时或R28预测。

历史[R26只读Open](../tmp/r26-native-render-20261027/root/http-main-r1/result.json)作业排队到完成约2.870秒；[R16暖恢复](../tmp/r16-resume-20261026/root-coordination/http-main-session-r2/result.json)约0.684秒，均为原会话单次作业、输入和环境不同，不是本轮预测。R26类型编译进程约4.10秒、CPU约27.55秒与race约309.78秒含其2万对象前缀，不能外推R28五主；单次新GPU与R28适配实际耗时目前未知。[B估计](../tmp/r28-render-review-20261028/b-game-target-audit-r0.md)本项GPU／runner／HTTP少量适配总人工约1–2小时，仅静态估计。复用现成链的理由是保已有合法输入、身份与生命周期守卫，而不是已证明耗时降低。

本轮`tmp/r28-native-depth-20261028/`全组新增上限128 MiB；实际test.exe、构建对象／go-work、PNG与EXE放`bin/0.17.8/`对应新槽并分别记实际库存，不能将128 MiB tmp上限称为整个进程／驱动峰值。R16原图及fixture保持原槽只读。旧`tmp/r28-render-review-20261028/`只读审计的32 MiB范围独立保留。R25历史两次清理自动审批被阻及后续已保留的临时槽按旧报告保原，本轮不重试、不绕过。

水`CT+780／0x6F743B20`候选仍按[单项资料需求](NATIVE-EVIDENCE-REQUEST-R28.md)先核pass归属及实际纹理消费；普通DOO Birth→Stand、LITE／DNC及其他Z行为各保具名缺环和证据分域，均不是本深度请求的共同前置。原软件／PE新取证、其他factory、天气、音频、保存／冷开、全场景与逐帧原机配对均不在本批通过声明；局部闭合不替代完整模块和总目标。

## 2026-10-28形成后限定验收

以上保留计划形成时的合同和成本设想。实际两包compile-only、CPU／race各5主7子、唯一真实GPU和产品只读Open／同Doc恢复新帧均首轮通过，完整证据及边界见[0.17.8报告](ACCEPTANCE-0.17.8.md)；实际产品构建和集中验证来源为干净实现检查点`6d30d013dce0f4045e20cb70f54fa06810400195`，后续维护提交不替代。GPU近格本机观察为蓝，只按事前两色允许集分类；没有原D3D9物理精度或像素金样结论。原R16图直接只读复用，Save0／新PID保存副本冷开0；本轮无R28修复或新清理尝试。当前状态只见[唯一状态表](CONSTRUCTION-PLAN.md#当前状态)。
