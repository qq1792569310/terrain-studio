# 0.5.0 / R4限定模块验收记录

**2026-10-23：R4模型正文复用限定模块已通过，包含分源CPU/race、受控实际Vulkan、完整冷热组件、真实Western暖编辑新帧/恢复和保护验收。完整V3仍未完成；GUI动作内毫秒定位输入沿0.4未验项保留，API不能替代。**首轮失败和窄复验按来源保留，不冒最终来源全套重跑。提交及封存身份由文末完整目录的清单绑定，维护时不编造未知manifest SHA；[0.4封存报告](ACCEPTANCE-0.4.0.md)不追改。

## 来源、完整模块和产品身份

| 项目 | 已核身份与范围 |
| --- | --- |
| 正式计划 | `b5a0de271ce00d5456fbf840b6fbdc0c4dcf2af2`；[完整规格](R4-MODEL-SNAPSHOT-PLAN.md) |
| 开发检查点 | 根给出的提交短引用2b73b0d、5170ffa、cac9643，最终开发集合`cac96436ee8461892709e56f8608b753fdc08beb`；短引用不冒完整SHA |
| 首轮集中来源 | `a58752e934e4ba3b3fb484dbf6932033938f4977`；GPU owner点正文独占夹具在此来源前完成 |
| 夹具修复后产品 | 根提交短引用6d9153e/e6b6ce7，最终完整来源`e6b6ce753082cab4c2053fde657d66a3636fcb39`；这轮只改测试，生产与benchmark正文保持 |
| 构建 | [r4-production-r0](../tmp/build/r4-production-r0/build-result.json)：ready=true、exitCode0、source.preserved=true；CLI/PE 0.5.0、固定版本0.5.0.0 |
| 产物 | [terrain-studio-kaiju-v3-0.5.0.exe](../bin/0.5.0/e6b6ce753082cab4c2053fde657d66a3636fcb39/r4-production-r0/terrain-studio-kaiju-v3-0.5.0.exe)，15,900,672B；实际文件SHA256 `a9f90bebcd6141da42d80a4c143ffba888550ee83310ae9723044f036e7734fc` |
| 框架/库 | Kaiju `7f68f14cca44633ca5b85c2193262bd2bedddab8`；libs `14ec049b64064ce7a2abd4679acbd2b5b00ba3ae`，各回执记录来源保持；本批不改FW |

本批A六路径新增有效采样proof，B八render＋三构建入口实现自有成功不可变实例正文复用、每次新header/原序队列/CRT及v2摘要，C仅Version常量，共18产品/合同/构建路径。无clock/资源/作者/保存、宿主或观察协议逻辑变更；不提前cull、不跳不可见clock、不改bounds/shader/order/flight、不新增用户cache开关或空代。A[源码READY](../tmp/r4-20261023/a-research/source-ready-r0.json)、B[源码READY](../tmp/r4-20261023/b-research/source-ready-r0.json)、C[Version/文档READY](../tmp/r4-20261023/c-integration/version-ready-r0.json)仍保交付当时语态，不能把其“未运行”当当前全部门状态。

## 源审、失败和集中复验

根核A的旧Sample参考；[C只读源审](../tmp/r4-20261023/c-review/review-r0.md)核固定旧Prepare及独立摘要、计时边界、实际flight/旧packet/恢复及选择器。发现两owner在Open前共享Terrain.Points：Open后仅更换harness元数据不拆实际可写正文，首侧Apply会污染另一侧Before；[B首夹具修复](../tmp/r4-20261023/b-research/gpu-fixture-repair-ready-r0.json)在Open前分别拥有复制正文，不放松生产before校验或像素/身份断言。

