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
	"terrainstudiokaijuv3/internal/war3/texture"
)

type R74CoverageControl struct {
	Case  string
	Pixel [2]int
	RGBA  [4]byte
}

type R74CoverageOracle struct {
	SchemaVersion                             int
	Policy, Version                           string
	Frozen                                    bool
	ModelFile, ControlFile, TextureFile       string
	FlaggedSource, ControlSource              string
	TextureBase64                             []byte
	TextureRGBA, GroundRGBA                   [4]byte
	ParentWords                               [2]uint32
	HighParentWord                            uint32
	LayerWords                                [2]uint32
	BitmapFlags, NativeSamplerFlags           uint32
	Time                                      mdx.ClassicTime
	Width, Height                             int
	View, Projection                          [16]float32
	Eye, Target, Direction                    [3]float32
	Clear                                     [4]float32
	UnitAmbient, TerrainAmbient               [3]float32
	Fog                                       EnvironmentFog
	Worlds                                    [2][16]float32
	Vertices                                  [2][3][3]float32
	Normals                                   [3][3]float32
	SourceIndices                             [3]uint16
	RegisteredIndices                         [3]uint32
	Tolerance                                 [4]byte
	Controls                                  []R74CoverageControl
	SceneCount, ImageCopyCount, CheckedPixels int
	NativePixelGold                           bool
}

// 测试共读事前冻结的源与独立预期，实际结果不回填该表。
func R74TestReadOracle(t testing.TB) (R74CoverageOracle, string) {
	t.Helper()
	path := os.Getenv("TERRAIN_V3_R74_EXPECTED_PATH")
	want, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r74-native-parity-20261031", "b", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), want) {
		t.Fatal("R74缺唯一独立预期路径", path, err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("R74独立预期不可读", err)
	}
	var o R74CoverageOracle
	if err = json.Unmarshal(body, &o); err != nil {
		t.Fatal("R74独立预期解析失败", err)
	}
	if o.SchemaVersion != 1 || o.Policy != "r74-game-model-coverage-independent-r0" || o.Version != "0.17.48" || !o.Frozen || o.FlaggedSource == "" || o.ControlSource == "" || o.Width != 512 || o.Height != 512 || len(o.Controls) != 5 || o.SceneCount != 1 || o.ImageCopyCount != 1 || o.CheckedPixels != 5 || o.NativePixelGold {
		t.Fatal("R74独立源或验证规模不同")
	}
	if o.ParentWords != ([2]uint32{0, 0x3f}) || o.HighParentWord != 0x8000003f || o.LayerWords != ([2]uint32{0x0c, 0x0d}) || o.BitmapFlags != 0 || o.NativeSamplerFlags != 2 || o.Time != (mdx.ClassicTime{Sequence: 0, FrameMS: 0}) || o.SourceIndices != ([3]uint16{0, 1, 2}) || o.RegisteredIndices != ([3]uint32{0, 2, 1}) || o.TextureRGBA != ([4]byte{255, 255, 255, 255}) || o.Tolerance != ([4]byte{1, 1, 1, 0}) {
		t.Fatal("R74源字、时基、图元或独立颜色不同")
	}
	return o, path
}

// 从同一合法MDX只替换父材质DWORD，保留其余作者字节。
func r74HighParentWire(t testing.TB, source string, word uint32) []byte {
	t.Helper()
	body := r30Wire(t, source, 800)
	for at := 4; at+8 <= len(body); {
		n := int(binary.LittleEndian.Uint32(body[at+4:]))
		start, end := at+8, at+8+n
		if n < 0 || end > len(body) {
			t.Fatal("R74合法MDX的chunk跨度不同")
		}
		if string(body[at:at+4]) == "MTLS" {
			count := 0
			for pos := start; pos < end; {
				if pos+12 > end {
					t.Fatal("R74父材质记录不完整")
				}
				size := int(binary.LittleEndian.Uint32(body[pos:]))
				if size < 12 || size > end-pos || binary.LittleEndian.Uint32(body[pos+8:]) != 0x3f {
					t.Fatal("R74父材质母本不同")
				}
				binary.LittleEndian.PutUint32(body[pos+8:], word)
				pos += size
				count++
			}
			if count != 2 {
				t.Fatal("R74父材质数不同", count)
			}
			return body
		}
		at = end
	}
	t.Fatal("R74缺MTLS源")
	return nil
}

