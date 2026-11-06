package special

import (
	"testing"
	"unsafe"
)

func TestR15SpecialDefinitionCOWAndUniverseOwnership(t *testing.T) {
	id := FourCC{'C', '0', '0', '1'}
	d, n, u := r15Special(t, []RawRecord{{TypeID: id, X: 2, Y: 2}}, 0)
	old := d.Info().Key
	image := unsafe.SliceData(d.images[0].rgba)
	a, _, _, _, e := d.RemoveOrigin(2, 2)
	if e != nil {
		t.Fatal(e)
	}
	b, ok, e := a.Append(RawRecord{TypeID: id, X: 4, Y: 4}, Handle{}, n, true)
	if e != nil || !ok {
		t.Fatal(e)
	}
	if d.Info().Key != old || d.Info().RuntimeCount != 1 || u.Info().Key != b.ResourceUniverse().Info().Key || unsafe.SliceData(b.images[0].rgba) != image {
		t.Fatal("运行COW污染旧根或复制固定RGBA")
	}
	removed, _, _, _, e := b.RemoveOrigin(4, 4)
	if e != nil || removed.Info().RuntimeCount != 0 || b.Info().RuntimeCount != 1 || d.Info().Key != old {
		t.Fatal("移除特殊对象未保持各版本独立", e)
	}
}
