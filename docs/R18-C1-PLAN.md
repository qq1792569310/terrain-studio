# R18 C-1：V3正向高度保暖WPM兼容行为（0.17.2）

2026-10-27。本计划的[0.17.2有限验收](ACCEPTANCE-0.17.2.md)结果保留：[最终核对](../tmp/r18-c1-root/coordination-r0/final-verification-r0.json)ready，CPU按27＋2归并29主45子、race首次29主45子、四图／两Save／新PID冷读通过。计划＋实现检查点ef07aec、修复＋验收检查点e4e8dad；实际EXE仍为EF07加当时三dirty。现按[R19事实纠错](R19-CALLBACK-DOMAIN-REVIEW.md)将本阶段限定为V3正向高度保暖WPM兼容行为，撤回原history调用内terrain layer0差异的已证解释；原生layer0等价未证，不更改已封工具／输入／gold或运行结果。

## 依据、规则与边界

- 已封高度工具mode3／松弛为`0x0103`，纹理mode4为`0x0104`；`0x0103 & 0x8014=0`、`0x0104 & 0x8014=4`的算式保留。但其非零门后把CT523指针载入ECX，具名消费者是manager对象入口54A7D0→54A650，不能单凭门推出地形层0策略。0.17.2实际抑制V3正向高度的即时terrain重算及延迟新增`0x0008`，属于已验兼容行为；`0x0008`是比特3，与原`0x0100`比特8分开。
- 根和A按用户新授权有限复核已有汇编附件：off_782560的两个33B回放入口607D40／607D70均push`0x8000`，经608B70→608AC0归一为`0x8100`，命中`0x8014`。采用[有效回放复核r1](../tmp/r18-current-audit/root-coordination/session-r0/attached-history-review-r1.json)，不采用有布尔笔误的r0。C消费根／A复核记录，本轮没有重新采集原软件或读取原PE。
- **本阶段只调整V3正向高度兼容策略。Undo／Redo保完整Build和真实M后的寻路刷新，不恢复旧WPM快照。** 回放在调用内进入54A7D0是已封调用事实，54A650实际直接域为对象桶／条件虚回调，不证明原terrain layer0调用内刷新；此前“原即时层0／V3延M”的差异推论及R19层0施工依据已撤回。原候选的纯height Undo保P0、私有history意图、Trace和预算扩展继续撤下。
- raw `Edit.Height`与五高度工具采用一致的V3正向兼容决策，不声称原机有同名API。保五工具、水域／135限高、alias、normal／known-mask、随机、对象事件和已有合法dirty；不能以只接纳低14净差或只留干陆缩范围。
- 用户交付的既有报告及规则附带汇编可按需要只读复核，记录本轮实际范围；这是许可而非每条规则必经前置。原软件一手新采由用户取得，已取消的隔离／自建D3D8／driver预检不恢复。B-1只保[本轮Game-only源审](../tmp/r18-b1-c-r0/audit.md)的域别和未实施状态，不扩大用户取证请求，也不阻塞已有明确规则的有限维修。

细化依据：[A最终接口](../tmp/r18-c1-a-r0/proposal.md)、[B下游合同](../tmp/r18-c1-b-r0/proposal.md)、[C冷绑定／保存审计](../tmp/r18-c1-c-r0/audit.md)与[C工具合同修订](../tmp/r18-c1-c-r0/proposal-r1.md)。旧审计／提案保形成时事实，冲突处以本计划和根最终冻结为准。

## 实施接口

