# 0.17.49 限定验收：真实单位／地上物品只读预览

2026-10-31。[R75计划](R75-UNIT-ITEM-PREVIEW-PLAN.md)的资源、显示身份、地形World／历史、暖恢复、保存审计与新PID冷开闭环已通过。真实DotA已有单位／建筑及现模型FX绘制，受控GPU另证地上item；这不是全部对象或原生视觉完成。当前路线只见[唯一施工表](CONSTRUCTION-PLAN.md#当前状态)，KKWE真实编辑未启动。

## 改动与实际构建来源

经典8/11 `war3mapUnits.doo`冷读一次，按原ordinal保值型目录；stock／w3u／w3t及真实模型／纹理接现主mesh、PRE2／RIBB。有效队色覆盖三绑定，同源编译正文共享；DOO尾预留显示Handle，保持原DOO作者身份和单位成员。地形更新只派生当前World，动画／FX锚、UndoRedo和暖尾沿现链；只读playback分页不增加单位编辑、导航或VM。

实际[生产r7](../tmp/r75-unit-item-preview-20261031/root/product-build-r7/build-result.json)来源为`519eb7cf385dc26a76405151062a10dd8dfde5bd`加构建当时三项dirty：`internal/sceneimport/model_budget.go`、`internal/sceneimport/unit_item_resources_r75_test.go`、`internal/app/unit_item_preview_r75_test.go`。构建前后source.preserved=true；这三项也是最终warm CPU／race的实际来源，后续验收提交不能替代它。

EXE为`bin/0.17.49/519eb7cf385dc26a76405151062a10dd8dfde5bd/r75-product-r7/terrain-studio-kaiju-v3-0.17.49.exe`，21718528B／UTC ticks639290337305044654，CLI／PE 0.17.49、AMD64／PE32+。实际argv为`build -trimpath -buildvcs=false -ldflags "-linkmode=external -s -w -H=windowsgui" -o bin/0.17.49/verification/r75-product-r7/terrain-studio.compiled.exe ./bin/0.17.49/verification/r75-product-r7/main-package`；工具绝对路径、冻结资源及requested＝actual go-work见构建回执。来源按路径／大小／mtime维护，不计算文件hash。

## 分批CPU／race与受控GPU

以下各批CPU及fresh race均ready=true、exit0、实际执行且无coverageErrors；原件记录完整commands／runs、选择、预算、环境与前后来源。父主有重叠，**不相加成一次全跑，也不把旧结果改记为r7执行**。

| 批次 | 每模式父主＋子项＝终态 | 实际来源 | CPU／race原件 |
|---|---|---|---|
| 原R75 | 12＋13＝25 | 85417f8＋当时三项dirty | [CPU-r2](../tmp/r75-unit-item-preview-20261031/root/runs/r75-cpu-r2/summary.json)／[race-r0](../tmp/r75-unit-item-preview-20261031/root/runs/r75-race-r0/summary.json) |
| compact marker | 9＋30＝39 | 990bd7e clean | [CPU](../tmp/r75-unit-item-preview-20261031/root/runs/r75-marker-cpu-r0/summary.json)／[race](../tmp/r75-unit-item-preview-20261031/root/runs/r75-marker-race-r0/summary.json) |
| 共享发布工作额度 | 3＋5＝8 | 66e647c clean | [CPU](../tmp/r75-unit-item-preview-20261031/root/runs/r75-work-cpu-r0/summary.json)／[race](../tmp/r75-unit-item-preview-20261031/root/runs/r75-work-race-r0/summary.json) |
| Game RIBB独立准入 | 4＋27＝31 | 5c41c95＋新RIBB测试Scalar前置dirty | [CPU-r1](../tmp/r75-unit-item-preview-20261031/root/runs/r75-ribb-cpu-r1/summary.json)／[race-r0](../tmp/r75-unit-item-preview-20261031/root/runs/r75-ribb-race-r0/summary.json) |
| 串行scratch报价 | 3＋5＝8 | f0cfefd clean | [CPU](../tmp/r75-unit-item-preview-20261031/root/runs/r75-scratch-cpu-r0/summary.json)／[race](../tmp/r75-unit-item-preview-20261031/root/runs/r75-scratch-race-r0/summary.json) |
| State／special小头 | 7＋11＝18 | 519eb7c clean | [CPU](../tmp/r75-unit-item-preview-20261031/root/runs/r75-state-cpu-r0/summary.json)／[race](../tmp/r75-unit-item-preview-20261031/root/runs/r75-state-race-r0/summary.json) |
| 暖复用零容量sources修复 | 3＋3＝6 | 519eb7c＋上述三项dirty | [CPU](../tmp/r75-unit-item-preview-20261031/root/runs/r75-warm-cpu-r0/summary.json)／[race](../tmp/r75-unit-item-preview-20261031/root/runs/r75-warm-race-r0/summary.json) |

末轮真实覆盖`TestR75SceneImportUnitItemPreview`、`TestR16SceneImportRibbonRecoveryCatalogAndOwnedCopies`、`TestR75UnitItemWarmRecoveryAndSave`，CPU函数2.7343036秒／race5.7409223秒；编译另计。各包用`go test -c -o`（race加`-race`），再由`go tool test2json -t -p`执行冻结test.exe，按选择的完整父主／精确run及timeout运行。末轮实际GOENV为空、GOPROXY／GOTELEMETRY为off，telemetry目录为本轮`tmp/r75-unit-item-preview-20261031/telemetry`；不能仅凭设置环境变量宣称隔离。

[原GPU-r0](../tmp/r75-unit-item-preview-20261031/root/runs/r75-gpu-r0/summary.json)在85417f8＋其当时dirty执行`TestR75UnitItemGPU`，actualGPUExecuted=true，1主／1scene／1copy／4点通过。依事前[path-only r2表](../tmp/r75-unit-item-preview-20261031/b/gpu-expected-r2.json)，真实公开Prepare得到两同源unit owner0／1及地上item；[回执](../bin/0.17.49/verification/r75-gpu-r0/unit-item-receipt.json)的红`[255,0,0,255]`、蓝`[0,0,255,255]`、item白`[255,255,255,255]`、图外黑`[0,0,0,255]`均精确匹配原预期。后续修复未改B／shader／绘制ABI，未重跑GPU矩阵，保该来源与适用范围；NativePixelGold=false。

## 真实目录、作者World、暖恢复与保存冷开

独立[输入r1审计](../tmp/r75-unit-item-preview-20261031/a/input-audit-before-r1.json)使用原DotA，只调整冻结候选选择，不改产品／原图。原units155条＝143unit＋12marker，无地上item；原ordinal41、TypeID `e002`为合法高度候选。实际[main-r10](../tmp/r75-unit-item-preview-20261031/b/http-r1/invoke/main-r10/report/result.json)PID245740／Doc`ba65efe2d7438c518b37f2ecbe354f9c`，completed=true、8事件、最终Revision4、Save1。

主、暖恢复和[新PID冷开](../tmp/r75-unit-item-preview-20261031/b/http-r1/invoke/reopen-r0/report/result.json)目录均为playbackTotal5331、unit Ready132；23个未Ready原ordinal及原因保持。unsupportedTotal1／renderUnsupportedTotal203均未截断，203含初始地高fallback、附带消费者与单位未显等诊断，**不是203个对象漏画，也不表示5331条全部已绘制**。真实图无item，不能借本图声称其覆盖；item实际绘制由上述受控GPU承证。

主流程沿真实暂停／global900、明确FogNone观察状态，ordinal41地形抬高16（四个W3E点raw＋64），核全单位World及未命中见证；Undo／Redo恢复对应World。作者及暖恢复均有同身份完成／呈现新帧：

| 操作 | Revision | Sample／Order |
|---|---:|---|
| height | 2 | 2230／40 |
| Undo | 3 | 2287／58 |
| Redo | 4 | 2343／73 |
| 同Doc暖恢复，Scene1→2 | 4 | 2381／88 |

暖过程复用真实资源及原目录／时钟，未重生冷种子。实际[主命令](../tmp/r75-unit-item-preview-20261031/b/http-r1/invoke/main-r10/command.json)与[冷命令](../tmp/r75-unit-item-preview-20261031/b/http-r1/invoke/reopen-r0/command.json)均exit0：用已记录python执行复用`run-budget-r3.py --mode main/reopen`，绑定r1 fixture／独立expected／输入审计及真实launch；冷开另绑主结果、主Stop与Save审计。完整argv保原件，不另建验收框架。

[Save独立审计r1](../tmp/r75-unit-item-preview-20261031/a/save-audit-r1.json)passed，比较1143成员：logicalWritten仅`war3map.w3e`／`war3map.wpm`，byteChanged仅W3E的四个事前点，WPM虽逻辑重写但正文不变。原units、物编、DOO、模型／纹理及全部未写成员、原图均保全。源／保存包均明确没有attributes，只核实际名称／listfile／block布局，不伪造属性或声称重算checksum。

同一r7 EXE的新PID274444／新Doc`8760cc4bc56855d695765a0c455a958e`冷开唯一Save副本，completed=true、Revision1、Save0、newPIDColdCount1；重新冷建目录／显示身份，并核最终地形与全World，不继承旧Doc绝对Slot或暖时钟。主／冷[严格Stop](../tmp/r75-unit-item-preview-20261031/b/http-r1/stop/r75-main-r10/summary.json)、[Stop](../tmp/r75-unit-item-preview-20261031/b/http-r1/stop/r75-reopen-r0/summary.json)均status=controlled_stop，identityMatched／serviceSessionVerified=true；这是受控工具终止，不冒正常GUI Close或device-loss。

根已逐看[GPU图](../bin/0.17.49/verification/r75-gpu-r0/unit-item.png)及实际[source](../bin/0.17.49/acceptance/r75-main-r10/source.png)、[recovered](../bin/0.17.49/acceptance/r75-main-r10/recovered.png)、[reopened](../bin/0.17.49/acceptance/r75-reopen-r0/reopened.png)。实际可见大量建筑、树木和FX；三HTTP图在明确观察雾状态下，不是原机配对图，不外推每个目录对象或完整原生视觉。

## 失败分层与未验边界

历次marker持根、共享工作额度、Game RIBB父presence、串行scratch及State长锁阻断，按计划[§7—11](R75-UNIT-ITEM-PREVIEW-PLAN.md#7-2026-10-31追加compact-marker修复)及各失败原件保留。修复分别保真实C0／known／顺序、独立消费者与旧域、常驻正文及原内存限、State配对小头与八窗失效门；共享逻辑工作额度明确改为33554432，不能写成从未调额或原机限额。

[main-r9](../tmp/r75-unit-item-preview-20261031/b/http-r1/invoke/main-r9/report/failure.json)暖恢复报“模型冷分配身份不可比较/为空”。实际首因是空stage无新sources，零cap切片可能有非nil zerobase，producer登记了0B；[就近修复](../tmp/r75-unit-item-preview-20261031/root/warm-zero-allocation-repair-r0.json)只登记真实非零backing，原keep／freeze门不放宽、目录与来源正文不省。测试补走真实credit→Set→keep→hold／release和分配叶正字节／总retained，最终真实暖恢复另由main-r10承证。

GPU输入工具r0名称装配、r1多余缩容及原RIBB CPU夹具前置失败均保原件，不改gold。首height选中blight属工具候选错误，r1独立排除；r6固定10秒socket、r7总预算仅剩约7.6秒，不冒完整30秒锁证。足900秒模式的r8 GET state整30秒超时、PID仍健康，才与源码定位的Doc长锁分层；产品修复后走完整闭环，不将观察超时直接当自动重启理由。

未跑整仓／FW、无关旧矩阵、普通FPS／配对性能、原机逐像素或ULP大矩阵、KKWE真实编辑；不把有限PNG或CPU合同当完整原生oracle。后继优先按实际源核特殊模型拒载、特殊NoBone构造，以及预置死亡外观／静态死亡显示（含原图三棵死树）；PREM子模型粒子、真实附件／可视事件、一般局部灯、单位／建筑对象影子仍是独立覆盖缺口。静态外观能画是直接预览目标，不以实现完整游戏死亡状态机为前置。

已具备的主mesh／PRE2／RIBB、天气、雾与显式DNC不重列整类缺失；桥面承载／自动世界日时保另域，声音、导航或全脚本游戏模拟不列视觉预览必修，单位编辑／脚本VM未新增。

维持覆盖全面第一、整体视觉接近第二，细微差异可略，不恢复逐像素前置。清理尝试0／删除0，旧清理拒绝与原产物保持，清理仍未闭；完整渲染目标未完成，KKWE未启动。

## 2026-10-31事实更正：三条YTlb来源

- 原结论：本报告将原图三条Life0记录称为“三棵死树”，并把它们列为预置死亡外观／静态死亡显示的直接缺口；该对象分类和可见性推断依据不足。
- 新结论：原ordinal306／1554／2791均为`YTlb`、Life0／Flags2，实际请求`Doodads\Terrain\LOSBlocker\LOSBlocker`，选中war3.mpq的`LOSBlocker.mdx`（1296B）。模型仅有`stand`267..333、Flags1，无Death，也无DeathEndObserved样本。这三条是LOSBlocker，不能单凭Life0断言原机可见漏画，不再列为这三对象的死亡外观必修；预置死亡外观仅按实际源待核，完整游戏死亡状态机仍非前置。
- 依据：[实际源facts](../bin/0.17.50/acceptance/r76-dead-input-r1/source-facts.json)及[源调查执行记录](../tmp/r76-preplaced-dead-20261031/root/dead-source-build-r1/run-result.json)。后者ready=true、调查run exit0、noTestFunctionsExecuted=true；这属于源事实调查，不是新产品构建、GPU可见性或原Game预置死亡冷帧证据。
- 受影响现行说明：README与CONSTRUCTION当前路线已纠正，下一步只读核NoBone等实际覆盖／具名缺口后再定施工。R76死亡外观方案从未取得产品写权，无产品改动、无新产品版本；本报告原文及既封计划保留，R75功能验收、r7实际519eb7c＋当时三项dirty构建来源及保存冷开结论不变。
