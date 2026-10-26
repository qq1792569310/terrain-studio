//go:build windows

package render_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r16GPUModel struct {
	Name, MDXBase64, MDXSHA256               string
	ID                                       uint64
	Filter, Flags, Sampler, Layers           int
	SeedSteps, MotionStep                    int
	Mixed, PRE2, Derived, Mass, Flip, Rotate bool
	Origin                                   [3]float32
	Textures                                 [][]struct {
		Width, Height int
		PixelsBase64  string
	}
}
type r16GPUInput struct {
	Schema        int
	Version, Kind string
	Models        []r16GPUModel
}
type r16GPUOracle struct {
	Schema, Width, Height, CopyCount, OldActualNoCaptureCount             int
	Version, Kind, InputPath, InputSHA256, GeneratorPath, GeneratorSHA256 string
	Phases, Groups                                                        []string
	SourceFacts                                                           []struct{ Path, SHA256 string }
	Controls                                                              []struct {
		Name, Group, Phase string
		XY                 [2]int
		RGBA               [4]byte
		Tolerance          int
		EdgeMargin         float64
	}
	FacingReference []struct {
		Phase, Name           string
		ID                    uint64
		SourceOrdinal         uint32
		Areas                 []float64
		ExpectedFrontAreaSign int
		PackedARGB            uint32
		WORD                  []uint16
		UInt32                []uint32
		Triangles             []struct {
			Ordinal                   int
			Odd, Degenerate           bool
			RawIndices, FacingIndices [3]uint16
			Area                      float64
		}
		Events []struct {
			Tick       uint32
			Head, Tail uint32
			Removed    []struct{ Equal bool }
		}
		Vertices []struct {
			P  [3]float32
			UV [2]float32
		}
	}
}

