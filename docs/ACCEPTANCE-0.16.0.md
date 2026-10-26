# 0.16.0／R15 特殊地形热作者验收摘要

2026-10-26。根[最终汇总](../tmp/r15-20261026/root-coordination/acceptance-r4-final/summary.json)记录 `accepted=true`：本阶段受支持的 category-C 特殊地形热作者、全部直接派生、历史/恢复、canonical 尾保存与同 EXE 新 PID 冷开通过。完整 War3/KKWE 流程与原生逐帧 1:1 仍未完成。

## 已验范围

- `special.edit` 的有序 Steps：Place、Remove、显式 TargetTypeID Reset 与 delete＋hot1 place 的 V3 原子位移；一事务一个外层作者 revision，失败不部分接纳。
- 公有 Remove/Reset 只授当前原生首 origin Handle；非首条拒绝。Place 原准入失败/None 是 Noop，Reset 目标失败整笔回滚；严格正文、CAS、memo、取消和历史合同保持。
- 真实层变化自动清退、每 Place 独立整地/层尾与 28B 父子组历史、Native coverage/ramp 已知位、地表/Blight/WPM，以及真实 dirty WORD `0x8000` 后继 Build 的普通水/shore/PRE2。
- 固定完整冷 universe、legacy active 与可作者 C 候选分域、真实来源/ID11 纹理、size-before-read、共享根/临时峰值信用、旧 flight 与 checkpoint/完整 tail 暖恢复。

特殊尾是 version/count 后的 TypeID、runtime+4、X/Y，不添加普通 Angle/Scale/Z。方向由明确 TargetTypeID 表达；World 只取 XY。普通 category-B 桥面 top、完整 GUI 射线和全图 offset 不属于本模块已验范围。

## 实际构建与独立输入

已测 [EXE](../bin/0.16.0/39c8ebbef6590e737bdb10324519cd9672c3d4c5/r15-release-r3/terrain-studio-kaiju-v3-0.16.0.exe) 为 **20042752B**，PE AMD64/GUI，CLI/PE 版本 0.16.0。

- EXE SHA256：`f1e5a11e903862e39966c8e82b35a9b83181d061aad612c7be91548c5e96eb11`。
- [实际构建记录](../tmp/r15-20261026/root-coordination/release-r3/build-result.json)：实现 HEAD `39c8ebbef6590e737bdb10324519cd9672c3d4c5` 加已录 **32 项 dirty 修复**、**2080 项实际构建选源**；不能只用 HEAD 或未来维护提交代替编译来源。
- 功能执行时 716 项产品输入指纹：`207ac8c66f69ff21c6c673e217ee48ee0666cdb32b1ed08eca7a22db9ee81b8b`。r4 只修独立引用/助手与文档，复用 r3 CPU/race/GPU 结果及同一 EXE，没有声称重新运行这些功能检查。
- [提交前来源等价证明](../tmp/r15-20261026/root-coordination/final-source-equivalence-r0/summary.json)：仅 `verify-related.ps1` 删除 308 个 `0x0D`、去 CR 后全文相同，PS AST 通过；其它 **715 项产品输入和全部 2080 项实际构建选源原字节保持**。最终 716 项指纹为 `d75ce631f43ded0899f2320b48db5e1491047ae103cea91f4627c088f0cd91c5`，不冒原功能执行指纹；EXE 不重建，功能不重跑。

独立 [fixture-r3](../tmp/r15-20261026/c-acceptance-fixture-r3/README.md) 工具 SHA256 为 `8da3339bac9ae9ee9139c5bd2fca2ba2fcdd14b4080dcc0350d6458dcc53350d`。根[生成/审计/冻结记录](../tmp/r15-20261026/root-coordination/http-input-generation-r3/root-freeze-r0.json)核旧地图、初始完整点及九个旧 References 逐值保持，仅新增独立 `RedoPlace`。

最终 [地图](../bin/0.16.0/acceptance/r15-http-input-r3/r15-special-author.w3x) SHA256 为 `33ad95ac75d39c845e8bda685538fdc3a575d3fd838d28788c38773d51308ee0`；[fixture](../bin/0.16.0/acceptance/r15-http-input-r3/fixture.json)与[oracle](../bin/0.16.0/acceptance/r15-http-input-r3/r15-oracle-r0.json)在真实作者前冻结，不从 got 回填 gold。

