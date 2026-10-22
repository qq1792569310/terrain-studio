package stormlib

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"terrainstudiokaijuv3/thirdparty"
)

const runtimeDirectoryName = "terrain-studio-kaiju-v3-runtime"

type runtimeAsset struct {
	name string
	data []byte
}

type runtimeBundle struct {
	assets  []runtimeAsset
	version string
}

// 内嵌文件在进程内只读取一次；调用方不得修改返回的字节。
var embeddedRuntime = sync.OnceValues(func() (runtimeBundle, error) {
	var assets []runtimeAsset
	digest := sha256.New()
	err := fs.WalkDir(thirdparty.RuntimeFiles, ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}
		data, err := thirdparty.RuntimeFiles.ReadFile(name)
		if err != nil {
			return err
		}
		assets = append(assets, runtimeAsset{name: name, data: data})
		fmt.Fprintf(digest, "%s\x00%d\x00", name, len(data))
		digest.Write(data)
		return nil
	})
	return runtimeBundle{assets: assets, version: fmt.Sprintf("%x", digest.Sum(nil)[:8])}, err
})

// bundledDLLPath 按需将依赖释放到 EXE 自身目录，不依赖工作目录或开发机源码路径。
// 目录随内容版本区分，旧进程仍加载旧 DLL 时，新版本也可独立启动。
func bundledDLLPath(executable string) (string, error) {
	return bundledRuntimeDLLPath(executable, "StormLib_x64.dll")
}

// BundledVulkanDLLPath 只返回完整内嵌包中经核验的 Vulkan 加载器路径。
// StormLib 的显式调试覆盖不参与此入口，也不回退系统同名文件。
func BundledVulkanDLLPath() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("确定内嵌Vulkan加载器所在目录：%w", err)
	}
	return bundledRuntimeDLLPath(executable, "vulkan-1.dll")
}

func bundledRuntimeDLLPath(executable, name string) (string, error) {
	bundle, err := embeddedRuntime()
	if err != nil {
		return "", fmt.Errorf("stormlib: 读取内嵌运行库失败: %w", err)
	}
	if name == "vulkan-1.dll" {
		if err := validateEmbeddedVulkan(bundle); err != nil {
			return "", err
		}
	}
	return extractRuntimeBundle(executable, name, bundle)
}

func validateEmbeddedVulkan(bundle runtimeBundle) error {
	for _, asset := range bundle.assets {
		if asset.name != "vulkan-1.dll" {
			continue
		}
		if len(asset.data) != thirdparty.VulkanLoaderBytes || fmt.Sprintf("%x", sha256.Sum256(asset.data)) != thirdparty.VulkanLoaderSHA256 {
			return fmt.Errorf("内嵌Vulkan加载器与固定%s版本的字节身份不符", thirdparty.VulkanLoaderVersion)
		}
		return nil
	}
	return errors.New("内嵌运行库包缺少vulkan-1.dll")
}

