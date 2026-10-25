# 0.13.0／R12 Noise受支持模块验收

2026-10-25，根依据[最终功能汇总](../tmp/r12-20261025/root-coordination/final-concentrated-results-r0.json)判定本版Noise高度工具在受支持域内的作者、直接局部派生、HTTP/MCP新帧、历史、恢复、唯一保存及新PID冷开闭环通过。**完整War3/KKWE编辑与零售客户端逐帧1:1仍未完成。** 本报告与[R12计划](R12-NOISE-EDITING-PLAN.md)、实现和修复一起由根提交，不预填未来提交SHA。

执行与裁决属于根。固定A `/root/v3_native_sol`、B `/root/v3_render_sol`、C `/root/v3_integration_sol` 均Sol/max，不派生；C本次只维护九文档并做静态链接/差异/身份核，没有重跑功能、产品、助手或Git。

## 1. 产品与实际来源

[实际验收EXE](../bin/0.13.0/e97ac19c9a72c7aa4effae59c4a63be0d34256ce/r12-noise-production-r0/terrain-studio-kaiju-v3-0.13.0.exe)为 **18702336B**，SHA256 **`a83478a7b2ad3733daedd1b07821743baafb7594302309018732cb3fb759a48c`**；AMD64、PE32+、Windows GUI subsystem2，CLI/文件/产品版本0.13.0，固定版本0.13.0.0，见[构建回执](../tmp/build/r12-noise-production-r0/build-result.json)。

`e97ac19c9a72c7aa4effae59c4a63be0d34256ce`仅是基线HEAD；实际编译使用本批已修改工作树，不能把目录名或`source.sha`冒成干净基线源码构建。来源绑定[2019项产品编译输入](../tmp/build/r12-noise-production-r0/selected-inputs-before.json)和实际构建回执；根最终汇总确认这些输入及[830项独立工具输入](../tmp/r12-20261025/root-coordination/fixture-build-r0/selected-inputs-before.json)保持。测试、助手和文档修复均未重建相同生产EXE或工具。

## 2. 本版能力与边界

公开`Tool:"noise"`沿既有高度DTO、RulesID、Size/Shape和有序手势，经唯一worker接入。原20档扩展精度、X外/Y内选点、每选点一次共享MSVCRT随机、Shift无效、完整松弛/资格/7B保留位/预算/历史与低14派生保持；没有公开强度、seed或客户端规则上传。[原生静态事实及独立参考](../tmp/r12-20261025/a-native-facts/noise-native-facts-r0.md)与产品执行分层。

成功Noop仍保实际随机消费，失败Abort、幂等重放及Undo/Redo不重抽；同Doc恢复保暖运行态和完整尾。既有地面/normal/receiver/崖坡等直接消费者复用同体Plan与真实scope维护，没有新增shader或放宽水、荒芜等未支持作者域。固定seed的精确数学由CPU/GPU独立参考证明；真实HTTP使用正常进程种子，实测after只作历史/持久化观测基线，不冒种子oracle或原现场FP/CRT/locale实测。

## 3. CPU/race与唯一真实GPU

[逐名分模式覆盖](../tmp/r12-20261025/root-coordination/cpu-race-final-coverage-r0.json)闭合CPU/race**每模式32主99子、四包全过，0失败/0skip**，根检查race无DATA RACE。各模式按23首轮＋8 render-r1＋1 receiver-r2的最后实际来源组合；**不是最后源码全32重跑**，CPU与race不相加成64个不同主。

[唯一GPU回执](../tmp/verification/r12-noise-gpu-r0/summary.json)为1主通过、`actualGPUExecuted=true`，完整 **5copy＋1nocapture、8控制点**通过，并核真实三槽flight配置及对应slot票据；不据此声称三份物理提交同时在途。RGB逐通道容差±2、alpha严格，不称绝对零差或完整原生framebuffer等效。[独立输入在首次GPU前冻结](../tmp/r12-20261025/root-coordination/gpu-input-freeze-r0.json)，没有读got反补金值。五图覆盖冷基线、Noise、Undo、Redo和同Doc新owner恢复；旧packet在Noise前冻结保lease并提交，随后核其真实完成/上传字节，未在新图后提交旧画面。

## 4. HTTP/MCP、真实图像与恢复

[成功首进程](../tmp/acceptance-0.13.0/r12-http-main-r1/main-result-r1.json)P00–P06与[冷开P07](../tmp/acceptance-0.13.0/r12-http-reopen-r1/reopen-result-r1.json)合计 **8阶段／6PNG／一次Save**。各阶段完整289点7B、4096格WPM、文档/相机/运行态和scope/coverage及真正新帧票据均通过。

