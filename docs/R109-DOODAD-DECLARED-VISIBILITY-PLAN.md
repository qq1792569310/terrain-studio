# R109：普通DOO通用声明盒独立接回计划

2026-11-04，基线`e5b4af85d209640b032a7754af9f00b8b0e0d5d7`。[入账](../tmp/r109-doodad-generic-20261104/intake-r0.json)确认其产品同已验实际`6d9dfced4371090c56538e6ff91ba351a8c6ac02`；根已审定21件整批实施，集中CPU及实际图待验，不预填通过。正式6d／PID323428与base保留，实际阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 独立依据与完整范围

沿已冻[A定案](../tmp/r109-doodad-generic-20261104/lanes/a-decision-r0.md)和[C草稿](../tmp/r109-doodad-generic-20261104/lanes/c-plan-draft-r0.md)，接回`f162a1bdd4d10cf51f15ac083dd3014503e23232`的通用差异：普通CDoodads原MODL→严格2D→六面→可见列表有静态依据。现GEOS实际盒晚裁剪仍在，不能代替声明盒与GEOS／已发射FX范围不同的资格门；不是新增全部视锥裁剪，也不是D041已定因。

仅Game普通DOO的doodad／destructible自身GEOS／PRE2／RIBB；ShadowOnly原主draw跳过优先。非普通同源、unit／item、shore、派生ATCH／SPN／PREM、flattened LIGHT／GroundSplats及clock／模拟不扩。不复刻空间索引／懒载／停tick，不硬编码TypeID／slot／路径或改作者／材质／深度／排序。

R107七Go已经接纳，所有权／actual cap／增长峰值及失败回退须原样保留；按本基线接候选差异，不拿f162旧文件覆盖R107实现。R107每pose分配改善不等总体内存下降，Windows内存目标仍未完成；R109是用户要求的独立通用能力，不作性能／净省承诺。

## 元数据、资格与原子性合同

1. 共同NodePose同次parsed Model按值保存原头，nil安全`RootExtent() (ModelExtent,bool)`；`GameModelDefinitions`与`ModelAsset`带`HasRootExtent`／`RootExtent`值，覆盖Game及Legacy纯PRE2／RIBB，不借Classic／GEOS补头。无头保原域，不补零／排序min-max，不拆canonical物理共享、不重复parse／改ABI。
2. C经现nodeRoot保result／body／canonical／命中／source／catalog／恢复的原位型闭包；`Object.DoodadVisibility`仅标普通DOO来源，热ObjectFor沿原构造。signed有效scale仍原DOO各轴×DefinitionScale，origin取World平移`{m12,m14,m13}`回XYZ，不反解旋转／取abs或另存重复字段。ShadowOnly不为清bool扩app。
3. 纯核保原0.1短正跨度修正、f32落点、原角次序／负scale／无旋转；严格2D再按normal<0原槽／距离符号位六面，不设min>max恒拒。B由成功view实际VP反投影八角、XY外扩256冻结rect／planes，不硬定Far／借ScheduleCamera；失败保旧view／frame。
4. 完整采样／绑定／publication／eligibility保持，prepareSkyFrame后、排序前仅按普通ObjectID／gen及自身P2／RIBB映射筛q20／q24，保相对序并执行finish。GEOS实际AABB仍随后额外裁剪；不因未提交而删计费／tick或提前退R107 arena、GPU页／旧lease。头纳同源／catalog／CP完整性，来源bool纳对象缓存／CP／帧摘要；坏输入失败仍保旧包。

## 正确D041及独立expected

[1324B原模型](../tmp/r108-doodad-visibility-20261104/modl-layout-r0.json)body+340七float为`[1280,-1280,-1280,-1280,1280,1280,1280]`，首项Radius，Min全-1280／Max全1280。真D041沿已冻scale／origin／Far30000相机应2D为TTTT、六面过并保留；合成反号例明确定名，不再冒真实D041字节。不改reader／作者以维持旧expected，不承原机最终列表成员或消黑。

另冻非D041声明min=(1024,-1,-1)／max=(1026,1,1)、GEOS仍原点、rect±768的2D拒；声明600..602且六面立方体±512时2D过／六面拒。保接触拒、+0拒／-0保、非均匀／负scale／反号宽视及原IEEE门，不能用晚GEOS拒绝替代声明门证据。

C冷夹具按shadow列数值类型与资源路径语义修合法输入，不能将doodad数值类型0改为`_`；资源无影子用既有合法token，公开Prepare先达目标。旧R30仅将历史Unsupported要求换真实Lights数量／共用NodePose，原版本／报价／SourceKey／物理共享门保留。

## 精确17Go与四文档

| owner | 完整写集 |
|---|---|
| A三产品＋一测试 | `internal/war3/mdx/`的`doodad_visibility.go`、`game_model_compile.go`、`node_pose.go`、`doodad_visibility_r108_test.go` |
| B八产品＋一测试 | `internal/render/`的`types.go`、`renderer.go`、`doodad_visibility.go`、`model_sample.go`、`model_classic.go`、`model_recovery.go`、`shadow_bitmap.go`、`model_snapshot.go`、`doodad_visibility_r108_test.go` |
| C两产品＋两测试 | `internal/sceneimport/`的`classic_resources.go`、`import.go`、`doodad_visibility_r108_test.go`、`source_version_r30_test.go`；app产品为0 |
| C四文档 | 本计划、CON顶部／索引、IFC及D-01各当前通用能力窄合同；共21件，R107／R108历史计划／报告、用户ANALYSIS／外部11冻结 |

## 固定验证与保护

CPU仅三包七完整父：A `TestR108DoodadDeclaredVisibilityNativeMath`、`TestR108GameModelRootExtentMetadata`；B `TestR108RendererDoodadDeclaredVisibility`、`TestR3RendererRecoveryCheckpointAndOrderedTail`、`TestR3RendererOrderNativeProducerAndDistance`；C `TestR108SceneImportDoodadDeclaredVisibility`、`TestR30SceneImportSourceVersionConsumersAndRecovery`。

沿原例核真实头冷暖／新Doc／热scale／同源非普通与无头、共享定义／compiled-body／CP身份、自身三族、坏绑定失败旧包稳定；先冻独立expected，不从got回填，不加产品注入。根以原刷刷刷同机位与Dalaran午夜各一新PNG／完整receipt／Save0，核正常地标／声明模型／FX无明显大面积误剔；正确D041保留且黑覆盖可继续存在，消黑不是门，正常图不冒原机像素。

无新GPU台架／性能测试／race／整仓／大矩阵／新增编辑保存冷开。root round`tmp/r109-doodad-generic-20261104`≤128MiB，owner≤16MiB，.52／FW7bcb／libs14ec固定；Go／产品／清理由根集中，owner仅整批授权后受改Go一次完整22／off格式及actualenv、新versioned GoWork。当前按已审整批实施，C四Go与四docs一并保存待集中验收检查点，不编译／测试／产品；config／hash／原PE／派生／自行清理禁令不变，旧WT／六处残留／nul／原图保护保持，旧正式保至新源成功。
