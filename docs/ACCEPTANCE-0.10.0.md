# 0.10.0 / R9 限定模块验收报告

2026-10-24，根判定本批**现存 DOO 特殊地形模型冷预览，以及既有 low14 高度编辑的直接局部派生、恢复和保存保全通过**。CPU/race 各 103 个相关主按最后实际来源闭合，真实 Vulkan、窗口、唯一 SaveAs、独立保存审计及同 EXE 新 PID 冷重开均已执行。完整 V3 仍未完成。

执行与裁决属于根；固定 A `v3_math_fresh_sol`、B `v3_render_fresh_sol`、C `v3_integration_fresh_sol`均为 **GPT-6.1 Sol/max**，未派生。C 本次只维护七文档，静态核对文本、链接、长度与 SHA；没有重跑测试、构建、产品、API、GPU、GUI、地图工具或 Git。本报告等待根独立维护提交与封存，不预填其提交或封存 SHA。

## 1. 权威来源与产品身份

本结论依据根的[验收裁决](../tmp/r9-20261024/root-coordination/acceptance-decision-r0.md)及三份实际汇总。所有长度以字节计，SHA 为 SHA256。

| 根记录 | 长度 | SHA256 |
| --- | ---: | --- |
| [CPU/race、GPU、构建与工具汇总](../tmp/acceptance-0.10.0/concentrated-results-final-r0.json) | 71434 | `61cf6075245947ce3346c4dfdb6025ad476119f1445cff81348756008d6835c2` |
| [真实窗口、保存及重开汇总](../tmp/acceptance-0.10.0/window-summary-r0.json) | 52066 | `b5d4d44bb6b9926c190d8a5f6946e4592ac5310ee8c54c61274f6ee6994ccedc` |
| [最终来源与原件保护](../tmp/acceptance-0.10.0/final-protection-r0.json) | 2597 | `536f1d673efb769a86b43626021f56e965649603a6d68811efedd840b6b33466` |

[R9 正式计划](R9-SPECIAL-TERRAIN-PLAN.md)提交为 `b11620cb40d8998f596246ba2d168668cd45d3ee`。A22/B5/C21 共 48 路径，103 个相关主（33 新、70 直接旧）分布于 8 包；精确所有权、API 与逐名选择器保持计划及[根统一清单](../tmp/r9-candidate/root-coordination/unified-plan-r0.json)原记录。开发提交依次为 A `2e94633`、B `7904990`、C `8409d295019da4d78b17a51fb3c9ab80b0982369`；r1 修复为 `cb79613`、`3b25b28`、`41c7f5e1423577bb395bb1765d2dfd2d92539b2b`；r2 两份合同修复为 `7efcd55`、`25915fd8f65118c503bb57ab114b1f0733c2d544`。各模块和修复来源保留，没有推送或新增标签。

实际产品来自 **`41c7f5e1423577bb395bb1765d2dfd2d92539b2b`**：[0.10.0 EXE](../bin/0.10.0/41c7f5e1423577bb395bb1765d2dfd2d92539b2b/r9-production-r1/terrain-studio-kaiju-v3-0.10.0.exe)，17316352B，SHA `6c839cc6484d21e227d5a410225546e93834b77620e9592552527f6c558aff3a`。CLI/PE 文件与产品版本均为 0.10.0，固定版本 0.10.0.0，AMD64、PE32+、GUI subsystem；[构建记录](../tmp/build/r9-production-r1/build-result.json)为 48052B、SHA `ada2f7078736dd55e3ffd98fc5364d45c9017f99be6757e05856736932ea07dd`。

最后合同来源为 `25915fd8f65118c503bb57ab114b1f0733c2d544`；产品构建后的变化只有 `internal/app/special_recovery_test.go`与 `internal/render/cliff_special_test.go`。1996 项实际编译输入长度/SHA 全部保持，未为这两份合同修复重建 EXE 或重跑 GPU。内嵌 Vulkan 加载器为 1.4.362.0、999064B、SHA `1c054539d266d8257105addd5a7cb44dab9d992c9ed1fbdfed5332699af72eb6`；该交付解决缺失加载器，不证明没有适用显卡驱动的机器具备 Vulkan 能力。