func r16GPUReadInputs(t *testing.T) (r16GPUInput, r16GPUOracle, string) {
	t.Helper()
	var in r16GPUInput
	var o r16GPUOracle
	dir, want := os.Getenv("TERRAIN_V3_R16_RIBBON_FIXTURE_DIR"), os.Getenv("TERRAIN_V3_R16_RIBBON_ORACLE_SHA256")
	_, file, _, ok := runtime.Caller(0)
	if !ok || !filepath.IsAbs(dir) || len(want) != 64 {
		t.Fatal("R16缺事前冻结独立目录与oracle SHA")
	}
	project := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	inside := func(path, root string) {
		t.Helper()
		p, e := filepath.EvalSymlinks(path)
		if e != nil {
			t.Fatal(e)
		}
		r, e := filepath.EvalSymlinks(root)
		if e != nil {
			t.Fatal(e)
		}
		rel, e := filepath.Rel(r, p)
		if e != nil || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			t.Fatal("独立输入越域", path)
		}
	}
	read := func(path, want, root string) []byte {
		t.Helper()
		inside(path, root)
		raw, e := os.ReadFile(path)
		if e != nil || len(raw) > 16<<20 || fmt.Sprintf("%x", sha256.Sum256(raw)) != want {
			t.Fatal("事前源字节不同", path, e)
		}
		return raw
	}
	path := filepath.Join(dir, "r16-ribbon-gpu-oracle-r0.json")
	raw := read(path, want, filepath.Join(project, "bin", "0.17.0"))
	if e := json.Unmarshal(raw, &o); e != nil {
		t.Fatal(e)
	}
	if o.Schema != 1 || o.Version != "0.17.0" || o.Kind != "r16-ribbon-gpu" || o.Width != 512 || o.Height != 384 || o.CopyCount != 5 || o.OldActualNoCaptureCount != 1 || strings.Join(o.Phases, "|") != "G00|G01|G02|G03|G04" || len(o.Groups) != 12 || len(o.Controls) < 100 || len(o.SourceFacts) != 5 {
		t.Fatal("R16独立schema/分支覆盖不全")
	}
	raw = read(o.InputPath, o.InputSHA256, filepath.Join(project, "bin", "0.17.0"))
	if e := json.Unmarshal(raw, &in); e != nil {
		t.Fatal(e)
	}
	read(o.GeneratorPath, o.GeneratorSHA256, filepath.Join(project, "tmp", "r16-20261026", "b-acceptance-input-r0"))
	for _, f := range o.SourceFacts {
		read(f.Path, f.SHA256, filepath.Join(project, "tmp"))
	}
	if in.Schema != 1 || in.Version != o.Version || in.Kind != "r16-ribbon-gpu-input" || len(in.Models) < 35 {
		t.Fatal("R16独立源输入不足")
	}
	seen := map[string]bool{}
	for _, c := range o.Controls {
		if c.EdgeMargin < 2.5 || c.XY[0] < 0 || c.XY[0] >= 512 || c.XY[1] < 0 || c.XY[1] >= 384 || c.Tolerance < 0 || c.Tolerance > 4 {
			t.Fatal("独立控点不安全", c.Name)
		}
		seen[c.Group] = true
	}
	if len(seen) != 12 {
		t.Fatal("独立分支组不全")
	}
	for _, f := range o.FacingReference {
		if f.ExpectedFrontAreaSign != -1 || len(f.Vertices) != 20 || len(f.WORD) < 4 || len(f.Areas) == 0 || len(f.UInt32) != len(f.WORD) || len(f.Triangles) != len(f.WORD)-2 {
			t.Fatal("原物理槽/WORD/完整strip参考不足")
		}
		wrap, equal := false, false
		for i, word := range f.WORD {
			if f.UInt32[i] != uint32(word) || int(word) >= len(f.Vertices) {
				t.Fatal("独立WORD没有逐值零扩或越原槽")
			}
			wrap = wrap || i > 0 && word < f.WORD[i-1]
		}
		for i, tri := range f.Triangles {
			indices := [3]uint16{f.WORD[i], f.WORD[i+1], f.WORD[i+2]}
			facing := indices
			if i&1 != 0 {
				facing[0], facing[1] = facing[1], facing[0]
			}
			if tri.Ordinal != i || tri.Odd != (i&1 != 0) || tri.RawIndices != indices || tri.FacingIndices != facing || tri.Degenerate != (math.Abs(tri.Area) <= 1e-8) {
				t.Fatal("独立strip奇偶/退化/原WORD不一致")
			}
		}
		for _, event := range f.Events {
			for _, removed := range event.Removed {
				equal = equal || removed.Equal
			}
		}
		if f.Phase == "G02" && (!wrap || !equal || len(f.Events) != 6) {
			t.Fatal("G02没有独立实际wrap/TTL相等事件")
		}
		for _, a := range f.Areas {
			if math.IsNaN(a) || math.IsInf(a, 0) || a == 0 {
				t.Fatal("独立面积非有限或退化")
			}
		}
	}
	out := os.Getenv("TERRAIN_V3_R16_GPU_OUTPUT_DIRECTORY")
	if !filepath.IsAbs(out) {
		t.Fatal("R16缺新bin输出")
	}
	inside(out, filepath.Join(project, "bin", "0.17.0"))
	return in, o, out
}

func r16GPUWorld(m r16GPUModel, step int) [16]float32 {
	w := gpuIdentity()
	motion := m.MotionStep
	if motion == 0 {
		motion = 64
	}
	w[12] = m.Origin[0] - float32(step*motion)
	w[13] = m.Origin[1]
	w[14] = m.Origin[2]
	if m.Flip {
		w[5] = -1
	}
	if m.Rotate && step == r16GPUSeedSteps(m) {
		w[0], w[2], w[8], w[10] = 0, -1, 1, 0
	}
	var k [16]float32
	p := [4]int{0, 2, 1, 3}
	for c := 0; c < 4; c++ {
		for r := 0; r < 4; r++ {
			k[c*4+r] = w[p[c]*4+p[r]]
		}
	}
	return k
}
func r16GPUSeedSteps(m r16GPUModel) int {
	if m.SeedSteps == 0 {
		return 3
	}
	return m.SeedSteps
}
func r16GPUEnvironment(rev uint64, phase string) v3.EnvironmentState {
	e := v3.EnvironmentState{Revision: rev, TimeOfDayHours: 12, LightingEnabled: phase != "G01", Terrain: v3.LightingState{Ambient: [3]float32{1, 1, 1}}, Unit: v3.LightingState{Ambient: [3]float32{.25, .25, .25}, Directional: []v3.DirectionalLight{{Direction: [3]float32{.8, 0, -.6}, Diffuse: [3]float32{.25, .25, .25}}}}}
	e.Fog = v3.EnvironmentFog{Color: [3]float32{10. / 255, 20. / 255, 30. / 255}, Start: 600, End: 1000, Density: .001}
	switch phase {
	case "G01":
		e.Fog.Mode = v3.FogLinear
	case "G02":
		e.Fog.Mode = v3.FogExp
	case "G03":
		e.Fog.Mode = v3.FogExp2
	}
	return e
}

