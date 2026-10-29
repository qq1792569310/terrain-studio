# R59：PRE2完整阶段采样计划

目标0.17.33，基线`3b96841a87198174c04917724243edf2d525b924`、clean。本计划限定完整1A1040运行采样及实际直接消费者；授权／阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。duration倒数与源RGB打包的两项构造差异另留，不称完整84B构造已闭；[0.17.32报告](ACCEPTANCE-0.17.32.md)、旧gold／expected保持，完整War3视觉目标继续，KKWE真实编辑后置。

## 1. 完整采样合同

[A候选](../tmp/r59-native-pre2-stage-20261030/a/candidate-r0.md)与[实施设计](../tmp/r59-native-pre2-stage-20261030/a/plan-r0.md)、[B消费者设计](../tmp/r59-native-pre2-stage-20261030/b/plan-r0.md)对应已交`pre2-age-color-scale-uv.json`完整1A1040。19E26F把真实Age与当前Stage送入该叶，ARGB四byte、scale、head／tail cell全部真实用于几何。既交17条repeat汇编1A1199–1A11CF明确乘积mulss、_CIfmod、返回fstp f32再movss；不因x87调用延迟其前后store。

令F为每条运算落f32，I为signed DWORD→f32，B为Float32bits；同一条算法处理有限及内部IEEE，不融合乘加、不延迟到末尾：

| 输出／分支 | 唯一运算 |
|---|---|
| ratio | `d=F(age-start)`，`r=F(d*reciprocal)`，`r=F(r*.99f)`，`t=F(r+.005f)`；两f32常量位型分别为3f7d70a4／3ba3d70a。 |
| 量化Q | `p=F(I(delta)*x)`、`v=F(p+I(base))`、`v=F(v+512)`，返回`(B(v)>>14)&255`。ARGB按原A／R／G／B byte取base及四delta，分别量化写回；不换clamp／整数cast。 |
| scale | `F(F(deltaScale*t)+baseScale)`，不分有限／非有限算法，不规范化NaN。 |
| repeat==1 | phase=t；head／tail各自的signed base／delta进入同一Q。 |
| repeat!=1 | `product=F(repeat*t)`，无损扩为f64交`math.Mod(product,1)`，返回先F得phase，再进入两次Q。内部Inf／NaN继续，不新增错误或clamp。 |

保唯一既有外部Age finite门及ErrPRE2Input，不加负Age／超段年龄拒绝；真实Age／Stage仍由R56选择。合法零段、极小段倒数Inf及有限scale端点生成Inf delta沿原算术输出，NaN只核约定类别，不锁原机payload。`compilePRE2Stages`全文、原21word／签名／ABI／SourceKey／原型／clock／缓存／预算不改；仅删除不再使用的旧采样私有helper及math/big引用，不全局替换p2或改构造。

## 2. 实际资源、时序与消费分层

源／原型／Clone／真实发布／snapshot至完整quad／UV／WORD／颜色／绑定／packet沿现入口，不手填粒子／Stage／Age或伪造事件。动画Frame与signed发布delta是既有分域输入；负delta经现公开入口绝对值门进入、step夹0可真实出生Age0，不冒宿主时钟自然倒退。

| 见证 | 独立输入、落点与实际前置 |
|---|---|
| Age0 atlas | Rows2／Columns2、interval `{0,1,200}`，t=.005f，F(200×t)=1，fmod后phase0，原cell0；旧扩展乘积近1使cell2。目标UV为`[(0,0),(0,.5),(.5,0),(.5,.5)]`，旧V整体多.5。 |
| CPU颜色／scale | Both、life4.6254／middle.5、scale4→36→36、RGB首通道255→128／其余白、alpha255。选定构造前置life40940347／cut40140347／inv3edd62e2，不外推构造全域。真实pool长5／cap8／LIFO slot4；从Age0先冻结旧packet，两次global清40后各+.5发布，Frame501→1001→1501、StepSerial1→2→3，Age0→.5→1、Stage0。 |
| CPU Age1目标 | [根独立算术](../tmp/r59-native-pre2-stage-20261030/root/scalar-geometry-review-r0.json)给t=3eddbb7e、scale418eddbf、ARGBffc8ffff／red200、顶点红归一3f48c8ca；旧分别高1ULP且red199。head／tail cell均1，完整UV为`[(.5,0),(.5,.5),(1,0),(1,.5)]`。 |
| GPU独立源／时钟 | Head、life4／middle.5、恒scale4／恒白alpha255，ModelSpace，Width／Length／Speed／Variation／Latitude／Gravity0、正常KP2E0→1。Frame0／1发布后唯一global Step(.001)清40／80，Frame501负delta发布真实Age0；pool4／slot3、StepSerial1。不得抄CPU Both的池／时钟，R41capture只用于此GPU。 |