func r74CompileAsset(t testing.TB, body []byte, key byte, parent uint32, o R74CoverageOracle) ModelAsset {
	t.Helper()
	a := R37TestCompileAsset(t, body, key, true, false, false)
	info, geometry := a.Definition.Info(), a.Definition.ExportGeometry()
	if info.MaterialDomain != mdx.ClassicMaterialGameD3D9 || info.ScalarDomain != mdx.ClassicScalarGame || info.NodeDomain != mdx.ClassicNodeGameArithmetic || info.SourceVersion != 800 || !info.HasAnimationHandle || a.NodePose == nil || len(geometry.Materials) != 2 || len(geometry.Geosets) != 2 || len(geometry.Textures) != 1 || geometry.Textures[0].Flags != o.BitmapFlags || len(a.Textures) != 1 || a.Textures[0].NativeSamplerFlags != o.NativeSamplerFlags {
		t.Fatal("R74真实Game定义、骨骼或资源域不同", info)
	}
	for i, material := range geometry.Materials {
		if material.RenderMode != parent || len(material.Layers) != 1 {
			t.Fatal("R74父材质原字不同", i, material)
		}
		layer, geo := material.Layers[0], geometry.Geosets[i]
		if layer.ID != uint32(i) || layer.Shading != o.LayerWords[i] || layer.FilterMode != 0 || layer.TextureID != 0 || geo.MaterialID != uint32(i) || !reflect.DeepEqual(geo.MTGC, []uint32{1}) || !reflect.DeepEqual(geo.MATS, []uint32{0}) || !reflect.DeepEqual(geo.GNDX, []byte{0, 0, 0}) || len(geo.Draws) != 1 || !reflect.DeepEqual(geo.Draws[0].Indices, o.SourceIndices[:]) {
			t.Fatal("R74层原字、真实骨组或WORD不同", i, layer, geo)
		}
		for v := 0; v < 3; v++ {
			for axis := 0; axis < 3; axis++ {
				if geo.Vertices[v*3+axis] != o.Vertices[i][v][axis] || geo.Normals[v*3+axis] != o.Normals[v][axis] {
					t.Fatal("R74源顶点或法线不同", i, v, axis)
				}
			}
		}
	}
	return a
}

func R74TestTexture(t testing.TB, o R74CoverageOracle) []byte {
	t.Helper()
	image, err := texture.Decode(o.TextureFile, o.TextureBase64)
	if err != nil || image.Width != 1 || image.Height != 1 || !bytes.Equal(image.Pix, o.TextureRGBA[:]) {
		t.Fatal("R74实际TGA解码不同", err)
	}
	return append([]byte(nil), image.Pix...)
}

func R74TestEnvironment(o R74CoverageOracle) EnvironmentState {
	return EnvironmentState{Revision: 1, TimeOfDayHours: 12, LightingEnabled: true, Terrain: LightingState{Ambient: o.TerrainAmbient}, Unit: LightingState{Ambient: o.UnitAmbient}, Fog: o.Fog}
}

func R74TestView(o R74CoverageOracle, revision uint64) ViewState {
	return ViewState{Revision: revision, Width: uint32(o.Width), Height: uint32(o.Height), View: o.View, Projection: o.Projection, Clear: o.Clear, NativeCamera: mdx.ClassicCamera{Present: true, Eye: o.Eye, Target: o.Target, Direction: o.Direction}}
}

func R74TestSources(t testing.TB, o R74CoverageOracle) ([]ModelAsset, []Object, map[ObjectID]ModelAsset, map[ObjectID]mdx.ClassicTime) {
	t.Helper()
	sources := [2]string{o.ControlSource, o.FlaggedSource}
	var assets []ModelAsset
	var objects []Object
	byID := make(map[ObjectID]ModelAsset)
	times := make(map[ObjectID]mdx.ClassicTime)
	for i, source := range sources {
		a := r74CompileAsset(t, r30Wire(t, source, 800), byte(73+i), o.ParentWords[i], o)
		id := ObjectID{Slot: uint32(i + 1), Generation: 1}
		assets = append(assets, a)
		objects = append(objects, Object{ID: id, Asset: a.Key, ModelSourceKey: a.SourceKey, World: o.Worlds[i], Appearance: classicFixtureAppearance()})
		byID[id], times[id] = a, o.Time
	}
	if assets[0].Definition.Info().Key == assets[1].Definition.Info().Key || assets[0].SourceKey == assets[1].SourceKey {
		t.Fatal("R74不同父正文合并了来源身份")
	}
	return assets, objects, byID, times
}

