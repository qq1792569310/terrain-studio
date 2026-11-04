package render

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/texture"
	"terrainstudiokaijuv3/internal/war3/weather"
)

type R71WeatherControl struct {
	Case string
	XY   [2]int
	RGBA [4]byte
}
type R71WeatherOracle struct {
	SchemaVersion   int
	Policy, Version string
	Source          struct {
		WeatherSlkText, ModelSource string
		Textures                    []struct{ Path, TGABase64 string }
		RegionRain, RegionSnow      [4]float32
		HeightEdit                  struct {
			PointID             uint32
			BeforeRaw, AfterRaw uint16
		}
	}
	View struct {
		Width, Height          uint32
		View, Projection       [16]float32
		Eye, Target, Direction [3]float32
		Fog                    EnvironmentFog
	}
	Rain, Snow struct {
		Particle struct {
			Position, Velocity [3]float32
			Age                float32
			Slot               uint32
		}
		Geometry struct {
			HeadView, TailView [4][3]float32
			HeadUV, TailUV     [4][2]float32
		}
	}
	Capture []struct {
		Case     string
		Controls []R71WeatherControl
	}
	Tolerance                                 [4]byte
	SceneCount, ImageCopyCount, CheckedPixels int
	NativePixelGold                           bool
}

func R71TestReadOracle(t testing.TB) R71WeatherOracle {
	t.Helper()
	path := os.Getenv("TERRAIN_V3_R71_EXPECTED_PATH")
	want, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r71-native-weather-20261030", "b", "gpu-expected-r1.json"))
	if err != nil || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), want) {
		t.Fatal("R71缺唯一事前表", err)
	}
	body, err := os.ReadFile(path)
	var o R71WeatherOracle
	if err != nil || json.Unmarshal(body, &o) != nil || o.SchemaVersion != 1 || o.Policy != "r71-native-weather-independent-r0" || o.Version != "0.17.45" || o.SceneCount != 2 || o.ImageCopyCount != 3 || o.CheckedPixels != 13 || o.NativePixelGold || len(o.Capture) != 3 || len(o.Source.Textures) != 3 {
		t.Fatal("R71独立表无效", err)
	}
	return o
}

