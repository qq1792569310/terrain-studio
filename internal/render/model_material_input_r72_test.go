package render

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type R72MaterialSource struct {
	ID, AssetByte, RawFilter, RawShading uint32
	World                                [16]float32
	Blend, Disable, AlphaRef             uint32
}

type R72MaterialControl struct {
	Case  string
	Pixel [2]int
	RGBA  [4]byte
}

type R72MaterialOracle struct {
	SchemaVersion                             int
	Policy, Version, GPUSource                string
	Frozen                                    bool
	GPUSources                                []R72MaterialSource
	CPUExtra                                  R72MaterialSource
	Time, NextTime                            mdx.ClassicTime
	Vertices, Normals                         [3][3]float32
	SourceIndices                             [3]uint16
	RegisteredIndices                         [3]uint32
	TextureRGBA, GroundRGBA, Tolerance        [4]byte
	Width, Height                             int
	View, Projection                          [16]float32
	Eye, Target, Direction                    [3]float32
	Clear                                     [4]float32
	Controls                                  []R72MaterialControl
	SceneCount, ImageCopyCount, CheckedPixels int
	NativePixelGold                           bool
}

// 测试和独立GPU共读根预先冻结的唯一表。
func R72TestReadOracle(t testing.TB) (R72MaterialOracle, string) {
	t.Helper()
	path := os.Getenv("TERRAIN_V3_R72_EXPECTED_PATH")
	expected, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r72-native-input-consumption-20261031", "b", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), expected) {
		t.Fatal("R72缺唯一独立预期路径", path, err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("R72独立预期不可读", err)
	}
	var o R72MaterialOracle
	if err = json.Unmarshal(body, &o); err != nil {
		t.Fatal("R72独立预期解析失败", err)
	}
	if o.SchemaVersion != 1 || o.Policy != "r72-game-material-input-independent-r0" || o.Version != "0.17.46" || !o.Frozen || o.GPUSource == "" || len(o.GPUSources) != 4 || len(o.Controls) != 5 || o.Width != 512 || o.Height != 512 || o.SceneCount != 1 || o.ImageCopyCount != 1 || o.CheckedPixels != 5 || o.NativePixelGold {
		t.Fatal("R72独立输入或规模不同")
	}
	if o.Time != (mdx.ClassicTime{Sequence: 0, FrameMS: 0}) || o.NextTime != (mdx.ClassicTime{Sequence: 0, FrameMS: 500}) || o.TextureRGBA != ([4]byte{220, 20, 30, 128}) || o.GroundRGBA != ([4]byte{20, 180, 30, 255}) || o.Tolerance != ([4]byte{1, 1, 1, 0}) {
		t.Fatal("R72时基或独立颜色不同")
	}
	if o.SourceIndices != ([3]uint16{0, 1, 2}) || o.RegisteredIndices != ([3]uint32{0, 2, 1}) || o.CPUExtra.RawFilter != ^uint32(0) || o.CPUExtra.RawShading != 0x8000001d {
		t.Fatal("R72原始图元或越界DWORD不同")
	}
	return o, path
}

// 只改合法MDX层记录的两个源DWORD，保实际parser和全部作者正文。
func r72Binary(t testing.TB, source string, filter, shading uint32) []byte {
	t.Helper()
	body := r30Wire(t, source, 800)
	for at := 4; at+8 <= len(body); {
		n := int(binary.LittleEndian.Uint32(body[at+4:]))
		start, end := at+8, at+8+n
		if n < 0 || end > len(body) {
			t.Fatal("R72合法MDX的chunk跨度不同")
		}
		if string(body[at:at+4]) == "MTLS" {
			if n < 48 || string(body[start+12:start+16]) != "LAYS" || binary.LittleEndian.Uint32(body[start+16:]) != 1 || binary.LittleEndian.Uint32(body[start+24:]) != 0 || binary.LittleEndian.Uint32(body[start+28:]) != 0x11 {
				t.Fatal("R72材料母本不是唯一None/Unshaded/TwoSided层")
			}
			binary.LittleEndian.PutUint32(body[start+24:], filter)
			binary.LittleEndian.PutUint32(body[start+28:], shading)
			return body
		}
		at = end
	}
	t.Fatal("R72缺MTLS源")
	return nil
}

