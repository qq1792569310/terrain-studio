package render

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"reflect"
	"testing"
	"unsafe"

	"kaijuengine.com/rendering"
)

// 只供既有测试夹具改型；生产直接写pre2Vertex，不借这里建立第二份数值体。
func r117Compact(vertices []rendering.Vertex) []pre2Vertex {
	if len(vertices) == 0 {
		return nil
	}
	out := make([]pre2Vertex, len(vertices))
	for i, v := range vertices {
		out[i] = pre2Vertex{Position: v.Position, UV0: v.UV0, Color: v.Color}
	}
	return out
}

// 旧外显事实仍用rendering.Vertex，固定法线只在测试展开时补回。
func r117Expanded(vertices []pre2Vertex) []rendering.Vertex {
	if len(vertices) == 0 {
		return nil
	}
	out := make([]rendering.Vertex, len(vertices))
	for i, v := range vertices {
		out[i] = rendering.Vertex{Position: v.Position, Normal: [3]float32{0, 0, 1}, UV0: v.UV0, Color: v.Color}
	}
	return out
}

func TestR117PRE2CompactVertexStorage(t *testing.T) {
	t.Run("36B布局和完整旧新容量峰值", func(t *testing.T) {
		var v pre2Vertex
		if unsafe.Sizeof(v) != 36 || unsafe.Offsetof(v.Position) != 0 || unsafe.Offsetof(v.UV0) != 12 || unsafe.Offsetof(v.Color) != 20 {
			t.Fatal("紧凑数值体布局不是事前9word", unsafe.Sizeof(v))
		}
		var s pre2GeometryStorage
		if err := s.reserve(8, 12, 0, 0, 0, 0); err != nil || s.bytes() != 336 {
			t.Fatal("8顶点12索引不等独立336B", s.bytes(), err)
		}
		base := &s.vertices[0]
		if err := s.reserve(16, 24, 0, 0, math.MaxUint64-672, 0); !errors.Is(err, ErrUnsupported) || s.bytes() != 336 || &s.vertices[0] != base {
			t.Fatal("新672B之外漏掉旧336B或拒绝改旧体", err, s.bytes())
		}
		if err := s.reserve(16, 24, 0, 0, 0, 0); err != nil || s.bytes() != 672 {
			t.Fatal("正常增长没有按36B实际cap记账", err, s.bytes())
		}
		s.reset()
		if len(s.vertices) != 0 || s.bytes() != 672 {
			t.Fatal("缩len冒充释放实际容量")
		}
	})

	t.Run("原headtail字面与48B摘要及9word位型", func(t *testing.T) {
		definition, emitter := r13RawEmitter()
		var s pre2GeometryStorage
		if err := s.reserve(8, 12, 1, 0, 0, 0); err != nil {
			t.Fatal(err)
		}
		v, indices, err := pre2QuadGeometryInto(definition, emitter, matrixIdentity48(), s.vertices[:0:8], s.indices[:0:12], s.order, s.depth)
		if err != nil {
			t.Fatal(err)
		}
		want := [8][3]float32{{8, 22, 30}, {8, 18, 30}, {12, 22, 30}, {12, 18, 30}, {11.6, 18.8, 30}, {8.4, 21.2, 30}, {5.6, 10.8, 20}, {2.4, 13.2, 20}}
		if len(v) != 8 || !reflect.DeepEqual(indices, []uint32{0, 1, 2, 3, 2, 1, 4, 5, 6, 7, 6, 5}) {
			t.Fatal("紧凑写入改变原headtail数量／WORD", len(v), indices)
		}
		for i, p := range want {
			for a, n := range p {
				if math.Float32bits(v[i].Position[a]) != math.Float32bits(n) {
					t.Fatal("紧凑写入改变原浮点算序", i, a)
				}
			}
		}
		d := &pre2Draw{emitter: emitter, definition: definition, source: &modelSourceGPU{asset: ModelAsset{Key: AssetKey{1}, SourceKey: LogicalSourceKey{2}, RuntimeSourceKey: LogicalSourceKey{3}}}, vertices: v, indices: indices}
		if pre2DrawHash(d) != r115ReferencePRE2Hash(d) {
			t.Fatal("真实quad摘要不等旧48B顶点流")
		}
		// 独立位型输入保留NaN负载、负零与无穷；不经过数值转换或内存重解释。
		d.vertices = []pre2Vertex{{Position: [3]float32{math.Float32frombits(0x80000000), math.Float32frombits(0x7fc01234), float32(math.Inf(1))}, UV0: [2]float32{.25, -.5}, Color: [4]float32{.5, .25, 1, 1}}}
		d.indices = []uint32{0, 0, 0}
		if pre2DrawHash(d) != r115ReferencePRE2Hash(d) {
			t.Fatal("坏浮点位型或固定法线摘要变化")
		}
		plans, err := planPRE2Streams([]*pre2Draw{d}, 128<<20)
		if err != nil || len(plans) != 1 {
			t.Fatal("合法stream未成单段", err, len(plans))
		}
		source := make([]byte, 48)
		encodePRE2Stream(source, plans[0])
		words := [...]uint32{0x80000000, 0x7fc01234, 0x7f800000, 0x3e800000, 0xbf000000, 0x3f000000, 0x3e800000, 0x3f800000, 0x3f800000, 0, 0, 0}
		for i, word := range words {
			if got := binary.LittleEndian.Uint32(source[i*4:]); got != word {
				t.Fatal("stream字面位置／UV／颜色／索引变化", i, got, word)
			}
		}
	})

	t.Run("真实Prepare复用失败旧capture与页冻结", func(t *testing.T) {
		s, rt := r13Fixture(t, true)
		r, _ := r13Open(t, s)
		r13Prepare(t, r, rt)
		a := r.modelFrame.pre2.storage
		if a == nil || len(a.vertices) == 0 || unsafe.Sizeof(a.vertices[0]) != 36 {
			t.Fatal("生产仍用扩展Vertex或未物化accepted")
		}
		base := &a.vertices[0]
		d := r.modelFrame.pre2.draws[0]
		if d.hash != r115ReferencePRE2Hash(d) {
			t.Fatal("实际accepted draw未保旧摘要")
		}
		first := r13Freeze(t, r)
		defer first.Lease.Release()
		page := first.Lease.(*modelPageLease).page
		ref := page.pre2Geometry[d.hash].ref
		oldSource := append([]byte(nil), r112Source(page, ref)...)
		oldPush := append([]byte(nil), first.Passes[0].Push...)
		world := identity()
		world[12] = 64
		rt.Publish(t, 101, world, 0, 0)
		r13Prepare(t, r, rt)
		b := r.modelFrame.pre2.storage
		if b == a || r.pre2Spare != a || d.vertices != nil {
			t.Fatal("成功发布没有归还旧compact体")
		}
		world[12] = 128
		rt.Publish(t, 101, world, 0, 0)
		r13Prepare(t, r, rt)
		current := r.modelFrame
		if current.pre2.storage != a || &a.vertices[0] != base || r.pre2Spare != b {
			t.Fatal("同规模A/B/A没有复用实际36B数组")
		}
		bad := rt.Input(t, r)
		bad.Times = classicTestTime{fail: s.Objects[0].ID, error: true}
		if err := r.PrepareModelFrame(bad); err == nil || r.modelFrame != current || r.pre2Spare != b {
			t.Fatal("失败改变旧current或spare", err)
		}
		retry := r13Freeze(t, r)
		defer retry.Lease.Release()
		if !r112DrawMatches(retry.Lease.(*modelPageLease).page, current.pre2.draws[0]) || !bytes.Equal(oldSource, r112Source(page, ref)) || !bytes.Equal(oldPush, first.Passes[0].Push) {
			t.Fatal("失败不能capture旧frame或arena复用写坏旧页")
		}
	})
}
