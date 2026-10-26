# R17 A-1：地表 tag 混合档位有限维修计划

2026-10-26。根按[冻结实施范围](../tmp/r17-a1-root/session-r0/implementation-freeze-r0.json)完成本批有限修复与集中验收，最新已验为[0.17.1／R17 A-1](ACCEPTANCE-0.17.1.md)。起点为 `f50b238100107be0238ba6df75e49e1593938798`，计划＋实现检查点及干净产品构建来源为 `e7ad497ca6816e94b520c53363ecc028254aa1c9`；[0.17.0／R16](ACCEPTANCE-0.17.0.md)沿用原报告，本批未重跑R16。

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
| C | 本计划；新 `docs/ACCEPTANCE-0.17.1.md` | 计划随完整实现保存；根实际门通过后已新增正式报告，随修复＋验收检查点保存。 |
| C | `AGENTS.md`、`README.md`、`docs/CONSTRUCTION-PLAN.md`、`docs/PROTOCOL-AND-EVIDENCE.md`、`docs/RENDER-BEHAVIOR.md`、`docs/INTERFACES.md`、`docs/EDIT-SAVE-DEPENDENCIES.md`、`docs/R17-EXISTING-EVIDENCE-INTAKE.md` | 仅本批范围、阶段、版本和实际证据；保R16历史、接口与保存边界，不预写通过。 |

A新写 `tmp/r17-a1-a-r0/{proposal.md,expected-contract.json,audit-independent.py,audit-static-r0.json}`，独立核事前源、blend期望及有限控点几何，不调用V3渲染helper产生gold。窗口尺寸维修经根另冻，新增同目录 `expected-contract-r1.json`、`audit-independent-r1.py`、`audit-static-r1.json`；旧r0不覆盖。B临时直接运行入口为 `tmp/r17-a1-b-r0/run-related.ps1`，仅复用 `scripts/build.ps1 -LibraryOnly`；`scripts/verify-related.ps1` 保原R16入口，不改、不运行其100主／旧GPU矩阵。

C已实现新 `tmp/r17-a1-c-http-r0/{run.py,README.md,check-static.py,ready-r0.json}` 与 `tmp/r17-a1-c-process-r0/{launch-http.ps1,stop-http.ps1,process-identity.ps1,clock-window.ps1,README.md}`；URL预检维修另交`ready-r1.json`，旧工具／记录保留。输出PNG／EXE只进新bin；报告、启动／停止记录和scratch只进新tmp，禁止覆盖旧产物、读config、外写、文件hash或开发owner写Git。

## 事前输入与跨 owner 接口

最终采用A的 `tmp/r17-a1-a-r0/expected-contract-r1.json`，根在实际像素验收前[审核并冻结](../tmp/r17-a1-root/session-r0/input-freeze-r1.json)到新bin；通过绝对路径、大小、mtime和直接正文绑定。B读取同一contract，不从V3 got回填。GPU最终物理域为**120×64**，只用一个scene、一次copy，覆盖alpha **3／4／128／255**、tag0低alpha与后绘更远green深度见证；保原纹理、PV、RGBA公式、阈值／容差和HTTP子合同。旧96×64假设及capture前失败作为历史保留，不能继续当当前物理尺寸；五点独立重算后冻结，未临场放宽。

HTTP复用只读地图 `bin/0.17.0/acceptance/r16-http-input-session-r1/r16-ribbon-http.w3x`（136207B）及同目录已有fixture。A从原输入独立证明笔画净变化并冻结完整7B／WPM、Offset、GroundID／固定Variation及Undo投影；不是预断某坐标加GroundIDs[0]必有改动。干点(2,2)为 `[0,32,0,32,0,7,2]`，Ldrt／Variation0变为 `[0,32,0,32,0,0,2]`，World为 `[-768,-768]`，本次HTTP已实际匹配；消费根审核的事前contract并核原字节，不因路径相同省略身份。作者RulesID来自该次Open的真实非空规则身份。

这次地图复用不调用旧14动作、shore、RIBB非空守卫或Save。新HTTP PNG统一 `bin/0.17.1/acceptance/<RunName>/http/{patch,restored}.png`；GPU输出由B入口放 `bin/0.17.1/verification/<RunName>/`。新EXE由构建入口放 `bin/0.17.1/<实际HEAD>/<RunName>/`，记录实际构建dirty与选源，不冒未来提交来源。

## 集中验收映射

以下冻结映射已由根集中执行通过。开发owner先完成适用gofmt／Go parser、PowerShell／Python语法及文档静态并交READY，没有自行穿插产品或功能运行；两次compile只编译，没有执行测试主：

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

2. **真实Vulkan：只跑新主 `TestR17GroundTagActualVulkanAlphaDepth`。** B入口 `-Mode gpu` 另接 `-ExpectedContractPath ABS -ExpectedContractBytes N -ExpectedContractMTimeUtcTicks N`；根已将审核后的事前contract冻结到新bin再传入。gpu-session-r2实际提交／完成／Present及一次readback通过，120×64五点RGBA逐值完全等于事前值，根已查看实际PNG；旧预检失败保留，“已执行”不代替pass。

3. **HTTP：一次texture笔画＋Undo，两张新帧。** 复用现有 `/v1/commands`、`/v1/jobs/<id>`、`/v1/terrain`、`/v1/terrain-choices`、`/v1/state`、`/v1/camera`、`/v1/captures`，无新产品端点。Open后核冻结原作者；`brush.begin`＋单`brush.stamp`＋`brush.end`产生局部净改动，capture patch；同队列Undo恢复，capture restored。http-session-r1的新PID172700通过全部289×7／4096 WPM，patch revision2／sample16、restored revision3／sample34，均1280×780且绑定当前Doc／相机／环境／simulation、匹配flight及真实Present；PNG与服务正文直接bytes相符，根已逐图查看。Save0，无暖recover、Redo、保存新PID或GUI编辑，不要求FX时刻不同的两张整PNG相等。

4. **构建与进程。** 0.17.1应用常量／CLI／PE／文件名一致，按实际源码与工具来源记账。启动及停止复用既有真实handle、PID、创建FILETIME、镜像路径、系统／服务session与EXE大小mtime边界，旧0.17.0版本／目录硬门须在新工具中准确适配；不PID单独清理，不冒正常GUI Close／device-loss已验。

## 实际完成与维修记录

CPU／race各8主16子pass、0skip、无DATA RACE；compile r0与夹具维修后r1均只编译pass，产品CLI／PE0.17.1通过。两个预检失败（GPU单主数组、HTTP空根path）和GPU窗口尺寸失败原件保留，详见[正式报告](ACCEPTANCE-0.17.1.md)与[根维修冻结r2](../tmp/r17-a1-root/session-r0/repair-freeze-r2.json)。本次实际来源为干净e7ad497；后续只有GPU测试夹具六处适配和临时守卫／文档修复，2103项生产选源保持，CPU／race和EXE没有因此重复运行／构建。

根已逐张查看三图，预检PID203144和成功PID172700均严格身份受控停止。正式报告在全部有限门通过后新增；完整War3／KKWE逐帧1:1、139／141现场值、PRE2 VIEW-normal及其余环境／FX／总目标仍按[数据需求](NATIVE-EVIDENCE-REQUEST-R17.md)与已有报告保留，不因0.17.1局部通过写成全部完成或把用户数据缺口写成全局blocked。
