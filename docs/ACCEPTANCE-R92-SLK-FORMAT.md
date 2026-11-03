# R92 SLK格式坐标限定验收

2026-11-03。本批补齐F／C坐标继承，恢复既有可见事件资源入口；CPU、真实冻结表及受控事件新帧形成限定检查点。整体渲染覆盖未完成，主目标继续进行，原图Save0。

## 来源与实现

[计划与完整实现](R92-SLK-FORMAT-COORDINATES-PLAN.md)5b43990已合入7be5ed84f5de15907720f7d4b090bbe5e9747a05；实际正式EXE及本轮CPU／表核对均保7be5ed84来源，不挂后续维护HEAD。版本0.17.52、FW7bcb／libs14ec不变。

F仅更新X／Y，只有C的K生成值／CellInfo；原无K C注释坐标、C显式覆盖及缺省继承、typed／引号／坏值分类和预算保持。实现阶段唯一一次full-off三Go文件gofmt退出0，未自行运行测试或产品。

## CPU与真实冻结表

根集中CPU首遍exit0，两包终态均pass；解析[原始jsonl](../tmp/r92-slk-format-20261103/cpu-r0.jsonl)统计5完整父、13子、18含父PASS，0fail／skip，见[结果](../tmp/r92-slk-format-20261103/cpu-result-r0.json)及[实际环境](../tmp/r92-slk-format-20261103/cpu-go-env-r0.json)。本次维护只统计已有终态，没有重跑。

| 完整父 | 子数 | 终态 |
|---|---:|---|
| TestSLKFormatRecordCoordinateInheritance | 1 | pass |
| TestR78ParseCarriesColumnAcrossRecords | 0 | pass |
| TestR9SLKTypedCellPreservesIAndFWithoutStringCoercion | 11 | pass |
| TestR9SLKTypedMetadataKeepsLegacyQueriesAndErrors | 0 | pass |
| TestR84SceneImportEventResourcesAndMark | 1 | pass |

[公开Parse核真实C813冻结表](../tmp/r92-slk-format-20261103/table-probe-result-r0.json)解析50行，DHLB的19项独立原文字段与[事前expected](../tmp/r92-slk-format-20261103/c813-expected-r0.json)全等、differentFields为空；不是50×19项全表核验，也不是原C813整图事件绘制验收。

## 正式产品与受控事件新帧

- [正式构建](../tmp/r92-slk-format-20261103/product-build-r0/build-result.json)readytrue／exit0，实际source7be5ed84。PID231156保留原刷刷刷地图，6146 placements、Save0；[三同机位观察](../tmp/r92-slk-format-20261103/visual-product-r0.json)与[PNG](../bin/0.17.52/acceptance/render-errors-r92-r0/)根已逐图看，R90比例／R91蓝面保持，黑矩形仍在；[实际读图记录](../tmp/r92-slk-format-20261103/root-visual-review-r0.json)同时保正式三图、r0区分不足及r1来源。
- r0受控fixture计数delta=3通过，但红SPL与UBR重叠白饱和，根未确认SPL可见；该原件保留，不表述成两类实际draw都已确认。
- r1仅将fixture空间分开，产品仍用同一正式7be EXE未重建，原时窗／计数／颜色expected未放宽。根亲看[ground-events.png](../bin/0.17.52/acceptance/r92-ground-events-r1/frames/ground-events.png)：UBR中心512／half190的大白方、SPL中心852／half40的红小方分离可见，间隔110；r1承两类实际绘制。
- [r1会话](../tmp/r92-slk-format-20261103/fixture-work-r1/summary.json)oktrue、capture completed，deltaFired=3／SplatsCreated=3、其他具名0、EventSplats=4；Doc61aa6cbbcece744f03a5601635aeabd7，revision1／camera2／env2／sim5／SampleSerial2938。目录或计数并未单独替代图像证据。
- [r1构造来源](../tmp/r92-slk-format-20261103/fixture-build-result-r1.json)及[环境](../tmp/r92-slk-format-20261103/fixture-env-r1.json)保构造器source／独立expected先写记录；工具[最终输入已归档](../tmp/r92-slk-format-20261103/lanes/event-frame/final-source/)，不冒原图新增作者／保存验收。

## 未决边界与收口

[D041冷Z复核](../tmp/r92-slk-format-20261103/lanes/d041-visibility/cold-z-closure-r1.json)及[原flags记录](../tmp/r92-slk-format-20261103/lanes/d041-visibility/flags-and-cold-z-r0.json)给出所查H7各角=118，与DOO.Z吻合，排除该位置的冷Z解释；没有改产品，也不由作者高度吻合推出实际native提交／深度全正确。黑矩形差异仍保未决，不阻塞其他覆盖建设，不盲改深度／priority或隐藏对象。

本批没有race、独立大GPU、Save后冷开／恢复或全覆盖矩阵；真实缺行／坏贴图等原拒绝保持，不能称所有SYLK或所有事件资源均已补全。[KGAC动态通道现有链](KGAC-WIRE-REVIEW-20261103.md)当前正确，不重复列缺证。

旧PID314868已核身份停止、Wait并清其ownedbase，见[记录](../tmp/r92-slk-format-20261103/previous-product-stop-r0.json)。[本轮清理](../tmp/r92-slk-format-20261103/cleanup-r0.json)：5／5新GoWork普通删除成功；fixture PID291500／318304均由工具finally terminate＋wait退出，只清两份fixture ownedbase；旧6处GoWork未动，正式PID231156保留。[B归档及worktree清理](../tmp/r92-slk-format-20261103/event-frame-archive-r0.json)退出0。

后续继续按当前真实资源／消费者选择覆盖块，性能只随修复和功能穿插；本报告不授权新产品或扩大GUI／游戏模拟／保存矩阵。
