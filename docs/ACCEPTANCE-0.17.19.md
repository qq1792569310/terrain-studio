# 0.17.19／R40 Game TXAN完整消费限定验收

2026-10-29，[根功能汇总](../tmp/r40-game-txan-20261029/root/functional-acceptance-r0.json)确认本轮限定门通过：CPU与fresh race各27主75直接子／四包16组、唯一486点GPU、0.17.19产品、公开维护／暖恢复／Save1、26成员独立审计、同EXE新PID冷开Save0、两张产品PNG与两次StrictStop。最终CPU／race／GPU／产品／输入侧车及HTTP实际来源均为clean **3af9b8a1b9cf06c33a8cfb6e2762beb8cf929e8e**；后置维护提交不替换实际来源。

[清理](../tmp/r40-game-txan-20261029/root/cleanup-result-r0.json)及[收口复核](../tmp/r40-game-txan-20261029/root/closeout-input-check-r0.json)随后通过。本报告只闭合R40限定范围，完整War3真实渲染目标仍active／fullGoalComplete=false，KKWE真实编辑未启动；当前阶段只见[施工顶部](CONSTRUCTION-PLAN.md#当前状态)。

## 限定实现与实际来源

[R40合同及日期更正](R40-GAME-TXAN-PLAN.md)沿既有MaterialDomain1选择TXAN的逐f32选点、比例、KTAT／KTAS四mode与KTAR Slerp／SQUAD，同步每轨时钟、presence、Equivalent／publication proof。既有±0.5中心、R→S→T及矩阵组装核保持；不按NodeDomain猜TXAN策略。Game有限源派生IEEE和大finite UV按实际可信路径进入现snapshot／digest／旧packet／两48B上传及draw，只豁免两道内部结果门，raw／外部World／Camera／完整来源／lease门保持。Stage0实际采样，Stage1上传identity但descriptor关闭；未新增shader／SPV或第二stage能力。

M3Full只包旧M2 material摘要，外层S1／N2不变，material source／cache同步v3；ParseABI2／ClassicABI1、Legacy0保持。同raw物理FX共享不拆，pureFX不套M3／S1，无旧M2暖迁移alias。普通、mixed和真正岸浪资源贯通原作者事务、Scalar／publication、暖恢复与保存冷开；无新公共API、State、DTO、controller、clock或矩阵／UV readout。

| 来源层 | 实际记录 |
|---|---|
| 首实现／首次type | clean 738de6fd8f28f558befb498aac50ce625e724aad；首次类型失败保原。 |
| 类型修复／types-r1／首次CPU | clean 2b6462e9b813f53c495df588854dccf45a1c6ad9；types-r1四包通过，首CPU四新子失败保原。 |
| 最终功能／产品／侧车 | clean 3af9b8a1b9cf06c33a8cfb6e2762beb8cf929e8e；最终CPU和race各重新编译四包，未捏造独立types-r2结果。 |
| 本报告维护 | 只改报告及两入口，不重建、不替换真实构建与功能来源。 |

[生产构建回执](../tmp/r40-game-txan-20261029/root/product-build-r40-product-r0/build-result.json)记录[EXE](../bin/0.17.19/3af9b8a1b9cf06c33a8cfb6e2762beb8cf929e8e/r40-product-r0/terrain-studio-kaiju-v3-0.17.19.exe)21133824B、ticks639288331162125683；CLI／PE／应用同为0.17.19，AMD64／PE32+，副本逐字节相等。[输入与审计侧车构建](../tmp/r40-game-txan-20261029/root/input-tool-build-r0/summary.json)同源，产物6522880B、ticks639288331389314078。

工具为Go1.26.0 windows/amd64与x64 GCC；[实际环境](../tmp/r40-game-txan-20261029/root/tool-environment-r0/summary.json)及构建回执记录本轮task telemetry目录与off。生产child cache实际为tmp/tool-cache/go-build及tmp/tool-cache/gopath/pkg/mod，不能写成owner准备环境的bin/_cache；生产GOTMPDIR在本版verification/r40-product-r0/go-work，随后按精确清单删除空目录。未计算文件hash。

## 首次失败、更正与集中验证

[首次types-r0](../tmp/r40-game-txan-20261029/b/runs/r40-types-r0/summary.json)中mdx／sceneimport通过，render新测试误读不存在的SampleSerial字段，app新测试把effectModel值与nil比较，造成编译／类型错误；未执行测试函数。两处接线修复后[types-r1](../tmp/r40-game-txan-20261029/b/runs/r40-types-r1/summary.json)四包通过。

[首CPU-r0](../tmp/r40-game-txan-20261029/b/runs/r40-cpu-r0/summary.json)16组12.2009402s，25/27主、71/75子通过，非超时，旧23主53子及C新旧均通过。四新子失败来自：把RIBB-only pub源交给要求PRE2的helper；将HTTP原76B两层材质误当单层／Layer1；在两条rigid20 entry间错误期待矩阵继承。[归因合审](../tmp/r40-game-txan-20261029/root/cpu-failure-audit-review-r2.json)、[正式更正](../tmp/r40-game-txan-20261029/root/formal-correction-review-r2.json)与[修复源审](../tmp/r40-game-txan-20261029/root/repair-review-r2.json)据原wire修正真实RIBB Publish/Freeze、可见Layer2／隐藏3及新default子选既有slot5，先核单24B kind0再核同entry继承；原产品entry reset、旧helper及已过C测试保持。

r0原件全部保留。[独立递归diff](../tmp/r40-game-txan-20261029/root/oracle-diff-review-r2.json)确认新版CPU-r1只改8项Consumer元数据，20数学Cases、21 Consumer的raw／数学bits／Time不变；HTTP-r1只改policy／notice／scope三处，所有HTTP成员raw不变，GPU继续r0。功能前冻结[CPU-r1](../tmp/r40-game-txan-20261029/a/cpu-expected-r1.json)322143B、[GPU-r0](../tmp/r40-game-txan-20261029/a/gpu-expected-r0.json)128635B、[HTTP-r1](../tmp/r40-game-txan-20261029/a/http-expected-r1.json)247061B；C测试继续消费已封[CPU-r0](../tmp/r40-game-txan-20261029/a/cpu-expected-r0.json)321446B，primary与carried来源门同时保持，未从got回填gold。

| 最终门 | 实际结果 | 原件 |
|---|---|---|
| CPU-r1 | 27主75直接子／四包16组全通过，执行11.9325172s | [summary](../tmp/r40-game-txan-20261029/b/runs/r40-cpu-r1/summary.json) |
| fresh race-r0 | 同27/75／四包16组全通过，执行35.1360411s | [summary](../tmp/r40-game-txan-20261029/b/runs/r40-race-r0/summary.json) |
| 唯一GPU-r0 | 1主0子，486确定点通过，执行2.4508207s | [summary](../tmp/r40-game-txan-20261029/b/runs/r40-gpu-r0/summary.json)、[GPU图](../bin/0.17.19/verification/r40-gpu-r0/texture-matrix.png) |

CPU／race固定集是新4主22子＋旧23主53子；未选子不计通过。GPU为512²、单scene／copy，9资产／9对象／9GEOS，q20=0／q24=9，9 model＋4 ground＝13runs、1728B。P0–P3、P4和P8六个9×9确定patch合486点；另P5–P7只核实际上传／draw／receipt，不设特殊／超未知D3D9 cap的原机RGBA金样。各门时间分别记录，不相加作性能或FPS结论。

## 公开维护、保存与真正新PID冷开

[主流程](../tmp/r40-game-txan-20261029/root/http-main-r0/result.json)沿HTTP同一作者队列完成四态289×7、P1／4096WPM、后继M／Scope／History／UndoRedo、同Doc新Scene暖恢复及完成且Present的新帧。[冷流程](../tmp/r40-game-txan-20261029/root/http-cold-r0/result.json)打开保存副本，核最终redone／P1及完成且Present的新帧。实际采用新c/http-r1/run.py，旧四PS与三个parent严格来源门保持。

三模型各增508B至1753／1973／2368B，新4×4 TGA82B；26总／24正文／2内部、原18正文与8作者保全。MTLS0原两层完整保留，Classic共4层，GEOS mat1的Layer2可见／3隐藏，RIBB仍原mat0两层；mixed为RIBB-only，Ready才同时有PRE2／RIBB。独立CPU／GPU minimal合法Layer1保持。公开Scalar仍只观察Geoset0／Layer0，不冒HTTP Layer2数值或capture同样本逐对象矩阵bits；目标层数学与实际纹理由直接CPU／GPU、新帧及图像分层承证。

| 实际图像 | 身份与大小 | 原件 |
|---|---|---|
| 主暖恢复后 | PID226528，revision4／sample434，1280×780，566931B | [recovered.png](../bin/0.17.19/acceptance/r40-http-main-r0/recovered.png) |
| 同EXE新PID冷开 | PID227808，revision1／sample230，1280×780，567020B | [cold.png](../bin/0.17.19/acceptance/r40-http-cold-r0/cold.png) |

根已逐张查看上述两图及GPU图。冷进程的真实创建FILETIME为134377101256443330，与主134377100085890609不同，服务session／Doc也重新建立；旧Ready／State接纳不代替新帧。主Save1产出[saved.w3x](../bin/0.17.19/acceptance/r40-http-main-r0/saved.w3x)140273B，冷Save0。[独立26成员audit](../tmp/r40-game-txan-20261029/a/save-audit-r0.json)确认logicalWritten与ByteChanged分别都只有W3E／WPM，W3E等redone、WPM等P1，DOO原8作者／特殊尾／512B前缀和全部未写正文保持。

同轮跨Doc仍逐一核32字段：R005无差；R006仅Asset／ModelSourceKey不同；R008仅ModelSourceKey不同且Asset相等，各Doc真实播放Handle／Asset／Source匹配，未扩大允许集。[主StrictStop](../tmp/r40-game-txan-20261029/c/http-r0/stop/main-r0/summary.json)与[冷StrictStop](../tmp/r40-game-txan-20261029/c/http-r0/stop/cold-r0/summary.json)均按真实PID／创建／镜像／系统及服务session严格身份通过；不冒正常GUI Close或device-loss。

## 清理、保留与未证范围

根[精确清理](../tmp/r40-game-txan-20261029/root/cleanup-result-r0.json)删除本轮19个test EXE共499287956B及9个空go-work目录，非递归；测试二进制已不存在，保留summary、命令及原日志。[保护接续](../tmp/r40-game-txan-20261029/root/protected-carry-forward-r0.json)确认旧115件＋本轮14件为129条唯一保护路径，历史29件r0原件另按完整索引保持；[收口复核](../tmp/r40-game-txan-20261029/root/closeout-input-check-r0.json)核199条输入元信息，当次tmp统计17644052B，在32MiB内。R37此前被拒清理26项／删除0的边界保持，未触碰或重试。

未运行未选CPU子、整仓／FW全套、旧大GPU／FPS矩阵、正常GUI Close／device-loss或原Game配对逐像素矩阵。原机FP／FTZ／DAZ／异常／NaN payload、矩阵full-store末位、未知D3D9 cap下特殊UV颜色、40B tuple完整历史及完整1:1仍未证；天气Game实际创建输入保原分域。M18尚未补交，不重问、不作共同前置。本轮不授R41实现；后续仍先做具名原生渲染差分源审，KKWE未启动。
