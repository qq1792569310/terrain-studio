# R97 水面局部灯独立八槽限定验收

2026-11-04。[计划](R97-WATER-LIGHT-SLOTS-PLAN.md)限定范围首轮通过CPU、单GPU父及正式原图常规呈现，无失败／窄修／重跑；整体渲染目标继续，性能仅穿插。本维护不替代实际产品来源，原图Save0。

## 改动与来源

C计划8debb50由根FF至B，完整2619505合为`0afce4620a56a6ed3a9a8ca33e09ff25eb38a69a`，恰原八件白名单。水面保Unit DNC、地表／崖坡保Terrain，各按本域八槽剩额取同chunk一次max排名的前缀；Terrain截断副本保旧packed字，共享行只缓存低位地址，各receiver独立count。零额度／关灯／请求顺序、旧上传前缀、PerFlight与行容量保持，无shader／SPV／ABI／FW／producer改动。

[正式构建](../tmp/r97-render-resource-light-20261104/product-build-r0/build-result.json)actualsource0afce462、readytrue／exit0、0.17.52／22,589,952B，source.preserved与runtimePackage.sourcePreserved均true，FW7bcb／libs14ec固定。CPU／GPU／原图实际源相同；tracked产品diff空、原??nul保持，不称整个工作区clean。

本批改变R89d D1的当前V3八槽政策，原生M39水面DNC组选组仍未证；封存旧计划／报告不重写。双DNC producer可达性沿[C源审](../tmp/r97-render-resource-light-20261104/lanes/c-water-policy-r0/proposal-r0.md)，不冒本GPU父实际经过MPQ importer或原机组选组验收。

## CPU与实际GPU

[验证汇总](../tmp/r97-render-resource-light-20261104/verification-summary-r0.json)：CPU三完整父／12子＝15PASS、0fail／skip、exit0；唯一GPU父1PASS、0fail／skip、exit0，均首轮。CPU父为`TestR97WaterLocalLightBudgetsAndFrozenRows`、`TestR89dCliffLocalLightRowsMatchTerrain`、`TestR89dWaterLocalLightByLighting`，核独立count／旧Terrain前缀、双请求顺序、多capture冻结、零额度／关闭与行满。

GPU仅`TestR97WaterLocalLightDNCBudgetGPU`，一个host两张completed＋presented capture。实际窗口120×64，请求96×64经原host得到宽120；水／地控点仍按输入view的3W/4／W/4及H/2取5×5，不从got找色。[事前expected](../tmp/r97-render-resource-light-20261104/lanes/b-water-design-r0/gpu-expected-r0.json)运行前冻结，与实现literal一致，未按结果校准。

| DNC方向灯数 | 水RGBA | 地RGBA | 根实际查看 |
|---|---|---|---|
| Terrain2／Unit1 | [48,175,48,255] | [48,48,48,255] | [右水绿／左地灰](../bin/0.17.52/acceptance/r97-water-slots-r0/terrain2-unit1.png) |
| Terrain1／Unit2 | [48,48,48,255] | [48,175,48,255] | [右水灰／左地绿](../bin/0.17.52/acceptance/r97-water-slots-r0/terrain1-unit2.png) |

两区5×5全部通过RGB±2、G≥160／≤64及R/B≤64门。[完整实际回执](../bin/0.17.52/acceptance/r97-water-slots-r0/actual-r0.json)：Doc“R97水面独立八槽”、Scene901／rev1／cam1／sim1，env1→2、sample1→2、submission1→2、DeviceEpoch1、FlightCount3、slot0→1。只证renderer真实两域贡献，不扩为全部GPU矩阵。

B四Go唯一格式与actual env已归档`lanes/b-implementation-r0`：完整22项／off，GOENV实际空、GOWORK／GOTELEMETRY off、telemetry沿r76实际TEST目录，未设GC变量。沿[B入口源审](../tmp/r97-render-resource-light-20261104/lanes/b-water-design-r0/proposal-r0.md)使用无app配置加载入口；无TransferSource窥探或r3逐上传读回observer。

## 正式原图与撤回项

[正式会话](../tmp/r97-render-resource-light-20261104/visual-product-r0.json)actual0af／PID268352，Doc163aa4424ad7430323cd7fa8ea944694、6146摆放、cam2／env2／sim1、sample12>11，renderError null／paused=false／Save0。根亲看[右下一图](../bin/0.17.52/acceptance/r97-water-slots-r0/formal-original-right-lower.png)：水底地面与装饰在，D041黑覆盖仍在，见[目视回执](../tmp/r97-render-resource-light-20261104/visual-review-r0.json)。只承正常原图一机位，不替代不等DNC夹具或原机像素。

work72 R04的产品修复前提已被[本轮只读源审](../tmp/r97-render-resource-light-20261104/lanes/b-resource-review-r0/source-conclusion-r0.md)撤回：FW CPU冷登记、owner entries有界cache及Destroy可达退休，不能由scene.refs遗漏推出失主；该项无产品／Go／新增验证，不加rollback防御框架，旧work72报告冻结。

## 清理与未运行边界

[清理回执](../tmp/r97-render-resource-light-20261104/owned-cleanup-r0.json)：新268352及只读base保留；旧319544经exact EXE Kill＋Wait已退出，ExitCode原值null，只删唯一旧owned base60,657,685B。四新GoWork一次NoForce全清、0错误；旧6处拒绝残留／暂停wt／nul不动。B R04只读／C计划／B实现三新wt已归档移除，本维护wt待根合后处理，不预填已清。

未跑race／整仓／旧R5大GPU／性能／新增编辑Save冷开矩阵。根round128MiB、C／B各16MiB沿计划；版本、pins、原图与配置保护保持。D041已异步请求新事实，研究仍23b31900，不新做PE／客户端取证，不改作者或隐藏对象抹差异，也不阻独立渲染错误与覆盖建设；整体目标未完成。
