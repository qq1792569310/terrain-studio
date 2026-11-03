# R94 SPN出生动作索引0限定验收

2026-11-04。[计划](R94-SPN-SEQUENCE-PLAN.md)限定修复已通过CPU、正式构建及同冻结MPQ旧／新EXE实际对照；本轮只承SPN动作选择与跨度寿命，整体渲染目标继续进行。原图及实际会话Save0，维护HEAD不替代EXE。

## 改动与实际来源

实现261827由根合为产品`96edc12f9b572c30116f7dc1838c6363f3ffc838`。唯一产品改动是SPN出生就近选有效序列索引0，default<0仍保-1／原一帧静态政策；模型、出生anchor、RIBB首次seek和finished寿命共用所选值。全局Stand默认、普通／附件动作、PREM粒子随机挑序、Key／ABI／预算／renderer均不变。

原生依据为已交work37／445与449的`sub_6F12FA70(child,0)`；无有效SEQS的一帧静态边界仍是V3政策，不冒原机无序列行为已验。新父使用GEOS＋PRE2、纯／混RIBB与无SEQS复用源；R92f仅SPN预期改为索引0对应源值，普通／附件仍断Stand索引1，其余直接旧父复用。

[正式构建](../tmp/r94-render-coverage-20261104/product-build-r0/build-result.json)readytrue／exit0，actualsource96edc12，0.17.52／22556160B，source.preserved及runtimePackage.sourcePreserved均true，FW7bcb／libs14ec不变。后续62b458合为b1d71ec只修一个测试常量，产品未改、EXE未重建。

## CPU失败分层与最终范围

- R0脚本误复用render包，未执行目标父；[工具纠正](../tmp/r94-render-coverage-20261104/cpu-r0-no-tests-correction.json)与原件保留，不计产品回归。
- R1改app后，新测试把实际`mdx.RIBBTextureSlotGame`误拼为不存在的`mdx.RibbonTextureSlotGame`，编译失败、没有父执行。C仅修这一标识符，未改源输入／expected／产品，见[测试修正合入](../tmp/r94-render-coverage-20261104/merge-test-fix-r0.json)。
- [R2实际汇总](../tmp/r94-render-coverage-20261104/cpu-totals-r2.json)source为`b1d71ecca03516380d9121f2b93859a50df3db6c`、sourcePreserved=true；7完整父17子／24PASS、0fail／skip、exit0。不冒首遍全绿或R0／R1已有父通过。

七父为新`TestR94EventSpawnSequenceZero`及R84越键、R79b子事件、R88b Ribbon子、R92d PREM子、R92e附件、R92f可视provider原完整父，精确名见计划。覆盖索引0!=Stand、共同pose／首seek、原RIBB迟帧、pause／reframe、Birth跨度退休、旧包稳定及无SEQS一帧；其它provider按CPU分层，不外推全部实际绘制。

## 同冻结输入的真实错色与寿命对照

B工具／地图／expected／source输入保持，子第0条Birth红、第1条Stand青；根亲看以下四张PNG，时间仅为夹具观察点，不作性能测量。

| 实际EXE | 活跃帧 | 超过Birth4000跨度后 |
|---|---|---|
| 旧3f3a432／PID326232 | 1210ms左GEOS／右真实Ribbon均青，[active](../bin/0.17.52/acceptance/r94-spn-sequence-r0/frames/spn-sequence-3f3a4328a1f3-active.png) | 4521ms仍活2个，[after-span](../bin/0.17.52/acceptance/r94-spn-sequence-r0/frames/spn-sequence-3f3a4328a1f3-after-birth-span.png)，按冻结退休门预期失败exit1 |
| 新96edc12／PID306888 | 1229ms两者均红，[active](../bin/0.17.52/acceptance/r94-spn-sequence-r0/frames/spn-sequence-96edc12f9b57-active.png) | 4511ms活跃0，[after-span](../bin/0.17.52/acceptance/r94-spn-sequence-r0/frames/spn-sequence-96edc12f9b57-after-birth-span.png)，工具oktrue |

[旧会话](../tmp/r94-render-coverage-20261104/fixture-work-old-r0/summary.json)完成sample895>894、2077>2070；[新会话](../tmp/r94-render-coverage-20261104/fixture-work-new-r0/summary.json)Doc1d8206b47c4c7ea0a82a8b0f1072b30f、camera2／environment2，simulation5的sample842>835、simulation7的2161>2159。父逻辑来源及各严格capture receipt保原件；旧失败不降为工具故障，新图不借改输入通过。

## 正式原图、清理与剩余边界

新[正式原图会话](../tmp/r94-render-coverage-20261104/visual-product-r0.json)source96edc12／PID324264，Doc4d069403f7b6d06d16bccbbe96094755、6146摆放、cam2／env2／sim1、sample12>11、error空、paused=false、Save0。根亲看[冰岛PNG](../bin/0.17.52/acceptance/r94-spn-sequence-r0/formal-original-ice.png)，D32连续冰地保持，D041仍在；[五图目视回执](../tmp/r94-render-coverage-20261104/visual-review-r0.json)不冒全图／全类或原机像素配对。

[清理回执](../tmp/r94-render-coverage-20261104/cleanup-r0.json)：两专用进程finally terminate＋wait的退出1属于受控清理，不是产品失败或正常Close。旧正式324044经EXE核对后Kill＋Wait，唯一oldbase60,657,685B及两专用base各133,842B删除；新正式324264播放中并保只读base。6个新GoWork一次无Force／重试清成功，旧6处拒绝残留不动；A／B只读、C实现与常量修正wt均归档清理，本维护wt合后根处理。

多层SPN Unsupported候选撤回：work37／422与424已更正CAnim+3C为销毁回调，未证子实例自身可视EVTS应递归注册，不列native必修。本轮未改这条旧V3政策；PREM完整ownFX树只留后继源审／计划候选，未实施，不与本次索引0修复混记。

未跑race、旧大GPU矩阵、全仓、独立性能、保存冷开／编辑新矩阵；新旧动画相位及原机像素未配对，未扩声音／游戏模拟／多层事件。后继继续具体可见消费者与D041待证，整体渲染尚未完成。
