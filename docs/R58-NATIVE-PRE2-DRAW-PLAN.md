# R58：PRE2绘制48B变换计划

目标0.17.32，基线`b7056e2b7d3bc9f2fd170ac171c60e21359c7665`、clean。本计划限定三个现有绘制export及直接消费者；授权／阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。[0.17.31报告](ACCEPTANCE-0.17.31.md)与旧gold保持，完整War3视觉目标继续，KKWE真实编辑后置。

## 1. 已交原叶与计算边界

[A最终候选](../tmp/r58-native-pre2-draw-20261030/a/candidate-r0.md)及[测试设计](../tmp/r58-native-pre2-draw-20261030/a/test-design-r0.md)、[B消费者](../tmp/r58-native-pre2-draw-20261030/b/candidate-r0.md)对应三个完整原体：`particle_evidence/round11-affine-compose.json`的1AA2B0、`render-order_evidence/sort-position-accessor.json`的1AA530、`particle_evidence/homogeneous-vector-transform.json`的1AA660。1AA530已由R17:89／intake:115→R39 owning索引入账；此前局部未定位造成的缺证／新请求判断撤回，不改原R17或另索全文。

draw19DFF0在19E0EB把NodeWorld作为a2／right、View作为a3／left传1AA2B0；无ModelSpace则直接用View。19E27D以1AA530求粒子中心；19E2C6／19E32E的XYQuad两基及19E8C8的Tail负速度调用1AA660。LineEmitter属于出生参数，不是方向绘制叶的选择条件。

令f为每步落f32，48B数组为列距3，W=NodeWorld、V=View。现有签名不变，逐乘逐加，不延迟store或重排：

| 现有绘制export | 完整算式／约束 |
|---|---|
| `PRE2MultiplyMatrices` | C=V∘W。basis为`C[3c+r]=f(f(f(W[3c]*V[r])+f(W[3c+1]*V[3+r]))+f(W[3c+2]*V[6+r]))`，c/r=0..2；translation同序算W.t三项，再`f(sum+V[9+r])`。 |
| `PRE2TransformDrawPoint` | X先`f(m[3]*y)+f(m[0]*x)`，Y／Z先X积+Y积；每次加均f32，再加各自Z积，最后加translation。 |
| `PRE2TransformDirection` | 同point的各轴次序，末项为`f(0*translation)`并实际相加；w0仍保0×Inf等IEEE传播，不删平移乘积，不增w返回字段。 |

私有`p2multiply48`／`p2transform`／`p2sortCenter`、出生、节点发布、ShoreWorld及现GEOS `gameGEOSSortKey`保持。GEOS列距4、PRE2列距3，仅就近复用已验算式，不反向import render或拆通用服务。普通非XY Head的±1有限角点已等价，不重写；其余XY／Tail数学及完整出生上游不借本轮宣称已修。无新API、字段、domain、clock、ABI、SourceKey／hash版本、策略或预算。

## 2. 真实见证与直接闭包

P0 ModelSpace普通Head源令Width／Length／Speed／Variation／Latitude／Gravity0、Life4／middle.5、白alpha255、三段scale.5、Squirt正常rate0→1；真实0→1→501ms发布后局部P0，沿现原型／Clone／快照进入完整quad，不手填粒子。WORLD为单位basis与War3 T(0,33554436,0)，真实app.Camera Eye(0,33554372,64)、Target(0,33554436,0)。原compose中心为(0,−2,−90)，旧延迟store为(0,−1.17157292366,−90.82843018)；原四角为`(−.5,−1.5,−90),(−.5,−2.5,−90),(.5,−1.5,−90),(.5,−2.5,−90)`。有限P0使point只取translation，独立隔离compose差异。

非零point另用CPU真实源：Eye(0,−64,0)／Target0，ModelSpace普通Head、Width／Length／Speed等0，gravity=c1000001，目标burst .5经R55运动得局部Pz=3f800001、Vz=40800001。输入World Zscale必须3f800002、Tz=bf800002，经现quarterturn zz3f7fffff，实际节点scale才为3f800001；不能从目标矩阵反填World。该View的compose原／旧相同；原point Y=0，旧为28800000（2^-46）。三段scale=27800000（2^-48）使quad Y依序原`27800000/a7800000/27800000/a7800000`，旧`28a00000/28400000/28a00000/28400000`，Z均−64、X为±2^-48。极小quad只承CPU位型，不冒GPU可见像素。

完整UV为`[(0,0),(0,1),(1,0),(1,1)]`、WORD为`[0,1,2,3,2,1]`，绑定／q24／run／push及实际geometry沿现链核验；位置自然进原摘要，不另建缓存版本。P0旧flight冻结后，同向把Eye／Target的X均改1，新中心X=−1，旧顶点／push不得被覆盖或提前归还；CPU完成是模拟票据，真实GPU完成另层承证。现峰值预算保持，不因坐标消去而降报价。

## 3. 精确白名单与固定短集

根裁范围、源审、集中验收及串行Git；A／C为gpt-6.1-sol／max，B为gpt-6.1-terra／max，不派生。完整批次13路径，当前授权只见施工表。

| owner | 路径 | 限定改动 |
|---|---|---|
| A／3 | `internal/war3/mdx/pre2_spawn.go`、`pre2_sample_test.go`；新`pre2_draw_r58_test.go` | 三绘制export逐f32，旧测试分清原私有4BA与draw1AA，1新主3子。 |
| B／4 | 新`internal/render/pre2_draw_r58_test.go`、`pre2_draw_r58_gpu_test.go`；`scripts/build.ps1`、`build/windows/version.rc` | 真实quad／旧flight，唯一GPU与.32版本资源；无renderer／shader产品改动。 |
| C／6 | `internal/app/types.go`；本计划、`CONSTRUCTION-PLAN.md`顶部、`INTERFACES.md`、`RENDER-BEHAVIOR.md`、`README.md` | 产品仅Version .32，另五维护文档，无host／cache变化。 |

