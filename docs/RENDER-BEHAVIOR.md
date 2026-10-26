# D-01：当前渲染行为矩阵

R16／0.17.0 新消费者已落源、待验：实际含 RIBB 的普通模型与通用 shore 由单一 model-owned controller 发布 GEOS／PRE2／Ribbon；full 原后序逐 node，simple 零 Ribbon tick。普通动画读每 host 轮缓存 DWORD，shore 用该轮未乘倍率／未套暂停的 signed increment，经原 f32 秒×1000／ftol；每 Ribbon 节点独立读 DWORD。无 pose 保两个 last；0-pose 只换共同头并保真实 visual Frame／GLBS／World／Camera，不能冒新姿态。该 host 轮政策是 V3 有限外层适配，旧无 Ribbon 的水／PRE2 规则保持。当前目标与计划已停止，全部子代理退休；恢复条件见[停工交接](HANDOFF-2026-10-26-R16.md)。

首实现提交 `6f0da4d2772c2c69b22be20869a9413f49634c84` 的[五包类型编译](../tmp/r16-20261026/root-coordination/typecheck-r2/summary.json)已过；根 [CPU r0](../tmp/r16-20261026/root-coordination/cpu-r0/summary.json)和 [race r0](../tmp/r16-20261026/root-coordination/race-r0/summary.json)各 89 主过／9 主失败、123 子过／4 子失败、0 skip，均 exit 1，未报告 DATA RACE。九主为 A1＋B2＋C6（app2＋sceneimport4）；当前目标和计划已停止，全部 owner 退休，维修字节未集中复验。恢复约束见[停工交接](HANDOFF-2026-10-26-R16.md)，仅使用 GPT-6.1 Sol/max。

[GPU 独立生成 r0](../tmp/r16-20261026/root-coordination/gpu-input-generation-r0/summary.json)和 [HTTP 独立生成 r0](../tmp/r16-20261026/root-coordination/http-input-generation-r0/summary.json)已实际失败，旧空目录和五个部分源保留；完整输入／gold 尚未生成冻结。0.17 产品 EXE、唯一受控 GPU、实际 HTTP/MCP 与 PNG、Save 和同 EXE 新 PID 尚未执行。渲染主验收仍未完成，完整维修及验收记录随第二检查点保存。

全原 MTLS 静态层、ReplaceableID／sampler 和全 2*cap 槽保留，WORD 仅逐值零扩 UInt32；共同前 10000 项后原 CRT 排序，empty／hidden／alpha0／零层仍占一项。B 状态是逻辑准备计数，实际完成来自匹配 flight 的 Receipt.RibbonSampleHash。[A 颜色 r4](../tmp/r16-20261026/a-native-implementation-astra-r0/colors-mdl-addendum-r4.md)明确 MDX static wire 0/2 交换成 typed RGB；KRCO key／tangent 保 raw 顺序，setter 最终 z/y/x 入 RGB。当前 MDL static 翻转与 KRCO 原向量是 V3 兼容事实，缺原 KKWE 文本入口证据，不称原生 MDL 文法或颜色 1:1。
2026-10-26 更新；最新已验为[0.16.0](ACCEPTANCE-0.16.0.md)。R15受支持category-C热作者、全部直接水/岸浪/PRE2和Native派生、历史/恢复与保存冷开通过。目标为完整War3真实渲染1:1，与编辑冲突时优先KKWE可编辑渲染；表内“已验”不等于原生整帧等效。

[R15／0.16](R15-SPECIAL-AUTHOR-PLAN.md)特殊热作者沿真实dirty WORD0x8000延迟Build贯通普通槽/水/岸浪/PRE2，不以footprint或即时伪造构造替代。实际HTTP/MCP与保存冷开均通过，未覆盖组合仍受完整消费者政策约束。

[R14](R14-WATER-AUTHOR-PLAN.md)受支持闭环已验；真实岸浪仅由Build/Water/Shore调度，Height不虚构构造。Deferred作者保display更新而不抢PN，Native normal沿原维护生成；未知字段继续明确拒绝实际所需访问。

R15结果以[根最终汇总](../tmp/r15-20261026/root-coordination/acceptance-r4-final/summary.json)及[0.16.0验收报告](ACCEPTANCE-0.16.0.md)为准：十包CPU/race各91主（26新＋65直接旧）/118子、0skip，唯一受控Vulkan六copy＋一次实际旧无图包/十控点通过且六图已看。真实客户端main八phase五图、新PID一图、off六phase两图全部通过，根逐张看过八图；唯一Save与完整独立审计通过。r4只修独立引用/助手和维护，沿用未变产品源的r3 CPU/race/GPU与同一EXE，不虚构重跑。

## 当前能力与缺口

