# R67：完整TABLE／VERTEX雾消费与显示控制

目标版本0.17.41，基线`eb4f12a1f6897c8958daa847a12c7274adcf6ab9`。[根整批批复](../tmp/r67-native-fog-evaluation-20261030/root/batch-approval-r0.json)已批准下列42路径完整实施；阶段与实际构建来源只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。授权不等于功能通过，既验.40原件保持。

## 1. 模块与证据分层

本批闭合显式`terrain.view`输入→全部受雾shader→同身份新帧／旧flight→作者操作／暖恢复→保存审计／新PID冷开。它提供完整TABLE与VERTEX消费者，**不把手动显示输入冒Game地图自动雾生产**；CFog方法与TerrainZFog实际source两叶仍沿[R17](NATIVE-EVIDENCE-REQUEST-R17.md)，不作本独立消费者共同前置。DNC、附件、原机FP／驱动配对像素和完整War3视觉仍有边界，KKWE后置。

| 证据层 | 本批采用范围 |
|---|---|
| 原Game Gx事实 | 已交[326 §4](../../../war3dll/work37_native_vs_kaiju_render/docs/326-Gx设备收口-CGxMesh全API与能力位与雾链与GL材质.md)：像素雾许可、FOGTABLE与WFOG三门决定RS35 TABLE或RS140 VERTEX；同五参数及有效bit1／NoFog门。不是当前原机cap或驱动数值实测。 |
| 微软D3D9语义 | [A冻结合同](../tmp/r67-native-fog-evaluation-20261030/a/contract-r0.md)所列primary：TABLE在片元求值，W／Z随投影，VERTEX在顶点求因子后插值，雾只混RGB。公开公式不保证旧驱动查表／exp末位。 |
| 项目确定政策 | 显式Evaluation互斥选择；VERTEX固定range关闭并沿既有smooth透视校正；当前合法非W-friendly有限矩阵仍按P[11]和原始W／device-Z求值，不另拒绝或归一。不把这些选择称原机所有卡一致。 |

实现依据为[A合同](../tmp/r67-native-fog-evaluation-20261030/a/contract-r0.md)、[B最终计划](../tmp/r67-native-fog-evaluation-20261030/b/plan-r0.md)及[C宿主草案](../tmp/r67-native-fog-evaluation-20261030/c/plan-r0.md)；下文以根已裁定语义为准。

## 2. 数学、布局与全部直接消费者

公开`FogEvaluation uint8`为`Vertex=0／Table=1`，保旧Go零值；FogMode仍`None=0／Linear=1／Exp=2／Exp2=3`。Evaluation不是W3I Style、Gx模式或设备cap。TABLE在`Projection[11]!=0`时取`1/gl_FragCoord.w`，否则取`gl_FragCoord.z`；前者在当前W-friendly透视中与眼深同单位，后者是device-Z[0,1]。切换求值或投影不自动换算Start／End／Density；非W-friendly矩阵的W不承诺等于眼深。

VERTEX逐顶点取`abs(cameraZ)`，求因子后以既有smooth插值；替换共享核和PRE2内联旧`max(0,-z)`，PRE2已有VIEW顶点不再乘一次WORLD／VIEW。range不开新字段。两类共用完整式：None为1；Linear为`clamp((End-d)/(End-Start),0,1)`；Exp为`clamp(exp(-Density*d),0,1)`；Exp2为`clamp(exp(-(Density*d)^2),0,1)`。TABLE必须在片元按内建深度重新求式，不能插值顶点完整因子冒TABLE。

保持现合法输入门：Mode 0..3、Evaluation 0..1、RGB有限[0,1]、三标量有限、Density>=0、Linear End>Start。不加重复数值门或Density<=1新拒绝；Density>1明确为项目解析式扩展，不冒D3D9官方参数域。

