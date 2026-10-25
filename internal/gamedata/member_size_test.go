package gamedata

import (
	"errors"
	"os"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
)

type r15SizeArchive struct {
	mpq.Archive
	path    string
	present bool
	size    uint32
	failure error
	trace   *[]string
}

func (a *r15SizeArchive) Path() string { return a.path }
func (a *r15SizeArchive) HasNamedMember(name string) (bool, error) {
	*a.trace = append(*a.trace, "has:"+a.path+":"+name)
	return a.present, nil
}
func (a *r15SizeArchive) Size(name string) (uint32, error) {
	*a.trace = append(*a.trace, "size:"+a.path+":"+name)
	return a.size, a.failure
}
func (a *r15SizeArchive) Read(string) ([]byte, error) { panic("Size不得先读取正文") }
func (a *r15SizeArchive) Has(string) bool             { panic("Size不得吞存在查询错误") }

func TestR15GameDataMemberSizeKeepsSelectedSource(t *testing.T) {
	var trace []string
	patch := &r15SizeArchive{path: "patch", trace: &trace}
	base := &r15SizeArchive{path: "base", present: true, size: 3419, trace: &trace}
	c := &Client{archives: []mpq.Archive{patch, base}}
	n, source, err := c.SizeSource("Doodads/model.mdx")
	if err != nil || n != 3419 || source != "base" || !reflect.DeepEqual(trace, []string{`has:patch:Doodads\model.mdx`, `has:base:Doodads\model.mdx`, `size:base:Doodads\model.mdx`}) {
		t.Fatal(n, source, trace, err)
	}
	fault := errors.New("最高覆盖尺寸损坏")
	patch.present, patch.failure = true, fault
	trace = nil
	if _, source, err = c.SizeSource("x"); source != "patch" || !errors.Is(err, fault) || len(trace) != 2 {
		t.Fatal("坏覆盖回退下层", source, trace, err)
	}
	patch.present, base.present = false, false
	if _, _, err = c.SizeSource("missing"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	c.archives = nil
	if _, _, err = c.SizeSource("x"); !errors.Is(err, os.ErrClosed) {
		t.Fatal(err)
	}
	if _, _, err = (*Client)(nil).SizeSource("x"); !errors.Is(err, os.ErrClosed) {
		t.Fatal(err)
	}
}
