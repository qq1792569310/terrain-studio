package mpq

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"terrainstudiokaijuv3/internal/pathidentity"
)

var ErrBaseChanged = errors.New("mpq: 不可变地图基底发生变化")
var ErrSaveInvariant = errors.New("mpq: 保存后成员保留校验失败")

// SaveChecks binds an immutable base and verifies known document members.
// Unread/anonymous members remain in the copied archive; they are never rebuilt
// from enumeration names. These checks do not claim a power-loss guarantee.
type SaveChecks struct {
	BaseSHA256      string
	Members         map[string][]byte // The expected post-save bytes of known present members.
	Missing         []string          // Known absent members which must remain absent.
	BeforePublish   func() error      // Optional revision guard; called before Rename.
	PublishedSHA256 *string           // 可选的实际发布字节身份；只在成员验证和原子替换成功后写入。
}

func (s SaveChecks) publishVerified(source, temporary, output string) error {
	var digest string
	if s.PublishedSHA256 != nil {
		var err error
		digest, err = fileSHA256(temporary)
		if err != nil {
			return err
		}
	}
	if err := s.beforePublish(source); err != nil {
		return err
	}
	if err := os.Rename(temporary, output); err != nil {
		return fmt.Errorf("mpq: 替换输出文件 %s: %w", output, err)
	}
	if s.PublishedSHA256 != nil {
		*s.PublishedSHA256 = digest
	}
	return nil
}

// Serializes publication to one canonical output within this process. Service
// operations additionally hold their document operation lock through MarkSaved.
type saveOutputLock struct {
	mu    sync.Mutex
	users int
}

var saveOutputLocks = struct {
	sync.Mutex
	paths map[string]*saveOutputLock
}{paths: make(map[string]*saveOutputLock)}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func canonicalSaveOutput(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	parent, err := pathidentity.Canonical(filepath.Dir(abs))
	if err != nil {
		return "", err
	}
	// Resolve the parent, not the destination symlink: Rename replaces the
	// destination directory entry itself rather than following that link.
	name := filepath.Base(abs)
	if runtime.GOOS == "windows" {
		name = strings.ToLower(name)
	}
	return filepath.Join(parent, name), nil
}

func lockOutput(path string) (func(), error) {
	abs, err := canonicalSaveOutput(path)
	if err != nil {
		return nil, err
	}
	saveOutputLocks.Lock()
	value := saveOutputLocks.paths[abs]
	if value == nil {
		value = &saveOutputLock{}
		saveOutputLocks.paths[abs] = value
	}
	value.users++
	saveOutputLocks.Unlock()
	value.mu.Lock()
	return func() {
		value.mu.Unlock()
		saveOutputLocks.Lock()
		defer saveOutputLocks.Unlock()
		value.users--
		if value.users == 0 {
			delete(saveOutputLocks.paths, abs)
		}
	}, nil
}

func cloneSaveMembers(members map[string][]byte) (map[string][]byte, error) {
	out := make(map[string][]byte, len(members))
	seen := make(map[string]bool, len(members))
	for name, data := range members {
		if err := validateFileName(name); err != nil {
			return nil, err
		}
		key := saveMemberKey(name)
		if seen[key] {
			return nil, fmt.Errorf("mpq: 写入/校验成员名称重复 %q", name)
		}
		seen[key] = true
		out[name] = bytes.Clone(data)
	}
	return out, nil
}

// MPQ names are byte strings. Fold ASCII for collision checks, preserving the
// original spelling/bytes for writing; Unicode lowercasing can change a hash.
func saveMemberKey(name string) string {
	b := []byte(name)
	for i, c := range b {
		if c == '/' {
			b[i] = '\\'
		} else if c >= 'A' && c <= 'Z' {
			b[i] += 'a' - 'A'
		}
	}
	return string(b)
}

func findSaveMember(members map[string][]byte, name string) ([]byte, bool) {
	key := saveMemberKey(name)
	for candidate, data := range members {
		if saveMemberKey(candidate) == key {
			return data, true
		}
	}
	return nil, false
}

// SaveChecked publishes a copied archive only after base identity, written bytes
// and caller-declared preservation invariants are verified. Failure preserves
// the input and any previous output. Empty writes perform an unchanged Save As.
func SaveChecked(srcPath, outPath string, writes map[string][]byte, directory *DirectorySnapshot, checks SaveChecks, logf Logf) error {
	return SaveCheckedChanges(srcPath, outPath, writes, nil, directory, checks, logf)
}