CPU颜色源使用现testView／单位World，Age1 Head四角为`(−s,+s,−1000),(−s,−s,−1000),(+s,+s,−1000),(+s,−s,−1000)`，s=418eddbf。Both共8顶点／12WORD `[0,1,2,3,2,1,4,5,6,7,6,5]`；零速Tail退化中心，只核其UV／颜色／提交，不冒可见Tail宽度。旧Age0正文／push／绑定及flight不得被新样本覆盖或提前归还，CPU完成是模拟票据。

真实StepSerial／PosePublishSerial与现r56StepInput重封保持，不多推进。新几何bits自然进现摘要和packet PRE2SampleHash，不新采样缓存／域／字段／API／ABI／预算框架，renderer／shader、普通角点、R58绘制叶及私有出生数学保持。

## 3. 精确白名单与固定短集

根负责整批审定、源审、集中验收及串行Git；A／C为gpt-6.1-sol／max、B为gpt-6.1-terra／max，不派生。完整批次13路径，当前写入授权见施工表。

| owner | 路径 | 限定改动 |
|---|---|---|
| A／3 | `internal/war3/mdx/pre2_stage.go`、`pre2_reference_test.go`；新`pre2_stage_r59_test.go` | 完整采样叶；既有有限参考必要精度／中文说明适配；1新主3子。 |
| B／4 | 新`internal/render/pre2_stage_r59_test.go`、`pre2_stage_r59_gpu_test.go`；`scripts/build.ps1`、`build/windows/version.rc` | 真实颜色／scale／UV／旧flight及唯一GPU，.33资源；无renderer／shader产品改动。 |
| C／6 | `internal/app/types.go`；本计划、`CONSTRUCTION-PLAN.md`顶部、`INTERFACES.md`、`RENDER-BEHAVIOR.md`、`README.md` | 产品仅Version .33，其余五文档，无host／clock／cache改动。 |

R13阶段参考仅对原固定有限普通量级逐条舍入24位，signed DWORD输入先按f32落点；保原源、两段21word断言、年龄列表、容差及其它测试。它不充当通用IEEE模拟器，新R59预期是独立事前字面值，不能调用该参考／产品helper生成。duration／RGB构造、D02／AGENTS／R17／R57、旧报告／gold／expected不改。

CPU／fresh race固定**2包2组6主5直接子／11终态**，不加A额外publication主或全套矩阵：

| owner | 冻结选择 |
|---|---|
| A | 新`TestR59PRE2StageNativeSampling/{finite_ratio_color_scale,atlas_repeat_branches,internal_ieee_and_external_age}`；旧整主`TestR13PRE2StageIndependentReferenceAndZeroSegments`、`TestR13PRE2ModelSpaceAndSquirtZeroStageThroughPublicSystem`。合3主3子／6终态。 |
| B | 新`TestR59PRE2StageConsumersAndOldFlight/{age_zero_atlas,age_one_color_scale_and_old_flight}`；旧整主`TestR13PRE2QuadNativeReference`、`TestR13PRE2XYQuadAndZeroStageReference`。合3主2子／5终态。 |

集中入口沿R58既有runner适配版本／轮次／产物名／selection，实际新入口由根冻结，不把尚未生成的工具写成已解析或已执行。CPU无外部oracle／旧R55绑定；纯叶覆盖四byte、scale、两atlas分支及内部IEEE，不冒所有直接Stage值均能由同一真实源构造。

