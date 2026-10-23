# Terrain Studio Kaiju V3

## R6 / 0.7.0的r2结果与r3合同修复待验

[普通崖坡施工计划](docs/R6-CLIFF-RAMP-PLAN.md)已独立提交bd3f55a并获整批源码授权。当前为完整源码实施后的集中修复阶段，未判R6通过。

r2提交已保存：A `c0a8392`、B `1e93e4a`、最终C/完整来源 `a63a58061007da4dd08ba91c07f2ac3efd564c42`。根集中CPU/race各26主全部有终态，24主29子通过、2主1子失败、0skip，运行期间源码保持。失败为`TestR6CliffJointApplyFailureAndRetry`（含“cliff与water后绑定”子例）及`TestR2ShadowBitmapEventsAndShadowOnlyGuards`。

本批GPU真实设备/三flight及client128×96成立；serial=1/slot=0已完成fence并复制49152B。随后交换链重建导致`Present=false`，**CaptureCompleted双门回执为0，像素断言及后续门未执行**。原综合汇总“0完成读回”的不精确表述由[GPU分层澄清](tmp/acceptance-0.7.0/gpu-r1-layer-clarification-r0.md)（SHA256 `4ed83afc65efd4dd072d3d3ede63875b1566e0e3953b718f7f4bb8a895d8ffe7`）更正，原件保持；不能称0 GPU读回，也不能把一次读回冒成画面通过。旧5a7475f/r1的37次失败读回独立保留。综合原件 `tmp/acceptance-0.7.0/combined-findings-r2.json` SHA256 `4afeee2b3cf99942329c505424f4f3f2164052352477c9ac1aec5224c1ab757e`。

根已按[r3整批授权](tmp/acceptance-0.7.0/repair-authorization-r3.md)批准：B仅改`internal/render/`下`cliff_lifecycle_test.go`、`shadow_bitmap_test.go`、`renderer_r6_gpu_test.go`三个既有合同，C仅维护当前六文档，总9路径；A及所有生产、公共harness、FW、shader/SPV、版本和API保持。全部READY并由根保存来源后，按[两主选择器](tmp/acceptance-0.7.0/repair-selectors-r3.json)集中CPU/race两个失败主及完整唯一GPU，不预记通过；已过且不受影响的结果保原来源。

r3只修实际前提：晚绑定夹具先有真实水色变化/候选，ShadowOnly转drawable具合法Appearance；原回滚/退休/事件/GEOS资格保持。三次固定尺寸调整后显式RemakeSwapChain并核真实Extent/Images，新View/target身份建立后以无CaptureRequest的真实准备探针核同identity fence+Present。探针单独记录，不算PNG/42控点/三flight覆盖；失败即失败，不吞CaptureFailed或靠固定睡眠/失败截图重试。之后所有真实捕获仍严守CaptureCompleted双门及既定控点/容差。原失败、旧READY与R6历史全部保留，完整V3未完。

三项真实生产纠正以原体及输入映射为依据：保完整Query/原访问/法线写集，仅实际Position/Normal位变点及GroundCellPublication改变发布surface，17×17中心仍只重建5/6/9/10；5808B0仅辅助线先按z²+y²+x²及原存储序归一，实体normal不变；专用原indices只做XZY而不换序，须CCW+BackCull，ground/Classic已有三角索引交换仍用公共CW。原冻结API“不归一”和专用CW映射假设的明确更正、完整坐标链及原证在R6末尾追加，旧冻结包保历史身份。

C合同保合法无HANIM静态源CompileClassic成功对照；独立RenderMode=1与sphere Shading=2源同时要求专用raw保原字段、全部层/UV/法线/PTYP-PCNT-PVTX及实际 `i.model` 拒发布且无半登记。结构编译成功、ModelAsset.Unsupported的附带消费者说明与作者许可分层，不用nil error解除发布门；不增主或改B selector。

