package render

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

func r7CheckUpload(t *testing.T, r *Renderer, f *fakeResources, chunk int) {
	t.Helper()
	geometry, err := r.scene.blight.source.State.ExportChunks([]cliff.ChunkID{cliff.ChunkID(chunk)})
	if err != nil {
		t.Fatal(err)
	}
	g := geometry[0]
	upload := f.geometry[r.scene.blight.chunks[chunk].geometry]
	if len(upload.vertices) != len(g.Position) || len(upload.indices) != len(g.Indices) {
		t.Fatal("真实上传长度不同")
	}
	for i, record := range g.Records {
		x, y := uint32(record.Cell)%(r.scene.terrain.source.Width-1), uint32(record.Cell)/(r.scene.terrain.source.Width-1)
		for corner, d := range [4][2]uint32{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
			p, err := r.TerrainState().Point(cliff.PointID((y+d[1])*r.scene.terrain.source.Width + x + d[0]))
			if err != nil {
				t.Fatal(err)
			}
			v := upload.vertices[i*4+corner]
			for axis, native := range []int{0, 2, 1} {
				if math.Float32bits(v.Position[axis]) != math.Float32bits(p.Position[native]) || math.Float32bits(v.Normal[axis]) != math.Float32bits(p.Normal[native]) {
					t.Fatal("Position/Normal未逐word复制/重复换轴", chunk, i, corner, axis)
				}
			}
		}
		want := []uint32{uint32(i * 4), uint32(i*4 + 2), uint32(i*4 + 1), uint32(i*4 + 2), uint32(i*4 + 3), uint32(i*4 + 1)}
		if !reflect.DeepEqual(upload.indices[i*6:i*6+6], want) {
			t.Fatal("普通地表绕序未一次转换", upload.indices[i*6:i*6+6], want)
		}
	}
}

