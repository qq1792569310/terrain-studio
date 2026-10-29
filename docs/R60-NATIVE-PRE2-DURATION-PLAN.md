# R60：PRE2阶段时长倒数构造计划

目标0.17.34，基线`76011d491872a05c4d2a2f40521ce2df55f5027d`、clean。只闭合完整1A1340的duration／inverse落点与直接消费者；授权／阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。[0.17.33报告](ACCEPTANCE-0.17.33.md)、旧gold／expected保持，完整War3视觉目标继续，KKWE真实编辑后置。

## 1. 唯一构造合同与边界

[A候选](../tmp/r60-native-pre2-stage-compile-20261030/a/candidate-r0.md)及[A实施设计](../tmp/r60-native-pre2-stage-compile-20261030/a/plan-r0.md)、[B消费设计](../tmp/r60-native-pre2-stage-compile-20261030/b/plan-r0.md)依据已交`pre2-age-interval-setup.json`完整1A1340。原1A1371先将end−start落f32，再做倒数；不是当前扩展差直接求倒数后才store。

仅在两段各自word9落实`duration=F(end-start)`、`inverse=F(1/duration)`，F为该步f32；移除`Sign()==0`强制+Inf分支，保合法−0／零段／极小段的内部IEEE。cut、start、end、repeat和其余构造word不变，R59完整采样、R56步次、R58绘制叶及renderer／shader保持，不加拒绝门或规范化NaN。

无新ABI／domain／API／字段／clock／SourceKey／缓存／预算；本进程只用同一确定构造，现cache保存raw或本次typed资源，不恢复跨进程旧84B。原型／Clone／旧flight继续现不可变正文，不为刷新定义额外消耗RNG。

RGB另留：最终仅消费低8位，整数宽度本身不是阻塞；尚缺本组异常转换的低byte类别，不能假定饱和或masked-indefinite写产品。按候选末§8更正收窄边界，不改RGB、不新追加R17请求，不冒完整84B构造已闭。

## 2. 独立数值与真实入口

[根独立数学](../tmp/r60-native-pre2-stage-compile-20261030/root/duration-math-review-r0.json)固定life1／middle=3×2^-26（33400000），Stage1 start33400000／end3f800000。仅倒数变化经已验R59采样传至Decay repeat200：

| 值 | 原逐f32 | 旧延迟duration |
|---|---|---|
| Stage1 inverse | 3f800001 | 3f800000 |
| Age.5减start | 3efffffe | 相同 |
| ratio | 3f000000 | 3efffffe |
| repeat乘积／phase | 42c80000／00000000 | 42c7fffe／3f7fff00 |
| 加512量化／cell | 512／0 | 514／2 |

middle为−0时cut／duration为80000000、inverse为ff800000；零段／subnormal由同一除法自然处理，不用Sign门抹掉符号。

真实源沿R59公开Head／ModelSpace白色资源，只改LifeSpan1、Time为上述tiny值及DecayUVAnim `{0,1,200}`；两源均pool1／cap1／slot0，不手填粒子或Stage。CPU另用scale `{4,8,8}`：R59TestWarmZero先真实Age0／Stage0／StepSerial1，冻结旧packet，scale4080a3d7；再global(.5)清40、Frame1001／+.5发布至Age.5／Stage1／StepSerial2，scale41000000。单位World／testView下新Head四点为`(−8,8,−1000),(−8,−8,−1000),(8,8,−1000),(8,−8,−1000)`，核cell0 UV、白色、6WORD、绑定／push／run与旧flight；不用硬编码Both／slot4的r59Packet。CPU完成为模拟票据。

GPU另用恒scale4，R55TestWarmMotion(...,false)真实Frame0／1／501、delta0／.001／.5正差出生Age.5／Stage1／StepSerial1，不能套CPU负差暖起或StepSerial2。沿真实Step／pose重封，不造时钟／节点token；新几何自然入现摘要。

## 3. 精确白名单与固定短集

根裁整批、源审、集中验收和串行Git；A／C为gpt-6.1-sol／max，B为gpt-6.1-terra／max，不派生。完整批次12路径，当前权限见施工表。

