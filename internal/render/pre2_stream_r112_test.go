package render

import (
	"bytes"
	"encoding/binary"
	"math"
	"reflect"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
)

// 只解码shader实际消费的9word，不登记假Geometry，也不把未上传的Normal等字段当新GPU输入。
func r112Source(page *modelPacketPage, ref rendering.SceneResourceRef) []byte {
	for _, s := range page.pre2Streams {
		if s.ref == ref {
			return s.source
		}
	}
	return nil
}
func r112Body(page *modelPacketPage, ref rendering.SceneResourceRef) fakeGeometry {
	var source []byte
	var indexBase uint32
	for _, s := range page.pre2Streams {
		if s.ref == ref {
			source, indexBase = s.source, s.indexBase
			break
		}
	}
	count := uint32(0)
	for _, ranges := range page.pre2Geometry {
		if ranges.ref == ref {
			count = max(count, ranges.first+ranges.count)
		}
		for _, g := range ranges.more {
			if g.ref == ref {
				count = max(count, g.first+g.count)
			}
		}
	}
	body := fakeGeometry{vertices: make([]rendering.Vertex, int(indexBase)/9), indices: make([]uint32, int(count))}
	for i := range body.vertices {
		var v [9]float32
		for j := range v {
			v[j] = math.Float32frombits(binary.LittleEndian.Uint32(source[(i*9+j)*4:]))
		}
		copy(body.vertices[i].Position[:], v[:3])
		copy(body.vertices[i].UV0[:], v[3:5])
		copy(body.vertices[i].Color[:], v[5:])
	}
	for i := range body.indices {
		body.indices[i] = binary.LittleEndian.Uint32(source[(int(indexBase)+i)*4:])
	}
	return body
}
func r112RunMatches(page *modelPacketPage, run rendering.SceneDrawRun, ref rendering.SceneResourceRef, first, count uint32) bool {
	if run.Geometry.Valid() || run.IndexCount != 0 || run.FirstVertex != first || run.VertexCount != count {
		return false
	}
	for k, b := range page.pre2Bindings {
		if b == run.Bindings && k.stream == ref {
			return true
		}
	}
	return false
}
func r112DrawMatches(page *modelPacketPage, d *pre2Draw) bool {
	ranges, ok := page.pre2Geometry[d.hash]
	if !ok {
		return false
	}
	offset := 0
	for i := -1; i < len(ranges.more); i++ {
		g := ranges.pre2StreamRange
		if i >= 0 {
			g = ranges.more[i]
		}
		s := page.pre2Streams[g.stream]
		for j := uint32(0); j < g.count; j++ {
			at := binary.LittleEndian.Uint32(s.source[(s.indexBase+g.first+j)*4:])
			v := d.vertices[d.indices[offset]]
			want := [9]float32{v.Position[0], v.Position[1], v.Position[2], v.UV0[0], v.UV0[1], v.Color[0], v.Color[1], v.Color[2], v.Color[3]}
			for k, x := range want {
				if binary.LittleEndian.Uint32(s.source[(at*9+uint32(k))*4:]) != math.Float32bits(x) {
					return false
				}
			}
			offset++
		}
	}
	return offset == len(d.indices)
}