func TestR7BlightNativeReferenceBodiesAndLocalClosure(t *testing.T) {
	for _, extended := range []bool{false, true} {
		s := testScene(10)
		s.Models = nil
		s.Objects = nil
		for i := range s.Terrain.Points {
			s.Terrain.Points[i][4] |= 0x20
		}
		s = r7Attach(t, s, r7Texture(14, [4]byte{255, 0, 0, 128}), BlightOrdinary, extended)
		r, f := r6Open(t, s)
		g, err := s.Blight.State.ExportChunks([]cliff.ChunkID{0, 8})
		if err != nil {
			t.Fatal(err)
		}
		for i, want := range []cliff.CellID{0, 9, 18, 27, 1, 10} {
			if g[0].Records[i].Cell != want {
				t.Fatal("collector不再是x外/y内", i, g[0].Records[i], want)
			}
		}
		if len(g[1].Records) != 1 || g[1].Records[0].Cell != 80 || g[1].Records[0].LocalTileIndex != 0 {
			t.Fatal("末partial块丢失或tile map被record序替代", g[1].Records)
		}
		want := [4][2]uint32{{0x3b800000, 0x3e7c0000}, {0x3e7c0000, 0x3e7c0000}, {0x3b800000, 0x3b800000}, {0x3e7c0000, 0x3b800000}}
		if extended {
			want = [4][2]uint32{{0x3f008000, 0x3e7c0000}, {0x3f1f8000, 0x3e7c0000}, {0x3f008000, 0x3b800000}, {0x3f1f8000, 0x3b800000}}
		}
		if g[0].Records[0].RawMask != 15 || !extended && g[0].Records[0].PackedUV != 0 || r.scene.blight.chunks[0].count == 0 {
			t.Fatal("原mask15/偶数PackedUV0未发布")
		}
		for i := 0; i < 4; i++ {
			for a := 0; a < 2; a++ {
				if math.Float32bits(g[0].UV[i][a]) != want[i][a] {
					t.Fatal("独立字面UV位值不同", extended, i, a, math.Float32bits(g[0].UV[i][a]), want[i][a])
				}
			}
		}
		r7CheckUpload(t, r, f, 0)
		r7CheckUpload(t, r, f, 8)
		prior := append([]*blightChunkGPU(nil), r.scene.blight.chunks...)
		d := r6Delta(r, 4*10+4, 64)
		if err := r.Apply(d); err != nil {
			t.Fatal(err)
		}
		changed := 0
		for i, c := range r.scene.blight.chunks {
			if c != prior[i] {
				changed++
				if c.geometry.Valid() {
					r7CheckUpload(t, r, f, i)
				}
			}
		}
		if changed == 0 || changed >= len(prior) || r.scene.blight.chunks[8] != prior[8] {
			t.Fatal("真实高度局部闭包未更新或扩成全图", changed)
		}
		if r.Status().BlightUpdate.ExportBytes >= r.scene.blight.source.State.Cost().ExportBytes {
			t.Fatal("热窄导出污染/重做完整State成本")
		}
	}
	t.Run("原普通NoSurface仍有荒芜", func(t *testing.T) {
		s := testScene(9)
		s.Models = nil
		s.Objects = nil
		for i := range s.Terrain.Points {
			s.Terrain.Points[i][4] |= 0x20
			if i%9 >= 4 {
				s.Terrain.Points[i][6] = 3
			}
		}
		s = r7Attach(t, s, r7Texture(14, [4]byte{255, 0, 0, 128}), BlightOrdinary, false)
		r, f := r6Open(t, s)
		p, err := s.Cliffs.State.GroundCell(cliff.CellID(3))
		if err != nil || p.Visible {
			t.Fatal("控例必须真实普通hidden", p, err)
		}
		g, err := s.Blight.State.ExportChunks([]cliff.ChunkID{0})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, rec := range g[0].Records {
			found = found || rec.Cell == 3
		}
		if !found {
			t.Fatal("普通hidden门被用于独立collector")
		}
		r7CheckUpload(t, r, f, 0)
	})
	t.Run("真实ID18别名局部上传", func(t *testing.T) {
		const width, height = 262144, 2
		s := testScene(2)
		s.Terrain.Width, s.Terrain.Height = width, height
		s.Terrain.Center = [2]float32{-32768, -32768}
		s.Terrain.Points = make([][7]byte, width*height)
		for i := range s.Terrain.Points {
			binary.LittleEndian.PutUint16(s.Terrain.Points[i][:2], 8192)
			s.Terrain.Points[i][6] = 2
		}
		for _, i := range []int{192, 193, width + 192, width + 193} {
			s.Terrain.Points[i][4] |= 0x20
		}
		s = r6CompileFixture(t, s, r6FixtureOptions{size: width, layers: 1, alias18: true})
		s = r7Attach(t, s, r7Texture(14, [4]byte{255, 0, 0, 128}), BlightOrdinary, false)
		f := newFakeResources()
		r := newRenderer(f, 874)
		data := newBlights(s.Blight, s.Blight.State, (width-2)/4+1)
		var refs []rendering.SceneResourceRef
		patch, err := r.prepareBlightChunks(data, s.Blight.State, []cliff.ChunkID{48}, s.Cliffs.State.Cost(), s.Blight.State.Cost(), &refs)
		if err != nil {
			t.Fatal(err)
		}
		patch.commit(data)
		g, err := s.Blight.State.ExportChunks([]cliff.ChunkID{48})
		if err != nil {
			t.Fatal(err)
		}
		upload := f.geometry[data.chunks[48].geometry]
		if len(upload.vertices) == 0 || len(g[0].Records) == 0 {
			t.Fatal("远端消费者未上传")
		}
		point, err := s.Cliffs.State.Point(cliff.PointID(192))
		if err != nil {
			t.Fatal(err)
		}
		if math.Float32bits(upload.vertices[0].Position[0]) != math.Float32bits(point.Position[0]) {
			t.Fatal("大图真实packed Point被作者绝对坐标替代")
		}
	})
	for _, ramp := range []bool{false, true} {
		t.Run(map[bool]string{false: "真实special独立批", true: "真实ramp独立批"}[ramp], func(t *testing.T) {
			width, height := uint32(5), uint32(5)
			if ramp {
				width = 6
			}
			s := testScene(int(width))
			s.Models = nil
			s.Objects = nil
			s.Terrain.Height = height
			s.Terrain.Center = [2]float32{}
			s.Terrain.Points = s.Terrain.Points[:width*height]
			for i := range s.Terrain.Points {
				s.Terrain.Points[i][4] |= 0x20
			}
			if ramp {
				for x := uint32(1); x <= 3; x++ {
					s.Terrain.Points[2*width+x][4] |= 16
				}
				s.Terrain.Points[2*width+3][6] = 3
			}
			ground, err := water.CompileGround(water.GroundRules{MaxHeight: 1280})
			if err != nil {
				t.Fatal(err)
			}
			layout, err := cliff.CompileLayout(cliff.GridInput{Width: width, Height: height})
			if err != nil {
				t.Fatal(err)
			}
			snapshot := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: s.DocID, Revision: 1, SourceSHA: sha256.Sum256([]byte("R7独立ramp/special实际输入"))}, View: terrainGroundView(s.Terrain, nil), Ground: ground}
			limits := cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}
			var state *cliff.State
			wantReason := cliff.GroundRampCovered
			if ramp {
				state, err = cliff.CompileSurface(cliff.SurfaceInput{Layout: layout, Snapshot: snapshot, GroundIDs: groundIDs(s.Terrain), Limits: limits})
			} else {
				plan, e := cliff.PlanSelection(cliff.SelectionInput{Layout: layout, Snapshot: snapshot, GroundIDs: groundIDs(s.Terrain), Special: []cliff.SpecialTerrain{{X: 1, Y: 1, FootprintWidth: 4, FootprintHeight: 4, FootprintSHA: [32]byte{1}}}, Profile: cliff.KKWEEditorPreviewProfile(), Limits: limits})
				if e != nil {
					t.Fatal(e)
				}
				step, e := cliff.BeginSelection(plan, nil)
				if e != nil || step.Selection == nil {
					t.Fatal("special控例不应需要模型", e)
				}
				state, err = cliff.CompileCold(cliff.ColdInput{Layout: layout, Snapshot: snapshot, Selection: step.Selection, Limits: limits})
				wantReason = cliff.GroundSpecialCovered
			}
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for cell := cliff.CellID(0); uint32(cell) < (width-1)*(height-1); cell++ {
				publication, e := state.GroundCell(cell)
				if e != nil {
					t.Fatal(e)
				}
				found = found || publication.Reason == wantReason
			}
			if !found {
				t.Fatal("控例没有实际普通隐藏原因", wantReason)
			}
			s.Cliffs = &CliffSource{Key: AssetKey{220}, State: state, Ground: ground, Profile: DefaultCliffProfile(), ColdCatalogBytes: 4096, RuntimeGround: s.Ground, RuntimeGroundObjects: []cliff.TextureObjectKey{{1}}}
			s = r7Attach(t, s, r7Texture(14, [4]byte{255, 0, 0, 128}), BlightOrdinary, false)
			if s.Blight.State.Cost().QuadCount != uint64((width-1)*(height-1)) {
				t.Fatal("ramp/special普通门误筛荒芜")
			}
			f := newFakeResources()
			r := newRenderer(f, 875)
			data := newBlights(s.Blight, s.Blight.State, int(state.Info().ChunkCount))
			r.scene = &sceneData{terrain: &terrainData{source: s.Terrain, state: state}, blight: data}
			var refs []rendering.SceneResourceRef
			candidate, e := r.prepareBlightChunks(data, s.Blight.State, nil, state.Cost(), s.Blight.State.Cost(), &refs)
			if e != nil {
				t.Fatal(e)
			}
			candidate.commit(data)
			for i, c := range data.chunks {
				if c.geometry.Valid() {
					r7CheckUpload(t, r, f, i)
				}
			}
			_ = r.Close()
		})
	}
}

