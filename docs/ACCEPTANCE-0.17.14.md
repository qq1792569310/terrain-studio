# 0.17.14／R34 Game标量完整模块限定验收

2026-10-28，R34限定验收通过。正式Game普通纯GEOS、普通混合模型与岸浪派生已接入GEOA-alpha／KMTA完整标量读域及宿主carry；四包类型、CPU与fresh race各24主104子、唯一GPU的324个控点，以及真实产品公开维护、同Doc恢复、Save1独立审计、同EXE新PID冷开Save0、两张产品PNG和两次StrictStop均通过。[根验收复核r1](../tmp/r34-game-scalar-20261028/root/acceptance-review-r1.json)为总事实，当前进度只见[施工计划顶部](CONSTRUCTION-PLAN.md#当前状态)。本轮没有产品或功能门失败；工具诊断纠正另列。完整War3 1.27渲染一致目标保持active，KKWE真实编辑未启动。

## 合同与证据层级

[已封R34计划](R34-NATIVE-SCALAR-PLAN.md)的显式两参`CompileClassicGameScalar`同时选择Game材质与Game标量；`ClassicScalarDomain`、完整DefinitionKey及逻辑源`S(M(L))`与旧入口分离。旧`CompileClassic`／`CompileClassicGame`保持scalar0与原键，SharedKey、RuntimeSourceKey、物理FX原型、RNG及原Stand顺序保持。仅实际严格同源、SharedKey、GEOS目录与策略相符的有向L／M到S关系可复用token，不建立通用alias或重复FX实例。

Game读取当前SEQS跨度，global pair负差只加一次D，零den用mode0，delta／den分别落f32再相除。0..3全部模式保逐f32顺序；mode1先右乘再左乘、最后左积加右积；Hermite按真实裸槽保右键InTan／Value的quirk，Bezier与Horner保实际系数和落值。F1空／单窗口与无编译键不写、F0空窗口默认1及单键按位复制，目的槽保各实例真实前值。opacity变化用carried raw重包，不误清F或继续旧byte。GEOA运算产生的NaN与-0保其已证比较／bits语义，不统一finite拒绝；矩阵、相机、源资格原门不放宽。

宿主是唯一carry owner：普通对象按真实代次／资产／来源／完整键持目录，纯GEOS不分配FX ID；派生沿现effectModel，mixed只取同次publication的`scalarPreF`。接纳前失败整份候选回滚；既有完整逻辑接纳点之后的B失败保已接纳bundle。Game pending／暖恢复新Scene只Freeze重封新attempt，复用原ScalarResult，不再Advance、PrepareScalar、读tick、Stand或抽随机。renderer只消费不可变结果；SampleKey清新增Scalar及现Pub引用，保原definition指针与Equivalent依赖。State／Result不持Definition、pub或before祖先链。

只读投影沿现playback分页和Effects三族首logical条目，复制首geo／layer的raw bits、byte及Info，区分原逻辑pose与外层attempt。查询不再Sample、不导出数组、不新增endpoint／控制输入。此投影本身不是已呈现证明，须与Ready、作业及capture绑定；截图前后较新投影也不冒作截图同sample逐对象读数。

来源依据为[r2快照](../tmp/r34-native-intake-20261028/root/source-snapshot-r2/facts.json)、[补交闭合](../tmp/r34-native-intake-20261028/root/second-intake-complete-r0.json)和计划中的具体原生地址。loader及F冷init／reset／clone两项旧缺口已撤；本轮不重索已交八体或把局部未闭域当全项目共同前置。

## 真实来源与构建

规划基线`a03e9886b46901344bf4aa40baebac5638d90f26`。[完整计划与实现检查点](../tmp/r34-game-scalar-20261028/root/implementation-saved-r0.json)保存40条实际跟踪改动，提交为`54ce4c664c05d9431a9c471b1d44b1109b557a2b`。**本轮全部实际集中编译、CPU／race／GPU、生产构建与公开链均来自该clean提交**，没有用后续测试dirty修复或维护提交替换执行来源。

[生产构建回执](../tmp/r34-game-scalar-20261028/root/product-build-r34-product-r0/build-result.json)记录production ready、exit0、前后来源preserved及CLI／PE版本0.17.14，AMD64／PE32+。实际产品为[terrain-studio-kaiju-v3-0.17.14.exe](../bin/0.17.14/54ce4c664c05d9431a9c471b1d44b1109b557a2b/r34-product-r0/terrain-studio-kaiju-v3-0.17.14.exe)，21094400B、LastWriteTimeUtcTicks=639287803058039713；复制正文逐字节相同。后续本报告与入口维护保存不改变该真实构建来源，也不凭新HEAD要求产品重跑。

[实际工具环境](../tmp/r34-game-scalar-20261028/root/tool-environment-r0/summary.json)确认Go1.26.0 windows/amd64、MinGW15.2、实际任务TEST_TELEMETRY_DIR与off。构建及test.exe／go-work按0.17.14 verification新槽隔离；owner先前只编译自检不充当本次集中执行证据。原地图、R33计划／报告／gold、旧审查与快照继续冻结，根最终复核20件保护原件。

[实际产品输入终审](../tmp/r34-game-scalar-20261028/root/final-product-input-review-r0.json)passed：`product-inputs-after.json`库存817项、含330条测试Go；`selected-inputs-after.json`实际生产选源2113项、0测试Go。路径、大小、ticks零漂移，清理未删改实际生产输入；根据此判定无产品重跑需要，文件hash未计算。

## 独立expected与类型、CPU、race

根先完成[raw结构／逐f32复核r1](../tmp/r34-game-scalar-20261028/root/oracle-scalar-review-r1.json)及[完整oracle复核](../tmp/r34-game-scalar-20261028/root/oracle-review-r0.json)，再执行功能门。独立GPU gold为[a/gpu-expected-r0.json](../tmp/r34-game-scalar-20261028/a/gpu-expected-r0.json)，76602B／ticks639287775559869163；HTTP／地形／保存gold为[a/http-expected-r0.json](../tmp/r34-game-scalar-20261028/a/http-expected-r0.json)，252222B／ticks639287777615268716。均在功能运行前冻结，不由got回填，前后原件未变。

| 实际集中门 | 已执行范围与结果 | 原始汇总 |
|---|---|---|
| 类型编译 | mdx、render、sceneimport、app四包，仅编译，通过 | [r34-types-r0](../tmp/r34-game-scalar-20261028/b/runs/r34-types-r0/summary.json) |
| CPU | 固定4新＋20旧＝24主，104子，4包，全部pass、零skip；全部新增28直接子通过 | [r34-cpu-r0](../tmp/r34-game-scalar-20261028/b/runs/r34-cpu-r0/summary.json) |
| fresh race | 同一24主104子／4包，全部pass、零skip，原始stdout／stderr无DATA RACE | [r34-race-r0](../tmp/r34-game-scalar-20261028/b/runs/r34-race-r0/summary.json) |

4新主与直接子为A `TestR34ClassicGameScalarExecution` 12、B `TestR34GameScalarFrameConsumersAndRecovery` 4、C scene `TestR34SceneImportScalarStrategyAndIdentity` 4、C app `TestR34HostScalarOwnershipAndRecovery` 8。精确24主白名单和子项见已封计划，不扩整仓／FW集合。

本轮实际覆盖源策略与旧键、装载裸槽、冷值、空／单／多键、F no-write、signed回绕与f32 ratio、linear／Hermite／Bezier、finite溢出与负零、opacity／实例carry、pub前F／proof、同FullKey fresh定义、实际报价／引用并集；消费者覆盖普通／派生／mixed、cache、旧packet／push／upload／回调与恢复；宿主覆盖接纳前预算／后部失败回滚、接纳后pending、新attempt不推进、控制锚／global、作者局部重建、暖恢复与新Doc冷态。重复State／Result／lastBundle根由owner callback按allocation identity去重；根数、cap和workspace同源，空chunk不放大预分配，scalar与原Ribbon逻辑步合并守现上界。

CPU执行5.8790255s，fresh race执行13.1436584s，均为所选包执行总门，编译另记；不与独立GPU时间相加，不当物理heap／driver峰值或普通FPS测试。

## 唯一GPU见证

[r34-gpu-r0汇总](../tmp/r34-game-scalar-20261028/b/runs/r34-gpu-r0/summary.json)为1主0子、零skip；唯一`TestR34GameScalarAppearanceGPU`实际512×512、1scene／1copy／1PNG，324控点、ComponentTolerance=0。[实际GPU回执](../bin/0.17.14/verification/r34-gpu-r0/native-scalar-receipt.json)绑定独立oracle、真实Prepare／packet／Receipt／Present；根已看图。执行门2.5499406s，编译另记。

| 事前冻结见证 | Game实际方向与原后级可区分点 |
|---|---|
| 当前SEQ D700、GLBS1000、global900 | 负差加D后零den取左.5，geo127／layer10／combined4；旧period补法为较低combined1 |
| Hermite右字段quirk | 原裸槽给负值，GEOA夹0／byte0；区别旧标准式.5／127 |
| signed整数各落f32后除 | raw3c80803f／byte3，区别旧raw3c808040／byte4，跨既有AlphaRef4 |
| 静态安全控制 | raw.5／127与layer10，combined4，证明对象／材质路径实际可见 |

四区各81点，实际颜色／安全边距／队列及run以回执和独立gold为准，不用图像观感替代字面门。沿既有Filter5／Unshaded与D16路径，未为前级数学改shader。该受控GPU验证V3真实消费及可区分外观，`NativePixelGold=false`；不是原Game配对逐像素或所有NaN payload／设备矩阵证明。

## 公开输入、完整维护与标量值

复用R33／R16入口、启动／身份／严格Stop、A原归档侧车；新图为24总／22正文／2内部，18原正文逐字保护，仅加Water表、拒绝文本、Ready二进制及普通plain0四正文。[实际输入审计](../tmp/r34-game-scalar-20261028/a/input-audit-before-r0.json)通过，同一胜出Water真实Has／Size／Read及有序客户端缺席证据保持。

Ready岸浪1437B为原plain双Stand后加68B mode0／global1常值GEOA；R008实际选择新增`R16/plain0.mdx`1321B，原plain1237B后加84B mode2 GEOA，两键0／700的Value1、In／Out0；原资源／UV／BONE／PIVT不改。R006原mixed1457B及原八作者保持。正式producer到完整资源门，不按后缀或材质名猜Game，也不以unsupported替代NativeRejected。

[公开main结果](../tmp/r34-game-scalar-20261028/root/r34-http-main-r0/result.json)来自PID19340、Doc `e52048d96f62e4f8cf1266bfa7ad2315`。使用现pause、Sequence0、FrameMS350控制R008，在实际只读结果中核Game Hermite raw0.375／byte95，区别旧1／255；不新增opacity／F／seed或派生seek控制。

| 根逐阶段完整复核 | 作者revision | 完整正文 |
|---|---:|---|
| 主Open冷态、公开受控pose | 1 | 289×7B地形与4096 P细格 |
| plateau Stamp及End后 | 2 | 同上，实际M／Scope与P1 |
| Undo | 3 | 同上，回cold独立真值 |
| Redo | 4 | 同上，回最终独立真值 |
| 同Doc新Scene暖恢复 | 4 | 同上，Scene1→2 |
| 新PID／新Doc保存副本冷开 | 1 | 同上，内容等redone，重新设置相同受控pose |

六组完整投影、六组标量复核均通过：地形只改变234／251／268三个点的既定高度字节；P1共4096细格中恰48格10→64，其余全文保持。geometry岸格族8／0／4→6／0／4及Undo／Redo保持，Ready实例始终0／0／4，维护witness与真实局部构造／Draw绑定；原8作者、DOO及特殊尾不变。

| 实际冻结标量 | geo raw bits／byte | 首layer raw bits／byte |
|---|---|---|
| R006混合对照 | 3f800000／255 | 3f800000／255 |
| R008受控Hermite | 3ec00000／95 | 3f800000／255 |
| Ready派生首logical条目 | 3f000000／127 | 3f800000／255 |

普通页按各Doc真实Handle／Asset／SourceKey核，派生按实际id／generation／source及自身时间核，结果含FullKey／Domain／Time／Opacity／preF／Body／Pose。派生不预言进程随机Stand或强统一water时钟；mixed用真实同publication。暖恢复保持已接纳历史及数值，外层attempt可新封；公开读取不再采样。单位测试与只读帧分别承证，较新readout不冒作旧capture同样本。

## Save审计、新PID与图像

主链仅Save1。实际副本为[saved.w3x](../bin/0.17.14/acceptance/r34-r34-http-main-r0/saved.w3x)，139514B；路径双`r34-`来自wrapper对RunName再加前缀的既有规则，是本轮真实路径。[独立保存审计](../tmp/r34-game-scalar-20261028/a/save-audit-r0.json)passed：逻辑Written与实际ByteChanged均仅`war3map.w3e`、`war3map.wpm`。2068B W3E／4112B WPM等完整正文与事前真值匹配；24归档成员、22正文及2内部逐项核，另20未写正文、原460B DOO／8作者／ItemSets／特殊尾与内部未写成员属性保持。runtime scalar／F不入作者或保存，不因新读面新增writer。

[同EXE冷开结果](../tmp/r34-game-scalar-20261028/root/r34-http-cold-r0/result.json)来自新PID212532、新Doc `24e79bbf1bb1158ea6aa7f8553e889b3`，Save0／newPIDCold1。进程创建身份和service session也与main不同，实际EXE文件事实完全相同；重新使用公开控制到R008 Frame350后再次核值和新帧。

跨Doc逐profile32字段实核：R005零差异；R006仅Asset／ModelSourceKey改变；R008仅ModelSourceKey改变、Asset保持。各Doc内exactHandle与本Doc Asset／Source绑定、实际Open SourcePath分别核，不拿暖态Handle当冷态身份。

| 根实际查看的产品PNG | 完成样本 | 文件事实 |
|---|---:|---|
| [暖恢复recovered.png](../bin/0.17.14/acceptance/r34-r34-http-main-r0/recovered.png) | 507 | 1280×780，566897B |
| [冷开cold.png](../bin/0.17.14/acceptance/r34-r34-http-cold-r0/cold.png) | 230 | 1280×780，567128B |

PNG正文、重复服务读取、IHDR与同身份完成Receipt／PNG服务尺寸匹配，消费者与capture前后标量值关联通过；两件均明确`sameSampleScalarReadoutClaim=false`。图像不代WPM全文或原机像素真值，另一个512² GPU PNG只属于受控GPU证据。

[main严格Stop](../tmp/r34-game-scalar-20261028/c/http-r0/stop/r34-main-stop-r0/summary.json)和[cold严格Stop](../tmp/r34-game-scalar-20261028/c/http-r0/stop/r34-cold-stop-r0/summary.json)均`controlled_stop`、identityMatched／serviceSessionVerified／terminatedByThisTool为true；两PID均已终止。该受控停止不冒正常GUI Close、完整宿主析构或device-loss恢复验证。

## 原件与工具纠正

本轮产品与功能门没有失败或产品重跑。以下原件保留，不把工具尚未到目标断言的拒绝记成模型／夹具功能失败，也没有改正式gold：

1. [事前wire SEQS诊断r0](../tmp/r34-game-scalar-20261028/root/oracle-scalar-review-failure-r0.json)：根字节审阅器误将compiled140B当wire132B，未到数值断言。新r1只修审阅步长并撤无效重算，随后算术与完整投影／保存gold复核通过；旧r0原件不覆。
2. [输入CLI路径格式纠正](../tmp/r34-game-scalar-20261028/root/input-audit-cli-correction-r0.json)：审计入口逐字比较参数与Windows filepath.Join路径，README正斜线例被拒，正文审计尚未开始且无报告。根仅将fixture／expected实参换为Windows反斜线绝对路径后通过，未改输入、工具、gold或产品。
3. [根PNG尺寸假设纠正](../tmp/r34-game-scalar-20261028/root/acceptance-review-tool-correction-r0.json)：根r0误以启动1280×800窗口等于帧缓冲。r1改按IHDR、Receipt和服务尺寸三者一致核实际1280×780；本轮未承诺窗口尺寸即PNG尺寸，不改产品／expected，不重跑产品。
4. [清理预检求和纠正](../tmp/r34-game-scalar-20261028/root/cleanup-tool-correction-r0.json)：PowerShell的Measure-Object -Property不能按OrderedDictionary键取bytes，r0在写计划及任何删除前停止。r1显式投影bytes后按同一白名单／路径／空目录门通过；不改产品或expected，不触旧轮次。

## 未运行边界与收口

- 本轮只执行已封24主／四包及唯一GPU，不跑整仓／FW全套、R26两万实例或额外GPU／浮点／设备大矩阵，不给普通FPS或物理内存峰值结论。
- 支持域内的Game GEOA-alpha／KMTA与状态完整链通过，不等于全部原生渲染。无原Game配对像素、全部MXCSR／x87环境或KMTA全部NaN payload指令证明；KMTA非有限边界仍限已交伪码及byte消费者层。
- 一般Game时间producer、普通CDoodads出生／完成dispatcher／factory、环境、PREM、附件、局部灯等分别保既有未闭范围，不据本轮alpha外推，不恢复代理原机／PE取证。
- 未新增GUI编辑验收、正常GUI关闭或真实device-loss矩阵；KKWE真实编辑未启动。继续以具名、真实可达的原生渲染差异作证据与源码审查，不预设下一轮产品范围、API或新版本。
- [清理实际回执r1](../tmp/r34-game-scalar-20261028/root/cleanup-result-r1.json)completed=true：删除本轮16件测试EXE共437418228B及15个空工作／父目录，无递归删除，旧轮次不动。GPU PNG／Receipt、输入工具EXE及runtime、生产EXE／资源、产品PNG／Save副本与tmp原件保留；这是限定verification清理，不冒整个版本目录已删或额外功能通过。

本报告及施工索引、README入口仅作限定验收维护；根后续串行保存不替换clean54ce真实执行来源。完整目标继续active，本轮限定收口不标整体目标完成。