type r16GPUSide struct {
	h          *gpuHarness
	rt         *v3.R16TestRuntime
	observer   *r9GPUObserver
	oracle     r16GPUOracle
	models     []r16GPUModel
	objects    []v3.Object
	output     string
	copies     int
	step       int
	massActive bool
}

func (s *r16GPUSide) prepare(t *testing.T) {
	t.Helper()
	in := s.rt.Input(t, s.h.renderer)
	for _, m := range s.models {
		if !m.Derived || s.massActive {
			continue
		}
		a := s.rt.Assets[m.ID]
		in.DerivedModels = append(in.DerivedModels, v3.DerivedModelFrame{ModelInstanceID: m.ID, Generation: 1, Asset: a.Key, SourceKey: a.SourceKey, World: r16GPUWorld(m, s.step), Appearance: gpuAppearance(), DrawOrdinal: uint32(m.ID), Publication: s.rt.Publications[m.ID]})
		in.RibbonDrawModels = append(in.RibbonDrawModels, v3.RibbonModelIdentity{ModelInstanceID: m.ID, Generation: 1})
	}
	if e := s.h.renderer.PrepareModelFrame(in); e != nil {
		t.Fatal(e)
	}
}
func (s *r16GPUSide) capture(t *testing.T, phase string) v3.CaptureResult {
	t.Helper()
	st := s.h.renderer.Status()
	id := "R16-" + phase
	if e := s.h.renderer.RequestCapture(v3.CaptureRequest{DocID: st.DocID, ID: id, Revision: st.AppliedRevision, CameraRevision: st.View.Revision, EnvironmentRevision: st.EnvironmentRevision, SimulationRevision: st.DesiredSimulationRevision}); e != nil {
		t.Fatal(e)
	}
	s.prepare(t)
	hash := v3.R16TestRibbonHash(s.h.renderer)
	s.h.host.SetSceneFrameSource(s.observer)
	s.h.host.Render()
	r10GPUWait(t, s.h)
	c, ok := s.h.renderer.CaptureResult(id)
	if !ok || c.State != v3.CaptureCompleted || c.Receipt == nil {
		t.Fatal("R16真实copy未完成", phase, c.Error)
	}
	s.observer.verify(t, c)
	p := s.observer.packets[r3GPUIdentity(c.Receipt.Identity)]
	v3.R16TestInspectPacket(t, s.h.renderer, p)
	var refs []v3.R16TestGeometry
	for _, f := range s.oracle.FacingReference {
		if f.Phase != phase {
			continue
		}
		ref := v3.R16TestGeometry{ID: f.ID, SourceOrdinal: f.SourceOrdinal, WORD: f.WORD, PackedARGB: f.PackedARGB}
		for _, v := range f.Vertices {
			ref.Vertices = append(ref.Vertices, mdx.RibbonVertex{Position: v.P, UV: v.UV})
		}
		refs = append(refs, ref)
	}
	v3.R16TestInspectGeometry(t, s.h.renderer, p, refs)
	if c.Width != 512 || c.Height != 384 || len(c.RGBA) != 512*384*4 || hash == (v3.AssetKey{}) || c.Receipt.RibbonSampleHash != hash || c.Receipt.FlightCount < 3 || c.Receipt.Submission == 0 {
		t.Fatal("RIBB实际完成组件/尺寸/flight不全", c.Receipt)
	}
	if phase == "G02" {
		rs := s.h.renderer.Status().Ribbon
		if rs.Accepted != 10000 || rs.Collected <= 10000 || rs.Truncated == 0 || rs.LayerRuns != 2 {
			t.Fatal("空/零alpha/零层没占共同前缀", rs)
		}
		v3.R16TestInspectTruncatedMixed(t, s.h.renderer)
	}
	controls := 0
	for _, control := range s.oracle.Controls {
		if control.Phase != phase {
			continue
		}
		at := (control.XY[1]*512 + control.XY[0]) * 4
		got := [4]byte{c.RGBA[at], c.RGBA[at+1], c.RGBA[at+2], c.RGBA[at+3]}
		for k, w := range control.RGBA {
			if math.Abs(float64(int(got[k])-int(w))) > float64(control.Tolerance) {
				t.Errorf("%s %s %v got=%v want=%v margin=%g", phase, control.Name, control.XY, got, control.RGBA, control.EdgeMargin)
				break
			}
		}
		controls++
	}
	if controls == 0 {
		t.Fatal("真实copy无事前像素控点", phase)
	}
	path := filepath.Join(s.output, phase+".png")
	file, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if e != nil {
		t.Fatal(e)
	}
	img := &image.RGBA{Pix: c.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 384)}
	encode := png.Encode(file, img)
	closeErr := file.Close()
	if encode != nil || closeErr != nil {
		t.Fatal(encode, closeErr)
	}
	raw, _ := json.MarshalIndent(c.Receipt, "", "  ")
	if e = os.WriteFile(filepath.Join(s.output, phase+"-receipt.json"), raw, 0644); e != nil {
		t.Fatal(e)
	}
	s.h.renderer.ReleaseCapture(id)
	s.copies++
	return c
}

