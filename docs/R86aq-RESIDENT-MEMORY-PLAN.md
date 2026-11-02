# R86aq：ground BLP 尾 mip 像素解持计划

2026-11-03。唯一阶段与总体目标沿[当前施工表](CONSTRUCTION-PLAN.md#当前状态)。本轮只修一处已退账却仍强持的私有尾 mip；不续做 PRE2 小分配、不清读缓存、不改 FW 或预算／生命周期框架。接手工作树为 `tmp/wt/r86aq-resident-memory`、分支 `codex/r86aq-resident-memory`、基线 `fb6a5b02012b28a8914e8463443c2d9f653b0bae`，接手时跟踪改动为空。当前仅源审／计划，根审定前不改产品或执行 Go。

## 1. 已核持有链与撤回候选

| 对象 | 当前源码与实际消费者 | 本轮结论 |
|---|---|---|
| Doc 原成员 raw | [cache.go](../internal/editdoc/cache.go) 91–130 行：64MiB 默认读缓存；普通读返回副本，专用 TextureView 可共享原 raw。[import.go](../internal/sceneimport/import.go) 243–251 行恢复仍进入完整 prepare，`loadModelRequest`／`modelRead` 仍读原源并核来源／尺寸。 | 清整份 cache 会给恢复引入 miss／读包；撤回，不建选择驱逐或重建策略。 |
| 模型／纹理正文 | 原始模型只在当前编译入口临时使用；ClassicGeometry 已显式 Borrow，生产无 SourceAsset 缓存。[types.go](../internal/render/types.go) 159–187 行的经济 BLP1 保 raw，Doc 与 Prepared 可指同一 backing；RGBA／定义与冷收据继续被 Prepared／运行来源持有，服务完整 Undo／暖恢复。 | 多引用不当多副本；这些仍有消费者的正文不删。TGA decode 的22MB样本不当可省值。 |
| renderer／快照 | [resources.go](../internal/render/resources.go) 235–267 行首用成功已清 renderer 的源引用；模型 snapshot 自有可变采样正文以保旧 frame／flight，sampler 是实例私有固定 scratch。 | 不重复申报已有释放，不缩快照／效果或抢旧 flight 正文。 |
| ground BLP 解码尾 | 下节所列真实链：完整解码后退尾像素账，仅缩短 `levels`，同底层数组的尾描述符仍持 `Pixels`。 | 这是当前可闭合的具体持有修正，范围只到本调用未发布的目录。 |

旧自然 profile 的 ReadBuffer64MB、TGA22MB、surface20MB、compact JPEG15MB、ClassicGeo10.8MB、WarmClone10MB只是采样，含未回收与至多两 GC 滞后；不据此推出精确驻留、泄漏或全可省。上轮 PRE2 完整链仅降约0.4% B/op，不能作为本轮重点。已归因的约235MB legacy 固定附件属于未授权 FW；本轮不碰，不以 DeviceLocal 或 API 请求字节差算 Private。

参考主树 `tmp/V3-PERF-MEM-LOAD-OPTIMIZATION-PLAN-20261103.md` 的 M03／M04／M09，以及用户 work68／work72 文档，只采“区分拥有者、强持、真实容量与恢复”的建议，不采其中假设量或未在当前源码复核的结论。接口／[D-01](RENDER-BEHAVIOR.md)／[D-02](EDIT-SAVE-DEPENDENCIES.md)保持。

## 2. 已证生产路径与一处改法

[cliff_texture_levels.go](../internal/sceneimport/cliff_texture_levels.go) 81–83、135–191 行：BLP 无论 ground 与否，均沿 `cliffBLPMips` 完整解码设备原级（最大512）及声明的后续级，坏尾、空洞、尺寸与取消都在此完成检查；每个保留级的 `Pixels` 由本次解码新建，目录是本调用私有结果。ground TGA 在91–92行已直接返回单级，无本问题。

[cliff_textures.go](../internal/sceneimport/cliff_textures.go) 317–334 行：`texture` 得到完整 `levels` 后，对 ground 先计算 `levels[1:]` 像素、退账并减 `charged`，再仅做 `levels = levels[:1]`／`sources = sources[:1]`。后续 `registerTexture` 将该 slice 放入 `TextureAsset.Levels`；Go 的指针扫描仍可从整个 backing 数组尾描述符看到这些已退账 `Pixels`，仅设 len 或 `[:1:1]` 都不能解持。

拟在尾像素计算完成后、退账及截断前加入一处 `clear(levels[1:])`。不新分配、不改尾像素字节，不调整 `charged`／refund 数值或预算；只是让原已结束的正文引用先退出，再沿原单级发布。mip0、原完整 decode 与坏尾错误、原级／Key／SourceSHA／source／attempts、去重和失败先后原样。

别名边界已核：这是 `cliffTextureLevels` 的新目录，在首次 `registerTexture` 之前；未写入 `i.textures`、manifest、冷收据或旧 frame。`b.textureCache`／`b.objects` 只存对象／纹理身份；manifest 在183行复制 `sources`，不持解码像素。已登记的其它 ground／非 ground 纹理通过各次解码拥有自己的描述符；不得对这些既有目录或 raw 做 clear。新增用例会实际用同一源先建非 ground、再建 ground，核前者完整链仍在。

经济 JPEG 的 `TakeGroundJPEGTexture` 已另建单级空像素描述符，原尾可能本就能回收，本轮不重复记净省；palette 或未进入经济编码保留的 ground RGBA 才有实质尾像素解持。正常非 ground 的完整 mip 链、模型纹理、天气、water、surface、保存原资源均不改。

## 3. 预期可测字节与编辑／恢复合同

本修正移除的强持范围仅是该私有 ground BLP 目录尾部各 `Pixels` backing 的容量之和；目录本身的原 cap 仍在，不宣称容器容量下降。若唯一持有者就是这些尾描述符，后续自然 GC 才可能回收正文，解除引用不保证 Private 立即下降。

一条512×512至1×1完整RGBA链的尾理论为 `4*(256²+128²+…+1²)=349,524B`，只是该几何规模的上界示例，不乘任意目录数、不预报实际地图总省。最小合法 palette 夹具以事前固定级尺寸及像素冻结预期，测其 `sum(cap(Pixels))`；ground发布后 len内像素保持、backing尾描述符为零，非ground完整链不变。这是直接持有计数，不需要GC／内存压测或新产品统计API。

热编辑／Undo／暖恢复仍取 Prepared／prewarm universe 的已编译定义、单级 ground 资产及来源目录；本轮不删这些根，不改 source 身份或读缓存，也不增加读包／重解码。冷恢复原本重跑完整准备，仍完整验证原链后取同一 mip0；Save写集及原包保护不变，原图Save0。旧 frame／flight 从未持有这份尚未发布的尾目录，不引入新的回调、租约或退休规则。

## 4. 精确白名单及验证预算

根已明确本轮由 D 作为 `sceneimport` 该单文件 owner；不扩到其它 importer 或 C 的工作。审定后的完整白名单仅三文件：

| 文件 | 改动 |
|---|---|
| `internal/sceneimport/cliff_textures.go` | ground尾目录退账前一处 clear，必要时就近一句中文说明。 |
| `internal/sceneimport/cliff_textures_test.go` | 在原目标父 `TestR6SceneImportCliffOriginalMipsAndSourcesRemainWhole` 内增加最小合法 palette ground 触达子项，不另建框架／大图矩阵。 |
| `docs/R86aq-RESIDENT-MEMORY-PLAN.md` | 本计划及后续实际来源、限定结果和未运行边界。 |

新增触达断言：沿真实 `b.texture→cliffTextureLevels→cliffBLPMips→registerTexture`，以固定 palette 原级像素核 ground mip0／原Key／完整source及SHA保持；扩到实际 `cap(Levels)` 只作拥有性观测，核尾描述符零值，证明已退账像素不被隐藏尾保活；同源非ground链全部有效级不变；坏尾仍在原 selected-decode 阶段报错而不发布资产。该测试对内部 backing 的读取仅用于定位本次泄漏引用，来源为本节已封生产行，不写借用或镜像全部字段。

定向 correctness 只执行上述一个完整父及全部原／新子项：`./internal/sceneimport`，精确 `-run=^TestR6SceneImportCliffOriginalMipsAndSourcesRemainWhole$`，CPU与race各一次，`-count=1 -p=1 -json -timeout=180s`。不重跑原先完整R6／R86矩阵，不增renderer／GPU／HTTP／Save／冷开、bench或GC测试；失败原件保留，定位后仅受影响项复验。根统一性能及必要产品观察，本轮不预填通过或收益。

工具从主树 `tmp/r77-attachments-20261031/root/environment-r0/tools.json` 与 `tmp/r86j-remove-512m-20261102/environment.json` 发现，沿原共享 GOCACHE／TEST_TELEMETRY_DIR、full-off及Windows／amd64／v1。审定后由根给该wt提供 ignored `tmp/perf-env/local.mod`／`local.sum`／来源记录，指主树只读固定Kaiju pin；所有测试带 `-modfile=tmp/perf-env/local.mod -mod=readonly`，不初始化gitlink／改依赖。首次执行记录实际go env的telemetry及目录，不以环境变量声明冒隔离，不改GC参数。

本轮脚本／日志／scratch仅 `tmp/r86aq-resident-memory/`，上限64MiB；build work／test.exe／对象仅根分配的主树 `bin/0.17.52/verification/r86aq/` 新槽。owner不清理、不派生、不复制主树；根归档及清理本轮新槽／新wt，旧暂停wt及旧受阻目录不动。每完成验证检查点独立中文提交；源、时点、命令、工作区、退出码与未运行项如实记录，不push／tag、不改历史。

## 5. 计划检查点范围

本检查点已读AGENTS、当前表、接口／D-01／D-02相关合同、指定参考及上述持有／消费者源码；整cache清理因会新增恢复读包而撤回。提交前只做文档链接、路径、diff和暂存白名单静态核对。尚未改产品或测试，未执行Go／gofmt／编译／CPU／race／bench／产品／GPU／HTTP／Save／GC；未读取或stat配置，未计算文件hash，未碰旧wt、原客户端或原PE。

## 6. 2026-11-03 根审定与实现检查点

根已审定计划 `e16812d3fc6de322d7dbc63a5706441e35aa8fea`，授权三文件与唯一原父CPU／race各一次，无需另行等待。产品只在尾像素统计完成、原退账前加 `clear(levels[1:])` 及就近中文说明；`sources` 仅值目录，不额外清理。未改其它importer、预算、cache、解码或消费者。

新增子项直接复用原 `fixtureMips`（4×4红／2×2绿／1×1蓝palette）和 `r6CliffBuilder`，先真实加载同源普通崖，再加载地表。独立字面核mip0与原Key，核完整source／SHA及原raw不变，读取最终asset的实际backing尾只观测零描述符；普通崖仍保全链及20B尾RGBA。另让合法header的第二级像素长度不足，确认原selected-decode错误且零发布。没有GC、压测或新父／新矩阵。

本实现检查点完成两Go文件格式化与三文件暂存白名单／diff检查，尚待唯一父CPU／race。实际环境及结果在执行后另作检查点；经济JPEG净省仍按0口径，不以20B夹具或349,524B理论示例推实际地图总省。owner不bench／产品／清理。

## 7. 2026-11-03 定向结果与归档交接

实际测试源为实现提交 `33fa23470b012c1abdb79b7e1e54ca2d9cc499ec`，执行工作树为本独立wt；CPU及race的结果记录均为dirty空。两次只运行 §4 唯一完整父，CPU／race各首遍 **1父／10子，11含父PASS**、exit0，0 FAIL／SKIP／DATA RACE，零修复／重跑；没有运行其它包或扩矩阵。本结果维护只追加本文，不替换实际测试源。

新增合法palette子项已真实到达完整三原级解码、退账、ground发布及实际backing拥有性断言：独立红／绿／蓝字面像素、mip0／Key／来源SHA／raw保持；ground尾描述符归零，同源非ground仍有16B＋4B的20B尾RGBA；坏第二级在原selected-decode拒绝且零发布。两个原始log均含20B计数与该子项PASS，不是make-only、绕过坏尾或GC推断。

实际入口 `tmp/r86aq-resident-memory/run-correctness.ps1 -Mode cpu|race`，Go参数为 `test -modfile=tmp/perf-env/local.mod -mod=readonly -p=1 -work -json -count=1 -timeout=180s -run ^TestR6SceneImportCliffOriginalMipsAndSourcesRemainWhole$ [-race] ./internal/sceneimport`。两个同名前缀 `cpu-sceneimport-r0`／`race-sceneimport-r0` 的 `.json` 保提交、工作区、完整参数、UTC及退出码；`.log` 保Go JSON原流。汇总复核只有一个父、全部10子通过且新增目标子存在。

`go-env-r0.json` 记录Go1.26.0、GOTELEMETRY=off，实际目录等于继承TEST_TELEMETRY_DIR（主树 `tmp/r76-preplaced-dead-20261031/telemetry`）；GOENV请求off、实际查询空，GOWORK／GOPROXY／GOSUMDB=off、GOTOOLCHAIN=local，Windows／amd64／v1。沿原共享GOCACHE和只读Kaiju pin `7f68f14cca44633ca5b85c2193262bd2bedddab8`，GOGC／GOMEMLIMIT／GODEBUG未设置，没有新cache、依赖或gitlink变化。

精确保留 `tmp/r86aq-resident-memory/archive-list-r0.json` 的 `files` 数组共13件且含清单自身：两脚本、两组log／result、实际Go env、完整本轮环境、correctness汇总、清单及 `tmp/perf-env` 三文件，共49,917B；两个ignored目录当前同值，低于64MiB，非连续峰值，单日志小于5MB。根待按source／destination映射归档主树 `tmp/r86al-residency-20261103/lanes/r86aq/`，owner未复制或清理。

本轮build work／test.exe／对象仅主树 `bin/0.17.52/verification/r86aq/correctness-r0/go-work/`，含隐藏lock文件当次368文件、164,585,234B；不入产品或证据清单，由根另作受控收口。owner已结束Go，未bench／产品／GPU／HTTP／Save／冷开／GC／压测；经济JPEG净省为0的边界保持，实际地图净省／自然Private／峰值均未测，不据局部通过宣称完整内存目标完成。
