# 0.17.0／R16 普通模型 RIBB 验收报告

2026-10-26。**0.17.0 在本报告限定的 R16 普通模型／通用 shore RIBB 域通过修复与集中验收。** 适用类型、分批CPU／race、唯一GPU r5、真实HTTP／唯一Save／同EXE新PID冷开及根逐图查看均已完成；完整War3／KKWE总目标仍未完成。历史0.16.0结论见[原报告](ACCEPTANCE-0.16.0.md)，停工现场见[原交接](HANDOFF-2026-10-26-R16.md)，不追改形成时失败或旧产物。

## 有限验收结论与证据

| 层 | 已发生事实 | 当前结论 |
|---|---|---|
| 适用静态／类型 | 各owner语法交齐；[原五包类型](../tmp/r16-resume-20261026/root-coordination/typecheck-session-r1/summary.json)＋[补充两包类型](../tmp/r16-resume-20261026/root-coordination/material-types-session-r1/summary.json)通过 | 两补充包是原集合受影响子集，不称七个不同包 |
| CPU／race | [最新主/子结束事件归并](../tmp/r16-resume-20261026/root-coordination/session-r1/cpu-race-final-union-r1.json)：各100主／140子、0skip，无DATA RACE；各批来源保持 | 按直接影响分批复验，不是重新一次全跑100或整仓测试 |
| 独立输入／原包 | HTTP独立输入及全作者投影、GPU r4源与oracle已生成并根审冻结；audit-original通过 | 原期望事前冻结，不从got回填；最终GPU使用input-freeze-r4 |
| 真实HTTP／MCP主 | [main r2](../tmp/r16-resume-20261026/root-coordination/http-main-session-r2/result.json)：8profile、14作者动作、7PNG、memo／CAS／暖恢复／跨Doc、Save1通过 | 七图已由根逐张查看 |
| 同EXE新PID第一Open | [reopen r3](../tmp/r16-resume-20261026/root-coordination/http-reopen-session-r3/result.json)：9条ordinary／7种、最终作者投影、1PNG、audit-save通过，Save0 | 第八图已由根查看；不复用失败进程暖缓存 |
| 唯一实际GPU主 | [GPU r5](../tmp/r16-resume-20261026/root-coordination/gpu-session-r5/summary.json)：ready=true、exit0，1主pass／0fail／0skip，sourcePreserved=true；实际五copy＋N00真实旧nocapture包提交 | 46模型／280控制／12组／182 FacingReferences及完整物理槽通过，G00–G04五图由根逐张查看 |

根[最终图像复核](../tmp/r16-resume-20261026/root-coordination/session-r1/final-visual-review-r1.json)记录五张GPU图与八张HTTP图均实际查看；[最终生产选源核对](../tmp/r16-resume-20261026/root-coordination/session-r1/final-product-input-review-r1.json)确认2103项路径／大小／mtime全未变。本结论只覆盖本模块受支持域，不推导原机整帧或其它未闭分支。

## 本模块范围和实际来源

范围为普通CModel与通用shore的纯RIBB、GEOS＋RIBB、PRE2＋RIBB及三者混合：真实完整冷源、全静态材质层、唯一model-owned controller、原节点后序、物理环／时钟、GEOS/PRE2/RIBB共同队列、当前和旧flight、同Doc暖恢复、普通DOO作者与保存冷开。cliff／ramp／category-C专用静态TerrainSource不注入RIBB。

原冻结102必需路径，经[父材质补充r2](../tmp/r16-resume-20261026/root-coordination/session-r1/material1-freeze-r2.json)增加两份直接旧测试，共104＝A26＋B29＋C49；B4条件路径未启用。相关主100＝29新＋71直接旧，原98加已有R6Cliff及FrozenPacket主，新增主声明0。根只协调、源审、集中验收和串行Git，A/B/C开发owner均为GPT-6.1 Sol/max。

