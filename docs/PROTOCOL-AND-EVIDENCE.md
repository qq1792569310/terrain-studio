# V3协议与证据状态

## R6 / 0.7.0分源实际结果与r2修复证据

[R6普通崖坡计划](R6-CLIFF-RAMP-PLAN.md)原审定正文/冻结设计保留；根整批r2授权、原体优先的辅助线归一和专用坐标绕序更正在其末尾追加。以下实际运行均由根集中执行，不能移记为C自测。

完整三方开发提交为A `7730bb21486158ce478828d56c9492e01863a259`、B `350e9b68d3a6e67fea6f05b14601dc04dc07c3b1`、C `435bb131b4629584ea8e8b01724f526cb0f8e9ed`。435bb13首轮CPU/race各35主15子通过、water桥1主失败，四包122主因C编译错误未执行。r1修复A `da30c926e1f2c6d39e3f308b45ce51357365e060`、C `5a7475fe3c3b96482c66c493f625fe5f3bebc998` 后，编译错误与water桥实际已过；该来源CPU/race原跑各87主88子过/9主2子败，render panic未到27主由同来源尾部各26主32子过/1主1子败收齐，合计各113主120子过、10主3子败、0skip。原35主15子通过仍沿435bb13，不冒最终SHA158主全重跑或全过。

两崖坡shader编译及各spirv-val共4步骤沿原来源通过。首次实际GPU已经执行：3flight、37次真实读回（14/14/9），主失败、2子过/10子败、0skip；client resize期望128×96而实际144×135，中止后续联合水/空间门。不能记GPU未运行、完整通过或已覆盖中止后的门。真实0.7产品构建、GUI/API作者编辑、新域保存审计及同EXE新PID重开仍待执行；已验EXE仍封存0.6.0，源码目标0.7.0。

根已按 `tmp/acceptance-0.7.0/repair-authorization-r2.md`（SHA256 `c8ae6d663bb19a2a6c6306d11e38d26ae28af2dbd198dac7a6ff533133085aa0`）授权r2一次完整修复：A实际surface发布集和原5808B0辅助线归一，B专用raw管线CCW，C既存资源合同负例。最终A7+B12+C1共20产品/合同路径，另C维护当前六文档，总26路径（B新增renderer.go窄接线经下述追加澄清批准）；shader/SPV、版本、scripts、FW/gitlink和旧封存不改。C一主修复已落盘并gofmt，没有改reader或生产资格；本段不预记A/B完整READY、r2提交或通过。三方实际READY且根保存来源后，按已冻结 `repair-selectors-r2.json`（SHA256 `0a16491058d2990e9c35089af6cb0e471628468fa9f74312894035d662810201`）集中CPU/race4包26主及唯一完整GPU主，开发代理不运行验证/Git。

三项真实生产纠正以原体及输入映射为依据：保完整Query/原访问/法线写集，仅实际Position/Normal位变点及GroundCellPublication改变发布surface，17×17中心仍只重建5/6/9/10；5808B0仅辅助线先按z²+y²+x²及原存储序归一，实体normal不变；专用原indices只做XZY而不换序，须CCW+BackCull，ground/Classic已有三角索引交换仍用公共CW。原冻结API“不归一”和专用CW映射假设的明确更正、完整坐标链及原证在R6末尾追加，旧冻结包保历史身份。

C合同保合法无HANIM静态源CompileClassic成功对照；独立RenderMode=1与sphere Shading=2源同时要求专用raw保原字段、全部层/UV/法线/PTYP-PCNT-PVTX及实际 `i.model` 拒发布且无半登记。结构编译成功、ModelAsset.Unsupported的附带消费者说明与作者许可分层，不用nil error解除发布门；不增主或改B selector。

综合原件 `tmp/acceptance-0.7.0/combined-findings-r1.json` SHA256 `b79e7b8258c26fe31baacc4faf8f543d478160af733d0d0f696c8a5b72890512`。

| 根原回执 | 结果边界与SHA256 |
| --- | --- |
| `tmp/verification/r6-related-cpu-r1/summary.json` | 87主88子过、9主2子败，27主panic后未到；`7d310e21271f2ff3cd0e24e0558131c308f04dd3c185c50c64f7183de2224d6e` |
| `tmp/verification/r6-related-race-r1/summary.json` | 同主/子数量与未到边界；`c1f08cf59d559731f3a8f4dac20f099d3394c2f8d4e2f56cf7e931db70c40382` |
| `tmp/verification/r6-related-cpu-r1-tail/summary.json` | 26主32子过、1主1子败，27主均终态；`f83404d1fe6949823bf94ca1e3044efc47af102ce171abef3975c757e5d02922` |
| `tmp/verification/r6-related-race-r1-tail/summary.json` | 同主/子数量；`c88bdb2cb2ac632cd7f52861b9ebb9743fd4ceaddc84dad5773c59a143bbc1a9` |
| `tmp/verification/r6-related-gpu-r0/summary.json` | 1主失败、2子过/10子败、37读回、resize后未到联合门；`c37d7031ce1fe71569dd64757906eac1b4a93fcda07685b2e1cd311afd11fd19` |
| 原shader四步 | 两编译/两spirv-val通过，未在r2重编；原 `result.json` SHA `d737ad2649d9de20b37fafb4470f5d3a2987f46cfc779f973bf89fd3f4b3e1f4` |

以上CPU/race/tail/GPU均为表中明确路径的原summary，shader为 `tmp/verification/r6-shader-r6-r0/result.json`。失败原件及37次读回保留，不以新夹具覆盖。下一唯一GPU仍保完整主、先前resize后未覆盖门及既定像素容差；不是普通D3D8 oracle或真实用户GUI证明。

实施期根补充裁决：任意实际 special 记录（包括 KnownNone）都不据 pathing footprint 开放本批新增的 cliff/ramp height 许可；尚未加载 5F2FD0 源模型，不能证明远端 vertex/alias 读取范围。该补证不追溯收紧 R5 原合法干陆 height：有记录时回用旧高度表/halo/dirty 门；material 原门保持。实际打开必须核完整记录数，不能按样例猜零。

