# D-01：当前渲染行为矩阵

当前可见普通网格首次需要的编码贴图可按原绘制需求去重、最多四路CPU并行解码原所需mip；全部完成后宿主顺序登记。热帧不重复解码，原源只读，GPU失败仍保未登记编码源。选级、像素、采样和绘制顺序不变，不预热全场景或将CPU准备称为GPU完成。

普通存活且无RIBB的DOO，如果编译可用动作仅一条非循环Birth且区间非空，默认循环展示该装饰特效，避免播完停在全透明末帧。私有预览方式不改原序列Flags或保存数据；显式逐对象动作/seek恢复源非循环规则，场景暂停、速度、global及同Doc恢复保持原锚。多动作、Stand、单位物品、派生效果、RIBB与预置死亡外观不适用此默认政策。

节点向量与共享标量的Hermite插值按左Value×h00、左OutTan×h10、右InTan×h11、右Value×h01配对，保证端点和零切线恒值成立。修正旧R37/R34实现的右端值/切线权重错位；Bezier、线性、四元数、时间与选窗保持。实际原图D09Z的XY缩放恒1，仅Z随全局曲线变化，不通过停动画或改默认动作隐藏失真。

普通DOO消费SLK/物编的maxPitch/maxRoll和采样半径，完整摆放矩阵为T*S*Rz*Ry*Rx，再换轴到Y-up；负限制形成固定倾斜，正限制按实际地表三点法线限幅。零倾斜保原快路。倾斜只属渲染派生，DOO作者角度/缩放和保存格式保持；正限制实例按实际采样角点做局部更新，地表H7尚未由维护发布时保旧姿态，维护接纳后才更新World。实现与验证见施工计划当前状态。

预览CPU准备可与上一当前帧的宿主提交重叠，最多一个候选。逻辑轮按真实时间推进，未经owner确认的pose不进入活状态或GPU参数序号；相机/编辑/恢复等新意图优先原同步准备，可见新帧与真实Present身份保持。不得以重复旧pose的呈现次数冒位姿提速，性能同时报告实际Present与pose率。

普通对象的冻结可见集按完整Slot/Generation查询；稀疏页只表示存储方式，不缩小身份域。晚过滤可只遍历具有实际PRE2/RIBB定义的隐藏对象，仍保两族原相对顺序、可见性摘要字流、完整快照/代次检查和20/24队列前缀；不扩大至派生模型或独立光源。scene/View成功变化才替换选择，旧选择和旧帧只读。

普通Game RIBB在没有实际灯光、可视事件及已解析附件/PREM模型消费者时，可沿实际对象剔除做屏外预览降频。按正条带寿命一半设1～250ms节拍并分16相位；首次、相机变更、入镜、作者World/Opacity和播放控制变化立即真实发布，入镜前补到当前时钟。屏外RIBB仍有完整渲染收集及相机依赖消费者，因此仅同相机版本可延期。屏外条带/混合PRE2允许时序近似，旧视觉取样时间如实保留；有其它CPU消费者及岸浪/派生仍走原更新。无pose冻结可复用原VisualKey，当前Frame/Clock/State身份摘要保持，不放松来源或GPU退休边界。

屏外非RIBB普通模型可只计算全部CPU效果根及祖先，网格独有节点不提前求值；粒子、灯光、附件、PREM和可视事件的位置/时钟保持原消费。可见网格使用完整节点姿态和原GPU蒙皮，覆盖范围扩大时先完整Prepare；部分结果不得用零矩阵补齐冒完整结果，也不得交给Classic可见采样。

第三十七批普通非RIBB PRE2驻留合同允许GPU独立出生随机和现代浮点近似，但保持速率/寿命、发射形态、头尾/图集/阶段颜色与缩放、深度排序及可见材质效果。可见逐帧、屏外250ms/16相位及入镜先补算保持；GPU直接模拟并生成可画粒子，不保一套CPU全量模拟。来源退化或设备不支持时使用原CPU路径，派生实例/RIBB不在首次迁移范围。暖恢复须接续真实粒子/seed/Serial，不能把重新冷生冒原暖态；施工与实测状态只见施工计划。

屏外延期的PRE2不因其它发射器写参数而复制其状态；原CPU路径实际更新仍沿原参数、出生/积分/TTL及可见补算。小头与参数状态、粒子池各保原只读/首写边界，旧快照和真实GPU退休不变；稀疏分离本身不改变粒子视觉算法。

路径/荒芜资格中的R/S坡道汇总可省未标记角的A/B邻域分类，物理悬崖和真实坡道仍按现有完整规则形成结果。该省工不改地形几何、坡道朝向/高度或渲染资源生命周期。

纯地形或同源对象变换不重建未变化的效果实例。普通World/Appearance在独占值列更新，粒子、附件/PREM/事件续态保持，下一真实发布读取新父姿态并生成新身份。空岸浪调度保原记录和前缀接纳；有真实新旧岸浪实例仍按原顺序构造/退休。未发生FX事件时不重标旧系统或旧快照，可见新帧和GPU退休要求保持。

普通发布可复用冷建的播放锚/目录关联，真实每帧Time、世界/相机、节点/标量/粒子取样及预览节拍保持。CPU关联复用不代表GPU节点计算已实现；当前顶点蒙皮仍消费已准备的矩阵，CPU效果消费者和旧帧资源生命周期不变。

预览随机流只在ProcessRuntime首次构造时从作者流已提交状态分出，随后独立推进；粒子等随机形态允许与原单流穿插结果不同，保同类视觉及FX内部消费顺序。编辑期间宿主可继续准备已接纳作者版本的帧，不把笔内状态冒新revision；作者提交后的Apply/完整新帧和真实GPU退休仍是命令完成条件，暖恢复不重置预览续态。

同宿主的模型准备结果确认可直接更新当前bundle重试标记，避免已准备帧在呈现前等待无关作者计算；不提前标记Present，不以旧sample冒新revision。失败重送、scope延期、暖恢复与GPU真实完成/lease退休保持，实际视觉取样与播放时钟不变。

普通效果复用本次节点准备已核的时钟与来源，屏外延期与入镜补算政策保持；发布序号判断不强求矩阵摘要，无真实绑定的附件根不进入采样遍历。真正的节点/粒子/附件/事件顺序和完整Info摘要仍按实际消费者生成，不改变可见效果资格或GPU退休。

普通节点/标量可在没有其它逐帧CPU消费者时与PRE2共享屏外250ms/16相位节拍，无PRE2的普通动画也适用。可见、首次、World/Opacity或播放来源改变及暂停/挂起都先真实更新；延期期间保持实际取样Time/LastPoseStamp和独占冻结正文，入镜前完整准备。RIBB、实际附件树、PREM、光源与有效模型事件消费者仍逐帧。该合同覆盖下文第二十三批时期“节点/标量仍逐帧”的阶段边界，具体实施与验证只见施工计划。

普通模型的场景工作列表可随成功对象事件或View.Revision重建，同目录复用对象/来源与可见资格。该整理保持原场景提交序和完整输入过滤：屏外无RIBB的空收集路径可省，屏外RIBB及实际可见对象仍读取本帧输入；可见性摘要沿原字流，灯接收槽继续按当前世界状态选择。工作列表由renderer私有持有，不改变外部剔除选择和旧帧资源寿命。

普通非RIBB PRE2采用可见逐帧、屏外250ms/16相位错峰预览；首次、暂停/挂起及播放来源改变立即发布，进入视野前按上次实际发布以来的累计增量更新可画快照。累计增量仍沿原0..0.5s单步处理，屏外粒子相位/存活量不再要求与逐帧运行相同；不永久省略效果。节点/标量及RIBB、岸浪、附件、PREM、事件派生仍沿原更新路径，旧快照和GPU资源退休保持。该当前性能策略替代下文历史阶段中的屏外逐帧约束，实施与验证只见施工计划。

性能阶段的地形调度视锥点积采用Go float64逐项中间值，保原float32落点、CornerSelection、六面顺序及有限性／符号门（+0拒绝、-0接纳）。允许近边界末位差异，不再模拟64位有效尾数，不加epsilon或扩大驻留范围；普通DOO声明盒与GEOS晚裁剪仍是各自既有范围。实施与验证状态只见下方唯一状态入口。

PRE2池继续按原两次f32乘法及1.15倍公式计算实际槽数，内部容量在真实增长时与槽数一致，不再向2次幂取整；参数降低不缩现池，原随机释放及退休继续适用。出生槽/free顺序、粒子运动和实际快照不变；容量统计与完整逻辑摘要反映新的真实cap，此分配策略不作原生1:1承诺。

