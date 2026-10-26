# R19对象回调消费域纠错与静态验收

2026-10-27。**撤回“原history在调用内刷新terrain layer0，而V3延至维护M”的已证差异及据此提出的即时层0方案。** 根审定的[A完整消费者补充](../tmp/r19-history-a-r0/immediate-cell-domain-r0.md)、[结构事实](../tmp/r19-history-a-r0/immediate-cell-domain-r0.json)与[READY](../tmp/r19-history-a-r0/ready-cell-domain-r0.json)确认：CT523是传给callee的manager this指针，54A650直接访问对象桶和392B对象并作条件虚回调，没有地形细格循环。完整调用副作用仍UNKNOWN，不能反称完全没有WPM影响。

这是证据消费语义的纠错与静态维护，不是R19产品实施或新版本。最新有限已验仍为[0.17.2](ACCEPTANCE-0.17.2.md)，其实际CPU／race／HTTP／保存结果保留，重新限定为V3正向高度保暖WPM兼容行为；原生layer0等价尚未证明。完整产品目标仍在进行。

## 实际证据及适用域

本次消费既有WorldEditKKWE附件与项目源码事实，由A有限复核、根源审；未运行War3／KKWE／IDA，未重新采集原PE或现场数据，不以Game-only资料外推KKWE。C消费A／B已封文字，没有沿附件重新调研。旧文件中的历史hash说明只保形成时身份，不重新计算或作本轮守卫。

| 已封事实 | 直接锚与可用范围 | 不能推出的结论 |
|---|---|---|
| 608AC0先test8014，再把CTerrain+0x82C即CT523载入ECX，非零才调用54A7D0 | [n4-14已有ASM](../../../war3dll/work43_v3_kkwe_readiness/ida/n4-14-halo.txt)，608B29..608B4D；CT523是callee的manager this | 不能把CT523命名为层0开关，也不能由入口门推WPM层消费者 |
| 103不命中8014，104及回放归一8100命中 | [R18入口复核r1](../tmp/r18-current-audit/root-coordination/session-r0/attached-history-review-r1.json)的入口／指令事实保留 | 算式只界定具名对象入口，不能单独授予正向或历史的terrain layer0策略 |
| 54A650另查M[39]，通过M[40]的16B桶、M[42] stride与M[24]的392B记录数组遍历 | [完整leaf原文](../tmp/r2-20261023/a-edit/leaf-54a650-r0.txt)，37–40、61–94行；地址54A659..54A673、54A725..54A7B4 | 对象桶号不能当cliff ChunkID或WPM细格号，不能把此循环解释为整chunk地形重算 |
| rect先±1粗点／±128世界单位扩张，两个向量经60D7C0 | 同leaf的41–58行／54A679..54A715 | 60D7C0完整body／边界常量未闭，实际桶坐标、clipping和桶尺寸UNKNOWN；不是已证±4细格、9×9框或incident chunk集合 |
| 对象+135 bit0与+88同时符合时call虚槽+360，回调后重读桶count，无全矩形对象去重 | 同leaf的61–94行／54A725..54A7B4 | 不保证回调集合非空，也不证明全部回调的层／计数副作用 |
| 特定0x76F5F0表slot90／0x76F758映射54A1B0 | [既有vtable表项](../tmp/r2-20261023/a-edit/vtable-pathing-xrefs-r0.txt:3)、[54A1B0叶](../tmp/r2-20261023/a-edit/leaf-54a1b0-r0.txt)，15–40行／54A1C9..54A27B | 只对该表成立，未取得现场类／构造归属／实际vtable桥；不外推所有对象 |

54A1B0可见对象相关状态、资源和荒芜重选语句；[56B4E0已有包装](../tmp/r2-20261023/a-edit/leaf-56b4e0-r0.txt)转调56B380／56B540。更深副作用与其它虚槽本次没有展开。**直接对象域已证、完整WPM副作用未证、原terrain layer0即时刷新推论撤回**，三者不能合并成“已证绝无WPM副作用”或“完整history已同构”。

