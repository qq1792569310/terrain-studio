# R86af：单次flags输入复用限定验收

2026-11-03。产品实现来源`3a5f38113570a20e8c927878cc4fc7ab2bdedfca`，无产品修复；必要两测试修复与两维护保存为`253bec1a2e3b0be7a83f1ace0f79c7b984dc85a3`。两构建、CPU诊断与正式观察actualsource为253bec1，原`?? nul`保留，整体goal仍active。

按[R86af计划](R86af-PATHING-FLAGS-REUSE-PLAN.md)完成限定验收：唯一产品pathing_terrain.go，测试为原两文件及必要special_pathing_test.go夹具修正。局部复用不跨flags，不改WPM合同／API／INTERFACES／D02。

## 验证组合与来源

[verification-summary.json](../tmp/r86af-pathing-flags-reuse-20261103/verification-summary.json)按名称保最新，CPU／race各8完整父、49个含父PASS，最新无FAIL／SKIP／DATA RACE；不代表整8父同一次exit0或首遍通过。

| 记录 | 实际来源及范围 | 结果与保留边界 |
|---|---|---|
| r0 CPU／race | 3a5f381，原8父 | 命令exit1；6完整父通过，R2／R9失败，原件不改 |
| r1 CPU／race | 3a5f381＋仅R2／R9两测试输入M | 仅复验这两个完整父，均exit0；其它6父保r0来源 |
| baseline R9 | host 3a5f381＋R2输入M，叠旧a24a6b3单产品文件 | 仅R9同line198失败，非额外产品采样；[原件](../tmp/r86af-pathing-flags-reuse-20261103/baseline-r9-r0-result.json)保留 |

R2只补Ground[1].Walkable=0，独立want1d不改；R9仅修未BindTerrainRuntime、raw Height skipTerrain夹具的Touched=false，far／dirty／revision／UndoRedo／全部WPM期望保持，不冒真实M。新增未知位拒绝来自NativePointView真实Record→Apply；合法Stage成功读取另证保先前错误／零发布，不冒直接Stage getter未知位取证。

[实际环境](../tmp/r86af-pathing-flags-reuse-20261103/actual-go-env-r0.json)沿r0记录：GOENV空，GOWORK／GOTELEMETRY off，GOTELEMETRYDIR为r76实际原TEST目录。[production构建](../tmp/r86af-pathing-flags-reuse-20261103/product-build-r0/build-result.json)ready=true／exit0，[main-only构建](../tmp/r86af-pathing-flags-reuse-20261103/profile-build-after-r0.json)exit0，均actualsource 253bec1，不把组合验证重标为同一新source全跑。

## 单次重开CPU

[reopen-after-r0.json](../tmp/r86af-pathing-flags-reuse-20261103/reopen-after-r0.json)记录cold14.968／install8.375／Ready12.688秒；profile仅reopen前至新Doc安装，Ready不纳窗口。诊断old token3→4、Step3→3、pose5→5，已有flight一帧符合合同。

| 单次诊断 | R86ae／d4e70b3 | R86af／253bec1 |
|---|---:|---:|
| 窗口／总CPU秒 | 10.09／12.03 | 8.42／9.93 |
| BindPathingRules累计CPU秒 | 1.97 | 0.83 |
| point累计CPU秒 | 1.38 | 0.48 |

[after-pathing](../tmp/r86af-pathing-flags-reuse-20261103/after-pathing-r0.txt)保BindPathingRules0.83／rebuildAll0.80／flags0.80／point0.48；本轮worker7.87／load7.73／prepare6.59／prewarmSpecial3.33 CPU秒。inclusive不相加，不当独占wall收益或稳定A-B；旧allowed体已并入flags，不能以旧函数名消失宣称0调用。

[pprof-after-r0.json](../tmp/r86af-pathing-flags-reuse-20261103/pprof-after-r0.json)三条后处理exit0且有效。旧正式281528的核EXE停止记录见[prior-product-stop](../tmp/r86af-pathing-flags-reuse-20261103/prior-product-stop.json)；诊断309836核实际EXE停止、WaitForExit后仅清本轮base60,657,685 B，见[stop-cleanup](../tmp/r86af-pathing-flags-reuse-20261103/after-r0-stop-cleanup.json)，之后才正式观察。

## 正式原图与自然Windows

[load-product-r0.json](../tmp/r86af-pathing-flags-reuse-20261103/load-product-r0.json)与[observation-summary.json](../tmp/r86af-pathing-flags-reuse-20261103/observation-summary.json)source=253bec1／completed=true，PID308340保留可见、Save0。cold14.782／reopen12.828／install8.734秒，对R86ae15.265／13.312／9.250为单次观察，不作稳定A-B或与CPU秒等额归因。

cold token4／sample5，repeat新Doc token2／sample3，far camera2／token9／sample11／order3、error=null。[三PNG目录](../bin/0.17.52/acceptance/r86af-load-product-r0/)含cold.png、repeat.png、first-unseen.png；根亲看cold／far整体保持。

cold模型统计同前：SampledInstances5945、VisibleGeosets119，Q20 collected／accepted均5026、Q24均5266，两truncated均0；只证这些统计与图像。Busy429，正式old token8→9、Step／pose各＋1；未新测failedOpen或任意resize，沿R86ac原source失败恢复，不称全时无旧presentation提示。

[windows-product-r0.json](../tmp/r86af-pathing-flags-reuse-20261103/windows-product-r0.json)为本地11-03 01:35:07远景后、无failedOpen自然快照，forcedGC=false，对前轮同名阶段：

| 字段 | R86ae | R86af |
|---|---:|---:|
| WorkingSet | 954,830,848 B | 1,014,337,536 B |
| Private | 1,460,789,248 B | 1,463,209,984 B |
| PeakWorkingSet | 1,193,615,360 B | 1,187,610,624 B |

Private基本持平，未证内存改善或原生达标，WS不硬归因；无新Go堆、不差算native。[末次tmp记录](../tmp/r86af-pathing-flags-reuse-20261103/tmp-size-product-r0.json)为63,984,040 B／130文件＜134,217,728 B，排除config、非连续峰值。

无新heap／GPU门／全仓／FPS／HTTP编辑Save／KKWE，不改FW／GC／版本或暂停worktree，旧证据各保原source。整体目标未完成，后续只读候选及授权只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。
