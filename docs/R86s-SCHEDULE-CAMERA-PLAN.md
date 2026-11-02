# R86s：维护相机纯值复用

2026-11-02。维护基线`e7918f2`，实际产品源为R86r的`b6cf23717a1b692a9cbf3699f473a2af82116766`，维护HEAD不替产品来源。[R86r已封结果](ACCEPTANCE-R86r-FIRST-FRAME.md)保原source。本批最小合同／3产品1测试／3完整父已由根审定，已授权B完整实现，待根集中验收。本计划／当前表随完整实现一起第一检查点，不改接口／已封报告／旧维护历史。其它覆盖／KKWE／worktree暂停。

## 依据与最小合同

同一5a主树／6cf产品的基线CPU样本中scheduleCamera累计1.17 CPU秒，与后台M可并行，不预报串行墙钟收益；GPU创建／上传未见高占比，不做FW资源pool重构。

`render/terrain_schedule.go:252–359`的scheduleCamera只读ViewState Revision／尺寸／矩阵／NativeCamera（Present／Eye／Target／Direction）与目标epoch，不读layout或ground bounds。在Renderer现terrainDesired旁保留纯值`cliff.ScheduleCamera`，不缓存layout／visible块；每次A维护仍按当时layout／StoredBounds相交。

desiredTerrainScope的私有返回值同时提供相机与scope。Open复用已有计算，仅完整成功发布时二者同存；SetView按既有nextEpoch计算，新View／target全部成功后才发布。未Open的空scope由Open生成首值，校验或buildView pipeline失败不改变旧已接纳值。

每次Freeze仍执行ownerReady／NotOpen／Unsupported／溢出门，每次CycleSerial递增，使用当前terrainMaterials.summary.BootstrapKey生成policy，只复制已接纳相机值。不跳C的scope校核／coalesce／完整quote／offer／worker／Goal；旧已开始请求不受后继SetView改写。不增加public API／State DTO／hash版本／shader／FW变化或新guard／cache层。

新增固定字段沿terrainAuxiliaryBytes／QuoteColdTerrainRecovery按实际sizeof报价，暖Open workspace仍复用前者。根已完成整体sizeof审查，此三产品文件没有整体Renderer Sizeof计量，因此仅新增缓存字段真实sizeof计费，不另加整Renderer账，不建立新账系统。

## 精确白名单与直接验证

| 类别 | 路径 |
|---|---|
| B产品（3） | `internal/render/renderer.go`、`internal/render/terrain_schedule.go`、`internal/render/cliff_recovery.go` |
| 测试（1） | `internal/render/terrain_schedule_test.go` |

在原`TestR11TerrainScheduleCameraBindingAndTickIdentity`内补真实Open首值、重复Freeze及Cycle、同View／matrix与原相机变化、resize／Clear的epoch、校验失败与buildView pipeline注入失败保持旧值、overflow。根仅集中以下3完整父及全部子项，CPU120秒／race360秒：

- render：`TestR11TerrainScheduleCameraBindingAndTickIdentity`
- render：`TestR11TerrainScheduleScopeRaceAndReplay`
- app：`TestR86nPendingScheduleCoalescesBeforeOwnerQuote`（旧父，不改app测试文件）

根沿R86r既有入口在新bin／tmp槽做正式构建、一次同图冷开／重开／首次远景新帧与三PNG、正式自然Windows快照；临时脚本仅调整包父与截图前缀，不引新框架。本批仅增加固定纯值字段、无新大buffer／租约，重复heap／profile成本缺少新生命周期或大缓冲变化支撑，因此不再跑main-only heap诊断或CPUprofile。旧profile／heap保原source；无新实测栈收益时，仅按源码与测试证明移除重复计算，不宣传墙钟收益。CPU／墙钟／GPU时间分开，不扩全仓／FPS或重复GPU夹具。原图Save0，作者／保存／lease合同不变。

`tmp/r86s-schedule-camera-20261102/`上限64MiB；根协调集中验收与Git，B完整后仅一次full off gofmt，不Go／产品／Git／清理／派生／config或文件hash。计划与完整实现一起第一检查点，验收后维护检查点；最小合同已审定并授权B完整实现，待根集中验收。

## 限定验收（2026-11-02）

实际产品／3完整父CPU与race／正式构建源均为`2c63d9e277af12641b8b12f31dc697c13450ed8a`，构建时仅原`?? nul`。3父含全部子项PASS、无SKIP、exit0，正式build ready=true、exit0；根已保存实现检查点，三份后置维护不替产品来源，原件入口见[验收报告](ACCEPTANCE-R86s-SCHEDULE-CAMERA.md)。

正式PID291384冷23.766／重开30.031秒、重开安装20.860秒，旧加载Step／pose各1；对R86r冷快0.609秒但重开慢1.875秒，不能认定整图墙钟收益。源码／测试承证每次Freeze省去重复投影，本批未新采CPUprofile，不把旧0.71 CPU秒冒作本源节省。far camera2／Scene2／Token8／SampleSerial10／Order3／error null，三PNG齐，根已看cold／far整体观感保持，窗口保留、Save0。

cold末样本仍有历史token1 presentation LastError、RecoverRequired=false而Presented token3成功，不能写全程无错；既有同类状态保留，far为null，不新开调查。正式重开far后自然WS1,408,974,848／private1,914,781,696／peakWS1,835,712,512字节，未forcedGC，不混R86r诊断heap冷表或宣传显著内存下降。

未新跑heap／CPUprofile／GPU夹具／全仓／FPS／编辑Save／KKWE；旧诊断／GPU保原source，本源Vulkan三帧为图形范围。本批限定收口，加载仍慢、内存偏高，JPEG解码及实际M／blight仅待审候选、未授新源码；其它覆盖／KKWE／worktree保持暂停。
