# R16／0.17.0 普通模型RIBB计划与完成记录

2026-10-26。**本计划限定的R16域已完成修复与集中验收，最新已验为[0.17.0](ACCEPTANCE-0.17.0.md)。** A／B／C开发owner均为GPT-6.1 Sol／max，根只协调、源审、集中验收和串行Git，不派生孙代理。[停工交接](HANDOFF-2026-10-26-R16.md)保留形成时暂停和失败现场，不作为当前状态或复用退休代理授权。

## 0. 实际修复与验收记录

根[原五包类型](../tmp/r16-resume-20261026/root-coordination/typecheck-session-r1/summary.json)和[补充两包类型](../tmp/r16-resume-20261026/root-coordination/material-types-session-r1/summary.json)通过；补充两包是原集合的受影响子集。[CPU／race最终归并](../tmp/r16-resume-20261026/root-coordination/session-r1/cpu-race-final-union-r1.json)各100主／140子全部最新pass、0skip、无DATA RACE，来源保持；按主Run重置旧子项后分批归并，不是重新一次全跑100或整仓测试。100主＝29新／71直接旧，原98加已有R6Cliff和FrozenPacket主，新增主声明0。

[唯一GPU r5](../tmp/r16-resume-20261026/root-coordination/gpu-session-r5/summary.json)ready=true、exit0，1主pass／0fail／0skip、sourcePreserved=true；使用事前[input-freeze-r4](../tmp/r16-resume-20261026/root-coordination/session-r1/input-freeze-r4.json)的46模型／280控点／12组／182 FacingReferences，实际5copy＋N00旧nocapture包提交，G00–G04五图均由根逐张查看。仅两个背景控点XY调整，46源及全部物理槽／面参考保持；50个背景点均经独立闭面排除和至少2.5px边距核对，详见正式报告。

[HTTP主r2](../tmp/r16-resume-20261026/root-coordination/http-main-session-r2/result.json)PID206760完成初始8种profile全Ready／Editable（含R005）、14作者动作、7PNG、memo／CAS／暖恢复／跨Doc和Save1；[同EXE真正新PID冷开r3](../tmp/r16-resume-20261026/root-coordination/http-reopen-session-r3/result.json)PID208248完成最终9条ordinary／7种、1PNG和Save0。8张图均1280×780且根逐张查看；原包和主／冷audit-save均通过。全部自启PID已严格身份受控停止，不冒正常GUI Close／device-loss。

唯一Save逻辑Written为DOO／WPM，独立ByteChanged仅DOO；W3E完整7B恢复且未写，WPM正文原样但逻辑重写，DOO9条、普通字段／特殊尾／512B前缀／其它成员保真。R004已由冻结remove删除，最终冷目录必需7种；旧reopen错误要求8种的失败原件保留，c-http-r3只改两方法按initialProjection／finalProjection取事前必需集，R005仍实际Ready。attributes已写checksum仅消费布局，不声称独立有效性。

[build-session-r2](../tmp/r16-resume-20261026/root-coordination/product-build-session-r2/build-result.json)的已测EXE为20401152B、版本0.17.0，实际来源为`a75852e98c10deb784f0475536c6a8ef17c75738`加构建时已录18项dirty；首实现提交为`6f0da4d2772c2c69b22be20869a9413f49634c84`。[最终生产选源核对](../tmp/r16-resume-20261026/root-coordination/session-r1/final-product-input-review-r1.json)的2103项路径／大小／mtime全未变，不计算文件hash；后续维护提交不能替代实际构建来源。

[父材质补充r2](../tmp/r16-resume-20261026/root-coordination/session-r1/material1-freeze-r2.json)只准普通CModel的rawRenderMode0／1，保原word、layer／GEOA／KMTF／KGAO，不加白化／Unshaded／Blend／排序分支；0x2及组合0x3仍typed拒绝。原102加两份授权直接旧测试共104必需路径＝A26／B29／C49，B4条件未启用；不扩其它factory、父材质位或TerrainSource专用静态消费者。

