# R92d SPN子实例的PREM展开

2026-11-03。实施基线 `96ffb83cd08bdbb891ec9589e3b9efa054798dc2`；已验实际产品仍1b3ce1ad／0.17.52，FW7bcb／libs14ec不变，原图Save0。根已审定本计划并授七件整批实现；三产品与两测试已落地，尚待根集中CPU／实际新帧，不预填通过。阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 缺口与最窄闭合

`effect_frame.go`现顺序是附件→PREM→events；`preparePREM`只访普通对象／岸浪／附件，不访SPN，所以已准入的GEOS＋PREM子源也漏粒子。冷PREM绑定／粒子网格与来源、纯PREM时钟元信息、共同NodePose、R79积分与派生draw已有；不能只放宽eventSpawn的guard。

完整白名单七件：`internal/sceneimport/{event_resources.go,event_resources_r84_test.go}`、`internal/app/{prem_runtime.go,event_runtime.go,event_prem_r92d_test.go}`（最后一件新建）、本计划及施工表顶部。唯一产品三件，其余实现／旧报告不改；现INTERFACES／D-01无需随本门修改的SPN准入明文，无公共接口／字段或pipeline变化。

1. eventSpawn原拒绝条件仅再接PREM及邻近中文政策；纯ATCH仍不接。PREM粒子child继续原政策，不顺带展开其RIBB／PRE2、附件、PREM或EVTS。
2. 原PREM visit闭包就近提为同premFrame私有方法，普通／岸浪／附件仍原顺序；无新增消费者的旧源不多抽随机词。SPN在prepareSpawn本帧pose完成后调用它，就近同步eventFrame.derived与新粒子派生对象，不改effect_frame大顺序。
3. frame.emitters仍由原PREM阶段先收普通／岸浪／附件；SPN以原父model／generation／ordinal键从 **d.prem同key续拷slots／live／free** 进入同候选，不每帧重建池。finished源不visit，其池不进新map随接纳退休；旧bundle保留旧只读结果，不增加父死后悬挂粒子寿命。
4. 共用premFrame.nextModel、随机事务／Abort、credit与原唯一接纳点；所有失败保已接纳池、随机流与ID。沿原metadata／node／scalar拥有量与实际容量，不另造预算域，不改PREM的1024／2048、SPN的32／128上限、depth1、原来源／Key／lease或clock。首tick dt=0、无SEQS的SPN只活一帧政策保持。

## 独立输入与验证预算

R84原父增真实SpawnData→纯PREM→粒子GEOS／纹理冷闭包。新app单父 `TestR92dEventSpawnPREMChild` 复用R84键500与R79公开编译／独立LCG，做纯PREM和GEOS＋PREM两变体：SPN序列[0,2000]、Rate8／Life1／无重力／速度100，容量9；出生首tick不发，250ms后2粒子，每次原5随机词。非零发射pivot与独立World先冻结，不从got回填。

同一时间线核pause／reframe不重积分或抽词、旧bundle持有、失败零发布和随机流保全、SPN退休旧池／粒子消失及Close；失败输入仅删除调用方粒子clock行，走原PREMSpawn三随机词／候选ID之后的真实消费错误，不加产品注入。混合网格正例另建真实Bone槽，不把PREM visual0冒充Bone；不造大helper框架。根集中两包六完整CPU父：`TestR79SceneImportPREMChildClosureAndPolicy`、`TestR84SceneImportEventResourcesAndMark`、`TestR92dEventSpawnPREMChild`、`TestR79PREMEmitPauseHideReuseReframeAndRemove`、`TestR84EventCrossingSpawnSplatPauseSeekHideReframe`、`TestR88bEventSpawnRibbonChild`；旧父仅复用，不race／全仓／大GPU／保存恢复矩阵。

根正式build及复用小MPQ／capture：SPN仅PREM子源，粒子用事前合法双面／Unshaded醒目青色网格，父小暗红三角不能充draw；跨出生与有效dt，核实际新帧及PREM live／drawn并亲看分离粒子。沿0.17.52／pins，Save0，不加endpoint、编辑或游戏模拟，不用计数代图像。

C已完整实现并完成唯一一次五Go full-off gofmt，实际退出0；从既有tools.json取工具，完整继承r86j环境22项／TEST实际r76目录，TMP／TEMP用own槽。仅静态检查，未执行Go测试／产品／HTTP，格式原件在own `tmp/r92d-spn-prem/format-{environment,result}-r0.json`，不冒Go实际env采样。计划与完整实现同中文待验提交，根验收另存；自有tmp≤16MiB，禁config任何访问、文件hash、清理／孙代理／第三方或跨wt写入。SPN附件及D041另线，不作本覆盖块前置。
