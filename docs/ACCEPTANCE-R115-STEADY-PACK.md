# R115 稳态打包、目录借用与局部集合限定验收

2026-11-05；依据[总汇](../tmp/r115-steady-pack-20261105/verification-summary-r0.json)接纳当前单图FPS改善及削重改造；固定输入未见超出既有波动的持续退化，整体性能／编辑目标继续active。

## 实现、来源与正确性

- [计划](R115-STEADY-PACK-PLAN.md)锁13实现路径：A矩阵字节批写／局部空set、B保logical分片的compact打包／摘要批写、B2 token值借及首个新Source写前局部分离、C计量空set；不改数学／身份／费用／顺序／clock／shader／FW或公共API。
- baseline产品actual711e47a4ef9ebdd2ed0b52c71770d694d3712f12；中间candidate cd500e99e2dd098d00541e85764795bdc5c7ed68；最终产品actual69cf34efe52f4bf652882bebd3e85fca08aa5966。[build-r1](../tmp/r115-steady-pack-20261105/product-build-r1/build-result.json)ready／exit0、22,685,696B、source与runtimeSource两守卫true，.52／FW7bcb／libs14ec固定；维护HEAD不替EXE。
- [CPU整父并集](../tmp/r115-steady-pack-20261105/cpu-union-r2.json)为16完整父／38子、0FAIL／SKIP：原14父旧源9f80与cd500 pack父，后用69cf三父替原两父并新增R4，不是16父一次全跑或全在69cf重跑。
- [原pack夹具更正](../tmp/r115-steady-pack-20261105/fixture-input-correction-r1.json)：4／4按既有编译合同合法合并，未达到两draw断言；仅换等价4＋5三点strip取得真实两draw，全部oracle不变。原失败与更正保留，不写全批首遍通过。
- GPU实际cd500唯一TestR115ClassicCapturePackingGPU一父／45像素／一PNG首跑PASS；[事前预期](../tmp/r115-steady-pack-20261105/gpu-expected-freeze-r1.json)为两对象12run、logical2880／actual1440。69cf仅hash窄修，字节oracle／pack矩阵／shader未改，按此范围携证，不冒69cf GPU重跑。
- [hash窄修](../tmp/r115-steady-pack-20261105/lanes/b-hash-allocation-proposal-r0.md)保全部字段／raw浮点位／长度域／SHA；writer自有48B同步复用、u64[:8]与tokens12word块，PRE2局部h直接Write／Sum。[escape-r1](../tmp/r115-steady-pack-20261105/escape-result-r1.json)仅证旧48／1024／2304B临时块不再heap；writer逻辑+40B/个，非实测净省或整个hash零分配。

## 最终正常运行与编辑样本

[最终两对](../tmp/r115-steady-pack-20261105/comparison-r3.json)沿用711e两baseline，各10s预热／20s正常窗口，无pprof／强制GC；FPS按同Scene累计present差／实际时长计算，合计6.893274→9.737611（+41.2625%），不是TokenHz／scanout或GPU计时。

| 指标 | 第一对（candidate r2） | 第二对（candidate r3） |
|---|---|---|
| 正常FPS相对变化 | +41.96% | +40.56% |
| Windows Private相对变化 | -1.583% | -1.260% |
| Windows WS相对变化 | -1.588% | -1.488% |
| Open耗时 | 10.502→10.410s | 10.359→10.173s |
| fresh client总等待 | 2.265→2.218s（-2.075%） | 2.265→2.281s（+0.706%） |

每个原九点Undo之后同PID附五计时，不另加warm或PID；[r2](../tmp/r115-steady-pack-20261105/focused-comparison-r2.json)／[r3](../tmp/r115-steady-pack-20261105/focused-comparison-r3.json)中位如下，均保正负值：

| 指标（ms） | 第一块五暖态 | 第二块五暖态 |
|---|---|---|
| client总等待 | 2280→2296（+0.702%） | 2439→2376（-2.583%） |
| active client | 2078→2031（-2.262%） | 2157→2095（-2.874%） |
| server Queued→Present | 1753.275→1763.662（+0.592%） | 1815.499→1734.472（-4.463%） |
| Apply→Present | 1300.231→1344.418（+3.398%） | 1375.431→1336.401（-2.838%） |
| author | 343.537→311.925（-9.202%） | 347.392→340.066（-2.109%） |

- server／Apply及author均为每周期stamp＋undo合计；client总等待还含begin／end、HTTP轮询及Job后settled，不混成单动作或CPU耗时。[QoS源审](../tmp/r115-steady-pack-20261105/lanes/c-edit-qos-review-r0.md)未证追最新动画或主owner长锁，未为过门改harness／调度或限帧。
- Private／WS只是自然点小降，不承稳态净驻留；Open差值小，不报明显加载改善。编辑样本有限且仍有正向等待差，不承全部地图／编辑均不退或统计显著性。

## 中间结果、图像与收口

- cd500[原两对](../tmp/r115-steady-pack-20261105/comparison-r1.json)原封保留：FPS约+40.7%／+41.25%，合计+40.973%；fresh client2.265→2.391／2.406s（+5.56%／+6.23%），不被最终结果覆盖。
- cd500五暖态[r0](../tmp/r115-steady-pack-20261105/focused-comparison-r0.json)client中位+6.974%／server+1.11%／Apply+4.66%／author-1.16%；[r1](../tmp/r115-steady-pack-20261105/focused-comparison-r1.json)分别-1.394%／-2.27%／-.87%／-3.59%，方向mixed，全部保留。
- [目视记录](../tmp/r115-steady-pack-20261105/visual-review-r0.json)：根亲看1GPU＋3原图PNG（含69cf r2，为保同r0编辑时序追加capture），无明显恶化，D041黑覆盖仍在，不冒原机配对像素或其修复。
- [保留预览](../tmp/r115-steady-pack-20261105/kept-preview-r0.json)actual69cf／PID328728可见播放、renderError null、base保留／Save0；标题11.2仅瞬时值，Undo后仍“*未保存”，不替正常均值或作者clean。
- [清理](../tmp/r115-steady-pack-20261105/owned-cleanup-r0.json)：根已清6停止base／15新GoWork／7开发WT，NoForce且无重试；round73,790,969B＜256MiB，owner16MiB。当前第8维护WT待根合后处理，旧WT／六残留／nul／用户文件与原图保护。
- Go／格式沿原22env、GOENV空／GOWORK与telemetry off及r76实际目录，GC策略未改。本维护仅三docs静态链接／暂存检查，无Go／产品／HTTP／清理；未race／整仓／额外GPU／原机取证／Redo／Save冷开或GUI矩阵。
- 本轮限定接纳单图FPS与去重复改造；下一步继续加载／内存大头及编辑等待，不把自然内存点或本轮覆盖写成整体目标完成。
