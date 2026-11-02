# R86al 驻留调查与 R86am／R86an／R86ao 限定验收

2026-11-03。本批保存驻留调查、三lane实现和轮内广播门修复的限定检查点；加载及无效capture样本改善，Private／稳态／编辑时延目标尚未全面达标。唯一阶段见[当前表](CONSTRUCTION-PLAN.md#当前状态)，总体goal active，原图Save0。

## 来源与独立检查

本维护worktree基线9f8d616已合C／D。组合诊断／首轮正式actualsource为 `150e29601b524916751280a5325c60a2eda01ae3`；最终仅加普通loading=false不广播的修复，构建／最后三笔编辑actualsource为 `fb6a5b02012b28a8914e8463443c2d9f653b0bae`，不把150e的冷开／PNG／计数改挂最终源。旧69ade14正式／自然及早期证据保原来源，版本0.17.52、第三方、原nul及暂停旧worktree保持。

| lane | 实现／验证来源与限定范围 | 已归档原件 |
|---|---|---|
| R86al before诊断 | f604f52＋11个诊断映射；prepare3640941仅文档差、产品69ade等价。首次构建／四phase／离线回放均成功，issues0、pendingFree0，非新production | [构建](../tmp/r86al-residency-20261103/memory-build-diag-r0.json)、[会话](../tmp/r86al-residency-20261103/memory-diag-r0.json)、[回放](../tmp/r86al-residency-20261103/replay-diag-r0.json)、[26件冻结输入187593B](../tmp/r86al-residency-20261103/lanes/r86al-before/root-archive-receipt.json) |
| [R86am](R86am-MPQ-READ-PLAN.md)冷cliff客户端scratch | 5450818 clean，CPU／race各11父55含父PASS、首遍exit0，无FAIL／SKIP／DATA RACE或修复；仅具体Client冷普通cliff，map／sidecar／model／ground编码源及热编辑原路 | [正确性](../tmp/r86al-residency-20261103/lanes/r86am/r86am-mpq-read-20261103/verification-summary.json)、[13件147002B实际归档](../tmp/r86al-residency-20261103/lanes/r86am/root-archive-receipt.json) |
| [R86an](R86an-PRE2-SNAPSHOT-PLAN.md)PRE2目录复用 | d272653，CPU／race各9父0子、首遍exit0；完整WarmClone链的目录复用，不冒整帧或全部内存 | [21件46677B实际归档](../tmp/r86al-residency-20261103/lanes/r86an/root-archive-receipt.json)、[三值／中位对照](../tmp/r86al-residency-20261103/pre2-benchmark-comparison.json) |
| [R86ao](R86ao-BOOTSTRAP-IDLE-PLAN.md)安装后scope等待 | f50fbf6，CPU／race各7主46子，首遍四命令exit0；仅当前代bootstrap且scope未ready接既有≤16ms可提前wake idle，保send／installation原唤醒，不改FW或跳有效drawings／全loading sleep | [12件执行原件131786B实际归档](../tmp/r86al-residency-20261103/lanes/r86ao/root-archive-receipt.json) |
| R86ao轮内loading门修复 | 371f01b／结果13d146f，app原4父CPU／race各4主43子、首遍两命令exit0；普通事件仍接纳、loading=false不关闭／新建renderWake，未重跑nativehost三父／GPU | [10件119220B含清单自身](../tmp/r86al-residency-20261103/lanes/r86ao-wake-fix/root-archive-receipt.json) |

组件正确性按各自source保留，不拼成一次组合完整矩阵；实际GOENV为空、进程设置off，GOWORK／GOTELEMETRY off及原TEST目录按各原件记录。before26件187593B、after31件204774B冻结诊断输入已分别实归档[before](../tmp/r86al-residency-20261103/lanes/r86al-before/root-archive-receipt.json)／[after](../tmp/r86al-residency-20261103/lanes/r86ao-after-inputs/root-archive-receipt.json)，后者含清单自身；各实际执行wt／source／env／UTC不被维护提交替换。

B原交接声称13件含清单，但files数组实际仅12项；根按数组复制12件131786B后清wt，遗漏原清单自身，已单独向用户说明。[root-derived-correctness-list](../tmp/r86al-residency-20261103/lanes/r86ao/root-derived-correctness-list.json)仅据receipt派生索引，非原清单，不回填原字节／时间，不称13件或原索引完整；12件执行原件保留，不因此重测正确性。

## R86al before证据与分域

[postprocess-r0](../tmp/r86al-residency-20261103/postprocess-r0.json)只对旧69ade自然allocs作两inuse及一MPQ调用树后处理，3项exit0，无新运行／GC。far inuse约268.53MB，ReadBuffer64.37MB／TGA22.11MB／newTerrainSurface20.16MB是采样且含未回收、最多滞后2GC，不等精确live或已证泄漏。旧正式309904在sample9181后的idle WinPrivate约1.49GB也仅一次时点。

根[停止旧正式309904](../tmp/r86al-residency-20261103/prior-formal-stop-r0.json)及[停止before诊断310976](../tmp/r86al-residency-20261103/diag-r0-stop-cleanup.json)均核EXE、WaitForExit，仅各自ownbase60,657,685B精确移除。before工具16MiB事件区及诊断序列化另有成本，不能冒产品常驻。

| before phase | 期末尚未返回Free的API申请 B | 匹配scene B | scene外 B | capture／空包 |
|---|---:|---:|---:|---:|
| empty | 235,216,256 | 0 | 235,216,256 | 2／2 |
| loaded | 334,464,000 | 99,247,744 | 235,216,256 | 99,571／99,565 |
| reopened | 320,566,976 | 85,350,720 | 235,216,256 | 94,213／94,210 |
| far | 355,281,728 | 120,065,472 | 235,216,256 | 27／22 |

固定235,216,256B含旧swapchain/renderpass、光深／透明／UI等提前建立的scene外附件；scene匹配首开约99MB／远景120MB，不与其、GoSys或Windows Private相加成物理resident。成功API申请的AllocationSize与Free返回量不等物理resident／driver库存／Private。before每phase仅1 model page，storage32KiB；目录470 buffer不等470×10库存。详细句柄与固定附件分类沿[R86al已证结果](R86al-RENDER-RESIDENCY-PLAN.md#2026-11-03根首次四phase与回放结果)，不复制一套台账。

空capture99565／94210是真计数，但loaded的pending406／beforeInstall404、reopened均411，不能把约十万轮全按单一状态强归因；far含相机／查询及正常帧，也非纯稳态窗口。before SceneError0／legacy Drawings0不等V3无画面，scene packet／blit／真实swapchain与present链仍使用；FW可选scene-only模式尚未授实现，不据附件存在直接删FW或承诺等量Private下降。

150e的[after诊断构建](../tmp/r86al-residency-20261103/memory-build-diag-after-r0.json)首遍exit0，[四phase](../tmp/r86al-residency-20261103/memory-diag-after-r0.json)完成、[回放](../tmp/r86al-residency-20261103/replay-diag-after-r0.json)首遍completedtrue／issues0。11诊断映射保原输入，新增actual wait计数实际命中且有效packet继续；各phase Drawings／SceneError均0，不冒无渲染。诊断loaded10.781／reopen10.813s不当production速度。

| phase | before capture／空包 | 150e capture／空包／有效packet | bootstrapWait／eventWake／timeout |
|---|---:|---:|---:|
| loaded | 99,571／99,565 | 553／547／6 | 157／1／156 |
| reopened | 94,213／94,210 | 553／548／5 | 158／1／157 |
| far | 27／22 | 35／29／6 | 0／0／0 |

150e的API总量loaded／reopened／far为333,686,080／330,626,624／358,171,520B，scene为98,469,824／95,410,368／122,955,264B，固定scene外235,216,256B不变。计数总差不能全归一处条件，未证明235MB附件可释放或对应Private下降。

| phase | 自然TotalAlloc邻差 before→150e B | snapshotAfter WinPrivate before→150e B |
|---|---:|---:|
| loaded | 6,020,457,016→3,633,817,896 | 1,318,813,696→1,424,920,576 |
| reopened | 5,981,105,304→3,776,884,256 | 1,512,570,880→1,572,524,032 |
| far | 799,445,912→964,531,736 | 1,450,119,168→1,510,772,736 |

[diagnostic-natural-comparison](../tmp/r86al-residency-20261103/diagnostic-natural-comparison.json)保自然整数、前后Win时间／身份；无强制GC。累计分配周转减少不等驻留下降，诊断Private点反而更高；far混正常帧／query／camera，工具也有成本，不能当精确单次相机成本、稳态或泄漏证据，更不能Private减GoSys精确归native／GPU。

## 机制bench与组合after

根[真实MPQ paired bench](../tmp/r86al-residency-20261103/edit-bench-mpq-paired-r0-result.json)actualsource5450818＋仅两维护dirty、首遍exit0；正确性仍5450818 clean。同256KiB成员3次ns/op为ReadSource266310／274795／254061，Buffer213891／181210／181697；B/op为262349／262345／262347对200／200／200，allocs各12对11。独立指标中位266310→181697ns、262347→200B，仅证读取机制，不外推完整cold／Private。

根完整PRE2 WarmClone链bench before3640941仅计划、69ade等价＋唯一冻结overlay，afterd272653原wt clean；前后固定规模一致、均exit0，三次与中位保comparison原件。新少6272B／391allocs（约0.4%bytes／7.15%count），时间区间重叠，不能夸成稳定加速或整帧优化。

150e[production构建](../tmp/r86al-residency-20261103/product-build-r0/build-result.json)readytrue／exit0，[正式观察](../tmp/r86al-residency-20261103/load-product-r0.json)completedtrue；cold12.219／reopen10.359／install6.750s，对旧69ade13.156／11.360／7.266仅单次观察，不作稳定A/B或独占归因。[三PNG](../bin/0.17.52/acceptance/r86ao-load-product-r0/cold.png)及新帧均生成，根实际看cold／far、原视角整体无明显变化，非原机配对／逐像素保证。150e正式远景后编辑前Win（UTC2026-11-02T20:41:44.780）Private1,493,884,928／WS988,258,304／PeakWS1,196,158,976B；旧69ade Private1,554,010,112为不同时点，不能称稳定整体内存改善。

最终[production修复构建](../tmp/r86al-residency-20261103/product-fix-build-r0/build-result.json)readytrue／exit0，actualsource fb6，前后仅??nul、productDiff0／source preserved，不称全工作区clean；EXE为bin/0.17.52/fb6a5b02012b28a8914e8463443c2d9f653b0bae/r86ao-wake-fix-product-r0/terrain-studio-kaiju-v3-0.17.52.exe。本源未重采冷开统计、GPU计数或PNG，仅携带150e证据的原来源，不重挂。

## 编辑保护的功能结果与未决时延

[edit-protection-comparison](../tmp/r86al-residency-20261103/edit-protection-comparison.json)及[Job UTC原时序](../tmp/r86al-residency-20261103/edit-stage-timestamps.json)记录三源各三笔共九笔。输入／7×7局部rect／world／实际CliffID及rules一致，均四成功新帧、9点变化、Undo49点完整7B恢复，Save0，无Redo／Recover。只读小范围查询，未全图扫描。

| source | stamp observed presented三笔 s | Undo observed presented三笔 s | stamp Job UTC从queued至author／apply／presented中位 s | Undo Job UTC至presented中位 s |
|---|---|---|---|---:|
| 69ade control | .891／.860／.922 | .844／.828／.703 | .101850／.154180／.626908 | .595934 |
| 150e initial | 1.047／.860／1.000 | .829／.828／.875 | .135433／.209770／.704170 | .620219 |
| fb6 loading门修复 | .812／1.047／.922 | .812／.875／.875 | .111141／.135547／.712274 | .631955 |

观察stamp中位1.000→.922s、旧.891s，分布重叠且HTTP沿100ms轮询；内部Job UTC的presented尾段仍偏高，不能用轮询粒度抹去。广播门修复只排除普通事件的无用close／make，未证明其是原.109s差的原因。编辑保护目前功能／当前样本完成，性能未完整闭合，不能写“编辑无退化全面通过”；后续应定位实际稳态／编辑帧准备和提交CPU瓶颈，避免无限复测或未经证据改FW初始化。

## 限定结论与保留项

诊断296552、150e正式309404及旧源control302388已分别核EXE停／WaitForExit，仅各自ownbase60,657,685B精确清除（[after诊断](../tmp/r86al-residency-20261103/diag-after-r0-stop-cleanup.json)、[初轮正式](../tmp/r86al-residency-20261103/product-r0-stop-cleanup.json)、[control](../tmp/r86al-residency-20261103/control-before-r0-stop-cleanup.json)）。最终fb6 PID284776保运行及只读base，开发／工具修复wt均已合即受控清理；本维护wt待根审合后清，不称全部工作目录已清。

[final-build-work-cleanup](../tmp/r86al-residency-20261103/final-build-work-cleanup.json)本轮7处Go buildwork NoForce清成功，r86ao-wake-fix-correctness-r0/go-work因权限／隐藏只读OS拒绝保留、未Force重试。加上原r86ak及r86ao-correctness共三处残留；自动审批拒绝仅旧r86ak那次，后两是OS NoForce拒绝，未绕过或重试旧目录。[tmp末次](../tmp/r86al-residency-20261103/tmp-size-final-r0.json)79,236,337B／459files＜128MiB，含当前formal只读base、非连续峰值。

本维护只改本报告及施工表，不动产品／计划／接口／规则／旧报告／工具，不Go／test／run／清理／派生或主树写；config任何read／stat／写及文件hash禁。本批未新增CPUprofile／全仓／GPU fixture／普通FPS矩阵／HTTP编辑Save／失败Open／KKWE；旧失败恢复等仍按原source。保既有优化组合，原图Save0；Private／稳态／编辑时延目标仍未全面达标，总体goal继续active，不把本限定检查点写成全面优化完成。
