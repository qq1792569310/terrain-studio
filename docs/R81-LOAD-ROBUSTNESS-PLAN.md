# R81：加载容错——局部坏资源不再丢整个对象

2026-11-01。起点4fd30cd，分支codex/r81-robust。本文与实现同检查点保存：实现与直接CPU测试已完成，race、产品构建、HTTP及GPU由根集中执行，不预填通过；不改版本三处。阶段状态只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 1. 范围

输入为根用临时调查程序（`tmp/survey-r78/main.go`）冷准备约40张真实地图得到的失败清单。七项按影响处理：BLP 1×1后表项、层TextureID越界、PRE2参数、源法线、mip声明、地图`TerrainArt\Terrain.slk`、单位主模型路径。原则是贴近原生、每项最小改动、不加防御分支；“缺失／稀疏／坏读／坏值”保持如实，只是局部坏资源不再拒整个对象或整张图。

不处理：受保护地图缺W3E（“原包没有该成员”）、死亡对象状态机、可视事件、编辑器标记。

## 2. 逐项根因与裁决

| # | 现象（前） | 根因 | 原生依据 | 裁决 |
|---|---|---|---|---|
| 1／5 | buildings2.blp“JPEG缺SOI”拒building2.mdx（109摆放）；Mayoi_G／sonicskn／wea／HighElfArcher／Ranger／HeroPitlord／Gargoyle／npc_mx_hfjd_10“mip声明越界／缺失后再现” | 全部坏项都在头宽高折半到1×1**之后**：512²的buildings2在mip10/11写0xD9填充，128²的Gargoyle在mip8写随机字节，其余为1×1之后的半声明或越界。V3仍逐项解码校验这些尾项 | 原`7BEA60`按头宽高折半到1×1计逻辑级数，`7BF9AC`级号≥count返回0，之后表项从不读取（[textures_engine §2/§4](../../../war3dll/work15_model_format_engine/notes/textures_engine.md)）。真实JPEG头/扫描布局正常，可解 | **原生**：`textureLevels`级数止于1×1；缺席级仍照常折半保持级号。级数内空洞仍是坏值并拒 |
| 1 | 正文确实不可解时整件拒载 | 贴图解码失败直接上抛 | 原回调`197ED0/197F80`解码失败换默认纹理并记“replaced with default”（[work59 §1](../../../war3dll/work59_png_texture/docs/00-结论汇总.md)） | **V3政策，待原生证**：正文／头／级表不可解（`textureContentError`）时绑定1×1不透明白替代，模型照画，诊断“模型贴图坏读替代”。缺失、地图坏读I/O、预算仍按原拒 |
| 2 | LampPillar2.mdx“层1的TextureID 1越界”拒整件（17摆放） | TEXS只1条，第二材质层TextureID=1；编译期越界即拒 | 原`6F13CA00`按`4*TextureID+base`直接取句柄，不校验上界；原生对层字段无整件硬失败（[373 §1](../../../war3dll/work37_native_vs_kaiju_render/docs/373-RenderMode-FilterMode-Shading原生语义与V3硬失败门对照.md)、[r72原件](../../../war3dll/work37_native_vs_kaiju_render/evidence/r72/rendermode-filtermode-shading-native.txt)） | **V3政策，待原生证**：正越界层照发布，冷需求标`OutsideTEXS`，资源层绑定同一1×1白替代（D3D固定管线未绑纹理的stage读作白），诊断“模型源值替代（坏值）”。负值仍拒 |
| 3 | zsw_SMHCA (8)“寿命、图集或分段参数无效”（15）；tx_NEWABG (27)“PRE2材质/头尾模式”（4） | 前者Time=3（另见Moon_zhiwu Time=2），后者PRE2#0 HeadOrTail=1698164 | 原`13E0F0`把Time×LifeSpan直接作两段切点、不钳；HeadOrTail只有0/1/2调`19F010`，其余不调，保基类`19CC60`默认`flags|6`即仅头部、TailLength=1.0（[pre2-from-mdx](../../../war3dll/work15_model_format_engine/particle_evidence/pre2-from-mdx.json)、[base-constructor](../../../war3dll/work15_model_format_engine/particle_evidence/pre2-base-constructor.json)、[head-tail-setter](../../../war3dll/work15_model_format_engine/particle_evidence/pre2-head-tail-setter.json)） | **原生**：去掉Time∈[0,1]门，照原式编译（后段不可达或负跨度与原生一致）；HeadOrTail>2按原默认仅头部、TailLength=1。原值由原生正常消费，不记诊断 |
| 4 | 原版PillarsRuined.mdx“GEOS0源法线缺失或含非有限值”（14）；busiwufu zhuangshiwuer (19)（1） | war3.mpq原件五个GEOS的NRMS计数均为0；旧政策拒绝修复后的法线 | 原GEOS解析只按固定序校验子块tag，不校验NRMS计数或数值（[mdx_chunks_engine §2.8](../../../war3dll/work15_model_format_engine/notes/mdx_chunks_engine.md)）；暴雪原件在原生正常显示 | **V3政策，待原生证**：沿已有修复（三角形法线，无相邻面取(0,0,1)）照画；`ClassicDefinitionInfo.SourceNormalsRepaired`标明，诊断“模型源法线修复”，不冒原法线 |
| 6 | F177E9C7／0F3A5842／C39F6F4C／87D32F77整图失败：“Terrain.slk（来源map）坏读” | 这四图的(listfile)或UnitUI.slk有重复散列，快照路径不可用，退回单名核实；`OpenFileEx`返回`ERROR_FILE_NOT_FOUND`时被当成坏读 | 直接解密四图原哈希表全表扫描：均无`TerrainArt\Terrain.slk`散列（也无CliffTypes.slk）；listfile条目只是残留名。按名称散列未命中即本归档无此成员，归档链进入客户端 | **原生**：单名核实中`ERROR_FILE_NOT_FOUND`为“本归档无此成员”，交下一归档；其它打开错误仍是坏读 |
| 7 | B351B5BF etol“缺少主模型file”（8）；DotA nshp（1）与ewsp系“模型缺失.mdl”（10） | 不是解析bug：w3u把umdl显式写""或".mdl"（同条清空影子、建造、科技，HP 10⁹、Avul），是马甲／视野单位惯例 | umdl的UnitMetaData canBeEmpty=0；运行时字段读取命中修改记录即用其值（[work49 unit_mods §3/§4](../../../war3dll/work49_unit_ability_objdata/notes/unit_mods.md)）；模型源为0时直接返回、无默认模型（[359](../../../war3dll/work37_native_vs_kaiju_render/docs/359-附件E1选源语义.md)，附件同类入口） | **V3政策，待原生证**：保持不装模型，只把原因改写为“物编umdl显式为空模型”，不再报成表内缺file或资源缺失 |

