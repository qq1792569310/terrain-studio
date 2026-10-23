package cliff

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

// 仅独立参考端：按原指令另用256位运算逐条量化，绝不调用生产normalLines/norm制造期望。
func rnormalLineEnd(position, normal Vec3) Vec3 {
	x, y, z := r32(normal[0]), r32(normal[1]), r32(normal[2])
	square := ra(ra(rm(z, z), rm(y, y)), rm(x, x))
	inverse := rd(rr(1), rsqrt(square))
	nx := rm(x, inverse)
	ny, nz := rf(rm(y, inverse)), rf(rm(z, inverse))
	scale := rm(rr(128), rr(.25))
	scale32 := rf(scale)
	return Vec3{rf(ra(rm(scale, nx), r32(position[0]))), rf(ra(rm(r32(ny), r32(scale32)), r32(position[1]))), rf(ra(rm(r32(nz), r32(scale32)), r32(position[2])))}
}

func TestR6CliffDebugNormalLineReference(t *testing.T) {
	n := NodeGeometry{
		Position: []Vec3{{1, 2, 3}, {-1, 0, 8}, {1, 2, 3}, {-112, -496, math.Float32frombits(0x41ffffff)}, {-16, -24, 0}, {-32, 0, 0}},
		Normal:   []Vec3{{2, -.5, 0}, {0, 0, -2}, {0, 0, 2}, {0, 0, math.Float32frombits(0x3fffffff)}, {3, 4, 0}, {1, 0x1p-32, math.Float32frombits(0x2fb504f4)}},
	}
	sourceNormals := append([]Vec3(nil), n.Normal...)
	if e := normalLines(&n, false, TextureObjectKey{}); e != nil || n.NormalLines != nil {
		t.Fatal(e)
	}
	if e := normalLines(&n, true, TextureObjectKey{}); e == nil {
		t.Fatal("stock12缺失未拒")
	}
	if e := normalLines(&n, true, TextureObjectKey{12}); e != nil {
		t.Fatal(e)
	}
	g := n.NormalLines
	if len(g.Position) != len(n.Position)*2 || len(g.Indices) != len(n.Position)*2 || g.Normal != (Vec3{0, 0, 1}) || g.UV != (Vec2{}) || g.NativeTopology != 1 || g.TextureObject != (TextureObjectKey{12}) || !reflect.DeepEqual(n.Normal, sourceNormals) {
		t.Fatal(g)
	}
	for i, p := range n.Position {
		rbits(t, g.Position[i], p)
		rbits(t, g.Position[i+len(n.Position)], rnormalLineEnd(p, sourceNormals[i]))
		if g.Indices[i*2] != uint16(i) || g.Indices[i*2+1] != uint16(i+len(n.Position)) {
			t.Fatal("原两端点索引顺序不符", g.Indices)
		}
	}
	// 非单位正/负轴与M10稍小于1均用独立手算固定端点，不能把当前输出当oracle。
	rbits(t, g.Position[len(n.Position)+1], Vec3{-1, 0, -24})
	rbits(t, g.Position[len(n.Position)+2], Vec3{1, 2, 35})
	rbits(t, g.Position[len(n.Position)+3], Vec3{-112, -496, 64})
	// (3,4,0)长度5：x若提前FST32会得404cccd0；y若留栈会得3fcccccd。
	rbits(t, g.Position[len(n.Position)+4], Vec3{math.Float32frombits(0x404ccccd), math.Float32frombits(0x3fccccd0), 0})
	// z²+y²先加使长度平方落1+2^-62；若改成x²+y²先加，sqrt会落1，端点x错误归零。
	rbits(t, g.Position[len(n.Position)+5], Vec3{math.Float32frombits(0xa2800000), math.Float32frombits(0x32000000), math.Float32frombits(0x323504f4)})
	for _, bad := range []Vec3{{0, 0, 0}, {float32(math.Inf(1)), 0, 0}, {0, float32(math.NaN()), 0}} {
		candidate := NodeGeometry{Position: []Vec3{{1, 2, 3}, {4, 5, 6}}, Normal: []Vec3{{0, 0, 2}, bad}, NormalLines: g}
		before := append([]Vec3(nil), g.Position...)
		err := normalLines(&candidate, true, TextureObjectKey{12})
		var typed *Error
		if !errors.As(err, &typed) || typed.Code != UnsupportedDomain || candidate.NormalLines != g || !reflect.DeepEqual(g.Position, before) {
			t.Fatal("坏normal发布部分辅助线/失typed链", err)
		}
		if err = normalLines(&candidate, false, TextureObjectKey{}); err != nil || candidate.NormalLines != nil {
			t.Fatal("关闭gate仍消费坏normal", err)
		}
	}
	if e := normalLines(&n, false, TextureObjectKey{}); e != nil || n.NormalLines != nil {
		t.Fatal("关闭gate仍产线", e)
	}
	n.Position = make([]Vec3, 32769)
	if e := normalLines(&n, true, TextureObjectKey{12}); e == nil {
		t.Fatal("两端点u16容量未拒")
	}
}
