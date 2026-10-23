# V3协议与证据状态

## R3 / 0.4.0证据状态：完整源码已交付，首轮失败修复待复验

已验基线为下方0.3.0封存记录。R3的[A接口r1](../tmp/r3-20261023/a-research/interface-classic-runtime-r1.md)、[TXAN writer](../tmp/r3-20261023/a-research/facts-txan-writer-r0.md)、[B材质事实](../tmp/r3-20261023/b-research/facts-r1.md)、[原色/normal上游](../tmp/r3-20261023/b-research/upstream-r0/facts-upstream-r0.md)属于静态研究与设计，未运行原PE；本批产品运行门另按下表登记。根采纳的时钟/default/最小化、逻辑token/排序后端映射与GPU容差必须按[R3规格](R3-CLASSIC-MODEL-PLAN.md)分清证据层，不冒原生像素oracle。

本批接线的新协议仅为离散SimulationRevision＋每次准备SampleSerial及实际TimelineMS/global毫秒；作者/相机/环境身份继续独立。播放请求使用同worker/CAS，captured sample一次绑定后冻结到真正completion＋present。Job UTC事件只定位，暖编辑端到端耗时由根外部单调观察并说明HTTP/轮询；PNG另列，不混CPU/GPU或宣称FPS。

集中验收须覆盖真实BTtw不同SEQS/flags、暂停/seek/速度、动态暖新增/变换局部链、同Doc恢复和旧异步帧；播放只改运行态，Dirty/历史及保存字节必须保持。WPM是编辑后阻挡/可通行派生与保存依赖，非导航模拟，不因本批模型clock重跑无关全grid性能。首轮集中CPU/race与实际GPU已执行但未通过；真实窗口、暖编辑、SaveAs与新PID尚未执行。C已落`StateAcceptedUTC`及完整Prepare后的`ApplyAcceptedUTC`端点，动态播放页是desired时基元数据，静态序列页只绑完整冷来源；实际pose与sample时间仍以新双门Receipt为准。V2 TEXS最终标志/稀疏定义色补充来源及实际C接线见[R3第12节](R3-CLASSIC-MODEL-PLAN.md#12-c本批源码接线记录首轮集中验收未通过)。


### 完整交付、首轮集中结果与本次修复

完整开发检查点为2aa9359、1d67957、94d2fc7、ea2a1b6；两模型shader修复后集中来源为`37e806f50c88b73bb501af3c1f55bec7bf75aaf7`，FW为7f68f14、libs为14ec049，来源前后保持。A[最终源码清单](../tmp/r3-20261023/a-research/source-ready-r1.json)、B[完整源码/SPV清单](../tmp/r3-20261023/b-research/source-ready-r0.json)、C[完整源码清单](../tmp/r3-20261023/c-integration/source-ready-r0.json)表示交付身份，不表示运行通过。

| 门与来源 | 实际结果 | 证据与限制 |
| --- | --- | --- |
| 模型shader r0 / r1 | r0两入口编译失败；37e806f修复全局const初始化后，r1两次编译、两次SPIR-V校验均exit0 | [r0](../tmp/verification/r3-shader-r0/result.json)、[r1](../tmp/verification/r3-shader-r1/result.json)；只证明shader生成/静态校验 |
| 37e806f CPU / race r0 | 各110主：106通过、4失败、0跳过；子项79通过、1失败；race未报告数据竞争，来源保持 | [CPU](../tmp/verification/r3-cpu-r0/summary.json)、[race](../tmp/verification/r3-race-r0/summary.json)；不将CPU与race相加，不把部分通过冒完整通过 |
| 37e806f 实际Vulkan r0 | 1主失败、0跳过；真实提交/读回后在“迟到旧模型帧倒退新成功票据”断言失败 | [GPU回执](../tmp/verification/r3-gpu-r0/summary.json)、[原日志](../tmp/verification/r3-gpu-r0/go-test.stdout.log)；不能称实际GPU已通过 |
| 真实窗口 / 动态暖编辑 / SaveAs / 新PID | 尚未执行 | 已封存0.3.0各门保持原范围，不移记为0.4.0成功 |

CPU/race四个失败主合同分别是A的`TestR3ClassicSamplePivotDontInheritAndCameraAnchor`（dont-inherit子项），以及C的`TestR3ControllerModelRecoveryPreservesClockAndWholeTail`、`TestR3ControllerColdCPUBaseIsCompleteBeforeOwnerInstall`、`TestR2ControllerFirstGPUFailureRetainsRealBaseWithoutChangingOldDocument`。原日志保留，各owner完成同批修复后由根集中复验。

C三个失败来自同一个手写恢复夹具：仅Key的纹理同时用作地表和flags=2的经典模型，却未声明实际模型采样身份。修复将两种资产分开、补真实mip/采样正文，并经完整冷基线入口核缺失纹理、未声明模型采样、错误Gx flags/地表模式仍返回冲突。生产`classicTexture`已按模型绑定同flags发布`SamplingExistingModel`、`ModelSampler=true`与完整mip，未改生产代码或放松B校验；[生产导入直接合同](../internal/sceneimport/classic_resources_test.go)补核实际Sampling/flags/wrap一致性。此修复源码已齐，运行复验尚未执行。


## R2 / 0.3.0证据状态（2026-10-23）

0.3.0 / R2限定模块已完成分源相关验证、Western真实编辑/新帧、唯一GUI SaveAs独立审计、同EXE新PID重开及14项保护，最终已验来源44a07187615ec5a618e91023344583370578db1c，详[0.3验收](ACCEPTANCE-0.3.0.md)。原97合同、两项仅测试修复及4新增资源合同按各SHA追溯，CPU/race不相加，也未把GPU或全部矩阵重跑在最终HEAD。完整V3未完成；旧0.2/0.1证据保持。维护提交165fa852后已封存[119项证据清单](../bin/0.3.0/44a07187615ec5a618e91023344583370578db1c/r2-production-r2/acceptance-manifest-r0.json)，SHA256 `bac1014e1a8bb1e7bfe2424dc80e62da32d76f84ae915bff2d69733bad804da6`；产品未变。

本次按用户新增[V2参考规则](../AGENTS.md)处理稀疏walkable：原地图覆盖列X18存在，BTtw行Y5省略单元，全部512条同类86条；只对已声明bool列的空/省略采用零默认，非空严格int32，合法W3B覆盖优先、坏类型/真缺列行/坏读仍拒。没有整表merge或客户端补单元，V2参考不是KKWE通用缺值getter已证。pathTex/pathTexDeath当前空串无图适配与dshd省略语义均未改，来源边界和[原资料分类](../tmp/r2-20261023/c-integration/cold-definition-audit-r0/required-fields-r0.json)见[施工计划](CONSTRUCTION-PLAN.md)。4新＋3旧直连在44a0718的CPU/race各7主27子通过、0失败/跳过，随后真实冷Open成功；只读诊断与产品实际回执分层保留。

新增研究身份见[66文件比较清单](../tmp/r2-20261023/c-integration/research-inputs-r0.json)，SHA256为2bd40a18ae6ac1fd432bcc10cd8b65d9107b5cf7d2da22c0ac816a0f8f1966b1；其中只有列明关键段落已读，不宣称研究全库全文审查。原r0/r1输入快照仍保原样。新work37/11是源码复查，不能据其摘要关KKWE Terrain DNC或把FX排序套全部模型；静态新增结论见[研究基线](RESEARCH-BASELINE-2026-10-22.md)。

根额外授权一次独立BTtw只读消费者解析（非产品测试）。[r1报告](../tmp/r2-20261023/c-integration/bttw-readonly-r1/bttw-consumers.json)SHA256为98c8bede251e5ca50cf0b89db70b2cc6328fd79a054396dcf77233343eae50b3，绑定10原MDX的map-first选择与原图/客户端归档前后散列；模型均选war3.mpq。助手r0因MPQ路径斜杠读取失败保留，r1仅改助手规范路径后成功，不冒产品修复。模型共享3节点、节点TRS及2 GEOA alpha、4序列，无UV/layer动画或FX/附件/灯/事件；完整动态链留紧接R3，不据固定Stand消除能力门。

[资格预测r1](../tmp/r2-20261023/c-integration/qualification-prediction-r1.json)基于旧512条profile＋variation：R1原19；仅静态裁决dshd门预计139；再完整WPM＋bshd预计186。它是当时的预测上界；最终真实冷开记录186/512与212441/230400地块，仍不表示全部物件或任意halo可编辑。坏资源、模型Unsupported、FX/动态及其它真实消费者仍独立核，重叠拒绝数不得相加。

R2验收按[计划映射](CONSTRUCTION-PLAN.md)集中执行，端点仍为请求/作者/Apply/实际completion＋present；外部单调测量说明HTTP/轮询包含，PNG在主计时窗外。bshd按原热操作与冷重开端点分别建立期望，不强迫不同原生状态PNG相同。WPM未dirty保原成员；实际依赖变化后selector3整grid生成，可能替换原手工WPM，必须在Save前独立冻结整grid期望，不能只核编辑局部或以保存结果倒推期望。W3E/DOO/SHD/未知成员及前缀也按实际授权写集核，不把正常bshd显示或dshd编辑当SHD bake授权。

同Doc设备/资源恢复是本批直接生命周期门：保暖bshd checkpoint与每笔完整未Apply有序尾部，失败重试不归一为最终集合；A暖四层、PathingTouched/DerivedDirty及保存checkpoint不重新绑定。C四槽在作者提交前背压，Job摘要不充当恢复日志；旧失败Job保留，恢复Job须新scene/token真实completion＋present。首次GPU登记失败也保真实冷base，只有新Doc重开才冷建。合同覆盖8重叠删1热236、同Doc仍236而新冷7为238、尾部丢失/重复/跨图拒绝；生命周期已纳首轮CPU/race与实际GPU门，具体覆盖见回执。首轮两个失败保留，测试修复已在26ca3b29窄CPU/race通过；真实冷导入失败及后续窄修通过另列；GUI Recover已证同Doc/rev14的完整selector3与PNG保持、Scene1→2新票据。该实机样本无未Apply尾部，尾部及饱和热/冷控例仍按相应CPU/GPU来源解释。

冷/热运行角的直接合同也在本批：A统一权威RuntimeAngle，C不重解释冷raw，GUI显式SetAngle及恢复保实际运行姿态；DOO审计仍只认原Angle floatbits。独立Save审计新源码见[tmp助手说明](../tmp/r2-20261023/c-integration/save-audit-r2/README.md)，schema3保W3E完整7B普通纹理/variation净差及已证尾链0x20单向清除（不可反置），包含完整5×5尾部实际净点；额外消费保存前绑定DocID/revision的完整selector3纯cells＋SHA，独立编码WPM头并逐字节核整grid。cells来源是产品API冻结，**不是独立原生重算oracle**；算法语义、实际SaveAs/新PID及画面另证。助手已[编译通过](../tmp/acceptance-0.3.0/save-audit-build-r0/build-receipt.json)并在真实GUI SaveAs前[prepare](../tmp/acceptance-0.3.0/gui-r1/save-audit-prepare-r0.json)、后[audit](../tmp/acceptance-0.3.0/gui-r1/save-audit-result-r0.json)均ok：W3E10纹理点、原17258DOO字节＋2新行、整3686400 WPM cells、3143非写项/512B前缀均核对。原SHD保全，dshd编辑不授权自动bake；旧schema2工具及旧EXE保持。

R2首token1非致命presentation失败与后token2成功均保留，高层只在完整匹配的后续票据后降为历史，不能称零错误。单次NOft新增约28.5965ms是Job UTC事件差，不是FPS/输入到光子或外部单调耗时。真实B004木地板遮挡下抬高露出原地表是接收面产品观察，不冒KKWE像素oracle，动态B004对象写仍未开放。

唯一SaveAs后rev=saved15、Dirty=false；新PID152588、新Doc/rev=saved1/history0、完整冷grid和两个视角PNG与保存状态相同，两个实例exit0/crash0。最终[14项保护](../tmp/acceptance-0.3.0/protected-inputs-after-r0.json)allPreserved=true/configContentRead=false。完整动态主网格/材质与clock、可编辑bshd真实资产等留紧接R3，未取消完整目标；本轮未做FPS、全原生像素对照或冷加载响应承诺。

下方0.2/0.1来源事实保持历史，不回填新成功。


2026-10-23维护。0.2.0 / R1限定模块已按各来源完成相关CPU/race、实际GPU、真实窗口、净编辑、独立SaveAs审计及同EXE新PID重开，详[0.2.0验收](ACCEPTANCE-0.2.0.md)；最终产品来源33e03439。0.1历史来源3186c26曾中止，真实快捷键/SaveAs/重开当时未完成，保留[原记录](ACCEPTANCE-0.1.0.md)，不回填后续成功。长期目标为完整原生渲染＋WE编辑，冲突优先KKWE；本批通过不等于全原生、像素oracle或FPS通过。

## 已实现的观察面

| 观察/操作 | 表达的事实 | 限制 |
|---|---|---|
| 进程/能力/加载状态 | V3版本、PID创建身份、首期能力、后台加载阶段/请求代/错误 | 已启动不等于地图或GPU就绪；不泄露令牌/完整成员正文 |
| 文档状态 | DocID、作者/保存revision、dirty/Undo/Redo/Saving、对象数 | 权威作者事实不是渲染完成；State不等待SaveAs大图I/O，编辑可明确ErrBusy |
| 高度/已载模型Place/Undo/Redo | commandId/CAS、接纳结果、From/To revision、局部dirty摘要 | GUI与观察走同一命令链；不能重发作者命令修截图 |
| 相机/viewport | 实际相机和视口代次 | 旧相机帧不能冒新设置结果 |
| 渲染结果 | DocID/revision/scene/token/view/viewEpoch、Apply、completion/present、错误 | completion与present双条件；旧帧保旧身份 |
| 截图 | 成功帧身份、尺寸、PNG SHA及文件 | PNG只写bin；编码/保存不混入首次呈现计时 |
| SaveAs与重开 | 源/副本、保存revision、授权成员、成功或失败 | A保原包及写集，C提供ProtectedPaths并后台调用；R1真实GUI SaveAs仅DOO/W3E，独立审计和新PID重开已证，范围见0.2报告 |

源码端点：GET `/v1/version`、`/v1/state`、`/v1/profiles`、`/v1/placements`、`/v1/jobs/{id}`；POST `/v1/commands`、`/v1/camera`、`/v1/captures`；GET/DELETE `/v1/captures/{id}`；GET/POST `/v1/captures/{id}/png`。POST命令异步返回Job，202不代表已呈现。State包在`state`字段；作者DTO沿Go字段，transport包装用源码json标签。camera返回实际相机代，不承诺CAS。

编辑、Undo/Redo、SaveAs、恢复均须DocID和ExpectedRevision，防切图后同revision命令落错文档。A命令重试memo命中返回Replayed元数据、有限delta为空，宿主不再次投递renderer。R1截图同时核DocID、作者revision、CameraRevision及EnvironmentRevision，不以相同数值绕过文档身份。

连接只监听127.0.0.1随机端口；发现文件位于独立tmp会话，含PID创建FILETIME/UTC及随机session。Bearer仅存在0600连接文件，不放日志或HTTP返回。请求1MiB、JSON2MiB、并发请求8、连接32、分页256、Height点4096；高度矩形按闭区间算点数。renderer截图最多4 pending/总保留8/会话ID4096；观察另受8请求、单图32MiB/总像素128MiB、PNG40MiB/编码并发2限制。PNG仅bin新路径；结果终态后释放上游像素，显式DELETE释放服务正文，超限明确拒绝。

## 时序与失败语义

```text
有界请求队列 → 作者提交/revision → renderer Apply
                                      ↓
                     真实completion + 匹配的SceneFramePresented
                                      ↓
                            可发布的新revision结果
```

Job/Receipt公开UTC事件时刻用于定位，当前没有公开单调duration，不能把UTC差值冒作已实现的单调计时。端到端耗时由根外部Stopwatch作单调观察，含HTTP与轮询，PNG在主窗口之外。completion/present按真实回调接纳，不要求先后顺序；只有两者与身份齐全才发布成功。inclusive CPU项和独立GPU区间不相加。

作者已提交但Apply/绘制失败时保作者状态和错误，旧图不标新revision。冷恢复使用当前作者事实，不倒退token、伪成功或重放作者命令。SaveAs失败不标已保存，不覆盖原图。

354ec1b的宿主修复区分当前失败与已恢复历史：`Snapshot.Render.LastError`保留原始renderer记录；顶层`Snapshot.LastError`只有在同DocID/scene、当前作者/相机revision及尺寸、更新token/submission、完整completion＋presented票据证明恢复后，才不再报告既有非致命帧错。未知阶段、身份不全、RecoverRequired或Closed仍报告，作者/加载/保存失败不因成功帧被清除。见[分类实现](../internal/app/frame_errors.go)和[直接合同](../internal/app/frame_errors_test.go)。这不是抹除原日志或全部历史零错误声明。

标题栏限频显示工具、加载/保存、未保存和当前失败，替代被Vulkan覆盖的底部控件。选择器在宿主owner线程每轮最多派发32条自有窗口/子控件消息，关闭即停、保留WM_QUIT并隔离输入；相关CPU/race已过；r3实际文字/筛选/双击/关闭/无穿透已证，不能扩大为所有快捷键成功。

## 0.1历史证据登记与来源沿用

| 域 | 已执行结果 | 相应证据与边界 |
|---|---|---|
| 首轮七包CPU/race | 0a6746e/FWb1b31c8，各41主6子通过，1个GPU条件skip、7包通过 | [CPU](../tmp/verification/foundation-cpu-r0/summary.json)、[race](../tmp/verification/foundation-race-r0/summary.json)；不是FW全集或真实GUI |
| FW设备创建pinning | FW7f68f14、主35e5a98；mock CPU/race各3主19子通过、0 skip | [CPU](../tmp/verification/framework-pinning-cpu-r0/summary.json)、[race](../tmp/verification/framework-pinning-race-r0/summary.json)；真实调用另由GPU证明 |
| GPU r0/r1失败 | r0未pin设备创建失败；r1设备/交换链成功，采样表pipeline失败；均1主fail、0 skip | [r0](../tmp/verification/foundation-gpu-r0/summary.json)、[r1](../tmp/verification/foundation-gpu-r1/summary.json)原件保留，均未完成绘制 |
| 普通采样绑定修复/真实GPU | d7931ba，render相关CPU/race各12主2子通过、1 GPU条件skip；GPU r2真实1主pass、0 skip | [CPU](../tmp/verification/render-samplers-cpu-r0/summary.json)、[race](../tmp/verification/render-samplers-race-r0/summary.json)、[GPU](../tmp/verification/foundation-gpu-r2/summary.json) |
| BLP尾级兼容 | 9ea0ebd，相关CPU/race各3主7子通过、0 skip | [CPU](../tmp/verification/blp-tail-cpu-r0/summary.json)、[race](../tmp/verification/blp-tail-race-r0/summary.json)；原BLP来自地图覆盖 |
| 地面完整palette | 6049b14，相关CPU/race各4主6子通过、0 skip | [CPU](../tmp/verification/terrain-palette-cpu-r0/summary.json)、[race](../tmp/verification/terrain-palette-race-r0/summary.json)；保17项而非扩展点索引 |
| Western GUI r2核心 | 真Open、普通地表/模型、暖Place/Undo、局部Height/Undo、新帧与净0 PNG；窗口正常关闭、PID消失、crash日志为空；未取得进程退出码 | [r2汇总](../tmp/foundation-20261022/gui-r2/summary.json)；选择器/状态实测失败，不能移记r3成功 |
| 宿主窄修 | 354ec1b，相关CPU/race各5主13子通过、0 skip | [CPU](../tmp/verification/native-ui-cpu-r0/summary.json)、[race](../tmp/verification/native-ui-race-r0/summary.json)；真实可见与交互由r3独立验收 |
| 当前中止候选 | production-r4，0.1.0，14,873,088B，来源3186c26；构建输入前后保持 | [构建回执](../tmp/build/foundation-production-r4/build-result.json)；不是保存或完整发布证明 |
| r3部分GUI | 标题/相机/选择器/鼠标Place/菜单Undo/第二次Height点击及净0恢复已证；Ctrl+Z未触发 | [汇总](../tmp/foundation-20261022/gui-r3/summary.json)；首个失败输入不借旧job冒成功 |
| 快捷键边沿 | 3186c26，CPU/race各3主4子通过，真实键盘未复验 | [CPU](../tmp/verification/shortcuts-cpu-r0/summary.json)、[race](../tmp/verification/shortcuts-race-r0/summary.json) |
| r4停止验收 | 预热rev2；清理Undo回rev3/dirty=false，退出监督exit0/crash0；SaveAs/重开未执行 | [中止](../tmp/foundation-20261022/gui-r4/research-steering-checkpoint.json)、[清理](../tmp/foundation-20261022/gui-r4/cleanup-before-close.json)、[退出](../tmp/foundation-20261022/gui-r4/exit.json) |

FW最终为`7f68f14cca44633ca5b85c2193262bd2bedddab8`，libs为`14ec049b64064ce7a2abd4679acbd2b5b00ba3ae`。各轮源码前后保持见其回执；修复仅重验直接影响，A/B未变核心与实际GPU按所列来源沿用，未声称最终候选同HEAD全套重跑。

真实原生样本、离线原指令、纯静态分析、V3设计和产品实测分层登记。首期固定光照及可见对象子集不等于原生全流程，三个暖Place样本和一个高度样本不证明普通FPS、KKWE等速或整体性能。

## R1源码协议与分源验收（0.2.0）

[研究基线](RESEARCH-BASELINE-2026-10-22.md)和[D-01](RENDER-BEHAVIOR.md)/[D-02](EDIT-SAVE-DEPENDENCIES.md)区分目标与实际状态。新批DTO与实施授权已冻结，整批源码/合同齐备后由根集中验证，不继续逐小改运行的历史节奏。

本批需有序手势/每stamp作者代、完整7B点/对象变换delta，以及最小化/resize/resume的呈现状态。研究整合时r4最小化早期出现drawable mismatch，后来cleanup取得rev3真实票据；两者按时间保留，不能据清理票据宣称整个生命周期已验证。

R1源码增加三项brush动作、完整Points/typed Dirty/Updated、`GET /v1/terrain`闭区间有界读取，以及帧/截图EnvironmentRevision；实际协议与预算见[接口](INTERFACES.md)和各owner types。GUI私有前态绑定不出现在HTTP协议中，外部仍显式CAS；失败/Noop/Replay不重复作者写入。原批CPU/race各90主72子通过、2个明确GPU条件跳过，实际GPU综合门通过；冷导入错误、夹具索引错误与后续修复按来源保留，不能统称首次全过或最终同来源全套重跑。

环境为实际源准备的Terrain/Unit两槽12:00固定快照、显式KKWEEditorD3D8配置及Fog=None，FogOfWar四行LUT/原SHD另域，W3I作者雾不写回。Capabilities冷统计供根确认真实支持域，耗时或日志不能替代命中/能力证明。Job/Receipt仍是UTC事件定位，端到端由外部单调观察记录含HTTP/轮询；PNG在窗口外。

105b7f9实际候选已冷打开Western，环境身份/首帧和窗口响应可用，真正Ctrl+Z/Y已用新job与匹配帧、PNG恢复证明。gui-r2四种API各3 stamp及单Undo、暖D06Z增删/变换与恢复已证；首次Flags=2是验收输入不符profile=6而正确拒绝。随后旧错误仍占标题是产品错误生命周期问题。两次真实GUI drag都只有1 stamp且Cancelled=true，不能称GUI连续多事件通过；raw未启用RIDEV_NOLEGACY，但现有证据未锁定那两次取消的具体消息。另有r1不明来源手势，不能擅归因用户或程序。gui-r2最小化时作者接纳无receipt符合暂停，恢复白屏且显式recover失败未通过；结束前Undo回rev28净零仍无匹配新呈现，不冒恢复成功。该进程正常退出exit0/crash0。以[分域汇总](../tmp/acceptance-0.2.0/gui-r2/r1-before-window-repair-summary.json)及其原件为准。

C c3eb892/B fc5964e窗口修复的[CPU](../tmp/verification/r1-window-repair-cpu-r0/summary.json)/[race](../tmp/verification/r1-window-repair-race-r0/summary.json)各53主27子通过，0失败、2个明确GPU条件跳过，源码保持。gui-r3真实drag按/移/放各1，worker接纳2 stamp且Cancelled=false，Ctrl+Z/Y及原D06Z旋转/Undo的PNG精确恢复；错误profile拒绝原Job保留，新成功及真实帧后当前标题清除旧错。最小化→作者rev7→恢复取得新token8662的completion＋present双门，LastError为空、无日志风暴。这些是根代表窗口证据，不等于所有窗口形状都已通过。

同候选[最大化失败](../tmp/acceptance-0.2.0/gui-r3/maximize-failed.json)保留：尺寸改变而Camera.Revision仍2，B拒绝同版本不同View，后继捕获报告drawable与视口不一致。后续8b782299把正尺寸与相机版本同锁递增，但[gui-r4多次观察](../tmp/acceptance-0.2.0/gui-r4/maximize-camera-churn.json)显示View稳定1707×869时Camera仍逐帧增加到34868、View/成功票据依次落后，捕获等待30秒超时。旧presentation错误token1137/camera2没有被严格当前身份票据取代；[还原原尺寸](../tmp/acceptance-0.2.0/gui-r4/restore-normal-states.json)后相机39320连续三次稳定、LastError自然清空，作者始终rev1/dirty=false。实例最终正常exit0/crash0，见[分域汇总](../tmp/acceptance-0.2.0/gui-r4/window-resize-summary.json)，不能称最大化通过。

静态源码已确认宿主在Tick后按FW持按状态调用零增量Navigate，后者仍重算环绕并无条件SetCamera＋1；该缺口与Camera领先View一代吻合，但旧进程未采到实际HID持按值，不将非客户区或raw状态具体来源写成已证。最终33e03439在宿主及Navigate两层抑制零位移，同值SetCamera幂等；真实参数/尺寸改变仍递增，溢出仍拒绝。尺寸只由owner帧发布框架drawable。B身份保护、currentRenderError及未知Token0分类未改：相机稳定后只有匹配当前身份、尺寸和真实双门的新票据能将非致命帧错降为历史。相关[CPU](../tmp/verification/r1-navigation-cpu-r0/summary.json)/[race](../tmp/verification/r1-navigation-race-r0/summary.json)两包各17主35子通过、0失败/跳过，来源保持。

[最终窗口](../tmp/acceptance-0.2.0/gui-r5/window-navigation-summary.json)已证最大化Camera3/1707×869六次稳定、还原Camera4的PNG与原基线相同、真实browse拖动Camera5停止稳定和API复位Camera6图像相同；作者相机验收期间净0。之后两项净编辑各有真实新帧，GUI SaveAs到新副本、[独立审计](../tmp/acceptance-0.2.0/gui-r5/save-audit.json)和[新PID重开](../tmp/acceptance-0.2.0/reopen-r0/reopen-summary.json)已完成，两个最终实例均exit0/crash0。旧矩阵按来源沿用，不宣称在最终HEAD全套重跑；详[完整范围/保护/旧实例保留](ACCEPTANCE-0.2.0.md)。

完整动态模块的SimulationTick/StateRevision/ResourceGeneration等仍属后续路线；当前作者加环境revision不能证明动态动画/水/昼夜已消费。原生同端点对照仍需真实运行身份与图像/状态，静态研究和V3本机窗口不相互冒充；不扩无关测试或FPS。