本批完整接入现存普通 cliff/ramp 冷预览及现有高度工具的 ground normal/display、独立崖坡几何/法线/范围、ground/cliff 阴影接收面和 water 直接局部更新。完整准备、干燥且实际 patch 与 NativeVisit∪ValueReverse 全资格闭包合格时，仅原高度工具写 low14；纹理、岸线/水、荒芜、active/unknown 消费者和作者 palette/拓扑/保存路线不扩大。实施期根补充裁决：任意实际 special 记录（包括 KnownNone）都不据 pathing footprint 开放本批新增的 cliff/ramp height 许可；尚未加载 5F2FD0 源模型，不能证明远端 vertex/alias 读取范围。该补证不追溯收紧 R5 原合法干陆 height：有记录时回用旧高度表/halo/dirty 门；material 原门保持。实际打开必须核完整记录数，不能按样例猜零。

C 冷链保完整原 CliffIDs/GroundIDs、真实存在探测与唯一选中正文/格式、raw MDX 全静态层纹理及 runtime ground/stock0 逻辑对象；已接 Ground 规则与真实 ColdCatalogBytes，B 从 State.Cost 预检后再 Export/GPU。app 在成功 Apply/Open 边界接纳 TerrainState，BVH 只更新真实相关 ground 三角，命中 Cell/tri/重心经 A 回原作者坐标；三 checkpoint/完整四槽 tail 保已接纳 hot 状态，失败保作者和历史。

本批真实窗口/保存验收待相关复验后由根集中执行：作者Undo/Redo 7B精确，cold seam/hot normal按事前独立参考区分，同Doc保hot PNG；唯一新域SaveAs先冻结未编辑selector3冷基线，再按独立dry热reference的零delta期望比较编辑后完整网格/WPM及非写集，同EXE新PID核保存数据cold态。暖局部工作量与冷Open/恢复分列，不冒FPS。完整局部灯、现场数值环境、特殊模型/G3和旧GUI seek未验项保留。

根另只读统计冻结Western W3E原件：231361点中RampFlag=0、水10841、blight=0（`tmp/acceptance-0.7.0/western-flags-r0.json` SHA256 `ae91056660b43a5614facfb2b4efd93c317b5decc08f7cb5ccbdbcdc54243279`，原W3E成员SHA `2234e5573fec4243e0f960bfc5fc134ae0a7251a5a2aa45de3a96238057b32f5`）。`western-candidates-r0.json` SHA256 `bf85e336b0eb23f3a3bed36231f90ac98bee6e58b877bcb072bc1f8d26ae4470` 仅列保守干崖候选，首(260,102)，不授真实作者资格。此图后续只可证明实际可达的新dry cliff域；ramp按独立CPU/既定覆盖层分别记，不能冒Western真实ramp画面已验。这是原件输入事实，没有新解包、产品Open或GUI通过。

根在r2验证前另批准 `tmp/acceptance-0.7.0/repair-authorization-r2-clarification-r0.md`（SHA256 `88152cf825b2ab51bfc1a1b8f99726e45868e30ac261e684d56ffbe0afc9152a`）：B追加第12路径 `internal/render/renderer.go` 窄接线。A的ChangedSurfaceCells保真实Position/Normal与材质发布差异并集，ground全部消费；保既有height receiver计划，额外receiver仅在旧/新既有SurfaceTriangle的Points身份、Position/Normal位模式（含正负零）或NoSurface可见性实际变化时更新。纯纹理/变体不变几何则复用，非NoSurface错误传播，比较与失败检查在资源分配前完成。不新增math/API，原26主名称及唯一完整GPU不扩大。

## 当前0.6.0限定普通水模块已验收

**根已判0.6.0 / R5限定普通水模块通过；完整V3仍未完成，GUI动作内毫秒定位输入仍未验成。**最终产品来源`8f2c711206ac9c8e81130015c032cf2ad3361d30`，完整来源、历史失败和限制见[0.6.0验收](docs/ACCEPTANCE-0.6.0.md)；原[施工规格](docs/R5-WATER-PLAN.md)及0.5/0.4封存保持。

