# R86u：单次维护账复用与原纹理只读共享

2026-11-02。维护基线`419505b`，实际继承产品`4abd7e52272472285bea9d37e73909157c6f4211`，原`?? nul`保留；维护HEAD不替产品source，[R86t已封验收](ACCEPTANCE-R86t-RESOURCE-COMPOSE.md)不改。目标仍active，仅纳渲染／编辑所需；本批已审定并授权A／C完整实现，待根集中验收。保持已有优化组合，其它覆盖／KKWE／worktree暂停，不扩FW／GPU池或实际游戏逻辑。

## 单次M的blight会话

A新增私有字段的不透明ScheduledMaintenance，仅活在一次M，不添State／Plan字段或通用ledger。接口为：

```go
func BeginScheduledMaintenance(before *State, check func(workspace uint64) error) (*ScheduledMaintenance, uint64, error)
func (m *ScheduledMaintenance) Apply(in UpdateInput, chunks []cliff.ChunkID) (Patch, uint64, error)
func (m *ScheduledMaintenance) RebindSurface(surface *cliff.State) (*State, uint64, error)
```

Begin先付会话小头＋一次union workspace，再量真实Owned；第二返回值仅M scratch，进入Doc.docLive。Apply第二值为相对M.before真实新增，不混当前Owned。仅meta／chunks两个实际root指针均不变才复用Owned／NewOwned，精确调整State头及DocumentID实际backing／长度；真COW／diagnostic Records／几何变化沿原完整Owned／NewOwned刷新。成功后才切current，失败整M拒接、旧根不变。

final Rebind同类头账并封键，Plan封口前scratch退出，最终Retained仍原独立union。原Scheduled／Rebind／raw／multi-held API及预算／Stage／writer／consumer／lease保持。

## 专用原纹理只读口

A新增`func (d *Document) ReadOriginalTextureView(name string) ([]byte, error)`。普通ReadOriginalMember与W3E／DOO保护分支保Clone及错误／Close顺序；专用hit借cache原body，miss接管私有reader独占data入cache后借同slice真实cap，不用三索引缩cap，不改原容量／驱逐语义。Close／驱逐只解除引用、不覆写，JPEG资产及旧flight以强Go slice保活，不跨Doc缓存或加通用lease。

独占合同仅限document私有originalReader.read成功值：生产stormArchive每次read新Go buffer，两个成功假reader也Clone；Document.NewFromMembers不注入reader且复制W3E／DOO。泛sceneimport fakeMap可返回别名，绝不能推定独占。

C仅classic_resources.go使用专用modelReadClassicTextureLease；import.go抽原read私有map读取函数，仅对具体*editdoc.Document类型断言成功的专用纹理路径选择ReadOriginalTextureView；泛Map／未知wrapper／fake（含嵌入Doc造成同名方法提升）及普通modelRead仍走原ReadOriginalMember。不得用同名可选结构接口接纳未知实现，以免绕过来源／失败语义；不加能力注册／guard／lease。model_budget.go复用原encoded预扣／credit／Source Size-Read守卫／transfer／真实cap核算。保missing→client、ResourceReadError、LogicalSource、旧Key／全mip／坏源替代／取消／fork回退。BLP／JPEG（含R86t）及TGA输入不写，渐进4分量先复制再改；经济Take直接强持encoded，不加B raw getter或reflect窥私字段。

仅cache与经济JPEG同时存活的交集真正少一份常驻；不经济／其它格式主要省瞬时Clone，不称33MB全省。旧4abd CPU中M6.09／blight walk2.64／NewOwned1.37／OwnedUnion1.27秒包含不相加，正文不变比例未知；旧6cf堆来源`tmp/r86t-resource-followup-20261102/r86p-member-retained-paths.txt`中原成员71.23MiB、classicTexture61.54、cache.put33.45／return37.78均不等于经济JPEG交集或WS，不预填收益。

## 精确白名单

| owner | 产品 | 测试 |
|---|---|---|
| A | `internal/war3/blight/topology.go`、`internal/war3/blight/update.go`、`internal/editdoc/terrain_schedule.go`、`internal/editdoc/cache.go`、`internal/editdoc/document.go` | `internal/war3/blight/ramp_test.go`、`internal/editdoc/terrain_schedule_test.go`、`internal/editdoc/save_test.go` |
| C | `internal/sceneimport/classic_resources.go`、`internal/sceneimport/model_budget.go`、`internal/sceneimport/import.go` | `internal/sceneimport/classic_resources_test.go`、`internal/sceneimport/ribbon_budget_test.go` |

