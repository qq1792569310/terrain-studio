# R79b：子模型渲染覆盖（SPN子模型自身EVTS展开一层）

起点ead6eb2（MAIN，含R86、R87、R89与R37修正），分支codex/r79b-submodel；版本由根统一升，本文件不填构建来源。worktree未提交，待根合并与集中验收。

## 1. 范围与统计方法

范围是R79、R84、R88b记下的五项子模型缺口：

| 代号 | 缺口 |
|---|---|
| G1 | PREM粒子子模型带PRE2／RIBB或缺GEOS时整槽不画；G1b：PREM子模型自身的ATCH／PREM／可视EVTS不展开 |
| G2 | SPN子模型的ATCH、PREM与自身可视EVTS不展开 |
| G3 | 既无GEOS又无PRE2的纯RIBB SPN子模型不画 |
| G4 | 带RIBB的SPN子实例出生帧迟一帧 |
| G5 | PREM的TGA／贴图路径或空路径不画 |

统计用临时测试（未入库，放在worktree外），沿产品同一Game冷加载栈逐父模型走PREM槽、SPN源与ATCH槽。附件子实例运行时会展开（R77），其PREM／SPN缺口计入父。同一实际路径只记一次。

- 1.27客户端：UnitUI、Doodads、DestructableData、ItemData（含numVar变体）与Water.slk岸浪族，候选1704、可载1550。分母：ATCH子41、PREM槽60（R79另一扫描口径为31父82槽，两者G1／G5命中均为0）、SPN源170（解析161）。
- plan-r0的12张图：逐图独立进程。doodad／destructable按物编解析，单位／物品按war3mapUnits.doo与w3u／w3t解析，按摆放计数。

## 2. 命中数与优先级

| 代号 | 1.27客户端 | 12张图 | 处理 |
|---|---|---|---|
| G2自身可视EVTS | 父9、源槽9，子全是`NeutralBuildingExplosion.mdl`（Birth序列里的UBRxDHLB）。其中6个父的SPNxDNBL键在Death内；ChieftainHut与两个DraneiHut的键不在任何序列内，永不触发 | 父4、摆放18：dota 3父16摆放（Tavern 12、Merchant 2、AmmoDump 2），4913CAE9 1父2摆放（Mercenary） | 实现（§3） |
| G4 | 父15、源槽15，子全是`UDeath.mdl`（SPNxDUME，在Death内） | 父10、摆放42：dota 6父36摆放，4913CAE9 4父6摆放 | 保持现状（§4） |
| G2的ATCH／PREM | 0 | 0 | 只记数 |
| G1、G1b | 0（PREM子模型全是纯GEOS，且自身无ATCH／PREM／可视EVTS） | 0（地图PREM槽10个，全是纯GEOS） | 只记数 |
| G3 | 0 | 0 | 只记数 |
| G5 | 0（按Path扩展名分派；R79已定EmitterUsesTGA置位而Path为.MDL者照画） | 0 | 只记数 |

范围外的同类具名，本轮未处理：SPN子模型资源缺失，客户端父5、地图4913CAE9父3（摆放4）；SpawnData行缺或Model为空，客户端父2、源槽4。

## 3. G2实现：SPN子模型自身EVTS展开一层（V3政策，待原生证）

### 3.1 冷端（sceneimport）

- `importer.eventChild bool`改为`eventDepth uint8`：顶层0，`eventSpawn`进入时加1，defer恢复。ATCH／PREM子模型不改层数。
- `eventResources`：`eventDepth > eventSpawnExpandDepth`（=1）时，逐个可视事件具名“第N层SPN子模型自身事件不注册（V3政策只展开一层）”后返回；否则照常解析SPL／FPT／UBR／SPN。所以第1层SPN子能绑定自身的UBR和再一层SPN，第2层孙只登记、不带事件资源。
- 缓存键与逻辑来源：层数非0时追加`|event-depth-N`（N取min(层数,2)），同时进canonical缓存键与`logicalSource`声明；顶层键逐字不变。原因是同一路径作顶层（如地图直接摆放的特效）与作SPN子时事件资源不同、Key不同；若SourceKey相同，renderer的`validateModelSamplers`会以“同一模型逻辑来源对应不同内容”拒绝整个场景。旧`|event-child-v1`只加在cacheKey上、没进SourceKey，纯FX覆盖分支还会把它丢掉，属R84遗留的潜在冲突，本次一并去掉。
- 递归在第2层止于事件解析，键在第2层收敛，自引用SPN也只展开两层。