已有Western输入元信息来自封存`tmp/acceptance-0.3.0/gui-r1/save-audit-prepare-r0.json`（SHA256 `9983223d06ec9e908bc1d575c8a3318366ef1f3ad0f980224f620f158b174a69`），绑定原图`62aa60a66f802d79567d9600913f75ee75a12af90f7e728340c426515404bfee`：DOO specialBytes=8、specialSHA256=`af5570f5a1810b7af78caf4bc70a660f0df51e42baf91d4de5b2328de0e83dfc`。根已核该SHA对应八个零字节（version0/count0），这是已存输入身份，非R6新解包或运行结果。实际新Open仍按全原记录计数。

Undo/Redo作者7B/保存写集必须精确；cold seam→hot normal可有历史差异，事前独立参考区分，不能为冷PNG相等重cold seam或事后放宽。sameDoc保已接纳hot PNG，新PID核保存数据对应cold态。PathingTouched仍单调；WPM对冷派生baseline不变不等于原手工WPM byte恒等。暖height记录现有阶段/含轮询截图的外部单调边界与局部Touched/CopiedBytes/创建复用退休，冷Open/恢复另列，不冒纯GPU/鼠标到光子或FPS。

保存期望的独立层次按根实施澄清：先冻结未编辑完整selector3冷基线，A独立dry低14热reference预定零delta；再比较编辑后全grid及SaveAs完整WPM。审计工具独立做WPM头/整格编码/归档保护，不称原生全图冷算法独立重算，也不从编辑后产品值反造expected。

新两个PNG hash仅透传本completed receipt；0-slot已准备State仍有真实派生/空draw hash。根[36项施工前保护](../tmp/r6-20261023/root-coordination/protected-inputs-before-r0.json)SHA256 `132d8a344f148d6b0768bffb4fb27268f564151e55f38c8bec0c2bf26c21bcce`仅为保护基线，非运行验收。局部灯/anchor globals/FPCW现场开关、WESTRING挂载、特殊模型/G3及完整V3仍待后续。旧GUI seek输入未验保留，API不代替。

根另只读统计冻结Western W3E原件：231361点中RampFlag=0、水10841、blight=0（`tmp/acceptance-0.7.0/western-flags-r0.json` SHA256 `ae91056660b43a5614facfb2b4efd93c317b5decc08f7cb5ccbdbcdc54243279`，原W3E成员SHA `2234e5573fec4243e0f960bfc5fc134ae0a7251a5a2aa45de3a96238057b32f5`）。`western-candidates-r0.json` SHA256 `bf85e336b0eb23f3a3bed36231f90ac98bee6e58b877bcb072bc1f8d26ae4470` 仅列保守干崖候选，首(260,102)，不授真实作者资格。此图后续只可证明实际可达的新dry cliff域；ramp按独立CPU/既定覆盖层分别记，不能冒Western真实ramp画面已验。这是原件输入事实，没有新解包、产品Open或GUI通过。

根在r2验证前另批准 `tmp/acceptance-0.7.0/repair-authorization-r2-clarification-r0.md`（SHA256 `88152cf825b2ab51bfc1a1b8f99726e45868e30ac261e684d56ffbe0afc9152a`）：B追加第12路径 `internal/render/renderer.go` 窄接线。A的ChangedSurfaceCells保真实Position/Normal与材质发布差异并集，ground全部消费；保既有height receiver计划，额外receiver仅在旧/新既有SurfaceTriangle的Points身份、Position/Normal位模式（含正负零）或NoSurface可见性实际变化时更新。纯纹理/变体不变几何则复用，非NoSurface错误传播，比较与失败检查在资源分配前完成。不新增math/API，原26主名称及唯一完整GPU不扩大。

## R5 / 0.6.0限定模块分源验收（2026-10-23）

根判限定普通水模块通过，完整V3仍未完成。最终产品来源`8f2c711206ac9c8e81130015c032cf2ad3361d30`与EXE身份、所有阶段结果见[0.6.0报告](ACCEPTANCE-0.6.0.md)。首轮4173792的CPU/race各13主4子通过、五包_mips文件名build-fail；r1的7dc716a各70主179子通过、1主颜色夹具失败。8f2c711仅隔离water_color_test.go私有ShadeSource，生产与其他合同保持；最终CPU/race仅该1主通过，无子/skip。原失败不抹除，不能加总为最终来源71主全跑。

唯一实际Vulkan门在7dc716a完整1主通过，38次flight分布13/13/12，来源保持；它证明固定控例下水材质/相位/队列及生命周期，非原D3D8像素oracle。两水shader沿原编译/spirv-val来源，没有重新编译；0.6生产构建ready且来源保持。没有普通FPS或R4组件基准，也不重跑无关WPM/SaveAs/新PID矩阵。

[真实窗口汇总](../tmp/acceptance-0.6.0/window-summary-r0.json)绑定最终source/EXE/PID与18份PNG：Western YSha45槽0 fallback，该视角成功准备统计 Quads=751、ActiveChunks=132；实际可见水面由PNG证明；首次Quads=0镜头不算水通过。17100像素水ROI中17034变化，GUI暂停整PNG一致；GUI模型×2和API模型seek/global-offset保水相位并恢复。YSha实际UV/Z偏移皆0，非零V/Z只属实际GPU固定控例。真实最小化隐藏约2秒相位不动，恢复只推进0.264s；外部恢复0.672s不冒FPS或鼠标出光。

合法干陆9点＋256raw，作者rev1→2→3→4→5的完整7B及PNG撤销重做精确；仅water bounds4块变化，geometry创建/退休0，不冒水作者或水深色改变。同Doc同PID scene1→2保rev4/history/phase/PNG，外部15.7917秒是冷恢复总观察，非暖编辑。清理Dirty=false/DerivedDirty=false/CanUndo=false/CanRedo=true，PathingTouched=true是单调保存资格；17258对象不变，原图未写且未SaveAs，最终正常exit0/crash0、剩余窗口0。

