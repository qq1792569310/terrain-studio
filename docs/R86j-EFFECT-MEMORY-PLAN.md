# R86j：取消效果链路的512MiB固定配额

2026-11-02。用户指定主代理亲自处理，只完成本次修复与原图预览，不恢复其它暂停轮次。起点为MAIN `c8ef713`；现有worktree及未跟踪的`nul`保留。

## 范围与合同

取消效果元数据与PRE2负载的512MiB固定内存配额。字节数只受uint64可表示范围约束，继续统计当前／候选／旧flight的资源，不改实例身份、旧帧退休、粒子数量、工作量、快照及其它目录合同。不以2GiB或其它固定内存额度替换512MiB。

本批仅改：`internal/app/effect_frame.go`、`internal/app/effects_integration_test.go`、`internal/render/pre2_frame.go`、`internal/render/pre2_directory_r86f_test.go`、本计划及`CONSTRUCTION-PLAN.md`。旧测试的元数据失败注入改为计数无法表示，避免按取消后的配额真分配大数组。

## 直接验证

用小夹具验证元数据及PRE2旧flight超过512MiB时仍能准备；保留计数溢出／失败原子性回归。只运行这两个包的直接相关父，不跑整仓或GPU门全集。构建0.17.52独立产物，实际打开用户指定的`一起刷刷刷!_地形2.w3x`，等待真实新帧、截图并检查后续出帧。原图只读，不保存。临时目录`tmp/r86j-remove-512m-20261102`上限64MiB，构建／截图置于`bin/0.17.52/`新槽。

当前已用原dev EXE确认同图进入渲染阶段；尚未将瞬时presentation错误定性为512MiB拒绝。修复后的定向验证和实图结果待填写，不宣称0.17.52整体验收。
