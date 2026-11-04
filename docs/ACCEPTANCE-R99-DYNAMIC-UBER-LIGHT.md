# R99 动态UBR局部受光一致性限定验收

2026-11-04。[计划](R99-DYNAMIC-UBER-LIGHT-PLAN.md)限定范围的CPU、单GPU父、正式构建及原图均首轮通过，无失败／修复／重跑；整体渲染目标继续，性能仅穿插。原图只读Save0，维护HEAD不替代实际EXE来源。

## 改动与来源

计划b7cb6c1与B四Go c1ad02bd合为`899401bbb34e0b72f6d1e79b642acf5fc4f05934`，恰原八件。[正式构建](../tmp/r99-dynamic-uber-light-20261104/product-build-r0/build-result.json)readytrue／exit0、0.17.52／22,595,584B，两来源守卫均true，FW7bcb／libs14ec固定；CPU／GPU／产品／正式原图实际源均899401。

仅GroundSplatUber私有mesh记录lightChunk，各自实际裁剪覆盖中心采用与静态image同一归chunk公式；保原mesh／hash／Atlas／+1／一run／顺序／页，未改CP／恢复链，不承同矩形跨chunk必同灯。接现Terrain额度及R97共享rank／前缀，不改SPL／FPT含水上分支。这是V3静／动态一致性政策，C14原机逐记录灯状态仍未证；新int约8B／CPU mesh，不是每GPU顶点增量或性能收益，不造预算框架。

旧r97 capture helper仅增splats可变末参与nil-water条件，所有旧有水strict门源级保持；旧R97／R98 GPU父本轮未跑。actual Go／唯一格式沿完整22项／off，GOENV空、GOWORK／GOTELEMETRY off、r76实际TEST目录，未设GC变量。无shader／API／ABI／producer／FW／版本变化。

## CPU与实际GPU

[稳定汇总](../tmp/r99-dynamic-uber-light-20261104/verification-summary-r0.json)：CPU三完整父／两子＝5PASS、0fail／skip、exit0；唯一GPU父1PASS、0fail／skip、exit0，均首轮。CPU为`TestR99DynamicUberSplatLocalLightPolicy`、`TestR84GroundSplatMeshAtlasDrawAndValidation`、`TestR89WaterGroundSplatQuadAndPass`，承覆盖／裁剪归chunk、Terrain额度、Atlas／页与负控边界。

GPU仅`TestR99DynamicUberSplatLocalLightGPU`，一host两帧仅Prepare.LocalLights从nil变一盏固定绿方向灯，不Apply或改作者。沿运行前冻结的[独立expected](../tmp/r99-dynamic-uber-light-20261104/lanes/b-design-r0/gpu-expected-r0.json)，三ROI各5×5、每通道±2；绿色底面不能代替白块漏画，不从got找色或调阈值。

| 区域 | lights-off RGBA | lights-on RGBA |
|---|---|---|
| 静态／动态UBR | (64,64,64,255) | (64,191,64,255) |
| SPL负控 | (64,64,64,255) | (64,64,64,255) |

根亲看[off图](../bin/0.17.52/acceptance/r99-dynamic-uber-light-r0/lights-off.png)与[on图](../bin/0.17.52/acceptance/r99-dynamic-uber-light-r0/lights-on.png)。[实际回执](../bin/0.17.52/acceptance/r99-dynamic-uber-light-r0/actual-r0.json)：120×64、Doc“R99动态UBR局部受光”、scene901／rev1／cam1／env1／sim1，token／sample／submission各1→2、epoch1／flights3／slot0→1，completed＋presented齐。只承receiver分支与SPL负控，不冒水上FPT实际覆盖、C14或原机像素。

## 正式原图、清理与边界

[正式目视回执](../tmp/r99-dynamic-uber-light-20261104/visual-review-r0.json)actual899401／PID326156，Doc341e00c34a28e11e9f5ceeb6ac0f087e、rev1／cam2／env2／sim1、sample12>11／6146摆放、error null／paused=false／Save0。根亲看[右下一PNG](../bin/0.17.52/acceptance/r99-dynamic-uber-light-r0/formal-original-right-lower.png)，正常水底地面／装饰在，D041黑覆盖仍在；仅承正常呈现，不代目标分支或原机像素。本批三PNG均根亲看。

[清理回执](../tmp/r99-dynamic-uber-light-20261104/owned-cleanup-r0.json)：新326156及base保留；旧300620经exact EXE Kill＋Wait已退出，ExitCode原值null，只删唯一旧owned base60,657,685B。四新GoWork一次NoForce全清、0错误；旧6处拒绝残留／暂停wt／nul不动。A只读／C计划／B实现三完成wt已归档移除，本维护wt待根合后清，不预填完成。

A[独立DNC源审](../tmp/r99-dynamic-uber-light-20261104/lanes/a-dnc-review-r0/source-conclusion-r0.md)仅撤回work45“必须补父平移”的前提，87DCE0正文仍缺、维持R89b已验太阳，不授代码或另建native请求；未混入本批UBR实现。

未跑race／全仓／大R5 GPU／性能／新增编辑Save冷开或新PE／客户端取证；根round128MiB、owner16MiB沿计划。D041原异步请求待新事实，不阻其他独立渲染错误／覆盖，整体目标未完成。
