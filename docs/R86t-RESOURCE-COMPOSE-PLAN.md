# R86t：JPEG稀疏变换与水纹理首用登记

2026-11-02。维护基线`ed417b9`，继承实际产品`2c63d9e277af12641b8b12f31dc697c13450ed8a`；维护HEAD不替产品source，原`?? nul`保留。本批已审定并授权B／C完整实现，待根集中验收。只组合以下两项，不因此前单次无墙钟收益撤回R86o／p／q／r／s；[R86s已封结果](ACCEPTANCE-R86s-SCHEDULE-CAMERA.md)不改。其它覆盖／KKWE／worktree继续暂停，唯一当前状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

本批仅纳本项目渲染／编辑所需优化，不纳游戏运行单位逻辑／导航／声音同步。

## 两项最小合同

C的`decodeBlock`在反量化写入时同步收集uint64自然非零AC掩码，以反量化实际非零设位，支持量化0；idct保整块DC原公式，增加零AC行broadcast及仅第0频率行非零时第二趟每列算1次后广播，其余dot左到右顺序保持。不改JPEG／BLP接口、RGBA／Key／mips／预算，不加workspace。新单父用冻结旧稠密公式oracle对照实际Decode，覆盖非均匀1／3／4分量、零量化／边缘MCU／restart以核真实掩码生产，不从got回填expected。

B沿R86o既有Take范围增加可信水帧首用：仅`SamplingNativeWater && !ModelSampler`进入原pending目录，Take只读范围本已覆盖全纹理目录，不扩大所有权范围。冷Open仍保textureSampler／FW等价完整mip及水asset校验；普通未Take Open仍eager复制隔离。沿sceneTexture原唯一首用登记点支持水，appendWaterRun消费实际冻结水帧的有效ref，不改变相位／当前帧／资源身份。失败沿原RecoverRequired／旧flight／同Doc恢复，不改FW、不建新目录或缓存层。

只读资料支持共享及按实际消费者构造；54.89MB仅估算而非WS，现代化占位／BC／LRU等提案不纳本批。旧b6cf profile的idct2.68 CPU秒仅定位参考，源码自该时未变但缺稀疏比例，不预报收益；旧6cf FW CreateTexture60.61MiB不能全归水，非模型66.63MB还含地面／崖。水帧全播放后旧pending本也释放，实际冷副本减量待测。A的blight预算遍历／原成员副本调查暂不入白名单，也不阻塞本批。

## 精确白名单

| owner | 产品 | 测试 |
|---|---|---|
| C | `internal/jpegscan/jpeg.go` | 新`internal/jpegscan/jpeg_test.go` |
| B | `internal/render/renderer.go`、`internal/render/resources.go`、`internal/render/water_material.go` | `internal/render/water_lifecycle_test.go`、`internal/render/renderer_r5_gpu_test.go` |

合计4产品／3测试。配套四文档仅本计划、施工表、INTERFACES及D02；后两者只窄补水首用合同，JPEG不改公共接口。作者／Save写集／时钟／lease保持，不减覆盖或画质，原图Save0。

## 根集中直接验证

CPU120秒／race360秒，仅6完整父及全部子项，不新增镜像父：

- jpegscan：新`TestJPEGDecodeIDCTPreservesPixels`
- sceneimport：`TestR3SceneImportColdDefinitionRetainsHiddenLayersAndReachableTextures`
- sceneimport：`TestR3SceneImportModelSamplingIdentityCoversWrapAndEveryMip`
- sceneimport：`TestR3SceneImportFormatPriorityAndCorruptReadStayDistinct`
- render：`TestR86oModelTextureOwnershipAndLazyBinding`
- render：`TestR5WaterAtomicFrameAndOwnership`（已核存在，在原父补可信水首用／普通Open隔离等真实业务断言）

GPU180秒仅`TestR5WaterActualVulkanCompositeAndLifetime`；原初始input显式Take，保持原expected pixels／flight／恢复，入口已由根核无文件hash。不把旧GPU冒本源结果，不扩全仓／FPS矩阵／编辑Save／KKWE。

根统一新source正式构建，一次同图cold／reopen／far三PNG及正式自然Windows快照；本批影响水常驻及JPEG计算，可复用既有main-only heap／CPU入口各一次测组合，均在新槽且不在正式观察窗口后处理，不引框架。旧profile／heap保原来源，CPU／墙钟／自然Windows／诊断heap分开，不把GC当产品修复，不预填收益。

`tmp/r86t-resource-followup-20261102/`上限64MiB，已有旧6cf heap callers保原source；EXE／PNG沿`bin/0.17.52/`新source槽。计划与完整实现一起第一检查点，验收三维护第二检查点。owner完整后仅一次full off gofmt，不Go／产品／Git／清理／派生／config或文件hash，根统一集中验收及Git；本批已审定并授权B／C完整实现，待根集中验收。

## 限定验收（2026-11-02）

实际产品／6完整父全部子项CPU与race／R5实际GPU／正式及main诊断构建均为`4abd7e52272472285bea9d37e73909157c6f4211`，无测试后修复，构建时仅原`?? nul`。全部PASS，无SKIP／DATA RACE，GPU约2秒真实Vulkan非skip；正式build ready=true、exit0。原件及范围见[验收报告](ACCEPTANCE-R86t-RESOURCE-COMPOSE.md)，后置维护不替产品来源。

正式PID248776冷22.172／重开27.859秒、安装19.265，旧加载Step／pose各0；对R86s的23.766／30.031本次均快，但单次不称稳定或各项贡献。本次正式窗口前pprof已处理完未重叠，R86r旧干扰记录保原报告。far camera2／Token11／SampleSerial13／Order3／error null，三PNG齐，根已看cold／far整体保持，窗口保留、Save0；cold成功token4仍保旧token1 presentation LastError，不写全程无错。

正式重开far后自然WS1,417,789,440／private1,877,893,120／peakWS1,870,614,528字节，未强制GC，对R86s一增一减，不称显著下降。main-only heap诊断冷21.797／重开26.953秒，loaded Go afterGC479,684,160／reopened506,790,816字节，对旧b6cf也是一降一升；不混自然Windows／Go／GPU，不把FW62.32MiB当水专域。

新CPU窗口19.98秒／26.67 CPU秒，对旧b6cf22.38秒／30.01 CPU秒，decodeBlock5.31→4.52、idct2.68→1.97、idctDot0.98→0.77、M6.48→6.09、blight walk2.86→2.64。包含不相加、窗口不同且跨R86s，不报JPEG独占收益；沿主onlyoverlay，无资源统计overlay。旧R86p GPU保原source，其它GPU不冒新通过。

本批限定已验，加载／内存目标仍active；同根blight账复用与窄原成员共享仅后续候选、暂未授源码。未跑全仓／FPS／编辑Save／KKWE，其它覆盖／worktree保持暂停，已有组合不因单次波动撤回。
