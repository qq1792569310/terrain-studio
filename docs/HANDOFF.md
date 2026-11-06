# 开发接续交接（2026-11-06）

同日用户要求继续后已复工，停工时四个分支和本轮去内存预算实现均已合入。最新六个失败父测试已定向修正；实际构建、实图结果、剩余项和子代理状态以[施工表](CONSTRUCTION-PLAN.md#当前状态)为准。本文保留接手工具和已知边界，不另立进度入口。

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

2026-11-06用户另定：**内存不作预算限制，只做优化降低**，不因内存计量拒绝、阻塞或推迟打开、编辑、渲染（施工表“去内存预算”）。

长期禁止：不读、不改、不移动、不删除`config.json`；原地图只读；日志与临时件只放`tmp/`，EXE、PNG、SaveAs副本只放`bin/0.17.52/`；不改Kaiju／libs gitlink；暂停中的旧worktree（r79-prem、r83b、r85、r86、r87、r89等）不在清理范围。根只做调研、计划、文档、分派、审查、集中测试与串行合入，不写产品功能。

## 2. Git与构建

| 项 | 现状 |
|---|---|
| 主线 | 去预算与整湖热点修复合入fd68b9d；后续维护提交不替换产品来源。最新状态见施工表，未推送 |
| 本轮正式EXE | m30 = fd68b9d，路径`bin/0.17.52/fd68b9ddbe77ffacddbd7f98c9b34406ef148d26/edit-batch-m30/terrain-studio-kaiju-v3-0.17.52.exe`；m27 = 790331e为去预算前基线，m29 = 20715d7为首轮五图来源。构建记录在`tmp/edit-batch-20261105/accept/build-edit-batch-m30/build-result.json` |
| 构建 | `pwsh -NoProfile -File tmp/edit-batch-20261105/accept/build.ps1 -RunName edit-batch-mN` |
| 环境 | `export WT_NAME=<名>; source tmp/edit-batch-20261105/env.sh` |
| worktree | `bash tmp/edit-batch-20261105/new-wt.sh <名>`建`codex/<名>`。清理先核合入与改动，非递归拆`third_party/kaiju`联接后移除本轮worktree，保分支；现行证据目录保留。`rm-wt.sh`还会删除对应temp与verification，不可直接套用于仍有被引用证据的目录 |
| 审计 | `bin/0.17.52/verification/root-batch/audit.exe <原> <存> <out.json> <期望成员,逗号分隔>`（898799b后已重编，可读doo 7/11） |

## 3. 停工时未合入的分支（已全部合入）

停工时的四个分支复工后均已合入主线：open-speed2（56718d5，续做51a26de）、bigmap-fps第三轮（f972228）、test-green（eb84ed5）、admission-wait续（afb8277）。test-green整文件删除的12个render测试都只钉旧快照：R58–R61首次失败在3213a43、R56在6ced782、R45／R47在1cf53d5，都是有意改动后的旧断言，不是回归。各分支结论见[施工表](CONSTRUCTION-PLAN.md)。

## 4. KKWE读回测试（R90 G12）

历史工具和记录在`tmp/kkwe-readback/`，副本与截图在`bin/0.17.52/acceptance/kkwe-readback/`。`kkwe.ps1`和`readback.py`曾使用Win32／ctypes驱动，保留为历史资料；当前桌面交互只由根使用官方Computer Use。官方控件树／截图失败后，不恢复这些旧自动化作为绕过路径。CLI仍可用`KKWE.exe -loadfile <bin下副本>`启动；原图只读。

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

结论：这批样本里，KKWE能读回V3写出的地形、装饰物、单位、区域、镜头、起点与地图尺寸，另存后地形编辑保留；确认的V3缺陷是`region.edit`接受任意AmbientSound。修复已合入790331e：新值限于空串或同图w3s声音名，原区域未改值保全。d5fad07自建EXE的HTTP拒绝／保存／新进程冷开已过（[记录](../tmp/edit-batch-20261105/accept/region-sound-r0/http-r0.json)）。根用KKWE打开新刷刷刷副本，日志和标题确认载入；Computer Use控件树不可读，截图响应丢失／超时，未执行保存，故KKWE保存成功仍未验证（[受阻记录](../tmp/kkwe-readback/region-sound-r0/result.json)）。测试进程已结束、测量锁已释放，不以HTTP通过代替KKWE保存验收。

## 5. 既有范围遗留（本轮未实施）

1. **两处war3map.j改写仍在现有产品中。** V3现在会改写两处脚本：
   - `map.resize`／`map.bounds`改写`SetCameraBounds`（[INTERFACES:64](INTERFACES.md)）；
   - 移动起点时改写`DefineStartLocation`（[INTERFACES:326](INTERFACES.md)）。

   这两处属于用户11-06划出范围的“游戏脚本”。KKWE另存时会按w3i重新生成`SetCameraBounds`和`DefineStartLocation`，数值与V3所写相同（§4）。后续范围收缩应只保w3i与Units.doo作者结果、使war3map.j保原字节；当前去预算批次未修改这两条产品路径，不将它们作为本批验收的阻塞项。
2. **既有单位／物品、区域、镜头、地图尺寸W3I能力。** 这些在11-06以前已按用户要求实现。当前保留已有能力，只推进地形预览与编辑所需部分，不扩游戏配置、脚本同步或游戏运行时。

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
  - `nomem-integrated.py <exe> <map key> <tag> [--full]`：新进程冷开、真实PresentedFrames／进程内存、一笔、全点Undo／Redo；`--full`补recover、截图、SaveAs、独立审计与新PID冷开。不死武夫显式开135，岸格[160,169]应改100933点。
  - `nomem-compare.py <m27 exe> <m29 exe> <tag>`：复用上一工具串行交替；LostTemple／梦之神域各两对，两慢图及整湖各一对。先取`measure-lock.sh`锁，确保其它编译／测试／产品和KKWE结束；比较同阶段Private及PeakPrivate，不能把恢复／保存的额外峰值混入笔画对照。
- 能力门普查：`tmp/edit-gate-census-20261105/census-r1.py <map key> <exe> <tag>`。
- 只读检查工具在`bin/0.17.52/verification/root-batch/`：
  - `w3escan`：地形集、崖表、坡道与水点数；
  - `w3epal`：地面／崖表及每行引用点数；
  - `mpqpeek`：成员头字段（BLP1、TGA、W3do）；
  - `jdump`。
- 等“维护收敛”要看`TerrainOrder`连续几秒不变；`DerivedDirty`只在保存后清零，不能拿来判断。
- 测FPS或冷开前，先确认同机没有别的产品进程，子代理并发会让数字失真。m27／m29五图首轮四图改善、整湖回退；后者已由m30修复并集中复验，最终原件`accept/nomem-lake-final-summary.json`。不重复已过矩阵，也不把三张未在m30重测的大图数字改写成新来源。
- 整湖诊断沿现`profile/open2/profile_hook.go`通过overlay注入，入口`accept/nomem-lake-profile.py`，原件`profile/pprof-lake-nomem-r0`。诊断耗时不代正常运行；原件已确认PlanMaintenance累计约5.06s CPU、资格检查3.72s、最终寻路绑定0.75s，这些调用包含关系不能相加当作独立墙钟。
- 工具层会把`\\`压成`\`：Python里的Windows路径用`chr(92)`拼，脚本写文件用`newline='\n'`。
- 文件含NUL字节时，grep要加`-a`。
- worktree里普通`git status`会因kaiju目录联接报错，要加`--ignore-submodules=all`。
- 子代理可能被服务方内容过滤或网络断开打断，优先用SendMessage续接。2026-11-06再次恢复时，四个原ID均返回“找不到活动任务”；已用ReadSessionContext恢复编辑路径、地形调度和区域环境音的交接，模型帧一路恢复超时，按现有brief接续。保留原worktree、分支与未提交改动，由四个接续代理实施；实际状态以施工表和当前工具回报为准，旧metadata的running不代表任务仍存活。
- 施工表“下一步”行写的就是合入条件；每合入一项，就更新施工表对应段落与状态行。
