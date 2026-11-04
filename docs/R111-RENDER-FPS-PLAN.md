# R111：实际渲染FPS计数与GUI实时显示计划

2026-11-04，基线`ad61da575861307adce597319a763f5d1bbf66fb`；用户要求后续真实性能指标纳入渲染FPS并在GUI实时显示。根已审定全10件，完整六Go已集成`4b1fef990ed7f053111918fef306197f95714436`，本计划以完整源为父保存第一待验检查点，集中六CPU父及实际GUI／HTTP正常10s／最小化恢复／正式图待验；唯一阶段与实际来源见[施工表](CONSTRUCTION-PLAN.md#当前状态)，R110及旧TokenHz历史不追改。

## 计数边界与公共字段

沿[B定案](../tmp/r111-render-fps-20261104/lanes/b-proposal-r0.md)，FW7bcb每次Swap后的现`SceneFramePresented`宿主回调是成功Present边界。它不是GPU fence／GPU timer／显示器scanout；不按token／pose／packet／finish次数代计。

1. `render.Status`仅新增`RenderFPS float64`、`PresentedFrames uint64`，沿现导出字段与既有状态读口传递，不加API路由／DTO／FW字段。未关闭、presented=true、SceneError=nil且至少一个packet的Identity.Scene等于本renderer.sceneID时，整次宿主回调累计恰+1；同帧多packet只1，同姿态／已消费token再次真实成功Present照计。
2. 无真实scene包、异Scene、失败／SceneError及关闭后迟到回调不计；统计独立于原packet回执循环，旧身份／完成／错误／lease门原样保持，不为FPS要求额外GPU完成、提交或强制重绘。
3. 首个成功present设单调时间与累计基数；后续真实elapsed≥1s，以累计差／elapsed.Seconds更新RenderFPS并滚动基数，约1s采样。固定少量字段在r.mu内读写，无逐帧分配、时间序列、定时器或新统计框架。
4. Status／FrameStatus仅返回副本：无打开scene、未采样、Closed／Suspended／PresentationPending，或末次成功present距查询已超1s时FPS为0；不推进累计／采样基数，查询不能产生帧。停绘后由现刷新显示0；暂停切换／pending(true)只清FPS及私有采样起点、保累计，恢复首present重立基数为未采样0，随后真实回调刷新，不挂旧值。
5. 累计属于renderer／Status.Scene，新renderer从0；作者／view／环境／暂停不清累计，Close保最终累计且FPS0。暖恢复新renderer／Scene独立，不跨Scene或累计回退作窗口差分；不把当前约1s值当精确10s均值。

## GUI只消费现统计

[GUI定案](../tmp/r111-render-fps-20261104/lanes/gui-proposal-r0.md)复用现200ms State→r.Status刷新，不多查全状态、不新goroutine／timer／HUD／编辑控件或绘制提交；保lastTitle去重与SetWindowText。

标题为`地形工作室 V3 <版本> | FPS 59.9 [工具]...`，固定一位小数靠前常驻，无有效采样为`FPS 0.0`。只消费RenderFPS，不以UI tick／Token／pose或跨Scene累计自行算；原工具／笔刷／未保存／播放／加载／保存／错误／暂停恢复／文件名逻辑原位保留。

## 持久性能约定

后续正常渲染FPS列首要帧率指标；每个固定窗口起终保持同Status.Scene，以`(PresentedFrames结束-开始)/实际单调elapsed`计算，TokenHz／pose率及分配／内存／编辑等待各自单列，不能互换或追算旧报告FPS。

公平条件记录机器／产品源与pins／地图／机位／窗口分辨率／画质／光照雾／播放状态／预热和实际时长；正常窗口不启用pprof采样或并发诊断负载，含采样开销运行必须另标，不能冒正常运行FPS。瞬时GUI约1s、窗口均值、成功Present、GPU时间及scanout明确分层，不宣称本批优化收益。

AGENTS仅改原禁止“普通FPS对比”的一条：允许并要求上述公平场景正常FPS度量，不放开无关整仓／FW全套／大矩阵，不加入轮次进度日志，GUI编辑边界不变。

## 精确六Go／四docs与六CPU父

| owner | 完整写集与定向范围 |
|---|---|
| B四Go | `internal/render/types.go`、`renderer.go`、`completion.go`、新`present_fps_r111_test.go`；完整父`TestR111RendererPresentedFPS` |
| GUI两Go | `internal/nativehost/ui_windows.go`、`ui_windows_test.go`；新父`TestNativeUITitleRenderFPS`，旧父`TestNativeUITitleKeepsToolStateAndFailures`、`TestNativeUIBrushAndSuspensionRemainVisible`、`TestR2NativeUITextureChoiceAndActualBrushStayVisible`、`TestNativeUIOwnerFramesStaySerialAfterLoadFailure` |
| 计划C四docs | 本计划、CON顶部／索引、INTERFACES窄计数合同、AGENTS原FPS条款最小修正；总10件，不改D-01／R110历史／产品优化／FW pin／版本 |

CPU仅render一父＋nativehost五父共两包六完整父。B核成功多包host=1、同姿态再成功累计=2，失败／空包／异Scene／completion／关闭不增；真实单调间隔约2秒／差2约1FPS（前后时间界），首采样／停绘过期／暂停／pending／Close为0，Status查询不改累计／基数且旧回执完成。只复用真实packet与既有私有时间正文，不sleep或加时钟hook。

GUI字面59.94→59.9、0→0.0，FPS在工具前且更新不留旧串，保原状态文本。expected由根首函数前冻结；不加独立GPU台架／原机采集／性能优化对照／保存冷开／race／整仓大矩阵。

## 根实际验收与环境

根集中CPU／正式构建，在正常未暂停原图取GUI标题与既有HTTP统计同口径10s实际值／累计增长／真实时长，检查近时标题一位小数与Status、最小化FPS0及恢复后重采样；另一完成原图PNG／强receipt／Save0。标题不代累计计数证据，10s均值不要求逐字等于瞬时标题，原图正常不冒全类／原机像素。

当前正式actual601b／PID330412仍活，原图6146摆放／base保留；新源ready及基本呈现成功后根精确退旧会话，正常FPS窗口避免两个产品或诊断并发负载，新正式源／PID及测值待实际运行，不预填通过。

root `tmp/r111-render-fps-20261104`≤256MiB含运行私有base，owner≤16MiB；.52／FW7bcb／libs14ec固定，沿完整22seed／off与新versioned GoWork，owner仅整批授权后各自受改Go一次格式／actualenv，运行与清理由根集中。本C仅保存四docs检查点，不Go／产品／清理；完整六Go已快进，集中结果未出前不预填通过；禁config／hash／PE／客户端／派生，旧WT／六处残留／nul／原图保护保持。完整实现与计划同第一待验检查点，实际票据齐后另做限定验收。