[事后30项保护](../tmp/acceptance-0.6.0/protected-inputs-after-r0.json)全部保持；V2 config只读长度/SHA，无内容。只引用gui-r0顶层公开JSON，session/observe连接凭据不入文档或清单。GUI动作内seek输入旧未验继续显著保留，API不代替。R5验收维护提交`c9a983e1a4863bc14358b97681eb73bda26495e8`后331项SEALED清单已封存，SHA256 `1af5505b9ef61088d0e1c8d644221a715ffee4aa2df0b92e4a1ac0fb6d3ce39d`。R6首轮集中失败与r1修复见上方，源码目标0.7.0、已验二进制仍0.6.0；R5报告/旧计划与封存原件不改。

## R4 / 0.5.0限定模块验收证据（2026-10-23）

[R4完整计划](R4-MODEL-SNAPSHOT-PLAN.md)及18路径源码/合同已交付。最终候选来源`e6b6ce753082cab4c2053fde657d66a3636fcb39`已完成窄复验、唯一实际GPU和生产构建；**根已完成代表Western窗口与保护验收，并判R4限定模块通过；完整V3及GUI动作内定位未验项保持。**完整事实、全SHA、基准正负成本、窗口与原件链接见[0.5.0验收报告](ACCEPTANCE-0.5.0.md)。验收维护提交`a0414fd58a69fdf310fa78e4b6b543b426175a1d`后[145项清单](../bin/0.5.0/e6b6ce753082cab4c2053fde657d66a3636fcb39/r4-production-r0/acceptance-manifest-r0.json)已封存，SHA256 `e879573763da8bcd2cd8371cf8e52aa0bc608a1da8e4c69eecce2286f02811ff`。

- 首轮来源`a58752e934e4ba3b3fb484dbf6932033938f4977`：CPU/race各35主通过、2主失败，86子通过/2子失败、0跳过；race warning为0。实际GPU已运行到B4 bit7非法输入被生产门拒绝，整门失败，不能据回执actualGPUExecuted=false写成未执行。
- 6d9153e/e6b6ce7仅修测试夹具，不改生产或benchmark正文。最终来源CPU/race只复验3主8子且全通过/0跳过，未改域按首轮来源沿用，不加总为同SHA完整37主重跑。
- 实际GPU复验唯一门通过/0跳过、来源保持；[回执](../tmp/verification/r4-gpu-r1/summary.json)SHA256 `ccd482de4334ad1b17d3f5a791b47f95173b6610a2d44c1c9f81036c7adb6a2f`。两owner各自覆盖全部3 flight，cache/固定旧V3像素与编码相等、迟交旧packet和同Doc恢复通过。Object LUT变化是测试注入，不是作者B4编辑；R3独立解析数值/alpha只沿0.4封存，未在本轮重跑原生oracle。
- 两组件在首轮来源完整执行28叶/84行；[分析](../tmp/verification/r4-components-r0/analysis-r0.json)同时保完整Prepare/Capture暖约减少68–69%，Cold64增加51.18%、Continuous64增加39.95%、StepBoundary64增加44.21%。单CPU组件时间不是真实窗口延迟、GPU区间或普通FPS。

`ModelSampleHash`已切为v2规范域，旧R3回执保持原值；每次header及Sequence/FrameMS/global真实重写，命中不复用旧receipt。七个ModelFrameStats值只描述成功frame的实际probe/Sample/复用/复制及当前逻辑保留。原PaletteBytes和约7.66MB属全实例CPU逻辑正文域，GPU页仅编码队列draw，不能冒上传、显存或节省量；64MiB/65536也不是总heap/旧flight上限。

[窗口总表](../tmp/acceptance-0.5.0/window-summary-r0.json)SHA256 `72c8c248c6f8e3b771fccded97680e22333f609546e57c7ac6e2090079d259b7`绑定PID152624/同原图与局部相机：playing8样本calls4049–4068、reuse12252–12271；暂停稳态0/16320且CPU复制0。GUI Add有真实receipt但未捕首sample统计；Hit1450及暖变换/UndoRedo匹配sample均1次采样＋16320复用、CPU复制96B，完整PNG往返相同。同Doc恢复新Scene2首sample18074完整采样16321次，下一sample全命中，保paused×2/Birth36667/Timeline139426/作者rev7和完整PNG；外部约14.270s是冷资源恢复，不冒暖成本。最终撤本窗口两项作者编辑，rev9/Dirty=false/无Undo/17258行/PathingTouched=false，正常exit0/crash0。

[25项最终保护](../tmp/acceptance-0.5.0/protected-inputs-after-r0.json)SHA256 `82c0e9238711e8ba6d9635103b7eadc7bbfe3a32a7bd27a1cb18e8e44ffbaad2`逐项保持，附V2只读mdx参考也保持；config只hash未读内容。事前范围/基线不与最终回执混同，原21项的基线来源保持其原说明。作者/保存生产未变，本批未重跑整WPM、SaveAs/新PID，相关存盘事实只按0.4来源沿用。work39可见候选/后续更新分离仍不足以关闭vt114/566570/不可见clock，本批不据此提前cull或停动画；普通水后续按上方0.6.0分源验收，不能继续沿本段历史称当前未验证。

## R3 / 0.4.0已封存限定检查点：GUI动作内定位未验成

最终产品来源`cfb61165d285a1e22562575edc1dbec41632f34a`，0.4.0已完成分源相关CPU/race、完整实际Vulkan、代表GUI/API动态播放与局部编辑、保存审计及同EXE新PID重开，详[0.4验收](ACCEPTANCE-0.4.0.md)。**GUI seek输入仍未验成；API与实际定帧PNG不能代替该GUI门。**该有边界的检查点不表示全部GUI或完整V3已完成。维护提交498e972后已封存[153项清单](../bin/0.4.0/cfb61165d285a1e22562575edc1dbec41632f34a/r3-production-r1/acceptance-manifest-r0.json)，SHA256 `09af7ffd19c9e181e19dc29a85eb98221c35f1cf5672a28f20b166649628252b`；纯文档维护未重建产品。

