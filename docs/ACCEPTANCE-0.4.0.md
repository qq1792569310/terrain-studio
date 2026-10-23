# 0.4.0 / R3限定检查点验收记录

2026-10-23。**经典动态主网格限定链已完成分源CPU/race、实际Vulkan、代表真实GUI/API播放与编辑、唯一GUI SaveAs审计和同EXE新PID重开。GUI“动作内毫秒定位”输入未验成，仍是明确未验项；本记录不声明0.4全部计划门或完整War3/KKWE 1:1已经完成。**根将在独立维护提交后生成bin封存清单，本稿不预填其SHA，也不因文档维护重建EXE。旧[0.3.0](ACCEPTANCE-0.3.0.md)、[0.2.0](ACCEPTANCE-0.2.0.md)、[0.1.0](ACCEPTANCE-0.1.0.md)验收及失败原件保持。

## 产品身份与限定范围

最终产品来源`cfb61165d285a1e22562575edc1dbec41632f34a`。[production r1](../tmp/build/r3-production-r1/build-result.json)为0.4.0、固定PE 0.4.0.0，15,864,320B，SHA256 `313549e3eea956d247a202ca3a31c9840a1fe2aa534dbaf56249d75e7846892f`；[EXE](../bin/0.4.0/cfb61165d285a1e22562575edc1dbec41632f34a/r3-production-r1/terrain-studio-kaiju-v3-0.4.0.exe)按来源独立存放。FW仍为`7f68f14cca44633ca5b85c2193262bd2bedddab8`，libs仍为`14ec049b64064ce7a2abd4679acbd2b5b00ba3ae`。

本批承接[R3规格](R3-CLASSIC-MODEL-PLAN.md)：完整冷定义与全可达纹理、源身份和登记序、节点/矩阵组/GEOA/材质/TXAN、模型队列与冻结页、独立编辑器时钟和播放控制、动态对象局部编辑及同Doc恢复。实际Western冷目录为512条profile、312条可编辑；不支持的RenderMode、sphere、无BONE特殊HANIM、FX/附件/灯等消费者仍准确分类，主网格可预览不自动授权作者写。不是所有MDX或所有地图效果已经开放。

[窗口汇总](../tmp/acceptance-0.4.0/window-summary-r0.json)SHA256 `a9bab4ebd85e1d7b78989d0fe6f281366d662991d1d5babc5f71a41cfb198b4d`绑定下列实际回执。维护时已读gui-r0/reopen-r0全部101份顶层JSON并核所引PNG；[维护输入索引](../tmp/r3-20261023/c-integration/document-acceptance-r0/acceptance-inputs-r0.json)记录身份，未读取session/observe连接凭据。

## 分源开发、失败与复验

计划检查点为08e38e0；完整源码开发检查点为2aa9359、1d67957、94d2fc7、ea2a1b6。A[最终21路径](../tmp/r3-20261023/a-research/source-ready-r1.json)、B[完整42路径/SPV](../tmp/r3-20261023/b-research/source-ready-r0.json)、C[29产品/合同路径与9文档](../tmp/r3-20261023/c-integration/source-ready-r0.json)是交付身份，运行结果分别如下。

