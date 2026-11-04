# R101 PRE2／RIBB局部受光实施计划

2026-11-04，基线`b5929e4d330a00bd069a7adc540e6965ed51c0fd`。26件写集与定向预算已由根审定；B完整实现`3213a430f65daefa1518cc86c9df36846cc6a601`、A GPU `b63d41f693b62a965f29f03e83993f02bc44cd90`已分别保存，计划由根一并集成完整检查点，尚待集中验收。阶段与实际来源只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 依据与完整范围

R80 P4／R83的PRE2、RIBB“不做局部灯”是形成时V3范围，不是原生整类不受光。已交材质链支持`LIGHTING=(requested & ~disableMask)&1`，RIBB逐层Unshaded走Diffuse／Emissive分支；FX本体没有独立选灯，原生消费当时设备槽，尚未逐draw闭合所有递归／纯FX继承情形。本批补真实可见覆盖，采用明确的V3所属模型槽政策，不冒完整原生设备状态复刻。

[A最终原生源审](../tmp/r101-fx-local-lights-20261104/lanes/a-native-review-r0/source-conclusion-r0.md)与[C输入复核](../tmp/r101-fx-local-lights-20261104/lanes/c-input-review-r0/input-conclusion-r0.md)已稳定归档。sceneimport已保PRE2.Material／RIBB.Shading、纹理与共同节点，app已将普通／派生LocalLights与FX同包冻结；C无需产品或公共输入改动。旧原图诊断证明FX已draw但未冻逐源Unshaded；R95实图中的粒子和条带均Unshaded，不能当局部受光旧证据。

## 接线与生命周期合同

1. PRE2／RIBB取所属模型实例的局部灯slots，覆盖ordinary、岸浪、附件、SPN及PREM自身owner；同owner复用现模型选灯、Unit DNC占槽后最多八灯。直接push八槽，不新增或占用chunk灯行，不扩原行cap；不得按粒子、emitter、条带点或每层重选，不借相邻提交项的灯组。
2. 保PRE2自有Material.DisableFlags bit0和RIBB逐层Shading bit0；全局Lighting关闭、Unshaded或相应disable时局部灯无贡献，不影响其他层。保颜色／alpha、blend、法线桥、模拟、队列／页顺序与纹理来源。
3. PRE2依现NativeCamera.Present及正交View验证，原96B push追加uvec4八槽至112B、state.z=count；RIBB原32B追加uvec4至48B、textureState.z=count。PRE2原projection×VIEW／36B quad与normal不变，用每页64B正交inverseView UBO（binding8）恢复world点，逆与origin均从冻结View求、不借NativeCamera.Eye；binding7复用现world灯表。RIBB已有world顶点，不改几何／geomhash或相机门。
4. inverseView沿现uniform采用PerFlight，64B×最多64页＝4KiB仅为逻辑payload上界；FW实际flight复制／对齐、资源头及driver另计，不以4KiB限定真实GPU分配。沿原page预算、owner Destroy、旧flight／退休，不扩页cap或造独立资源／descriptor系统。GLSL／SPV同步；weather共用112B布局、slots／count0并供合法7／8绑定，保cfg9不受光，不扩天气受光。
5. 所属模型slots、灯表和view在同一准备帧冻结；旧packet／flight保旧前缀、绑定和内部push，后capture不得回查活动模型或覆盖旧页。沿既有预算、真实完成／lease双门和暖恢复／退休链，不建新灯池或缓存框架。

## 写集与定向验收预算

- C仅本计划、施工表顶部／索引、INTERFACES与D-01当前受光合同四文档；R80／R83历史计划、报告及旧gold冻结。
- B产品8Go：`internal/render/local_light.go`、`model_sample.go`、`model_pages.go`、`pre2_frame.go`、`ribbon_frame.go`、`pre2_material.go`、`ribbon_material.go`、`weather_material.go`（后七均同目录）。shader仅`internal/render/assets/pre2.vert`、`pre2.frag`、`ribbon.vert`及各自SPV，计6件；不向app／sceneimport／mdx／FW扩写。
- 测试8Go（均`internal/render/`）：A独占新`fx_local_light_r101_gpu_test.go`及独立expected；B负责新CPU `fx_local_light_r101_test.go`与原`pre2_material_test.go`、`pre2_rate_rgb_r66_test.go`、`pre2_visibility_r41_test.go`、`ribbon_material_test.go`、`ribbon_gpu_contract_test.go`、`weather_r71_test.go`。B合计15Go，A仅GPU1Go；原父只窄适配push／绑定布局，保旧gold。全批16Go＋6shader产物＋4docs＝26件。
- 根集中CPU仅四完整父：`TestR101FXLocalLightOwnershipAndFreeze`、`TestR13PRE2MaterialsAndBindingIdentity`、`TestR16RibbonGXMaterialStateAndSourceReplacement`、`TestR71WeatherRendererConsumers`；承owner／资格、无灯／关灯、页UBO与旧flight冻结，不整跑R80或八测试文件。
- GPU唯一`TestR101FXLocalLightGPU`，一host最多三图（local-off／local-on／global-off），四区域为PRE2与RIBB各受光／Unshaded对照。输入、ROI与明显色差的独立A expected在根首个GPU函数运行前冻结，不从got回填，不以微差冒补齐覆盖；旧flight由CPU承，不扩第四图，GPU不代原生完整设备组继承。
- 根一次正式构建与原图6146摆放／正常Open及camera／一completed新PNG／Save0；普通原图图像只承常规显示，不代目标受光分支或原机像素。旧正式R99 actual899401／PID326156保留到新正式源成功。

## 环境与边界

沿完整22seed／off、r76实际telemetry、GOENV空／GOWORK及GOTELEMETRY off、不设GC变量；B受改15Go、A受改1Go各唯一一次gofmt及实际goenv，格式GoWork分别为`bin/0.17.52/verification/r101-b-format-r0/go-work`、`bin/0.17.52/verification/r101-a-format-r0/go-work`；测试／GPU／build／产品由根集中，不与根性能会话争用。

根证据round `tmp/r101-fx-local-lights-20261104` 上限128MiB，各owner自有scratch16MiB，EXE／GoWork沿`bin/0.17.52`新槽；FW7bcb／libs14ec／版本0.17.52固定。旧WT、旧6处GoWork拒绝残留、nul与原图保护不动，config任何访问／文件hash／新PE客户端取证／派生／自行清理禁止。

不跑race／整仓／旧R80或R5大矩阵／性能／新增编辑Save冷开；不改作者、clock、native未知灯继承、SND／多层EVTS或D041策略。计划审定、完整实现、定向验收分别按实际来源记录，当前不得预填通过，整体目标继续。