已测[产品EXE](../bin/0.17.0/a75852e98c10deb784f0475536c6a8ef17c75738/r16-product-session-r2/terrain-studio-kaiju-v3-0.17.0.exe)为**20401152B**，PE AMD64／GUI，CLI与PE版本0.17.0，[实际构建记录](../tmp/r16-resume-20261026/root-coordination/product-build-session-r2/build-result.json)。构建HEAD为`a75852e98c10deb784f0475536c6a8ef17c75738`加记录的18个dirty路径，实际构建选源2103项；最终维护提交不能替代这一来源。当前产品选源未因后续测试／工具修复而改变，根最终生产选源核对ready=true，2103项路径／大小／mtime均无变化，未计算文件hash；后续直接测试、忽略工具和维护改动未改变已测EXE生产选源。

本轮文件来源／漂移守卫使用Git、逐路径大小／mtime及必要直接原文字节核对，不计算或比较文件hash。产品固有SourceSHA、Identity、Receipt.RibbonSampleHash和服务PNG协议字段保持其原语义；协议sha不是文件守卫。临时脚本／报告仅项目tmp，EXE／PNG／SaveAs仅新bin；原图、客户端、原PE只读，用户config不读取或修改。无推送、打标签、历史重写或旧产物替换。

## 原证、有限裁决和主要修复

- full与simple互斥，full以真实节点children-first后序穿插PRE2单node与RIBB独立DWORD；simple零Ribbon tick。普通动画使用每host轮缓存DWORD，shore用该轮增量，Ribbon每node另取DWORD；无pose保lastTick，0-pose只换共同头，保最后真实visual Frame／GLBS／World／Camera。运行环、F、时钟与GLBS不进入作者保存。
- 原完整2×cap槽、WORD低位alias与逐值零扩UInt32保持；共同前10000项后原CRT排序，empty／hidden／alpha0／零层仍占记录。全MTLS静态层、原ReplaceableID／sampler与联合bundle／完成flight身份保持。受控Vulkan不是原机D3D139/141或零售逐像素oracle。
- [NoBone复核](../tmp/r16-resume-20261026/root-coordination/session-r1/native-window-review.json)：35窗3259指令及完整8项表；flags bit7不是BoneCount，零palette请求直接返回，Ribbon type6不生产Bone palette，MATS按Bone槽读。原无BONE／MATS源独立具名保`ErrClassicUnsupported`负合同；正源另具真实Bone slot0、visual和pivot并直接核映射。Classic门不改，不冒原生安全拒绝。
- A材质20窗2051指令及7项表、depth6窗547指令经根源审；普通CModel父RenderMode只准raw0／1，原word保留，完整layer／GEOA／KMTF／KGAO继续各自消费者，不加白化／Unshaded／Blend／排序分支。0x2及组合0x3仍typed拒绝，不扩大其它factory或全部父材质位。
- C冷缓存保实际Source／Bytes／SHA产品身份，负LifeSpan按原构造钳0.25为正例、Rows0为真坏源；Size-before-Read／同源坏读保原因，不把损坏降成缺失。旧R6读迹断言修为独立Size缺失→Client.Has缺失→Map.Size命中→Map.Read一次，同名客户端有另一合法源仍零读；失败source、模型／纹理／缓存／消费者与信用不发布到父目录。
- 冷资源联合256MiB信用覆盖编码源、Classic／PRE2／Ribbon编译工作区及真实保留正文、所有可达贴图／mip和目录；分配前报价、Size-before-Read及解码前成本保持。冷allocation visitor按真实identity／bytes去重，同identity异bytes拒绝，暖旧新Prepared信用保到对应资源真实Close；运行128MiB及publication＋snapshot联合64MiB为显式owned边界，不冒Go heap或driver实测峰值。
- 普通作者合同原借仅装TerrainPolicy的r9地形测试搭架，曾漏PlacementPolicy；修为产品authorOpenOptions＋同ProcessRuntime.random新Open／Prepare／三域绑定／Publish真实Manifest，旧Doc关闭、新Doc与效果owner清理完整，能力门及原断言未削弱。`classic_resources_test.go`另保一处gofmt空行收口，无行为变化。

MDL公共转换、颜色static wire与KRCO分域、有限host外层采样、VIEW／Unit light桥及非有限primitive安全消费等仍按已有V3兼容裁决说明，不借本轮二进制有限原证声称原KKWE文本入口或零售整帧1:1。

## 分批验证与失败历史