### 完整交付、失败与集中复验

计划08e38e0、开发检查点2aa9359/1d67957/94d2fc7/ea2a1b6；A[完整21路径](../tmp/r3-20261023/a-research/source-ready-r1.json)、B[42路径/SPV](../tmp/r3-20261023/b-research/source-ready-r0.json)、C[完整29路径](../tmp/r3-20261023/c-integration/source-ready-r0.json)及其后的修复各自保留。FW7f68f14、libs14ec049未扩改。

| 来源与门 | 实际结果及原件 |
| --- | --- |
| shader r0 / 37e806f r1 | r0两入口编译失败；修复全局const初始化后，两编译两校验exit0。[r0](../tmp/verification/r3-shader-r0/result.json)、[r1](../tmp/verification/r3-shader-r1/result.json) |
| 37e806f 首CPU / race | 各110主106通过、4失败、0跳过，子项79通过/1失败；无race报告，来源保持。[CPU](../tmp/verification/r3-cpu-r0/summary.json)、[race](../tmp/verification/r3-race-r0/summary.json) |
| 37e806f 实际GPU r0 | 1主失败/0跳过，真实提交/读回后旧帧断言失败。[回执](../tmp/verification/r3-gpu-r0/summary.json)/[原日志](../tmp/verification/r3-gpu-r0/go-test.stdout.log) |
| 19969dc 修复CPU / race | 8主17子全部通过，0失败/跳过，仅修订及共用夹具直接合同。[CPU](../tmp/verification/r3-repair-cpu-r0/summary.json)、[race](../tmp/verification/r3-repair-race-r0/summary.json) |
| 19969dc 实际GPU r1 | 1主失败/0跳过，alpha192真实边界失败。[回执](../tmp/verification/r3-gpu-r1/summary.json)/[原日志](../tmp/verification/r3-gpu-r1/go-test.stdout.log) |
| cfb6116 alpha CPU / race | 实际push AlphaRef编码1主13子全部通过，0失败/跳过。[CPU](../tmp/verification/r3-alpha-cpu-r0/summary.json)、[race](../tmp/verification/r3-alpha-race-r0/summary.json)；[shader r2](../tmp/verification/r3-shader-r2/result.json)只重编/校验修改的fragment，两项exit0 |
| cfb6116 完整实际GPU r2 | `TestR3RendererActualVulkanClassicPipeline` 1主通过、0跳过，含3 flight、真实读回、旧冻结帧/双门与新owner暖恢复。[回执](../tmp/verification/r3-gpu-r2/summary.json) |

CPU首四败中，A的DontInherit顺序期望及C三个恢复夹具问题只修合同：A[独立旧执行reference](../tmp/r3-20261023/a-research/repair-dni-r0.md)，C[地表/模型采样身份分离及五个拒绝反例](../tmp/r3-20261023/c-integration/app-sampler-repair-r0/ready-r0.json)。B的GPU r0[合同修复](../tmp/r3-20261023/b-research/gpu-repair-ready-r0.json)核真实排空后的完整LastPresented基线，不能令固定capture恒等正在播放的latest；原生产旧帧门未因该断言改动。GPU r1是[生产alpha修复](../tmp/r3-20261023/b-research/alpha-repair-ready-r0.json)：precise乘255回原整数AlphaRef域后GEQUAL，不加epsilon、round/floor或扩大原1/2 code固定夹具容差。两类修复不混淆。

CPU/race不相加，窄8主包含原失败与直接旧夹具，不能与110主相加冒独立覆盖；未变域沿原来源继承，未声称cfb6116全套重跑。GPU r0/r1回执actualGPUExecuted=false表示主门未通过，实际设备/提交/读回已执行，不能据字段误写“未运行”。

### 当前消费身份与实际窗口边界

