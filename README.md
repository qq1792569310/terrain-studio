# Terrain Studio Kaiju V3

独立的 Warcraft III 地形预览与编辑器。目标是完整 War3 真实渲染 1:1 与 KKWE 真实编辑，冲突时优先 KKWE 可编辑渲染方式。

2026-10-26。最新已验版本是 **0.15.0**；[R14深浅水作者](docs/R14-WATER-AUTHOR-PLAN.md)、普通cliff水尾、真实CliffID追加、首次水型激活及Native已证域已完成受支持闭环。地形编辑通过 HTTP/MCP，已有 GUI 保留。

[R15／0.16特殊地形热作者](docs/R15-SPECIAL-AUTHOR-PLAN.md)已整批静态交付，根类型静态已过，功能待集中验收。本批交付覆盖category-C置放/删除、显式TargetTypeID重置与V3原子位移、自动层清退及全部派生/历史/恢复/尾保存的源码、直接合同和独立工具；根整批类型静态已过，功能未验，不改变最新已验版本。

## 最新已验范围

[0.15.0验收报告](docs/ACCEPTANCE-0.15.0.md)确认完整作者、全部直接消费者、两profile、历史/暖恢复、唯一保存与同EXE新PID冷开通过。本版EXE为19585024B，SHA256 `64c69532685bbf2c3f238efab5cf504016efc702349e9e56d88e2d0170960ac6`；实际来源为实现提交`5866728`加已录dirty源、2064项真实编译选源，维护提交不代替编译来源。

| 已有能力 | 范围与限制 |
|---|---|
| 地形作者 | 五height水/邻水135约束、deep/shallow三段、普通cliff五算子及完整水尾、普通纹理/干陆荒芜、native/composite坡道；raw高度保干陆域 |
| 材质与调度 | 完整作者表、真实可达材质准备、合法 append、逐块 BuiltPalette/执行态、延迟维护及同 Doc 恢复；作者表与运行缓存分开 |
| 地形显示 | 普通地面、SavedSHD receiver、固定bshd、普通水及真实岸浪、普通cliff/ramp、荒芜、现存DOO特殊地形和已支持的局部派生 |
| 模型与宿主 | 合格经典动态主网格、纯效果/混合模型PRE2共同消费者、实例时钟/材质、有限资源缓存、后台加载和有身份的新帧 |
| 编辑与保存 | 同一作者队列、CAS/幂等/历史、W3E/DOO/WPM 按真实改动写出、原包保护、独立审计与同 EXE 新 PID 重开 |

0.15.0有效CPU/race各72唯一主＝26新＋46直接旧：本轮各64主/98子通过，8个未受改动纯核沿原通过来源，不冒最终72主整体重跑。唯一GPU实际5copy＋1旧无图包/3内部控点；实际客户端main5＋冷开1＋off2共8PNG通过并由根看图。on15Lower为−64、独立off为−97.5，均为raw地高解码值，不含cliff层/水型偏移；Save恰1次，逻辑与独立字节改变均为W3E/WPM，完整头/7B/WPM、512B前缀和其它成员保持。测试进程受控Stop，不列正常GUI退出验收。

完整V3、零售逐帧1:1、PREM/丝带/附件/局部灯/完整环境、任意水位/其余组合仍未完成。special热作者现列R15静态交付/功能待集中验收；特殊尾没有普通Angle，普通B类桥面top、完整GUI射线与全图offset另列全局待办，不混入本阶段作者字段或前置。VIEW法线光照桥、缓存归一及NaN primitive安全消费为明确V3裁决；Native未初始化字段保未知，未知W3E布局编辑未支持，不声称原heap或整图1:1。性能不能成为永久省略效果的理由。

## 使用与构建

显式预览配置为 KKWEEditorD3D8、Quality2、BLP cap512、UV cache0、实际 DNC 两槽固定 12:00 与 Fog=None；不冒现场默认或实时昼夜。TGA 保原尺寸/源 mip0，FogOfWar/LUT/SHD 分域处理。

窗口提供中文原生菜单、模型/纹理选择、Open/SaveAs 对话框与浏览操作。外部 AI 通过有界 loopback HTTP/MCP 编辑和观察，界面内不内置聊天；接入方式见[协议与证据](docs/PROTOCOL-AND-EVIDENCE.md)。新增地形作者能力和验收继续走 HTTP/MCP，不恢复已取消的 GUI 编辑要求。

构建入口为 [scripts/build.ps1](scripts/build.ps1)，相关验证入口为 [scripts/verify-related.ps1](scripts/verify-related.ps1)，工具从 PATH/配置发现。只有完整实施后由根集中执行适用的相关检查，不直接运行全仓套件。

EXE、冻结主包/PE 资源、PNG 和 SaveAs 副本只写 `bin/`；日志、诊断和 scratch 只写 `tmp/`，两者均忽略。单 EXE 离开源码后以安装目录为工作根，或以绝对 `-project` 指定；`--version` 不释放 DLL 或创建工作目录。原地图与客户端只读，不共享 V2 可变配置或输出。

“已载”表示 CPU 准备与目录登记，不代表 GPU 预热。冷加载后台进行，实际未支持原因和数量公开；不以任意对象预算静默丢内容。

## 开发与证据入口

- [开发约定](AGENTS.md)：固定 owner、分层与保护规则。
- [施工计划](docs/CONSTRUCTION-PLAN.md)：当前阶段、完整模块路线与历史报告索引。
- [接口](docs/INTERFACES.md)、[协议与证据](docs/PROTOCOL-AND-EVIDENCE.md)：当前源码入口与验收层次。
- [渲染行为 D-01](docs/RENDER-BEHAVIOR.md)、[编辑保存依赖 D-02](docs/EDIT-SAVE-DEPENDENCIES.md)：当前已验矩阵和精确未闭边界。
- [研究基线](docs/RESEARCH-BASELINE-2026-10-22.md)、[低层来源](docs/DEPENDENCY-IMPORTS.md)：历史研究裁决、导入范围与许可证；时点旧状态不作为当前产品结论。

旧版验收、阶段计划与失败证据保原件。现行入口不再整篇嵌套旧“当前/暂停/待验”正文；历史文字可由 Git 和相应报告追溯。
