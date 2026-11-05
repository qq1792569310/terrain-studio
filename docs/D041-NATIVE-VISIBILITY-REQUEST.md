# D041原生可见资格最窄事实需求

2026-11-03。D041／slot6019黑矩形与用户KKWE参考仍有差异；此页列用户许可范围内尚缺的一手事实，不授产品修改、不要求先完成取证再建设其他覆盖。当前阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。代理不运行原PE／IDA或客户端取得新原件。

2026-11-04更正：用户08已补球来源和KKWE分支尾段，A又从既有原件找到真实普通提交链；[R100事实入账](R100-D041-EVIDENCE-INTAKE.md)缩减以下现行需求。形成时原第2／3项不再整项索取，不把已交来源和函数正文继续列缺项。

2026-11-04（09补证）域归属更正：[专门入账](R101A-DNC-D041-EVIDENCE-INTAKE.md)已闭5AF330的field5 cube主支属相机记录，不是普通DOOD／D041规则；撤回相应field5 producer／scale烘焙前提。566480规则保留，不新增用户缺证项目或动态采集。

2026-11-04（10动态报告）更正：[最新源审](../tmp/r101-fx-local-lights-20261104/lanes/d041-dynamic-review-r0/source-conclusion-r0.md)按用户RPM报告层采纳Game四实例匹配、6019有效矩阵及部件／骨可见byte，关闭这些已交字段缺项，不再索取Game部件／骨byte。原始RPM JSON／TXT未随交不恢复字段请求；下文仅保KKWE原参考域差异。

2026-11-05更正：原结论“KKWE原参考域未定因”；新结论为黑矩形由V3摆放世界矩阵缩放次序造成。依据是同一份10报告的6019矩阵：局部X→世界+Y×52、局部Y→世界-X×14，属T*S*R；旧V3按T*R*S把该块排成东西向。修正后D041仍提交并绘制，只是落回原生方位，见[D-01](RENDER-BEHAVIOR.md#普通摆放世界矩阵次序)。本页剩余的参考帧提交需求随之撤下，不再索取；下文按形成时保留。

## 已有事实，不重复索取

- [现有原体复核](../tmp/r91-geoa-static-20261103/lanes/rect/d041-native-state-review-r0.json)支持NoDepthTest／ZFUNC ALWAYS和signed priority；[冷Z](../tmp/r92-slk-format-20261103/lanes/d041-visibility/cold-z-closure-r1.json)与[V2双XZY同因排除](../tmp/r92-slk-format-20261103/lanes/d041-v2-cull/source-closure-r0.md)各保原层级，不再索取整套深度／priority或重复换轴资料。
- [实际上传前对照](../tmp/r92d-spn-prem-20261103/d041-input-review-r0.json)为source96ffb83＋overlay／productBase1b3，同Doc5df30acab6f09f408502fead734837d8、textureKey6e428434…efa634贯通selection／upload／capture，differences[]。这是地图BLP的CPU输入对照，不是GPU读回或原机像素。
- [既有研究精确检索增量](../tmp/r92d-spn-prem-20261103/lanes/research-leaf/closure-r0.md)基于研究Git23b31900及散落facts：137EF0确有139980／139AE0等到0D2060的六平面包围球测试与Sprite／CSpawn更新消费者，不能继续概括为“仅拾取”；仍未闭到本图普通D041最终draw资格。
- [R100最终原生源审](../tmp/r100-d041-visibility-20261104/lanes/a-native-review-r0/source-conclusion-r0.md)已采纳MODL／SEQS→CModelData／UCBoundsData及序列gate，这些不再索取。[09专门源审](../tmp/r101-fx-local-lights-20261104/lanes/d041-dnc-review-r0/source-conclusion-r0.md)更正5AF330命中field5属相机记录，不将该producer或scale烘焙列普通D041前提；566480局部盒／有效XYZ scale／0.1长宽比修正保留，ctor负结果不等于缓存恒0。
- 同份源审纠正08的普通render解释：3655D0→185BD0→1393F0为屏幕线段Pick，0x200000只跳一次vt调用而非直接return1；真实普通链368E30→184EE0→139190→1375C0及部件可见byte已有正文。不再建议该Pick hook，也不把139AE0所有六平面／Sprite用途概括为Pick。
- [C冻结输入对接](../tmp/r100-d041-visibility-20261104/lanes/c-input-review-r0/input-conclusion-r0.md)区分MODL中心0／r1280与单SEQ中心Z=-1280／r1280；本源按08自身gate不进perSeq／零半径fallback。旧V3世界顶点／相机不代native参考帧、旧profile1与World反解4不混源；10的新Game报告另支持6019的4×DOO有效变换，不外推其他三实例全部矩阵。
- 10匹配DOO行559／759／2016／6019；6019两部件byte均FF、两gate均0，骨0为7F／骨1为FF均非零，不能再以这些byte未取得或为0解释该快照被拒。行号只是匹配标签，不是原生对象序号；不提升为所有帧／FoW资格实测。

## 当前只保留KKWE原参考域差异

已交Game快照代入1375C0／1387E0静态分支，只能条件推导两部件可进入相应入队支；没有实际queue／DIP／最终黑像素现场，不记成已观测提交。但这项层级限制不恢复已交Game字段请求，不追加队列采集或新用户清单。

KKWE原参考域与最终呈现仍未定因，Game快照不能替代。更新09仍保留的部件byte待采与R99相机未记录句已过期，沿[已入账更正](R101A-DNC-D041-EVIDENCE-INTAKE.md)处理，不重做DNC或新采相机。现无可授产品cull差异，不隐藏对象、改作者／深度／priority或猜maxScale；不新增动态取证，其他渲染错误与覆盖继续。
