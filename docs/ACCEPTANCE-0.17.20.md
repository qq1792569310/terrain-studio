# 0.17.20／R41 Game PRE2 Visibility限定验收

2026-10-29，本轮限定功能门通过：最终CPU／fresh race各31主65直接子、四包12组，唯一GPU405点，公开作者维护／暖恢复／Save1、26成员独立审计及同EXE新PID冷Save0，两张新产品PNG与两次StrictStop。最终CPU／race／产品／HTTP实际来源为clean **a87effb4d31d52af8d50be88cef675db0932383d**；GPU与独立输入／保存审计侧车仍为实际构建来源clean **9cfa032ce3bf5304bbab9fe4d9f77cf010a42cce**。后置文档提交不替换这些来源。

本报告只闭合[R41合同](R41-GAME-PRE2-VISIBILITY-PLAN.md)的限定范围。完整War3真实渲染目标仍active／fullGoalComplete=false，KKWE真实编辑未启动；当前状态只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 实现与来源

本轮只补KP2V的Game执行语义：独立`PRE2VisibilityDomain`显式区分Legacy0／Game1，plain输入单独携`VisibilityPreF`，mixed沿原node preF，两路径使用已证local／global hint与空／单键规则。`CompilePRE2Game`只管源准入，执行域仍由正式producer显式选择。独立CPU覆盖Game Hermite中点+0.5与Legacy −0.125、单键每pose复制且不受preF抑制及IEEE布尔等差异；不把另外七个PRE2属性自动纳入此域，也不借NodeDomain或GEOS ScalarState代替纯FX策略。

正式producer只为实际含PRE2的Game view在原逻辑source最外包一次PV1；ordinary、mixed与实际岸浪派生完整身份同步。同raw物理PRE2 Definition／RuntimeSourceKey／SharedKey／prototype保持共享，pureFX canonical物理view0与逻辑view1不拆槽；Legacy0 key／hash原字节流保持。Game域沿既有snapshot／恢复身份传递，PRE2私有hint仅纳既有System digest；publication不复制该私有hint正文。工作报价接原宿主预扣；作者、时钟、预算及renderer完整来源／相机／采样／提交目录门保留，无新公共读面。

最终宿主修复只把同attempt发布的View取自renderer已接纳的`status.View`。HTTP期望相机或尺寸夹入后保持`cameraPending`，下一tick再SetView；不改暂停／resize门、无runtime分支或失败处理。

| 实际来源层 | 记录 |
|---|---|
| 最终CPU／race | a87effb；[CPU审定](../tmp/r41-game-pre2-visibility-20261029/root/cpu-review-r3.json)、[race审定](../tmp/r41-game-pre2-visibility-20261029/root/race-review-r1.json)。 |
| 产品 | a87effb；[构建审定](../tmp/r41-game-pre2-visibility-20261029/root/product-build-review-r1.json)，EXE21147648B／ticks639288445696903901，CLI／PE／应用均0.17.20、AMD64／PE32+。 |
| GPU／侧车 | 9cfa；[GPU审定](../tmp/r41-game-pre2-visibility-20261029/root/gpu-review-r0.json)、[侧车构建](../tmp/r41-game-pre2-visibility-20261029/root/input-tool-build-r1/summary.json)。侧车6533120B／ticks639288427830669489，[输入audit实际命令](../tmp/r41-game-pre2-visibility-20261029/root/input-audit-r0-command.json)退出0。 |

实际环境为Go1.26.0 windows/amd64、显式x64 GCC与Python3.12.10；[环境原件](../tmp/r41-game-pre2-visibility-20261029/root/tool-environment-r0/summary.json)记录实际task telemetry目录与off。owner静态／格式不冒功能结果，集中执行及编译分别记账。

## 失败保留与集中验证

历次失败均保原件，未按最终通过回填旧来源：

- 首types-r0是新增render测试工厂的variadic函数类型不符；适配真实签名后继续，不改产品门。
- 功能前根静态发现两项输入错配：GPU expected-r0仅将相机Target／Direction两字段更正为合法(0,1,0)，新expected-r1保原405控点与排序词；HTTP Python r0的三处brush StrokeID改回冻结的`r40-shore-plateau`并保新r1，与原expected／侧车一致，旧Python r0未执行。两者均保旧原件、未从got回填，不记成产品函数失败。
- 首CPU-r0的新mdx empty-wire／compiled源映射前提不合法；新app空Scene索引panic遮住资源失败。补原作者／profile／Scene正前提后，CPU-r1正常报R41白纹理与R16青纹理缺失。R3只把新测试按消费canonical反斜TGA键写原pixel，关闭RW后公开MPQ及Document名称／大小／完整字节读回，全部原case与暖冷断言保持；[归因](../tmp/r41-game-pre2-visibility-20261029/c/cpu-failure-audit-r3.json)也撤回仅凭本地Hash折叠排除实际读取问题的过强推断。
- [根HTTP包装器预检](../tmp/r41-game-pre2-visibility-20261029/root/http-wrapper-preflight-failure-r0.json)修两处路径时尚未调用driver；A旧input-r0另在静态审查发现两处0.17.19来源门，最小复制r1修正，旧侧车未执行，不记成产品运行失败。
- 9cfa主流程／保存审计通过后，[首真实冷开](../tmp/r41-game-pre2-visibility-20261029/root/http-reopen-r0/failure.json)在相机后新帧失败。两次独立相机读取间可夹入HTTP SetCamera；失败瞬间snapshot与renderer的两端相机值未直读，后态View2不能回填它们。[C源审](../tmp/r41-game-pre2-visibility-20261029/c/http-cold-failure-audit-r0.json)与[B源审](../tmp/r41-game-pre2-visibility-20261029/b/http-cold-failure-audit-r0.json)定位窗口，R5改用已接纳View，并在原warm直接子内追加固定1→2交错、零renderer真实入口拒绝与无runtime保留断言，无新增主／子，所有身份门保留。

