# R85：渲染一致性小修（Unshaded／天气速度／HP0单位死亡外观）

2026-11-01。分支codex/r85-polish，基于MAIN dba5136（含R77附件、R78对象影子／ubersplat、R79 PREM、R80局部灯、R82预置死亡外观）。计划与实现同一检查点保存；实际阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

三项按原生证据逐项核对：第1项V3已一致，只记结论；第2项V3已一致，指令所据的387／388两条结论与已封原件冲突，不改产品代码，只加守护测试并提复核请求；第3项实际修改。未改shader／SPV、`internal/render/ground_image.go`及R78贴地层文件。

## 1. Unshaded逐层语义：已一致，不改

原生依据：
- [384](../../../war3dll/work37_native_vs_kaiju_render/docs/384-R80-Unshaded原生实现-Diffuse与Emissive换位.md)§2–4：层flags bit0经`sub_6F13C1B0`存运行时层+0x20；`sub_6F13A180`逐层选参数槽：受光层Diffuse=层ARGB、Emissive=0，Unshaded层Diffuse=`alpha<<24`、Emissive=层ARGB。
- [原始转储](../../../war3dll/work37_native_vs_kaiju_render/evidence/r80/unshaded-chain.txt)§5b：`GxAppRenderState_Dispatch_s1`在SetMaterial前执行`6F0EF209 movdqu xmm0,[ebp+var_48]`→`6F0EF210 movdqu [ebp+var_38],xmm0`，把Diffuse复制进Ambient；Specular保持memset的0。

由此，固定管线顶点色＝Emissive＋Ambient·ΣLa＋Diffuse·ΣLd·N·L。受光层＝层色×(ΣLa＋ΣLd·N·L)。Unshaded层Ambient与Diffuse的RGB都是0，DNC灯、R80局部灯和全局ambient项全部为0，输出RGB＝层色，alpha＝Diffuse alpha＝层alpha。

V3现状：
- `internal/render/model_pages.go:478`把`d.source.Shading & 1`逐层写进push word（`draw.source.x`）。
- `assets/model_native.glsl:9`的`modelLighting`和`assets/model.vert:30`的`modelLightingLocal`（R80局部灯）在`draw.source.x!=0`时直接返回材质色；受光层为材质×(unitAmbient＋Σdiffuse·N·L＋local)，与Ambient＝Diffuse一致。alpha两路都保材质alpha。
- RIBB：`ribbon_material.go:183`同样逐层写Shading&1，`assets/ribbon.vert:16`同门。原生ribbon绘制链未在384单独追，V3按同一层位语义处理。
- 环境灯位只来自`LightingEnabled`（`model_pages.go`、`ribbon_material.go`的flags bit0），Unshaded不改pipeline灯位，不影响同批其它层。

结论：V3已按逐层换位语义实现，DNC灯与局部灯下结果与原生相同，不改代码、不加测试。整场关灯（LightingEnabled=false）时原生固定管线不读材质，与Unshaded无关，不在本项范围。

## 2. 天气粒子速度方向：已一致，不改产品代码

指令依据[387](../../../war3dll/work37_native_vs_kaiju_render/docs/387-R83-lati-long原值直入与天气每帧tick链.md)（lati/long原值直入sin/cos，天气不置bit9所以不走lati/long）与[388](../../../war3dll/work37_native_vs_kaiju_render/docs/388-R84-天气速度帧来源更正-姿态矩阵.md)（速度＝姿态矩阵×局部方向，不是lati/long扩散）。逐条对照已封原件，这两条结论不成立：

