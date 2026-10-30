# 0.17.41 限定验收：R67 TABLE／VERTEX雾消费与显示控制

日期：2026-10-30。限定验收通过，清理未闭；权威事实见[根验收原件](../tmp/r67-native-fog-evaluation-20261030/root/acceptance-facts-r0.json)，合同见[R67计划](R67-NATIVE-FOG-EVALUATION-PLAN.md)，阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 改动与实际来源

八个片元家族统一消费TABLE／VERTEX雾，14份实际SPV同步；Vertex按顶点abs(cameraZ)，Table依投影取片元W或deviceZ。原Gx事实、微软语义与项目smooth／投影政策分层，不把Vulkan结果冒原D3D9驱动测量。

`terrain.view`增加可选完整Fog，子项按Go零值，和ShowBlight共用原队列／EnvRevision CAS；按枚举及六个f32位型判no-op，renderer接纳成功后才更新prepared。同Doc暖恢复保显示覆盖，Save不写作者Fog，新PID仍按原source冷建；没有接入Game地图自动雾。

基线`eb4f12a1f6897c8958daa847a12c7274adcf6ab9`；CPU／race／GPU测试及正式产品实际来源均为`5027410d11b27d339b82dcd3983b363a9ac50e46`，HTTP运行该产品。首次函数后产品／测试修复均0；临时HTTP与审计工具按各自实源和回执另记，后置维护不替代构建来源。

[正式构建](../tmp/r67-native-fog-evaluation-20261030/root/product-build-r0/build-result.json)ready；[EXE](../bin/0.17.41/5027410d11b27d339b82dcd3983b363a9ac50e46/r67-product-r0/terrain-studio-kaiju-v3-0.17.41.exe)为21286912B／UTC ticks639289426607276054，CLI／PE .41／AMD64。根[14次shader编译及14次验证](../tmp/r67-native-fog-evaluation-20261030/root/shaders-r0/result.json)在实施工作树执行，实际SPV随后导入并保存于该实现。

## 固定验证

CPU／fresh race固定四包8主5直接子／13终态，未扩无关矩阵。

| 门 | 实际结果 |
|---|---|
| [CPU](../tmp/r67-native-fog-evaluation-20261030/root/runs/r67-cpu-r0/summary.json) | 首次13／13通过，执行5.055371秒。 |
| [fresh race](../tmp/r67-native-fog-evaluation-20261030/root/runs/r67-race-r0/summary.json) | 首次13／13通过，无DATA RACE，执行8.3371046秒。 |
| [唯一GPU](../tmp/r67-native-fog-evaluation-20261030/root/runs/r67-gpu-r0/summary.json) | 首次1主／1scene／3copy／20检查通过，执行3.2665754秒；NativePixelGold=false。 |

执行时间与编译分记，不相加为原机收益。GPU三帧分别为Vertex、TableW、TableZ，覆盖真实受雾家族、Unfogged负控及旧flight；20项不全是差异点。地表uniform提交／生命周期证据与实际像素分开，未给无TransferSource的buffer增加非法回读。

根已查看[Vertex](../bin/0.17.41/verification/r67-gpu-r0/fog-vertex.png)、[TableW](../bin/0.17.41/verification/r67-gpu-r0/fog-table-w.png)、[TableZ](../bin/0.17.41/verification/r67-gpu-r0/fog-table-z.png)三图；同token完成／呈现见[receipt](../bin/0.17.41/verification/r67-gpu-r0/fog-evaluation-receipt.json)，不是原机配对金图。

## 公开控制、保存与冷开

[主HTTP](../tmp/r67-native-fog-evaluation-20261030/c/http-r0/invoke/main-r0/report/result.json)通过，PID216008／17事件／3次作者动作，Revision1→2→3→4。初始None／Vertex；Fog-only非零Table推进Env至2，同值Noop不增代，无效Fog＋ShowBlight整体拒绝；有效组合为Exp2／Table、RGB(0.25,0.5,0.75)、Density0.003，Env至3。edit／undo／redo的新帧、同Doc暖Scene1→2及Save1保留该覆盖。

[独立保存审计r1](../tmp/r67-native-fog-evaluation-20261030/a/save-audit-r1.json)通过：26成员／8个普通对象／512B前缀，逻辑Written及普通成员正文ByteChanged仅W3E／WPM，`(attributes)`元数据另列，未独立重算其checksum；保存内容、作者及原源保持匹配。

审计r0被旧R66目录门拒绝，尚未到实际审计；[原失败](../tmp/r67-native-fog-evaluation-20261030/root/save-audit-command-r0.json)保留。根仅适配[flow.go三处路径与帮助文案](../tmp/r67-native-fog-evaluation-20261030/root/save-audit-adaptation-r1.diff)，[重编r1](../tmp/r67-native-fog-evaluation-20261030/root/save-audit-build-r1/result.json)后完成审计；没有产品／测试修复，也未重跑已过门。

[冷开HTTP](../tmp/r67-native-fog-evaluation-20261030/c/http-r0/invoke/reopen-r0/report/result.json)通过，同EXE新PID197968／6事件／Save0，回到None／Vertex及Env1，运行显示覆盖未持久化。根已看[暖恢复](../bin/0.17.41/acceptance/r67-main-r0/recovered.png)与[冷开](../bin/0.17.41/acceptance/r67-reopen-r0/cold.png)，不作同Fog／同相位像素等价。旧冻结地图只承公开接线，不充当TABLE／VERTEX数值oracle。

[主停止](../tmp/r67-native-fog-evaluation-20261030/c/http-r0/stop/main-r0/summary.json)与[冷停止](../tmp/r67-native-fog-evaluation-20261030/c/http-r0/stop/reopen-r0/summary.json)均controlled_stop、identityMatched／serviceSessionVerified=true，不冒GUI正常Close或device-loss验收。

## 证据与未完成范围

[tmp快照](../tmp/r67-native-fog-evaluation-20261030/root/tmp-budget-r0.json)为11035579B／10.524MiB／451件，低于128MiB，共享cache除外且非实时；本轮清理未尝试、删除0。R51同类清理在CreateProcess前被自动审批blocked by policy，本轮不重试，无新增拒绝。

368／369已闭合原自动雾source与CFog两叶，见[增量入账](R17-EXISTING-EVIDENCE-INTAKE.md#2026-10-30-368至369自动雾来源与cfog闭合)；该新证不回填R67显示输入为自动source产品实现。基础四文件同键冲突merge分支独立另留，不作普通合法资源共同前置。原libm／FP／NaN payload、完整DNC／附件、原机配对视觉及KKWE仍未验；完整目标active、尚未完成。