| 验证 | 实际结果 |
|---|---|
| [最终CPU命令／JSON](../tmp/r41-game-pre2-visibility-20261029/b/runs/r41-cpu-r3/summary.json) | a87effb，31主65直接子／四包12组，0fail／0skip，执行10.1272651s；编译另计。 |
| [fresh race命令／JSON](../tmp/r41-game-pre2-visibility-20261029/b/runs/r41-race-r1/summary.json) | a87effb，fresh编译四包，31／65全过，0fail／0skip／0 DATA RACE，执行29.7158065s；编译另计。 |
| [唯一GPU](../tmp/r41-game-pre2-visibility-20261029/b/runs/r41-gpu-r0/summary.json) | 9cfa，一主零子、512²单scene／单copy，五个9×9 patch共405点、容差0，执行2.631017s；不是原Game像素金样。 |

GPU三物理raw／五逻辑view隔离Visibility，plain与mixed各一对Game／Legacy，另有默认邻居。实际PRE2 live为2／0／2／0／2，五条kind2与两条空RIBB kind3共q24=7、q20=0；三次PRE2 draw加四次地表run，共7runs，model storage0B。根查看实际GPU图，亮／暗patch与独立预期相符。R5只改宿主View来源及app断言，纯mdx／renderer／GPU输入未变，故GPU保9cfa实际来源，未冒为a87effb重跑。

## 公开维护、保存与新PID冷开

[最终HTTP审定](../tmp/r41-game-pre2-visibility-20261029/root/http-review-r1.json)连接[main-r2原件](../tmp/r41-game-pre2-visibility-20261029/root/http-main-r2/result.json)与[reopen-r1原件](../tmp/r41-game-pre2-visibility-20261029/root/http-reopen-r1/result.json)。主流程完成四态289×7B、作者Undo／Redo、后继M／Scope／P1、同Doc暖恢复与新帧；冷流程只打开保存副本，核最终redone／P1及控制后新帧，未重演主流程作者历史。

两流程使用同一a87effb EXE。main-r2 PID227068完成Save1；新PID134488具有不同创建身份／session／Doc，完成冷Save0。公开播放Speed0.01，控制后的实际两Doc均R006 Frame500、R008 Frame504；HTTP只核现有总Live／实际帧与截图，不读取逐对象KP2V数值，也不拿公开Scalar Layer0冒实际GEOS Layer2数值。source raw三件2092／2312／2416B保持原171B物理正文，原26成员与8作者输入按事前独立容器预期审核。

[独立保存审计](../tmp/r41-game-pre2-visibility-20261029/a/save-audit-r1.json)通过26=24正文+2内部成员，18原正文+6新增正文、512B前缀与8作者。runtime logicalWritten和正文ByteChanged均仅`war3map.w3e`／`war3map.wpm`，P1与最终redone匹配；内部`(attributes)`正文变化单列，不宣称两个内部成员字节均不变。跨Doc原32字段投影保持：R005无差，R006和R008各只允许事前已定的Asset／ModelSourceKey差异；每个Doc的profile与playback分别完整匹配，未从got扩大例外。

根已查看新[主流程PNG](../bin/0.17.20/acceptance/r41-http-main-r2/recovered.png)和[冷开PNG](../bin/0.17.20/acceptance/r41-http-reopen-r1/cold.png)，均1280×780、非空，实际地形／水面／模型效果可见，捕获与完成flight身份逐层匹配。[主StrictStop](../tmp/r41-game-pre2-visibility-20261029/c/http-r0/stop/main-r2/summary.json)与[冷StrictStop](../tmp/r41-game-pre2-visibility-20261029/c/http-r0/stop/reopen-r1/summary.json)核PID、创建／session及服务身份后受控结束；旧预检／失败进程的Stop原件另保，不混成本次两个成功进程或正常GUI Close。

## 清理与未证范围

[根精确清理](../tmp/r41-game-pre2-visibility-20261029/root/cleanup-r0.json)完成：按具名清单删除32个本轮test EXE共862741359B，随后非递归删除14个空go-work目录。旧R37拒清理26件删除0，未重试。旧129项索引与历史29行共158检查行，实际仅2行重叠、156唯一；旧索引自身保持，不能把129或158写成此合并集合的唯一路径数。

[新保护索引](../tmp/r41-game-pre2-visibility-20261029/root/protected-carry-forward-r0.json)共218条唯一路径，等于旧联合156条加本轮新62条，全部metadata核对通过；旧失败、工具／oracle、产品／侧车、PNG和保存副本保留。本次三份维护文档不列冻结输入。

未运行未选CPU子、整仓／FW全套、旧大GPU／FPS矩阵、正常GUI Close／device-loss、原Game配对逐像素矩阵。HTTP没有逐对象Visibility／矩阵／排序word读面；手动View的CPU片段不冒真实SetView／Present。未知D3D9 cap下特殊UV颜色、原机FP／FTZ／DAZ／异常／NaN payload、完整原生1:1及天气Game实际创建输入等仍保原分域；M18尚未补交，不重问、不作共同前置。

后续只进入R42候选／概念源审并由根对齐完整范围；本报告不授新产品／测试／工具施工，也不预定下一版本。完整Goal仍active，KKWE未启动。
