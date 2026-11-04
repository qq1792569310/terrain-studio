package render

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type R67FogControl struct {
	Name      string
	XY        [2]int
	Vertex    [4]byte
	Table     [4]byte
	Tolerance [4]byte
}

type R67FogExpected struct {
	SchemaVersion  int
	Policy         string
	Width          int
	Height         int
	SceneCount     int
	ImageCopyCount int
	CheckedPixels  int
	Sources        struct {
		Model, Unfogged, Ribbon, PRE2 string
	}
	Perspective  []R67FogControl
	Orthographic []R67FogControl
	Evidence     struct {
		Reprojection []struct {
			Name         string
			ViewQuadBits [4][3]string
		}
	}
}

// 预期正文由独立表提供，测试从不按实际packet或像素回填。
func R67TestReadExpected(t testing.TB) R67FogExpected {
	t.Helper()
	path := os.Getenv("TERRAIN_V3_R67_EXPECTED_PATH")
	want, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r67-native-fog-evaluation-20261030", "b", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), want) {
		t.Fatal("R67缺事前冻结的唯一独立表", err)
	}
	raw, err := os.ReadFile(path)
	var o R67FogExpected
	if err != nil || json.Unmarshal(raw, &o) != nil || o.SchemaVersion != 1 || o.Policy != "r67-native-fog-evaluation-independent-r0" || o.Width != 1024 || o.Height != 256 || o.SceneCount != 1 || o.ImageCopyCount != 3 || o.CheckedPixels != 20 || len(o.Perspective) != 9 || len(o.Orthographic) != 2 {
		t.Fatal("R67独立表的范围或结构不同", err)
	}
	if o.Sources.Model == "" || o.Sources.Unfogged == "" || o.Sources.Ribbon == "" || o.Sources.PRE2 == "" {
		t.Fatal("R67缺真实作者源")
	}
	return o
}