| 来源及门 | 实际结果 |
| --- | --- |
| 首来源CPU r0 / race r0 | 各37个已选主合同，35主通过/2主失败/0跳过，86子通过/2子失败；两个包均因上述失败未通过，race warning=0，source保持。失败原件均保留 |
| 首来源实际GPU r0 | 唯一主门已实际执行，1失败/0跳过；设备、两侧flight和前段pair已运行，最终非法W3E byte4 bit7输入被原生产门拒绝，整门不通过 |
| 最终来源CPU r1 / race r1 | 只复验3主8子，全部通过、0失败/跳过、来源保持；不是最终来源完整37主重跑 |
| 最终来源实际GPU r1 | `TestR4RendererActualVulkanSnapshotsAndFrozenPages`唯一主门通过、0跳过、source保持；[完整回执](../tmp/verification/r4-gpu-r1/summary.json)SHA256 `ccd482de4334ad1b17d3f5a791b47f95173b6610a2d44c1c9f81036c7adb6a2f` |

首CPU两项为`TestR4ClassicKeyWorldCameraAndFloatBits/anchored`与`TestR4RendererSnapshotReferenceBodiesAndQueues/camera`。A原anchor-only且无HANIM输入实际不消费该相机变化，修错误“不等价”期望；B原垂直视线平行固定上轴而退化，改为真实斜视。B还将非法B4 bit7控例分成合法low14高度更新和**测试注入Object LUT**，后者只在_test helper内改变LUT、不冒作者有B4编辑能力。见[B完整夹具修复回执](../tmp/r4-20261023/b-research/fixture-domain-repair-ready-r0.json)。生产前值/资格、独立参考Prepare、benchmark调用及容差均未因这轮失败修改。

最终窄复验精确三主：

- `TestR4ClassicKeyWorldCameraAndFloatBits`
- `TestR4RendererSnapshotReferenceBodiesAndQueues`
- `TestR4RendererSnapshotDependenciesAndRuntimeIdentity`

未变的首轮通过门按`a58752e934e4ba3b3fb484dbf6932033938f4977`沿用；本次A主实际运行6个子例；B两项宽主分别仅运行`/camera`与`/LUT`，共2个子例，总计8子；B其它子例未在本轮重跑。CPU与race不相加，窄复验也不能加到首37主冒额外独立覆盖或同SHA全跑。GPU r0的`actualGPUExecuted=false`是整门失败时的回执值，不否认日志中的真实执行。

## 受控实际GPU证明的范围

两条路径各用独立resource owner，分别走生产cache与固定旧V3未缓存Prepare。同设备核完整palette/normal/UV/uniform及像素exact，覆盖cold、hit、动态/step/World/来源运行体miss、合法高度hit、测试注入LUT miss、新相机/环境/目标页和恢复。每侧独立覆盖交换链全部3 flight：cache槽次数0:4/1:2/2:2，reference为0:2/1:3/2:3，不用两侧并集凑覆盖。旧packet实际迟交、当前LastPresented不倒退及同Doc新owner空cache恢复均在唯一完整门内通过。

示例同一逻辑实例48B palette：实际Sample时复制group48B、命中时0B；该draw本帧编码含uniform为1056B，两字节域不能混同。R3独立解析数值/alpha门**仅沿用0.4封存来源**，没有在R4重新执行；本轮证明cache对固定旧V3的受控行为等价，不是新的KKWE原生像素oracle或驱动全域证明。

## 两组件：暖收益与负成本同时保留

来源`a58752e934e4ba3b3fb484dbf6932033938f4977`；两个既定组件各7形状×Reference/新路，共28叶，每叶3次，共84行，`-benchtime=500ms -count=3 -cpu=1 -benchmem`。完整[原84行](../tmp/verification/r4-components-r0/benchmark-lines.txt)、[分析](../tmp/verification/r4-components-r0/analysis-r0.json)和[执行回执](../tmp/verification/r4-components-r0/summary.json)保持；后续仅夹具修复，生产与benchmark正文未变，因此不重跑这组组件。