真实Western窗口的YSha为全部45槽、0 fallback；该视角成功准备统计 Quads=751、ActiveChunks=132；实际可见水面由PNG证明，水面ROI的17100像素中17034变化；GUI暂停后整PNG一致。模型×2菜单真实点击、API模型global-offset/seek不改水并恢复，最小化隐藏约2秒相位不动。同Doc同PID冷恢复保作者、历史、水phase和PNG；合法干陆9点高度＋256raw及Undo/Redo保持完整7B，水bounds仅4块局部变化，未创建/退休水geometry。临时作者变化已撤销，原地图未写，进程exit0/crash0，30项保护保持。

CPU/race按来源分闭：4173792首轮仅13主4子及五包构建失败；7dc716a各70主179子通过、1主测试夹具失败；8f2c711只隔离该夹具并复验1主。唯一实际GPU门在7dc716a完整通过、38次flight；不能加成最终SHA全套已跑或原D3D8像素oracle。没有普通FPS、旧R4组件、无关WPM/SaveAs/新PID矩阵。真实YSha样本仅证纹理帧序，其UV/Z偏移均为0，V/Z消费另属GPU固定控例。

暂停冻结模型＋水，倍率仅模型，模型seek不重置水；水位/深浅水、岸浪、新cliff/ramp作者工具仍未开放。R6整批源码已获根授权，首轮集中发现及r1修复状态见上方，后续复验仍由根集中执行。开发固定复用新A/B/C三名GPT-6.1 Sol/max，旧三人退役，新三人不继续派生。

## 0.5.0及0.4.0历史封存检查点

**0.5.0 / R4模型正文复用限定模块已通过；完整V3仍未完成，GUI seek输入未验项继续保留。**最终来源`e6b6ce753082cab4c2053fde657d66a3636fcb39`，详[0.5.0验收记录](docs/ACCEPTANCE-0.5.0.md)。分源CPU/race、完整受控GPU、组件正负成本与真实Western暖编辑/新帧/恢复均有回执，不冒最终来源全套重跑、原生倍速或普通FPS。提交及封存身份详见报告所指清单，0.4历史封存保持。

**0.4.0 / R3已形成限定验收检查点；GUI“动作内毫秒定位”输入未验成，完整V3仍未完成。**最终来源`cfb61165d285a1e22562575edc1dbec41632f34a`，[验收记录](docs/ACCEPTANCE-0.4.0.md)分清CPU/race来源、实际Vulkan、真实GUI/API播放与编辑、唯一GUI SaveAs及新PID重开；API定位不能代替未通过的GUI输入门。维护提交`498e972c70fa59ec9d6be6133258580838d8c8a2`后已封存[153项清单](bin/0.4.0/cfb61165d285a1e22562575edc1dbec41632f34a/r3-production-r1/acceptance-manifest-r0.json)，SHA256 `09af7ffd19c9e181e19dc29a85eb98221c35f1cf5672a28f20b166649628252b`；不为文档重建产品。


项目主要用于**地形预览＋编辑**。V3的长期目标是**完整复刻War3原生渲染与WE编辑**；冲突时优先KKWE可编辑渲染方式。允许从资料充分的完整模块分批实施，性能不能成为永久省略效果的理由。当前经典动态主网格限定链已实现，完整V3尚未完成。

0.4.0已接入完整经典冷定义/全可达贴图、节点/组矩阵/GEOA/TXAN/材质、模型队列、单clock与冻结sample身份。Western为312/512可编辑profile；真实GUI BTtw新增、动作列表、暂停/×2/继续和最小化恢复通过，API暖变换/UndoRedo保相位、同Doc恢复保pose；保存仅新增DOO一行，播放不改作者历史/存盘。支持范围、未实现消费者和GUI seek未验项见上述新报告。[R4模型正文快照复用（0.5.0）](docs/R4-MODEL-SNAPSHOT-PLAN.md)已完成源码：有效输入等价时复用成功正文，每次仍生成当前时间、新header与原序队列；不改时钟、作者/保存或未闭原生可见性。实际窗口与资源计数表明暂停稳态0次采样、16320实例复用，暖变换/UndoRedo各1次采样；新owner冷恢复仍完整采样。全部来源、PNG往返和负成本以上方0.5报告为准，水/岸线、专用崖坡、FX及完整环境等总目标未取消，普通水后续限定验收以上方0.6.0报告为准；本段0.4/0.5事实按历史阅读。

