# 0.17.18／R39 Game普通GEOS完整排序键限定验收

2026-10-29，[根功能汇总](../tmp/r39-game-geos-sort-key-20261029/root/functional-acceptance-r0.json)确认本轮限定门通过：CPU与fresh race各26主52直接子、四包16执行组，唯一405点GPU，实际0.17.18产品，公开四态维护／同Doc暖恢复／Save1、25成员独立保存审计、同EXE新PID冷开Save0、两张产品PNG及两次StrictStop。最终CPU／race／GPU／产品／HTTP实际来源均为clean c8ac42788b4e95c8e685dde4014ba11ef87319ab；首类型与输入侧车仍记其实际clean c4eaf5751dd6fe9a30b53bab83e35c6c15a1c396，后置维护提交不替换这些来源。

[精确清理](../tmp/r39-game-geos-sort-key-20261029/root/cleanup-result-r0.json)及[收口复核](../tmp/r39-game-geos-sort-key-20261029/root/closeout-input-check-r0.json)随后通过。本轮功能与清理已限定闭合，六页验收文档由根最后审定并串行保存；完整目标fullGoalComplete=false，KKWE真实编辑未启动。唯一当前状态见[施工顶部](CONSTRUCTION-PLAN.md#当前状态)。

## 限定实现与真实来源

[R39合同](R39-GAME-GEOS-SORT-KEY-PLAN.md)完成源extent中点→逐f32 WORLD→差／平方和→既有24B kind0队列项→原比较器／CRT→实际GEOS draw完整数值链。六个raw extent分量须finite；同号有限大值之和生成的±Inf源中心由私有元数据保留，NaN可在后续WORLD派生，不把它误判为坏raw或删掉几何。Game路径按原逐步float32顺序计算，Legacy公开SortCenter资格及数学保持。

SourceAssetParseABI升2；ClassicCompilerABI1、Legacy完整键、SharedKey、RuntimeSource及FX物理正文保持。Game M2完整定义、逻辑material-source-v2与scene cache material=game-d3d9-v2同步，外层S1／N2 tag保原并承接新身份；普通与真实派生共正式producer，纯FX仍用既有canonical物理槽和逻辑view。snapshot／恢复继续按完整Asset／Source／FullKey接纳，未建立M1↔M2别名。源解析新增16B无指针私有GEOS元数据；7n只是既有Quote逻辑组件的保守延展，不是全域Go heap／驱动物理峰值证明。没有新增公共API、State、DTO、controller、clock或排序字readout。

| 来源层 | 实际记录 |
|---|---|
| 计划与完整实现／首类型和输入侧车 | clean c4eaf5751dd6fe9a30b53bab83e35c6c15a1c396；首CPU失败也属于该来源。 |
| 首轮输入前提修复／第二CPU | clean 0fa42b861fe6b288adc49c88325ca7b39fb65cf2；第二次失败原件保留。 |
| 最终功能与生产构建 | clean c8ac42788b4e95c8e685dde4014ba11ef87319ab；源守卫前后保持。 |
| 验收维护 | 本报告及五页维护不重建产品，不替换实际选源、命令或失败原件。 |

[生产构建](../tmp/r39-game-geos-sort-key-20261029/root/product-build-r39-product-r0/build-result.json)通过：[EXE](../bin/0.17.18/c8ac42788b4e95c8e685dde4014ba11ef87319ab/r39-product-r0/terrain-studio-kaiju-v3-0.17.18.exe)21130752B，LastWriteTimeUtcTicks=639288253132567767；CLI／PE／应用均0.17.18，AMD64／PE32+，复制正文逐字节相等。实际14个SPV embed中包含model／pre2／ribbon三个vertex SPV，未重生成未变shader，也未计算程序文件hash。

环境按[实际工具核对](../tmp/r39-game-geos-sort-key-20261029/root/tool-environment-r0/summary.json)及构建回执分层：Go1.26.0 windows/amd64、x64 GCC（x86_64-w64-mingw32），actual GOTELEMETRYDIR为本轮root/tool-environment-r0/telemetry且off。生产build-result的childEnvironment实际GOCACHE为tmp/tool-cache/go-build，GOMODCACHE为tmp/tool-cache/gopath/pkg/mod；不把工具准备环境的bin/_cache写成最终Context实际cache。生产GOTMPDIR requested=actual，位于bin/0.17.18/verification/r39-product-r0/go-work。

## 事前期望与集中门

独立[CPU oracle](../tmp/r39-game-geos-sort-key-20261029/a/cpu-expected-r0.json)23311B、[GPU oracle](../tmp/r39-game-geos-sort-key-20261029/a/gpu-expected-r0.json)89316B、[HTTP oracle](../tmp/r39-game-geos-sort-key-20261029/a/http-expected-r0.json)243387B均在功能前冻结，三份最终元信息保持，没有从got回填gold。owner仅格式／静态；集中编译和功能由根执行。

| 实际门 | 结果与范围 | 原始命令／回执 |
|---|---|---|
| 首类型r0 | mdx、render、sceneimport、app四包compileOnly通过，未执行测试函数；来源clean c4eaf575。 | [r39-type-r0](../tmp/r39-game-geos-sort-key-20261029/b/runs/r39-type-r0/summary.json) |
| CPU r2 | 26主52直接子／四包16组全pass，零fail／skip；执行24.9488267s，共享180s预算，编译另记。 | [r39-cpu-r2](../tmp/r39-game-geos-sort-key-20261029/b/runs/r39-cpu-r2/summary.json) |
| fresh race r0 | 同26主52直接子／四包16组全pass，零fail／skip，无DATA RACE；执行167.9125488s，共享600s预算，编译另记。 | [r39-race-r0](../tmp/r39-game-geos-sort-key-20261029/b/runs/r39-race-r0/summary.json) |
| 唯一GPU r0 | TestR39GameGEOSSortKeyGPU，1主0子、零skip；512²、1scene／1imagecopy／1PNG，405／405点按事前容差通过；执行2.8071522s。 | [r39-gpu-r0](../tmp/r39-game-geos-sort-key-20261029/b/runs/r39-gpu-r0/summary.json)、[Receipt](../bin/0.17.18/verification/r39-gpu-r0/geos-sort-key-receipt.json) |
| 输入generate／audit | 25总／23正文／2内部，18原＋5新，原8作者／512B前缀保持；不执行产品。 | [generate](../tmp/r39-game-geos-sort-key-20261029/a/input-generate-r0.json)、[输入审计](../tmp/r39-game-geos-sort-key-20261029/a/input-audit-before-r0.json) |

[定向runner](../tmp/r39-game-geos-sort-key-20261029/b/run-related-r0.ps1)和[固定选择](../tmp/r39-game-geos-sort-key-20261029/b/selection-r0.json)保实际commands／runs、cwd、退出及逐组JSON计数。同包只编译一次，full-main与具名partial-main分别执行，各组只用总预算余量；16是执行组数，唯一包数为4。未选的旧子与其它测试没有被计为本轮通过，也未运行全仓／FW。CPU中既有宿主隔离scheduled消费者的边界保原，真实scheduled M／Scope／P1／保存另由产品链承证；执行耗时不作性能结论。

GPU实际5资产／5对象／9GEOS、q20=0、q24=9，modelRuns9＋ground4=13，storage为9×192=1728B。P0为真实Game111、P1为真实Legacy000，其余为Game111；不是只改NodeDomain伪装Legacy。五个9×9 patch共405点，仅P0／P1两混合区四通道容差1，其余三个patch容差0；实际目标clear固定RGBA(0,0,0,255)，405分母不含额外背景样点。未在失败后放宽。

P0／P1证明float32距离与原CRT在同输入下产生不同可见层序；P2／P3覆盖finite源中点溢出及finite WORLD中间溢出派生NaN键，P4保有限邻居。实际原WORD、队列、Runs、完整receipt与可见输出共同核验。根已看[GPU原图](../bin/0.17.18/verification/r39-gpu-r0/geos-sort-key.png)，NativePixelGold=false；NaN只承证类别及实际冻结产物传输，不冒原机payload或D3D配对像素。

## 公开HTTP维护、保存与新PID冷开

沿R38输入只补两个资源的五个word：1245B plain0首filter由0改2及主extent.x两词设finite Max，1860B ReadyShore仅同两extent词；其它raw节点名、序列／scalar期望、8作者与25成员结构保持。独立raw walker核真实跨度和原长度，既有坏KGRT父链未被当成本轮排序数值证据。HTTP只按现Handle／Asset／Source／Time／Scalar头／Ready／Receipt读面承证；完整排序word与数值、可见层序由CPU／GPU另证，没有新增矩阵或排序readout。

[主流程](../tmp/r39-game-geos-sort-key-20261029/root/http-main-r0/result.json)PID212236完成真实冷／after／Undo／Redo四态289×7B、4096格WPM／P1、三点[234,251,268]与48cells变化，核实际后继M／Scope／History及局部派生。同Doc新Scene暖恢复后形成完成且Present的新PNG，再Save1。两个受控普通对象均先到不同中间Frame再真seek500并paused，公共GlobalElapsedMS900；共同publication的ClassicInput视觉Time与公开global分域，未给scalar强填900，也不声称所有Time完全相同。

| 产品帧 | 实际身份与样本 | 产品PNG |
|---|---|---|
| 主进程同Doc暖恢复后 | Doc198043fdb779402c999a33c65868e635，revision4，capture sample447 | [recovered.png](../bin/0.17.18/acceptance/r39-http-main-r0/recovered.png)，566805B，1280×780 |
| 同EXE新PID打开saved | Doc1e30b22d54a546825662b47930cd859e，revision1，capture sample228 | [cold.png](../bin/0.17.18/acceptance/r39-http-cold-r0/cold.png)，566896B，1280×780 |

capture前后Scalar页包围实际样本，DTO与PNG不冒同一SampleSerial。IHDR／Receipt／服务尺寸均1280×780，服务重复PNG正文与文件逐字节相符；1280×800启动窗口参数不是帧缓冲尺寸。根实际看过两张产品图及GPU图，图像不替代同身份新帧与作者／保存核验。

主Save1生成139996B的[saved.w3x](../bin/0.17.18/acceptance/r39-http-main-r0/saved.w3x)；[独立保存审计](../tmp/r39-game-geos-sort-key-20261029/a/save-audit-r0.json)通过25全成员，唯一LogicalWritten与ByteChanged均为war3map.w3e／war3map.wpm。W3E等于redone、WPM匹配P1，DOO原文／8作者／特殊尾、512B前缀、全部资源及其它未写正文保持；内部成员按独立审计的布局／元信息边界核验。运行排序元数据、scalar、pose与publication没有成为writer。

[冷流程](../tmp/r39-game-geos-sort-key-20261029/root/http-cold-r0/result.json)PID220584使用同一EXE、新创建FILETIME／service session及新Doc打开该副本，完成同目标控制和第二张PNG，Save0。主／冷创建FILETIME分别134377024012587612／134377026145121470，session分别1172e97b8b168b4fa9ff90be3f88d1ed／5429a8642739627ff14c9c2f485ec85a；未复用暖实例冒冷开。

跨Doc原32字段投影仍按事前允许集：R005无差，R006仅Asset／ModelSourceKey变化，R008仅ModelSourceKey变化且Asset相等。本轮相对R38 raw键改变不等于同轮跨Doc扩大例外。每Doc真实Handle／Asset／Source门保持，没有从got增补允许字段。

[主StrictStop](../tmp/r39-game-geos-sort-key-20261029/c/http-r0/stop/main-stop-r0/summary.json)及[冷StrictStop](../tmp/r39-game-geos-sort-key-20261029/c/http-r0/stop/cold-stop-r0/summary.json)均controlled_stop，identityMatched／serviceSessionVerified／terminatedByThisTool为true；外层两启动命令随后正常退出0。来源／EXE大小与mtime、同一真实句柄的PID／创建时刻／镜像／OS会话及服务session均保严格门。helper编译根为bin/0.17.18/verification/r39-http-helpers；该证据不替代正常GUI Close或device-loss。

## 两轮失败与输入前提修复

[CPU r0](../tmp/r39-game-geos-sort-key-20261029/b/runs/r39-cpu-r0/summary.json)来自clean c4eaf575，16组收齐，23／26主、47／52直接子通过；五个新子失败，旧22主36子全过，执行24.1284758s。[B r1源证](../tmp/r39-game-geos-sort-key-20261029/b/repair-facts-r1.json)和[C r1源证](../tmp/r39-game-geos-sort-key-20261029/c/repair-facts-r1.json)定位为输入前提错误：

- B暖恢复helper默认重建Eye=(0,0,1000)，原反例Eye=(0,0,0)。恢复后先设回原view再比较，原token／完整目录／24B字断言全保留。
- B把普通Time的global同域断言套到共同publication。改为分别核preview header900与同pub视觉Time／Scalar，不修改pub或给视觉Time回填900。
- C同Doc恢复夹具漏BindNativePoints；补正式Native与Pathing接纳，产品缺根门保留。
- C两个app子都把effects=true／ordinary=true交给要求三族完整声明槽的R33 helper。普通分支改用既有合法R36完整母本，派生分支仍保R33各族真实完整槽，未伪造或减少槽。

首修复保存clean 0fa42b86后，[CPU r1](../tmp/r39-game-geos-sort-key-20261029/b/runs/r39-cpu-r1/summary.json)仍完整收齐16组，24／26主、50／52子通过，余两新子失败，执行24.3085501s。[B r2](../tmp/r39-game-geos-sort-key-20261029/b/repair-facts-r2.json)证明所用PRE2源只Head，8粒子各4顶点／6索引，应为32／48；原64／96字面属于Head+Tail，不能套到该夹具。按原声明、公开编译策略和旧reference独立推导后修正测试，并保Head资格、粒子数、完整packet／WORD／FX槽断言，不从got回填三oracle。

[C r2](../tmp/r39-game-geos-sort-key-20261029/c/repair-facts-r2.json)进一步定位完整拓扑恢复的后段：import.go:539–541读取doc.TerrainRuntime，而新夹具只绑定Native／Pathing，nil terrainRuntime返回ErrUnsupported。补齐既有R30完整Catalog／Surface／Materials／Schedule／Blight／CliffRules／Limits接纳、必要SpecialUniverse及accepted Surface／Blight回写；不加TerrainPolicy／Manifest机制，不删生产恢复门或缩SameResources断言。

另有启动前静态发现：launch／stop原固定ticks仍是R38 helper，而实际加载本轮副本。C只绑定已封R39 helper真实bytes／ticks，加载前后守卫及原身份门保留；产品尚未启动时修正，不是一轮HTTP失败。两轮CPU均未超共享180s预算；generic计数／预算合并错误不能解释成超时。修齐保存clean c8ac4278后最终CPU／race及全部后续门通过。原失败、修正事实与三份独立oracle保持，未以生产修复、改金值或放宽断言消除这些输入前提错误。

## 精确清理与保留

[cleanup-result-r0](../tmp/r39-game-geos-sort-key-20261029/root/cleanup-result-r0.json)ready=true，非递归删除本轮21个.test.exe共560637802B及9个空go-work。[收口复核](../tmp/r39-game-geos-sort-key-20261029/root/closeout-input-check-r0.json)确认21个测试EXE无残留、9空目录已清，旧102＋新13共115项文件元信息保持；当时本轮tmp16981927B，低于32MiB。

生产EXE、输入侧车／地图／fixture／expected、saved、三张PNG、GPU Receipt、三oracle、日志与失败原件均保留；不把新13件守卫泛称全部持久DLL逐件核对。R37Touched=false，被自动审批拒绝的旧R37清理未重试、未借本轮授权删除或改写。C只做文档静态核对，本轮清理由根完成。

## 未运行与后续边界

未选旧子、全仓／FW、其它大GPU矩阵、普通FPS、GUI编辑、正常Close／device-loss及物理Go heap／driver峰值均未验。本轮无原Game／PE／IDA新取证；MXCSR／FTZ／DAZ／异常、NaN payload、原CRT末位、原机配对像素和完整War3 1:1仍未闭。既有GUI保留，地形作者与验收仍走HTTP／MCP。

[TXAN新接收](../tmp/r39-game-geos-sort-key-20261029/root/txan-next-intake-r0.json)绑定研究库8dc91d666a884e13a09ad1802ec87226c81ae2d2的59篇及789BF0／7895C0两体；[只读补充r2](../tmp/native-render-gap-audit-20261029-r1/a/txan-supplement-r2.md)确认当前界定的TXAN读侧数值→普通GEOS UV外部算法缺项为0。下一步仅做可信内部UV IEEE消费、sample proof／snapshot／恢复身份的完整设计，尚未实现或验收；不再向人索这两体，也不把有限键UV特殊值政策冒成已有节点位置安全门。

M+0x18用户尚未补交，不重问，也不作本轮或总目标共同阻断。天气Game实际生产输入／创建条件及其它域仍沿[R17台账](R17-EXISTING-EVIDENCE-INTAKE.md)原分域边界；本报告不授下一轮产品白名单、API或预算。先完成War3真实渲染，再推进KKWE真实编辑，完整目标继续active。