| 来源与门 | 实际结果与证据 |
| --- | --- |
| shader r0 → 37e806f / r1 | r0两模型入口编译失败；修复不合法的全局const初始化后，r1两次编译、两次SPIR-V校验均exit0。[r0](../tmp/verification/r3-shader-r0/result.json)、[r1](../tmp/verification/r3-shader-r1/result.json)保留；不是GPU或窗口证明 |
| 37e806f 首CPU/race | 各110主：106通过、4失败、0跳过；子项79通过、1失败，无race报告，来源保持。[CPU](../tmp/verification/r3-cpu-r0/summary.json)、[race](../tmp/verification/r3-race-r0/summary.json) |
| 37e806f 实际GPU r0 | 1主失败、0跳过。已真实创建设备、提交/读回，在迟到旧模型帧断言失败。[回执](../tmp/verification/r3-gpu-r0/summary.json)/[原日志](../tmp/verification/r3-gpu-r0/go-test.stdout.log)；回执actualGPUExecuted=false表示主门未通过，不能说未运行 |
| 19969dc 修复CPU/race | `19969dc57643723e9cf7cd83080f5f72cb40adcc`，仅8个修订/共用夹具直接主合同、17子项全部通过，0失败/跳过。[CPU](../tmp/verification/r3-repair-cpu-r0/summary.json)、[race](../tmp/verification/r3-repair-race-r0/summary.json) |
| 19969dc 实际GPU r1 | 1主失败、0跳过，alpha192边界暴露真实数值域问题。[回执](../tmp/verification/r3-gpu-r1/summary.json)/[原日志](../tmp/verification/r3-gpu-r1/go-test.stdout.log)保留，不移记为夹具错误 |
| cfb6116 alpha编码与shader r2 | CPU/race各`TestR3RendererMaterialAlphaReferenceEncoding` 1主13子全部通过，0失败/跳过；[CPU](../tmp/verification/r3-alpha-cpu-r0/summary.json)、[race](../tmp/verification/r3-alpha-race-r0/summary.json)。仅改动fragment重新[编译＋校验](../tmp/verification/r3-shader-r2/result.json)，两项均exit0，未重编未改vertex |
| cfb6116 完整实际GPU r2 | `TestR3RendererActualVulkanClassicPipeline` 1主通过、0跳过。[回执](../tmp/verification/r3-gpu-r2/summary.json)/[原日志](../tmp/verification/r3-gpu-r2/go-test.stdout.log)；真实3 flight各槽均完成，包含材质/alpha读回、冻结旧包、完整身份与同Doc新owner恢复 |

四个首CPU失败中，A的DontInherit合同原预期漏掉“先平移、后恢复列长”的顺序；[修复](../tmp/r3-20261023/a-research/repair-dni-r0.md)使用已有独立V2执行reference与字面矩阵控例，生产数学未改。C的三个恢复合同共用仅Key的错误纹理夹具；[修复](../tmp/r3-20261023/c-integration/app-sampler-repair-r0/ready-r0.json)将地表与模型身份分开，补真实mip/采样，并新增五种缺失/错模式/错flags反例，生产导入与严格校验未改。B的[GPU r0合同修复](../tmp/r3-20261023/b-research/gpu-repair-ready-r0.json)在真实排空后冻结LastPresented完整基线，修正“预订capture必须等于当前latest”的错误假设，保旧包像素、上传范围和真实迟到回调的精确比较。

GPU r1的alpha失败属于生产修复：[最终交接](../tmp/r3-20261023/b-research/alpha-repair-ready-r0.json)将最终alpha以`precise ×255`回到原整数AlphaRef域再做GEQUAL；没有epsilon、round/floor或扩大容差。独立CPU读实际push word，GPU分别核texture alpha及source opacity的3/4、191/192边界。原单draw内点1 code、双层2 code与事前排除2px边带不变；该固定夹具容差不等于整场景原生像素等效。

CPU与race不相加，8主含原失败及共享夹具旧直连，也不能与110主直接求和；未变域按37e806f来源沿用。最终cfb6116只执行所列alpha窄CPU/race及完整GPU，未声称最终HEAD全矩阵重跑。每轮来源前后保持与原始失败记录均保留。

## 代表窗口、播放与暖编辑

gui-r0/[PID164296身份](../tmp/acceptance-0.4.0/gui-r0/attach-identity.json)绑定上述同EXE；作者DocID为`ab784a1edac1514a81c4b8c3b750fa4e`。GUI鼠标新增BTtw/0使作者rev1→2、17258→17259行，随后实际选择该对象、动作列表双击Stand Hit、暂停、×2及继续均有新作业和当前双门票据。见[GUI新增](../tmp/acceptance-0.4.0/gui-r0/gui-tree-add-r0.json)、[动作作业](../tmp/acceptance-0.4.0/gui-r0/gui-hit-action-job-r0.json)、[暂停](../tmp/acceptance-0.4.0/gui-r0/gui-pause-r0.json)、[倍率](../tmp/acceptance-0.4.0/gui-r0/gui-speed2-settled-r0.json)、[继续](../tmp/acceptance-0.4.0/gui-r0/gui-resume-r0.json)。继续后两个实际sample画面发生变化，未以作者revision代替动态结果。