## 0.3.0历史封存记录

当时最新已验来源为`44a07187615ec5a618e91023344583370578db1c`。R2在R1基础上接通普通地表纹理连续笔刷、四层pathing/footprint与WPM保存、固定bshd贡献及暖恢复。Western已完成GUI纹理手势/UndoRedo、合格NOft对象GUI新增/旋转/移动与API删除/Undo、dshd-only对象API变换、已有固定影子接收面高度与GUI恢复；最终真实GUI SaveAs、独立归档审计及同EXE新PID重开通过。原失败和分源CPU/GPU回执见[0.3.0验收](docs/ACCEPTANCE-0.3.0.md)，不冒最终HEAD全套重跑、原生像素等效或FPS结论。旧[0.2.0](docs/ACCEPTANCE-0.2.0.md)与[0.1历史](docs/ACCEPTANCE-0.1.0.md)保留。

作者W3E/DOO及编辑派生的阻挡/可通行贡献常驻，热编辑只投递有限delta到持久renderer；实际依赖变化后SaveAs生成整份selector3 WPM，不以原WPM残差猜层。这条WPM链只维护编辑与保存一致性，不做单位导航或游戏模拟。完整四层内部状态不表示已覆盖地图单位的全域runtime，单位/物品成员不编辑。普通纹理仅选择冷Open原palette中首个可寻址项，不热增重排；自动变体的私有随机序列仍是阶段设计。连续手势一次外层Undo也是V3策略，不冒KKWE外层树已完全对齐。

0.3.0当时的模型为固定Stand主网格，冷统计212441/230400格、186/512可编辑profile；固定bshd/接收面已验，当时B004仍因动态模型不开放对象写。该阶段的限制及紧接R3路线按历史阅读，0.4实际开放范围以上方新报告为准，不能据旧数量认定当前仍只有186条。未知消费者与完整halo始终预提交拒绝，格数不表示全部对象或任意笔刷范围可用。荒芜、完整模型阴影生成、FX/附件/灯、实时环境、水/岸浪、专用悬崖/坡道等继续总路线，未被取消。单位/物品编辑或整游戏UI/脚本模拟不自动加入。

## 当前运行与构建

显式预览配置为KKWEEditorD3D8、Quality2、BLP cap512、UV cache0、实际资源DNC两槽固定12:00和Fog=None，不冒现场默认或实时昼夜；FogOfWar/LUT与SHD另域。TGA保原尺寸/源mip0，不套BLP折叠。资料未提供闭合方案时可按[规则](AGENTS.md)参考V2既有格式/默认/资源回退，须标明来源与兼容裁决；不复制旧应用数据链，不把坏读降为缺失。

- [施工计划](docs/CONSTRUCTION-PLAN.md)：当前检查点、owner及后续完整模块路线。
- [渲染行为 D-01](docs/RENDER-BEHAVIOR.md)、[编辑保存依赖 D-02](docs/EDIT-SAVE-DEPENDENCIES.md)：目标、阶段合同与裁决。
- [研究基线](docs/RESEARCH-BASELINE-2026-10-22.md)、[接口](docs/INTERFACES.md)、[协议与证据](docs/PROTOCOL-AND-EVIDENCE.md)：来源分层与实际验收；旧研究输入时间点不冒当前产品状态。
- [低层来源](docs/DEPENDENCY-IMPORTS.md)：独立导入范围和许可证。

窗口提供中文原生菜单、模型/纹理选择、Open/SaveAs对话框。浏览左拖旋转、右/中拖平移、滚轮缩放；高度及普通纹理工具支持尺寸/形状和连续手势，Ctrl+Z/Y走同一历史链。SaveAs只写本项目bin下新路径，原地图只读。

“已载”表示CPU准备和目录登记，不等于GPU预热；仅实际可见同资产用于暖编辑观察。冷加载后台进行，未支持原因与数量公开，不按任意对象预算静默丢内容。V3不经过V2 service/mapdoc/terrain.Loader/nativerender，不共享其可变配置、tmp或bin。

