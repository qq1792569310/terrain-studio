# D-02：V3编辑与保存依赖表

## R3 / 0.4.0运行态与作者保存边界（有限检查点）

当前0.4.0来源cfb6116已完成限定链的分源验证及代表窗口/保存重开，[0.4验收](ACCEPTANCE-0.4.0.md)显著保留GUI动作内定位未验项；0.3封存原件保持。模型动作、播放/暂停/倍率/seek只修改C运行态，采用独立SimulationRevision与冻结SampleSerial；不得调用作者Apply、增Undo项、改Dirty/SavedRevision或写DOO/W3E/WPM。RuntimeAngle仍由A权威持有，播放不重做冷角解释。

0.4已开放的合格经典动态资产，其暖Add/移旋缩/删除/UndoRedo仍按原局部作者delta、ObjectEvents与R2 footprint/bshd规则走完整编辑保存链；每帧动作不重复登记贡献，也不改变作者Life或对象Z。无完整支持的实际消费者仍拒绝，不能只删动画/FX放行。

同Doc渲染恢复保clock/稀疏锚点、模型token与R2暖计数/checkpoint/有序tail，不重Bind寻路规则。新Doc重开才冷建模型时钟；播放相位不是存盘内容，运行中跨PID PNG不强求一致，定帧核对必须显式pause/seek。cfb6116的代表实机已证暖变换/UndoRedo保持动作相位、删除Undo按新运行体回默认Stand、同Doc恢复保clock/pose；唯一GUI SaveAs仅新增DOO一行，保存后播放保持作者/Dirty/历史，原W3E/WPM/SHD及原17258行均保全。新PID首次观察已运行约24秒，不把默认nonloop End误写成恰好0ms。来源与API/GUI区分均见新验收报告，不扩大为所有消费者或原生像素一致。

项目主线是地形预览＋编辑；WPM只维护编辑后阻挡/可通行派生与保存一致性。本批不扩单位路径规划、导航或游戏脚本。地形全进程共享RNG的原一致性并非本批sampler依赖，作为后续编辑随机一致性范围调整保留，不声称本R3已覆盖。


## R2 / 0.3.0作者与保存闭包（2026-10-23，已验封存）

普通texture连续笔刷、四层阻挡/可通行派生与footprint全事务、固定bshd已在44a0718完成限定验证/Western编辑/真实SaveAs/独立WPM及归档审计/新PID重开，维护165fa852与bin清单已封存，见[0.3报告](ACCEPTANCE-0.3.0.md)。下表保原规则；这不是单位导航或游戏模拟。其后R3进展按上方0.4检查点阅读，下表继续保R2规则与历史来源。

| 单元 | 完整作者/派生规则 | 保存边界与必须关闭的门 |
|---|---|---|
| 普通texture | GroundID只选择冷Open原palette首次匹配index0..15；完整原表包括17项保留，不截位、不热增排；variation=-1原18项TerrainCellRarity权重、0..31固定。完整7B点/halo、即时stamp、一手势历史与UndoRedo共同发布 | W3E实际点变化；真实Terrain.slk buildable/walkable/flyable等对pathing的影响一并规划，不能只换画面；荒芜仍独立模块，不拿未知raw位混普通texture |
| 四层pathing与footprint | 原四entry为selector1/2/4/8、maskff/ff00/ff0000/ff000000、shift0/8/16/24；原Save3只投影前两byte并有0x40抑制规则，不能无条件OR。贡献必须按对象/层身份拆挂，保重叠、变换、原饱和行为及UndoRedo，不反OR清位 | 原WPM单独保基底；冷层由全图W3E与全部DOO真实资源重建；Units只层4/临时8、不入Save3，不新读/编辑Units或冒完整全世界runtime；不从合成WPM造layer1/残差。未相关dirty保原成员；R2真实非Noop高度经原尾链同样更新layer1/PathingTouched；首次实际依赖变化后整grid生成，可能替换原手工WPM，必须独立全grid期望 |
| bshd | 原固定bitmap同对象前后数据原子更新；只Position/Definition移旧加新，Rotation/Scale不触计数；真实生命/资格/资源未知不得放行；全部DOO合格贡献独立于主mesh是否Ready，ShadowOnly同ID事务明确不画mesh | bshd是运行贡献，不写SavedSHD。原3bit热饱和与冷重开可能不同，分别按原端点核，不为图一致改原生 |
| dshd | 同SHA完整普通Add/Delete/变换/UndoRedo链没有自动GenerateShadows；保持caster位和SavedSHD、局部receiver，R2不再仅因bool=true拒所有对象写 | 原SHD不变直接合同；不把手动bake按钮未实现冒自动编辑硬依赖。pathing/bshd/FX/材质等其它consumer门仍生效 |

