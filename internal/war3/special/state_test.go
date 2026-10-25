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
	var owned uint64
	seen := map[uintptr]bool{}
	for _, q := range []*Definition{d, a, b} {
		if e = q.VisitOwnedAllocations(func(x LayerAllocation) error {
			if !seen[x.Identity] {
				seen[x.Identity] = true
				owned += x.Bytes
			}
			return nil
		}); e != nil {
			t.Fatal(e)
		}
	}
	if owned >= d.DynamicOwnedBytes()+a.DynamicOwnedBytes()+b.DynamicOwnedBytes() {
		t.Fatal("共享源目录未从并集去重")
	}
	saved := u.limits
	u.limits.MaxOwnedBytes = 1
	if _, _, _, _, e = b.RemoveOrigin(4, 4); e == nil {
		t.Fatal("分配前未拒绝峰值")
	}
	u.limits = saved
	if b.Info().RuntimeCount != 1 {
		t.Fatal("预算失败改变根")
	}
}