A的两路均含完整Sample及自有正文冻结边界；B均含完整Prepare＋fake Capture编码/释放，不拿纯key时间代替整frame。下表为三次中位数，相对变化按`新/参考−1`，正数表示更慢；每次原分配/bytes、实际calls/reuse/copied及范围均留分析原件。

### A：ClassicSampleReuse

| 形状 | 固定参考中位ns/op | 本轮中位ns/op | 相对变化 |
| --- | ---: | ---: | ---: |
| Camera64 | 17,895.0 | 17,739.0 | -0.87% |
| ColdNoTracks | 569.6 | 760.1 | +33.44% |
| Continuous128 | 25,670.0 | 27,942.0 | +8.85% |
| Continuous64 | 13,776.0 | 13,297.0 | -3.48% |
| Global64 | 13,778.0 | 15,613.0 | +13.32% |
| WarmPaused | 15,025.0 | 149.4 | -99.01% |
| WarmStep | 13,557.0 | 1,311.0 | -90.33% |

### B：RendererPrepareCapture

| 形状 | 固定参考中位ns/op | 本轮中位ns/op | 相对变化 |
| --- | ---: | ---: | ---: |
| Cold64 | 393,236.0 | 594,479.0 | +51.18% |
| Continuous64 | 261,106.0 | 365,417.0 | +39.95% |
| OneEdit16321 | 41,850,507.0 | 13,190,007.0 | -68.48% |
| StaticPlaying16321 | 43,485,693.0 | 13,297,455.0 | -69.42% |
| StepBoundary64 | 261,017.0 | 376,413.0 | +44.21% |
| StepPlatform64 | 270,690.0 | 136,778.0 | -49.47% |
| WarmPaused16321 | 42,840,400.0 | 13,171,087.0 | -69.26% |

完整Prepare/Capture的暖16321实例形状约减少68–69%，但Cold64增加51.18%、连续动态miss增加39.95%、step边界增加44.21%；A冷/连续128/global形状同样有负成本。不能只挑暖命中宣传统一倍速，不能相加包含项，不能将单CPU组件或逻辑copied bytes换算成GPU时间、显存或普通地形FPS。约7.66MB PaletteBytes是CPU全实例逻辑正文域；GPU页只编码实际队列draw，不是本帧上传量。

## 真实Western：计数、编辑新帧与完整图像

[根窗口总表](../tmp/acceptance-0.5.0/window-summary-r0.json)SHA256 `72c8c248c6f8e3b771fccded97680e22333f609546e57c7ac6e2090079d259b7`。PID152624、DocID `d8edff6330c77fbfafaa2f6dbd237881`，同一唯一Western原图与上述产品EXE，512条profile中312可编辑。局部相机为War3 Eye(12288,-16904,1800)、Target(12288,-15104,0)，不拿局部137个visible推定全部实例不需采样。

| 端点 | 实际计数或身份 |
| --- | --- |
| playing的8个离散观察 | 全逻辑16320；SamplerCalls4049–4068、ReusedSnapshots12252–12271，CPU PaletteCopiedBytes6,519,120–6,545,568B，逻辑cache36,026,252B；不是每帧全覆盖或FPS |
| GUI暂停后稳态 | SamplerCalls0、复用16320、CPU复制0；cache仍36,026,252B，正常每次新sample/header |
| GUI选择BTtw/0并点击摆放 | 作者rev2，真实Receipt token/sample6192；Queue→Apply10.4512ms、→Present45.4493ms、→Complete68.3803ms；均为产品UTC事件差，非已实现单调duration，也不含UI自动化等待 |
| GUI新增后的稳定帧 | 逻辑16321，0次Sample/16321复用/复制0、cache36,028,080B。**没有捕到首目标sample统计，不得把后续稳态写成Add首帧calls0** |
| API Hit定位1450 | author仍rev2、SimulationRevision3；实际匹配sample9629为1次Sample＋16320复用、CPU复制96B |

