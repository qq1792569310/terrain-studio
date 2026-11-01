# R86m：PRE2合页预分配与末端GEOS视野提交

2026-11-02。基线`e71789e`，沿0.17.52；只处理同一用户原图的剩余绘制开销。本批限定实现、八父CPU／race及原图观察已收口，实际产品来源`2c7d15013033aba27268f7686dd18b2eed9da8e1`；卡顿仅部分改善，仍未达到War3流畅度。其它目标／worktree保持暂停，状态只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 责任与精确范围

[R86l限定结果](R86l-STEADY-PREVIEW-PLAN.md#2026-11-02限定结果与后续责任)已改善至约6.478次Presented／秒，但仍卡。[稳态profile-r3](../tmp/r86k-preview-performance-20261102/cpu-cum-r3.txt)的32.48 CPU秒中，appendNativeModels累计4.93、preparePRE2Page 2.85 CPU秒；全进程memmove／growslice不能全归此处，inclusive不相加。实现依[B残余稿](../tmp/r86k-preview-performance-20261102/b-residual-plan.md)，以本计划及根裁定为准。

| owner | 产品路径 | 测试路径 |
|---|---|---|
| B | `internal/render/pre2_material.go`、`internal/render/model_pages.go` | `internal/render/pre2_page_pack_r86b_test.go`、`internal/render/model_prefix_test.go` |
| C | 无产品变更 | 无测试变更 |

维护仅本计划、`docs/INTERFACES.md`、`docs/RENDER-BEHAVIOR.md`局部提交语义、`docs/CONSTRUCTION-PLAN.md`顶部及`docs/R86l-STEADY-PREVIEW-PLAN.md`末尾结果，共五文档。不改app／mdx、版本／ABI／SourceKey／摘要版本，不启动app残余计量提案。

## 两项功能合同

PRE2合页沿现q24首次扫描，仅对非空、首次出现的内容身份同时合计顶点／索引长度和原字节账；重复、nil、零索引规则保持。通过原newBytes／旧flight峰值预算门及原清页流程后，一次精确预分配，再按原order／FirstIndex顺序填顶点、加基址索引并单次登记资源；集合复用不重分配。真实Vertex布局不套用摘要48B。保原预算、错误先后、WORD和owner复制，不新增int不可表示fallback、模式或额外预算门。

GEOS仅在`appendNativeModels`末端、原PRE2／RIBB／water分支之后筛选，使用同帧`f.uniform`前64B冻结VP与现`visible(draw.geo.box, vp)`；明确屏外时不再生成该GEOS的blob／push／binding／run。unknown／非有限沿现visible保画，不因主网格屏外省略其FX或其他消费者。依据用户视觉大差不差目标，由根审定接受极端／边界微差，不扩全域GPU证明、区间框架、早采样裁剪或范围防御。

完整模型／标量／节点／FX准备、身份及失败门、两队列各10000前缀、排序、nativeExecutables层carry、帧摘要和准备统计全部不变；屏外项仍占前缀，不补入第10001项。保留顺序中的可见GEOS子集是正常视野提交，不是永久省对象／效果。PRE2／RIBB／water等仍按原目录提交，世界粒子不按父盒或中心裁剪；时钟、RNG、数量／步进、现预算、旧packet／flight／lease及冻结VP所有权保持。逻辑队列计数不冒作实际GPU run数量。

## 根集中八个完整父主

沿已证off环境，render包一次CPU120秒／race360秒，包含全部子项；编译与实际函数分开记录，不跑整包或历史硬写0.17.6的R26 GPU门，不扩修入口。

| 完整父主 | 范围 |
|---|---|
| 新`TestR86mGEOSViewportSubmission` | 普通／派生、20B／24B、屏内／外／边界／unknown、冻结VP、FX保留及旧packet |
| `TestR86bPRE2PagePacksDrawsIntoOneGeometry` | 实际合页顺序／索引／字节、去重、复用、变化与旧flight |
| `TestR13PRE2BudgetAndGPUPrepareRetry` | 原预算／准备失败／重试 |
| `TestR13PRE2FlightCopyOnWriteAndReceipt` | 旧flight正文和真实回执 |
| `TestR26RendererGEOSPrefixOrdinaryAndDerived` | 两队列各10000及提交子集 |
| `TestR26RendererGEOSAuthorVisibilityQualification` | 作者／层资格保持 |
| `TestR3RendererOrderComparatorAndWholeLayerConsumer` | 比较器与完整层消费 |
| `TestR4RendererSnapshotOldFramesCaptureAndRecovery` | 旧快照／capture／暖恢复 |

七个旧父名已用源码rg核定；新父在本批测试路径新增。R26实际run期望由原字面夹具独立推出：每队列前9999项在X=10000，接受的第10000项为屏内红，屏内蓝为第10001项且仍截断；故asset3／5各1，asset4／6各0，两队列仍各10000。不从got填期望，不改旧封存／像素原件。

## 同图验证与停点

根收齐并源审后在0.17.52新槽构建，使用只读`D:\dzclient\Game\Warcraft III Frozen Throne\Maps\dz\other\一起刷刷刷!_地形2.w3x`，同机位／scope，settled首帧后暖15秒、观察／采样30秒。核真实Presented／耗时、实际新产品GPU截图、效果／粒子和错误；比较合页、末端提交、复制与扩容，不预填收益，不把截图冒作动画全时覆盖或完整渲染验收。

tmp沿现`tmp/r86k-preview-performance-20261102/`共用64MiB上限，EXE／profile／截图放版本bin新槽。原图不保存，不关闭用户查看窗口；本次维护不Go／函数／产品／Git／config／文件hash／清理／派生或原PE新采。实际限定结果如下，不扩大为完整渲染或总体性能验收。

## 2026-11-02限定结果与停点

产品实现`c01371a`，其后仅修测试的nil／empty副本语义，最终来源为`2c7d15013033aba27268f7686dd18b2eed9da8e1`。[生产构建记录](../tmp/r86k-preview-performance-20261102/product-build-m0/build-result.json)为ready=true、exit0，版本0.17.52。

八个完整父主CPU／race最终全过。首轮c013的七个旧父均过，R26 race实际158.98秒；新`TestR86mGEOSViewportSubmission`四子只因测试以`append(nil, empty)`把真实非nil空队列副本变nil，DeepEqual误报失败。B仅改为`slices.Clone`，产品及独立预期未变；2c7仅复跑完整新父CPU／race通过，七旧父沿原来源保留，不把首轮失败改写为通过。原件为`tmp/r86k-preview-performance-20261102/r86m-render-{cpu,race}-r0.log`、`-r1.log`及`r86m-targeted-r1.json`，失败原件保持。

[原图preview-m0](../tmp/r86k-preview-performance-20261102/preview-m0.json) completed=true，相机rev1、同默认机位，30.219秒内Presented token421→645，约7.41265次／秒，对前4.8335约提升53%。粒子26625→27213，SampledInstances5945，最终VisibleGeosets119（动画时刻不同，不按此数反推跨时刻逐对象等价）。作者rev1，未保存。根已查看[first](../bin/0.17.52/acceptance/r86k-preview-m0/first.png)及[after-30s](../bin/0.17.52/acceptance/r86k-preview-m0/after-30s.png)，整体观感保持；实际新产品GPU截图与新Presented成功，生产PID2896窗口保留。

LastError仍留有旧presentation文字，不记作“无错误”。本批未重采CPU profile，未跑历史0.17.6的R26 GPU门或整仓矩阵；截图不冒逐像素或动画全时一致。约53%是同图相同机位的定向观察，不是整仓FPS结论，卡顿仍只部分改善。

后续完整全实例准备／冻结复制的候选责任依据仍为m之前的profile-r3，并非m之后的新profile。app残余计量、静态早裁等提案未获实施授权，不列已实现或自行恢复；原广目标及其它worktree继续暂停。本批限定实现／定向验证／原图观察至此收口，仍未达到War3流畅度。

根仅尝试清理本次六个已终态.test.exe时，exec_command在创建进程前被自动策略拒绝（blocked by policy），清理未执行且未改用其它删除路径，测试EXE及原件全部保留；不影响源码、产物或预览。
