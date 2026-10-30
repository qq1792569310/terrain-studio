# R70：Game DNC动画RGB逐f32量化

目标0.17.44，基线`3c79a57d1ad77fe1eb884559488ad294528a6c71`。根已按[整批批复](../tmp/r70-native-dnc-color-20261030/root/batch-approval-r0.json)批准下列14路径完整实施，计划与完整实现一并保存。阶段及实际产品来源只见[唯一施工表](CONSTRUCTION-PLAN.md#当前状态)，不从授权推导功能通过，R69封存原件不回改。

## 1. 完整叶与明确来源

[A纯核计划](../tmp/r70-native-dnc-color-20261030/a/plan-r0.md)、[B消费计划](../tmp/r70-native-dnc-color-20261030/b/plan-r0.md)及[C资源计划](../tmp/r70-native-dnc-color-20261030/c/plan-r0.md)承接新370／Game 77EFE0完整六通道。对原比较后的v，Game动画byte为`low8(bits(F(F(v×255)+512)) >> 14)`，先`0>v`下界、再`v>1`上界；不另NaN替身或finite门，也不冻结未实测NaN payload。合法单键原字3e82827e的新byte65，旧64。

旧work18限定KKWE x87，不能把它当同一Game函数勘误而全局替换。原`mdx.SampleLightColor`与旧动画核语义／签名保持；新增internal包入口同签名：

```go
func SampleLightColorGame(track *Track, pose PreviewPose, globals []uint32, fallback [3]float32, intensity float32) [3]float32
```

两入口共用原选键／插值、静态RGB、动画BGR→RGB、强度系数及输出循环，只选不同动画byte核。静态截断／低byte、强度下界、原方向／矩阵／灯序／数量／资格、FixedDNCPose时基不顺改；不借本叶宣称Game整个vec3插值或动态昼夜已闭。

C保`sampleDNC(model,hour,scaled,day)`为Legacy薄入口，调用私有`sampleDNCSource(model,hour,scaled,day,gameColor bool)`且传false。正式prepareEnvironment的Terrain／Unit两槽明确传true；共享完整循环内只选一次旧／Game采样fn。EditorProfile仅水限显示，不能拿它、文件名或Node域推颜色域。bool不保存为状态／策略轴；无新HTTP／Environment DTO／clock／writer、node v8、ABI或缓存版本。实际Env值自然进入672B冻结页及既有完整frame摘要。

## 2. 整批14路径

A2＋B4＋C8由同一整批批复授权，A／C sol max、B terra max，不派生。

| 编号 | 精确路径 | 范围 |
|---|---|---|
| A01 | `internal/war3/mdx/light_color.go` | 同签名Game入口／私有动画byte核，保旧域与共同规则 |
| A02 | `internal/war3/mdx/light_color_r70_test.go`（新） | 一主四子／事前字面 |
| B01 | `internal/render/dnc_color_r70_test.go`（新） | 真实采样到双域页／packet／旧flight |
| B02 | `internal/render/dnc_color_r70_gpu_test.go`（新） | 唯一同draw三点GPU |
| B03 | `scripts/build.ps1` | 仅版本.44 |
| B04 | `build/windows/version.rc` | 仅版本.44 |
| C01 | `internal/sceneimport/resources.go` | 明确两槽Game接线，旧薄入口保Legacy |
| C02 | `internal/sceneimport/dnc_color_r70_test.go`（新） | 真实资源公开Prepare／恢复／冷建 |
| C03 | `internal/app/types.go` | 仅Version .44 |
| C04 | `docs/R70-NATIVE-DNC-COLOR-PLAN.md` | 本计划 |
| C05 | `docs/CONSTRUCTION-PLAN.md` | 唯一当前表 |
| C06 | `docs/INTERFACES.md` | 对应合同 |
| C07 | `docs/RENDER-BEHAVIOR.md` | 对应行为合同 |
| C08 | `README.md` | 计划入口 |

不改旧r1／r8资源种子或旧测试want，不改R69报告／计划、两R17、shader／SPV／布局、宿主及其它颜色域。

## 3. 资源、独立表与完整生命周期

B已事前一次独立写[唯一新表](../tmp/r70-native-dnc-color-20261030/b/gpu-expected-r0.json)，5163B／UTC ticks639289592677032103，policy=`r70-dnc-color-independent-r0`，三模式同用`TERRAIN_V3_R70_EXPECTED_PATH`。A交叉审、根首相关函数前绑定路径／bytes／UTC ticks；不从got回填或另造gold。

两真实MDL共Stand0..60000、无父零pivot方向灯、Intensity1／AmbientIntensity2、KLAC／KLBC各帧0单键。v为原字3e82827e：Terrain两BGR向量[0,v,v]／[0,0,v]，Unit为[0,v,0]／[v,v,0]；零量、两轨与两槽均可区分。独立分量位字Game强度1／2为3e828283／3f028283，旧3e808081／3f008081；受光白面预期Terrain新[195,65,0]、Unit新[0,195,130]，旧[192,64,0]／[0,192,128]。

C仅在新测试局部复用r8FullColdFiles／r8Archive：WorldEditData两L项指向表内两资源，真实MPQ→ReadOpenRules→editdoc.Open双policy→公开Prepare。局部Misc为ScaledAnimTime2／DayHours24，固定12时走原精确分支得Frame1000／global0；不改原种子或依赖未闭动态时基。实际reader记录两资源路径／来源／正文身份，Env逐word与独立值比较，不注入expected环境。

同Doc恢复沿真实manifest／同版Native根／PathingRules绑定前置、PrepareRecovery及SameResources；新Doc再Prepare冷建。C只核资源和Env的真实导入，原宿主整Env克隆／代／lease与运行显示暖态不改。B用同源`ParseMDLSource→BuildSceneLightRig→FixedDNCPose→SampleLightColorGame`实际返回值送Environment，不复制产品多灯导入或声称GPU已调用Prepare。两层共享源与独立预期，不共享got。旧flight保冻结正文／真实完成票据，新环境及资源身份沿现链。

正式产品复用R69 HTTP／审计最小版本和目录适配：作者初态／edit／undo／redo及新帧、同Doc暖恢复、Save1独立审计、同EXE新PID冷Save0；原地图与R68自动雾表保原来源，不新地图／聚合框架。Save不新增DNC／运行数据writer，原地图若无区别单键，HTTP不冒RGB65确值gold。

## 4. 固定CPU／fresh race与唯一GPU

每模式三包5主6直接子／11终态，每包编译一次。只沿现入口重跑直接集合，不新造聚合器。

| 包 | 固定主／直接子 | 小计 |
|---|---|---|
| mdx | TestR70GameDNCAnimatedColorNativeStores：native_rounding_boundary_words、six_channels_and_bgr_publication、native_comparisons_and_clamp、legacy_static_and_other_pack_rules | 1主4子／5终态 |
| render | 新TestR70DNCColorConsumers及旧TestRendererEnvironmentOwnershipAndFrameIdentity，两整主均无子 | 2主0子／2终态 |
| sceneimport | 新TestR70SceneImportDNCGameColor：public_prepare_two_domains_and_source_identity、same_doc_recovery_and_cold_environment；旧TestSceneImportFixedDNCKeepsTwoDomainsAndRealColorRules整主无子 | 2主2子／4终态 |

A纯源序列同步Stand0..60000；不拉旧Node／GEOS／PRE2大组、R8整主、R9位置矩阵或新app测试。B消费真实两域页、绑定／packet、环境代及旧票据；camera无TransferSource，不为验证修改usage或伪称全页GPU回读。

独立GPU仅`TestR70DNCColorGPU`，512²／1scene／1图像copy／3点。按B计划真实平地raw8192与白纹理，Unit受光GEOS和独立Unshaded白控；(130,143)Terrain新[195,65,0,255]、(256,240)Unit新[0,195,130,255]，分别拒旧；(128,240)Unshaded保持白，容差[1,1,1,0]。[根独立颜色／几何](../tmp/r70-native-dnc-color-20261030/root/geometry-and-color-r0.json)已吻合，仍不是GPU执行。两差异点加一控制点，不称三点全差异或原机金图；模型页既有合法buffer观察与地表真实像素／绑定分层，不冒地表camera GPU字节回读。

GPU用`TERRAIN_V3_GPU_TEST=1`及`TERRAIN_V3_R70_GPU_OUTPUT_DIRECTORY`，产物为`bin/0.17.44/verification/r70-gpu-r0/dnc-color.png`／`dnc-color-receipt.json`。独立算式／几何在首相关函数前审表冻结，真实draw／copy／完成／Present由实际同token回执承证，当前不冒已运行。

## 5. 实施及保留边界

[环境原件](../tmp/r70-native-dnc-color-20261030/root/environment-r0/result.json)已录Go1.26／本轮telemetry off／.44 verification新work。按批复A两Go同批一次gofmt；B两新Go同批一次、版本PS一次解析；C仅resources／新test两Go同批一次，types字面／文档不format。需要工具的owner显式继承environment.json，不另GoEnv／build／gopls／函数／产品；全14路径落齐、根源审／保存实现检查点后集中验收。

tmp128MiB共享cache除外；二进制资源／PNG／Save放.44新槽，test.exe／buildwork放verification新槽。R51旧拒清不重试／绕过，删除0。shader／14SPV未变不重编，旧雾GPU不重复。原libm／FP／NaN payload、完整动态DNC／天气／附件及原机配对视觉未验，后继不混此叶；完整目标继续，KKWE未启动。

## 6. 实际结果与封存入口

14路径实际实现及测试／产品源为`64d9eb715604ccf633b5f4e2f37d27b534f45585`，执行前后clean保持。[限定报告](ACCEPTANCE-0.17.44.md)与[根事实](../tmp/r70-native-dnc-color-20261030/root/acceptance-facts-r0.json)记录CPU／fresh race各11终态首过、GPU函数与runner三点首过，以及真实作者／暖恢复／保存审计／同EXE新PID冷开；产品／测试／runner均0修复。

[原GPU汇总](../tmp/r70-native-dnc-color-20261030/root/gpu-r0/summary.json)和真实dnc-color回执保持，本轮没有后处理修复或GPU重跑。公开Prepare和直接Game采样GPU按既定层级承证，HTTP原图不作区别单键颜色oracle。本次收口后按形成时封存，后置维护不替换实际来源；完整动态昼夜／天气及原机视觉另保未验边界。