合计8产品／5测试，配套四文档为本计划／施工表／INTERFACES／D02。已核R86b父实际位于`internal/war3/blight/owned_pair_r86b_test.go`，该文件仅完整执行、不修改；新增会话／独立union oracle对照落ramp_test.go原R11父，不扩测试文件。

## 根集中直接验证

CPU120秒／race360秒，仅8完整父及全部子项：

- blight：`TestR11RampBlightFourNeighborNativeReference`、`TestR86bNewOwnedBytesLargeLayoutPair`
- editdoc：`TestR11TerrainScheduleColdScopeOrderAndPNStages`、`TestResidentOriginalCacheBoundsAndFailures`、`TestResidentSaveBusyReadersAndCheckpoint`
- sceneimport：`TestR3SceneImportColdDefinitionRetainsHiddenLayersAndReachableTextures`、`TestR3SceneImportFormatPriorityAndCorruptReadStayDistinct`、`TestR16SceneImportRibbonCreditBeforeReadAndDecode`

沿原oracle核Stage／zero正文／真COW／diagnostic旧几何共享／失败预算／旧根；沿现夹具核真实Document专用选择、普通隔离、未知Map原路、输入不变、旧Key／全mip／source／预算拒绝／fork，不添镜像父。

无shader／FW变化，不额外GPU夹具，旧R86t R5保原source；根新源正式真实Vulkan cold／reopen／far三PNG与自然Windows，原图Save0。为量CPU遍历及sharing，沿旧main-only CPU／heap入口各一次新槽，不重叠正式窗口；无全仓／FPS／编辑Save／KKWE，旧诊断保原source，不混Win／Go／GPU或把GC当产品修复。

`tmp/r86u-shared-source-maintenance-20261102/`上限64MiB，EXE／PNG沿`bin/0.17.52/`新source槽。计划与完整实现第一检查点，验后三维护第二；owner一次full-off gofmt，不Go／产品／Git／清理／派生／config或文件hash，根统一验收及Git。本批已审定并授权A／C完整实现，待根集中验收，唯一状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 限定验收（2026-11-02）

实际产品／8完整父全部子CPU与race／正式和main诊断构建均为`445be237597ce8713b00800f3f2dd4187a9ed610`，无测试后修复，构建时仅原`?? nul`。三包六result/log全PASS、无SKIP／FAIL／DATA RACE，正式build ready=true、exit0；后置维护不替产品source，原件入口见[验收报告](ACCEPTANCE-R86u-SHARED-SOURCE-MAINTENANCE.md)。

正式PID296348冷18.312／重开22.750秒、重开安装18.125，旧加载Step／pose各0，对4abd单次约快17%／18%，不称稳定或单项贡献。far camera2／Token8／SampleSerial10／Order3／error null，三PNG齐、根看cold／far整体保持，窗口保留、Save0；cold末Presented4仍保旧token1 presentation LastError，不称全程无错。

正式far后自然WS1,352,925,184／private1,852,817,408／peakWS1,847,975,936字节，未强制GC，对4abd小幅降低但仍偏高、不冒200MB同口径达标。堆诊断冷16.969／重开21.984秒，loaded Go480,226,456／reopened481,465,064字节，对前一增一减且Windows重开升；采样454.48MiB、bytes.Clone不在前20，不冒整份Clone归零／省33MB。

CPU诊断窗口24.40秒／31.07 CPU秒、first24.859，比4abd整体更慢，未重跑挑优；M6.09→4.91，blight全相关聚焦0.12含初始构造，不与旧walk2.64同域比、不把新未采到函数写0。源码／oracle／采样共同证明目标遍历减负；idct代码未变而样本1.97→2.69，保单次波动，不称退步或撤回。包含不加，main-only新槽、无资源统计overlay，后处理不重叠正式窗口。

旧4abd geometry查询首次无匹配及修正r1原件保留，35.30MiB为registerClassicGeometry CPU pending、非显存，无新采样或产品改动。本轮无额外GPU fixture，旧R86t R5保原来源，新源图形范围为真实Vulkan三帧；未全仓／FPS／HTTP编辑Save／KKWE，CPU保存fixture不等本图Save。

本批限定已验、目标仍active。下一页私有后备需先裁同lease副本／完成门，不能仅改两flags；35MB几何同为待选候选，未授新源码、不立修复或新状态机／全局池。性能内存主线继续，其它覆盖／KKWE／worktree暂停。
