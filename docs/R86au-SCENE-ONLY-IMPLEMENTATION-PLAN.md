# R86au：V3 仅场景初始化实施计划

2026-11-03。基线dbae6025d2f2c7d4cb9953d918ec490968e97069；现有实际EXE仍9d5，宏观性能目标未达。[提案](R86au-SCENE-ONLY-PROPOSAL.md)及[已归档候选](../tmp/r86as-publication-perf-20261103/lanes/r86au/scene-only-candidate.patch)冻结；根已审定下列写集，先合本计划再应用。实施／验证阶段只维护在[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 写集与集成

归档候选为四FW源码＋一个V3调用点；本批另纳入构建入口唯一FW pin常量，共六处源码写集。FW路径相对根所持独立checkout的src，不写主树第三方工作树。

| 文件 | 最小变动 |
|---|---|
| FW engine/host.go | Host预初始化请求位／RequestSceneOnlyRendering；沿原renderConfigMutex，向GPUApplication转交；仅请求时跳FontCache.Init与SetupLightMaterials预热 |
| FW rendering/gpu_application.go | 同名预初始化请求，已有instance则拒绝，默认false |
| FW rendering/gpu_application_instance.go | 初始化复制为生命周期固定sceneOnly；只按该位跳CreateColor／CreateDepth／CreateFrameBuffer |
| FW rendering/gpu_logical_device_vulkan.go | 有效重建沿同一instance位跳上述三项，其余重建与旧链退休保持 |
| V3 internal/nativehost/host_windows.go | 既有关闭defer安装后、container.Run前显式请求，错误沿原关闭路径返回 |
| V3 scripts/build.ps1:111 | B仅同步唯一FW SHA常量为根实际提交号，libs14ec及其余构建守卫保持 |

根在其持有的tmp/wt/r86au-framework串行集成四FW文件并固定既有FW pin，原pin7f68f14；新pin按实际提交记录交B同步常量，不预填。V3调用点及build pin由分派owner按同批白名单实施，owner一律不写第三方／依赖指针。除根必要pin集成外，不扩源码、Options、环境开关、模式框架、资产／shader／SPV或版本；C本检查点只四文档。

## 请求与消费者合同

Host.RequestSceneOnlyRendering() error仅由现窗口owner在GPU初始化前调用；GPUApplication同名入口在已有instance时拒绝。未请求默认false，旧FW初始化顺序／行为原样；请求不在运行中切换、不懒补建，不把资格存进CopyAndReset会清的swapchain。

保留cache构造／SetupCaches、廉价SetupRenderPass、真实swapchain Images／views／acquire／present／sync／command recorder、global UBO／descriptor pool、fallback与完整Scene提交链。初建及有效重建只省独立legacy Color／Depth／FrameBuffers和字体／旧光深材质预热，原销毁／flight／lease／故障清屏链不改。

当前V3无Host.Drawings／字体消费者，当前stock无有效私有Image；不推广到任意覆盖资产或未来legacy消费者，出现新消费者须重审资格。水、模型透明、地表／对象阴影与局部灯仍走原Scene资源和target，不以省预热缩效果／采样；作者、Key、编辑／历史／Save合同保持。

## 根集中最小验证

复用既有构建、API申请分类、HTTP与图像入口，仅作本轮定向实跑，不造录制／通用审计或测试框架。

| 层级 | 必做范围与证据 |
|---|---|
| 构建／申请 | 按实际V3 source及新FW pin构建；分类记录成功AllocateMemory的AllocationSize及Free返回量，对照旧源，不把它当物理resident／driver库存／Private，也不预填235MB全省 |
| 场景 | 空窗／未装scene、首次开图及重开，核当前Doc／Scene的新帧；同场cold／远景图像核水／透明／地表对象阴影等整体观感，不冒逐像素或原机配对 |
| 宿主生命周期 | resize、最小化恢复、正常关闭；保真实swapchain／旧flight退休与无包不冒新帧，记录实际动作、完成身份、错误及停止结果 |
| 作者功能 | 现HTTP四动作stamp／Undo，同局部输入、9点变化／Undo49×7B恢复和新帧，原图Save0；功能／单次时延不冒完整编辑性能通过 |

已acquire后录制失败、故障清屏／present和partial-init关闭的既有源码链保持；未实际触发的驱动／失败组合如实列未测，不强制造完整失败注入或partial-init矩阵。不扩全仓／FW全套／FPS大矩阵／Save／Redo／Recover／KKWE。默认未请求路径保源码原样，不把V3实跑冒其它应用全覆盖。

## 检查点与预算

先独立保存计划／最小合同并由根合入，之后完整实现另存待验检查点；修复与真实验收再按实际来源独立保存，根串行集成。沿既有full-off与TEST目录记录实际工具／source／pin／环境；性能与产品只由根统一执行，不调GC策略或降低硬预算换成功。

tmp/r86au-scene-only-20261103上限128MiB，本文档wt自有tmp上限64MiB，仅元数据／工具／日志；EXE／冻结产物与build work沿bin/0.17.52既有新source槽规则。原图只读Save0，config任何读／stat／写与文件hash禁，旧暂停wt／原nul／既有受阻目录不动；本检查点不Go／产品／采样／清理／派生。
