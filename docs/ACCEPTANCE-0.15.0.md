# 0.15.0／R14：深浅水作者受支持范围验收

2026-10-26。完整深浅水作者、普通cliff水尾、真实CliffID追加、首次水型激活及Native已证域，在本阶段受支持输入内完成实现、修复和集中验收。完整War3／KKWE全流程与零售逐帧1:1仍未完成。

权威汇总为[根验收r1](../tmp/r14-20261025/root-coordination/acceptance-r14-r1/summary.json)，逐名来源在其中；r0汇总因根元数据变量错误未形成有效结论，不作为本报告依据。计划见[R14](R14-WATER-AUTHOR-PLAN.md)。

## 产品来源

| 项目 | 实际身份 |
|---|---|
| 计划与实现第一提交 | `586672860757140681df6b934bac995ca1777a77` |
| 验收源码 | 上述HEAD加构建记录中的实际dirty源；685项产品指纹`f5f27b8a7920b9e79097a7f594c3ea6c63cc075b4581ff5d576b09397f70f109` |
| 实际编译选源 | 2064项，构建后至最终验收身份保持；HEAD本身不是全部编译来源 |
| EXE | 19585024B；SHA256 `64c69532685bbf2c3f238efab5cf504016efc702349e9e56d88e2d0170960ac6` |
| CLI／PE | 0.15.0；AMD64、PE32+、Windows GUI |

[production-r4构建记录](../tmp/r14-20261025/root-coordination/production-r4/build-result.json)与[已验候选EXE](../bin/0.15.0/586672860757140681df6b934bac995ca1777a77/r14-water-author-production-r4/terrain-studio-kaiju-v3-0.15.0.exe)均已存在。本报告、修复与验收随第二检查点一并保存，提交身份以Git记录为准；封存使用已测EXE同字节并由manifest记录，不替代原构建来源。

## 本阶段闭合范围

- deep／shallow通过HTTP/MCP同一队列进入，正文仅为受信Water{CliffID}及既有Size/Shape/RulesID。原三缓存、水→ensure→扩展plateau→cliff保序，外层作者revision一次、内部TerrainOrder连续；同笔缓存Noop与命令memo重放分别处理。
- 普通cliff水修复、湿层下界及Enforce135 on/off接全；CliffID完整头first match／miss append、模型ID稳定前缀、真实display地材追加和保存头贯通。Cliff头及Ground头的sticky策略明确属于V3，不冒原全部外层Undo树已证。
- 资源预冷与类型Created分域；全干Dormant到原ensure首次创建，暖Undo全干保类型和整数水时钟。完整7B、WPM、water quad、shore/PRE2、typed预算、旧flight、同Doc暖恢复及旧CP＋完整尾均沿同体身份接通。
- Native运行record、低18目标、packedXY、已知位和原盘7B分域；normal只沿真实维护生产，Deferred作者不抢先PN。实际Before／派生／保存所需字段未知即明确拒绝，不填零、不借disk冒运行值，也不按地图总点数一刀切拒绝。

## CPU与race

每模式有效覆盖**72唯一主＝26新增＋46直接旧主**，全部通过、0 skip。本轮修复后各执行64主＋98子例；另8个未受改动纯核沿原通过来源。不是最终源码整体重跑72主，也不是全仓测试。

[CPU r6](../tmp/verification/r14-repair-cpu-r6/summary.json)和[race r6](../tmp/verification/r14-repair-race-r6/summary.json)保实际本轮来源；权威汇总逐名指向本轮或保留的原记录。范围包括作者/随机/历史/头与预算、Native已知/未知、冷资源、strict REST/MCP、宿主阶段/phase/恢复及全部直接渲染消费者。

## 实际Vulkan与图像

[唯一GPU主](../tmp/verification/r14-water-gpu-r1/summary.json)真实执行、0 skip：5次图像复制＋1个实际提交的旧无图包，3个事前独立内部控点。覆盖干图、首浅水、深水、旧包、四尾暖恢复、Undo全干及Redo；五张受控恒色图均由根实际查看。

该GPU层使用受控恒色素材和独立像素期望，验证本阶段实际上传/混合/身份与恢复，不能替代真实客户端资源或原生整帧像素oracle；不由多槽或旧包推断物理GPU同时重叠。

真实客户端HTTP图像另为main5＋冷开1＋off2，共8张，均由根实际查看。浅/深水、岸浪、Undo全干、暖恢复和冷开新帧已形成；PNG与实际完成/呈现票据分别核验，冷phase和实例随机不要求等于暖历史PNG。

修复后[同ROI黑区比较](../tmp/r14-20261025/b-black-display-after-r0/comparison-r0.json)在`[387,282,603,497]`内，精确opaque black像素从25937降为0，根看图确认原黑框消失。此结论仅为该实际ROI，不是全图或原D3D逐像素1:1证明。

## HTTP、两profile与独立随机

[main首段](../tmp/acceptance-0.15.0/r14-main-first-r3/first-result-r3.json)与[main后段](../tmp/acceptance-0.15.0/r14-main-rest-r3/main-result-r3.json)完整通过P00–P07：全干缺CLgr原图、真实REST begin／MCP stamp／REST end、浅/深水、缓存Noop、memo/旧未来CAS、Undo/Redo、15次Lower及整笔Undo、暖恢复和唯一Save。

