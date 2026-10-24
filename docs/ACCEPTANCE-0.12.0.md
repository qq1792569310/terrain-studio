# 0.12.0本版相关验收通过；本检查点后暂停

2026-10-25，根判定本版坡道／材质作者、直接派生、调度与恢复、HTTP/MCP真实编辑新帧及保存冷开闭环通过，当前已知阻断均关闭。依据[最终集中汇总](../tmp/r11-20261024/root-coordination/material-tag-final-concentrated-results-r0.json)，这是本版相关验收，不是完整V3或原生1:1完成，也不作绝对无bug保证。本报告随正式验收提交保存；按用户要求，该检查点后由根暂停目标，不开展0.13；实际暂停状态由任务记录确认。本文不预填提交SHA或声称暂停工具已经调用。

根执行并裁决所有功能验证。固定A `/root/v3_math_next_sol`、B `/root/v3_render_next_sol`、C `/root/v3_integration_next_sol` 均为Sol/max，保持复用、不派生；C本次仅维护九文档和原像／链接／身份静态核，没有重跑Go、产品、HTTP、GPU、地图或独立工具，没有Git操作。

## 1. 产品、来源与证据入口

实际产品及本轮测试来源为 **`0cab8fbae8d2d4dec1f225ec32252a9f50920ea2`**。[验收EXE](../bin/0.12.0/0cab8fbae8d2d4dec1f225ec32252a9f50920ea2/r11-material-tag-production-r0/terrain-studio-kaiju-v3-0.12.0.exe)为18701312B，SHA256 **`ee6fb009cf3e71494317b40ef78be8cd3bd254f59b65f2895ee17bd8adcddb53`**；AMD64／PE32+、GUI subsystem 2，文件和产品版本0.12.0、固定版本0.12.0.0。旧15ead EXE保留为历史，最终验收使用本次新构建。

[材质修复计划](R11-MATERIAL-TAG-VISIBILITY-REPAIR.md)实际提交`48d4bba9cffe922bcc0750c78601c4bb31416893`；[A修复](../tmp/r11-20261024/root-coordination/a-material-tag-r0-commit.json)为`d8f11f29635d1d2181b5feea6bee20e1fb203faf`，[B合同／工具接线修复](../tmp/r11-20261024/root-coordination/b-material-tag-r0-commit.json)为上述0cab8fb。调度内存及原R11计划的形成时正文和历次开发／修复来源继续保留，不用最终维护SHA代替实际编译输入。

| 权威原件 | 字节 | SHA256 |
|---|---:|---|
| [最终集中汇总](../tmp/r11-20261024/root-coordination/material-tag-final-concentrated-results-r0.json) | 8184 | `d78d401e7920eb52fbb9f3f08db2b846b9b935becab796059e1bc04b86c945db` |
| [149主逐名、分模式、分来源覆盖](../tmp/r11-20261024/root-coordination/material-tag-final-coverage-r0.json) | 96638 | `028ec40e42cad340558a8e82d0e79458bd789ffb7927c1d138ad9e9623522ef2` |
| [本修订GPU前冻结的独立输入](../tmp/r11-20261024/root-coordination/frozen-independent-gpu-inputs-r1.json) | 1057 | `7be35c95ff2ee16bb818c88cc9266d9d6d04ec0ba6bf441d97957dc13159d231` |

[根末次实际编译输入核验](../tmp/r11-20261024/root-coordination/accepted-build-inputs-preserved-r0.json)确认2018项产品、853项新工具、853项旧保存审计工具输入均保持；本次只改文档，不重建产品。[3713项原件核验](../tmp/r11-20261024/root-coordination/protected-after-material-tag-acceptance-r0.json)确认2642715075B的长度／SHA／原mtime保持，包含旧原图、证据与封存；这是身份核，不是另一轮功能验证。交付证据清单为本次新产品目录的`acceptance-manifest-r0.json`，由根在正式提交后生成，以实际落盘身份为准，本文不预填数量或SHA。

