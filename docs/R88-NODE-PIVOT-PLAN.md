# R88：节点pivot取点核正

起点841b4d2（MAIN，R84并入），分支codex/r88-pivot；版本由根统一升，本文件不填构建来源。R84发现`NodeWorld`平移列不含pivot（测试应为140实为130）。本轮按原生证据逐个确定节点矩阵消费者应取的点，并改正取错的消费者。计划与实现在同一检查点保存，尚待根集中验收（race、产品构建、HTTP新帧／PNG）。

## 1. 结论

V3每个节点有两张矩阵，两者3×3相同，只差平移：

- `NodeStack`（body.stacks）对应原帧更新分派时的栈顶S，即未减pivot的pivot锚定矩阵：S = 父S·T(pivot−父pivot+t)·R·Sc。平移就是节点所在世界点。
- `NodeWorld`（body.worlds）= S·T(−pivot)，对应原default分支减pivot后拷入蒙皮槽的顶点矩阵S'。平移比S少R·Sc·pivot。
- 节点所在点 = S·0 = S'·pivot。两种写法等价，消费者必须二选一，不能拿S'的平移列当所在点。

## 2. 原生证据（只读，已有反编，不新取证）

- 分派：`work9_war3exe/game_dll/z11_idecomp_6f760000.txt` 6F77DB20（行4704–4826），按`*(BYTE*)(desc+176)`分七类；各处理函数全文在`work44_v3_war3_readiness/ida/n5-b-node-handlers.txt`。
- case1 LITE：先平移−pivot，再77F2D0。77F2D0把pivot拷入光源记录，再用栈顶做点变换，所以光位 = S'·pivot。
- case2 ATCH：77DAA0不减pivot，把栈顶S的三行直拷到`*(anim[18]+36)+48·desc[43]`附件槽。该槽即子实例世界矩阵（work37 docs/330、358）。
- case4 PREM：77EEB0不减pivot。出生函数1985F0中，出生点为`sub_6F1AAAF0(v15, 零向量, 栈顶)` = S·0。初速同样经栈顶点变换后减出生点（work37 `evidence/r72/prem-gen1-particle-chain.txt` 263–320）。
- case5 PRE2：拷S后绕Z转π/2，再19F390。case6 RIBB：77F9D0把S拷给19C3A0。两者都不减pivot。
- case7 EVTS：先平移−pivot。77DA20把`PIVT[desc[42]]`拷入事件记录+52，用栈顶做点变换，最后减`a1+56..64`。所以事件点 = S'·pivot，以相对`a1+56`的形式存。
- default（骨骼／helper）：平移−pivot（可选bit6锁Z）后拷入蒙皮槽，即S'。

## 3. 消费者裁决

| 消费者 | 原生应取 | 修前V3 | 处理 |
|---|---|---|---|
| ATCH子模型World（R77） | S | `NodeWorld` = S' | 改取`NodeStack` |
| PREM发射矩阵／出生点（R79） | S，出生点S·0 | `NodeWorld` | 改取`NodeStack`；初速只用3×3，数值不变 |
| EVTS事件位置（R84） | S'·pivot | `NodeWorld`·PIVT | 不动。77DA20补上R84 E6缺证3的取点部分 |
| R80局部灯 | S'·pivot | `NodeWorld`·PIVT | 不动 |
| R73 DNC灯 | S'按(0,0,−1,1)做含平移点变换 | `NodeWorld` | 不动（R73已按77F1D0定） |
| PRE2发射空间 | S·Rz(π/2) | stacks | 不动 |
| RIBB | S | stacks | 不动 |
| GEOS蒙皮 | S' | worlds | 不动 |

R77计划中“最终子World沿父真实NodeWorld展开”一句，本轮改为“沿父pivot锚定栈展开”。其余约束不变：不重乘父World、DefinitionScale或pivot，因为栈已经含pivot。`attachmentWorld`、`attachmentAppearance`和`EffectiveScale`只读3×3或平移，照旧使用。

## 4. 改动

- `internal/war3/mdx/attachment.go`：`Sample`取`NodeStack`；补`AttachmentSample.World`中文注释。
- `internal/war3/mdx/prem.go`：`Sample`取`NodeStack`；改`PREMSample.World`中文注释。
- 新测`internal/war3/mdx/node_pivot_r88_test.go`：非零pivot、180°旋转的附件与PREM，期望值手算冻结。
- 新测`internal/sceneimport/node_pivot_r88_test.go`：真实客户端门控，只读统计。

本轮没有改shader、版本文件或热点共享文件，也没有碰R86／R87相关行。

## 5. 真实资源实测

条件：1.27客户端（`TERRAIN_V3_R78_GAME_DIRECTORY`），UnitUI、Doodads、DestructableData共1085个候选模型，取首个Stand序列起帧，单位实例World，Game算术域。“修前”为顶点矩阵平移，“修后”为栈平移。

| 范围 | 模型／槽 | 差>0.5（Stand起帧可见） | 平均差 | 最大差 |
|---|---|---|---|---|
| ATCH全部 | 542／4716（6槽NaN） | 4545（4454） | 87.12 | 887.18：KiljaedenCinema #8，[0 0 0]→[−2.57 2.63 887.18] |
| ATCH非空Path（会画child） | 41槽 | 29（6） | 20.26 | 148.95：EntangledGoldMine #7 EntangleWisp，[0 0 0]→[−118.07 49.50 76.13] |
| ATCH英雄 | 348槽 | 330（317） | 82.05 | 216.94：HeroNagaSeawitch #1（空Path头顶点），[0 0 0]→[0 0 216.94] |
| ATCH建筑 | 929槽 | 911（880） | 141.69 | 554.97：ElvenFishVillageBuilding4 #0 |
| PREM | 26／60 | 60（0） | 36.06 | 100.25：Ent #0 leaves.mdl，[−3.83 6.42 0.25]→[1.12 0.47 100.20] |