根按真实PE section逐窗复核NoBone／HANIM：35窗3259指令和8项表。原无Bone源保具名ErrClassicUnsupported负合同，正源另具真实Bone slot0、visual／pivot／BoneSlotToVisualNode；classic_compile.go不改。父材质原证20窗2051指令和7项表、depth6窗547指令支持有限raw0／1资格，不推导其它位。

C维修包括Sequence=-1省略伪Frame、shadow布尔列、Source／Bytes／SHA产品缓存身份、负LifeSpan合法钳位和Rows0真坏源、同源坏读保cause及客户端零读。作者夹具改用产品authorOpenOptions和同ProcessRuntime.random安装双策略，旧r9地形helper保持；旧Doc关闭和新Doc／Prepared／Manifest清理完整。旧R6断言按Size-before-Read和resourceFork全目录回滚修正，未让缺失也Read或发布失败source；另保classic_resources_test.go的一处gofmt空行。

恢复起点为[session-r1/initial](../tmp/r16-resume-20261026/root-coordination/session-r1/initial.json)：HEAD a75852e、启动10个dirty。原起点0.16和首实现／停工检查点由Git及[正式报告](ACCEPTANCE-0.17.0.md)承接；原CPU／race89主过／9失败、123子过／4失败，生成器r0失败、GPU各失败及旧reopen失败原件保留。最终结果分批收齐，不覆盖旧记录。

[冷visitor补充](../tmp/r16-20261026/root-coordination/implementation-amendment-r0.json)按真实allocation identity／bytes去重，同identity异bytes拒绝，旧Prepared真正Close前保信用。[publication峰值修复](../tmp/r16-20261026/a-frozen-peak-repair-r1/repair-notes-r0.md)按最大pose次数0／1／至少2报价header／pose正文1／0、2／1、2／2，叠加旧publication与原512B裕量，checked运算；不冒Go heap／driver实测。

本轮运行入口为[根run-stage-r1](../tmp/r16-resume-20261026/root-coordination/session-r1/run-stage-r1.ps1)、[c-http](../tmp/r16-resume-20261026/c-http/README.md)、[c-http-r3](../tmp/r16-resume-20261026/c-http-r3/README.md)和[c-process](../tmp/r16-resume-20261026/c-process/README.md)。A schema2／metadata-bytes-structure-r2；GPU以fixtureDir及ORACLE_PATH／BYTES／MTIME_UTC_TICKS冻结。PNG直接bytes，进程真实创建FILETIME／路径／系统及服务session／EXE大小mtime；产品协议摘要保语义，不计算文件hash。

临时记录只新tmp，EXE／冻结输入／PNG／SaveAs只新bin，原地图和外部程序只读，用户config不读不改；正常Close／device-loss未发生，不声称通过。修复及正式报告随第二检查点交根核白名单串行Git，提交身份以实际记录为准，不预填未来身份。

完整War3真实渲染1:1与KKWE真实编辑总目标仍未完成。零售逐帧1:1、原机D3D139／141和VIEW-normal末端、其它父材质位／factory、PREM／附件／局部灯／完整环境天气／实时昼夜、外层visibility／cache、普通B桥top／完整GUI射线／全图offset、Go heap／driver峰值与正常Close仍未闭合。地形编辑及验收继续HTTP／MCP，不恢复已取消的新GUI编辑要求。

## 1. 模块目标与边界

完整补齐普通 CModel 的 RIBB：纯 RIBB、GEOS＋RIBB、PRE2＋RIBB、三者混合；普通 DOO 模型及通用 shore 模型共用真实冷定义、原型／clone、node 发布、环、静态全层材质、共同队列、GPU、当前与旧 flight、跨 Doc owner、暖恢复、普通作者／保存／新 PID 冷开。

不以第一层、静态带、恒空环或 waves-off 代完整消费者。empty／hidden／alpha0／零层仍是合法源和共同接受项，Ready、accepted 与实际非空 strip 分开。不能因纯效果零 GEOS 返回 ErrNoGeometry，或因为文件含 RIBB 就给其它未实现 FX 授权。

