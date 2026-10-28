# R36 Game local标量cursor完整修复计划

执行阶段、实际版本和结果只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。本合同修复正式Game GEOA-alpha／KMTA的local旧hint；0.17.15是拟交付版本，不以本计划冒构建或验收通过。依据为[计划授予](../tmp/r36-local-scalar-cursor-20261028/root/plan-docs-grant-r0.json)、[根会合裁定](../tmp/r36-local-scalar-cursor-20261028/root/interface-decisions-r0.json)、[必要版本路径追加](../tmp/r36-local-scalar-cursor-20261028/root/version-path-addendum-r0.json)，详细分工见[A核心设计](../tmp/r36-local-scalar-cursor-20261028/a/local-cursor-design-r0.md)、[B渲染设计](../tmp/r36-local-scalar-cursor-20261028/b/render-validation-design-r0.md)、[C宿主设计](../tmp/r36-local-scalar-cursor-20261028/c/host-validation-design-r0.md)。

## 范围与来源

代码基线为eb7ad1848a71b49550eefe702ec8c762c75dcea2；R35纯维护保存为ec478dfc200114b1c5323453c2b650dd3ea9050b。实际0.17.14仍按[R34报告](ACCEPTANCE-0.17.14.md)的clean54ce4c664c05d9431a9c471b1d44b1109b557a2b来源使用。本轮新知是已接受非单调local键上的历史搜索差异，不将旧限定测试改记失败，也不改R34报告、已封计划、旧gold或失败原件。

已交77A940→789EB0(local)→789830消费旧left，当前gameScalarPair却每次无状态二分。源parser／BuildTrackWindows允许原顺序，故不能用排序、单调拒绝或缩小源键范围掩盖。R35九体及143B矩阵后端已收；[M+18实际节点cursor写者尚未交](../tmp/r35-native-vector-intake-20261028/root/user-cursor-gap-r0.json)，不重复索取，不是R36的共同前置。R36不完成R35 vec3或完整原生一致；scalar global、Legacy、节点／RGB／TXAN、FX数学与RNG均不改。

## 最小状态、reader与兼容

公开API、Info、ABI、ScalarDomain、FullKey／SharedKey／逻辑源／RuntimeSourceKey和格式准入全部保原。只在opaque State的每个私有geo／layer项内嵌left uint32，math.MaxUint32表示尚未建立local历史，不解释为原Game节点冷cursor。布局为raw float32、left uint32、原byte；预测每项12B、State头88B，实际sizeof／offset须集中验证。State不含F、clock、Definition、pub或before链；Result仍只引用next。

私有求值仅增加preF和候选left参数，精确签名按A设计：

```go
func (d *ClassicDefinition) gameScalar(t *classicTrack, time ClassicTime, preF bool, localLeft *uint32) (float32, bool)
func (d *ClassicDefinition) gameScalarPair(t *classicTrack, time ClassicTime, preF bool, localLeft *uint32) (a, b *TrackKey, ratio float32, count int, step bool)
```

正式Prepare对next候选项传其left地址；nil仅供旧私有无状态参考调用，不成为host执行入口。执行顺序固定如下：

1. 无compiled键不写raw／byte或hint；global分支完全保旧算法，不读写localLeft。共同无SEQS、window构造、源资格保持。
2. local count0不探键、不seed／清hint；raw仍F0默认1、F1 no-write。count1先将候选left设first，再按F决定raw是否写；F1 no-write不能丢hint更新。
3. count>1的F0从window.first开始；正常同window F1从旧hint开始，signed比较query与键时间。query小于旧键才退回first；否则只向后，末键直接返回，索引终界保原unsigned规则。
4. 先计算delta=query减首次选中键帧，再处理before-first的sequence.End fallback；不能用fallback后的键重算delta。接纳最终left，right按原窗口末尾回first。
5. signed32回绕、负den只补一次当前SEQS跨度、各整数分别落f32再除、den0 step、R34四mode逐f32叶和后级量化不改。

旧公开组合必须兼容：冷State首次PreF=true，或F1旧left不在当前window，count>1时仅该次用旧完整无状态pair输出并存最终left作为seed；后续同window才走native hint。不得新增error／panic。此为V3既有调用兼容，不冒原Game冷M+18或跨SEQ未清F语义；count0／1仍按上项，不因sentinel拒绝。

GEOA／KMTA都以局部value保raw／byte／left，搜索后即使raw no-write也回写next。KMTA不得以整项raw／visibility赋值覆盖新left。before不可变，失败不写旧State；同可见正文也必须提交新的nextState。

## 接纳、身份与真实计账

沿现host唯一owner：普通scalarObjects、mixed的真实publication前F和视觉时间、派生effectModel的原水local时基／选中序列。完整候选在effect_frame既有一次接纳点提交；此前失败回滚，此后B Prepare／GPU失败保已接纳bundle。pending／同Doc新Scene只pose=false／Freeze重封attempt，不再PrepareScalar、推进hint、F、时钟、Stand或随机。新Doc／新generation／换源按原事件冷建，same-source更新保应保历史。

