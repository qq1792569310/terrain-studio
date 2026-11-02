# R86au：V3 仅场景初始化能力提案

2026-11-03。本文是说明性方案，候选补丁仅供审阅，未应用、编译或运行。V3 来源为本 worktree 基线 `9d5ec43`；FW 仅只读主树 `third_party/kaiju/src`，固定 `7f68f14cca44633ca5b85c2193262bd2bedddab8`。全局进度仍见[施工计划](CONSTRUCTION-PLAN.md#当前状态)，不以本文建立第二份状态。需求依据为 [R86ar 源审](R86ar-LEGACY-BOOTSTRAP-REVIEW.md)和 [R86al 驻留计划](R86al-RENDER-RESIDENCY-PLAN.md#固定235216256b的直接分类)。

## 最小边界与默认行为

采用 V3 在 `host_container.New` 后、`container.Run` 前显式调用 `Host.RequestSceneOnlyRendering()` 的单项预初始化请求；不扩 `nativehost.Options`，不增加第二宿主、缓存、registry、环境开关或模式框架。未请求的 Host／GPUApplication 均为零值 false，保持原字体、光深材质、Color／Depth／Framebuffer 的建立顺序和行为。请求只允许 GPU 初始化前，由现有窗口 owner 启动链调用，不提供运行中切换。新增请求仅保留 GPU／instance 已初始化时拒绝的时机合同和现有 `renderConfigMutex`，不增加无当前触发路径的 `host==nil`／`g==nil` 接收者防御。

**保留 `SetupRenderPass` 及其销毁路径。** 当前 V3 `internal/nativehost/stock/swapchain.renderpass:1` 的三个 Image 均不具备有效自建图声明；R86ar 只把首 Image 改为 `{}`，其余两项原本无有效 Mip／Layer。`rendering/gpu_swap_chain.go:164–180` 仍构造三附件的廉价 pass 元数据／handle，`vk_render_pass.go:657–668` 明确允许 swapchain pass 无私有 framebuffer。这避免新增 nil 销毁分支，也不再申请此前重复私有颜色图。此结论依赖 **V3 当前 stock**；本能力不承诺任意调用方的自定义 swapchain 资产都无私有图。

只关闭两组没有当前消费者的预建资源：

- 初建与每次有效重建中的独立 legacy `Color`、`Depth`、`FrameBuffers`；不改变真实 swapchain Images 的格式、采样、尺寸或用途。
- `FontCache.Init` 和 `SetupLightMaterials` 预热所牵出的 legacy text／OIT／UI 附件与三份 4096² D16 光深 pass；保留各 Cache 的构造和 `SetupCaches`，不缩影子尺寸、不改资产别名、不替换水或透明材质。

## 可审阅的最小白名单

下列 FW 路径均相对上述只读 `src/`；源行是未改固定来源。

| 候选文件／源行 | 所需变动 |
|---|---|
| `engine/host.go:121、227–285` | 新增预初始化请求位和 `RequestSceneOnlyRendering`；沿现 `renderConfigMutex` 保存／读取，GPU 初始化前转交 GPUApplication；仅把 `FontCache.Init`／`SetupLightMaterials` 放在未请求分支。Shader／Texture／Mesh／Font／Material Cache 构造、`SetupCaches` 和窗口回调继续。 |
| `rendering/gpu_application.go:22–55、78–84` | 仿现 descriptor indexing 请求的时机约束保存一个布尔值；已有 instance 时拒绝，默认不请求。 |
| `rendering/gpu_application_instance.go:19–24、44–103` | 初始化时把请求复制为 instance 生命周期内固定的 `sceneOnly`；只包围 `CreateColor`／`CreateDepth`／`CreateFrameBuffer`，保 `CreateSwapChain`／views／`SetupRenderPass`／global UBO／descriptor pool／sync／command recorder。`Destroy:126–175` 不改。 |
| `rendering/gpu_logical_device_vulkan.go:215–259` | 有效重建同样按 `inst.sceneOnly` 跳过上述三项；仍重建 Images／views／UBO／sync，并保原缓存 pass 重建顺序。请求不存入会被 CopyAndReset 清零的 swapchain。 |
| V3 `internal/nativehost/host_windows.go:48–51、74–84、221` | 在既有关闭 defer 安装后、`container.Run` 前明确请求；失败沿已有关闭路径返回。Options 和其它应用不受影响。 |

候选总计四个 FW 文件和一个 V3 调用点；无需改 `GPUSwapChain`、`FrameReady`／`ReadyFrame`、scene submission、failure clear、present 或销毁实现。FW 里实际函数名是 `ReadyFrame`，没有另一个 `FrameReady` 入口。

## 真实链闭合与保留项

| 边界 | 当前源码事实与候选处理 |
|---|---|
| 空窗口、未装 scene、缺包 | `engine/render_frame.go:160–165` 在捕获失败或无包且 Drawings0 时早返，尚未 acquire；不为优化新造空场景帧，也不把无包冒新 revision。V3 `bootstrapOwnerSwapchain`（`host_windows.go:245–262`）即使尚未装 scene 也可请求重建，故重建门不可漏。 |
| `ReadyFrame` 与 `SwapBuffers` | `gpu_device_vulkan.go:370–428` 按真实 Images／flight 等 fence、完成旧 flight、acquire、更新 UBO、beginSceneFrame；`platform/windowing/window.go:244–265` 转 `SwapFrame`；`gpu_device_vulkan.go:307–352` 仍 SubmitForPresent／QueuePresent。全 `rendering`／`engine`／`platform/windowing` Go 引用中，`FrameBuffers` 仅在声明、创建、销毁处出现，没有上述索引消费者。 |
| fallback／UBO／目录 | `gpu_application_instance.go:108–123` 的 `SetupCaches` 与 square／cube fallback、ProcessPending 全保；`gpu_device.go:190–207` 的 UBO 按 Images 申请，ReadyFrame 仍更新。`scene_resources.go:134–152` 的 `NewSceneResourceOwner` 只要求有效 logical device，目录懒建；scene 独立 target／pipeline／bindings／command／lease 链不依赖 Font 或光深材质预热。 |
| 场景输出 | V3 `resources.go:100–116` 建自有 RGBA8／D16 target，`frame.go:241` 提交 PresentTarget；FW `scene_ui.vk.go:196–217` 直接对已 acquire 的 `SwapChain.Images[index]` blit／transition，不使用 Color、Depth、FrameBuffers 或 swapchain pass。 |
| 已 acquire 后录制失败 | `engine/render_frame.go:194–218` 取消录制后调用／重试 `FinishSceneFrame`；`scene_submission.vk.go:411` 保恢复 frame ready，`scene_ui.vk.go:175–222` 在无输出时直接 `CmdClearColorImage` 黑色并入队，随后原 SwapFrame 提交消费 acquire semaphore。再失败沿 `FailSceneFrame`（`scene_submission.vk.go:422–424`）阻止下次 acquire；不删此路。 |
| `SetClearColor` | `gpu_swap_chain.go:54–74` 保 override，并继续向保留的 pass 传值；当前 stock 没有有效 ImageClears，R86ar 已记录这一元数据边界。V3 scene 的正常底色来自其自有 target，故障清屏原本固定黑色；本提案不把 override 宣称为故障清屏颜色。 |
| out-of-date／resize／最小化 | `gpu_device_vulkan.go:345–347、405–407` 沿原重建；`gpu_device.go:55–64` 先等 render／完成真实旧 flight；`gpu_swap_chain_vulkan.go:22–25`、`gpu_swap_chain.go:36–43` 保旧链退休与 pass／clear。候选 instance 位跨这些重建保持，零 extent 返回、旧 UBO处理及 sync 不变。 |
| close／零附件释放 | `gpu_application_instance.go:126–175` 的 wait／shutdownM10B／scene flight／pass／swapchain／device 顺序保留。`gpu_swap_chain.go:82–87` 仍调用 FreeTexture，`gpu_logical_device_vulkan.go:190–212` 逐句柄检查使零 Color／Depth 无需新分支；`gpu_swap_chain_vulkan.go:191–208` 自然遍历空 FrameBuffers。partial init 失败与原关闭前置仍是实跑边界，本文不宣称普遍修好旧失败清理。 |

## 水、透明与影子材质的消费者

V3 GUI 是 Win32 菜单／窗口（`internal/nativehost/ui_windows.go:302–320、365–391`），当前应用没有 `FontCache`／`MaterialCache`／`SetupLightMaterials` 调用，也没有向 Host.Drawings 加绘制；FW `drawing.go:335–341` 在空组时直接返回，不进入后续 CSM 选择。该事实与 R86al 四 phase Drawings0 相互支撑，不能据此推广未来所有应用。

水通过 `water_material.go:15–39、52–61、81–115` 创建独立 SceneGraphicsPipeline／bindings／run，包含自身 alpha／additive 和 binding7 局部灯；普通模型透明度由 `model_material.go:24–55` 形成 descriptor 并进入原 scene 排序绘制链。地表／固定对象影子用 `resources.go:161–182` 的 shade pipeline 与 `frame.go:105–134` 的 shade／GroundImageShadow runs；它们使用 V3 纹理与 target，不读取 legacy 三份 CSM。候选没有改这些源或 scene 资源创建接口；“不改变可见水、透明、影子”仍须真实图像／新帧验收，不从消费者闭合直接宣布通过。

## 后续实跑需验与未知风险

1. 未请求的既有 FW Host 继续原建立路径；V3 请求必须在首 GPU instance 前到达。核 API 成功申请的分类变化，不把没有 draw 当作没有申请。
2. V3 空窗口等待、首次开图、重开、新帧；resize、最小化恢复、acquire／present out-of-date、无包和录制失败恢复、正常关闭与初始化失败关闭。核无 framebuffer 索引错误、acquire semaphore 不遗留、旧 flight／lease 与新 owner 退休保持。
3. 用现成根验收入口核水、模型透明、地表与对象影子、局部灯的小范围图像，以及 HTTP 编辑／Undo 的同身份新帧；不新建通用框架或扩大整仓矩阵。
4. 分别记录加载／重开／稳态、实际 API 申请和 Windows Private。R86al 的 `235,216,256B` 是当时成功申请尚未 Free 的量；R86ar 已去一张重复图，本提案又保 fallback／UBO／pass，因此既不是再省全额 235MB，也不承诺等量 Private 或物理 resident 下降。

未知风险集中在未运行的驱动／swapchain重建组合、partial init 关闭，以及将来新增 legacy UI／Drawings／字体消费者。请求不实现懒加载或运行时补建；出现这类消费者时须重新审初始化合同，不能继续靠当前 Drawings0 假设。自定义或覆盖后的 swapchain 资产若重新带有效 Image，保留 SetupRenderPass 仍会申请它；不为此额外增加 registry、扫描器或防御层。

## 授权与本次交付清单

[AGENTS](../AGENTS.md#数据运行与产物) 的条款原文为“Kaiju/libs gitlink 由根固定；owner 不改第三方工作树、依赖指针或 `.gitmodules`。”

这是根与 owner 的分工约束，条款并未明说每次集成都须新增用户审批。当前仍无本批实施授权；后续须根审定具体白名单，再由根在其持有的独立 checkout 串行集成候选并固定 pin。本交付不授 owner 修改第三方，owner 始终不应用补丁或写入第三方工作树。

清单包含本文自身，只有两项：

| 文件 | 交付性质 |
|---|---|
| `docs/R86au-SCENE-ONLY-PROPOSAL.md` | 本文；唯一跟踪／提交的说明性文档。 |
| `tmp/r86au-framework-proposal/scene-only-candidate.patch` | ignored 候选文本，6135B；含四个 FW 文件与一个 V3 调用点的差异，仅供根归档和人工评审，未应用。 |

本 worktree 自有临时预算 64MiB；本次只生成上述小型候选文本。检查仅为固定源调用／消费者与候选文本人工核对、文档 diff 和暂存白名单；不运行 patch 检查、Go／gofmt、CPU／race、构建、产品、性能采样或清理，不读／stat `config.json`，不算文件 hash，不改版本／第三方／gitlink／`.gitmodules`，不 push／tag。候选尚未获得可运行或内存收益验收。
