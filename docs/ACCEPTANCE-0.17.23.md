# 0.17.23 限定验收：R44 Game RIBB KRTX与unitRect UV

日期：2026-10-29。R44限定功能门已通过；完整Goal active，KKWE未启动。状态只见[施工表](CONSTRUCTION-PLAN.md#当前状态)，行为范围见[冻结计划](R44-GAME-RIBB-KRTX-PLAN.md)。

## 范围与实际来源

本轮以独立RibbonTextureSlotDomain／最外RT1接入Game KRTX，按effective compiled0选择原DWORD32 left值，并在现V3 unitRect内按逐float32次序生成UV。Legacy分支、公共reader与既有源准入保持；typed raw2／3可达不等于本轮已验证原生wire资格。同raw物理定义、Runtime、canonical0缓存继续共享，不扩RS／RV域含义。

五域先共同验证再绑定，报价沿原wallet每真实pose前扣一次。ordinary／真实shore-derived、混合发布、冷010→111同ID／F0、已发布旧尾、暖恢复、候选Abort及两处真实冻结点保原强门；相机沿已接纳status.View。失败保作者与错误，不承诺先行globalStep／较早hook整体回滚。

[首完整40件检查点](../tmp/r44-game-ribb-krtx-20261029/root/implementation-saved-r0.json)为clean c9e7f2627b134c69ae892c566e70053275e71110。新CPU夹具修复后，[检查点r1](../tmp/r44-game-ribb-krtx-20261029/root/implementation-saved-r1.json)为clean **f9bd70a444235ec3a60e99a39f7f9980162d4705**；最终CPU、fresh race、GPU、产品、独立侧车及HTTP均用此实际来源。后置维护不替换构建或验证来源。

[产品构建](../tmp/r44-game-ribb-krtx-20261029/root/product-build-r0/build-result.json)ready／exit0，EXE21183488B／ticks639288802715897857，CLI与AMD64 PE均0.17.23；[侧车构建](../tmp/r44-game-ribb-krtx-20261029/root/input-tool-build-r0/summary.json)同源通过，6552576B／ticks639288802507970215。Go1.26.0 windows/amd64、显式x64 GCC、Python3.12.10及实际task telemetry/off见[环境原件](../tmp/r44-game-ribb-krtx-20261029/root/tool-environment-r0/summary.json)。

## 集中结果与保留原件

[根限定验收审定](../tmp/r44-game-ribb-krtx-20261029/root/central-acceptance-review-r0.json)通过。CPU／race沿唯一38主107直接子、四包5组，含145个去重terminal及8个斜杠Budget叶；编译另计，不将CPU与独立GPU时间相加。

| 集中门 | 实际结果与原件 |
|---|---|
| CPU-r1 | [原件](../tmp/r44-game-ribb-krtx-20261029/root/cpu-r1/summary.json)：四包编译退出0，38主107直接子全通过、0fail／0skip，执行12.8963908s。 |
| fresh race-r0 | [原件](../tmp/r44-game-ribb-krtx-20261029/root/race-r0/summary.json)：fresh四包编译退出0，同38／107及5组全通过，无DATA RACE，执行58.9734754s。 |
| 唯一GPU-r1 | [原件](../tmp/r44-game-ribb-krtx-20261029/root/gpu-r1/summary.json)：1主0子、512²单scene／单copy，两块9×9共162点、容差0，执行3.0395512s。 |

GPU用1raw／2逻辑view、三次真实pose，核完整40顶点／12个WORD索引、两条六DWORD队列行、push及receipt。Game slot1蓝与Legacy slot0红各81点；分母不含额外背景样点。根已查看[GPU PNG](../bin/0.17.23/verification/r44-gpu-r1/ribb-texture-slot.png)；它证明现unitRect有限面积消费，不是原Game配对像素或全DWORD范围的颜色金样。

| 保留类别 | 归因与处置 |
|---|---|
| GPU事前静态标签 | [独立GPU-r1](../tmp/r44-game-ribb-krtx-20261029/a/oracle-freeze-gpu-r1.json)仅把两个Control.ID改为G_slot1_blue／L_slot0_red；坐标、数值、像素、raw均保原，未从got回填。 |
| 首CPU新增夹具 | [首轮](../tmp/r44-game-ribb-krtx-20261029/root/cpu-failure-decision-r0.json)在c9e7来源37／38主、106／107子通过，唯一新MDX子把Classic Node0定义与Node1 publication相配，原门正确拒绝。[修复](../tmp/r44-game-ribb-krtx-20261029/root/cpu-fixture-repair-review-r0.json)只选合法Game编译入口并沿R37真实ScalarPrepare／Sample链，不改产品、gold或子数。 |
| 根GPU首次入口 | [GPU-r0](../tmp/r44-game-ribb-krtx-20261029/root/gpu-r0/summary.json)漏参数，GPU入口未执行；修正调用后形成上述GPU-r1，不把首次入口失败记为像素失败。 |
| C HTTP启动前工具 | [原失败](../tmp/r44-game-ribb-krtx-20261029/root/http-launch-tool-failure-r0.json)的两个helper仍指0.17.22／r43编译根，被正确守卫拒绝；未到StartProcess、无PID、无编辑／Save／PNG。[新http-r1修复](../tmp/r44-game-ribb-krtx-20261029/c/http-tools-repair-r0.json)只改helper根、真实metadata及本轮记录路径门；五个r0工具与失败目录保留，产品未重建，R28-r0→R26-r1→R16父链保持。 |

## 公开作者、保存与同EXE新PID冷开

成功的[主流程main-r0](../tmp/r44-game-ribb-krtx-20261029/root/http-main-r0/result.json)使用新http-r1工具，PID213976，completed=true。主流程完成四态289×7B、Undo／Redo、M／Scope／P1、同Doc暖恢复和同身份新帧，Save1。[同EXE新PID冷开](../tmp/r44-game-ribb-krtx-20261029/root/http-reopen-r0/result.json)为PID227120，completed=true、冷开1、Save0；只打开保存副本核最终作者／资源与新帧，不重演主作者历史。旧http-r0同名启动目录是进程前失败原件，不与成功主流程混记。

[输入审计](../tmp/r44-game-ribb-krtx-20261029/a/input-audit-before-r0.json)和[独立保存审计](../tmp/r44-game-ribb-krtx-20261029/a/save-audit-r0.json)通过：26=24正文+2内部、8作者、512B前缀保持。plain2092B整保，仅mixed／Ready各加32B KRTX至2536／2640B，原RS144B／171B PRE2及其它轨道、MTLS、纹理保持。保存正文ByteChanged与逻辑写集均仅war3map.w3e／war3map.wpm，内部(attributes)变化单列；原DOO、特殊尾、作者、路径P1及地形redone均匹配。

根已查看[主PNG](../bin/0.17.23/acceptance/r44-http-main-r0/recovered.png)及[冷PNG](../bin/0.17.23/acceptance/r44-http-reopen-r0/cold.png)，两次服务重复读取均与文件字节相同，完成／捕获身份按根审定核验。[主StrictStop](../tmp/r44-game-ribb-krtx-20261029/c/http-r1/stop/main-r0/summary.json)与[冷StrictStop](../tmp/r44-game-ribb-krtx-20261029/c/http-r1/stop/reopen-r0/summary.json)均为真实PID／创建／session匹配后的controlled_stop，terminated=true；不冒正常GUI Close或device-loss。

HTTP没有逐对象slot／UV读面，截图不作为RIBB UV数值gold，静止条带IndexCount也不冒该目标有限面积。精确bits和有限面积由独立三pose CPU／GPU承证，State接纳不代替同身份新帧。

## 清理、保护与后继边界

较早根验收审定中的cleanupPending由后续[收口事实](../tmp/r44-game-ribb-krtx-20261029/root/closeout-facts-r0.json)及[实际清理](../tmp/r44-game-ribb-krtx-20261029/root/cleanup-result-r0.json)闭合：仅删除19个本轮EXE（18个.test.exe及A预编译侧车）共521682703B、18个空工作目录，无递归、0拒清。旧R37拒清理26件未重试、删除0；496旧保护metadata保持，产品／实际侧车／PNG／SaveAs／raw／oracle和成功失败原件保留。清理后[临时容量核对](../tmp/r44-game-ribb-krtx-20261029/root/tmp-budget-r0.json)为667件／20195219B，小于128MiB；这是维护和后继索引形成前的时点值。

未运行未选CPU子、全仓／FW全套、旧大GPU／FPS矩阵、正常Close／device-loss或新原机取证。R44实际输入仍raw1，只按形成时unitRect合同验收；未覆盖raw2／3原生8B wire与V3现typed16B差异的完整闭合，也未验证任意矩形／全DWORD像素等价，不表述为原生1:1完成。

验收后，根按[晚间补授](../tmp/r44-game-ribb-krtx-20261029/root/late-intake-maintenance-grant-r0.json)固定接收研究窗口b19b9186..8d70fa01ca84c5e48a36ae710f37d42437b8b28d，共24提交／30文本（25增5改），不追后续HEAD。对应[固定提交原字节快照](../tmp/r44-game-ribb-krtx-20261029/root/late-delivery-snapshot-r0/manifest.json)保持，不冒活动工作区全文审计。c4fac1d4补齐三整数reader全文：正常路径无interp分支、count×8；95D430的16B裸值为(0,0,1,1)，f32 bit字为00000000／00000000／3F800000／3F800000。两项外证已交，撤销待用户补交状态，详见[入账附记](R17-EXISTING-EVIDENCE-INTAKE.md#2026-10-29晚间-r44-krtx补证已收与后继边界)及[请求撤项](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-29晚间-r44撤销两项krtx外证待交状态)。这是晚间静态补证，不改或重验本轮raw1，不把新资料回填为原机配对像素结果；实际验收来源仍f9bd70a。

下一步仅先对native整数wire差异做只读完整模块设计，继续渲染路线；普通type0／3持久hint资料已有，可随后限定设计，不重索M18。本次不授R45实施或新正式计划，完整Goal active，KKWE未启动。
