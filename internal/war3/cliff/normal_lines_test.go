package cliff

import (
	"reflect"
	"testing"
)

func TestR6CliffDebugNormalLineReference(t *testing.T) {
	n := NodeGeometry{Position: []Vec3{{1, 2, 3}, {-1, 0, 8}}, Normal: []Vec3{{2, -.5, 0}, {0, 0, -2}}}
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
	if !reflect.DeepEqual(g.Position, []Vec3{{1, 2, 3}, {-1, 0, 8}, {65, -14, 3}, {-1, 0, -56}}) || !reflect.DeepEqual(g.Indices, []uint16{0, 2, 1, 3}) || g.Normal != (Vec3{0, 0, 1}) || g.UV != (Vec2{}) || g.NativeTopology != 1 || g.TextureObject != (TextureObjectKey{12}) {
		t.Fatal(g)
	}
	if e := normalLines(&n, false, TextureObjectKey{}); e != nil || n.NormalLines != nil {
		t.Fatal("关闭gate仍产线", e)
	}
	n.Position = make([]Vec3, 32769)
	if e := normalLines(&n, true, TextureObjectKey{12}); e == nil {
		t.Fatal("两端点u16容量未拒")
	}
}