原首轮CPU／race89主过／9失败、123子过／4失败；恢复批先各97主／131子通过但作者主失败，再仅定向作者主。父材质补充增量8主先7主／18子通过、R6主3子旧读迹失败，再仅定向R6；最终按主Run重置其旧子项后归并100主／140子，全部最新结束事件pass、0skip、无DATA RACE。旧失败原件保持，不称每次全量成功，不机械重跑无变化部分。

首轮[CPU r0](../tmp/r16-20261026/root-coordination/cpu-r0/summary.json)／[race r0](../tmp/r16-20261026/root-coordination/race-r0/summary.json)及[停工交接](HANDOFF-2026-10-26-R16.md)保持形成时结论；旧[GPU生成r0](../tmp/r16-20261026/root-coordination/gpu-input-generation-r0/summary.json)的局部project变量遮蔽、[HTTP生成r0](../tmp/r16-20261026/root-coordination/http-input-generation-r0/summary.json)的实际MPQ路径错误也保原件，不覆盖失败目录。恢复后的独立工具另在新目录完成，不将旧失败反写通过。

包级主数量为mdx31／observe4／render27／app20／sceneimport18，共100。类型编译和CPU／race不证明GPU或真实像素；显式owned预算合同不等于Go heap／driver峰值测量。

GPU原失败依次含相机版本搭架、PIVT与局部平移／sort分域、对象事件表接线等独立工具／测试问题，均保原件。历史[GPU r4](../tmp/r16-resume-20261026/root-coordination/gpu-session-r4/summary.json)真实五PNG存在且N00旧包实际submit／completion／fence已发生；主仍因G02控点失败。根用事前r3oracle的Fraction复核[96,79]，其像素中心在已画mass共享内部边上，strict-inside同时排除两侧造成假背景；[独立复核](../tmp/r16-resume-20261026/root-coordination/session-r1/gpu-background-point-review-r1.json)明确不来自产品像素。随后B以独立几何双margin复核全部50个truncated背景点，根事前审定新r4输入；旧gold和失败产物保留，最终结果见下一节。

## 唯一GPU最终r5与事前r4输入

[事前input-freeze-r4](../tmp/r16-resume-20261026/root-coordination/session-r1/input-freeze-r4.json)冻结46模型、280控点、12组、182 FacingReferences；GPU r5使用该r4输入，不沿旧r3 oracle。生成器以独立几何证明全部50个truncated背景点不在任何实际mass闭面内，包含边界排除，并分别核目标边距和外来mass有限边距至少2.5px；根源审记录50项，实际最小targetMargin为2.5px、foreignMargin为12.5px。该证明来自事前几何，不从产品像素选点或回填期望。

与r3比较仅G02的两个背景控点XY改变：`truncated-filter4`由[96,79]改[128,79]，`truncated-unfogged`由[96,115]改[128,115]。全部46个源、所有物理环槽和面参考保持，280个控制名、12组、RGBA期望及容差保持；HTTP gold不变，旧输入保留。

[GPU r5](../tmp/r16-resume-20261026/root-coordination/gpu-session-r5/summary.json)真实执行后ready=true、exit0，唯一主1pass／0fail／0skip且sourcePreserved=true。五次copy及N00实际旧nocapture包submit／completion／fence与全部独立控制通过；不能只以末尾actualGPUExecuted日志判断成败。根逐张查看最终G00–G04，图像目检、自动控点和真实完成／present回执分别保留。N00为独立真实旧无图提交，不另造第六张PNG。

| 图 | submission | deviceEpoch | slot | scene | revision | sampleSerial | 产物 |
|---|---:|---:|---:|---:|---:|---:|---|
| G00 | 1 | 1 | 0 | 901 | 1 | 1 | [512×384 PNG](../bin/0.17.0/verification/r16-gpu-session-r5/G00.png) |
| G01 | 3 | 1 | 2 | 901 | 2 | 4 | [512×384 PNG](../bin/0.17.0/verification/r16-gpu-session-r5/G01.png) |
| G02 | 4 | 1 | 0 | 901 | 3 | 5 | [512×384 PNG](../bin/0.17.0/verification/r16-gpu-session-r5/G02.png) |
| G03 | 5 | 1 | 1 | 901 | 4 | 6 | [512×384 PNG](../bin/0.17.0/verification/r16-gpu-session-r5/G03.png) |
| G04 | 6 | 1 | 2 | 1704 | 4 | 7 | [512×384 PNG](../bin/0.17.0/verification/r16-gpu-session-r5/G04.png) |

