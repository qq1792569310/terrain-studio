# Game普通水候选：最小资料需求

2026-10-28。本页只请求现有Game 1.27资料中一个具名缺环，用于判断普通水多mip采样是否实际消费`0xBF004189`偏置。它是条件性问题：**尚未确认CT+780生产者登记的`0x6F743B20`回调属于普通水，也未认定V3必须修改水采样。**本页不是产品实施计划或第二份进度表；当前状态见[施工计划](CONSTRUCTION-PLAN.md#当前状态)。

## 已知事实与缺口

- Game.dll 1.27.0.52240的[现有生产者文字](../../../war3dll/work37_native_vs_kaiju_render/ida/n1-misc.txt#L134)显示`0x6F714040`按CT+780计数等条件登记共同队列回调`0x6F743B20`。其循环形态与已封KKWE水链对应，但旧资料中的`cliff_doodad`别名不足以确定实际pass或纹理语义。[work22汇编](../../../war3dll/work22_mip_audit/terrain-image-add.asm#L201)及[JSON](../../../war3dll/work22_mip_audit/fresh-disassembly.json#L1476)只给`0x6F7140B5`推入该地址、`0x6F7140BA`调用`0x6F1390C0`；JSON的`functions["terrain-image-add"]`窗口为`0x6F713E90..0x6F714387`，不是回调函数体。work9的Z11／rows／feat／dump／functions只作地址索引，不能代替函数正文。
- Game D3D9共享[纹理状态路径](../../../war3dll/work44_v3_war3_readiness/notes/n6-war3-sampling-rebind.md#L15)已证`gx_ApplyTextureLayers`提交`D3DSAMP_MIPMAPLODBIAS`；[原汇编](../../../war3dll/work22_mip_audit/d3d-texture-applier.asm#L77)保固定word `0xBF004189`。这只约束实际进入该共享路径的消费者，尚不能从该端点推知上面回调是否使用它。
- [KKWE普通水](../tmp/r5-20261023/c-water-resource/water-resources-r0.md#L34)的构造调用已封为flags `0x0E`，是KKWE／D3D8域的证据，不能直接写成Game水的flags或绑定结果。G2-17共享sampler整组已有交付，不在本页重索。
- 当前V3普通水资源[保留多级与flags14](../internal/sceneimport/water_textures.go#L192)，NULL回退另为flags1单级；实际[水片元](../internal/render/assets/water.frag#L14)使用无显式偏置的纹理采样。模型、PRE2、RIBB、cliff及blight片元已使用该原word，不能仅因物理sampler字段为零将这些消费者再列为缺陷。完整消费链和分域见[B只读审计](../tmp/r27-native-snds-20261028/b/next-render-audit-r0.md)。

## 只需补交的文本

若已有适用Game.dll 1.27.0.52240／D3D9的封存文字或反编译／汇编，请给文件路径、行号或VA，并标明已证与UNKNOWN：

1. **先判定归属。** `0x6F743B20`的完整callback函数体及必要的直接短调用：它实际绘制哪种pass／对象，接收什么实例和纹理记录，能否证明是普通水。若材料显示它不是水，给出这一判定依据即可，本请求到此为止，不要求先重建整个Game水链。
2. **仅在确认相关时补最短消费链。** 所选水帧／纹理记录的有效flags和实际mip级数从哪些字段、构造路径及条件产生；该纹理如何bind，并经哪条实际draw／共享Apply路径消费，或有何不同的状态路径。只需能判断多级情况下该word是否生效的必要正文和直接连接；随条件变化的值请保条件，无法确定的部分标UNKNOWN，不以KKWE值或V3输出填空。

可直接指向已有合适文件或提供简短文字／JSON／CSV，不要求原DLL、完整父流程、新GUI、全场景或原机配对大矩阵；原软件一手新采由用户决定，代理不启动原软件或打开原PE／IDA。若手头没有该函数体，保UNKNOWN即可。此局部缺证不阻其他已有闭合证据的渲染点。

PREM仍沿[既有R20请求](NATIVE-EVIDENCE-REQUEST-R20.md)；局部LITE／DNC只保[A只读审计](../tmp/r27-native-snds-20261028/a/next-light-audit-r0.md)的具体连接边界，本页不扩为这些模块的新整组请求。