## 3. 改动文件

| 文件 | 改动 |
|---|---|
| internal/war3/mdx/classic_compile.go | 正越界层TextureID入冷需求（map＋排序，避免巨型索引分配）；去源法线拒绝，写`SourceNormalsRepaired` |
| internal/war3/mdx/classic_definition_types.go | `ClassicTextureRequirement.OutsideTEXS`、`ClassicDefinitionInfo.SourceNormalsRepaired`（占原填充字节，Info仍184B） |
| internal/war3/mdx/classic_definition.go／classic_sample.go | `outsideTEXS`查询；采样只放行冷登记过的越界值 |
| internal/war3/mdx/game_model_compile.go／mdx.go | Game聚合同样不因源法线修复拒绝；字段注释 |
| internal/war3/mdx/pre2_definition.go | 去Time区间门；HeadOrTail>2原默认；FilterMode>4仍未支持 |
| internal/sceneimport/assets.go／model_budget.go | 级数止于1×1；`textureContentError`标正文不可解 |
| internal/sceneimport/texture_substitute.go（新） | 1×1白替代纹理与越界层绑定 |
| internal/sceneimport/classic_resources.go／pre2_resources.go／ribbon_resources.go | `classicTexture`多返回替代说明；三处消费者记诊断；越界层与法线修复记诊断 |
| internal/sceneimport/unit_item_resources.go | 物编显式空模型原因 |
| internal/stormlib/named_members.go | 单名核实`ERROR_FILE_NOT_FOUND`为本归档无此成员 |

