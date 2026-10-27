# R22：用户已交KKWE证据与当前边界纠正

2026-10-27。**本轮仅文档事实纠错，当前有限已验仍0.17.3／9a7c919。** 消费既有用户交付，不重新运行原机或V3，不改生产、测试、版本或GUI，不把资料入账当新功能验收。维护计划及事实矩阵先落[新tmp](../tmp/r22-evidence-docs-c-r0/plan.md)；已消费[B完整只读复核](../tmp/r22-kkwe-intake-b-r3/ready.json)，适用静态与来源保全结果见[static.json](../tmp/r22-evidence-docs-c-r0/static.json)／[ready.json](../tmp/r22-evidence-docs-c-r0/ready.json)；这不预称根对本次文档验收通过。完整War3渲染1:1与KKWE编辑目标继续active。

## 本次维护计划与精确写集

本批按“消费指定已有资料→按PE／后端／PID／frame拆事实及矛盾→同步当前入口／收窄请求／拆offset→静态检查链接、语态、白名单和封存保全”的顺序实施。B直接审其十八份既有输入，C消费审计结果并更正维护；没有从V3 got回填原机gold或新增采集。计划、文档实施和静态验收随本报告同一后续检查点保存，详细过程保ignored tmp。

精确跟踪写集共10MD：

```text
AGENTS.md
README.md
docs/CONSTRUCTION-PLAN.md
docs/PROTOCOL-AND-EVIDENCE.md
docs/RENDER-BEHAVIOR.md
docs/R17-EXISTING-EVIDENCE-INTAKE.md
docs/NATIVE-EVIDENCE-REQUEST-R17.md
docs/INTERFACES.md
docs/EDIT-SAVE-DEPENDENCIES.md
docs/R22-KKWE-DELIVERED-EVIDENCE.md
```

前九入口同步当前事实／数据需求与不变产品基线，本报告保存资料范围、冲突裁决及静态结果。旧验收、R21计划、Go／测试／版本／工具／输入／gold均不修改；不新增第11个跟踪文件。若发现真实产品差异，由根另定完整模块范围，不借本次维护先行施工。

## 来源、适用域与已有交付

| 既有来源 | 本轮实际消费 |
|---|---|
| [work37／25](../../../war3dll/work37_native_vs_kaiju_render/docs/25-KKWE静态回答139-141与PRE2-2026-10-27.md) | 全文；早期静态推论与§6后段KKWE实测必须分开，后段已更正默认值及模块来源。 |
| [work37／24新增§7](../../../war3dll/work37_native_vs_kaiju_render/docs/24-V3修复A1与入账-2026-10-27.md:101) | 仅新增§7；对三类需求的回填位置与n12 mip更正，不重新核§1–6产品结果。 |
| [work50／02覆盖表](../../../war3dll/work50_kkwe_launch_modes/docs/02-R17覆盖对照.md) | 全文；作为导航与作者归纳，不能覆盖原始字段或消除文内RIBB归类冲突。 |
| [n2 PRE2／RIBB](../../../war3dll/work50_kkwe_launch_modes/notes/n2-kkwe-pre2-view-normal.md) | 全文；常量normal生产／布局、状态束与后段有限顶点采样，早期默认值推测不沿用。 |
| [n12单draw／纹理](../../../war3dll/work50_kkwe_launch_modes/notes/n12-isolated-draw-pixels.md) | 全文；跳DIP的侵入式贡献、两纹理level0与10／9mip，不能推广正常帧或全部资源。 |
| [B saved-r2](../tmp/r22-render-saved-b-r2/audit.md) | 全文；Game保存helper的WORLD=256／VIEW=2端点及未闭getter／DNC灯记录分域，不拿Game替KKWE。 |
| [C offset审计](../tmp/r22-offset-gap-c-r0/audit.md) | 全文及已封facts／READY；现有导入原点和未闭special批量父流程分开。 |
| [根原始JSON源审r8](../tmp/r22-root/coordination-r0/raw-record-review-r8.json) | 完整解析结果；144条状态HRESULT、FVF及累计counter／保存行分层，不是本轮新采样。 |
| [B r3审计](../tmp/r22-kkwe-intake-b-r3/audit.md)／[findings](../tmp/r22-kkwe-intake-b-r3/findings.json)／[READY](../tmp/r22-kkwe-intake-b-r3/ready.json) | B直接审18份既有文本输入：9MD＋2保存静态TXT＋6原始JSON＋1fresh-default TXT；生产源复用旧12＋新增6。C完整消费其审计／READY并解析findings，**不冒C直接复核全部18原件或6新增源码**。 |

