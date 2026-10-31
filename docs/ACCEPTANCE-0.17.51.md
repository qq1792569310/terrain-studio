# 0.17.51 限定验收：R77真实附件与正常嵌套

2026-11-01。[R77](R77-ATTACHMENT-PLAN.md)非空ATCH.Path真实child／grandchild、共同NodePose、独立时钟、KATV显隐与逐级截断opacity，以及作者／历史／暖恢复／保存审计／同EXE新PID冷开闭环限定通过。这是V3覆盖政策下的受控实图，不冒原机逐像素；完整渲染与KKWE真实编辑未完成，后继只见[唯一施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 构建来源与EXE

| 项 | 事实 |
|---|---|
| 来源 | `4fd30cdb85d1a5f7d21c5a7bc4377a55753cfb23`（codex/v3-foundation）clean，构建前后status空、commitMatchesWorktree=true，source／render／runtime／host preserved=true；Kaiju 7f68f14／libs 14ec049 |
| 命令 | `pwsh -NoProfile -File tmp/r77-attachments-20261031/root/with-env-r0.ps1 -TempDirectory …/root/product-build-r0-temp -GoTmpDirectory …/bin/0.17.51/verification/r77-product-r0/go-work -Script scripts/build.ps1 -Mode production -RunName r77-product-r0 -RecordDirectory …/root/product-build-r0 -ExpectedSourceSHA 4fd30cdb85d1a5f7d21c5a7bc4377a55753cfb23`；包装只完整继承[environment-r0](../tmp/r77-attachments-20261031/root/environment-r0/environment.json)并改TMP／TEMP |
| 回执 | [build-result.json](../tmp/r77-attachments-20261031/root/product-build-r0/build-result.json) ready=true、exit0；go1.26.0 windows/amd64、MinGW gcc 15.2.0，go-work requested=actual |
| EXE | `bin/0.17.51/4fd30cdb85d1a5f7d21c5a7bc4377a55753cfb23/r77-product-r0/terrain-studio-kaiju-v3-0.17.51.exe`，21881856B／UTC ticks639290647278520420；CLI `terrain-studio-kaiju-v3 0.17.51`，PE 0.17.51.0、AMD64／PE32+ |
| 实际argv | `build -trimpath -buildvcs=false -ldflags "-linkmode=external -s -w -H=windowsgui" -o …\bin\0.17.51\verification\r77-product-r0\terrain-studio.compiled.exe ./bin/0.17.51/verification/r77-product-r0/main-package` |

主流程、诊断探针与冷开均用此同一EXE；本轮没有改产品源码，未重建。

## 输入与CPU／race

冻结输入`bin/0.17.51/acceptance/r77-attachment-input-r0`按[input-freeze-r0](../tmp/r77-attachments-20261031/root/input-freeze-r0.json)不变。HTTP驱动要求的audit模式报告此前未生成；用与generate同一身份的输入工具执行一次`-mode audit`，[input-audit-r0.json](../tmp/r77-attachments-20261031/b/input-audit-r0.json) passed、unit156、rawSourceUnchanged=true、fileHashesComputed=false。

四包直接CPU父及fresh race已由根在4fd30cd执行并通过，本轮不重跑：race见`tmp/r77-resume/race.sh`与`tmp/r77-resume/logs/race-{mdx,render,si,app}.log`（均ok，app 290.4s）。R30／R45两处布局／报价断言在旧HEAD b3ecda8同样失败，属旧夹具漂移，不处理。

## HTTP主链、保存审计与冷开

编排为[flow-r0.ps1](../tmp/r77-attachments-20261031/root/flow-r0.ps1)：输入审计→冻结清单→launch→invoke-budget→严格Stop→audit-save→冷开；各步命令与退出码在`tmp/r77-attachments-20261031/root/*.command.json`，B工具原回执在`tmp/r77-attachments-20261031/b/http-r0/{launch,invoke,stop}/`。

| 流程 | 身份与结果 |
|---|---|
| main-r0 | PID113436，工具断言失败于首个check_focus（见下节），[failure.json](../tmp/r77-attachments-20261031/b/http-r0/invoke/main-r0/report/failure.json)保留，无PNG |
| probe-r0／r1 | 诊断，各自独立PID283288／256552，首个check_focus后停止，不产生验收结果；[r0](../tmp/r77-attachments-20261031/root/probe-r0/report/probe.json)／[r1](../tmp/r77-attachments-20261031/root/probe-r1/report/probe.json) |
| [main-r1](../tmp/r77-attachments-20261031/b/http-r0/invoke/main-r1/report/result.json) | PID274476／Doc42c569a0b530f15ef97bb146be7e75a7，completed=true，214s／预算900s，rev7，Scene1→2，Save1 |
| [save-audit](../tmp/r77-attachments-20261031/b/save-audit-main-r1-r0.json) | passed，比较1149成员 |
| [reopen-r0](../tmp/r77-attachments-20261031/b/http-r0/invoke/reopen-r0/report/result.json) | 同EXE新PID221148／Doc686d729ae7290e62afeb961f99a1baa0，completed=true，175s／预算600s，rev1、Save0、newPIDColdCount1 |

main-r1实际覆盖：
- 正向播放：timeline+1310ms，PRE2 LiveParticles与RIBB NonEmptyStrips非空，具名child相位变化；再暂停后grandchild的500ms锚点按文档时间推进。
- 暂停父帧100／300／600／850：普通父child opacity 255／0／127／255、grandchild 127／0／63／127，Drawn同步；child／grandchild ModelInstanceID 261／262跨显隐不变，父seek不改子相位，World与事前独立数学一致。
- 作者：地形H（41号+64）→Move(+128X)保child身份→Delete使AttachmentInstances减2且旧child离开观察→Undo生成新child 1275／1276→Redo删除→Undo生成新child 1278／1279；终态父保持移动位置。
- 同Doc暖恢复：Scene1→2，相机／环境／暂停／SimulationRevision不变，child身份与World保持，AttachmentInstances 473。
- Save：`r77-main-r1/saved.w3x` 10255692B，WrittenMembers DOO／W3E／WPM。独立审计逻辑写DOO／W3E／WPM，字节仅DOO（受控父X+128）与W3E（41号四点）变化，WPM正文及全部未写成员保全，allUnwrittenContentPreserved／rawSourceUnchanged=true。
- 冷开：按作者字段、原ordinal／类型／归属／有效色／World及41号作者点重新匹配通过，附件四时点与主流程移动后值一致。

五个严格Stop（main-r0、probe-r0、probe-r1、main-r1、reopen-r0）均controlled_stop，identityMatched／serviceSessionVerified／terminatedByThisTool=true；本轮自启进程已全部停止。

## PNG与看图

main-r1共11张：`bin/0.17.51/acceptance/r77-main-r1/`下source、focus-main-visible-before-2／5／6、hidden-7、half-8、visible-after-9／13／16、focus-recovered；reopen-r0共7张：`bin/0.17.51/acceptance/r77-reopen-r0/`下focus-reopen-visible-before-2／5／6、hidden-7、half-8、visible-after-9、reopened。均1280×780，逐图色块统计见[png-stats-r0.log](../tmp/r77-attachments-20261031/root/png-stats-r0.log)，看图记录见[png-visual-review-r0](../tmp/r77-attachments-20261031/root/png-visual-review-r0.json)。

- 可见帧：普通父与单位父两组附件都实际画出。child两片：ReplaceableId1队色片（普通父默认红、单位父有效色02青）与grid橙片；grandchild为两片间偏后的蓝色小片；child PRE2粒子贴图可见。
- hidden帧两组整树消失，其余场景保持；half帧child与grandchild同时半透明。
- recovered与reopened帧中普通父组右移并与单位父青片部分重叠，单位父组不动；冷开画面与暖恢复一致。

## 失败与修复

本轮没有产品失败，产品源码未改。两类工具问题如下，原件均保留。

1. 根编排：首版flow以子pwsh管道捕获launch-http.ps1输出，产品经Start-Process继承管道写端，父进程等不到EOF而卡住（launch.json本身已正确写出，PID113436）。按PID与命令行只停自启的flow pwsh 283320；改为本进程内调用launch-http.ps1，main-r0复用该次已核身份的启动，见[说明](../tmp/r77-attachments-20261031/root/launch-main-r0.note.json)。
2. B驱动两处断言，修于新副本`run-budget-r1.py`／`invoke-budget-r1.ps1`（r1清单[http-manifest-r1](../tmp/r77-attachments-20261031/root/http-manifest-r1.json)）；r0原件、main-r0失败及其余B工具未改：
   - TerrainOrder时序：r0要求`Effects.TerrainOrder == Document.TerrainOrder`。探针实测暂停时地形调度维护仍逐tick推进Doc Order（5秒内24→37），FX在owner接纳维护delta后才跟上，同一`/v1/state`内常差1—2；main-r0与probe-r1均因此失败。产品合同只要求按Doc／Revision／Order／PosePublishSerial核同事件，r1改为同revision且FX Order不超前于Doc。
   - 单位父观察窗：合同只给稳定DFS前8条，派生图共473个附件实例。probe-r1实测前8为普通父R77P（Slot5202）的child／grandchild，加原图ngol／ugrv／e001／e002（Slot5212—5245）的真实ATCH子；单位父R77U是第156条单位（Slot5358），结构上不可能进入窗口，这是合同内行为。r1只对“unit且无child且Truncated”记`attachmentObserved=false`及原因，不计通过；普通父仍须child／grandchild完整出现。

## 未验证边界

- 单位父的child／grandchild未进入HTTP观察窗：其World、127→63截断与Drawn只由直接CPU测试及PNG青组承证；HTTP仅核单位父自身播放、Handle／资源、有效色与World。
- PNG由执行者看图确认大体正确，不是原机或逐像素gold；ribbon条带在暂停帧中不易单独辨认，具名child FX发射与三名单由直接生命周期测试承证，汇总FX只证场景非空。
- 未做PRE2／RIBB连续全blend淡化、整仓／FW／FPS、GPU大矩阵或坏源／循环HTTP（后者只有直接CPU样本）。受控Stop不是正常GUI Close或device-loss。
- 观察到暂停时维护仍逐tick推进Order并触发FX新发布；本轮未判定其是否收敛或有性能影响，只记录，不作产品修复依据。
- R30／R45旧夹具漂移未处理。按R77禁令未清理：`bin/0.17.51/verification`各槽及空的`acceptance/r77-main-r0`、`r77-probe-r0`、`r77-probe-r1`保留；本轮tmp约80MiB，低于128MiB上限。