### 3.2 运行时（app）

- `prepareEvents`在附件循环之后，把本帧已画的SPN子实例逐个当事件源。游标键`{model, generation}`同附件；锚点取子实例自身的“播一次”锚点；窗口、含端、不补发、暂停不越键等规则与普通对象相同。新生子实例首见锚点含端，键0在出生帧触发。
- 带RIBB的SPN子实例与附件child一样不判越键。真实命中0：G2的子是不带RIBB的NeutralBuildingExplosion。
- 循环先取定长度：本循环新生的孙实例本帧不visit；孙的资产来自第2层，没有EventResources，下帧visit也直接返回。
- 数量上限沿R84不变：存活SPN 128、每帧新生32、splat 1000。子模型的事件贴图随其资产进同一冷闭包、报价与暖恢复（三处已沿EventSpawn绑定递归），不另改。

### 3.3 与V2注记的冲突

R84 E2依V2注记（“仅ATCH继承同一userdata，PREM/环境/SPN不自动注册”）定为SPN子实例不触发。本轮按任务要求展开一层，与该注记相反，标“V3政策，待原生证”。

旁证：探针实测dota的Tavern、Merchant、AmmoDump，父模型的可视EVTS只有SPNxDNBL一项；地面贴花UBRxDHLB（Scale 300，Birth 0.2 s、Pause 5 s、Decay 20 s）只在子模型Birth序列里。若原机不注册SPN子的事件，这些中立建筑死亡时不放任何地面贴花。

## 4. G4保持现状

`beginEffects`在越键之前按存活spawn定ribbon报价与PRE2预留，本帧新生的带RIBB子实例没有报价。要在出生帧就画，需要按每帧32个出生上限预留，或在越键后补第二轮报价，两者都要改热点文件里的预算机制（`effect_frame.go`、`ribbon_runtime.go`），本轮不做。可见影响：UDeath的RIBB从出生后一帧开始画（客户端15父，12张图42摆放）。

## 5. 改动文件

- `internal/sceneimport/import.go`（热点，1个字段）：`eventChild`改为`eventDepth`。
- `internal/sceneimport/classic_resources.go`（热点）：缓存键与逻辑来源加层数后缀，去掉`|event-child-v1`。
- `internal/sceneimport/event_resources.go`：`eventSpawnExpandDepth`、层数门、`eventSpawn`的层数进退。
- `internal/app/event_runtime.go`：`prepareEvents`加SPN子实例越键循环。
- 测试：新增`internal/sceneimport/event_resources_r79b_test.go`、`internal/app/event_spawn_r79b_test.go`；`internal/sceneimport/event_resources_r84_test.go`改一行过时注释。
- 未碰R86b（`render/geometry_pack.go`、水、pre2粒子打包、`process_runtime.go`）、R87b（`war3/cliff/state.go`）、R89b（光照／DNC）的范围。

## 6. 测试