[GUI Add](../tmp/acceptance-0.5.0/gui-r0/gui-add-r0.json)、[playing离散样本](../tmp/acceptance-0.5.0/gui-r0/local-playing-frames-r0.json)、[GUI暂停](../tmp/acceptance-0.5.0/gui-r0/gui-pause-r0.json)、[暂停样本](../tmp/acceptance-0.5.0/gui-r0/gui-paused-frames-r0.json)与[Hit控制](../tmp/acceptance-0.5.0/gui-r0/set-hit-mid-r0.json)分清GUI/API及采样边界。根已实际观察GUI新增树出现、warm-transform图和after-recover图；文档维护仅静态核文件/票据/散列，没有另运行窗口。

### 暖变换与历史往返

三笔API操作均从同一paused Hit1450运行态开始；对应作业receipt的首sample与实际readySample绑定，三次均1次Sample、16320复用、CPU group复制96B，实际姿态仍为Hit1450。下表时间分别列入队UTC事件差与外部单调请求＋HTTP轮询观察，不互相冒充、相加或外推原生倍速。

| 操作 | author revision / sample | Queue→Apply / Present / Complete (ms) | 外部单调含轮询 (ms) |
| --- | --- | --- | ---: |
| [变换](../tmp/acceptance-0.5.0/gui-r0/warm-transform-r0.json) | 3 / 11092 | 26.7893 / 61.0014 / 88.2713 | 129.3383 |
| [Undo](../tmp/acceptance-0.5.0/gui-r0/warm-undo-r0.json) | 4 / 11101 | 29.9518 / 63.9313 / 87.8068 | 126.2403 |
| [Redo](../tmp/acceptance-0.5.0/gui-r0/warm-redo-r0.json) | 5 / 11111 | 1.0836 / 36.1009 / 59.4869 | 99.5232 |

[Remove/Undo重挂](../tmp/acceptance-0.5.0/gui-r0/runtime-remount-r0.json)为rev6→7：移除后cache entries16320，Undo恢复同作者Handle(17258,1)但创建新运行体，默认Stand/Frame167，不复活旧Hit正文；匹配sample12737为1次Sample/16320复用、CPU复制96B，cache entries回16321。 [相机往返](../tmp/acceptance-0.5.0/gui-r0/camera-roundtrip-r0.json)不改作者，移位图实际不同、还原图精确相同；[Birth播放](../tmp/acceptance-0.5.0/gui-r0/birth-playing-r0.json)两张完整PNG实际不同，不能拿只变sample号冒动画可见。

以下均实际重读PNG计算完整SHA256，并核capture metadata为completed、有真实completion＋present，图像身份绑定各自sample；不要求其等于正在继续推进的latest。

| 完整PNG关系 | SHA256 |
| --- | --- |
| [Hit1450基线](../bin/0.5.0/acceptance/r4-r0/hit-mid-r0.png)＝[Undo](../bin/0.5.0/acceptance/r4-r0/warm-undo-r0.png) | `7ba810e318ed66320cd7fc202eaa74f84cec63e105795c66c46191ed7fbb3cfc` |
| [变换](../bin/0.5.0/acceptance/r4-r0/warm-transform-r0.png)＝[Redo](../bin/0.5.0/acceptance/r4-r0/warm-redo-r0.png) | `c8027691c612c197ffef17d60fd7e4ffaeb83b6ef3f7ce0ba383350355a77e44` |
| [新增前暂停图](../bin/0.5.0/acceptance/r4-r0/local-paused-r0.png)＝[Remove](../bin/0.5.0/acceptance/r4-r0/warm-remove-r0.png) | `f9859a2019d17eeb12aa5a9c007edfb677fef88be62dc77f041de254f416c397` |
| [重挂Stand](../bin/0.5.0/acceptance/r4-r0/warm-remove-undo-r0.png)＝[相机还原](../bin/0.5.0/acceptance/r4-r0/camera-return-r0.png) | `6afb155f601b729519af6610bf1eb29354d509773ac6daa4d76d35f9804294b1` |
| [Birth第1张](../bin/0.5.0/acceptance/r4-r0/birth-playing-first-r0.png) | `f2e560af3bac9719ac19b5934effdc4829098f4754d7fb630eb729c976a5097d` |
| [Birth第2张](../bin/0.5.0/acceptance/r4-r0/birth-playing-second-r0.png) | `0767cdccaf51440c84e47f192e10e7ee341c771d9604c201cb932db5e58714d1` |