1. **lati/long在构造器里已乘π/180**。V2期构造器取证[native-weather-constructor.json](../../terrain-studio/tmp/environment-stage2/evidence/native-weather-constructor.json)（`sub_6F744680`）写`v22[0] = sub_6F746110(id) * flt_6FB6A70C; sub_6F19FA50(v22[0]); v22[0] = sub_6F7462C0(id) * flt_6FB6A70C; sub_6F19FA70(v22[0]);`。[385](../../../war3dll/work37_native_vs_kaiju_render/docs/385-R81-天气原生实现-CWeatherEmitter与44字段表.md)§2把746110／7462C0定为lati／long getter，§3把70C定为π/180。387只看了getter与20B setter，漏了两者之间构造器里的乘法。
2. **天气路径的局部方向就是lati/long散布向量**。387原转储§3b（`0x6F19F850..0x6F19F91D`）：`[ebp-0x20]`＝cos(lati·r)·speed，`[ebp-0x24]`＝sin(long·r)·sin(lati·r)·speed；同函数`0x6F19F8CA`置`[ebp-0x1C]=0`；388转储§3：`0x6F19F97B lea edx,[ebp+var_28]`把从-0x28起的这4个float作为局部向量送`sub_6F1AA660`×(+0x198)。Hex-Rays的`sub_6F1AA660(this+102)`隐藏了另两个参数，387§2骨架据此误写成"else直接取+0x198"。bit9（PRE2 ModelSpace）只决定乘不乘矩阵，不决定用不用lati/long；388§4自己也写了"var_28未逐条读完"。
3. **原生数值oracle直接给出天气走扩散**。R71已入库`internal/war3/weather/testdata/native_math_r71.json`（源[native-weather-math-oracle.json](../../terrain-studio/tmp/environment-stage2/evidence/native-weather-math-oracle.json)）births：flags=3（非bit9）、单位矩阵时速度=[-12.93,26.37,-89.39]，XY非零；带90°旋转矩阵时=[-26.37,-12.93,-89.39]，即M×同一向量；flags=515（bit9）时有无矩阵速度相同。
4. **真实数据核验**：客户端Weather.slk的RAhr行lati=4.5、long=180、angx=angy=15、veloc=-1200。按π/180换算，雨在4.5°窄锥内沿angx/angy斜落；若按387当弧度，lati·r分布在±258°，约1/3雨滴cos为负，会向上喷。

388的"+0x200姿态矩阵每帧复制到+0x198速度帧、w=0跳过平移"成立，V3已等价：`simulation.go:105`每次HostStep令`e.published = e.transform`（19F390的拷贝不受dt门限制）；`simulation.go:136–146`出生按19F640生成{D,C,B}，非0x200时经`mdx.PRE2TransformDirection`（`pre2_spawn.go:126`，1AA660 w0式，系数排布同[389](../../../war3dll/work37_native_vs_kaiju_render/docs/389-R85-48B矩阵行主序列主序裁决.md)§1.3），位置走带平移的1AA530式；`profile.go:25`的`radians(lati/long)`对应744680的乘法。

裁决：保持现实现。按指令"去lati/long扩散＋删radians"去改会让V3偏离原生。R71旧天气测试（TestR71WeatherProfile、TestR71WeatherSimulation的births oracle）预期不变，未改。

改动：仅新增守护测试`internal/war3/weather/velocity_r85_test.go`。

测试`TestR85WeatherVelocityDirection`（RAhr行数值，事前由原表定，不从got回填）：
- Compile后lati/long/angx/angy都等于`radians(原值)`。
- 姿态矩阵局部+Z的z分量＝cos15°·cos15°（与旋转正负约定无关）。
- 64次出生：速度模长＝1200；与-轴夹角≤4.5°且v_z<0；最大夹角>1°（散布不能退化成全平行）；平移改成极大值时速度逐位不变、位置改变（w0）。

缺证／复核请求（只针对work37 387／388两页）：
- 复核`0x6F744680`内`sub_6F19FA50`／`sub_6F19FA70`两处调用前的`fmul/mulss flt_6FB6A70C`汇编，确认387§1与§5-1、§7"radians在任何路径上都不该存在"作废。
- 补`0x6F19F92C..0x6F19F974`汇编，确认`[ebp-0x28]`＝cos(long·r)·sin(lati·r)·speed（目前由Hex-Rays顺序与R71 oracle推定），确认388§0-2与§3表"lati/long"行作废。

## 3. R75预置HP0单位停在死亡末帧：实际修改

原生依据：无新增，复用[R82计划](R82-PREPLACED-DEATH-PLAN.md)§2的同一缺证状态。单位侧缺证并入R82§5第1条：原生CUnit对预置生命0单位冷创建时选哪个序列、停哪一帧、animProps为alternate时是否选"Death Alternate"。

旧行为：`internal/app/unit_item_preview.go`的`seedUnitItemPlayback`对HP==0单位按"death"＋animProps选序并从Start播放。NonLooping会夹在End；Death带循环标志时会回绕。