func extractRuntimeBundle(executable, name string, bundle runtimeBundle) (string, error) {
	// 先核完整目录表，错误请求不能在工作目录创建文件或越过版本目录。
	if !filepath.IsAbs(executable) {
		return "", errors.New("运行库提取需要EXE的绝对路径")
	}
	if strings.ContainsAny(name, `/\`) || !strings.EqualFold(filepath.Ext(name), ".dll") || name != filepath.Base(name) {
		return "", fmt.Errorf("运行库请求必须是已内嵌DLL的完整文件名：%q", name)
	}
	if bundle.version == "" || bundle.version == "." || !fs.ValidPath(bundle.version) || strings.ContainsAny(bundle.version, `/\`) {
		return "", errors.New("运行库内容版本目录无效")
	}
	found := false
	seen := make(map[string]struct{}, len(bundle.assets))
	for _, asset := range bundle.assets {
		if !fs.ValidPath(asset.name) || asset.name == "." || strings.ContainsRune(asset.name, '\\') {
			return "", fmt.Errorf("内嵌运行库成员路径无效：%q", asset.name)
		}
		if _, duplicate := seen[asset.name]; duplicate {
			return "", fmt.Errorf("内嵌运行库成员重复：%q", asset.name)
		}
		seen[asset.name] = struct{}{}
		found = found || asset.name == name
	}
	if !found {
		return "", fmt.Errorf("内嵌运行库包没有请求的DLL：%q", name)
	}
	dir := filepath.Dir(executable)
	var err error
	for _, part := range []string{runtimeDirectoryName, bundle.version} {
		dir, err = ensureRuntimeDirectory(dir, part)
		if err != nil {
			return "", err
		}
	}
	complete := true
	for _, asset := range bundle.assets {
		if subdir := filepath.Dir(filepath.FromSlash(asset.name)); subdir != "." {
			if _, err := ensureRuntimeDirectory(dir, subdir); err != nil {
				return "", err
			}
		}
		same, err := sameRuntimeFile(filepath.Join(dir, filepath.FromSlash(asset.name)), asset.data)
		// 另一进程正在修复时可能短暂读不到文件；取得锁后再作最终检查。
		complete = complete && err == nil && same
	}
	if complete {
		return filepath.Join(dir, name), nil
	}
	// 文件句柄锁同时约束其他进程，避免 Windows 并发替换期间短暂不可读。
	// 完整包的复用不要求创建锁文件，已有正确依赖在只读目录中也可直接使用。
	lock, err := lockRuntimeDirectory(dir)
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(lock)
	for _, asset := range bundle.assets {
		parent := dir
		if subdir := filepath.Dir(filepath.FromSlash(asset.name)); subdir != "." {
			parent, err = ensureRuntimeDirectory(dir, subdir)
			if err != nil {
				return "", err
			}
		}
		if err := ensureRuntimeFile(parent, filepath.Base(asset.name), asset.data); err != nil {
			return "", err
		}
	}
	return filepath.Join(dir, name), nil
}

func lockRuntimeDirectory(dir string) (windows.Handle, error) {
	path := filepath.Join(dir, ".extract.lock")
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		// 不共享句柄即取得跨进程独占权；进程意外退出时系统自动释放。
		handle, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil,
			windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_HIDDEN|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
		if err == nil {
			var info windows.ByHandleFileInformation
			infoErr := windows.GetFileInformationByHandle(handle, &info)
			if infoErr == nil && info.FileAttributes&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_DIRECTORY) == 0 {
				return handle, nil
			}
			windows.CloseHandle(handle)
			return 0, fmt.Errorf("stormlib: 运行库锁文件 %s 无效或不能查询: %v", path, infoErr)
		}
		if !errors.Is(err, windows.ERROR_SHARING_VIOLATION) || time.Now().After(deadline) {
			return 0, fmt.Errorf("stormlib: 无法准备运行库 %s，请确认程序目录可写，或稍后重试: %w", dir, err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func ensureRuntimeDirectory(parent, name string) (string, error) {
	dir := filepath.Join(parent, name)
	if err := os.Mkdir(dir, 0755); err != nil && !errors.Is(err, os.ErrExist) {
		return "", fmt.Errorf("stormlib: 创建运行库目录 %s 失败，请将程序放在可写目录中: %w", dir, err)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", fmt.Errorf("stormlib: 检查运行库目录 %s 失败: %w", dir, err)
	}
	if !info.IsDir() || isRuntimeReparsePoint(info) {
		return "", fmt.Errorf("stormlib: 运行库目录 %s 必须是普通目录，不能是文件或目录链接", dir)
	}
	return dir, nil
}

func isRuntimeReparsePoint(info os.FileInfo) bool {
	if info.Mode()&os.ModeSymlink != 0 {
		return true
	}
	attributes, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && attributes.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
}

// sameRuntimeFile 校验已有文件，不能仅凭存在或长度相同就加载可执行代码。
func sameRuntimeFile(path string, want []byte) (bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() || isRuntimeReparsePoint(info) {
		return false, fmt.Errorf("运行库文件 %s 必须是普通文件，不能是目录或文件链接", path)
	}
	if info.Size() != int64(len(want)) {
		return false, nil
	}
	got, err := os.ReadFile(path)
	return err == nil && bytes.Equal(got, want), err
}

// ensureRuntimeFile 先写同目录临时文件再替换，失败不会留下可被加载的半个 DLL。
// 多个程序同时首次启动时，若另一进程已释放正确文件，就直接复用。
func ensureRuntimeFile(dir, name string, data []byte) error {
	path := filepath.Join(dir, name)
	if same, err := sameRuntimeFile(path, data); err != nil {
		return fmt.Errorf("stormlib: 检查运行库文件失败: %w", err)
	} else if same {
		return nil
	}
	temp, err := os.CreateTemp(dir, ".terraincopy-runtime-*.tmp")
	if err != nil {
		return fmt.Errorf("stormlib: 释放运行库 %s 失败，请确认程序目录可写: %w", path, err)
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	written, writeErr := temp.Write(data)
	if writeErr == nil && written != len(data) {
		writeErr = io.ErrShortWrite
	}
	if writeErr == nil {
		writeErr = temp.Sync()
	}
	if err := errors.Join(writeErr, temp.Close()); err != nil {
		return fmt.Errorf("stormlib: 写入运行库 %s 失败: %w", path, err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		if same, checkErr := sameRuntimeFile(path, data); checkErr == nil && same {
			return nil
		}
		return fmt.Errorf("stormlib: 更新运行库 %s 失败，请确认目录可写且损坏文件未被其他程序占用: %w", path, err)
	}
	return nil
}