672B uniform不扩：636模式、640／644／648 RGB、656／660／664参数不变，652保持零；**668只存当前冻结Projection派生selector：0 Vertex／1 TableW／2 TableZ**，不是第三个公开Evaluation。地表PerFlight buffer与模型自有冻结页均核实际binding0；W／Z随本次ViewRevision冻结，旧包不读新相机推导值。binding、32／96B push与现排序／退休不变。

| 实际片元家族 | VERTEX输入与TABLE门 |
|---|---|
| terrain、shade、blight | 共享terrain.vert的receiver；沿现恒开受雾资格，Mode=None关闭，保各自alpha／blend。 |
| water | 位移后顶点；沿现恒开资格。 |
| cliff | WORLD；`draw.state.x & 2`。 |
| model | 蒙皮WORLD；`draw.skin.w & 2`，保Unfogged／filter disable。 |
| ribbon | 真出生WORLD；`ribbon.material.z & 2`。 |
| pre2 | 真VIEW quad；`particle.state.y & 2`。 |

片元在材质／纹理及原AlphaRef成功后、framebuffer blend前只做`f*rgb+(1-f)*fogRGB`，源alpha不变。TABLE直接用真实draw门，不能用旧factor==1猜禁雾；LightingEnabled独立。共享include改变后，六个vertex与八个fragment共14份SPV都重编／val，未改文字的五份vertex源码也作为真实编译输入。若blight SPV变化，现FragmentShaderSHA／BlightResourceKey／CatalogHash按实际嵌入正文自然变化，不复制旧值或另改hash算法。

## 3. 显示输入、提交与暖冷

`TerrainViewControl`增可选`Fog *render.EnvironmentFog`，与可选ShowBlight至少一项，允许同次更新；Fog出现是完整替换，子项按Go零值，省整个Fog才保持原值，不造逐字段DTO／RawMessage或再解析。示例／验收均完整发送Mode、Evaluation、Color、Start、End、Density；None可保请求的Evaluation与参数，Table须显式1。

冻结命令时复制bool／Fog值；沿原Doc／generation队列、作者revision与EnvironmentRevision CAS。no-op比较Mode／Evaluation及Color3+Start／End／Density六个float32的**位型**，+0／-0不同，None下参数也不丢位。组合候选只增一次环境代；先由`Renderer.SetEnvironment→ownEnvironment`成功接纳，再更新prepared，失败不部分接纳ShowBlight／Fog。数值门只在renderer一次拥有边界，不新增回滚框架、时钟或API。

Snapshot仅增已接纳的`TerrainView.Fog`值副本，实际呈现仍核原Pending／同环境代完成票据；renderer Status不重复复制Fog。同值／memo不自造sample，旧flight／lease／capture保冻结页。作者edit／Undo／Redo不因显示控制加作者revision；同Doc暖恢复克隆整EnvironmentState。Save不写W3I／作者fog／运行override，新PID按原source重建，目前仍原FogNone／Vertex；不得要求暖冷同Fog／同相位像素。sceneimport仅更正旧“no runtime fog”诊断为**地图自动来源未接入**，不接自动source。

## 4. 逐路径实施白名单

A无产品路径，只持原证合同与一次独立表审；B terra／max，A／C sol／max，均不派生。合计**A0／B30／C12＝42路径**，不得用通配项扩写。

