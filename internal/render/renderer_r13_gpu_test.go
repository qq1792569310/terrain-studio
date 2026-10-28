//go:build windows

package render_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r13GPUOracle struct {
	Schema, Width, Height                                             int
	NativeReferenceSHA256                                             string
	TerrainFixture, TerrainFixtureSHA256, MapPath, MapSHA256, GameDir string
	BirthsPerNormalEmitter                                            int
	ShorePublishCount                                                 int
	ShorePublishDelta                                                 float32
	Assets                                                            []struct {
		File, SHA256       string
		Filter             uint32
		Unshaded, Unfogged bool
		Alpha              uint8
		World              [3]float32
		TextureRGBA        [4]byte
		ModelInstanceID    uint64
		ZeroSegmentPair    bool
	}
	Controls []struct {
		X, Y                     int
		Before, After, Tolerance [4]byte
		Primitive                string
		EdgeDistance             float64
	}
}

func r13GPURead(t *testing.T) (r13GPUOracle, string, string) {
	t.Helper()
	var o r13GPUOracle
	dir, want := os.Getenv("TERRAIN_V3_R13_PRE2_FIXTURE_DIR"), os.Getenv("TERRAIN_V3_R13_PRE2_ORACLE_SHA256")
	_, file, _, ok := runtime.Caller(0)
	if !ok || !filepath.IsAbs(dir) || len(want) != 64 {
		t.Fatal("R13 GPU缺根事前冻结独立输入")
	}
	project := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	root, err := filepath.EvalSymlinks(filepath.Join(project, "bin", "0.14.0"))
	if err != nil {
		t.Fatal(err)
	}
	path, err := filepath.EvalSymlinks(filepath.Join(dir, "r13-pre2-oracle-r0.json"))
	if err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R13输入不在本项目bin/0.14.0")
	}
	b, err := os.ReadFile(path)
	if err != nil || len(b) > 1<<20 || fmt.Sprintf("%x", sha256.Sum256(b)) != want {
		t.Fatal("R13独立oracle身份不符", err)
	}
	if err = json.Unmarshal(b, &o); err != nil {
		t.Fatal(err)
	}
	if o.Schema != 1 || o.Width != 256 || o.Height != 256 || o.NativeReferenceSHA256 != "f99364090140cf32a648c931a9fbb53ef8e92f17be3a43007090977cadb009d8" || len(o.Assets) != 7 || len(o.Controls) != 9 || o.BirthsPerNormalEmitter != 4 || o.ShorePublishCount != 16 || o.ShorePublishDelta != .25 {
		t.Fatal("R13独立输入schema/控件/原窗参考不符")
	}
	for _, f := range []struct{ path, sha string }{{o.TerrainFixture, o.TerrainFixtureSHA256}, {o.MapPath, o.MapSHA256}} {
		b, err = os.ReadFile(f.path)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != f.sha {
			t.Fatal("R13 C原夹具与B绑定不符", f.path, err)
		}
	}
	for _, p := range o.Controls {
		if p.X < 0 || p.Y < 0 || p.X >= 256 || p.Y >= 256 || p.EdgeDistance < 4 || p.Primitive == "" || p.Tolerance != ([4]byte{2, 2, 2, 0}) {
			t.Fatal("R13控点范围/边界/严格alpha不符")
		}
	}
	return o, filepath.Dir(path), project
}

