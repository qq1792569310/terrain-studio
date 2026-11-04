# R99 动态UBR局部受光一致性计划

2026-11-04，基线`ab9fc3c3e2b302475f9f1d3cc387cfa251e5ef14`。根已审定V3静／动态UBR一致性政策与八件完整设计；本提交仅计划／合同，待根FF至B后完整实施与集中验收。未产品／Go，实际正式仍4891fa9／0.17.52、FW7bcb／libs14ec、PID300620／原图Save0保持；阶段只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 可达性与政策边界

沿[R98逐类源审](../tmp/r98-ground-receivers-20261104/lanes/b-design-r0/proposal-r0.md)和[producer结论](../tmp/r98-ground-receivers-20261104/lanes/c-producer-r0/producer-r0.md)，动态UBR与LocalLights可经既有真实冷表／当前pose进入同一ModelFrameInput，无新producer或观察面。[B完整设计](../tmp/r99-dynamic-uber-light-20261104/lanes/b-design-r0/proposal-r0.md)保各自覆盖并统一归chunk公式，本批只使动态`GroundSplatUber`接入现Terrain受光政策。

work72 R01将SPL／FPT／UBR一揽子授原生受光的前提过宽；本批不是证明该旧结论。CTerrain UBR逐记录灯状态C14仍未闭，跨chunk不强拆是明确V3近似；SPL／FPT含水上分支保持既有DNC／无局部灯政策，不反向称其原机必然Unshaded。

## 接入合同

1. 仅GroundSplatUber以本次动态mesh实际裁剪覆盖cell范围的中心，采用与static image同一归chunk公式；私有mesh保存算得的lightChunk，append调用现terrainLightWorld后保Atlas。不改各自mesh／nx／UV：static与dynamic原覆盖算法不同，同一输入矩形跨chunk边界不承必同灯；不取未裁剪中心或任一角块，不切多run。地图外空网格沿原跳过。
2. 保R97同chunk一次max排名、Terrain截断副本及前缀冻结，额度仍8减Terrain DNC方向灯数；不改Unit水面分域、评分／行序／衰减／采样点或全局LightingEnabled门，无灯／关闭保原零灯行为。
3. 只装原run局部灯字段，保Atlas、+1高度偏移、一run、原出生／层顺序、混合／alpha与原页生命周期。SPL／FPT及水上方块不接新字段，不改其+2／pass／UV；不加跨块重排或新批次。
4. 当前冻结灯表／frame页与旧packet／flight沿原接纳和退休，CP／恢复保持原链；无producer／API／shader／SPV／ABI／FW／版本／GC／时钟／作者变化，不造缓存或恢复框架。

## 精确八件白名单

| owner／范围 | 文件 |
|---|---|
| B一产品 | `internal/render/ground_splat.go` |
| B三测试 | `internal/render/ground_splat_r84_test.go`、`internal/render/water_slots_r97_gpu_test.go`、新`internal/render/ground_splat_light_r99_gpu_test.go` |
| C四文档 | 本计划、`docs/CONSTRUCTION-PLAN.md`顶部、`docs/INTERFACES.md`receiver窄合同、`docs/RENDER-BEHAVIOR.md`动态UBR政策段 |

既有r97GPUCapture仅末尾增`splats ...v3.GroundSplat`送同一Prepare；仅无Water的场景不传Water／查WaterSampleHash，旧有水caller的Water及全部身份／完成严格门保持。不复制capture框架、不改旧oracle／gold。A独立DNC mode1源审不并入产品。

根审定后完整实现与计划组成第一待验检查点，修复／限定验收另存；旧报告／oracle／gold不回写。

## 限定中央验收

根集中`./internal/render`三完整CPU父：新`TestR99DynamicUberSplatLocalLightPolicy`，旧`TestR84GroundSplatMeshAtlasDrawAndValidation`、`TestR89WaterGroundSplatQuadAndPass`。核裁剪／旋转跨chunk／图外空记录、静动态覆盖差异反例、Terrain2／Unit1时六灯、Atlas／alpha／加性／出生序／一页及旧packet冻结；SPL／FPT同Layer与水上仍零新增局部灯，不扩大矩阵。

唯一GPU父`TestR99DynamicUberSplatLocalLightGPU`沿R98已验无app配置加载入口，一个host／同gpuView、Lighting=true／fogoff／hour12，9×9绿色地表(20,180,30,255)，白贴图／白Tint／Alpha1／非加性，无Objects／Water／额外影子。三分离区：静UBR Min=(256,-64)／Size=(128,128)，动态UBR Center=(0,0)／Half64，SPL负控Center=(-320,0)／Half64，后两Axis=(1,0)、Atlas分别(0,0,1,1)／(.25,.5,.5,.25)。

Terrain Ambient=(.25,.25,.25)、DNC方向项0；off的LocalLights=nil，on只经Prepare加入Vector=(0,-1,0)、Diffuse=(0,.5,0)、Intensity1方向灯，不Apply或改作者。[事前expected](../tmp/r99-dynamic-uber-light-20261104/lanes/b-design-r0/gpu-expected-r0.json)：off三块均(64,64,64,255)，on静／动态UBR均(64,191,64,255)、SPL仍(64,64,64,255)，每通道±2；绿色底色不能替代白块漏画。输入view的静／动／SPL ROI分别(floor(3W/16),H/2)、(W/2,H/2)、(floor(13W/16),H/2)，各5×5远离边沿，不从got找色／调阈值。

两帧Doc／Scene／rev1／相机／环境／模拟保持，新sample／token／submission递增、completed＋presented回执齐；输出`bin/0.17.52/acceptance/r99-dynamic-uber-light-r0/{lights-off.png,lights-on.png,actual-r0.json}`。GPU只承receiver与SPL负控，不冒水上FPT实际覆盖／native像素；不挂逐上传读回observer、不添TransferSource／采样buffer、不跑大R5。

根一次正式构建、原图只读6146摆放／正常相机／一张完成新PNG／Save0；不因正常图无错冒原机逐记录受光已证。无race／全仓／性能／新增编辑Save冷开矩阵，产品来源按实际构建记录，维护HEAD不替换EXE。

根round `tmp/r99-dynamic-uber-light-20261104`≤128MiB、owner scratch各≤16MiB；沿R98完整22项／off、r76实际TEST telemetry、GOENV实际空、GOWORK／GOTELEMETRY off，不设GC变量。审定后B四Go唯一格式／actual env与根中央CPU／GPU／产品各用指定新GoWork槽；C不Go。旧6处拒绝残留／暂停wt／nul保持，config任何访问／文件hash／原PE与客户端取证／派生／自行清理禁止；D041异步新事实不作本模块前置，整体目标继续。
