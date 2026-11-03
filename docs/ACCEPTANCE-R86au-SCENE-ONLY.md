# R86au 仅场景初始化限定验收

2026-11-03。本批FW pin、native调用及build常量完成限定验收，API冗余申请与正式Private点位下降；WS／峰值未降，整体加载／稳态／完整编辑性能仍未全面达标。唯一阶段见[当前表](CONSTRUCTION-PLAN.md#当前状态)，主目标继续进行，不暂停或标完成。

## 来源与产品边界

产品actualsource为 `8480cf7c60f6ed84c3e7a302af278ba0f73f9ba1`，FW `7bcb1025499f5105236c57f58f7b4aa549ec8bbb`，libs14ec不变。[正式构建](../tmp/r86au-scene-only-20261103/product-build-r0/build-result.json)首遍readytrue／exit0，以source.sha为来源；[EXE](../bin/0.17.52/8480cf7c60f6ed84c3e7a302af278ba0f73f9ba1/r86au-product-r0/terrain-studio-kaiju-v3-0.17.52.exe)沿0.17.52新source槽，不以维护HEAD替换。

根按[实施计划](R86au-SCENE-ONLY-IMPLEMENTATION-PLAN.md)串行集成四FW文件／固定pin，C只加nativehost三行预初始化请求，B只同步唯一build FW常量；libs／其余守卫保持。未请求默认路径原样，请求不可运行中切换；保真实swapchain／fallback／global UBO／Scene链，水／透明／地表对象阴影不裁剪，不增作者或地图writer。

## 同源工具下的API与自然Private

before actualdbae602 clean／pin7f68，after8480 clean／pin7bcb；两者同11 overlay、同16MiB事件observer及自然allocs采样。原件在旧round的[before](../tmp/r86al-residency-20261103/memory-r86au-before-r0.json)／[after](../tmp/r86al-residency-20261103/memory-r86au-after-r0.json)，[两次重放](../tmp/r86au-scene-only-20261103/replay-before-r0.json)／[after重放](../tmp/r86au-scene-only-20261103/replay-after-r0.json)均completed、0issues／0申请失败，不冒正式EXE速度结论。

[api-private-comparison](../tmp/r86au-scene-only-20261103/api-private-comparison-r0.json)记录outsideScene成功API申请尚未Free的AllocationSize合计：四phase均固定 **201,137,536→203,648B**。保留的少量申请不写成全部外部资源归零，也不把旧235MB当本批全额净省。

| phase | Scene managed API B before→after | 自然Win Private B before→after |
|---|---:|---:|
| empty | 0→0 | 455,233,536→230,379,520 |
| loaded | 100,230,528→99,591,168 | 1,398,857,728→1,064,222,720 |
| reopened | 84,351,616→98,920,896 | 1,529,688,064→1,205,927,936 |
| far | 120,838,912→123,850,432 | 1,462,173,696→1,212,211,200 |

Scene归属随flight／sample变化，不要求字节恰相同；资源仍走原Scene消费者，不能拿数量变化代替图像／新帧。API申请非物理resident／driver库存／Private；far HeapAlloc474,250,656→566,672,408B也有波动，单次GC／Heap不能归成纯API差值，不与GoSys相减精确归native／GPU。

## 生命周期及工具失败分层

以下均同PID311372／actual8480，无重启、无产品修改；r0／r1原件冻结，修工具不抹旧历史raw。

| 批次 | 实际结果与责任 |
|---|---|
| resize r0 | 工具误要求Render.LastError历史raw为nil而超时；currentRenderError／State.LastError已正确降历史，新尺寸成功帧持续，不记产品失败 |
| resize r1 | 改读State.LastError后resize／原rect恢复／最小化成功；恢复门拿暂停态nil LastPresented作anchor抛TypeError，已有新active帧token4412，不冒全部门通过 |
| [resize r2](../tmp/r86au-scene-only-20261103/lifecycle-resize-r2/result.json) | 只改恢复锚为最后成功restored，其余门不变；complete true／3.078s，resize／原rect恢复／最小化／恢复全门通过，各step当前LastError空 |
| [close r0](../tmp/r86au-scene-only-20261103/lifecycle-close-r0/result.json) | Doc dirty=false，WM_CLOSE正常退出 .766s、waitResult0／exitCode0，非StopProcess |

旧9d5 dirty窗CloseMainWindow15s未退出，随后精确Stop／WaitExit／移除base，原件为本轮prior-combo-*收据；不能当新pin回归或正常close通过。此次clean close也不覆盖任意dirty／partial-init失败组合。

## 正式场景与编辑结果

[正式load](../tmp/r86al-residency-20261103/load-r86au-product-r0.json)actual8480／completed，cold12.234／reopen10.860／install7.266s；旧9d5为13.203／10.844／7.250s，均单次，不称稳定加载提速。oldLoading Step／pose各0，旧来源不改挂新pin。

[formal-comparison](../tmp/r86au-scene-only-20261103/formal-comparison-r0.json)及[Windows原件](../tmp/r86au-scene-only-20261103/windows-product-r0.json)为远景PNG后编辑前：Private1,556,062,208→1,264,197,632B下降，WS969,740,288→975,589,376B、PeakWS1,110,786,048→1,171,091,456B未降。只记本次点位，不把Private下降算成纯API等额净省或整体内存达标。

根实际查看old9d5与new8480两组[cold](../bin/0.17.52/acceptance/r86ao-load-r86au-product-r0/cold.png)／[far](../bin/0.17.52/acceptance/r86ao-load-r86au-product-r0/first-unseen.png)，[visual-r0](../tmp/r86au-scene-only-20261103/visual-r0.json)记录几何贴图／透明树叶／整体明暗无明显差异，小粒子时刻略不同；非原机对照、全种类独立GPU或逐像素保证。

[HTTP原件](../tmp/r86al-residency-20261103/edit-r86au-product-r0.json)completed，四动作新帧／9点／Undo49×7B全恢复、Save0；[edit-comparison-r1](../tmp/r86au-scene-only-20261103/edit-comparison-r1.json)确认与9d5的rect／world／CliffID／rulesID／before全true。观察Stamp .907／Undo .860s，仅单样本，不称全面编辑无退化或把轮询差归纯GPU变慢。

Job queued→author为Stamp／Undo .0967122／.1232012s，→apply .1550453／.1718765s，→Presented .6271532／.6077420s（旧 .713010／.590355），→completed .7190312／.7032752s。各属同一事件不同累计阶段，不相加；旧内部呈现时延偏差不抹去。

[时序派生r0](../tmp/r86au-scene-only-20261103/edit-comparison-r0.json)因PS把已DateTime转默认字符串丢亚秒，产生0／1秒错误，原件保留；r1直接cast DateTimeOffset保ticks，只修派生、未重跑产品。时序结论使用r1，不把工具错误当产品失败或回填原数据。

## 归档、清理与保留边界

[三处新build work](../tmp/r86au-scene-only-20261103/build-work-cleanup-r0.json)均NoForce一次清成功；旧五处受阻仍未动，不把旧自动审批事件重写为本次事件，不称全部清理完成。

FW、build pin、计划／native及lifecycle各工具新wt均已正常清；r0／r1／r2工具分别实归档lanes/lifecycle*，21405／23379／24690B且含各自manifest。[tmp-size-r0](../tmp/r86au-scene-only-20261103/tmp-size-r0.json)只计新round 3,736,365B／165件＜128MiB、目录单次非峰，小归档后不回填该原单点；raw／profiles／formal ownbase保旧复用入口路径，不能说该数含全部本批占用。本docwt仅两文档、自有tmp上限32MiB。

before诊断已受控停／清自有base，after311372已正常退出；最终正式actual8480／PID311440保运行，原图Save0、只读ownbase保留。不访问／改写旧wt、原图、config或旧报告；本维护不Go／产品／性能／采样／清理／派生，不算文件hash，不改规则或合同。

本批根实际构建＋场景生命周期＋HTTP，未跑新CPU／race、全仓／FW全套；未独立触发录制失败／partial-init，Save／Redo／Recover／KKWE／FPS矩阵不冒通过。已acquire故障清屏保原链；其它default FW应用、任意stock及未来字体／Drawings消费者只保源码合同，不冒应用全覆盖。

API减少、Private点位下降及图像／功能通过均限上述来源与范围，整体内存／稳态／加载／完整编辑性能目标仍未完成。继续定位加载及工作集开销，先审模型需求链；[LRU退出只读提案两件9478B已归档](../tmp/r86au-scene-only-20261103/lanes/r86av-cold-asset-review/)、wt已清，仅存候选，收益可能0且同Doc恢复代价未证，未授实施。保持优化组合，主目标继续进行。
