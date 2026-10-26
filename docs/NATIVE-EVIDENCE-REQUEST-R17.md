# 原机数据需求：第一批模型末端事实

2026-10-26。按用户指令，原软件一手调研和原机取证由用户取得；代理据交付证据及既有已封事实进行V3实现／修复／验收。用户已给定位路径`E:\xlik\vendor\WE`，代理不自行读取或启动。已取消的原证／隔离／自建D3D8／driver预检不再施工，旧资料保留。R16已验`105c6fa`／0.17.0成果和完整产品目标继续有效。

## 第一批范围

优先 **Classic单组、Classic多组、PRE2 VIEW与RIBB WORLD**：同源素材，lit与Unshaded对照，非白材质／纹理、非单位缩放及两组非轴向相机。选能区分normal／VIEW／material／light的有限组合，不要求全状态笛卡尔积，不以静止白色无灯图替代这些域。地表（含overlays）／崖坡／水的Terrain与Unit灯域留作下一批，总目标仍为七类消费者。

## 请提供的五组数据

1. **适用身份与原始输入。** 实际引擎／模块版本、后端、adapter，实际路径／大小／mtime；源地图、MDX、纹理、DNC及quality／mip的实际来源和生效选择。注明适用PE与factory，不重做R16已封字段／预算；本批不需要DLL包或token／ACL资料。
2. **真实draw末端状态。** 137／139／141／143／145／146／147／148等实际有效值，完整Material与启用Light；SetLight／SetTransform顺序，以及blend／depth／cull／fog／stage／sampler。保实际HRESULT、继承来源和未知项，不能把“未见setter”写成0。
3. **实际提交属性与变换。** 顶点position／normal是否存在及缺省值、packed色／UV／stride／FVF／indices、原W／V／P和viewport。分别说明Classic单／多组normal分路与有效scale、PRE2 VIEW normal如何进入灯域、RIBB WORLD及默认normal，附相关地址或调用链。
4. **同帧时间与FX历史。** sequence／FrameMS／GLBS／DNC，以及从instance出生前到该帧的真实tick、host增量、RNG初始状态与消耗、事件与World历史。拿不到完整trace就标缺证，不能仅靠Timeline或GlobalElapsedMS伪复造PRE2／RIBB历史。
5. **该draw集合的真实图像。** 对应Present前原始RT颜色，format／pitch／row order／有效alpha／MSAA／gamma及原PNG；明确draw→frame→Present关联、真实返回结果，两组相机使用同源输入。窗口截图只作辅助，不能替代rawRT；每帧状态和图像必须能对应。

可先交最关键的 **139／141和VIEW-normal协议事实** 来指导实现，其余运行数据齐备后才可声称配对像素已验。原机gold应在V3比较前冻结，不从V3 got回填。

## 交付方式

JSON／CSV加一份短事实报告即可，无需遵循已取消预检的复杂schema。报告标明“已证／未证、适用PE和factory、地址或调用链、实际采样范围”，每帧用一致ID关联状态／trace／图像，未知项直接列出。

- 报告、JSON和trace：建议`tmp/r17-user-native-evidence/<batch>/`。
- rawRT、原PNG及冻结map／model／texture输入：建议`bin/r17-user-native-evidence/<batch>/`。

只需路径、大小、mtime及必要直接原字节，不计算文件hash。以上是建议交付位置，不要求用户重新封装已有合适数据；不添加新GUI或其它阶段要求。既有受支持范围见[0.17.0验收报告](ACCEPTANCE-0.17.0.md)，当前分工见[开发约定](../AGENTS.md)。
