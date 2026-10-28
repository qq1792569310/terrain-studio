# 0.17.10／R30 Game普通模型源版本限定验收

2026-10-28，R30限定门已通过：四包类型编译、首次CPU／race各10主83子、唯一真实GPU场景，以及公开作者变换／撤销重做、同Doc恢复、Save独立审计和同EXE新PID冷开。首次冷开因侧车跨Doc资产等式错误而在截图前失败；具名修正后另启新PID通过，原失败保留。本次仅覆盖已支持的经典结构与下述普通资源链；完整War3 1.27渲染一致和后续KKWE真实编辑仍未完成。当前状态见[施工计划](CONSTRUCTION-PLAN.md#当前状态)，源证据、接口和冻结门见[R30计划](R30-NATIVE-VERSION-PLAN.md)。

## 行为与实际构建来源

普通DOO的共享模型loader明确选Game源资格与Game材质域，通过 `CompileClassicGame`、`CompilePRE2Game`、`CompileRibbonGame` 保留经典正文的真实版本声明。二进制须实际读到长度为4的VERS，首VERS前非空LITE不新增Game准入；显式VERS0与缺VERS分别处理。任意uint32声明只放行已支持的经典布局，未知高版本扩展字段、坏轨道、引用和节点不会因数字获得资格。岸浪Legacy、专用TerrainSource和既有DNC读取保持各自边界；MDL沿既有文本桥保真实`SourceVersion`，内部规范表示仍为800。

共享LITE报价对**已经读到**的VERS按当时值选低于700的28B或700及以上的44B；首VERS前继续旧44B报价而不猜原机构造初值。这也纠正原预扫对合法低版本短灯的误拒：最终版本800的Legacy源如其他门成立可因此通过，不能声称所有旧报价拒绝都保持。Game在查任何缓存前先核版本／顺序摘要；纯PRE2／RIBB中，原合格800二进制及既有MDL两请求顺序仍共享typed定义和资源信用，Game独有非800二进制保独立资格槽，但实际Asset／SourceKey／RuntimeSourceKey不机械分裂。坏首选不回退，失败fork与资源银行回滚；同Doc恢复的完整来源门保持。

[实施检查点](../tmp/r30-native-version-20261028/root/implementation-saved-r0.json)为`90d012a31a21961b5abe8a1f2e9e4b6f94d24c00`。类型、CPU／race、GPU和[生产构建](../tmp/r30-native-version-20261028/root/product-build-r30-product-r0/build-result.json)均使用该干净工作区来源；[最终源核](../tmp/r30-native-version-20261028/root/final-product-source-r0.json)记录2111项实际生产选源的路径／大小／mtime在构建前、后及终核一致，未含测试源。实际[EXE](../bin/0.17.10/90d012a31a21961b5abe8a1f2e9e4b6f94d24c00/r30-product-r0/terrain-studio-kaiju-v3-0.17.10.exe)为20966912B、UTC ticks `639287404064405366`，CLI／PE版本均0.17.10、架构AMD64。后续工具修正与本验收维护不替代这一实际构建来源。

## 类型、CPU、race与唯一GPU

[类型编译](../tmp/r30-native-version-20261028/b/runs/r30-types-r0/summary.json)仅编译mdx、render、sceneimport和app四包，全部exit0，未执行测试函数。[CPU](../tmp/r30-native-version-20261028/b/runs/r30-cpu-r0/summary.json)与[首次race](../tmp/r30-native-version-20261028/b/runs/r30-race-r0/summary.json)各10主83子／4包全部通过、零skip、exit0；race无`DATA RACE`。三个新主分别有18、4、7个直接子，覆盖显式0／9999、缺VERS、首VERS前非空灯、版本有序报价、真实普通／混合／纯效果producer、两请求顺序与暖缓存、fork回滚、正式冷准备和同Doc恢复；其余7个旧主按[R30计划](R30-NATIVE-VERSION-PLAN.md)复验。两个Go测试进程分别约8.82秒和53.36秒，包含各自进程及编译开销，不作性能结论。

[GPU首次执行](../tmp/r30-native-version-20261028/b/runs/r30-gpu-r0/summary.json)为1主0子、1个512×512场景和1次RGBA图像copy，真实提交、完成及Present均有[receipt](../bin/0.17.10/verification/r30-gpu-r0/native-source-version-receipt.json)。两个605B经典二进制源分别声明800和9999，其余受控结构及Game默认UV相同；以`(352,240)`、`(160,240)`为中心的两个9×9区域，共162个事前红色`[220,20,30,255]`像素逐分量容差0通过。队列20B为2／2／0、24B为0／0／0；4个地面run加2个模型run共6，源UV与默认UV逻辑正文各48B、两个默认buffer。目标实际请求D16格式枚举124，能力支持，渲染目标与Present目标一致。根查看了[GPU PNG](../bin/0.17.10/verification/r30-gpu-r0/native-source-version.png)，为绿色底上的两个红三角；图像不是原Game配对像素金样。

[A事前GPU oracle](../tmp/r30-native-version-20261028/a/gpu-expected-r0.json)独立冻结输入、控点和期望，不从实际got回填。GPU独立编译约2.28秒、GPU测试进程约2.78秒，后者包括场景初始化、执行和收口，并非纯硬件GPU耗时；逻辑buffer与packet尺寸也不是Go heap或驱动显存峰值。D16是设备格式请求，不证明原D3D9驱动物理深度恰16位，既有限定见[0.17.8报告](ACCEPTANCE-0.17.8.md)。

[A最终独立复核](../tmp/r30-native-version-20261028/a/final-evidence-review-r0.json)以原始记录复核CPU／race、输入与保存、两次冷开分域、三次Stop和实际选源；另独立解码已存GPU PNG，162个像素与事前RGBA全等，139项检查无阻塞。该复核不扩成原Game像素配对。

## 真实输入、作者、恢复与保存

A从只读[R16原图](../bin/0.17.0/acceptance/r16-http-input-session-r1/r16-ribbon-http.w3x)和[冻结fixture](../bin/0.17.0/acceptance/r16-http-input-session-r1/fixture.json)派生[新图](../bin/0.17.10/acceptance/r30-http-input-r0/r30-native-version-http.w3x)，原图136207B，新图136602B。新图保原18个内容成员和512B前缀，仅新增1457B `R16/mixed0.mdx`：除偏移12–15的VERS从800改为9999外，全文等原mixed模型。21成员为19正文加2内部成员；新增模型为GEOS＋RIBB而无PRE2／LITE。R006选该模型，R008保原800模型，R005保原Naga资源。生成前后的[独立输入审计](../tmp/r30-native-version-20261028/a/input-audit-before-r0.json)、[事后审计](../tmp/r30-native-version-20261028/a/input-audit-after-r0.json)和[A事前HTTP oracle](../tmp/r30-native-version-20261028/a/http-expected-r0.json)分开保原，不从产品got构造期望。

[实际主流程](../tmp/r30-native-version-20261028/root/http-main-r1/result.json)使用PID `219844`、创建FILETIME `134376173295054542`，Doc `a7fd9d5ee79d4a11c9fa2641e9f00e9c`。公开Open核8作者和R005／R006／R008的真实Ready、路径及各自Handle／profile／播放资源；对R006仅将角度0改为0.5，Undo回0、Redo回0.5。三次作者动作分别产生revision2／3／4的匹配完成与Present；同Doc恢复到Scene2，保作者与资源身份。以下是实际匹配receipt，token仅在对应Scene内比较：

| 阶段 | Scene／revision | token／sample | Camera／Environment／Simulation |
|---|---|---|---|
| Transform | 1／2 | 13／15 | 2／1／1 |
| Undo | 1／3 | 20／22 | 2／1／1 |
| Redo | 1／4 | 27／30 | 2／1／1 |
| 同Doc恢复 | 2／4 | 2／47 | 2／1／1 |
| 恢复截图 | 2／4 | 6／51 | 2／1／1 |

恢复[PNG](../bin/0.17.10/acceptance/r30-http-main-r1/recovered.png)为1280×780、565829B，根已实际查看。截图后消费者状态的ReadySample为52，较截图sample51更新，不能把其逐实例统计冒作截图同样本事实。

主流程Save1写[独立副本](../bin/0.17.10/acceptance/r30-http-main-r1/saved.w3x)136774B。公开SaveReceipt的逻辑Written与[A独立保存审计](../tmp/r30-native-version-20261028/a/save-audit-r0.json)的实际ByteChanged均仅`war3map.doo`；460B DOO正文只有offset289一个字节变化，8作者、ItemSets及特殊尾保全。其余18个正文成员包括新模型和`R16/cyan.tga`、`R16/orange.tga`均逐字节保持；内部`(attributes)`另有合法变化，不能冒作整个归档未变。

## 首冷失败与新PID重验

首次冷开PID `203452`已成功Open保存副本并到达目录检查，但[侧车](../tmp/r30-native-version-20261028/c/failed-contract-source-r0/run.py)错误要求R006跨Doc `Asset`恒等，在截图前[失败](../tmp/r30-native-version-20261028/root/http-cold-r0/failure.json)。该资产含RIBB，实际两张地图TGA的逻辑来源包含归档上下文，并进入RIBB资产canonical；保存副本路径变化时，模型／纹理正文保持仍允许Asset变化。此处是侧车断言错误，不将其记为产品或存档正文损坏。原侧车全文及元信息、失败与[根责任分析](../tmp/r30-native-version-20261028/root/cold-failure-analysis-r0.json)保留；[具名修正](../tmp/r30-native-version-20261028/root/cold-asset-contract-repair-grant-r0.json)没有修改产品、测试或事前gold，也未重跑已通过的CPU／race／GPU和主流程。

[新冷开](../tmp/r30-native-version-20261028/root/http-cold-r1/result.json)用同一实际EXE、真正新PID `213108`／FILETIME `134376183779187144`和新服务身份，打开已审副本，建立新Doc `d9722c8f9796096649c5dd31fb108ff9`，核完整8作者、真实profile和每Doc自己的exact Handle／播放Asset／SourceKey绑定。跨Doc逐项比较32个profile字段：R005全相等；R008只允许`ModelSourceKey`变化；R006只允许`Asset`及`ModelSourceKey`变化，其余字段及键集合均相等，未预填或要求R006的键必变。实际旧新键和比较保在[独立回执](../tmp/r30-native-version-20261028/root/http-cold-r1/cross-document-profiles.json)。

[B最终独立复核](../tmp/r30-native-version-20261028/b/actual-evidence-review-r1.json)核对新冷开的字段和每Doc绑定、三次Stop、2111项生产选源及无测试源／无元信息漂移，并只读查看暖、冷两图；效果时钟可不同，不将两图要求逐像素相等。原Go／GPU／主流程复核与本次新冷结果分层保留，未因此重执行验证。

冷截图匹配Scene1、revision1、token10、sample12、Camera／Environment／Simulation 2／1／1；[冷PNG](../bin/0.17.10/acceptance/r30-http-cold-r1/cold.png)为1280×780、565591B，根已查看。截图后ReadySample13属于更晚状态，冷实例Save0。主PID `219844`、首次失败冷PID `203452`和通过的冷PID `213108`均按原创建时间／EXE／服务身份严格受控停止，各自原回执为[主Stop](../tmp/r30-native-version-20261028/c/http-r0/stop/r30-main-stop-r0/summary.json)、[首次冷Stop](../tmp/r30-native-version-20261028/c/http-r0/stop/r30-cold-stop-r0/summary.json)和[重验冷Stop](../tmp/r30-native-version-20261028/c/http-r0/stop/r30-cold-stop-r1/summary.json)；[根终态核对](../tmp/r30-native-version-20261028/root/process-terminal-audit-r0.json)确认原身份均不存在。这不冒正常GUI Close验收。

## 失败、工具环境与范围边界

根首次HTTP包装的[参数r0](../tmp/r30-native-version-20261028/root/http-main-r0-command-r0.json)因PowerShell参数拼接使Python argparse退出2，侧车未初始化且未发送产品HTTP命令；[参数修正](../tmp/r30-native-version-20261028/root/http-argument-repair-r0.json)后主流程才运行。首冷失败及修后新PID结果如上，不把首次失败回填成通过。根首次手查playback时未解开state包层，传入空Doc／revision／simulation而收到400；[更正](../tmp/r30-native-version-20261028/root/cold-failure-analysis-r0.json)说明这不是缺Scene，也不作产品播放失败结论。A／C执行前的夹具源码静态修正保原件，均非实际CPU或GPU失败。

[工具环境回执](../tmp/r30-native-version-20261028/root/tool-environment-r0/summary.json)记录首次 `go telemetry off` 只设置了全局off，原全局状态未捕获；随后根按已安装Go源码单独设置本轮任务目录并以实际`go env`核off。该副作用及纠正如实保留，不猜测原全局状态或声称已恢复。

[时点库存](../tmp/r30-native-version-20261028/root/temporary-build-and-budget-r0.json)在写库存记录前测得本轮tmp 11717281B／535文件，低于96MiB；独立review目录88249B，低于32MiB。版本目录另保留5个test.exe及1个输入工具，未删除、未新尝试清理审批；R25历史两次自动审批仅报`blocked by policy`，本轮没有重试或绕过。该库存不是进程、Go heap或驱动物理峰值。

本次未执行整仓／FW大矩阵、原Game配对像素、FPS比较或新KKWE编辑施工。缺VERS原机构造初值、首VERS前非空LITE的原生语义、真实高版扩展布局、专用TerrainSource／其他factory、PREM／附件及未闭环境／水／雾等仍分域保留；HTTP不回读SourceVersion或MaterialDomain，版本事实由独立输入、编译／producer和实际新帧分层证明。完整目标仍按先渲染一致、后KKWE真实编辑推进。验收检查点保存状态见[根回执](../tmp/r30-native-version-20261028/root/checkpoint-saved-r0.json)，不预填其提交号。
