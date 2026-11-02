# R86ap 帧成本诊断与内存／热链优化限定检查点

2026-11-03。本批保存帧成本诊断、两项内存改动及B热链优化的限定检查点。唯一阶段见[当前表](CONSTRUCTION-PLAN.md#当前状态)，主目标继续进行，加载／稳态／Private／编辑性能尚未全面达标，不暂停或标完成。

## 来源与已完成范围

本维护wt base3bb750b，仅写本报告及施工表。before诊断actual17b2c2a＋main-only overlay，与fb6产品仅两维护差；两内存项正式actual3bb750b。B实现7c8726c合至 `1eb7e29ae1dc7d132c802c4ec593cd3eb19506fd`，这是最终正式／after诊断actualsource；结果f0c19ab后合db5c1a8仅计划8行，不是EXE来源。旧150e／fb6及早期证据各保原来源。

| 项目 | 实际来源及范围 | 已证结果／原件 |
|---|---|---|
| R86ap帧成本诊断 | 17b2c2a＋main-only overlay，两CPU窗口；无产品改动 | [profile-build-r0](../tmp/r86ap-frame-cost-20261103/profile-build-r0.json)首次构建2.7s／exit0；[frame-cost-r0](../tmp/r86ap-frame-cost-20261103/frame-cost-r0.json)两窗口均completed |
| [R86ar](R86ar-LEGACY-BOOTSTRAP-REVIEW.md)单资产私有颜色图 | 实现d7c5b29合至da0fbf6，仅swapchain.renderpass首项Image置空 | JSON解析与其余结构／文本保持检查通过；三附件及真实swapchain消费者保持，无Go／CPU-race测试，不把源审当运行收益 |
| [R86aq](R86aq-RESIDENT-MEMORY-PLAN.md)ground mip尾clear | 实现33fa234／结果3a91661，合至3bb750b；退账前清拥有尾描述符 | CPU／race各唯一完整父1父10子、首遍exit0，零FAIL／SKIP／DATA RACE及修复；[13件49917B含清单已实归档](../tmp/r86al-residency-20261103/lanes/r86aq/root-archive-receipt.json) |
| B热链优化 | 实现7c8726c76776c9da34ae2cacdf2a047920036783；model_order指针／LE word等价排序与classic_publication的64B矩阵一次Write | CPU／race各8父31子、首遍四命令exit0；[30件127707B含三清单已实归档](../tmp/r86ap-frame-cost-20261103/lanes/r86ap/root-archive-receipt.json)，开发wt已清 |

组件正确性保各实际source，不拼成一次组合矩阵。R86aq原父为TestR6SceneImportCliffOriginalMipsAndSourcesRemainWhole；合法palette ground沿真实链达到尾清理，mip0／原Key／完整source与SHA保持，非ground全级及坏尾拒绝／零发布保持。经济JPEG净省仍为0，不以20B夹具推实际地图净省。

## 帧成本诊断的限定归因

| 窗口 | wall／总CPU s | 主要累计CPU s |
|---|---:|---|
| before steady／17b | 10.04／11.42 | prepareModelFrame7.40、Renderer.PrepareModelFrame4.27、GC1.33 |
| after steady／1eb | 10.09／11.86 | Renderer.PrepareModelFrame3.84、ProcessRuntime.publishEffectsForScope2.79、GC1.54 |
| before edit／17b | 2.52／4.24 | PlanMaintenance .71、GC .79 |
| after edit／1eb | 2.12／3.81 | 含普通动画，不是独占编辑CPU |

上述inclusive不能相加；before的publishEffectsForScope2.56CPU位于另一goroutine，不记为prepareModelFrame内含项，也不误写成ProcessRuntime.run2.56。窗口帧数不同，Renderer3.84对4.27不能当每帧下降10%；不由sampleSerial／token差推FPS，不作稳定A/B或独占wall／GPU归因。[before后处理](../tmp/r86ap-frame-cost-20261103/pprof-postprocess-r0.json)／[focused](../tmp/r86ap-frame-cost-20261103/pprof-focused-r0.json)保原件。

[after构建](../tmp/r86ap-frame-cost-20261103/profile-build-after-r0.json)首次exit0，沿同一冻结main（17b→1eb该文件Git diff空）；prepare源仍17b、周边产品变化保metadata，没有重生映射。[after两窗口](../tmp/r86ap-frame-cost-20261103/frame-cost-after-r0.json)均completed，9点／Undo49×7B及新帧通过Save0；[四份flat／cum后处理](../tmp/r86ap-frame-cost-20261103/pprof-postprocess-after-r0.json)首遍exit0。功能正确不等编辑时延已闭合。

## 固定入口机制对照

[bench-comparison-r0](../tmp/r86ap-frame-cost-20261103/bench-comparison-r0.json)actual7c，四次status均[]；before为同新HEAD＋Git fb6两旧源overlay＋同fixtures，after仅同fixtures，各三次保原值。只比较机制，不是整帧FPS或全部编辑时延。

| 固定入口 | 中位ns/op before→after | B/op／allocs/op |
|---|---:|---|
| 4096 sorted | 2,374,327→1,096,323（-53.83%） | 294945→294912仅摊销小差，2→2，非结构减alloc |
| 64 world proof | 7876→3553（-54.89%） | 32B／1alloc保持，非0alloc |

## 两内存项与最终产品观察

[内存项构建](../tmp/r86ap-frame-cost-20261103/product-memory-build-r0/build-result.json)actual3bb750b、[最终构建](../tmp/r86ap-frame-cost-20261103/product-final-build-r0/build-result.json)actual1eb均首次readytrue／exit0。最终[EXE](../bin/0.17.52/1eb7e29ae1dc7d132c802c4ec593cd3eb19506fd/r86ap-final-product-r0/terrain-studio-kaiju-v3-0.17.52.exe)沿0.17.52新source槽；沿旧load脚本的原件仍在旧round，不因目录混用改挂source。

| 实际正式source | cold／reopen／install s | 范围 |
|---|---:|---|
| 150e旧正式 | 12.219／10.359／6.750 | [R86al原记录](ACCEPTANCE-R86al-RENDER-PERF.md)，不改挂fb6 |
| 3bb750b两内存项 | 12.250／10.312／6.687 | [load原件](../tmp/r86al-residency-20261103/load-r86aq-ar-product-r0.json)，oldLoading Step／pose各1 |
| 1eb最终正式 | 12.235／10.359／6.750 | [load原件](../tmp/r86al-residency-20261103/load-r86ap-final-product-r0.json)completed，oldLoading Step／pose各0 |

最终[cold](../bin/0.17.52/acceptance/r86ao-load-r86ap-final-product-r0/cold.png)、[repeat](../bin/0.17.52/acceptance/r86ao-load-r86ap-final-product-r0/repeat.png)、[far](../bin/0.17.52/acceptance/r86ao-load-r86ap-final-product-r0/first-unseen.png)及新帧已生成；根实际看最终cold／far与旧对应图、此前也看3bb两内存项对应图，整体无明显差异，不冒逐像素／全覆盖／原机配对。上表仅单次加载观察；未测本轮API差，不从去私有图推Private下降或固定235MB全部释放。

[3bb自然Win](../tmp/r86ap-frame-cost-20261103/windows-memory-product-r0.json)为远景后编辑前Private1,540,681,728／WS986,161,152／PeakWS1,249,046,528B（UTC21:43:27.942Z）；[最终自然Win](../tmp/r86ap-frame-cost-20261103/windows-final-product-r0.json)为Private1,488,613,376／WS1,005,137,920／PeakWS1,159,704,576B（UTC22:03:35.055Z）。完整日期保原件；各仅单时点、不强制GC，不宣称稳定下降或原生达标，不与GoSys差算native／GPU，Private仍高。

[3bb编辑](../tmp/r86al-residency-20261103/edit-r86aq-ar-r0.json)四新帧／9点／Undo恢复，观察stamp .906s／Undo .828s，Job queue→Presented .687708／.553237s；[输入对照](../tmp/r86ap-frame-cost-20261103/edit-memory-comparison-r0.json)保原source。[最终编辑](../tmp/r86al-residency-20261103/edit-r86ap-final-r0.json)同样四动作／9点／Undo49×7B恢复及新帧通过，观察 .938／.844s，Job queue→Presented .714763／.625928s。

[final-comparison-r0](../tmp/r86ap-frame-cost-20261103/final-comparison-r0.json)确认最终与fb6的rect／world／CliffID／rulesID／49×7B before相同；各为单样本，不能宣称完整编辑无退化，旧69ade及R86al内部presented尾段偏差不能抹去。原图Save0，无新增Redo／Recover／编辑Save／KKWE矩阵。

## 清理与未完成范围

最终正式PID15492保运行及只读base；其它本轮PID均已受控停止。诊断301348／此前正式284776保各原停止收据，303788见[内存产品停止](../tmp/r86ap-frame-cost-20261103/product-memory-stop-r0.json)，after诊断281492见[profile-after-stop-r0](../tmp/r86ap-frame-cost-20261103/profile-after-stop-r0.json)，均核身份／WaitForExit／精确清ownbase。

R86ar／R86aq／R86ap开发wt均已清；[本轮9处新Go work](../tmp/r86ap-frame-cost-20261103/build-work-cleanup-r0.json)NoForce一次全成功（含B）。D此前OS权限／隐藏只读拒绝那处加前三处仍共四处残留，未Force／重试；旧自动审批拒绝仅原r86ak那次，不写全部清理完成。本维护wt待根审合后清。

[tmp-size-r0](../tmp/r86ap-frame-cost-20261103/tmp-size-r0.json)只计新round 6,912,412B／284files＜128MiB、非连续峰；最终formal base在旧round，不能说该数字含它。本维护只两文档，不动产品／计划／接口／规则／旧报告，不访问FW或config、不算文件hash、不Go／产品run／清理／派生或主树写。

后续按实际热点减少每帧冻结／发布与计量的重复工作及分配，继续核主要驻留；FW大组初始化能力未授权，当前仅单asset已做。保既有组合及其它暂停范围；主目标继续进行，稳态／Private／全部编辑性能仍未全面达标，不暂停或标完成。
