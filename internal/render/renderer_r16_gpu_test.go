//go:build windows

package render_test

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/app"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blp"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r16GPUModel struct {
	Name, MDXBase64                          string
	MDXBytes                                 int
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
type r16GPUFileSnapshot struct {
	Path                         string
	Bytes, LastWriteTimeUtcTicks int64
}
type r16GPUOracle struct {
	Schema, Width, Height, CopyCount, OldActualNoCaptureCount int
	Version, Kind, FileIdentityMode, InputPath, GeneratorPath string
	InputBytes, InputLastWriteTimeUtcTicks                    int64
	GeneratorBytes, GeneratorLastWriteTimeUtcTicks            int64
	Phases, Groups                                            []string
	SourceFacts                                               []r16GPUFileSnapshot
	Controls                                                  []struct {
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

// 先与冻结输入逐字核对，再把 ID 134 实际使用的白纹理移交为 JPEG 源。
func r16GPUUseWhiteJPEG(t *testing.T, scene *v3.InitialScene, key v3.AssetKey) {
	t.Helper()
	picture := image.NewGray(image.Rect(0, 0, 1, 1))
	picture.Pix[0] = 255
	var jpegBytes bytes.Buffer
	if err := jpeg.Encode(&jpegBytes, picture, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	raw := make([]byte, 160)
	copy(raw, "BLP1")
	binary.LittleEndian.PutUint32(raw[12:], 1)
	binary.LittleEndian.PutUint32(raw[16:], 1)
	binary.LittleEndian.PutUint32(raw[28:], 160)
	binary.LittleEndian.PutUint32(raw[92:], uint32(jpegBytes.Len()))
	raw = append(raw, jpegBytes.Bytes()...)
	decoded, err := blp.DecodeNativeMip(raw, 0)
	if err != nil || decoded.Width != 1 || decoded.Height != 1 || !bytes.Equal(decoded.Pix, []byte{255, 255, 255, 255}) {
		t.Fatal("测试 JPEG 未解出逐字白色", decoded, err)
	}
	matches := 0
	for i, asset := range scene.Textures {
		if asset.Key != key {
			continue
		}
		matches++
		if len(asset.Levels) != 1 || asset.Levels[0].Width != 1 || asset.Levels[0].Height != 1 || !bytes.Equal(asset.Levels[0].Pixels, decoded.Pix) {
			t.Fatal("PRE2 白 JPEG 与冻结输入不同", asset)
		}
		scene.Textures[i] = v3.TakeModelBLP1Texture(asset, raw, 1<<20)
	}
	if matches != 1 {
		t.Fatal("PRE2 白纹理身份不唯一", key, matches)
	}
}

func r16GPUReadInputs(t *testing.T) (r16GPUInput, r16GPUOracle, string) {
	t.Helper()
	var in r16GPUInput
	var o r16GPUOracle
	dir := os.Getenv("TERRAIN_V3_R16_RIBBON_FIXTURE_DIR")
	path := os.Getenv("TERRAIN_V3_R16_RIBBON_ORACLE_PATH")
	wantBytes, bytesErr := strconv.ParseInt(os.Getenv("TERRAIN_V3_R16_RIBBON_ORACLE_BYTES"), 10, 64)
	wantTicks, ticksErr := strconv.ParseInt(os.Getenv("TERRAIN_V3_R16_RIBBON_ORACLE_MTIME_UTC_TICKS"), 10, 64)
	_, file, _, ok := runtime.Caller(0)
	if !ok || !filepath.IsAbs(dir) || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(filepath.Dir(path)), filepath.Clean(dir)) || bytesErr != nil || ticksErr != nil || wantBytes <= 0 || wantBytes > 16<<20 || wantTicks <= 0 {
		t.Fatal("R16缺根事前源审冻结的oracle绝对路径、大小与UTC ticks")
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
	check := func(f r16GPUFileSnapshot, root string) {
		t.Helper()
		if !filepath.IsAbs(f.Path) || f.Bytes <= 0 || f.Bytes > 16<<20 || f.LastWriteTimeUtcTicks <= 0 {
			t.Fatal("事前冻结文件元信息不全", f.Path)
		}
		inside(f.Path, root)
		info, e := os.Lstat(f.Path)
		if e != nil || !info.Mode().IsRegular() {
			t.Fatal("事前冻结路径不是普通文件", f.Path, e)
		}
		const unixEpochTicks int64 = 621355968000000000
		ticks := info.ModTime().Unix()*10000000 + int64(info.ModTime().Nanosecond())/100 + unixEpochTicks
		if info.Size() != f.Bytes || ticks != f.LastWriteTimeUtcTicks {
			t.Fatal("事前冻结文件大小或UTC ticks漂移", f.Path, info.Size(), ticks)
		}
	}
	type frozenFile struct {
		value r16GPUFileSnapshot
		root  string
	}
	var frozen []frozenFile
	seenPaths := map[string]bool{}
	// 预期元信息只能取自根已源审冻结的oracle全文，不能读取当前文件后回填。
	read := func(f r16GPUFileSnapshot, root string) []byte {
		t.Helper()
		key := strings.ToLower(filepath.Clean(f.Path))
		if seenPaths[key] {
			t.Fatal("事前独立输入路径重复", f.Path)
		}
		seenPaths[key] = true
		check(f, root)
		source, e := os.Open(f.Path)
		if e != nil {
			t.Fatal(e)
		}
		raw, readErr := io.ReadAll(io.LimitReader(source, (16<<20)+1))
		closeErr := source.Close()
		if readErr != nil || closeErr != nil || int64(len(raw)) != f.Bytes {
			t.Fatal("事前独立输入读取失败或长度漂移", f.Path, readErr, closeErr)
		}
		check(f, root)
		frozen = append(frozen, frozenFile{f, root})
		return raw
	}
	raw := read(r16GPUFileSnapshot{path, wantBytes, wantTicks}, filepath.Join(project, "bin", "0.17.0"))
	if e := json.Unmarshal(raw, &o); e != nil {
		t.Fatal(e)
	}
	if o.Schema != 1 || o.FileIdentityMode != "path-size-lastWriteTimeUtcTicks" || o.Version != "0.17.0" || o.Kind != "r16-ribbon-gpu" || o.Width != 512 || o.Height != 384 || o.CopyCount != 5 || o.OldActualNoCaptureCount != 1 || strings.Join(o.Phases, "|") != "G00|G01|G02|G03|G04" || len(o.Groups) != 12 || len(o.Controls) < 100 || len(o.SourceFacts) != 5 {
		t.Fatal("R16独立schema/分支覆盖不全")
	}
	raw = read(r16GPUFileSnapshot{o.InputPath, o.InputBytes, o.InputLastWriteTimeUtcTicks}, dir)
	if e := json.Unmarshal(raw, &in); e != nil {
		t.Fatal(e)
	}
	read(r16GPUFileSnapshot{o.GeneratorPath, o.GeneratorBytes, o.GeneratorLastWriteTimeUtcTicks}, filepath.Join(project, "tmp", "r16-resume-20261026", "b-gpu-input"))
	for _, f := range o.SourceFacts {
		read(f, filepath.Join(project, "tmp"))
	}
	// 包括oracle、input、generator及五个源事实；真实GPU结束后全部再核一次。
	t.Cleanup(func() {
		for _, f := range frozen {
			check(f.value, f.root)
		}
	})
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
	inside(out, filepath.Join(project, "bin", app.Version))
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
	if phase == "G00" || phase == "G01" {
		v3.R16TestInspectPRE2(t, s.h.renderer, p, 134)
		x, want := 142, [4]byte{255, 255, 255, 255}
		if phase == "G01" {
			x, want = 174, [4]byte{167, 170, 174, 255}
		}
		at := (210*512 + x) * 4
		for i, expected := range want {
			if math.Abs(float64(int(c.RGBA[at+i])-int(expected))) > 3 {
				t.Fatalf("%s triple粒子独立控点 (%d,210) got=%v want=%v", phase, x, c.RGBA[at:at+4], want)
			}
		}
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
	// 公共台架先安装第1版小窗口；最终尺寸与全部seed姿态共用同一新相机版本。
	view := gpuView(512, 384)
	view.Revision++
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
	var pre2JPEGKey v3.AssetKey
	var pre2JPEGModels int
	for i, m := range in.Models {
		body, e := base64.StdEncoding.DecodeString(m.MDXBase64)
		if e != nil || m.MDXBytes <= 0 || m.MDXBytes > 8<<20 || len(body) != m.MDXBytes || len(body) < 4 || !bytes.Equal(body[:4], []byte("MDLX")) {
			t.Fatal("独立MDX长度或结构不同", m.Name, e)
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
		if m.ID == 134 {
			if !m.Mixed || !m.PRE2 || len(a.PRE2Textures) != 1 {
				t.Fatal("ID 134 不是预期的混合 PRE2 夹具")
			}
			pre2JPEGModels++
			pre2JPEGKey = a.PRE2Textures[0].Binding.Texture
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
				rt.Publish(t, m.ID, r16GPUWorld(m, step), view.NativeCamera, view.Revision, uint32(step*500), uint32(3000+step*500))
			}
		}
	}
	if pre2JPEGModels != 1 || pre2JPEGKey == (v3.AssetKey{}) {
		t.Fatal("缺少唯一 ID 134 PRE2 纹理")
	}
	r16GPUUseWhiteJPEG(t, &scene, pre2JPEGKey)
	scene = v3.TakeSceneModelTextures(scene)
	h := startGPUScene(t, scene)
	r6GPUResize(t, h, 512, 384)
	h.view = view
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
	var events []v3.ObjectEvent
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
		events = append(events, v3.ObjectEvent{Kind: v3.ObjectEventUpdate, ID: o.ID})
	}
	if e = h.renderer.Apply(v3.ChangeSet{DocID: scene.DocID, BaseRevision: 1, Revision: 2, Updated: changes, ObjectEvents: events}); e != nil {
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
	if !massObject.ShadowOnly || massObject.ShadowMask != (v3.AssetKey{240}) || rt.Objects[massObject.ID] != mass.ID {
		t.Fatal("mass冷目录、镜像或稳定model关联不一致")
	}
	active := massObject
	active.ShadowOnly = false
	active.ShadowMask = v3.AssetKey{}
	active.World = r16GPUWorld(mass, r16GPUSeedSteps(mass)-1)
	// 同一稳定对象的定义与位置切换必须保完整拆挂事件，零内容影子mask也不能省事件表。
	if e = h.renderer.Apply(v3.ChangeSet{DocID: scene.DocID, BaseRevision: 2, Revision: 3, Updated: []v3.ObjectUpdate{{Before: massObject, After: active, ChangeMask: v3.ObjectChangeDefinition | v3.ObjectChangePosition}}, ObjectEvents: []v3.ObjectEvent{{Kind: v3.ObjectEventUpdate, ID: active.ID}}}); e != nil {
		t.Fatal(e)
	}
	objects[0] = active
	side.objects = objects
	for step := 0; step < r16GPUSeedSteps(mass); step++ {
		v3.R16TestPublishFor(t, rt, h.renderer, mass.ID, r16GPUWorld(mass, step), uint32(step*500), uint32(3000+step*500))
	}
	side.massActive = true
	if e = h.renderer.SetEnvironment(r16GPUEnvironment(3, "G02")); e != nil {
		t.Fatal(e)
	}
	side.capture(t, "G02")
	if e = h.renderer.Apply(v3.ChangeSet{DocID: scene.DocID, BaseRevision: 3, Revision: 4, Remove: []v3.ObjectID{active.ID}, ObjectEvents: []v3.ObjectEvent{{Kind: v3.ObjectEventRemove, ID: active.ID}}}); e != nil {
		t.Fatal(e)
	}
	delete(rt.States, mass.ID)
	delete(rt.Publications, mass.ID)
	delete(rt.Objects, active.ID)
	objects = objects[1:]
	side.objects = objects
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
	t.Log("actualGPUExecuted=true；5copy+1真正旧nocapture；12独立分支组；未作原机像素1:1声明")
}
