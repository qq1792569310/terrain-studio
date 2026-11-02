# R86y：加载纯核限定检查点

2026-11-02。本批源码、定向CPU／race、构建及正式原图cold／reopen／首次远景三PNG观察已完成限定检查点；总体性能／内存目标仍未完成，不称稳定加速或内存优化达成。用户曾短时清除goal，随后已恢复同一goal为active；该停点仅作历史记录，不标complete或paused。

产品来源为`4728b31f03f61f1b302e71f0fc8daf09c1ad00a2`，测试夹具单修为`dab5f43535d27968584ada3759c8aaf83e1d8f8a`，产品不变。原`?? nul`保留，维护提交不替实际source。范围沿[R86y计划](R86y-LOAD-KERNEL-PLAN.md)：A触达页整页复制、C八输出交错IDCT，API／Key／Owned／Copied／COW／预算及生命周期保持，冻结dense oracle不改。

## 定向验证及首轮失败

仅计划中的5完整父及全部子项，CPU120秒／race360秒。最终[验证汇总](../tmp/r86y-load-cpu-20261102/verification-summary.json)和六份result／日志记录如下，每模式30个含父PASS行，不是30个完整父；最终无FAIL／SKIP／DATA RACE。

| 包 | 完整父 | CPU实际来源 | race实际来源 | 每模式含父PASS行 |
|---|---:|---|---|---:|
| cliff | 3 | 4728b31 | dab5f43 | 19 |
| jpegscan | 1 | dab5f43复验 | dab5f43 | 8 |
| render | 1 | 4728b31 | dab5f43 | 3 |

首轮`jpegscan-cpu-r0.log`及result保留：新增15×13四分量输入仅一个MCU，第4分量对应block6纯DC，期望全为135，未满足原非均匀夹具门；不是饱和或产品像素差异。dab5只将宽改17跨两个MCU，消费后续含AC块，未改产品／oracle／共享生成器／断言；仅复验受影响完整JPEG CPU父，另两CPU包保4728原来源，全部race再按dab5执行。

[actual-go-env-r0.json](../tmp/r86y-load-cpu-20261102/actual-go-env-r0.json)记录真实GOENV为空、GOWORK／GOTELEMETRY为off及实际GOTELEMETRYDIR；环境沿完整process设置与TEST_TELEMETRY_DIR，不以环境变量名代替实际记录。

## 构建与CPU诊断

[production构建](../tmp/r86y-load-cpu-20261102/product-build-r0/build-result.json)为ready=true、exit0，[main-only CPU构建](../tmp/r86y-load-cpu-20261102/profile-build-after-r0.json)为exit0，两者实际来源均dab5。独立槽不替换旧产物。

[load-after-r0.json](../tmp/r86y-load-cpu-20261102/load-after-r0.json)为completed=true、profileReady=true，诊断首Presented17.391秒。baseline诊断17.875秒是另一次单次观察，不作正式稳定A-B。R86x正式17.312／22.547秒及Go堆保[原来源](ACCEPTANCE-R86x-COLD-SOURCE-SHARING.md)。

[pprof-after-r0.json](../tmp/r86y-load-cpu-20261102/pprof-after-r0.json)四条后处理命令exit0，来源dab5，复用已有采样而非重采；对应after-flat／cum／jpeg／maintenance-r0.txt。下表为CPU秒，inclusive互相包含，不能相加或当wall节省。

| 单次诊断 | baseline d0d4a85 | 改后dab5 |
|---|---:|---:|
| 窗口／总CPU秒 | 17.47／22.05 | 17.07／21.15 |
| PlanMaintenance | 3.58 | 3.16 |
| prepareTopologyWithSealNative | 2.27 | 2.05 |
| jpegscan.Decode | 5.01 | 5.25 |
| IDCT | 2.16 | 2.42 |
| 旧idctDot／新idctDot8 | 0.82 | 1.13 |
| math.Round | 0.58 | 0.47 |

维护链下降而JPEG／IDCT上升，属于混合观察，不能称JPEG已证加速、稳定A-B或单项贡献；不因一次坏测量回滚组合。

## 正式原图观察与自然Windows内存

[load-product-r0.json](../tmp/r86y-load-cpu-20261102/load-product-r0.json)为completed=true、error=null，实际source为dab5；复用既有production构建，维护文档脏状态不替实际来源。正式PID280000保留可见，原图Save0。

| 正式同图单次观察 | R86x／58d1f25 | R86y／dab5 |
|---|---:|---:|
| cold首Presented | 17.312秒 | 17.875秒 |
| 新Doc reopen首Presented | 22.547秒 | 23.422秒 |

本次单次分别慢3.25%／3.88%，不证明整体已加速或稳定退化，不因一次坏测量回滚组合。重开安装18.875秒，oldLoading Step／pose各0仅为本次采样值，不泛称没有任何步。

cold为token4／sample5，重开新Doc为token1／sample2；far为camera2／token9／sample11／order3、error=null。[三PNG目录](../bin/0.17.52/acceptance/r86y-load-product-r0/)含cold.png、repeat.png、first-unseen.png，根通过view_image亲看cold／far，整体保持，未逐像素核对。

旧token1 presentation提示仍有：加载samples在17.359秒lastError为“画面更新失败：宿主未成功呈现此帧”，renderError为Stage=presentation／Token1／Sample2／RecoverRequired=false；17.875秒lastError已空而renderError仍保旧头，成功cold记录为token4／sample5，farerror=null。本轮未修旧提示，不称全时无错。

[windows-product-r0.json](../tmp/r86y-load-cpu-20261102/windows-product-r0.json)为本地19:17:50远景后的自然快照，forcedGC=false；与CPU诊断及Go堆分域。

| 自然Windows单次快照 | R86x | R86y |
|---|---:|---:|
| WorkingSet | 991,584,256 B | 970,256,384 B |
| Private | 1,494,491,136 B | 1,558,892,544 B |
| PeakWorkingSet | 1,278,603,264 B | 1,237,704,704 B |

两次观察时点不同，Private未下降，不能称内存优化达成。没有本轮Go堆新测，旧堆样本不贴新source；无本轮独立GPU门／FPS／全仓／HTTP编辑Save／KKWE，旧GPU保原来源、不冒本源通过。

## 进程、临时目录与后续边界

诊断PID231388在observer尾仍running=true；[清理记录](../tmp/r86y-load-cpu-20261102/after-r0-stop-cleanup.json)为absentAtCleanup=true、stoppedByRoot=false、removed=[]，原因未定，不能记为根已终止或自行断言崩溃。旧R86x PID264876与CPU baseline PID291368的停止记录保各自来源。

[正式观察后末次tmp记录](../tmp/r86y-load-cpu-20261102/tmp-size-product-r0.json)为64,285,648 B／148文件，小于cap134,217,728 B；排除config，未连续监测峰值，不冒全时达标。先前closure-tmp-size.json的3,444,756 B仅中途时点，不作最终值；这里只引用根既有记录，文档owner未新增运行／测量或清理。

R86y限定源码／CPU／race／构建／原图观察检查点已完成，总体性能／内存目标仍未完成，goal保持active。后续仅可只读研究JPEG累加循环开销与palette编码保留，尚未授权新产品；不新建轮次或自动实施。owner维护落盘后冻结给根审，源码与测试保持，其它覆盖／KKWE／worktree不动。唯一当前状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。
