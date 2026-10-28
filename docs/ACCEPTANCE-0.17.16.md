# 0.17.16／R37 Game节点算术限定功能验收（清理未闭）

2026-10-29，[根功能汇总](../tmp/r37-game-node-arithmetic-20261029/root/functional-acceptance-r0.json)确认本轮限定功能门通过：CPU与fresh race各24主84子、405点唯一GPU、实际0.17.16产品、主流程四态维护／暖恢复／Save1、25成员独立审计、同EXE新PID冷开Save0、两张产品PNG及两次严格Stop均通过。CPU／race实际来源为clean33fdc4a，GPU／产品／HTTP实际来源为clean0520a2b，侧车保持其实际9292f28来源，详见下文。

**封口清理未闭。** 自动审批拒绝本轮26个测试EXE及11个空work目录的精确删除，实际0删除，688661928B测试EXE仍保留；没有重试或绕过。`limitedFunctionalChecksPassed=true`、`roundFullyClosed=false`、`fullGoalComplete=false`分别保留其真实含义，不称R37所有要求或完整目标已完成。当前状态只见[施工顶部](CONSTRUCTION-PLAN.md#当前状态)，完整War3 1.27渲染一致目标仍active，KKWE真实编辑未启动。

## 限定改动与实际来源

[已封R37计划](R37-GAME-NODE-ARITHMETIC-PLAN.md)闭合显式Game KGTR／KGSC节点算术及其Classic、PRE2和共同RIBB publication直接消费者。新组合入口与节点域进入完整定义／逻辑来源；纯FX canonical物理缓存保持Legacy域，Game返回N(L)逻辑view，GEOS为N(S(M(L)))。物理Definition、Shared／Runtime来源、prototype及构造RNG不机械拆分。

有限raw经Game逐步f32运算产生的内部IEEE结果，沿可信来源与实际opaque域证明进入group、snapshot、bounds及三类顶点消费者。外部WORLD／相机及Legacy门保持；未知bounds保守可见，有限normal原政策不改，非finite顶点按固定clip外坐标处理。没有新增整primitive mask或混合triangle整裁保证，也没有任意统一NaN payload。pending／暖恢复沿原逻辑接纳与冻结bundle重封，水时基、Stand次序、作者历史及保存writer边界保持。HTTP没有新增DTO或控制入口。

| 来源层 | 实际来源及范围 |
|---|---|
| CPU／fresh race | clean `33fdc4a25d833e695e395ef939710423f3978497`；两次执行前后来源保持，各24主84子。 |
| GPU／产品／主冷HTTP | clean `0520a2b1eaeeae8ac8819b3ff3693e45f4a67041`；[saved-r5](../tmp/r37-game-node-arithmetic-20261029/root/implementation-saved-r5.json)为对应保存检查点，实际结果另由各执行回执证明。 |
| 产品输入沿用 | 产品代码自`f463afcebf8053c7a6bd3106f3cc193b4e3910b2`后保持；后续测试／工具修复未改生产输入。此等价边界不替换实际EXE的0520来源。 |
| 输入侧车 | [实际构建](../tmp/r37-game-node-arithmetic-20261029/root/input-tool-build-r1/summary.json)来自clean `9292f28bf5ef700830eca6ec286cafccf2dd01f9`；使用r37-input-tool-r1中的6503936B侧车EXE，生成与audit记录保原。README中的r0是形成时方案，不冒作实际执行槽。 |
| 本报告及入口维护 | 后置文档保存不替代上述真实构建与执行来源，不据文档变更重跑未受影响产品。 |

[生产构建](../tmp/r37-game-node-arithmetic-20261029/root/product-build-r37-product-r0/build-result.json)与[根来源／embed复核](../tmp/r37-game-node-arithmetic-20261029/root/product-build-review-r0.json)均通过：实际[EXE](../bin/0.17.16/0520a2b1eaeeae8ac8819b3ff3693e45f4a67041/r37-product-r0/terrain-studio-kaiju-v3-0.17.16.exe)21127168B，LastWriteTimeUtcTicks=`639288101273114904`；CLI／PE为0.17.16、AMD64／PE32+，复制正文逐字节相同。model、pre2、ribbon三个SPV均在实际renderAssets.embeddedFiles中；来源前后clean且preserved。没有计算程序文件hash。

## 独立期望与集中验证

独立[CPU oracle-r0](../tmp/r37-game-node-arithmetic-20261029/a/cpu-expected-r0.json)1632B、[HTTP oracle-r0](../tmp/r37-game-node-arithmetic-20261029/a/http-expected-r0.json)255685B保持；当前[GPU oracle-r2](../tmp/r37-game-node-arithmetic-20261029/a/gpu-expected-r2.json)80663B按具名静态更正另封，原r0／r1保持，修订过程见下文。没有从实际像素或矩阵回填gold。本轮Go／编译命令沿[实际隔离环境](../tmp/r37-game-node-arithmetic-20261029/root/tool-environment-r0/summary.json)，实际GOTELEMETRYDIR为本轮任务目录且off。

| 实际门 | 范围与结果 | 原始记录 |
|---|---|---|
| 类型／编译 r1 | mdx、render、sceneimport、app四包通过，compileOnly=true、未执行测试函数；实际来源clean9292f28。 | [r37-type-r1](../tmp/r37-game-node-arithmetic-20261029/b/runs/r37-type-r1/summary.json) |
| CPU r2 | 4包，24主84子全部pass，零fail／skip；包含全部26个新增直接子。执行5.9589145s，编译另记。 | [计数](../tmp/r37-game-node-arithmetic-20261029/root/cpu-counts-r2.json)、[汇总](../tmp/r37-game-node-arithmetic-20261029/b/runs/r37-cpu-r2/summary.json) |
| fresh race r0 | 同一4包24主84子全部pass，零fail／skip，无DATA RACE；执行16.6532209s，编译另记。 | [计数／race检查](../tmp/r37-game-node-arithmetic-20261029/root/race-counts-r0.json)、[汇总](../tmp/r37-game-node-arithmetic-20261029/b/runs/r37-race-r0/summary.json) |
| 唯一GPU r2 | `TestR37GameNodeArithmeticGPU`，1主0子／0skip；512²、1scene／1imagecopy／1PNG，405点、分量容差0；执行2.7084235s。 | [汇总](../tmp/r37-game-node-arithmetic-20261029/b/runs/r37-gpu-r2/summary.json)、[Receipt](../bin/0.17.16/verification/r37-gpu-r2/game-node-arithmetic-receipt.json) |
| 输入侧车 | 构建／generate／audit通过；25总／23正文／2内部＝原18＋新增5，原图及原正文保护成立，productExecuted=false。 | [输入审计](../tmp/r37-game-node-arithmetic-20261029/a/input-audit-before-r0.json) |

CPU／race逐包均为mdx 6主24子、render 10主29子、sceneimport 3主15子、app 5主16子。20旧＋4新＝24主，58旧子＋26新子＝84子；新增为A12、B6、C场景4及C宿主4。C宿主CPU沿正式Prepare后的既有非scheduled支路，实际scheduled M／Scope／四态及P1由本轮HTTP另证。后续UV helper及GPU计数断言未进入已选CPU／race主调用链，因此保原33fd来源，未把较新保存点冒作重跑；依据见[UV修复根审](../tmp/r37-game-node-arithmetic-20261029/root/gpu-uv-helper-review-r0.json)。上述时间不作性能或全仓覆盖结论。

GPU回执的AllBadGEOS／AllBadPRE2／AllBadRibbon、FiniteArithmetic／FiniteNeighbour均为true，实际Nodes.Runs=11、ModelStorageBytes=768，并保两条32B RIBB draw强门。五个9×9控点区全部零误差；根已实际查看[GPU图](../bin/0.17.16/verification/r37-gpu-r2/game-node-arithmetic.png)，为三个红色有限三角及绿色空区。这证明V3实际packet／Receipt／Present下的有限算术姿态差异、全坏内部顶点处理及有限邻居保留；NativePixelGold=false，不冒原Game配对像素或混合triangle整裁。

## 实际HTTP、暖恢复与保存冷开

[主流程](../tmp/r37-game-node-arithmetic-20261029/root/http-main-r0/result.json)PID223508、[同EXE新PID冷开](../tmp/r37-game-node-arithmetic-20261029/root/http-cold-r0/result.json)PID152300均completed。两进程各先用不同合法中间帧，再对R006／R008真正seek到下表目标并暂停；公开公共GlobalElapsedMS均为900。原冻结DOO与八条作者保持，R006优先命中1457B mixed0.mdx，R008优先命中1237B plain0.mdx；SEQ范围0..33554435，local KGTR两键为−2e9／＋2e9。独立算式给出这些HTTP raw在目标帧的节点位移−256／0；CPU／GPU另用受控输入证明同一算术，GPU实际以±2^25键取得＋4／0。HTTP只核现时钟／Handle／来源与PNG，nodeMatrixReadoutClaim=false，不冒实际HTTP raw矩阵已由GPU观察或新增矩阵bits出口。

| 实际产品帧 | R006局部Frame／R008局部Frame | 公共global／暂停 | revision／Scene／capture SampleSerial | PNG |
|---|---|---|---|---|
| 主进程暖恢复后 | 16777217／16777218，均Sequence0 | 900／true | 4／2／411 | [recovered.png](../bin/0.17.16/acceptance/r37-http-main-r0/recovered.png)，566340B |
| 新PID保存副本冷开 | 16777217／16777218，均Sequence0 | 900／true | 1／1／191 | [cold.png](../bin/0.17.16/acceptance/r37-http-cold-r0/cold.png)，566365B |

主链完成height四态完整289×7B、4096格WPM／P1、后继M与Scope、Undo／Redo，8作者及DOO原460B保持；同Doc由Scene1到Scene2暖恢复后完整来源与实际已接纳结果保持。1868B有限raw的岸浪资源包含GEOS／PRE2／RIBB共同父链，内部非finite结果沿实际混合publication消费；已有首logical标量观察及完整消费者门同时核对。

global900写入现PlaybackControl并由公共PlaybackSnapshot观察。混合ClassicInput.Time只保视觉Sequence／Frame，其Global为0，不能把它当controller PreviewGlobal来比较；本轮HTTP没有该错误断言，也不把公共global观察扩大为所有模型全部Time同值。capture前后冻结标量页包围各自实际capture样本，DTO与PNG不宣称恰同SampleSerial。两产品PNG的服务重复正文与文件字节相同，IHDR／Receipt／服务尺寸均1280×780；不把1280×800窗口参数当帧缓冲高度。根已实际目视这两图及GPU原图。

跨Doc比较保每份profile的32字段与本Doc Handle／Asset／Source匹配：R005无差异，R006仅Asset及ModelSourceKey差异，R008仅ModelSourceKey差异，符合地图纹理／实际来源变化合同。没有以新Doc搬用暖态作为冷开成功。

主流程Save1保存139981B独立副本；[保存审计](../tmp/r37-game-node-arithmetic-20261029/a/save-audit-r0.json)passed，25总／23正文／2内部全部正文与事前期望一致。逻辑Written及byteChanged仅`war3map.w3e`／`war3map.wpm`，完整W3E／WPM匹配redone／P1，8条作者、DOO普通记录与特殊尾保持。运行域、矩阵、时间、scalar／publication未成为文件writer。冷进程打开该副本、重复真正双seek并Save0。

[主StrictStop](../tmp/r37-game-node-arithmetic-20261029/c/http-r0/stop/r37-main-r0/summary.json)与[冷StrictStop](../tmp/r37-game-node-arithmetic-20261029/c/http-r0/stop/r37-cold-r0/summary.json)均为controlled_stop，identityMatched／serviceSessionVerified／terminatedByThisTool全true。真实创建FILETIME分别为`134376869630901402`、`134376870638742240`；同EXE的新PID、创建身份及服务session分开核。此证据不替代正常GUI Close或device-loss。

## 失败、更正与原件保持

首次type-r0因新测试读取后端不存在的SampleSerial字段而编译失败；[b/type-repair-r0](../tmp/r37-game-node-arithmetic-20261029/b/type-repair-r0.json)只修测试身份字段，随后type-r1四包通过。它是测试类型适配错误，尚未运行测试函数，不作功能或产品失败。初CPU [r0](../tmp/r37-game-node-arithmetic-20261029/root/cpu-failures-r0.json)、[r1](../tmp/r37-game-node-arithmetic-20261029/root/cpu-failures-r1.json)保留。A／B夹具首pose曾以零delta或错误推进时机误设Held／active与目标帧，后只修测试为Speed0、真实1ms激活，再经真实Step和后续0.5s发布，保恰8出生／2livepairs与IEEE强门，见[A责任修复](../tmp/r37-game-node-arithmetic-20261029/a/cpu-fixture-repair-r0.json)、[B责任修复](../tmp/r37-game-node-arithmetic-20261029/b/cpu-fixture-repair-r0.json)。B后续[时钟投影修复](../tmp/r37-game-node-arithmetic-20261029/b/cpu-clock-projection-repair-r0.json)分别比较视觉Sequence／Frame和Info.PreviewGlobalElapsedMS900，没有把900填入scalar视觉Time或改产品时钟。修后CPU r2／fresh race在clean33fd通过，旧失败未回填。

GPU两个失败均保留：

- [r37-gpu-r0](../tmp/r37-game-node-arithmetic-20261029/root/gpu-failures-r0.json)在clean33fd运行。旧UV旁录的GEOS计数索引用于含FX的完整entry目录，命中geo=nil而发生旁录冲突；首轮NodePacket的storage768本来正确。只适配旧测试helper识别实际GEOS项，原UV断言保留，随后保存0764fcf。见[修复原件](../tmp/r37-game-node-arithmetic-20261029/b/gpu-uv-helper-repair-r0.json)及根审，不是产品／shader缺陷。
- [r37-gpu-r1](../tmp/r37-game-node-arithmetic-20261029/root/gpu-failures-r1.json)在clean0764fcf运行，暴露独立expected漏计RIBB第二材质层。[未变1868B raw及全层消费者静态核准](../tmp/r37-game-node-arithmetic-20261029/root/gpu-run-oracle-static-review-r0.json)确认MTLS两层、RIBB material0逐层append，不能因第二层alpha0删层：4 ground＋4 GEOS＋1 PRE2＋2 RIBB＝11 runs。

[oracle-r2根审](../tmp/r37-game-node-arithmetic-20261029/root/oracle-revision-review-r2.json)仅更正RibbonRuns 1→2、TotalRuns 10→11两个ASCII字节，其余80661B与r1逐字节相同。raw、405像素、world及其它期望不变。原r0／r1 gold、失败及runner／selection保持；B仅适配GPU测试与新runner-r1／selection-r1，产品自f463未改。该修订是具名静态更正，不冒最初预期，也没有从got像素／矩阵回填。之后新槽r37-gpu-r2在clean0520通过。

根静态源审曾漏读pureFX写缓存前重定向，误认为第二次Game退回node0；完整复核后撤回，没有改生产分支，仅在既定子内补连续Game身份／成本断言，见[C r1事实](../tmp/r37-game-node-arithmetic-20261029/c/implementation-facts-r1.json)。该项不是产品失败或修复通过。

[主Stop外层调用更正](../tmp/r37-game-node-arithmetic-20261029/root/stop-invocation-correction-r0.json)记录：严格Stop已成功后，根误用LASTEXITCODE判断PowerShell脚本而抛错。实际原回执的三身份门与controlled_stop均成功；只更正外层结果判定，冷开继续绑定原成功回执，没有重复Stop或改写旧原件，不作产品停止失败。

## 清理未闭与未验边界

[精确清理计划](../tmp/r37-game-node-arithmetic-20261029/root/cleanup-plan-r0.json)及[范围复核](../tmp/r37-game-node-arithmetic-20261029/root/cleanup-review-r0.json)保留。[自动审批拒绝事实](../tmp/r37-game-node-arithmetic-20261029/root/cleanup-blocked-r0.json)明确：拟删除仅本轮26个test.exe及11个空go-work，审批返回`blocked by policy`，未给更具体原因；执行未开始，实际0删除。26个EXE共688661928B仍全在，11空work删除亦未执行。根没有再次尝试或改用替代方式绕过，R25及其它旧轮次未触碰。没有cleanup-result-r0通过回执，不能写清理完成。

根复核时tmp为16540562B，在33554432B上限内；这不消除bin测试EXE清理未闭。50件旧保护原件保持，计划原审26975B前缀保全；原失败、旧报告／计划／gold和工具不追改。限定功能门已过与封口要求未闭分别记录，不把清理拒绝说成产品功能失败，也不把它隐藏为完整轮次已完成。

R37不证明M+18原生cursor冷／clone／reset、非单调完整节点历史、完整Game时间／F producer、全浮点环境、原机NaN payload或混合坏triangle整裁。没有原Game配对像素、整仓／FW／旧GPU大矩阵、正常GUI Close或device-loss的新验收；Legacy、scalar global及其它轨道未借本轮扩大。

后续继续具名原生渲染差异的既有证据与源审。[KGRT候选审计](../tmp/r37-game-node-arithmetic-20261029/root/kgrt-next-evidence-review-r0.json)只入账77AE30，883CA0／883FA0完整叶正文仍未入账，既有全仓七处命中仅caller／目录，未授产品；本报告不另发索证页或立新产品范围。R35 M+18实际writer由用户明确尚未补交，不重复索取；局部余项不作全项目共同阻塞。完整目标仍active，顺序保持先War3真实渲染、后KKWE真实编辑。
