# 0.17.47 限定验收：显式原生DNC日时

2026-10-31。按根本次三文档维护授权收口；[R73合同](R73-NATIVE-DNC-TIME-PLAN.md)与原37路径实现检查点保留，根后续仅解冻两sceneimport路径修冷分配目录，实际阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。CPU／fresh race分批有效集合、独立GPU、实际产品、真实HTTP作者／暖恢复／Save审计及同EXE新PID冷开已通过本轮限定门。原失败和真实来源保留，完整War3 1.27视觉未完成，KKWE真实编辑未启动。

## 实际改动与产品来源

标准DNC从真实Terrain／Unit两源一次解析、Game专用LITE根冷编译，沿同HMODEL的原生置钟／LIGHT reader、Game节点算术及各自hint采样。现`terrain.view`增加显式`TimeOfDayHours`，沿原`0<=h<24`、位型no-op、环境CAS及与Fog／ShowBlight的原子组合；不生成自动世界昼夜钟。独立global取原`publishEffects`最终返回的实际`ModelFrameInput.GlobalElapsedMS`，每个真实sample冻结双槽snapshot；普通playing更新GLBS，不逐tick递增EnvironmentRevision。

双槽先形成完整候选，再沿同owner接纳；一槽失败不改前态。同输入只Reframe，暖恢复深克隆可写state并保原hint／no-write，冷新Doc仍12h／独立global0。方向消费原`(0,0,-1,1)`仿射点含平移，唯一XYZ→XZY后交renderer既有设备等价归一化；Terrain／Unit／Unshaded沿同帧uniform消费。冷／热分配继续接原quote／typed visitor／receipt，DNC与scalar／RIBB合守原工作上限。未新增任意灯setter、Game VM、GUI控件、shader／SPV或保存成员。

原实现检查点、r0 CPU／race／GPU及[r0构建](../tmp/native-render-resume-20261031-r73-r74/root/product-build-r0/build-result.json)来自`e8ccef2ac25aa7fb23d1fd701ace105d0749a7dd` clean，r0 EXE21613568B／UTC ticks639290124225459257。真实Open暴露冷收据缺陷后的[r1实际构建](../tmp/native-render-resume-20261031-r73-r74/root/product-build-r1/build-result.json)来源为同HEAD加当时五项dirty：`internal/sceneimport/dnc_resources.go`、`internal/sceneimport/dnc_time_r73_test.go`两Go，以及README／CONSTRUCTION／新ACCEPTANCE三文档；不是e8ccef2 clean。

r1实际EXE为`bin/0.17.47/e8ccef2ac25aa7fb23d1fd701ace105d0749a7dd/r73-product-r1/terrain-studio-kaiju-v3-0.17.47.exe`，21613568B／UTC ticks639290129630150235，CLI／PE／RC为0.17.47，AMD64／PE32+。`source.preserved=true`只说明本次构建前后来源保持；产品选源按路径／大小／mtime核对，实际go-work与requested相同，不计算文件hash。后续验收提交或维护内容不得替换该实际来源，r0产物保留不覆盖。

实际r1 Go构建argv为`build -trimpath -buildvcs=false -ldflags "-linkmode=external -s -w -H=windowsgui" -o bin/0.17.47/verification/r73-product-r1/terrain-studio.compiled.exe ./bin/0.17.47/verification/r73-product-r1/main-package`；工具绝对路径、冻结主包／RC和输出原件见上述build-result。构建只核CLI／PE，产品功能另由真实运行承证。

## 固定CPU／race与独立GPU

固定五包九整主／四直接旧子／13终态，CPU与fresh race均r0首过；修复后仅sceneimport两整主／两原直接子／4终态定向复验，均exit0。最新有效集合仍13终态，按原13与定向4分批来源使用，不是修复后重新整跑13，也不把重复的4条计成17个独立用例。六新主不增T.Run，旧两主各两子完整保留；未跑无关整仓或旧大矩阵。

| 门 | 实际原件与范围 |
|---|---|
| CPU | [r73-cpu-r0](../tmp/native-render-resume-20261031-r73-r74/root/runs/r73-cpu-r0/summary.json)13／13，执行5.7864834秒、编译另记；[target-r1](../tmp/native-render-resume-20261031-r73-r74/root/runs/r73-cpu-target-r1/summary.json)定向4／4首过，sourcePreserved=true |
| fresh race | [r73-race-r0](../tmp/native-render-resume-20261031-r73-r74/root/runs/r73-race-r0/summary.json)13／13，执行11.3113235秒、编译另记；[target-r1](../tmp/native-render-resume-20261031-r73-r74/root/runs/r73-race-target-r1/summary.json)同4／4首过，sourcePreserved=true |
| 独立GPU | [r73-gpu-r0](../tmp/native-render-resume-20261031-r73-r74/root/runs/r73-gpu-r0/summary.json)：actualGPUExecuted=true，`TestR73DNCTimeGPU`首过，1scene／1copy／3点，执行2.8363404秒，编译另记；直接A／B纯核消费不经本次冷目录修复，保原e8ccef2 clean来源，未重跑 |