| owner／位置 | 有限改动与不变量 |
|---|---|
| A／`terrain_plan.go` | 保`planTerrain`为false包装；新增私有`planTerrainWithHeightAuthor(..., heightAuthor bool)`，只把受信正向事实传给局部Work。不新增TerrainPlan或history持有字段，不因标记改变即时Kind。 |
| A／`brush.go`、`edit.go` | 私有`isForwardHeightTool`仅Raise／Lower／Plateau／Noise／Smooth为true；只在Stamp及实际raw Height正向规划传递。End、Cancelled、HistorySource、historyEntry、Undo／Redo原样。混合Placement仍按真实事件处理。 |
| A／`pathing.go` | 保`planPathingWork`默认false包装，新增`planPathingWorkWithHeightAuthor`；true只抑制本次正向height的terrain重算和touched，不抹对象／special／其它真实Work。raw正向可用既有`planPathingMode(..., nil, true)`。 |
| A／`cliff/topology.go` | Work新增`HeightAuthor bool`作为受信来源，非原mode或客户端授权。只有相应正向高度分支新增必要`0x0003`而不新增`0x0008／0x8000`；History／Water／Ramp／失败及真实其它Work走原分支，已有Dirty继续OR保留。 |
| B／render合同 | 生产渲染零改动。新增一个CPU合同，覆盖真实Plan、scope就绪、geometry／PN推进、最近实际WPM键保持、旧flight和维护前后同Doc恢复。既有合法pending仍应真执行，正文相同不强求内容键改变。 |
| C／app合同 | 仅版本生产改动。两个既有主补实际7B／DirtyPathing桥与完整同revision尾恢复断言，保同Doc暖pathing、执行键和完整typed计划；不新增端点或生产getter。 |

不改冷`BindPathingRules`、`save.go`、调度消费者、恢复生产、frame／Scope／receipt强门、渲染ABI或shader。不新增历史字段、Source枚举、Trace域或预算项；沿真实布局和既有封键／失败原子性。

## 精确tracked白名单：25路径

A为10路径：

```text
internal/editdoc/terrain_plan.go
internal/editdoc/edit.go
internal/editdoc/brush.go
internal/editdoc/pathing.go
internal/war3/cliff/topology.go
internal/editdoc/pathing_test.go
internal/editdoc/noise_save_test.go
internal/editdoc/save_test.go
internal/editdoc/height_pathing_native_test.go
internal/war3/cliff/height_pathing_schedule_test.go
```

B为3路径：

```text
internal/render/terrain_schedule_test.go
scripts/build.ps1
build/windows/version.rc
```

C为12路径：

```text
internal/app/types.go
internal/app/terrain_changes_test.go
internal/app/topology_recovery_test.go
docs/R18-C1-PLAN.md
docs/ACCEPTANCE-0.17.2.md
AGENTS.md
README.md
docs/CONSTRUCTION-PLAN.md
docs/PROTOCOL-AND-EVIDENCE.md
docs/RENDER-BEHAVIOR.md
docs/INTERFACES.md
docs/EDIT-SAVE-DEPENDENCIES.md
```

根实际集中门通过后已新增[0.17.2正式报告](ACCEPTANCE-0.17.2.md)，当前有限已验更新为0.17.2；保R16／A-1历史和真实构建来源，修复＋验收随本报告同一检查点保存，具体提交见Git日志。`pathing_save_test.go`、`r6_height_pathing_test.go`及`terrain_history_source_test.go`本批只读，撤销旧候选可改权限；前两者在回放后的touched正控继续有效。

## 精确集中CPU／race：4包29主

7新／22直接旧，不使用前缀、整包全量或旧R16大集合。子项由实际运行记录，不预填通过数。`./internal/editdoc`为21主：

```text
TestR18HeightPathingPreservesWarmTerrainAcrossThresholds
TestR18HeightForwardAndReplayMaskDomains
TestR18HeightPathingPendingScheduleAndFailureAtomicity
TestR18HeightPathingWarmSaveAndReopenPolicy
TestR2PathingBindingAndColdInputOwnership
TestR12NoiseSaveWholeGridAndUnknownMembers
TestResidentSaveBusyReadersAndCheckpoint
TestR2PathingSaveTouchedCheckpointAndSecondSave
TestR2PathingArchiveWholeGridPreservesUnknown
TestR6DryCliffRampHeightPathingHotReference
TestR2PathingLocalCOWReadsAndFailure
TestR2FootprintOrderedHistoryAndSticky31
TestR2PathingSaveFailureAndStickyAuthorNetZero
TestR11TerrainScheduleColdScopeOrderAndPNStages
TestR13WaterLimitsAllHeightToolsIndependentReference
TestR13WaterLimitsNativeFloorsHistoryAndRejection
TestR14WaterThreeCachesStagesAndNativeReference
TestR14WaterHistoryThenDeferredHeightNativeMaintenance
TestR14NativeNormalMaintenancePreservesAuthorAndOldRoots
TestR14CliffWaterRepairWetMinimumAnd135
TestR2TextureFullChunkTailAndPaletteGate
```

