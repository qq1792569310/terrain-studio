# R86ax 静态节点正文发布限定检查点

2026-11-03。本批形成最小机制bench、正式构建／图像及HTTP新帧限定检查点；本轮Save0，不含保存验收，也不等渲染或整体性能目标完成。唯一阶段见[当前表](CONSTRUCTION-PLAN.md#当前状态)；优化收口后优先修用户渲染错误，再补未完成可见覆盖，性能只在其中穿插，主目标继续进行。

## 来源与实际范围

本维护wt base及本批实际EXE source均为 `90fa0f4ed4a7a24f04ba152cc51561cb6b58be90`，已合A纯核与C接线；[R86au的8480证据](ACCEPTANCE-R86au-SCENE-ONLY.md)保旧来源，不以维护HEAD改挂。FW7bcb／libs14ec不变。

| owner | 实现／修正来源 | 实际变动 |
|---|---|---|
| A | ff3cf01fc673405942ad249bd6690648fb9c09c4，合入6abab9a | NodePosePrepareInput可选Previous、compile一次staticBody窄资格；原强验证／hint clone后共享不可变body／BodyKey，仍生成当前完整Info |
| C | 实现af91d35、夹具修正978c1052e90caacb34a38126ffd82bd0784b0fe1，合入90fa0f4 | 仅ordinary非RIBB原调用传before.nodeResult；新真实发布父，生产接线在夹具修正中未变 |

按[计划](R86ax-STATIC-NODE-PUBLICATION-PLAN.md)，只在Ordinary／冷静态／同definition及有效world逐位同命中；原输入／State检查、失败原子性及Quote上界保持。不写旧body／slice、不存Previous链，新Time／Stamp／Camera／PreF／LastPoseStamp不是Reframe旧头。derived／RIBB／DNC不接，离屏采样、20／24前缀、FX／RNG／Events／Light／ATCH不裁剪；无新cache／预算域／模式／GC策略或版本。

## 定向正确性与失败责任

| 范围 | CPU／race实际结果 |
|---|---|
| A mdx | 各6父25子（24叶）首遍通过，0FAIL／SKIP／DATA RACE |
| C r0／af91 | 两旧完整父通过；新父在SampleNodeCount前置失败，R46 Acceptance旧gold相对路径缺失，均保原件，不冒产品逻辑失败 |
| C r1／978 | 仅新父及完整R46 Acceptance各2父2子复验exit0 |
| C按完整父取最新 | 每模式4父6子、10含父PASS，0最新FAIL／SKIP／DATA RACE；两旧父保r0来源，不冒一次首遍四父全绿 |

新父原MDL全部static合法不保HANIM，实际SampleNodeCount=0；只把GEOA Alpha改为0／2000两键以保原handle，Node仍无TRS／GLBS，原count及独立World矩阵expected未放宽。R46只用ignored overlay将旧gold路径指主树原件，保metadata／gold和所有断言，不改产品或跳父。

C新父通过公开MDL／Game编译、owner安装和真实发布，核当前Time／Stamp／LastPoseStamp／样本身份，visitor的body头及两矩阵backing三共享根、旧bundle只读持有；World更新走原计算，非法相机仍原错误且候选不发布。A核TRS／相机位／GLBS／world±0等fallback、消费者和共享旧结果只读，不替代GPU／HTTP。

C仅一次两Go full-off gofmt真实exit0，随后仅MDL raw-string与注释最小修正、未重fmt；实际env／命令／status保原件，GOENV请求off而实际空、GOWORK／GOTELEMETRY off及TEST目录按实际记录，GOGC／GOMEMLIMIT未设置。

## 归档与机制观察边界

[A core输入22件107393B](../tmp/r86ax-static-node-20261103/lanes/core/root-archive-receipt.json)、[C app输入25件96981B](../tmp/r86ax-static-node-20261103/lanes/app/root-archive-receipt.json)已实际归档并清开发wt。A旧manifest总量误记0已更正为r1，原件保留；C清单含自身、逐项Length累计实际总量，不用ordered dict的Measure-Object零值冒真实大小。

根[bench工具输入6件15442B](../tmp/r86ax-static-node-20261103/lanes/bench/root-archive-receipt.json)和[counter工具输入6件14386B](../tmp/r86ax-static-node-20261103/lanes/reuse-probe/root-archive-receipt.json)已归档、工具wt已清。counter按新优先级不执行，未据此填地图命中率或把probes当真实采样；不延长独立优化。

[bench-run-r0](../tmp/r86ax-static-node-20261103/bench-run-r0.json)actual90fa；before为同HEAD仅去ordinary Previous，前后同冻结128静态Node＋动态GEOA Alpha合法发布输入。raw／result在旧round的edit-bench-r86ax-static-{before,after}-r0各原件，每组均3次：

| 组 | ns/op三值／中位 | B/op三值／中位 | allocs/op |
|---|---|---|---:|
| before | 683939／676903／506108；676903 | 377378／377377／377377；377377 | 1886 |
| after | 431246／653574／497092；497092 | 346662／346657／346662；346662 | 1374 |

中位少30715B与512alloc／次，耗时区间重叠，不宣称稳定宏观提速／FPS／Private收益；地图eligible比例未测。[bench-format-r0](../tmp/r86ax-static-node-20261103/bench-format-r0.json)因PS数组拼接把两路径合成一项而失败，未触实际文件；r1以Join-Path分项fmt两个生成文件exit0，产品／模板未重fmt，原错误不覆盖。

## 最小组合产品观察

[正式构建](../tmp/r86ax-static-node-20261103/product-build-r0/build-result.json)actual90fa首次readytrue／exit0，[EXE](../bin/0.17.52/90fa0f4ed4a7a24f04ba152cc51561cb6b58be90/r86ax-product-r0/terrain-studio-kaiju-v3-0.17.52.exe)沿同source新槽。[load-r86ax-product-r0](../tmp/r86al-residency-20261103/load-r86ax-product-r0.json)completed，cold12.734／reopen10.813／install6.688s，oldLoading Step／pose各0；旧8480为12.234／10.860／7.266s，均单次，不称稳定提速。

[自然Win单点](../tmp/r86ax-static-node-20261103/windows-product-r0.json)Private1,279,008,768／WS971,628,544／PeakWS1,124,777,984B；旧8480上一点为1,264,197,632／975,589,376／1,171,091,456B，不证明整体内存下降，不挑工作集或峰值掩盖Private。

[HTTP原件](../tmp/r86al-residency-20261103/edit-r86ax-product-r0.json)completed，四动作新帧／9点／Undo49×7B全恢复、Save0；[edit-comparison-r0](../tmp/r86ax-static-node-20261103/edit-comparison-r0.json)与8480输入五项全true。观察Stamp1.000／Undo .828s；Job q→author .1792386／.1364101、→apply .2526166／.1816677、→Presented .7962405／.630262、→completed .9294222／.7352125s。各累计阶段不相加，单样本不冒编辑性能全域无退化；根只收当前优化，不继续深测。

## 渲染错误优先与未完成事项

用户当前两项：[右下水面下似缺地面、下方超大树](RENDER-ERRORS-20261103.md)。根并看8480与90fa右下／正下无灯同机位PNG（[baseline](../bin/0.17.52/acceptance/render-errors-baseline-r0/)／[r86ax](../bin/0.17.52/acceptance/render-errors-r86ax-r0/)），[visual-r0](../tmp/r86ax-static-node-20261103/visual-r0.json)记录两版本整体无明显变化，但两者都存在用户反馈的水底观感／尺寸差异。旧图相同不是正确性oracle，不冒原机配对／全种类独立GPU／逐像素；八张KKWE参考仍是错误调查输入。

先收口当前R86ax，再修上述渲染错误、补未完成可见覆盖；性能仅在修复／实现中穿插。LRU等旧性能候选只保历史，不列下一批恢复项，不把旧work72全部推测当已确认必修。

[六处新build work](../tmp/r86ax-static-node-20261103/root-work-cleanup-r0.json)均NoForce清成功，A Go work也已清；C app correctness单次OS权限／隐藏只读拒绝保留，旧五＋本处共六残留不重试，非本次自动审批拒绝。优化开发／工具wt已合即清；tree-scale-trace与render-error-triage两个只读分析wt仍在，不写全部wt全清，未编最终tmp字节或峰值。

正式actual90fa／PID312288保运行及只读base，原图Save0；未新增Save／Redo／Recover／KKWE／全仓／独立GPU或FPS矩阵。两错误路仍仅只读，待具体证据与根审修复，当前不预填根因／产品通过。

本维护仅验收报告／施工表及紧凑错误页，不Go／产品／性能／采样／清理／派生，不访问config或算文件hash，不写主树／旧wt，不改规则／旧报告／合同。保持既有组合，整体渲染目标继续进行，不因本检查点宣称全面完成。
