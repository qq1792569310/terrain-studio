# 0.17.50 限定验收：Game骨0 WORLD与作者保存闭环

2026-10-31。[R76](R76-NOBONE-PREVIEW-PLAN.md)的明确Game骨0几何、材质／FX，以及作者／历史／暖恢复／保存审计／同EXE新PID冷开闭环限定通过。这是V3覆盖政策，不证明原生factory WORLD；完整渲染与KKWE真实编辑未完成，后继只见[唯一施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 改动、输入与实际来源

明确`ClassicNodeGameArithmetic`且实际BoneCount0的GEOS复用`ClassicNoAnimationTree`→实例WORLD，保源组冷导出、HANIM、材质／GEOA／TXAN、NodePose与真实PRE2／RIBB，不伪造Bone／HELP palette。有BONE、Legacy原严格语义及成功定义／ABI／key保持。工作区修复贯穿M、单根封存、held roots及有预算Author／Composite／water，先付后分配、最终R真实量测；旧raw默认与24／32／512MiB总限不抬，scratch不留作owned或历史根。

实际[产品r5](../tmp/r76-preplaced-dead-20261031/root/product-build-r5/build-result.json)来源`55db2825f7f281e0f0da5a840089bd9345182b2f` clean，source.preserved=true。EXE为`bin/0.17.50/55db2825f7f281e0f0da5a840089bd9345182b2f/r76-product-r5/terrain-studio-kaiju-v3-0.17.50.exe`，21754368B／UTC ticks639290531079735393，CLI／PE 0.17.50、AMD64／PE32+。实际argv为`build -trimpath -buildvcs=false -ldflags "-linkmode=external -s -w -H=windowsgui" -o E:\_Project\war3\model\terrain-studio-kaiju-v3\bin\0.17.50\verification\r76-product-r5\terrain-studio.compiled.exe ./bin/0.17.50/verification/r76-product-r5/main-package`；工具、冻结资源及go-work见回执。

夹具修复提交`28b7d5d5b9b7e3698db600315efc275e9fe28cf0`仅改测试／文档，七产品源未变；[复用依据](../tmp/r76-preplaced-dead-20261031/root/product-r5-reuse-r0.json)确认未重建。主／冷均用原55db／r5 EXE，后续维护提交不替换构建来源。

受控r2输入在首次函数前[冻结7件](../tmp/r76-preplaced-dead-20261031/root/input-freeze-r0.json)，[独立audit](../tmp/r76-preplaced-dead-20261031/a/nobone-input-audit-r2.json)通过。R76N／R76B为Bone0／1对照，保HELP驱动PRE2／RIBB，以frame250／750检验KMTA／GEOA与TXAN；源／expected不从got回填。原DotA无本轮具名NoBone漏例，受控输入不冒原图修复。

## 分批CPU／race

各行只承实际来源，父主有重叠，不能相加成全源一次执行；原整体失败不改写为通过。

| 集合 | 最新有效范围 | 来源与原件 |
|---|---|---|
| NoBone CPU | 10父／33终态：九父32＋修后app整父1 | d6 clean [原批](../tmp/r76-preplaced-dead-20261031/root/runs/r76-cpu-r1/summary.json)；同d6＋app新test dirty的[修复r2](../tmp/r76-preplaced-dead-20261031/root/runs/r76-cpu-repair-r2/summary.json) |
| NoBone race | 10父／33终态：七父25＋app三父8 | 969 clean [原批](../tmp/r76-preplaced-dead-20261031/root/runs/r76-race-r0/summary.json)；b208 clean [app批](../tmp/r76-preplaced-dead-20261031/root/runs/r76-app-race-repair-r0/summary.json) |
| M并集 | CPU／race各4父／15终态 | 969 clean [CPU](../tmp/r76-preplaced-dead-20261031/root/runs/r76-union-cpu-r0/summary.json)／[race](../tmp/r76-preplaced-dead-20261031/root/runs/r76-union-race-r0/summary.json) |
| M单根／Bind | CPU／race各4父／16终态 | 24c clean [CPU](../tmp/r76-preplaced-dead-20261031/root/runs/r76-single-cpu-r0/summary.json)／[race](../tmp/r76-preplaced-dead-20261031/root/runs/r76-single-race-r0/summary.json) |
| held roots | CPU／race各4父／19终态 | e0 clean [CPU](../tmp/r76-preplaced-dead-20261031/root/runs/r76-held-cpu-r0/summary.json)／[race](../tmp/r76-preplaced-dead-20261031/root/runs/r76-held-race-r0/summary.json) |
| Author／water | CPU／race各4父／16终态：Doc三父12＋R6父4 | 55db [CPU](../tmp/r76-preplaced-dead-20261031/root/runs/r76-author-cpu-r0/summary.json)／[race](../tmp/r76-preplaced-dead-20261031/root/runs/r76-author-race-r0/summary.json)的Doc项；28 clean [R6 CPU](../tmp/r76-preplaced-dead-20261031/root/runs/r76-author-cliff-cpu-r0/summary.json)／[race](../tmp/r76-preplaced-dead-20261031/root/runs/r76-author-cliff-race-r0/summary.json) |

末批为R6／R11／R25Atomic／R14Water四完整父；旧14通过含R6旧dense子2，不能再加新R6四终态。小R6输入不冒大作者跨8MiB CPU证明，大图Author另由实际HTTP承证。各批用`go test -c`（race加`-race`）及`go tool test2json`执行冻结test.exe；完整argv／来源守卫见summary，函数CPU120秒／race360秒，编译另计。NoBone原race余263秒不足，独立app360秒批通过。[实际off环境](../tmp/r76-preplaced-dead-20261031/root/environment-r0/result-off-r2.json)保GOENV为空、GOPROXY／GOTELEMETRY=off。

## 真实主链、保存与冷开

| 流程 | 身份与终态 |
|---|---|
| [main-r6](../tmp/r76-preplaced-dead-20261031/b/http-r0/invoke/main-r6/report/result.json) | PID280008／Doc943a8c0f54070571497e5ca58dd75a50，completed=true；合法H／Undo／Redo到rev4，同Doc暖Scene1→2／global900，Save1 |
| [reopen-r0](../tmp/r76-preplaced-dead-20261031/b/http-r0/invoke/reopen-r0/report/result.json) | 同55db／r5 EXE的新PID281272／Doc16a7a151d6a394aadabc50f23db77634，completed=true、rev1、newPIDColdCount1／Save0；独立global／两时点／World比较通过 |

实际[主命令](../tmp/r76-preplaced-dead-20261031/b/http-r0/invoke/main-r6/command.json)／[冷命令](../tmp/r76-preplaced-dead-20261031/b/http-r0/invoke/reopen-r0/command.json)复用r4驱动与原r2输入，不改camera／scope／expected。CPU读取真实scene／renderer对象承DOO WORLD矩阵；HTTP核原DOO作者全值、资源／锚、同身份新帧／PNG，不新增DOO render.World读口。冷开按既有ordinal／类型／归属／有效色／World比较，不要求绝对Slot或跨SaveAs来源键相等。

[Save独立审计](../tmp/r76-preplaced-dead-20261031/a/nobone-save-audit-main-r6-r0.json)passed，比较[保存副本](../bin/0.17.50/acceptance/r76-main-r6/saved.w3x)1147成员：逻辑写仅W3E／WPM，字节仅W3E事前四点改变，WPM正文不变。原units、完整DOO、模型／纹理及全部未写成员保全，allUnwrittenContentPreserved／rawSourceUnchanged=true；fileHashesComputed=false，不重算checksum。

根实际看图的三份原件分别为[r0两时点](../tmp/r76-preplaced-dead-20261031/root/png-visual-review-r0.json)（e0／r4）、[r1暖focus／recovered](../tmp/r76-preplaced-dead-20261031/root/png-visual-review-r1.json)与[r2冷开250／750](../tmp/r76-preplaced-dead-20261031/root/png-visual-review-r2.json)（后二者55db／r5）。六PNG中板面可见且位置稳、左alpha降低、右板橙转青、FX保留；限定受控实图不冒原机金图。

主／冷[严格Stop](../tmp/r76-preplaced-dead-20261031/b/http-r0/stop/r76-main-r6-completed/summary.json)／[Stop](../tmp/r76-preplaced-dead-20261031/b/http-r0/stop/r76-reopen-r0-completed/summary.json)均controlled_stop，identityMatched／serviceSessionVerified／terminatedByThisTool=true。所有本轮自启进程已严格停止，不冒正常GUI Close或device-loss。

## 失败分层与未验边界

- 环境／工具：早期off探针、输入工具r0编译签名与r1 SLK索引问题保原件，r2输入已独立冻结。main-r4把ModelPublication时间零硬等DocGlobal900是工具误断言，A／B源核确认分域后仅修驱动，产品／expected未改。
- 测试前置：app尾窗／跨SaveAs逻辑键比较及R6 PrefixInput缺同次冷输入按合法前置修复，只复验直接整父，旧失败不擦除。小夹具不代替大图Author。
- 产品：M并集、单根freeze、held roots及普通Author先后遇默认工作区Max哨兵，按[计划§6—9](R76-NOBONE-PREVIEW-PLAN.md#6-2026-10-31追加维护并集的已付工作区修复)补已付信用；Max不冒实际正文超512MiB或原生合法Author必拒。main-r0—r5失败与Stop均保原件，main-r6／冷开单独承最终闭环。

未证原生471DB0／factory骨0 WORLD等价或全部stock NoBone；未做原机逐像素／ULP、独立GPU大矩阵、整仓／FW或FPS／性能验收。三YTlb实际为无Death的LOSBlocker，[纠错](ACCEPTANCE-0.17.49.md#2026-10-31事实更正三条ytlb来源)保持，不由Life0推漏画或要求完整死亡状态机。PREM、附件／可视事件、一般局部灯、type0对象影子仍未实现；下一步只审附件合同／范围，不将E1—E3精细缺证作整体绘制前置。

清理尝试0：当轮禁令保持，冻结证据／产物保留，不称清理完成、不重试历史R51阻拦。完整覆盖与整体视觉目标未完成，KKWE未启动。
