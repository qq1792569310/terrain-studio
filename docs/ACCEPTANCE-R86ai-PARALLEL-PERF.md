# R86ai／R86aj／R86ak 并行优化限定验收

2026-11-03。本批减少重复目录复制、调度编码与高频状态读取的分配，限定检查和组合原图／编辑观察已形成；单次加载更快，进程Private未下降，内存目标仍未达成。唯一阶段见[当前表](CONSTRUCTION-PLAN.md#当前状态)，总体目标仍 active。

## 实现、正确性与来源

组合主线及production／main-only／bench／正式观察actualsource均为 `69ade14baa090f20f1c4913c6dcfff9f1e5c5bb8`；[正式构建](../tmp/r86ai-parallel-perf-20261103/product-build-r0/build-result.json)ready=true／exit0，[main-only构建](../tmp/r86ai-parallel-perf-20261103/memory-build-after-r0.json)exit0，tracked clean仅??nul。正式原件source.commitMatchesWorktree=false因nul，productDiff0且before／after preserved，不能称全工作区clean。原图只读，Save0，不改版本0.17.52、第三方、GC策略或既有暂停worktree／无关nul；后续维护HEAD不重标实际构建。

| lane与实际改动 | 实现及定向验证source | 每模式完整父／含父PASS | 归档原件 |
|---|---|---:|---|
| [R86ai](R86ai-TOPOLOGY-COPY-PLAN.md)：冷固定模型只建本次增量目录，保原读取／身份／预算／失败零发布，热provider与旧完整fork不变 | `7030074e10f9f4ff4593f0302a9f321bdcb90a3b` | 9／40 | [CPU／race汇总](../tmp/r86ai-parallel-perf-20261103/lanes/r86ai/r86ai-topology-copy-20261103/verification-summary.json)、[归档回执](../tmp/r86ai-parallel-perf-20261103/lanes/r86ai/root-archive-receipt.json) |
| [R86aj](R86aj-SCHEDULE-ALLOC-PLAN.md)：174B调度键编码用同步局部缓冲，保完整字节／SHA及页语义 | `6340c758bbcc46810604fe43affaed7c4e8d3fd3` | 11／49 | [cliff CPU](../tmp/r86ai-parallel-perf-20261103/lanes/r86aj/tmp/r86aj-validation/cliff-cpu-r0-result.json)、[editdoc CPU](../tmp/r86ai-parallel-perf-20261103/lanes/r86aj/tmp/r86aj-validation/editdoc-cpu-r0-result.json)、[归档回执](../tmp/r86ai-parallel-perf-20261103/lanes/r86aj/root-archive-receipt.json) |
| [R86ak](R86ak-FRAME-ALLOC-PLAN.md)：V3高频消费者改读同锁窄状态，完整查询保原能力；FW灯／相机不改 | `d1a8a5fa885b471b4bb160e322403b33b5d871e1` | 12／54（12父＋42子） | [CPU／race汇总](../tmp/r86ai-parallel-perf-20261103/lanes/r86ak/correctness-summary-r0.json)、[归档回执](../tmp/r86ai-parallel-perf-20261103/lanes/r86ak/root-archive-receipt.json) |

各lane批准的CPU／race均首遍exit0、无FAIL／SKIP／DATA RACE及产品修复；这不是一次组合完整矩阵。实际环境、逐命令参数、原执行worktree及UTC保归档；真实GOENV空、GOWORK／GOTELEMETRY off、GOTELEMETRYDIR沿原r76 TEST目录。根实际归档12／15／21件后核祖先、无force移除三个已合新worktree，旧暂停worktree保持；本报告不指向已删除worktree取证。

## 定向性能与编辑保护

下表各指标独立取三次中位，单位依次为ms/op、B/op、allocs/op，不选最好值。基础8项before为 `11fec17`＋仅ah两维护dirty；拓扑编辑和schedule before为 `5353268`（仅计划／规则，产品仍3a5），各唯一冻结bench overlay首遍编译／执行exit0。after六组均actualsource69ade14、tracked clean仅??nul、exit0；原值与中位见[benchmark-summary](../tmp/r86ai-parallel-perf-20261103/benchmark-summary.json)，[基础before](../tmp/r86ai-parallel-perf-20261103/edit-bench-before-r0.log)、[拓扑before](../tmp/r86ai-parallel-perf-20261103/edit-bench-topology-before-r0.log)、[schedule before](../tmp/r86ai-parallel-perf-20261103/edit-bench-schedule-before-r0.log)及同目录六组after log／result保原件。

| 同fixture项目 | before中位：ms／B／allocs | 组合after |
|---|---:|---:|
| Resident Height／320 | 0.207400／4,906／62 | 0.219351／4,948／62 |
| Resident Placement／320 | 0.004785／2,813／27 | 0.004908／2,813／27 |
| Resident Height／30000 | 0.181590／4,912／62 | 0.182728／4,887／62 |
| Resident Placement／30000 | 0.003164／2,811／27 | 0.003262／2,811／27 |
| 连续height raise | 0.429500／24,192／175 | 0.428489／24,194／175 |
| 连续height lower | 0.335365／22,125／174 | 0.325982／22,103／174 |
| 连续height plateau | 0.425354／22,346／165 | 0.400279／22,326／165 |
| 连续height smooth | 0.479180／24,265／175 | 0.454716／24,226／175 |
| 真实Compile／Bind拓扑目录下cliff Begin／Stamp／End＋Undo | 31.454608／11,941,392／217,973 | 30.788729／11,941,490／217,973 |
| ScheduleEpoch | 119.307267／88,262,144／1,059,344 | 54.479257／17,487,000／72,975 |

同69ade14固定输入对照：冷fork单1024项Full／Delta中位1,414,834→7,360 B/op、45→10 allocs/op（0.912409→0.003037ms），非完整实际预热；render完整／逐帧状态19,520→1,088 B/op、3→2 allocs/op（4.596→0.4661μs）；菜单完整状态／两标量17,304→0 B/op、8→0 allocs/op（5.699→0.01221μs）。只代表相应消费者，不外推整帧FPS。基础8项allocs/op不变、时延分布大体重叠；局部bench与三次中位不能证明全部编辑无退化或稳定尾延迟。

真实HTTP [before](../tmp/r86ai-parallel-perf-20261103/edit-before-r0.json)沿旧正式253bec1／PID7084，[after](../tmp/r86ai-parallel-perf-20261103/edit-after-r0.json)沿69ade14／PID309904，均completed=true。沿现accept.Client读取中心7×7、取实际既存CliffID／rules，cliffRaiseOne Begin→单Stamp→End→Undo四成功新帧，9点变化、Undo局部49点完整7B恢复、Save0；[输入对照](../tmp/r86ai-parallel-perf-20261103/observation-summary.json)的rect／world／CliffID／rulesID／before全部true，不全图扫描。Stamp terminal／Presented为1.219／1.219→0.813／0.828s，Undo0.938／0.953→0.812／0.828s；同100ms轮询、各单次，不外推稳定延迟或全部编辑。旧PID已核EXE停／WaitForExit，仅清base60,657,685B，[回执](../tmp/r86ai-parallel-perf-20261103/edit-before-r0-stop-cleanup.json)；新正式进程保留，不Redo／Recover／Save。

## 自然分配与正式原图

自然before保[R86ah实际source11fec17](R86ah-ALLOC-SPACE-PLAN.md)；after一次main-only构建exit0、actualsource69ade14，PID310440四profile completed=true，无强制GC或参数调整。[natural-comparison](../tmp/r86ai-parallel-perf-20261103/natural-comparison.json)保原整数、Go／Win时点、NumGC／LastGC、帧身份和采样前后，PowerShell的+08时区与raw UTC等价，不冒精确同账。

| TotalAlloc邻差，B | before | after |
|---|---:|---:|
| empty→loaded | 10,670,491,536 | 6,122,921,864 |
| loaded→reopened | 10,163,439,608 | 6,212,766,184 |
| reopened→far | 933,983,184 | 862,355,576 |

after loaded／reopened／far自然HeapAlloc为288,424,216／378,345,144／429,882,352 B（含未回收），GoSys为690,739,448／1,017,536,760／1,017,536,760 B；对应Win snapshotAfter Private为1,353,814,016／1,384,816,640／1,406,492,672 B，仍约1.4GB，未证显著进程内存下降。before loaded forkTopology采样flat3555.89MB；新loaded top显示其约0.11GB，FW灯1.11GB、MPQ1.09GB仍居前，沿pprof单位不强填精度；[6个邻差flat／cum后处理](../tmp/r86ai-parallel-perf-20261103/pprof-postprocess-after-r0.json)exit0，不新采CPUprofile或list。

自然allocs默认rate524288、最多滞后两个GC；累计周转不是同时驻留或泄漏，inclusive不相加，far含正常帧／placements／相机，不归单次相机。HeapIdle−HeapReleased只代表Go idle未还部分，Private−GoSys不能精确差算native／GPU；不把函数移出top归零或将某项分配下降当等量Private收益。

诊断loaded／reopened11.750／11.750s不当production速度。根已核PID310440实际EXE、停止／WaitForExit，仅清本轮base60,657,685B后才正式，[停止回执](../tmp/r86ai-parallel-perf-20261103/memory-after-r0-stop-cleanup.json)。[正式load](../tmp/r86ai-parallel-perf-20261103/load-product-r0.json)／[观察汇总](../tmp/r86ai-parallel-perf-20261103/observation-summary.json)completed=true，PID309904保留；cold13.156／reopen11.360／install7.266s，对[R86af实际253bec1](ACCEPTANCE-R86af-PATHING-FLAGS-REUSE.md)14.782／12.828／8.734s，首开／重开单次分别约快11.0%／11.4%，不当稳定A/B或某lane独占收益。loading capture429，旧图Step／pose采样0／0；cold Scene1 token4／sample5，新Doc repeat Scene2 token2／sample3，far camera2 token10／sample12／order3、error=null。

三PNG：[cold](../bin/0.17.52/acceptance/r86ai-combo-load-product-r0/cold.png)、[repeat](../bin/0.17.52/acceptance/r86ai-combo-load-product-r0/repeat.png)、[far](../bin/0.17.52/acceptance/r86ai-combo-load-product-r0/first-unseen.png)。根实看旧／新cold及far四图，整体观感无较大变化，只有细小动态粒子时点差；非War3原机配对、全覆盖或逐像素相同。模型scalar逐项与旧af一致：SampledInstances5945／VisibleGeosets119，Q20 5026／Q24 5266均collected=accepted、truncated0；只证这些统计／图像。

[正式自然Win](../tmp/r86ai-parallel-perf-20261103/windows-product-r0.json)在远景后、编辑前UTC2026-11-02T19:02:56.1841918Z、forcedGC=false：Private1,554,010,112／WS948,285,440／PeakWS1,169,002,496 B；旧af为1,463,209,984／1,014,337,536／1,187,610,624 B。新Private该点高90,800,128 B（约90.8MB），时点不同，不称整体内存改善；自然far Private1,406,492,672对旧1,397,121,024 B也基本未降。累计分配减少没有兑现为同量Private下降，驻留／FW／泄漏根因尚未证，内存目标仍未完成；不重复采样或调GC迎合结果。

[末次tmp](../tmp/r86ai-parallel-perf-20261103/tmp-size-after-r0.json)65,721,900 B／238文件＜128MiB，含仍运行正式进程的只读base，非连续峰值；保版本化EXEs、正式窗口、证据及共享cache。三个开发wt已清，本docwt由根合并后受控移除。

## 限定范围

本次只维护报告及当前表，不改源码、测试、接口、D01／D02或旧报告，不Go／运行／清理／派生，不碰config或文件hash。未新CPUprofile／heap／独立GPU fixture／全仓／普通FPS／HTTP编辑Save／Redo／Recover／保存冷开／failed Open／KKWE；旧GPU／失败恢复／afterGC堆保原source。不承诺所有加载时点无旧提示或遮挡／resize后的旧画面。加载、分配及直接编辑有本批限定证据，稳态FPS、整体内存目标及全面原生一致性仍未完成。

[build work清理](../tmp/r86ai-parallel-perf-20261103/build-work-cleanup.json)仍余1处：首次原生Remove-Item -Recurse因权限／隐藏只读属性拒绝，后续Force递归重试被自动审批拒绝，实际只返回blocked by policy，第二条命令未执行。根已单独告知用户，未绕过／再删／请求权限；这不是产品失败，但清理未完成。该目录与本docwt正常合并／移除分开，不能称全部清理完成。
