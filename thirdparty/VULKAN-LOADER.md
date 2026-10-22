# 内嵌 Vulkan Loader 来源

本目录新增的 `vulkan-1.dll` 只补齐 Windows x64 目标电脑缺少 Loader 的情况。目标电脑仍需已安装兼容 Vulkan 的显卡驱动及产品原有设备特性；本副本不是显卡驱动，不提供软件 ICD，也不承诺无 ICD 渲染。

## 固定副本

本次按已安装候选的有界盘点锁定以下源文件，然后使用 CreateNew 按原字节复制。构建不自动扫描或选择更高版本。

| 项目 | 固定值 |
| --- | --- |
| 复制源 | `C:/Program Files/Google/Chrome/Application/155.0.8059.85/vulkan-1.dll` |
| PE 固定 FileVersion / ProductVersion | `1.4.362.0` / `1.4.362.0` |
| 架构 | x64，Machine `0x8664`，PE32+ `0x20b` |
| 完整字节数 | `999064` |
| SHA256 | `1c054539d266d8257105addd5a7cb44dab9d992c9ed1fbdfed5332699af72eb6` |
| 本机 Authenticode 核查 | `Valid`，`Signature verified.`，Google LLC |
| 签名证书指纹 | `607A3EDAA64933E94422FC8F0C80388E0590986C` |
| 时间戳签名 | DigiCert SHA256 RSA4096 Timestamp Responder 2026 1 |
| 静态导入 DLL | `KERNEL32.dll`、`ADVAPI32.dll`、`CFGMGR32.dll` |
| Delay imports | 空 |
| 命名导出 | 265；已核 `vkGetInstanceProcAddr`、`vkGetDeviceProcAddr`、`vkCreateInstance`、`vkEnumerateInstanceVersion`、`vkCreateWin32SurfaceKHR` |

版本排序采用 PE `VS_FIXEDFILEINFO` 的数值四元组。该副本的字符串 FileVersion / ProductVersion 是 `Vulkan Loader`，FileDescription 才是数值版本，这与官方同版本 [loader.rc](https://github.com/KhronosGroup/Vulkan-Loader/blob/v1.4.362/loader/loader.rc) 格式一致。

本次只检查 System32/SysWOW64、明确 VulkanRT/SDK 根及已知 Chrome/Edge/Codex 安装目录，浏览器数字版本目录只读一层且最多 32 项。盘点发现 Edge 副本是 1.4.361.0，System32 x64 副本是 1.4.341.0；本文件是此范围内已发现的最高有效签名 x64 副本，不表示全盘穷尽或全球最新。

静态导入表未依赖 Chrome 旁置库或动态 VCRUNTIME/MSVCP；这不代替实际启动验证，也不包含运行时发现的显卡 ICD 及其依赖。数字签名和安装路径证明本次字节副本的本机来源；没有取得该 Chrome DLL 的可重现精确源码提交，也未与官方独立二进制发布包做同字节校对。不能把文件版本或下述上游 tag 冒作已证明的构建提交。

## 原文许可

[Khronos Vulkan-Loader](https://github.com/KhronosGroup/Vulkan-Loader) 的多数文件使用 Apache 2.0。分发时保留以下完整原文，DLL 不作二进制修改：

- [Vulkan-Loader-LICENSE.txt](licenses/Vulkan-Loader-LICENSE.txt)：官方 [v1.4.362 LICENSE.txt](https://github.com/KhronosGroup/Vulkan-Loader/blob/v1.4.362/LICENSE.txt) 原字节，11661 B，SHA256 `43c0a37e6a0fa7ff3c843b3ec5a4fac84b712558ddac103fbd4c1649662a9ece`。
- [Vulkan-Loader-THIRD-PARTY-NOTICES.txt](licenses/Vulkan-Loader-THIRD-PARTY-NOTICES.txt)：保留官方 `loader/cJSON.c` 的 MIT 真实版权头，以及 `loader/dirent_on_windows.c` 的 HPND-Kevlin-Henney 真实版权尾；2261 B，SHA256 `efce9fac020f7e7e0f38f6684200de23145af14729d04507829d62871d385a81`。其中英文许可块保持原文，中文导言明确这是本项目整理稿，不冒作上游 NOTICE。

上述源内例外可由官方 [REUSE.toml](https://github.com/KhronosGroup/Vulkan-Loader/blob/v1.4.362/REUSE.toml) 和 [BUILD.gn](https://github.com/KhronosGroup/Vulkan-Loader/blob/v1.4.362/BUILD.gn) 交叉核对。v1.4.362 根 `NOTICE` 与 `NOTICE.txt` 两个地址核查均为 HTTP 404；不虚构上游 NOTICE。[Chromium 官方第三方清单](https://chromium.googlesource.com/vulkan-deps/+/d689cf714fe26f787e4c0b94e0e19b5e70d73a88/vulkan-loader/README.chromium) 也将 Vulkan Loader 标为已分发的 Apache-2.0 组件并指向 Khronos 源库，但该清单示例的 revision 不是本机 DLL 精确源码提交证明。

官方 [应用接口说明](https://github.com/KhronosGroup/Vulkan-Loader/blob/v1.4.362/docs/LoaderApplicationInterface.md) 说明可以随应用带 Loader 或运行库安装器，同时不推荐长期固定私有 Loader，因为它不能自动取得系统 Loader 更新和未来驱动发现修复。本产品按用户要求固定副本；后续更新必须重新核定来源、版本、字节身份和许可，不能静默改成其它本机候选。

## 嵌入与验证边界

现有 `RuntimeFiles` 规则包含此 DLL 和上述两份许可；本 Markdown 与 Go 源不作为运行文件释放。`vulkan_loader.go` 仅提供版本、大小、SHA 常量，不加载 DLL、不修改路径或环境。宿主负责在真实 GPU 初始化前完整核验并释放嵌入包，通过绝对路径加载私有副本；包提取、加载生命周期及真实渲染合同分别由对应模块验收。

本文件随开发检查点新增时，只完成原字节复制、许可和静态合同源码。`TestVulkanLoaderEmbeddedIdentity` 核对独立冻结身份、x64 DLL 及固定版本资源；`TestVulkanLoaderLicenseNotice` 核对两份内嵌完整许可和运行文件范围。测试、构建、真实模块路径与 GUI 新帧均由根集中执行，不能将复制或静态分析写成运行通过。不替换系统 DLL、不修改注册表、原配置或旧封存产物。
