# 0.17.27 限定验收：R49 Game普通节点LockZ

日期：2026-10-30。R49限定功能验收通过，清理未闭；完整War3 1.27原生视觉目标继续，KKWE真实编辑未启动。当前状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)，合同见[R49计划](R49-GAME-LOCKZ-PLAN.md)，[根收口原件](../tmp/r49-game-node-camera-20261030/root/closure-r0.json)保实际范围。

## 改动与实际来源

现Game节点域只修落到源0x40／compiled mode0x20的LockZ退化基，并补同次旋转采样的实际应用门：缺轨／compiled0／local空窗不额外乘identity，显式identity键及有pair的mode3仍应用，DNI先restore。Full／LockX／LockY、CameraAnchored、Legacy与T／S原规则保持。沿现共同NodePose和GEOS／PRE2／RIBB消费者，无新公开API、字段、clock或预算；Game full node／逻辑source为v4、共同plan tag为v2，物理FX key／RuntimeSourceKey／原型不拆。

完整实现检查点为`5451c49b94eff9ab01dd295e0248c2de7df67ba5`；两处测试夹具及当时施工表的独立纠错检查点为`f339de19d680928ad57014ccff1bbbdbc8f7c9ea`，保存时明确尚未复验。最终CPU／race／GPU／正式产品及HTTP的产品／测试源码均为f339，执行时clean、前后保持；产品逻辑仍来自5451，验收期未作产品修复。tmp运行器、六份HTTP脚本及独立侧车按各实际源码／回执另记，不算入上述Git提交。后置验收维护不替代实际构建来源。

[正式产品构建](../tmp/r49-game-node-camera-20261030/root/product-build-r0/build-result.json)exit0；[EXE](../bin/0.17.27/f339de19d680928ad57014ccff1bbbdbc8f7c9ea/r49-product-r0/terrain-studio-kaiju-v3-0.17.27.exe)为21268992B、UTC ticks 639288977726773388，CLI／PE均0.17.27、AMD64，requested／actual go-work均为本版新verification槽。

## 集中验证与原失败

[固定选择](../tmp/r49-game-node-camera-20261030/b/selection-r0.json)及[GPU独立预期](../tmp/r49-game-node-camera-20261030/b/gpu-expected-r0.json)事前冻结，未从got回填；只运行相关短集。

| 门 | 实际结果 |
|---|---|
| CPU | [cpu-r2](../tmp/r49-game-node-camera-20261030/root/cpu-r2/summary.json)：5组6主12直接子、18终态全通过，coverageErrors为空；执行3.4863945秒，编译另计。 |
| fresh race | [race-r0](../tmp/r49-game-node-camera-20261030/root/race-r0/summary.json)：同集合全通过，无DATA RACE；执行9.5621332秒，编译另计。 |
| 唯一GPU | [gpu-r0](../tmp/r49-game-node-camera-20261030/root/gpu-r0/summary.json)：通过，162点、1scene／1copy，实际Game／Legacy双域GEOS／PRE2／RIBB；执行2.3720441秒，编译另计。 |

独立identity／零pivot见证的HELP NodeStack为前两列六NaN、第三列001、平移000，NodeWorld后继平移三NaN；无KGRT子保有限第三列，显式identity有写则继续真实乘法。分类与有限列不等于48B全NaN，也不冻结原机符号／payload。实际普通／派生消费者、出生／非空ring、上传／WORD、相机新pose、旧flight及生命周期由所选CPU与GPU receipt承证。

[GPU receipt](../bin/0.17.27/verification/r49-gpu-r0/node-lockz-receipt.json)及[PNG](../bin/0.17.27/verification/r49-gpu-r0/node-lockz.png)已由根查看：Legacy有限GEOS为红，Game受影响GEOS露出绿色地面。162点只承证该有限GEOS场景；静止Ribbon有实际索引／消费，不据此声称有限strip面积像素，NativePixelGold=false，不冒原Game配对图或NaN光栅等价。

[首CPU失败与纠错原件](../tmp/r49-game-node-camera-20261030/root/cpu-failure-and-repair-review-r0.json)分别保留：[cpu-r0](../tmp/r49-game-node-camera-20261030/root/cpu-r0/summary.json)因根父环境漏传在编译前退出，测试命令／函数均0；[cpu-r1](../tmp/r49-game-node-camera-20261030/root/cpu-r1/summary.json)以clean5451完整收齐原短集，4主10子通过、2主2子失败。A[独立方程](../tmp/r49-game-node-camera-20261030/a/cpu-r1-fixture-review-r0.md)确认本源rate8、先1ms累积.008再500ms，trunc(.008+4)=4，原期待误用了旧rate16；C[严格来源审计](../tmp/r49-game-node-camera-20261030/c/cpu-r1-shore-fixture-audit-r0.md)确认岸浪缺席查询须用既有r32严格reader，修复仅替换新测试构造器。模型源、时间线、独立GPU预期与产品门均未改，f339保存后才执行cpu-r2；未加dirty来源豁免或另造结果复用框架。