func R71TestScene(t testing.TB, o R71WeatherOracle) InitialScene {
	t.Helper()
	scene := testScene(9)
	scene.DocID = "R71真实作者文档"
	scene.ModelState.DocID = scene.DocID
	for i := range scene.Terrain.Points {
		binary.LittleEndian.PutUint16(scene.Terrain.Points[i][2:4], 8192)
	}
	green := AssetKey{91}
	scene.Textures = append(scene.Textures, TextureAsset{Key: green, ModelSampler: true, NativeSamplerFlags: 2, Levels: r71Levels(t, o.Source.Textures[2].Path, o.Source.Textures[2].TGABase64)})
	definition, err := mdx.CompileClassic([]byte(o.Source.ModelSource), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	scene.Models = []ModelAsset{{Key: AssetKey{3}, SourceKey: LogicalSourceKey{3}, Definition: definition, Textures: []ModelTextureBinding{{TextureID: 0, Texture: green, NativeSamplerFlags: 2, SourceKey: LogicalSourceKey{91}}}}}
	scene.Environment.Fog = o.View.Fog
	return scene
}
func R71TestView(o R71WeatherOracle) ViewState {
	return ViewState{Revision: 2, Width: o.View.Width, Height: o.View.Height, Clear: [4]float32{0, 0, 0, 1}, View: o.View.View, Projection: o.View.Projection, NativeCamera: mdx.ClassicCamera{Present: true, Eye: o.View.Eye, Target: o.View.Target, Direction: o.View.Direction}}
}

// 源TGA经正式解码后按现有整数生成规则补全；不从预期像素赋给运行纹理。
func r71Levels(t testing.TB, name, encoded string) []rendering.TextureMipRGBA {
	t.Helper()
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	image, err := texture.Decode(name, raw)
	if err != nil {
		t.Fatal(err)
	}
	levels := []rendering.TextureMipRGBA{{Width: uint32(image.Width), Height: uint32(image.Height), Pixels: append([]byte(nil), image.Pix...)}}
	for levels[len(levels)-1].Width > 1 || levels[len(levels)-1].Height > 1 {
		src := levels[0]
		w, h := max(uint32(1), levels[len(levels)-1].Width/2), max(uint32(1), levels[len(levels)-1].Height/2)
		rx, ry := src.Width/w, src.Height/h
		pixels := make([]byte, w*h*4)
		for y := uint32(0); y < h; y++ {
			for x := uint32(0); x < w; x++ {
				var alpha uint32
				var weighted [3]uint32
				for by := uint32(0); by < ry; by++ {
					for bx := uint32(0); bx < rx; bx++ {
						at := ((y*ry+by)*src.Width + x*rx + bx) * 4
						a := uint32(src.Pixels[at+3])
						alpha += a
						for c := 0; c < 3; c++ {
							weighted[c] += a * uint32(src.Pixels[at+uint32(c)])
						}
					}
				}
				at := (y*w + x) * 4
				for c := 0; c < 3; c++ {
					if alpha != 0 {
						pixels[at+uint32(c)] = byte(weighted[c] / alpha)
					}
				}
				pixels[at+3] = byte(alpha / (rx * ry))
			}
		}
		levels = append(levels, rendering.TextureMipRGBA{Width: w, Height: h, Pixels: pixels})
	}
	return levels
}

type r71Height struct {
	state *cliff.State
	width uint32
}

func (h r71Height) HeightAt(u, v uint32) (float32, error) {
	p, err := h.state.Point(cliff.PointID(u + v*h.width))
	return p.Position[2], err
}

type R71WeatherFixture struct {
	System   *weather.System
	Handles  [2]weather.RegionHandle
	Order    uint64
	Bindings []WeatherTextureBinding
}

func r71Stamp(r *Renderer, sample, order uint64) weather.Stamp {
	return weather.Stamp{DocID: r.scene.docID, Revision: r.scene.revision, TerrainOrder: r.scene.terrainBoundary.order, Generation: 1, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: sample, InputOrder: order}
}

func R71TestBuildWeather(t testing.TB, r *Renderer, o R71WeatherOracle) *R71WeatherFixture {
	t.Helper()
	table, err := slk.Parse([]byte(o.Source.WeatherSlkText))
	if err != nil {
		t.Fatal(err)
	}
	fix := &R71WeatherFixture{}
	fix.System, err = weather.New(weather.Scope{Stamp: r71Stamp(r, 0, 0), Bounds: weather.RectNative{-512, -512, 512, 512}, NativeOrigin: [2]float32{-512, -512}, MaxU: 8, MaxV: 8, Heights: r71Height{r.TerrainState(), 9}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"RA71", "SN71"} {
		definition, e := gamedata.ParseWeatherDefinition(table.Row(id))
		if e != nil {
			t.Fatal(e)
		}
		profile, e := weather.Compile(uint64(i+1), *definition)
		if e != nil {
			t.Fatal(e)
		}
		rect := weather.RectNative(o.Source.RegionRain)
		if i == 1 {
			rect = weather.RectNative(o.Source.RegionSnow)
		}
		effect := weather.EffectID{}
		copy(effect[:], id)
		needs, e := fix.System.DescribeAdd(rect, effect)
		if e != nil || len(needs) != 1 {
			t.Fatal("真实新增格", needs, e)
		}
		levels := r71Levels(t, o.Source.Textures[i].Path, o.Source.Textures[i].TGABase64)
		binding := WeatherTextureBinding{ProfileID: uint64(i + 1), Profile: profile, Texture: TextureAsset{Key: AssetKey{byte(101 + i)}, Levels: levels}, Source: LogicalSourceKey{byte(101 + i)}, HasMips: true}
		fix.Bindings = append(fix.Bindings, binding)
		commit, abort, e := r.PrepareWeatherBindings([]WeatherTextureBinding{binding})
		if e != nil {
			t.Fatal(e)
		}
		fix.Order++
		result, e := fix.System.ApplyCall(r71Stamp(r, 0, fix.Order), weather.NativeCall{Kind: weather.Add, Rect: rect, Effect: effect}, []weather.CreationBinding{{Need: needs[0], Profile: profile, PrivateSeed: uint32(i)}})
		if e != nil {
			abort()
			t.Fatal(e)
		}
		commit(result.Created, result.Retired)
		fix.Handles[i] = result.Handle
	}
	fix.Order++
	if _, err = fix.System.Host(r71Stamp(r, 0, fix.Order), weather.HostInput{ManagerGate: true, Presented: []weather.GridID{0, 1}, EmissionQuality: 1}); err != nil {
		t.Fatal(err)
	}
	for _, handle := range fix.Handles {
		fix.Order++
		if _, err = fix.System.ApplyCall(r71Stamp(r, 0, fix.Order), weather.NativeCall{Kind: weather.Enable, Handle: handle, Enabled: true}, nil); err != nil {
			t.Fatal(err)
		}
	}
	dt := float32(.125)
	fix.Order++
	if _, err = fix.System.Host(r71Stamp(r, 0, fix.Order), weather.HostInput{ManagerGate: true, Presented: []weather.GridID{0, 1}, EmissionQuality: 1, Step: &dt}); err != nil {
		t.Fatal(err)
	}
	return fix
}
func R71TestPrepare(t testing.TB, r *Renderer, fix *R71WeatherFixture) {
	t.Helper()
	status := r.Status()
	sample := status.ReadySampleSerial + 1
	stamp := r71Stamp(r, sample, fix.Order)
	if err := r.PrepareModelFrame(ModelFrameInput{DocID: stamp.DocID, SimulationRevision: stamp.SimulationRevision, SampleSerial: sample, Times: classicTestTime{}, Weather: fix.System.Freeze(stamp)}); err != nil {
		t.Fatal(err)
	}
}
func R71TestRemoveRain(t testing.TB, r *Renderer, fix *R71WeatherFixture) {
	t.Helper()
	commit, abort, e := r.PrepareWeatherBindings(nil)
	if e != nil {
		t.Fatal(e)
	}
	fix.Order++
	result, e := fix.System.ApplyCall(r71Stamp(r, 0, fix.Order), weather.NativeCall{Kind: weather.Remove, Handle: fix.Handles[0]}, nil)
	if e != nil {
		abort()
		t.Fatal(e)
	}
	commit(result.Created, result.Retired)
}
func R71TestRestoreBindings(t testing.TB, r *Renderer, fix *R71WeatherFixture) {
	t.Helper()
	refs := fix.System.EmitterRefs()
	used := make(map[uint64]bool)
	for _, ref := range refs {
		used[ref.ProfileID] = true
	}
	var bindings []WeatherTextureBinding
	for _, binding := range fix.Bindings {
		if used[binding.ProfileID] {
			bindings = append(bindings, binding)
		}
	}
	commit, _, err := r.PrepareWeatherBindings(bindings)
	if err != nil {
		t.Fatal(err)
	}
	commit(refs, nil)
}

// 新9×9夹具借现W3E头／archive与公开editdoc作者事务，不改原R11种子。
func R71TestOpenAuthor(t *testing.T, docID string) *editdoc.Document {
	t.Helper()
	raw := r11TerrainBytes(t, 1, nil)
	header := len(raw) - 7*17*17
	raw = append([]byte(nil), raw[:header]...)
	binary.LittleEndian.PutUint32(raw[header-16:], 9)
	binary.LittleEndian.PutUint32(raw[header-12:], 9)
	binary.LittleEndian.PutUint32(raw[header-8:], math.Float32bits(-512))
	binary.LittleEndian.PutUint32(raw[header-4:], math.Float32bits(-512))
	for i := 0; i < 81; i++ {
		var p [7]byte
		binary.LittleEndian.PutUint16(p[:2], 8192)
		binary.LittleEndian.PutUint16(p[2:4], 8192)
		p[6] = 2
		raw = append(raw, p[:]...)
	}
	base, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r71-native-weather-20261030", "b"))
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(base, "author-")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "fixture.w3x")
	archive, err := mpq.Create(path, 4096)
	if err != nil {
		t.Fatal(err)
	}
	if err = archive.Upsert("war3map.w3e", raw); err != nil {
		t.Fatal(err)
	}
	wpm := make([]byte, 16+32*32)
	copy(wpm, "MP3W")
	binary.LittleEndian.PutUint32(wpm[8:], 32)
	binary.LittleEndian.PutUint32(wpm[12:], 32)
	if err = archive.Upsert("war3map.wpm", wpm); err != nil {
		t.Fatal(err)
	}
	if err = archive.Close(); err != nil {
		t.Fatal(err)
	}
	// 与R11夹具相同，在真实作者提交前借用完整View核对净点；本夹具只开放目标高度点。
	policy := func(intent editdoc.TerrainIntent) error {
		if intent.View == nil {
			return errors.New("R71地形能力缺少调用期视图")
		}
		info, e := intent.View.Info()
		if e != nil {
			return e
		}
		if info.DocID != docID || info.Width != 9 || info.Height != 9 {
			return errors.New("R71地形能力与当前9×9文档不同")
		}
		for _, point := range intent.Points {
			before, after, e := intent.View.Point(point.X, point.Y)
			if e != nil {
				return e
			}
			heightOnly := point.Before
			heightOnly[0], heightOnly[1] = point.After[0], point.After[1]
			if point.X != 2 || point.Y != 2 || before != point.Before || after != point.After || heightOnly != point.After {
				return errors.New("R71地形能力只接受同视图目标点的纯高度变更")
			}
		}
		return nil
	}
	doc, err := editdoc.Open(path, editdoc.OpenOptions{DocumentID: docID, WorkDir: dir, TerrainPolicy: policy})
	if err != nil {
		t.Fatal(err)
	}
	rules := editdoc.PathingRules{DocID: docID, Revision: 1, ID: "R71平面寻路", Bounds: [4][2]float32{{-512, -512}, {512, -512}, {-512, 512}, {512, 512}}, Ground: []editdoc.GroundPathingRule{{ID: [4]byte{'L', 'd', 'r', 't'}, Buildable: 1, Walkable: 1, Flyable: 1}}, Water: editdoc.WaterPathingRule{Present: true}}
	if err = doc.BindPathingRules(rules); err != nil {
		t.Fatal(err)
	}
	return doc
}
func R71TestApplyAuthor(t testing.TB, r *Renderer, fix *R71WeatherFixture, change editdoc.ChangeSet) {
	t.Helper()
	delta := ChangeSet{DocID: change.DocID, BaseRevision: change.BaseRevision, Revision: change.Revision}
	for _, p := range change.Points {
		delta.Terrain = append(delta.Terrain, TerrainPointChange{Index: uint32(p.Y*9 + p.X), Before: p.Before, After: p.After})
	}
	for _, chunk := range change.DirtyChunks {
		var mask DirtyMask
		for _, pair := range []struct {
			a editdoc.DirtyMask
			b DirtyMask
		}{{editdoc.DirtyGeometry, DirtyGeometry | DirtyNormals | DirtyShadeReceiver}, {editdoc.DirtyGroundMaterial, DirtyGroundMaterial}, {editdoc.DirtyCliff, DirtyCliff}, {editdoc.DirtyWater, DirtyWater}, {editdoc.DirtyBounds, DirtyBounds}, {editdoc.DirtyGroundedObjects, DirtyGroundedObjects}, {editdoc.DirtyShoreline, DirtyShoreline}} {
			if chunk.Mask&pair.a != 0 {
				mask |= pair.b
			}
		}
		if mask != 0 {
			delta.Dirty = append(delta.Dirty, DirtyChunk{X: uint32(chunk.X), Y: uint32(chunk.Y), Mask: mask})
		}
	}
	delta.TerrainChanges = actualTerrainKind(delta.Terrain)
	if err := r.Apply(delta); err != nil {
		t.Fatal(err)
	}
	fix.Order++
	ids := make([]uint32, len(delta.Terrain))
	for i, p := range delta.Terrain {
		ids[i] = p.Index
	}
	if _, err := fix.System.RebaseTerrain(r71Stamp(r, 0, fix.Order), r71Height{r.TerrainState(), 9}, ids); err != nil {
		t.Fatal(err)
	}
}

func TestR71WeatherRendererConsumers(t *testing.T) {
	o := R71TestReadOracle(t)
	for _, name := range []string{"resources_material_and_stage", "paired_view_quad_and_order", "height_old_flight_and_warm_recovery"} {
		t.Run(name, func(t *testing.T) {
			scene := R71TestScene(t, o)
			resources := newFakeResources()
			r := newRenderer(resources, 1171)
			r.camera = resources.ref()
			if err := r.SetView(R71TestView(o)); err != nil {
				t.Fatal(err)
			}
			if err := r.Open(scene); err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			fix := R71TestBuildWeather(t, r, o)
			defer fix.System.Close()
			R71TestPrepare(t, r, fix)
			packet, err := r.CaptureSceneFrame(engine.RenderFrame{Width: 512, Height: 512})
			if err != nil || len(packet) != 1 {
				t.Fatal("实际天气包", err)
			}
			old := packet[0]
			defer old.Lease.Release()
			if r.modelFrame.weather == nil || len(r.modelFrame.weather.draws) != 2 || r.modelFrame.weather.stats.LiveParticles != 2 || r.modelFrame.weather.stats.Heads != 2 || r.modelFrame.weather.stats.Tails != 2 || r.modelFrame.weather.stats.Vertices != 16 || r.modelFrame.weather.stats.Indices != 24 || r.modelFrame.weather.hash == (AssetKey{}) {
				t.Fatal("实际天气几何或摘要不同")
			}
			if len(old.Passes) != 1 || len(old.Passes[0].Runs) < 2 || old.Passes[0].Runs[len(old.Passes[0].Runs)-2].IndexCount != 12 || old.Passes[0].Runs[len(old.Passes[0].Runs)-1].IndexCount != 12 {
				t.Fatal("原天气阶段顺序或索引不同")
			}
			for _, run := range old.Passes[0].Runs[len(old.Passes[0].Runs)-2:] {
				push := old.Passes[0].Push[run.PushOffset : run.PushOffset+run.PushBytes]
				if run.PushBytes != 112 || binary.LittleEndian.Uint32(push[72:]) != 0 {
					t.Fatal("天气未保共享112B布局与零局部灯门")
				}
				for _, b := range push[96:112] {
					if b != 0 {
						t.Fatal("天气不应继承模型局部灯槽")
					}
				}
			}
			for i, expected := range [][2][4][3]float32{{o.Rain.Geometry.HeadView, o.Rain.Geometry.TailView}, {o.Snow.Geometry.HeadView, o.Snow.Geometry.TailView}} {
				draw := r.modelFrame.weather.draws[i]
				for q := 0; q < 2; q++ {
					for v := 0; v < 4; v++ {
						if [3]float32(draw.vertices[q*4+v].Position) != expected[q][v] {
							t.Fatal("真实VIEW四角不同", i, q, v, draw.vertices[q*4+v].Position, expected[q][v])
						}
					}
				}
			}
			switch name {
			case "resources_material_and_stage":
				for filter := uint32(0); filter < 6; filter++ {
					for _, flags := range []uint32{20, 22} {
						if _, e := r.weatherPipeline(flags, filter); e != nil {
							t.Fatal(e)
						}
					}
				}
				for _, draw := range r.modelFrame.weather.draws {
					if draw.flags&1 != 0 || draw.flags&8 != 0 || draw.flags&4 == 0 {
						t.Fatal("天气独立状态", draw.flags)
					}
				}
				for id, p := range r.scene.weather.profiles {
					levels, sampler, e := modelTextureOptions(p.binding.Texture)
					if e != nil || !sampler.RepeatU || !sampler.RepeatV || sampler.MipmapLinear || len(levels) == 0 || p.binding.Texture.NativeSamplerFlags != 14 {
						t.Fatal("真实天气采样", id, e, sampler)
					}
				}
				shared := weather.NativeCall{Kind: weather.Add, Rect: weather.RectNative(o.Source.RegionRain), Effect: weather.EffectID{'R', 'A', '7', '1'}}
				needs, e := fix.System.DescribeAdd(shared.Rect, shared.Effect)
				if e != nil || len(needs) != 0 {
					t.Fatal("共享不应新增种子", needs, e)
				}
				commit, abort, e := r.PrepareWeatherBindings(nil)
				if e != nil {
					t.Fatal(e)
				}
				fix.Order++
				added, e := fix.System.ApplyCall(r71Stamp(r, 0, fix.Order), shared, nil)
				if e != nil {
					abort()
					t.Fatal(e)
				}
				commit(added.Created, added.Retired)
				if len(added.Created) != 0 || len(r.scene.weather.emitters) != 2 {
					t.Fatal("共享错误登记资源")
				}
				commit, abort, e = r.PrepareWeatherBindings(nil)
				if e != nil {
					t.Fatal(e)
				}
				fix.Order++
				removed, e := fix.System.ApplyCall(r71Stamp(r, 0, fix.Order), weather.NativeCall{Kind: weather.Remove, Handle: added.Handle}, nil)
				if e != nil {
					abort()
					t.Fatal(e)
				}
				commit(removed.Created, removed.Retired)
				if len(removed.Retired) != 0 || len(r.scene.weather.emitters) != 2 {
					t.Fatal("共享引用错误退休")
				}
			case "paired_view_quad_and_order":
				snapshot := fix.System.Freeze(r71Stamp(r, r.lastSampleSerial, fix.Order))
				for i, want := range []struct {
					p, v [3]float32
					age  float32
					slot uint32
				}{{o.Rain.Particle.Position, o.Rain.Particle.Velocity, o.Rain.Particle.Age, o.Rain.Particle.Slot}, {o.Snow.Particle.Position, o.Snow.Particle.Velocity, o.Snow.Particle.Age, o.Snow.Particle.Slot}} {
					live := snapshot.Emitter(i).Live(0)
					if live.Slot != want.slot || live.Particle.Position != want.p || live.Particle.Velocity != want.v || math.Float32bits(live.Particle.Age) != math.Float32bits(want.age) {
						t.Fatal("真实出生/运动不同", i, live, want)
					}
				}
				fix.Order++
				if _, e := fix.System.ApplyCall(r71Stamp(r, 0, fix.Order), weather.NativeCall{Kind: weather.Enable, Handle: fix.Handles[0], Enabled: false}, nil); e != nil {
					t.Fatal(e)
				}
				R71TestPrepare(t, r, fix)
				if len(r.modelFrame.weather.draws) != 2 {
					t.Fatal("单个Disable错误隐藏oldAlive")
				}
				fix.Order++
				if _, e := fix.System.Host(r71Stamp(r, 0, fix.Order), weather.HostInput{ManagerGate: false, Presented: []weather.GridID{0, 1}, EmissionQuality: 1}); e != nil {
					t.Fatal(e)
				}
				R71TestPrepare(t, r, fix)
				if len(r.modelFrame.weather.draws) != 0 || fix.System.Info().AliveCount != 2 {
					t.Fatal("管理器门错误绘制或改变oldAlive")
				}
			case "height_old_flight_and_warm_recovery":
				doc := R71TestOpenAuthor(t, scene.DocID)
				defer doc.Close()
				before := fix.System.Freeze(r71Stamp(r, r.lastSampleSerial, fix.Order))
				change, e := doc.Apply(editdoc.Meta{CommandID: "R71高度", ExpectedRevision: 1}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{2, 2, 2, 2}, DeltaRaw: 100}}})
				if e != nil || len(change.Points) != 1 {
					t.Fatal("真实作者高度", e)
				}
				R71TestApplyAuthor(t, r, fix, change)
				undo, e := doc.Undo(editdoc.Meta{CommandID: "R71撤销", ExpectedRevision: 2})
				if e != nil {
					t.Fatal(e)
				}
				R71TestApplyAuthor(t, r, fix, undo)
				redo, e := doc.Redo(editdoc.Meta{CommandID: "R71重做", ExpectedRevision: 3})
				if e != nil {
					t.Fatal(e)
				}
				R71TestApplyAuthor(t, r, fix, redo)
				R71TestPrepare(t, r, fix)
				after := fix.System.Freeze(r71Stamp(r, r.lastSampleSerial, fix.Order))
				if !reflect.DeepEqual(before.Emitter(0).Live(0), after.Emitter(0).Live(0)) {
					t.Fatal("高度重基错误移动world旧粒子")
				}
				// 已交seed0第7至12词独立推导：第二出生使用新均高257，同步走16高度单位。
				dt := float32(.125)
				fix.Order++
				if _, e = fix.System.Host(r71Stamp(r, 0, fix.Order), weather.HostInput{ManagerGate: true, Presented: []weather.GridID{0, 1}, EmissionQuality: 1, Step: &dt}); e != nil {
					t.Fatal(e)
				}
				born := fix.System.Freeze(r71Stamp(r, 0, fix.Order)).Emitter(0).Live(1)
				wantP := [3]uint32{0xc3fbbd8a, 0xc3bcfa53, 0x43710000}
				if born.Slot != 34 || math.Float32bits(born.Particle.Age) != 0x3e1c3a62 {
					t.Fatal("重基后真实新生年龄/槽不同", born)
				}
				for axis, v := range born.Particle.Position {
					if math.Float32bits(v) != wantP[axis] {
						t.Fatal("重基后真实新生位置不同", born)
					}
				}
				R71TestPrepare(t, r, fix)
				oldHash := r.progress[old.Identity.Token].receipt.WeatherSampleHash
				R71TestRemoveRain(t, r, fix)
				if r.progress[old.Identity.Token].receipt.WeatherSampleHash != oldHash || oldHash == (AssetKey{}) {
					t.Fatal("退休重标旧flight")
				}
				clone := fix.System.Clone()
				defer clone.Close()
				if clone.Info().AliveCount != 2 {
					t.Fatal("暖态丢失存活粒子")
				}
			}
		})
	}
}
