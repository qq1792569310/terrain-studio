# R79：PREM一代粒子（每粒子一个子模型实例）

2026-11-01。起点4fd30cd（R77实现检查点），分支codex/r79-prem；版本由根统一升，本文件不填构建来源。覆盖全面第一、视觉大差不差第二：带PREM的doodad、单位、附件child、岸浪模型都能发射并画出粒子子模型。计划与实现同一检查点保存，尚待根集中验收（race、产品构建、HTTP新帧／PNG），不冒已画。

合并基线：R79检查点b95456a以`cherry-pick --no-commit`并到MAIN 21956b2（4fd30cd＋R77验收文档＋R78对象影子／ubersplat＋R80局部灯），分支codex/r79-merge。两边功能并列保留：`compileNodePoseRoots`根参数为attachment、PREM、light三组，needed键依次追加；R80的`withLights`门控照旧；`GameModelDefinitions`同有Lights与PREM，`consumerBytes`为6槽（[4]=Lights、[5]=PREM）；“附带消费者未实现”条件同用`d.PREM && prem == nil`与`d.LocalLights && lights == nil`；`ModelAsset`、canonical、目录hash、预算与body cache中局部灯项在PREM项前。合并另把PREM活粒子子实例纳入`localLightSampleQuote`。

## 1. 范围

mdx编译PREM定义（七轨、静态值、模型路径、节点标志），并把发射节点并入共同NodePose needed域；sceneimport冷载粒子子模型闭包；app每发射器CPU模拟出生／运动／死亡，每个活粒子作为子模型实例沿现DerivedModels提交主网格。不新增shader、GPU矩阵、DerivedModelFrame字段或Save writer。

## 2. 原生证据（只读）

- [374 PREM运行时全链](../../../war3dll/work37_native_vs_kaiju_render/docs/374-PREM一代粒子运行时全链契约.md)：自由列表池＋每粒子一个模型实例；容量`(uint)(Rate×1.15×LifeSpan)`；kill只清life、实例随槽复用；swap-with-last。
- 原始转储[prem-gen1-particle-chain](../../../war3dll/work37_native_vs_kaiju_render/evidence/r72/prem-gen1-particle-chain.txt)：`sub_6F1985F0`起始龄实为`rand01×dt`（形参a3），374正文“×LifeSpan”以转储为准；物理`sub_6F198980`重力只作用Z、先位置后速度。
- [377 PREM叶子](../../../war3dll/work37_native_vs_kaiju_render/docs/377-R73-PREM叶子-局部灯sqrt-LITE读口-DNC置钟.md) A组：七轨→104B emitter字段；门1=`KPEV>0`；粒子变换`T(位置)·R(+Z,0)·S(+0x20)`，无自身朝向。
- [378 真驱动](../../../war3dll/work37_native_vs_kaiju_render/docs/378-R74-PREM真驱动与CAnimEmitter负结论.md) §1：`sub_6F19A2F0`以帧更新形参dt驱动PREM／PRE2各表；PREM无死亡剔除尾表。
- [390 五组提交](../../../war3dll/work37_native_vs_kaiju_render/docs/390-R86-模型五组提交顺序与粒子丝带即时绘制.md) §1／§6：PREM无独立几何提交，粒子子模型走普通模型管线（组1 40B子记录递归），位于父对象后、PRE2／RIBB前。
- [87 三类粒子分家](../../../war3dll/work37_native_vs_kaiju_render/docs/87-三类粒子对象分家.md)：case4=一代（128B槽、40B粒子）与丝带／PRE2分属不同对象。
- V2参考（最低优先级）：`terrain-studio-kaiju-v2/internal/nativerender/v2_prem.go`、`native_legacy_effects.go`的两角展开。
- 真实1.27客户端只读扫描（临时测试，已删）：31个PREM父、82槽；标志为0x9000或0x11000，路径全是`SharedModels\*.MDL`；14种子模型均为纯GEOS（1–3个geoset、Stand／Stand 2，rarity 0），七轨只出现KPEV。

## 3. V3政策裁决

