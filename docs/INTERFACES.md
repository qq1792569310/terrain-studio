# V3首期接口约定

2026-10-22。A/B公开类型及C桥接已落实源码，观察及构建正在收口；本文件记录源码合同，**不代表Go/GPU/GUI已经验收**。类型实现仍归各owner，C不在其目录造兼容类型。

## 依赖方向

```text
GUI / 本地观察
       ↓ 同一有界命令入口
C app ──→ A editdoc（权威作者状态、历史、局部patch）
  │                ↓ 只读视图/变更
  └──── C适配 ───→ B render（持久GPU资源、局部应用、帧结果）
                       ↓
               Kaiju SceneFrameSource / SceneResourceOwner
```

A不导入B或Kaiju；B不导入A/V2 service/mapdoc；C只在边界转换DTO，不复制整份作者文档充当每帧输入。共享低层格式包无GUI/GPU依赖；接口新增必须避免循环导入。

## 通用身份与所有权

- 每个文档有独立`DocID`、单调作者`Revision`、`SavedRevision`和dirty/history状态。作者稳定ID与运行slot/generation分别表达；新进程重开不默认承诺复用运行ID。
- 每个作者命令有`DocID`、`CommandID`与`ExpectedRevision`；open独立选择新文档，不要求旧DocID。执行时双核身份，避免切图后相同revision误用旧命令。
- 局部变更以`BaseRevision/Revision`表达影响高度点/区域及对象增删。A先幂等memo再CAS，C不能因合法重试的旧ExpectedRevision提前拒绝。
- 交接只读视图/patch采用明确借用或lease协议：谁持有、何时释放、是否可跨帧必须写在实际签名注释。不能在GPU仍消费旧内容时原地改共享backing。
- `DocID/Revision`由作者侧决定，`Scene/Token/View/ViewEpoch`由renderer决定；相机与viewport代次单独核。Apply接受不等于实际呈现。

## A：editdoc源码接口（89b53fc，尚未运行）

```go
func Open(path string, opts OpenOptions) (*Document, error)
func (d *Document) InitialScene() (SceneSeed, error)
func (d *Document) Apply(meta Meta, edit Edit) (ChangeSet, error)
func (d *Document) Undo(meta Meta) (ChangeSet, error)
func (d *Document) Redo(meta Meta) (ChangeSet, error)
func (d *Document) State() State
func (d *Document) Placement(handle Handle) (Placement, bool)
func (d *Document) QueryPlacements(bounds [4]float32) []Placement
func (d *Document) ReadOriginalMember(name string) ([]byte, error)
func (d *Document) SaveAs(path string) (SaveReceipt, error)
func (d *Document) Close() error
```

| DTO | 已协调字段/含义 |
|---|---|
| OpenOptions | DocumentID、WorkDir、ProtectedPaths、HistoryBytes、ReadCacheBytes、Logf；WorkDir为C提供的项目tmp内私有绝对目录，保护路径含原图/当前游戏归档等 |
| TerrainSeed | Version/MainTileset、Width/Height格点数、CenterX/CenterY、GroundIDs/CliffIDs、行主序7字节Points；InitialScene只在Open/显式冷恢复调用，返回完整自有副本，不进热路 |
| SceneSeed | DocID、Revision、Terrain、Placements |
| State | DocID、Revision/SavedRevision、SourcePath/BaseSHA256、Dirty/CanUndo/CanRedo/Closed/Saving、PlacementCount、TerrainWidth/TerrainHeight、HistoryBytes；保存期间可非阻塞读 |
| SaveReceipt | DocID、Revision、Path、BaseSHA256/OutputSHA256、WrittenMembers |
| Meta/ChangeSet | Meta含CommandID和ExpectedRevision；结果含CommandID、DocID、BaseRevision/Revision、Replayed/Noop及有限Added/Removed/Heights/DirtyChunks；其条目类型按A后续完整字段声明实现 |

行为合同：

