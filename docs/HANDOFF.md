# 停工交接（2026-11-06）

同日用户要求继续并复用原子代理，已复工：open-speed2首个检查点（56718d5）与bigmap-fps第三轮（f972228）已合入，进度以[施工表](CONSTRUCTION-PLAN.md#当前状态)为准；本文§3为停工时现场，§4–§7仍是现行接手资料。

停工时：用户要求“停止任务，做好交接文档”。根已停下全部自身测试（KKWE读回驱动、KKWE与jasshelper进程均已退出），通知4个子代理停工，并结束了仍在运行的子代理测试进程；各分支停在§3所列状态，worktree都保留。当前状态的唯一入口仍是[施工表](CONSTRUCTION-PLAN.md#当前状态)，本文记录接手所需的现场、工具与待办。旧[R16停工交接](HANDOFF-2026-10-26-R16.md)只是历史现场。

## 1. 目标与用户规则

目标：继续推进`terrain-studio-kaiju-v3`（War3 1.27原生渲染＋真实KKWE式编辑）。用户规则：
1. 编辑能力快速开发阶段；可少量补渲染／性能，主任务是完善地形编辑，不跑偏。
2. 子代理在`tmp/wt`下各自的worktree并行，同时不超过4个；自身工作的续做沿用原子代理，低相关任务开新子代理。
3. 遵守[AGENTS.md](../AGENTS.md)：新注释、提交信息中文；每个验证过的检查点独立提交；不推送、不改写历史、不替换标签与封存产物；提交前核暂存区，保留用户的`docs/ANALYSIS-D041-BLACK-OVERLAY-20261104.md`与`nul`。
4. 不写防御性代码、不做重复完整性检查与过度验证，时间主要花在实现上。
5. 合并后及时清理worktree；及时更新本地文档、删错误结论、不按版本存档；主仓测试不引用归档文件；测试精简、以真实地图为主。
6. 加载速度、FPS、内存在不伤编辑性能的前提下改进，不过早优化。
7. 放弃1:1复刻War3，画面不明显失真即可。每次测试、验证、实现或否决都要记录，同一点不重测。

2026-11-06用户补充：**本项目只负责地形相关的预览与编辑，不涉及游戏脚本、游戏配置、游戏运行时**；不做脚本同步（V3不重新生成`CreateAllUnits`等WE函数）。允许用KKWE打开地图测试，KKWE在`E:\xlik\vendor\WE`，调用方式参考`E:\xlik\exe\lib\we.go`（`KKWE.exe -loadfile <地图>`）。

长期禁止：不读、不改、不移动、不删除`config.json`；原地图只读；日志与临时件只放`tmp/`，EXE、PNG、SaveAs副本只放`bin/0.17.52/`；不改Kaiju／libs gitlink；暂停中的旧worktree（r79-prem、r83b、r85、r86、r87、r89等）不在清理范围。根只做调研、计划、文档、分派、审查、集中测试与串行合入，不写产品功能。

## 2. Git与构建

| 项 | 现状 |
|---|---|
| 主线 | `codex/v3-foundation` @ 3364bad，本批共合入三十二个分支，未推送 |
| 最近正式EXE | m24 = 3dc8e0e、m25 = 898799b，路径`bin/0.17.52/<sha>/edit-batch-mN/terrain-studio-kaiju-v3-0.17.52.exe`；05b08d1（admission-wait）之后没有正式EXE |
| 构建 | `pwsh -NoProfile -File tmp/edit-batch-20261105/accept/build.ps1 -RunName edit-batch-mN` |
| 环境 | `export WT_NAME=<名>; source tmp/edit-batch-20261105/env.sh` |
| worktree | `bash tmp/edit-batch-20261105/new-wt.sh <名>`建`codex/<名>`；`rm-wt.sh <名>`删worktree、`tmp/wt/<名>-temp`与`bin/0.17.52/verification/<名>`，保留分支 |
| 审计 | `bin/0.17.52/verification/root-batch/audit.exe <原> <存> <out.json> <期望成员,逗号分隔>`（898799b后已重编，可读doo 7/11） |

## 3. 未合入分支（停工时现场）

各分支都基于主线并已含3364bad之前的改动；都未经根集中验收。

| worktree／分支 | HEAD | 做了什么 | 未完成与接手要点 |
|---|---|---|---|
| `admission-wait`（续） | 3364bad＋1个未提交文件 | `internal/app/history_budget.go`：admit在Doc锁内对`c.mu`做最多5ms的TryLock短重试（`admissionSpinLimit`），超限仍报准入忙、由外层5s时限整笔重试。目的是撞锁时不再丢掉整个作者尝试（原每次0.3–0.9s） | 未提交。停工时子代理的梦之神域census对照（`tmp/wt/admission-wait-temp/run-ab2.sh`）由根终止；已跑完的一对（`summarize2.py`汇总）：base 516个作者作业109个遇忙，新做法245个零遇忙、短重试成功57次，单笔中位2.35→2.15s、Undo中位1.74→1.53s，两边准入忙失败均0；新做法只有一轮，需补对照。验收：梦之神域census遇忙作业数与单笔／Undo中位明显下降、零准入忙失败，LostTemple不退化；需确认owner持`c.mu`时不取Doc锁（子代理注释：owner在owner窗口外持`c.mu`都不取Doc锁；若持`c.mu`者在等Doc锁，短重试超限即放弃、退出Doc锁，不死锁。这条锁序要接手者核实） |
| `test-green` | 5e74f30（检查点1–3）＋4个未提交测试文件 | 让`go test ./internal/...`转绿。相对主线35个文件、+75／−2870行：23个文件改过时常数与冻结布局（+75／−111）；另**整文件删除render的12个测试文件（−2759行）**：`pre2_visibility_r41`、`ribb_visibility_r42`、`ribb_scalars_r43`、`ribb_texture_slot_r44`、`ribb_native_integer_wire_r45`、`ribb_color_hint_r47`、`pre2_motion_r55`、`pre2_step_r56`、`pre2_draw_r58`、`pre2_stage_r59`、`pre2_duration_r60`、`pre2_tail_r61` | 合入前必须逐项审删除：只核冻结快照布局、已被实图验收覆盖的可删；守着真实行为的不能删（948e37b整包普查时怀疑PRE2 R56–R61失败是a3d0d7a引入的真实回归，这批正好被整文件删除；先在主线查清是夹具过时还是回归，再决定删、改或修产品）。未提交的是sceneimport R29、R31、R45、R84四个测试。子代理两次被服务方内容过滤中断、一次网络断开，停工时状态failed，未回报 |
| `bigmap-fps`（第三轮） | 3e4af45，干净 | d89751c声明盒剔除提到采样前，屏外无RIBB普通实例不采样、不写逐实例digest（PRE2照常模拟）；d278361静态正文节点复用时跳过根分解与相机上下文；021378a、3e4af45 `scalarFrameQuote`／`nodeFrameQuote`按资产报价一次。子代理与46d1e17交替测：梦之神域默认FPS 3.1–3.6→3.9–4.4，广角3.0→3.7，size 2单笔2.2–3.1→1.7–2.2s；LostTemple默认FPS 25.6–25.9→29.8–30.5；峰值Private不升 | `PrepareScalar`仍每帧对4.3万实例全量求值，是梦之神域FPS只涨约23%的原因；继续要在app侧对静态未变实例整体跳过准备、冻结与上界计量。刷刷刷那对base测量时有别的产品进程，需重测。render既有失败（R86m、R58–R61、R45、R5Water）在HEAD同样存在 |
| `open-speed2` | 7b9ff76，干净 | 冷全图寻路按行带并行（≤8 worker）；冷建chunk的崖坡槽并行（≤4 worker，接缝串行，结果与报错顺序同串行）；维护合并查重由线性改集合。子代理与898799b交替中位：白晶王冠27.4→24.1s、西方世界20.4→18.6s、斩妖司2 22.5→18.2s、orpg 14.8→13.4s，LostTemple、DotA、刷刷刷不退化 | 首次地形调度仍是大头（白晶王冠约12s：逐块内存统计约1.9s、票据登记约1.6s，均串行），再快要用户二选一（见§5）；prepare约6.8s里逐格崖坡选择1.7s可按行并行。DotA、刷刷刷峰值Private高20–30MB（各2轮，在旧波动内），需多轮复核。未跑整包与race |

建议合入顺序：open-speed2（只动冷路径）→ bigmap-fps第三轮 → test-green（审完删除）→ admission-wait续（验收完）。全部合入后编一次正式EXE，在同机无其它产品进程时与m25交替测梦之神域／LostTemple／刷刷刷FPS与单笔，并跑梦之神域census复验准入等待（05b08d1尚无正式EXE census）。

## 4. KKWE读回测试（R90 G12）

工具在`tmp/kkwe-readback/`：
- `kkwe.ps1`：用PrintWindow截窗口，窗口被挡也能截；用PostMessage发菜单命令和按钮点击，不抢焦点、不发键盘。
- `readback.py <tag> [样本…]`：每个样本依次执行复制、打开、处理对话框、截图、保存、关闭、audit。记录写`readback-<tag>.json`，副本与截图在`bin/0.17.52/acceptance/kkwe-readback/`。

已摸清的KKWE行为：
- 启动后先弹“欢迎使用”对话框，点确定即可。
- WE菜单命令ID：保存＝4，另存为＝5，关闭地图＝64189。
- 保存时“七佬的加速器”插件问“是否用新的保存模式保存?”，选“否”。
- KKWE总把`.w3m`存成同目录的`.w3x`。
- 保存成功的判据：`E:\xlik\vendor\WE\logs\kkwe.log`在本次偏移之后出现`on save end`、`Result true`，`map_path`给出实际写出路径。
- jasshelper编译失败时会另开`jasshelper.exe`窗口显示错误，结束后要关掉。
- KKWE窗口会出现在用户桌面上，测试期间不要同时测FPS或冷开耗时。
- `newmode-`前缀的文件是第一轮选“是”（新保存模式）的记录，结果与选“否”相同（同样存成`.w3x`，w3e／wpm／shd不变）。

记录：[r2](../tmp/kkwe-readback/readback-r2.json)是V3存出的样本；[r3](../tmp/kkwe-readback/readback-r3.json)补了现行起点与缩图样本，以及四张原图副本的基线。

| 样本 | 结果 |
|---|---|
| LostTemple 9份：cliff后Undo、地面／崖表、整图随机、扩图、两份缩图、显式影子、Z跟随、起点移动 | 都在约20s内打开，保存成功。<br>与V3输出逐字节相同：w3e、wpm、shd。<br>doo与Units.doo：条目数和坐标都与V3相同，只多了TFT掉落表字段；例外是整图随机样本抽样的40条里有1个装饰物Z差0.067。<br>KKWE另存时重新生成j、w3i、wct、wtg和小地图。重新生成的`DefineStartLocation`与`SetCameraBounds`数值与V3所写相同（起点样本：玩家1在(-6400,-2752)；resize2-m19-C：镜头-6912／-7424／7424／6912），只是空格写法不同。<br>m10旧缩图样本缩图时删了单位，保存时提示“有玩家的开始点未被放置”；现行代码在起点出界时拒绝重排 |
| 不死武夫水面笔画 | 保存成功。KKWE重写15个成员、删掉SLK表与签名，原图副本完全一样，属KKWE还原SLK优化图的固有行为。<br>V3的整湖抬升（100933点）在两份KKWE另存之间仍是100933点，崖表、地面表不变，V3编辑完整保留 |
| DotA开源2.6.3311 | V3单位编辑副本与原图副本都在YDWE自动新建物编对象后jasshelper编译失败，属图本身 |
| DotA 6.83d | V3副本与原图副本都300s内打不开，属图本身（保护图） |
| 刷刷刷 | 原图副本保存成功；V3区域与镜头副本保存失败。**这是V3缺陷**：样本区域的AmbientSound设成了图中w3s没有的“V3静态环境音_保全”，KKWE按它生成`SetSoundPosition(V3静态环境音_保全, …)`，jasshelper报语法错误。区域、镜头本身（`gg_rct_V3QuYu_ZuiZhong`、`gg_cam_V3JingTou_ZuiZhong`）生成正常 |

结论：KKWE能读回V3写出的地形、装饰物、单位、区域、镜头、起点与地图尺寸，另存后V3的地形编辑完整保留。唯一由V3造成的问题是`region.edit`接受任意AmbientSound。修法是只接受空值或图中w3s已定义的声音名，否则提交前拒绝，brief见`tmp/edit-batch-20261105/BRIEF-REGION-SOUND.md`。

## 5. 待用户决定

1. **两处war3map.j改写是否删除。** V3现在会改写两处脚本：
   - `map.resize`／`map.bounds`改写`SetCameraBounds`（[INTERFACES:64](INTERFACES.md)）；
   - 移动起点时改写`DefineStartLocation`（[INTERFACES:326](INTERFACES.md)）。

   这两处属于用户11-06划出范围的“游戏脚本”。KKWE另存时会按w3i重新生成`SetCameraBounds`和`DefineStartLocation`，数值与V3所写相同（§4）。根的建议是删掉这两处，只改w3i与Units.doo，war3map.j保原字节。实施前要等用户确认。
2. **单位／物品、区域、镜头、地图尺寸W3I是否仍在范围。** 这几项在11-06以前已按用户要求做完。用户新说“只负责地形相关”，根暂按“保留现有功能、不再扩展”处理，需要用户确认。
3. **大图首次地形调度再提速，二选一（open-speed2余项）：**
   - 内存计量改增量：动预算账，风险高；
   - 首次调度只建视锥内的chunk：行为变化。

## 6. 已知限制（已记入施工表，不是待办）

- 窗口最小化时渲染线程不给维护机会，这时有未完成寻路维护的save会等满2分钟后拒绝。最小化期间作者作业也会一直等真实新帧（`app/lifecycle.go`的设计）。
- brush.stroke补帧期间渲染失败时，recover会失败（修复代价高，未修）。
- 没有listfile的图保存后，只能按匿名成员数审计。
- war3mapUnits.doo只接受7/9与8/11。
- 不在范围：1.32以后的地图格式（w3i版本31、doo条目带skin字段，如BoW ORPG 1.32e、The Caribbean 1.45）。
- 已过时的旧日志：冷能力清单里“支持地块／拒绝分类”是旧清单统计，不是实际的门。

## 7. 测试工具与操作要点

- 根验收脚本在`tmp/edit-batch-20261105/accept/`：
  - `survey.py <exe> <tag> <图…>`：冷开普查；
  - `fps-map.py`：两段10s FPS窗口加3笔；
  - `cap-wide.py`：抬高广角截图；
  - `m24-accept.py`：CVdi与立即／空闲save对比；
  - `common.py`：MAPS表、launch、stroke、save、audit等公共函数。
- 能力门普查：`tmp/edit-gate-census-20261105/census-r1.py <map key> <exe> <tag>`。
- 只读检查工具在`bin/0.17.52/verification/root-batch/`：
  - `w3escan`：地形集、崖表、坡道与水点数；
  - `w3epal`：地面／崖表及每行引用点数；
  - `mpqpeek`：成员头字段（BLP1、TGA、W3do）；
  - `jdump`。
- 等“维护收敛”要看`TerrainOrder`连续几秒不变；`DerivedDirty`只在保存后清零，不能拿来判断。
- 测FPS或冷开前，先确认同机没有别的产品进程，子代理并发会让数字失真。
- 工具层会把`\\`压成`\`：Python里的Windows路径用`chr(92)`拼，脚本写文件用`newline='\n'`。
- 文件含NUL字节时，grep要加`-a`。
- worktree里普通`git status`会因kaiju目录联接报错，要加`--ignore-submodules=all`。
- 子代理可能被服务方内容过滤或网络断开打断。用SendMessage让它从中断处继续即可，上下文还在。续派后TaskStop无效，要停只能发消息。
- 施工表“下一步”行写的就是合入条件；每合入一项，就更新施工表对应段落与状态行。