func r13GPUAssets(t *testing.T, o r13GPUOracle, dir string) ([]v3.ModelAsset, []v3.TextureAsset, []v3.Object, []uint64) {
	t.Helper()
	var assets []v3.ModelAsset
	var textures []v3.TextureAsset
	var objects []v3.Object
	var ids []uint64
	for i, a := range o.Assets {
		if filepath.Base(a.File) != a.File || a.ModelInstanceID != uint64(101+i) {
			t.Fatal("R13固定源路径/稳定身份")
		}
		b, err := os.ReadFile(filepath.Join(dir, a.File))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != a.SHA256 {
			t.Fatal("R13手写MDX实际字节漂移", a.File, err)
		}
		d, err := mdx.CompilePRE2(b, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		key, texture := v3.AssetKey{byte(130 + i)}, v3.AssetKey{byte(150 + i)}
		asset := v3.ModelAsset{Key: key, SourceKey: v3.LogicalSourceKey(key), RuntimeSourceKey: v3.LogicalSourceKey(sha256.Sum256(b)), PRE2: d}
		for _, e := range d.PRE2Emitters() {
			asset.PRE2Textures = append(asset.PRE2Textures, v3.PRE2TextureBinding{SourceOrdinal: e.SourceOrdinal, Binding: v3.ModelTextureBinding{TextureID: 0, Texture: texture, SourceKey: v3.LogicalSourceKey(texture), NativeSamplerFlags: 2}})
		}
		textures = append(textures, v3.TextureAsset{Key: texture, ModelSampler: true, NativeSamplerFlags: 2, Sampling: v3.SamplingExistingModel, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: append([]byte(nil), a.TextureRGBA[:]...)}}})
		world := gpuIdentity()
		world[12], world[13], world[14] = a.World[0], a.World[2], a.World[1]
		objects = append(objects, v3.Object{ID: v3.ObjectID{Slot: uint32(i + 1), Generation: 1}, Asset: key, ModelSourceKey: asset.SourceKey, World: world, Appearance: gpuAppearance()})
		assets = append(assets, asset)
		ids = append(ids, a.ModelInstanceID)
	}
	return assets, textures, objects, ids
}

func r13GPUShore(t *testing.T, o r13GPUOracle, project string) (v3.ModelAsset, []v3.TextureAsset) {
	t.Helper()
	base := filepath.Join(project, "tmp", "r13-20261025", "b-gpu-work")
	if err := os.MkdirAll(base, 0755); err != nil {
		t.Fatal(err)
	}
	work, err := os.MkdirTemp(base, "source-")
	if err != nil {
		t.Fatal(err)
	}
	p, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	doc, err := editdoc.Open(o.MapPath, editdoc.OpenOptions{WorkDir: work, DocumentID: "R13-GPU-source", Random: p})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := doc.Close(); err != nil {
			t.Error(err)
		}
	})
	profile, err := sceneimport.ResolveEditorProfile(sceneimport.EditorProfileWaterLimitsOn)
	if err != nil {
		t.Fatal(err)
	}
	prepared, err := sceneimport.PrepareWithProfile(context.Background(), doc, o.GameDir, profile, nil)
	if err != nil {
		t.Fatal(err)
	}
	if prepared.Shore == nil || !prepared.Shore.Complete() || len(prepared.Shore.Families[0].Slots) == 0 || prepared.Shore.Families[0].Slots[0].State != sceneimport.ShoreSlotReady {
		t.Fatal("真实shore源没有完整冷资格")
	}
	slot := prepared.Shore.Families[0].Slots[0]
	a := slot.Asset
	if a.PRE2 == nil || a.PRE2.Info().EmitterCount == 0 || a.RuntimeSourceKey == (v3.LogicalSourceKey{}) {
		t.Fatal("真实shore源未贯通通用PRE2")
	}
	t.Logf("R13真实shore runtime=%x PRE2source=%x emitters=%d slot=%d requested=%q selected=%q", a.RuntimeSourceKey, a.PRE2.Info().SourceSHA, a.PRE2.Info().EmitterCount, slot.Ordinal, slot.Requested, slot.Selected)
	for _, source := range prepared.Sources {
		t.Logf("R13冷实际选源 %+v", source)
	}
	return a, prepared.Scene.Textures
}

type r13GPUSide struct {
	h        *gpuHarness
	runtime  *v3.R13TestRuntime
	observer *r9GPUObserver
	oracle   r13GPUOracle
	objects  []v3.Object
	derived  []v3.DerivedModelFrame
	output   string
	copies   int
}

