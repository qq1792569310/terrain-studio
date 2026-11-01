# R88c：Game域LockZ改用绕Z柱面公告板（V3政策，待原生证）

起点4e152b3（MAIN，R88b并入），分支codex/r88c-lockz；版本由根统一升，本文件不填构建来源。计划与实现在同一检查点保存，尚待根集中验收。

**并入状态：** 本轮按根R88c指令实现并验证。MAIN上的cc464f0（07:53，晚于本分支起点）记有用户裁决：“LockZ与原生保持一致，等P1结果；在此之前保持静态结论（NaN、不画），R88c的柱面公告板草稿不并入”（`docs/NATIVE-EVIDENCE-REQUEST-R78-R90.md` §1 P1、§2 C1、§6）。§5的R37断言修正已另行并入（9404c66）。

**2026-11-01根并入：** 用户改判“先合并”，朝向等P1结果再校正。依据：batch01 §1已证`6F77EA10`算术不出NaN（docs/261漏读`movaps`副本），只剩输入源`ctx+0x4C`的运行期写者未证；R88d指出Billboarded读同一槽，Billboarded部件原生可见，该槽运行期很可能有值。朝向未定：r88c只在“M的三行即三轴且原生v＝相机方向”时与batch01 §1.2全同，v取反差180°，按列取轴则左右镜像（[R88d](R88d-NATIVE-INTAKE-PLAN.md) §4），P1有结果后按实测改。根同时把R49 GPU门改读另建的独立预期`tmp/r88c-game-lockz-cylinder-20261101/b/gpu-expected-r0.json`（Game三角处由地面改为红色GEOS，按R49 r0的投影手算），R49 r0冻结原件不动。

## 1. 静态结论与真实资源的矛盾

### 1.1 静态追踪

- 映射：MDX源flags 0x40（BillboardedLockZ）→ `+0xB1` bit5 → 旋转模式0x20 → `6F77EA10`（work37 docs/195、docs/258）。
- docs/261逐寄存器追踪：`xorps xmm5,xmm5`清零后，三分量取负再乘0得零向量；sqrt(0)=0，1/0=+inf，0×inf=NaN。传给`6F780070`的三列是两条NaN和(0,0,1)，docs/261称其为“未实现的退化路径”。
- R49按此在Game域照抄两NaN列（`docs/R49-GAME-LOCKZ-PLAN.md`）。节点自身平移有限，子节点的shift乘到NaN基上后整栈成NaN。

### 1.2 真实资源

1.27客户端UnitUI、Doodads、DestructableData共1085个候选，取首个Stand序列起帧，Game算术域，单位实例：

- needed节点含LockZ的模型25个，Stand起帧全部出现非有限needed节点，共143个。向上追到源头，87个源节点只有两种flags：0x40（helper，6个）和0x140（bone，81个）。
- 34个GEOS的蒙皮组依赖这些节点，组矩阵全部非有限；其中20个在Stand起帧Visible。
- HeroBloodElf和Kael的Sprite First／Second／Third Ref（ATCH #9／#10／#11）也为NaN，源头是LockZ helper `DummyBallMaster`，均为空Path。

这20个部件都是明显做给人看的：WatchTower的rope、HeroDemonHunter的heroglowtall、IllidanEvil的HeroGlow03、Revenant与RevenantOfTheWaves的ArmLowerRight09／10、Mercenary的ShrunkenHead、GryphonAviary的Mesh11、ArcaneVault的Effect9、Slaughterhouse的Plane06、Frostmourne／PowerGenerator／CrystalShield的Mesh18、CrystalLamp的发光片、FarmScorched的SmokeStack00、Lightningbolt的Plane04与glow、lichking与FrozenThrone的connectingEnergy。原机显然画得出这些部件，“NaN、不画”与之矛盾。静态追踪可能漏了某个输入来源（例如xmm5清零之后被谁重新写入），本轮不新取证，见§6。

## 2. V3政策

项目目标是渲染全面优先、视觉大差不差，所以本轮让这些部件先画出来：