// 复用R5/R6/R7真实冷构造；地形旗在同一次R6编译前给出。
func R67TestScene(t *testing.T, o R67FogExpected) InitialScene {
	t.Helper()
	s := r5Scene(9, false)
	s.DocID = "R67-Fog-Evaluation"
	s.ModelState.DocID = s.DocID
	for y := 2; y <= 3; y++ {
		for x := 0; x <= 1; x++ {
			s.Terrain.Points[y*9+x][4] |= 0x20
		}
	}
	for y := 3; y <= 4; y++ {
		for x := 0; x <= 1; x++ {
			s.Terrain.Points[y*9+x][4] |= 0x40
		}
	}
	s = r6CompileFixture(t, s, r6FixtureOptions{size: 9, layers: 1})
	s = r7Attach(t, s, r7Texture(14, [4]byte{255, 255, 255, 255}), BlightOrdinary, false)
	for i := range s.Textures {
		switch s.Textures[i].Key {
		case AssetKey{1}:
			for j := 0; j < len(s.Textures[i].Levels[0].Pixels); j += 4 {
				copy(s.Textures[i].Levels[0].Pixels[j:j+4], []byte{0, 255, 0, 255})
			}
		case AssetKey{2}, AssetKey{70}, AssetKey{71}, AssetKey{100}, AssetKey{101}:
			for j := 0; j < len(s.Textures[i].Levels[0].Pixels); j += 4 {
				copy(s.Textures[i].Levels[0].Pixels[j:j+4], []byte{255, 255, 255, 255})
			}
		}
	}
	s.Shade.ShadowEnabled = true
	s.Shade.SavedPresent = true
	s.Shade.SavedSHD = make([]byte, 32*32)
	for y := 14; y <= 16; y++ {
		for x := 8; x <= 9; x++ {
			s.Shade.SavedSHD[y*32+x] = 1
		}
	}
	for row := 0; row < 2; row++ {
		for i := 1; i < 256; i++ {
			s.Shade.LUT[row][i] = [4]byte{255, 255, 255, 255}
		}
	}
	for i, source := range []string{o.Sources.Model, o.Sources.Unfogged} {
		a := r30Asset(t, r30Wire(t, source, 800), byte(180+i), true, false, false)
		s.Models = append(s.Models, a)
		s.Objects = append(s.Objects, Object{ID: ObjectID{uint32(i + 1), 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance()})
	}
	for i, source := range []string{o.Sources.Ribbon, o.Sources.PRE2} {
		info := R42VisibilitySource{ID: []string{"ribbon", "pre2"}[i], SourceBase64: []byte(source), Format: mdx.ClassicTextMDL, HasPRE2: i == 1}
		a := R42TestCompileAsset(t, info, mdx.RIBBVisibilityLegacy, byte(190+i), false)
		s.Models = append(s.Models, a)
		world := r67RibbonWorld(-139, 0, 16)
		if i == 1 {
			world = r67PRE2World()
		}
		s.Objects = append(s.Objects, Object{ID: ObjectID{uint32(i + 3), 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: world, Appearance: classicFixtureAppearance()})
	}
	s.Textures = append(s.Textures, R42TestTexture())
	s.Environment.Fog = EnvironmentFog{Mode: FogExp, Evaluation: FogEvaluationVertex, Color: [3]float32{1, 0, 0}, Density: .012}
	return s
}

func r67RibbonWorld(x, y, z float32) [16]float32 {
	w := identity()
	w[12], w[13], w[14] = x, z, y
	return w
}

func r67PRE2World() [16]float32 {
	return war3World([16]float32{0, 0, 1, 0, 1, 0, 0, 0, 400, 128, 0, 0, -198, 0, 16, 1})
}

// 以同一公开发布事件推进两个实际效果；只从真实node回调发布PRE2。
func R67TestNewFX(t *testing.T, r *Renderer, s InitialScene) *R42VisibilityRuntime {
	t.Helper()
	assets := []ModelAsset{s.Models[2], s.Models[3]}
	objects := []R42VisibilityObject{
		{ID: "ribbon", Slot: 3, ModelInstanceID: 101, World: s.Objects[2].World},
		{ID: "pre2", Slot: 4, ModelInstanceID: 102, World: s.Objects[3].World},
	}
	rt := R42TestNewRuntime(t, s.DocID, assets, objects)
	for step, tick := range []uint32{0, 250, 500} {
		rt.Worlds[101] = r67RibbonWorld(-421, -128, 16)
		if step == 2 {
			rt.Worlds[101] = s.Objects[2].World
		}
		for _, id := range rt.Order {
			rt.PoseSerial++
			status := r.Status()
			stamp := mdx.RibbonFrameStamp{DocID: rt.Doc, Revision: status.AppliedRevision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: status.DesiredSimulationRevision, SampleSerial: r.lastSampleSerial + 1, PosePublishSerial: rt.PoseSerial, CameraRevision: status.View.Revision}
			rt.NextStamp = stamp
			state := rt.States[id]
			quote, err := state.QuoteUpdate(1)
			if err != nil {
				t.Fatal(err)
			}
			candidate, err := state.BeginUpdate(stamp, quote, r16Budget())
			if err != nil {
				t.Fatal(err)
			}
			speed, paused := float32(1), false
			play := mdx.ModelPlaybackInput{Speed: &speed, Paused: &paused}
			// 目标PRE2帧仍为500；负向毫秒避免出生当次发生正步积分。
			if step == 2 && id == 102 {
				frame := int32(501)
				global := uint32(501)
				play.FrameMS = &frame
				play.GlobalElapsedMS = &global
			}
			if rt.Publications[id] == nil {
				sequence, frame, elapsed := int32(0), int32(0), uint32(0)
				play.Sequence, play.FrameMS, play.GlobalElapsedMS = &sequence, &frame, &elapsed
			}
			if err = candidate.SetPlayback(play); err != nil {
				candidate.Abort()
				t.Fatal(err)
			}
			increment := int32(0)
			if step != 0 {
				increment = 250
			}
			if step == 2 && id == 102 {
				increment = -1
			}
			if err = candidate.AdvanceAnimation(mdx.ModelAnimationInput{IncrementMS: &increment}); err != nil {
				candidate.Abort()
				t.Fatal(err)
			}
			clock := mdx.PRE2ClockStamp{DocID: stamp.DocID, Revision: stamp.Revision, TerrainOrder: stamp.TerrainOrder, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, StepSerial: rt.StepSerial, PosePublishSerial: stamp.PosePublishSerial, CameraRevision: stamp.CameraRevision}
			particles, err := rt.PRE2.BeginStep(clock)
			if err != nil {
				candidate.Abort()
				t.Fatal(err)
			}
			hooks := mdx.ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return tick, nil }}
			if rt.Assets[id].PRE2 != nil {
				hooks.PublishPRE2Node = func(node *mdx.ModelNodePublication) error {
					return particles.PublishModelNode(mdx.PRE2ModelKey{DocID: rt.Doc, ModelInstanceID: id, Generation: 1}, node)
				}
			}
			asset := rt.Assets[id]
			if err = candidate.Publish(mdx.ModelPoseInput{NodeDomain: asset.NodeDomain, VisibilityDomain: asset.VisibilityDomain, RibbonVisibilityDomain: asset.RibbonVisibilityDomain, InstanceWorld: war3World(rt.Worlds[id]), Camera: r.view.NativeCamera}, hooks); err != nil {
				candidate.Abort()
				t.Fatal(err)
			}
			next, publication, err := candidate.Freeze()
			if err != nil {
				t.Fatal(err)
			}
			rt.States[id], rt.Publications[id], rt.PRE2 = next, publication, particles
		}
		if step == 1 {
			R16TestGlobalStepDelta(t, rt.R16TestRuntime, .25)
		}
	}
	return rt
}