轮次、版本、修复进度及验证结果只维护在[唯一当前状态表](CONSTRUCTION-PLAN.md#当前状态)，本文件维护渲染合同与已验能力边界。[R25](R25-COMPOSITE-BRUSH-PLAN.md)一个组合Plan保最多五真实叶及连续Native／Surface／Order前缀，B按完整root封装一次Apply、一次flight／packet及原三CP／四外层尾生命周期。M使用真实560280回调的clear／set与对应Native时点，不新增A全图marker根，也不把marker10直接当几何隐藏；既有561840边界LUT与真实shade draw消费者继续分域。


## 当前视觉目标与岸线影子

渲染为编辑提供可正确观察的结果；阻碍开图、待编辑对象不可见或妨碍结果判断的问题及时修复，罕见兼容、全图库巡检及轻微偏差不作编辑阶段的统一前置。当前以综合性能优化为主，渲染与编辑能力随优化就近完善，整体视觉不明显失真即可；不以复刻原生算术、随机序列或逐像素相同为完成条件，现有资源身份与旧帧生命周期仍保持。内存以实际占用优化，不用内部字节预算拒绝资源或绘制；CPU／GPU对象的真实引用、旧flight、来源和帧身份照常保留。已验旧轮次中的预算条款不再定义现行内存准入，当前合同见[接口](INTERFACES.md)。具体阶段只见施工表。

贴地 image 同置 AboveWater／WaterAlpha 时，只对实际湿角点用深度 LUT alpha 调制，干角点保留图像自身透明度（顶点 alpha=1，记录色另由 tint 相乘）。水面高度、绘制次序及只置 WaterAlpha 的行为不变；全干 cell 继续沿既有 V3 政策跳过，避免增加陆地重复影子。依据 [work45 附篇十二 B-2/B-3](../../../war3dll/work45_v3_consistency_audit/12-R93至R115格式解析与应用复检-2026-11-05.md)；实现与验证进度只见施工表。

SPN可视事件按实际资源依赖递归冷准备，移除旧的“一层展开”政策；循环边沿已有加载栈具名，非循环兄弟保留。同路径、纹理／队色及Game域相同的完整资源不再按SPN深度拆身份，旧32出生／128存活限制、出生序、各自时钟和事务／旧帧生命周期保持。声音描述保诊断及坏SNDS拒绝，但不以未播放声音阻断视觉模型的编辑资格；其它真实未支持项沿原门。

Game原生二进制入口对已发现的静态GEOS坏轴心采用冷边界兼容：至少含一GEOS，无PRE2／RIBB／ATCH／PREM／LITE／EVTS，全部视觉节点均为无TRS轨且低8位flags为0的Bone／Helper时，PIVT非有限分量置0、有限分量保留。该政策避免无动画模型因无用轴心整件漏画，显式保留“模型静态轴心修复”诊断；不改源文件、不放宽结构坏读、非静态／FX轴心或Legacy入口，也不增加每帧校验。

声音及已经完成的法线重建、静态轴心修复、源TextureID／纹理白替代属于已处理诊断，不能单独写入普通Profile缺消费者原因；资源／路径／投影等资格与真正未支持的组件、附件／PREM／事件子资源门保持。岸浪仍沿既有三类子资源只取消单项的政策，六诊断也不取消整槽资格。PREM粒子子模型未注册事件回调有work45附篇十二D-7依据，不据此自动加画。

普通GEOS／PRE2／RIBB最终纹理名为空时，共用默认可替换纹理：11为Cliff/Cliff0，31为LordaeronTree/LordaeronSummerTree，32–37为AshenvaleTree/AshenTree、BarrensTree/BarrensTree、NorthrendTree/NorthTree、Mushroom/MushroomTree、RuinsTree/RuinsTree、OutlandMushroomTree/MushroomTree，均在ReplaceableTextures下。已有源路径、对象显式覆盖与队色规则先执行；正常名沿既有TGA／BLP派发、sampler及内容共享。此为参考HiveWE的V3兼容政策，31夏树不冒原生已证。

未识别的空路径绑定沿1×1白替代，记“模型源值替代”并说明原replaceable及未绑定事实，不做空路径I/O或伪称实际文件缺失。逻辑来源含原ID及sampler信息，保诊断但不误阻普通DOO编辑；坏读I/O与取消仍走各自错误，不丢整件其它几何。PRE2 ownID与TEXS、RIBB源层身份不合并。

对象类型目录只列定义，不提前构造全目录的模型／纹理；显式`profile.prepare`只追加选型资源，保当前场景、地形、播放和已存在对象。准备不修改DOO／WPM或作者历史；真正放置时仍走完整作者、局部寻路／投影派生、Undo／Redo及保存依赖。变体编辑使用已准备模型来源，替换目标实例且保当前Scene；仅Flags变化沿现消费并保同来源时钟，不引入未知的显示／阻挡／Z语义。本轮不开放Life编辑或生命变化，原地图Life与已有静态外观保持。当前实施和实际验证见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

区域和地图镜头是静态作者数据，metadata-only更新保持当前Scene、视口、对象和时钟，仍需呈现作者新revision。区域天气接已有地图天气预览开关：开启时按当前作者目录刷新其私有发射器，保显式天气及关闭后的原宿主输入；关闭时不自动播放。地图镜头修改不跳视口，不增加区域框／gizmo或环境声音。合同见[R93](R90-KKWE-EDIT-SCOPE.md#r93当前施工合同2026-11-05)，实际验证只见施工表。

## R86au V3仅场景初始化边界

[实施计划](R86au-SCENE-ONLY-IMPLEMENTATION-PLAN.md)只跳当前V3无消费者的legacy字体／光深预热和独立Color／Depth／Framebuffer；未请求FW默认路径保持，请求不可运行中切换。保廉价SetupRenderPass、真实swapchain／fallback／global UBO及Scene target／pipeline／bindings，水、模型透明、地表／对象阴影、局部灯的原Scene消费不受该资格裁剪。

场景输出仍向已acquire的真实Images提交，空包不造新revision，resize／最小化恢复、旧flight／lease退休与正常关闭沿原链；已acquire后录制失败的故障清屏／present及partial-init关闭不顺带改写。源码链保持不等失败组合已实测；API AllocationSize／Free返回不等物理resident／driver库存／Private，不预填净省。实施及实际验收边界只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## R109 普通DOO通用声明盒边界

[R109合同](R109-DOODAD-DECLARED-VISIBILITY-PLAN.md)只补Game普通doodad／destructible自身GEOS／PRE2／RIBB的raw MODL声明门，保原signed有效scale／原点／0.1短正跨度修正／f32落点与严格2D再六面规则；原GEOS实际AABB晚裁剪仍随后执行。两种范围不同而不能互代，不新增全部视锥剔除，不归一反号或硬编码Type／slot／路径；无头及非普通来源保原域。

声明头／普通来源位在同源、共享定义、canonical、CP及冷暖／热构造中完整保真，成功view冻八角XY外扩256／六面，坏绑定仍失败且旧包不变。声明盒在视外的普通对象，其自身GEOS／PRE2／RIBB记录收集时即不入20B／24B队列（只计Collected），前10000项只按场景序对剩余记录截断；此前屏外对象先占满前缀再被筛，梦之神域默认机位一个普通模型都不画。只筛自身绘制输出，不扩派生／flattened LIGHT／GroundSplats／clock／模拟／懒载／停tick；ShadowOnly原主draw门、正常材质／顺序及R107 arena／GPU页所有权保持。

真D041原七float首Radius，声明盒正序；[work45 附篇十二 A-1](../../../war3dll/work45_v3_consistency_audit/12-R93至R115格式解析与应用复检-2026-11-05.md)已撤回旧“原生／KKWE必剔除”结论，并与既有原机黑面提交证据对齐。不能再把强制剔除D041当作渲染修复；通用包围盒保留。黑矩形实际成因是摆放世界矩阵的缩放次序，见下节。原图／Dalaran两实际图核正常对象与FX无明显误剔，阶段只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 普通摆放世界矩阵次序

War3摆放世界矩阵为T*S*R：先绕Z旋转，再沿世界X/Y施加DOO缩放×DefinitionScale；非等比XY缩放且角度非0/180度时与常规T*R*S不同。依据为Game运行时slot6019实例矩阵（[work45附篇十§3.2](../../../war3dll/work45_v3_consistency_audit/10-动态取证进展-2026-11-04.md)：局部X→世界+Y×52、局部Y→世界-X×14），本地[HiveWE math_operations.ixx](../../HiveWE/src/utilities/math_operations.ixx)注明同一次序。`sceneimport.ObjectFor`按此生成World；EffectiveScale、声明盒（局部盒×有效XYZ缩放＋原点，不含旋转）、平移与换轴不变。

刷刷刷原图受影响35条。D041 slot6019／559由此成为南北向渐变带，与759／2016合成四边暗框，落在岛屿间空处；旧V3把这两块排成东西向横带，压在花园石墙和左侧岛屿上，即此前的“D041黑色遮挡”。同图D05S花园栏杆由断口／双柱变为连续单柱接缝。单位／物品`UnitItemObjectFor`沿用旧式，暂无同类原生证据，未改。验证范围见提交说明，不冒原机像素或全图库巡检。

## R106 地形局部灯首查询格边界

[R106合同](R106-TERRAIN-LIGHT-CELL-PLAN.md)仅让chunk族在同一1024格内复用首个真实chunk的原XYZ排名：XZY取X／Z，按`floor(f32(f32(512+axis)*0.0009765625))`与两轴uint16完整键定位；保起始角点采样、原choose、4096灯与各域八槽／DNC额度。同格共享max额度前缀，Terrain／Unit仍独立截取；逐chunk行／追加顺序和旧flight不改，地表／shade／blight／崖坡／水／静动态贴地图沿原chunk入口消费。

每Prepare新建localLightFrame是本政策失效边界，模型／FX所属实例锚不扩；未复刻原生模型／地形全共享collector、完整首query顺序或灯池代数stamp。1024格边仍可能变色，不承诺全灯池视觉或D041修复；实际图有改善且无明显恶化才接纳，CPU槽不是像素，阶段只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## R103 DNC配置两键选择边界

[R103](R103-DNC-PROFILE-PLAN.md)限定`[Misc]ScaledAnimTime/DayHours`按基础四PROFILE文件首值、MiscGame→campaign→map逐键覆盖，各层读首token；公共INI先行读者对同两键保首见，避免合法重复在到DNC前被拒。非目标键／section仍原冲突错误，TerrainZFog原链及消费者不改。

两标量沿原DNCCompileConfig／定义身份／snapshot／暖恢复链进入真实灯采样，胜出坏值不补后token或低层；不改序列选择、相位数学、小时／global、CLight、Fog、renderer／shader或公共输入。CPU实际Prepare冷暖与新Doc分层证明配置和snapshot，正式常规图不冒冲突输入像素；历史R68／R72／R73计划及验收不回写，阶段仅见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## R102 普通LITE源Type纠错边界

[R102合同及追加更正](R102-LITE-TYPE-GATE-PLAN.md)按已交GxuLight+4 writer保Type0点光、非0方向：raw采样点保原world×pivot，方向取原负第三基{-m6,-m7,-m8}、不加平移／pivot且不归一化。ABI3沿原盐分身份；设备pack阶段对非Point非零方向每盏单位化一次，保raw输入与Point位置；零方向原ambient为V3兼容，不当作微软原生保证。旧全点光为R89c形成时政策，历史验收不回写。

五轨／颜色／强度／visibility及原XYZ→XZY桥保持，只在现renderer灯表pack补设备归一，不改评分／槽预算、shader／DNC／R101 FX灯域或新建存储。D3D9允许raw非单位Direction而在设备变换时归一，故r0的blue255只承原V3实现，r1规范目标blue159，原raw长度2与ABI3不改。CPU原采样／新设备pack、GPU真实三Type及正式常规图分层，不冒完整原机设备灯组、全部CLight或精确像素；阶段只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## R101 PRE2／RIBB局部受光政策

[R101合同](R101-FX-LOCAL-LIGHTS-PLAN.md)按既有受光资格给PRE2／RIBB接所属模型slots，普通及岸浪／附件／SPN／PREM自身owner共用原模型选灯与Unit八槽预算，直接push八槽，不占chunk行、不逐粒子或条带点重选。原生FX消费当时设备槽，尚不能证明全部递归／纯FX继承细节；本政策不冒完整原机复刻。

保PRE2材质disable bit0、RIBB逐层Unshaded及全局Lighting门，原DNC、法线桥、颜色／alpha、blend／队列／模拟不变。PRE2保现NativeCamera正交View门、projection×VIEW quad／normal／geomhash，内部push96→112B追加八槽、state.z=count，并用每页64B inverseView UBO(binding8)恢复world点，逆与origin从冻结View求而非Eye，binding7沿现灯表；RIBB用现world顶点，push32→48B追加八槽、textureState.z=count。64页／4KiB只限逻辑payload，PerFlight的FW实际复制／对齐、资源头与driver另计，不冒真实GPU上界；沿原预算与owner Destroy／退休。weather适配112B布局及合法7／8绑定、slots／count0，cfg9仍不受光。旧flight及同帧灯前缀冻结沿原链。

R80／R83的旧“不做”按形成时保留；旧原图FX计数和R95 Unshaded实图均不代局部受光。目标分支由定向GPU明显色差与Unshaded／关灯控制承证，正式原图一PNG只承正常显示；实际实施／验证范围只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## R99 动态UBR局部受光政策

[R99设计](R99-DYNAMIC-UBER-LIGHT-PLAN.md)仅将动态GroundSplatUber与现静态image受光政策统一：各自实际裁剪覆盖cell中心采用同一归chunk公式，取Terrain DNC方向灯占槽后的局部灯前缀，沿R97共享排名／冻结行。static／dynamic原覆盖不同，不改mesh／nx／UV、不承同矩形跨chunk一定同灯；不强拆，Atlas、+1、一run、原顺序／页保持。SPL／FPT含水上保持原有灯域与无新增局部灯、+2／pass／UV，不从UBR外推。

此为V3视觉近似政策，CTerrain UBR逐记录灯状态C14仍待证，不冒work72 R01对三类的旧宽建议已证。实际receiver分支由定向GPU承，正常原图不代原机像素／全覆盖；实施和验收范围只见[当前表](CONSTRUCTION-PLAN.md#当前状态)，旧报告／gold冻结。

## R92f 无网格可视提供者边界

[R92f计划](R92f-VISUAL-PROVIDER-PLAN.md)补纯视觉EVTS或纯LIGHT的完整Game入口，不要求以GEOS／粒子／ATCH／PREM提供者作资格替身。原分类中VisualCount>0或实际LITE才准，纯SND／unknown仍不出画；共享共同节点、祖先、真实Source／canonical／Game-only cache和默认clock，LIGHT仅补只读序列元数据及纯源根归属，旧五类key／ABI／算法保持。

普通、SPN及附件沿原pose／事件／局部灯消费者，零GEOS可保目录与恢复资格；不造假网格或独立FX系统，不扩PREM粒子子效果／音频／游戏模拟／DNC专用路径。现LocalLights／GroundSplats与受光receiver消费不改管线，灰网格是独立受光资产。实际会话以普通纯EVTS与纯LIGHT两分离区域、键50000前后、固定DNC且Lighting=true承UBR与灯贡献差异，SPN／附件按CPU分层；不把计数或计划当实际draw，不冒全类／原机像素，实施与限定结果只见当前表。

[R94 SPN动作合同](R94-SPN-SEQUENCE-PLAN.md)按已交原生`sub_6F12FA70(child,0)`选择SPN的序列索引0，不按Stand名或随机；现无有效SEQS保-1／一帧静态政策。出生anchor、非RIBB共同pose及RIBB首次seek、一次跨度寿命共用该选择，保pause／reframe／退休与旧包；metadata全局默认、普通／岸浪／附件动作、PREM粒子挑序保持。不扩多层视觉EVTS；销毁回调与可视事件分派不能混同，当前实施／已验范围只见施工表。

[R95 PREM自身组件合同](R95-PREM-OWN-EFFECTS-PLAN.md)扩粒子模型自己的GEOS／PRE2／RIBB／ATCH／嵌套PREM／LITE及纯FX根，保原槽ID／Gen1跨死活复用和首构造随机顺序。死槽已物化整树仍保有／计费但不draw，父池退／DocClose才退；复生只换序列／重锚，不重构种子或清未证carry。出生FrameStart／delta0是V3钟政策；RIBB付实际晚生Quote与联合银行后同帧发表，不因迟帧永久漏短寿粒子，零delta暂无strip不冒漏绘。

427已证粒子不继承父tint／team／opacity：用child白／255及原unset来源，保源材质本色，不猜默认队色；父alpha0／隐藏／未pose门保持。新增PREM-origin附件只入Node／FX／LIGHT，按实例来源过滤initialAttachments与late prepared的可视callback，不改变同源ordinary／shore／SPN附件政策或ParentKind。共享冻结收据统一含实际晚生binding，R92e两夹具各一个128B的expected同步更正；失败仅撤当前pose候选／CRT，不撤此前独立已接纳globalStep。纯EVTS／SND不是本上下文的可绘根，多层视觉SPN不扩；实际范围以当前表与新帧为准，不预填已画或原机像素。

## R77 真实附件与嵌套消费合同

[R77](R77-ATTACHMENT-PLAN.md)已接入非空ATCH.Path的真实child及正常嵌套，空Path只挂点；纯ATCH父可提供共同姿态，不造假网格。父／child各自一次共同NodePose供GEOS／PRE2／RIBB／下级附件共用，沿现World边界换轴一次，child独立clockAnchor和R75有效色，不重乘父World／类型scale。

finite中间KATV按父有效Appearance byte×clamped KATV逐层截断，255得127、再乘.5得63，同byte供scalar与Appearance；非finite失败保旧接纳。KATV<=0、祖先附件隐藏、父有效opacity==0或本级截断byte==0均从GEOS／两FX draw三名单排除子树，逻辑ID／clock／pose／FX继续；GEOA／KMTA自身透明不能当全父隐藏。可见后不重生，不要求renderer token稳定；删后Undo按现add新建child而非复活退休FX。中间GEOS沿现blend消费，FX只承0／1门控，不冒全blend连续淡化。旧岸浪分母／来源／flight与预算保持，冷body只存四定义共同根，颜色绑定独占逻辑view。上述限定附件链已按[0.17.51报告](ACCEPTANCE-0.17.51.md)通过，不再以.50或待实施描述当前能力；不外推原生factory或全部效果组合。

[R92e](R92e-SPN-ATTACHMENT-PLAN.md)扩SPN纯／混源自身附件：普通→原岸浪→SPN出生序、各树源ordinal稳定DFS，ParentKind沿derived；只birth增量构造，不因原作者父移动／删除丢失独立SPN树。已付本帧成本且可late的GEOS／PRE2附件出生发布，未报价RIBB模型及依赖下树沿原次帧边界，不整树延迟漏无SEQS静态附件、不延长父寿命。child沿共同pose／独立clock与原World／KATV消费，finished树退出候选并退休，旧包保持；单一候选预算收窄不clone／回扩、余额0先拒，仍在原银行／唯一接纳点。该新范围的实际实现／已验边界只见当前表，不外推全类或原机像素。

## R76 Game骨0几何的WORLD覆盖政策

[R76合同](R76-NOBONE-PREVIEW-PLAN.md)以V3预览政策准入明确Game节点域且实际BoneCount0的GEOS，沿现`ClassicNoAnimationTree`将真实几何交实例WORLD；不把原MTGC／MATS／GNDX当骨蒙皮，不造Bone／HELP palette或替身。原组字段保冷导出，有BONE及Legacy严格检查不变；HANIM、材质／GEOA／TXAN、NodePose与真实PRE2／RIBB仍采样／发布，几何WORLD不等于把动画／效果置静态。

此政策不证明471DB0／空MTGC的原生WORLD语义；已核空MTGC输入来自全局palette，不能直接推出源骨0行为。旧成功定义、key／ABI及shader／绘制入口不变，既有相机／WORLD／finite／来源／预算／flight门保持。真实受控源的公开Open→完成receipt＋聚焦PNG承draw，CPU准备／几何采样不冒可见；不新增GPU大矩阵或公开矩阵接口。

实际WORLD由C生命周期测试读真实scene／renderer对象；HTTP核DOO作者全值、资源／锚、同身份完成新帧与PNG，不能将作者计算值写成矩阵回读。普通DOO的Z随地形作者跟随（R95，见[INTERFACES](INTERFACES.md#r95-普通doo地面z合同)），暖恢复保动画／资源，Save／新PID冷开沿现链；[0.17.50限定验收](ACCEPTANCE-0.17.50.md)承受控两时点材质／FX及作者／历史／暖保存冷开证据，不外推原生factory或全部stock NoBone。原DotA无本项具名漏例，三条YTlb的LOSBlocker纠错保持；完整覆盖未成，后继附件合同／范围只按施工表审定。

## R75 真实单位／地上物品进入现模型帧

[R75只读预览](R75-UNIT-ITEM-PREVIEW-PLAN.md)的只读准入按[R92b](R92b-ROC-UNIT-PREVIEW-PLAN.md)扩为精确7/9与8/11；每条固定／掉落后扩展／最短长度分别51／12／91B与55／24／107B，交叉pair仍拒。顶层记录经精确stock／w3u／w3t分类接现Scene.Models／Textures／Objects，英雄／建筑同unit producer，地上item独立；marker／未知／模型未显保ordinal及原因，库存／掉落不增实体。不再只用DOO场景分母描述原地图覆盖，也不把units头155条称已显示；实施与验证状态只见施工表。

两有效颜色同时覆盖主mesh TEXS、PRE2实际emitter／TEXS、RIBB各源层要求，TeamColor与TeamGlow读各自真实资源；旧未设色来源保持。异色共享Definition／NodePose／PRE2／Ribbon及RuntimeSourceKey，逻辑来源／实际绑定分开；现不同AssetKey可各持GPU几何，不扩renderer／shader／SPV或去重层。零发射只能证绑定，不冒已出现粒子。

World由原XY／弧度／非等比scale及当前真实surface／静水按本版政策组装，原Z保来源、不叠地高与飞高；图外／无地表用原Z并记说明。冷动作按实际Stand／animProps；HP0且模型有已编译Death序列时沿[R85](R85-RENDER-POLISH-PLAN.md)锁在该序列End帧（选序同R82），无Death保可见默认并说明，不建死亡状态机。热Position更新保原动画／FX锚，暖恢复不重生随机原型或重选默认动作。

受控GPU域为实际公开Prepare的9×9图：两同源unit owner0／1、一个地上item，1scene／1copy／4点红／蓝／白／图外黑。实际DNC／NodePose／run与copy同sample；[path-only r2表](../tmp/r75-unit-item-preview-20261031/b/gpu-expected-r2.json)仅迁受控输入路径，模型／数值／颜色／几何／gold保持，r0／r1形成时表与工具失败保留。[根几何复核](../tmp/r75-unit-item-preview-20261031/root/geometry-review-r0.json)沿r0静态来源，不冒原机pixel gold；运行与图像范围见施工表。复杂地图另核真实目录、地形作者World新帧、暖Save及同EXE新PID冷开；必要关闭源雾形成明确观察状态，不以黑图冒视觉通过。

本轮不含单位作者／导航／脚本spawn／随机实例、type0单位／物品或建筑影子、PREM／附件／一般局部灯。已具备的PRE2／RIBB、天气／雾／显式DNC保持，覆盖全面第一／整体视觉接近第二，不恢复末位或逐像素前置。

## R74 Game普通模型覆盖设计

[R74计划](R74-MODEL-COVERAGE-PLAN.md)优先解合法Game普通模型的父材质整件拒载。C真实资源入口与B现Game注册域同批接受原父uint32，不把ConstantColor／TwoSided／Unfogged／SortPrimsNearZ／SortPrimsFarZ／FullResolution解释成新层状态；Legacy原门保持。A只读三个原生MDL词到原word，Layer Wrap双位不推sampler；实际Unshaded逐层受光旁路、现雾／alpha／blend／cull与独立PriorityPlane保持。

R74的GPU验证以父0／3f两真实源、各lit／Unshaded两GEOS，1scene／1copy四模型点＋背景，黑色线性雾与非白Unit ambient区分父位错误下放；C另真实MPQ公开Prepare，HTTP依[输入r1](../tmp/r74-native-parity-20261031/root/http-input-addendum-r1.json)只改.47原29成员内R006／R008两实际MDX父word，R005保原game NagaBirth来源／Ready对照。实际来源及限定通过范围见[0.17.48验收](ACCEPTANCE-0.17.48.md)，不再列待运行；GPU、Prepare与HTTP各保其真实输入，不外推全部factory或完整原机视觉。

当前目标按种类覆盖全面第一、整体视觉接近第二推进，细微差异可略；FX排序末位与原机逐像素配对不作当前完成前置。单位／物品只读显示按[R75限定验收](ACCEPTANCE-0.17.49.md)保范围，Game骨0源接续R76政策；PREM／附件／一般局部灯／实际对象影子仍分域，已有天气／雾／显式日时不是整类缺画。

## R73 标准DNC真实时钟与逐样本光设计

[R73计划](R73-NATIVE-DNC-TIME-PLAN.md)覆盖当前标准Type1/2／非相机依赖DNC两真实源，geometry-free定义以实际LITE及祖先标根，保原Stand／当前序列选择；不借R74 Camera描述符或PREM错七轨。显式小时经原相位数链、MULSS×1000／CVTTSS2SI及同CAnim int32置钟进入真正LIGHT；global按既有owner独立输入及各源GLBS，非hour换算。clock的NonLooping夹取、loop signed回绕、flags及真实hint/no-write保原语义。

Game NodeWorld已含一次−pivot，随后原mode1仿射点`(0,0,-1,1)`含平移；不用负第三列或w0。A发原XYZ，B共用DNCEnvironment只作一次XZY适配，现ownEnvironment保最终device-equivalent归一化／shader负号；raw记录未normalize不等于最终D3D不归一化。Legacy旧入口／既有R70封存结果保持。

逐sample的双snapshot按InitialScene两来源强绑定和真实FrameInput核验后冻结到同一672B f.uniform，ground／shade与model共享正文并保PerFlight／lease。EnvironmentRevision仅显式控制代；playing GLBS可使同代新sample光改变，不每tick修改scene.environment或再SetEnvironment。现digest已经含uniform／global／sample，不另升Node ABI／source轴或增hash，shader／SPV不改。

唯一GPU设计为同源真实A编译、单scene／单copy三点：Terrain红204、Unit蓝204、Unshaded白255，独立global1500及非零节点平移区分旧12h／w0／global0。C真实MPQ／Prepare与B直接核／GPU分层；标准DNC之外的局部灯、自动世界昼夜、PREM／附件及配对原机视觉仍独立。计划与验证状态只见施工表，不预填像素通过。

## R72 已证输入到现有雾／材质消费设计

[R72计划](R72-NATIVE-INPUT-CONSUMPTION-PLAN.md)把原雾PROFILE的append token链／首索引接到现TerrainFog，Color短首行可从同链后声明续满；基础四文件前值在前，层间仍逐key选整链。既有Table／W-Z投影、颜色／alpha、Unfogged及显示覆盖不改，不重编shader／SPV或重做旧雾GPU矩阵。

Game普通GEOS Filter越界已由现renderer default0；raw4／3原生同槽但来源不同。Shading仅由现UV／descriptor／shader取实际位，新增入口不拒unknown全字；保bit0 Unshaded与Legacy／父RenderMode／RIBB门。B真实四源单scene／单copy五控点承default等价、AddAlpha／Additive及背景，不能把五点都称新旧差异或原机gold；C公开Prepare与B直接Game编译／GPU分层。[.46报告](ACCEPTANCE-0.17.46.md)记录GPU整个入口首过5点；深度推导中逐次V→P／实际预合VP相差1ULP的数学更正不改表／控点／深度序，也不是D16回读或GPU重跑。HTTP Fog层来源差值由CPU真实资源承证，实际阶段只见施工表，旧来源不回填。

## R71 完整Native天气独立阶段合同

[R71计划](R71-NATIVE-WEATHER-PLAN.md)以有序Add／Enable／Remove与明确Host输入消费真实Weather.slk／纹理，保原512格、类别复用／effectID查找、完整引用退出／swap-last、双随机、容量／slot／carry／oldAlive和头尾，不以W3I／W3R文件序或无producer为算法替身。默认disabled／ManagerGate／呈现资格／暂停输入分开；ManagerGate=false既不Step也不画oldAlive，不产生退休，true＋nil可重现旧状态，真正0仍走原0步。

A输出原有序VIEW四角／UV／ARGB／索引，B只用成对投影，独立天气run不入GEOS CRT或按材质重排。原cfg0=9固定Unshaded／NoDepthWrite／LEQUAL，UseFog独立，0xE和实际filter0..5不借PRE2自动位；合法几何IEEE沿现逐顶点安全处置，不称原GPU异常像素已证。[共享层LOD bias裁定](../tmp/r71-native-weather-20261030/root/bias-decision-r0.json)采用原字bf004189的静态链推论，原shader／SPV不改、不重编。

资源依据真正Created／Retired维护，空池／inactive／隐藏不等于删除。旧flight保snapshot／geometry／纹理，真实completion后才退休；同sample的WeatherSampleHash／统计不能将Prepare标成draw或沿用旧非空hash。真实地形H7／坡道／崖变化只重算受影响均高／transform，world oldAlive保P／V，不能平移旧粒子造新高度差异。

固定直接集合和实际分项来源见[.45报告](ACCEPTANCE-0.17.45.md)；GPU两scene／三copy／13检查的r1独立控点修订与原失败保留，不冒全点差异或原机gold。C真实资源读取、B直接同源构造GPU与HTTP生命周期分层，原机视觉／FOW／整游戏随机现场不冒完成；实际阶段只见施工表。

## R70 Game DNC动画RGB消费合同

[R70计划](R70-NATIVE-DNC-COLOR-PLAN.md)仅在正式Game冷准备选择77EFE0的六通道逐f32动画量化，旧KKWE入口／静态RGB／强度／分量序保持；Terrain／Unit不是日夜槽，EditorProfile不决定颜色域。新byte65／旧64自然进入原Environment及672B页／完整frame摘要，不升node v8、source轴／ABI或shader／SPV／布局。

共享两份真实单键MDL的I1／A2异组数据，C经MPQ／公开Prepare核两槽Env，B直接解析／实际Game采样送现renderer；不把gold注入当来源或把B GPU说成调用Prepare。唯一单scene／单图copy三点为Terrain[195,65,0]、受光Unit[0,195,130]两差异和Unshaded白控；模型页合法buffer观察与地表像素／绑定分层，camera不冒回读能力。旧flight／同Doc整Env暖态和原代／lease门保持，真实作者／Save审计／新PID冷建另验。

原固定时刻和采样正文不顺改；R70形成时独立的动态DNC属性0→同实例帧交接已由[R73限定验收](ACCEPTANCE-0.17.47.md)承接，不再列该整段未接入。[0.17.44报告](ACCEPTANCE-0.17.44.md)保R70三包5主6子／11终态及实际GPU两差异／一白控首轮通过的原记录；资源Prepare／GPU／HTTP按原层级分开，原机配对视觉不据此通过。实际阶段只见施工表，完整原生视觉／KKWE未完成。

## R69 Game二／三成员矩阵组消费合同

[R69计划](R69-NATIVE-SMALL-GROUP-PLAN.md)仅修Game合法N2／3全12分量的原生落点：N2为F(F(B+A)×0.5)，N3为F(F(F(B+A)+C)×原字3eaaaaaa)。保成员次序／重复项，不用double链、除3或最近三分之一；N1／≥4／Legacy及现源资格不变。v7完整定义／逻辑source／冷suffix隔离新组正文，NodePose v3、SharedKey／ABI与物理FX保持。

同一公开N3四骨源实际到RigidWorld／VertexGroups两GEOS；Frame0 Tx0，骨1真实DontInterp新键使Frame500 Tx3f2aaaaa。CPU承完整pose／组／normal分路、页／push／run、暖恢复与旧flight；有限KGSC生成的N2内部Inf只承可信CPU消费，不外推极端GPU可见性或放宽外部World／Camera。

唯一GPU按[根事前几何](../tmp/r69-native-render-bridge-20261030/root/geometry-review-r0.json)单scene／单图像copy核六点，四差异点加共同红／背景绿，不冒六点全差异或原机金图。模型页由既有observer同completion／tag／range合法buffer回读，camera不宣称该能力；shader／SPV／布局不变。CPU／fresh race固定三包10主24子／34终态，HTTP沿原自动雾地图承作者新帧／暖Save／新PID冷开，不作组数值oracle。实际消费证据见[0.17.43报告](ACCEPTANCE-0.17.43.md)：GPU函数六点通过，r0汇总后处理失败保留／只读收口，无GPU重跑；阶段只见唯一施工表。

## R68 自动来源到既有雾消费

[R68计划](R68-NATIVE-TERRAIN-FOG-SOURCE-PLAN.md)把真实TerrainZFog逐键胜出的Style／Start／End／Density／Color接入初始EnvironmentFog；Style合法余数0／1／2分别为Linear／Exp／Exp2，源Color四低byte中的RGB供雾混合，源A不改变片元alpha。W3I fog块只保作者／序列化数据，不是Game来源或开关（R85d起它决定地图雾取值，见本段末）；缺键不以None／DefaultZFog猜值，高层坏值不下选。R85c用户裁决雾是显示项：这组值现只作地图雾`MapFog`暴露在TerrainView读面，开图默认无雾；客户端经`terrain.view` `FogSource="map"`取用（[R85c计划](R85c-VIEW-CONTROLS-PLAN.md)）。R85d（V3政策，待原生证）：w3i勾选地形雾时地图雾改取w3i五值，即WE在main生成的SetTerrainFogEx；地图雾取不到不再阻断开图，只记Unsupported MapFog（[R85d计划](R85d-MAP-DISPLAY-PLAN.md)）。

[整批批复](../tmp/r68-native-terrain-fog-source-20261030/root/batch-approval-r0.json)的[实际原文及独立预期](../tmp/r68-native-terrain-fog-source-20261030/root/native-fog-expected-r0.json)给出Linear／Table、3000／5000／0.5／黑色，原相机目标距离约3262已在线性雾段；后续产品三图为显示override前自动source、暖覆盖、冷source，不另换相机或扩GPU公式矩阵。

自动初始按[原生默认分支裁定r1](../tmp/r68-native-terrain-fog-source-20261030/root/plan-draft-authorization-r1.json)选择Table，对应EnablePixelFog初值1及支持TABLE／WFOG的配置；不概括所有旧设备／注册表覆盖。R67公共零值Vertex及显式两种显示控制保持，TABLE仍按冻结投影W／Z求值，既有Unfogged／各draw bit1、雾RGB与alpha分界不变。基础四文件任意冲突只沿项目merge政策，不冒原生已证。

冷构造读取并解析来源，编辑／帧／capture不热读；暖恢复保显示override，保存不写原Misc／W3I，新PID回自动Table与真实源五值。renderer／shader不改，R67三图20点保原.41／5027410来源，本批不新增GPU矩阵；实际新产品HTTP初始图、新帧、暖Save与冷开另承公开集成，不冒原机配对视觉。授权／阶段只见施工表。

## R67 完整TABLE／VERTEX雾消费设计

[R67计划](R67-NATIVE-FOG-EVALUATION-PLAN.md)区分三层：原Game已交RS35／RS140及同五参／有效bit1／NoFog事实；微软D3D9的TABLE片元、VERTEX顶点与W／Z语义；项目虚拟目标固定range关、既有smooth及合法非W-friendly矩阵的确定政策。不将Vulkan能力或公开公式冒原机cap、查表精度或配对像素。自动地图fog两叶、DNC／附件保持独立，不阻本消费者，也不被手动显示覆盖冒完成。

Evaluation公开Vertex0／Table1。VERTEX各顶点取abs(cameraZ)、求式后smooth插值，PRE2直接用现VIEW输入；TABLE在片元按Projection[11]非0取1/RHW，否则取device-Z[0,1]。当前W-friendly透视W等于眼深；其它有限矩阵按原始W／Z项目规则求值，不归一或换单位。None因子1、Linear／Exp／Exp2三式完整实现；TABLE不能插值顶点因子冒片元求值。材质／纹理与alpha test后、blend前只混RGB，alpha保持；LightingEnabled与雾门独立。

实际覆盖terrain、shade、blight、water、cliff、model、RIBB、PRE2八个片元家族。前四沿现恒开资格，后四分别读真实push bit1；Unfogged／filter disable保持，不能以factor==1猜门。共享frame.glsl与PRE2旧重复式统一；672B页不扩，652零、668内部selector0／1W／2Z随真实View／Env冻结。六vertex与八fragment的14份实际SPV全部重编／val，旧包及地表PerFlight／model自有页保原身份，不绕blight SPV自然目录变动。

R67的GPU范围固定1024×256、同scene三copy／20次检查：透视Vertex旧冻结包、新TableW包先完成再旧包完成，正交TableZ第三图；八家族真实几何／效果、Unfogged负控及实际完成／present分别核。地表PerFlight的668提交字节／ref／旧flight为输入证据，实际分歧像素承消费者；其buffer无TransferSource，不加标志或非法回读，已有TransferSource的model页binding0可实际回读，不混淆两层。R6 raw8192、layer2／3真实高0／128，不将地面当cliff、伪粒子当FX或负控当差异点。CPU／race、GPU与HTTP显示override／作者新帧／暖保／Save不写原fog／新PID冷建的实际来源和限定结果已记录于[0.17.41验收](ACCEPTANCE-0.17.41.md)，不再写待运行；并非全部20点都要求出现差异，也不冒完整原生视觉或KKWE完成。

## R66 公共PRE2 Rate与构造RGB消费设计

[R66计划](R66-NATIVE-PRE2-RATE-RGB-PLAN.md)正面改变plain／mixed及Legacy0的Rate数值／F／hint、pool／Squirt数量与九处构造RGB。原六属性、真实出生／运动／Age／TTL、R59 stage／R60 duration、quad／UV／WORD及shader沿既有合同；不由新上游重写旧live速度／年龄或原flight正文。完整Doc／代／来源／事件／lease门及有限源／外部World／Camera／Age门保持，无新host／renderer／shader／clock或app包。

B同事件两源Hermite目标Rate6、旧16，实际delta.5各生3粒，pool目标27／cap32，旧73／128／8粒；九RGB源47800001先乘落4b7f0002得byte2、旧延迟store得1，两段真实stage与六粒完整snapshot／packet／旧flight／退休由定向CPU承证。唯一GPU 1scene／1copy／4点中，内部(190,126)／(318,126)为Additive三粒得(6,6,6,255)、tol(1,1,1,0)，区别全旧8／RGB单旧3／Rate单旧16；背景(184,126)／(312,126)黑，只作负控，不能称四点均区分。

根几何／混合独立推导不是GPU通过；唯一表须B写／A审／根首函数前冻结，同token实际附件／draw／copy／fence／Present另验。输入原始粒子位型只核同token packet正文，CPU完成为模拟票据，不冒全量GPU顶点读回、原机配对像素或旧HTTP地图的Rate／RGB确值。固定两包5组9主16子／25终态每CPU／fresh race，GPU另1主4点，无app包；真实产品另验作者新帧／同Doc暖恢复／保存审计／同EXE新PID冷开。原批复加现行R65 helper报价静态补授共20路径，输入／原表／其它want不改；owner完整实现后根统一源审保存与集中验收，实际阶段只见施工表。

## R65 公共PRE2三参数与完整出生Velocity消费

[R65计划](R65-NATIVE-PRE2-VELOCITY-PLAN.md)覆盖Speed／Variation／Latitude两入口、静态构造／no-write、完整角／随机速度／四三角返回store／分量和非ModelSpace w0，Legacy0一并改变。仅出生速度caller正面改用项目math.Sin／Cos：f32角提升f64、返回先f32，当前p2sincos并非已用Go math；全局p2sincos／rotation与R64位置不改，原两libm返回位／FP／payload仍未现场承证，不升完整CRT前置。

原有限源／外部World／Camera／Age／source／代／lease门保持，合法Velocity／Position IEEE沿现真实系统／有限TTL／opaque snapshot到完整quad／UV／WORD／绑定／run／push／packet；不因内部非有限早删粒子或改NaN替身。旧live不按新参数重写V，WarmClone／retired／旧flight保持原后继，宿主共享preF／一次quote足够，无新renderer／shader／clock或app回归包。

唯一GPU只用LineEmitter／Latitude0的同事件Speed／Variation两有限源，两空间真出生至1scene／1copy／4差异点；根独立几何已核，独立表仍须B写／A审／根冻结。非零Latitude与全输入由CPU承证，不把零角图外推原libm精度；原始粒子位型仅核同token packet正文，不冒GPU全量顶点读回或原机配对像素。旧R64 Velocity拒绝子本批明确改IEEE，其历史报告保形成时，HTTP保存冷开另承公开闭环。授权与阶段只见施工表。

## R64 公共PRE2 Width／Length与完整出生Position消费

[R64计划](R64-NATIVE-PRE2-SIZE-PLAN.md)在plain／mixed及Legacy0共同修两属性完整caller／F／hint与出生平面向量，所有plane含static／nil／compiled0统一两次f32乘法；原六随机词／局部续态不变。ModelSpace存局部Position，非ModelSpace按真实1AA660 w1逐乘逐加再存，零项参与IEEE，不借draw w0或旧4BA替代。R64仅撤派生Position拒门；Velocity／三速度属性现按R65，EmissionRate及外部World／Camera／Age／来源／代／lease门保持。

真实snapshot仍消费局部或world粒子，现可信opaque Position IEEE到depth／完整quad／UV／WORD／绑定／run／packet，不加新renderer／shader或重采样；旧flight／WarmClone／retired保持原生命周期。新增logical低word只按有效槽5／6绑定，参数／位置bits自然入现正文摘要，物理源／Node v6／PV等标签不变；R63共享宿主preF／一次quote已够，本批不改host／clock／State、不增app回归包。

唯一GPU同事件两实例、ModelSpace Width local与非ModelSpace Length真实slot1，正常出生／两种空间经真实packet至1scene／1copy／4差异点；根已独立核角点／绕序符号、地表与粒子深度及四点覆盖，唯一表仍须B写／A审／根首函数前冻结，静态推导不冒实际通过。原始粒子位型只核同token packet正文，不冒GPU全顶点读回或原机配对像素；HTTP作者／暖恢复／保存冷开另承公开闭环，旧图不证新动态尺寸。授权与阶段只见施工表。

## R63 公共PRE2 Gravity与真实粒子消费合同

[R63计划](R63-NATIVE-PRE2-GRAVITY-PLAN.md)在plain／mixed及Legacy0共用原Gravity caller／完整选点和逐f32值叶，Node／PV域不选择本属性；nil／compiled0保真实构造／前值、空窗／单键按preF写门、多键总写，local／global保各自hint规则。共享preF沿真实控制锚／global代和成功候选接纳，不新增clock／状态或Gravity读面。合法finite源生成的Gravity IEEE沿既有运动／retired TTL／opaque snapshot到quad；Width／Length按R64、三速度属性按R65，EmissionRate及源／外部World／Camera／Age与lease门保持。

真实双实例普通plain Node0／PV0与mixed NodeGame／PVGame在共同事件按实际Step／pose发布，经0／500／1000ms及原40／80门各出生一粒：Gravity3得局部Pz−.375／Vz−1.5，旧8得−1／−4。连续出生Age在[.5,1)、Stage0，不能写固定.5。CPU承完整snapshot／quad／UV／WORD／纹理／run／push及旧flight、WarmClone与退休尾；C只核宿主共享F／预扣144／候选／快返／同Doc与冷建，不冒snapshot公开了Gravity／hint。

唯一GPU共用真实双源，直接Renderer正交View／Projection、1scene／1copy／4差异点，quarterturn后的view角点按事前独立表核同token packet正文；原始粒子位型不是GPU全量顶点读回。renderer／shader不改或重采参数，物理源／Node v6／PV等标签不变，实际新hint／粒子／几何自然进入现logical摘要与强身份链。HTTP作者／暖恢复／Save审计／新PID冷开独立承证，旧地图不冒动态Gravity确值、原机配对图或完整视觉；Legacy0本属性数值／F／续态确有改变。授权与阶段只见施工表。

## R62 Game≥4成员组平均消费合同

[R62计划](R62-GAME-GROUP-AVERAGE-PLAN.md)以同源五个实际被引用BONE的单键平移`[9437184,0,0,0,0]`，经共同NodePose、Classic Sample至一个RigidWorld和一个VertexGroups GEOS；原组Tx49e66666、旧49e66667，配源vertex.x=−1887436.875得到−.125／0。原Game单WORLD／CPU palette与V3 shader选组分层，不把两种实现名称等同。

CPU核真实组／normal分路／完整矩阵页、绑定、push及两个run，旧flight／暖cache／完整来源隔离沿现门，模拟完成不冒GPU。唯一GPU共用公开源、512²正交视图和20点（18差异红／一共同红／一背景绿），独立表先冻、同token实际draw／copy／完成／Present另验；直接Renderer视图不放宽公开Host相机。normal、UV、WORD、shader与1／2／3旧核不改，HTTP作者／暖恢复／Save冷开另层承证，不冒原机配对图、整个12E200或完整视觉已闭；授权与阶段只见施工表。

## R61 PRE2 Tail完整算序消费合同

[R61计划](R61-NATIVE-PRE2-TAIL-PLAN.md)以完整19E1D0 Tail caller逐f32平方／和／长度store／除法／宽积／角点消费现R58方向与stage scale；19F4E0保raw DWORD选择，不把内部IEEE统一改1或整quad替身。原math.Sqrt依赖保持，不据此声称原MSVCR120特殊返回已测；XYQuad／Head、出生／stage、排序、UV／normal／颜色／WORD及shader不改。

真实Tail-only源Age0／Stage0／slot0／StepSerial1，经合法World及quarterturn得delta(3f800001,39800000,0)，CPU独立字面核完整quad／packet与旧flight，完成为模拟票据。GPU共用scale2^24与大平移，将原近边Y1和旧34f00000区分：九红差异点、一共同红与一背景黑，实际1scene／1copy及大坐标裁剪尚须验证。输入原始粒子位型只核同token packet正文，不冒GPU全量顶点读回、原机配对图或完整视觉；HTTP作者／暖恢复／保存冷开另层承证。授权与阶段只见施工表。

## R60 PRE2 duration直接消费合同

[R60计划](R60-NATIVE-PRE2-DURATION-PLAN.md)以life1／middle33400000隔离Stage1 word9：原inverse3f800001、旧3f800000；真实Age.5／Stage1经已验R59采样得ratio.5、repeat100／phase0／cell0，旧为近.5／phase3f7fff00／cell2。stage选择、R59采样、R58绘制及shader不改，实际quad／UV／颜色／WORD自然入现摘要。

CPU Head源scale4／8／8先保真实Age0旧packet，再清40并+.5发布至Age.5 Stage1／slot0／StepSerial2，旧flight保持；GPU恒scale4沿正差出生，实际Age.5 Stage1／slot0／StepSerial1，不能套R59 Both／slot4或CPU暖起时序。九红点区别旧UV绿行、九黑点仅背景；输入原始粒子位型核同token packet正文，CPU模拟完成与真实GPU完成分开，不冒原机配对像素、RGB全闭或完整84B构造。授权与阶段只见施工表。

## R59 PRE2阶段采样消费合同

[R59计划](R59-NATIVE-PRE2-STAGE-PLAN.md)完整修1A1040的ratio／四byte／scale／两atlas分支，每乘加及_CIfmod前后落f32，保外部有限Age、内部IEEE继续；duration／RGB构造不借本轮宣称已闭。真实snapshot的Age／Stage进入现采样再到完整quad／UV／颜色／WORD／绑定／packet，renderer／shader、R56步次及R58绘制叶不改，新bits自然进摘要，旧flight持原正文。

Both颜色／scale CPU源life4.6254、Age1目标ratio3eddbb7e／scale418eddbf／ARGBffc8ffff，Head实际体现scale；零速Tail只核退化点／UV／颜色／提交，不冒宽度可见。独立GPU另用life4／恒scale4白色Head、真实负发布delta夹0出生Age0、StepSerial1；repeat200乘积先落1使cell0，旧cell2。逻辑2×2 atlas与物理2×4红绿纹理分清，九红点区分换行、九黑点仅背景；不是全部ARGB／scale类别像素。CPU旧flight完成是模拟票据，GPU同token完成另记，公开HTTP作者／暖恢复／保存冷开另层承证，授权与阶段只见施工表。

## R58 PRE2绘制纯变换消费合同

[R58计划](R58-NATIVE-PRE2-DRAW-PLAN.md)仅ModelSpace把View与NodeWorld按原1AA2B0逐f32组合，普通路径直接View；中心按已交1AA530求，XYQuad两基与Tail负速度按1AA660求，LineEmitter仍属出生参数。方向w0保0×translation的IEEE，普通±1有限Head角点已等价而不改。GEOS及私有出生／节点发布数学保持，不把三个绘制叶外推为完整出生上游已修。

真实P0源／合法大平移及actual Camera隔离compose：原中心(0,−2,−90)，旧延迟store为(0,−1.17157292366,−90.82843018)。非零point源须保World scale3f800002经quarterturn到实际3f800001，再经负重力实际出生Pz3f800001；极小quad的位型差只承CPU。完整quad／UV／WORD／绑定／packet沿现摘要和旧flight，CPU完成为模拟票据；GPU仅一场P0新18点，同token fence／present／copy／receipt，不能冒方向叶／极小quad像素或原机配对图。HTTP公开作者／暖恢复／保存冷开另层承证，授权与阶段只见施工表。

## R56 PRE2步次与实际几何消费合同

[R56计划](R56-NATIVE-PRE2-STEP-PLAN.md)让存储后的唯一f32 Age供strict stage及TTL判断；`.1f+.2f`落life后须在运动前删除，`.3f+.1f`落阶段边界时仍保Stage0，既有atlas消费相应左半UV。pending20跨80／100抑制保留，真实分支才消费；连续先落rate×dt的f32，再用原p2 density乘加／store及signed64 low32请求，按实际出生数回减。原R55运动、退休尾、几何／shader与强身份门不改。

真实snapshot的Age／Stage／Live进入完整quad／UV／WORD／packet；TTL新空几何不改旧flight。空Live可以仍有kind2行但无geometry／run，Inf极短life的空packet不独证无中间出生；A同包核acc位型和局部RNG不前进，aux回收不额外清acc。B使用真实事件重封、完整绑定及模拟完成票据，不能冒真实GPU fence／present。没有新增GPU夹具，旧R55控点仅承其原运动范围；新产品HTTP／作者／暖恢复／Save审计／冷开另层承证，不冒R56新像素、原机FP或完整视觉已完成。授权与阶段只见施工表。

## R55 PRE2运动与直接消费合同

[R55计划](R55-NATIVE-PRE2-MOTION-PLAN.md)统一plain／mixed、全局Step及retired尾的19DDE0逐f32运动，保原0x40／0x80、dt夹取、出生后年龄／stage／TTL门及旧live顺序。有限消去独立见证dt=.5／g8／Vz2^27／Pz−2^26的目标Z为+0，旧extended重排为−1，Vz同值；XY另有乘法先落f32的见证，不用旧容差或截图回填。

运动内生P／V IEEE可来自合法有限输入及既有节点可信内部链，renderer沿opaque系统snapshot及强身份消费，不再把粒子资格等同于NodeDomain。NodeWorld／SortCenter继续原Node门，Age有限、外部WORLD／相机／源／stage／索引门保持。旧flight持旧粒子／几何正文，新实际结果自然进现摘要；shader沿现逐坏顶点clip，不承诺混合triangle整裁、原机NaN payload或配对像素。单场GPU仅承计划事前冻结相机／geometry／控点，HTTP作者／保存冷开另层验证，状态只见施工表。

## R53 Game KRAL低字节消费合同

[R53计划](R53-GAME-RIBB-ALPHA-PLAN.md)使合法finite轨道派生的负q按原signed64截断low8写alpha，异常q写0并继续实际ring发布；不因转换额外blockRender。原始source非有限、固定依赖、NodeLegacy非有限高度及其它错误门保持，Legacy、KRCO、KRVS／KRTX、F／hint／ratio、时钟／出生／RNG不扩。

同R45实际KRAL的875独立见证为Game alpha244／Legacy255；白RGB经现snapshot与32B push为F4FFFFFF／FFFFFFFF，整个strip沿未改shader调制，旧flight冻结不变。新CPU承实际packet，旧GPU只承各自原输入，不冒本轮244像素或原机配对图。R51现场缺失败实例／frame／q，离线875不写成现场实测；本轮新产品HTTP／作者／保存冷开独立承证，不回填旧失败或以加等待绕门。授权与阶段只见施工表。

## R51 Game节点退化归一消费合同

[R51计划](R51-GAME-NODE-NORMALIZATION-PLAN.md)对已有Game Full／X／Y与直接DNI2的原无保护归一继续IEEE，不把内部零向量当坏相机或missing。Full首轴是负ref的原复制，零ref首轴仍零；水平垂轴只归一xy且z固定0，不能统一三列NaN。X／Y平行例各保原有限锁轴，DNI零列只按真实列分类；精确Stack／World与输入层见计划，不固定NaN payload。

Root／Legacy与CameraAnchored原分域保持；公开Host垂直Z视角／Eye=Target仍拒，Full垂直只属纯核／直接Renderer层。合法X／Y及有限作者零scale沿现真实pose链，C CPU只证SetCamera／作者到逻辑接纳及序号，不伪造Renderer Ready或Present。B在新相机pose及其后Step分别接纳真实sample，旧世界粒子／已提交环点保原位置，年龄／UV／head scratch按实际时间工作，混合finite／NaN不冒全坏或整triangle消失；shader／clip政策不改。

唯一GPU用真实Camera.View透视、同源坏／有限邻居与162个独立控点；只终帧一次copy，不冒原Game配对图或FX有限面积。旧HTTP输入承公开接线／作者／恢复／Save冷开，本轮精确类别和目标消费者由直接CPU／GPU承证。R49 LockZ及真实rotationWrite保原，阶段／授权只见施工表。

## R49 Game普通节点LockZ消费合同

[R49计划](R49-GAME-LOCKZ-PLAN.md)使Game源LockZ按已证mode0x20形成退化基，并补直接旋转应用门；Full／LockX／LockY、Legacy与CameraAnchored保原。identity父／实例、零pivot的直接见证是NodeStack前两列六NaN、第三列001、平移000，World后继平移三NaN；不能照261摘要写成48B全NaN，也不固定符号／payload。无KGRT／compiled0／local空窗子在原DNI restore后不额外乘identity，可保父矩阵有限第三列；显式identity键为真实有写，必须应用并保相应NaN传播，不以值相同混淆无写。T无轨平移与S乘1保原。

GEOS／PRE2／RIBB继续消费同一次真实NodePose，沿现Game可信IEEE、保守bounds及单坏顶点clip政策，保实际出生／ring／索引／旧flight；已有世界粒子和旧尾不因新pose全量改写。Active paused相机仍先SetView再新pose，同相机失败重送只重封；没有新host相机或平行时钟。旧HTTP输入只证明公开接线／保存冷开，精确轴锁由定向CPU／唯一GPU承证，不冒原Game像素或完整目标完成。

## R47 KRCO local F0 hint消费合同

[R47计划](R47-KRCO-LOCAL-HINT-PLAN.md)仅使ScalarGame的compiled local KRCO在真实F0与有效非空窗口先重设slot4 hint为First，再沿原ribbonSample／packer写PackedARGB。F1自然历史、global、Legacy、值叶／alpha副作用与通道原样；pose=false／重送不采样。颜色仍经原32B draw push调制整个strip，不为RibbonVertex添色字段。

独立mode0端点见证使用alpha80、非单调源帧0／128／32／160，显式seek150→50：Game末ARGB800000FF，旧／Legacy为8000FF00。实际emitter／push与同帧两strip由定向CPU／唯一GPU承证；混合后的像素按真实管线事前冻结，不把ARGB字直接当像素，也不冒原机配对图。0.7／alphaFF及完整19C140精度不入本轮施工，当前状态只见施工表。

## R46 Game普通节点持久hint消费合同

[R46计划](R46-GAME-NODE-HINT-PLAN.md)把有证type0／3的KGTR／KGRT／KGSC选键历史接到一次真实逻辑pose；源序保留，local F0从窗口首、F1沿旧left，global保自身历史。各类型／ordinal及各实例独立，Legacy与其它节点类型保各自合同，精确边界以计划审定叶为准。

纯GEOS、纯PRE2、无Ribbon混合及带Ribbon模型共用本次实际节点结果；共同祖先只求一次。renderer可按可见矩阵复用正文，不能以同时间命中跳过逻辑next，不能将另一实例同正文carry替入当前实例。原Ribbon来源／token强门保留，无Ribbon用独立结果门；旧publication／flight冻结矩阵不可改写。

确定性主轨迹和独立预期见[R46第6节](R46-GAME-NODE-HINT-PLAN.md#6-直接验证与独立预期)：同实例seek64→自然150有相同x64而left0→2，再loop50保x64；另实例F0 seek50为x50。CPU／必要GPU用可控时钟证明精确结果，HTTP只证公开控制／同身份新帧，不声称墙钟精确毫秒或原机配对像素。实施与通过项只见唯一状态表。

### R86ax 静态正文不等于旧事件头

[计划](R86ax-STATIC-NODE-PUBLICATION-PLAN.md)只在完整原验证／hint克隆后，为ordinary静态定义且同definition／有效world位的Previous共享不可变body与BodyKey；新结果仍有当前Time／Stamp／Camera／PreF／LastPoseStamp，旧bundle／flight正文不可写，不借Reframe冒真实新pose。任一TRS已编译键、相机依赖位、GLBS或world变化等不满足资格时原完整Prepare，derived／RIBB／DNC不接线。

原离屏采样、20／24前缀、FX／RNG／Events／Light／ATCH与实际消费强门保持，不前置AABB裁完整队列；新外头继续原接纳／发布，不能以body相同跳过逻辑事件或效果。静态命中比例与宏观收益未测，不扩动态缓存／GC策略；实施与验证范围只见[当前表](CONSTRUCTION-PLAN.md#当前状态)。

## R45 Game KRTX原生wire消费合同

[R45计划](R45-GAME-RIBB-NATIVE-WIRE-PLAN.md)使正式Game二进制KRTX mode2／3沿每键8B的原生reader进入既有effective0、DWORD slot、RT1及unitRect真实消费；其它属性、KMTF、R44的UV算术与旧typed接口保持。不同reader可能存在版式分歧时Ribbon物理Key分域；同runtime不兼容定义、publication／asset／snapshot、PRE2及旧flight强门不放宽。正式普通／岸浪采用同一Game读取策略，已按[0.17.24限定验收](ACCEPTANCE-0.17.24.md)完成，不扩同源双reader并行、renderer排序或原型目录重构。

两个独立原生MDX、mode2／3各两键及两块9×9蓝色控点承有限面积采样，完整顶点／索引／排序行／绑定／receipt的实际结果见[0.17.24报告](ACCEPTANCE-0.17.24.md)。[静态审定夹具](../tmp/r45-game-ribb-native-wire-20261029/root/independent-fixture-and-selection-review-r0.json)与实际GPU／HTTP原件分层保留；限定通过不等原Game配对像素或全域一致。

## Game RIBB KRTX与unitRect UV消费合同

[R44合同](R44-GAME-RIBB-KRTX-PLAN.md)由独立RibbonTextureSlotDomain1选择KRTX DWORD32与现V3 unitRect逐F32 UV；Node／PV／RV／RS正交。CompileRibbonGame只准入，低层0仍Legacy；原geometry WORD16不是slot位宽。

| 条件／消费者 | Game合同 | 边界 |
|---|---|---|
| KRTX write | nil／compiled0保值；空窗F0零／F1无写；单键先lookup再F；多键effective0取Game pair的left原DWORD | 不改raw／共享track，raw0／1有8B原生见证；typed raw2／3执行不冒16B reader原生资格，不新增拒绝／fallback |
| unitRect UV | q／rem先F32，Rows／Cols先F32倒数；age先vStep、再invLife、再base逐F32 | Legacy原路；无rect API、slot clamp、UV幅度门、ring数组或第二遍循环。95D430裸值在R44形成时未知，晚间[已入账](R17-EXISTING-EVIDENCE-INTAKE.md#2026-10-29晚间-r44-krtx补证已收与后继边界)，不回填原GPU结论 |
| 冻结与身份 | RT1最外一次，snapshot／pub／asset全域严格同值；旧flight持原根 | Game20B marker按[接口](INTERFACES.md#game-ribb-krtx与单位矩形uv独立合同)写，Legacy0旁路，ring／clock／PRE2不加段 |
| 冷项／重封 | 两窄render冻结点、010→111同ID/F0、已发尾资格不变 | no-pose不bind／重算UV；renderer必要无状态Sample及按Eye重排仍可做，实际View为status.View |

KRTX no-write只保setter前值，真实pose仍step旧尾UV／年龄并报价；只有pose=false／仅重封才不重算UV。

R44形成时唯一GPU为512²单scene／copy、1raw／2view、三真实pose，固定Node0／PV0／RV1／RS1只RT变化；40个完整快照vertices、12 WORD→u32 indices、2条6DWORD kind3 row、64B push、6runs／0modelStorage。20B为mdx.RibbonVertex，GPU仍扩rendering.Vertex并核实际stride。两9×9 patch共162点tol0，无额外背景样点；实际atlas／sampler／管线／附件／receipt同体，Prefix仅按实际input目录重组排后行。精确控制值事前独立冻结；不是95D430／全DWORD原Game配对像素。HTTP静止strip可退化，公共无slot／UV读面，不用IndexCount冒目标面积。下文旧轮GPU及内层source仅述各自合同，不追加本轮分母。

## Game RIBB 三scalar与上下沿、alpha消费合同

[R43合同](R43-GAME-RIBB-SCALARS-PLAN.md)使独立RibbonScalarDomain1选择普通kind4的KRHA/KRHB/KRAL；Node/PV/RV均独立，Game编译不自动选执行域。flags&4的kind1降级profile不在本合同，不凭Target或Node位补该char。下列是审定行为，功能状态只见唯一当前表；下文R42等source只述现RS1内层。

| 合同项 | 审定行为 | 消费与证据边界 |
|---|---|---|
| 三caller | nil/compiled0保静态/前值；空窗F0写0/F1无写；单键先lookup再F门；多键四mode写 | 保local/global真实hint与原delta/fallback/den。KRVS默认1、KP2V单键每pose复制不混用，KRCO原核保持；KRTX依上节独立RT域。 |
| 真实值叶 | Hermite中点3/8对旧1；组合64/32/1为24/12/alpha96对64/32/255 | Above/Below进入上下沿，KRAL进入PackedARGB与32B push，不以冷定义或空strip冒消费。 |
| alpha | write时q=f32(f32(v*255)+.5)，finite [0,2^32)截断low8，支持q域内负v与uint上半区 | 不clamp v/byte；域外typed Unsupported/Abort，F1 no-write不转换，静态/ribbonByte/KRCO保持。 |
| 非finite高度 | 仅新ScalarGame+Node0+flags3+world后ready，在该node ReadTick前拒绝非finiteheight | 首dt0仍会insert，窄门有实际触发；Node1原IEEE、hidden/readyfalse与旧尾不扩拒，不加全局finite门。 |
| 身份/旧帧 | snapshot/pub/asset新轴全体同值，RS1在RT1内、同raw物理共享，Game marker15B沿原hash/receipt | Legacy0原流、clock/ring六LE64保持，catalog真实writer是model_recovery；旧flight不借新域篡改。 |
| 冷010与reframe | 复用两SnapshotForRender点及known-pristine Ribbon条件，010→111同ID/F0 | 无提前bind/迟构造；pose=false不重求三scalar，必要无状态几何Sample/按Eye重排可做，仍status.View。 |

R43的GPU合同为1raw/2view、512²单scene/copy、三真实Tick0/250/500与World X0/32/64。visual Frame1 held不冒动画Frame0/250/500，低层Speed0不授HTTP。G/L固定Node0/PV0/RV1，只RS1/0差，完整40vertices/12indices/64B push、恰2条kind3 row×6DWORD、q20=0、2Ribbon+4ground=6runs、modelStorage0B。Input/快照目录与Sorted完整row严核；Prefix只按真实目录重组排后行，不称额外原始pre-sort旁录。

六个9×9 patch共486点：两个Game内灰RGBA(96,96,96,195)每通道tol1，其余两黑两白tol0，无额外背景样点；真实R8G8B8A8_UNORM/混合因子/附件/push与receipt同体，精确相机/patch见计划。容差事前固定，不因got改相机/颜色/材料。HTTP静止条带可退化，IndexCount不冒有限面积；三pose CPU/GPU与公开新帧/保存分层，PNG非原Game像素gold。失败仅候选不接纳，不回滚先行globalStep/作者，不把旧图标新revision。

## Game RIBB Visibility与真实条带消费合同

[R42合同](R42-GAME-RIBB-VISIBILITY-PLAN.md)在独立RibbonVisibilityDomain1选择KRVS；CompileRibbonGame只准入，原Node／PRE2域正交。77A940先lookup，compiled0由caller写1，局部空窗F0写1／F1保，单键先更hint再F门，多键逐f32写；local续原preF／hint，global保实际slot相位且不因F0重置。signed delta先存、fallback不重算、负den只补一次当前SEQ跨度，ratio先各落f32；细节见计划，其它属性依各自独立域合同。

合法finite源派生KRVS只直接>0，NaN／−Inf／±0 false、+Inf true；只控制新Ribbon出生。已存在点仍积分／年龄／TTL／绘制，隐藏不加draw gate丢尾；renderer只消费冻结属性、WORD／strip／每层／队列，空行仍原kind3。合法RIBB恒full，六cache0／Clone reset和ring六LE64保持；不借M18添加未证初值机制。

RV1仅真实Game＋RIBB最外、PV1在内；state／publication／snapshot／可信asset新域逐一同，旧flight持自身冻结根。Legacy0原字流，Game1现digest增量见[接口](INTERFACES.md#game-ribb-visibility独立策略与冷快照合同)，不新增shader／SPV／buffer或公网visibility读面。

合法010派生mixed已构造但未pose，两个render快照共同省pristine冷项：PRE2显式SnapshotForRender，Ribbon未submitted且无PosePublished。默认PRE2 Snapshot完整，真省才72+8N mode包装现Info.Digest、零省原Digest；普通对象／已发布／bound／活尾／retired和renderer身份门保留，010→111原ID首次F0而非再构造。实际相机仍取已接纳status.View。

R42的GPU合同为2raw／3view、3pose／World X0/32/64、512²单scene/copy，3完整kind3 row／N-HG-HL shortsort、2Ribbon＋4ground=6runs／0GEOSstorage、40vertices／12indices／64B push和243点tol0。CPU/GPU三pose证有限面积，HTTP保原静止条带可退化，不能用IndexCount冒逐目标像素可见或原机gold。当前实施／验收只见唯一当前表。

## Game PRE2 Visibility与实际粒子消费合同

[R41合同](R41-GAME-PRE2-VISIBILITY-PLAN.md)以独立VisibilityDomain1在两实际入口选择77D350 KP2V，Node0/1与Visibility0/1正交。每次pose先1，nil／compiled0／local空window为1，单键即使preF1也写；local F0首／F1旧hint、global历史忽略F重置，兼容SEQ−1及冷F1边界按计划分域。四mode逐f32与实际右槽保A.Value／A.Out／B.In／B.Value，Hermite合法中点Game+.5／旧−.125是本轮触发。六公共参数按R63／R64／R65独立于该域修正；EmissionRate、RIBB、节点／TXAN／Scalar消费者不由KP2V合同扩大。

raw Value／真实切线finite资格保留；仅Game KP2V合法源派生IEEE直接>0：NaN／−Inf／±0 false、+Inf true。continuous仍要求Squirt0，rate burst原语义保持；隐藏只停新出生，旧Live继续积分／衰老／绘制，零Live仍kind2 row。renderer不重采KP2V、不新增visibility draw gate／shader／buffer，位置／年龄／World及Node域资格不因Visibility改变。

正式Game含PRE2逻辑source最外一次PV1；同raw Definition／Runtime／Shared／canonical／prototype仍物理共享，pureFX canonical0＋view1。snapshot、混合publication及可信asset域必须相等，旧flight保自己的冻结域和引用；KP2V段仅Game1扩现摘要、Legacy0旁路该段，六公共属性有效hint另按R63／R64／R65纳两域，clockHash保持。精确source和digest tag／字宽见[接口](INTERFACES.md#game-pre2-visibility显式策略与身份合同)，不从低层CompileGame名称推默认执行域。

限定GPU合同为3raw／5view、512²单scene/copy／405点tol0、7个24B row及7run／0modelStorage，原等距compare−1／shortsort完整结果按计划；HTTP原171B head＋tail与GPU独立head-only夹具分开。CPU/GPU独立数值和HTTP总Live／完成且Present新帧／两图分层承证，不冒原机配对像素或完整1:1，状态只见唯一当前表。

## Game TXAN与可信IEEE UV合同

[R40完整合同](R40-GAME-TXAN-PLAN.md)为本轮审定合同，实施与验收状态只见唯一当前表。既有MaterialDomain1使100／110／111统一选择TXAN逐f32 pair、vec3四mode和KTAR Slerp/SQUAD；Legacy0、节点／RGB／scalar／FX各自用途保持。负den只补一次当前SEQ跨度、den0复制，presence和每轨publication global、Equivalent／proof与实际数学同步；不按NodeDomain判断TXAN。不重写已有±0.5中心、R→S→T及整套矩阵store核。

cubic真实槽为A.Value／A.Out／B.In／B.Value，逐f32 Horner及四项原序；R35先push B+4后B+0x10与叶栈位置为准，不能套普通Hermite右槽。KTAR保单键／mode0／den0原值，多键mode1近分支归一、mode2三次Slerp及原权重、mode3 caller identity，不新增全局normalize或carry。完整数值／finite反例与P5符号见计划。

finite源可派生IEEE及大UV；仅实际Game私有TXAN免旧Sampler matrix有限结果和snapshot MaxFloat32/4幅度门，Legacy／raw UV／coord／纹理／外部World/Camera／完整来源／lease保持。原NaN比较漏过不算消费政策。真实bits仍走snapshot digest／旧packet／两48B／现shader sample，不clip／clamp／统一NaN／改identity／丢模型或全scene失败，不加shader/SPV。

当前stage0启用TXAN，stage1上传identity但descriptor关闭；不称双stage TXAN。default输入不解引用自身TAID、不写stage pair，保entry继承／reset、隐藏层和共享优化原动作。GPU按计划9GEOS／13runs／1728B；六个9×9确定patch共486点，P0–P3 tol1、P4/P8 tol0，P8为TL首texel；P5–P7只上传／draw／receipt，无RGBA分母。特殊、超未知D3D9 cap像素及原机FP／NaN payload／配对像素不立gold，[规范裁定](../tmp/r40-game-txan-20261029/root/design-source-review-r0.json)不扩成全GPU逐bit承诺。

## Game普通GEOS完整排序键合同

[R39合同](R39-GAME-GEOS-SORT-KEY-PLAN.md)从主extent六finite值派生`F(F(lo+hi)*0.5)`，保私有来源资格和±Inf；源中心两步本身不生成NaN，后续WORLD的0×Inf或Inf相消可生成NaN。Game按实际MaterialDomain从既有Classic几何取中心，普通与派生同producer逐f32计算WORLD和Eye距离：X首加y积＋x积，Y／Z首加x积＋y积，各乘加落f32；差先落f32，D按`F(F(F(dy*dy)+F(dx*dx))+F(dz*dz))`。不FMA、不f64连算、不借顶点bounds／SEQS extent或PRE2数学。Legacy原公开有限中心、资格与f64算式保持；raw非finite不加全局reject，外部WORLD／Camera门不放宽。

原首raw可见层、signed priority、20B／24B各producer前10000、kind0及原compare／CRT保持。compare24同priority ordered≥返回−1，否则＋1，NaN unordered＋1、相等−1，无稳定次级键；原COMISS→SETNB已封，不据旧伪码改比较。排序特殊键不使finite本体消失：whole-GEOS层／primitive、优化alpha门、原WORD／物理槽、Runs顺序及实际Vulkan draw保原；不把key套顶点shader安全clip政策。

当前M3（内含R39 M2）定义／逻辑source／Game cache按[接口](INTERFACES.md#game普通geos排序中心与材质语义合同)传递；S1／N2外壳及同raw SharedKey／RuntimeSourceKey／FX物理定义保持。每次Prepare按当前Eye重建queue，warm body、旧packet／lease、相机／作者／模拟身份和completion＋Present不放松；source-center元数据不新增shader、GPU buffer、公共readout或帧时钟。共享parser警告只陈述源包围中心非有限，去掉不存在的fallback说明。

CPU／唯一GPU分别核独立有限位字、内部IEEE分类、完整九项CRT／真正draw及可见混合；HTTP沿现资源／Time／Scalar／Ready／capture和维护保存冷开，不声称矩阵／排序word公开出口。MXCSR FTZ／DAZ、异常、原机NaN payload／CRT末位及原机配对像素未由本合同证明，完整1:1仍按唯一当前表推进。

## Game节点算术、IEEE与安全位置合同

[R38合同](R38-GAME-NODE-ROTATION-PLAN.md)在显式Game Node1内执行KGTR／KGSC及KGRT完整数学。三链复用已准入V3选点／fallback／right回绕，保改left前的delta；signed32 den负时只加一次有效当前SEQS跨度，GLBS供原相位，delta／den各落f32后除。无有效当前SEQ的PRE2 -1保旧period兼容，不新增M+18 cursor、排序／去重或合法非unit键拒绝。

KGTR／KGSC mode0复制、mode1先右积再左积并左加右、mode2／3按原Horner及(((A.Value×b0+A.Out×b1)+B.In×b2)+B.Value×b3)保持。KGRT空／nil先identity，单键／mode0／den0复制A；多键mode1走883CA0、mode2按A.Out／B.In的三次883CA0与逐f32 SQUAD权重、mode3保caller identity。旧Node0的节点数学及RGB、scalar／其它FX属性保持原域；TXAN另按R40的MaterialDomain选择，不能按NodeDomain或四分量维数猜用途。

KGRT dot保B[i]×A[i]的原积与累加次序，先按signed dot的COMISS／JB决定.9阈值，再在slerp内部处理ordered负号；unordered不能套普通Go比较。nlerp必须逐f32两积相加及长度归一。slerp保sqrt(abs(1-dot²))／epsilon copyA、atan2(S,absDot)、sin返回与权重store，不换acos／clamp或统一归一。CRT公开兼容ABI仅支持参数解释，不冒MSVCR120全输入末位／NaN载荷；三个caller继续classicQuaternion48，不据摘要改矩阵／0.5枢轴。节点专用SampleKey用途／proof与实际ratio、mode和四分量同步，防真实姿态false-hit。

可信内部KGRT q／prepared matrix及其GEOS、PRE2、RIBB位置／速度／中心可保实际IEEE bits，不统一NaN。源／外部quaternion、WORLD／Camera、pivot／root资格与公开NativeNodeTransform仍严格，仅三私有实际Game核生产者开放；不凭caller bool或资产枚举单独授信。FX未由后续合同变更的finite叶保原big.Float及原内部特殊值／中间store支路；下述R86l选中叶依据用户视觉大差不差目标，由根审定实用float64方案，不再以全输入逐位等价为前置。

bounds三值为empty=(false,false)、finite=(true,false)、unknown=(true,true)，unknown先保守visible、min/max不作实际AABB；有限盒原算法不变。所有有限组保singular／inverse溢出→zero-normal政策，只有可信内部组本身非finite才走IEEE normal；NoAnimationTree外部根不放宽。Age／UV／完整slot／WORD、heap／CRT／queue／lease强门保原，不清空几何或整draw。

现三vertex shader只将该非finite位置或最终clip顶点放到固定(0,0,2,1)，保有限顶点、原index／packet／digest；不新GS或primitive mask，不保证混合triangle整裁。本轮没有shader／SPV改动，仍核新EXE实际embed。CPU／GPU直接证明矩阵／opaque域／真实内部IEEE，产品HTTP只核真实Time／来源／新帧和独立有限可见姿态，0矩阵readout；不推原机光栅、FP环境、M+18历史或完整1:1。实施与结果只见唯一当前表，R37计划／报告保原。

## R86l PRE2稳态实用视觉数值政策

[R86l计划](R86l-STEADY-PREVIEW-PLAN.md)仅将MDX私有`p2multiply48`／`p2sortCenter`和render的PRE2深度／距离、长度／归一化、XY角点改为float64中间运算及现f32落存；ShoreWorld／RIBB等共享这些私有叶或距离键的消费者同受此政策。固定出生旋转包初始化一次复用，数学输入与构造顺序保持。接受末位、极端抵消、阈值附近分支和极近排序关系的微差；不追全域IEEE分类或bit等价，不加高精度fallback、模式开关或范围防御。保原算序和明确f32落存、零向量既有行为、现比较器／堆的同值tie，不以近似数值为理由删对象、少画效果或缩粒子数量。

此政策不扩至全局p2算术、RNG／超越函数、R39普通GEOS排序算式、R58三个MDX绘制export、Tail角点、stage／UV或其他未改叶。时钟／真实pose、出生随机消费、head／tail及原索引／提交、Doc／代次／lease／旧flight、失败原子性及现预算保持。

`pre2DrawHash`只将逐词写入改为固定块batch，相同输入仍按原domain、标记、长度和小端顺序生成完全相同的字节序列：粒子36B、顶点48B，索引尾块只写实际字节；正文裸写，不用会额外增加长度前缀的`bytes`。实际近似计算得到的新正文仍进入原产品身份摘要，不伪装旧帧；没有新摘要版本、API或缓存。旧报告与原机证据保形成时事实，当前验收按实际绘制和同图稳态观察，不把局部测试冒作完整渲染目标达成。

## Game标量执行与发布合同

[R36 local旧hint合同](R36-LOCAL-SCALAR-CURSOR-PLAN.md)仅修Game GEOA-alpha／KMTA的local取键历史，不排序或新增非单调源拒绝。F0从window.first开始，正常F1沿旧hint并按signed键帧向后搜索；before-first fallback前保存delta，末尾right回绕及R34逐f32数学不改。单键即使F1不写raw也接纳left，空window／无compiled不搜索；旧冷F1／越window组合按一次兼容seed处理。scalar global、节点vec3、RGB／TXAN和FX数学不由此扩大。

同Time不同历史可有不同raw／byte，现Sample／snapshot／packet须消费真实冻结结果；仅hint不同而正文相同仍可命中缓存，不能借命中丢host nextState。正常loop和pause不清F；pending／新Scene只重封不搜索。新GPU只见证同源同Time两历史的实际AlphaRef4分界，公开真实时钟自然loop另独立承证，不能在终值seek后声称历史保持。正式期望与集中实际结果按R36计划及唯一当前表，不将文档合同冒作运行通过。

[R34完整标量合同](R34-NATIVE-SCALAR-PLAN.md)将Game GEOA-alpha／KMTA与Legacy reader分域：显式新入口／FullKey及源策略，普通无RIBB、派生与混合共享同一标量读域。SEQS跨度用于global pair；负差只加一次D，零den为mode0，delta／den各落f32后相除。完整0..3模式、逐f32 Horner／累加及Hermite右槽quirk保原指令次序，不能只换period或只修linear。原TRS／RGB／TXAN／PRE2／RIBB轨道不因此改算法。

无编译键和F1空／单窗口返回不写，保实例前值；F0空窗口默认1、单键保bits，多键依真实pair。GEOA COMISS／JA允许运算产生的NaN透传及-0保符号，不能用统一finite拒绝／f64规避；KMTA只按已交伪码和byte消费者层级承证，不冒独立ASM全payload／FP环境。既有R31 opacity／layer byte／combined、AlphaRef和shader保持，矩阵／相机／源资格仍严格。

宿主一次逻辑接纳State／Result，B只消费不可变结果和body／pose证明；缓存命中、重复Sample或GPU成败不决定历史。接纳前失败回滚，接纳后B失败保bundle；pending／新Scene重封attempt头时复用原逻辑pose／结果，不重新求F1值。旧flight／packet不改写，同Doc恢复保carry与原时钟，新Doc冷建。C只读投影是逻辑冻结观察，必须再与新帧／capture同身份；数值推导、CPU、唯一GPU、产品PNG和原机像素分层，实施／验证状态只见唯一当前表。

## 有限Game Stand与既有渲染合同

[R33有限Game Stand合同](R33-NATIVE-STAND-PLAN.md)把Game pow二进制64→f32→倒数f32→乘100f32及32位total／累计、wrappedSpan抽数作为完整选择链，保Legacy数学和共享Range；成功岸浪原构造后按现mode选新入口，普通DOO不加weighted出生。暖恢复／重送不重抽，真实ScheduleBuild／Water／Shore新实例仍原位重新选。双SEQS raw的实际TRS姿态、受控单GPU和无seed公开维护／保存冷开各自分层；数学期望不冒原机libm返回或配对像素。raw GEOS非有限rarity的现兼容0／信号丢失及Game异常转换明确未闭，不以新API参数拒绝冒资源必拒或全Game Stand完成。受控选择到姿态、真实公开维护／保存冷开及来源分域证据见[0.17.13报告](ACCEPTANCE-0.17.13.md)；精确合同与当前状态只见计划及[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。
[R32岸浪请求／拒绝槽合同](R32-NATIVE-SHORE-PLAN.md)限定Game岸浪原.mdl请求先.mdx后.mdl、胜出正文走二进制、按原声明count先抽槽及已证原拒时跳过；资源错误／不支持不冒原拒，Legacy分派、共享Quote、物理效果源和恢复边界保持。[派生时基修复追加](R32-NATIVE-SHORE-PLAN.md#2026-10-28首轮真实open失败后的派生时基修复追加)保无RIBB岸浪自己的local／GLBS适配，只撤错误的文档global相等假设，保相机及全部身份／采样／digest门；普通DOO与RIBB原合同保持。该兼容修复不宣称一般Game GLBS或Stand rarity位级等价；限定证据见[0.17.12报告](ACCEPTANCE-0.17.12.md)，当前进度只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

[R31普通GEOS外观量化合同](R31-NATIVE-APPEARANCE-PLAN.md)以Game已证逐步float32运算处理静／动GEOA及KMTA字节，现有Legacy路径、原RawAlpha／轨道／节点／FX、整数层色组合、队列和shader保持各自域。合法临界值可跨AlphaRef4；[0.17.11报告](ACCEPTANCE-0.17.11.md)记录限定CPU／race、GPU控点和作者／恢复／保存冷开，未扩成原机配对像素或完整渲染目标。状态只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

[R91静态源边界](R91-GEOA-STATIC-WIRE-COLOR-PLAN.md)更正为MDX GEOA静态wire RGB在解析时一次归一为typed BGR；MDL静态RGB写内部wire RGB，删除旧预交换，typed消费及R31数值公式不变。[KGAC既有链复核](KGAC-WIRE-REVIEW-20261103.md)已闭动态wire与typed BGR同序，当前不交换正确；只闭通道，不冒动态数值／原机像素验收，PRE2分域不变。旧GPU第四`opaque_rgb`按旧源保留，不作为新wire边界oracle；实施与新帧验收范围见当前表及R91计划。

[R26](R26-NATIVE-MODEL-QUEUE-PLAN.md)合同将普通实例和派生模型GEOS入队从相机AABB诊断门解耦，保持作者及层可见资格、Scene遇见序、20B／24B各自前10000项与原比较器。[R86m](R86m-VIEWPORT-SUBMISSION-PLAN.md)仅在完整准备／截断／排序／帧摘要之后、appendNativeModels生成GEOS blob／push／binding／run之前，以同帧uniform前64B冻结VP和现visible筛掉明确屏外GEOS；unknown／非有限保画，极端／边界微差由根依据用户整体视觉目标接受。R86m筛掉的屏外GEOS仍占前缀，不补第10001项（声明盒在视外的普通对象不入队，见R109节）；准备统计不冒实际GPU run数。PRE2／RIBB／water等仍原提交，模拟／FX全量，旧packet／lease和全部身份门保持；这是正常视野提交，不永久省对象／效果，不扩早裁或全域GPU证明。Game已封对象生产链不代表整个Game目标、FoW／visGroup或所有factory一致，状态只见唯一当前表。

[R27](R27-NATIVE-SNDS-PLAN.md)合同为共享MDX读入传播SNDS非272B整数倍的结构错误，合法描述字段保持；普通DOO坏模型按profile拒绝并保作者和其它合格实例，固定DNC坏模型则沿环境链使整个准备失败。专用TerrainSource、声音runtime及其它模型资格不扩改；实施和验证状态见唯一当前表，具体证据范围见[0.17.7报告](ACCEPTANCE-0.17.7.md)。

[R93深度精度合同](R93-DEPTH-PRECISION-PLAN.md)将本批产品SceneTarget请求设为D32Sfloat，只改共同buildView附件格式，保camera／Near／矩阵、全部材质depth／透明／排序与原首建／resize／恢复及退休链。冰岛同冻结机位Near16→256的诊断条件支持精度方向，不是D32实际通过；新产品原图四个完成新capture／PNG及三CPU父的范围以计划和[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)为准，不改作者几何或借Near放大绕过问题。

[R28共同深度附件合同](R28-NATIVE-DEPTH-PLAN.md)形成时把SceneTarget从D32Sfloat对齐Game1.27主设备申请的D16；该原生请求事实、[0.17.8报告](ACCEPTANCE-0.17.8.md)与旧oracle／gold保持历史来源。R93为用户视觉近似目标重新选择32位，不否认原D16申请，也不证明原机物理精度、逐像素一致或旧GPU矩阵已重跑；其它Game／KKWE分域保持。

[R30 Game普通模型源版本合同](R30-NATIVE-VERSION-PLAN.md)以显式源准入处理经典结构的任意uint32 VERS，并按块时序修正共享LITE报价；Legacy最终800门、岸浪、专用TerrainSource和DNC各保既有域。缺VERS与首VERS前非空LITE不新增Game准入，未知高版扩展结构不因数字放行；[0.17.10报告](ACCEPTANCE-0.17.10.md)记录有限CPU／race、GPU及作者／保存冷开证据，当前状态只见唯一状态表。

[R29普通GEOS默认UV与纹理矩阵合同](R29-NATIVE-UV-PLAN.md)限定Game 1.27 D3D9普通模型：Sphere与非Sphere `CoordID=UINT_MAX`共用已证默认UV入口，按实际队列entry、有效层和原setter／reset动作保矩阵；不以Game分支修改旧GL `ClassicLayerUV`、岸浪、PRE2／RIBB或专用TerrainSource合同。真实UVAS／UVBS解析门与其他材质资格保持；[0.17.9报告](ACCEPTANCE-0.17.9.md)记录限定CPU／race、GPU控点及作者／恢复／保存冷开证据，当前状态只见唯一当前表。

560280的原输入是row／col／rowEnd／colEnd，先扩一tile再clamp；Set扫描expanded coarse矩形，Clear为fine两端inset3。halo只向SetFine矩形内部延一像素，既非仅全图clip，也非限回Clear；空Clear只跳清理，仍保Set与实际trace。NOTH／UNNOTH还生产独立dirty8；Build／Material有marker尾但不自动生产8，P pass在low/build后仅消费尚pending8，Build清8不能虚记consume。[用户完整交付与补订](../tmp/r25-560280-delivery-a2-r0/contract.md)已经闭合资料gate，没有以“等待420B”省略实现。

M消费[R75紧凑捕获](INTERFACES.md)：每次真实call在当时Native的Set矩形行优先捕获C0及七个KnownMask，B经`MarkerRefreshC0`只读Info／C0，仍核实际ReadNativeKey、来源／尺寸及父Seal。Clear／Set、内向halo、空Clear仍Set、调用次序、`b.last`与warm链不变。未知C0只在原ShadowEnabled门后返回原完整unknown错误，disabled时不提前拒绝或签成已知零。父子计划共享已封正文而非重读final根；marker不再保活完整Native前缀，真正端点和旧flight照常持有。该存储替换不改shader／draw ABI、对象影子能力或完成scope，也不证明真实全景已呈现。

Mode1正常rules-null的target621／query625数值恒00，P保真实来源／尺寸、不同角色和生产消费元数据，ValueBufferBytes=0；不引入无用时间模拟或两张数组，不声称原机现场mode。Shadow／Boundary手工选项与GeometryMode独立，不为Uniform00新限制合法组合。M的SourceKnownWarm与CanonicalProof分开：CP保实际Runtime／basis，无refresh旧height／M只推进bound Native／Order，保持marker正文、LastRefresh与链；unknown CP仍unknown，同Doc／layout／definition／Order强门保持，不以目标冷marker覆盖旧CP。

2026-10-27：[R24／0.17.4](ACCEPTANCE-0.17.4.md)完成其限定验收。该轮[owner窗口](R24-HISTORY-BUDGET-PLAN.md)包Tick与真实Capture，按需刷新owner成本，等待不持Doc锁／c.mu／Process票／GPU锁。CPU renderer=nil只证gate／lease／Process原语，真实接线属源码复核，HTTP另证四个匹配强Receipt的新帧；PNG0不冒新视觉查看，R21图像范围保其报告。该轮B渲染Go、shader、ABI及图像算法未改，未新增GPU矩阵；逻辑CPU预算不冒driver／Go heap实测。

旧qualified普通DOO必然nilPlan、需另修尾／bridge／恢复的前提已由[源码复核](../tmp/r24-history-budget-root/coordination-r0/doo-noplan-premise-review-r15.json)撤回：正式runtime绑定及StampOnly成功Plan已在；本轮只保qualified成功尾／呈现／恢复未额外验的范围，不能把源审冒该成功流已验。

2026-10-27：前版有限已验[R21／0.17.3](ACCEPTANCE-0.17.3.md)。render／sceneimport生产零改，消费同步M封好的同体AfterSurface／AfterSchedule与执行根，Scope／CP／typed尾／旧flight强门保持。根已实际查看唯一1280×780恢复图，receipt Order187／Sample474，完成／Present匹配；不跑独立大GPU矩阵，也不以图像代WPM或原机像素真值。全P1／保存冷读等证据见报告，完整渲染目标仍active。

R22仅更正[既有KKWE交付事实](R22-KKWE-DELIVERED-EVIDENCE.md)：指定样本的139=0／141=1／146=2／148=0及145／147成对、PRE2常量+Z与有限矩阵／灯／rawRT已有；不改shader、V3法线桥或资源消费者。n12模型／粒子纹理10／9mip推翻早期UI样本“全部1级”的外推，限该资源样本；FVF82黄线不当RIBB，跳DIP隔离不当正常全帧oracle。

2026-10-27：前版已验[R18 C-1／0.17.2](ACCEPTANCE-0.17.2.md)，范围是V3正向高度保暖WPM的兼容行为，渲染生产未改。高度推进几何／PN／bounds与scope，既有pending及历史M后仍能刷新。根实际查看四张1280×780图：H0平地→H中心隆起与明暗／投影变化，HR与H正文相等，T保隆起并出现绿色纹理；各图均匹配完成新帧。跨水面由规则／作者／WPM数值证明，不冒原机像素；[R19对象消费者纠错](R19-CALLBACK-DOMAIN-REVIEW.md)撤回原历史layer0即时时序差异推论，原生layer0等价仍未证。

前版已验[0.17.1／R17 A-1](ACCEPTANCE-0.17.1.md)：地表已发布tag为0选Opaque、非零选Alpha，object或blend改变即分组，保持原shader／pipeline／光照／采样。根集中CPU／race各8主16子、120×64单scene单copy Vulkan五点通过，alpha3／4／128／255、tag0低alpha及后绘更远green深度见证的RGBA逐值等事前值，未放宽容差；HTTP单stamp＋Undo两新帧及三图实际查看通过。此为V3有限域，不是原机配对像素结论。

前版[0.17.0／R16](ACCEPTANCE-0.17.0.md)行为沿用，以下R16结果与构建来源保形成时事实，本批未重跑R16。实际含RIBB的普通模型与通用shore由唯一model-owned controller发布GEOS／PRE2／Ribbon；full原children-first后序逐node，simple零Ribbon tick。普通动画用每host轮缓存DWORD，shore用该轮未乘倍率／未套暂停的signed increment经f32秒×1000／ftol，每Ribbon独立读DWORD。无pose保两个last；0-pose只换共同头并保真实visual Frame／GLBS／World／Camera；该host轮政策是有限V3适配，旧无Ribbon水／PRE2规则保持。

根[原五包类型](../tmp/r16-resume-20261026/root-coordination/typecheck-session-r1/summary.json)和[补充两包类型](../tmp/r16-resume-20261026/root-coordination/material-types-session-r1/summary.json)通过；补充两包是原集合的受影响子集。[CPU／race最终归并](../tmp/r16-resume-20261026/root-coordination/session-r1/cpu-race-final-union-r1.json)各100主／140子全部最新pass、0skip、无DATA RACE，来源保持；按主Run重置旧子项后分批归并，不是重新一次全跑100或整仓测试。100主＝29新／71直接旧，原98加已有R6Cliff和FrozenPacket主，新增主声明0。

[唯一GPU r5](../tmp/r16-resume-20261026/root-coordination/gpu-session-r5/summary.json)ready=true、exit0，1主pass／0fail／0skip、sourcePreserved=true；使用事前[input-freeze-r4](../tmp/r16-resume-20261026/root-coordination/session-r1/input-freeze-r4.json)的46模型／280控点／12组／182 FacingReferences，实际5copy＋N00旧nocapture包提交，G00–G04五图均由根逐张查看。仅两个背景控点XY调整，46源及全部物理槽／面参考保持；50个背景点均经独立闭面排除和至少2.5px边距核对，详见正式报告。

[HTTP主r2](../tmp/r16-resume-20261026/root-coordination/http-main-session-r2/result.json)PID206760完成初始8种profile全Ready／Editable（含R005）、14作者动作、7PNG、memo／CAS／暖恢复／跨Doc和Save1；[同EXE真正新PID冷开r3](../tmp/r16-resume-20261026/root-coordination/http-reopen-session-r3/result.json)PID208248完成最终9条ordinary／7种、1PNG和Save0。8张图均1280×780且根逐张查看；原包和主／冷audit-save均通过。全部自启PID已严格身份受控停止，不冒正常GUI Close／device-loss。

[build-session-r2](../tmp/r16-resume-20261026/root-coordination/product-build-session-r2/build-result.json)的已测EXE为20401152B、版本0.17.0，实际来源为`a75852e98c10deb784f0475536c6a8ef17c75738`加构建时已录18项dirty；首实现提交为`6f0da4d2772c2c69b22be20869a9413f49634c84`。[最终生产选源核对](../tmp/r16-resume-20261026/root-coordination/session-r1/final-product-input-review-r1.json)的2103项路径／大小／mtime全未变，不计算文件hash；后续维护提交不能替代实际构建来源。

[父材质补充r2](../tmp/r16-resume-20261026/root-coordination/session-r1/material1-freeze-r2.json)只准普通CModel的rawRenderMode0／1，保原word、layer／GEOA／KMTF／KGAO，不加白化／Unshaded／Blend／排序分支；0x2及组合0x3仍typed拒绝。原102加两份授权直接旧测试共104必需路径＝A26／B29／C49，B4条件未启用；不扩其它factory、父材质位或TerrainSource专用静态消费者。

原全MTLS静态层、ReplaceableID／sampler和2×cap物理槽保持，WORD逐值零扩UInt32；共同前10000项后CRT排序，empty／hidden／alpha0／零层仍占记录。真实完成取匹配flight的Receipt.RibbonSampleHash。[NoBone原证](../tmp/r16-resume-20261026/root-coordination/session-r1/native-window-review.json)支持R16形成时有限门与具名正负源，不称原生安全拒绝；现Game骨0资格以R76明确V3政策接续，Legacy及有Bone检查保持，不能把历史拒门说成所有域的现行固定规则。

[A颜色r4](../tmp/r16-20261026/a-native-implementation-astra-r0/colors-mdl-addendum-r4.md)保MDX static wire 0／2交换成typed RGB，KRCO key／tangent保raw，setter按z／y／x入RGB。MDL static翻转与KRCO原向量是V3兼容事实，缺原KKWE文本入口证据，不称原生MDL文法或颜色1:1。

此前R15特殊热作者／直接延迟Build和R14水域闭环保[0.16报告](ACCEPTANCE-0.16.0.md)／[0.15报告](ACCEPTANCE-0.15.0.md)。受支持域按真实dirty／Build／Water／Shore调度；Native normal沿原维护生成，未知实际所需字段仍拒绝。失败和[停工交接](HANDOFF-2026-10-26-R16.md)保形成时事实。

完整种类覆盖与视觉兼容仍有具名限制。单位／物品只读输入、Game准入扩围、PREM／附件、可视事件、局部灯及对象影子均已有相应消费者，不再列整类缺失。剩余按编辑实际用例、桥面承载、未覆盖factory／效果组合及[当前路线](CONSTRUCTION-PLAN.md#尚未完成的路线)处理，罕见兼容与巡检排后；D041不再以错误的原生必剔除前提列必修，不把轻微差异作为完整编辑的统一前置。地形编辑及验收仍走HTTP／MCP。

## 当前能力与缺口

| 范围 | 当前已验事实 | 精确边界 |
|---|---|---|
| 普通地面与纹理 | 原生目标UV/质量选mip/采样/分层alpha、含Noise的low14高度局部更新、普通texture及完整7B派生；[0.2](ACCEPTANCE-0.2.0.md)/[0.3](ACCEPTANCE-0.3.0.md)/[0.13](ACCEPTANCE-0.13.0.md) | 不是所有额外形变/普通地面分支的原生像素oracle |
| 材质表与调度 | 完整MaterialUniverse、合法append、每块BuiltPalette/执行态、logical cold/延迟维护/Scope与同Doc恢复；[0.12](ACCEPTANCE-0.12.0.md) | 作者表变化不强迫全图重绑；维护合同不等于原生速度或Go heap峰值 |
| 荒芜 | 现存荒芜选图/显示及干陆置清、暖派生/显示开关/历史/保存；[0.8](ACCEPTANCE-0.8.0.md)/[0.9](ACCEPTANCE-0.9.0.md) | 任意荒芜高度、复杂混合域未统一开放；ShowBlight仅显示状态 |
| cliff/ramp | 普通几何/法线/bounds/receiver、五层级算子/完整水尾135、CliffID真追加、native/composite坡道；[0.12](ACCEPTANCE-0.12.0.md)/[0.15](ACCEPTANCE-0.15.0.md) | 仍核完整资源和资格，不由已有工具推出全部混合作者语义；sticky头是明确V3策略。局部灯随所在地表chunk取同组，上限同地表8减Terrain DNC方向灯数（[R83](R83-VISUAL-CHECK.md)、[R89d](R89d-LIGHT-COVERAGE-PLAN.md)）；首query采样仍取chunk起始角点XY与盒高中值（[R89g](R89g-NATIVE-INTAKE-PLAN.md) §3），[R106](R106-TERRAIN-LIGHT-CELL-PLAN.md)仅补chunk族1024格首查询候选，非完整原生共享collector，接纳阶段见当前表 |
| 普通水 | 真实Water.slk全帧槽、ground/layer/ramp深度/色、UV/Z/纹理phase、deep/shallow、Dormant首型与暖全干保持、Native packedXY及直接派生；[0.15](ACCEPTANCE-0.15.0.md) | 运行形变/未初始化heap仍未完成，未知实际所需字段typed拒绝，不冒大图整域或任意水位等效。[R98设计](R98-WATER-OBJECT-LUT-PLAN.md)据2026-11-04已交Game证据更正旧“不乘ObjectLUT”结论：depthRGBA×Global先／255，再仅RGB×ObjectRGB／255，保第一段alpha；复用Object行2／3与冻结输入，ShadowEnabled映射仍为V3政策，BoundaryEnabled仅Terrain0／1，完整modelFog未做。封存[R89g §1](R89g-NATIVE-INTAKE-PLAN.md)不重写，恢复实施／验证见[当前表](CONSTRUCTION-PLAN.md#当前状态)。Water.slk lighting为真的水型已有所在chunk局部灯，采样点／评分／衰减与朝上法线保持；[R97](R97-WATER-LIGHT-SLOTS-PLAN.md)保Unit DNC、按本域八槽剩额取同chunk一次排名前缀，地表／崖坡仍按Terrain，行共享而count独立；M39原生组选组仍未证。 |
| 岸浪与PRE2 | 实际三族、W3I门、mask／变体／Stand、PRE2及局部生灭／暖恢复沿[0.14](ACCEPTANCE-0.14.0.md)；Game二进制请求、原声明拒绝槽及无RIBB派生时基分域见[0.17.12](ACCEPTANCE-0.17.12.md) | 一般Stand权重、完整Game GLBS及原机逐像素未闭；RuntimeSourceKey缓存与非有限primitive消费是明确V3裁决 |
| 特殊地形 | 原冷预览及R15有序C类作者、自动层清退、全部直接Build/历史/恢复/保存冷开；[0.16](ACCEPTANCE-0.16.0.md) | 模型读域不被footprint裁剪；特殊尾不存普通Angle/Scale/Z；普通B桥top另域 |
| 原点映射与未闭空间域 | Center导入、非对齐AuthorOrigin／NativeOrigin与局部映射已在；ground SurfaceTriangle/BVH不等模型top | 普通B桥top另域；special全表格偏移的完整父流程未知，不造地图平移协议或补写HTTP验成，见[R22](R22-KKWE-DELIVERED-EVIDENCE.md) |
| 经典模型 | 合格经典主网格、TRS／GEOA／材质／TXAN、实例时钟、共同队列和暖态；Game父材质与骨0WORLD分别沿R74／R76限定政策。PRE2／RIBB、[真实附件树](ACCEPTANCE-0.17.51.md)、[SPN附件](ACCEPTANCE-R92e-SPN-ATTACHMENTS.md)、[PREM自身效果](ACCEPTANCE-R95-PREM-OWN-EFFECTS.md)及[纯可视provider](ACCEPTANCE-R92f-VISUAL-PROVIDERS.md)已有消费者 | 不冒全部factory或原生WORLD；PREM视觉callback、多层SPN和未覆盖组合另核，预置死亡按实际源政策，不要求完整死亡状态机。主mesh不代表全部附带效果，末位排序非覆盖前置 |
| 单位／物品 | [R75](R75-UNIT-ITEM-PREVIEW-PLAN.md)及[R92b](R92b-ROC-UNIT-PREVIEW-PLAN.md)接精确7/9、8/11／stock与物编／模型及三绑定；R78／R89已有单位／物品type0与建筑影子消费者，typed总数／Ready／未显原因分列，实际范围见施工表 | 地面放置作者见[R94合同](INTERFACES.md#r94-单位物品放置作者合同)；不以目录数冒显示数，不展开库存／随机／脚本或物编属性／导航。现有影子不等动态投影或生成阴影图 |
| 环境与影子 | [R71显式天气](ACCEPTANCE-0.17.45.md)、[R67／R68雾](ACCEPTANCE-0.17.42.md)、[R73显式小时／独立global DNC两槽](ACCEPTANCE-0.17.47.md)、R85b天空及R78／R89对象影子／贴花已有消费者；模型、地表族、水和静动态UBR局部灯已有，[R101](ACCEPTANCE-R101-FX-LOCAL-LIGHTS.md)补FX受光；SavedSHD receiver与固定destructible bshd保持 | 自动脚本／世界日时producer、动态投影另域，显式影子烘焙由编辑侧`shadow.bake`（编辑R100）承担；[R106](ACCEPTANCE-R106-TERRAIN-LIGHT-CELL.md)已接纳1024格首query复用，但原生完整共享灯域／M39未闭。不把天空、天气、雾、DNC、局部灯或对象影子重报为整类缺失 |
| 宿主与呈现 | 后台加载、实际drawable/相机/视口代、局部Apply、旧flight/lease、同Doc暖恢复、completion＋present和新帧/PNG | 现有票据不代替原目标二进制/后端的实际配对；0.4 GUI动作内seek未验成保历史限制 |
| 编辑器辅助显示与拾取 | WPM作为编辑／保存派生已验；Game地形预览与KKWE视口辅助层分域 | 按[R85b范围](R85b-PASS-CENSUS-PLAN.md)，PathModel／CTerrainBounds边线、区域框和镜头gizmo不列Game渲染必补项；完整拾取另域，既有GEOS／普通DOO声明门不重报为完全无剔除 |

显式配置为KKWEEditorD3D8、Quality2、BLP cap512、UV cache0和12:00与无雾。R85c起这两项就是产品开图默认（另有显示地图自身天空、远裁剪30000），不再需要验收另行固定，仍可经`terrain.view`与`/v1/camera`调整；不静态执行war3map.j的JASS初始化状态。R85d另有光照开关（默认开）和地图天气开关（默认关；打开后按w3i全图天气与w3r区域天气建预览天气）。TGA保原W/H、当前质量选源mip0，不套BLP capsFold；去扩展后TGA→BLP，来源优先级在各格式内部解析。完整底层来源见[依赖导入](DEPENDENCY-IMPORTS.md)及各阶段计划。

## 持续有效的原生纠错

[历史研究基线](RESEARCH-BASELINE-2026-10-22.md)保V3-R01至V3-R18的原始来源和形成时裁决；下列行为约束继续生效，不沿用该文旧产品状态。

| 裁决 | 当前约束与直接依据 |
|---|---|
| V3-R01/02/15 剔除、拾取与group | [work44拾取](../../../war3dll/work44_v3_war3_readiness/notes/n1-war3-cull-pick-verdict.md)不等于geoset视锥；[蒙皮裁决](../../../war3dll/work44_v3_war3_readiness/notes/n2-war3-skinning-verdict.md)的一顶点一索引可选择预合成group矩阵，不能改成第一骨。保持源节点序/视觉ID/Bone槽分域、原组核和单/多组normal分支，不以负scale自动翻cull |
| V3-R03/16 动态与排序 | 节点先于geoset，完整未来可见定义保留；20B模型与24B FX比较器、KKWE调用域分开。源token保首次遇见/源ordinal，不能随像素去重或hash排序合并；[动画依据](../../../war3dll/work44_v3_war3_readiness/notes/n5-war3-anim-attach-light.md) |
| V3-R07/09 资源与目标域 | MDX位不直接当Gx位；缺失、坏读、回退与渲染降级分开。静态默认后端不等于实际进程，KKWE GL glFinish不等于Game提交端点；[采样](../../../war3dll/work44_v3_war3_readiness/notes/n6-war3-sampling-rebind.md)、[KKWE帧](../../../war3dll/work43_v3_kkwe_readiness/notes/n2-kkwe-frame-endpoints-identity.md) |
| V3-R11 普通法线 | [571CE0静态规格](../tmp/research-adoption-20261022/normal-kernel/normal-spec-r0.md)：同轴两邻都在才差分，边沿该轴零坡度，非ramp用raw ground；保原叉积与零乘项顺序，不用实数代数简式消符号零。静态闭证与产品GPU不冒原指令/原生像素实测 |
| V3-R12 Present | PresentationInterval=0只记静态值，不能推“无vsync”；[D3DPRESENT纠错依据](https://learn.microsoft.com/en-us/windows/win32/direct3d9/d3dpresent)中的DEFAULT与IMMEDIATE不同，实际等待需现场证据 |
| V3-R13/14 DNC与状态号 | [KKWE地面合同](../../../war3dll/work18_boundary_oracle/native-ground-contract.md)和[实际DNC色](../../../war3dll/work18_boundary_oracle/dnc-color-contract.md)闭合LIGHTING137与Terrain/Unit槽，Game D3D9已封八槽SetLight／LightEnable及145／147按DIFFUSE同切，见[更正入账](R17-EXISTING-EVIDENCE-INTAKE.md)；不据白材质缩为unlit，也不把Game域套KKWE。KKWE已交样本见[R22](R22-KKWE-DELIVERED-EVIDENCE.md)，137由modeflag，139=0／141=1／146=2／148=0及145／147同切只按该PE／捕获范围使用。[枚举](../../../war3dll/work18_boundary_oracle/d3d8types-reference.h)实际AMBIENT139、NORMALIZENORMALS143、DIFFUSEMATERIALSOURCE145；145=0不证明禁normalize |
| V3-R08 性能端点 | 旧600.8ms含capture，旧43MB/整代换场景来自旧V2；GPU计时关闭不等于无GPU。禁止推广为当前热点，禁止相加inclusive父子或独立CPU/GPU时间 |

V3-R04/05/06/10/17/18的作者、派生、写集和热冷影子约束见[D-02](EDIT-SAVE-DEPENDENCIES.md)。Terrain DNC不关灯，模型Object LUT、GEOA与opacity保分域量化；alpha边界按precise×255回原整数AlphaRef域，不加epsilon或扩大容差。

0.12正常ground tag直接index，stock0为FF、CornerMask独立，F0只保空组标记；Wet取真实depth而非仅WaterFlag。旧夹具和生产偏差的各次失败/修复按[最终报告](ACCEPTANCE-0.12.0.md)保来源，不能把旧失败写成未执行。

## 身份、恢复与验收

作者、相机、环境、SimulationRevision/SampleSerial及Scene/Token/View/ViewEpoch分别识别；模型、水与地形派生hash绑定真实sample。Pause冻结场景，模型seek/倍率不重置水；capture/失败重试不推进两次。恢复保暖饱和计数、Surface/Blight/Palette、scope/schedule、模型/水时钟及完整有序尾，不从最终集合冷建冒同Doc状态。

源码/离线参考/产品CPU/race/真实GPU/真实PNG/原生对照分层。[0.15唯一GPU](../tmp/verification/r14-water-gpu-r1/summary.json)通过5copy＋1实际旧无图包、3个事前独立内部控点，五张受控恒色图由根实际查看。真实客户端main5＋冷开1＋off2共8张另验，不能用受控素材、计数或hash代替原生整帧像素对照。

50A3B0的Upper空/首byte`_`回Ground，Ground同空为零；NOTH才标Nothing，55EDC0(0)返回−1而不append/取纹理。原值/有效值/回退来源保持，F结果与字段类型分开。修复后[同ROI](../tmp/r14-20261025/b-black-display-after-r0/comparison-r0.json)opaque black由25937降0，实际黑框消失；未改变真实F→stock0/packedFF消费，也不推广为全图像素1:1。

固定VIEW法线经相机正交转置到Unit light域是V3桥；[Game D3D9静态端点](R17-EXISTING-EVIDENCE-INTAKE.md)的PRE2为常量+Z、RIBB无normal时默认+Z，不把VIEW称原生协议。KKWE的normal生产／样本、137／灯／矩阵实值已有交付；最终normal到灯域仍须完整可区分lit输入／W-V-Light绑定，不能由+Z直接裁原桥应删或新bug。合法零段保NaN sample/quad/hash，shader裁非有限primitive与有限实际源缓存Doc释放政策同属明确V3裁决，不冒原生逐像素或缓存完全等效。R14产品链已在受支持域通过，不把18个Sha行类推为同时多类型要求；其余组合与未知域继续按完整模块推进。地形编辑继续走HTTP/MCP。
