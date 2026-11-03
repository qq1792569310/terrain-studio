# R91 GEOA静态wire颜色修复

2026-11-03。基线01864fb86c48c4a5b58b648b30c9c6d10a2bf457，已验实际产品仍4c531；根已审定本计划及最小合同，A已获完整实现授权，尚待根CPU及真实新帧验证，不预填通过。阶段只见[施工表](CONSTRUCTION-PLAN.md#当前状态)。

## 已闭证据与边界

- 已交[work15读入／合色记录](../../../war3dll/work15_model_format_engine/geoa_evidence/)闭合wire三个float分别入record+88／+84／+80，最终写packed R／G／B。当前MDX静态三值未归一便作为typed BGR消费，故缺静态源边界转换。
- [D03W原源](../tmp/render-submit-20261103/d03w-source-r0.json)静态wire RGB为[99,137,201]/255，实际GEOS packed为`bfc98963`，同alpha／量化下源顺序修正的独立期望为`bf6389c9`，尚非改后新帧实测。根已通过GEOS实际像素命中及去普通water run后棕面仍在闭合该来源，不修改水参数。
- 最小修复：MDX静态Color按wire[2]／[1]／[0]进入typed BGR；MDL静态RGB写内部wire RGB，删除旧0／2分量预交换，避免配套后重复翻色。直接构造typed BGR、Game／Legacy数值量化、整数层合色、alpha、KGAC与PRE2均保持。
- KGAC loader未闭，本批不改key／tangent、动态MDL桥或插值，不扩大到其他颜色源、纹理、shader、类型／ABI／Key或保存逻辑。

## 完整白名单与定向验证

| owner | 文件与最小改动 |
|---|---|
| A | `internal/war3/mdx/animation.go`静态归一化；`mdl_sections.go`删除静态预交换；`classic_appearance_r31_test.go`新增独立字面wire回归并更正原注释，原动态输入与金值不动 |
| B | `internal/render/model_appearance_r31_test.go`仅一处注释更正静态转换边界，不改输入／oracle／产品 |
| C | 本计划、`CONSTRUCTION-PLAN.md`顶部、`RENDER-BEHAVIOR.md`的R31小段；不改接口、AGENTS、历史计划／验收 |

根集中CPU三个完整父：`TestR91StaticGEOAWireRGBNormalization`、`TestR31ClassicGameAppearanceQuantization`、`TestR31GameGeosetAppearanceConsumersAndRecovery`。新回归独立追加静态GEOA字面wire .25／.5／.75，核typed [.75,.5,.25]及Game／Legacy `ff3f7fbf`，另核MDL内部wire与最终采样；被测颜色正文不能来自当前CompileMDL自洽生成。

旧R31 GPU第四`opaque_rgb`把wire当旧BGR，原oracle及历史验收冻结，不改写／不复用为新边界证据；原通过仅保旧来源。本批不新增大GPU／race／保存恢复矩阵。

根已授A完整实现；本计划与A／B完整实现分支由根一次串行集成，组成首个检查点。随后根定向CPU、正式构建、同图D03W真实新frame及PNG，核packed转为`bf6389c9`并实际看棕面变化，原图Save0，不预填颜色已修或全部水色正确。剩余建筑黑矩形另按实际链处理。

C只静态文档，自有tmp≤32MiB；不Go／产品／清理／派生，不访问config、不算文件hash、不写第三方或其他wt。性能只随修复穿插，不恢复独立优化。