## 2. CPU/race 的实际轮次与修复

CPU 与 race 各有 **43@8409d29＋58@41c7f5e＋2@25915fd＝103** 个主的最后实际通过来源；逐名映射在第 1 节根汇总中。所有轮次均 0 skip、源保持；race 未报告竞态。以下两种模式的计数相同，不能将它们相加或写成最终 SHA 完整重跑 103 主。

| 实际轮次 | 选择主数 | 主结果 | 子结果 | 未执行主数 | CPU / race 原记录 |
| --- | ---: | --- | --- | ---: | --- |
| r0，`8409d29` | 103 | 43 过、3 失败 | 68 过、2 失败 | 57，包编译阻断 | [CPU](../tmp/verification/r9-cpu-r0/summary.json) / [race](../tmp/verification/r9-race-r0/summary.json) |
| r1，`41c7f5e` | 60 | 58 过、2 失败 | 73 过、2 失败 | 0 | [CPU](../tmp/verification/r9-cpu-r1/summary.json) / [race](../tmp/verification/r9-race-r1/summary.json) |
| r2，`25915fd` | 2 | 2 过、0 失败 | 2 过、0 失败 | 0 | [CPU](../tmp/verification/r9-cpu-r2/summary.json) / [race](../tmp/verification/r9-race-r2/summary.json) |

首轮失败和后续修复保留，不将初版记成全无失败：

- C 的 `cliff_resources.go`新增特殊 Definition 局部变量与既有 ground runtime 切片重名，阻断 app/sceneimport 编译；r1 只改私有变量名。B 合同直接比较含切片结构导致编译失败，改为真实内容检查。首轮产品 Go 构建失败，未形成该轮产品；首轮 GPU 也因编译阻断而未执行。
- A 的 `TestR9SpecialSharedRuntimePathingAndHistory`夹具超过既有一次 4096 格查询上限，改为分批读，不放宽上限；`TestR9SpecialOriginSlotOrderAndReplacement`修正落到合法源域内的夹具点，不放宽生产边界。
- `TestR9SpecialBaseGroundAndColdHotReference/真实41点独立表`的第 14 点独立参考遗漏完整四项矩阵中的加零操作，将 Y 错记为 `80000000`。完整 `(((m9*z+m1*x)+m5*y)+m13)`应得 `00000000`，r1 只订正这一个位置值及从属 v；164 项位置/热 Z 中 163 项保持，41 点读域、全部热 Z 和 126 项合成参考保持。C 同一转录 literal 同步订正，逐位门不变；[A 完整订正参考](../tmp/r9-20261024/a-repair-r1/real-control-correction-r1.json)为 62951B、SHA `77054f42a0b94a7a210158dc47fe48eb4a720cc46c39d48b3c0d6fcaf6c9d152`。生产数学未改，也未运行原 CRT 来反造期望。
- r1 的 `TestR9SpecialSparseDeltaCandidateAndFlightLifetime`把独立公开 `TerrainState.Clone`的指针当成内部身份，r2 改用真实内部 State 身份并保 Info/正文不变检查；没有修改公开 getter。
- r1 的 `TestR9ControllerSpecialRecoveryKeepsCheckpointAndTail`受信夹具只推进 Cliff，留下不同 base 的 Blight，CP3 被真实一致性门拒绝。r2 在同一 Before、完整 overlay/changes 与真实 HeightPatch 下，用显式正 Limits 同步生成 Blight 候选，核旧/新共同 base、候选齐备后发布自有 `Scene.Blight`副本；保 `Prepared.Blight`冷语义及 CP3/四尾到 7、首三尾与全 289 点断言。没有删除 Blight 门或修改生产恢复链。

## 3. 资源、准入及观测层次

真实窗口使用 17×17 v11 小图和真实 stock 资源。三条 raw DOO 按盘原序及各自第二 uint 保全；其中 YCx1 激活一个 runtime，LWw0 为 KnownNone，另一条 YCx1 越界不激活。实际模型是 **1 GEOS、41 顶点、2 材质层/2 组 UV**，消费 ID11 的真实 CliffTypes 替换纹理域。raw、runtime 与最终 GEOS 数分别核对，不能互相替代。