- A直接Open原地图、一次解析W3E/DOO并管理原包/未知成员保护及安全SaveAs；C不另维护一套权威归档或序列化正文。C提供ProtectedPaths，并在后台调用Open/SaveAs/Close。
- history/read-cache为0时分别默认64MiB，负数拒绝；历史不足整事务失败，不截断已有历史。读原成员LRU另有256项上限，大成员不缓存。
- CommandID非空且≤128字节，先查最近1024成功/Noop命令memo再CAS。同ID完整同请求返回Replayed元数据，原delta不重发、C不再投B；同ID不同请求冲突，失败不消费ID。窗口外不保证幂等，旧ExpectedRevision仍拒绝旧修改，调用方不复用ID。
- 真实Apply/Undo/Redo令revision加1；Noop不增revision、不进历史、不清redo。空Undo/Redo返回Noop；新实际分支清redo。
- HeightEdit.Rect是格点闭区间[x0,y0,x1,y1]，最大端width-1/height-1；高度只修改W3E v11 ground word低14位raw，范围0..16383、每世界单位4raw。C核完整7B中的低14位Before，合成After时保高2位和其余5字节；越界/非法事务拒绝。GUI笔刷右上端限制到合法格点，不传exclusive宽高。
- Handle为slot＋generation，不等DOO编号/数组ordinal；历史持有期间不复用slot，Undo/Redo恢复同Handle。DOO编号打开时扫描最大非负值后递增，Undo不回退分配器，Redo恢复原编号；原重复/-1与Special尾部原字节保留。缺DOO首次Add才建立经典8/11正文。
- 保存持独立操作锁串行写入/Close，不持State锁做序列化/MPQ I/O。State读缓存/不可变状态并暴露Saving；保存期间Apply/Undo/Redo可直接ErrBusy，不让GUI线程等I/O。查询和原成员读取与保存大锁分离，短数据锁只捕获引用/发布checkpoint。
- ReadOriginalMember返回原包正文自有副本，不是当前编辑正文；只有errors.Is(err,ErrMemberNotFound)才允许C回游戏库。读取/解析失败不冒缺失，不使用坏地图覆盖的客户回退。
- 公开错误至少ErrMemberNotFound、ErrClosed、ErrRevisionConflict、ErrCommandConflict、ErrInvalidEdit、ErrHistoryBudget、ErrUnsupported、ErrBusy。未实现字段编辑/导入/raw成员写入拒绝；PlacementSpec的Flags/Life由C按真实profile预检，ItemTable=-1、空掉落组。

当前精确入口已协调；A条目DTO的完整字段声明由A唯一实现，C不得凭猜测填充Handle/作者行。

## B：render源码接口（03835b7及相机窄修，尚未运行Go/GPU）

已核可复用的FW边界为`Host.SetSceneFrameSource(engine.SceneFrameSource)`；source实现`CaptureSceneFrame(engine.RenderFrame) ([]rendering.SceneFramePacket, error)`。`SceneResourceOwner`提供几何/纹理/管线/bindings/target创建及按真实submission退休的能力；这些不是V3已经实现的封装。

1. Attach在GPU就绪后、owner线程创建renderer。初始SceneData由C一次适配，普通地表与固定Stand网格上传后常驻。
2. Apply只消费局部patch和新增已驻留资产引用；容量/旧flight错误有明确结果，不能默默重标作者revision或只更新计数而不绘新对象。
3. 接收相机/viewport并产生实际帧packet。记录对应目标文档/作者代、scene/token/view代；completion与`SceneFramePresented`两个条件都成功后才产生可作为新revision结果的观察记录。
4. 错误后保留可展示旧画面时标为history/旧revision；保作者状态与失败原因，按合法资源边界重新应用或冷恢复。不倒退已提交token、不重发作者命令。
5. 截图接口绑定实际有效帧，捕获/编码/文件输出与首次呈现主端点分开；关闭在窗口/GPU销毁前完成资源释放与退休监督。

```go
func New(device *rendering.GPUDevice, sceneID uint64) (*Renderer, error)
func (r *Renderer) Open(scene InitialScene) error
func (r *Renderer) Apply(delta ChangeSet) error
func (r *Renderer) SetView(view ViewState) error
func (r *Renderer) RequestCapture(req CaptureRequest) error
func (r *Renderer) CaptureResult(id string) (CaptureResult, bool)
func (r *Renderer) ReleaseCapture(id string)
func (r *Renderer) Status() Status
func (r *Renderer) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error)
func (r *Renderer) CompleteSceneFrame(value rendering.SceneFrameCompletion)
func (r *Renderer) SceneFramePresented(frame engine.RenderFrame, presented bool)
func (r *Renderer) Close() error
```

| DTO | 已协调字段/含义 |
|---|---|
| AssetKey/ObjectID | AssetKey为[32]byte内容身份；ObjectID为Slot/Generation uint32。纹理Key含像素/mip与RepeatU/V，模型Key含Stand烘焙几何/parts/纹理Key，不能只用路径/fourcc |
| TerrainSource | Width/Height uint32格点数、Center [2]float32、Points [][7]byte、GroundTiles []uint32；C从A冷seed一次拥有性复制，B独占点缓存 |
| GroundTexture/TextureAsset | TileID、Texture Key、Columns只4或8且行4；每个ground条目须有映射，缺失报错。TextureAsset含Key、独立RGBA mip Levels和RepeatU/V |
| ModelAsset/ModelPart | Key、rendering.Vertex数组、uint32 Indices、Parts和Unsupported；part含FirstIndex/IndexCount/VertexOffset、Texture、Blend、Alpha/AlphaCutoff、TwoSided/Unlit。C按各part真实CoordID选择UV，固定Stand烘焙，不传骨骼/Effect运行体 |
| BlendMode | Opaque=0、Cutout=1、Alpha=2、Additive=3；其他源模式标Unsupported，不冒支持 |
| Object/InitialScene | Object含完整ID、Asset Key、列主序World [16]float32、Tint [4]float32；InitialScene含DocID/Revision、Terrain、Ground/Textures/Models/Objects及Unsupported |
| HeightPoint/ChangeSet | HeightPoint含Index及Before/After [7]byte；ChangeSet含DocID、BaseRevision/Revision、Height、Upsert、Remove，不带整场景或资产。高度低14位约束与A一致；Revision必须Base+1 |
| ViewState | 独立相机Revision、实际drawable Width/Height、列主序View/Projection及Clear；单主视角，GLSL projection*view*world，C负责Vulkan相机约定 |
| FrameIdentity/Receipt | DocID、Scene/Token/Revision/View/ViewEpoch/CameraRevision；Receipt另含Submission/DeviceEpoch、FlightSlot/Count、Width/Height、CompletedUTC/PresentedUTC。B主View=1，目标更换令ViewEpoch递增 |
| FrameError/Status | Error含Stage/Identity/Submission/Message/RecoverRequired；Stage区分apply/capture/recording/submission/readback/presentation/closed。Status含DocID/Scene/AppliedRevision/LastToken、View、LastPresented、LastError、Unsupported、Closed |
| CaptureRequest/Result | 必填DocID、请求ID≤128且会话唯一、精确作者Revision/CameraRevision；最多4 pending、总保留8结果（含pending预留），会话ID墓碑上限4096。结果含Receipt、尺寸及顶部首行紧密RGBA8；B处理BGRA转换，A观察编码PNG并主动ReleaseCapture |