func R67TestInput(t testing.TB, rt *R42VisibilityRuntime, r *Renderer, phase WaterFrameInput) ModelFrameInput {
	t.Helper()
	in := R42TestInput(t, rt, r)
	in.Times = classicTestTime{global: in.GlobalElapsedMS}
	in.PosePublishSerial = rt.PoseSerial
	in.Water = &phase
	return in
}

// 对应真实packet、页和run；只旁录，不构造效果状态或替代GPU回读。
func R67TestInspectPacket(t testing.TB, r *Renderer, p rendering.SceneFramePacket, selector uint32) {
	t.Helper()
	if len(p.Passes) != 1 || len(p.Uploads) < 2 || len(p.Uploads[0].Source) != 672 || r67Selector(p) != math.Float32bits(float32(selector)) {
		t.Fatal("地表实际提交页或选择器不同")
	}
	lease, ok := p.Lease.(*modelPageLease)
	if !ok || lease.page == nil || !lease.page.uniform.Valid() {
		t.Fatal("缺真实模型页")
	}
	pageUpload := false
	for _, upload := range p.Uploads[1:] {
		if upload.Target.Resource == lease.page.uniform {
			pageUpload = len(upload.Source) == 672 && binary.LittleEndian.Uint32(upload.Source[668:]) == math.Float32bits(float32(selector))
		}
	}
	if !pageUpload {
		t.Fatal("模型实际binding0没有冻结相同选择器")
	}
	counts := map[string]int{}
	modelFlags := map[uint32]bool{}
	for _, run := range p.Passes[0].Runs {
		for key, ref := range r.target.pipelines {
			if run.Pipeline == ref && key.terrain {
				counts["terrain"]++
			}
			if run.Pipeline == ref && key.shade {
				counts["shade"]++
			}
		}
		if run.Pipeline == r.target.blightPipeline {
			counts["blight"]++
		}
		for _, ref := range r.target.waterPipelines {
			if run.Pipeline == ref {
				counts["water"]++
			}
		}
		for _, ref := range r.target.cliffPipelines {
			if run.Pipeline == ref {
				if run.PushBytes != 32 || binary.LittleEndian.Uint32(p.Passes[0].Push[run.PushOffset:])&2 == 0 {
					t.Fatal("cliff真实雾门缺失")
				}
				counts["cliff"]++
			}
		}
		for _, ref := range r.target.nativePipelines {
			if run.Pipeline == ref {
				flags := binary.LittleEndian.Uint32(p.Passes[0].Push[run.PushOffset+44:])
				modelFlags[flags&2] = true
				counts["model"]++
			}
		}
		for _, ref := range r.target.ribbonPipelines {
			if run.Pipeline == ref {
				if run.PushBytes != 32 || binary.LittleEndian.Uint32(p.Passes[0].Push[run.PushOffset+8:])&2 == 0 {
					t.Fatal("RIBB真实雾门缺失")
				}
				counts["ribbon"]++
			}
		}
		for _, ref := range r.target.pre2Pipelines {
			if run.Pipeline == ref {
				if run.PushBytes != 96 || binary.LittleEndian.Uint32(p.Passes[0].Push[run.PushOffset+68:])&2 == 0 {
					t.Fatal("PRE2真实雾门缺失")
				}
				counts["pre2"]++
			}
		}
	}
	for _, kind := range []string{"terrain", "shade", "blight", "water", "cliff", "model", "ribbon", "pre2"} {
		if counts[kind] == 0 {
			t.Fatal("真实packet缺对应家族", kind, counts)
		}
	}
	if !modelFlags[0] || !modelFlags[2] {
		t.Fatal("GEOS没有同时实际提交启雾和Unfogged", modelFlags)
	}
	f := r.modelFrame
	if f == nil || f.pre2 == nil || f.ribbon == nil || f.pre2.stats.LiveParticles != 1 {
		t.Fatal("真实FX快照或唯一出生缺失")
	}
	ribbon := f.ribbon.models[derivedModelKey{101, 1}]
	if ribbon == nil || len(ribbon.draws) != 1 || len(ribbon.draws[0].vertices) < 4 || len(ribbon.draws[0].indices) != 6 {
		t.Fatal("真实RIBB strip目录不同")
	}
	for i, want := range [4][3]float32{{-421, 16, -132}, {-421, 16, -124}, {-139, 16, -4}, {-139, 16, 4}} {
		if [3]float32(ribbon.draws[0].vertices[i].Position) != want || ribbon.draws[0].indices[i] != uint32(i) {
			t.Fatal("RIBB真实顶点或WORD不同", i)
		}
	}
	for _, d := range f.pre2.draws {
		if d.emitter.ModelInstanceID == 102 && !d.emitter.Retired && d.definition.Tail && !d.definition.Head && len(d.emitter.Live) == 1 && len(d.vertices) == 4 && len(d.indices) == 6 {
			g, ok := lease.page.pre2Geometry[d.hash]
			if !ok || !g.ref.Valid() || !r112DrawMatches(lease.page, d) {
				t.Fatal("真实Tail紧凑stream未绑定")
			}
			particle := d.emitter.Live[0].Particle
			if particle.Position != ([3]float32{}) || particle.Velocity != ([3]float32{0, 0, 1}) || particle.Age != 0 {
				t.Fatal("PRE2真实出生时的位置、速度或年龄不同", particle)
			}
			for i, word := range [6]uint32{0, 1, 2, 3, 2, 1} {
				if d.indices[i] != word {
					t.Fatal("PRE2真实WORD不同", i)
				}
			}
			if r.view.Width == 1024 && r.view.Height == 256 && r.view.Projection[11] != 0 {
				o := R67TestReadExpected(t)
				found := false
				for _, fact := range o.Evidence.Reprojection {
					if fact.Name != "pre2" {
						continue
					}
					found = true
					for i := range d.vertices {
						for j, value := range d.vertices[i].Position {
							want, err := strconv.ParseUint(fact.ViewQuadBits[i][j], 16, 32)
							if err != nil || math.Float32bits(value) != uint32(want) {
								t.Fatal("PRE2实际VIEW角点与事前位型不同", i, j, err)
							}
						}
					}
				}
				if !found {
					t.Fatal("独立表缺PRE2角点")
				}
			}
			return
		}
	}
	t.Fatal("真实Tail没有形成完整出生和几何")
}