- Game域LockZ不再特判，与Legacy同走`nativeNodeBillboard`已有的else分支，即绕世界Z的柱面公告板：facing=−CameraDirection，x=normalize(facing.x, facing.y, 0)，y=(−x1, x0, 0)，z=(0,0,1)；随后reset4只保列长，再右乘该基，后接TRS／pivot不变。
- 与Legacy唯一的差别在零长处理：Legacy报错，Game按IEEE算。相机正俯视（水平投影为零）时Game仍得两NaN列，不另设回退；其它相机下都有限。
- 源优先级不变：Billboarded > LockX > LockY > LockZ。
- 身份标签不升：`classic-game-node-arithmetic-definition-v7`、`game-model-node-arithmetic-source-v7`、`node=game-arithmetic-v7`都只用于进程内缓存和逻辑源配对，没有落盘或跨进程复用，同一进程里不会并存新旧两种语义。升到v8要动3个产品文件和11个测试文件的字面值。若根要求按R49／R51／R69惯例升版，可单独补一次机械改动。

代码注释与本文都标“V3政策，待原生证”。

## 3. 改动文件

- `internal/war3/mdx/native_node_transform.go`：删除Game域LockZ两NaN列特判，在柱面分支加中文注释。
- `internal/war3/mdx/local_light.go`：只改注释。原注释举的VoodooAura Dummy03（LockZ）在改后已经有限，换成仍会产生NaN的退化例。
- 测试：
  - `internal/war3/mdx/node_camera_r49_test.go`：`literal_columns_and_legacy`改为Game与Legacy同为柱面基。`missing_empty_and_identity_rotation_gate`和`shared_ancestor_actual_consumers`改用零方向相机，保住NaN父，因为这两项验证的是旋转写门和同祖先消费，与LockZ的取值无关。`r49MixedPose`加相机参数。
  - `internal/render/model_node_lockz_r49_test.go`：`R49TestCheckNodePose`改为有限柱面基；GEOS组逐位等于节点world；PRE2／RIBB引用顶点全部有限。
  - 新测`internal/war3/mdx/node_lockz_r88c_test.go`：三个相机方向下，Game与Legacy都等于手算的柱面基；R49混合源在有限相机下，子骨、GEOS组、PRE2出生、RIBB顶点都有限。
  - `internal/war3/mdx/classic_node_arithmetic_r37_test.go`：见§5。
- 未动`internal/render/model_node_lockz_r49_gpu_test.go`。它绑定0.17.27输出槽和tmp下封存的独立预期，其中的NaN断言已过时；重跑时需要新预期，本轮不改封存产物。

## 4. 实测

### 4.1 真实客户端节点与GEOS

条件同§1.2，相机Eye(300,−1200,900)、Direction(−0.19,0.76,−0.62)。“修前”用overlay换回HEAD的`native_node_transform.go`与`local_light.go`，“修后”为本轮代码。GEOS是否画出按Classic采样器的实际组矩阵与Visible判断，蒙皮成员经`BoneSlotToVisualNode`映射到节点。

| 项 | 修前 | 修后 |
| --- | --- | --- |
| needed含LockZ的模型 | 25 | 25 |
| Stand起帧有非有限needed节点的模型 | 25 | 0 |
| 非有限needed节点（其中源节点，即父节点有限者） | 143（87：0x40×6，0x140×81） | 0 |
| 依赖LockZ的GEOS中组矩阵非有限的 | 34／34 | 0／34 |
| 其中Stand起帧Visible的 | 20／20 | 0／20 |
| 非有限ATCH槽 | 6 | 0 |
| 不依赖LockZ却组矩阵非有限的GEOS | 0 | 0 |

修后§1.2所列20个Visible GEOS的组矩阵全部有限，采样无失败。诊断测试是临时文件，跑完已从worktree删除，没有提交。

### 4.2 截图

驱动为`tmp/r86-accept/accept.py`，计划为`tmp/r86-accept/plan-r88c.json`。修前EXE用overlay换回HEAD产品文件构建，修后为本轮代码，两者同一视图参数。

- 干净的一对：B26B66C6的CrystalLamp（`XOcl`，distance 520、pitch 28、lift 80、12点）。差异集中在两盏灯处，共5021像素；差异区平均RGB从(50,46,52)变为(83,77,154)，与水晶发光片改后画出一致。
  - 修前：`bin/0.17.52/acceptance/r88c-lockz-before-r1/B26B66C6-crystal-lamp.png`
  - 修后：`bin/0.17.52/acceptance/r88c-lockz-after-r2/B26B66C6-crystal-lamp.png`
  - 并排：`bin/0.17.52/acceptance/r88c-lockz-compare-r0/B26B66C6-crystal-lamp-before-after.png`
