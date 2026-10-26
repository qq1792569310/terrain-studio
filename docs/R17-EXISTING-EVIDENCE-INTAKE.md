# R17 已有封存证据入账

2026-10-26。用户指出的[work37／21](../../../war3dll/work37_native_vs_kaiju_render/docs/21-V3丝带与取证分工-2026-10-26.md)§3已有多项静态答案。此前需求把它们与待补现场数据混列，现按指定报告和直接相关已封文字纠正，[数据请求](NATIVE-EVIDENCE-REQUEST-R17.md)只保留明确缺口。本次是消费交付资料，没有重新打开原软件、原PE、IDA或运行原机；取消的预检不恢复。

## 已入账，不重复索取

下表“已封”指原报告记载的范围，未对原软件重新验证；各行引擎／后端／factory边界必须保留。

| 结论 | 适用引擎／后端 | 已封出处 | 当前可用于什么 | 还缺什么 |
|---|---|---|---|---|
| 139=AMBIENT、141=COLORVERTEX、143=NORMALIZENORMALS、145=DIFFUSEMATERIALSOURCE、147=AMBIENTMATERIALSOURCE；147不是167，167才是INDEXEDVERTEXBLENDENABLE | Game与KKWE各自枚举；写入分支另分域 | [21§3](../../../war3dll/work37_native_vs_kaiju_render/docs/21-V3丝带与取证分工-2026-10-26.md)、[Game n2§2.4](../../../war3dll/work44_v3_war3_readiness/notes/n2-war3-skinning-verdict.md)、[KKWE R3§4.3](../tmp/r3-20261023/b-research/facts-r1.md) | 修正状态号和字段解释，无需重推枚举 | KKWE具体draw有效139／141及继承来源；未知标UNKNOWN |
| Game的145随format奇偶选MATERIAL/COLOR1，147在该路径恒COLOR1；同KKWE的format0/2/4将145／147同时设MATERIAL，1/3/5同时设COLOR1 | Game.dll 1.27.0.52240 D3D9，及R3所封KKWE PE的D3D8，互不覆盖 | [Game n2§2.4](../../../war3dll/work44_v3_war3_readiness/notes/n2-war3-skinning-verdict.md)、[R3§4.3](../tmp/r3-20261023/b-research/facts-r1.md) | 分开材质来源、顶点色和normalize；不把145=0说成禁normalize | 本场景所选format和实际Material／顶点色／灯值，不重做分支定义 |
| CPU刚性路径每顶点一字节索引选一个矩阵，权重1；该geoset组0矩阵数大于1走CPU，否则走唯一WORLD，无硬件palette。六项FVF为0x12／0x52／0x112／0x152／0x212／0x252，对应stride24/28/32/36/40/44，无XYZB；两槽是TEXTURE0/1，不是第二WORLD | Game.dll 1.27 D3D9／GL的已封路径；KKWE单／多组末端另由R3§5约束 | [Game n2§1/3/6](../../../war3dll/work44_v3_war3_readiness/notes/n2-war3-skinning-verdict.md)、[10§5](../../../war3dll/work37_native_vs_kaiju_render/docs/10-V3对比-2026-10-22.md)、[R3§5](../tmp/r3-20261023/b-research/facts-r1.md) | 算法／布局已有，只取场景实际选项。KKWE多组normal直接3×3，单组走WORLD及实际RS143末端 | 实际顶点／矩阵／有效scale和最终normal／驱动精度，不据Game表推全部KKWE factory |
| Game所界绘制静态路径未见SetLight；KKWE有LIGHTING137及真实SetLight／LightEnable消费链 | Game.dll运行时与KKWE编辑器D3D8分域 | [21§3](../../../war3dll/work37_native_vs_kaiju_render/docs/21-V3丝带与取证分工-2026-10-26.md)、[10§6纠域](../../../war3dll/work37_native_vs_kaiju_render/docs/10-V3对比-2026-10-22.md)、[R3§5](../tmp/r3-20261023/b-research/facts-r1.md) | 不再重复问“有没有光”；Game未见setter不能推出KKWE无光 | KKWE该draw实际启用Light及PRE2 VIEW normal→灯域传输 |
| Terrain／Unit两独立DNC槽；21汇总水色链为深度LUT×全局水色×ObjectLUT后用Unit DNC | 按21汇总和10§6的Game／KKWE分域：Game CPU顶点色路径不等编辑器固定管线灯 | [21§3](../../../war3dll/work37_native_vs_kaiju_render/docs/21-V3丝带与取证分工-2026-10-26.md)、[10§6](../../../war3dll/work37_native_vs_kaiju_render/docs/10-V3对比-2026-10-22.md) | 接受已封两槽／水色定义，不再要求重推公式；本次未扩读更深引用 | 具体场景实际DNC样本／时刻、两槽值及同帧绑定，不能混用不同采样时刻 |
| Clear(N+1)在Present(N)之后；清TARGET和ZBUFFER，D16无stencil，所封present参数无MSAA；Interval=0是DEFAULT，不是IMMEDIATE | Game.dll 1.27 D3D9帧尾路径，不外推KKWE | [Game n3§1/2](../../../war3dll/work44_v3_war3_readiness/notes/n3-war3-frame-endpoints-identity.md)、[10§5纠错](../../../war3dll/work37_native_vs_kaiju_render/docs/10-V3对比-2026-10-22.md) | 帧尾函数和语义已有，不重证；不由DEFAULT断言现场等待时长 | 本次实际backend／RT／MSAA、Present结果及rawRT的帧归属 |
| 环境固定功能雾与战争迷雾mask／四组材质替换分域，所封代码未交叉 | Game.dll 1.27 D3D9／GL对应路径 | [Game n3§1/5](../../../war3dll/work44_v3_war3_readiness/notes/n3-war3-frame-endpoints-identity.md)、[21§3](../../../war3dll/work37_native_vs_kaiju_render/docs/21-V3丝带与取证分工-2026-10-26.md) | 接受两系统定义，不再笼统索取雾的重新分类 | 实际场景开关／输入和未封更新点；不能将Game行为直接覆盖KKWE |

