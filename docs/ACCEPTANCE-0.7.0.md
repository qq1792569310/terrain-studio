# 0.7.0 / R6限定普通崖坡模块验收

根已判本批限定模块通过，完整V3仍未完成，旧GUI动作内seek输入未验项保留。产品版本0.7.0；本报告按实际来源分清源码、集中合同、真实GPU、窗口及保存/保护证据。[R6原审定计划](R6-CLIFF-RAMP-PLAN.md)和所有失败/修复历史保留，旧0.6/0.5/0.4报告及封存不改。

## 1. 产品身份与证据边界

最终产品来源为 `b6721a2ea7985c6b23278584852378d2079736ca`；构建回执 `tmp/build/r6-production-r0/build-result.json` 为 ready、exit0、source preserved。生产 EXE 位于 `bin/0.7.0/b6721a2ea7985c6b23278584852378d2079736ca/r6-production-r0/terrain-studio-kaiju-v3-0.7.0.exe`，16799744 B，SHA256 `f3d58a418963c5a66ec048ecf42f2610cef3077f302fb68ea68a52bdc0c939f5`。来源指纹为 `65f06060baad61e8ee29a88f1b3bf0c2f474309b1ad4fe84f053b1b6c0e2b5cc`。构建、CPU/race、GPU、真实窗口、归档审计分别陈述，任何一层均不代替另一层。

本批限定普通 cliff/ramp 专用预览及合法 low14 高度更新的直接闭包：ground normal/display、独立崖坡geometry/normal/bounds、ground/cliff shade receiver与water同版局部依赖；不改editdoc的R2 pathing、作者/保存核生产。真实 Western 原件 RampFlag 总数为0，因此真实窗口仅证明本次干崖域；ramp 保持独立 CPU/既有审定覆盖，不称已经展示 Western ramp。现有层/坡/水/纹理拓扑作者门及未闭消费者边界继续保留。

## 2. 分源检查与失败保留

| 来源 / 轮次 | CPU 与 race 各自实际结果 | GPU / 其它边界 |
| --- | --- | --- |
| `435bb13`，r0 | 35主15子通过；water桥1主失败；observe/sceneimport/app/render四包122主因同一编译错误未执行 | 两个专用 shader 的编译与 spirv-val 共四步骤通过 |
| `5a7475f`，r1及同源尾部 | 113主120子通过、10主3子失败、0skip；旧35主15子仍属于435bb13 | 首次真实 GPU 主失败：2子通过、10子失败，37次完成读回分布14/14/9；resize失败中止后续门 |
| `a63a580`，r2 | 26主均有终态：24主29子通过、2主1子失败、0skip | 实际 serial1/slot0 fence 完成并复制49152 B，随后重建使 Present=false；0个 CaptureCompleted 双门回执，像素断言未执行。保留原汇总及另立分层澄清 |
| `b6721a2`，r3 | 精确两主复验：各2主9子通过、0失败、0skip | `r6-related-gpu-r2` 完整唯一主1主12子通过，实际 GPU 已执行，来源前后保持 |

[最终逐名覆盖汇总](../tmp/acceptance-0.7.0/concentrated-results-final-r0.json)对CPU/race各158主取最后实际执行来源，均为pass，无缺终态；notOneSourceFullRerun=true。这是初轮及修复后的分源检查链，不表述为最终 SHA 重跑全部158主，也不把多轮重叠主/子计数直接相加。逐名最后来源分布为435bb13的29主、5a7475f的103主、a63a580的24主、b6721a2的2主；CPU/race相同。r3修复仅三个既有渲染合同和当前文档，生产未再变化；原始失败不删除、不改成未执行。第二次 GPU 运行使用 `gpu-r1-layer-clarification-r0.md` 更正旧汇总中的“0完成读回”用词。

最后完整 GPU 主包含真实128×96→192×128→128×96；原日志独立统计44次图像fence复制，slot0/1/2为17/13/14。三次无截图准备 probe 独立列记，均不计这44次图像复制、PNG、固定像素控点或三 flight 覆盖。完整主通过不等于原 D3D8 像素 oracle，也没有普通FPS或旧benchmark结论。

