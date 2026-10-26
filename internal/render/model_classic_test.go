package render

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func classicFixtureAppearance() ModelAppearance {
	return ModelAppearance{DefinitionRGB: [3]byte{255, 255, 255}, Opacity: 255, EffectiveScale: [3]float32{1, 1, 1}}
}
func classicFixtureCamera() mdx.ClassicCamera {
	return mdx.ClassicCamera{Present: true, Eye: [3]float32{0, 0, 1000}, Target: [3]float32{}, Direction: [3]float32{0, 0, -1}}
}

// 冷输入是独立MDL作者正文；期望不从本次渲染的geometry/push反推。
func classicFixtureSource(size float32, layers int, filter uint32, two, animated bool) string {
	names := []string{"None", "Transparent", "Blend", "Additive", "AddAlpha", "Modulate", "Modulate2x"}
	var material strings.Builder
	for i := 0; i < layers; i++ {
		fmt.Fprintf(&material, "Layer { FilterMode %s, %s static TextureID 0, static Alpha 1, }\n", names[filter], map[bool]string{true: "TwoSided,", false: ""}[two])
	}
	motion := ""
	if animated {
		motion = `Sequences 1 { Anim "Stand" { Interval {0,1000}, NonLooping, } }
Bone "Root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, Translation 2 { Linear, 0:{0,0,0}, 1000:{256,0,0}, } }
PivotPoints 1 { {0,0,0}, }`
	}
	return fmt.Sprintf(`Version { FormatVersion 800, }
%s
Textures 1 { Bitmap { Image "a.blp", } }
Materials 1 { Material { %s } }
Geoset {
 Vertices 3 { {%g,%g,128}, {%g,%g,128}, {0,%g,128}, }
 Normals 3 { {0,0,1}, {0,0,1}, {0,0,1}, }
 TVertices 3 { {0,0}, {1,0}, {0,1}, }
 VertexGroup { 0,0,0, }
 Faces 1 3 { Triangles { {0,1,2}, } }
 Groups 1 1 { Matrices {0}, }
 MaterialID 0,
}`, motion, material.String(), -size, -size, size, -size, size)
}
func classicDefinition(source string) *mdx.ClassicDefinition {
	d, e := mdx.CompileClassic([]byte(source), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if e != nil {
		panic(e)
	}
	return d
}
func classicFixtureAsset(key, texture AssetKey, size float32, layers int, filter uint32, two bool) ModelAsset {
	return ModelAsset{Key: key, SourceKey: LogicalSourceKey(key), Definition: classicDefinition(classicFixtureSource(size, layers, filter, two, false)), Textures: []ModelTextureBinding{{TextureID: 0, Texture: texture, NativeSamplerFlags: 2, SourceKey: LogicalSourceKey(texture)}}}
}

type classicTestTime struct {
	frame  int32
	global uint32
	fail   ObjectID
	error  bool
}

func (c classicTestTime) ResolveClassicTime(id ObjectID, _ AssetKey) (mdx.ClassicTime, error) {
	if c.error && id == c.fail {
		return mdx.ClassicTime{}, fmt.Errorf("定向resolver失败")
	}
	return mdx.ClassicTime{Sequence: -1, FrameMS: c.frame, GlobalElapsedMS: c.global}, nil
}
func prepareTestModel(t testing.TB, r *Renderer) {
	t.Helper()
	if err := r.PrepareModelFrame(ModelFrameInput{DocID: r.scene.docID, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1, Times: classicTestTime{}}); err != nil {
		t.Fatal(err)
	}
}

func TestR3RendererClassicPersistentDefinitionAndSourceTokens(t *testing.T) {
	input := testScene(9)
	copyAsset := input.Models[0]
	copyAsset.SourceKey = LogicalSourceKey{99}
	copyAsset.Textures = append([]ModelTextureBinding(nil), copyAsset.Textures...)
	copyAsset.Textures[0].SourceKey = LogicalSourceKey{98}
	input.Models = append(input.Models, copyAsset)
	other := input.Objects[0]
	other.ID.Slot = 2
	other.ModelSourceKey = copyAsset.SourceKey
	input.Objects = append(input.Objects, other)
	f := newFakeResources()
	r := newRenderer(f, 44)
	r.camera = f.ref()
	if e := r.SetView(testView()); e != nil {
		t.Fatal(e)
	}
	if e := r.Open(input); e != nil {
		t.Fatal(e)
	}
	sourceA := r.scene.modelSources[sourceID(input.Objects[0])]
	sourceB := r.scene.modelSources[sourceID(other)]
	if sourceA.gpu != sourceB.gpu || len(r.scene.models) != 1 || r.scene.modelTokens.models[sourceA.asset.SourceKey] == r.scene.modelTokens.models[sourceB.asset.SourceKey] || r.scene.modelTokens.textures[LogicalSourceKey{2}] == r.scene.modelTokens.textures[LogicalSourceKey{98}] {
		t.Fatal("GPU去重合并了逻辑来源")
	}
	first := r.scene.objects[input.Objects[0].ID]
	token := first.token
	geo := sourceA.gpu.geometry
	count := f.geometryCalls
	prepareTestModel(t, r)
	old := r.modelFrame
	oldHash := old.hash
	oldGroups := append([]mdx.ClassicMatrix48(nil), old.geos[0].groups...)
	moved := first.object
	moved.World[12] = 64
	if e := r.Apply(ChangeSet{DocID: input.DocID, BaseRevision: 1, Revision: 2, Updated: []ObjectUpdate{{Before: first.object, After: moved, ChangeMask: ObjectChangePosition}}}); e != nil {
		t.Fatal(e)
	}
	if r.scene.objects[moved.ID].token != token || r.scene.objects[moved.ID].sampler != first.sampler || f.geometryCalls != count || sourceA.gpu.geometry != geo {
		t.Fatal("暖变换重新登记/重启实例")
	}
	prepareTestModel(t, r)
	if r.modelFrame == old || old.hash != oldHash || !reflect.DeepEqual(old.geos[0].groups, oldGroups) {
		t.Fatal("下一Sample改写旧自有body")
	}
	next := r.scene.modelTokens.next
	if e := r.Apply(ChangeSet{DocID: input.DocID, BaseRevision: 2, Revision: 3, Remove: []ObjectID{moved.ID}}); e != nil {
		t.Fatal(e)
	}
	if e := r.Apply(ChangeSet{DocID: input.DocID, BaseRevision: 3, Revision: 4, Upsert: []Object{moved}}); e != nil {
		t.Fatal(e)
	}
	if r.scene.objects[moved.ID].token <= next || r.scene.objects[moved.ID].sampler == first.sampler {
		t.Fatal("Undo重加误复用已删除运行体")
	}
	materialInput := func(mode uint32) InitialScene {
		parent := map[uint32]string{0: "", 1: "ConstantColor,", 2: "TwoSided,", 3: "ConstantColor, TwoSided,"}[mode]
		// 父bit0与层Unshaded分域；非白GEOA、KGAO/KMTF/KMTA均有独立字面期望。
		source := fmt.Sprintf(`Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,1000}, NonLooping, } }
Textures 2 { Bitmap { Image "a.blp", } Bitmap { Image "b.blp", } }
Materials 1 { Material { %s PriorityPlane -7,
 Layer { FilterMode Blend, Unshaded, TwoSided, Unfogged, NoDepthTest, NoDepthSet,
  TextureID 2 { DontInterp, 0:0, 500:1, } Alpha 2 { DontInterp, 0:1, 500:0.5, } }
 Layer { FilterMode Transparent, static TextureID 0, static Alpha 0.75, }
} }
Bone "Root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }
PivotPoints 1 { {0,0,0}, }
Geoset {
 Vertices 3 { {-48,-48,128}, {48,-48,128}, {0,48,128}, }
 Normals 3 { {0,0,1}, {0,0,1}, {0,0,1}, }
 TVertices 3 { {0,0}, {1,0}, {0,1}, } VertexGroup { 0,0,0, }
 Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, }
 MaterialID 0, MinimumExtent {-48,-48,128}, MaximumExtent {48,48,128},
}
GeosetAnim { GeosetId 0, static Color {0.25,0.5,0.75}, Alpha 2 { DontInterp, 0:0.5, 500:0.25, } }
`, parent)
		input := testScene(9)
		second := input.Textures[1]
		second.Key = AssetKey{4}
		input.Textures = append(input.Textures, second)
		input.Models = []ModelAsset{{Key: AssetKey{70}, SourceKey: LogicalSourceKey{71}, Definition: classicDefinition(source), Textures: []ModelTextureBinding{{TextureID: 0, Texture: AssetKey{2}, SourceKey: LogicalSourceKey{21}, NativeSamplerFlags: 2}, {TextureID: 1, Texture: AssetKey{4}, SourceKey: LogicalSourceKey{22}, NativeSamplerFlags: 2}}}}
		input.Objects[0].Asset = input.Models[0].Key
		input.Objects[0].ModelSourceKey = input.Models[0].SourceKey
		input.Objects[0].Appearance.DefinitionRGB = [3]byte{128, 200, 64}
		return input
	}
	for _, mode := range []uint32{0, 1} {
		t.Run(fmt.Sprintf("父RenderMode%d保原完整消费者", mode), func(t *testing.T) {
			input := materialInput(mode)
			asset := input.Models[0]
			cold := asset.Definition.ExportGeometry()
			if len(cold.Materials) != 1 || cold.Materials[0].RenderMode != mode || cold.Materials[0].PriorityPlane != -7 || len(cold.Materials[0].Layers) != 2 || cold.Materials[0].Layers[0].Shading != 0xf1 || cold.Materials[0].Layers[1].Shading != 0 || len(asset.Definition.TextureRequirements()) != 2 {
				t.Fatal("冷源父word/完整层/动画可达贴图未保留", cold.Materials)
			}
			r, _ := r4Open(t, input)
			t.Cleanup(func() {
				if err := r.Close(); err != nil {
					t.Error(err)
				}
			})
			source := r.scene.modelSources[sourceID(input.Objects[0])]
			if source == nil || source.asset.Definition != asset.Definition || source.asset.SourceKey != (LogicalSourceKey{71}) || !reflect.DeepEqual(source.asset.Textures, asset.Textures) || !reflect.DeepEqual(source.gpu.data, cold) || r.scene.modelTokens.models[asset.SourceKey] == 0 || r.scene.modelTokens.textures[LogicalSourceKey{21}] == r.scene.modelTokens.textures[LogicalSourceKey{22}] {
				t.Fatal("真实冷登记丢失定义/来源/逐层绑定或合并了纹理来源")
			}
			for _, sample := range []struct {
				frame      int32
				geoa       uint32
				visibility byte
				textureID  uint32
				wantPacked [2]uint32
			}{{0, 0x7f3f7fbf, 255, 0, [2]uint32{0x7f206430, 0x5f206430}}, {500, 0x3f3f7fbf, 127, 1, [2]uint32{0x1f206430, 0x2f206430}}} {
				if err := r.PrepareModelFrame(r4Input(r, r4Times{assets: input.Models, frame: sample.frame})); err != nil {
					t.Fatal(err)
				}
				if len(r.modelFrame.geos) != 1 {
					t.Fatal("完整GEOA模型样本未进入本帧", sample.frame)
				}
				g := r.modelFrame.geos[0]
				cached := r.modelSnapshots.entries[input.Objects[0].ID]
				if g.material.RenderMode != mode || g.state.PackedBGRA != sample.geoa || len(g.layers) != 2 || g.layers[0].visibility != sample.visibility || g.layers[1].visibility != 191 || g.layers[0].draw.texture[0] != asset.Textures[sample.textureID].Texture || cached == nil || cached.source != source || cached.definition != asset.Definition.Info().Key || len(r.modelFrame.q24) != 1 || int32(r.modelFrame.q24[0].words[1]) != -7 {
					t.Fatal("父bit0改变GEOA/KGAO/KMTF/KMTA、snapshot来源或共同队列", sample.frame)
				}
				for layer, alpha := range []byte{sample.visibility, 191} {
					if referenceNativePacked(sample.geoa, [3]byte{128, 200, 64}, [3]byte{255, 255, 255}, alpha) != sample.wantPacked[layer] {
						t.Fatal("独立字面packed与原生byte参考不一致")
					}
				}
				packets, err := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64})
				if err != nil || len(packets) != 1 {
					t.Fatal("完整材质实际packet未冻结", err, len(packets))
				}
				packet := packets[0]
				runs := 0
				for _, pass := range packet.Passes {
					for _, run := range pass.Runs {
						if run.Geometry != source.gpu.geosets[0].geometry {
							continue
						}
						if runs >= 2 || run.PushBytes != 96 || uint64(run.PushOffset)+96 > uint64(len(pass.Push)) {
							t.Fatal("实际逐层run或push范围不全")
						}
						push := pass.Push[run.PushOffset : run.PushOffset+96]
						want := [2][4]uint32{{4, 1, 1, 2}, {192, 31, 0, 1}}[runs]
						if binary.LittleEndian.Uint32(push[16:]) != sample.wantPacked[runs] || binary.LittleEndian.Uint32(push[20:]) != want[0] || binary.LittleEndian.Uint32(push[44:]) != want[1] || binary.LittleEndian.Uint32(push[64:]) != want[2] || binary.LittleEndian.Uint32(push[68:]) != want[3] {
							t.Fatal("实际push被父bit0白化或改写layer灯光/alpha/blend/depth状态", sample.frame, runs)
						}
						texture := asset.Textures[0].Texture
						if runs == 0 {
							texture = asset.Textures[sample.textureID].Texture
						}
						bound := false
						for key, ref := range packet.Lease.(*modelPageLease).page.bindings {
							if ref == run.Bindings && key.textures[0] == r.scene.textures[texture] {
								bound = true
							}
						}
						if !bound {
							t.Fatal("实际packet未消费本时刻KMTF与原来源纹理", sample.frame, runs)
						}
						runs++
					}
				}
				if runs != 2 {
					t.Fatal("完整两层未进入实际packet", runs)
				}
				completeTestFrame(r, packet)
				presentTestFrame(r, packet)
				packet.Lease.Release()
			}
		})
	}
	for _, mode := range []uint32{2, 3} {
		t.Run(fmt.Sprintf("RenderMode%d拒绝未批准位0x2", mode), func(t *testing.T) {
			bad := materialInput(mode)
			input := testScene(9)
			input.Textures = bad.Textures
			input.Models = append(input.Models, bad.Models[0])
			f := newFakeResources()
			r := newRenderer(f, 45)
			r.camera = f.ref()
			t.Cleanup(func() {
				if err := r.Close(); err != nil {
					t.Error(err)
				}
			})
			if err := r.SetView(testView()); err != nil {
				t.Fatal(err)
			}
			if err := r.Open(input); !errors.Is(err, ErrUnsupported) {
				t.Fatal("未批准/未闭合位0x2或其与bit0组合未typed拒绝", mode, err)
			}
			if r.scene != nil || r.modelFrame != nil || r.Status().DocID != "" || r.Status().ReadySampleSerial != 0 {
				t.Fatal("后续坏材质让冷候选半发布", mode)
			}
			if err := r.Open(testScene(9)); err != nil {
				t.Fatal("坏材质候选污染后续合法冷注册", err)
			}
			packet := testFrame(t, r)
			completeTestFrame(r, packet)
			presentTestFrame(r, packet)
			packet.Lease.Release()
		})
	}
}