R3§4.3只在其已封有限静态指令范围未见139／141写入，**不是现场0，也不是已穷尽所有写者**。21§3的WEGeoset `FVF=0x112/stride32B`同样只承接汇总所指路径，不能外推全部消费者。静态已知仍不等实际HRESULT、输入流数值、FX历史或同帧像素已验。

## 汇总与旧代码快照的边界

21是汇总，不是本轮新增原机验证。[work45 A](../../../war3dll/work45_v3_consistency_audit/A-渲染-地形域.md)与[work45 B](../../../war3dll/work45_v3_consistency_audit/B-渲染-模型帧结构域.md)审计对象均为V3 **0.12／e97ac19**；其“当前代码”只指形成时快照。R3文字中cofactor／无条件normalize／额外背面灯等旧V3源码描述也不能原样套当前版本，不据旧文自动宣称当前缺陷。

**A-1维修前源审（HEAD 78616c9）：B的[专项源审](../tmp/r17-existing-evidence-intake-b-r0/audit.md)确认当时代码差异仍在。** 该快照的`terrain.go:328`已保存tag，`:354–357`仍按chunk首组取Opaque，`frame.go:65–78`消费该blend；当时既有测试也锁了全palette1唯一组Opaque。R11修tag不等于修blend。B仅承接work45§2.3限定KKWE排序路径的record+4规则；work45旧行号过期，核心源码线索在这次维修前源审中未过期，因此不再沿用21形成时的“未复核”。那次C只入账该结论、不改产品、不重新采原机像素；[B READY](../tmp/r17-existing-evidence-intake-b-r0/ready-r0.json)给出该次只读范围，旧行号与限制不作为本批维修后的当前源码结论。

该已封KKWE排序规则为record+4等于0取mode0，否则取mode2，分组也须尊重档位。A-1现已按[有限计划](R17-A1-PLAN.md)完成修复并通过[0.17.1集中验收](ACCEPTANCE-0.17.1.md)：CPU／race各8主16子、120×64单scene单copy Vulkan五点、HTTP单stamp＋Undo两新帧及完整7B／WPM通过；上述维修前源审保形成时事实。本轮没有重新取得原机像素，不把V3有限通过写成原机配对已验。无需用户重证该已封规则，也不将所有后续实现都阻塞在139／141动态缺证；完整场景和原机像素配对仍需用户数据。

第一批请求现收窄为KKWE实际139／141及继承来源、未闭PRE2 VIEW↔灯域传输，以及具体场景所选属性／矩阵／材质灯值、clock／RNG／出生World历史和同帧rawRT／Present绑定。允许先补关键项；原机gold在V3比较前冻结，不从V3 got回填。用户负责新取证，代理消费指定已有报告与交付证据。
