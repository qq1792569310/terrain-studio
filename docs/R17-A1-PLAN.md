# R17 A-1：地表 tag 混合档位有限维修计划

2026-10-26。根已[冻结实施范围](../tmp/r17-a1-root/session-r0/implementation-freeze-r0.json)，当前实施中，待根集中验收。起点为 `f50b238100107be0238ba6df75e49e1593938798`，最新已验仍为[0.17.0／R16](ACCEPTANCE-0.17.0.md)；本批候选版本 **0.17.1**。

## 依据与边界

[既有证据入账](R17-EXISTING-EVIDENCE-INTAKE.md)和[B 维修前源审（HEAD78616c9）](../tmp/r17-existing-evidence-intake-b-r0/audit.md)已确认：当时发布 tag 已保存在渲染记录，地表首组仍一律 Opaque。本批仅承接已封 **KKWE 排序路径：record+4 为0取 mode0，否则取 mode2**，按已发布 tag 选择 `BlendOpaque`／`BlendAlpha`，分组同时尊重逻辑 object 和 blend。

保原排序、实际 palette／纹理对象身份、stock FF、空组 F0、UV 与采样、地表光照和既有 alpha／depth 消费规则。无需改 GroundPublication、GLSL／SPV、渲染 ABI、环境、模型或 FX。已有静态规则足以支持此维修；不把它写成新增原机像素证明，不因139／141现场数据未齐而阻止该有限修复。原软件一手证据继续由用户提供，已取消的预检不恢复。

## 文件与 owner

根只协调、源审、冻结、集中验收和串行 Git；A／B／C 均为用户指定 GPT-6.1 Sol／max，不派生孙代理。

| owner | 精确产品／维护白名单 | 内容 |
|---|---|---|
| B | `internal/render/terrain.go` | tag 选档；object 或 blend 变化即分组。 |
| B | `internal/render/terrain_profile_test.go`、`internal/render/terrain_edit_pipeline_test.go` | 修相反旧断言，补全直接分档／packet 合同。 |
| B | `internal/render/terrain_material_patch_test.go` | 仅修注释，保真实局部 patch／Undo 合同。 |
| B | `internal/render/terrain_r1_gpu_test.go` | 保旧主，新增唯一 A-1 GPU 主。 |
| B | `scripts/build.ps1`、`build/windows/version.rc` | 同步0.17.1的目录、文件名、RC／PE／CLI校验；保来源与 CreateNew 守卫。 |
| C | `internal/app/types.go` | 仅版本常量改0.17.1。 |
| C | 本计划；验收后新 `docs/ACCEPTANCE-0.17.1.md` | 随计划＋实现、修复＋验收两个检查点记录各自真实状态；不单独提交计划。 |
| C | `AGENTS.md`、`README.md`、`docs/CONSTRUCTION-PLAN.md`、`docs/PROTOCOL-AND-EVIDENCE.md`、`docs/RENDER-BEHAVIOR.md`、`docs/INTERFACES.md`、`docs/EDIT-SAVE-DEPENDENCIES.md`、`docs/R17-EXISTING-EVIDENCE-INTAKE.md` | 仅本批范围、阶段、版本和实际证据；保R16历史、接口与保存边界，不预写通过。 |

A仅新写 `tmp/r17-a1-a-r0/{proposal.md,expected-contract.json,audit-independent.py,audit-static-r0.json}`，独立核事前源、blend期望及有限控点几何，不调用V3渲染helper产生gold。B临时直接运行入口为 `tmp/r17-a1-b-r0/run-related.ps1`，仅复用 `scripts/build.ps1 -LibraryOnly`；`scripts/verify-related.ps1` 保原R16入口，不改、不运行其100主／旧GPU矩阵。

C临时工具候选为新 `tmp/r17-a1-c-http-r0/{run.py,README.md,check-static.py,ready-r0.json}` 与 `tmp/r17-a1-c-process-r0/{launch-http.ps1,stop-http.ps1,process-identity.ps1,clock-window.ps1,README.md}`；旧R16工具原件保留。根冻结其实际写集后才实现。输出PNG／EXE只进新bin；报告、启动／停止记录和scratch只进新tmp，禁止覆盖旧产物、读config、外写、文件hash或Git写入。

## 事前输入与跨 owner 接口

A的 `tmp/r17-a1-a-r0/expected-contract.json` 在实际执行前由根审核并冻结；通过绝对路径、大小、mtime和直接正文绑定。B读取同一contract，不能从V3 got回填。GPU只用一个scene、一次copy，覆盖 alpha **3／4／128／255**、tag0低alpha与后绘更远green深度见证；完整纹理字节、几何、背景、控点／期望及容差由该事前contract给定，A与B对齐后交根，不临场放宽。