## 4. 测试

新`internal/war3/mdx/load_robustness_r81_test.go`（越界层编译与采样、空NRMS修复且两编译路径一致、Time>1原式切点与运行、HeadOrTail>2原默认及FilterMode>4仍拒）；新`internal/sceneimport/load_robustness_r81_test.go`（1×1后填充表项不读而级内空洞仍坏值、不可解贴图替代且缺失仍拒、KMTF越界层替代、坏法线诊断、物编空模型原因）。三个旧测试编码的旧政策正是本轮反转项，原地改为新断言：`TestR3ClassicDefinitionGroupBoundsAndSourceNormalSafety`、`TestSceneImportIgnoresMalformedTableAfterNativeOnePixelLevel`（原RejectsMalformedOnePixelMipTail）、`TestR3SceneImportFormatPriorityAndCorruptReadStayDistinct`（坏TGA改为坏读替代，仍不被BLP掩盖）。

## 5. 真实地图前后

前为根调查原件（`tmp/survey-r78/out1~3.txt`、`out4913.txt`），后为本分支同程序重跑（原件`tmp/wt/r81-robust-temp/after-*.txt`、逐图对比`compare.txt`）。列为models/objects，及“摆放未显示／场景未显示／单位未就绪”计数。

| 图 | 前 | 后 | 未显示 前→后 | 剩余 |
|---|---|---|---|---|
| 0D736B6F | 213/15308 | 219/15440 | 126/16/14→0/8/8 | 8编辑器标记 |
| 4913CAE9 | 230/5513 | 235/5532 | 89/27/17→75/21/12 | 死亡状态、标记；Moon_zhiwu过PRE2后撞256MiB模型冷预算 |
| 3F515EEB | 320/4696 | 322/4715 | 19/2/0→0/0/0 | — |
| 984DBE97 | 87/1439 | 89/1440 | 0/11/11→0/10/10 | 10编辑器标记 |
| busiwufu_base | 50/631 | 51/632 | 1/1/0→0/0/0 | — |
| F177E9C7／0F3A5842／C39F6F4C／87D32F77 | 整图失败 | 5/584、227/3381、209/3001、297/7216 | →0/0/0 | — |
| B351B5BF／DotA | 157/2986、141/5331 | 不变 | 不变 | 原因改为物编显式空模型 |

其余27张已准备图计数逐项不变；4张受保护W3E图仍“原包没有该成员”。三张含替代/修复的图另经`render.NewModelRecoveryState`冷CPU接纳（0D736B6F、4913CAE9、busiwufu_base），未做GPU。

直接相关旧测试中，`TestR3SceneImportUnsupportedMaterialCannotPoisonWholeScene`（Game标量结果缺失）、`TestR41SceneGamePRE2VisibilityViews`／`TestR39`／`TestR40`（独立oracle在worktree的`tmp/`下不存在）、`TestR29`／`TestR30`／`TestR34`（ClassicDefinition等布局常量560/728与实际568/128不符）以`go test -overlay`把本轮文件换回HEAD原文复核，失败信息与数值逐字相同，属基线既有漂移，非本轮回归；`ClassicDefinitionInfo`前后均为184B。

## 6. 缺证请求

1. 默认纹理：`197ED0/197F80`失败分支`sub_6F1941B0(0)`得到的默认纹理像素（颜色／尺寸／alpha）及实际绘制；V3暂用1×1不透明白。
2. 越界层：`6F13CA00`读`TEXS[TextureID]`越界时句柄数组尾部内容，及该层在D3D9绘制为“未绑纹理stage”还是跳过；样本rpg\0D736B6F的war3mapImported\LampPillar2.mdx第二GEOS原生截图。
3. 源法线：NRMS计数0时原顶点缓冲法线取值与光照效果；样本war3.mpq的PillarsRuined.mdx原生截图。
4. 单位空模型：游戏侧CUnitUI装载对w3u umdl=""／".mdl"是否回落基础UnitUI file；样本DotA ewsp系与B351B5BF etol。
5. PRE2 FilterMode>4：原零材质（mode0、无disable位）的实际绘制；R81b起V3按Gx模式0画成不透明，待原生截图核对，未见真实样本。

## 7. 已知缺口