实际先以`go test -c -o`分别编译下表五包，race模式另带`-race`，再用`go tool test2json -t -p`执行冻结test.exe，均`-test.v=test2json`、`-test.count=1`及原件记录的本组剩余timeout。完整工具路径、逐条argv、工作目录、编译／执行日志和前后来源在各summary的`commands`／`runs`中，不把编译时间与函数时间相加。

| 包 | 实际`-test.run` |
|---|---|
| `internal/war3/mdx` | `^(TestR73DNCClock\|TestR73DNCGame)$` |
| `internal/observe` | `^TestR73DNCTimeTransport$` |
| `internal/sceneimport` | `^(TestR73SceneImportDNCTime\|TestR70SceneImportDNCGameColor)$` |
| `internal/app` | `^(TestR73DNCEnvironmentOwner\|TestR67TerrainViewFogControl)$` |
| `internal/render` | `^(TestR73DNCTimeRenderConsumers\|TestR70DNCColorConsumers)$` |

target-r1实际argv为`test -json -count=1 -run "^(TestR73SceneImportDNCTime|TestR70SceneImportDNCGameColor)$" -timeout=180s ./internal/sceneimport`，fresh race在包参数前另加`-race`。此两次与r1构建同为e8ccef2加两Go／三文档dirty，前后来源保持不等于clean；没有借文档变更要求重跑其它产品消费者。

CPU覆盖真实置钟与hint／geometry-free LITE roots、双源MPQ公开Prepare及同源一次冷编译、typed HTTP／MCP输入、独立global与双槽失败原子性、同输入Reframe／暖clone及同帧renderer来源门；这些离线断言不代替真实HTTP生命周期。环境实际GOTELEMETRY=off、GOPROXY=off、GOENV为空off结果；各run独立verification工作槽及实际环境原件保持，不扩大为全cache观察。

[唯一事前表](../tmp/native-render-resume-20261031-r73-r74/b/gpu-expected-r0.json)保持6774B／UTC ticks639290101604091151；旧R70独立表仍只供旧主，不从got回填。[GPU回执](../bin/0.17.47/verification/r73-gpu-r0/dnc-time-receipt.json)在0h／独立global1500采样，实际控点与事前值精确一致：

| 消费者 | 像素 | 实际RGBA |
|---|---|---|
| Terrain | `(130,143)` | `[204,0,0,255]` |
| Unit受光 | `(256,240)` | `[0,0,204,255]` |
| Unit真实Unshaded | `(128,240)` | `[255,255,255,255]` |

容差`[1,1,1,0]`，目标方向含非零平移，区分固定12h、w0丢平移及global0隐藏Unit等反例。根已查看[实际一图](../bin/0.17.47/verification/r73-gpu-r0/dnc-time.png)；`NativePixelGold=false`，不是原机配对像素或零售逐帧一致证明。

## 输入修复、真实Open失败与最终HTTP

本轮输入侧车r0在generate阶段exit1，原件[失败记录](../tmp/native-render-resume-20261031-r73-r74/root/input-tool-run-r0/failure.json)及所链stdout／stderr保留：`完整名称覆盖未闭合：3`。新增两个MDL与WorldEditData未同步listfile，属于工具输入装配缺项；在新r1侧车／输入槽补齐，原槽与事前表不覆盖。该工具修复不触发产品重验，不能与后述真实Open产品缺陷混为一项。

[r1输入生成](../tmp/native-render-resume-20261031-r73-r74/a/input-generation-r1.json)及[运行前独立审计](../tmp/native-render-resume-20261031-r73-r74/a/input-audit-before-r1.json)passed：派生图153651B，29成员／8普通对象／512B前缀；相对R72仅新增两MDL与WorldEditData并改Misc，WorldEditData其余字节保持，两槽合法同指unit源以观察地面GLBS。原地图、R72输入与作者数值expected保持，未从hour伪造global。

首次真实[main-r1 Open失败](../tmp/native-render-resume-20261031-r73-r74/b/http-r1/invoke/main-r1/report/failure.json)，尚未进入日时或作者动作，错误`模型冷分配身份不可比较/为空`。隐藏灯的`make([]DirectionalLight,0)`可有非nil zerobase但cap为0；C误登记零字节冷分配，实际app收据门正确拒绝。这是产品真实接线缺陷；只改dnc_resources按cap非零登记真实backing，并在同一R73整主的冷visitor断言拒零字节，不放宽app门／不增主。旧r0三门通过不能替代此Open门；根已按[修复补授与重启来源](../tmp/native-render-resume-20261031-r73-r74/root/http-repair-addendum-r1.json)停止失败PID269692并保原失败，完成上述定向CPU／race及r1重构建。

