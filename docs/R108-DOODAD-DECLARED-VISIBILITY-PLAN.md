# R108：普通DOO声明盒绘制资格计划

2026-11-04，基线`d6f6cb7e74891b23b4904db73411e2d009134863`。根已审定完整20件／七父预算，A／B／C整批实施中；CPU与实际图均未运行，不预填黑覆盖已消除。计划与完整实现保存第一待验检查点，唯一阶段及实际产品来源见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 新依据与完整范围

[交付身份](../tmp/r108-doodad-visibility-20261104/evidence-intake-r0.json)绑定用户work45附篇11及转储的路径／size／mtime，研究HEAD不能独自绑定新文本。[A最终设计](../tmp/r108-doodad-visibility-20261104/lanes/a-native-design-r1.md)已闭CDoodads列表前置声明盒门；09／10部件byte非零及内部push条件不能推出可见列表成员。用户[ANALYSIS第9节](ANALYSIS-D041-BLACK-OVERLAY-20261104.md)仅引用、不修改；[C追加裁决](../tmp/r108-doodad-visibility-20261104/lanes/c-input-review-r1.md)与[B方案](../tmp/r108-doodad-visibility-20261104/lanes/b-render-proposal-r1.md)采用共同NodePose取头保共享，不实施早期cache拆槽候选。

本批仅给Game普通DOO（doodad／destructible）自身GEOS／PRE2／RIBB补声明资格，不复刻列表空间索引、懒载或停tick；unit／item、shore、SPN／ATCH／PREM派生、flattened LIGHT、GroundSplats、模拟／clock保持原域。同源可跨family使用，不能按TypeID／slot／路径或AssetKey全局隐藏。

## 输入、缓存与恢复合同

1. A的`GameModelDefinitions`及B的`ModelAsset`新增`HasRootExtent bool`、`RootExtent mdx.ModelExtent`值字段。共同`NodePoseDefinition`唯一构造点同次parsed Model原样保存头，新增nil安全`RootExtent() (ModelExtent, bool)`值getter，覆盖Game与Legacy纯PRE2／RIBB；Game聚合也带同一头，纯FX不借缺失Classic。无新parser／全局目录，不以GEOS补声明、补零或排序min/max；无头记录保现绘制域。
2. `Object.DoodadVisibility bool`只标普通DOO来源；C沿`ObjectFor`传递。复用`Appearance.EffectiveScale`原DOO轴有符号逐轴×DefinitionScale与World平移`{m12,m14,m13}`回War3 XYZ，不从旋转基长反解、不取abs、不新建重复scale／origin字段。ShadowOnly仍先跳主draw，不为清bool扩写集。
3. C沿现`modelNodePoseDefinition`调用唯一头getter，将值穿result／compiled-body／Game-only／canonical及命中视图；Legacy纯FX共享的共同根也有原头，不把未传字段的false冒无MODL。保R30现Game／Legacy物理定义共享与单槽断言，不拆cache、不重复解析，不改版本准入／SourceKey／物理ABI，不造Known状态。
4. 新头以原位型纳source同一性／catalog／canonical-body闭包；Object标记纳现共同CP完整性及对象缓存／帧摘要。真实Prepare、同Doc Recovery、新Doc重建与作者scale更新均保源／头／标记；不回查原包热解析，不改作者DOO／材质／纹理／depth／priority。

## 数学与实际提交

5. A纯核`DoodadDeclaredCullBox`保原0.1短正跨度修正、独立f32落点、原角次序／负scale／无旋转；`DoodadVisibleInView`先四个严格2D比较，再normal<0选原角、按原距离负号位测六面。反号不是恒拒，不新增finite／min>max拒绝门，不用Pick／sphere替代。
6. B按本次成功SetView的实际VP反投影clip八角、除W并XZY→XYZ落f32，XY外扩256，冻Rect／Planes；不借带地形身份的ScheduleCamera，不硬定Far5000。SetView或Prepare失败保旧view／旧frame；不冒原机矩阵规范化逐bit。
7. 保ordinary／derived完整采样与绑定／publication／eligibility校验；prepareSkyFrame后、最终排序前，按普通ObjectID/gen及真实P2／RIBB实例映射筛自身q20／q24，保持相对序／材质／前缀规则。finish仍完整执行，实际draw摘要／计数反映过滤；随后原GEOS AABB额外裁剪不变，旧packet／页lease不动。
8. D041实际Far30000独立四比较为TTFT：c2.x=-12870.34765625不大于rect.minX=-9650.099609375，先2D拒；不能仅凭X跨度41300>35840推通过，也不能硬判所有反号拒绝。真实图仍须验证，未宣称最终原机像素或KKWE新动态采样。

## 精确二十件写集与CPU预算

