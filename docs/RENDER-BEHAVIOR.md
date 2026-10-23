# D-01：V3渲染行为表

## R3当前检查点与项目定位

项目主要为地形预览＋编辑；R2阻挡/可通行贡献与WPM是编辑保存依赖，非单位导航/游戏模拟。当前0.4.0来源cfb6116的经典动态主网格限定链已完成分源相关CPU/race、实际GPU及代表GUI/API播放/编辑、保存/重开，见[0.4验收](ACCEPTANCE-0.4.0.md)；GUI动作内定位输入未验成，不能称全门闭合。完整冷定义/可达资源、时钟/材质/排序、冻结sample及恢复已替代旧Stand烘焙路径；仍未支持的FX等消费者准确保留，不冒全部MDX或原生等效。

R3采纳A的源序/视觉节点/Bone槽分域和原组核、完整48B TXAN，B按真实packed色/opacity/normal提示和两队列生产；C读取原定义RGB/variation/effectiveScale及NativeCamera。Terrain DNC不改unlit，当前量化/vertex lighting不是新缺失。模型normal/singular与GPU误差域按详细规格的最终冻结条款，不把单/多组统一为cofactor，也不以负scale自动翻cull冒原生。以下R2事实及明确标识的0.1/R1历史表各按来源阅读。


## R2已验基础与原生目标域裁决（2026-10-23，历史来源）

R2/0.3.0普通texture局部材质、固定destructible bshd及编辑派生/保存链已在44a0718完成限定验收；维护165fa852与119项bin清单已封存，见[0.3报告](ACCEPTANCE-0.3.0.md)。后续R3有限实证以上方新报告为准；静态裁决与V3实测均不冒原生整帧像素对照。

- **Terrain DNC不关闭**：work37/11由“白材质、Game.dll没有SetLight”推unlit，跨了目标域。work18同SHA78b857…KKWE地形原状态LIGHTING137=1、Terrain/Unit分槽、Terrain灯包围普通地面/overlay，且新静态窗口闭合base mask0未关灯。C已有LIGHT静/动通道与byte量化，B当前在vertex算灯，不能当新缺失重复修。
- **状态号另行纠错**：原work18摘要把145写成NORMALIZENORMALS有误；同域d3d8types-reference.h实际AMBIENT139、NORMALIZENORMALS143、DIFFUSEMATERIALSOURCE145。因此145=0证明材质来源Material，不证明禁normalize；work44按AMBIENT138扫描也不可沿用。此纠错不影响LIGHTING137及实际DNC反证；未据此宣称R1完整法线/颜色像素等效。
- **bshd与dshd不同**：destructible字段9给固定bitmap，按原RED anchor、alpha>128、原位置量化、clip及3bit热计数；保SavedSHD bit0/boundary，不与模型光照/ObjectLUT混域。doodad dshd布尔只提供显式GenerateShadows caster资格，完整普通加删变换及Undo链不自动bake，R2保SavedSHD并解除仅该bool的作者写拒绝。未实现bake按钮不能反推必须禁所有caster编辑。
- **影子事务**：Object.ShadowMask/Upsert/Remove/Updated同一次准备发布；Position（含只Z变化）/Definition先移旧贡献再加新，纯Rotation/Scale不动bitmap。饱和7后删除与冷重建结果可能不同，原热/冷端点分别对照，禁止宽计数替换原语义或假装任意重开图相同。原handler资格/真实记录字段若未闭合，保明确失败，不凭路径放行未知消费者。
- **动态与排序不偷改**：每顶点一矩阵索引不排除预合成group矩阵，A的R3原始链已静态闭合组生成与三身份；模型20B与24B比较器分域。0.4已保完整源定义/未来可见部件与材质并独立实例采样，不以旧Stand当前显隐删定义。逻辑源token按DOO首次遇见及源ordinal登记，不随GPU像素去重或hash排序合并；该映射仍是明确V3可复放设计，非全部原malloc地址复刻。
- **恢复保原暖态**：同Doc用FixedShadowState及完整未Apply尾部顺序恢复，保8删1的热236，不从最终7集合冷成238；首次GPU登记失败也保真实base。ShadowOnly按原固定资格独立主mesh Ready，资源目录保全部已载mask。A的RuntimeAngle为对象World唯一运行角来源，冷兼容只发生一次；同Doc恢复直接带权威姿态，不重新解释作者raw角。R2合同已有分源CPU/GPU、Western GUI恢复及独立保存/重开证据；原生像素一致性不因此获证。

bshd范围是已证固定destructible handler；水/岸浪/专用悬崖/坡道、模型动态投影与完整环境等仍在总路线。正常地表texture输入仍限冷驻留原palette，R2不热增/重排。完整冷pathing依赖虽含未编辑复杂地形，并不等于这些域的渲染/作者工具已开放。


2026-10-23维护。目标是完整War3原生可见效果；与WE编辑要求冲突时采用KKWE可编辑渲染行为。本表区分研究规则、0.1.0历史能力、R1实际合同和后续路线，不将静态研究或产品通过记作原生等效。0.1来源3186c26保持[原验收](ACCEPTANCE-0.1.0.md)；0.2最终产品33e03439已完成R1限定模块分源验收、真实窗口/保存/重开，见[新报告](ACCEPTANCE-0.2.0.md)。下表0.1列仍是历史，不冒当前全量覆盖。