### 同Doc恢复：空cache代价与身份保持

[实际恢复作业](../tmp/acceptance-0.5.0/gui-r0/same-doc-recover-r0.json)在author rev7、paused×2、Birth36667、Timeline/Global139426下执行；同Doc Scene1→2，新owner首sample18074为16321次Sample、0复用、CPU复制7,663,872B、cache36,028,080B，下一sample18075为0次Sample/16321复用/复制0。作者/历史、clock与实际姿态保持；cache从空重建，不放进恢复checkpoint。

外部单调含HTTP/轮询14,270.0368ms是**资源冷恢复**，不能冒暖编辑成本。[恢复比较](../tmp/acceptance-0.5.0/gui-r0/recover-comparison-r0.json)及恢复前sample16130/后sample18077的完整PNG均为SHA256 `1cca88b39a00569ce45274b6f3aeb3f5772f2582bfb9bcf0264547602c6c0163`，见[恢复前](../bin/0.5.0/acceptance/r4-r0/before-recover-r0.png)/[恢复后](../bin/0.5.0/acceptance/r4-r0/after-recover-r0.png)。这些CPU复制/逻辑正文值仍不是GPU上传或显存。

## 净0退出、保护与未重跑范围

[清理](../tmp/acceptance-0.5.0/gui-r0/cleanup-result-r0.json)只撤回根在本窗口产生的两个作者编辑：最终rev9、Dirty=false、CanUndo=false、CanRedo=true、17258条placement，PathingTouched=false/DerivedDirty=false；未SaveAs或改原图。[退出](../tmp/acceptance-0.5.0/gui-r0/exit.json)记录PID152624由根点击窗口关闭按钮后正常退出，exit0/crashBytes0，UTC `2026-10-23T09:44:14.9362085Z`，同源EXE SHA仍保持。

[25项最终保护](../tmp/acceptance-0.5.0/protected-inputs-after-r0.json)SHA256 `82c0e9238711e8ba6d9635103b7eadc7bbfe3a32a7bd27a1cb18e8e44ffbaad2`逐项preserved=true，另新增V2只读mdx reference亦保持。原图仍为232,905,738B / SHA256 `62aa60a66f802d79567d9600913f75ee75a12af90f7e728340c426515404bfee`；V2 config仅hash/长度，未读内容。生产输入fingerprint仍为`f1abca4ae682a09715609641894f11961436f48ad0517de7cfb74da55cf4c4aa`。事前25项基线中原21项沿紧邻R3 after回执核身份的来源说明保持，不能把事前计划当最终运行证据。

本批无作者/保存生产改动，未重跑整WPM、SaveAs独立审计或新PID矩阵；相关字节保全只按[0.4封存报告](ACCEPTANCE-0.4.0.md)沿用。GUI seek输入仍未验，API Hit/Birth定时不能代替真实GUI。两组件与本次暖操作都未在同速度原生KKWE/War3场景配对，不声称原生倍速、完整像素等效或普通FPS。

水/岸线、专用悬崖坡道、荒芜完整链、FX/附件/灯、完整环境及更完整原生视口调度仍是总目标，未取消。下一普通水资源/时基仅为已有资料只读候选，未获施工；本缓存模块不提前裁剪未闭bounds/不可见clock，亦不扩大单位/物品编辑或游戏模拟。

