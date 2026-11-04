# R111：实际渲染FPS与GUI显示限定验收

2026-11-04。用户要求的真实成功呈现FPS指标及GUI实时显示已在本范围实现；本轮不是性能优化收益对照，整体帧率／内存与D041黑面目标继续。唯一状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 来源与验证范围

[冻结计划](R111-RENDER-FPS-PLAN.md)完整源`dada54e6ef8ccae078f450b00df20a688519b425`含六Go／四docs；Status以RenderFPS及PresentedFrames计成功宿主Scene呈现，GUI沿原200ms刷新在版本后显示一位小数，保原标题信息，无编辑按钮／新定时线程／强制frame／FW变更。已封AGENTS／IFC规范保持，旧TokenHz／pose历史不追算FPS。

[CPU](../tmp/r111-render-fps-20261104/cpu-result-r0.json)实际dada，首轮两包六完整父四子＝10PASS，0fail／skip、exit0；[正式构建](../tmp/r111-render-fps-20261104/product-build-r0/build-result.json)同源／0.17.52／22,653,952B，ready／exit0、两来源守卫true，FW7bcb／libs14ec固定，维护HEAD不替换EXE来源。

## 正常运行真实FPS

[固定窗口](../tmp/r111-render-fps-20261104/normal-fps-r0.json)为右下原机位1280×780、正常播放、同Scene1、无pprof及另一产品并发负载；PresentedFrames 201→264，63帧／实际10.0241788s＝**6.2848041 FPS**。不是Token／pose率，也不是GPU fence／timer或显示器scanout。

起终近1s RenderFPS为4.7866→5.5422，采样窗口不同，不要求等于10s均值。正常后续性能报告以同Scene成功present累计差／实际时长为首要帧率指标；Token／pose、分配／内存／编辑等待另列，采样开销运行必须单列，不冒正常FPS。

## GUI与最小化／恢复

[真实自有窗口](../tmp/r111-render-fps-20261104/gui-title-lifecycle-r0.json)PID332744唯一HWND165089370，标题版本后FPS与HTTP近时读数如下，工具／播放／地图等原信息保持：

| 状态 | 标题 | HTTP RenderFPS | 累计成功帧 |
|---|---|---|---|
| 正常 | FPS 6.0 | 5.962 | 948 |
| 最小化，iconic=true／suspended=true | FPS 0.0 | 0 | 949 |
| 恢复，iconic=false | FPS 6.3 | 6.3398 | 957 |

最小化948→949是最后在途成功帧，不能误报持续停绘仍计帧；FPS归0、恢复后累计继续增长，标题约1s值与窗口均值分层，不把状态查询或UI刷新计为帧。

[方法替代回执](../tmp/r111-render-fps-20261104/gui-tool-fallback-r0.json)：node_repl／cua_repl均因kernel assets路径不存在在初始化失败，未进行UI输入；根读computer-use规则后，复用项目Win32 GetWindowText／ShowWindow，以Python ctypes仅操作自有PID／唯一HWND完成标题读取及最小化恢复。不是PowerShell UIAutomation，不报工具可用，也没有完整桌面截图。

## 正式画面、清理与继续目标

[正式原图](../tmp/r111-render-fps-20261104/visual-product-r0.json)actualdada／PID332744、6146摆放、播放中／error=null／一完成[场景PNG](../bin/0.17.52/acceptance/r111-render-fps-r0/formal-original-lit-right-lower.png)／Save0。[根亲看](../tmp/r111-render-fps-20261104/visual-review-r0.json)地面／草木／地标／FX无明显新增缺失，播放相位不同，D041黑覆盖仍在；场景PNG不冒含标题的完整桌面截图或原机配对像素。

新源基本成功后，根按精确EXE停止旧330412／Wait；[清理](../tmp/r111-render-fps-20261104/owned-cleanup-r0.json)仅删其60,657,685B自有base，四新GoWork一次NoForce／无重试全清，新332744／base保留。B／GUI／计划三已合WT已归档移除，本维护待根合后处理，旧六处残留／暂停WT／nul及用户分析保持。

[根汇总](../tmp/r111-render-fps-20261104/verification-summary-r0.json)限定本次：无独立GPU矩阵／性能收益对照／race／整仓／新保存冷开／scanout或GPU timer；原图只读Save0，沿256MiB含base／owner16MiB预算。本维护未Go／运行／清理，历史计划／AGENTS／IFC及旧报告冻结。

后续以正常真实FPS、内存／分配与编辑等待分别审实际热点；本用户度量／显示请求已完成，整体渲染性能／内存及黑面目标未完成，不据低风险统计接入宣称FPS提升。
