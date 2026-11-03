# 当前渲染错误调查与优先级

2026-11-03。用户最新顺序：修渲染错误→补未完成可见渲染覆盖；性能只在修复／实现中穿插，不继续独立深挖。唯一当前阶段见[施工表](CONSTRUCTION-PLAN.md#当前状态)，本页记录用户问题及已证修复／未决范围，不自行授予新产品修改。

| 用户指出的问题 | 当前证据 | 当前调查职责 |
|---|---|---|
| “一起刷刷刷”地图右下水面下似乎缺地面 | [R91](ACCEPTANCE-R91-GEOA-STATIC-WIRE.md)已纠正D03W的静态GEOA源颜色；正式三同机位图根已看，棕面恢复蓝色，地板／圆盘可见，整体接近[用户无灯KKWE参考](../tmp/截图/) | 本场颜色差异形成限定验收；不外推全部水depth／alpha或全种类渲染正确 |
| 下方一颗超大树 | [R90](ACCEPTANCE-R90-DOODAD-DEFSCALE.md)已纠正doodad的ddes字段；D01H原定义=.1而旧Profile=1，解释十倍比例错误。根看三同机位图，异常高棕榈不再，南侧巨岩／棕榈整体尺寸接近用户正下参考 | 尺寸字段修复已形成本场限定验收；未冒逐像素或全种类一致 |
| 建筑黑矩形 | R91同场仍有差异；已锁D041／slot6019固定黑alpha遮罩，源BLP与材质NoDepthTest／priority均与现已交KKWE／Game原体一致 | 与用户参考的可见差异未决，不称缺纹理或深度bug，不盲改Depth／priority或隐藏对象 |

当前[固定成员probe、同机位state及raw](../tmp/render-compare-20261103/)由根只读取得并读图，不是新增原机取证，未修改原图。

| 已查范围 | 目前已证／已排 | 仍待追，不列确定主因 |
|---|---|---|
| 水下ground与作者落点 | 三cell原7B／W3E高度与D03M的DOO.Z吻合误差＜0.05，所查点无ramp／boundary／special／cliff；但[D03M实读无GEOS，是效果源](../tmp/render-compare-20261103/basin-model-source-r0.json)。scope内383水与地表块均入选且无render错 | 高度吻合只证作者落点，不证明圆盘面或实际水depth；块入选不等实际绘制闭合，B继续核真实消费者 |
| 水alpha | 冻结W3E／XSha推算首圈alpha上限3.92%，global白；R91没有修改普通水表／参数 | 实际GPU顶点／绑定尚未独立核，不能把推算当产品实测；本次棕面源已定位D03W的GEOS，不由此补证所有水alpha |
| D03W静态颜色 | [正式561图像与同源独立诊断](ACCEPTANCE-R91-GEOA-STATIC-WIRE.md)分别证明可见棕面转蓝及CPU提交包packed唯一bf6389c9；三slot／同captureIdentity对照吻合事前expected | 不是独立GPU值读回；旧4c531的r1去普通water后棕面仍在，不能把此修复误记成普通水参数调整 |
| 树尺度 | 早期四代表MDX均Bone1／Helper0／HANIMfalse且无KGSC，不属R76；D00P／D05Z／D013／D012及后续D06O均不是最终D01H证据。R90实际API D01H DefinitionScale=.1／Readytrue／Error空与原W3D ddes=.1吻合，根同场图像确认异常尺度消失；R91南侧图保持修复 | [原字段与图像证据](ACCEPTANCE-R90-DOODAD-DEFSCALE.md)仍按4c531保存；R91图像按561另存，不重挂旧API来源 |

前期资源消费链已见：[Lgrd地图纹理](../tmp/render-compare-20261103/lgrd-source-r1.json)解码透明近黑；[D079单TGA](../tmp/render-compare-20261103/d079-texture-source-r0.json)绿青石纹正常；实际index39的[Water39.blp](../tmp/render-compare-20261103/water-frame-source-r0.json)从war3.mpq解码为蓝色（meanRGB 105.49／117.99／183.65），但旧产品棕面尚未归属draw。后续实际GEOS像素命中与去普通water的r1已把该棕面定位到D03W，R91修的是静态wire RGB→typed BGR入口，未改纹理上传、普通水表或参数。

[D041原体复核](../tmp/r91-geoa-static-20261103/lanes/rect/d041-native-state-review-r0.json)确认KKWE与Game两端都支持Shading0x40→disable4→ZFUNC ALWAYS、PriorityPlane signed升序；D041材质及黑alpha贴图本来如此。该结论不抹去当前可见差异，后续须核实际native提交，不能凭黑矩形直接改深度或priority。

修复目标是在保持水、地表与对象真实覆盖的前提下闭合可见错误，不以隐藏对象、降低效果或修改原图消掉问题。R90只改定义比例字段，R91只改静态wire入typed颜色归一化，DOO比例一次乘法与作者数据不变；剩余差异须有具体调用链及同场证据后再审最小修复，不从观感直接认定漏几何或材质根因。

参考为KKWE无光照截图，按实际视角与适用范围消费；[R86ax同机位对照](../tmp/r86ax-static-node-20261103/visual-r0.json)只说明旧优化前后整体相近，不是渲染正确性oracle。[R90图像](../tmp/r90-doodad-defscale-20261103/visual-product-r0.json)与[R91图像](../tmp/r91-geoa-static-20261103/visual-product-r0.json)分别承尺寸和静态颜色修复；各版本保实际来源，不冒原机配对／全部渲染覆盖或全部视觉问题已解决。

不把work72旧建议／推测整体转成已确认必修；LRU等旧性能候选归历史，不列下一批恢复项。修复当前错误后再排具体未完成可见覆盖，性能在相应修复和功能中穿插，目标继续进行。

本页无新增代码／接口／测试／性能或保存矩阵，不重做根已看的参考图、不启动KKWE或原客户端取证。原图只读Save0，config任何访问、文件hash、旧wt清理与跨owner写入禁止；新产品与验证须按实际修复范围另授。

## 2026-11-03 R92及D041冷Z补记

[R92限定验收](ACCEPTANCE-R92-SLK-FORMAT.md)actualsource7be5ed84补F／C坐标继承，真实冻结C813表解析50行、DHLB 19项独立字段全等；受控r1把UBR／SPL空间分开后，根实际看见大白方与红小方。r0仅计数通过且重叠区分不足，原件保留；不把受控draw外推原C813整图事件覆盖。

同source正式原刷刷刷6146 placements三旧机位图已由根查看，R90尺寸／R91蓝面保持，黑矩形仍在，原图Save0；旧R90／R91报告及本页上述形成时证据均不重写。

[D041 cold-Z闭合](../tmp/r92-slk-format-20261103/lanes/d041-visibility/cold-z-closure-r1.json)及[flags／作者记录](../tmp/r92-slk-format-20261103/lanes/d041-visibility/flags-and-cold-z-r0.json)给出所查H7各角=118，与DOO.Z吻合，仅排除该位置的冷Z解释；未改产品，不由此证明实际native提交／深度全部正确。可见黑矩形差异继续保未决，不盲改Depth／priority或隐藏对象，不阻塞后继覆盖建设。

## 2026-11-03 V2剔除线索静态补记

[指定V2线索与当前V3链复核](../tmp/r92-slk-format-20261103/lanes/d041-v2-cull/source-closure-r0.md)已静态排除同因：V2指定修复针对renderer XZY bounds再次换轴；当前V3主GEOS同帧renderer box直接乘冻结VP，顶点与盒对应同一P·G·p，没有该重复XZY路径，地形native bounds也沿匹配的逆变换／筛选链。

D041已有实际run证据，本次静态排除不等全部剔除／深度或原机像素通过，未独立反汇编SPV，也没有产品改动。D041与用户参考的可见差异仍保未决；不因此新增cull变体、改NoDepthTest／priority或隐藏对象，不重写旧形成时证据。

## 2026-11-03 D041上传前输入与原生球测试增量

[实际输入对照](../tmp/r92d-spn-prem-20261103/d041-input-review-r0.json)来自source96ffb83＋ignored overlay／productBase1b3，非R92d正式e0a；同Doc5df30acab6f09f408502fead734837d8、textureKey6e428434…efa634关联selection／upload／capture。所选地图`TerrainCopy/038e33308d099eaa5f810703.blp`、flags2／source0、9级mip、15个RGBA采样点及纹理选项与事前expected全等，differences[]，根看同机位黑块仍在。只排上传前CPU输入候选，不冒GPU读回或native像素。

[已交研究精确检索](../tmp/r92d-spn-prem-20261103/lanes/research-leaf/closure-r0.md)修正旧“137EF0仅拾取”概括过窄：已有到0D2060的六平面球测试、Sprite／CSpawn更新路径；尚未闭到D041普通实例最终draw资格。KKWE566480已有前段与完整566440有效scale helper，仍缺尾段及cached bounds writer；不把静态球测试、scale函数或SEQS声明候选写成真实cull修复。

后续只列[三项精确原生需求](D041-NATIVE-VISIBILITY-REQUEST.md)：参考帧实际提交／最后拒绝门，137EF0结构+32／+52／+56来源及普通draw连接，566480尾与cached bounds生产者。已查研究Git23b31900与散落facts，不重索整套深度／priority／时钟或原机预检；新一手事实由用户取得，代理不跑原PE。D041保持未决，不阻塞其他可见覆盖建设。