func TestR112PRE2StreamUploadAndFreeze(t *testing.T) {
	t.Run("raw位型WORD分块与完整容量账", func(t *testing.T) {
		r, resources := testRenderer(t, 5)
		defer r.Close()
		resources.storageLimit = 192
		page, err := r.acquireModelPage()
		if err != nil {
			t.Fatal(err)
		}
		defer r.releaseModelPage(page)
		vertices, indices := r86cQuad(1)
		vertices[0].Position[0] = math.Float32frombits(0x7fc01234)
		vertices[1].Position[1] = math.Float32frombits(0x80000000)
		vertices[2].Position[2] = float32(math.Inf(1))
		indices = append(indices, indices...)
		indices = append(indices, indices...)
		d := &pre2Draw{hash: AssetKey{112}, binding: ModelTextureBinding{Texture: AssetKey{2}}, vertices: r117Compact(vertices), indices: indices}
		calls := resources.geometryCalls
		if err = r.preparePRE2Page(page, &classicFrame{q24: []modelRecord24{{pre2: d}}}); err != nil {
			t.Fatal(err)
		}
		if page.pre2Active != 2 || len(page.pre2Geometry[d.hash].more) != 1 || resources.geometryCalls != calls || !r112DrawMatches(page, d) {
			t.Fatal("硬件range分块漏triangle／位型或仍登记Geometry", page.pre2Active)
		}
		var total uint64
		for _, s := range page.pre2Streams {
			desc := resources.buffers[s.ref]
			if !desc.HostVisible || !desc.PerFlight || desc.Usage != rendering.SceneBufferStorage || desc.Bytes > 192 || uint64(len(s.source)) != desc.Bytes {
				t.Fatal("stream未走合法PF映射快路", desc)
			}
			total += uint64(cap(s.source)) + (1+rendering.SceneMaxFramesInFlight)*desc.Bytes
		}
		if page.pre2Bytes != total || r.pre2HeldBytes() != total {
			t.Fatal("Source/mirror/全部flight份数漏计", page.pre2Bytes, total)
		}
		revision := page.pre2Revision
		old := append([]byte(nil), page.pre2Streams[0].source...)
		if err = r.preparePRE2Page(page, &classicFrame{q24: []modelRecord24{{pre2: d}}}); err != nil || page.pre2Revision != revision || !bytes.Equal(old, page.pre2Streams[0].source) {
			t.Fatal("同文更换内容版本", err)
		}
		// 真实私有draw由上游hash绑定；同sample的另一正文用另一hash，不能复用旧Revision。
		d.hash = AssetKey{113}
		d.vertices[3].Color[1] = .25
		if err = r.preparePRE2Page(page, &classicFrame{q24: []modelRecord24{{pre2: d}}}); err != nil || page.pre2Revision != revision+1 || !r112DrawMatches(page, d) {
			t.Fatal("变文未更新页内容版本", err)
		}
		// 65535后的原WORD回0仍指向本draw顶点前缀，不重造粒子数学。
		wrap := make([]pre2Vertex, 65536)
		wrap[65535].Position[0] = 99
		word := &pre2Draw{vertices: wrap, indices: []uint32{65535, 0, 1}}
		plans, err := planPRE2Streams([]*pre2Draw{word}, 128<<20)
		if err != nil {
			t.Fatal(err)
		}
		source := make([]byte, plans[0].vertices*36+plans[0].indices*4)
		encodePRE2Stream(source, plans[0])
		start := plans[0].vertices * 36
		if got := []uint32{binary.LittleEndian.Uint32(source[start:]), binary.LittleEndian.Uint32(source[start+4:]), binary.LittleEndian.Uint32(source[start+8:])}; !reflect.DeepEqual(got, []uint32{65535, 0, 1}) {
			t.Fatal("原WORD绕回被扩成另一索引", got)
		}
	})
	t.Run("真实packet上传旧lease与资源失败", func(t *testing.T) {
		scene, rt := r13Fixture(t, false)
		r, resources := r13Open(t, scene)
		r13Prepare(t, r, rt)
		calls := resources.geometryCalls
		first := r13Freeze(t, r)
		defer first.Lease.Release()
		page := first.Lease.(*modelPageLease).page
		oldRef := page.pre2Streams[0].ref
		var frozen rendering.SceneUpload
		for _, u := range first.Uploads {
			if u.Target.Resource == oldRef {
				frozen = u
			}
		}
		old := append([]byte(nil), frozen.Source...)
		if resources.geometryCalls != calls || len(old) == 0 || frozen.Revision == 0 || frozen.Target.Bytes != uint64(len(old)) {
			t.Fatal("真实packet没有完整mapped上传或仍CreateGeometry")
		}
		world := identity()
		world[12] = 64
		rt.Publish(t, 101, world, 0, 0)
		r13Prepare(t, r, rt)
		next := r13Freeze(t, r)
		defer next.Lease.Release()
		if next.Lease.(*modelPageLease).page == page || !bytes.Equal(old, frozen.Source) {
			t.Fatal("busy旧页与新frame共享正文")
		}
		oldCount := len(resources.buffers)
		resources.failBuffer = resources.bufferCalls + 2
		if _, err := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64}); err == nil || r.Status().LastError == nil || !r.Status().LastError.RecoverRequired || !bytes.Equal(old, frozen.Source) || len(resources.buffers) != oldCount+1 {
			t.Fatal("buffer失败未保旧packet/fatal", err)
		}
		completeTestFrame(r, first)
		if !page.busy {
			t.Fatal("GPU完成绕过CPU Release提前还页")
		}
		first.Lease.Release()
		if page.busy {
			t.Fatal("双门齐备仍未归还页")
		}
	})
}