`./internal/war3/cliff`为4主：

```text
TestR18HeightOriginSchedulesGeometryWithoutNewPathing
TestR18HeightOriginPreservesExistingPathingAndBuild
TestR11RampPaletteEpochAndDeferredFallbackReference
TestR14ScheduleWaterShoreSelectorsKeepNativeCallDomains
```

`./internal/render`为2主：

```text
TestR18HeightPathingScopeRecoveryAndOldFlight
TestR11TerrainRampCheckpointPaletteAndScheduleTail
```

`./internal/app`为2主：

```text
TestR6ControllerTerrainKindsMapActualSevenByteProof
TestR10ControllerTopologyRecoveryKeepsMixedSameRevisionTail
```

A四层／两组计数合同独立核deep阈值7936→7937及水面8192→8193等精确标量源，五工具与合法水域、混合对象、旧pending8／8000、失败／重试、touched前态与保存分别覆盖。上述+1 raw只作CPU阈值判别，不能替代HTTP可见高度差。历史在真实M后按当时作者刷新，不能把M前旧值写成原规则。

## 临时工具、输入与评审窗口

只为V3验收制输入，不是原机取证工具。C精确工具写集如下；开发owner不执行或生成输入，由根按冻结集中执行：

| 新目录 | 文件 |
|---|---|
| `tmp/r18-c1-c-fixture-r0/` | `main.go`、`schema.go`、`sources.go`、`binary.go`、`generate.go`、`reference.go`、`audit.go`、`spec.json`、`README.md`、`check-static.py`、`ready-r0.json` |
| `tmp/r18-c1-c-http-r0/` | `run.py`、`README.md`、`check-static.py`、`ready-r0.json` |
| `tmp/r18-c1-c-process-r0/` | `launch-http.ps1`、`stop-http.ps1`、`process-identity.ps1`、`clock-window.ps1`、`README.md` |

A在`tmp/r18-c1-a-r0/`独立评审`review-c-reference.md`和`review-c-gold.json`，canonical维修后另存`review-c-reference-r2.md`与`review-c-gold-r1.json`，旧评审保留，不造第二套生成器。B新`tmp/r18-c1-b-r0/run-related.ps1`只含compile／cpu／race及适用静态记录。C方案／文档静态记录在`tmp/r18-c1-c-r0/`；根实际执行记录新建于`tmp/r18-c1-root/<RunName>/`，进程另存自己的launch／stop记录。

工具EXE仅`bin/0.17.2/tools/<BuildRun>/`，产品仅`bin/0.17.2/<实际HEAD>/<BuildRun>/`，输入仅`bin/0.17.2/acceptance/<InputRun>/`，四PNG及S0／S1仅`bin/0.17.2/acceptance/<HTTPRun>/`。全部CreateNew，旧产物不覆盖；不读config、不计算文件hash、不外写。进程沿真实handle／PID／创建FILETIME／image／Windows与服务session／EXE大小mtime核身份，不按PID单独补清理；受控Stop不冒正常GUI Close或device-loss。

### 独立输入和闭合格式

来源只用项目内已封14／17素材和明确登记原文字节；不再读取客户端重取资料。MPQ工具可复用容器／必要SLK格式层，独立参考不能调用editdoc／cliff／water／render／sceneimport产品核生成gold。旧素材中的历史hash只保历史，不用作新守卫。

