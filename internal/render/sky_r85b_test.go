package render

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// R85b合成天空：单三角＋Stand 0..60000、一盏方向灯（环境0.8白）；层带Unfogged|NoDepthTest|NoDepthSet。
const r85bSkySource = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,60000}, } }
Textures 1 { Bitmap { Image "sky.blp", } }
Materials 1 { Material { Layer { FilterMode None, TwoSided, Unfogged, NoDepthTest, NoDepthSet, static TextureID 0, static Alpha 1, } } }
Geoset {
 Vertices 3 { {-100,-100,50}, {100,-100,50}, {0,100,50}, }
 Normals 3 { {0,0,-1}, {0,0,-1}, {0,0,-1}, }
 TVertices 3 { {0,0}, {1,0}, {0,1}, }
 VertexGroup { 0,0,0, }
 Faces 1 3 { Triangles { {0,1,2}, } }
 Groups 1 1 { Matrices {0}, }
 MaterialID 0,
}
Bone "Root" { ObjectId 0, GeosetId 0, GeosetAnimId None, }
Light "Sun" { ObjectId 1, Directional,
 static Color {1,1,1}, static Intensity 1, static AmbColor {1,1,1}, static AmbIntensity 0.8,
}
PivotPoints 2 { {0,0,0}, {0,0,0}, }
`

func r85bSkyInput(t *testing.T, texture AssetKey, lit bool) *SkySource {
	t.Helper()
	options := mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8}
	definition, err := mdx.CompileClassicGame([]byte(r85bSkySource), options, mdx.ClassicMaterialGameD3D9)
	if err != nil {
		t.Fatal(err)
	}
	clock := mdx.DNCCompileConfig{ScaledAnimTime: 60, DayHours: 24}
	sky := &SkySource{Path: "sky.mdl", Clock: clock, Model: ModelAsset{Key: AssetKey{0x85}, SourceKey: LogicalSourceKey{0x85}, Definition: definition, Textures: []ModelTextureBinding{{TextureID: 0, Texture: texture, NativeSamplerFlags: 2, SourceKey: LogicalSourceKey{0x86}}}}}
	if lit {
		model, err := mdx.ParseMDLSource([]byte(r85bSkySource))
		if err != nil {
			t.Fatal(err)
		}
		if sky.Light, err = mdx.CompileDNCGame(model, mdx.ClassicDefinitionKey(sha256.Sum256([]byte(r85bSkySource))), options, clock); err != nil {
			t.Fatal(err)
		}
	}
	return sky
}

func r85bSkyRenderer(t *testing.T, lit bool, hour float32) (*Renderer, *fakeResources) {
	t.Helper()
	f := newFakeResources()
	r := newRenderer(f, 85)
	r.camera = f.ref()
	view := testView()
	view.NativeCamera.Eye = [3]float32{123, -456, 789}
	if err := r.SetView(view); err != nil {
		t.Fatal(err)
	}
	input := testScene(5)
	input.Environment.TimeOfDayHours = hour
	input.Sky = r85bSkyInput(t, AssetKey{2}, lit)
	if err := r.Open(input); err != nil {
		t.Fatal(err)
	}
	return r, f
}

func TestR85bSkyRunsFirstWithOwnUniformAndEye(t *testing.T) {
	r, f := r85bSkyRenderer(t, true, 18)
	packet := testFrame(t, r)
	pass := packet.Passes[0]
	sky := r.scene.sky
	// 原pass0在地表之前：首个run即天空，且绑定自有uniform而非模型页uniform。
	if len(pass.Runs) < 2 {
		t.Fatal("天空或地表run缺失", len(pass.Runs))
	}
	var desc *rendering.SceneBindingsDesc
	for i := range f.bindings {
		if f.bindings[i].Pipeline == pass.Runs[0].Pipeline && len(f.bindings[i].Buffers) > 0 && f.bindings[i].Buffers[0].Range.Resource == sky.uniform {
			desc = &f.bindings[i]
		}
	}
	if desc == nil {
		t.Fatal("首个run不是绑定天空自有uniform的天空run")
	}
	// 层NoDepthTest|NoDepthSet|Unfogged|TwoSided：flags清掉深度测试/写、雾和剔除位。
	if pass.Runs[0].Geometry != sky.gpu.gpu.geosets[0].geometry || binary.LittleEndian.Uint32(pass.Push[pass.Runs[0].PushOffset+44:]) != 1 {
		t.Fatal("天空run几何或深度/雾/剔除位不对", binary.LittleEndian.Uint32(pass.Push[pass.Runs[0].PushOffset+44:]))
	}
	var uniform, storage []byte
	for _, u := range packet.Uploads {
		switch u.Target.Resource {
		case sky.uniform:
			uniform = u.Source
		case sky.storage.ref:
			storage = u.Source
		}
	}
	if len(uniform) != frameUniformBytes || len(storage) < 48 {
		t.Fatal("天空自有uniform/冻结页未上传", len(uniform), len(storage))
	}
	// 组矩阵平移=原相机Eye（War3 XYZ），基为单位。
	m := make([]float32, 12)
	for i := range m {
		m[i] = math.Float32frombits(binary.LittleEndian.Uint32(storage[i*4:]))
	}
	if m[0] != 1 || m[4] != 1 || m[8] != 1 || m[9] != 123 || m[10] != -456 || m[11] != 789 {
		t.Fatal("天空没有以原相机Eye为中心", m)
	}
	// 天空只受自身LITE：环境0.8白、一盏方向灯，不借场景单位灯（testScene为环境1、无方向灯）。
	read := func(at int) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(uniform[at:])) }
	for c := 0; c < 3; c++ {
		if math.Abs(float64(read(96+c*4))-0.8) > 0.01 {
			t.Fatal("天空单位槽环境不是自身LITE", c, read(96+c*4))
		}
	}
	if read(628) != 1 || read(632) != 1 {
		t.Fatal("天空自身方向灯或光照开关缺失", read(628), read(632))
	}
	// 18时：phase≈60×18/24=45s（原软浮点乘＋倒数表），须与同节律DNC灯自身选帧逐位相同。
	st := r.Status().Sky
	state, _ := sky.source.Light.NewState()
	_, snapshot, err := sky.source.Light.Prepare(state, mdx.DNCPrepareInput{Stamp: mdx.RibbonFrameStamp{DocID: r.scene.docID}, EnvironmentRevision: 1, Hour: 18})
	if err != nil {
		t.Fatal(err)
	}
	if st.Path != "sky.mdl" || st.Sequence != 0 || st.FrameMS != snapshot.Info().Time.FrameMS || math.Abs(float64(st.FrameMS)-45000) > 5 || !st.Lit || st.Draws != 1 || st.Eye != [3]float32{123, -456, 789} {
		t.Fatal("天空状态不符", st, snapshot.Info().Time)
	}
}

func TestR85bSkyUnlitAndAbsent(t *testing.T) {
	r, _ := r85bSkyRenderer(t, false, 6)
	packet := testFrame(t, r)
	push := packet.Passes[0].Push[packet.Passes[0].Runs[0].PushOffset:]
	// 无可用自身灯按V3政策不受光：flags光照位清零，uniform光照开关为0。
	if binary.LittleEndian.Uint32(push[44:]) != 0 || r.Status().Sky.Lit || math.Abs(float64(r.Status().Sky.FrameMS)-15000) > 5 {
		t.Fatal("无灯天空仍受光或日时帧不对", binary.LittleEndian.Uint32(push[44:]), r.Status().Sky)
	}
	// 未设天空：无天空run，首run仍是地表管线，状态为零值。
	plain, _ := testRenderer(t, 5)
	packet = testFrame(t, plain)
	if plain.scene.sky != nil || plain.Status().Sky != (SkyStats{}) || packet.Passes[0].Runs[0].Pipeline != plain.target.pipelines[pipelineKey{terrain: true, blend: BlendOpaque}] {
		t.Fatal("未设天空的场景出现天空或首run不是地表")
	}
}