func TestR3RendererClassicSampleFailureAndDesiredIdentity(t *testing.T) {
	r, _ := testRenderer(t, 9)
	prepareTestModel(t, r)
	old := r.modelFrame
	if e := r.SetModelState(ModelState{DocID: r.scene.docID, SimulationRevision: 2}); e != nil {
		t.Fatal(e)
	}
	if e := r.PrepareModelFrame(ModelFrameInput{DocID: r.scene.docID, SimulationRevision: 2, SampleSerial: 2, Times: classicTestTime{fail: ObjectID{1, 1}, error: true}}); e == nil {
		t.Fatal("没有触发第二实例/时基失败")
	}
	if r.modelFrame != old || r.Status().ReadySimulationRevision != 1 || r.Status().DesiredSimulationRevision != 2 || old.matches(r) {
		t.Fatal("失败重标旧body")
	}
	if e := r.PrepareModelFrame(ModelFrameInput{DocID: r.scene.docID, SimulationRevision: 2, SampleSerial: 2, Times: classicTestTime{}}); e == nil {
		t.Fatal("失败序号被复用")
	}
	prepareTestModel(t, r)
	if r.Status().ReadySimulationRevision != 2 || r.modelFrame.sample != 3 {
		t.Fatal("合法新号没有完整发布")
	}
}

func TestR3RendererClassicFrozenPacketBody(t *testing.T) {
	r, _ := testRenderer(t, 9)
	old := testFrame(t, r)
	saved := make([][]byte, len(old.Uploads))
	for i, u := range old.Uploads {
		saved[i] = append([]byte(nil), u.Source...)
	}
	o := r.scene.objects[ObjectID{1, 1}].object
	o.World[12] = 96
	if e := r.Apply(ChangeSet{DocID: r.scene.docID, BaseRevision: 1, Revision: 2, Upsert: []Object{o}}); e != nil {
		t.Fatal(e)
	}
	fresh := testFrame(t, r)
	if fresh.Passes[0].Runs[len(fresh.Passes[0].Runs)-1].Bindings == old.Passes[0].Runs[len(old.Passes[0].Runs)-1].Bindings {
		t.Fatal("旧未完成packet与新packet共享可写模型页")
	}
	for i, b := range saved {
		if !bytes.Equal(b, old.Uploads[i].Source) {
			t.Fatal("旧冻结上传正文被修改", i)
		}
	}
	old.Lease.Release()
	fresh.Lease.Release()
}
