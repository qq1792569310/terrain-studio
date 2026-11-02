# R86v：冷资产内存限定验收

2026-11-02。实际产品／正式构建来源为`2cac6912336b45a57e37430e97ae2ad43b049bcb`；完整实现先存b45179a，2cac仅13行新夹具额度修复，产品及独立expected未改。范围为[计划](R86v-COLD-ASSET-MEMORY-PLAN.md)的10产品／8测试，后置维护HEAD不替实际来源，原`?? nul`保留，接口／D02不再改。

## 定向验证与来源

[verification-summary](../tmp/r86v-cold-asset-memory-20261102/verification-summary.json)：CPU与race最终均为15完整父及全部子项，每种模式147个含父PASS行，不当147个独立父或叶；无FAIL／SKIP／DATA RACE，CPU120秒／race360秒。CPU来源分别为mdx1／render10／app1的r0实源b45179a、sceneimport3的r1实源2cac；四包race r0均源2cac，保留各自原命令／log来源，不冒全部CPU统一新源重跑。

失败原件`sceneimport-cpu-r0.log`保留：新512级case先在r6helper约1MiB额度被拒、未到目标。仅cliff_textures_test.go的b／eager／bad局部提升至cliff.CatalogBudgetBytes并保已付目录，合法化新输入前置，不改expected或产品。

[gpu-r0](../tmp/r86v-cold-asset-memory-20261102/gpu-r0-result.json)源2cac，单R3真实Vulkan全部flight／恢复／旧包通过；无Sky GPU，ground编码不冒该fixture覆盖。[正式构建](../tmp/r86v-cold-asset-memory-20261102/product-build-r0/build-result.json)ready=true、exit0，产物沿0.17.52独立2cac source槽；[main-only heap构建](../tmp/r86v-cold-asset-memory-20261102/memory-build-heap-r0.json)exit0，未改resource overlay、无新CPUprofile。

## 同图正式与诊断计时

原图`D:\dzclient\Game\Warcraft III Frozen Throne\Maps\dz\other\一起刷刷刷!_地形2.w3x`，Save0。两种口径分列，不挑诊断数值当正式：

| 口径 | R86u／445冷首帧／重开（秒） | R86v／2cac冷首帧／重开（秒） |
|---|---:|---:|
| 正式新进程`--map`，再同进程新Doc | 18.312／22.750 | 19.391／23.531 |
| main-only heap诊断 | 16.969／21.984 | 19.360／33.297 |

[load-product-r0](../tmp/r86v-cold-asset-memory-20261102/load-product-r0.json)completed=true、顶层error无，PID301028保留可见；重开安装19.453秒。正式单次慢5.89%／3.43%，诊断也更慢，不称加载改善、未挑优重跑。oldLoading Step／pose本次1／1，前445为0／0，只作观察，不改写为0或归因。

cold首Presented token4，重开新Doc token1；far camera2／token9／SampleSerial11／Order3、error null。[cold](../bin/0.17.52/acceptance/r86v-load-product-r0/cold.png)、[repeat](../bin/0.17.52/acceptance/r86v-load-product-r0/repeat.png)、[first-unseen](../bin/0.17.52/acceptance/r86v-load-product-r0/first-unseen.png)齐，根已看cold／far整体相近。初始cold samples仍保旧token1 presentation LastError“宿主未成功呈现此帧”、RecoverRequired=false，随后token4成功、far无error；未修旧状态、不称全时无错或逐像素一致。

## 内存口径

[product-memory-r0](../tmp/r86v-cold-asset-memory-20261102/product-memory-r0.json)为正式far后本地14:47:51自然Windows，未强制GC：

| 来源 | WorkingSet | Private | peakWS |
|---|---:|---:|---:|
| 445／R86u | 1,352,925,184 | 1,852,817,408 | 1,847,975,936 |
| 2cac／R86v | 1,167,253,504 | 1,672,876,032 | 1,481,482,240 |

单位字节，单次下降13.72%／9.71%／19.83%，不称稳定A／B或各单项贡献，不冒原生同口径达标。

[memory-heap-r0](../tmp/r86v-cold-asset-memory-20261102/memory-heap-r0.json)的WindowsBeforeGC与Go afterGC分列，单位字节：

| 阶段 | 自然WS | 自然Private | Go afterGC |
|---|---:|---:|---:|
| loaded | 1,045,315,584 | 1,597,411,328 | 368,261,240 |
| reopened | 1,167,998,976 | 1,696,260,096 | 378,122,672 |

Go对前445的480,226,456／481,465,064下降23.32%／21.46%。同JSON HeapSys loaded846,200,832／reopened1,382,809,600，Released5,595,136／467,869,696；不把Sys／released／actual Go或Windows相加，也不把GC当产品修复。

`loaded-flat.txt`采样352.52MiB，jpegToRGBA8.43（旧44586.41）、ground链0.79（旧44578.61），archiveReadBuffer74.04／FWCreateTexture59.14MiB为较大项。实际Go与pprof采样分域，inclusive不加总；`loaded-classic-paths.txt`未采到ensureClassicGeometry不等零调用，更不证明全省旧35.30MiB，该旧值来自4abd而非445、且是经典CPU pending而非显存。

## 环境、临时副本与后续

[go-env](../tmp/r86v-cold-asset-memory-20261102/go-env.json)实际GOENV为空、GOWORK=off、GOTELEMETRY=off、GOTELEMETRYDIR指向TEST_TELEMETRY_DIR源目录，不沿用历史环境措辞代替本次原件。

诊断PID175064已停；根按[diagnostic-snapshot-cleanup](../tmp/r86v-cold-asset-memory-20261102/diagnostic-snapshot-cleanup.json)精确移除其60,657,685字节临时base副本，不是原图／存盘／证据。双runtime副本曾使本轮约125MB；收口round64,766,192字节小于64MiB（67,108,864字节），产品副本随活进程保留，不能写全时未超限。

本轮仅限定收口，整体性能内存goal仍active，仅本项目渲染／编辑所需。下一候选为消除地表首用前重复解码／登记，需先查真实消费者、先计划、未授新产品；页两flags不碰。保持既有组合，不因单次波动撤回；无全仓／FPS／HTTP编辑Save／KKWE，不修暂停worktree。唯一状态见[施工表](CONSTRUCTION-PLAN.md#当前状态)。
