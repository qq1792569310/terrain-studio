# R86p：加载与纹理内存限定验收

2026-11-02。实际实现／正式及诊断构建源均为`6cfb511defc5e6cf4aa976b6e026831e818a2149`，无测试后产品修复；构建时原`?? nul`保留、无产品diff。后置维护HEAD不替构建来源。范围为[计划](R86p-LOAD-MEMORY-PLAN.md)中的模型BLP1-JPEG经济保留、逐场景解码额度与单次M精确增减计量，10产品／8测试；接口变化已随实现检查点记入INTERFACES及D02，作者与Save写集保持原合同。

## 定向验证与构建

13完整父及其子项CPU／race全过，无FAIL／SKIP；按包CPU120秒／race360秒，原命令与来源保存在下列result及同名log，未扩全仓矩阵。

| 包 | 完整父数 | CPU原件 | race原件 |
|---|---:|---|---|
| render | 4 | [result](../tmp/r86p-load-memory-20261102/render-cpu-r0-result.json) | [result](../tmp/r86p-load-memory-20261102/render-race-r0-result.json) |
| sceneimport | 4 | [result](../tmp/r86p-load-memory-20261102/sceneimport-cpu-r0-result.json) | [result](../tmp/r86p-load-memory-20261102/sceneimport-race-r0-result.json) |
| app | 1 | [result](../tmp/r86p-load-memory-20261102/app-cpu-r0-result.json) | [result](../tmp/r86p-load-memory-20261102/app-race-r0-result.json) |
| cliff | 4 | [result](../tmp/r86p-load-memory-20261102/cliff-cpu-r0-result.json) | [result](../tmp/r86p-load-memory-20261102/cliff-race-r0-result.json) |

GPU180秒的R3／R16两完整父全过，见[gpu-r0结果](../tmp/r86p-load-memory-20261102/gpu-r0-result.json)及同名log。R16先核新白JPEG解码RGBA逐字等于原冻结white，再实际通过PRE2首绑定断言；[五PNG](../bin/0.17.52/acceptance/r86p-gpu-r0/)保留。R3仍是原Take路径回归，不冒新JPEG绘制覆盖；R13文件hash门未跑。

[正式构建](../tmp/r86p-load-memory-20261102/product-build-r0/build-result.json)与[唯一main overlay诊断构建](../tmp/r86p-load-memory-20261102/memory-build-after-r0.json)均成功；0.17.52按新源独立槽保留，未封存、tag或push。

## 同图加载与自然内存

原图`D:\dzclient\Game\Warcraft III Frozen Throne\Maps\dz\other\一起刷刷刷!_地形2.w3x`，Save0。正式与诊断计时分列，R86o基线均来自实际产品`e83501a7452bf53b67eea7b37d4e2dc02962cb69`。

| 口径 | R86o冷首帧／重开（秒） | R86p冷首帧／重开（秒） |
|---|---:|---:|
| 正式新进程＋`--map`，再同进程新Doc | 41.547／48.344 | 26.046／30.719 |
| 同空服务→Open→同进程重开的main overlay诊断 | 38.203／50.031 | 24.516／31.141 |

正式[load-product-r0](../tmp/r86p-load-memory-20261102/load-product-r0.json)为complete=true，PID219692保持可见；两次新Doc／新帧齐，旧加载Step／pose各0。首次远景cameraRev2、token10、error null；[cold](../bin/0.17.52/acceptance/r86p-load-product-r0/cold.png)、[repeat](../bin/0.17.52/acceptance/r86p-load-product-r0/repeat.png)、[first-unseen](../bin/0.17.52/acceptance/r86p-load-product-r0/first-unseen.png)齐。根已看cold／far，与R86o同构图整体一致，不冒逐像素、动画全时或原客户端全一致。

下表Windows统一取各诊断JSON的`snapshots.phase.windowsBeforeGC`，Go统一取对应afterGC堆；单位均为字节。来源：[R86o诊断](../tmp/r86o-memory-load-20261102/memory-after-r0.json)／[R86p诊断](../tmp/r86p-load-memory-20261102/memory-after-r0.json)，两者completed。

| 阶段／来源 | 自然WorkingSet | 自然Private | Go afterGC |
|---|---:|---:|---:|
| loaded／R86o | 1,977,995,264 | 2,532,888,576 | 807,094,664 |
| loaded／R86p | 1,335,431,168 | 1,884,028,928 | 489,262,344 |
| reopened／R86o | 2,140,012,544 | 2,657,132,544 | 807,879,688 |
| reopened／R86p | 1,398,607,872 | 1,954,131,968 | 504,551,720 |

正式产品重开＋far后另阶段的[product-memory-r0](../tmp/r86p-load-memory-20261102/product-memory-r0.json)为自然WS1,485,737,984／private1,982,693,376／peakWS1,869,832,192字节，不并入上表或当首帧数值。

诊断[loaded-flat](../tmp/r86p-load-memory-20261102/loaded-flat.txt)采样总454.10MiB：jpeg80.38（R86o为402.86）、bytes.Clone71.73、FW CreateTexture60.61、Geometry38.47MiB。采样值不是实际逐字总和，不把累计栈相加，也不相加Windows／Go／GPU。GC仅用于诊断，没有产品强制GC；empty未专等GPU，War3约200MB是用户参考，未建立同口径达标结论。

## 范围与后续

本批加载及纹理内存限定优化已验，加载仍约26／31秒，内存仍有余量，用户整体目标未完成。未跑全仓／FPS矩阵／新CPUprofile／编辑Save／KKWE或其它覆盖；原图未保存。后续保持加载主线，下一候选尚未审定、未授新源码，其它worktree及广渲染目标继续暂停。唯一当前状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。
