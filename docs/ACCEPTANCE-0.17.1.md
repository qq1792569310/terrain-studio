# 0.17.1／R17 A-1 地表tag混合档位有限验收报告

2026-10-26。**0.17.1在本报告限定的A-1地表tag分档与分组域通过修复和根集中验收。** 直接CPU／race、单scene单copy真实Vulkan、一次HTTP纹理笔画＋Undo及两新帧均通过，根实际查看三张图。本批未重跑R16、整仓或SaveAs矩阵，不表示完整War3／KKWE原机逐帧1:1完成；前版行为与历史保[0.17.0报告](ACCEPTANCE-0.17.0.md)。

## 改动与真实来源

[计划与冻结范围](R17-A1-PLAN.md)只承接已封KKWE排序路径：record+4等于0取mode0，否则取mode2。地表按已发布tag选`BlendOpaque`／`BlendAlpha`，相邻记录的逻辑object或blend改变即换组；不再因它是chunk首组而一律Opaque。保原排序、实际palette／纹理对象身份、stock FF／空组F0、UV／采样和现有shader、光照、alpha／depth消费者；不改GroundPublication、GLSL／SPV、渲染ABI、环境、模型或FX。

计划＋实现检查点及产品真实构建来源为 **`e7ad497ca6816e94b520c53363ecc028254aa1c9`的干净工作区**。[构建记录](../tmp/r17-a1-root/product-build-session-r0/build-result.json)的[EXE](../bin/0.17.1/e7ad497ca6816e94b520c53363ecc028254aa1c9/a1-product-session-r0/terrain-studio-kaiju-v3-0.17.1.exe)为20401152B，mtime UTC ticks `639286243088886128`，AMD64／GUI、CLI与PE版本均为0.17.1。后续修复和验收提交不能替代该来源。

[最终生产选源核对](../tmp/r17-a1-root/session-r0/final-product-input-review-r1.json)确认2103项实际选源路径／大小／mtime全保持。构建之后Go差分只有`terrain_r1_gpu_test.go`六处夹具适配，该测试不在生产选源中；另有临时runner／HTTP根URL守卫和文档维修。未因这些夹具变动重复CPU／race或重建未变化产品，不计算文件hash。

## 已完成的限定验收

| 层 | 实际记录与结果 | 边界 |
|---|---|---|
| 编译 | [compile r0](../tmp/r17-a1-root/compile-session-r0/summary.json)、[夹具维修后compile r1](../tmp/r17-a1-root/compile-session-r1/summary.json)均ready／exit0、来源保持 | 仅`go test -c`，没有执行主或子测试 |
| CPU | [cpu r0](../tmp/r17-a1-root/cpu-session-r0/summary.json)：render一包，8个直接旧主／16子pass，0fail／0skip、来源保持 | 精确主集合见计划，没有新增CPU主或运行R16全量 |
| race | [race r0](../tmp/r17-a1-root/race-session-r0/summary.json)：同8主／16子pass，0fail／0skip，无DATA RACE、来源保持 | 只运行相同直接集合 |
| 真实Vulkan | [gpu r2](../tmp/r17-a1-root/gpu-session-r2/summary.json)：唯一新主`TestR17GroundTagActualVulkanAlphaDepth`，1主pass／0fail／0skip，actualGPUExecuted=true、来源保持 | 120×64、一个scene、一次copy，真实提交／完成／Present；不运行旧R1或R16 GPU矩阵 |
| HTTP | [http r1](../tmp/r17-a1-root/http-session-r1/result.json)：新PID172700首次Open，begin／单stamp／end／Undo全部completed，两匹配新帧，Save0 | 完整289×7作者点和4096 WPM按事前合同；不做保存冷开或GUI编辑 |

各owner先完成适用语法／格式静态，根集中编译、执行和源审；开发owner没有穿插功能运行。验证只覆盖本批修复及直接共享消费链。

## GPU事前输入与五点结果

最终采用[A独立r1合同的冻结副本](../bin/0.17.1/acceptance/r17-a1-input-session-r1/expected-contract.json)，[根冻结记录](../tmp/r17-a1-root/session-r0/input-freeze-r1.json)确认原字节一致、HTTP子合同和RGBA期望不变。系统最小窗口宽度使原96×64物理假设不成立，A／B在取得任何A-1像素got之前将夹具重封为120×64，并独立重算五个安全控点；保9×9场景、PV、源纹理、blend公式、alpha阈值和原容差，未从got回填gold或放宽容差。

[实际收据与控点](../bin/0.17.1/verification/a1-gpu-session-r2/a1-receipt.json)的五点均逐通道完全等于事前值，实际误差为0：

| 控点 | XY | tag／alpha | Expected＝Actual RGBA |
|---|---|---|---|
| NZ-A3 | 117,2 | 非零／3 | 0,255,0,255 |
| NZ-A4 | 102,2 | 非零／4 | 3,2,1,251 |
| NZ-A128 | 87,2 | 非零／128 | 96,48,24,191 |
| NZ-A255 | 72,2 | 非零／255 | 192,96,48,255 |
| Z-A3 | 27,50 | 0／3 | 192,96,48,3 |