| owner | 路径 | 限定内容 |
|---|---|---|
| A／2 | `internal/war3/mdx/pre2_stage.go`；新`pre2_duration_r60_test.go` | 两段word9完整duration／inverse，1新主3子；其余构造与采样保持。 |
| B／4 | 新`internal/render/pre2_duration_r60_test.go`、`pre2_duration_r60_gpu_test.go`；`scripts/build.ps1`、`build/windows/version.rc` | 真实Head新旧packet／唯一GPU及.34版本资源，无renderer／shader产品变化。 |
| C／6 | `internal/app/types.go`；本计划、`CONSTRUCTION-PLAN.md`顶部、`INTERFACES.md`、`RENDER-BEHAVIOR.md`、`README.md` | 产品仅Version .34，另五文档，无host／clock／cache变化。 |

CPU／fresh race固定**2包2组6主5直接子／11终态**：A新`TestR60PRE2StageDuration/{finite_duration_rounding,signed_zero_duration,subnormal_duration_ieee}`，旧整主`TestR13PRE2DefinitionPureFXAndNativeStageWords`、`TestR13PRE2StageIndependentReferenceAndZeroSegments`，共3主3子／6终态；B新`TestR60PRE2DurationConsumersAndOldFlight`无子，旧整主`TestR59PRE2StageConsumersAndOldFlight`含原两子及`TestR13PRE2QuadNativeReference`，共3主2子／5终态。A新测试以四份正常MDL源核两段完整21word字面，两R13旧主不动，不用R59参考或产品helper生成want；不另加系统主。不跑其它全套，不改旧gold／报告，CPU无外部oracle。

## 4. 唯一GPU与公开闭环

另唯一`TestR60PRE2DurationGPU`，512²、1scene／1copy／18点。继承R59实际World／Camera、白色scale4及2×4红绿纹理／逻辑2×2 atlas，几何相同；本轮真实输入必须为Age.5／Stage1／slot0／StepSerial1。x255..257／y276..278九红点区别旧cell2绿行，x199..201／y276..278九黑点仅背景，RGB容差1、A0；不冒18点都是差异或原机配对像素。

唯一`a/gpu-expected-r0.json`由B写、A审、根首执行前绑定bytes／ticks，Policy=`r60-native-pre2-duration-gpu-independent-r0`；环境`TERRAIN_V3_R60_GPU_OUTPUT_DIRECTORY`／`TERRAIN_V3_R60_GPU_ORACLE_PATH`，产物`pre2-duration.png`／`pre2-duration-receipt.json`放bin/.34新槽。独立冻结源／前态／矩阵／纹理／quad／UV／WORD／push／点，不从got回填；输入原始粒子位型只核同token packet正文，不暗示receipt有新字段或全量GPU顶点读回。

公开闭环沿R59复用runner／十二HTTP与审计临时源／原R45冻结输入，只适配版本／轮次；实际入口与结果见第5节。数值、小场GPU与公开作者新帧／暖恢复／保存冷开分层，不新增MPQ或预期容器。

本轮tmp上限128MiB、共享cache除外；二进制／持久raw／PNG／Save在bin/.34，test.exe／buildwork用verification新槽。[根环境回执](../tmp/r60-native-pre2-stage-compile-20261030/root/environment-r0/result.json)记录off模式及TMP／TEMP共同目录先于Go准备，新.34实际telemetry／off；工具沿原安装、不重复探测，cache仅按所录范围。实施静态按根整批批复，C仅字面量／文档源审、不Go。D02／AGENTS／R17、RGB及其余原账保持，R51旧拒清不试／不绕过，不文件hash、读写／stat配置或取原PE／IDA／原软件新证。

## 5. 实际入口与验收引用

- [0.17.34限定验收报告](ACCEPTANCE-0.17.34.md)及[根收口原件](../tmp/r60-native-pre2-stage-compile-20261030/root/closure-r0.json)记录实际来源、分层结果、工具说明、清理及未验边界；当前阶段只见施工表。
- [集中入口](../tmp/r60-native-pre2-stage-compile-20261030/root/run-related-r0.ps1)与[固定selection](../tmp/r60-native-pre2-stage-compile-20261030/root/selection-r0.json)对应本计划11终态CPU／fresh race及另列唯一GPU；[独立GPU表](../tmp/r60-native-pre2-stage-compile-20261030/a/gpu-expected-r0.json)保事前冻结输入与预期。
- [实际产品构建](../tmp/r60-native-pre2-stage-compile-20261030/root/product-build-r0/build-result.json)和[HTTP来源manifest](../tmp/r60-native-pre2-stage-compile-20261030/root/http-frozen-manifest-r0.json)区分Git产品来源与tmp工具；主／冷HTTP、Save审计及严格停止原件由验收报告直达。
