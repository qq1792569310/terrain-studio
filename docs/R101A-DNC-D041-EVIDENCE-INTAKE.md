# R101A DNC／D041补证入账与域归属更正

2026-11-04。基线`b5929e4d330a00bd069a7adc540e6965ed51c0fd`，仅说明性维护，独立于R101产品计划提交；不改变R101范围、接口／D-01或R99已验产品。当前阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 来源

[专门源审原件](../tmp/r101-fx-local-lights-20261104/lanes/d041-dnc-review-r0/source-conclusion-r0.md)已归档，对应用户09与TXT均未跟踪：`work45_v3_consistency_audit/09-D041与DNC复核及其他静态项-2026-11-04.md`为40923B、mtime UTC2026-11-04T02:35:20.2988865Z；`evidence/2026-11-04-r101-dnc-d041.txt`为80064B、02:35:24.8396177Z。研究HEAD23b31900不能单独绑定，按路径／大小／mtime保存身份，不计算文件hash。

## 四项有据更正

| 项目 | 新事实、撤回与当前边界 |
|---|---|
| DNC mode1 | 87DCE0在mode1跳过3×3修改，仅清平移；77F1D0的方向支经780200(1)后得到{-m6,-m7,-m8}。R99形成时“正文缺／去保t未判”缺项现关闭，07必须补父平移的推断撤回；维持R89b，不新增一般DNC产品变换。 |
| KKWE field5域 | 5AF330按key命中field5 cube的分支属于相机记录：对象+158h是key，manager+144h/+148h是124B记录目录，构造／Camera字符串／field5用于相机模型缩放闭链。撤回R100把该主支推广普通DOOD／D041及其producer、scale烘焙前提，不能再以field5推D041与XYZ无关。 |
| 普通LITE资格 | 既有13D9C0 writer与831740 reader已闭`GxuLight+4=(LITE.type==0)`；type来自LITE首dword，非AttenuationStart。可供下一轮纠正全点光政策，不扩本R101 FX受光产品或本轮验收。 |
| R99正式相机 | 09称相机未记录有误。[原正式票据](../tmp/r99-dynamic-uber-light-20261104/visual-product-r0.json)绑定actual899401／PID326156、Doc341e00c34a28e11e9f5ceeb6ac0f087e、Cam2／Sample12，并存同rev camera。旧R100也叫cam2，但Eye／Target不同，不能代入。 |

R99原相机为Eye=(11000,-16592.255224795947,7603.616189811524)、Target=(11000,-13000,-100)、Near16/Far30000；旧R100 r2为Eye=(11000,-17800,6680)、Target=(11000,-13300,-120)。只纠正来源，不重算投影、不新采集，也不把R99 V3票据冒KKWE参考帧。

## D041保留范围

566480的局部盒×有效XYZ scale＋原点及0.1长宽比修正规则保留；按09普通doodad归基类／fallback域，缓存生产者未找到仍是负结果，不升恒0或据此断言参考帧已被剔除。[R100](R100-D041-EVIDENCE-INTAKE.md)只追加本次域归属更正，形成时记录不重写。

[现行D041需求](D041-NATIVE-VISIBILITY-REQUEST.md)去掉相机field5 producer／scale这一错域前提，仅保原参考帧同普通实例／节点、实际部件可见byte与真实提交边界。D041仍未定因，不授cull／隐藏／作者／深度或priority改动，不新增动态采集、用户缺证清单或整树调研，其他渲染覆盖继续。

## 执行与来源边界

本次仅消费指定已交源审，静态核受改链接与四文档暂存；不Go／测试／build／新frame／产品／HTTP／原PE客户端取证，不访问配置、计算hash、清理或派生。专门只读WT已由根归档移除。

实际正式仍R99 `899401bbb34e0b72f6d1e79b642acf5fc4f05934`／0.17.52／PID326156，FW7bcb／libs14ec不变、原图Save0；R101实现／验收状态保持，不以本维护HEAD替代EXE。旧6处GoWork拒绝残留、暂停WT与nul不动，整体目标继续。