`Schema=1`、`Version=0.17.2`；Kind固定为`r18-c1-v3-input`／`r18-c1-v3-gold`／`r18-c1-v3-audit`。`FileFact={path,bytes,mtimeNS}`，纳秒按整数，Windows路径大小写等价；拒重复键、非有限数、越界／不完整数组和未知动作。spec明确SourceMatrix、Map、HeightBrush、TextureBrush、Camera、PlaybackSetup、RuntimeInitial、DiskOriginal、Stages、HistoryReplay、SaveContracts、VisualWitness。输入完整289×7、64×64四层／两套五位计数、selector3、原WPM 16B头与D0正文分别保存，不能从D0推四层残差。

生成fixture固定顶层为`Schema,Version,Kind,SourceFacts,OriginalArchive,MapFile,ProjectionFiles,Camera,PlaybackSetup,Actions,Captures,SaveContracts,ColdContract,VisualWitness,Limitations`；每投影为`{Name,File,BodyBase64,Value}`，含完整作者、runtime／counts、Touched／Diff／Saved和预期成员。原包、全成员及投影生成原文均直接bytes封存。WPM键只核事前因果关系，不把运行基线数值回填成cell gold，也不要求真实重算而正文相同时键必变。

固定评审窗口：**C参考完整语法静态→A先审来源矩阵／规则／量化／四层counts／视觉计算→根只生成输入（不启动产品）→A核全部生成gold及见证→根冻原包／投影／工具事实→才运行被测作者。** 生成失败或证据不足就保留失败、先修合同，不用V3 got补金值。

### 已选合法HTTP场景

一份17×17点、64×64 WPM场景，Offset为[-1024,-1024]，无普通DOO／special／footprint。沿项目R14已封LSha行：`height=-0.7`按f32×128为`-89.5999984741211`，DeepLevelPathing=64；Ldrt／Lgrs的build／walk／fly均1。完整正常水纹理与DNC保留，不用白色／Unshaded替代。spec显式派生Water.slk三shorevar为0，走既有complete／zero-variants门：**这是本项目受控场景值，不是stock原值或新增原生结论**，不改产品能力门。

初始layer2、rawGround8128即-16；WaterFlag置位，rawWater8512即80，加原类型偏移后水面约-9.6。一次`raise`、size5、circle、中心(8,8)／World[0,0]单stamp，中心实际公式步长`5×6.400000095367432`，量化raw8256即16，形成32世界单位隆起并跨水面。135保true，本点-64地板不夹该变化；高度／坡度规则采用已封合法场景值，不关闭限制。完整外围余弦衰减、量化、normal、分类、P1≠P0差集和非轴向固定相机的可见ROI须由独立参考生成、A复核后冻结，不能仅凭中心算式声称整图已验。

原WPM记D0，与初始运行P0独立定义。冷绑定先完整冷建运行四层，再记录磁盘saved／diff，touched初始false；不能把任意D0残差当原机运行态。首次相机bootstrap亦须在**真正Scope Ready后**核仍false：`cliff/schedule.go`的ColdChunkOrder先为Flags&2==0的可见块Build并清Dirty，再执行后段dirty8／resident8000检查；不能只看到冷Dirty8000就误判已touch，也不能运行时清零touched来凑S0写集。冻结相机与完整初始维护后不留其它pathing原因。

### HTTP固定时序与四张图

所有地形作者只走既有HTTP／MCP队列，四图均1280×780。setup只用既有`Playback.Paused=true`和实际ExpectedSimulationRevision冻结正常水时钟，不设伪Timeline／GlobalElapsed／seed。无动态模型／岸浪源；DNC及水相位仍保实际暖状态。

