# R86as／R86at 发布链限定检查点

2026-11-03。主目标继续进行，整体加载／稳态／Private／完整编辑性能尚未达标，不暂停或标完成。唯一阶段见[当前表](CONSTRUCTION-PLAN.md#当前状态)，本报告保留各实际来源、失败原件与限定收益，不用机制bench替代产品目标。

## 来源与实际改动

本维护wt base58f55c3，仅改本报告及施工表。R86at实现／正确性actual7323ff8，结果678cf4d及链接修正3d1d664合至58f55c3；R86as实现e87，f0293dca3ab0d42682a14b70e60ac7b1474964dc仅R43夹具／计划更正，结果94e10c72870c16056304109f9e12e160ad95bac5合至 `9d5ec430af74a751e92fc9481cd4486e3f4e2f46`。最终EXE实际9d5，维护HEAD不重挂旧证据。

| 项目 | 产品范围 | 保持边界 |
|---|---|---|
| [R86at](R86at-PRE2-PUBLICATION-PLAN.md) | 增加只读BorrowEmitter，避免只读消费者复制 | 原Emitter copy／预算／WarmClone保持，不跨Open缓存 |
| [R86as](R86as-FRAME-PUBLICATION-PLAN.md) | 共享只读ObjectID索引＋独立Node／Scalar列；Observation值返回；同次rootCount一次 | 三产品从e87未变，Scalar不因reframe保活旧Node；160→96B仅逻辑示例，不冒实际Go堆 |

## 定向正确性与夹具修正

R86at原owner因远程压缩容量错误终止、未启动Go；新同Sol／max验证者接手，在7323 clean执行mdx1＋render4＝5父0子，CPU／race四命令首遍exit0。[18件30228B含原清单已实归档](../tmp/r86as-publication-perf-20261103/lanes/r86at/root-archive-receipt.json)，不把代理中断算产品失败或冒原owner已测试。

| R86as批次 | CPU／race实际范围与结果 |
|---|---|
| r0 | 各5父20子通过；旧相对expected缺失使相应R46／R43分支未达产品，失败原件保留 |
| r1 | 路径只读适配后完整R46通过；R43暴露旧len目录前提及缺R53环境，不冒产品修复 |
| r2 | 补环境、仅复验完整R43，各1父2子通过 |

根已核db5旧scalarObjectFor允许node-only；f029只改R43单断言，核目标GEOS scalar state／result为nil，不禁合法node，全部gold及后续消费者保持。按父／子名称取最新，CPU／race各7父23子通过，不冒一次首遍七父全绿；源码三产品不变，原失败不覆盖。

[R86as 33件232414B含原清单已实归档](../tmp/r86as-publication-perf-20261103/lanes/r86as/root-archive-receipt.json)。gofmt调用后的回执因PSScriptRoot错误未保存exit，不能补造0；未重复fmt其它Go。组件各保实际执行来源，不拼成一次组合全矩阵。

## 两个固定机制bench

根统一执行，两组都保三次原值及各自中位；它们是不同case，不相加，不推整帧／FPS／Private。

| 入口与身份 | 中位ns/op before→after | 中位B/op／allocs/op |
|---|---:|---|
| [PRE2 getter](../tmp/r86as-publication-perf-20261103/pre2-borrow-comparison-r0.json)：actual7323／status[]，同snapshot778行／776非空／3104 Live、input111744B | 126966→41433 | 111746→0B／776→0alloc，仅getter扫描层 |
| [128合法普通实例实际publish＋成功回执](../tmp/r86as-publication-perf-20261103/ordinary-publication-comparison-r0.json)：两组actualf029／status[] | 876610→827201，区间重叠，不称稳定加速 | 432167→377387B（少54780，约12.7%）／2012→1886alloc（少126） |

普通publish before为同HEAD＋Git db5旧三产品＋同固定fixture，after为当前产品及同fixture。raw／result仍在旧round的edit-bench-r86at-paired-r0及edit-bench-r86as-{before,after}-r0各原件，不能因所在目录旧而换来源。

## 真实产品、图像与编辑

R86at单项[production构建](../tmp/r86as-publication-perf-20261103/r86at-product-build-r0/build-result.json)actual58f，首次readytrue／exit0；[smoke](../tmp/r86al-residency-20261103/edit-r86at-smoke-r0.json)只一次冷开＋HTTP四动作，9点／Undo49×7B及新帧通过Save0，是功能run而非性能A/B。[far观察](../tmp/r86as-publication-perf-20261103/r86at-visual-r0.json)设旧1eb视角后捕获，根亲看整体无明显差异、RenderError null。

最终组合[production构建](../tmp/r86as-publication-perf-20261103/combo-product-build-r0/build-result.json)actual9d5，首次readytrue／exit0；[EXE](../bin/0.17.52/9d5ec430af74a751e92fc9481cd4486e3f4e2f46/r86as-combo-product-r0/terrain-studio-kaiju-v3-0.17.52.exe)沿版本新source槽。正式脚本沿旧目录，[load-r86as-combo-product-r0](../tmp/r86al-residency-20261103/load-r86as-combo-product-r0.json)completed，来源仍actual9d5。

| 实际正式source | cold／reopen／install s | 限定范围 |
|---|---:|---|
| 1eb旧正式 | 12.235／10.359／6.750 | [R86ap已封来源](ACCEPTANCE-R86ap-RENDER-PERF.md) |
| 9d5最终组合 | 13.203／10.844／7.250 | 单次均更慢，不能称本批加载已加速；oldLoading Step／pose各0 |

[cold](../bin/0.17.52/acceptance/r86ao-load-r86as-combo-product-r0/cold.png)、[repeat](../bin/0.17.52/acceptance/r86ao-load-r86as-combo-product-r0/repeat.png)、[far](../bin/0.17.52/acceptance/r86ao-load-r86as-combo-product-r0/first-unseen.png)均生成，根看cold／far与旧对应图整体无明显差异；这不等逐像素、全覆盖或War3原机配对。

[自然Win](../tmp/r86as-publication-perf-20261103/windows-combo-product-r0.json)UTC2026-11-02T23:24:24.8731991Z：Private1,556,062,208／WS969,740,288／PeakWS1,110,786,048B；旧1eb Private1,488,613,376B也仅单点。当前没有实测整体内存下降，不挑WS掩盖Private，不与GoSys差算native／GPU，内存目标仍未达。

[真实编辑](../tmp/r86al-residency-20261103/edit-r86as-combo-r0.json)completed，四动作新帧／9点／Undo49×7B恢复、Save0；[combo-edit-comparison](../tmp/r86as-publication-perf-20261103/combo-edit-comparison-r0.json)确认rect／world／CliffID／rulesID／before与1eb同输入。观察stamp .953／Undo .734s，Job queue→Presented .713010／.590355s，单次不宣称全面无退化，也不抹去旧内部呈现时延偏差。

## 临时软目标压力观察

仅同旧1eb EXE子进程设GOMEMLIMIT=512MiB（Go软目标，非产品硬预算），[load-soft512](../tmp/r86al-residency-20261103/load-r86as-soft512-r0.json)cold12.125／reopen13.516／install9.891s；[Win压力点](../tmp/r86as-publication-perf-20261103/windows-pressure-r0.json)Private1,297,817,600B。重开更慢，不采用固定GC产品策略；未补编辑测量，未改产品／父环境／原图，仅用于归因，不混进两源码收益。

## 运行、清理与未完成事项

最终PID201616保运行及只读base，EXE仍actual9d5。305820见[r86at-product-stop](../tmp/r86as-publication-perf-20261103/r86at-product-stop-r0.json)，压力311020见[pressure-stop](../tmp/r86as-publication-perf-20261103/pressure-stop-r0.json)，原15492见[prior-default-stop](../tmp/r86as-publication-perf-20261103/prior-default-stop-r0.json)：均核EXE停／WaitForExit／精确清ownbase，不冒旧formal仍活。

已合开发wt及时清；R86at正确性及paired bench两处Go work、R86as两bench与[两个产品Go work](../tmp/r86as-publication-perf-20261103/product-build-work-cleanup-r0.json)均NoForce成功。R86as correctness因OS权限／隐藏只读拒绝保留不重试，原四＋本处共五残留；旧自动审批事件沿原报告，不混成此次自动拒绝。本docwt待根审合后清。

[tmp-size-r0](../tmp/r86as-publication-perf-20261103/tmp-size-r0.json)仅新round 6,442,154B／248files＜128MiB、非连续峰，最终formal base在旧round，不说该数字含它。newround为tmp/r86as-publication-perf-20261103，oldround为tmp/r86al-residency-20261103，各原件按实际来源保留。

本维护只两文档，不Go／产品／采样／清理／派生、主树或旧wt写入，不访问FW／config、不算文件hash；不改接口／规则／旧报告。原图Save0，未新增Save／Redo／Recover／KKWE矩阵，保既有组合及其它暂停范围。

下一步仍核实际大内存与稳态；FW scene-only初始化仅源审提案待根审，未授权修改／应用FW或gitlink、未Go，不预填可行性或收益。视觉与编辑性能仍为硬条件，整体目标继续进行，不能用本限定检查点替代完整性能目标。
