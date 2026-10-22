# V3 0.1.0首期验收记录

日期：2026-10-22。**0.1.0基础阶段验收已在r4因研究转向中止。**相关CPU/race、真实Vulkan及部分GUI已取得证据；真实快捷键、SaveAs独立审计及新PID重开未完成，不将基础阶段称为完整V3交付。用户新目标及R1路线见[施工计划](CONSTRUCTION-PLAN.md)，不同来源结果不冒最终同HEAD全套重跑。

## 来源与当前候选

| 项目 | 身份 |
|---|---|
| 产品源 | `3186c260a97d7787a43c3a5717aed4071420ca3e`，含宿主及快捷键边沿修复；后续维护提交不是构建来源 |
| Kaiju / libs | `7f68f14cca44633ca5b85c2193262bd2bedddab8` / `14ec049b64064ce7a2abd4679acbd2b5b00ba3ae` |
| production-r4中止候选 | [EXE](../bin/0.1.0/3186c260a97d7787a43c3a5717aed4071420ca3e/foundation-production-r4/terrain-studio-kaiju-v3-0.1.0.exe)，14,873,088B，SHA256 `947d8b80b2d28baffb0d003a3a2bf3aab830c9c564ee3d4708df332b405a8456` |
| 版本与构建保护 | CLI及PE File/Product 0.1.0；[回执](../tmp/build/foundation-production-r4/build-result.json)记录主包、runtime、host资产及源码输入前后保持 |
| 唯一真实地图 | 西方世界的劫难7 1.7.6，232,905,738B，SHA256 `62aa60a66f802d79567d9600913f75ee75a12af90f7e728340c426515404bfee`；[原图保护](../tmp/foundation-20261022/input-before.json)，原图只读 |

独立V3数据链为常驻editdoc→有限ChangeSet→持久renderer，不经过V2 service/mapdoc/terrain.Loader/nativerender。原配置、旧产物和研究输入不因本轮清理或覆盖。构建与GUI文件写bin，日志及诊断写tmp；工具从PATH/配置发现。

## 相关测试与独立修复

数量按各轮原始回执列出，有重复合同，不相加为唯一覆盖总量。CPU/race只跑改动及直接依赖，未跑旧整仓、完整FW suite、普通FPS/ABBA、多图或多开矩阵。

| 检查点与源码 | 实际结果 | 证据 |
|---|---|---|
| 首轮七包，0a6746e / FWb1b31c8 | CPU、race各41主6子pass；1个GPU条件skip，7包pass，source保持 | [CPU](../tmp/verification/foundation-cpu-r0/summary.json)、[race](../tmp/verification/foundation-race-r0/summary.json) |
| FW pinning，7f68f14；主35e5a98 | CPU、race各3主19子pass、0 skip；mock合同 | [CPU](../tmp/verification/framework-pinning-cpu-r0/summary.json)、[race](../tmp/verification/framework-pinning-race-r0/summary.json) |
| 普通纹理绑定，d7931ba | CPU、race各12主2子pass；1个GPU条件skip | [CPU](../tmp/verification/render-samplers-cpu-r0/summary.json)、[race](../tmp/verification/render-samplers-race-r0/summary.json) |
| 真实Vulkan，d7931ba / FW7f68f14 | 1主pass、0 skip，实际执行persistent edits/faces/completion测试 | [GPU r2](../tmp/verification/foundation-gpu-r2/summary.json) |
| BLP导入，9ea0ebd | CPU、race各3主7子pass、0 skip | [CPU](../tmp/verification/blp-tail-cpu-r0/summary.json)、[race](../tmp/verification/blp-tail-race-r0/summary.json) |
| 地面表，6049b14 | CPU、race各4主6子pass、0 skip | [CPU](../tmp/verification/terrain-palette-cpu-r0/summary.json)、[race](../tmp/verification/terrain-palette-race-r0/summary.json) |
| 宿主状态/选择器，354ec1b | CPU、race各5主13子pass、0 skip | [CPU](../tmp/verification/native-ui-cpu-r0/summary.json)、[race](../tmp/verification/native-ui-race-r0/summary.json) |
| 快捷键边沿，3186c26 | CPU、race各3主4子pass、0 skip；真实Ctrl+Z尚未验成 | [CPU](../tmp/verification/shortcuts-cpu-r0/summary.json)、[race](../tmp/verification/shortcuts-race-r0/summary.json) |

