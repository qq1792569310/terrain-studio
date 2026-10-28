# 0.17.15／R36 Game local标量历史限定验收

2026-10-28，R36限定验收通过。[根最终复核](../tmp/r36-local-scalar-cursor-20261028/root/acceptance-review-r1.json)记录四包类型、CPU与fresh race各10主58子、全部16个新增直接子、唯一GPU的162控点，以及实际产品的自然loop、同Doc暖恢复、Save1独立审计、同EXE新PID冷开Save0、两张产品PNG及两次严格Stop均通过。实际执行来源为clean `7ff76a4e4420741aa4472878abf6d7b75fbda9c5`；本报告与入口维护保存不替换该来源。当前状态只见[施工计划顶部](CONSTRUCTION-PLAN.md#当前状态)，完整War3 1.27渲染一致目标仍active，KKWE真实编辑未启动。

## 限定改动与来源

[已封R36计划](R36-LOCAL-SCALAR-CURSOR-PLAN.md)只修Game GEOA-alpha／KMTA的local reader历史。opaque State为每个绑定项保留left；F0按窗口首项重新搜索，F1从已接纳left按原顺序推进，保合法非单调键。单键先接纳left再沿原no-write规则，空窗口／无编译轨道不搜索或seed。冷PreF=true或left越本窗口时的一次旧pair兼容seed是V3兼容合同，不证明原生M+18冷初始化。

公开API、Definition／SourceKey及原有宿主owner保持。普通纯GEOS、普通mixed与派生沿原时钟／publication消费；正常loop保F与State，真正seek等既有锚控制才沿原规则复位。State即使产生相同BodyKey也接纳下一份历史；pending／新Scene只重封新attempt，复用已接纳结果。R36没有新增host业务字段或endpoint，没有改动renderer生产Go，不改scalar global、Legacy、节点vec3、RGB／TXAN、FX数学或RNG。

整批实现基线为`ec478dfc200114b1c5323453c2b650dd3ea9050b`，15条跟踪路径保存到上述7ff检查点。全部实际编译、CPU／race、GPU、生产构建和公开产品链均来自该clean源。HTTP helper修复仅发生在本轮tmp工具，未改产品、测试或gold，也未因工具修复重跑未受影响的CPU／GPU／构建。

[生产构建回执](../tmp/r36-local-scalar-cursor-20261028/root/product-build-r36-product-r0/build-result.json)记录CLI／PE版本0.17.15、AMD64／PE32+。实际[产品EXE](../bin/0.17.15/7ff76a4e4420741aa4472878abf6d7b75fbda9c5/r36-product-r0/terrain-studio-kaiju-v3-0.17.15.exe)为21096448B，LastWriteTimeUtcTicks=`639287930050350039`，复制正文逐字节相同。最终构建库存821项含334条测试Go；实际生产选源2113项、0测试Go，路径／大小／ticks无漂移。库存对象形状纠正另见下文，文件hash未计算。

## 独立期望与集中验证

[根事前oracle复核](../tmp/r36-local-scalar-cursor-20261028/root/oracle-review-r0.json)通过后才执行功能门。三份独立期望为[CPU 2551B](../tmp/r36-local-scalar-cursor-20261028/a/cpu-expected-r0.json)、[GPU 36202B](../tmp/r36-local-scalar-cursor-20261028/a/gpu-expected-r0.json)及[HTTP 241871B](../tmp/r36-local-scalar-cursor-20261028/a/http-expected-r0.json)，均保持事前正文，未从got回填。20件R34冻结原件亦保持。

| 实际门 | 范围与结果 | 原始汇总 |
|---|---|---|
| 类型编译 | mdx、render、sceneimport、app四包，通过 | [r36-types-r0](../tmp/r36-local-scalar-cursor-20261028/b/runs/r36-types-r0/summary.json) |
| CPU | 3新＋7旧＝10主、58子、4包，全部pass、零skip；新增16直接子全部通过 | [r36-cpu-r0](../tmp/r36-local-scalar-cursor-20261028/b/runs/r36-cpu-r0/summary.json) |
| fresh race | 同一10主58子／4包，全部pass、零skip，新增16直接子全部通过 | [r36-race-r0](../tmp/r36-local-scalar-cursor-20261028/b/runs/r36-race-r0/summary.json) |
| 唯一GPU | `TestR36LocalScalarHistoryGPU`，1主0子、512²、1scene／1copy／1PNG，162点、分量容差0 | [r36-gpu-r0](../tmp/r36-local-scalar-cursor-20261028/b/runs/r36-gpu-r0/summary.json) |

新增直接子为A `TestR36ClassicGameLocalScalarCursor` 8、B `TestR36LocalScalarHistoryFrameConsumersAndRecovery` 4、C `TestR36HostLocalScalarHistory` 4；完整旧主集合见计划及[选择原件](../tmp/r36-local-scalar-cursor-20261028/b/selection-r0.json)。实际覆盖hint／window与兼容seed、真实报价和工作上界、同Body不同历史接纳、普通／mixed／派生消费、旧snapshot／packet、接纳前失败与接纳后pending、控制／暖恢复和作者保存冷开。C的CPU夹具沿既有非scheduled消费者支路，正式scheduled维护由本轮实际HTTP另证；未扩整仓、FW或旧GPU大矩阵。

[GPU实际回执](../bin/0.17.15/verification/r36-gpu-r0/local-scalar-history-receipt.json)使用同Definition／Asset的两个实例，最终Sequence0／Frame500／Global1000相同；冷F0与真实Prepare的0→1500→500历史分别产生combined alpha 4／3。现有Filter5／AlphaRef4后级得到黑A4和绿底，每区81点全部匹配；2 model＋4 ground共6 runs。此为V3真实packet／Receipt／Present的可区分外观见证，`NativePixelGold=false`，不冒原Game配对逐像素。

## 实际HTTP自然loop、暖恢复与冷开

[主流程原件](../tmp/r36-local-scalar-cursor-20261028/root/http-main-r0/result.json)来自成功launch `r36-main-r1`，PID229228。R008实际优先命中1353B的`R16/plain0.mdx`，SEQ[0,2000]、local mode0原键序[0,1000,0]。先真正seek另一合法帧再seek0，随后只解除pause、speed1，以实际clock跨1000，再自然loop到[500,1000)仅pause；没有终值seek伪造历史。目标实际停在localFrame613，暖值geo255／layer3。完整控制、跨点与冻结页保在scalarControl，不把desired时钟当已采样值。

[同EXE新PID冷开](../tmp/r36-local-scalar-cursor-20261028/root/http-cold-r0/result.json)PID226444打开保存副本，以另一合法帧为中间点后真正seek同一localFrame613，得到冷值geo127／layer10，Save0。下表是两份控制冻结页的实际值：

| 消费路径 | Sequence／localFrame | GlobalElapsedMS | geo raw／byte | layer raw／byte |
|---|---|---|---|---|
| 主进程自然loop后 | 0／613 | 3214 | `3f800000`／255 | `3c800000`／3 |
| 新PID真正seek后 | 0／613 | 396 | `3f000000`／127 | `3d23d70a`／10 |

公开链只要求同local目标，GlobalElapsedMS确实不同，不称全部Time相同。冷端真seek触发F0重选，但后续观察的PreF已为true；`firstF0ReadoutClaim=false`，不冒观测到唯一F0瞬间。普通mixed与派生首logical观察、完整来源／帧门及恒值控制同时保持。

主链实际完成height四态完整289×7B、4096格WPM／P1、后继M与Scope、Undo／Redo及原8作者；同Doc从Scene1到Scene2暖恢复后history仍保。capture前后读取冻结标量包围相应作业／Receipt／Present，并核服务重复PNG与文件字节；DTO与PNG不宣称恰同SampleSerial。根已实际查看[暖恢复图](../bin/0.17.15/acceptance/r36-http-main-r0/recovered.png)及[冷开图](../bin/0.17.15/acceptance/r36-http-cold-r0/cold.png)，两张均1280×780。

## 保存、停止与工具纠正

主流程Save1后，[独立保存审计](../tmp/r36-local-scalar-cursor-20261028/a/save-audit-r0.json)通过：24总成员／22正文／2内部，全部保存正文等事前期望；逻辑Written与byteChanged都仅`war3map.w3e`／`war3map.wpm`，完整W3E／WPM匹配redone／P1，8条普通作者及DOO特殊尾原样。运行left／F／State未成为包内writer或作者history。原图只读，冷进程没有再次保存。

[主严格Stop](../tmp/r36-local-scalar-cursor-20261028/c/http-r0/stop/r36-main-stop-r0/summary.json)与[冷严格Stop](../tmp/r36-local-scalar-cursor-20261028/c/http-r0/stop/r36-cold-stop-r0/summary.json)分别验证PID229228／226444的真实句柄、创建时间、镜像和服务会话后受控停止。此证据不替代正常GUI Close或device-loss。

首launch `r36-main-r0`的[工具失败原件](../tmp/r36-local-scalar-cursor-20261028/root/http-launch-tool-failure-r0.json)保留：两helper内部编译根仍硬绑R34，`process-identity.ps1:6`在Start-Process之前拒绝新R36目录，未启动产品进程。这是C复用源审漏核内部根的工具适配错误。[修复回执](../tmp/r36-local-scalar-cursor-20261028/c/http-helper-repair-facts-r1.json)记录仅改本轮四PS的R36根及真实helper大小／mtime冻结门，身份与边界未弱化、mtime未伪造；新launch槽r36-main-r1随后完成上述主链。原r0事实与失败不回填为通过，产品／测试／gold不变。

根收口库存首审因PSCustomObject与OrderedDictionary形状不同误报差异；[纠正原件](../tmp/r36-local-scalar-cursor-20261028/root/review-tool-correction-r1.json)明确投影同名source／bytes／ticks后，821项normalizedDiffCount=0。只重做收口复核，未改产品或gold、未重跑未受影响功能门。

[实际清理回执](../tmp/r36-local-scalar-cursor-20261028/root/cleanup-result-r0.json)通过：精确删除本轮13个test.exe共356664069B及10个空目录，无递归。30件已列文件逐一核对保持，具体为20件R34旧原件、三gold、当前EXE、两产品PNG、GPU PNG／receipt、侧车EXE及保存副本。持久运行资源也保留在删除范围之外；R25及其它旧轮次未触碰。

## 未验边界与后续

本报告只闭Game local标量reader与正式V3消费者的限定模块，不证明原Game完整clock／F producer、M+18冷初始化或所有factory。没有原Game像素配对、全浮点环境、整仓／FW、旧GPU矩阵、正常GUI Close或device-loss的新验收；scalar global、节点vec3、RGB／TXAN与FX／RNG原合同未扩。

后续继续具名原生渲染差异的既有证据与源码审查。R35完整vec3唯一M+18实际writer由用户明确尚未补交，新正文到来前不重复索取；R36不能代替R35完成，也不把该局部余项当全项目共同阻塞。完整目标仍active，顺序保持先War3真实渲染、后KKWE真实编辑，不据本报告擅立下一产品轮次或版本。
