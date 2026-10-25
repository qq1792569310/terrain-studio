package editdoc

import (
	"errors"
	"reflect"
	"terrainstudiokaijuv3/internal/mpq"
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

type r15SizeReader struct {
	r6PresenceReader
	sizes int
	n     uint64
}

func (r *r15SizeReader) size(name string) (uint64, error) {
	r.sizes++
	r.names = append(r.names, name)
	return r.n, r.err
}

type r15ArchiveWithoutSize struct {
	mpq.Archive
	present bool
	reads   int
}

func (a *r15ArchiveWithoutSize) HasNamedMember(string) (bool, error) { return a.present, nil }
func (a *r15ArchiveWithoutSize) Read(string) ([]byte, error) {
	a.reads++
	return nil, errors.New("尺寸查询不得Read")
}

type r15ArchiveWithSize struct {
	*r15ArchiveWithoutSize
	sizes   int
	failure error
}

func (a *r15ArchiveWithSize) Size(string) (uint32, error) { a.sizes++; return 0xffffffff, a.failure }

func TestR15OriginalMemberSizeAndUnsupportedNoRead(t *testing.T) {
	t.Run("archive-optional-size-without-read", func(t *testing.T) {
		plain := &r15ArchiveWithoutSize{present: true}
		reader := archiveReader{archive: plain}
		if _, e := reader.size("models\\x.mdl"); !errors.Is(e, ErrUnsupported) || plain.reads != 0 {
			t.Fatal("缺可选Size反而Read/扩Archive接口", e)
		}
		sized := &r15ArchiveWithSize{r15ArchiveWithoutSize: plain}
		reader.archive = sized
		if n, e := reader.size("models\\x.mdl"); e != nil || n != 0xffffffff || sized.sizes != 1 || plain.reads != 0 {
			t.Fatal("可选uint32 Size未保全", n, e)
		}
		marker := errors.New("真实胜出成员Size错误")
		sized.failure = marker
		if _, e := reader.size("models\\x.mdl"); !errors.Is(e, marker) || plain.reads != 0 {
			t.Fatal("Size错误被吞或Read回退", e)
		}
		plain.present = false
		count := sized.sizes
		if _, e := reader.size("models\\missing.mdl"); !errors.Is(e, ErrMemberNotFound) || sized.sizes != count || plain.reads != 0 {
			t.Fatal("缺失成员仍Size/Read", e)
		}
	})
	d := fixtureDocument(t, 3, 3, 0, OpenOptions{})
	r := &r15SizeReader{n: 123}
	d.reader = r
	before := d.State()
	for _, q := range []struct {
		name string
		want uint64
	}{{"war3map.w3e", uint64(len(d.rawTerrain))}, {"war3map.doo", uint64(len(d.rawDoodads))}, {"Models/EMPTY.MDL", 123}} {
		n, e := d.OriginalMemberSize(q.name)
		if e != nil || n != q.want {
			t.Fatal(q, n, e)
		}
	}
	if r.reads != 0 || r.sizes != 1 || !reflect.DeepEqual(before, d.State()) {
		t.Fatal("size触发read或改作者")
	}
	d.reader = &r6PresenceReader{}
	if _, e := d.OriginalMemberSize("models/x.mdl"); !errors.Is(e, ErrUnsupported) {
		t.Fatal(e)
	}
	for _, name := range []string{"../x", "C:/x", "a//b", "a\x00b"} {
		if _, e := d.OriginalMemberSize(name); !errors.Is(e, ErrInvalidEdit) {
			t.Fatal(name, e)
		}
	}
}