YCx1 实际 MDX 为 3419B、SHA `02a0cfc1c1cf6b77f2d37a4a64ba6d355290753fa2481635dd015e7a0522e825`；真实 8×8 pathTex 的 alpha 全 0、blue 255，仍作为 Image 参与准入，不能记成 KnownNone。MaxHeight 使用实际 UI/map Misc 来源，取 1536、得到 maxLayer14；不是按名称猜值或使用 15/8191。八组[真实资源检查](../tmp/acceptance-0.10.0/window-summary-r0.json)均核所属 Doc、原序、激活范围、Height 来源、file/numVar/pathTex 独立字段来源、实际模型与纹理、文本身份及渲染代；同 Doc 冷资源绑定不随暖编辑漂移。

CPU 合同核真实 typed SLK、独立字段来源、受支持的无歧义直接 W3D 字段、active-only 模型读取、完整动态 View/halo、预算与资源恢复一致性。逻辑缺 cell、合法非 I/F、KnownNone、坏读取、坏 K 词法和未知 alpha 均按各自类型处理；不能以 CellNumber 推断原 I，也不把数字字符串或坏字段偷偷改成 0。非 4 倍/小图尺寸与原 alpha 诊断规则交 A 唯一纯核。本批 `numVar F`明确 typed Unsupported，属于现阶段支持域，原 `_ftol`外部正文/现场环境没有因静态跳板而闭合。W3D 完整覆盖 producer/继承竞争也未冒充原生全闭，详细支持域保持正式计划。

一次编译的同一不可变 `special.Definition`共用于 pathing/cliff；恢复完整核源与语义后，在新 Selection/State 前复用原体，Doc 不重新 Bind。256MiB 冷目录和 512MiB 实例联合预算是明确逻辑域，不能解释为进程总内存。现有局部 COW、完整 tail、union bounds、shader 与 B 公开 DTO 边界保持。

`Snapshot.Special`只记录同 Doc 已安装的 **CPU 冷 Prepared 事实**，有界数组/文本自有复制、保原源 hash 与类型并标截断；不 I/O、不导出 GEOS 正文，不表示暖 Applied、完成帧或逐顶点回读。41 点位置及热 Z 数值由 **C 真实 prepare CPU 合同对 A 独立表**核；窗口只核完整作者/WPM、准入/来源/GEOS 摘要和实际新帧/PNG。跨新 Doc 的 Definition/Catalog key 可因 DocID/原 W3E 身份改变，不强求相等。

## 4. 唯一实际 Vulkan 主

[r1 GPU 汇总](../tmp/verification/r9-gpu-r1/summary.json)为 54600B、SHA `d12f6d30cb701e8cb41847ce3e7d0ad0e087207a1314ea5d7802d65a8e9d433a`，沿产品来源 `41c7f5e`，实际 1 主、0 子通过，0 skip。其代表输入为 1 GEOS/3 顶点/2 层，PVTX021、默认 `0x7f`，不把它当真实窗口 41 点实物的全部像素证明。

| GPU 实际事件 | 总数 | flight 槽 0 / 1 / 2 |
| --- | ---: | --- |
| fence 完成并复制图像 | 6 | 2 / 1 / 3 |
| observer 成功完成 | 7 | 2 / 2 / 3 |
| 其中无图像复制的 observer | 1 | 包含在上行 |
| 独立无截图 probe | 2 | 单独来源，不并入上两行 |

复制 token 顺序为 2、4、5、7、3、2；token3 是故意持有到新状态后提交的旧 packet，仍为六次真实复制之一。实际 `RestoreRevision=3`、`ReplayCount=4`，连同新 owner、完整 PresentTarget Ref、完成 fence/present/receipt 核恢复。旧包迟到不能回退新呈现。该 3/4 仅属于本 GPU 主，GUI 的实际 10/0 在下一节另列。

## 5. 真实窗口输入、全状态与新帧