| 编号／owner | 精确路径 | 目的 |
|---|---|---|
| B01 | `internal/render/types.go` | Evaluation类型／字段。 |
| B02 | `internal/render/lighting.go` | 单门拥有／校验与668派生。 |
| B03 | `internal/render/assets/frame.glsl` | 共享完整雾式与两求值位置。 |
| B04 | `internal/render/assets/pre2.vert` | VIEW域顶点深度及重复式归并。 |
| B05 | `internal/render/assets/terrain.frag` | TABLE消费。 |
| B06 | `internal/render/assets/shade.frag` | TABLE消费。 |
| B07 | `internal/render/assets/blight.frag` | TABLE消费。 |
| B08 | `internal/render/assets/cliff.frag` | TABLE与实际门。 |
| B09 | `internal/render/assets/water.frag` | TABLE消费。 |
| B10 | `internal/render/assets/model.frag` | TABLE与实际门。 |
| B11 | `internal/render/assets/ribbon.frag` | TABLE与实际门。 |
| B12 | `internal/render/assets/pre2.frag` | TABLE与实际门。 |
| B13 | `internal/render/assets/terrain.vert.spv` | 真编译／val后导入。 |
| B14 | `internal/render/assets/cliff.vert.spv` | 真编译／val后导入。 |
| B15 | `internal/render/assets/water.vert.spv` | 真编译／val后导入。 |
| B16 | `internal/render/assets/model.vert.spv` | 真编译／val后导入。 |
| B17 | `internal/render/assets/ribbon.vert.spv` | 真编译／val后导入。 |
| B18 | `internal/render/assets/pre2.vert.spv` | 真编译／val后导入。 |
| B19 | `internal/render/assets/terrain.frag.spv` | 真编译／val后导入。 |
| B20 | `internal/render/assets/shade.frag.spv` | 真编译／val后导入。 |
| B21 | `internal/render/assets/blight.frag.spv` | 真编译／val后导入。 |
| B22 | `internal/render/assets/cliff.frag.spv` | 真编译／val后导入。 |
| B23 | `internal/render/assets/water.frag.spv` | 真编译／val后导入。 |
| B24 | `internal/render/assets/model.frag.spv` | 真编译／val后导入。 |
| B25 | `internal/render/assets/ribbon.frag.spv` | 真编译／val后导入。 |
| B26 | `internal/render/assets/pre2.frag.spv` | 真编译／val后导入。 |
| B27 | `internal/render/fog_evaluation_r67_test.go` | 直接CPU合同。 |
| B28 | `internal/render/fog_evaluation_r67_gpu_test.go` | 唯一GPU主。 |
| B29 | `scripts/build.ps1` | .41版本。 |
| B30 | `build/windows/version.rc` | .41版本。 |
| C01 | `internal/app/types.go` | 仅Version.41。 |
| C02 | `internal/app/blight_view.go` | Fog输入／冻结／CAS／no-op／原提交。 |
| C03 | `internal/app/controller.go` | Snapshot Fog。 |
| C04 | `internal/observe/terrain_view.go` | Fog-only／组合typed正文。 |
| C05 | `internal/sceneimport/resources.go` | 仅自动fog来源未接入诊断。 |
| C06 | `internal/app/fog_view_r67_test.go` | 直接宿主合同。 |
| C07 | `internal/observe/fog_view_r67_test.go` | HTTP／MCP传输。 |
| C08 | `docs/R67-NATIVE-FOG-EVALUATION-PLAN.md` | 本计划。 |
| C09 | `docs/CONSTRUCTION-PLAN.md` | 唯一状态。 |
| C10 | `docs/INTERFACES.md` | 字段／所有权合同。 |
| C11 | `docs/RENDER-BEHAVIOR.md` | 消费／证据边界。 |
| C12 | `README.md` | 入口。 |

## 5. 固定集中验证与独立表

CPU／fresh race各**4包、8主、5直接子、13终态**；每包每模式只编译一次，不另跑独立build／gopls或无关R7矩阵。根据实际声明冻结selection／runner，不因工具适配生成新框架。