- 明确缺失的贴图仍拒整件（原生同样换默认纹理），本轮调查未见此类样本，未改。（R81b已改，见§8）
- PRE2 LifeSpan<0或Rows／Columns为0仍拒整个PRE2（原生会除零），未见真实样本，未做逐发射器停用。（R81b已改，见§8）
- BLP头hasMips=0时原生只读首级，V3仍读已声明级；未见真实失败。
- 含替代或修复诊断的模型沿现`modelConsumer`规则不可编辑（显示不受影响）。
- 4913CAE9的Moon_zhiwu单位撞联合模型冷预算（需269122053，上限268435456），属预算常量，未改。（R81b已提上限，见§8）

## 8. R81b：冷预算、缺图替代与PRE2逐发射器停用

2026-11-01。起点0af7772（R81已并入MAIN），分支codex/r81b。实现与直接CPU测试完成；race、产品构建、HTTP及GPU仍由根集中执行，不预填通过。

### 8.1 改动与裁决

| 项 | 前 | 改为 | 依据与裁决 |
|---|---|---|---|
| 冷预算上限 | `ModelColdLimitBytes`与app进程级冷账`effectColdLimit`均256MiB；4913CAE9的Moon_zhiwu在贴图9处需270275413被拒 | 两者同提到1GiB | 原生没有这种硬上限，覆盖全面优先；上限仍保留以拦病态输入。1GiB是逻辑冷账，不冒heap实测峰值。[INTERFACES](INTERFACES.md)对应说明已改 |
| 明确缺失的贴图 | TGA与BLP两候选在地图与客户端都明确缺失时拒整件 | 主网格、PRE2、RIBB三路统一绑同一1×1白替代，模型照画；诊断“模型贴图缺失替代”，分类仍为缺失，逻辑来源与坏读替代分开 | 原生解码失败换默认纹理并记“not loaded -- replaced with default”（[work59 §1](../../../war3dll/work59_png_texture/docs/00-结论汇总.md)、[textures_deep §4](../../../war3dll/work15_model_format_engine/notes/textures_deep.md)）；工厂入口只接已打开句柄，打开失败分支未取证。**V3政策，待原生证**。坏读I/O、replaceable无明确资源、未支持采样声明仍拒 |
| PRE2寿命为负、图集行列为0 | 拒整个PRE2定义 | 只停用该发射器：源序槽、发布树与纹理绑定照旧，运行时不建池、不发射、无可画粒子；诊断“PRE2发射器停用”，写明PRE2序号与原因 | 原[13E0F0](../../../war3dll/work15_model_format_engine/particle_evidence/pre2-from-mdx.json)只把EmissionRate钳到≥0，LifeSpan原样下传：池容量rate×1.15×life经`_ftoui3`回绕到近2^32，粒子出生即死；[19F0C0](../../../war3dll/work15_model_format_engine/particle_evidence/round11-sprite-grid-setter.json)直接求1/行、1/列，0时格宽无穷、UV非有限。原生都画不出有效粒子。**V3政策，待原生证** |
| PRE2 FilterMode>4 | 以“PRE2材质模式未支持”拒整个PRE2 | 不停用：保留[sub_6F0E44A0](../../../war3dll/work15_model_format_engine/particle_evidence/pre2-material-defaults.json)清零材质（disable=0、Gx模式0），节点Unshaded/Unfogged位照叠，照常发射与绘制；renderer按经典层同一混合表把Gx模式0画成不透明（不混合、写深度、不做alpha测试） | **原生**：13E0F0的switch只有0..4，default不改清零材质，发射器照常构造。绘制效果待截图核对（§6第5条） |

非有限静态参数、segment颜色／大小仍按R66已闭的原源门拒整个PRE2，不在本批放宽。

### 8.2 改动文件

