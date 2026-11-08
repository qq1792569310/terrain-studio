# V3 施工计划与当前路线

## 当前状态

本表是唯一当前状态入口；README、接口、协议、D-01／D-02及当前阶段计划只引用本表，不自行维护另一份进度。历史报告与下文历史构建来源仍按形成时范围使用；新维护提交不替换实际验证或产品构建来源。

| 字段 | 唯一当前记录（2026-11-08） |
|---|---|
| 轮次 | 用户新授权：外部模型及依赖导入、自动创建非单位物编并接通放置/历史/保存；大范围性能目标不自动恢复。 |
| 版本 | 0.17.67仅版本与记录收口；实际功能、正常EXE和profile来源dc6868f／0.17.66，最终发布构建原件见tmp/model-import-20261108/build-v67/build-result.json。FW7bcb102／libs14ec固定。 |
| 阶段 | 本批非单位模型导入闭环及profile已完成；不自动恢复原性能目标。 |
| 基线提交 | 1997ecf8cc2b99113cd5b4ab55c013652f1ebd62；前轮功能/性能证据仍归0.17.62实际来源。 |
| 允许的未提交改动 | 用户docs/ANALYSIS-D041-BLACK-OVERLAY-20261104.md与nul保留。 |
| 本批白名单 | 下方模型导入合同中的editdoc资源事务/保存、sceneimport依赖与物编、app/observe接线；不增加单位物编或游戏运行时。 |
| 下一步 | 完成本次正式发布交付后暂停任务；没有排定下一轮施工。 |
| 禁做项 | 不永久省略可见对象/效果，不放松Doc/Revision/lease及GPU退休；屏外降频差异按下一具体合同说明。无新内存额度、全图预热或防御框架；原图/config/FW/libs/用户文件/旧暂停WT保持，不push/tag。 |
| 待证假设 | 本批未跑完整格式／地图矩阵、全部14份外部模型及KKWE原机打开；MDL、可视子模型和坏依赖主要依定向CPU，不将两包实图外推为任意模型可用。 |
| 最近验证 | 13个相关CPU父按实际修复范围通过；西方世界两外部包＋已有模型生成3个doodad／1个destructible，四普通DOO、HTTP/MCP、历史／恢复／SaveAs／新PID冷开通过；3110原成员无遗漏、预期写集外逐字保全，正常567Present/10.0336秒=56.510FPS。本批3个开发WT和1个版本WT收口清理，累计104；旧暂停／拒删目标与用户文件保留。 |

## 模型导入与非单位物编创建（2026-11-08）

用户明确要求补齐此能力，并指定F:/未整理/_war3/model/次元为测试源，放置对象不能是单位物编。根只读盘点14份MDX均为800版；栗子球引用同目录两张BLP，FranPF引用war3mapImported子目录两张BLP，ChimaeraLightningMissile引用客户端贴图。接手时V3有obj经典1/2保全编解码、对象目录、profile.prepare和局部普通DOO编辑，但缺资源作者层和物编创建，本批补齐。V2只参考model_import.go的父链合并/经典字段和imp格式；不搬入其mapdoc/service/loader或私有资源manifest。

- 公共命令为model.import，正文ModelImport：SourcePath（外部MDX/MDL）或ModelPath（当前地图/客户端已有模型）二选一；DependencyRoot仅外部SourcePath可用，默认外部模型所在目录；Kind默认doodad，仅接受doodad/destructible；BaseTypeID可选的四字节模板，Name可选。返回生成TypeID、Kind、模型成员路径和本次写入成员名。资源准备完成后通过现edit.Add放置普通DOO，不写war3mapUnits.doo，不自动转单位。
- 外部依赖按模型实际贴图/可视子模型引用读取，不整目录打包。先按包内相对路径及模型同目录查找，支持war3mapImported子目录；外部包明确没有的引用才用当前地图/客户端资源。新导入文件放入独立ASCII命名空间，重写模型中的外部依赖路径，避免污染原图同名资产；原客户端引用和replaceable槽保持。坏文件不降格缺失、缺外部依赖报具体引用。MDX只改已解析路径槽，MDL按语法字符串路径改写；原文件只读。
- 新类型基于当前有效doodad/destructible模板，自动分配不冲突四字节ID，保原物编未修改条目与尾。设置名称、模型、单变体、正常比例与零地形倾斜；默认装饰物不带单位行为。显式模板可继承其有效静态属性，不能错用unit/item模板。沿V3现解析验证实际可编辑profile，不先提交无效模型。
- 导入文件、war3map.imp和w3d/w3b纳入一个作者事务及一条历史，已有DOO放置仍用独立现有事务；按正常LIFO先Undo放置再Undo导入，Redo不再读取外部磁盘。资源正文冻结只读，current/saved状态进Dirty，SaveAs沿原包复制仅写净变化成员；原成员及原图保护不变。恢复/保存冷开读取当前有效资源，不能继续只读原包导致新模型丢失。
- A（新Astra/max，tmp/wt/model-import-author，0.17.64）：只改internal/editdoc资源成员COW作者根、history/Dirty/Save及必要新资源读面/直接测试；版本两文件。新增ResourceMember{Name,Data}、Document.ResourceView()的冻结只读视图（沿现ReadOriginalMember/ReadOriginalTextureView/OriginalMemberSize/HasOriginalMember签名适配，原Doc的Original语义保持）、视图WithMembers候选，以及ImportResources(meta,members)返回正常ChangeSet。ChangeSet新增ResourcesChanged及资源成员名（不把大正文放进HTTP）；Undo/Redo同历史发布，保存仅当前净资源差。类型生成归B，不另造MPQ库或第二Document。
- B（新Sol/max，tmp/wt/model-import-assets，0.17.65）：只改internal/sceneimport导入依赖/物编/目录刷新及必要纯格式路径工具、internal/war3/imp；版本两文件。提供ModelImportRequest、ModelImportResult与PrepareModelImport(ctx,doc,previous,request)返回候选Prepared/成员/结果；提供历史资源变化后的RefreshImportedProfiles。用A冻结读面接回冷建、profile.prepare及恢复；未激活类型从目录/资格去除，已编译资源可按现Doc生命周期保留供Redo/暖恢复，不能以此让已撤销类型继续可放。保同Doc来源检查，不复制整场景链。
- C（新Astra/max，tmp/wt/model-import-api，0.17.66）：只改internal/app、internal/observe及必要直接测试、版本两文件。把model.import接入既有队列/命令ID/CAS/Job；候选完整资源资格在作者提交前得到，owner沿PrepareObjectResources、现FX/播放/规则/Manifest追加后接同revision真实新帧。资源Undo/Redo同步刷新类型目录与资格，worker等待资源owner接纳再执行后继命令；同Doc恢复保源与旧flight。复用profile.prepare的事务式资源接纳，不扩GUI/新服务/运行时事件。
- 三代理只实施和静态编译，根负责调研/合同/测试/合并；接口细节需协调再改，不并发写其他owner目录。精简CPU：A当前/原成员隔离、历史与保存净写集；B实际引用/路径冲突/模板与非单位类型；C协议与导入后放置/撤销类型资格。主要验证在西方世界同Doc连续导入两实际包并以DOO放置、历史/暖恢复、一次SaveAs独立成员审计和新PID冷开，另覆盖已有地图/客户端模型生成类型。原样本不进入仓库，不重复旧渲染大矩阵。
- tmp额度4GiB，构建与真实性能串行；沿现Go1.26/遥测off环境、正式构建和HTTP/MCP验收工具。每主线更新递增版本，中文提交，合并后清新worktree。下一步性能仅观察导入耗时/正常FPS/内存并更新相应profile，不借此恢复其它优化任务。

根只读source-inputs确认西方世界原包w3d/w3b缺席，实际定义来自地图SLK；目标表真正缺席时创建经典v2空表，imp缺席则建v1，只有模板/依赖缺失或正文坏读/未知尾才拒绝。B额外获准mdx/visual_paths.go、mdl_lexer.go源字节位置及mdx.go/legacy_effects.go纯路径边界复用，编译/渲染语义保持。C资源登记GPU失败时保本次冻结候选，恢复沿现owner在旧renderer追加成功后重新导出真实CP，保CatalogHash与原Doc/generation/recoveryCapture门，不扩一般兜底。

A源0681f25完成资源作者/历史/保存与最小连续resize成员保留。根首轮三个CPU父中读面隔离和历史/memo通过；保存父唯一失败是fakeSaveDocument已有w3c/w3r/Units.doo缺席却被新夹具期望遗漏，产品写集正确。A仅修独立Missing预期，根只复跑该父通过（0.309秒），patch见scratch-model-import-author-compile-r2/resource-save-missing.patch，与原实现一起进入0.17.64。原首轮失败jsonl保留；无产品变更来迎合夹具、未重跑已过父。资源作者及历史沿StampOnly TerrainPlan推进GroundStamp/Order，不破坏后续维护。实图/剩余两层仍待验收。

B源e03a895完成26个白名单文件；根sceneimport两个新父及原profile.prepare/共享纹理两个直接父全部通过（1.047秒），MDX路径改写父和imp保序父通过。C b63a1d3联合编译后，协议父、命令形状及旧profile资源接纳父通过；新Worker历史父捕获真实恢复问题：普通新w3d被纳入特殊地形固定U字段来源，导致原固定资源门拒绝。根定位special_fields整表来源Key与special_universe原U比较，B仅在含导入缓存的同Doc特殊准备范围用真实原始Doc读面并隔离两条来源事实，普通Sources退出后恢复当前有效w3d；保全部U/Height/raw门。补丁assets-special-source-static/special-original-source.patch随65集成，C测试未改，失败父独立复跑通过（0.795秒）。原失败记录保留，不把此问题归为夹具或删除断言；真实GPU、原图SaveAs与冷开仍待。

C源b63a1d3保持既有队列/回执/预算槽，候选读取编译完成后才预扣提交槽，避免导入期间关闭原图后台帧准备。根受影响父共计A3、sceneimport4、mdx1、imp1、app3、observe1，按上述初错/修复范围通过，不称同一EXE整仓测试。根实图工具复用原common启动/HTTP/MCP/截图和已验audit.exe，只追加本功能流程；同Doc两外部实际包，再用已导入ModelPath生成普通装饰物与可破坏物各一个，共四个普通DOO实例，单位数据写集必须保持不变。撤销第二包后将本轮私有模型副本改名，证明Redo/重放不读外部；F盘原件不改。完成暖恢复、SaveAs、保存后Undo/Redo Dirty、新PID冷开和原机位正常FPS短窗；未扩大旧功能矩阵。

### 实图闭环与收口

实际来源dc6868fe0057f39e8b2bf2121b5c34362851a9cf／0.17.66，正式CLI／PE版本及构建来源保持检查通过，[构建原件](../tmp/model-import-20261108/build-v66/build-result.json)。西方世界一次完整流程首轮通过：HTTP导入原F盘栗子球包，MCP导入本轮私有FranPF包副本；各有两张外部BLP。按返回TypeID放置后，Undo摆放／导入使对应目录与profile消失；将私有源模型改名后Redo及相同ID重放成功，重放不加Revision。已有未保存的ModelPath又生成doodad与destructible各一，不重复导入资源；四条实例均为普通DOO。暖恢复、新帧、SaveAs、保存后Undo Dirty／Redo clean、同EXE新PID冷开全部通过。原地图、F盘原件和客户端始终只读。

独立预期写集在Save前冻结。原包3110成员→3119，新增6份模型／贴图、imp、w3d、w3b；原成员仅war3map.doo变化。原17234条DOO逐条不变，新增4条，版本与特殊尾保全，512B前缀保全，无成员遗漏；单位／物品物编、war3mapUnits.doo及脚本未改。[全过程](../tmp/model-import-20261108/xfsj-r0/result.json)、[独立审计](../tmp/model-import-20261108/xfsj-r0/save-audit.json)、[保存副本](../bin/0.17.66/acceptance/model-import/xfsj-r0/imported-doodads.w3x)。原取景被树木遮挡，另在保存副本的新会话用一次普通Update把新增对象移到旁边道路，不保存；根逐图确认栗子球和FranPF贴图及外形，另有完整FranPF近景。该补充不重跑导入／保存矩阵，不修改已封副本；原件visual-r0/r1及profile-r0。

本轮普通导入至新帧HTTP／轮询墙钟0.2371／0.2144秒（后者MCP），已有模型生成类型0.2635／0.2343秒；四次Add为0.1082–0.1308秒，SaveAs1.7030秒，暖恢复1.9567秒。原机位正常10.0336秒／567Present／567pose＝56.510FPS，开图8.8560秒；无并行编译或产品测试，不据单窗宣称性能改善。额外28阶段profile只采一个FranPF导入与Add：PrepareModelImport113.363ms，含等待的效果准备仍占主要墙钟；CPU热点仍为节点／效果与提交。结果与内存边界见[XFSJ报告](XFSJ-RENDER-EDIT-COST.md)。profile初次命令因PowerShell拆开未引号参数而未开始编译，改显式参数数组后构建及运行通过，原失败日志保留。

版本收口复用C代理，只改types.go／version.rc为0.17.67（c81667d），根同步当前文档和R90历史范围更正。功能验证仍归实际0.17.66来源，不重跑测试来换来源标签。最终正式发布构建记录为[tmp/model-import-20261108/build-v67/build-result.json](../tmp/model-import-20261108/build-v67/build-result.json)，产品与版本一致性由该记录表示。本阶段未跑race、全包、大地图矩阵或KKWE原机读回；不把限定闭环称为整个性能目标完成。

## 0.17.60客户端自动发现与资源补缺（2026-11-08）

用户明确授权两项新修复并询问动画计时，上一大范围goal仍暂停。本机HKCU的32/64视图及HKLM32 InstallPath实际指向D:/dzclient/Game/Warcraft III Frozen Throne；目录包含war3.mpq、War3x.mpq、War3xLocal.mpq、War3Patch.mpq与patch.mpq。V2 service/map_client*.go提供注册表、有限地图祖目录及ProgramFiles候选；V2/V3 gamedata当前都只装四个标准归档，已有补丁优先与地图优先，无需重建资源链。

- 新Sol/max子代理client_autodiscovery在tmp/wt/client-autodiscovery实施；白名单internal/gamedata发现/选源及直接测试，app/controller.go的runOpen目录解析与必要简短会话目录读取，nativehost/ui_windows.go开图客户端衔接，types.go/version.rc升0.17.60。根集中测试/合并，原注册表与原客户端只读，不读config，不写系统设置。
- 显式GameDir和当前会话已选目录优先；空目录时按HKCU/HKLM、32/64视图的InstallPath/InstallPathX，再Program/ProgramX（取exe目录），地图向上最多八级、常规ProgramFiles候选查找war3.mpq。REG_EXPAND_SZ沿系统展开，候选去重；只检查候选，不扫盘或递归。GUI先自动选择，找不到才沿原手选；CLI/HTTP空GameDir走同一解析。无必要预打开所有归档或重复完整校验。
- 标准优先级保持war3patch→war3xlocal→war3x→war3；目录其余直接*.mpq按不区分大小写文件名稳定排序追加，仅在前面确实缺失时补充。地图资源仍最高，坏读/坏覆盖仍报告，不伪装缺失。实际全部归档继续进入原保护路径/关闭所有权；不引入V2服务链、全图预热或文件内容缓存。
- 精简CPU覆盖候选顺序/环境展开/Program与地图祖目录、显式目录不覆盖、标准覆盖与额外补缺/坏读、实际CLI路径入口。根以本机注册表和刷刷刷HTTP空GameDir真实开图验证，不篡改注册表造命中。
- 动画已核playback_clock.advanceModel使用now.Sub(lastNow)的单调时间×speed，FrameMS是毫秒时间轴，不是渲染帧数；暂停/挂起及屏外低频政策另行保持，不为回答问题改动画。
- 本轮computer-use技能初始化仍报failed to write kernel assets/os error3，未发出任何鼠标动作，不改用Win32注入绕过。随后用户主动手动操作，根复用原profile EXE和HTTP读面，不建HID重放。tmp额度2GiB，不重跑三处已闭合视觉修复。

### 0.17.61导航视图接纳

0.17.60实施源44f2acb完成12个白名单文件；根源审通过，四个gamedata定向父首次通过（0.532秒），覆盖候选优先级/有限祖目录、注册表展开、四标准与额外MPQ补缺及坏归档错误、读取所有权。原件scratch-client-autodiscovery-cpu-r0；Go1.26.0实测遥测off及原隔离目录。子代理仅静态编译三包，未启动产品；本机空GameDir真实开图待最终组合构建。

用户手动完成右键平移、左键旋转及滚轮，并报告三项都卡。manual-navigation-before-v59记录30.38秒CPU采样和144次200ms状态读面；功能来源仍594e468/0.17.58，与0.17.59相同。连续旋转中5.153秒处CameraRevision457、最近Present仍347，200ms窗新增55次pose却零Present；ScopePending持续为真。源码SetView每次使ScheduleScopeKey变化，而Capture必须等完全相同的维护scope，连续输入会一直抢跑维护，构成呈现饥饿。不能删地形/作者来源门来掩盖。

- 复用Astra/max的model_frame_overlap，在tmp/wt/camera-present-latch实施；产品白名单app/lifecycle.go及直接导航测试，必要的简短renderer只读状态方法须先协调；types.go/version.rc为0.17.61。根先合并0.17.60，再串行集成。
- 使用已有desired camera与cameraPending保留、合并最新意图；同尺寸连续导航时，让当前renderer View先实际呈现，再接纳下一最新View。未呈现期间不重复SetView导致旧scope作废，也不丢弃累积拖动/滚轮。窗口尺寸变化必须立即接纳，首开/恢复/错误、作者与播放仍沿原真实身份和来源规则，不伪造完成或重标旧pose。不给输入加固定sleep、队列或节流频率，不动FW或宽松化TerrainScopeReady。
- 根定向覆盖连续新意图不会饿死旧View、呈现后取最新、resize即刻、原导航/目标回执；主要验收为用户同图手动操作及实际Present。源审后再定是否需要第二个针对首次可见贴图的修复，不先全面迁移。
- 同轮缩放Capture最大502.903ms，CPU中sceneTexture→BLP JPEG解码1.02秒；这是另一条首次可见资源的同步成本，不能把整体停顿全归为scope。原始记录保留，后续只追证实际影响，不重跑无关完整矩阵。

### 0.17.62首用模型贴图批解码

0.17.61实施源2647dc3，根源审要求删除对可信LastPresented的设备/时间戳重复完整性检查，只消费当前身份。三个定向CPU父首次实际运行全部通过（0.478秒）；r0误用了不存在的tests子目录，未启动测试，r1仅更正可执行文件路径。原件scratch-camera-present-latch-cpu-r0/r1，未扩大回归。两版本文件按已定合并顺序取0.17.61，导航产品不改写；真实呈现仍待本次组合复测。

0.17.61正式构建a1f805e通过CLI/PE与来源保持。client-navigation-v61在启动参数和HTTP开图都省略GameDir，实际日志选中本机注册表的D:/dzclient/Game/Warcraft III Frozen Throne、归档数5；刷刷刷开图成功。120次连续旋转目标功能检查中实际Present增加61，最后CameraRevision121与Present121一致，Render.LastError空、ScopePending=false。此窗未声明独占性能，不替代下一真实鼠标手感验收；GUI文件对话框未另外操作。

同一次用户手动采样的Capture栈表明，普通网格appendNativeModels首次sceneTexture逐张串行执行JPEG解码；已有kept draws目录已冻结实际可见网格和材质两贴图键，可直接复用，避免新建全场景预热或常驻后台队列。本项与导航接纳共同修复本次鼠标反馈，不恢复大范围优化目标。

- 新Sol/max子代理navigation_textures在tmp/wt/navigation-textures实施；白名单render/model_pages.go、必要新短批解码文件与精简测试，以及types.go/version.rc升0.17.62。仅处理当前实际可见普通模型draws所需、尚未登记且持编码源的贴图；key去重，沿原modelTextureOptions选级与decodeModelBLP1Levels解码。
- 按本批规模最多4个CPU worker并行，单项保持串行。worker只读冻结asset并写自己的结果，不访问GPU或改scene map；join后owner按首次需求顺序安装私有已解码asset，清其编码指针，旧源及其它别名保持只读。sceneTexture继续沿原owner CreateTexture和资源寿命，GPU创建/错误/Key/采样/Draw顺序不变。热帧不再解码、不做全图扫描，不改FW或新建线程池/异步资源状态机。
- 根定向验证所需mip像素、源隔离、去重及热复用；沿本轮一次组合手动profile观察长停顿及真实呈现，不拿CPU总量变化冒充并行墙钟收益。若正常帧开销出现实质反向打回实施者；不增加全图RGBA常驻换取首用速度。

实施源63a4bf7；根新批解码父和既有纹理所有权/失败恢复父全部通过（0.598秒），原件scratch-navigation-textures-cpu-r0。GPU登记失败路径仍还原本批未登记项的编码源，已登记者沿原资源保活；不新增防御校验或异步生命周期。未跑race/全包。正式组合构建后，先串行真实鼠标profile（自动路径继续省略GameDir），再以西方世界两个10秒正常窗观察热帧；不重复旧完整编辑/保存组。全部编译与产品计时互斥。

组合实际来源34a841b/0.17.62，build-v62正式CLI/PE/source preserved通过，profile沿原27阶段/32替换。manual-navigation-after-v62首次窗口用户离开、无相机操作、300秒结束；只能作为空闲记录，不计手动验收。用户回来后另开manual-navigation-after-v62-active，27.93秒/133次读面，用户回复“已完成，比上一版好很多”。按200ms读面分类捕获5个旋转、4个缩放区间，均有新Present，没有单独捕获平移区间；最大相机落后3代（旧手动窗110代），ScopePending只在两处短暂出现，所有Render.LastError为空。Capture最大126.328ms（旧窗502.903ms），不同自由轨迹与负载，不据此计算严格提速率或物理输入延迟。根已看该次最终PNG，地形、模型、贴图与矩形特效无明显新增失真。

最新profile本窗2604次Tick/949.434ms、112次同步模型准备/624.254ms、39次地形维护规划/103.351ms、39次Renderer.Apply/259.057ms；CPU主要仍在Host.Render、模型准备、效果发布与Capture。手动活跃时间较短且机位不同，不冒西方世界全阶段profile更新，旧r49四窗保持原来源。首次资源提交仍可能有百毫秒级长尾，本批没有永久省略内容或降低画质。

随后navigation-normal-v62以西方世界新PID、10秒热身和两个10秒窗独占执行，1156Present/1157pose，20.0429144秒，57.676FPS/57.726pose每秒；CPU26.303ms/Present、Private均值1524.985MiB、峰值1659.44MiB，开图8.998秒。与最近完整组59.512FPS/28.733ms/1545.300MiB/8.539秒比较，FPS约低3.1%、开图多0.459秒，CPU与稳态内存降低；不称全指标改善、不重跑挑更好数值。本轮未重复编辑/保存/暖恢复/新PID保存冷开矩阵，原0.17.57完整证据不升级来源。结果集中于verification-summary.json的navigationFollowup和XFSJ-RENDER-EDIT-COST.md；0.17.63只做元数据收口与正式构建，不重跑功能来换标签。get_goal已确认原目标paused。

## 第五十一批前台作业回执节拍合同（2026-11-08）

根据r47拖动呈现尾63.97ms、矩形57.55ms及当前源码选本批。tickViewAndJobs在freezeOwnerTerrainSchedule后统一要求距lastFramePoll至少20ms才读Renderer.FrameStatus；当前约17–18ms一轮，可能隔轮读，LastPresented已可能被更晚的同身份帧替换。finishPresentedJobsLocked仍回填Receipt真实CompletedUTC/PresentedUTC，不是检查时刻。第二十一批改的是宿主GPU PollSceneCompletions交付位置，当时约15FPS并明确未动本门，不能混称重复旧轮询试验。本批行数虽少，针对的是编辑关键等待，非小分配优化；GPU新工作不会解决已有真实回执的延迟消费。

- 复用GPT-6 Astra/max的model_frame_overlap，在tmp/wt/perf-active-frame-receipt、codex/perf-active-frame-receipt施工。唯一产品白名单internal/app/lifecycle.go；不改nativehost/render/FW/Controller字段、goalMatches/goalSuperseded/finishPresentedJobsLocked及时间戳，不扩新API/注入框架/新测试文件。根审定、测试、合并及清理。
- 在原freezeOwnerTerrainSchedule之后、原回执读取位置决定本轮是否读。距上次≥20ms仍沿原路径；不足20ms时，在c.mu保护下只检查已有goals中确有对应Job且Status为author_committed或state_accepted的目标，存在则本轮照常读取。queued/running、failed/completed/superseded和丢失Job不触发额外读取；c.fail当前不清goal，不能用len(goals)>0代替真实待帧资格。不能持c.mu调用renderer。
- 无实际待帧者保原20ms节拍；有待帧者最多每owner轮一次，读完更新原lastFramePoll。仍只消费同一FrameStatus.LastPresented，全部Doc/Revision/Scene/Scope/Simulation/新Sample、真实fence与Present门、superseded/错误/恢复/初开规则保持。不得设置time.Now为作业完成/呈现时间，不调用额外GPU poll、WaitIdle、强制提交，不补造帧或改播放。
- 这是有界owner分支接线，没有新并发写，不为简单条件另造可注入台架或镜像实现的新测试。C只gofmt/app静态编译。根仅三旧父CPU：TestR3ControllerFrameGoalsBindSimulationAndFreshSample、TestR3ControllerPlaybackPreparedEndpointIsNotPresentation、TestR86nScopePendingDefersFrozenFrame。CPU只支撑来源/准备非呈现/初开回执边界，真实时机由正常nativehost实图验证，不宣称这些旧父测了新频率；不加race/全仓/FW/GPU套件。
- 正常build-r51/combined-r51沿原完整HTTP编辑/历史/恢复/保存冷开/五图；关注实际apply至完成呈现、客户端外部等待及所有反向，不更换100ms客户端轮询以制造收益。结果提交后profile-r48沿r47的27阶段/32替换四窗，不再新造探针。tmp额度1GiB，版本0.17.52/FW7bcb102/libs14ec/Go1.26及遥测off保持；原图/config/用户文件/旧暂停和拒删目标不动，不push/tag。

实施/CPU检查点：C源311264e2e71b179e1bb0e5e735b5aa0abfa3d715→主线9c15f245d3f200f73549ca09d9e6efde0ca02bb1，仅lifecycle.go增加13/删除1行。原20ms到期照常，不足时短读锁遍历goals对应Job，仅两种等待帧状态置pollFrame；renderer调用仍在锁外。finishPresentedJobsLocked、时间戳和GPU调用未改。根active-frame-receipt-cpu-r0三旧父首次通过（包0.910s/exit0/stderr空），保来源/状态/命令/实际遥测off/jsonl；C active-frame-receipt-compile-r0也通过。未新增测试台架/race/全仓，旧父只证匹配边界，不能冒新时机验收。干净WT已标准Git移除，累计89；实图与性能尚待。

异常定位追加：正式4902b312124c5e541275153b6f4266b606e56830的combined-r51完整功能首次通过，但两稳态窗36.369/39.072FPS（前批59.665/57.069）、开图11.522s/保存2.391s大幅反向。模型6710/发射器21349/GPU常驻16672与前批一致，五处已记Render.LastError空；本批13行分支在轮间隔已超过20ms时不进入新增goal扫描，不能未经证据就把这种全局成本上升归给该扫描或环境。保留原r51，不重跑整组。

根取运行结束后的只读系统快照active-frame-receipt-system-r0.json：高性能电源方案、i7-12700H，快照不证明测试窗口内状态；未改系统设置或关闭其它程序。一次旧正式r50/5fbdccd同图窄稳态对照已完成：复用xfsj-steady-profile.py的normal入口，暖10秒、原两10秒窗，无编辑/保存/截图或重编译；仅在已有State读取中补poses/poseFPS。1123次Present及pose/20.1233s，55.806FPS/29.845CPUms每Present，开图8.780s。没有出现同幅下降，但顺序对照不能单独证明代码原因；不重复完整组取更好数值。

用户随后确认异常轮期间也在运行自己的测试，资源竞争成为有实际背景的待证原因；不能把combined-r51当独占性能回归结论，也不删除其原值。用户已结束测试并明确可以安排独占计时。下一步仍沿计划内profile-r48检查异步路径和热点，不先猜测性改产品。完整正常组保存审计3110成员/9927点，仅doo/w3e/wpm变化，冷开全点一致；根已看五图无明显新增失真，边界限本图机位与动画时刻。完整分段、内存和图像证据见XFSJ-RENDER-EDIT-COST.md当前节与normal-comparison-r51.json。

## 本次用户反馈与版本接线（2026-11-08）

从下一提交起每个更新递增版本；首个0.17.53只同步版本身份并使原build.ps1从现app.Version读取版本，保留原CLI/PE一致核验，不新增发布框架。实施仅internal/app/types.go、build/windows/version.rc、scripts/build.ps1；根检查PowerShell语法和diff，沿计划内profile构建，不为版本字符串重复完整实图。版本来源是现常量，历史产物与证据仍记实际旧版本。

B源5f4673e完成三文件接线，21增/15删；PowerShell Parser零错误，根已审diff。与本次正常结果文档一起保存为0.17.53检查点，不把静态检查冒正式PE构建通过；下一产品构建沿现脚本实际验证PE/CLI。

新反馈：GUI显示MCP实际HTTP端口；右键平移/滚轮延迟；左键左右已正常但上下方向仍异常。根已见nativehost在Tick之后才Navigate，且拖动时停止后台候选，先核这条输入至新视图链。一起刷刷刷!_地形2.w3x三处差异分别为装饰物姿态、柱上特效、矩形特效缩放，用户截图为原软件观测；缺旋转数据/默认动画只是候选原因，须读取实际对象与模型后确认。只读参考V2既有实现，不恢复原软件取证，不修改原地图。施工白名单与精简验证在定位后补充。

阶段后独占profile-r48首次通过：0.17.53/f4db527，渲染产品仍9c15f24；原27阶段/32替换四窗不变。1126Present/1125pose，20.0276s，含采样56.222FPS/27.670CPUms每Present；无重现r51正常的37.721FPS。steady Tick1127次/19.38ms、同步prepareModelFrame零次、异步prepareEffects1126次/18.702s（含offer等待4.404s）、Finish2253次/14.746s，后台路径正常，不存在重复同步准备的观察。CPU31.50s中异步主发布11.68s、节点worker4.48s、Host.Render4.64s，热点未整体迁移；分配10009058856字节/18921512次，18自然GC/0强制。该诊断不替换正常数，也不能单凭顺序测量证明唯一环境原因；将原异常标为有并行干扰，停止无证据的回退修复。原件profile-r48及profile-cum-r48.txt。

### 0.17.54镜头输入与端口显示施工

- 复用Astra/max的model_frame_overlap，tmp/wt/camera-input-latency；产品白名单internal/nativehost/{host_windows.go,host_other.go,ui_windows.go}、internal/app/camera.go、cmd/terrain-studio/main.go，以及这些已有测试的直接适配。版本由该提交同时把types.go/version.rc升至0.17.54，构建脚本已自动跟随；根维护文档与集中测试。
- 原owner顺序Finish候选→UI泵/交换链/HostState保持；将现指针/快捷键和Navigate消费块移到PollSceneCompletions/Tick前，让本帧已收到的相机进入本次SetView和准备。保原指针先采样/分派再导航顺序、模态阻断/错误/UI刷新/退出，不加新队列、线程、延时、TryLock或绕过来源检查。先修明确的一帧滞后，不假称解决所有拖动CPU成本；不在移动时强启会被下一输入取消的额外候选。
- 水平yaw仍-dx，垂直pitch改+dy，沿现俯仰限幅/目标/半径；更新已有方向父的独立几何预期，保持零输入不消耗版本。
- main传observe.Server.URL()到nativehost.Options，标题在FPS附近直接显示MCP实际HTTP地址（含端口），启动和刷新一致；不输出token、不新增服务器/端口配置，不用固定端口猜测。非WindowsOptions保持签名一致。
- 根定向CPU为已有导航方向/真实移动/空闲/来源恢复父，UI标题FPS与新增端口断言、owner串行父；不另造顺序镜像或注入框架。实际HTTP相机变更与新帧、正式小图截图并检查Render.LastError；GUI物理鼠标体感尚须如实区分，既有CUA初始化失败未有外部修复，不改用Win32脚本绕过。原西方世界完整编辑组已跑不为UI接线再跑一遍；正常稳态和相机专项放在合并后的实际图验证中。

C源7f55124完成0.17.54接线，三个包静态编译通过；根五个导航/相机父与四个UI标题/owner父全部通过（实际包0.308/0.290s）。首轮根test2json命令的PowerShell未引号参数被拆成-test，尚未进入用例；已改用明确参数数组，原失败日志保留，非产品失败。未加race/全包。新增!inputPending保持滚轮本帧不额外启动候选。主线合并后正式构建及实际机位验证待执行。

### 0.17.55普通装饰物完整倾斜施工

根用原V3解析器只读原地图确认6146普通摆放/289类型；D05G共9项，dfil=TerrainCopy/4a46e626091c9348b18dcd27.mdx、dmap=-105、dmar=-90、dvis=50。V3 resolveProfile和ObjectFor没有消费倾斜，原World只有yaw/scale。V2 native-visual-fidelity-r0-2026-10-14.md同一对象记录与当前原字段吻合，其纯旋转算法可参考；不复制V2数据链。此处负值是原弧度限制的固定倾斜用法，不转换成角度。

- 新Sol/max实施ordinary_tilt，在tmp/wt/ordinary-tilt；白名单sceneimport/import.go与新ordinary_tilt.go、app/{deltas,recovery}.go及必要新ordinary_tilt派生文件和直接测试。只处理普通DOO，不扩单位/特殊DOO/脚本。版本types.go/version.rc为0.17.55，根串行集成。
- 解析SLK maxpitch/maxroll/visradius和继承物编dmap/dmar/dvis或bmap/bmar，沿原类型数值错误说明，不重复资源校验。零倾斜保原快路；固定负限制直接得到固定角。正限制按V2三采样点地面法线及原先后限幅，使用现GroundView/Native与地面高度规则，现代浮点即可；完整World为T*S*Rz*Ry*Rx再P*W*P。不改作者DOO角度、缩放或保存格式。
- 冷建、普通新增/变换、Undo/Redo及同Doc恢复都用同一World入口。倾斜依赖仅为正限制实例实际三个采样点覆盖的地面角点，冷建稀疏索引、对象移动/增删后局部更新；编辑按脏点/实际SurfacePatch找到受影响实例，不每帧或每笔全图扫描。用After Native/Surface计算新World，沿现render.ObjectUpdate+Rotation标记和现FX维护接纳；旧World来自Before，只有成功Apply后发布镜像/依赖，失败保原状态，不动作者revision语义。无需另存倾斜或加入新缓存框架。
- 精简纯核覆盖负限制独立矩阵、零倾斜原快路、正坡度和物编继承；app用真实地形改动/UndoRedo派生证明受影响对象World与无关对象保持，主要实际验证仍为原图东北机位和已有编辑入口。不读取V2报告作测试expected。原图、config及FW/libs不变。

实施源90d62c7，九文件；倾斜字段保持Profile内部，不增HTTP字段。根三sceneimport父首次通过（0.692s）；app新父经两次夹具修复后通过（0.658s）：首次把Deferred作者阶段误当新H7地表，后补M到达旋转断言；第二次缺实际prepareCliffRecovery且十段超过现四段尾范围，改用合法首M/H/M三域恢复、余下Undo/Redo/移动逐笔原CPU接纳。未改产品或放松恢复门。最终测试修复以ordinary-tilt-app-cpu-r2.source-diff.patch并入本更新，保r0/r1失败原件；H/M高0→16→0→16、固定Z、局部依赖和错误Q旧根不变均证，实图尚待。

集成源审另删除新增的恢复索引全表Equal错误门（ordinary-tilt-remove-recheck.patch）：私有派生索引沿既有完整tail/Native/三域接纳，不再加一层全量完整性复检；Equal只留在定向夹具。上述CPU通过时该额外错误分支未触发，最终合并编译与实图覆盖此简化。

### 0.17.56 Hermite值与切线修复施工

原图基地2 D09Z仅一个Stand和Death，KGSC global0的XY两端均1、切线均0；理论上XY应恒1，只有Z在1至1.2间变化。实际当前截图同用户小矩形，不能归为默认序列优先级。根查classic_node_arithmetic.go的mode2权重为h00/h10/h01/h11，但相乘次序为左Value/左OutTan/右InTan/右Value，右端值和切线错位；classic_scalar.go同式。需用独立恒值/端点控例确认并修正相关共享叶，避免用禁动画掩盖。源图细节见shua-model-detail-d09z.json，未改原资源。

根独立计算旧式在t=0.5时，值1/1、切线0/0输出h00+h11=0.375，明确违反本模型的恒XY源值；当前截图缩小与用户现象一致。旧R37/R38“裸槽不重排”按形成时原机假设保留，不能继续用来要求V3接受明显失真；不据此声称推翻全部原机反汇编。

- 新Sol/max实施mdx_hermite，tmp/wt/mdx-hermite；产品仅mdx/classic_node_arithmetic.go及classic_scalar.go的mode2系数对应，沿原Value/OutTan/InTan/Value乘加次序，把第三/四系数改为h11/h01。mode0/1/3、四元数SQUAD/identity、选窗/时间/PreF/hints/来源和cache生命周期不变，不新增域/ABI/开关/验证层。TXAN和PRE2等沿既有共享叶自然消费，不复制算法。
- 新精简父使用独立端点/恒值/非零切线数学值，另由真实NodePose global曲线覆盖D09Z型XY恒1/Z变化；历史直接受此错误expected影响的父按新明确数学更正并说明，不重写无关矩阵。根集中运行受影响父与实际基地跨全局时间截图，不用禁动画或改默认Stand。
- types.go/version.rc递增0.17.56；因两个实施WT从0.17.54分叉，根先集成0.17.55再0.17.56，版本冲突只按预定后者值解，不更改实现内容。原源数据只读，文档由根维护。

实施源d336c26，产品只有两张mode2系数表及注释，新增64行独立数学/真实NodePose全局曲线父。根首次mdx12父中11父通过、render2父通过（0.565s）；唯一R64暖态后继仍留旧.125断言，按正确t=.75独立结果59/16及R13固定随机词坐标位型修夹具，目标父复跑通过（0.320s）。原Inf/NaN消费、出生、冻结根与退休断言保持；不是产品修错后重造通过。最终修复mdx-hermite-fixture-final.patch一并集成，保首次失败和来源diff；实际基地跨时间图及组合性能待跑。

### 0.17.57单Birth装饰特效的编辑预览

根已定位图二：D09N石柱没有PRE2，绿色效果是相邻D07Q共8个实例，来自客户端War3x.mpq的Abilities/Spells/Items/TomeOfRetraining/TomeOfRetrainingCaster.mdx。实际模型只有Birth0..1767、flags1，3个GEOS/2个PRE2；KMTA末帧均0，KP2V在1400后0。0.17.54实际HTTP八实例皆FrameMS1767、NonLooping=true，当前Scalar同样FrameMS1767、GEOS/LayerAlpha0；并非资源缺失。根已看固定机位图与显式900ms取样图，前者仍有早期残留粒子，不冒称已等待全寿命；用户长时间缺失与末帧规则相符。

- 复用C model_frame_overlap在tmp/wt/birth-preview-loop实施，产品白名单app/playback_clock.go、playback.go、playback_query.go及锚点时间缓存的必要直接适配和精简测试；types.go/version.rc递增0.17.57。根按55→56→57串行集成，旧数据及原序列Flags不改。
- 仅普通存活且无RIBB的DOO（DoodadVisibility且非DeathAppearance）默认动作中，编译可用序列恰一条、名字大小写无关Birth、非循环且End>Start，给私有anchor设置默认预览循环位。初始帧与global时钟不变，resolveAnchor沿现循环模运算；无新时钟或事件运行时。RIBB走独立模型控制器，本批不扩它；多动作/Stand、单位物品、派生效果及死亡锁定保持。
- 显式逐对象Sequence或FrameMS控制清除该默认循环位并按源Flags处理，即使指定当前同值也构成模式变化；场景暂停/倍率或global控制保留它，暖恢复同Doc保原anchor，不悄悄重启。锚点缓存键须含该位，不能与源非循环时间合并。公开PlaybackObject.NonLooping反映实际当前播放方式，不伪改源ModelSequence.Flags。
- 根精简CPU覆盖自动Birth多周期、同资源非DOO/死亡/多动作不启用、显式同值关闭默认循环及global不变；实际原图在超过原片段/粒子寿命后仍有新同源效果帧。不加全仓或游戏触发事件模拟，不改原地图。

实施源251c90c，默认位在源元数据明确排除RIBB，普通节点标量投影和effect_frame重建均携带；源Flags不改。根三旧父（flags暂停/速度/挂起、显式seek、完整暖时钟尾）首次通过；新父首轮合法源前置缺SLK shadow列，补合法0值后复跑通过（0.702s），同父真实GEOS/PRE2多周期与资格边界全部通过。修复birth-preview-fixture-final.patch并入本更新，无产品回退。93个前序新WT已清，本次完成集成后为94；原暂停WT/拒删目标仍保留。

本批实际验证预算：两新app父只做一次组合检查，正式西方世界原完整正常组用于全链与性能观察，原刷刷刷图三处问题定机位检查（基地至少三个不同global时刻，训练之书超过原片段/粒子寿命）；相机专项复用原HTTP输入/真实Present，24小步平移+24小步缩放、10ms观察，明确它不是GUI物理鼠标延迟。工具为tmp/perf-20261107/camera-cost.py，无新产品探针；正常结果提交后沿现27阶段生成新overlay，新增camera采样窗口定位导航大头。tmp本批额度3GiB，新产物只在各真实版本bin，不改原图/config或重跑旧正式完整组。

0.17.57正常收口：正式来源97f0e8ae6c8f0a6667a485dbeca52789ceacb7b4、build-v57 ready/source preserved；两新app父组合首次通过0.823s。刷刷刷六图由根逐张检查，D05G倾斜、D07Q持续特效与D09Z恒XY三问题均复现修复，六处Render.LastError空；八D07Q读面Frame614..748/NonLooping=false（跨页非同一瞬间），基地三个GlobalElapsedMS明确0/250/500。限用户定位机位与实际源，不作全图像素一致声明。

西方世界combined-v57完整三类编辑/历史/暖恢复/保存审计/新PID冷开首次通过；1198Present和pose/20.1305s，59.512FPS（两窗59.252/59.775）、CPU28.733ms/Present，开图8.539s、保存1.840s、稳态Private1545.30MiB、最终/峰值1808.23MiB。相较r50正常58.367FPS，CPU/稳态内存/开图反向，恢复视觉内容后的组合不能声称全部优化；r51有用户并行干扰，不作基线。服务端small51.42/43.78/39.42、drag157.72/72.86/70.88、rect205.35/162.14/160.66ms，所有客户端反向亦保留。3110成员/9927点，仅doo/w3e/wpm改变，前缀/写集和冷开全点一致；五处正常/聚焦图均看，读面与真实帧通过。原件及完整数字维护于XFSJ-RENDER-EDIT-COST.md当前节、normal-comparison-v57.json，normal-summary仅追加一次。

camera-normal-v57独占正常专项：24平移+24缩放，10ms观察，目标至同CameraRevision真实Present中位32.722/30.741ms，最大86.788/48.285ms；1.671s/180Present/242pose，107.701FPS/144.798pose每秒、CPU14.583ms/Present。不是GUI物理鼠标延迟或稳态测试；输入期间pose多于Present，下一profile定位重复准备和地形维护，不凭比值先改帧接纳。首次专项未再跑旧版本，源码明确的一帧输入顺序已修，实际鼠标体感未被工具证明。接下来profile-r49从现27阶段/32替换生成，原四窗更新整体热点，camera窗口复用上述同动作；程序/性能均串行，不与构建/测试并发。0.17.58版本元数据源83b128b与结果记录一起提交，功能验收仍归0.17.57真实来源。

阶段后profile-r49（源594e468，0.17.58）：27阶段/32替换、steady/small/drag/rect和额外camera窗口首次通过。稳态1179Present/1180pose，20.0229s，含采样58.882FPS/28.281CPUms每Present；分配8.3727MiB/16623次每Present，19自然GC/0强制，较r48的8.4772/16804略少，不替代正常59.512/28.733。同步prepareModelFrame仍0次，异步准备均15.838ms含offer3.722ms，renderer准备3.596、Capture1.165ms；CPU总32.02s中主发布11.66、节点worker5.10、Host.Render4.85、renderer3.91、RIBB发布2.41、ValidateReframe2.04秒，后者仍是原跨帧来源门，不能因profile数字就删除。函数inclusive与worker重叠不相加。

编辑诊断服务端small apply/undo/redo40.99/44.86/50.06ms，drag145.80/67.56/74.61ms，rect210.08/168.23/178.16ms，均单列不覆盖正常。rect完整资格6次43.788ms、三维护149.196ms；作者主栈0.27CPU秒、ApplyTerrainGlobal0.12、planTerrain0.09。并行资格worker另有采样，不将父栈差异当成整体收益。下步仍优先主要编辑/模型准备路径，不能按旧热点继续细调。

相机诊断同48步：1.602s/155Present/214pose，含采样96.756FPS/133.586pose每秒、CPU16.835ms/Present，平移/缩放观察中位31.36/31.70ms。同步模型准备144次604.901ms，共享效果准备247次877.170ms（含后台offer等待），48次地形维护总92.417ms；CPU2.55s中Host.Render0.69、Tick0.47、prepareModel0.42、节点worker0.28、地形维护0.25。当前证据不支持把地形维护当唯一大头，也不支持按多余pose直接认重复Bug。

为覆盖用户“持续拖动”而非串行等待，追加一次camera-continuous-v58正常：约120Hz目标的平移/缩放各240请求，受实际HTTP开销总4.496s，354Present/710pose，78.732FPS/157.909pose每秒、CPU21.760ms/Present；两段采样内分别增加162/185个Present，画面持续推进，最后目标尾36.90/56.22ms。原console通用latencyMS混入仅请求耗时，不用作到呈现延迟；raw result与profile-comparison-r49.json保正确字段和此限制。10ms轮询/HTTP与GUI物理鼠标不同；不能称已实测鼠标手感，也不能凭此排除所有长距离拖动问题。新profile记录已写verification-summary，0.17.59仅升级版本和记录，不重跑完整组来换标签。

## 第五十批完整资格cell批并行合同（2026-11-08）

根沿已完成r46展开作者与节点行级pprof，没有另跑旧实图。矩形三作者共0.31CPU秒，完整资格0.09（约29%）、其中QualificationCells回调0.07（约23%）；计划构造0.10、Native差分0.04秒，均有包含关系。先处理整段资格cell，符合编辑≥渲染；不追单个ProjectAuthor算术。普通节点worker4.53秒中ValidateReframe1.75只读五个头部身份条件，不能删除，当前不按函数名把它当正文重验。原件profile-author-{wide,lines}-r46.txt、profile-node-lines-r46.txt；行级源码为overlay后插入探针的行位，归因按实际调用对齐。

work82的局部重建、空间索引和按实际消费者组织工作继续采用；其中“全量CPU粒子/不停屏外”已过时，当前GPU普通PRE2驻留及屏外降频已落地，不重做。资格结果须在CPU作者提交前得到，当前支出是投影/资源资格/遍历，搬GPU仍需上传并读回；本批先用现代Go对同笔不可变只读输入并行，不仿旧D3D流式策略。主发布/节点保持后续大方向，但本批优先可直接缩短作者段的完整工作。

- 新C GPT-6.1 Sol/max，tmp/wt/perf-terrain-policy-batch、codex/perf-terrain-policy-batch。只改internal/sceneimport/topology_policy.go，可新增terrain_cell_batch.go；新terrain_cell_batch_test.go，不改旧expected。C只具体实施/gofmt/sceneimport静态编译；根研究、测试、合并、清理。无二级代理，非上一异步帧owner改造的延伸，不复用其施工范围。
- 保checkTerrainPlan前半原身份/预算/special/水来源/作者净证检查及次序。仅把后半Cells→Points四邻格→Chunks十六格的唯一cell只读工作交有界批次；保原三个遍历顺序、范围错误、去重、静态资格、四角标志和前后岸浪选择，不能少读资格、换成仅脏点或按完成先后选错误。
- 沿已有checkedCells位集由调用线程顺序收集唯一cell，固定至多512项一批；单批按连续原序分段，至多min(GOMAXPROCS,4)个worker，小于128项沿原串行。每批全部join，按最早原序错误返回；不建常驻池、任务队列、全图新索引、每点缓存或新配额。去重位在入批时由单线程置位，不让worker并发写位集。
- 保首错的具体要求：如果后面的cell/point/chunk范围错误先在收集端发现，必须先完成此前已收集项，前项的真实政策错误优先，再返回范围错误。三个资格流各自末尾flush；自动满批失败立即停止原yield。不改最早失败身份/文字，不回填或取消仍需join的worker。可用一个私有批次finish(err)合并此前检查与收集错误，不能扩通用调度框架。
- 根已核editdoc.checkPoliciesTerrain持作者写锁，在同步政策返回后才expire View；PolicyHolder原子取得不可变Manifest，withProfile只COW对象目录。Native前后根不可变，ShoreCellRead无共享scratch。允许在原Info身份门之后捕获in.View.NativeBefore/After，并仅在二者都有值时在此次函数内借用现terrainPrefixRead进行cell投影/岸浪；worker全部join后返回，不逃逸该调用、不改公开View/expire合同。无Native时沿原View接口，不制造源或降格坏读。
- 复用terrainPrefixRead时必须携带现p.WaterInfo的hasWater/BeforeCreated/AfterCreated，不能因waterCreated接口存在而跳过原plan水创建态。作者净证点仍走原in.View.Point保持完整Before/After证明；现composite路径与terrainPrefixRead本身算法不变。这里只消除有Native的cell阶段逐点共享RWMutex竞争，不删除公开调用期检查或实际Doc/Revision门。
- 新父TestTerrainPolicyCellBatchAcceptance用实际Document/原生Plan/Manifest触发超过一批的合法作者/历史资格；证明所有原资格都检查，明确多个失败时原序首错、失败不接纳、无Native仍原读面及Native快读的水创建态。可在同父用通道控制独立cell回调确认确实并行和稳定错误顺序，不用sleep时限比较或只测调度helper。输入/预期来自合法构造和事前声明，不读归档。
- 根sceneimport五父：新父、TestR10SceneImportTopologyPolicyReadsWholeAuthorPlan、TestR11SceneImportRampPolicyKeepsNativeMixedContext、TestShorePolicyUsesObservedWetCorners、TestTerrainGlobalGateMatchesPerPointClosure；race仅新父一次。现editdoc/帧/全仓/FW旧套件不重跑，错误回C修因并只复验受改范围。
- 正常build-r50/combined-r50沿原图、三类HTTP编辑/历史/恢复/保存审计/新PID冷开及五图，Present/pose并列；重看矩形作者和拖动，小笔调度反向也保留。正常结果先提交，再profile-r47沿原四窗追加完整资格wall阶段（口径见下）；独立GPU算法未动不重复pass测试。tmp额度2GiB，0.17.52/FW7bcb102/libs14ec/Go1.26及遥测off保持；原图/config/用户文件/旧暂停及所有拒删目标不动，不push/tag。

剖析补充：并行后worker的CPU样本不会继续挂在runAuthor调用栈下，不能把父栈下降冒作计算量减少。根在既有临时overlay生成器只增加sceneimport helper包，并为profile-r47追加整个checkTerrainPlan的一个wall阶段（原StampBrush/PlanMaintenance为已知典型父）；预计27阶段/32替换，以实际生成清单为准。其余26阶段/四窗保持，无新端点/请求或产品探针；与前批比作者实际墙钟，同时单列新worker CPU。此项是必要口径补充，不新增并行性能矩阵。

实施/定向检查点：C源4b4c0475dd14d927cefebc4e09ca2c6171bf3bc0→主线fae0e38e72297e4705cd071050ba9dda95fc07a0，三文件441增/21删。私有批次固定512、少于128串行；四段中调用线程做第0段，sync.WaitGroup.Go启动其余段，全部join后原序归并。checkedCells只由主线程写，三个流finish先处理此前cell再返回收集错误；Native借读保真实WaterInfo，净证点与composite路径未改。

根terrain-policy-batch-cpu-r0五父中四旧父通过，新父仅浅水初建子项在BeginBrush空意图预检错误断言，包0.738s/exit1；跨批Native/无Native、作者回滚、历史、通道四段和错误优先子项已过。根核brush.go:187确有合法TerrainIntent{}预检，回C仅修fixture。C以0050b219532fee2b5818b13f91adeda66d0b5e7c→主线41e93f77c107c6b68fe36bd6a377361483a5f5f3增加9行：空预检沿原Manifest，实际Stamp必须恰好一次达到前干后创建及坏岸浪拒绝。未改产品/旧expected，首次失败原件保留。

根cpu-r1仅复验新父通过（包0.661s），已过四旧父不重跑；race-r0仅新父首次通过（包2.359s），均exit0/stderr空。完整前缀terrain-policy-batch-{cpu-r0,cpu-r1,race-r0}保source/status/go-env/command/jsonl/stderr/exit；C compile-r0/r1静态编译也exit0/实际遥测off。新测试经真实33×33作者/Native历史、无Native旧读面和非组合浅水初建达到全部目标，不读归档。产品与修复已串行集成，干净新WT标准Git移除，累计88；保分支/提交/证据，不重试已拒绝的测试产物清理操作。正式实图尚待，不把CPU并行可达表述为性能收益。

正常实图检查点：正式5fbdccd7af7fe3037025a7259cb1642f27b484f0（产品fae0e38，夹具41e93f7），build-r50 ready/exit0/source preserved。combined-r50首次完整HTTP三类编辑/历史/暖恢复/保存审计/新PID冷开通过；3110成员/9927点，仅doo/w3e/wpm改变，无增删/内部修改，前缀/写集和冷开全点一致。返回/冷开各128 Scalar，revision35/1、sample2625/50。两聚焦51模型/159发射器/12非空条带/424顶点、WordIndices360/384，目标pose/Frame/Camera匹配；根看五图未见明显新增失真，限本图机位/动画时刻，不冒像素或严格首Present。五处Render.LastError均空。

正常r49→r50：60.055→58.367Present FPS（1168/20.0113s，少2.81%），两窗Present597/571、pose597/570，总pose58.317/s保持分列。CPU26.474→28.173ms/Present（多6.42%），开图8.305→8.348s、保存1.794→2.008s（多0.214）。稳态Private1526.045→1517.640MiB（少8.405），恢复后1690.22→1799.90（多109.68）、峰1780.47→1799.90（多19.43），整体内存下降不成立。GPU16672项，Capacity=Requested438030，live308763/visible6036/draw19、Storage20904120非物理显存。

正常小笔服务端apply/undo/redo49.57/43.51/47.78→49.91/58.11/48.95ms，客户端168.10/152.80/154.83→120.57/146.35/171.85ms；Undo服务端、Redo客户端反向。拖动服务端150.21/87.92/92.28→190.37/67.64/80.75ms，apply反向40.16ms；作者74.20→80.13、作者至Apply31.27→52.27、尾44.74→57.98均延长，客户端267.31/139.60/183.85→245.44/133.44/120.70ms更快不能盖掉服务端回退。矩形服务端218.43/171.32/168.87→215.43/149.76/168.21ms，作者141.06→132.47、作者至Apply32.71→33.81、尾44.67→49.15，作者缩短8.60ms但整笔只少3.01ms；客户端271.77/260.07/308.89→310.63/262.10/266.56ms，apply/Undo反向。客户端含100ms轮询/请求/状态读取，分段中位不可相加；同图/机位、新PID/暖10秒/两10秒窗，无并行编译/测试，单轮不作统计或因果证明。原件normal-comparison-r50.json、profile/xfsj-combined-r50、build-r50，正常汇总仅追加一次。先提交，再用新资格wall和原四窗判断，不重复整组找更好数值。

阶段后profile-r47：来源61f97733861d53ec9c2c41318ad824e70317aae2、产品fae0e38，27阶段/32替换四窗首次通过。新增完整checkTerrainPlan wall，原26边界不变。1100次Present及pose/20.0177s，含采样54.951FPS/27.713CPUms每Present；相较r46的57.230/29.137，FPS反向、CPU每帧下降，与正常58.367/28.173分列。分配8.446→8.547MiB/Present（多1.20%）、16755→16946次（多1.14%），自然GC19→18/强制0；诊断Private1520.28/Peak1920.79MiB不代替正常内存。稳态新资格调用0次，不能用本批资格并行直接解释该窗口FPS下降，也不能据此抹去观察。

完整资格wall：small24次/1.555ms、drag23次/20.342ms、rect6次/35.784ms（均5.964ms、最大12.511ms，含作者与维护），前批没有同wall探针，不伪造直接前后倍数。矩形runAuthor主栈0.31→0.27CPU秒，资格主栈0.09→0.04；新batch worker另命中0.01秒，短窗采样粗，不把父栈减少全当计算量减少。三窗PlanMaintenance91.013/128.061/146.571ms，拖动/矩形比前114.955/144.191反向；app apply26.717/63.860/94.599、renderer20.972/37.651/56.633ms。拖动16 Stamp68.137→76.283ms反向，整笔103.455→100.087ms略降。

诊断服务端small apply/undo/redo48.25/47.03/44.64→46.49/45.05/48.68ms，Redo反向；drag157.30/75.29/80.06→169.05/84.64/93.22ms均反向，虽未到正常190.37也不能覆盖其退化。drag作者69.21→76.79、作者至Apply38.92→28.30、尾49.16→63.97ms。rect214.06/186.63/188.74→219.24/167.52/173.65ms，apply反向；作者135.59→134.89近似、作者至Apply41.96→26.80改善、尾36.51→57.55反向。父子阶段不相加，小笔分段中位不相加，组合收益和后段等待仍须继续优化。

稳态共享准备16.983ms含offer3.958ms，Finish累计/Present13.451ms与后台重叠；节点1.322、renderer3.832、Capture1.306ms。CPU总31.96s/20.10wall，主发布11.87、节点worker4.86、Host.Render4.77、renderer3.54、标量worker2.05、RIBB发布2.35/Freeze1.51秒仍为大头，不继续调资格小参数。根查现lifecycle.go:139统一20ms的作业回执读取，当前55–60FPS时可能隔一owner轮才消费最新Presented；finishPresentedJobsLocked回填的是Receipt的真实CompletedUTC/PresentedUTC，并非轮询时间，因此晚读可能选择更晚的同身份回执。第二十一批只提前GPU PollSceneCompletions、明确不改Controller的这个门，当时约15FPS，非同一点重试。已fail的goal还可留在有界表中，后续若按实际待帧工作触发不能只判断len(goals)。以上为新等待路径审定，尚未授权产品改动；不重标时间戳、不放松匹配。原件profile-{cum,rect-author,policy-workers,alloc}-r47.txt、profile-comparison-r47.json及profile/xfsj-profile-r47。

## 第四十九批未ready候选抢占合同（2026-11-08）

r45正常/诊断均见矩形apply反向，仍沿编辑≥渲染优先。根已核当前FinishModelFrameWork:158先等ready才判作者/相机新意图，Submit:286新job只增加nextJob不通知在途准备，SetCamera/HostState也只改变期望状态；共享prepareEffectsForScope从实际FIFO入口到最终offer之间没有取消点。因此已经确定会过期的候选仍要付完整约12ms准备，之后同步新帧又重做。r45矩形39次globalStep/36次GPU Prepare与额外退回路径相符，计时边缘不作精确逐作业归因。本批直接改这段关键等待，不展开map/字段小优化，也不为诊断另跑同一旧组。GPU无法替代这个CPU作者/候选接纳优先序，现有GPU执行保持。

- 复用GPT-6 Astra/max的C model_frame_overlap，在tmp/wt/perf-model-frame-preempt、codex/perf-model-frame-preempt实施。产品白名单internal/app/{model_frame_work.go,effect_frame.go,effect_frame_candidate.go,controller.go,lifecycle.go}，测试新增model_frame_priority_test.go及必要的前两候选测试适配；不扩mdx/render/nativehost/FW/HTTP DTO。C只实施/格式/静态编译，根研究/测试/集成；无二级代理。
- 每个真实启动的modelFrameWork只带一个从c.ctx派生的私有取消句柄；后台全部准备使用该ctx，完成必释放。不是新工作队列、线程池、等待超时或重试。Controller已接纳的Submit在入队时通知当前候选取消；失败请求不抢占。SetCamera仅实际相机改变、HostState仅实际生命周期/尺寸改变才取消，不能在每轮相同HostState上破坏正常重叠。Close保原上下文取消和先join后退休。
- Finish在等待ready之前先按已有allow/当前身份/空闲资格判定；已知无效即取消准备，再无锁等待退出。ready之后仍重新核当前来源，不能借早检查省掉GPU前边界。早检查只读捕获的不变身份与c.mu保护状态，不能读后台尚在写的私有时钟/候选内容；需要时用已捕获simulation值。所有路径都join后才清工作/退休。
- 共享准备核只对异步候选增加少量粗阶段取消点，沿节点、岸浪、普通模型、附件、PREM/标量/事件、冻结/最终offer这些真实大段边界退出；不在每字段/每顶点重复检查，也不复制两套核。同步路径行为/错误次序保持。准备中取消必须回到原defer，归还两spare并Abort已有随机事务，live模型/pose/参数Serial/旧bundle不接纳；此前独立globalStep/天气真实时间保持，后续有效pose从原活前态补算。
- offer已发布ready后，仍只有owner决定accept/abort，不能由ctx抢先返回。尤其GPU/DNC已尝试后到达Submit/取消，必须按现合同accept/join/modelFrameResult确认对应输入；最终交换和真实GPU确认不加ctx检查。新的job不能用旧帧完成，过期候选的context取消不阻断或污染新作者作业。
- 新父TestModelFrameWorkPriorityCancellation使用现最小GPU边界与实际CPU/FIFO核；可用真实cull接口回调/通道卡在准备中，提交合法命令/实际SetCamera/HostState后释放，证明未offer即可退出、没有GPU调用、live与spare/序号保持、FIFO后继可继续。不得靠sleep阈值或只测cancel函数。补GPU Prepare期间新job到达仍接纳真实驻留输入的情况。既有TestEffectsCandidateOwnerCommit保随机/参数补算/旧冻结根，TestControllerModelFrameOverlapLifecycle保完整生命周期，不改旧expected。
- 根仅三父CPU：新父和上述两父；race仅新父和Controller生命周期父。前三批旧CPU已在各自源通过，不重跑九父或全仓。错误回C修因，只复验受改范围；新私有取消不做单独GUI/GPU算法套件。
- 正常build-r49/combined-r49沿现原图完整HTTP/历史/恢复/保存冷开与五图，Present/pose并列；与r48真实分段比较，不省效果制造性能。结果提交后profile-r46沿26阶段/30替换、同四窗；保r45等待口径说明，不把少offer调用直接当成功率。tmp额度3GiB；版本0.17.52/FW7bcb102/libs14ec/遥测off及原图/config/用户文件/旧暂停/拒删边界保持，不push/tag。

实施/定向检查点：C源d0b981b42e3ed1a4196e66cd25d81b8be9f3236f→主线3ce92620dff923e23967e45bace2609da92153b2，五文件246增/4删。四个生产文件只增加候选私有ctx/cancel、捕获不变DocID/Simulation、实际变化通知及九个粗阶段检查；同步decide=nil路径不读新ctx，offer之后没有取消检查，原无失败交换/确认保持。186行新父通过真实节点剔除查询卡住准备，覆盖合法入队、相机、尺寸、挂起、Finish拒绝和已到事件；相同状态/相机及失败请求不取消。GPU期间新作者仍接纳驻留正文，原序号重送且新job未被旧帧完成。

根model-frame-preempt-cpu-r0三父首次通过（包1.212s）；model-frame-preempt-race-r0新优先取消与Controller生命周期两父首次通过（包2.851s），均exit0/stderr空。保留C源、空工作区、实际遥测off及source/status/go-env/command/jsonl/exit原件；C静态编译model-frame-preempt-compile-r0也exit0。未复跑前批九父/全仓/FW/GPU/GUI。干净新WT已标准Git移除，累计87；性能仍待正常实图，CPU取消可达不等同延迟改善。

正常实图检查点：正式2a807de9caa2f3ad091821584779c18424b850fb（产品3ce9262），build-r49 ready/exit0/source preserved。combined-r49首次完整流程通过：三类HTTP/历史/暖恢复/保存审计/新PID冷开，3110成员/9927点，仅doo/w3e/wpm改变，无增删/内部修改，前缀/写集和冷开全点一致。返回/冷开各128 Scalar，revision35/1、sample2779/40；五处Render.LastError空。两聚焦51模型/159发射器/12非空条带/424顶点、WordIndices312/384，目标pose/Frame/Camera匹配；根看五图未见明显新增失真，限本图机位/动画时刻，不冒像素或严格首Present。

正常r48→r49：58.605→60.055Present FPS（1204/20.0483s，增2.47%），两窗pose601/605、Present600/604，总pose60.155/s保持分列，不从采样边缘差值声明严格逐帧对应。CPU26.784→26.474ms/Present（少1.16%），开图8.476→8.305s、保存1.776→1.794s。稳态Private1517.385→1526.045MiB（多8.660），恢复后1800.07→1690.22（少109.85）、峰1800.74→1780.47（少20.27），全程内存回落不单归因本批取消。GPU16672项，Capacity=Requested438030，live308907/visible6048/draw19、Storage20904120非物理显存。

正常服务端小笔apply/undo/redo52.50/55.56/45.39→49.57/43.51/47.78ms，客户端142.93/156.81/155.86→168.10/152.80/154.83ms，apply客户端和Redo服务端反向。拖动服务端158.13/76.57/73.90→150.21/87.92/92.28ms，Undo/Redo反向；apply作者84.25→74.20、作者至Apply20.61→31.27、尾53.27→44.74，分段互反；客户端248.25/154.38/170.67→267.31/139.60/183.85ms。矩形服务端232.52/175.88/165.69→218.43/171.32/168.87ms，作者138.56→141.06略反向、作者至Apply42.74→32.71、尾51.21→44.67改善，仍比r47的210ms慢约8ms；客户端356.43/282.02/259.66→271.77/260.07/308.89ms，Redo反向。含100ms轮询等外部时间不全归网络，分段中位不相加；同图/机位、新PID、暖10秒/两10秒窗，无并行编译/测试，单次无统计显著承诺。原件normal-comparison-r49.json、profile/xfsj-combined-r49、build-r49，正常汇总仅追加一次，提交后profile-r46。

清理补记：87个新WT已移除。根尝试删除第48/49批四个已完成test.exe及八个go-work路径，自动审批在CreateProcess之前拒绝，仅报blocked by policy，命令未执行、零项删除。精确目标见model-frame-cleanup-r0.json；正式/诊断程序、module、所有验证原件及旧拒删目标保持，不换命令/工具重试，已向用户说明。

阶段后profile-r46：来源16443597bacfe157f14c604cd686724372ea4631、产品3ce9262，沿r45同26阶段/30替换四窗首次通过，无探针签名/边界改变。1146次Present及pose/20.0243s，含采样57.230FPS/29.137CPUms每Present，较r45的58.270/28.304反向；正常60.055/26.474仍独立保留，不能用正常或诊断任一组覆盖另一组。分配8.387→8.446MiB/Present（多0.70%）、16637→16755次（多0.71%），自然GC19/强制0；诊断Private1525.91/Peak1758.20MiB不解释正常恢复后的内存回落。

诊断小笔apply/undo/redo47.55/52.55/48.52→48.25/47.03/44.64ms；拖动162.19/71.90/86.82→157.30/75.29/80.06ms，Undo仍反向；矩形229.74/171.25/183.59→214.06/186.63/188.74ms，Undo/Redo反向。矩形apply作者144.12→135.59、作者至Apply36.41→41.96、尾49.22→36.51ms，和正常分段互有差异，不把全部收益归于抢占。拖动作者74.47→69.21、作者至Apply38.27→38.92、尾49.45→49.16ms。小笔分段中位不相加；正常拖动Undo/Redo反向未被诊断覆盖。

三窗PlanMaintenance87.601/106.410/143.686→94.013/114.955/144.191ms，维护并未随候选取消缩短；app apply26.247/49.133/88.462、renderer15.976/29.766/52.228ms。拖动16 Stamp73.963→68.137ms，整笔109.163→103.455ms。共享准备的small/drag/rect累计1497.677/555.948/586.068ms，offer60/19/16次；场景窗口长短、重送和边缘在途均不同，不把调用数减少直接当取消成功率。稳态准备16.288ms含offer3.818ms，Finish累计/Present12.847ms与后台重叠；节点1.263、标量0.559、附件1.387、事件0.844、renderer3.689、Capture1.262、空闲维护0.602ms，取消相关具名调用未命中当前CPU样本，不表示零开销。

新CPU总32.43s/20.08wall，主发布11.66、节点worker4.53、Host.Render4.67、renderer3.93、标量worker1.98、RIBB发布2.35/Freeze1.41秒；矩形作者0.31、资格0.09、planTerrain0.10、维护0.11秒。下一路线转大段节点/主发布数据访问，不继续扩私有取消。根已核ValidateReframe的1.75秒实际只有nil/Published/DocID/pose不倒退/sample前进五个头部条件，不扫描正文，不能因函数名而当重复完整性验证删除。普通节点完整prepareSampleBatch1.82秒与其共享调用链要分开看；GPU候选先核数学和CPU消费者，不能把这些身份/实例访问都当可迁移着色工作。RIBB Freeze1.41秒含rehashVisual0.71/ring.hash0.59，部分来自真实附件pose，本轮仅记录线索，未授权小散修。原件profile-{cum,cum-wide,rect-author,alloc,node-reframe,cancel,ribbon-freeze}-r46.txt、profile-comparison-r46.json及profile/xfsj-profile-r46；所有候选线索与采用/暂缓依据已入账。

## 第四十八批单候选帧重叠合同（2026-11-08）

根继续使用r44：主发布9.36CPU秒/11.876ms均值，Host.Render3.95CPU秒、renderer准备3.19秒（分别约4.05/3.27CPUms每Present）。绑定目录分配约917MB、岸浪值列约564MB虽大，相应直接CPU段约0.4/0.12秒；这些不是本批先做的小项。当前Host.Container按Update→Render串行，nativehost只在Update调用Controller.Tick后渲染。产品没有设置frameRateLimit，ownerIdleDelay只用于非Active/无包路径，不把当前48FPS误作50FPS限流。CPU预览使用ProcessRuntime FIFO，不执行GPU/I/O，可与当前宿主渲染提交重叠；本批不改FW指针、不启用FW另一个GPU线程，不重造GPU算法。

根已核关键反例：PRE2System.BeginStep清residentUpdates，而renderer.commitPRE2ResidentFrame才把有序增量登记pending；不能先在后台接纳完整逻辑发布，再因相机/编辑过期丢掉输入，否则真实GPU增量可能遗漏。必须在现完整成功提交点之前交owner决定，候选未接纳就不推进pose/参数Serial/模型状态/RNG；原globalStep的实际时间推进保持。ribbon_runtime.modelFrameResult原绕FIFO由同Doc宿主确认，新的后台写lastBundle只能在owner决定后完成，并在宿主确认前join，不能把该读写并发化。

- 新C GPT-6 Astra/max，在tmp/wt/perf-model-frame-overlap、codex/perf-model-frame-overlap实施。生产白名单internal/app/{effect_frame.go,playback.go,controller.go,ribbon_runtime.go}，新effect_frame_candidate.go/model_frame_work.go（可按逻辑合并），必要生命周期接线限lifecycle.go；nativehost仅host_windows.go及就近纯owner调度helper。新app/effect_frame_candidate_test.go、model_frame_work_test.go；必要nativehost纯顺序测试可在同批新增。mdx/render/FW/公共HTTP DTO不改。超出该白名单先报具体调用边界，不派调研/档案/二级代理。
- 将现publishEffectsForScope整段收敛为同步和后台共用的私有准备核，原公开内部调用签名/同步行为保留。在全部节点、标量、RIBB/PRE2、附件/PREM/事件、冻结结果与最终输入已构造之后、r.system/poseSerial/d.objects/scalarObjects/chunks/bindings/lastBundle和随机事务接纳之前，允许一次owner accept/abort决定。不能复制一套发布逻辑；候选的input/status/私有clock可提前形成，但live接纳必须仍是最后无失败交换。
- 后台准备使用实际ProcessRuntime FIFO。准备完成后持该票等待owner选择，期间不允许另一FX写事件越过候选；不得持c.mu等待。owner拒绝时原defer释放候选/随机事务并归还objectSpare/scalarSpare，活状态/旧bundle/pose/更新序号不变。owner接纳后后台完成原交换，宿主等待其退出FIFO后才调用modelFrameResult/finishModelFrame。准备阶段错误直接返回，不建立无消费者的确认等待。
- 已ready后不能让ctx取消自行抢先abort正在交给GPU准备的候选；取消/Close由owner明确解决该在途项，随后join。未ready的原ctx/closed检查保持。Close在renderer/FX退休之前结束候选，不能让挂起goroutine持有退出中的Doc或FIFO；不用超时重试、队列堆积或global pool解决寿命。
- Controller只保一个在途工作和至多一个本轮已完成标记。新增owner入口StartModelFrameWork/FinishModelFrameWork（实现可用同义清晰命名）：Start在当前Tick及窗口输入处理结束后捕获renderer/fx/clock/Doc/generation/revision/order、已接纳View/冻结剔除选择/DNC工作量和真实now，后台只能使用这些CPU输入及逻辑owner，不调用renderer、Host/Win32 UI或GPU。一次逻辑准备轮依次执行原beginHostRound/globalStep/weather及候选clock.advance/完整发布，计时仍取实际now，不预测未来或人为增加步数。
- 仅在Active、已首呈现/完整scope、无加载/错误/待重送、无未完成job、无事件/相机待办/指针手势时启动；沿现最多128条job表判断，不另造预算/历史缓存。nativehost连续拖镜头或picker/inputBarrier期间也不启动预备。已有工作完成前不启动第二个，忙时不重复渲染计数冒新pose，不建可增长frame队列。
- Finish在nativehost进入可能阻塞的ui.pump/文件对话框和GPU目标重建之前解决候选，先取得本轮真实窗口生命周期/尺寸（可移动现HostState bookkeeping，避免在旧尺寸下接纳）。使用实际当前Doc/generation/fx/clock/renderer、revision/order、View/环境/播放版本和已到达工作核是否仍可接纳；过期或需要优先作者/相机工作则abort，不做GPU prepare，不给新目标回填旧结果。
- 候选有效时DNC与Renderer.PrepareModelFrame仍只在宿主owner执行；调用前核真实源，不能绕过Renderer原完整stamp/lease规则。若已经进入DNC/renderer准备，按原语义接纳CPU候选并把真实prepareErr交modelFrameResult，以保同输入重送及驻留增量；不能在GPU准备后因取消把CPU结果反向回滚。只把仍对应当前fx/clock的候选装回Controller，过期错误不污染新Doc，真实当前错误走原block/failFrameGoals。
- Tick正常路径的globalStep→实际作者事件→SetView/维护→新模型准备保持。若本轮已由Finish成功准备且source/相机/环境/播放、队列/未完成job仍一致，可走空闲短路：消费原View/呈现作业/维护机会，不再次globalStep或发布同一逻辑轮；只处理已到达边界，不吞未来事件。该短路中相机出现变化则准备当前view；新到作者事件留下一owner轮，不用旧帧完成新job。新工作或失效时回原同步路径，编辑优先；不能把全部地图事件改为新的异步API。
- 正常加载、打开替换、同Doc恢复、resize/最小化/恢复和关闭必须都有候选解决路径；无runtime/无FX沿原同步行为。nativehost默认实际启用新入口，不加用户开关或环境变量把实现藏在未运行分支。未调用新owner入口的CPU独立Controller仍保持原Tick合同，新增测试必须直接执行真实新路径，不能只沿旧同步测试宣称新路径已验。
- 只允许预览逻辑准备轮与宿主提交重叠，位姿频率不可永久降低，可见入镜仍在当前完整帧前准备。globalStep可已经按真实时刻运行；被拒pose候选不消费参数/随机/pose接纳，下一当前候选按原活前态补到真实时刻。作者Revision/Order、真实完成Present和GPU退休保持，不扩游戏脚本或触发运行时。

根集中CPU预算：新TestEffectsCandidateOwnerCommit、TestControllerModelFrameOverlapLifecycle，覆盖候选ready未接纳、真实接受/拒绝/错误、FIFO次序、旧冻结结果和两备用列、真实resident参数拒绝后不漏进度，以及实际Controller新入口的连续新pose、相机/作者/打开/恢复/暂停/关闭。复用合法R13/R46/R37夹具与现owner/render测试台架，不造新的mock整套引擎。旧父限定TestModelFrameResultOwnerAcknowledgement、TestPRE2ResidentOrdinaryPublicationAndRecovery、TestOrdinaryScalarFrameWorkspace、TestR3ControllerFrameGoalsBindSimulationAndFreshSample、TestR3ControllerModelRecoveryPreservesClockAndWholeTail、TestR2ControllerRecoveryWaitersExitOnFailureSwitchCancelAndClose、TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort。两新父另跑一次race（本批确有新异步读写），必要nativehost纯顺序父一次；旧expected不改，若旧私有调用确与新合同冲突先报根。C仅实施/gofmt/静态编译，集中测试和返修由根负责。

正常build-r48/combined-r48沿指定原图、三类HTTP编辑/历史/暖恢复/审计冷开及计时后RIBB聚焦/五图。根在现临时driver同一before/after State读中增加Effects.PosePublishSerial差值/秒，不增加请求或等待；真实Present FPS与pose率分列，避免重复画旧pose虚报收益。候选接纳新增并发边界使实图为本批必验，GPU算法未变不重复独立pass计时。结果提交后更新profile-r45：原主发布stage指向共用准备核，新增owner确认等待及Finish边界，明确inclusive等待口径变化，不把后台等待当CPU计算或与主线程相加。

实施边界补充：app的Controller持具体*render.Renderer，render现有CPU fakeResources/newRenderer只在包内测试可见。批准C以最小私有owner参数/回调隔离status/scope/cull/Prepare边界，生产捕获真实Renderer，CPU测试只替代GPU边界并运行相同候选/Controller核心；不导出测试API或建立整套fake引擎。CPU结果不证明GPU，最终正常nativehost实图必须真实启用。根另核main.go的BeforeClose实际为server.Close，nativehost.closeAll须在它之前解决候选，避免HTTP handler等FIFO与shutdown相互等待。共用准备核暂定prepareEffectsForScope、等待effectsFrameCandidate.offer、FinishModelFrameWork(allow bool)；已尝试GPU后的确认不可因ctx取消略过，但原modelFrameResult自身检查顺序及同步调用语义不改。

现临时xfsj-cost.py与xfsj-cost-ribbon.py只在原稳态before/after State读取Effects.PosePublishSerial，追加poses/poseFPS，没有新增请求/等待或改变Present/CPU/编辑口径；旧记录没有此项仍如实缺省。已以既有正常r47真实State确认字段，并对两个独立入口做Python语法检查，未为此单开产品。工具改动范围见model-frame-overlap-driver-note.txt。

本批tmp额度3GiB，0.17.52/FW7bcb102/libs14ec/Go1.26及遥测off保持；原图/config/用户文件/旧暂停和所有已拒绝删除目标不动，不push/tag。目标是缩短主要串行路径，收益待实际FPS/pose/编辑分段；若结果有问题先按真实失效路径返修，不通过省略效果或扩大旧测试expected掩盖。

实施/首验记录：C提交3cccd6452a73d604f7c5fd7507f8e2c089930143，九文件819增/20删；额外白名单仅process_runtime.go顶部注释随候选持票等待的真实行为更正。app/nativehost静态编译exit0，原件model-frame-overlap-compile-r0。根model-frame-overlap-cpu-r0九父中八过、Controller生命周期一父失败（包1.075s/exit1/stderr空）；三个失败子项都在prepareDNCFrame报“DNC样本缺少同源运行态”。根核新fixture复用的r46HostPrepared带DNC，却未按真实安装调用newDNCRuntime；已回C补真实初始化，未放松产品错误或测试预期。其余八父含真实PRE2参数候选拒绝/补算/重送及PREM随机事务通过，修后只复验该父再做新两父race，保留首次失败原件。

维护提交说明勘误：331858e的说明“候选确认前关闭HTTP”次序文字不准确；实际合同与产品均要求先解决候选，再关闭HTTP服务，以免handler等待FIFO。

定向闭合：C以e5b86681905150917b4ae93c4be1518803dd288d只补fixture的真实newDNCRuntime初始化，未改产品或预期。根model-frame-overlap-cpu-r1仅复验生命周期一父通过（包0.850s），此前八父不重跑；model-frame-overlap-race-r0新两父首次通过（包2.708s/exit0/stderr空），覆盖真实FIFO、ready后取消接纳、DNC、相机/作业/恢复/暂停/关闭。没有新增全仓/FW/独立GPU套件。三组原件均保source/status/go-env/command/jsonl/stderr/exit，C编译r1另存；编译/CPU/race仍是私有GPU边界替身，真实nativehost由下步实图验证。

根串行合入3cccd64→eb5f002138c47ef39764caaa11e017addd73975e及e5b8668→b0162051b48efde3ea83003248852488f518d1a8，产品及测试九文件共823增/20删。干净新WT已标准Git移除，累计86；保留原分支/提交/验证记录，旧暂停及拒删目标不动。正式构建和正常指标尚待，不用CPU通过宣称重叠已带来实际收益。

正常实图检查点：正式92abf3b5185183e3cdc407070ec66731a0cc93d8（产品eb5f002，夹具b016205），build-r48 ready/exit0/source preserved。combined-r48首次运行全过，三类HTTP编辑/Undo/Redo/暖恢复/保存审计/新PID冷开；3110成员/9927点，仅doo/w3e/wpm变化，无增删/内部修改，前缀/写集及冷开全点一致。返回/冷开各128 Scalar，revision35/1、sample2730/63。两聚焦51模型/159发射器/117Collected/12非空条带/424顶点、WordIndices300/384，目标pose与Frame/Camera版本一致；根看五图未见明显新增失真，限本图机位/动画时刻，不冒像素或严格首Present。五个已记录Render.LastError均空。

正常r47→r48：Present48.603→58.605FPS（1179/20.1178s，增20.58%）；两个窗口pose584/595，各等于同窗Present，总pose率58.605/s，不回填旧记录。CPU26.079→26.784ms/Present（增2.70%），开图8.731→8.476s、保存1.703→1.776s。稳态Private1524.030→1517.385MiB（少6.645），恢复后1722.14→1800.07（多77.93）、峰1782.60→1800.74（多18.14），整体内存改善尚不能成立。GPU16672项，Capacity=Requested438030，live308891/visible6052/draw19，Storage20904120非物理显存。

正常编辑保反向：小笔服务端apply/undo/redo49.75/42.24/54.76→52.50/55.56/45.39ms，客户端155.28/153.98/152.40→142.93/156.81/155.86ms。拖动服务端174.91/82.14/79.85→158.13/76.57/73.90ms，apply作者69.18→84.25反向、作者至Apply51.62→20.61改善、呈现尾53.60→53.27近似；客户端263.27/138.10/157.80→248.25/154.38/170.67ms。矩形服务端209.996/193.073/175.531→232.518/175.876/165.692ms，apply作者130.09→138.56、作者至Apply34.95→42.74、呈现尾44.45→51.21均延长；客户端279.43/303.75/251.37→356.43/282.02/259.66ms。客户端含100ms轮询/请求/状态读取，不全归网络；分段中位不可相加。正常同图/机位、新PID/暖10秒/两10秒窗，无并行编译/测试，单轮不承诺统计显著。原件normal-comparison-r48.json、profile/xfsj-combined-r48、build-r48；正常汇总仅追加一次。先提交再profile，不重复旧组以寻找更好数字。

阶段后profile-r45：源d6bdc07dc1ca03ac2db5044e7a36eabfb9f19693、产品eb5f002，26阶段/30替换四窗首次全过。共享准备核替换原同步wrapper探针，新增offer和Finish；没有新产品开关。1167次Present/20.0276s、pose同1167，含采样58.270FPS/28.304CPUms每Present，正常58.605/26.784仍单列。每Present分配8.813→8.387MiB（少4.83%）、17449→16637次（少4.65%），自然GC17→19/强制0；更高帧率下的分配摊销变化不当作本批消除了某一目录，诊断Private1522.36/Peak1836.74MiB也不代替正常内存。

稳态实际后台startModelFrameWork.func1累计13.15CPU秒，共享prepare12.05、Host.Render4.68、renderer3.80、普通节点worker3.61、标量worker2.08、RIBB2.36（总31.43CPU秒/20.04wall），证实nativehost实际使用重叠。Tick均值16.373→0.023ms主要是工作移出；共享准备均值16.011ms包含offer等待3.745ms，差值约12.267ms只作粗拆，窗口边缘调用数不齐，不能当精确独立核时长。Finish含2333个入口（其中Tick空工作快返），累计14629.647ms/1167Present=12.536ms每帧；与后台wall重叠，不相加。renderer均值3.606→3.618、Capture1.074→1.191、节点1.099→1.278、标量0.576→0.571、附件1.370→1.345、事件0.812→0.814ms。

新诊断小笔/拖动/矩形apply服务端47.55/162.19/229.74ms；矩形相对r44的209.41再次延长，作者136.19→144.12、作者至Apply30.23→36.41、呈现尾42.99→49.22ms。小笔Undo47.43→52.55ms亦反向；拖动作者67.39→74.47、作者至Apply19.08→38.27、尾60.22→49.45，有互反，不以正常拖动改善盖掉诊断。小笔/拖动/矩形PlanMaintenance累计86.740/111.624/133.251→87.601/106.410/143.686ms，app apply27.807/47.141/88.767、renderer22.484/28.196/52.336ms；父子不相加。拖动16 Stamp67.386→73.963ms，整笔82.466→109.163ms。

矩形runAuthor0.30CPU秒、资格0.10（ProjectAuthor仍0.02）、planTerrain0.08；没有新的投影大热点。新矩形窗39次globalStep/36次GPU Prepare，源码明确Finish先等ready才判新工作，prepareEffectsForScope在FIFO入口之后无ctx检查；因此过期预览仍可能完整计算后放弃。计时边缘存在在途调用，不能把差3直接当逐作业精确归因。根据此优先核编辑抢占，暂不再修绑定map等小项；更大GPU化仍须避开CPU作者/随机/层级消费者，不因已重叠就假定能删除这些状态。原件profile-{cum,rect-author,rect-policy,alloc}-r45.txt、profile-comparison-r45.json及profile/xfsj-profile-r45；四窗不含恢复/保存，不能解释全程Private增长。综合目标继续。

## 第四十七批作者投影与普通候选列合同（2026-11-08）

根据r43转向编辑资格和主发布整段：矩形作者0.32CPU秒中资格策略0.11，Record/投影相关作者0.05、全ProjectAuthor0.06秒；稳态prepareOrdinaryNodes分配1.35GB（约14.1%），其并行节点CPU3.22秒，主发布均值12.363ms。投影与分配有包含关系，不按各项相加预报收益。原件profile-projection-r43.txt、profile-alloc-r43.txt保留。GPU不适合替代这批同步作者准入与CPU效果状态所有权；既有GPU粒子/顶点蒙皮保原，不重复已知旧预算。

根否定新增逐点完整Record缓存：Record本身已是直接页读，缓存完整值仍复制同样的正文，还会新增索引/分配。源码nativeAuthor/projectNativeAuthor只映射Words0/1/2及Words3的2/4/0x10/0x40/0x80，从不读special覆盖位0x08；投影真正需要的是请求mask对应位。综合性能第十一批旧合同要求ProjectAuthor必经Record以带special覆盖，是保守限制；现读面证明有效作者结果不依赖它。错误对象携带完整KnownMask，因此未知错误路径仍须反映原Record覆盖后的0x08，不能只看成功值而改变错误正文。Record/Require/EncodeAuthor与完整历史记录不在此次省略范围。

- A新GPT-6.1 Sol/max，WT tmp/wt/perf-native-project-fields，分支codex/perf-native-project-fields。只改internal/war3/water/native_points.go及新增native_projection_test.go。ProjectAuthor保原nil/物理槽越界错误，成功路径借本包不可变页记录的私有指针投影，不复制/外借/写入整记录。specialCoverage只影响运行bit08，不进入作者输出；UnknownError的Slot、Required和完整KnownMask必须与原Record后投影一致，包括实际覆盖代与override，按需补错误元数据，不重跑完整验证或加入缓存/锁/池。
- 私有projectNativeAuthor按请求mask直接形成七字节，仅读取其所需Words0..3/位；未请求位保持0，mask1高两位、mask3无映射位等原零值保持。need数组及第一未知字段错误保持，错误完整KnownMask仍7word；正常不解码其它作者字段，不扫描无需求的法线word。公开ProjectNativeAuthor按值接口保留并委托同一核，nativeAuthor用于其它完整消费者的函数保持。不得放松任何所需已知位、隐去错源/坏读或更改算术。
- A新TestNativeProjectionFieldReads使用合法CompileNativePoints、WithSpecialCoverage与Apply真实路径，声明独立七字节/掩码预期，覆盖部分mask/完整mask、未请求未知位、实际覆盖/override及换代后的未知错误完整元数据、旧页不变和nil/越界。原R14/R15父不改expected；不从got回填或读取旧报告。根water四父：新父、TestR14NativeLow18ORPackedAndKnownDomains、TestR14NativeCOWRecordCopyAndIdentity、TestR15NativeSpecialCoverageAndWorkRecordHistory；组合sceneimport的TestShorePolicyUsesObservedWetCorners和editdoc的TestR14NativeNormalMaintenancePreservesAuthorAndOldRoots。

根确认scalarObjectTable.states只属ProcessRuntime逻辑owner的过程状态；parallelFrameRange结束前join，后续PRE2/RIBB、标量、事件、灯读取候选内容。freezeOrdinaryResults单独冻结结果指针/pose序号列，HTTP/旧Frame不持states数组；作者scalarChanges另克隆并只在成功后安装。节点成功时每一行都从当前live取before并写out（包括延期/无定义），故备用列无需先复制全量live；失败的半写列不能流向后续消费者。

- C复用pre2_preview_app（同第四十四批私有列方向），WT tmp/wt/perf-scalar-frame-workspace，分支codex/perf-scalar-frame-workspace，GPT-6.1 Sol/max。产品只internal/app/{shore_runtime.go,scalar_runtime.go,node_runtime.go,effect_frame.go}，可新增就近scalar_workspace.go；新scalar_frame_workspace_test.go，不改旧expected。effectDocument只持一个私有scalarSpare []scalarObjectState，按实际长度借出，缺容量才分配、缩小时清除尾部指针引用，无全图预热或global pool。
- publishEffectsForScope在prepareOrdinaryNodes前借列并立即保存归还变量/defer；把候选表作为新增私有末参数传入prepareOrdinaryNodes，移除其make。节点全部成功后才继续后续消费者；任何错误在parallel join后归还该候选，活表/旧结果不变。原成功接纳位置把退出使用的旧live列作为spare，安装新表；零状态/新增删除/换源仍取实际冻结index和live行。prepareOrdinaryNodes公开外无调用，根据新私有签名只适配临时profile生成器stage，不改产品埋点。
- 作者scalarChanges/scalarTableFor仍独立分配/封列，不把作者新列冒成可写旧帧；proposed浅副本清scalarSpare如同现objectSpare，借用不跨owner/候选。reframeEffects未创建普通状态候选，不动其scalarSpare；冻结NodePose/ScalarState/hint内部COW及旧publication生命周期完全保持。
- C新TestOrdinaryScalarFrameWorkspace复用真实发布/作者夹具，核连续帧实际双列复用、准备后失败的零接纳/成功重试、旧冻结节点/标量读出保持、重送不推进、作者改属性与成员缩小清尾。不得只测借还helper或预造合法状态；可以私有数组地址/尾部断言，须以实际发布和旧结果为主要证明。根app七父：新父、TestEffectObjectFrameWorkspace、TestR46HostNodeHintAcceptanceAndRecovery、TestR34HostScalarOwnershipAndRecovery、TestR36HostLocalScalarHistory、TestOrdinaryEffectsNodeScopeAndCatchup、TestOrdinaryPreviewCadenceAndVisibleCatchup。

A/C仅实施、gofmt和对应包静态编译，不自行运行产品、调研、归档或派代理。根集中上述13父，无新增线程/共享写，不加race/整仓/GPU；失败打回原实施者，只复验受影响范围。正常build-r47/combined-r47沿原图三类HTTP编辑/历史/恢复/审计冷开和计时后RIBB聚焦/五图，结果提交后profile-r44四窗；不是每个模块各跑完整对照。tmp额度2GiB，原图/config/FW/libs/用户文件/旧暂停及所有被拒绝删除目标保持，版本Go环境沿当前，不push/tag。

实施检查点：A源799ab81660531af64a891e968d5ff12fcfa85700→主线6ef74ef，water两文件167增/30删，新父123行；C源2483ad915437d4ed318d94b0afcc6fc4e4dd29b3→主线ac89ffe，app五文件207增/14删，新父177行。根核A mask→need的逆映射与零位输出、页指针不逃逸/不写、仅错误元数据按真实coverage代/逐槽override补08；私有核返回typed pointer，两公开error包装都明确nil，保无错接口语义。C由调用方持候选，prepareOrdinaryNodes末参数out scalarObjectTable且简化为error返回，所有成功行完整覆盖；原完整接纳位置才换live/spare，失败defer不接纳半写列。根同时核事件仅复制world/冻结node结果、weather副本只消费weather，不扩无实际读者的额外清理口。

根集中13父首次全部通过：A water四父包1.378s、sceneimport岸浪资格一父0.726s、editdoc实际法线维护一父0.380s；C app七父包1.642s。全部exit0/stderr空，原件native-project-fields-cpu-r0.*与scalar-frame-workspace-cpu-r0.*保各自实际WT提交/命令/Go1.26遥测off；不混记为最终主线CPU来源。A新父经Compile/Apply/覆盖、邻槽及本槽override/覆盖换代核固定字段与完整错误；C用真实R46双普通节点/标量和R16条带回调，96ms准备完成后失败、重试复用、连续三帧双列、重送、World/Opacity/成员删除清尾及首帧读者保持。没有race/整仓/GPU重复，最终组合由下次正式实图验证。

两个已合入干净WT均标准Git移除，累计85；各分支和证据保留，旧被拒清理目标不重试。正式build-r47及正常combined-r47尚待，不以复制/分配省略宣称性能结果。

正常组合检查点：正式88fbe8721ddca076cd23e4da232e61365271ea4c、产品ac89ffe，build-r47 ready/exit0/source preserved。combined-r47首次全流程通过：三类HTTP编辑/历史/暖恢复/保存审计/新PID冷开，3110成员/9927点，仅doo/w3e/wpm变化，无增删/内部修改，前缀/写集和冷开全点一致。返回/冷开各128 Scalar，sample2265/46、revision35/1。两聚焦均51模型/159发射器/12非空条带/424顶点，实际pose=Frame pose、Camera相符；根已看五图，未见明显新增失真，记录Render.LastError均空。限本图机位/动画时刻，非像素或严格首Present证明。

正常r46→r47：FPS48.416→48.603（979/20.1429s，增0.38%近似），CPU26.707→26.079ms/Present（少2.35%），开图9.034→8.731s、保存1.753→1.703s。稳态Private1518.525→1524.030MiB（多5.505）、恢复后1699.18→1722.14（多22.96），峰1816.01→1782.60（少33.41）；少一次分配不等于当前heap必然降低，仍须profile确认。GPU常驻16672项、Capacity=Requested438030、live309064/visible6032/draw19，StorageBytes20904120不等物理显存。

小笔apply/undo/redo服务端49.77/47.85/43.72→49.75/42.24/54.76ms，Redo反向；客户端158.72/170.10/155.32→155.28/153.98/152.40ms。拖动服务端146.75/80.86/72.47→174.91/82.14/79.85ms均反向，apply作者74.86→69.18改善，但作者至Apply24.62→51.62、呈现尾47.27→53.60ms；不能以客户端313.39→263.27ms改善掩盖此项。拖动Undo/Redo客户端157.58/137.46→138.10/157.80ms，Redo亦反向。矩形服务端228.64/195.46/175.69→210.00/193.07/175.53ms，apply少8.15%；作者140.27→130.09、作者至Apply38.21→34.95、呈现尾50.16→44.45。矩形客户端266.97/242.72/285.05→279.43/303.75/251.37ms，apply/Undo反向。外部包含100ms轮询/请求/状态读取，分段中位不相加；单图单轮不作显著性/独占因果结论。正常先完整提交，再据profile-r44核分配/计算与等待，不马上重复同组测试。

原件normal-comparison-r47.json、profile/xfsj-combined-r47、build-r47和normal-summary.json。旧清理限制不重试，两新WT已清；综合优化继续。

阶段后profile-r44：来源d1dadb9b2ff8eee5e49765fe4a8f442ed6bba0e7、产品ac89ffe，同24阶段/28替换四窗首次全过。只按实际节点准备新增out末参数/error返回适配一个私有签名，profile-r44-signature.txt记录前后；探针边界、样本上限、运行场景未改。976次Present/20.0053s，含采样48.787FPS/26.159CPUms每Present，不代正常48.603/26.079。分配10.342→8.813MiB/Present（少14.79%），17581→17449次/Present（少0.75%），自然GC19→17、强制0；原prepareOrdinaryNodes状态列1.35GB已退出主要分配，主发布flat1800.60MB与prepareSampleBatch1136.99MB仍在前列。此为稳态分配证据，不解释正常恢复后Private增加。

稳态均值主发布12.363→11.876ms、节点1.211→1.099、标量0.606→0.576、renderer3.695→3.606、Capture1.161→1.074、空闲维护0.582→0.569；附件1.364→1.370略反向，事件0.827→0.812。CPU采样24.47s/20.06wall，主发布9.36、普通节点worker2.75、标量worker1.62、renderer3.19、RIBB发布2.20/Freeze1.32、附件1.36秒；inclusive不相加，帧数/动画时刻和样本粒度限制保留。投影ProjectAuthor累计0.06→0.02CPU秒；矩形作者0.32→0.29，资格0.11→0.09、planTerrain0.10→0.09，岸浪选择0.06→0.06仍同量，不能把整个资格链都记作本批省工。

small/drag/rect的PlanMaintenance仍12/4/3次，累计90.902/116.359/138.805→86.740/111.624/133.251ms；app apply累计28.395/47.464/84.022、renderer20.777/25.696/48.887ms，小笔app/render较上批反向。拖动16 Stamp79.364→67.386ms、整笔103.735→82.466ms（少20.50%）。诊断小笔/拖动/矩形服务端apply46.77/146.69/209.41ms，前44.995/160.649/229.458；小笔略反向。拖动作者79.89→67.39、作者至Apply29.05→19.08，呈现尾51.72→60.22反向；矩形作者150.33→136.19、作者至Apply40.93→30.23、尾38.20→42.99反向。分段中位不相加；这次没有再次出现正常r47的作者至Apply51.62ms，但不能用诊断改写正常174.91ms或宣称已证明仅为波动，不加无新问题的旧组重复。

下一方向从现有r44主发布大头出发，核冻结目录/准备的真实重复及对作者后等待的影响；不再追单个投影/备用列细项，不将GPU总帧时间误写为已有粒子pass计时。原件profile-{cum,rect-author,alloc,projection}-r44.txt、profile-comparison-r44.json、profile/xfsj-profile-r44和profile-r44.{source,status,go-env,command,build-command,signature}记录，四窗无恢复/保存。85个新WT已清，既有删除拒绝与GUI工具故障不重试；阶段范围完成，综合优化目标继续。

## 第四十六批地形页分支直接索引合同（2026-11-08）

根继续使用r42原CPU窗，页路径矩形累计0.14CPU秒，其中维护0.08/0.17（约47%）、作者0.05/0.35；拖动维护0.07/0.17（约41%），稳态pageGet0.72、ScheduleIdle内0.69/1.45秒。这里是地形点/块/作者页/依赖/调度共用的读写段，不只改单次hash算术；inclusive不相加，短窗样本不作精确收益预报。原件profile-{steady,rect,drag}-page-r42.txt。逐块真实Native和blight/marker阶段顺序保持，暂不做whole-build并行；本次通过共用目录表示减少全部消费者成本。GPU上传/读回不能消除这些同步CPU作者/历史消费者，故当前先采用直接寻址。

根核cliff.pageNode使用完整uint32四层8位索引、叶256项，内部map[byte]每次读查三层，写后又扫描256键计算摘要。分支消费者仅state.go、schedule.go私有writer、topology.go fallback；dependencies经同一helper，外部不持可写节点。叶正文/公开State/依赖/维护阶段仍不可变，原私有writer只在自己的epoch写，freeze撤销写权。

- 新A用GPT-6.1 Sol/max，在tmp/wt/perf-cliff-direct-pages及codex/perf-cliff-direct-pages实施。产品白名单internal/war3/cliff/{state.go,schedule.go,topology.go}，可新增就近page_branch.go；新page_branch_test.go，精准适配state_test.go私有branches寻址及topology_reuse_test.go的目录实际字节公式。不得改旧几何/路径/顺序/错误预期，不扩依赖或并发线程。A只实施/gofmt/cliff静态编译，根源审/测试/串行合并/清理；不派调研或二级代理。
- 内部分支改为仅分支节点分配的固定256指针数组加4个uint64存在位（可用私有pageBranch类型），叶不附带大数组。读沿字节直接取子指针，完整uint32域、缺根/缺分支零值保持；不新增合法性/完整性校验或全图预热。已有pageSet/pageSetMany/pageApply/pageInstall及fallback遍历使用同一表示，不同时保map副本。
- 构造/克隆只复制已触及路径的分支数组/叶，未触子树继续共享，分支存在位只在真实子节点加入时设置；本接口没有删除子节点。按存在位升序枚举实际子节点，保原摘要字流“子序号单字节+子键”，叶编码逐项保持；新的节点摘要须与原算法一致。只用现有局部helper，不能扩成全局容器/缓存/对象池框架。
- schedule私有writer首写复制branch，后继同epoch可原地更新自己的branch/leaf；flush仍自底向上，freeze后全部写权失效。原current Stage、前后克隆及错误回滚不写穿；不改原维护Actions/Order/Tick/Scope、真实Native来源、WPM或GPU退休。
- owned/CopiedBytes/allocated按实际新节点、分支数组和叶大小计，删旧map逻辑entry计量，不伪造原小数值；所有节点构造和writer增量计量统一。原纯字段摘要不混成本大小。pageApply仍保同页一次复制及空更新原根语义，不顺带另改更新排序或语义。
- 新精简父TestPageBranchesSparseIdentity用完整槽0/255/256/65536/0x01000000/0xffffffff，值1..6，uint8编码，核固定页键e6944564f2661429b5b62e4e81b865f7801640dc06dfd7e91d4ba1c01e3599ae；该独立预期由根事前按256B叶与升序子字节/键计算，不从got回填、不读归档。核缺中间分支/最高槽、同路径旧根与未触子树、实际目录字节；各写入口/私有epoch的复杂行为沿旧父，不复制台架。
- 根集中cliff八父：新父、TestPageSetManyMatchesSequential、TestR6CliffHeightCOWFailureAndCheckpoint、TestR86ajSchedulePageEpochKeys、TestBindSchedulePathingPageBatchIdentity、TestScheduleWithoutCandidateBudgetPreservesSnapshots、TestR87ScheduleIdleMatchesMaintenance、TestTopologyUnchangedRootsReuse；editdoc两父TestR11TerrainScheduleColdScopeOrderAndPNStages、TestR21MaintenancePathingSaveRecoveryHistoryAndBudget。不新增线程/共享写，不加race或全仓/FW套件。错误回A修因，只复验受改范围。
- 正常build-r46/combined-r46沿指定原图、三类HTTP编辑/历史/恢复/保存审计/新PID冷开及计时后RIBB聚焦，根看五图并记录真实Present FPS/分段编辑/内存；提交正常结果后profile-r43同24阶段28替换四窗。GPU代码不变，沿gpu-r4不重复；旧GUI初始化故障不重试。

tmp额度1GiB，版本0.17.52/FW7bcb102/libs14ec及Go1.26/遥测off/modfile约定保持；原图/config/用户文件/旧暂停和已拒绝删除目标不动，不push/tag。根对研究与已验证来源负责，整批功能由A实施。

实施/定向检查点：A源7c901b7f57d2af7dce1fd4cb30d3fb87b6bd7578→主线787a7aa24ab81544e6b4272a841e512e40163ad2，七文件166增/155删。新分支helper51行、新父67行；pageLeaf/各COW入口和私有writer统一用直接数组，hash/fallback沿四个存在位字按升序遍历。根核clone只复制分支数组、setChild以旧child.owned增量替换、writer在子递归之前取旧计量，freeze仍撤销全部epoch写权。旧测试只适配私有寻址/真实分支字节，几何/错误/阶段断言未改。

根cliff八父首次全过（包0.704s），editdoc两父首次全过（包0.741s），exit0/stderr空。新父固定独立六槽key、缺根/分支、MaxUint32、同页双写实际字节及未触子树、64/128/192高字节的存在位和旧根全部通过；旧父覆盖真实PN/调度、WPM/历史/保存与失败旧快照。原件cliff-direct-pages-cpu-r0.{source,status,go-env,command,jsonl,stderr.log}，保A源及Go1.26实际遥测off；A编译原件cliff-direct-pages-compile-r0。未加race/整仓/GPU/GUI。干净新WT已标准Git移除，累计83；正式实图尚待，不把页查找变化等同编辑或帧率收益。

正常实图检查点：正式52e8012c65d64e67deb1cf5fbed559ebd3ee77f6、产品787a7aa，build-r46 ready/exit0/source preserved。combined-r46首次实际运行全过；三类HTTP编辑/Undo/Redo/暖恢复/保存审计/新PID冷开，3110成员/9927点，仅doo/w3e/wpm改变，无增删/内部修改，前缀/写集和冷开全点一致。返回/冷开各128 Scalar，sample2278/43、revision35/1。两聚焦均51模型/159发射器/12非空条带/424顶点，目标实际pose=Frame pose且相机版本匹配。根看五图及上批两聚焦对照，未见明显新增失真；动画时刻不齐，限本图机位，不作像素或严格首Present证明。已记录四个Render.LastError均空。

正常r45-r1→r46：FPS48.420→48.416（970/20.0346s，近似持平），CPU27.674→26.707ms/Present（少3.49%）；开图10.019→9.034s、保存1.832→1.753s。稳态Private1514.275→1518.525MiB（多4.25），恢复后1666.06→1699.18（多33.12）、峰1761.14→1816.01（多54.87），目录数组的存储取舍和整轮波动均保留，不把CPU减少冒成内存下降。GPU常驻16672项，Capacity=Requested437670、live308677/visible6022/draw19，StorageBytes20891160非物理显存。

小笔apply/undo/redo服务端51.72/52.46/46.20→49.77/47.85/43.72ms，客户端185.67/143.83/150.98→158.72/170.10/155.32ms；Undo/Redo客户端反向。拖动服务端187.25/105.41/96.50→146.75/80.86/72.47ms，apply少21.63%；作者80.54→74.86、作者至Apply39.95→24.62、呈现尾66.76→47.27ms。客户端261.52/142.53/136.98→313.39/157.58/137.46ms均反向，apply外部74.26→166.65ms，包含100ms轮询/请求/状态读取，不能全称网络。矩形服务端257.30/207.21/217.08→228.64/195.46/175.69ms，apply少11.14%，作者158.68→140.27、作者至Apply49.96→38.21、呈现尾48.66→50.16略反向；客户端381.60/289.22/281.30→266.97/242.72/285.05ms，Redo略反向。同图/机位、新PID/暖10秒/两10秒窗，无并行编译测试；单轮不承诺统计显著或独立因果，分段中位不可相加。原件normal-comparison-r46.json、profile/xfsj-combined-r46和build-r46；结果提交后更新profile-r43。

阶段后profile-r43：来源91a6bc60e9706a906ac9f9d9941dac2404216838、产品787a7aa，24阶段/28替换四窗首次全过。945次Present/20.0055s，含采样47.237FPS/27.050CPUms每Present，较r42的48.131/26.375反向；正常48.416FPS和CPU26.707仍单列，不能互相覆盖。分配10.289→10.342MiB/Present、17497→17581次/Present略增（约0.52%/0.48%），自然GC19/强制0保持。诊断Private1523.70/Peak1824.31MiB，不替换正常内存。

空闲maintainTerrain均值1.536→0.582ms（970→946次），ScheduleIdle累计CPU1.45→0.45秒，ChunkSchedule的pageGet0.72→0.04秒；矩形/拖动整个页路径CPU分别0.14→0.02、0.11→0.02秒。新focus同时包含page、clonePageBranch和hashBranch，避免改名漏计；短窗采样粒度限制保留。small/drag/rect的PlanMaintenance次数仍12/4/3，累计182.074→90.902ms（少50.07%）、186.320→116.359（少37.55%）、203.522→138.805（少31.80%）。拖动16 Stamp累计89.948→79.364ms、整笔110.562→103.735。三窗app apply累计27.090/53.662/97.746ms，renderer17.174/30.520/55.837ms，均较前小；不与包含它们的作业/维护时间相加。

诊断服务端小笔/拖动/矩形apply45.00/160.65/229.46ms，作者1.63/79.89/150.33、作者至Apply18.99/29.05/40.93、呈现尾41.85/51.72/38.20ms；小笔分段中位不可相加。稳态主发布12.186→12.363ms、renderer3.606→3.695、Capture1.063→1.161，节点1.182→1.211、标量0.589→0.606、附件1.376→1.364、事件0.815→0.827；主线帧准备未被本批直接改变，不能把空闲worker减时称等量FPS提升。

CPU总25.20s/20.04wall，主发布9.58、普通节点worker3.22、renderer3.43、RIBB发布1.89/Freeze1.21、GC worker1.35秒。矩形runAuthor0.32秒中资格策略0.11（岸浪0.06），planTerrain0.10（含依赖Query0.04），Native差分0.03；页根已不再占主导，下一步优先核完整资格读链及主发布，不重复既有湿角门或source短计数。稳态alloc_space主发布flat1.69GB、ordinaryNodes1.35GB、prepareSampleBatch1.05GB，作为后续所有权/帧准备线索而非仅内存项目；inclusive/flat及CPU/GPU不混加。原件profile-{cum,steady-page,rect-page,drag-page,idle,rect-author,alloc}-r43.txt、profile-comparison-r43.json和profile/xfsj-profile-r43，四窗无恢复/保存，不解释全程峰值。

清理补记：83个新开发WT均已标准Git移除。本轮另尝试删除bin/0.17.52/verification/perf-cliff-direct-pages-compile-r0/{cliff.test.exe,go-work}及perf-cliff-direct-pages-cpu-r0/go-work，自动审批在CreateProcess之前拒绝，仅报blocked by policy，零项删除。已向用户说明，目标与正式程序/验证原件全部保留，不换工具或命令重试；此局部限制不阻止继续产品优化。综合优化目标仍继续。

## 第四十五批可见集查询与过滤合同（2026-11-08）

最新profile-r41中DoodadCullSelection.Contains累计1.37CPU秒（普通节点worker0.99、主发布0.38），filterDoodadDraws另1.18秒，两段是本轮明确的CPU热点。根进一步定位filter行采样：visibility字流写哈希0.45秒保原，PRE2/RIBB两类映射查询0.42/0.22秒才是源分类直接针对的部分，不把整个filter时间当可消除上限。现几何视锥只在scene/View变更时计算，GPU并行视锥不能消除这里的CPU节拍读者和有序过滤，且引入读回；本批复用已冻结资格，不改视锥算法或GPU计算。行证据profile-filter-lines-r41.txt保留。

根核ObjectID为完整uint32 Slot/Generation，validateObject只拒绝Generation0、没有缩小Slot域；同Scene每Slot只有一个有效代。因此不能用Slot最大值直接扩一个巨型数组，也不能丢Generation或借下标冒身份。当前选择仅Contains/Count及renderer内部过滤读者；旧选择不持场景/GPU资源。filter返回map只用于同帧GEOS光接收槽排除，可改成同一个只读选择。当前全hidden列表在分类后无实际消费者，应删掉而不为旧私有测试保无用正文。

- 新B使用GPT-6.1 Sol/max，在`tmp/wt/perf-doodad-selection`实施。生产白名单`internal/render/{doodad_visibility.go,doodad_selection.go,model_scene_workset.go,model_sample.go}`；新`doodad_selection_test.go`，精准适配`model_scene_workset_test.go`原work.hidden私有断言，实际可见/隐藏身份、字流/顺序/失败旧根及混合效果断言保留。B不调研/归档/核查、不派代理，只实施/gofmt/render静态编译。
- DoodadCullSelection改用Slot的4层8位稀疏基数页，叶为256个uint32代次；只有实际隐藏槽经过的页才分配。可用私有类型/文件，不做泛型容器框架、池或可写公共API。查询沿页到叶，缺页/零代槽为false，完整代次相等才true；Count保实际隐藏数量。支持Slot0、跨255/256/65535/65536/高字节边界及MaxUint32，Generation含MaxUint32，nil/零选择仍为空。构造只消费已通过scene准入的唯一有效ID，不增加重复合法性校验。
- 每个scene/View独占新选择树，发布后只读，旧选择/旧帧继续有效，不共享可写页或持objectGPU。仍沿原工作列表一次计算原DoodadDeclaredCullBox/DoodadVisibleInView，不改变DoodadVisibility、HasRootExtent、ShadowOnly、符号尺度/六面规则或visibility摘要字流。对象或View成功变化沿原失效门重建，失败保旧选择。
- 同一构建循环分别冻结hiddenPRE2与hiddenRibbon的ObjectID列表：只在当前row.culled且实际source.asset.PRE2/Ribbon非nil时加入，分别保scene.order相对顺序；零发射器定义也按非nil原消费者资格保留，不另造运行态预测。删除旧全hidden列，原visible/collect/ribbons/hasPRE2语义保持，特别是屏外RIBB仍完整收集。
- filterDoodadDraws按两族各自列表执行原实际model映射/Generation/绑定过滤，原d.visible、particles/ribbons拒绘集合、20/24队列有序压紧、Accepted递减及清尾保持，不回填10000前缀、不扩大到派生模型/独立光源。GEOS和同帧光接收槽改用选择Contains；Count为0时内部仍可返回nil选择，nil Contains对应原nil map读false。完整输入源/代次/快照与GPU lease/退休门不动，不新增缓存生命周期接口。
- 新精简父`TestDoodadCullSparseIDsAndSources`用真实合法冷源/Renderer.Open/View/Apply核稀疏边界、零/错误代查询、旧选择跨视图和同槽新代不变，并以合法plain/PRE2/RIBB/mixed来源核两族列表相对顺序和纯网格排除。可用私有列表断言证实没保无效行，不能只测新helper或复制完整渲染台架。实际三族过滤/灯/队列由已有父覆盖。
- 根集中render六父：新父、TestModelSceneWorksetReuseAndInvalidation、TestR108RendererDoodadDeclaredVisibility、TestR116PRE2FinalDrawQualification、TestR13PRE2ResidentDrawDirectory、TestR16RibbonFrameBundleIdentityAndAtomicity。public Contains/Count接口及app源未改，不重复纯app假选择用例；无新共享写并发，不加race/整仓/FW全套。错误打回B修因，只复验受影响证据。
- 正常build-r45/combined-r45同原图/机位、三类HTTP编辑/历史/恢复/保存审计/新PID冷开及计时后RIBB聚焦，检实际可见画面/效果数量和编辑尾；不额外重复旧正常/GUI/GPU。结果提交后profile-r42同24阶段28替换四窗，按新热点决定下一工作。

本批tmp额度1GiB，固定版本/FW/libs与Go1.26/遥测off/modfile约定；原图/config/用户文件/旧暂停及所有已拒绝删除目标保持，不push/tag。根负责研究/合同/集中验收/串行合并和新WT及时清理。

实施/定向检查点：B源0dc7528aad3789fd7bf11e7f1b87d30f85cc6b1e→主线6f277d3，六文件204增/55删，新选择62行/新父103行。根源审四层页的uint32拆位、叶非零完整代匹配、构造后只读及nil消费；实际分类仍按source定义非nil，双族各自原序，灯接收槽保原DoodadVisibility门。原work.hidden断言只换成当前集合Count/Contains和两族空列，原可见字流/队列/旧根断言保留。

集中六父首次全部通过，包0.539s/exit0/stderr空，原件doodad-selection-cpu-r0.{source,command,jsonl,stderr.log}。新父以四族合法MDL冷开，经SetView/Apply核Slot0/255/256/65535/65536/高字节/MaxUint32与GenMaxUint32、缺页/零/错误代、同槽新代和两个旧视图仍可读；既有父覆盖真实混合/驻留提交、晚门前缀、失败旧根和RIBB帧身份。没有全仓/race/GPU重复，GUI工具故障未重试。干净新WT已标准Git移除，累计82；随后正常结果见下。

正常实图：正式构建源4aeb821856e920b8435fd6968dfdd8813f48f206、产品6f277d3，build-r45 ready/exit0/source preserved。根首次combined-r45命令误写完整SHA目录，CreateProcess返回WinError2，产品未启动/未测量；失败日志与空槽保留，triage.json记录原因。纠正后直接从build-result.json取artifact.path/source.sha，使用新槽combined-r45-r1，首次实际产品运行全过，不覆盖失败或编造原槽通过。

三类HTTP编辑/历史/暖恢复/保存审计/新PID冷开及两次RIBB聚焦全部通过。3110成员/9927点，仅doo/w3e/wpm变化，无增删/内部修改，前缀/写集和冷开全点一致；返回/冷开各128 Scalar，sample2242/35。两次聚焦均51模型/159发射器/12条非空条带/424顶点，目标当前pose/Frame/Camera相符。根已看默认/广角/返回及两聚焦PNG，未见明显新增失真，已记录Render.LastError均空，限本图/机位。

正常combined-r44→r45-r1：实际FPS42.439→48.420（970/20.0329s，增14.09%），CPU30.699→27.674ms/Present（少9.85%）。稳态Private1523.25→1514.275MiB，恢复后1665.70→1666.06近似，峰1817.87→1761.14；开图10.164→10.019s、保存1.870→1.832s。拖动apply/undo/redo服务端233.85/101.73/119.55→187.25/105.41/96.50ms，客户端369.55/165.80/174.29→261.52/142.53/136.98ms；apply作者113.29→80.54、作者至Apply42.47→39.95、呈现尾78.10→66.76。矩形服务端256.12/209.94/229.76→257.30/207.21/217.08ms，客户端347.81/278.20/341.55→381.60/289.22/281.30，apply/Undo客户端反向仍记。小笔服务端57.89/52.32/58.15→51.72/52.46/46.20ms，但客户端140.44/157.41/141.14→185.67/143.83/150.98，外部含100ms轮询/请求/状态读取。单图单轮不承诺统计显著或独占因果，分段中位不可相加；不抹反向项，继续新profile定位。GPU常驻16672项、Capacity=Requested437550、live309029/visible6031/draw19，StorageBytes20886840不等物理显存。

阶段后profile-r42：来源431b3c479f6fa71f782dfb3a5c2c1caea83659c8、产品6f277d3，24阶段/28替换四窗首次全部通过。968次Present/20.1118s，诊断48.131FPS、26.375CPUms/Present，与正常48.420分列。分配10.701→10.289MiB/Present（少3.85%）、18285.39→17497.09次/Present（少4.31%）；自然GC17→19、强制仍0，本次帧数828→968。稳态Private1521.54MiB、Peak1719.66只属诊断，不替换正常内存。

CPU采样25.91秒/20.15wall；Contains1.37→0.06秒，filter1.18→0.63秒，保原字流哈希0.45→0.49秒、PRE2映射0.14、RIBB行无采样不代表零成本。稳态均值主发布14.107→12.186ms、节点1.478→1.182、标量0.679→0.589、附件1.456→1.376、事件0.877→0.815、renderer4.585→3.606、Capture1.312→1.063。主发布9.94CPU秒、节点worker2.34、标量worker1.43、RIBB发布2.05/Freeze1.28、renderer3.22、GC worker1.59、ScheduleIdle1.45仍是线索；不同帧数的累计采样及inclusive不可相加或直接归因。

small/drag/rect诊断服务端apply62.20/186.35/258.05ms，作者2.09/90.47/164.32、作者至Apply20.89/24.09/36.12、呈现尾43.98/71.79/57.61，分段小笔中位不相加。PlanMaintenance分别12/4/3次，累计182.074/186.320/203.522ms，上批190.358/200.637/219.795；拖动16 Stamp累计89.948ms、整笔110.562ms，矩形app apply累计102.844/renderer61.798ms（6次）。既有四窗CPU进一步展开：矩形runAuthor0.35秒、moveHistory0.20、ApplyTerrainGlobal0.15、维护0.17；拖动维护0.17秒，其中拓扑0.13秒，均有包含关系。下一阶段先核这些编辑整段的实际所有权与重复工作，同时保主发布大头备选；不重复第三十九/四十二批已做的WPM并行和拓扑资格根复用。无新产品写入授权。

原件profile-overlay-r42、profile/xfsj-profile-r42、profile-comparison-r42.json、profile-{cum,cull-lines,rect-cum,drag-cum}-r42.txt。四窗不含恢复/保存，不能解释全流程峰值。GPU未改沿gpu-r4，无新GPU/全仓/race/GUI重复。阶段范围完成，综合优化目标继续。

后续只读拆解仍使用r42原件，没有重跑产品：矩形runAuthor累计0.35CPU秒，planTerrain0.12、checkPoliciesTerrain0.10、nativeDelta/NativePointView.Changes0.06、planTerrainGlobal0.05；这些有包含关系。资格格内Project0.03、checkShoreSelection0.06；第三十批湿角早退保留，ShoreCellRead的Native路径直接消费GroundView.Native，单纯缓存外部7B回调不能省这一段，暂不派这种无实际作用的改动。Native Changes按实际COW页读两遍（计数/输出），属于后续可组合项，不能仅凭0.06秒独占作者链就称大瓶颈。

维护拓扑累计0.09CPU秒（矩形维护内），仍逐块按前一Native根构造、freezeStage向blight/marker消费者发布；不能直接并行整个build循环而丢中间可见顺序。pageApply与字段投影成本分散，下一步优先评估能保实际阶段结果的整批维护方式，不先改单个map/算术。其WPM前置批并行和第四十二批无变化根复用已在位，不重复实现。此路径最终由CPU作者/历史/保存立即消费，GPU方案须包括上传/读回与原阶段消费者，不能只按核内公式并行估收益。

主发布备选累计9.94CPU秒；其中RIBB发布2.05、附件1.34、PRE2参数0.96、延期0.83、scalarFrameWork0.87（内含附件预算0.33）、事件0.80。普通预算已经按冻结source短计数，不重新包装成未实现的冷关联优化；逐项小优化暂缓。原件补充profile-{rect-author,rect-schedule,edit-lines,drag-stroke,publish-cum,publish-lines,topology-lines}-r42.txt，源码读面为terrain_policy/topology_policy、water/native_points_cow、cliff/schedule/topology及app/effect_frame/scalar_runtime/ribbon_runtime。下一产品合同仍未选定，这些只读结论不算实现或性能承诺。

## 第四十四批大块候选复制优化合同（2026-11-08）

最新profile-r40主发布13.869ms/9.53CPU秒；alloc_space稳态WarmClone直接2.08GB、effectObjectTable.clone直接2.04GB合33.12%。行采样定位WarmClone的模型头628.82MB、发射器头1.10GB、两指针列368.56MB；membership目录274.10MB和原型map3.51MB不在本轮施工。普通GPU驻留发射器16672条不进CPU全局Step，隐藏延期不写CPU标记，多数头无需每轮复制。本轮缩减CPU所有权数据，不把身份目录搬上GPU又读回，不改GPU计算/排序/读回。

根确认两种寿命：PRE2System公开WarmClone允许源根/兄弟/后继继续使用，须保分支隔离；effectObjectTable是ProcessRuntime私有过程列，只被同步节点/标量/附件/PREM/RIBB准备读取，ModelPublications、ribbonPlaybackReadout、NodePoses/ScalarResults和粒子快照均另冻结果。普通节点并行读在准备完成时汇合，renderer/HTTP/GPU flight不持该过程列。作者proposed副本只同步构造附件，不保帧缓冲。可回收退出owner使用的私有列，不能回收旧冻结结果。

- A新GPT-6.1 Sol/max，`tmp/wt/perf-pre2-head-cow`。生产白名单`internal/war3/mdx/{pre2_runtime.go,pre2_model_index.go,pre2_heads.go,pre2_sample.go,pre2_publication.go,pre2_resident.go,pre2_preview.go}`；新`pre2_head_cow_test.go`，精准适配`pre2_cow_r113_test.go`与`pre2_model_index_test.go`中“WarmClone立刻拥有不同头指针”的旧实现断言；源/兄弟/快照/池隔离和完整身份断言保留。其他旧测试有冲突先报根，不自行删。
- WarmClone保独立模型/发射器指针列与原共享身份索引，取消全量头正文复制。已有头标共享，真实写前在本系统首写分离；共享位同样约束真实源根及BeginStep预算临时浅拷贝。新头可按128项独占块分配，源根保未用后缀，克隆不继承游标；已外借头不回收复写，不引入global pool、世代计数或公共API。发射器stateShared与原参数/粒子池COW保持；分离头不提前复制参数/池，不把共享位写入摘要。
- 可写入口覆盖CPU Step active/retired、DeferModelUpdate、参数发布、真实RIBB单node回调、EnableResidentInstance、RetireInstance/retireEmitter。Snapshot/Cost/预报价只读，不为读取拆头。Step退休循环先取当前可写头，再步进并判断live，避免检查旧指针；删除只换指针并同步索引。原源域、预算拒绝次序、标记、随机与membership顺序不变，原型身份/EmitterID目录只读规则保持。
- A新父`TestPRE2WarmCloneSparseHeads`走真实公开构造/BeginStep/WarmClone/发布/延期/驻留/退休，核未写共享、只拆实际写目标、源/兄弟/再克隆交错写及128槽后继块、旧快照不变。根十父：新父、TestR113PRE2WarmCloneFirstWriteIsolation、TestR113PRE2WarmCloneGrowthBudgetAndRetirement、TestR86anPRE2WarmCloneImmutableDirectories、TestPRE2ModelIndexSharedMutation、TestPRE2EmitterIndexSharedMutation、TestPRE2SparseStateWrites、TestPRE2ResidentPublication、TestPRE2DeferredModelUpdateAndCatchup、TestR16RibbonMixedPublicationSharesPoseAndInterleavedPRE2。
- C复用pre2_preview_app（GPT-6.1 Sol/max），`tmp/wt/perf-effect-object-workspace`。白名单`internal/app/{effect_objects.go,shore_runtime.go,effect_frame.go,scalar_runtime.go,effect_object_workspace_test.go}`。effectDocument保存一个owner私有spare列；新帧/重封借spare按当前长度复制已接纳列，候选成功前不写活列。成功时原活列转spare、候选成为活列；失败保活列/旧bundle，候选缓冲归spare供下次完整覆盖。借出时移走document槽，沿原单owner同步生命周期，不加线程/锁/池/额外准入门。容量不足按实际长度分配，缩小清不使用尾引用，不逐代积留尺寸。
- 作者stableEffectObjects和真实成员/来源变化保原独立clone/freeze及接纳；不能将仍在使用的作者列当spare。私有过程列只在owner本次同步操作内借读；长期承诺是独立冻结publication/粒子/节点/标量结果，不是该过程列地址。C新父`TestEffectObjectFrameWorkspace`用真实混合普通源连续超过三帧触发实际复用，核当前时钟/结果推进、首次冻结结果保留、失败不改活对象、重送不推进、后继仍能复用，作者改值/成员变化不交叉写。私有地址只证明命中复用，主要断言用真实模型与冻结结果。
- 根C七父：新父、TestEffectMaintenanceStableLifecycle、TestRibbonPreviewCadenceAndCatchup、TestPRE2OffscreenCadenceAndVisibleCatchup、TestR16ControllerRibbonPostorderTickAndMixedPublication、TestR16ControllerRibbonPauseHiddenFailureAndFrozenBundle、TestR16ControllerRibbonCrossDocOwnersAndWarmRecovery；组合render只TestR16RibbonFrameBundleIdentityAndAtomicity。A/C只实施/gofmt/静态编译，根源审并集中定向；无新增并发，不加race/整仓/FW全套，错误打回实施者后只复验受影响集合。
- 正常build-r44/combined-r44沿同图/机位、三类HTTP编辑/历史/暖恢复/保存审计/新PID冷开及计时后RIBB聚焦，不另重跑最短相机或旧正常组。编辑服务端/作者至呈现优先，实际Present FPS、CPU每帧、加载/保存和内存共同衡量；正常结果提交后profile-r41同24阶段28替换四窗，再定下一热点。

本批tmp额度2GiB，固定版本/FW/libs、显式Go1.26/遥测off/临时modfile保持。新WT串行合入后及时标准Git清理；原图/config/用户文件/旧暂停及已拒绝删除目标不触碰，不push/tag。根不代写产品，两实施者不承担调研/归档/核查。

实施前测试适配补充：根核A报告的四处真实寿命冲突，扩`pre2_sparse_state_test.go`、`pre2_preview_test.go`、`pre2_pool_test.go`、`pre2_snapshot_test.go`。前者在first再次WarmClone后的Step须读取first当前头并保旧头未改；延期的整头相等只更新新增私有headShared=false预期；后两父原直接detachPool再改缓存头，改为先取当前系统可写头。原实际池/live/free、年龄/随机、完整和render摘要及兄弟隔离断言全保。根增加TestPRE2SlotDirectoryLegacySequence与TestPRE2SnapshotRenderDigestScope，A预算共12父，C7父不变；尚未运行，不能记作产品失败。

实现与集中检查点：A源8620904→主线5d2ee61（13文件269增/36删），C源65a3614→主线0e48859（5文件199增/3删）；新父分别175/170行。根源审小头所有实际写入口、空闲块与源/兄弟分支，确认Step退休判断取分离后的当前头；C在原完整成功接纳处换活列，defer归还候选/旧活列，旧冻结读者不借过程列。

A首轮pre2-head-cow-cpu-r0源8620904，11/12父通过、包0.236s/exit1；唯一失败是pre2_index_test.go:55仍要求克隆后未写发射器头地址不同，根核后交A精准适配该私有断言并保独立指针列、真实退休/排序/快照/新插入断言。修复源19babef→主线d899888，只改此测试文件7增/2删；r1仅该父0.237s通过，其余11父按未变产品/测试保原证据，不回填首轮通过。新父公开路径已核三分支/再克隆、128槽换块、驻留与CPU延期、真实退休尾和旧冻结内容。

C与A组合源082b144（C65a3614+A8620904）七父0.723s、render身份一父0.577s首次全过/exit0/stderr空；A后续仅pre2_index_test.go断言适配，不影响此组合产品或选中的app/render输入。C新父连续三帧实际交换同两片底层列；第二个RIBB回调失败时第一个候选已写但活列/bundle/system/随机保留，候选归还后再发布/不步进重送、作者World/Opacity及删除成员/尾清、首帧全部冻结结果保持。

集中用Go1.26、遥测off、GOMEMLIMIT=2GiB、go test -json -count=1 -timeout=3m及合同精确父集合；原件pre2-head-cow-cpu-r{0,1}与effect-object-workspace-cpu-r0的source/jsonl/stderr/command保留。无race/全套/GPU重复。两干净新WT已标准Git移除，累计81；产品完整源0e48859，正式实图与收益仍待下一步。

正式正常实图（2026-11-08）：构建源c064c98559f5eb26d6cf0e30f4e4932d3d521d14、产品0e48859，build-r44 ready/exit0/source preserved。combined-r44首次全过三类编辑/Undo/Redo/暖恢复/SaveAs审计/新PID冷开及两次RIBB聚焦。9927点、3110成员，仅doo/w3e/wpm变化，无增删/内部修改，前缀/写集完整、冷开全点相同；返回/冷开各128 Scalar，sample1991/46、revision35/1。聚焦均51模型/159发射器/12条非空条带/424顶点，真实pose与Frame/Camera相符；根已看默认/广角/返回及两聚焦PNG，未见明显新增失真，宿主/渲染LastError空。

combined-r43→r44：实际FPS43.450→42.439（850/20.0287s，低2.33%），CPU31.089→30.699ms/Present；稳态Private1496.90→1523.25MiB，恢复后1638.52→1665.70、峰1717.11→1817.87。开图9.855→10.164s、保存2.560→1.870s。小笔apply/undo/redo服务端79.74/65.02/64.34→57.89/52.32/58.15ms，拖动277.55/186.89/257.77→233.85/101.73/119.55ms，矩形305.00/544.31/364.60→256.12/209.94/229.76ms；拖动apply客户端344.25→369.55ms反向、其作者109.89→113.29ms，其余服务器到呈现差额多缩短。上轮完整组曾明显偏慢，已验短对照为拖动172.09/矩形242.55ms，不能把本次完整组差额全归本批收益，也不能混用场景。无重复正常/GPU/短对照；先新profile，保所有正反向记录。常驻GPU16672项、Capacity=Requested437850、live308767/visible6011/draw19，StorageBytes20897640不等物理显存。

阶段后profile-r41（源f47552cd7962d72c0151dcf103833128693f7442、产品0e48859、24阶段28替换）四窗首次全过。诊断828帧/20.109s=41.175FPS、32.646CPUms/帧，正常仍42.439/30.699。MemStats每Present分配14.8658→10.7011MiB（少28.02%），malloc18144→18285（多0.78%），自然GC25→17/0强制。alloc_space中WarmClone直接2.08GB→368.97MB，头写分配归各takePRE2WriteSlot；对象热帧整列clone分配已消失，实际总量净降，不把移动到首写helper的分配遗漏。常驻内存未下降，不能用分配下降冒常驻占用下降。

时间没有同步下降：主发布13.869→14.107ms，Tick19.387→19.702，节点1.564→1.478、标量0.658→0.679、renderer4.463→4.585、Capture1.240→1.312ms。CPU采样总25.82s/20.12wall，主发布仍9.50CPU秒，node/scalar worker3.54/1.56、renderer3.61；RIBB发布1.76、Freeze1.09，均不可与inclusive父相加。小笔Stamp4.191→3.886ms、整笔6.137→4.992；16拖动Stamp87.236→96.434、整笔128.164→128.221；拖动维护196.875→200.637、矩形222.161→219.795ms。诊断apply服务端小笔62.61→67.68、拖动204.60→232.07、矩形292.62→269.74ms，方向仍混合；不重复堆测同点，不以一次CPU/分配指标宣称综合优异。

下一方向已从分配转到可见集热路径：新采样Contains累计1.37CPU秒，其中普通节点worker0.99、主发布0.38；filterDoodadDraws另1.18秒。根源审发现Contains每次哈希ObjectID，filter每帧遍历所有hidden对象并分别查PRE2/RIBB映射，即使某源根本没有该效果。现几何视锥已在scene/View变更时冻结，当前热点是CPU集合查询和有序过滤，GPU计算视锥后仍需CPU节拍读回，不能机械迁移这部分。下一合同先核完整ObjectID/代次域和源分类，复用已有冻结资格，保持独立光源/派生与队列顺序；本次尚不授权实现。原件profile-comparison-r41、profile-{cum,publish-cum,cull-cum,alloc}-r41及四窗保留。

## 用户追加的选图与左键拖拽修复（2026-11-08）

用户明确“左上角文件→打开地图看不到w3x”。根核当前chooseMap已经使用W版原生对话框及`*.w3x;*.w3m`过滤器；实际menuOpen在GameDir为空时先调用chooseClient，后者只列war3.mpq，地图选择尚未发生。改为先走原地图选择，再在确有路径且GameDir为空时选择客户端；取消任一选择均不提交打开命令，已有脏文档确认与错误处理沿原语义。保留独立“选择魔兽客户端…”入口，不新增格式解析或扩展名校验，不读写config.json。

左键环绕输入来自宿主ScreenPosition差分，现Navigate对yaw/pitch都加正位移；依用户要求两轴改为减对应差分，使左键拖拽反向控制当前轨道相机。右/中键平移、滚轮、角度限制、零输入去重和相机版本规则保持。该明确GUI修复不扩地形编辑GUI，编辑验收仍HTTP/MCP。

新C代理GPT-6.1 Sol/max在`tmp/wt/fix-map-dialog-orbit`具体实施，基线b9e4b0c（RIBB性能验收仍待修）；白名单仅`internal/nativehost/ui_windows.go`及`internal/app/{camera.go,navigation_test.go}`。不引入对话框测试抽象；新精简方向父覆盖实际Navigate的独立水平/垂直方向及目标和半径保持。只gofmt/静态编译，根源审并集中执行新父及已有IdleDoesNotPublishCamera、CameraSameValueDoesNotConsumeRevision、RealMovementStillPublishes三个父，随后实际Windows菜单/选图及左键方向检查。GUI定向与RIBB正常性能证据分列，不因菜单修复重测GPU/保存矩阵。新WT合入后及时标准Git移除；tmp额度512MiB，其他固定环境与禁做项沿主计划。

实施/CPU检查点：源0b4856a→主线2dea1a6，三文件46增/14删；根逐项源审菜单取消/脏确认和两轴改号。app/nativehost静态编译通过。CPU-r0因PowerShell未引用`-test.v`而传成错误flag，exit2未运行断言；保失败原件，引用参数后的CPU-r1四父全部通过/exit0。没有产品断言失败或全套/race扩展，GUI待正式合并构建。干净新WT标准Git移除，累计78。

GUI自动化限制：根按computer-use技能尝试初始化`@oai/sky`，node_repl在任何窗口操作前报`failed to write kernel assets: 系统找不到指定的路径。(os error 3)`；重置后同错。现有cua_repl入口也同错，未取得任何窗口/鼠标状态。没有用源码/CPU通过冒实际GUI通过，也不另造Win32自动化框架。正式程序的HTTP开图/相机往返仍继续，实际文件框与鼠标方向需要后续可用窗口环境复核。

## 第四十三批普通RIBB屏外预览合同（2026-11-08）

根据profile-r39主发布13.653ms/帧、RIBB发布2.09CPU秒（主发布9.57中的约22%）选择该完整路径。r7源69fb331、产品35e2f74，一次开图后scene1/token3/submission3/device1首过退出，未跑性能组。普通RIBB7源/35实例/1496节点槽全部隐藏，其中无实际灯光/可视EVTS/已解析附件/PREM模型的3源25实例为1052节点槽（70.32%）、85发射器，全部有PRE2、非零Opacity、Game节点域；12个79节点实例最短LifeSpan0.4s，另13个8节点实例0.5s。其余10个普通实例有灯光、事件或附件，保持原逐帧；岸浪/派生RIBB也保持。原件ribbon-preview-census-r7/{source,census,result,summary}.json、overlay/辅助源/构建启动命令及Go环境保留，冷计数不是收益比例。

用户已允许屏外降频和入镜前补算，本批扩到这些实际无额外CPU读者的RIBB，放宽原只限非RIBB的批次范围。渲染器当前按对象剔除同时门控其RIBB提交，故沿同次实际culled结果选更新范围。GPU迁移仍可另评估，但该成本包含CPU节点/PRE2回调和帧摘要；先取消屏外高频整段工作，不仅压一处hash写入。VisualKey仍为原字流，Frame Digest和state digest继续反映当前完整帧，不删来源/代次/快照接纳门。

- A复用node_reframe_check（GPT-6.1 Sol/max），新tmp/wt/perf-ribbon-preview-core。白名单`internal/war3/mdx/{model_publication.go,ribbon_runtime.go,model_publication_reuse_test.go}`。把现rehash的视觉正文与帧头两段必要地分开，完整rehash仍执行两段、字流/算法/字段顺序不变。Freeze只有本候选没有成功Publish（calls==0）且已有publication时保已有VisualKey；新publication/实际Publish仍重算视觉。每次Freeze仍更新原当前头、必要NodePose.Reframe、ClockDigest、Frame Digest和state.hash；SetPlayback/AdvanceAnimation不改实际旧视觉正文，不能把控制器时钟当新visual取样。旧根/旧publication不可写；不新增缓存字段/池/线程或改public API。
- A新精简父`TestRibbonFreezeReusesVisualBody`覆盖合法真实Game混合源的实际Publish后无pose冻结、控制时钟变化但视觉保持、下一次实际Publish刷新、旧结果保持及冷首次Freeze；帧摘要按原完整重算路径对照，另外核独立时间/矩阵/身份值，不从got回填预期。不复制大夹具。根一次A五父：新父、TestR16RibbonControllerIntegerSequencePauseAndClone、TestR16RibbonPublicationMutualLoopsPostorderAndTicks、TestR16RibbonMixedPublicationSharesPoseAndInterleavedPRE2、TestR16RibbonRuntimeCloneAbortAndWarmRoots。
- C复用pre2_preview_app（GPT-6.1 Sol/max），新tmp/wt/perf-ribbon-preview-app。白名单`internal/app/{node_runtime.go,effect_frame.go,ribbon_preview.go,ribbon_preview_test.go,ordinary_preview_test.go}`。冻结ordinaryResultSource增加仅源级的RIBB节拍：Game普通Ribbon且有node、无Lights、无实际EventResources、AttachmentModels/PREMModels均空才合格。间隔为所有正LifeSpan一半的毫秒下取整，最少1、最多250；没有正寿命的空活条带按250。冷取定义即可，不能逐帧复制Emitter目录。非RIBB原250ms/16相位完全保持，共用必要的带interval桶计算可允许，不能改原相位字流。
- 普通RIBB沿同次culled与16相位判断。首次/无实际publication、可见或nil cull、暂停/挂起、原World/Opacity的previewDirty、锚或GlobalRevision改变，以及Speed/Paused控制变化均立即真实Publish。保原来源验证；原d.scalarObjects中的作者dirty可读取，不能取已被prepareOrdinaryNodes清掉的候选dirty。合格隐藏且同桶时沿原plan.publish(...false)只重封，不AdvanceAnimation/Publish/读RibbonTick；有PRE2者调用现DeferModelUpdate，阻止全局fallback推进。只在真正发布后记录原effectModel.previousMS为实际absolute毫秒，RIBB原未使用此值；不新建大实例列或改派生的时间字段。
- 无pose时标记对应ordinaryStates候选deferred，使标量/节点保原实际Time/Camera/LastPoseStamp/hint及结果，冻结视图仍报告当前Frame；入镜/到期按当前真实动画时钟一次Publish，已有RIBB环按实际累计tick推进，PRE2沿原共同回调。间隔不超过正寿命一半，不能按固定250ms反复清掉短寿命环；慢帧/长停顿沿原寿命重置语义。失败重送不再推进、同Doc暖恢复保原时钟/环/随机与未变正文，真实可见首帧不得沿用屏外旧姿态。未合格普通与全部岸浪/派生路径不改。
- C新精简父`TestRibbonPreviewCadenceAndCatchup`复用现真实混合夹具，核首次/同桶延期/按寿命错峰/到期/入镜、PRE2 fallback不额外推进、World/Opacity/seek/global/speed/pause强制更新、失败重送/旧帧与同Doc暖态。参数和实际回调数、矩阵/时间/环结果作为断言，避免仅测helper。旧ordinary_preview_test的mixed短间隔“必须逐帧”分支与新合同冲突：根授权仅该分支改成延期及入镜补全，plain/plain_pre2原断言保留。Lights/事件/附件资格拒绝可作精简源级断言，不重造旧全链矩阵。
- 根C六父：新父、TestOrdinaryPreviewCadenceAndVisibleCatchup、TestR16ControllerRibbonPostorderTickAndMixedPublication、TestR16ControllerRibbonPauseHiddenFailureAndFrozenBundle、TestR16ControllerRibbonCrossDocOwnersAndWarmRecovery、TestPRE2OffscreenCadenceAndVisibleCatchup；组合render只TestR16RibbonFrameBundleIdentityAndAtomicity。无新并发/共享写，不加race或整仓/FW全套；源审/错误修复后只复验受改集合。
- 根除原正常组外补一个实际RIBB机位：旧正式65d40d2与新正式各一次聚焦r7的合法实例1482/1附近（最终World由同图来源确定），用HTTP相机/新帧/PNG与RIBB接纳和Scalar观察核入镜；旧组不重复FPS或编辑/保存测量，新机位放正常计时段之外。基线图及元数据在版本化acceptance目录，工具沿现common.launch/look/shot/stop。build-r42/combined-r42其余同原图/机位/三类编辑/历史/恢复/保存审计/新PID冷开，正常先提交，再profile-r40原24阶段28替换四窗；GPU代码未改不重复gpu-r4。

根负责调研/合同/源审/集中测试/串行合并/新WT清理，A/C只实施与gofmt/静态编译，不另派代理。本批tmp额度2GiB，固定0.17.52/FW7bcb102/libs14ec、Go1.26/遥测off/临时modfile；原图/config/用户文件/旧暂停及已拒绝清理目标保持，不push/tag。已有临时编译产物删除拒绝不重试。

A检查点（2026-11-08）：源c015939c475b882d95374a16c4d3921d97ba85e3→主线7e8d2f9，三个白名单文件135增/2删，新父119行。根源审两段SHA字流及Freeze冷/有pose分支；新父以真实Game混合PRE2/RIBB走125ms发布、控制器400/500ms调整后的无pose、再到600ms实际发布，并独立核World、GLBS、帧/实际pose头及旧根。五父首次全过0.217s、exit0/stderr空，原件ribbon-preview-core-cpu-r0.*。无race/全套/产品预跑。干净新A WT已标准Git移除，累计76；C仍待组合验证。

实际RIBB机位基线：旧正式65d40d2的ribbon-focus-r0首次失败，原因是r7的World为渲染Y-up、HTTP相机用War3 Z-up，工具直接使用平移列作Target使镜头朝错误方向；该轮不作产品失败/视觉通过，run.log、result和错误PNG及triage保留。根依shore_runtime.go的换轴规则修Target为[-19482.87,-21857.465,100]，同源ribbon-focus-r1首次修后通过。入镜后的捕获和约1秒后捕获均为51模型/159发射器/12 Accepted、12 NonEmptyStrips、12 LayerRuns、424顶点；目标1482/1实际Scalar的LogicalPoseSerial等于当前Frame.PosePublishSerial，CameraRevision匹配。根已看两PNG，实际条带可见；这不是FPS/像素或严格首个Present证明。原件tmp/perf-20261107/ribbon-focus-r{0,1}，PNG在bin/0.17.52/acceptance/perf-20261108-ribbon-focus-r{0,1}。新组用xfsj-cost-ribbon.py在原正常计时及返回查询之后调用同一ribbon_focus.py，其他原正常与profile脚本不改，不重测旧正常组。

C及组合检查点（2026-11-08）：C源0138fc51e4c6cb8d8338921fac4b9f785bf65c0d，带真实A提交后组合ab1fa71；根源审五白名单（333增/26删），源级Game资格由现gameNodeDefinition保证，冷读取实际编译后寿命。现编译器已将有效环寿命夹至至少0.25s，故本图200/250ms、精简短寿命夹具125ms，未改变编译器寿命规则。每帧从上次成功bundle的原float64 speed/bool pause判控制变化，作者dirty取原值列；延期标记与PRE2 Defer均在同私有候选，失败不写原根。

组合CPU首过：C六父包0.824s，render身份/原子性一父0.481s，exit0/stderr空，原件ribbon-preview-app-cpu-r0.*。新父用真实3-RIBB+PRE2+BONE源，核每帧宿主DWORD与实际条带回调、槽8在63ms/槽0在125ms到期、真实环序/点对和活粒子年龄、165ms入镜累计40ms；World/Opacity/seek/global/speed/pause/resume同桶强制，失败重送/暖态保环、时钟、随机和旧结果。旧mixed分支已按授权改延期/41ms入镜，plain/plain_pre2断言原样。没有race/全套/GPU重复。

C已合入主线218bbb3，新C WT标准Git移除，累计77；本批产品完整源218bbb3。当前仅定向与旧正式聚焦通过，正式新图/保存冷开及收益仍待build-r42/combined-r42，不把冷合格节点比例当FPS增幅。

正常组首次失败（2026-11-08）：正式构建b9e4b0c、产品218bbb3，build-r42 ready/exit0/source preserved。combined-r42完成稳态计时、三类编辑与历史、保存及审计、暖恢复和wide.png；在xfsj-cost-ribbon.py:192把广角返回初始Camera时，Client.settled等待180s后失败。原等待器仅保留不满足谓词时的null，没有现场详细状态，故目前不能断言RIBB或相机产品原因。result.json的ok=false与console原件冻结，不列完整正常通过，也不将未跑的RIBB聚焦/新PID冷开回填为通过。下一次仅复现开图/暖恢复/广角返回并记录各谓词与实际错误；先定位再修，不原样重跑完整计时组。

返回机位已定位：同正式源return-camera-r0仅开图→广角→返回即失败，实际TerrainScope.ScopePending=false/Desired=Accepted，但LastPresented停在Camera2而当前3；model-sample返回共享ErrTerrainScopePending使TerrainView持续Pending。旧正式65d40d2的return-camera-baseline-r1通过普通/暖恢复/矩形编辑再恢复三组往返。根仅在ribbonInput的相机拒绝处加诊断文字的一源构建映射后，return-camera-diag-r0记录model1398/gen1、LastPoseCamera2/current3、culled=true。原因是工作列表仍完整收集屏外RIBB，读其相机依赖；降频候选已成功逻辑发布而renderer拒绝，后续按原失败重送保同旧姿态，故不能等节拍自然恢复。不是地形维护未完成，也不能放松renderer身份门或反复推进失败候选。

C修复合同：复用pre2_preview_app，新`tmp/wt/perf-ribbon-preview-camera`；仅`internal/app/{effect_frame.go,ribbon_preview_test.go}`。合格普通RIBB的延期增加已有publication最后实际姿态CameraRevision等于当前View.Revision的条件，相机变更时先真实Publish再允许同机位节拍延期；同一正式View身份保证相机正文相同，不加冗余矩阵比较。保屏外完整收集、全部renderer来源/相机/代次门与失败重送语义，不扩大成删收集或改统计。新增断言放已有精简父：隐藏同桶改相机也更新两实例、LastPoseStamp与实际Camera为当前、下一同相机短步再次延期；原165ms入镜带相机变更时按新规则两个实例实际更新。根只复验该新父、普通预览父及原render RIBB身份父；修后同一最短往返三组及完整正常组/RIBB聚焦闭合，成功提交后profile-r40。诊断EXE不作性能来源。

实施前旧父适配：根核ordinary_preview_test.go的40ms之前原先所有kind都改变相机，再要求mixed延期，已与新增相机强制规则冲突。精准扩此文件白名单，把该两行相机变化仅留plain/plain_pre2；mixed40ms继续核同机位延期，41ms仍改相机并核入镜，专用RIBB父补隐藏相机变化断言。不删除实际失败断言、不改另两分支。

相机修复检查点：C源0d288f7→主线b5306b3，三文件29增/5删。根源审确认prepareOrdinaryNodes每轮先清deferred，原资格不成立不会残留延期；真实publication非nil且原其它条件成立时才读取一次Info并核实际LastPoseStamp相机版本。新父在173ms两隐藏实例同桶换相机、核实际Camera/LastPoseStamp，174ms同机位再次延期；165ms可见与仍隐藏者均更新，原粒子年龄/环与控制断言保留。定向app两父包1.178s、render一父0.475s首次全过/exit0/stderr空，无全套/race/GPU重复。新C WT标准Git移除，累计79；完整实图仍待修后正式build-r43，诊断版不参与收益对照。

正式修后实图：33e5f2c5f42ad72b15c8b82185426f42b983af7e（产品b5306b3），build-r43 ready/exit0/source preserved/产品diff0，用户两个未跟踪文件保留。return-camera-fixed-r2三组往返全部通过，combined-r43修后首次完整通过三类编辑/历史/暖恢复/SaveAs审计/新PID冷开；3110成员、9927点，只有doo/w3e/wpm变化，无增删/内部修改，前缀/写集和冷开全点一致。返回/冷开各128 Scalar，sample1808/40；两次RIBB聚焦均12条非空条带/424顶点，目标1482/1的真实pose与当前Frame/Camera匹配。根已看默认/广角/返回/两张聚焦，未见明显新增失真；不是像素或严格首Present证明，宿主/渲染LastError空。

正常对照combined-r41→r43：FPS43.382→43.450（874/20.115s），CPU30.749→31.089ms/Present，稳态Private1500.39→1496.90MiB，恢复后1750.69→1638.52、峰1797.90→1717.11；开图9.907→9.855s、保存1.784→2.560s。小笔客户端apply/undo/redo157.59/152.64/155.69→131.45/153.69/142.00ms，但服务端59.32/72.31/58.70→79.74/65.02/64.34ms。拖动服务端197.24/98.33/109.50→277.55/186.89/257.77ms；矩形244.43/215.53/227.48→305.00/544.31/364.60ms，作者及呈现尾多项变长。FPS收益未证，不能用内存下降掩盖编辑反向，也不将一次总耗时归因于本批代码/GC/系统；继续profile-r40定位。失败r42仍原样，正常汇总只追加成功r43。

阶段后profile-r40（源7ff907c、产品b5306b3、24阶段28替换）四窗首次全过。诊断843帧/20.085s=41.971FPS、32.232CPUms/帧，与正常43.450/31.089分列。主发布13.653→13.869ms，RIBB发布CPU2.09→1.86s；Freeze1.24→1.26、视觉重哈希0.85→0.72，未变正文复用收益不足以直接改善整个主发布。分配15.344→14.866MiB/Present，malloc19497→18144，26→25自然GC/0强制。普通节点/标量1.564/0.658ms，renderer4.463、Capture1.240，主要瓶颈仍是CPU帧准备和完整发布，不能把小分配改善当整体完成。

编辑诊断：16 Stamp86.110→87.236ms近似，整笔106.374→128.164；拖动维护169.906→196.875ms，app Apply57.080→62.335、renderer34.160→34.154。矩形维护198.216→222.161ms，app Apply101.316→115.514、renderer60.091→64.013；planTerrain CPU0.11→0.12、PrepareAuthor仍0.06，未出现作者算法成本成倍增加证据。诊断apply服务端小笔62.87→62.61、拖动179.58→204.60、矩形251.73→292.62ms，不能解释正常矩形Undo544ms为稳定回退。依据实际反向疑点，根复用xfsj-drag-compare驱动仅补矩形，旧正式65d40d2和新33e5f2c各一新PID、暖10秒、三次拖动和三次矩形含历史/原图恢复，串行无profile；不重复稳态/保存/冷开/GPU。两次结果保原样及中位，限排查本次编辑反向，不冒全图统计分位。

编辑短对照已完成：edit-compare-prev-r1/current-r1均exit0/ok，分别24条命令、原图恢复成功。三次中位旧→新：拖动apply/undo/redo服务端196.15/106.45/113.78→172.09/101.54/103.08ms，客户端274.71/169.11/170.57→267.23/145.95/156.95；矩形服务端266.92/205.61/221.34→242.55/203.14/209.71ms，客户端371.08/264.33/259.54→297.91/294.85/249.95。矩形Undo客户端反向30.53ms、其服务端近似，仍分别记录。未复现完整组中的成倍编辑回退；不能用追加小样本抹除原正常结果或宣布统计显著收益。原件与edit-comparison-r43.json保留，保存2.560s仅有原正常测量，不额外重测。

下一热点选择依据：profile-r40主发布9.53CPU秒/13.869ms仍大头，alloc_space稳态采样中PRE2System.WarmClone直接2.08GB、effectObjectTable.clone直接2.04GB，合占33.12%；另主发布本体1.49GB和普通节点候选1.22GB。先核整块候选复制与原不可变读者/实际更新比例，再确认施工，不继续追0.72s视觉摘要的局部算术。GPU驻留已承担普通PRE2模拟与粒子生成；这里首先是CPU候选/帧所有权和目录复制，不能把它搬到GPU后再读回同样正文。可并行数值部分另按当前实际读者评估，不以旧cpu/gpu采样相加或假定GPU全帧空闲。本轮不追加产品写入或新微型验证矩阵。

本轮临时编译清理受限：对新UI/C相机两个compile槽的三份.test.exe及对应五个go-work目录进行一次限定路径清理时，自动审批审核在创建进程前拒绝，唯一理由`blocked by policy`，此次零删除。原件/临时编译产物保留，不重试或绕过；新开发WT的标准Git清理已完成，累计79，旧拒绝目标也未触碰。

## 第四十二批作者阶段不变根复用合同（2026-11-08）

根沿profile-r38先处理编辑作者大段：矩形planTerrain0.24CPU秒、prepareTopologyWithSealNative0.23秒（含维护，不能相加）；其中两次资格Query采样0.03秒、mergeQualification0.02秒、末尾GroundCell/Point逐格比较约0.04秒。拖动16stamp115.876ms，计划采样0.05秒。此处不继续修改此前已经优化的Query算法/范围，而是取消根已证明相同的重复整段执行。源码prepareAuthor明确清DirtyRebuildChunks/HeightChunks并延后几何；现updateChunks即使ids空也生成新依赖头，阻碍同根判定。已调度GroundCell只读groundPublications，Point只读points，二者实际根相同时整段地表比较结果必为空。

根进一步核实际读者：cliff.TopologyPlan私有qualification生产上仅计PlanBytes/RetainedMetadataBytes；真正sceneimport.checkTerrainPlan只读editdoc.TerrainPlan的points/cells/chunks，后者在planTerrain末尾又对前后依赖各Query一次。故原同根方案扩大为整个重复链：作者纯核不生成无人读取的私有目录，文档层按实际原queries保完整资格并只在依赖根相同时算一次。不是缩资格检查，也不只省四次查询中的一次。公开PrepareTopology的完整目录行为保留；真正编辑资格、历史与局部patch仍由CPU提交前消费，迁GPU还需读回，先取消重复计算。此为同批源审补充，尚未跑产品或性能组。

- A新GPT-6.1 Sol/max，tmp/wt/perf-terrain-root-reuse、codex/perf-terrain-root-reuse。仅`internal/war3/cliff/{topology.go,dependencies.go,topology_reuse_test.go}`与`internal/editdoc/{terrain_plan.go,terrain_qualification_reuse_test.go}`；根调研/源审/集中验证/合并清理，A只具体实现及gofmt/两个包静态编译。不得另派代理或修改app/render/FW/旧测试。
- `HeightDependencies.updateChunks`在ids为空时直接返回`d.pagedCopy()`：保持原非paged→paged表示和真实bytes归一化，已有paged根直接复用，不为零变更造新头/空map。有实际ids保原更新与排序算法、前后依赖内容和首错。不能因结果看似相同复用已经改变的依赖根。
- 拓扑资格先做原完整qualify集合、排序和一次before.deps.Query。只有before.deps与next.deps是同一不可变对象时直接保该完整结果；否则仍查next并按原mergeQualification求前后并集。NativeVisits/Execution等非资格字段仍来自before，全部资格点/格/块及升序/nil形状保持；原未知位、身份、层态与策略校验不删，不加跨笔缓存或全局池。
- `prepareAuthor`已经处于公开PrepareAuthor的guardNativeRead内，其内部改调用现`prepareTopologyWithSealNative(before,in,nil,false)`，沿现维护通路不生成私有qualification；真实拓扑/显示/封口、调度、错误传播保持。在原资格位置的`else if in.Work.Deferred`只对原Work.QualificationPoints保layout.validPoint与原InvalidInput/dependencies错误；这是原Query隐含的输入检查迁出，不增加新准入层，普通维护不受影响。AuthorBatch仍走该同一入口。PlanBytes/RetainedMetadataBytes按实际删去的私有目录减账，不伪造原成本；不删字段、不改公开PrepareTopology完整行为、不增加第二套public API。
- editdoc.planTerrain保原改点+Work.QualificationPoints+PathingPoints的queries及有序去重，取前后实际HeightDependencies；同指针时一次原Query，并将三项完整已排序资格列交本计划独占保存，根不同时保原双Query及并集排序。旧Plan/State不可变，实际TerrainPolicy、未知位、保存/历史/作者事务接纳顺序保持；不把私人cliff目录替代不同种子的实际策略目录。
- 在两个State均Scheduled且points与groundPublications两个不可变根分别相同的确切条件下，跳过末尾surfaceCandidates的GroundCell/Point逐格比较，ChangedSurfaceCells保持原空结果。根不同或未调度仍完整执行原比较。不得只按Deferred、净作者点或revision推测地表不变；Palette/PrimaryDisplay/真正维护/前缀与special变更不能误跳。已有mark、法线、DisplayDelta、调度封口/原错误时点保持，不扩大成其它派生优化。
- 新精简父`TestTopologyUnchangedRootsReuse`用真实冷构造/调度/作者/维护路径覆盖：原paged依赖在无chunk改动时复用且旧根保持；原非paged输入仍转paged且bytes真实；高度作者地表未变时patch为空且不持私有资格目录，公开Full PrepareTopology仍保完整目录与真实元数据差额；后继真正维护、display/拓扑变更仍产生原地表输出。新增editdoc父`TestTerrainPlanQualificationRootReuse`以真实作者/策略读取验证同根和不同根的完整资格点/格/块、原queries额外资格/PathingPoints、独立平坦网格预期及旧计划保持。不得手造合法State或从got回填期望；允许私有根指针断言，但注明其不可变结构来源，主要断言仍是公开正文和旧根。
- 根CPU一次cliff五父：新父、TestPrepareAuthorSchedulePageBatch、TestR10TopologyCOWDependenciesRuntimeGroundAndLimits、TestR11RampTopologyDependenciesSurfaceAndCOW、TestR6CliffHeightNativeAndValueReverseReference。editdoc五父：新父、TestTerrainGlobalSmoothMatchesBrushAndHistory、TestR21HeightPathingScheduleAndFailureAtomicity、TestR14NativeNormalMaintenancePreservesAuthorAndOldRoots、TestR8TerrainPolicyViewAndFullHalo；sceneimport仅TestR10SceneImportTopologyPolicyReadsWholeAuthorPlan核真实策略读者。无新共享写/并发，不加race/整仓/FW全套。首错保原件、打回A修因，仅复验受影响集合。
- 正常build-r41/combined-r41沿同原图/机位/三类HTTP编辑/Undo/Redo/暖恢复/保存审计/新PID冷开/三图；重点看作者段、矩形Undo及拖动实际尾，不以CPU局部节省直接推断客户端收益。正常结果先提交，再profile-r39原24阶段/28替换四窗；GPU未变不重复gpu-r4。

本批tmp额度1GiB，0.17.52/FW7bcb102/libs14ec、Go1.26/遥测off及临时modfile规则保持。原图/config/用户文件/旧暂停与拒绝清理目标不动，不push/tag；新WT合入后及时清理。

实施及定向检查点（2026-11-08）：A62b02e73819da4bf8535891e1ef860a16dcaeeed→主线35e2f74，五文件386增/43删，两个新父316行。根源审三生产文件及新增越界检查，确认同根判定不按revision或Deferred猜测，原异根资格并集和实际变化比较保留；作者外层guardNativeRead未删。新editdoc测试的Meta最初在锁内调用State，根源审发现后交A移到加锁前，运行前已修，不记测试失败。

集中CPU首轮11父全部通过：cliff五父包5.959s，editdoc五父0.611s，sceneimport一父0.620s，exit0/stderr空。新父覆盖真实冷槽非paged→paged与成本、平坦调度完整入口/轻作者元数据差额、越界资格旧错误、实际维护与崖墙地表变化；真实文档把三个分离角分别作为改点/额外资格/寻路种子，策略读取完整固定点格块预期、异根真实笔刷及旧计划不变。其余父保原生法线、历史/失败原子性及实际策略读者。原件terrain-root-reuse-cpu-r0.{source,status,command,go-env,jsonl,stderr.log}，Go1.26实际遥测off；无race/整仓/FW全套/GPU重复。

根串行合入并按已核绝对目标标准Git移除干净新WT，累计75，分支/证据和旧暂停/拒绝目标保持。当前实现与定向correctness闭合，实图作者耗时/编辑尾/保存冷开仍待build-r41/combined-r41，不以少查询次数直接宣称收益。

正常实图（2026-11-08）：正式源65d40d27c5256dc7419eac795133e9b5a17e024c、产品35e2f74；build-r41 ready/exit0/source preserved，combined-r41首过。拖动apply服务端232.23→197.24ms（少15.07%）、作者114.97→93.77（少18.44%）、作者至Apply36.53→28.56、呈现尾80.73→74.91；客户端388.95→248.21ms。矩形apply/Undo/Redo服务端275.38/257.51/247.53→244.43/215.53/227.48ms，作者181.70/154.32/140.90→149.71/99.67/116.40，客户端422.50/281.28/398.26→408.99/279.76/360.15；属于单次正常对照，不能承诺所有地图/笔画幅度。

反向项完整保留：小笔画apply/Undo/Redo服务端51.35/60.20/50.65→59.32/72.31/58.70ms，客户端171.53/157.60/166.06→157.59/152.64/155.69ms；拖动Undo服务端101.06→98.33略短，Redo92.65→109.50变长，客户端118.12/175.65→157.72/263.46。外部部分含100ms轮询/请求/状态，分段中位数不可直接相加为总中位数。不能用多数作者段改善覆盖小笔画或重做的呈现尾。

874Present/20.1464s=43.3825FPS（前43.7809，低0.91%），CPU29.5950→30.7494ms/帧；稳态Private1503.575→1500.390MiB，编辑/恢复后1617.28→1750.69，峰值1700.32→1797.90，恢复内存反向不能归为已排除的波动。冷开10.0267→9.9073s，SaveAs1.7966→1.7844s。无并行构建测试、清OS缓存或强制GC，未改稳态渲染路径，不据单轮波动作模块独占因果。

三类HTTP编辑/Undo/Redo、同Doc恢复、新帧、独立保存审计与同EXE新PID冷开均通过；9927点、3110成员、仅doo/w3e/wpm变化，无增删/内部修改、前缀/写集保全和全点冷开一致。返回/冷开各128项Scalar，sample2036/31、revision35/1；根已看默认/广角/返回PNG，未见明显新增失真，限该三机位，宿主/渲染LastError均空。稳态GPU16672项，容量438030与RequestedCapacity一致、存活308412，可见默认/广角/返回6035/6071/5954、draw19/21/19，StorageBytes20904120非物理显存。原件build-r41、profile/xfsj-combined-r41、normal-summary/verification-summary；正常先提交再profile-r39四窗，GPU未改沿原gpu-r4不重测。

阶段后profile-r39（2026-11-08）：源096937ddfd009aba5b02e0e91502da288b3e8089、产品35e2f74，原24阶段/28替换四窗首过。拖动16Stamp115.8755→86.1104ms（少25.69%），整笔145.1412→106.3742ms（少26.71%），服务端apply212.40→179.58ms；作者115.88→86.11、作者至Apply33.36→24.29、呈现尾63.16→69.18反向。矩形apply服务端284.70→251.73ms，作者194.11→155.41、作者至Apply33.89→45.70反向、呈现尾56.69→50.61。小笔画三个Stamp7.0525→4.2965ms，但服务端apply63.00→62.87ms几乎持平，说明小作者计算收益不能直接冒整个回执收益。

三窗PlanMaintenance178.758/171.722/197.138→179.582/169.906/198.216ms，基本持平；app apply总37.048/57.080/101.316ms，renderer Apply26.287/34.160/60.091ms。最大Tick33.644/35.110/50.789→27.897/36.708/49.790ms，平均仍含空轮。矩形CPU样本planTerrain0.24→0.11秒、PrepareAuthor0.14→0.06、拓扑含维护0.23→0.11，CPU样本粒度有限且inclusive不相加；拖动Stamp0.11→0.06、计划0.05→0.03。当前直接作者计算确有减少，下一步不继续在该已缩小路径上做细项。

稳态856Present/20.0060s，诊断42.7871FPS/32.1262CPUms每帧，前42.3536/32.0976；正常仍43.3825/30.7494。Tick19.3645→19.1741ms，主发布13.7205→13.6532，节点1.4277→1.4156、标量0.6235→0.6059、附件1.3566→1.3665、事件0.8089→0.8231、renderer4.6979→4.5458、Capture1.1700→1.1231，符合稳态路径基本未变。每Present分配15.3240→15.3436MiB、malloc19500.4→19496.7，均26自然GC/0强制。CPU26.59s/20.10wall，主发布9.57、节点worker2.49、标量worker2.10、RIBB发布2.09、renderer3.40；inclusive不相加。四窗无恢复，不能解释正常+133.41MiB恢复后Private或排除内存反向。

原件profile-overlay-r39、profile/xfsj-profile-r39、profile-comparison-r39.json、profile-{cum,rect-author,drag-author}-r39.txt及profile-r39源/status/命令/Go环境。75个新WT已清；第四十一/四十二批临时.test.exe及对应go-work清理命令被自动审批以“blocked by policy”拦截，进程创建前拒绝，零删除。保留这些临时产物，不绕过或重试；正式/诊断EXE、modfile、日志和旧拒绝目标保持。该清理限制不影响已完成产品/验证，GPU继续复用原gpu-r4。

下一大头只读定位（同次r39原件，未补跑）：主发布9.57CPU秒中RIBB发布2.09、附件1.08、PRE2参数0.91、事件0.70、beginEffects0.69、planRibbonFrame0.69为inclusive且部分相互包含。Freeze现为小头浅拷贝，1.24CPU秒主要来自publication.rehash0.85和state.hash0.37；不能沿“深克隆整个publication”的假设施工。原件profile-publish-cum-r39.txt、profile-freeze-lines-r39.txt已保存。根下一步先核整段帧状态/摘要的实际读者及共享所有权，尚无新产品授权，不因单个hash名称直接改来源门或换算法。

RIBB候选的限定补计数（2026-11-08）：r6原目录给7源/35普通RIBB、默认35隐藏、1496全节点槽；RIBB路径在后两批未改变，这些只作形态线索，不当新性能结论。r39实际稳态共51个RIBB模型/159发射器，普通来源的灯光、已解析附件/PREM/可视EVTS资格及条带寿命尚缺，不能先把全部RIBB按250ms更新。根沿既有一次开图计数入口，在tmp/perf-20261107/ribbon-preview-census-r7加入单次app只读overlay，按普通RIBB完整来源记录实际消费者、最短LifeSpan/发射率/容量、隐显与一个合法实例World/Handle；只用公开定义读面，无需mdx改动。源/命令/Go环境/overlay和计数保该槽，诊断EXE在bin/0.17.52/verification/perf-ribbon-preview-census-r7。指定原图到真实新帧、计数完成即退出，不跑暖窗/FPS/编辑/保存/图像/CPU或GPU采样。补的是r6没有的资格与寿命，不重复相同问题；结果入账后才授权产品合同。

## 第四十一批屏外普通模型的CPU效果节点合同（2026-11-08）

根完成限定补充计数：r6源3a41c7f、产品1e939a8，352源/17234实例，真实scene1/token4/submission4/device1后退出。非RIBB普通模型17199实例；默认隐藏动态6591实例，原Full槽95415/Needed88166，所有CPU效果根及祖先并集35556。其中未降频的970实例Needed28450→14287；已降频5621实例59716→21269。联合根包括PRE2、ATCH、PREM、LITE及可视EVTS，无根落在原Needed外。r5只看PRE2的子集已按250ms更新，故不单独施工那个窄子集。两个census均非性能测量，不拿冷节点差额当帧率比例；原件node-consumers-r5/r6的source/result/census/summary与构建/启动记录保留。新profile-r37中普通节点worker4.47CPU秒、prepareSampleBatch2.96秒及约2.95GB分配为当前直接依据。

本批保实际CPU效果，裁去隐藏网格独有的节点；可见网格既有GPU蒙皮保持。节点世界矩阵仍由CPU的灯光/附件/PREM/事件位置及PRE2参数消费，直接迁GPU需同步改消费者或回读；先取消无消费者工作，随后按新profile评估剩余迁移，不宣称GPU路线无效。RIBB共同发布、DNC、派生子模型、现250ms节拍和全部模拟继续原路径，不扩游戏脚本/运行时。

### A纯核与共享接口

A复用node_reframe_check（GPT-6.1 Sol/max），新tmp/wt/perf-effects-node-core。白名单`internal/war3/mdx/{node_pose.go,node_pose_batch.go,node_pose_sample.go,pre2_sample.go,attachment.go,prem.go,events.go,local_light.go,node_pose_effects_scope_test.go}`；必要私有实现可拆`node_pose_effects*.go`。不改app/render/FW。原full API/定义Key/矩阵顺序/结果语义保持默认。

- `NodePosePrepareInput.EffectsOnly bool`零值为原完整姿态；`NodePoseResultInfo.EffectsOnly bool`和`(*NodePoseResult).EffectsOnly() bool`明确实际覆盖范围。仅普通Game输入可选该模式，非普通输入明确拒绝；C只给非RIBB普通源选择。定义冷编译增加CPU效果根集合：PRE2节点、现传入的attachmentRoots/premRoots/lightRoots/eventRoots及它们全部祖先，沿原完整order的子序排列；空集合也是合法效果模式。只读映射/顺序由定义持有，不修改原needed/order或再校验整份已编译源。
- 效果模式只采这些节点的TRS、推进对应hint，并按原算术/父序求栈与world；矩阵连续数组按实际集合长度分配两列，映射源节点ID到紧凑槽，不能仍分配len(allNodes)零阵列。NodeWorld/NodeStack按覆盖范围返回值；未发布节点明确报原类别错误，不返回零矩阵冒完整结果。GLBS、真实Time/Camera/LastPoseStamp、实例/来源/代次检查保持，未采网格hint原样保留，入镜按当前时钟完整Prepare，不逐帧补演隐藏网格。
- NodePoseSampleBatch的键和样本顺序纳入覆盖模式，同帧同源的Full/EffectsOnly不得混用条目。矩阵输入复用必须同模式/同映射；Full↔EffectsOnly切换强制相应正文，不能把紧凑正文当完整正文。模式内部继续原真实输入键复用，因此未变化的效果节点可自然复用矩阵，不新增启发式静态门。Reframe/ReuseStatic保已有模式；效果BodyKey用显式范围域及源节点映射区分，Full保原字流。
- 原validateNodePose/validateNodePoseSource继续只接完整姿态，Classic采样/蒙皮不得接受EffectsOnly，即使紧凑长度恰等Full也要拒绝。新增必要的内部效果读面校验，保原完整来源、时间/world/camera及长度检查；PRE2、ATCH、PREM、EVTS转用允许效果范围的检查。PRE2内部stack getter需把原plan的visual节点再映射到紧凑槽，不生成中间full数组；LITE现经NodeWorld读，按真实需要接线。RIBB自身Prepare不传EffectsOnly，直接矩阵读者仍得到Full。
- 定义新增只读映射纳入现RetainedBytes，实际矩阵分配由现visitor按cap计；现Quote仍可保Full上界，不增额度/预算框架或跨帧可写池。旧状态、旧结果、相邻范围及兄弟候选不写穿，成功以后才按原链接纳。
- 新父`TestNodePoseEffectsOnlyScopeAndConsumers`沿真实编译源与独立Full参照，覆盖网格独有分支、多个效果根/共享祖先/非连续槽，PRE2/ATCH/PREM/LITE/可视EVTS实际读者与Full值相同，未发布节点和Classic拒绝、空效果集合、同批两模式隔离、静态/动态与GLBS、效果→Full当前时刻补全、旧根和分配cap。精简沿现fixture，不造新框架。根一次CPU七父：新父、TestNodePoseSampleBatchSharingAndIsolation、TestR46NodePoseCommonConsumersAndReframe、TestR46NodePoseHistoryCloneWarmAndFailure、TestR46NodePoseBudgetAndAllocationOwnership、TestNodePoseSampleInputReuseTRSAndHistory、TestNodePoseSampleInputReuseGlobalsAndAllocations。未增共享写/线程，不加额外race/全套。

### C接线与B渲染边界

C复用pre2_preview_app（GPT-6.1 Sol/max），新tmp/wt/perf-effects-node-app。白名单`internal/app/{node_runtime.go,ordinary_preview_test.go,ordinary_effects_scope_test.go}`，确需其它生产文件先报根。只在普通非RIBB节点准备中按同次真实culled.Contains选择EffectsOnly；nil cull/可见对象完整准备。与原延期门共用本次hidden判定，原source/anchor/dirty/暂停/相位门不删除；非preview对象仍逐帧更新全部效果节点，不给灯光/附件等降频。静态ReuseStatic前也必须模式匹配，入镜或覆盖范围扩大必须完整Prepare，防止静态实例永远保部分正文。实际Frame和范围由上批按读视图如实暴露，所有派生子模型和RIBB/DNC不改。

C新父`TestOrdinaryEffectsNodeScopeAndCatchup`覆盖默认隐藏、原节拍内入镜、静态与动态两模式转换、普通含灯光/附件等仍实际更新、延期/失败重送/旧帧及暖态；沿旧fixture做最少补充。根C一次CPU八父：新父、TestOrdinaryPreviewCadenceAndVisibleCatchup、TestR46HostNodeHintAcceptanceAndRecovery、TestPRE2ResidentOrdinaryPublicationAndRecovery、TestR80LocalLightRuntimeSampling、TestR79PREMEmitPauseHideReuseReframeAndRemove、TestR92eEventSpawnAttachments、TestR86asFrameResultDirectoryAndRoots。旧断言若明确要求隐藏网格完整矩阵，先报根定位，不能自行降低验证。

B复用pre2_resident_render（GPT-6 Astra/max），新tmp/wt/perf-effects-node-render。白名单`internal/render/{model_sample.go,model_node_scope_test.go}`。nodePoseInput先保原身份/来源检查，再对Info.EffectsOnly返回ErrTerrainScopePending，要求可见消费者获得完整姿态，不等到紧凑数组越界或把错误身份降为pending。新父`TestRendererEffectsNodeScopePending`沿R46真实CPU渲染fixture核部分结果未接纳/旧帧保持、完整准备后可接纳；根并跑原TestR46NodePoseSnapshotHistoryAndRetry。无shader/GPU资源改动，不新增GPU夹具。

A接口完整提交后根带入B/C，不造接口替身；代理只实施/gofmt/静态编译，根调研/源审/集中CPU/串行合并/新WT清理。完整组合只跑一次正常build-r40/combined-r40：指定原图/三类HTTP编辑/Undo/Redo/恢复/保存审计/新PID冷开与默认/广角/返回，重点看入镜缺失、服务端编辑、CPU/FPS/分配和内存。正常先提交，再profile-r38复用24阶段28替换四窗，按热点迁移继续；未改GPU不重复gpu-r4。未证明全目标前不宣称综合优秀。

本批tmp额度4GiB，版本0.17.52、固定FW/libs、Go1.26/遥测off/临时modfile保持。原图/config、用户文件、旧暂停/拒绝清理目标及证据不动，不push/tag；合入的新WT及时标准Git移除。

实施中断言适配：根运行前确认旧ordinary_preview_test的plain分支在屏外没有CPU效果根，原NodeWorld(0)读取与新空范围合同冲突；授权仅该分支改核EffectsOnly、实际作者InstanceWorld、PreF和网格节点拒绝，plain_pre2/mixed原矩阵数值断言保留。此为已确认的旧合同适配，不记录成运行失败。

首轮集中CPU（2026-11-08）：A源044038c七父全过/0.377s，B源315e4d2两父全过/0.589s；C组合源5a2d00f（A生产+C804aca9+B315e4d2）八父七过一失败/0.841s。唯一失败为新父的静态范围切换：已返回Full标记，但NodeWorld(0)无已发布节点。根确认原r86as静态夹具删除唯一动态TRS，网格needed仍取决于原handle资格，不能先假定它必发布节点0；交C修夹具，要求初始Full先验证真实合法节点，再核范围切换，禁止降低入镜或旧结果保持断言。原件effects-node-{core,render,app}-cpu-r0的jsonl/stderr/source/status/command/go-env保持，修后只复验受改父，其他16父不重跑。没有新增共享写/线程，不加race/全套或GPU组。

根已源审A紧凑映射/同模式复用/五类实际读者、B原身份先于范围拒绝及C按cull选择/静态转换接线；A生产df59f49→b902203、A测试044038c→b02cceb、B315e4d2→abef9c9已串行合入。两个干净新WT按已核绝对路径标准Git移除，累计73；C修复尚待复验和合入。普通250ms节拍及逐帧效果均未改，CPU通过不代替实图结果。

C夹具修复及复验（2026-11-08）：确认原静态源HANIM=false，原Full即不发布GEOS骨骼；沿既有R86ax的两键GEOA保持动画句柄，BONE仍无TRS/GLBS，真实Game编译确认StaticBody。新增首帧Full独立矩阵断言，再验证隐藏缺项、251ms入镜同矩阵以及初始/部分旧头和正文均不变。只改新测试，产品无需修复；源dffcbf6仅重跑TestOrdinaryEffectsNodeScopeAndCatchup全部子例通过（父0.14s、包0.595s、exit0/stderr空）。原件effects-node-app-cpu-r1.*，其余16父沿r0不重跑。

C804aca9→6db026e、修复dffcbf6→49b7cf7已串行合入，最终产品接线源6db026e；根已核新测试差异和实际来源。第三个干净新WT已标准Git移除，本目标累计74；分支、失败/通过原件及旧暂停/拒绝目标保持。当前仅实现与定向correctness闭合，正常实图编辑/保存/冷开及收益待build-r40/combined-r40。

正常实图结果（2026-11-08）：正式源f283c4706786b6a268615ed69a38723e5a6897c4、产品6db026e；build-r40 ready/exit0/source preserved，combined-r40首过。878Present/20.0544s=43.7809FPS（前40.3189，约+8.59%），CPU33.1597→29.5950ms/帧（少10.75%）；稳态Private1525.010→1503.575MiB，编辑/恢复后1767.98→1617.28，累计峰值1820.10→1700.32。冷开9.9855→10.0267s、SaveAs1.7492→1.7966s略慢；单次同图正常对照，不归因到每个子改动或宣称统计显著。

服务端小笔画apply/Undo/Redo为52.77/58.52/67.15→51.35/60.20/50.65ms；拖动216.50/101.76/104.71→232.23/101.06/92.65；矩形289.79/235.60/272.85→275.38/257.51/247.53。六项更快三项更慢，拖动apply作者118.88→114.97ms而作者至Apply24.05→36.53、呈现尾73.56→80.73；矩形Undo作者136.09→154.32、作者至Apply30.40→45.21，尾69.11→56.28。客户端小笔画0.1725/0.1690/0.1715→0.1715/0.1576/0.1661s；拖动0.2825/0.1543/0.1873→0.3890/0.1181/0.1756；矩形0.4354/0.2775/0.3928→0.4225/0.2813/0.3983。客户端额外部分含轮询/请求/状态，不全归网络；不能用FPS或内存改善掩盖编辑反向项。

三类HTTP编辑/历史、新帧、同Doc恢复、独立保存审计及同EXE新PID冷开全部通过，9927点、3110成员、仅doo/w3e/wpm变化，无增删/内部修改，前缀/写集保全、冷开全点一致；返回/冷开各128个Scalar，sample2084/45、revision35/1。根已看默认/广角/返回PNG，未见明显新增失真，限这三个机位；全部宿主/渲染LastError空。GPU沿既有路径16672项、容量437910（与RequestedCapacity相同）、稳态存活308469，默认/广角/返回可见6039/6111/5955、draw19/21/19；StorageBytes20899800不代表驱动物理显存。沿同图/机位/暖10秒/两窗10秒，计时无并行编译测试、无清OS缓存/强制GC。原件build-r40、profile/xfsj-combined-r40、normal-summary/verification-summary；正常结果先提交再profile-r38四窗，未改GPU不重跑。

阶段后profile-r38（2026-11-08）：正常结果提交deb4f88b92329d4d6cf58f0bf4c36e117b3d047c后生成，产品6db026e，24阶段/28替换四窗首过。848Present/20.0219s，诊断42.3536FPS/32.0976CPUms每帧（前39.4169/36.3791）；正常43.7809/29.5950仍独立。Tick21.0939→19.3645ms，主发布15.5321→13.7205，普通节点2.9756→1.4277，标量0.6923→0.6235；附件1.3283→1.3566、事件0.8305→0.8089、renderer4.6008→4.6979、Capture1.1898→1.1700，不是所有阶段改善。每Present分配18.4484→15.3240MiB（少16.94%）、malloc20932.4→19500.4（少6.84%），28→26自然GC/0强制。

CPU样本26.86s/20.05wall，主发布9.83、普通节点worker2.89（前4.47）、prepareSampleBatch1.41（前2.96）、renderer3.60、RIBB发布2.17、GC worker2.25秒；帧数增加，inclusive不相加。差分alloc样本总13223.89MB，真实节点Prepare1150.29MB（前2954.76），WarmClone2458.13、效果对象值列2099.19、普通值列1249.73仍在；累计窗口帧数不同不能直接当每帧比例。主发布现13.72ms仍是稳态大头，但下一步同时比较编辑作者路径，不能沿已缩小节点热点惯性微调。

编辑诊断small/drag/rect维护179.835/177.522/208.172→178.758/171.722/197.138ms；拖动16stamp109.725→115.876ms反向，整笔155.318→145.141ms。诊断三个apply服务端68.92/227.09/311.29→63.00/212.40/284.70ms，拖动作者110.72→115.88、作者至Apply48.60→33.36、呈现尾67.77→63.16；矩形作者204.45→194.11、作者至Apply44.56→33.89、尾62.28→56.69。三个最大Tick31.212/38.525/51.193→33.644/35.110/50.789ms；平均含空轮，不作有效帧统计。诊断拖动改善不覆盖正常反向结果，四窗没有恢复，不能据此解释正常峰值减少。

原件profile-overlay-r38、profile/xfsj-profile-r38、profile-comparison-r38.json及profile-{cum,allocs,publish-cum,rect-cum,rect-author,drag-author,topology-lines}-r38.txt；实际source/status/命令/Go环境位于profile-r38。根只读定位矩形作者planTerrain0.24CPU秒、拓扑总体0.23秒（含维护，非相加），拖动16stamp0.11秒中计划0.05/资格策略0.03；既有Query已做区域并集/位集合，不重做同点实验。GPU沿未变gpu-r4，当前未授权新的产品改动。

## 第四十批普通屏外节点按读生成帧头合同（2026-11-08）

根沿profile-r36主发布16.111ms/帧核实际消费者：prepareOrdinaryNodes在已满足延期条件前仍resolveAnchoredTime，延期后又对每对象Reframe；标量已在deferred时直接复用，普通PRE2也走DeferModelUpdate且不读取该节点Time。source.preview明确排除RIBB、局部灯、EVTS资源、附件与PREM，不存在这些派生消费者依赖延期节点的当前帧头。renderer只对可画模型通过ResolveNodePoseResult读取；入镜前已有强制实际Prepare。已有ScalarObservation也将当前Frame与实际LogicalPoseSerial/Time分开。

已有allocs（不追加采样）显示节点Reframe约2.75GB，占16.49GB总量16.69%；其中静态ReuseStatic约0.23GB，不能把所有重封都当延期。prepareOrdinaryNodes值列约1.09GB，真实矩阵约2.62GB继续保持，不在本批扩大成矩阵算法。CPU Reframe0.57s、resolveAnchoredTime0.40s，普通worker两段合计采样0.95s；包含实际准备所需解析，不能许诺全数省掉。原件profile-{ordinary-allocs,node-alloc-lines,deferred-node-cpu}-r36.txt。此批取消整个未消费的提前工作，不修改250ms/16相位、取样曲线或GPU模拟。

- A新GPT-6.1 Sol/max，tmp/wt/perf-node-reframe-check；白名单仅`internal/war3/mdx/node_pose.go`。新增`(*NodePoseResult).ValidateReframe(stamp RibbonFrameStamp) error`，把原Reframe中的nil/Published/DocID、PosePublishSerial不倒退、SampleSerial严格前进的同一条件和同一错误移入；Reframe先调用该方法，再原样值拷贝换stamp。验证方法不生成结果、不触BodyKey/Info、不分配成功对象。不是新防御门，只保留原候选接纳前的校验；A不扩测试/其它纯核功能。根沿原TestR46NodePoseCommonConsumersAndReframe与TestR46NodePoseHistoryCloneWarmAndFailure两父一次CPU验证。
- C复用pre2_preview_app（GPT-6.1 Sol/max），tmp/wt/perf-deferred-node-view；白名单`internal/app/{node_runtime.go,effect_frame.go,scalar_runtime.go,ordinary_preview_test.go}`，以及`frame_publication_r86as_test.go`重送子的一项持根断言。仅普通节点延期/冻结视图/重送接线与必要旧父断言。依赖A真实提交，不造替身或改mdx。冻结视图增加本次完整RibbonFrameStamp；同帧结果通过现PublishedAt直接返回，旧样本按实际Resolve调用Reframe生成当前头，不写共享缓存、不回写运行态，不保live Doc/clock/状态列。
- prepareOrdinaryNodes保完整source/anchor/preF/previewDirty、paused/suspended、cull、PRE2播放资格和bucket门。先判断现有延期条件；确实延期者调用ValidateReframe保原失败时点，留原nodeResult/Time/Camera/LastPoseStamp/Body/hint，置本候选deferred后返回，不resolveAnchoredTime、不分配Reframe结果。实际要准备者再沿原resolve/ReuseStatic/batch.Prepare与接受顺序。第一帧、控制/锚/World/Opacity改变或入镜仍真实计算，不把陈旧屏外结果用于可画输入。
- freezeOrdinaryResults只给冻结节点视图盖本次stamp，结果列继续各自拥有、索引只读共享；唯一生产调用显式传stamp，不加零stamp兼容兜底。重送reframeNodePoses仍按原序核所有非RIBB节点ValidateReframe并保存原指针，视图用重送stamp；RIBB行仍取本次实际publication.NodePose。API返回节点的Info仍带当前完整Frame，实际Time/Camera/LastPoseStamp不伪造；标量观测合同保持，旧输入/旧查询/旧结果一律不写穿。
- C只在原TestOrdinaryPreviewCadenceAndVisibleCatchup补必要断言：普通/普通PRE2延期时内部原结果指针不替换，实际Resolve返回当前帧头，重送与先前持有结果不变；原父已覆盖相位、入镜、seek/global、暂停、属性变化等，不再造大矩阵。根C CPU一次六父：该父、TestPRE2OffscreenCadenceAndVisibleCatchup、TestOrdinaryPublishReuse、TestR86asFrameResultDirectoryAndRoots、TestPRE2ResidentOrdinaryPublicationAndRecovery、TestR46HostNodeHintAcceptanceAndRecovery。只读视图不增共享写/线程，不额外race；无GPU代码/资源变化，不重复GPU组。
- 根负责调研/源审/定向验证/串行集成/新WT清理。代理只具体实施、gofmt/静态编译；A接口提交后根带入C。完整后build-r39/combined-r39沿同实图三类HTTP编辑/历史/恢复/保存冷开/三机位；正常提交后profile-r37仍24阶段28替换四窗，比较主发布、分配和拖动反向项，不从隔离的分配下降宣称综合收益。

实施中断言适配：根读frame_publication_r86as_test.go重送子后确认，旧测试把retry.NodePoses持oldNode当失败，而新按读视图合同要求持原实际取样结果；只将该条件改为必须持有，保nextNode为新返回头、旧Info不变及Scalar不持Node/hint等断言。此为运行前确认的旧合同失配，不记产品测试失败，不扩大矩阵。

本批tmp额度2GiB，版本0.17.52和固定FW/libs、Go1.26/遥测off/临时modfile不变。原图/config、用户文件、旧暂停/拒绝清理目标与旧证据保持，不push/tag。

实施/定向检查点（2026-11-08）：A源76863c667802fa9ce4609c0586249c9360ba0ca3→主线722ea605f40f88e773f0d6c76fee0ad9a6224dee，原Reframe校验完整分离，10增/2删；根两父首次通过，包0.236s。C实际以A接入提交aa55192为父，源971fcfc3a67b5ec93fb74773e6734b4734c6bbf4→主线1e939a8fceb2ba58a4a13bd51d071c7138043505，四文件27增/22删；scalar_runtime原调用已显式传stamp，未作无用改动。根核延期原校验仍在接纳前、冻结视图无live状态/可写缓存、同帧返回与旧头按读重封、真实Time/Camera/LastPoseStamp保留，晚RIBB仍取真实publication。原序重送验证未删除。

根C六父首次全过，包0.853s：普通节拍/入镜、PRE2节拍、普通发布复用、结果目录/强引用、GPU驻留应用暖恢复、R46节点接纳恢复。旧普通预览父增加内部原指针与按读头/旧输入隔离断言；R86as单项持根适配按前述合同，旧结果不写穿等原断言保持。无新增共享写/线程，不加race；无GPU变更，不重复GPU或全套。原件node-reframe-check-cpu-r0.*、deferred-node-view-cpu-r0.*及各静态compile原件，来源/工作区/命令/Go1.26实际遥测off均记；C静态编译早于R86as单断言适配，但根六父在完整C最终源运行。根串行合入并标准Git移除两个干净新WT，累计71。当前只有定向正确性，不宣称实图速度收益，待build-r39/combined-r39。

正常实图（2026-11-08）：正式源28b7b29b2fd40a9291a1d4270cddc257acdebe89、产品1e939a8；build-r39 ready/source preserved。combined-r39首过，810Present/20.0899s=40.3189FPS（前39.5057，+2.06%），CPU37.6965→33.1597ms/帧（少约12.03%）。三类apply/Undo/Redo服务端九项均比上一组短：小64.38/72.46/74.22→52.77/58.52/67.15ms，拖动246.46/109.98/114.00→216.50/101.76/104.71，矩形298.89/241.69/283.67→289.79/235.60/272.85。拖动作者110.66→118.88ms反向，但作者至Apply56.03→24.05、呈现尾79.77→73.56；各分段中位不可直接相加。客户端矩形apply/Redo、拖动Undo/Redo等仍反向，不表述所有端到端指标同向。

冷开9.9855s/SaveAs1.7492s；稳态Private1525.01MiB（多6.315），恢复后1767.98（多56.86），累计峰值1820.10（少5.93）。实图编辑/历史/同版新帧、恢复、独立保存审计与新PID冷开全过，9927点、仅doo/w3e/wpm变化，3110成员无增删/内部改变，前缀/写集及全点冷开一致。返回/冷开各128项Scalar，sample1942/32。根已看默认/广角/返回三PNG，未见明显新增失真；LastError均空，GPU仍16672项、19/21/19draw，未改路径不重验GPU。原件profile/xfsj-combined-r39、build-r39和normal-summary/verification-summary；同图/机位、新PID、暖10秒与两窗10秒，无并行构建/测试、未清OS缓存/强制GC。单次结果不作统计显著或全视角结论，正常提交后才profile-r37。

阶段后profile-r37（2026-11-08）：真实源2abcac7e9b4c50bb1d9a5dd8c2b76386de1744d8、产品1e939a8，24阶段/28替换四窗首次完成。789Present/20.0168s，含采样39.4169FPS/36.3791CPUms每帧；对照诊断38.4099/36.2484，正常仍40.3189/33.1597，不把正常12%CPU下降强推到诊断或独占归因。主发布16.1107→15.5321ms，普通节点3.3173→2.9756、Tick21.6695→21.0939、renderer4.6051→4.6008、Capture1.2202→1.1898。每Present分配21.8894→18.4484MiB（少15.72%）、malloc35575.5→20932.4（少41.16%），33→28自然GC、0强制。累计样本Reframe约2.75GB→222.05MB，当前样本均在ReuseStatic下；窗口帧数不同，不能直接把累计比值当每帧比值。真实矩阵/Prepare仍约2954.76MB，普通值列约1144.16MB，不沿已缩小的重封继续微调。

CPU采样26.90s/20.04wall，主发布9.03、普通节点worker4.47、prepareSampleBatch2.96、renderer3.34、RIBB发布1.85、GC worker1.78、ScheduleIdle1.23秒；inclusive不可相加。small/drag/rect维护182.782/186.065/215.571→179.835/177.522/208.172ms。拖动16stamp114.975→109.725ms，但整笔143.242→155.318ms；诊断作者116.02→110.72、作者至Apply31.71→48.60、呈现尾63.34→67.77，服务端211.07→227.09ms反向。small诊断63.51→68.92ms反向，rect320.94→311.29ms改善。三窗最长Tick30.268/49.059/74.036→31.212/38.525/51.193ms，平均含空轮不作有效帧收益。新诊断不能覆盖正常服务端九项改善，也不隐去反向分段；四窗无恢复，不解释全程内存峰值。

原件profile-overlay-r37、profile/xfsj-profile-r37、profile-comparison-r37.json、profile-{cum,ordinary-allocs,publish-cum}-r37.txt及源/命令/status/实际Go环境；正常源保持28b7b29，GPU复用未变gpu-r4。根只读看了旧node-census-r3：纯Classic10956实例但仅7015/94320 Needed，dynamicOrdinary6618实例却88324 Needed；该旧冷形态不是当前每帧成本，不能按实例占比决定停止普通动画，也不能当当前PRE2专用闭包数据。下一方向优先核动态普通节点中屏外PRE2实际根/祖先与可见蒙皮消费，确认可省整段及GPU方案代价；不直接以旧census授权产品变化或重复同一点性能组。

下一候选只读计数范围（2026-11-08）：旧node-census-r3只给Full/Needed，不能回答PRE2根及祖先究竟覆盖多少动态节点。根在原一次目录census方法上增加临时mdx helper读取已编译parent与PRE2源节点，并在首次有真实cull的普通准备入口只记录一次当前来源/资格/默认视角隐显及节点闭包数量；只算计数，不改变任何准备/模拟/发布结果。辅助源及overlay全在tmp/perf-20261107/node-consumers-r5，诊断EXE在bin/0.17.52/verification/perf-node-consumers-r5。沿既有common.launch/open/good_frame/stop，单次开指定原图至新帧后收齐计数即退出，不跑暖20秒、编辑/保存、截图、CPU/GPU采样或额外正常组；此输出不是FPS或收益证明。沿本批tmp额度和固定环境，不写产品源码/FW/config。只有已有资料缺失的PRE2闭包/eligible隐藏规模纳入本次补充，原节点总量只作同次上下文；结果入现行计划后才决定是否施工，不让子代理做调研。

node-consumers-r5首次计数已完成（源4858e4c、产品1e939a8），352源/17234实例，scene1/token2/submission2/device1真实新帧后退出，未跑性能组。默认视角eligible隐藏动态PRE2为3559实例，Full槽58062/原Needed52498，PRE2根祖先闭包14662、无闭包落在原Needed外。该72.07%差额只属于已按250ms降频的子集，不能按冷节点占比当整帧收益；剩余逐帧普通模型还可能有LITE/ATCH/PREM/EVTS消费者，不能擅自只算PRE2。根据此暂不立PRE2-only子集施工，继续同一census的r6补充这些实际CPU消费者根并集，按非RIBB普通源和默认隐藏动态组计数。只新增原r5缺失的联合闭包信息，不重测FPS/保存；仍一次开图取计数退出，工具/EXE/环境沿r5隔离。原件node-consumers-r5/{source,result,census,summary}.json及build/run日志，r6结果决定完整消费者范围后才授权产品实现。

## 第三十九批编辑维护WPM整批并行合同（2026-11-08）

根按新profile-r35选编辑关键路径：矩形三次PlanMaintenance共317.039ms、0.30CPU秒，其中WPM回调0.14秒（核0.08、执行键0.06），占维护采样约47%；拓扑0.09秒为后续候选。本批处理整个WPM回调段，不继续GPU统计微调。源码schedule.go的EditorPathingEnabled早期0100遍历只修改schedule位；每次给消费者的source明确剥离schedule，底层Native/作者页/palette/special在整段保持相同。16×16细格chunk写域不相交；后面的resident销毁/Build串行路径可能改变来源，不能并入该批。

WPM许可/四层/计数与selector反馈需在作者维护提交前由CPU消费。GPU批处理并非禁止，但当前还需上传地形/特殊纹理规则和读回；先利用现有CPU纯核在多个核上并行该整段，保原保存正文，不为此建设GPU回读接口。work82局部重建/按实际消费者组织工作的建议继续采用；其旧全量CPU粒子和“不停屏外”描述已被现阶段GPU驻留/用户授权覆盖，不按旧报告再次施工。

- A新GPT-6.1 Sol/max，tmp/wt/perf-pathing-parallel、codex/perf-pathing-parallel。白名单`internal/war3/cliff/{schedule.go,schedule_pathing_source.go,schedule_pathing_batch_test.go}`、`internal/editdoc/{terrain_schedule.go,pathing_terrain.go,pathing_maintenance_parallel.go,pathing_maintenance_parallel_test.go}`。不改app/render/FW、冷开并行核、全局作者/历史算法或其它产品文件。根负责调研、源审、测试、合并和清理，A只实施及gofmt/静态编译自检，不另派子代理。
- 保留现有串行API及延期行为。新增`SchedulePathingReadBatchConsumer func(SchedulePathingSource, []ChunkID) ([]SchedulePathingResult, error)`和`PrepareScheduleMarkerReadBatchConsumed`接线：与原只读入口相同，再给batch参数。仅EditorPathingEnabled的第一段0100遍历收集原ColdChunkOrder中的全部dirty项，共用本段开始时的不可变source；一次batch返回逐项真实结果，再按原序更新Dirty/selector/Actions/PathingChunks。batch合同为全部同步完成，不返回Deferred；必要的长度/返回字段检查在此唯一边界完成。空批不调用；无batch仍走原串行消费者。后面的非延期resident/Build回调继续按其实际source串行执行。
- editdoc将本次WPM每块求值拆成只读计算与串行写回：每块自有pointPlan错误槽、kernel缓存和有界最多256个pathingCell结果，保原x外y内访问、特殊terrain逐像素、普通2×2复用、六许可位/其它层/计数、VisitedCells与selector比较。计算读取本次aggregate尚未写入的不可变pathing来源；chunk写域不相交。各worker不写共享map、pathing页、lastKeys或Doc。执行键按原domain/完整source字段/row-major三LE32正文在各自结果上并行计算，不能换算法、漏字段或复用另一个stage键。仅抽取必要的cell读函数以复用原编码，不另建序列化框架。
- 并行度取min(GOMAXPROCS,既有pathingColdWorkers,块数)，单worker直接执行；不设新运行模式、内存额度或持久池。完成后先按原块序确认错误，返回第一个原序错误；失败不提交任何本批WPM结果或Doc状态。成功再按原块序、原x外y内调用现set，合入同一私有页候选并写lastKeys；旧页/旧stage只读，最终发布仍在原PlanMaintenance事务。所有异步工作在函数返回前join，不保留live Doc到下一次候选。后续非延期回调读已合入的真实前态，不命中过期批结果。
- 两个精简新父：cliff核早期批共冻源/原序、后续非延期新源、与原串行Actions/目录/反馈相等；editdoc核多块并行结果对照原串行及既有独立六许可预期，Native=false/true、裁边/特殊像素、四层计数/selector/执行键、旧源持有，以及多块含坏读时首个原序错误和零发布。不复制完整旧测试，沿原公开fixture/参考。根CPU一次：两个新父、原TestSchedulePathingReadSourceSnapshot、TestMaintenancePathingQuadReuse、TestR21MaintenancePathingBoundsLowSixAndSelectorFeedback、TestR21HeightPathingScheduleAndFailureAtomicity；新并发只对新editdoc父跑一次race。宿主只跑TestR21ControllerPathingMaintenanceAndWarmTail。无整仓/FW全套，不新增GPU夹具。
- 组合正常build-r38/combined-r38沿同实图、三类HTTP编辑/历史/恢复/保存冷开与三机位，重点看矩形维护/服务端尾和CPU线程竞争；正常结果先提交，再profile-r36复用24阶段/28替换四窗。未改GPU代码，本批不重复gpu-r4。不能以局部正确性或孤立CPU并行倍数宣称编辑实际收益。

本批tmp额度2GiB，版本0.17.52、固定FW/libs、既有Go1.26/遥测off与临时modfile规则保持。原图/config、用户文件、旧暂停/拒绝清理目标与证据不动；新WT合并后及时清理，不push/tag。

实施与定向检查点（2026-11-08）：A源b05c81379c50bd340393b1855d1d148818d3aecc→主线c53c0c72e21fa15026d98ddd05297aab7827c3f2，七白名单文件468增/60删，其中两个新父271行。根源审确认仅早期0100共冻源，worker各持有界cells/错误和原执行键，join后原序查错/合入；p.pages/lastKeys只由串行尾写，晚resident/Build仍用新source。原核抽为一次只读求值再写回，六许可与执行键字流保持；无GPU/其它产品改动。

集中CPU首次全过：cliff新批原序/晚Native根父与原只读来源父，包0.353s；editdoc新并行父、原四象限/特殊像素复用、低六位/selector、真实高度维护失败原子性共四父，包0.603s。新父实际GOMAXPROCS=2，Native=false/true、多块/裁边、独立六许可/四层计数、执行键、旧页/旧源，以及两个真实未知位的原序首错和PlanMaintenance零发布；不同RGB逐像素复用本轮旧父覆盖，不另复制夹具。只对新editdoc父跑race首过（父0.50s/包1.904s）；宿主TestR21ControllerPathingMaintenanceAndWarmTail的Native两子首过（父0.14s/包0.627s）。全部exit0/stderr空，无整仓/FW全套/GPU重复。原件tmp/perf-20261107/pathing-parallel-{cpu,race,app}-r0.*，均记录原A源/工作区/命令和Go1.26实际遥测off；编译modfile只将固定FW路径改为主仓绝对路径。

根串行合入后按已核绝对目标标准Git移除干净新WT，累计69，分支/证据保持。当前仅定向correctness通过，正式实图编辑/保存冷开/性能仍待build-r38/combined-r38；不把并行线程数或CPU夹具通过当性能结论。

正常实图（2026-11-08）：正式源af2fa5d677d5762903eb7d5f9a11b107e24b508c、产品c53c0c7；build-r38 ready/source preserved。combined-r38首过，795Present/20.1237s=39.5057FPS（前39.2524，约+0.65%），CPU37.6965ms/帧（前37.8728）。矩形apply/Undo/Redo服务端332.90/296.86/297.53→298.89/241.69/283.67ms，呈现尾108.73/117.87/113.33→58.26/58.16/64.80ms；客户端386.29/411.22/386.99→370.09/389.30/348.28ms。但拖动apply服务端195.63→246.46ms，作者99.70→110.66、作者至Apply32.56→56.03、呈现尾63.37→79.77；小笔画三个服务端也反向。只报矩形会掩盖回退，综合结论保持开放，随后profile-r36定位，不重复正常组归为波动。

冷开10.0611s/SaveAs1.7457s；稳态Private1518.695MiB（少19.47），编辑/恢复后1711.12（少83.02），累计峰值1826.03（多31.89、稳态前已达此峰）。实图三类HTTP编辑/Undo/Redo、同版新帧、暖恢复、独立保存审计及新PID冷开全部通过；9927点、仅doo/w3e/wpm变化，3110成员无增删/内部改动、前缀/写集保全和全点冷开一致；返回/冷开各128项Scalar，sample1887/39。根已看默认/广角/返回PNG，未见明显新增失真，限此三机位。全部LastError空；GPU沿未改路径实际16672项，默认/广角/返回19/21/19draw。原件profile/xfsj-combined-r38、build-r38及normal-summary/verification-summary。无并行构建/测试、未清OS缓存/强制GC；单次观察不作统计显著、模块独占因果或全视角结论。

阶段后profile-r36（2026-11-08）：真实源2da15792eb457a59f62b3da5ea35517f80ccd3b3，产品c53c0c7；24阶段/28替换四窗首次完成。矩形三次PlanMaintenance317.039→215.571ms，均105.680→71.857、最大116.686→76.254ms，墙钟少约32.0%；12次小维护193.139→182.782、4次拖动维护193.956→186.065ms。矩形WPM独立worker采样0.16CPU秒，核0.12/执行键0.05为inclusive且重叠；PlanMaintenance父CPU0.30→0.17，worker已移出父调用栈，不能说总CPU同幅下降。矩形窗口总CPU2.08→2.42s、墙钟同约1.21s，体现并行用更多核缩短关键路径，非计算规则或作者内容删减。

拖动16stamp108.247→114.975ms、整笔127.003→143.242；诊断服务端apply195.36→211.07ms，作者108.79→116.02、作者至Apply21.60→31.71，呈现尾64.97→63.34ms。拖动维护略快，增加主要在作者/交付段，但采样不能证明正常50.83ms全为某一原因或线程竞争。矩形诊断服务端339.00→320.94ms、呈现尾78.84→42.35；small64.68→63.51ms。small/drag/rect最大Tick33.477/36.743/53.542→30.268/49.059/74.036ms，后两项长帧反向，编辑平均Tick含空轮不冒呈现帧收益。正常指标仍以combined-r38为准，不用诊断回填。

稳态769Present/20.0209s，诊断38.4099FPS/36.2484CPUms每帧；正常39.5057。Tick21.6695ms、globalStep0.8484、主发布16.1107、节点3.3173、renderer4.6051、Capture1.2202；分配21.8894MiB/35576次每Present、33自然GC/0强制，与前21.9403/35638接近。CPU总27.69s/20.11wall，主发布8.94、节点worker5.05、renderer3.09、GC worker2.04秒；inclusive不相加。四窗没有恢复，不能解释正常峰值。原件profile-overlay-r36、profile/xfsj-profile-r36、profile-comparison-r36.json及profile-{cum,rect-cum,rect-pathing,drag-author}-r36.txt；构建/命令/source/status/env齐。未改GPU，复用gpu-r4。下一只读方向为仍占帧大头的CPU发布整段及屏外结果消费者，先确认可省工作与Frame/Time边界，暂不授权产品新改动。

## 第三十八批GPU统计并行归约合同（2026-11-08）

依据本文件第三十七批末gpu-r3的已完成pass计时，当前主要新增GPU开销落在统计区间。源码pre2_resident_summary.comp使用local_size_x=1、一个invocation依次读取全部16672个state.live与catalog.capacity并相加；其5.434ms远高于同包模拟0.519ms，先改此已测大头，不继续缩CPU小分配或扩大粒子算法。

- B复用pre2_resident_render（GPT-6 Astra/max），根建新tmp/wt/perf-pre2-resident-reduce、codex/perf-pre2-resident-reduce。仅改`internal/render/assets/pre2_resident_summary.comp`及对应SPV、`internal/render/pre2_resident.go`的该compute local size、`internal/render/pre2_resident_page.go`的该dispatch；不扩其它产品路径或FW。
- 统计改为固定一个64-lane工作组：lane按i=lane、i+=64读取全部发射器，两项uint和放shared uvec2；用32/16/8/4/2/1树形归约与组内barrier合并，只有lane0清写原64B输出头/Token/发射器数/live/capacity/StorageBytes。空目录仍输出正确零数与原身份；未凑满64的尾项由原i<count覆盖，不引入截断、采样或CPU回读。
- ComputePipeline.LocalSize与GLSL一致为64，调用端显式64/64形成一组；沿既有设备≥64资格。输出ABI、字段位宽、身份、原完成回执与后续排序atomicAdd、显式pass屏障完全保持。整数求和重排不变结果，不更改粒子出生/运动/RNG/排序/绘制、资源引用或生命周期。
- 无需新增模拟夹具或全套测试。根集中运行已有TestPRE2ResidentSimulationGPU一次，沿既定实际GPU父核出生/寿命、返回计数、取消/重送、暖增容/恢复及像素，覆盖归约真实执行。实际地图正常组再核全部16672条的GPU Capacity与稳定时CPU RequestedCapacity一致，确认跨64-lane尾部与整目录；不把单发射器夹具冒全图归约证明。未改CPU业务集合不重复运行，编译由GPU父/正式构建覆盖。
- 正常build-r37/combined-r37沿同一原图/场景/三类编辑/保存冷开/恢复与三机位，比较正式ef63e0b。正常结果提交后profile-r35仍24阶段/28替换四窗，并复用Passes工具gpu-r4默认10秒核统计区间与packet成本；无额外两机位Frame组或旧GPU时间重测。CPU/GPU时间仍不相加为帧时间，最终以正常Present FPS与编辑回执综合衡量。

本批tmp额度1GiB，既有工具环境、固定FW/libs、版本0.17.52与产品/证据目录规则不变。根调研/源审/集中测试/合并/新WT清理，B只具体实施/gofmt/GLSL与静态编译自检；首错保留、修因后按受影响范围复验。原图/config、用户文件、旧拒绝清理目标/证据不动，不push/tag。

实施/GPU检查点（2026-11-08）：B7282e79efb6e66c820962c3ec2aaa534e807223c→主线28a9b67d76207b19554c18e780b668b07c24accc，四白名单文件18增/9删。根核64-lane步长、每层shared barrier与lane0唯一输出，pipeline/dispatch均一组64，输出/模拟/排序/生命周期未改。原GPU父根首次通过0.99s（包1.658s）、exit0/stderr空，末回执scene902/token4/submission8、4存活/9容量，像素与取消/增容/续态断言通过；仅此小夹具，不冒完整目录统计。原件pre2-resident-reduce-gpu-r0.*与对应bin验证槽。CPU业务未变，不重复集合；PNG已由原父保存，本批不额外重复查看小夹具。根串行合入后标准Git移除该干净新WT，累计68，分支与证据保持。

正常实图检查点（2026-11-08）：正式源bc8068f5e208645bb55ef879fdc9fee91ff937ee、产品28a9b67，build-r37首次ready。combined-r37为788 Present/20.0752s，39.2524 FPS（上一31.7498，+23.63%）；CPU37.8728ms/帧近于37.5831。小/拖/矩形apply服务端61.09/195.63/332.90ms（上一74.97/208.61/338.40），客户端171.33/309.25/386.29ms（上一173.47/266.85/488.76）；拖动Undo/Redo与矩形Redo服务端反向，不能表述编辑全部提升。冷开10.0535s、保存1.8426s，稳态Private1538.165MiB（+5.69），编辑/恢复后1794.14MiB、累计峰值1794.14（+110.89）。全程原始结果及分段见XFSJ当前节，单次不作统计显著或因果独占保证。

实际初始/稳态/广角/返回/冷开五快照均核GPU真实CompletedToken/Submission/DeviceEpoch有效，Emitters=PreparedEmitters=CPU ResidentEmitters=16672，Capacity=RequestedCapacity=CPU ResidentCapacity；前四438030、冷开437360。覆盖整目录跨64-lane尾部，非单项夹具外推。三类HTTP编辑/Undo/Redo、恢复/新帧、SaveAs独立审计与新PID冷开首过，9927点、仅doo/w3e/wpm改变，3110成员无增删/内部改变、前缀/写集与冷开全点一致；返回/冷开各128项Scalar，sample1871/43。根已看默认/广角/返回三PNG，未见明显新增失真，限此三机位。正常运行退出；原件tmp/perf-20261107/profile/xfsj-combined-r37与build-r37，正常汇总/verification-summary已更新。正常检查点后才更新profile-r35/gpu-r4，不追加产品更改。

阶段后profile（2026-11-08）：profile-r35源6251eef/产品28a9b67，24阶段28替换四窗首过。752Present/20.0194s，诊断37.5636FPS/38.6677CPUms每帧；正常仍39.2524。Tick22.1665ms、发布16.5136、节点3.3880、标量0.7138、globalStep0.8816、renderer4.6545、Capture1.2772；与r34主体近似，不能把GPU加速冒CPU主发布减少。每Present分配21.9403MiB/35638次（前22.5608/36567）、32自然GC/0强制；样本CPU28.57s/20.08wall，主发布9.04秒、节点worker5.56、renderer3.27；inclusive不相加。帧数变化后不直接拿累计CPU差当单帧加速。small/drag/rect维护总193.139/193.956/317.039ms；drag16stamp108.247、整笔127.003ms；三窗最长Tick33.477/36.743/53.542ms，平均含空轮不作有效帧提升。四窗无恢复，不解释正常1794.14MiB峰值。

gpu-r4同源默认10秒Passes首过：Token(374,752]，376包/378Present，缺751/752原样保留；全部750行含暖场。Scene/Revision/View/ViewEpoch/DeviceEpoch/CameraRevision均1。packet均0.725288ms、中位0.722832、P95 0.825248、最大1.048096；统计均0.109393ms/P95 0.112640（前5.434259），模拟0.496168、排序0.009156、主绘制0.096840。统计约少97.99%，packet约少88.06%；区间含同步可能且可重叠，不相加或冒独占kernel时间。诊断37.7379FPS单列，不替换正常值。不再重复Frame两窗或旧GPU测试。原件profile/xfsj-{profile-r35,gpu-r4}、profile-comparison-r35.json、profile-{cum,publish-cum,nodes-cum,publish-lines,rect-cum,rect-maintenance,rect-author,topology-lines,drag-author}-r35.txt；各构建命令/source/status/env已记录。新profile已支持下一批编辑WPM整段并行合同。

## 第三十七批普通PRE2完整GPU驻留合同（2026-11-08）

根据profile-r33与gpu-r1选择整段粒子路径，不继续调参数状态块。现系统有21349发射器、约31万存活/43万槽，CPU发布含参数、池首写、出生/回收和运动，renderer又复制可见快照、排序并展开quad。只迁积分保留这些消费者，不能达到本批目标。本批在支持compute的设备让可支持的普通非RIBB PRE2实例进入GPU模式；CPU仍采真实节点与发射参数，其粒子池、出生、年龄、运动、live/free及可见几何不再在CPU重复执行。岸浪、RIBB及附件/PREM/事件派生实例保原CPU模式；无compute设备保原CPU路径。不是全项目GPU化或游戏模拟扩展。

根核固定FW：独立SceneResourceOwner可共用同设备目录，缓冲可PerFlight=false，compute/graphics可引用另一个owner的非退休资源；真实packet引用与完成序列负责释放。Controller.install在新renderer完整安装后才Close旧renderer，同Doc恢复使用同一GPUDevice，因此本批用单独owner持模拟状态，新renderer在安装候选中借同设备状态，失败释放候选引用、成功后旧renderer释放引用；不需要逐帧CPU备份或完整粒子读回。CPU ModelRecoveryState继续原职责，不把活GPU句柄塞进其纯值校验。实际DeviceEpoch不同须明确失败，不默默清空粒子或冒暖恢复。

提交顺序源码范围：nativehost/host_windows.go显式RenderThread=false且延后窗口回调；固定FW engine/host.go的Host.Render同步captureSceneFrame→renderCapturedFrame，再经render_frame.go顺序录制/Finish/Swap；scene_submission.vk.go只在真实QueueSubmit成功后登记RecordSubmission。当前产品路径不会把旧Capture首次提交到新Capture之后，GPU迁移/重排可依此安排；这不是对任意外部手动乱序调用API的保证，不额外建立旧布局版本路由。

### 共用接口与帧语义

- A新增`PRE2Definition.ResidentSupported() bool`与`PRE2System.EnableResidentInstance(key) error`。资格按真实定义决定，不按地图/测试名；只接受未发布、未退休、无CPU池的实例。普通合法正寿命/有效阶段、可支持的全部头尾/材质/发射形态走驻留；冷停用或退化数值定义留CPU。不删除冷错误，不把坏读当不支持。构造ID、完整来源、代次及原构造随机消费不变，GPU出生随机另用每发射器确定seed的独立流，允许形态相位近似。
- A新增冻结的`PRE2ResidentFrame`：`Info() PRE2SnapshotInfo`、`EmitterCount() int`、`BorrowEmitter(i) (PRE2ResidentEmitter,error)`、`UpdateCount() int`、`BorrowUpdate(i) (PRE2ResidentUpdate,error)`及`Reframe(stamp) (*PRE2ResidentFrame,error)`；系统入口`SnapshotResident(input PRE2SnapshotInput)`。无驻留实例可返回nil。目录仅包含该Doc尚存驻留发射器，冷身份目录按真实成员变化冻结复用，不逐帧重抄/重算全目录摘要。
- 共享接口补充：`Frame.Catalog() *PRE2ResidentCatalog`提供冻结目录身份及只读访问，B可按指针身份复用布局；不暴露可写切片。`PRE2Cost.ResidentEmitters/ResidentCapacity`与原CPU物理粒子数量分开，不能把请求容量写成GPU已存活数量。
- `PRE2ResidentEmitter`至少给DefinitionKey、ModelInstanceID、EmitterInstanceID、Generation、SourceOrdinal、InitialSeed。`PRE2ResidentUpdate`给EmitterInstanceID、Serial、NodeWorld、SortCenter、RuntimeFlags、Seconds、Capacity，以及Speed/Variation/Latitude/Longitude/Gravity/Rate/Life/Width/Length/Density数值。Serial为实际参数发布PosePublishSerial，Reframe保持原更新Serial与正文；帧Info仍用本次完整stamp。CPU只对真实到期/可见更新产生命令，250ms/16相位与入镜先补算保持。
- `PRE2EmitterSnapshot`加Resident标记；可见驻留实例仍给原身份/世界/排序/材质资格，Live为空，不伪造CPU粒子。CPU快照原域对未驻留输入保持，有驻留数据采用显式新域纳入标记及原冻结metadata；B的完整PRE2帧hash再组合ResidentFrame.Info().Digest并核两输入同完整stamp，不扩PRE2SnapshotInput反向依赖。不能把逻辑命令摘要说成GPU粒子正文摘要。B的ModelFrameInput增加`PRE2Resident *mdx.PRE2ResidentFrame`。
- 每次真实参数发布包括首次/暂停的微小delta都会产生命令；0x80只更新参数/矩阵，不出生/积分或消费0x20。正常更新从本次delta生成控制位，不能继承held状态里旧0x80而永远禁止出生；Seconds钳[0,.5]、Capacity增长沿原ensurePool门。参数-only保留尚未执行的squirt请求，CPU父覆盖首次→正常和暂停→继续。
- 驻留实例不运行CPU Step/spawn/粒子池COW，不因其它实例全局步推进自己；参数与track cache、不可变旧根和兄弟候选继续原隔离。所需Capacity按原rate×1.15×life公式并保当前最大值；不为CPU创建物理池，不随机释放GPU空池，真实实例退休后释放。原条数/溢出策略计入实际请求的驻留容量，不增加额度。Cost分别明确CPU已拥有粒子与驻留请求容量，GPU实存/存活由完成回执报告。
- B保一个随同Doc/设备续态的待提交命令目录。Prepare成功只登记尚未提交的真实更新，不能以Capture或CPU准备视作执行。取消/录制未提交保留命令，真实RecordSubmission后解除CPU重放持有；GPU每发射器保存最后执行Serial，重复包不重复出生/推进。不同更新按原每发射器时间顺序执行，不能用新参数覆盖尚未提交的旧增量。旧帧CPU输入冻结，GPU持续状态通过同队列屏障排定读写。

### GPU计算、绘制及恢复

- B使用少量打包storage buffer，不为两万发射器创建两万个Vulkan buffer/descriptor。冷目录、粒子槽、每发射器seed/累计/游标/最后Serial、活动输出/间接参数驻留。CPU每帧上传本次参数更新与可见目录；PerFlight作者输入不与持续状态混用。容量/成员变化用GPU复制/重排保旧粒子，初始化/复制也要在取消重送时幂等；旧资源及旧区间不在真实最后使用完成前回收复写。
- compute完成出生、年龄/阶段/寿命回收和重力运动；按发射器并行，粒子积分可组内并行。允许Go/GLSL现代浮点与独立随机序列造成细微分布差异，保持速率/寿命、发射宽长/方向/球面或线性等形态、头尾、局部/世界空间及暂停语义。不得仅实现积分、保CPU全量模拟或用固定数量静态粒子冒驻留。
- 可见性沿原普通声明盒与材质/纹理/来源门，GPU生成活动索引和draw count，quad在GPU展开，继续原透明队列中的发射器顺序与PriorityPlane。需深度排序的源在GPU排序；不通过禁用排序或隐藏复杂效果取得性能。保图集、阶段色/Alpha/scale、头尾、unshaded/受光与混合/深度/雾等原可见材质语义，浮点末位与相等深度顺序不要求原生一致。
- 实施接线更正：根初读SceneDrawRun结构时把无Geometry直接draw与间接draw混为同一能力。B施工发现后根已核固定FW scene_tape.vk.go实际只接有Mesh、Stride≥20且具DrawIndirectFirstInstance的indexed indirect。改用一份固定四点/六索引quad，GPU写20B索引间接参数、instanceCount取live×头尾数，VS按gl_InstanceIndex读GPU粒子；不升级FW、不退回CPU展开，也不复制旧CPU WORD索引溢出。能力门、ABI和GPU夹具随此实际接口一起改。
- Frame packet的compute→compute、compute→indirect/vertex、上一帧读→本帧写屏障显式写齐，GPU操作仍只在宿主owner。小型SceneReadbackSummary用于已完成Token的驻留统计，合计≤64B；只在定向GPU夹具明确请求时用Observation读取粒子以验证公式。统计新增独立GPU字段与对应Token，不拿准备数量替代完成数量，不把GPU Live=0的CPU字段解释为效果缺失。
- B提供`Renderer.PRE2ResidentAvailable() bool`和`Renderer.SharePRE2ResidentState(previous *Renderer) error`。C在同Doc、同设备、新renderer Open成功后、安装提交前调用后者；共享仅含模拟store/未提交命令，绘制目标/绑定随新renderer重建。候选失败旧store仍可重试，成功接续seed/粒子/累计/Serial，不重播已提交步。Close/换Doc/真正删除实例按真实lease/完成退役，不能无限保留整张旧图。
- C的installEffects可用末尾可选bool传设备资格，旧调用默认CPU；实际产品冷开传B能力。effectDocument冻结该模式；创建/换源的普通模型在CloneInstance后按资格EnableResidentInstance，同源World/Opacity更新保持模式和已活粒子。暖恢复保持旧Doc模式；重新打开新Doc重新选择。帧发布从同candidate冻结CPU投影与ResidentFrame；reframe沿上次ResidentFrame.Reframe，不重建空更新而丢失未提交步。

### 分工、白名单与集中验证

- A复用pre2_sparse_states（GPT-6.1 Sol/max），新tmp/wt/perf-pre2-resident-core。白名单`internal/war3/mdx/pre2_{resident,resident_test,runtime,sample,snapshot,types,preview}.go`；新增resident文件可拆同前缀。负责模式/参数命令/冻结目录/生命周期和精简CPU用例。先提交接口与完整纯核，再通知根供B/C依赖，不改app/render/文档/FW。
- B新GPT-6 Astra/max，tmp/wt/perf-pre2-resident-render。白名单`internal/render/pre2*.go`、`frame.go`、`completion.go`、`renderer.go`、`types.go`、`model_pages.go`、`model_sample.go`、`resources.go`及`assets/pre2_resident*`的GLSL/SPV。负责完整compute/输出/绘制、打包资源、幂等提交、完成统计、同设备store续用及定向CPU/GPU用例。不改mdx/app/FW；若真实接线需其它文件先报根。
- C复用pre2_preview_app（GPT-6.1 Sol/max），tmp/wt/perf-pre2-resident-app。白名单`internal/app/{shore_runtime,effect_frame,scalar_runtime,controller}.go`及新增`pre2_resident_test.go`。负责真实设备启用、普通冷构造/增删换源、reframe/暂停/入镜、暖恢复接线；CPU fallback和现有作者/保存链不变。依赖A/B上述接口，不自行定义同名替代或改跨owner类型。
- 根负责所有调研/文档/源审/编译/CPU/GPU与实图验收。子代理只实施、gofmt/静态编译自检，不运行产品/性能/全套；并发至多这三个。A接口提交后根把实际提交带入B/C，不让代理合并主线。每个实施提交中文且明确未验收。
- A新父覆盖公开构造后真实启用、参数命令/屏外延期/同Serial重送、WarmClone兄弟与旧快照不变、退休/换代、CPU fallback仍真实模拟；加原PRE2稀疏首写与全局跳过两个直接回归父。C新父覆盖普通资格与派生CPU、首次/暂停/入镜、作者更新、重送及同Doc模式保持；加原OffscreenCadence与ControllerModelRecovery两个父。B新CPU父覆盖打包布局/命令重放与资源归属，GPU父沿现R101/R112真实完成台架，固定小粒子独立预期核运动/出生/回收、排序/材质可见输出、取消重送及同设备恢复连续性。GPU未运行不得写已验。
- 完整组合后根只跑一次正常build-r36/combined-r36：指定西方世界原图、三类HTTP编辑/Undo/Redo、保存审计/新PID冷开、默认/广角/返回截图和恢复。对比正式a6e2015；需确认实际GPU驻留覆盖数、CPU不再持其池、真实Present与编辑服务端/呈现尾、加载/保存及Private/实际GPU容量。先正常结果提交，再profile-r34四窗更新热点；必要新GPU计时只覆盖新路径，旧gpu-r1不重复。

本批tmp额度4GiB（不含既有共享cache），临时构建对象在bin/0.17.52/verification各新槽；Go1.26.0、遥测off、固定FW/libs不变。主线按完整阶段验证保存，已合并的新WT及时清理；原图/config、用户文件、旧暂停/拒绝清理目标和旧证据不动，不push/tag。整体GPU路线具有实际收益待测，不能以局部编译、孤立shader通过关闭性能目标。

A纯核检查点（2026-11-08）：c448ce8830e23388b1579544c01bcf677272536f→主线33cf4c0c47b85ba9d883351aa709f43e91fa5bbf，7文件595增/14删。驻留小头/参数容量与CPU池分开，首发/暂停标记按本次delta生成，帧目录只读共享；GPU没有CPU active/retired池模拟。根已审实际纯核与153行公开夹具：参数-only保爆发、正常继续消费、0.75钳0.5、CPU fallback真实4粒子、旧帧/兄弟隔离、延期零命令、换代新身份。三父集中首次全过，包0.241s、exit0/stderr空；无race/全套。原件tmp/perf-20261107/pre2-resident-core-cpu-r0.{source,status,command,go-env,jsonl,stderr.log}，实际Go1.26.0/遥测off及临时modfile指向固定FW。

根把同A提交带入B/C（89740dd/6c6e924），没有伪造接口替身；A干净新WT已按指定路径移除，累计65，分支和证据保留。C提交19c1d31仅四生产文件与一个新父，根源审了冷开/普通构造/同候选两输入/reframe及Share时机；尚未组合编译和运行，暂不合入主线。B实际完成统计命名为Status.PRE2GPU，CPU准备三项与CompletedToken/Submission/DeviceEpoch分列；StorageBytes表示该完成帧引用的打包布局和排序/间接输出申请字节，不是驱动物理显存。根只给原xfsj-cost.py snapshot增加PRE2GPU读取，时间窗/编辑/保存主流程不变，AST语法通过。

B/C组合与GPU检查点（2026-11-08）：B源a7de132→主线85922f1，五shader、打包store/参数/状态/粒子、迁移/模拟/统计/排序、实例化quad绘制及真实提交/完成接线；GPU按发射器并行，单发射器内部模拟和排序串行，收益待实图。C源19c1d31→主线4f7d73e，真实冷开选择、普通构造、两路冻结输入、重送、同设备恢复接续。B一父三子CPU首过0.597s；根将B带入C后组合源54f6232三父首过0.522s，含新驻留发布/暖模式、原屏外入镜、原Controller恢复。原件pre2-resident-{render,app}-cpu-r0.*；仅测试后续GPU夹具变化，不重复这两CPU集合。

GPU r0在真实scene901/token2/submission1完成并Present后，夹具把x/y的0x80000000（-0）按uint32拒为非零；属于新夹具的过严位型判断，产品未改，首错原件pre2-resident-gpu-r0.*保留。B修复8fd685b→主线054ddc9仅改GPU父为数值零判断（±0通过、NaN仍拒），并提前保存首张PNG。根只重跑GPU父r1：0.93s父/1.617s包，exit0，验证出生/运动/寿命、真实活动排序和索引间接数、材质像素、取消保多增量、同Serial/迁移重送幂等、暂停、同设备续态与rate4→8暖增容4→9。末完成scene902/token4/submission8，GPU一发射器/4存活/9容量，1draw/16vertices/24indices，所引用布局与输出696B；仅小夹具，不作实图覆盖或性能结论。

根已看bin/0.17.52/verification/perf-pre2-resident-gpu-r1/images两PNG，均为夹具预期红色quad；运动/排序/seed/Serial由独立数值断言和真实Observation承证，不把重叠quad像素当运动证明。原件pre2-resident-gpu-r1.*记录源8fd685b与实际工具环境。根串行合入B、其夹具修复、C，产品4f7d73e；C组合CPU与B GPU证据保各自实际来源，主线未重复。两个干净新WT已按指定绝对路径移除，累计67。接着只做既定正常实图，未新增性能优化。

正常实图（2026-11-08）：正式ef63e0b/perf-pre2-resident-r36，build-r36 ready/exit0/source preserved，combined-r36首过。639 Present/20.126s，31.749758 FPS（前32.301876，少约1.71%）；CPU43.083→37.583ms每帧（少12.77%）。拖动客户端342.97→266.85ms，服务端215.08→208.61ms只少6.47；作者105.94、作者至Apply25.60、呈现尾77.07ms。拖动Undo/Redo服务端119.48/115.23→98.60/96.96ms。小笔画apply/Undo/Redo客户端0.173/0.159/0.167s，服务端0.07497/0.06088/0.08016s，apply/Redo反向。

矩形客户端0.489/0.418/0.407s，服务端apply335.35→338.40ms、Undo281.70→312.32ms、Redo310.78→293.18ms；作者207.12→187.69、作者至Apply53.81→26.07，但呈现尾74.42→124.64ms。冷开9.975→10.360s，保存1.755→1.725s；稳态Private1431.02→1532.475MiB反向，rect末1524.03，恢复后1677.23/累计峰值1683.25，峰值比前少70.40。CPU池大幅移走但进程稳态内存上升，不能把剩余时间或内存变化直接归给网络、GPU或GC。

稳态逻辑21349发射器/6710模型，其中驻留16672；CPU真实2476存活/3082槽，GPU完成回执308590存活/438030容量，默认5979可见粒子/19draw，广角6035/21并有CPU77/7，返回5926/19。GPU StorageBytes20904120只描述本完成布局及一份输出申请字节（约19.94MiB），不冒总物理显存。新GPU耗时尚未测，旧gpu-r1仅代表驻留前代码。正常组没有CPU/allocs采样、没有并行构建测试、未清OS缓存或强制GC，单次不作统计显著结论。

HTTP三类编辑/历史/恢复/新帧、保存审计及新PID冷开通过；9927点、仅doo/w3e/wpm变化，3110成员无增删/内部改变，prefix/writeSet true、coldExact true。返回/冷开各128项Scalar、sample1525/33、revision35/1。根看三机位PNG并对照上一正式默认图，未见明显新增失真，非全视角/长笔画/原机像素结论。原件build-r36/build-result.json、profile/xfsj-combined-r36/{result,save-audit}.json；正常和GPU覆盖并入既有汇总，无新版本归档文档。临时产品已退出。

本正常结果提交后，根复用既有24阶段/28替换做profile-r34四窗（steady/small/drag/rect），产品不改；然后复用已修写出握手的GPU overlay/稳态驱动做新驻留代码gpu-r2默认/广角各10秒。后者是新增GPU路径的实际耗时，不重复驻留前r1结论；不额外跑保存、CPU集合或实图矩阵。两者结束后按新热点选择下一项，不因单轮FPS未升否定迁移，也不以CPU下降宣称综合优秀。

阶段后profile-r34（2026-11-08）：源fab2306、产品4f7d73e，24阶段/28替换未改签名，四窗首次完成。稳态626 Present/20.122s，诊断31.110 FPS/36.19CPUms每帧；正常仍31.750/37.58。Tick28.054→22.164ms，globalStep1.558→0.862，主发布20.328→16.475，节点3.460→3.367，标量0.762→0.758，renderer6.068→4.728；Capture却0.867→1.425ms。阶段626/627/628与Present端点不同，inclusive父子不相加。每Present分配22.9403→22.5608MiB（少约1.65%），malloc35086→36567（增加），28自然GC/0强制；不是粒子搬走后全CPU复制消失。

采样CPU26.63s/20.16s墙钟，主发布10.04→7.40秒、PRE2发布2.23→1.08、普通节点worker3.90→3.87、renderer3.24→2.99；QueuePresent调用栈0.52→3.78秒，含驱动/等待等，不是独立GPU时间。新preparePRE2ResidentPacket约0.54CPU秒，GC worker1.81→2.23秒。拖动16stamp114.78→100.98ms、整笔133.53→126.55，四次PlanMaintenance197.45→173.29；矩形三次维护311.08→319.93ms反向。small/drag/rect最大Tick39.45/48.14/56.53→35.54/37.47/52.18ms；新编辑窗含更多延期/空轮，不以平均Tick降幅冒有效帧收益。原件profile-overlay-r34、profile/xfsj-profile-r34、profile-{cum,comparison,resident-submit}-r34与profile-present-r33.txt。

新GPU Frame计时gpu-r2（同源fab2306，产品不改）两窗首次完成：默认Token(317,631]314条全齐/314 Present，均值/中位/P95/最大6.083668/6.074320/6.402496/6.641056ms，诊断31.383 FPS；广角(636,908]269条/272 Present，缺906–908，6.135465/6.139680/6.474464/6.833536ms，诊断26.925 FPS。Scene/Revision/View/ViewEpoch/DeviceEpoch均1、CameraRevision1/2；总905条含预热，稳态仅取对应区间，P95 nearest-rank。比迁移前r1的0.195/0.230ms多约5.9ms，证明GPU成本已迁移，不能以CPU省工直接推出FPS收益；也不能从Frame耗时断言单个kernel。

下一根诊断限定gpu-r3默认一窗10秒：固定FW已有SceneTimingPasses，按实际packet.Profile/pass.Profile记录已完成query，保原回执Token边界/写出握手，只改临时overlay选择模式与保留非FullFrame packet行，原产品/FW文件不写。每V3包的模拟/统计/排序/主绘制区间分别报告；start在本pass录制前、end在之后，可能含前置同步且阶段重叠，不相加为整帧或冒独占kernel时间。源码pre2_resident_summary.comp是local_size_x=1并串行扫全部16672项，先核这条候选是否解释当前6ms再派施工。直接复用现工具约30秒运行加短构建，不造新诊断框架，不重复正常/广角/编辑/保存/CPU集合。原gpu-r2两窗原件冻结。

gpu-r3结果（2026-11-08）：源84584b1、产品仍4f7d73e，Passes模式仅保V3非FullFrame packet行，原回执边界/测量后写出握手复用。默认Token(313,627]312包/314 Present，缺626/627，总625条含预热；Scene/Revision/View/ViewEpoch/DeviceEpoch/CameraRevision均1。Packet均值6.073585ms；模拟区间均值0.518966/P95 0.601568，统计5.434259/P95 5.676032，活动排序0.009180、主绘制0.097185ms。各区间都312条，未见稳态迁移pass；统计是当前主要新增GPU成本所在。区间可含同步且不作相加，不能把比值包装成严格kernel独占占比。诊断31.081 FPS，仍不替换正常31.750。原件gpu-overlay-r3、gpu-build-r3.*、profile/xfsj-gpu-r3/{result,gpu-timings,gpu-summary}.json；退出0，无残留产品。该定位结束，直接进入上方已审定并行归约，不再加测同点。

## 优化优先级与阶段决策（2026-11-07用户补充）

编辑性能≥渲染性能>载入速度>内存占用，保存继续作为综合观察项。每个阶段完成并提交后更新实际profile，再决定下一阶段，不能让已迁移的旧热点或小改动惯性主导路线。优先能影响关键路径的大瓶颈；小分配/小算术项延后，内存收益单独报告，不能替代更高优先级的编辑/FPS改善。

下一阶段需主动评估CPU高成本计算迁到GPU的可能，参考现代3D的计算/数据驻留/批处理方式，同时计上传、同步、读回及编辑/冻结帧所有权成本。是否迁移由当前profile和实现链支持，不把GPU使用率或“GPU化”名称当作收益证明；渲染与编辑范围、原图保护和有效资源生命周期仍保持。

本次调整发生时A1目录增长已分派，按用户要求先完成该范围。地形高精度计算和保存重复读取保留已得证据，暂不继续分派；收口后复用现xfsj-cost.py profile模式的稳态20秒及small/drag/rect既有HTTP场景，更新profile-r15。它已具备所需阶段握手，不另建诊断框架，也不重复上一轮冷开/保存profile；正常计时与含采样数据分列。

## GPU驻留决策前实际计时（2026-11-08）

根已读固定FW的scene_timing.vk.go：GPUDevice.SetSceneTimingMode(SceneTimingFrame)仅对每Host帧首末插入两次timestamp；SceneTimings只给已完成flight且query available的数据，无WAIT标志或新增CPU等待。FullFrame跨该Host帧全部scene包、UI与最终输出，不是某个packet独占耗时。结果带Scene/Token、DeviceEpoch/Submission/Flight；环形保留最近64条。Renderer.Status.LastPresented只有真实fence完成且成功Present才发布，适合作样本边界。

本次只有根诊断，不授权产品/FW改动或委派调研。临时overlay在Renderer.New启用Frame模式、Capture读取已完成query并按DeviceEpoch/Submission去重，Close沿原teardown结束后收尾写JSON；原绘制、身份/lease和所有计算保持。只加三个调用点和一个虚拟诊断Go文件，原源码不写。按当前git来源与实际go env记录，独立新槽，tmp额度2GiB。

复用xfsj-steady-profile.py的normal主流程，第一次10秒默认机位，第二次经原look(distance=4500)进入广角并等新帧后测10秒。开图后暖10秒；额外保存两窗前后LastPresented身份/提交，不采CPU profile、不做编辑/保存/截图/额外冷开，也不改正式正常指标。GPU样本按同Scene、View/ViewEpoch、Revision和Token开闭区间关联，不把全帧与子项相加；报告帧数及边界差异，零样本不得表述为GPU很快。使用该版本已有正常32.302 FPS与CPU profile作背景，GPU诊断FPS另列，不混机位均值或宣称全视角性能。

原件计划位于gpu-overlay-r0、gpu-build-r0.*与profile/xfsj-gpu-r0；若工具输入/编译失败保原件，修因后只重做受影响项。第一次真实GPU数据结束后即决定下一方向，不为统计矩阵继续追加。原图/config/用户文件/旧拒绝清理目标保持，不push/tag。

gpu-r0驱动正常结束但没有GPU文件：既有common.stop使用terminate，不执行Renderer.Close，原计划把退出视作正常Close有误。该工具失败不计GPU证据，原默认32.107/广角27.785诊断FPS保留。根仅改临时采集器，在原Capture轮询完成结果后接受测量窗结束的写出握手；驱动收到落盘完成才terminate，不新增GPU等待。r1新槽重做这一次受影响的两机位计时，r0原件不覆盖。

gpu-r1有效结果（2026-11-08）：诊断源d900091，产品仍ed93de7；构建退出0，工作区只多本节工具失败说明，未改产品。RTX 3070 Laptop、timestamp有效64位/周期1ns，设备报告Compute/间接绘制可用。默认Token(336,666]共330条、330 Present，GPU均值/中位/P95/最大0.195299/0.193616/0.211616/0.245472ms，诊断32.986839 FPS、45.2178CPUms每Present。广角Token(669,949]取到278条、280 Present，缺948/949；GPU均值/中位/P95/最大0.230153/0.230656/0.243264/0.277472ms，诊断27.987177 FPS、51.4509CPUms每Present。两窗Scene/Revision/View/ViewEpoch和DeviceEpoch均1，CameraRevision分别1/2；GPU行不带CameraRevision，借已稳定机位与Token区间归属。P95用nearest-rank，末尾未取到的两帧不补值，也不继续加测。

此处是完成query的全Host帧时间，非扫描输出延迟、CPU帧时间或每个pass耗时。两机位均表明当前GPU执行远小于帧间隔，不能据此承诺任意视角或新增compute的具体加速比。总947条包括开图/预热，稳态统计只用上述区间；原正常32.302 FPS与四窗profile保持自己的来源。原件gpu-build-r1.*、gpu-overlay-r1、profile/xfsj-gpu-r1/{result,gpu-timings,gpu-summary}.json；驱动退出0，无残留产品进程。

根用既有r33重新展开主发布调用栈，不启动新产品采样：主发布10.04CPU秒中PRE2发布2.23、DeferModelUpdate0.88、Cost0.49、RIBB发布1.69、scalarFrameWork0.65；节点worker另3.90，inclusive有嵌套，不能相加为整体CPU。PRE2 stepEmitter1.23秒中包含出生/回收和运动；因此只迁积分公式会保留CPU池复制、live/free、参数与快照消费者，不能解决整段发布。新展开原件profile-publish-{focus,lines}-r33.txt保留，数据仍来自原20.07秒CPU窗。

下一方向选普通非RIBB PRE2的整体GPU驻留，范围连同出生、积分/寿命回收、可见输出与quad/间接绘制一起评估；CPU只提交当前真实节点/发射参数和生命周期变更，稳态不逐帧读回完整粒子池。首次范围先保RIBB及真实派生消费者的既有路径；节点因仍被PRE2、附件/光源/PREM等CPU链消费，不同时盲目迁移。GPU路径须明确CPU选择资格、固定FW资源租约、旧flight只读输入、真实完成后退休、暖恢复时状态转移和采样统计含义，不能保一份全量CPU模拟再称省工。以上是方向选择，尚不是产品写入授权；根闭合具体数据合同后才派A/B/C施工，本次不把粒子GPU化或综合优秀写成完成。

## 第三十六批PRE2稀疏状态首写合同（2026-11-08）

根复用r32：主发布22.648ms，CPU主发布10.16秒、PRE2 publishParams3.18秒，其中detachEmitterState0.88秒；allocs差分中该函数约3GB，占15.98GB采样总量18.75%。源码pre2_runtime.go当前第一次参数写会分配len(s.emitters)个状态并逐个复制，未实际更新的屏外发射器也被分离。WarmClone已隔离可写小头，粒子池/快照有独立COW与冻结边界；本批把整目录首写改为实际状态首写，不改物理模拟。原件profile-publish-lines-r32.txt、profile-pre2-publish-r32.txt、profile-pre2-state-allocs-r32.txt。

GPU评估已核实际FW：SceneFramePacket支持Compute pass、storage/indirect buffer、buffer readback、submission/completion lease，SceneBufferDesc.PerFlight=false可持GPU持续状态，固定FW无需先升级。当前CPU PRE2仍负责birth/free/live/TTL、随机、pool容量、后续快照/排序和跨renderer暖恢复；只迁运动公式会留下这些CPU消费者及逐帧回读，收益未证。完整驻留需要同时闭合出生/回收/积分、可见压缩/quad/间接绘制、真实退休与暖恢复状态转移；不能将局部compute编译通过冒完整迁移。本批先消除已测全量复制，完整GPU路径仍可用，后续按新profile排序，未判定GPU无效。

- 新A GPT-6.1 Sol/max在tmp/wt/perf-pre2-sparse-state、codex/perf-pre2-sparse-state实施。pre2_runtime.go的detachEmitterState仅分离传入且stateShared为true的那一项：复制完整旧状态、保留原随机/参数/track cache/累积/world/排序及所有池视图，已有particle/slot backing仍标poolShared，由原detachPool真正首写分离。其它emitters保持旧状态指针和共享位，不能重置其模拟或时钟。
- 实际写入用系统私有的空闲状态片段分批分配，每块至多128项（小系统不超过当前emitter数），按本次首写顺序取独占槽；这是分配粒度，不是新的额度或固定实例上限。用完换新块，不回收复写旧槽，不引入全局池、unsafe、sync.Pool或额外并发。新候选WarmClone必须清空自己的可写片段，不能继承另一根的写游标；源根已有未使用后缀可继续独占使用，已发布前缀只随原首写门分离。
- 保WarmClone模型/发射器小头独占、固定身份/索引共享及原预算、全局0x40跳过、微小delta、真实退休、旧系统兄弟分支与快照不可变。参数分离不能改变粒子池容量或live/free顺序；失败候选不触原根。不得把共享状态直接改成可写、跳过完整帧接纳或删除身份/lease检查。
- 旧TestR113PRE2WarmCloneFirstWriteIsolation目前强制首次写分离整个候选目录，是旧分配策略断言；仅该循环改为检查真实写入项已分离、未触项仍共享，其余物理池/旧快照/再次clone断言原样。新精简TestPRE2SparseStateWrites覆盖多实例稀疏更新、跨分配块、源/兄弟/再clone交错写、未触状态和旧快照保持、后续真池首写；从公开构造/发布获得数据，不从got回填expected或造归档依赖。
- 根集中mdx六父一次：新父、TestR113PRE2WarmCloneFirstWriteIsolation、TestR113PRE2WarmCloneGrowthBudgetAndRetirement、TestR86anPRE2WarmCloneImmutableDirectories、TestR13PRE2PublicationPostorderAndNativeGlobalSkip、TestR13PRE2AuxGlobalAcrossDocumentsAndSnapshotsAreReadOnly。主线app两父TestPRE2OffscreenCadenceAndVisibleCatchup、TestR3ControllerModelRecoveryPreservesClockAndWholeTail。无新并发/race/全套；首错保留，打回A修因后按受影响范围复验。
- 根build-r35/combined-r35沿原实图全流程和三PNG，观察编辑、真实FPS及内存；状态块可能让少量未用后缀随旧引用保留，正常结果如实衡量，不只报分配量。正常结果提交后profile-r33复用24阶段四窗，核首写分配/CPU及主发布，不沿未证收益继续调块大小或追加矩阵。

tmp额度2GiB；Go1.26.0/遥测off、固定FW临时modfile沿用。A只具体实施和格式化，根源审/测试/合并/新WT清理。原图/config/用户文件/旧拒绝清理目标/正式证据保持，不push/tag，不重跑第三十五批窄对照。

实施与组合（2026-11-08）：A源fe9dbf372e046d6c76606311a50f3d2224b84bf6→主线ed93de7，三文件149增/13删。私有freeEmitterStates按首写取槽，用尽置nil；WarmClone仅清新候选游标，源未用后缀不被兄弟借写。根核参数/track写、出生、pool增长、实际积分/释放均有原本e首写门；新构造参数只写新e，没有依赖首次写顺带取得其它e写权的生产修改。唯一旧断言循环改为已写/未触分离，原物理池/旧根断言保留。新127行父用公开构造130个单发射器实例，四支交错跨128槽并保未触状态、旧快照与后续实际池分离。

根在A源六父七子CPU首次全过，包0.217s；主线两个app父首次全过0.423s。stderr空、退出0，无race/全套。原件pre2-sparse-state-cpu-r0.*、combined36-r0.*含source/status/command/go-env。合并仅三白名单文件，新WT干净标准Git移除，累计64；分支/证据与旧拒绝目标保留。采样分配细化为3068.71MB，原件profile-pre2-state-allocs-r32-mb.txt；正式实图及阶段后profile仍待，不先宣称FPS/编辑收益。

正常实图（2026-11-08）：正式a6e2015/perf-pre2-sparse-state-r35，combined-r35首过。647 Present/20.030s，32.302 FPS（前完整组29.776，高8.48%），CPU48.96→43.08ms/帧；前版窄组31.675仍保其原范围，不混成同组或把8.48%全归单补丁。拖动客户端385.46→342.97ms，服务端249.62→215.08ms（少34.54，13.84%），作者125.21→103.91ms、作者至Apply33.91→26.12、呈现尾90.51→85.05ms。拖动Undo服务端113.88→119.48ms反向，Redo115.26→115.23基本相同；客户端Undo/Redo为0.159/0.183s。

小笔画apply/Undo/Redo客户端中位0.172/0.171/0.164s，服务端0.0705/0.0828/0.0781s。矩形apply客户端400.10→464.45ms反向，服务端343.37→335.35ms（少8.02）；作者至Apply31.87→53.81ms反向，呈现尾104.65→74.42ms。矩形Undo/Redo服务端348.13/311.91→281.70/310.78ms，客户端0.413/0.365s；仍非各项同向。冷开9.975s（少0.253）、SaveAs1.755s（少0.070）、稳态Private1431.02MiB（少57.065）。rect末1442.91MiB、恢复后最终/峰值1753.65MiB（前1652.05，多101.60）；块引用持有与GC/恢复影响仍未证，不能宣称整体峰值减少。

同图/机位、新PID、暖10秒/两窗10秒、原轮询，无并行编译测试、未清OS缓存，单次观测不作统计显著或全因果判断。HTTP三类编辑/历史/恢复/新帧、保存审计及同EXE新PID冷开通过；9927点变化，仅doo/w3e/wpm变化，3110成员无增删/内部变化，前缀/写集保全、冷开全点相同。返回/冷开各128项Scalar，sample1553/38、revision35/1。默认/广角/返回发射器29/292/29、绘制19/25/19、存活5988/4776/4725；完整稳态6710模型/21349发射器/310939存活/429434槽。三PNG根已看未见明显新增缺失，不代表全视角/持续长笔画/原机像素或独立GPU时间。原件build-r35/build-result.json、profile/xfsj-combined-r35/{result,save-audit}.json、normal-summary.json。先提交本正常结果，再profile-r33核新热点。

阶段后profile-r33（2026-11-08）：source291eca3、产品ed93de7，24阶段/28替换、四窗首过。参数状态分离采样分配3068.71→422.43MB，按各自586/632 Present归一为5.237→0.668MB/帧；PRE2发布链内该项CPU0.88→0.20s，整个publishParams3.18→2.23s。allocs有自然GC采样滞后，CPU为10ms采样，不作精确指令计时。MemStats总分配14498.27MiB/22174178次，22.9403MiB/35086次每Present（前27.8372MiB/35481次，字节少17.59%），29自然GC/0强制。稀疏首写与屏外节拍的组合省工成立，不把所有正常收益全归一个函数。

稳态632 Present/20.030s，诊断31.553 FPS/45.00CPUms每帧，正常仍32.302/43.08。631/632/633阶段端点不同；inclusive均值Tick28.054、主发布20.328（前22.648）、节点3.460、标量0.762、renderer6.068ms。CPU总26.48s/20.07s墙钟：主发布10.04、普通节点worker3.90、PRE2发布2.23、renderer3.24、GC1.81秒，父子不可相加。节点worker中实际sample batch1.97、剔除Contains0.80、Reframe0.43秒；摘要2.04CPU秒分散在ModelPublication、PRE2绘制、过滤和ring等，不另取单个hash继续微调。完整GPU路径仍需要按实际消费者/状态驻留闭合，尚无独立GPU时间证据。

诊断拖动整笔153.37→133.53ms、16stamp119.84→114.78ms；服务端245.90→214.91ms，作者至Apply37.09→22.75、呈现尾87.42→77.37ms。矩形维护三次335.02→311.08ms，服务端370.58→335.70ms。small/drag/rect最大Tick39.45/48.14/56.53ms（前48.19/52.16/74.11）；三个等待入口编辑窗基本为分辨率内0，仅rect.weatherHostRound0.525ms。诊断改善不能替换正常矩形客户端和拖动Undo的反向项；四窗没有恢复过程，不能由此解释1753.65MiB恢复峰值。

原件profile/xfsj-profile-r33、profile-overlay-r33、profile-{cum,comparison,pre2-state-allocs,pre2-publish,node-workers,digest-callers}-r33.txt及verification-summary.json。所有本批产品进程已由原驱动退出，无新失败/追加正常组，64WT已清。下一步先核现有Scene GPU计时与普通节点/PRE2全链计算/驻留方案，以GPU实际余量和CPU消费者决定施工；暂不授新产品修改，不宣称GPU迁移或综合优秀已完成。

## 第三十五批坡道消费者资格合同（2026-11-08）

根依据r31现有profile核源码：矩形PlanMaintenance0.35CPU秒，WPM重建0.17、physicalCliff0.12、rampClass0.11；list取样110ms全部落在pathing_terrain.go原197行的非坡道highRampPoint。该循环会从非坡道点扫描周围四格/重复角点，最后仅分A/B；isRampTile只累计R/S，未标记0x10的角不可能贡献结果。缓存当前已在每块及2×2细格复用，优先省这一整段无消费者的邻域分类，不先改成更多cache或跨Stage复用。原件profile-rect-ramp-class-r31.txt及profile-rect-maintenance-r31.txt，不另跑诊断产品。

实际消费者还包括canBlight、cliffAuthor.physicalCliff和clearInvalidRamps。根已核后两者各在本次作者点/格新建kernel，判定期间不改ramp位；荒芜候选只改0x20，不改变0x10/层级。无新增缓存，仍读当前pointPlan或冻结Stage；现原类算法给有效输入的R/S结果可保持。未标记角的A/B仍供完整rampClass/rampOrientation等入口使用，不能删类或改全局算法。

- 新A GPT-6.1 Sol/max在tmp/wt/perf-pathing-ramp-gate、分支codex/perf-pathing-ramp-gate实施。只改pathing_terrain.go的isRampTile：沿terrainCorners原序读取本角ramp位，未标记时不调用rampClass；标记角仍走完整原分类、R加1/S加2与原any/score规则。保完整point投影及实际坏读传播，不加nil兜底、预热、全图扫描、持久缓存、并行框架或新预算。
- 不修改highRampPoint/rampRank/rampClass/rampOrientation的算法，不缓存可变作者结论，不改WPM六位、四层/计数、VisitedCells/Selector1Changed、Native前缀、历史/保存写集。没有R/S消费者的非坡道邻域不再额外读取；真正标记角所需邻域的未知数据仍按原错误拒绝。实际四角读取保持，不能将未知ramp位当作未标记。
- 新精简TestPathingRampTileSkipsUnmarkedClasses使用现真实Doc/Stage与独立参考：无标记平地/高差、混合R/S/非坡道角与边界输出保持，确认无标记时不再访问无消费者邻点；真实标记所需坏读仍拒绝，旧冻结源不变。不以耗时或生产helper返回值生成expected，不改旧测试预期，不另造大矩阵。
- 根集中CPU一次七父：新父、TestR2PathingFullTerrainColdReference、TestMaintenancePathingQuadReuse、TestR21MaintenancePathingBoundsLowSixAndSelectorFeedback、TestR14WaterThreeCachesStagesAndNativeReference、TestR8BlightOrderEligibilityAndBoundedPatch、TestR10CliffNativeTail。主线仅app.TestR21ControllerPathingMaintenanceAndWarmTail组合。无新并发/race/全套；首错保留并打回实施者，修因后只复验受影响项。
- 根正式build-r34/combined-r34沿既有实图、三类HTTP编辑/历史/恢复/保存冷开与三机位；重点比较作者PlanMaintenance、服务端编辑与正常FPS。正常结果提交后profile-r32复用24阶段/28替换四窗，核非坡道邻域退出CPU栈与下一大头，不先开展下一个微优化。

GPU判断：现调度每块同步消费VisitedCells/Selector1Changed再决定脏位，Stage也逐执行冻结。直接逐块GPU读回会引入宿主同步；本批删除实际无消费者的分类，CPU收益先实测。整体GPU批处理需另立作者反馈/来源与读回合同，当前不据静态推测断言无收益。tmp额度2GiB；Go1.26.0/遥测off及固定FW临时modfile沿用。A只施工/格式化，根测试/合并/清理；config/原图/用户文件/旧拒绝清理目标与正式证据保持，不push/tag。

实施与组合（2026-11-08）：A源3e081fc7304fecc4a2c7c9a08a6d508983bd38ce→主线18f0c5f，仅isRampTile七行差异与115行新父。根核四角原序/完整point投影及原R/S计分；无缓存/类算法/其它入口变更。新夹具用真实Native与冻结Stage、独立r2参考，声明混合S/R/B、单S与最大边界单R；同一未知ramp位分别放在无消费者邻点、真实坡道必要邻点及本格四角，核不读/拒绝和旧Stage保持。根七父32子CPU首次全过0.599s；主线宿主维护/暖尾Native false/true两子首次全过，包0.617s。stderr空、退出0，无race/全套。

原件pathing-ramp-gate-cpu-r0.*、combined35-r0.*含实际source/status/command/go-env。暂存仅两白名单文件，合并后新WT干净标准Git移除，累计63；分支/证据/旧拒绝清理目标保持。正式build-r34/combined-r34及profile-r32尚待，不以源码省工或局部CPU通过代替实图收益。

正常实图（2026-11-08）：正式74a5722/perf-pathing-ramp-r34，combined-r34首过。600 Present/20.150s，29.776 FPS（前31.101，低4.26%）、48.96CPUms/帧（多1.16）。矩形apply客户端503.05→400.10ms、服务端367.75→343.37ms（少24.38，6.63%），作者206.84ms、作者至Apply31.87、呈现尾104.65ms；Undo服务端314.03→348.13ms反向，Redo316.63→311.91ms。拖动apply客户端381.11→385.46ms、服务端242.25→249.62ms反向；作者115.24→125.21ms，作者至Apply46.67→33.91、呈现尾80.34→90.51ms。拖动Undo服务端141.15→113.88，Redo108.39→115.26ms，未同向。小笔画客户端apply/Undo/Redo中位0.186/0.186/0.157s，服务端0.0760/0.0831/0.0832s；不能用矩形单项改善宣称综合提升。

冷开10.228s（多0.360）、SaveAs1.825s（多0.011）、稳态Private1488.085MiB（多14.87）、最终/峰值1652.05MiB（峰值少16.99），rect末1485.33MiB。仍同图/机位、新PID、暖10秒/两窗10秒、原100ms轮询，无并行构建测试、未清OS缓存。单次观察不作统计显著或全因果判断，帧率反向如实保留；先提交再新profile核热点，不以静态逻辑排除实测变化。

HTTP三类编辑/历史/恢复/新帧、保存审计和同EXE新PID冷开通过。9927点变化，仅doo/w3e/wpm变化，3110成员无增删/内部变化，前缀/写集保全、冷开全点相同。返回/冷开各128项Scalar，sample1466/44、revision35/1。默认/广角/返回发射器29/292/29、绘制19/25/19、存活5977/4737/4685；完整稳态6710模型/21349发射器/311478存活/429572槽。三PNG根已看未见明显新增缺失，非全视角/持续长笔画/原机像素或独立GPU时间保证。原件build-r34/build-result.json、profile/xfsj-combined-r34/{result,save-audit}.json及normal-summary.json。下一profile-r32沿24阶段，未授权额外正常对照或下一产品改动。

阶段后profile-r32（2026-11-08）：source7d1db8f、产品18f0c5f，沿24阶段/28替换四窗首过，无签名适配。矩形三次PlanMaintenance370.54→335.02ms（少9.59%，均111.67、最大127.35），采样CPU0.35→0.32s，WPM重建0.17→0.13、physicalCliff0.12→0.03；rampClass本窗未获样本，不能写成严格零执行。Topology0.09s仍为大头之一。drag四次维护204.76→197.08ms（均49.27），small十二次194.47→206.84ms反向；整笔167.27→153.37ms，16stamp110.40→119.84ms。最大Tick small/drag/rect48.19/52.16/74.11ms（前51.74/61.01/62.72），矩形主线程仍有反向长帧。

诊断服务端apply small70.61→78.61ms、drag252.20→245.90、rect359.19→370.58ms，各方向不能替代正常。稳态586 Present/20.006s，诊断29.291 FPS/47.14CPUms每帧，正常仍29.776；主发布21.588→22.648ms、节点3.402→3.624、renderer6.055→6.185，Tick30.514ms。两个稳态窗PlanMaintenance/FX维护均零调用，新增分类门不在该采样稳态路径，但不能由此替代前后实际对照。分配27.8372MiB/35481次每Present、32自然GC/0强制，588阶段与586Present端点不同；CPU总27.21s/20.08s墙钟，主发布10.16、节点worker4.17、PRE2发布3.19、renderer3.23秒，inclusive不可相加。

根追加一次窄稳态对照的依据：正常FPS低4.26%、诊断亦低约4.05%，且慢在未修改的主发布阶段；需要区分两版当前同条件表现。直接复用已验xfsj-steady-profile.py的normal模式（根已读实际两窗/无edit主流程），无需新工具或重构；顺序当前74a5722→前版5731b63，各新PID暖10秒/两窗10秒，源为各正式EXE。只采真实Present/进程CPU/内存与帧状态，不重复编辑、保存、截图/冷开、CPU集合；不并行编译/其它产品。小样本和顺序偏差保留，不把窄组与完整正常中位混合，完成后停止同点追测。

原件profile/xfsj-profile-r32、profile-overlay-r32、profile-{cum,comparison,rect-maintenance,rect-ramp-class}-r32.txt；list无样本提示归采样结果，不是产品失败。当前渲染大头仍主发布，后续优先评估这一整段实际计算/共享/CPU-GPU消费者，不沿坡道剩余查询继续微调；具体下一产品合同尚未审定。

追加正常稳态对照（2026-11-08）：未修改xfsj-steady-profile.py，顺序当前74a5722→前版5731b63，各新PID暖10秒/两窗10秒，零编辑命令、无保存/采样/并行构建。当前635 Present/20.047s，31.675 FPS、45.84CPUms/帧、Private均1461.62MiB；前版642/20.126s，31.899 FPS、42.76CPUms/帧、Private1479.66MiB，两个Render.LastError均空。FPS差异缩至约0.70%，不支持把原完整组4.26%差异视为稳定补丁损失；但当前CPU每帧仍多3.08ms，不能宣称完全无回退或把全部变化归为噪声。小样本与当前先跑的顺序偏差保持，完整29.776 FPS不被此窄组替换。

原件profile/xfsj-ramp-steady-{current,prev}-r0/result.json与对应console，verification-summary.json单列steadyFollowupAfterThirtyFifth；不并入完整正常结果中位。该追加点已结束，不再追测同点。后续从新profile的主发布22.648ms整体路径与真实CPU/GPU消费者开始，WPM分类的剩余小查询延后。新WT已清、临时产品均由原驱动退出，未授权下一批实现，不关闭整体性能目标。

## 第三十四批稳定效果维护合同（2026-11-08）

根复用r30现有CPU/allocs，不追加产品运行：拖动Controller.apply采样0.12CPU秒，其中maintainEffects0.07、Renderer.Apply0.03；FX维护分配183.09MB，其中authorValues52.04、freezeEffectObjects44.35、BeginStep29.40、scalarChanges23.06。矩形FX维护0.04CPU秒，仍含全目录/附件与两次ribbonCounts。采样粒度10ms，inclusive不可相加；既有wall阶段maintainTerrain是作者地形维护，不是maintainEffects，不能把四次211ms归给FX。原件profile-drag-{apply,fx-maintain,fx-allocs}-r30.txt、profile-rect-fx-maintain-r30.txt。

根核实际调用：maintainEffects在每段Apply重新构造全对象map和值列、克隆PRE2/原型/绑定、同步所有附件；同源World/Appearance只改effectModel值，没有粒子构造/退休。syncAttachments对已有同源子树只续用实例，真实变换在下一publish取父pose。globalStep、publish/reframe、retire均先beginEffects后才读写/冻结系统；没有维护后直接按新revision导出PRE2快照的生产调用。真实系统事件无需为纯作者元数据推进空候选，下一实际发布仍创建完整新stamp；旧lastBundle因revision/order不同不能冒新帧。

- C复用pre2_preview_app（Sol/max），新独立tmp/wt/perf-effect-maintenance；只改上述三文件。保maintainEffects原FIFO、Doc/Revision/Order、完整7B/Native前态和回滚、planChunk及水创建状态。沿原operations顺序判断：只有受影响块旧模型与本次plan都为空，岸浪才不发生实例生命周期；真实操作trace仍按原ordinal/Created/Cells记录，不因空实例省掉调度接纳。
- 稳定普通路径不处理Upsert/Remove或非Update显式事件；Updated必须同ObjectID/asset/source/ShadowOnly，当前真实效果行与冷定义仍匹配。已有同源效果只按原war3ModelWorld/Appearance更新独占值列，无效果普通对象只走既有scalarChanges；只有实际需要改变效果行时才clone值列，零更新复用原表。缺失应有的效果行、来源/成员变化以及真实岸浪构造/退休回原完整路径，不扩大为错误兜底。保持原冷资源坏读错误，不能当无效果处理。
- 稳定路径保scalarChanges和rebaseWeather；全部成功后才接纳对象/标量及revision/order/schedule。省整个PRE2 BeginStep、原型/绑定map、随机事务、全附件同步和构造报价；不写r.system或重标旧snapshot，不改粒子/附件/PREM/事件子树、nextID或随机状态。不加缓存、锁、goroutine、公共DTO或新额度。真实生命周期原路径保持；旧值列/快照不可原地复写。
- 新精简TestEffectMaintenanceStableLifecycle用已有真实编译/安装/发布夹具，覆盖纯地形/零效果更新、同源World/Opacity及旧帧不变、实际成员或来源变更仍构造/退休、坏前态或资源失败零接纳；验证随后真实发布/暖恢复的身份与实例延续，不用耗时断言。可借现R46与附件/PREM夹具，不写档案内容expected、不改旧测试预期。
- 根集中CPU一次五父：新父、TestOrdinaryFrameBindingsReuseAndInvalidation、TestR13ShoreLocalRebuildPureGeometryAndBudgetRollback、TestR71HostNativeWeatherLifecycle、TestR95PREMOwnEffectsLifecycle。无新并发，不加race/全套。源审后主线组合仅TestBrushStrokeMatchesSeparateCallsAndRollsBack、TestR3ControllerModelRecoveryPreservesClockAndWholeTail。失败保原件、打回C，按受改范围复验。
- 正常build-r33/combined-r33沿既有原图、三类HTTP编辑/历史/恢复/保存冷开和三机位；重点比较正常拖动服务端/作者至Apply/呈现尾与Undo，不以分配减少替代交互收益。正常结果提交后profile-r31四窗复用现23阶段，可追加一个maintainEffects计时口区分作者维护，旧profile只作CPU/分配比较。后续方案据新热点决定，不同时扩大整笔多revision Plan合同。

本批先删除CPU侧无消费者的冷生命周期工作；搬到GPU既不能省CPU对象目录又增加同步，不是这一热点的合适解法。GPU驻留粒子/节点仍属独立候选，未实现也未否定。tmp额度2GiB，原Go1.26.0/遥测off、固定FW临时modfile；C只实施，根测试/合并/清理。原图/config/用户文件/旧拒绝清理目标及正式证据保持，不push/tag。

实施与组合（2026-11-08）：C源ee64554679ffdc28f19c05ad7449a10e0e64a7ac→主线ec2696a，共三文件237行新增。根核稳定分支位于原Native/7B/planChunk之后；逐显式事件沿原最后Updated值处理，完整World/Appearance按float bits比较，仅真实值变化clone，空岸浪仍按序trace/删除空键。原系统/原型/绑定/附件不动，scalar/weather成功后才发布作者元数据；坏冷源回完整路径报原错误。新116行真实夹具到达空岸浪、同源变换/零变化、坏源7B回滚、后续完整stamp发布、暖重送和换源构造退休断言，旧帧与实例保持。

根集中五父七子CPU首次全过，包1.097s；主线两父组合首过0.884s，stderr空、退出0。无新race/全套。原件effect-maintenance-cpu-r0.*、combined34-r0.*含source/status/command/go-env，实际遥测目录仍原off路径。暂存仅三白名单文件，合并后新WT干净标准Git移除，累计62；分支/证据/旧拒绝清理目标保留。此为局部正确性，正式build-r33/combined-r33与阶段后profile-r31尚待。

正常实图（2026-11-08）：正式5731b63/perf-effect-maintenance-r33，combined-r33首过。626次Present/20.128s，31.101 FPS（前31.866，低2.40%）、47.80CPUms/帧（前46.34，多1.46）。拖动服务端apply309.62→242.25ms（少67.36ms，21.76%），作者116.58→115.24ms、作者至Apply104.75→46.67ms、呈现尾88.28→80.34ms；但客户端375.72→381.11ms，多5.38，outsideServer66.10→138.85ms，不把全差值归于轮询。拖动Undo服务端108.14→141.15ms反向，Redo124.11→108.39ms。矩形apply服务端346.64→367.75ms反向，Undo334.38→314.03、Redo342.20→316.63ms；本批不能称全部编辑无退化。

小笔画apply/Undo/Redo客户端中位0.141/0.154/0.154s，服务端0.0834/0.0793/0.0857s；拖动客户端0.381/0.242/0.155，矩形0.503/0.381/0.390s。冷开9.867s（少0.282）、SaveAs1.814s（多0.055）、稳态Private1473.215MiB（少5.075）、最终1667.29/累计峰值1669.04MiB（峰值少36.34）。仍同图/机位、新PID、暖10秒/两窗10秒、原轮询，无并行编译测试、未清OS缓存；单次观察不作统计显著/全因果判断，旧恢复峰值根因未被证明。

HTTP三类编辑/UndoRedo/恢复、新帧、保存审计及同EXE新PID冷开全部通过。9927点变化，3110成员无增删/内部变化，仅doo/w3e/wpm变化，前缀/写集保全、冷开全点相同。返回/冷开128+128项Scalar，sample1529/43、revision35/1。默认/广角/返回发射器29/292/29、绘制19/26/19、存活5986/4839/4723；完整稳态6710模型/21349发射器/310584存活/429475槽。根看三PNG未见明显新增缺失，非全视角/持续长笔画/原机像素/独立GPU时间保证。原件build-r33/build-result.json、profile/xfsj-combined-r33/{result,save-audit}.json与normal-summary.json。先提交本正常结果，再profile-r31，不以局部收益关闭整体目标。

阶段后profile-r31（2026-11-08）：source632d401、产品ec2696a，24阶段/28替换，新增整批maintainEffects，四窗首过。拖动同23次Apply墙钟127.95→62.67ms，FX维护23次合计16.88ms；采样Apply CPU0.12→0.05s，其中FX0.07→0.01、B Apply均0.03。FX分配差分183.09→30.15MB（约少83.5%），剩余标量列15.37、效果值列14.78MB；旧全对象map/冻结、系统候选和绑定冷复制退出这条路径。allocs仍受自然GC与采样滞后，10ms CPU采样不作精确指令计时。正常服务端与诊断Apply同向，局部省工成立，不外推全部编辑体验。

small 24次Apply115.64→37.44ms，FX3.67ms；rect六次138.86→105.29ms，FX7.00ms。最大Tick small/drag/rect51.74/61.01/62.72ms，前51.64/100.25/67.95。诊断拖动作者110.40ms、作者至Apply62.03、呈现尾79.77、服务端252.20（前289.56）；整笔190.24→167.27ms。矩形作者206.01ms、服务端359.19（前375.61），并未复现正常矩形反向，不据诊断覆盖正常结果。三个等待入口编辑窗基本分辨率内0，仅drag.weatherHostRound约1ms；未出现原百毫秒FX队列互等。

稳态611 Present/20.014s，诊断30.529 FPS/46.03CPUms每帧，正常仍31.101。阶段613/614端点不同；inclusive均值Tick29.151、publish21.588（前21.571）、节点3.402、标量0.796、renderer6.055、Capture0.822ms。稳态没有FX维护，分配27.6992MiB/35296次每Present、33自然GC/0强制；这次不以编辑省工冒充稳态渲染提升。CPU总26.92s/20.07s墙钟，主发布10.23、普通节点worker4.08、PRE2发布2.99、renderer3.28秒，父子不可相加，无独立GPU时间。

下一热点按编辑优先重排：drag四次PlanMaintenance204.76ms（均51.19），rect三次370.54ms（均123.51，最大140.68）；已明显大于FX尾。矩形采样PlanMaintenance0.35CPU秒，调度0.34，其中WPM重建0.17、Topology0.10。WPM flags0.16，physicalCliff/point各0.12、rampClass/highRampPoint约0.11为重叠调用栈，不能相加。根下一步核冻结Stage内分类的真实消费者、重复读取和selector反馈，优先整格/整块复用；不沿30MB残余继续微调。GPU并行需计Native/规则输入准备、CPU作者WPM接纳与读回同步，尚未审定迁移合同；稳态主发布仍是渲染大头，作为另一候选保留。

原件profile/xfsj-profile-r31、profile-overlay-r31、profile-{cum,comparison,drag-apply,drag-fx-allocs,rect-maintenance}-r31.txt及verification-summary.json。无新失败或追加正常组，所有本批产品会话已由原驱动退出，62WT已清。下一产品白名单待根确认，不把本批通过表述成综合目标完成。

## 第三十三批普通发布冷关联合同（2026-11-08）

根在r29原件继续细分（没有重跑实图）：普通节点worker5.64CPU秒中，clock.objects查找及完整asset比较约2.05s，延期资格0.57s、普通效果联查0.27s、Reframe0.36s、真实Prepare约1.85s。共同prepareSampleBatch包含普通与派生共2.21s，层级变换调用约0.94s、采样共享0.41s、矩阵分配0.20s。原件profile-node-source-r29.txt、profile-publish-source-r29.txt；采样行归属可能含相邻调用，作为路径排序而非逐指令精确计时。不能把5.64s全部视作可搬GPU的矩阵运算。

GPU边界已核当前model.vert：位置/法线按SamplePage矩阵在GPU变换；CPU仍形成节点stack/world及GEOS矩阵组。PRE2直接借NodePose.body.stacks，附件/PREM取NodeStack，灯/事件取NodeWorld；只迁矩阵会保留更大的目录联查，并引入这些消费者的读回或双份计算。GPU节点/粒子整体驻留保留候选，不据此判无效。work68“war3现代化优化.md”的静态几何驻留/硬件蒙皮方向与当前路径相符，不能再算未实施收益；其中必须100%复刻、默认54.89MB/200FPS及改造后300+FPS等静态预算/推测不采纳为本图性能证据，强制池/回收比例也不照搬。本批先减少更大的关联开销，采用共享冷元数据思想，不改GPU、矩阵算术或预览节拍。

根核playbackClock.objects生产写入仅冷add、显式播放patch、作者commit及clone，普通帧只共享；ordinaryResultIndex/effectObjectIndex在真实成员/来源变更时替换，候选clone共享旧索引。scalarTableFor从每个state.asset建立同源行，普通热候选不更改asset；真正Time/pose/相机/预览门仍每帧处理。因此可以按这三者冻结一次关联，替代每帧在多个消费者之间重复hash查找与同一完整源比较，而不是优化某个hash算术。

- C复用pre2_preview_app，在新tmp/wt/perf-ordinary-frame-bindings，白名单playback_clock.go、playback.go、node_runtime.go、scalar_runtime.go、effect_frame.go，新ordinary_frame_bindings.go和ordinary_frame_bindings_test.go；纯核/render/FW不改。playbackClock只持一个私有冻结关联缓存，键为当前ordinaryResultIndex/effectObjectIndex指针；对象锚被实际替换时清缓存，clone也清缓存，失败的作者/播放规划不提前清。add成功写入、非空commit、非空patch.anchors这三个写口统一覆盖；仅暂停/速度/global及空作者patch不引起无意义重建。
- 关联只持两个冻结索引、按普通行对齐的playbackAnchor值/来源匹配事实，以及ordinary→effect和effect→ordinary槽号；缺项沿旧语义用-1/false表示，不能降格实际坏来源。冷建可做必要map查找并计算原来源谓词，原消费者在原门处报告原错误，不提前新增错误或改变跳过顺序。该缓存不存Time、世界矩阵、state/result、hint、ModelAsset、整个Document或可写clock引用；不加新的generation/hash/额度/锁。仅同owner在parallelFrameRange之前建立，worker只读；候选失败可保这份同源纯元数据，逻辑结果仍只在完整发布成功后接纳。
- prepareOrdinaryNodes用对齐锚与原来源事实，仍执行当前times.resolveAnchoredTime、preF/播放代/延期与入镜检查；PRE2延期资格从本次d.objects.values对应槽读取，缺项用原零effectModel含义。prepareOrdinaryScalars未准备节点的路径复用同锚，混合publication从本次候选objects.values槽读取；原fullKey、实际Time与失败原子性保持。effect_frame普通效果循环按反向槽取本次ordinaryStates，保state.asset与实际model.asset的原比较、无节点/Legacy原ResolveClassicTime回退与候选顺序。不能缓存可变化的model.first/visibilityF/publication，也不改变共享取样、随机或Node/PRE2节拍。
- 旧FrozenModelTimes/HTTP查询、未知ID/代次/来源及renderer最终完整帧检查保持。旧结果与关联行不可原地改写，新的source/index/锚产生新缓存。R36/R34坏时钟夹具原为浅拷贝后直接替换objects（首次合同误记为clone，见下方失败更正），现改用真实clock.clone后再清锚，原缺锚拒绝及零接纳断言保持；R86as故意坏fullKey仍由原标量门拒绝。R84直接写clock.objects的seek改用现clock.commit传同一锚（不改时间/序列/预期），以走实际COW写口。仅以上三处旧夹具适配，不修改其它旧expected。
- 新TestOrdinaryFrameBindingsReuseAndInvalidation用现真实发布夹具，核暖帧复用、实际seek/源或成员变更后重建、clone缺锚错误、旧行保留，以及只有effect或只有scalar的缺项；跨两方向关联均须实际消费者使用，不能只测缓存内部数组。CPU一次七父：新父、TestOrdinaryPublishReuse、TestOrdinaryPreviewCadenceAndVisibleCatchup、TestR86asFrameResultDirectoryAndRoots、TestR84EventCrossingSpawnSplatPauseSeekHideReframe、TestR36HostLocalScalarHistory、TestR3ControllerWarmAddAndTransformKeepSparseAnchors。没有新增并发写/线程，不另加race或全套；首次失败保原件、修因后只复验受改项。
- 根组合两父TestR3ControllerFrameGoalsBindSimulationAndFreshSample、TestR3ControllerModelRecoveryPreservesClockAndWholeTail，再build-r32/combined-r32，沿原地图三编辑/历史/恢复/保存冷开及三机位。提交正常结果后23阶段profile-r30，比较主发布、节点worker及作者竞争；不可把缓存命中直接称FPS收益。临时profile签名如改变由根适配原生成器，不改产品埋点或口径。

tmp额度2GiB，Go1.26.0/遥测off及固定FW临时modfile；C只实施及授权CPU，根源审/集中产品验证/串行合并/新WT清理。原图/config/用户文件/旧拒绝目标与正式证据保留，不push/tag，不新建存档套件。

首轮夹具更正：ordinary-frame-bindings-cpu-r0七父中六父通过（含新真实发布父），R36/candidate_failure_budget_and_accepted_retry失败。根复核R36:394、R34:277实际均为bad := *clock，随后直接置空objects，浅拷贝保留了此前关联；原合同称其“经clone”不准确。实际生产锚写口均按本合同失效，新父的真实clone缺锚断言已通过。批准只把这两处夹具改为clock.clone及相应指针传参，仍置空objects并保原错误/零发布断言；生产不加map形状预检。r0原件保留；仅复验R36该子和同因R34/logical_abort_budget_and_rng_rollback，其它已过范围复用原源与r0，不重跑七父或全套。

实施与组合：C源76582f2→31e8118，六个应用生产文件（含48行冻结关联）、150行新父及三处旧夹具改口。根核关联在并行准备之前建立，原anchor/source匹配事实分列，两个方向均取本帧值列，缺项维持原语义；times所持frozenClock不额外持关联，真实锚写口/clone清缓存，两index变更重建，旧行不改。新父实际Game普通槽0与FX槽1错位，含仅FX/仅scalar，真正发布/延期/seek/换源/移除验证各消费者及旧节点保留。r0六父与14子通过、仅上述R36子失败；生产未再修改，r1只复验R36/R34两子，包0.772s、退出0。根31e8118的帧回执/完整暖恢复尾两父首过0.548s。原件ordinary-frame-bindings-cpu-r{0,1}.*、combined33-r0.*及source/status/command/go-env；未加race/全套。新WT已干净标准Git移除，累计61，分支/证据保留；build-r32/combined-r32尚待。

正常实图：246175d正式perf-ordinary-bindings-r32，combined-r32一次通过。638次Present/20.021s，31.866 FPS（前29.185，高9.19%）、CPU46.34ms/帧（前51.07，少4.73ms）。小笔画apply/Undo/Redo中位0.159/0.170/0.152s，拖动0.376/0.244/0.259s，矩形0.460/0.389/0.405s。小笔画/矩形服务端apply从0.0925/0.3764降至0.0814/0.3466s，少11.08/29.80ms；拖动服务端0.2549→0.3096s多54.69ms（21.45%），作者0.1065→0.1166s、作者至Apply0.0695→0.1048s、呈现尾0.0789→0.0883s均反向。客户端拖动虽少25.47ms，不能掩盖此服务端回退。drag Undo客户端多87.16ms而服务端少23.55ms；rect Undo服务端多16.66ms。保原轮询/状态检查口径，先记录完整结果，不以FPS改善代替编辑验证。

冷开10.150s（多0.166）、保存1.760s（少0.026）、稳态Private1478.29MiB（多16.98）、最终/峰值1705.38MiB（多107.16）；rect末1470.68与前1473.29接近，recover后升至1705.38。本批有新增冻结关联，不能排除持有影响，也不能凭单次把峰值全归给它。原同图/机位、新PID、暖10秒/两窗10秒、无并行构建测试、未清OS缓存，不作统计显著或单因结论。HTTP三类编辑/历史/恢复、新帧、保存审计及新PID冷开通过；9927点变化，仅doo/w3e/wpm变化，3110成员无增删/内部变化、前缀/写集保全、冷开全点相同。返回/冷开各128项Scalar，sample1535/45、revision35/1。默认/广角/返回29/292/29发射器、19/27/19绘制、存活5995/4932/4842；完整稳态21349发射器/6710模型/310033存活/429705槽。三PNG根已看未见明显新增缺失，非全视角/持续长笔画/原机像素/独立GPU时间保证。原件profile/xfsj-combined-r32/result.json、save-audit.json、build-r32/build-result.json、normal-summary.json。提交后更新profile-r30，优先核冷关联省工与拖动服务端反向，不先分派新小优化。

阶段后profile-r30：sourceb9c93eb、产品31e8118，23阶段/27替换四窗首过，仅按新源适配节点/标量两个prepare签名。inclusive主发布24.185→21.571ms，节点4.439→3.392、标量0.889→0.787，renderer6.038→6.007ms；普通节点worker CPU5.64→4.34秒，帧数569→617，说明实际联查省工而非仅改变计时点。稳态20.131s/617 Present，诊断30.649 FPS/47.96CPUms每帧，正常仍31.866；617/618端点不同，父子不相加。分配17034.55MiB/21706190次，27.6087MiB/35180次每Present，33自然GC/0强制，恢复峰值不在该四窗。

最大Tick small51.64、drag100.25、rect67.95ms（前51.32/108.05/71.28），拖动/矩形三个新增等待入口仍为计时分辨率内0。drag整笔203.29→190.24ms、16 Stamp119.75→115.64ms，服务端303.81→289.56ms，作者至Apply101.88→90.58ms；这与正常服务端多54.69ms相反。rect服务端369.08→375.61ms、三次维护356.32→365.98ms未同向。当前拖动CPU中queueRenderDelta/BindTerrainPlan未命中样本，不据此认定其无成本，也不凭100ms Tick的缺口猜测锁根因。原件profile/xfsj-profile-r30、profile-cum-r30.txt、profile-drag-tail-r30.txt及verification-summary.json待同步。

针对本次新变更的明确回退追加一次正常对照：复用现xfsj-drag-compare.py，不改驱动，仅以前正式3585011和当前246175d各新PID、暖10秒、相同三次16点raise/Undo/Redo/Reset，串行完成。槽为bindings-drag-prev-r0与bindings-drag-current-r0；不含新的稳态/小笔画/保存/截图，约一分钟，比重建诊断或两次全链成本低。它是本批正常与profile方向冲突的补证，不重测已收口的旧批收益；只观察中位/范围及job阶段，不宣称统计显著。完成后再决定下一主热点。

追加对照结果：两版各12命令通过且全部回原点，前源3585011、后源246175d。apply客户端三次前390.85/354.45/380.74ms、后352.16/432.15/400.89ms，中位380.74→400.89；服务端前281.35/255.21/297.58、后323.54/346.84/274.12ms，中位281.35→323.54（多42.19ms，15.00%），回退仍出现。作者中位110.16→121.11ms、作者至Apply90.98→102.14ms、呈现尾77.73→97.69ms；各分项中位不能相加当同一次运行。Undo服务端116.71→129.98ms、客户端171.05→235.98ms；Redo服务端155.08→121.60ms、客户端264.65→265.74ms。小样本及前后顺序保留，不作统计显著推断，但不再把正常拖动反向当已排除偶然波动。原件profile/xfsj-bindings-drag-{prev,current}-r0/result.json与同名console，verification-summary.json.dragFollowupAfterThirtyThird。

下一阶段优先编辑关键路径。本批的帧率/CPU收益保留为可组合结果，不能抵消已复现的拖动回退。现runBrushStroke作者部分虽原子，完成后仍把16段同体delta逐一送Apply；mergeStrokeDeltas目前只用于回执。r30拖动窗含23次app.apply（含历史与维护），累计127.95ms，最大Tick100.25ms，不能把该累计值全归本次apply或当作同一帧。根下一步核是否可按完整作者终态合并渲染尾、减少重复目录/派生准备，同时核作者期间屏外预览竞争；先确认真正依赖和资源/历史边界再分派，不直接加负载开关或删中间必要语义。停止追加相同正常组，恢复峰值仍作较低优先级未证项。

## 第三十二批作者与预览分离合同（2026-11-08）

r28已经证明只去掉modelFrameResult队列会把等待移到天气/时钟：矩形beginHostRound最长171.14ms，drag.weatherHostRound93.55ms，真实矩形作者/历史0.43CPU秒、维护0.33CPU秒，主发布24.052ms/帧。根核Controller.New要求Options.Random与Runtime.random同指针，authorOpenOptions沿此指针交Document；worker普通作者switch及整笔stroke再统一包r.run，连不使用随机的offset也等FX。kkwerand.Process本身已有事务mutex，只有噪声/随机材质/结构等实际需要者Begin；高度offset与普通raise不需要它。FX准备/构造则读r.random。原生单一CRT模拟把两种独立产品用途捆在一起，是本批解除的整体边界，不再逐个绕过宿主入口。

作者仍由Controller.worker及Document锁串行，继续使用外部Options.Random的同一身份、MSVCRT算法、按命令的实际抽词次序与Commit/Abort。每个实际ProcessRuntime首次构造时，从作者流当前已提交状态分出独立预览流；不消费作者词、不再读宿主seed、不每Doc或Recover重建。之后FX/粒子/天气等原有消费者保持各自算法和原先FX内部顺序，预览抽词不再改变未来地形随机结果；允许二者相互穿插关系与旧原生CRT不同，随机视觉形态保持同类近似。该当前合同取代旧作者/FX共用单流、作者必须占FX票的范围，不放松真实编辑、保存和生命周期。

- A新Sol/max在tmp/wt/perf-preview-random-fork，新增Process.Fork() (*Process,error)：原Ready门后借原mutex复制当前已提交state到独立、就绪的Process；不复制mutex、不抽Next15、不调用SeedSource、不暴露seed/state或重播种入口。它是一次运行域分离，不是按帧/按Doc克隆。更新同文件必要过时注释，新process_fork_test.go以原字面41/18467/6334向量证明父子独立、Commit/Abort与源仅调用一次，分叉等待在途事务完成后取得已提交状态；不用新随机实现或大样本统计。CPU一次新TestProcessForkIsolation及TestR8ProcessRandomMSVCRTAndSeedSource、TestR8ProcessRandomCandidateCommitAbortAndSharing；race仅新父。
- C复用pre2_preview_app，在tmp/wt/perf-author-preview-separation。ProcessRuntime新增私有authorRandom保存构造参数；既有random改持一次Fork结果。仍按原作者指针登记byRandom、同指针复用同Runtime、原trusted ticks与closed重用拒绝保持；复用时不得再Fork。Controller.New的身份门对authorRandom，authorOpenOptions保持原Options.Random，不改变cmd启动和公开Options形状。其它FX消费者继续用r.random，真正FX/天气/安装/维护/退休保原r.run FIFO。
- 新私有runAuthor仅在原调用处保nil runtime、ctx取消及closed错误门，直接执行原作者闭包，不取FX票、不增加第二线程/锁/队列/额度。只替换worker作者switch与runBrushStroke两处，整笔begin/stamp/end/Commit/Abort及逐点取消保持原顺序；渲染预留、delta尾/State发布、Doc/Revision/generation/lease和最终新帧完成保持。其它r.run入口不改。作者读取动态Prepared已有c.mu短锁快照，资格清单是atomic冻结指针，作者Plan/历史用Document私有状态；不让FX读未提交的笔内地形。
- C生产白名单为process_runtime.go、controller.go、brush_stroke.go；sceneimport/capabilities.go只把WithLegacyHeight注释中的宿主FIFO改为作者worker（实际CAS及政策逻辑不动）。新author_preview_runtime_test.go证明真实FX构造/发布不推进作者流、作者随机提交不推进预览流、同作者复用/暖恢复不重置；通道控制实际FX事件/预览随机事务占用期间，真实作者命令仍能完成作者提交而不冒新帧完成。保取消/关闭和错作者绑定拒绝。
- 旧测试适配只限必要的所有权断言：effects_integration_test.go的R13、material_domain_r29_test.go的R29把FX随机观测指向owner.random，保所有固定数值/错误/来源预期；shore_game_r32_test.go的FX helper返回owner.random；random_binding_test.go保作者指针不变并检查独立预览绑定。brush_stroke_runtime_test.go从旧“FX等待整笔”改核FX可在两stamp之间执行且只见已发布State，作者提交/取消后继续核完整地形/寻路/尾/历史，旧票数预期按新合同移除。history_budget_test.go仅更新原注释，原并发读行为不改。不为本轮改其它旧expected，必要超白名单先回根。
- C CPU一次八父：新TestAuthorPreviewRuntimeSeparation、TestBrushStrokeRuntimeBatchAndCancellation、TestR8ControllerProcessBindingAndRecovery、TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort、TestR29EffectsMaterialDomainCrossSourceAndWarmRecovery、TestR32ShoreSlotsRandomLifecycleAndRecovery、TestTerrainGlobalControllerOffsetUndo、TestAuthorConcurrentReadsAndRuntimeFIFO。race只新父/整笔取消/并发读三父，保首次失败与原因、针对修复复验，不跑全套。A依赖由根先合，C再接入并执行授权测试，性能与产品仍根串行。
- 根组合仅R34标量所有权恢复与R46节点接纳恢复两父，再build-r31/combined-r31，原实际地图三编辑/历史/恢复/保存新PID冷开及三机位，不用随机画面逐像素等价当视觉要求。提交后23阶段profile-r29检查所有宿主等待与编辑阶段；若只把等待转为CPU竞争，按真实结果处理，不因并行名义宣称收益。实际GPU时间仍缺，当前瓶颈是CPU所有权互等，GPU粒子驻留候选保留、不把这个结论推广为GPU无效。

本批tmp额度2GiB；原Go1.26.0/遥测off/固定FW临时modfile，两个新WT不改占位或建junction。根调研/合同/源审/集中验证/串行合并清理，子代理只实施与授权定向验证。原图/config/用户文件/旧拒绝目标/正式证据保持，不push/tag。

A接入：源1ea679f→a2d9f69，Fork按现Process mutex读取已提交state，不复制锁或抽词；只改同文件必要注释，新增77行测试。固定41/18467/6334向量核在途事务后的分叉、父子独立Commit/Abort及单次SeedSource。CPU三父首过0.188s，race新一父1.232s，退出0、stderr空；原件preview-random-fork-{cpu,race}-r0.*含实际源/状态/命令/环境。A新WT已干净标准Git移除，累计59，分支/证据保留；C接入同依赖后继续，尚无应用或性能结论。根另核Tick仅读原子State、Capture沿renderer旧接纳帧，原renderReserved/strokeFeeding门保护worker边界刷新，未加新busy机制。

C接入与组合：源1cdef6e→45f0deb，三个应用生产文件接线及一处政策注释，新增163行隔离用例、六个旧测试文件作合同指定适配。根核首次Fork在原byRandom复用检查之后，authorRandom绑定未替换Options.Random，runAuthor只接原两作者闭包，真正FX入口不动。新父真实FX安装回调占着FIFO和随机事务时，Controller的荒芜笔刷提交地形尾而不标呈现；真实预览发布不推进作者、作者推进不改变FX，复用/暖恢复及取消/关闭保原门。整笔Noise用例在两stamp间真实publishEffects且State仍为旧已发布版本，完整提交/取消的地形WPM、历史与尾收口不变。R13/R29/R32只换FX观察流，原数值未改。C CPU八父11子首过0.664s、race三父1.851s；根45f0deb的R34标量所有权恢复/R46节点接纳恢复两父首过0.997s。原件author-preview-separation-{cpu,race}-r0.*、combined32-r0.*及源/状态/命令/环境，未扩全套。C干净新WT标准Git移除，累计60；本批build-r31/combined-r31尚待。

正常实图：3585011正式perf-author-preview-r31，combined-r31一次通过。585次Present/20.045s，29.185 FPS（前28.967，高0.75%）、CPU51.07ms/帧（前51.92）。小笔画apply/Undo/Redo中位0.151/0.244/0.185s，拖动0.401/0.157/0.261s，矩形0.483/0.390/0.484s。服务端apply小笔画0.0925s基本同前0.0926；拖动0.3064→0.2549s少51.45ms（16.79%）、矩形0.4175→0.3764s少41.07ms（9.84%）。拖动呈现尾0.1107→0.0789s、矩形0.1841→0.1023s；矩形作者0.2074→0.2177s、作者至Apply0.0260→0.0565s反向。drag/rect客户端多41.83/28.96ms，作业区间外多93.28/70.03ms，包含原轮询/状态检查但不能全归轮询；小笔画Undo客户端多90.73ms、服务端多27.93ms，拖动Redo服务端多18.01ms，不能称全部编辑改善。

冷开9.984s（多0.102）、保存1.786s（少0.099）、稳态Private1461.31MiB（少14.725）、最终/峰值1598.22MiB（少18.75）；rect末1473.29、recover后1598.22。没有额外池/分配优化，不把内存波动全归给本批，恢复峰值根因仍未证。同图/机位、新PID、暖10秒/两窗10秒、原计时、无并行构建测试且未清OS缓存，单次观测不作统计显著/全因果结论。HTTP三类编辑/历史/恢复、新帧、保存审计及新PID冷开通过；9927点变化，仅doo/w3e/wpm变化，3110成员无增删/内部变化，前缀/写集保全、冷开全点相同。返回/冷开各128项Scalar，sample1444/40、revision35/1。默认/广角/返回29/292/29发射器、19/27/19绘制、存活5980/4850/4779；完整稳态21349发射器/6710模型/311279存活/430022槽。三PNG根已看未见明显新增缺失，非全视角/持续长笔画/原机像素/独立GPU计时保证。原件profile/xfsj-combined-r31/result.json、save-audit.json、build-r31/build-result.json与normal-summary.json。先提交结果再23阶段profile-r29，不先凭正常呈现尾改善宣布消除等待。

阶段后profile-r29：source4e3002b、产品45f0deb，原23阶段/27替换四窗首过。beginHostRound/modelFrameResult/weatherHostRound在三个编辑窗均为计时分辨率内0，原drag天气93.55ms、rect时钟171.14ms/总465.22ms不再出现。最大Tick small42.84→51.32、drag122.17→108.05、rect233.66→71.28ms（矩形少69.50%）；拖动仍有长帧，不能称交互完全平滑。drag 16 Stamp93.55→119.75ms、整笔174.16→203.29ms、作者至Apply96.21→101.88ms；呈现尾115.36→82.18ms，服务端306.19→303.81ms在此诊断仅小幅改变。rect作者187.85→203.28ms、作者至Apply26.54→66.00ms，呈现尾185.11→99.81ms，服务端399.50→369.08ms，三次维护370.67→356.32ms。无等待后作者耗时增加是CPU竞争候选，不能把单次差值全归调度、GC或轮询；正常结果继续单列。

稳态20.128s/569 Present，诊断28.269 FPS/52.86CPUms每帧，正常29.185；569/570端点不同，inclusive均值发布24.185ms（前24.052）、节点4.439、标量0.889、renderer6.038，几乎未改主计算路径。分配15861.81MiB/20223177次，27.8766MiB/35542次每Present，31自然GC/0强制。CPU总28.47s/20.16s墙钟，主发布10.34、节点并行worker5.64、PRE2发布3.03、renderer3.07；父子不可相加。矩形2.50CPU秒/1.39s墙钟，worker0.87（作者0.50、维护0.37）；作者/维护拓扑合0.24、WPM重建0.16仍是编辑成本。原件profile/xfsj-profile-r29、profile-cum-r29.txt、profile-worker-r29.txt及verification-summary.json；四窗不包括恢复峰值归因或独立GPU时间。

下一范围决策：整体队列分离已达到消除这处长等待的目标，停止修改队列入口。编辑优先仍保持；作者/预览现在同时占CPU，下一步优先核24.185ms主发布，尤其普通节点worker5.64CPU秒/20秒的实际矩阵消费者，把仅服务GPU绘制的工作与PRE2/附件/事件等必须CPU消费的工作分清，评估共享取样与GPU驻留带来的整段收益。已有顶点shader蒙皮不等于矩阵准备已在GPU，也不证明继续迁GPU有效；须从当前上传、同步、冻结旧帧和暖恢复链确认。参考work82的共享/局部更新思想保持采用，原生全局CRT耦合已明确舍弃；不沿单个map/hash余项先施工。未给新的产品白名单，不运行新大矩阵或再复测本批已定位等待。

## 第三十一批宿主结果确认合同（2026-11-07）

第三十批之后的窄诊断使用08eebc7源码、23阶段/27替换EXE。r0沿用四窗标签而只发送drag请求，探针顺序等待steady导致握手超时；已打开原图但0编辑命令，失败驱动和result/console保留。仅将窄驱动标签改为drag,rect，复用同EXE的新r1成功7命令。drag的Tick/prepareModelFrame最大116.43/114.03ms，其中modelFrameResult最大86.46、总90.70ms；rect最大224.39/222.81ms，其中回写最大185.16、总447.64ms。beginHostRound仅drag一次5.16ms、rect为计时分辨率内0，weatherHostRound两窗为0；CPU采样及inclusive端点不作独立GPU时间。原件wait-profile-{r0,r1}.console.log、profile/xfsj-wait-profile-{r0,r1}、profile-overlay-waits-r0及wait-profile-r0-driver.py，正常FPS仍沿combined-r29，不以窄诊断更新正常指标。

根已核实际生产读写：lastBundle只在effect_frame.publishEffectsForScope和scalar_runtime.reframeEffects同宿主准备中替换，pending仅由ribbon_runtime.modelFrameResult写、发布重试门读。两个回写生产调用均在同次Controller.prepareModelFrame，位于DNC/renderer准备之后；普通作者worker只改Document，profile/weather后台描述不读写bundle正文，安装/维护/暖恢复仍由宿主事件顺序接纳。该确认不消费CRT、时钟、PRE2、作者或GPU资源，无需为单个宿主私有重试标记取得进程模拟owner。其余实际模拟与作者FIFO保持。

- C复用pre2_preview_app，在新tmp/wt/perf-model-frame-result-owner实施；仅app/ribbon_runtime.go及新model_frame_result_owner_test.go。保留现私有方法签名以维持调用者与诊断口径，移除modelFrameResult的r.run排队，直接在原宿主确认同SampleSerial/SimulationRevision的bundle.pending。注释明确lastBundle/pending属于该Doc宿主，不能从后台调用；不改bundle来源匹配、正文、clock或旧快照。
- 保原非nil runtime时的ctx取消与closed错误检查、原错误文本；nil ctx仍有效，nil runtime沿原直接执行含义。该操作不再取得FIFO票，票耗尽限制不适用于它；不新建锁/atomic字段/回调队列/goroutine，不挪动其它r.run入口，不异步确认。关闭、Doc/Revision/generation/lease及实际呈现回执仍走原生命周期路径。
- 新精简测试用实际已发布bundle，通道控制另一个真实r.run事件占用FIFO，确认成功/失败回写能在释放事件前结束，旧sample/simulation不能覆盖当前重试状态；沿原ctx取消/关闭门保持正文与pending，nil ctx可用。测试不依赖耗时阈值判收益，超时只防死等，退出前释放并等待后台事件。复用原场景，不造假renderer或新测试框架。
- C一次CPU三父：新TestModelFrameResultOwnerAcknowledgement、TestR16ControllerRibbonPauseHiddenFailureAndFrozenBundle、TestR86nScopePendingDefersFrozenFrame；一次race仅新父，检查跨原FIFO与宿主标记的实际并发。根组合两父TestR3ControllerFrameGoalsBindSimulationAndFreshSample、TestControllerFrameErrorNeedsCurrentSuccessfulReceipt。无全套或旧追加拖动组。
- 根build-r30/combined-r30沿原正常实图、编辑/历史/恢复/保存冷开及三机位；提交正常结果后profile-r28沿原四窗并保留新增三个计时入口。重点比较编辑呈现尾与Tick，不能只凭回写耗时归零宣称解决交互长帧，若等待迁到其它入口应如实记录并重新排序下一热点。

本批针对已测CPU同步等待，移到GPU不会消除这个队列；GPU粒子驻留/quad仍保下一计算路径候选，不据此否定GPU方案。tmp额度2GiB，Go1.26.0/遥测off及固定FW临时modfile保持；新WT不动占位/链接，根合并后清理。旧拒绝目标/config/原图/用户文件/正式证据保留，不push/tag。

实施与组合（2026-11-08）：C源9cb2a02→主线7292fc5，仅ribbon_runtime.go共14增/5删及116行新测试。根核同宿主直接确认、原sample/simulation谓词与ctx/closed检查次序；nil runtime仍直接执行，不新取票或推进实际模拟。新用例从实际发布获得新版bundle，真实r.run通道占用期间完成失败/成功确认，检查旧序号、取消、nil语义与原快照未改，退出释放并等待事件；关闭沿retireEffects→Close。CPU三父18子首过、包JSON耗时0.743s；race仅新父首过1.539s，退出0，无DATA RACE。根在7292fc5的两个帧回执组合首过0.477s。原件model-frame-result-owner-{cpu,race}-r0.*、combined31-r0.*及source/status/command/go-env，未扩全套。新WT已干净标准Git移除，累计58，分支/证据保留。正式build-r30/combined-r30尚待，不把局部无排队当作实际呈现收益。

正常实图（2026-11-08）：e031319正式perf-model-result-r30，combined-r30一次通过。582次Present/20.092s，28.967 FPS（前29.006，低0.14%）、CPU51.92ms/帧（前52.58）；稳态基本持平。小笔画apply/Undo/Redo中位0.139/0.153/0.174s，拖动0.359/0.261/0.280s，矩形0.454/0.481/0.464s。拖动/矩形客户端少34.38/34.26ms，但服务端apply从0.2805/0.3732升至0.3064/0.4175s，多25.85/44.27ms，不能认定编辑改善。拖动作者0.1004→0.1134s、作者至Apply0.0698→0.0822s、呈现尾0.1104→0.1107s；矩形作者0.1812→0.2074s、呈现尾0.1606→0.1841s。小笔画Undo/Redo、拖动Undo及矩形Undo客户端亦未同向。只移除回写排队尚未保证交互更快，先提交再新profile定位可能迁移。

冷开9.882s（少0.217）、保存1.886s（多0.067）、稳态Private1476.035MiB（少1.31）、最终/峰值1616.97MiB（少109.08）。rect末1486.82、recover后1616.97；本批没有分配调整，不把峰值下降归给同步改动，原因仍未证。同图/机位、新PID、暖10秒/两窗10秒、原轮询、无并行构建测试且未清OS缓存，单次观测不作统计显著/全因果结论。HTTP三类编辑/历史/恢复、保存审计及新PID冷开通过；9927点变化，仅doo/w3e/wpm变化，3110成员无增删/内部变化、前缀/写集保全、冷开全点相同。返回/冷开各128项Scalar，sample1388/38、revision35/1。默认/广角/返回29/292/29发射器、19/26/19绘制、存活5995/4828/4689；完整稳态21349发射器/6710模型/310811存活/429575槽。三PNG根已看未见明显新增缺失，非全视角/持续长笔画/原机像素/独立GPU时间保证。原件profile/xfsj-combined-r30/result.json、save-audit.json、build-r30/build-result.json与normal-summary.json。下一步23阶段profile-r28保留三个等待入口，不扩额外正常组。

阶段后profile-r28（2026-11-08）：source12f7716、产品7292fc5，23阶段/27替换、原四窗首过。modelFrameResult在small/drag/rect均落计时分辨率内0；等待迁到drag.weatherHostRound一次93.55ms、rect.beginHostRound最大171.14ms/合计465.22ms。最大Tick small42.84、drag122.17、rect233.66ms（前61.67/194.80/235.83）；准备模型最大降至41.84/46.21/67.59ms，但不代表整个宿主解阻塞。drag Stamp93.17→93.55ms基本相同，整笔148.28→174.16ms、作者至Apply71.13→96.21ms，服务端286.43→306.19ms；rect作者177.89→187.85ms、三次维护347.50→370.67ms、呈现尾181.33→185.11ms、服务端386.39→399.50ms。本批保留正确的宿主私有确认，不声称总编辑收益，也不沿每个新等待口逐个加旁路。

稳态20.098s/570 Present，诊断28.362 FPS/53.78CPUms每帧，正常仍28.967；570/571端点不同，inclusive均值Tick31.626ms、发布24.052、节点4.445、标量0.926、renderer5.985。分配15876.40MiB/20250606次，27.8533MiB/35527次每Present，31自然GC/0强制。CPU总28.27s/20.14s墙钟：发布入口10.13、节点并行worker5.76、PRE2发布2.92、renderer3.09，父子不可相加；矩形worker0.82CPU秒，作者/历史0.43、PlanMaintenance0.33，仍有真实计算成本。原件profile/xfsj-profile-r28、profile-{cum,rect-cum,maintenance,author,map-callers}-r28.txt及verification-summary.json。无独立GPU时间，恢复峰值不在四窗。

下一步改按整体所有权查证：根已确认Controller要求Options.Random与Runtime.random为同一Process，作者OpenOptions沿同一指针；当前FIFO既保护作者事务又保护预览CRT/FX。用户已放弃逐项原生模拟，应核分离编辑与预览随机流/owner是否能解除整段互等，而不是继续原生全局流耦合或逐入口绕过。先查实际构造、冷资源、复用、暖恢复及作者事务消费者，形成具体合同再施工；不预先删除FIFO、改变种子/作者随机语义或增异步模拟线程。GPU候选继续按当前24.052ms主发布与真实CPU消费者/上传读回成本排序，单个hash/算术残余延后。

## 第三十批岸浪资格湿角复用合同（2026-11-07）

r26矩形能力策略0.14CPU秒，其中checkShoreSelection0.11，ShoreCellRead0.09（Native/project0.06、native32 0.02、height0.01）。根核terrain_policy/topology_policy：普通、完整Topology、组合前缀的资格格已按原顺序投影四角Before/After的0x70位，随后岸浪又对两阶段读同一Native的water/layer并做选择。water/shore.go只有水标记0x40的角进入Mask；两阶段任一阶段无湿角，不可能产生其岸浪族/位姿。本批按真实消费者省整段干阶段工作，不改float算术或Layer算法，不新加缓存/预检。CPU政策要立即决定真实资源闭合，当前成本主要是重复Native读取，不先引入GPU上传/读回。

- 新C Sol/max在tmp/wt/perf-shore-policy-wet-gate，只改terrain_policy.go、topology_policy.go及新shore_policy_gate_test.go。三个既有资格cell遍历在已成功取得a/b的地方，各累计本格Before、After是否至少一个water bit；不能另读一遍水标记，不改变原投影mask、四角顺序或其它资格门。完整Topology、组合leaf、legacy terrainPolicyRead.cell均接入，不只修当前矩形一条路径。
- 私有checkShoreSelection显式接收这对湿角事实（固定Before/After次序），保持原s=nil、waterCreated/Plan.WaterInfo、after TypeCreated/Enabled/岸门及BaseReady早退/拒绝顺序；基础目录未准备仍按原错误。仅在原Before/After选择循环中，原TypeCreated为false或该阶段无湿角时跳过该次ShoreCellRead。其余阶段原GroundView.Native选取、同体Plan覆盖、读回调、Family Complete及错误传播全部保持；不扩大为跳过整格的height/ramp/blight/special或来源校验。
- 干阶段只凭已成功投影的真实water位判断无岸浪消费者，不再为岸浪额外读取该阶段layer/height/PackedXY；真正湿阶段的未知/坏读仍返回原错误，不能降格缺失。无新持久缓存、generation、额度、nil兜底或规则finite预检；冷准备规则和公开ShoreCellRead纯核入口不变，未授权改旧expected。该边界按用户放弃逐项原生模拟与避免重复校验要求执行。
- 新TestShorePolicyUsesObservedWetCorners保持精简，覆盖两个阶段独立判定（仅Before湿、仅After湿、都干）、实际水创建前缀，以及湿阶段坏读/必需坏族仍拒绝、BaseReady原门。优先复用现真实Native/资源夹具或既有terrainPrefixRead；若使用局部读计数，只作为证明未发生冗余读取，主要预期仍是实际资格/错误与作者零发布，不复制造矩阵或档案对照。
- C CPU一次四父：新父、TestR13TrustedProfilesAndActualNeededShoreFamilies、TestR10SceneImportTopologyPolicyReadsWholeAuthorPlan、TestR25SceneImportCompositeEveryPrefixQualification。无新并发，不加race/全套；首次失败保原件，修因后只复验受改项。根组合仅app.TestR13ShoreLocalRebuildPureGeometryAndBudgetRollback，再单次build-r29/combined-r29，提交正常结果后profile-r27。不重复上一追加正常拖动组，除非出现新具体回退证据。

本批tmp额度2GiB，沿Go1.26.0/遥测off、固定FW临时modfile；不删占位/建junction。根调研/合同/源审/集中测试/合并与新WT清理，C只实施及授权定向CPU。旧被拒WT/清理类型、config/原图/用户文件/正式证据保持，不push/tag。

实施与组合：C源f27ab0a→f880073，仅两个生产文件共19增/11删及103行新测试。根核三个入口原0x70 mask/四角顺序不变，分别从已成功a/b累计湿角；组合waterPresent由两阶段或值等价替代，BaseReady仍在选择循环前，旧创建/禁用及Plan.Native优先级保持。新测试用实际冷岸浪资源与Native COW记录，干阶段保未知layer而可通过、湿阶段仍报ErrNativePointUnknown，真正所需坏IC族及干BaseReady失败保持；另真实首次浅水组合证明AfterCreated从false→true时基础目录仍生效。C四父16子首过0.819s，根f880073的R13岸浪局部重建/纯几何/预算回滚一父首过，包0.472s。原件shore-policy-wet-gate-cpu-r0.*、combined30-r0.*及source/status/go-env；未加race/全套、未改旧expected。干净新WT标准Git移除，累计57，分支/证据及旧拒绝目标保留。正式build-r29/combined-r29尚待，不预称编辑收益。

正常实图：bf6bc68正式perf-shore-policy-r29，combined-r29一次通过。581次Present/20.030s，29.006 FPS（前29.160，低0.53%）、CPU52.58ms/帧（前53.43，少0.86）；本批不改帧循环，不把这些稳态波动归本批。小笔画apply/Undo/Redo中位0.150/0.140/0.171s，前0.142/0.232/0.171；拖动0.394/0.246/0.312s，前0.470/0.291/0.171；矩形0.488/0.456/0.513s，前0.497/0.528/0.496。服务端apply小笔画0.0805→0.0898s、拖动0.3338→0.2805s、矩形0.4109→0.3732s。目标拖动作者0.1432→0.1004s、作者至Apply0.0890→0.0698s；矩形作者0.2177→0.1812s，需新profile核实际省工。拖动Redo客户端多141.52ms、服务端多16.53ms，不能全归轮询；小笔画apply/Redo与矩形Redo客户端未全面改善，原100ms轮询口径保持，不重复上一追加组。

冷开10.099s（少0.087）、保存1.818s（多0.035）、稳态Private1477.345MiB（少8.115），最终/峰值1726.05MiB（多73.40）。编辑末rect Private1474.52与前1472.60接近，recover后升至1726.05，仍保恢复峰值根因未证，不只凭本批没有长期缓存排除回退。同图/机位、新PID、暖10秒/两窗10秒、无并行构建测试、未清OS缓存，单次观测不作统计显著或单模块全因果结论。HTTP三类编辑/历史/恢复、新帧、保存审计与新PID冷开通过；9927点变化，仅doo/w3e/wpm变化，3110成员无增删/内部变化，前缀/写集保全，冷开全点相同。返回/冷开各128项Scalar，sample1383/37、revision35/1。默认/广角/返回29/292/29发射器、19/27/19绘制、可见存活5994/4661/4568；完整稳态21349发射器/6710模型/311025存活/429497槽。三PNG根已看未见明显新增缺失，非全视角、持续长笔画、原机像素或独立GPU计时保证。原件profile/xfsj-combined-r29/result.json、save-audit.json、build-r29/build-result.json与normal-summary.json。先提交本结果，再profile-r27，不重复旧基线。

阶段后profile-r27：source9819419、产品f880073，原20阶段/25替换四窗首过。矩形checkTerrainPlan约0.14→0.09CPU秒，checkShoreSelection0.11→0.03s，原主要重复读取已消减，剩余不继续单点深挖。drag整笔192.94→148.28ms、16 Stamp128.06→93.17ms、job作者130.53→94.17ms、服务端321.64→286.43ms。rect作者191.55→177.89ms，三次维护351.45→347.50ms基本同量；呈现尾154.99→181.33ms未同向。最大Tick small61.67、drag194.80、rect235.83ms，比前43.75/156.70/217.22更大；计算减少不代表交互长帧消失，不能只看平均耗时。

稳态20.005s/548 Present，诊断27.393 FPS/54.86CPUms每帧，正常仍29.006；548/549端点不同。inclusive均值Tick32.791ms、发布24.884、节点4.536、标量0.935、renderer6.215；本批没有改帧循环，不把稳态波动归为岸浪省工。分配15335.22MiB/19560442次，27.9840MiB/35694次每Present，30自然GC/0强制。原件profile/xfsj-profile-r27、profile-{cum,rect-author,shore-policy}-r27.txt及verification-summary.json。恢复/保存不在四窗，峰值根因仍保留。

下一取证范围：r27拖动Tick最大194.80ms而prepareModelFrame最大62.31、globalStep13.61、维护63.11；矩形prepareModelFrame最大186.10ms而其发布最大56.32、renderer7.68，各最大不能相加作同一次调用分解，但说明现入口计时不足以定位长等待。根已核beginHostRound、weatherHostRound、modelFrameResult各另进入ProcessRuntime.run；最后一项仅回写同sample/simulation的pending状态。Document.State已是atomic view读取，不按猜测增加文档锁改造。只新增这三个FIFO入口的临时wall计时，沿原生成器20阶段扩为23，当前产品新诊断EXE单次运行拖动/矩形各一窗，暖10秒，不跑新稳态/小笔画/保存/截图或旧追加组；使用原command/cycle和最终原件关闭。约半分钟可补缺口，优于重跑两轮完整实图；若证据不支持等待假设，保留结果再换方向，不预先授权tryRun/异步回写或删除生命周期门。此诊断是新等待问题，不重复测已确认的岸浪收益。

## 第二十九批普通发布数据复用合同（2026-11-07）

r25主发布29.002ms/帧。根沿现profile只读细分：eventFrame.published→NodePoseResult.Info占0.95CPU秒，实际只读Published与两个序号却触发0.98秒bodyKey；prepareAttachments0.79秒（同图实际普通附件根16个），scalarFrameWork0.90秒（包括nodeFrameWork0.41）、普通效果重复ResolveClassicTime0.52秒。合并这些同一路径的重复准备，避免只按单个hash小项施工。普通节点首轮仍验证真实clock/完整来源及时间，不造跨帧时钟缓存。作者页/WPM上一主热点已降低，本批不继续其残余。

GPU边界依r25和当前源：PRE2 stepEmitter含出生/TTL/free/积分合计1.27CPU秒，不能等同纯可并行算术；pre2_stream.vert当前读CPU VIEW quad，普通模型位置/法线已在GPU。GPU粒子驻留/quad是后续候选，但不把搬一个积分循环当29ms整体发布的解法；本批减少消费者之间无必要的CPU重复工作，不新增GPU派发/读回。此为当前成本排序，不是对GPU总体方案作无效结论。

- A新Sol/max在tmp/wt/perf-node-publication-readout，仅新增NodePoseResult.PublishedAt(sampleSerial, posePublishSerial uint64) bool：nil=false，其余直接读既有info.Published及两个发布序号，完全等价eventFrame.published旧谓词。只读发布头，不触发Info/bodyKey，不增加来源检查、不修改摘要、Reframe或任何采样。新增TestNodePosePublicationReadout以实际Prepare/Reframe核匹配/错序号/nil、旧头和正文持有，并确认只读序号不提前计算bodyKey；不用另造矩阵。CPU一次新父、TestR46NodePoseCommonConsumersAndReframe、TestR46NodePoseHistoryCloneWarmAndFailure三父，无race/全套。
- C复用pre2_preview_app，新tmp/wt/perf-ordinary-publish-reuse。普通非RIBB效果已有本次prepareOrdinaryNodes成功的Game节点候选时，复用候选实际nodeResult.Time和ordinaryPlaybackAnchor，完整asset须同源；把紧凑历史锚按原五字段还原为playbackAnchor。延期候选已在节点阶段验证当前锚且与实际历史锚相同，其旧Time只保留，不拿来执行PRE2实际发布；共同deferred仍调用原DeferModelUpdate，实际准备者才publishEffectModel。没有这类已准备节点的普通/legacy路径保持原ResolveClassicTime与clock查找。保model.currentMS、ribbonAnchor/globalRevision的原接纳时机、first/visibilityF与失败候选原子性；不从旧LastBundle冒本次准备，不改Node/PRE2节拍。
- 普通scalar/node工作量统计按已有ordinaryResultIndex.sources使用短计数列（warm/cold），源定义来自同索引，不每对象用64B playbackAsset重新map分组。派生/岸浪/附件/事件/PREM路径保原统计与原map。Quote、冷状态附加量、checked modelWork溢出/总上限及岸浪pose筛选保持；普通与派生拆计仍须得到同总量，不缓存会变化的state==nil，不另造额度。可用就近小helper共用已有算式，不建新框架或改变公共预算字段。
- effectObjectIndex在冷建或原源/成员重建时，按已排序ids冻结真实附件根的槽号（Attachments非nil且AttachmentModels非空，与walk早退一致）。freezeEffectObjects接收现d.assets，仅冷索引构造读取；两个生产调用明确传入，索引不持ModelAsset、d或可写状态。prepareAttachments普通根只按该槽序调用walk；真实绑定、递归、岸浪/PREM/SPN、观测及随机顺序不变。零绑定旧walk本来无消费者，不能因为冷列表只看Game scalar表而漏legacy附件根。源变更沿原objectIndex=nil，新Open/Recover原边界保持。
- eventFrame.published接入A的PublishedAt，去掉不需要的Info/bodyKey读取；完整Info/HTTP/摘要按真正消费者原样生成，旧结果不会被改写。A提交到C的编译依赖由根串行接入；C不修改纯核文件，A不修改app。
- C新增TestOrdinaryPublishReuse，复用现r46HostPrepared/附件真实fixture，重点核同帧节点→PRE2的actual Time/锚、延期与入镜、无节点fallback、附件根目录及源替换/失败原子性；可复用既有父覆盖，不重复大矩阵。CPU一次五父：新父、TestOrdinaryPreviewCadenceAndVisibleCatchup、TestR86fColdScalarNodeWorkCountsConstructionOnce、TestR84EventCrossingSpawnSplatPauseSeekHideReframe、TestR92eEventSpawnAttachments。Quote计数固定预期用现R86f，不改expected。无新并发，不加race/全套。
- 根组合仅TestR46HostNodeHintAcceptanceAndRecovery与TestR34HostScalarOwnershipAndRecovery两父；正式build-r28/combined-r28沿原实图三编辑/历史/恢复/保存冷开/三图。提交结果后profile-r26再选下一主热点。不改原正常计时口径、不重跑旧基线、不把局部CPU通过当实际收益。

本轮tmp额度2GiB，Go1.26.0/遥测off、固定FW临时modfile沿原环境；不动third_party占位/链接。A/C两个独立WT施工，根源审/测试/串行合并并清新WT；已有被拒WT、其它拒绝清理目标、config/原图/用户文件及正式证据保持。未新增线程、跨帧缓存、公开HTTP字段或渲染行为政策。

实施与组合：A源6e7c2ec→0583c32，5行发布头读面与40行实际Prepare/Reframe测试；C以0583c32为依赖，源fa2c1dc→4691b68，七个生产app文件加146行新父。根核Game非RIBB成功候选的完整asset/真实锚复用、延期不带旧Time执行PRE2、无节点原解析保留；普通预算按冻结源的当前warm/cold计数，派生沿原map与checked算式；附件冷槽以Attachments非nil且实际绑定非空冻结，不从Game scalar表筛根。唯一prepareAttachments生产调用都在installEffects完成freeze空/非空对象表之后，不添加无实际路径的nil兜底。A三父首过0.251s；C五父首过0.836s，新父实际Game/Legacy并存核seek/global、延期/入镜及缺Legacy时钟后的候选零接纳；另同AssetKey不同SourceKey的ATCH根替换核槽序/DFS与旧索引，原R86f计数未改expected。根4691b68的R46节点接纳恢复/R34标量所有权恢复两父首过，包0.908s。原件node-publication-readout-cpu-r0.*、ordinary-publish-reuse-cpu-r0.*、combined29-r0.*与source/status/go-env，无额外race/全套。两个干净新WT标准Git移除，累计56；分支/证据及旧拒绝目标保持。正式build-r28/combined-r28尚待，不把未触发摘要等同实际FPS收益。

正常实图：f63396b正式perf-ordinary-publish-r28，combined-r28功能一次通过。586次Present/20.096s，29.160 FPS（前25.188，提高15.77%），CPU53.43ms/帧（前57.15，少3.71）。小笔画apply/Undo/Redo中位0.142/0.232/0.171s，前0.173/0.185/0.170；拖动0.470/0.291/0.171s，前0.390/0.175/0.290；矩形0.497/0.528/0.496s，前0.561/0.513/0.500。服务端apply小笔画0.0904→0.0805s、拖动0.2944→0.3338s、矩形0.3885→0.4109s。拖动作者0.1158→0.1432s、作者至Apply0.0753→0.0890s、Apply至呈现0.1033→0.1015s；退化在作者及作者至Apply段，不能全归原100ms轮询。矩形作者0.1934→0.2177s、呈现尾0.1704→0.1635s，客户端apply更快仍不代表服务端改善。小笔画Undo亦未同向。先保留真实结果，再由新profile核计算/排队/GC，不凭未改作者源码就宣称无编辑回退。

冷开10.186s（少0.171）、保存1.784s（少0.017），稳态Private1485.46MiB（少0.91），最终/峰值1652.65MiB（峰值多6.62）。rect末Private1472.60，recover后1652.65，峰值根因未证。条件沿同图/机位、新PID、暖10秒/两窗10秒、无并行构建测试、未清OS缓存；单次观测不作统计显著或模块全因果结论。HTTP三类编辑、历史、恢复、新帧、保存审计及新PID冷开通过；9927点变化，仅doo/w3e/wpm变化，3110成员无增删/内部变化，前缀/写集保全、冷开全点相同。返回/冷开各128项Scalar，sample1392/37、revision35/1。默认/广角/返回29/292/29发射器、19/29/19绘制、可见存活5989/4836/4705；完整稳态21349发射器/6710模型/311322存活/429370槽。三PNG根已看未见明显新增缺失，非全视角、持续长笔画、原机像素或独立GPU计时保证。原件profile/xfsj-combined-r28/result.json、save-audit.json、build-r28/build-result.json及normal-summary.json。先提交再profile-r26，编辑优先，不能只据FPS宣称本批综合无回退。

正常拖动补证计划：r26四窗首过后，发布29.002→23.702ms/帧，但drag服务端在新profile为321.64ms（前339.26），与正常单次294.40→333.78ms方向相反。为区分持续回退与相位波动，根仅追加一组正常拖动三次对照，串行复用原正式bacb592/f63396b，不构建新产品、不再跑稳态/小笔画/矩形/保存/截图矩阵。沿xfsj-cost.py原command/cycle与100ms轮询、新PID同图/机位，暖10秒后每次拖动/Undo/Redo/reset；原作者点必须恢复。新入口只从原脚本复用启动与函数段并提供窄main，预估两EXE共约一分钟，低于重跑两次完整实图的成本，不形成新验证框架。结果另标追加小样本，不覆盖原正常或profile原件，不作分位/统计显著结论。

阶段后profile-r26：source29dec5e、产品4691b68（含0583c32），原20阶段/25替换四窗首过。稳态20.016s/573 Present，诊断28.627 FPS/52.82CPUms每帧，正常仍29.160。inclusive均值Tick31.313ms、发布23.702ms（前29.002，少5.300）、节点4.440ms、标量0.908ms、附件1.376ms（前1.708）、事件0.798ms（前2.800）、renderer6.063ms。事件不再触发整矩阵bodyKey，工作预报CPU0.90→0.55s、附件0.79→0.71s；本轮帧多，分整窗口/每帧，不把父子相加。分配15958.21MiB/20352033次，27.8503MiB/35518次每Present（前28.4726/36789），31自然GC/0强制；573/574/575端点不同。

drag整笔188.44→192.94ms，16 Stamp114.72→128.06ms、job作者126.04→130.53ms；作者至Apply80.80→82.44ms、Apply至呈现132.41→108.68ms，服务端339.26→321.64ms，未复现正常单次的+39.38ms。Stamp增加与作者余段减少并存，不能直接归因纯排队；GC停顿2.05ms也不足单独解释正常变化。rect三次维护367.68→351.45ms，作者208.32→191.55ms、呈现尾184.86→154.99ms。最大Tick small43.75、drag156.70、rect217.22ms，均为单窗口最大值；仍有编辑长帧，不作分位保证。

追加正常拖动对照已按上文窄计划完成，旧bacb592/新f63396b各三次，两个流程均通过新帧及最终全点恢复。apply客户端三次旧388.37/344.55/353.39ms，新455.02/378.58/361.36ms，中位353.39→378.58；服务端旧343.22/306.63/302.09，新361.46/276.24/302.57，中位306.63→302.57ms。作者中位126.11→123.85，作者至Apply75.51→94.06，呈现尾117.84→87.46ms；这些分项各取中位，不能相加冒总中位。Undo服务端140.09→150.27ms，Redo150.66→145.08ms。未重复出现稳定+39ms服务端回退，但客户端仍略高，保原正常退化，不以小样本认定全面无回退。此追加组只有暖10秒/三次拖动与历史复位，未含原小笔画前序、稳态/保存/截图矩阵，不替代combined-r28或独立FPS。

根下一方向转向编辑实际计算：r26矩形checkPoliciesTerrain/checkTerrainPlan约0.14CPU秒，其中checkShoreSelection0.11，拖动策略约0.06秒；新profile不是只剩渲染热点。当前topology_policy.go在资格格已投影四角水/ramp位后，仍逐格对Before/After调用ShoreCellRead重取Native字段；water/shore.go实际只有带水角才形成Mask/族。下一步核同体湿标记复用及真实消费者资格，不能未经确认删来源/生命周期门，也不继续追单个map/hash或本批余项。现只是已定位下一调查/施工候选，尚未分派产品。原件profile/xfsj-profile-r26、profile-{cum,publish-cuts,drag-author,rect-author,policy-lines}-r26.txt、profile/xfsj-drag-compare-{prev,current}-r0/result.json、xfsj-drag-compare.py及verification-summary.json。四窗仍未含恢复/保存，峰值根因保留。

## 第二十八批作者与维护整批复用合同（2026-11-07）

本批依据新r24，不凭旧热点延续：矩形作者PrepareAuthor0.36CPU秒，其中最终scheduleSet0.22秒，peek唯一上游为prepareAuthor；维护PlanMaintenance约0.51秒、WPM重建0.28秒。这两段覆盖矩形提交前后关键路径，比继续压节点查表小项优先。原生完整WPM规则保持，优化同一不可变输入的重复计算。现CPU页/selector反馈要在作者或维护候选提交前可读，逐小块迁GPU需要派发/读回边界；本批先用现成页写器和细格输入不变量，未测GPU候选收益不作否定结论。

- A1复用height_sets代理，新tmp/wt/perf-author-schedule-batch：只在prepareAuthor已收齐updates的最终循环内建立既有scheduleWriter并挂到局部r.writer；所有scheduleSet结束后freeze并清writer，再执行原r.seal/n.refreshTopologyCost/n.seal。与已有BindSchedulePathing的私有页周期一致，本区间无外部Stage消费者，不扩张writer寿命、不跨作者笔复用。原updates/mark顺序、TileQuery生产计数/trace、pending计数、Dirty/PendingAuthorOrder、旧缓存/ExecutedWPM、heightSources和Actions保持。r.copied继续是本笔实际复制量，旧根不可写，失败不接纳。只改topology.go及新author_schedule_batch_test.go，不修改scheduleWriter、pageSet、native/坐标计算或预期规则。
- A1新增TestPrepareAuthorSchedulePageBatch，实际PrepareAuthor覆盖跨256槽页的多数更新、旧已dirty状态/后继作者；核事前定义的dirty/顺序/原执行字段、旧根持有、最终writer清除和与原逐项COW身份等价。对照仅用原未改逐项COW在测试构造合法参考，不从新got回填expected；可以沿原fixture，避免另造框架。CPU一次四父：新父、TestR86ajSchedulePageEpochKeys、TestR21HeightOriginSchedulesNativePathing100、TestR21HeightOriginPreservesPendingAndBuildOrder。无新并发，不跑race/全套。
- A2新Sol/max代理，新tmp/wt/perf-pathing-maintenance-batch：仅在rebuildTerrainMaintenanceChunk这一次冻结Stage/矩形内复用无特殊terrain模型的普通2×2 WPM细格结果。原px/4与(px+2)/4、py/4与(py+2)/4在2×2块内相同；bounds、水、cliff、palette与六许可结果也相同。用本函数局部有界表/就地小结构缓存成功flags；每chunk最多8×8个2×2键，不加跨Stage/global缓存或新模式开关。实际特殊terrain存在（含坏索引）时仍原逐像素flags，不能把PathingPixel不同颜色合并；可缓存本chunk的特殊成员判定，语义沿原terrainSpecial。
- 保原x外/y内逐格访问、p.cell/set、低6位掩码、其它层/计数、VisitedCells、selector1反馈、touched与每格后view.err检查；只省重算，不跳格/调序。只有成功flags可命中，错误不转换为缺失或普通格；不提前批读未达输入。局部表不进入pointPlan、作者热核、冷开并行核、旧Stage或保存状态，不跨候选复用。flags本体及现point错误传播无需改写，禁止借此重写六类规则。
- A2新增TestMaintenancePathingQuadReuse，沿真实Stage/原r2ReferenceTerrain覆盖四象限nearest差异、非4tile裁边、特殊模型同2×2内不同像素以及旧Stage与可变作者隔离；用固定/原独立参考期待完整低6位，不能只证明缓存命中。已有错误与零发布由原父继续检查，不再造注入框架。CPU一次五父：新父、TestR21MaintenancePathingBoundsLowSixAndSelectorFeedback、TestMaintenancePathingFrozenPointReuse、TestMaintenancePathingPageCandidateAtomicity、TestR21HeightPathingScheduleAndFailureAtomicity。无新并发，不跑race/全套。
- 两工作树文件完全分离，各自中文提交；根审后串行合并，组合仅editdoc.TestTerrainGlobalSmoothMatchesBrushAndHistory与app.TestR12ControllerNoiseBackpressureAndRecoveryKeepAuthorState。一次build-r27/combined-r27，沿三类HTTP编辑、历史、恢复、新帧、保存审计/冷开和三图；提交正常结果后profile-r25再决定下一批。保首轮失败，修因后仅复验受改项，不以档案正文作主仓预期。

本轮tmp额度2GiB，Go1.26.0/遥测off与固定FW临时modfile沿既有环境；不删third_party占位/建junction。根与最多两个实施者同时运行，未新增共享线程/锁/GPU API。根串行合并后标准Git清这两个新WT；第二十批已拒WT、其它已拒清理类型、config/原图/用户文件和正式证据保持。

实施与组合：A1 c13f0f9→5da6333，仅topology.go最终updates的5行产品变化及118行跨页测试；A2 eade87f→1dcfec5，仅pathing_terrain.go的局部64格/16tile复用与142行真实Stage测试。根核writer仅在最终循环持有、freeze/清指针先于封口；原计数/标记及成本累计沿scheduleSet。A2在原flags成功后才检查特殊成员/记结果，坏特殊索引仍走原逐像素，原每格错误门/反馈/写入位置保持；局部表不出函数。A1真实首笔跨256槽页24块、后继覆盖16加8，与事前dirty/TileQuery字面及旧逐项COW身份对照，旧根不改；A2一个18×14真Stage核四象限、右下裁边、同2×2特殊四色及新旧Stage/可变作者隔离，没有复制错误/selector旧大矩阵。A1四父8子首过0.503s，A2五父10子首过0.596s；根1dcfec5的全局平滑/历史和噪声背压恢复首过，editdoc包0.383s、app包0.797s。原件author-schedule-batch-cpu-r0.*、pathing-maintenance-batch-cpu-r0.*、combined28-r0.*及source/status/go-env；无新race/全套。两个干净新WT标准Git移除，累计54；分支/证据与旧拒绝目标保留。正式build-r27/combined-r27尚待，不将局部通过当性能收益。

正常实图：bacb592正式perf-edit-batch-r27，combined-r27一次通过。505次Present/20.049s，25.188 FPS（前24.594，提高2.41%），CPU57.15ms/帧（前59.21，少2.06）。小笔画apply/Undo/Redo中位0.173/0.185/0.170s，前0.178/0.172/0.246；拖动0.390/0.175/0.290s，前0.431/0.172/0.278；矩形0.561/0.513/0.500s，前0.637/0.576/0.606。服务端apply小笔画0.0857→0.0904s、拖动0.3285→0.2944s、矩形0.5277→0.3885s；矩形作者0.2776→0.1934s、Apply至呈现0.2142→0.1704s，服务端减少26.4%。客户端矩形只少0.0764s，保原100ms轮询及前后state成本，不把差额当纯网络。拖动作者0.1535→0.1158s。小笔画Undo、拖动Undo/Redo与冷开未同向；冷开10.357s（多0.087）、保存1.801s（少0.020），稳态Private1486.37MiB（多9.10），最终/峰值1646.03MiB（峰值少78.57）。本轮rect末Private1455.46、recover后1646.03；未证明恢复峰值根因。同图/机位、新PID、暖10秒/两窗10秒，无并行构建测试，未清OS缓存，单次结果不作统计显著或全因果结论。

三类HTTP编辑/历史/恢复、新帧、保存审计及新PID冷开通过；9927点变化，仅doo/w3e/wpm变化，3110成员无增删/内部变化，前缀/写集保全，冷开全点相同。返回/冷开各128项Scalar，sample1226/36、revision35/1。默认/广角/返回29/292/29发射器、19/25/19绘制、可见存活5976/4687/4625；完整稳态21349发射器/6710模型/310684存活/429511槽。三PNG根已看未见明显新增缺失，不作全视角、持续长笔画、原机像素或独立GPU计时保证。原件profile/xfsj-combined-r27/result.json、save-audit.json、build-r27/build-result.json及normal-summary.json。先提交结果再profile-r25，复用原20阶段/25替换，不重跑旧基线。

阶段后profile-r25：source0ebdec4、产品1dcfec5（含5da6333），原20阶段/25替换，四窗首过。稳态20.018s/499 Present，诊断24.928 FPS/55.33CPUms每帧，正常仍25.188。inclusive均值Tick36.583ms、效果发布29.002ms、节点4.419ms、标量0.921ms、renderer6.014ms；498/499端点不同，父子不相加。分配14207.85MiB/18357807次，28.4726MiB/36789次每Present，28自然GC/0强制，稳态源码未改的波动不都归本批编辑优化。

矩形三次PlanMaintenance535.94→367.68ms，作者apply314.61→208.32ms，Apply至呈现218.20→184.86ms；CPU PrepareAuthor0.36→0.15s，其中scheduleSet唯一作者分支0.22→0.01s（另维护分支0.01，不合算成作者），WPM维护0.28→0.16s，整个维护0.54→0.35s。新最大Tick：small50.95ms（前65.52）、drag147.92ms（前196.75）、rect275.61ms（前326.22），是单窗口最大值而非统计分位，编辑长帧仍存在。drag整笔257.18→188.44ms、作者184.80→126.04ms；作者至Apply80.80ms、Apply至呈现132.41ms，尾呈现未同向。rect窗口总分配1818.95→1390.997MiB，但帧数47→37、窗口时长不同，不能称单位作者分配账。

下一步按主要成本回到整段普通效果发布，当前节点worker5.03CPU秒、PRE2参数发布2.70s、renderer2.76s；不继续scheduleSet/flags剩余小项。根已核当前CPU/GPU边界：普通model.vert已有GPU位置/法线变换；PRE2 stepEmitter仍在CPU处理出生、TTL/free与运动（合计1.27CPU秒，包含不能简单当纯积分的工作），pre2_stream.vert只读取CPU生成的VIEW quad，再做光照/投影。GPU驻留粒子/quad仍是候选，但单搬积分不等于解决29ms发布链，必须连同状态驻留、上传和CPU反馈一起评估。固定目录/真实消费者/共享时钟元数据重复准备也在关键路径，根先确定整批范围，不因单个map/hash排名立小修任务。原件profile/xfsj-profile-r25、profile-{cum,rect-author,author-pages,aux-lines,publish-lines}-r25.txt及verification-summary.json；恢复/保存未含在四窗，峰值根因继续保留。本阶段已完成“正常提交→新profile→下一方向”的次序，下一产品尚未分派。

## 第二十七批普通动画共同预览节拍合同（2026-11-07）

r23效果发布34.785ms/帧，普通节点worker6.45CPU秒（prepare4.03s）、标量worker2.16s；PRE2已经屏外低频，但其节点/标量和无PRE2的普通动画仍逐帧。根基于675c3bb做一次新单帧消费者诊断，overlay仅在第64帧读实际目录、不编辑原图：17234普通状态、6653动态节点（含35 RIBB，因此普通实际逐帧6618），5648无其它逐帧CPU消费者，其中3565带PRE2/2083无PRE2；带PRE2者3559屏外，当帧2878未到原更新节拍。独立分类有16附件绑定、140光源、847有效事件资源、35 RIBB，可能重叠不能相加。1081只有附件定义却没有实际子模型。原件tmp/perf-20261107/ordinary-preview-census-r0（source/status/env/overlay/result/run日志），诊断EXE在bin verification，首轮构建/开图取数后退出，无存盘/旧profile重跑。

GPU分工已核当前源：render/assets/model.vert按samplePage矩阵在GPU处理位置/法线，model_pages.go只给实际绘制记录打包调色板。把所有屏外节点求值再搬GPU仍会保留大量无消费者工作，PRE2/附件/灯又需要CPU矩阵。先以视野和实际消费者减少重复求值，再由阶段后profile判断剩余GPU候选；不以“GPU化”名称断言收益。

- C在ordinaryResultSource冷布局中冻结预览资格：有Game节点、无RIBB、Lights为nil、没有有效EventResources消费者、AttachmentModels为空、没有实际PREMModels消费者。资格不持完整可写ModelAsset；来源/成员成功变化沿原布局重建。只有renderer当前DoodadCullSelection.Contains为true的对象才降频；nil/可见、其它域/消费者仍逐帧。无PRE2的2083对象也纳入，不只挑易接的PRE2子集。
- 与现PRE2相同250ms/16相位整数桶，按uint32原位型计算。普通状态保本实例上次实际准备毫秒及本候选deferred，作者World/Opacity等头实际变化标记dirty，成功准备后清除；不改现hint F含义。首次/无旧节点结果、同代播放锚或globalRevision改变、暂停/挂起/poseSuspended、dirty、入镜及跨桶都完整准备。带PRE2资格对象还核其first/原visibilityF/完整ribbonAnchor/global状态，任何强制发布原因都使共同准备到期。原clock来源及resolveAnchoredTime校验先行，不因降频跳过坏来源。
- 复用原NodePoseResult.Reframe(stamp)，只换当前Frame头，保实际Time/Camera/LastPoseStamp/矩阵/globals与hint根，不伪造当前取样Time。deferred槽的标量保原result/state/poseSerial，不调用曲线或静态换时头；完整源key检查仍在跳过前执行。下一次实际准备照旧batch.Prepare/ReuseStatic和原PrepareScalar，使用累计后的当前时钟/hint，不逐帧重演；屏外取样相位允许近似，入镜在renderer冻结可画输入前完成真实准备。纯核接口和原无剔除路径不改。
- 冻结Scalar视图同时保每槽实际poseSerial，观测Frame仍为当前发布，LogicalPoseSerial来自该槽实际准备、Result.Time保真实旧取样时间；重送只换Frame，不让低频值冒本帧新求值。索引、结果与实际pose列只读共享，不能回指可写运行态/hint/作者头；旧结果不被改写，不增加公开协议字段或GUI控件。
- 将现nativeAnchor/absolute/frozen计算移至普通节点准备之前，保原单调时钟门，不另造计时器。合格PRE2与节点使用同一个已决定的deferred：延期只调用原DeferModelUpdate，实际节点更新则同次原publishEffectModel；不可出现PRE2到期却借旧节点Time。其余PRE2保持现独立节拍，RIBB/岸浪/PREM/灯/事件和真正附件树继续原路径。attachmentFrame.walk在没有AttachmentModels时不再做无人消费的Attachments.Sample；该分支没有子模型/观测输出，真实有绑定的树与纯核附件入口不变。
- 新TestOrdinaryPreviewCadenceAndVisibleCatchup沿r46HostPrepared的plain/plain_pre2/mixed及既有effectDoodadCullMap，覆盖无PRE2和混合PRE2的延期/跨桶/错峰、入镜完整结果、旧hint/结果/观测隔离、真实LogicalPoseSerial/Time、作者World/Opacity与seek/global/pause强制、失败重送，以及RIBB不降频。完整准备预期用原纯核入口/已有独立字面，不能从新got回填。依现真实fixtures补必要冷资格断言即可，不建设新大矩阵或复制框架。
- C CPU一次六父：新父、TestPRE2OffscreenCadenceAndVisibleCatchup、TestR46HostNodeHintAcceptanceAndRecovery、TestR34HostScalarOwnershipAndRecovery、TestR86asFrameResultDirectoryAndRoots、TestR46HostNodeHintHistoryAndConsumers。无新增线程/锁，不额外race。根组合TestR80LocalLightRuntimeSampling、TestR79PREMEmitPauseHideReuseReframeAndRemove、TestR92eEventSpawnAttachments三个父；再单次build-r26/combined-r26，提交后profile-r24。保首轮失败，修实际原因后只复验受影响项，不改旧正常路径expected。

复用pre2_preview_app代理，在新tmp/wt/perf-ordinary-preview独立施工；Go1.26.0/遥测off、2GiB、固定FW临时modfile沿旧环境，不删占位/建junction。根串行合并并清新WT，旧已拒目标/config/原图/用户文件保持。此合同落实已有用户“屏外低频、入镜补算”许可，不另请求许可，也不称全部动画分级完成。

实施与组合：C源84d34d1→主线e99cd0b，五个授权app文件，未改纯核/render。根核冷资格、原clock/完整来源前置、作者dirty不重置动态hint F、两族共同延期、实际取样头/每槽pose列与零附件绑定返回；原publishEffectModel在PRE2为nil时本来立即返回，收进PRE2分支为等价删除空调用。C r0五旧父全部通过，新父plain/plain_pre2通过，mixed新夹具误把共同Time.GlobalElapsedMS期望为40而实际为0。根核原ribbon_pose.go及model_publication.go：共同Time只填Sequence/FrameMS，实际全局时钟另存publication.PreviewGlobalElapsedMS；仅修新mixed字面为0并额外核独立全局值40，不改产品/旧expected。r0包1.261s为保留失败原件；r1只新父三子全过0.825s。根e99cd0b的R80灯/R79 PREM/R92e事件附件三父首轮0.501s通过。原件ordinary-preview-cpu-r{0,1}.*、combined27-r0.jsonl及source/status/go-env；无新race/全套。新WT标准Git移除，累计52；旧拒绝目标/正式与验证原件保持。build-r26/combined-r26尚待，不将单帧资格数当实际FPS提升。

正常实图：1e0e118正式perf-ordinary-preview-r26，combined-r26一次通过。494次Present/20.086s，24.594 FPS（前22.639，提高8.64%），CPU59.21ms/帧（前66.34，少7.13ms）。小笔画apply/Undo/Redo中位0.178/0.172/0.246s，前0.168/0.251/0.172；拖动0.431/0.172/0.278s，前0.514/0.232/0.269；矩形0.637/0.576/0.606s，前0.657/0.651/0.621。服务端apply小笔画0.1151→0.0857s、拖动0.3842→0.3285s、矩形0.5757→0.5277s；拖动作者0.1716→0.1535s。小笔画客户端apply/Redo与拖动Redo没有同向改善，沿原100ms轮询口径，不把服务端与客户端差额全当网络或计算。冷开10.270s（少0.632）、保存1.820s（少0.151），稳态Private1477.27MiB（多20.76），最终/峰值1724.60MiB（峰值少24.28）。本轮rect末Private1461.83MiB，recover后升到1724.60；仍不能由峰值下降排除恢复内存问题。条件为同图/机位、新PID、暖10秒/两窗10秒，无并行构建测试、未清OS缓存；单次观察不作统计显著或单模块全因果结论。

三类HTTP编辑、历史、恢复、新帧、保存审计与新PID冷开通过；9927点变化，仅doo/w3e/wpm变化，3110成员无增删/内部变化，前缀/写集保全、冷开全点相同。返回/冷开各128项Scalar查询，sample1212/40、revision35/1；逐槽实际pose允许旧于当前Frame。默认/广角/返回29/292/29发射器、19/29/19绘制、可见存活5976/4797/4637；完整稳态21349发射器/6710模型/310962存活/429437槽。三PNG根已看，未见明显新增缺失，不作全视角、持续长笔画、原机像素或独立GPU时间保证。原件profile/xfsj-combined-r26/result.json、save-audit.json、build-r26/build-result.json及normal-summary.json。先提交本结果，再profile-r24；普通节点函数签名已增加共同节拍输入，overlay沿原20阶段仅适配该签名，不新增诊断范围。

阶段后profile-r24：source9d4641b、产品e99cd0b，沿原20阶段/25替换，仅适配普通节点新签名；四窗一次通过。稳态20.124s/471 Present，诊断23.405 FPS/63.69CPUms每帧，正常仍24.594。inclusive均值Tick38.890ms、效果发布30.959ms（前34.785）、节点4.726ms（前5.687）、标量1.005ms（前1.986）、renderer6.260ms。节点worker6.45→5.88CPU秒，内部prepare4.03→2.40，标量worker2.16→1.27；本轮帧数更多，按帧或整窗口分别列，不把父子相加。分配13561.31MiB/17540025次，28.7926MiB/37240次每Present，前36.0209MiB/58534次；26自然GC/0强制。471/472/473端点不同，非独立GPU时间。

drag整runBrushStroke257.18ms（前252.81），作者184.80ms、作者至Apply88.33ms、Apply至呈现117.79ms；最长Tick196.75ms（前201.73）。rect三次PlanMaintenance535.94ms（前550.54），renderer Apply合计56.13ms，作者apply314.61ms；最长Tick326.22ms（前265.56），不能把正常均值改善当编辑长帧消除。小笔画最长Tick65.52ms（前60.09）。rect CPU维护0.54s未减、WPM重建0.28s；作者PrepareAuthor0.36s，其中scheduleSet0.22s。peek已核0.22s的唯一调用者为prepareAuthor，并非已有writer的prepareSchedule；当前topology.go最终updates循环仍每chunk双pageSet，重复制/重封同页。维护WPM同冻结Stage中普通2×2细格共享tile与nearest点，六许可重复逐像素求值；特殊模型纹理像素仍可能各不相同。下一步优先这两段编辑大头，不把map/hash单项排名直接当微优化任务。CPU作者页/立即WPM反馈必须在提交前可读，逐小块GPU派发再读回会增加边界；先按已有私有页和稳定输入合批，未测GPU方案不得宣称无收益。恢复峰值仍保留，四窗没有recover/save。原件profile/xfsj-profile-r24、profile-{cum,flat,publish-lines,rect-author,rect-lines,rect-callers}-r24.txt及verification-summary.json；此阶段更新完成后才形成下一施工合同。

## 第二十六批整笔作者FIFO合同（2026-11-07）

r22拖动16个Stamp合计151.80ms、job作者阶段290.70ms、整runBrushStroke375.36ms；源代码begin/stamp/end各进入ProcessRuntime.run，共18次FIFO机会，期间可穿插每帧约34.24ms的效果发布。作者完成后的尾交付/槽等待另占一段，不能都算FIFO。本批按整笔原子事务合并作者调度，保持既有CPU候选与GPU尾分层；这属于消除重复调度，而不是把必须立即返回的作者状态搬GPU再读回。

- C让一次brush.stroke的作者段进入一次ProcessRuntime.run，包含BeginBrushStroke及原begin→有序stamp→end→CommitBrushStroke；有活动批次后的中途错误在同一owner段内执行原AbortBrushStroke，再向外报告。Begin失败/重放、End后与Commit失败的原处理边界须保持，不能用无条件defer Abort覆盖所有路径。ProcessRuntime.run自身、其它命令FIFO及公开HTTP/MCP接口不改。
- 将仅被本流程调用的brushStrokeStep改为已在owner段内的直接执行；不留“有时入队/有时跳过”的布尔模式或第二套路径，不发生嵌套run。每个begin/stamp/end前仍按原ctx.Err检查，work.ctx沿既有提交队列的非nil合同，不新增background兜底；取消在现有点边界发现并回滚，不把取消推迟到整笔结束。克隆命令、规则/CAS/sequence及逐点Native调用顺序保持。
- 同一进程中的预览FX事件只能在整笔作者段前后执行，笔内自身随机抽取顺序/同冷种子的独立作者预期保持；不承诺与旧线程穿插节奏相同的预览随机相位。没有新暂停标记、永久停掉效果、时钟重设或GPU路径。作者段可能减少笔内旧画面的动画刷新，结束后沿原真实时间推进，实际综合效果按本图编辑与FPS观察。
- 第一份render reservation继续在进入作者段前取得；各stamp稳定delta地址与strokePending真实所有权保持。mergeStrokeDeltas、job状态/回执、queueRenderDelta、逐尾send/后续reserveRenderSlot和最终refreshTerrainDocument全部在owner段外按原次序执行；不得把等待渲染槽或GPU完成包入FIFO临界段。原Doc/Revision/generation校验、保笔前Redo分支与最终新帧后completed语义不放松。
- 根已核owner Tick的advanceModels/prepareModelFrame在等待runtime前释放Controller.mu；短锁准备/登记pending沿既有边界，不持Controller.mu等待run。整笔后续尾交付仍保原中断/恢复路径，不改并发模型或增加线程/背压额度。
- 新TestBrushStrokeRuntimeBatchAndCancellation沿r12NoiseController真实fixture，制造笔内已有pending后排队的另一runtime消费者，核它只能在作者Commit或Abort之后观察完整最终/笔前状态；使用测试内ctx/队列同步，不增加产品注入钩子，不以sleep碰运气。核中途取消无作者残留、reservation/pending不泄漏及单个作者事件边界；需要内部字段时注明只是同步/所有权依据。旧Raise/Noise/Cliff逐字节对照、重放、失败后Redo与尾移交断言保持，不能改expected让新路径通过。
- C CPU一次五父：新父、TestBrushStrokeMatchesSeparateCallsAndRollsBack、TestBrushStrokePendingTransfersCanonicalDelta、TestAuthorConcurrentReadsAndRuntimeFIFO、TestR12ControllerNoiseBackpressureAndRecoveryKeepAuthorState；本批改变临界段范围，新父与TestAuthorConcurrentReadsAndRuntimeFIFO再定向race一次。根仅TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort组合，单次正式build-r25/combined-r25，提交结果后profile-r23。保失败原件，只复验实际受改项，无全包/额外GUI矩阵。

C由新Sol/max代理在tmp/wt/perf-brush-runtime-batch具体实施；沿Go1.26.0/遥测off/2GiB与固定主仓FW临时modfile，不删占位/建junction。根串行合并并清本批新WT，保原图/config/用户文件/旧暂停或已拒目标。本批还未实现或验收，整体优秀目标仍在继续。

实施与组合：C源6d87d87→主线3a3d2ff，仅brush_stroke.go和新直接测试。BeginBrushStroke/逐点/Commit或步骤失败Abort同一run，work.ctx沿有效非nil队列；私有step直接执行，不套第二层FIFO。原committed仅等于err==nil，因此旧postCommitErr不可达分支删除，不是忽略已提交错误；Begin/重放和Commit失败仍原处理边界。根核首槽在前、尾交付/merge/job/后续reserve仍在外、逐点原校验与取消保留。C五父CPU首过1.135s，新竞争父及原并发FIFO父race首过2.057s；新父实际创建ProcessRuntime，在已有pending处用通道/真实票号同步后继消费者，分别核Commit终态或取消后原terrain/pathing。原Raise/Noise/Cliff及Redo预期未变。根3a3d2ff的R13共享进程/owner/Abort组合首轮0.542s通过。原件brush-runtime-batch-{cpu,race}-r0.*、combined26-r0.jsonl及source/status/go-env；无全套。新WT标准Git移除，累计51；旧拒绝目标/正式产物和证据保持。build-r25/combined-r25仍待，不预称实际性能改善。

正常实图：d1212f7正式perf-brush-runtime-batch-r25，combined-r25一次通过。456次Present/22.639 FPS（前22.964，低1.42%），CPU66.34ms/帧（前67.09，少0.75ms）。小笔画apply/Undo/Redo中位0.168/0.251/0.172s，前0.187/0.185/0.157；拖动0.514/0.232/0.269s，前0.544/0.283/0.324；矩形0.657/0.651/0.621s，前0.671/0.611/0.666。目标拖动作者阶段0.2646→0.1716s（少0.0930），服务端从排队至呈现0.4455→0.3842s（少0.0612），客户端只少0.0300s，仍有100ms轮询量化。小笔画服务端0.1105→0.1151s、矩形0.5344→0.5757s，未全面改善；本批只改整笔作者调度，不把未改路径波动都归因合批。冷开10.902s（多0.342）、保存1.971s（多0.066），稳态Private1456.510MiB（多1.495），最终1748.78/峰值1748.88MiB（峰值多111.05）。峰值差异保留为新profile需对照项，不能只凭新代码无长期缓存就宣称无回退。保持同图/机位、新PID、暖10秒/两窗10秒、无并行编译/测试、未清OS缓存，不作统计显著或全因果结论。

三类HTTP编辑、历史、恢复、新帧、保存审计及新PID冷开通过；9927点变化，仅doo/w3e/wpm变化，3110成员无增删/内部变化，前缀/写集保全，冷开全点相同。返回/冷开各128项Scalar查询，sample1112/28；默认/广角/返回29/292/29发射器、19/27/19绘制，可见存活5942/4829/4727，完整稳态21349发射器/6710模型/310852存活/429723槽。三PNG根已看，未见明显新增缺失；非全视角、长笔画持续刷新、原机像素或独立GPU计时保证。原件profile/xfsj-combined-r25/result.json、save-audit.json、build-r25/build-result.json及normal-summary.json。先提交完整结果，再profile-r23核作者等待、尾交付与分配/GC，不重复旧基线。

阶段后profile-r23：source c703a79、产品3a3d2ff，原20阶段/25替换；20.005s/428 Present，诊断21.395 FPS/74.33CPUms每帧，正常仍22.639。inclusive均值Tick42.922ms、globalStep1.610ms、效果发布34.785ms、普通节点5.687ms/标量1.986ms、renderer准备6.406ms；428/429/430端点不同，父子不相加，非GPU时间。稳态分配15416.95MiB/25052458次，按Present每帧36.021MiB/58534次，30自然GC/0强制GC。

drag整runBrushStroke375.36→252.81ms，16次Stamp151.80→166.89ms，job作者290.70→193.17ms、作者至Apply106.26→75.26ms、Apply至呈现122.53→122.86ms；实际重复等待减少，Stamp计算没有减少。代价是该窗口最大一次Tick151.95→201.73ms，不能称笔内连续刷新完全无退化；small最大Tick约60ms，rect最大Tick375.49→265.56ms，不能将不同窗口最大值拼成统计分位。效果发布仍34.785ms为主要稳态大头，节点worker6.45CPU秒（其中prepare4.03s）、标量worker2.16s、PRE2发布2.55s；下一步核整个普通动画准备/实际消费者，评估屏外节拍或模型空间/GPU分工，不继续改FIFO小项或Query残余。

恢复峰值定位来自已完成的正常原件而非补跑：combined-r24在最后rect后Private1465.71MiB，recover后峰值1637.83；combined-r25相同阶段Private1465.09MiB，recover后峰值1748.88。编辑阶段未出现额外111MiB，差异集中到暖恢复。r23拖动窗口总分配1191.94MiB（前1339.49）、rect1869.32（前1913.39），帧数/窗口不同，不能冒每帧节省或泄漏排除。四窗口profile没有recover/save，且两轮GC端点不同，现证据仅定位阶段，不足归因GC或证明无恢复内存回退；不强制GC、不重复旧基线，恢复峰值保留后续低优先级待办。原件profile/xfsj-profile-r23、profile-cum-r23.txt、profile-rect-author-r23.txt及verification-summary.json的profileAfterTwentySixth/recoveryPeakComparison；正常源d1212f7不能用文档HEAD替代。

## 第二十五批高度依赖有界集合合同（2026-11-07）

r21矩形三次作者/维护中HeightDependencies.Query仍占0.50CPU秒，行级资格扩展0.22s，另外多次map插入与各输出排序；原始修改到作者提交约0.44s，作者依赖是当前编辑关键路径。本批更换Query整段临时集合表示，不继续在单一比较器或小分配上微调。该闭包供CPU作者候选、实际地形读取和历史原子发布立即消费，直接放GPU仍要等待读回，先利用网格ID连续/有界这一已知结构。

- A仅更换HeightDependencies.Query的局部去重/并集/升序输出及expandHeightQualificationRegions的集合写入。采用按layout的point/cell/chunk实际数量定长的私有位集合，批量填充同一行闭区间，通过置位枚举直接产生原升序输出；无全局池、永久缓存、线程、新额度或按尺寸切换多套算法。只存位和本次输出，不能复制原地图或持旧State回链。
- ordered输入合法性/重复点错误、PlanNativeVisits的精确坐标与首次访问序完全保持；ReverseVisits仍只含不在native中的反向依赖并升序，Execution仍是native原前缀加reverse。PointNormalWrites、SurfaceCells、QualificationPoints/Cells/Chunks保持原完整集合及升序，空查询保原nil形状。rawAt/normalAt/readAt、paged依赖与State写时复制不改。
- 资格区域仍由进入扩展前的种子决定，必须先冻结初始种子再写新位，禁止新增点递归扩展。保持首层低18位alias、半径4、实际布局裁剪、邻点第二次alias及半径2；可用位区间或替代现间隔排序/逐点map插入，但不能缩依赖范围、改x87坐标、略H7/二级别名或只取值真的变化的格。闭区间末端与字边界按实际点数处理，不引入额外拒绝门。
- Query之外PlanNativeVisits、deferredHeightTargets、normalCandidates/incident的现有逻辑保持；本批不顺手改时钟、FIFO、全局FX步进或加载/保存算法。每次Query局部独占位集合，多次调用与旧冻结结果互不覆盖。
- 新TestHeightDependencyDenseSetsAndOrdering用现真实surface夹具，核有序Native前缀/完整闭包升序、重复/越界/空输入及后次查询不改前次输出；已有17×17平坦中心点独立预期可直接复用，不新增大矩阵或复制整份Query充当expected。私有位集合的跨64位/尾字区间可用小字面点列检验。现TestHeightQualificationRegionUnion只适配新集合入口，保独立旧map参照与empty/corners/带洞/dense81×81/奇宽/二次alias原用例，不改预期或读存档。
- A CPU仅一次六父：新父、TestHeightQualificationRegionUnion、TestR6CliffHeightNativeAndValueReverseReference、TestR6CliffHeightWholeChunkNormalReference、TestR10TopologyCOWDependenciesRuntimeGroundAndLimits、TestR9SpecialHeightDependenciesCOWAndRestore。没有新增并发，不跑race。根两项editdoc：TestTerrainGlobalSmoothMatchesBrushAndHistory、TestR21HeightPathingScheduleAndFailureAtomicity，再单次正式build-r24/combined-r24；提交结果后profile-r22。先记录失败、修实际原因，仅复验受改集合。

A由新Sol/max代理在tmp/wt/perf-height-sets具体施工，根不代写产品；临时modfile引用固定主仓FW，不删占位/建junction，沿Go1.26.0/遥测off与2GiB。根串行合并、标准Git清本批WT，保用户文件/原图/config/旧暂停或已拒WT。当前仅合同审定，是否改善small/drag/rect与FPS待实图，不预填结果。

实施与组合：A源fa97abd→主线b2b14f6，仅四个cliff白名单文件。Query复用qual作输入去重，normal首次置位才反查同一依赖，reverse清除native后升序，资格种子以独占位列冻结；闭区间跨字/尾字掩码与各输出nil/独立正文已源审。A六父九子首轮8.257s通过，原height资格map参照和旧独立预期保持；根b2b14f6的两个editdoc父首轮0.387s（JSON包0.388s）通过。原件height-sets-cpu-r0.*、combined25-r0.jsonl及source/status/go-env。无race/全套/产品预跑。新WT标准Git移除成功，累计50；旧被拒WT和正式/验证原件保持。实际收益待build-r24/combined-r24。

正常实图：8c317e2正式perf-height-sets-r24，combined-r24一次通过。460次Present/22.964 FPS（前21.869，高5.01%），CPU67.09ms/帧（前69.53，少2.44ms）；本批编辑算法为主，不把稳态FPS小涨全归因Query。小笔画apply/Undo/Redo中位0.187/0.185/0.157s（前0.248/0.280/0.183），拖动0.544/0.283/0.324s（前0.651/0.264/0.248），矩形0.671/0.611/0.666s（前0.810/0.722/0.787）。三类apply少0.061/0.107/0.139s，拖动客户端Undo/Redo多0.019/0.077s。沿原100ms轮询另看服务端：三类apply0.1105/0.4455/0.5344s，前0.1298/0.5232/0.7167，各少0.0193/0.0777/0.1822；矩形作者阶段0.4405→0.2704s，是真实作者/呈现票据改善，不仅轮询跨桶。冷开10.560s（少0.242）、保存1.905s（多0.052），稳态Private1455.015MiB（少2.520），最终/峰值1637.83MiB（峰值多10.86），仍非所有项同向。保持同图/机位、新PID、暖10秒/两窗10秒，无并行编译/测试、未清OS缓存，不作统计显著或全因果结论。

三类HTTP编辑、历史、恢复、新帧、保存审计及新PID冷开通过；9927点变化，仅doo/w3e/wpm变化，3110成员无增删/内部变化，前缀/写集保全，冷开全点相同。返回/冷开各128项Scalar查询，sample1110/31；默认/广角/返回29/292/29发射器、19/26/19绘制，可见存活5963/4791/4704，完整稳态21349发射器/6710模型/310810存活/429501槽。根看三PNG，未见明显新增缺失；非全视角、原机像素或独立GPU计时。原件profile/xfsj-combined-r24/result.json、save-audit.json、build-r24/build-result.json及normal-summary.json；先提交本阶段再profile-r22，不重复前批基线。

阶段后profile-r22已完成：source f6ecfff、产品b2b14f6，原20阶段/25替换；20.006s/433 Present，含采样21.643 FPS/73.15CPUms每帧，不覆盖正常22.964。inclusive均值Tick42.427ms、效果发布34.241ms、普通节点5.517ms/标量1.826ms、renderer准备6.426ms。分配15531.10MiB/25244947次，每帧35.869MiB/58302次，30自然GC/0强制GC；432/433阶段端点有差异，父子不相加，非GPU时间。

矩形Query累计CPU从0.50降到0.09s，残余0.07s在原PlanNativeVisits，不继续修这0.07s小项。作者planTerrain从0.85降到0.52s、PrepareAuthor从0.58降到0.40s；维护仍0.57CPU秒/三次PlanMaintenance墙钟564.82ms，WPM0.34CPU秒，与本批不改维护算法一致。新诊断rect客户端波动到0.762/0.818/0.611s，仅作含采样资料，不回填正常值。drag16次Stamp共151.80ms，整runBrushStroke375.36ms；job作者阶段290.70ms、作者后至Apply106.26ms、Apply后至呈现122.53ms。源码每个begin/stamp/end各进入ProcessRuntime.run（16点共18次），但runBrushStroke还含尾交付/槽等待，不能将223.56ms差额全归FIFO。根已核advanceModels/prepareModelFrame在等待runtime前释放Controller.mu；若后续合批仍须明确取消、Abort、随机序及尾交付边界，当前没有授权产品改此路径。

下一主要候选为连续笔画调度等待、效果发布34.24ms/帧，或矩形维护/WPM；普通节点prepare累计4.12CPU秒、普通scalar worker3.10s、PRE2发布2.62s，先按大链与实际消费者决定，不沿旧Query热点惯性续做。原件profile/xfsj-profile-r22、profile-cum-r22.txt、profile-rect-author-r22.txt、profile-rect-query-r22.txt、profile-drag-stroke-r22.txt；正常源仍8c317e2，完整指标/限制见XFSJ现行记录。

## 第二十四批渲染器场景工作列表合同（2026-11-07）

根依据r20行级profile确认：renderer准备14.37ms/帧，filterDoodadDraws1.39CPU秒、prepareRibbonFrame0.70s、freezeFXLightSlots0.56s，主收集和并行计划另有重复object/source/culled查表；同图17234对象而默认仅约百个模型需要实际取样。本批处理上述共同目录遍历，不单独调小哈希/算术；CPU字典及提交准备不能直接搬GPU免掉来源/提交工作，先整理静态元数据和可见工作集，GPU计算方向留给后续profile。

- sceneData持有私有、只读、按scene.order排列的工作列表，元素引用已有objectGPU、modelSourceGPU及ID/来源/本视图剔除事实；允许拆为稳定对象行和视图行。同对象目录/View复用，成功publishObjectEvents非空时与doodadCull一同失效；View.Revision变化重建，失败Apply/SetView保持旧状态，新Open/Recover得到新scene不继承旧引用。source既有条目不热替换；PrepareObjectResources可暖追加独立新来源，实际对象使用新来源仍沿成功事件失效；不另造generation、锁或防御框架。
- 对外DoodadCullSelection继续仅持对象集合/视图版本，不能回指scene、object或GPU资源。工作列表只在renderer owner构建并在现有并行取样前冻结；并行worker只读，旧帧仍只持其已有正文/资源，不把工作列表塞入flight或快照。新缓存随scene/对象失效释放，不引入跨场景常驻全局缓存。
- 保原场景次序，整理供主收集/planModelSamples使用的有效行：ShadowOnly不入普通收集；已剔除、来源有效且无RIBB的实例原appendObjectPRE2本就空返回，可不再逐帧走该空分支。来源缺失行仍保原串行报错位置，屏外RIBB仍按原完整发布输入取样，保持主队列前缀、统计和错误接纳边界。计划切片按实际工作行分配，不再按全图对象数创建大空列。
- prepareRibbonFrame复用按源资格冻结的普通RIBB行；preparePRE2Frame缺快照分支复用普通PRE2资格，派生及所有本帧model映射/完整stamp/来源/混合族/重复身份检查保持。不缓存每帧Node/Scalar/Time/FX快照或动态model映射，不省合法消费者需要的本帧校验。
- filterDoodadDraws复用隐藏普通DOO行，保对完整PRE2输入及RIBB的旧过滤行为、实际代次、原队列统计；不能只因正常app输入通常已投影就删此能力。可见性摘要可随scene/View保存原串行字流，写入主摘要时不另加长度/域/计数，保持原顺序、ShadowOnly/非DOO排除和每对象domain+ID+visible编码。仅原字流复用，不缓存整个主帧摘要或旧票据。
- freezeFXLightSlots复用非ShadowOnly且可见的普通对象行，仍从本帧PRE2/RIBB实例映射确定实际key、分别检查有无效果及原派生顺序；灯的世界位置、接收槽、帧摘要照常取本次值。剔除语义、负scale/声明盒/视锥规则不改，也不引入另一套空间索引。
- 新TestModelSceneWorksetReuseAndInvalidation沿已有fakeResources/真实模型夹具，覆盖同目录复用、移动/删除/同slot换代和view改变后的工作资格/原序、失败保持旧集合、旧冻结输入/快照不被覆盖，以及原逐项可见性摘要字流与复用字流一致。内部字段断言仅核本批缓存所有权，注释注明来源；不读取存档、不按新got回填expected。
- B CPU仅一次七父：新父、TestR108RendererDoodadDeclaredVisibility、TestR101FXLocalLightOwnershipAndFreeze、TestR16RibbonFrameBundleIdentityAndAtomicity、TestR4RendererSnapshotValidationAndAtomicFailure、TestR4RendererSnapshotOldFramesCaptureAndRecovery、TestR116PRE2FinalDrawQualification。R108仅适配私有字段/调用签名，原断言保持；R116属于本批直接受改过滤消费者，其旧投影夹具按下方已核现行合同修正。无新增并发机制，不另跑race。根组合TestR16ControllerRibbonPostorderTickAndMixedPublication与TestR46HostNodeHintAcceptanceAndRecovery两父，再单次正常build-r23/combined-r23；本阶段结果提交后更新profile-r21。失败保原件，定位后只复验受改集合。

B由新Sol/max代理在tmp/wt/perf-render-workset实施，不承担调研/归档/核查。临时modfile指固定主仓FW，不删除框架占位/建junction；沿原Go1.26.0/遥测off/2GiB。根串行合并后及时标准Git移除此新WT，旧被拒或暂停WT保持。当前只是已审定施工合同，不预填正常FPS或所有动画/GPU完成结论。

定向CPU r0七父：五父通过，新父生命周期子通过；新父完整FX子与R116三个子在合法入口前报“PRE2提交目录内没有实际模型消费者”。根核当前未改的appendObjectPRE2与finishPRE2Frame，以及ecf788e原提交：自第三批起屏外普通PRE2不再伪收集，完整Snapshot可保留，但PRE2DrawModels必须是实际消费者；旧R116仍把屏外实例列为eligible，未适配既有合同。不是本批工作列表改变产品准入。授权B保完整Snapshot/Bindings，DrawModels改明确空或仅102，Collected按已生效成功消费者从1/2改0/1；原Stage/年龄/绑定错误与旧包断言保持。晚过滤合成前缀子仍用独立候选eligible表注入101/102，保原2消费者及不回填expected，不写穿旧frame浅拷贝map。只复验新父/R116两父，保render-workset-cpu-r0.jsonl失败原件，不修改产品门或重跑旧基线。

实施与组合检查：B源f67d3f1→主线25b81ec，十二个render文件；私有modelWorkset统一拥有selection/有序collect/RIBB/visible/hidden与原可见性字流，无外部选择回链。主收集和plans只分配实际工作行；纯PRE2缺快照资格、RIBB本帧映射、当前World/地形LUT/光槽与原失败/退休保持。r0包0.585s为含夹具失败原件，五父通过；r1只新父/R116两父通过0.509s，产品无改。根25b81ec的R16混合发布/R46恢复两父首轮0.785s，combined24-r0.jsonl及source/status/go-env已留。无全包/race或额外GPU矩阵。新WT标准Git移除成功，累计49；旧被拒WT/正式产物与证据保持。正常实图尚待，不将CPU局部检查称性能收益。

正常实图：95960ef正式perf-render-workset-r23，combined-r23功能流程首轮通过。438次Present/21.869 FPS（前20.007，高9.30%），CPU69.53ms/帧（前77.50，少7.97ms）；稳态Private1457.535MiB（少2.940），最终/峰值1626.97MiB（峰值少61.15）。但小笔画apply/Undo/Redo中位0.248/0.280/0.183s，前0.186/0.185/0.145；拖动0.651/0.264/0.248s，前0.520/0.325/0.280；矩形0.810/0.722/0.787s，前0.718/0.668/0.700。三类apply分别慢0.061/0.131/0.092s，只有拖动Undo/Redo分别少0.061/0.032s。冷开10.801s（多0.749）、保存1.854s（多0.141）。按编辑≥渲染优先级，本批不能称综合优化成功；先提交原样结果，profile-r21定位等待/准备/维护，再决定是否具体修复或补一次必要定向观察。不重复无关基线，不先将回退归为波动。仍同图同机位、新PID、暖10秒/两窗10秒，无并行编译/测试，未清OS缓存。

功能边界：9927点变化，仅doo/w3e/wpm变化，3110成员无增删/内部变化，前缀/写集保全，保存新PID冷开全点相同。返回/冷开各128项Scalar查询，sample1082/35。默认/广角/返回29/292/29发射器、19/26/19绘制，可见存活5968/4727/4664；完整稳态21349发射器/6710模型/311008存活/429764槽。三PNG根已看，无明显新增缺失，非全视角/原机像素/独立GPU时间证据。原件profile/xfsj-combined-r23/result.json、save-audit.json、build-r23/build-result.json及normal-summary.json；正式产品来源95960ef不能用后续维护HEAD替代。

阶段后profile-r21：正常结果提交dade1e2后同产品25b81ec、原20阶段/25替换；20.122s/444 Present，诊断22.065 FPS/66.16CPUms每帧，不能覆盖正常21.869。inclusive均值Tick41.522ms（前50.500）、效果发布33.609ms（前34.489）、普通节点5.473ms，renderer准备6.228ms（前14.372，少8.144）。renderer累计2.61CPU秒（前4.83），隐藏过滤0.44s（前1.39）；节点prepare4.10s、PRE2发布2.53s，当前主要帧内成本回到效果侧，旧目录热点不再连续细修。分配15940.66MiB/25954932次、每帧35.902MiB/58457次，31自然GC/0强制GC；444/445阶段端点不同，父子不相加。

编辑分相位（原正常票据，不重跑）：small服务端总时长中位0.1277→0.1298s，clientOutsideServer中位0.0618→0.1364s，外部部分包括请求、轮询及返回状态，不能全叫GPU/编辑计算回退。drag服务端0.4708→0.5232s、外部0.0488→0.1274s；rect服务端0.6792→0.7167s、外部0.0388→0.0931s，服务端也有增加，不宣称全面非回退。新诊断small apply中位0.1627s仅作波动对照，不回填正常0.2476s。r21三Stamp8.48ms而三笔画74.77ms，drag16Stamp205.03ms/整笔390.61ms，FIFO等待仍存在；rect三维护520.65ms，维护CPU0.49s/HeightDependencies.Query0.50s，较r20的0.51/0.50s基本相当。Query行级中资格区间扩展0.22s，并有多组map插入和排序，整段有明确可替换成本；下一批优先有界网格集合与输出枚举，不微调单一排序比较器。rect全局Step0.32CPU秒/333.02ms（44次）仍为次级候选，未改延期语义。原件profile/xfsj-profile-r21及profile-cum-r21.txt、profile-render-cum-r21.txt、profile-rect-author-r21.txt、profile-rect-query-list-r21.txt、profile-rect-global-r21.txt；phase完整数值记verification-summary.json的editPhaseComparison。

工具相位补充：根已核tmp/edit-batch-20261105/accept/common.py的author先读state、提交并等job，再settled读同版新帧；底层tmp/accept-0.17.52/accept.py的Client.wait每次未满足后sleep(0.1)。clientOutsideServer包含这一100ms轮询量化及前后状态请求，不能等同纯网络或产品计算。本轮不改harness、不重测旧基线，后续同时看原客户端口径与实际job时间；该事实只能解释可能波动来源，不能消去drag/rect已有服务端增量。

## 第二十三批普通PRE2屏外低频合同（2026-11-07）

用户已明确允许屏外降低动画更新频率、入镜前补算，优先视觉近似和性能。根按r19确认普通对象publishEffectModel是PRE2发布4.82CPU秒主体；现图完整PRE2模型6710，RIBB系统仅51模型，先处理普通非RIBB发布可覆盖主要链，不改RIBB/派生/灯/附件时钟。节点/标量本批仍逐帧准备，避免让下游CPU消费者借到旧矩阵；本批不是完成全部动画分级或GPU迁移，后续由新profile决定。

- A新增`(*PRE2System).DeferModelUpdate(key PRE2ModelKey) error`，使用现模型/物理发射器查找及错误语义，对该模型各发射器独占小头仅置原`0x40`本轮已处理位。它不发布参数/World/Time，不改变随机、accumulator、粒子、live/free、membership或模型published，不触发detachEmitterState/detachPool。原globalStepEmitter遇0x40只清0xc0、不再积分，因此屏外不发布时也不会在下一globalStep偷偷恢复逐帧积分；标记只保一轮，不新加永久deferred状态。原Step/Publish/退休代码不改，真实下一次参数发布照常；旧根的flags和正文隔离保持。
- C仅在effect_frame.go普通objects循环的原非RIBB分支，对asset.PRE2存在的对象选择发布或延期。复用本帧renderer冻结的doodadCullSelection，不新造空间索引或视锥规则；nil选择/未被剔除为逐帧，renderer自身已有选择继续决定最终绘制。没有PRE2及RIBB/岸浪/附件/PREM/事件派生继续原路径。
- 屏外普通PRE2采用250ms（4Hz）的错峰节拍：`phase = uint64(id.Slot % 16) * 250 / 16`，比较`(uint64(uint32(currentMS))+phase)/250`与同式previousMS桶，桶变化就更新。使用现int32毫秒字段的原位型，不增加wall timer/线程/每对象新缓存。首次model.first、frozen（暂停/挂起）、pre2VisibilityF为false（包含原锚/全局来源改变）都强制原发布。原锚检查先执行，不能因节流跳过真实来源错误。
- 不到期调用DeferModelUpdate，保previousMS/first/pre2VisibilityF；currentMS仍是本帧真实absolute。到期或回到视野立即走原publishEffectModel，原PRE2PublishDelta使用距上次实际发布的累计signed32增量，成功后才由原候选接纳。捕获可画PRE2快照之前必须完成此发布，不能拿旧屏外正文冒新可见帧。累计增量仍沿原stepEmitter的0..0.5s单步处理，不新增长阻塞后的逐旧帧重演/全图预热；屏外参数取样、粒子出生/死亡相位允许因此近似，可见区域持续逐帧。实际入镜效果需本图广角/返回检查，不预称逐位一致。
- 新`ordinaryPRE2UpdateDue`私有helper可承载上述单一节拍逻辑；不抽通用调度框架、不加开关矩阵/新额度/宽泛fallback。原事务、scope延期、失败重送、Doc/Revision/generation/lease与GPU退休保留。Defer只改候选小头，后续错误不得写穿旧系统；关闭/退休仍自然推进并释放，不将延期标记当永久暂停。
- A新TestPRE2DeferredModelUpdateAndCatchup覆盖真实活动实例延期后global fallback不二次积分、不分离池/不改原根；重复延期后一次累计发布与同根单次参考一致；其它实例照常、下一轮未重标可继续、退休尾不被永久留住。保既有旧API预期；不把新的近似编辑策略套进旧核入口。A CPU一次四父：新父、TestR13PRE2PublicationPostorderAndNativeGlobalSkip、TestR13PRE2RetiredLifetimeAndWarmCandidateIsolation、TestR13PRE2AuxGlobalAcrossDocumentsAndSnapshotsAreReadOnly。无新增并发，不另跑race。
- C新TestPRE2OffscreenCadenceAndVisibleCatchup沿r13EffectPrepared/effectDoodadCullMap及真实globalStep→publishEffectsForScope夹具，覆盖小于周期的延期、跨桶更新/错峰、首次/暂停/锚变化强制发布、提前入镜累计delta、旧冻结快照和失败重送。原TestPRE2RenderScopeKeepsOffscreenRuntime用250ms步长，仍应周期性持续演化，原6/8粒子expected保持；不为让测试通过改成停止模拟。C CPU一次五父：新父、该旧父、TestPRE2RenderScopeKeepsDerivedShore、TestR13EffectsIntegerClockPauseWarmAndFrozenInput、TestR16ControllerRibbonPostorderTickAndMixedPublication。根组合TestR46HostNodeHintAcceptanceAndRecovery与TestR92eEventSpawnAttachments两父，再单次build-r22/combined-r22，提交后profile-r20。

A/C在tmp/wt/perf-pre2-preview-core、perf-pre2-preview-app具体实施；根先合纯核API后提供C依赖，再串行合接线。独立临时modfile指固定主仓FW，沿Go1.26.0/遥测off/2GiB，不删除占位或建junction；不授权旧暂停WT或任何已拒清理目标。所有近似仅为用户允许的预览节拍，作者保存和实际渲染结果仍要完整验收。

实施与CPU：A源7a4f35c→9a6592a，仅新增延期API和直接测试；C源bf744ef→7595215，仅effect_frame.go（helper直接置于该文件）及新集成父。根核唯一延期写入0x40、原锚检查先行、previousMS只在真实发布推进、可见强制发布先于快照，以及错峰原位型计算。A四父首轮0.325s，C五父首轮0.475s，原250ms六/八粒子expected未改；新C父含slot0/8错峰、540/580ms延期、600ms入镜真实粒子年龄累计100ms、暂停/seek/global改变与重送/旧快照。根7595215的R46恢复/R92e附件两父首轮0.895s（JSON包elapsed0.899s），原件combined23-r0.jsonl及来源/status/go-env。两WT标准Git移除成功，累计48，旧被拒WT不动。没有整包/race或产品预跑；正式实图收益尚待。

正常实图：14cd38f正式perf-pre2-preview-r22，combined-r22一次通过。401次Present/20.007 FPS，前16.631，高20.30%；CPU77.50ms/帧，前86.17，少8.67ms。小笔画apply/Undo/Redo中位0.186/0.185/0.145s（前0.177/0.266/0.254），拖动0.520/0.325/0.280s（前0.779/0.281/0.259），矩形0.718/0.668/0.700s（前0.724/0.748/0.773）。拖动apply少0.260s，小笔画Undo/Redo少0.081/0.109s，矩形Undo/Redo少0.080/0.073s；小笔画apply多0.009s、拖动Undo/Redo多0.044/0.020s，未全面同向。冷开10.052s、保存1.713s，较前少0.280/0.105s；稳态Private1460.475MiB多4.265MiB，最终1687.68/峰值1688.12MiB，峰值少31.23MiB。仍同图/机位、新PID、暖10秒/两窗10秒、无并行编译/测试、未清OS缓存，不作统计显著或全部波动归因。

三类HTTP编辑、历史、恢复、新帧、保存审计及新PID冷开通过；9927点变化，仅doo/w3e/wpm变化，3110成员无增删/内部变化，前缀/写集保全，冷开全点相同。返回/冷开各128项Scalar查询，sample970/32。默认→广角→返回仍29→292→29发射器、19→25→19批绘制；默认可见存活5913（前5891）、广角4728（前4772）、返回4695（前4708）。完整稳态仍21349发射器/6710模型，但存活310489（前356365），真实已分配429650槽；屏外低频确实改变相位/存活量，不再冒完整运行态与旧逐帧一致。根已看三PNG，未见明显新增缺失；非全视角、每次瞬时入镜或原机像素/独立GPU计时保证。原件profile/xfsj-combined-r22/result.json、save-audit.json、build-r22/build-result.json；先提交本阶段，再采profile-r20，不重复旧CPU或旧基线。

阶段后profile-r20已完成：source f49f08b，产品仍7595215，原20阶段/25替换；20.119s/370 Present，含采样18.391 FPS、CPU78.93ms/帧，正常结果仍20.007。inclusive墙钟均值Tick50.500ms、globalStep1.536ms、publishEffects34.489ms（前42.412）、普通节点5.391ms、Renderer.Prepare14.372ms；371阶段与370 Present有端点差异。PRE2 publishParams累计CPU2.60s（前4.82）、stepEmitter1.34s（前2.22），普通节点prepareSampleBatch3.20s；父子不可相加。

分配13796.59MiB/21734140次，按370帧37.288MiB/58741次（前49.451MiB/62928次），26自然GC/0强制GC；诊断Private1450.70MiB。renderer累计4.83CPU秒，其中filterDoodadDraws1.39s、prepareRibbonFrame0.70s、freezeFXLightSlots0.56s；后两者与主循环/并行计划反复扫描同17234对象、查object/source/剔除map，当前可见模型仅约百个。行级profile支持整理稳定目录并复用可见工作列表，先处理这段整体重复工作，不继续微调粒子算术或批次锁，也不把CPU目录查表直接搬到GPU。

small三笔画11.84ms/三Stamp11.23ms；drag笔画369.14ms/16Stamp177.37ms；rect维护累计CPU0.51s、Query0.50s、WPM0.31s。rect globalStep墙钟50次共356.20ms、均7.124ms，高于稳态，scope等待期间的发布/全局fallback关系保留为后续候选，不未经定位就改延期语义。原件profile/xfsj-profile-r20及profile-cum-r20.txt、profile-render-cum-r20.txt、profile-render-list-r20.txt、profile-rect-author-r20.txt；未重复测旧点、冷开/保存profile或全量测试。

## 第二十二批普通节点帧内共享取样合同（2026-11-07）

r18节点准备5.42CPU秒中取样约1.66s、取样键0.95s、矩阵变换1.36s。根单帧诊断得到6618次普通动态Prepare、179个完整定义；按定义/Time/PreF/原hint内容/显式global输入仅179组，原88324个节点取样可归为2244个（约97.46%重复）。旧hint指针有6618个，不能把“当前内容等价”推广成任意历史都等价：非单调源键的hintPair确实依赖旧left。实现按已共享的同一不可变hint根分组；初始nil对应同定义全零新状态，可在第一帧形成共享历史，后续不同seek/锚/历史自然分开。此为整段实例重复计算消除，不是缩短SHA字流的小叶修补。

- A新增零值可用、仅一次普通节点准备批次持有的`NodePoseSampleBatch`，方法`Prepare(d *NodePoseDefinition, before *NodeHintState, input NodePosePrepareInput) (*NodeHintState, *NodePoseResult, error)`。新方法允许nil before，与现app先NewState再Prepare等价；原Definition.Prepare、DNC内部prepare、显式Clone和所有非批次行为保持。批次不挂到definition、文档、结果或长期全局缓存，不跨帧保存可写容器。
- 只对Ordinary、动态正文、GlobalFrames==nil的原Game节点路径共享取样；其它输入沿原完整路径，不新增拒绝门。键使用完整definition指针、调用方原before指针（nil也是独立键）、完整ClassicTime、PreF；NodeDomain仍沿原Game域检查。World/Camera/Stamp/模型Key/Previous不进入纯取样键，但每调用原验证、实例矩阵/复用判断和结果头照常执行，不能因命中略过实例来源或坏输入。
- 命中值只含不可变globals、原顺序nodePoseSample列、原inputKey、以及这次取样产生的不可变next hint根。一次nil输入的新状态可由共享项首个执行者保有；其余临时新状态不得替代缓存项产生的next。并行请求用短锁获取条目、条目级一次执行保证同键只取样一次，不能持全批次锁串行执行所有模型求值。不同before指针不按摘要或内容冒等价，后继实际hint变化仍沿nodeHintCandidate写时复制。
- 原曲线求值顺序、非单调键、GLBS/局部循环、TRS/rotationWrite、数值及BodyKey字流保持。每实例矩阵仍单独生成或沿其自身Previous复用；实例世界/相机差异不能共用错误矩阵。结果不得持有sample列/批次容器/旧before回链；globals与next hint可按既有不可变根共享。普通完整Quote仍是保守工作上界，实际allocation visitor按已有身份去重，不增加额度或新防御框架。
- C只在prepareOrdinaryNodes内创建一个局部批次，让原parallelFrameRange各动态准备分支直接调用batch.Prepare，确保原nil before用于分组，不先逐实例prepareNodePose转成独立新根。现静态ReuseStatic、普通时钟/锚、结果接纳点和后续PRE2/附件/灯消费者保持；派生/RIBB/DNC继续旧入口，既有prepareNodePose helper保留给这些消费者。
- A新TestNodePoseSampleBatchSharingAndIsolation以原非批次Prepare独立路径为参照，覆盖并发同键冷起与暖态共享、不同World/模型Key/帧头、不同Time/PreF/before根分离、后继hint写时复制保旧根，以及显式GlobalFrames/非Ordinary沿原行为；不读取存档或把新got当expected。C用已有R46两个真实DOO夹具写TestNodePoseBatchHostSharesSamplerHistory，核同源实例形成共享hint但矩阵/公开身份各自正确，单对象时钟变化后其它对象旧根仍稳定，不造新场景框架。
- A CPU一次六父：新父、TestR46NodeHintSourceOrderTRSAndBanks、TestR46NodePoseHistoryCloneWarmAndFailure、TestNodePoseSampleInputReuseGlobalsAndAllocations、TestNodePoseSampleInputReuseBoundaries、TestR49GameNodeLockZAndConsumers；仅新父单独race一次，检验新增并发共享。C API到位后CPU一次四父：新父、TestR46HostNodeHintHistoryAndConsumers、TestR46HostNodeHintAcceptanceAndRecovery、TestR86axStaticNodePublication。根组合R79 PREM和R92e事件附件两个父，再正常build-r21/combined-r21，提交后profile-r19；不整包或大矩阵。首次失败保原件，仅复验实际受改父。

A/B角色中的B不参与本批；A与C分别在tmp/wt/perf-node-sample-batch-mdx和perf-node-sample-batch-app施工，根串行合API后给C依赖，代理不承担调研/归档/源审。均用独立临时modfile指固定主仓FW，不删除框架空占位或建立junction；2GiB、Go1.26.0/遥测off沿原环境。GPU只搬矩阵会保留大量重复采样及CPU消费者同步，本批先按实测去重；不据97.46%节点重复率预填整体FPS提升。

根诊断原件：tmp/perf-20261107/node-sample-census-r0，探针源码只在overlay，产品源5a09ff8加计划维护未提交。r0启动脚本误用公共MAPS的不存在xfsj键、又把Client当停止函数work参数；未开图，进程已退出，仅工具失败。根核公共入口后改run-r1.py为用户原图明确路径及同一已知进程terminate/wait，诊断EXE不重建；r1得到第64帧完整计数后退出，两个失败日志/工具版本及成功result.json均保留，无保存/作者编辑，也不重复profile-r18。

实施与定向验证：A源9834079→764f8c2（四文件），C源2b213b3→2438125（两文件）。根已核nil条目内NewState、短map锁/条目Once、私有不可变samples/globals/next、无结果→条目/旧根回链；每实例验证与矩阵/Previous保留，C只在普通节点帧内建批次。A六父CPU首过0.257s、新父race首过1.286s；C四父首过1.072s，R46独立预期含150→50回绕保持64与单对象seek80分叉；根2438125的R79/R92e两父首过0.497s，未改旧夹具。原件node-sample-batch-mdx-{cpu,race}-r0.jsonl、node-sample-batch-app-cpu-r0.jsonl、combined22-r0.jsonl及各go-env/来源/status。两新WT标准Git移除成功，累计46；第二十批被拒WT未动，正式/诊断原件保留。CPU和单帧重复率不冒实际FPS改善。

正常实图：108163e正式perf-node-sample-batch-r21，combined-r21一次通过。334次Present/16.631 FPS（前15.627，高6.42%），CPU86.17ms/帧（前94.10，少7.93ms）；小笔画apply/Undo/Redo中位0.177/0.266/0.254s，前0.262/0.299/0.246；拖动0.779/0.281/0.259s，前0.793/0.280/0.283；矩形0.724/0.748/0.773s，前0.797/0.725/0.750。小笔画和矩形apply各少0.085/0.073s，矩形Undo/Redo各多约0.023s，未全面改善。冷开10.332s、保存1.818s，较前少0.243/0.245s；稳态Private1456.21MiB，最终1719.26/峰值1719.35MiB，峰值少18.99MiB。仍单次同图/机位、新PID、热身10秒及两窗10秒，无并行编译/测试、未清OS缓存，不作统计或单模块全因果结论。

HTTP三类编辑、历史、恢复、新帧、保存审计及新PID冷开通过；9927点变化，仅doo/w3e/wpm变化，3110成员无增删/内部变化，前缀/写集保全，冷开全点相同。返回/冷开各128项Scalar查询，sample829/26；默认→广角→返回发射器29→292→29、绘制19→26→19，完整稳态21349发射器/356365存活/429196槽。三PNG根已查看，未见明显新增缺失；非全视角/原机像素或独立GPU时间证据。Present至完成回执各场景中位仍0ms，不作GPU耗时解释。原件profile/xfsj-combined-r21/result.json、save-audit.json、build-r21/build-result.json及normal-summary.json。本阶段先提交结果，再更新profile-r19；不重复旧CPU/基线或单帧census。

阶段后profile-r19已完成：source6a17893，原20阶段/25替换，20.127s/325 Present、含采样16.147 FPS、CPU86.63ms/帧，不覆盖正常16.631。inclusive均值Tick58.144ms、publishEffects42.412ms、普通节点5.303ms、Renderer.Prepare14.067ms，阶段计数325/326存在端点差异。节点prepareSampleBatch累计CPU3.03s（前prepare5.42s，窗口帧数288→325）、sampleNode0.17s（前1.55s），实际采样与摘要重复已明显下降；不继续围绕批次锁0.46s做小修。PRE2 publishParams4.82s/stepEmitter2.22s、Renderer.Prepare4.12s是当前较大剩余项，父子不相加。

分配16071.44MiB/20451441次，按325帧约49.451MiB/62928次（前49.588MiB/65858次）；31自然GC/0强制GC，总分配随更多帧增长，不冒内存大降。small三Stamp9.19ms/三笔画44.81ms、十二维护200.36ms，r18诊断中的明显等待增大本轮未复现；drag笔画437.53ms/16Stamp195.70ms、四维护233.28ms；rect窗口2.53s/3.45CPU秒，维护0.47s/三次墙钟510.25ms，Query0.51s、WPM0.28s。原件profile-cum-r19.txt、profile-node-cum-r19.txt、profile-rect-author-r19.txt与profile/xfsj-profile-r19，不把诊断客户端时间当正常实图结论。

用户在本批收尾时明确选择“允许，优先视觉近似与性能”，同意降低屏外动画更新频率并在进入视野前补算。此选择替代当前路线中此前“屏外也逐帧模拟”的禁做项；旧已验阶段仍按当时范围解释，不重写历史数据。下一批先针对PRE2主要发布/池复制成本核时基与全局补步，再实施可见逐帧、屏外低频和入镜更新；不把全文档源序/每步随机完全一致继续当屏外近似策略的硬目标，也不放松作者保存、同版新帧和真实资源生命周期。具体实现尚未分派，GPU并行仍按降频后的实际热点继续评估。

## work82新增参考入账（2026-11-07）

用户更新目标加入[work82结论汇总](../../../war3dll/work82_kkwe_vs_v3_perf/docs/00-结论汇总.md)，根已阅读该文及其[work81源码核查](../../../war3dll/work81_war3_vs_v3_perf/docs/01-V3源码核查.md)与相关归因段，研究仓来源dfec6870。没有运行KKWE/原客户端取证或新增对比基线；下表按当前调用链与r18记录采纳边界，避免重复验证和沿旧热点施工。

| 文档建议/判断 | 当前处理与依据 |
|---|---|
| 缓存/状态脏标记、按需更新、数据共享；CPU准备与实际绘制规模不匹配 | 采纳方向。局部作者/地形GPU更新及定义共享已存在；本批进一步消掉6618实例的重复曲线求值，完成后用新profile继续选大头。 |
| Go约50MiB/帧是语言/安全链代价，C++稳态零分配 | 约50MiB是V3当前架构实测，不是Go不可避免的成本；KKWE“零分配”静态机制不能代替同图运行分配/FPS实测。保资源所有权，但不能把每帧全量复制解释为不可优化。 |
| 每帧整池逻辑摘要是当前主要发布成本 | 不按当前热路径采纳。pre2_snapshot.go:244的SnapshotForRenderModels冻结选择集后调用renderDigest；SnapshotForRender同样走renderOnly分支，只有完整Snapshot调用digest/writeLogicalDigest。work81引用m30的42.2ms是旧基线；当前r18热点为节点准备/PRE2发布与COW，不重复整池摘要优化。 |
| Step每帧无条件积分全部发射器 | 需限定。globalStepEmitter在flags含0x40时只清位，已发布实例的积分由publishNodeRuntime→stepEmitter承担；完整屏外运行确实保留，但不能把全局遍历和参数发布重复算两遍。 |
| 改K点只影响≤4chunk/64顶点 | 作为原生单点或有限局部失效机制参考，不能推广到任意大刷笔/大矩形；本图81×81编辑另有实际依赖扩展与WPM维护证据。V3已无旧v1整图差分/整代换代。 |
| 按需重绘/静态对象与V3连续动画工作量不同 | 采纳比较口径；没有KKWE同图实测，不承诺其FPS。完整动态预览与编辑的现有能力仍保留，报告引用本仓禁做项不能反向升级为新的用户指令；机制调整须符合用户视觉和性能目标并在具体合同中说明。 |
| 不照搬D3D8、逐draw glFinish、流式地形或全局堆排序；保现代GPU蒙皮/静态驻留 | 采纳，当前已有GPU蒙皮与静态几何。GPU迁移须针对尚在CPU的真实大头，并计上传/同步/CPU消费者；不为改API名重做已有能力。 |

后续重点沿新profile检视全量状态复制/分配、重复CPU取样及渲染提交准备，保实际生命周期而减少重复工作；不以“安全税/语言税/工作量不同”为停止优化理由。外部研究原件未改，当前修正与实施/验证结果统一留此表和既有阶段记录。

## 第二十一批owner早轮询合同（2026-11-07）

阶段提交25df9d6后已按原20阶段/25替换采集r17：20.138s/285 Present，含采样14.153 FPS、CPU105.76ms/帧，不替代正常16.011。分配14141.96MiB/18797711次、28自然GC/0强制GC；inclusive墙钟Tick66.833ms、publishEffects49.651ms、普通节点8.340ms、Renderer.Prepare15.391ms。rect窗口2.97s/4.25CPU秒，PlanMaintenance由r16的0.81s降至0.57s，pathing闭包0.67s→0.40s，WPM消费者仍约0.35s；三次维护墙钟856.68→599.66ms，Query0.50s。drag笔画500.15ms/16个Stamp202.61ms，四次维护239.12ms；small三笔画10.76ms/Stamp9.98ms，十二次维护198.23ms。CPU父子不相加，客户端含采样时间不冒正常结果。

根进一步读取现有job时间戳，无新实测：正常combined-r19小笔画/拖动/矩形的PresentedUTC至CompletedUTC中位56.954/64.890/63.433ms，r17分别60.331/69.604/64.935ms。源码对应Host.Update先执行owner回调/Controller.Tick，Tick先消费完成状态后执行约66ms帧准备；Host.Render随后才PollSceneCompletions。该API在scene_readback.vk.go:230使用GetFenceStatus，NotReady跳过，不等待、不重置fence、不额外提交；只交付真实完成回执，命令与资源claims仍原slot退休。V3 host_windows.go:50固定RenderThread=false，startOwnerFrames验证窗口owner，可在Tick前合法调用既有API。

- C仅在host_windows.go既有owner frame中、HostState处理之后和Controller.Tick之前调用一次PrimaryDevice().PollSceneCompletions。沿既有宿主初始化前置，不加nil兜底、timer、goroutine或轮询循环，不改FW/libs，不调用WaitForSceneTeardown/WaitIdle/强制提交。FW原Render阶段轮询保留，处理早时点尚未完成的fence。
- Tick仍恰好执行一次，包括早轮询返回错误时；保持现UI输入、关闭、暂停/resize、恢复和Host.Render错误处理链，不能因早轮询错误饿死恢复事件。优先把早轮询错误交给现uiFrameError，否则沿Tick错误；不改外部Job/Receipt/FrameStatus字段或时间戳，不提前假发completed/presented。
- Controller.tickViewAndJobs及goalMatches、完整Doc/Revision/Scene/Token/Scope/Simulation/尺寸门不改。只让已完成GPU回执在本次Tick读到；模型准备、时钟、随机、dirty和真实lease/资源退休语义不改。收益只由正常实图时长和同一job时间戳判断，不靠跳过fence或缩减后置条件。
- 不为这段顺序接线另造可注入框架或映射实现的测试。C仅跑nativehost的TestNativeUIOwnerFramesStaySerialAfterLoadFailure与TestNativeUIOwnerFramesRejectRealWorkerThread一次；根集中render的TestR96ReadbackCompletionLeaseRetirement、TestR96RecoverRequiredStickyUntilReplacement，以及app的TestControllerFrameErrorNeedsCurrentSuccessfulReceipt、TestR3ControllerFrameGoalsBindSimulationAndFreshSample。上述为支撑合同，真正早轮询由单次build-r20/combined-r20验收，并比较Present至完成回执；不跑整包/race。阶段提交后更新profile-r18再选下一批。

新C在tmp/wt/perf-owner-completions实施，仅产品接线。继续2GiB、Go1.26.0/遥测off和固定FW；从创建时就使用独立临时modfile指向主仓框架，不删除空占位或建立junction。根源审/测试/串行合并；本阶段是编辑等待关键链优化，不把代码行数少当作收益小，也不预填“一帧必省”。

实施与CPU：C源5266ed2→主线6d65501，仅host_windows.go一文件+8/-2；根核早poll→无条件一次Tick→优先poll错误的现UI路径，原FW尾轮询/非等待/真实完成语义未动。owner两父首过0.349s；主线render两父0.783s、app两父0.381s均首过，原件owner-completions-cpu-r0.jsonl、combined21-r0.jsonl及来源/status/go-env；未跑整包/race或改变测试。新WT以原Git工作树移除方式成功清理，已清44个；第二十批被拒目录及其WT未动，正式与环境证据保留。尚待正式回执时序与编辑收益验证。

正常实图：f4819df正式perf-owner-completions-r20，combined-r20一次通过。小笔画apply/Undo/Redo中位0.262/0.299/0.246s，较前少0.022/0.070/0.052s；拖动0.793/0.280/0.283s，apply多0.062s而Undo/Redo少0.089/0.106s；矩形0.797/0.725/0.750s，少0.058/0.008/0.012s。全部15项的Present到Completed记录间隔为0–1ms、各场景中位0ms（前57–65ms），只是非等待回执交付时序，非GPU执行时间为零；两个时间戳仍在原独立回调写入，未被代码重标。313次成功Present/15.627 FPS、CPU94.10ms/帧，冷开10.575s、保存2.064s、稳态Private1456.51MiB，最终/峰值Private1738.34MiB。FPS较前低2.39%、冷开多0.194s、保存多0.228s、峰值多4.81MiB，CPU帧耗少4.73ms、稳态少11.285MiB；单次同图/机位、新PID、暖10秒/两窗10秒，不归因全部波动或冒全面改善。

三类HTTP编辑、历史、恢复、新帧、保存审计、新PID冷开通过；9927点变化，仅doo/w3e/wpm变化、3110成员无增删/内部变化，前缀/写集保全，冷开全点相同。返回/冷开各128项Scalar查询、sample768/24；默认→广角→返回发射器29→292→29、绘制19→27→19，完整稳态21349发射器/358500存活/429196槽。三PNG经根查看未见明显新增缺失，非全视角/原机像素或独立GPU时间证据。原件profile/xfsj-combined-r20/result.json、save-audit.json、build-r20/build-result.json；基线时序分析profile-present-completion-r17.json来自既有记录，不是新采样。阶段结果先提交，再更新profile-r18；44WT已清，第二十批WT及已拒清理类型保持。

阶段后profile已更新：b23b5c0上r18沿原20阶段/25替换、原xfsj-cost.py一次完成。稳态20.008s/288 Present，含采样14.394 FPS、CPU103.95ms/帧；正常15.627保持。分配14281.20MiB/18967201次，约49.588MiB/65858次每帧，27自然GC/0强制GC。阶段端点计数287–289，inclusive均值Tick65.555ms、publishEffects48.650ms、普通节点8.318ms、Renderer.Prepare15.160ms；CPU累计NodePose.prepare5.42s、PRE2 publishParams4.87s、Renderer.Prepare4.06s，不能把父子累加或当GPU时间。

rect窗口2.85s/4.05CPU秒，PlanMaintenance0.57s、pathing闭包0.38s/WPM0.35s、Query0.51s；三次维护墙钟625.47ms，仍接近上轮600ms，未恢复逐块冻结成本。small三个Stamp合计15.92ms，但runBrushStroke151.47ms、十二次维护282.42ms，帧链本窗口Tick111.30ms/publishEffects83.32ms，比r17诊断高；drag笔画570.55ms/16Stamp236.14ms、四维护302.34ms。保留波动原件，不因正常编辑改善而掩盖诊断下等待增大，也不把未改的计算路径直接归因给早轮询。三个场景Present至完成回执中位0/0.508/0ms，最大约1.062ms，原真实门保持。原件profile-cum-r18.txt、profile-rect-author-r18.txt、profile-pre2-cum-r18.txt与profile/xfsj-profile-r18；没有重跑旧基线或扩大矩阵。

下一阶段按新profile回到效果发布和renderer准备，根先确定可整体消掉的重复工作及GPU驻留所有权，再给实施代理具体白名单。GPU单独矩阵/积分小叶搬迁仍不足以消除状态复制、CPU消费者和同步；不新设一个仅用名称宣称GPU优化的子任务，不重复完成轮询/小摘要/局部排序的微调。当前阶段已提交及更新profile，整体优秀目标继续。

第二十二批前根定向核量：r18 NodePose.prepare的采样约1.66CPU秒、采样正文键0.95s、矩阵变换约1.36s；多实例默认锚按同定义同序列起点建立，采样本身不读实例World/Camera。先用一次临时overlay在真实地图第64个及之后首个普通动态pose整帧计数：以完整定义、Time、PreF、原hint内容和显式global输入划分等价请求，统计实例数/重复节点数；下一帧写一次JSON并关闭采集，不替换采样、不编辑、不保存，不把该诊断作性能基线。沿原launch/open/stop，未重复r18或实图验收。根据实际重复量决定整段共享取样是否优先于GPU矩阵迁移，低收益则不分派；探针和证据只在tmp/perf-20261107/node-sample-census-r0及对应bin验证槽，沿2GiB与原工具环境。

GPU方向的本轮取舍：r17的NodePose.prepare5.11CPU秒、PRE2 publishParams5.05s（含step2.40s、detachPool1.12s）仍是成组迁移候选；不能只搬积分后逐帧回读全状态。现renderer已有静态几何/UV存储与GPU矩阵调色板蒙皮（model_pages.go约550–580），当前可见模型sampleModel仅0.21CPU秒、PRE2几何投影0.65s，先重做它们无法覆盖主要发布成本。work68的war3现代化优化.md中静态驻留/实例化/减少CPU流式拷贝仅作方向参考；54.89MB、300FPS等推算不是本图实测，“无视锥剔除”等已被后续资料修正，不采为事实。屏外停模拟/单次dt快进建议本批不采用；原tmp建议的字节准入也已被现行用户规则和接口替代。后续继续根据新profile审定节点/粒子持续驻留的完整CPU消费者、上传与同步方案，不提前授予GPU产品写入。

## 第二十批WPM只读来源快照合同（2026-11-07）

根沿r16矩形profile进一步核清：prepareSchedule的pathing闭包累计0.67CPU秒，其中freezeStage0.25s、实际pathing消费者0.38s（含WPM0.34s与执行摘要约0.04s）。完整freeze会复制resident列、封schedule键、建立整State头并撤销writer页写权，下一块清dirty又重建页；Doc的WPM消费者实际只读作者点、表、special及来源键，不消费调度目录或显示代价。故本批从流程上取消这类不需要的完整快照，执行摘要小叶延后。

- cliff新增只读`SchedulePathingSource`接口，只含Layout、NativePoints、ProjectAuthorPoint、RuntimeGroundCount、RuntimeGround、SpecialRuntime、AuthorKey、PaletteKey八个既有读面（签名同State）。私有实现捕获当次State值副本并去掉schedule引用，或等价捕获这些读面所需的不可变根；不回指正在变化的n，不公开State/Info/ScheduleInfo/可写页。现pageSet/native/layer/special根沿已有不可变COW保持，getter委托原读逻辑，不另建验证层。保存该读面也不得看见后续作者/表修改；不是依赖调用者不留指针的临时裸借用。
- 新增`SchedulePathingReadExecution{Chunk ChunkID; Deferrable bool; Source SchedulePathingSource}`、`SchedulePathingReadConsumer func(SchedulePathingReadExecution) (SchedulePathingResult,error)`，新`PrepareScheduleMarkerReadConsumed(before,in,snapshot,limits,consume,readPathing)`签名与现marker入口相同四个前置参数及原ScheduleStageConsumer，最后使用新read consumer，不需要历史未用prefix-holder参数。既有PrepareSchedule/Consumed/PathingConsumed/MarkerConsumed完整冻结路径与原类型保持。
- 共用同一prepareSchedule核心，只增加可选新pathing消费者。新入口的真实pathing调用捕获来源快照，不执行freezeStage、writer.freeze、resident复制、schedule封口或refreshTopologyCost；原Build/Height/Material及旧pathing入口仍原freeze流程。两种消费者均为空时保持原错误。实际调用位置/Chunk/Deferrable、Deferred反馈、VisitedCells≤256、Selector1Changed、Dirty清0100/置0020及action/调用次序完全不变；不跳WPM计算、不延迟作者完整性或新帧门。
- 根已核State.sealKeys只更新derived/key，八个只读方法不依赖这些或schedule；State.AuthorKey/PaletteKey按真实作者/表根计算。新视图不得伪造完整State身份。最终State/Source/Order/Scope/行为键与完整接口相同；实际CopiedBytes/分配可减少，不把旧复制成本锁为expected。
- editdoc的terrainPathingKernel.stage、rebuildTerrainMaintenanceChunk、maintenanceChunkRect、executedPathingStageKey改接上述只读接口，既有*cliff.State仍实现它，直接测试可继续传旧State。PlanMaintenance仅换新入口及新pathing回调Source，原blight/marker consume不改；校验实际形状、Native来源、ProjectAuthorPoint已知位、palette/special与执行摘要原字流、六许可位/其他层/计数及唯一接纳点保留。不增加字节准入、完整性门或异步队列。
- 新TestSchedulePathingReadSourceSnapshot用已有真实schedule夹具对照旧完整路径和新读面路径：逐回调读面/顺序/反馈相同，最终关键身份/dirty/action/输出相同，跨后续调用保留的来源仍读到其原作者/表/Native；错误返回保旧root，Deferred保原位置。不得要求复制统计相同，不读存档或重造完整测试框架。必要私有fixture只机械适配，原WPM/随机/历史expected不变。
- A两包定向合计六父：cliff的新父、TestR21NativePathingPhysicalPassPolicyAndBuildOrder、TestScheduledPathingDeferredToNextPass；editdoc的TestR21MaintenancePathingBoundsLowSixAndSelectorFeedback、TestR21MaintenancePathingSaveRecoveryHistoryAndBudget、TestR21HeightPathingScheduleAndFailureAtomicity。各包一次go test -json -count=1，不整包/race。根组合TestTerrainGlobalControllerOffsetUndo与TestR25ControllerCompositeCloneGrantAndAtomicHistory，再一次正常combined-r19/build-r19，提交后更新稳态/编辑profile-r17。

新A在tmp/wt/perf-pathing-source-view实施，证据pathing-source-cliff-cpu-r0.jsonl、pathing-source-editdoc-cpu-r0.jsonl和go-env-r0.json；沿原2GiB、Go1.26.0/遥测off、固定FW/libs。此项针对维护链实测成本，不扩GPU新功能。GPU已有compute/间接接口和M10B时间戳能力仍保候选；CPU消费者/提交与回读依赖继续由根评估，不用小摘要或小绘制叶替代主要任务。

本WT环境接线调整：自动审批审核在进程启动前拒绝了两次删除空third_party/kaiju占位并建立junction的操作，仅返回`blocked by policy`，实际未删除或建立链接。不再重试该操作，也不通过删除外层WT完成被拒的删除。改用保留目录的临时`-modfile`：bin/0.17.52/verification/perf-pathing-source-view/module/go.mod及同目录原go.sum副本，仅将kaiju replace改到主仓固定框架绝对路径；主仓模块文件、FW/libs及gitlink未改。根go list已确认解析到7bcb102框架，证据tmp/perf-20261107/pathing-source-module-r0.json。六父测试沿原范围加入该modfile；本WT暂保留，累计已清43WT不增加。首次go list输出相对路径误指不存在目录，修正为绝对证据路径后执行成功，未启动产品或扩大测试。

实施与CPU：A源fc1f256→主线96c198b，仅五个授权产品/测试文件。根核新来源为私有State值副本且不持schedule，getter沿原不可变根，旧完整入口/其它阶段冻结及反馈接纳尾保持。新父对照两种真实来源、后继作者/表/Native更换、保留视图、Deferred续笔及失败旧root；六父r0首轮通过（cliff0.466s、editdoc0.821s）。根96c198b上两父组合首轮通过（0.862s），原件combined20-r0.jsonl及source/status/go-env-r0；实际Go1.26.0、遥测off。尚未把省去冻结的源码结论表述为实图性能收益，不跑整包/race。

正常实图：dee640c正式perf-pathing-source-r19，单次combined-r19。矩形apply/Undo/Redo为0.855/0.733/0.762s，较上批少0.149/0.103/0.171s；16点拖动0.731/0.369/0.389s，apply少0.068s、Undo多0.071s；小笔画中位0.284/0.369/0.297s，apply少0.104s。323次Present/16.011 FPS、CPU98.83ms/帧，冷开10.381s、保存1.835s、稳态Private1467.795MiB、编辑后累计PeakPrivate1733.53MiB。矩形关键路径改善，FPS约高0.92%；CPU帧耗多2.78ms、冷开多0.252s、峰值多81.76MiB，未各项同向。仍同图/机位、新PID、热身10秒和两窗10秒，无并行编译/测试、未清OS缓存，不作统计显著或单模块因果结论。

三类HTTP编辑、历史、恢复、新帧、保存审计及新PID冷开通过；实际改变9927点，仅doo/w3e/wpm变化，3110成员无增删/内部变化，前缀/写集保全，冷开全点相同。返回/冷开各128项Scalar查询通过，sample834/21；默认→广角→返回发射器29→292→29、绘制19→27→19，完整稳态21349发射器/356930存活/429332槽。根已看三PNG，未见明显新增缺失，仍非全视角或原机像素等价，独立GPU时间未测。原件profile/xfsj-combined-r19/result.json、save-audit.json、build-r19/build-result.json及normal-summary.json。先提交阶段结果，再更新profile-r17；本次不重复已过CPU或旧正常基线，WT保留边界见上文。

## 第十八批提交后的profile更新与第十九批决定

阶段提交05d4967后沿当前20阶段overlay（25替换）与原xfsj-cost.py profile模式完成r15，无新框架/产品改动。稳态20.028s/310帧，含采样15.478 FPS、CPU98.84ms/帧；正常仍为ff4e4b2的15.525 FPS。分配15367.96MiB/20390398次、30自然GC/0强制GC，约49.574MiB/65775次每帧。inclusive墙钟Tick60.839ms、publishEffects45.352ms、普通节点7.810ms、Renderer.Prepare13.843ms；父子不相加。

编辑新结果：small窗口3.77s/5.94CPU秒，三个runBrushStroke共52.25ms、三个StampBrush共12.14ms，主要仍受帧链影响；drag窗口2.03s/3.05CPU秒，runBrushStroke567.64ms、16个StampBrush共282.59ms；rect窗口3.25s/4.74CPU秒，HeightDependencies.Query累计0.82s（mapassign0.54s）、planTerrain1.13s、PlanMaintenance0.72s（CPU样本），三个维护墙钟共755.10ms。原件profile-{small,drag,rect}-{cum,author}-r15.txt、profile-rect-height-{cum,lines}-r15.txt及原profile JSON。只依据新源定位，不把采样窗口客户端时长当正常验收数据。

根按源码定位到Query的资格扩展：每个初始qual点先取18bit别名a，向9×9区域逐点写map，再对a的3×3邻点各取第二次18bit别名b并逐点写5×5区域。大矩形区域高度重叠，带来大量重复哈希插入。新阶段先消掉这种算法级重复，保原资格集合；它直接影响作者计划及Undo/Redo，优先于小分配微调。

GPU评估的当前证据：固定FW已提供SceneDispatch、CreateComputePipeline、buffer/barrier及间接绘制入口，不需因缺API先停工。r15 CPU节点Prepare累计5.47s、PRE2 publishParams4.84s/stepEmitter2.47s是值得评估的成组候选；单独PRE2可画投影materialize只有0.53s/310帧，不先围绕该小叶迁移。NodePose还同步供PRE2、附件与灯的CPU消费者使用（pre2_sample.go:140、attachment.go:171、local_light.go:160）；只搬矩阵或积分并逐帧读回会引入同步，应评估连同运行状态驻留的完整链。尚无本轮GPU端到端计时，不把CPU profile当GPU耗时；当前先落编辑依赖并集，GPU候选继续由根据这些实际依赖审定，未授权新GPU产品写入。

### 第十九批高度资格并集合同

- 仅替换HeightDependencies.Query中现有资格区域展开子步骤，可提一个私有helper用于这段独立算法及直接比较；不扩成通用集合框架。初始qual仍由原ordered、native/reverse执行块、法线候选和readAt形成，不能边遍历边递归扩展；其它NativeVisits/ReverseVisits/Execution/PointNormalWrites/SurfaceCells顺序及构造保持。
- 将每个合法矩形区域拆为裁剪后的扫描行闭区间，用点线性索引表示，按起点排序、重叠或相邻区间合并后，每个并集点只写入qual一次。保初始qual全部点，不用全局包围矩形补洞，不建全地图bitset/常驻缓存/新预算。
- 对a=(p&0x3ffff)先加入原半径4区域。a周围合法3×3邻点的未掩码线性索引若与b=(raw&0x3ffff)相同，其半径2区域必在a半径3内，已包含于半径4，可省重复；仅对真正发生第二别名变化的b继续加入半径2区域。裁剪均用原Width/Height，不能以地图较小或普通位置为由删除第二别名。GridLayout已约束点数≤MaxUint32，合并端点按有效PointID处理，不加新输入门。
- QualificationPoints/Cells/Chunks仍按原升序输出，原未知位/远端special读资格和失败语义完整保持。无需修改公开类型、来源/Revision/lease门或实际高度/法线求值；旧root只读。
- 新TestHeightQualificationRegionUnion以实施前旧嵌套逐点展开作独立参考（固定在测试源码，注明05d4967的dependencies.go:222–248），比较完整集合，不读取归档文件、不用新输出反算预期。固定空/角点/相离区域含洞、81×81重叠区域、非2次幂宽度及跨0x3ffff/0x40000的二级别名边界；用CompileLayout建合法形状，不另建大随机矩阵。旧完整Query数值/资格expected保持。
- A五父一次：新父、TestR6CliffHeightNativeAndValueReverseReference、TestR6CliffHeightColdHotReadPlanReference、TestR6CliffHeightWholeChunkNormalReference、TestR9SpecialHeightDependenciesCOWAndRestore（含已有真实远端18bit子项）。根组合TestTerrainGlobalControllerOffsetUndo与TestBrushStrokeMatchesSeparateCallsAndRollsBack，再正常combined-r18/build-r18；阶段验收提交后更新稳态/编辑profile-r16，不重跑旧基线或整包。

新A在tmp/wt/perf-height-qualification-union实施，证据height-qualification-cpu-r0.jsonl和go-env-r0.json；沿tmp/perf-20261107/2GiB与固定工具/FW环境。根负责源审、集成、实图与清WT，代理只实施。该路线来自更新后的编辑大头，不把旧冷开/保存热点或内存指标当下一阶段优先项。

实施与CPU：A源b73dd3d→8d57557，只改dependencies.go及独立旧算法参照测试。根已核未掩码第二邻域确为首层半径4的子集、真实wrap仍执行、闭区间裁剪/合并不填洞，初始qual只在收集结束后写入。五父同次首过（8.014s），含六固定新子项与既有远端special别名；原件height-qualification-cpu-r0.jsonl。根8d57557组合使用TestTerrainGlobalControllerOffsetUndo与TestBrushStrokeMatchesSeparateCallsAndRollsBack，命令/源/status/实际环境保combined19原件。本WT/junction已清、累计43WT；根两父首轮通过（包输出1.021s）；尚待正常实图，不把等价CPU当性能收益。

正常实图：06df78c正式perf-height-union-r18，单次combined-r18。矩形apply/Undo/Redo为1.003/0.836/0.933s，较上批少0.133/0.161/0.080s；16点拖动0.800/0.299/0.413s，apply少0.054s但redo多0.069s；小笔画中位0.388/0.358/0.293s，apply多0.106s。319次Present/15.864 FPS、CPU96.05ms/帧，冷开10.129s、保存1.912s、稳态Private1466.165MiB、编辑后累计PeakPrivate1651.77MiB。编辑大项有改善但未覆盖所有场景，FPS高约2.19%；仍单次同图/机位、新PID、热身10秒和两窗10秒，无并行编译/测试、未清OS缓存，不作统计或单模块因果结论。

三类HTTP编辑、历史、恢复、新帧、保存审计及新PID冷开通过；实际改变9927点，仅doo/w3e/wpm变化，3110成员无增删/内部变化，前缀/写集保全，冷开全点相同。返回/冷开各128项Scalar查询通过，sample844/25；默认→广角→返回发射器29→292→29、默认/返回19批、广角23批，完整稳态21349发射器/358332存活/429162槽。根已看三PNG，未见明显新增缺失，仍非全视角或原机像素等价，独立GPU时间未测。原件profile/xfsj-combined-r18/result.json、save-audit.json、build-r18/build-result.json及normal-summary.json。

本阶段验收提交后立即更新profile-r16稳态及编辑窗口，不因预期的并集收益跳过热点迁移分析。43WT已清，正式/证据及新构建槽保留，未重试已拒类型清理；主线仅两用户未跟踪文件，整体目标继续。

阶段后profile已更新：6f34f67上r16沿原20阶段/25替换及原xfsj-cost.py，steady/small/drag/rect一次完成。稳态20.100s/283 Present、含采样14.079 FPS、CPU107.22ms/帧，不覆盖正常15.864；窗口283帧与阶段计数282/283存在端点差异。MemStats13999.83MiB/18607171次、28自然GC/0强制GC；inclusive墙钟Tick67.062ms、publishEffects49.773ms、普通节点8.366ms、Renderer.Prepare15.479ms。产品本批只改编辑资格，不能把此采样FPS波动归因给并集或当GPU时间。

新的编辑热点：rect窗口3.12s/4.85CPU秒，Query0.49s（前r15为0.82s），新区域并集0.22s/其中排序0.20s；planTerrain0.84s、PlanMaintenance0.81s、其中pathing维护0.34s、拓扑0.38s，均inclusive不得相加。三个维护墙钟合计856.68ms；drag的runBrushStroke墙钟514.15ms、16个StampBrush206.26ms（前567.64/282.59ms），四次维护241.51ms。small三个StampBrush共9.04ms、完整runBrushStroke48.70ms，等待帧链仍占主导。原件profile-{small,drag,rect}-author-r16.txt、profile-rect-height-cum-r16.txt、profile-cum-r16.txt与profile/xfsj-profile-r16。

按用户阶段决策规则，不继续追区间排序的局部0.20s，先核维护和呈现链的大成本，GPU方向保节点/粒子持续驻留整体路径评估。后续已按上文第二十批合同分派WPM只读来源快照；不把未测迁移收益当更高FPS承诺，冷开/保存旧线索继续后排。最新指标及源写入verification-summary.json，第十九批阶段流程已收口，整体优秀目标未完成。

## 综合性能第十八批实施合同（2026-11-07）

根已核PRE2三个held/active/retired目录：reserveDirectory目前每次不足即按len+extra精确make；冷图逐模型RegisterPrototype/CloneInstance/激活反复复制。r14冷开样本分配762.16MiB在该函数。与第十六批粒子池不同，此处后续确有append消费cap余量，适合标准Go增长。完整writeLogicalDigest只封目录len和源序ID，不含目录cap；Cost只有真实模型/发射器/粒子数量，目录预留不是协议身份。WarmClone三列始终自有复制，热帧不需要继承冷构造未用预留。

- A1保reserveDirectory的原extra/表示范围错误门及无增长早返，将最后make/copy改为`slices.Grow(*directory, extra)`；由当前Go的标准摊还增长决定新cap，不造自定义倍增策略、不变append与ID顺序、不增加预算门。这里的directory与particles/slots完全不同，粒子池仍严格实际槽数容量。
- p2copyDirectory改为make(len(source))再copy，候选独占三列只复制有效ID，len/cap均为有效长度；空源继续非nil空切片，旧源容量和内容不写。不共享可写目录、不改变模型/发射器索引COW、退休、aux或随机抽词。源中的预留尾不进入逻辑摘要，暖克隆前后Snapshot与Cost保持。
- 新增精简TestPRE2DirectoryGrowthAndWarmCopy：固定4096个顺序ID逐项reserve/append，核全部ID与len、容量可用于后续append；记录底层更换次数应≤32，排除每次全复制，不锁死Go的具体容量序列。带未用cap的目录暖复制后cap=len、旧根/兄弟写入隔离，nil/零长源非nil空语义保持；通过真实WarmClone覆盖三目录，不从got回填expected。
- 五父一次：新父、TestR13PRE2ConstructorCloneHeldAndSharedCRT、TestR13PRE2PublicationPostorderAndNativeGlobalSkip、TestR13PRE2RetiredLifetimeAndWarmCandidateIsolation、TestR86anPRE2WarmCloneImmutableDirectories。旧随机/槽序/冻结摘要expected保持；不跑整包/race/checkptr，不另建微基准矩阵。

复用A1在tmp/wt/perf-pre2-directory-growth实施，证据pre2-directory-growth-cpu-r0.jsonl及go-env-r0.json，沿原2GiB/Go1.26.0/遥测off环境。根组合用R13时钟/暂停和R16混合两个app父，再单次正常combined-r17/build-r17；完成并提交后更新profile-r15稳态及编辑窗口。地形和保存按上文用户新路线延后决定，不给子代理调研、归档或产品验收任务，不依据热点总量直接改全包或删来源门。

实施与CPU：A源0bba3f4→57e93d0，根已源审Grow只改变目录预留、暖复制独占且不带无用cap、粒子容量和原逻辑摘要未动。五父首轮通过（0.221s）；根57e93d0上R13时钟/暂停与R16混合两父首轮通过（0.511s），原件combined18-r0.jsonl及来源/status/go-env。实际Go1.26.0、遥测off；本WT/junction已清、累计42WT，只保两用户未跟踪文件。尚待正式实图，不以少分配推定编辑或FPS收益。

正常实图：ff4e4b2正式perf-directory-growth-r17，原xfsj-cost.py单次combined-r17。小笔画/Undo/Redo中位0.282/0.389/0.312s，16点拖动0.854s、矩形1.136s，后两类Undo/Redo0.422/0.343s与0.997/1.013s。313 Present/15.525 FPS、CPU99.94ms/帧，冷开10.444s、保存1.923s、稳态Private1463.70MiB。较上批小笔画/拖动/矩形apply快0.062/0.064/0.034s、FPS高2.87%、冷开少0.573s；小笔画Undo回退、CPU帧耗基本不变、保存约3ms差异不当收益。编辑后当前Private1674.91MiB、累计峰值1691.97MiB，后者比上批高92.64MiB。仍同机位/新PID/热身10秒/两窗10秒，无并行编译或测试、未清OS缓存，单次观察不作统计或单模块归因。

功能三类HTTP编辑、历史、恢复、新帧、保存审计和新PID冷开通过；矩形9927点，仅doo/w3e/wpm变化，3110成员无增删/内部变化，前缀与写集保全，冷开全点相同。返回/冷开各128项Scalar查询通过，sample819/27、revision35/1；默认→广角→返回29→292→29发射器，默认/返回19批、广角27批，完整稳态21349发射器/357802存活/429332槽。三图未见明显新增缺失，仍非全视角或原机像素等价。原件profile/xfsj-combined-r17/result.json、save-audit.json、build-r17/build-result.json及normal-summary.json。

本阶段先完成上述范围与提交，之后立即更新profile-r15稳态/编辑窗口；r14冷开/保存结论仍只保原来源，不据旧热点直接续派。当前42WT已清，正式/证据和新临时构建槽按既有边界保留，未重试已拒类型清理。

## 综合性能第十七批实施合同（2026-11-07）

根已核effect_frame.go:519、shore_runtime.go:20/171与pre2_sample.go:287：每个模型本帧的PRE2秒值完全相同；model.deltas只在构造创建升序SourceOrdinal，之后仅发布前复制、逐项填同一Seconds并回存，没有其他产品消费者。PublishParams仅在当前调用同步消费delta，不保存其切片。r13旧窗口该app函数平铺1290372次/39.50MiB分配，不能把下游池的inclusive混入。新增直接统一输入可连同每模型24字节slice头一起去掉，避免每帧为常量列建对象。

- A1新增`(*PRE2System).PublishParamsUniformDelta(key PRE2ModelKey, input PRE2PublishInput, seconds float32) error`，其seconds明确取代input.Deltas，后者不消费、不新增冲突检查。统一入口只校验一次有限秒值；保系统/实际模型门在它之前。旧PublishParams仍完整验证逐槽数量、SourceOrdinal与有限值，原错误顺序和字句保持。
- 两入口进入同一私有发布实现，通过scalar seconds与uniform bool选择旧逐槽值或统一值，不建临时slice/map/闭包、不改公开输入结构。实际逐源序newActive计数、域绑定、reserveDirectory、NodePose来源/Time/World/Camera校验、publicationOrder、publishProperties、publishNodeRuntime、m.time/published接纳都保原先后；没有统一值的提前积分或跳过静态发布。新有限性门失败不得写模型/池/统计。
- A1新增精简TestPRE2UniformPublishDelta，固定三发射器与已有公开构造，沿0、.125、负值、.5及globalStep/暖候选比较旧逐槽入口的完整快照/随机/槽序；明确新非有限输入拒绝且旧根保全。旧入口坏数量/乱序/非有限错误仍在原父覆盖，不修改既有数值expected。四父一次：新父、TestR13PRE2PublicationPostorderAndNativeGlobalSkip、TestR13PRE2RetiredLifetimeAndWarmCandidateIsolation、TestR113PRE2WarmCloneFirstWriteIsolation；不重复race/checkptr/整包。
- C在A1合入后把publishEffectModel切至统一入口，原PRE2PublishDelta计算、previousMS/first更新时机、pre2VisibilityF成功时机、NodePose与各域输入保持；删effectModel.deltas字段、construct中的分配/填序和本帧复制，不另加冷缓存、局部array、pool或新字段。普通、岸浪、附件/PREM/SPN沿原同一调用点；RIBB单node回调不改。
- C三父一次：TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort、TestR13EffectsIntegerClockPauseWarmAndFrozenInput、TestR16ControllerRibbonPostorderTickAndMixedPublication。现真实时钟/暂停/暖重送与失败旧根expected保持；不为删除内部列增加镜像测试，其他直接私有fixture仅必要编译适配。

根还核NodePose.prepare的两矩阵列始终同body生成、复用和释放；每列len/cap都是len(d.nodes)，借用消费者仅同步取值或持冻结body。A2只把该处两个make合为一个`make([]nativeNodeMatrix, 2*len(d.nodes))`，以三索引切片得到前后两列，各len/cap仍严格等于节点数。无unsafe新视图、跨实例共享、全局pool或新的溢出门；既有定义已真实持有节点目录，不增加无法到达的重复检查。保零节点非nil空切片语义、求值次序、动态/静态复用及按需摘要。冷ModelPublication.clone与Ribbon独立构造暂不改，仍保原深复制。

两列无Go指针，现Quote/visitor按各视图cap计字节之和仍等于整块，不改身份顺序或删除任一视图；不同Prepare非复用时的可写块独立，旧body不能被覆盖。在R46现预算/所有权父中补两列完整cap边界与不重叠的必要断言，保旧数值/摘要预期。A2五父一次：TestR46NodePoseHistoryCloneWarmAndFailure、TestR46NodePoseCommonConsumersAndReframe、TestR46NodePoseBudgetAndAllocationOwnership、TestNodePoseSampleInputReuseTRSAndHistory、TestNodePoseSampleInputReuseGlobalsAndAllocations；不重跑上批按需缓存race或整包。

复用A1/A2在tmp/wt/perf-pre2-uniform-delta、perf-node-matrix-pair；C待根合入A1后新建tmp/wt/perf-effect-uniform-delta。证据pre2-uniform-delta-cpu-r0.jsonl、node-matrix-pair-cpu-r0.jsonl、effect-uniform-delta-cpu-r0.jsonl及各go-env-r0.json。根组合R79 PREM、R92e事件附件和R86ax普通静态节点三个app父，再一次正常combined-r16/build-r16；继续tmp/perf-20261107/2GiB及固定工具环境，不并行产品计时。性能只报告组合真实观察，allocator取整与当前瓶颈变化不从旧profile推测为新实测。

组合发现的上批测试适配遗漏：848945a组合中R79/R92e通过，R86ax在static_node_publication_r86ax_test.go:118仍要求三个共享身份而失败。其check先调用Info，按第十六批合同实际已存在独立32字节摘要值；静态重封应共享body、两个矩阵视图及该摘要值共四身份，旧“三项”断言过时。此处不改产品，不重跑上批基线；授权C在tmp/wt/perf-node-key-count修正该父中已请求Info后的精确共享计数与来源注释，保全部矩阵/时间/来源/旧bundle断言。根仅复验此父到combined17-r1.jsonl，已过两父保r0原件。此前C三父是在按需摘要合入前的基线执行，不能冒充合入后的此项覆盖。

实施与CPU：A1源84204e→3ac6531，四父首过（0.209s）；A2源31c9fff→7b9ac5d，首轮五父中四父通过，新增R46夹具目标未列入needed而被NodeWorld拒绝，换既有真实附件祖先链后仅该父r1通过（0.251s），产品三行未改。C源b843dc9→848945a，三个既有父首过（0.582s）；根组合R79/R92e通过，R86ax旧三身份计数失败；C源a740503→aba8d7f只改计数/注释，根仅R86ax复验通过（0.520s）。上述结果跨不同来源和两次局部复验，不称单次全绿。原件各cpu-r0/r1与combined17-r0/r1.jsonl、来源/status/实际go-env；Go1.26.0、遥测off，41个本目标WT/junction已清，分支保留。

本批追加一次诊断的必要性：此前诊断只覆盖稳态，最近两批已改变容量、摘要与分配链，尚无当前冷开/保存热点证据。沿已验generate_overlay.py的当前20阶段定义与文件握手，仅在tmp工具xfsj-load-save-profile.py前后增load/save窗口：新PID实际开图至可呈现→热身10秒→稳态20秒→原中心81×81偏移命令一次→SaveAs。复用common.launch/author/save和既有客户端，不重做三类循环、审计或再次冷开；这些功能由此前正常实图覆盖。相较重复全验收约80秒，新工具约45秒并一次得到三个缺项，只有窗口与结果采集改动；仍同原图只读，SaveAs留独立bin槽，采样结果不覆盖正常计时。诊断不加新产品接口/预算/常驻代码，工具保存sourceSHA与失败原件。

旧r13样本继续只作路线依据：spawn累计0.57s，其中math.sin/cos合计0.14s，现粒子积分已无big.Float；暂不另开Sincos微调矩阵，不据此认定其无效。map控制字匹配2.59s分布于多条链，getEmitter仅0.19s、getModel0.21s，不把总map成本归到某一个索引或先造稀疏表。原件profile-spawn-cpu-r13.txt、profile-maps-cpu-r13.txt；本轮没有为这些旧样本重跑产品。

正常实图：a4b3c8f正式perf-uniform-matrices-r16，原xfsj-cost.py单次combined-r16，两个10秒窗合计302 Present、15.091 FPS、CPU99.86ms/帧，冷开11.017s、稳态Private1466.425MiB。小笔画/Undo/Redo中位0.343/0.294/0.353s、保存1.926s、编辑后累计PeakPrivate1599.33MiB。较上批FPS低6.35%、冷开多0.837s、CPU多6.01ms/帧、保存多0.105s；稳态少10.19MiB、峰值少83.95MiB、小笔画少0.038s。分配和内存方向有收益，整机FPS没有改善证据；不能凭本次下降归因或认定单项无效。同图/机位、新PID、热身10秒、无并行编译/测试、未清OS缓存，单次观察不作统计结论。

三类HTTP编辑/历史/恢复/新帧、保存审计及新PID冷开通过；矩形9927点、仅doo/w3e/wpm变化、3110成员无增删/内部变化，前缀与写集保全，冷开全点相同。计时后返回/冷开各128项Scalar查询通过，sample790/24、revision35/1。默认→广角→返回29→292→29发射器，默认/返回19批、广角23批；稳态完整系统21349发射器/356753存活/429332实际槽。根已看三PNG，未见明显新增缺失，仍不冒全视角或原机像素等价，独立GPU时间未测。原件profile/xfsj-combined-r16/result.json、save-audit.json、build-r16/build-result.json、normal-summary.json。

三阶段诊断：同a4b3c8f，profile-overlay-r14沿20阶段25替换，xfsj-load-save-profile.py合法HTTP冷开/一次矩形/SaveAs首轮完成。含采样冷开10.836s、进程CPU17.469s，稳态20.135s/305 Present/15.147 FPS/CPU101.79ms每帧，保存2.021s/进程CPU5.078s；这些数值不覆盖正常15.091 FPS等结果。稳态MemStats分配15960386632字节/20094041次，49.905MiB/65882次每帧，30自然GC/0强制GC；上一诊断r13是57.284MiB/73936次，不是同源对照。新采样publishEffectModel平铺对象0、下游累计1745074对象；节点prepare平铺5279104对象、池约4.90GiB。CPU NodePose.prepare累计5.26s，前r13为7.30s；新每帧inclusive Tick62.351ms、publishEffects46.338ms、普通节点7.841ms、scalar1.768ms、事件3.007ms、Renderer.Prepare14.350ms，父子不相加。按需摘要等分项减少并未解释整机波动。

冷开新线索：CPU样本18.10s，地形调度prepareSchedule4.07s、prepareTopologyWithSealNative3.34s、pathing冷重建2.14s、sceneimport.prepare2.80s，各有包含关系。分配样本reserveDirectory762.16MiB、math/big.nat.make384.03MiB、water.nativeNumber319.01MiB、cliff.number243.51MiB；MemStats冷开共5965054104字节/49368254次、35自然GC。根核pre2_runtime.go:292每次不足即按len+extra精确分配，逐模型构造重复复制；p2copyDirectory:263暖克隆保原cap，下一批须同时考虑增长与热克隆的未用预留，而非照搬粒子容量规则。地形实际热叶仍需按消费者审定Go浮点替换，不直接全包改类型。

保存新线索：CPU样本4.63s，SaveAs1.88s、saveArchive1.58s、saveChecked1.36s，后者fileSHA256累计0.78s；同时renderer宿主1.64s，不能将总进程CPU当保存独占成本。源码save_checks.go:239入口、:250复制核验和:322发布前多次读取保存基底摘要，复制核验还读目标，另有最终发布摘要。下一步可评估合并复制与验证的重复读取，须保持实际来源、原图保护、原子发布/Revision门与输出字节身份；未授权删门。原件profile-{load-cum,load-alloc,save-cum,save-alloc,save-mpq}-r14.txt、profile-{cum,alloc,objects,delta-objects}-r14.txt及profile/xfsj-profile-r14；诊断分配仍含同期渲染，不冒保存独占量。

本批四WT/junction均清理，累计41WT；正式/诊断EXE、截图、SaveAs及原始证据保留，新构建/环境槽沿前述策略边界保留、未重试拒绝类型。主线仅两用户未跟踪文件；整体目标继续，不把本批范围闭合表述成综合优秀完成。

## 综合性能第十六批实施合同（2026-11-07）

根已沿全部PRE2产品cap引用核清：粒子池cap只用于增长统计、Cost、首写分配及完整逻辑摘要；没有append或把len扩至旧cap尾部的路径。ensurePool一旦desired超len始终重建两列，旧2次幂预留没有减少增长次数。按用户舍弃原生1:1、优先Go综合性能要求，本批改变内部容量策略，不再保留该未使用尾段；实际粒子槽、随机和视觉计算保持。

- ensurePool保原两次f32乘法、1.15因子和p2ftouiLow32，desired≤len继续直接返回；真实增长时capacity=uint64(desired)，不向2次幂取整、不增加几何增长或另一内存额度。生产可达状态始终len(particles)=cap(particles)=len(slots)=cap(slots)，初始nil为0；参数降低不缩现池，仍等原空池aux或真实退休释放。现目录held/active/retired的存储策略不改。
- 保单块newPRE2Pool及完整copy、oldLen新槽生成、free LIFO、live前缀、poolShared/stateShared和旧根隔离；所有有效PoolSlot及可出生数量仍由原len决定，不减少1.15倍实际槽。原MaxInt/40容量边界和独立MaxParticles条数检查保留，只按新的真实分配槽数算extra/sums，不删/绕数量门，不添加重复校验。
- Cost.AllocatedParticles和完整Snapshot中的cap按实际新容量报告，完整逻辑摘要因此自然变化；render快照的实际粒子字段/字流及公共字段形状不变。原容量断言18/32改为18/18、230/256改为230/230等，只是本合同有意改变的布局/数量统计，不能连带调整粒子值、年龄、随机词、flags、len/free顺序或历史expected。
- A在现增长/失败父中补实际条数边界：230槽的成功/不足额度拒绝、旧池与sums不变，降低rate仍保高水位；所有预期由固定输入独立计算，不从got回填。单块helper补非2次幂capacity=18的完整容量分离用例，旧helper所有权与布局保持。冷实际池COW及退休仍沿原公开fixture。
- 定向六父一次并对mdx启用checkptr=2：TestR13PRE2PoolLIFOAliveSwapStrictStageAndTTL、TestR13PRE2PoolGrowthPreservesCapacity、TestR113PRE2WarmCloneFirstWriteIsolation、TestR113PRE2WarmCloneGrowthBudgetAndRetirement、TestPRE2SlotDirectoryLegacySequence、TestPRE2PoolSharedBacking。其余直接容量断言机械适配并注明本批来源；不跑整包/race或再跑普通同组。

复用A在tmp/wt/perf-pre2-exact-capacity实施，证据pool-capacity-cpu-r0.jsonl、pool-capacity-go-env-r0.json，继续tmp/perf-20261107/2GiB。根组合R13时钟/暂停与R16混合两父，再一次正常同图；容量优化的收益仍需实测，不把上一批回退归因强行闭合。

容量实施已源审并接纳：ae5d351→d21c075，六父checkptr=2首轮6主7子、0失败0跳过、0.217s。原预期仅直接容量及真实计数按新合同调整，230成功/229拒绝保池与统计、降rate保高水位及18槽单块边界已覆盖；未扩整包/普通同组/race。该WT/junction已清，累计35WT，分支保留；尚待组合与实图。

### 同批节点摘要按需计算

根沿node_pose.go:prepare/Info、classic_publication.go:publicationProof及model_sample_parallel.go核清：矩阵BodyKey在每次新矩阵生成后立即SHA，但真正渲染证明另读实际worlds，并不消费该BodyKey；普通网格声明盒剔除后才读pose.Info。app普通标量阶段只用Info.Time，却会迫使所有普通节点读完整摘要。事件只在事件资格槽调用Info、PREM只在真实PREM父调用Info，两者保现有完整发布检查，不另扩公共轻量getter。r13的NodePose.prepare累计7.30s、SHA Write3.41s是混合热点，按需计算的具体收益仍待正常实图。

- A将私有nodePoseBody.bodyKey改为atomic.Pointer[[32]byte]，nil表示尚未请求，公开Info与bodyKey()首次请求才按原World/stacks/worlds小端字流计算并CAS发布完整不可变数组；并发失败者读获胜数组。矩阵、World及输入摘要仍冻结，唯一允许的共享写是纯派生摘要的原子记忆，不持旧result/旧body回链、全局缓存或闭包。保原Info零值语义与所有字段值，不加防御门或改变来源/帧/代次校验。
- Prepare不再主动hash；动态输入复用仍新本次globals/body、共享矩阵，若旧body已有摘要则Load/Store其不可变指针，未算则保持nil；静态整body复用无额外写。ModelPublication.clone仍深复制原三列，并只分享已完成的不可变摘要值指针；inputKey/hasInputKey沿原零值语义。不得值复制已使用的atomic字段。
- Quote.ResultBytes纳入最多32字节摘要值；精确visitor只计已存在值、按值指针去重，Upper沿同一实际遍历不去重且不触发hash。单根身份槽从8增至9，身份类型第7位仍用uint8；共享矩阵/摘要不重记，返回首错与身份顺序保持（摘要身份追加到该body原列之后）。不恢复任何字节准入。测试若比较Quote与实际，区分未请求时的32字节预留和请求后的实际值，不能放宽为任意不等式。
- 直接私有测试以Info().BodyKey或缓存Load适配值比较；损坏World/独立body用新构造，不能复制atomic。既有独立逐word参照与冻结gold不变；元数据不入字流的夹具须新构造无缓存body以避免缓存掩盖断言。R115父补未请求无key、并发Info得到同值、静态/动态/clone共享已完成值及不同World不共享、visitor前后恰差32字节与多根去重。值流/随机/历史/错误expected不改。
- A八父一次race：R115NodePoseBodyKeyAndAllocationVisit、R86axStaticNodeBodyReuseAndConsumers、R86axStaticNodeBodyFallback、R46NodePoseCommonConsumersAndReframe、R46NodePoseBudgetAndAllocationOwnership、NodePoseSampleInputReuseTRSAndHistory、NodePoseSampleInputReuseGlobalsAndAllocations、R73DNCGame（均完整Test前缀）。因新增并发缓存直接用race，不再普通重复同组，不跑整包。其他私有字段与Quote精确断言只作机械适配。
- C只将本帧已准备节点Time从Info().Time改为既有ClassicInput(before.opacity).Time，不增加公共getter或缓存，不改变原节点/无节点/Ribbon分支、clock检查、求值和接纳顺序。三父一次：TestR36HostLocalScalarHistory、TestR86axStaticNodePublication、TestR16ControllerRibbonPostorderTickAndMixedPublication；沿已有时间/旧根断言，不为单行读面写镜像测试。

复用A/C在tmp/wt/perf-node-lazy-key及perf-scalar-node-input实施；证据node-lazy-key-race-r0.jsonl、scalar-node-input-cpu-r0.jsonl及各实际go-env-r0.json。根组合调整为R13时钟/暂停、R84事件与R79 PREM三父（R16由C覆盖），再单次正常combined-r15。继续原2GiB/工具与来源策略；无新的完整地图基线或独立子模块性能矩阵。

节点/读面实施与CPU：A源fafd240→944a3d7、C源d497df8→31b4484。根核全部产品diff、原字流gold、缓存CAS发布与clone/动态复用只借值、visitor精确32字节及旧根断言。A八父race首轮七父通过，R115新增Ribbon夹具漏真实PRE2消费者，被原输入门拒绝，尚未进入clone断言；补同源r13Construct/r16PRE2Candidate并把PublishPRE2Node接真实PublishModelNode后，仅R115父race复验通过（1.338s），未改产品或原gold，不称同一次八父全绿。原件node-lazy-key-race-r0/r1.jsonl；两次未报数据竞争。

C三个既有父一次通过（1.006s），只改一行读面、未加镜像测试。根944a3d7上`go test -json -count=1 ./internal/app -run '^(TestR13EffectsIntegerClockPauseWarmAndFrozenInput|TestR84EventCrossingSpawnSplatPauseSeekHideReframe|TestR79PREMEmitPauseHideReuseReframeAndRemove)$'`首过（包输出0.461s），原件combined16-r0.jsonl与同名source/status及实际Go环境。均Go1.26.0、遥测off及原项目目录。三个新WT/junction已清、累计37WT；主线只保两用户未跟踪文件，未扩大整包或重跑普通节点同组。

正常实图：e40c71b正式独立槽perf-capacity-lazy-key-r15，沿原xfsj-cost.py单次combined-r15。两个10秒窗合计323次成功Present，16.114 FPS、CPU93.85ms/帧、稳态Private1476.615MiB；冷开10.181s，小笔画/Undo/Redo中位0.381/0.297/0.296s，保存1.821s，编辑后累计PeakPrivate1683.28MiB。较上批FPS提高18.35%、冷开少1.744s、CPU少18.54ms/帧、稳态少15.335MiB、峰值少42.51MiB、保存少0.094s；小笔画多0.136s。较前最佳65e0192的15.726 FPS约高2.47%，不能借上批回退夸大长期进展。仍为同图/机位、新PID、10秒热身、两窗10秒，无并行编译/测试、未清OS缓存；单次观察不作统计显著或单模块因果结论。

HTTP小笔画、拖动、81×81矩形（9927点实际变化）、Undo/Redo、恢复、新帧、保存审计与新PID冷开通过；仅doo/w3e/wpm变化，3110成员无增删/内部变化、前缀与写集保全，冷开全点相同。计时后返回/冷开各128项Scalar查询通过，sample853/30、revision35/1。默认→广角→返回冻结发射器29→292→29，默认/返回19批、广角26批；稳态完整系统21349发射器、357868存活、429230实际分配槽。根查看三PNG未见明显新增缺失；不作全视角或原机像素等价判断，独立GPU时间仍未测。原件profile/xfsj-combined-r15/result.json、save-audit.json、build-r15/build-result.json、normal-summary.json。

后续候选的已读源码：effect_frame.go:519只为本次发布复制model.deltas并将全部Seconds写成同一delta；该私有列仅在shore_runtime.go:171构造源序号，产品无其他读取/写入，PRE2System.PublishParams只同步校验并消费。r13旧诊断publishEffectModel平铺分配39.50MiB/1290372对象，下游inclusive不能相加。可评估局部临时列或统一delta入口，但尚未授权具体API/产品修改。node_pose.go中stacks/worlds每次新矩阵分别make、始终同body构造/共享/释放，可评估单块两视图；仍需计真实占用及分配器取整，不能把上批粒子单块的回退解释为该方向必然无效或必然有效。本批不重复剖析，r13分项仅保其e5a484a原来源。

清理与边界：三个新WT及junction已清，累计37WT；正式EXE、PNG、SaveAs与全部原始证据保留。新正式构建与环境槽保留，没有重试前述被拒类型清理；原图/config、用户文件、提取锁和旧暂停WT保持。当前检查点闭合不表示综合优秀目标完成。

## 综合性能第十五批实施合同（2026-11-07）

根核PRE2Particle仅Position[3]float32、Stage uint32、Velocity[3]float32、Age float32，共32字节、4字节对齐且无Go指针。particles与slots只在ensurePool增长和detachPool首写时各make一次，并在同一状态头一起接纳/释放；公开快照只复制live粒子，不外借两列。旧完整摘要仍读取全部len(particles)、len/cap及free LIFO，不能只复制live。根还确认globalStep有0x40跳过规则、空池按原aux随机释放、退休尾逐实际引用回收。

本批采用每发射器一块uint32数组，前8×capacity个字为粒子列，后capacity个字为槽列；同模型成组分离暂缓，不把少量空池/退休尾变成跨发射器大块保活。该选择针对实际两次分配，不否定未来与其它优化组合。

- A新增最小私有分配helper，返回原类型[]PRE2Particle及[]uint32，长度均为请求length、容量严格为原capacity。底层make([]uint32, capacity×9)，以前段指针经unsafe.Slice建立粒子视图、后三索引切片建立slots视图；两列完整容量互不重叠，GC只持无指针数值块。禁止uintptr保存地址、跨调用原始指针缓存或复写旧块。中文注释说明经典32字节/无指针布局来源；不改变公开PRE2Particle字段。
- ensurePool与detachPool仅替换成该分配helper，完整copy/槽生成/顺序、live前缀、poolShared和stateShared、sums及原增长条数/容量策略保持。保持先detachEmitterState的候选独占边界、空闲非写路径不分离、旧根/兄弟/旧快照冻结；不合并多个发射器、不改实际释放时机、不加字节准入或额外运行时完整性门。
- 原ensurePool的capacity≤MaxInt/40门已经覆盖本次36×capacity字节，已有池来自该边界，detach沿受信容量使用；不另加重复溢出/格式校验。新helper也保零长/零容量切片可用语义，不用全池扫描或新目录。
- 精简CPU六父一次，目标包启用checkptr=2验证本次新增指针视图：TestR113PRE2WarmCloneFirstWriteIsolation、TestR113PRE2WarmCloneGrowthBudgetAndRetirement、TestR13PRE2PoolLIFOAliveSwapStrictStageAndTTL、TestPRE2SlotDirectoryLegacySequence、TestR86anPRE2WarmCloneImmutableDirectories、新TestPRE2PoolSharedBacking。新父覆盖固定布局/长度容量、两列不重叠、整capacity边界及实际一次分配；旧父保原随机/容量/摘要/失败/退休/兄弟root expected，不镜像helper回填数值。其他直接测试仅编译适配，无整包/race/产品。

复用A在tmp/wt/perf-pre2-pool-backing实施，证据pool-backing-cpu-r0.jsonl、pool-backing-go-env-r0.json；实际命令为`go test -json -count=1 -gcflags=terrainstudiokaijuv3/internal/war3/mdx=-d=checkptr=2 ./internal/war3/mdx -run '<上述六父锚定表达式>'`。继续tmp/perf-20261107/2GiB。根组合用app的R13整数时钟/暂停与R16混合发布两父，再一次正常同图；不重复旧基线或r12剖析。

实施与CPU：A源d438a1d→e101443，只改pre2_runtime.go两处分配及pre2_pool_backing.go/test.go。根核32字节/4对齐无指针布局、两段完整cap隔离和原两列等长等cap的构造/释放不变式；六父checkptr首轮通过，未再跑普通同组。根以`go test -json -count=1 ./internal/app -run '^(TestR13EffectsIntegerClockPauseWarmAndFrozenInput|TestR16ControllerRibbonPostorderTickAndMixedPublication)$'`在e101443组合通过，原件combined15-r0.jsonl及同名source/status。实际Go1.26.0、遥测off和既定项目目录记入各go-env-r0.json；主线产品干净，只保用户两个未跟踪文件。WT/junction已清、分支保留，累计34WT；尚待正式实图。

参考资料复核记录：本轮读取work68_render_resource_execution/docs/war3现代化优化.md中资源共享、屏外休眠/一次dt快进及预期性能条目。共享定义/实例状态与V3现行实现方向一致，已经按实测热点推进；其54.89MiB、200FPS预算和300+FPS推演不是本图V3实测，不用作本项目收益或完成证据。屏外暂停/大dt一次快进暂不采纳：当前stepEmitter将dt限制到0.5，globalStep与pose还由0x40协调，直接接线会丢时段或重复推进。后续若改更新频率，须先建立持续屏外更新与进入视口追赶合同，不重复验证同一资料口号，也不直接停止模拟。

正常实图：e5a484a正式独立槽perf-pool-backing-r14，原xfsj-cost.py运行combined-r14。实际Present13.615 FPS、冷开11.924s、CPU112.39ms/帧、稳态Private1491.95MiB；小笔画/Undo/Redo中位0.245/0.346/0.388s、保存1.915s、编辑后累计PeakPrivate1725.79MiB。较上批FPS低13.4%、冷开多1.785s、保存多0.195s、峰值多2.46MiB；小笔画少0.112s、稳态少14.315MiB。本轮整机性能没有改善证据，不凭单次差异归因或回退整项组合优化。无并行编译/测试，未清OS缓存，仍为同图/机位、新PID、10秒热身及两窗10秒。

功能实图三类HTTP编辑、历史、恢复、新帧、保存审计与新PID冷开通过；矩形9927点，仅doo/w3e/wpm变化，3110成员无增删、前缀和写集保全、冷开全点相同。性能窗口后返回/冷开Scalar各128项，sample705/22。默认→广角→返回冻结发射器29→292→29，默认/返回19批绘制，稳态完整系统21349发射器/354113存活粒子；三图未见明显缺失，仍非全视角或原机像素等价。原件tmp/perf-20261107/profile/xfsj-combined-r14/result.json、save-audit.json、build-r14/build-result.json及normal-summary.json。

回退诊断：因正常FPS/加载/保存同时回退，对新e5a484a仅追加一次profile-r13，沿既有overlay入口/工具，不重跑旧基线。20.006秒/295帧，含采样14.746 FPS、CPU103.34ms/帧，不能覆盖正常13.615。MemStats分配17719607904字节，即57.2838MiB/帧；21811264次即73936次/帧，32自然GC/0强制GC。两批前r12为58.9007MiB/79303次每帧；当前池约1620283次/6755.25MiB，旧池3401536次/6690.27MiB（窗口帧数不同），分配次数缩减可见，但字节并未同比降低。静态NodePose结果头约749.17MiB，对应第十四批头缩减；未把这种分项证据当作FPS收益。

新阶段inclusive均值：Tick63.951ms、prepareModel62.327ms、publishEffects48.289ms、普通节点10.428ms、scalar1.881ms、globalStep1.596ms、Renderer.Prepare14.012ms、Capture0.899ms；父子不相加。CPU样本29.60s：NodePose.prepare累计7.30s、PublishParams4.92s、renderer3.78s、SHA Write3.41s。detachPool累计1.33s/295帧，前r12为1.37s/307帧，接近；新分配helper累计0.61s、mallocgcLarge0.51s，尚不能解释正常帧率回退。Go在用采样570.94MiB也不等于进程Private/显存，未强制GC。原件profile/xfsj-profile-r13及profile-{cum,alloc,objects,inuse,pool-cpu}-r13.txt，已保留全部会话。

容量方向的新增源码证据：当前ensurePool一旦desired超len就重新分配，即使desired仍在旧cap内；spawnCount只以len(slots)为可出生边界，产品没有append或扩到旧cap尾段的路径。原2次幂cap因此只增加预留、COW分配及容量统计，未节约后续增长。r13按分配尺寸标签观察到4864/9472/40960等块，实际逻辑请求有额外取整，原件profile-pool-sizes-r13.json。已排除“新跨小/大对象界”猜测：本机Go1.26的MaxSmallSize32768减8为阈值，旧cap1024的32768字节已为large，不据此添加特判。下一批可保1.15倍实际槽数、长度/自由栈/粒子值与退休，单独改精确cap并保独立粒子条数限制；须先更新容量合同及对应expected，尚未实施。

清理：本批WT/junction已清，累计34WT。正式构建、诊断与环境槽保留，未再次尝试前述被拒类型的临时产物清理；用户文件、原图/config、旧暂停WT与所有提取锁保持。

## 综合性能第十四批实施合同（2026-11-07）

根核NodePoseResult：当前结果内联完整公开Info，DefinitionKey/SourceSHA/Format/Target均来自已持有的definition；InstanceWorld及BodyKey和矩阵正文同寿命。静态ReuseStatic经Reframe复制整个头，r12约1272.5MiB/320万次分配。可把重复数据归回既有只读所有者，不另建每次Prepare的共享metadata分配。

- A保持公开NodePoseResultInfo逐字段及Info/ClassicInput语义，私有结果头只保真正帧/实例字段。DefinitionKey/SourceSHA/Format/Target从既有definition只读组装；InstanceWorld和BodyKey移入已有nodePoseBody，和矩阵同寿命。Key/Ordinary/NodeDomain、当前及LastPose stamp、Time/Camera/PreF/Published仍逐结果独占；不把实例key移入可能跨结果共享的正文，不增加旧结果回链、新缓存或每Prepare额外metadata对象。
- 新建body时写本次World；实际矩阵未变的动态输入复用仍新建本次globals/body壳，并复制旧BodyKey；静态整body复用不得对旧body再写相同值。BodyKey仍原World加两矩阵列的小端SHA-256字流，算法/标签不变。Reframe只改本头stamp，ReuseStatic仍真实更新Time/Camera/PreF/LastPoseStamp，旧头与旧正文保持；既有reuse资格、T/S/R及错误顺序不另改。
- validateNodePose仍核完整定义key/source/format/target、域、真实Time/World/Camera和矩阵长度；现在从结果所持定义读取来源，并对无定义结果按原错误边界拒绝。公开零值/空结果Info维持原零值语义；直接受信消费者可只改必要字段位置，不层层加nil防御。attachment/events/PREM引用的World及ModelPublication写入的定义key字节保持。Ribbon CloneNative/重封保原语义，若无需适配不改其文件。
- 实施适配补充：三个自用pose消费者原来把自身Time/World/Camera传给validate，后半比较为自等。把现validate首段完整来源/domain/body/长度门提成同一私有helper，原validate仍先用它再核外部真实输入，三个消费者直接用该首段且保原外层错误包装；不各加body=nil门或提前解引用。ModelPublication.clone原来单独构造body，须显式复制移入的World/BodyKey，原inputKey/hasInputKey零值语义保持。
- Quote/两类allocation visitor继续按真实sizeof覆盖结果与body，移动字段后不漏账或重复计借定义；单根身份个数不变，不加字节准入。私有测试若要制造坏来源/World，复制实际定义头或body后再损坏，不修改共享原件；保原数值/摘要/错误expected。
- A七父一次：TestR86axStaticNodeBodyReuseAndConsumers、TestR86axStaticNodeBodyFallback、TestR46NodePoseCommonConsumersAndReframe、TestR46NodePoseBudgetAndAllocationOwnership、TestNodePoseSampleInputReuseTRSAndHistory、TestNodePoseSampleInputReuseGlobalsAndAllocations、TestR73DNCGame。只补公开Info完整性、静态/动态复用旧World与摘要、零值读面和真实归账的必要断言；其它直接测试仅机械编译适配。

根核普通帧入口：prepareOrdinaryNodes先建独占候选列，只对source.node非nil且非Ribbon对象验证完整clock来源并求Time；prepareOrdinaryScalars在同一FIFO闭包后再次查同一锚。中间没有clock.objects写入，publication只由Ribbon路径产生；节点与标量仍在原阶段求值，不移动标量/EVTS求值顺序。

- C对已有普通非Ribbon节点分支，在实际节点成功后把本次紧凑anchor/globalRevision接入同一候选槽；sameClock为旧anchor与global比较值，node preF仍按旧nodeF计算，sameClock=false才清plainF，未首帧的false不能被置true。节点失败不返回候选，标量后失败仍不接纳整列。
- 标量对该分支直接使用本槽新nodeResult.Info().Time，复用上述已核来源和锚变化结果，不再查clock.objects/冷asset或再求一次同锚时间；不增加每对象时间缓存、临时数组或新公共Time getter。scalar完整fullKey检查、publication分支、实际PrepareScalar/ReuseStaticScalar、poseSerial与最终接纳保持。普通无节点及全部Ribbon对象仍走原完整clock检查/求时/锚更新路径，保混合publication真实Time覆盖与原错误边界。
- 只复用同次私有候选已验证输入，不删外部Doc/Revision/代次/完整来源门；不让未来或旧结果充当本帧时间。已有nodeResult必为本阶段成功Prepare/ReuseStatic所得，不用nil回退掩盖错误。作者source更新、seek/global/hold、冷首帧、暖重送、零SEQS及纯node/纯scalar保持。
- C六父一次：TestR34HostScalarOwnershipAndRecovery、TestR36HostLocalScalarHistory、TestR86asFrameResultDirectoryAndRoots、TestR86asObservationAndMeasureAtomicity、TestR86axStaticNodePublication、TestR16ControllerRibbonPostorderTickAndMixedPublication。补动态/静态节点时间与scalar同源、seek/global/首帧F及失败旧根必要断言；原缺项/fullKey/数值/随机expected不放宽。

复用A/C实施tmp/wt/perf-node-result-head和perf-ordinary-clock-once，基于本批计划提交；证据node-result-head-cpu-r0.jsonl、ordinary-clock-cpu-r0.jsonl及各go-env-r0.json，继续tmp/perf-20261107/2GiB。根组合预算为R84事件、R79 PREM和R92e事件附件三个app父，再一次正常同图；不重复当前r12剖析或旧基线。

实施及CPU：A源82180c0→06c4869，C源17b28e9→5718324；根检查全部产品diff及关键断言，A按补充合同处理publication克隆和自用pose校验，产品没有测试失败重跑。A/C按上述七父/六父`go test -json -count=1`首轮通过；根5718324组合以`-run '^(TestR84EventCrossingSpawnSplatPauseSeekHideReframe|TestR79PREMEmitPauseHideReuseReframeAndRemove|TestR92eEventSpawnAttachments)$'`通过，原件combined14-r0.jsonl及同名source/status、实际环境记录。各实际Go1.26.0、遥测off及既定项目telemetry目录；主线产品干净，仅保两个用户未跟踪文件。两WT/junction已清，累计33WT，分支保留；这些CPU结果不代替正式实图。

正常实图：65e0192正式独立槽perf-node-head-r13，原xfsj-cost.py运行combined-r13；实际Present15.726 FPS、冷开10.139s、CPU102.35ms/帧、稳态Private1506.27MiB，小笔画/Undo/Redo中位0.357/0.311/0.311s，保存1.720s、编辑后累计PeakPrivate1723.33MiB。较上批FPS提高约4.9%、冷开少0.372s、保存少0.109s、峰值少15.08MiB；稳态多7.165MiB、小笔画多0.049s，不表述为全面改善。沿同图/机位、新PID、10秒热身与两窗10秒，无并行编译/测试、未清OS缓存，单次观察不作统计或单模块归因。

三类HTTP编辑、历史、恢复、新帧、保存审计及新PID冷开通过；矩形实改9927点，仅doo/w3e/wpm变化，3110成员无增删、前缀保全、写集匹配、冷开全点相同。返回/冷开各128项Scalar查询通过，sample837/26，均在性能窗口后。默认→广角→返回冻结发射器29→292→29，默认/返回19批绘制；稳态完整系统21349发射器/358289存活粒子。根检查三图未见明显地表、对象或粒子缺失，保有限视角及未测独立GPU边界。原件tmp/perf-20261107/profile/xfsj-combined-r13/result.json、save-audit.json、build-r13/build-result.json及normal-summary.json；本批不重复profile，r12仍按旧来源使用。

后续调查边界：r12未变的detachPool为6690.27MiB/340万次分配，当前仍每发射器各分配particles和slots。可评估在首次写时仅对同模型中实际有live的共享池及请求池分批分离、以三索引切片保原len/cap及不重叠写入；这只是候选，尚未授权产品。不能用全系统单块分配把少量空池/退休尾变成大块长期保活，不能改PoolSlot/free LIFO/随机/原容量策略或原地覆写旧根。若另考虑按视口分级更新频率，须先核globalStep/pose双阶段及进入视口追赶，不能直接停止屏外模拟或把不完整渲染当优化完成。

清理：本批两WT/junction成功清理，累计33WT；新正式构建工作槽与本批环境验证槽保留，没有再尝试前述被拒类型的临时产物清理。既有提取锁、保留占位、原图/config及用户文件保持，正式程序、截图、SaveAs和原始证据保留。

## 综合性能第十三批实施合同（2026-11-07）

根沿既有profile-pre2-warm-r11.txt核当前未变源码：WarmClone逐次重建model map并复制完整发射器头。pre2Emitter的id/definition/ordinal/model/prototype只有newEmitter构造写入，nodeDomain/visibilityDomain、flags、stateShared才是可变小头；模型只在CloneInstance插入及dropReleasedModels真实释放时删除。构造、发布、全局步与退休随机顺序由原emitters目录及held/active/retired控制，不依赖models map遍历顺序。

- A将五项固定发射器字段放入每发射器不可变身份头，newEmitter完整构造后只读共享；WarmClone仍独占复制可变小头，状态正文和粒子池保持既有首写分离。nodeDomain/visibilityDomain不可误移到固定头，不加热nil防御、旧根回链或对象池。原随机抽词、ID递增和加入目录时机保持。
- PRE2 models使用冻结完整PRE2ModelKey→槽索引及独立的模型指针列。每次WarmClone复制可写pre2Model头和指针列，共享索引；仅真实插入/删除才分离索引与反向key列。可复用现emitterIndex的局部共享位方式，必须覆盖BeginStep带budget的临时系统浅拷贝。查不到仍返回nil，完整Doc/实例/代次作为key，不压缩来源门。
- 插入追加新指针，删除可将最后一项指针换槽并同步两向索引、清尾；不得挪动仍被本次调用借用的pre2Model正文。dropReleasedModels按实际退休且零引用删除，换槽后继续处理该槽，不能漏模型或提前退休。模型目录物理顺序不进入Snapshot或随机流，完整/render摘要仍按原EmitterID顺序；原型、发射器身份目录、held/active/retired与粒子池均不另改布局。
- 只改私有表示和直接调用；SnapshotForRenderModels及完整Snapshot的来源、同代选择、旧快照冻结、发布F/域绑定/失败语义不变。引用model map的私有测试可机械改为getter，不削弱数值、错误、随机和旧根断言；引用新身份头须注明源码来源，不在测试中改写共享头。
- 定向CPU六父：TestR13PRE2ConstructorCloneHeldAndSharedCRT、TestR13PRE2PublicationPostorderAndNativeGlobalSkip、TestR113PRE2WarmCloneFirstWriteIsolation、TestR113PRE2WarmCloneGrowthBudgetAndRetirement、TestR86anPRE2WarmCloneImmutableDirectories，以及精简的新TestPRE2ModelIndexSharedMutation。新父覆盖共享索引、候选和源/兄弟首次插删各自分离、换槽与反向键一致、完整身份区分；旧父补固定身份共享但域/flags独立、旧冻结根不变。其它测试仅编译适配，不跑整包/race。

根进一步沿同一r11未变publishEffectsForScope前部核currentModels构造，map分配约221MiB且普通对象逐项插入约90.5MiB；该集合只用于保留binding。普通effectModel的实例key只由construct新建，热帧及属性更新不改；源替换/成员插删均使effectObjectIndex失效。故可以把普通实例成员集跟随已有冻结索引建立，逐帧currentModels只收派生实例。

- C给effectObjectIndex增加只含ModelInstanceID的冻结成员集，建立现身份索引时一并从真实values构造，clone/不变作者目录复用；零表仍返回空成员语义。不回指effectModel或PRE2状态，不另设generation/失效缓存。源替换与Undo/Redo的新实例必须随原索引重建，不能漏旧实例移除。
- publishEffectsForScope只移除把ordinary对象逐帧插入currentModels的循环；保留binding条件改为“普通冻结成员存在，或本帧派生成员存在，或PRE2模型真实引用仍在”。岸线、附件、PREM（含死槽）、事件绑定添加及退休尾判断保持，不根据draw/可见性删运行绑定，不改binding来源验证/实际接纳点或renderer接口。
- C定向四父：TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort、TestR16ControllerRibbonDOOLifecycleHistoryAndSaveBoundary、TestR79PREMEmitPauseHideReuseReframeAndRemove、TestR92eEventSpawnAttachments。在既有目录/作者断言补冻结实例集共享、源/成员变更换集、旧根和真实Undo新实例；保全部原数值/缺项/失败/退休expected，不新增基准框架。

独立tmp/wt/perf-pre2-model-heads由新A具体实施，证据pre2-heads-cpu-r0.jsonl及pre2-heads-go-env-r0.json；tmp/wt/perf-effect-instance-set复用C实施，证据effect-instance-cpu-r0.jsonl及effect-instance-go-env-r0.json，继续tmp/perf-20261107和2GiB范围。根串行合入后以R13 FIFO和R16混合发布两父作app消费组合，再一次正常同图；不为私有布局重跑原机调研或旧性能基线。另已确认r11的NodePoseResult.Reframe分配1271MiB全部来自ReuseStatic，不把它误当普通重送热点；本批不扩该结果头布局。

实施与CPU记录：A源399810ac→7e952c5，C源4d96cb1→89160b1；根检查所有产品diff及新增实质断言，无需打回修正。A/C按上述六父/四父以`go test -json -count=1`首轮通过；根在89160b1以`-run '^(TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort|TestR16ControllerRibbonPostorderTickAndMixedPublication)$'`组合，原件combined13-r0.jsonl及同名source/status记录，只有本计划清理补记未提交和用户两个未跟踪文件，产品源码干净。三份实际环境均Go1.26.0、遥测off及既有项目telemetry目录，各*-go-env-r0.json保原件。两WT/junction已清，累计31WT、分支保留。这里仅是源码CPU范围，尚不代替正式产品实图。

正常实图：正式13259f3／perf-pre2-heads-r12，运行原xfsj-cost.py的combined-r12。实际Present14.987 FPS、冷开10.511s、CPU106.78ms/帧、稳态Private1499.10MiB；小笔画/Undo/Redo中位0.308/0.296/0.283s、保存1.829s、编辑后PeakPrivate1738.41MiB。较上批FPS低0.76%、稳态少1.265MiB、小笔画少0.086s；冷开多0.296s、保存多0.026s、峰值多83.80MiB，不能表述为全面改善。新PID同图、热身10秒加两窗10秒，无并行编译/测试，未清OS缓存，单次结果不作统计或单模块归因。

三类HTTP编辑、历史、恢复与新帧通过；矩形9927点，仅doo/w3e/wpm变化，3110成员无增删、前缀和写集保全，新PID冷开全点相同。返回/冷开Scalar查询各128项，sample817/25。默认→广角→返回冻结发射器29→292→29、默认/返回19批绘制，稳态完整系统21349发射器/358798存活粒子；三图未见明显缺失，不冒原机逐像素或全视角结论。原件在tmp/perf-20261107/profile/xfsj-combined-r12/result.json、save-audit.json和build-r12/build-result.json，正常汇总已追加。

两批后仅追加一次新产品稳态profile-r12：同13259f3、原overlay生成器适配20入口/25替换，manifest在profile-overlay-r12；20.075秒/307帧、含采样15.293 FPS，不替代正常14.987。MemStats分配18960882856字节，即58.9007MiB/帧，malloc24346140次即79303/帧、34自然GC/0强制GC；两批前r11为66.6473MiB及113113次/帧。普通状态列采样分配1488.57→453.47MiB，WarmClone1477.46→739.85MiB，hint变化分离约94MiB，整体复制缩减已见证据，但不能据此宣称本批FPS收益。

新阶段inclusive均值：Tick61.748ms、prepareModel60.241ms、publishEffects46.711ms、普通节点10.098ms、scalar1.976ms、globalStep1.467ms、Renderer.Prepare13.435ms、Capture0.824ms；父子不相加，窗口边界使各count为306–308。CPU样本30.20s中普通节点worker累计8.23s、NodePose.prepare6.92s、PublishParams5.08s、renderer3.81s；bodyKey1.98s、sampleKey0.87s。mapaccess2_fast64共2.44s，其中普通节点0.70s、标量0.56s、getEmitter0.39s，不把整个map热点归给PRE2索引。主要分配仍是粒子池6690.27MiB、节点Prepare3551.38MiB、emitter状态1607.42MiB、静态Reframe1272.50MiB及effectObjectTable.clone793.48MiB。原件profile/xfsj-profile-r12/steady.profile.json及profile-{cum,alloc,objects,detail}-r12.txt；不重采冷加载或旧正常基线，不直接授权改摘要字流或原地复写旧池。

清理边界：本批两WT/junction清理成功。第十二批正式临时槽perf-hint-author-r11的删除被拒后，本批独立诊断槽perf-profile-r12的EXE/四DLL/许可副本与五个空环境槽清理也被自动审批审核以`blocked by policy`拒绝，没有进一步原因；两条命令均未执行。以上目录与新正式构建临时槽perf-pre2-heads-r12保留，不重试；所有提取锁、旧保留占位、正式产物及证据保持。这不影响已完成的产品验收。

## 综合性能第十二批实施合同（2026-11-07）

根核mdx所有type0/type3写入：只在NodePoseDefinition.sampleNode通过本节点三个left取样，NewState冷建、cloneNodeHintState显式深克隆，其余为hash/visitor只读；DNC的LIGHT bank由DNCState.clone(false)先独立复制，Ribbon CloneNative及DNC Clone另用显式深克隆。故可只在Prepare内部把两银行改为按真实变化分离，不改显式Clone合同。

- A在Prepare内使用局部候选，初始借before的不可变状态/两bank。每个type0/type3节点先取本槽nodeHint值到局部，仍按原T→S→R顺序执行全部取样并更新各left；三个left完全相同就不写。首次真实变化才复制状态小头，该bank首次变化才复制整bank，再写槽；另一bank不变则共享。未变可返回before；不持before回链、不池化旧bank、不用整bank逐帧比较。bank3 LIGHT保持原独立候选的写入方式。
- 静态正文复用且没有取样时可直接保原hint状态；真实TRS、GLBS、输入摘要、矩阵复用条件、rotationWrite、结果头/Time/stamp、错误顺序与失败原子性保持。cloneNodeHintState继续原深克隆供Ribbon CloneNative和DNC Clone；不能将其全局改成浅拷贝。不改NodeHintState公开布局或新增shared标记/代次。现Quote仍按完整上界，allocation visitor按真实共享身份扣重，不增字节准入。
- A定向六父：TestR46NodeHintSourceOrderTRSAndBanks、TestR46NodePoseHistoryCloneWarmAndFailure、TestR46NodePoseOutputCacheKeepsDistinctHistory、TestNodePoseSampleInputReuseTRSAndHistory、TestNodePoseSampleInputReuseGlobalsAndAllocations、TestR73DNCGame。补未变共享、单bank变化、失败后旧bank及显式Clone隔离必要断言。只改“任何Prepare必定新hint指针”的旧布局断言，保真实left/未来历史/旧根/数值expected，直接私有测试仅机械适配。

根核app普通状态：asset/fullKey、world、opacity与两静态资格只在scalarObjectFor冷建/作者入口写入；普通热帧只消费。当前Node/scalar每次先检查clock anchor完整asset/source，源变化由scalarObjectFor清空旧运行状态，因此在本状态内保存的anchor.asset是重复身份。

- C把上述固定字段放入每对象不可变作者数据头，热scalarObjectState只持其指针及真正运行字段。成功scalarObjectFor返回的在场状态必须有完整作者头；冷缺项仍从零状态进入此构造边界，不给每个热消费者追加nil防御。作者属性没有实际变化时复用头，world按Float32bits比较保正负零；变化只新建本对象头，不修改旧表/旧头。source/fullKey变化仍清空旧hint/result/F等全部运行历史，原静态资格及opacity/world变化清F规则保持。
- 状态中历史anchor只保存sequence/frame/timeline/hold；当前clock anchor仍按完整ObjectID和asset/source检查后使用。节点preF和标量plainF继续与这些实际锚字段及globalRevision比较；移除历史中重复的64字节asset，不删除当前来源门、不把尚未首帧的零锚误作F已成立。新头只属于运行表，不放进ordinaryResultIndex，renderer/query仍只持原结果列和来源布局，不能因此延长作者或hint根。
- C保作者事务索引复用/重建、纯节点缺标量、事件/灯的world/opacity、重送及失败接纳语义。仅私有数据表达变化，不改playbackAnchor本体（其它消费者仍需要完整源）、HTTP字段或真实时间采样；不新增缓存账本或整表逐帧比较。可保/调整私有字段访问以减少机械改动，但不能因共享头而在测试或产品直接写旧字段。
- C定向六父：TestR34HostScalarOwnershipAndRecovery、TestR36HostLocalScalarHistory、TestR86asFrameResultDirectoryAndRoots、TestR86asObservationAndMeasureAtomicity、TestR86axStaticNodePublication、TestR80LocalLightRuntimeSampling。补热候选共享作者头、真实作者变化只换自身头/旧根保留、紧凑锚的seek/global/首次F必要断言；其余直接私有测试机械适配，原数字/回执/失败expected保持。

根沿同一r11分配剖析确认AppendUint32的1671194次与AppendUint64的491528次分配均来自app.shoreIdentity，不是renderer摘要。该函数每模型重复把标量append到nil再Write；可用固定108字节局部数组一次编码24字节共同前缀与84字节实例尾部，分别写入原两个SHA流。

- 独立C岸线任务仅改shoreIdentity及R32直接测试。保orderedShoreChunks升序、块内原顺序、count/families、两个原域和所有字段位型/字宽/顺序；每模型同一局部数组写mask前24字节和instances完整108字节，不缓存旧摘要、不跳模型、不改shore运行或索引。结果Sum可写入既有32字节结果数组，消除零碎append与接口切片。
- 只跑TestR32ShoreSlotsRandomLifecycleAndRecovery一父，补空目录及三模型固定双摘要：chunk2两项在前，chunk9一项在后，含负序列、负零旋转、完整64位实例与代次。expected由根按既定小端流独立计算后冻结，不从产品got回填；不新增基准框架或整包验证。结果归tmp/perf-20261107/shore-hash-cpu-r0.jsonl。

WT为tmp/wt/perf-node-hint-cow、perf-ordinary-author-head和perf-shore-hash，A/C各自具体实施，不交叉写文件；根源审后串行合入清理，再以混合RIBB/事件消费组合及正常同图验收。仍用tmp/perf-20261107和2GiB证据范围，不重复r11剖析或旧正常基线。

实施及CPU记录：A源0da6e6f→f3f9ed0，普通作者头C源cea9386→178dd67，岸线C源db0f6d2→b9ce7be；均只提交白名单，主线保用户两个未跟踪文件。A/C各按上述六父集合执行`go test -json -count=1`，原件分别为node-hint-cpu-r0.jsonl和ordinary-author-cpu-r0.jsonl；岸线仅R32父，原件shore-hash-cpu-r0.jsonl，测试后仅修改注释标点。根在178dd67以`-run '^(TestR16ControllerRibbonPostorderTickAndMixedPublication|TestR84EventCrossingSpawnSplatPauseSeekHideReframe)$'`组合，原件combined12-r0.jsonl。岸线后入只改独立摘要函数及该父测试，复用未变混合消费证据，不无因重跑。实际Go1.26.0、遥测off，GOTELEMETRYDIR为tmp/r76-preplaced-dead-20261031/telemetry，各*-go-env-r0.json记录实际环境。三WT/junction已清、分支保留；所有结果只是对应源码CPU范围，不代替正式实图。

正常实图记录：f2404a2正式独立槽perf-hint-author-r11，沿原xfsj-cost.py运行combined-r11；实际Present15.102 FPS、冷开10.215s、CPU107.83ms/帧、稳态Private1500.37MiB，小笔画/Undo/Redo中位0.394/0.347/0.305s，保存1.803s，编辑后累计PeakPrivate1654.61MiB。较上一批FPS约+3.9%、稳态少12.645MiB、峰值少72.64MiB；冷开多0.158s、保存多0.035s、小笔画多0.082s，不能宣称全面改善。无并行编译/测试，未清OS缓存，仍是新PID同场景单次观察。

三类HTTP编辑、历史、恢复与新帧通过；矩形实改9927点，仅doo/w3e/wpm变化，3110成员无增删、前缀保全、写集一致，新PID冷开全点相同。两次Scalar查询各128项，返回/冷开sample801/25；默认→广角→返回冻结发射器29→292→29，默认/返回19批绘制，稳态完整系统21349发射器/358118存活粒子。三图已看，未见明显缺失，不冒原机逐像素/全视角验收。原件见tmp/perf-20261107/profile/xfsj-combined-r11/result.json、save-audit.json、build-r11/build-result.json及normal-summary.json；正式EXE/PNG/SaveAs保留。本批不再重采profile；既有r11的未变WarmClone行级分配为emitterHeads942.18MiB、model map222.62MiB、modelHeads208.21MiB，记录在profile-pre2-warm-r11.txt，仅作为下一步源审依据。

清理补记：第十二批六个空环境验证槽已清；随后删除bin/0.17.52/verification/perf-hint-author-r11临时构建槽的命令被自动审批审核以`blocked by policy`拒绝，没有更具体原因。整条命令未执行，临时主包、compiled.exe及go-work保留，不重试或换方式删除；正式产物与验收证据不受影响。

## 综合性能第十一批实施合同（2026-11-07）

根从既有r8的profile-result-objects-r8确认cloneEffectObjects约596.7MiB/124.6万次分配，当前源码未改。effectDocument.objects只存普通PRE2/RIBB/附件/PREM父；热发布与重送都只更新已有值，冷installEffects和作者applyEffects负责目录增删。按Slot/Generation的orderedEffectObjects被普通发布、附件、PREM、RIBB冻结和退休反复调用。冷构造仍按原p.Scene.Objects消费随机，作者仍按原事件顺序处理，只有已完成目录的热访问采用原排序。

- C把该私有map改为effectObjectTable：冻结ObjectID→槽及按Slot/Generation排序的身份列，另有候选独占的连续effectModel值列。热clone只分配并复制值列、共享索引，不重建map、不逐对象分配、不保活旧状态链。索引不持整ModelAsset／可写状态，值列不池化复写；旧table/结果/packet继续只读拥有原根。
- 普通发布与重送沿连续槽直接读改候选值，所有原排序消费者直接沿冻结槽序访问，不能“共享ids后仍逐个查map”冒作完成。真正按ID查找的scalar/reframe等消费者用窄的get/lookup，缺项沿原map零值/false语义，不增加每帧目录校验或代次。计数、诊断与工作量遍历机械适配，不能改随机、时间、pose、取样、退休或完整屏外运行。
- 冷构造可沿原临时map收集完成后封成表，保持构造/随机次序。作者低频可沿现事件map候选处理，完毕后封连续列；值更新复用冻结索引，真实插删/资格变化按实际事件重建，不能每帧比较全目录。不因中途失败改旧table；proposed供附件同步的目录与最后接纳目录一致。同Doc暖恢复保现表，跨Doc构造新表。此轮不同时改chunks、attachments、prem、bindings的容器。
- syncAttachments、prepareAttachments、preparePREM、ribbon snapshot/readout、effect资源退休、ordinary scalar/publication和node重封一并闭合到新表。保持普通→岸浪→附件→SPN/PREM各原顺序、作用域与老实例身份；frozenEffectBindings、PRE2ObjectInstances与RibbonObjectInstances继续原输出合同。bindings每帧有真实退休和新派生项，不直接与旧目录别名共享。
- 删除不再使用的普通大值map热克隆/排序入口；可以在专用effect_objects.go集中私有布局/构造/查询，不能建泛型容器、额外预算、复杂防御或另一路作者/保存模型。私有测试只机械适配类型访问，真实expected、RNG、顺序、错误、旧根和保存断言保持；修改私有布局观察时注明本批来源。

C一次定向六父：TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort、TestR13EffectsIntegerClockPauseWarmAndFrozenInput、TestR16ControllerRibbonDOOLifecycleHistoryAndSaveBoundary、TestR16ControllerRibbonPostorderTickAndMixedPublication、TestR79PREMEmitPauseHideReuseReframeAndRemove、TestR92eEventSpawnAttachments。在现R13/R16例补索引共享/候选值列隔离、作者增删/值更新和旧根不变的必要断言，不另建完整框架。其它直接私有测试仅机械适配以编译。根合并后R32岸浪生命周期与实际PRE2投影组合，再一次正常实图编辑/历史/恢复/保存冷开及镜头返回。

WT tmp/wt/perf-effect-object-columns、branch codex/perf-effect-object-columns；C实施，根负责调研、文档、复核、集中产品测试、串行集成与清理。证据沿tmp/perf-20261107及2GiB范围；不重跑旧基线或r8剖析，不做新原机取证。

同批A独立小段：既有load-ground-view-r8显示GroundView.Project累计约2.16CPU秒，其中Info整头取值处约0.26秒；ProjectAuthor到ProjectNativeAuthor还有按值传整个NativePointRecord的拷贝。water同包可直接读取NativePointView私有info中的宽/高/点数，保PointCount和Project原检查/错误顺序。ProjectAuthor仍必须经Record取得包含special coverage的真实值，随后以指向本次局部记录的私有只读helper完成投影；公开ProjectNativeAuthor保原按值接口并调用同一helper，nativeAuthor仅内部接指针以去掉又一次整记录参数拷贝。指针不逸出、不写入/借出页、不跳Record、不改变位映射、need/known检查或NativePointUnknownError全文，不新增缓存/完整性/额度。

A沿TestR14NativeLow18ORPackedAndKnownDomains、TestR14NativeCOWRecordCopyAndIdentity、TestR15NativeSpecialCoverageAndWorkRecordHistory三父一次，补合法全/局部mask与稀疏未知错误的公开两入口对照、旧记录不改；使用原作者字节/固定mask预期，不从新helper回填。WT tmp/wt/perf-ground-project-copy。同一r8的load-big-cpu-r8中math/big冷样本主要main/worker分支分别约0.27/0.24CPU秒，不列本批重点、不据此判长期替换无效。两路互不写同文件，合并后共用一次正常实图。

实施检查点：C 4df11e9→1171629，测试修正8a3bb70→e6d2eaa；A 8b06ffd→f8a3ea7。C六父首轮通过（effect-columns-cpu-r0.jsonl），复核发现Undo断言沿旧ID取零值仍可能过，已改按前后索引差取得唯一实际新增项并核非零实例，单独该R16父r1通过，产品未因此改动。A三父首轮通过（ground-project-cpu-r0.jsonl），Record的coverage与未知错误载荷保持。根完整产品diff/关键测试源审后，f8a3ea7的R32岸浪生命周期及两项PRE2投影组合通过（combined11-r0.jsonl）。均实际遥测off，未跑整包/race。正式a2d2b81实图通过，两WT/junction已清，分支保留。

combined-r10正常14.531 FPS、110.99CPU毫秒/呈现帧、冷开10.056s、保存1.768s。三类HTTP编辑/历史/恢复新帧、9927作者点、仅doo/w3e/wpm写集、3110成员及前缀、新PID冷开全点一致通过；返回/冷开各128项Scalar（sample775、16）。默认/广角/返回三图未见明显缺失，完整系统21349发射器仍运行。详细比较与有限视觉范围见成本报告顶部。

本批后只补当前稳态诊断：profile-overlay-r11沿原20个入口，仅适配当前8处签名，25个Go overlay替换，产品文件不写；source=a2d2b81。沿xfsj-steady-profile.py热身10秒后20秒采样，不跑编辑/冷开剖析，不与编译/正常验收并行。旧r8的map克隆/剔除/标量分配已改变，不再作为当前剩余总量。

诊断r11完成：20.141秒/288呈现帧、含采样14.299 FPS，分配20,126,813,432字节（66.647MiB/帧，r8为69.288），35自然GC/0强制GC。入口inclusive wall均值Tick66.30ms、publishEffects50.66、ordinaryNodes10.95、scalar2.08、attachments2.45、rendererPrepare13.30；父子不能相加，不冒独立GPU。alloc_space仍以粒子池6392.8MiB、NodePose.prepare3372.5MiB、发射器状态1518.7MiB、普通状态列1488.6MiB为前列；连续effect列749.4MiB仍有值复制，但原逐条map分配/排序已不在热点。

原件profile/xfsj-profile-r11、profile-cum/alloc/objects-r11.txt；profile-node-alloc-r11显示NodePose矩阵两列约2.34GiB，cloneNodeHintState约372.6MiB（普通路径约361.6MiB），profile-details-r11保具体行归因。可核NodeHintState两bank的实际left变化后才分离，但必须先查全部写入及RIBB/DNC/旧根所有权；当前仅线索，不把“常相同”当充分证明。未新增产品失败/重跑；诊断EXE、DLL和许可副本、已完成空验证槽已清，原提取锁与证据保留。

## 综合性能第十批实施合同（2026-11-07）

根复核doodad_visibility.go:91–109：声明盒只读Object的ShadowOnly／DoodadVisibility、World平移、EffectiveScale和已冻结源RootExtent；无动画、节点、FX或地形依赖。app/playback.go:396的提前PRE2投影与model_sample.go:184在同owner再次计算。普通对象实际变更只经sceneData.publishObjectEvents；renderer.go:763和terrain_schedule.go:551均在全部候选成功后调用。其它对象目录构造只在冷Open／恢复尚未发布scene期间，modelSources新增不改既有完整来源。SetView成功接纳新Revision且禁止同Revision不同正文，因此可以只复用真正相同输入，不需要逐帧遍历比对。

- B在sceneData保一份当前剔除结果，带计算时View.Revision。首次或相机revision变化时沿原算法构造新冻结集合；无被剔对象也记住已计算结果，不能每帧重扫空集。对象成功publishObjectEvents只在非空事件时清此引用；无对象变化的地形维护无需失效。失败Apply不改缓存，新Open／恢复scene从空开始；不增加独立代次、全场景签名或每帧完整性核验。
- 当前返回map为独立副本合同，改为renderer拥有的只读集合（例如DoodadCullSelection），只提供Contains(ObjectID)与Count()，零／nil为空，不导出可写map/切片。旧调用者持有旧集合后，View／对象变化只能发布新集合，旧集合不改，不反持scene／GPU根。renderer内部可读同一私有map，不接受app传回的剔除资格，算法、原场景序、digest字流、普通GEOS/PRE2/RIBB及派生/灯/事件边界保持。
- app只以窄的Contains/Count读接口消费，nil沿原无剔除语义；snapshotEffectsForRender在Count为0仍走完整快照，否则按原drawModels（可为空）显式投影。publishEffectsForScope与reframeEffects只机械适配类型和查询，不改运行态、时间、随机、失败重送或恢复。既有纯app测试可用本地map读适配器，不为夹具导出任意标记构造器。
- B沿TestR108RendererDoodadDeclaredVisibility父补同输入复用、空集复用、真实SetView及对象成功事件后新集合、失败保旧集合、旧集合和旧packet不变的必要断言；使用真实Apply/既有候选接口，不私下改对象字段后期待自动发现。app沿TestPRE2RenderScopeKeepsOffscreenRuntime及TestPRE2RenderScopeKeepsDerivedShore两父机械适配并保实际屏外运行、空投影、返回及旧冻结体断言。仅这三父首轮，不跑整包或GPU矩阵；根之后做正式实图镜头往返及现编辑保存流程。

WT tmp/wt/perf-doodad-cull-reuse、分支codex/perf-doodad-cull-reuse，由B一人拥有上述render实现及app最小接线，根负责文档／源审／合入／测试与清理。临时材料仍tmp/perf-20261107及2GiB范围，当前r8剖析仍可用于未变调用链，不重复选题测量。

同批C串行接续：prepareOrdinaryNodes与prepareOrdinaryScalars已经从clock.objects按完整ObjectID取得anchor并校验完整asset/source，之后ResolveClassicTime又查一次相同对象。两函数的times由同一个clock冻结产生，整个runtime候选内没有作者/时钟目录变更；这不是外部输入信任边界。将frozenModelTimes内“由已给anchor查询冷assets并resolveAnchor”的部分提为私有resolveAnchoredTime，原公开ResolveClassicTime仍保对象/generation/asset门并调用它；上述两个内部消费者沿现完整来源门后直接用已得anchor。保冷定义缺失错误、时间/global、cursor、F、publication及原检查顺序，不新增缓存/列/代次、不提前批算时间，也不删除跨队列身份检查。白名单仅上述三app文件；C从B合入后的主线建tmp/wt/perf-anchored-time。定向沿TestR34HostScalarOwnershipAndRecovery、TestR36HostLocalScalarHistory、TestR86axStaticNodePublication三父，不为纯内部消除重复查表新建测试框架。最后根在合并源补一次实际效果时钟组合和正常实图，旧分源结果保持各自来源。

实施检查点：B 63cdfc0→80f9f5b，C f5c89a2→5299529；各自三父首轮通过，原件doodad-cull-cpu-r0.jsonl、anchored-time-cpu-r0.jsonl。根在5299529补TestR13EffectsIntegerClockPauseWarmAndFrozenInput一父通过（combined10-r0.jsonl），未重复R108或整包。R108真实SetView、成功及资源失败Apply、无对象地形事件、旧集合和旧packet断言到达；纯app空集合/屏外/派生原断言保持。根源审无遗留问题，均实际遥测off、无产品/CPU失败；两WT及junction已清，分支保留。正式df82a5b实图通过，数字和局限见成本报告顶部。

combined-r9正常实图11.888 FPS，三类编辑、恢复新帧、9927点修改、仅doo/w3e/wpm写集、3110成员及前缀保全、新PID冷开全点一致均通过。返回与冷开各128项Scalar，sample分别629、18；默认/广角/返回三图未见明显缺失。新集合按实际相机与作者变化接续，完整系统仍21349发射器，不能把渲染投影29/292/29误作停模拟。

下一步线索：r8中cloneEffectObjects累计约596.7MiB/124.6万次分配，shore_runtime.go:761仍逐项复制大值map；orderedEffectObjects每次另排身份，相关函数第九/十批未改变。可研究冻结身份布局与连续候选值列，但必须覆盖真实增删/作者失败/暖恢复、普通与RIBB/附件/PREM消费者，尚未授予实现。effect_frame.go:355起bindings每帧还过滤实际退休并纳入新派生，不能直接将其与d.bindings别名共享。无需重新测同一调用链或先加通用缓存。

## 综合性能第九批实施合同（2026-11-07）

根的r8剖析产品仍c3c8d46：稳态20.165秒／225帧，含采样11.158 FPS；分配16,346,993,472字节（69.288MiB／呈现帧）、29自然GC／0强制GC。ordinary scalar阶段均值2.650ms、events1.033ms，旧r5分别8.027／2.954ms，证明热分配结构已改变，不能直接归因帧率。冷开12.111s、CPU样本21.05s、分配14,893,282,728字节／89自然GC。原件profile/xfsj-profile-r8、xfsj-load-r8及profile-cum/alloc/objects-r8、load-cum/alloc-r8；这些均不替代正常FPS。

- C：load-member-callers-r8与load-special-r8定位specialReadUsing→cliffBuilder.texture约8365MiB分配。真实Client＋prewarmBase＋fixedInputs＋非ground分支只传客户端scratch读取器，地图仍走ReadOriginalMember复制，绕过已有cliffTextureRead的具体Doc只读通道。补该分支对具体`*editdoc.Document`使用`ReadOriginalTextureView`；泛接口／fake／嵌入wrapper仍独立读取。保Presence／Size／选源／错误、SHA记录、缓存命中与TGA/BLP/sidecar顺序；地图正文绝不写入或充当客户端scratch，不扩Doc公开接口、缓存额度或跳源检查。可最小调整已有私有读helper，不能新建通用缓存。
- C最小CPU沿TestMemOwnerCliffTextureReadSharesDocumentBody、TestR15SceneImportSpecialClassifiedUniverseAndSources、TestSpecialReadyFailuresPreserveResources三父；在既有真实Doc／Client用例补固定池非ground命中、两次读共享Doc正文、后续Client写scratch不改地图正文／已发布像素的必要断言。原缺席／坏读／源漂移与wrapper边界保留。
- A1：profile-sha-r8中NodePoseResult.bodyKey的SHA Write累计1.14CPU秒，nodePoseSampleKey0.70秒。两函数只改为局部固定缓冲批量送SHA-256，建议512字节；矩阵仍每元素f32位型／小端，正文顺序为InstanceWorld→stacks→worlds，采样仍T→S→Q→rotationWrite的44字节记录。不改变摘要字流、算法、来源门、时间／hint推进和已存在相同输入复用；不使用unsafe直接读内存或跨帧缓存。保Sum写入已有32字节结果，空输入和尾块正确。
- A1最小CPU沿TestR115NodePoseBodyKeyAndAllocationVisit与四个TestNodePoseSampleInputReuse父；在现摘要测试补跨缓冲边界及空／尾块对原小端字流的对照，expected由事前旧编码独立生成，不从新函数回填。不扩节点求值／矩阵布局。
- A2：profile-result-objects-r8显示PrepareScalar约733万次自身分配，其中状态及两列约558万次；静态资格目前含全部模型轨道，动态节点即使标量未变也走该路径。本批保全部实际标量采样和错误顺序，逐槽在局部值更新raw／packed／left后比较原状态；raw按Float32bits比较，保正负零和hint。没有实际差异复用原不可变状态；第一次真正状态变化才复制小头，geos／layers各自首次变更才分离对应整列，不原地写旧列、不池化旧正文。
- A2在冻结状态内保存现输出BodyKey，NewScalarState完整填值后生成；仅raw位型或packed变化才重算，只有opacity／left历史变化可沿用摘要（原摘要本来不含二者）。每次Prepare仍生成本次Time／PreF／Publication等结果头；不缓存调用错误，不跨定义共享，不持before／旧结果链。Quote／allocation visitor按实际头与共享列更新，不加额度。可同步把本文件两个Sum(nil)改写现有32字节输出，摘要内容不变。
- A2最小CPU沿TestR34ClassicGameScalarExecution、TestR36ClassicGameLocalScalarCursor两父，补未变共享、仅hint变化、单列变化、opacity、旧根与失败隔离；固定私有sizeof／去重账断言按新布局更新并注明来源，原数值／cursor／publication断言不放宽。根组合时再跑app标量所有权与render直接消费者。

三WT为tmp/wt/perf-cold-texture-view、perf-node-hash-buffer、perf-scalar-state-share，证据仍tmp/perf-20261107及2GiB范围；代理只具体实施和上述最小CPU，不做调研／归档／实图。根源审、串行合入及时清WT，随后一次正常同图流程；不重复整仓或旧基线。首次复用现测试必须确认新增分支真实到达。

实施检查点：C 3190907→8829e67（3父14子）、A1 6927ef0→daac25e（5父44子）、A2 5912e5b→2ed008a（2父22子），均首轮通过、实际遥测off。根复核产品diff、具体Doc/wrapper边界、只读scratch隔离、摘要字流及标量首写所有权；2ed008a执行app的R34/R36与render的R34/R36/R46五父组合通过（combined9-r0.jsonl）。对应原件cold-texture-cpu-r0、node-hash-cpu-r0、scalar-state-cpu-r0.jsonl；没有产品或CPU失败。三WT/junction已清，分支保留；r8诊断EXE/DLL/许可副本与第八批空验证槽已清，提取锁照既有约束保留。

后续线索只复用现有r8原件：profile-map-r8显示普通node/scalar的clock对象查询与renderer可见性查询仍有成本；load-ground-view-r8显示GroundView.Project约2.16CPU秒（包含ProjectAuthor约1.59秒），load-topology-r8中的准备约3.32CPU秒。它们尚无新实施合同，不据源码局部慢点直接删来源/未知字段语义；无需再跑同一剖析来重新定位。

正式6046425／perf-state-share-r8的combined-r8实图通过：冷开10.879s、11.309 FPS、132.61CPU毫秒／帧、稳态1497.30MiB、编辑后峰值1644.61MiB。只改doo/w3e/wpm、3110成员与前缀保全，9927作者点的新PID冷开全等；返回及冷开首128项Scalar身份通过（sample615、16）。默认／广角／返回三图已看，整体视觉未见明显缺失，数字和局限见成本报告顶部。不需要重跑旧基线或以额外采样证明本次FPS。

## 综合性能第八批实施合同（2026-11-07）

根已核当前消费者：scalarPublished只由ReadPlayback／SelectedPlayback读取，重送只改Frame；ordinary prepare的完整来源和不透明Prepare结果门先于观测构造。eventFrame.visit对复制出的Events仅取GlobalSequence、对GlobalSequences仅取对应周期，Frames实际由Definition.Crossed内部读。因此不新增整表BorrowEvents／全局数组借用接口，改用窄的按值读取，避免扩大可写别名面。

- C的scalarObservations只持已冻结的scalar结果视图（共享同一结果指针列和身份布局）、本次公共Frame及逻辑PosePublishSerial。prepareOrdinaryScalars仍完整求值并保clock／fullKey／publication错误门，但不逐对象创建ScalarObservation或重复查询首geoset／layer。成功完整帧冻结结果后才同时接纳查询头和renderer输入；旧表／结果／hint不改。
- lookup在请求的ObjectID槽上调用既有scalarObservation，按原字段返回值副本；纯节点／不存在／未发布仍缺项，真实构造错误向ReadPlayback／SelectedPlayback传播，不吞成缺项。原helper的定义匹配与geoset／layer错误语义保留。重送只复制小头并改Frame，逻辑pose、旧结果和旧查询头不变，不再复制全列；frozenClock清空scalarPublished的入口保留，防止Times回指旧帧结果链。
- 查询只共享scalar结果列，不持普通状态、node结果或hint根；同通道共享不改变两类renderer结果视图的隔离。可删除不再使用的scalarCount／observation槽编号，纯节点资格沿冻结源定义或实际已发布结果判断；不新建缓存、代次或逐帧完整性检查，不改JSON字段／序列控制／作者保存。
- A新增`EventDefinition.EventGlobalClock(ordinal uint32) (globalSequence int32, duration uint32)`，供现已冷验证EventResourceBinding.SourceOrdinal读取。只取冻结events[ordinal].GlobalSequence及其globals周期，非全局返回原负编号和0；不重验已校验绑定，不增加帧数组或全局数组可写别名。原Events／GlobalSequences复制getter、定义key和编译ABI保持。
- eventFrame.visit逐binding调用该接口，保原窗口、source ordinal、global游标COW、Crossed／emit／随机及访问顺序；只删除两份未被热链实际需要的整表复制，不扩事件／脚本能力。接口和唯一app调用点由A同WT实施，C不得改event_runtime.go。

C定向CPU沿TestR34HostScalarOwnershipAndRecovery、TestR86asFrameResultDirectoryAndRoots、TestR86asObservationAndMeasureAtomicity、TestStaticOrdinaryFrameReuse、TestR86axStaticNodePublication五父，补同列共享、旧查询头/重送、缺项及错误传播必要断言，机械适配直接私有测试。A沿mdx TestR84EventDefinitionCompilePositionAndRoots与app TestR84EventCrossingSpawnSplatPauseSeekHideReframe两父，前者补固定已知编号/周期并保复制getter隔离，后者保实际全局/普通越键。根合并后最小生命周期组合及同地图正常实图，不跑整包或重复原基线。WT为tmp/wt/perf-scalar-observe／perf-event-clock，证据仍tmp/perf-20261107、2GiB范围。

同批A2追加PRE2节点视图：r5 alloc_space中PRE2Definition.sampleNodes约0.26GiB、alloc_objects约110万次。根核pre2_sample.go:104–178，已给NodePose时仍先根分解／相机上下文，再复制一份plan顺序矩阵；实际PublishParams每个发射器只读其group首节点。

- 私有sampleNodes可返回只读视图：已有合法NodePose时借其冻结stacks，沿既有plan.nodes[planIndex].index映射；无NodePose时仍建立原plan顺序局部矩阵，getter直取局部槽。只改私有数据表达，不增公开接口，不拷贝目录后再借用，也不把逻辑plan下标误当visual节点下标。
- 保PRE2现有WORLD有限/仿射、序列／帧、相机与validateNodePose完整定义／域／真实Time／World／Camera绑定门。合法NodePose已来自成功根计算且World逐位匹配，因此该分支不再重新分解同一个根或建立无用相机上下文；无NodePose分支按原步骤计算。坏NodePose仍拒绝，不自动回退重采样；不新增验证层或缓存。
- PublishParams的publicationOrder、参数写、绑定时机、固定轴修正、sort center、delta与随机／出生顺序保持；借用矩阵只读且不写入系统或返回可写旧根。旧private测试改按视图取矩阵，数值expected不变。
- A2用新WT perf-pre2-node-view，沿用PRE2代理。最小CPU为TestR13PRE2TracksTRSPivotAndCurrentDrawWorld、TestR46NodePoseCommonConsumersAndReframe、TestR49GameNodeLockZAndConsumers、TestR113PRE2WarmCloneFirstWriteIsolation四父；其余直接私有调用仅机械适配以编译。可在R46现公共消费者用例补借用身份及旧矩阵不变断言，不扩大测试矩阵。

三路实现检查点：A1 9db34b4→4980e2f，C bac5a63→98d3d6d，A2 6e183d0→b15275f；分别两父、五父、四父／七子首轮通过，原件event-clock-cpu-r0.jsonl、scalar-observe-cpu-r0.jsonl、pre2-node-view-cpu-r0.jsonl。根源审后在b15275f组合app四父／render一父通过（combined8-r0.jsonl）。三WT及junction已清、分支保留，均实际遥测off，未跑整包／race。正式c3c8d46实图通过；本批没有产品或验收工具失败，具体数字与有限视觉范围见[XFSJ成本报告](XFSJ-RENDER-EDIT-COST.md)顶部。

验收工具只在原全部性能窗口、编辑／保存／峰值采样及返回截图之后增加GET /v1/playback首128项查询，冷开后再查一次；固定核Doc／作者／运行态身份、实际非空标量、Frame与逻辑pose字段，保留原页。原FPS、编辑与SaveAs计时区间不动，不回填旧结果；首次运行须确认进入非空标量断言。

首次执行combined-r7已进入两处非空断言：返回与新PID冷开各128/128项Scalar，公共sample分别619、21，身份与逻辑pose检查通过。三种HTTP编辑及恢复新帧、9927点作者变化、三成员写集／3110成员／前缀保全和冷开全点一致通过。正常FPS11.227，比上批11.383接近；稳态Private少32.84MiB，CPU每帧少4.29ms，但保存多0.074s、编辑后峰值多88.75MiB，不声明各项同向改善。

后续诊断复用既有overlay生成器，仅将五个已变函数签名适配到当前源；20个粗阶段、25个替换，不逐对象打点。沿xfsj-steady-profile.py与xfsj-load-profile.py各一次，正常窗口不与诊断／编译并行，含采样FPS单列。原r5仍作历史定位证据，不作第八批剩余开销。

## 综合性能第七批实施合同（2026-11-07）

根从未改变的r5 profile定位math/big.nat.make约451万次分配，其中约448万来自ScheduleIdle每块调用的scheduleFrustum；源码六个big.Float只为六平面逐项点积。旧原生64位有效尾数不再是性能阶段要求，不新增缓存或额外正确性框架。

- 只把`((p0*x+p1*y)+p2*z)+p3`改为Go float64逐项乘加中间值，明确分组／转换，不融合FMA；最终仍在同一位置转float32。
- CornerSelection选点、平面顺序、finite门和最终符号位判定保持：+0仍拒绝、-0仍接纳。允许近边界末位舍入差异，不扩epsilon、不统一翻号、不改变scope/key、调度动作、驻留／销毁／dirty／200帧淘汰和作者／保存语义。
- 删除该文件已无用途的math/big导入，不顺带替换其它几何／网格／寻路算术。旧帧、State/Plan COW、旧资源退休和错误传播不改。
- 沿现TestR11RampPaletteEpochAndDeferredFallbackReference（含r11ScheduleEdges的负面／正零／负零）与TestR87ScheduleIdleMatchesMaintenance两完整父定向一次；不造新矩阵，不改expected以求通过。根随后沿实际地图开图、编辑／历史、保存冷开、广角／返回视觉及正常FPS检查，不进行原机取证或逐位比较。

独立WT tmp/wt/perf-schedule-float、branch codex/perf-schedule-float，临时证据仍沿tmp/perf-20261107；同一实际地图流程和2GiB临时证据范围不变。

检查点：aa1c391→418b2b0，只改schedule.go一个函数及无用导入。约定两个完整父首轮通过，原件schedule-float-cpu-r0.jsonl及schedule-float-go-env-r0.json；正负零、驻留变化、dirty和200/201淘汰断言保持，实际遥测off。根源审后合入并清WT，不重复第六批无关CPU；正式f387e25实图已通过，完整数字和有限视觉范围见[XFSJ成本报告](XFSJ-RENDER-EDIT-COST.md)顶部。本批没有新的产品或工具失败。

该批后定位的标量主动观测构造与EventDefinition.Events深复制，已由第八批实施合同接续并完成实图；不再列为未实施选题。

## 综合性能第六批实施合同（2026-11-07）

依据上批r5剖析及当前源码：prepareOrdinaryNodes返回map每次分配约300万个大值，prepareOrdinaryScalars查询map约325万个；同一稳定对象索引已存在，当前仍先写临时数组再逐个写入map。根已核作者入口、查询、重送以及灯／事件消费者，按下列闭合范围实施，不重测该选题。沿用tmp/perf-20261107证据根及2GiB范围，正式性能由根串行运行。

- C将普通运行状态改为冻结身份布局＋独立连续scalarObjectState值列，布局复用现ordinaryResultIndex的ObjectID→槽、源目录，槽按Slot／Generation排序。每帧节点准备直接新建候选值列，标量准备在本帧候选列内续写；成功帧接纳时才替换活状态。失败不得改旧列／hint／结果，不把仍由旧帧使用的值列池化复写。两种只读renderer结果视图仍各自只持结果指针列和身份布局，不能持整个运行状态列。
- 冷构造与成功作者事务形成对应布局；纯世界矩阵／透明度等值更新可复用布局，真实增删、资格或完整来源变化才重建。作者候选内可以借既有map流程构造新目录，但热帧不能通过转map继续分配。现d.ordinaryIndex的延迟缓存可并入状态表，替代第四批首帧才建目录的私有策略；失败保留原活状态／布局，旧冻结视图继续保旧来源。clock来源和scalar fullKey门保留。
- scalarPublished改为独立只读观测列，ObjectID经布局解析。布局可预排仅scalar定义存在者的观测槽，避免对纯节点对象持大段零值；一帧成功才发布完整列，不另建逐帧可用性map。原查询缺项／已发布值语义和JSON字段保持。重送只复制并更新观测Frame，不推进LogicalPoseSerial、hint或模拟；旧查询列不变。
- 灯与事件保原普通Slot／Generation顺序和原派生顺序，可直接沿排序后的冻结槽迭代，省每帧名单排序。源目录可冻结现Lights指针及Events/EventResources非空资格，避免全量筛选时重复复制ModelAsset；实际事件visit、越键、随机、局部灯采样和派生逻辑不改，不把整个资源或可写状态根塞进目录。
- 删除上述热路径已不需要的frameScratch中间状态／观测槽，不删其它消费者仍用的reuseSlot或并行执行器。只做实际布局迁移，不建通用容器、额外代次／预算／完整性检查。直接私有测试按新布局机械适配并注明来源，保持真实输出、错误、未来hint、作者提交／回滚与冻结视图所有权断言。
- B只消除modelFrameDigest.doodadVisibility的固定域字符串→[]byte分配：先沿原u64写域长度，copy固定字符串到writer自有word并写真实长度，再写原Slot、Generation、visible。word仍48字节，域29字节可容纳；不改其它摘要域、字段、长度、次序或hash类型，不加全局可写缓存。沿现TestR108RendererDoodadDeclaredVisibility父验证，不为该局部同字流改动另造框架或测试矩阵。

C最小直接CPU：TestStaticOrdinaryFrameReuse、TestR86asFrameResultDirectoryAndRoots、TestR86asObservationAndMeasureAtomicity、TestR86axStaticNodePublication、TestR80LocalLightRuntimeSampling、TestR84EventCrossingSpawnSplatPauseSeekHideReframe六父；沿原测试补新列独立、纯节点缺观测、作者增删／来源换与重送只改Frame的必要断言，避免逐布局细节堆测试。根合并后集中最小生命周期消费者与正式实图（编辑／历史／保存审计／冷开／镜头返回），不重跑前五批无关集合。

第六批检查点：B 821a604→8c4a367，C dbec365→be03aab；两WT已清、分支保留，本批未遇清理拒绝。B原TestR108父及十一子、C约定六父分别一次通过，原件visible-domain-cpu-r0.jsonl、ordinary-columns-cpu-r0.jsonl。根源审连续列所有权、作者布局重建与同Doc恢复冷目录合同，随后在be03aab运行app三父／render一父生命周期组合通过（combined6-r0.jsonl）。正式0ccb2a1正常实图通过，具体数值与有限视觉范围见[XFSJ成本报告](XFSJ-RENDER-EDIT-COST.md)顶部。均实际遥测off；未跑整包／race，不冒综合目标完成。

追加选题证据：同一r5旧剖析按alloc_objects聚焦math/big.nat.make，共约451万次，其中约448万次来自cliff.scheduleFrustum→State.ScheduleIdle→app.scheduleIdle（profile-bigmath-r5.txt），不是此前已替换的PRE2／node曲线。源审schedule.go:516确认仍用六个big.Float做平面点积，ScheduleIdle即使ScopeKey相同也逐块调用。该函数第六批未改，根仅重解读现有profile，没有再跑产品剖析。后续只改中间算术，不增缓存框架或复验已知相同输入完整性。

## 综合性能第五批实施合同（2026-11-07）

依据第四批前的分配剖析和两个节点观察，先削减普通动态模型的重复矩阵构造。只复用真实相同的求值输入，不使用按帧跳采样、量化时间或屏外停钟；不以严格零／单键资格局限覆盖范围。工作树tmp/wt/perf-node-input-reuse，分支codex/perf-node-input-reuse，临时证据仍沿tmp/perf-20261107、2GiB范围。

- 保留现有无轨静态快路。对Ordinary且非现静态快路，照原节点源序和hint银行完成全部TRS采样，rotationWrite也作为真实输入；hint仍独立候选，不因矩阵复用而冻结或替换另一段历史。GlobalFrames／GLBS仍逐帧按既有规则更新。
- 采样TRS只放本次借用的强类型临时切片，返回即归还，可用sync.Pool；结果不得持有此临时切片。按原f32位型序写三T、三S、四Q及rotationWrite的私有SHA-256输入摘要，固定定义内顺序已确定，不增公共字段或协议摘要域。
- 上次结果属于同一NodePoseDefinition，实际采样输入摘要、InstanceWorld位型以及Camera全部实际字段相同，才能共享上次stacks/worlds并沿用原输出BodyKey。相机存在性、Eye／Target／Direction均纳入条件；正负零不得合并。当前GLBS目录和新发布头必须更新，不能直接复用整份旧时间信息。首帧／输入变化沿原根分解、节点变换和矩阵BodyKey逻辑，动态失败与原错误保持。
- 非Ordinary、RIBB和DNC保持原路径；不增加跨实例缓存、来源重验、generation或内存额度。现Quote／allocation visitor按真实新增私有字段与临时槽记账，不重新建立字节准入。旧冻结正文永不原地改写。
- 最小CPU覆盖：新采样复用对照同输入Previous=nil的完整求值结果及hint、全局推进、相机／世界变化、rotationWrite、旧根隔离；沿用直接R46历史／不同hint同输出、R86ax静态、R49相机、R115矩阵摘要／访问测试，不跑整包。旧测试的“不满足旧静态资格必然分配新矩阵”断言按本合同收窄，不能放宽实际输出／历史／失败断言。根随后集中实图，收益按整体记录。

同批PRE2目录实施：第四批已缩小头与延迟状态正文复制，但WarmClone仍每次遍历并重建全部EmitterID→头指针map；r3剖析该map累计约201MiB分配，第四批未改变该语句。沿用PRE2代理，新WT perf-pre2-index：

- system的可写发射器头放紧凑指针列，每候选仍连续分配独立小头；EmitterID→列槽的只读索引独立共享。WarmClone只复制头和指针列，复用索引，不逐ID重新插入map；models/prototypes目录本批不扩。
- 索引共享标记放共享私有目录头，保证BeginStep系统临时浅拷贝也约束真实源根。只有新发射器插入或真实删除时才COW索引；头和指针列始终候选独占。删除可用末项补槽并更新被移动ID索引，清尾指针；不留随累计EmitterID增长的洞，也不另建free池。
- 紧凑列的物理顺序不进入逻辑协议：held／active／retired、模型的EmitterID目录及出生随机顺序保持；完整和render快照照真实EmitterID排序，不误用列下标作ID。原始ID查询不存在仍为nil，各现有调用者错误语义保持。状态正文与粒子/槽两层COW沿第四批，不原地覆盖旧根或冻结视图。
- 直接私有布局测试机械适配，但粒子、顺序、随机和摘要expected不改。新增目录共享／插入／中间删除换槽、兄弟/重克隆/源根分支测试；复用最小COW、退休、full/render选择和混合publication父集。索引只作现有查询的数据布局，不新增通用缓存框架或预算。

第五批检查点：节点c66e72d→fed4988，PRE2目录3537740→fbc9895。节点单次12父（含子78项）通过，pre2单次14父／11子通过，日志node-input-direct-r0.jsonl、pre2-index-direct-r0.jsonl；额外7个非pre2私有测试只机械替换ID查询，expected保持。根在fbc9895运行app三父、render一父、mdx两项R49相机／消费者父通过，记录combined5-r0.jsonl；均实际遥测off，未跑race或全包。正式c7b51e4正常实图通过，数值与局限见[XFSJ成本报告](XFSJ-RENDER-EDIT-COST.md)顶部。两WT及第三方junction已清，分支保留。PRE2新WT空子模块占位删除被自动审批拒绝（仅返回blocked by policy），占位完整保留在tmp/perf-20261107/preserved-pre2-index-placeholder，不随WT删除；主仓第三方未改。

第五批后剖析`tmp/perf-20261107/profile/xfsj-profile-r5`：正常流程之后单独运行20.13秒／187呈现帧，含采样FPS9.290不替代正常9.596；CPU采样29.87秒，跨线程包含关系不相加。MemStats累计分配15252932624字节、26自然GC／0强制GC，约77.8MiB／帧，前r3约90.7MiB。alloc_space采样：detachPool4.08GiB、NodePose.prepare2.08GiB（矩阵1.45）、普通节点候选map0.99GiB、参数头分离0.94GiB、WarmClone0.92GiB、node Reframe0.74GiB、普通scalar readout map0.74GiB。alloc_objects中普通节点候选约300万、标量查询约325万、doodadVisibility约324万；源码分别仍每实例向大值map写入，以及`[]byte("doodad-declared-visibility/1\x00")`重复转换。现稳定身份索引与独立结果列已具备下一步连续state/readout的基础；须闭合cold／作者变更／恢复／查询，而非仅改热循环。根已读当前scalarChanges、playback.scalarPublished与modelFrameDigest调用链，尚未审定下一批代码范围。原件profile-{cum,alloc,objects,map,node-alloc,details}-r5.txt保留，不重测相同选题。

## 综合性能第四批实施合同（2026-11-07）

新剖析：`tmp/perf-20261107/profile/xfsj-profile-r3`，源f505504。自然GC29次、强制0次，MemStats累计分配约14.98GiB／90.74MiB每呈现帧。alloc_space采样：detachPool4.20GiB（粒子3.36、live/free各约0.42），WarmClone2.70GiB（emitter头2.23），NodePose.prepare2.60GiB（矩阵正文2.15）。普通节点worker6.66 CPU秒、PRE2参数发布3.79、候选入口2.22；父子包含不相加。详见profile-cum-r3、profile-alloc-r3、profile-clone-alloc-r3，已定位快照不是下一处主攻点。

A实施：

- WarmClone给模型头、发射器头分别一次连续分配，map仍指向各独立头；原型／资源引用、三个membership目录顺序、poolShared双方标记和独立写分支保持。
- 每emitter用一个uint32槽目录代替live与free两份容量：前缀为原live顺序，后缀从原free栈顶到栈底。可保live为该前缀视图，另有slots完整目录；两者只能共享同一已冻结／独占正文，不建立第二份free容量。
- 出生从后缀首槽取值并扩大live前缀；死亡先按原swap-last回填live，再把死槽放在新后缀首位。因此live顺序和逻辑free LIFO完全不变。增长时保持live前缀，将新增槽按降序放在旧free反向段之前；粒子正文和既有容量增长/工作量约束不改。
- 首写只复制粒子与槽目录两个backing，旧根／兄弟／重克隆仍隔离；不原地改旧冻结快照，不池化跨帧正文。Snapshot完整摘要按逻辑free的原底→顶顺序输出，字流仍与旧实现相同；render快照不变。私有布局测试机械适配，不能改出生/死亡/历史expected来凑通过。

C实施：每effectDocument缓存冻结的ordinaryResultIndex（ObjectID→槽、槽的asset/source），帧只新建scalar/node两个结果指针列；不把整个scalarObjects或hint银行挂进只读视图。索引正文发布后不改，旧帧强引用保活。冷建从nil开始，作者目录／来源实际变更提交时失效；帧推进只换结果不失效，暖恢复按同Doc同资源合同复用或重建。不要每帧遍历比较整目录来证明缓存有效，不加generation账本；利用现有作者提交入口，失败不得提前改活索引。

同批后半段继续两个已定位复制点，不另起性能基线：

- A把emitter的参数／轨道hint／随机／矩阵／累计值／池切片头放入私有状态正文，身份与flags仍是候选独占小头。WarmClone只复制小头并标记共享；globalStep仅清0x40／0x80时不复制正文。某个真实写入口首次发现共享正文时，可一次连续复制该候选的状态头并重绑全部emitter，避免退回逐对象堆分配；其后本候选参数写不再复制。粒子和槽backing仍沿既有首写分离。标记必须落在真实emitter头，不能依赖BeginStep临时浅拷贝系统中的布尔量；旧根、兄弟、重克隆、混合RIBB发布、退休与失败候选的隔离照旧。只在实际参数／hint／world／随机／池写边界分离，不改flags清理、逻辑摘要、出生顺序或公开接口。
- C把ordinaryResultIndex扩成稳定ObjectID槽及每源只读元数据目录：每实例只存小来源索引，每源保存asset/source、node/scalar定义、标量完整定义key、node域和RIBB资格。普通node/scalar准备按同一稳定槽序读取，省去逐帧重建ID列表和逐实例查找／复制ModelAsset。保现有clock来源和fullKey检查，不持有整个ModelAsset或可写scalarObjects根。索引未建时在当前帧局部创建候选，交两种准备与冻结使用；只有完整帧接纳才写入d.ordinaryIndex，作者成功提交仍失效，不为缓存添加代次账本或每帧全目录比对。

选题观察：node-census-r3记录动态普通模型95573个总槽、88324个实际需要槽，压紧矩阵仅少约7.6%，暂缓而非判无效。node-change-r4在7b95c82、热身10秒后观察32帧，110004／211776实例结果BodyKey未变，按实际需要节点加权为1079193／2826368（约38.2%）；这是后续输入不变复用的线索，本批不顺带实现。两个overlay只观察，未进入产品或正常FPS对比。

预算与验收：沿用本批tmp/perf-20261107证据根，新增两WT perf-pre2-pool／perf-ordinary-index，临时证据仍2GiB；原审计helper沿用。各代理只跑最小直接CPU，性能/产品根执行；根正常EXE与上一正式来源同图、同默认机位、相同编辑/保存/冷开及镜头返回。前轮零字节.extract.lock已被自动策略拒绝删除，不重复尝试。

第四批检查点：A 81415ad8→8db055a、22d3833→8256ce0；C c6c4be4→7b95c82、4022b18→b60a891。首段A十一父／五子、C三父通过；后段A十四父／六子、C四父通过，原件pre2-state-direct-r0.jsonl与ordinary-catalog-cpu-r0.jsonl；根combined4-r1.jsonl为8256ce0产品四父组合通过。均实际遥测off，未跑整包。d36c1c5正式EXE完整正常实图通过，来源和边界见[XFSJ成本报告](XFSJ-RENDER-EDIT-COST.md)顶部。两个WT已清；临时诊断EXE、DLL及许可副本清理，零字节.extract.lock与父目录沿前轮拒绝规则保留。

当前段资格观察node-sequence-r4来自d36c1c5临时overlay：6618动态普通实例、88324需要节点；零／单键且无相机依赖为2670实例／14113节点，相机依赖为1237实例／22021节点，不相加作静态资格。首轮工具在Open前因公共MAPS未含xfsj失败，原日志node-sequence-run-r4.log保留；显式使用用户指定地图后r4b完成，未改产品／expected或重跑正常FPS。该观察与上面32帧输出调查服务下一轮选题，不新增完整性验证。

前三批实测与原始材料统一见[XFSJ成本报告](XFSJ-RENDER-EDIT-COST.md)及[前三批摘要](../tmp/perf-20261107/verification-summary.json)。前三批九个WT、诊断EXE／DLL和Go工作对象已清，分支、正式程序、图片、副本和必要原件保留。审计小工具留给同一目标后续验收，不入产品提交。清理例外：零字节.extract.lock被自动审批策略拦截，保留该文件及空父目录，不再扩大删除。旧暂停WT、原图、config与用户未跟踪文件保持。

## 综合性能第三批实施合同（2026-11-07）

源审依据：`doodadCulled`已按真实scene/View声明盒排除普通对象自身的GEOS／PRE2／RIBB，但app仍冻结几乎全Doc的Live，renderer仍对这些不会提交的PRE2逐项建draw。当前目标只前移PRE2快照投影的选择，不改变任何逻辑模拟、出生、时钟或派生对象可见性。`compare24`只比较priority与distance，实际可画记录的源序保持后，压紧快照token不影响队列比较。

- B新增`PRE2System.SnapshotForRenderModels(input PRE2SnapshotInput, models []PRE2ModelKey)`：明确空选择产生有完整stamp的空快照；按同Doc／同代真实模型目录收集其emitter，按EmitterInstanceID排序，沿原pristine省略，冻结Live只读正文与现render域摘要。重复／不存在／异Doc模型是输入错误，不输出半结果。现`Snapshot`和`SnapshotForRender`行为保持。不要先遍历／复制全池再过滤。
- C把renderer当前普通DOO声明盒的culled集合传给`publishEffectsForScope`（新参数置于scopeReady后，既有非renderer调用传nil）；普通drawModels只保未剔除对象，所有derived／shore／附件／PREM提交集合保持。仅存在普通剔除集时改用B选择入口；重送按同相机同作者bundle的已选drawModels再次冻结，不重新推进。renderer `appendObjectPRE2`对当前f.culled在要求提交目录前直接跳过；正常可见对象仍验证同源同代，完整stamp与旧flight/lease门保持。nil或无普通剔除时可以保原全render入口，不引入模式开关或复杂缓存。
- 选择只作用于render快照：所有普通模型仍照常节点／标量准备与PublishParams，globalStep、retired回收、RIBB与独立灯／事件／子实例不裁。相机移回时取得完整持续演化的最新粒子；不能通过暂停、清空或重建屏外系统提速。
- Render.PRE2快照／Collected计数随实际冻结集合变化，不冒全系统运行规模；完整Runtime计数保持原域。选择变化自然进入同render摘要字流；不改作者数据、保存成员或HTTP字段形状。

第三批代码已合入：B aea2b29e→cb28a33，C b2c19d4合入后续主线；两个WT清理，分支保留。B选择入口三父通过；含B接口的C分支app五父／render五父分来源通过，日志 `pre2-selection-direct-r0.log` 与 `pre2-scope-{app,render}-r*.log`。首轮render夹具仍把已剔对象列入可信提交集，与新合同冲突；只改夹具目录和统计，不放宽finish消费者门。另新增公开查询在实际未Open状态出现scene空指针，已按空场景返回nil集合修复，保原publish错误路径；该失败原件保留且定向复验通过。未跑整包，根未重复同一CPU集合；随后21584bb正式实图已通过，见顶部成本记录。

两WT `tmp/wt/perf-pre2-selection`（B沿用）与`perf-pre2-scope`（C具体跨app/render接线），不交叉文件；B接口先合入，再供C编译。根已确认该接口及白名单，无需另行审批。根继续复用同一正常实图脚本，追加默认→另一机位→返回的可画粒子和完整Runtime观察；保存冷开仍同进程流程。不为旧统计数保持而建立屏外伪draw，不新增防御或预算体系。

## 综合性能第二批实施合同（2026-11-07）

第一批验收已收口并独立保留来源；当前剩余工作依据其后新的20秒CPU／分配证据，见[XFSJ成本报告](XFSJ-RENDER-EDIT-COST.md)。下一批不重做未命中热点或原生取证。

- A沿用数值代理：Game节点曲线 `nodeCurveForDomain` 采用已有 `nodeCurveComponentIEEE` 的float64中间值与原f32存储点；`nodeRibbonDistance/Offset/Product` 用当前IEEE叶统一有限路径；Ribbon ring步进的高精度加乘改原生浮点。随机、节点拓扑、矩阵顺序、条带membership／历史与原store点保持，允许末位舍入差异；不扩冷编译、Legacy曲线或DNC。
- B沿用快照代理：`Snapshot`保完整系统逻辑摘要；`SnapshotForRender`只摘要实际冻结的render正文与完整clock stamp，使用独立明确的render域。字段须覆盖所有已暴露emitter身份／定义／域／矩阵／sortcenter／flags／retired及Live槽／粒子；不再把系统空闲槽、随机续态、其它Doc等不被本快照消费的正文重复写入。仍处理同样emitter／Live目录，不引入可见性裁剪、不改模拟。现有SystemDigest状态字段解释为所发布快照摘要，不证明完整隐藏运行态；full Snapshot继续供完整诊断。renderer真实缓存／回执绑定当前快照，新域自然换身份，生命周期检查不删。
- C新派app实施：普通节点静态资格由NodePoseDefinition既有staticBody独立决定，静态scalar仍用ClassicDefinition.StaticPose；只排除走RIBB publication的对象，不因模型带PRE2／PREM／附件／事件／灯而禁止其不变节点或scalar复用。效果本身仍逐帧更新。World／opacity变化、源／实例变化、播放锚／global修订按原失效路径处理；旧冻结结果不改，动态节点／标量保原采样。

追加D新代理只做冷寻路冻结点复用：第一批诊断EXE的冷开窗口13.12s／22.46 CPU秒中，rebuildAllTerrainCold约3.36 CPU秒、flags约3.31秒；源审确认flags的两槽只活一次寻路格，而同一地形点在16子格及邻域反复Project。rebuildTerrainRows仅供冷开，pointPlan在该调用期不可变；每带可复用现有点值／错误缓存机制，缓存不外泄到可变作者核，不改六类许可、顺序和失败传播。不扩大为全部cliff调度缓存（另有冻结阶段差异，未审定）。该模块与三路独立，根整合一次实图对照，不单跑一套基线。冷开证据：`tmp/perf-20261107/profile/xfsj-load-r0/load.profile.json`与`profile-load-cum-r0.txt`；入口只读，未重复旧稳态剖析。

第二批实施已串合：A 9eeff99e→13b0f46，B 4b5fde7d→bef54cd，C b86b932b→b469648，D d62b67cb已合入后续主线。源审无跨白名单改动；四WT清理，分支保留。A九父、B五父、D两父首轮通过；C六父分源通过（r0五父，新增PRE2父r3通过）。C的r0漏Game VisibilityDomain，r1/r2在真实出生delta尚未到来时过早观察，是夹具问题；按现有0→250→500ms时钟顺序修正，未改产品或回填expected，原日志保留。根在b469648跑app三父+render两父全部通过（`combined2-r0.jsonl`），覆盖混合RIBB／PRE2、岸浪恢复、嵌套PREM和帧／flight；此集先于仅editdoc冷寻路改动，不冒最终全仓结果。

四个独立tmp worktree分时实施（最多同时三个子代理）；仅CPU编译和各模块最小直接正确性由实施者做，性能仍由根在无编译窗口集中测量。无产品模式开关、无新增额度或防御机制。第二批仍用同一tmp根和现行报告，最终不另造版本归档。

## 综合性能第一批实施合同（2026-11-07）

用户本次要求优先于旧表的“回到功能补缺／不做连续性能轮”。以西方世界为主，不扩独立能力矩阵。现有正常程序成本测量已给出热点，复用工具而不重新做同一轮调研。

| 模块／owner | 确定实施内容 | 边界与验收 |
|---|---|---|
| A：perf-pre2-numeric | PRE2 随机词到浮点、出生 Age、逐帧 density／rate 累计及 publish delta 改为 Go 原生 float32／float64，取消这些热路径的 big.Float 临时对象。 | 保随机算法与抽词次数／顺序、原 f32 存储点、步进／生灭顺序、失败零发布；允许累计中间值用 binary64，保持视觉。共享 DNC／RIBB 高精度叶和冷序列权重不扩大改动。 |
| B：perf-pre2-snapshot | 同一逻辑字流用固定小缓冲批量写 SHA256；冻结 Live 正文合并为一次连续分配，各 emitter 切片精确限 cap。 | 逻辑摘要字节、全量／render 的现有省略规则、emitter／live 顺序完全保持；旧快照跨克隆、步进与失败不可变，不新增失效账本。 |
| C：perf-pre2-render | 每源冻结 PRE2 定义只取得一次；帧 draw 使用连续正文，逐 emitter 借用冻结定义，减少结构体大拷贝和小分配。 | 不改变资格／拒绝语义、提交目录、透明排序、几何、摘要或 GPU lease；不跳过效果，不改 FW。 |

根已核对：`pre2_random.go` 生成的是恰可表示的二进制值，出生速度已走 Go libm；`pre2_runtime.go` 仍在每发射器密度累计中分配高精度对象。`pre2_snapshot.go` 逐 4／8 字节调用 hash.Write，并逐 emitter 分配 Live；`pre2_frame.go` 每帧复制定义、为每 emitter 分配大 draw。三路文件独立，待集中检验组合收益，不以单项小收益否决组合。

参考资料裁定：采用候选计划 F01／F02／F03／F05 的减分配与重复工作方向；其 2026-11-03 字节预算、准入及优先延后状态数学的约束已被用户本次目标与去预算实现替代，不恢复。work68 的资源唯一化、紧凑布局为方向参考；其中“零视锥”“数十 MB／300+ FPS”等不能当作本项目事实或承诺。work45 附篇十二的 PREM 随机差异与贴地双影属于历史视觉差异，不为逐位复刻单独开工；D041 已有后续 T*S*R 修复，不重做同点验证。

验证预算：三个模块各做编译与最小直接 correctness，根合入后集中一次受影响 mdx／render 定向集；不跑整仓或重复已过无关包。正常实图基线与组合各两段 10 秒稳态，先一对，异常才补交替对照。同进程兼测冷开、三次小笔画、长拖／矩形历史、保存、恢复和新 PID 冷开；不并行编译或运行其它测试。复用现有 xfsj-cost.py／nomem-integrated.py／公共启动与审计，适配预计少于 20 分钟，免去重建测量框架。截图检查默认及一个效果密集机位；独立 GPU 时间仍未覆盖。

本批实现检查点：A 05cee163→主线4abd84f；B cca117c8→f5d871f；C 3b812241→4749f9b。源审确认三路保边界，直接CPU记录分别为 `tmp/perf-20261107/numeric-r0.jsonl`、`snapshot-direct-r0.log`、`render-direct-r0.jsonl`。根集成测试与产品性能另记，不能把分支检查合成最终HEAD全量结果。

基线工具更正：旧独立审计只按枚举名比较，西方世界缺listfile，三个真实写成员显示为file00001225／1230／1232.xxx，导致 writeSetMatches=false 而工具仍返回0；首次结果不算写集通过。根在同一工具中先按独立预期的 doo／w3e／wpm 名称读取，登记真实名称后再枚举，并让失败退出非0。只重审既有副本，`profile/xfsj-baseline-r0/save-audit-r1.json` 证三成员写集、3110成员无增删、512B前缀保全；原r0失败原件保留，无需重跑正常性能。

本批临时目录 `tmp/perf-20261107` 与 `tmp/wt/perf-pre2-*`；根临时证据预算 2 GiB（不作产品内存额度），构建／测试对象进入 `bin/0.17.52/verification/` 新槽。Go 工具继承既有 TEST_TELEMETRY_DIR 与 off，并记录实际 go env。模块中文提交标尚待集中验收；合入后清本批 WT，保分支与所需证据，不动旧暂停 WT。

## 西方世界开销诊断（2026-11-06）

按用户要求，仅分析西方世界1.7.3的渲染与编辑开销，未改产品。详见[当前成本报告](XFSJ-RENDER-EDIT-COST.md)：正式m30两段正常窗口合计62帧／20.046s，约3.093 FPS；稳态Private约1592MiB。独立诊断窗口主循环均值290ms，模型帧准备281ms，其中效果发布235ms、渲染器准备46ms；PRE2快照约61.5ms，20秒累计Go分配约12.5GiB。小笔画核心约3.95ms，但正常端到端约1.25s，主要受持续帧与完成链影响。具体父子包含、CPU与wall、采样与正常运行的口径不混合；未测独立GPU时间。

正常小笔画／16点长拖／81×81矩形均完成Undo／Redo，矩形实改9927点，SaveAs仅写doo／w3e／wpm；本次只测成本，未以此替代旧正确性矩阵。诊断以当前8c61141同产品源码overlay加入20个粗阶段入口，工具、CPU／heap原件在本批tmp，正式程序仍为fd68b9d的m30。临时探针工作树与诊断EXE收口清理，原图、config、FW／libs及用户改动保留。

## 去内存预算实施与集中验收（2026-11-06）

用户原话是“内存不应该是预算限制，而是优化降低”。本批据此删除纯字节拒绝、预扣、并集票据、准入忙等待和历史字节裁剪；保留Doc／进程FIFO、CAS、真实COW、资源来源、Native／marker／发布身份、GPU Completion／Lease以及格式、尺寸和实际工作量约束。身份API、特殊尾编码及静态复用条件见[现行接口](INTERFACES.md#内存使用与资源身份2026-11-06)。不改成无限额度，不恢复旧账本。

产品实现收于20715d7（m29）：删除地形逐阶段预算遍历、冷暖恢复计费、作者历史准入与整帧预算窗口；普通静态模型复用冻结scalar／node正文，纹理正文共享及JPEG所需原级保留。单位／对象资格仍在宿主读锁内取值，进入Doc前释放，不因删预算丢掉真实同步。特殊历史统计缓存经源审确认每次stamp另建组，统计后不追加，不新增失效机制。

CPU首轮`root-nomem-all-20715d7.log`中app／gamedata／jpegscan／nativehost已全包通过，旧测试API和预算预期失败。sceneimport旧水槽夹具把合法int32最大值2147483647当负例并完整准备约21亿槽；去掉预算提前拒绝后形成巨量构造路径，观测Private约44918MiB时根停止整组，无现场栈，不能宣称原PID停在哪个函数。b7d45a6将真正非法输入改为2147483648，合法边界只验证整数解析；513槽实际复用用例保持。之后sceneimport完整执行约4.15s结束。

312dc06执行`go test -json -count=1 -timeout 3m ./internal/editdoc ./internal/observe ./internal/render ./internal/sceneimport ./internal/war3/...`：17包通过、4包无测试，water／mdx／sceneimport余六父失败。最后14f8864改原生coverage的旧额度预期并保完整记录历史／COW；419b992改MDX的字节布局、空策略旧拒绝，保真实工作量与Node／旧快照；efe2468去JPEG首用额度要求，并按候选切片长度验证共用scratch。实际父scratch长34／容量82，候选长82、底层指针相同，父切片头与发布目录未变，不是资源所有权回归。六父定向全部通过，原件已集中到[nomem-tests](../tmp/edit-batch-20261105/accept/nomem-tests/closure.json)。源审后串合；未再跑已过包，未做独立GPU／race大矩阵。

正常产品对照用m27与m29，新进程、同默认机位、同笔画；测量锁内无其它编译／产品／KKWE测试。LostTemple和梦之神域各两对交替，其余各一对。FPS取真实PresentedFrames差／墙钟，内存用GetProcessMemoryInfo；两对取中位数，单对只表述本次观察。每个运行都验TopologyPrepared和当前Doc／revision新帧。表中为基线→m29，MiB为实际进程占用；整湖不采稳态FPS。

| 地图／次数 | 冷开s | 稳态FPS | 稳态Private MiB | 编辑阶段PeakPrivate MiB | 笔画s | Undo s | Redo s |
|---|---:|---:|---:|---:|---:|---:|---:|
| LostTemple／两对 | 4.69→4.01 | 35.78→41.69 | 594.0→567.7 | 650.7→572.2 | 0.274→0.147 | 0.243→0.135 | 0.279→0.124 |
| 梦之神域／两对 | 20.84→11.91 | 5.20→6.55 | 1462.3→1339.9 | 1509.0→1340.2 | 1.234→0.665 | 1.416→0.657 | 1.332→0.564 |
| 白晶王冠／一对 | 21.17→15.78 | 4.00→5.19 | 1474.6→1380.6 | 1703.2→1385.1 | 1.709→0.774 | 1.659→0.777 | 1.509→0.815 |
| 西方世界1.7.3／一对 | 16.55→13.00 | 2.80→3.50 | 1620.2→1561.4 | 1724.2→1600.4 | 1.663→0.915 | 1.703→1.167 | 1.538→0.920 |
| 不死武夫开135／一对 | 9.45→7.67 | — | — | 955.0→991.6 | 8.786→13.221 | 8.632→13.037 | 8.767→12.789 |

14次笔画／全点Undo／Redo均通过且准入忙重试为0。LostTemple补recover、仅写w3e、保存审计与新PID冷开逐点相同；不死武夫显式开135，在[160,169]改100933点，恢复／保存／冷开全部一致，只写doo／w3e／wpm，原229成员保全、512B前缀保全，24个DOO跟随仅改Z，特殊尾与表头保持。根查看两张编辑后截图，未见明显缺失；不据此声称全部视角已检验。

首轮四图内存、开图与编辑耗时改善；当时整湖编辑约慢50%，编辑峰值增加约37MiB，因而没有直接接纳本批性能，随后完成下述定位与m30修复。m27工具预演和m28首个LostTemple实图虽通过闭环，但同机并行编译使其数字不进入本表。

根追加[整湖CPU诊断](../tmp/edit-batch-20261105/profile/pprof-lake-nomem-r0/result.json)，仅overlay注入既有profile_hook，产品源码7be2e18与m29相同：笔画13.28s、100933点，PlanMaintenance累计5.06s CPU；实际寻路2.75s（含阶段点投影1.27s、候选set 0.65s），最终BindSchedulePathing 0.75s；资格检查3.72s（其中岸线3.25s）。这些是含调用关系的CPU样本，不相加为墙钟。源审确认同cell在Cells／Points邻格／Chunks多条闭包重复检查，最终WPM绑定逐项复制同页；派原两代理就近消重，暂不增加分笔阈值或推迟工作。

根补看梦之神域同广角的[m27](../bin/0.17.52/acceptance/edit-batch-20261105/cap-nomem-mzsy-m27-r0/wide.png)与[m29](../bin/0.17.52/acceptance/edit-batch-20261105/cap-nomem-mzsy-m29-r0/wide.png)：地形、树、火把、栅栏与影子未见明显差异，火焰时刻不同属正常动画。此轮只作画面检查，不取性能数据。

整湖修复4265c69／b5bc0b2（合入fd68b9d）：资格位图仅活在一次Plan／View或单个组合叶前缀；只有消费者及岸线检查成功才置位，重入、Undo／Redo另建。维护核只缓存单个冻结Stage的真实点投影，动态作者不缓存，读取失败仍保原语义；维护候选从仍持有的COW源页取原值与净变化，安装新页前算完Dirty；最终WPM绑定用私有页writer，返回前冻结并清空。未延期任何寻路或当前可见重建，未新增额度／分笔阈值。直接7父在各分支通过，包含真实岸浪族缺失、首次失败顺序、组合前缀、动态作者隔离、旧页／完整执行键、零净变／失败零发布及既有维护保存恢复历史父；原件见[nomem-tests](../tmp/edit-batch-20261105/accept/nomem-tests/)。最终没有重跑已过整包。

[m30正常EXE集中复验](../tmp/edit-batch-20261105/accept/nomem-lake-final-summary.json)在全部代理／编译结束后串行运行m30整湖→m27整湖→m30 LostTemple，均成功。整湖m27→m30冷开9.438→7.549s、笔画9.586→6.539s、Undo 8.537→6.503s、Redo 8.739→6.748s，编辑阶段PeakPrivate 927.34→902.40MiB；与上表不同的是本次重跑基线，不能混成同一轮中位数。100933点、全点历史、recover、保存三成员、229成员／前缀保全和新PID冷开再次通过；24个DOO跟随Z。LostTemple冷开3.999s、真实42.48 FPS、稳态Private 575.30MiB、笔画0.153s／Undo 0.108s／Redo 0.148s，5点、recover、仅写w3e、16成员与前缀保全、新PID冷开全部通过。根查看m30两张编辑后截图，未见明显缺失。额外recover／截图／保存后的总峰值单独留原件，不与基线没有这些步骤的峰值混比；其它三张大图的FPS仍只引用m29来源。

本轮admission-wait、bigmap-fps、open-speed2、terrain-import-memory四个WT已清，分支保留；对应临时EXE／GoWork／私有运行DLL及root-lake-prof诊断程序已删除，测试／CPU原件及PNG、SaveAs保原路径。正式m27／m29／m30与旧暂停WT未动。所有子代理、根测试进程已结束，测量锁已释放。

仍有非准入的冷Info统计、scalar／node旧字节Quote／visitor、私有页记账、decodeWorkspace参数、holder／chunkOwned零值壳和CheckTerrainPlanBudget旧名。本批不无限扩大清理。区域声音HTTP闭环已过；官方Computer Use未能取得KKWE控件树／截图，新副本仅证打开，保存未执行，不恢复旧Win32驱动绕过。

## 编辑批次实测与政策裁定（2026-11-05）

三图实测用79624b9正式EXE，每类地块（ramp、blight、water、shore、cliffedge、dry）取两格，逐工具做一笔 size2 方形 stamp，成功即Undo，结果在 `tmp/edit-gate-census-20261105/census-*-r1.json`。

- 已修（edit-gates，合入d93089a）：cliff升／降、shallow、deep 笔刷在 ramp、shore、water、cliffedge 地块上，作者提交后局部渲染以“本批仅支持高度低十四位和原地表/变体/荒芜置清位”拒绝，recover 与 Undo 也失败。原因是崖笔刷和深浅水会清掉格上的坡道位，渲染入口只对坡道计划和组合笔刷放开该位；Undo/Redo时回放类型记成“坡道”而水位检查只认“拓扑”。修复后受信水作者与坡道历史回放获同等授权，三图复测零拒绝、零渲染失败、单进程跑完。
- 已修：DotA 5134个荒芜格上 raise／lower／noise 被“荒芜高度作者消费者未闭”拒绝。消费者实际已存在（高度变化标脏块，维护时重建荒芜几何），删门即可。高度笔刷保留荒芜位，不复刻原生可能有的荒芜清理尾链。
- 更正“无水干图上坡道格崖笔刷被拒”：客户端225张图扫描出7张有坡道而无水点的干图（Harrow、Duskwood、StoneColdMountain、MarketSquare、RockQuarry及两张战役图）；[Duskwood census](../tmp/edit-gate-census-20261105/census-duskwood-m16.json)（f93f746）坡道格cliffup／cliffdown／deep／shallow全部成功，66次 64 ok／2 noop、零拒绝零渲染失败。仍在提交前拒绝的只剩固定bshd接收域，五张实测图都碰不到。
- 其余组合（含水上高度／纹理、岸线、荒芜置清、干陆崖与水笔刷）实测正常；旧冷日志“拒绝分类”中的水格计数不等于实际编辑被拒。

装饰物Z跟随（取代R90 R95“等Q04再定”的暂缓）：地形作者变化后，受影响范围内 flags&4==0 的普通DOO条目Z设为新地面高度，与地形同一笔历史，保存写新Z；flags&4!=0（固定Z）不动，冷开直接读文件Z。依据是KKWE读DOO时 `(flags&4)==0` 用地高覆盖Z（[R90 E16](R90-KKWE-EDIT-SCOPE.md)）、HiveWE地形笔刷默认更新装饰物Z（`HiveWE/src/brush/terrain_brush.cpp`），以及Blizzard原图实测分布：[LostTemple 5317条 2:4031／3:1282／6:4，IceCrown 5957条 2:5809／6:138／3:10](../tmp/edit-gate-census-20261105/doo-flags-r0.json)，flags&4!=0 的条目大多远离地面。同一依据把新放置装饰物默认Flags由6改为2（原6会让新对象带固定Z位）。

Z跟随实现与验收（edit-zfollow，合入dd9613b）：Add／Update的Z同样由地面派生，`Position`允许两元；更新后flags&4为1时三元用给出的Z（钉在指定高度），两元保持当前Z。根实图验收发现一处缺陷并已修：地面采样只读编辑文档的作者点数组，绑定Native（有水运行体）的文档里该数组是全零长度目录，只有提交点回写的净变化是真值，于是未改过的位置Add得Z=-2304、笔刷边缘对象跟随被拉低。改为绑定Native时经本事务之后的Native视图取值后，IceCrown四个探点派生Z与地面一致（[诊断](../tmp/edit-batch-20261105/accept/zdiag-icecrown.json)）。合同见[INTERFACES R95](INTERFACES.md#r95-普通doo地面z合同)。

编辑延迟（edit-latency，合入4715d21）：0bb179c剖析刷刷刷同笔20次raise，每stamp中位0.70s，约一半在地形调度维护 `cliff.prepareSchedule`。三处热点已消：调度私有页写入只标脏、读前每个脏页算一次键（原每次写整页SHA256）；首次计量只遍历旧根一次，借还寻路Stage只走差集；coverage重封只重算键。剖面里 `prepareSchedule` 7.19s→0.89s，每stamp中位约0.8s→0.48s；水笔刷deep／shallow 2.4–3.9s→0.85–1.0s，Undo 2.1–3.5s→0.5–0.7s。子代理用临时A/B探针核对计量输出逐字相同。剩余延迟主要在owner帧（`prepareModelFrame`）与2–3次帧边界等待，交frame-cost；暖恢复3.6s来自模型／纹理重新导入，未处理。

帧成本（frame-cost，合入3b74024）：普通节点姿态、标量的逐实例准备与普通经典实例的采样、快照查找改为至多4路并行，每实例只写自己的槽，合并、统计、digest、RIBB、GEOS与缓存提交仍串行；作者侧崖并集报价与字节遍历共用一次census。子代理交错对照：刷刷刷稳态FPS约10.1→13.1，每stamp中位约0.33→0.30s（噪声内），分配率426→675MB/s且GC标记CPU上升，交frame-alloc。8路与4路FPS相同但编辑worker CPU多约30%，取4路。

帧分配（frame-alloc，合入a3d0d7a）：维护空闲视锥判定复用big.Float，帧内并行下标槽与去重表改单槽复用（sync.Pool换P即取不到），PRE2随机到浮点只建一个big.Float。子代理heap差：每帧分配46.8→33.8MB，GC 12→8次／5s；FPS未降，每stamp中位未升。frame-cost时“0外来进程”的后台监控实际失效（Git Bash改写了`/FO`），当时噪声判断以运行前PowerShell检查为准。

脚本承载数据：游戏里的预放单位、区域、镜头与起点由WE生成的war3map.j创建（LostTemple原脚本117处`CreateUnit`、4处`DefineStartLocation`，DotA脚本有`CreateRegions`），V3只改Units.doo／w3r／w3c，不重新生成脚本；单位、区域、镜头的编辑经KKWE另存后才在游戏里生效。用户2026-11-06定：本项目不涉及游戏脚本，不做脚本同步。脚本只局部改写两处：重排时的`SetCameraBounds`、移动起点时的`DefineStartLocation`；缩图删除的预放单位仍在脚本里。

刷刷刷寻路差异与整图提速（wpm-diff，合入61684fb）：原wpm与重派生差的11712格全部在可玩区上沿地形行248–250（976×12寻路格），w3i上沿补边为8而原wpm按补边5生成；按5重派生差异归0，DotA、LostTemple为0，V3派生无误。政策定为保存wpm按格增量写：只写派生相对打开时变化的格，未被编辑波及的旧带保原字节；尺寸／可玩区变化仍整份重派生。整图作者步把层保持的逐点回扫改成改点下标集、原生访问块的逐角高精度换算按轴缓存：刷刷刷整图offset作者8.43→3.79s、Undo 7.96→3.45s（进程内），自建EXE Redo 13.17→5.77s。

寻路按格增量写（wpm-cells，合入825b73f）：打开时记每格派生基线与原字节；保存只写派生相对基线变化的格，其余格保原字节，保存→Undo→再保存会把回到基线的格写回原字节。尺寸／可玩区变化与原wpm缺失或无效时仍整份重派生。fdb8185刷刷刷整图offset+16 Undo后Dirty=false（b374294整图smooth／randomize Undo后为true），上沿旧带不编辑就不改。

显式影子烘焙（shadow-bake，合入fdb8185）：新作者命令`shadow.bake`按当前地形与全部dshd装饰物重算整张war3map.shd，合同见[INTERFACES 编辑R100](INTERFACES.md#编辑r100-显式影子烘焙合同)。子代理与WE所存SHD逐字节对比：LostTemple 96.95%、IceCrown 97.23%、BootyBay 97.34%、TurtleRock 96.76%、GnollWood 97.93%、Duskwood 97.59%、DotA 96.99%；刷刷刷原SHD全零（WE未计算），烘焙后影子覆盖72.8%，主要来自自定义贴地装饰物的dshd，发光地面明显变暗。根裁定：按七张WE计算过的图约97%的一致率接纳算法，不按图调参；是否烘焙由调用方决定，V3不自动烘焙。剩余约3%差异未定位来源。

大图冷开（open-speed2，合入56718d5）：白晶王冠剖析，首次地形调度17.3s（其中逐块拓扑准备12.9s）、load中prepare 9.8s、冷全图寻路3.6s。改为冷全图寻路按行带并行（≤8 worker）、冷建chunk的崖坡槽并行（≤4 worker，接缝串行），维护合并查重由线性改集合；结果与报错顺序同串行，根合入时-race无数据竞争。子代理与898799b交替中位：白晶王冠27.4→24.1s、西方世界20.4→18.6s、斩妖司2 22.5→18.2s、orpg 14.8→13.4s，LostTemple、DotA、刷刷刷不退化。首次调度剩余的逐块内存统计与票据登记按用户11-06“内存不作预算限制”随去内存预算删除，不做增量计量，也不改为只建视锥内chunk。
open-speed2续（合入51a26de）：逐格崖坡选择`planSelectionNative`按行有界并行（≤8 worker，结果、slot容量与首个失败同串行，-race无竞争），白晶王冠主goroutine上的选择1.68→0.07s；模型请求分叉整表复制目录，事件三表与图集解码在接纳后共享并补登来源，modelRequestDomain 2.79→1.86s。子代理与f972228交替中位：白晶王冠冷开27.35→24.89s、西方世界20.69→18.48s，LostTemple、DotA、刷刷刷不退化，峰值Private不升。此前刷刷刷峰值+27MB三组复测都没复现，在单次12–17MB波动内，不是问题。白晶王冠首次地形调度剖析11.65s CPU（prepareTopology 8.75s，其中`scheduleMemoryTally`登记与释放约3s），交open-speed2去内存预算。

冷开提速（open-speed，合入e6c67cd）：同一次准备内同名、同来源、同长度的再次读取沿用首次SHA，不再整段重算；冷Open时地表BLP1 JPEG由两个后台线程预解码，主线程仍按原顺序读取、核来源、扣预算，正文SHA相符才取用预解码结果，不符或出错照原路径解码。子代理f93f746→4a758b7交替三轮中位：LostTemple 7.85→5.49s、DotA 6.30→4.79s、刷刷刷11.37→9.62s；峰值Private在噪声内，每stamp延迟未升；四线程时峰值高12–20MB，取两线程。同一修复清掉了冷开首帧残留：同Doc同Scene的更晚Token帧呈现后，清除presentation阶段的非致命LastError，需冷恢复的错误不清。剩余最大冷开成本是首次地形调度里的崖坡拓扑准备（1.3–2.5s）、刷刷刷模型贴图JPEG校验（约1.3s）和寻路规则重建（0.2–0.87s）。

测试脱离归档（test-detach，合入5bb3938、42853ee）：删除97个复现已归档轮次的测试及只为它们服务的助手。首轮68个以R38–R75归档表为预期、或要求旧版本bin输出槽（render 52、war3/mdx 6、app 5、sceneimport 5）；续轮29个经环境变量读R53–R77冻结表或旧bin下的oracle与夹具，其中20个在普通go test下直接Fatal，这些包此前的普通go test本就失败。临时目录改`t.TempDir()`，R46调度子测的1752B模型迁入`internal/app/testdata`，R77的578B父源改测试内常量。`TestR37HostGameNodePublicationAndRecovery`两个纯PRE2子测失败，是测试没跟上R46的有意改动（纯PRE2也进共同姿态目录、发布校验同时刻姿态），已修预期，不是产品缺陷。保留：`random_binding_test.go`一处tmp字面量（测WorkDir须在ProjectDir/tmp下的产品规则）、4个读`TERRAIN_V3_R78_GAME_DIRECTORY`（真实客户端目录，未设时跳过）的sceneimport测试。

MCP读面补齐（mcp-parity，合入68e04d9）：新增`v3_placements`、`v3_profiles`、`v3_pathing`、`v3_camera`、`v3_capture`，共十七个工具，规则见[协议](PROTOCOL-AND-EVIDENCE.md)。子代理自建EXE在LostTemple经`/mcp`：`v3_placements`全图5317条与`/v1/placements`逐条一致，`v3_profiles`（47条）与`v3_pathing`（64×64）同HTTP；`v3_camera`把相机版本1→2后`v3_capture`回执cameraRevision 2，2.8s，1024×624 PNG可解码，源帧1280×780。根查看[移视口前后两张截图](../bin/0.17.52/acceptance/edit-batch-20261105/mcp-parity-lt-r0/)：视角不同，地表、单位、装饰物与影子正常。合入时三个旧测试写死工具数12，已改为17。

大图崖坡准备（bigmap-cliff，合入ada08a7）：两处逻辑上限超报。256MiB冷账为Terrain.slk全表材质每张常驻预留两份RGBA atlas／上传副本（冷目录不建atlas，JPEG地表首绘才建上传副本；梦之神域177行138张合计114MB），改为只计解码后真实RGBA或JPEG编码源、解码临时空间解码后全退。拓扑可用后进入2GiB实例账：三CP每对象按2倍整份模型RetainedBytes（西方世界1.89GB、白晶王冠2.44GB），改按每对象2倍sampler私有缓冲（`mdx.ClassicDefinition.SamplerBytes`，与`NewSampler`实际分配同式）；维护marker按每项256B乘整张网格（481²约1.89GB），改为每项64B／128B并把容量提示封顶于整张网格。两个常量未改。子代理产品EXE：005、梦之神域、穿越异世界、西方世界的劫难7、白晶王冠Ⅲ、天谕幻雪、仙途TopologyPrepared false→true、terrain-choices 422→200，峰值Private全部下降（005 1814→1180MB、白晶王冠2322→1533MB），因为不再走失败后整套重准备的legacy-preview-fallback，005冷开33.0→18.7s；杀戮地牢2、刷刷刷、LostTemple、DotA不变。改后最紧的西方世界冷账539MB、维护Apply 952MB、实例最大和1471MB。

一次调用笔画（brush-stroke，合入57d2de4）：`brush.stroke`把begin、有序N个stamp与end放进一个命令，合同见[INTERFACES](INTERFACES.md#brushstroke-一次调用笔画合同)。子代理进程内同随机种子raise、noise、cliff与分开调用作者点、寻路、HistoryBytes、渲染镜像逐字节相同，重放、Undo与第3点越界整笔回滚通过。LostTemple自建EXE同一拖动路径（16 stamp、size 8）：raise 6.1–7.0s→1.6–2.0s、noise 5.8–6.6s→1.6–1.9s、cliffup 7.5–8.5s→2.2–2.8s、deep 8.9–11.0s→3.4–4.2s；raise两种调用全图逐字节相同，noise、cliffup、deep只在随机字节上不同（同进程先后两次调用共用随机流）；经MCP一次`v3_command`完成一笔约1.5–1.7s。
根c22ddd0正式EXE（m20）在[梦之神域481²](../tmp/edit-batch-20261105/accept/drag-stroke-mzsy-m20.json)同一拖动路径两条lane：分开调用每笔26.8–38.5s，brush.stroke 5.8–12.9s；raise两种调用逐字节相同，cliffup、deep改点集合与HistoryBytes相同、只在随机变体字节5上不同，noise只在高度字节上不同；16笔各自Undo都回原、无渲染错误；第3点越界整笔失败后revision 273、HistoryBytes、Redo与地形不变；经MCP一次v3_command完成一笔5.8s，Undo回原。
c22ddd0：[开图默认机位稳态FPS](../tmp/edit-batch-20261105/accept/fps-mzsy-m20.json)梦之神域（481²，42993个放置）2.5／2.2、size 2 raise单笔2.3–3.3s；[LostTemple](../tmp/edit-batch-20261105/accept/fps-losttemple-m20.json)19.9／21.2、0.50–0.76s。作者每步等新帧，大图帧慢直接拖慢编辑，交bigmap-fps。
大图帧率首轮（bigmap-fps，合入bbfe42b）：子代理剖析梦之神域默认机位，每帧对全部42990个放置走完整逐实例管线，只有490个重采样、5个geoset可见，owner线程每帧Tick约180ms CPU，渲染本身可忽略；主要串行成本measureScalarBytes约41ms（每帧精确去重约30万分配身份）、prepareEvents约22ms、scalarFrameQuote约18ms、filterDoodadDraws约14ms。本轮只合入两处不改结果的削减（prepareEvents先滤无事件资源的实例，21.6→6.2ms／帧；屏外表按实例数预留），FPS在1.9–3.7之间逐窗口波动，收益在噪声内。
同时发现画面缺陷：原生队列一万条上限在剔屏外之前按场景序截断，梦之神域的前缀被屏外装饰物占满后再被剔除，默认机位一个普通模型都不画。[m22默认机位](../bin/0.17.52/acceptance/edit-batch-20261105/cap-mzsy-m22/default.png)与[抬高广角](../bin/0.17.52/acceptance/edit-batch-20261105/cap-mzsy-wide-m22/wide.png)只有树影没有树。根裁定（用户已放弃1:1、只要求画面不明显失真，不再求证原生）：上限只对剔除后的可见记录计；无随时间轨道且世界矩阵未变的静态实例复用上一帧节点／标量结果、快照、队列记录与剔除标记并盖本帧序号，屏外动画实例不采样、时间线照走，有状态发射器照常模拟；屏外与静态实例的逐实例时间可不进帧digest，可见内容与作者状态仍唯一决定帧身份；每帧标量计量记不去重上界、只在maintainEffects／reframeEffects检查点精确去重重算，相关测试断言改为“不低估、检查点收敛”；scalarFrameQuote按资产算一次。交bigmap-fps续做。

bigmap-fps第二轮（合入3dc8e0e）：采样前先用声明盒求出屏外普通对象，其GEOS、粒子、条带记录只计Collected、不入队，一万条上限只按场景序截断剩余记录；每帧标量计量改为不去重上界（不建去重表），metadataQuote上限为math.MaxUint64，上界不会造成拒绝。子代理自建EXE：梦之神域抬高广角的普通模型记录1→152条，FPS 3.4→3.6–4.0，单笔中位约2.4→2.2s；刷刷刷FPS 21.5／17.4→24.5／24.4；LostTemple该轮base异常不可用。[m24广角](../bin/0.17.52/acceptance/edit-batch-20261105/cap-mzsy-wide-m24/wide.png)画出树、火把与栅栏，m22同机位只有树影。未做：裁定2、3与scalarFrameQuote按资产（交第三轮）；根在m24的FPS对照因同机有子代理census在跑而推后。

bigmap-fps第三轮（合入f972228）：声明盒剔除提到采样前，屏外无RIBB普通实例不采样、不写逐实例digest（PRE2照常模拟）；无全局序列、无TRS关键帧、无相机依赖节点且世界矩阵逐位未变的实例复用上次正文时跳过根分解与相机上下文；scalarFrameQuote与nodeFrameQuote按资产报价一次。子代理与46d1e17交替：梦之神域默认FPS 3.1–3.6→3.9–4.4、广角3.0→3.7、size 2单笔2.2–3.1→1.7–2.2s，LostTemple默认25.6–25.9→29.8–30.5，峰值Private不升。PrepareScalar仍每帧对4.3万实例全量求值，交第四轮在app侧对静态未变实例整体跳过。
同批根探针：[LostTemple一笔cliffup后Undo](../tmp/edit-batch-20261105/accept/cliff-undo-lt-m19.json)（m19正式EXE）Dirty=false、点逐字节回原，保存的WrittenMembers仍为war3map.wpm，独立审计该成员字节与原图相同：存盘正确，写集报了未变化的成员，交brush-followup。
保存与笔画预算跟进（brush-followup，合入948e37b）：SaveAs序列化后丢弃与原包成员逐字节相同的写入，WrittenMembers不再报（cliff笔画Undo后的wpm、地面／崖表纯重映射的wpm同此），整图重排照写；brush.stroke每个stamp提交即登记待交Plan并计入地形实例预算，超预算整笔回到笔前。R8／R12失败是46a06e3引入活动笔画校验后测试夹具绕过唯一队列，已修测试。补交期渲染失败后recover报前缀不符未修：同文档recover依赖三checkpoint加至多4项的尾，长笔画放不下，要从暖根重建需新增渲染器能力，成本高；现状是作者终态完整、可保存后重开，重开后撤销历史不保留。948e37b正式EXE（m21）：[LostTemple一笔cliffup后Undo再保存](../tmp/edit-batch-20261105/accept/cliff-undo-lt-m21.json)WrittenMembers为空，独立审计零成员变化、文件字节数同原图；[梦之神域长拖](../tmp/edit-batch-20261105/accept/drag-stroke-mzsy-m21.json)8笔brush.stroke在新预算下全部成功（6.4–12.5s），16笔Undo全部回原，越界整笔回滚与MCP一次调用通过。

原图表的非常规行（palette-edge，合入a1aa741）：地面表里未知且无点引用的行（Nighthaven的CAc2）用stock0占位，不进材质全集、寻路规则与候选，只登记进崖Ground池与渲染池；被引用的未知ID仍拒绝打开。崖表里全0或未知且无引用的崖型ID借同表头首个有CliffTypes行的崖型字段（DustwallowKeys借CBde），不可选；被引用的未知非空ID仍报错。保存不改表头字节。依据是子代理在IDA查KKWE：CliffTypes查不到行时返回NULL，各使用方判空跳过，该格不画崖模型，原编辑器与游戏都接受这种文件；V3拓扑编译要求每个表头崖型字段齐全，所以借首个真实崖型，DustwallowKeys类型2的954点都在平地，原图画面不变。子代理自建EXE两图冷开拓扑完成，受影响点cliff与texture各一笔、Undo、保存冷开一致；根查看[DustwallowKeys类型2点cliffup前后截图](../bin/0.17.52/acceptance/edit-batch-20261105/palette-edge-fix/)，崖面与树随地形变化正常。未测：全0崖ID的special预热路径（两图都没有特殊摆放）。

整包测试（948e37b，`go test -count=1 -timeout 25m ./internal/...`，未设GPU变量）：[editdoc、render、sceneimport、war3/mdx四包共35个失败](../tmp/edit-batch-20261105/accept/test-census-948e37b-fails.txt)，其余20包ok。分为GPU测试变量未设时Fatal而不是Skip、钉死结构体字节数或冻结常数、有意产品改动后预期未更新三类，没有真实回归：PRE2 R58–R61首次失败在3213a43、R56在6ced782、RIBB R45／R47在1cf53d5，都是有意改动后的旧断言。test-green（合入eb84ed5）改写40个测试文件、整文件删除12个只钉旧快照的render测试；afb8277合入状态全量`go test ./internal/...` 23包ok零失败（`root-test-1334-all.log`）；后续51a26de仅补测直接受影响四包及选择并行／事件共享race（`root-test-os2*.log`），未重跑全量。

大水图整湖作者（water-history，合入90821a3）：不死武夫全图100737个水点高度-128，低于135水位松弛下限-64，岸格或水格任何一笔高度改动（含深浅水的plateau段）经松弛把整片湖床抬到-64，一笔实改约10万点；原拒绝是四处按整湖算：作者COW按每点8KiB（需826MB，上限192MB）、深浅水整湖高度块COW与寻路页预付（需153MB，上限64MB）、维护一笔重建全湖寻路超Doc信用、每次小额hold进宿主准入（一笔约10万次，碰上别处短暂持锁即“准入忙”）。改为递延作者统一每点1KiB（`DeferredChangeUpperBytes`），作者COW只计作者阶段真正复制的主显示块；水作者无特殊结构真变时不预付寻路页；维护寻路块用掉一半Doc信用后其余留到下一笔，可见区需整块重建的照旧当笔做完；历史增长按1MiB一档准入（一笔准入约10万次→约20次）；作者候选预扣、Doc工作区、历史工作区三处拒绝写明预算项、需求与余量。子代理自建EXE：不死武夫census 66次零拒绝零呈现失败，水／岸格高度与深浅水每笔9.7–20.9s，冷开第一笔岸格raise与水格shallow各改100933点，Undo、Redo逐点回原，Undo后约16s维护收敛Dirty=false；LostTemple 110次零拒绝，中位0.60s。135是调用方可选的编辑器设定：Open带`EditorProfileID: kkwe-water-limits-off`时，[90821a3正式EXE](../tmp/edit-batch-20261105/accept/water-off-buswf-off-m22.json)在同一岸格size 2 raise只改1点、shallow改13点，各1.4s，Undo 1.1s；默认`kkwe-water-limits-on`保持整湖抬升（与开135的KKWE一致）。未优化：开135时整湖笔画10–20s。90821a3正式EXE（m22）census：[不死武夫](../tmp/edit-gate-census-20261105/census-buswf-m22.json)66次 55 ok／11 noop、零拒绝零渲染失败、单进程，水／岸格高度与深浅水28笔中位16.9s、最慢30.0s（开135整湖抬升）；[梦之神域](../tmp/edit-gate-census-20261105/census-mzsy-m22.json)132次 104 ok／24 noop，仍有4次在笔画成功后的Undo遇“历史预算准入忙”（blight格texture、dry格raise与deep、water格raise之后），census重开4次，已由admission-wait修复（见下）。

地图同名成员与无引用行（archer-ramp，合入202a12f）：弓手大作战自带的`TerrainArt\Village\Village_Dirt.blp`（1048620B）正文是TGA 2.0（512×512、32位，无BLP1魔数），同名遮住客户端BLP1，按扩展名构造得NULL；引用它的Vdrt、cVc2只是完整材质目录的候选行（不在本图地面表），却让整份目录与拓扑准备失败。改为一行的全部候选都被构造头拒绝、且被拒文件来自地图时，该行不进完整目录（本图175／177行）；客户端自身缺文件、正文坏、读失败、预算拒绝仍原样失败。Nighthaven地面表含无引用未知行CAc2时，整表改写原样保留该行、不参与材质校验，其它行replace、remove可用，remove的Replacement须为真实材质；子代理Redo一次remove后保存只有w3e变化（881点下标前移），CAc2字节不变，新PID冷开一致。[202a12f正式EXE冷开](../tmp/edit-batch-20261105/accept/survey-edge-m23.json)弓手大作战、Nighthaven、DustwallowKeys、LostTemple TopologyPrepared均为true（与census及子代理开发EXE同时运行，冷开耗时偏高，不作耗时结论）。续做（合入608d801）：Master崖型行所需GroundTile／UpperTile不在完整材质目录时（CVdi需要被遮蔽的Vdrt），崖型候选标Selectable=false并写明原因，add与崖／水笔刷的表外自动追加（QuoteCliffPrefix）、replace（QuoteCliffRewrite，只核新换入的崖型）按ErrUnsupported拒绝。[3dc8e0e正式EXE](../tmp/edit-batch-20261105/accept/m24-accept.json)：36个候选只有CVdi不可选，原因“所需地表行Vdrt被地图同名成员遮蔽，不在完整目录”；add CVdi被拒，revision与Dirty不变。笔刷自动追加CVdi的拒绝未单独实测。

保存前补完寻路维护（water-save，合入bdfaaac）：寻路维护与save同在worker线程，save不能干等。90821a3正式EXE上不死武夫岸格一笔后立即save，写出的wpm与维护收敛后save差383232格，存完空闲后Dirty又变回真。改为save序列化前在worker内接手渲染线程每帧给出的维护机会，逐笔做到没有未处理的物理寻路块（`cliff.State.PathingPending()`），上限2分钟；渲染已阻断、超时或ctx结束时拒绝保存，作者状态不动。子代理自建EXE：同一笔后立即save，save内补做3笔维护（4.3s，save共6.2s），wpm与空闲后再save逐字节相同、全成员审计无差异；LostTemple干地一笔后普通保存新旧EXE全成员相同、只写w3e。已知限制：窗口最小化期间渲染线程不给维护机会，这时有未完成寻路维护的save等到2分钟上限后拒绝。根合入时`go test ./internal/app/`一次失败、随后三次全过，失败测试名未留下；再以`-count=6`跑六遍全过，未复现，不另派。[3dc8e0e正式EXE](../tmp/edit-batch-20261105/accept/m24-accept.json)：同一岸格一笔（10.3–11.9s，开135整湖抬升）后立即save 4.01s与维护收敛后save 0.31s，两副本SHA256相同、229个成员无差异，写集doo／w3e／wpm，存完空闲10s后Dirty与DerivedDirty都为false。

历史准入等待（admission-wait，合入05b08d1）：梦之神域census的准入忙全部是`admitHistory`里`c.mu.TryLock`与owner线程不足1ms的持锁相撞（诊断构建178次，lease、向量、prepare闸门都未命中）；原固定三次尝试，连撞三次即报给客户端。改为准入忙时宿主继续重试到`historyAdmissionWait`（5s，约为实测最长2.28s的两倍），超时仍返回原错误。子代理自建EXE：梦之神域census 132次单进程零准入忙（108 ok／24 noop），LostTemple 110次逐项与基线相同；根合入时app整包ok。续做（合入afb8277）：撞`c.mu`时在Doc锁内以TryLock有界短重试（5ms），不再丢弃整个作者尝试。锁序：owner在owner窗口外持`c.mu`不取Doc锁，Doc锁内等`c.mu`只会等到HTTP读。子代理梦之神域census两对交替：遇忙作业108／109→0／0，单笔中位2.34→2.13s、Undo 1.74→1.54s；LostTemple逐项不变。剩余：作者作业仍要等当前owner窗口结束才拿到历史租约（中位约200–250ms／作业）；历史准入随去内存预算删除（见下）。

常驻内存（mem-owner，合入a120c1b）：打开后20s稳态Private刷刷刷1161MB、DotA 641MB、LostTemple 604MB。最大所有者依次是Go GC余量（刷刷刷364MB，约等于存活堆，GOGC=100的正常余量）、NVIDIA驱动把显存计入Private的纹理与内部镜像（刷刷刷约240MB）、映像可写段（工具链FIPS DRBG 32MiB .bss与驱动dll约67MB）、Go存活堆里的模型BLP1正文与崖／地表准备结果。产品侧能安全削的只有surface计划区按需增长、纹理读取共用Doc缓存正文、来源登记复用，Private约降5–10MB。

根裁定：不改GOGC。实测GOGC=75／50时刷刷刷Private 1163→1074／990MB，但每20s GC CPU 4.5→6.2／9.4s、STW 0.4→0.5／0.9s，DotA、LostTemple同向；GC与编辑worker、owner帧争CPU，与“编辑性能不降、整体优秀而非极致”不符。场景颜色／深度目标改单份只省约17MB，约30个GPU测试以每flight一份为不变量，不做。Open时创建但未绘制纹理的懒创建（2.5–6MB）与Doc成员缓存（刷刷刷约14MB）收益小，暂不做；纹理RGBA8、逐资源VkDeviceMemory、staging等在Kaiju侧，不在本批范围。

本批实图发现、已派回的缺陷：
- 已修：map.resize／map.bounds的宿主首帧完成链只认open／recover，重排作业停在author_committed。加`bootstrapAction`后（合入a53f9dc），LostTemple实图通过：四边+32得224×224、对象世界坐标不变、不可撤销；改可玩区后可玩116×124、镜头x±6912；新区域可笔刷编辑；保存写集shd／w3e／w3i／wpm，512B前缀保全，新PID冷开一致；左-60其余-32缩小删DOO 870条、单位22条，写集加doo与Units.doo，冷开4447条；原图同值bounds为Noop不换文档。扩、改可玩区各约17s，与整图打开同量级。
- 已修：terrain.palette地面remove在LostTemple需前移约2.2万点下标，被作者期上界（每点8KiB）拒绝；整表纯下标改动改按1024B／点后（合入1a41430），9e3c379实图add、replace、remove（3.65s）通过，表外纹理笔刷自动追加Ldrg。
- 已修：terrain.palette崖表add实图冷开后直接提交即“历史预算准入忙”。worker先冻结历史准入、崖表准备后才取工作区信用，admit核对恒不符；改为取信用后再冻结（合入b697111），实图复验通过。
- 已修（合入f2ff43e，16237db正式EXE复验通过）：崖表replace（CLgr→CFgr）需追加新崖型的地面行Fgrs，原由维护display单独推进revision（一条命令6→8）、不进历史，作业以superseded结束，全部Undo后Fgrs留表尾；改为崖表作者在同一Plan内预先追加，崖表历史记前后地面表。子代理自建EXE实图单revision、Undo回原。
- 已修（合入ada08a7）：梦之神域等481²图冷开后TopologyPrepared=false，原因“崖坡预算前置拒绝：ramp-ground-decode-and-upload …需2778060，剩1400821”，崖、坡道、水笔刷不可用，见下文大图崖坡准备段落。
- 已修（合入202a12f）：[11张自定义图冷开普查](../tmp/edit-batch-20261105/accept/survey-custom-m17.json)（fdb8185，65²–321²，冷开3.2–13.3s）10张TopologyPrepared=true；弓手大作战1.5.11（193²）为false，原因“资源明确缺失：完整坡道材质TerrainArt\Village/Village_Dirt缺原可构造纹理”（`sceneimport/ramp_resources.go` `rampTextureWorkspace`的.tga／.blp都未取到可用纹理），后果同大图；bigmap-cliff合入后仍为false（m19复查），已转palette-edge，其合入时未处理，改由archer-ramp续做。同轮11张冷开首帧LastError都是“宿主未成功呈现此帧”，open-speed合入后已消除（e6c67cd普查）。
- 已修（合入a1aa741）：[按底图字符各取一张的冷开普查](../tmp/edit-batch-20261105/accept/survey-tilesets-m18.json)（e6c67cd，18种底图20张Blizzard图）18张正常；`(3)Nighthaven`打不开，“地表定义缺少CAc2”，该ID在地面表第8行但无点引用；`(10)DustwallowKeys`TopologyPrepared=false，崖表第3行为四个0字节、被954点引用。底图V的Human03、DeathRoad1.2、SunrockCove正常，弓手大作战的Village_Dirt问题只在该图。
- 已修（合入90821a3）：[不死武夫地形.基地census](../tmp/edit-gate-census-20261105/census-buswf-m18.json)（e6c67cd，321²，水96191格）在shore与water格上raise／lower／plateau／smooth／noise／shallow／deep全部失败（“历史预算准入忙”或“历史容量不足”），66次28次失败；同格texture与cliff正常，dry格全部正常。[冷开第一笔探针](../tmp/edit-batch-20261105/accept/hist-buswf-shore-m18.json)岸格size 2 raise即“历史容量不足”、HistoryBytes 0，是单笔报价随全图水域超限，不是累积。BUG开局（161²，水13239格）同类格全部正常。
- 已修（合入16237db）：重排改写`SetCameraBounds`时只把紧贴数字的负号算入字面量，DotA脚本写作`- 7552.0`，左右收4格后成了`- -7040.0`；改为逐参数解析，负号连同空格一起替换，子代理自建EXE复测得`- 7040.0`／`7040.0`、脚本字节数不变。
- 去内存预算（用户2026-11-06：内存不作预算限制，只做优化降低）：不因内存计量拒绝、阻塞或推迟打开、编辑、渲染；只为内存预算存在的计量、报价、准入、预扣与租约一并删除。保留原生格式或语义上限、截图保留数、按时间或工作量的分笔与解析器防坏文件的输入上限。删除后峰值Private明显上升的，作为优化目标，不改回限制。旧分工见[批次简报](../tmp/edit-batch-20261105/BRIEF-NO-MEMBUDGET.md)，四路实现及后续整湖修复已合入，最新结果见本页“去内存预算实施与集中验收”。实际资源存活、格式／尺寸、Doc／Native／发布身份仍保留；无准入消费者的残留统计与旧参数另列，不作为未完成的额度系统恢复。特殊历史缓存源审确认：每次stamp另建候选和父动作数组，计算bytes后不再追加同一节点，无需新增失效机制。根集中工具已在m27 LostTemple预演通过笔画5点、Undo／Redo／recover／保存冷开逐点一致，仅写w3e（[记录](../tmp/edit-batch-20261105/accept/nomem-harness-lt-m27.json)）；因并行编译只作工具正确性，不作性能结论。
- WE 1.27中文串表（`E:\xlik\vendor\WE\plugin\w3x2lni_zhCN_v2.7.3\data\zhCN-1.27.0\mpq\UI\WorldEditStrings.txt`）搜索只命中新建地图的“初始水位”和“强制水的高度限制”。2026-11-06更正：没有搜索命中不能证明KKWE不存在全图改水位入口，E06恢复为未证且本轮不扩实现，不重复串表搜索。编辑菜单的复制、粘贴、镜像与旋转选择对地形是否生效未测。
- region-sound（合入790331e）：此前刷刷刷区域副本的AmbientSound为w3s未定义的“V3静态环境音_保全”，KKWE生成引用后保存失败。现在冷读一次w3s版本1声音名，Add／Update实际改名仅接受空串或已定义完整名，旧区域未改值保全，w3s不写。[d5fad07自建EXE实图](../tmp/edit-batch-20261105/accept/region-sound-r0/http-r0.json)：刷刷刷无效Add／Update分别revision 1→1、2→2，合法空名及DotA已有名gg_snd_dominating可Add，保存都只写w3r，同EXE新PID冷开逐字段相同，LostTemple基本冷开正常。m27为根正式构建790331e，未替代分支实图来源。根KKWE已打开新刷刷刷副本，但Computer Use控件树和截图获取失败，未执行保存；[记录](../tmp/kkwe-readback/region-sound-r0/result.json)保留“保存未验”，本次没有完成G12保存复验。测试进程和测量锁已释放。
- 已修（合入10f2f2f、898799b）：[自定义图冷开普查第二批](../tmp/edit-batch-20261105/accept/survey-custom2-m23.json)（202a12f正式EXE，此前未普查的36张自定义图，65²–481²）31张TopologyPrepared=true，冷开1.6–27.8s。打不开的5张：DotA v6.77b AI与DotA v6.83d的doo头为7/11，按ROC每条42B算正好剩8B空special尾，是ROC条目布局只是子版本写成11，已由doo-roc11修复（合入898799b：主版本7接受子版本9与11、按ROC布局解析，写回原版本；子代理自建EXE两图编辑保存后doo头仍7/11、只有被移动的一条变化，special尾逐字节相同；war3mapUnits.doo仍只接受7/9与8/11，两图无该成员）；池塘之旅3代0.37自带的`TerrainArt\Cityscape\City_SquareTiles.blp`为235×256，宽高比不是整4／8列，`sceneimport/cliff_textures.go`的ground拒整图，已由archer-ramp再续修复（合入10f2f2f，与荒芜同规则：宽大于高为8列，否则4列；子代理自建EXE冷开TopologyPrepared=true，Ysqd格texture与cliff各一笔Undo逐点回原，根目检[Ysqd截图](../bin/0.17.52/acceptance/edit-batch-20261105/pond-fix4/pond-ysqd.png)石砖正常）；[898799b正式EXE冷开](../tmp/edit-batch-20261105/accept/survey-fixes-m25.json)池塘之旅（22.5s）、DotA v6.77b AI（5.3s）、DotA v6.83d（5.5s）、LostTemple（6.7s）TopologyPrepared都为true；BoW ORPG 1.32e与The Caribbean 1.45的w3i为版本31（1.32后格式），doo条目带skin字段（BoW每条54B），1.27客户端与KKWE都不读，不在范围。冷开最慢的是白晶王冠Ⅲ 27.8s、西方世界的劫难7 24.3s、斩妖司2 22.0s、orpg 21.8s，都在321²以上。冷能力清单日志的“支持地块／拒绝分类”是旧清单统计；已准备拓扑的图按拓扑策略放行（梦之神域、不死武夫census各类格零拒绝），不作缺陷。

### 普通DOO矩阵修复结果与边界

接纳合同：`ObjectFor`统一用于普通DOO冷建、热变换、历史及暖恢复；按Game实测及HiveWE生成T*S*R，保持原作者Scale／RuntimeAngle、EffectiveScale、声明盒、换轴、来源、时钟及保存字段。根限定CPU为`TestSceneImportPlacementScalesAlongWorldAxesAfterRotation`、`TestSceneImportCaseInsensitiveModelExtensionAndAxes`、`TestR2ControllerRecoveryRetainsAuthoritativeRuntimeAngle`、`TestPlacementAttributeBridge`、`TestStaticMapHostBridge`。来件已有独立旧源红／绿及两机位对照，保原来源采用，不重复构造旧EXE或完整矩阵；当前主线只补直接消费者与实际编辑闭环。不新建归档报告，原件在`tmp/doodad-world-order-main-20261105`，不跑整仓、race或独立GPU矩阵，不追原机逐像素。

用户来件已按[源审与验收摘要](../tmp/doodad-world-order-main-20261105/verification-summary-r0.json)接纳：ObjectFor原T*R*S改为T*S*R，只交换两个乘数。依据是已交work45附篇十6019同实例矩阵与HiveWE通用构造，非按贴图名、类型名或可见性门消黑；通用声明包围盒保持。根查看当前主线[原图机位](../bin/0.17.52/acceptance/doodad-world-order-main-r0/main-r105.png)及四实例远景，花园石墙和栏杆完整露出。实际HTTP临时交换6019的XY缩放后[黑矩形重现](../bin/0.17.52/acceptance/doodad-world-order-main-r0/swapped.png)，Undo与暂停时原图PNG逐字节相同；Redo及恢复原缩放后X加128的编辑、同Doc暖恢复均保完整新帧。直接证明冷建与热变换共用修正后的次序，不只沿用分支旧截图。

Save1副本只写DOO，独立审计642成员／6146条记录：仅6019原记录的X四字节按事前期望加128，原角度／缩放、Flags／Life、掉落／创建号、其它记录、特殊尾及512B前缀保全；同EXE新PID[冷开画面](../bin/0.17.52/acceptance/doodad-world-order-main-r0/cold-r105.png)与作者字段通过。原图只读，当前可见预览另开原图，正常FPS只记本次功能观察，不冒优化收益。原分支10父／6子及旧源两机位红绿对照未重跑，保原来源采用；当前主线五父／两子全部实际79624b9。

临时工具两次失败均保原件：停止脚本的Regex字面量展开导致解析失败，未执行Stop／删除；首个HTTP驱动将Angle的JSON float32短小数按float64直接比，未到编辑，修为位比较后新PID／新r1目录完成。未改expected或产品迁就工具。公共临时启动器只加可选`visible`参数，默认隐藏行为保持，通过CLI保留原图预览；Computer Use观察标题FPS成功，AX不可读，不扩GUI测试。

分支原件与产物已按[迁移映射](../tmp/doodad-world-order-main-20261105/adopted-evidence-move-r0.json)同盘移至主仓对应tmp／bin位置，不复制或改写原记录中的绝对来源；原381b6a6产品仍保该来源，当前79624b9另槽。根一次普通`git worktree remove`因含子模块被拒，目录和原分支保留，未强删或重试。三新GoWork及已停止会话base已清，当前PID214028与其base保留。未跑整仓、race／独立GPU矩阵、其它地图／全图库、原机／KKWE配对像素或单位物品矩阵扩展；完整项目目标仍未完成。

### 编辑R93结果与边界

经典W3R 5／7及W3C 0补完整编解码、稳定作者句柄、稀疏字段修改、分页、历史和保存检查点。HTTP／MCP同队列，地图镜头数据不移动当前视口；区域环境声音只保字段。根源审发现首次实现对经典非空尾部额外拒绝，已在验收前改为保留原尾并传回Build，未知版本／坏布局仍只关闭对应作者域，不阻断地图打开。全部新增和修复均由实施者完成，根集中源审／测试／串合／清理。

实际刷刷刷原图两静态成员均为8字节空表。MCP／HTTP两域增改删、分页、稳定身份／顺序的UndoRedo和同Scene真实完成新revision通过；暂停模型、固定视口／环境后，[纯元数据编辑PNG](../bin/0.17.52/acceptance/edit-regions-cameras/after.png)与编辑前字节相同。已有地图天气开关消费RLlr区域，开启时移动、清空、UndoRedo及暖恢复均有新帧与正确目录／开关状态；以存活粒子和呈现票据承证，不冒原机天气像素。未开启时不自动播放，不加声音、JASS或游戏模拟。根查看主链及[冷开PNG](../bin/0.17.52/acceptance/edit-regions-cameras/cold.png)，不将现有整体渲染问题算作本模块已修。

原图和独立移除W3R／W3C的实际派生副本分别Save1；独立审计逐字段核最终各一记录，业务写集分别为两成员修改／新增，原642／640成员的其余正文及512B前缀保全，生成元数据另列。两份副本均经同EXE新PID冷开，不依赖暖态作者数据。四次Open观察10.271–11.690s，主链作者命令到完成新帧0.591–1.159s；这批没有性能收益对照，正常FPS仍偏低，后续随功能处理，不据此扩大纯性能专项。

CPU按完整父计8父／13子：b4922f4首轮五父通过，旧MCP工具顺序与两处历史天气夹具路径使另三父失败；测试修正并将独立SLK／TGA输入裁剪到当前testdata后，仅在f085e64复验三失败完整父。产品正文未变，EXE及实图保b4922f4来源。首轮原始失败jsonl／日志保留；r1临时脚本曾误沿r0汇总／环境文件名，r1实际结果已移至独立槽，r0汇总按原jsonl重归纳，r0实际go env原件未保留，未伪造补写。详见[原件汇总](../tmp/edit-regions-cameras-20261105/verification-summary-r0.json)。不跑整仓、race／独立GPU矩阵、原机配对像素或KKWE用户端另存；完整编辑仍未完成。

### 编辑R92结果与边界

采用旧施工清单时曾将Life作者修改和跨0切换排入本轮。用户明确非游戏内预览／编辑后已从白名单、实现和验收移除；既有Life、静态死亡外观及原限制保持，不建设生命变化或死亡运行行为。当前只增加`Edit.Update`的Variation／Flags，Add省略字段仍取既有profile默认。Flags替换低三位并保原高位；当前寻路不按Flags切换，不能将字节保存称作新的可见／实心勾选语义。

两实施子任务十二Go已串合，新增三个父加三个直接旧父一次通过，全部实际965d9c7。实际刷刷刷原图6146条，MCP Add省略Flags／Life得到6／255；已准备APms/0换到/2后再将Flags置0，热编辑与历史均保同Scene，附近寻路编码不变。双Undo／Redo和暖恢复后属性正确，根查看[变体0](../bin/0.17.52/acceptance/edit-object-attributes/before.png)、[变体2](../bin/0.17.52/acceptance/edit-object-attributes/after.png)及[新PID冷开](../bin/0.17.52/acceptance/edit-object-attributes/cold.png)：高锥双蘑菇替换成三蘑菇，Life仍255。源内原记录用例另证0xe2高位保留、Life73及掉落／创建号／其它行保全。

Save副本独立审计642成员，业务正文仅DOO变化，原6146记录、特殊尾及512B前缀逐字节保全，新增最终条目变体2／Flags0／Life255；同EXE新PID冷开不先准备即可显示。变体／Flags命令到完成新帧观察0.687s／0.733s，Open暖主／冷副本观察9.895s／9.725s，单次正常FPS仅作功能可用性观察，不作优化收益对照。不跑整仓／race／独立GPU矩阵或其它地图性能对照，不据此声明全部静态编辑完成。原预览323024与暖主338776已严格Stop／Wait并清私有base，该轮结束时仅328380及base保留；后继轮次的当前进程只见顶部状态表。

### 编辑R91结果与来源

轻量目录保全部可解析基础／自定义定义和变体数量，不按tileset过滤，不预载全目录资源或常驻四张完整表。`profile.prepare`只在worker解析选型直接依赖，owner事务式追加模型／纹理／固定影子、profile寻路、FX与播放目录；保当前Scene、对象、时钟、历史与作者版本。源审修复同Doc恢复清单身份连续，避免恢复后下一次准备CAS失败；范围仍见[R90合同](R90-KKWE-EDIT-SCOPE.md#r91当前施工合同2026-11-05)。

实际刷刷刷原图6146条，HTTP／MCP同目录1005类型。事前选择未用APms/2，暖准备观察0.246s，恢复后另准备APms/1再放置/2；Add／Undo／Redo均有完成新帧，热作者不替换Scene。Save副本独立审计642成员，业务正文仅DOO变化、恰增一条至6147，旧记录／特殊尾／512B前缀保全；生成元数据另列。同EXE新PID冷开不先调用准备即可显示目标，根亲看[暖态PNG](../bin/0.17.52/acceptance/r91-object-prepare/main.png)与[冷开PNG](../bin/0.17.52/acceptance/r91-object-prepare/cold.png)，中心绿色蘑菇正常；不冒所有可选类型／FX的逐项GPU或原机像素。

CPU为8个完整父／15子分源并集，不是最终HEAD一次全跑。首轮三夹具分别缺Native运行根接纳、Add事件及shadow声明，修正后仅复验三失败完整父；原失败保留。首次构建因11月3日旧`r91-product-r0`目录拒覆盖，改用新`edit-object-product-r1`成功，旧槽不清。三夹具修复均不改变81b10bb产品输入，来源按Git diff携带；不跑整仓／race／独立GPU矩阵，也不将一次正常FPS观察写成优化收益。

### 已收口渲染参考裁定

根承担调查、资料裁定、文档及集中测试；最多三个GPT-6.1 Sol／max子代理仅在各自tmp worktree实施已确定的功能／修复。相同参考点沿本表处置，不反复重验。

| 已核项目 | 当前处置 |
|---|---|
| 无路径replaceable使模型整件未画 | 已补GEOS／PRE2／RIBB默认绑定；实际EEC2DCB6 DAar/0 FootSwitch.mdx现Ready／Editable，无Cliff0白替代或其它诊断，真实位移／Undo及新帧通过。采用[本地HiveWE表](../../HiveWE/src/file_formats/mdx/mdx.ixx)的11及31–37资源，31夏树为V3选择。 |
| 默认资源是否实际存在 | 根[只读读取](../tmp/render-replaceable-20261105/default-assets-r0.json)确认八种BLP在当前客户端存在，Cliff0为90,592B；TGA候选明确缺失，继续原TGA／BLP顺序，不把默认绑定实现冒成虚构资源。 |
| 实际矿洞静态模型NaN轴心 | [五源结构](../tmp/render-gap-audit-20261105/pivt-sources-r0.json)：各一Bone，flags=0x80000000、无TRS，无FX／EVTS，几何正文存在。已实施并验收限定静态Game GEOS冷边界兼容，保有限分量、不改原包；不推成所有非有限源都可放行。 |
| 已处理诊断与编辑资格 | 声音未播放、法线重建、静态轴心修复、TextureID／纹理白替代均已有实际处理，不等于缺消费者；保诊断与其它Ready／路径门，真实未支持组件／子资源仍阻断。不得用Unsupported条数替代消费者资格。 |
| PREM自身视觉回调 | work45附篇十二D-7明确出生路径未注册回调，当前premModels及运行过滤一致。撤下“未自动注册即漏画”的必修前提；保R95已接入的GEOS／PRE2／RIBB／ATCH／嵌套PREM／LITE，不凭旧待办加画。 |
| work72 R-10多水型 | 当前sceneimport仍只准备一种水定义；首型水皮／范围是潜伏扩展边界，非现有实际地图漏画证据，本批不扩多水型输入。 |
| 当前原图ImpaleTargetDust EVTS源0 SPNxCLID | 更正前提：原图D03I在46233触发CLID；stock模型Birth[45267,48267]同键又指回自身。采用完整非循环链能力，真实循环边具名，不把这一条称作普通漏资源或强制无限展开。 |
| 当前D03M／D043／D07C／D07Q／YI00五类声音诊断 | 声音不是视觉缺口，也不需要阻挡DOO编辑。保SNDS结构坏读拒绝与声音未播放说明；其它真实未支持消费者仍阻断。 |
| 桥面承载 | 未证的取高问题，不据旧待办增加桥网格取高。模型已有绘制，完整拾取／承载策略在编辑阶段按实际需求核定。 |
| work45附篇十二B-2，岸线干角alpha | 采用。只将深度alpha调制限于waterAlpha且wet的角点；干角顶点alpha=1、图像自身tint照常相乘。 |
| 同篇B-3，全干cell与原生双影 | 保留已有V3跳过全干cell政策；不为1:1补画陆地第二重影。 |
| 同篇B-1／D-4，PREM随机流与挑序边缘 | 记录为已知原生差异，当前不实施原生RNG复刻；整体视觉与功能覆盖优先，必要时采用Go实现。 |
| 同篇A-1，D041声明盒 | 采用Radius在先、Min/Max正序及原机也画黑面的更正；撤回“原生必剔除所以V3必须消黑”的必修前提，通用包围盒保留。黑矩形实因摆放世界矩阵缩放次序，已按T*S*R修正，见[D-01](RENDER-BEHAVIOR.md#普通摆放世界矩阵次序)。 |
| work79全流程及work68／work72 | 作为可视种类、数据链和优化线索，不把原循环／堆／精度／游戏模拟的全复刻作为施工门。已完成类型不重列缺失。 |
| R117后的冷Y复用／同View资格复用候选 | 尚未实施；不启动专门性能施工，后续相关渲染或编辑功能触及时再按当时热点判断。 |

本批按[整批范围](../tmp/render-replaceable-20261105/approval-r0.json)集中五个完整父：两新TestSceneImportReplaceableTextureDefaults、TestSceneImportFXReplaceableTextureDefaults，以及直接旧TestR3SceneImportFormatPriorityAndCorruptReadStayDistinct、TestR13PureEffectsEmitterTexturesRuntimeSourceAndMeshReplacement、TestR16SceneImportRibbonLayersReplacementMipsAndSourceIdentity。仅sceneimport一包，源内彩色TGA验证真实默认绑定、原覆盖／队色、sampler与own／TEXS／层身份，未知空绑定白替代／诊断／无路径I/O；不以映射镜像或旧归档正文作预期。实际EEC2DCB6与刷刷刷兼容为主，不扩整仓／race／GPU矩阵／保存冷开，原图Save0。

默认纹理实际结果：EEC2DCB6原包256,766,598B、15914摆放／376条profile，加载观察12.631s，全部profile Ready／Editable。DAar slot203从x=5120移至5152后Undo完整恢复，revision及完成新帧递增；所取FootSwitch机位PNG由根查看。刷刷刷加载观察11.353s、6146摆放／296条profile兼容，第二PNG由根查看。当时预览336560已在本轮精确Stop／Wait并清私有base，现预览只见顶部；旧122556和313900原停止结果保持。此为限定通过，不冒全图库或所有新FX默认纹理的独立GPU像素验证。

### 编辑阶段参考与采用边界

用户已确认收口当前默认纹理后进入完整编辑；渲染兼容保具名限制，按编辑用例决定优先级，不统一阻断阶段切换。性能继续伴随功能，HTTP／MCP仍为编辑和验收入口。

根已读取[work80全流程](../../../war3dll/work80_kkwe_terrain_edit_flow/docs/01-KKWE地形编辑全流程.md)的编辑数据、写入／派生、对象、历史、保存、提速与边界部分，以及[从头核查](../../../war3dll/work80_kkwe_terrain_edit_flow/docs/02-IDA从头核查-2026-11-05.md)、[work43覆盖矩阵](../../../war3dll/work43_v3_kkwe_readiness/docs/00-KKWE需求与覆盖矩阵.md)，并接续[R90既定编辑范围](R90-KKWE-EDIT-SCOPE.md)。采用W3E作者字段与7B重组、局部派生、对象生命周期、历史及保存后冷开要求；不复制KKWE全成员重写／替换原图、N+2组／取消不回滚或原GPU后端。work80勘误按02优先：24B全记录排序、smooth float表、O(M)条件执行与29成员表只用于所涉语义；不因此重验无关渲染。现有事务／稳定句柄／局部patch／未改成员保全保持，旧统计与未决原机端点不当共同前置。

## 本次维护更正记录

2026-11-05：按用户要求核对过期的完成／待办描述，修正README与D-01将R45、R74、附件、PREM、局部灯及对象影子仍列待实施的措辞，并在本页集中对照加载／帧率候选的既有实现和剩余范围。依据各已封验收、当前源码与R112实际集成／验证原件；仅说明维护，不改产品合同、历史报告／已封计划、构建来源或像素预期，不运行产品或测试，不将R112实现与局部检查写成整体收益通过。

2026-10-27：原规则把“提交前无未提交改动”与保留既有改动并列、同因失败默认归责harness、将假设排除出一切计划，并未区分多人产品轮次与纯评审／文档维护；六份现行入口还重复首CPU前旧状态。现改为暂存白名单与保存完整性检查、先定位失败责任层、允许具名调查／验证假设，并集中到顶部唯一状态表；多人产品分工与R25原批准范围保持。依据为用户本次授权、[本次范围原件](../tmp/rules-review-20261027-09a921d2/scope.json)、现有规则／脚本源码及上表验证回执。既有两文档修改已作为基础保留，六测试修复不入维护提交。

受影响文件仅为`AGENTS.md`、`README.md`、`docs/CONSTRUCTION-PLAN.md`、`docs/INTERFACES.md`、`docs/PROTOCOL-AND-EVIDENCE.md`、`docs/RENDER-BEHAVIOR.md`、`docs/EDIT-SAVE-DEPENDENCIES.md`、`docs/R25-COMPOSITE-BRUSH-PLAN.md`。本次验证范围仅文档静态核对：检查规则一致性、状态原件关键字段、入口／链接与白名单及受保护改动；实际结果由维护提交说明记录，不预填通过数字，不产生产品验收结论。

## 已验范围沿用说明

2026-10-27：[R24／0.17.4历史容量补全](ACCEPTANCE-0.17.4.md)完成限定验收，[25件实现计划](R24-HISTORY-BUDGET-PLAN.md)的限定门全部通过。固定10旧＋5新＝15主／3包，CPU按11＋3＋1逐主重置归并15主63子，race首次15主63子；真实HTTP完整四阶段289×7B和四完成新帧通过，Save0／PNG0／冷重开0。parser／类型、实际构建及严格Stop已核，修复与限定验收由根保存第二检查点；不冒完整1:1或物理内存峰值。

R24只补history真实存储／End lease／纯值policy／owner窗口，不包含Composite。560480用户报告已交，A限定源审已封；marker外扩重同步、0008独立tile-byte消费者、NOTR descriptor／tile rawcode和F0 writer证据分域已入当前事实，不再列等待用户报告。R25按已交27／n4及28／n5接续限定模块，R21已验保持。

旧qualified普通DOO必然nilPlan而必须另修bridge／tail／恢复的前提，已由[根源码复核](../tmp/r24-history-budget-root/coordination-r0/doo-noplan-premise-review-r15.json)及[A审计](../tmp/r25-doo-qualified-a-r0/ready.json)撤回：正式load绑定runtime，DOO真实作者变化已有StampOnly。早期Growth还无Plan不能推最终缺Plan；当前只保“R24未额外验qualified成功尾／呈现／恢复”的范围，不据此自动安排独立必修或新增用户取证。

2026-10-27：前版有限已验[R21／0.17.3](ACCEPTANCE-0.17.3.md)，本模块不再列待办。[计划](R21-NATIVE-PATHING-PLAN.md)的31路径实现不变；后置报告及[补授既有intake纠错](../tmp/r21-native-pathing-root/coordination-r0/docs-evidence-addendum-r1.json)累计33件，新增范围仅文档；直接29主＝24旧（含3更名）＋5新，六包类型、CPU28＋1归并29主64子、首次race29主64子和真实HTTP／恢复／一图／Save1／新PID冷读通过。0100／同步selector1反馈／low6／逐call键与预算已闭有限合同；FullBuild全WORD清0及原顺序保留，global820000／this524／其它writer等仍UNKNOWN，完整目标继续active。

R22阶段仅做[交付证据纠错](R22-KKWE-DELIVERED-EVIDENCE.md)：work37／25、24§7和work50既有样本已收到，不再将KKWE实际139／141或所有同帧数据笼统列为待取证。该阶段没有生产／测试／版本／GUI施工，528F30组合形成时仅候选；其case6现由R25限定实施。R22的0.17.3／9a7c919及实际EXE来源保形成时事实，完整目标active。

2026-10-27前版已验[R18 C-1／0.17.2](ACCEPTANCE-0.17.2.md)：25路径实现V3正向高度保暖WPM兼容策略，几何／PN／bounds继续更新。类型四包及维修两包、CPU按27＋2归并29主45子、race首次29主45子、四图HTTP／两Save／新PID冷读均通过。[R19事实纠错](R19-CALLBACK-DOMAIN-REVIEW.md)撤回“原history同步terrain layer0而V3延M”的已证差异及即时层0方案；54A650直接对象域不证明地形层0策略，完整副作用仍UNKNOWN。该候选已移出当前待办，未立产品实施；完整目标继续进行。

既有规则附带汇编可按用户许可按需只读复核，非每条规则强制重证；R18形成时实际范围为根／A[回放入口r1](../tmp/r18-current-audit/root-coordination/session-r0/attached-history-review-r1.json)，其原层0解释现由[R19消费者补充](R19-CALLBACK-DOMAIN-REVIEW.md)纠正。原软件一手新采、取消的预检不恢复。B-1仅Game普通loader与KKWE／专用factory分域审计，未实施，不增加用户取证清单。

已收到用户指向的work37／21及直接引用已封文字，状态枚举、刚性蒙皮／FVF、DNC／水色链、Game帧尾和雾分域等静态结论已[入账](R17-EXISTING-EVIDENCE-INTAKE.md)，不再广泛请求重推。A-1据已封规则和维修前V3源审完成地表tag分档／分组修复，[0.17.1有限验收](ACCEPTANCE-0.17.1.md)已通过：CPU／race各8主16子、120×64单scene单copy Vulkan五点、HTTP单stamp＋Undo两新帧，Save0。后续KKWE实测已按[R22](R22-KKWE-DELIVERED-EVIDENCE.md)入账；剩余只保资源到draw、真实顶点／索引、FX完整历史及可区分lit灯域等未覆盖项；不把这些缺口写成全局blocked，也不把静态语义或本批通过写成原机配对像素已验。

现行证据分工统一见[AGENTS规则](../AGENTS.md#证据与历史)。 首批所需内容见[原机数据需求](NATIVE-EVIDENCE-REQUEST-R17.md)。[用户撤销记录](../tmp/r17-20261026/root-coordination/session-r0/user-cancellation-r0.json)已撤下原证／隔离／自建D3D8／driver预检施工；旧tmp/bin计划和四个部分源保留为历史，不再作为当前待办或自动恢复授权。总产品目标与R16成果保留，没有将整个目标置为暂停或完成。

前版2026-10-26已验[0.17.1／R17 A-1](ACCEPTANCE-0.17.1.md)，计划见[R17 A-1](R17-A1-PLAN.md)。前版[0.17.0／R16有限闭环](ACCEPTANCE-0.17.0.md)及以下R16记录沿用其形成时范围和来源，本批未重跑R16；完成记录见[R16](R16-RIBB-PLAN.md)。A／B／C开发owner均为GPT-6.1 Sol／max，根负责协调、源审、集中验收和串行Git，不派生孙代理。

根[原五包类型](../tmp/r16-resume-20261026/root-coordination/typecheck-session-r1/summary.json)和[补充两包类型](../tmp/r16-resume-20261026/root-coordination/material-types-session-r1/summary.json)通过；补充两包是原集合的受影响子集。[CPU／race最终归并](../tmp/r16-resume-20261026/root-coordination/session-r1/cpu-race-final-union-r1.json)各100主／140子全部最新pass、0skip、无DATA RACE，来源保持；按主Run重置旧子项后分批归并，不是重新一次全跑100或整仓测试。100主＝29新／71直接旧，原98加已有R6Cliff和FrozenPacket主，新增主声明0。

[唯一GPU r5](../tmp/r16-resume-20261026/root-coordination/gpu-session-r5/summary.json)ready=true、exit0，1主pass／0fail／0skip、sourcePreserved=true；使用事前[input-freeze-r4](../tmp/r16-resume-20261026/root-coordination/session-r1/input-freeze-r4.json)的46模型／280控点／12组／182 FacingReferences，实际5copy＋N00旧nocapture包提交，G00–G04五图均由根逐张查看。仅两个背景控点XY调整，46源及全部物理槽／面参考保持；50个背景点均经独立闭面排除和至少2.5px边距核对，详见正式报告。

[HTTP主r2](../tmp/r16-resume-20261026/root-coordination/http-main-session-r2/result.json)PID206760完成初始8种profile全Ready／Editable（含R005）、14作者动作、7PNG、memo／CAS／暖恢复／跨Doc和Save1；[同EXE真正新PID冷开r3](../tmp/r16-resume-20261026/root-coordination/http-reopen-session-r3/result.json)PID208248完成最终9条ordinary／7种、1PNG和Save0。8张图均1280×780且根逐张查看；原包和主／冷audit-save均通过。全部自启PID已严格身份受控停止，不冒正常GUI Close／device-loss。

唯一Save逻辑Written为DOO／WPM，独立ByteChanged仅DOO；W3E完整7B恢复且未写，WPM正文原样但逻辑重写，DOO9条、普通字段／特殊尾／512B前缀／其它成员保真。R004已由冻结remove删除，最终冷目录必需7种；旧reopen错误要求8种的失败原件保留，c-http-r3只改两方法按initialProjection／finalProjection取事前必需集，R005仍实际Ready。attributes已写checksum仅消费布局，不声称独立有效性。

## 当前基线

R25来源与执行状态只维护在[顶部状态表](#当前状态)。下列保留既有版本的真实构建来源，测试修复或文档维护提交不能替换这些历史来源。

R24计划＋完整实现检查点为46a06e35f833a69042fd09fd98c016de9ff1bedf。[实际产品构建](../tmp/r24-history-budget-root/product-build-session-r0/build-result.json)来自该提交加当时internal/app/history_budget_test.go、internal/editdoc/history_budget_test.go与scripts/build.ps1三项dirty；EXE20583424B／mtime UTC ticks639286736684159850，CLI／PE／RC／应用0.17.4，AMD64，2105项实际选源前后保持。真实go-work在全新bin验收槽且requested=actual；后续维护提交不替换实际构建来源，详见[0.17.4报告](ACCEPTANCE-0.17.4.md)。

前版R21实现检查点600e82aa9ff80e2730f0750d96700854203c961a；[实际产品构建](../tmp/r21-native-pathing-root/product-build-r0/build-result.json)为该提交加构建时唯一native_pathing_schedule_test.go dirty，EXE20417024B／mtime UTC ticks639286522964669187，CLI／PE0.17.3，2103选源路径／大小／mtime保持；原结果保[0.17.3报告](ACCEPTANCE-0.17.3.md)。

前版[R18验收形成时实际构建](../tmp/r18-c1-root/product-build-r0/build-result.json)来源为`ef07aecbb5a4033073de44c6dae0d70ec1d76a2d`加当时三项dirty：PROTOCOL维护、app地形桥测试、editdoc高度合同测试。EXE20402176B、mtime UTC ticks639286338265074196、CLI／PE0.17.2。[R18最终复核](../tmp/r18-c1-root/coordination-r0/final-verification-r0.json)记录当时2103项生产选源及冻结数据／工具路径、大小、mtime保持。R19仅另修topology.go一行说明性注释，该文件大小／mtime随之变化；旧EXE不重建，不能将当时元信息保持扩写成当前仍全保持，静态证据见[R19纠错报告](R19-CALLBACK-DOMAIN-REVIEW.md)。不计算文件hash，不拿后续纠错提交冒构建来源。前版A-1的干净e7ad497／20401152B来源保[0.17.1报告](ACCEPTANCE-0.17.1.md)。

前版R16的[build-session-r2](../tmp/r16-resume-20261026/root-coordination/product-build-session-r2/build-result.json)已测EXE为20401152B、版本0.17.0，实际来源为`a75852e98c10deb784f0475536c6a8ef17c75738`加构建时已录18项dirty；首实现提交为`6f0da4d2772c2c69b22be20869a9413f49634c84`。其[最终生产选源核对](../tmp/r16-resume-20261026/root-coordination/session-r1/final-product-input-review-r1.json)保原形成时2103项事实，不计算文件hash，不以本轮来源追改。

前版R16原102加两份授权直接旧测试共104必需路径＝A26／B29／C49，B4条件未启用；100主＝29新／71直接旧，没有新增主声明。R16修复与验收检查点已保存为`105c6faed3b1e9d5b75cbf584f8e84bfcadea744`；其已测EXE仍以R16真实构建来源为准。

历史R15特殊地形热作者及更早已验域保各版报告，[0.16.0](ACCEPTANCE-0.16.0.md)为R16前版。[停工交接](HANDOFF-2026-10-26-R16.md)只记录形成时现场；R16接续基线为[HEAD a75852e／启动10dirty](../tmp/r16-resume-20261026/root-coordination/session-r1/initial.json)，前版A-1起点为f50b238、实施与实际构建检查点为e7ad497；本批C-1起点5515efa、计划＋实现检查点ef07aec。

当前以已有渲染覆盖进入完整编辑，渲染为待编辑对象及结果观察提供支持。单位／物品、PREM、附件、视觉事件、局部灯及固定type0影子已有消费者；生成子源／纯provider／ownFX、非循环多层SPN、静态坏轴心兼容及默认替换纹理已补，不按旧整类缺失重开。动态投影、桥面承载、自动日时及其它具名兼容仍保留限制，按编辑实际需要处理；罕见兼容、全图库巡检、轻微视觉偏差排后，不再统一挡在编辑前。整体功能仍未完成，地形编辑及验收继续HTTP／MCP。

## 阶段施工与提交节奏

下列为产品开发节奏，root／A／B／C称谓仅用于已明确启用或沿用的多人轮次；单代理按AGENTS承担所需职责，纯评审／独立授权的文档维护只做适用步骤。

1. 消费用户交付的原机证据与既有已封事实，核对V3当前源码、直接依赖与资源，列明缺证和受影响范围；不自行恢复原软件一手调研或造相关预检工具。
2. 落盘阶段计划，冻结来源、字段/运算、作者与运行态、跨 owner 接口、路径白名单和改动到验证映射，由根审定后整批实施。
3. owner 完成本批全部源码、合同、资源/宿主接线及适用语法/格式静态核；根审源并把计划与完整实现保存为第一提交，明确功能尚待集中验收，计划不单独提交。
4. 根集中执行直接相关CPU/race、必要GPU、HTTP/MCP新帧、保存审计与重开；收齐失败后由各owner完整修复、再集中直接复验。修复与验收完成后保存第二提交，不穿插无关全量套件。
5. 产品维护说明随相应实现／验收检查点提交；用户单独授权的纯文档维护可在适用静态核对后独立保存维护检查点，并记录更正及受影响清单。提交者核准暂存白名单、保既有无关改动，提交后核本任务应保存内容无遗漏；多人产品轮次由根串行Git，不push／tag、不改写历史或覆盖封存产物。此前已封存阶段保原形成时节奏。

R16及其后证据入账维护的检查点保留。A-1计划＋实现检查点e7ad497与修复＋验收检查点5515efa已保存，[0.17.1正式报告](ACCEPTANCE-0.17.1.md)保形成时有限证据。C-1计划＋实现检查点ef07aec、修复＋验收检查点e4e8dad已保存，[0.17.2有限兼容行为验收](ACCEPTANCE-0.17.2.md)实际结果保留；R19事实纠错与静态验收已保存为977dbb7；R21计划＋完整实现600e82a及修复＋限定验收9a7c919已保存；R24计划＋完整实现46a06e3和修复＋限定验收db53f16已分开保存。R25检查点进度见[唯一状态表](#当前状态)，不预填未来SHA、不恢复取消的预检。历史R14的分批72主与原关闭限制仍见[0.15报告](ACCEPTANCE-0.15.0.md)，不以当前来源追改。

## 所有权与跨层闭包

| owner | 完整职责 |
|---|---|
| A | 原生数学与纯核、editdoc 作者/历史/保存/派生计划、observe HTTP/MCP；受信规则和完整 before/after 的预提交检查 |
| B | 渲染资源、局部 Apply、调度/旧 flight/恢复、真实帧身份与必要 GPU 合同；构建及版本 PE 接线 |
| C | 冷资源及来源、能力清单、app 单一队列/桥接/生命周期、宿主、版本常量与现行文档 |
| 根 `/root` | 调研、范围／接口裁定、计划及文档维护、源审、集中验收、串行Git与清理；不代写产品功能 |

R25三个开发owner的GPT-6.1 Sol／max配置只适用于该轮；R26由A／B使用GPT-6.1 Sol／max、C使用GPT-6.1 Terra／max，均不派生代理。上表适用于明确启用或沿用的多人产品轮次；未启用时单代理承担所需职责，不默认派生代理，纯评审／文档维护按[AGENTS](../AGENTS.md#目标与分工)执行。每阶段仍需实际白名单，跨界实现归类型owner；历史交付来源不追改。文件漂移用Git与大小／mtime，禁止文件hash比较；产品运行Identity和协议摘要保原语义。

完整模块必须闭合“资源与有效输入 → 作者事务 → 全部直接派生 → 局部渲染 → 历史/恢复 → 写集/独立审计/冷开”。作者已提交后渲染失败保作者；缺少必需消费者时在提交前明确拒绝，不用静态替身或删效果冒模块完成。

## 尚未完成的路线

下列是当前缺口，不是对既有能力的重置；推进顺序依[唯一状态表](#当前状态)与[目标规则](../AGENTS.md#目标与分工)，各域内部仍按完整直接依赖核定，不机械沿用旧版本计划。

| 范围 | 当前边界与实施门 |
|---|---|
| 对象作者属性 | 目录、未用TypeID／Variation暖准备与Add，以及Update变体／Flags低三位已按限定验收接入，不再重做。Life仅原值保全，不列新的作者修改目标；其它静态属性按真实需求核定，已有增删移旋缩保持 |
| 区域／镜头与限定单位放置 | 沿R90既定范围核定w3r／w3c作者链、单位／物品落地放置与Units.doo保全writer；单位放置不扩物编属性／库存等编辑。尺寸／边界等跨成员操作后置核定，渲染显示验收不冒这些作者已完成 |
| 其余地形工具与组合 | R25限定528F30 case6的已冻组合、M热尾及Mode1正常空rules域，执行状态见[唯一状态表](#当前状态)；其余未覆盖分支按真实依赖另核。已有含Noise的五种高度工具、干陆层级、荒芜和旧坡道不重复列为未实现 |
| 未覆盖的水与地形组合 | 深浅水、普通cliff完整水尾、CliffID追加与首型激活已在0.15受支持域通过；其余组合、运行形变、Native未知heap域仍未完成。原盘保全不能补运行未知，不把18行Sha误作同时多类型要求 |
| 未覆盖的特殊组合 | category-C热作者的完整直接链已在[0.16](ACCEPTANCE-0.16.0.md)受支持域通过；未覆盖组合仍需按真实依赖另核。特殊尾不新增普通Angle/Scale/Z，方向由显式TargetTypeID表达 |
| 拾取与未闭空间操作 | 桥模型已有绘制；普通category-B walkable桥top取高尚无实际差异证据，不列当前渲染必修。完整拾取留编辑阶段按需求核定；Center导入／非对齐映射已有，未闭special全表格偏移父流程不据此造地图平移API |
| 模型与完整场景 | 主网格／PRE2／RIBB、PREM／附件树、视觉EVTS及纯LIGHT／EVTS provider已有；非循环多层SPN及限定静态GEOS坏轴心兼容已完成限定验收，真实循环边具名保有效兄弟。剩余按具名资源／factory与实际输入核定；PREM不注册回调有交付依据，不把预置死亡或三条YTlb／Life0推成整类漏画，不要求完整游戏状态机 |
| 环境与显示 | 天空、天气／雾／显式DNC、模型与FX局部灯、地表族／水／静动态UBR受光及R78／R89单位／物品／建筑type0影子已有，不列整类待补。[R106](ACCEPTANCE-R106-TERRAIN-LIGHT-CELL.md)已接纳chunk族1024格首query复用；原生完整共享灯域／M39、自动脚本／日时producer、动态投影与运行形变仍分域；显式影子烘焙已由编辑R100 `shadow.bake`承担。PathModel／CTerrainBounds等KKWE辅助层按[R85b](R85b-PASS-CENSUS-PLAN.md)不列Game渲染必补项 |
| 视觉参考 | 既有静态协议已[入账](R17-EXISTING-EVIDENCE-INTAKE.md)，Game／KKWE只按相关显示上下文使用。舍弃逐帧1:1、现场FP／CRT／locale复刻及全量原生oracle目标；只有影响功能或明显视觉问题的具体缺项才补证，取消的原证工具不恢复 |

单位／物品只读显示按R75完成的限定闭环，不证明R90约定的地面放置作者已实现；该放置范围不含物编属性或整游戏UI／脚本模拟。R75实际item绘制仍由受控GPU承证。已有GUI保留，地形作者与验收走HTTP／MCP；取消的新GUI编辑要求不恢复。0.4 GUI动作内seek未验成按历史报告保留。

## 性能候选与现有实现对照

本节对照[优化候选原件](../tmp/V3-PERF-MEM-LOAD-OPTIMIZATION-PLAN-20261103.md)及用户交付的[work68建议](../../../war3dll/work68_render_resource_execution/docs/war3现代化优化.md)，只记已落实部分与尚未覆盖范围；当轮实施／验证仍只见[顶部状态](#当前状态)。参考文档的收益估算不是V3实测，单项已有实现不代表整类完成，未实施候选也不自动成为产品必修或获准施工。

| 对应候选 | 已落实部分与依据 | 剩余范围 |
|---|---|---|
| O01／M01／E06 性能度量 | [R111](ACCEPTANCE-R111-RENDER-FPS.md)真实Present累计／FPS与GUI已验；已有自然内存、分配及局部编辑观察 | 稳定尾延迟、完整内存归属及广泛编辑无退化尚未证明；Token／pose不冒FPS |
| L02 地形／寻路去重 | [R86af](ACCEPTANCE-R86af-PATHING-FLAGS-REUSE.md)同次flags输入复用已验 | 冷建与维护跨阶段合并、有界并行仍需另核 |
| L03／L05 计量复用 | [R86ad](ACCEPTANCE-R86ad-COLD-CREDIT-REUSE.md)冷信用数值基数复用、[R110](ACCEPTANCE-R110-PRE2-GROWTH-SCALAR.md)Node计量减少重复去重；定义RetainedBytes已有缓存 | 编译期反射遍历、全面增量账本未替换，不重复建设已有结果缓存 |
| L01／L04／L07 编译与解码 | 普通Game聚合已单次parse；资源已按唯一源共享 | importer／纹理有界多核并行、Legacy多消费者合并parse未整体实现；多代理开发不等于运行时加载并行 |
| L08／L09／M02 资源复用 | [R86q](ACCEPTANCE-R86q-LOAD-CACHE.md)单次Prepare成功请求缓存、[R86x](ACCEPTANCE-R86x-COLD-SOURCE-SHARING.md)冻结几何共享与地表紧凑编码已有 | 全局跨Open缓存、MPQ并发／预取及进一步重复解析削减未整体实施 |
| L06／M05 首用与纹理 | 模型／部分地表首用登记、编码保留及[R86ae](ACCEPTANCE-R86ae-MODEL-JPEG-VALIDATION.md)经济JPEG冷验证已有 | 完整异步流式／后台编译预热、GPU BC块压缩直传未实现；CPU编码保留不等GPU压缩 |
| L11／L12 加载与初始化 | [R86ac](ACCEPTANCE-R86ac-LOAD-DRAW-IDLE.md)加载期旧图停包及[R86au](ACCEPTANCE-R86au-SCENE-ONLY.md)冗余legacy初始化削减已验 | 原生库／I/O剩余重复成本按新热点另核，不重报已完成项 |
| F01／F02 数学与摘要 | [R86l](R86l-STEADY-PREVIEW-PLAN.md)局部显示数学／摘要批量写入、[R86ap](ACCEPTANCE-R86ap-RENDER-PERF.md)排序／矩阵编码及[R104](ACCEPTANCE-R104-FRAME-WORKSPACE.md)临时大数削减已有 | 只查剩余热点；未整体改变状态演化、RNG或摘要消费者 |
| F03／F05／M06 缓冲与分配 | [R104](ACCEPTANCE-R104-FRAME-WORKSPACE.md)、[R107](ACCEPTANCE-R107-PRE2-FRAME-STORAGE.md)、[R110](ACCEPTANCE-R110-PRE2-GROWTH-SCALAR.md)工作区、整帧存储与容量增长已验；pipeline／binding已有缓存 | FW几何复制／上传继续由R112范围推进；分配下降不能换算为同幅FPS收益 |
| F04／F09 合批与提交 | 已有几何合页、共享静态几何及shader矩阵变换；R112映射流的当轮结论只见顶部 | 普通模型硬件实例化、地形纹理数组／大规模合批、全面提交削减未实现；合页不等一次Draw |
| F06／F07 不变量与快照 | 既有快照缓存、[R86as／at](ACCEPTANCE-R86as-RENDER-PERF.md)发布／只读借用及[R86ax](ACCEPTANCE-R86ax-STATIC-NODE.md)静态节点正文共享已有 | atlas／stage专项细化与动态miss削减待热点支持，不列整个快照复用为从零待建 |
| F10／空间活跃集 | GEOS末端视锥提交、[R109](ACCEPTANCE-R109-DOODAD-DECLARED-VISIBILITY.md)普通DOO声明门及[R106](ACCEPTANCE-R106-TERRAIN-LIGHT-CELL.md)局部灯格首query复用已有 | 采样前完整空间筛选、粒子／天气／贴花活跃集与紧凑SoA池未整体实现；现有晚剔除不等省去全部准备成本 |
| F08／L10／M07 shader与GC | 现材质／深度／雾消费者保持；已做分配削减，产品未引入固定GC调参策略 | shader专项优化、剩余GC成本按实测评估，不以删效果或强制GC作为收益 |

## 已验阶段与原件索引

R117／2026-11-05：[帧内存／加载限定记录](ACCEPTANCE-R117-FRAME-MEMORY-LOAD.md)／[计划与合法夹具更正](R117-FRAME-MEMORY-LOAD-PLAN.md)／[根总汇](../tmp/r117-frame-memory-load-20261105/verification-summary-r0.json)／[分源CPU并集](../tmp/r117-frame-memory-load-20261105/cpu-union-r0.json)／[双组性能](../tmp/r117-frame-memory-load-20261105/performance-comparison-r0.json)：16父96子与125像素GPU通过，EXE实际f2c；正常FPS两组−6.58%／−2.02%，Open混合、自然内存下降、暖态author方向不一，保失败原件，不冒整体性能成功或目标完成。

R116／2026-11-05：[限定验收](ACCEPTANCE-R116-RUNTIME-WORK.md)／[完整计划](R116-RUNTIME-WORK-PLAN.md)，产品actuala38、CPU分源8父37子与GPU actualec一父125像素／一PNG已验，首编译错误保。正常合计FPS+24.385226%，暖态全部正负及author首组+15.43%保留，限接纳当前单图／固定输入；PID329772预览／清理已齐，加载／物理内存／其它地图编辑目标继续。

R115／2026-11-05：[限定验收](ACCEPTANCE-R115-STEADY-PACK.md)／[组合计划](R115-STEADY-PACK-PLAN.md)，actual69cf构建／最终正常已验；CPU16父38子为分源整父并集，GPU实际cd500一父45像素按未改字节／pack层携证。正常合计FPS+41.2625%，fresh与两五暖态所有正负结果及cd500中间结果保留；Private／WS仅自然点，D041保持，后续继续加载／内存与编辑等待。
R114／2026-11-05：[Schedule终态计量复用限定验收](ACCEPTANCE-R114-SCHEDULE-MEMORY-REUSE.md)，actual711e四父十五子19PASS／build／两图通过；有限接纳终态等价与补五轮client中位-5.604%，保原两对编辑稍长与正常FPS／内存不稳定。[根汇总](../tmp/r114-edit-meter-20261105/verification-summary-r0.json)／[暖态结果](../tmp/r114-edit-meter-20261105/focused-comparison-r1.json)分层，[已封计划](R114-SCHEDULE-MEMORY-REUSE-PLAN.md)保持，整体目标继续。
R113／2026-11-05：[PRE2首写分离限定验收](ACCEPTANCE-R113-PRE2-COW.md)，actual0dea；十父五子15PASS、仅app FIFO race一父、R101三图通过。有限接纳隔离与采样分配减少；正常FPS合并+0.789%、Private／WS与编辑没有稳定整体收益，继续真实热点／等待。[计划](R113-PRE2-COW-PLAN.md)／[根汇总](../tmp/r113-pre2-cow-20261105/verification-summary-r0.json)保来源和边界，R112历史不变。
R112／2026-11-05：[PRE2页映射流限定验收](ACCEPTANCE-R112-PRE2-STREAM.md)，actualf1；九父二十四子33PASS含Weather入口补路径定向复验，两GPU父首跑四PNG。两对正常FPS合并+10.03%、Private均降，WS／加载／编辑方向不同，作者等待保留；[根汇总](../tmp/r112-pre2-stream-20261105/verification-summary-r0.json)分层，[计划](R112-PRE2-STREAM-PLAN.md)／[B定案](../tmp/r112-pre2-stream-20261105/lanes/b-proposal-r0.md)／[生命周期审查](../tmp/r112-pre2-stream-20261105/lanes/lifecycle-review-r0.md)保完整范围，整体性能／黑面目标继续。

R111／2026-11-04：[真实FPS／GUI限定验收](ACCEPTANCE-R111-RENDER-FPS.md)，actualdada六CPU父四子10PASS首过；正常无pprof同Scene63帧／10.0241788s＝6.2848041FPS，真实标题／HTTP与最小化0／恢复通过，原图一场景PNG／Save0。UI工具初始化失败后采用自有PID／HWND的既有Win32路径，不冒完整桌面截图、scanout或优化收益；[计划](R111-RENDER-FPS-PLAN.md)及持久规范冻结，整体性能／黑面目标继续。

R110／2026-11-04：[PRE2增长／Scalar限定验收](ACCEPTANCE-R110-PRE2-GROWTH-SCALAR.md)，actual601b五CPU父23子28PASS及既有R101三图／正式一PNG首过；78be→601b单窗口总分配-19.17%／每pose-23.81%、自然Private-3.58%／WS-4.46%。两组编辑总等待方向相反、stamp均较慢，NoOp哨兵不作时延，不冒广泛无退化／长期净省；[计划](R110-PRE2-GROWTH-SCALAR-PLAN.md)冻结，整体目标继续。

R109／2026-11-04：[通用声明盒限定验收](ACCEPTANCE-R109-DOODAD-DECLARED-VISIBILITY.md)，CPU按完整父去重七父36子43PASS（原六父08d／新C父6e复验），正式actual6e及原图／Dalaran两PNG通过，无明显误剔；正确D041保留、黑面仍在。SLK路径编码首失败与超128MiB临时预算偏差均保原件，不冒首遍全绿、全程预算合规或内存净省；[计划](R109-DOODAD-DECLARED-VISIBILITY-PLAN.md)冻结，整体目标继续。

R107／2026-11-04：[PRE2整帧存储限定验收](ACCEPTANCE-R107-PRE2-FRAME-STORAGE.md)，实际6d六CPU父14子20PASS、原R101三图GPU及正式一PNG首过。d6→6d单窗口每pose分配-4.54%／TokenHz+6.92%（非FPS），但窗口总分配+1.07%／GC21→22、Private+21.43%／WS+13.33%／HeapSys+14.99%；不称总体内存下降或广泛编辑无退化，D041仍在，整体目标继续。[历史计划](R107-PRE2-FRAME-STORAGE-PLAN.md)冻结。

R108／2026-11-04：[MODL读序与候选撤回审查](REVIEW-R108-D041-MODL-ORDER.md)，1324B原模型实际Radius先于Min／Max，D041声明盒正序；72de原图一PNG仍黑，Dalaran未跑，分层CPU不冒七父全通过。43cecb8恢复17Go为d6，候选f162及失败原件保留；[原计划末尾更正](R108-DOODAD-DECLARED-VISIBILITY-PLAN.md)保形成时原文，非渲染修复验收。
R106／2026-11-04：[地形局部灯格限定验收](ACCEPTANCE-R106-TERRAIN-LIGHT-CELL.md)，c7aa＋fa三Go overlay首遍四CPU父16子20PASS，候选c7aa＋fa产品overlay在Dalaran同机位实际图有改善且无明显恶化，根接纳；正式actual0f692原刷刷刷一PNG／Save0正常。产品Go等同候选，不冒CPU／候选在0f重跑；[计划](R106-TERRAIN-LIGHT-CELL-PLAN.md)与旧源审冻结，D041及R105负结果独立保持，整体目标继续。

R104／2026-11-04：[帧工作区限定验收](ACCEPTANCE-R104-FRAME-WORKSPACE.md)，CPU并集十父28子38PASS（cliff/app四父4c97，render六父aa），实际GPU三图、正式actualaa原图一PNG通过。窗口分配／每pose下降仅各一次诊断，TokenHz非FPS、净驻留未证；原失败／脚本纠错保实际边界，PID328640／base保留，整体目标继续。

R103／2026-11-04：[DNC两键PROFILE限定验收](ACCEPTANCE-R103-DNC-PROFILE.md)，actual4b四完整父11子15PASS首轮0失败／跳过，真实Prepare冷暖／新Doc及LIGHT黑白差值完成；同源正式构建与开灯fogoff原图一PNG常规呈现通过，PID330100／base保留。无新GPU、未冒原机像素／性能／保存冷开；整体目标继续。

R102／2026-11-04：[LITE Type与设备方向限定验收](ACCEPTANCE-R102-LITE-TYPE-GATE.md)，CPU并集六父三子9PASS（原四父5a／设备两父433），GPU r1三图唯一父1PASS；actual433正式构建与原图一机位新帧通过。r0 blue255仅旧V3目标，规范层更正不作运行失败；原件保留，最终PID328184／base保留，整体目标继续。

R101A／2026-11-04：[DNC／D041补证入账及10追加](R101A-DNC-D041-EVIDENCE-INTAKE.md)，mode1／field5相机域／R99相机纠错保持；按用户RPM报告关闭Game四实例、6019有效变换及部件／骨byte缺项，入队只条件推导。KKWE原参考域未定因，不再索已交Game字段、不授cull／新增采集；独立维护不改R101产品／接口／D-01／旧验收。

R101／2026-11-04：[PRE2／RIBB局部受光限定验收](ACCEPTANCE-R101-FX-LOCAL-LIGHTS.md)，CPU actual1cf按父并集四父11子15PASS，GPU／正式actualf154：唯一GPU父／三图通过、正式原图一PNG／Save0，根亲看四图。首CPU缺参／GPU非法MDL与清理路径纠错原件保留，修复未改产品／expected；[冻结计划](R101-FX-LOCAL-LIGHTS-PLAN.md)与旧R80／R83历史保持，D041未修。

R100／2026-11-04：[D041事实入账与需求纠错](R100-D041-EVIDENCE-INTAKE.md)，采纳用户静态球来源／KKWE分支尾段，撤回Pick链普通render解释；A最终补真实139190入队／部件可见byte，C区分真实声明和旧World／相机来源。[原需求](D041-NATIVE-VISIBILITY-REQUEST.md)仅保原参考帧实际提交边界；无产品或新Go／frame／build，D041未修。

R99／0.17.52：[动态UBR局部受光一致性限定验收](ACCEPTANCE-R99-DYNAMIC-UBER-LIGHT.md)，CPU／GPU／产品／正式actual899401均首轮通过：三CPU父两子5PASS，唯一GPU父1PASS，三ROI off/on两新帧承静／动态UBR与SPL负控，另正式一图／Save0；[计划](R99-DYNAMIC-UBER-LIGHT-PLAN.md)。C14未闭，SPL／FPT含水上不扩；DNC仅源审、不授代码。

R98／0.17.52：[水面ObjectLUT消费恢复限定验收](ACCEPTANCE-R98-WATER-OBJECT-LUT.md)，产品／正式actual4891fa9，CPU actual4612107四父四子8PASS完整复验，GPU actual15f3b36唯一父首跑1PASS；首CPU夹具入口拒绝原件保留、生产Go未改。两合法冷Open承Object色与alpha，候选／warm／CP由CPU分层，正式一图／Save0；[计划及入口更正](R98-WATER-OBJECT-LUT-PLAN.md)，不冒GPU暖Apply／原机像素。

R97／0.17.52：[水面局部灯独立八槽限定验收](ACCEPTANCE-R97-WATER-LIGHT-SLOTS.md)，CPU／单GPU父／正式actual0afce462均首轮通过：三CPU父12子15PASS，唯一GPU父1PASS，一host两新图承Terrain／Unit的6／7额度交换，另正式原图一PNG／Save0；[计划](R97-WATER-LIGHT-SLOTS-PLAN.md)。M39仍未证，不冒MPQ producer或全部GPU矩阵；R04源审撤回前提，旧work72不追改。

R96／0.17.52：[完成回调与恢复门限定验收](ACCEPTANCE-R96-RENDER-COMPLETION.md)，产品actualc280345，CPU actual1acda901四完整父15子19PASS；R0调度构造回调夹具未命中原失败保留，单测试修正后完整复验，产品不重建。CPU合法合成回调承错误／lease门，正式原图一右下新PNG只承常规呈现／Save0；[计划](R96-RENDER-COMPLETION-PLAN.md)，不冒真实GPU故障注入。

R95／0.17.52：[PREM粒子子模型自身效果树限定验收](ACCEPTANCE-R95-PREM-OWN-EFFECTS.md)，产品actual7f2a609，CPU actual6be0ee6八完整父17子25PASS；R0暂停恢复与R1退休释放夹具两因原件保留，产品未变。同新EXE一图三区Rate0／active两新帧，白P2／青带、白附件／品红下PREM、绿灯实际可见，另原图冰岛一图Save0；[计划](R95-PREM-OWN-EFFECTS-PLAN.md)，PREM callback与多层SPN不扩。

R94／0.17.52：[SPN出生动作索引0限定验收](ACCEPTANCE-R94-SPN-SEQUENCE.md)，产品actual96edc12，测试常量修正后CPU actualb1d71ec；R0误包／R1编译错误保留，R2七父17子24PASS。同冻结MPQ旧3f两青且晚退、新源两红且按Birth跨度退出，实际GEOS／Ribbon新帧及原图一图Save0；[计划](R94-SPN-SEQUENCE-PLAN.md)，多层视觉EVTS不扩。

R93／0.17.52：[Scene深度精度限定验收](ACCEPTANCE-R93-DEPTH-PRECISION.md)，实际source3f3a432；共同Scene请求D32Sfloat，三CPU父首次3PASS。原图冰岛／绿平台／长石台／Near1近景四完成新帧及根目视，Save0；[计划](R93-DEPTH-PRECISION-PLAN.md)，旧D16原生事实与封存oracle保留，不冒GPU大矩阵或性能收益。

R92f／0.17.52：[Game无网格可视提供者限定验收](ACCEPTANCE-R92f-VISUAL-PROVIDERS.md)，正式actualsourceb009a039；CPU旧六父f1ea／app父145／render父b009整父替换8父23子31PASS，首轮夹具及真实Open暖报价失败原件保留。普通纯LIGHT／UBR同冻结MPQ前后真实贡献、原图一机位Save0；[计划](R92f-VISUAL-PROVIDER-PLAN.md)，其它生成场景按CPU分层。

R92e／0.17.52：[SPN自身附件限定验收](ACCEPTANCE-R92e-SPN-ATTACHMENTS.md)，正式actualsourcedff18a6；CPU旧九父保dff、新父测试修复后保989，整父替换10父14子／24PASS，首轮失败保留。纯ATCH双兄弟实际MPQ显隐／新帧与原图一机位Save0；[计划](R92e-SPN-ATTACHMENT-PLAN.md)，D041仍待证。

R92d／0.17.52：[SPN内PREM限定验收](ACCEPTANCE-R92d-SPN-PREM.md)，实际sourcee0a3dd7c；CPU六父10子与纯PREM实际MPQ新帧8个分离粒子，正式原图一机位保持，Save0；[计划](R92d-SPN-PREM-PLAN.md)。D041诊断另保96＋overlay／1b3来源及[精确需求](D041-NATIVE-VISIBILITY-REQUEST.md)。

R92c／0.17.52：[SPN纯RIBB子源限定验收](ACCEPTANCE-R92c-SPN-PURE-RIBBON.md)，实际source1b3ce1ad；CPU三父10子、合法双面纯Ribbon经真实MPQ完整冷入口与新帧实际draw，r0计数过但目视不通过原件保留，Save0；[计划](R92c-SPN-PURE-RIBBON-PLAN.md)。

R92b／0.17.52：[ROC单位／物品只读入口限定验收](ACCEPTANCE-R92b-ROC-UNIT-PREVIEW.md)，实际source21a0993；CPU三父18子、独立452B及最短91B入口、原包目录与两模型实际新帧，Save0；[计划](R92b-ROC-UNIT-PREVIEW-PLAN.md)。

R92／0.17.52：[SLK格式坐标限定验收](ACCEPTANCE-R92-SLK-FORMAT.md)，实际source7be5ed84；CPU五父13子、真实冻结表DHLB字段及受控SPL／UBR新帧，Save0，未扩保存／恢复矩阵；[计划](R92-SLK-FORMAT-COORDINATES-PLAN.md)。

| 版本 | 0.17.52、FW7bcb102／libs14ec固定；正式28b7b29／perf-deferred-node-view-r39，build-r39 ready。 |
|---|---|---|
| [0.1.0](ACCEPTANCE-0.1.0.md) | 基础宿主、普通地形与静态模型检查点；保存/冷开限制按报告 | 形成时施工正文见 Git |
| [0.2.0](ACCEPTANCE-0.2.0.md) | R1 高度/对象事务、地表/环境、宿主与保存闭环 | 形成时施工正文见 Git |
| [0.3.0](ACCEPTANCE-0.3.0.md) | R2 普通纹理、四层贡献/footprint、固定 bshd 与保存 | 形成时施工正文见 Git |
| [0.4.0](ACCEPTANCE-0.4.0.md) | R3 经典动态主网格、材质/时钟/恢复；GUI seek 未验成 | [R3](R3-CLASSIC-MODEL-PLAN.md) |
| [0.5.0](ACCEPTANCE-0.5.0.md) | R4 模型快照与缓存 | [R4](R4-MODEL-SNAPSHOT-PLAN.md) |
| [0.6.0](ACCEPTANCE-0.6.0.md) | R5 普通水 | [R5](R5-WATER-PLAN.md) |
| [0.7.0](ACCEPTANCE-0.7.0.md) | R6 普通 cliff/ramp 预览与直接高度派生 | [R6](R6-CLIFF-RAMP-PLAN.md) |
| [0.8.0](ACCEPTANCE-0.8.0.md) | R7 现存荒芜显示和暖派生 | [R7](R7-BLIGHT-PLAN.md) |
| [0.9.0](ACCEPTANCE-0.9.0.md) | R8 干陆荒芜置清与共享随机事务 | [R8](R8-BLIGHT-BRUSH-PLAN.md) |
| [0.10.0](ACCEPTANCE-0.10.0.md) | R9 现存特殊地形与合法高度派生 | [R9](R9-SPECIAL-TERRAIN-PLAN.md) |
| [0.11.0](ACCEPTANCE-0.11.0.md) | R10 普通干陆五算子 HTTP/MCP 编辑闭环 | [R10](R10-CLIFF-EDITING-PLAN.md) |
| [0.12.0](ACCEPTANCE-0.12.0.md) | R11 坡道、材质、调度/恢复与保存冷开 | [R11](R11-RAMP-EDITING-PLAN.md)、[调度修复](R11-SCHEDULE-MEMORY-REPAIR.md)、[tag 修复](R11-MATERIAL-TAG-VISIBILITY-REPAIR.md) |
| [0.13.0](ACCEPTANCE-0.13.0.md) | R12 Noise受支持作者、全部直接局部派生、历史/恢复与保存冷开 | [R12](R12-NOISE-EDITING-PLAN.md) |
| [0.14.0](ACCEPTANCE-0.14.0.md) | R13真实岸浪、必要PRE2、水域高度/profile、历史/暖恢复与保存冷开 | [R13](R13-SHORE-PRE2-PLAN.md) |
| [0.15.0](ACCEPTANCE-0.15.0.md) | R14深浅水、普通cliff水尾、真实CliffID追加、首水、Native已证域与全部直接闭环 | [R14](R14-WATER-AUTHOR-PLAN.md) |
| [0.16.0](ACCEPTANCE-0.16.0.md) | R15真实category-C热作者、层清退、原序历史/直接Build、水岸浪PRE2及canonical尾保存冷开 | [R15](R15-SPECIAL-AUTHOR-PLAN.md) |
| [0.17.0](ACCEPTANCE-0.17.0.md) | R16普通CModel／通用shore RIBB、全层共同队列、作者／暖恢复、唯一Save与新PID冷开；原机1:1仍未闭 | [R16](R16-RIBB-PLAN.md) |
| [0.17.1](ACCEPTANCE-0.17.1.md) | R17 A-1地表tag选档与object／blend分组；直接8主CPU／race、120×64五点单copy、HTTP单stamp＋Undo两新帧，Save0 | [A-1](R17-A1-PLAN.md) |
| [0.17.2](ACCEPTANCE-0.17.2.md) | R18 C-1正向高度保暖WPM；分批CPU／首次race各29主45子，HTTP四图／两Save／新PID冷读；原生layer0等价未证 | [C-1](R18-C1-PLAN.md) |
| [0.17.3](ACCEPTANCE-0.17.3.md) | R210100同步维护／selector1反馈／low6／逐call键与预算；CPU28＋1归并及首次race各29主64子，HTTP一图／Save1／新PID冷读 | [R21](R21-NATIVE-PATHING-PLAN.md) |
| [0.17.4](ACCEPTANCE-0.17.4.md) | R24全作者history容量／End租约／actual H和宿主owner窗口；CPU11＋3＋1归并及首次race各15主63子，HTTP四新帧／Save0／PNG0／冷重开0 | [R24](R24-HISTORY-BUDGET-PLAN.md) |
| [0.17.5](ACCEPTANCE-0.17.5.md) | R25 case6组合笔刷／真实M／独立0008／Mode1空rules；CPU63旧＋8新并集71主253子、首次race71主253子，最终主10强帧／PNG1／Save1／独立审计／新PID冷开，累计PNG2／Save2含旧失败 | [R25](R25-COMPOSITE-BRUSH-PLAN.md) |
| [0.17.6](ACCEPTANCE-0.17.6.md) | R26普通及派生模型GEOS队列前缀；限定CPU／race、真实GPU与只读HTTP新帧／PNG | [R26](R26-NATIVE-MODEL-QUEUE-PLAN.md) |
| [0.17.7](ACCEPTANCE-0.17.7.md) | R27共享MDX的SNDS错误传播与普通profile／DNC失败分域；限定CPU／race、只读HTTP新帧／PNG，Save0／新PID冷开0 | [R27](R27-NATIVE-SNDS-PLAN.md) |
| [0.17.8](ACCEPTANCE-0.17.8.md) | R28共同target的D16请求、限定CPU／race、真实GPU控点及只读Open／同Doc恢复PNG；Save0／新PID保存副本冷开0 | [R28](R28-NATIVE-DEPTH-PLAN.md) |
| [0.17.9](ACCEPTANCE-0.17.9.md) | R29普通GEOS默认UV与entry矩阵、材质域和共同效果身份；限定CPU／race、真实GPU及作者／恢复／Save1／新PID冷开 | [R29](R29-NATIVE-UV-PLAN.md) |
| [0.17.10](ACCEPTANCE-0.17.10.md) | R30普通模型Game源版本资格、有序LITE报价与纯效果缓存；限定CPU／race、真实GPU及作者／恢复／Save1／新PID冷开 | [R30](R30-NATIVE-VERSION-PLAN.md) |
| [0.17.11](ACCEPTANCE-0.17.11.md) | R31普通GEOS Game外观量化与Legacy分域；限定CPU／race、真实GPU及作者／恢复／Save1／新PID冷开 | [R31](R31-NATIVE-APPEARANCE-PLAN.md) |
| [0.17.12](ACCEPTANCE-0.17.12.md) | R32 Game岸浪二进制请求分派、原声明拒绝槽及无RIBB派生时基窄修；限定CPU／race与真实岸格维护／恢复／保存冷开，无独立GPU新主 | [R32](R32-NATIVE-SHORE-PLAN.md) |
| [0.17.14](ACCEPTANCE-0.17.14.md) | R34 Game GEOA-alpha／KMTA全模式、宿主carry／preF／结果发布及暖冷恢复；限定CPU／race、324点GPU与公开维护／Save1／新PID冷开 | [R34](R34-NATIVE-SCALAR-PLAN.md) |
| [0.17.15](ACCEPTANCE-0.17.15.md) | R36 Game GEOA-alpha／KMTA local hint历史；限定CPU／race、162点GPU、真实自然loop与暖恢复／Save1／新PID同local目标冷seek | [R36](R36-LOCAL-SCALAR-CURSOR-PLAN.md) |
| [0.17.16](ACCEPTANCE-0.17.16.md) | R37 KGTR／KGSC算术与三链内部IEEE；限定CPU／race、405点GPU、主冷维护／保存功能门通过，封口清理未闭 | [R37](R37-GAME-NODE-ARITHMETIC-PLAN.md) |
| [0.17.17](ACCEPTANCE-0.17.17.md) | R38 Game KGRT完整旋转核、三链／proof与v2身份；限定CPU／race33主107子、405点GPU、主冷维护／Save审计与本轮精确清理 | [R38](R38-GAME-NODE-ROTATION-PLAN.md) |
| [0.17.18](ACCEPTANCE-0.17.18.md) | R39 Game普通GEOS完整排序键与M2身份；限定CPU／race26主52子、405点GPU、四态／暖恢复／Save1审计／新PID冷Save0与本轮精确清理 | [R39](R39-GAME-GEOS-SORT-KEY-PLAN.md) |
| [0.17.19](ACCEPTANCE-0.17.19.md) | R40 Game TXAN完整算术／可信IEEE UV／M3及真实层消费；限定CPU／race27主75子、486点GPU、公开维护／Save1与26成员审计／新PID冷Save0、首次失败更正与精确清理 | [R40](R40-GAME-TXAN-PLAN.md) |
| [0.17.20](ACCEPTANCE-0.17.20.md) | R41 Game PRE2 Visibility独立策略／PV1逻辑view与同raw物理共享；限定CPU／race31主65子、405点GPU、作者／暖恢复／Save1审计／同EXE新PID冷Save0、首次失败／宿主View修复与本轮精确清理 | [R41](R41-GAME-PRE2-VISIBILITY-PLAN.md) |
| [0.17.21](ACCEPTANCE-0.17.21.md) | R42独立KRVS／RV1与同raw共享、冷010双快照；CPU／race35主87子、243点GPU、作者／暖恢复／Save1审计／新PID冷Save0；三次新增夹具及HTTP前置适配失败按报告保留 | [R42](R42-GAME-RIBB-VISIBILITY-PLAN.md) |
| [0.17.22](ACCEPTANCE-0.17.22.md) | R43 Game KRHA／KRHB／KRAL独立域、上下沿／ARGB真实消费及普通／派生作者保存冷开 | [R43](R43-GAME-RIBB-SCALARS-PLAN.md) |
| [0.17.23](ACCEPTANCE-0.17.23.md) | R44独立KRTX／RT1与unitRect UV；CPU／race38主107子、162点GPU、Save1审计／同EXE新PID冷Save0，静态标签／新Node夹具及工具失败按报告保留 | [R44](R44-GAME-RIBB-KRTX-PLAN.md) |
| [0.17.24](ACCEPTANCE-0.17.24.md) | R45 Game RIBB KRTX原生8B；CPU两批按主归并25主97子、fresh race同范围、162点GPU、Save1审计／同EXE新PID冷Save0；本轮清理受自动审批拒绝而未闭 | [R45](R45-GAME-RIBB-NATIVE-WIRE-PLAN.md) |
| [0.17.32](ACCEPTANCE-0.17.32.md) | R58 PRE2绘制三原叶逐f32；首CPU／race各6主5子、18点单场GPU、作者／暖恢复／Save1审计／同EXE冷Save0，清理未闭 | [R58](R58-NATIVE-PRE2-DRAW-PLAN.md) |
| [0.17.33](ACCEPTANCE-0.17.33.md) | R59完整1A1040采样；首CPU／race各6主5子、18点GPU含9背景点、作者／暖恢复／Save1审计／同EXE冷Save0，构造两项另留、清理未闭 | [R59](R59-NATIVE-PRE2-STAGE-PLAN.md) |
| [0.17.34](ACCEPTANCE-0.17.34.md) | R60两段duration／inverse word9；首CPU／race各6主5子、18点GPU含9背景点、作者／暖恢复／Save1审计／同EXE冷Save0，RGB另留、清理未闭 | [R60](R60-NATIVE-PRE2-DURATION-PLAN.md) |
| [0.17.35](ACCEPTANCE-0.17.35.md) | R61完整Tail caller逐f32／raw DWORD选择；首CPU／race各3主3子、11点GPU及实际大坐标裁剪、作者／暖恢复／Save1审计／同EXE冷Save0，原CRT边界保留、清理未闭 | [R61](R61-NATIVE-PRE2-TAIL-PLAN.md) |
| [0.17.36](ACCEPTANCE-0.17.36.md) | R62 Game合法N≥4全12分量平均；CPU经R39夹具纠错整主归并31终态、fresh race31首过、双GEOS20点GPU、公开作者／暖恢复／Save审计／同EXE冷开，清理未闭 | [R62](R62-GAME-GROUP-AVERAGE-PLAN.md) |
| [0.17.37](ACCEPTANCE-0.17.37.md) | R63公共Gravity两入口／hint低word／共享preF及一次报价；CPU／race31终态与4点GPU首过，公开作者新帧／暖恢复／Save审计／同EXE冷开，Legacy0本属性改变、清理未闭 | [R63](R63-NATIVE-PRE2-GRAVITY-PLAN.md) |
| [0.17.38](ACCEPTANCE-0.17.38.md) | R64公共尺寸／全plane逐f32出生XY及非ModelSpace w1；CPU／race23首过、GPU函数4点首过而包装失败经只读收口／0重跑，公开作者／暖恢复／Save审计／同EXE冷开，清理未闭 | [R64](R64-NATIVE-PRE2-SIZE-PLAN.md) |
| [0.17.39](ACCEPTANCE-0.17.39.md) | R65公共Speed／Variation／Latitude与完整出生速度／w0／内部IEEE；CPU／race24终态及GPU整个入口4点均首过，公开作者／暖恢复／Save审计／同EXE冷开，局部math原语及原库精度边界明确、清理未闭 | [R65](R65-NATIVE-PRE2-VELOCITY-PLAN.md) |
| [0.17.40](ACCEPTANCE-0.17.40.md) | R66公共Rate／pool／Squirt与九RGB构造；CPU／race经夹具前置修订逐终态并集25、唯一GPU首次四点（2差异／2负控）、公开作者／暖恢复／Save审计／同EXE冷开，原失败／来源保留、清理未闭 | [R66](R66-NATIVE-PRE2-RATE-RGB-PLAN.md) |
| [0.17.41](ACCEPTANCE-0.17.41.md) | R67八片元家族TABLE／VERTEX雾与显示控制；CPU／race13首过、唯一GPU三copy／20检查首过，Fog CAS／no-op／原子拒绝、作者新帧／暖恢复／Save审计及同EXE冷回源None／Vertex，自动地图source未实现、清理未闭 | [R67](R67-NATIVE-FOG-EVALUATION-PLAN.md) |
| [0.17.42](ACCEPTANCE-0.17.42.md) | R68自动TerrainZFog逐键来源与初始Table；CPU／race按7＋R8＋R9最新并集9、原失败与两阶段夹具修订保留，实际source／暖覆盖／冷source三图、作者／Save独立审计／同EXE冷开首次通过；任意base冲突未证、清理未闭 | [R68](R68-NATIVE-TERRAIN-FOG-SOURCE-PLAN.md) |
| [0.17.43](ACCEPTANCE-0.17.43.md) | R69 Game N2／3全12字原生落点与v7完整身份；CPU／race34首过、GPU函数六点首过而r0后处理失败经只读原件收口／0重跑，真实作者／暖Save审计／同EXE冷开完成，清理未闭 | [R69](R69-NATIVE-SMALL-GROUP-PLAN.md) |
| [0.17.44](ACCEPTANCE-0.17.44.md) | R70 Game DNC动画六通道逐f32量化，旧KKWE入口保持；CPU／race11与GPU整个入口三点均首过／0修复，真实双槽Prepare／恢复／冷建及公开作者／暖Save审计／同EXE冷开完成，清理未闭 | [R70](R70-NATIVE-DNC-COLOR-PLAN.md) |
| [0.17.45](ACCEPTANCE-0.17.45.md) | R71完整Native天气视觉消费者；CPU／race按原通过项及定向复验各30有效终态、GPU修正遮挡控点后13／13，真实资源／天气／作者／暖Save审计／同EXE冷显式重放完成，原失败和来源保留、清理未闭 | [R71](R71-NATIVE-WEATHER-PLAN.md) |
| [0.17.46](ACCEPTANCE-0.17.46.md) | R72雾INI链／首索引及Game材质输入；CPU／race原9＋定向2各11有效终态、GPU整个入口首过5点、派生真实资源／作者／暖Save审计／同EXE冷开通过；test-only夹具修复与原失败保留，清理未闭 | [R72](R72-NATIVE-INPUT-CONSUMPTION-PLAN.md) |
| [0.17.47](ACCEPTANCE-0.17.47.md) | R73显式原生DNC日时／独立global／本帧Terrain及Unit；CPU／race原13＋定向4各最新13、原GPU三点、真实HTTP主26冷8事件／作者／暖Save审计／同EXE冷12h通过；工具及冷收据Open失败、修复和真实dirty构建来源保留，清理未闭 | [R73](R73-NATIVE-DNC-TIME-PLAN.md) |
| [0.17.48](ACCEPTANCE-0.17.48.md) | R74 Game普通父材质准入／MDL三词；CPU／race各16终态及GPU5点首过、两实际MDX改父字的HTTP主13冷6／作者新帧／暖Save审计／同EXE冷开通过；535a5e8 clean来源、无失败／重跑，HTTP源雾黑图不冒广泛视觉，清理未闭 | [R74](R74-MODEL-COVERAGE-PLAN.md) |
| [0.17.49](ACCEPTANCE-0.17.49.md) | R75单位／物品只读输入、三绑定／World／历史／暖Save冷建限定通过；分批CPU／race各保来源，受控GPU4点含item，真实主Save1／新PID冷Save0与1143成员审计通过。r7实际519eb7c＋三dirty，目录5331／unit Ready132不冒全绘制；失败原件、非原机配对及清理未闭保持 | [R75](R75-UNIT-ITEM-PREVIEW-PLAN.md) |
| [0.17.50](ACCEPTANCE-0.17.50.md) | R76明确Game骨0 WORLD政策、材质／FX及作者／历史／暖Save冷开限定通过；分批CPU／race保来源，Author最新四父各16，1147成员审计／六PNG根查看／严格Stop。产品55db clean，28仅test／docs复用r5；非原生factory／全像素／性能验收，清理0未闭 | [R76](R76-NOBONE-PREVIEW-PLAN.md) |
| [0.17.51](ACCEPTANCE-0.17.51.md) | R77真实附件child／grandchild、KATV显隐与逐级截断opacity、逐级身份／World及作者／暖恢复／Save审计／同EXE新PID冷开限定通过；产品4fd30cd clean，两处HTTP工具断言修于r1副本，单位父附件超出前8观察窗只由CPU与PNG承证，非原机逐像素 | [R77](R77-ATTACHMENT-PLAN.md) |

历史验收报告、已封阶段计划、历次失败、tmp原始回执和bin封存保持形成时原件；当前未收口阶段计划可维护合同与状态引用，不另立进度。旧入口全文可由Git追溯，不在现行正文继续嵌套。研究起点见[时点基线](RESEARCH-BASELINE-2026-10-22.md)，其旧“当前”语态不代表当前产品。
