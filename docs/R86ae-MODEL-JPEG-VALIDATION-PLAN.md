# R86ae：经济模型JPEG冷验证与独立编码纹理身份

2026-11-02。维护基线`f4175a4`，继承产品`1f950eb9b8d0e929a57312b364d930b0c94b28a2`，原`?? nul`保留。根已审定四文档／固定Key格式／最小API并整批授权，C的3产品／2测试已完整实现，各owner按分工交付，整批集中验收待做；阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。整体goal仍active，保持优化组合，原图Save0，其它覆盖／KKWE／worktree暂停。

## 依据、资格与新身份

[R86ad](ACCEPTANCE-R86ad-COLD-CREDIT-REUSE.md)单次重开JPEG decode累计4.85 CPU秒仅作候选依据；熵消费和首用解码仍存在，不预报wall收益或独占贡献。低层DC／Huffman及地表尾转换太小，本轮不附带微调。

仅classicTexture内经济BLP1 JPEG显式启用，覆盖主mesh／PRE2／RIBB／普通附件等现消费者；非经济JPEG、palette、TGA、天空、地表、水、天气全部原路。正常JPEG0级最终已按BLP目标裁取，原`len(raw)<Σlen(RGBA)`等价于合法逻辑链`len(raw)<Σw*h*4`；较大SOF仍必须覆盖目标，并进入原workspace quote。

新Key固定字节格式以[INTERFACES的R86ae合同](INTERFACES.md)为准：独立ASCII tag＋NUL、LE32解码语义1／完整flags／逻辑mip数、逐级LE32宽高、LE64完整raw长度、raw全部字节，再SHA256。不含路径／cap；相同编码共享，同像素不同编码或尾字节不同可拆分，不冒旧RGBA等价，不造规范化器／alias／新cache。1×1后槽及尾字节不校验／不拒绝，但仍影响完整raw Key；未来解码像素语义变须换该语义版本。

Texture binding自然进入ModelAsset canonical与恢复CatalogHash，旧RGBA目录不获新域暖迁移；LogicalSource／RuntimeSource仍保原来源规则，同Doc完整恢复门不放宽。地表MaterialUniverse、MDX ParseABI／ClassicCompilerABI、作者／原资源／clock／Save保持。

## 跨层最小入口与错误顺序

Cjpeg仅在jpeg.go提供`Frame`（Width／Height／Components三个int字段）与`Validate(data []byte)(Frame,error)`；复用原parse／全部MCU熵／反量化／边缘填充块／restart，不附带优化decodeBlock算术。仅原顺序全分量单扫描省分量缓冲、IDCT、平面装配；渐进或子scan在Validate内沿原decodeStandard完整解码回退，默认Decode像素保持，不改standard.go。

A提供`blp.ValidateNativeJPEGMip(data []byte,level int)(width,height int,err error)`，无Pixels／伪Image。拼接共享头候选验证失败才试独立scan；候选胜出后再按原级别处理分量与native尺寸覆盖，后验失败不重试。级号／Probe／mip0／高级包装及错误类别按原DecodeNativeMip，不增EOI或RST次序拒门。

C预判复用Probe.MipCount折半求逻辑字节和，到1×1停；异常仅回原解码路，不先返回结构错误。默认textureLevels保完整像素，新入口只由上述classicTexture资格调用；复用原mip walk，目录先预扣、首级、连续槽／缺尾／空洞、逐级quote及128MiB先后均保持，不另写边界解析器。坏正文冷发现仍白替代，来源／I/O／取消／信用错误仍失败，替代或失败请求不cache。

## 信用、移交与首用

无像素时，每级q.Retained只作原modelStage.Workspace内临时准入预留、非实际像素持有；原峰值先Set再验证，成功退peak−q.Retained，按旧顺序暂留Σ虚拟RGBA。encoded transfer成功或duplicate分支再全部退该虚拟额度，不能用nil Pixels免账；最终只有真实source／encoded cap／mip descriptor入账，保实际cap退款与来源lease原子性。

transfer拒绝仍原失败／整fork回滚，nested成功后外层失败不漏源／cache／信用；旧完整selected-mip decode max与几何workspace仍在keep前预付、每credit持至最后holder Close。首绑仍原DecodeNativeMip→FW登记，不改renderer解码／binding／旧flight或Take只读保活合同。

## 精确写集与集中父范围

