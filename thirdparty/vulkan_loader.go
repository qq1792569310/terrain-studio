package thirdparty

const (
	// VulkanLoaderVersion 是本次固定副本的 PE 数值文件版本，不代表设备支持的 Vulkan 版本。
	VulkanLoaderVersion string = "1.4.362.0"
	// VulkanLoaderSHA256 固定内嵌 DLL 的完整原字节身份，更新副本时必须一并维护。
	VulkanLoaderSHA256 string = "1c054539d266d8257105addd5a7cb44dab9d992c9ed1fbdfed5332699af72eb6"
	// VulkanLoaderBytes 是完整签名 DLL 的字节数，使用无类型整数便于提取和构建校验。
	VulkanLoaderBytes = 999064
)