## 0.1/R1历史规则与覆盖表（阶段快照，不是当前R2能力清单）

| ID | 目标行为与证据 | 0.1.0现状 | 实施归属/闭合判据 |
|---|---|---|---|
| R-01 目标身份 | 按Game.dll/KKWE版本、后端、插件、资源优先级与质量设置识别对照域；[work43 n2 §C](../../../war3dll/work43_v3_kkwe_readiness/notes/n2-kkwe-frame-endpoints-identity.md)、[work44 n3](../../../war3dll/work44_v3_war3_readiness/notes/n3-war3-frame-endpoints-identity.md) | V3来源/输入有身份；没有完整原生对照运行包 | C/根维护来源；实际模块/补丁生效与设置须运行记录，不以静态工厂当实际后端 |
| R-02 资源与采样 | 保材质层、UV/纹理动画、replaceable、过滤/寻址、mip与质量语义；[work44 n6 §1–6](../../../war3dll/work44_v3_war3_readiness/notes/n6-war3-sampling-rebind.md) | 原BLP有效mip保留；基本Repeat与4种blend，仍有简化 | R1包含原生地表UV/质量选mip/采样/分层alpha。显式KKWEEditorD3D8、Quality2/cap512、UV cache0(S64)是V3配置，不冒实机默认；普通地面选中原级单层，linear/clamp/noMip。其余材质链留总路线，MDX位与Gx位分开 |
| R-03 普通地表 | W3E作者字段驱动图层、变体、角点、法线与局部chunk；[work40高度内核](../../../war3dll/work40_kkwe_vs_kaiju_terrain_edit/notes/n1-kkwe-terrain-edit.md)、[work43 n4 §B.3](../../../war3dll/work43_v3_kkwe_readiness/notes/n4-kkwe-save-fields.md) | 普通地表与局部height已实际呈现；非完整原生地面 | R1 A输出完整7B点delta，合法变化限高度低14位；B独立核before/after和dirty闭包，保高2位及其余5B，已纳入本批相关合同/GPU和代表窗口。[571CE0普通非ramp静态规格](../tmp/research-adoption-20261022/normal-kernel/normal-spec-r0.md)仍未执行原指令或像素oracle；逐bits不能省叉积零乘项。纹理涂刷与原生全分支不因此支持 |
| R-04 荒芜/路径/地面明暗 | 纹理替换、路径/阴影等派生分开；[work43 n3表B](../../../war3dll/work43_v3_kkwe_readiness/notes/n3-kkwe-input-tools-undo.md)、[n4](../../../war3dll/work43_v3_kkwe_readiness/notes/n4-kkwe-save-fields.md) | 荒芜/原生阴影未接 | R1仅包含SavedSHD receiver子链：原SHD/边界低位→6×6halo→饱和index→Y后X seam→LUT→每chunk shade的独立显示链；对象位置取色独立。dshd是真caster布尔，由显式“生成阴影”命令消费；普通高度只重建receiver并保原SavedSHD，不能因caster为真全图拒绝。原图可能已有烘焙结果，本批未实现重新生成，caster对象写仍保守拒绝，其手动烘焙语义留后续完整模块。SavedSHD不代表全部阴影；[bshd bitmap贡献](../../../war3dll/work18_boundary_oracle/shadowgate3-contract.md)及动态投影留后续完整模块，对象和高度policy拒绝需要这些未支持派生的修改。荒芜与路径编辑后续完整闭合，bit8争议不能作为省工作理由 |
| R-05 悬崖/坡道/水/岸浪 | 专用几何、层级、水面和动态材质保持原生规则；[work40](../../../war3dll/work40_kkwe_vs_kaiju_terrain_edit/notes/n1-kkwe-terrain-edit.md)、[work20水合同](../../../war3dll/work20_water_oracle/native-water-contract.md) | 未实现 | 后续完整模块，保持在当前总路线；本批不半接、不宣称普通网格已等效 |
| R-06 环境 | 地表/对象DNC、环境雾、天气、局部灯和战争迷雾分离；[work18地面合同](../../../war3dll/work18_boundary_oracle/native-ground-contract.md)、[work44 n3 §D](../../../war3dll/work44_v3_war3_readiness/notes/n3-war3-frame-endpoints-identity.md) | 固定0.65环境＋0.35方向光；无原生环境 | R1读取实际原DNC/节点轨道，固定12:00采样Terrain/Unit两槽、EnvironmentRevision独立；显式KKWE编辑器Fog=None，原W3I游戏雾保留，不冒已在预览启用。FogOfWar/LUT/SHD另域；不是实时昼夜或完整灯雾天气 |
| R-07 模型动画 | 节点一次求值在geoset提交前，保局部/全局序列、材质显隐及billboard；[work44 n5:14–44](../../../war3dll/work44_v3_war3_readiness/notes/n5-war3-anim-attach-light.md) | 冷导入烘焙Stand且过滤不可见geoset/alpha0层，不能仅加时钟补齐 | 后续完整动态模型模块；先保完整定义，再实例采样，不把当前省略永久化 |
| R-08 蒙皮/剔除/拾取 | 采用work44纠正：拾取不等剔除，矩阵/蒙皮分支不按旧摘要臆测；[n1](../../../war3dll/work44_v3_war3_readiness/notes/n1-war3-cull-pick-verdict.md)、[n2](../../../war3dll/work44_v3_war3_readiness/notes/n2-war3-skinning-verdict.md)、[n4](../../../war3dll/work44_v3_war3_readiness/notes/n4-war3-true-culling.md) | 基础视锥、普通地面近似拾取，固定主网格 | R1仅权威profile证pathing=none且无未支持消费者的已载对象可写，保持坐标/朝向；完整原生剔除/拾取是后续模块。算法可加速，不能换掉目标行为 |
| R-09 附件/粒子/灯/丝带 | 骨骼→附件/灯/发射器更新与提交顺序，隐藏不等停积分；[work44 n5 §7–8](../../../war3dll/work44_v3_war3_readiness/notes/n5-war3-anim-attach-light.md)及其直接引用 | 未运行这些效果 | 后续完整模块；本批不半接clock/FX；不以保主网格宣称全模型等效 |
| R-10 pass/深度/透明 | 区分原生与KKWE帧首尾、clear/RT/viewport/排序及最终呈现；[work43 n2](../../../war3dll/work43_v3_kkwe_readiness/notes/n2-kkwe-frame-endpoints-identity.md)、[work44 n3](../../../war3dll/work44_v3_war3_readiness/notes/n3-war3-frame-endpoints-identity.md) | 基础opaque/cutout/alpha/additive及completion+present票据 | R1地表分层alpha及对象前独立mode2 shade pass；完整场景阶段与透明合成另完整实现。不能要求Vulkan机械调用glFinish来冒行为一致 |
| R-11 编辑与场景生命周期 | 作者局部变化、旧flight、资源世代与旧画面身份严格分离 | 局部Apply/驻留资源已有实际GPU及Western证据；当时最小化/resize尚有边界 | R1统一suspended/resizing/active、owner drawable与ViewEpoch、作业等待/失效；已取得代表min编辑恢复、最大化/还原及浏览稳定证据，历史失败仍保留；不清作者或伪呈现 |

