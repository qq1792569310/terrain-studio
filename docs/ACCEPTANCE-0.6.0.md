# 0.6.0 / R5 限定普通水模块验收

2026-10-23。**根已判本限定普通水模块通过；完整 V3 仍未完成。**本批覆盖普通水冷资源、全声明槽、原相位与颜色/几何、共同队列、场景暂停、联合冻结帧/恢复，以及现有合法 height 的水派生一致性。不开放水位/深浅水、岸浪或新 cliff/ramp 作者工具；0.4 延续的 GUI 动作内毫秒定位输入仍未验成，API 定位不代替该门。

## 产品与来源

| 项目 | 实际身份 |
| --- | --- |
| 计划 | `f798985b29fe598b1655d2bcc15fd64cd0617fba`，[完整规格](R5-WATER-PLAN.md) |
| 最终产品来源 | `8f2c711206ac9c8e81130015c032cf2ad3361d30` |
| 版本 | CLI/PE 0.6.0；固定 File/ProductVersion 0.6.0.0 |
| EXE | [terrain-studio-kaiju-v3-0.6.0.exe](../bin/0.6.0/8f2c711206ac9c8e81130015c032cf2ad3361d30/r5-production-r0/terrain-studio-kaiju-v3-0.6.0.exe)，16,139,264B |
| EXE SHA256 | `b92abe26e8a2c33f90882756e8b28134955b6e5b11b380eb8b611f3bef95eee0` |
| 生产构建 | [build-result.json](../tmp/build/r5-production-r0/build-result.json) 的 ready=true、source.preserved=true，前后来源相同；不为本次文档维护重建 |
| 窗口 | 同 EXE 的 PID148408；Western《西方世界的劫难7 1.7.6》，原图 SHA256 `62aa60a66f802d79567d9600913f75ee75a12af90f7e728340c426515404bfee` |

验收维护提交及后续 bin 封存清单由根实际保存后另登记；本文不预填尚不存在的提交或 manifest SHA。旧[0.5](ACCEPTANCE-0.5.0.md)与[0.4](ACCEPTANCE-0.4.0.md)报告和封存产物不修改。

## 集中验证按来源登记

| 阶段 | 来源 | CPU / race 实际结果与限制 |
| --- | --- | --- |
| r0 首轮 | `4173792767b5bc00a138800bd315a491000eba14` | 各仅 water 包 13 主、4 子通过；其余五包 build-fail，相关合同没有执行。原因是 `water_mips.go` 被 Go 视为 GOARCH=mips 文件，不是断言失败或来源漂移。 |
| r1 集中修复后 | `7dc716a0751e0ec1dd0c5111e6cdfdc6904be42e` | 各 70 主、179 子通过，1 主失败，0 skip。失败主为 `TestR5WaterColorDepthAndMaterial`。 |
| r2 窄复验 | `8f2c711206ac9c8e81130015c032cf2ad3361d30` | 仅上述 1 主 CPU/race 通过，各 0 子、0 skip；其他生产/合同没有变化，沿 r1 来源结果。 |

r1 失败是 Object S 行纯 LUT 控例临时打开 ShadowEnabled，而原 Open 时 false 没有建立 shade 资源，后继 packet 正确拒绝零纹理 key。最终仅在 `internal/render/water_color_test.go` 隔离该测试私有 ShadeSource，保全部断言和生产校验。**不能将 r1 的 70 主与 r2 的 1 主加成最终 SHA 完整 71 主已跑。**

[集中原始结果汇总](../tmp/acceptance-0.6.0/concentrated-results-r1.json) SHA256 `bf2524330c6332e4a84983fd0621047efdfe3bca167a8a3be1b0797336305514`，保留 r0/r1 失败和唯一 GPU 原件；该汇总的 currentFinding 是当时夹具修复决策，不冒后来 r2 仍失败。最终 [CPU r2](../tmp/verification/r5-cpu-r2/summary.json) SHA256 `7475adf14163fdc3b0ee78446396ba8e57e4bd80026d2f2e47981140a9f7898e`，[race r2](../tmp/verification/r5-race-r2/summary.json) SHA256 `4e88970138ea064e79213ab2866143ab444f3591f45144373d22a0840bcfd203`。

