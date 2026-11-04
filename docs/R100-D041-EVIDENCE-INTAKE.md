# R100 D041事实入账与需求纠错

2026-11-04。基线`e0db5334214f1e4803814f05c6bd627beff76be5`；本轮只消费已交文本、当前源码和旧冻结输入，没有已证可安全授权的产品差异。D041黑覆盖未修，整体目标继续；当前阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 来源与证据层

- [A最终原生源审](../tmp/r100-d041-visibility-20261104/lanes/a-native-review-r0/source-conclusion-r0.md)覆盖已找到的139190正文；[B渲染源审](../tmp/r100-d041-visibility-20261104/lanes/b-render-review-r0/proposal-r0.md)形成时A尚在核，普通提交链以A最终结论为准。
- [C真实输入结论](../tmp/r100-d041-visibility-20261104/lanes/c-input-review-r0/input-conclusion-r0.md)与[离线算术](../tmp/r100-d041-visibility-20261104/lanes/c-input-review-r0/frozen-input-math-r0.json)已归档；旧工具、产品和裸数组的来源限制各自保留，不冒本轮现场。
- 用户08／07文本当前未跟踪：分别12522B／11452B，mtime UTC分别2026-11-04T01:13:25.829095Z／2026-11-03T20:05:01.3098898Z；身份见上述A/C路径、大小和mtime记录，研究HEAD23b31900不能单独绑定，未计算文件hash。新增writer／KKWE尾段按用户静态文本层采纳。

## 本次采纳与撤回

| 项目 | 当前结论与限制 |
|---|---|
| MODL／SEQS来源 | 采纳129970的默认中心／半径及SEQS→CModelData／UCBoundsData来源，逐序列选择gate及半径0退首序列条件；不再索取这组来源，不能据reader反推未知单标量writer或scale烘焙。 |
| KKWE盒分支 | 采纳5AF330命中field5时的原点±r cube，idx=-1才走566480 fallback；尾段含有效XYZ scale及小跨度>0.1的XY长宽比修正。field5 reader不闭writer，ctor清零／未找到setter不等于缓存恒0。 |
| 08普通render解释 | 撤回3655D0→185BD0→1393F0为普通draw最后拒绝门，以及flags0x200000直接return1：既有n1原ASM明确是屏幕线段Pick，bit21只跳一次vt调用，后续仍继续。 |
| 真正普通提交 | 已找到368E30→184EE0→139190→1375C0与部件可见byte门；139190正文不再是缺项，且未将上述球测试作本级GEOS入队前置。139AE0等六平面／Sprite／CSpawn用途保留，不概括全部sphere测试仅Pick。 |

## D041真实输入对接

模型`TerrainCopy\cd12085b458896e711c40109.mdx`：MODL中心(0,0,0)／r1280，唯一stand[0,1000]的SEQS中心(0,0,-1280)／r1280；GEOS却是局部xy±128、z近0平面。仅一序列且MODL半径非零，依08自身gate不走perSeq或零半径fallback；没有native参考帧当前索引取值。

旧r2为diagnostic01864fb／productBase4c531；slot6019原点在其冻结V3相机内，最小平面内距约581.564，实际GEOS AABB与相机相交。这不证明当前EXE或native参考帧资格，也不选择entry+4／field5。裸profile的DefinitionScale1与实际顶点按现公式反解约4保留混源限制，不拼成最终World。

同源材质摘要为FilterMode2／Shading0x71／静态Alpha1，无KMTA／GEOA／KGAO；只作为既有输入，不重启纹理、深度或priority调查。V3实际最终GEOS门仍用采样组变换后的实际几何盒，不能因声明球已交就直接替换。

## 缩减后的原需求与本轮范围

[现行需求](D041-NATIVE-VISIBILITY-REQUEST.md)只保用户参考帧同一D041普通实例／节点的实际部件可见byte及是否进入真实提交路径：若拒，给所走门输入／结果；若提交，给关联标识／pass。不再索取139190正文、MODL／SEQS来源或566480尾段，不建议08的Pick hook，不增加动态抓取或整树调研任务。

本轮无产品／Go／测试／新frame／构建／GPU矩阵，没有修改接口、D-01或旧验收；未运行原PE／IDA／客户端，未访问配置、计算文件hash或清理。仅静态核受改链接与三文档暂存；A/B只读WT已归档移除，C维护WT由根合后处理。

正式产品仍为[R99已验](ACCEPTANCE-R99-DYNAMIC-UBER-LIGHT.md)的actual899401bbb34e0b72f6d1e79b642acf5fc4f05934／0.17.52／PID326156，FW7bcb／libs14ec不变，原图Save0；本轮维护HEAD不替代其构建来源。旧6处GoWork拒绝残留、暂停WT与nul保持；后继继续具体渲染错误与覆盖，性能仅穿插。

## 2026-11-04追加：09补证后的KKWE域归属更正

形成时上表把5AF330命中field5的cube分支与普通D041待证并列；[09专门源审](../tmp/r101-fx-local-lights-20261104/lanes/d041-dnc-review-r0/source-conclusion-r0.md)现由相机记录目录／key、构造字符串及相机模型缩放consumer闭链，确认该field5属于相机域。撤回其向普通DOOD／D041的推广及相应producer／scale烘焙前提，原函数分支算术不因此否定。

566480的局部盒×有效XYZ scale＋原点／0.1长宽比修正规则保留；未找到缓存生产者不等于缓存恒0，仍不足以判定D041参考帧提交。其余形成时正文与旧V3冻结输入不重写，现行域边界见[R101A入账](R101A-DNC-D041-EVIDENCE-INTAKE.md)和[原帧需求](D041-NATIVE-VISIBILITY-REQUEST.md)，本次不新增采集或产品修复。