输入保 active 原 raw+4=`FEDCBA98`、两条同 origin 原序重叠、合法非 C 冷记录、真实 inactive 行及完整普通 DOO。远角 x13..15/y13..15 九点 rawG=7552、rawW=8192、layer2，独立算深度约 70.4＞WavesDepth16、16 water quad/12 shore，实际 stock PRE2 非空；原 25 旗低地继续保留。

deep 的扩大 plateau 会直接改变旧岛 x8/y8..12 五点；135 on/off 的最终旗不同，见[同 PE 有限尾原证](../tmp/r15-20261026/a-readonly-135-r0/facts-r0.md)。两 profile 的完整基体独立声明，不能共用或用观测选择前提。

## 验证来源与层次

| 层 | 实际来源与结果 |
|---|---|
| 类型静态 | [types-r6](../tmp/r15-20261026/root-coordination/types-r6/summary.json)：十个直接产品/测试包及新工具编译通过；`^$` 不执行测试主 |
| CPU | [cpu-r3](../tmp/r15-20261026/root-coordination/cpu-r3/summary.json)：十包 **91 主＝26 新＋65 直接旧，118 子**，全过、0skip |
| race | [race-r3](../tmp/r15-20261026/root-coordination/race-r3/summary.json)：相同 91 主/118 子全过、0skip，无 DATA RACE 警告 |
| 实际 Vulkan | [gpu-r3](../tmp/r15-20261026/root-coordination/gpu-r3/summary.json)：唯一主、六次图像复制＋一次真实提交旧无图包、十独立控点通过；根逐张看六图 |
| 实际资源 HTTP/MCP | [main-r4](../tmp/r15-20261026/root-coordination/http-after-main-r4/main-result-r0.json)：P00–P07 八 phase、五 PNG、唯一 Save 通过 |
| 新进程冷开 | [reopen-r4](../tmp/r15-20261026/root-coordination/http-reopen-main-r4/reopen-result-r0.json)：同 EXE 新 PID/Doc、完整作者/WPM/运行序和第六张主图通过 |
| 独立 off | [off-r4](../tmp/r15-20261026/root-coordination/http-after-off-r4/off-result-r0.json)：新进程、独立候选冻结、六 phase/两 PNG，通过且不 Save |

这是本模块与共享调用的直接集合，不是整仓测试。受控 GPU 使用独立素材/像素期望，包含旧位置清除、目标 TypeID 轮廓、ID11、receiver/overhang、原序及 reset 维护后四条实际 A/M tail 的暖恢复；不把受控像素当 stock 或零售整帧 oracle。

实际客户端资源场景的 main 五图＋新 PID 一图＋off 两图共 **八图均由根逐张查看**。PNG 绑定完成票据与 PRE2SampleHash，逻辑计数/作者接纳不能替代图像；不同进程不要求动态粒子相位或 PNG 字节相等。

## 原序历史与实际 HTTP 闭环

[精确原窗裁定](../tmp/r15-20261026/a-readonly-redo-r0/facts-r0.md) SHA256 `9b94f38159900ea802d1fbb8b97e367283232c326923a985bcd9d8b025fda909`：外层登记 AddN→PointChild→DeleteA→DeleteB；Undo 逆、Redo 正，hot0 重加只 append，删除按 XY 首匹配而不筛 TypeID/Handle，并 swap-last。

因此初始 `[A,B,C]` 经 Place 为 `[C,N]`，Undo 为 `[C,A,B]`，Redo 为 **`[C,B]`**。B 比 N 多一列两 cell，独立 WPM 在 x24..27/y16..23 恰多覆盖 32 格：原 Place 为 64，Redo 为 0，其余 4064 格相同。旧 r2 把 Redo 直接复用 Place 的引用是错误前提，不是产品回归。

HTTP-r4 严格核 `RedoPlace` 的完整 289×7B、4096WPM、runtime 与整尾后，显式新增一次 public Place N2 并核原 Place，再进入 YCx1→YCx2 Reset/位移、Remove→Undo、失败目标回滚和 memo/CAS。未跳过 Redo、未 mask 字段，新增的真实历史/revision/维护也纳入后续冻结。

`StateForRead` 的八槽小头仅由外部 REST/MCP state 捕获。分页精确绑定实际发过的 Doc/revision/order；普通维护继续运行，返回 `ReadFrozen` 捕获身份。真实作者及同 revision 运行 Noop 使旧头失效，memo不重放运行事件；0、未来/未发/驱逐头不作通配，无大根 pin 或暂停维护旁路。