各表带ATCH的模型数：UnitUI 512、Doodads 24、DestructableData 6；带PREM的26个全在UnitUI。Doodads与DestructableData的ATCH全是空Path，二者都没有PREM。

Stand起帧可见、且确实会画child的位移槽只有6个：EntangledGoldMine的5个EntangleWisp（差104.03–148.95，修前全叠在矿原点，修后环绕矿体、高32–127），以及IllidanEvilCaged #9 IllidanImprisoned.mdl（[3.87 0.85 8.44]→[19.37 4.24 42.21]，差37.31）。NEBirth、UBirth、NagaBirth等建造child（差最大46.10）只在Birth序列可见。PREM 60槽在Stand起帧的发射率全为0（羽毛、骨肉、落叶均为死亡／衰亡发射器），所以修正后出生点改在发射节点上，例如Ent落叶从脚下改到树冠。英雄武器在真实资源里是烘焙进GEOS的，英雄ATCH全为空Path挂点，V3目前不在空Path挂点造模型。

封存的R77输入（`bin/0.17.51/acceptance/r77-attachment-input-r0`）中，MDL源pivot全为0，栈与顶点矩阵相同；R77的app／render／sceneimport测试照旧通过，expected不变。

## 6. 截图

用worktree内`tmp/r86-accept/accept.py --stage maps --plan tmp/r86-accept/plan-r0.json --only dota`做了对比，跑了两个dev EXE。两者都放在worktree的`bin/0.17.52/verification/r88-pivot/`下（已被gitignore），都是`go build -trimpath`构建，不是产品构建：

- before：用`-overlay`把`attachment.go`和`prem.go`换回HEAD版，其余源码相同。
- after：当前工作区。

输出目录为`bin/0.17.52/acceptance/r88-pivot-before-r0`、`r88-pivot-after-r0`，另用before EXE重跑一次得到`r88-pivot-before-r1`，作为同一EXE两次运行的噪声基线。三视图的RGB差异像素数如下：

| 视图 | before0↔before1（噪声） | before0↔after | before1↔after |
|---|---|---|---|
| tree-day | 6395 | 693 | 6867 |
| overview-day | 229866 | 226348 | 227819 |
| brazier-night | 559873 | 405729 | 559331 |

修前修后的差异都落在同一EXE两次运行的噪声内（来自PRE2随机粒子、水面与动画相位）。Models各计数和Ribbon发射器数前后相同，打开均无error，unsupported都是1／68。这与预期一致：dota放置的类型表只有doodad／destructable ID，按§5这两表没有会画的ATCH child，也没有PREM。会产生可见差的EntangledGoldMine与IllidanEvilCaged都不在现有验收图里，原地图只读，本轮不新造验收图。

## 7. 次要项：SPN／PREM子模型自带的PRE2／RIBB

- SPN子模型的PRE2：R84已画（E7）。
- SPN子模型含RIBB：目前整个子模型具名不画。真实客户端唯一命中为`Objects\Spawnmodels\Undead\UDeathMedium\UDeath.mdl`（GEOS＋PRE2＋RIBB），来源是15个不死族／恶魔建筑的SPNxDUME死亡事件槽。要画它，需要给瞬态SPN实例建ribbon控制器，包括预报价、`ribbonFrameContext.publish`、快照与冻结发布、暖恢复／reframe和退休。这些改动都在`effect_frame.go`与`ribbon_runtime.go`的热点路径上，与R86／R87并行，不算小改动，本轮不做。
- PREM粒子子模型的PRE2／RIBB：真实1.27的14种子模型全为纯GEOS，0命中。按YAGNI不做。

## 8. 测试

- `go test ./internal/war3/mdx/ -run 'TestR88|TestR77|TestR79|TestR80|TestR84|TestR73' -count=1`：ok。
- `go test ./internal/app/ ./internal/render/ ./internal/sceneimport/ -run 'TestR77|TestR79|TestR84' -count=1`：ok。R77用封存真实输入，两条真实输入测试实际执行并通过。
- `go test ./internal/sceneimport/ -run TestR88 -count=1 -v`（真实客户端）：PASS，约36 s，数据见§5。
- `go build ./internal/... ./cmd/...`、`go vet ./internal/war3/mdx/ ./internal/sceneimport/`、gofmt：均通过。
- 未跑整包、race和GPU矩阵，未做产品构建。HTTP只经accept.py做了§6的截图对比。

## 9. 未解决与缺证请求

1. 77DA20末尾所减的`a1+56..64`推定为实例原点，SPN与SPL消费端是否再加回尚未读到。V3按最终世界点等价处理，V3政策，待原生证。
2. 真实模型中有6个ATCH槽（如HeroBloodElf #9）在Game算术域的Stand起帧为NaN，修前修后都是NaN，不是本轮引入。疑为零缩放广告牌，未追。
3. 现有验收图上截图无区分力（§6），可见差未在像素层面被直接看到；SPN子模型RIBB未接（§7）。