| owner | 产品白名单 | 测试白名单 |
|---|---|---|
| Cjpeg | `internal/jpegscan/jpeg.go` | 原`jpeg_test.go`新增`TestJPEGValidatePreservesDecodeOutcome`；原`TestJPEGDecodeIDCTPreservesPixels`仅复用 |
| A | `internal/war3/blp/mip.go`，复用现jpegPartsMip、不改blp.go | 新`mip_test.go`窄父`TestBLPValidateNativeJPEGMipPreservesDecodeOutcome` |
| C | `internal/sceneimport/assets.go`、`classic_resources.go`、`model_budget.go` | `classic_resources_test.go`、`ribbon_budget_test.go`；不改恢复测试文件 |
| B | `internal/render/types.go`仅Key／Take接纳合同注释 | 无修改；复用原`TestR86oModelTextureOwnershipAndLazyBinding` |

C扩原三父`TestR3SceneImportColdDefinitionRetainsHiddenLayersAndReachableTextures`、`TestR3SceneImportModelSamplingIdentityCoversWrapAndEveryMip`、`TestR3SceneImportFormatPriorityAndCorruptReadStayDistinct`及信用父`TestR16SceneImportRibbonCreditBeforeReadAndDecode`；仅复用`TestR3SceneImportLogicalSourcesKeepEncounterOrderAndRecoverCatalog`与`TestR16SceneImportRibbonRecoveryCatalogAndOwnedCopies`。

六产品／四测试文件已整批授权完整实现，集中验收待做。根集中CPU120秒／race360秒，只跑上述合计10个完整父及全部子项；字节格式独立expected、同编码共享／不同编码同像素拆分、全flags／mip、未选坏尾、两候选／后验不retry、渐进回退、不经济旧断言、预扣／虚拟退款／transfer拒绝／nested回退及恢复／ownership均在现范围内，不造测试注入／新harness。render原父只证opaque Key消费与首用，新producer由sceneimport直接父及正式原图实际路径承证，不把旧GPU证据改挂新source。

## 构建、诊断与正式观察

production与main-only CPU各构建一次，复用R86ad单reopen入口：原图先完整首开，采样从reopen前至新Doc安装，Ready不纳窗口。记actualsource／old token／Step／pose及CPU包含；收益与内存变化待实际，不预填命中率，后处理不足须根具体裁定，不预建框架。

根测前核EXE停旧正式PID304624；诊断核路径停止、WaitForExit并精确清本轮base后，才正式cold／reopen／far三PNG与自然Win。正式cold绝对时长对前轮17.360秒，重开／安装及去重拆分代价另记；Save0，`tmp/r86ae-model-jpeg-validation-20261102/`上限128MiB、`bin/0.17.52/`新source槽。无新heap／GPU门／全仓／FPS／HTTP编辑Save／KKWE，旧图形／堆／失败恢复各保原source。

不触app／FW／版本／现ABI／AGENTS／第三方／gitlink／旧报告／暂停worktree或nul。C完整修改3产品／2测试及本批文档后，仅一次full-off gofmt五个Go文件，完整继承既有工具配置／环境与TEST目录；不做其它Go／编译／test／build／run／Git／清理／派生／config读写stat或文件hash。完整批交付冻结，由根源审、集中验收。

## 2026-11-03限定验收

actualsource均为`d4e70b398649a1feb40c3662f4970548f5577886`，6产品／4测试无修复；CPU／race各10完整父首遍217个含父PASS、exit0，无FAIL／SKIP／DATA RACE，两构建exit0且production ready=true。新编码域、raw尾参与Key、虚拟预留最终退款与恢复等在限定范围通过，INTERFACES／D02及源码／测试不再改。

重开profile10.09秒／12.03 CPU秒，对R86ad11.40／13.19；新ValidateNativeJPEGMip1.49／jpegscan.Validate1.47被真实采到，完整JPEG1.32／IDCT0.43，对原4.85／1.87，inclusive不相加、不把原JPEG全额当节省或作稳定A-B／wall独占结论。后处理3项有效、未重采；诊断核实际EXE停、WaitForExit后精确清本轮base，再正式观察。

正式cold15.265／reopen13.312／install9.250秒，三PNG及根看cold／far整体保持、原模型统计同前轮，未量化GPU拆分／纹理数；Busy429、Save0、PID281528可见。自然Private1,460,789,248 B较前同名阶段单次约少73MiB，未稳定归因／原生达标；末次tmp64,033,932 B／122文件＜128MiB、非连续峰值，跨日目录不迁。原件与未验范围见[限定验收](ACCEPTANCE-R86ae-MODEL-JPEG-VALIDATION.md)，goal仍active，下一只读热点及授权见[当前表](CONSTRUCTION-PLAN.md#当前状态)，本次仅三维护。