// 从同token的实际run、绑定及上传读取父字之外仍由层控制的状态。
func R74TestCheckPacket(t testing.TB, r *Renderer, packet rendering.SceneFramePacket, o R74CoverageOracle) R39GEOSPacketFact {
	t.Helper()
	fact, err := R39TestInspectPacket(r, packet)
	if err != nil || len(fact.Runs) != 4 || fact.Stats.Queue20Collected != 4 || fact.Stats.Queue24Collected != 0 || fact.Stats.Queue20Truncated != 0 || fact.ModelSampleHash == (AssetKey{}) || fact.ModelStorageBytes == 0 {
		t.Fatal("R74真实run、上传或队列不同", err, fact.Stats, len(fact.Runs))
	}
	appearances, err := R31TestInspectAppearancePacket(r, packet)
	if err != nil || len(appearances) != 4 {
		t.Fatal("R74实际push缺层", err, appearances)
	}
	seen := map[[2]uint32]bool{}
	for _, run := range fact.Runs {
		key := [2]uint32{run.Object.Slot, run.Geo}
		if run.Object.Generation != 1 || run.Object.Slot < 1 || run.Object.Slot > 2 || run.Geo > 1 || seen[key] || run.Layer != run.Geo {
			t.Fatal("R74真实对象或GEOS不唯一", run)
		}
		seen[key] = true
		if run.Descriptor[0] != 0 || run.Descriptor[1] != 1 || run.Descriptor[2] != 0 || run.Descriptor[5] != 0 || run.Texture != (AssetKey{2}) || run.TextureID != 0 || !run.Image.Valid() || !run.Geometry.Valid() || !run.Bindings.Valid() || run.Packed != 0xffffffff {
			t.Fatal("R74层descriptor或真实资源不同", run)
		}
		matched := false
		for _, draw := range packet.Passes[0].Runs {
			if draw.Geometry != run.Geometry {
				continue
			}
			if draw.PushBytes != 96 || uint64(draw.PushOffset)+96 > uint64(len(packet.Passes[0].Push)) {
				t.Fatal("R74层push跨度不同")
			}
			push := packet.Passes[0].Push[draw.PushOffset : draw.PushOffset+96]
			if binary.LittleEndian.Uint32(push[44:]) != 31 || binary.LittleEndian.Uint32(push[64:]) != run.Geo || binary.LittleEndian.Uint32(push[20:]) != 256 || binary.LittleEndian.Uint32(push[68:]) != 0 {
				t.Fatal("R74父字意外改变层灯、雾、剔除或混合", run)
			}
			matched = true
		}
		if !matched {
			t.Fatal("R74缺实际GEOS push", run)
		}
	}
	for _, p := range appearances {
		if p.Object.Generation != 1 || p.Object.Slot < 1 || p.Object.Slot > 2 || p.Packed != 0xffffffff || p.AlphaRef != 256 || p.Blend != 0 || p.Unshaded > 1 {
			t.Fatal("R74层外观不同", p)
		}
	}
	return fact
}

func TestR74GameModelCoverageConsumers(t *testing.T) {
	o, _ := R74TestReadOracle(t)
	assets, objects, byID, times := R74TestSources(t, o)
	high := r74CompileAsset(t, r74HighParentWire(t, o.FlaggedSource, o.HighParentWord), 75, o.HighParentWord, o)
	scene := testScene(9)
	scene.Models, scene.Objects = append(assets, high), objects
	scene.Environment = R74TestEnvironment(o)
	scene.Textures[1].Levels[0].Pixels = R74TestTexture(t, o)
	r, resources := r13Open(t, scene)
	R29TestObserveUVBindings(r)
	if err := r.SetView(R74TestView(o, r.view.Revision+1)); err != nil {
		t.Fatal("R74相机未接纳", err)
	}
	for _, a := range scene.Models {
		gpu := r.scene.models[a.Key]
		if gpu == nil || len(gpu.geosets) != 2 || len(gpu.data.Materials) != 2 {
			t.Fatal("R74实际资源未登记", a.Key)
		}
		for i, geo := range gpu.geosets {
			body, ok := resources.geometry[geo.geometry]
			if !ok || !reflect.DeepEqual(body.indices, o.RegisteredIndices[:]) || len(body.vertices) != 3 || gpu.data.Materials[i].RenderMode != a.Definition.ExportGeometry().Materials[i].RenderMode {
				t.Fatal("R74实际登记WORD或父字不同", a.Key, i)
			}
		}
	}
	input := R37TestFrozenInput(t, r, byID, times, nil)
	if err := r.PrepareModelFrame(input); err != nil {
		t.Fatal("R74真实帧准备失败", err)
	}
	packet := r13Freeze(t, r)
	R74TestCheckPacket(t, r, packet, o)
	r30FinishFrame(r, packet)
}
