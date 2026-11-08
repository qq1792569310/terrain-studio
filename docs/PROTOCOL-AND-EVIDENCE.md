# V3 当前协议与证据

轮次、版本、修复进度及验证结果只维护在[唯一当前状态表](CONSTRUCTION-PLAN.md#当前状态)，本文件维护协议合同及证据边界。[R25](R25-COMPOSITE-BRUSH-PLAN.md)使REST `/v1/commands`与MCP `v3_command`新增同一`Tool="composite"`第四正文arm，仍由原队列和CAS／memo裁决；既有工具的正文和限制保持。公开请求没有private leaf grant、来源位证、M trace、P状态或资源控制入口。资料源审、CPU原语、真实热operator、实际新帧、PNG／保存冷读分层记录，互不冒充。

组合Begin的`Composite`必须有`Structure`与`Material`：结构为none／cliff／deep／shallow／ramp；cliff带四字节CliffID和Operation0..4，deep／shallow仅带CliffID，none／ramp不带两者。材质为keep／ground／blight／nothing／unnothing，只有ground带GroundID与Variation−1..31。`Height`省略才跳尾高度，出现时只含raise／lower／plateau／noise／smooth的Tool，显式null拒绝；Size1..8、circle／square沿公共域。none＋keep＋无Height为空程序而拒绝。混入旧Texture／Cliff／Water／Ramp字段（含null）、未知／重复字段或客户端grant均拒绝；旧Ramp的native／composite入口不因此改变Size／Shape协议。

下面是无需资源ID的请求形状，DocID、ExpectedRevision与RulesID须取当前状态；作业接纳仍不表示作者提交或新帧完成。

```json
{
  "ID": "composite-begin-1",
  "DocID": "current-doc",
  "ExpectedRevision": 1,
  "Action": "brush.begin",
  "BrushBegin": {
    "StrokeID": "composite-stroke-1",
    "RulesID": "rules-from-current-state",
    "Tool": "composite",
    "Size": 2,
    "Shape": "square",
    "Composite": {
      "Structure": { "Kind": "none" },
      "Material": { "Kind": "nothing" },
      "Height": { "Tool": "raise" }
    }
  }
}
```

一次Stamp只有一个外层ChangeSet／job／尾槽，最多五实际叶；Water保三段，ramp内部执行材质而跳外层材质，尾Height仍继续。合法同值调用可保Stage／RuntimeChanged／NativeMaintenance与Order；无真实运行变化且无需NativeMaintenance的Noop不排渲染。合法memo不重放计划、CRT、H callback或新帧；Undo／Redo只产生一次HistoryReplay。限定集合以[71主／6包合同](../tmp/r25-composite-root/coordination-r0/finite-verification-plan-r14.json)为准，执行授权与结果见[唯一状态表](CONSTRUCTION-PLAN.md#当前状态)；独立7B／palette／Native／marker／顺序gold须在got之前审定，公网不为验收增加私有debug字段。

2026-10-27：[R24／0.17.4](ACCEPTANCE-0.17.4.md)完成其限定验收。H按cap／实际backing／活动map高水位与未兑换End lease计受管逻辑CPU存储；HistoryBytes仍是旧quota，redo原已clear，不称指针泄漏。Doc纯值回调只TryLock；Growth严格增高水位，唯一Final在persistent commit前。Doc解锁后actual快照接回D并撤本H信用，CP／tail／render Peak仍按最后holder；CPU11＋3＋1归并15主63子及首次race15主63子／3包通过，不冒Go heap／GC／driver峰值。

Tick与真实Capture全程同一owner窗口，按需刷新真实quote；worker在Process票外等，活动H期间owner无锁ctx等待归账后继续真实Capture，不以空packet冒present。证据分层保持：CPU的renderer=nil只证gate／lease／Process原语，正式Tick／Capture接线经源码复核；本次HTTP仅以已冻高度Begin／Stamp／End→Undo→Redo另证四阶段完整289×7B、后继M／Scope与强Receipt新token／sample，Save0／PNG0／冷重开0，唯一实例严格受控Stop。异步terrainOwned只减的已审范围不推广为全部CPU内存；PNG0没有0.17.4新图像查看结论。

2026-10-27：前版有限已验[R21／0.17.3](ACCEPTANCE-0.17.3.md)。SchedulePathing逐call同步借实际Stage，真实selector1净变后清100／OR20再分派，末尾只Bind。CPU核low6／高c0／其它层／两计数／实际访问和执行键；HTTP核H冻结49点／Pathing空与后继M的Order134／Tick133／Required99、同体根／全P1／touched及强receipt，恢复Scene2／LoadGeneration1，唯一HR图／Save1／新PID冷读通过。CPU是28＋1归并29主64子，race首次29主64子，无原机全链等价主张。

R22已消费用户既有[KKWE实测与静态交付](R22-KKWE-DELIVERED-EVIDENCE.md)。指定PE／D3D8样本139=0／141=1／146=2／148=0、145／147成对和有限PRE2／灯／矩阵／rawRT等已入账；状态写口零写入与实际默认继承由各自证据支持，不再当笼统缺件。137仍由modeflag，捕获内格式索引奇偶相关不是普遍因果；n12跳DIP仅侵入式单draw贡献，不能与别PID／帧拼正常全帧gold。本轮只文档静态，不重新运行原机或产品。

2026-10-27：前版已验[R18 C-1／0.17.2](ACCEPTANCE-0.17.2.md)，限定V3正向高度保暖WPM兼容行为。CPU按27＋2归并／race首次各29主45子通过，CPU核四层／计数与执行；HTTP完整7B／selector3、Touched／Scope／Order和强receipt通过，四图／两Save／冷PC与原盘D0、暖P0、P1分域。原103／104及8014算式只闭合CT523 manager对象入口，不能推出terrain layer0刷新；[R19纠错](R19-CALLBACK-DOMAIN-REVIEW.md)撤回原历史即时层0差异及实施依据，完整副作用仍UNKNOWN。

前版R18 C-1真实回执以Job.Delta为有界正文：worker先按合计256项裁剪，H49完整且不截断，T一作者点／832格超限时整体Delta=nil、DeltaTruncated=true；route层再有各数组256上限，不能把T假设为前256。Stamp后／End前按同Job.Revision、活动StrokeID读取全289点／4096格，精确核独立差集；公开Brush的Change刻意为空，只核StrokeID／NextSequence／Ended／Cancelled。capture以已接纳Render.TerrainScope.Order作下界、RequiredAuthorOrder精确、visible≥required，保Scope／Author／palette／universe及scene／camera／environment／simulation和完成flight／Present，不与前一次非原子GET的瞬时Doc维护Order强行相等。

用户许可既有规则附带汇编按需只读复核，非全部规则前置；R18根／A[回放r1](../tmp/r18-current-audit/root-coordination/session-r0/attached-history-review-r1.json)保指令与门事实；消费者解释现按[R19补充](R19-CALLBACK-DOMAIN-REVIEW.md)纠正，不从同步对象回调推层0。原软件新采与取消预检仍不自动恢复。[B-1本轮审计](../tmp/r18-b1-c-r0/audit.md)仅指出Game-only已封普通loader与当前V3源路径的边界，不冒KKWE坏SNDS拒绝已证，不实施该候选或追加用户需求。

用户指向的[既有已封静态资料已入账](R17-EXISTING-EVIDENCE-INTAKE.md)：枚举语义、CPU刚性路径／FVF／矩阵分域、DNC及Game帧尾／雾分域不再重复索取。[22及n10已封更正](R17-EXISTING-EVIDENCE-INTAKE.md)确认Game 1.27 D3D9有八槽SetLight／LightEnable（0xCC／51与0xD4／53），145／147按FVF是否DIFFUSE同切MATERIAL／COLOR1；该Game域不覆盖KKWE D3D8。Game所界引擎通道139／141／146／148零写入只保静态边界，不据此赋0／FALSE；R3有限范围未见139／141写也不等现场0。KKWE已交实际值、继承及同帧数据由[R22](R22-KKWE-DELIVERED-EVIDENCE.md)另行限定；请求仅保资源绑定／真实VB-IB／FX历史／lit传输等未覆盖项；21是汇总，work45是0.12代码快照，均不替代当前V3源码或运行证明。

前版已验[0.17.1／R17 A-1](ACCEPTANCE-0.17.1.md)：已封规则结合维修前V3源审支持的地表tag分档与分组修复，CPU／race各8主16子、120×64单scene单copy Vulkan五点和HTTP单stamp＋Undo两新帧通过。沿用现有端点／队列，完整289×7及4096 WPM与事前投影匹配，PNG直接bytes及匹配flight／Present通过，Save0；不新增API、保存矩阵或GUI编辑。动态用户数据缺口仍限制对应原机像素结论，不是所有后续实现的统一阻塞条件。

**原软件一手事实与原机取证由用户取得。** 代理只消费用户交付证据及既有已封事实做V3实现、修复与集中验收，缺证时提出[具体数据请求](NATIVE-EVIDENCE-REQUEST-R17.md)，不自行重新取证或制造相关预检工具。[原证／隔离／自建D3D8／driver预检已取消](../tmp/r17-20261026/root-coordination/session-r0/user-cancellation-r0.json)，旧tmp/bin计划和部分源码保留，不作当前待办。R16／0.17.0及总产品目标保留，不把证据分工调整写成整个目标暂停或完成。

前版[0.17.0／R16](ACCEPTANCE-0.17.0.md)协议沿用，以下R16结果与来源是前版形成时事实，本批未重跑其集合。REST／MCP同队列，无新增tick／seed／flags／路径授信或RIBB写动作。Effects.Ribbon是有界逻辑Digest／ClockDigest／Runtime／Owned，Render.Ribbon为准备计数；完成与PNG的RibbonSampleHash／ribbonSampleHash必须来自匹配flight，不以最新CPU摘要替代。ReadPlayback返回含Ribbon模型最近接纳的controller小值，visual来源与presented sample另域。

根[原五包类型](../tmp/r16-resume-20261026/root-coordination/typecheck-session-r1/summary.json)和[补充两包类型](../tmp/r16-resume-20261026/root-coordination/material-types-session-r1/summary.json)通过；补充两包是原集合的受影响子集。[CPU／race最终归并](../tmp/r16-resume-20261026/root-coordination/session-r1/cpu-race-final-union-r1.json)各100主／140子全部最新pass、0skip、无DATA RACE，来源保持；按主Run重置旧子项后分批归并，不是重新一次全跑100或整仓测试。100主＝29新／71直接旧，原98加已有R6Cliff和FrozenPacket主，新增主声明0。

[唯一GPU r5](../tmp/r16-resume-20261026/root-coordination/gpu-session-r5/summary.json)ready=true、exit0，1主pass／0fail／0skip、sourcePreserved=true；使用事前[input-freeze-r4](../tmp/r16-resume-20261026/root-coordination/session-r1/input-freeze-r4.json)的46模型／280控点／12组／182 FacingReferences，实际5copy＋N00旧nocapture包提交，G00–G04五图均由根逐张查看。仅两个背景控点XY调整，46源及全部物理槽／面参考保持；50个背景点均经独立闭面排除和至少2.5px边距核对，详见正式报告。

[HTTP主r2](../tmp/r16-resume-20261026/root-coordination/http-main-session-r2/result.json)PID206760完成初始8种profile全Ready／Editable（含R005）、14作者动作、7PNG、memo／CAS／暖恢复／跨Doc和Save1；[同EXE真正新PID冷开r3](../tmp/r16-resume-20261026/root-coordination/http-reopen-session-r3/result.json)PID208248完成最终9条ordinary／7种、1PNG和Save0。8张图均1280×780且根逐张查看；原包和主／冷audit-save均通过。全部自启PID已严格身份受控停止，不冒正常GUI Close／device-loss。

唯一Save逻辑Written为DOO／WPM，独立ByteChanged仅DOO；W3E完整7B恢复且未写，WPM正文原样但逻辑重写，DOO9条、普通字段／特殊尾／512B前缀／其它成员保真。R004已由冻结remove删除，最终冷目录必需7种；旧reopen错误要求8种的失败原件保留，c-http-r3只改两方法按initialProjection／finalProjection取事前必需集，R005仍实际Ready。attributes已写checksum仅消费布局，不声称独立有效性。

[build-session-r2](../tmp/r16-resume-20261026/root-coordination/product-build-session-r2/build-result.json)的已测EXE为20401152B、版本0.17.0，实际来源为`a75852e98c10deb784f0475536c6a8ef17c75738`加构建时已录18项dirty；首实现提交为`6f0da4d2772c2c69b22be20869a9413f49634c84`。[最终生产选源核对](../tmp/r16-resume-20261026/root-coordination/session-r1/final-product-input-review-r1.json)的2103项路径／大小／mtime全未变，不计算文件hash；后续维护提交不能替代实际构建来源。

[父材质补充r2](../tmp/r16-resume-20261026/root-coordination/session-r1/material1-freeze-r2.json)只准普通CModel的rawRenderMode0／1，保原word、layer／GEOA／KMTF／KGAO，不加白化／Unshaded／Blend／排序分支；0x2及组合0x3仍typed拒绝。原102加两份授权直接旧测试共104必需路径＝A26／B29／C49，B4条件未启用；不扩其它factory、父材质位或TerrainSource专用静态消费者。

[c-process](../tmp/r16-resume-20261026/c-process/README.md)核真实创建FILETIME／镜像路径／系统及服务session和EXE大小／mtime，所有自启PID含192340／206760／203460／208248均受控停止；不冒正常GUI Close。PNG与服务冻结正文及重复读取直接bytes核对，不以协议sha作文件守卫。

[c-http-r3](../tmp/r16-resume-20261026/c-http-r3/README.md)仅readonly_protocol／run两方法调整；main按事前initialProjection要求8种，reopen按finalProjection的9条ordinary去重7种。各项唯一Ready／Editable／零Unsupported、来源与完整序列可读，无SEQS合法；category-C独立核已有静态资格。R004作者已删除，R005仍必需，不能从got筛期望。A schema2／metadata-bytes-structure-r2保原包／源／投影原字节，attributes已写CRC／MD5仅布局消费。

[A峰值说明](../tmp/r16-20261026/a-frozen-peak-repair-r1/repair-notes-r0.md)中QuoteUpdate按最大pose次数0／1／至少2，预扣同时存活header／pose正文1／0、2／1、2／2，另含旧publication与原512B裕量；checked运算及owned预算合同已随相关CPU／race核对，不冒heap／driver峰值。

前版协议与保存来源保[0.16报告](ACCEPTANCE-0.16.0.md)；历次失败和[停工交接](HANDOFF-2026-10-26-R16.md)保持原件。原生事实、V3兼容裁决、合同、实际GPU／窗口图像和独立保存审计分层。

完整War3真实渲染1:1与KKWE真实编辑总目标仍未完成。零售逐帧1:1、未覆盖场景／factory的实际输入与lit FX最终灯域、其它父材质位／factory、PREM／附件／局部灯／完整环境天气／实时昼夜、外层visibility／cache、普通B桥top、special全表偏移所属完整父流程、Go heap／driver峰值与正常Close仍未闭合。已交KKWE样本状态与图像不再笼统列缺证；地形编辑及验收继续HTTP／MCP，不恢复已取消的新GUI编辑要求。

## 连接与身份

观察服务只监听 `127.0.0.1` 随机端口，协议标识为 `terrain-studio-kaiju-v3-observe/1`。独立 `tmp/` 会话连接文件包含 PID、进程创建 FILETIME/UTC、随机 session 和 Bearer；令牌不写日志、截图或 HTTP 回执，不共享 V2 连接槽。启动和限额定义见 [server.go](../internal/observe/server.go)、[types.go](../internal/observe/types.go)。

作者命令携 `ID`、`DocID`、`ExpectedRevision`、`Action` 及对应正文，经唯一 app worker 执行。Open 创建新 Doc；编辑、历史、保存与恢复双核文档和版本。State 的作者事实不等于 renderer 已完成，202 只表示异步 Job 已接纳。

## 当前入口

| 入口 | 用途 |
|---|---|
| GET `/v1/version`、`/v1/state` | 版本/进程能力、加载、作者、运行、资源与呈现状态；State 包在 `state` 字段 |
| GET `/v1/profiles`、`/v1/placements` | 有界已载资源目录与对象查询 |
| GET `/v1/terrain`、`/v1/pathing` | 同 Doc/revision 的有界矩形完整 7B 点或 pathing 正文 |
| GET `/v1/terrain-choices` | `ramp_entries`/`ramp_materials` 小页，绑定当前完整作者表和真实可达来源 |
| GET `/v1/units`、`/v1/regions`、`/v1/cameras`、`/v1/object-catalog` | 同 Doc/revision 分页的单位／物品、区域、地图镜头与对象类型目录 |
| POST `/v1/commands`；GET `/v1/jobs/{id}` | open、edit、special.edit、region.edit、camera.edit、unit.edit、terrain.palette、terrain.global、shadow.bake、map.resize、map.bounds、profile.prepare、model.import、brush.begin/stamp/end、brush.stroke、undo、redo、save、recover、playback、terrain.view、weather 及各 Job 终态 |
| POST `/v1/camera` | 实际相机代；没有原子相机 CAS 承诺 |
| GET `/v1/playback`、`/v1/model-sequences` | 有界运行体/动作查询 |
| POST `/v1/captures`；GET/DELETE `/v1/captures/{id}` | 显式截图请求、结果与释放 |
| GET/POST `/v1/captures/{id}/png` | PNG 读取/落盘，结果绑定完整新帧身份 |
| `/mcp` | Streamable HTTP MCP，协议版本 `2025-11-25` |

当前MCP有十七个工具：`v3_state`、`v3_command`、`v3_job`、`v3_terrain_read`、`v3_terrain_choices`、`v3_cliff_choices`、`v3_special_read`、`v3_special_choices`、`v3_object_catalog`、`v3_units`、`v3_regions`、`v3_cameras`、`v3_placements`、`v3_profiles`、`v3_pathing`、`v3_camera`、`v3_capture`。`v3_placements`／`v3_profiles`／`v3_pathing`与对应GET路由同参数同返回；`v3_camera`等同POST `/v1/camera`，只改视口、不碰W3C地图镜头，不接受Revision字段；`v3_capture`等当前作者／相机／环境／运行态之后的新帧（刚移视口时在20s内重试登记），返回image/png（base64，alpha置255）加一行摘要，structuredContent为PNG回执加sourceWidth／sourceHeight；按比例缩入maxWidth×maxHeight（16..4096，默认1024，不放大），超出单次2MiB回复再按面积缩小，所以拿不到1280×780原尺寸图；与`/v1/captures`共用登记、限额与每会话4096个ID，取完即释放，编码槽满时排队而不返回429。R15八工具已经真实P00核发现与双读。声明和REST命令共用严格解码，见[mcp.go](../internal/observe/mcp.go)、[routes.go](../internal/observe/routes.go)。当前没有独立REST cliff-choices路由，不能从MCP名称推造端点。

已验BrushTool为raise/lower/plateau/smooth/noise/texture/blight/cliff/ramp/deep/shallow；noise无强度/seed，deep/shallow只接受Water{CliffID}四数值字节，Size/Shape/RulesID复用。R15以special.edit提供有序Steps，不混普通Edit/Brush，完整受支持HTTP/MCP/保存冷开已过。任意水位/WaterID无入口，协议不接受客户端上传rules、MaterialGrant或内部资源资格；本地模型文件由下述model.import读取和准备。既有Size1..8、circle/square、cliff0..4及Ramp严格正文保持。

### 导入模型并创建装饰物

向POST `/v1/commands`提交以下正文，或通过MCP `v3_command`传同一对象。`DocID`和`ExpectedRevision`取当前文档；命令ID由调用方生成。

```json
{
  "ID": "import-kuriboh-1",
  "Action": "model.import",
  "DocID": "当前DocID",
  "ExpectedRevision": 1,
  "ModelImport": {
    "SourcePath": "F:/未整理/_war3/model/次元/游戏王-卡密/kuriboh_compressed.mdx",
    "Kind": "doodad",
    "Name": "栗子球装饰物"
  }
}
```

等Job完成后，读取`Job.ModelImport.TypeID`。以下假设实际返回`[68,48,48,48]`；调用时须使用自己的返回值和新Revision，再用原普通对象编辑入口放置：

```json
{
  "ID": "place-kuriboh-1",
  "Action": "edit",
  "DocID": "当前DocID",
  "ExpectedRevision": 2,
  "Edit": {
    "Add": [{
      "TypeID": [68, 48, 48, 48],
      "Position": [-1400, 1100],
      "Angle": 0,
      "Scale": [1, 1, 1]
    }]
  }
}
```

`SourcePath`支持本机MDX／MDL，默认以模型目录查找实际贴图及可视子模型依赖，也可用`DependencyRoot`指定包根目录。包内缺失时才查询当前地图／客户端；缺依赖时明确报错，不把整个目录装包。原模型和依赖文件保持只读。

对地图／客户端已有模型，把`SourcePath`换成`ModelPath`，值为实际资源路径，也可直接使用上次`Job.ModelImport.ModelPath`；不要同时传二者，`DependencyRoot`仅用于外部文件。可选`BaseTypeID`为同类模板的四字节ID。`Kind`默认`doodad`，也可显式`destructible`，不接受`unit`／`item`；模型外形像人物也按所选非单位类型生成。

导入会创建物编、资源及`war3map.imp`，共用一条作者历史；引用已有`ModelPath`只新增物编。放置是第二条历史，写普通`war3map.doo`。Undo按LIFO先撤销放置再撤销导入，Redo使用已冻结资源，不依赖外部源仍在磁盘；保存用原`save`命令。新类型默认无路径阻挡和模型影子；显式模板可继承其静态属性。本入口不提供原始资源资格上传或GUI导入对话框。

## 仍有效的R15协议与保存裁决（受支持闭环已验）

原证、确切字段及owner见[正式计划](R15-SPECIAL-AUTHOR-PLAN.md)、[A API r1](../tmp/r15-20261026/a-interface-r1/api-r1.md)、[C运行合同](../tmp/r15-20261026/c-audit-r1/runtime-api-contract-r1.md)。`special.edit`的Special载1..256个有序Steps，每步恰一个Place/Remove/Reset，FourCC恰4数值bytes，World恰2有限数；完整presence/重复字段/未知字段严格校验。C按原序进唯一worker，A按现CAS/memo优先级执行；无公网grant/路径/seed/raw+4，旧普通Edit/Brush不混装。

Place走真实热准入，拒绝/None未append是Noop、不flip；Reset为delete+hot1 place的V3原子组合，显式TargetTypeID/World，目标失败整笔回滚。公有Handle只指当前origin首runtime，非首明确拒绝；内部冲突/层清退/历史仍origin首匹配+swap-last。普通B类桥与特殊尾分域，无普通Angle/Scale/Z；不从模型名猜方向，不新增SurfaceQuery或GUI编辑验收。

固定资源集为旧冷实际所需与全部可作者C候选并集；热category/C登记不反加冷尾，unused坏候选typed不可用而不破坏合法旧图。纯cold admission探测不写coverage/不产Definition/不I/O/CRT，最终同一不可变输入独立复核后唯一CompileCold。真实Native ramp mask0x02、coverage mask0x08与dirty WORD0x8000分开；空cold无真实clear不造Known0，后继Build才按原序建退水/shore/PRE2，不能每Step抢构造。

首次真正特殊结构接纳后sticky canonical写5F39E0当前runtime序/count/type/+4/XY，inactive不写回；未触结构仍保原尾。latch不Undo，失败/CAS/prepare/memo不flip；Doc effectiveTailKey与savedTailKey决定特殊Dirty，Save成功才推进saved/SavedRevision。Definition.AuthorKey和B SpecialAuthorKey仅runtime canonical SHA，PreserveRaw时Doc有效尾仍原tail，三键不得混名；纯规范化可持久变版而B键未变。该V3裁决已由[完整独立审计](../tmp/r15-20261026/root-coordination/audit-save-main-r4/audit-r0.json)和新PID核对。

GET `/v1/special`、`/v1/special/choices`与MCP `v3_special_read`、`v3_special_choices`已接入并通过直接CPU/race及真实P00；分页显式绑docId/expectedRevision/expectedTerrainOrder/offset/limit。旧Snapshot.Special保冷事实，当前列表与冷来源不混。普通桥top另域；Center导入／非对齐映射已在，special全表偏移完整父流程仍未知，见[R22](R22-KKWE-DELIVERED-EVIDENCE.md)。

只对外`/v1/state`和MCP `v3_state`经optional `StateForRead()`捕获最近8个不同真实Doc/revision/order小值头；内部/GUI `State()`纯读，不挤占窗口。ExpectedOrder仍显式：过去正Order必须确实发出且当前revision、RequiredAuthorOrder、runtime/U/canonical、Native.AuthorKey、coverage和Persistence仍等价，返回捕获Info及`ReadFrozen=true`，不冒当前normal根；0仅实时0、未来/未发/驱逐头拒绝。同revision真实Noop作者也使旧头失效，memo没有新作者事件。正常M/Tick/LastUse继续，不加endpoint/epoch、不借RenderOrder、不pin大根。

### R15独立Redo参考纠错

[原序Redo原窗](../tmp/r15-20261026/a-readonly-redo-r0/facts-r0.md)，SHA256 `9b94f38159900ea802d1fbb8b97e367283232c326923a985bcd9d8b025fda909`，证明父group为AddN→PointChild→DeleteA→DeleteB，Undo逆、Redo正，608240重加hot0且删除只按origin首匹配。因此Place[C,N]→Undo[C,A,B]→Redo[C,B]。YCx2多覆盖pathing x24..27/y16..23的32格：无special为64，B透明足迹覆盖后为0。旧r2助手错误参考和失败保留；r3在真实HTTP-r4严格核独立RedoPlace完整7B/WPM/runtime/整尾，再显式Place N2回[C,N2]继续跨TypeID Reset及全部后续，现已通过，不改产品迎合旧gold。

## 命令与完成语义

R13 Open可省略`EditorProfileID`采用`kkwe-water-limits-on`，或显式选on/off。原图湖床低于135下限（如不死武夫全湖-128、下限-64）时，开135的任一水／岸格高度笔画会把整片湖床抬到下限（一笔约10万点、10–20s），这类图宜以`kkwe-water-limits-off`打开；非Open出现该字段（含空/null）拒绝，未知ID不进入作者队列。State只读ID/值/来源，Brush不上传Enforce bool。raw `edit.Height`继续限制干陆/完整局部halo，五原height笔刷才进入135水约束；memo/CAS/Noop仍先由Document处理。

`Camera.FOV`沿既有接口使用弧度；独立fixture的48度声明由[r3助手](../tmp/r13-20261025/c-http-acceptance-r3/README.md)在请求处转换，旧冻结输入不改。scheduled历史维护计划不能仅按`Kind=Topology`判成cliff；本次修复以Document封存的原始`HistorySource`和真实7B资格分类，仅HeightMaterial来源获既有水高度消费者资格，RawHeight/Topology/Ramp/Unknown不获该例外。完整资源与实际所需岸浪族仍须准备，历史不重算作者。

commands/captures POST精确为202，PNG POST落盘为201，DELETE capture为204，成功GET为200。R13助手保持这些路由状态码，不接受任意2xx。

- `CommandID` 由 app 的 `ID` 传入作者 Meta；最近1024成功/Noop命令先做幂等 memo 再 CAS。同 ID 同请求可返回 Replayed，有限 delta 为空，不重投 renderer；同 ID 不同请求冲突。外部不能因旧 ExpectedRevision 一律提前否决合法 memo。
- Begin 仅固定手势；Stamp 携 StrokeID 与连续 Sequence，即时发布有限变化；一手势一个外层历史，取消结束但保已提交可 Undo。这是 V3 策略，不冒 KKWE 外层 Ctrl+Z 树已完整实测。
- 入口格式/未知或重复字段/非法分支同步拒绝；未来或旧 CAS 等执行态冲突可能先返回202，再由原 Job failed 表达。调用方须读取终态，不能把同步 HTTP 状态当全部作者结果。
- Noop、纯作者表变化、作者变化与仅 Maintenance 分别表达；作者 revision、运行 Order、Scope/Coverage 和呈现身份不能混用。合法 append 可只改表而无点历史；Undo 不自动收缩 sticky palette。
- 作者已提交而 Apply/绘制失败时保作者及错误；旧图不标新 revision。未独立呈现的中间目标可为 superseded，不伪造成功帧。恢复不重发作者命令。
- Save 在后台执行，活动手势/忙状态明确拒绝；失败不标 saved。实际写集来自 SaveReceipt，离线字节相等不能反推运行时逻辑未写入。

## 帧与运行态

有效呈现必须核 DocID、作者 revision、Scene/Token/View/ViewEpoch、CameraRevision、EnvironmentRevision、SimulationRevision/SampleSerial，以及匹配的真实 completion＋present。模型、水、崖坡、荒芜和地形派生摘要分别绑定实际采样；冷 Prepared 来源摘要不代替热 Applied 内容。

R13新增实际完成包`PRE2SampleHash`，PNG JSON的`pre2SampleHash`与`X-V3-PRE2-Sample-Hash`必须匹配同一Receipt。State的Effects/SystemDigest是逻辑系统身份，不能冒完成图；动态Undo/Redo和冷开核拓扑、合法phase与新票据，不要求历史PNG字节或随机世代相同。

固定VIEW法线经相机正交转置到Unit light域是V3光照桥。[已封Game D3D9端点](R17-EXISTING-EVIDENCE-INTAKE.md)的PRE2提交normal为常量+Z，RIBB缺normal时交错默认+Z，不能将VIEW称原生提交协议；KKWE常量normal生产和有限样本已收到，但其最终WORLD／VIEW／Light联合域仍须可区分lit样本，不能从+Z直接裁同构或新bug；已交状态／灯／矩阵不再重复索取。合法零时长段保NaN sample/quad/hash后由shader安全裁非有限primitive；RuntimeSourceKey缓存归一与最后Doc资源owner释放也属明确V3策略，原缓存Doc卸载精确门仍未闭。这些均不由当前GPU通过推出原D3D逐像素等效。

场景暂停冻模型和水；模型倍率/seek不重置水相位。作者、运行时钟、显示环境、相机和 viewport 分开识别。最小化/恢复/resize保原作者与作业，不把旧相机、旧尺寸或旧 sample 图标为新结果。

Job/Receipt 的 UTC 时刻用于定位，不是公开单调 duration。端到端耗时可由外部 Stopwatch 测量，须说明 HTTP/轮询和 PNG 范围；inclusive CPU 项与独立 GPU 时间不相加。故障分类见 [frame_errors.go](../internal/app/frame_errors.go)，真实新帧可解除当前已恢复提示，原始 renderer 历史记录保持。

## R14同体作者与运行边界

0.15由原三缓存和水→ensure→扩展plateau→cliff形成单外层revision、连续TerrainOrder span；受信Origin和HistorySource授实际水字/旗写位，readonly WaterInfo不授写。首笔真实Noop如有运行事件仍带Plan/Order与新帧目标；CommandID memo保持Replayed空delta/Terrain=nil，不再推进序号、CRT或ensure。

WaterResources是潜在资源，Water只表示Created；干图预冷不构造实例/不抽CRT，首ensure激活，暖Undo全干保持类型/phase。Cliff完整N首匹配、真miss append及低4投影保留，头采用明确V3 sticky-prefix；未知原外层头Undo不冒等效。NativePointView保28B/known/source/packed身份，原盘保护不授运行未知，实际Before/派生/保存所需未知明确拒绝，不按点数一刀切拒整图。冷normal0与真实维护normal1为不同完整Native根，旧CP不回填最新normal。

[真实dispatcher窄证](../tmp/r14-20261025/c-native-facts/shore-dispatch-r0.md)限定Build/Water/Shore触发岸浪，Height无伪调用；三作者内部不建shore。只读ShoreMaintenance最多256小值，含Order/ActionOrdinal/Kind/Chunk/Created/Cells及截断标志，仅真实逻辑接纳后发布，不提供seed或可写控制。独立首笔候选和第二笔完整7B分别在提交前冻结；第二笔共享流以实际维护输入推算，不冒独立整调度oracle。

[独立工具r3](../tmp/r14-20261025/c-acceptance-fixture-r3/README.md)、[main/off助手r3](../tmp/r14-20261025/c-http-acceptance-r3/README.md)及[冷开助手r4](../tmp/r14-20261025/c-http-acceptance-r4/README.md)共同闭合R14。r0的CLgr前提失败、r1未知尾P00拒绝、r2真实Upper/PN缺陷和r3冷开助手wx重名均保原件。r2首Lower作者8已Apply，失败在后续维护；r3冷开亦已真实Open而未完成当时验收。修原语义和助手命名后集中复验通过，C桥接严门保持。

[50A3B0来源及失败分层](../tmp/r14-20261025/c-repair-r5/display-getter-facts-r0.md)明确Upper已知空/首byte`_`递归Ground；Ground同空返回零，只有字面NOTH是Nothing，零ID55EDC0返回−1且不append/取纹理。资源与独立期望均保Raw/Effective/回退字段，修正旧`_`等同NOTH的错误；不改B真实F消费。新r3仍按原Primary预推两头/全部7B及81词，保512B MPQ前缀与其它成员，不用got补期望。动态启动窗/候选/作者/审计均tmp，静态地图/oracle/模型及PNG/SaveAs为新bin；未知W3E布局未获编辑支持。

## 有界预算

请求1MiB、JSON2MiB、并发8、连接32、分页256；Add/Remove/Update各128，HeightEdits64，地形点/Pathing格各4096。播放列表另有自己的页/对象限额，准确值以 [Limits](../internal/observe/types.go) 为准。

renderer capture最多4 pending/8保留/会话4096 ID；观察 capture最多8、单图32MiB/总像素128MiB、PNG40MiB、编码并发2。PNG只写 `bin/` 新路径，终态释放上游像素，DELETE释放服务正文；超限明确拒绝。作者完整事务不因公开小delta上限被截断，响应超过256项以 DeltaTruncated表达。

## 历史R14验收来源

R14有效72唯一主＝26新＋46直接旧；CPU/race本轮各64主/98子通过、0 skip，沿8个未变纯核原记录，不冒最终72主整体重跑或全仓验证。[唯一Vulkan](../tmp/verification/r14-water-gpu-r1/summary.json)为5copy＋1实际旧无图包/3内部控点，五张受控恒色图根已看；真实客户端main5＋冷开1＋off2共8图另由根查看。

main与独立off各有两次事前随机冻结，15Lower的raw地高解码值分别−64/−97.5（不含cliff层/水型偏移），完整7B不mask。Save恰1，逻辑WrittenMembers与独立ByteChangedMembers均W3E/WPM；[独立审计](../tmp/r14-20261025/independent-save-r3/audit.json)核完整两头/289×7B/4096格、512B前缀和其它成员。[0.15报告](ACCEPTANCE-0.15.0.md)绑定实际EXE与2064编译选源、685产品指纹和159旧原件保护，不用第二提交未来hash替代构建来源。

成功main/off/cold为PID202896/175556/185032；cold创建FILETIME为134374271184923705，与失败尝试虽数值PID相同，创建时间/session不同。所有测试进程按完整身份受控Stop，不列正常GUI关闭/析构或掉卡验收；冷phase/拓扑不要求暖PNG字节相同，实际看图和新帧票据分开。

证据分为原生源码/字节、独立离线参考、产品 CPU/race、真实 GPU、HTTP/MCP 作者/新帧/PNG、保存逻辑写集、独立字节审计和同 EXE 新 PID 冷开。任何一层都不替代其余层；原生整帧等效还需要匹配目标二进制/后端/资源/输入的真实对照。

前版历史误拒、fixture39点前提及Noise等身份/写集差异保原始来源，见[0.14报告](ACCEPTANCE-0.14.0.md)、[0.13报告](ACCEPTANCE-0.13.0.md)与[阶段索引](CONSTRUCTION-PLAN.md)。对应维护不追改历史失败，旧“当前待验”不嵌套为现状；前版C-1形成时验收见[0.17.2报告](ACCEPTANCE-0.17.2.md)，R21形成时结果见[0.17.3报告](ACCEPTANCE-0.17.3.md)。


R15实施细化：每Place单独保原登记层级和+B清理；纯special无即时5804E0/WPM/FX调用。结构接纳时物化新Definition/最终Native当前selector并置PathingTouched属于V3缓存/保存策略，后继实际8000 Build仍按原序。ramp前向只清，受信原28B历史由AllowsRampChange逐点允许恢复，不能借History放shadow/水。当前[独立工具r3](../tmp/r15-20261026/c-acceptance-fixture-r3/README.md)与[HTTP助手r3](../tmp/r15-20261026/c-http-acceptance-r3/README.md)已由根类型/生成/冻结并执行通过；其README形成时“尚未运行”不作为现验收状态，实际结果见[最终汇总](../tmp/r15-20261026/root-coordination/acceptance-r4-final/summary.json)。