冷WPM资源闭包覆盖全图原有水/崖/坡道及对应helper、terrain表/阈值、特殊terrain footprint、全部DOO alive/death pathTex及类型/flags；不得只遍历R1可编辑安全格或19条profile。原始getter、Water选行/height单位、W3I三分支Bounds及特殊known-none输入已闭并由C写入资源适配，见[接口](INTERFACES.md)；实际资源缺项/坏读仍在任何依赖写入口前失败，不猜常量、不静默跳过。原图及客户端始终只读，完整cold kernel及保存门已有R2限定验收，按0.3报告分源解释，不冒原生重算oracle。

资源/贡献rules由C受信冷准备，A复制/校验并一次绑定，外部HTTP无rules上传。作者全部拟变更＋实际halo＋pathing增量先预检，再一次发布作者/空间桶/历史；renderer失败不回滚作者或套旧画面。A/C只把已支持真实consumer写成能力，不凭Ready/合并ConsumerReason清除模型实际Unsupported。保存、UndoRedo、真实GUI、观察共用同一命令队列。

恢复不重绑同Document四层规则/暖计数/PathingTouched/DerivedDirty；renderer checkpoint与未Apply尾部另保bshd操作史。Placement.RuntimeAngle由A保冷兼容与热姿态，SetAngle表达显式热旋转；作者DOO Angle保持原值，runtime-only历史不误写DOO。自动variation文档私有seed1仅V3隔离设计，原全进程随机生命周期仍列后续编辑随机一致性模块；本次R3无RNG主网格采样不覆盖该目标。保存前完整API selector3冻结及独立WPM编码审计只验证保存一致性，不冒原生重算算法oracle。

后续完整palette事务、荒芜、水/崖/坡道工具、动态模型与完整影子保留总路线。R2 pathing对全图输入的需求不扩大单位/物品编辑或游戏脚本范围；它只是保证本批派生成员生成时不丢原有贡献。


2026-10-23维护。长期目标为WE编辑，冲突优先KKWE可编辑渲染。本表描述作者字段→局部派生→呈现→历史→保存，不把旧V2行为当原生标准。0.1历史SaveAs/新PID重开未验收；0.2 / R1最终产品33e03439已经完成限定模块相关验证、真实GUI SaveAs/独立审计及重开，见[验收报告](ACCEPTANCE-0.2.0.md)。后续工具/完整派生仍在路线，不将本批安全域扩大为全图任意编辑。

## 0.1/R1作者操作与阶段历史表（当前R2增量以上方为准）

| ID | 操作及作者状态 | 需要联动的派生/显示 | 保存与历史边界 | 阶段 |
|---|---|---|---|---|
| E-01 连续输入 | 有序Begin/Move/End及坐标、修饰键、工具/参数；每事件即时有限变化 | 光标/笔刷预览与实际stamp一致，不能等抬起才显示；导航可合并，作者事件不得静默丢失 | 本批实现“一手势一外层历史，事件立即发布，取消只结束、保已提交且可Undo”；这是V3策略，不冒KKWE外层树已证 | R1相关合同/API及代表多事件GUI已验，早期单stamp取消失败保留 |
| E-02 Raise/Lower/Plateau/Smooth | W3E原始7B点，保未修改位；Plateau取落笔高度，Smooth读取所需邻域/配置 | shared corner、法线、AABB及相邻chunk；dirty原因保类型 | Undo保存准确before/after；跨块和地图边界按工具规则，不以通用越界拒绝替代笔刷clamp | R1四工具相关合同/API、代表真实编辑及最终单点保存已验；Noise留后续 |
| E-03 地表纹理 | 纹理索引、变体及相关标志；可编辑palette/变体准入待A/B冻结 | UV/图层/alpha/纹理采样，必要地面及路径派生 | 实际变更写W3E；若修改palette同样纳作者状态与历史，不默默截17项原表 | 后续完整模块；WPM依赖未闭合 |
| E-04 荒芜 | W3E对应标志及有效区域规则 | 原生荒芜材质选择/地表重建，不能仅改字段不显示 | W3E精确恢复；关联路径/阴影是否写盘按实际派生变化与启用状态冻结，不一概授权 | 后续完整模块；位/选图链未闭合 |
| E-05 已载DOO对象 | 添加/删除/位移/旋转/缩放；slot+generation与DOO编号分开 | 旧/新空间桶、包围盒/拾取、可画实例及必要地面/路径派生；幸存运行体不得乱换代 | 保存DOO完整版本/字段、Special尾部与未编辑行；UndoRedo恢复作者身份，不拿运行slot替代DOO编号 | R1仅权威profile证pathing=none且无未支持消费者的对象可增删/移/旋/缩；unknown不可写 |
| E-06 悬崖/坡道/水位 | W3E层级、组/变体、水面及相关位；水位内部涉及多个动作 | 专用几何、水/岸浪、法线/路径和跨块派生 | 整事件子动作与历史闭包；不能只改其中一字段宣称工具完成 | 后续完整模块 |
| E-07 区域 | 区域矩形/名称等权威作者对象，不是普通高度点 | 选框、叠加和区域编辑视图 | 区域成员及其自身历史；具体codec/写集须按writer冻结 | 后续完整模块 |
| E-08 完整模型/环境状态 | 资源、序列、时间、灯雾/天气等按各自权威域管理 | 动态模型、附件/FX、原生环境与编辑预览一致 | 运行时clock不自动写DOO；编辑设置和地图成员明确区分 | 后续完整模块 |

