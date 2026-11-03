# R92b ROC单位／物品只读入口限定验收

2026-11-03。本批接通精确7/9布局，复用既有只读目录／模型／新帧链；原图Save0，整体渲染覆盖及主目标继续进行。

## 来源与范围

[计划与完整实现](R92b-ROC-UNIT-PREVIEW-PLAN.md)906817b已根审合入21a0993cfa60f6aa50c30329ad5452f4fddabd38。正式构建、CPU和实际frame按21a保源；版本0.17.52、FW7bcb／libs14ec不变，后续维护HEAD不替代EXE来源。

只准7/9与8/11，固定／掉落后扩展／最短记录分别51／12／91B与55／24／107B；变量段／尾、nil-on-error及原字段类型保持。独立452B事前字面、真单91B记录回归已落，旧524B件未改；不加单位writer、库存／掉落实体或游戏模拟。

## CPU与受控真实新帧

- [CPU首遍结果](../tmp/r92b-roc-unit-preview-20261103/cpu-result-r0.json)退出0；[终态统计](../tmp/r92b-roc-unit-preview-20261103/cpu-totals-r0.json)为3完整父18子、21含父PASS，0fail／skip，两包pass；[实际环境](../tmp/r92b-roc-unit-preview-20261103/cpu-go-env-r0.json)及原件保留。
- 三父为`TestParseClassicPlacements`、`TestParseRejectsMalformedClassic`、`TestR75SceneImportUnitItemPreview`。CPU承真实原包Prepare的catalog4／Ready2／marker2、模型来源／World及原成员保全；该新子例两记录位于测试地形外，World按既有政策保作者Z37.5／-3.25。
- [工具构造／构建](../tmp/r92b-roc-unit-preview-20261103/fixture-build-result-r0.json)首遍0，toolsource47714076且未导入units包；实际frame使用[正式21a构建](../tmp/r92b-roc-unit-preview-20261103/product-build-r0/build-result.json)，readytrue／exit0。工具来源不能混成产品来源。
- [运行会话](../tmp/r92b-roc-unit-preview-20261103/fixture-work-r0/summary.json)oktrue，playback Total2，UnitItem／独立World／来源／句柄检查通过；HTTP没有读取完整catalog，4／2／2属于固定wire与CPU层。
- 运行小图地面0，两个World按地面政策取Z0；与上述CPU图外保原Z是不同输入范围，不能混为矛盾或用运行got回填字面expected。
- capture completed：Docb0eb3fdb12612dfe2d9d50500ddd96c7，revision1／camera2／env2／sim2，SampleSerial202＞193。[根读图记录](../tmp/r92b-roc-unit-preview-20261103/root-visual-review-r0.json)确认[PNG](../bin/0.17.52/acceptance/r92b-roc-unit-frame-r0/frames/roc-unit-item.png)红大／青小两分离三角实际画出；不以播放数或来源键替代图像。

## 正式原图与未决边界

[正式原图观察](../tmp/r92b-roc-unit-preview-20261103/visual-product-r0.json)completedtrue，source21a／PID318840／6146 placements／renderError null／Save0。根亲看[右下PNG](../bin/0.17.52/acceptance/render-errors-r92b-r0/right-down.png)，蓝色面／地板圆盘保持R91修复，黑矩形仍在；本轮仅一机位，不冒重跑旧三机位或全覆盖。

未跑race、全仓、大GPU、性能、Save后冷开／恢复或单位编辑矩阵；8/11旧范围保留，其他交叉pair／skin／13不准入。D041仍未决，V2同因的静态排除仅在现行错误页日期追加，不改旧报告或盲改产品。

## 归档与停止

实现[已归档并移除source worktree](../tmp/r92b-roc-unit-preview-20261103/implementation-merge-r0.json)，原件在lanes/c/implementation；[B工具归档清理](../tmp/r92b-roc-unit-preview-20261103/event-frame-archive-r0.json)退出0。

[cleanup-r0](../tmp/r92b-roc-unit-preview-20261103/cleanup-r0.json)记录3处新GoWork清成功、fixture PID134116成功后工具terminate＋wait，owned133954B base已清。该工具停止导致exitCode1，不作产品失败；会话与完成capture原件保持。旧6处GoWork未动。

[旧正式PID231156](../tmp/r92b-roc-unit-preview-20261103/previous-product-stop-r0.json)已核身份停、Wait并清自有base；新正式PID318840保运行。继续按真实消费者缺口建设，性能只随修复／实现穿插，本检查点不等全部目标完成。
