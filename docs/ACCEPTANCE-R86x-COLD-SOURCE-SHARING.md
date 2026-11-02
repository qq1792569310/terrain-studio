# R86x限定验收：冻结几何借用与客户端地表紧凑编码

2026-11-02。本轮实际实现、检查及两类构建来源均为`58d1f25d6c104f67bed27a4d6b4029258014c173`，8产品／5测试，无测试后修复；后置维护HEAD不替产品来源。范围见[R86x计划](R86x-COLD-SOURCE-SHARING-PLAN.md)，[R86w封存报告](ACCEPTANCE-R86w-GROUND-FIRST-USE.md)保原。本轮限定优化已验，整体加载／内存目标仍active，仅服务本项目渲染／编辑。

## 集中检查与构建

[原件目录](../tmp/r86x-cold-source-sharing-20261102/)的`verification-summary.json`记录9完整父及全部子项CPU／race一次通过，同源、无FAIL／SKIP／DATA RACE；每模式67个含父PASS行，不能当作67个完整父。

| 包 | 完整父 | 每模式含父PASS行 |
|---|---:|---:|
| mdx | 2 | 2 |
| render | 4 | 37 |
| sceneimport | 3 | 28 |

CPU120秒／race360秒的定向集覆盖Borrow共享与零分配、原输入／Export副本隔离、真实Open共享及旧包、真实client源原级0／1与共享JPEG头裁取、Q+M边界及原回退。原R3真实Vulkan完整父在`gpu-r0`通过，含全部实际flight、旧包与恢复；新Ground GPU仍仅保留ef4历史来源，不冒本源通过。

[生产构建](../tmp/r86x-cold-source-sharing-20261102/product-build-r0/build-result.json)为ready=true、exit0，产物在[独立source槽](../bin/0.17.52/58d1f25d6c104f67bed27a4d6b4029258014c173/r86x-product-r0/)。`memory-build-heap-r0.json`的main-only诊断构建同源exit0，无资源统计overlay或新CPUprofile。

## 正式原图观察

`load-product-r0.json`为completed=true、error=null；PID264876窗口保留。原图Save0，无编辑Save，未挑优重跑。

| 正式同口径单次观察 | ef4／R86w | 58d1f25／R86x |
|---|---:|---:|
| 新进程冷首Presented | 18.422秒 | 17.312秒 |
| 同进程新Doc重开首Presented | 23.594秒 | 22.547秒 |

本次冷／重开分别快6.03%／4.44%，不构成稳定A-B或单项贡献证明；重开安装17.954秒。oldLoading Step／pose各1，前轮各0仅为各次观察值。首Presented token3／sample4，重开新Doc token1；远景camera2／token9／sample11／order3、error=null。

[三PNG目录](../bin/0.17.52/acceptance/r86x-load-product-r0/)含`cold.png`、`repeat.png`、`first-unseen.png`，根已看cold／far，整体观感保持，不冒逐像素或动画全时一致。初始samples仍有已知旧token1 presentation LastError“宿主未成功呈现此帧”、RecoverRequired=false，随后token3成功；本轮未修该旧状态，不称全时无错。

`product-memory-r0.json`是本地18:30:22重开远景后的自然Windows快照，未强制GC；与诊断首帧及Go堆分开。

| 正式远景后自然Windows | ef4／R86w | 58d1f25／R86x | 单次下降 |
|---|---:|---:|---:|
| WorkingSet | 1,043,185,664 B | 991,584,256 B | 4.95% |
| Private | 1,506,267,136 B | 1,494,491,136 B | 0.78% |
| PeakWorkingSet | 1,343,119,360 B | 1,278,603,264 B | 4.80% |

## 独立堆诊断

`memory-heap-r0.json`为completed=true、error无：诊断loaded16.890秒／reopened23.062秒，前ef4为16.953／23.515秒；这不是正式启动计时，不挑诊断最快数替正式结果。

| 诊断阶段 | WindowsBeforeGC WS | WindowsBeforeGC Private | GoAfterGC | Sys | Released |
|---|---:|---:|---:|---:|---:|
| loaded | 865,980,416 B | 1,409,613,824 B | 290,694,456 B | 682,622,976 B | 35,880,960 B |
| reopened | 1,007,738,880 B | 1,513,340,928 B | 292,017,632 B | 1,047,396,352 B | 291,209,216 B |

前ef4的GoAfterGC为310,219,992／328,905,704 B，本次分别下降6.29%／11.22%。WindowsBeforeGC、GoAfterGC、Sys／Released与pprof采样分别解释，不相加，不归某项独占收益；GC仅诊断，不是产品修复，也不能把用户War3约200MB参考当同口径达标。

`loaded-flat.txt`采样282.64MiB（前ef4为294.77）：archiveReadBuffer61.01、compactGroundJPEG15.16、compileClassicGeo15.08、TGA18.52、FWCreateTexture5.28MiB。`loaded-clone-callers`未采到clone不等于0调用；旧ef4同源查询15.46MiB均经Open／registerClassicGeometry，生产源审证明改为只读借用。必要编译几何不与clone相加；旧raw80.03与当前raw61.01＋compact15.16是不同分配项／采样，不能作为精确净节省或归单项全部收益，CPU纹理pending不冒显存。

诊断PID218440先停止，根按`memory-heap-r0-stop-cleanup.json`仅精确清其临时base60,657,685 B后才开始正式观察，不碰原图／证据、不并行两个观察进程。`temp-size-final.json`末次实采64,710,142 B，小于128MiB＝134,217,728 B；未连续监测峰值，不冒全时达标，临时额度不是产品预算。

## 限定结论与未运行范围

本轮保原只读合同、定义ABI／Key、保守报价、runtime最大workspace及作者／Save写集；实现、定向CPU／race、R3实际GPU与正式原图三帧已形成限定检查点，整体性能／内存远未最终完成。没有全仓／FPS矩阵／HTTP编辑Save／KKWE或暂停worktree验证，旧Ground GPU仅保原来源；不因单次波动撤回既有组合。

下一候选是用现main-only加载CPU入口只读定位17／23秒剩余热点，尚未授新源码，不盲扩通用池／页flags／GC调参；其它覆盖／KKWE／worktree保持暂停。

## 2026-11-02字段更正：Sys列实际为HeapSys

原结论：上方独立堆诊断表将loaded的682,622,976 B、reopened的1,047,396,352 B列在Sys表头下。新结论：这两个数实际是HeapSys，原表／原句保持不重写；依据为原件`memory-heap-r0.json`的`snapshots.{loaded,reopened}.go.afterGC`，正确字段如下。

| afterGC阶段 | Sys | HeapSys | HeapIdle | HeapReleased |
|---|---:|---:|---:|---:|
| loaded | 705,812,728 B | 682,622,976 B | 345,866,240 B | 35,880,960 B |
| reopened | 1,071,241,464 B | 1,047,396,352 B | 687,054,848 B | 291,209,216 B |

受影响范围仅该表Sys字段名称及据此读取的内存口径；正式计时、WindowsBeforeGC、GoAfterGC及既有验证来源不变。HeapIdle−HeapReleased为同次afterGC空闲未归还页309,985,280／395,845,632 B，不能与BeforeGC Private作差后称为native占用，也不借此重写旧收益结论。
