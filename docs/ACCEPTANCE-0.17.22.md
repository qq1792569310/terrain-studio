# 0.17.22 限定验收：R43 Game RIBB 三scalar

日期：2026-10-29。R43限定功能门已通过；完整目标仍active，KKWE未启动。状态只见[施工表](CONSTRUCTION-PLAN.md#当前状态)，行为范围见[冻结计划](R43-GAME-RIBB-SCALARS-PLAN.md)。

## 实现与实际来源

本轮只接入普通Game kind4的KRHA／KRHB／KRAL三个caller，保各自F／hint边界，逐f32结果进入实际上下沿与PackedARGB。独立样本64／32／1在Hermite中点得到Game24／12／alpha96，对照Legacy64／32／255。独立RibbonScalarDomain与最外RS1沿正式ordinary／真实shore-derived／混合路径传递，同raw物理定义、Runtime与pureFX canonical仍共享；不借KRVS／Node域选三个属性，不扩KRCO或KRTX。

报价在原wallet按每真实pose前扣一次。共同域绑定、候选Abort、原六cache／Clone规则、冷010→111同ID与构造RNG、已发布旧尾及暖恢复均保完整门；两处PRE2 SnapshotForRender与已接纳status.View继续沿既有路径。异常alpha仅实际write按限定q域受控拒绝，Node0高度窄门不扩大到Node1 IEEE或hidden旧尾；失败保作者，不承诺先行globalStep／CRT／较早hook整体回滚。它们只按本轮合同验收，不代表原机异常ftoui全域已证。

[首实现检查点](../tmp/r43-game-ribb-scalars-20261029/root/implementation-saved-r0.json)为clean27869db74df257f182da68bcdd6c005a7da42685，共40件。仅新测试与状态修复后，[实现检查点r1](../tmp/r43-game-ribb-scalars-20261029/root/implementation-saved-r1.json)为clean **7573c7232dc0dfa4f061cd9b3f4fd6b3cef5ca43**；最终CPU、fresh race、GPU、产品、侧车及HTTP均用此实际来源。后置维护HEAD不替换构建来源。[r2绑定](../tmp/r43-game-ribb-scalars-20261029/root/implementation-saved-r2.json)只换临时HTTP工具，没有新产品Git提交。

[权威产品build-result](../tmp/r43-game-ribb-scalars-20261029/root/product-build-r43-product-r0/build-result.json)为ready=true／exit0，EXE21173248B／ticks639288679050855242，CLI与AMD64 PE均0.17.22。[侧车构建](../tmp/r43-game-ribb-scalars-20261029/root/input-tool-build-r0/summary.json)同源通过，6547456B／ticks639288678802937740。构建后的控制台曾误读result.json；权威文件实际为build-result.json，不记产品构建失败。Go1.26.0 windows/amd64、显式x64 GCC、Python3.12.10及实际task telemetry/off见[环境原件](../tmp/r43-game-ribb-scalars-20261029/root/tool-environment-r0/summary.json)。

## 集中结果与失败原件

[首类型检查](../tmp/r43-game-ribb-scalars-20261029/root/types-r0/summary.json)在27869db来源四包通过、测试函数0。随后[首CPU失败归责](../tmp/r43-game-ribb-scalars-20261029/root/cpu-failure-review-r0.json)记录7组13.5478568s、32／33主与98／100子通过，无超时；仅新B主的两子失败：Legacy同源夹具误用key61对照a/b的60，触发原强alias门；warm断言把R16.Input合法QuoteUpdate(0)／Freeze头重封后的wrapper与Input前指针误比，WarmClone本身没换指针。只修新测试的同源输入与书签，产品、旧oracle和原门均未改，原失败保留。

| 集中门 | 实际结果与原件 |
|---|---|
| CPU-r1 | [原件](../tmp/r43-game-ribb-scalars-20261029/root/cpu-r1/summary.json)：四包编译退出0，33主100直接子／四包7组全通过，0fail／0skip，执行13.115786s。 |
| fresh race-r0 | [原件](../tmp/r43-game-ribb-scalars-20261029/root/race-r0/summary.json)：fresh四包编译，同33／100及7组全通过，0fail／0skip，执行45.8543342s。 |
| 唯一GPU-r0 | [审定](../tmp/r43-game-ribb-scalars-20261029/root/gpu-review-r0.json)：1主0子，512²单scene／单copy，6个9×9 patch共486点通过，执行3.1304938s。 |

CPU／race按唯一33／100集合核完整terminal，含8个斜杠Budget叶；编译另计，CPU与GPU独立时间不相加。[独立oracle审定](../tmp/r43-game-ribb-scalars-20261029/root/oracle-review-r0.json)保CPU-r0原件，仅将hidden旧尾六个Ready布尔更正为CPU-r1；数值／raw不变，未从got回填。

GPU为1raw／2逻辑view、三次真实pose，完整40顶点／12个WORD索引、两条六DWORD kind3行、6runs，model storage0B；Prefix只按实际输入目录重组排后行，不冒额外原始排序前buffer。两Game内部patch按原始GPU读回RGBA(96,96,96,195)、容差1；其余两黑两白patch容差0，486分母不含额外背景样点。根已看[GPU PNG](../bin/0.17.22/verification/r43-gpu-r0/ribb-scalars.png)：PNG中心独立解码为(126,126,126,195)，与raw读回合同分层记录，不混用或反填gold；不是原Game配对像素。

## 公开作者、保存与同EXE新PID冷开

[HTTP审定](../tmp/r43-game-ribb-scalars-20261029/root/http-review-r0.json)连接成功的[main-r1](../tmp/r43-game-ribb-scalars-20261029/root/http-main-r1/result.json)与[reopen-r0](../tmp/r43-game-ribb-scalars-20261029/root/http-reopen-r0/result.json)。主PID216400完成四态289×7B、Undo／Redo、后继M／Scope／P1、同Doc暖恢复及同身份新帧，Save1；同一实际EXE的新PID229492只冷开保存副本，核最终redone／P1／资源、控制后新帧与Save0，未重演主作者历史。

[输入审计](../tmp/r43-game-ribb-scalars-20261029/a/input-audit-before-r0.json)及[独立保存审计](../tmp/r43-game-ribb-scalars-20261029/a/save-audit-r0.json)均通过：26=24正文+2内部、原18正文+6新增正文、8作者与512B前缀保持。plain2092B整保，仅mixed／Ready各增三条48B scalar轨至2504／2608B，原171B PRE2、KP2V、KRVS、KRCO、MTLS／TXAN等保全。保存正文ByteChanged仅war3map.w3e／war3map.wpm，内部(attributes)变化单列，作者及最终P1匹配。跨Doc完整32字段中R005无差，R006／R008各仅Asset／ModelSourceKey差，每个Doc的profile与playback分别匹配，没有扩例外。

根已实际打开[主流程PNG](../bin/0.17.22/acceptance/r43-http-main-r1/recovered.png)与[冷开PNG](../bin/0.17.22/acceptance/r43-http-reopen-r0/cold.png)，均1280×780，捕获／完成flight身份按审定核验。[主StrictStop](../tmp/r43-game-ribb-scalars-20261029/c/http-r0/stop/main-r1/summary.json)和[冷StrictStop](../tmp/r43-game-ribb-scalars-20261029/c/http-r0/stop/reopen-r0/summary.json)均匹配真实PID／创建／session后受控停止；不冒正常GUI Close。HTTP无逐对象三scalar读面，Layer0不冒GEOS Layer2数值，静止条带IndexCount不冒目标有限面积；精确值与面积由独立三pose CPU／GPU承证。

首次main-r0在driver.initialize输入预检失败，未到run、无result／编辑／Save／PNG。[修复事实](../tmp/r43-game-ribb-scalars-20261029/c/http-driver-repair-facts-r0.json)明确旧run.py四处残留2464／2360长度门，与合法新正文2608／2504不符；只在同目录新run-r1.py对齐四个常量，原母本／全文相等／171B门、三brush及R28-r0→R26-r1→R16父链保持。旧driver、失败及blank PID202628的受控Stop保留；[新wrapper](../tmp/r43-game-ribb-scalars-20261029/root/run-http-r2.ps1)重新绑定真实metadata后成功，产品与期望未因该工具失败改动。

## 清理、保护与未证边界

[根精确清理](../tmp/r43-game-ribb-scalars-20261029/root/cleanup-r0.json)已通过：仅删除17个本轮.test.exe共474807126B及8个空go-work目录，无递归。产品、侧车、邻接DLL、PNG、SaveAs、raw、oracle及成功／失败原件保留；旧319保护无差，R37拒清理26件未碰、删除0。

[保护计划](../tmp/r43-game-ribb-scalars-20261029/root/protection-plan-r0.json)列496唯一=旧319+新177，只有本报告与维护facts待落齐；停写后的实际metadata封存见[后续保护索引](../tmp/r43-game-ribb-scalars-20261029/root/protected-carry-forward-r0.json)。本报告只亲读计划，不预填根后续seal通过；Construction／README两热入口不列冻结。

未运行未选CPU子、全仓／FW全套、旧大GPU／FPS矩阵、正常Close／device-loss、原机新取证或配对像素。flags&4降级profile、非常规ftoui／原机FP／FTZ／DAZ／NaN载荷、KRCO／KRTX、其它PRE2及完整原生1:1保各域边界。普通type0/3 M18资料已足以限定设计，V3持久hint实现及非单调历史验收未做，不再称外部未交或索用户，也不作R43前置。[研究增量b19b9186](../tmp/r43-game-ribb-scalars-20261029/root/war3dll-intake-delta-r1.json)只是两文件V2／V3对照与入口，自声明非独立原机复算，不改变已采结论。

收口后审定KRTX候选，继而普通type0/3持久hint；当前不授下一轮产品或正式计划、不预填新版本。完整Goal active，KKWE未启动。
