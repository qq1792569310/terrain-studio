package gamedata

import (
	"errors"
	"os"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
)

// 嵌入未调用的完整接口，测试只允许真实名称查询；Read/Has一旦被用即失败。
type r6PresenceArchive struct {
	mpq.Archive
	path    string
	present bool
	failure error
	trace   *[]string
}

func (a *r6PresenceArchive) Path() string { return a.path }
func (a *r6PresenceArchive) HasNamedMember(name string) (bool, error) {
	*a.trace = append(*a.trace, a.path+":"+name)
	return a.present, a.failure
}
func (a *r6PresenceArchive) Has(string) bool             { panic("存在查询不能走吞错误Has") }
func (a *r6PresenceArchive) Read(string) ([]byte, error) { panic("存在查询不能读正文") }
func TestR6GameDataPresenceKeepsArchiveOrderAndErrors(t *testing.T) {
	var trace []string
	patch := &r6PresenceArchive{path: "patch", trace: &trace}
	base := &r6PresenceArchive{path: "base", present: true, trace: &trace}
	c := &Client{archives: []mpq.Archive{patch, base}}
	found, source, err := c.HasSource("dir/model.mdl")
	if err != nil || !found || source != "base" || !reflect.DeepEqual(trace, []string{`patch:dir\model.mdl`, `base:dir\model.mdl`}) {
		t.Fatal(found, source, trace, err)
	}
	trace = nil
	bad := errors.New("真实名称表损坏")
	patch.failure = bad
	found, source, err = c.HasSource("x")
	var detail *PresenceError
	if found || source != "patch" || !errors.Is(err, bad) || !errors.As(err, &detail) || detail.Source != "patch" || len(trace) != 1 {
		t.Fatal("坏查询被视为缺失或换归档", source, trace, err)
	}
	c.archives = nil
	if _, _, err = c.HasSource("x"); !errors.Is(err, os.ErrClosed) {
		t.Fatal("关闭后存在查询成功", err)
	}
	c.archives = []mpq.Archive{patch}
	if _, _, err = c.HasSource("x\x00y"); err == nil {
		t.Fatal("NUL成员名未拒绝")
	}
}