## 公开接线、保存与冷开

HTTP复用R45已封地图／expected及R47六工具，按本轮[14文件清单](../tmp/r49-game-node-camera-20261030/root/http-frozen-manifest-r0.json)记录具体tmp实源，仅适配版本、真实EXE与输出槽。[主HTTP](../tmp/r49-game-node-camera-20261030/c/http-r0/invoke/main-r0/report/result.json)由PID225444完成作者Revision1→2→3→4、同Doc暖恢复Scene1→2及对应新帧，主Save1。

[独立保存审计](../tmp/r49-game-node-camera-20261030/a/save-audit-r0.json)通过：26成员、8作者、512B前缀；逻辑Written与正文ByteChanged均仅W3E／WPM，内部`(attributes)`变化单列。最终作者／地形／P1、特殊尾、原包保护和全成员正文按独立预期核验，checksum独立重算不在本报告结论内。侧车[实际构建源码](../tmp/r49-game-node-camera-20261030/root/save-audit-build-r0/summary.json)及[审计命令](../tmp/r49-game-node-camera-20261030/root/save-audit-build-r0/audit-command.json)另记，不以工具编译代替审计。

[同EXE冷开](../tmp/r49-game-node-camera-20261030/c/http-r0/invoke/reopen-r0/report/result.json)为新PID236672，核保存副本与新帧，Save0、newPIDColdCount1。根已查看[主恢复图](../bin/0.17.27/acceptance/r49-main-r0/recovered.png)及[冷开图](../bin/0.17.27/acceptance/r49-reopen-r0/cold.png)。[主停止](../tmp/r49-game-node-camera-20261030/c/http-r0/stop/main-r0/summary.json)及[冷停止](../tmp/r49-game-node-camera-20261030/c/http-r0/stop/reopen-r0/summary.json)均在核PID／镜像／创建时间和服务session后controlled_stop，identityMatched／serviceSessionVerified为true；这不是正常GUI Close验收。

旧HTTP有效模型的相机位为0，只证明公开相机、作者／恢复／保存冷开接线；LockZ精确类别与有限GEOS像素由上述CPU／GPU另证，HTTP截图不冒轴锁确值或原机逐像素配对。

## 环境、清理与未验边界

工具显式继承本轮tmp telemetry／off、tmp/tool-cache、TMP／TEMP和0.17.27新verification槽，实际go-env按各回执所录范围使用，不外推产品构建每个子进程都逐项回读。根初始mode修正保环境r0／r1原件，[r2](../tmp/r49-game-node-camera-20261030/root/environment-r0/result-r2.json)回读实际off；C[静态入口r0](../tmp/r49-game-node-camera-20261030/c/static-entry-failure-r0.json)在Go／gofmt／gopls前因多工具路径解析退出，原件保留。各owner静态只覆盖其形成时源码；A最后删除不可达reset4错误分支发生在原静态之后，最终f339源码已由集中编译与执行覆盖，不将旧静态扩大成最终每字节独立覆盖。

[本轮清理](../tmp/r49-game-node-camera-20261030/root/cleanup-result-r0.json)确实尝试删除R49的10个test.exe、共282313977B及`bin/0.17.27/verification/r49-product-r0`构建work目录，在CreateProcess前被自动审批以`blocked by policy`拒绝。commandDispatched=false、文件／目录删除均0、cleanupComplete=false，无重试；本轮可删项继续保留。旧R46／R45／R37拒清目标未触碰，R47未尝试清理的历史保持；产品、侧车、PNG／receipt、SaveAs、HTTP与失败原件受保护。[tmp快照](../tmp/r49-game-node-camera-20261030/root/tmp-budget-r0.json)形成时11529560B／128MiB，不含共享cache，非实时容量。

未运行全仓／FW全套或无关旧矩阵；未证明原Game像素、全FP／NaN payload、混合坏triangle整裁、正常Close／device-loss、其它factory／完整环境或KKWE编辑。R48环境连接与19C140单叶继续保[既有R17台账](NATIVE-EVIDENCE-REQUEST-R17.md)，不列成本轮共同前置；完整原生视觉目标仍未完成。