## 2. 本版能力与直接边界

坡道有显式native与composite入口，材质区分keep、普通GroundID及BLIG／NOTH／NOTR；原生0／−1、完整N、rawF消费、真实可达新材质append和纯表变化有直接合同。完整MaterialUniverse冷准备后才授信，公网不上传规则或资源；完整包不足保具体失败阶段并一次回到原legacy preview，不能发布半logical根。作者表与每块BuiltPalette／Executed缓存分开，append不偷偷全图重绑；Undo只还真实点历史，sticky palette保留，纯表事件有作者revision和保存头变化而不伪造空历史项。

成功路径从真正logical cold开始，PN-up与bounds为明示V3 bootstrap；首维护按真实scope和原序执行。调度内存修复区分累计分配、同时峰值、返回后保留R和导出E，闭合当前Doc D、共享根并集、完整四尾、桥接／Apply／三CP及首次seed前预扣，32MiB候选和512MiB实例门未提高。已有scope提交前缀按前驱接纳／重放，帧完成绑定目标作者及真实Maintenance覆盖；这些合同通过不等于Go heap峰值或原生速度实测。

HTTP与MCP沿唯一worker，MCP协议2025-11-25有六工具：`v3_state`、`v3_cliff_choices`、`v3_terrain_read`、`v3_command`、`v3_job`、`v3_terrain_choices`。有界发现读取当前完整作者表和177项真实可达来源；正常ground tag直接index，stock0为FF，CornerMask独立，F0只保原空组标记。WPM只作直接编辑派生和保存，不扩单位导航；已有GUI保留，编辑验收直接走HTTP/MCP。

## 3. CPU/race按实际来源闭合

[本轮CPU](../tmp/verification/r11-material-tag-cpu-r0/summary.json)和[race](../tmp/verification/r11-material-tag-race-r0/summary.json)各为 **6主／6子／3包全过，0失败、0skip**，来源均0cab8fb；根逐58份race日志未见DATA RACE。未受影响143主保各自实际通过来源，合并为每模式149唯一主，**不是当前SHA全149重跑**。根已逐项对原summary.coverage与来源SHA核过，最后实际通过项均`sourcePreservedAtRun=true`，不只是拼接计数。新增入索引的`TestR6GroundPublicationReference`是既有声明，不是新增测试函数；CPU与race不能相加成298个不同主。

本轮六主为cliff的`TestR6CliffHeightMaterialAndStampCompatibility`、`TestR11RampPaletteEpochAndDeferredFallbackReference`、`TestR6GroundPublicationReference`、`TestR10TopologyColdRebuildAndPublicationReference`，editdoc的`TestR11TerrainScheduleColdScopeOrderAndPNStages`，render的`TestR11TerrainPaletteAppendResourcesAndPureChange`。完整逐名来源由上方coverage记录；补断言所在主与共享生产影响分别审定，没有用只跑失败名掩盖实际调用影响。

## 4. 真实GPU与独立参考

[唯一GPU实际回执](../tmp/verification/r11-material-tag-gpu-r0/summary.json)通过完整 **20copy＋4nocapture＝24observer，52控制点全部通过，至少3个在途flight**。像素门为RGB各通道容差±2、alpha严格相等，`pixelMismatches=0`表示既定门内零不符，不称逐通道绝对零差。真实设备提交、完成、图像复制、Ref／lease、恢复和历史链均按合同核，未以API接纳或CPU几何代替GPU。主YCx1的全41位置／法线／双UV／索引按独立参考在真实CreateGeometry输入与draw合同核；没有静态VB回读，也没有把ColdFacts冷摘要冒作热几何全文。方向图的同体上传一致性与主41独立黄金分层记录。

最终G15保原height点`(9,13)=230`加4，合法Texture改为目标cell`(8,12)`首角`212`的variation **7→0**，真实触发重建并核entry15的tag0F／mask0、对应Ref与draw；G18／G19仍按两个真实作者操作反／正历史，三CP和四尾次序保持。旧7→9说明是形成时版本，不能代替最终输入。

