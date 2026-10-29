# R61：PRE2 Tail完整调用算序计划

目标0.17.35，基线`986b7cdb3aec12114f4c39cff0253f808707bf10`、clean。范围为完整19E1D0 Tail caller的逐f32落点及19F4E0 raw DWORD选择；授权／阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。[0.17.34报告](ACCEPTANCE-0.17.34.md)、旧gold／reference／报告保持，完整War3视觉目标继续，KKWE真实编辑后置。

## 1. 完整调用合同与数学原语边界

[根范围裁定](../tmp/r61-native-pre2-tail-20261030/root/scope-decision-r0.json)统合[A最终设计及独立字面](../tmp/r61-native-pre2-tail-20261030/a/plan-r0.md)、[原体及出生候选](../tmp/r61-native-pre2-tail-20261030/a/candidate-r0.md)、[sqrt精确导入边核查](../tmp/r61-native-pre2-tail-20261030/sqrt/candidate-r0.md)及[B实施设计](../tmp/r61-native-pre2-tail-20261030/b/plan-r0.md)／[GPU候选](../tmp/r61-native-pre2-tail-20261030/b/gpu-candidate-r0.md)。本轮范围以根裁定为准，不沿用早期候选把最终sqrt body作为完整caller修复前置的措辞。实施只在现`pre2TailCorners`内统一所有输入的原caller算序，不保finite旁路、不增fallback或NaN规范化；不是有限子集授权。

令F为该步显式float32落点，C为现VIEW中心、d为现负速度经R58方向叶及TailLength后的delta、s为现stage scale。先各轴存`E=F(C+d)`；再`xx=F(dx*dx)`、`yy=F(dy*dy)`、`S=F(F(xx+yy)+(+0))`，只用XY平方。19F4E0按raw DWORD无符号比较：S的word小于3f800000则H取1，否则H保S，不以普通浮点max代替。沿既有`math.Sqrt(float64(H))`，返回先落f32为L，再`r=F(s/L)`、`wx=F(r*dy)`、`wy=F(r*dx)`。四角依次为`(F(Cx-wx),F(Cy+wy),Cz)`、`(F(Cx+wx),F(Cy-wy),Cz)`、`(F(Ex-wx),F(Ey+wy),Ez)`、`(F(Ex+wx),F(Ey-wy),Ez)`；不能把宽积与末加合并或变成3D归一。

原6F771F7A是通向MSVCR120的完整6B IAT thunk，不能称FSQRT正文或原callee特殊返回已证。本批沿现非有限分支已经采用的math.Sqrt原语，caller的返回store、后续除乘加统一修正；不复制CRT、不把最终body未定位设所有caller修复的共同前置。原CRT特殊返回、FP／FTZ／DAZ／NaN payload及异常处理仍未实测，不外推为原机完全复刻。

无新API／字段／domain／clock／ABI／SourceKey／digest版本／缓存／预算。XYQuad、Head、其它数学helper、出生／节点发布、stage、材质／UV／normal／WORD及shader保持；真实新角点自然进入现几何摘要。外部WORLD／相机等原门保持，内部IEEE沿原调用次序，不加整quad替身或额外拒绝。

## 2. 真实出生与独立见证

沿正常MDL、真实原型／Clone、Game Node／PV及`R59TestWarmZero`，Tail-only／Speed1／Life1／TailLength1／白alpha255／1×1 atlas，Width／Length／Variation／Latitude／Gravity0、Squirt rate0→1。Frame0／1、global Step(.001)清冷门，再Frame501按现受控负发布差夹dt0真实出生；不是宿主播放自然倒退。实际Age0／Stage0／pool1／cap1／slot0／StepSerial1、flags0xa4a，由snapshot验证，不手填粒子／NodeWorld。

合法War3 WORLD列`X=(0,1,0),Y=(B,0,-A),Z=(-A,0,-B)`，A=3f800002、B=39800001；必须经现quarterturn的3f7fffff到实际delta `(3f800001,39800000,0)`，不能把目标列反填。纯算术子取center(0,0,-64)／scale1，独立字面核原square3f800002、旧3f800003及原length3f800001，不另造一份真实CPU资源。

真实出生／旧flight子及GPU共用放大源：scale恒2^24、World平移(4096,0,-16777215)，实际Camera Eye(0,-64,0)→Target0、中心(4096,-16777215,-64)。原近边Y=1，旧为34f00000；真实完整四角、UV／颜色／normal／WORD／q24／push／绑定按A／B事前字面核对。冻结旧包后按B设计真实平移相机并重发布，Age／StepSerial不推进，旧正文不可覆盖；轴向Camera的normalWorld X／Y零符号沿既有ZeroSigns数值等价，不改产品或从got回填。CPU完成票据为模拟，实际GPU完成另列。不能把纯算术scale1的ULP差冒GPU可见结果。

## 3. 精确写集与固定CPU／race

根负责裁定、源审、集中验收与串行Git；A／C sol max，B terra max，不派生。整批11路径，当前授权只见施工表。