工具依据：[work43 n3表B/C与取消段](../../../war3dll/work43_v3_kkwe_readiness/notes/n3-kkwe-input-tools-undo.md)、[n4跨块规则](../../../war3dll/work43_v3_kkwe_readiness/notes/n4-kkwe-save-fields.md)。配置值由C按实际目标客户端/地图读取并绑定来源；代码缺键fallback不等于实际安装配置。Smooth权重等不能据摘要一句“缺省全0”覆盖表C中的元素差异。

## 跨层接口与事务边界

下列为R1实际合同与后续约束；公开类型以[接口](INTERFACES.md)为准，运行覆盖按来源见验收报告：

- A继续独占作者状态及历史，输出完整`TerrainPointChange{Before,After [7]byte}`、对象Updated before/after和typed派生dirty；R1合法点变化仍只ground word低14位。C只适配，B独立核实际before/after和完整影响闭包，不能把A空dirty当免重算。原生mask不直接充当稳定外部协议，尤其bit8仍有研究冲突。
- 输入带DocID、StrokeID、单调Sequence及ExpectedRevision；事件的命令幂等/顺序、Noop、分支清redo与历史预算必须完整闭合。真实已提交事件取消后不伪称从未发生；工具切换、失焦及队列溢出要有确定的终止/拒绝结果。
- TerrainPolicy已落本批源码：高度须在A完成全部实际点、松弛/法线/派生halo计划后、任何作者/历史/桶改变前核完整TerrainIntent，Apply/UndoRedo同样适用。C同图冷manifest一次同步发布，nil/未ready/未知域失败关闭，无I/O/重入或客户端bool。若真正影响已有水/悬崖/坡道/岸线或需要未接入bshd/动态投影重算等未支持域，R1整命令拒绝；切片仅调用期只读借用，不能只查初始stencil。潜在Shoreline位不等于现有水域，须核实际冷拓扑/halo。实际201988/230400单格统计不是任意笔刷范围通行证明，不冒0.1已具备。
- A先发布作者，B Apply失败保作者及可恢复状态，旧画面不标新revision。后续revision已呈现但中间未独立显示时记superseded，不制造中间成功票据。
- 本批最小化/resize暂停或等待呈现，保作者/作业状态；恢复消费owner真实drawable及视口代。R1 min编辑恢复与最终最大化/还原、浏览稳定已有代表窗口证据，旧r4相机循环失败仍保留；不把有限窗口验收冒全环境保证。
- 所有对象Apply/Add/Remove/Update及Undo/Redo须在A预提交阶段调用C不可变PlacementPolicy，前后存在项均证pathing明确none及B实际消费者可支持（不含未接入的bshd/动态投影）；nil/unknown失败关闭，不由客户端布尔值授权。原子拒绝在作者/桶/历史游标改变前完成；策略禁止I/O或回调Document，replay不重复副作用。
- 资源准备是后台独立作业，按DocID/load generation/实际源身份接纳；不是可重试作者事务的一部分，不能准备完成后偷偷重发旧命令。本批不扩全目录冷载或半接动画/FX。

## 保存规则与原始证据裁决