新r3九工具仅改main.go／raster.go／README，expected／catalog／gpu-cases三JSON逐字节保持。generate-pixels只读旧fixture、原native111和原r0像素身份，不读产品got、不重取客户端或归档；[r1像素](../bin/0.12.0/acceptance/r11-material-tag-pixels-r1/gpu-pixel-oracle-r1.json)与[可见性证明](../bin/0.12.0/acceptance/r11-material-tag-pixels-r1/visibility-proof-r1.json)独立检查全部52点，仅G04按原候选第三项cell`(12,2)`换到`(747,458)`／`(754,453)`，其余50位置／RGBA保持。r1及proof是在**本修订GPU之前**审读冻结，不能写成第一次GPU前形成；原r0、遮挡失败图和旧来源完整保留。

## 5. HTTP/MCP、真实新帧与恢复

[首进程P00–P13](../tmp/acceptance-0.12.0/r11-http-main-r3/main-session-result-r3.json)与[同EXE新PID P14](../tmp/acceptance-0.12.0/r11-http-reopen-r3/P14-phase.json)合计 **15phase／12PNG**。P00开始的同Doc真实编辑、各阶段289点完整7B／4096WPM、177项REST与MCP choices、对应Scope／Coverage与新帧身份均通过。P01十一项是十个同步400格式负例加一个202后原Job failed的未来CAS；P03另核旧CAS与同CommandID新Job的Replayed备忘，作者／Stroke保持，不要求复用原JobID或原TerrainRuntime／Receipt。

| 阶段 | 实际操作与核对 | 新PNG |
|---|---|---|
| P00 | 打开原图、首次维护、暂停／相机、完整基线 | F00 |
| P01 | 十一严格入口负例及作者保全 | — |
| P02 | native坡道，实际随机结果对预冻八个完整允许正文之一 | F01 |
| P03 | 同命令重放、旧CAS拒绝、结束手势及完整正文保全 | — |
| P04 | Undo native，恢复before | F02 |
| P05 | composite keep坡道 | F03 |
| P06 | clear坡道 | F04 |
| P07 | Undo clear，恢复keep | F05 |
| P08 | Redo clear | F06 |
| P09 | Undo clear，恢复keep | F07 |
| P10 | Undo keep，恢复before | F08 |
| P11 | 普通材质Ldro／variation7，完整表及作者变化 | F09 |
| P12 | 同Doc恢复，正文／执行状态与对应帧保持 | F10 |
| P13 | 唯一HTTP Save与完整保存前后核 | — |
| P14 | 同一新EXE的新PID冷开保存副本，新Doc | F11 |

HTTP使用真实Process随机初始化，没有seed后门；CPU固定seed向量与HTTP事前八允许正文是两种证据，不从实际结果反推golden。F00、F01、F03、F04、F09、F10、F11由根实际查看，呈现坡道出现／清除、材质编辑、恢复及冷开保持；受控短palette的stock0黑带不冒原生整图像素等价。API接纳、冷摘要和相同PNG哈希都不能代替各次真实新帧票据。

首PID189672与冷开PID198292均已关闭，exit0／crashBytes0，实际退出记录在[首进程](../tmp/acceptance-0.12.0/r11-http-main-r3/exit.json)和[冷开进程](../tmp/acceptance-0.12.0/r11-http-reopen-r3/exit.json)。首进程summary形成时的`independentSaveAudit=false/newProcessReopen=false`表示当时这两步尚未执行；后来独立审计与P14原件完成后由根最终汇总闭合，不反写首进程记录。

## 6. 唯一保存：逻辑与字节两层