| # | 裁决 | 依据／状态 |
|---|---|---|
| P1 | 按Path扩展名分派：`.mdl/.mdx`冷载模型；`.blp/.tga`或空路径具名“PREM粒子子模型未就绪”不画。不以EmitterUsesTGA位丢粒子 | 真实ReviveDemon／PoisonStingMissile标0x11000却引用.MDL；V3政策，待原生证（缺证1、3） |
| P2 | 子模型须有GEOS且无PRE2／RIBB，否则具名不画；子模型自身ATCH／PREM不展开。子模型带LITE不排除：粒子派生帧在`sampleLocalLights`前已并入derived，按R80同时作光源与受光者；超过4096盏由render层截断 | 真实子模型全为纯GEOS；V3首版政策 |
| P3 | 两角沿V2对称展开：纬=Latitude×(2u−1)作极角、经=Longitude×(2u−1)作方位角，本地初速`(cos经·sin纬, sin经·sin纬, cos纬)×Speed`，经节点矩阵整点变换后减出生点 | sin/cos组合与随机先后取1985F0；实参算式待原生证（缺证1） |
| P4 | 起始龄=`rand01×dt`，≥LifeSpan归0；life=LifeSpan−起始龄；出生时按起始龄预积分，随后同帧活跃循环再步进一次dt | 原转储1985F0／1991A0 |
| P5 | 随机走kkwerand共享事务，Next15/32768为[0,1)；每次出生依次起始龄→纬→经→序列阈→序列挑选（≤5词）；事务只在首个出生时开启，于publishEffects唯一接纳点提交，失败Abort | 原生为另一共享RNG（unk_6FBE3F74），不冒逐位锁步 |
| P6 | 粒子缩放取1；子实例World=T(粒子位置)，无自身朝向 | 原+0x20写者未定；待原生证（缺证2） |
| P7 | 门2（em+0x0C）恒真；门1取KPEV>0；KPEV=0只停新发射，已活粒子继续老化 | 门2写者未定；待原生证（缺证2） |
| P8 | dt沿`PRE2PublishDelta`：同文档整数毫秒时基，首帧／暂停／冻结为0，恢复不追补；负值归0 | 原生同帧形参dt驱动四表 |
| P9 | 容量=max(历史值, min(原容量式, 1024))；槽按需物化（未出生不建实例），出生先取空闲栈顶再新槽；原池满时累加器保留；每Doc活粒子≤2048，超限停发并丢弃被压出生 | 原容量式与LIFO复用；1024／2048为V3上限 |
| P10 | 父透明／附件隐藏时照常模拟但不进DerivedModels；父本事件未pose（未调度岸浪块）保池不推进、不画；父有效RGB／opacity传给粒子子实例，EffectiveScale=1 | V3政策，待原生证（缺证4） |
| P11 | 序列：`rand≥rarity`合格集均匀挑一条；无合格取首个有效序列；无SEQS为-1。子实例独立锚=出生时timeline＋选中序列Start；复用槽重置hint／carry前态 | 原198CF0 |
| P12 | DerivedModels次序：普通根（ID序）→岸浪根→附件（实例ID序），每父按源ordinal，发射器内按live数组序；整体追加在附件之后，不改既有提交／RNG次序 | 原生组1位于PRE2／RIBB前；V3派生目录统一追加，视觉无差 |
| P13 | 发射器身份=父种类＋父真实实例ID／代＋源ordinal：父移动保池，换代／删除／Doc关闭即退休，无PRE2式尾留；Undo按现add生成新父实例，不复活旧粒子 | 378 §1.1④死亡剔除表不属PREM |
| P14 | 同Doc暖恢复／重送只给已绘粒子重封已接纳pose帧头，不积分、不抽随机 | 沿R77 reframe |

## 4. 接口

- mdx：`PREMCompilerABI`(=1)；`PREMDefinition`的`Info/Emitters/Sequences/NodePoseDefinition/Sample(*NodePoseResult)/SampleQuote`；`PREMEmitter{Ordinal,NodeIndex,Flags,Path,六静态值}`、`PREMSample{Ordinal,World,六轨值,Visible}`；纯核`PREMParticle`、`PREMCapacity`、`PREMStep`、`PREMSpawn(sample, dt, unit)`。`GameModelDefinitions.PREM`同一次parse、共借NodePose指针；needed计划仅在源含PREM时追加`game-prem-needed-v1`＋源序发射节点，无PREM源原key与报价逐字不变。缺轨／compiled0／当前序列无键取静态值（KPEV取1），GLBS取已接纳实际帧。
- render：`ModelAsset.PREM`、`PREMModels []PREMModelBinding{SourceOrdinal, Asset, SourceKey}`；纯PREM父空几何准入，绑定副本、目录身份hash、暖恢复报价与绑定漂移拒绝。
- sceneimport：`premModels`冷闭包共用附件加载栈切环；canonical纳PREM key／ABI与有序子绑定，body cache同附件规则；PREM消费者存在时“附带消费者未实现”不再列PREM。新诊断特征“PREM粒子子模型未就绪”与附件诊断同为资源级：不阻岸浪族完整，但入消费者原因，相应profile不可编辑。
- app：`effectDocument.prem`；`EffectSnapshot.PREMEmitters／PREMLiveParticles／PREMDrawnParticles`；`preparePREM`在`prepareAttachments`后运行，候选池／实例ID／随机事务于接纳点一次提交；节点／标量／局部灯报价、拥有量根与reframe纳入粒子子实例。纯PREM父进入普通FX对象目录以取得共同pose。

