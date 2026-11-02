# R86ab：重开至安装的单次CPU调查

2026-11-02。维护基线`fb620ded28ae93e02a694fde563b2921c46dee61`，继承产品`d5d6a647f2db565984be5a957d9358cd631a87ba`，原`?? nul`保留。阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)；goal保持active，原图Save0，其它覆盖／KKWE／worktree暂停。本轮只调查，不授产品或接口。

## 原因与窗口

B已源码确认R86n只冻结old Step／pose；正常view下Host仍条件性逐帧Capture／buildPass／appendNativeModels、非HostVisible staging上传及Draw。尚未量其开销，不能从安装13与18秒直接归因；纯ClassicDefinition跨Prepare共享候选暂存，先区分资源重复准备与旧图持续绘制。

根复用现main-only CPU build／probe入口，仅在ignored cmd main overlay增加request／started／stop标记。单PID先完整打开原图，再在发reopen前开始采样，到state.DocID换为新Doc、已安装时停止；保留随后Ready观察，但不纳入该profile窗口。仅一次，不扩CPU矩阵。

记录actual构建source、请求／开始／停止标记及窗口，oldDoc token／Step／pose首尾、DocID切换／安装时点和随后Ready状态。旧图绘制与资源准备按真实调用链分别看；CPU采样不量GPU时间，不把cgocall当GPU，不把inclusive项相加或当独占节省。

## 工具、产物与边界

采样前根先核旧正式PID303512／EXE再停；full-off工具环境完整继承原配置。`tmp/r86ab-reopen-cpu-20261102/`上限128MiB，覆盖reopen两份base并存峰值；诊断EXE及go-work放`bin/0.17.52/verification/`新槽。来源按actual构建SHA记录，不因维护HEAD变化重构，不替换旧产物／证据来源。

无产品改动／测试／GPU门／正式新PNG／Go堆／CPU矩阵，不自动建缓存、抑制旧图绘制或改FW／GC；不新增公开API或下一产品轮次。旧R86aa报告保形成时记录。

## 白名单与后续

C仅写本计划及`docs/CONSTRUCTION-PLAN.md`顶部；root只扩既有ignored临时入口并执行上述单次诊断，产品／测试／接口／D-01／D-02／AGENTS／版本保持。两文档可作为独立调查记录保存，CPU结果形成后根再裁具体计划；候选不能提前授源码。

文档owner不Go／gofmt／test／build／run／Git／清理／派生／config读写stat或文件hash；落盘后冻结等结果，不新增调查或记录工具。

## 2026-11-02单次调查结果

实际source为`fb620ded28ae93e02a694fde563b2921c46dee61`、产品仍`d5d6a647f2db565984be5a957d9358cd631a87ba`，单main-only CPU构建exit0、仅ignored cmd main overlay扩展。原件在`tmp/r86ab-reopen-cpu-20261102/`的reopen-reopen-r0.json、reopen-cum-r0.txt／reopen-host-r0.txt；窗口17.82秒／41.61 CPU秒，仅发reopen前至安装，之后Ready不纳采样。JSON cold17.985／install17.750／Ready22.125秒分别保其口径。

旧Doc在loading期间token3→1568（＋1565），Step／pose各＋1。CPU inclusive为Host.Render15.56、Capture13.17、appendNativeModels12.74、nativeExecutables7.52秒；worker16.86／load16.81／sceneimport14.63、gcBg6.49、currentColdCounter5.58秒。各项包含不相加，不当GPU时间、独占贡献或wall节省；原资源等待门冻结Step／pose仍允许大量旧图构包／绘制，暂停旧出包成为后续设计候选，currentColdCounter只记次候选。

诊断PID207884已由根停止，仅精确清本轮base60,657,685 B，见本轮reopen-r0-stop-cleanup.json。无产品／测试／正式新PNG／新堆，旧报告保原来源；本轮只收口原两文档，根保存调查检查点后再审具体统一加载谓词，未授产品／接口，不提前写下一产品计划。