| owner | 已审定完整写集 |
|---|---|
| A三产品 | `internal/war3/mdx/`新`doodad_visibility.go`、`game_model_compile.go`、`node_pose.go` |
| A一测试 | 新`internal/war3/mdx/doodad_visibility_r108_test.go`，父`TestR108DoodadDeclaredVisibilityNativeMath`、`TestR108GameModelRootExtentMetadata` |
| B八产品 | `internal/render/types.go`、`renderer.go`、新`doodad_visibility.go`、`model_sample.go`、`model_classic.go`、`model_recovery.go`、`shadow_bitmap.go`、`model_snapshot.go` |
| B一测试 | 新`internal/render/doodad_visibility_r108_test.go`，父`TestR108RendererDoodadDeclaredVisibility` |
| C两产品 | `internal/sceneimport/classic_resources.go`、`internal/sceneimport/import.go`；app产品为0 |
| C一测试 | 新`internal/sceneimport/doodad_visibility_r108_test.go`／`TestR108SceneImportDoodadDeclaredVisibility`；R30旧测试原文保持 |
| C四文档 | 本计划、CONSTRUCTION顶部、INTERFACES与D-01各一窄合同；历史计划／验收／用户分析不改 |

全批A4Go＋B9Go＋C3Go＋四文档＝20件；CPU仅三包七完整父，不按文件整跑：A上述两新父，B新父及旧`TestR3RendererRecoveryCheckpointAndOrderedTail`、`TestR3RendererOrderNativeProducerAndDistance`，C新父及旧`TestR30SceneImportSourceVersionConsumersAndRecovery`。后者保原物理共享／单槽／版本／SourceKey断言，不为数目堆例。

独立expected在运行前冻结：正序盒不误剔、反号宽视可过／实际D041先2D拒、负scale与旋转无关；普通自身GEOS／P2／RIBB同门，非普通同源与无头保原；错绑定仍失败且旧包不变；头／bool／CP各自改位不被旧身份缓存掩盖。C以真实包Prepare／Recovery／新Doc核原头与纯FX，ShadowOnly只核不产主draw，不要求字面false。

## 实际验收与保护

不新GPU框架。根新正式源对原刷刷刷冻结同机位作一完成／presented PNG，核D041黑覆盖消除及正常地标保持；另Dalaran午夜已冻机位一新PNG核有效声明盒／FX未大面积误剔。沿现capture强Doc／Scene／作者／camera／environment／simulation／sample身份，两图由根亲看，Save0，不用CPU角值充像素。

无runtime原机采样／race／整仓／存盘冷开／大矩阵／性能测试。R107仅提案与旧d6 baseline留`tmp/r107-pre2-storage-20261104`，不充cull改后优化收益；R108接纳后再以新源接PRE2优化。最后正式来源0f692；[PID331044已停止](../tmp/r107-pre2-storage-20261104/old-formal-stop-r0.json)，旧base尚保，R107 baseline进程／base／GoWork／两WT已清，当前无保活正式PID，R108成功后根另开新formal。

证据`tmp/r108-doodad-visibility-20261104`≤128MiB，A／B／C lane各≤16MiB；0.17.52／FW7bcb／libs14ec保持。owner仅受改Go一次完整22seed／off格式及actualgoenv，各用新versioned槽；编译／CPU／产品由根集中并负责清理。禁config访问／文件hash／PE／IDA／RPM／客户端取证／派生，旧WT／六处残留／nul及原图保护不动。本检查点待集中验收，不把格式或源审充产品通过，整体目标继续。
## 2026-11-04：MODL读序更正与候选撤回

原主体按形成时冻结；其中D041“反号MODL／四比较TTFT先拒”的结论撤回。[原字节读序](../tmp/r108-doodad-visibility-20261104/modl-layout-r0.json)确认1324B交付模型body+340起七float为`[1280,-1280,-1280,-1280,1280,1280,1280]`：首项是Radius，随后Min／Max均正序；V3既有reader与交付native MODL_reader同序。11错把Radius当MinX，不能据此推D041被可见列表门拒。

CDoodads存在普通可见列表声明盒门的静态事实保留，但它不是本场黑面已定因。CPU r0的A／B五完整父通过；C旧R30在r1通过，新冷夹具仍在公开Prepare前因影子类型输入失败，未达七父全通过。实际72de源一PNG黑覆盖仍在，Dalaran未跑；构建及两来源守卫通过不等效果接纳。

根已以[43cecb8](../tmp/r108-doodad-visibility-20261104/rollback-r0.json)将本候选17Go恢复d6，产品差异为空；候选完整源f162及8bbb测试修正保留在候选历史，主线R30原文已还原。现行接口与D-01的本批active合同删除，用户ANALYSIS／外部11不修改。已验0f正式[预览已恢复](../tmp/r108-doodad-visibility-20261104/accepted-preview-r0.json)，PID324812／正常Presented／Save0，无新PNG；最终记录见[读序审查](REVIEW-R108-D041-MODL-ORDER.md)及[当前表](CONSTRUCTION-PLAN.md#当前状态)，不继续修夹具或运行产品。
