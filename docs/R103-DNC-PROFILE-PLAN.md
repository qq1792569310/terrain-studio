# R103 DNC两键PROFILE选择纠错计划

2026-11-04，基线`661ae7bb580658564c9e881358893741e6d3d3a7`。根已审定本计划／当前合同并授C整批两Go实施，尚待集中验收；本计划独立保存，后续完整实现另存待验检查点。阶段仅见[施工表](CONSTRUCTION-PLAN.md#当前状态)，当前正式仍actual433a26e／PID328184，不因文档重建。

## 已证问题与最窄实现

依据已交[work37 docs371§4](../../../war3dll/work37_native_vs_kaiju_render/docs/371-雾INI重复键读侧胜出判定.md)及[work45 06 T2.1](../../../war3dll/work45_v3_consistency_audit/06-复检C-环境域-2026-11-04.md)：基础四文件依序进同PROFILE、首值胜出，MiscGame→campaign→map逐键覆盖。本轮A又直接核定[DNC构造两键各push0](../../../war3dll/work37_native_vs_kaiju_render/evidence/r69/a-dnc-callbacks-and-light-record.txt):503–516及[02A4B0原体](../../../war3dll/work9_war3exe/game_dll/Z01_decomp.txt):28551–28578／22801–22819的slot13、CMiscCustom逐section/key分流与index透传，故两键取首token不靠雾getter外推。只修`[Misc]ScaledAnimTime/DayHours`，不推广其它INI键。

现`resources.go:463–494`后载merge且无campaign；`:76–126`公共解析先因重复冲突拒绝，故只在dncConfig另扫无法修复。公开Prepare在`import.go:438–468`先经brushRules／misc，再到DNC；`ReadOpenRules`也会先读同源，必须在原单pass闭合准入。

产品仅`internal/sceneimport/resources.go`：公共parseINIWithFog只对section／key不分大小写匹配的这两键取引号感知首逗号token、首见保留（含显式空），重复section不重置；其它Misc键／其它section冲突和原TerrainZFog链保持。不建通用parser选项或新链目录。

dncConfig沿现profile→read／record逐源读取，只投影两标量：基础四源缺键才补，后三层仅覆盖确实存在的键；不merge全profile、不另扫原文。复用现来源记录／客户端读取，不新增常驻cache或I/O体系；只有真实缺失可跳过，坏读／坏winner／非有限和DayHours≤0沿原失败门，不回落低层或后token。

## 独立输入与完整路径

根[事前五组字面合同](../tmp/r103-dnc-profile-20261104/independent-input-freeze-r0.json)保原件；测试内字面补齐七候选，无另造expected文件，不从got生成预期。下表“—”只表示缺键：

| 文件顺序／层 | ScaledAnimTime | DayHours |
|---|---:|---:|
| Units\MiscData.txt | 8 | 32 |
| UI\MiscData.txt | 16 | 48 |
| UI\MiscUI.txt | 24 | 64 |
| UI\SoundInfo\MiscData.txt | 32 | 96 |
| Units\MiscGame.txt | 12 | — |
| war3campaignMisc.txt | — | 16 |
| war3mapMisc.txt | 4 | — |

基础独立预期8／32，三层后4／16；同文件`6,9`再声明12及DayHours24再48仍6／24；坏首token不被后值修补，非目标OtherKey冲突仍拒。引号／重复section／大小写及缺键回落并入同父，不铺非法值矩阵。

新`internal/sceneimport/dnc_profile_r103_test.go`仅两完整父：`TestR103DNCProfileLayeringAndDuplicatePolicy`承上述读侧；`TestR103DNCProfilePrepareRecoveryAndColdReopen`复用r8FullColdFiles／r8Archive／r70SceneOpen与R73绑定恢复方式，实际ReadOpenRules→Document→Prepare→双DNC定义／快照→PrepareRecovery→新Doc冷建，不仅helper。用合法Stand 0..10000的字面DNC源：hour12、8／32对应FrameMS3000，另一独立map只覆4而Day32对应1500；核配置／来源、同源暖定义与快照复用、新Doc身份及旧快照稳定，原成员不变。此处不改产品序列选择或Clock算法。

## 写集、集中验证与保护

全批拟六件：上述产品与新测试两Go，加本计划、施工表顶部、INTERFACES和RENDER-BEHAVIOR当前窄合同四文档；无app／mdx／render产品或公共API改动，旧计划／验收冻结。实现与验收另存检查点，不把本计划算已通过。

根集中CPU仅`./internal/sceneimport`四完整父：新两父＋`TestR73SceneImportDNCTime`＋`TestR72SceneImportNativeInputs`；后两沿已冻R73／R72输入和环境，核原DNC冷暖与共享Fog解析，R70／R68不另重跑。无race／整仓／大GPU／性能／编辑Save冷开矩阵；不新增GPU夹具，CPU承实际配置／snapshot差值，根正式新EXE原图正常Open、开灯／fogoff一个completed新PNG／Save0仅承常规呈现，不冒冲突源分支或原机配对像素。

当前禁止Go／gofmt／测试／build／产品／HTTP；实现授权后仅受改两Go一次全22/off格式及actualgoenv，实际工具／r76 telemetry沿既有种子，由根指定新versioned GoWork并集中运行／清理。根round`tmp/r103-dnc-profile-20261104`≤128MiB，owner scratch≤16MiB；.52／FW7bcb／libs14ec固定，config任何访问、hash、派生、自行清理、原PE／脚本取证均禁，原??nul／旧WT／六处拒绝残留和原图保持。
