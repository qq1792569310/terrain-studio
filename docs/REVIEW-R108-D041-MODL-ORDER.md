# R108：D041 MODL读序审查与候选撤回

2026-11-04。本轮为失败候选收口，不是渲染修复验收；唯一当前状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。[原计划](R108-DOODAD-DECLARED-VISIBILITY-PLAN.md)正文按形成时保留，仅末尾追加更正。

## 字节与消费者更正

[根对原字节的读序记录](../tmp/r108-doodad-visibility-20261104/modl-layout-r0.json)来自交付的1324B D041模型，MODL body+340起七float为`[1280,-1280,-1280,-1280,1280,1280,1280]`。

既有[MDX reader](../internal/war3/mdx/mdx.go)先Radius，再Min(344..352)、Max(356..364)，故实际Radius1280、Min(-1280,-1280,-1280)、Max(1280,1280,1280)，盒正序。交付dump `evidence/2026-11-04-r107-d041-cull-chain.txt:828`的MODL_reader先`8AE920→+928`，再`8AE940→+904/+916`，与V3同序。

11把首float当MinX；据此形成的“反号盒／当前四比较TTFT拒D041”结论撤回。普通CDoodads可见列表声明盒门的静态存在不受此纠正推翻，但它不能证明本场黑面由该门造成；09／10部件byte也不能单独证明列表成员。用户ANALYSIS及外部11均不修改。

## 实际检查与失败范围

CPU r0来源`72de5aff348571706dd563bfdc1b813a7e652287`，A两父／B三父通过；C两个完整父失败，原[日志](../tmp/r108-doodad-visibility-20261104/cpu-r0.jsonl)保留。

C两测试窄修后，r1来源`f162a1bdd4d10cf51f15ac083dd3014503e23232`，[复验日志](../tmp/r108-doodad-visibility-20261104/cpu-r1.jsonl)为旧R30完整父通过，新冷父仍在公开Prepare前报“对象D108/0影子类型未知”。将数值型doodad shadow的`0`改为`_`不合法；不改产品宽容坏输入，候选撤回后停止继续修／跑夹具。

[实际图像拒收](../tmp/r108-doodad-visibility-20261104/visual-rejection-r0.json)来源72de：正式构建ready／exit0、两来源守卫true，根亲看原刷刷刷6146摆放的[一PNG](../bin/0.17.52/acceptance/r108-doodad-visibility-r0/formal-original-lit-right-lower.png)，黑覆盖仍在，未达接纳门；Dalaran对照未跑。构建成功及分层CPU通过均不冒七父全绿、效果通过或原机像素。

## 撤回与边界

根已以[43cecb839037bd9aa6a75e099c6d3acd47d08816](../tmp/r108-doodad-visibility-20261104/rollback-r0.json)将17Go恢复`d6f6cb7e74891b23b4904db73411e2d009134863`，含产品目录／脚本／依赖与pins的差异为空。候选完整源f162保留在`codex/r108-doodad-unaccepted`，8bbb测试修正只在候选历史，主线R30旧原文已还原；失败原件保留。

候选PID221320已精确EXE停止，其60657685B自有base已清；旧331044的base按原停机回执清理，七新GoWork已清。A／B／C实现WT已归档移除，本维护WT待根合后处理；旧六处残留／暂停WT／nul保留。

[恢复预览](../tmp/r108-doodad-visibility-20261104/accepted-preview-r0.json)使用已接纳正式actualsource`0f692e2b66c874b55410f65cbac05e0fcb4b05af`，PID324812、6146摆放、正常Presented／renderError=null／paused=false／Save0，无新PNG，不冒本次新图亲看。完整收口见[根汇总](../tmp/r108-doodad-visibility-20261104/verification-summary-r0.json)；本维护不运行Go、格式、测试、构建或产品。

仅删除INTERFACES／D-01的本批active合同，旧已验合同保持；原计划只作日期追加，不回写历史验收。不隐藏具名对象、不改作者／纹理／深度／排序，D041未修，整体渲染目标继续。

R107产品从未实施；根已确认回撤后产品Go与d6相等，可按原来源身份接续既有baseline，不因本次失败候选强制重复无关测量。无新性能／race／整仓／大GPU／保存冷开验证，原图只读、Save0。