唯一实际 GPU 门 `TestR5WaterActualVulkanCompositeAndLifetime` 在 7dc716a **完整 1 主通过**，0 skip，38 次真实 flight 分布 13/13/12；[回执](../tmp/verification/r5-gpu-r1/summary.json) SHA256 `1f872826f99a0606e74800814be5f34d34d0d98c5930d556e2b3eca22fecb063`。它覆盖固定控例的材质、相位、队列、局部 height、旧包/多 flight/capture/新 owner 等实际 Vulkan 行为，不是原 D3D8 像素 oracle。两水 shader 的统一编译及 spirv-val 按原来源沿用，没有因测试夹具修复再编译。未运行普通 FPS 或旧 R4 组件基准。

R5-r1 的完整修复包括 GOARCH 文件名、声明目录＋RGBA预算前置、原 SLK K 类型/token 与 malformed quote 元数据、typed 冷错误/尝试/来源。预算是该声明资源域，不是输入正文、总 heap 或瞬时峰值上限；完整 N 槽超预算整组拒绝，小注入预算与 N=513 合同已进入集中运行，不以大分配替代预检证据。

## 真实 Western 窗口

[窗口完整汇总](../tmp/acceptance-0.6.0/window-summary-r0.json) SHA256 `62f8c311280b6d1edcd366bd696e1deec82115d1cb712ba49675241dfb9692ee`，绑定上述 source、EXE、PID、Doc 与 18 份实际 PNG 的 capture receipt/HTTP metadata。顶层公开原件在 [gui-r0](../tmp/acceptance-0.6.0/gui-r0/)，图像在 [western-r0](../bin/0.6.0/acceptance/western-r0/)。session/observe 连接凭据不纳入文档或清单；以下 API、GUI、票据和像素证据分开。

| 门 | 实际结果 | 证据边界 |
| --- | --- | --- |
| 真正水域 | YSha、全部 45 声明槽、0 fallback；该视角成功准备统计 Quads=751、ActiveChunks=132；实际可见水面由PNG证明。 | 首次相机 Quads=0，是干镜头候选，未算水显示通过；实际 YSha 的 UV/Z 偏移均 0，只证纹理帧序，非零 V/Z 消费另属 GPU 固定控例。 |
| 播放像素 | 固定无遮挡水面 ROI `(460,330)-(650,420)`，17100 像素中 17034 改变，最大 RGB 码差 31。 | 比较实际 PNG；不是原机画面差分或 FPS。见 [像素原件](../tmp/acceptance-0.6.0/gui-r0/water-pixel-checks-r0.json)。 |
| GUI 暂停 | 实际菜单点击，水 phase 冻结，整 PNG 一致。 | 两张暂停图 SHA256 均 `d7775895c56724a34489f4cb50313cf02dc6cd901dabff0b8ca53dd83ecbce90`；暂停跳过 Advance，不冒 Advance(0) 恒等。 |
| GUI 模型 ×2 | 实际菜单点击，Speed=2；在暂停条件下水 phase 和 PNG 保持。 | 倍率只作用模型，不能称水也倍速或原生倍速 oracle。 |
| 模型 API 控件 | global-offset、对象 seek 均实际 API 执行，水 phase 不变，完整恢复后 PNG 一致。 | GUI seek 输入仍未通过；API 不消除旧未验项。 |
| 隐藏/恢复 | 实际最小化隐藏 2002.9792ms，phase 不动；恢复水只推进 0.264s。 | 恢复外部观察 0.672119s，含宿主/HTTP/等待，不当成 FPS、出光延迟或原机调度性能。 |