| 范围 | 当前已验事实 | 精确边界 |
|---|---|---|
| 普通地面与纹理 | 原生目标UV/质量选mip/采样/分层alpha、含Noise的low14高度局部更新、普通texture及完整7B派生；[0.2](ACCEPTANCE-0.2.0.md)/[0.3](ACCEPTANCE-0.3.0.md)/[0.13](ACCEPTANCE-0.13.0.md) | 不是所有额外形变/普通地面分支的原生像素oracle |
| 材质表与调度 | 完整MaterialUniverse、合法append、每块BuiltPalette/执行态、logical cold/延迟维护/Scope与同Doc恢复；[0.12](ACCEPTANCE-0.12.0.md) | 作者表变化不强迫全图重绑；维护合同不等于原生速度或Go heap峰值 |
| 荒芜 | 现存荒芜选图/显示及干陆置清、暖派生/显示开关/历史/保存；[0.8](ACCEPTANCE-0.8.0.md)/[0.9](ACCEPTANCE-0.9.0.md) | 任意荒芜高度、复杂混合域未统一开放；ShowBlight仅显示状态 |
| cliff/ramp | 普通几何/法线/bounds/receiver、五层级算子/完整水尾135、CliffID真追加、native/composite坡道；[0.12](ACCEPTANCE-0.12.0.md)/[0.15](ACCEPTANCE-0.15.0.md) | 仍核完整资源和资格，不由已有工具推出全部混合作者语义；sticky头是明确V3策略 |
| 普通水 | 真实Water.slk全帧槽、ground/layer/ramp深度/色、UV/Z/纹理phase、deep/shallow、Dormant首型与暖全干保持、Native packedXY及直接派生；[0.15](ACCEPTANCE-0.15.0.md) | 运行形变/未初始化heap仍未完成，未知实际所需字段typed拒绝，不冒大图整域或任意水位等效 |
| 岸浪与PRE2 | 实际三族模型、W3I崖/滚岸门、原mask/变体/Stand、必要通用PRE2模拟/材质/common24B kind2/quad、局部生灭和暖恢复；[0.14](ACCEPTANCE-0.14.0.md) | 原机逐像素未对照；RuntimeSourceKey缓存与非有限primitive消费是明确V3裁决 |
| 特殊地形 | 原冷预览及R15有序C类作者、自动层清退、全部直接Build/历史/恢复/保存冷开；[0.16](ACCEPTANCE-0.16.0.md) | 模型读域不被footprint裁剪；特殊尾不存普通Angle/Scale/Z；普通B桥top另域 |
| 顶部/桥面与全图offset | 原ground SurfaceTriangle/BVH不等于任意模型顶部 | 普通B类walkable桥top、完整GUI射线与全图偏移仍属独立全局缺口；本阶段不新增SurfaceQuery，不用普通桥Angle代special方向语义 |
| 经典模型 | 完整合格经典主网格、TRS/GEOA/材质/TXAN、实例时钟、两队列和暖快照；普通/混合/纯效果共用PRE2；[0.4](ACCEPTANCE-0.4.0.md)/[0.14](ACCEPTANCE-0.14.0.md) | PREM、丝带、附件、其余分支和完整场景排序仍待后续模块，不能由PRE2推出全部FX |
| 环境与影子 | 实际DNC Terrain/Unit两槽固定12:00、Fog=None、FogOfWar/LUT、SavedSHD receiver及固定destructible bshd；[0.2](ACCEPTANCE-0.2.0.md)/[0.3](ACCEPTANCE-0.3.0.md) | 实时昼夜、局部灯、完整雾/天气、动态投影及显式GenerateShadows未实现 |
| 宿主与呈现 | 后台加载、实际drawable/相机/视口代、局部Apply、旧flight/lease、同Doc暖恢复、completion＋present和新帧/PNG | 现有票据不代替原目标二进制/后端的实际配对；0.4 GUI动作内seek未验成保历史限制 |
| PathModel/边界等 | WPM作为编辑/保存派生已验 | PathModel/CTerrainBounds四边显示、完整剔除/拾取、零售整帧和配对性能未闭 |

显式配置为KKWEEditorD3D8、Quality2、BLP cap512、UV cache0和固定12:00/Fog=None，不冒原进程默认。TGA保原W/H、当前质量选源mip0，不套BLP capsFold；去扩展后TGA→BLP，来源优先级在各格式内部解析。完整底层来源见[依赖导入](DEPENDENCY-IMPORTS.md)及各阶段计划。

## 持续有效的原生纠错

[历史研究基线](RESEARCH-BASELINE-2026-10-22.md)保V3-R01至V3-R18的原始来源和形成时裁决；下列行为约束继续生效，不沿用该文旧产品状态。

