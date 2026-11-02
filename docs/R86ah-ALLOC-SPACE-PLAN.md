# R86ah：自然alloc_space调用栈定位

2026-11-03。维护基线`11fec17`，产品沿3a5f381、正式已验沿253bec1；ag自然数据保16b3602来源，不改挂。根已审定本计划并授权一份main-only构建／单PID四阶段自然allocs及规定离线后处理，当前待根执行；仍无产品／接口／测试／GC策略授权，goal仍active，阶段只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

只定位累计分配周转来源；后批参考[新总计划](../tmp/V3-PERF-MEM-LOAD-OPTIMIZATION-PLAN-20261103.md)及[work72资料](../../../war3dll/work72_v3_render_asset_audit/docs/)，须理性核当前source，不把报告建议直接当当前事实，不改这些参考正文。

沿ag main-only request/done hook：自然ReadMemStats之后执行`pprof.Lookup("allocs").WriteTo(file,0)`；记录profile前后UTC／NumGC／LastGC／MemProfileRate及错误。不强制GC，不调GOGC／GOMEMLIMIT／MemProfileRate，不建新生产endpoint或框架。

根仅一份diagnostic构建、一次同源单PID会话，empty→HTTP Open原图loaded→reopened→far各一次profile；启动不带--map，empty无图。逐阶段记当前帧身份前后与同PID Win前后时点，保新Doc／token／sample／camera，不用旧图冒新帧。

自然profile最多落后2个GC周期，按记录采样率解释加权结果；far还含正常帧／placements查询／相机，不能当精确单次相机成本。不把alloc_space当同时live，也不以Private−GoSys差算native／GPU或预填优化收益。

离线仅alloc_space三相邻差（empty→loaded、loaded→reopened、reopened→far）各flat／cum，加必要一条具体callchain；记录真实source、输入／命令／错误与有效范围，不加CPU／race／GPU／全仓或新PNG门，像素沿af原证据。

`tmp/r86ah-alloc-space-20261103/`上限128MiB；EXE／build Go work在`bin/0.17.52/`新槽，runtime work／profile／tmproot在本轮tmp，沿既有CLI与TEST／off环境。无新production／FPS／HTTP编辑Save／KKWE，原图只读Save0，config任何读写stat／文件hash均禁。

ag308160／af308340均已精确停止，不重停；新诊断成功后核EXE停／WaitForExit，仅精确清本轮base，失败保进程，不擅重启。实际构建source按真实记录，不重标旧产品／图像或ag数据，不动暂停旧worktree／无关nul。

定位阶段完成后切换最多3个GPT-6.1 Sol/max子代理，在tmp独立worktree并行施工，兼顾加载／稳态／内存、视觉无大差异且不降低编辑性能；根只分派／性能测试／合并／及时清理已合并的新worktree，不继续代写产品维护。

本轮C为既有连续文档任务，无需worktree；只写2文档后冻结，不碰ignored工具，不Go／运行／Git写／清理／派生，不改AGENTS／旧报告／新总计划正文。根执行调查后，最后仅本计划末／当前表两维护一次收口；规则与并行批次待定位后另安排，不提前写产品／接口。

## 2026-11-03定位结果

[诊断构建](../tmp/r86ah-alloc-space-20261103/memory-build-natural-r0.json)actualsource为`11fec17dca5bbe4314822021349e3cf692c4f0cd`，dirty仅两维护与原`?? nul`，exit0；PID286288四profile completed=true、rate均524288、profileError均空，无强制GC或GOGC／GOMEMLIMIT／MemProfileRate调整。产品3a5／正式253及ag数据不改挂；诊断加载13.329／12.328秒不当生产性能。

自然值与所有时点／帧身份／LastGC见[memory-natural-r0.json](../tmp/r86ah-alloc-space-20261103/memory-natural-r0.json)及[alloc-summary.json](../tmp/r86ah-alloc-space-20261103/alloc-summary.json)；PS汇总+08与原UTC等价。empty profile的NumGC为1→1，其余邻差如下：

| 邻差 | 自然TotalAlloc差（B） | 终点profile NumGC前→后 |
|---|---:|---:|
| empty→loaded | 10,670,491,536 | 79→79 |
| loaded→reopened | 10,163,439,608 | 109→109 |
| reopened→far | 933,983,184 | 112→113 |

以下alloc_space flat为采样加权归属，单位按pprof显示；loaded采样总9868.24MB，不能与自然TotalAlloc强行精确对账。

| 热点 | loaded差 | reopened差 |
|---|---:|---:|
| forkTopology | 3555.89MB／36.03% | 3550.18MB／37.03% |
| MPQ.ReadBuffer | 1096.30MB／11.11% | 1121.09MB |
| Host.captureRenderLights | 979.09MB／9.92% | 945.24MB |
| scheduleChunkBytes | 583.08MB／5.91% | 387.05MB |

[forkTopology list](../tmp/r86ah-alloc-space-20261103/loaded-minus-empty-forkTopology.txt)进一步定位textures677.37MB、sources951.46MB、TextureRequests1.54GB；[后处理记录](../tmp/r86ah-alloc-space-20261103/pprof-postprocess.json)为6个flat／cum加此1个list，共7项exit0。自然profile最多滞后2GC，far writer期间实际发生1GC，且far混合正常帧／placements／相机，不能当精确单次成本、驻留、泄漏或性能收益结论。

诊断286288已核EXE停／WaitForExit，仅清本轮base60,657,685 B，见[natural-r0-stop-cleanup.json](../tmp/r86ah-alloc-space-20261103/natural-r0-stop-cleanup.json)；末次tmp896,202 B／42文件＜128MiB、非连续峰值，Save0。无新production／CPU-race／GPU／PNG／HTTP编辑Save／FPS／KKWE，旧source／旧worktree／nul保持；本轮C连续文档例外至此冻结，后续独立worktree并行安排见[当前表](CONSTRUCTION-PLAN.md#当前状态)，不另建报告。
