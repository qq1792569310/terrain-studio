# 0.17.21 限定验收：R42 Game RIBB Visibility

日期：2026-10-29。R42 限定功能门已通过；完整目标仍 active，KKWE 未启动。当前状态只见[施工表](CONSTRUCTION-PLAN.md#当前状态)，行为合同见[冻结计划](R42-GAME-RIBB-VISIBILITY-PLAN.md)。

## 实现、来源与证据范围

本轮为两条真实 RIBB 发布路径接入独立 Game KRVS 策略：Hermite 中点 Game +0.5／Legacy −0.125，空窗 F0 默认1／旧0，保持单键 F1 no-write、lookup 先更新 hint 的原调用者边界。其它五个 RIBB 属性不自动改域；CompileRibbonGame 仍只负责源准入。正式 producer 为实际含 RIBB 的 Game view 在 PV1 外包一次 RV1，同 raw 物理定义、RuntimeSourceKey、SharedKey 与 pureFX canonical 仍共享；Node、PRE2 Visibility 与 Ribbon Visibility 独立接纳。

合法 RIBB 恒 full；六 cache 初值、Clone reset 与原六槽 LE64 ring hash 保持。每次真实 pose 的报价接原 work 账与前置预算。冷 010 仅省已证明 pristine、未发布的 Ribbon render 项，并沿两处真实冻结点调用 PRE2 SnapshotForRender；仅实际省项时区分正文 digest，零省项保持原摘要。默认完整 Snapshot、已发布旧尾、live／retired／半失败项和完整预算仍保留。010→111 保同 ID、构造 RNG 与首次 F0，未在构造时提前绑定域。宿主继续用 R41 已接纳的 status.View，全部 Doc／Native／Order／采样／相机与目录身份门保持。

所有最终 CPU、race、GPU、产品、侧车和 HTTP 的实际来源均为 clean **16403cc80a6854814900b893da910de7b4ec7591**，后置维护 HEAD 不替换它。实际[产品构建原件](../tmp/r42-game-ribb-visibility-20261029/root/product-build-r42-product-r0/build-result.json)及[HTTP 审定](../tmp/r42-game-ribb-visibility-20261029/root/http-review-r0.json)对应 EXE 21160960B／ticks639288536440665251；[侧车构建](../tmp/r42-game-ribb-visibility-20261029/root/input-tool-build-r0/summary.json)对应 6538240B／ticks639288535365196774。版本均为 0.17.21。Go1.26.0 windows/amd64、显式 x64 GCC、Python3.12.10 及实际 task telemetry/off 见[环境原件](../tmp/r42-game-ribb-visibility-20261029/root/tool-environment-r0/summary.json)。

## 失败保留与集中结果

三次新增 app 测试夹具修复均未改产品、原独立期望、HTTP raw 或原身份门：

- [types-r0](../tmp/r42-game-ribb-visibility-20261029/root/types-failure-collection-r0.json)在新增冷态 ID 映射把 PRE2ModelKey 当作 RibbonModelKey；三包编译通过、app 失败，测试函数 0。[R1](../tmp/r42-game-ribb-visibility-20261029/c/repair-facts-r1.json)改为 effectModel 既有完整 PRE2ModelKey 比较。
- [CPU-r0](../tmp/r42-game-ribb-visibility-20261029/root/cpu-failure-collection-r0.json)为 34主86子通过，首次派生 maintenance 缺 TerrainRuntime。母本 CLIF 只有纹理列；[R2](../tmp/r42-game-ribb-visibility-20261029/c/repair-facts-r2.json)只在新夹具 derived 分支补既有七列 CLIF 合法输入，经公开 MPQ／Document 回读，并硬核完整 Topology／Ramp／Native／Terrain／Materials 前提。
- [CPU-r1](../tmp/r42-game-ribb-visibility-20261029/root/cpu-failure-collection-r1.json)仍为 34主86子通过，已越过首次 010 构造、两窄表与默认完整表，在第二次 maintenance 拒绝旧 Native 前驱。[R3](../tmp/r42-game-ribb-visibility-20261029/c/repair-facts-r3.json)仅把新 helper 改为既有 R21 完整 CPU 接纳顺序：旧根桥接／候选先行，保 FX 维护与 clock.apply，再发布 Plan.NativeAfter、Surface／Blight／镜像，末回读同 Doc 根与 Order；保原全部断言和 35／87 分母。

| 集中门 | 实际结果及原件 |
|---|---|
| 最终 CPU-r2 | [审定](../tmp/r42-game-ribb-visibility-20261029/root/cpu-review-r2.json)／[命令与 JSON](../tmp/r42-game-ribb-visibility-20261029/root/cpu-r2/summary.json)：四包编译退出0，35主87直接子、四包7组全部通过，0fail／0skip，执行 9.7865084s；编译另计。 |
| fresh race-r0 | [审定](../tmp/r42-game-ribb-visibility-20261029/root/race-review-r0.json)／[原件](../tmp/r42-game-ribb-visibility-20261029/root/race-r0/summary.json)：fresh 编译四包，同一35／87、7组通过，0fail／0skip／0 DATA RACE，执行 32.8420526s；编译另计。 |
| 唯一 GPU-r0 | [审定](../tmp/r42-game-ribb-visibility-20261029/root/gpu-review-r0.json)／[原件](../tmp/r42-game-ribb-visibility-20261029/root/gpu-r0/summary.json)：1主0子、512²单 scene／单 copy，三个9×9 patch共243点、容差0，执行 2.8027763s。 |

GPU 用两物理 raw／三逻辑 view、三次真实 pose 独立验证有限面积：Game Hermite、Legacy Hermite与默认邻居的亮／暗 patch 符合期望。实际 q24 三条完整 kind3 row、q20=0，排序 N／HG／HL，两个 RIBB run 加四个 ground run 共6，model storage 0B。Prefix 是按真实输入模型目录重组的排后完整行，未额外旁录原始排序前 buffer；Sorted 三行六 word 严格比较。根已看[GPU PNG](../bin/0.17.21/verification/r42-gpu-r0/ribb-visibility.png)，该图与243控点均不是原 Game 配对像素金样。

## 公开作者、保存与同 EXE 新 PID 冷开

[HTTP 审定](../tmp/r42-game-ribb-visibility-20261029/root/http-review-r0.json)连接唯一成功的[main-r1](../tmp/r42-game-ribb-visibility-20261029/root/http-main-r1/result.json)和[reopen-r0](../tmp/r42-game-ribb-visibility-20261029/root/http-reopen-r0/result.json)。主流程 PID223700 完成四态289×7B、作者 Undo／Redo、后继 M／Scope／P1、同 Doc 暖恢复及完成新帧，Save1；同一 EXE 新 PID227876 冷开保存副本，核最终 redone／P1及控制后新帧，Save0，未重演主流程作者历史。

事前独立输入保持26成员、8作者；plain2092B整保，仅 mixed／Ready 分别增合法48B KRVS至2360／2464B，原171B PRE2、KP2V、其它五属性、MTLS／TXAN等保持。[独立输入审计](../tmp/r42-game-ribb-visibility-20261029/a/input-audit-before-r0.json)与[保存审计](../tmp/r42-game-ribb-visibility-20261029/a/save-audit-r0.json)通过：26=24正文+2内部，18原正文+6新增正文，512B前缀与8作者保全；正文 ByteChanged 仅 war3map.w3e／war3map.wpm，内部 (attributes) 字节变化单列。跨 Doc 原32字段投影中 R005 无差，R006／R008各仅 Asset／ModelSourceKey 差异，每个 Doc 的 profile 和 playback 分别匹配，未从 got 扩例外。

根已查看[主流程 PNG](../bin/0.17.21/acceptance/r42-http-main-r1/recovered.png)与[冷开 PNG](../bin/0.17.21/acceptance/r42-http-reopen-r0/cold.png)，均1280×780、非空，捕获与完成 flight 身份匹配。HTTP 只证明实际资源／作者／新帧／暖恢复／保存冷开链；没有逐对象 KRVS 读面，静止条带的 IndexCount 不充当该对象有限面积像素证明，三 pose 由独立 CPU／GPU 承证。公开 Scalar Layer0 不冒实际 GEOS Layer2 数值，PNG 不冒原 Game gold。

首次 main-r0 是[根 wrapper 的前置来源守卫失败](../tmp/r42-game-ribb-visibility-20261029/root/http-wrapper-correction-r4.json)：r3 错把 R26 父入口从 r1 换成 r0，尚未 driver.initialize，作者操作 0。root/run-http-r4.ps1只修回真实父路径，随后 main-r1／cold 成功，产品未因运行失败修改。三个 Stop 原件中只有[主流程 StrictStop](../tmp/r42-game-ribb-visibility-20261029/c/http-r0/stop/main-r1/summary.json)和[冷开 StrictStop](../tmp/r42-game-ribb-visibility-20261029/c/http-r0/stop/reopen-r0/summary.json)属于成功链，均核 PID／创建／session及服务身份后受控结束；不冒正常 GUI Close。

## 清理、保护与未证边界

[根精确清理](../tmp/r42-game-ribb-visibility-20261029/root/cleanup-r0.json)只删除20个本轮 .test.exe，共543399785B，随后非递归删除8个空 go-work 目录。旧 r0 清理预案只有总字节聚合为 null，未执行；r1 修正汇总后一次执行，不记产品失败。旧 R37 拒清理26件删除0，未重试；旧218保护 metadata 无差异。

[保护计划](../tmp/r42-game-ribb-visibility-20261029/root/protection-plan-r0.json)列319条唯一清单=旧218+新101；停写后的实际 metadata 核对结果见[新保护索引](../tmp/r42-game-ribb-visibility-20261029/root/protected-carry-forward-r0.json)，本报告不预填该核对PASS。Construction／README两份热入口不列冻结。

未运行未选 CPU 子、整仓／FW全套、旧大GPU／FPS矩阵、正常 GUI Close／device-loss、原 Game 逐像素配对或新原机取证。KRVS source+14C仍按既有来源层级；原机 FP／FTZ／DAZ／异常／NaN payload、其它五个 RIBB及七个 PRE2属性、未知 cap 特殊 UV颜色与完整原生1:1未冒已闭。M18尚未补交，不重问、不作共同前置。下一步仅下一 native 候选源审与完整合同对齐，不授新产品／测试／工具施工，不预填下一轮版本；完整 Goal active，KKWE未启动。