cliff／ramp／category-C special 使用 `539CF0→580760` 静态 GEOS／MTLS 专用链，不注 RIBB；其共有 ModelAsset 副本与恢复代码仍完整带新字段。通用 shore `45EA30` 为完整模型链，必须接同一 RIBB 消费者。

完整 V3、War3／KKWE 零售逐帧像素 1:1、heap／驱动峰值实测、普通 B 桥 top、完整 GUI 射线、全图 offset、PREM／附件／局部灯／完整环境等仍是全局剩余目标。R16 不增加单位／物品编辑、游戏模拟或新 GUI 编辑与验收。

## 2. 权威原事实与证据优先级

原 PE 为同 SHA `78b857d6962bb50e8ee7262cf13eef6c455c2cd4026b2adbdb68012f7be1789a`。根已核 A 原窗，当前权威由 [A r1](../tmp/r16-native-ribb-audit-r0/audit-ready-r1.json)的独立叶与 [A r2](../tmp/r16-native-api-proposal-r0/native-ready-r2.json)勘误共同组成；r2 SHA `47dcb574542f1dea8815361575adec81cbf1166eac745345ab6a94f8f9d96d4b`。

**r2 明确替代旧 r0/r1“先后两 loop”的错误文字。** `4A80A0` 按 controller54.mask0x80 互斥：full→4A89B0，simple→4A80C0，各自 ret；不是两次顺序发布。full 从真实 root／children 图 children-first 后序，每实际 kind6 先4AAB20六属性／World，再708C20取一次tick；simple只TRS／palette，零RIBB publish／tick。各自出口置 F。

mode 来自 source factory／ctor／clone，不是 HasSEQS／本帧可见粒子推断；完整 CModel 的 model94.mask0x10 由45ED00和clone产生，提交门独立于 F／VS／环／层数。根图必须原注册序、合法父子、无环／重父。literal发布序 `[2,0,1]` 与 draw源序 `[0,1,2]` 分别验，不能全数组每帧一次代原访问。

RIBB model-owned CRibbonEmitter数组；原型冷配，native clone深拷活环／年龄／basis／head／tail／carry／lastTick及controller中间态，末端最终清F1／0x40、controller lastMS取缓存，selected sequence／逐GLBS保留；Warm／候选不执行该末处理。没有PRE2的全局Active／Retired模型，也没有RIBB globalStep；本体不抽CRT。

708C20 自行 GetTickCount，DWORD 无符号差乘原0.001f并FST，覆盖 caller delta。配置 lastTick=0，初次 uptime 边界、>=life 清环、wrap均保；动画 pause／speed 不等于 ring 冻结。无 pose 就保 lastTick，恢复真实 pose可见 gap；失败可不发布状态，不能回滚外部时钟。

六属性保有状态 no-write，KRVS总keys0写true，其它门按原F／key窗口；合法切序列清1／4。每 GLBS槽按原整数动画增量模推进，插值负分母修正取当前局部 SEQS长度D。KRTX多键模式1/2/3的原leaf只是ret，临时0被发布；不能套 Classic／KMTF整数采样或假补Hermite。

全 MTLS层在4746A0冷拷，RIBB已闭链没有KMTF／KMTA／TXAN热setter；保源声明而不虚加动态消费者。469340→708A60按各层原ReplaceableID只换texturetoken，flags／sampler不变，不套PRE2 ownID。

ring保原cap、age界、carry／gravity／Bezier与float落点；原WORD截断low16及完整2cap顶点地址域。r2证413730将完整初始化槽XYZUV真正写+0，high-cap alias有真实producer，不能按cap总数拒或压紧live环后重解释同WORD。unused age未读不冒已知。

原共同24B队列：每完整模型GEOS→PRE2→RIBB，各RIBB源ordinal，空／VS0／alpha0／零层仍append；先共同10000前缀再sort。kind3 priority0、原pivotWorld；每层原序TriangleStrip，packedARGB恒diffuse流stride0，缺normal(0,1,0)，点已WORLD，不二乘ModelWORLD。

