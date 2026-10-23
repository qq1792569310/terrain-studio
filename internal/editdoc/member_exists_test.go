package editdoc

import (
	"errors"
	"reflect"
	"testing"
)

type r6PresenceReader struct {
	reads, queries int
	names          []string
	err            error
}

func (r *r6PresenceReader) read(string) ([]byte, error) {
	r.reads++
	return nil, errors.New("存在查询不应读正文")
}
func (r *r6PresenceReader) close() error { return nil }
func (r *r6PresenceReader) has(s string) (bool, error) {
	r.queries++
	r.names = append(r.names, s)
	return s == "models\\empty.mdl", r.err
}

func TestR6OriginalMemberPresenceIsReadOnly(t *testing.T) {
	d := fixtureDocument(t, 3, 3, 0, OpenOptions{})
	r := &r6PresenceReader{}
	d.reader = r
	state := d.State()
	cacheUsed, items := d.cache.used, len(d.cache.items)
	for _, q := range []struct {
		name    string
		present bool
	}{{"war3map.w3e", true}, {"war3map.doo", true}, {"Models/EMPTY.MDL", true}, {"models/missing.mdx", false}} {
		got, e := d.HasOriginalMember(q.name)
		if e != nil || got != q.present {
			t.Fatal(q, got, e)
		}
	}
	if r.reads != 0 || r.queries != 2 || !reflect.DeepEqual(r.names, []string{"models\\empty.mdl", "models\\missing.mdx"}) || !reflect.DeepEqual(state, d.State()) || d.cache.used != cacheUsed || len(d.cache.items) != items {
		t.Fatal("存在查询改变状态/cache或读正文")
	}
	marker := errors.New("归档存在查询失败")
	r.err = marker
	if _, e := d.HasOriginalMember("a"); !errors.Is(e, marker) || errors.Is(e, ErrMemberNotFound) {
		t.Fatal(e)
	}
	for _, name := range []string{"", "../x", "C:/x", "a//b", "a\x00b"} {
		if _, e := d.HasOriginalMember(name); !errors.Is(e, ErrInvalidEdit) {
			t.Fatal(name, e)
		}
	}
	d.reader = &fixtureReader{files: map[string][]byte{}, reads: map[string]int{}}
	if _, e := d.HasOriginalMember("a"); !errors.Is(e, ErrUnsupported) {
		t.Fatal("旧reader必需合同被扩展", e)
	}
	d.dooPresent = false
	if got, e := d.HasOriginalMember("war3map.doo"); e != nil || got {
		t.Fatal(got, e)
	}
	if e := d.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e := d.HasOriginalMember("a"); !errors.Is(e, ErrClosed) {
		t.Fatal(e)
	}
}