## 3. 真实原图、冷基线与暖高度

原图 `西方世界的劫难7 1.7.6.w3x` 为232905738 B，SHA256 `62aa60a66f802d79567d9600913f75ee75a12af90f7e728340c426515404bfee`。第一实例 PID182108，DocID `eb1a6213cdda11f1a2ffcc130edda76e`。在任何作者修改前冻结 Rev1 完整 selector3：1920×1920，共3686400 B、900次查询，SHA256 `975046b2a0849742813987b1749c88db1a51f8138c3ec428cbea040ea67a33fe`。

API 在点(260,102)令 low14 从8192变为8448，完整7B由 `[0,32,0,32,6,76,4]` 变为 `[0,33,0,32,6,76,4]`，Rev1→2。Undo至Rev3、Redo至Rev4逐字节精确；捕获均有完成/呈现双门回执与新版本帧。热 PNG SHA256 `68900b359171f88ec23401e31c80c27a169d889c6d200ea10208eb6b47b5aaba`，Redo逐文件一致。本样例Undo PNG与冷PNG恰好相同；这不推广为所有 cold seam→hot normal 往返均像素相同，也未重跑 cold seam 凑图。

| 操作 | 外部观察耗时 ms | Native / Reverse visits | Touched chunks | Copied B | geometry 新建 / 复用 / 退休 | ground ChangedChunks |
| --- | ---: | --- | ---: | ---: | --- | ---: |
| 单点+256，Rev2 | 208.7305 | 2 / 1 | 3 | 218520 | 14 / 36 / 14 | 2 |
| Undo，Rev3 | 224.1546 | 2 / 1 | 3 | 218520 | 14 / 36 / 14 | 2 |
| Redo，Rev4 | 199.7439 | 2 / 1 | 3 | 218520 | 14 / 36 / 14 | 2 |
| GUI整笔Undo，Rev7 | 265.8778 | 4 / 0 | 4 | 229208 | 30 / 32 / 30 | 4 |

这些为现有公开回执的局部工作计数与外部单调观察区间，包含 HTTP 和轮询；不等于鼠标到光子、纯CPU/GPU时间或FPS，不与GPU区间相加。作者提交、Apply接纳、完成、呈现时间点保留在原Job中。冷打开与下述冷恢复单列，不和暖编辑混成一个速度结论。

## 4. 同 Doc 恢复与真实 GUI 笔画

同 Doc、同Rev4恢复由 Scene1→2，camera/现有hot状态保持，恢复后的PNG与热图逐文件一致。原外部助手在30秒等待处超时，未重发命令；原Job `496d97c45e0f7b0f0c4623b24f34ff24` 最终completed，Queued→Completed为36962 ms。原超时观察与最终成功摘要同时保留。该36.962秒属于冷恢复区间，不能当暖编辑或失败后另起成功命令。

随后真实 GUI 升高拖动令Rev4→6。`brush.end` Job `246102562d932700b04495242698ea39` 的Noop=true仅表示封笔；独立Rev6完成帧、不同GUI PNG和整笔UndoDelta共同证明实际修改了(260,100)、(259,101)、(260,101)、(261,101)、(260,102)五点。不得用该Noop否认前面的真实笔画，也不把五点都写成+256。整体Undo至Rev7后，5点7B回到API热态，PNG也回到相同热图。

Rev7完整 selector3 再次读取3686400 B，和修改前Rev1冷基线逐格零差、同SHA。期望在编辑前冻结，依据是独立dry低14热reference的零派生delta；不是拿编辑后产品值反造expected，也不是原生全图冷算法oracle。首次SaveAs可物化WPM，不能从这一结论推出与原手工WPM字节相等；PathingTouched沿既有单调规则。

## 5. 唯一 GUI SaveAs 与独立归档审计

唯一真实 GUI SaveAs Job `1facbe6f34e8570a67f16fbe9648bd01` completed，保存Rev7，目标为 `bin/0.7.0/acceptance/western-r0/western-r6-dry-cliff-height.w3x`，233299215 B、SHA256 `e52097cd8a75b49b21afefc5382c24bf0bd5ce5ecae45f730b1e62ed718072b7`。WrittenMembers严格为 `war3map.w3e`、`war3map.wpm`；保存后SavedRevision=Revision=7、Dirty=false、DerivedDirty=false，Undo/Redo历史保留。Save Job没有完成帧回执，不以保存Job替代画面证据。