共享D3D139／141与终端灯／VIEW原机现场仍按已登记GX限制，受控Vulkan像素不是原设备逐帧证据。其它独立R16原数学与仍未闭域详[A事实](../tmp/r16-native-ribb-audit-r0/ribb-native-facts-r0.md)、[六轨道](../tmp/r16-native-ribb-audit-r0/six-track-publication-r0.md)、[GLBS补充](../tmp/r16-native-ribb-audit-r0/glbs-and-publish-addendum-r1.md)；错误loop句由r2覆盖。

## 3. 完整冷资源与能力

一次实际胜出模型正文形成Classic／PRE2／Ribbon三份合法typed定义；同格式／目标／源SHA强核，纯Ribbon允许其它nil，不伪造GEOS。RuntimeSourceKey、LogicalSourceKey、AssetKey分域，profile覆盖不另造原型；跨Doc同hash不伪物理共享。

RibbonTextureBinding逐emitter source ordinal＋原MaterialID层ordinal唯一一项，保原TEXSID／ReplaceableID／rawsampler和实际Texture／SourceKey。全层必须闭合，少／多／重复／错源／错sampler拒绝；零层合法无绑定。profile非零ID／有效文件门和map坏覆盖不回退沿原策略。

模型size在Read前；encoded后先A `QuoteRibbonCompile`有界扫描，预扣同源Classic＋PRE2＋Ribbon全部typed编译工作区／retained上界，再任何实际typed编译。`CompileRibbon`三参显式MaxWorkspaceBytes／MaxRetainedBytes／MaxWorkSteps且内部重核quote／SHA。逐纹理size／header／所有RGBA／mip目录在各自分配前计信用。胜出来源与size/read必须一致；不借ResourceSource“已登记”冒实际正文校核。共享叶修复覆盖实际前驱，不只最后decode。

保BLP原连续mips、合法1×1尾完整校验、TGA原尺寸及sampler单次映射，不为RIBB改变已验像素回退。GEOS动态可达纹理和Ribbon静态层各自准备后按真实backing去重。所有未知FX／材质类型维持typed资格；不能只删Unsupported标签。

BLP JPEG实际SOF／分量／采样／多scan平面与高级crop并存须在decode前报价，不以BLP头RGBA代完整工作区；TGA色表／RLE及encoded拼接同样纳入。仅在新model_budget叶作有界格式声明检查和成本，沿已有decoder／fallback／像素；显式owned峰值不冒Go heap或驱动实测。

prepare能力来自实际Profile/variation／源／完整消费者；HTTP不能上传路径／定义／随机／grant。新普通DOO Add只能选已准备的Profile；独立输入在冷图声明所有目标TypeID/variation，若最终实际共享冷链需新授信入口须先根审，不在命令中I/O。

## 4. 唯一发布、时钟与候选事务

根已裁定：**仅含实际Ribbon的模型**由A单一model-owned controller／opaque publication产生local Frame、逐GLBS余数、祖先World、F；GEOS／PRE2／Ribbon共同借用。旧无Ribbon／Classic-KMTF数学不改；不为RIBB泛化重写全部旧动画，也不能跳过混合必要语义。

全局PRE2 Step仍主循环在先。模型内部PRE2 typed单node callback与Ribbon GetTickCount同步按真实postorder穿插，不先整PRE2再整Ribbon。C唯一FIFO让本pose候选controller／PRE2 Publish／Ribbon／目录／Input一起提交或一起Abort；先前已接纳globalStep不被伪回滚。

私有Win32 DWORD reader仅每实际708C20同步读一次，无新公网tick／seed／flags／epoch，0为合法DWORD。A不得retain callback，B不读时钟／Step／CRT。相同成功Input的render重试／capture只复用；新的真实pose不得按frame号抹掉。

ordinary动画wrapper读4398B0缓存，shore为lastMS＋IncrementMS；C每实际host轮一次受信DWORD供AnimationCurrentMS，Ribbon每node另取DWORD，明确为有限V3外层采样政策。原clone末4A5770清F1／0x40、controller lastMS取缓存，环lastTick另深拷；暖候选不重新走该原生新clone。既有显式GlobalElapsedMS控制逐P设value%P为V3预览裁决，常态仍逐槽原delta推进，不从单globalMS重造。

