package nativehost

import (
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"testing"

	"kaijuengine.com/rendering"
)

func TestNativeRuntimeExplicitPathAndMismatch(t *testing.T) {
	p := filepath.Join(t.TempDir(), "私有 目录", "vulkan-1.dll")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	calls := 0
	load := func(got string) (rendering.VulkanLoaderInfo, error) {
		calls++
		if got != p {
			t.Fatal("未传提取绝对路径")
		}
		return rendering.VulkanLoaderInfo{RequestedPath: p, LoadedPath: p, Source: "explicit", Initialized: true}, nil
	}
	if err := initializeBundledVulkan(func() (string, error) { return p, nil }, load, logger); err != nil || calls != 1 {
		t.Fatal(err)
	}
	if err := initializeBundledVulkan(func() (string, error) { return "relative.dll", nil }, load, logger); err == nil || calls != 1 {
		t.Fatal("相对路径仍加载")
	}
	if err := initializeBundledVulkan(func() (string, error) { return p, nil }, func(string) (rendering.VulkanLoaderInfo, error) {
		return rendering.VulkanLoaderInfo{RequestedPath: p, LoadedPath: filepath.Join(t.TempDir(), "system.dll"), Source: "system-default", Initialized: true}, nil
	}, logger); err == nil {
		t.Fatal("系统来源被冒作内嵌")
	}
	failure := errors.New("原加载错误")
	if err := initializeBundledVulkan(func() (string, error) { return p, nil }, func(string) (rendering.VulkanLoaderInfo, error) { return rendering.VulkanLoaderInfo{}, failure }, logger); !errors.Is(err, failure) {
		t.Fatal("错误被回退或吞掉")
	}
}
