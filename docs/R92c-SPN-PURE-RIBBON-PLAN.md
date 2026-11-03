# R92c SPN纯RIBB子源准入

2026-11-03。实施基线 `093cc93af8a5e4a191b0650f9b3531aa68c42cfc`；已验实际产品仍 `21a0993`／0.17.52，FW7bcb／libs14ec不变。根已审定完整计划并授五件整批实现；准入与两处回归已落地，尚待根CPU／实际新帧验证，不预填通过。阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 缺口与最窄实现

依据[已归档短提案](../tmp/r92c-render-coverage-20261103/proposal/proposal-r0.md)：`eventSpawn`经现Game冷loader取得子资源后，仍以 `Definition == nil && PRE2 == nil` 拒绝纯RIBB。普通loader、Ribbon序列元信息、构造、事件实例报价／发布／绑定／快照及退休已具备下游能力；本轮补入口，不新增RIBB管线或宣称原机像素错误。

唯一产品 `internal/sceneimport/event_resources.go` 将该拒绝条件增 `&& child.Ribbon == nil`，同步邻近中文政策／具名原因。仍拒无GEOS／PRE2／RIBB的子源，不顺带准入纯ATCH／PREM，不改变资源读取、来源SHA／Key、typed错误与白替代分类。

保 `eventSpawnExpandDepth=1`、原Game分域、出生帧只建RIBB实例且下一帧才发布、原序列退休及重送行为；Doc／generation、时钟／RNG、全部预算／lease／fork失败零发布及旧快照／Close保持。不增公开字段、接口、缓存、防御或编辑能力；现INTERFACES、D-01／D-02没有需随本门修改的SPN仅GEOS／PRE2现行明文，旧计划／验收不重写。

完整白名单五件：`internal/sceneimport/{event_resources.go,event_resources_r84_test.go}`、`internal/app/event_ribbon_r88b_test.go`、本计划及施工表顶部。完整实现与计划同检查点保存，其余文件不改。

## 输入与定向验证

- 原R84父新增真实SpawnData→冷loader纯RIBB用例，复用 `r16ResourceSource(false,false,...)`：独立断言GEOS／PRE2为空、Ribbon／NodePose与纹理来源存在、SPN binding确实登记；原坏源、空值和typed预算断言不放宽。
- 原R88b父保GEOS＋RIBB控制，参数化原helper／时间线补纯RIBB，覆盖出生迟帧、后续派生／snapshot与可信绑定、重送／旧快照持有及退休；不造大helper框架，expected不由got回填。
- 根集中CPU三完整父：`TestR16SceneImportRibbonPureMixedAndSpecializedSources`、`TestR84SceneImportEventResourcesAndMark`、`TestR88bEventSpawnRibbonChild`。不race／全仓／大GPU／保存恢复矩阵，旧纯loader父只复用不改。
- C已完成唯一一次三Go full-off gofmt，实际退出0；工具从既有tools.json发现，完整继承r86j环境22项／TEST实际r76目录，TMP／TEMP用own槽。仅静态检查，未执行Go测试、产品或HTTP；格式环境与回执在own `tmp/r92c-spn-pure-ribbon/format-{environment,result}-r0.json`，不冒Go实际env采样。
- 根负责正式build及既有R84受控小图：实际MPQ完整Prepare→runtime→draw，SPN Model指向纯RIBB，跨出生帧与后续有效时间点形成strip；核当前新帧身份并亲看独立Ribbon，不能以计数或父GEOS充绘制。沿0.17.52／pins，原图Save0，无保存／编辑重验。

自有tmp≤16MiB；根证据槽为 `tmp/r92c-render-coverage-20261103`。禁config任何访问、文件hash、清理／派生、第三方或其他wt写入。计划与完整实现同中文提交明确待根验证，限定验收另存；不预填通过或收益，D041另线不阻塞本覆盖块。
