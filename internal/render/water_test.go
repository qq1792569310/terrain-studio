package render

import (
	"encoding/binary"
	"reflect"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/water"
)

func r5Scene(size int, wet bool) InitialScene {
	s := testScene(size)
	for i := range s.Terrain.Points {
		binary.LittleEndian.PutUint16(s.Terrain.Points[i][2:4], 8320)
		if wet {
			s.Terrain.Points[i][4] |= 0x40
		}
	}
	t0, t1 := AssetKey{70}, AssetKey{71}
	s.Textures = append(s.Textures, TextureAsset{Key: t0, Sampling: SamplingNativeWater, NativeSamplerFlags: 14, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{180, 80, 40, 128}}}}, TextureAsset{Key: t1, Sampling: SamplingNativeWater, NativeSamplerFlags: 14, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{30, 90, 210, 192}}}})
	d := WaterDefinition{Key: AssetKey{72}, RowID: "LSha", Frames: []WaterTextureSlot{{t0, WaterSlotOrdinary}, {t1, WaterSlotOrdinary}}, Cells: 2, TextureRate: 4, Motion: WaterMotion{Max: [3]float32{8, 8, 2}, Rate: [3]float32{1, 2, 1}}, MinDepth: 0, MaxDepth: 100, DeepLevel: 50, GlobalRGBA: [4]byte{255, 255, 255, 255}, FilterMode: 2, Lighting: true, NativeSamplerFlags: 14}
	for i := range d.DepthRGBA {
		d.DepthRGBA[i] = [4]byte{255, 255, 255, 255}
	}
	s.Water = &WaterSource{Definitions: []WaterDefinition{d}, GroundRules: water.GroundRules{MaxHeight: 1280}, Deformation: WaterDeformationNoneInPreview}
	r5RefreshSource(s.Water)
	return s
}
func r5RefreshSource(s *WaterSource) {
	h, e := WaterCatalogHash(*s)
	if e != nil {
		panic(e)
	}
	s.Phase.CatalogHash = h
	s.Phase.Types = nil
	for _, d := range s.Definitions {
		p, e := water.CompilePhase(r5Rules(d))
		if e != nil {
			panic(e)
		}
		v := p.InitialState()
		s.Phase.Types = append(s.Phase.Types, WaterPhaseState{Definition: d.Key, Offset: v.Offset, Direction: v.Direction, TextureTime: v.TextureTime, TextureIndex: v.TextureIndex})
	}
}
func r5Prepare(t testing.TB, r *Renderer, s InitialScene, phase WaterFrameInput) {
	t.Helper()
	in := r4Input(r, r4Times{assets: s.Models})
	in.Water = &phase
	if e := r.PrepareModelFrame(in); e != nil {
		t.Fatal(e)
	}
}
func r5Packet(t testing.TB, r *Renderer) rendering.SceneFramePacket {
	t.Helper()
	p, e := r.CaptureSceneFrame(engine.RenderFrame{Width: int32(r.view.Width), Height: int32(r.view.Height)})
	if e != nil || len(p) != 1 {
		t.Fatal("水实际冻结包失败", e, len(p))
	}
	return p[0]
}