## 5. 改动文件

新增：`internal/war3/mdx/prem.go`、`internal/render/prem.go`、`internal/sceneimport/prem_resources.go`、`internal/app/prem_runtime.go`及四个`*_r79_test.go`、本文件。
最小接线：mdx `game_model_compile.go`／`node_pose.go`／`ribbon_compile.go`（报价）；render `types.go`／`model.go`／`model_classic.go`／`model_definition.go`／`model_recovery.go`／`shadow_bitmap.go`／`cliff_recovery.go`；sceneimport `classic_resources.go`／`attachment_resources.go`／`model_budget.go`／`shore_resources.go`／`unit_item_resources.go`；app `effect_frame.go`／`effect_resources.go`／`model_metadata.go`／`node_runtime.go`／`scalar_runtime.go`／`shore_runtime.go`。未改版本文件、shader、INTERFACES／RENDER-BEHAVIOR／施工状态表（由根统一维护）。

## 6. 测试

新测试（全部通过）：mdx `TestR79PREMDefinitionCompileAndSample`、`TestR79PREMCapacitySpawnAndStep`、`TestR79PREMMalformedIsNotAbsence`；render `TestR79RendererPREMParentCatalogAndRecovery`；sceneimport `TestR79SceneImportPREMChildClosureAndPolicy`；app `TestR79PREMEmitPauseHideReuseReframeAndRemove`（独立复现种子1的MSVCRT流作每次出生5词expected，核出生数、世界Z、序列锚、暂停、隐藏推进、LIFO复用、重送、删除与Doc关闭）。

直接受影响旧父（CPU，含R76／R77冻结输入）：mdx R77三父、R46四父、R73DNC、R76、R16十三父通过；R30／R45布局与报价断言失败，在4fd30cd导出副本同样失败，属旧夹具漂移。render R77／R31／R3／R13／R16通过。sceneimport R77／R76／R75／R16／R13及R3七父通过；`TestR3SceneImportUnsupportedMaterialCannotPoisonWholeScene`失败于Game标量结果门（该夹具无PREM），根已确认不含R79的MAIN同样失败。app R77真实图生命周期、R16两父、R13三父通过。`go build ./internal/... ./cmd/...`、gofmt与四包`go vet`通过。未跑race、整包、GPU、HTTP与产品构建。

合并到21956b2后（worktree未提交态）：build、gofmt与四包vet通过；R79六父、R80四父、R78五父（slk、render两父、sceneimport两父，真实客户端行设`TERRAIN_V3_R78_GAME_DIRECTORY`）、R77六父（设`TERRAIN_V3_R77_INPUT_DIRECTORY`，含app真实图嵌套生命周期）共21父与12子测试全部通过，无skip。R16 `TestR16ControllerRibbonDOOLifecycleHistoryAndSaveBoundary`、R30／R45与上述R3一条为基线已有失败，本次未跑。

## 7. 缺证请求

1. `sub_6F1985F0`两次`sub_6F199400`返回值到`libm_sse2_sin/cos_precise`实参的完整算式（纬／经角映射、先后及缩放）。
2. 104B emitter `+0x0C`（门2）与`+0x20`（粒子缩放）的写入者：`sub_6F198560`复制616B记录[3]与[8]，对应哪个MDL字段或节点标志。
3. EmitterUsesTGA(0x10000)置位而Path为.MDL时，`sub_6F198560`是否仍以`sub_6F12A5C0`建实例（按扩展名还是标志）。
4. 粒子子实例是否继承父实例颜色／队色／不透明度（`sub_6F12A5C0`实例化参数）。
5. `sub_6F199E10`的返回值是否恒1.0，或随粒子密度画质设置变化。

## 8. 已知缺口

子模型带PRE2／RIBB不画、自身ATCH／PREM不展开；TGA／贴图路径不画；随机非原生RNG逐位锁步，sin/cos沿Go双精度后转f32；每粒子一次派生模型提交（同原生成本模型），每Doc 2048上限；HTTP新帧／PNG、race与产品构建待根集中验收。
