package render

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"reflect"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
)

func rendererWithScene(t *testing.T, s InitialScene) (*Renderer, *fakeResources) {
	t.Helper()
	f := newFakeResources()
	r := newRenderer(f, 11)
	r.camera = f.ref()
	if err := r.SetView(testView()); err != nil {
		t.Fatal(err)
	}
	if err := r.Open(s); err != nil {
		t.Fatal(err)
	}
	return r, f
}

func TestRendererTerrainShadeOrderLocalPublicationAndFailure(t *testing.T) {
	t.Run("A1实际tag包与Undo", func(t *testing.T) {
		s := testScene(2)
		s.Models, s.Objects = nil, nil
		s.Terrain.GroundTiles = append(s.Terrain.GroundTiles, 123)
		s.Ground = append(s.Ground, GroundTexture{TileID: 123, Texture: AssetKey{1}, Columns: 4})
		for i := range s.Terrain.Points {
			s.Terrain.Points[i][4] = 1
		}
		r, _ := rendererWithScene(t, s)
		var packets []rendering.SceneFramePacket
		t.Cleanup(func() {
			for _, p := range packets {
				p.Lease.Release()
				completeTestFrame(r, p)
			}
			if err := r.Close(); err != nil {
				t.Error(err)
			}
		})
		capture := func(blend BlendMode, cutoff float32) rendering.SceneFramePacket {
			p := testFrame(t, r)
			packets = append(packets, p)
			if len(p.Passes) != 1 || len(p.Passes[0].Runs) == 0 {
				t.Fatal("缺实际地表提交")
			}
			run := p.Passes[0].Runs[0]
			if run.Pipeline != r.target.pipelines[pipelineKey{terrain: true, blend: blend}] || run.PushBytes != 96 || int(run.PushOffset)+96 > len(p.Passes[0].Push) || run.IndexCount != 6 {
				t.Fatal("tag分档未进入实际pipeline/run", run)
			}
			if bits := binary.LittleEndian.Uint32(p.Passes[0].Push[int(run.PushOffset)+84:]); bits != math.Float32bits(cutoff) {
				t.Fatal("实际push的alpha门不符", math.Float32frombits(bits), cutoff)
			}
			return p
		}
		old := capture(BlendAlpha, 4.0/255)
		oldPush := append([]byte(nil), old.Passes[0].Push...)
		oldRuns := append([]rendering.SceneDrawRun(nil), old.Passes[0].Runs...)
		var paint []TerrainPointChange
		for i, before := range s.Terrain.Points {
			after := before
			after[4] = 0
			paint = append(paint, TerrainPointChange{Index: uint32(i), Before: before, After: after})
		}
		if err := r.Apply(ChangeSet{DocID: s.DocID, BaseRevision: 1, Revision: 2, Terrain: paint, Dirty: []DirtyChunk{{X: 0, Y: 0, Mask: DirtyGroundMaterial}}}); err != nil {
			t.Fatal(err)
		}
		capture(BlendOpaque, -1)
		undo := make([]TerrainPointChange, len(paint))
		for i, p := range paint {
			undo[i] = TerrainPointChange{Index: p.Index, Before: p.After, After: p.Before}
		}
		if err := r.Apply(ChangeSet{DocID: s.DocID, BaseRevision: 2, Revision: 3, Terrain: undo, Dirty: []DirtyChunk{{X: 0, Y: 0, Mask: DirtyGroundMaterial}}}); err != nil {
			t.Fatal(err)
		}
		capture(BlendAlpha, 4.0/255)
		if !bytes.Equal(oldPush, old.Passes[0].Push) || !reflect.DeepEqual(oldRuns, old.Passes[0].Runs) {
			t.Fatal("材质换档或Undo改写了旧在途包")
		}
	})
	s := testScene(9)
	s.Shade = ShadeSource{SavedPresent: true, SavedSHD: make([]byte, 1024), ShadowEnabled: true}
	for i := range s.Shade.SavedSHD {
		s.Shade.SavedSHD[i] = 1
	}
	for i := 0; i < 256; i++ {
		s.Shade.LUT[0][i] = [4]byte{0, 0, 0, 128}
		for row := 2; row < 4; row++ {
			s.Shade.LUT[row][i] = [4]byte{255, 255, 255, 255}
		}
	}
	r, f := rendererWithScene(t, s)
	old := testFrame(t, r)
	if len(old.Passes) != 1 || len(old.Passes[0].Runs) != 9 {
		t.Fatal("预期四地表、四shade及一个模型的完整消费序", len(old.Passes[0].Runs))
	}
	for i, run := range old.Passes[0].Runs {
		var want rendering.SceneResourceRef
		switch {
		case i < 4:
			want = r.target.pipelines[pipelineKey{terrain: true}]
		case i < 8:
			want = r.target.pipelines[pipelineKey{shade: true, blend: BlendAlpha}]
		default:
			want = r.target.nativePipelines[nativePipelineKey{flags: 31, blend: 0, topology: 3}]
		}
		if run.Pipeline != want {
			t.Fatal("shade未独立在全部地表之后、全部模型之前", i, run)
		}
		if run.PushBytes != 96 || run.IndexCount == 0 {
			t.Fatal("有空绘制或push继承未知状态", i, run)
		}
	}
	oldChunks := append([]terrainChunk(nil), r.scene.chunks...)
	oldShadeKeys := append([]AssetKey(nil), r.scene.shade.keys...)
	oldPush := append([]byte(nil), old.Passes[0].Push...)
	oldUniform := append([]byte(nil), old.Uploads[0].Source...)
	oldRuns := append([]rendering.SceneDrawRun(nil), old.Passes[0].Runs...)
	before := s.Terrain.Points[40]
	after := before
	binary.LittleEndian.PutUint16(after[:2], 8704)
	d := ChangeSet{DocID: s.DocID, BaseRevision: 1, Revision: 2, Terrain: []TerrainPointChange{{Index: 40, Before: before, After: after}}, Dirty: []DirtyChunk{{X: 0, Y: 0, Mask: DirtyGeometry | DirtyNormals | DirtyShoreline}}}
	f.failGeometry = f.geometryCalls + 2
	if err := r.Apply(d); err == nil {
		t.Fatal("未覆盖地表成功、shade几何失败的候选")
	}
	if r.Status().AppliedRevision != 1 || r.scene.terrain.source.Points[40] != before || !reflect.DeepEqual(r.scene.chunks, oldChunks) || !reflect.DeepEqual(r.scene.shade.keys, oldShadeKeys) {
		t.Fatal("几何中途失败部分发布作者点、shade或块")
	}
	if len(f.retired) == 0 {
		t.Fatal("失败候选登记资源未交生命周期退休")
	}
	f.failGeometry = 0
	beforeStats := r.Status().Stats
	if err := r.Apply(d); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.scene.shade.keys, oldShadeKeys) || r.Status().Stats.TextureAssets != beforeStats.TextureAssets {
		t.Fatal("纯高度变化重登了未变SavedSHD纹理")
	}
	if r.Status().Stats.ChangedChunks != 4 || r.Status().Stats.GeometryCreated != beforeStats.GeometryCreated+8 {
		t.Fatal("高度变化未同时更新四块的地表和shade几何", r.Status().Stats)
	}
	for i, chunk := range r.scene.chunks {
		if chunk.groups[0].geometry == oldChunks[i].groups[0].geometry || chunk.shadeGeometry == oldChunks[i].shadeGeometry {
			t.Fatal("更新块保留了陈旧接收面", i)
		}
		g := f.geometry[chunk.groups[0].geometry]
		for _, v := range g.vertices {
			x := int((v.Position[0] - s.Terrain.Center[0]) / 128)
			y := int((v.Position[2] - s.Terrain.Center[1]) / 128)
			want := reference571CE0(r.scene.terrain.source.Points, 9, 9, x, y)
			for j, n := range v.Normal {
				if math.Float32bits(n) != math.Float32bits(want[j]) {
					t.Fatal("实际候选几何的法线未按独立原核重算", i, x, y, v.Normal, want)
				}
			}
		}
	}
	if !bytes.Equal(old.Passes[0].Push, oldPush) || !bytes.Equal(old.Uploads[0].Source, oldUniform) || !reflect.DeepEqual(old.Passes[0].Runs, oldRuns) {
		t.Fatal("新发布改写尚未提交的旧包正文")
	}
	_ = testFrame(t, r)
	for _, chunk := range oldChunks {
		if _, ok := f.retired[chunk.shadeGeometry]; !ok {
			t.Fatal("旧shade接收几何未与地表一同监督退休")
		}
	}
}

