# R92b ROC单位／物品只读入口

2026-11-03。基线47714076f8c3c3a5f16321b72e92d380d62fc934；已验实际产品仍7be5ed84／0.17.52、pins不变。根已审定完整计划／现行准入合同并授八件整批实现；代码与夹具已落地，尚待根CPU／实际新帧验证，不预填通过。阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 布局与最窄实现

依据[A已归档字段／wire方案](../tmp/r92b-roc-unit-preview-20261103/layout-review/proposal-r0.md)及已交n4-02第309–420行条件正文，只准精确7/9与8/11，不按文件名或version大小猜分支。

| 每条记录 | 7/9 | 8/11 |
|---|---:|---:|
| 固定段 | 51B | 55B |
| 掉落后扩展 | 12B | 24B |
| 空数组、random=-1最短记录 | 91B | 107B |

按pair就近选三长度，原掉落／库存／技能／random各正文及12B尾全部扫描保留；owner／HP偏移、finite／计数／文件耗尽、nil-on-error保持。未知交叉pair仍拒，不能只放宽版本if。不增公开字段、policy类、encoder、回退、缓存或预算，sceneimport产品无需改。

完整白名单8件：`internal/war3/units/{units.go,units_test.go,testdata/classic-7-9.doo}`、`internal/sceneimport/unit_item_resources_r75_test.go`；本计划、施工表顶部、INTERFACES现R75段及D-01的R75段／单位能力行。旧R75计划／验收、524B冻结件、D-02保存链及其他产品不改。

## 独立输入与定向验证

按A事前表手写452B字面wire：16B头W3do／7／9／4；四记录131／95／99／111B，起点16／147／242／341，尾452。hfoo／ratf两可见源、bDNR／uDNR两marker；全部字段／哨兵及各random分支沿A冻结方案，不从TFT删字节、writer或got生成。

新断言扩既有父：另补16B头＋91B最短合法记录的107B文件，锁住count准入不能仍除107；坏布局只新增一短尾、一交叉pair，保原TFT坏值断言。R75同452B经真实原包Prepare→catalog4／Ready2／marker2→模型来源／World，核原成员纯值保全；World沿既有地表／静水政策，库存／掉落不造实体。

根集中两包三个完整父CPU：`TestParseClassicPlacements`、`TestParseRejectsMalformedClassic`、`TestR75SceneImportUnitItemPreview`；不race／全仓／大GPU／保存冷开矩阵。C唯一一遍full-off gofmt三Go实际退出0，沿显式tools／完整22项环境／TEST实际r76目录，TMP／TEMP改own槽；仅静态检查，不执行Go测试或产品。

根正式新build＋一张受控小图完成新帧；B复用同452B wire、team04红unit／青item的160边网格。CPU承catalog分母与两marker；HTTP无公共catalog面时只核playback2、实际字段／同身份新帧及PNG，不加observer或公共端点，不动旧GPU oracle。Save0，无编辑／随机游戏运行／单位writer。

独立452B已在产品改动前按手写hex落盘冻结；B只读复用，不改它。计划与完整代码同中文提交待根验；C仅三Go一次full-off格式及静态自检，不运行Go测试／产品。D041差异保未决但不阻塞建设；性能只穿插，不启独立优化。自有tmp≤16MiB，禁config任何访问、文件hash、清理／派生／第三方或其他wt写入。
