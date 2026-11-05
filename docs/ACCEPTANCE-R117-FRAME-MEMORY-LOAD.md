# R117 帧内存与加载减工限定记录

2026-11-05；依据[根总汇](../tmp/r117-frame-memory-load-20261105/verification-summary-r0.json)，限定正确性通过、当前自然内存下降；正常FPS两组下降，不将本轮表述为整体FPS或加载优化成功。当前状态只查[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 实现、来源与正确性

- 沿[计划](R117-FRAME-MEMORY-LOAD-PLAN.md)及[整批审定](../tmp/r117-frame-memory-load-20261105/approval-r0.json)，A10875ae同次NodePose访客去重复，B9ee78eb生产PRE2 CPU顶点108→36B，Cca9885d唯一JPEG熵循环允许nil系数输出；原参数／错误／完整符号消费／Decode像素／Key／实际cap／旧alias和生命周期保持。
- 机械适配两旧测试后，产品与GPU实际源为f2c0f719660f04bfbcf1f2dd08d4f57299bba392；R37夹具修正后的CPU源0c9d4615efdbf831be1860a4f591bff9ce59997d不替换EXE来源。维护HEAD同样不替换实际来源。
- [正式构建](../tmp/r117-frame-memory-load-20261105/product-build-r0/build-result.json)ready／exit0，22,696,448B／0.17.52，source.preserved及runtimePackage.sourcePreserved均true；FW7bcb／libs14ec固定。
- [CPU并集](../tmp/r117-frame-memory-load-20261105/cpu-union-r0.json)16完整父／96子完整覆盖，来自9ee78eb、f2c及0c9d的完整父归并；不是一次全跑或全在维护HEAD复跑。
- [初次AB日志](../tmp/r117-frame-memory-load-20261105/cpu-ab-r0.jsonl)保留：两个旧测试仍引用原顶点类型，render包编译未达测试；仅机械展开适配后定向验证。A／app当次已过结果按真实来源保留。
- R37原派生夹具缺NodePose及PosePublishSerial；[源审与修复批准](../tmp/r117-frame-memory-load-20261105/approval-r37-fixture-r0.json)只补合法公开输入，不改产品／严格门／预期。[修后完整父](../tmp/r117-frame-memory-load-20261105/cpu-r37-result-r2.json)通过；旧输入缺项是源码判断，没有声称实际重跑过基线失败。
- [GPU](../tmp/r117-frame-memory-load-20261105/gpu-result-r0.json)实际f2c，唯一TestR116PRE2FinalDrawQualificationGPU首跑exit0，复用两个actor／五ROI／125像素／一host一PNG；不扩新台架或独立shader。原输入与颜色预期保持。

## 两组正常窗口与编辑

[两组对照](../tmp/r117-frame-memory-load-20261105/performance-comparison-r0.json)均原图6146摆放、1280×780、10s预热＋20s正常窗口，同Scene累计成功present差／真实时长，无pprof／强制GC／并发产品；r0基线先，r1候选先。

| 指标 | r0：a38→f2c | r1：a38→f2c |
|---|---|---|
| 正常实际FPS | 11.9333→11.1485（−6.58%） | 11.8888→11.6480（−2.02%） |
| Open秒 | 10.5988→11.7200（+10.58%） | 11.0398→10.7607（−2.53%） |
| 自然Private相对变化 | −3.74% | −1.39% |
| 自然WS相对变化 | −7.72% | −0.95% |
| 首次九点Undo客户端总秒 | 2.156→2.219 | 2.625→2.313 |

两次正常FPS均下降，Open方向不一；不能报告FPS／整体加载优化成功。自然内存仅同阶段观察点，不承长期净驻留或强制GC后收益；诊断累计heap与正常窗口分开。

同PID首次九点Undo后各五轮计时，全部Save0；[r0](../tmp/r117-frame-memory-load-20261105/focused-comparison-r0.json)／[r1](../tmp/r117-frame-memory-load-20261105/focused-comparison-r1.json)中位相对变化如下，server／Apply为每周期stamp＋undo之和。

| 暖态中位指标 | r0 | r1 |
|---|---|---|
| 客户端总等待／active | −3.10%／−2.83% | −0.60%／+0.05% |
| serverActive／Apply→Present | −0.95%／−0.59% | −0.91%／−3.61% |
| author | −15.35% | +13.61% |

作者阶段方向相反，首次编辑也有不利样本；不承统计显著、持续作者收益或全场景编辑不退。

## GUI、边界与待收口项

- 用户要求的真实FPS统计与标题显示已由[R111](ACCEPTANCE-R111-RENDER-FPS.md)实现。本轮[当前EXE只读标题](../tmp/r117-frame-memory-load-20261105/gui-title-current-r0.json)12.5→12.9及累计present推进，只核已有接线，不作20s均值或重复产品开发。
- [工具替代](../tmp/r117-frame-memory-load-20261105/gui-tool-fallback-r0.json)：computer-use初始化kernel assets失败，复用项目Win32 GetWindowText只读；无UI输入／最小化恢复复验，不冒桌面截图或工具可用。
- 根亲看基线与候选原图，整体地面／水体／草木／地标／FX无明显新增缺失；动画相位不同，不作原机像素配对，D041黑覆盖仍在。
- 正式f2c[保留预览](../tmp/r117-frame-memory-load-20261105/kept-preview-r0.json)PID329612及其base；[当前状态](../tmp/r117-frame-memory-load-20261105/preview-state-r0.json)6146摆放／1280×780／播放／error=null／dirty=false／Save0。标题11.2与RenderFPS11.191只是瞬时状态，不替正常均值。[初次预览输入](../tmp/r117-frame-memory-load-20261105/preview-input-r0.json)曾记录首宿主帧未成功present，后续已正常；原件保留，不写首次无错。
- [前四base](../tmp/r117-frame-memory-load-20261105/base-cleanup-r0.json)及[后两base／13新GoWork](../tmp/r117-frame-memory-load-20261105/owned-cleanup-r0.json)已根一次NoForce清理、无错误／重试；五个实现／修复WT已根清，当前维护WT待提交合并后根清。旧WT／六残留／nul／用户分析／原图保护；root256MiB／owner16MiB沿批准范围。
- 各owner格式与实际环境沿原22／off，GOENV空、GOWORK／telemetry off、r76实际目录，GC变量未设；本维护未运行Go／产品。未跑race／整仓／额外GPU或GUI／最小化恢复矩阵／Redo／存盘冷开／新原机取证／强制GC或剪WS，原图Save0。
- 整体加载／物理内存／编辑与渲染目标仍active；本记录保留不利数据，后续按真实热点推进。
