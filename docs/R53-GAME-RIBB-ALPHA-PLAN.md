# R53：Game RIBB Alpha转换低字节计划

目标版本0.17.29，基线为根交付的`8af11bf07a752a4342b82937cde60da768034360`、clean。本计划冻结限定转换、白名单与短集；授权和阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。计划与完整实现同一检查点保存，集中验收另记；R51失败原件及[0.17.28记录](ACCEPTANCE-0.17.28.md)保持。

## 1. 直接差异与证据

现Game KRAL实际write经两次f32得到q后，`ribbonGameAlphaByte`主动以q负／非有限／超uint32域返回Unsupported。这是R43资料不足时的窄能力边界；[A候选与精确接口](../tmp/r53-game-ribb-alpha-20261030/a/candidate-r0.md)按已交304／305及setter／caller原体闭合实际低字节：有限signed64域向零截断后取low8，异常哨兵的AL为0，caller继续写runtime+299，不返回该Unsupported。

证据层级保留：304为用户已交的门／常数／common指令摘录报告，原体98条；本地ftoui3入口JSON仍仅首30条，不冒重新核得完整原体或完整CRT／FP环境。KRAL caller `77F7A0→77A940→19C0F0`先核实际write再转换。R51现场已呈现后在live发布失败，但没有失败实例／FrameMS／q；同一冻结轨道可达旧错误门，不把875离线见证冒成现场捕获，不靠改输入、加等待或提前暂停绕过。

## 2. 唯一转换及身份合同

只替换现私有值函数及其KRAL write调用：

```go
func ribbonGameAlphaByte(v float32) uint32
// q = f32(f32(v * 255) + 0.5)
// finite 且 -2^63 <= q < 2^63：uint32(int64(q)) & 255；否则0。
```

先按原转换门分类，再做Go转换，不借平台域外float→int结果。保两次原f32、write／no-write、F／hint、ratio／插值值叶、ARGB低24位与真实ring发布顺序；静态alpha、Legacy、KRCO／KRVS／KRTX、NodePose、RNG／时钟／生存期不改。合法finite键派生qInf现在写0；原始source非有限仍由原parser／compiler拒绝。KRAL guard移除后`publishProperties(...)`不再返回值，`ribbon_pose.go`原位直接调用，不留永远nil的私有错误分支；其它依赖Unsupported、ReadTick与NodeLegacy非有限高度门保持。

复用现RIBBScalarGame，无新公开API、enum、字段、State、Info、clock、carrier或digest段。`GameRIBBScalarSourceKey`仅`game-ribb-scalars-source-v2`→v3，包装位置与配对不变；`ribb-scalars/1`的state／VisualKey／catalog／draw布局、物理定义／RuntimeSourceKey／SharedKey／canonical缓存／prototype均保持，旧逻辑策略不暖迁移。scene正式普通／岸浪已经调用该函数，节点suffix v5与Game节点策略不动。原Quote／visitor与工作上界覆盖常量分类，不增加wallet、分配或逐键工作。

## 3. 独立预期与旧语义适配

冻结R45的mixed与ReadyShore实际KRAL均为local Hermite、帧0／1000、两值1、切线0，Stand为[0,2000]。875时t=7/8，原Game值`3t³−4t²+1=−27/512`，两次f32后`q=−6629/512`，向零截断−12，low8=244。Legacy值1、alpha255；白RGB时分别`F4FFFFFF`／`FFFFFFFF`。这些二进制分数可精确表示，独立于got、原机像素和现场未记录的帧。

唯一[R53独立预期](../tmp/r53-game-ribb-alpha-20261030/a/expected-r0.json)由A在首次执行前冻结，A／B／C经`R53_ALPHA_EXPECTED`共同消费同一绝对路径，不另造第二套或复制旧几何正文。schemaVersion=1、policy=`r53-game-ribb-alpha-independent-r0`，含conversionCases、以下四项keyed r43Overrides及publicationWitness。旧R43 expected／raw／历史报告和HTTP地图全文不改；四旧ID在当前测试中按本轮独立预期执行，其它旧字段与拒绝仍保持：

| 原ID | R53预期 |
|---|---|
| `alpha_negative_q` | v=−1/256，q=−127/256，截断low8=0，成功。 |
| `alpha_infinite_q` | 合法finite MaxFloat32令q=+Inf，异常哨兵low8=0，成功。 |
| `plain_alpha_write_error`、`mixed_alpha_write_error` | 原源／SEQ[0,1001]／seek1000不改；真实write接纳、实际ReadTick继续、snapshot alpha0，作者状态保持；旧ID是历史标识，不再沿其旧错误预期。 |

原单键F1 lookup后no-write仍保旧ARGB；NodeLegacy的height_ieee拒绝、外部hook故障、错域／来源、预算Abort及原始source有限性负断言保持。C在同一既有lifecycle子里保candidate预算失败、重封、暖恢复、错域和新Doc冷建，不因本次成功语义删这些断言。`r43HostPrepared→r40HostOpen`已复用生产`authorOpenOptions`及真实Manifest发布，具备作者双policy，不新增恒许可政策或bootstrap。

## 4. 精确白名单

根审接口、源审、集中验收与串行Git；A／C为gpt-6.1-sol／max，B为gpt-6.1-terra／max，不派生。以下合计21跟踪路径（A7／B6／C8，含五维护文档），实施授权见唯一当前表。