// SaveCheckedChanges 将写入与删除作为同一次保存处理。删除必须指向基底的
// 真实名称成员；空文件仍然是写入，不能用 nil 字节切片表示删除。
func SaveCheckedChanges(srcPath, outPath string, writes map[string][]byte, deletes []string, directory *DirectorySnapshot, checks SaveChecks, logf Logf) error {
	if strings.TrimSpace(srcPath) == "" || strings.TrimSpace(outPath) == "" {
		return fmt.Errorf("mpq: 保存路径为空")
	}
	var err error
	writes, err = cloneSaveMembers(writes)
	if err != nil {
		return err
	}
	checks.Members, err = cloneSaveMembers(checks.Members)
	if err != nil {
		return err
	}
	checks.Missing = slices.Clone(checks.Missing)
	deletes = slices.Clone(deletes)
	deleted := make(map[string]bool, len(deletes))
	for i, name := range deletes {
		if err := validateFileName(name); err != nil {
			return err
		}
		key := saveMemberKey(name)
		if deleted[key] {
			return fmt.Errorf("mpq: 删除成员名称重复 %q", name)
		}
		deleted[key] = true
		// 原生 RemoveFile 不接受 '/' 别名；仅统一分隔符，保留名称字节。
		deletes[i] = strings.ReplaceAll(name, "/", "\\")
		if _, exists := findSaveMember(writes, name); exists {
			return fmt.Errorf("%w: %s 同时声明写入与删除", ErrSaveInvariant, name)
		}
		if _, exists := findSaveMember(checks.Members, name); exists {
			return fmt.Errorf("%w: %s 同时声明存在与删除", ErrSaveInvariant, name)
		}
		checks.Missing = append(checks.Missing, name)
	}
	slices.Sort(deletes)
	for i, name := range checks.Missing {
		if err := validateFileName(name); err != nil {
			return err
		}
		key := saveMemberKey(name)
		checks.Missing[i] = key
		if _, exists := findSaveMember(checks.Members, key); exists {
			return fmt.Errorf("%w: %s 同时声明存在与缺失", ErrSaveInvariant, key)
		}
		if _, exists := findSaveMember(writes, key); exists {
			return fmt.Errorf("%w: %s 不能同时写入且保持缺失", ErrSaveInvariant, key)
		}
	}
	for name, data := range writes {
		if expected, ok := findSaveMember(checks.Members, name); ok && !bytes.Equal(expected, data) {
			return fmt.Errorf("%w: %s 写集与预期成员不一致", ErrSaveInvariant, name)
		}
	}
	if checks.BaseSHA256 != "" {
		value, err := hex.DecodeString(checks.BaseSHA256)
		if err != nil || len(value) != sha256.Size {
			return fmt.Errorf("mpq: 基底SHA256无效")
		}
		checks.BaseSHA256 = strings.ToLower(checks.BaseSHA256)
	}
	unlock, err := lockOutput(outPath)
	if err != nil {
		return err
	}
	defer unlock()
	actual, err := fileSHA256(srcPath)
	if err != nil {
		return fmt.Errorf("mpq: 读取保存基底: %w", err)
	}
	if checks.BaseSHA256 != "" && actual != checks.BaseSHA256 {
		return ErrBaseChanged
	}
	checks.BaseSHA256 = actual
	return saveChecked(srcPath, outPath, writes, deletes, directory, checks, logf)
}

func (s SaveChecks) verifyCopy(source, base, copied string) error {
	actual, err := fileSHA256(source)
	if err != nil {
		return err
	}
	if actual != s.BaseSHA256 {
		return ErrBaseChanged
	}
	expected := actual
	if base != source {
		expected, err = fileSHA256(base)
		if err != nil {
			return err
		}
	}
	got, err := fileSHA256(copied)
	if err != nil {
		return err
	}
	if got != expected {
		return fmt.Errorf("%w: 基底复制字节不一致", ErrSaveInvariant)
	}
	return nil
}

func (s SaveChecks) verifyMembers(path string, writes map[string][]byte) error {
	expected := make(map[string][]byte, len(s.Members)+len(writes))
	for name, data := range s.Members {
		if _, written := findSaveMember(writes, name); !written {
			expected[name] = data
		}
	}
	for name, data := range writes {
		expected[name] = data
	}
	names := make([]string, 0, len(expected))
	for name := range expected {
		names = append(names, name)
	}
	slices.Sort(names)
	if len(names) > 0 {
		if err := verifySavedFiles(path, names, expected); err != nil {
			return fmt.Errorf("%w: %w", ErrSaveInvariant, err)
		}
	}
	if len(s.Missing) > 0 {
		a, err := Open(path)
		if err != nil {
			return err
		}
		defer a.Close()
		for _, name := range s.Missing {
			found, err := HasNamedMember(a, name)
			if err != nil {
				return err
			}
			if found {
				return fmt.Errorf("%w: 不应新增 %s", ErrSaveInvariant, name)
			}
		}
	}
	if len(names) == 0 && len(s.Missing) == 0 {
		a, err := Open(path)
		if err != nil {
			return fmt.Errorf("mpq: 验证未修改地图归档: %w", err)
		}
		if err := a.Close(); err != nil {
			return err
		}
	}
	return nil
}

func (s SaveChecks) beforePublish(source string) error {
	if s.BeforePublish != nil {
		if err := s.BeforePublish(); err != nil {
			return err
		}
	}
	actual, err := fileSHA256(source)
	if err != nil {
		return err
	}
	if actual != s.BaseSHA256 {
		return ErrBaseChanged
	}
	return nil
}