| 顺序 | 作者／维护及独立期望 | 图／保存 |
|---|---|---|
| H0 | 真正新PID首Open，固定相机／pause，等scope Ready；全初始7B／P0、touched=false、无额外pending。 | H0基线PNG |
| H | 一次合法height Begin→单Stamp→End；真实高度和PN／bounds刷新、scope Ready。HTTP核完整selector3仍P0、touched=false；四层／counts和最近执行键保持另由A／B直接CPU合同核。 | H PNG；根对照H0核实际隆起／明暗与投影变化，跨水面另由源规则／作者／WPM数值证明，不能只靠hash／revision证明新几何。 |
| HR | 同Doc真实recover，完整typed tail／暖根／P0与相位保持，不重新冷Bind。 | HR PNG；事前无动态且已pause域下H／HR正文直接bytes相等，身份／sample仍各自新帧。 |
| S0 | 在任何Undo前SaveAs，受控特殊尾canonical，无其它作者修改。 | Written恰`[war3map.w3e]`；W3E=H1，WPM仍D0，完整其它成员保持。 |
| T | 一次真实净texture单stamp，Ldrt→Lgrs／固定Variation，命中0x104；两材质同寻路属性以隔离新高度刷新。真维护后全T1／P1，touched=true。 | T PNG；P1≠P0的独立差集必须匹配。 |
| S1 | 保存当前T1／P1，touched单调性保留。 | Written恰`[war3map.w3e,war3map.wpm]`，全成员独立审计。 |
| 后置历史 | S1后Undo texture→Undo height→Redo height→Redo texture；各步按当前旧／新作者经真实M刷新，HTTP核独立全7B／selector3期望和新帧receipt，PathingChunks／执行键关系由A／B直接CPU合同核。 | 不新增PNG／Save；V3 Undo同正文也需证真执行，不要求保持旧快照，不从原对象通知推出terrain layer0时序。 |
| 冷S0 | main严格Stop，同EXE真正新PID第一次Open S0；H1、按当前V3冷规则独立生成的PC、touched=false，磁盘D0保持。 | Save0／PNG0，终态后严格Stop；PC与P0／D0分域，不冒KKWE冷加载原证。 |

每图和每作者终态必须绑定本Doc／revision／camera／environment／simulation、真实scene／token／view、sample／submission／device／flight及完成／Present时间；不把202、CPU提交或旧图当新帧。HTTP只核其实际公开的完整selector3／Touched／Scope／Order和强receipt；四层counts、逐chunk ExecutedWPMKey及PathingChunks由A／B直接CPU合同核，不新增端点或虚构公开字段。PNG落盘与服务body直接bytes核。H0→H由根逐图查看并核事前几何投影／ROI，H／HR相等不能临场因失败取消；任何场景静态性例外须输入生成冻结前解决。

独立归档审计核完整成员集、512B前缀、W3E头与全7B、WPM头／正文、普通DOO／特殊尾及其它成员／未写metadata。MPQ容器可复用，不声称第二套独立解码器；已写attributes checksum只核布局，不声称CRC／MD5独立有效性。

### 首次Open后的canonical输入资格维修

根首次HTTP-main-r0仅Open失败，0作者／0PNG／Save0，PID22312已严格身份受控停止。22B未知尾由C编码器自行追加`R18-C1-preserve-tail\x00\xff`，不是R14或用户原数据。按[最小维修冻结](../tmp/r18-c1-root/coordination-r0/canonical-repair-freeze-r0.json)，只修新受控W3E配方为具名canonical v11／7B：2ground＋1cliff、49B头＋2023B点＝2072B／严格EOF0；原包、投影与S0／S1的独立格式门均拒任何多余尾。R14源及其它opaque成员原文、r0／r1失败输入和gold不覆盖，不在原图删除未知数据，不扩大生产未知W3E支持。

既有SourceMatrix.R17Contract的MapFile／全文／W3E成员和InitialPoints提供合法1ground／45B头／2068B／EOF0格式来源，并登记该项目内原包SourceFact；不换R14整图基包，不改schema／spec／数值参考／HTTP／生产或测试。49点、832格、7.4185904059px和ROI[520,286,760,494]等全部保持。上述是形成时维修步骤，现已完成[A资格源审r2](../tmp/r18-c1-a-r0/review-c-reference-r2.md)→根新toolbuild-r2／input-r2→[A完整11阶段对等和EOF复审](../tmp/r18-c1-a-r0/review-c-gold-r1.json)→[输入冻结r1](../tmp/r18-c1-root/coordination-r0/input-freeze-r1.json)及[HTTP冻结r2](../tmp/r18-c1-root/coordination-r0/http-freeze-r2.json)。最终main-r2及真正新PID cold-r0均通过，见[正式报告](ACCEPTANCE-0.17.2.md)；不是由静态EOF预推Cold通过，未因输入资格维修重跑CPU／race或重建EXE。

