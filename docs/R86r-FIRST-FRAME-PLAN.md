# R86r：维护首帧的资格元数据减负

2026-11-02。基线维护提交`2290898`，实际产品源`aeb4eef005d3a2da1f9769de8f115fa8b77ecd57`，维护HEAD不替产品来源。[R86q已封验收](ACCEPTANCE-R86q-LOAD-CACHE.md)记录正式冷26.454／重开30.750秒，未见整图墙钟收益。本批已审定并授权A完整实现，待根集中验收；计划／当前表与完整实现一起第一检查点，不改旧报告或接口。加载主线继续，其它覆盖／KKWE／worktree保持暂停。

## 最小功能合同

根已复核：`schedule.go:1080`是M路径唯一private `prepareTopologyWithSealNative`调用者，仅消费after／patch，不保留临时p。`topology.go:1250–1276`为p构造qualification，before／next各Query一次；p.qualification仅由RetainedMetadataBytes及PlanBytes计费，没有其它语义消费者。既有5a主树／6cf产品的CPU样本中PlanMaintenance11.36、Query4.21 CPU秒，包含项不相加，不预报墙钟收益。

在private函数末尾增加`wantQualification bool`，两个普通wrapper传true，M caller传false；整个qualify集合／Query／merge放在flag内。普通显式资格输入与公开作者合同保持；State.Cost／patch.Owned／AfterKey应保持不变，只有临时TopologyPlan的PlanBytes与RetainedMetadataBytes按真正少建的qualification元数据减少，不拿低账掩盖真实内存。

真实normal／slot／ground发布、`next.deps.updateChunks`、Native guard、writer／consumer／Stage、旧根／flight／lease均不改。不改Query算法或点投影，不加cache／State或Plan字段／公开API。

## 精确白名单与直接验证

| 类别 | 路径 |
|---|---|
| 产品（2） | `internal/war3/cliff/topology.go`、`internal/war3/cliff/schedule.go` |
| 测试（1） | `internal/war3/cliff/schedule_reference_test.go` |

在原R11 helper中以true为独立参考对照false，核完整after／patch／真实deps／Native键与旧根保持；原作者wrapper传true仍有完整qualification。仅以下四完整父及全部子项，根集中CPU120秒／race360秒：

- `TestR11RampTopologyDependenciesSurfaceAndCOW`
- `TestR11RampSpecialGroundStageIndependentBits`
- `TestR21NativePathingPhysicalPassPolicyAndBuildOrder`
- `TestR10TopologyCOWDependenciesRuntimeGroundAndLimits`

根沿既有工具在新bin／tmp槽统一测试、正式构建及同图冷开／重开／首次远景新帧与PNG，分别记录自然Windows及诊断heap。这是CPU派生优化，无shader／FW变化，不重复GPU夹具／全仓／FPS矩阵；旧GPU只保原来源，不冒新源结果。原图Save0，作者与保存合同不变。

`tmp/r86r-first-frame-20261102/`上限64MiB。owner仅一次full off gofmt，不Go／产品／Git／清理／派生／config或文件hash；根统一集中操作。计划与完整实现一起第一检查点，根验收后第二检查点；本批已审定并授权A完整实现，待根集中验收。

## 限定验收（2026-11-02）

实际产品／四完整父CPU与race／正式和main诊断构建源均为`b6cf23717a1b692a9cbf3699f473a2af82116766`。四父均PASS、无SKIP、exit0；2产品／1测试限定实现已验，结果与原件入口见[验收报告](ACCEPTANCE-R86r-FIRST-FRAME.md)，后置维护HEAD不替产品来源。

正式PID292724冷24.375／重开28.156秒，对R86q的26.454／30.750秒单次约减少7.9%／8.4%；pprof后处理约3秒与正式冷开重叠，存在测量干扰，不称稳定收益或native parity。oldLoading Step／pose各1；far camera2／token10／SampleSerial12／Order3／error null，三PNG齐，根已看cold／far整体同前，Save0。

诊断PID264416冷25.437／重开28.625秒，loaded自然WS1,319,243,776／private1,874,141,184／Go afterGC485,103,856字节；正式远景后另阶段内存不混此表。新CPU窗口22.38秒／30.01 CPU秒，PlanMaintenance6.48、prepareTopologyWithSealNative2.42、scheduleCamera0.71；对比5a／6cf跨有R86q、窗口不同，inclusive不相加，不把全部下降归本批。Query新未采到不冒全程零调用，源码M明确绕过。

load-probe after-r0的启动前FileExistsError原件保留，唯一cpu-r0复用同EXE且未重构建／删文件。未跑GPU夹具／全仓／FPS／编辑Save／KKWE；旧R86p GPU保原来源，新源真实Vulkan三帧为本轮图形范围。下一项维护相机候选待根启用，加载主线继续，其它覆盖／worktree暂停。