- 新增`TestR79bSceneImportSpawnChildEventsOneLevel`：父SPN→PRE2子（自带UBR与SPN）→PRE2孙（自带UBR）。断言第1层子绑定UBR（Scale 190，贴图入目录）与SPN；第2层孙登记、无事件资源并具名；同路径顶层请求与第1层子的Key、SourceKey都不同；五个登记模型中没有“同一逻辑来源对应不同内容”。HEAD上失败于“第1层SPN子应展开自身UBR与SPN”。
- 新增`TestR79bEventSpawnChildOwnEvents`：R84父换上自带UBR（键0、300）的SPN子。出生帧t=600时Fired 4、SplatsCreated 3，子splat 1个；t=900时Fired 6、SplatsCreated 5，子splat 2个，中心(120,200)，半径取子自身绑定的60；t=1100子退休，Fired 7、SplatsCreated 6。HEAD上失败于出生帧（Fired 3，子splat 0）。
- 直接受影响的旧测试，均通过：
  - sceneimport：TestR84（合成、真实客户端）、TestR89（三项，含真实客户端）、TestR88RealClientAttachmentAndPREMPivotShift、TestR13PureEffects、TestR77SceneImportAttachmentClosureAndLogicalColors。真实客户端R84（SPL 106、FPT 78、UBR 13、SPN 23）与R89（绑定184、Water别名180）的计数与HEAD逐值相同。
  - app：TestR84（两项）、TestR88bEventSpawnRibbonChild、TestR89EventSplatWaterBranchAndFootprintGate、TestR77AttachmentNestedLifecycleAndRecovery（真实输入，含暖恢复与新Doc冷建）。
- `go build ./internal/... ./cmd/...`、`go vet`（app、sceneimport）、gofmt通过。按要求未跑全包与race。

## 7. 实图前后

- before：HEAD的4个产品文件以`-overlay`构建；after：当前worktree。均为0.17.52开发构建，在`bin/0.17.52/verification/r79b-submodel/`。
- accept.py没有seek步骤。临时驱动（worktree外）导入其launch／Client／相机截图，只补一次playback：打开dota，取Merchant（`ngme`，ord 6，(-7296,4416,1024)），正午，距离1300、俯角62°、yaw 0；先截站立，再seek到Death（序列4，[16000,17333]）起点并播放，按延时截图。
- 结果在`bin/0.17.52/acceptance/r79b-submodel-{before,after,compare}-r0/`。文件名中的秒数是请求延时，实测见下表：

| 截图 | seek后秒数（前／后） | Fired（前／后） | SplatsCreated（前／后） | 灰度差≥8的像素 |
|---|---|---|---|---|
| stand | 无 | 0／0 | 0／0 | 29（粒子噪点） |
| death-1.0s | 2.75／3.09 | 1／2 | 0／1 | 13637 |
| death-3.0s | 5.12／5.17 | 1／2 | 0／1 | 12512 |

两组都在seek后生成1个SPN子实例（尘烟粒子）。after多出子模型的UBRxDHLB：以原建筑为中心的暗色地面贴花，被近旁AmmoDump和下方前景物体遮挡；before没有。贴花0.2 s淡入、5 s保持、20 s淡出，两张death截图都在淡入之后、淡出前段，不透明度接近满值。默认视图不触发此项：预置死亡外观锁在End帧，中立建筑的Stand序列里没有SPN键。

## 8. 缺证请求

在原1.27中让一座以`buildings\other\Merchant\Merchant`为模型的中立建筑（如dota的`ngme`）死亡，看：

1. 死亡处是否出现UBRxDHLB地面贴花，寿命是否约为0.2 s淡入、5 s保持、20 s淡出。出现即说明`76C710`所建的SPN精灵给自身EVTS注册了callback（与V2注记相反）。
2. 若注册，第2层SPN子是否继续注册、有无层数上限。真实1.27资源没有第2层可视事件，此项只影响地图自带模型。

方法：A（原机截图）＋F（hook `76C710`，看所建精灵是否走R84缺证2所问的callback注册）。

## 9. 未完成与已知缺口

- G4迟一帧保持现状（§4）。
- 以下仍不画或不展开，真实资源命中均为0：带RIBB的SPN子实例自身EVTS不判越键；第2层及更深的SPN子模型不注册自身EVTS；SPN子模型的ATCH／PREM；PREM子模型的PRE2／RIBB／ATCH／PREM；纯RIBB SPN子模型；PREM贴图路径。
- 汇总页`NATIVE-EVIDENCE-REQUEST-R78-R90.md`第108行（子模型展开）与R84 E2的说法需要按本文更新，由根合并时处理；本轮未改历史计划。
- 统计用临时测试、探针与seek驱动在worktree外（`tmp/wt/r79-prem-temp/r79b/`），不入产品提交。
