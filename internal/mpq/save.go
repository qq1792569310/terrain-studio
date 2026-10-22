// Adapted from terraincopy-go/internal/mpq/save.go; archive APIs were already shared.
// Source project remains independent; this transaction is local to Terrain Studio.
package mpq

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

// Logf 是 mpq 包内部日志回调（类型别名，与调用方的 func(string, ...any) 直接兼容）。
type Logf = func(format string, args ...any)

func nopLogf(string, ...any) {}

var syntheticFileName = regexp.MustCompile(`(?i)^File[0-9a-f]{8}\.[a-z0-9]+$`)

// MapSave 把 files 原子写入 outPath：
// 复制原文件（CAME 命中则用修复副本）→ 临时路径 → OpenRW →
// 预扩容哈希表 → 逐个 Upsert → Flush → Close → Rename 发布。
// 失败时清理临时文件并返回错误，输入和已有输出保持不变。
// 成功只发布 outPath；上层文档服务禁止把不可变基底当作输出。
func MapSave(srcPath, outPath string, files map[string][]byte, logf Logf) error {
	return MapSaveWithDirectory(srcPath, outPath, files, nil, logf)
}

// MapSaveWithDirectory 在源文件保持不变时复用本次操作取得的完整目录，减少重复枚举。
// 快照不适用时执行普通枚举；匿名文件保护、原子保存和回读校验保持一致。
func MapSaveWithDirectory(srcPath, outPath string, files map[string][]byte, directory *DirectorySnapshot, logf Logf) error {
	return SaveChecked(srcPath, outPath, files, directory, SaveChecks{}, logf)
}