旧`TestR13PRE2SharedTransformAndShoreWorldNativeLeaf`中point(1,1,1)、direction(1,0,0)保原值，分别改核private p2sortCenter／p2transform；同输入的两个draw export按1AA核(0,0,0)。identity中文叶标签改正确，ShoreWorld原断言不动，旧gold／报告不改，不从got修期望。D02／AGENTS／R17／R57及其它旧原件冻结。

CPU／fresh race固定**2包2组6主5直接子／11终态**，沿[root集中入口](../tmp/r58-native-pre2-draw-20261030/root/run-related-r0.ps1)和[selection](../tmp/r58-native-pre2-draw-20261030/root/selection-r0.json)，不跑无关全套：

| owner | 冻结主／子 |
|---|---|
| A | 新`TestR58PRE2DrawNativeTransforms/{compose_f32_and_ieee,point_f32_and_ieee,direction_f32_and_ieee}`；旧整主`TestR13PRE2SharedTransformAndShoreWorldNativeLeaf`、`TestR13PRE2ModelSpaceAndSquirtZeroStageThroughPublicSystem`。合3主3子／6终态。 |
| B | 新`TestR58PRE2DrawConsumersAndOldFlight/{model_space_head_and_camera_old_flight,nonzero_point_birth_to_quad}`；旧整主`TestR13PRE2QuadNativeReference`、`TestR13PRE2XYQuadAndZeroStageReference`。合3主2子／5终态。 |

CPU用事前字面值及NaN／Inf类别，不冻结原机payload，无外部CPU oracle／旧R55变量绑定；方向叶有限消去、0×Inf及XY两基／Tail实际调用范围由新纯核与直接旧消费者承证，不外推P0 GPU覆盖方向叶。

## 4. 唯一GPU与公开流程

`TestR58PRE2DrawGPU`一主无子，512²、1scene／1copy／18点；沿上述P0真实源及WORLD。actual app.Camera取同Eye／Target，FOV固定`float64(math.Pi)/6=0.5235987755982988`，Near4／Far1024。黑clear，gpuScene地表在眼后／超过Far；1×1红纹理RGBA(220,20,30,255)、白alpha255、Head／ModelSpace／Unshaded／Unfogged／Blend，实际四角／UV／WORD／投影push与同token packet／fence／present／receipt一起核。

[根独立几何复算](../tmp/r58-native-pre2-draw-20261030/root/gpu-geometry-review-r0.json)给两组固定3×3点：x255..257／y278..280目标红、旧黑；x255..257／y265..267目标黑、旧红，共18点，RGB容差1、A容差0。目标矩形屏幕X250.692..261.308、Y271.923..282.539，旧Y263.064..273.583；两组最小内部边距2.039／2.436px、分离4.917／4.423px。保持事前点，不从got挪点；该回执按P0几何范围使用，旧未知point注释不再作为已收1AA530的缺证判断。

唯一GPU外部表为`tmp/r58-native-pre2-draw-20261030/a/gpu-expected-r0.json`，A／B及根在首执行前独立冻结source／矩阵／quad／push／控点，根绑定实际bytes／ticks。测试环境为`TERRAIN_V3_R58_GPU_OUTPUT_DIRECTORY`和`TERRAIN_V3_R58_GPU_ORACLE_PATH`，产物`pre2-draw.png`／`pre2-draw-receipt.json`沿R55回执字段；CPU不读取此表。这是新P0 compose控点，不是旧R55点、极小非零point像素或原机配对图。

完整实现统一保存后，根集中CPU／fresh race／唯一GPU及实际.32产品HTTP作者新帧／同Doc暖恢复／Save审计／同EXE新PID冷开。复用R56／R45六份HTTP与六份审计临时源及原冻结输入，仅适配版本／轮次，不新MPQ或框架。新确值／小场GPU与公开持久化分层，不冒完整War3视觉已完成。

根本轮显式telemetry／off环境及.32新verification槽用于获准静态：A必要格式、mdx生产build一次、两个受改test一次gopls；B两个新test一次gopls及格式／版本PS解析，不另build render；gopls返回前落exit与日志，避免遗失。C仅版本字面量／文档源审，不Go。工具cache实际观测按回执范围，不重复全量完整性核。tmp上限128MiB、共享cache除外，二进制／持久raw／PNG／Save仅bin/.32，test.exe／buildwork用verification新槽；R51旧拒清不重试／绕过，不文件hash、读写／stat配置或取原PE／IDA／原软件新证。原FP／FTZ／DAZ、NaN payload及R52／R54／环境灯桥原边界保持，不新增缺证请求。

## 5. 实际验收与原件入口

实际执行沿[root入口](../tmp/r58-native-pre2-draw-20261030/root/run-related-r0.ps1)及[固定selection](../tmp/r58-native-pre2-draw-20261030/root/selection-r0.json)，CPU使用测试内字面期望；GPU沿[唯一独立表](../tmp/r58-native-pre2-draw-20261030/a/gpu-expected-r0.json)和事前几何复算。公开流程使用[实际manifest](../tmp/r58-native-pre2-draw-20261030/root/http-frozen-manifest-r0.json)，原R45冻结输入未改。

各门真实来源、首次结果、GPU／CPU完成证据分层、公开保存冷开、静态检查时点与清理留存见[0.17.32限定验收报告](ACCEPTANCE-0.17.32.md)和[根收口原件](../tmp/r58-native-pre2-draw-20261030/root/closure-r0.json)；即时阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)，本计划不另复制进度。
