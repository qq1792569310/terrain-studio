# R86e：真实图打不开排查与测试图库扫描

2026-11-01。分支codex/r86e-open-sweep（worktree `tmp/wt/r86-open-budget`），基于MAIN accfe8f（含R85c、R86d、R89d）。实际阶段只见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。

## 1. 结论

- CC3E37FE打不开，是因为原W3E地面表里同一TileID出现两次（`Xdrt`在下标6与12）。`render.newTerrainWithNative`遇到重复TileID时报“重复地面纹理映射”拒图。sceneimport、cliff、editdoc都按原表下标保留，已经接受重复项，只有渲染一处拒绝。改为不拒绝后，CC3E37FE能打开并出帧。
- 扫测试图库156张：修复前20张打不开，修复后剩12张。本轮修了两类，共8张：
  - 地面表重复TileID：4张。
  - 地表图集高不能被4整除：4张。
- 剩下的12张分3类，都没改，见§6。
- 这12张的open作业都没有完成。凡open完成的图都出了帧，没有“打开了但不出帧”的情况。
  - 壳包在打开阶段失败。
  - PRE2与效果工作量两类已提交作者状态，失败发生在模型、水面的完整准备或效果发布。效果工作量那一张的作业一直不结束。

## 2. CC3E37FE的地面表

原图为v11，主tileset为`A`，129×97点，地面表16项。点的byte4低4位是下标。各下标被引用的点数：

| 下标 | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12 | 13 | 14 | 15 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| TileID | Xdtr | Adrt | Ybtl | Adrd | Agrs | Arck | **Xdrt** | Avin | Adrg | Xbtl | Yblm | Yrtl | **Xdrt** | Xblm | Lgrd | Oaby |
| 点数 | 0 | 0 | 194 | 0 | 0 | 2368 | 828 | 6727 | 0 | 420 | 0 | 265 | 0 | 78 | 0 | 1633 |

点数合计12513＝129×97。

测试图库里还有3张图的地面表含重复TileID。4张图里，靠后的重复下标都没有点引用。因此实图上看不出“重复下标各自画该纹理”的效果，定向测试专门让一个点落在靠后的重复下标上。

| 图 | 尺寸 | 表长 | 重复项 | 点数 |
|---|---|---|---|---|
| CC3E37FE | 129×97 | 16 | Xdrt＠6、12 | 828、0 |
| 022C66FE | 353×385 | 14 | Odrt＠11、12 | 11381、0 |
| C21FF6F8 | 353×385 | 14 | Odrt＠11、12 | 11381、0 |
| AFE30211 | 481×481 | 17 | Bdrr＠14、16 | 1620、0 |

- 022C66FE与C21FF6F8的地面表和点数完全相同。
- AFE30211的下标16超出v11低4位能寻址的范围。
- 修复前，这4张图都在open阶段报“准备真实冷影子基线：渲染输入无效：重复地面纹理映射”。HEAD构建的EXE实测确认了这一点。

## 3. 上游准备映射的检查

sceneimport没有“地面表无重复”的假设，不用改：
- `sceneimport/import.go:428-442`按原表下标逐项查Terrain.slk同一行，得到纹理与对象，填`Scene.Ground[index]`。重复下标得到相同项。
- 以下几处都按TileID去重：
  - 寻路规则：`r2_resources.go:135-140`。
  - `GroundChoices`（`r2_resources.go:269-284`）：重复ID标为不可编辑，原因写“同ID仅使用原表首次匹配项”。
  - 崖材质池：`ramp_resources.go:183-193`。
  - 崖全集`GroundIDs`：`cliff_universe.go:690-702`。
- 渲染的拓扑地面池按TileID查（`render/terrain_derived.go:751-790`）。池唯一性检查针对的是去重后的池，与原表重复无关。
- cliff按原表下标保留（`war3/cliff/surface.go:151-153`、`selection.go:564-566`）。新增的运行ground按首个同ID追加（`selection.go:640-649`）。

渲染改法：`byID`按TileID收一份映射，逐项照旧检查列数与纹理登记。`ground`与`runtimeObjects`仍按原表逐下标展开。`Scene.Ground`里的重复项都由Terrain.slk同一行生成，内容相同，所以按TileID收取哪一份都一样，不另加相等检查。

## 4. 地表图集高不能被4整除

扫描中有4张图在open阶段报“地表××尺寸不符合原4行4/8列”。图集都来自图内导入：