未变域按相应来源沿用。实际GPU r2不证明真实地图资源兼容，后来的BLP/palette失败也不改写其控例通过事实；宿主CPU/race不代替选择器真实可见和GUI操作。

### 保留的失败与修复边界

1. [GPU r0](../tmp/verification/foundation-gpu-r0/summary.json)：普通CreateDevice触发cgo嵌套Go指针未pin，1主fail、0 skip，未绘制。FW窄修完整固定调用期queues、priority、features、Go名字表和已知单层PNext；没有关闭cgo检查或强求可选descriptor扩展。
2. [GPU r1](../tmp/verification/foundation-gpu-r1/summary.json)：设备和交换链已创建，固定Count4采样表pipeline要求descriptor indexing而失败，仍1主fail、0 skip。V3地面材质改为4个Count1普通绑定，再由r2实际GPU通过。
3. GUI r0：原图覆盖`TerrainArt/Cityscape/City_RoundTiles.blp`含额外1×1尾级，不是已证明客户端自带文件损坏。0..9为512→1有效链，额外尾级须完整解码并验证范围和尺寸后才不重复上传；空洞、半声明、越界和坏正文仍拒。[成员证据](../tmp/foundation-20261022/blp-audit/city-round-tiles-header-r0.json)与[失败状态](../tmp/foundation-20261022/gui-r0/initial-failed-state.json)保留。
4. GUI r1：原W3E完整17项地面表被≤16门误拒。修复保留全部17项，v11点仍取原低4位0..15，未把高位或未用Osmb尾项造作扩展索引。[W3E证据](../tmp/foundation-20261022/terrain-audit/w3e-header-points-r0.json)与[失败状态](../tmp/foundation-20261022/gui-r1/initial-failed-state.json)保留。
5. GUI r2：Open及核心编辑通过，但Vulkan覆盖底部STATIC、owned picker未被FW主HWND消息泵处理，历史非致命帧错误误报当前失败。354ec1b移除无效底条、限频原生标题显示、owner线程有界泵picker并保护输入；仅完整当前成功票据可将非致命帧错降为历史，原始renderer错误与作者失败均保留。[问题证据](../tmp/foundation-20261022/gui-r2/native-ui-issues.json)保留，r3部分真实GUI已通过，快捷键仍失败，详下节。

早期Hidden启动未出现可交互窗口属于验收启动方式，后续真实GUI用正常窗口，未为此改产品。失败原件不覆盖为成功，不宣称全历史零错误。

## Western r2已实测核心主链

来源`6049b143823a6b54a1986b5acbe32f2af7de1e0b`，EXE SHA256 `f02235084474928ac96a5f07c22ad98a239b1f9a5cae954253f575b6faad527d`，PID139900。根通过真实Open对话框打开唯一原图，实际窗口与[近景PNG](../bin/foundation-20261022/acceptance-r2/near-baseline.png)确认普通地表/固定主网格。[汇总](../tmp/foundation-20261022/gui-r2/summary.json)区分通过和失败门，不冒r3当前界面已经验过。

- 初始作者rev1=saved1、clean，481×481格点、17,258条DOO；renderer登记14,400地形块、15,989对象、310模型和301纹理。作者行、资源目录、CPU可见计划及实际GPU执行不是同一计数。
- 预热后3次已实际可见同模型Place→Undo，各到匹配DocID/revision的新成功帧。Place外部单调观察为58.9024 / 58.2705 / 58.3264ms；Undo为60.0916 / 27.5120 / 60.6793ms。暖Place无新增Geometry/Texture/DirtyChunks；这些是目录与计划诊断，不是显存或GPU上传字节。
- 4点高度修改到匹配新帧25.2541ms，只改4 / 14,400地形块，再Undo。最终rev11、dirty=false、对象数回17,258，净0代表PNG与基线同SHA；窗口正常关闭、PID消失、crash日志为空；未取得进程退出码。r2未执行SaveAs。