改动：
- `internal/sceneimport/unit_item_resources.go`：`UnitItemEntry.HasDeath`在条目Ready时由`modelHasDeath`（R82同一序列来源优先级）计算；`UnitItemObjectFor`令`render.Object.DeathAppearance = HitPoints==0 && HasDeath`。冷建、地高局部更新、暖恢复与冷开都经这一函数，标记由同一目录确定。
- `internal/app/unit_item_preview.go`：`seedUnitItemPlayback`跳过`DeathAppearance`对象。时钟`add`已由`initialAnchor`锁在`sceneimport.DeathSequence`所选序列的End并`hold`，不再改选或回到起点。
- 其余全部复用R82机制：锁定不随时间、倍率、循环标志推进，GLBS照常；逐对象动作／seek拒绝；暖克隆、plan Update（同资产同标记不重锚）、`prepareModelRecovery`目录门都按同一标记。地高变化只改World、不改标记，plan不重锚。
- 影子／ubersplat：`ground_image_resources.go`对HP0单位不建（R78政策）保持不变，本轮未改该文件。Save不写任何新内容，war3mapUnits.doo仍只读。

V3政策，待原生证：
- 选序与停帧同R82：先整名"death"，再取首词为death的首个已编译序列，停End帧；HP0单位不再按animProps选"Death Alternate"（旧R75会选）。
- HP0但模型没有Death类序列：沿R75保可见默认动作并记"单位动作兼容政策"限制，不跟R82 doodad的"保持不绘制"，避免改变单位显示目录的可见集。

测试`internal/app/unit_dead_appearance_r85_test.go`：
- `TestR85PreplacedDeadUnitLockedAtDeathEnd`（R75真实Prepare夹具，ordinal1为hfoo HP0，Death{5000,6000}）：HasDeath与DeathAppearance只在HP0单位上为真；冷时钟锁在Death End 6000且hold；时间／倍率推进帧不动、global前进；该单位无GroundImages；逐对象seek锁定单位拒绝、活单位接纳；抬高该单位所在角点(12,12)后World[13]改变、标记保持、锚点不变。
- `TestR85DeadUnitWithoutDeathKeepsDefault`：手建最小目录经公开`UnitItemObjectFor`生成对象。无Death模型的HP0单位DeathAppearance=false、不hold、保Stand起点，并有一条"单位动作兼容政策"限制。
- 变异检查：去掉`&& e.HasDeath`时第二个测试失败；去掉seed里的`continue`时第一个测试失败（锚点落回5000）。两处都已恢复。

## 4. 改动文件

| 项 | 文件 |
|---|---|
| 3 | `internal/sceneimport/unit_item_resources.go`（HasDeath字段与赋值、DeathAppearance） |
| 3 | `internal/app/unit_item_preview.go`（seed跳过锁定对象） |
| 2 测试 | `internal/war3/weather/velocity_r85_test.go`（新） |
| 3 测试 | `internal/app/unit_dead_appearance_r85_test.go`（新） |
| 文档 | `docs/R85-RENDER-POLISH-PLAN.md`（新） |

## 5. 运行过的测试

环境：`tmp/r77-resume/env.sh`，TMP／TEMP＝`tmp/wt/r85-polish-temp`，GOTMPDIR＝`bin/0.17.52/verification/r85-polish/go-work`。`go build ./internal/... ./cmd/...`通过；weather、app、sceneimport各编译一次test.exe到`bin/0.17.52/verification/r85-polish/`，按名运行：

- weather：TestR85WeatherVelocityDirection、TestR71WeatherProfile、TestR71WeatherSimulation、TestR71WeatherTerrain，全部通过。
- app：TestR85PreplacedDeadUnitLockedAtDeathEnd、TestR85DeadUnitWithoutDeathKeepsDefault、TestR75UnitItemGroundedLifecycle、TestR75UnitItemWarmRecoveryAndSave、TestR82DeadAppearanceLockedAcrossConsumersAndLifecycle，全部通过。
- sceneimport：TestR75SceneImportUnitItemPreview（三子）、TestR78SceneImportObjectShadowsAndUberSplat（含HP0的hdea）、TestR82DeathSequenceSelection、TestR82SceneImportPreplacedDeadAppearance，全部通过。

未运行：整包、race、GPU、产品构建、HTTP。环境门控的R77／R76真实图测试也未运行：R77冻结图156条中HP0的12条全是sloc标记，不是Ready显示条目；单位父155为HP −1，逐对象seek不受锁定影响。

## 6. 已知缺口

- `docs/RENDER-BEHAVIOR.md`第26行"HP0优先Death"、`docs/INTERFACES.md`第101行"HP0 Death预览政策"现由本计划细化为"锁在Death末帧"；共享入口文档留给根合并时统一更新，本轮未改。
- HP0单位无Death时仍可见，R82 doodad无Death时不绘制，两者政策不同，均待原生证。
- R82已知缺口同样适用于HP0单位：带RIBB且Death为循环标志的模型由RIBB控制器回绕，未锁定。
- 第2项依赖的两处汇编复核见§2缺证条目；复核结果若与本页相反，再按原生改。