| 图 | 拒绝行 | 图集 | 尺寸 | 列 | 同图其它同类行 |
|---|---|---|---|---|---|
| 45F90762 | Bdsd | `TerrainArt\Barrens\Barrens_DesertDark.blp` | 2×2 | 4 | Zbks（`Ruins_SmallBricks.blp` 2×2） |
| 69461368 | Ygsb | `TerrainArt\Cityscape\City_Grass.blp` | 510×255 | 8 | 无 |
| E51B14BA | Ygsb | 同上（与69461368为同图两版，地面表相同） | 510×255 | 8 | 无 |
| D1FE4C13 | Frok | `TerrainArt\LordaeronFall\Lordf_Rock.tga` | 820×410 | 8 | Zbkl、cZc1（`Ruins_LargeBricks.tga` 820×410） |

- 列数只由宽高比定。渲染取格UV的`render/terrain_profile.go:87-92 nativeGroundUV`只用列数和按质量的内缩，不要求每格是整像素。
- `sceneimport/cliff_textures.go:258-259 cliffBuilder.ground`另外要求“高能被4整除”，这条把上表的图集全拒了。原生同样按UV分数取格，所以去掉这一条，只保留“宽×4能被高整除且列数为4或8”。
- `ground()`的调用方都从Terrain.slk行取dir/file：
  - `import.go:434`
  - `cliff_resources.go:463`
  - `cliff_topology.go:156`
  - `cliff_universe.go:711`
  - `ramp_resources.go:154,226`
- 临时探针对156张图逐行检查：Terrain.slk都来自客户端，图集按图内优先、`.tga`先于`.blp`查找。只有上表4张有高不能被4整除的行，其余152张不受这条检查影响。

## 5. 测试图库扫描

