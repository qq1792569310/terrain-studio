# R95 PREM粒子子模型自身效果树限定验收

2026-11-04。[计划](R95-PREM-OWN-EFFECTS-PLAN.md)范围已通过定向CPU、正式构建与实际三区新帧；整体渲染目标继续进行，性能仅穿插。原图及实际MPQ会话Save0，维护HEAD不替代实际EXE。

## 实现范围与来源

实现5ad3341合为产品`7f2a6092e5b0aa6506e691b23662e553b205fa3d`：接入PREM子模型的GEOS／PRE2／RIBB／ATCH／嵌套PREM／LITE及纯FX根，保冷来源／切环／原预算。首次物化才构造；slot的ID／Generation1跨死活复用，不重抽种子或清未证carry；全部物化树保有并计费，活槽及原可见门才draw，父池退出／DocClose退树。

child白DefinitionRGB／Opacity255及冷profile不传父队色，保源材质本色与父alpha0原门。PREM与后续SPN共用同一system候选／CRT／ID／目录及银行，晚生RIBB付实际Quote后同帧发表，预留转actual不双计；PREM来源附件按实例隔离callback，NoEvents保同一候选。失败只退本次pose／CRT，不撤此前独立已接纳的globalStep。最终冻结收据统一计实际binding，R92e两夹具各一个晚生binding独立补128B。

[正式构建](../tmp/r95-prem-own-effects-20261104/product-build-r0/build-result.json)readytrue／exit0，actualsource7f2a609、0.17.52／22,588,928B，source.preserved及runtimePackage.sourcePreserved均true；FW7bcb／libs14ec固定。构建前后tracked产品diff空、仅原??nul，不称整个工作区clean。后续两修正仅同一个测试文件，EXE未重建。

## CPU与两次不同的夹具修正

| 批次／实际源 | 结果 | 责任与修正 |
|---|---|---|
| R0／7f2a609 | 23PASS／2FAIL，0skip | 同一Lifecycle父及纯PRE2＋RIBB子失败：暖重送恢复了上一包paused=true，夹具未在重送后恢复播放；f744740合dc119eb只补恢复播放及说明。 |
| R1／dc119eb | 23PASS／2FAIL，0skip | 已通过前段暂停／死槽／复生／隐藏／旧包，仅末尾误要求active PRE2在移除pose立即物理释放。60893ce合6be0ee6将退休接纳与下一维护释放分开，不改产品。 |
| R2／6be0ee6e9c51ea2557651a11718ad7634bd431b9 | 8完整父／两包／17子＝25PASS，0fail／skip，exit0 | 八父完整重跑通过，见[实际汇总](../tmp/r95-prem-own-effects-20261104/cpu-summary-r2.json)；不是首遍全绿或跨源拼接。 |

R0／R1原件均保留，两因不同。退休用例先断pool／draw归零且core仍保一模型／引用，再经现beginHostRound与完整stamp的globalStep实际维护断引用及ModelCount归零；漏RetireInstance仍会失败。首now的globalStep只立基点、不推进或抽随机，Life／LCG／旧gold及前段断言保持。

两新父承同帧发表／delta0、原ID复生、死槽持有、独立随机序、父外观隔离、附件／嵌套PREM／灯、实例来源callback隔离、pause／reframe／旧包与预算失败原子性；六旧父沿计划复用。R77自身历史／Save夹具按原范围执行，不能把原图及HTTP Save0写成CPU绝无Save。

完整22项环境／off；C三次各自唯一格式为11／1／1个Go及实际go env，原件归档于本轮`lanes/c-implementation-r0`、`c-testfix-r0`、`c-retirefix-r0`。GOENV实际空、GOWORK／GOTELEMETRY off、telemetry为r76实际TEST目录，未设置GC变量；CPU各轮及构建另保实际环境。

## 同一新EXE的一图三区实际绘制

[夹具构造](../tmp/r95-prem-own-effects-20261104/fixture-run-r0.json)时工作树基线5f74320，实际工具源为[归档fixture.go](../tmp/r95-prem-own-effects-20261104/fixture-source-r0/fixture.go)，build／construct均0，10份完整MDL解析／22成员，expected先于pack；冻结MPQ为136,663B／四摆放。实际驱动使用7f新EXE，Rate0 before→active两新帧，不是旧EXE对照。

[会话](../tmp/r95-prem-own-effects-20261104/fixture-work-r0/summary.json)：PID300284，Docba6f40eb6dc34cdcae5d72dd41539da1、rev1／cam2／env1；before为sim3、sample244>242，active为sim5、882>881。elapsed1256ms仅夹具观察时点；PREM5池／live8／drawn8、ATCH2、PRE2 draw1／8顶点、RIBB2条带／488顶点不代替图像证明。

根亲看[before](../bin/0.17.52/acceptance/r95-prem-own-effects-r0/frames/prem-own-effects-7f2a6092e5b0-before.png)与[active](../bin/0.17.52/acceptance/r95-prem-own-effects-r0/frames/prem-own-effects-7f2a6092e5b0-active.png)：A白PRE2粒子／青色带，B白附件／品红下层PREM，C灰接收面及周边地表新增绿色灯贡献，见[目视回执](../tmp/r95-prem-own-effects-20261104/visual-review-r0.json)。只承这组合法源的实际链，不外推全部组合或原机像素。

## 正式原图、清理与边界

[正式会话](../tmp/r95-prem-own-effects-20261104/visual-product-r0.json)source7f／PID309760，Docb655826c68b4e8a118265dc383102327、6146摆放、cam2／env2／sim1、sample12>11，renderError null／paused=false／Save0。根亲看[原图冰岛](../bin/0.17.52/acceptance/r95-prem-own-effects-r0/formal-original-ice.png)，D32冰地保持，D041黑覆盖面仍在；仅本轮一机位。

[清理](../tmp/r95-prem-own-effects-20261104/owned-cleanup-r0.json)：旧正式324264经exact EXE Kill＋Wait已退出，ExitCode原值null；旧base60,657,685B与夹具base136,663B删除。夹具finally terminate＋wait的退出1是受控清理，非产品失败／正常Close；新309760及只读base保留。八个本轮GoWork一次NoForce全清，旧6处拒绝残留／暂停wt／nul不动；A／B／实现／两测试修正五新wt已归档移除，本维护wt由根合后处理。

出生anchor＝Start／delta0及附件复生重基是V3钟政策，未证原机精确dt；未自动注册PREM visualEVTS／SND，不扩多层SPN。未跑race、全仓、旧大GPU、性能、编辑或新增保存冷开矩阵。后继继续具体可见消费者，D041按[精确需求](D041-NATIVE-VISIBILITY-REQUEST.md)等新已交事实，不重做已封预检或作为全局阻塞；整体渲染尚未完成。
