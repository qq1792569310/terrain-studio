# R34 Game 标量补交入账与精确余项

本页记录用户第 29 篇补交、在线更正和既有 Game 原件的只读审定，不是产品施工计划。唯一当前状态见[施工计划](CONSTRUCTION-PLAN.md#当前状态)；[原需求页](R34-NATIVE-RENDER-EVIDENCE-REQUEST.md)保留形成时正文，其末尾日期附记衔接本次入账。版本保持 0.17.13，没有新增 Go、产品、GPU 或原机像素通过。

依据为[根入账裁定](../tmp/r34-native-intake-20261028/root/intake-decision-r0.json)、[四文档维护授予](../tmp/r34-native-intake-20261028/root/intake-maintenance-grant-r0.json)和[A 原生数学与字段](../tmp/r34-native-intake-20261028/a/primary-intake-r0.json)、[B 字节／ABI／后级](../tmp/r34-native-intake-20261028/b/primary-intake-r0.json)、[C 正式资源与宿主](../tmp/r34-native-intake-20261028/c/primary-intake-r0.json)三份已封审查。以下区分已收正文、报告文字更正和仍缺生产链，不把整份补交一概否定，也不再重复索取已闭八体、identity adapter 或 F 置1口。

## 来源版本与更正历史

当前统一消费[根 source-snapshot-r1 事实](../tmp/r34-native-intake-20261028/root/source-snapshot-r1/facts.json)中的两份快照。大小和 UTC ticks 都按形成时事实记载，不计算文件 hash。

| 交付 | 原件形成时大小／UTC ticks | 根快照大小／UTC ticks | 范围 |
|---|---|---|---|
| 首读第 29 篇 | 19292B／639287665673229154 | 未取得本地全文快照 | 根工具输出及 owner 首读消息保留当时的 70B／global-t／c0..c2 冲突；不能声称旧全文已经本地冻结。 |
| 更正版[第 29 篇报告](../tmp/r34-native-intake-20261028/root/source-snapshot-r1/29-R34补交-GEOA-KMTA与CDoodads-2026-10-28.md) | 20736B／639287673965036279 | 20736B／639287675858781840 | r1 已撤回旧 Horner 描述，改为栈参数 t、完整 c0..c3。 |
| [八函数原始反汇编文字](../tmp/r34-native-intake-20261028/root/source-snapshot-r1/scalar-chain-8-disasm.txt) | 12136B／639287673499685357 | 12136B／639287675858949830 | 用于重核机器码、长度、调用和常量；根记录两份复制均 copyByteEqual=true。 |

根未修改外部原件；本次也不修改报告、原始转储或快照。后续外部资料再变化时应另留来源版本，不能覆盖 r1。旧 Horner 冲突是首读版本的更正史，**不是当前 r1 仍有的冲突**。证据层级仍是用户补交静态正文／机器码文字与代理只读复核，未执行原 Game 或 V3 产品。

## 已收到并可采用的内容

### 八体与实际运算序

| Game 地址 | 完整体长度／字节 | 已收范围 |
|---|---:|---|
| `0x6F78A1B0` | 22 | signed 负差只加传入 D 一次；不取模、不循环。 |
| `0x6F789B90` | 38 | linear wrapper 的 keyA／keyB／t／out 四个 32bit 栈槽及调用。 |
| `0x6F789510` | 44 | 先 1-t，再 p1*t、(1-t)*p0，最后相加的逐 float32 次序。 |
| `0x6F789AB0` | 46 | Hermite wrapper 的指针／参数装载。 |
| `0x6F7891D0` | 147 | Hermite 叶的基函数计算、裸槽乘加和存储序。 |
| `0x6F789A00` | 46 | Bezier wrapper 的指针／参数装载。 |
| `0x6F788E90` | 147 | Bezier 叶的基函数计算、裸槽乘加和存储序。 |
| `0x6F7897F0` | 51 | 完整 Horner：t 来自栈，三次 mulss／addss 串起四个系数；先存 float32 再 FLD 到 ST0。 |
| 合计 | **541** | Horner 之后另有 1B `CC` 对齐填充，连该填充为 **542B**，不能把填充计为额外函数正文。 |

A／B 已核八体长度、CALL／Jcc、参数槽与当前原始文字自洽。wrapper 的 `arg_8+4` 是 `arg_C` 的偏移写法，不表示 t／out 是一个浮点 64bit 参数。Horner 末值已量化为 float32，caller 再 FSTP dword；不从反编译的 double 标签扩出另一项舍入合同。

两种 cubic 叶实际组合裸地址 `A+4`、`A+0xC`、`B+8`、`B+4`。Hermite 的右侧为 H01×B+8、H11×B+4；这是指针／表事实，尚不能把 B+8 直接命名为当前 Go 的右 Value 或 InTan。按课本交换两项会覆盖真实代码事实。

### 243／245 identity 与 F／实例前值

| 已收项 | 直接依据与限定 |
|---|---|
| `77BB40 / unknown_libname_243`、`77BB60 / unknown_libname_245` | A 从[既有 Game 目录](../../../war3dll/work9_war3exe/game_dll/z11_feat_6f760000.json)核回各 10B／5 指令完整体：读取栈上传入指针到 EAX 并返回，无偏移或字段重排。adapter 本身不再列缺项，也不能替代 loader 映射。 |
| SEQS／F／gid 的指针归属 | [旧 77A940](../../../war3dll/work15_model_format_engine/geoa_evidence/geoa-alpha-track-sample.json)及 [789EB0 完整体](../../../war3dll/work44_v3_war3_readiness/ida/n5-j-seqtime2.txt)：runtime M=*ctx、shared S=ctx[1]；F 为 M+0x54 bit0，当前 SEQS 为 byte(M+0x58)，140B 表基址取 S+0x18；track+0x14 才是 GlobalSeqId，global 槽来自 M+0x5C／S+0x20。 |
| Game F 置1及发布尾序 | [77CF50 完整体](../../../war3dll/work15_model_format_engine/geoa_evidence/animated-geoset-colors.json)和既有目录两条指令为 `or [ecx+54h],1; retn`，5B；[77CAB0](../../../war3dll/work15_model_format_engine/geoa_evidence/static-model-update.json)及 [77CC30](../../../war3dll/work15_model_format_engine/geoa_evidence/animated-model-update.json)在采样后尾调它，后者含 GEOA／KMTA 采样。不是“完全无 setter”。 |
| no-write 的真实目标 | [12E900](../../../war3dll/work15_model_format_engine/culling_evidence/model-runtime-animation-update.json)／[12EB70](../../../war3dll/work15_model_format_engine/culling_evidence/model-runtime-static-update.json)把当前实例渲染 buffer R 的颜色数组及 R+72 层描述符传入参数块。GEOA 保留 16B 块的 +8 raw／+3 packed；KMTA 保留实例层 byte 表的目标 byte。caller 局部临时零值不是 no-write 后的输出。 |
| 前值的初始化／已有写者 | [13D690](../../../war3dll/work15_model_format_engine/geoa_evidence/geoset-color-allocation.json)先置白色及 raw／opacity=1，[13B660](../../../war3dll/work15_model_format_engine/geoa_evidence/geoset-color-build.json)填静态 GEOA，[13C890](../../../war3dll/work15_model_format_engine/geoa_evidence/layer-static-alpha-pack.json)填静态层 byte；[134760](../../../war3dll/work15_model_format_engine/geoa_evidence/model-external-alpha-set.json)还可改实例 opacity 并用保留 raw 重包。因此前值不必等于上一帧的一次轨道采样。 |

`77A940` 的 no-write 返回门已收：轨道总 count=0 不写；选中窗口 count0／1 且 F1 不写；F0／count0 写 caller 默认，F0／count1 复制键；多键不走该 F 返回门。不能把 no-write 当 alpha0，也不能每帧强写 default。置1、目标存储和静态初始化已收，不等于冷初值、清位和跨 R 携带全部闭合。

## 对补交文字的明确更正

1. 第 29 篇 r1 §2.1 所称“140B 全局序列记录”实际是当前 SEQS。global 轨道取键没有把传入 D 自动改为 GLBS 周期 P。
2. §4.1 把 F 猜作 track header 的 globalSeqId 派生，并把相邻 +0x58 当该 gid，没有上述解引用支持。runtime、shared、track 是不同对象。F 的 Game 置1口已在旧原件中；`77C3D0` 的 `AND FFFFFFFD` 只清 bit1，不能用于闭合 F bit0 清位。
3. §3 的“逐帧”“结束通知”“全局速率”不能单由标题、伪码注释或数据引用采为触发合同。清 bit24 只证明该位被清，不独立证明实际析构。slot5 的 ECX 管理对象与 arg0 记录也不能混同。

这些更正在项目入账中保存；外部原件和 r1 快照保持不动。

## 标量主请求只剩两条精确链

| 剩余链 | 需要的最小内容 | 已交内容不再重索 |
|---|---|---|
| `0x6F826DC0` 到 compiled key 字段交接 | KGAO／KMTA 原始读取、实际生成／拷贝到 compiled key 的写序、stride，以及 Value／左右切线与 sampler 裸 +4／+8／+0xC 的对应。若实际交接用短 callee，只补影响这些字段的具体步骤。 | 八个 sampler／wrapper／叶体、系数表、243／245 identity。现有 caller 和格式摘要不足以代填映射，也不能用标准 Hermite 公式换序。 |
| Game F bit0 的冷初值／清除及跨 R／clone 携带 | runtime M+0x54 bit0 的真正初始化、清除及与选序／推进的先后；实例渲染 buffer R 切换、复制、clone 时，颜色／层表前值由谁携带，归哪个实例。 | `77CF50` 置1和发布尾序、no-write caller、当前实例前值目标及静态初始化。不要求补全无关游戏控制器，不用 KKWE F 或 bit1 清除代替。 |

当前 [ClassicTime](../internal/war3/mdx/classic_definition_types.go)不带 Game F，[Sample](../internal/war3/mdx/classic_sample.go)每次由 static／default 求外观，[publication](../internal/war3/mdx/classic_publication.go)和 [sample key](../internal/war3/mdx/classic_sample_key.go)也要与实际读域一致。因此完整模块仍须一起审定空／单／多键、F／no-write、pair、mode0..3、缓存 proof、普通／派生／混合正式消费者和冷暖生命周期。不能只为一个可区分线性例缩成 linear 小修，不能靠材质域名称、SourceVersion 或后缀套到全部原 caller。当前不预建 API、字段、框架、预算或测试矩阵。

## CDoodads 独立余项

补文已给 `7592A0`、`759200`、`759430` 更细状态条件、1／10 字面、记录索引与位操作，可分项入账。它仍缺以下独立链，不作为标量两条主请求的共同前置：

- 冷 factory／构造／clone 谁写 arg0 记录的 +0x150 首态和 +0x58 模型，及真实 Life／Flags、doodad／destructible 归属。
- slot5 的实际 dispatcher／调用频率，`759200` 的注册与触发；slot5 state0 在函数返回前已经置1，不能凭另一个 case0 注释拼出 Birth 完成时机。
- +0x148／+0x14C 的类型、写者和推进，以及 bit24 到退出、退休、析构和再次实例的真实链。
- `759430` 的 this[82] 与 arg0 记录 ABI。work51 已给 CDoodads 虚表基址／RTTI，`6FA59E70` 是否仍位于同表及其实际分派仍须确认，不能只由差值称完成回调已闭。

原生侧只需补构造／clone／销毁／再次实例的状态与随机归属。V3 作者事件、Undo／Redo、暖恢复和保存冷开的映射由 C 在后续正式授权内按既有合同承担；不要求 Game 存在对应 HTTP、Undo 或 SaveAs。DNC／Fog、PREM、附件、局部灯仍按原需求分域，不能笼统拦住全部渲染模块。

## 数值见证的实际层级

按已收指令表达式和既有 R31 后级独立计算，有以下有限正分母见证；未执行 Game 或 V3 采样函数：

| 输入／结果 | Game 指令表达式 | 当前表达式 |
|---|---|---|
| delta=16777217、den=33554435 | 先分别转 f32，再除：ratio bits `3efffffe` | f64 商后落 f32：`3f000000` |
| 左值 bits `00000000`、右值 bits `3d008040` | 新 linear 次序 raw bits `3c80803f` | 当前 raw bits `3c808040` |
| 既有 R31 外观量化 | alpha byte3 | alpha byte4 |

D700／P1000 方向的负差一次 +D 算术也已由 `78A1B0` 直接闭合，不再借 KKWE helper。但上述数值仍不是实际资源可达结果、正式 GPU expected、原机配对像素或新产品通过；字段交接和实例上下文须随完整模块继续审定。原有 R33 执行和来源只见[0.17.13 报告](ACCEPTANCE-0.17.13.md)，本次说明性维护不替代这些来源。

## 2026-10-28 r2补交闭合与完整模块计划附记

本节只追加更正，本节之前11481B正文保留形成时事实。[r2五文件快照](../tmp/r34-native-intake-20261028/root/source-snapshot-r2/facts.json)、[根第二次裁定](../tmp/r34-native-intake-20261028/root/intake-decision-r1.json)与[三方补记](../tmp/r34-native-intake-20261028/root/second-intake-complete-r0.json)已收外部46ed0c4b、ffacce80补交，撤回两条旧请求：826DC0到compiled key的Value／左右切线装载交接，以及CAnim F bit0冷init／clear／clone前值归属。新资料触发active，旧三轮blocked计数不沿用，不重索八体、置1口或零售模型端点实验。

- 826DC0与81D760逐次移动float slot，文件Value／InTan／OutTan按序落compiled +4／+8／+C；243／245仍identity。mode2／3实际读取A.Value／A.OutTan／B.InTan／B.Value，不用课本改写右槽，不用恰右键实验倒填原公式。
- 780F50／7811A0的flags0／0x80、785B30的dest侧clone ABI及尾7781C0清0x41已收；bit0／bit6清除不等bit1。不能延用30篇“永久carry／没有clear／编译一次标记”的概括，也不要求先证明全Game无其他writer。
- 外层R+54是layer descriptor granule，R+98才指CAnim；其与CAnim+54 F分域，130CD0的拷贝不当作F或raw GEOA／KMTA全槽搬运。64／512是池模板参数，不是已证轨道容量。no-write继续保各实例实际目的槽，而非局部临时out的零。
- r1八体541B（含单CC542B）、Horner51B栈t／c0..c3更正、243／245 identity、F置1和实例初值继续有效；首读19292B未留本地全文的更正史保留，当前r1报告20736B与转储12136B不再称仍有旧Horner冲突。

依据见[A第二次审查](../tmp/r34-native-intake-20261028/a/second-intake-r0.json)、[B第二次审查](../tmp/r34-native-intake-20261028/b/second-intake-r0.json)、[C第二次审查](../tmp/r34-native-intake-20261028/c/second-intake-r0.json)。旧两缺口转为[完整Game标量模块计划](R34-NATIVE-SCALAR-PLAN.md)的实施、状态／proof／恢复／计账和真实公开链验证责任；不是只修linear，也不以材质域名覆盖全部caller。CDoodads／环境／PREM／附件／局部灯余项独立，不作该模块前置。

本次只按[八文档授予](../tmp/r34-game-scalar-20261028/root/plan-docs-grant-r0.json)落计划及合同，未授产品／测试／工具，未新增Go／GPU／产品通过。实际0.17.13与拟0.17.14未构建的状态、根审与后续整批实施入口只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。旧R33报告、gold和原失败冻结；KMTA ASM／全FP环境与原机配对像素不因本次静态补交宣称闭合。

## 2026-10-28 完整实施授权附记

前述r2两条旧缺证已撤的事实保持。根已按[完整计划](R34-NATIVE-SCALAR-PLAN.md)发出[整批实施授予](../tmp/r34-game-scalar-20261028/root/implementation-grant-r0.json)，项目承担正式Game纯／混合／派生的唯一host carry、全部标量模式、proof／恢复／计账及公开维护保存验证，不再向用户重复索原链。新增R008受控原始源和事前[HTTP expected](../tmp/r34-game-scalar-20261028/a/http-expected-r0.json)以24总／22正文／2内部保护原18正文，用已有pause／Frame350验证Hermite实际.375／95；派生常值.5与混合静态对照按各自证据层级使用。

这是授权与合同的日期补记，未把独立gold、owner格式／语法／只编译自检记为功能通过；原R33来源不替换。唯一当前实施与后续验收状态见[施工计划](CONSTRUCTION-PLAN.md#当前状态)，旧正文和失败原件不改。
