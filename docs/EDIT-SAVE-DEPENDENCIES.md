# D-02：当前编辑、派生与保存依赖

模型资源导入与新非单位物编共用Doc作者版本和历史；当前有效成员覆盖原包读面，但ReadOriginalMember仍保原字节语义。独立DOO放置沿现编辑事务，Undo按LIFO先移除后续摆放再撤销导入；Redo只用冻结正文。SaveAs从不可变原包复制，仅写当前资源/物编/imp与作者净差，保存后Undo仍须准确Dirty；不改原图、外部模型或客户端，war3mapUnits.doo不因本功能改变。详情与当前完成范围见施工计划。

前台待帧作业的回执确认可随owner逐轮执行，减少额外节拍等待；作业完成仍只引用实际匹配Receipt的完成与呈现时间。作者、维护、历史与保存的原因果依赖不变。

地形资格并行仅调整同笔完整资格cell的计算顺序；覆盖集合、三路原序首错和失败不接纳保持。Native前后根仅在原同步政策调用内借读，水创建态跟随实际Plan，全部worker先join再结束View；作者历史、保存写集与GPU流程不变。

后台预览候选不改变作者队列和保存写集。作者/相机等新工作到达时，owner可在GPU准备前放弃该候选；其模型状态、随机与参数更新尚未接纳，下一实际帧从原活前态继续。已进入GPU准备则保持对应CPU状态和真实重送，Close/替换/恢复先解决在途项再退休旧资源，作业仍以当前来源真实Present完成。

合法入队和实际相机/窗口变化可让未ready候选在主要计算阶段之间退出，减少新作者工作等待旧预览的时间；准备中取消只作用于该候选，保原随机/两备用列回收，不取消作者请求或回滚已完成的全局时间步。

作者七字节投影只读取请求mask对应的原生字段；运行special覆盖位0x08不属于作者编码，成功投影可直接借冻结页。未知字段错误仍携带完整覆盖后的KnownMask，完整Record/历史/保存读面不变。普通节点/标量的owner私有过程列可借还复用，作者候选和外部冻结结果保持独立，失败不接纳，重送不增加逻辑步。

地形稀疏页目录可用固定分支数组及存在位直接索引，完整uint32域、按序摘要字流和COW旧根保持。私有调度页只在所属epoch可写，freeze撤销写权；逐块Native/blight/marker/WPM的实际顺序、作者历史和保存写集不因此改变。目录持有/复制量按实际数组与节点计，不沿用旧map条目估算。

PRE2小头按首次实际写分离，普通效果帧的owner私有候选列可复用spare；这些只改变预览准备的存储方式，不进入作者历史或地图写集。作者换源/成员事件仍独立构造并成功后接纳，失败不改活对象。旧publication/粒子/节点/标量及实际GPU完成帧继续持独立冻结结果，暖恢复与失败重送不新增逻辑步。

普通RIBB屏外节拍只改变预览频率，不进入作者或写集。相机、World/Opacity、播放锚/全局时钟/倍率/暂停变化及入镜仍在可见新帧前真实发布；延期节点/标量保实际旧样本，当前帧头独立更新。失败重送不再推进，暖恢复保同Doc实际环/时钟/随机；有灯光、可视事件或已解析子模型的普通源保原更新。

作者阶段的资格目录以editdoc.TerrainPlan为唯一实际策略读面，纯核PrepareAuthor不重复保留私有副本；原完整查询种子、资格点/格/块、未知位和策略拒绝仍在事务提交前完成。只有同一不可变依赖根可将前后两次查询合一。已调度地表的points及groundPublications根均未变时，可免逐格比较；真实维护、显示或几何改动仍产生原patch。历史和保存内容不变，元数据按真实持有减账。

EffectsOnly是预览节点的计算覆盖范围，不进入作者历史或地图写集。作者World/Opacity/来源及相机变化仍按原失效链处理；旧hint/结果和已提交帧只读，入镜按当前时钟完整补全。同Doc暖恢复/失败重送保实际范围，作业仍等真实新版本呈现，不能用隐藏网格未算的结果完成可见编辑。

屏外节点按读生成帧头只改变预览准备时机，候选与重送保原Doc/序号检查；实际World/Opacity/播放来源改变或入镜仍触发真实准备。冻结视图只持自己的结果列/只读索引/完整stamp，旧帧和旧查询不写穿，作者Revision/Order、历史和保存写集不变。

WPM早期维护可对同一不可变来源的各16×16块并行计算六许可和执行键，每个worker独占错误槽/缓存/结果；只读阶段全部join并按原块序判错后，才沿原序合入私有页。旧源、四层/计数、selector反馈和后续Build实际前态保持；失败不发布作者状态或WPM，历史/保存/暖恢复边界不变。

第三十七批普通PRE2驻留仅改变预览执行位置。GPU粒子不进入作者历史或地图写集；CPU作者/来源/节点参数仍决定真实输入，同源编辑保持粒子连续，删除/换源以实例代次退休。GPU准备/捕获不代表提交，取消要保留未执行更新，重送不得重复推进；同设备暖恢复在新renderer安装候选中接续旧store，失败不破坏旧状态。编辑作业仍须同Doc/Revision的新帧真实完成并Present，不能拿异步GPU统计或旧画面完成新作者命令。

PRE2参数状态的稀疏首写只调整预览候选内存所有权，未触状态与旧帧继续只读共享。原CPU路径暖恢复、候选失败和兄弟根保持原随机/时钟/池状态，作者历史、地形/WPM和保存写集不变，不以可写片段跨候选复用替代隔离。

R/S坡道汇总只对真实0x10角展开邻域；无标记角的A/B不影响该结果。当前作者点或冻结Stage仍是唯一来源，标记角所需坏读保持错误；WPM六位/四层/计数、selector反馈、cliff/water修复顺序、荒芜资格和历史/保存保持，不新增跨Stage分类缓存。

整笔各段仍按原revision/order接纳；稳定效果维护只省去没有实例生命周期变化的冷准备。完整7B/Native前态、水创建状态、实际岸浪调度记录、天气高度重基和失败回滚保持，作者历史/保存写集不变。对象/标量候选成功后才发布，旧冻结值列不复写；命令仍等最终版本真实新帧。

普通播放关联在对象锚、源或成员实际改变后按新冻结目录重建；变换但同锚、暂停/倍率/global控制不缓存实际取样时间。关联只是渲染准备元数据，失败候选不接纳逻辑状态；作者历史/地图写集、同Doc暖恢复与新PID冷开要求保持。

作者的Options.Random身份、算法和事务Commit/Abort保持；预览首次Fork后独立抽词，未来噪声/材质随机结果不再受等待时长或预览帧数影响。作者worker无需FX进程票，仍由Document锁及原State/尾交付形成完整提交。作者/预览可并行计算各自私有候选，Doc/Revision/generation/lease、历史/恢复和保存审计继续沿原协议。

宿主确认模型准备结果不进入FX FIFO，仅修改自己的bundle重试标记。作者事务与其随机流沿原worker/文档锁，命令必须等同Doc/Revision的新帧真实呈现才完成；此调整不改变作者历史、恢复尾或保存写集。

地形资格以同一View/Native前缀已读的四角water位分别判断Before/After岸浪消费者。基础目录门仍先行；无湿角的阶段不再额外读取岸浪layer/height/PackedXY，湿阶段的原选择、必需族与坏读错误保持。该事实仅在当前cell调用中传递，不改变其它资格、作者历史或公开协议。

作者调度页可在单次prepareAuthor最终updates循环内使用既有私有页写器，封口撤销写权后发布同身份不可变根；维护WPM仅在同一次冻结Stage中复用普通2×2细格的六许可结果，特殊terrain纹理仍逐像素。实际逐格访问/selector反馈、错误、旧根与作者历史/保存写集保持，缓存不跨Stage或进入可变作者核。

普通动画的低频预览不进入作者历史/地图写集。实际World/Opacity或完整来源改变会使该实例下一次节点/标量准备立即执行；观测区分当前Frame与实际取样Time/LogicalPoseSerial，旧观测保持不变，不能把屏外保留值作为新作者结果或保存验收依据。

整笔brush.stroke的作者部分由同一worker按序完成，begin/stamp/end不进入FX队列；取消在逐点边界触发整笔回滚，Commit/Abort后才发布完整State并交付稳定delta。期间FX只消费自己的旧接纳版本；历史/重放/Redo、地图写集与真实资源寿命保持，旧帧不标新作者结果。

高度依赖闭包的临时位集合只在本次查询内持有，原Native首访前缀、反向依赖与全部资格/法线/地表输出保持。输出按原顺序独立拥有；集合优化不缩小作者候选读写范围，不改paged依赖、State写时复制、历史或保存规则。

renderer场景工作列表仅为渲染派生缓存，不进入作者历史与保存写集。成功对象移动、替换、删除或换代后失效；无对象事件的地形维护可保稳定对象资格，但取样仍读取本次地形/LUT。失败事务保原列表与旧帧，新场景及暖恢复重建私有列表，不借旧scene资源。

屏外PRE2预览节拍只改变运行候选的更新时机，不进入作者历史或地图保存写集。暖恢复继续保同模型、实际已发布时基与运行状态，进入视野时先更新再形成可画快照；作者Revision、同版新帧及原归档保护规则保持。屏外相位近似不能替代W3E/WPM/DOO等真实作者结果的保存与冷开一致性。