func (s *r13GPUSide) prepare(t *testing.T) {
	t.Helper()
	in := s.runtime.Input(t, s.h.renderer)
	in.PRE2ObjectInstances = make(map[v3.ObjectID]uint64, len(s.objects))
	in.PRE2DrawModels = make([]v3.PRE2ModelIdentity, 0, len(s.objects)+len(s.derived))
	for i, o := range s.objects {
		id := s.oracle.Assets[i].ModelInstanceID
		in.PRE2ObjectInstances[o.ID] = id
		in.PRE2DrawModels = append(in.PRE2DrawModels, v3.PRE2ModelIdentity{ModelInstanceID: id, Generation: uint64(o.ID.Generation)})
	}
	in.DerivedModels = append([]v3.DerivedModelFrame(nil), s.derived...)
	for _, d := range s.derived {
		in.PRE2DrawModels = append(in.PRE2DrawModels, v3.PRE2ModelIdentity{ModelInstanceID: d.ModelInstanceID, Generation: d.Generation})
	}
	if err := s.h.renderer.PrepareModelFrame(in); err != nil {
		t.Fatal(err)
	}
}
func (s *r13GPUSide) capture(t *testing.T, name string, after, controls bool) v3.CaptureResult {
	t.Helper()
	st := s.h.renderer.Status()
	id := "R13-" + name
	if err := s.h.renderer.RequestCapture(v3.CaptureRequest{DocID: st.DocID, ID: id, Revision: st.AppliedRevision, CameraRevision: st.View.Revision, EnvironmentRevision: st.EnvironmentRevision, SimulationRevision: st.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	s.prepare(t)
	expected := v3.R13TestPRE2Hash(s.h.renderer)
	s.h.host.SetSceneFrameSource(s.observer)
	s.h.host.Render()
	r10GPUWait(t, s.h)
	c, ok := s.h.renderer.CaptureResult(id)
	if !ok || c.State != v3.CaptureCompleted || c.Receipt == nil {
		t.Fatal("R13真实copy未完成", name, c.Error)
	}
	s.observer.verify(t, c)
	p := s.observer.packets[r3GPUIdentity(c.Receipt.Identity)]
	v3.R13TestInspectPacket(t, s.h.renderer, p, 107)
	if c.Receipt.PRE2SampleHash == (v3.AssetKey{}) || c.Receipt.PRE2SampleHash != expected || c.Receipt.CompletedUTC.IsZero() || c.Receipt.PresentedUTC.IsZero() || c.Receipt.Submission == 0 || c.Receipt.FlightCount < 3 || len(c.RGBA) != 256*256*4 {
		t.Fatal("R13完成包PRE2/flight/completion/present身份", c.Receipt)
	}
	if controls {
		for _, p := range s.oracle.Controls {
			want := p.Before
			if after {
				want = p.After
			}
			for a, n := range want {
				delta := int(c.RGBA[(p.Y*256+p.X)*4+a]) - int(n)
				if delta < -int(p.Tolerance[a]) || delta > int(p.Tolerance[a]) {
					t.Errorf("R13 %s %s像素(%d,%d)/%d got%d want%d ±%d", name, p.Primitive, p.X, p.Y, a, c.RGBA[(p.Y*256+p.X)*4+a], n, p.Tolerance[a])
				}
			}
		}
	}
	f, err := os.OpenFile(filepath.Join(s.output, name+".png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	copy(img.Pix, c.RGBA)
	err = png.Encode(f, img)
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	s.h.renderer.ReleaseCapture(id)
	s.copies++
	t.Logf("R13 copy %s scene=%d revision=%d sample=%d PRE2=%x submission=%d flight=%d/%d", name, c.Receipt.Identity.Scene, c.Receipt.Identity.Revision, c.Receipt.Identity.SampleSerial, c.Receipt.PRE2SampleHash, c.Receipt.Submission, c.Receipt.FlightSlot, c.Receipt.FlightCount)
	return c
}

func TestR13PRE2ActualVulkanSourcesMaterialsAndFlights(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Fatal("R13唯一Vulkan主必须显式启用，不能skip")
	}
	o, dir, project := r13GPURead(t)
	output := os.Getenv("TERRAIN_V3_R13_GPU_OUTPUT_DIRECTORY")
	root := filepath.Join(project, "bin", "0.14.0")
	rel, err := filepath.Rel(root, output)
	if !filepath.IsAbs(output) || err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R13 PNG目录必须根显式本项目新bin子目录")
	}
	info, err := os.Stat(output)
	if err != nil || !info.IsDir() {
		t.Fatal("R13 PNG目录须根事先创建", err)
	}
	assets, textures, objects, ids := r13GPUAssets(t, o, dir)
	shore, shoreTextures := r13GPUShore(t, o, project)
	scene := gpuScene()
	scene.DocID = "R13-PRE2-GPU"
	scene.ModelState.DocID = scene.DocID
	scene.Models = append(append([]v3.ModelAsset(nil), assets...), shore)
	scene.Objects = objects
	scene.Textures = scene.Textures[:1]
	scene.Textures = append(scene.Textures, textures...)
	known := map[v3.AssetKey]bool{}
	for _, v := range scene.Textures {
		known[v.Key] = true
	}
	for _, v := range shoreTextures {
		if !known[v.Key] {
			scene.Textures = append(scene.Textures, v)
			known[v.Key] = true
		}
	}
	scene.Environment.Unit = v3.LightingState{Ambient: [3]float32{.25, .25, .25}, Directional: []v3.DirectionalLight{{Direction: [3]float32{0, -1, 0}, Diffuse: [3]float32{.25, .25, .25}}}}
	rt := v3.R13TestRuntimeFor(t, scene.DocID, assets, ids)
	for i, obj := range objects {
		time := mdx.ClassicTime{Sequence: -1}
		if o.Assets[i].ZeroSegmentPair {
			time.Sequence = 0
		}
		rt.PublishAt(t, ids[i], obj.World, .25, time)
	}
	rt.Step(t, 0)
	rt.PublishAt(t, 107, objects[6].World, -.01, mdx.ClassicTime{Sequence: 0, FrameMS: 1000})
	h := startGPUScene(t, scene)
	r6GPUResize(t, h, 256, 256)
	h.view = gpuView(256, 256)
	h.view.Revision = h.renderer.Status().View.Revision + 1
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 256, 256)
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	side := &r13GPUSide{h: h, runtime: rt, observer: r9GPUNewObserver(h.renderer), oracle: o, objects: objects, output: output}
	g00 := side.capture(t, "G00", false, true)
	side.prepare(t)
	packets, err := side.observer.CaptureSceneFrame(engine.RenderFrame{Width: 256, Height: 256})
	if err != nil || len(packets) != 1 || len(packets[0].ImageReadbacks) != 0 {
		t.Fatal("R13 N00必须唯一无图旧包", err)
	}
	n00 := packets[0]
	oldPush := append([]byte(nil), n00.Passes[0].Push...)
	v3.R13TestInspectPacket(t, h.renderer, n00, 107)
	h.host.SetSceneFrameSource(&oldPacketSource{renderer: h.renderer, packet: n00})
	h.host.Render()
	if err = h.host.SceneFrameError(); err != nil {
		t.Fatal(err)
	}
	moved := objects[0]
	moved.World[12] += 64
	if err = h.renderer.Apply(v3.ChangeSet{DocID: scene.DocID, BaseRevision: 1, Revision: 2, Updated: []v3.ObjectUpdate{{Before: objects[0], After: moved, ChangeMask: v3.ObjectChangePosition}}}); err != nil {
		t.Fatal(err)
	}
	objects[0] = moved
	side.objects = objects
	rt.PublishAt(t, 101, moved.World, 0, mdx.ClassicTime{Sequence: -1})
	env := scene.Environment
	env.Revision = 2
	env.Fog = v3.EnvironmentFog{Mode: v3.FogLinear, Color: [3]float32{10.0 / 255, 20.0 / 255, 30.0 / 255}, Start: 744, End: 1000}
	if err = h.renderer.SetEnvironment(env); err != nil {
		t.Fatal(err)
	}
	g01 := side.capture(t, "G01", true, true)
	r11GPUCompleteNoCopy(t, side.observer, n00)
	if bytes.Equal(g00.RGBA, g01.RGBA) || !bytes.Equal(oldPush, n00.Passes[0].Push) {
		t.Fatal("原ModelSpace/雾未改变真图或旧包被改")
	}
	// 冷真实模型登记不构造；到此才实际创建prototype/clone并推进其原参数/私有流。
	rt.Add(t, scene.DocID, shore, 1001, 1001)
	world, err := mdx.ShoreModelWorld([3]float32{0, 320, 128}, 0)
	if err != nil {
		t.Fatal(err)
	}
	p := [4]int{0, 2, 1, 3}
	var kw [16]float32
	for c := 0; c < 4; c++ {
		for r := 0; r < 4; r++ {
			kw[c*4+r] = world[p[c]*4+p[r]]
		}
	}
	seq := shore.PRE2.Info().DefaultSequence
	var start, end int32
	for _, s := range shore.PRE2.Sequences() {
		if int32(s.Index) == seq {
			start, end = s.Start, s.End
		}
	}
	last := mdx.ClassicTime{Sequence: seq}
	// 这里只隔离同源Publish内部Step消费者；既有mosaic保持暖态，完整全局帧序另由C/HTTP验。
	for i := 0; i < o.ShorePublishCount; i++ {
		frame := start + int32(i*250)
		if end > start && frame >= end {
			frame = end - 1
		}
		last = mdx.ClassicTime{Sequence: seq, FrameMS: frame}
		rt.PublishAt(t, 1001, kw, o.ShorePublishDelta, last)
	}
	side.derived = []v3.DerivedModelFrame{{ModelInstanceID: 1001, Generation: 1, Asset: shore.Key, SourceKey: shore.SourceKey, World: kw, Appearance: gpuAppearance(), Time: last, DrawOrdinal: 0}}
	g02 := side.capture(t, "G02", true, false)
	if bytes.Equal(g01.RGBA, g02.RGBA) {
		t.Fatal("真实shore源没有产生实际像素变化")
	}
	if err = rt.System.RetireInstance(rt.Keys[1001]); err != nil {
		t.Fatal(err)
	}
	side.derived = nil
	g03 := side.capture(t, "G03", true, true)
	if !bytes.Equal(g01.RGBA, g03.RGBA) {
		t.Fatal("Retired自行画新quad或正常固定mosaic被改")
	}
	sh, err := h.renderer.ExportFixedShadowState()
	if err != nil {
		t.Fatal(err)
	}
	mo, err := h.renderer.ExportModelState()
	if err != nil {
		t.Fatal(err)
	}
	warm, err := rt.System.WarmClone()
	if err != nil {
		t.Fatal(err)
	}
	fresh := scene
	fresh.Revision = 2
	fresh.Objects = objects
	fresh.Environment = env
	fresh.FixedShadowState = &sh
	fresh.ModelRecovery = mo
	oldObserver := side.observer
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.SetSceneFrameSource(nil)
	if err = h.renderer.Close(); err != nil {
		t.Fatal(err)
	}
	h.renderer, err = v3.New(h.device, 1304)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.host.SetSceneFrameSource(nil); _ = h.renderer.Close() })
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	if err = h.renderer.Open(fresh); err != nil {
		t.Fatal(err)
	}
	rt.System = warm
	side.observer = r9GPUNewObserver(h.renderer)
	h.initial = fresh
	g04 := side.capture(t, "G04", true, true)
	if !bytes.Equal(g03.RGBA, g04.RGBA) || side.copies != 5 || len(oldObserver.frames)+len(side.observer.frames) != 6 {
		t.Fatal("R13暖GPU恢复/五copy加一nocapture真实矩阵不符")
	}
}