| 阶段 | 实际结果 | 新PNG |
|---|---|---|
| P00 | HTTP Open、暂停、相机、完整独立基线 | F00 |
| P01 | 严格格式负例；begin REST、stamp真实MCP、end REST，一笔9次作者随机消费，revision1→2 | F01 |
| P02 | 同ID新Job的memo重放、旧/未来CAS执行失败，作者/手势保持 | — |
| P03 | 一次Undo完整回基线，revision3 | F02 |
| P04 | Redo逐字回实测Noise after，revision4 | F03 |
| P05 | 同Doc新Scene暖恢复，正文/历史与Noise画面保持 | F04 |
| P06 | 唯一HTTP保存及完整保存前后核 | — |
| P07 | 同EXE新PID新Doc冷开，完整作者/WPM及新帧保持 | F05 |

根实际查看F00、F01、F02、F05：局部凹凸出现、Undo回平面、冷开与Noise一致。F00=F02、F01=F03=F04=F05的PNG哈希关系只是佐证；每次completion＋present、作者与相机/采样身份和scope维护票据分别核验，不以哈希相等冒新帧。

## 5. 唯一保存的两层证据

[P06实际SaveReceipt](../tmp/acceptance-0.13.0/r12-http-main-r1/P06-save.json)属于Doc `6ab26857839532021151b16b02bfff37`、revision4，`PathingTouched=true`，**逻辑WrittenMembers为W3E、WPM**。[唯一保存副本](../bin/0.13.0/acceptance/r12-http-main-r1/r12-unique-save-r1.w3x)SHA256为 **`dfd7dd63fe0814c188ef1a7587821e45e5415b0da0f953fee587a7949ec4e50e`**。

[独立保存审计](../bin/0.13.0/acceptance/r12-http-main-r1/independent-save-audit-r1.json)为Passed=true，核完整作者/表、整4096格selector3、其它成员和512B前缀；**ByteChangedMembers只有W3E，原4112B WPM逐字节保持**。逻辑写入与内容改变不是同一层：WPM内容不变不表示运行时未写，运行时写集由上方Receipt独立证明。原图只读；真实HTTP after作为明确的持久化观测基线，不用于倒造Noise数学golden。

首进程summary形成时`independentSaveAudit=false/newProcessReopen=false`保当时事实，不反写；后续独立审计及P07原件由根汇总闭合。新PID131928、新Doc完整作者/WPM、空历史/清洁保存与F05均通过，未重复Save。

## 6. 失败保留与关闭依据

| 原问题 | 保留事实与最终关闭 |
|---|---|
| 首轮测试编译阻断 | `terrain_noise_test.go:247 undefined native`使render9主未执行，23主96子已过；[首轮原件](../tmp/r12-20261025/root-coordination/first-concentrated-results-r0.json)不改称9主执行失败。修后render-r1八过/一receiver断言失败，再由receiver-r2一主关闭，按实际来源组合 |
| receiver测试合同 | 临时返回数组误读造成合同失败；B只修测试，生产、独立工具/金值及已通过GPU保持，[当时汇总](../tmp/r12-20261025/root-coordination/render-concentrated-results-r1.json)保原失败 |
| r0 HTTP助手 | 服务POST PNG正确返回201，助手错误拒绝。PID203780已完成真实Open/暂停/相机/首capture及PNG保存，虽旧summary的completedPhases/PNGs为空，不能写成产品渲染未执行；Noise/Save尚未发。r1按精确201及实际路由状态修复，旧[失败记录](../tmp/acceptance-0.13.0/r12-http-main-r0/main-failure-r0.json)与[F00原图](../bin/0.13.0/acceptance/r12-http-main-r0/F00-baseline.png)不改，在全新PID/输出目录完成完整流程 |

三个受控PID均正常退出、exit0/crashBytes0：[203780](../tmp/acceptance-0.13.0/r12-launch-main-r0/exit.json)、[204468](../tmp/acceptance-0.13.0/r12-launch-main-r1/exit.json)、[131928](../tmp/acceptance-0.13.0/r12-launch-reopen-r1/exit.json)，受控残留0。根核25项旧原件的字节/SHA/mtime保持，旧0.1–0.12报告、R1–R11计划、失败与封存不篡改。

## 7. 未完成范围

本版完成Noise受支持域及直接相关验收，没有整仓全量、GUI地形编辑、普通FPS、配对性能或零售整帧1:1结论。完整528F30组合、其余作者域、岸浪/水作者、special增删旋转/顶部空间、完整环境/FX/附件/局部灯及原生对照仍未完成；性能不能成为永久省略效果的理由。已有GUI保留，已取消的新GUI编辑及验收不恢复。