deep 保三段与作者 **81 次共享 CRT 抽词**；on **329**、off **517** 个候选分别在作者前冻结。后半共享流以真实有界 `ShoreMaintenance` 作为明确输入，再独立算作者数学，不冒整条 dispatcher 独立 oracle；私有粒子/aux 与共享 CRT 分域。

15Lower 在 on/off 分别得到 **raw 地高解码值 −64 / −97.5**，不含 cliff 层/水型偏移。完整 7B、头、WPM、特殊清退、Undo/Redo、同 Doc 暖恢复和新帧均核对。

## 唯一保存与进程身份

唯一 Save SHA256：`077012cc6395e6036bea78b9bea6bafc8d16058b6ef74d4c0dc120ea34d08aab`。

| 证据层 | 结果 |
|---|---|
| SaveReceipt 逻辑 WrittenMembers | `war3map.doo`、`war3map.w3e`、`war3map.wpm` |
| 独立 ByteChangedMembers | 同为上述三项；由[save audit](../tmp/r15-20261026/root-coordination/audit-save-main-r4/audit-r0.json)实际比较，不由 receipt 推断 |
| 独立正文/保护 | 全标准 W3E 头/两 palette/289×7B、4096WPM、完整特殊尾与普通 DOO entry、512B MPQ 前缀及其它成员通过；新 PID 冷开再核 |

V3 sticky canonical：未触真实结构保原尾；首次结构接纳后按 5F39E0 当前 runtime 顺序/count/type/+4/XY 写标准尾，inactive 不复活，latch 不 Undo。Definition.AuthorKey 是 runtime canonical 编码键，Doc effective/saved 键各司其职；保存失败不推进 saved。

纯 special 原作者无即时 5804E0/WPM/FX 调用；接纳时物化当前 selector 并置 PathingTouched 是明确 V3 缓存/保存策略，后继真实 `0x8000` Build 仍按原序。

| 角色 | PID | 创建 FILETIME |
|---|---:|---|
| main | 200380 | 134374529672568479 |
| 同 EXE 冷开 | 194916 | 134374530911849243 |
| off | 202680 | 134374531214083774 |

三者 EXE SHA 均为上述 `f1e5…eb11`，按创建身份/镜像 SHA 受控 Stop，退出码 −1。此为临时测试进程清理，不是正常 GUI Close、宿主/设备析构或掉卡验收。根核原 2802 项及 R15 封存 1656 项全部保持；旧失败输出与地图从未覆盖。

## 修复过程与未完成边界

| 形成时失败 | 最终处理与保留 |
|---|---|
| r0 W3I 截断、SLK/MDL 字面路径与测试冷根不齐 | 标准 v25 格式/独立审计、真实字段与同 Native 生命周期修复；旧工具/输入/日志保留 |
| r1 冷输入无真实 water/shore/PRE2，preview 冷账/根差异 | 新远角湿区事前独立推导；实际源/原 raw 验证后复用冷 provenance，保 Doc 当前 Native，临时峰值与存活账分开 |
| r2 只读 live Order 跨维护全冲突、Native/信用合同问题 | 八槽已发冻结头与私有作者等价门；不增轮询、不停维护、不弱化 CAS/资源键 |
| r3 Redo 错复用 Place 引用 | 原窗证明 `[C,B]`，新独立参考与显式再 Place 后完整 HTTP-r4 通过；产品不为 gold 变化 |

固定 VIEW 法线到 Unit light 域、缓存归一/最后 owner、NaN primitive 安全裁剪及 sticky 保存均为明确 V3 裁决，不宣称原 Gx/零售逐像素等效。预算合同不等于实测 Go/native/driver heap 峰值；Native 未初始化字段保未知，实际 required 未证时 typed 拒绝，不借盘补值。未知 W3E 布局仍不支持。

完整 V3、原生逐帧 1:1、普通 B 桥 top、完整 GUI 射线、全图 offset、PREM/RIBB、附件/局部灯/完整环境与未覆盖组合仍未完成。无新增 GUI 编辑或 GUI 编辑验收，下一 RIBB 仅只读候选、未获施工授权。

本报告、修复与验收随第二检查点一并保存，提交身份以 Git 记录为准；封存使用已测 EXE 同字节并由 manifest 记录，不替代原构建来源。不预填本报告未来提交 hash，不反写旧报告或失败记录。