func TestRendererEnvironmentOwnershipAndFrameIdentity(t *testing.T) {
	r, _ := testRenderer(t, 9)
	old := testFrame(t, r)
	oldUniform := append([]byte(nil), old.Uploads[0].Source...)
	if err := r.RequestCapture(CaptureRequest{DocID: "文档一", ID: "旧环境未冻结", Revision: 1, CameraRevision: 1, EnvironmentRevision: 1, SimulationRevision: 1}); err != nil {
		t.Fatal(err)
	}
	e := EnvironmentState{Revision: 2, TimeOfDayHours: 12, LightingEnabled: true, Terrain: LightingState{Ambient: [3]float32{.1, .2, .3}, Directional: []DirectionalLight{{Direction: [3]float32{0, -1, 0}, Diffuse: [3]float32{.4, .5, .6}}}}, Unit: LightingState{Ambient: [3]float32{.7, .8, .9}}, Fog: EnvironmentFog{Mode: FogLinear, Color: [3]float32{.25, .5, .75}, Start: 20, End: 900}}
	if err := r.SetEnvironment(e); err != nil {
		t.Fatal(err)
	}
	e.Terrain.Directional[0].Diffuse[0] = 9
	if r.scene.environment.Terrain.Directional[0].Diffuse[0] != .4 {
		t.Fatal("环境方向灯借用调用者可写slice")
	}
	if c, _ := r.CaptureResult("旧环境未冻结"); c.State != CaptureFailed {
		t.Fatal("环境换代没有使尚未冻结截图失效")
	}
	completeTestFrame(r, old)
	presentTestFrame(r, old)
	if receipt := r.Status().LastPresented; receipt == nil || receipt.Identity.EnvironmentRevision != 1 || r.Status().EnvironmentRevision != 2 {
		t.Fatal("旧成功帧被重标为当前环境代", receipt)
	}
	current := testFrame(t, r)
	if len(current.Uploads[0].Source) != 672 || !bytes.Equal(oldUniform, old.Uploads[0].Source) {
		t.Fatal("环境UBO布局或旧冻结正文拥有性错误")
	}
	read := func(at int) float32 {
		return math.Float32frombits(binary.LittleEndian.Uint32(current.Uploads[0].Source[at:]))
	}
	for at, want := range map[int]float32{80: .1, 84: .2, 88: .3, 96: .7, 112: 0, 116: -1, 240: .4, 624: 1, 628: 0, 632: 1, 636: 1, 640: .25, 656: 20, 660: 900} {
		if read(at) != want {
			t.Fatal("Terrain/Unit独立DNC或雾std140字段错位", at, read(at), want)
		}
	}
	completeTestFrame(r, current)
	if r.Status().LastPresented.Identity.EnvironmentRevision != 1 {
		t.Fatal("单completion门提前发布新环境")
	}
	presentTestFrame(r, current)
	if r.Status().LastPresented.Identity.EnvironmentRevision != 2 {
		t.Fatal("双门未绑定实际环境代")
	}
	bad := e
	bad.Revision = 3
	bad.Unit.Directional = []DirectionalLight{{}}
	if err := r.SetEnvironment(bad); err == nil || r.Status().EnvironmentRevision != 2 {
		t.Fatal("无效环境半发布或未拒")
	}
	if err := r.SetEnvironment(r.scene.environment); !errors.Is(err, ErrConflict) {
		t.Fatal("相同环境代被重复写入", err)
	}
}