## 4. 唯一GPU、公开流程与实施边界

另唯一`TestR59PRE2StageGPU`，512²、1scene／1copy／18点，使用上表GPU Head源。沿R58合法War3 World T(0,33554436,0)与actual Camera Eye(0,33554372,64)／Target(0,33554436,0)，FOV=`float64(math.Pi)/6`、Near4／Far1024、黑clear。已验R58变换给P0中心(0,−2,−90)，scale4四点为`(−4,2,−90),(−4,−6,−90),(4,2,−90),(4,−6,−90)`，6WORD、q24／材质／绑定／投影push及同token fence／present／receipt一体核。

逻辑atlas2×2，实际纹理2×4 RGBA，上两行红(220,20,30,255)、下两行绿(20,180,30,255)，linear／clamp；cell0中央位于红平台V[.125,.375]，旧cell2位于绿平台。目标与旧quad同屏幕bounds：X213.537554..298.462446、Y234.768777..319.693669。根事前复算冻结x255..257／y276..278九红点（旧绿），x199..201／y276..278九黑点（旧也黑，仅背景）；RGB容差1、A0，不从got挪点或反填。黑点离左边至少12.037px；红点避开过滤平台边，非原机配对像素，不承全部颜色／scale／IEEE类别像素。

唯一GPU表`tmp/r59-native-pre2-stage-20261030/a/gpu-expected-r0.json`，Policy=`r59-native-pre2-stage-gpu-independent-r0`，B唯一写、A审、根首执行前核bytes／ticks；沿R58测试表扩纹理尺寸／原RGBA，独立冻结源／矩阵／quad／UV／WORD／push／控点，不新产品接口。环境变量`TERRAIN_V3_R59_GPU_OUTPUT_DIRECTORY`／`TERRAIN_V3_R59_GPU_ORACLE_PATH`，产物`pre2-stage.png`／`pre2-stage-receipt.json`放bin/.33新槽；真实输入位型只用于核对同token packet正文，不冒回执提供新字段或GPU全量顶点读回。CPU不读此GPU表。

完整实现统一保存后，根集中CPU／fresh race／唯一GPU及实际.33产品HTTP作者新帧／同Doc暖恢复／Save审计／同EXE新PID冷开。沿R58／R45十二临时源与原冻结输入只适配版本／轮次，不造MPQ或框架；新确值、小场GPU与公开持久化分层，完整War3视觉目标不由本轮局部验收替代。

本轮tmp上限128MiB、共享cache除外；二进制／持久raw／PNG／Save只放bin/.33，test.exe／buildwork用verification新槽。实施后静态仅按根整批批复，显式继承本轮telemetry／off、cache／TMP／TEMP及新槽；[根环境回执](../tmp/r59-native-pre2-stage-20261030/root/environment-r0/result.json)记录先写off模式再实际go env，实际观测只按各回执范围，configured cache不冒gopls filecache已观测，不重复探测工具。C仅版本／文档源审，不Go。R51旧拒清不重试／绕过；不文件hash、读写／stat配置、新取原PE／IDA／原软件证据。R52／R54／环境灯桥、构造两项与其余原账边界保持，无新缺证请求。

## 5. 实际验收与原件入口

实际执行沿[root入口](../tmp/r59-native-pre2-stage-20261030/root/run-related-r0.ps1)及[固定selection](../tmp/r59-native-pre2-stage-20261030/root/selection-r0.json)，CPU用测试内字面预期；GPU沿[唯一独立表](../tmp/r59-native-pre2-stage-20261030/a/gpu-expected-r0.json)和事前算术／几何。公开流程用[实际manifest](../tmp/r59-native-pre2-stage-20261030/root/http-frozen-manifest-r0.json)，原R45冻结输入保持。

真实来源、首轮结果、九个差异点／九个背景点、CPU与GPU完成分层、公开保存冷开、静态环境诊断及清理留存见[0.17.33限定验收报告](ACCEPTANCE-0.17.33.md)和[根收口原件](../tmp/r59-native-pre2-stage-20261030/root/closure-r0.json)；即时阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)，不在本计划另复制进度。