接线与所有权：GPU-ready owner线程`New→SetView→Open→host.SetSceneFrameSource(r)`；Open只一次，冷恢复换renderer/sceneID。New/Open/Apply/SetView/Close限owner线程；Status/CaptureResult/RequestCapture/ReleaseCapture可并发，返回自有副本。Open成功接管其输入独占slice，C不得再改；Apply返回前复制有限delta，无跨调用借用。Apply先验身份/范围并准备局部Ref再发布，失败不得半发布renderer目录。

坐标为Kaiju X/Y-up/Z＝War3 X/Z/Y。模型顶点/normal换轴后每三角交换i1/i2，World=P×Wwar3×P；普通地表索引021/231。C相机RH lookat后补回right反射、保持up，唯一负责Vulkan投影Y翻转/Z[0,1]；B基准FrontFace=CW，负det World切CCW，单面Back/双面None。公开相机仍War3 XYZ，独立期望为+X投屏右、+Z投屏上；拾取沿同一PV反解。

ResourceStats.GeometryCreated/TextureAssets是目录登记，不等于GPU已上传/预热；Visible/Culled是CPU捕获计划而非GPU执行计数。基础shader仅固定0.65环境＋0.35方向光，尚无War3 DNC/雾/阴影/荒芜替换。普通未完成frameProgress上限64，异常超限明确要求冷恢复。

对象移除核slot＋generation，同slot新代先删除旧对象；同一ChangeSet重复/交叉ID拒绝。Apply未知模型Key明确失败，不把资源冷载藏进暖摆放。高度只更新共享角点/法线halo的局部4×4块；暖对象增删不重登模型资源。Close前C先SetSceneFrameSource(nil)，B监督自己的已录制提交/lease并Destroy，不销毁整个device。

## C：宿主、资源与桥接

- 原生宿主重新实现，不直接复制依赖Service的V2 WindowHost。复用Kaiju同线程窗口before/after/close骨架，GPU创建前提取并显式核验内嵌loader；`--version`不触发GPU/runtime提取。
- NewAssetDatabase只含54个FW启动资源，PrepareRuntime核完整bundle后显式加载实际绝对模块。中文菜单/筛选窗/状态与Open/SaveAs使用Win32系统控件。单EXE离开源码后以安装目录为工作根，不要求go.mod；显式-project须绝对，tmp/bin根及子路径均核实际身份。
- 工作线程执行归档/客户端资源读取与静态解析；owner线程消费有界结果，按加载请求代次接纳或丢弃过期结果。GUI可操作并报告阶段/错误，不在GUI回调里同步整图解析。
- 实际Open/SaveAs调用Windows文件对话框，取消不改文档；相机、工具选择和Undo/Redo按钮可真正操作。工具不在GUI显示认证、API字段或内部资源实现细节。
- C适配A的作者/资源输出为B DTO；原包保护和保存序列化由A负责，C后台调用A.SaveAs并传完整ProtectedPaths，不建立另一份权威保存链。目录、材质与普通MDX静态Stand解析是冷路径，不绕回V2全地图compile。冷加载不设任意对象预算静默丢内容；未支持资产列原因与数量，纯FX/无有效主网格不假装渲染成功。
- 本地观察为有界loopback接口，独立V3连接文件/鉴权和PID创建身份，令牌不进日志/截图/回执；不共享V2配置和连接槽。
- A完成F1后独占observe；Start(app.Observation,Options{ProjectDir,ConnectionDir,Logf})，窗口关闭先Server.Close再Controller.Close。C队列64、作业元数据128、小delta响应最多256项，超过明确DeltaTruncated，不截作者事务。加载generation丢弃过期独立候选；过期recover不关闭仍为当前的作者对象，成功GameDir随候选保存供后续恢复。

## 待实现阶段的合约门

当前类型及适配已有源码；冻结主链后由根集中运行相关合同及真实GUI/保存门。源码完成或shader编译不代替Go/GPU/GUI验证，不用`any`或旧V2整包作隐藏桥接。
