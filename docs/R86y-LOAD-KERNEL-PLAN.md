# R86y：加载页复制与八输出IDCT纯核

2026-11-02。维护基线`d0d4a85d9f311b2af595744cfe40095b439065db`，实际继承产品`58d1f25d6c104f67bed27a4d6b4029258014c173`，原`?? nul`保留；维护HEAD不替产品source，[R86x报告](ACCEPTANCE-R86x-COLD-SOURCE-SHARING.md)及旧GPU保原来源。根已审定并整批授权A／C完整实现，集中验收待做；goal仍active，仅本项目渲染／编辑，保持既有组合，其它覆盖／KKWE／worktree暂停。

## 不变的合同与证据边界

本轮只改既有纯核计算方式，API、键、预算、常驻表示及生命周期不变，沿现[接口](INTERFACES.md)、[D-01渲染行为](RENDER-BEHAVIOR.md)、[D-02编辑保存依赖](EDIT-SAVE-DEPENDENCIES.md)；不机械新增合同条目，不改这三份文档。作者／旧页／分支／checkpoint／旧flight与输入只读隔离保持，原图Save0。

已有main-only加载CPU诊断构建来源为`d0d4a85d9f311b2af595744cfe40095b439065db`，原件在`tmp/r86y-load-cpu-20261102/`：采样窗口17.47秒、22.05 CPU秒，诊断首Presented17.875秒，不冒正式结果。`cpu-cum.txt`中BLP／JPEG 5.26、jpegscan.Decode 5.01、decodeBlock 4.55、IDCT 2.16秒；IDCT包含dot 0.82和Round 0.58秒。pageApply的指针实例0.47、uint8实例0.43秒也只是各自inclusive，不能与上游相加或当可省wall。R86x正式cold17.312／reopen22.547秒仅单次参考，不构成稳定A-B，不从不同窗口差值归因现有组合。

## A：触达页只定位一次并整页复制

`pageApply`当前为每个触达页新建256项数组，再逐项调用`pageGet`，同一页重复遍历原树。改为每页只定位一次原叶，存在原页时以数组赋值复制完整256项，缺页保持新数组零值，再应用本次values；仍按原次序交`pageInstall`封页，不修改原页或未触达分支。

原Key编码、OwnedBytes、CopiedBytes及目录复制公式保持，不因减少查询次数缩减原声明或COW粒度，不新增页池／缓存／owner。测试在原R6父补同页多写／跨页／缺页、全部旧项保留、旧原页与未触达分支共享，以及Key／Owned／Copied和失败／checkpoint隔离；独立期望先冻结，不能由got回填。

## C：八个输出交错累加IDCT

复用原`idctWeights`，将每行／列逐输出的八次单输出dot改为一次私有八输出计算：按u=0…7读取一个输入，交错更新八个独立累加器，返回八个结果。每个输出仍保原u顺序、逐项乘加及最后`math.Round`；不改权重，不引FMA／对称重组或近似舍入。

整块DC嵌套公式、零AC行、仅第零频率行广播及反量化后非零掩码保持；熵读取、restart、边缘MCU消费、坏数据检查、渐进／多扫描回退及BLP完整mip／像素Key不变。只用局部标量和固定小返回值，不新增常驻工作区或公开API。完全稠密块的源级dot调用由128次变为16次，实际调用／寄存器压力／搬运和收益待新源验证，不预填加速数字。

原`TestJPEGDecodeIDCTPreservesPixels`中的冻结dense oracle保持原文；沿它核混合稠密／稀疏、正负舍入附近系数及实际1／3／4分量、边缘／restart／零量化的整数结果和逐字节像素，补八输出路径零额外堆分配。数学等价不能替代实际浮点／输出相等。

## 精确白名单与授权阶段

| owner | 产品 | 测试 |
|---|---|---|
| A | `internal/war3/cliff/state.go` | `internal/war3/cliff/state_test.go` |
| C | `internal/jpegscan/jpeg.go` | `internal/jpegscan/jpeg_test.go` |

已授权2产品／2测试，不添测试父／框架；ramp_topology_reference_test.go和render/terrain_schedule_test.go只执行不修改。A／C按表列各自白名单完整实施，配套维护仅本计划与施工表顶部唯一当前表；交付后冻结，由根集中验收。接口／D-01／D-02、其它产品／测试／旧报告保持。

## 根集中验证与观察

完整实现检查点后，由根集中CPU120秒／race360秒，仅5完整父及其全部子项：

| 包 | 完整父 |
|---|---|
| cliff（3） | `TestR6CliffHeightCOWFailureAndCheckpoint`、`TestR11RampTopologyDependenciesSurfaceAndCOW`、`TestR11RampSpecialGroundStageIndependentBits` |
| jpegscan（1） | `TestJPEGDecodeIDCTPreservesPixels` |
| render（1） | `TestR11TerrainSchedulePhysicalResidencyAndDirtyLifecycle` |

没有新增单独GPU夹具或整门矩阵；新source的实际生产cold／reopen／首次远景三PNG承真实GPU，根看图并核各自Doc／帧身份，旧GPU保原来源、不冒新源通过。没有全仓／FPS／HTTP编辑Save／KKWE或本轮新GC堆profile，原R86x Go堆保原来源，本批没有常驻表示变动。

定向检查后，production及main-only CPU诊断各构建一次；先做一次改后加载CPU profile观察两项目标热点，与现baseline保同入口／范围。停止诊断进程后，再用正式新PID对同一原图cold／reopen／首次远景三PNG，根看图并自然Windows内存观察一次，不并行观察、不调GC作产品结论。单次改后采样只作观察，不承诺稳定收益，也不因一次坏测量回滚既有组合。

临时目录沿`tmp/r86y-load-cpu-20261102/`，上限128MiB；构建／验证与正式产物放`bin/0.17.52/`新source槽，不覆盖旧封存。工具及完整环境沿既有tools.json／environment.json记录，保TEST_TELEMETRY_DIR及off设置。owner完整实现后仅一次full-off gofmt各自两个Go文件，其余Go／测试／构建／产品／Git／精确清理由根集中；owner禁止Go／test／build／run／check.ps1／Git／清理／派生／config读写stat或文件hash。

计划与完整实现为第一检查点，验收与必要修复另存；不预填通过或来源。根已审定并整批授权实现，集中验收待做，唯一状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。
