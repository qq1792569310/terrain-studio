# R72：原生雾INI与Game材质输入消费计划

2026-10-31。目标0.17.46，基线a60bd28；实际产品／已验来源仍见[唯一施工表](CONSTRUCTION-PLAN.md#当前状态)。[八文档草案](../tmp/r72-native-input-consumption-20261031/root/draft-authorization-r0.json)已由根[整批批准18路径](../tmp/r72-native-input-consumption-20261031/root/batch-approval-r0.json)，本轮完整实现及限定验收按[.46报告](ACCEPTANCE-0.17.46.md)保各次实际来源／修复，当前阶段只维护施工表，维护提交不替换构建来源。完整细节见[C计划](../tmp/r72-native-input-consumption-20261031/c/plan-r0.md)、[A材质规范](../tmp/r72-native-input-consumption-20261031/a/native-layer-consumption-plan-r0.md)及[高位更正r1](../tmp/r72-native-input-consumption-20261031/a/native-layer-highbits-addendum-r1.md)、[B计划](../tmp/r72-native-input-consumption-20261031/b/plan-r0.md)。

## 1. 完整模块与原证裁定

371的18BDE0→189B20把引号感知逗号token追加到同key链，1897B0按索引读；重复section复用。基础四文件依次载入同PROFILE，前文件token在前；标量读0、Color读0..3，短首行可由后续行／同PROFILE后文件续满，尾值不消费。371§3／5“后续整行无效”只适用于所需索引已满的情形，不能实现成保首字符串。基础链后仍是MiscGame、campaign、map逐key选胜出整链，不跨层补缺；int32低byte／有符号Style余数／坏胜出不回退及初始Table保原合同。

修改前共享parseINI会在Prepare的其它读者先拒Fog重复，故就近共用一次行解析正文及私有Fog token链；原parseINI签名、其它section的重复冲突／坏行规则保持。terrainFog仅改链装配和索引消费，不扩大整个INI、CSV转义或坏值容错框架。

373原体及A r1闭合Game普通层Filter任意raw DWORD走既有default0、Shading只由实际已知消费者取位；删除Game unknown-Shading拒绝，不新造0xff门／Unsupported。Legacy原三门、bit0 Unshaded、父RenderMode及RIBB资格保持。raw字、材质域、现全部定义／来源身份、UV／shader／混合／排序正文不重写，不升Node／ABI或新增API。

## 2. 整批18路径白名单

A产品／测试0，B4＋C14；下表已整批获授，C不代写B四路径。完整实现／静态及集中验收阶段只维护施工表。

| owner／编号 | 精确路径 |
|---|---|
| B01 | `internal/render/model_material_input_r72_test.go`（新） |
| B02 | `internal/render/model_material_input_r72_gpu_test.go`（新） |
| B03 | `scripts/build.ps1`（版本.46） |
| B04 | `build/windows/version.rc`（版本.46） |
| C01 | `internal/sceneimport/fog_resources.go` |
| C02 | `internal/sceneimport/resources.go` |
| C03 | `internal/sceneimport/classic_resources.go` |
| C04 | `internal/sceneimport/input_consumption_r72_test.go`（新） |
| C05 | `internal/sceneimport/fog_resources_r68_test.go`（仅首子base4独立预期／说明） |
| C06 | `internal/app/types.go`（仅Version.46） |
| C07 | `docs/R72-NATIVE-INPUT-CONSUMPTION-PLAN.md`（新） |
| C08 | `docs/CONSTRUCTION-PLAN.md`（顶部） |
| C09 | `docs/INTERFACES.md` |
| C10 | `docs/RENDER-BEHAVIOR.md` |
| C11 | `docs/EDIT-SAVE-DEPENDENCIES.md` |
| C12 | `README.md` |
| C13 | `docs/R17-EXISTING-EVIDENCE-INTAKE.md`（仅日期追加） |
| C14 | `docs/NATIVE-EVIDENCE-REQUEST-R17.md`（仅日期追加） |

旧R68／R71及更早封存报告／计划／原表不回填。C05正面更新当前测试的前文件胜出want，不能宣称所有旧want均不变。

## 3. 固定直接CPU／fresh race

两包三执行组，五主六直接子／11终态，每模式同一集合、每包每模式集中编译一次：

- sceneimport组一：新`TestR72SceneImportNativeInputs`四子`fog_value_chain_and_quoted_tokens`、`fog_base_files_layers_and_bad_winner`、`public_prepare_recovery_and_cold_source`、`game_material_raw_identity_and_scope`；旧`TestSceneImportBrushRulesUseActualBodiesAndIdentity`整主。6终态。
- sceneimport组二：旧`TestR68SceneImportTerrainFogSource`仅`per_key_sources_and_base_merge_policy`与`missing_bad_read_and_source_identity`两子，含父主3终态。
- render组：新`TestR72GameMaterialInputConsumers`和旧`TestR3RendererMaterialPackedAndNativeState`两整主，2终态。

C Fog预期为事前字面INI及独立值链，不由产品或got生成：重复section／键、带引号token、Color续满、多余尾值、base4拼链、四层选链与坏胜出；非Fog旧冲突主承保持范围。真实MPQ→ReadOpenRules→editdoc.Open→Prepare沿r8种子局部输入，绑定真实Manifest／Native／Pathing／policy后同Doc恢复及新Doc冷建；材质同源核raw身份与完整冷资源，不造packet或只比helper。旧直接回归耗时比新聚合机制合理，复验沿现定向run，不拉R8／R9矩阵。

## 4. 事前输入、唯一GPU与真实闭环

唯一表[独立输入原件](../tmp/r72-native-input-consumption-20261031/b/gpu-expected-r0.json)（12034B／UTC ticks639289862592176268），policy=`r72-game-material-input-independent-r0`，环境`TERRAIN_V3_R72_EXPECTED_PATH`；B已一次事前写，已由A／根在首相关函数前审定冻结，不从got生成或覆盖原表。httpSource从R45 R008的2092B原MDX仅绝对1092 Filter2→7、1096 Shading1→13两个低字节；无RIBB，原PRE2及其余正文保持，cyan／orange／txan-grid三82B纹理完整冷载。C公开Prepare与HTTP共该源；B四简化实际MDX／Game姿态另承GPU，不冒调用Prepare。

唯一`TestR72GameMaterialInputGPU`为1scene／1图像copy／5点，四材质实例保raw7／0默认等价、4／3同槽及背景负控，不称5点全差异或原机gold。实际页／descriptor／纹理／run／旧flight／暖恢复／completion沿现观察能力，camera不冒GPU字节回读。输出`bin/0.17.46/verification/r72-gpu-r0/{material-input.png,material-input-receipt.json}`，另环境`TERRAIN_V3_R72_GPU_OUTPUT_DIRECTORY`；shader／SPV无需改或重编。

HTTP沿R45侧车／R71现成工具必要非天气流程，在新槽派生两处MDX字节及原mapMisc追加重复Fog输入：Style0后2、Start3000后4000、End5000后9000、Density.5后.75、Color255,0后0,0，再Color128,255,255,255作为不消费尾部冲突。手写期望Linear／Table／3000／5000／.5／黑，原相机保持。逐字更新派生fixture／expected／原plain保留声明，不覆盖旧表、不删来源门、不新地图框架。首source图与实际对象新帧、Fog显示覆盖／no-op／原子组合、作者edit／undo／redo三新帧、暖Scene与Save1、独立审计、同EXE新PID冷Save0回新source；不重跑天气／旧雾数值矩阵。

## 5. 保存、环境及边界

Save只沿现作者写集；新MDX／Misc输入在保存副本中仍原字节，独立核26成员／8普通对象／512前缀与attributes元数据，未独立checksum不冒已核。新进程按派生输入重新解析，暖覆盖不写入作者，源正文／旧flight／同Doc资源身份及现CAS／代／lease门不变。

C01—C05必要Go同批一次gofmt，types字面不format；B两新Go一次、版本PS一次。显式继承根本轮[environment-r1实际off](../tmp/r72-native-input-consumption-20261031/root/environment-r1/result.json)及environment.json全部设置，owner不build／gopls／函数；集中执行／定向夹具修复与未运行范围见.46报告，不以计划预算代替实际结果。tmp128MiB共享cache除外，产物只bin/.46新槽，删除0、R51旧拒清不重试；不查config／注册表、不取原PE或新原机。

371—376按[R17新增入账](R17-EXISTING-EVIDENCE-INTAKE.md#2026-10-31-371至376输入消费与分域更正)保准确层级：372仍缺attr0到同HMODEL采样帧；376闭140B case5=PRE2归属，不借旧360的case6误名泛撤同child连接；PREM／局部灯只留具名余叶，材质父RenderMode不猜。完整视觉继续推进、未完成，KKWE未启动。

## 6. 实际限定验收（2026-10-31）

[.46报告](ACCEPTANCE-0.17.46.md)记录b4322a1产品／GPU来源、CPU／race原9＋定向2、SLK一行测试输入修复、GPU整个入口首过及数学深度更正、独立派生输入／保存审计和真实作者／暖冷闭环。本计划随收口封存，旧失败／表及形成时来源保留，后维护不回填。HTTP值与原UI一致，不单凭画面证明Fog层优先；该点由CPU实际资源差值承证。