| 包 | 固定主／直接子 | 主／子／终态 |
|---|---|---|
| render | 新`TestR67FogEvaluation/{projection_mode_uniform,draw_gates,frozen_old_flight}`；旧整主`TestRendererEnvironmentOwnershipAndFrameIdentity`、`TestR3RendererPagesOwnedUniformAndLeaseReuse`、`TestR7BlightSamplingBiasMaterialAndProfileIsolation`。 | 4／3／7 |
| sceneimport | 旧整主`TestR7BlightCatalogLogicalIdentity`。 | 1／0／1 |
| app | 新`TestR67TerrainViewFogControl/{optional_atomic_clone_bits_and_cas,same_doc_warm_environment_copy}`；旧整主`TestR7TerrainViewEnvironmentRevisionAndNoop`。 | 2／2／4 |
| observe | 新`TestR67TerrainViewFogTransport`整主，复用真实HTTP／MCP解码，只承传输。 | 1／0／1 |

GPU另唯一`TestR67FogEvaluationGPU`：**1024×256、1scene、3color copies、20次控点检查**。同一R6合法9×9地形，raw8192、layer2／3实际GroundHeight0／128，真cliff／共享Surface与八个片元家族，不把layer3冒z0或拼不同Blight／Cliff根。透视Vertex包先冻结而延迟提交，新TableW包先完成，再完成旧包保页／票据；这两图各八家族点加一个Unfogged负控共18检查，正交TableZ再核地表与PRE2两点。负控不冒差异点，旧图独立expected不靠两图互比。

真实GEOS／cliff／water／SHD／blight／RIBB／PRE2从现公开源与实际发布生成；不手填粒子／ring／flags／token。地表PerFlight camera只有Uniform／TransferTarget，668提交字节、ref与旧flight归输入证据，terrain／shade／blight真实分歧像素承消费者；不非法copy或为验证增TransferSource／产品观察能力。model页已有TransferSource的binding0仍可实际回读，两层证据分开，不冒地表uniform全量GPU回读。输入、逐f32投影、三角／WORD、遮挡、混合和容差允许与完整实现并行准备，首相关函数前**B独立撰唯一表、A一次交叉、根绑定路径／bytes／UTC ticks并冻结**，不用got补值／挪点。

唯一表路径`tmp/r67-native-fog-evaluation-20261030/b/gpu-expected-r0.json`，policy=`r67-native-fog-evaluation-independent-r0`；CPU／race／GPU同用`TERRAIN_V3_R67_EXPECTED_PATH`。GPU输出`bin/0.17.41/verification/r67-gpu-r0`，三图`fog-vertex.png`／`fog-table-w.png`／`fog-table-z.png`及`fog-evaluation-receipt.json`。回执含ActualGPUExecuted／Passed／NativePixelGold=false／SceneCount1／ImageCopyCount3／CheckedPixels20和三张真实完成／present票据；独立表冻结与实际结果各记原件，不以本设计代验收。

根复用既有HTTP／审计入口和冻结地图，适配版本／轮次并加入真实Fog控制：Fog-only及与ShowBlight组合、环境CAS／bits no-op、实际拒绝不部分接纳、作者新帧、同Doc暖保、Save独立成员审计、同EXE新PID冷建无override。旧地图只承公开闭环，不能充当Game自动fog或TABLE数值oracle；不新增地图作者字段／MPQ／GUI编辑用例。

## 6. 执行与保留边界

owner按批复同批一次格式（C01—C07七Go，B四Go），B版本PS一次解析；A只合同／表审，C不独立build／gopls。根在显式本轮Go telemetry off与全新.41 verification槽中，集中14次`glslc --target-env=vulkan1.1`及14次`spirv-val`，记录命令／exit／工具后同步真实SPV，完成源审与实现检查点再跑上述功能门。工具沿现发现机制，不原样执行带旧Git／hash守卫的历史脚本。

tmp本轮128MiB，共享cache除外；test.exe／buildwork／PNG／Save只在`bin/0.17.41`相应新槽。保旧报告／gold／来源形成时边界，文件来源不算hash。R51旧清理审批限制不重试／绕过，本轮清理只记真实执行结果，不预填删除成功。没有原机配对像素、D3D9驱动cap／查表精度、GUI正常Close／真实device-loss或KKWE验收声明；完整目标继续。
