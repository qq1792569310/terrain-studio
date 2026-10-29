# R49：Game普通节点LockZ限定修复计划

目标版本0.17.27，设计基线为根交付的`c7edaa1`、clean。阶段、授权、真实来源与结果只见[唯一当前状态表](CONSTRUCTION-PLAN.md#当前状态)。本计划只修有直接消费者证据的Game普通节点LockZ；不把当前已支持的公告板／锁X／锁Y／CameraAnchored重新立成未实现功能。完整设计经根审定后才整批实施，计划与完整实现保存同一检查点，集中验收另存检查点。

## 1. 直接差异与证据边界

已交work37 `docs/195`的源位映射、普通`77E290→77FB40`调用链及`docs/261`的`77EA10`正文支持：源`0x40`在无更高优先的`0x08／0x10／0x20`时选择compiled mode`0x20`；原叶以零长归一形成两条NaN向量及一条`(0,0,1)`。`77FD10`是同核独立调用者，`77BB80`是内部平移消费者，不把它们串成该普通树上游。当前`native_node_transform.go`把该源位作为有限水平公告板，Game与Legacy共用，因此存在明确姿态差异。

矩阵列序必须合读`docs/253`的`780070`实参：ECX为col0、EDX为col1、栈参数为col2。identity父／实例、零pivot、单位缩放／旋转的独立见证为NodeStack前两列六个NaN、第三列`(0,0,1)`、平移`(0,0,0)`；其后World减pivot操作即使pivot为0仍使平移三个NaN。不能沿用261摘要“整个48B均NaN”，也不固定NaN符号／payload或冒原机光栅。

`docs/176／193`与后继完整caller的冲突按实际调用域处理；`docs/260`的两点ref_dir叶无直接xref，不拿其两点自动替换工具Eye／Target，`docs/283`的旁支四表／实参纠错不迁移成普通相机状态或越界写。逐store与直接后继见[A最终r1](../tmp/r49-game-node-camera-20261030/a/candidate-r1.md)，宿主／资源现路径见[C只读审计](../tmp/r49-game-node-camera-20261030/c/scene-host-audit-r0.md)，renderer／可信IEEE与cache见[B最终设计](../tmp/r49-game-node-camera-20261030/b/implementation-design-r0.md)。本计划收齐直接父子写门后交根审定，不重索已交原文。

## 2. LockZ与直接后继写门

在现`ClassicNodeGameArithmetic`私有节点执行处按源位原优先级分派：Full／LockX／LockY保原，只有落到LockZ的Game分支进入已证退化基；Legacy保原有限水平路径。该Game分支绕过旧`nativeNodeUnit`前置安全归一，继续现reset4／右乘及后继TRS／pivot；外部World／Camera、源finite和身份门不放宽。源`0x80`CameraAnchored与compiled B1 bit6冻结Z均不属于本源`0x40`修复。

已交`77B560`对无KGRT且blend计数0跳过`1AAC70`，当前Game对默认identity仍无条件相乘。LockZ父矩阵含NaN后，多余identity乘法会污染原可保有限的子列，因此同批补这个直接旋转应用门。现V3无原Game transition／blend计数输入，本轮按其实际无blend路径实现，不新增blend状态或拒绝门：Game的`rotationWrite`只由本次实际pair的`a!=nil`给出，缺轨／compiled0／local空窗为false，单键／多键包括mode3返回identity值的情形仍为true。先做原DNI restore，再在Game且false时跳矩阵乘；不以四元数等于identity猜无写，不进行第二次选键，不持久保存bool。Legacy薄入口继续传true。

`77BB80`无轨仍执行原平移；`77B620`的额外逐分量乘1不扩大本NaN分类，因此不加translation／scale bool，不扩其它插值／属性数学。真实消费者夹具保无KGRT子，不能强加identity轨绕过；核心另以显式identity键作有写对照，核有限第三列与真实NaN传播的区别。

真实共同HELP／BONE祖先经同一`NodePoseResult`供GEOS／PRE2／RIBB；不另求相机pose。已有Game内部IEEE、保守bounds、真实出生／ring及单顶点clip政策沿用；已出生世界粒子／旧Ribbon尾不因后来姿态被全量重算，不隐去整个模型或删索引。旧publication／flight保持冻结正文，相机变化仍经实际SetView后新pose，重送只重封。

## 3. 身份、接口与成本

无新enum、Info、State、clock、DTO、公共API、预算字段或wallet。继续`NodePosePrepareInput.Camera／InstanceWorld／NodeDomain`与同一不可变结果；三Definition既有CameraDependent门保留。Game完整节点定义tag从`classic-game-node-arithmetic-definition-v3`改v4，共同NodePose plan tag从`classic-game-node-hint-bone-help-three-left-v1`改v2；B的`GameClassicNodeSourceKey`从`game-model-node-arithmetic-source-v3`改v4，现格式／包装顺序不变。scene冷view suffix同步`node=game-arithmetic-v4`。

私有签名只作现调用链的最小传递：`nativeNodeBillboard`末参数加`domain ClassicNodeDomain`；`nativeNodeTransformPreparedForNodeDomain`在domain后加`rotationWrite bool`，Legacy薄wrapper传true；`classicTrack.nodeRotationSample`沿原`nodeRotation`四入参返回`([4]float32,bool)`，原`nodeRotation`保原值签名包装供TXAN与旧调用；`hintRotation`保原入参、返回同一值加bool，仅由NodePose消费。Classic／PRE2／Ribbon直接caller与共同NodePose在本次采样同时取值和门，不能重复选键或新增公开carrier。

PRE2／Ribbon物理Key、RuntimeSourceKey、SharedKey、canonical正文、原型及CRT顺序不拆；Legacy来源保持原规则，旧逻辑策略不暖迁移成新策略。当前布局／分配与所有字节Quote／visitor不增加，现`128/节点＋8/键`Work上界覆盖本叶；写门可能省掉一次乘法，不以此另建报价／缓存或扩展预算。

## 4. 精确白名单与所有权

本表是[根审定](../tmp/r49-game-node-camera-20261030/root/design-review-r0.json)的精确实施范围。根裁定接口、源审、集中验收与串行Git；A／C沿指定gpt-6.1-sol／max，B沿指定gpt-6.1-terra／max，不派生或换模型。

| owner | 路径 | 限定改动 |
|---|---|---|
| A／产品 | `internal/war3/mdx/native_node_transform.go`、`classic_node_rotation.go`、`node_hint.go`、`node_pose.go`、`classic_sample.go`、`pre2_sample.go`、`ribbon_pose.go`、`classic_definition.go` | Game LockZ叶、同次旋转有写bool／三直接caller／共同NodePose及v4／v2身份；不加其它属性门或新字段。 |
| A／仅注释 | `internal/war3/mdx/classic_definition_types.go` | 中文同步ClassicNodeDomain已含有证LockZ／旋转实际写门的范围；enum／值／字段不变。 |
| A／测试 | 新`internal/war3/mdx/node_camera_r49_test.go` | 两主核独立stack／world类别、位优先级、Legacy／非目标分支、无轨与显式identity区别、共享祖先实际消费和原生命周期／布局。 |
| B／产品 | `internal/render/model_classic.go` | 当前Game节点逻辑source marker v3→v4；已有配对／proof／IEEE消费者沿同源强门，不新增承载或shader。 |
| B／测试 | 新`internal/render/model_node_lockz_r49_test.go`、`model_node_lockz_r49_gpu_test.go`；`geos_sort_r39_test.go`两处当前node marker | CPU主`TestR49GameNodeLockZConsumers`、唯一GPU主`TestR49GameNodeLockZGPU`；用现R37／R46台架，保实际粒子／ring和旧flight，不改旧gold。 |
| B／构建 | `scripts/build.ps1`、`build/windows/version.rc` | 0.17.27版本、EXE路径与PE一致。 |
| C／产品 | `internal/app/types.go`、`internal/sceneimport/classic_resources.go` | Version 0.17.27与当前node冷view suffix v4；不改host接口／clock／目录或普通／派生相机准入。 |
| C／测试 | 新`internal/sceneimport/node_lockz_r49_test.go`；现`node_rotation_r38_test.go`、`geos_sort_r39_test.go`、`txan_r40_test.go`、`pre2_visibility_r41_test.go`、`ribb_visibility_r42_test.go`、`ribb_scalars_r43_test.go`、`ribb_texture_slot_r44_test.go`、`node_hint_r46_test.go` | 新主`TestR49SceneGameLockZViews`，核正式Game准入、同源三消费者alias、Game／Legacy物理共享及暖目录；旧八文件仅当前v3期待机械同步v4，保历史v1／v2并用旧v3作负对照，不自动选旧全套。 |
| C／维护 | 本计划、`CONSTRUCTION-PLAN.md`顶部、`INTERFACES.md`、`RENDER-BEHAVIOR.md`、`README.md` | 当前合同与入口；D02／AGENTS、已封R43／R46／R47报告不改，不另建取证台账。 |

## 5. 定向验证、公开复用与环境

最小合法源在真实共同HELP64祖先下共享GEOS／PRE2／RIBB，带有限兄弟与同raw Legacy对照；分别核有轨与原无轨子，不能只看根矩阵或把空FX当消费。A先冻结各矩阵字段的finite／NaN类别；B从实际snapshot／上传页／push／WORD、真实出生和非空ring核传播，保当前相机／模型代及旧flight。使用现合法斜视Eye`(0,-768,1024)`、Target0、Direction`(0,0.6,-0.8)`并同步真实View，不复用R46垂直相机导致Legacy水平归一退化。GPU仅一次，沿现观察器以有限控制和受影响实际顶点核安全显示；控点／数量／RGBA事前冻结，不造原机像素gold、不承诺混合好坏triangle整裁。

新CPU声明为A的`TestR49GameNodeLockZAndConsumers`、`TestR49NodeLockZLifecycleAndIdentity`，B的`TestR49GameNodeLockZConsumers`和C的`TestR49SceneGameLockZViews`。A六直接子为`literal_columns_and_legacy`、`flag_priority_and_zero_direction`、`missing_empty_and_identity_rotation_gate`、`shared_ancestor_actual_consumers`、`abort_reframe_warm_clone`、`identity_and_budget_unchanged_layout`；B两子为`ordinary_derived_consumers_and_old_flight`、`logical_source_and_physical_sharing`；C两子为`ordinary_and_shore_game_views`、`pure_fx_physical_sharing`。必要旧身份／相机／IEEE具名子与最终选择由实际源码及根selection冻结。CPU／fresh race只该短集，不预填运行数字，不带R46节点全矩阵、R37整套或全仓回归。owner不执行测试函数或产品，仅在根本轮隔离环境做必要格式／生产包静态编译与新受改测试一次gopls；八旧测试字面量不各自另开检查，功能由根集中。

HTTP继续R45已封合法地图／独立expected和R47六工具入口，仅适配新实际EXE、版本与输出槽；现有效普通／岸浪模型的相机位为0，本轮不新生成MPQ或改旧gold。公开相机后同身份新帧、作者四态、暖恢复、Save1／独立全成员审计及同EXE新PID冷开／Save0证明接线和生命周期，**不证明锁Z精确矩阵／像素**；该项由直接CPU／GPU承证。正常Close、device-loss、全FP／NaN payload、原Game配对图及完整War3视觉／KKWE编辑不在限定结果中。

临时目录`tmp/r49-game-node-camera-20261030/`上限128MiB，共享cache除外；buildwork／test.exe只用`bin/0.17.27/verification/`新槽，产品及PNG／Save副本沿同版号新路径。Go／gofmt显式继承根`root/environment-r0/environment.json`中的TEST_TELEMETRY_DIR／off并记实际go-env；根初始mode修正及实际off仅按[环境r2](../tmp/r49-game-node-camera-20261030/root/environment-r0/result-r2.json)记录，r0／r1原件保留，不外推逐子进程回读。旧R46／R45／R37拒清不重试／绕过，R47未尝试清理的事实保原；不读／stat配置、不算文件hash、不取原PE／IDA或改第三方。

实际集中入口为[根运行器r0](../tmp/r49-game-node-camera-20261030/root/run-related-r0.ps1)，使用[固定selection](../tmp/r49-game-node-camera-20261030/b/selection-r0.json)及[GPU独立预期](../tmp/r49-game-node-camera-20261030/b/gpu-expected-r0.json)。HTTP工具实源见[14文件清单](../tmp/r49-game-node-camera-20261030/root/http-frozen-manifest-r0.json)，主／冷命令保[main](../tmp/r49-game-node-camera-20261030/c/http-r0/invoke/main-r0/command.json)与[reopen](../tmp/r49-game-node-camera-20261030/c/http-r0/invoke/reopen-r0/command.json)，侧车实源／实际命令保[独立构建](../tmp/r49-game-node-camera-20261030/root/save-audit-build-r0/summary.json)与[audit](../tmp/r49-game-node-camera-20261030/root/save-audit-build-r0/audit-command.json)。实际产品／测试来源、夹具纠错、限定结果及清理边界见[0.17.27报告](ACCEPTANCE-0.17.27.md)，当前状态仍只见施工表。
