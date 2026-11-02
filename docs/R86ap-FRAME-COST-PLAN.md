# R86ap：暖帧准备与编辑呈现尾段的CPU定位

本脉只在根指定的 `tmp/wt/r86ap-frame-cost` 施工，不写已移除的旧工作树／主树／第三方。全局进度只见[施工表](CONSTRUCTION-PLAN.md#当前状态)，本计划不复制旧顶部表。根已审定最小两窗口诊断及下列两热点产品范围；诊断与产品各保实际来源，不将后续HEAD回填旧采样。

## 1. 已完成的最小诊断

工具从R86af的 `profile-build.ps1`、`reopen-main.go` CPU hook与reopen启动入口复用；编辑沿本轮 `edit-probe.py` 和既有accept.Client。仅从BuildRoot当前main生成一个overlay；不覆盖旧main正文，不改app／render／FW或公开协议。进程在完整首开后准备同一相机、固定before／cliff／world，再依次采steady10s和一笔四动作begin／九点stamp／end／Undo到新帧完成；无reopen／Save／PNG。原probe的小矩形变化读取与Undo恢复仍保留，额外选点／相机不进入CPU窗口。

原单次request／started／stop／done文件握手扩为两个命名窗口，started和done内容为空才视作成功；错误／超时保进程由根处理。Go hook只在两窗口边界记开始返回／停止观察／停止返回UTC，不逐帧加计时或JSON。默认pprof采样及50ms控制文件轮询会扰动运行；CPU样本不是wall／GPU耗时，inclusive栈不能相加。一次build、一次cold、10s稳态和约3–6s四动作即可，不另跑旧源profile或扩大矩阵。tmp预算128MiB，包含约60.7MB私有ownbase；原共享cache及bin中的EXE／GoWork另计。

新工具为工作树 `tmp/r86ap-frame-cost/{profile-build.ps1,profile-probe.py}`。B仅PrepareOnly生成、唯一一次main gofmt及两脚本静态解析，均成功；根[首次build](../tmp/r86ap-frame-cost-20261103/profile-build-r0.json)exit0，再[一次新PID301348两窗口](../tmp/r86ap-frame-cost-20261103/frame-cost-r0.json)完成九点／Undo恢复、Save0，后已由根[核EXE停止／WaitForExit](../tmp/r86ap-frame-cost-20261103/profile-stop-r0.json)。原正式PID284776无hook，根此前已受控停止，没有重建该正式进程或与其并跑。

actual BuildRoot source是 `17b2c2a5fad7f8d843cb2cfc73926b4595569397`，工具工作树prepare HEAD为 `fb6a5b02012b28a8914e8463443c2d9f653b0bae`；只差ACCEPTANCE-R86al和施工表两doc，产品diff空，FW pin仍7f68f14。二者不混称。后合并的单asset／ground改动不在这次采样源内。own工具、单main映射、格式／prepare／静态结果及三perf-env的精确输入清单在 `tmp/r86ap-frame-cost/input-list-r0.json`，files直接含清单自身；外部复用输入另列路径／大小／时间，不计算文件hash。full-off与原TEST／GOCACHE沿原环境，根实际GoEnv保原字段，不把进程GOENV设置off冒其输出字符串也为off。

## 2. 现有时间戳与首遍样本边界

[三组三笔原对照](../tmp/r86al-residency-20261103/edit-protection-comparison.json)同时保存Job UTC与100ms观察时间；新旧Job Presented中位数有约0.08s差，不据此断言回归或轮询原因。`deltas.go:508` 的ApplyAcceptedUTC是完整局部apply／镜像与目标接纳后的CPU时点。`Tick`先逻辑轮／advance、消费事件、view与job，再prepareModelFrame；实际效果发布、PrepareModelFrame、后续CaptureSceneFrame／FW录制提交均可能落在Apply到呈现的尾段，尚无独立SubmitUTC可直接切段。

`render/completion.go:129` 的CompletedUTC是收到真实fence完成交付时的CPU时间；同文件150行的PresentedUTC是宿主成功呈现回调时间，两者可以先后不同。155–170行只有completed和presented都具备才按token发布LastPresented；app再按完整身份／goal消费，不能把PresentedUTC当GPU完成或显示扫描时刻，也不能把最后100ms查询延迟全部算GPU。首轮只用这些已有字段，不添大规模阶段埋点。

实际profile在主树本轮 `profiles-r0/{steady,edit}.cpu.pprof`；根同EXE离线flat／cum及三份聚焦tree均首遍exit0，见[聚焦回执](../tmp/r86ap-frame-cost-20261103/pprof-focused-r0.json)。steady10.04s／11.42 CPU秒：prepareModelFrame 7.40s（Renderer.PrepareModelFrame 4.27s）；ProcessRuntime.publishEffectsForScope 2.56s；GC 1.33s、malloc 1.26s，各inclusive不相加，也不从cum列表推断另一goroutine的父子包含。edit2.52s／4.24 CPU秒含维护约0.8s，不能将所有CPU都称编辑独占，或拿token差当FPS。以下只针对本轮真实命中且消费者明确的两项，不顺带重写其它热点。

## 3. 本批两项完整产品方案

1. `internal/render/model_order.go`：compare20的descriptor比较cum0.41s，nativeDescriptor.bytes flat0.20s。保compare20值入口与原全部flags／sourceGeo／ordinal／texture优先分支，原相等返回-1与nativeCRT原算法也不变；比较核心改只读record指针，sorted20闭包直接取原q条目地址，减少每比较的整record复制。24B descriptor的LE字节序比较改为逐6word ReverseBytes32后的unsigned序，与原bytes.Compare同符号，不序列化两份24B临时数组。descriptor.bytes其它payload／hash消费者不动，不改record／实例／GPU身份，不加缓存或持有。
2. `internal/war3/mdx/classic_publication.go`：publicationProof cum0.19s，对每个16f32 world逐4B Write。只将同一矩阵原Float32bits按原LE顺序编码64B，再一次Write；保Scalar、world顺序、track、presence／插值及末尾证明的全部字节，保每次真实校验与计算，不用Definition缓存代替实例相关proof。栈块是否逃逸／B-op实际由bench测，不预填0alloc或收益。

根已明确授权B本批接第二文件的owner；不扩MDX其它链。publicationProof依赖本次实际NodePose／world／Scalar／track，不能按定义跳算。PRE2 draw hash已按36／48B批量，灯choose已是固定8栈槽且按对象缓存，当前不再为这些小项另开施工。源方案不是0.08s因果解释，也不改变采样、更新率、scope、lease、错误、有效绘制、编辑／保存或预算语义。

## 4. 白名单与直接验证

tracked仅两产品文件、`internal/render/model_order_r86ap_test.go`、`internal/war3/mdx/classic_publication_r86ap_test.go`、本计划五件。原native排序测试保持；新测试只依赖旧稳定入口，冻结字节序／tie参考与矩阵原始字节流，不以got生成期望，也不把内部编码夹具冒合法可绘制输入。

根已审定以下8父，两包CPU／race各一次；实现先独立中文待验提交，再定向执行和第二结果提交。失败先收齐定位，仅复验实际受影响集合：

- render：`TestR86apNativeDescriptorOrdering`、`TestR3RendererOrderNativeProducerAndDistance`、`TestR3RendererOrderComparatorAndWholeLayerConsumer`、`TestR3RendererCRTFullFixedAlgorithm`。
- mdx：`TestR86apPublicationProofMatrixBytes`、`TestR4ClassicKeyValidationOrder`、`TestR4ClassicKeyWorldCameraAndFloatBits`、`TestR16ClassicPublicationKeyDoesNotRetainAndNilBehavior`。

两份同调用ignored冻结bench只调旧入口sorted20／publicationProof，分别4096条混合flags／前缀／tie真实排序及64个非平凡world的真实proof，ReportAllocs。根统一在新HEAD加fb6原两产品文件overlay跑before，再用新两源跑after；同fixture、同规模，真实标“新HEAD＋旧两源”，不冒old clean。B不bench或自行运行产品，根按必要同窗口观察／既有HTTP入口保护实际新帧，不扩大GPU／FPS／Save矩阵。

禁止第三方正文或overlay、pin变化、config任何read／stat、文件hash、清理、原图写入、派生代理与全局当前表改动。诊断两脚本与main映射已冻结，不为后续lane重适配或新增埋点；本批受改四Go源与两份bench输入在同一次gofmt处理。

## 2026-11-03：完整实现检查点（待直接验证）

已按两源方案落盘：compare20值入口保留并共用只读指针核心，sorted20闭包直接取队列条目地址；LE比较不物化descriptor数组，原CRT与tie返回保持。publicationProof只批量封同一world的16个原f32位，原Scalar／track字节和每次证明继续。新排序测试复用既有独立R3比较器／CRT，核完整记录；新proof测试用事前冻结的128B LE流覆盖零／一／两个world、四种pose／publication选源和特殊IEEE位，不冒公开采样资格。原错误顺序／world位及真实publication旧父继续列在8父范围。

两ignored bench位于 `tmp/r86ap-frame-cost/bench/{render_test.go,mdx_test.go}`，after-overlay.json只接这两文件；根before另合已备 `tmp/r86ap-frame-cost-20261103/bench-before-inputs/old-source-overlay.json` 的fb6原两产品映射。B先期抽取的旧体／before-overlay为未使用scratch，不作根实际before来源，不再抽取或清理。新直接test也只用旧稳定入口，因此新HEAD叠旧两源可直接编译，不为before复制一套测试或另造runner。两个bench只量4096排序／64world证明核，不代表真实帧对象数量、fps或端到端编辑；栈块逃逸／allocs及耗时待根实际测。B只在8父命令带after-overlay编译bench定义，未执行bench。

本检查点尚未执行8父CPU／race或产品运行，诊断source17b2和11件输入不变；产品收益、视觉和编辑尾延迟尚待根在最终实际来源上判断。按根源审更正§2的ProcessRuntime口径，独立列inclusive，不从cum表推断另一goroutine的包含；原profile未重跑。

## 2026-11-03：两热点直接结果

actualsource `7c8726c76776c9da34ae2cacdf2a047920036783`、五白名单执行前status均空。四个定向命令首遍均exit0／completed=true：每种CPU／race均render4主0子、mdx4主31子，即8主／31子，无失败或复验；after-overlay只编译两bench定义，未执行bench。入口为工作树 `tmp/r86ap-frame-cost/correctness/run-correctness.ps1 -Mode cpu|race -Package render|mdx`，原full-off／TEST／GOCACHE及-modfile沿用，新WORK为主树 `bin/0.17.52/verification/r86ap-frame-cost-correctness-r0/go-work/`；完整argv、源、状态、父子与WORK在四份json／jsonl内。

根[四次bench](../tmp/r86ap-frame-cost-20261103/bench-comparison-r0.json)均首遍exit0，actualsource也为7c8726c／status空，before为该新HEAD叠根fb6旧两源与同fixture，after只同fixture。三值中位：sorted20 2,374,327→1,096,323ns（-53.83%），allocs2→2，294,945→294,912B只作摊销差而非结构减少；proof7,876→3,553ns（-54.89%），32B／1alloc保持，不能称0alloc。原日志／结果在主树旧r86al轮 `edit-bench-r86ap-{before,after}-{render,mdx}-r0.*`，这些只证两调用机制，不证明FPS、整体分配／Private或HTTP编辑已加速。

精确归档分三份files清单且都直接含自身：诊断 `tmp/r86ap-frame-cost/input-list-r0.json`（11件）、bench下 `bench-input-list-r0.json`（5件）、correctness下 `correctness-input-list-r0.json`（14件）；外部复用源／根旧体overlay另保其原路径与元数据。B未清理、扩测或再run。17b2两窗口不改挂到7c或后续组合；根合后的最终正式／HTTP短对照与after两窗口仍待其实际原件，当前不预填通过或编辑时延因果。
