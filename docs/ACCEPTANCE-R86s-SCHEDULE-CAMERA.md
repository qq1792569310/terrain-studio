# R86s：维护相机纯值复用限定验收

2026-11-02。实际产品、3完整父CPU／race及正式构建源均为`2c63d9e277af12641b8b12f31dc697c13450ed8a`，构建时仅原`?? nul`。根已保存实现检查点；本报告、计划末限定验收与施工表为后置维护，不替产品来源。范围为[计划](R86s-SCHEDULE-CAMERA-PLAN.md)的3产品／1测试，保原身份／CycleSerial／维护队列／预算账。

## 定向验证与构建

3完整父及全部子项CPU／race均PASS、无SKIP、exit0，CPU120秒／race360秒。原件为[render-cpu-r0](../tmp/r86s-schedule-camera-20261102/render-cpu-r0-result.json)、[render-race-r0](../tmp/r86s-schedule-camera-20261102/render-race-r0-result.json)、[app-cpu-r0](../tmp/r86s-schedule-camera-20261102/app-cpu-r0-result.json)、[app-race-r0](../tmp/r86s-schedule-camera-20261102/app-race-r0-result.json)及同名log；精确父名沿计划。

[product-build-r0](../tmp/r86s-schedule-camera-20261102/product-build-r0/build-result.json)为ready=true、exit0。源码及业务测试证明每次Freeze不再重复投影计算，但本批没有新CPUprofile，不能把R86r旧采样scheduleCamera0.71 CPU秒冒作本源实测节省。

## 同图正式观察

[load-product-r0](../tmp/r86s-schedule-camera-20261102/load-product-r0.json)为completed=true，PID291384窗口保留；原图`D:\dzclient\Game\Warcraft III Frozen Throne\Maps\dz\other\一起刷刷刷!_地形2.w3x`，Save0。

下表均为正式新进程`--map`冷首帧及同进程新Doc重开单次观察，不挑最优值，不当稳定性能结论：

| 产品源 | 冷首帧（秒） | 重开（秒） |
|---|---:|---:|
| R86p／6cfb511 | 26.046 | 30.719 |
| R86q／aeb4eef | 26.454 | 30.750 |
| R86r／b6cf237 | 24.375 | 28.156 |
| R86s／2c63d9e | 23.766 | 30.031 |

本批重开安装20.860秒；oldLoading Step／pose各1。对R86r冷快0.609秒、重开慢1.875秒，不能认定整图墙钟收益。firstUnseenView的camera.Revision2／Scene2／Token8／SampleSerial10／Order3、error null；[cold](../bin/0.17.52/acceptance/r86s-load-product-r0/cold.png)、[repeat](../bin/0.17.52/acceptance/r86s-load-product-r0/repeat.png)、[first-unseen](../bin/0.17.52/acceptance/r86s-load-product-r0/first-unseen.png)齐，根已看cold／far整体观感保持，不冒逐像素或原客户端全一致。

cold最后样本Render.LastError仍保历史token1 presentation“宿主未成功呈现此帧”，RecoverRequired=false，此时Presented token3已成功，不能写全程无错。根核对R86q为同类旧token1／Presented2，R86r为旧token1／Presented5，far均null；这是既有遗留状态，本批未修、不新开调查。

[product-memory-r0](../tmp/r86s-schedule-camera-20261102/product-memory-r0.json)为正式重开far后10:49:12的自然Windows快照：WS1,408,974,848／private1,914,781,696／peakWS1,835,712,512字节，未forcedGC。阶段不同，不与R86r诊断heap冷表混同、不相加Windows／Go／GPU，不宣传内存显著下降。

## 范围与后续

固定纯值字段没有新大buffer／租约变化，因此未重复main-only heap或CPUprofile，也未跑GPU夹具／全仓／FPS／编辑Save／KKWE。旧R86r诊断及R86p GPU只保原来源；本源图形新证为Vulkan冷／重开／远景三帧，不冒新GPU夹具通过。

本批限定实现与验证已收口，加载仍为优先方向且仍慢、内存偏高，整体目标未完成。JPEG解码及实际M／blight仅下一热点候选，未授权新源码；其它覆盖／KKWE／worktree与旧排期保持暂停，不恢复广泛目标。唯一当前状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。
