# R86w：可信地表纹理按实际帧首用

2026-11-02。维护基线`6fbf7d0`，继承实际产品`2cac6912336b45a57e37430e97ae2ad43b049bcb`，原`?? nul`保留；维护HEAD不替产品source。[R86v报告](ACCEPTANCE-R86v-COLD-ASSET-MEMORY.md)保原（b451实现／2cac夹具／6fb验收），只是progress，整体goal仍active、不缩小。根已审定，整批授权实现，待集中验收；仅本项目渲染／编辑，覆盖／KKWE／暂停worktree不恢复。

## 最小合同与错误时序

renderer.Open仅对已Take、SamplingNativeGroundSingleLevel、!ModelSampler且有私有ground JPEG证书者，复用现sourceTextures／textures零ref目录延后decode／FWcopy。Key重复／采样、单级无pixels、frozen宽高及原validateModelTextureLevels完整描述符检查保留；未Take／eagerGround／RGBA／stock／非ground原路。导入完整decode／坏尾／旧Key／来源校验不减，不在Open重复解码未消费池。

resources.shadowPatch.stageBinding仅在四相同key、candidate p.textures无覆盖、确属当前pending Ground JPEG时，本次不预建或发布该物理binding，实际draw首用再创建；混合／缺失／其它源保原验证及candidate优先级，不在stage调用sceneTexture热化或修改当前scene。实际draw沿已有frame.buildPass resident／visible集合→binding→sceneTexture解析sourceMip，取得有效ref后建绑定、成功清source，不承诺逐像素可见。

首用decode／FW错误由Open、该binding错误由Apply移至Capture，沿原RecoverRequired／同Doc恢复。作者事务只发布已验证逻辑目录，旧帧ref／作者／Save／Key／ColdWork max保持；无新loader／cache／owner／FW或页flags变化。

预算沿现terrainAuxiliaryBytes计view.bindings／textureBindings实际map。historyFrameSource owner window本已串行并使quote失效，后续guaranteed作者请求先重报再lease；这是现有机制，不是帧binding专项预付。帧本来也建地表binding，不造泛化预算框架；原最大JPEG／GEOS runtime workspace已覆盖且串行。

## 精确白名单

| 类别 | 路径 |
|---|---|
| B产品（2） | `internal/render/renderer.go`、`internal/render/resources.go` |
| B测试（4） | 新`internal/render/ground_texture_lazy_r86w_test.go`、新`internal/render/ground_texture_lazy_r86w_gpu_test.go`、`internal/render/model_texture_lazy_r86o_test.go`、`internal/render/terrain_ramp_test.go` |
| 文档（4） | 本计划、施工表、INTERFACES、D02 |

terrain_ramp仅给private r11Fixture增加可选ground工厂几行入口；public R11TestFixture签名、默认r11Ground／旧彩色oracle不改。独立灰度工厂在原一次构建生成新Doc及相符Universe／rows／RuntimeGround后首次Bind，不复制二次Bind重建。正常editdoc.Open的产品身份摘要可用，禁止新增自定义filehash不阻既有行为。新CPU文件可export仅测试资产helper，不加生产API。

## 根集中验证

CPU120秒／race360秒，仅4完整父及全部子项：新`TestR86wGroundTextureFirstUse`、`TestR86oModelTextureOwnershipAndLazyBinding`、`TestR11TerrainSchedulePhysicalResidencyAndDirtyLifecycle`、`TestR18HeightPathingScopeRecoveryAndOldFlight`，均render包。

新CPU父核真实scheduled维护／普通Apply→首绑、未用source／重复首用／单级0及非0、descriptor冷失败／首用失败恢复／旧包，以及mixed／missing／candidate优先级，不添镜像父。

GPU180秒仅新`TestR86wGroundActualVulkanFirstUse`，原gpuScene清Models／Objects，合法灰度原mip0白／mip1黑，按独立字面RGBA核各实际flight；复用harness／内点helper，不改旧oracle。旧R3仅保2cac来源，不再跑或冒新source，不扩整仓／FPS矩阵。

完整实现第一检查点后，根集中上述测试、production／main-only heap构建、新PID原图cold／reopen／far三PNG＋自然Windows与heap各一次，默认无新CPUprofile，Save0；验后三维护另存。产物沿bin/0.17.52新source槽，不替旧产物。

`tmp/r86w-ground-first-use-20261102/`上限128MiB：已知单进程reopen会并存两个约60MB临时原包，只调本轮tmp，不改产品预算。先诊断、停其PID并由根精确清诊断临时base，再正式观察；禁止同时跑两个观察进程。owner完整实现后仅一次full-off gofmt，其余由根集中操作；不Go／test／build／run／Git／清理／派生／config或文件hash。根已审定，整批授权实现，待集中验收，唯一状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 限定验收（2026-11-02）

实现／4完整父全部子CPU与race／新Ground GPU／正式及main-only heap构建source均为`ef4b35b6260d1590f571043eabcc64a166676bb9`，无测试后修复。每CPU／race模式95个含父PASS行，无FAIL／SKIP／DATA RACE；新GPU父与白mip0／黑mip1两子通过，同receipt／完成沿R3 observer核，旧R3不重跑不冒新源。正式build ready=true、exit0，原件见[验收报告](ACCEPTANCE-R86w-GROUND-FIRST-USE.md)，后置维护不替source。

正式PID280528冷18.422／重开23.594秒、安装18.516，对R86v冷快5.00%、重开慢0.27%基本持平，不称全面加载改善或稳定／单项收益，未挑优重跑。oldLoading Step／pose0／0仅观察值；cold Presented2／sample3、重开新Doc3，far camera2／token12／sample14／order3／error null，三PNG齐、根看cold／far整体保持，窗口保留、Save0。旧token1 presentation LastError与RecoverRequired=false仍见初始samples，不称全时无错、不修旧状态。

正式自然WS1,043,185,664／private1,506,267,136／peakWS1,343,119,360字节，未强制GC，对前单次降10.63%／9.96%／9.34%。堆诊断16.953／23.515秒、Go310,219,992／328,905,704字节降15.76%／13.02%；WinBeforeGC／GoAfterGC／Sys／Released／pprof分域。FWCreateTexture采样3.37MiB对前59.14是CPU pending非显存，不能称单项全部收益；无新CPUprofile或resource overlay。

诊断PID237912已由根停并精确清60,657,685B临时base后才正式，未并行两个观察进程；tmp收口64,683,133B<128MiB，未连续监控峰值不冒全时达标。GOENV实际空等沿go-env原件，原图Save0，无全仓／FPS／HTTP编辑Save／KKWE。整体goal仍active，archive原文／编译几何副本只读候选未授产品，页flags／全局池／预算框架不扩。