HTTP复用只读地图 `bin/0.17.0/acceptance/r16-http-input-session-r1/r16-ribbon-http.w3x`（136207B）及同目录已有fixture。A须从原输入独立证明一次笔画有净变化，冻结完整7B、地图Offset、合法GroundID／固定Variation与笔画前后／Undo投影；不能预断某个坐标加GroundIDs[0]必有改动。当前A已独立确认候选干点(2,2)为 `[0,32,0,32,0,7,2]`，Ldrt／Variation0变为 `[0,32,0,32,0,0,2]`，World为 `[-768,-768]`；最终只消费根审核的事前contract，不仅凭该说明或路径相同略过原字节核。作者RulesID必须来自该次Open的真实非空规则身份。

这次地图复用不调用旧14动作、shore、RIBB非空守卫或Save。新HTTP PNG统一 `bin/0.17.1/acceptance/<RunName>/http/{patch,restored}.png`；GPU输出由B入口放 `bin/0.17.1/verification/<RunName>/`。新EXE由构建入口放 `bin/0.17.1/<实际HEAD>/<RunName>/`，记录实际构建dirty与选源，不冒未来提交来源。

## 集中验收映射

开发owner完整实现后，只做适用gofmt／Go parser、PowerShell／Python语法及文档静态，交根READY；不自行跑类型、功能、generator、GPU或产品。根审齐后集中执行：

1. **CPU与race：render一包，精确8个直接旧主，无新增CPU主。**

   - `TestTerrainIndependentLayerMaterialBoundaries`
   - `TestRendererTerrainShadeOrderLocalPublicationAndFailure`
   - `TestR2TerrainMaterialPatchLocalColdConsumerAndUndo`
   - `TestR2TerrainMaterialPatchWholeChunkTailAndPalette`
   - `TestR2TerrainMaterialPatchGuardsAndAtomicFailure`
   - `TestR11TerrainRampGeometryAndRawFPublication`
   - `TestR11TerrainPaletteAppendResourcesAndPureChange`
   - `TestR11TerrainRampFailureAtomicityAndFlights`

   B入口参数为 `-Mode cpu|race -RunName NAME -RecordDirectory ABS -ExpectedSourceSHA COMMIT`；记录真实退出、逐主／子结果、零skip、race和源保持，不扩整仓。

2. **真实Vulkan：只跑新主 `TestR17GroundTagActualVulkanAlphaDepth`。** B入口 `-Mode gpu` 另接 `-ExpectedContractPath ABS -ExpectedContractBytes N -ExpectedContractMTimeUtcTicks N`；根将审核后的事前contract冻结到新bin再传入。必须实际提交／完成／Present及一次readback，核事前颜色与深度控点，根查看实际PNG；“已执行”不代替pass，skip视未验。

3. **HTTP：一次texture笔画＋Undo，两张新帧。** 复用现有 `/v1/commands`、`/v1/jobs/<id>`、`/v1/terrain`、`/v1/terrain-choices`、`/v1/state`、`/v1/camera`、`/v1/captures`，无新产品端点。Open后核冻结原作者；`brush.begin`＋单`brush.stamp`＋`brush.end`产生局部净改动，核冻结后7B和边界，capture paint；同队列Undo核完整7B恢复，capture undo。各job终态、净改动呈现与capture绑定Doc／revision／camera／environment／simulation、匹配flight和新SampleSerial；保存PNG与服务正文直接bytes核。根逐图查看。不加暖recover、Redo、SaveAs、保存新PID或GUI编辑。

4. **构建与进程。** 0.17.1应用常量／CLI／PE／文件名一致，按实际源码与工具来源记账。启动及停止复用既有真实handle、PID、创建FILETIME、镜像路径、系统／服务session与EXE大小mtime边界，旧0.17.0版本／目录硬门须在新工具中准确适配；不PID单独清理，不冒正常GUI Close／device-loss已验。

失败原件完整保留，先完整修复后由根集中直接复验，不为数字重跑无关集合。正式报告只在以上有限门全部通过后新增；完整War3／KKWE逐帧1:1、139／141现场值、PRE2 VIEW-normal及其余环境／FX／总目标仍按[数据需求](NATIVE-EVIDENCE-REQUEST-R17.md)与已有报告保留，不由0.17.1局部通过推为全部完成。
