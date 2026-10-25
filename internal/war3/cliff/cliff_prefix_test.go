package cliff

import (
	"crypto/sha256"
	"testing"
)

// 直接核opaque前缀验证，不把随机几何输出反推成独立作者金值。
func TestR14CliffPrefixStableUniverseAndFullNProjection(t *testing.T) {
	_, _, source := r10TopologyFixture(t, 9, 9, 4, false, 1, true)
	for _, n := range []int{15, 16, 17} {
		b := *source
		b.info.UniverseKey = Key{0x14}
		b.cliff = make([]FourCC, n)
		for i := range b.cliff {
			b.cliff[i] = FourCC{'C', 'L', 'd', 'i'}
		}
		b.info.Key = sha256.Sum256([]byte{byte(n), 1})
		b.info.CliffPaletteKey = CliffPaletteKey(b.cliff)
		a := b
		a.cliff = append(append([]FourCC(nil), b.cliff...), FourCC{'C', 'L', 'g', 'r'})
		a.info.Key = sha256.Sum256([]byte{byte(n), 2})
		a.info.CliffPaletteKey = CliffPaletteKey(a.cliff)
		p, e := CompileCliffPrefix(CliffPrefixInput{UniverseKey: Key{0x14}, Before: &b, After: &a, BeforeIDs: b.cliff, AfterIDs: a.cliff, MaxOwnedBytes: 1 << 20, MaxExportBytes: 1 << 20})
		if e != nil || p.Info().BeforeCount != uint32(n) || p.Info().AfterCount != uint32(n+1) || p.AfterCatalog() != &a {
			t.Fatal("真实完整N前缀被截成16", n, e)
		}
		stored := uint8(uint32(n)<<4) >> 4
		want := []uint8{15, 0, 1}[n-15]
		if stored != want {
			t.Fatal("原byte投影错误")
		}
		if e = p.Validate(&b, b.cliff); e != nil {
			t.Fatal(e)
		}
		if !b.PrefixCompatible(&a) {
			t.Fatal("同universe旧CP根与新目录不能并存")
		}
		bad := append([]FourCC(nil), a.cliff...)
		bad[0] = FourCC{'X'}
		if _, e = CompileCliffPrefix(CliffPrefixInput{UniverseKey: Key{0x14}, Before: &b, After: &a, BeforeIDs: b.cliff, AfterIDs: bad, MaxOwnedBytes: 1 << 20, MaxExportBytes: 1 << 20}); e == nil {
			t.Fatal("旧头改义被接纳")
		}
		if _, e = CompileCliffPrefix(CliffPrefixInput{UniverseKey: Key{0x15}, Before: &b, After: &a, BeforeIDs: b.cliff, AfterIDs: a.cliff, MaxOwnedBytes: 1 << 20, MaxExportBytes: 1 << 20}); e == nil {
			t.Fatal("异资源universe被接纳")
		}
	}
}