func r67Selector(p rendering.SceneFramePacket) uint32 {
	return binary.LittleEndian.Uint32(p.Uploads[0].Source[668:672])
}

func TestR67FogEvaluation(t *testing.T) {
	_ = R67TestReadExpected(t)
	t.Run("projection_mode_uniform", func(t *testing.T) {
		r, _ := testRenderer(t, 9)
		first := testFrame(t, r)
		if len(first.Uploads[0].Source) != 672 || r67Selector(first) != math.Float32bits(0) {
			t.Fatal("旧零值没有保留顶点雾")
		}
		first.Lease.Release()
		for i, tc := range []struct {
			evaluation    FogEvaluation
			p11, selector float32
			mode          FogMode
		}{{FogEvaluationTable, 0, 2, FogLinear}, {FogEvaluationTable, -1, 1, FogExp}, {FogEvaluationTable, 3, 1, FogExp2}, {FogEvaluationVertex, -1, 0, FogNone}} {
			view := r.view
			view.Revision++
			view.Projection[11] = tc.p11
			if err := r.SetView(view); err != nil {
				t.Fatal(err)
			}
			e := r.scene.environment
			e.Revision++
			e.Fog = EnvironmentFog{Mode: tc.mode, Evaluation: tc.evaluation, Color: [3]float32{.25, .5, .75}, Start: math.Float32frombits(0x80000000), End: 10, Density: .125}
			if err := r.SetEnvironment(e); err != nil {
				t.Fatal(err)
			}
			p := testFrame(t, r)
			b := p.Uploads[0].Source
			for at, want := range map[int]uint32{636: math.Float32bits(float32(tc.mode)), 640: math.Float32bits(.25), 644: math.Float32bits(.5), 648: math.Float32bits(.75), 652: 0, 656: 0x80000000, 660: math.Float32bits(10), 664: math.Float32bits(.125), 668: math.Float32bits(tc.selector)} {
				if binary.LittleEndian.Uint32(b[at:]) != want {
					t.Fatal("环境正文位型不同", i, at)
				}
			}
			p.Lease.Release()
		}
		bad := r.scene.environment
		bad.Revision++
		bad.Fog.Evaluation = 2
		if err := r.SetEnvironment(bad); !errors.Is(err, ErrInvalidInput) || r.scene.environment.Revision != bad.Revision-1 {
			t.Fatal("非法求值被部分接纳", err)
		}
	})
	t.Run("draw_gates", func(t *testing.T) {
		s := testScene(9)
		base := classicFixtureSource(48, 1, 0, false, false)
		for i, body := range []string{base, strings.Replace(base, "static TextureID 0", "Unfogged, static TextureID 0", 1)} {
			a := classicFixtureAsset(AssetKey{byte(3 + i)}, AssetKey{2}, 48, 1, 0, false)
			a.Definition = classicDefinition(body)
			if i == 0 {
				s.Models[0] = a
			} else {
				s.Models = append(s.Models, a)
			}
			if i == 1 {
				obj := s.Objects[0]
				obj.ID.Slot = 2
				obj.Asset = a.Key
				obj.ModelSourceKey = a.SourceKey
				s.Objects = append(s.Objects, obj)
			}
		}
		r, _ := r6Open(t, s)
		p := testFrame(t, r)
		seen := map[uint32]bool{}
		for _, run := range p.Passes[0].Runs {
			for key, ref := range r.target.nativePipelines {
				if run.Pipeline == ref {
					flags := binary.LittleEndian.Uint32(p.Passes[0].Push[run.PushOffset+44:])
					if flags != key.flags {
						t.Fatal("GEOS实际push与pipeline不同")
					}
					seen[flags] = true
				}
			}
		}
		if !seen[31] || !seen[29] {
			t.Fatal("真实GEOS未生成启雾和Unfogged两种门", seen)
		}
		p.Lease.Release()
		e := r.scene.environment
		e.Revision++
		e.LightingEnabled = false
		e.Fog = EnvironmentFog{Mode: FogExp, Evaluation: FogEvaluationTable, Density: .012}
		if err := r.SetEnvironment(e); err != nil {
			t.Fatal(err)
		}
		withoutLight := testFrame(t, r)
		unlitFlags := map[uint32]bool{}
		for _, run := range withoutLight.Passes[0].Runs {
			for _, ref := range r.target.nativePipelines {
				if run.Pipeline == ref {
					flags := binary.LittleEndian.Uint32(withoutLight.Passes[0].Push[run.PushOffset+44:])
					unlitFlags[flags] = true
				}
			}
		}
		if !unlitFlags[30] || !unlitFlags[28] || r67Selector(withoutLight) != math.Float32bits(2) {
			t.Fatal("关闭光照改变了真实逐draw雾门", unlitFlags)
		}
		withoutLight.Lease.Release()
		cs := r6Scene(t, r6FixtureOptions{size: 9, layers: 1})
		cr, _ := r6Open(t, cs)
		cp := r6Packet(t, cr)
		cliff := false
		for _, run := range cp.Passes[0].Runs {
			if run.PushBytes == 32 && binary.LittleEndian.Uint32(cp.Passes[0].Push[run.PushOffset:])&2 != 0 {
				cliff = true
			}
		}
		if !cliff {
			t.Fatal("真实cliff run缺雾门")
		}
		cp.Lease.Release()
		o := R67TestReadExpected(t)
		scene := R67TestScene(t, o)
		fr, _ := r6Open(t, scene)
		rt := R67TestNewFX(t, fr, scene)
		if err := fr.PrepareModelFrame(R67TestInput(t, rt, fr, scene.Water.Phase)); err != nil {
			t.Fatal(err)
		}
		fp := r13Freeze(t, fr)
		R67TestInspectPacket(t, fr, fp, 0)
		fp.Lease.Release()
	})
	t.Run("frozen_old_flight", func(t *testing.T) {
		r, _ := testRenderer(t, 9)
		old := testFrame(t, r)
		oldBytes := append([]byte(nil), old.Uploads[0].Source...)
		oldPage := r.modelPages[0]
		e := r.scene.environment
		e.Revision++
		e.Fog = EnvironmentFog{Mode: FogExp, Evaluation: FogEvaluationTable, Density: .012, Color: [3]float32{1, 0, 0}}
		if err := r.SetEnvironment(e); err != nil {
			t.Fatal(err)
		}
		fresh := testFrame(t, r)
		if r67Selector(old) != 0 || r67Selector(fresh) != math.Float32bits(2) || !bytes.Equal(oldBytes, old.Uploads[0].Source) || oldPage.uniform == r.modelPages[1].uniform {
			t.Fatal("旧页被新环境覆盖")
		}
		completeTestFrame(r, fresh)
		presentTestFrame(r, fresh)
		latest := r.Status().LastPresented
		completeTestFrame(r, old)
		presentTestFrame(r, old)
		if got := r.Status().LastPresented; latest == nil || got == nil || *got != *latest {
			t.Fatal("迟到旧环境倒退最新票据")
		}
		old.Lease.Release()
		fresh.Lease.Release()
	})
}

// 实际packet冻结入口供唯一GPU测试使用。
func R67TestFreeze(t testing.TB, r *Renderer, rt *R42VisibilityRuntime, phase WaterFrameInput, width, height int32) rendering.SceneFramePacket {
	t.Helper()
	if err := r.PrepareModelFrame(R67TestInput(t, rt, r, phase)); err != nil {
		t.Fatal("R67真实联合样本", err)
	}
	packets, err := r.CaptureSceneFrame(engine.RenderFrame{Width: width, Height: height})
	if err != nil || len(packets) != 1 {
		t.Fatal("R67真实packet冻结", err, len(packets))
	}
	return packets[0]
}
