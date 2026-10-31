# R74：Game普通模型覆盖与MDL原生材质词计划

2026-10-31。主基线`35472b37585ddf4db84d7d5e761816cc5fd258f3` clean、研究HEAD`4247c315`由根绑定。目标`0.17.48`，实际产品仍.47，来源见[唯一当前表](CONSTRUCTION-PLAN.md#当前状态)。合同由[本轮范围](../tmp/r74-native-parity-20261031/root/intake-scope-r0.json)及[设计授权r1](../tmp/r74-native-parity-20261031/root/plan-only-grant-r1.json)形成，现已获[21路径整批批准](../tmp/r74-native-parity-20261031/root/batch-approval-r0.json)完整实施，尚待根集中验收；计划不单独先提交，不预填产品版本或功能通过。

## 1. 用户目标与本批覆盖价值

渲染种类覆盖全面第一：地形上的实际对象与效果都应有绘制能力；视觉大体接近War3 1.27第二，不影响整体观感的细微差异可略。先完成这些渲染目标，再启动KKWE真实编辑。原机逐位／逐像素配对及末位FX排序不再是当前完成前置；既有证据与历史验收仍按形成时范围保留。

当前Game普通模型会因父材质RenderMode非0／1被sceneimport与renderer两处整件拒绝；即使该材料当前不可见也先拒整模型。真实MDL的Material Unfogged、Layer WrapWidth／WrapHeight也会在解析时被拒。这些会直接丢整对象，优先于已画效果的细微数值收敛。

本批完整闭合真实资源→公开Prepare／Ready→实际模型draw→地形作者新帧／暖恢复→Save保全／同EXE新PID冷建。仅解除已证Game普通消费者的父门并补三个原生词；不假装实现NoBone特殊构造、PREM／附件／局部灯、单位／物品或任意缺失贴图。

## 2. 已交证据、现消费者与精确合同

依据[A词桥计划](../tmp/r74-native-parity-20261031/a/model-coverage-plan-r0.md)、[B原证复审](../tmp/r74-native-parity-20261031/b/render-intake-r0.md)及[C宿主计划](../tmp/r74-native-parity-20261031/c/model-coverage-host-plan-r0.md)。R75 docs379的828240／8284B0写位正文直接支持下表；R80及379追加已更正Unshaded“不消费”的旧行，现逐层受光旁路保留。

| 上下文 | 本批行为 | 不混用的域 |
|---|---|---|
| MDL Material `Unfogged` | allowed／flags加入0x04，原uint32进RenderMode | 不等于Layer Unfogged=0x20，不下放雾状态 |
| MDL Layer `WrapWidth`／`WrapHeight` | allowed／flags加入0x04／0x08，原uint32进Shading | 不等于Bitmap TEXS的0x01／0x02，不猜sampler ADDRESSU/V |
| 正式Game普通GEOS父RenderMode | C `model`与B `gameClassicMaterial`域接受原完整word，撤现`&^1`整件拒门 | 不清零／mask、不映射成layer／排序／灯／雾／blend／PriorityPlane |
| Legacy普通模型 | 共享解析器可表达原词，消费者仍保原父0／1与层资格 | 不因Game准入放宽Legacy、RIBB或其它factory |

无新公共API、domain／策略枚举、hash／cache框架、CompilerABI／Node／SourceParse版本。原已合法源的编码顺序与key保持；新词或不同父字依现原文本／原字节身份规则自然区分，不能按视觉等价把父0与0x3f合并。R72原Game Filter default／unknown Shading准入、实际Unshaded、GEOA／KMTF／TXAN及现层descriptor继续原消费者。

## 3. A／B／C完整接线

A仅在`mdlEncodeMaterials`的现allowed／flags表补三词，不加第二解析器。新整主用完整合法MDL及真实BONE／GEOS，独立字面核父4、层4／8、全父3f、层0d／2d及旧word保留。当前无需要删除的既有三词拒绝测试。

C在`classic_resources.go`将父拒门限定Legacy；真实选源、Size／encoded、编译／纹理报价、完整可达贴图、source ledger及typed cold receipt不变。`import.go`现成功分支已有Asset／ModelSourceKey／Ready、qualifyProfile及注册，`sceneObjectFor`已有实际非ShadowOnly对象分支，无需改Ready或安装逻辑。实际PREM／附件／局部灯等未实现依赖继续标明，footprint／walkable／shadow作者资格保持；合法父字不再造成主模型缺席，缺资源或坏结构仍是真错误。

B只对现Game材质域撤`registerClassicGeometry`父拒门，Legacy及Sphere原资格保留。父word已经进入现snapshot摘要，无新字段；所有layerDescriptor／model_pages、GLSL／SPV、FX队列与比较器不改。真实两模型、四GEOS／layer进入当前Open→PrepareModelFrame→packet／upload／lease；下一真实节点采样与暖恢复保旧flight正文。

同Doc资源比较、app时钟／effects clone、generation／lease、事件顺序及原恢复目录沿现链。Save不把运行材质写回模型，不新增writer或成员；实际作者写集仍由原W3E／DOO／WPM变化决定，模型／纹理及其它未改成员保持。新Doc／新PID冷建从同真实资源再次得到Ready与draw。D02保存合同没有变化，未列入白名单。

## 4. 唯一共享输入及必要GPU

B按整批授权已事前创建[唯一表](../tmp/r74-native-parity-20261031/b/gpu-expected-r0.json)，6597B／UTC ticks639290167683840380，policy为`r74-game-model-coverage-independent-r0`，环境变量`TERRAIN_V3_R74_EXPECTED_PATH`。A已只读交叉，根首相关函数前冻结源／工具与独立几何／遮挡推导；不先运行后迁点或从got回填，表存在不冒功能通过。

表给`modelFile=R74/flagged.mdl`、`controlFile=R74/control.mdl`、`textureFile=R74/white.tga`、两份完整`flaggedSource`／`controlSource`、`textureBase64`／`textureRGBA`及几何／相机／控制点。两源均VERS800、真实Stand／Bone／pivot、两GEOS／两Material；父字分别全0与全0x3f，真实层为0x0c与0x0d，Bitmap flags0。合法22B／1×1白TGA由B直接消费者与C真实资源链分别解码，不能直接把expected颜色填成纹理。

B GPU固定`TestR74GameModelCoverageGPU`，512²、1scene／1copy／5点。两源各一实例，父3f实例沿War3 X平移256，均用真实源节点frame0。完整源／三角坐标、WORD变换、相机、三条边面积与最小边距见[B计划§4](../tmp/r74-native-parity-20261031/b/model-coverage-plan-r0.md#4-同场唯一-gpu)，不以理想投影冒实际完成。

黑色Linear／Vertex雾Start0／End1744；模型眼深872、地表1000，故模型雾因子0.5；Unit ambient为(0.2,0.4,0.8)，Terrain ambient白，无方向灯。事前候选五点为：

| 像素 | 真实消费者 | 候选RGBA |
|---|---|---|
| `(256,112)`、`(128,112)` | 父0／3f各受光GEOS | `[26,51,102,255]` |
| `(256,240)`、`(128,240)` | 父0／3f各Unshaded GEOS | `[128,128,128,255]` |
| `(64,400)` | 四模型三角外真实绿地 | `[9,77,13,255]` |

容差RGB各1／alpha0。父Unfogged若误下放会明显改变标志实例颜色；真实逐层Unshaded应只绕灯而继续受雾。核同token实际四run、push／image／upload、完成／Present与单copy，NativePixelGold=false；不要求原机逐像素相同。

## 5. 旧断言更新及固定直接选择

C三份旧测试的Game父拒绝断言随本合同更正，不禁用旧测试或偷换为Legacy：R3／R6的RenderMode、RenderMode组合两子改正准入／保raw／来源发布断言；R6补齐真实可达纹理及相应调用迹，不能只把父错误变成缺贴图错误。R3的Sphere原本已走Legacy，保持；R6的旧Sphere实际走Game，其拒绝断言早在R72后已失效，本次明确改`modelRequest(...,false)`作为Legacy负控，是历史错域修正，不能称旧调用本来Legacy。该直接受改子按[验证补授r2](../tmp/r74-native-parity-20261031/root/direct-validation-addendum-r2.json)纳入定向选择，坏源不半发布边界保留。R72的`game_material_raw_identity_and_scope`尾改Game父2成功与原字身份，旧gold和Legacy层三门不改。

CPU与fresh race依验证补授r2固定三包七组、8个父主／8直接子／16终态记录，各模式相同选择；原15记录仅增加R6 Sphere一子，产品路径／新主／GPU不增。新增CPU共3主且均无T.Run。父主在`-run`选择子项时仍执行的正文计入实际范围，不把这组称整旧矩阵重跑：

| owner／包 | 主及实际选择 | 主／子／终态 |
|---|---|---|
| A／mdx | 新`TestR74MDLMaterialKeywords`；旧`TestR3ClassicDefinitionMDLAndLegacyReadAPI` | 2／0／2 |
| C／sceneimport | 新`TestR74SceneImportModelCoverage`；旧`TestR3SceneImportUnsupportedMaterialCannotPoisonWholeScene`仅RenderMode及RenderMode组合；旧`TestR6SceneImportCliffRawSourcesKeepAllStaticLayers`同两子加Sphere；旧`TestR72SceneImportNativeInputs`仅game_material_raw_identity_and_scope | 4／6／10 |
| B／render | 新`TestR74GameModelCoverageConsumers`；旧`TestR3RendererClassicPersistentDefinitionAndSourceTokens`仅RenderMode2拒绝未批准位0x2及RenderMode3拒绝未批准位0x2两Legacy子 | 2／2／4 |

每包每模式一次编译，函数总预算CPU180秒、fresh race600秒，唯一GPU180秒，编译另记；不全仓、不跑旧大矩阵／R74已停止的FX末位组。R73短集实际函数成本约5.8／11.3秒，本轮直接选择小于另建证据复用框架的维护成本，沿现入口记录来源与完整命令。

C新主以同表MDL／TGA进入真实MPQ→ReadOpenRules→Document→Prepare，核活DOO Ready／非ShadowOnly、Game域／真实文本格式、raw父／层字、完整纹理／cold allocation、父0与3f身份不同、现成低成本同DocPrepareRecovery／SameResources、新Doc冷建及原成员未写，不新造工具。B CPU仅核真实compile／register到同帧四run、raw／texture／push，并以同合法源的MDX父高位0x8000003f证明不是新高位mask；不额外复制frame500旧flight或另跑r29Recover。实际作者／暖恢复／Save冷开由HTTP完整链承证，A不重复宿主／draw矩阵。

## 6. 实际HTTP、作者与保存冷开

依[实际输入补授r1](../tmp/r74-native-parity-20261031/root/http-input-addendum-r1.json)纠正根先前三现有MDX的前提：R005是game来源NagaBirth.MDX，不在地图29成员内，保持其原源／Ready／主mesh对照，不改客户端文件。HTTP只将实际地图内R006 `R16/mixed0.mdx`（2536B）与R008 `R16/plain0.mdx`（2092B）的全部MTLS父RenderMode原word改0x3f，源长度及其余几何／轨道／纹理／摆放／PRE2／RIBB字节保持。仍29成员＝27正文＋2内部／8普通／512B前缀，不新增成员／listfile，不改SLK／W3D或对象引用。原字节位置与全部改位由A独立审计，旧原包／数值gold／失败槽及旧授权原文保形成时事实。输入／HTTP／launch／Stop／Save审计沿R72工具最小适配，不把B两GEOS示例换入R008。

真实Open核R006／R008两改位源及R005原game对照的Ready、实际来源、非ShadowOnly主mesh与现FX共同生命周期、新帧；沿一条地形Stamp→Undo／Redo→同身份完成新帧、同Doc暖恢复保源／时钟、Save1独立审计两改位源及全部未写成员、严格Stop与同EXE新PID冷开再次真实显示。MDL三词真实MPQ→公开Prepare由C新整主、同实际A源→draw由B共享GPU分层证明，HTTP不冒同两MDL。已具备的DNC小时／playing、天气及其它不受影响场景不重跑大矩阵。实际命令／提交加dirty、CLI／PE、源保护及原失败由最终验收报告记录，不预填通过。

## 7. 整批21路径授权

下表13产品／测试及8正式文档已获根整批批准，按owner完成全部实现，仍未验收。必要新增直接依赖须具名协调，不拆成单独数学／版本提交。

| owner | 候选路径 |
|---|---|
| A2 | `internal/war3/mdx/mdl_sections.go`；新`internal/war3/mdx/mdl_material_coverage_r74_test.go` |
| B5 | `internal/render/model_classic.go`；新`internal/render/model_coverage_r74_test.go`、`internal/render/model_coverage_r74_gpu_test.go`；`scripts/build.ps1`、`build/windows/version.rc` |
| C6 | `internal/sceneimport/classic_resources.go`、`internal/sceneimport/classic_resources_test.go`、`internal/sceneimport/cliff_resources_test.go`、`internal/sceneimport/input_consumption_r72_test.go`；新`internal/sceneimport/model_coverage_r74_test.go`；`internal/app/types.go`仅Version.48 |
| C正式8稿 | 本文件；`AGENTS.md`仅长期目标；`docs/CONSTRUCTION-PLAN.md`、`README.md`、`docs/INTERFACES.md`、`docs/RENDER-BEHAVIOR.md`；`docs/R17-EXISTING-EVIDENCE-INTAKE.md`与`docs/NATIVE-EVIDENCE-REQUEST-R17.md`仅日期追加 |

根[actual off环境](../tmp/r74-native-parity-20261031/root/environment-r0/result.json)仅授owner逐项导入environment.json后使用tools.gofmt格式授权Go，B按授权作一次PS解析；owner不编译／GoEnv复查／函数／产品／GPU／HTTP／Git、清理、文件hash、config或原PE／IDA新采。对象／test.exe／build work／EXE／PNG／map全部`bin/0.17.48`新槽，tmp本轮上限256MiB、公用cache除外，研究dirty及旧source／失败／gold不动。完整实现后根源审、集中验证与串行Git；“计划＋完整实现”“修复＋限定验收”各保存中文检查点。

## 8. 后继覆盖及本批不承担的事项

[当前场景正证](../tmp/r74-native-parity-20261031/c/scene-coverage-r0.md)显示只导入war3map.doo的doodad／destructible，未读war3mapUnits.doo；单位／物品未进入场景分母，不能用Unsupported为空宣称地图覆盖全面。后继先接真实摆放／类型／物编／模型与纹理的只读显示、地形联动／暖Save冷建，不顺带增加单位／物品编辑。

其后按实际合法拒例及可见大效果补预置死亡／NoBone特殊构造、PREM、附件、一般局部灯、单位／物品type0影子及建筑另handler。C[影子评审](../tmp/r74-native-parity-20261031/c/shadow-intake-r0.md)已撤ClickHelper运行caster误判，区分固定bshd与R79真实image来源→draw；不造替身几何或全PE caster扫描器。完整能力与必要外证按具体模块形成，不把任一余叶设成全项目共同门。

R71显式有序天气、R67／R68雾及R73显式日时／独立global已有实际绘制消费者；自动脚本／世界日时producer范围独立，不重列为这些种类完全缺画。R81—R85增量与当前天气原体一致，本轮无天气产品补丁；R86五组摘要不能否定现PRE2／RIBB共同队列。R89—R92运行类报告依4247新范围不作验收。完整覆盖与视觉大体接近尚未达成，KKWE未启动。