当前协议实际使用DocID、作者Revision、Scene/Token/View/ViewEpoch、CameraRevision、EnvironmentRevision，再加SimulationRevision、SampleSerial与TimelineMS/GlobalElapsedMS/ModelSampleHash。离散控制使用同worker与作者/控制CAS，每tick不冲掉控制CAS；capture核接纳边界后的精确sample并持冻结正文到真实completion＋present，不追latest、不因截帧额外推进时钟。Job的StateAcceptedUTC/完整Prepare后的ApplyAcceptedUTC是UTC事件，实际新画面仍认双门Receipt。动态播放页与静态序列页身份不同，详[接口](INTERFACES.md)及[R3接线](R3-CLASSIC-MODEL-PLAN.md#12-c本批源码接线与分源验收记录)。

[窗口汇总](../tmp/acceptance-0.4.0/window-summary-r0.json)SHA256 `a9bab4ebd85e1d7b78989d0fe6f281366d662991d1d5babc5f71a41cfb198b4d`分别登记GUI BTtw新增/选择/动作双击/暂停/×2/继续/最小化/另存，与API四动作定帧、暖变换/UndoRedo/删除、同Doc恢复。当前312/512 profile可编辑；同Doc恢复保clock/pose及作者，新Doc重建默认动作/独立clock。播放不写作者历史或存盘，唯一GUI SaveAs仅DOO一新行；原17258行、W3E/WPM/SHD及raw归档保持，新PID和两实例exit0/crash0有实际回执。该样本不替代KKWE像素oracle、FPS或全部地图/消费者。

[GUI定位原记录](../tmp/acceptance-0.4.0/gui-r0/gui-seek-input-limit-r0.json)为目标1450、Edit仍1300，未提交。工具再次激活父窗导致文字未送达；[只读审查](../tmp/r3-20261023/c-integration/picker-focus-audit-r0/review-r0.md)未见产品逐帧抢焦点链，无证不编造故障/修复。此项显著保留待验，不能由API通过抹去。

暖API样本的外部单调耗时包含HTTP/轮询，GUI自动化观察额外UI开销不能作请求响应耗时；PNG另列，UTC差不冒单调duration，CPU/GPU包含项不相加。原生研究仍属静态依据，V2格式/资源回退仅为注明的补充来源，不冒本轮运行原PE。

下方R2/R1/0.1保各阶段原语态与失败；它们的“后续/未实现”不是当前0.4能力清单。R4正文复用已完成上方限定模块验收，详0.5报告；更完整原生可见性/调度、水/崖/岸浪/FX/完整环境与共享RNG等继续总路线。


## R2 / 0.3.0证据状态（2026-10-23）

0.3.0 / R2限定模块已完成分源相关验证、Western真实编辑/新帧、唯一GUI SaveAs独立审计、同EXE新PID重开及14项保护，最终已验来源44a07187615ec5a618e91023344583370578db1c，详[0.3验收](ACCEPTANCE-0.3.0.md)。原97合同、两项仅测试修复及4新增资源合同按各SHA追溯，CPU/race不相加，也未把GPU或全部矩阵重跑在最终HEAD。完整V3未完成；旧0.2/0.1证据保持。维护提交165fa852后已封存[119项证据清单](../bin/0.3.0/44a07187615ec5a618e91023344583370578db1c/r2-production-r2/acceptance-manifest-r0.json)，SHA256 `bac1014e1a8bb1e7bfe2424dc80e62da32d76f84ae915bff2d69733bad804da6`；产品未变。

本次按用户新增[V2参考规则](../AGENTS.md)处理稀疏walkable：原地图覆盖列X18存在，BTtw行Y5省略单元，全部512条同类86条；只对已声明bool列的空/省略采用零默认，非空严格int32，合法W3B覆盖优先、坏类型/真缺列行/坏读仍拒。没有整表merge或客户端补单元，V2参考不是KKWE通用缺值getter已证。pathTex/pathTexDeath当前空串无图适配与dshd省略语义均未改，来源边界和[原资料分类](../tmp/r2-20261023/c-integration/cold-definition-audit-r0/required-fields-r0.json)见[施工计划](CONSTRUCTION-PLAN.md)。4新＋3旧直连在44a0718的CPU/race各7主27子通过、0失败/跳过，随后真实冷Open成功；只读诊断与产品实际回执分层保留。

新增研究身份见[66文件比较清单](../tmp/r2-20261023/c-integration/research-inputs-r0.json)，SHA256为2bd40a18ae6ac1fd432bcc10cd8b65d9107b5cf7d2da22c0ac816a0f8f1966b1；其中只有列明关键段落已读，不宣称研究全库全文审查。原r0/r1输入快照仍保原样。新work37/11是源码复查，不能据其摘要关KKWE Terrain DNC或把FX排序套全部模型；静态新增结论见[研究基线](RESEARCH-BASELINE-2026-10-22.md)。

根额外授权一次独立BTtw只读消费者解析（非产品测试）。[r1报告](../tmp/r2-20261023/c-integration/bttw-readonly-r1/bttw-consumers.json)SHA256为98c8bede251e5ca50cf0b89db70b2cc6328fd79a054396dcf77233343eae50b3，绑定10原MDX的map-first选择与原图/客户端归档前后散列；模型均选war3.mpq。助手r0因MPQ路径斜杠读取失败保留，r1仅改助手规范路径后成功，不冒产品修复。模型共享3节点、节点TRS及2 GEOA alpha、4序列，无UV/layer动画或FX/附件/灯/事件；完整动态链留紧接R3，不据固定Stand消除能力门。

[资格预测r1](../tmp/r2-20261023/c-integration/qualification-prediction-r1.json)基于旧512条profile＋variation：R1原19；仅静态裁决dshd门预计139；再完整WPM＋bshd预计186。它是当时的预测上界；最终真实冷开记录186/512与212441/230400地块，仍不表示全部物件或任意halo可编辑。坏资源、模型Unsupported、FX/动态及其它真实消费者仍独立核，重叠拒绝数不得相加。

R2验收按[计划映射](CONSTRUCTION-PLAN.md)集中执行，端点仍为请求/作者/Apply/实际completion＋present；外部单调测量说明HTTP/轮询包含，PNG在主计时窗外。bshd按原热操作与冷重开端点分别建立期望，不强迫不同原生状态PNG相同。WPM未dirty保原成员；实际依赖变化后selector3整grid生成，可能替换原手工WPM，必须在Save前独立冻结整grid期望，不能只核编辑局部或以保存结果倒推期望。W3E/DOO/SHD/未知成员及前缀也按实际授权写集核，不把正常bshd显示或dshd编辑当SHD bake授权。

同Doc设备/资源恢复是本批直接生命周期门：保暖bshd checkpoint与每笔完整未Apply有序尾部，失败重试不归一为最终集合；A暖四层、PathingTouched/DerivedDirty及保存checkpoint不重新绑定。C四槽在作者提交前背压，Job摘要不充当恢复日志；旧失败Job保留，恢复Job须新scene/token真实completion＋present。首次GPU登记失败也保真实冷base，只有新Doc重开才冷建。合同覆盖8重叠删1热236、同Doc仍236而新冷7为238、尾部丢失/重复/跨图拒绝；生命周期已纳首轮CPU/race与实际GPU门，具体覆盖见回执。首轮两个失败保留，测试修复已在26ca3b29窄CPU/race通过；真实冷导入失败及后续窄修通过另列；GUI Recover已证同Doc/rev14的完整selector3与PNG保持、Scene1→2新票据。该实机样本无未Apply尾部，尾部及饱和热/冷控例仍按相应CPU/GPU来源解释。

冷/热运行角的直接合同也在本批：A统一权威RuntimeAngle，C不重解释冷raw，GUI显式SetAngle及恢复保实际运行姿态；DOO审计仍只认原Angle floatbits。独立Save审计新源码见[tmp助手说明](../tmp/r2-20261023/c-integration/save-audit-r2/README.md)，schema3保W3E完整7B普通纹理/variation净差及已证尾链0x20单向清除（不可反置），包含完整5×5尾部实际净点；额外消费保存前绑定DocID/revision的完整selector3纯cells＋SHA，独立编码WPM头并逐字节核整grid。cells来源是产品API冻结，**不是独立原生重算oracle**；算法语义、实际SaveAs/新PID及画面另证。助手已[编译通过](../tmp/acceptance-0.3.0/save-audit-build-r0/build-receipt.json)并在真实GUI SaveAs前[prepare](../tmp/acceptance-0.3.0/gui-r1/save-audit-prepare-r0.json)、后[audit](../tmp/acceptance-0.3.0/gui-r1/save-audit-result-r0.json)均ok：W3E10纹理点、原17258DOO字节＋2新行、整3686400 WPM cells、3143非写项/512B前缀均核对。原SHD保全，dshd编辑不授权自动bake；旧schema2工具及旧EXE保持。

R2首token1非致命presentation失败与后token2成功均保留，高层只在完整匹配的后续票据后降为历史，不能称零错误。单次NOft新增约28.5965ms是Job UTC事件差，不是FPS/输入到光子或外部单调耗时。真实B004木地板遮挡下抬高露出原地表是接收面产品观察，不冒KKWE像素oracle，动态B004对象写仍未开放。

唯一SaveAs后rev=saved15、Dirty=false；新PID152588、新Doc/rev=saved1/history0、完整冷grid和两个视角PNG与保存状态相同，两个实例exit0/crash0。最终[14项保护](../tmp/acceptance-0.3.0/protected-inputs-after-r0.json)allPreserved=true/configContentRead=false。完整动态主网格/材质与clock、可编辑bshd真实资产等留紧接R3，未取消完整目标；本轮未做FPS、全原生像素对照或冷加载响应承诺。

下方0.2/0.1来源事实保持历史，不回填新成功。


2026-10-23维护。0.2.0 / R1限定模块已按各来源完成相关CPU/race、实际GPU、真实窗口、净编辑、独立SaveAs审计及同EXE新PID重开，详[0.2.0验收](ACCEPTANCE-0.2.0.md)；最终产品来源33e03439。0.1历史来源3186c26曾中止，真实快捷键/SaveAs/重开当时未完成，保留[原记录](ACCEPTANCE-0.1.0.md)，不回填后续成功。长期目标为完整原生渲染＋WE编辑，冲突优先KKWE；本批通过不等于全原生、像素oracle或FPS通过。

## 已实现的观察面

| 观察/操作 | 表达的事实 | 限制 |
|---|---|---|
| 进程/能力/加载状态 | V3版本、PID创建身份、首期能力、后台加载阶段/请求代/错误 | 已启动不等于地图或GPU就绪；不泄露令牌/完整成员正文 |
| 文档状态 | DocID、作者/保存revision、dirty/Undo/Redo/Saving、对象数 | 权威作者事实不是渲染完成；State不等待SaveAs大图I/O，编辑可明确ErrBusy |
| 高度/已载模型Place/Undo/Redo | commandId/CAS、接纳结果、From/To revision、局部dirty摘要 | GUI与观察走同一命令链；不能重发作者命令修截图 |
| 相机/viewport | 实际相机和视口代次 | 旧相机帧不能冒新设置结果 |
| 渲染结果 | DocID/revision/scene/token/view/viewEpoch、Apply、completion/present、错误 | completion与present双条件；旧帧保旧身份 |
| 截图 | 成功帧身份、尺寸、PNG SHA及文件 | PNG只写bin；编码/保存不混入首次呈现计时 |
| SaveAs与重开 | 源/副本、保存revision、授权成员、成功或失败 | A保原包及写集，C提供ProtectedPaths并后台调用；R1真实GUI SaveAs仅DOO/W3E，独立审计和新PID重开已证，范围见0.2报告 |

源码端点：GET `/v1/version`、`/v1/state`、`/v1/profiles`、`/v1/placements`、`/v1/jobs/{id}`；POST `/v1/commands`、`/v1/camera`、`/v1/captures`；GET/DELETE `/v1/captures/{id}`；GET/POST `/v1/captures/{id}/png`。POST命令异步返回Job，202不代表已呈现。State包在`state`字段；作者DTO沿Go字段，transport包装用源码json标签。camera返回实际相机代，不承诺CAS。

编辑、Undo/Redo、SaveAs、恢复均须DocID和ExpectedRevision，防切图后同revision命令落错文档。A命令重试memo命中返回Replayed元数据、有限delta为空，宿主不再次投递renderer。R1截图同时核DocID、作者revision、CameraRevision及EnvironmentRevision，不以相同数值绕过文档身份。

连接只监听127.0.0.1随机端口；发现文件位于独立tmp会话，含PID创建FILETIME/UTC及随机session。Bearer仅存在0600连接文件，不放日志或HTTP返回。请求1MiB、JSON2MiB、并发请求8、连接32、分页256、Height点4096；高度矩形按闭区间算点数。renderer截图最多4 pending/总保留8/会话ID4096；观察另受8请求、单图32MiB/总像素128MiB、PNG40MiB/编码并发2限制。PNG仅bin新路径；结果终态后释放上游像素，显式DELETE释放服务正文，超限明确拒绝。

## 时序与失败语义

```text
有界请求队列 → 作者提交/revision → renderer Apply
                                      ↓
                     真实completion + 匹配的SceneFramePresented
                                      ↓
                            可发布的新revision结果
```

Job/Receipt公开UTC事件时刻用于定位，当前没有公开单调duration，不能把UTC差值冒作已实现的单调计时。端到端耗时由根外部Stopwatch作单调观察，含HTTP与轮询，PNG在主窗口之外。completion/present按真实回调接纳，不要求先后顺序；只有两者与身份齐全才发布成功。inclusive CPU项和独立GPU区间不相加。

作者已提交但Apply/绘制失败时保作者状态和错误，旧图不标新revision。冷恢复使用当前作者事实，不倒退token、伪成功或重放作者命令。SaveAs失败不标已保存，不覆盖原图。

354ec1b的宿主修复区分当前失败与已恢复历史：`Snapshot.Render.LastError`保留原始renderer记录；顶层`Snapshot.LastError`只有在同DocID/scene、当前作者/相机revision及尺寸、更新token/submission、完整completion＋presented票据证明恢复后，才不再报告既有非致命帧错。未知阶段、身份不全、RecoverRequired或Closed仍报告，作者/加载/保存失败不因成功帧被清除。见[分类实现](../internal/app/frame_errors.go)和[直接合同](../internal/app/frame_errors_test.go)。这不是抹除原日志或全部历史零错误声明。

标题栏限频显示工具、加载/保存、未保存和当前失败，替代被Vulkan覆盖的底部控件。选择器在宿主owner线程每轮最多派发32条自有窗口/子控件消息，关闭即停、保留WM_QUIT并隔离输入；相关CPU/race已过；r3实际文字/筛选/双击/关闭/无穿透已证，不能扩大为所有快捷键成功。

## 0.1历史证据登记与来源沿用

| 域 | 已执行结果 | 相应证据与边界 |
|---|---|---|
| 首轮七包CPU/race | 0a6746e/FWb1b31c8，各41主6子通过，1个GPU条件skip、7包通过 | [CPU](../tmp/verification/foundation-cpu-r0/summary.json)、[race](../tmp/verification/foundation-race-r0/summary.json)；不是FW全集或真实GUI |
| FW设备创建pinning | FW7f68f14、主35e5a98；mock CPU/race各3主19子通过、0 skip | [CPU](../tmp/verification/framework-pinning-cpu-r0/summary.json)、[race](../tmp/verification/framework-pinning-race-r0/summary.json)；真实调用另由GPU证明 |
| GPU r0/r1失败 | r0未pin设备创建失败；r1设备/交换链成功，采样表pipeline失败；均1主fail、0 skip | [r0](../tmp/verification/foundation-gpu-r0/summary.json)、[r1](../tmp/verification/foundation-gpu-r1/summary.json)原件保留，均未完成绘制 |
| 普通采样绑定修复/真实GPU | d7931ba，render相关CPU/race各12主2子通过、1 GPU条件skip；GPU r2真实1主pass、0 skip | [CPU](../tmp/verification/render-samplers-cpu-r0/summary.json)、[race](../tmp/verification/render-samplers-race-r0/summary.json)、[GPU](../tmp/verification/foundation-gpu-r2/summary.json) |
| BLP尾级兼容 | 9ea0ebd，相关CPU/race各3主7子通过、0 skip | [CPU](../tmp/verification/blp-tail-cpu-r0/summary.json)、[race](../tmp/verification/blp-tail-race-r0/summary.json)；原BLP来自地图覆盖 |
| 地面完整palette | 6049b14，相关CPU/race各4主6子通过、0 skip | [CPU](../tmp/verification/terrain-palette-cpu-r0/summary.json)、[race](../tmp/verification/terrain-palette-race-r0/summary.json)；保17项而非扩展点索引 |
| Western GUI r2核心 | 真Open、普通地表/模型、暖Place/Undo、局部Height/Undo、新帧与净0 PNG；窗口正常关闭、PID消失、crash日志为空；未取得进程退出码 | [r2汇总](../tmp/foundation-20261022/gui-r2/summary.json)；选择器/状态实测失败，不能移记r3成功 |
| 宿主窄修 | 354ec1b，相关CPU/race各5主13子通过、0 skip | [CPU](../tmp/verification/native-ui-cpu-r0/summary.json)、[race](../tmp/verification/native-ui-race-r0/summary.json)；真实可见与交互由r3独立验收 |
| 当前中止候选 | production-r4，0.1.0，14,873,088B，来源3186c26；构建输入前后保持 | [构建回执](../tmp/build/foundation-production-r4/build-result.json)；不是保存或完整发布证明 |
| r3部分GUI | 标题/相机/选择器/鼠标Place/菜单Undo/第二次Height点击及净0恢复已证；Ctrl+Z未触发 | [汇总](../tmp/foundation-20261022/gui-r3/summary.json)；首个失败输入不借旧job冒成功 |
| 快捷键边沿 | 3186c26，CPU/race各3主4子通过，真实键盘未复验 | [CPU](../tmp/verification/shortcuts-cpu-r0/summary.json)、[race](../tmp/verification/shortcuts-race-r0/summary.json) |
| r4停止验收 | 预热rev2；清理Undo回rev3/dirty=false，退出监督exit0/crash0；SaveAs/重开未执行 | [中止](../tmp/foundation-20261022/gui-r4/research-steering-checkpoint.json)、[清理](../tmp/foundation-20261022/gui-r4/cleanup-before-close.json)、[退出](../tmp/foundation-20261022/gui-r4/exit.json) |

FW最终为`7f68f14cca44633ca5b85c2193262bd2bedddab8`，libs为`14ec049b64064ce7a2abd4679acbd2b5b00ba3ae`。各轮源码前后保持见其回执；修复仅重验直接影响，A/B未变核心与实际GPU按所列来源沿用，未声称最终候选同HEAD全套重跑。

真实原生样本、离线原指令、纯静态分析、V3设计和产品实测分层登记。首期固定光照及可见对象子集不等于原生全流程，三个暖Place样本和一个高度样本不证明普通FPS、KKWE等速或整体性能。

## R1源码协议与分源验收（0.2.0）

[研究基线](RESEARCH-BASELINE-2026-10-22.md)和[D-01](RENDER-BEHAVIOR.md)/[D-02](EDIT-SAVE-DEPENDENCIES.md)区分目标与实际状态。新批DTO与实施授权已冻结，整批源码/合同齐备后由根集中验证，不继续逐小改运行的历史节奏。

本批需有序手势/每stamp作者代、完整7B点/对象变换delta，以及最小化/resize/resume的呈现状态。研究整合时r4最小化早期出现drawable mismatch，后来cleanup取得rev3真实票据；两者按时间保留，不能据清理票据宣称整个生命周期已验证。

R1源码增加三项brush动作、完整Points/typed Dirty/Updated、`GET /v1/terrain`闭区间有界读取，以及帧/截图EnvironmentRevision；实际协议与预算见[接口](INTERFACES.md)和各owner types。GUI私有前态绑定不出现在HTTP协议中，外部仍显式CAS；失败/Noop/Replay不重复作者写入。原批CPU/race各90主72子通过、2个明确GPU条件跳过，实际GPU综合门通过；冷导入错误、夹具索引错误与后续修复按来源保留，不能统称首次全过或最终同来源全套重跑。

环境为实际源准备的Terrain/Unit两槽12:00固定快照、显式KKWEEditorD3D8配置及Fog=None，FogOfWar四行LUT/原SHD另域，W3I作者雾不写回。Capabilities冷统计供根确认真实支持域，耗时或日志不能替代命中/能力证明。Job/Receipt仍是UTC事件定位，端到端由外部单调观察记录含HTTP/轮询；PNG在窗口外。

105b7f9实际候选已冷打开Western，环境身份/首帧和窗口响应可用，真正Ctrl+Z/Y已用新job与匹配帧、PNG恢复证明。gui-r2四种API各3 stamp及单Undo、暖D06Z增删/变换与恢复已证；首次Flags=2是验收输入不符profile=6而正确拒绝。随后旧错误仍占标题是产品错误生命周期问题。两次真实GUI drag都只有1 stamp且Cancelled=true，不能称GUI连续多事件通过；raw未启用RIDEV_NOLEGACY，但现有证据未锁定那两次取消的具体消息。另有r1不明来源手势，不能擅归因用户或程序。gui-r2最小化时作者接纳无receipt符合暂停，恢复白屏且显式recover失败未通过；结束前Undo回rev28净零仍无匹配新呈现，不冒恢复成功。该进程正常退出exit0/crash0。以[分域汇总](../tmp/acceptance-0.2.0/gui-r2/r1-before-window-repair-summary.json)及其原件为准。

C c3eb892/B fc5964e窗口修复的[CPU](../tmp/verification/r1-window-repair-cpu-r0/summary.json)/[race](../tmp/verification/r1-window-repair-race-r0/summary.json)各53主27子通过，0失败、2个明确GPU条件跳过，源码保持。gui-r3真实drag按/移/放各1，worker接纳2 stamp且Cancelled=false，Ctrl+Z/Y及原D06Z旋转/Undo的PNG精确恢复；错误profile拒绝原Job保留，新成功及真实帧后当前标题清除旧错。最小化→作者rev7→恢复取得新token8662的completion＋present双门，LastError为空、无日志风暴。这些是根代表窗口证据，不等于所有窗口形状都已通过。

同候选[最大化失败](../tmp/acceptance-0.2.0/gui-r3/maximize-failed.json)保留：尺寸改变而Camera.Revision仍2，B拒绝同版本不同View，后继捕获报告drawable与视口不一致。后续8b782299把正尺寸与相机版本同锁递增，但[gui-r4多次观察](../tmp/acceptance-0.2.0/gui-r4/maximize-camera-churn.json)显示View稳定1707×869时Camera仍逐帧增加到34868、View/成功票据依次落后，捕获等待30秒超时。旧presentation错误token1137/camera2没有被严格当前身份票据取代；[还原原尺寸](../tmp/acceptance-0.2.0/gui-r4/restore-normal-states.json)后相机39320连续三次稳定、LastError自然清空，作者始终rev1/dirty=false。实例最终正常exit0/crash0，见[分域汇总](../tmp/acceptance-0.2.0/gui-r4/window-resize-summary.json)，不能称最大化通过。

静态源码已确认宿主在Tick后按FW持按状态调用零增量Navigate，后者仍重算环绕并无条件SetCamera＋1；该缺口与Camera领先View一代吻合，但旧进程未采到实际HID持按值，不将非客户区或raw状态具体来源写成已证。最终33e03439在宿主及Navigate两层抑制零位移，同值SetCamera幂等；真实参数/尺寸改变仍递增，溢出仍拒绝。尺寸只由owner帧发布框架drawable。B身份保护、currentRenderError及未知Token0分类未改：相机稳定后只有匹配当前身份、尺寸和真实双门的新票据能将非致命帧错降为历史。相关[CPU](../tmp/verification/r1-navigation-cpu-r0/summary.json)/[race](../tmp/verification/r1-navigation-race-r0/summary.json)两包各17主35子通过、0失败/跳过，来源保持。

[最终窗口](../tmp/acceptance-0.2.0/gui-r5/window-navigation-summary.json)已证最大化Camera3/1707×869六次稳定、还原Camera4的PNG与原基线相同、真实browse拖动Camera5停止稳定和API复位Camera6图像相同；作者相机验收期间净0。之后两项净编辑各有真实新帧，GUI SaveAs到新副本、[独立审计](../tmp/acceptance-0.2.0/gui-r5/save-audit.json)和[新PID重开](../tmp/acceptance-0.2.0/reopen-r0/reopen-summary.json)已完成，两个最终实例均exit0/crash0。旧矩阵按来源沿用，不宣称在最终HEAD全套重跑；详[完整范围/保护/旧实例保留](ACCEPTANCE-0.2.0.md)。

完整动态模块的SimulationTick/StateRevision/ResourceGeneration等仍属后续路线；当前作者加环境revision不能证明动态动画/水/昼夜已消费。原生同端点对照仍需真实运行身份与图像/状态，静态研究和V3本机窗口不相互冒充；不扩无关测试或FPS。