- 其它几对差异遍布全画面，来自动画与粒子时刻不同，不能归因于LockZ：0A7FC06D的CrystalLamp／CrystalShield、9111A051的Lightningbolt、DotA两处佣兵营（`nmer`，单位不在placements接口里，按war3mapUnits.doo坐标给目标）。截图在同目录下。
- 测试图里没有WatchTower的摆放。0D736B6F、87D32F77、4913CAE9、1C398F97、2FA382DA、C813AFB5、93DFB376因本分支的打开预算、帧呈现超时或GPU显存不足未能打开，与LockZ无关（R86正在处理打开预算）。

## 5. R37 `fx_spawn_integrate_and_ribbon_ieee`

这条断言写在R65之前，认定“basis有限时出生速度不受平移污染”。R65（cff663a）起，非ModelSpace出生速度沿`PRE2TransformDirection`的1AA660 w0形式计算，平移乘0仍参与运算，所以Inf平移会得到NaN速度。本轮按R65语义改一行条件和注释：速度与位置都须非有限。此项与LockZ无关，可单独并入。

## 6. 缺证请求（V3政策，待原生证）

在原1.27运行时动态读取LockZ节点的实际矩阵。样本取§1.2中可见的部件：

| 模型 | 节点 | 部件 |
| --- | --- | --- |
| WatchTower | rope | GEOS0 绳 |
| HeroDemonHunter | heroglowtall | GEOS14 光柱 |
| Revenant | ArmLowerRight09／10 | GEOS0／1 手臂 |
| Mercenary | ShrunkenHead | GEOS3 缩头 |
| FarmScorched | SmokeStack00 | GEOS0 烟 |
| Lightningbolt | Plane04、glow | GEOS1／2 闪电与光晕 |
| FrozenThrone | connectingEnergy | GEOS0 光效 |

每个样本在Stand起帧、斜俯视相机下记录：

1. `6F77EA10`入口处xmm5的值及其三分量的来源（相机方向、节点矩阵或其它），以及当帧相机方向。
2. 传给`6F780070`的三列。
3. `6F77EA10`返回后的栈顶48字节，以及该节点最终的顶点矩阵。
4. 该GEOS当帧是否实际绘制（截图）。

判定：

- 结果有限，且等于facing水平投影的绕Z基：V3政策即原生，去掉“待原生证”。
- 结果有限但列序或符号不同：按实测改基。
- 结果为NaN且部件不画：回到R49静态结论。

另取一次正俯视相机，确定零长时的实际行为。

## 7. 测试

- mdx：`TestR88c`、`TestR49`、`TestR51`、`TestR37GameNodeArithmeticAndConsumerClosure`全部通过。
- render：`TestR49GameNodeLockZConsumers`通过，`TestR49GameNodeLockZGPU`按门跳过。顺带跑的`TestR37GameNodeArithmeticConsumersAndIEEE/derived_and_mixed_node_domain_binding`失败，用overlay换回HEAD产品文件后同样失败，属既有基线。
- sceneimport：`TestR49SceneGameLockZViews`通过。
- 区分力：overlay换回HEAD产品文件后，`TestR88c`两子测、mdx `TestR49.../literal_columns_and_legacy`、render `TestR49.../ordinary_derived_consumers_and_old_flight`都失败；零方向的两条R49子测在新旧代码下都通过，符合设计。R37断言修正在HEAD产品文件下也通过，确认与LockZ无关。
- `go build ./internal/... ./cmd/...`、mdx与render两包vet、gofmt均通过。未跑整包、race和GPU。

## 8. 未解决

1. 用户2026-11-01改判先合并，已并入MAIN；朝向（180°或镜像）等P1结果校正（见文首）。
2. 原机LockZ的实际矩阵未证，见§6。
3. 相机正俯视时，Game域LockZ仍按IEEE得NaN、不画（V3政策）。
4. 身份标签未升v8（理由见§2）。
5. R49 GPU门：根并入时已改断言并另建独立预期（见文首）。
6. 截图只有一对能归因；驱动没有冻结动画时刻的步骤，也没有含WatchTower的测试图。