G00／G04可见明亮背景及材质条带，G01／G03对应环境／状态色变化，G02只剩遮挡体激活后的两个残余条带；根记录见[最终图像复核](../tmp/r16-resume-20261026/root-coordination/session-r1/final-visual-review-r1.json)。本层为受控V3 Vulkan，不冒原机D3D139／141、VIEW-normal末端或零售逐帧1:1。

## 真实HTTP／MCP作者闭环和八张图

事前HTTP输入保五stockR001–R005、三个受控普通源R006–R008及RC01专用静态C类。R005仍为48929B NagaBirth，独立源事实为GEOS3／PRE2 7／RIBB2；材质资格修复后主和最终冷开均实际Ready／Editable，无换stock、隐藏或跳过三者混合。RC01独立核既有静态GEOS资格，不伪要求RIBB。

首次[HTTP main r1失败](../tmp/r16-resume-20261026/root-coordination/http-main-session-r1/failure.json)中，audit-original和cold.png已实际完成，但逐profile守卫暴露R005的material1／RenderMode1尚未支持，Ready／Editable=false；流程停在只读资格阶段，没有进入14作者动作或Save。根依据原证只授权普通CModel raw0／1双门补充，保持R005和原gold，未改断言绕过该源；main r2及新PID冷开r3才分别取得实际通过。

14作者动作顺序为add／transform／remove、undo-remove／undo-transform／undo-add、redo-add／redo-transform／redo-remove、shore-begin／anchor／height／end／undo。REST／MCP交替进入同一作者队列；memo重放不再写作者，stale CAS明确失败且完整投影不变。shore使用事前plateau两stamp，profile为kkwe-water-limits-off与实际BrushRulesID，不开放raw湿域高度或GUI编辑验收。

每个阶段核事前完整普通公开作者字段、289个7B地形点及4096 WPM格；完整DOO隐藏字段／掉落／CreationID、特殊尾、palette／头、前缀及其它成员另由A独立审计。pause／resume、同Doc暖恢复及同进程换Doc分别核身份，新帧要求匹配Doc／revision／camera／environment／simulation、更新SampleSerial、真实completion／present和RibbonSampleHash。PNG文件与服务冻结正文及重复读取直接bytes相同。

根已逐张查看以下HTTP八图。不同Doc或新PID的sample／动态phase不要求与旧图相同。

| 图 | 作者revision | SampleSerial | 尺寸 | 产物 |
|---|---:|---:|---|---|
| cold | 1 | 10 | 1280×780 | [PNG](../bin/0.17.0/acceptance/r16-http-main-session-r2/cold.png) |
| transform | 3 | 36 | 1280×780 | [PNG](../bin/0.17.0/acceptance/r16-http-main-session-r2/transform.png) |
| redo-remove | 10 | 84 | 1280×780 | [PNG](../bin/0.17.0/acceptance/r16-http-main-session-r2/redo-remove.png) |
| shore-height | 12 | 116 | 1280×780 | [PNG](../bin/0.17.0/acceptance/r16-http-main-session-r2/shore-height.png) |
| pause | 13 | 163 | 1280×780 | [PNG](../bin/0.17.0/acceptance/r16-http-main-session-r2/pause.png) |
| warm | 13 | 200 | 1280×780 | [PNG](../bin/0.17.0/acceptance/r16-http-main-session-r2/warm.png) |
| cross-doc | 1 | 17 | 1280×780 | [PNG](../bin/0.17.0/acceptance/r16-http-main-session-r2/cross-doc.png) |
| reopen | 1 | 16 | 1280×780 | [PNG](../bin/0.17.0/acceptance/r16-http-reopen-session-r3/reopen.png) |

main PID206760冷开要求初始8种各自Ready／Editable／零Unsupported及来源／序列可读。最终冻结ordinary共9条、去重7种：R004已被事前remove动作删除。旧冷开PID203460已通过最终作者投影，却因旧脚本无条件要求初始8种而失败；[原失败](../tmp/r16-resume-20261026/root-coordination/http-reopen-session-r2/failure.json)保留，不将缺失R004伪作产品资源缺陷。

