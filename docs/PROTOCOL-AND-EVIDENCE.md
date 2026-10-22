# V3协议与证据状态

2026-10-22。下列记录源码合同与集中验收实际结果：**0a6746e的CPU/race通过；FW pinning修复集成35e5a98后真实设备/交换链可创建，但GPU第二轮在采样表pipeline初始化失败，绘制/GUI/保存闭环尚未通过**。不把V2历史通过或局部设备创建成功移记为完整GPU门通过。

## 拟观察面

只提供首期操作与证据所需能力，不照搬V2全部HTTP/MCP：

| 观察/操作 | 需要表达的事实 | 限制 |
|---|---|---|
| 进程/能力/加载状态 | V3版本、PID创建身份、首期能力、后台加载阶段/请求代/错误 | 不能以“已启动”代替地图或GPU就绪；不泄露令牌/完整成员正文 |
| 文档状态 | DocID、作者/保存revision、dirty/Undo/Redo/Saving、支持的普通对象数 | 状态是权威作者事实，不是渲染完成；State不等待SaveAs大图I/O，编辑可明确ErrBusy |
| 高度/暖资产Place/Undo/Redo | commandId/CAS、接纳结果、From/To revision、局部dirty摘要 | GUI与观察走同一命令链，不能重发命令来修截图 |
| 相机/viewport | 相机与视口代次、接纳状态 | 旧相机帧不能冒新设置结果 |
| 渲染结果 | DocID/目标revision/scene/token/view及viewEpoch，Apply/completion/present状态、错误 | completion与present双条件；history保旧身份 |
| 截图 | 绑定成功帧、PNG尺寸与SHA/输出文件 | PNG只写bin，编码/保存不混入首次呈现计时 |
| SaveAs及重开核对 | 源/副本身份、保存revision、授权成员、实际成功/失败 | A负责原包与写集，C后台调用并提供ProtectedPaths；保存串行且State/读观察不被大锁阻塞 |

源码端点：GET /v1/version、/v1/state、/v1/profiles、/v1/placements、/v1/jobs/{id}；POST /v1/commands、/v1/camera、/v1/captures；GET/DELETE /v1/captures/{id}；GET/POST /v1/captures/{id}/png。POST命令异步返回Job，不以202冒已呈现。State包在state字段；请求作者DTO沿Go字段，transport包装用源码json标签。camera只设置并返回实际相机代，不承诺CAS。

连接只监听127.0.0.1随机端口；发现文件位于独立tmp会话，含PID创建FILETIME/UTC和随机session。Bearer仅存在0600连接文件，不放日志或HTTP返回。请求1MiB、JSON2MiB、并发请求8、连接32、分页256、Height点4096；高度矩形按闭区间算点数。截图render最多4 pending/总保留8/会话ID4096；观察也受8请求、单图32MiB/总像素128MiB、PNG40MiB/编码并发2限制。PNG仅bin新路径；结果终态后释放上游像素，显式DELETE释放服务持有正文。超限拒绝，不无限积累。

## 时序与失败语义

```text
请求进入有界队列 → 作者提交/Revision
                     ↓
             renderer Apply接纳
                     ↓
              真实GPU completion
                     ↓
            SceneFramePresented匹配
                     ↓
            可发布的新revision结果
```

Job/Receipt公开字段是UTC事件时刻，用于定位；当前没有公开单调duration，不能把UTC差值冒作已实现的单调计时。端到端耗时由根外部Stopwatch作单调观察，明确包含HTTP/轮询，PNG在主窗口之外。completion/present按FW真实回调接纳，不强制图示顺序；只有两者和身份齐全才发布成功。inclusive CPU项与独立GPU区间不相加，geometry dirty数量及资源新建/复用只作诊断。

作者命令成功而Apply/绘制失败时，作者状态仍保留并报告渲染落后/失败；旧画面不标新revision。冷恢复使用当前作者事实，不通过倒退token、伪成功或重放作者命令补救。SaveAs失败不标已保存，不覆盖原图。

## 证据登记

| 项目 | 当前状态 | 完成后需要的证据 |
|---|---|---|
| 初始约定/计划 | ebcb923已保存，随模块按事实维护 | 文档检查点与owner/接口版本 |
| A常驻编辑/B精简renderer/观察 | 源码89b53fc/03835b7、朝向9a416ce/观察855297d；首轮相关CPU/race通过 | 不冒真实GPU/GUI通过 |
| C静态资源/宿主/app/构建 | C集成c0158fc及构建入口已完整保存，集中冻结0a6746e；相关CPU/race通过 | 产品构建与GUI结果待实际执行 |
| Kaiju/libs及导入资源 | 初始b1b31c8后设备创建窄修7f68f14；libs14ec不变，主仓pin35e5a98 | 底层910a68b及stock有来源，不把字节核验冒运行通过 |
| CPU | foundation-cpu-r0：41主/6子pass，1主GPU条件skip，7包pass，source保持 | 仅七个直接相关包，不是完整FWsuite |
| race | foundation-race-r0：41主/6子pass，1主GPU条件skip，7包pass，source保持 | skip不冒GPU验证 |
| FW pinning CPU/race | framework-pinning-cpu-r0/race-r0各3主19子pass、0 skip、source保持 | mock合同，不冒实际Cgo调用 |
| 实际GPU r0 | foundation-gpu-r0：1主fail、0 skip；设备创建cgo嵌套Go指针未pin，尚未进入绘制 | 原日志保留，未证明renderer输出 |
| 实际GPU r1 | foundation-gpu-r1：35e5a98/FW7f68f14，设备/交换链成功；pipeline要求descriptor indexing，1主fail、0 skip | 尚未完成绘制；summary的actualGPUExecuted仍false，非完整门通过 |
| 实际GUI加载与编辑新帧 | 未运行 | 原图身份、目标revision票据、关键代表PNG及窗口观察，冷加载阶段/失败原件 |
| SaveAs/首开 | 未运行 | 保存前独立预期、授权成员/未知成员/前缀核对、副本SHA、新进程字段与可见核对 |
| 响应/性能 | 无V3测量值和阈值 | 统一端点/范围/热冷条件与原始记录，不宣称KKWE等速或普通FPS改善 |
| 版本/构建/交付 | 计划0.1.0，未有EXE | 实际CLI/PE、构建输入前后身份、EXE/许可/manifest及有限验收范围 |

真实原生样本、离线原指令、纯静态分析、V3设计和产品实测分层记录。研究资料后续到达时只补对应事实与待裁决项，不据研究“完成”字样自动关闭产品或验收门。

首轮集中来源为`0a6746e2c2d9e1b4472b8695af842388cae83f5b`，FW `b1b31c8a5691695a83c7207e03cb58f8a52c4b13`，libs `14ec049b64064ce7a2abd4679acbd2b5b00ba3ae`。逐域回执位于`tmp/verification/foundation-{cpu,race,gpu}-r0/summary.json`，三次均保持源码前后身份。

F6 pinning源码已独立保存FW `7f68f14cca44633ca5b85c2193262bd2bedddab8`，主仓gitlink/脚本守卫`35e5a98c21f6892302075320019cf9f19e46b8c3`；保完整指针图调用期和默认cgo检查，不改V2。实际GPU r1通过设备/交换链创建，补足mock合同不能证明的实际调用层，但没有完成绘制。

下一窄修仍待验证：B仅将V3 render的4张固定地面纹理Count4 table改为4个Count1普通绑定，更新2份fragment/SPV及必要layout合同；不强求可选descriptor扩展、不再改FW。根随后集中render直接相关检查与真实GPU。r0/r1原失败和日志均保留，不覆盖为成功。
