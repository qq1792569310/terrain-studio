package mdx

import (
	"math"
	"testing"
)

// 源值与expected在首次执行前固定：实例T(100,200,0)，祖先T(10,0,0)，Omni pivot(0,0,90)；
// KLAI 0:2→1000:6线性，帧500为4；MDL静态Color {1,.5,.25}为BGR，桥接后RGB(.25,.5,1)按_ftol截断为63/127/255。
const r80Head = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,1000}, } }
Textures 1 { Bitmap { Image "light.blp", } }
Materials 1 { Material { Layer { FilterMode None, static TextureID 0, static Alpha 1, } } }
Bone "root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }
Helper "ancestor" { ObjectId 1, Translation 1 { DontInterp, 0:{10,0,0}, } }
`
const r80Geoset = `Geoset {
 Vertices 3 { {-96,-96,0},{96,-96,0},{0,96,0}, }
 Normals 3 { {0,0,1},{0,0,1},{0,0,1}, }
 TVertices 3 { {0,0},{1,0},{0,1}, }
 VertexGroup {0,0,0,}
 Faces 1 3 { Triangles { {0,1,2}, } }
 Groups 1 1 { Matrices {0}, }
 MaterialID 0, MinimumExtent {-96,-96,0}, MaximumExtent {96,96,0},
}
`
const r80LightSource = r80Head + `Light "torch" { ObjectId 2, Parent 1, Omnidirectional, static AttenuationStart 80, static AttenuationEnd 200,
 static Color {1,0.5,0.25}, Intensity 2 { Linear, 0:2, 1000:6, }, static AmbColor {1,1,1}, static AmbIntensity 0, }
Light "sun" { ObjectId 3, Directional, Color 1 { DontInterp, 0:{0,0,1}, }, static Intensity 1, static AmbColor {1,1,1}, static AmbIntensity 0.5, }
Light "hidden" { ObjectId 4, Omnidirectional, static Color {1,1,1}, static Intensity 9, static AmbColor {1,1,1}, static AmbIntensity 0,
 Visibility 1 { DontInterp, 0:0, }, }
PivotPoints 5 { {0,0,0}, {0,0,0}, {0,0,90}, {0,0,0}, {0,0,0}, }
` + r80Geoset

func r80Compile(t testing.TB, source string) GameModelDefinitions {
	t.Helper()
	o := ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8}
	q, err := QuoteGameNativeKRTX8Compile([]byte(source), o, 1<<30)
	if err != nil {
		t.Fatal("合法LITE源预扫未到断言", err)
	}
	d, err := CompileGameModelNativeKRTX8([]byte(source), o, RibbonCompileBudget{MaxWorkspaceBytes: q.WorkspacePeakUpper, MaxRetainedBytes: q.RetainedUpper, MaxWorkSteps: q.WorkStepsUpper})
	if err != nil {
		t.Fatal("合法LITE源未到断言", err)
	}
	return d
}

func TestR80LocalLightCompileAndSample(t *testing.T) {
	d := r80Compile(t, r80LightSource)
	if d.Lights == nil || d.Classic == nil || d.Lights.NodePoseDefinition() != d.NodePose || d.Classic.NodePoseDefinition() != d.NodePose {
		t.Fatal("LITE未与主网格共用同一共同节点根")
	}
	info := d.Lights.Info()
	if info.CompilerABI != LocalLightCompilerABI || info.LightCount != 3 || info.RetainedBytes == 0 || !d.Classic.Info().Dependencies.LocalLights {
		t.Fatal("LITE定义metadata不符", info)
	}
	if !d.NodePose.needed[1] || !d.NodePose.needed[2] || !d.NodePose.needed[3] || !d.NodePose.needed[4] {
		t.Fatal("LITE节点或其祖先未入共同needed域", d.NodePose.needed)
	}
	// 去掉LITE后共同节点key必须不同，避免同源旧计划命中缺灯根的冷定义。
	plain := r80Compile(t, r80Head+"PivotPoints 2 { {0,0,0}, {0,0,0}, }\n"+r80Geoset)
	if plain.Lights != nil || plain.NodePose.Info().Key == d.NodePose.Info().Key {
		t.Fatal("局部灯根未进入共同节点key")
	}
	state, err := d.NodePose.NewState()
	if err != nil {
		t.Fatal(err)
	}
	in := r46Input(500, false, 1)
	in.InstanceWorld = [16]float32{0: 1, 5: 1, 10: 1, 15: 1, 12: 100, 13: 200}
	_, pose, err := d.NodePose.Prepare(state, in)
	if err != nil {
		t.Fatal("合法LITE pose未到断言", err)
	}
	samples, err := d.Lights.Sample(pose)
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) != 2 || samples[0].Ordinal != 0 || samples[1].Ordinal != 1 {
		t.Fatal("隐藏灯被发布或源序错乱", samples)
	}
	near := func(a, b float32) bool { return math.Abs(float64(a-b)) < 1e-4 }
	torch := samples[0]
	if !torch.Point || torch.Vector != [3]float32{110, 200, 90} || !near(torch.Intensity, 4) || torch.AmbientIntensity != 0 {
		t.Fatal("Omni位置不是NodeWorld·pivot或KLAI未插值", torch)
	}
	if !near(torch.Diffuse[0], 63*4/255.0) || !near(torch.Diffuse[1], 127*4/255.0) || !near(torch.Diffuse[2], 4) || torch.Ambient != ([3]float32{}) {
		t.Fatal("静态RGB字节×强度/255发布不符", torch.Diffuse, torch.Ambient)
	}
	sun := samples[1]
	// 动画KLAC键{0,0,1}为BGR，即RGB红；R89c起Directional源也按点光，位置取NodeWorld·pivot（无父，pivot原点）。
	if !sun.Point || sun.Vector != [3]float32{100, 200, 0} || !near(sun.Diffuse[0], 1) || sun.Diffuse[1] != 0 || sun.Diffuse[2] != 0 || !near(sun.Ambient[0], .5) {
		t.Fatal("Directional源未按点光发布或动画BGR量化不符", sun)
	}
	quoteBytes, quoteWork, err := d.Lights.SampleQuote()
	if err != nil || quoteBytes < uint64(len(samples)) || quoteWork == 0 {
		t.Fatal("采样报价未覆盖结果", quoteBytes, quoteWork, err)
	}
}