帧尾参数另有独立纠错：work44写`PresentationInterval=0`的静态值可以引用，但不能据此写“无vsync”。[微软D3DPRESENT说明](https://learn.microsoft.com/en-us/windows/win32/direct3d9/d3dpresent)中DEFAULT近似ONE并尝试垂直同步，与IMMEDIATE不同；实际驱动/现场行为仍需运行证据，不将这项误读作为V3调度或性能依据。

## 可见状态路线与当前已消费身份

长期路线需识别真正已消费的作者、相机、环境、时间/动作和资源身份，不为未来域预留空代。R2实际使用DocID/作者Revision、Scene/Token/View/ViewEpoch、CameraRevision与EnvironmentRevision；R3实际只增SimulationRevision＋SampleSerial并记录精确采样时间，不加无独立setter的ResourceGeneration/ClockEpoch/ModelColorRevision。时钟不因capture/失败重试推进两次，未来随机、实时环境/水/FX按完整模块再冻结其实际输入。

R1冷导入纠错：`LegacyMaxDimension=512`只参与BLP的capsFold；[原TGA创建](../../../war3dll/work24_mip_audit/tga-texture-creation.asm)用原W/H，当前质量2只取原mip0，因此真实1024×512 TGA不得被当BLP裁剪或额外拒绝。TGA低级生成另域，不为本批未消费级编造缩放算法。Western冷导入及可见地表已实际呈现，CPU准备/目录登记仍不等于每张资源GPU已热，不用静态D3D路径冒原D3D现场成功。格式尝试先去扩展，TGA优先于BLP，来源优先级在各格式内部解析。

当前R3票据实际覆盖DocID/作者Revision、Scene/Token/View/ViewEpoch、CameraRevision、EnvironmentRevision，以及SimulationRevision/SampleSerial、TimelineMS/GlobalElapsedMS与ModelSampleHash；实际GPU和代表窗口均经completion＋present双门，不能仅作者revision相同便称动态画面一致。alpha192边界的生产修复以precise×255回原AlphaRef域，不加入epsilon或放宽1/2 code固定夹具容差；GPU r0/r1原失败仍保留。完整来源和限制见[0.4验收](ACCEPTANCE-0.4.0.md)，GUI seek尚未验成。

## 证据与验收门

每行以“源码规则/离线原指令/实际GPU/真实窗口/原生对照”分层。先完成选中批次全部源码、合同与跨层接线，根再集中验证；发现集中收集、完整修复后复验。D-03原生对照包需要实际目标二进制/补丁身份、相同输入、帧票据和图片/状态期望，静态矩阵不能代替。

本表没有将全部渲染效果划为本批，也没有永久排除尚未实现效果。未获授权的单位/物品编辑、整游戏UI/脚本模拟不由原生渲染目标自动扩展。