上述clone／缓存producer以[A r3补充](../tmp/r16-native-api-proposal-r0/controller-clone-cached-time-addendum-r3.md)为准，SHA `b27a2e7bd28b1509599fae642b1786264654a26d68796ca4fa7104961fe96dba`：原clone精确不清0x04，合法切sequence另清1／4；不能把flags中间copy解释成最终F保留。候选COW／Warm精确保同一已接纳状态，不执行native新clone末处理。

paused只控制原动画delta；HostSuspended／renderBlocked无实际pose时不补调用，也不rebase ring lastTick；PresentationPending若仍实际pose则按原mode访问。恢复／冷GPU安装耗时不能沿现clock.installed默默清lastTick。宿主调用门与尚未证原KKWE完整离屏策略分层说明。

根已采纳：含Ribbon只以真实Playback.Paused映射native动画pause；不继承legacy clock.suspended／d.poseSuspended／pending偷置pause或rebase两个last。无pose后ordinary缓存current与shore增量各走原wrapper，真实global PRE2 physics仍独立原域；旧无Ribbon冻结／rebase保持，不为本轮添加新预览冻结政策。

现ModelFrameInput是唯一联合bundle，C仅私有缓存；PRE2／Ribbon共同Doc、revision、TerrainOrder、SimulationRevision、SampleSerial、Camera。内部publish／tick串号与Digest分域，不强令Ribbon次数等于PRE2StepSerial。普通／shore两消费者共用modelID/generation。

B `ModelPublications.ResolveModelPublication(ObjectID,AssetKey)`与DerivedModelFrame.Publication借A `mdx.ModelPublication`；GEOS以pub.ClassicInput(opacity)进入既有PrepareSampleKey／Sample。snapshot.Model.PublicationDigest与pub.Info.Digest及source／共同stamp强绑，不再重建该模型Time。Classic缓存只存强验后compact小值／Digest，不无账悬挂大publication。没有真实pose时只读冻结冷/current publication，不能为渲染额外取tick。

## 5. 渲染、后端适配与完成身份

B保持现PrepareModelFrame入口，只同步借immutable snapshot／resolver／显式draw目录。目录与真实ordinary＋resident shore提交集精确一致；未提交但仍持有模型可留snapshot，不能全图draw或删运行目录过门。snapshot nil只在真实无RIBB目录；空环不能省。

固定FW只收uint32索引。A保已截断WORD与全slot；B逐值零扩uint16→uint32给VK_INDEX_TYPE_UINT32，**不恢复未截断索引、不重排／压紧顶点、不改gitlink**。CPU扩展与GPUIB均按4B／项，原WORD2B另计；这是V3表示与成本适配，不冒原机16bitIB字节等价。

标准vertex／全地址域／layer-run／pipeline／shader／view epoch与GPURef按真实分配计；defaultnormal一次换轴接当前Unit灯域，灯雾／depth／cull／blend按冻结profile。不要为了可见关闭cull或偷换PRE2 VIEW-normal。完整层draw但每emitter共同队列只一accepted项。

Receipt.RibbonSampleHash绑定实际冻结snapshot、来源／代、原WORD／全顶点、颜色／层／sampler、接受排序与实际run、相机／环境及后端表示ABI；旧包实际提交继续持自己refs。completion／present／PNG从匹配flight取同hash，不用最新模拟Digest顶替。

Readonly State仅补RIBB有界逻辑摘要／成本，Status计logical collected/accepted/truncated/nonempty/layers，不能冒actualGPU执行或heap。PNG可新增ribbonSampleHash，无新编辑端点。

## 6. owner、预算、恢复与保存

A负责不可变定义、真实controller／六轨道／祖先rig、model-owned ring／clone、snapshot／成本；C负责固定冷来源、预读信用、同FIFO事件／prototype／实例／draw目录／bundle、最后owner与暖态；B负责sample消费／共同队列／全层GPU／flight／receipt／GPU恢复。跨域类型由owner落，不能各写一套采样／clock／cache。

