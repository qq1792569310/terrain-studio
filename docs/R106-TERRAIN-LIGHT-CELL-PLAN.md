# R106：地形局部灯1024格首查询复用计划

2026-11-04，基线`c7aa8b93c8069c3dad61021d782c94aafbe58390`。根已审定，B完整三Go已保存为`fa508be9048ba632130c22dcc4510451e62c0cce`，本计划以其为父源保存；集中CPU已限定通过，候选构建与实际图尚待完成，产品接纳未定。阶段及实际产品来源只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 依据与范围

[A冻结源审](../tmp/r106-terrain-light-cell-20261104/lanes/a-light-selection-r0.md)已闭0CC650评分、方向族优先与1024格首查询复用；8191是哈希桶号，不是灯容量。现V3每512宽chunk独立排名，同格内可能换灯。本批只补chunk族缓存，不改评分或未知灯域。

[B旧render审计复核](../tmp/r106-terrain-light-cell-20261104/lanes/b-render-review-r0.md)确认R-01～05已有修复或撤回前提，R-06／07／10未达正常输入必修门；[C旧资源审计复核](../tmp/r106-terrain-light-cell-20261104/lanes/c-resource-review-r0.md)确认A-01／02已由R92／R92b修复，其余无正常1.27可授触发。单位／物品／建筑type0已有冷目录→真实Owner→GroundImages draw，不重列整类缺失。

[R105诊断](../tmp/r105-water-order-20261104/verification-summary-r0.json)是`c7aa8b9`临时水后置overlay对正式`aa6fcb6`同机位图：主黑矩形仍在，水观感改变，产品未改。此负结果不证明KKWE剔除或原生水序，也不支持本批修D041。

## 接线与冻结合同

1. 唯一产品接点`chunkLightCandidates`：以`cells map[uint32]localLightSlots`替换原`chunks`排名map，不叠加缓存；保chunk起始角点XY／盒高中值receiver，XZY平面取X、Z，高度不入格键。
2. 每轴严格`floor(f32(f32(512+worldAxis)*0.0009765625))`；先两次f32再floor，负值不截零。`key=uint32(uint16(cx))|uint32(uint16(cz))<<16`，不取8191桶号合并不同格。
3. 同格首个真实chunk仍以其原始XYZ调用`choose`，按`max(Unit剩额,Terrain剩额)`冻结最多八索引，后续chunk共用该序前缀；方向族优先、距离／ambient评分、同键源序、4096灯与各域`8-DNC方向灯数`保持。
4. Terrain截断值副本、水取Unit剩额；`words`／16B `rows`仍逐chunk只追加，保16384行上限、独立count、旧上传前缀／packet／PerFlight与退休。地表／shade／blight／崖坡／水／静态image和动态UBR沿既有chunk消费者共用。
5. 每Prepare新建`localLightFrame`即本批失效边界，旧capture不回查新灯输入；模型／PRE2／RIBB仍按所属实例锚选灯。未复刻原生模型／地形全共享collector、完整首query次序或灯池代数stamp，不把原生stamp称纯帧号。
6. 无灯／全局关灯、水Lighting=false、零额度及旧flight沿原链；不改shader、ABI、API、producer、DNC组选组、矩阵、作者、clock或预算族，不以本轮缓存声称性能／内存收益。

## 精确七件写集

| owner | 文件与边界 |
|---|---|
| B唯一产品 | `internal/render/local_light.go` |
| B新测试 | `internal/render/local_light_r106_test.go`，父`TestR106TerrainLocalLightCellCache` |
| B旧测试 | `internal/render/local_light_r89d_test.go`仅R97原`f.chunks[0]`私有读侧适配cell，灯序／bytes／pixel expected不变 |
| C四文档 | 本计划、`docs/CONSTRUCTION-PLAN.md`顶部／索引及过时整类缺口、`docs/INTERFACES.md`与`docs/RENDER-BEHAVIOR.md`局部灯现合同 |

不改历史验收／封存计划／gold、用户ANALYSIS文档或app/import产品；A仅已交源审。候选与计划保存第一待验检查点，接纳／限定验收另存，计划不代表改善已验证。

## 中央验证与接纳门

根仅跑`./internal/render`四完整CPU父：`TestR106TerrainLocalLightCellCache`、`TestR89gChunkLightSamplesStartCorner`、`TestR97WaterLocalLightBudgetsAndFrozenRows`、`TestR80LocalLightPacketModelAndTerrain`。独立字面输入核同格首次／反向查询、邻格、负边界、高度无关、两域前缀、旧packet和新Prepare失效；沿A冻结格键，不从got回填。

无新synthetic GPU父／台架。根沿既有工具对同一Dalaran dome午夜／fogoff机位保存before／候选after真实完成新帧、来源及capture身份并亲看；[已录before](../tmp/r106-terrain-light-cell-20261104/visual-before-r0.json)为旧正式aa源／1298摆放，非候选结果。格内接缝或选灯观感有改善且无明显恶化才接纳，若仅扩大更差色块则保原件、不合入。CPU槽不是像素；1024格边仍可硬变，41盏高ambient灯不保证全部消除。

根再以接纳源正式构建、原刷刷刷同机位常规PNG／6146摆放／Save0核正常显示；不冒D041已修／原机同像素／全部灯域。无race／全仓／旧大GPU／性能／存盘冷开矩阵，未变编辑保存链不重跑。

根证据`tmp/r106-terrain-light-cell-20261104`≤128MiB，owner各≤16MiB；EXE／GoWork沿`bin/0.17.52`新槽由根记录／清理，格式及运行沿后续授权与完整22seed／off环境。FW7bcb／libs14ec／0.17.52保持；正式`aa6fcb6`／PID328640保至新源成功，旧WT／六处拒绝残留／nul及用户文件不动，禁config访问、文件hash、PE／IDA／RPM／客户端取证、派生和owner自行清理，整体目标继续。