## 对R18与原R19候选的处理

R18保留以下实际行为层证据：

- [CPU最新归并](../tmp/r18-c1-root/coordination-r0/cpu-latest-union-r0.json)是原27主加定向修2主，29主45子、0skip；[race首次运行](../tmp/r18-c1-root/race-r0/summary.json)29主45子、0skip、无DATA RACE，没有重新整跑CPU29主。
- [主HTTP](../tmp/r18-c1-root/http-main-r2/result.json)四图／Save2和[新PID冷读](../tmp/r18-c1-root/http-cold-r0/result.json)Save0／PNG0、暖P0／刷新P1／冷PC／原盘D0分域仍成立；四图由根实际查看，H与HR直接PNG正文相等。完整写集、成员／metadata审计与全部失败原件保留。
- 计划＋实现来源ef07aec、修复＋验收检查点e4e8dad；实际EXE仍是[product-build-r0](../tmp/r18-c1-root/product-build-r0/build-result.json)的EF07加构建时三项dirty，20402176B、mtime UTC ticks639286338265074196、CLI／PE0.17.2。新纠错提交不能冒成旧EXE构建来源。

R18代码抑制V3正向高度即时terrain重算及延迟新增pathing请求，这是已经测到的兼容行为，不再称“已修正原生误刷新”。V3 scheduled历史在M后刷新是当前源码与测试事实，但原消费者没有证明同层操作，二者不能立为已证原生时序差异。原history即时层0方案移出当前待办，不冻结实施、不增加历史字段／预算或新增端点。

旧A／B／C三件审计、C的≤81小摘要候选、R18工具／输入／gold均保封存原件。Job.Delta可以稳定保存作者返回的变化集，这只是V3验收机制的可行性；**它不证明原机应当产生哪类WPM变化**，不再作为native修复依据，也不继续生成该方案的金值或工具。

## 对象模型链的已完成源审

根已审定[B对象核查](../tmp/r19-object-b-r0/audit.md)、[findings](../tmp/r19-object-b-r0/findings.json)与[READY](../tmp/r19-object-b-r0/ready.json)，不是尚在施工的模型重选任务：普通显式Definition变化沿既有source／sampler／token接线，PRE2／RIBB随真实对象事件重绑；每帧LUT有独立消费者；special沿固定资源池／小目录／Build发布。各链不能互相代证。

当前V3没有表示“普通对象按terrain／blight自动换另一模型”的选择器，但原392B对象类型与普通DOO／category-C的桥仍UNKNOWN，不能据此立确定bug。**确定产品修复写集为空**；下一候选仅是有限类型／selector对应裁决，未授权自动模型重选、WPM即时或其它产品施工。不追加现场数据需求，也不把这些UNKNOWN设成整个目标的统一阻塞。

## 本次静态范围与构建边界

跟踪范围只有本报告及AGENTS／README、CONSTRUCTION／PROTOCOL／RENDER／INTERFACES／EDIT-SAVE、R18计划和0.17.2报告十份文档；A另按根独立授权仅改`cliff/topology.go:1327`一行注释，明确V3兼容策略。其[静态READY](../tmp/r19-history-a-r0/comment-correction-r0/summary.json)证明全文严格仅该注释替换、两份Go parser通过、跳注释后完整12547项token（含EOF／自动分号）逐项相等、gofmt-l为空；没有产品类型或功能运行，C不重复执行该诊断。

R18最终记录的2103项路径／大小／mtime保持仅适用于**当时验收形成时点**。本次topology.go由44431B变为44446B、mtimeNS为1793045674195877000，不能将旧元信息守卫表述为当前全保持；完整非注释token未变，旧EXE不重建、无版本代码变化。旧输入／gold／运行日志仍保原件，本次不做功能／类型／产品回归。

本次纠错与静态验收由根按同一检查点保存，具体提交见Git日志，未知提交SHA不预填。文件守卫仅路径／大小／mtime及源码／diff，未计算文件hash；附带汇编按需复核许可与用户负责一手新采的分工保留，取消的预检不恢复。