## 根集中命令与交付合同（已执行结果另见正式报告）

以下保形成时固定CLI合同，占位参数必须替换为实核绝对路径／事实，不是可冒领的执行记录；本批实际目录、结果及维修历史以[正式报告](ACCEPTANCE-0.17.2.md)为准：

```text
pwsh -NoProfile -File tmp/r18-c1-b-r0/run-related.ps1 -Mode compile -RunName NAME -RecordDirectory ABS_NEW_TMP -ExpectedSourceSHA COMMIT
pwsh -NoProfile -File tmp/r18-c1-b-r0/run-related.ps1 -Mode cpu -RunName NAME -RecordDirectory ABS_NEW_TMP -ExpectedSourceSHA COMMIT
pwsh -NoProfile -File tmp/r18-c1-b-r0/run-related.ps1 -Mode race -RunName NAME -RecordDirectory ABS_NEW_TMP -ExpectedSourceSHA COMMIT
go build -trimpath -o ABS_NEW_BIN_TOOL ./tmp/r18-c1-c-fixture-r0
ABS_NEW_BIN_TOOL generate --project ABS_PROJECT --spec ABS_SPEC --out ABS_NEW_BIN_INPUT --report ABS_NEW_TMP_REPORT
ABS_NEW_BIN_TOOL audit-original --project ABS_PROJECT --fixture ABS_FIXTURE --report ABS_NEW_TMP_REPORT
ABS_NEW_BIN_TOOL audit-save --project ABS_PROJECT --fixture ABS_FIXTURE --saved ABS_SAVED --stage S0_OR_S1 --report ABS_NEW_TMP_REPORT
python -B tmp/r18-c1-c-http-r0/run.py --mode main --launch ABS_LAUNCH --fixture ABS_FIXTURE --fixture-bytes N --fixture-mtime-ns N --audit-tool ABS_BIN_TOOL --run-name NAME --report-dir ABS_NEW_TMP
python -B tmp/r18-c1-c-http-r0/run.py --mode cold --previous ABS_MAIN_RESULT --launch ABS_NEW_PID_LAUNCH --fixture ABS_FIXTURE --fixture-bytes N --fixture-mtime-ns N --audit-tool ABS_BIN_TOOL --run-name NAME --report-dir ABS_NEW_TMP
```

compile只逐四包`go test -c`，不执行；CPU／race固定上述29主，显式`TERRAIN_V3_GPU_TEST=0`、零skip、退出和双侧DATA RACE守卫。新产品走既有build production，0.17.2应用／RC／CLI／PE一致。无独立GPU矩阵，不跑R16全量／普通FPS／GUI编辑；真实Vulkan呈现由HTTP四PNG和强receipt闭合。

进程工具保已验launch参数`-LaunchName -Executable -ExpectedBytes -ExpectedLastWriteTimeUtcTicks -GameDirectory -SourceRecord`，stop只认`-LaunchRecord -RecordName`；loopback根URL接受空path或`/`，其余scheme／host／port／userinfo／query／fragment仍严格。只启动本项目新构建V3，失败全保留，不自动换源、弱化门或按PID补杀。

A／B／C先完整实现与适用gofmt／Go parser、PowerShell／Python AST、JSON／本地链接和白名单静态后交READY；开发owner不穿插产品／类型／功能运行。根源审后集中编译、CPU／race、生成冻结、新EXE及HTTP／保存／冷开，失败完整修复后按影响集中复验。两检查点分别记录“计划＋实现”和“修复＋实际验收”；正式报告只写实际来源HEAD＋当时dirty和真实分批结果，后续提交不能冒构建来源。原机1:1、未证的原生terrain layer0消费者／副作用、全water／special／ramp回放、GUI／正常Close／device-loss及其它总目标保原边界；不保留已撤回的history即时层0施工待办。
