# R94 SPN出生动作索引0修复计划

2026-11-04，基线a94e151f72eeccf5b8d39ae3477bca05e062d8ca；根已审定并授权C七件整批实现，完整产品／测试接线待根集中验收，不预填通过。实际正式仍3f3a432／0.17.52、FW7bcb／libs14ec及PID324044，维护不重挂来源；阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 已证错误与最小产品

[work37／445](../../../war3dll/work37_native_vs_kaiju_render/docs/445-R141-SPN矩阵来源.md)及[449](../../../war3dll/work37_native_vs_kaiju_render/docs/449-R145-SPN序列0与销毁时机.md)明确SPN调用`sub_6F12FA70(child,0)`，是序列数组索引0，不按名或随机。当前Game共同default先取首compiled、再按名Stand覆盖；modelPlaybackDefinition对GEOS／PRE2／RIBB／ATCH／PREM／LITE／EVTS沿同一metadata。

`event_runtime.go`的SPN出生却把defaultSequence写入模型与anchor，finished再按此序列的End计算寿命；索引0为Birth、Stand在后时会同时播错动作和多活／早退。RIBB首次publish也借m.sequence／sequenceStart作seek，因此不能只测mesh。

唯一产品改动为SPN birth就近选择有效索引0，现无有效序列default=-1仍保持-1／零跨度的一帧静态政策；所选值同步给m.sequence、sequenceStart和出生anchor，仍走原sequenceByID校验及finished。全局metadata默认、普通／岸浪／附件自己的默认动作、PREM粒子随机动作均保持，不改NodePose／采样／退休算法、Key／ABI／预算／随机序／renderer／公共字段。

## 全批七件白名单

- 产品：`internal/app/event_runtime.go`。
- 新测试：`internal/app/event_spawn_sequence_r94_test.go`；现测试：`internal/app/component_publication_r92f_test.go`仅SPN子例从错误Stand／Sequence1预期改为索引0对应的独立源值，普通与附件仍断Sequence1，原失败零接纳／退出断言保持。
- 文档：本计划、`docs/CONSTRUCTION-PLAN.md`顶部、`docs/INTERFACES.md`当前provider时钟合同、`docs/RENDER-BEHAVIOR.md`当前SPN选择段。旧计划／验收／gold不追改；PREM完整ownFX树及多层视觉EVTS只归档，不并产品。

## 独立输入与限定验证

新完整父`TestR94EventSpawnSequenceZero`以公开Game编译的索引0!=Stand源锁动作与不同跨度寿命；用GEOS＋PRE2、纯RIBB、GEOS＋PRE2＋RIBB三个复用源变体及现无SEQS树，不为七类各造镜像输入。RIBB保原迟帧，核首次publication的索引0 seek、共同pose／快照／提交名单，pause／reframe不重积分、按索引0退休、旧包只读稳定；无SEQS保原出生即发布与一帧退出。LITE／EVTS由R92f两序列SPN子例直接覆盖，ATCH／PREM沿下列旧父。expected取独立源值，不从got回填。

根集中CPU固定七完整父：

1. `TestR94EventSpawnSequenceZero`
2. `TestR84EventCrossingSpawnSplatPauseSeekHideReframe`
3. `TestR79bEventSpawnChildOwnEvents`
4. `TestR88bEventSpawnRibbonChild`
5. `TestR92dEventSpawnPREMChild`
6. `TestR92eEventSpawnAttachments`
7. `TestR92fVisualProviderPublication`

B复用现一图MPQ／capture工具，独立冻结子索引0 Birth红、第1条Stand青及不同跨度；根先用旧3f正式EXE重现错色，再用新正式构建核真实新帧与生命周期。实际source、Doc／revision／camera／environment／simulation和完成receipt保源，由根目视，不用统计代画面；其它provider由CPU分层，不冒七类全部实际或原机像素。原图及实际会话Save0。

根scratch≤128MiB、C／B各≤16MiB，bin沿0.17.52；新GoWork只本轮槽并由根集中清理，旧6处拒绝残留、暂停wt、??nul和无关改动保持。无race／旧大GPU／全仓／独立性能／保存矩阵；不改pins／版本／GC，不访问config或算文件hash，不派生／原软件取证。C仅三受改Go一次full22／off格式及实际go env，计划与完整实现保存第一待验检查点，CPU／产品／HTTP由根集中，限定验收另存。

2026-11-04 C第一待验记录：三受改Go唯一一次gofmt退出0，实际go env退出0，22项seed逐项完整继承，仅改本轮TMP／TEMP／GOTMPDIR。GOENV空、GOWORK／GOTELEMETRY off、r76实际TEST目录，GOGC／GOMEMLIMIT未设；执行WT原件在tmp/r94-c-format-r0，归档由根接续。未CPU／产品／HTTP，七父与实际新源仍待集中验收。