方法：产品EXE加临时HTTP驱动脚本（不入库）。
- 对象：`E:\temp\TerrainCopy\testmaps\`下递归全部`.w3x`，共156张。按排序下标的奇偶分给两个并行产品进程。
- 每张图：POST open，等作业结束，再等文档就绪与首帧呈现，记录错误、阶段与耗时。
- 失败后或每20张重启一次产品进程。原图只读。

各轮：
- base：HEAD构建。整库扫描在19张后因太慢中止，其中含022C66FE。另单独实测CC3E37FE、0D736B6F、AFE30211、C21FF6F8，去重后合计实测22张，4张重复TileID图都在内。
- fix1：加重复TileID修复，跑满156张。
- fix2：再加图集修复，即最终源码。只重跑4张图集图与CC3E37FE。

两列的取数：
- “修复前”列：22张取base实测，其余134张取fix1。fix1相对base只是不再拒绝重复TileID，而4张重复图都已在base上实测。
- “最终”列：5张取fix2，其余151张取fix1。§4的探针表明这151张不受图集检查影响。

| 类别 | 修复前 | 最终 | 处理 |
|---|---|---|---|
| 打开并出帧 | 136 | 144 | |
| 地面表重复TileID | 4 | 0 | 本轮修（§2–3） |
| 地表图集高不能被4整除 | 4 | 0 | 本轮修（§4） |
| 加密壳包，原包没有war3map.w3e | 9 | 9 | 列出，§6.1 |
| PRE2完整目录与旧flight同时峰值 | 2 | 2 | 列出，§6.2 |
| 效果新发布工作量超上限，作业挂起 | 1 | 1 | 列出，§6.3 |
| 合计失败 | 20 | 12 | |

修复后8张的打开到首帧耗时：

| 图 | 耗时 | 轮次 |
|---|---|---|
| CC3E37FE | 14.0s | fix2 |
| 022C66FE | 45.6s | fix1 |
| C21FF6F8 | 52.9s | fix1 |
| AFE30211 | 42.9s | fix1 |
| 45F90762 | 17.8s | fix2 |
| 69461368 | 78.7s | fix2 |
| E51B14BA | 148.1s | fix2 |
| D1FE4C13 | 164.7s | fix2 |

144张出帧图的打开到首帧中位数为68.7s。最慢3张为97A1F891 481.7s、A68038B8 361.8s、BA25D819 339.5s。这些耗时是两个产品进程并行时测的，不作性能结论。

## 6. 未修的3类

### 6.1 加密壳包（9张）

图：34F1C4E1、525B1A89、54DE5B5E、6AFE50E2、747EF95E、92453116、A6E9181C、D513F78D、F3F2E6FC。

open阶段报“准备连续工具规则：荒芜规则原W3E：editdoc: 原包没有该成员”。

逐个成员探针的结果：
- 每包只有6–8个无listfile名的匿名成员，没有任何成员以`W3E!`开头。
- 9张都有一个以`KKWE PLUG-IN ENC`开头的成员。
- 其中7张（34F1C4E1、525B1A89、54DE5B5E、747EF95E、A6E9181C、D513F78D、F3F2E6FC）还带8–9MB的PE文件和明文JASS脚本，MPQ头在2048偏移被CAME改写。
- 6AFE50E2、92453116只有6个成员：预览图、几个小数据块和2898字节的KKWE块。没有PE和脚本，也没有CAME头。

判断：这是平台或KKWE插件的加密壳图，地形在运行时由插件解出，包里本来就没有可读的war3map.w3e。按testmaps README，“受保护且核心文件不可读的地图”单列跳过，不当作V3缺陷修。

需要原机证据：单机原生能否直接打开这类图。现在的报错只说“原包没有该成员”，没写出是war3map.w3e。是否改成明确的“受保护地图”提示，由根定。

### 6.2 PRE2完整目录预算（2张）

图：211D8012（270MB）、9632A935（304MB）。

作者状态已提交后，作业失败：“模型/普通水完整准备失败，状态已保留：首期渲染器不支持该输入：PRE2完整目录与旧flight同时峰值”。

拒绝点在`render/pre2_frame.go:80-83`：
- 新帧目录字节`owned=sizeof(pre2Frame)+1024+n×(sizeof(pre2Draw)+1024)=1360+1600n`。
- `held`为上一份modelFrame的PRE2字节加页字节。
- 两者合计须不超过`pre2RenderByteLimit`（64MiB）。

临时诊断EXE（改动已还原）读到的值：

| 图 | n（发射器） | held＝owned | drawModels |
|---|---|---|---|
| 211D8012 | 23641 | 37826960B（≈36.1MiB） | 7960 |
| 9632A935 | 21588 | 34542160B（≈32.9MiB） | 10986 |

- held与owned相等，说明同布局的上一份目录仍在计入。两份合计超过64MiB，n超过约20970的图都过不了这一检查。
- 原生没有对应的共用固定目录池。可选方向：
  - 目录开销从64MiB负载池拆出，按布局单独报价（R86d的做法）。
  - 建新目录前先退旧目录，两份不同时计。
- 64MiB由`pre2_frame.go`、`pre2_material.go`、`pre2_derived.go`、`ribbon_frame.go`共10处比较共用。这是渲染预算的取舍，本轮不改，交根定。

### 6.3 效果新发布工作量（1张）

图：97EFDDCD（334MB）。

native.log：“效果发布 publishEffects 阶段：效果新发布工作量：scalar=144260704 ribbon=3169086 dnc=0 limit=134217728 metadata=117391304 metadataLimit=536870912：PRE2完整候选超过预算”。scalar超出`modelPublishMaxWorkSteps`（`app/ribbon_runtime.go:20`，1<<27）约7.5%。

另有一处作业挂起：
- `app/playback.go:373-377`中publishEffects出错时，只`blockRender`后返回，不让pending作业失败。`finishModelFrame`的错误分支（`playback.go:415-433`）则会让author_committed、state_accepted作业失败。
- R41测试（`app/pre2_visibility_r41_test.go:545-572`）有意保证：零View拒绝不吞pending，也不伪造作业完成。确定性的预算超限也走这条路，作业就停在author_committed。
- 本例open作业排队后7分39秒到达该失败，之后再无作业失败记录，驱动等到1200s超时。

可选方向：
- 上限改按布局报价。
- publishEffects的预算类错误像`finishModelFrame`那样让pending作业失败，暂时性身份错误仍保留pending。

两条都涉及`effect_frame`、`dnc_runtime`、`ribbon_runtime`共用的上限或作业生命周期语义，本轮不改，交根定。

## 7. 改动

产品：
- `internal/render/terrain.go`：`newTerrainWithNative`去掉重复TileID拒图，加中文说明。
- `internal/sceneimport/cliff_textures.go`：`cliffBuilder.ground`去掉“高能被4整除”。列数只按宽高比定：宽大于高为8列，否则4列，不要求宽×4能被高整除（合入10f2f2f，池塘之旅3代0.37的235×256地表）。

测试：
- 新增`internal/render/terrain_ground_dup_r86e_test.go`：
  - 地面表为`Xdrt、Xbtl、Xdrt`，四角依次用下标0、1、2、2。
  - 检查`ground`与`runtimeObjects`按下标对应，`layers`给出`{Xdrt,Xbtl,Xdrt,Xdrt}`、掩码7。
  - 检查实际地表块按下标0、1、2各画一层，下标2取Xdrt。
- 新增`internal/sceneimport/ground_atlas_r86e_test.go`：
  - 256×256、512×256、510×255、2×2按宽高比得4或8列。
  - 4×3、96×64得8列，235×256得4列。

## 8. 验证范围

只跑新测试与直接受影响的旧测试；非race，未跑GPU门。

- render 26项通过：
  - 新测试；
  - Terrain*、R6Terrain*、R2ShadowBitmap*、R2TerrainMaterialPatch*、RendererFrustumAndBounds。
- sceneimport受影响20项中19项通过：
  - 新测试；
  - R6 Cliff*、R7 Blight*、R9 Special*、R10 Topology*、R11 Ramp*、R14 CliffUniverse。
- 唯一失败的是`TestR10SceneImportTopologyOptionalBundlePreservesPreviewAndBudget/目录Export临时正文单独前检`，报“额外Export预算不足仍调用或发布 <nil>”。用`-overlay`换回HEAD的`cliff_textures.go`、去掉新测试后同样失败，与本轮无关。
- 反证：
  - 用`-overlay`换回HEAD的`terrain.go`后，render新测试报“重复TileID的原表被拒绝 渲染输入无效：重复地面纹理映射”。
  - 换回HEAD的`cliff_textures.go`后，图集新测试只有510×255、2×2两例失败，其余4例照旧。
- 产品EXE（fix2，即最终源码）：
  - CC3E37FE打开到首帧14.0s，截图`bin/0.17.52/verification/r86e/final/CC3E37FEC4BB06DB631F491828F030F7.png`。
  - D1FE4C13、E51B14BA（同目录）、45F90762、69461368（`probe-fix2/`）都出帧并截图。
  - 截图均为1280×780，颜色数6.6万–18.9万，各通道标准差不低于22.8，排除全黑或单色帧。
- `go build ./internal/... ./cmd/...`通过；改动文件gofmt干净；render、sceneimport vet无输出。

## 9. 未做

- §6的3类12张未修，需根定或原机证据。
- 没有与原生、KKWE对照截图。CC3E37FE与4张图集图只用像素统计排除了空帧，没有目视核对地表外观是否与原生一致。
- 4张实图的靠后重复下标都没有点引用，“重复下标各自画同一纹理”只有定向测试证据。
- 整库扫描用的是fix1，不是最终源码。最终源码只重跑了5张，其余151张靠§4的探针与调用方核对推定行为不变。
- 耗时是两个进程并行测的，不作性能比较。results.jsonl里记了unsupported计数，本轮未分析。
- 未跑render、sceneimport整包，也未跑race、GPU门与整体验收。

## 10. 运行与证据

`bin/0.17.52/verification/r86e/`（不入库）：
- 汇总：`summary.txt`，含分类表、逐图非ok列表。
- 逐图结果：
  - base：`sweep-base-0/1`、`probe-base`、`base-dup`。
  - fix1：`sweep-fix1-0/1`、`probe-fix1`。
  - fix2：`probe-fix2`、`final`。
  - 各目录下有`results.jsonl`；出帧截图为同目录PNG。
- 探针输出：
  - `w3e-ground.jsonl`：逐图地面表与下标点数。
  - `atlas-rows.jsonl`：逐图Terrain.slk行的图集尺寸。
  - `shell-members.txt`：壳包成员。
  - `diag-211d`、`diag-9632`：PRE2临时诊断。
- 日志：
  - `test-render-terrain.log`、`test-sceneimport.log`。
  - 反证：`proof-render-head.log`、`proof-sceneimport-head.log`。
  - 旧基线对照：`baseline-r10-head.log`，所用overlay在`baseline/`。
  - `vet.log`、`build.log`。
- EXE：`exe/`下各轮产品EXE与临时探针。产品进程日志在主目录`tmp/r86e/work/<轮次>/p*/native.log`。

临时驱动与探针都不入库：
- 主目录：`tmp/r86e/sweep.py`、`aggregate.py`、`atlas_summary.py`、`pngstat.py`、`dups.py`。
- worktree：`tmp/r86e-probe`、`tmp/r86e-blp`、`tmp/r86e-members`、`tmp/r86e-atlas`。
