# R26：Game 1.27 模型队列顺序计划

本计划经[根源审及实施授予](../tmp/r26-native-render-20261027/root/implementation-grant-r0.json)确定；轮次、授权、进度和验证结果只维护在[唯一当前状态表](CONSTRUCTION-PLAN.md#当前状态)。R25的已验范围和实际构建来源见[0.17.5报告](ACCEPTANCE-0.17.5.md)，本计划不改历史报告。本批产品版本为0.17.6；计划与版本声明不表示已构建或已验收。

授予回执保形成时计划及oracle的路径／大小／mtime；获授后本文件按授权改为实施态，oracle追加CPU采样说明，不能把旧回执元信息写成当前仍未变化。最终源码及oracle由根在实际验证前重新核事实。

## 对象与证据边界

本批范围是Game.dll 1.27已封模型GEOS生产与队列10000项前缀，对照V3修复前普通实例和派生模型主网格在入队前额外施加的相机AABB过滤。下列源码和原生静态范围、独立期望、写集及验收门已由根审定；源审不代替实际验证。

[work44 n4:16–24](../../../war3dll/work44_v3_war3_readiness/notes/n4-war3-true-culling.md#L16)、[189–213](../../../war3dll/work44_v3_war3_readiness/notes/n4-war3-true-culling.md#L189) 和 [282–307](../../../war3dll/work44_v3_war3_readiness/notes/n4-war3-true-culling.md#L282) 记录Game.dll 1.27.0.52240对象生产链：`0x6F368E30→0x6F184EE0→0x6F139190→0x6F1375C0/0x6F137AF0`；存在子树／FoW区域／层可见门，所封该对象路径不以逐GEOS相机AABB过滤后入队，队列按前10000项限流。`0x6F0D2370→0x6F0D2280→0x6F87CE90`的视锥AABB服务splat，不代模型GEOS门。[work44 n1](../../../war3dll/work44_v3_war3_readiness/notes/n1-war3-cull-pick-verdict.md)更正0x6F0D18C0为拾取核；后续n4才是本批对象生产链的依据。

修复前 [model_sample.go:201–214](../internal/render/model_sample.go#L201) 与 [pre2_derived.go:99–105](../internal/render/pre2_derived.go#L99) 在`g.state.Visible && visible(g.box,vp)`内同时计数并调用`appendNativeRecords`，因而相机框外GEOS不占队列前缀。[model_order.go:95–137](../internal/render/model_order.go#L95) 按首个可见材质层选择生产20B或24B记录，分别受上限10000约束；[model_pages.go:334–363](../internal/render/model_pages.go#L334) 消费排序后的两个队列。故差异影响**两队列里的GEOS记录**，并非只有20B。[D-01](RENDER-BEHAVIOR.md)现明确编译配置仍为KKWEEditorD3D8；本批引用Game已封局部规则修正V3额外门，不声称整体已切换或复刻Game目标。work45的V3 0.12源码行号只作导航，不作为本批实现证据。

除所选GEOS生产／截断次序及直接消费者外，世界根／FoW／visGroup、其他factory、拾取、雾／日时和KKWE编辑不自动进入本批；不更改PRE2／RIBB本身的生产及排序规则，不补Game双flush或重做水。它们与GEOS共享24B时，真实前缀占位及截断结果可随GEOS入队变化，不能据此宣称这些模块完全一致。若拟改动超出已封范围，先由根裁定，不把其他模块的缺证设为共同前置。

## 分工与批准写集

| owner | 已批准职责 |
|---|---|
| 根 | 汇总原生与当前源码证据，裁定范围、精确白名单及验收门；源审、集中验收和串行Git。 |
| A：GPT-6.1 Sol／max | 原生及独立事前期望审查，不改产品。已给[GPU及CPU独立oracle](../tmp/r26-native-render-20261027/a/queue-prefix-oracle-r0.md)；实现后继续审实际夹具和常量。 |
| B：GPT-6.1 Sol／max | 两处render生产入口、三份直接测试、版本资源和build脚本；另适配本轮临时定向runner。 |
| C：GPT-6.1 Terra／max | 应用版本常量、现行文档，以及本轮HTTP启动／受控停止和只读流程的最小来源适配。 |

根已审定的精确跟踪文件白名单如下；超出本表须先由根裁定：

| owner | 改动路径 | 内容 |
|---|---|---|
| B | `internal/render/model_sample.go`、`internal/render/pre2_derived.go` | 只调整两处GEOS入队与相机诊断关系。 |
| B | `internal/render/model_snapshot_reference_test.go` | 窄改现有旧路径参考，使其与新入队合同匹配；它调用共享producer，不代替独立期望。 |
| B | `internal/render/model_prefix_test.go`、`internal/render/renderer_r26_gpu_test.go` | 分别新增两个CPU主和一个真实GPU主。 |
| B | `scripts/build.ps1`、`build/windows/version.rc` | 0.17.6现有构建入口与Windows版本资源同步。 |
| C | `internal/app/types.go` | 应用版本常量0.17.6。 |
| C | `docs/R26-NATIVE-MODEL-QUEUE-PLAN.md`、`docs/CONSTRUCTION-PLAN.md`、`README.md`、`docs/RENDER-BEHAVIOR.md` | 计划、唯一当前状态、必要入口及D-01直接受影响合同。 |

`docs/INTERFACES.md`无DTO变化不列本批；验收时若需新增正式0.17.6报告，在根审定验收范围后另列，不预写通过。除上述跟踪路径外不改产品、测试、脚本或版本；A／B／C不派生代理，根负责Git并保留用户既有无关工作。

临时工具由B适配`tmp/r26-native-render-20261027/b/run-related.ps1`；C在`tmp/r26-native-render-20261027/c/http-r0/`使用`launch-http.ps1`、`stop-http.ps1`、`process-identity.ps1`、`clock-window.ps1`、`run.py`和`README.md`，最小适配既有工具中的目录／版本／来源门及本批只读动作。A的已存oracle在`tmp/r26-native-render-20261027/a/queue-prefix-oracle-r0.md`；GPU用例直接写入此独立事前常量，由A逐字节审其值与来源，根在实际测试前冻结源码fact／实现提交，不额外增加JSON读取接口。CPU输入与期望已在该oracle末节独立审定；实现后A再核实际fixture。旧工具保原件，不绕过来源门，也不为本轮新建HTTP框架。

## 实现合同

1. 将两处调用的GEOS入队从`visible(g.box,vp)`中解耦，仍保`g.state.Visible`、`layer.visibility`、材质、hidden／alpha及现有内部选择门。普通实例与派生模型主网格须共同覆盖；不改粒子或丝带自身的入口。
2. `VisibleGeosets`、`VisibleObjects`／`CulledObjects`仍按原相机AABB诊断规则计数，不能误称实际GPU绘制数量；`Queue20/24Collected`、`Accepted`、`Truncated`按实际生产及截断结果计算，因此可随移除额外门变化。Scene遇见序、token、队列各自10000前缀和各自比较器保持；旧flight及同帧提交身份继续受现有生命周期保护。
3. A事前独立构造并冻结期望，特别覆盖队列上限附近及视锥外GEOS是否占队列的可区分场景，并核20B与24B、隐藏与层可见等原门；预期不得从V3运行结果回填。具体fixture必须证明真实输入能到目标断言，不能仅用计数或声明代替实际消费者。

上述是已授的有限合同，实施完成和验收均以实际证据为准。

## 集中验证与预算

**CPU／race：一包12个精确主**，CPU与首次race同一集合，不扩整仓。两新主为`TestR26RendererGEOSPrefixOrdinaryAndDerived`、`TestR26RendererGEOSAuthorVisibilityQualification`。前者四子项分别走ordinary／derived与20／24真实入队，三轮为冷、同作者／时基／相机的暖帧和相机X移至2048的新帧；目标队列三轮均为Collected10001／Accepted10000／Truncated1，接受WorldX集合为`{10001..19999,-192}`，不接受192，VisibleGeosets在前两轮为2、第三轮为0。24B距离可随相机变化；派生模型每轮Sample、不查普通正文cache，同源sampler仍可复用。后者七子项保可见opaque／blend、GEOA0／opacity0／KMTA0／无层不入队及texture alpha0仍记记录；无层资产须按真实零纹理需求构造，不能被无关绑定校验提前拒绝。详细对象身份及独立期望见[A的CPU补充](../tmp/r26-native-render-20261027/a/queue-prefix-oracle-r0.md#L75)，FX由下列旧主覆盖。

十个直接旧主是：

```text
TestR3RendererOrderNativeProducerAndDistance
TestR3RendererOrderComparatorAndWholeLayerConsumer
TestR3RendererClassicFrozenPacketBody
TestR3RendererClassicPersistentDefinitionAndSourceTokens
TestR4RendererSnapshotReferenceBodiesAndQueues
TestR4RendererSnapshotDependenciesAndRuntimeIdentity
TestR4RendererSnapshotHashCurrentHeaderAndTime
TestR4RendererSnapshotOldFramesCaptureAndRecovery
TestR13PRE2LocalDepthHeapAndCommonQueue
TestR16RibbonCommonQueueAcceptanceAndSourceOrdinals
```

这些主名已对当前声明做只读核对；实际执行数、子项、零skip、退出码与race结论以根集中运行记录为准。独立CPU前缀必须真正经`PrepareModelFrame`走两个受改入口，不能只测`appendNativeRecords`的旧10000截断。

**真实GPU：一个新主`TestR26RendererGEOSPrefixActualVulkan`、一个512×512场景、一次copy。** 按A的[独立冻结oracle](../tmp/r26-native-render-20261027/a/queue-prefix-oracle-r0.md)：清`gpuScene`既有Models／Objects，O1..O10001产生20B，T1..T10001产生24B，共20002个对象，每对象一个GEOS及可见层；各队列前9999项置屏外，第10000为屏内红，第10001为屏内蓝。每队列预期Collected10001／Accepted10000／Truncated1；保留诊断统计VisibleObjects4／CulledObjects19998／VisibleGeosets4。场景不混Water／derived／FX，源helper的skin范围是`ClassicNoAnimationTree`，不冒蒙皮新分支。

四个事前控点容差均为0，完整WC3位置、槽位、视口和几何前提以oracle为准：

| 队列与对象 | 像素坐标 | 预期RGBA |
|---|---|---|
| 20B O10000接纳 | (352,144) | (220,20,30,255) |
| 20B O10001截断 | (160,144) | (20,180,30,255) |
| 24B T10000接纳 | (352,336) | (220,20,30,255) |
| 24B T10001截断 | (160,336) | (20,180,30,255) |

计划的20000 draw逻辑packet正文为3840000B、push为1920000B；这是按当前布局估算，不是实际Go heap或driver峰值。GPU测试执行耗时尚未实测，拟对**已编译后的唯一GPU主**设置3分钟上限，编译时间另记；不通过降低数量或放宽容差凑通过。需验证真实提交、completion、Present及copy，根实际查看PNG；不以控制点或真实GPU等同Game原机配对像素。

**真实HTTP产品接线：** 只读复用R16冻结主地图`bin/0.17.0/acceptance/r16-http-input-session-r1/r16-ribbon-http.w3x`及其已验范围，用新0.17.6实际构建启动、Open真实模型，经公开状态／相机／capture取得**一张**同Doc／revision／Scene／相机／环境／simulation代匹配、SampleSerial新、completion与Present齐全的真实PNG，由根实际查看。该地图尚未证明踩中10000前缀，HTTP只证产品接线，前缀视觉由GPU及事前期望承担。本批不改作者／存储／格式／保存路径，不新增Save或新PID冷开，R25的保存结论仍守原范围。停止使用真实创建FILETIME、进程镜像、系统及服务session、EXE路径／大小／mtime等身份，失败也按严格身份受控停止；不以PID单独清理或冒正常GUI Close验收。

**工具成本比较：** 现有[R17定向runner](../tmp/r17-a1-b-r0/run-related.ps1)复用`scripts/build.ps1 -LibraryOnly`的真实工具／来源守卫，但固定0.17.1、八个旧主和旧contract门，必须只读旧件并在本轮B槽最小适配版本、精确12主、单GPU主及冻结来源；`scripts/verify-related.ps1`固定R16的100主，不用。R17当时的[CPU](../tmp/r17-a1-root/cpu-session-r0/summary.json)、[race](../tmp/r17-a1-root/race-session-r0/summary.json)、[GPU](../tmp/r17-a1-root/gpu-session-r2/summary.json)回执墙钟分别约10.93／32.06／7.51秒；该旧GPU只120×64且不同素材，不能当本轮20002对象运行时间。适配成本尚无计时证据，不声称该改造节省验证时间；使用既有底层入口是为保持来源和执行语义，并只补新任务确需选择器／来源适配。HTTP旧[R16进程工具](../tmp/r16-resume-20261026/c-process/README.md)和[driver](../tmp/r16-resume-20261026/c-http/README.md)绑定旧版本、旧目录和较大的作者流程，需在上述C槽保留真实身份守卫并适配本轮只读Open／capture，不得直接跳过旧门或复制运行全部R16流程。

本轮`tmp/r26-native-render-20261027/`新增报告、日志、夹具和scratch全组总额上限128MiB；已有共享tool-cache按原所有权复用。EXE、PNG及必要冻结源进新`bin/0.17.6/`槽，构建／测试对象只进同版本独立`verification`槽；不得覆盖旧产物。128MiB不冒包含bin中的test.exe／构建对象，也不把逻辑packet估值当物理峰值。

owner不运行测试、产品或原软件，不读config.json、不算文件hash；完整实现与源审后由根集中执行批准的验证。未运行的矩阵和未验证的原生配对须在实际验收报告中明示。

## 2026-10-28验收与执行更正

原3分钟race整包在6主22子后超时、package失败；实际仅将时限延至10分钟重跑同12主，fresh race为12主37子通过。原GPU在真实submit／fence／copy后Present=false，根授权只补既有WSI前置后新GPU主通过；HTTP r0在首请求前因侧车构造失败，r1保同一blank实例与身份门后完成首Open。上述失败原件均保留，不回填。实际时间、构建dirty、独立四点、真实PNG与停止、预算和未覆盖边界见[0.17.6限定验收报告](ACCEPTANCE-0.17.6.md)；本段更正计划执行时的旧时限／夹具事实，不改变本批产品合同。
