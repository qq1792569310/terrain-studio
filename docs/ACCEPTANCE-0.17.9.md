# 0.17.9／R29普通GEOS默认UV与纹理矩阵限定验收

2026-10-28，R29的限定门已通过：四包类型编译，修正测试夹具后的12主CPU及首次race，唯一真实GPU场景，以及公开作者变换、撤销／重做、同Doc恢复、Save独立审计和同EXE新PID冷开。范围仅为下述Game普通GEOS默认UV与矩阵行为及其既有作者生命周期；完整War3 1.27渲染一致和后续KKWE真实编辑仍未完成。当前状态见[施工计划](CONSTRUCTION-PLAN.md#当前状态)，完整合同、原生证据和冻结门见[R29计划](R29-NATIVE-UV-PLAN.md)。

## 实际改动与构建来源

Game 1.27 D3D9普通GEOS中，Sphere与非Sphere `CoordID=UINT_MAX`进入有效selector为`-1`的默认UV路径，取`(0,0)`并保实际纹理stage矩阵；原作者CoordID仍影响Sphere descriptor格式。无有效UV时不调用该层矩阵setter、不消费自身TXAN引用，但继续承接**当前entry**中已建立的矩阵；20B逐层entry与20B／24B整GEOS entry的重置、有效层顺序和raw／final alpha门按已证调用链分开。依据见[B原生消费者审计](../tmp/r29-native-review-20261028/b/game-sphere-consumer-review-r0.md)、[根补证](../tmp/r29-native-uv-20261028/root/optimized-material-evidence-addendum-r0.json)及[原函数体](../../../war3dll/work15_model_format_engine/culling_evidence/optimized-material-draw.json#L22)。该路径不等于球面反射或摄像机texgen。

实现以独立`ClassicMaterialDomain`区分Legacy与Game普通GEOS，保持原`ClassicTarget`的共同动画域；普通loader选Game，岸浪沿Legacy。Game只对未消费的自身Coord／TXAN引用放行，原字段、有效引用及TXAN正文仍保留严格校验。共享reader的UVAS／UVBS门未放宽，源缺UVAS是否合法仍UNKNOWN；旧GL `ClassicLayerUV`、专用TerrainSource及PRE2／RIBB自身材质资格未因本批改变。

完整材质Key及逻辑SourceKey继续按域分开；受信`SharedKey`只用于共同动画和经严格来源配对的GEOS排序身份。实际物理`RuntimeSourceKey`保持原来同源，故同字节双域混合模型共用一个效果原型，两个clone各有独立实例，不因材质域多建原型或额外消费进程随机。各资产、snapshot、同Doc恢复及原有联合存在性仍检查完整键与消费者；细节和默认UV独立buffer的构造／冷暖报价见[计划](R29-NATIVE-UV-PLAN.md#内部接口与身份)。

计划和完整实现的[检查点](../tmp/r29-native-uv-20261028/root/implementation-saved-r0.json)为`c28f4bd5fe595d565714dbc12537dac079360dfc`。四包类型仅编译使用干净`c28`；实际CPU复验、race、GPU和[生产构建](../tmp/r29-native-uv-20261028/root/product-build-r29-product-r0/build-result.json)使用`c28`加当时三件新测试文件dirty，产品Go未变。[生产及两PID停止后的源复核](../tmp/r29-native-uv-20261028/root/final-product-source-r0/summary.json)记录2111项实际生产选源路径／大小／mtime保持，选源不含测试；固定FW `7f68f14cca44633ca5b85c2193262bd2bedddab8`及libs `14ec049b64064ce7a2abd4679acbd2b5b00ba3ae`当时干净。实际[EXE](../bin/0.17.9/c28f4bd5fe595d565714dbc12537dac079360dfc/r29-product-r0/terrain-studio-kaiju-v3-0.17.9.exe)为20961280B、UTC ticks `639287350485258329`，CLI／PE均0.17.9、AMD64。后续修复／验收提交不替代这一真实构建来源。

## 类型、CPU与race

[类型r0](../tmp/r29-native-uv-20261028/b/runs/r29-types-r0/summary.json)对`internal/war3/mdx`、`internal/render`、`internal/sceneimport`、`internal/app`四包仅编译，均exit0，未运行测试函数。首次[CPU r0](../tmp/r29-native-uv-20261028/b/runs/r29-cpu-r0/summary.json)退出1：12主中9通过、3失败，67子通过、2子失败，零skip；8个旧主均通过。三项失败及原日志保留：render预算对照将十位数替换成一位数造成源长度不等；sceneimport夹具在Open时使用旧测试规则，正确的MaterialUniverse同源门拒绝；app夹具误将已Active效果的文档退休当成立即清空发射器。[A独立分类](../tmp/r29-native-uv-20261028/a/cpu-r0-failure-review-r0.json)和[根修正源审](../tmp/r29-native-uv-20261028/root/cpu-repair-source-review-r0.json)记录修复仅触及三件新测试：使用合法等长对照、真实Open前规则与分层退休及尾部步进；产品及事前oracle未改。

修正后[CPU r1](../tmp/r29-native-uv-20261028/b/runs/r29-cpu-r1/summary.json)完整重跑原12主，[首次race r0](../tmp/r29-native-uv-20261028/b/runs/r29-race-r0/summary.json)使用相同集合：各12主69子／4包通过、零skip、包及进程exit0，race无`DATA RACE`。覆盖mdx两域／有效引用及旧键、真实资源fork和正式Prepare／恢复、renderer entry／snapshot／冷暖预算及联合身份、受信Prepared双域效果原型与RNG；具体12主见[计划](R29-NATIVE-UV-PLAN.md#有限类型cpu及race)。CPU和race的Go测试进程分别约18.86秒和54.41秒，包含Go进程／编译等开销，不是纯测试核或性能结论。

[B预算复核](../tmp/r29-native-uv-20261028/b/final-evidence-review-r0.json)记录CPU／race均实际核过结构与报价：amd64的`classicGeometryGPU`为120B；对有默认UV的唯一Asset，定义`D=DefaultUVBytes`、`G=GeosetCount`，构造工作区上界`P=3D+2048G`、存活owner上界`U=2D+2048G`。三顶点单GEOS夹具的`D=24`、`G=1`，相应`P=2120`、`U=2096`；冷恢复held不混入U，暖Open已有U后只再加D，跨逻辑源的同Asset不重复计。`D=0`无新默认buffer或附加P／U；溢出和额度边界亦在该有限主内通过。这些是逻辑owned与构造信用，不是Go heap、驱动或物理峰值测量。

[根汇总r1](../tmp/r29-native-uv-20261028/root/verification-summary-r1.json)使用原记录的DateTime直接相减保小数秒，更正r0隐式转文本导致的秒数取整；未重跑命令，也未更改原测试或产物。集中命令的独立go-work与项目telemetry实值见各summary及[根运行记录](../tmp/r29-native-uv-20261028/root/compile-r29-types-r0.json)。

## 唯一真实GPU及事前控点

[GPU r0](../tmp/r29-native-uv-20261028/b/runs/r29-gpu-r0/summary.json)首次实际执行`TestR29GameDefaultUVTextureMatrixGPU`，1主0子通过、零skip、exit0。单独编译test.exe约3.13秒，GPU测试进程约2.63秒，后者含场景初始化、执行和收口，并非纯硬件GPU耗时。[A事前oracle](../tmp/r29-native-uv-20261028/a/gpu-expected-r0.json)冻结输入、七个9×9控区与期望，不从实际got回填。

[实际receipt](../bin/0.17.9/verification/r29-gpu-r0/native-default-uv-receipt.json)记录512×512、一个scene、一次有效RGBA图像copy、真实submission／完成／Present，20B collected／accepted／truncated为7／7／0，24B为1／1／0；12个模型run加4个地面run共16。七份作者UV和七份独立默认UV各168B为逻辑正文，packet核实际默认buffer／引用范围和entry矩阵，不冒Go heap、显存或driver峰值。567个像素逐分量容差0均通过：

| 见证 | 像素中心 | 事前RGBA／实际结果 |
|---|---|---|
| 单层Sphere默认输入 | `(416,80)` | 红`[220,20,30,255]`，81点通过 |
| 非Sphere UINT_MAX默认输入 | `(256,80)` | 同红，81点通过 |
| 刚体20B逐层entry重置 | `(96,80)` | 同红，81点通过 |
| 20B整GEOS继承矩阵 | `(416,240)` | 蓝`[20,30,220,255]`，81点通过 |
| 24B整GEOS继承矩阵 | `(256,240)` | 同蓝，81点通过 |
| raw alpha零层跳过 | `(96,240)` | 同蓝，81点通过 |
| 非Sphere UINT_MAX不消费自身TXAN | `(416,400)` | 同蓝，81点通过 |

[GPU PNG](../bin/0.17.9/verification/r29-gpu-r0/native-default-uv.png)为3852B，[根实际查看](../tmp/r29-native-uv-20261028/root/gpu-visual-review-r0.json)确认七个三角控例可见；这是本机Vulkan差异见证，不是Game原机像素配对。[A最终独立核验](../tmp/r29-native-uv-20261028/a/final-evidence-review-r0.json)另解已保存PNG，将567点逐一与事前gold比较，全部一致；B对GPU、预算与来源的[最终独立核验](../tmp/r29-native-uv-20261028/b/final-evidence-review-r0.json)通过、无新问题。

## 独立输入、公开作者与保存

本轮从[R16冻结原图与fixture](../bin/0.17.0/acceptance/r16-http-input-session-r1/fixture.json)独立派生新图：原20成员含18正文／2内部，新增两项1237B合法UVAS模型后为22总／20正文／2内部。R006首选`R16/mixed0.mdx`见证Sphere未消费字段，R008首选`R16/plain0.mdx`见证非Sphere UINT_MAX；其余原18正文、512B前缀、8作者及原资源保全。新图136873B；[输入前审计](../tmp/r29-native-uv-20261028/a/input-audit-before-r0.json)与[后审计](../tmp/r29-native-uv-20261028/a/input-audit-after-r0.json)均通过，根的[末端保护复核](../tmp/r29-native-uv-20261028/root/input-protection-after-r0.json)另核原图与派生图全字节及元信息。独立[HTTP事前oracle](../tmp/r29-native-uv-20261028/a/http-expected-r0.json)冻结两个模型与全部作者四态，不由产品结果生成。

[首进程实际结果](../tmp/r29-native-uv-20261028/root/http-main-r0/result.json)为PID `189456`、创建FILETIME `134376120328531356`，Doc `4e5148993baf2144062419cb49905ff0`。公开分页核完整8作者，以及R005、R006、R008的Ready／Editable、实际来源与播放Handle／Asset／SourceKey。R006原entry5角度0→0.5，随后Undo与Redo；三次真实作业分别为revision2／3／4、Scene1 token11／20／28及Sample13／22／30，均有同身份完成和Present。公开recover保Doc／revision4并建立Scene2，作业receipt为token2／Sample49；只在同Scene内比较token，不要求跨Scene递增。

恢复后capture为Scene2／revision4／token8／Sample55、submission53、flight 0／3，camera2／environment1／simulation1，completion与Present均实际完成。[暖PNG](../bin/0.17.9/acceptance/r29-http-main-r0/recovered.png)为1280×780／566076B，[根已查看](../tmp/r29-native-uv-20261028/root/http-warm-visual-review-r0.json)。截图后状态另见token9／Sample56、ReadySample57，报告模型、PRE2、RIBB、水与cliff消费者；这些是同身份较新采样的接线旁证，不冒截图Sample55逐实例结果。公开HTTP没有材质域或完整ItemSets回读；内部定向测试、实际来源与独立DOO审计共同证明本批接线。

真实Save1的公开[SaveReceipt](../tmp/r29-native-uv-20261028/root/http-main-r0/result.json)逻辑Written只有`war3map.doo`。[独立保存审计](../tmp/r29-native-uv-20261028/a/save-audit-r0.json)核137045B新副本、完整460B事前DOO、8作者和特殊尾，实际正文ByteChanged也只有DOO；A最终复核另确认DOO中仅R006角字段的零基offset289字节变化，ItemSets／CreationID与特殊尾保持。另外`(attributes)`内部正文变化按容器结构与未写成员既存属性单独审计；未将其当作未变，也不冒新计算checksum有效性。原图与派生输入保持只读。

首PID经[严格Stop](../tmp/r29-native-uv-20261028/c/http-r0/stop/r29-main-r0/summary.json)核进程／服务身份后受控停止；同一实际EXE以真正新PID `216896`、创建FILETIME `134376123635707819`首次[冷开保存副本](../tmp/r29-native-uv-20261028/root/http-cold-r0/result.json)，新Doc `399d90e361564957d98703790c24a6ef`、revision1，完整8作者及目标profile／播放资源重新匹配，冷进程Save0。冷capture为Scene1／token14／Sample16、submission14、flight 0／3、camera2／environment1／simulation1；[冷PNG](../bin/0.17.9/acceptance/r29-http-cold-r0/cold.png)为1280×780／566038B，[根已查看](../tmp/r29-native-uv-20261028/root/http-cold-visual-review-r0.json)。其后ReadySample17属于较新状态。新PID也经[严格Stop](../tmp/r29-native-uv-20261028/c/http-r0/stop/r29-cold-r0/summary.json)受控停止，根末端核原两进程均已不存在；两次受控停止不冒正常GUI Close或device-loss验收。

## 库存与未覆盖范围

[本轮库存](../tmp/r29-native-uv-20261028/root/temporary-build-and-budget-r0.json)在写回执前实测tmp为10629414B／588文件，低于128MiB；只读调查tmp另为118782B，低于32MiB。`bin/0.17.9/verification/`另保5个test.exe合130460765B及一个输入侧车程序，不计入tmp上限。均是当时文件库存，不是进程、Go heap、GPU驱动或磁盘峰值。本轮未尝试删除，也没有新清理审批；R25历史两次临时清理自动审批仅报告`blocked by policy`，原件继续保留，不重试或绕过。

本批未提供Game原机配对像素、无UVAS源的合法性、全部factory／环境天气／声音或完整KKWE编辑验收。水候选的[单项资料需求](NATIVE-EVIDENCE-REQUEST-R28.md)仍须确认回调归属和纹理消费链，Birth、LITE／DNC、雾及其他差异按各自证据继续窄审，不作为其他闭合渲染点的共同前置。完整总目标继续进行；本报告随独立验收检查点保存，不预填其提交号。