[P13实际SaveReceipt](../tmp/acceptance-0.12.0/r11-http-main-r3/P13-save.json)的completed Job属于Doc `3678ee06c481369c9cdd4815a7dc251b`、revision10，唯一命令`save-7074991cf04a`；`WrittenMembers`恰为`war3map.w3e`、`war3map.wpm`。保存副本SHA256为`acdca561fb5cd659ba3504d6c3ec83791a528cf3aff37372bb31f3f82f3d3104`，路径为[唯一SaveAs副本](../bin/0.12.0/acceptance/r11-http-main-r3/r11-unique-save-r3.w3x)。这是实际逻辑写集证据，不从归档内容相等推导。

[独立保存审计](../bin/0.12.0/acceptance/r11-http-main-r3/independent-save-audit-r0.json)先核保存前完整作者属于事前允许集合，再核全部W3E头／原序N2／289点和4096WPM；`ContentChangedMembers`同为W3E、WPM，另外八成员与512B前缀保持，原DOO等不扩写。字段 **`LogicalWritesProvenByOfflineBytes=false`是层次声明，不是失败**：离线字节审计不能证明运行时逻辑写入，后者由上方SaveReceipt独立闭合。随后同EXE新PID冷开全状态和F11完成，保存／审计／呈现三层没有互相替代。

## 7. 旧失败保留与关闭依据

| 层次 | 保留事实与最终修复 |
|---|---|
| 编译、受信夹具与独立工具 | 首轮不存在预算常量、Meta类型、合法空blight头及YCx1夹具域等编译／数据问题按owner修复；四组件JPEG兼容和来源basename比较在新suffix工具完成。旧失败退出、未完成尾核的`source.preserved=false`保原值，不重标通过。 |
| 生产冷初始化与规模预算 | 源审发现先eager再清的伪冷根，以及active固定收费／累计Copied误作保留等真实缺陷，分别以logical cold和逐阶段生命周期／完整信用修复；不靠提高限额、跳维护或删除已开始事件规避。 |
| 渲染合同与夹具 | 4112B完整WPM先验16B头后比4096 Cells；AuthorGroundIndex与最终display分开，根早期误读保原件。Wet按真实depth而非WaterFlag，receiver LUT保实际draw且alpha修正；八方向独立合法空special不改主YCx1。 |
| HTTP助手 | r0缺完整h、r1重复choices文件名、r2错期望同步CAS拒绝均保原失败现场；r3保持wx与双choices，完整修未来／旧CAS终态和新Job备忘后，实际全链通过。没有为助手错误放宽产品协议。 |
| 产品tag与独立像素 | 正常tag错误计算确为生产偏差，A按index修复，stockFF／mask不变；G04另有前景遮挡遗漏，以独立原几何和新proof修参考。原GPU已执行的失败不改称“未运行”，也不从got补expected。 |

各原件入口保留在[首轮](../tmp/r11-20261024/root-coordination/first-concentrated-results-r0.json)、[首修](../tmp/r11-20261024/root-coordination/first-repair-concentrated-results-r0.json)、[调度首轮](../tmp/r11-20261024/root-coordination/schedule-first-concentrated-results-r0.json)、[渲染／助手失败](../tmp/r11-20261024/root-coordination/direction-and-http-concentrated-results-r0.json)及历次READY。当前结论由最终实际通过覆盖关闭，不改历史正文或失败原件。

## 8. 本版终点

本版相关检查与已知阻断现已闭合；完整V3、零售客户端逐帧1:1、完整环境／FX及其他作者域仍不是本次验收范围。没有普通FPS或同机KKWE配对速度结论；性能不得成为未来永久省略效果的理由。水／special的直接消费者参与本轮，不等于开放其独立完整作者工具；WPM不扩单位寻路，取消的GUI编辑不恢复。

本报告随正式验收提交保存；按用户要求，该检查点后由根暂停目标，不开展0.13或新的模块，实际暂停状态由任务记录确认。旧路线仅保留为暂停后的范围，不列为当前待办。八份旧文档完整原像／后缀和Git LF区别见[C最终文档交付](../tmp/r11-20261024/c-final-acceptance-r1/handoff-r1.md)。
