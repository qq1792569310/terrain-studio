package app

import (
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 合法Game源：灯在pivot(0,0,90)，实例T(100,200,0)；expected事前固定为Kaiju XZY(100,90,200)。
const r80AppLightSource = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,1000}, } }
Textures 1 { Bitmap { Image "light.blp", } }
Materials 1 { Material { Layer { FilterMode None, static TextureID 0, static Alpha 1, } } }
Bone "root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }
Light "torch" { ObjectId 1, Omnidirectional, static Color {1,1,1}, static Intensity 10, static AmbColor {1,1,1}, static AmbIntensity 0, }
PivotPoints 2 { {0,0,0}, {0,0,90}, }
Geoset {
 Vertices 3 { {-96,-96,0},{96,-96,0},{0,96,0}, }
 Normals 3 { {0,0,1},{0,0,1},{0,0,1}, }
 TVertices 3 { {0,0},{1,0},{0,1}, }
 VertexGroup {0,0,0,}
 Faces 1 3 { Triangles { {0,1,2}, } }
 Groups 1 1 { Matrices {0}, }
 MaterialID 0, MinimumExtent {-96,-96,0}, MaximumExtent {96,96,0},
}
`

func TestR80LocalLightRuntimeSampling(t *testing.T) {
	o := mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8}
	q, err := mdx.QuoteGameNativeKRTX8Compile([]byte(r80AppLightSource), o, 1<<30)
	if err != nil {
		t.Fatal(err)
	}
	defs, err := mdx.CompileGameModelNativeKRTX8([]byte(r80AppLightSource), o, mdx.RibbonCompileBudget{MaxWorkspaceBytes: q.WorkspacePeakUpper, MaxRetainedBytes: q.RetainedUpper, MaxWorkSteps: q.WorkStepsUpper})
	if err != nil || defs.Lights == nil {
		t.Fatal("合法LITE源未到运行断言", err)
	}
	state, err := defs.NodePose.NewState()
	if err != nil {
		t.Fatal(err)
	}
	_, pose, err := defs.NodePose.Prepare(state, mdx.NodePosePrepareInput{Stamp: mdx.RibbonFrameStamp{DocID: "r80", SampleSerial: 1, PosePublishSerial: 1}, Key: mdx.RibbonModelKey{DocID: "r80", ModelInstanceID: 1, Generation: 1}, Ordinary: true, NodeDomain: mdx.ClassicNodeGameArithmetic, Time: mdx.ClassicTime{FrameMS: 0}, InstanceWorld: [16]float32{0: 1, 5: 1, 10: 1, 15: 1, 12: 100, 13: 200}})
	if err != nil {
		t.Fatal(err)
	}
	key := playbackAsset{render.AssetKey{8}, render.LogicalSourceKey{8}}
	d := &effectDocument{assets: map[playbackAsset]render.ModelAsset{key: {Key: key.key, SourceKey: key.source, Lights: defs.Lights, NodePose: defs.NodePose}}}
	shown, hidden := render.ObjectID{Slot: 2, Generation: 1}, render.ObjectID{Slot: 1, Generation: 1}
	states := map[render.ObjectID]scalarObjectState{
		shown:  {asset: key, opacity: 255, nodeResult: pose},
		hidden: {asset: key, opacity: 0, nodeResult: pose},
	}
	derived := []render.DerivedModelFrame{{Asset: key.key, SourceKey: key.source, Appearance: render.ModelAppearance{Opacity: 255}, NodePose: pose}}
	lights, err := d.sampleLocalLights(states, derived)
	if err != nil {
		t.Fatal(err)
	}
	// 普通opacity零不发布；普通与派生各一盏，同为XZY位置与发布色。
	if len(lights) != 2 || lights[0] != lights[1] || !lights[0].Point || lights[0].Vector != [3]float32{100, 90, 200} || lights[0].Intensity != 10 || lights[0].Diffuse[0] != 10 {
		t.Fatal("局部灯运行采样的门控、换轴或发布值不符", lights)
	}
	bytes, work, err := d.localLightSampleQuote()
	if err != nil || bytes != 0 || work != 0 {
		t.Fatal("无实例目录时报价应为零", bytes, work, err)
	}
	d.scalarObjects = states
	if bytes, work, err = d.localLightSampleQuote(); err != nil || bytes == 0 || work == 0 {
		t.Fatal("局部灯采样未报价", bytes, work, err)
	}
}