| 文件 | 改动 |
|---|---|
| internal/sceneimport/model_budget.go、internal/app/effect_resources.go、docs/INTERFACES.md | 两冷上限同提到1GiB，说明联动 |
| internal/sceneimport/texture_substitute.go | `textureSubstitution`区分缺失／坏读；`missingTexture`缺图替代 |
| internal/sceneimport/classic_resources.go（热点，最小接线） | `classicTexture`第三返回值改为`textureSubstitution`；两候选均缺时走缺图替代；主网格按Feature记诊断 |
| internal/sceneimport/pre2_resources.go、ribbon_resources.go | 按Feature记“PRE2／RIBB”诊断；PRE2停用发射器具名诊断 |
| internal/war3/mdx/pre2_definition.go、pre2_runtime.go | 逐发射器`disabled`原因与`DisabledEmitters()`；FilterMode>4保清零材质；`stepEmitter`对停用发射器只保槽 |
| internal/render/pre2_frame.go、pre2_material.go | PRE2接受Gx模式0；不透明模式alphaRef=0 |

### 8.3 测试

新增：`internal/war3/mdx/load_robustness_r81b_test.go`（三种坏参数只停该发射器、正常发射器照常出粒子、停用者不建池；FilterMode>4清零材质叠节点位且照常发射）、`internal/sceneimport/load_robustness_r81b_test.go`（三路共用贴图缺失都绑替代并记缺失、不记坏读；坏发射器具名诊断且模型与其余绑定照常）、`internal/render/pre2_load_robustness_r81b_test.go`（MDX二进制FilterMode=5按Gx模式0出draw，管线不混合、写深度、alphaRef=0；同包停用发射器无粒子无几何、不另建管线）。

编码旧政策的旧测试原地改为新断言：R81的缺图拒绝与FilterMode>4未支持两处、`TestR3SceneImportFormatPriorityAndCorruptReadStayDistinct`（只由未来KMTF可达的c.blp改为须记缺失替代）、`TestR32SceneImportGameShoreRequestsSlotsAndRecovery`两个子测试（原以缺图触发失败，改为客户端贴图坏读、TEXS未支持采样声明，保原分类与整族隔离意图）。

直接相关旧测试中`TestR13PRE2PoolGrowthReservesWholeNewArrays`（池长度229／230边界）、`TestR3SceneImportUnsupportedMaterialCannotPoisonWholeScene`、`TestR45SceneGameKRTXNativeWireLoading`（报价与冻结上界）、app的`TestR32ShoreSlotsRandomLifecycleAndRecovery`（TerrainZFog夹具前置）以`go test -overlay`换回HEAD原文复核，失败信息逐字相同，属基线既有，非本批回归。

### 8.4 真实地图前后

前后均为同一调查程序（`tmp/survey-r78`）、同一组42张图：前在0af7772构建，后为本分支。原件在`tmp/wt/r81-robust-temp/r81b/`（`before-all.txt`、`after-all.txt`、逐图`compare.txt`；4913CAE9另有未截断原因`full-before-4913.txt`／`full-after-4913.txt`）。

| 图 | 前 models/objects | 后 | 未显示 摆放／场景／单位 前→后 | 说明 |
|---|---|---|---|---|
| 4913CAE9 | 241/5607 | 242/5608 | 0/12/12→0/11/11 | Moon_zhiwu单位不再被预算拒绝；剩余11为编辑器标记；渲染CPU冷接纳通过 |
| 其余41张 | — | 逐项不变 | 不变 | 含4张受保护W3E图仍“原包没有该成员” |

本组地图里没有明确缺失的贴图，也没有PRE2坏参数或FilterMode>4，这两项只由直接测试覆盖。

### 8.5 缺证请求

6. 缺图默认纹理：贴图在地图与客户端都打不开时（Storm打开失败，未进`197450`工厂），模型材质层是否同样得到`sub_6F1941B0(0)`默认纹理及其像素；V3暂与坏读共用1×1白。
7. PRE2坏参数：LifeSpan<0时原池容量回绕后的实际分配（失败／崩溃／无粒子），以及Rows或Columns为0时粒子是否完全不可见；V3按停用该发射器处理。

### 8.6 已知缺口

- 非有限静态参数／segment、PRE2轨道结构错误、PRE2 TextureID越出TEXS仍拒整个PRE2；replaceable无明确资源仍拒整件。均未见真实样本。
- 含缺图替代或停用发射器诊断的模型沿`modelConsumer`规则不可编辑（显示不受影响）。
- PRE2 Gx模式0只验了CPU打包与管线设置（fake资源），未上GPU。
