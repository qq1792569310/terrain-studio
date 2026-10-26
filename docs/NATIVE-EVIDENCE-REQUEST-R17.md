# 原机数据需求：仅补尚缺的KKWE现场事实

2026-10-27维护：最新有限已验为[R21／0.17.3](ACCEPTANCE-0.17.3.md)，0100维护闭环已完成；本页只保R17已经提出的现场／配对缺口。PREM四段和CT523最小挂接见[R20归档](NATIVE-EVIDENCE-REQUEST-R20.md)，本次不追加／重复请求，不重问已有0100门／low6／Build清位、六FVF／DNC。规则附件可按需只读复核，原软件一手新采仍由用户完成，取消预检不恢复；未知缺口不把完整目标统一置为blocked。

2026-10-26。用户指出的work37／21及其直接引用已封报告确有可复用结论，已见[证据入账表](R17-EXISTING-EVIDENCE-INTAKE.md)。先前清单混合了静态已知和运行数据，现删除重复请求。原软件新取证仍由用户取得；代理只读消费指定已有报告、规则附件和交付证据，不自行读取或启动`E:\xlik\vendor\WE`，不恢复取消的原证／隔离／D3D8／driver预检。R16／0.17.0成果和总产品目标保留。

## 已有，无需重做

- 139／141／143／145／147枚举语义及147≠167纠错；Game和KKWE各自已封的材质来源分支。
- Game 1.27 D3D9／GL的CPU刚性单矩阵／顶点、完整六项FVF／stride、唯一WORLD与TEXTURE0/1分域；同KKWE已封的单／多组normal消费路径。
- 已封DNC Terrain／Unit两槽与水色链、Game帧尾clear／Present／D16／无MSAA／DEFAULT0≠IMMEDIATE，以及环境雾与战争迷雾分域。
- [22／n10补充入账](R17-EXISTING-EVIDENCE-INTAKE.md)：Game 1.27 D3D9八槽SetLight／LightEnable、145／147按FVF-DIFFUSE同切，以及PRE2常量+Z／RIBB缺normal默认+Z；不重复索取Game这些静态端点，也不采未校核的141默认值当现场事实。

这些静态协议按各自PE／后端／factory使用；不请求重新推算法、完整FVF表、DNC公式或帧尾函数，也不把“字段语义已有”充作现场取值或像素已验。

## 优先补两项

1. **KKWE实际draw有效139／141。** 给出具体适用PE／factory、draw边界上的AMBIENT／COLORVERTEX实际值及写者／继承来源。无法闭合就标UNKNOWN；R3有限静态范围未见显式写入不等于0，Game结论不能代替KKWE现场。
2. **KKWE对应FX提交到灯域的实际传输。** 不预设VIEW为原生normal；Game的PRE2常量+Z／RIBB默认+Z端点已有。只补目标KKWE factory的实际normal／有效WORLD、VIEW、Light、Material与draw137及继承来源，缺证标UNKNOWN；可先交关键传输事实，不强迫全包。

## 后续配对像素所需的具体场景数据

第一批仍选Classic单组／多组、PRE2 VIEW与RIBB WORLD；lit／Unshaded对照、非白材质／纹理、非单位缩放和两组非轴向相机，有限可区分组合即可，不要求全状态笛卡尔积。地表（含overlays）／崖坡／水及Terrain／Unit灯域留下一批，总目标仍为七类。

- **本次实际输入与draw。** 引擎／模块、后端／adapter及路径／大小／mtime；所选map／MDX／纹理／DNC／quality／mip来源。只需具体场景选中的FVF／stride／indices、实际position／normal及缺省、packed色／UV／顶点矩阵／W/V/P/viewport、Material／启用Light及相关137／143／145／146／147／148、blend／depth／cull／fog／stage／sampler实际值与HRESULT。保SetLight／SetTransform顺序和未知项，不再重推全表或算法定义。
- **本次时间与FX历史。** 同帧sequence／FrameMS／GLBS／DNC；从instance出生前到目标帧的真实tick／host增量、RNG初态与消耗、事件／World历史。拿不到完整trace就标缺证，不靠单一Timeline／GlobalElapsedMS伪复造PRE2／RIBB历史。
- **同帧原始RT与Present。** 两相机同源输入，各帧状态／draw集合对应Present前rawRT及原PNG，附format／pitch／row order／有效alpha／MSAA／gamma和实际draw→frame→Present关联／返回结果。已封Game帧尾函数不需重证，但不能推成本次KKWE现场；窗口截图只辅助，不代rawRT。

原机gold在V3比较前冻结，不从V3 got回填。上述运行数据到齐并完成实际配对前，不声称像素已验；它们不阻止已有已封规则支持的V3维修，例如入账表中的A-1。

## 交付方式

JSON／CSV加短事实报告即可，无需取消预检的复杂schema。标明“已证／未证、适用PE和factory、地址或调用链、实际采样范围”，用一致frame/draw ID关联数据；可分批先交关键缺口，不重复提供已经入账的结论。无须DLL包、token／ACL资料或重做R16字段／预算。

- 报告／JSON／trace：建议`tmp/r17-user-native-evidence/<batch>/`。
- rawRT／原PNG及冻结map／model／texture输入：建议`bin/r17-user-native-evidence/<batch>/`。

只用路径、大小、mtime及必要直接原字节，不文件hash、不强制重新封装已有合适数据。当前有限已验范围见[0.17.3报告](ACCEPTANCE-0.17.3.md)，前版[0.17.2](ACCEPTANCE-0.17.2.md)保形成时兼容行为，前版[0.17.0](ACCEPTANCE-0.17.0.md)保原范围；证据分工见[AGENTS](../AGENTS.md)。这些缺件不否定R21有限验收，也不把完整目标统一置为blocked，不新增GUI或其它阶段要求。