func TestR5WaterDefinitionsProfilesAndOwnership(t *testing.T) {
	s := r5Scene(9, true)
	r, _ := r4Open(t, s)
	defer r.Close()
	old := r.scene.water.catalog
	s.Water.Definitions[0].Frames[0].Texture = AssetKey{99}
	s.Water.Phase.Types[0].Offset[0] = 77
	if r.scene.water.catalog != old || r.scene.water.types[0].definition.Frames[0].Texture != (AssetKey{70}) || r.scene.water.lastPhase[0].Offset[0] != 0 {
		t.Fatal("Open后仍借用可变水目录/相位")
	}
	for _, mutate := range []func(*WaterSource){func(w *WaterSource) { w.Deformation = 0 }, func(w *WaterSource) { w.Deformation = WaterDeformationUnsupportedActive }, func(w *WaterSource) { w.Definitions[0].Frames = nil }, func(w *WaterSource) { w.Definitions[0].NativeSamplerFlags = 1 }, func(w *WaterSource) { w.Definitions[0].Cells = 0 }} {
		candidate := r5Scene(9, true)
		mutate(candidate.Water)
		if _, e := WaterCatalogHash(*candidate.Water); e == nil {
			t.Fatal("坏水目录被成功接纳")
		}
	}
	t.Run("原NULL槽的V2兼容与普通槽分域", func(t *testing.T) {
		candidate := r5Scene(5, true)
		candidate.Water.Definitions[0].Frames[0].Profile = WaterSlotNullFallbackV2
		pixels := make([]byte, 8*8*4)
		for i := 0; i < len(pixels); i += 4 {
			copy(pixels[i:], []byte{0, 0, 192, 64})
		}
		for i := range candidate.Textures {
			if candidate.Textures[i].Key == (AssetKey{70}) {
				candidate.Textures[i].NativeSamplerFlags = 1
				candidate.Textures[i].Levels = []rendering.TextureMipRGBA{{Width: 8, Height: 8, Pixels: pixels}}
			}
		}
		r5RefreshSource(candidate.Water)
		fallback, _ := r4Open(t, candidate)
		defer fallback.Close()
		if fallback.scene.water.types[0].definition.Frames[0].Profile != WaterSlotNullFallbackV2 {
			t.Fatal("原NULL槽被普通水profile覆盖")
		}
		pixels[2] = 191
		bad := newRenderer(newFakeResources(), 3)
		defer bad.Close()
		if e := bad.SetView(testView()); e != nil {
			t.Fatal(e)
		}
		if e := bad.Open(candidate); e == nil {
			t.Fatal("错误常量像素被冒作V2 NULL构造槽")
		}
	})
	good := r5Scene(9, true)
	p := good.Water.Phase
	p.Types = append([]WaterPhaseState(nil), p.Types...)
	p.Types[0].TextureIndex = 2
	if e := r.PrepareModelFrame(ModelFrameInput{DocID: r.scene.docID, SimulationRevision: 1, SampleSerial: 1, Times: r4Times{assets: good.Models}, Water: &p}); e == nil {
		t.Fatal("越界槽成功")
	}
}

func TestR5WaterGeometryCornersGroundAndLocalPatch(t *testing.T) {
	s := r5Scene(9, false)
	s.Terrain.Points[0][4] |= 0x40
	r, f := r4Open(t, s)
	defer r.Close()
	geo := r.scene.water.chunks[0].geometry[0]
	raw := f.geometry[geo.ref]
	if geo.count != 6 || len(raw.vertices) != 4 || !reflect.DeepEqual(raw.indices, []uint32{0, 2, 1, 2, 3, 1}) {
		t.Fatal("一湿角未保完整quad/一次反射索引", geo.count, raw.indices)
	}
	for i, v := range raw.vertices {
		want := [2]float32{float32(corners[i][0]) * .5, float32(corners[i][1]) * .5}
		if v.Position[1] != 32 || v.Normal[1] != 1 || [2]float32(v.UV0) != want {
			t.Fatal("静态Z/上法线/原cells UV不符", i, v, want)
		}
	}
	if r.scene.water.chunks[1].geometry[0].count != 0 {
		t.Fatal("空源块被虚造水格")
	}
	// depth==0不入选；不能只凭WaterFlag。
	s2 := r5Scene(5, true)
	for i := range s2.Terrain.Points {
		binary.LittleEndian.PutUint16(s2.Terrain.Points[i][2:4], 8192)
	}
	r2, _ := r4Open(t, s2)
	defer r2.Close()
	if r2.scene.water.chunks[0].geometry[0].count != 0 {
		t.Fatal("相等水/ground误算湿角")
	}
	// 使用实际局部Apply，旧CPU正文/Ref不变，不重置phase。
	before := r.scene.terrain.source.Points[0]
	after := before
	binary.LittleEndian.PutUint16(after[:2], 8192+256)
	old := r.scene.water.chunks[0]
	phase := append([]WaterPhaseState(nil), r.scene.water.lastPhase...)
	if e := r.Apply(ChangeSet{DocID: s.DocID, BaseRevision: 1, Revision: 2, Terrain: []TerrainPointChange{{Index: 0, Before: before, After: after}}}); e != nil {
		t.Fatal(e)
	}
	if r.scene.water.chunks[0] == old || old.geometry[0].ref != geo.ref || old.geometry[0].count != 6 || !reflect.DeepEqual(phase, r.scene.water.lastPhase) {
		t.Fatal("局部Apply未COW水块或推进了phase")
	}
}
