package special

import (
	"math"
	"testing"
)

func TestR9SpecialHeightRuleSource(t *testing.T) {
	// 前四例的商为精确整数；1234属于既有water向零适配合同，不冒原机CRT实测。
	for _, tc := range []struct {
		value float32
		layer int32
	}{{1536, 14}, {1792, 16}, {-256, 0}, {-384, -1}, {1234, 11}} {
		d, e := CompileHeight(HeightInput{tc.value, Key{7}})
		if e != nil {
			t.Fatal(e)
		}
		i := d.Info()
		actual, e := d.Ground().InitialMinLayer()
		if e != nil || actual != tc.layer || i.MaxLayer != tc.layer || i.ValueBits != math.Float32bits(tc.value) || i.SourceKey != (Key{7}) || i.Key == (Key{}) {
			t.Fatalf("真实字段编译不符：%+v %d %v", i, actual, e)
		}
		if d.Ground() != d.Ground() {
			t.Fatal("不可变Ground重复物化")
		}
	}
	a, _ := CompileHeight(HeightInput{1536, Key{1}})
	b, _ := CompileHeight(HeightInput{1536, Key{2}})
	if a.Info().Key == b.Info().Key {
		t.Fatal("同值不同源未锁身份")
	}
	for _, in := range []HeightInput{{1536, Key{}}, {float32(math.NaN()), Key{1}}, {float32(math.Inf(1)), Key{1}}, {math.MaxFloat32, Key{1}}} {
		if d, e := CompileHeight(in); e == nil || d != nil {
			t.Fatalf("错误字段被接受：%+v", in)
		}
	}
	var nilHeight *HeightDefinition
	if nilHeight.Ground() != nil || nilHeight.Info() != (HeightInfo{}) {
		t.Fatal("空规则冒默认值")
	}
}