| owner | 路径 | 限定内容 |
|---|---|---|
| A／0 | 无产品／测试路径 | 审完整原体、真实出生闭包及B唯一独立GPU表，不另建产品模块。 |
| B／5 | `internal/render/pre2_math.go`；新`pre2_tail_r61_test.go`、`pre2_tail_r61_gpu_test.go`；`scripts/build.ps1`、`build/windows/version.rc` | 仅Tail完整调用算序、直接测试及.35版本资源；不改XY或其它helper。 |
| C／6 | `internal/app/types.go`；本计划、`CONSTRUCTION-PLAN.md`顶部、`INTERFACES.md`、`RENDER-BEHAVIOR.md`、`README.md` | 产品仅Version .35，另五合同文档，无宿主／clock／cache变化。 |

CPU／fresh race固定**1包1组3主3直接子／6终态**：新`TestR61PRE2TailNativeAndConsumers/{finite_rounding_and_clamp,internal_ieee,birth_to_packet_and_old_flight}`；旧整主`TestR13PRE2QuadNativeReference`及`TestR13PRE2XYQuadAndZeroStageReference`。finite子核独立落点和raw DWORD选择，IEEE子只按当前数学原语的类别合同，出生子核真实snapshot至packet及旧flight。B静态已核旧R13四角与新次序逐项相同，故不改旧reference或gold；不加mdx包矩阵、额外主或外部CPU expected容器。

## 4. 唯一GPU及公开闭环

另唯一`TestR61PRE2TailGPU`，512²、1scene／1copy／11点。[根独立几何复核](../tmp/r61-native-pre2-tail-20261030/root/tail-geometry-review-r0.json)只承原caller算术，不是实际GPU结果。实际Camera Eye(0,-64,0)→0、FOV `float64(math.Pi)/6`、Near4／Far1024，黑clear及现1×1红纹理(220,20,30,255)。x260..262／y246..248九点原红旧黑；(261,263)为共同红、(240,247)为共同黑，RGB容差1／A0。不能称11点全为差异。远角需正常裁剪，设备对高量级坐标的实际裁剪／像素由唯一GPU验证，手算不冒通过或原机配对图；实际结果见第6节。

唯一表路径`a/gpu-expected-r0.json`，B写、A审、根首执行前冻结并绑定bytes／ticks；Policy=`r61-native-pre2-tail-gpu-independent-r0`。环境`TERRAIN_V3_R61_GPU_OUTPUT_DIRECTORY`／`TERRAIN_V3_R61_GPU_ORACLE_PATH`，产物`pre2-tail.png`／`pre2-tail-receipt.json`进入bin/.35新槽。表冻结源／前态／World／Camera／四角／q24／UV／WORD／push／控点，不从got回填；输入原始粒子位型只核同token packet正文，不暗示receipt有额外字段或全量GPU顶点读回。

公开闭环沿R60复用runner／十二HTTP与审计临时源及原R45冻结地图／expected，只适配版本／轮次和固定selection；实际入口与结果见第6节。数值、设备图像与公开作者新帧／暖恢复／保存冷开分层，不新增MPQ。

## 5. 实施环境与未验边界

实施静态按根裁定：B仅三个受改Go文件必要gofmt、两新test同次gopls一次及版本PS解析一次，先保存exit／日志，不另render生产包build；最终源码由集中CPU／实际产品编译覆盖。A只审源／表、无Go，C仅版本字面量及文档源审、无Go；授权／阶段只见施工表。

本轮tmp上限128MiB、共享cache除外；冻结二进制资源／PNG／Save放bin/.35，test.exe／buildwork用verification全新槽。[根环境](../tmp/r61-native-pre2-tail-20261030/root/environment-r0/result.json)记录新.35 telemetry／off、TMP先备及单次实际go env，工具复用原安装；工具显式继承该环境，实际范围按回执，不冒gopls filecache全观测。R51旧拒清不重试／绕过；不文件hash、读写／stat配置、新取原PE／IDA／原软件或改第三方。RGB、R52／R54及环境灯桥原边界保持，不新增R17取证请求；未证明完整War3视觉，KKWE未启动。

## 6. 实际入口与验收引用

- [0.17.35限定验收报告](ACCEPTANCE-0.17.35.md)及[根收口原件](../tmp/r61-native-pre2-tail-20261030/root/closure-r0.json)记录实际来源、分层结果、清理及未验边界；阶段只见施工表。
- [集中入口](../tmp/r61-native-pre2-tail-20261030/root/run-related-r0.ps1)与[固定selection](../tmp/r61-native-pre2-tail-20261030/root/selection-r0.json)对应本计划六终态CPU／fresh race及另列唯一GPU；[独立表](../tmp/r61-native-pre2-tail-20261030/a/gpu-expected-r0.json)保事前输入与预期。
- [实际产品构建](../tmp/r61-native-pre2-tail-20261030/root/product-build-r0/build-result.json)及[HTTP manifest](../tmp/r61-native-pre2-tail-20261030/root/http-frozen-manifest-r0.json)区分产品与tmp工具来源；HTTP／Save审计／冷开／严格停止原件由验收报告直达。
