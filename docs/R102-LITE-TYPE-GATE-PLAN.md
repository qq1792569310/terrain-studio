# R102 普通LITE源Type门控纠错计划

2026-11-04，基线`b3478d4e9db28646dfd84d46b5b273971a1fcf39`。根已审定10件／四CPU父／唯一GPU三图并授整批实施，尚待集中验收；计划与完整实现各自提交后由根合批，不单独把计划当实现通过。实际阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 事实与最窄行为

W37 `evidence/r100/gxulight-44b.txt:65–80`的13D9C0 writer及`docs/404`§7已闭`rec+4=(LITE.type==0)`；W45已交mode1清平移闭合方向支。原R89c“全点光”的待证前提现撤回，不重做研究，不追其他CLight／八槽／未知writer；[原入账](R101A-DNC-D041-EVIDENCE-INTAKE.md)及旧R89c计划／验收保形成时记录。

A冷编译仅保私有`point=(Type==0)`。Type0保原NodeWorld×pivot位置与算序；所有非0均Point=false、Vector={-world[6],-world[7],-world[8]}，不加pivot／平移、不归一化，不新增枚举拒绝。颜色、两强度、五轨、visibility与共同pose保持，不扩DNC专用入口或R101 owner槽政策。

`LocalLightCompilerABI`从2到3，沿原`game-local-light-definition-v1`及ABI盐生成Key，不造新身份域。C现canonical直接纳Info.Key／CompilerABI，Quote／typed实际账沿Game聚合与Info.RetainedBytes；app原Point照传、XYZ→XZY一次，renderer已有Point=false路径，无C／B产品或公共输入改动。

## 完整白名单与分工（10件）

- A四Go：唯一产品`internal/war3/mdx/local_light.go`；新`local_light_r102_test.go`、旧`local_light_r80_test.go`、`local_light_r89c_test.go`（后三同目录，仅直接断言／注释与必要父名纠正）。
- C一个Go：`internal/app/local_light_runtime_r80_test.go`，只扩原完整父；另本计划、CONSTRUCTION顶部／索引、INTERFACES、RENDER-BEHAVIOR四文档，不改sceneimport或app产品。
- B一个新Go：`internal/render/local_light_type_r102_gpu_test.go`；无renderer／shader／SPV／FW产品变动，不改现helper，不新增导入图库或观测框架。

## 定向验证与独立expected

根CPU仅四完整父、两包：A `TestR102LocalLightTypeDirectionAndIdentity`、`TestR80LocalLightCompileAndSample`、更正后的`TestR89cAmbientLiteUsesDirection`；C `TestR80LocalLightRuntimeSampling`。新核父承Type0／1／2、非零pivot／t、旋转与非均匀scale、方向原长及ABI3／Key；C只核ordinary／derived发布两入口的Point、Vector与隐藏门，不扩整套R80。

C原MDL经真实Game Quote→Compile→NodePose，Type0／1／2保持同源控制。字面world第三基(1,2,4)、t=(100,200,300)、pivot=(0,0,90)时，Kaiju预期点(190,660,380)、两方向(-1,-4,-2)，独立常量拒绝平移／pivot混入、归一化及重复换轴；原opacity0／报价断言保持。

GPU唯一`TestR102LocalLightSourceTypeGPU`，一个host三图，沿现9×9白纹理干地与中心5×5 ROI、±2：ambient .125、无DNC方向灯／水／雾／模型。三份纯LIGHT合法MDL经公开Quote／Compile／Prepare／Sample再照app同式换轴，不能手造Point=false。

| 源Type／图 | 事前固定样本War3 XYZ | 固定ROI RGBA |
|---|---|---|
| 0／type0-point | Point=true，(20048,30080,40056) | (32,32,32,255) |
| 1／type1-directional | Point=false，(0,0,-2) | (32,32,255,255) |
| 2／type2-ambient | Point=false，(0,0,-2) | (32,159,32,255) |

GPU输入pivot(5,7,11)、Translation单键(11,13,17)、world diag(3,4,2)及t=(20000,30000,40000)。Type0／1蓝diffuse .5，Type2仅绿ambient .5；远点超10000不贡献，方向原长2使Type1蓝饱和、错误归一会159。A独立数学／输入expected在根首跑前冻结，失败保原件，不据got校准。

根另一次正式新EXE／原图正常Open／6146摆放／一completed新PNG／Save0，只承常规呈现，不代源Type分支或原机像素；新ready前保留actualf154／PID328260与base。旧R101验收、D041域边界与已交Game字段关闭保持，不新采集。

## 环境与保护

根集中四CPU／唯一GPU／构建／产品；各owner只在整批授权后对受改Go唯一gofmt及实际goenv，沿完整22seed／off、r76 telemetry、GOENV空、GOWORK／GOTELEMETRY off、GC不设。新格式GoWork沿`bin/0.17.52/verification/r102-{a,b,c}-format-r0/go-work`，由根集中清理。

根证据128MiB、owner scratch16MiB，版本0.17.52／FW7bcb／libs14ec固定，所有新GoWork独立versioned槽；原图Save0、旧6拒绝残留／暂停WT／nul不动。禁止owner test／build／产品／HTTP／PE／RPM／Frida、配置任何访问、文件hash、自行清理或派生；不跑race／整仓／性能矩阵／新增编辑保存冷开，不造防御框架。
