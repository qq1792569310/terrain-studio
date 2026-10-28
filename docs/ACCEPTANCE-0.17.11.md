# 0.17.11／R31 Game普通GEOS外观量化限定验收

2026-10-28，R31限定门已通过：四包类型编译，首次CPU／race各10主62子，唯一真实GPU场景，以及公开作者变换／撤销重做、同Doc恢复、Save独立审计和同EXE新PID冷开。范围是已支持普通GEOS的外观量化及直接生命周期；完整War3 1.27渲染一致和后续KKWE真实编辑仍未完成。当前状态见[施工计划](CONSTRUCTION-PLAN.md#当前状态)，原生依据与合同见[R31计划](R31-NATIVE-APPEARANCE-PLAN.md)。

## 行为与实际构建来源

现有ClassicMaterialGameD3D9域对静态／动态GEOA RGB和alpha、静态／动态KMTA层alpha按已证Game路径逐步存float32；外部opacity先以float32除255。Legacy保既有x87近似，原RawAlpha、轨道、节点、FX、整数层色组合、队列和shader不因本批改域。同源FullKey保材质域区分，SharedKey与物理RuntimeSourceKey仍用于共同动画及效果身份。

合法alpha位型0x3c808040、opacity255时，独立事前算术为Game字节4、Legacy字节3；后续AlphaRef4可使面通过或被丢弃。[原生／算术审计](../tmp/r31-render-review-20261028/a/candidate-review-r0.md)与[独立数值复核](../tmp/r31-native-appearance-20261028/root/numeric-recheck-r0.json)给出实际指令与位型。此处不把Legacy近似冒成全部x87位级复刻，也不把Game外观域混同R30源版本资格。

[实际实施检查点](../tmp/r31-native-appearance-20261028/root/implementation-saved-r0.json)为 f43664badf43e77fd5680cfee506d4576b1b2b23。四包类型、CPU／race、GPU和[生产构建](../tmp/r31-native-appearance-20261028/root/product-build-r31-product-r0/build-result.json)均来自该干净工作区；[最终来源与保护核对](../tmp/r31-native-appearance-20261028/root/final-source-and-protection-r0.json)记录2111项实际生产选源的路径、大小与mtime在构建前后及终核一致，未含测试源，Kaiju与libs固定依赖在终核时均clean。[实际EXE](../bin/0.17.11/f43664badf43e77fd5680cfee506d4576b1b2b23/r31-product-r0/terrain-studio-kaiju-v3-0.17.11.exe)为20967936B、UTC ticks 639287462052281092，CLI／PE版本0.17.11、AMD64。临时工具与后续维护不替代这一真实构建来源。

## 类型、CPU、race与唯一GPU

[类型编译](../tmp/r31-native-appearance-20261028/b/runs/r31-types-r0/summary.json)仅编译mdx、render、sceneimport和app四包，未执行测试函数。[CPU](../tmp/r31-native-appearance-20261028/b/runs/r31-cpu-r0/summary.json)与[首次race](../tmp/r31-native-appearance-20261028/b/runs/r31-race-r0/summary.json)各10主62子／4包全部通过、零skip、exit0；race无DATA RACE；[根末端原始双日志复核](../tmp/r31-native-appearance-20261028/root/final-race-raw-log-review-r0.json)保留，未重跑。三个新主各10、4、2个直接子，覆盖同源Game／Legacy字节、静动态GEOA／层alpha、真实packet与旧帧、双域loader／cache、正式准备和同Doc恢复；其余7个直接旧主按计划限定复验。CPU和race测试进程分别约8.90秒、52.19秒，含各自编译和进程开销，不作性能结论。

[GPU首次执行](../tmp/r31-native-appearance-20261028/b/runs/r31-gpu-r0/summary.json)为1主0子、一个512×512场景、一次RGBA图像copy和一张[PNG](../bin/0.17.11/verification/r31-gpu-r0/native-appearance.png)，真实提交、完成和Present见[receipt](../bin/0.17.11/verification/r31-gpu-r0/native-appearance-receipt.json)。四个受控原始MDX按[A事前oracle](../tmp/r31-native-appearance-20261028/a/gpu-expected-r1.json)冻结，每个控点的9×9区域共324像素逐分量容差0通过：

| 控点 | 作用 | 实际等于事前RGBA |
|---|---|---|
| 384，112 | 临界alpha字节4，通过 | 0，0，0，4 |
| 128，112 | 较低alpha字节3，丢弃后露出地面 | 20，180，30，255 |
| 384，368 | 安全alpha字节4，通过 | 0，0，0，4 |
| 128，368 | 不透明RGB边界 | 4，3，127，255 |

实际SampledInstances／VisibleGeosets各4；20B队列收集／接纳／截断为1／1／0，24B为3／3／0，四地面run加四模型run共8。目标描述的RGBA格式枚举37、D16枚举124，设备支持深度附件；实际PresentTarget与渲染Target相同，单次RGBA读回源与该目标的颜色图像匹配。源UV逻辑96B、默认UV0，并非Go heap或显存峰值。根已查看GPU图；GPU独立编译约2.41秒，测试进程约2.75秒，后者含初始化、执行和收口，不是纯硬件GPU时间。324像素是本轮Vulkan测试的事前控点，不能冒原Game配对像素。沿用D16目标请求的物理精度限制见[0.17.8报告](ACCEPTANCE-0.17.8.md)。

## 真实输入、作者、恢复与保存

原[R16图](../bin/0.17.0/acceptance/r16-http-input-session-r1/r16-ribbon-http.w3x)与[冻结fixture](../bin/0.17.0/acceptance/r16-http-input-session-r1/fixture.json)只读。A从原1237B、含BONE的plain模型派生唯一新增1273B R16/mixed0.mdx：首层FilterMode2→5、次层alpha1→0，并追加GEOS0的完整GEOA及临界alpha；TEXS0青色纹理为不透明，避免将4再压低。实际[新图](../bin/0.17.11/acceptance/r31-http-input-r0/r31-appearance-http.w3x)136558B，保原18个正文成员、512B前缀和8作者，新增后共21成员＝19正文＋2内部。R006选择新模型，R008保原plain、R005保原Naga效果对照。

独立[输入前审计](../tmp/r31-native-appearance-20261028/a/input-audit-before-r0.json)、[输入后审计](../tmp/r31-native-appearance-20261028/a/input-audit-after-r0.json)和[A事前HTTP预期](../tmp/r31-native-appearance-20261028/a/http-expected-r0.json)分层保留；原图与fixture元信息及原图全文保护见最终来源核对与独立审计。预期不从产品got回填。

[实际主流程](../tmp/r31-native-appearance-20261028/root/http-main-r0/result.json)使用PID 195388、创建FILETIME 134376246705666448，Doc 9e7f04f38a0aa570ecb4202855357d71。公开Open核8作者及R005／R006／R008的真实Ready／Editable、Handle和各自播放来源；R006仅角度0→0.5，Undo回0、Redo回0.5，再同Doc恢复。下列均为实际完成／Present的身份，token只在同一Scene内比较；相机／环境／模拟revision均为2／1／1：

| 阶段 | Scene／revision | token／sample |
|---|---|---|
| Transform | 1／2 | 12／14 |
| Undo | 1／3 | 19／21 |
| Redo | 1／4 | 26／28 |
| 同Doc恢复 | 2／4 | 2／46 |
| 恢复截图 | 2／4 | 6／50 |
| 新PID冷截图 | 1／1 | 15／17 |

恢复[PNG](../bin/0.17.11/acceptance/r31-http-main-r0/recovered.png)为1280×780、566632B；截图后ReadySample52属于更晚状态，不能冒截图同样本逐实例统计。主流程Save1写[独立副本](../bin/0.17.11/acceptance/r31-http-main-r0/saved.w3x)136730B；SaveReceipt逻辑Written与[A独立保存审计](../tmp/r31-native-appearance-20261028/a/save-audit-r0.json)的实际ByteChanged均仅war3map.doo。460B DOO全文只有offset289一个字节变化；8作者、ItemSets、特殊尾及其余18正文成员保全，内部attributes另有变化，不能冒整个归档未变。主result形成时的saveAuditPending为true，独立审计随后完成并供冷开绑定；原result不回填。

[冷开](../tmp/r31-native-appearance-20261028/root/http-cold-r0/result.json)使用同一实际EXE、新PID 207100／FILETIME 134376249361256647及新Doc dcc4ee92a934b4576519cb11bd04c6e6，重新核8作者、profile及每Doc的exact Handle／播放Asset／SourceKey绑定。冷暖三个profile各32字段：R005全相等，R006／R008实际仅ModelSourceKey变化且Asset相等，键集合和其余字段不变；比较原件见[独立回执](../tmp/r31-native-appearance-20261028/root/http-cold-r0/cross-document-profiles.json)。冷[PNG](../bin/0.17.11/acceptance/r31-http-cold-r0/cold.png)为1280×780、565851B，截图后ReadySample19属于较新状态；冷实例Save0。

[B最终独立复核](../tmp/r31-native-appearance-20261028/b/actual-evidence-review-r1.json)另核两帧、三profile、保存审计、正式双Stop及2111选源，限定范围无阻塞；[日期补充](../tmp/r31-native-appearance-20261028/b/final-review-state-field-clarification-r0.json)区分后状态的LastPresented和Ready样本。[A最终独立复核](../tmp/r31-native-appearance-20261028/a/actual-evidence-review-r1.json)承接前次原始Go事件与Pillow 324像素复核，并核保存、两帧、三次Stop及末端来源；其192项为只读证据断言，不计新增测试。

根已实际[查看暖、冷两图](../tmp/r31-native-appearance-20261028/root/http-images-viewed-r0.json)；公开DTO不回读外观量化字节或材质域，其事实由独立输入、真实producer／采样与GPU分层证明。

主实例和冷实例分别以[主Stop](../tmp/r31-native-appearance-20261028/c/http-r0/stop/r31-main-stop-r0/summary.json)与[冷Stop](../tmp/r31-native-appearance-20261028/c/http-r0/stop/r31-cold-stop-r0/summary.json)核真实OS身份及服务session后受控停止；根最终来源与进程核对确认包括误停空实例在内的三个PID均不存在。这不是正常GUI Close、device-loss或宿主析构验收。

## 启动记录、更正与边界

A构造GPU独立预期时的[首稿r0失败](../tmp/r31-native-appearance-20261028/a/oracle-construction-failure-r0.json)为高位hex转UInt32的工具错误；正式r1预期在GPU执行前冻结，首稿与失败原件保留，不冒产品或GPU运行失败。

首次r31-http-main-r0在Start-Process之前被复用helper的旧轮次编译根拒绝，没有启动产品；根授权C仅派生本轮严格目录的进程和时钟helper，原失败与[源码差异](../tmp/r31-native-appearance-20261028/c/launch-repair-source-diff-r0.json)保留，产品及Go／GPU输入未改。修后r1实际成功启动PID 190276／FILETIME 134376236566457155，服务就绪及547毫秒时钟窗口均有效，命令最终exit0。根此前误把外层exec会话未结束当作launcher同步网络停滞，并提前停止了该有效空白实例；[权威更正](../tmp/r31-native-appearance-20261028/root/launch-observation-correction-r0.json)及[C日期更正](../tmp/r31-native-appearance-20261028/c/launch-observation-correction-r0.md)撤回这一判断，不能称产品网络挂起。两次无代理直连成功不能单独证明默认代理故障。

该空实例按starting记录受控停止时OS身份匹配、serviceSessionVerified为false；另行GET不能改写Stop字段。根首次停止命令因相对路径在动作前拒绝，后以绝对路径执行，原记录均保。依赖错误判断的Web补丁已撤回，修改版和[恢复事实](../tmp/r31-native-appearance-20261028/c/web-wait-withdrawal-facts-r0.json)保留；原launch／stop／README正文及mtime恢复，原本轮严格helper保留。正式主流程使用新的r2启动槽，未回填旧实例的作者、保存或截图。

[根集中执行汇总](../tmp/r31-native-appearance-20261028/root/verification-summary-r0.json)与各原始记录分别保留。[工具环境](../tmp/r31-native-appearance-20261028/root/tool-environment-r0/summary.json)记录本轮实际Go 1.26、Windows／amd64及项目telemetry目录off；仅设置本轮mode，没有新改全局mode。[时点库存](../tmp/r31-native-appearance-20261028/root/final-source-and-protection-r0.json)在2026-10-28T01:42:32Z记录本轮tmp 13621406B／559文件，低于96MiB；旧review目录69245B／9文件，低于32MiB。bin/0.17.11另计190117725B／53文件，不冒Go heap或驱动峰值；本轮未删除或新尝试清理审批，R25历史两次自动审批仅报blocked by policy，未重试或绕过。

本次未执行整仓／FW大矩阵、原Game配对像素、FPS比较或新KKWE编辑施工。水回调、Game雾、普通DOO出生时钟、局部灯／DNC、无UVAS及未证高版结构等仍按各自具名边界保留，不作为全部渲染工作的共同前置；岸浪加载／失败槽仍是待独立裁定候选。验收检查点保存状态见[根回执](../tmp/r31-native-appearance-20261028/root/checkpoint-saved-r0.json)，不预填其提交号。
