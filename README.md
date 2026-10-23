# Terrain Studio Kaiju V3

## R5 / 0.6.0集中修复中（未验收）

完整开发来源`4173792767b5bc00a138800bd315a491000eba14`的两水shader编译/spirv-val已通过。首轮CPU/race各仅water包13主4子通过，其余五包因`water_mips.go`被Go识别为MIPS限定而build-fail，相关主合同未执行；GPU、产品构建和GUI均未执行。现按[R5-r1修复范围](docs/R5-WATER-PLAN.md#12-r5-r1集中修复)完整修复后集中复验，版本仍0.6.0。开发固定复用新A/B/C三名Sol/max，旧代理退役且新三人不继续派生。

[普通水完整模块计划](docs/R5-WATER-PLAN.md)已保存为`f798985b29fe598b1655d2bcc15fd64cd0617fba`，根已授权A/B/C整批源码实施；开发Version为0.6.0。**当前已验产品仍0.5.0，R5尚未验收。**本批接通真实水资源/全帧槽、原静态ground与类型相位、共享队列绘制、场景暂停和精确冻结帧/恢复，保持现有合法高度的派生一致性；不开放水位/深浅水或岸浪作者工具。暂停控件明确冻模型＋水，倍率只作用模型；水仍用独立相位，模型seek不重置它。

普通水、岸线、崖坡、形变/局部灯、FX与完整环境等总目标未取消。本批范围和V2格式/回退补充、严格坏值诊断、文件owner与集中验收门只在上述计划维护，不把源码交付冒成已验产品能力。

## 当前0.5.0限定检查点

**0.5.0 / R4模型正文复用限定模块已通过；完整V3仍未完成，GUI seek输入未验项继续保留。**最终来源`e6b6ce753082cab4c2053fde657d66a3636fcb39`，详[0.5.0验收记录](docs/ACCEPTANCE-0.5.0.md)。分源CPU/race、完整受控GPU、组件正负成本与真实Western暖编辑/新帧/恢复均有回执，不冒最终来源全套重跑、原生倍速或普通FPS。提交及封存身份详见报告所指清单，0.4历史封存保持。

**0.4.0 / R3已形成限定验收检查点；GUI“动作内毫秒定位”输入未验成，完整V3仍未完成。**最终来源`cfb61165d285a1e22562575edc1dbec41632f34a`，[验收记录](docs/ACCEPTANCE-0.4.0.md)分清CPU/race来源、实际Vulkan、真实GUI/API播放与编辑、唯一GUI SaveAs及新PID重开；API定位不能代替未通过的GUI输入门。维护提交`498e972c70fa59ec9d6be6133258580838d8c8a2`后已封存[153项清单](bin/0.4.0/cfb61165d285a1e22562575edc1dbec41632f34a/r3-production-r1/acceptance-manifest-r0.json)，SHA256 `09af7ffd19c9e181e19dc29a85eb98221c35f1cf5672a28f20b166649628252b`；不为文档重建产品。


项目主要用于**地形预览＋编辑**。V3的长期目标是**完整复刻War3原生渲染与WE编辑**；冲突时优先KKWE可编辑渲染方式。允许从资料充分的完整模块分批实施，性能不能成为永久省略效果的理由。当前经典动态主网格限定链已实现，完整V3尚未完成。

0.4.0已接入完整经典冷定义/全可达贴图、节点/组矩阵/GEOA/TXAN/材质、模型队列、单clock与冻结sample身份。Western为312/512可编辑profile；真实GUI BTtw新增、动作列表、暂停/×2/继续和最小化恢复通过，API暖变换/UndoRedo保相位、同Doc恢复保pose；保存仅新增DOO一行，播放不改作者历史/存盘。支持范围、未实现消费者和GUI seek未验项见上述新报告。[R4模型正文快照复用（0.5.0）](docs/R4-MODEL-SNAPSHOT-PLAN.md)已完成源码：有效输入等价时复用成功正文，每次仍生成当前时间、新header与原序队列；不改时钟、作者/保存或未闭原生可见性。实际窗口与资源计数表明暂停稳态0次采样、16320实例复用，暖变换/UndoRedo各1次采样；新owner冷恢复仍完整采样。全部来源、PNG往返和负成本以上方0.5报告为准，水/岸线、专用崖坡、FX及完整环境等总目标未取消，普通水已按上述0.6正式计划进入源码实施，尚未验收。

## 0.3.0历史封存记录

当时最新已验来源为`44a07187615ec5a618e91023344583370578db1c`。R2在R1基础上接通普通地表纹理连续笔刷、四层pathing/footprint与WPM保存、固定bshd贡献及暖恢复。Western已完成GUI纹理手势/UndoRedo、合格NOft对象GUI新增/旋转/移动与API删除/Undo、dshd-only对象API变换、已有固定影子接收面高度与GUI恢复；最终真实GUI SaveAs、独立归档审计及同EXE新PID重开通过。原失败和分源CPU/GPU回执见[0.3.0验收](docs/ACCEPTANCE-0.3.0.md)，不冒最终HEAD全套重跑、原生像素等效或FPS结论。旧[0.2.0](docs/ACCEPTANCE-0.2.0.md)与[0.1历史](docs/ACCEPTANCE-0.1.0.md)保留。

作者W3E/DOO及编辑派生的阻挡/可通行贡献常驻，热编辑只投递有限delta到持久renderer；实际依赖变化后SaveAs生成整份selector3 WPM，不以原WPM残差猜层。这条WPM链只维护编辑与保存一致性，不做单位导航或游戏模拟。完整四层内部状态不表示已覆盖地图单位的全域runtime，单位/物品成员不编辑。普通纹理仅选择冷Open原palette中首个可寻址项，不热增重排；自动变体的私有随机序列仍是阶段设计。连续手势一次外层Undo也是V3策略，不冒KKWE外层树已完全对齐。

0.3.0当时的模型为固定Stand主网格，冷统计212441/230400格、186/512可编辑profile；固定bshd/接收面已验，当时B004仍因动态模型不开放对象写。该阶段的限制及紧接R3路线按历史阅读，0.4实际开放范围以上方新报告为准，不能据旧数量认定当前仍只有186条。未知消费者与完整halo始终预提交拒绝，格数不表示全部对象或任意笔刷范围可用。荒芜、完整模型阴影生成、FX/附件/灯、实时环境、水/岸浪、专用悬崖/坡道等继续总路线，未被取消。单位/物品编辑或整游戏UI/脚本模拟不自动加入。

## 当前运行与构建

显式预览配置为KKWEEditorD3D8、Quality2、BLP cap512、UV cache0、实际资源DNC两槽固定12:00和Fog=None，不冒现场默认或实时昼夜；FogOfWar/LUT与SHD另域。TGA保原尺寸/源mip0，不套BLP折叠。资料未提供闭合方案时可按[规则](AGENTS.md)参考V2既有格式/默认/资源回退，须标明来源与兼容裁决；不复制旧应用数据链，不把坏读降为缺失。

- [施工计划](docs/CONSTRUCTION-PLAN.md)：当前检查点、owner及后续完整模块路线。
- [渲染行为 D-01](docs/RENDER-BEHAVIOR.md)、[编辑保存依赖 D-02](docs/EDIT-SAVE-DEPENDENCIES.md)：目标、阶段合同与裁决。
- [研究基线](docs/RESEARCH-BASELINE-2026-10-22.md)、[接口](docs/INTERFACES.md)、[协议与证据](docs/PROTOCOL-AND-EVIDENCE.md)：来源分层与实际验收；旧研究输入时间点不冒当前产品状态。
- [低层来源](docs/DEPENDENCY-IMPORTS.md)：独立导入范围和许可证。

窗口提供中文原生菜单、模型/纹理选择、Open/SaveAs对话框。浏览左拖旋转、右/中拖平移、滚轮缩放；高度及普通纹理工具支持尺寸/形状和连续手势，Ctrl+Z/Y走同一历史链。SaveAs只写本项目bin下新路径，原地图只读。

“已载”表示CPU准备和目录登记，不等于GPU预热；仅实际可见同资产用于暖编辑观察。冷加载后台进行，未支持原因与数量公开，不按任意对象预算静默丢内容。V3不经过V2 service/mapdoc/terrain.Loader/nativerender，不共享其可变配置、tmp或bin。

构建入口`scripts/build.ps1`，相关验证入口`scripts/verify-related.ps1`，工具从PATH/配置发现。EXE、冻结主包/PE资源、PNG与SaveAs副本只写`bin/`；日志、诊断和scratch只写`tmp/`，均忽略。内嵌DLL沿EXE邻接释放为V3私有持久资源。单EXE无源码时以安装目录为工作根，或用绝对`-project`指定；`--version`不释放DLL或创建工作目录。

0.5.0[构建回执](tmp/build/r4-production-r0/build-result.json)：来源`e6b6ce753082cab4c2053fde657d66a3636fcb39`，CLI/PE 0.5.0、固定版本0.5.0.0，15,900,672B，EXE SHA256 `a9f90bebcd6141da42d80a4c143ffba888550ee83310ae9723044f036e7734fc`；[候选产物](bin/0.5.0/e6b6ce753082cab4c2053fde657d66a3636fcb39/r4-production-r0/terrain-studio-kaiju-v3-0.5.0.exe)已用于上述限定验收；本批不重复保存/新PID，GUI seek仍未验。提交及封存身份详见[清单](bin/0.5.0/e6b6ce753082cab4c2053fde657d66a3636fcb39/r4-production-r0/acceptance-manifest-r0.json)，验收维护提交`a0414fd58a69fdf310fa78e4b6b543b426175a1d`后145项已封存，清单SHA256 `e879573763da8bcd2cd8371cf8e52aa0bc608a1da8e4c69eecce2286f02811ff`。

0.4.0[构建回执](tmp/build/r3-production-r1/build-result.json)：CLI/PE 0.4.0、固定版本0.4.0.0，15,864,320B，EXE SHA256 `313549e3eea956d247a202ca3a31c9840a1fe2aa534dbaf56249d75e7846892f`；[新产物](bin/0.4.0/cfb61165d285a1e22562575edc1dbec41632f34a/r3-production-r1/terrain-studio-kaiju-v3-0.4.0.exe)按来源独立存放，已与上述验收维护提交一同封存，该历史产物仍对应上述0.4.0来源。

0.3.0历史[构建回执](tmp/build/r2-production-r2/build-result.json)：CLI/PE 0.3.0，固定版本0.3.0.0，15,505,920B，EXE SHA256 `391f094b0e3ca9a294aecedf6f45eeb05bdc7bcd9180a896fa534820deb72a9c`。[产物](bin/0.3.0/44a07187615ec5a618e91023344583370578db1c/r2-production-r2/terrain-studio-kaiju-v3-0.3.0.exe)与旧版本分目录；已封存[验收清单](bin/0.3.0/44a07187615ec5a618e91023344583370578db1c/r2-production-r2/acceptance-manifest-r0.json)，SHA256 `bac1014e1a8bb1e7bfe2424dc80e62da32d76f84ae915bff2d69733bad804da6`，绑定产品与维护提交165fa852；不为纯维护重建EXE。
