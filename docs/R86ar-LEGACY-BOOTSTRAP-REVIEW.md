# R86ar：legacy 初始化源审与单资产优化计划

2026-11-03。唯一当前阶段仍见[施工计划](CONSTRUCTION-PLAN.md#当前状态)。本轮基线为 `17b2c2a5fad7f8d843cb2cfc73926b4595569397`，独立分支为 `codex/r86ar-legacy-bootstrap`。本文先记录源码审查和根审定的最小实施范围，不把源审结论记为运行验收或整体内存目标完成。

## 结论与本轮授权

现有 `nativehost.Options` 和 FW 公开初始化参数没有关闭整组 legacy 附件的开关，但项目自带资产有一处独立可改候选：`swapchain.renderpass` 首附件声明会创建一张 pass 私有颜色图，真实 swapchain framebuffer 却固定绑定独立的 `SwapChain.Color`。仅移除前者的自建图元数据，可以沿现有路径免掉一张颜色 API 申请，不删 Vulkan 附件本体、不降低采样或场景覆盖。

根在本次源审后明确审定：只把 `internal/nativehost/stock/swapchain.renderpass` 的 `AttachmentDescriptions[0].Image` 改为 `{}`，其它 JSON 字段、三项附件、subpass 和 dependency 的原语义全部保留；不改 FW、host 代码、第三方指针、版本、规则或其它资产。不增加运行时资源登记、模式或防御层。预计仅少一张颜色 API 申请，具体字节及 Windows Private 变化未知。

实施与本计划放在同一个完整产品检查点；提交说明必须写明尚待根运行验收。子代理只核 JSON 解析、结构差异和暂存白名单，不运行 Go、CPU／race、构建、产品或清理；根随后集中验证真实 swapchain 呈现、新帧、编辑和小范围图像，不增加镜像实现测试。

## 来源与既有证据边界

V3 源码取本轮基线工作树。临时 worktree 未展开第三方，FW 只读引用主树 `third_party/kaiju/src`；本轮基线 gitlink 与实际只读 FW HEAD 同为 `7f68f14cca44633ca5b85c2193262bd2bedddab8`，没有修改第三方或指针。下列 FW 路径均相对此目录。

[R86al 的直接分类](R86al-RENDER-RESIDENCY-PLAN.md#固定235216256b的直接分类)与[限定验收](ACCEPTANCE-R86al-RENDER-PERF.md#r86al-before证据与分域)已记录 empty 至 far 固定 scene 外申请 `235,216,256B`、各 phase legacy Drawings 为 0。它是成功 `vk.AllocateMemory` 申请尚未返回 Free 的量，包含两张独立颜色后备和深度等附件；不等物理 resident、driver 库存或 Windows Private，不据此承诺等量 Private 下降。本轮不重复采集、不重挂旧证据来源。

## 公开入口与默认消费者

| 路径／源行 | 建立与消费者结论 |
|---|---|
| V3 `internal/nativehost/host_windows.go:18–23、47–50、221` | `Options` 只有标题、路径、窗口尺寸和回调；创建项目 `AssetDatabase` 后交 `host_container`，窗口与 GPU 初始化发生在首个应用帧前。没有 legacy／MSAA 开关。 |
| FW `engine/host_container/host_container.go:34–56`；`engine/host.go:254–284` | `InitializeRenderer` 无条件执行 `Window.InitializeGPU`、`SetupCaches`、`FontCache.Init` 和 `SetupLightMaterials`。`GPUApplication` 现有预初始化请求仅 descriptor indexing（`rendering/gpu_application.go:22–55、78–84`），不能代替附件策略。 |
| FW `rendering/gpu_application_instance.go:66–93`；`gpu_swap_chain_vulkan.go:120–169` | 先造真实 swapchain／views／renderpass，再单独 `CreateColor`、`CreateDepth`、`CreateFrameBuffer`、UBO 和 sync。两张独立颜色／深度后备的 samples 来自 `MaxUsableSampleCount()`；只改资产里的 Samples 不会关闭它们，还会造成兼容性差异。 |
| FW `rendering/font.go:386–407`；`material.go:137–156` | 四种 text 材质会立即编译所指 pass，牵出普通 transparent、ui_opaque、ui_transparent 的附件。它们的实际 draw 消费者是 legacy `Drawings`，不是 V3 水或模型透明材质。 |
| FW `rendering/light.go:112–136`；V3 三份 `stock/light_depth*.renderpass:1` | 三份光深材质立即建立各自 `4096×4096 D16` pass；`drawing.go:335–365` 只有存在 renderPassGroups 才进入 shadow 选择和绘制。改资产尺寸、复用名字或删附件会改变 legacy 阴影合同，本轮不采用。 |
| V3 `internal/nativehost/assets.go:11–12、24、26–29、59–70` | 项目嵌入的 stock 已是资产覆盖入口，Cache 优先于 stock；但它只提供资产内容。`PostWindowCreate` 目前为空，FW 对应 handle 也只声明 `ReadApplicationAsset`（`engine/assets/post_window_create_caller.go:9–11`），没有附件禁建能力。 |

## 单资产差异与创建闭合

目标资产目前只有一行；以下是 JSON 路径 `AttachmentDescriptions[0].Image` 的完整替换差异，实施时保留文件其它字节，不重排整份 JSON：

```diff
- "Image":{"MipLevels":1,"LayerCount":1,"Tiling":"Optimal","Filter":"","Usage":["TransientAttachmentBit","ColorAttachmentBit"],"MemoryProperty":["DeviceLocalBit"],"Aspect":["ColorBit"],"Access":null,"Clear":{"R":1,"G":1,"B":1,"A":0,"Depth":0,"Stencil":0}}
+ "Image":{}
```

不删除 `AttachmentDescriptions[0]`。颜色附件仍为 `<SwapChainFormat>`／`<SwapChainSamples>`，深度和 resolve 附件仍在原索引 1／2；所有 LoadOp、StoreOp、layout、color／depth／resolve 引用和 dependency 保持。

1. `GPUSwapChain.SetupRenderPass` 仍从该资产读入并编译构造（FW `rendering/gpu_swap_chain.go:164–180`）。`RenderPassData.Compile` 在检查 Image 前就无条件编译 Format、Samples、load／store 和 layout（`render_pass.go:214–224`），所以附件本体没有减少或改采样。`<SwapChainSamples>` 仍由 `vulkan_string_mappings.go:635–643` 解析为原设备采样数。
2. `Image={}` 的零值沿已有 `IsInvalid` 契约判断为“不自建图”（`render_pass.go:151–156`）；`NewRenderPass` 不把它加入私有 textures，`Recontstruct` 不调用对应 `CreateImage`／view／sampler（`vk_render_pass.go:438–449、481–529`）。其它两项 Image 原本就不自建图，故该 pass 的私有 textures 从一项变为空集；没有留下有效项后移产生索引问题。
3. `vk_render_pass.go:532–543、550–577` 仍依据三份附件本体和原 subpass 引用生成 Vulkan 描述；这里不读私有 Image 元数据。`imageViews` 因此从一项变零项，而此前已不足三项；`vk_render_pass.go:657–668` 对 `Name=swapchain` 明确允许没有私有 framebuffer。此处不能推广到普通 pass：普通 pass 缺 view 会报错或等候 ExistingImage。
4. 真 framebuffer 沿 `gpu_application_instance.go:76–84` 建立。`gpu_swap_chain_vulkan.go:211–222` 固定传入 `[g.Color.View, g.Depth.View, g.Images[i].View]`，并使用原 `g.renderPass`；没有任何一项引用该 pass 的私有 textures。提议不改变这三个 view 的建立、格式、samples、extent 或 framebuffer 数量。
5. 首 Image 原来没有 `Name`／`ExistingImage`，其自动资源键为 `renderPass-swapchain-0`（`vk_render_pass.go:444–448`）；改后也不引入 alias。`GPUSwapChain.SetupRenderPass` 仅把 pass 存入私有 `g.renderPass`，不加入 `renderPassCache`（`gpu_swap_chain.go:174–180`，对照 `material.go:146–156`）。本轮搜索 V3 stock 材质及 V3 `nativehost`／`render` 源码，没有材质指向 `swapchain.renderpass` 或引用该自动资源键；cache 中的 ExistingImage 查找也无法取得这个私有 pass。

## ImageClears、副作用与实际绘制链

`render_pass.go:229–237` 仅给有效 Image 追加 clear，所以本次该 pass 的 `ImageClears` 会从 1 项变为 0。`RenderPassDataCompiled.setClearColor` 在空集上返回 false（`render_pass.go:123–130`）；`SwapChain.SetClearColor` 仍保存原 clearColorOverride，只是不再改该私有 pass 的 clear 项（`gpu_swap_chain.go:54–74`）。这是已知内部元数据变化，不能声称 JSON 以外一切派生值都相同。

此副作用在当前 V3 路径没有绘制消费者：FW 对 `SwapChain.renderPass` 的引用只涉及赋值、clear、framebuffer 创建和关闭销毁，没有把它作为 Drawings 或材质 pass 发布；通用 Draw 路径才会读取 `ImageClears` 并 begin pass（`gpu_device_drawing_vulkan.go:133–150`）。旧诊断的 Drawings0 另有运行证据，源码 `drawing.go:339–341` 对空组直接返回。

V3 的 `internal/render/frame.go:241` 提交独立 SceneFramePacket／PresentTarget；`resources.go:100–116` 建立自己的 RGBA8／D16 target。FW `engine/render_frame.go:183–229` 仍按 Ready／Scene draw／legacy Drawings／Finish／SwapBuffers 完整推进。`scene_ui.vk.go:196–217` 直接向已 acquire 的真实 `SwapChain.Images[index]` blit 或失败清屏，不读取该私有 pass 的 ImageClears、textures 或 framebuffer。结论限定当前 V3 真实场景路径，不推广为任意未来 FW 调用的 clear 行为保证。

## 销毁、重建与必须保留的链

| 边界 | 源码闭合与本轮保持项 |
|---|---|
| 私有 pass 关闭 | `rendering/gpu_application_instance.go:168–169` 先 Destroy 该 pass，再 Destroy swapchain。`vk_render_pass.go:672–684` 销 pass handle／私有 Buffer，并遍历私有 textures Free；改后空集不再申请或释放该颜色后备。 |
| 真 framebuffer／swapchain 关闭 | `gpu_swap_chain.go:82–87` 继续释放独立 Color／Depth；`gpu_swap_chain_vulkan.go:176–204` 继续销 semaphore、fence、真实 framebuffer、swapchain views 与 swapchain。没有把它们当无消费者资源删除。 |
| 重建前真实 flight | `gpu_device.go:55–64` 仍等待旧 render、完成旧 scene flights、刷新 surface。`gpu_swap_chain_vulkan.go:23–25` 复制旧链并按原路延后销毁；`gpu_swap_chain.go:36–43` 保留原 renderPass 指针和 clearColorOverride。 |
| 重建真实后备 | `gpu_logical_device_vulkan.go:215–244` 沿原流程重建 swapchain views、独立 Color／Depth、固定三 view 的 framebuffer、UBO 与 sync；没有重新读取资产，也不需要该私有颜色图。`246–258` 仅重构缓存中的其它 pass，本轮不改变其排序、共享图或生命周期。 |
| acquire／present | `gpu_device_vulkan.go:370–397` 的 fence／旧 flight 完成／AcquireNextImage，以及 `330–352` 的 QueuePresent 和 out-of-date 重建保持；真实 swapchain 图片仍被 V3 FinishSceneFrame 使用。 |

## GUI、可见效果与后续最小边界

现有 GUI 使用 Win32 原生菜单／窗口：`internal/nativehost/ui_windows.go:302–320、365–391` 通过 user32 创建菜单、安装窗口回调和派发命令；没有用 FW text／UI pass 画菜单。V3 水使用自己的 scene pipeline、target、纹理和 alpha／additive 混合（`internal/render/water_material.go:15–39、52–61、81–95`）；普通模型的透明 descriptor 也来自 V3 材质链（`model_material.go:24–55`）。本轮不改这些材质、覆盖、预算或编辑调度，源码没有发现依赖该私有颜色图的可见消费者；真实图像与编辑性能仍须由根验证，不从源码直接宣布无退化。

其余 legacy 大项没有现成安全禁建参数。若以后单独授权，所需最小 FW 能力应落在现有建立点：允许 `GPUApplicationInstance.Initialize` 在完整保留 swapchain images／views／sync 与 scene 提交的前提下不创建 legacy Color／Depth／framebuffer；允许 `Host.InitializeRenderer` 对当前应用不预热 `FontCache.Init` 和 `SetupLightMaterials`。这只是能力建议，当前没有实现授权，也不建议先造统一资源登记、用缩尺寸／改名字别名代替语义隔离，或改第三方指针来绕过边界。

## 子代理检查与根运行验收

本次先写入本计划，再完成上述精确对象替换。PowerShell 解析前后 JSON 并核对落盘内容，结果为 `jsonParsed=true`、`attachments=3`、`imageEmpty=true`、`otherStructurePreserved=true`、`otherTextPreserved=true`：比较前只把旧对象的该路径替换为空对象，结构相同；把新原文的唯一空 Image 反向替回旧完整对象，文本也与替换前相同。只有 `AttachmentDescriptions[0].Image` 改变，没有重排 JSON 或改换行。暂存白名单只有本文与这一项资产。无 Go／gofmt／CPU／race／构建／产品运行／清理，不读取或 stat `config.json`，不计算文件 hash。

根随后使用现成构建、真实启动、swapchain 呈现／新帧、同输入编辑和小范围图像机制验收，核冷开与必要重建无错误，可见水／透明材质及编辑结果保持。收益只按实际来源分别记录 API 申请、加载时长和 Windows Private；不能用少一张申请推算 Private，也不能把本单资产通过表述为固定 `235,216,256B` 全部释放或加载／稳态／编辑总目标完成。本检查点提交时尚未进行上述根运行验收。