预算按实际强根并集：当前跨Doc固定源、原型、PRE2退休引用、全部Ribbon cap、旧新候选、getter／snapshot、缓存Input、B旧新frame／CPU索引扩展／GPU标准顶点与IB、全部旧flight、recoverycapsule／CP-tail及临时编码。没有年龄／可见strip就免cap的省略，也不将native52cap当Go物理成本。

C cold credit在后台Read前经短FIFO预留，IO不占owner；候选返回后信用保到安装转实际根或失败释放。同backing去重，临时refund不写owned CatalogBytes；不把无关Classic-only资源塞新增FX总上限。差一／恰好预算与失败注入在分配／发布前，跨fork不能各自满额。

具体联合常量复用：冷bank256MiB共同含retained／encoded／compile-decode workspace；PRE2＋Ribbon runtime128MiB；联合publication／snapshot／cached Input冻结64MiB；C小目录仍既有64MiB。数量门为65,536模型、65,536联合emitter、4,194,304 Ribbon capacity对；冷编译work67,108,864、一次联合publish work16,777,216。全局先checked和，子核不给独立同额池；cap高低不取代真实Go／GPU字节报价。

A `PRE2System.BeginStep(stamp,budget ...PRE2Budget)`只在本事件收窄原有限配置，0字段为继承；C先扣Ribbon固定归域的ModelBytes／独立pub-snapshot及旧冻结，剩额0／不足最小候选直接预算拒，不能传0误当零限。Quote的RuntimePeakUpper／FrozenPeakUpper包含首分配前真实临时峰值，下一事件恢复原天花板。

native clone保live环／lastTick／carry／basis且有上述controller末处理；暖恢复精确保同一已接纳controller／GLBS，不从磁盘重置。Remove无RIBB伪Retired；PRE2尾与旧flight独立保。最后Doc逻辑owner退出后，冷强根／信用仍保至B scene Close真实返回，旧packet先满足CPU释放／GPU完成；同source多profile不重复原型，跨Doc源不相等不能误共用。

B modelGPU／source强借A冷定义至scene Close；frame/page/progress不另pin A动态大根。C保持对应Prepared冷信用至B Close返回，warm旧新Prepared共同计至old.Close；正常Close先B fence／lease结束再retireEffects，无新perflight A lease。B只计自有转换几何／UInt32／Ref及恢复工作区，不把同一冷定义伪成第二份复制重复相加。

地形恢复仍真实CP＋最多四条actualtail；模型运行capsule不是每tail一份整环。fresh InitialScene.Models全typed副本／source/binding强核，freshCliffs.State取同Doc真实dynamic根，专用地形不注FX。发生真实新增pose需如实计数，不能为暖PNG相等跳过。

普通DOO既有Add/Update/Remove/UndoRedo与CAS/memo/generation不变；无RIBB保存字段。Save只写真实作者投影，运行环／F／GLBS／tick不落盘；普通entry、特殊尾和其它成员保护沿0.16。新PID恢复作者和冷原型，允许新合法phase，不要求旧暖环／PNG字节。

## 7. 实际stock与受控输入

根实际同512集复核：同archive/path/size/SHA，旧366个EVTS假错经独立格式修正变0；82 RIBB／2纯／62GEOS混合／53PRE2混合。停止原因为达到512模型，不宣称扫描全客户端。该次stock候选每Ribbon均一层，没有多层/KMTF实库结论；多层由独立受控源验证。

| 源候选 | 实际组成 | 来源SHA前缀 | 验证用途 |
| --- | --- | --- | --- |
| TargetArtLumber | 纯3RIBB | 3e562976712a164f | 纯效果／多GLBS／祖先树 |
| Tornado_Target | 纯1RIBB | f1850429cfb145c1 | Birth/Stand/Death／KRVS |
| SpiritOfVengeanceOrbs1 | 1GEOS＋1RIBB | 6d20d2076405e8c2 | 网格与带共同pose |
| BanishTarget | 1PRE2＋3RIBB | fd101c212b0fc87a | PRE2／RIBB穿插与共同队列 |
| NagaBirth | 3GEOS＋7PRE2＋2RIBB | 2cbac15f36007987 | 三类混合与gravity／长序列 |

