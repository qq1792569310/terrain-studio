# KGAC动态wire通道既有证据复核

2026-11-03。依据[A已归档结论](../tmp/r92-slk-format-20261103/lanes/kgac/conclusion-r0.md)与[归档清理回执](../tmp/r92-slk-format-20261103/kgac-archive-r0.json)更正现行边界；只读复核，无产品改动／Go／原机运行。实际正式产品仍561a144，旧R91计划与验收保形成时范围，不重写。

KGAC wire首／次／第三分量按原序进入typed向量，最终分别写packed byte0(B)／byte1(G)／byte2(R)，即动态wire与typed BGR同序。当前产品不交换是正确通道路径，无需跟随R91静态wire RGB作交换。

- work15已交KGAC定位为82BD70→82AB80；[work37 docs/306](../../../war3dll/work37_native_vs_kaiju_render/docs/306-C8闭合KRCO与Ribbon六个tag.md)闭合其Value／两组三维切线都调用81D760(count3)。
- [81D760原件](../../../war3dll/work37_native_vs_kaiju_render/evidence/r34/compiled-key-and-F-bit.txt)第132–167行给出逐float顺序读／store／槽+4，无倒序；后续780470／784F70 vec3编译保持原Value／In／Out顺序，已在R34／R47入账。
- 77A9E0／77A830取值与77B7A0最终packed消费者闭合0→B、1→G、2→R；精确来源与地址见归档结论，不根据RGBA字段名称或旧slot标签猜通道。
- 当前`animation.go`的KGAC Value／InTan／OutTan原序读入、`classic_compile.go`原样编译和`classic_sample.go`的typed BGR消费与该链吻合；MDL动态桥维持既有兼容事实，不冒原生MDL文本文法已证。

此前“loader未闭”仅是R91当时限定work15的调查结论；已交work37补齐该链，不是新的功能缺项或种类覆盖共同前置。当前D-01及施工表引用本更正，历史来源保持。

本次只闭动态通道顺序，不重新证明动态插值逐指令、量化全部数值、原机像素或完整渲染目标；不改静态交换、动态桥、切线、PRE2、shader或旧gold，不新增验证矩阵。