独立 `save-audit-result-r0.json` 为ok、errors空：W3E只有上述1点/1word变化，header/tail、未列点及保留位保持；完整WPM3686400格与事前冻结Rev1 selector3期望相符。归档检查3144个raw entries和3143个unresolved记录，非写集保持、原512字节前缀精确。DOO17258行完整保持，特殊尾8字节及SHA `af5570f5a1810b7af78caf4bc70a660f0df51e42baf91d4de5b2328de0e83dfc` 保持，对应version0/count0；没有对象修改。原地图审计后仍是原SHA。

此工具独立验证归档、W3E写集/保留位、DOO及WPM编码与全格期望；cells来源是修改前公开selector3，工具不声称独立重算原生全图冷算法。期待文件的DOO为非nil，Version8/SubVersion11/SourceRowCount17258，remove/append/update均显式空数组。

同一EXE新PID145384已实际重开保存副本，DocID为`ac8b7c02b923e04f32e15a1c26554bde`、BaseSHA与保存副本一致；点(260,102)完整7B精确为`[0,33,0,32,6,76,4]`。作者Rev1/SavedRev1、Dirty=false、HistoryBytes=0、无Undo/Redo、17258对象。冷完整selector3仍3686400B且与事前基线零差；`saved-cold-cliff-r0`有新Doc/Rev1/camera2/sample291的真实双门帧及1280×780PNG，SHA256 `5f81f2ba9bf2981b01e388d62b51de12735189d2397d7a6c0d6eafce25a650fc`。此冷态与保存作者数据相符，不要求复现原Doc热normal/seam历史。

第一PID182108与新PID145384均已正常exit0、crashBytes0，根最终核精确EXE剩余进程0。`final-protection-r0.json`记录460来源输入及36项保护均保持，SHA256 `ca007c8e90e46c70d3aa72d794e44523e48ea7d8465bda57a13ea1f332d70877`。V2 config仍只核长度/SHA，不读内容。

首次呈现暂态的旧LastError如实保留：原实例cold-presentation-wait在后续token110成功后仍带token1旧错误；新PID关闭前状态也留Scene1/token1/camera1的非致命presentation错误。成功门按当前Doc/revision/camera/sample/token与真实完成/呈现双门核定，不称全程零错误。0crash仅指crash.log与正常退出。

## 6. 限定通过与长期边界

[真实窗口汇总](../tmp/acceptance-0.7.0/window-summary-r0.json)记录limitedModuleAccepted=true、fullV3Complete=false，逐项核9张PNG的实际字节、新sample、真实双门及water/cliff/terrain三派生hash，并核两PID退出、剩余进程0与36保护。本次只维护报告和当前入口，没有重新执行产品、测试、API、构建或Git；验收维护提交与bin封存清单由根随后保存，不写尚不存在的身份。

本次不宣称完整V3、原生像素等效、Western真实ramp画面或普通FPS。R7仍仅只读候选，尚未授权产品实施。旧GUI动作内seek输入仍未验；原局部灯池/anchor globals、现场FPCW/三角近似/开关与共享rand、完整WESTRING自定义资源、特殊模型/完整覆盖、岸浪/完整FX及G3和层/坡/水/荒芜作者工具等仍按总路线分域。限定模块结论不能永久删除这些V3目标，也不能用API替代旧GUI未验项。

精确文件长度/SHA、角色、JSON字段或原始日志定位见[只读证据索引](../tmp/r6-20261024/c-acceptance-draft-r0/source-index-r1.json)与[结构化摘录](../tmp/r6-20261024/c-acceptance-draft-r0/facts-r1.json)。索引仅含公开验收记录与原日志，不包含独立launch、attach-identity、session连接凭据或认证材料。
## 7. 关键原件与图像身份