上述耗时均含HTTP与20ms轮询；PNG在主计时窗口之外，不是纯作者提交、纯GPU或物理输入到光子时间，也不是普通FPS或对KKWE/V2的等速证明。仅3次暖Place与1次高度，不外推所有模型、冷资源或全部地图。

## r3真实GUI与r4中止终态

r3来源354ec1b，PID137060。[汇总](../tmp/foundation-20261022/gui-r3/summary.json)已实际登记：标题可见且历史非致命帧错不再冒当前失败；近景拖拽/滚轮；选择器文字、筛选、坐标双击/关闭、选择未改作者及输入不穿透；鼠标摆放、菜单Undo、第二次新位置Height点击和净0 PNG恢复。不能由此记成所有输入均成功：

- 首次Ctrl+Z没有新作业，[gui-first-undo](../tmp/foundation-20261022/gui-r3/gui-first-undo.json)保存旧edit job，不是快捷键成功；随后3186c26修复同轮Ctrl按放识别，只有直接HID CPU/race通过。
- 首次高度点击未产生新作业；只用[confirmed](../tmp/foundation-20261022/gui-r3/gui-height-confirmed.json)的新edit rev4及对应capture记真实Height通过。首次全图短拖动和筛选type_text失焦也保原观察，不以之后成功覆盖。
- r1/r2/r3窗口正常关闭、PID消失、crash日志为空；未保可查询进程句柄，未取得进程退出码，不写exit0。

r4来源3186c26，PID141972，已用实际候选取得预热木箱Add到rev2的新帧。用户要求转入研究整合后停止验收，[中止记录](../tmp/foundation-20261022/gui-r4/research-steering-checkpoint.json)明确未完成快捷键、未SaveAs。

[cleanup-before-close](../tmp/foundation-20261022/gui-r4/cleanup-before-close.json)记录Undo回作者rev3、dirty=false、count17,258。最小化早期曾停author_committed/Applied3并报drawable与视口不符；后来清理终态Job=completed，取得rev3/token58147、1280×780的completion＋presented票据，raw错误仍留。这个清理票据真实存在，但不是快捷键、功能验收或完整最小化恢复通过。新批将统一处理宿主生命周期，不在此继续碎片测试。

r4 [exitwatch](../tmp/foundation-20261022/gui-r4/exit.json)确证exitCode=0、crashBytes=0；仅此进程可写exit0，不追认早期进程退出码。此次未保存原图。SaveAs独立成员/前缀审计和新PID首开尚未执行，随以后审定完整批次的集中门完成；不因工具已准备或CPU合同通过而关闭这些门。

## 0.1阶段范围与长期未完成项

首期为W3E普通地表＋DOO普通装饰物/可破坏物固定Stand主网格、局部高度、已载模型摆放及历史。固定0.65环境＋0.35方向光不等于原生DNC；雾、阴影、荒芜替换、水、岸浪、专用悬崖几何、动态骨骼、粒子、附件/局部灯等未接入。纯FX/无有效主网格不当已画出，未支持原因与数量保留。这些未实现原生效果继续列入[D-01总路线](RENDER-BEHAVIOR.md)，不能作为性能理由永久省略。未获授权的单位/物品编辑及整游戏UI/脚本模拟不自动扩展。

“已载”先指CPU解析与目录登记；只有实际曾可见才用于本轮暖编辑观察。首开可慢但后台显示状态/错误，不承诺未经测量的冷加载阈值。没有普通FPS、原生全效果一致性、全图像素黄金或全资产兼容结论。