| ID | 已知规则/证据 | V3采用的保护边界 |
|---|---|---|
| S-01 W3E | [work43 n1](../../../war3dll/work43_v3_kkwe_readiness/notes/n1-kkwe-save-lifecycle.md)已给运行态28B→磁盘7B映射；法线/point id等不能直接写盘 | 继续以原7B作者正文为基础，准确修改字段；保头尾及无关位，新增工具不可拿运行结构覆盖成员 |
| S-02 DOO版本 | n4按文件名固定7/9、8/11不成立；[writer:38–45](../../../war3dll/work43_v3_kkwe_readiness/ida/n4-01-doo-writer.txt)由a3选版本，[doodad serializer:48–88](../../../war3dll/work43_v3_kkwe_readiness/ida/n4-02-doo-vtbl.txt)已有v8 item表分支 | 保当前7/9、8/11 codec和原版本/作者字段，不把所有记录缩成42B，不将byte37直接改名skin，不丢掉落/Special等原字段 |
| S-03 WPM/SHD | [n4 §A.3/4](../../../war3dll/work43_v3_kkwe_readiness/notes/n4-kkwe-save-fields.md)给路径位重排及SHD writer；bit8消费者仍待裁决 | 哪个工具改变哪份派生正文由实际完整实现冻结；未改成员保原字节，不凭“地形编辑”扩大全部写集 |
| S-04 物编/区域等 | n4给对象表writer结构；并不等于本批授权编辑所有表 | 只实现选中模块，未编辑成员保持；单位/物品等不自动加入 |
| S-05 保存流程 | KKWE写临时成员、重建MPQ再替换；12个writer整份重写，不存在通用“每工具增量MPQ写”结论 | V3可保原包＋只替换已变授权成员，不能为复制旧机制丢未知用户成员。临时重建与回读验证后台执行，不持State锁做整包I/O |

SaveAs仅新bin路径，拒绝原地图及受保护归档；失败不标saved，不破坏既有输出。保存前从原包和真实步骤独立形成期望，之后核授权成员、未知成员及512B前缀，再用同候选新PID首开验证作者字段和真实画面。0.1这条真实闭环仍未完成，不以CPU Save合同代替。

## 研究边界与验收方式

内部每事件group分配是静态事实；最终外层Undo树仍见[n5:160–166](../../../war3dll/work43_v3_kkwe_readiness/notes/n5-kkwe-input-lasthop.md)的语义错位，不宣称N+2次Ctrl+Z。bit8“无读者”被[同work原始转储:18–25、354–360](../../../war3dll/work43_v3_kkwe_readiness/ida/n1-20-tick-mask.txt)反证，不能作为省略派生的依据。

先实现并冻结本批全部作者/派生/显示/宿主合同，再由根集中相关CPU/race、必要GPU、连续真实输入、新帧及保存重开。只测改动和直接影响；不跑旧整仓、普通FPS、多图或无关大矩阵。性能端点区分作者、Apply和真实呈现，PNG另列，不能把局部dirty或HTTP返回当已显示。

## R1必须遵循的已闭规则

- **Smooth公式**：同stamp先完整读取旧输入到scratch再写回，见[原始工具转储489–591及599–667行](../../../war3dll/work43_v3_kkwe_readiness/ida/n3-03-tools.txt)，不是stamp内部Gauss-Seidel；事件之间才累积。这是本批实现规则，不列为后续缺口。

## 后续模块的实质缺口（不是用户取消）

- **WPM贡献合并**：原始[n4-15:111–137](../../../war3dll/work43_v3_kkwe_readiness/ida/n4-15-w3d-row-wpm-w3i.txt)是四个三元entry按selector门控折叠，不能写成已证“三组来源”。R1时实际selector/mask/shift及Save3启用项未闭，本轮已由原始常量/写者补齐；5E7BC0是分配清零，54A650是区域对象通知，不能继续说通用WPM重算。全图cold kernel及实际资源已在R2闭合并通过限定验收；codec/显式patch本身与完整贡献维护仍须区别。R1当时不开放texture或footprint，属于历史限制，不是当前未完事项。
- **荒芜**：旧摘要runtime位归类与writer有冲突；本轮5ED9E0已证bit2写者及writer disk0x20映射，bit6属其它伪id，5ED4C0的真实terrain palette最低项选图亦已补，不能再称这些入口全无原码。完整工具资格/选图及其余消费者仍须单独模块闭合。本批不把某个raw bit当已知荒芜语义，后续连作者、选图、派生、Undo和保存整体实现。
