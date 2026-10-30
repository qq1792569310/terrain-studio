# R68：普通独立地图的自动TerrainZFog来源

目标0.17.42，基线`c6c9111aa6ec0c1ad40f79f43b4c2d98870ba96a`。[根整批批复](../tmp/r68-native-terrain-fog-source-20261030/root/batch-approval-r0.json)已批准下列13路径完整实施，自动默认按[裁定r1](../tmp/r68-native-terrain-fog-source-20261030/root/plan-draft-authorization-r1.json)；授权和阶段只见[唯一施工表](CONSTRUCTION-PLAN.md#当前状态)，不由实施授权冒功能通过。实际已验产品仍为[0.17.41](ACCEPTANCE-0.17.41.md)／5027410。

## 1. 已闭事实与项目政策

依据[368／369及四份转储](../tmp/native-render-next-20261030/root/received-368-369-r0/delivery-facts-r0.json)和[A自动雾合同](../tmp/native-render-next-20261030/d-environment-bridge/native-auto-fog-contract-r0.md)，冷Prepare将真实资源五键送入现有EnvironmentFog，复用R67已验消费者，不重建CFog对象栈、设备或环境框架。

逐键优先顺序为：`war3mapMisc.txt`→可由现reader读到的`war3campaignMisc.txt`→独立`Units/MiscGame.txt`→基础PROFILE。基础四文件按`Units/MiscData.txt`、`UI/MiscData.txt`、`UI/MiscUI.txt`、`UI/SoundInfo/MiscData.txt`顺序沿现mergeINI后载覆盖，**这是项目政策**；6F1897F0同键不同值的原生胜出仍未证，不新增冲突拒绝门，也不作普通合法资源共同前置。每键选胜出项，不能用整节存在遮住低层其它键；Color整键选定后才拆四分量。

Style解析int32并取有符号`%3`，余数0／1／2分别映射Linear／Exp／Exp2，源7得到Exp；负余数不正归一、不猜None，无法映射时明确导入坏值。Start／End／Density复用iniFloat的有限f32转换，消费者数值门仍归原renderer。Color必须四个int32，按A,R,G,B各取低byte，RGB各除255写现有三分量Color，原A只在源正文保留。高层有键但坏值不向下回退；缺文件只在明确缺失时跳过，坏读／坏INI仍报原错误。五键最终必须有真实来源，不借DefaultZFog、W3I或硬编码None补值。

自动初始采用**FogEvaluationTable**：对应Gfx EnablePixelFog初值1且支持TABLE／WFOG的原生RS35默认分支，V3已有该能力。它不证明所有旧设备／注册表覆盖都选Table；不读取注册表／配置，不加cap前检。R67公共零值Evaluation仍Vertex，terrain.view可显式选择两种；r1覆盖A候选中“自动初始固定Vertex”的旧建议，R67已封合同不改。

## 2. 最小接口与完整生命周期

私有入口为`func (i *importer) terrainFog() (render.EnvironmentFog, error)`，就近复用i.read／i.profile、parseINI／mergeINI／iniFloat及record／sourceList；不增公共来源DTO、Getter或第二身份流。独立读取七个具名候选，基础组先合并，再按层逐键选择并转换；不修改现misc／DNC的合并语义。所有实际成功读取的正文继续进入现资源来源身份，SameResources／恢复沿现门，不新增ABI／SourceKey版本。

prepareEnvironment在冷构造Environment Revision1时接入Fog，原固定日时／Terrain与Unit双灯、Shade／FogOfWar LUT、ShowBlight保持。W3I fog块／HasTerrainFog是WE与序列化数据，不作Game雾来源或enable；移除仅据该flag添加的旧“自动来源未接入”Unsupported，W3I解析和原字节保持。

帧／编辑／Undo／Redo／capture只消费已冻结Environment，不热读资源。terrain.view仍是可选完整显示替换；ModeNone表示关闭显示，不另解释为ResetTerrainFog。相同Doc重准备先核来源，再由原restoreTerrainView保整份当前Environment、位型及EnvRevision；Save仍只写作者集合，不写Misc或W3I雾。真正新PID冷开从原资源重新构造Table自动雾，不保存运行override。普通w3x为当前范围；已有reader可达campaign文件可参与，外层w3n挂载／JASS运行／Reset接口各独立，不预建战役宿主。

## 3. 整批逐路径白名单

以下C11＋B2共13路径已获根整批批准，owner只在各自路径实施。

| 编号 | owner／路径 | 必要改动 |
|---|---|---|
| C01 | `internal/sceneimport/fog_resources.go`（新） | 七候选、逐键选择和五值转换，返回现EnvironmentFog |
| C02 | `internal/sceneimport/resources.go` | prepareEnvironment接Fog、撤W3I flag旧Unsupported |
| C03 | `internal/sceneimport/fog_resources_r68_test.go`（新） | 一个新主／四直接子与真实公开Prepare |
| C04 | `internal/sceneimport/blight_brush_rules_test.go` | 仅r8FullColdFiles补合法五键 |
| C05 | `internal/sceneimport/special_integration_test.go` | 仅r9ColdFiles补合法五键 |
| C06 | `internal/app/types.go` | 仅Version .41→.42 |
| C07 | `docs/R68-NATIVE-TERRAIN-FOG-SOURCE-PLAN.md` | 本计划 |
| C08 | `docs/CONSTRUCTION-PLAN.md` | 唯一当前状态 |
| C09 | `docs/INTERFACES.md` | 私有source／生命周期合同 |
| C10 | `docs/RENDER-BEHAVIOR.md` | 自动输入与既有雾消费边界 |
| C11 | `README.md` | 计划入口 |
| B01 | `scripts/build.ps1` | 仅发布版本.42 |
| B02 | `build/windows/version.rc` | 仅PE资源版本.42 |

两种子只补一组真实合法五键（Style1、Density0可保持原图像无雾贡献），不改旧断言／几何；R1两个纯函数主不经Prepare，夹具无需修改。render／app行为、gamedata／W3I、时钟／State、writer、GUI与旧报告／gold均不在产品写集。

## 4. 固定最小验收

CPU及fresh race均为**sceneimport一包一组，5主4直接子／9终态**，每模式该包只编译一次。新`TestR68SceneImportTerrainFogSource`固定四子：

| 子名 | 直接承证 |
|---|---|
| `per_key_sources_and_base_merge_policy` | map单键覆盖、campaign／MiscGame／base逐键回退、Color不跨层；base冲突只核已裁项目政策 |
| `style_argb_and_invalid_winner` | Style0／1／2／7、四int32低byte含非255 A及不同RGB；获胜坏值不回退 |
| `missing_bad_read_and_source_identity` | 不强制七文件全存在、最终缺键与坏读分开、真实原资源身份变化沿现来源链 |
| `public_prepare_and_w3i_independence` | 实际MPQ／公开Prepare得到Table与Env1；只改W3I fog块／flag不改相同profile所得Fog，原作者字节保持 |

直接旧主仅`TestSceneImportFixedDNCKeepsTwoDomainsAndRealColorRules`、`TestSceneImportFogLUTHasNativeEndpointsAndQuantization`、`TestR8SceneImportBlightRulesRealSourcesAndIdentity`、`TestR9SceneImportSpecialColdEntryIsComplete`。R9只执行主body至公开Prepare，子名筛选明确排除`真实41点独立位置表`；不拉其它r9 helper主、R8拒绝矩阵或app包。selector由根按这五主及上述四子精确冻结，不预填工具已执行。

根已用既有gamedata.ReadSource＋MPQ只读完成[七候选读取](../tmp/r68-native-terrain-fog-source-20261030/root/source-input-r0/result.json)，原文在[本轮输入槽](../bin/0.17.42/acceptance/r68-fog-source-input-r0)：六份存在、campaign缺失，仅来自War3Patch.mpq的UI/MiscData含五键。根[事前手写预期](../tmp/r68-native-terrain-fog-source-20261030/root/native-fog-expected-r0.json)为Mode1／Table1、RGB0、Start3000／End5000／Density0.5及相应f32 words；未调用新helper或产品got。当前实际资产无base冲突，不消掉任意冲突余缺。工具／JSON日志在本轮tmp，无新MPQ。

renderer／shader不改，不新增或重跑GPU矩阵；[R67三图／20检查](ACCEPTANCE-0.17.41.md)仅保.41／5027410原来源。实际.42产品HTTP复用R67六脚本与已修r1保存审计源，只适配版本／轮次／源expected：保原相机，固定三PNG为显示override前自动source、暖覆盖、冷source；核自动Table初始新帧、与初始bits不同的完整显示override、三次作者新帧、同Doc暖保、Save独立26成员审计及同EXE新PID冷回自动来源。原相机目标距离约3262位于线性雾段，不新造相机或GPU数值矩阵，不冒原机配对像素。

## 5. 执行边界

根[环境原件](../tmp/r68-native-terrain-fog-source-20261030/root/environment-r0/result.json)已记录Go1.26.0／windows-amd64、实际telemetry off及本轮目录，环境准备时包／函数／产品启动0。C对两产品Go／新test／两种子共五Go同批唯一一次gofmt，Version字面量不另格式；B版本脚本只做一次PS解析。显式继承environment.json，不另GoEnv／build／gopls或函数；集中编译、CPU／race与实际产品闭环归根。

单轮tmp上限128MiB，共享cache除外；冻结资源、EXE、PNG、Save在bin/.42，test／buildwork使用verification新槽。R51旧自动审批清理限制不重试／绕过。原机注册表／cap实值、base冲突、完整DNC／附件及完整视觉另保边界；本计划不宣称全目标完成，KKWE仍后置。