根已判R4限定模块通过。文档提交后由根生成本产品目录的[验收清单](../bin/0.5.0/e6b6ce753082cab4c2053fde657d66a3636fcb39/r4-production-r0/acceptance-manifest-r0.json)，**提交及封存身份详见清单**；本次维护不预填未知清单SHA，不为纯文档重建EXE，也不改0.4封存原件。

## 已核证据身份

仅对根已执行原件作静态读取、计算SHA并核对应票据/图像；本次文档维护没有运行测试、构建、产品/API/GUI、benchmark、Git或新代理。R4源审/修复原件及R3封存报告保持；最终维护提交与封存身份由上述清单绑定。

| 回执/原件 | SHA256 |
| --- | --- |
| [r4-cpu-r0/summary.json](../tmp/verification/r4-cpu-r0/summary.json) | `7a3e0bd5dc05f20578f3a8b8414da5447096901eacaa0f40b8c570783ca0652a` |
| [r4-race-r0/summary.json](../tmp/verification/r4-race-r0/summary.json) | `10f929f5cba8ac3cfd89fdee2c9b12cab3df9c743ed83542df742ca57f9c6ccb` |
| [r4-gpu-r0/summary.json](../tmp/verification/r4-gpu-r0/summary.json) | `4170307e35131db89cc7a7d3347fec6d305b38c10e50f6017ad46c6a2fa55066` |
| [r4-cpu-r1/summary.json](../tmp/verification/r4-cpu-r1/summary.json) | `e35c4fe77f3836abe00e4f5ff0be6269a3fede639faf76e9aab08c0b21704e98` |
| [r4-race-r1/summary.json](../tmp/verification/r4-race-r1/summary.json) | `59189044914055b62eaae1e45d15fefcdfc9b755c412b49737fe811836042d78` |
| [r4-gpu-r1/summary.json](../tmp/verification/r4-gpu-r1/summary.json) | `ccd482de4334ad1b17d3f5a791b47f95173b6610a2d44c1c9f81036c7adb6a2f` |
| [r4-components-r0/summary.json](../tmp/verification/r4-components-r0/summary.json) | `f1e1aa48a679a83c177eb9e9075896c27b6b455bbfee205bf87c97b65f5318f8` |
| [r4-components-r0/analysis-r0.json](../tmp/verification/r4-components-r0/analysis-r0.json) | `d83dbee002f458612e6a5d71ec72fe601f4bf0558c2ab611d162e3556d2f5176` |
| [r4-components-r0/benchmark-lines.txt](../tmp/verification/r4-components-r0/benchmark-lines.txt) | `dacc1bd0b4630d2a4e9f19a8bb9fb525a8dff81cdf2a53e599ee4fdfa6048a04` |
| [r4-production-r0/build-result.json](../tmp/build/r4-production-r0/build-result.json) | `9a63f1b17647e517a66ef1d47f4443993f65c576b890b856c342ca5597f4cfde` |
| [scope-plan-r0.json](../tmp/acceptance-0.5.0/scope-plan-r0.json) | `f5e187c89f62a46fa32ed3c51c885a5455eb20bcd33e56482454056b4a0dd4c1` |
| [protected-inputs-before-r0.json](../tmp/acceptance-0.5.0/protected-inputs-before-r0.json) | `e08005a258634524f0b8669766b0258ce0a828d8a44d870157209e5d92af8c39` |
| [window-summary-r0](../tmp/acceptance-0.5.0/window-summary-r0.json) | `72c8c248c6f8e3b771fccded97680e22333f609546e57c7ac6e2090079d259b7` |
| [protected-inputs-after-r0](../tmp/acceptance-0.5.0/protected-inputs-after-r0.json) | `82c0e9238711e8ba6d9635103b7eadc7bbfe3a32a7bd27a1cb18e8e44ffbaad2` |
| [gui-r0/exit](../tmp/acceptance-0.5.0/gui-r0/exit.json) | `f9118f281519909a6210a9c605722fd8e6a11cc8760ca2f7b4610c712f962aaf` |