非零tag的alpha3片元拒绝，后绘更远的opaque绿色见证能够通过；alpha4／128／255分支写深度并阻止该见证。tag0低alpha仍走Opaque，保原alpha值并写深度。该结果验证本批V3分档及既有blend／alpha／depth消费，不是原机采样或整帧像素等价声明。

## HTTP作者、新帧与进程

复用只读原地图与A冻结的原始作者输入，GroundID为Ldrt、Variation0、size1／square、World `[-768,-768]`，RulesID只绑定同次Open的真实非空规则。point36即(2,2)由`[0,32,0,32,0,7,2]`变为`[0,32,0,32,0,0,2]`，Undo恢复原值；仅byte5净变化，其余288点及全部4096 WPM原样。实际delta、局部chunk与完整前后投影均在HTTP记录中保留，没有从got产生期望。

| 图 | 作者revision／sample | 尺寸 | 关联 |
|---|---|---|---|
| [patch](../bin/0.17.1/acceptance/a1-http-session-r1/http/patch.png) | 2／16 | 1280×780 | 当前Doc／相机／环境／simulation、scene／token／view、submission／device／flight和真实完成／Present |
| [restored](../bin/0.17.1/acceptance/a1-http-session-r1/http/restored.png) | 3／34 | 1280×780 | Undo后新sample及匹配地形作者／scope，完整作者恢复 |

PNG与服务冻结正文、重复GET直接bytes相符；产品固有摘要保receipt／PNG／header关联，不拿服务sha作文件守卫。FX时刻不同，**没有要求或声称两张HTTP整PNG相等**。[根最终图像复核](../tmp/r17-a1-root/session-r0/final-visual-review-r1.json)记录GPU一张和HTTP两张均逐张实际查看。

失败预检PID203144和成功PID172700均按原launch、真实handle／创建FILETIME／镜像路径／系统与服务session及EXE大小mtime严格受控停止，分别见[预检停止](../tmp/r17-a1-c-process-r0/stop/a1-http-precheck-stop-r0/summary.json)与[成功停止](../tmp/r17-a1-c-process-r0/stop/a1-http-success-stop-r1/summary.json)。不使用PID单独清理，不把受控Stop冒充正常GUI Close或device-loss验收。

## 失败历史与有限维修

三份失败原件保持，详见[根维修冻结r2](../tmp/r17-a1-root/session-r0/repair-freeze-r2.json)；旧r1原件保留，r2仅纠正HTTP失败文件定位为failure.json：

- [GPU r0](../tmp/r17-a1-root/gpu-session-r0/summary.json)在精确主声明预检因PowerShell单主数组展开为string、`.Count`守卫失败，未执行测试；临时runner固定为有界string数组。该失败次的来源闭环未完成，不改写为成功。
- [HTTP r0](../tmp/r17-a1-root/http-session-r0/failure.json)在构造期根URL守卫失败，events为空、未发任何HTTP请求／未Open。Python对无尾斜线根URL给空path；新守卫接纳空或`/`并保http／127.0.0.1／port及无userinfo／query／fragment，原失败PID停止后用全新PID首次Open重试。
- [GPU r1](../tmp/r17-a1-root/gpu-session-r1/summary.json)已建窗口／设备，但请求96×64的drawable实际为120×64，在capture前尺寸守卫失败，未取得A-1像素got或成功copy。只修测试夹具尺寸／控点并事前重封；唯一GPU r2最终通过。

旧96合同、原期望和失败日志不覆盖；最终当前域明确为120×64。生产算法、shader／ABI、原RGBA／阈值／容差和HTTP子合同均未因此改变。

## 未闭范围与证据分工

本批Save0，没有扩大或复验SaveAs、新PID保存冷开、GUI地形编辑、正常Close／device-loss，也未重跑R16大集合。R16及更早已验域沿用原报告的适用范围和实际来源。

完整War3真实渲染1:1与KKWE真实编辑总目标仍未完成。KKWE实际139／141及继承来源、未闭PRE2 VIEW↔灯域传输、具体场景的材质／灯／FVF／矩阵、clock／RNG／出生World历史和同帧rawRT／Present等仍按[数据需求](NATIVE-EVIDENCE-REQUEST-R17.md)由用户交付；字段语义已有不等于现场值或原机像素已验。既有封存规则能明确的产品维修可以推进，不能把这些缺口写成全局blocked。

代理仅消费用户交付证据和既有已封事实，不恢复原软件一手调研、隔离／自建D3D8／driver预检。本次验收收尾包括GPU测试夹具六处适配和项目内正式报告／维护；C本次只落文档，根将既有测试差分一并纳入验收检查点。不修改config、外部程序、既有封存产物或Git历史。
