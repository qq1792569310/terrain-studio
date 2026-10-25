package gamedata

import (
	"fmt"
	"os"
	"strings"

	"terrainstudiokaijuv3/internal/mpq"
)

// PresenceError保存在性失败的归档，不把坏查询降成不存在。
type PresenceError struct {
	Path, Source string
	Cause        error
}

func (e *PresenceError) Error() string {
	return fmt.Sprintf("客户端存在查询%s（%s）：%v", e.Path, e.Source, e.Cause)
}
func (e *PresenceError) Unwrap() error { return e.Cause }

// HasSource仅查询真实名称，原归档优先序/锁/关闭边界与读取一致；不读正文。
func (c *Client) HasSource(name string) (bool, string, error) {
	if c == nil {
		return false, "", os.ErrClosed
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	name = strings.ReplaceAll(name, "/", `\`)
	if name == "" || strings.ContainsRune(name, 0) {
		return false, "", &PresenceError{Path: name, Cause: fmt.Errorf("成员名为空或含NUL")}
	}
	open := false
	for _, a := range c.archives {
		if a == nil {
			continue
		}
		open = true
		present, err := mpq.HasNamedMember(a, name)
		if err != nil {
			return false, a.Path(), &PresenceError{Path: name, Source: a.Path(), Cause: err}
		}
		if present {
			return true, a.Path(), nil
		}
	}
	if !open {
		return false, "", os.ErrClosed
	}
	return false, "", nil
}

// SizeSource只向真实胜出归档查询未压缩尺寸，坏覆盖不回退或读取正文。
func (c *Client) SizeSource(name string) (uint64, string, error) {
	if c == nil {
		return 0, "", os.ErrClosed
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	name = strings.ReplaceAll(name, "/", `\`)
	if name == "" || strings.ContainsRune(name, 0) {
		return 0, "", &PresenceError{Path: name, Cause: fmt.Errorf("成员名为空或含NUL")}
	}
	open := false
	for _, archive := range c.archives {
		if archive == nil {
			continue
		}
		open = true
		present, err := mpq.HasNamedMember(archive, name)
		if err != nil {
			return 0, archive.Path(), &PresenceError{Path: name, Source: archive.Path(), Cause: err}
		}
		if !present {
			continue
		}
		sized, ok := archive.(interface{ Size(string) (uint32, error) })
		if !ok {
			return 0, archive.Path(), &PresenceError{Path: name, Source: archive.Path(), Cause: fmt.Errorf("胜出归档没有只读尺寸接口")}
		}
		n, err := sized.Size(name)
		if err != nil {
			return 0, archive.Path(), &PresenceError{Path: name, Source: archive.Path(), Cause: err}
		}
		return uint64(n), archive.Path(), nil
	}
	if !open {
		return 0, "", os.ErrClosed
	}
	return 0, "", fmt.Errorf("gamedata: 客户端归档中没有 %s: %w", name, os.ErrNotExist)
}