新[C HTTP r3](../tmp/r16-resume-20261026/c-http-r3/README.md)只改readonly_protocol和run两方法：main从initialProjection、reopen从finalProjection取事前TypeID／Variation集合。其它CLI／方法、逐profile typed来源／序列、Special C、进程／PNG／Save守卫AST等价；[静态证明](../tmp/r16-resume-20261026/c-http-r3/ready-r0.json)。根另起PID208248第一Open保存副本，最终7种全部Ready，R005仍必需，未复用203460暖缓存，未重跑已过主14动作或重复Save。

## 唯一Save、独立审计和严格进程身份

| 层 | 实际结果 |
|---|---|
| SaveReceipt逻辑WrittenMembers | war3map.doo、war3map.wpm |
| 独立ByteChanged普通成员 | 仅war3map.doo |
| 最终作者 | 普通DOO9条，完整字段／item／creation、特殊尾保真；W3E完整7B恢复且未写，WPM正文原样但逻辑重写 |
| 容器保护 | 512B MPQ前缀、全20成员／listfile／attributes结构及未写字段保全；metadata变化另记(attributes) |
| 审计 | [主audit-save](../tmp/r16-resume-20261026/root-coordination/http-main-session-r2/audit-save.json)和[冷audit-save](../tmp/r16-resume-20261026/root-coordination/http-reopen-session-r3/audit-save.json)均passed |
| Save总数 | 主1、reopen0；同一保存副本136494B |

`(attributes)`已写成员CRC／MD5只消费布局，没有重算或独立证明其checksum有效性；未写原属性和全成员正文逐字节／结构保护仍完整。逻辑Written与实际ByteChanged分别记账，不能用receipt替代独立字节审计。运行环／clock／F／GLBS不落作者文件。

同EXE路径／大小／mtime保持，主与新PID的创建FILETIME、服务session各自不同；c-process借真实进程句柄核创建FILETIME／镜像路径／系统及服务会话后停止所有自启实例。PID复用不能混证，受控Stop不冒正常GUI Close／宿主析构／device-loss验收。

| PID | 创建FILETIME | 服务session | 停止记录 |
|---:|---|---|---|
| 192340 | 134374771925432482 | `000e547c55966569f06737bd6a0f4dd0` | [严格身份受控停止](../tmp/r16-resume-20261026/c-process/stop/r16-main-failed-session-r1/summary.json) |
| 206760 | 134374848426202347 | `8c2b6720f51c0f36ff2f4eb3984cc9ea` | [严格身份受控停止](../tmp/r16-resume-20261026/c-process/stop/r16-main-success-session-r2/summary.json) |
| 203460 | 134374852640194102 | `3aa7c1453bbd57fbea184d8ff38613e3` | [严格身份受控停止](../tmp/r16-resume-20261026/c-process/stop/r16-reopen-failed-session-r2/summary.json) |
| 208248 | 134374857777694502 | `4ea86b4e86368c63ac2edbca720d230d` | [严格身份受控停止](../tmp/r16-resume-20261026/c-process/stop/r16-reopen-success-session-r3/summary.json) |

## 仍未闭域与检查点边界

本模块限定关口已完成，正式报告与修复将由根核暂存白名单后串行保存第二检查点；提交身份以实际Git记录为准，不预填未来commit，不把维护提交写成EXE编译来源。没有新标签、推送或旧封存替换。

完整零售逐帧像素1:1、原机D3D139/141及VIEW-normal末端、其它父材质位、其它factory、PREM／附件／局部灯／完整环境与天气／实时昼夜、外层visibility／cache、普通B桥top／完整GUI射线／全图offset、Go heap／driver峰值和正常Close等仍未完成。单位／物品作者与游戏模拟不在本模块范围，地形作者和验收继续HTTP／MCP，不恢复取消的新GUI编辑要求。

本报告由C整理根既有原始记录、最终源审和明确逐图查看结论，收口本身只做文档、临时Python AST、本地链接和差异路径静态核，不新增功能或类型运行。紧凑证据见[正式收口evidence-r0.json](../tmp/r16-resume-20261026/c-acceptance-final-r0/evidence-r0.json)。