修复后[main-r2](../tmp/native-render-resume-20261031-r73-r74/b/http-r1/invoke/main-r2/report/result.json)PID249104／Doc`a9b751639a3d61028ea68e1cf98e4308`，26事件完成、Save1。公开Pause／global1500、日时与Fog同次接纳、12h／0h、位型no-op、旧环境CAS拒绝及坏Fog＋hour原子拒绝均通过；光见证取实际完成／呈现capture票据，不借前后状态或PNG变化替代。

| 实际HTTP图 | hour／控制代 | capture global／sample | 地面ROI平均RGB |
|---|---|---|---|
| [12h红](../bin/0.17.47/acceptance/r73-main-r2/hour12-red.png) | 12／3 | 1500／151 | `[139.58833333333334,0,0]` |
| [0h蓝](../bin/0.17.47/acceptance/r73-main-r2/hour0-blue.png) | 0／4 | 1500／210 | `[0,0,39.82388888888889]` |
| [playing暗](../bin/0.17.47/acceptance/r73-main-r2/playing-dark.png) | 0／4 | 2011／440 | `[0,0,0]` |

三图ROI均`[610,540,670,570]`／1800像素、camera2、FogNone；蓝与暗保持同hour／EnvironmentRevision／camera，普通playing独立global跨2000后真实GLBS使地面变暗，不每tick新增环境控制代。暗图capture前读global2009、实际票据2011、后读2015，报告采用票据2011。每图均有同身份完成／呈现时间及重复服务PNG与文件字节核对，`nativePixelGold=false`。

公开Stamp／Undo／Redo分别产生作者Revision2／3／4与sample550／597／638完成新帧；同Doc暖恢复Scene1→2，保hour0／global900／EnvironmentRevision6及实际作者状态，[恢复图](../bin/0.17.47/acceptance/r73-main-r2/recovered.png)另有强Fog，不要求暖冷全图相同。Save1写出独立副本153808B；[保存独立审计](../tmp/native-render-resume-20261031-r73-r74/a/save-audit-r1.json)passed，29成员＝27正文＋2内部、8普通对象／512B前缀，logicalWritten与正文byteChanged均仅W3E／WPM。metadataByteChanged仅`(attributes)`，单列元数据、不冒独立重算checksum；四项本轮派生输入完整保留，全部保存正文与独立expected相符，DOO／特殊尾保持。

[cold-r1](../tmp/native-render-resume-20261031-r73-r74/b/http-r1/invoke/cold-r1/report/result.json)使用同r1 EXE，新PID261008／新Doc`6f791d7d05ad2f7b36834a4addfa28fb`，8事件完成、Save0。小时冷回12／环境代1，首HTTP实际观察global222，`coldSeedGlobalDirectlyObservedClaim=false`；随后公开Pause／global0及1500重放通过，[冷红图](../bin/0.17.47/acceptance/r73-cold-r1/cold-dnc-red.png)在global1500的ROI同`[139.58833333333334,0,0]`。constructor的冷global0由CPU承证，不能把HTTP222或显式重放0冒成种子时刻的直接观察。

根已通过[图像与停止复核](../tmp/native-render-resume-20261031-r73-r74/root/image-review-r0.json)实际查看GPU1＋HTTP5共六图。失败[main-r1](../tmp/native-render-resume-20261031-r73-r74/b/http-r1/stop/r73-main-r1/summary.json)PID269692、成功[main-r2](../tmp/native-render-resume-20261031-r73-r74/b/http-r1/stop/r73-main-r2/summary.json)PID249104及[cold-r1](../tmp/native-render-resume-20261031-r73-r74/b/http-r1/stop/r73-cold-r1/summary.json)PID261008均controlled_stop，identityMatched／serviceSessionVerified=true；不冒正常GUI Close或device-loss。

## 保留边界

本轮未运行无关模型／旧雾／天气／材质大矩阵、原机配对像素、性能／物理Go heap或driver峰值、正常GUI Close或device-loss。显式原生日时已接产品源码，自动世界日时／DayLength／Game VM仍未实现；一般LITE的同实例初始化／类型桥及衰减reader、PREM实际装配、附件／父RenderMode等仍按R17具名边界保留，不要求重索已闭整组证据。

[本轮tmp统计](../tmp/native-render-resume-20261031-r73-r74/root/tmp-usage-r0.json)为617文件／17914176B，约17.0843MiB＜256MiB，不含公共cache与bin产物。清理未尝试／删除0，旧拒清不重试，清理仍未闭。本轮仅完成显式DNC日时模块的限定验收；下一步按R17独立余项推进完整原生视觉，完整目标未完成，KKWE真实编辑尚未启动。
