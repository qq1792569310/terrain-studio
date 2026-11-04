# R98 水面ObjectLUT消费恢复计划

2026-11-04，基线`af859eb707ec8465544b1f94283013a8040ffc52`。根已审定十四件完整设计、私有基色闭包及最后窄补；本提交仅保存计划／合同，待根FF至B后完整实施与集中验收，未产品／Go。实际正式仍0afce462／0.17.52、FW7bcb／libs14ec、PID268352及原图Save0保持，阶段只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 2026-11-04更正依据与范围

[work45定案1](../../../war3dll/work45_v3_consistency_audit/07-本轮汇总-2026-11-04.md)及[已交dump第一节](../../../war3dll/work45_v3_consistency_audit/evidence/2026-11-04-ida-verification-dumps.txt)闭合Game `6F72F6E0`的两次modulate与`6F725D90/6F725E80`的Object行2／3读取；先前“Game无ObjectLUT、仅KKWE有”结论被更正。新交付文本未跟踪，研究HEAD不能单独绑定，身份按[原件回执](../tmp/r98-ground-receivers-20261104/water-research-provenance-r0.json)；[A源审](../tmp/r98-ground-receivers-20261104/lanes/a-shade-water-review-r0/water-object-lut-r0.md)明确已证与政策边界。封存[R89g §1](R89g-NATIVE-INTAKE-PLAN.md)与旧报告／gold保形成时证据，不回写旧通过；本页规定当前替代行为，不扩DNC平移或其它审计项。

sceneimport仍生成完整Object两行及两flags，按现真实Misc／W3I来源随InitialScene交Open，见[C producer结论](../tmp/r98-ground-receivers-20261104/lanes/c-producer-r0/water-producer-r0.md)，无需新增producer或公开输入。UBR／SPL／FPT局部灯、尾块shade只保源审，不并入水色产品。[B设计](../tmp/r98-ground-receivers-20261104/lanes/b-design-r0/water-object-lut-design-r0.md)形成时9Go／3CPU建议保留；根后审定本页最终10Go／4CPU，不回写原件或少跑受改测试。

## 消费与原子性合同

1. 每通道先算`baseRGBA=floor(depthRGBA*GlobalRGBA/255)`，再只算`RGB=floor(baseRGB*ObjectRGB/255)`；alpha保持第一段结果。两段各自截断，不能合成三因子一次除法；Object alpha按已交原生读色尾视为255，不反改共享LUT的端点alpha。
2. 复用现shade Object行2／3与index0／255 preview、已冻结GroundView，查色按实际水顶点的原坐标域。Game `+21E0` reader已证；将其映射到现`ShadowEnabled`仍是V3政策，不能称完整modelFog／Game运行索引producer已实现，现Palette生成法也不冒Game writer全域已证。S关闭只跳内部边界读取，末行／列与出界仍取row2／255；不把Lighting开关等价为S。`BoundaryEnabled`仍只控制Terrain行0／1，不误当Object行3总开关。
3. 私有`objectRGBForViewChecked(t *terrainData,view water.GroundView,position [2]float32)`共用现选择核，现model wrapper保持原取view和值行为；`nativeObjectCell`及量化器不改，未知typed输入沿原合同传播，不加通用白色fallback。groundWater影子alpha继续depth-only，不借本次RGB恢复改变它。
4. 冷建、normal／scheduled水候选都使用其已冻结GroundView。合法暖CP允许新LUT／开关重绑；私有`baseColors [][4]byte`按实际水顶点保第一段基色，发布后不可变，own=false共享／own=true深拷。恢复只复制旧cache并在CP前缀view按旧顶点Position.X/Z重查Object，不能拿最终作者深度重建旧geometry或再乘旧最终色；后续pending动作逐前缀重放。旧packet／flight正文不写，保原候选成功后接纳／失败不发布。
5. 基色入现digest／CP integrity及实际预算，按slice共享identity去重；`cliff_recovery.go`／`terrain_schedule.go`仅补其共享增量／CP／候选峰值账，不改额度、调度、作者版本或另造恢复框架。正常暖依赖沿实际已有变更路径闭合，不假想native-only全图dirty。

## 精确十四件白名单

| owner／范围 | 文件 |
|---|---|
| B五产品 | `internal/render/terrain_shade.go`、`internal/render/water_color.go`、`internal/render/water.go`、`internal/render/cliff_recovery.go`、`internal/render/terrain_schedule.go` |
| B五测试 | `internal/render/water_color_test.go`、`internal/render/water_reference_test.go`、`internal/render/water_native_r89g_test.go`、`internal/render/renderer_r5_gpu_test.go`、新`internal/render/water_object_lut_r98_gpu_test.go` |
| C四文档 | 本计划、`docs/CONSTRUCTION-PLAN.md`顶部、`docs/INTERFACES.md`窄水色合同、`docs/RENDER-BEHAVIOR.md`当前普通水能力／公式行 |

新CPU父直接替换原`TestR89gWaterVertexColorIgnoresObjectLUT`的现执行前提，不另造CPU测试文件；water_color测试适配第三输入，water_reference只更正helper为Depth×Global基段的注释、保二参oracle函数。R5现执行代码仅将既有非白Object控点(180,34,40,182)改为独立数学支持的(180,27,9,182)，本轮不跑R5大GPU；旧封存gold／oracle／报告不改。A仅源审，无新增core API；无sceneimport／app／ground_water.go／shader／ABI／API／producer／FW／pins／版本／GC改动。

