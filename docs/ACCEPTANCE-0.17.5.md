# 0.17.5／R25限定验收

2026-10-27，R25的case6组合笔刷、真实M热调用／独立0008调度、Mode1正常空rules域及其作者→直接派生→历史／暖恢复→保存审计／新PID冷开限定闭环通过。当前进度与后续授权只维护在[唯一状态表](CONSTRUCTION-PLAN.md#当前状态)，合同见[R25计划](R25-COMPOSITE-BRUSH-PLAN.md)。完整War3 1.27渲染一致与KKWE真实编辑总目标仍未完成；后续先做War3渲染源审，达成一致后再做KKWE编辑。

最终主实例为PNG1／Save1／新PID cold1；另有旧main-r3的PNG1／Save1且独立保存审计失败，本次所有尝试累计PNG2／Save2。旧失败不回填通过，准备件、CPU、事前gold、真实帧、图像查看和存盘各按实际层级使用。

## 构建来源与改动边界

计划与完整实现检查点为`5d491905aee2ce1cc92ff3ea6ac043b80463a8ee`；本次接续及实际产品构建HEAD为`adee87e891630201f51a82396eaf3939aed9b0c8`。根核两者间仅维护文档变化，生产实现未再修改。后续工具修复、输入重生成和本报告维护均未重建产品，不将未来修复／验收提交替代实际构建来源。

[实际production构建回执](../tmp/r25-resume-20261027/root/product-build-r0/build-result.json)为ready=true、exit0、source.preserved=true，2111项实际选源按路径／大小／mtime前后保持。构建时10项dirty如下；它们不是构建后的报告状态：

- 四维护文件：`AGENTS.md`、`README.md`、`docs/CONSTRUCTION-PLAN.md`、`docs/R25-COMPOSITE-BRUSH-PLAN.md`。
- 六测试修复：`internal/app/history_budget_test.go`、`internal/editdoc/composite_save_test.go`、`internal/observe/composite_brush_test.go`、`internal/render/terrain_composite_test.go`、`internal/render/terrain_noth_marker_test.go`、`internal/war3/cliff/native_pathing_schedule_test.go`。

[最终生产来源核对](../tmp/r25-resume-20261027/root/final-product-source-r0.json)ready=true，2111选源drift为空、EXE metadata保持、初始六测试窄修metadata均保持；FW与libs指针分别`7f68f14cca44633ca5b85c2193262bd2bedddab8`／`14ec049b64064ce7a2abd4679acbd2b5b00ba3ae`。该核对只证实际构建输入与具名六测试，后续文档维护不替代原来源。

实际EXE为[terrain-studio-kaiju-v3-0.17.5.exe](../bin/0.17.5/adee87e891630201f51a82396eaf3939aed9b0c8/r25-resume-product-r0/terrain-studio-kaiju-v3-0.17.5.exe)，20939776B，mtime UTC ticks`639287057281013491`，AMD64，CLI／PE文件与产品版本均0.17.5。入口为`scripts/build.ps1 -Mode production -RunName r25-resume-product-r0`，ExpectedSourceSHA为上述完整HEAD，RecordDirectory为本回执目录；实际Go1.26.0、GCC15.2.0／x86_64-w64-mingw32，bin新槽go-work的requested=actual。真实telemetry目录与off由[前](../tmp/r25-resume-20261027/root/product-environment-r0/before.json)／[后](../tmp/r25-resume-20261027/root/product-environment-r0/after.json)回执核定，沿项目`tmp/r24-history-budget-root/tool-environment-r0/telemetry`，不以同名环境变量冒隔离证明。

## 有限CPU、race与来源衔接

[固定集合](../tmp/r25-composite-root/coordination-r0/finite-verification-plan-r14.json)为71主＝50直接旧＋21新、6包。新[来源衔接执行Grant](../tmp/r25-resume-20261027/root/source-transition-execution-grant.json)核当前维护HEAD、六测试修复及工具来源；旧r32与旧静态回执保形成时事实，不直接授权当前来源。

| 层 | 真实执行与结果 |
|---|---|
| 新static | [接续static](../tmp/r25-resume-20261027/b/repair-verifier-r2/runs/r25-resume-static-r0/summary.json) ready／exit0／source.preserved；六测试解析与格式6/6，无测试函数执行 |
| 新types | [接续types](../tmp/r25-resume-20261027/b/repair-verifier-r2/runs/r25-resume-types-r0/summary.json) ready／exit0／source.preserved；5包compileOnly，无测试函数执行 |
| 修复CPU8 | [新CPU](../tmp/r25-resume-20261027/b/repair-verifier-r2/runs/r25-resume-cpu-r0/summary.json)实际8主23子／5包全pass，5个新进程exit0，零fail／skip／missing，来源保持 |
| CPU71并集 | [最终并集](../tmp/r25-composite-b-verification-r0/runs/r25-resume-cpu-union-r0/summary.json) ready／exit0／source.preserved；63个旧pass有据复用＋8个新主，latest71主253子／6包全pass，零fail／skip／missing。实际累计79次主run，superseded8，逐整主替换旧子项；并集调用本身没有新跑71主，原五个失败进程exit1保留 |
| 首次完整race | [新race](../tmp/r25-resume-20261027/b/repair-verifier-r2/runs/r25-resume-race-r0/summary.json) ready／exit0／source.preserved；新跑71主253子／6包全pass，零fail／skip／missing，6个进程exit0，12份stdout／stderr无DATA RACE，不是CPU复用或8主race |

[首CPU原失败](../tmp/r25-composite-b-verification-r0/runs/r25-cpu-r0/summary.json)仍为71主65pass／6fail、exit1，不改旧回执。六测试窄修适配实际历史header计量、保存／header预期、组合job返回形态、M内向halo及独立0008实际调度，未放宽生产合同。产品、expected计算核和实际EXE未变，因此后续fixture／driver修复只重验受影响工具、输入与真实流程，不重复CPU／race／产品构建。

## 事前独立输入、完整窗口与金票

最终参考源为[C新reference-r3](../tmp/r25-resume-20261027/c/http-reference-r3/ready.json)，五个未改Go完整字节保持；仅fixture生成的W3I flags改为0x400，四补边仍0，中文说明同步。独立expected只借标准库及资源容器／SLK解析，不导入产品作者、派生或渲染核。阶段14已在前一工具修复中改为普通raise Size1／circle的Begin、Stamp、End，同stage仅Stamp增版；点18由独立6.400000095367432步长量化raw8192→8217，完整7B为`[25,32,0,32,0,7,2]`，0随机词且无即时marker刷新。旧raw Height完整干陆／halo强门保持，不因本次通过放宽支持域。

[新参考构建](../tmp/r25-resume-20261027/root/reference-build-r2/summary.json)实际syntax6/6、compile835项来源保持、ready／exit0；[新generate](../tmp/r25-resume-20261027/root/reference-generate-r2/summary.json)及[原图完整审计](../tmp/r25-resume-20261027/root/original-audit-r2/audit.json)通过。工具为`bin/0.17.5/reference-tool-r2/r25-reference.exe`，6408192B／ticks639287111611350286；静态包为`bin/0.17.5/http-input-r2`，map132589B、static-spec19999B。G0／GU／GN／GH与前一raise输入逐字节相同，独立WPM算法不变。

最终输入明确绑定W3I flags1024、CameraBoundsComplements四项0、17×17顶点及Center[-1024,-1024]。原5E69A0减margin与5E70D0扩回相消，最终Bounds[-1024,1024]²；A事前逐查256粗格四角和4096细格全在内，flags&0x1800=0，岸浪门保持关闭。此为当前有限WPM参考的真实输入前置，不能由作者7B相同替代。

[main-r4启动](../tmp/r25-composite-http-runner-b2-r0/launch/r25-resume-main-r4/launch.json)为PID178764／创建FILETIME`134375880899791222`，独立[真实窗口](../tmp/r25-composite-http-runner-b2-r0/launch/r25-resume-main-r4/seed-window.json)闭区间917514718..917515187，宽469ms、含端点470个DWORD；根[事前blank正文](../tmp/r25-resume-20261027/root/blank-main-r4.json)核空文档、无作者执行。freeze在首次Open／作者前生成完整GF，不查或设置产品seed。

[A完整470候选审计](../tmp/r25-resume-20261027/a/full-gold-r4/ready.json)为readyForRootGoldTicket=true／inputsPreserved=true，检查470份singleton Seeds、每候选81词，共38070词、135830完整点、950810个7B字节及940份完整头；六种M状态正文、Native独立映射域及835参考选源保持。候选／输入fact共896项，未使用产品作者或got。根据[13项冻结输入](../tmp/r25-resume-20261027/a/full-gold-r4/ticket-inputs.json)写[全新金票](../tmp/r25-composite-root/author-gold-freeze-resume-r4/ticket.json)，ready／rootApproved／aReviewed=true，authorExecutedBeforeFreeze／goldFromGot=false。实际HTTP保留唯一命中`seed-36b02b36`，其81词后状态2379376177；只证有限候选成员资格，不声称公网逐项观测81词或知道精确startupSeed。

## 最终HTTP／MCP、强新帧与图像

[main-r4 result](../tmp/r25-composite-http-runner-b2-r0/runs/r25-resume-main-r4/result.json) completed=true／inputsPreserved=true／goldFromGot=false，完整[HTTP journal](../tmp/r25-composite-http-runner-b2-r0/runs/r25-resume-main-r4/http.ndjson)保留。20个作业全部completed：Open、pause、15个阶段中stage14三请求及Save。全部阶段按事前fixture核完整289×7B、两份有序头、revision／Noop及实际Stage／Order；不据got重定gold。

最终主／冷采用[B新driver-r2](../tmp/r25-composite-http-runner-b2-r2/ready.json)的run.py（45828B／ticks639287091740920593）；原launch-http.ps1／stop-http.ps1及执行证据目录仍沿runner-b2-r0合同，不迁移根票。其源审与语法回执确认只修作者／维护动作分域，保留[B前一MCP Accept修复](../tmp/r25-composite-http-runner-b2-r1/ready.json)，capture／Save／cold消费者源保持。READY形成时未运行HTTP，实际执行结论来自上列main与后列cold结果。

[A最终范围复审](../tmp/r25-resume-20261027/a/final-scope-r0/ready.json)readyForRootScopedCheckpoint=true、blockers为空、inputsPreserved=true；33份主／冷投影累计9537点／66759个7B字节／66份完整头逐字相等，470候选筛出上述唯一ID。此为实际公开投影与原冻结比较，不把私人Native／M读回加入HTTP结论。

| 阶段 | 传输与实际结果 |
|---|---|
| 01／02／03 | HTTP Begin／MCP五叶Stamp／HTTP End；revision1→2，一次作者发布，实际StageCount5／OrderDelta5，End闭一笔历史 |
| 04／05 | HTTP Undo／MCP Redo，各一HistoryReplay Stage／OrderDelta1，revision2→3→4，GU／GF完整匹配 |
| 06／07／08 | HTTP NOTH Begin／Stamp／End，revision4→5，StageCount1／OrderDelta1，完整GN匹配 |
| 09／10／11 | MCP UNNOTH Begin／Stamp／End，revision5→6，StageCount1／OrderDelta1，完整GF匹配 |
| 12／13 | HTTP Undo／MCP Redo UNNOTH，revision6→7→8，单Replay及完整GN／GF匹配 |
| 14 | HTTP普通raise三请求，唯一Stamp令revision8→9，StageCount0／OrderDelta1；完整GH与raw8217匹配，无即时M刷新 |
| 15 | HTTP sameDoc recover，Doc`a0e13add66a3736913ec345f9df29c82`／revision9保持，Scene1→2，完整GH保持；维护Runtime允许Delta=null，不冒作者增版 |

主result.frames数组的10份强新帧为Open及02／04／05／07／10／12／13／14／15，每份newSample=true、completed／presented非空，实际Scope下界ResidentCount16、PendingCount0，并核同Doc／revision／Scene／camera／environment／simulation、Device／flight／submission与RequiredAuthorOrder可见下界。最后raise／recover帧sample分别19043／20568，required与visible均7703。该数组不是整进程所有呈现样本数，以下PNG另绑定一份更新capture；不能以Open首帧或API接纳替代作者后新帧。

[最终PNG](../bin/0.17.5/acceptance/r25-resume-main-r4/r25-final.png)为1280×780、877171B／ticks639287115241441826，capture绑定Scene2／revision9／sample21079及required=visible=7703，matchedNewFlight=true。根已实际查看：水盆、草边与左下洋红L可见。图像记录只证本例真实显示与可见内容，没有原机配对像素结论。M的NOTH169→UNNOTH69→Replay169／69→普通raise／sameDoc recover暖69、冷0的完整fine期望由独立参考冻结；私人M／P／Native／proof直接断言仍在CPU与源审，不由公网摘要或单张PNG冒完整私有状态读回。

## 最终保存审计与新PID冷开

最终主实例只执行一次Save，Receipt的Doc为上述同Doc、revision9，WrittenMembers精确`war3map.w3e`／`war3map.wpm`。保存副本为[r25-saved.w3x](../bin/0.17.5/acceptance/r25-resume-main-r4/r25-saved.w3x)，132816B／ticks639287115254391289。

[独立audit-save](../tmp/r25-resume-20261027/root/save-audit-r4/audit.json) passed=true：消费全部保留候选ID，重算事前GH后，W3E完整头／289×7B、WPM完整4096格均严格匹配，byteChangedMembers精确W3E／WPM，其它命名成员及原512B前缀保持。逻辑Written由真实Receipt另证；`(listfile)`／`(attributes)`属于容器索引域，不声称独立checksum有效性，也不由磁盘7B冒运行态normal-packed键读回。

主[Strict Stop](../tmp/r25-composite-http-runner-b2-r0/stop/r25-resume-main-stop-r4/summary.json)核完整身份后controlled_stop；保存审计过门后，同一EXE的[真正新PID冷开](../tmp/r25-composite-http-runner-b2-r0/runs/r25-resume-cold-r0/result.json)为PID209360／创建FILETIME`134375884853870096`、全新work，与主PID／创建时刻不同。cold completed=true，2个动作、1份强新帧，首Open最终保存副本，完整GH／两头及同一事前候选匹配，Save0／PNG0／newPIDCold1；不要求cold0与暖69图像相同。冷[Strict Stop](../tmp/r25-composite-http-runner-b2-r0/stop/r25-resume-cold-stop-r0/summary.json)亦controlled_stop、identityMatched／serviceSessionVerified=true。

## 失败原件、工具更正与两次前置审漏

| 尝试／责任层 | 保留的真实失败与最小更正 |
|---|---|
| main-r0：驱动协议 | [failure](../tmp/r25-composite-http-runner-b2-r0/runs/r25-resume-main-r0/failure.json)保Open／首帧成功、作者前MCP initialize406；旧Accept仅JSON，而既有mcp.go要求JSON＋event-stream。B新tmp修请求头，产品不改；PNG0／Save0 |
| main-r1：首处fixture前提与A审漏 | [failure](../tmp/r25-composite-http-runner-b2-r0/runs/r25-resume-main-r1/failure.json)保01..13及8强帧通过，14-old-height raw+4在作者前拒绝。完整资格halo必含湿chunk5及水点(4,7)，净点干不能证明halo干；搬到远角也不成立。[A追加更正](../tmp/r25-resume-20261027/a/old-height-policy-r0/audit.md)撤回旧gold审计可供完整十五阶段准入的外推，保数值／来源比较事实。新参考仅把14改普通raise及独立GH raw8217；不松旧raw门。PNG0／Save0 |
| main-r2：驱动动作分域 | [failure](../tmp/r25-composite-http-runner-b2-r0/runs/r25-resume-main-r2/failure.json)保完整15动作及10强帧通过；capture前driver按TerrainRuntime非nil误要求recover作者Delta。真实recover为AuthorChanged=false／NativeMaintenance=true／Delta=null；B按动作分域最小修断言，产品与gold不改。PNG0／Save0 |
| main-r3：第二处fixture前提与A审漏 | [result](../tmp/r25-composite-http-runner-b2-r0/runs/r25-resume-main-r3/result.json)确有20作业／10强帧／PNG1／Save1；[保存审计](../tmp/r25-resume-20261027/root/save-audit-r3/summary.json)exit1且无audit.json。[新分项诊断](../tmp/r25-resume-20261027/root/save-diagnostic-r0/diagnostic.json)仅分责：W3E2080B、WPM头16B、其余五成员及512B前缀全等，WPM从fine index512即(0,8)起3584格实际206，分布64→206为3328、202→206为192、8→206为64。旧flags0相机点次序导出ymax=-768，边界五类拒绝精确映射CE。[A追加更正](../tmp/r25-resume-20261027/a/save-boundary-audit-r0/review.md)撤回整图域准入外推；C新槽只改flags400，产品与六贡献oracle不改。旧Save不回填通过 |

根另有三类编排更正，均保原件：[blank断言r1](../tmp/r25-resume-20261027/root/blank-before-author-r1.json)严格state正文取代误读外层；[主命令解析](../tmp/r25-resume-20261027/root/main-command-parser-correction.json)在产品请求前被PowerShell大小写重复标签拒绝；[result解析](../tmp/r25-resume-20261027/root/main-result-parser-correction.json)发生于main-r3完成后，合法`PNG`／`png`键必须用`ConvertFrom-Json -AsHashtable`精确读取。它们不冒产品故障，也不能掩盖main-r1资格拒绝或main-r3独立保存失败。

旧A full-gold-r0/r1及后继r2/r3仍保其实际数值／来源审核范围，两次漏项由追加审计撤回综合准入含义；最终r4重新绑定合法raise、flags400／零补边及470完整候选，再签新票运行。每次主均新PID／新work／真实新窗口／新GF，不沿失败进程窗口或旧票。所有自启进程均已按完整身份受控停止：main-r0 215220、r1 197520、r2 216964、r3 214588、r4 178764、cold-r0 209360；[停止原件目录](../tmp/r25-composite-http-runner-b2-r0/stop/)保PID／FILETIME／镜像／OS session及服务session，均identityMatched／serviceSessionVerified=true。受控exit-1不冒正常GUI Close或产品崩溃。

## 未覆盖范围与收口

本次没有整仓／旧FW全量测试、旧R16大GPU矩阵或普通FPS比较；CPU renderer=nil、离线热消费者与真实产品帧各守自己的范围。没有扩Mode0、非空外注rules、精确非零query时间步或新P时钟；Native公网不可达净Known-only域、private proof与完整normal-packed运行态不冒HTTP读回。未声称全部528F30分支、原机逐帧像素1:1、其它factory／父材质、PREM／完整环境灯雾天气、外层visibility／cache、special完整父流程、物理Go heap／GPU driver峰值、正常GUI Close或device-loss已闭。

新增tmp证据／冻结／日志预算512MiB，已有共享tool-cache按原所有权复用，当前引用的旧失败、输入、工具和审计不清理。[临时构建库存](../tmp/r25-resume-20261027/root/temporary-build-inventory-r0.json)与[释放阻止回执](../tmp/r25-resume-20261027/root/temporary-build-release-blocked-r0.json)记录：根先尝试删除本次10个verification槽，降低范围为16个明确test.exe逐文件及空目录非递归删除后仍被自动审批审查在进程启动前拒绝，仅返回blocked by policy、无进一步理由；未实际删除，不再换API绕过。16个test.exe共398542121B及10槽全部保持。临时构建收口未完成，属自动审批审查外部阻止；产品限定验收门已过，原图／正式EXE／gold／PNG／Save／日志不受影响。

原图、外部客户端与临时进程不纳产品提交；config.json未读取／修改，未计算文件hash，未push／tag或改历史。修复与限定验收由根在最终暂存白名单核对后独立保存，不预填未来Git SHA。