构建入口`scripts/build.ps1`，相关验证入口`scripts/verify-related.ps1`，工具从PATH/配置发现。EXE、冻结主包/PE资源、PNG与SaveAs副本只写`bin/`；日志、诊断和scratch只写`tmp/`，均忽略。内嵌DLL沿EXE邻接释放为V3私有持久资源。单EXE无源码时以安装目录为工作根，或用绝对`-project`指定；`--version`不释放DLL或创建工作目录。

0.6.0[构建回执](tmp/build/r5-production-r0/build-result.json)：来源`8f2c711206ac9c8e81130015c032cf2ad3361d30`，CLI/PE 0.6.0、固定版本0.6.0.0，16,139,264B，EXE SHA256 `b92abe26e8a2c33f90882756e8b28134955b6e5b11b380eb8b611f3bef95eee0`；[验收产物](bin/0.6.0/8f2c711206ac9c8e81130015c032cf2ad3361d30/r5-production-r0/terrain-studio-kaiju-v3-0.6.0.exe)用于上述真实窗口。验收维护提交`c9a983e1a4863bc14358b97681eb73bda26495e8`后已封存[331项SEALED清单](bin/0.6.0/8f2c711206ac9c8e81130015c032cf2ad3361d30/r5-production-r0/acceptance-manifest-r0.json)，SHA256 `1af5505b9ef61088d0e1c8d644221a715ffee4aa2df0b92e4a1ac0fb6d3ce39d`；本次仅维护入口，不重建或修改封存报告/产物。

0.5.0[构建回执](tmp/build/r4-production-r0/build-result.json)：来源`e6b6ce753082cab4c2053fde657d66a3636fcb39`，CLI/PE 0.5.0、固定版本0.5.0.0，15,900,672B，EXE SHA256 `a9f90bebcd6141da42d80a4c143ffba888550ee83310ae9723044f036e7734fc`；[候选产物](bin/0.5.0/e6b6ce753082cab4c2053fde657d66a3636fcb39/r4-production-r0/terrain-studio-kaiju-v3-0.5.0.exe)已用于上述限定验收；本批不重复保存/新PID，GUI seek仍未验。提交及封存身份详见[清单](bin/0.5.0/e6b6ce753082cab4c2053fde657d66a3636fcb39/r4-production-r0/acceptance-manifest-r0.json)，验收维护提交`a0414fd58a69fdf310fa78e4b6b543b426175a1d`后145项已封存，清单SHA256 `e879573763da8bcd2cd8371cf8e52aa0bc608a1da8e4c69eecce2286f02811ff`。

0.4.0[构建回执](tmp/build/r3-production-r1/build-result.json)：CLI/PE 0.4.0、固定版本0.4.0.0，15,864,320B，EXE SHA256 `313549e3eea956d247a202ca3a31c9840a1fe2aa534dbaf56249d75e7846892f`；[新产物](bin/0.4.0/cfb61165d285a1e22562575edc1dbec41632f34a/r3-production-r1/terrain-studio-kaiju-v3-0.4.0.exe)按来源独立存放，已与上述验收维护提交一同封存，该历史产物仍对应上述0.4.0来源。

0.3.0历史[构建回执](tmp/build/r2-production-r2/build-result.json)：CLI/PE 0.3.0，固定版本0.3.0.0，15,505,920B，EXE SHA256 `391f094b0e3ca9a294aecedf6f45eeb05bdc7bcd9180a896fa534820deb72a9c`。[产物](bin/0.3.0/44a07187615ec5a618e91023344583370578db1c/r2-production-r2/terrain-studio-kaiju-v3-0.3.0.exe)与旧版本分目录；已封存[验收清单](bin/0.3.0/44a07187615ec5a618e91023344583370578db1c/r2-production-r2/acceptance-manifest-r0.json)，SHA256 `bac1014e1a8bb1e7bfe2424dc80e62da32d76f84ae915bff2d69733bad804da6`，绑定产品与维护提交165fa852；不为纯维护重建EXE。
