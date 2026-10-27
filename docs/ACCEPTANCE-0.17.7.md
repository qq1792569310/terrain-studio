# 0.17.7／R27限定验收

2026-10-28，R27共享MDX的SNDS结构错误传播及普通模型资源接线限定验收通过。真实产品与有限CPU／race、公开HTTP／新帧的范围和来源分别如下；完整War3 1.27渲染一致与KKWE真实编辑目标仍未完成，继续先做渲染，达成一致后再做编辑。当前状态见[施工计划](CONSTRUCTION-PLAN.md#当前状态)，本轮合同见[R27计划](R27-NATIVE-SNDS-PLAN.md)。

## 差异与实际来源

[Game 1.27模型格式证据](../../../war3dll/work15_model_format_engine/report.md#L32)记载SNDS按272B记录读取，非整除时整个模型加载失败。本轮只修[共享MDX读入](../internal/war3/mdx/mdx.go#L266)对既有SNDS结构错误的传播；合法描述字段保持，未知块与专用TerrainSource维持原域。普通DOO的坏模型按profile拒绝、保原作者和其他合法实例；固定DNC坏模型沿环境链拒绝整个准备。声音运行时及其它模型资格没有扩展，当前普通模型编译target为[`mdx.ClassicKKWEEditorD3D8`](../internal/sceneimport/classic_resources.go#L120)。

计划与完整实现检查点为`a93eef9d580dc59bced2e612328659fbd02ce7a2`。实际[产品构建](../tmp/r27-native-snds-20261028/root/product-build-r0/build-result.json)和后续类型／CPU／race的来源均为该提交加当时两项未提交测试修改：`internal/war3/mdx/snds_r27_test.go`、`internal/sceneimport/snds_r27_test.go`；不是干净提交运行。构建及HTTP后[末端复核](../tmp/r27-native-snds-20261028/root/final-product-source-r0/summary.json)记录2111项生产选源的路径／大小／mtime和EXE元信息保持。实际EXE为[0.17.7产品](../bin/0.17.7/a93eef9d580dc59bced2e612328659fbd02ce7a2/r27-product-r0/terrain-studio-kaiju-v3-0.17.7.exe)，20939264B、UTC ticks `639287206375685309`，CLI／PE版本0.17.7、AMD64。后续修复及验收提交不替代实际构建来源。

## 类型、CPU与race

[两包类型r2](../tmp/r27-native-snds-20261028/b/runs/r27-types-r2/summary.json)为compile-only、exit0；[CPU r2](../tmp/r27-native-snds-20261028/b/runs/r27-cpu-r2/summary.json)与[首次race r0](../tmp/r27-native-snds-20261028/b/runs/r27-race-r0/summary.json)各实际执行两包9主34子，全部通过、零skip、exit0，race无`DATA RACE`，来源前后保持。9主为两新主和七个直接旧回归，精确清单见[计划](R27-NATIVE-SNDS-PLAN.md#直接验证集合)。共享reader新主覆盖0／272／544B合法记录与1／271／273／543B非法记录、顺序和各共享消费者；专用TerrainSource按其独立读域验证。sceneimport新主覆盖实际资源fork回滚、候选不回退、两个普通作者的真实Prepare及坏DNC整准备失败。

两次旧CPU失败独立保留：[r0](../tmp/r27-native-snds-20261028/b/runs/r27-cpu-r0/summary.json)为7主31子通过、2主3子失败、exit1：专用地形测试输入缺UVBS，另两个场景子项在Prepare之前误判SLK继承的Y1表头。[r1](../tmp/r27-native-snds-20261028/b/runs/r27-cpu-r1/summary.json)为8主33子通过、1主1子失败、exit1：普通冷准备在模型阶段后消费了R9夹具故意缺行的`BAD!`崖坡元数据；坏DNC子项和A的20个新子项此时已通过。修复仅补测试输入前置：合法两factory网格、按SLK真实坐标状态构造定义，并沿既有冷夹具将私有W3E的崖坡列表收为有完整元数据的`CLIF`，保原地面、DOO／特殊尾与结果断言。[C失败源码与修复事实](../tmp/r27-native-snds-20261028/c/repair-facts-r2.json)、[A独立复核](../tmp/r27-native-snds-20261028/a/input-and-c-review-r2.md)保留相应来源和原因；未把旧失败合并成通过。

## 独立输入与真实产品

R16冻结原图与fixture保持只读。本轮[独立输入](../bin/0.17.7/acceptance/r27-http-input-r1/fixture.json)以原模型正文为前缀，只在副本新增`R16/mixed0.mdx`和`R16/plain0.mdx`：前者为完整外层块加271B非法SNDS，后者加272B合法SNDS。根的[执行前](../tmp/r27-native-snds-20261028/a/input-audit-before-r1.json)／[执行后](../tmp/r27-native-snds-20261028/a/input-audit-after-r1.json)独立容器审计均通过：512B原前缀、18个原内容成员逐字节保留、2个新增内容成员、连内部成员共22项；原图和冻结fixture的正文与元信息保持。新图136950B，fixture 3905900B。A在[独立审阅](../tmp/r27-native-snds-20261028/a/input-and-c-review-r2.md)中核实际gold、两个模型正文及8条完整作者投影，没有从产品返回值回填预期。

生成过程的两个失败也保留：[首次命令](../tmp/r27-native-snds-20261028/root/input-generate-r0/command.json)因报告路径越过工具约定的A槽而在写入前被拒；[第二次](../tmp/r27-native-snds-20261028/root/input-generate-r1/command.json)修正报告路径后，工具误在可写归档上调用仅允许未修改只读归档使用的真实名称快照，exit1。部分input-r0副本仍为136207B，原件保留；A修正侧车后使用全新input-r1槽生成，未替换旧副本或改原图。

产品实例启动后，[首次HTTP命令准备](../tmp/r27-native-snds-20261028/root/http-command-r0.start-failure.json)因根将`Get-Command`返回的两个Python路径合并传入，驱动进程和HTTP请求均未启动。根选定单一Python后以[命令r1](../tmp/r27-native-snds-20261028/root/http-command-r1.json)完成首次实际执行；这是根命令解析纠正，没有更改产品或HTTP侧车。[结果](../tmp/r27-native-snds-20261028/root/http-main-r0/result.json)记录同一PID `185988`、创建FILETIME `134375974747487422`，一次只读Open完成，完整分页有8个profile和8条作者placement。R006的`mixed0.mdx`具名SNDS错误、不Ready且作者保留；R008的`plain0.mdx` Ready，`ConsumerReason`非空且`Editable=false`。同Doc／revision／simulation的playback分页有7项，合法R008的Handle、Asset与ModelSourceKey对应，坏R006不入。

唯一截图回执为Doc `dce0e2fb4f01ce3e2afaa71adeffc7db`、revision1／Scene1／camera2／environment1／simulation1、token7／submission7／Sample9，completion及Present完成；[PNG](../bin/0.17.7/acceptance/r27-http-main-r0/model.png)为1280×780／565824B，文件与服务重复读取正文一致。[根实际目检](../tmp/r27-native-snds-20261028/root/http-visual-review-r0.json)看到地形、崖坡水坑、模型及彩色效果。截图后同身份的较新呈现为token8／Sample10；较新状态不是截图同样本的逐对象GPU回执。该图证明本次V3产品接线，不是Game原机配对像素。

[严格Stop](../tmp/r27-native-snds-20261028/c/http-r0/stop/r27-main-r0/summary.json)为`controlled_stop`，进程身份和服务session均匹配，实例已停止；不是正常GUI Close或device-loss验收。本轮没有作者编辑，Save0、新PID冷开0，也没有独立GPU测试；既往保存／冷开与GPU结果仅按[R25](ACCEPTANCE-0.17.5.md)和[R26](ACCEPTANCE-0.17.6.md)各自报告沿用。

## 预算与未覆盖范围

[本轮库存](../tmp/r27-native-snds-20261028/root/temporary-build-and-budget-r0.json)在写库存回执前实测tmp 8400931B／702件，低于全组128MiB；6个test.exe共91907882B和独立verification槽保留并另计，这些不是Go heap／driver或磁盘峰值。本轮没有新删除尝试。R25历史两次临时释放自动审批审查仅给出`blocked by policy`，R26保留的库存不变；不将历史拒绝记成本轮新拒绝，也未绕过。

本批没有证明声音播放、完整DNC／日时／雾天气、其他factory、世界根／FoW／visGroup、零售逐帧配对或正常Close，也不宣称完整War3／KKWE目标完成。下一步由A／B按现行源码与既有原生材料窄审具体渲染差异，再按结果立计划；尚未授下一产品批次，完整渲染一致后再做KKWE真实编辑。原图、外部客户端和临时产物不纳产品提交，不读改`config.json`、不计算文件hash、不push／tag或改写历史。修复与限定验收由根核对暂存白名单后独立保存，不预填未来提交SHA。