本批KKWE身份按既有交付记录：WorldEditKKWE.exe，形成时4378714B，PE32／ImageBase0x400000，D3D8后端；实际系统`C:/Windows/SYSTEM32/d3d8.dll`，不继续旧proxy加载推测。map1和map2／多个PID／frame是不同采集范围。C直接读集与B审计消费层分别登记，路径／大小／mtime及精确阅读范围见[事实矩阵](../tmp/r22-evidence-docs-c-r0/facts.json)；C未重新读取PE、注册表、map／MDX／BLP、原进程或图像正文，也未沿笔记链接启动任何取证工具。

## 可以撤下的笼统缺口

指定PE和采样范围已有139=0、141=1、146=2、148=0，以及145／147同切；引擎写口零写入与新设备默认／现场查询各自有证据，不再广泛请求“KKWE实际139／141及继承”。137由modeflag控制，捕获内格式索引奇偶相关不能升级为所有消费者的因果规则。

[根r8](../tmp/r22-root/coordination-r0/raw-record-review-r8.json)的frame12为144 draws：实际FVF274×139、338×4、82×1；139／141／146／148各144次查询HRESULT0，值分别0／1／2／0。145／147为0／0的139条、1／1的5条。137为1的139条、0的5条，只是该帧分布；143实际81条为1、63条为0，不能抹成恒值。state21查询144次HRESULT非0，0xDEADBEEF是失败输出占位，不能当有效render state。**实际失败返回与根本未记录HRESULT不同**；普通DIP返回未记录不能补成成功或失败；raw读回的hr／hrl／hrd成功也不能代DIP HRESULT。

按[B r3全数组统计](../tmp/r22-kkwe-intake-b-r3/audit.md)（不冒根r8已含6重合等字段），`draw-binding3`的10640 draws／592 PRE2是累计counter，保存正文是frame10／11各147、共294 samples；另40 tagged PRE2跨frame0..10、全部137=0；294 samples内有14条tagged，另表只有6条与samples重合，不能加成334独立draw。该文件FVF为格式表索引，frame-trace为实际位值；索引1／2／3分别映射82／274／338，三个实际FVF整数均为偶数，不能把索引奇偶当位值奇偶或混列计数。保存样本137／145147相关无例外，仍不推广全部FX／场景。

vertex样本仅3组／9个stream头顶点；frame12共享IB指针但idxArgs有122种，未含真实引用VB／IB字节。W/V/P、Material、启用灯／顺序、blend/depth/cull/fog、部分stage/sampler、viewport、quality、rawRT／Present与clock已有交付，不再整组索要。frame12／15／18／20各记录须按本身PID／frame关联；Present侧保存的W/V/P是尾部UI状态，不能当该帧每一个早先draw矩阵。B获准读取现存JSON的全记录统计不是新原机实测；C消费这层审计，不重复运行采集。

## 必须更正的旧推论

| 旧说法／冲突 | 当前裁决 |
|---|---|
| 25头表／n2早段141默认FALSE、146默认MATERIAL | 后段实测为141=TRUE、146=COLOR2；139=0、148=0。前段标签及由FALSE推COLOR1无效的请求撤下，原件不追改。 |
| 137由格式索引奇偶直接决定／所有FX无光 | 静态由modeflag；样本只显示相关。未覆盖的lit FX不能用现有unlit样本替代。 |
| 02把FVF82／28B黄线标RIBB | frame12该draw为pt2／4prims的黄色line；不作RIBB实测。静态RIBB设置fmt3，实际表码338／36B，源20B无normal流；静态端点与此line样本分开。 |
| n10早期全部纹理1level | 早期只取有限UI样本；n12 draw54为512×512／10levels，draw119为256×256／9levels。只按该资源范围更正，不外推全部UI／模型／粒子。 |
| 原材质Emissive全0／frame18快照可证明35次SetMaterial | 按[B r3](../tmp/r22-kkwe-intake-b-r3/findings.json)，frame12／18／20各144份17float Material、各9种／18条Emissive RGB非零／Specular RGB零／Power0。frame18相邻快照变化34次；35次M事件直接证据是frame15的1162事件，不能由34次变化反推该帧API调用数。 |
| PRE2常量+Z＝最终WORLD／VIEW灯空间已定 | +Z生产／提交已证；完整W/V／Light联合域与可区分lit输入仍需闭合。现V3桥不改，不称新同构、也不凭这一点定新bug。 |
| stage默认与每draw实取混同 | frame20只显式快照stage0的13／14／18；TTFF0／ALPHAOP等来自独立fresh-device probe加未观测写入的有条件推论，不能冒逐draw getter。probe的TSS12虽hr0但仍为0xBAADCAFE占位，不提升成有效业务值。 |
| n12图＝正常全帧gold | 跳其它DIP、保状态调用，是侵入式单draw贡献；与正常frame12等及其它PID分开，不能拼正常帧或逐像素合成真值。 |

