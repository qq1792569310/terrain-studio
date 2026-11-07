package app

import (
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 合法Game源：灯在pivot(0,0,90)，实例world与独立expected在完整父中按字面冻结。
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
	// 第三基(1,2,4)、t(100,200,300)与pivot90独立得到位置(190,380,660)；方向为(-1,-2,-4)。
	world := [16]float32{0: 1, 5: 1, 8: 1, 9: 2, 10: 4, 12: 100, 13: 200, 14: 300, 15: 1}
	for _, test := range []struct {
		name, sourceType string
		point            bool
		vector           [3]float32
	}{
		{"Type0点光", "Omnidirectional", true, [3]float32{190, 660, 380}},
		{"Type1方向", "Directional", false, [3]float32{-1, -4, -2}},
		{"Type2方向", "Ambient", false, [3]float32{-1, -4, -2}},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := []byte(strings.Replace(r80AppLightSource, "Omnidirectional,", test.sourceType+",", 1))
			o := mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8}
			q, err := mdx.QuoteGameNativeKRTX8Compile(source, o, 1<<30)
			if err != nil {
				t.Fatal(err)
			}
			defs, err := mdx.CompileGameModelNativeKRTX8(source, o, mdx.RibbonCompileBudget{MaxWorkSteps: q.WorkStepsUpper})
			if err != nil || defs.Lights == nil {
				t.Fatal("合法LITE源未到运行断言", err)
			}
			state, err := defs.NodePose.NewState()
			if err != nil {
				t.Fatal(err)
			}
			_, pose, err := defs.NodePose.Prepare(state, mdx.NodePosePrepareInput{Stamp: mdx.RibbonFrameStamp{DocID: "r102-app", SampleSerial: 1, PosePublishSerial: 1}, Key: mdx.RibbonModelKey{DocID: "r102-app", ModelInstanceID: 1, Generation: 1}, Ordinary: true, NodeDomain: mdx.ClassicNodeGameArithmetic, Time: mdx.ClassicTime{FrameMS: 0}, InstanceWorld: world})
			if err != nil {
				t.Fatal(err)
			}
			key := playbackAsset{render.AssetKey{8}, render.LogicalSourceKey{8}}
			d := &effectDocument{assets: map[playbackAsset]render.ModelAsset{key: {Key: key.key, SourceKey: key.source, Lights: defs.Lights, NodePose: defs.NodePose}}}
			shown, hidden := render.ObjectID{Slot: 2, Generation: 1}, render.ObjectID{Slot: 1, Generation: 1}
			states := map[render.ObjectID]scalarObjectState{
				shown:  {scalarObjectAuthor: &scalarObjectAuthor{asset: key, opacity: 255}, nodeResult: pose},
				hidden: {scalarObjectAuthor: &scalarObjectAuthor{asset: key, opacity: 0}, nodeResult: pose},
			}
			derived := []render.DerivedModelFrame{{Asset: key.key, SourceKey: key.source, Appearance: render.ModelAppearance{Opacity: 255}, NodePose: pose}}
			// 由原公开pose状态按node_runtime.go形成连续列；固定字段沿第十二批scalar_runtime.go作者头，采样数值保持。
			table := d.scalarTableFor(states)
			lights, err := d.sampleLocalLights(table, derived)
			if err != nil {
				t.Fatal(err)
			}
			// 普通opacity零不发布；两入口各一盏，Point照传，XYZ只换轴一次且方向不归一化。
			if len(lights) != 2 || lights[0] != lights[1] || lights[0].Point != test.point || lights[0].Vector != test.vector || lights[0].Intensity != 10 || lights[0].Diffuse[0] != 10 {
				t.Fatal("源Type的门控、换轴或发布值不符", lights)
			}
			work, err := d.localLightSampleWork()
			if err != nil || work != 0 {
				t.Fatal("无实例目录时工作量应为零", work, err)
			}
			d.scalarObjects = table
			if work, err = d.localLightSampleWork(); err != nil || work == 0 {
				t.Fatal("局部灯采样未计工作量", work, err)
			}
		})
	}
}