| 操作与输入层 | 已执行证据与边界 |
| --- | --- |
| 真实SEQS与API定帧 | BTtw/0的stand=167..1167、stand hit=1300..1600、death=1833..3333、Birth=6667..66667，四项Flags均1，即nonloop。[源序列页](../tmp/acceptance-0.4.0/gui-r0/bttw0-sequences-before-r0.json)、[端点/中点PNG交叉表](../tmp/acceptance-0.4.0/gui-r0/action-frame-results-r0.json)及各capture明确sample身份；API定位/实际PNG通过不替代GUI定位输入 |
| 最小化与恢复，GUI | [最小化两次采样](../tmp/acceptance-0.4.0/gui-r0/minimize-frozen-r0.json)的TimelineMS/GlobalElapsedMS保持260295、SampleSerial保持11275，Suspended=true；[还原](../tmp/acceptance-0.4.0/gui-r0/minimize-restored-r0.json)后新sample继续且无LastError。进入/退出之间允许正常一帧时间，不补最小化墙钟间隔 |
| 暖变换/Undo/Redo，API | 作者rev3/4/5；位置、角度、缩放按局部链变更，原Stand Hit 1450相位与SimulationRevision保持，Undo前后与Redo往返PNG分别精确相同。[完整对照](../tmp/acceptance-0.4.0/gui-r0/warm-transform-result-r0.json)；不将API变换称作GUI变换输入 |
| 删除/Undo，API | rev6/7，同Handle恢复；删除撤销按已定新运行体政策回默认Stand起点167，而非继承删除前1450相位。[对照](../tmp/acceptance-0.4.0/gui-r0/warm-resurrection-result-r0.json)。这是V3编辑器生命周期政策，不冒游戏状态机 |
| 同Doc恢复，API | 作者rev7/历史不变，Scene换代；clock、倍率、暂停及选定Birth姿态保留，新sample及完整PNG相同。[恢复结果](../tmp/acceptance-0.4.0/gui-r0/recover-result-r0.json)checks全部true。未Apply tail等失败分支由上述CPU/GPU证明，不将本次无失败尾部样本冒完整异常实机矩阵 |
| 保存后再播放，API | [保存后对照](../tmp/acceptance-0.4.0/gui-r0/saved-clean-playback-result-r0.json)证明作者、savedRevision及Dirty=false保持；只改运行态，不产生作者Undo项或额外保存写集 |

暂停时sample序号仍可因重新准备/截帧增加，不等于模拟时间推进。正常播放的LastPresented可落后desired/latest一个sample；捕获绑定自身冻结sample，不能要求它永远追上latest。实际票据包含作者、相机、环境、SimulationRevision、SampleSerial及精确时间，completion与present先后不固定，两者齐全才算新画面。

GUI新增只记录Job UTC端点，不把自动化UI观察总耗时当响应性能。API暖变换、Undo、Redo、删除、删除Undo的外部单调请求至完成轮询样本分别约334.05/320.24/276.63/315.71/343.94ms，含HTTP/轮询，不是输入到光子/FPS、KKWE等速或稳定分位数；PNG另列，CPU/GPU包含项不相加。完整分段见窗口汇总timing。

## 显著未验项：GUI动作内毫秒定位

[原现场](../tmp/acceptance-0.4.0/gui-r0/gui-seek-input-limit-r0.json)尝试1450、Edit仍为1300：工具再次以主窗为目标发送type_text时激活父窗，没有提交定位。**GUI seek输入未通过，API seek与定帧PNG不能代替。**[只读焦点/坐标审查](../tmp/r3-20261023/c-integration/picker-focus-audit-r0/review-r0.md)确认picker是固定屏幕位置的owned工具窗，已有Edit→Enter路径，未见逐帧强夺焦点的产品链；没有据此确认产品键盘故障，也没有编造产品修复。该项随限定检查点明确保留，待实际能送达picker/Edit的输入条件下另验，不能把本报告标题理解为全部GUI门闭合。

