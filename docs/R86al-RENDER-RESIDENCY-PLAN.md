# R86al：渲染持有与 Vulkan 显式分配定位计划

本轮只定位持有关系与可量化分配，不实施产品优化。当前仅授权本文独立提交；下面的 ignored overlay、Go 与诊断运行均待根审定。全局阶段只见[施工计划](CONSTRUCTION-PLAN.md#当前状态)。

## 1. 来源与待回答问题

- 工作树仅为 `tmp/wt/r86al-render-residency`，分支 `codex/r86al-render-residency`，基线 `172414ce85add96487718dea06ccbba46c92ba9b`；已验组合实际产品／自然画像来源为 `69ade14baa090f20f1c4913c6dcfff9f1e5c5bb8`，不以维护 HEAD 重挂旧结果。
- Kaiju 只读来源为主树 `third_party/kaiju/src`、pin `7f68f14cca44633ca5b85c2193262bd2bedddab8`。不改其正文、gitlink 或 `.gitmodules`；本轮不改产品、公开接口、GC、预算、效果或帧率，不碰 C 的 importer／MPQ、D 的 PRE2 clone。
- 目标仍是提高加载／稳态、降低进程 Private，视觉大体保持且不降低编辑性能。本轮先回答：哪些正文仍由具体 owner 持有；Vulkan 成功申请尚未完成释放调用的字节有多少；loading／空包期到底发生多少捕获。没有证据不把周转热点称为泄漏或驻留根因。
- `config.json` 任何读／stat／写／移动／删除均禁止，不算文件 hash。原图和客户端只读、Save0；不派生、清理、写主树或访问已移除的 R86ak 工作树，不碰那处自动审批拒删的 Go work。既有正式 PID `309904` 只能由根观察／停止，B 不操作。

### 既有后处理与根的单次观察

主树 `tmp/r86al-residency-20261103/postprocess-r0.json` 的三项命令均 exit0，只离线复用 69ade14 自然 allocs；没有新运行或强制 GC。`natural-far-inuse-flat.txt` 的采样 inuse 为 268.53MB，主要有 MPQ ReadBuffer 64.37MB、TGA 22.11MB、app surface 20.16MB、compactGroundJPEG 15.08MB、PRE2 WarmClone 10.10MB、render model snapshot 9.01MB、FW CreateBufferInitialized flat4.57MB。它们不是同一时点的精确存活库存，分工外的输入持有不在本轮扩修。

[组合报告](ACCEPTANCE-R86ai-PARALLEL-PERF.md)记录自然 far HeapAlloc429,882,352B／GoSys1,017,536,760B／WinPrivate1,406,492,672B，正式另时点 Private1,554,010,112B。采样时点、采样滞后与未回收正文不同，不能把 inuse 与自然 HeapAlloc 差当泄漏，也不能把 Private−GoSys 或两次 Private 变化直接归 GPU。

根另提供本目录 `idle-process-r0.json`／`idle-state-r0.json`：2026-11-02 19:22:11UTC 核 PID／EXE 后 Private1,490,001,920B、WS944,078,848B；Playback 未 paused／suspended，Timeline1247624ms、sample9183／lastPresented9181、token9176、Doc revision3／camera3／Order9、RenderError=null。EffectsColdRetained279,221,005／Metadata56,457,572／Frozen1,593,928 是现公开逻辑计量，也不作物理页与上述进程量相加。它仍在推进，不是“无帧静置”；不能从较早正式点到此点的下降判断有无泄漏。此原件仅按根观察范围引用，不由 B 重新请求该进程。

## 2. 已证持有链与量化边界

以下都是本基线与只读 FW 的源码事实，不是本轮运行测量。

| 持有位置 | 已核消费者／释放点 | 能量化什么，不能量化什么 |
|---|---|---|
| V3 `scene.sourceTextures` | `internal/render/renderer.go:303-336` 保首用源；`resources.go:243-267` 解码／CreateTexture 成功后清该项 | 可列当前源槽、编码／像素引用与 Ref；多个逻辑源可共享 backing，逐项 cap 只能叫引用容量，不能直接求和冒独占 heap |
| V3 model page | `model_pages.go:28-48,84-144,153-193` 页最多64、storage从4096倍增至设备限制；Release 只清 busy，旧容量保留复用，增长时走 Retire | 可列实际页数／busy、storage Ref／声明容量与 FX 几何数；64页、1MiB和64MiB等限额都不是已分配字节，不据高水位保留直接判泄漏 |
| FW CPU 冷副本 | `scene_assets.vk.go:25-40,66-91` 克隆 pendingMips／保 pendingVerts，成功首用后清空；`scene_buffers.vk.go:76-94` 克隆 initial，`scene_submission.vk.go:311-314` 只记 initialized | 可列目录仍持有的 pendingMips／mesh pending／initial／shadow 的实际 len／cap；initial 保到该资源销毁，不在本轮提前释放它 |
| FW buffer 后备 | `scene_resources.go:80-87,202-216` 保 desc、initial、shadow；`scene_buffers.vk.go:125-141` 按实际触及 flight 懒建 allocations | `allocations[]` 中有效 memory handle 才表示后备已创建。`vk_config.go:22` 的10是 slot 上限，不能把 PerFlight desc×10 当实际申请 |
| FW image／几何后备 | `scene_assets.vk.go:43-91` 首用实际创建，`scene_targets.vk.go:12-24` 保 texture／flightTextures | 可从现句柄对应实际 Vulkan 事件；宽高×RGBA、几何顶点字节或 CPU 目录数量不是驱动申请尺寸 |
| FW 退休与 flight staging | `scene_resources.go:241-280,295-313` 要 retiring、refs0、retireAfter≤completed 才销毁；`scene_pipeline.vk.go:316-368` 真正销毁资源；`scene_submission.vk.go:271,333,400` 保／释放 staging | 待退休／仍 pin／已提交未完成分列。Retire 不是 Free，busy=false 也不等于 GPU 后备释放，不能破 lease 来压内存 |

现 `Status.Stats` 是资源／逻辑工作统计；`GPUBufferAllocationError` 仅在失败时带申请信息。`gpu_application_memory_debug.go:20-41` 的 Debug 追踪只存句柄与调用栈，没有成功申请大小／类型，不启用该高开销调试器充当本轮计量。仅靠 V3 预算和现公开目录，不能得到成功 Vulkan 显式申请总量；需要下节局部诊断。

### 四个申请点与两个释放点

路径均相对只读 `third_party/kaiju/src/rendering/`：

| 点 | 本地已有的真实字段 | 诊断事件位置 |
|---|---|---|
| `gpu_device_vulkan.go:48-105` generic buffer | size、pad后的 BufferCreateInfo.Size、usage、properties、MemoryRequirements、AllocationSize、MemoryTypeIndex、buffer／memory handle | `vk.AllocateMemory` 返回成功后、句柄向 caller 发布前记录；失败只记结果与请求，不计成功字节 |
| `gpu_device_image_vulkan.go:28-85` generic image | extent／format／mip／samples、usage、MemoryRequirements、AllocationSize／type、image／memory handle | 同上，不改变现错误与 Bind 路径 |
| `texture_mips_vulkan.go:127-161` supplied-mip staging | staging size、requirements、HOST_VISIBLE请求、type、buffer／memory handle | 同上，单列 staging，不能只统计 generic buffer |
| `texture_mips_vulkan.go:164-205` supplied-mip image | mip／format、requirements、DEVICE_LOCAL请求、type、image／memory handle | 同上，不能只统计 generic image |
| `gpu_device_vulkan.go:114-117` generic free | logicalDevice、DeviceMemory handle | 记录原 `vk.FreeMemory` 调用开始／返回，不改调用位置 |
| `gpu_logical_device_vulkan.go:190-206` texture free | logicalDevice、TextureId.Memory handle | 同上；这是直接 vk.FreeMemory，遗漏它会制造虚假的未释放纹理 |

本次在 rendering 手写 Go 层搜索到上述四个 AllocateMemory 调用与两个 FreeMemory 调用；不扩大为整个 FW／生成绑定审计。所得量是 **Vulkan API 成功申请尺寸与释放调用量**，不是 OS commit、GPU 物理 resident、驱动内部缓存总量或真实空闲显存。swapchain／descriptor／pipeline 等驱动内部或隐式资源不由这六点穷尽。

## 3. 最小 ignored overlay 方案

### 3.1 事件与 metadata：不建运行期资源 registry

只在本工作树 `tmp/r86al-render-residency/overlay-src/` 保存局部插桩源码，Go `-overlay` 将其映射到只读 pin 的构建输入；FW／V3 正文不落盘修改，不提交诊断 Go 文件。沿既有 main-only 自然采样构建，生产 EXE 不替换。

每条成功 alloc 记录单调 seq、UTC／单调时刻、logicalDevice／physicalDevice、memory handle、buffer或image handle、静态分配点、requested／padded／requirements／AllocationSize、type index、usage／format／mip等本地小字段。失败记录原 VkResult，无有效 memory 时不加成功库存；即使后续 Bind／上传失败，成功 Allocate 仍入账，是否归还由真实 Free 事件决定。不加每次调用栈或额外设备查询。

type→heap、实际 type property flags、heap flags／capacity 的 metadata 借 `gpu_physical_device_vulkan.go:33-45` 已有 FindMemoryType 的 `memProperties` 首见 physicalDevice 输出一次；不新调用 vkGetPhysicalDeviceMemoryProperties，更不把请求的 properties 充当最终 type flags。capacity 只作设备属性，不作剩余预算。

只用一个小串行日志写区分配 seq／编码记录，不包围或串行化 Vulkan API 本身，不建 `(handle→记录)` 运行期 map。alloc 事件在成功返回且该句柄尚未发布时落入事件流。Free 在原调用前记 `freeBegin(callID,device,handle)`，调用返回记 `freeEnd(callID)`；Free 是 void，返回不宣称物理页已释放。仅靠“返回后的一条日志”会在并发句柄复用时乱序，故保这一必要调用区间。

离线按 `(logicalDevice,memory handle,alloc seq)` 划分不同申请代；freeBegin 绑定此前申请代，freeEnd 完结该代，即便新同值句柄的 alloc 先于旧 freeEnd 写入，也不得删到新代。缺事件／未配对 freeBegin／未知句柄／日志截断分列为不完整，不能从残缺流输出精确未释放量或判泄漏。写区仅缓冲本 phase 事件，最多16MiB，初始化放在 empty 前并记自有开销；owner checkpoint 解开目录锁后 flush，满则标诊断不完整、保产品原逻辑，不静默丢事件后宣称精确。

### 3.2 同 phase 的有限持有快照

沿原 `memory-main-after-r0.go` 的 empty／loaded／reopened／far `.request`／`.done` observer，增加同标签诊断请求与完成标记，不建新 HTTP／MCP route 或产品 DTO。自然 ReadMemStats／allocs 的现时点、forcedGC=false、采样率与原 identities 继续保留；新快照另记各自 begin／end、owner轮次和事件 seq，不把几次读伪装成原子同账。

- 在 V3 原 owner 回调中，只在有 phase 请求时读取一次当前 Doc／generation／camera／revision／simulation 标量，以及 Renderer 实际 model page／busy／storage Ref／容量和未首用 source texture 引用。controller锁与renderer锁顺序独立，不持 controller锁做遍历或写文件。这里只列直接目录，不递归扫描所有作者／MDX对象或重算完整预算。
- 在同轮 Host.Render 结束的原 owner 上，按 `sceneDeviceResources.entries` 读一次：完整 Ref／owner／kind／refs／retiring／lastUse／retireAfter；buffer desc、有效 allocation handle与slot、initial／shadow cap；geometry 的有效 vertex／index memory；image 单texture／flightTextures的有效memory与pendingMips cap；实际 flight／frame staging和summary readback pool句柄。按 memory handle 离线去重，texture与flightTextures别名不能重复加总。
- 字段复制完即释放原目录锁，再编码／flush。有效 memory 通过 alloc 事件取得 API AllocationSize；sceneAllocation.bytes／desc.Bytes 仍只叫请求容量。输出按 owner／资源类别／type／heap 分组的成功申请、已返回 Free、未完成 Free、期末尚未完成释放调用的申请量与高水位；HOST_VISIBLE 和 DEVICE_LOCAL 是可能重叠的过滤组，不相加冒总量。

这份 snapshot 与现有自然画像足以先区分 V3 page 高水位、FW initial／pending 副本、scene GPU后备、staging／退休尾和 scene外显式申请。若多数 Private 仍未解释，结论就是此层尚不足；不得把未分类剩余补名为 driver、音频或 MPQ。诊断会引入日志缓冲及短暂停顿，只作归因，不把此 EXE 的 Private／加载时延当原生产性能 A/B。

### 3.3 owner／Host 捕获次数：只计量，不改节奏

本轮只补上游事实，不重做 R86ak 的相机／灯消费者调查：

- `internal/nativehost/host_windows.go:50` 明确 RenderThread=false；`:151,196-201` 在 owner 调 Tick／UI 后续排下一轮。`owner_frames.go:5-27` 不依赖绘制成功而续排；`swapchain_bootstrap.go:19-23` 在 pending／暂停时已有16ms idle。
- FW `engine/host_container/host_container.go:83-106` 每轮先 Update，未 Closing 就 Host.Render；空文档／loading 不改变这一调用条件。`internal/app/history_budget.go:302-314` 的 loadingBeforeInstall 只在场景源返回空，`OwnerFramePending` 也只供现 idle 使用。因此源码证明 loading 仍会进入 Host.Render；实际次数和分配贡献尚未测。
- `engine/host.go:286-295` 的 Windows OnMove 还能调用 Render；`:125`／`window_event_render.go:13-15` 已有 windowEventRenderDepth。正常 Render 进入捕获后才以空包／无Drawings早退，原已证捕获先于 V3 帧源保持。

临时 overlay 只在现 owner 回调累计 rounds与loading／beforeInstall／blocked／pending标量，在 `Host.Render` 计总调用／windowEventRenderDepth类别、实际经过 captureRenderFrame 的次数，以及捕获后 emptyPackets／HasDrawings／SceneError 分类；计数不每轮调用完整 State，不记录每轮大 JSON。phase输出累积差值，与真实 sample／token推进并列。现事实没有 V3 可在保 UI／队列／completion／本帧推进的同时否决 FW Render 的入口；本轮不另造宿主循环，不切帧源／暂停 renderer／清灯／降更新率或跳有效绘制。先拿次数再裁定是否需要 FW 能力。

## 4. 白名单、环境与一次执行范围

| 阶段 | 可写位置／用途 |
|---|---|
| 当前 | 仅 `docs/R86al-RENDER-RESIDENCY-PLAN.md`，独立中文计划提交 |
| 根审定后的 ignored 工具 | 本工作树 `tmp/r86al-render-residency/`：overlay映射／局部源码、一次构建与四phase驱动适配、事件离线回放和原件；不纳产品提交 |
| FW overlay 的原输入范围 | rendering 的 `gpu_device_vulkan.go`、`gpu_device_image_vulkan.go`、`texture_mips_vulkan.go`、`gpu_logical_device_vulkan.go` 四分配／两释放点；`gpu_physical_device_vulkan.go` 复用既有metadata；engine的 `host.go` 计调用与owner checkpoint。其原文件全部只读 |
| V3 overlay 的原输入范围 | `internal/nativehost/host_windows.go` 仅计owner轮次；虚拟同包 app／render／rendering诊断helper只做上述有限快照与日志；main-only沿既有自然observer作最小适配。所有新增Go符号只存在诊断构建，不成为产品公共接口 |
| 产物 | 根分配主树 `bin/0.17.52/verification/r86al-*` 独立槽，build work／EXE／对象不进tmp；B当前不构建或运行，根负责统一诊断与清理 |

工具从主树已知 `tmp/r77-attachments-20261031/root/environment-r0/tools.json`／`tmp/r86j-remove-512m-20261102/environment.json` 发现，继承项目 TEST_TELEMETRY_DIR、full-off 和原 GOCACHE，不新建冷cache。根已给本工作树 `tmp/perf-env/{local.mod,local.sum,environment.json}`，后续 Go 使用 `-modfile=tmp/perf-env/local.mod` 加 `-overlay`；不改 go.mod／go.sum 或初始化gitlink。实际 Go telemetry／环境以当次记录为准，不凭同名环境变量自证。

本轮tmp上限128MiB，含overlay／脚本／四phase事件／快照，不复制旧pprof或正式只读base。事件编码区16MiB的诊断自身开销另记；原日志超5MiB由根保完整原件，交付给B的阅读保头尾与统计。到上限不继续扩采或清旧证据，回报当前定位边界。

审定后只做：一次诊断 overlay 编译、一个新诊断 PID 的原四phase／同图输入自然观察、离线事件回放和持有分组。先用空态到首个有效纹理／buffer的合法路径核可到达 alloc／free／snapshot 记录；不新增 GPU fixture、CPU／race矩阵、普通FPS、故障注入、编辑／Save／冷开测试。新诊断执行和既有正式进程退出都由根核精确EXE后决定，B不run／stop。任一插桩错误只修对应工具，保原失败，不扩大产品修复。

## 5. 本计划检查点

当前完成规则、既有原件和上述直接调用点只读核对及本文编写；尚未生成overlay、Go、构建、测试或运行，没有新的驻留数字或收益。下步仅交根审定；产品与FW正文保持，后续若发现大项也先报告具体owner／句柄／字节与未证边界，再决定优化，不把本诊断方案当实施授权。

### 2026-11-03：审定后的 ignored 工具交付

根审定 `cffb3cd` 后，B 只在本工作树 `tmp/r86al-render-residency/` 编写工具，生成11个Go overlay输入；原产品／FW正文与gitlink未改。`prepare-metadata.json` 记录 BuildRoot／SourceWt、当时主树与工具工作树提交、受读原输入大小／mtime、fwPin7f68f14及生成映射；没有文件hash。`tool-list-r0.json` 列25件工具／适配输入及清单自身，工具文件共182,767B，不含未来运行原件；原perf-env三文件也在精确保留名单。

入口均在上述工具目录：

1. `prepare.py --build-root <主树绝对路径> --source-wt <本工作树绝对路径>` 已执行，仅生成ignored输入与元数据；本次生成后已一次full-off gofmt，根可直接构建，无需重复生成／格式化。
2. `build.ps1 -BuildRoot <主树> -SourceWt <本工作树> -Slot diag-r0` 复用原 `memory-build.ps1` 的环境／构建正文与参数，仅适配绝对输入、overlay／modfile、输出槽和元数据。构建EXE／Go work只在主树 `bin/0.17.52/verification/r86al-diag-r0/`，构建记录只在主树 `tmp/r86al-residency-20261103/`。`-EmitOnly` 已静态生成并解析构建适配，未执行Go。
3. `probe.py --build-root <主树> --source-wt <本工作树> --slot diag-r0` 复用原 `memory-probe.py` 的启动、Win计数、四phase、相机与 accept.Client；唯一运行workspace和快照均在主树本轮目录。它不自行stop，根统一核EXE并结束新诊断PID。
4. `replay.py --profiles <主树>/tmp/r86al-residency-20261103/snapshots-diag-r0 --output <主树>/tmp/r86al-residency-20261103/replay-diag-r0.json` 离线按seq／Free调用ID回放，按memory申请代处理复用；跨资源别名按有效句柄去重，多个逻辑引用类别合并列示。缺metadata、seq断口、未知释放、未结束Free或截断只记不完整，不补造物理resident。

四phase每项增加 `.api.jsonl`、`.owner.json`、`.scene.json`、`.diag.json`／`.diag.done`；原 `.stats.json` 保自然值并增加 beforeDiag、diag起止和错误，afterProfile是本次诊断完成后的另时点。diag记录owner／scene／flush时间、事件seq起止、owner seq、scene起点seq、缓冲cap与实际字节、丢弃数和12个固定计数器；常规owner轮次不输出JSON。16MiB事件缓冲在empty前建立，快照只列len／cap／handle／小状态，不复制像素、上传、GPU或模型正文。其自身分配与窗口停顿不冒原生产性能或精确同账。

已完成：三个Python入口AST、生成后的PowerShell构建适配静态解析、11个ignored生成Go文件的一次gofmt（`format-r0.json` exit0）、生成映射与暂存范围核对。**未进行Go build／CPU／race／bench／产品run／stop／回放或真实路径采集**；从empty到真实buffer／texture／Free与快照的运行可达性、Go类型／链接及新诊断数据仍待根唯一构建／会话验证，不能记作工具实跑首过。

根已另行核旧formal309904精确EXE、stop／WaitForExit并仅清ownbase60,657,685B，原件为主树 `tmp/r86al-residency-20261103/prior-formal-stop-r0.json`；此操作不是B执行。B现停止格式化和生成代码变更，根在其他lane Go负载冻结后统一运行；若编译／插桩失败，只修对应ignored工具、保原失败，再由根执行对应重试。当前维护提交仍只追加本文，不提交诊断Go正文或工具，没有产品优化或驻留数字结论。

### 2026-11-03：根首次四phase与回放结果

根[唯一诊断构建](../tmp/r86al-residency-20261103/memory-build-diag-r0.json)首次 exit0，actualsource `f604f52fabbd515d11453678052802326ae766bf` 加11个诊断映射；prepare source3640941与实际构建之间只有文档差异，产品仍等价69ade14。`status=[]` 的范围仅 cmd／internal／scripts／go.mod／go.sum／docs，不称全树clean或改掉原nul。[四phase原件](../tmp/r86al-residency-20261103/memory-diag-r0.json) completed=true，[回放](../tmp/r86al-residency-20261103/replay-diag-r0.json) completed=true／issues0／pendingFree0，未修工具或重跑。所有四个alloc点均实际到达：buffer746、image37、mip-image171、mip-staging171；generic Free695／texture Free91，共1125次成功申请、786次已返回Free。API事件seq1–2698连续、各phase dropped0。

| phase | 期末尚未完成Free的API申请 B | 其中匹配scene目录 B | scene外 B | 本区间owner／capture | 空包／无Drawings |
|---|---:|---:|---:|---:|---:|
| empty | 235,216,256 | 0 | 235,216,256 | 1／2（1次窗口事件） | 2／2 |
| loaded | 334,464,000 | 99,247,744 | 235,216,256 | 99,571／99,571 | 99,565／99,571 |
| reopened | 320,566,976 | 85,350,720 | 235,216,256 | 94,213／94,213 | 94,210／94,213 |
| far | 355,281,728 | 120,065,472 | 235,216,256 | 27／27 | 22／27 |

此表是带诊断映射会话的实际计数，不是新production／FPS或收益。全程SceneError0、Drawings0。loaded区间 loading99,566，但 beforeInstall404／现pending406；reopened区间 loading94,212，但 beforeInstall／pending均411。因此大量空捕获确实越过现idle资格，不能把约十万轮都归为安装前或说现gate已经覆盖。far的27轮含相机与查询、其中22空包，也不作为纯稳态窗口。

#### 页与scene内持有

- loaded／reopened／far均仅1个model page、busy1／lease1、storage容量32,768B，V3 pendingRetire0；没有观察到64页池或1MiB页上限的大量物化，不能把页预算列为本次大内存根因。
- scene资源数718／697／779；buffer目录均470，其中466项initial引用cap合计3,234,696B、shadow0。实际已创建GPU buffer后备只有49／49／66个，API字节1,761,600／1,761,600／1,901,568B，不能把470×10个slot作物理库存。pendingMip引用cap约4.21MB，仅是当前目录引用，不冒全部heap。
- scene内图像后备80,770,048／77,304,832／93,784,576B为最大项；有效几何9,310,848／5,868,288／12,943,296B，退休几何7,284,096／11,072／11,230,400B，staging121,152／404,928／205,632B。重开后的目录只见新owner2，未见旧owner1残留；各phase submitted／completed为6／5、9／8、14／13，退休项仍有真实未完成flight，不能直接判泄漏。
- PRE2页内几何的逻辑字节为4,135,464／3,192／6,259,968B，说明时点与可见效果变化；这些逻辑数不再加到上述API后备总量。

#### 固定235,216,256B的直接分类

`snapshots-diag-r0/empty.api.jsonl` 的19个期末申请代在四phase中维持固定scene外合计：

| raw分类 | API字节 | 当前源码映射与使用边界 |
|---|---:|---|
| 3张1280×800、samples8的窗口图像（format37两张、125一张） | 102,236,160 | `GPUSwapChain.SetupRenderPass` 先Construct swapchain pass，随后CreateColor／CreateDepth；`swapchain.renderpass` 声明一张有效颜色图，另两张由 `gpu_swap_chain_vulkan.go:120-174` 建立。它们是旧swapchain/renderpass附件申请，不是V3场景MSAA质量设置 |
| 3张4096×4096、format124／samples1深度图 | 100,663,296 | `engine/host.go:282` 无条件SetupLightMaterials，`light.go:120-133` 载light_depth／csm1／csm2；三份pass各自D16深度附件。此次Drawings0，未进入这些legacy光深pass的实际draw，不能把它们当V3已消费的动态阴影 |
| 两组1280×800、format97＋76、samples1图像 | 22,937,600 | 与 `transparent.renderpass`／`ui_transparent.renderpass` 的R16G16B16A16／R16 OIT附件一致；日志未记录pass名称，不能仅凭同构extent／format给每个句柄强定具体pass名。此次Drawings无提交，不能据此认作V3实际OIT |
| 一对1280×800、format37／125、samples1颜色／深度 | 9,175,040 | 与ui_opaque颜色／深度声明一致；同类声明须按源码资格理解，不从尺寸猜当前帧已读写。V3最终scene输出在 `scene_ui.vk.go:176-232` 直接blit到swapchain Images，不经这些legacy附件 |
| 64×64两张7mip fallback图像 | 171,008 | `gpu_application_instance.go:113-122` 的fallback square／cube shadow cache；不等于实际有shadow绘制 |
| 三个10880B HostVisible global UBO＋两个小型GPU几何buffer | 33,152 | 32,640＋512B；global UBO在ReadyFrame仍更新，但V3使用独立scene uniform，不能把FW更新冒shader实际消费 |

以上表严格相加为235,216,256B。`Drawings.RenderWithThreads` 在无组时直接返回；本次无legacy Drawings，V3走独立scene packet与FinishSceneFrame，故这些默认pass私有附件存在明确“提前建立但此会话未走其draw消费者”的事实。**真实swapchain Images、acquire／fence／present链仍被V3使用，不能连同默认附件一起删除。** 若要按scene-only／首用推迟这些默认资源，需要FW提供能力或改其初始化，当前第三方只读，不能由本轮越界实施；也没有证据说释放这些DeviceLocal申请就会等量降低Windows Private。

本诊断自身16MiB事件编码区已在empty前建立；loaded／reopened／far诊断请求区间分别约184／194／145ms，beforeDiag到afterProfile的TotalAlloc增量约113／60／83MB还含正常帧与查询／序列化，不能当工具独占或产品驻留。raw WinPrivate四点486,141,952／1,318,813,696／1,512,570,880／1,450,119,168B与Go时点继续分账，不从差额补出driver量。PID310976在原采样结果中processRunning=true；之后根[核精确EXE停止／WaitForExit](../tmp/r86al-residency-20261103/diag-r0-stop-cleanup.json)，仅清ownbase60,657,685B，当前无本轮runtime保留。B未run／stop或改冻结工具。