func R72TestCompileAsset(t testing.TB, o R72MaterialOracle, source R72MaterialSource) ModelAsset {
	t.Helper()
	body := r72Binary(t, o.GPUSource, source.RawFilter, source.RawShading)
	a := R37TestCompileAsset(t, body, byte(source.AssetByte), true, false, false)
	info, geometry := a.Definition.Info(), a.Definition.ExportGeometry()
	if info.MaterialDomain != mdx.ClassicMaterialGameD3D9 || info.ScalarDomain != mdx.ClassicScalarGame || info.NodeDomain != mdx.ClassicNodeGameArithmetic || !info.HasAnimationHandle || len(geometry.Materials) != 1 || len(geometry.Materials[0].Layers) != 1 || len(geometry.Geosets) != 1 {
		t.Fatal("R72真实Game定义域、骨骼或材料不同", info)
	}
	layer, geo := geometry.Materials[0].Layers[0], geometry.Geosets[0]
	if layer.FilterMode != source.RawFilter || layer.Shading != source.RawShading || layer.TextureID != 0 || geo.SkinMode != mdx.ClassicRigidWorld || !reflect.DeepEqual(geo.MTGC, []uint32{1}) || !reflect.DeepEqual(geo.MATS, []uint32{0}) || !reflect.DeepEqual(geo.GNDX, []byte{0, 0, 0}) || len(geo.Draws) != 1 || !reflect.DeepEqual(geo.Draws[0].Indices, o.SourceIndices[:]) {
		t.Fatal("R72源DWORD、组或WORD丢失", layer, geo)
	}
	for i := 0; i < 3; i++ {
		for axis := 0; axis < 3; axis++ {
			if geo.Vertices[3*i+axis] != o.Vertices[i][axis] || geo.Normals[3*i+axis] != o.Normals[i][axis] {
				t.Fatal("R72源顶点或normal不同", i, axis)
			}
		}
	}
	return a
}

func R72TestView(o R72MaterialOracle, revision uint64) ViewState {
	return ViewState{Revision: revision, Width: uint32(o.Width), Height: uint32(o.Height), View: o.View, Projection: o.Projection, Clear: o.Clear, NativeCamera: mdx.ClassicCamera{Present: true, Eye: o.Eye, Target: o.Target, Direction: o.Direction}}
}

func R72TestSources(t testing.TB, o R72MaterialOracle, extra bool) ([]ModelAsset, []Object, map[ObjectID]ModelAsset, map[ObjectID]mdx.ClassicTime) {
	t.Helper()
	sources := append([]R72MaterialSource(nil), o.GPUSources...)
	if extra {
		v := o.CPUExtra
		v.ID, v.AssetByte, v.World = 5, 76, identity()
		v.World[12], v.World[14] = -256, 256
		sources = append(sources, v)
	}
	var assets []ModelAsset
	var objects []Object
	assetsByID := make(map[ObjectID]ModelAsset)
	times := make(map[ObjectID]mdx.ClassicTime)
	for _, source := range sources {
		a := R72TestCompileAsset(t, o, source)
		id := ObjectID{Slot: source.ID, Generation: 1}
		assets = append(assets, a)
		objects = append(objects, Object{ID: id, Asset: a.Key, ModelSourceKey: a.SourceKey, World: source.World, Appearance: classicFixtureAppearance()})
		assetsByID[id], times[id] = a, o.Time
	}
	return assets, objects, assetsByID, times
}

// 只在同token冻结时读取真实run、上传、贴图和整数push。
func R72TestCheckPacket(t testing.TB, r *Renderer, packet rendering.SceneFramePacket, o R72MaterialOracle, extra bool) R39GEOSPacketFact {
	t.Helper()
	fact, err := R39TestInspectPacket(r, packet)
	if err != nil {
		t.Fatal("R72真实packet观察失败", err)
	}
	count, opaque := 4, uint64(2)
	if extra {
		count, opaque = 5, 3
	}
	if len(fact.Runs) != count || fact.Stats.Queue20Collected != opaque || fact.Stats.Queue24Collected != 2 || fact.Stats.Queue20Truncated != 0 || fact.Stats.Queue24Truncated != 0 || fact.ModelSampleHash == (AssetKey{}) {
		t.Fatal("R72真实run或20/24队列不同", fact.Stats, len(fact.Runs))
	}
	appearances, err := R31TestInspectAppearancePacket(r, packet)
	if err != nil || len(appearances) != count {
		t.Fatal("R72实际push缺层", err, appearances)
	}
	seen := map[ObjectID]bool{}
	for _, run := range fact.Runs {
		id := run.Object
		if id.Generation != 1 || id.Slot == 0 || int(id.Slot) > count || seen[id] {
			t.Fatal("R72真实run对象不唯一", id)
		}
		seen[id] = true
		want := o.CPUExtra
		if id.Slot <= 4 {
			want = o.GPUSources[id.Slot-1]
		}
		if run.Descriptor[0] != want.Disable || run.Descriptor[1] != 1 || run.Descriptor[2] != 0 || run.Descriptor[5] != want.Blend || run.Texture != (AssetKey{2}) || run.TextureID != 0 || !run.Image.Valid() || !run.Geometry.Valid() || !run.Bindings.Valid() {
			t.Fatal("R72实际descriptor/纹理/geometry不同", id, run)
		}
		matches := 0
		for _, p := range appearances {
			if p.Object == id {
				matches++
				if p.AlphaRef != want.AlphaRef || p.Blend != want.Blend || p.Unshaded != 1 || p.Packed != 0xffffffff {
					t.Fatal("R72实际push没有消费原生状态", id, p)
				}
			}
		}
		if matches != 1 {
			t.Fatal("R72对象的真实push不唯一", id)
		}
	}
	return fact
}

