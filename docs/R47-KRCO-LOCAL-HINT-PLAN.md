# R47：KRCO local F0 hint限定修复计划

目标版本0.17.26。本计划与精确清单已由根审定，阶段、真实来源与验证结果只见[唯一当前状态表](CONSTRUCTION-PLAN.md#当前状态)。本计划仅修已证KRCO local F0选键；完整颜色数值／setter精度另域。计划与完整实现同一检查点保存，集中验收另存检查点。

## 1. 直接差异与证据边界

已交`77F810→77A9E0→789EB0`链证明：KRCO local F0先把该轨hint设为当前非空窗口First，再按源序定位；F1沿旧hint，global不借F0清hint。当前`ribbon_track.go`的KRCO直接调用不接收F的旧`ribbonPair`，在非单调源序中显式seek后可能仍沿旧有效hint选错颜色。A的[限定设计附记](../tmp/r47-game-ribb-color-20261030/a/candidate-r0.md)及B的[真实消费设计](../tmp/r47-game-ribb-color-20261030/b/candidate-r0.md)分别记录源链与现消费者，均不是功能验收。

docs/306已交的vec3 wire／tag与现KRCO通道、MDL静态兼容、原`ribbonSample`／packer保持。该页“C8闭合”标题不证明全部插值与setter实际精度。19C140反编译已收，其完整167B实际指令／RGB及旧alpha落点与常数的唯一精确需求追加在[既有R17台账](NATIVE-EVIDENCE-REQUEST-R17.md#2026-10-30-r47续记krco选择修复与19c140单叶精度边界)，不另建台账、不重复索306或已交反编译；这项缺证不是当前F0选择修复的前置。

## 2. 唯一行为改动

复用现`RIBBScalarGame`属性策略，不新增enum、字段、clock、carrier、digest或helper框架。在原KRCO调用前仅执行以下条件动作，然后原样调用`ribbonSample`与原packer：

| 条件 | 本轮动作 |
|---|---|
| ScalarGame、当前F0、KRCO非nil且compiledCount>0、local、有效选中SEQ、当前window非空 | 把现`trackCache[4]`设为该window.First；单键也先做该步。 |
| F1、global、空窗、无compiled、缺席、无有效SEQ或Legacy | 不新增重置；继续原调用、write／no-write、值与副作用。 |

不修改ratio、四mode值叶、通道次序、RGB／alpha pack、旧alpha副作用、异常转换或其它五属性。0.7舍入、alphaFF等19C140精度候选不纳本轮产品；不能借当前选择修复改成节点向量核或另加拒绝／fallback。

真实Publish沿controller已有pre-F与窗口；显式seek在既有SetPlayback清F后触发重置。F1自然历史、NativeClone六cache0、暖恢复保hint／ARGB、candidate失败保旧环、pose=false与renderer重送不重新采样，均沿现链；不为这一个slot创建另一套状态。颜色继续写现PackedARGB并经现32B draw push调制整个strip，RibbonVertex不增颜色字段。

## 3. 身份与报价

`GameRIBBScalarSourceKey`的逻辑marker仅从`game-ribb-scalars-source-v1`改为`game-ribb-scalars-source-v2`，格式仍为`SHA256(UTF8(marker)∥00∥01∥base32)`，仅现实际Game＋RIBB按原顺序包装一次，RT外层及其余来源强门保持。现state／VisualKey／catalog／draw的`ribb-scalars/1`及enum值1保持，不造新digest段。PRE2／Ribbon物理Key、RuntimeSourceKey、SharedKey、canonical缓存与原型不拆，Game／Legacy仍可共享同原始资源的物理正文；旧逻辑策略不得暖迁移成新策略。

现`QuoteScalarWork(Game)`在原式上加`128*Ec + 8*Kc`：Ec为实际绑定且compiledCount>0的local KRCO轨数，Kc为这些绑定逐一的compiledCount之和，不按共享轨指针去重。无KRCO、global或无compiled不增加；Legacy为原0。沿现checked乘加、每真实pose一次入现c.work，在begin前守原上限；无新wallet／bank。当前窗口为空可沿定义的可达上界报价，不把源级报价改成逐pose先采样。持久布局与原六hint数量不变。

## 4. 精确白名单与所有权

本表为已审实施范围。根裁接口、源审、集中验收与串行Git；A／B／C不派生或换模型。C产品限版本与必要source身份测试，不扩宿主／sceneimport产品链。

| owner | 路径 | 限定改动 |
|---|---|---|
| A／产品 | `internal/war3/mdx/ribbon_track.go`、`ribbon_scalar.go` | KRCO前F0重置与现QuoteScalarWork增量；原采样／packer不改。 |
| A／测试 | 新`internal/war3/mdx/ribb_color_hint_r47_test.go` | F0与非目标分支、候选／clone／暖态／重封、local绑定报价。 |
| B／产品 | `internal/render/model_classic.go` | GameRIBBScalarSourceKey的v1→v2字面；既有配对来源消费者自动沿同函数，不改state／catalog／draw marker。 |
| B／测试 | 新`internal/render/ribb_color_hint_r47_test.go`、`ribb_color_hint_r47_gpu_test.go`；`ribb_scalars_r43_test.go`一处当前策略字面 | 复用R43真实源／runtime／Publish／packet及现GPU capture；不改旧gold或复跑旧整套。 |
| B／构建 | `scripts/build.ps1`、`build/windows/version.rc` | 0.17.26版本／EXE／PE／路径一致。 |
| C／版本与身份测试 | `internal/app/types.go`、`internal/sceneimport/ribb_scalars_r43_test.go` | Version为0.17.26；当前source helper期望v2，历史v1负对照不改。无新app／HTTP框架。 |
| C／维护 | 本计划、`CONSTRUCTION-PLAN.md`顶部、`INTERFACES.md`、`RENDER-BEHAVIOR.md`、`README.md`、R17需求台账仅追加 | 当前限定合同、唯一状态和一个精确未闭叶。既封R43／R46计划与报告不追改。 |

## 5. 最小独立见证与集中验证

完整合法纯RIBB输入：SEQ `[0,200]`，KRCO为mode0／global−1，源序帧`[0,128,32,160]`，索引0 raw颜色`{1,0,0}`、索引2为`{0,1,0}`；静态alpha0.5形成初byte80，KRAL缺席。两次真实显式seek150→50均为F0：首次到left2为绿，第二次Game从First到left0，末PackedARGB为`800000FF`；旧／Legacy沿left2，末为`8000FF00`。端点0／1和alpha80在现已交两种setter精度解释下结果一致，不依赖未闭的0.7／alphaFF。

A新主为`TestR47KRCOGameLocalF0Hint`、`TestR47KRCOHintLifecycleAndBudget`，直接子限定实际seek、F1／global／窗口／Legacy、Abort／clone／warm／reframe及local报价；确切选择在根执行前冻结。B新CPU一主沿`R43TestCompileAsset`／`R43TestNewRuntime`／`R43TestPublish`／`R43TestInspectPacket`，同一物理源的Game／Legacy视图先150 F0，再150 F1形成非空strip，随后真seek50 F0，核真实emitter与32B push，并保旧候选／flight不变。scene旧身份只选`TestR43SceneGameRIBBScalarViews/formal_views_canonical_cache_and_physical_sharing`，其旧输入和原循环保持，不带R43跨包整套或R46节点矩阵。

唯一GPU沿原R43 capture和现r3 observer作薄适配，1scene／1copy、两条strip、每view一个内部控点；按现白纹理、黑背景及真实blend事前冻结蓝／绿像素，不将ARGB字直接当混合后的像素值。旧R43的486点observer／shader oracle不直接借用，不新建框架或从截图回填expected。

公开HTTP／作者／暖恢复／保存冷开沿现合法输入与工具，只作本轮资源策略／生命周期和新帧接线；精确KRCO结果由定向CPU／GPU承证。若所选旧输入不含目标轨，明确其范围，不为此额外生成MPQ或增加作者／成员。具体命令／选择由根冻结，产品与测试源码同源跑相关CPU／必要race、唯一GPU及公开流程；结果只记施工表与后续限定报告，不预填通过。

沿项目现隔离环境准备0.17.26全新verification槽；日志／scratch在`tmp/r47-game-ribb-color-20261030/`，本轮新增tmp暂定128MiB，共享cache不纳此轮。Go／gofmt显式继承TEST_TELEMETRY_DIR／off并核实际go-env，owner不运行测试函数或产品。R46／R45／R37拒清原件保留，不清理或重试绕过。

实际集中入口为[根运行器r0](../tmp/r47-game-ribb-color-20261030/root/run-related-r0.ps1)，使用[固定selection](../tmp/r47-game-ribb-color-20261030/b/selection-r0.json)及[GPU独立预期](../tmp/r47-game-ribb-color-20261030/b/gpu-expected-r0.json)。HTTP与侧车按[14文件冻结清单](../tmp/r47-game-ribb-color-20261030/root/http-frozen-manifest-r0.json)分别记tmp实源，主／冷命令保[main](../tmp/r47-game-ribb-color-20261030/c/http-r0/invoke/main-r0/command.json)与[reopen](../tmp/r47-game-ribb-color-20261030/c/http-r0/invoke/reopen-r0/command.json)，独立审计命令见[侧车回执](../tmp/r47-game-ribb-color-20261030/root/save-audit-build-r0/audit-command.json)。实际来源、限定结果、清理与未验边界见[0.17.26报告](ACCEPTANCE-0.17.26.md)，当前进度只见施工表。