main的on profile 15次Lower为raw7936／−64；[独立off进程](../tmp/acceptance-0.15.0/r14-off-rest-r3/profile-off-result-r3.json)另作两次事前冻结，15次Lower为raw7802／−97.5，无Save。−64/−97.5均为raw地高解码值，不含cliff层或水型偏移，不是世界Z。两进程不复用seed；全部289×7B、两头、4096格WPM与岸浪拓扑严格比较，没有mask随机位通过。

独立工具以真实Water/CliffTypes/Terrain及模型来源生成[fixture r3](../bin/0.15.0/acceptance/r14-fixture-r3/fixture.json)与[静态oracle](../bin/0.15.0/acceptance/r14-fixture-r3/r14-oracle-r3.json)，原图SHA为`afc528badfdac4a64415c251097d2aa783ea8a7b99978113e3cdeda1a847a4be`。完整7B首浅候选在作者请求前由Win32 DWORD启动窗冻结，第二deep完整期望也在提交前冻结。

共享CRT后半使用真实、未截断的ShoreMaintenance原序作为输入，再独立推变体、prototype/clone与Stand消费及后续作者值；这是基于真实调用输入的作者验证，不冒独立整条dispatcher oracle，不从产品got回填金值。实际调度另有原证/直接合同。

## 唯一保存与新进程冷开

全流程Save请求恰1。[保存副本](../bin/0.15.0/acceptance/r14-main-rest-r3/r14-unique-save-r3.w3x)SHA256为`17a3e9ce9b81886c11c232ae3386c230c8af567cb98382462c33360cc8362b16`。

真实SaveReceipt逻辑WrittenMembers与独立ByteChangedMembers均为`war3map.w3e`、`war3map.wpm`。两者分层核验；[独立保存审计](../tmp/r14-20261025/independent-save-r3/audit.json)确认完整标准W3E头/两palette/全部7B、selector3全部4096格、MPQ512B前缀和其它命名成员保持。原WPM确有内容改变，不将写入与字节相等混为同层。

[r4新进程冷开](../tmp/acceptance-0.15.0/r14-reopen-r4/reopen-result-r4.json)沿原r3成功main、fixture、事前expected和audit，同EXE新Doc完成全部作者/WPM/两头、PRE2与真实[F05](../bin/0.15.0/acceptance/r14-reopen-r4/F05-cold-reopen.png)，不重跑main/off、不二次Save。

成功main PID202896、off PID175556、cold PID185032。成功cold的创建FILETIME为`134374271184923705`；它与r3失败冷开尝试数值PID相同，创建时间/session不同，不是同一进程，也不表示没有失败尝试。

全部测试进程按PID＋创建FILETIME＋实际镜像/SHA受控Stop。此为清理临时进程，不列正常GUI关闭、宿主析构或掉卡恢复验收。[159项旧原件保护核](../tmp/r14-20261025/root-coordination/protected-final-r6/summary.json)及2064实际编译选源保持由根最终汇总确认。

## 失败与修复来源

| 记录 | 实际失败及处理 |
|---|---|
| r0独立输入 | 错要求实际CLgr GroundTile与UpperTile的原始字段文本相等；改为按真实Primary与原getter分别推display/完整头，不与订正后的有效Upper回Ground混淆，旧源/EXE/失败目录保持 |
| r1输入／HTTP | 人为21B未知W3E尾先在容器审计通过，但P00被既有标准布局编辑保护拒绝；新输入移除人工尾，产品保护不放宽 |
| r2真实产品 | Upper`_`误归NOTH产生黑框；50A3B0实际为Upper空/首byte`_`回Ground，Ground同空为零。另首Lower作者8已Apply，后继维护因Deferred抢PN造成Native根分叉失败；修原getter/零ID消费者及Deferred同根，不删桥接门 |
| r3冷开助手 | 真实Open已执行，settle重复P08-pause诊断名以wx报EEXIST，完整冷开当时未验成；新r4仅分开P08-live前缀，保全部断言，再以新进程闭合 |

集中编译、前缀请求目录次序、夹具深度/Native准备顺序等失败及其定向复验也保原记录；上述修复不追改旧报告、旧工具或失败PNG。原getter与现场分层见[订正事实](../tmp/r14-20261025/c-repair-r5/display-getter-facts-r0.md)，本报告以最后实际来源限定通过范围。

## 未完成与明确裁决

- 完整War3/KKWE全流程、零售逐帧1:1、其余地形组合、PREM/RIBB/附件/局部灯、完整环境/动态影子、特殊地形新作者及运行形变仍未完成。
- Native未初始化字段保未知；原盘正文保全不等于所有运行投影都可保存。未知W3E布局编辑未支持，本阶段未恢复GUI编辑验收。
- VIEW固定法线经相机正交转置到Unit light域、RuntimeSourceKey有限缓存归一/owner释放、NaN primitive安全裁剪是明确V3桥；原Gx光照传输、原缓存完整生命周期和原D3D逐像素等效未完整证实。

本次维护只检查文档、链接与源身份，与修复/验收随第二检查点保存；提交身份以Git记录为准，不预填自身SHA，也未因维护再运行功能测试。