func r72CheckTranslation(t testing.TB, r *Renderer, objects []Object, delta float32) {
	t.Helper()
	if r.modelFrame == nil || len(r.modelFrame.geos) != len(objects) {
		t.Fatal("R72缺真实GEOS组")
	}
	for _, geo := range r.modelFrame.geos {
		id := geo.object.object.ID
		if id.Slot == 0 || int(id.Slot) > len(objects) || len(geo.groups) != 1 {
			t.Fatal("R72真实组身份不同", id)
		}
		world := objects[id.Slot-1].World
		if geo.groups[0][9] != world[12]+delta || geo.groups[0][10] != world[14] || geo.groups[0][11] != 0 {
			t.Fatal("R72真实骨骼时点或对象位移不同", id, geo.groups[0])
		}
	}
}

func TestR72GameMaterialInputConsumers(t *testing.T) {
	o, _ := R72TestReadOracle(t)
	assets, objects, byID, times := R72TestSources(t, o, true)
	scene := testScene(9)
	scene.Models, scene.Objects = assets, objects
	scene.Textures[1].Levels[0].Pixels = append([]byte(nil), o.TextureRGBA[:]...)
	r, resources := r13Open(t, scene)
	R29TestObserveUVBindings(r)
	if err := r.SetView(R72TestView(o, r.view.Revision+1)); err != nil {
		t.Fatal("R72相机未接纳", err)
	}
	for _, a := range assets {
		g := r.scene.models[a.Key].geosets[0]
		body, ok := resources.geometry[g.geometry]
		if !ok || !reflect.DeepEqual(body.indices, o.RegisteredIndices[:]) || len(body.vertices) != 3 {
			t.Fatal("R72实际登记的WORD或顶点不同", body)
		}
	}
	input := R37TestFrozenInput(t, r, byID, times, nil)
	if err := r.PrepareModelFrame(input); err != nil {
		t.Fatal("R72帧0真实准备失败", err)
	}
	r72CheckTranslation(t, r, objects, 0)
	old := r13Freeze(t, r)
	first := R72TestCheckPacket(t, r, old, o, true)
	oldPush := append([]byte(nil), old.Passes[0].Push...)
	oldRuns := append([]rendering.SceneDrawRun(nil), old.Passes[0].Runs...)
	oldUploads := make([][]byte, len(old.Uploads))
	for i := range old.Uploads {
		oldUploads[i] = append([]byte(nil), old.Uploads[i].Source...)
	}
	for id := range times {
		times[id] = o.NextTime
	}
	input = R37TestFrozenInput(t, r, byID, times, nil)
	if err := r.PrepareModelFrame(input); err != nil {
		t.Fatal("R72帧500真实准备失败", err)
	}
	r72CheckTranslation(t, r, objects, 16)
	next := r13Freeze(t, r)
	second := R72TestCheckPacket(t, r, next, o, true)
	if first.Identity == second.Identity || first.ModelSampleHash == second.ModelSampleHash || !bytes.Equal(old.Passes[0].Push, oldPush) || !reflect.DeepEqual(old.Passes[0].Runs, oldRuns) {
		t.Fatal("R72新样本未改变或覆盖旧flight")
	}
	for i := range old.Uploads {
		if !bytes.Equal(old.Uploads[i].Source, oldUploads[i]) {
			t.Fatal("R72新样本改写旧flight上传", i)
		}
	}
	completeTestFrame(r, old)
	presentTestFrame(r, old)
	if receipt := r.Status().LastPresented; receipt == nil || receipt.Identity.Token != old.Identity.Token {
		t.Fatal("R72旧flight未按原身份完成呈现")
	}
	completeTestFrame(r, next)
	presentTestFrame(r, next)
	if receipt := r.Status().LastPresented; receipt == nil || receipt.Identity.Token != next.Identity.Token {
		t.Fatal("R72新flight未按原身份完成呈现")
	}
	old.Lease.Release()
	next.Lease.Release()
	warm := r29Recover(t, r, scene)
	if err := warm.SetView(R72TestView(o, warm.view.Revision+1)); err != nil {
		t.Fatal("R72暖恢复视图不同", err)
	}
	input = R37TestFrozenInput(t, warm, byID, times, nil)
	if err := warm.PrepareModelFrame(input); err != nil {
		t.Fatal("R72暖恢复采样失败", err)
	}
	warmPacket := r13Freeze(t, warm)
	R72TestCheckPacket(t, warm, warmPacket, o, true)
	r30FinishFrame(warm, warmPacket)
}