| 裁决 | 当前约束与直接依据 |
|---|---|
| V3-R01/02/15 剔除、拾取与group | [work44拾取](../../../war3dll/work44_v3_war3_readiness/notes/n1-war3-cull-pick-verdict.md)不等于geoset视锥；[蒙皮裁决](../../../war3dll/work44_v3_war3_readiness/notes/n2-war3-skinning-verdict.md)的一顶点一索引可选择预合成group矩阵，不能改成第一骨。保持源节点序/视觉ID/Bone槽分域、原组核和单/多组normal分支，不以负scale自动翻cull |
| V3-R03/16 动态与排序 | 节点先于geoset，完整未来可见定义保留；20B模型与24B FX比较器、KKWE调用域分开。源token保首次遇见/源ordinal，不能随像素去重或hash排序合并；[动画依据](../../../war3dll/work44_v3_war3_readiness/notes/n5-war3-anim-attach-light.md) |
| V3-R07/09 资源与目标域 | MDX位不直接当Gx位；缺失、坏读、回退与渲染降级分开。静态默认后端不等于实际进程，KKWE GL glFinish不等于Game提交端点；[采样](../../../war3dll/work44_v3_war3_readiness/notes/n6-war3-sampling-rebind.md)、[KKWE帧](../../../war3dll/work43_v3_kkwe_readiness/notes/n2-kkwe-frame-endpoints-identity.md) |
| V3-R11 普通法线 | [571CE0静态规格](../tmp/research-adoption-20261022/normal-kernel/normal-spec-r0.md)：同轴两邻都在才差分，边沿该轴零坡度，非ramp用raw ground；保原叉积与零乘项顺序，不用实数代数简式消符号零。静态闭证与产品GPU不冒原指令/原生像素实测 |
| V3-R12 Present | PresentationInterval=0只记静态值，不能推“无vsync”；[D3DPRESENT纠错依据](https://learn.microsoft.com/en-us/windows/win32/direct3d9/d3dpresent)中的DEFAULT与IMMEDIATE不同，实际等待需现场证据 |
| V3-R13/14 DNC与状态号 | [KKWE地面合同](../../../war3dll/work18_boundary_oracle/native-ground-contract.md)和[实际DNC色](../../../war3dll/work18_boundary_oracle/dnc-color-contract.md)闭合LIGHTING137与Terrain/Unit槽，不能由Game零SetLight或白材质推unlit。[枚举](../../../war3dll/work18_boundary_oracle/d3d8types-reference.h)实际AMBIENT139、NORMALIZENORMALS143、DIFFUSEMATERIALSOURCE145；145=0不证明禁normalize |
| V3-R08 性能端点 | 旧600.8ms含capture，旧43MB/整代换场景来自旧V2；GPU计时关闭不等于无GPU。禁止推广为当前热点，禁止相加inclusive父子或独立CPU/GPU时间 |

V3-R04/05/06/10/17/18的作者、派生、写集和热冷影子约束见[D-02](EDIT-SAVE-DEPENDENCIES.md)。Terrain DNC不关灯，模型Object LUT、GEOA与opacity保分域量化；alpha边界按precise×255回原整数AlphaRef域，不加epsilon或扩大容差。

0.12正常ground tag直接index，stock0为FF、CornerMask独立，F0只保空组标记；Wet取真实depth而非仅WaterFlag。旧夹具和生产偏差的各次失败/修复按[最终报告](ACCEPTANCE-0.12.0.md)保来源，不能把旧失败写成未执行。

## 身份、恢复与验收

作者、相机、环境、SimulationRevision/SampleSerial及Scene/Token/View/ViewEpoch分别识别；模型、水与地形派生hash绑定真实sample。Pause冻结场景，模型seek/倍率不重置水；capture/失败重试不推进两次。恢复保暖饱和计数、Surface/Blight/Palette、scope/schedule、模型/水时钟及完整有序尾，不从最终集合冷建冒同Doc状态。

源码/离线参考/产品CPU/race/真实GPU/真实PNG/原生对照分层。[0.15唯一GPU](../tmp/verification/r14-water-gpu-r1/summary.json)通过5copy＋1实际旧无图包、3个事前独立内部控点，五张受控恒色图由根实际查看。真实客户端main5＋冷开1＋off2共8张另验，不能用受控素材、计数或hash代替原生整帧像素对照。

50A3B0的Upper空/首byte`_`回Ground，Ground同空为零；NOTH才标Nothing，55EDC0(0)返回−1而不append/取纹理。原值/有效值/回退来源保持，F结果与字段类型分开。修复后[同ROI](../tmp/r14-20261025/b-black-display-after-r0/comparison-r0.json)opaque black由25937降0，实际黑框消失；未改变真实F→stock0/packedFF消费，也不推广为全图像素1:1。

固定VIEW法线经相机正交转置到Unit light域是V3桥，原Gx光照传输尚未完整闭证。合法零段保NaN sample/quad/hash，shader裁非有限primitive与有限实际源缓存Doc释放政策同属明确V3裁决，不冒原生逐像素或缓存完全等效。R14产品链已在受支持域通过，不把18个Sha行类推为同时多类型要求；其余组合与未知域继续按完整模块推进。地形编辑继续走HTTP/MCP。
