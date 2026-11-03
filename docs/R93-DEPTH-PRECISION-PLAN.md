# R93 Scene深度精度修复计划

2026-11-04，基线93718b8；根已审定四份计划／现行合同并授B整批实施，待根集中验收，尚无D32正式构建或验收结论。实际正式仍b009a03967b877f847ced0ed81a303b9e1aa6df8／0.17.52、FW7bcb／libs14ec，PID324400保留；阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 依据与最小产品边界

`internal/render/resources.go:101`实际请求D16Unorm。根在同Eye／Target／FOV／Far30000、simulationRevision2的冰岛机位只将Near16改256，横块及塔底异常消失；[原件](../tmp/r93-reference-visual-20261104/ice-near-r0.json)及两图只承此诊断条件，不是D32验证。四模型源摘要不锁实际绿色台阶，也不授权修改D09Z两笔作者摆放。

唯一产品改动为`buildView`共同Scene深度请求D16Unorm→D32Sfloat。首建／resize／恢复仍同一buildView；保camera／Near／投影及native矩阵、全部材质depth／排序／透明策略、能力失败／目标与旧flight退休链，不加回退／模式／shader／FW改动。Game1.27主设备申请D16的原交付事实继续承认；本产品为用户视觉近似目标选择32位，不推定原驱动物理精度或原机逐像素。

## 精确白名单

- B产品仅`internal/render/resources.go`；新测试`internal/render/depth_precision_r93_test.go`内嵌既有fakeResources并只覆盖CreateTarget，不改renderer_test.go或建通用fake框架。
- C文档仅本计划、`docs/CONSTRUCTION-PLAN.md`顶部、`docs/INTERFACES.md`当前Scene目标合同、`docs/RENDER-BEHAVIOR.md`对应深度段。
- 以下28个既有GPU Go只适配当前执行代码的TargetDescription／FormatSupport及相关文案为D32；原`oracle.Target.DepthFormat=="FormatD16Unorm"`仍解释历史元信息，全部JSON oracle／gold／expected pixels／已封报告不改、不冒重跑：

1. `internal/render/dnc_color_r70_gpu_test.go`
2. `internal/render/fog_evaluation_r67_gpu_test.go`
3. `internal/render/geos_sort_r39_gpu_test.go`
4. `internal/render/model_coverage_r74_gpu_test.go`
5. `internal/render/model_group_average_r62_gpu_test.go`
6. `internal/render/model_group_small_r69_gpu_test.go`
7. `internal/render/model_material_input_r72_gpu_test.go`
8. `internal/render/model_node_arithmetic_r37_gpu_test.go`
9. `internal/render/model_scalar_cursor_r36_gpu_test.go`
10. `internal/render/model_scalar_gpu_r34_test.go`
11. `internal/render/pre2_gravity_r63_gpu_test.go`
12. `internal/render/pre2_motion_r55_gpu_test.go`
13. `internal/render/pre2_rate_rgb_r66_gpu_test.go`
14. `internal/render/pre2_size_r64_gpu_test.go`
15. `internal/render/pre2_velocity_r65_gpu_test.go`
16. `internal/render/pre2_visibility_r41_gpu_test.go`
17. `internal/render/renderer_r28_gpu_test.go`
18. `internal/render/renderer_r30_gpu_test.go`
19. `internal/render/renderer_r29_gpu_test.go`
20. `internal/render/renderer_r31_gpu_test.go`
21. `internal/render/ribb_color_hint_r47_gpu_test.go`
22. `internal/render/ribb_native_integer_wire_r45_gpu_test.go`
23. `internal/render/ribb_scalars_r43_gpu_test.go`
24. `internal/render/ribb_texture_slot_r44_gpu_test.go`
25. `internal/render/ribb_visibility_r42_gpu_test.go`
26. `internal/render/stand_game_r33_gpu_test.go`
27. `internal/render/texture_matrix_r40_gpu_test.go`
28. `internal/render/unit_item_preview_r75_gpu_test.go`

## 限定验证与提交

根集中CPU仅三完整父：新`TestR93SceneDepthTargetLifecycle`、旧`TestRendererViewFailureRetirementAndClose`、`TestRendererPresentationRecoveryRetainsAuthorAndDoubleGate`；新父以独立D32字面期望核首建／resize／恢复实际目标与生命周期。无race／旧大GPU矩阵／全仓／性能或保存冷开矩阵，不因适配28文件就称其GPU已跑。

根正式构建后原图冰岛Near16、绿色平台、长石铺台各一机位及一次默认距离1650／俯角56°／Near1的近景，共4PNG；每次核当前Doc／Revision／camera／simulation及完成capture receipt，再由根目视。该近景不触发FitCamera／Navigate，不承GUI zoom路径验收。Near256仅留诊断，产品不借放大Near绕过精度问题；实际SHA与原图只读／Save0保源。新产品成功后再身份核对并退休旧正式PID324400，不提前把旧来源换挂新维护提交。

证据沿根R93独立槽，根scratch≤128MiB、C own scratch≤16MiB；新GoWork在bin/0.17.52/verification独立槽，由根集中清理。旧暂停wt、6处拒绝残留、??nul与无关改动不动；禁config任何访问／文件hash／派生／原软件取证。计划＋完整实现保存第一待验检查点，修复与限定验收另存；当前不预填通过或全目标完成。