[B r3的矩阵／灯／stage边界](../tmp/r22-kkwe-intake-b-r3/audit.md)还必须保留：frame12的12元素逻辑仿射identity为`[1,0,0,0,1,0,0,0,1,0,0,0]`，frame15／18的12元素identity为`[1,0,0,0,0,1,0,0,0,0,1,0]`，不是同一内存layout。P为16，frame18 T0／T1为16而frame15纹理矩阵仅12；十进制取舍不保证原F32位，不能跨帧直接拼bit精确oracle。frame15灯记录只保存type／diffuse／ambient／direction及灯0两次setter与enable切换；灯1–7无本帧setter不等逐槽getter证全禁，82次draw在本帧首M事件前也不等没有继承Material。

PRE2生产入口70B2E0→70A240设置fmt3／36B，normal读取8570B4／B8／BC的+Z常量；RIBB708EE0用源20B pos／uv，无normal流，交错缺省+Z。Game与KKWE各自地址／后端分开；B saved-r2的Game setter端点不补KKWE最终normal-light传输。V3现行VIEW正交转置桥继续标为明确策略，本轮不改渲染或提出未经完整模块验证的桥维修。

## 尚需的具体输入，不重复已有大组

只保[收窄请求](NATIVE-EVIDENCE-REQUEST-R17.md)：资源文件／mip到目标draw绑定、draw真实索引范围所指全VB／IB及流偏移／base／有效矩阵、确实lit且可区分最终FX灯域的样本、以及正常帧目标draw到已有RT的完整绑定。只有完整FX时序／出生像素重放确实需要时，才补instance出生到目标帧的事件／World／sequence／FrameMS／GLBS与RNG初态／消耗；静态无状态末端比较不强迫这整段历史，以上缺项不作每个后续模块共同前置。无srand观测不证明初态1；局部tick／rand样本不补完整历史。

已有纹理level0与10／9mip、normal／Material／灯0、rawRT不能再作为整个空缺索取；实际map／UI切换不当两组场景相机。需要补证时允许先关键项，不要全状态笛卡尔积或新工具框架；代理不自行采集，UNKNOWN也不把完整目标统一blocked。PREM／CT523原缺件保R20分域，本轮不重复扩请求。

## offset从当前笼统待办拆开

[C完整审计](../tmp/r22-offset-gap-c-r0/audit.md)确认W3E Center导入→Native packed XY→AuthorOrigin／NativeOrigin映射→局部作者／保存／恢复已有，nonaligned与packedFold有直接合同源码；本轮没有为任意非对齐图补写真实HTTP验成。

原5F37A0只闭351B／127指令的special runtime全表格偏移、收越界新origin后按原序删除及coverage重建。5E6929只有call候选与前64B，完整父流程／尺寸／原点安装／其它manager／历史／保存合同UNKNOWN；不猜resize或地图平移，不用普通DOO Transform／special.Reset替代，不发明地图平移协议。普通B桥top另域，产品候选写集0。528F30完整作者组合也仍仅候选，未因本次文档维护实施。

## 产品基线与本轮验证

最新有限产品验收保持[0.17.3](ACCEPTANCE-0.17.3.md)及检查点9a7c919；实际EXE来源仍600e82aa9ff80e2730f0750d96700854203c961a加构建时单一`native_pathing_schedule_test.go` dirty，20417024B／UTC ticks639286522964669187，2103项实际选源保持。该来源不能换成将来的文档纠错提交。

本轮10MD维护计划＋事实实施＋静态验收由根同一后续中文检查点保存，具体提交见Git日志，不单独提交计划。旧R21及所有验收／失败、旧工具／输入／gold／图像原件保持；不编译、类型、功能、产品或原程序运行，不读config、不计算文件hash、不外写、不派生。B最终READY已消费；本次验证仅UTF8／Markdown／JSON／行界／本地链接／当前语态／白名单与旧报告／选源／EXE的静态保全，实际结果见[静态记录](../tmp/r22-evidence-docs-c-r0/static.json)及[C READY](../tmp/r22-evidence-docs-c-r0/ready.json)。不以静态记录冒功能／像素验收，仍由根完整源审后串行Git。