## 唯一GUI SaveAs、独立审计与新PID

作者最终rev7的净变化只有新增BTtw/0一行，原对象和地形未改；见[保存前作者](../tmp/acceptance-0.4.0/gui-r0/save-final-author-r0.json)。[外部期望](../tmp/acceptance-0.4.0/gui-r0/save-expected-r0.json)于[prepare](../tmp/acceptance-0.4.0/gui-r0/save-prepared-r0.json)前固定，07:47:35Z完成prepare；随后真实GUI另存新路径，[Save Job](../tmp/acceptance-0.4.0/gui-r0/gui-save-r0.json)在07:50:36.332Z completed、savedRevision7、Dirty=false，授权写集仅`war3map.doo`。保存Job本身不要求呈现Receipt，保存后的播放画面另由capture证明。

[副本](../bin/0.4.0/acceptance/r3-r0/western-r3-edited.w3x)为233,170,699B，SHA256 `11f82dd3c68ca9bd08767d6d6cb1e1777738f163007889d2855bc936fd782301`。[独立audit](../tmp/acceptance-0.4.0/gui-r0/save-audit-r0.json)ok=true/errors=[]：DOO整成员匹配期望、原17258行逐字节保持、1新行完整持久floatbits/Flags/Life/CreationNumber一致，8B特殊尾保持；W3E整成员与原图相同，WPM/SHD等非写项保持。归档rawEntriesChecked3145、unresolvedChecked3143是重叠口径，不相加；512B前缀、无名块保持，internalChanges=[]，唯一writtenFlagChanges属于授权DOO，不冒其它用户成员修改。播放时钟/相位不序列化，RuntimeAngle不另写盘。

同EXE[新PID150532](../tmp/acceptance-0.4.0/reopen-r0/attach-identity.json)打开唯一副本，新DocID`5b4dacd9ae8a9523024cd8a9a6f5167c`、rev=saved1、17259行、Dirty=false、history0、无Undo/Redo。[冷重开结果](../tmp/acceptance-0.4.0/reopen-r0/cold-reopen-result-r0.json)核新对象原位置/角度/比例floatbits、默认动作及倍率。首次观察时冷clock已运行约24秒，默认nonloop Stand已到End1167，不冒实机观察到恰好0ms；未继承旧PID暂停/×2/Birth锚点。新PID随后用API暂停取图，运行中的跨PID画面不强制同相位PNG相等。

两个实例均正常退出：[PID164296](../tmp/acceptance-0.4.0/gui-r0/exit.json)于07:51:43.026Z exit0/crash0，[PID150532](../tmp/acceptance-0.4.0/reopen-r0/exit.json)于07:53:38.154Z exit0/crash0。最终[21项保护](../tmp/acceptance-0.4.0/protected-inputs-after-r0.json)SHA256 `4a3e21ba99cc5bb2189d365d07d8657378086f15b211607c7203ab265743297b`，allPreserved=true，另有新增V2独立reference的只读保持；V2 config仅哈希未读内容。原Western SHA始终`62aa60a66f802d79567d9600913f75ee75a12af90f7e728340c426515404bfee`。

## 当前结论与继续路线

本检查点证明上列经典主网格、编辑器播放/有限暖编辑和保存链，并显著保留GUI seek未验项；不宣称完整V3、KKWE同场景原生像素/性能oracle、普通FPS、全部冷加载响应或所有资产支持。下一候选仅为真实KKWE可编辑视口的模型调度/暂停复用，仍在只读准备，未授权产品实施。水、专用悬崖/坡道、岸浪、荒芜、FX/附件/灯、完整环境和其它原生编辑目标继续当前总路线；全进程共享RNG/地形随机一致性也未取消，不为本批无RNG sampler补称已经覆盖。单位/物品编辑与整游戏脚本不自动扩大。
