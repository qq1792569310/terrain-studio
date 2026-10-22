package nativehost

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"

	"kaijuengine.com/rendering"

	"terrainstudiokaijuv3/internal/stormlib"
	"terrainstudiokaijuv3/thirdparty"
)

func PrepareRuntime() error {
	return initializeBundledVulkan(stormlib.BundledVulkanDLLPath, rendering.InitializeVulkanLoader, slog.Default())
}

// 提取和真实加载分开报告；框架返回的策略不能代替已核验的内嵌路径。
func initializeBundledVulkan(resolve func() (string, error), initialize func(string) (rendering.VulkanLoaderInfo, error), logger *slog.Logger) error {
	path, err := resolve()
	if err != nil {
		return fmt.Errorf("准备内嵌Vulkan运行库：%w", err)
	}
	if path == "" || !filepath.IsAbs(path) {
		return fmt.Errorf("内嵌Vulkan加载器没有返回绝对路径：%q", path)
	}
	info, loadErr := initialize(path)
	fields := []any{
		"requestedPath", path, "frameworkRequestedPath", info.RequestedPath,
		"loadedPath", info.LoadedPath, "source", info.Source, "initialized", info.Initialized,
		"embeddedVersion", thirdparty.VulkanLoaderVersion,
		"embeddedSHA256", thirdparty.VulkanLoaderSHA256, "embeddedBytes", thirdparty.VulkanLoaderBytes,
	}
	if loadErr != nil {
		logger.Error("内嵌Vulkan加载器初始化失败", append(fields, "error", loadErr)...)
		return fmt.Errorf("显式加载内嵌Vulkan运行库%s：%w", path, loadErr)
	}
	if !info.Initialized || info.Source != "explicit" || !sameVulkanRuntimePath(path, info.RequestedPath) || !sameVulkanRuntimePath(path, info.LoadedPath) {
		err = fmt.Errorf("内嵌Vulkan加载器来源不匹配：请求%q、实际%q、策略%s、初始化%t", path, info.LoadedPath, info.Source, info.Initialized)
		logger.Error("内嵌Vulkan加载器来源核验失败", append(fields, "error", err)...)
		return err
	}
	// 版本和SHA字段标明是内嵌固定副本元数据，不冒作设备API版本或驱动能力。
	logger.Info("内嵌Vulkan加载器已就绪", fields...)
	return nil
}

func sameVulkanRuntimePath(want, got string) bool {
	if !filepath.IsAbs(want) || !filepath.IsAbs(got) {
		return false
	}
	canonical := func(path string) string {
		path = strings.ReplaceAll(path, "/", `\`)
		if strings.HasPrefix(strings.ToUpper(path), `\\?\UNC\`) {
			path = `\\` + path[len(`\\?\UNC\`):]
		} else if strings.HasPrefix(path, `\\?\`) {
			path = path[len(`\\?\`):]
		}
		return filepath.Clean(path)
	}
	return strings.EqualFold(canonical(want), canonical(got))
}
