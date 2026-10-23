package render

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"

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
