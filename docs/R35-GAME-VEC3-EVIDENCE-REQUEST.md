# R35 Game KGTR／KGSC完整vec3资料请求

2026-10-28。本页按[资料请求授予](../tmp/r35-native-vector-intake-20261028/root/request-docs-grant-r0.json)和[根源审裁定](../tmp/r35-native-vector-intake-20261028/root/audit-decision-r0.json)入账，只有KGTR／KGSC完整vec3候选的精确资料门，不是产品行为合同或实施计划。当前状态只见[施工顶部十字段](CONSTRUCTION-PLAN.md#当前状态)。

当前项目保存基线为`2df49751b8d83221228b45993e820ed4387fee87`；实际产品仍为[0.17.14／R34限定验收](ACCEPTANCE-0.17.14.md)的clean`54ce4c664c05d9431a9c471b1d44b1109b557a2b`。本页不新增产品版本、API、测试预算、算法替换或运行通过，不改R34已封计划／报告／gold。完整目标保持active，旧blocked计数不沿用，局部缺体不表示全部渲染工作blocked；KKWE真实编辑未启动。

## 已收来源与准确归属

[r0来源事实](../tmp/r35-native-vector-intake-20261028/root/source-snapshot-r0/facts.json)和[r1补充事实](../tmp/r35-native-vector-intake-20261028/root/source-snapshot-r1/facts.json)共冻结七份文字，根均核`copyByteEqual=true`。以下大小和LastWriteTimeUtcTicks指快照形成时的外部源，冻结副本自身的mtime另记在facts；不把两者混用，不计算文件hash。

| 外部原始路径（相对E:/_Project/war3/war3dll） | 源大小 | 源LastWriteTimeUtcTicks | 冻结副本与收录说明 |
|---|---:|---:|---|
| work9_war3exe/game_dll/z11_idecomp_6f760000.txt | 122142B | 639223571962395159 | [r0正文](../tmp/r35-native-vector-intake-20261028/root/source-snapshot-r0/z11_idecomp_6f760000.txt)，facts记tracked-clean |
| work9_war3exe/game_dll/z11_feat_6f760000.json | 325567B | 639223569708508285 | [r0目录](../tmp/r35-native-vector-intake-20261028/root/source-snapshot-r0/z11_feat_6f760000.json)，facts记tracked-clean |
| work9_war3exe/game_dll/z12_feat_0x6f78.json | 133664B | 639223569317896368 | [r0目录](../tmp/r35-native-vector-intake-20261028/root/source-snapshot-r0/z12_feat_0x6f78.json)，facts记tracked-clean |
| work15_model_format_engine/billboard_evidence/0x6F77BB80.json | 8335B | 639265313046948348 | [r0完整KGTR caller](../tmp/r35-native-vector-intake-20261028/root/source-snapshot-r0/0x6F77BB80.json)，外部untracked既有交付 |
| work15_model_format_engine/billboard_evidence/0x6F77B620.json | 4480B | 639265313523383938 | [r0完整KGSC caller](../tmp/r35-native-vector-intake-20261028/root/source-snapshot-r0/0x6F77B620.json)，外部untracked既有交付 |
| work9_war3exe/game_dll/z12_feat_0x6f81.json | 83258B | 639223569491883614 | [r1 loader目录](../tmp/r35-native-vector-intake-20261028/root/source-snapshot-r1/z12_feat_0x6f81.json)，目录不作完整体证明 |
| work15_model_format_engine/notes/mdx_chunks_engine.md | 41934B | 639264517005384386 | [r1字段说明](../tmp/r35-native-vector-intake-20261028/root/source-snapshot-r1/mdx_chunks_engine.md)，r1状态记录为外部未跟踪既有说明 |

研究仓Head`50c15e1a1942f0c7396744c1097f6463c6014f71`只是快照时的仓库上下文。BB80／B620两份文件在前后selected status均为`??`，不能称已收入该Git提交；本页按各自原路径、大小、mtime和逐字节副本采纳。字段说明同样不冒Git收录。未改外部源，不新采原PE／IDA／客户端材料。

## 直接差异、已有caller与未知范围

77AAD0完整伪码已在r0正文第4151–4343行，不再索取。其第4299–4311行直接给出：负den只补一次当前SEQS的`End-Start`，并把signed delta／den分别落f32再相除；第4303行的140B是运行内存中当前SEQS记录的定位，不是GLBS表或wire记录大小。此结论来自vec3入口自身，不从R34标量分派推断。

当前[classic_track.go](../internal/war3/mdx/classic_track.go)第65–137行的共同pair在global分支使用GLBS period，ratio为f64商后落f32；vector各模式还有独立f64求值。这是已证读侧差异方向，但九体未齐前，不足以审定完整Game vec3的全部字段、搜索边界、三分量数学或可见结果。不能只修ratio／period就把候选拆成半个产品模块，也不能据此宣称所有现有KGTR／KGSC资源必然显示错误。

| 已收函数 | 可以使用的正面事实 | 不可直接类推 |
|---|---|---|
| 0x6F77BB80 | KGTR完整caller用临时零默认接vec3结果 | 不把无写入／返回状态解释为R34持久alpha槽的carry |
| 0x6F77B620 | KGSC完整caller用临时1默认；没有成功值不施缩放 | 不为vec3增设标量State／no-write历史，亦不把临时1当上一帧scale |
| 0x6F77AAD0 | count／stride／窗口／gid、local／global、单键、mode0及inline mode1已交 | 不从入口或目录补造cubic叶、搜索边界和loader字段交接 |
| 0x6F789E30、0x6F789940 | 13B与16B既有正文可复用 | 不再列为缺体，也不能用它们代替九体 |

R34共同八体、78A1B0、float copier、标量loader／F和Horner原件已有，继续按原域引用；不把标量Hermite公式、裸槽映射、F／carry生命周期直接套到三分量。KGRT mode3 identity已有，不再误列KGRT缺陷。本轮只请求KGTR／KGSC，不扩RGB、TXAN、KMTF、环境、PREM、附件、局部灯或CDoodads。

## 仅需补交的九个完整体

下表长度来自已有函数目录，合计1518B，**只证明目录尺寸，不证明完整正文已经交付**。需要覆盖完整函数头尾、分支和调用的文本；仅头部、calls列表、尾部摘要或“同前”说明不能补齐实际ABI／字段／运算。

| Game地址 | 目录长度 | 本体解决的精确问题 |
|---|---:|---|
| 0x6F789B10 | 46B | vec3 Hermite wrapper，完整四参数槽、寄存器／栈参数及出参ABI |
| 0x6F7893C0 | 321B | vec3 Hermite leaf，三分量实际裸槽、Horner引用、各SSE乘加／落值及输出次序 |
| 0x6F789A60 | 46B | vec3 Bezier wrapper，完整四参数槽及ABI |
| 0x6F789080 | 321B | vec3 Bezier leaf，三分量裸槽与SSE求值／存储次序 |
| 0x6F77B1E0 | 89B | global key搜索的边界、比较、输入／返回及隐式ABI |
| 0x6F77B2A0 | 37B | local下一索引与窗口回绕，实际边界和返回规则 |
| 0x6F789830 | 136B | 可达local多键搜索边界，完整比较与索引选择 |
| 0x6F81BD40 | 261B | KGTR vec3 loader，文件字段到compiled记录的实际步长、分量／切线写槽及mode分派 |
| 0x6F81BC30 | 261B | KGSC vec3 loader，同上并核与KGTR的真实差异 |

对wrapper／leaf，请保真实操作数、引用常量定位及其f32位型、临时存储与返回顺序；若引用已经交付的Horner／copier，只给准确引用即可，不重交共同函数。对搜索，请给实际signed／unsigned比较、恰键帧、首尾和回绕分支，不用高层“二分搜索”注释代替正文。

对81BD40／81BC30，允许一份完整本体加另一份**完整差异对照**去重；对照需足以覆盖另一份的tag／字段、步长、写槽、默认处理与调用差别，不能只称“大体相同”。先补这两个loader本身，不扩索allocator或其它无关helper。不得用标准MDX说明或R34标量16B记录预填vec3 compiled布局。

## 补齐后再审的完整消费者

资料闭合后，项目再沿以下现有真实路径审定完整模块，本页不设计新API或测试预算：

- [classic_sample.go](../internal/war3/mdx/classic_sample.go)：节点translation／scale读值进入stack／world、Bone palette、组矩阵及实际顶点，不能只验证孤立ratio。
- [ribbon_pose.go](../internal/war3/mdx/ribbon_pose.go)：共同节点世界矩阵与实际publication供GEOS／PRE2／RIBB使用，普通与mixed的读域须按真实消费者核，不凭材质名切换。
- [classic_sample_key.go](../internal/war3/mdx/classic_sample_key.go)与[classic_publication.go](../internal/war3/mdx/classic_publication.go)：缓存等价及proof必须与真实vec3读取一致；不能仅换数学而留下旧证明，也不先关缓存或复用R34标量carry框架。

当前只收九体的既有文字及精确引用。若原文已经交付，给准确文件／行／地址即可；不重复77AAD0、两caller、R34共同八体／loader／F／Horner、789E30／789940，不索原PE、整引擎或原机全帧，不要求Game具有V3 Undo／HTTP／Save机制。只有补文后的完整源审才能另行授产品计划；本次无算法施工、类型／测试／产品／HTTP／GPU执行或新版本。