func TestRendererUpdatedWarmObjectsAndSuspension(t *testing.T) {
	r, _ := testRenderer(t, 9)
	old := testFrame(t, r)
	oldPush := append([]byte(nil), old.Passes[0].Push...)
	initial := r.scene.objects[ObjectID{1, 1}].object
	moved := initial
	moved.World[12] = 128
	moved.World[0] = -1
	moved.World[5] = 2
	stats := r.Status().Stats
	bad := initial
	bad.World[12] = 1
	if err := r.Apply(ChangeSet{DocID: "文档一", BaseRevision: 1, Revision: 2, Updated: []ObjectUpdate{{Before: bad, After: moved}}}); !errors.Is(err, ErrConflict) {
		t.Fatal("Updated旧正文不匹配未拒", err)
	}
	if r.scene.objects[initial.ID].object != initial || r.Status().AppliedRevision != 1 {
		t.Fatal("失败Updated部分发布")
	}
	for i, pair := range [][2]Object{{initial, moved}, {moved, initial}, {initial, moved}} {
		base := uint64(i + 1)
		if err := r.Apply(ChangeSet{DocID: "文档一", BaseRevision: base, Revision: base + 1, Updated: []ObjectUpdate{{Before: pair[0], After: pair[1]}}}); err != nil {
			t.Fatal(err)
		}
		if r.scene.objects[initial.ID].object != pair[1] || r.scene.slots[initial.ID.Slot] != initial.ID {
			t.Fatal("Updated/Undo/Redo破坏稳定目录")
		}
		_ = testFrame(t, r)
	}
	if s := r.Status().Stats; s.GeometryCreated != stats.GeometryCreated || s.TextureAssets != stats.TextureAssets || s.ModelAssets != stats.ModelAssets || !bytes.Equal(oldPush, old.Passes[0].Push) {
		t.Fatal("暖Updated重复资源或覆写旧包", s)
	}
	s := r.Status()
	if err := r.RequestCapture(CaptureRequest{DocID: s.DocID, ID: "暂停旧包", Revision: s.AppliedRevision, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	inflight := testFrame(t, r)
	if err := r.SetSuspended(true); err != nil {
		t.Fatal(err)
	}
	if packets, err := r.CaptureSceneFrame(engine.RenderFrame{}); err != nil || len(packets) != 0 {
		t.Fatal("最小化零drawable被当错误或继续录制", err)
	}
	completeTestFrame(r, inflight)
	presentTestFrame(r, inflight)
	if r.Status().LastPresented != nil || !r.Status().Suspended || r.Status().LastError != nil {
		t.Fatal("暂停后旧GPU回调发布了伪恢复画面")
	}
	if c, _ := r.CaptureResult("暂停旧包"); c.State != CaptureFailed {
		t.Fatal("暂停未取消pending截图")
	}
	if err := r.RequestCapture(CaptureRequest{DocID: s.DocID, ID: "暂停新请求", Revision: s.AppliedRevision, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision}); !errors.Is(err, ErrConflict) {
		t.Fatal("暂停仍可请求实际像素", err)
	}
	if err := r.SetSuspended(false); err != nil {
		t.Fatal(err)
	}
	fresh := testFrame(t, r)
	if fresh.Identity.Token <= inflight.Identity.Token {
		t.Fatal("恢复倒退token或重用旧flight身份")
	}
	presentTestFrame(r, fresh)
	completeTestFrame(r, fresh)
	if p := r.Status().LastPresented; p == nil || p.Identity.Token != fresh.Identity.Token || p.Identity.EnvironmentRevision != s.EnvironmentRevision {
		t.Fatal("恢复后真实双门不能完成", p)
	}
}
