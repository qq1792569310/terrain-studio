# R92 SLK格式记录坐标与可见资源入口补全

2026-11-03。基线18c2ca368fdf44deba25a68f5a3f2c4b657eb91e；KGAC说明性更正已独立保存，实际已验产品仍561a144／0.17.52。根已审定完整源计划并授C整批实现，代码与夹具已完整落地，与计划同提交待根五父CPU及真实新帧验证，不预填通过。阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 真实源与准确语义

- 根已交完整冻结[UberSplatData.slk](../tmp/r86h/probe-c813/UberSplatData.slk)，37901B，本次只读该冻结文件、未读原图。第366行`C;Y1;X5;A...`是无K注释记录（A正文省略），已设置Y1／X5；367行`F;X1`后368行`C;K"Name"`应继承Y1并写X1，369／370继续F换X2→comment。401／402是X18→EndR，403／404是X19→EndG；411行`C;Y2;X1;K"INIT"`明确切到下一数据行，不应臆加默认Y。
- [work72 reader对照](../../../war3dll/work72_v3_render_asset_audit/docs/02-V2-V3资产格式解析对照.md)第37–61行已有F／C坐标及HiveWE reader佐证；不冒原生SYLK parser反编译或完整标准支持。当前V3 Parse只收C，导致该源F换列失效，表头／数据错列，现有SPL／FPT／UBR资源不能正常绑定。
- F只用显式X／Y更新持久坐标，缺省维度沿最近F／C；C显式X／Y优先，缺省维度继承。无K的C注释仍只更新坐标；F不生成值／CellInfo、不创建数据行或计cell预算。F的W／C／R／P／FG／SM格式字段不当X／Y或业务值。

## 完整授权写集与保护范围

产品仅`internal/war3/slk/slk.go`，沿现splitFields及行列校验就近区分F／有值C；不只放宽prefix if，不造新parser／编码器。测试仅`carry_r78_test.go`、`sceneimport/event_resources_r84_test.go`。维护仅本计划与施工表顶部；KGAC独立更正、旧报告／合同／AGENTS不再改。

64MiB／4096列／1Mi单元与Y上界不变，C既有typed／引号／重复覆盖语义不变；坏F坐标保原非法行列错误，坏读取／SLK／非空坏值不catch成缺失或客户端回退，不造默认白／零值，不扩预算／GUI／作者／保存链。

## 定向正确性与实际新帧

独立人工字面SLK沿完整源先放无K的`C;Y1;X5;A...`、再F→C建Name／EndR／EndG列；固定TEST为255／128、NEXT为64／缺失，并用F-only行及C显式X／Y验证不造单元与显式优先。正文不由待测Parse／编码器生成，数值CellInfo expected事前固定；只补一个坏F坐标子，不造坏值矩阵。

根CPU五完整父：`TestSLKFormatRecordCoordinateInheritance`、`TestR78ParseCarriesColumnAcrossRecords`、`TestR9SLKTypedCellPreservesIAndFWithoutStringCoercion`、`TestR9SLKTypedMetadataKeepsLegacyQueriesAndErrors`、`TestR84SceneImportEventResourcesAndMark`。R84原父加合法Excel式SPL／UBR表到真实模型EventBindings／固定参数的断言，保旧坏值分类，不能仅验Parse返回成功。

根沿既有已知C813成员／资源入口确认实际表的目标行和事件绑定，再经原event runtime→GroundSplats→既有draw取得同Doc／当前Scene新frame与聚焦PNG，实际看目标贴地效果；不另扫图或造框架，不把非空目录当画出。若该图未达事件时刻，沿既有合法R84事件夹具触发；正式实际路线／source如实记录，不冒所有事件资源已补全。

不扩race／大GPU／性能内存／编辑保存恢复矩阵，原图Save0；ROC7/9与局部灯细化暂后排，不并本轮。C唯一一次full-off三文件gofmt实际退出0，继承既有22项环境／TEST实际r76目录、TMP与TEMP改own槽，未另跑go env或执行Go测试／产品／HTTP；静态检查及暂存范围按本提交记录。根集中正确性与实际新帧，B独立准备既有R84最小Map／seek入口，C不另造工具。自有tmp≤16MiB，禁config、文件hash、派生／清理及第三方／其他wt写入。
