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

## 2026-11-04追加：10动态报告与已交Game字段

[最新专门源审](../tmp/r101-fx-local-lights-20261104/lanes/d041-dynamic-review-r0/source-conclusion-r0.md)对应09重交41544B／mtime UTC2026-11-04T03:14:27.8129134Z，及10《动态取证进展》10153B／03:14:19.2650553Z，按路径／大小／mtime绑定、不计算hash。指定rpm目录只有六件py、无可复读JSON／TXT；以下采纳用户RPM动态报告层，不冒本代理独立复读原输出，也不因此恢复已交字段请求。

Game PID330340四对象共享D041 CModelData0x36794DA0，按位置匹配DOO行559／759／2016／6019；这些是匹配标签而非原生对象序号。6019对象0x42604220实矩阵含52／-14／61.6924及对应平移，支持该实例4×DOO有效变换；不把其他三实例也写成矩阵实测，不据邻近+0x38的4.0独自闭DefinitionScale生产者。

6019 CModel0x42604264的count2：两部件可见byte均FF、两gate均0，骨0=7F／骨1=FF均非零。关闭该Game实例／矩阵／部件／骨字段缺项，不再索取这些byte，不以它们为0解释此快照被拒；不外推KKWE参考帧、所有帧或全部FoW资格。

两部件“已入队／Game会画黑面”只能写为快照值代入1375C0／1387E0后的静态条件推导；没有实际queue／DIP／最终像素现场，不升为已观测提交。这个层级限制不触发新动态采集或用户缺证清单。

KKWE原参考域仍未定因，不授cull、隐藏或作者／深度／priority改动，其他覆盖可独立推进。重交09中的Game部件byte待采句被10关闭，相机未记录句仍沿本页前述R99票据纠错；mode1／field5域／LITE来源不重做。前文与旧报告保形成时来源，本追加不改已封R101验收／产品或当前EXE来源，只收缩[现行需求](D041-NATIVE-VISIBILITY-REQUEST.md)。
