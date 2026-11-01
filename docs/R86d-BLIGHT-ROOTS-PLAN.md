# R86d：荒芜多根去重工作区按布局计

2026-11-01。分支codex/r86d-blight-roots（worktree `tmp/wt/r86-open-budget`），基于MAIN f19e0ce（含R86c）。实际阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 1. 结论

- `blight.OwnedUnionBytes`去掉固定2MiB门，只保留“不超过16个状态”。去重工作区改由新导出的`blight.OwnedUnionWorkspace(states)`按本图布局与不同meta根、块根数报价，调用方在并集前预扣。
- 删除`blight.OwnedUnionWorkspaceBytes`（2MiB）与`editdoc.TerrainRootsWorkspaceBytes`（8MiB＋2MiB）两个固定常数。
- 修正R86c §7的触发描述：调度模式下复合笔刷、水批各stage的荒芜状态由`DeferTopology`克隆当前根，只换meta，块根始终只有一个，所以193×193上这两条路径原本就能过；两个不同块根出现在维护物化荒芜块之后的held根报价（冷根＋当前根）。原门真正挡住复合笔刷与水批的是257×257及更大的图：单块根即超2MiB。

修复前的结果：前三列为HEAD上的临时探针（未提交）；held根一列取自§3反证运行，即带荒芜块夹具、临时加回固定门。

| 图 | 复合笔刷 | 水批 | 维护 | 维护后held根报价 |
|---|---|---|---|---|
| 193×193 | 过 | 过 | 过 | 两个块根，`CapacityExceeded` |
| 257×257 | `CapacityExceeded` | `CapacityExceeded` | `CapacityExceeded` | （维护已失败） |

修复后按布局报价（定向测试日志）：193×193 held根2999296B、复合5段1563136B、水批1521152B；257×257 held根5321984B、复合5段2767872B、水批2696960B。除193×193的复合与水批外都超过原2MiB。

## 2. 改动

产品：
- `internal/war3/blight/topology.go`：`ownershipWorkspace`改名导出为`OwnedUnionWorkspace`，算式不变；`OwnedUnionBytes`不再按固定字节门拒绝；删除`OwnedUnionWorkspaceBytes`。
- `internal/editdoc/terrain_plan.go`：
  - 删除`TerrainRootsWorkspaceBytes`。held根报价＝崖并集目录＋`blight.OwnedUnionWorkspace(b)`。
  - 复合封存在量测荒芜并集前，把`batchRetained`、各stage R之和、父元数据与按布局的去重报价一起核入`MaxTraceBytes`，不足返回`ErrHistoryBudget`。原来这里没有显式预扣，只靠固定门兜底。
- `internal/editdoc/terrain_water_batch.go`：trace核算里的固定2MiB改为`blight.OwnedUnionWorkspace(bs)`。

单根内部调用（`RebindSurface`、`DeferTopology`、`Scheduled`）不改。编辑与维护路径由R86c的`PairWorkspaceBytes`预扣覆盖；绑定时的`RebindSurface`是冷入口，无预扣。原门在大图上失败时，它和`DeferTopology`会静默保留克隆前的成本，现在改记真实并集字节。

测试：
- 新增`internal/war3/blight/owned_union_r86d_test.go`、`internal/editdoc/blight_roots_r86d_test.go`。
- 修改`internal/editdoc/terrain_schedule_test.go`：held报价断言改为崖目录加荒芜布局报价，去掉“原十MiB默认”。修改`internal/war3/blight/owned_pair_r86b_test.go`、`pair_workspace_r86c_test.go`：跟随改名，原常数处写明2MiB。

## 3. 验证范围

只跑新测试与直接受影响的旧测试。非race，未跑GPU门。

- `TestR86dOwnedUnionWorkspaceFollowsLayoutAndRoots`覆盖以下几项：
  - 193×193共享meta时，两个、三个不同块根的报价与公式逐字节相符；
  - 三块根的并集正文逐字节相符（共享meta与重复状态只计一次）；
  - 257×257单根报价为2696192B，并集可量测；
  - 超过16个状态仍报`CapacityExceeded`。
- `TestR86dBlightMultiRootUnionFollowsLayout`（193、257两图，带8×8荒芜块，trace按生产`CandidateBudgetBytes`）：
  - 局部维护物化荒芜块后，冷根与当前根是两个不同块根，held根报价等于崖目录加荒芜布局报价并成功量测。
  - 随后复合笔刷（5段）与水批（3段）都成功；257×257两条并集报价都超过2MiB。
- 反证：把`OwnedUnionBytes`临时加回固定2MiB门后，上面两个新测试都失败（193 held根、257维护、单元测试多根并集都报`CapacityExceeded`）。已还原。
- blight整包通过。editdoc受影响子集（R86d、R25 Composite、R14／R13 Water、R11 Schedule／Ramp、R21、R24、R8 Blight、R10 TerrainPlan、R13 TerrainHistory、KKWE原子预算）40项通过。
- editdoc整包另有4项失败：`TestR10CliffSupportDomainAndNativeTail`、`TestResidentSerializePreservesUntouchedRecordsAndNetUndo`、`TestResidentArchiveSaveAndReopen`、`TestR9SpecialSharedRuntimePathingAndHistory`。用`go test -overlay`把本轮6个改动文件换回f19e0ce并去掉两个新测试后同样失败，与本轮无关。
- app经`TerrainRootsOwnedBytesWithWorkspace`回调受影响的15项通过：R25复合、R24历史、R21、R11 Ramp、R10 Topology与Recovery、R76。R76需设`TERRAIN_V3_R76_INPUT_DIRECTORY`为`bin/0.17.50/acceptance/r76-nobone-input-r2`。
- render `TestR11TerrainRamp*`／`TestR11TerrainPalette*`共4项通过。
- `go build ./internal/... ./cmd/...`通过；改动文件gofmt干净；blight vet无输出；editdoc vet只有本轮未动文件的4处composites提示。

## 4. 未做

- 崖侧`cliff.OwnedUnionWorkspaceBytes`（8MiB）仍是固定门：非付费复合并集与`TerrainRootsOwnedBytes`无grant入口还在用它，属R87c范围，本轮未动。
- `TerrainRootsOwnedBytes`无grant入口现在不预扣荒芜目录。该入口只在测试中调用，产品路径都走`WithWorkspace`。
- 未在真实大图产品EXE上复验。按R86c §7，321×321、353×353、481×481三图未启用地形调度，不经这些路径；本轮只有单元与定向测试证据。
- 未跑race、GPU门与整体验收。

## 5. 运行与证据

`bin/0.17.52/verification/r86d-blight-roots/`：`env.sh`、`editdoc-full.log`、`editdoc-affected.log`、`app.log`、`app-r76.log`、`render.log`、`baseline/overlay.json`（旧基线对照用的overlay）。