完整archive/path/size/SHA／静态／材质／六track在[真实复核原件](../tmp/r16-20261026/root-coordination/stock-probe-review-r1/summary.json)，这份历史候选盘点本身不证明Ready／非空strip；最终五stock及三个受控profile的实际资格、HTTP新帧和GPU证据另见第0节及正式报告。

独立受控源补全多层／不同filter与RepID／非方atlas、六轨道local与GLBS边界／F-no-write、postorder与source序差、unsigned tick wrap／首次uptime／高cap alias／全slot已知。受控源与stock分层，不伪造stock多层，不从产品got造gold。

普通DOO冷图以合法map覆盖定义指向实际stock，不扩单位／物品编辑。输入包含所有可选普通Profile与合法地形／WPM／W3I／标准DOO特殊尾；初始参考完整冻结。通用shore可用明确map模型覆盖验证RIBB，但保持真实Water.slk族／mask／实例构造门，不另造DOO实体。

## 8. 当前所有权与冻结路径

完整C确切候选及每个直接主理由由[路径与验证映射r1](../tmp/r16-integration-api-proposal-r0/path-and-validation-map-r1.json)维护，C原冻结27生产／6新合同文件、8新主／29直接旧候选，共48路径，已纳原根冻结；父材质补充后C49／总104。原提案文件保形成时措辞，不追改历史。[C跨层合同r1](../tmp/r16-integration-api-proposal-r0/runtime-api-contract-r1.md)与[实际输入／HTTP方案](../tmp/r16-integration-api-proposal-r0/stock-and-http-verification-r0.md)记录确切资源信用、事件和保存边界。B候选与唯一GPU在[B机器表r1](../tmp/r16-render-api-proposal-r0/path-and-validation-map-r1.json)，[B最终接口r1](../tmp/r16-render-api-proposal-r0/api-contract-r1.md)列出getter／publication／旧flight和恢复；A最终typed／C适配已逐字段并表。

A已封[最终typed API r1](../tmp/r16-native-api-proposal-r0/api-r1.md)，SHA `404fd3e65d16283ec07154babbba39f9a7c5a0fa037a298bfe0c85fe5c3edd7b`，及[READY](../tmp/r16-native-api-proposal-r0/proposal-ready-r1.json)／26路径／14新主／21直接旧候选。C已逐字段读核；0-pose只reheader，保LastPoseStamp与visual时间／相机，不冒新姿态；当前controller的Sequence／FrameMS另供readonly。B提交目录、ModelPublicationDigest和A snapshot强绑。

B最终[READY r1](../tmp/r16-render-api-proposal-r0/ready-r1.json) SHA `9b6fbc805c2095877f1dfd0f27cc40457fda60f603d9202de2d243879ad78d17`，原28必需／4条件路径，父材质补充后B29且4条件未启用、7新CPU／19核心旧／3条件旧及唯一GPU；条件项按实际落地影响由根决定，不预授权扩大。

| owner | 必须完整交付 |
| --- | --- |
| A（GPT-6.1 Sol/max） | RibbonDefinition／modelcontroller／GLBS／六发布属性／真实postorder与PRE2单node桥／环clone／snapshot／成本、observe完成字段，以及 NoBone 原证与独立 HTTP 输入／审计 |
| B（GPT-6.1 Sol/max） | ModelAsset与联合Input／all-layer binding、q24kind3／WORLD strip／WORD零扩、独立shader／GPUflight／副本恢复、版本与相关选择器，以及独立 GPU 输入 |
| C（GPT-6.1 Sol/max） | sceneimport三typed同源资格／资源／size与peak、app唯一FIFO／tick／共同publication／bundle／owner、readonly／PNG接线、HTTP驱动及 launcher／stop／clock／冻结投影消费与当期说明 |

