# R97 水面局部灯独立八槽计划

2026-11-04，基线`dc2365a3a538079603c38a27fe63878217572302`。根已审定完整设计及八件范围；本检查点保存计划／现行合同，待根FF至B后授权整批实施，尚未产品／Go，不预填CPU／GPU通过。实际正式仍c280345976494a9d33326e001609655028cbe9ec／0.17.52、FW7bcb／libs14ec，PID319544及原图Save0保持；阶段只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 已证路径与政策边界

当前`newLocalLightFrame`分别算Unit／Terrain剩额，但chunk只按Terrain选灯，水面shader却累加Unit DNC；两域方向灯数不等且局部灯充足时会多用或少用八槽额度。WorldEditData可给TerrainLights／UnitLights独立DNC源，各自LITE／KLAV采样无等长约束；合法2／1或1／2可达，见[只读源审](../tmp/r97-render-resource-light-20261104/lanes/c-water-policy-r0/proposal-r0.md)。这不代表当前原图已触发不等计数。

已查现研究索引与相关水draw叶，M39仍未闭合：原生水面绘制前按chunk设灯不证明DNC组选组。本批保水面Unit、地表／崖坡Terrain，只把各自局部额度统一为8减自身DNC方向灯数，是明确V3政策变化；封存[R89d §4 D1](R89d-LIGHT-COVERAGE-PLAN.md)与旧报告／oracle保持形成时事实。不改法线、衰减、光色、DNC producer或原机组选组。

## 完整行与冻结合同

1. 同一chunk仍在原起始角点XY／盒高中值、原评分与稳定行序下只排名一次，保存`max(unit,terrain)`额度内最多八索引。Terrain入口返回按自身额度截断的值副本，清超额packed位以保原Terrain push正文；water取Unit额度前缀，不能从已截短Terrain行冒额外灯存在。模型object原Unit选择保持。
2. chunk行首次即写完整较大前缀，仍16B／八索引；行缓存只存低位地址，每receiver各拼高位count。Terrain／cliff保原入口和前缀，water走自己的私有入口；同chunk共享行址且独立count，不增加shader／SPV／push ABI或第二排名器。
3. 同modelFrame行只append，先Terrain／先water／后续capture均不重写旧行或上传前缀；新sample有自己的缓存。保样本revision、PerFlight、16384行上限及原满行行为。无灯／全局LightingEnabled=false保原无灯表上传；有记录但零额度的原上传行为不另改。
4. 水型Lighting=false保原两个push字段为0且水面不请求行；任一域零额度只使该receiver的word为0，不锁死另一域。每域DNC加局部灯均不超过八，水面新增或减少的实际贡献由限定GPU承证。

## 精确八件白名单

| owner／范围 | 文件 |
|---|---|
| B两产品 | `internal/render/local_light.go`、`internal/render/water_material.go` |
| B两测试 | `internal/render/local_light_r89d_test.go`、新`internal/render/water_slots_r97_gpu_test.go` |
| C四文档 | 本计划、`docs/CONSTRUCTION-PLAN.md`顶部、`docs/INTERFACES.md`窄合同、`docs/RENDER-BEHAVIOR.md`当前普通水能力行 |

不改FW／producer／公共DTO／ABI／版本／pins／作者／编辑保存／时钟／材质排序；无新框架、buffer用途或TransferSource。根审定后B完整实现与本计划形成第一待验检查点，修复／限定验收另存，计划本身不是产品通过。

## 最小中央验证

根集中`./internal/render`三完整CPU父：新`TestR97WaterLocalLightBudgetsAndFrozenRows`，旧`TestR89dCliffLocalLightRowsMatchTerrain`、`TestR89dWaterLocalLightByLighting`。固定灯序0..7，核两域6／7及反向、双请求顺序、旧Terrain packed、同capture／追加chunk／再次capture前缀、零额度／无灯／全局关闭／水Lighting=false／行满；旧words缓存的直接断言仅适配低位地址与独立count。

唯一GPU父`TestR97WaterLocalLightDNCBudgetGPU`：沿现R5场景与公开host／capture入口，不跑旧R5大矩阵，不挂逐上传读回observer。一个host、两completed+presented captures；9×9平面origin=(-512,-512)、rawGround=8192／rawWater=8320，仅格点x<=3设wet flag0x40，负X侧水／正X干地。纹理／水Global／全部Depth RGBA均255、Filter0、Lighting=true、固定hour12／fogoff。DNC的Diffuse／Ambient为0只占槽；八盏朝下方向局部灯同Intensity1，前六各RGB=1/32，第七纯绿1/2，第八纯蓝1/2，稳定源序0..7。

独立事前expected：Terrain2／Unit1时水RGBA=(48,175,48,255)、地=(48,48,48,255)，公开SetEnvironment递增revision改Terrain1／Unit2时两区交换；RGB容差2、alpha精确，另核G有第七盏时≥160／缺席≤64及R/B≤64。翻right正交机位，输入view的水控点(3W/4,H/2)／地控点(W/4,H/2)周围5×5；不从got找色／调阈值。每次请求后生成新sample，严格核同Doc／Scene／作者／相机／环境／模拟与完成新帧。[B设计及入口源审](../tmp/r97-render-resource-light-20261104/lanes/b-water-design-r0/proposal-r0.md)与[事前expected原件](../tmp/r97-render-resource-light-20261104/lanes/b-water-design-r0/gpu-expected-r0.json)已归档；代码输入及literal预期须同认，不以JSON代产品通过。该入口源审不走配置加载但未执行；此父不冒MPQ importer或M39原机验证。

根再一次正式构建、原图只读6146摆放／正常Open与camera／一个completed新PNG／Save0，验证常规呈现；普通原图PNG不承不等DNC分支。无race／全仓／旧大GPU／性能／新增编辑保存冷开矩阵，不新增配置读面或采样buffer窥探。

根round `tmp/r97-render-resource-light-20261104`≤128MiB，C／B各≤16MiB；B四Go唯一完整22／off格式及actual go env，GoWork=`bin/0.17.52/verification/r97-b-format-r0/go-work`，CPU／GPU／产品由根中央新槽。沿r76实际TEST telemetry、GOENV实际空、GOWORK／GOTELEMETRY off，不设GC变量。旧6处拒绝残留／暂停wt／nul不动，config任何访问／文件hash／派生禁止；D041等既有异步新事实，不阻本独立模块，整体目标继续。