根在同一实际 EXE 上执行，首产品 PID **177628**，Doc `3ab1641125ca48b323c1bd364429a86d`。事前[独立小图/保存 oracle](../tmp/r9-candidate/c-scope-r0/gui-save-oracle-r0.json)为 35169B、SHA `268a4cb9e1d6ecfd2aeb75ab30209b73687cc1cd774a4e5ecdc9358265619285`。完整 289 点、4096 WPM 的金值独立声明，不调用产品作者、special/pathing 核或 C planner 生成。

原图全部点为 `002000000000f2`，49B W3E 头、两 ground/一 cliff palette；WPM 64×64，x/y32..39 的 64 格为 `08`，其余 4032 格为 `40`。真实 169B W3I 的最终 Bounds 为 [-1024,1024]²；补边数值和 Bounds 分开，未从产品结果倒造边界。

原生中文“升高/圆形/size1”短拖在 special footprint 外的 ground-only 点 P10,10（id180，世界坐标 256,256，手势瞄准 cell10,10 内部）实际接受 **N=3**。根先由成功 `brush.end`的 `NextSequence-1`选择 N，再核同 Stroke 日志中的 3 条已接纳非 Noop stamp、同 Doc 连续作者代、每点=1、无增删变换、终态与 Revision 差；**选择时尚未读取最终 7B**。每 stamp +25raw，rev1→4，累计 +75raw，只有点180成为 `4b2000000000f2`，其余 288 点不变。end 的完成 Noop 不额外产生作者变化。[选择证据](../tmp/acceptance-0.10.0/gui-r0/G01-native-selection.json)为 6599B、SHA `7c766c4b192aebfbb375ebf9444a94a9555ff7e35c0b51dc01ec0d7445238953`。

完整窗口序列累计 **11 张真实 PNG、11 次全 289 点/4096 格检查、8 组资源检查**。每张 PNG 都有同请求的 Doc/作者代、camera/environment/simulation 代及越过请求边界的实际完成新帧，不能以 API 成功或 Status 单独代替：

| 图像 | 作者 Rev | Scene / token | 本次核对 |
| --- | ---: | --- | --- |
| [G00 初冷](../bin/0.10.0/acceptance/gui-r0/G00-cold.png) | 1 | 1 / 79696 | 完整原图与真实资源 |
| [G01 原生热态](../bin/0.10.0/acceptance/gui-r0/G01-native-hot.png) | 4 | 1 / 248218 | N3、点180 +75raw |
| [G02 首次暖 Undo](../bin/0.10.0/acceptance/gui-r0/G02-warm-undo.png) | 5 | 1 / 370598 | 原 7B，记录首次暖 Undo 图 |
| [G03 原生 Redo](../bin/0.10.0/acceptance/gui-r0/G03-native-redo.png) | 6 | 1 / 408796 | 重复暖热图精确等 G01 |
| [G04 再 Undo](../bin/0.10.0/acceptance/gui-r0/G04-warm-undo.png) | 7 | 1 / 439448 | 重复暖 Undo 图精确等 G02 |
| [G05 固定 +256raw](../bin/0.10.0/acceptance/gui-r0/G05-hot256.png) | 8 | 1 / 439646 | 公开严格命令，只有点180为 `002100000000f2` |
| [G06 严格 Undo](../bin/0.10.0/acceptance/gui-r0/G06-strict-undo.png) | 9 | 1 / 483917 | 原作者与重复暖 Undo 图 |
| [G07 严格 Redo](../bin/0.10.0/acceptance/gui-r0/G07-strict-redo.png) | 10 | 1 / 524322 | 精确等 G05 热图 |
| [G08 同 Doc 恢复](../bin/0.10.0/acceptance/gui-r0/G08-recovered.png) | 10 | 2 / 46 | 热作者/资源/派生 hash 与 PNG 保持 |
| [G09 保存后](../bin/0.10.0/acceptance/gui-r0/G09-saved.png) | 10 | 2 / 99415 | 唯一 SaveAs 后热图保持 |
| [G10 新 PID 冷态](../bin/0.10.0/acceptance/reopen-r0/G10-reopened-cold.png) | 新 Doc 1 | 1 / 61791 | 独立冷态、完整作者/资源与真实新帧 |