现普通动画／PRE2共同桥的直接旧影响仅在真实含Ribbon实例；仍列Classic采样、PRE2发布、来源／恢复与scope相关旧合同，不机械沿R15的91主，不扩整仓／FWsuite。新旧逐名按最终actualdiff修订，不能用候选表冒已声明／已执行。

## 9. 有限完整验收闭包

| 层 | 必须回答 | 证据合同（实际结果见第0节） |
| --- | --- | --- |
| A纯核 | 原F／GLBS／六轨道／postorder／DWORD／clone／cap／WORD已知域 | 同PE原窗＋独立literal／边界，错误loop句已替代 |
| C冷／宿主合同 | pure/mixed/shore资格、逐层source／sizebefore、FIFO混合发布、暂停／隐藏／失败／恢复／最后owner | 新C直接主与确切旧影响，差1／恰好信用 |
| B消费合同 | common10000、空项／source序、全层GX、fullslot／WORD／uint32、receipt／旧flight | 新B直接主与相关旧主 |
| 相关CPU/race | 实际修改及共同桥原义，失败集中后定向复验 | 根逐名去重，不称全仓／未来全通过 |
| 唯一受控Vulkan | 独立材质／六轨道／clock输入，旧nocapture真正submit、恢复 | GPU r5已5copy＋N00实际旧包、12控制组；使用事前input-freeze-r4 |
| 实际stockHTTP/MCP | 冷pure/mixed、普通Add/Transform/Remove/UndoRedo、暖态与完成新帧 | before→事前冻结→after，accepted/strip/PNG三层分开 |
| 保存／新PID | 唯一Save、完整普通DOO／特殊尾／地形/WPM／其它成员、新Doc冷开 | 独立audit；ring不落盘、新phase不伪旧PNG等同 |

现有HTTP/MCP动作与读接口复用，不加tick setter。每捕获匹配Doc／rev／order／simulation／sample／camera／Receipt.RibbonSampleHash；MCP与REST进入同队列。只读不可推进clock/RNG，实际时序由root集中执行冻结输入；动态环对不可控wallclock用受证时间窗口和序列身份／拓扑不变量，精确数值由受控离线／GPU源验证，不能倒填got。

HTTP输入／模型／冻结像素参数／PNG／SaveAs在新bin/0.17.0；生成源码／独立格式审计／时钟窗口／HTTP诊断仅新tmp。C 新有界 launcher 强核 PID＋真实创建 FILETIME＋path＋session＋EXE 大小／mtime；不同尝试即使数值 PID 复用也不能混证。未发生正常关闭或 device-loss 不得写通过。

## 10. 完成定义与已验边界

原freeze＋amendment r0／r1及父材质r2补充共104必需路径，B4条件未启用；100主＝29新／71直接旧，分批CPU／race最新各100主／140子全过、0skip／无DATA RACE。唯一GPU r5在事前r4输入上1pass／0fail／0skip，5copy＋N00实际旧包、46模型／280控制／12组／182面参考及五图查看完成；真实HTTP14动作、七图／唯一Save和同EXE新PID第八图完成。

[正式验收报告](ACCEPTANCE-0.17.0.md)、[最终图像复核](../tmp/r16-resume-20261026/root-coordination/session-r1/final-visual-review-r1.json)及[2103项最终生产选源核对](../tmp/r16-resume-20261026/root-coordination/session-r1/final-product-input-review-r1.json)共同记录有限闭环。根接续暂存白名单和串行Git保存第二检查点；本轮不编写后续阶段方案，不扩大本模块为完整War3／KKWE目标完成。

完整War3真实渲染1:1与KKWE真实编辑总目标仍未完成。零售逐帧1:1、原机D3D139／141和VIEW-normal末端、其它父材质位／factory、PREM／附件／局部灯／完整环境天气／实时昼夜、外层visibility／cache、普通B桥top／完整GUI射线／全图offset、Go heap／driver峰值与正常Close仍未闭合。地形编辑及验收继续HTTP／MCP，不恢复已取消的新GUI编辑要求。