水域两张实际图为 [a](../bin/0.6.0/acceptance/western-r0/water-second-region-a.png) / [b](../bin/0.6.0/acceptance/western-r0/water-second-region-b.png)，分别关联 Scene1/rev1/sample1429 与 sample1441 的真实 completion/present；暂停图为 [a](../bin/0.6.0/acceptance/western-r0/water-paused-a.png) / [b](../bin/0.6.0/acceptance/western-r0/water-paused-b.png)。State accepted/prepared、作者 revision 或 API Job 本身均不代替实际呈现票据。

## 合法 height、恢复与清理

在合法干陆闭矩形 `(286,150)-(288,152)` 的 9 点增加 256 raw，实际作者 rev1→2；只改变高度低 14 位，其余完整 7B 保持，PNG 出现实际变化。Undo rev3、Redo rev4 的完整 7B 与各自 PNG 精确恢复，水 phase 保持。水统计仅 bounds/派生 ChangedChunks=4，GeometryCreated=0、GeometryRetired=0；此例没有证明水位作者工具或水深颜色变化。见 [编辑检查](../tmp/acceptance-0.6.0/gui-r0/height-edit-check.json)与[历史检查](../tmp/acceptance-0.6.0/gui-r0/height-history-check.json)。

随后在同 Doc、同 PID 做冷恢复，Scene1→2；作者 rev4、可 Undo 的历史、水 phase、原 7B 和 PNG 都保持。新 Scene2/rev4/sample34898 有真实双门，不能用旧 Scene1 票据替代。外部总观察 15.7917085 秒含冷资源、HTTP 和等待，是冷恢复数据，**不是暖编辑成本或鼠标出光**。见[恢复检查](../tmp/acceptance-0.6.0/gui-r0/same-doc-water-recovery-check.json)与[恢复图](../bin/0.6.0/acceptance/western-r0/water-same-doc-recovered.png)。

恢复后再次撤销临时高度到 rev5：原 9 点与基线 PNG 精确复原，Dirty=false、DerivedDirty=false、CanUndo=false、CanRedo=true、对象数17258。PathingTouched=true 保持为单调 WPM 物化资格，不能据此声称作者仍有净改动；本轮未 SaveAs，未写原地图，未重跑 WPM/新 PID 矩阵。清理图来自 Scene2/rev5/sample37081 的新呈现，不能拿清理前旧帧作净0证明。

PID148408 已实际正常关闭，exitCode=0、crashBytes=0，最终剩余窗口0，见[退出](../tmp/acceptance-0.6.0/gui-r0/exit.json)与[窗口清点](../tmp/acceptance-0.6.0/gui-r0/gui-close-final.json)。

## 保护与未完成范围

[事后保护原件](../tmp/acceptance-0.6.0/protected-inputs-after-r0.json) SHA256 `d6e99daabc237752dfe142954a4c68fe8933a3fa45f84f71dfcd6f9df8e7a112`：30 项全部保持，原图/V2/研究原件和旧封存不变；V2 config 只读文件长度与 SHA256，不读取内容。没有普通 FPS、旧 R4 benchmark、无关 SaveAs/WPM 或新 PID 矩阵。

长期目标仍是完整 War3 原生渲染与 KKWE 可编辑流程，冲突时优先 KKWE；地形预览＋编辑和保存依赖不扩成游戏导航。岸浪、普通崖坡专用渲染、完整 FX/环境等仍在后续范围。R6 当前只有 tmp 窄门静态补证；下一普通 cliff/ramp 专用预览＋既有合法 height 局部更新尚无正式计划、接口冻结或产品开发授权，新 cliff/ramp 作者工具的剩余门也未解除。

开发继续固定复用新 A/B/C 三名 GPT-6.1 Sol/max；不唤醒旧三人，新三人不继续派生。根持串行 Git 和集中验收。本次七文档维护只记录已有真实证据，不执行 Go/test/build/GPU/GUI/API，也不把静态候选或 API 状态冒作完整 V3 已通过。