// saveChecked owns its cloned byte maps and holds the output publication lock.
func saveChecked(srcPath, outPath string, files map[string][]byte, deletes []string, directory *DirectorySnapshot, checks SaveChecks, logf Logf) error {
	if logf == nil {
		logf = nopLogf
	}
	writeNames := make([]string, 0, len(files))
	seen := make(map[string]string, len(files))
	for name := range files {
		if err := validateFileName(name); err != nil {
			return err
		}
		key := saveMemberKey(name)
		if previous, exists := seen[key]; exists {
			return fmt.Errorf("mpq: 写入文件名重复: %q 与 %q", previous, name)
		}
		seen[key] = name
		writeNames = append(writeNames, name)
	}
	slices.Sort(writeNames)
	dir := filepath.Dir(outPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("mpq: 创建输出目录 %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".terrain-studio-save-*.w3x")
	if err != nil {
		return fmt.Errorf("mpq: 创建临时文件: %w", err)
	}
	tmpName := tmp.Name()
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("mpq: 关闭临时文件: %w", err)
	}
	defer func() {
		os.Remove(tmpName) // 成功 replace 后文件已不存在，Remove 静默失败无妨
	}()

	base := srcPath
	var off int
	var protected bool
	if len(files) != 0 || len(deletes) != 0 {
		var err error
		off, protected, err = DetectCAME(srcPath)
		if err != nil {
			return err
		}
	}
	if protected {
		logf("[MPQ] 检测到 CAME 深度保护 (MPQ 头偏移 %d)，写入基底使用修复副本", off)
		fixed := tmpName + ".came"
		defer os.Remove(fixed) // 修复失败时也清理半成品副本
		if rerr := RepairCAMETo(srcPath, fixed, off); rerr != nil {
			return rerr
		}
		base = fixed
	}
	matchedBeforeCopy := directory.matches(base)
	if err := copyFile(base, tmpName); err != nil {
		return err
	}
	if err := checks.verifyCopy(srcPath, base, tmpName); err != nil {
		return err
	}
	// An unchanged document is a byte-preserving copy, including protected and
	// anonymous entries. Do not open RW or normalize its archive header.
	if len(files) == 0 && len(deletes) == 0 {
		if err := checks.verifyMembers(tmpName, files); err != nil {
			return err
		}
		if err := checks.publishVerified(srcPath, tmpName, outPath); err != nil {
			return err
		}
		logf("[MPQ] 未修改地图原样另存：%s", outPath)
		return nil
	}

	// 名称快照只能在只读句柄建立，且不能把 FileXXXXXXXX 索引入口
	// 当作删除授权；先对尚未修改的临时副本核实每一个真实名称。
	if len(deletes) != 0 {
		readOnly, err := Open(tmpName)
		if err != nil {
			return err
		}
		for _, name := range deletes {
			present, err := HasNamedMember(readOnly, name)
			if err == nil && !present {
				err = fmt.Errorf("%w: 待删除名称 %s 不对应基底真实成员", ErrSaveInvariant, name)
			}
			if err != nil {
				readOnly.Close() //nolint:errcheck
				return err
			}
		}
		if err = readOnly.Close(); err != nil {
			return err
		}
	}
	arch, err := OpenRW(tmpName)
	if err != nil {
		return err
	}
	fail := func(err error) error {
		arch.Close() //nolint:errcheck —— 关闭释放句柄，所有改动只留在随后删除的临时副本
		return err
	}

	names, err := directoryForSave(arch, base, directory, matchedBeforeCopy)
	if err != nil {
		return fail(err)
	}
	capacity := SuggestMaxFileCount(len(names), len(files))
	// 删除也可能释放一个被其它名称引用的数据块，必须在首次修改前
	// 与写入、原生内部成员一起核实完整哈希/块映射。
	changedNames := append(slices.Clone(writeNames), deletes...)
	safety, err := inspectSaveTableSafety(arch, names, changedNames)
	if err != nil {
		return fail(err)
	}
	if safety.UnhashedBlocks != 0 {
		// Native Flush reuses such disk blocks even without SetMaxFileCount.
		// Merely retaining the original hash table cannot preserve their bytes.
		return fail(fmt.Errorf("%w：块表含%d个没有名称哈希指向的有效块；原生保存可能复用这些块，当前只允许未修改地图原样另存", ErrUnsafeArchiveWrite, safety.UnhashedBlocks))
	}
	anonymous := false
	for _, name := range names {
		if syntheticFileName.MatchString(name) {
			anonymous = true
			break
		}
	}
	if anonymous || !safety.CanRehash {
		// Enumeration can also repeat one known name for several hashes that
		// address a shared block. Rehashing that list loses unenumerated aliases.
		logf("[MPQ] 保留原哈希表：未知名称%d，共享块%d，无名称哈希的有效块%d，重复名称哈希%d，特殊条目%d", safety.UnknownHashes, safety.SharedBlocks, safety.UnhashedBlocks, safety.AmbiguousHashes, safety.SpecialEntries)
		if demand, capacityErr := InspectWriteCapacity(arch, writeNames); capacityErr != nil {
			return fail(fmt.Errorf("%w：需保留原哈希表但无法证明写入容量：%w", ErrUnsafeArchiveWrite, capacityErr))
		} else {
			logf("[MPQ] 目录容量：新增%d、覆盖%d、额外内部成员%d；哈希可用%d/%d槽，文件表最多可用%d/%d槽", demand.NewFiles, demand.Replaced, demand.InternalAdditional, demand.HashFree+demand.HashDeleted, demand.HashSlots, demand.FileSlots-demand.FileCount, demand.FileSlots)
			if err := archiveCapacityRejection(srcPath, demand); err != nil {
				return fail(err)
			}
		}
	} else if err := arch.SetMaxFileCount(capacity); err != nil {
		// 原工具此处会"修剪资源后重试"；MVP 仅告警继续（槽位充足时仍可写入）。
		logf("[MPQ] 警告: SetMaxFileCount(%d) 失败: %v（槽位不足时写入会报 err=112）", capacity, err)
	} else {
		logf("[MPQ] 哈希表容量检查完成: 至少 %d 槽（现有 %d 个文件 + 新写 %d 个）", capacity, len(names), len(files))
	}

	for _, name := range deletes {
		if err := arch.Remove(name); err != nil {
			return fail(fmt.Errorf("mpq: 删除 %s: %w", name, err))
		}
	}
	for _, name := range writeNames {
		if err := arch.Upsert(name, files[name]); err != nil {
			return fail(err)
		}
	}
	if err := arch.Flush(); err != nil {
		return fail(err)
	}
	if err := arch.Close(); err != nil {
		return err
	}
	if err := checks.verifyMembers(tmpName, files); err != nil {
		return err
	}
	if err := checks.publishVerified(srcPath, tmpName, outPath); err != nil {
		return err
	}
	logf("[MPQ] 写回完成: %s（写入 %d 个文件，删除 %d 个文件）", outPath, len(files), len(deletes))
	return nil
}

// 完成关闭后重新解压读取，确认提交给用户的文件包含全部请求写入的数据。
func verifySavedFiles(path string, names []string, files map[string][]byte) error {
	a, err := Open(path)
	if err != nil {
		return fmt.Errorf("mpq: 验证输出: %w", err)
	}
	defer a.Close()
	read := a.Read
	if reusable, ok := a.(interface {
		ReadBuffer(string, []byte) ([]byte, error)
	}); ok {
		// 保存内容已在内存中，以最大预期长度分配一次回读工作区。
		// 每次仍重新解压完整文件并逐字节比较，不降低提交前的验证强度。
		maxSize := 0
		for _, name := range names {
			maxSize = max(maxSize, len(files[name]))
		}
		buffer := make([]byte, maxSize)
		read = func(name string) ([]byte, error) {
			got, err := reusable.ReadBuffer(name, buffer)
			if err == nil {
				buffer = got
			}
			return got, err
		}
	}
	for _, name := range names {
		got, err := read(name)
		if err != nil {
			return fmt.Errorf("mpq: 验证输出 %s: %w", name, err)
		}
		if !bytes.Equal(got, files[name]) {
			return fmt.Errorf("mpq: 验证输出 %s: 写回字节与请求不一致", name)
		}
	}
	return nil
}

// copyFile 把 src 复制到 dst（覆盖已有 dst）。
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("mpq: 复制基底 %s: %w", src, err)
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("mpq: 复制基底 %s: %w", dst, err)
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close() //nolint:errcheck
		return fmt.Errorf("mpq: 复制基底 %s → %s: %w", src, dst, err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("mpq: 复制基底 %s → %s: %w", src, dst, err)
	}
	return nil
}