三种实际 PNG SHA 分别为初冷/暖 Undo `4c678cc6483f401050744789e09622dd3ec52ff8f74c65ab05341ff9c04505d9`、原生 +75 热态 `cb1412c4820ffc9ed804acc0c477808ca2d55236e072bda205d13e878080b69e`、严格 +256 热态 `ff1109754d6fc519268012cdc54106b61105b10e8cf8522ac304eaea7ba6fa66`。本例首次暖 Undo 恰等初冷、新 PID 冷图也恰等旧 +256 热图；这些是本实物的实际观察，不构成一般 cold/warm normal 或 PNG 等价保证。独立冷位置门和同 Doc 重复暖图精确门继续分层。

[固定 +256 命令观察](../tmp/acceptance-0.10.0/gui-r0/G05-height256.json)的外部 elapsedObservedMS 约 35.419、queuedObservedMS 约 0.7085，含 HTTP 与轮询；不表示鼠标出光延迟、FPS 或大图比较。[该时刻 Render](../tmp/acceptance-0.10.0/gui-r0/G05-hot256-request.json)为 Scene1/AppliedRevision8，Stats.TerrainChunks16、ChangedChunks1；CliffUpdate 为 NativeVisits1、ReverseVisits0、TouchedChunks1、CopiedBytes19920、GeometryCreated3/Retired3。GUI 点位于 footprint 外，也不能据此声称它命中了 ReverseVisits；远域反向命中由相关 CPU/GPU 合同另证。

同 Doc 恢复实际 Scene1→2，保持热作者、环境、资源、派生 hash 和热 PNG。CliffUpdate 的 **RestoreRevision10 / ReplayCount0**、TouchedChunks16、CopiedBytes0、GeometryCreated3；不写成 GUI 已回放四尾，也不借 GPU 3/4 补足窗口计数。

## 6. 唯一 SaveAs、独立全审计与新 PID

根通过真实另存对话框完成唯一 SaveAs，job completed、无错误、rev10；[副本](../bin/0.10.0/acceptance/gui-r0/r9-saved-hot256.w3x)为 132810B、SHA `fea6f6c33edfdfd920b49eb7aa312d135d78bcf1072e66ed06945cffd1a44dea`。实际逻辑写集恰为 `war3map.w3e`、`war3map.wpm`。**内容净变只有 W3E**；WPM 虽全体字节零净差，仍因实际 pathingTouched 成为本次写成员。

B 独立工具的 build→generate→原图 audit 沿 `8409d29`实际通过，audit-save 沿 `25915fd`实际通过；[各动作原记录](../tmp/acceptance-0.10.0/concentrated-results-final-r0.json)保留不同执行来源。工具只使用独立字节/资源证据，不调用生产作者、special/pathing 或 C planner 反造 golden。

[保存全审计](../bin/0.10.0/acceptance/synthetic-r9-r0/fixture-save-audit-r0.json)为 12101B、SHA `5cc547768a4ca5eb3c2b1b70af8dfa167aaf56a536c1b6eb3ef31544bb6372af`，重新完整读取原图和副本，核：

- 全 289 个 7B 点仅 point180 +256raw；49B 头、全部两 ground/一 cliff palette 保持；全部 4096 WPM 与独立原基线一致。
- 七个非写成员 `war3map.doo`、`war3map.w3i`、`war3map.shd`、`war3mapMisc.txt`、`war3map.w3d`、`r9-fixture.txt`、`opaque/r9-preserve.bin`逐字节保持；完整 DOO 尾、三条 raw 第二 uint 和 512B 文件前缀保持。
- [原地图](../bin/0.10.0/acceptance/synthetic-r9-r0/r9-synthetic-17x17-v11.w3x)为 132661B、SHA `b3654163253709ee7f32c2cc1b0409da530b249401a65d28a86383ac576a2b93`；原地图、payload、manifest 从生成后到保存审计结束的 SHA 与 UTC 时间保持，不把产品另存副本替换原件。