func TestR16RibbonActualVulkanStripMaterialsFlightsAndRecovery(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需显式GPU门")
	}
	in, oracle, out := r16GPUReadInputs(t)
	scene := gpuScene()
	scene.Models = nil
	scene.Objects = nil
	scene.Environment = r16GPUEnvironment(1, "G00")
	scene.ShadowMasks = []v3.FixedShadowMask{{Key: v3.AssetKey{240}, Width: 1, Height: 1, Mask: []byte{0}}}
	var assets []v3.ModelAsset
	var ids []uint64
	var normal []r16GPUModel
	var mass r16GPUModel
	var objects []v3.Object
	for i, m := range in.Models {
		body, e := base64.StdEncoding.DecodeString(m.MDXBase64)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != m.MDXSHA256 {
			t.Fatal("独立MDX身份不同", m.Name, e)
		}
		a := v3.R16TestAsset(t, body, mdx.ClassicBinaryMDX, byte(160+i), m.Mixed, m.PRE2)
		binding := func(tid uint32) v3.ModelTextureBinding {
			key := v3.AssetKey{byte(i + 20), byte(tid + 1), 0xf1}
			return v3.ModelTextureBinding{TextureID: tid, Texture: key, SourceKey: v3.LogicalSourceKey(key), NativeSamplerFlags: uint32(m.Sampler)}
		}
		for tid, levels := range m.Textures {
			texture := v3.TextureAsset{Key: binding(uint32(tid)).Texture, ModelSampler: true, NativeSamplerFlags: uint32(m.Sampler)}
			for _, l := range levels {
				pixels, e := base64.StdEncoding.DecodeString(l.PixelsBase64)
				if e != nil || len(pixels) != l.Width*l.Height*4 {
					t.Fatal("独立texture正文无效")
				}
				texture.Levels = append(texture.Levels, rendering.TextureMipRGBA{Width: uint32(l.Width), Height: uint32(l.Height), Pixels: pixels})
			}
			scene.Textures = append(scene.Textures, texture)
		}
		for j := range a.Textures {
			a.Textures[j] = binding(a.Textures[j].TextureID)
		}
		for j := range a.PRE2Textures {
			a.PRE2Textures[j].Binding = binding(a.PRE2Textures[j].Binding.TextureID)
		}
		for j := range a.RibbonTextures {
			a.RibbonTextures[j].Binding = binding(a.RibbonTextures[j].Binding.TextureID)
		}
		scene.Models = append(scene.Models, a)
		assets = append(assets, a)
		ids = append(ids, m.ID)
		if r16GPUSeedSteps(m) < 3 || r16GPUSeedSteps(m) > 6 || m.MotionStep < 0 || m.MotionStep > 64 {
			t.Fatal("独立发布脚本越固定范围", m.Name)
		}
		o := v3.Object{ID: v3.ObjectID{Slot: uint32(i + 1), Generation: 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: r16GPUWorld(m, r16GPUSeedSteps(m)-1), Appearance: gpuAppearance()}
		if m.Mass {
			mass = m
			o.ID.Slot = 0
			o.ShadowOnly = true
			o.ShadowMask = v3.AssetKey{240}
			o.World = gpuIdentity()
			objects = append([]v3.Object{o}, objects...)
		} else {
			normal = append(normal, m)
			if !m.Derived {
				objects = append(objects, o)
			}
		}
	}
	scene.Objects = objects
	rt := v3.R16TestNewRuntime(t, scene.DocID, assets, ids)
	rt.Objects = map[v3.ObjectID]uint64{}
	for _, o := range objects {
		for _, m := range in.Models {
			if rt.Assets[m.ID].Key == o.Asset {
				rt.Objects[o.ID] = m.ID
			}
		}
	}
	for step := 0; step < 6; step++ {
		v3.R16TestGlobalStepDelta(t, rt, .5)
		for _, m := range normal {
			if step < r16GPUSeedSteps(m) {
				rt.Publish(t, m.ID, r16GPUWorld(m, step), gpuView(512, 384).NativeCamera, 1, uint32(step*500), uint32(3000+step*500))
			}
		}
	}
	h := startGPUScene(t, scene)
	r6GPUResize(t, h, 512, 384)
	h.view = gpuView(512, 384)
	if e := h.renderer.SetView(h.view); e != nil {
		t.Fatal(e)
	}
	h.device.WaitForSceneTeardown()
	if e := h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	h.host.Window.Poll()
	if e := h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); e != nil {
		t.Fatal(e)
	}
	side := &r16GPUSide{h: h, rt: rt, observer: r9GPUNewObserver(h.renderer), oracle: oracle, models: normal, objects: objects, output: out, step: 2}
	side.capture(t, "G00")
	side.prepare(t)
	packets, e := side.observer.CaptureSceneFrame(engine.RenderFrame{Width: 512, Height: 384})
	if e != nil || len(packets) != 1 || len(packets[0].ImageReadbacks) != 0 {
		t.Fatal("N00不是唯一旧nocapture", e)
	}
	old := packets[0]
	oldPush := append([]byte(nil), old.Passes[0].Push...)
	oldHash := v3.R16TestRibbonHash(h.renderer)
	checkOld := v3.R16TestRetainFrameCheck(t, h.renderer, old)
	// 新逻辑完整接受后才提交真正旧包，回调仍归旧冻结身份。
	updated := append([]v3.Object(nil), objects...)
	var changes []v3.ObjectUpdate
	for i, o := range updated {
		if o.ID.Slot == 0 {
			continue
		}
		m := normal[0]
		for _, n := range normal {
			if n.ID == rt.Objects[o.ID] {
				m = n
				break
			}
		}
		after := o
		after.World = r16GPUWorld(m, r16GPUSeedSteps(m))
		updated[i] = after
		changes = append(changes, v3.ObjectUpdate{Before: o, After: after, ChangeMask: v3.ObjectChangePosition})
	}
	if e = h.renderer.Apply(v3.ChangeSet{DocID: scene.DocID, BaseRevision: 1, Revision: 2, Updated: changes}); e != nil {
		t.Fatal(e)
	}
	v3.R16TestGlobalStepDelta(t, rt, .5)
	for _, m := range normal {
		step := r16GPUSeedSteps(m)
		v3.R16TestPublishFor(t, rt, h.renderer, m.ID, r16GPUWorld(m, step), uint32(step*500), uint32(3000+step*500))
	}
	side.step = 3
	objects = updated
	side.objects = objects
	if e = h.renderer.SetEnvironment(r16GPUEnvironment(2, "G01")); e != nil {
		t.Fatal(e)
	}
	side.prepare(t)
	if v3.R16TestRibbonHash(h.renderer) == oldHash {
		t.Fatal("N00提交前未真正接受G01新frame")
	}
	checkOld(t)
	h.host.SetSceneFrameSource(&oldPacketSource{renderer: h.renderer, packet: old})
	h.host.Render()
	r10GPUWait(t, h)
	r11GPUCompleteNoCopy(t, side.observer, old)
	checkOld(t)
	if !bytes.Equal(oldPush, old.Passes[0].Push) || h.renderer.Status().LastPresented.RibbonSampleHash != oldHash {
		t.Fatal("真实旧包误用新样本")
	}
	side.capture(t, "G01")
	// 空环/零层源保原ordinal，全10000前缀先截后排；最后两条仍真实着色。
	massObject := objects[0]
	active := massObject
	active.ShadowOnly = false
	active.ShadowMask = v3.AssetKey{}
	active.World = r16GPUWorld(mass, r16GPUSeedSteps(mass)-1)
	if e = h.renderer.Apply(v3.ChangeSet{DocID: scene.DocID, BaseRevision: 2, Revision: 3, Upsert: []v3.Object{active}}); e != nil {
		t.Fatal(e)
	}
	objects[0] = active
	for step := 0; step < r16GPUSeedSteps(mass); step++ {
		v3.R16TestPublishFor(t, rt, h.renderer, mass.ID, r16GPUWorld(mass, step), uint32(step*500), uint32(3000+step*500))
	}
	side.massActive = true
	if e = h.renderer.SetEnvironment(r16GPUEnvironment(3, "G02")); e != nil {
		t.Fatal(e)
	}
	side.capture(t, "G02")
	if e = h.renderer.Apply(v3.ChangeSet{DocID: scene.DocID, BaseRevision: 3, Revision: 4, Remove: []v3.ObjectID{active.ID}}); e != nil {
		t.Fatal(e)
	}
	delete(rt.States, mass.ID)
	delete(rt.Publications, mass.ID)
	delete(rt.Objects, active.ID)
	objects = objects[1:]
	side.massActive = false
	if e = h.renderer.SetEnvironment(r16GPUEnvironment(4, "G03")); e != nil {
		t.Fatal(e)
	}
	side.capture(t, "G03")
	mo, e := h.renderer.ExportModelState()
	if e != nil {
		t.Fatal(e)
	}
	sh, e := h.renderer.ExportFixedShadowState()
	if e != nil {
		t.Fatal(e)
	}
	fresh := scene
	fresh.Revision = 4
	fresh.Objects = objects
	fresh.ModelRecovery = mo
	fresh.FixedShadowState = &sh
	fresh.Environment = r16GPUEnvironment(5, "G04")
	oldObserver := side.observer
	h.device.WaitForSceneTeardown()
	if e = h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	h.host.SetSceneFrameSource(nil)
	if e = h.renderer.Close(); e != nil {
		t.Fatal(e)
	}
	h.renderer, e = v3.New(h.device, 1704)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { h.host.SetSceneFrameSource(nil); _ = h.renderer.Close() })
	if e = h.renderer.SetView(h.view); e != nil {
		t.Fatal(e)
	}
	if e = h.renderer.Open(fresh); e != nil {
		t.Fatal(e)
	}
	for id, state := range rt.States {
		if state.WarmClone() != state {
			t.Fatal("暖恢复误作NativeClone")
		}
		rt.States[id] = state.WarmClone()
	}
	side.observer = r9GPUNewObserver(h.renderer)
	side.capture(t, "G04")
	if side.copies != 5 || len(oldObserver.frames)+len(side.observer.frames) != 6 {
		t.Fatal("实际五copy加一旧nocapture不符")
	}
	for _, fact := range oracle.SourceFacts {
		raw, e := os.ReadFile(fact.Path)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != fact.SHA256 {
			t.Fatal("GPU后原事实漂移")
		}
	}
	t.Log("actualGPUExecuted=true；5copy+1真正旧nocapture；12独立分支组；未作原机像素1:1声明")
}
