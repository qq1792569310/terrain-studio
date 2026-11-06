package mdx

import (
	"math"
	"testing"
)

func TestPRE2RandomFloatWords(t *testing.T) {
	// 事前冻结随机词的尾数与符号边界，不从产品输出生成期望。
	for _, c := range []struct {
		word, unsigned, signed uint32
	}{
		{0, 0, 0xbf800000},
		{1, 0x34000000, 0xbf7ffffe},
		{0x007fffff, 0x3f7ffffe, 0xb4000000},
		{0x3fc00000, 0x3f000000, 0xbf000000},
		{0x80000000, 0, 0x3f800000},
		{0x80000001, 0x34000000, 0x3f7ffffe},
		{0x807fffff, 0x3f7ffffe, 0x34000000},
		{0xbfc00000, 0x3f000000, 0x3f000000},
	} {
		if got := p2unsigned(c.word); got != float64(math.Float32frombits(c.unsigned)) {
			t.Fatalf("随机词%08x的无符号映射不同：%g", c.word, got)
		}
		if got := p2signed(c.word); got != float64(math.Float32frombits(c.signed)) {
			t.Fatalf("随机词%08x的有符号映射不同：%g", c.word, got)
		}
	}
}
