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