计划与完整实现形成第一待验检查点，修复／限定验收另存；旧R89g计划／报告、旧JSON oracle与gold不改。

## 限定中央验收

根集中`./internal/render`四完整CPU父：新`TestR98WaterObjectPaletteColorAndWarmReplay`，旧`TestR89gWaterShadowAlphaDepthLUTOnly`、`TestR5WaterGeometryCornersGroundAndLocalPatch`、`TestR5WaterColorDepthAndMaterial`。核行2／3／末行列与出界255、ShadowEnabled与BoundaryEnabled独立、typed未知、低Object alpha、分步截断、model wrapper原值、冷建／暖patch／合法CP重绑与旧正文、基色实际预算和depth-only影子alpha；不自动叠加A建议父集合。

唯一GPU父`TestR98WaterObjectPaletteGPU`，一个host两completed captures、同camera、opaque白纹理、Lighting=false／fogoff。首图row3 Object=(117,203,51,0)，D=(231,173,97,201)、Global=(193,147,109,181)，独立expected RGBA=(79,78,8,142)；随后公开Apply清所控b4.80回白row2，第二图=(174,99,41,142)，中心ROI=输入view的(W/2,H/2)周围5×5，容差2。输入／字面[expected原件](../tmp/r98-ground-receivers-20261104/lanes/b-design-r0/gpu-expected-r0.json)运行前冻结，不从got校准。CPU须精确区分错误单合乘的(80,79,8,142)，不以GPU±2冒1LSB量化已证。沿R97已源审的无app配置加载入口，不挂逐上传读回observer，不新增采样buffer／TransferSource，不跑R5大矩阵。

根一次正式构建、原图只读一右下completed新PNG／6146摆放／Save0，只承正常显示；独立GPU承水色消费，不把原图统计或单机位冒原机像素／全图覆盖。实际source依真实构建记录，维护HEAD不替换EXE。无race／整仓／性能／新增编辑Save冷开矩阵。

根round `tmp/r98-ground-receivers-20261104`≤128MiB，owner scratch各≤16MiB；沿R97完整22项／off及r76实际TEST telemetry，GOENV实际空、GOWORK／GOTELEMETRY off，不设GC变量。审定后B十Go唯一格式及actual go env，格式／CPU／GPU／产品用根指定新GoWork槽，CPU／GPU／产品均根集中；C不Go。旧6处拒绝残留／暂停wt／nul不动，config任何访问／文件hash／派生禁止。D041等既有异步新事实不作本模块前置，整体渲染目标继续。

## 2026-11-04夹具入口与验收范围更正

首轮CPU actualsource`4891fa93546350e409280a36d89dc602bb556d66`，[原结果](../tmp/r98-ground-receivers-20261104/cpu-result-r0.json)与[原日志](../tmp/r98-ground-receivers-20261104/cpu-r0.jsonl)保留：四父／四子＝6PASS、2FAIL、0skip、exit1，仅R98父及“冷网格与公开候选边界”子失败。普通无TerrainPlan的ChangeSet清b4.80被`terrain.go:440–441`原资格门拒绝，计划／夹具审定漏核此门，不能默认归产品缺陷或扩大公共准入；GPU尚未运行。

撤回原主体中“GPU公开Apply清边界／第二图承暖Apply”的入口证明。B两测试修复29b74bb已交，仅改`water_native_r89g_test.go`、`water_object_lut_r98_gpu_test.go`：CPU第2冷网格子例保冷源行选择、两份独立合法Open与旧renderer所持packet冻结；真实候选patch由第三checked口子例承，真正warm／延期／重绑由第四R14 CP子例承，不缩减已实现功能或改生产合同。

GPU仍一host两capture，相机／D／Global／Object／opaque／ROI／阈值及两RGBA完全不变，改为合法旧Close后新Renderer以Scene901→902、两次Revision1分别Open，保持新sample／submission门；第二PNG改名`object-row2-after-reopen.png`，只承两合法冷源的真实水色，不再承暖Apply。B运行前独立冻结的[r1 expected](../tmp/r98-ground-receivers-20261104/lanes/b-fixture-r1/gpu-expected-r1.json)与[入口更正](../tmp/r98-ground-receivers-20261104/lanes/b-fixture-r1/入口更正-r1.md)已归档，r0原件不覆盖；本条未记R1通过。根将四CPU完整父重跑、GPU首跑，分步精确性与暖范围仍按CPU／GPU分层。

正式构建已readytrue／exit0，actualsource仍4891fa9，22,595,584B，source.preserved与runtimePackage.sourcePreserved均true，0.17.52／FW7bcb／libs14ec固定；[正式原图一PNG](../tmp/r98-ground-receivers-20261104/visual-review-r0.json)已完成且根亲看／Save0，只承常规呈现，不代CPU／GPU复验，D041黑覆盖仍在。测试与本说明性修正不得替代EXE来源，原主体／接口／D-01／旧报告与gold冻结。
