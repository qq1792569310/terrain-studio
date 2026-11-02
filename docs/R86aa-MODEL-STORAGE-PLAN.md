# R86aa：模型矩阵blob按实际需求建storage页

2026-11-02。维护基线`f46606177f36412b7b7b3d2655e37fdd17c25829`，实际继承产品／测试源`c584f55ebef5b0c0b40c21fd71d2c4d704a35e7d`，原`?? nul`保留。根已审定本计划、整批授权B完整实现，集中验收待做；授权阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。保持既有优化组合，goal保持active，仅服务渲染／编辑，其它覆盖／KKWE及暂停worktree保持。

## 现有合同与问题范围

沿现[接口](INTERFACES.md)、[D-01渲染行为](RENDER-BEHAVIOR.md)及[D-02编辑保存依赖](EDIT-SAVE-DEPENDENCIES.md)，本批不改这三份合同文件。仅调整私有storage分配请求及既有绑定的真实capacity；公开API、字段、Key、作者、时钟、Save写集、冻结身份、旧packet／lease及真实完成退休边界保持，不改FW／page flags或几何／pose／UV／采样。

当前`model_pages.go:454`向ensureModelStorage传设备limit，使小blob也请求上限；原`ensureModelStorage`已支持按请求从4KiB起倍增、min设备limit，以及保旧页高水位。矩阵blob按原limit聚合多个draw，不是每draw独占1MiB。此storage为device-local，非host-visible／Go影子；PerFlight是可用机制，不等于实际已建立flight数。实际页数及Vk requirements.Size未知，不将设备请求字节直接当Private、Go或显存净省，也不预报量化收益。

## 一次预扫、原位消费

appendNativeModels先沿原顺序完成PRE2／RIBB页准备，再由nativeExecutables(f)取得本次私有冻结draws，按原uniform取同一份vp。随后仅一次稳定就地压缩：water／PRE2／RIBB全保原序，普通mesh仅按现visible判断一次，明确屏外项跳过；不改原队列／前缀／排序／帧摘要，不补其它对象，不重算pose或UV。

同一次预扫按`len(groups)*48+144`及原limit分片规则累加局部`[]uint64 blobSizes`，得到每个实际blob的最终字节数。不加[]bool、新字段、API、cache或框架。遇首个`bytes>limit`或原total上界越界项时，保留该项并停止预扫；不提前返回错误，不继续处理其后的draw。

原消费循环沿压缩后的draws顺序执行，不再调用visible；原容量非法项仍在原位置返回原ErrUnsupported，前序water／PRE2／RIBB、pipeline、绑定或资源错误仍先发生，不把预扫变成新的错误优先级。仅因请求容量减少而令原资源不足变成功属于预期。

在原首次ensureModelStorage位置传本blob最终size，同packet后续draw复用同一Ref，避免一边建binding一边grow换Ref。原4KiB倍增／设备limit、旧storage高水位、PerFlight和页归还规则保持；descriptor与Barrier沿真实capacity，upload仍仅实际blob字节。下一包确需growth时沿原退休路径，旧lease／旧包不被改写；失败仍退候选busy，不新增旁路分配或生命周期机制。

## 精确白名单

| owner | 产品 | 测试 |
|---|---|---|
| B | `internal/render/model_pages.go` | `internal/render/model_pages_test.go` |
| C | 无产品 | 无测试；维护本计划及施工表顶部 |

产品1／测试1已整批授权，集中验收待做。仅沿下述两个原完整父增加实际size／capacity断言，独立字面期望事前冻结，不由got回填；核非满尾页、设备受限分片、同packet后续draw不换Ref、旧lease与下一包growth、失败优先顺序及失败不泄busy，不新增父或镜像框架。

## 根集中验证与观察

计划与完整实现由根源审并保存第一检查点后，按包CPU120秒／race360秒，仅两个完整父及全部子项：

- `TestR3RendererPagesOwnedUniformAndLeaseReuse`
- `TestR3RendererPagesRangesLimitsAndFailedPreparation`

真实GPU180秒仅原`TestR3RendererActualVulkanClassicPipeline`完整父，复用`tmp/r86x-cold-source-sharing-20261102/gpu.ps1`及原fixture，不新建夹具；其它旧GPU保各自来源，不冒本源全部通过。

production构建一次，再正式新PID对原图cold／同进程新Doc reopen／首次远景三PNG和自然Windows观察一次。旧PID305924已由根核EXE后停止，记录在本轮`previous-product-stop.json`，旧报告保形成时可见状态；新source实际帧身份、有效完成／呈现与PNG对应，根看cold／far整体，不预填逐像素或稳定A-B结论，原图Save0。容量／设备分配与自然Windows分层陈述，不量化未知页数／Vk requirements.Size对Private的贡献，不因一次坏测量回滚组合。

无本轮新heap／CPUprofile／全仓／FPS／HTTP编辑Save／KKWE，R86z堆与R86y CPU保[原验收来源](ACCEPTANCE-R86z-MODEL-BLP1.md)。本轮`tmp/r86aa-model-storage-20261102/`上限128MiB，`bin/0.17.52/`用新source槽，不改版本或替换封存产物；保留原nul、暂停worktree、第三方／gitlink及原图只读。

当前文档owner不Go／gofmt／test／build／run／check.ps1／Git／清理／派生／config读写stat或文件hash。B获整批授权并完整交付后仅一次full-off gofmt其两个Go文件，工具与完整off环境沿既有tools.json／environment.json，根集中其它工具、验收与Git。计划与完整实现同存第一检查点；验证及必要修复后仅本计划末、施工表顶部和新验收报告三维护另存，不预填通过或构建source。

## 2026-11-02限定验收

实际source为`d5d6a647f2db565984be5a957d9358cd631a87ba`，产品1／测试1无测试后修复；两完整父CPU／race及全部子一次过，每模式5含父PASS、无FAIL／SKIP／DATA RACE，单R3实际Vulkan完整父exit0／1PASS。受控输入证明实际capacity、同packet Ref不换、旧lease／growth／高水位与错误顺序／退busy，未量全图blob／flight／Vk allocation，不推量Private。

production一次ready=true／exit0，同source正式completed=true、far.error=null，cold17.875／reopen22.610／install17.985秒，对R86z单次略慢，不称稳定退化或加速；Step／pose1／1仅采样。cold4／5、新Doc repeat3／4，far camera2／token11／sample13／order3，三PNG齐、根亲看cold／far整体保持，未逐像素；PID303512保留可见、Save0。自然WS975,630,336／Private1,576,947,712／PeakWS1,255,829,504 B，Private升而WS／Peak微降，不称整体内存下降；旧presentation提示仍未修。

旧PID305924已核EXE停止，旧报告保形成时状态；末次tmp63,954,639 B／107文件＜128MiB，排除config、非全时峰值，无heap诊断／删base动作。环境、原件及未跑矩阵见[限定验收](ACCEPTANCE-R86aa-MODEL-STORAGE.md)，旧R86z堆／R86y CPU及其它GPU保原source。整体goal保持active；下一纯ClassicDefinition只读候选及授权见[当前表](CONSTRUCTION-PLAN.md#当前状态)，本次仅三维护，原合同／源码／测试／旧报告不改。