| 原件 | SHA256 |
| --- | --- |
| [逐名分源覆盖](../tmp/acceptance-0.7.0/concentrated-results-final-r0.json) | `6fbbaf577cbcbf6e6648b2e13a303fdbc601d325f2946bed15de91ea3f1327f7` |
| [真实窗口汇总](../tmp/acceptance-0.7.0/window-summary-r0.json) | `8368a3703c8d4be04bbc82df1ed963a4bfd61810e7bb7b4254e960fd64a11a90` |
| [生产构建](../tmp/build/r6-production-r0/build-result.json) | `40afe6d3925da737d8f1268eee47bfe88fa14e7212ad64344e952796e9d69c03` |
| [r3 CPU](../tmp/verification/r6-related-cpu-r3/summary.json) | `027d971805a6392294da641b3c68cc28654a62edaa395bec17d1beae72beb444` |
| [r3 race](../tmp/verification/r6-related-race-r3/summary.json) | `ed372293e46c18931f794cd1346f7132deb6d21bc69d5dbaded1d0d98a951936` |
| [完整GPU](../tmp/verification/r6-related-gpu-r2/summary.json) | `3cd0cf9c44715fa214de206946cee03d2734d204416217ddda4fe8e627251552` |
| [shader原四步](../tmp/verification/r6-shader-r6-r0/result.json) | `d737ad2649d9de20b37fafb4470f5d3a2987f46cfc779f973bf89fd3f4b3e1f4` |
| [独立保存审计](../tmp/acceptance-0.7.0/western-r0/save-audit-result-r0.json) | `6cb1e3a50370ee8a8d5851c3352a2c707467aa10c3adbff88eb3a8b264bd143d` |
| [新PID作者与冷数据](../tmp/acceptance-0.7.0/western-reopen-r0/reopen-author-data-summary-r0.json) | `4282107dfe2d2d04ddcc5797666dde003c2168e1a72aadb9f0ff3cb110f7add4` |
| [最终保护](../tmp/acceptance-0.7.0/final-protection-r0.json) | `ca007c8e90e46c70d3aa72d794e44523e48ea7d8465bda57a13ea1f332d70877` |

下表均为1280×780真实PNG，身份和三派生hash由对应completed receipt冻结，不从latest补写。三张不同revision的作者/几何hash可以不同，逐文件PNG相等本身不证明内部cold/hot state相同。

| 画面 | 作者版本 / sample | PNG SHA256 |
| --- | --- | --- |
| [原Doc冷态](../bin/0.7.0/acceptance/western-r0/dry-cliff-cold-r0.png) | Rev1 / 389 | `7679e4737d0958f030811ff5e4a2891b7e81fbcd9c39da8fd886fe9fb719960d` |
| [API高度热态](../bin/0.7.0/acceptance/western-r0/dry-cliff-hot-r0.png) | Rev2 / 863 | `68900b359171f88ec23401e31c80c27a169d889c6d200ea10208eb6b47b5aaba` |
| [Redo](../bin/0.7.0/acceptance/western-r0/dry-cliff-redo-r0.png) | Rev4 / 1490 | 同热态 |
| [同Doc恢复](../bin/0.7.0/acceptance/western-r0/dry-cliff-recovered-r0.png) | Rev4 / 2596，Scene2 | 同热态 |
| [真实GUI拖动](../bin/0.7.0/acceptance/western-r0/dry-cliff-gui-stroke-r0.png) | Rev6 / 3718 | `33122504b152c81b196f51faec6614b19543ab5d0f171028b62eae804702f049` |
| [整笔Undo](../bin/0.7.0/acceptance/western-r0/dry-cliff-gui-undo-r0.png) | Rev7 / 3726 | 同热态 |
| [保存副本新PID冷态](../bin/0.7.0/acceptance/western-reopen-r0/saved-cold-cliff-r0.png) | 新Doc Rev1 / 291 | `5f81f2ba9bf2981b01e388d62b51de12735189d2397d7a6c0d6eafce25a650fc` |

其余overview、Undo画面及全部原公开JSON、二进制grid与操作前后状态均在索引和窗口汇总中保留。本文不把图片相似当原生对照，也不扩成旧对象/整SaveAs矩阵。