| owner | 路径 | 改动 |
|---|---|---|
| A／产品 | `internal/war3/mdx/ribbon_scalar.go`、`ribbon_track.go`、`ribbon_pose.go` | 私有alpha单值、publishProperties void及原位直接调用；其它依赖／ReadTick／高度门保持。 |
| A／测试 | 新`internal/war3/mdx/ribb_alpha_r53_test.go`；旧`ribb_scalars_r43_test.go`、`ribb_texture_slot_r44_test.go`、`krtx_native8_r45_test.go` | 两新主四子；R43私有调用与四ID语义／说明适配；R44／45只机械去error接收，原值／cache断言及gold不改，不增执行组。 |
| B／产品及旧测试 | `internal/render/model_classic.go`、`ribb_scalars_r43_test.go`、`ribb_color_hint_r47_test.go` | RS source v3；旧当前字面机械同步、保历史负对照；两alpha错误源改成功alpha0，必要同源NodePose只读alias，height_ieee保持。 |
| B／新测试及构建 | 新`internal/render/ribb_alpha_r53_test.go`；`scripts/build.ps1`、`build/windows/version.rc` | 一新packet主；版本／EXE／PE 0.17.29。无renderer／shader或新GPU。 |
| C／产品 | `internal/app/types.go` | Version .28→.29；不改scene产品、缓存、host/API/clock。 |
| C／两旧测试 | `internal/app/ribb_scalars_r43_test.go`、`internal/sceneimport/ribb_scalars_r43_test.go` | 前者旧alpha helper及两调用按成功／byte0适配，必要改中文说明／私有命名；后者`r43SceneRibbonScalarSource`当前v2→v3。无新C主。 |
| C／维护 | 本计划、`CONSTRUCTION-PLAN.md`顶部、`INTERFACES.md`、`RENDER-BEHAVIOR.md`、`README.md` | 当前合同和入口；既封计划／报告、R17台账、D02／AGENTS不改。 |

## 5. 定向验证与实际流程

[B接口与packet设计](../tmp/r53-game-ribb-alpha-20261030/b/interface-r0.md)沿R16／R43／R47台架，以R45同KRAL轨的一份合法纯RIBB源及Game／Legacy两RS视图证明真实非空strip／snapshot／32B push。两资产为NodeGame、同源NodePose alias、同物理原型；500 F0→500 F1形成旧packet，875真实seek F0后新packet，ticks0／250／500，World按既有0／32／64。旧500时Game为60FFFFFF，875为F4FFFFFF，Legacy始终FFFFFFFF；旧flight不覆盖，不称现场实时进度。

固定相关短集为4包7组7主8直接子／15终态，CPU与fresh race逐包逐模式只编译一次，沿[B selection](../tmp/r53-game-ribb-alpha-20261030/b/selection-r0.json)与[集中入口](../tmp/r53-game-ribb-alpha-20261030/root/run-related-r0.ps1)，具名范围如下：

- A新`TestR53GameRIBBAlphaConversion/{signed_low8_and_exception_zero,r45_hermite_875_and_pref}`、`TestR53GameRIBBAlphaPublication/{negative_and_overflow_actual_publication,abort_clone_reframe_and_unchanged_quote}`；旧`TestR43GameRIBBScalarExecutionAndClosure/alpha_f32_quantization_and_actual_consumer_boundaries`。
- B新`TestR53GameRibbonAlphaPacket`（无直接子）；旧`TestR43GameRIBBScalarsConsumersAndIdentity/snapshot_domains_and_atomic_consumer_boundaries`。
- C现`TestR43HostGameRIBBScalarLifecycle/candidate_abort_warm_and_new_doc_cold`；scene现`TestR49SceneGameLockZViews/ordinary_and_shore_game_views`。

不新增GPU。旧R43／R47／R51 GPU只支撑各自实际输入与未改下游，不冒0.17.29或alpha244已验像素。根用新.29真实产品复用R51／R45输入及既有HTTP／独立审计工具，核公开live新帧、作者四态／暖恢复、Save1／独立审计与同EXE新PID冷开Save0；不新MPQ／框架，不回填R51失败，不以工具编译冒实际审计。

临时目录`tmp/r53-game-ribb-alpha-20261030/`上限128MiB，共享cache除外；buildwork／test.exe仅本版新`bin/0.17.29/verification/`槽。根[环境](../tmp/r53-game-ribb-alpha-20261030/root/environment-r0/environment.json)及[初始实际off](../tmp/r53-game-ribb-alpha-20261030/root/environment-r0/result.json)供后续必要gofmt／生产包build／受改测试一次gopls继承，实际go-env按所录范围使用，不外推逐子进程回读。owner不执行函数／产品／HTTP、Git或清理；旧拒清不触碰、重试／绕过，不读或stat配置、不算文件hash或取原PE／IDA／原软件新证。

本计划不证明原CRT进程异常副作用、完整FP状态、KRCO完整setter精度、原机配对像素或完整War3视觉；这些不作为本模块共同前置，KKWE仍排视觉一致之后。

## 6. 实际入口与报告

实际集中入口仍为[根runner](../tmp/r53-game-ribb-alpha-20261030/root/run-related-r0.ps1)，按第5节selection／共同expected执行；回执见[CPU-r1](../tmp/r53-game-ribb-alpha-20261030/root/cpu-r1/summary.json)、[race-r0](../tmp/r53-game-ribb-alpha-20261030/root/race-r0/summary.json)及[正式产品构建](../tmp/r53-game-ribb-alpha-20261030/root/product-build-r0/build-result.json)。HTTP按[冻结manifest](../tmp/r53-game-ribb-alpha-20261030/root/http-frozen-manifest-r0.json)记具体tmp实源，[保存审计命令](../tmp/r53-game-ribb-alpha-20261030/root/save-audit-build-r0/audit-command.json)与工具构建来源分开。首CPU失败、两测试纠错、实际限定结果及清理留存集中见[0.17.29报告](ACCEPTANCE-0.17.29.md)，阶段只见施工表，不回填R51失败或新增GPU结论。
