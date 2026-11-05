package render

import (
	"bytes"
	"errors"
	"math"
	"testing"
	"unsafe"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR110PRE2GrowthCapacity(t *testing.T) {
	t.Run("独立容量字面和实际长度", func(t *testing.T) {
		var s pre2GeometryStorage
		vertices := [...]int{32, 36, 40, 44, 48, 52, 56, 60, 64}
		indices := [...]int{48, 54, 60, 66, 72, 78, 84, 90, 96}
		orders := [...]int{8, 9, 10, 11, 12, 13, 14, 15, 16}
		depths := [...]int{9, 10, 11, 12, 13, 14, 15, 16, 17}
		wantV := [...]int{32, 40, 40, 50, 50, 62, 62, 62, 77}
		wantI := [...]int{48, 60, 60, 75, 75, 93, 93, 93, 116}
		wantO := [...]int{8, 10, 10, 12, 12, 15, 15, 15, 18}
		wantD := [...]int{9, 11, 11, 13, 13, 16, 16, 16, 20}
		for n := range vertices {
			if err := s.reserve(vertices[n], indices[n], orders[n], depths[n], 0, 0); err != nil {
				t.Fatal(err)
			}
			if got := [4]int{cap(s.vertices), cap(s.indices), cap(s.order), cap(s.depth)}; got != ([4]int{wantV[n], wantI[n], wantO[n], wantD[n]}) {
				t.Fatal("容量不等事前字面", n, got)
			}
			if got := [4]int{len(s.vertices), len(s.indices), len(s.order), len(s.depth)}; got != ([4]int{vertices[n], indices[n], orders[n], depths[n]}) {
				t.Fatal("余量进入实际正文长度", n, got)
			}
		}
		maxInt := int(^uint(0) >> 1)
		for _, c := range [][3]int{{0, 0, 0}, {0, 32, 32}, {32, 4, 32}, {32, 128, 128}, {maxInt - 1, maxInt, maxInt}} {
			if got := pre2GrowthCapacity(c[0], c[1]); got != c[2] {
				t.Fatal("首申／复用／大跳／可表示性规则不同", c, got)
			}
		}
	})

	t.Run("选定容量一次完整峰值且不退精确", func(t *testing.T) {
		var s pre2GeometryStorage
		if err := s.reserve(32, 48, 0, 0, 0, 0); err != nil {
			t.Fatal(err)
		}
		oldV, oldI := &s.vertices[0], &s.indices[0]
		oldBytes := uint64(32)*uint64(unsafe.Sizeof(pre2Vertex{})) + 48*4
		exactBytes := uint64(36)*uint64(unsafe.Sizeof(pre2Vertex{})) + 54*4
		// 旧cap与原need恰能放下，但40V／60I的已选新cap不够，不能另报精确容量。
		if err := s.reserve(36, 54, 0, 0, math.MaxUint64-oldBytes-exactBytes, 0); !errors.Is(err, ErrUnsupported) || &s.vertices[0] != oldV || &s.indices[0] != oldI || cap(s.vertices) != 32 || cap(s.indices) != 48 || len(s.vertices) != 32 || len(s.indices) != 48 {
			t.Fatal("arena完整峰值拒绝前改了旧体或退精确", err)
		}

		r, resources := testRenderer(t, 5)
		defer r.Close()
		var vertices []rendering.Vertex
		var indices []uint32
		for n := range 8 {
			v, at := r86cQuad(float32(n))
			base := uint32(len(vertices))
			vertices = append(vertices, v...)
			for _, i := range at {
				indices = append(indices, base+i)
			}
		}
		draw := &pre2Draw{hash: AssetKey{110}, binding: ModelTextureBinding{Texture: AssetKey{2}}, vertices: r117Compact(vertices), indices: indices}
		page, err := r.acquireModelPage()
		if err != nil {
			t.Fatal(err)
		}
		defer r.releaseModelPage(page)
		if err = r.preparePRE2Page(page, &classicFrame{q24: []modelRecord24{{pre2: draw}}}); err != nil {
			t.Fatal(err)
		}
		oldStream := page.pre2Streams[0]
		oldSource := append([]byte(nil), oldStream.source...)
		v, at := r86cQuad(8)
		vertices = append(vertices, v...)
		for _, i := range at {
			indices = append(indices, 32+i)
		}
		draw = &pre2Draw{hash: AssetKey{111}, binding: draw.binding, vertices: r117Compact(vertices), indices: indices}
		// 旧1344B流，需1512B而实际选1680B；所有已知副本完整峰值一次核，不退精确。
		exact := pre2StreamBytes(9 * 168)
		r.modelPages = append(r.modelPages, &modelPacketPage{pre2Bytes: math.MaxUint64 - page.pre2Bytes - exact})
		calls := resources.bufferCalls
		err = r.preparePRE2Page(page, &classicFrame{q24: []modelRecord24{{pre2: draw}}})
		r.modelPages = r.modelPages[:1]
		if !errors.Is(err, ErrUnsupported) || resources.bufferCalls != calls || page.pre2Streams[0].ref != oldStream.ref || !bytes.Equal(page.pre2Streams[0].source, oldSource) {
			t.Fatal("stream完整增长峰值回退/写了旧页", err)
		}

	})

	t.Run("真实逐粒增长复用和旧packet冻结", func(t *testing.T) {
		s, rt := r13Fixture(t, true)
		r, resources := r13Open(t, s)
		r13Prepare(t, r, rt)
		firstDraw := r.modelFrame.pre2.draws[0]
		first := r13Freeze(t, r)
		defer first.Lease.Release()
		oldRef := first.Lease.(*modelPageLease).page.pre2Geometry[firstDraw.hash].ref
		firstPage := first.Lease.(*modelPageLease).page
		oldBody := append([]byte(nil), r112Source(firstPage, oldRef)...)
		oldPush := append([]byte(nil), first.Passes[0].Push...)
		live := len(firstDraw.emitter.Live)
		if live != 4 {
			t.Fatal("Rate16／初始0.25秒未生成事前四粒子", live)
		}
		// 同规模第二次Prepare先建立独立B体；旧packet持页0，后继页借还仍走真实Capture。
		r13Prepare(t, r, rt)
		warm := r13Freeze(t, r)
		streamPage := warm.Lease.(*modelPageLease).page
		warm.Lease.Release()
		var arenaReuse, scratchReuse int
		for step := range 14 {
			spare := r.pre2Spare
			previousCap := cap(spare.vertices)
			previousBase := &spare.vertices[:previousCap][0]
			rt.Publish(t, 101, identity(), 1.0/16, 0)
			r13Prepare(t, r, rt)
			p := r.modelFrame.pre2
			d := p.draws[0]
			live++
			if len(d.emitter.Live) != live || p.storage != spare || len(d.vertices) != 4*live || cap(d.vertices) != 4*live || len(d.indices) != 6*live || cap(d.indices) != 6*live || len(p.storage.vertices) != 4*live || len(p.storage.indices) != 6*live {
				t.Fatal("真实增长／arena所有权或draw固定段改变", step, live)
			}
			if 4*live <= previousCap {
				if &p.storage.vertices[0] != previousBase {
					t.Fatal("增长区间本可复用arena却换base", step)
				}
				arenaReuse++
			}
			actualBytes := uint64(cap(p.storage.vertices))*uint64(unsafe.Sizeof(pre2Vertex{})) + uint64(cap(p.storage.indices))*4 + uint64(cap(p.storage.order))*uint64(unsafe.Sizeof(int(0))) + uint64(cap(p.storage.depth))*uint64(unsafe.Sizeof(pre2Depth{}))
			if p.stats.OwnedBytes != p.directory+uint64(live)*uint64(unsafe.Sizeof(mdx.PRE2LiveParticle{}))+actualBytes {
				t.Fatal("余量未按实际cap进入OwnedBytes", step, p.stats.OwnedBytes)
			}
			oldScratchCap := cap(streamPage.pre2Streams[0].source)
			oldScratchBase := &streamPage.pre2Streams[0].source[0]
			packet := r13Freeze(t, r)
			geometry := packet.Lease.(*modelPageLease).page.pre2Geometry[d.hash]
			currentBody := r112Body(streamPage, geometry.ref)
			if len(currentBody.vertices) != 4*live || len(currentBody.indices) != 6*live || !r112DrawMatches(streamPage, d) {
				t.Fatal("余量进入FW正文或合页几何改变", step)
			}
			if 168*live <= oldScratchCap {
				if &streamPage.pre2Streams[0].source[0] != oldScratchBase {
					t.Fatal("增长区间本可复用scratch却换base", step)
				}
				scratchReuse++
			}
			packet.Lease.Release()
			if !bytes.Equal(r112Source(firstPage, oldRef), oldBody) || !bytes.Equal(first.Passes[0].Push, oldPush) {
				t.Fatal("增长写坏在途旧packet或FW副本", step)
			}
			if _, retired := resources.retired[oldRef]; retired {
				t.Fatal("增长提前退休旧lease几何", step)
			}
		}
		if arenaReuse == 0 || scratchReuse == 0 {
			t.Fatal("真实逐粒增长区间未覆盖两类容量复用", arenaReuse, scratchReuse)
		}
	})
}
