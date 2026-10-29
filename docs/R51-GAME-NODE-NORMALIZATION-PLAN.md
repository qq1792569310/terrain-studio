# R51：Game节点退化归一限定修复计划

目标版本0.17.28，设计基线为根交付的`da2e89d`、clean。本计划定义精确实施范围与分层验证合同；授权、阶段、实际来源与结果只见[唯一当前状态表](CONSTRUCTION-PLAN.md#当前状态)。计划与完整实现同一检查点保存，集中验收另记。先继续War3 1.27原生渲染，视觉高度一致后再做KKWE真实编辑。

## 1. 直接问题与已交证据

合法Full／LockX／LockY及有限零列已有输入与消费者，当前`nativeNodeUnit`／Reset2在零长度返回viewer错误，会使真实逻辑pose事件在接纳前失败。已交原门无对应零长fallback，不能将该错误当作源缺席、Unsupported或只少画一个对象。

[A原证候选](../tmp/r51-game-node-ieee-20261030/a/candidate-r0.md)冻结：Full `77E5A0→77C9D0`复制首轴、只归一perp.xy；实际LockX／Y入口为`77E650／77E830`，各完整108条指令证明主列与cross两次无保护归一，不把近邻E690／E840冒成另一个callee。`87DCE0`完整decomp证Reset2三列无保护；其已交asm仅90条、未到函数尾，但首列到`87DE4F divss`有直接正面证据，其它两列不冒完整ASM实测。普通`E290→FB40`与同核独立caller FD10保原资格，R50已闭flag桥不重开。

现Host及来源边界见[C只读结论](../tmp/r51-game-node-ieee-20261030/c/host-source-candidate-r0.md)：公开±X／±Y合法，±Z与Eye=Target仍拒；有限作者Scale0或有效SEQ祖先KGSC0能形成实际零锁列，普通／岸浪没有missing吞错。A给数值与直接DNI调用，B给[真实消费者／单场GPU设计](../tmp/r51-game-node-ieee-20261030/b/implementation-design-r0.md)，不重扫环境缺口或新取原软件／PE／IDA证据。

## 2. 唯一数学范围与保持项

只在现`ClassicNodeGameArithmetic`内改变下表；不全局删除归一诊断，不加epsilon、替代轴、clamp或安全fallback。

| 原叶 | Game本轮行为 |
|---|---|
| Full／C9D0 | X直接复制负ref，先设perp=(-X.y,X.x,0)，仅perp.x/y除水平长度，perp.z固定0；第三轴为X×perp。不提前normalize参考方向，也不把零参考首轴改成NaN。 |
| LockX／LockY | u取实际锁列并无保护归一；v=normalize((-ref)×u)，w=u×v。X列序为(u,w,v)，Y为(w,u,v)，不多做ref归一；继续原reset4／右乘。 |
| 直接DNI Reset(kind2) | 三列各按原长度无保护归一，有限零列继续实际IEEE运算；restore的原先后不变。 |

Root外部finite／仿射／溢出门、Root快照零列抽取、Legacy与公开薄入口原诊断全部保持。CameraAnchored的签名／distance0检查与原分域不改：其原叶无guard不等于pointA到当前CameraEye及两pipeline资格已闭，不补260上游或猜profile。Full垂直／零ref仅按纯核／直接Renderer既有合法层验证，不放宽公开Z-up视角、Eye=Target或加up／roll字段。

R49 LockZ字面叶、rotationWrite及DNI先restore保持；缺KGRT子不能塞identity键绕过。GEOS／PRE2／RIBB仍只读同一次NodePose，原Game可信IEEE／保守bounds／逐坏顶点clip政策保持，无shader／索引删改。旧世界粒子和已提交Ribbon环位置保原，年龄／UV及head scratch按真实时间工作，不把混合finite／NaN顶点称全坏或承诺整triangle消失。

## 3. 私有接口、身份与成本

[A精确接口](../tmp/r51-game-node-ieee-20261030/a/interface-r0.md)只在`native_node_transform.go`同文件链传已有域：

```go
func nativeNodeUnit(vector [3]float32, domain ClassicNodeDomain) ([3]float32, error)
func nativeNodeReset(matrix *nativeNodeMatrix, flags uint32, domain ClassicNodeDomain) error
func nativeNodeRestorePrepared(matrix nativeNodeMatrix, root NativeNodeRootState,
    kind uint32, preparedBasis *nativeNodeMatrix, domain ClassicNodeDomain) (nativeNodeMatrix, error)
```

Transform现DNI Restore点、Billboard现Unit／reset4传当前domain；`nativeNodeRestore`薄wrapper、`NativeResetNodeMatrix`及公开NativeNodeTransform显式沿Legacy。CameraAnchored的既有restore6只机械加Legacy实参，kind6不归一。现Billboard、TransformPreparedForNodeDomain及NodePose／Classic／PRE2／Ribbon跨文件签名不变，无新公共API、enum、State、Info、clock、载体、第三digest、预算字段或wallet。

Game完整node definition tag v4→v5、共同NodePose plan tag v2→v3、`GameClassicNodeSourceKey`的`game-model-node-arithmetic-source-v4`→v5，scene冷view suffix同步`node=game-arithmetic-v5`。格式与包装顺序保持，SharedKey／物理PRE2及Ribbon key／RuntimeSourceKey／原型不拆，旧逻辑策略不暖迁移。布局／Quote／visitor字节与现`128/节点＋8/键`Work上界保持；不预报性能收益。

## 4. 精确白名单与轻量app边界

本表定义精确产品／直接测试范围，授权与阶段见唯一当前状态表。A／C为gpt-6.1-sol／max，B为gpt-6.1-terra／max，不派生或换模型；根裁定、源审、集中验收与串行Git。

| owner | 路径 | 限定改动 |
|---|---|---|
| A／逻辑与身份 | `internal/war3/mdx/native_node_transform.go`、`classic_definition.go`、`node_pose.go` | 唯一数学文件及fullnode v5／plan v3；Root／CameraAnchored不扩。 |
| A／注释与测试 | `classic_definition_types.go`仅中文注释；新`node_ieee_r51_test.go`；旧`node_camera_r49_test.go`当前fullkey字面一处v4→v5 | 均在`internal/war3/mdx/`；enum／值／字段、R49分类expected与gold不改。 |
| B／产品与旧期待 | `internal/render/model_classic.go`、`geos_sort_r39_test.go`、`model_node_lockz_r49_test.go` | source v5，R39两处当前标记，R49当前source期待并保v4负对照；不改renderer／shader／协议。 |
| B／新测试与构建 | 新`internal/render/model_node_ieee_r51_test.go`、`model_node_ieee_r51_gpu_test.go`；`scripts/build.ps1`、`build/windows/version.rc` | 真实消费者CPU一主一子、唯一GPU；版本／EXE／PE为0.17.28。 |
| C／产品 | `internal/app/types.go`、`internal/sceneimport/classic_resources.go` | Version 0.17.28与cold suffix v5；host／相机／API／clock不改。 |
| C／新app测试 | 新`internal/app/node_ieee_r51_test.go` | `TestR51HostNodeNormalizationPublication`两子见第5节；复用现prepared／owner／作者事务，不另建框架或公开读面。 |
| C／九旧scene期待 | `node_rotation_r38_test.go`、`geos_sort_r39_test.go`、`txan_r40_test.go`、`pre2_visibility_r41_test.go`、`ribb_visibility_r42_test.go`、`ribb_scalars_r43_test.go`、`ribb_texture_slot_r44_test.go`、`node_hint_r46_test.go`、`node_lockz_r49_test.go` | 均在`internal/sceneimport/`；只同步current-v4到v5，保v4／v3／v2等历史负对照，其它策略标记不动，不逐文件增跑旧整套。 |
| C／维护 | 本计划、`CONSTRUCTION-PLAN.md`顶部、`INTERFACES.md`、`RENDER-BEHAVIOR.md`、`README.md` | 当前限定合同与入口；D02／AGENTS／已封报告不改。 |

现app没有需要机械同步的current-v4字面，故不列其它app旧文件。新app测试用真实SetCamera／Camera.View与原owner.publishEffects，并经真实document.Apply→bridgeDelta→maintainEffects→clock.apply核Scale0作者后继pose；prepared源沿R9／R46现正式导入链，不新建HTTP地图工具。

**CPU边界经根接受：** Controller持具体`*render.Renderer`，真实SetView／PrepareModelFrame需要私有scene／target及GPU资源，现app CPU空Renderer仅能作拒绝例。新C主只证逻辑pose接纳／身份序号，不能伪造Renderer Ready、blockRender字段或Present；B真实Renderer／GPU承新帧，旧HTTP承公开接线及保存冷开。不为CPU测试增加注入接口、导出构造器或另一套host。

## 5. 独立见证、集中短集与环境

以identity根、零pivot、无KGRT输出的独立见证区分字段：X平行保首列100、Y平行保第二列010，其余两列N3；Full竖直首列001／Full参考0首列000，其余两列N3；锁主列0后三列N3；直接DNI零X列为首列N3、其余两单位列。上述World后继平移N3，Stack平移不能一律猜NaN。N仅为IsNaN类别，不固定原机符号／payload。完整原store／层级输入及Legacy对照由A候选逐例冻结。

A新主为`TestR51GameNodeNormalizationAndConsumers`，直接子`full_copy_and_vertical`、`lockxy_parallel_and_zero_column`、`dni_zero_column`、`shared_consumers_and_legacy`；另一主`TestR51NodeNormalizationLifecycleAndIdentity`含`abort_reframe_warm_clone`、`strategy_key_and_budget`。共同消费者覆盖LockX平行与祖先KGSC0→子DNI Scaling两份源、实际GEOS／出生／非空环，PRE2仍按literal rate8及原1ms／500ms方程首步0／次步4，不挪旧rate16的8期待。

B新CPU为`TestR51GameNodeNormalizationConsumers/parallel_camera_ordinary_derived_and_old_flight`；C新CPU为`TestR51HostNodeNormalizationPublication/{legal_axis_camera_active_paused,zero_scale_author_new_pose}`。已冻结旧回归为`TestR49GameNodeLockZAndConsumers/missing_empty_and_identity_rotation_gate`与`TestR49SceneGameLockZViews/ordinary_and_shore_game_views`，不复制scene新主或Full／XYZ×DNI大矩阵。[固定selection](../tmp/r51-game-node-ieee-20261030/b/selection-r0.json)合计4包6组6主11直接子／17终态，CPU／fresh race每包每模式一次编译；这是执行前选择，不是通过结果，owner不执行测试函数或产品。

唯一`TestR51GameNodeNormalizationGPU`沿[B已独立冻结预期](../tmp/r51-game-node-ieee-20261030/b/gpu-expected-r0.json)：512²，一scene／一copy；真实`app.Camera.View`由斜视Eye(0,-600,800)到水平Eye(600,0,128)／Target(0,0,128)，FOV=π/2、Near1／Far2000，黑Clear。同源HELP LockX／无KGRT BONE／PRE2／RIBB与YZ三角；单位根坏实例及绕Z+45°有限邻居，红(310,265)／黑(201,265)各半径4，共162控点。tick3000→Step .25/tick3500保有限旧体；tick4000新相机pose先实际Prepare接纳，再Step .25/tick4250接纳后继sample，最后只copy一次，不混事件。旧PRE2 PoolSlot及已提交环槽与head scratch分开，finite旧点／NaN新点可以并存；不称原机像素或FX独立面积。

HTTP沿根从R49复制适配的六脚本和六份Save审计临时源，只改.27→.28、R49／r49→R51／r51及本轮目录；R45已封地图／expected、POLICY／NOTICE与0.17.24输入门保持，不另造工具。[准备回执](../tmp/r51-game-node-ieee-20261030/root/http-audit-tool-preparation-r0.json)只记录形成时静态语法，实际执行另见第6节。冻结流程要求核公开相机新帧、作者四态、暖恢复、Save1／独立审计及同EXE新PID冷开Save0；旧输入不含本轮目标相机位，不冒退化确值，不新MPQ或矩阵读面。精确类别与目标消费者由CPU／唯一GPU承证。正常Close／device-loss、全FP／NaN payload、原Game配对图及完整视觉／KKWE编辑保原边界。

临时目录`tmp/r51-game-node-ieee-20261030/`上限128MiB，共享cache除外；buildwork／test.exe只用`bin/0.17.28/verification/`全新槽。owner仅在根实际隔离环境做必要gofmt／生产包build／新受改测试一次gopls，Go显式继承TEST_TELEMETRY_DIR／off并记实际go-env，不外推逐构建子进程回读。旧拒清目标不碰／不重试／不绕过，不读或stat配置、不算文件hash或改第三方；功能结果只由根集中执行后记录。

## 6. 实际入口与结果引用

[集中运行器](../tmp/r51-game-node-ieee-20261030/root/run-related-r0.ps1)消费第5节固定selection；实际CPU／race／GPU回执分别为[cpu-r1](../tmp/r51-game-node-ieee-20261030/root/cpu-r1/summary.json)、[race-r0](../tmp/r51-game-node-ieee-20261030/root/race-r0/summary.json)、[gpu-r0](../tmp/r51-game-node-ieee-20261030/root/gpu-r0/summary.json)。产品入口见[实际构建](../tmp/r51-game-node-ieee-20261030/root/product-build-r0/build-result.json)，HTTP实源见[冻结manifest](../tmp/r51-game-node-ieee-20261030/root/http-frozen-manifest-r0.json)；[main-r0失败原件](../tmp/r51-game-node-ieee-20261030/c/http-r0/invoke/main-r0/report/failure.json)与[保存失败态](../tmp/r51-game-node-ieee-20261030/root/http-main-r0-failure-state-r0.json)不回填成通过。分层结果、首CPU夹具纠错、未运行范围及清理事实集中见[0.17.28记录](ACCEPTANCE-0.17.28.md)，当前阶段只见施工表。