轮次、版本、修复进度及验证结果只维护在[唯一当前状态表](CONSTRUCTION-PLAN.md#当前状态)，本文件维护编辑／保存合同与已验依赖边界。[R25](R25-COMPOSITE-BRUSH-PLAN.md)的case6把结构→材质→尾Height作为一次候选／CRT事务／作者发布与一笔stroke历史，逐叶真实资源资格及私有palette grant在各自前缀检查。最多五实际叶；Water保三段，ramp在内部消费材质、跳外层材质而继续尾Height。任何实际政策／资源／Native失败均整笔不发布，失败ID可重试；合法memo保持旧CAS优先和零新H／CRT／计划。


普通DOO世界矩阵采用[D-01的T*S*R次序](RENDER-BEHAVIOR.md#普通摆放世界矩阵次序)，冷建、热变换、UndoRedo和暖恢复共用`ObjectFor`。这是派生变换修正，不重写原DOO角度／缩放字段，也不改变footprint／固定影子、作者历史、Life或保存写集规则；实际用户修改的位置／角度／缩放仍按原字段保存。单位／物品入口本批保持原合同。

现行内存与身份合同见[接口](INTERFACES.md)：纯字节预扣、准入与历史容量门不再参与编辑／保存；真实COW、事务、来源与Native／发布身份保留。本文引用已验旧轮次时的预算数值只说明当时来源，不应恢复为当前编辑条件。

## 编辑R93 区域与地图镜头保存边界

W3R／W3C冷读并解析一次，作者增改删和Undo／Redo只保存受影响条目及顺序；原创建号、未编辑字段、版本、字符串字节和尾部保全。Save时才构建变化的完整成员，允许在副本中新建原缺失成员；净撤销回到原缺失状态时不生成空成员。保存检查点区分两域，业务写集按实际变化只含对应成员，原图与其它成员保持只读。独立字段／成员审计及同EXE新PID冷开范围只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

区域天气是既有直接派生消费者：作者提交后同版目录进入宿主，地图天气已开启时替换其私有区域发射器，保显式天气和开启前宿主状态；关闭时只更新目录。地图镜头仅保存静态参数，不自动跳视口；环境声音不播放，新增／实际改值只允许空串或冷Open读到的同图w3s完整声音名，提交前校验失败不推进revision。原有未改环境音保原字节；w3s只读，区域编辑保存仍只写实际变化的w3r。不生成JASS或其它游戏逻辑。

## 编辑R92 变体与Flags保存边界

对象Update只增加Variation与Flags两属性：热路仅使用已准备profile，不解析资源；作者Handle、原Life、创建号、掉落和特殊尾保全。换变体沿现对象来源替换及完整局部派生，低三位Flags更新保原高位；当前寻路footprint没有按Flags切换，不能把字节修改冒成新的阻挡语义。Undo／Redo与保存沿原PlacementChange及Entry，未变业务成员仍保全；实际字段／成员审计和冷开范围只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。本轮不开放Life属性编辑或游戏生命行为。

## 编辑R91 类型准备与放置保存边界

`profile.prepare`只准备当前地图定义中选定类型／变体的模型、纹理、活死footprint及固定影子，不修改作者revision、dirty、历史、DOO或WPM；目录存在不授予Editable。候选资源、能力与追加寻路规则在同Doc当前revision一次接纳，失败保旧态。真正Add／Remove仍沿现局部寻路、固定影子、历史与保存链；无寻路正文变化的新增对象只写DOO，实际WPM变化按既有规则进入写集，w3d／w3b定义只读。暖恢复保已准备但尚未摆放的类型及原作者清单身份；保存冷开只按实际摆放准备资源。实际范围与来源见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## R95 普通DOO地面Z的历史与保存

Z跟随记录与地形变化归入同一历史项，保留实际记录统计，不再按字节报价或历史额度拒绝。跟随只改Position Z，不进入寻路事件，不重挂footprint。保存时DOO按净变化写回，跟随条目只改Z字段（独立审计实测变化字节落在记录偏移16-19的Z内），其余字段与未变条目逐字节保全；有跟随的地形笔画写集为w3e、wpm、doo。暖恢复从Document当前作者值重建。

## R94 单位／物品放置的派生、暖恢复与保存

单位作者事务与区域／镜头共用静态表历史：Add／Update／Remove和Undo／Redo各提交一条新revision，由真实新帧承证。地形作者变化后，bridgeDelta仍按ChangedSurfaceCells命中单位并追加Position更新，单位随地形移动；这是显示派生，不写回记录Z。

暖恢复复制逐槽镜像后，按渲染尾用同一套桥接重放；冷建部分从Document当前单位表重建，冻结的类型缓存共享，不重新解析。

保存只在单位表有净变化时写`war3mapUnits.doo`；原图没有该成员时新建（版本8/11），净撤销回原状态不写，版本与子版本沿用原文件。只为新增和改过的记录重算Z，未改记录逐字节保留。w3u／w3t、SLK、模型与贴图只读。同EXE新进程冷开保存副本按原规则读回并显示。

## R73 DNC运行态、暖恢复与保存设计

[R73合同](R73-NATIVE-DNC-TIME-PLAN.md)将显式日时沿现terrain.view／CAS／memo接纳，双源Prepare和Env同C owner原子换入；坏一槽或适配／预算拒绝时不改两state／旧Env。正式源冷一次parse／compile、原Misc只读，热及普通playing tick不重读／重编，不从最终颜色重造运行态。两槽可共享不可变定义，必须各持自有clock／hint／no-write。

普通sample只消费publishEffects返回的真实独立global，EnvironmentRevision保持控制语义；同输入重送只Reframe，不再次置钟或推进hint。双源CPU逻辑已接纳后若B／GPU失败，保暖态和真实错误；不回滚此前已接纳的FX globalStep，不把旧图／旧sample标新身份。旧flight持不可变正文至真实完成及lease释放。

同Doc恢复先核SameResources、DNC定义／config／两binding及旧Doc／代，再克隆完整置钟slots／flags、node／LIGHT left、no-write、已接纳输入键和snapshots。保显式小时与独立global，不以seed／12h重生，不借旧Env到新源。新PID／新Doc从原资源冷建12h／独立global0，显示override不持久化；显式输入可再由原操作重放，自动世界昼夜并未实现。

日时与global预览运行态不增作者Revision、Undo历史或地图成员writer，不写W3I／Misc／DNC源。Save沿现作者／派生写集，独立核未授权成员、原模型／配置正文、Written／ByteChanged与attributes元数据；未独立重算checksum不冒完成。计划真实链含作者新帧／暖恢复／Save1审计／同EXE新PID冷12h，证据层与未运行范围见计划及施工表，不预填验收。

## R72 输入正文、暖恢复与保存设计

[R72合同](R72-NATIVE-INPUT-CONSUMPTION-PLAN.md)只修冷资源消费，不增加作者字段／运行writer。新槽派生R45输入明确两模型低字节及mapMisc重复Fog正文，原地图／旧expected不覆盖；保存审计将MDX／Misc与本轮派生输入逐字对照，不能沿旧plainAllBytesPreserved声明冒输入未改。W3E／WPM及attributes仍按实际作者保存回执分列，checksum无独立重算不称已核。

同Doc暖恢复沿原完整source身份与整份当前Env／旧flight；冷新Doc按新源重建初始Table，显示override不持久化，作者／资源与暖相位分开。公开Prepare的policy／Manifest／Native／Pathing绑定复用既有入口，HTTP沿作者三态变更／新帧／暖Save1审计／同EXE新PID冷Save0，不新地图框架、API或天气重放矩阵。[.46报告](ACCEPTANCE-0.17.46.md)记录26成员／8普通对象／512前缀审计、MDX／Misc派生输入原字节保留及真实暖冷闭环，源与test-only修复分开；实际阶段只见施工表。

## R71 天气派生恢复与保存边界

[R71合同](R71-NATIVE-WEATHER-PLAN.md)的Native运行命令不改作者Revision，不写W3I WeatherID／W3R／Weather.slk／纹理或未知尾；不调用PatchWeatherID，不新增隐藏事件数据库／save-game。Save沿原作者与派生保存成员，独立归档审计必须核未授权成员仍原字节。

天气是高度的直接视觉派生：同一已接纳TerrainPlan以旧surface和新的AfterSurface、ChangedSurfaceCells四角候选逐Position.Z bits筛真实变化，含坡道／崖扩展及共边／最大边界。HeightAt必须指新同版surface，不在切schedule前读旧d.schedule重算旧高；A只更新受影响512格／transform，不重建manager、重种或统一平移已出生world粒子。Undo／Redo／复合提交用同一路径，失败保作者和实际渲染错误，旧图不冒新revision。

同Doc checkpoint完整保区域handle／引用／顺序、inactive／错ID残留、alive／slot/free/carry、两RNG实际状态、输入位置和UseOwnerStep／资格／quality；新renderer只重装同源与冻结视图，不重放已接纳Step。每Call不clone整个live态，前置失败只退候选，接纳后GPU失败保当前状态；旧flight持原资源至最后lease／真实完成。CloseDoc只释放本scope，不重置别的Doc／Process随机。

新PID先从保存地图验证作者／原资源、无运行天气，再由调用者明确重放外部有序调用／seed／Host输入。只有同初始地形及同序地形变化和输入才可比较暖粒子；从最终保存地形重新出生是独立冷起点，须事前冷expected，不拿暖got回填或冒同相位像素。运行态不进入作者保存写集；限定暖恢复、独立保存审计和新PID冷显式重放证据见[.45报告](ACCEPTANCE-0.17.45.md)，实际阶段只见施工表。

## R46 Game普通节点hint的暖冷与保存合同

[R46计划](R46-GAME-NODE-HINT-PLAN.md)使普通无Ribbon实例沿现目录持节点hint／结果，派生沿effectModel，有Ribbon沿原候选唯一持有。相同来源／代次的变换更新保hint，删除重建、来源替换或新Doc冷建；实际World／Camera进入下一pose，作者历史与节点运行历史分开。

同Doc暖恢复保完整来源／定义／策略、代次、有序尾、时钟、F、hint与冻结结果；重送只增加sample attempt，不再次推进pose。SaveAs继续只写作者与既有保存依赖，不增加地图成员或运行hint writer。真正新PID从作者／资源冷建，不要求复现暖历史；保存写集和原包保护沿现独立审计。阶段与验证结果只见唯一状态表。

[R86n](R86n-LOAD-PERFORMANCE-PLAN.md)对已有同身份pending／暖bundle且TerrainScope未Ready仍延期重封，不生成新attempt／DNC／renderer准备或标完成，首次完整发布及身份错误门保持；[R86ac合同](R86ac-LOAD-DRAW-IDLE-PLAN.md)以锁内`loading && (bootstrapJob=="" || jobs[bootstrapJob].generation!=generation)`统一安装前Step／pose准备、旧帧源空包、OwnerFramePending及截图门，保原loading且!scopeReady冻结分支，本代安装后的bootstrap M正常继续。当前Doc／revision／相机／环境／模拟身份校验先于截图Busy：安装前新请求返回现editdoc.ErrBusy且不登记pending，已有pending沿原completion／Close，不用旧image冒新帧票。连续open不清旧job／goal；lifecycle完成／superseded、playback失败尾及scheduleFailure只有非空bootstrap所属job代为当前才清全局bootstrap／loading，旧终态、lastError和原c.fail路径保持，原bootstrap空时不清loading。原receipt→jobs块只作私有锁内提取，tick原轮询资格／唯一调用／锁时序保持，不添测试专用入口。帧源保ownerWindow／lease，Host完成轮询、UI消息、安装及现16ms idle继续；不切空帧源／SetSuspended、不缓存packet，遮挡／resize／交换链重建后的旧画面不作保证。实际模型／水及私有bundle仍只重基wall、保phase／frozen input，安装成功或失败回旧Doc不补钟；不借Recovery.previous，RNG算法与逐次消费规则保持、等待不推进且不承诺旧等待随机词数相同；不改作者／时钟控制／历史／原包／Save写集／公开字段，原图Save0。实施状态仅见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

[R86o](R86o-MEMORY-LOAD-PLAN.md)仅在三个Prepare各自完整成功尾部以TakeSceneModelTextures移交纹理目录／mip／像素全部旧别名为只读；普通Open保原复制隔离。renderer原目录独立持有可信模型asset到首用成功或自身Close，值清零仍保key，不借当前Prepared作保活凭证，不新增C信用字段或sceneCold整源引用。完整来源／逻辑mip及原selected-mip冷校验保留，首次FW登记错误由Open移至首用帧，沿现RecoverRequired=true／同Doc恢复，成功有效ref才进binding／packet；旧flight／lease／退休和源资源继续真实保活。作者、时钟、历史、Save写集与原包保护不变，不删mip／效果、不改FW或frame／completion。

[R86z合同](R86z-MODEL-BLP1-PLAN.md)沿[R86p](R86p-LOAD-MEMORY-PLAN.md)完整冷解／旧RGBA Key及全sampler后，仅将模型BLP1 palette纳入私有不可变编码保留；JPEG原`len(raw)<Σlen(RGBA)`保持，palette以`cap(raw)+256+len(levels)*sizeof(TextureMipRGBA)<Σcap(RGBA)`为经济门，不经济留原像素。源／getter统一BLP1命名、不留JPEG兼容wrapper，逻辑mip／原Key／来源／ground专用资格保持，不扩ground／water／TGA／DXT／天空；首绑沿现decoder解实际selected原级后原FW登记。源lease原子移交与真实cap兑现／退款、仅具体Document专用共享、完整Size-Read守卫、成功请求cache及nested成功／外层失败回退保持；transfer信用不足仍原失败／整fork回滚，不新增降级，I/O／取消／信用错误不变白替代。getter只供身份／真实bytes／decode额度，正文只换原tracked域，全部纹理／几何max workspace在keep前预付、每credit单计到最后holder Close，纯Classic不扩正文接纳域；首绑仅清本renderer引用，不冒Prepared／恢复owner已释放。R86p单次M计量及原首用错误／旧flight／lease／退休、作者／时钟／历史／原包保护／Save写集保持，原图Save0。IDCT helper仅固定索引展开、保原逐项浮点次序／权重／Round及DC／稀疏快路，不改像素Key或保存合同；实施状态只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

[R86ae合同](R86ae-MODEL-JPEG-VALIDATION-PLAN.md)仅classicTexture内经济BLP1 JPEG改用[接口所定编码域](INTERFACES.md)完整raw＋全sampler＋逻辑mip尺寸／数量及解码语义版本的派生Key；相同编码共享，同像素不同编码／1×1后未解析尾字节不同允许拆分，不冒旧RGBA等价或建alias。其它JPEG／palette／TGA／天空／地表／水／天气保持原入口及Key；主mesh／PRE2／RIBB／普通附件均保实际资源资格。冷阶段仍按原次序完整验证所读逻辑级的parse／熵／反量化／restart及覆盖尺寸，顺序全分量路径只省IDCT／像素物化，渐进／子scan沿原standard回退；BLP候选仅验证失败才重试，后验错误不重试。1×1后仍不新增校验，坏正文冷白替代与I/O／取消／信用失败分类、TGA优先、Size-Read及成功请求cache／nested回退保持；预判异常回旧路，不抢目录／逐级quote／128MiB失败先后。

无Pixels时q.Retained是Workspace内临时准入预留、非实际像素持有，transfer／duplicate后虚拟RGBA全部退回，最终仅真实编码cap／source／描述符入账；原encoded lease原子移交、真实cap兑现退款与完整首用workspace max保持，keep及最后holder Close、Prepared／旧flight只读保活不变。首用仍DecodeNativeMip原像素及原FW登记；ModelAsset／恢复CatalogHash随派生Key自然改变，旧RGBA目录不获新域暖迁移，逻辑SourceKey／RuntimeSourceKey及同Doc完整恢复门不放宽。原材料地表MaterialUniverse、作者／clock／历史／原资源／Save写集与原包保护保持，原图Save0，不改FW／公开DTO／字段或现MDX ABI；实施与验证只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

[R86q](R86q-LOAD-CACHE-PLAN.md)只在一次Prepare／nested-fork内复用成功未替代纹理请求；命中保本次取消检查、modelRead元数据预扣及modelStage.sources胜出来源，并重算当前LogicalSource，完整asset及私有JPEG源仍归i.textures。新cache随原fork复制／接纳，nested或外层失败整体退回来源／信用状态；失败及替代不cache，最后模型请求完成后清除，不进Prepared／sceneCold，新的Prepare重新解析。作者／历史／Save写集／原包保护／clock／recover／lease不变，不跨Open缓存、不改FW或首用错误链。

[R86t](R86t-RESOURCE-COMPOSE-PLAN.md)仅给既有Take中的可信原生水纹理增加首用登记，目录／mip／像素旧别名只读范围不扩；冷水asset／完整mip校验与普通未Take Open隔离保持。实际冻结水帧沿sceneTexture取得有效ref后提交，不推进水相位或替换资源身份；首次FW登记错误沿RecoverRequired／同Doc恢复，旧flight与lease继续保活。作者／历史／原包保护／Save写集及clock合同不变，JPEG内部稀疏计算不引入保存或公共接口变化。

[R86u](R86u-SHARED-SOURCE-MAINTENANCE-PLAN.md)的blight账复用只在一次M会话，原预算／Stage／writer／consumer／旧根／lease不变，失败整M拒接；scratch于Plan封口前退出、最终Retained独立union。ReadOriginalTextureView只让专用纹理借私有独占reader及cache原body，真实cap保留、旧别名只读；普通ReadOriginalMember及W3E／DOO保护分支仍Clone并保Close／错误顺序，仅具体*editdoc.Document类型断言可启用专用读取，泛Map／未知wrapper／fake（含嵌入Doc的方法提升）仍原ReadOriginalMember，不用同名可选结构接口冒认独占或绕过来源／失败语义。原encoded预扣／Size-Read守卫／来源／Key／mip／替代／取消及fork回退保持，Close／驱逐仅解除引用，由JPEG及旧flight强slice保活；不改作者／历史／原成员保护／Save写集或新增通用lease，原图Save0。

[R86v](R86v-COLD-ASSET-MEMORY-PLAN.md)保经典模型原独占深导出与全部冷校验，仅转换／CreateGeometry延至实际GEOS／sky首用，旧flight／输入隔离／恢复保持；几何与纹理解码／FWcopy须完整顺序返回，以原单标量预付max，不新增owner或重复FW pending账。地表仅完整cliffBLPMips／坏尾／来源／旧Key已确定的经济单级BLP1-JPEG转原私有source，原级与像素baseDigest冻结、不额外解码验证；registerTexture尾接raw/inputHeld并回inputKept，外层可变refundInput仅成功减K。R=cap(raw)、P为已付选中RGBA、M=source元数据256上界＋descriptor，R+M<P才移交；新增只付M，K=min(inputHeld,R)输入转留，R-K从P平移，兑现后退P-(R-K)、外层退H-K，净R＋实际metadata，原256MiB域／fork回退保持。stock传nil/0、duplicate／普通RGBA返0；8×8黑RGBA因P=256且M>=256自然不经济，GroundFallback与cliff.go原检查不改、不加尺寸guard，同Key去重安全。sourceMip实际header quote、强slice只读／DocClose／作者／Save／lease合同保持，原图Save0。

[R86w](R86w-GROUND-FIRST-USE-PLAN.md)不减导入完整decode／坏尾／旧Key／来源验证，只将已Take可信单级Ground JPEG的实际decode／FWcopy延到已有draw消费；Apply仅发布已验证逻辑目录；四同key、无candidate覆盖且为当前pending Ground JPEG时，本次不预建或发布该物理binding，实际draw首用再创建，stage不得改当前scene或调用sceneTexture热化。其物理错误由Open／Apply移至Capture，原RecoverRequired／同Doc恢复与旧flight／作者／Save写集保持。terrainAuxiliaryBytes已计view.bindings与textureBindings实际map，historyFrameSource owner window串行并使quote失效，后续guaranteed作者请求先重报再lease；帧原本也建binding，不另造帧专项预付或预算框架，原最大JPEG／GEOS workspace覆盖且串行，未改产品预算。

[R86x](R86x-COLD-SOURCE-SHARING-PLAN.md)几何Borrow仅显式内部只读共享，原Export深拷及输入／旧snapshot隔离保留；所有生产读者不得写或append，强Go引用／slice保活，不增lease／owner。客户端ground紧凑只在原经济资格及真实归档来源满足后进行，map／空来源／stock／非JPEG／多级cliff原路；完整原mips、坏尾、旧Key及ResourceSource/SHA不以紧凑body替换。额外Q+M先预付，兑现实际source／descriptor后退旧P与metadata差额，inputKept=0、外层退全H；Q>=R或峰值不足退回现整raw路径，不新增失败，M仍256＋descriptor、原256MiB域与fork回退不变。按原sourceMip解选中槽，不依连续MipCount，不改原文件／作者／Save／packet／恢复；只改私有保留表示，不泛化原成员共享或加预算框架。

## R45 Game KRTX原生wire资源与保存合同

[R45计划](R45-GAME-RIBB-NATIVE-WIRE-PLAN.md)使ordinary／真实岸浪的Game二进制来源以同一8B策略完成报价、编译及完整资源装配。可能存在不同reader解释的纯FX不得借错缓存；同一Game实际源仍按原RuntimeSourceKey共享PRE2原型／CRT，不额外抽随机数。现有候选／身份／预算、同Doc暖恢复与旧flight强门保留；本轮不承诺同源两reader并行运行，尚未实现。

计划在R44独立输入上只将两个现KRTX的header改为mode2／3，保各自两8B键和其余模型正文，事前独立冻结原包、完整期望和成员审计；[持久测试夹具的静态审定](../tmp/r45-game-ribb-native-wire-20261029/root/independent-fixture-and-selection-review-r0.json)不代替HTTP单次原包及保存审计输入的事前冻结。主实例完成作者／Undo／Redo、同Doc暖恢复及同身份新帧后Save1；独立核真实写集、未写MDX／MDL成员与原包保护，再用同EXE新PID冷开保存副本核作者、资源及新帧，冷Save0。不把静态图、Ready或冷开称为逐对象slot数值；该合同已审定，尚未运行。

## Game RIBB KRTX的资源、作者与保存合同

[R44合同](R44-GAME-RIBB-KRTX-PLAN.md)只给实际Game+RIBB的ordinary／pureFX／mixed／真实derived显式RibbonTextureSlotDomain1及最外RT1；RS／RV／PV在内，无RIBB／Legacy为0。R44形成时same raw且仅RT轴变化不拆typed／Runtime／Shared／canonical／cache／prototype，pureFX双顺序canonical0＋值view1；R45可能存在reader版式分歧时按[上节](#r45-game-krtx原生wire资源与保存合同)分定义与缓存，不拆同源PRE2／Runtime。retainModelSourceOrder／sameEffectCatalog与全部snapshot／pub／source域门保。

每真实pose的QuoteTextureSlotWork按slot3 compiledCount在原c.work加一次，与RV／RS／PRE2／GEOS scalarWork合守2^24且先于begin；无pose不加。原preF／anchor／global代、构造ID／CRT／RNG时机不变。冷010双窄表、111同ID首次F0及默认完整PRE2 Snapshot保持；普通objects与已发尾／live／retired／半失败门不弱化。pending／warm／reframe不重推进pose／Advance／PrepareScalar／Stand／KRTX或UV；可做必要无状态几何Sample／按Eye重排，View只取已接纳status.View。

合法输入复用R36、canonical反斜TGA经公开MPQ／Document全文回读、完整DOO／Profile／Scene绑定及七列CLIF／Native／Pathing／Terrain／Special／Materials／双policy／Manifest；维护按旧根bridge／planTerrainDelta后完整Plan.NativeAfter／Surface／Blight接纳，不造flags／Universe。候选失败保已提交作者和错误，不冒先行globalStep／hook全tick回滚，不把旧图标新revision。

HTTP只mixed2504→2536、Ready2608→2640各加32B合法KRTX（mode1／gid−1／两8B键），plain2092与原171B PRE2／三RS144B等全文保。26总／24正文／2内部、8作者、512B前缀，无新成员／作者；三brush仍r40-shore-plateau，原Material0两层纹理保持，GEOS grid不冒RIBB UV像素。复用R43有效run-r1及四PS，R28-r0／R26-r1／R16-c-http精确父链；新helper实际metadata和四长度门先静态对齐，保全文重建／旧171B门，不抄ticks。

同轮跨Doc32仍R005空、R006／R008仅Asset／ModelSourceKey；map texture来源进入canonical给两字段事前依据，各Doc Profile／Handle／playback强门不变，不从got扩例外。主四态289×7／UndoRedo／M／Scope／P1／暖恢复／完成新帧后Save1＋独立26成员审计；同实际新EXE新PID只冷开最终redone／P1／资源／控制并完成新帧、Save0，2PNG查看／2StrictStop，不冒GUI Close或冷复演作者历史。公开Speed0仍拒，短正增量后pause；公共无逐对象slot／UV读面，精确值／有限面积由三pose独立CPU／GPU承证，State接纳和PNG不冒原Game gold。下文旧轮输入长度仅用于各自合同。

## Game RIBB 三scalar的资源、作者与保存合同

[R43审定合同](R43-GAME-RIBB-SCALARS-PLAN.md)在实际Game+RIBB的ordinary/真实derived/pure/mixed上显式RibbonScalarDomain1，RS1在RT1内、RV/PV按实际存在在内；无RIBB/Legacy为0。同raw单RS轴不拆typed/Runtime/Shared/canonical/prototype，pureFX双顺序canonical0+值view1，retainModelSourceOrder/sameEffectCatalog加新域强门。新raw自然重建身份，不把跨轮摘要原值相等当要求。下文旧source仅述内层。

| 接纳点 | 本轮合同 |
|---|---|
| 源与实际层 | 普通kind4准入/执行分域；不从loader未知char、Node或GEOS ScalarState猜新域。保原MTLS0两层/RIBB原两层、GEOS mat1可见Layer2/隐藏3与所有纹理来源。 |
| work与候选 | 三scalar QuoteScalarWork按compiledCount、每真实pose一次入原c.work，与RV/PV/旧QuoteUpdate及GEOS scalarWork合守2^24，先于begin；构造/false-pose不加。实际write异常q和Node0窄消费者错误沿typed Unsupported/Abort，所有已提交作者保留。 |
| 失败阶段 | Freeze与两完整快照/目录/metadata成功才接纳该候选；不能声称此前globalStep/CRT/已发生hook整tick回滚，不把旧完成帧标新作者revision。 |
| 普通作者 | 合法R36母本、DOO/Profile/Scene完整consumer正前提，真实Apply/Undo/Redo保Handle/资源；纹理以消费canonical反斜TGA写入并在公开MPQ/Document回读全文。 |
| 真实derived | 完整七列CLIF/Topology/Ramp/Native/Pathing/Terrain/Special/Materials/双policy/Manifest；Doc.PlanMaintenance沿旧根桥接/候选，完整发布Plan.NativeAfter/Surface/Blight，末核同Doc/Order，禁止私造flags/Universe。 |
| 010→111 | 沿R42两窄render资格保构造ID/RNG时机、首次F0/同ID绑定，default PRE2 Snapshot完整；ordinary、已发旧尾/live/retired/半失败强门保持。 |
| warm/重封 | 两实际SnapshotForRender冻结点不增机制；pending/新Scene/reframe不重推进逻辑pose/Advance/PrepareScalar/Stand或三scalar。renderer可必要无状态Sample/按Eye重排，唯一authority仍已接纳status.View。 |
| 保存/冷开 | Save不写F/hint/执行域/pose史；同EXE新PID只冷建保存后作者/资源/最终P1，不复演主作者四态。作者保存与运行候选失败边界分开。 |

HTTP仍26总/24正文/2内部、18原正文+6新增正文、8作者与512B前缀，0新member/作者/资源。plain2092整保；只mixed2360→2504、Ready2464→2608，各加KRHA/HB/AL三×48B和inclusive，keys0/1000/mode2/gid−1/tan0，端值分别原12/8/1与1/1/1。原171B PRE2/KP2V/KRVS/KRCO/52B物理/Node/PIVT/SEQ/GLBS/MTLS/TXAN/TGA/其它chunk整保，三个brush StrokeID仍r40-shore-plateau，不为截图改物理。

完整32字段跨Doc差集仍R005空、R006/R008仅Asset/ModelSourceKey；map Ribbon/PRE2纹理来源写canonical给两字段事前依据，RS1共同采用不扩大其它差异，各Doc Profile↔Handle/playback/序列页强门完整。主四态289×7、UndoRedo、M/Scope/P1原000/111、同Doc暖恢复/完成新帧后Save1+独立26成员审计；Written/正文ByteChanged分层核W3E/WPM，内部attributes单列。相同新EXE新PID核最终redone/P1/资源/控制后新帧Save0，2PNG/2StrictStop。

公开Speed0拒绝，短真实正增量后pause；公共Layer0不冒Layer2或逐对象KRHA/HB/AL数值，静止strip IndexCount不冒目标像素面积，State/旧图不替新帧。来源/CLI/PE/App/实际构建输入、PID/创建/session与Doc/Scene/Token/Simulation/Sample/Camera/Environment/receipt各门保持；R26父入口精确r1，不全局换r0/r1或复制旧工具ticks。数学/有限面积由独立CPU/GPU证明，HTTP仅按实际读面与保存冷开承证。

## Game RIBB Visibility的资源、派生与保存合同

[R42合同](R42-GAME-RIBB-VISIBILITY-PLAN.md)使实际含RIBB的ordinary／derived在可信asset和真实Publish显式RibbonVisibilityDomain1；无RIBB／Legacy为0。RV1在现PV1外一次：GEOS RV1(PV1(N2(S1(M3(L)))))／pureFX RV1(PV1(N2(L)))，无PRE2去PV1。CompileRibbonGame仅准入；同raw物理typed／Runtime／Shared／canonical／prototype保持，pureFX双顺序canonical0＋view1，retain／catalog再比新域。

KRVS每真实pose一次QuoteVisibilityWork入原c.work，K=sum compiledCount，和PRE2／scalarWork先守2^24再开始候选。原preF／clock／global及CRT／ID／RNG构造时机不变，无新RIBBF。pending／warm新Scene／reframe不重推pose／Advance／PrepareScalar／Stand或KP2V／KRVS；renderer可必要无状态Sample／按Eye重建队列，实际View继续R41已接纳status.View。

010构造未posemixed的PRE2与RIBB同时按窄render资格排除pristine冷项，普通objects和已发布旧尾／活尾／retired强门保留。PRE2默认Snapshot完整，显式SnapshotForRender不改Input；真省才同Digest包72+8N，完整预算不降。010→111原ID首次F0，不提前绑域／迟构造，不删renderer身份门。完整Native→Pathing→TerrainRuntime／Special／accepted Surface-Blight与双policy／Manifest恢复、合法R36 ordinary及三族完整slot保持。

HTTP保26总／24正文／2内部、8作者、18原正文与512B前缀；仅mixed2312→2360／Ready2416→2464，各加48B合法KRVS，plain2092全保。原PRE2171B／KP2V、节点／PIVT、MTLS0两层、GEOS mat1可见Layer2／隐藏3、TXAN／TGA及其它RIBB属性不改。三个brush StrokeID仍r40-shore-plateau；来源metadata独立冻结，不从got回填。公开Layer0不冒Layer2或KRVS数值，静止条带IndexCount不冒目标像素。

跨Doc完整32字段差集仍R005空、R006／R008仅Asset／ModelSourceKey；Asset为真实canonical键，map texture Binding.SourceKey依Doc来源写入canonical是两字段事前依据，原30字段与每Doc Profile↔playback匹配严格。主四态289×7／UndoRedo／M／Scope／P1／暖恢复／新帧完成后Save1＋独立26成员audit，Written／ByteChanged分别只W3E／WPM；同新EXE新PID冷开只核最终redone／P1／资源／新帧和Save0，不复演作者历史。两PNG／两StrictStop，Speed0拒绝，真正速增量后pause；Save不写F／hint／执行域状态，不用Ready或旧图替新帧。

## Game PRE2 Visibility的资源、作者与保存合同

[R41审定合同](R41-GAME-PRE2-VISIBILITY-PLAN.md)使正式ordinary与实际derived在有PRE2时显式Visibility1，Legacy／无PRE2为0；CompilePRE2Game仍只源准入。完整source为PV1(N2(S1(M3(L))))或pureFX PV1(N2(L))，只外包一次；下文旧M/S/N source视作内层。canonical0物理FX缓存、同raw Definition／Runtime／Shared／prototype保持，不新cache suffix或运行State／clock／公网DTO。恢复retain／catalog除原完整键／纹理／来源门再比独立域，错误域不借same key暖迁移。

普通无RIBB独立F只随真实anchor／global代及成功Publish接纳，mixed沿原node preF；派生保water本地时间与逐GLBS。F/hint与System／对象/chunk候选共同接纳，Abort／预算失败不动旧根；pending／暖新Scene／reframe不重新推进逻辑pose／Advance／PrepareScalar／Stand／KP2V，renderer可必要无状态几何Sample／按Eye重建queue。普通作者Transform／UndoRedo／代际退休沿原事务，隐藏不删作者或原Live。完整恢复Native→Pathing→TerrainRuntime（实际Water／Special）→accepted Surface／Blight及双policy／Manifest保持，普通用合法R36母本，派生三族完整slot不缩。

R41 HTTP保持26总／24正文／2内部、8作者及18原正文；仅三model raw为2092／2312／2416B。plain0新增PRE2 ObjectID1/parent0，mixed0新增PRE2 ObjectID2/parent0，各含319B record＋8B chunk＋12B pivot；Ready原node2/parent1只加48B KP2V。原Ready171B物理体整保、life2／headTail2，不采用早期life8／Head-only；原R40 MTLS0两层、MTLS1可见Layer2／隐藏3、TGA／TXAN与原节点保持。公开Layer0不冒Layer2或KP2V数值。

同轮跨Doc32字段事前差集为R005空、R006与R008仅Asset／ModelSourceKey。R008新增PRE2的map纹理Binding.SourceKey实际写canonical，origin含SourcePath／BaseSHA，所以Asset允许差有源依赖；下文R40形成时GEOS-only的Asset相等要求不套R41。其余30字段严格，各Doc播放Handle→Asset／Source匹配，同Doc历史／warm完整身份稳定，不从got增例外。

主流程原四态289×7／P1真实000及其它111／4096WPM／后继M／Scope／History／UndoRedo／同Doc暖恢复，完成新帧后Save1并独立26成员audit；logicalWritten与ByteChanged分别只W3E／WPM，DOO、三model、TGA、未写正文与内部布局保新输入。相同EXE新PID／创建／session／新Doc冷开只核最终redone/P1、真实新帧Save0，不重演作者四态；两PNG及两StrictStop。公开Speed0拒绝，短真实非暂停正增量后pause才证出生；总Live和PNG不冒同sample逐对象Visibility读面。SaveAs不持久化F／hint／执行域状态，State接纳或旧图不代新帧，全部功能状态只见唯一当前表。

## Game TXAN的资源、宿主与保存合同

[R40合同](R40-GAME-TXAN-PLAN.md)为本轮审定合同，实施与验收状态只见唯一当前表。所有Game GEOS含无TXAN／default统一M3，canonical承接实际完整键，source为N2(S1(M3(L)))、cache material-v3；原S1／N2 tag、ParseABI2／ClassicABI1与同raw Shared／Runtime／物理FX保持。pureFX仍node0 canonical＋N2(L)view，不套M3/S1；旧M2不登记暖迁移或alias。新raw实际变化应自然重建摘要，不冒跨轮相等。

host按完整{Asset,Source,FullKey}接纳ScalarState／Result和publication；同Doc fresh保clock／RNG／FIFO／应保运行体，pending／新Scene只重封attempt，不重做逻辑pose／Advance／PrepareScalar／Stand。renderer可无状态Sample冻结输入，新Doc／同EXE新PID资源冷建。恢复须Native→Pathing→完整TerrainRuntime（水图带真实WaterBinding）→实际SpecialUniverse，再读accepted Surface／Blight同步各视图；写普通作者须真实双policy／Manifest，不能仅Cold Prepare或Native即冒完整接纳。

ordinary用合法R36(true,true)，derived用R36(true,false)单SEQ0..2000与三族各一真实slot，不向R33传effects/ordinary矛盾组合或删完整槽门。作者Transform／UndoRedo依原事务，新TXAN／矩阵／UV／proof／状态不新增DOO/W3E/WPM writer或history；接纳前失败保旧根，B失败保已接纳bundle及旧图身份，旧flight按真实引用退休。

HTTP事前26总／24正文／2内部，保8作者、18原正文和512B前缀；三源各增508B，保MTLS0/RIBB0，复制完整76B／两层材质为MTLS1给GEOS mat1。Classic共4层：原MTLS0占全局0/1，MTLS1的Layer2可见，绑TexID2/TXAN0/Coord0、alpha1；Layer3保原Texture1/TAID-1/alpha0而隐藏。RIBB仍消费MTLS0原2层；mixed为RIBB-only，Ready才同时有PRE2/RIBB。新4×4非均匀TGA82B及Ready两finite identity KGRT原raw保持。公共ScalarObservation只Layer0，不冒Layer2数值；实际目标层按源层ID由CPU/GPU证，独立minimal夹具的合法Layer1保持。HTTP只按M3完整身份／新帧／可见纹理模式承证，0新DTO或矩阵readout；直接wire与更正依据见[R40日期附记](R40-GAME-TXAN-PLAN.md#2026-10-29首cpu失败后的夹具与实际层id更正)。

同轮32字段差集仍R005无差、R006仅Asset/ModelSourceKey、R008仅ModelSourceKey且Asset相等，不因跨轮M3/raw变更扩例外。主四态289×7、P1/4096WPM、后继M/Scope/History／暖新Scene→完成且Present PNG→Save1→独立26成员audit→StrictStop→同EXE新PID/创建/session/新Doc cold Save0与第二PNG→StrictStop。logicalWritten与ByteChanged独立各只W3E/WPM，DOO/8作者、所有未写正文与内部布局按事前规则核。State接纳、旧暖实例或Layer0读面不能替代实际目标层数值和完成新帧；未知特殊UV texel／正常Close/device-loss仍不冒已验。

## Game普通GEOS排序源的资源与保存合同

[R39合同](R39-GAME-GEOS-SORT-KEY-PLAN.md)建立六finite主extent→私有中点／内部IEEE→同普通／派生producer→24B／原排序与实际draw。R40目标canonical承接M3（内含R39 M2），source为N2(S1(M3(L)))，材质cache v3；S1／N2tag、pureFX N2(L) view／canonical node0槽及同raw SharedKey／RuntimeSourceKey／prototype和构造随机保持。SourceAssetParseABI2与ClassicCompilerABI1分域，无新宿主业务State、作者字段、clock或保存writer。

现完整Asset／Source／FullKey目录决定同Doc fresh重绑资格，保已接纳scalar carry／publication／时钟／FIFO及旧flight真实退休；pending／新Scene只重封attempt，不重新推进逻辑pose／Advance／PrepareScalar／Stand；renderer仍可消费冻结结果作必要的无状态几何Sample，并按当前Eye重建队列。M1／M2旧材质语义不迁移到M3，新Doc／同EXE新PID按资源冷建。主extent／排序IEEE不写DOO、W3E、WPM或history，作者外部WORLD／Camera资格不扩，失败继续保作者及真实旧帧身份。

R39形成时公开流程沿R38四态289×7、M／Scope／P1／4096WPM、UndoRedo／暖恢复、Save1／25成员审计、同EXE新PID冷Save0／两图两StrictStop，只补plain0透明层与两资源extent，保8作者／18原／5新增／DOO全文；R40当前26成员及资源变化按上节。保存逻辑Written与ByteChanged分别核W3E＋WPM，所有未写资源保全。profile仍32字段与原允许集，不混同比较旧轮或从got加例外。HTTP只按现读面承证，数值／可见排序另由CPU／唯一GPU证，不反索Game拥有V3 Undo／Save机制。

## Game节点域的资源、作者与保存合同

[R38完整旋转合同](R38-GAME-NODE-ROTATION-PLAN.md)沿同Node1把KGRT数学与KGTR／KGSC交Classic、独立PRE2和共同publication，不新宿主业务State、作者字段或clock。N2完整键／source／节点cache后缀保持，内层材质按R40承接M3（内含R39 M2）；正式GEOS canonical随完整键改变，pureFX仍canonical node0物理槽＋N2(L) view，各按{Asset,Source}登记。同raw SharedKey／RuntimeSourceKey、typed／纹理／prototype与构造随机共享不拆；先过源资格再借槽，真实目录计元数据，同域warm不重计。无N1↔N2／M2↔M3 alias或暖迁移。

实例域资格进入原候选，PRE2首目录／cache写前绑定，半候选不能换域；host接纳前失败保旧系统／目录／RNG，接纳后B失败保已接纳bundle。pending／新Scene只Freeze重封新attempt，保原pose／矩阵与scalar State，不重复Publish／Advance／PrepareScalar／Stand／抽数。fresh同Doc目录联合核实际域、v2完整定义／来源／slot；旧flight／retired emitter／ring仍按真实完成／引用边界退休，不能只凭NodeDomain1复用旧语义。

普通DOO保defaultSequence，岸浪保construct／clone后一次Stand；原水时基、Next15／FIFO和R34／R36 scalar preF／hint不变。same-source作者更新沿原事务保持应保运行根，新代／换源／真实shore重建按原事件冷建；新Doc／同EXE新PID重新正式装配，不搬旧实例资格。KGRT、矩阵、粒子／环点、NaN／Inf不新增DOO／W3E／WPM writer或Undo条目，外部作者WORLD／相机资格不放宽。

R38形成时公开闭环复用playback／camera／Ready／capture，0新DTO或控制：两个ordinary真seek到qZ见证，派生Ready曾用finite KGRT-Max keys生成内部NaN；R40的Ready改finite identity按新raw独立期望，不沿用此旧分类。height四态／P1／后继M/Scope／UndoRedo／暖恢复及保存冷开原链保持，成员变化按上节。HTTP不冒节点域／矩阵bits出口、全部Time相同或原机配对像素；预算与结果只见计划及唯一当前表，历史R37不重写。

## Game标量的作者与保存依赖

[R36 local cursor合同](R36-LOCAL-SCALAR-CURSOR-PLAN.md)将left纳既有opaque运行State和同一逻辑候选，不增加作者字段、文件writer、Undo条目或FX原型。原source／generation不变的更新和同Doc暖恢复保应保hint；换源、新generation及实际新建shore按原事件冷建。接纳前失败保旧State／hint，接纳后B失败保已接纳bundle，重封不Prepare；即使可见BodyKey相同也须保存新State。

公开验收先真正seek0，再仅真实时钟跨1000、自然loop后仅pause到[500,1000)；warm／四态／后继M与P1保历史。Save1独立全成员审计后StrictStop，同EXE新PID冷开Save0并真正seek同T触发F0重选，不能用同帧no-op或旧暖State冒冷建。hint、F、播放控制不落DOO／W3E／WPM；保存写集和完整未写成员仍按原作者净变化及事前输入全文核，不反索Game拥有V3的Undo或Save机制。

[R34完整合同](R34-NATIVE-SCALAR-PLAN.md)的运行carry／preF不是作者字段，不写DOO、W3E、WPM或history。正式Game普通／mixed／岸浪资源显式用新scalar策略；Add／真实重建新generation冷建，Remove／UndoRedo沿既有对象事件创建、退休或同代更新。same-source变换保state／F，真实opacity改变在旧raw上重包且生成新结果，不清F；source／FullKey变更不借旧carry。ScheduleBuild／Water／Shore实际新实例仍在原构造后一次Stand，未受影响实例保原，不泛称所有维护不重选。

scalar候选与既有效果目录／RNG在同一逻辑接纳点提交，之前预算／资源／CPU失败保旧根；之后B Prepare／GPU失败保作者和已接纳bundle数值，旧图保旧身份。重送只重封当前attempt，不能再PrepareScalar／推进clock／抽数。固定只读Scalar投影须绑定冻结逻辑pose与outer帧，不能以新作者revision替代真正Ready／capture。

同Doc暖恢复在fresh同FullKey资源上重绑旧不可变state／result，保clock、controller、FIFO与完整tail，不从新GPU Sampler冷建；新Doc／同EXE新PID冷开必须按资源重新建立。保存沿既有独立归档审计与原地图只读、全文未写成员保护；运行态不成为新writer。公开验证复用原四态／M／Scope／P1、DOO历史、恢复、Save1及新PID冷开Save0入口，不加opacity控制、派生seek或Game不存在的Undo／Save机制。具体实施与验证状态只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 既有作者与派生合同

Stamp作者谓词与End正文谓词分开：root净7B、Native已知对／已知值的四作者mask、有效special尾或真实sticky Ground／Cliff append决定AuthorChanged／Noop和最多一次revision；中间叶触及不自行增版，各Stage用同一最终GroundStamp。End只保整stroke净points、真实Native作者差或实际有序special replay原语；header／Created／marker／RNG-only不造空entry，special有序树即使端点同态也不能仅靠端点删正文。Native-only扩展限新BrushComposite／其ordinary私有子程序，旧Water／Ramp不泛改。原H容量、active高水位、End lease、唯一Final与actual归账继续覆盖真实proof正文；M trace、P descriptor、Plan.R和B／C恢复内存分域，不拿H信用替代。

保存仍写支持布局的完整W3E头／7B、真实DOO有效尾和已触及WPM；Native运行28B、marker warm正文、逻辑P与时钟不新增文件writer。NOTH实际热M与dirty8／后继独立consume用于显示／调度顺序，不能写成单位导航或PathModel覆盖。Mode1空rules按同源00值语义表示target／query，不把非空外注或Mode0精确时步列本期必修；R25的Save／PNG／同EXE新PID冷读须依其计划各过真实门，不能由源码合同推为已验。

2026-10-27：[R24／0.17.4](ACCEPTANCE-0.17.4.md)完成其限定验收。[历史预算](R24-HISTORY-BUDGET-PLAN.md)覆盖当前Apply／DOO／笔刷／special／UndoRedo／End：普通history与redo正文按真实capacity计D；Stamp预留End maps／目标slices／排序／新旧目录共存，End兑换lease不双收。空Begin／净零保固定事务头lease但不造不存在entry／目录；失败保stroke与已提交Stamp、quota／memo／RNG／Sequence。Undo只移动cursor，不退redo存储，原分支clear与64MiB quota语义保持；actual D/H归账不提前改accepted根或撤CP／tail Peak。

R24未改保存writer；真实HTTP按原Height Begin／Stamp／End→Undo→Redo完成，完整289×7B事前投影H0→H_AUTHOR→H0→H_AUTHOR及四次后继M／Scope／强Receipt新帧通过，实际Save0／PNG0／冷重开0。后继WPM不冒新的作者7B真值，本轮没有新增保存／冷开或图像查看证明。旧qualified DOO必然nilPlan的必修前提已由[源审](../tmp/r24-history-budget-root/coordination-r0/doo-noplan-premise-review-r15.json)撤回，仅保该qualified成功尾／呈现／恢复本轮未额外验。

2026-10-27：前版有限已验[R21／0.17.3](ACCEPTANCE-0.17.3.md)。height/raw作者即时P0兼容guard保持，warm built真实0100 M同步到P1／touched；同Doc恢复保该暖根，Save1 Written及ByteChanged均W3E＋WPM，真新PIDPC=P1／touched=false、Save0／PNG0。H0／PC前态来自事前冷Build规则，未按got选择；low6／selector1反馈、Save3净差、触及与执行键分开。完整目标继续active，R18旧S0只W3E结论仅保前版历史。

R22只做[交付证据／offset分域纠错](R22-KKWE-DELIVERED-EVIDENCE.md)，不改作者、历史、保存、版本或GUI。W3E Center冷导入／非对齐映射及现有局部作者保存已在；5F37A0的special全表格偏移不能由普通DOO Transform／special.Reset替代，其完整父流程未知。没有新增全图地图平移API或对应HTTP验成。

2026-10-27：前版已验[R18 C-1／0.17.2](ACCEPTANCE-0.17.2.md)的V3兼容行为。正向高度保当前四层／计数／touched／diff／saved及最近实际WPM；已有dirty、纹理和历史真维护仍按当前高度刷新，未按最后工具在Save writer省写。S0仅Written W3E并保原盘D0，S1 Written W3E＋WPM=P1，两份完整审计通过；暖恢复保P0，新PID首开S0按现V3冷规则建PC=P1／touched=false，磁盘仍D0，Save0／PNG0。[R19纠错](R19-CALLBACK-DOMAIN-REVIEW.md)撤回由同步对象回调推出原history即时层0的解释，不撤回这些真实保存／冷读结果，也不声称完整调用图没有WPM副作用。

前版已验[0.17.1／R17 A-1](ACCEPTANCE-0.17.1.md)，地表blend与object／blend分组修复沿原局部texture派生和Undo接线。根真实HTTP一次单stamp使point36仅byte5由7变0，Undo恢复7；完整289×7及4096 WPM匹配，两次新帧通过，Save0。该版A-1未改作者格式／保存写集，未跑SaveAs或保存新PID矩阵；不以HTTP两张整PNG相等代表恢复。

前版[0.17.0／R16](ACCEPTANCE-0.17.0.md)作者与保存边界沿用，以下结果保其形成时事实，本批未重跑R16。普通RIBB生命周期沿现DOO Add／Transform／Remove／UndoRedo及CAS／memo；Transform保同model代与已出生world带，销毁再Undo走新clone。运行环／lastTick／F／GLBS不入作者历史或保存；新PID恢复作者／冷定义，不要求复现旧暖phase。

根[原五包类型](../tmp/r16-resume-20261026/root-coordination/typecheck-session-r1/summary.json)和[补充两包类型](../tmp/r16-resume-20261026/root-coordination/material-types-session-r1/summary.json)通过；补充两包是原集合的受影响子集。[CPU／race最终归并](../tmp/r16-resume-20261026/root-coordination/session-r1/cpu-race-final-union-r1.json)各100主／140子全部最新pass、0skip、无DATA RACE，来源保持；按主Run重置旧子项后分批归并，不是重新一次全跑100或整仓测试。100主＝29新／71直接旧，原98加已有R6Cliff和FrozenPacket主，新增主声明0。

[唯一GPU r5](../tmp/r16-resume-20261026/root-coordination/gpu-session-r5/summary.json)ready=true、exit0，1主pass／0fail／0skip、sourcePreserved=true；使用事前[input-freeze-r4](../tmp/r16-resume-20261026/root-coordination/session-r1/input-freeze-r4.json)的46模型／280控点／12组／182 FacingReferences，实际5copy＋N00旧nocapture包提交，G00–G04五图均由根逐张查看。仅两个背景控点XY调整，46源及全部物理槽／面参考保持；50个背景点均经独立闭面排除和至少2.5px边距核对，详见正式报告。

[HTTP主r2](../tmp/r16-resume-20261026/root-coordination/http-main-session-r2/result.json)PID206760完成初始8种profile全Ready／Editable（含R005）、14作者动作、7PNG、memo／CAS／暖恢复／跨Doc和Save1；[同EXE真正新PID冷开r3](../tmp/r16-resume-20261026/root-coordination/http-reopen-session-r3/result.json)PID208248完成最终9条ordinary／7种、1PNG和Save0。8张图均1280×780且根逐张查看；原包和主／冷audit-save均通过。全部自启PID已严格身份受控停止，不冒正常GUI Close／device-loss。

唯一Save逻辑Written为DOO／WPM，独立ByteChanged仅DOO；W3E完整7B恢复且未写，WPM正文原样但逻辑重写，DOO9条、普通字段／特殊尾／512B前缀／其它成员保真。R004已由冻结remove删除，最终冷目录必需7种；旧reopen错误要求8种的失败原件保留，c-http-r3只改两方法按initialProjection／finalProjection取事前必需集，R005仍实际Ready。attributes已写checksum仅消费布局，不声称独立有效性。

[父材质补充r2](../tmp/r16-resume-20261026/root-coordination/session-r1/material1-freeze-r2.json)只准普通CModel的rawRenderMode0／1，保原word、layer／GEOA／KMTF／KGAO，不加白化／Unshaded／Blend／排序分支；0x2及组合0x3仍typed拒绝。原102加两份授权直接旧测试共104必需路径＝A26／B29／C49，B4条件未启用；不扩其它factory、父材质位或TerrainSource专用静态消费者。

[build-session-r2](../tmp/r16-resume-20261026/root-coordination/product-build-session-r2/build-result.json)的已测EXE为20401152B、版本0.17.0，实际来源为`a75852e98c10deb784f0475536c6a8ef17c75738`加构建时已录18项dirty；首实现提交为`6f0da4d2772c2c69b22be20869a9413f49634c84`。[最终生产选源核对](../tmp/r16-resume-20261026/root-coordination/session-r1/final-product-input-review-r1.json)的2103项路径／大小／mtime全未变，不计算文件hash；后续维护提交不能替代实际构建来源。

此前category-C有序Place／Remove／Reset、显式TargetTypeID／V3原子位移、层清退、真实后继Build与特殊尾写出保[0.16报告](ACCEPTANCE-0.16.0.md)。R16失败／原证／具名夹具与r3冷开工具修复见正式报告；[停工交接](HANDOFF-2026-10-26-R16.md)保历史。

完整War3真实渲染1:1与KKWE真实编辑总目标仍未完成。零售逐帧1:1、未覆盖场景／factory的实际输入与lit FX最终灯域、其它父材质位／factory、PREM／附件／局部灯／完整环境天气／实时昼夜、外层visibility／cache、普通B桥top、special全表偏移所属完整父流程、Go heap／driver峰值与正常Close仍未闭合。已交KKWE样本状态与图像不再笼统列缺证；地形编辑及验收继续HTTP／MCP，不恢复已取消的新GUI编辑要求。

## 当前作者矩阵

| 操作 | 当前完整链与已验来源 | 保存及未闭边界 |
|---|---|---|
| 连续手势 | Begin固定设置，Stamp有序即时发布，End/取消结束，一手势一外层历史；[0.2](ACCEPTANCE-0.2.0.md)及后续工具 | CommandID幂等/CAS、StrokeID/Sequence、Noop/Redo分支/预算整事务；外层粒度是V3设计，不冒KKWE完整Ctrl+Z树已证 |
| Raise/Lower/Plateau/Smooth/Noise | low14、松弛/完整halo、地表/法线/bounds/receiver/cliff/water/special直接派生；五工具含135水/邻水约束及真实岸浪生灭；[0.14](ACCEPTANCE-0.14.0.md)；[0.17.3](ACCEPTANCE-0.17.3.md)作者即时P0、真实0100 M后刷新WPM；历史8000仍独立 | Open登记on/off，规则和实际所需资源预提交核验；Noise每选点一次共享随机、忽略Shift；原水字/flag不由此开放 |
| raw `edit.Height` | 保既有干陆/完整局部halo及memo/CAS/Noop优先级；[0.17.3](ACCEPTANCE-0.17.3.md)作者即时同保P0、后继0100 M更新 | 不冒原5A6020工具，不借历史来源修复放宽水域写入 |
| 普通texture | 原palette普通纹理与variation、地表及四层pathing联动；[0.3](ACCEPTANCE-0.3.0.md)；[0.17.1](ACCEPTANCE-0.17.1.md)有限tag分档／局部笔画与Undo新帧 | GroundID按完整原表首匹配，固定variation0..31或-1随机；A-1未改作者格式或新增保存合同 |
| 荒芜 | 干陆置清、真实选图/完整7B/局部显示/pathing/历史/恢复/保存；[0.8](ACCEPTANCE-0.8.0.md)/[0.9](ACCEPTANCE-0.9.0.md) | ShowBlight仅显示，不改作者；任意荒芜高度与未闭混合域仍拒绝 |
| 普通cliff五算子 | 降两层/降一层/匹配/升一层/升两层及完整水尾/湿层min/135；完整Cliff头首匹配/真append、作者/派生/历史/保存；[0.15](ACCEPTANCE-0.15.0.md) | 原资源universe与逻辑头分域，不按预冷资源预追加作者头；其余组合不由此泛化 |
| deep/shallow | 原三缓存/三段有序作者、单外层revision与Order span、完整7B/WPM/水/shore/PRE2、历史/恢复/保存；[0.15](ACCEPTANCE-0.15.0.md) | Water正文仅CliffID，无任意水位/WaterID/seed；首次ensure与最终flag分域，暖Undo全干保Created/phase |
| native/composite ramp与材质 | 原生0/-1、完整N、keep/ground/BLIG/NOTH/NOTR、合法append、logical cold/维护/Scope与恢复；[0.12](ACCEPTANCE-0.12.0.md) | 作者表与BuiltPalette/执行缓存分开；append可纯表变更，作者revision/保存头变化但不造空历史；Undo不缩sticky表 |
| 已载普通DOO对象 | 合格经典模型增删/位移/旋转/缩放、空间桶、footprint/bshd事务、实例时钟/恢复，以及普通RIBB完整作者闭环；[0.3](ACCEPTANCE-0.3.0.md)/[0.4](ACCEPTANCE-0.4.0.md)/[0.17](ACCEPTANCE-0.17.0.md) | Profile须全部真实消费者准备且可编辑，不再限pathing=none；DOO保版本、原行/字段和Special尾。未支持FX/未知资格明确拒绝 |
| special热作者 | C类place/remove/reset、显式TargetTypeID/V3原子位移、层清退、原序历史/Build/保存冷开；[0.16](ACCEPTANCE-0.16.0.md) | 非首origin公有句柄拒绝；Place拒绝/None为Noop，Reset失败整笔回滚；特殊尾无普通Angle/Scale/Z |
| 桥面、原点与其它空间组合 | 普通B桥属于普通DOO，ground树不代表top；Center导入／非对齐映射已在 | 普通桥top、区域独立作者与未覆盖组合仍未闭；special全表格偏移的完整父流程UNKNOWN，不新增地图平移协议。R15不新增SurfaceQuery，岸浪不写DOO作者 |

WPM是编辑/保存派生，不是单位导航产品；单位/物品只按[R90](R90-KKWE-EDIT-SCOPE.md) R94放置到地面，不提供物编属性修改（用户2026-11-01定）；整游戏UI/脚本不自动扩入。地形作者及验收继续HTTP/MCP，已有GUI保留；已取消的新GUI编辑要求不恢复。

[R14／0.15](R14-WATER-AUTHOR-PLAN.md)已完成受支持闭环。Cliff头采用V3 sticky-prefix，实际完整头/7B/WPM和唯一Save经独立审计；Native未知字段在实际Before/派生/保存需用时拒绝，原盘保全不能补运行未知，未知W3E布局未支持。

## 原子事务、资源与暖态

A唯一管理作者正文、历史、原包、派生与保存，C后台准备受信规则和CapabilityManifest并适配B。完整拟变更、实际松弛/halo、pathing增量、随机事务和预算先规划/预检，再一次发布作者页、贡献和历史。Apply/Undo/Redo都受相同政策约束，公网无rules上传或bool授权。

TerrainPolicy消费同Doc实际调用期View和同体TerrainPlan，不保留借用、不重入Doc、不做I/O；B独立核完整7B净证和派生闭包。DirtyShoreline仅描述潜在查询域，真实岸浪建退沿有序SchedulePatch.Actions，H7读取核前后实际所需族；缺必需消费者在作者提交前拒绝，无关潜在坏资源不误卡合法干图。

scheduled历史的Topology维护Kind不代替原笔画身份。Document封存HeightMaterial/Topology/Ramp/RawHeight/Water/Unknown来源及真实Origin，普通点历史回放已封记录，special按父/子组hot0原语和origin首匹配回放；仅高度/材质来源且完整7B合法可走水高度消费者，普通cliff历史须真实CliffTail Origin才授水尾，不能仅凭净低14或History bool放行。Plateau首stamp同高仍走原松弛尾，135可合法归一化未标水邻点，Shift不能绕过。Deferred作者不抢PN，Plan.NativeAfter与AfterSurface.Native同根，后续维护再生产normal。

进程共享KKWE随机事务已在0.9/后续工具接入，失败不消费随机，成功原序消费；不再沿用旧文档私有seed1说明。公网无seed后门，不能由实际结果倒造golden；跨PID绝对随机相位及现场种子值不属于已验保证。

作者成功而Apply/绘制失败时保作者与错误，旧图不标新revision；恢复重放真实有序尾/检查点，不重发作者命令。模型播放/暂停/倍率/seek只改运行态，不增作者revision/历史或写DOO/W3E/WPM；场景暂停同时冻水，模型控制不重置水相位。

## 四层贡献与影子

- pathing四entry为selector1/2/4/8、mask ff/ff00/ff0000/ff000000、shift0/8/16/24。Save selector3投影前两byte且含0x40抑制，不是无条件OR。Units只属层4/临时8，不新读/编辑Units或冒完整游戏runtime。
- 原WPM独立保存；冷层从完整W3E、DOO、terrain/pathTex/水/特殊footprint/边界等真实资源重建，不能从合成WPM反推layer1残差。保存按格增量：派生没离开打开时基线的格保原字节，原手工WPM只在编辑波及的格被派生替换；作者净Undo回到基线的格写回原字节。
- bshd固定bitmap按实际对象资格与顺序拆挂。Position（含仅Z）/Definition先移旧后加新，纯Rotation/Scale不改bitmap；ShadowOnly不因主mesh不可画丢影子。3bit热饱和保原行为：8重叠删1热236、剩7冷238，不能改宽计数强求热冷一致。
- dshd是显式`shadow.bake`（编辑R100）的caster资格，普通Add/Delete/变换/Undo链不自动bake；不得仅因该bool拒全部对象编辑。显式烘焙按当前地形与全部dshd重算整张SavedSHD，一条历史，SHD与原包不同时才进写集；未烘焙时SavedSHD保原字节，receiver和bshd独立。

## 保存写集与保护

R15采用V3 sticky canonical：未触真实special结构时保原尾；首次真实结构接纳后按5F39E0当前runtime原序/count/type/+4/XY写标准尾，inactive不写回，latch不Undo。Place原准入拒绝/None为Noop不flip，Reset失败整笔回滚；失败/CAS/prepare/memo不翻模式。Definition.AuthorKey是runtime canonical编码键，Doc有效尾键在PreserveRaw仍为原tail，SavedTailKey只随成功Save推进；三键不可混名。完整独立审计与新PID已核非零raw+4/重叠/非C冷记录及inactive不复活。DOO纯encoder归C，保存选择/历史/Dirty归A。

| 成员 | 当前写出规则 |
|---|---|
| W3E | 在支持的标准布局内保完整头/作者表及7B未改位；合法append改变表头/长度，不写28B运行结构或法线/point id；未知尾部布局拒绝编辑 |
| DOO | 普通作者继续保原版本、未编辑行/掉落与未知字段；未触special结构保原尾，触及后按有效canonical尾写出。RuntimeAngle不自动改普通作者Angle，特殊尾也无Angle；[0.16独立审计](ACCEPTANCE-0.16.0.md)核整尾及普通entry保护 |
| WPM | 打开时记每格派生基线与原字节，保存只写派生相对基线变化的格，其余格保原字节；尺寸／可玩区变化与原WPM缺失或无效时整份重派生。保存序列化前在worker内补完未处理的分笔寻路维护（上限2分钟，渲染阻断或超时拒绝保存），写出的WPM对应当前作者状态 |
| SHD及其它成员 | SHD只在显式`shadow.bake`后与原包不同时写；其它成员未获对应编辑/派生授权时保原字节；不能因“地形编辑”泛化全部writer |
| 未知成员与512B前缀 | 原包保全，写集外独立审计；不丢用户数据或用新包重建替代保全 |

序列化后与原包成员逐字节相同的写入一律丢弃，WrittenMembers不报（地形笔画Undo回原后的WPM、地面／崖表纯重映射的WPM同此）；整图重排文档的基底是旧布局，跳过这一步照写。

A.SaveAs在工作线程持操作锁，State/查询可并行读Saving，不持作者State锁执行大图I/O；活动手势拒绝，忙状态ErrBusy。C提供ProtectedPaths，拒原地图、客户端归档和文档基底，失败不标saved。验收副本只写bin新路径，scratch只写tmp，不覆盖既有产物。

[0.16独立审计](../tmp/r15-20261026/root-coordination/audit-save-main-r4/audit-r0.json)中，唯一Save逻辑WrittenMembers为DOO/W3E/WPM，独立ByteChangedMembers同为三者；逐层核完整头、289×7B、4096格selector3、完整特殊尾、普通DOO、其它成员和512B MPQ前缀，同EXE新PID新Doc冷开通过。shore/PRE2本身仍是运行实例，不因其维护新增DOO/W3I/SHD作者写集；本次DOO变化来自真实special作者。

## 持续有效的原生纠错

| 裁决 | 约束与直接依据 |
|---|---|
| V3-R04 chunk bit8 | [同work原始转储](../../../war3dll/work43_v3_kkwe_readiness/ida/n1-20-tick-mask.txt)在条件下读取chunk+77 bit0并调5E8830，反证旧“无读者”；[R11原体纠错](../tmp/r11-candidate/b-readiness-r0/candidate-r0.md)另证5E87B0/5E8830是WPM六贡献，5E8B20是PathModel诊断叠加，不能统称岸浪或据此删派生 |
| V3-R05 Undo树 | [最后输入链](../../../war3dll/work43_v3_kkwe_readiness/notes/n5-kkwe-input-lasthop.md)外层仍有语义待对照，内部group不证明N+2次Ctrl+Z |
| V3-R06 DOO版本 | [writer](../../../war3dll/work43_v3_kkwe_readiness/ida/n4-01-doo-writer.txt)由a3选版本，[doodad serializer](../../../war3dll/work43_v3_kkwe_readiness/ida/n4-02-doo-vtbl.txt)有v8 item表；不按文件名硬定7/9、8/11，不缩全部42B或把byte37泛称skin |
| V3-R10 WPM与荒芜 | [原常量/caller](../tmp/r2-20261023/a-edit/tables-callers-r0.txt)、[footprint写者](../tmp/r2-20261023/a-edit/leaf-567ec0-r0.txt)：5E7BC0分配清零、54A650区域对象通知，不是通用WPM重算。荒芜writer disk0x20/选图与其它伪id分开，按后续实际工具闭包授信 |
| V3-R17/18 影子 | [Undo原链](../tmp/r2-20261023/a-edit/undo-chain-refs-r0.txt)、[固定bitmap合同](../../../war3dll/work18_boundary_oracle/shadowgate3-contract.md)支持显式dshd/热bshd分域，不重烘焙或强求热冷相同 |
| Smooth原核 | [n3-03-tools](../../../war3dll/work43_v3_kkwe_readiness/ida/n3-03-tools.txt)同Stamp先读旧输入到scratch再写，不是Stamp内部Gauss-Seidel；事件之间才累积 |

原裁决编号和其余引用保在[时点研究基线](RESEARCH-BASELINE-2026-10-22.md)，该文旧“当前R3”等状态不作为现状。D-01保渲染/目标域纠错，现行接口见[INTERFACES](INTERFACES.md)。

## 后续完成判据

每个新作者域须连同真实资源、全部子动作/随机顺序、消费者、局部渲染、历史/恢复和写集整体实施验收。R12 Noise、R13岸浪/PRE2/水域高度、R14深浅水/普通cliff水尾及R15特殊地形热作者及R16普通模型／通用shore RIBB已完成各自受支持闭环；未覆盖组合与完整目标仍未完成。

历史报告与已封阶段计划保形成时失败、未执行门和关闭依据，不反写通过；当前未收口阶段计划维护合同及唯一状态表引用。历史入口见[施工索引](CONSTRUCTION-PLAN.md)。文档维护只做静态核对，不冒产品实现或新增功能验证。