BodyKey只含可见raw／byte与完整定义身份，不含left。不同history若当前正文相同，renderer可复用快照，host仍接纳nextState；不同正文必须更新Sample／snapshot／packet。原Time／Opacity／mixed PoseKey、source／generation／相机／attempt与旧flight门不松，不增renderer carry或新SourceKey。

StateBytes按实际sizeof与cap计；Visitor仍由host按allocation identity对State／Result共享next去重。新增工作上界为128×(1+G+L)+8×K，K是每个实际GEOA／KMTA绑定的local compiled keys长度之和，重复绑定重复计，不按pointer去重。最多两次扫描、每probe保守4工作单位；这是工程上界，不是原机指令数或耗时。所有乘加溢出在分配前拒绝，WorkspacePeakUpper保2048。预测5／5静态例State208B、Work1408；两条三键的1／1例State112B、Work432，均须实际核。冷＋next并存、旧bundle／flight真根仍计，不以缓存命中抵扣。

## 精确施工候选与职责

下表共15个跟踪路径：生产4、测试5、维护6；施工仅按[根整批授予](../tmp/r36-local-scalar-cursor-20261028/root/implementation-grant-r0.json)在对应owner白名单内执行。

| owner | 精确路径 | 限定改动 |
|---|---|---|
| A生产 | internal/war3/mdx/classic_scalar.go | 私有left、local reader、兼容seed、immutable更新及真实quote |
| A测试 | internal/war3/mdx/classic_scalar_cursor_r36_test.go | 新核心主8直接子 |
| A旧测试 | internal/war3/mdx/classic_scalar_r34_test.go | 仅真实预算与3处私有调用适配，原数值／行为断言不弱化 |
| B生产 | scripts/build.ps1；build/windows/version.rc | 同步0.17.15、版本化路径与原CLI／PE硬门 |
| B测试 | internal/render/model_scalar_cursor_r36_test.go；internal/render/model_scalar_cursor_r36_gpu_test.go | 真实消费者与唯一GPU；不改renderer生产Go或shader |
| C生产 | internal/app/types.go | 仅Version常量0.17.15；无其它host生产变更 |
| C测试 | internal/app/scalar_cursor_r36_test.go | 新宿主主4直接子；正式Game资源与真实消费者 |
| C维护 | 本计划；INTERFACES.md；RENDER-BEHAVIOR.md；EDIT-SAVE-DEPENDENCIES.md；CONSTRUCTION-PLAN.md仅顶部十字段；README.md仅R36入口 | 合同与唯一状态，不预写验收报告，R35入口保持 |

临时源码仅在tmp/r36-local-scalar-cursor-20261028各owner槽最小适配：A的cpu／gpu／http-expected-r0.json、input-r0的main／archive／authors／save.go及README；B的run-related-r0.ps1、selection-r0.json；C的http-r0下run.py、launch-http.ps1、stop-http.ps1、clock-window.ps1、process-identity.ps1。各自implementation-facts-r0.json记真实输入metadata和未执行项。期望与工具只在本轮新槽形成；实际generate／audit和产品功能留根集中执行，不覆盖旧原件。

## 固定集中验证门

类型四包；CPU与fresh race使用同一10主＝3新＋7旧，新增直接子16，旧子分母按实际terminal记录。CPU全部包执行deadline180秒，race600秒；每binary只用剩余时间，编译独立计时。逐包退出、精确main／直接子、零skip及raw DATA RACE全部核；不跑全仓／FW或旧GPU矩阵。

| 包 | 固定主名 |
|---|---|
| internal/war3/mdx | TestR36ClassicGameLocalScalarCursor；TestR34ClassicGameScalarExecution；TestR3ClassicTrackInterpolationReference |
| internal/render | TestR36LocalScalarHistoryFrameConsumersAndRecovery；TestR34GameScalarFrameConsumersAndRecovery；TestR4RendererSnapshotDependenciesAndRuntimeIdentity |
| internal/sceneimport | TestR34SceneImportScalarStrategyAndIdentity |
| internal/app | TestR36HostLocalScalarHistory；TestR34HostScalarOwnershipAndRecovery；TestR3ControllerPlaybackNoopAndControlFingerprint |

新增直接子字面固定：

- A8：geoa_local_history_and_pref_reset；kmta_local_history_and_no_write_cursor；empty_single_and_missing_history；fallback_delta_and_modes_preserved；cold_pref_and_cross_window_compatibility_seed；visible_body_does_not_erase_hidden_hint；immutable_quotes_and_linear_work；global_legacy_and_publication_boundaries。
- B4：ordinary_history_body_and_snapshot_reuse；derived_and_mixed_history_binding；failed_candidate_old_flight_and_warm_rebind；unchanged_source_keys_and_strict_result_guards。
- C4：ordinary_loop_seek_controls_and_readout；mixed_and_derived_history_consumers；candidate_failure_budget_and_accepted_retry；warm_lifecycle_cold_and_save_boundary。

