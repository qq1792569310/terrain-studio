# 0.17.28 分层验证与HTTP失败记录：R51 Game节点退化归一

日期：2026-10-30。R51相关CPU、fresh race与唯一GPU通过，正式产品构建成功；HTTP在live Ribbon发布时失败，限定功能验收未闭。作者动作、保存审计与冷开没有完成，不能把分层通过表述为本轮功能全通过。完整War3 1.27原生视觉目标仍在进行，KKWE真实编辑未启动；当前状态只见[施工表](CONSTRUCTION-PLAN.md#当前状态)，范围见[R51计划](R51-GAME-NODE-NORMALIZATION-PLAN.md)。

## 改动与实际来源

现Game节点域按已交原叶修Full复制首轴／只归一perp.xy、LockX／LockY两次无保护归一及直接DNI Reset2零列，继续原IEEE消费者。Root外部规则、Legacy、CameraAnchored、R49 LockZ与rotationWrite保持，公开±Z视角或Eye=Target不放宽。无新公共API、State、Info、clock或预算布局；Game fullnode／逻辑source为v5、共同plan tag为v3，物理FX key／RuntimeSourceKey／原型不拆。

第一实现与首CPU来源为`f29588a7a63b3fc3e55dd15d65c1b2793b9b8e05`。新C测试补普通作者双政策安装链及当时施工表的纠错检查点为`5a60c592ddc72e48dc9da09318a8bf42a69f7ea0`，保存时明确尚未复验，产品逻辑未改。最终CPU-r1／race-r0／GPU-r0／正式产品及HTTP的产品／测试源码均为5a60c592，执行时clean、前后来源保持；后置维护不能替代实际构建来源。tmp运行器、六份HTTP脚本与独立侧车按各实源／回执另记，不算入该Git提交。

[正式构建](../tmp/r51-game-node-ieee-20261030/root/product-build-r0/build-result.json)exit0；[EXE](../bin/0.17.28/5a60c592ddc72e48dc9da09318a8bf42a69f7ea0/r51-product-r0/terrain-studio-kaiju-v3-0.17.28.exe)为21270016B、UTC ticks 639289008918588343，CLI／PE均0.17.28、AMD64，requested／actual go-work均为本版新verification槽。

## 集中CPU、race与GPU

[固定选择](../tmp/r51-game-node-ieee-20261030/b/selection-r0.json)和[GPU独立预期](../tmp/r51-game-node-ieee-20261030/b/gpu-expected-r0.json)事前冻结，未由got回填；沿[集中入口](../tmp/r51-game-node-ieee-20261030/root/run-related-r0.ps1)运行相关短集。

| 门 | 实际结果 |
|---|---|
| CPU | [cpu-r1](../tmp/r51-game-node-ieee-20261030/root/cpu-r1/summary.json)：4包6组6主11直接子／17终态通过；执行5.5422418秒，编译另计。 |
| fresh race | [race-r0](../tmp/r51-game-node-ieee-20261030/root/race-r0/summary.json)：同集合通过，无DATA RACE；执行10.2845864秒，编译另计。 |
| 唯一GPU | [gpu-r0](../tmp/r51-game-node-ieee-20261030/root/gpu-r0/summary.json)：162控点、1scene／1copy通过；执行2.8491237秒，编译另计。 |

CPU承证Game Full／X／Y与直接DNI零列分类、共享GEOS／PRE2／RIBB、生命周期／旧体及必要R49写门与scene普通／岸浪回归。C主只承证真实SetCamera／Camera.View及document.Apply到逻辑pose接纳与序号，不伪造Renderer Ready、blockRender或Present。

[GPU receipt](../bin/0.17.28/verification/r51-gpu-r0/node-ieee-receipt.json)及[PNG](../bin/0.17.28/verification/r51-gpu-r0/node-ieee.png)已由根查看。实际透视相机由斜视到合法水平，坏LockX实例与同源旋转有限邻居同场，黑／红两块9×9共162点；真实新相机pose先Prepare，后继Step／sample再Prepare，最后只copy一次。旧世界粒子／已提交环槽与新NaN点、head scratch分开，不能外推混合triangle整裁、FX独立面积、NaN payload或原Game配对像素。

[首CPU原件](../tmp/r51-game-node-ieee-20261030/root/cpu-r0/summary.json)在cleanf295收齐5主10子通过、1主1子失败。新C零缩放作者子在Apply能力门先报“对象能力清单未就绪”，尚未进入目标pose断言；[独立定位](../tmp/r51-game-node-ieee-20261030/c/cpu-r0-author-fixture-audit-r0.md)确认r9只装地形政策，生产Open及现r16／R37惯例另装对象政策。修复仅在该新子复用`r16BootstrapAuthorDocument`再`r33RuntimePrepared`，源、DOO、Apply、时间线、断言和产品门均保持；5a60c592保存后才集中复验，不加dirty来源豁免。

## HTTP实际失败与未运行范围

HTTP复用R45已封地图／expected与根适配的R49六脚本，[14文件manifest](../tmp/r51-game-node-ieee-20261030/root/http-frozen-manifest-r0.json)保存具体tmp实源。PID197320的[main-r0失败回执](../tmp/r51-game-node-ieee-20261030/c/http-r0/invoke/main-r0/report/failure.json)记录Open完成：首回执sample93已呈现，其后实际相机代2仍有新帧，最后呈现／Ready为sample126。

[原日志](../tmp/r51-game-node-ieee-20261030/c/http-r0/launch/main-r0/work/native.log)在04:02:38.283先记裸`ErrRibbonUnsupported`对应的“RIBB实际消费者尚未支持”，宿主live发布失败并blockRender；38.400暂停job才因“画面恢复前不能改变模型播放状态”被拒。这不是通过加等待即可归责的工具超时。[保存失败态](../tmp/r51-game-node-ieee-20261030/root/http-main-r0-failure-state-r0.json)为Document revision1、Dirty=false、8摆放，公共Timeline／GlobalElapsed710ms、paused=false；最后接纳Effects为order8／step124／pose7，代表岸浪model9的已接纳FrameMS381，不能把公共710ms当失败候选的轨道帧。

[宿主只读审计](../tmp/r51-game-node-ieee-20261030/c/http-main-r0-host-failure-audit-r0.md)区分实际pose发布、重封与后续播放保护。A已确认既交304／305可支撑后继KRAL负值／异常转换候选，但现场未保失败实例、实际frame或q；不得把875等离线算式写成现场实测，也不在本轮补产品或改输入来回填通过。

| 公开流程 | 本轮实际完成量 |
|---|---|
| Open及呈现 | Open完成，后续最后呈现sample126；完整主流程failed。 |
| 作者动作／暖恢复 | 作者动作0；暖恢复未执行。 |
| HTTP PNG／Save | PNG0／Save0。 |
| 独立保存审计 | 实际运行0；[工具构建](../tmp/r51-game-node-ieee-20261030/root/save-audit-build-r0/summary.json)以f295及本轮六份tmp源记录，exit0只证明可编译，不能替代审计。 |
| 同EXE新PID冷开 | 0；未启动冷开流程。 |

[严格停止](../tmp/r51-game-node-ieee-20261030/c/http-r0/stop/main-failed-r0/summary.json)核PID／镜像／创建时间及服务session，identityMatched／serviceSessionVerified均true，controlled_stop；不是正常GUI Close。最近包含作者、保存审计与冷开的限定通过仍见[0.17.27报告](ACCEPTANCE-0.17.27.md)，该旧结果不补齐本轮失败。

## 环境、清理与边界

工具显式继承本轮tmp telemetry／off、tmp/tool-cache、TMP／TEMP及0.17.28新verification槽；[初始实际go-env](../tmp/r51-game-node-ieee-20261030/root/environment-r0/result.json)和各构建／执行回执按其实际记录范围使用，不外推产品构建每个子进程都逐项回读。owner形成时静态与最终集中编译／执行分层记录。

[本轮清理](../tmp/r51-game-node-ieee-20261030/root/cleanup-result-r0.json)确已尝试删除13个test.exe与1个构建中间EXE，共402478488B；CreateProcess前自动审批以`blocked by policy`拒绝，commandDispatched=false、删除0、cleanupComplete=false，无重试／绕过。旧R49／R46／R45／R37拒清项未触碰；原失败、PNG／receipt、正式产品与冻结输入保持。[tmp快照](../tmp/r51-game-node-ieee-20261030/root/tmp-budget-r0.json)形成时3552869B／128MiB，共享cache除外、非实时。

未运行全仓／FW全套或无关旧矩阵；未证明公开±Z坏相机、CameraAnchored点来源、全FP／NaN payload、原机配对像素、正常Close／device-loss或完整环境／factory。完整渲染目标尚未完成，KKWE未启动；后继候选不构成本报告对新产品或新版本的实施授权。