随后使用同一 EXE/SHA 新 PID **172500**打开保存副本，新 Doc `3858e055c93ab5061ffec4f92443f4d7`、Rev/SavedRev1、CanUndo/CanRedo=false、PathingTouched=false。完整作者/WPM、三 raw/一 runtime/实际 GEOS 资源摘要及独立冷编译的新完成帧通过；不要求跨 Doc 目录 key 相同，也不把本例冷图恰等旧热图提升为所有模型的冷暖合同。

首产品 PID177628 与新 PID172500 均 **exit0、crash0**；监督器180824、161732也已退出，最终受控 PID 剩余 0。两份原生日志无 ERROR/WARN 或操作失败。退出结论取真实监督器结果及 PID 不存在，未使用关闭后短暂陈旧的 UI 枚举代替。

## 7. 工具失败与最终保护

根助手的失败记录独立保留：[提交审核助手说明](../tmp/acceptance-0.10.0/root-tool-notes-r1.md)记载 PowerShell `Git`函数名与 `git`命令大小写碰撞，首次只读 HEAD 查询递归后退出1，尚未 Git 写入；r1b 随后在 ordered dictionary 求和处停止，尚未暂存或提交。r1c 使用逐项求和重新完整审核后才成功。不能把前两次失败抹去或当成产品执行失败。

[汇总/界面助手说明](../tmp/acceptance-0.10.0/root-summary-tool-note-r0.md)记载 r0 汇总错误假设六个 GPU 请求都走同一日志分支，因独立迟到旧包而停止；r1 核五个普通报告加六条真实 fence 复制后才形成最终汇总，未减少门或重跑 GPU。另存对话框第一次按钮点击被工具窗口边界检查拒绝；根先核副本不存在，重新激活后以 Alt+S 完成唯一保存。第一次点击不算成功，也不计两次 SaveAs。关闭后的旧窗口枚举保留为工具记录。

根的最终保护已实际核：**538 项产品/合同输入**与最后实际测试身份一致，**1996 项实际编译输入**长度/SHA 保持，**1143 项原件/旧封存/冻结候选**长度/SHA/UTC ticks 保持。施工前保护基线为 [protected-inputs-before-r0.json](../tmp/r9-candidate/root-coordination/protected-inputs-before-r0.json)，413074B、SHA `472f1787bcb913db32ac1f8115956b4371ae7e2b2b6c817f450ee1eb99b37922`；最终结果见第 1 节根保护汇总。V2 配置仅核元数据/SHA/时间，未读正文；FW/lib 固定指针保持。本次 C 文档维护没有重新宣称执行这些产品验证。

R8 验收提交 `948d5ca67e360ec397842781973860596c23bdc8`、[933 项封存](../bin/0.9.0/9930b9f928d04ec98af78dcfd9bb912189d6e492/r8-production-r0/acceptance-manifest-r0.json) SHA `dc0f6f24e40c1e6805fcb006a3b9394669df27c852ef511bd322d58a86047c9a`及七份冻结文档保持；[R8 原计划](R8-BLIGHT-BRUSH-PLAN.md)、[0.9.0 原报告](ACCEPTANCE-0.9.0.md)、R7 与更早计划/报告/原件不追改。R9 审定正文和已有实施/修复历史也原文保留，以文首当期状态区分历史时点。

## 8. 仍未完成的边界

本批只验上述现存模型与已支持高度链，不以普通 Stand 替代 special 链。特殊顶部拾取、新 special 新增/删除/旋转作者、层/坡/水作者、岸浪、完整 FX/局部灯/全局排序、完整 V3 均继续待办。原生 GUI Shift 组合、同点混合作者写入及旧 GUI seek 未因这次高度短拖而补成通过；现场 CRT/FPCW/locale、producer 完整语法与 G3 未闭，F/覆盖竞争等 typed 支持域仍按原计划限制。

没有普通 FPS、大图性能或原 D3D8/KKWE 整帧像素等效结论；没有把 CPU 逐位位置参考移记为 GUI 顶点读取，也没有以 Snapshot 冷摘要代替暖完成帧。固定 API +256 与原生 N3 各有自己的输入依据；GPU 3/4、GUI 10/0、新 PID 独立冷态各按实际证据计。本报告不授权后续模块源码或工具施工。