C四子须经现publishEffects／共同pub／派生Time到真实readonly消费者，核loop保F、真seek／noop、同源作者事件、预算失败、接纳后pending重送、旧根及暖／冷保存边界；不靠私有setter或手造Result证明产品接线。sceneimport既有主保正式源和身份，核心接口及C能力不足才先报根，不扩大生产白名单。

唯一GPU主TestR36LocalScalarHistoryGPU，0子、512²、1scene／1copy／1PNG、162控点、分量容差0，执行180秒、编译另记。两对象共享同Definition／Asset，最终Sequence0／Frame500／Global1000相同；一条真冷F0，另一条承接真实Prepare的0→1500→500历史。local mode0键帧[0,1000,0]，GEOA[0.5,0.75,1]、KMTA[0.04,0.02,1/64]；候选combined4／3，经现黑Filter5／AlphaRef4得到黑A4与绿底。核q24两项、q20空、两model＋四ground共6run、S24／D0、原UV24／default0、实际D16／completion／flight／Present和PNG。正式raw、字节、投影安全边距与RGBA由A获整批授予后独立冻结，根执行前源审，不从got回填。

## 公开历史、暖恢复与保存冷开

复用[R34主wrapper](../tmp/r34-game-scalar-20261028/root/run-http-r0.ps1)、[C驱动](../tmp/r34-game-scalar-20261028/c/http-r0/run.py)和[A四侧车](../tmp/r34-game-scalar-20261028/a/input-r0/README.md)，只适配本轮新槽与独立输入。原图只读，原正文／8作者／DOO尾保护；正式成员数、raw字节、全投影及保存全文在执行前冻结，不沿用旧成功或预填旧成员数。

1. 正式普通local资源用循环SEQ[0,2000]、原顺序键[0,1000,0]。真正seek0并pause，若当前同帧no-op先真正seek另一合法帧再回0。每次核CAS、Noop=false和新帧；不抢拍唯一F0瞬间。
2. 仅解除pause，speed1；不再发对象Frame／Sequence或global控制。读取实际Scalar.Result.Time，先观测跨1000，再自然loop至[500,1000)仅pause；不得终值seek伪造history。slot2.time0跨正常loop保持，不依跳过低帧。控制延迟越窗则保同历史等下一圈，有界失败保原。
3. 暂停T与事前slot2值／BodyKey稳定；保三路实际source、preF和readonly结果。mixed PoseKey含LastPoseStamp，不强求不同新pose字面相等。capture前后冻结观察包围同Doc／rev／sim／scene的新Receipt／Present及服务／文件PNG，不冒逐对象DTO与PNG恰同SampleSerial。
4. 原height四态完整289×7B、后继M／Scope与4096 WPM、Undo／Redo、实际局部维护及同Doc新Scene暖恢复均须实际通过。未新建实例保history，新建shore按原construct／Stand冷建，不预言进程seed或改FX/RNG。
5. 主Save1后独立全成员审计，核真实写集、W3E／WPM全文及DOO原样；StrictStop后同EXE真正新PID打开保存副本，新Doc／Save0。真正seek同T，必要时经另一合法帧避免no-op，F0重选slot0；冷端第二PNG及严格Stop均需实际完成。运行hint／F／State不写包或作者history，原路径／身份守卫不松。

自然loop历史是产品门，受控GPU不是其替代。PNG不是原Game配对像素；受控Stop不是GUI Close／device-loss验收。完整渲染一致、R35未闭节点cache和KKWE真实编辑仍按独立范围推进。

## 复用成本、来源与收口

[B成本依据](../tmp/r36-local-scalar-cursor-20261028/b/render-validation-design-r0.md#6-runner与复用成本)引用R34 clean54ce旧实测：CPU编译8.0799977s／执行5.8790255s，race编译47.0484085s／执行13.1436584s，唯一GPU编译2.5106282s／执行2.5499406s。它们只作复用成本参考，不是R36预计或实际通过，GPU进程时间不称纯硬件时间。沿现短链最小适配，无收益依据不建聚合框架；不以人工估计当本轮运行成本。

tmp本轮32MiB，根集中原始日志另依许可；EXE／test.exe／work／PNG统一bin/0.17.15全新槽。收口只按本轮明确清单精确清理test.exe与空work，不递归、不碰旧轮次、失败原件、正式工具／运行资源／PNG／gold或引用材料。

整批施工按根授予与[实际工具环境](../tmp/r36-local-scalar-cursor-20261028/root/tool-environment-r0/summary.json)执行，Go／gofmt实际核TEST_TELEMETRY_DIR对应目录及off；owner仅格式与语法自检，不编译或跑功能。完整实现及实际源由根串行保存，之后才集中编译／CPU／race／GPU／产品与HTTP；记录命令、库存、dirty／clean来源、失败和纠正，不用文档保存替换真实构建源。禁止配置及其元信息、文件hash、第三方、原软件／PE／IDA／客户端新取证、push／tag或改写历史，不派生／换模型。
