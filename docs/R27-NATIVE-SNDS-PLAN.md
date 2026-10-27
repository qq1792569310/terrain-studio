# R27：共享MDX的SNDS结构错误传播计划

2026-10-28。本计划经[根源审及整批实施授予](../tmp/r27-native-snds-20261028/root/implementation-grant-r0.json)，不代表实现、构建或验证已经通过。当前状态仅见[施工计划](CONSTRUCTION-PLAN.md#当前状态)。R26已封限定结果及实际构建来源见[0.17.6报告](ACCEPTANCE-0.17.6.md)，不追改历史；本轮版本0.17.7，完整War3 1.27渲染一致与后续KKWE真实编辑仍未完成。

## 已证差异与范围

[Game 1.27模型格式报告:32、136](../../../war3dll/work15_model_format_engine/report.md#L32)记载`sub_6F83C390`读取272B定长SNDS记录，非整除使整个模型加载失败，该报告标为原机亲验。修复前[ParseSoundDescriptors](../internal/war3/mdx/sound_nodes.go#L55)已正确返回具名SNDS错误，[共享读入](../internal/war3/mdx/mdx.go#L266)却把错误降为warning并继续。本批仅把该处错误原样返回：坏SNDS不能成功发布模型、不能变成`ErrNoGeometry`、普通unsupported或缺失；合法长度0／272／544等仍成功并保当前描述字段和顺序。其它块、文件字段解释、未知tag、声音播放、编译target和运行资格不改。

受直接影响的共享入口包括`Parse`、`ParseSource`、`ParseSourceWithObjectIDs`、`ParseSourceAsset`、`ParseLighting`与`CompileClassic`／`CompilePRE2`／`CompileRibbon`，均按各自真实合法前置及错误返回测试；合法MDL桥仍沿既有格式编码。专用[CompileTerrainSource](../internal/war3/mdx/terrain_source.go#L85)有自有switch、不走该共享reader，保持其既有专用factory资格，不能外推普通Game loader规则。当前编译target仍是KKWEEditorD3D8，本批仅采用已封Game格式结构门，不声称已切换整个target或原机像素一致。

普通DOO的[资源候选循环](../internal/sceneimport/classic_resources.go#L83)在首个成功读取后break，之后编译失败不再回退同stem的其他MDX／MDL或客户端；[resourceFork](../internal/sceneimport/shore_resources.go#L41)失败丢弃候选及归还信用，成功才接纳。正式[Prepare](../internal/sceneimport/import.go#L344)先保作者placement、再逐profile捕获普通模型错误；坏profile不Ready、不注册其主网格，其他合法实例照常准备。固定DNC则由[lightModel](../internal/sceneimport/resources.go#L474)使用同一共享reader，坏SNDS按既有[环境链](../internal/sceneimport/resources.go#L416)使整个准备／Open失败；不能泛化为所有坏模型只影响单个profile，也不新增DNC回退。更细调用链及预检见[C审计](../tmp/r27-native-snds-20261028/c/sceneimport-audit-r0.md)、[A本轮提案](../tmp/r27-native-snds-20261028/a/proposal-r0.md)与[R26原审](../tmp/r26-native-render-20261027/a/native-model-audit-r0.md)。

## 分工与批准写集

基线为根已核的R26验收检查点`2423b3f20577c4a6a7b649e9fbf275258b5cb388`，clean；来源门须在实际执行前再核。根负责范围裁定、源审、集中验证及串行Git；A／B为GPT-6.1 Sol／max，C为GPT-6.1 Terra／max，均不派生代理。以下是已批准的精确跟踪写集。

| owner | 跟踪路径 | 必要范围 |
|---|---|---|
| A | `internal/war3/mdx/mdx.go` | 仅SNDS分支传播已有结构错误，不新增错误框架。 |
| A | `internal/war3/mdx/snds_r27_test.go` | 新单主、事前字面正负输入与受影响共享入口。 |
| C | `internal/sceneimport/snds_r27_test.go` | 新单主核真实资源fork、普通Prepare及DNC失败域。 |
| C | `internal/app/types.go` | 应用版本常量0.17.7，无接口／DTO改动。 |
| B | `scripts/build.ps1`、`build/windows/version.rc` | 既有构建入口与Windows资源同步0.17.7。 |
| C | `docs/R27-NATIVE-SNDS-PLAN.md`、`docs/CONSTRUCTION-PLAN.md`、`README.md`、`docs/RENDER-BEHAVIOR.md` | 计划、唯一状态／入口及直接受影响D-01合同；不改D-02或接口。正式验收报告须实际通过后另按根授权新增，不预填未来提交。 |

本轮不改`internal/sceneimport`产品实现、renderer／shader、原始地图、客户端／第三方、保存与作者事务，也不加声音runtime。`tmp/r27-native-snds-20261028/`只存审计、必要独立输入工具、最小定向验证／HTTP侧车和回执，全组新增上限128MiB；测试EXE、构建对象、冻结地图和PNG在独立`bin/0.17.7/`槽，不能以逻辑预算代Go heap／driver峰值。

## 直接验证集合

A单主`TestR27SNDSSourceFailurePropagationAndValidConsumers`：具备有效GEOS或对应消费者的独立编码输入，覆盖合法SNDS长度0／272／544、非法1／271／273／543及块前后次序；错误必须为SNDS而非无几何、预算或别的格式错误。逐共享入口核错误与合法结果；DNC正例具真实Directional LITE／Stand／Pivot，并核实际light rig而非仅空灯成功。MDL合法输入、未知tag及专用TerrainSource保持既有域，不新增音频消费者。固定20直接子项：`legal_zero`、`legal_272`、`legal_544`、`bad_1`、`bad_271`、`bad_273`、`bad_543`、`bad_before_geos`、`bad_then_valid`、`valid_then_bad`、`parse_source`、`parse_source_object_ids`、`source_asset`、`lighting`、`classic`、`pre2`、`ribbon`、`mdl_bridge`、`dedicated_terrain`、`unknown_tag`。Ribbon合法SNDS只证明typed compile与Sounds依赖，既有Publish资格保持。

C单主`TestR27SceneImportSNDSRejectsCorruptSourceWithoutFallback`：同主内先走真实`i.model()`，地图优先的坏variant命中后放置可用合法fallback／客户端同名源，核明确SNDS错误、profile不被候选半修改、`modelCache`／`models`／`textures`／`textureCache`／`sources`／`modelConsumer`与model bank不泄漏或破坏既有资源，之后另一合法模型仍能准备；需要保完整格式、可达纹理和预算前置。另用现有`r9ColdFiles`／`r9OpenColdDocument`／`r8Archive`构造完整冷链，真实`Prepare`核两条作者placement、坏／好profile和Scene主网格。DNC另核合法一灯、坏SNDS和同名合法MDL：已选坏MDX不可回退；正式Prepare的坏DNC明确失败，合法DNC通过。两新主须先证明输入真正进入目标断言。

CPU与race各**9个精确主／2包：2新＋7直接旧**，集中运行同一集合、每主实际pass、0skip、包与进程exit0；race另核无`DATA RACE`。不跑整仓或旧大矩阵。七旧主为：

| 包 | 主名 | 直接依赖 |
|---|---|---|
| mdx | `TestR3ClassicDefinitionBinarySourceOwnership` | 二进制完整定义及源正文所有权。 |
| mdx | `TestR3ClassicDefinitionMDLAndLegacyReadAPI` | 文本桥与共享旧读取入口。 |
| mdx | `TestR3ClassicDefinitionRejectsBadBindingsAndClassifiesUnsupported` | 坏绑定与不支持资格分域。 |
| sceneimport | `TestR3SceneImportColdDefinitionRetainsHiddenLayersAndReachableTextures` | 真实普通冷定义与可达纹理。 |
| sceneimport | `TestR3SceneImportFormatPriorityAndCorruptReadStayDistinct` | 格式顺序、坏读和客户端回退边界。 |
| sceneimport | `TestR3SceneImportUnsupportedMaterialCannotPoisonWholeScene` | 单资源失败及已准备目录隔离。 |
| sceneimport | `TestR3SceneImportTextMDLFallbackKeepsActualFormat` | 真实MDL候选及格式身份。 |

实现完成前owner只做格式／AST等静态自检，不执行类型编译或测试；根保存实现检查点后集中作两包类型编译及上述CPU／race，记录真实命令、所用源码／dirty、退出和逐主／子数。CPU上限3分钟、race上限10分钟，实耗另录；失败按实际原因裁定，不降低输入或跳过用例。该批不改单独renderer算法，独立GPU测试主为0；真实产品HTTP中的完成／Present和PNG仍必须实际执行。

## 独立输入、真实产品与边界

复用[R16冻结主图与fixture](../bin/0.17.0/acceptance/r16-http-input-session-r1/fixture.json)：原归档136207B、fixture JSON 2613671B、512B前缀、20成员及8条普通作者placement，形成时来源和正文逐字节可核。A以`tmp/r27-native-snds-20261028/a/input-r0/`的最小侧车由根在验收时复制原图至全新`bin/0.17.7/acceptance/r27-http-input-r0/`，不改旧图、DOO、SLK、原模型或纹理；只在副本中新加两份事前编码的map成员：

| 类型／原placement | 新的首选成员 | 独立正文 |
|---|---|---|
| R006／var0／Life255／`[240,0,64]` | `R16\mixed0.mdx`，1736B | 原`mixed.mdx` 1457B＋`SNDS`头8B＋全零271B，外层跨度完整但记录长度非法。 |
| R008／var0／Life255／`[-240,480,0]` | `R16\plain0.mdx`，1517B | 原`plain.mdx` 1237B＋`SNDS`头8B＋全零272B，一条合法描述；只有GEOS，无PRE2／RIBB。 |

输入工具冻结原map／fixture路径、大小、mtime和完整原包字节，核新名字在原包真实成员目录不存在；新副本保512B前缀及所有18个原非内部成员的完整正文，尤其DOO／SLK／旧fallback模型和可达纹理；内部listfile／attributes允许因两新成员变化，但必须核其结构及新成员可读。旧原包与冻结fixture在前后再次核直接字节和元信息。合法／坏SNDS的外层长度、原始模型前缀、合法源／纹理／作者位置与预期均在产品执行前由A独立核，不以产品返回值生成gold。A拟为一份图、manifest／expected及侧车预留8MiB，不复制整个客户端或旧大证据目录；该估算属于全组128MiB内，实际用量另记。工具若无法保持所述输入，应停止并报告原因，不能以改原图、临时换客户端源或放宽身份守卫替代。

C在`tmp/r27-native-snds-20261028/c/http-r0/`沿[R26已修构造](../tmp/r26-native-render-20261027/c/http-r1/README.md)及R16请求／真实句柄、R26启动／Strict Stop与capture强门作最小版本／来源／输入适配，旧工具保留；不用R26的20002对象GPU矩阵或硬绕0.17.6源门。根使用实际生产EXE、新会话、生成图和冻结预期，经公开HTTP：

1. 唯一只读Open完成后按同Doc／revision完整分页查profiles与placements：R006错误具名SNDS和`mixed0.mdx`、不Ready、原placement仍存在；R008 Ready、实际选`plain0.mdx`、保其作者placement和非零源身份。合法SNDS保`ConsumerReason`非空与`Editable=false`；完整未截断时可用状态中对应Asset的未实现消费者明细核声音依赖，不把Ready解释成音频已实现。
2. 按同Doc／revision／simulationRevision完整分页查[/v1/playback](../internal/observe/playback.go#L63)，用placement Handle及合法profile的Asset／ModelSourceKey对应R008时钟，核坏R006不入；发生身份变化须依真实状态有限重试，不跳过CAS。播放目录证明实例已接入，不单独代表已呈现。
3. 固定R16相机，取得同Doc／revision／Scene／camera／environment／simulation匹配、SampleSerial和token更新、真实completion／Present的唯一新帧及一张PNG，根实际查看。后状态的模型总数／队列可作为同身份接线证据，但不是截图同样本逐模型读回或Game原机配对像素。
4. 按真实创建FILETIME、镜像、系统及服务session和EXE来源严格Stop，每个自启PID留实际结果；不冒正常GUI Close／device-loss。对原图及副本前后重核冻结字节与成员，确保未因坏模型删改作者／资源。

本批不改作者事务、原包或保存路径；[serialize](../internal/editdoc/save.go#L39)对未编辑DOO沿原正文，[SaveAs](../internal/editdoc/save.go#L176)基于原包与实际写集。验收限定只读Open／placement／原件和新帧，**Save0／新PID Cold0**；不以历史R16通过或源码推导冒本轮保存／冷开实证。原机逐帧配对、音频播放、完整DNC／天气、其它factory及整个War3／KKWE目标均不在本次通过声明内。

## 工具复用与成本

B拟在`tmp/r27-native-snds-20261028/b/run-related.ps1`复用`build.ps1 -LibraryOnly`及R26 r2的工具、来源、路径／大小／mtime、逐主和零skip守卫，最小适配两个包与9个精确主，保旧件；同一实际提交上只提供compile／cpu／race，不做precommit二进制或跨HEAD复用分支，细节见[B只读审计](../tmp/r27-native-snds-20261028/b/build-verification-audit-r0.md)。不为少跑数秒另造拆分／结果合并框架。R16相关四个sceneimport旧主日志单主Elapsed均显示0，受日志精度限制，不能当真实零耗时；三旧mdx主没有对应单主历史计时。R26类型编译进程约4.10秒／墙钟9.05秒，CPU约27.55秒、fresh race约309.78秒含与R27无关的巨型前缀；这些数字不能外推本轮。B估最小两包runner适配约20–40分钟、两包类型约10–30秒、CPU约10–60秒、race约20–120秒，均未实际计时；A输入及C HTTP适配成本、R27真实编译／执行耗时尚未量化，不宣称复用节省时间。实际验证与临时库存按回执记。

R25历史两次临时释放自动审批阻止及R26保留的test.exe／槽均按已封报告保留，本轮不重试绕过，不把历史阻止说成本轮新的拒绝。原软件／原PE取证、用户`config.json`、文件hash、远端推送、标签与历史重写均不在本批。

## 2026-10-28形成后更正

以上保留计划形成时的范围与工具设想；当前进度只见[唯一状态表](CONSTRUCTION-PLAN.md#当前状态)，实际结果见[0.17.7限定验收报告](ACCEPTANCE-0.17.7.md)。实际类型／CPU／race和产品构建来源为实现检查点`a93eef9d580dc59bced2e612328659fbd02ce7a2`加当时两项新测试dirty，并非计划中设想的干净同提交；2111项生产选源和EXE按实际记录前后保持，不能用后续验收提交代替。

首次CPU的两个fixture前置问题及修后第二次CPU的`BAD!`崖坡缺行均按[报告](ACCEPTANCE-0.17.7.md#类型cpu与race)保失败和修复来源；最终两包类型通过，CPU／race各9主34子通过、零skip。A的[输入与C修复独立审核](../tmp/r27-native-snds-20261028/a/input-and-c-review-r2.md)不代替运行结果。

实际输入工具[首次生成](../tmp/r27-native-snds-20261028/root/input-generate-r0/command.json)因报告槽越界被预写前拒，第二次因可写归档误用只读名称快照而失败，原input-r0部分副本保留。修复后的[A input-r1](../tmp/r27-native-snds-20261028/a/input-r1/README.md)使用全新`bin/0.17.7/acceptance/r27-http-input-r1/`，冻结schema及预期不变；C另用[HTTP r1](../tmp/r27-native-snds-20261028/c/http-r1/README.md)适配新输入槽，启动／Strict Stop继续复用原工具。根[前](../tmp/r27-native-snds-20261028/a/input-audit-before-r1.json)／[后](../tmp/r27-native-snds-20261028/a/input-audit-after-r1.json)审计均通过。[根首次HTTP命令](../tmp/r27-native-snds-20261028/root/http-command-r0.start-failure.json)在驱动启动前因Python路径选择失败；纠正命令后首次实际HTTP才运行，产品和侧车没有因此修复。真实帧、停止、预算与Save0／新PID冷开0／独立GPU0边界均以正式报告为准。
