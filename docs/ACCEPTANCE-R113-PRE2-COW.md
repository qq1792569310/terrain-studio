# R113 PRE2首写分离限定验收

2026-11-05；根有限接纳首写隔离正确性及采样分配减少，保此基础继续优化；不承正常FPS／Private稳定收益、净驻留下降或所有编辑无退化，整体目标继续。

## 来源、范围与纠错
- 依据[根汇总](../tmp/r113-pre2-cow-20261105/verification-summary-r0.json)／[已封计划](R113-PRE2-COW-PLAN.md)。完整实现d250c815a538eff9cd187a7acf670e0d044c7876、既有台架更正e864ec906e6440bf09109032e8d13414c1117953；构建／候选CPU／race／GPU／正常运行实际源0dea445073e59d6992c7f6d4da03367180940024，baseline产品actualf1a4feaf7caafcc61e8b886d370a5c33e758a54c。
- [正式构建](../tmp/r113-pre2-cow-20261105/product-build-r0/build-result.json)ready=true／exit0／source.preserved及runtimePackage.sourcePreserved=true，.52／FW7bcb／libs14ec固定；后续维护HEAD不替EXE。
- 三粒子数组保source／clone／sibling双向first-write隔离，可写目录／头仍独占，旧snapshot继续值拷贝；原2×Cost／baseBytes／全增长峰值不退款。无app产品／新物理visitor／FW／API／数学或RNG变化，R112流与R107所有权保持。
- 旧growth229在未合COW的5ba先复现失败，[独立f32更正](../tmp/r113-pre2-cow-20261105/expected-growth-correction-r1.json)为230／cap256，仅修旧台架断言及中文说明；不是COW回归或新原生事实，不回写旧expected／native原件。候选验收无后续产品代码修复。

## 正确性与真实画面
- 两包十完整CPU父／五子＝15PASS，0FAIL／0SKIP；仅app共享owner FIFO一完整父race＝1PASS。原race-result模板packages仍列两包，[实际命令范围更正](../tmp/r113-pre2-cow-20261105/race-command-scope-r0.json)保原件并明确只test app，不冒mdx或整包race通过。
- 旧TestR101FXLocalLightGPU一父首跑三PNG通过，原oracle不改；[根读图](../tmp/r113-pre2-cow-20261105/visual-review-r0.json)含三GPU及原图两PNG，无明显恶化。未冒动画相位／原机逐像素相等，D041黑面仍在。

## 采样分配与正常窗口分层
- [采样比较](../tmp/r113-pre2-cow-20261105/profile-comparison-r0.json)含采样开销：总alloc4,453,788,632→4,413,359,840B（-0.91%），pose117→121，bytes/pose38,066,569.50→36,474,048.26（-4.18%），GC15→15；不是正常FPS或自然内存净省。
- cold＋steady累计按原profile单位：WarmClone785.62MB→WarmClone206.57＋detachPool463.58＝670.15MB；[candidate原top](../tmp/r113-pre2-cow-20261105/candidate-alloc-top-r0.txt)保全，不能只比WarmClone函数就谎报大降。
- [首对](../tmp/r113-pre2-cow-20261105/comparison-r0.json)与[两对全量](../tmp/r113-pre2-cow-20261105/comparison-r1.json)各正常10s预热／20s、无pprof，同机位1280×780；仅各窗内部同Scene累计present差／实际秒，非TokenHz、pose／scanout／GPU timer。

| 指标 | 第一对baseline→candidate | 第二对baseline→candidate |
|---|---|---|
| 正常成功呈现FPS | 6.643111→6.743082（+1.50%） | 6.594760→6.599182（+0.067%） |
| Windows自然Private | -0.375% | +1.514% |
| Windows自然WS | +0.676% | +1.733% |
| 四动作客户端总等待秒 | 2.358→2.454 | 2.515→2.390 |
| stamp Apply→Present毫秒 | 680.761→692.535 | 627.392→661.848 |
| undo Apply→Present毫秒 | 618.296→648.007 | 635.758→689.176 |
| stamp作者毫秒 | 141.794→201.506 | 196.101→131.189 |
| undo作者毫秒 | 153.656→184.655 | 205.716→151.234 |

- 合并各窗帧差／时长：265／40.036632秒＝6.61894→267／40.022997秒＝6.67116FPS（+0.789%）；不跨Scene直接减累计，不据小幅单样本差宣称稳定帧率收益。Private／WS没有净省结论，未强制GC或裁剪工作集。
- 四正常会话及两profile会话的九点／Undo均过、Save0；author／排队／有效呈现原值完整保留。总等一增一减、stamp／undo渲染等待两对均稍长，不能只挑第二组总等改善；无p95／全面编辑无退化结论，继续定位实际等待。

## 预览、清理与未跑边界
- [保留正式](../tmp/r113-pre2-cow-20261105/kept-preview-r0.json)actual0dea／PID329768可见、右下camera／播放／renderError=null／Save0；标题10.4是瞬时FPS，不替正常均值。Undo后仍“*未保存”，不冒作者clean或新增GUI最小化验证。
- [清理](../tmp/r113-pre2-cow-20261105/owned-cleanup-r0.json)与[先前base记录](../tmp/r113-pre2-cow-20261105/base-cleanup-r0.json)分两次清六旧自有base（含335168），十新GoWork／两已合WT清，NoForce／无重试；保329768/base，本维护WT待根合后清，旧六处／pausedWT／nul／用户分析不动。
- round排除禁读config后65,264,269B＜256MiB，owner16MiB；沿原环境与pins，不以逻辑Cost或profile累计量冒物理驻留。
- 未全仓／FW矩阵／新原机取证／新GPU矩阵／Redo／SaveAs或存盘冷开／重复GUI最小化恢复／强制GC或工作集裁剪／额外性能大矩阵；只race上述app父。历史R112／R107／R109在直接范围沿用，不冒全部旧测试重跑，继续真实热点及编辑等待，不无证重开黑面修改。