func TestR7BlightMaterialTailAndSameValueReuse(t *testing.T) {
	s := r7Scene(t, 9)
	r, f := r6Open(t, s)
	beforeRefs := append([]*blightChunkGPU(nil), r.scene.blight.chunks...)
	at := uint32(4*9 + 4)
	before := r.scene.terrain.source.Points[at]
	after := before
	after[5] = 2
	if err := r.Apply(r7Material(r, []TerrainPointChange{{Index: at, Before: before, After: after}})); err != nil {
		t.Fatal(err)
	}
	for i, c := range r.scene.blight.chunks {
		if c != beforeRefs[i] {
			t.Fatal("偶数variation的同值UV强迫GPU重建", i)
		}
	}
	if r.Status().BlightUpdate.GeometryCreated != 0 || r.Status().BlightUpdate.ExportBytes != 0 {
		t.Fatal("诊断raw变化冒draw变化")
	}
	baseKey := r.scene.blight.source.State.Info().DerivedKey
	var changes []TerrainPointChange
	for i, p := range r.scene.terrain.source.Points {
		if p[4]&0x20 != 0 {
			q := p
			q[4] &^= 0x20
			changes = append(changes, TerrainPointChange{Index: uint32(i), Before: p, After: q})
		}
	}
	oldOrdinary := r.scene.chunks[0].groups[0].indexCount
	if err := r.Apply(r7Material(r, changes)); err != nil {
		t.Fatal(err)
	}
	if r.scene.blight.source.State.Cost().QuadCount != 0 || r.Status().BlightUpdate.RemovedChunks == 0 || r.scene.chunks[0].groups[0].indexCount != oldOrdinary {
		t.Fatal("清0x20未独立移除或改写普通层")
	}
	for _, c := range r.scene.blight.chunks {
		if c.geometry.Valid() || c.box.valid {
			t.Fatal("空批仍留handle/bounds贡献")
		}
	}
	empty := r6Packet(t, r)
	defer empty.Lease.Release()
	if r.modelFrame.blight.hash == (AssetKey{}) || r.modelFrame.blight.stats.Draws != 0 {
		t.Fatal("prepared零quad丢规范空draw hash")
	}
	for i := range changes {
		changes[i].Before, changes[i].After = changes[i].After, changes[i].Before
	}
	if err := r.Apply(r7Material(r, changes)); err != nil {
		t.Fatal("Undo恢复荒芜失败", err)
	}
	if r.scene.blight.source.State.Info().DerivedKey != baseKey {
		t.Fatal("Undo相同draw正文不回原派生身份")
	}
	for i, c := range r.scene.blight.chunks {
		if c.geometry.Valid() {
			r7CheckUpload(t, r, f, i)
		}
	}
	stats := r.Status().Stats
	refs := append([]*blightChunkGPU(nil), r.scene.blight.chunks...)
	if err := r.Apply(ChangeSet{DocID: r.scene.docID, BaseRevision: r.scene.revision, Revision: r.scene.revision + 1}); err != nil {
		t.Fatal(err)
	}
	if r.Status().Stats.GeometryCreated != stats.GeometryCreated || r.Status().BlightUpdate.CopiedBytes != 0 {
		t.Fatal("空terrain真实revision扫描/复制draw")
	}
	for i, c := range r.scene.blight.chunks {
		if c != refs[i] {
			t.Fatal("对象-only替换geometry", i)
		}
	}
	bad := r.scene.terrain.source.Points[at]
	mixed := bad
	mixed[2] ^= 1
	if err := r.Apply(r7Material(r, []TerrainPointChange{{Index: at, Before: bad, After: mixed}})); err == nil {
		t.Fatal("混合未授权7B未完整分类")
	}
}
