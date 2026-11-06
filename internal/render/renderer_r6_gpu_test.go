//go:build windows

package render_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/water"
)

const r6GPUBaseWidth, r6GPUBaseHeight = 128, 96
const r6GPUResizeWidth, r6GPUResizeHeight = 192, 128

type r6GPUOptions struct {
	layers                                                                            int
	alpha                                                                             byte
	topology                                                                          uint32
	back, debug, shade, nothing, uv, repeat, firstNonzero, runtime15, minified, water bool
	width, height                                                                     uint32
	origin                                                                            [2]float32
	normal                                                                            [3]float32
	coord                                                                             [2][2]float32
}

// 独立手写二个GEOS：左半有材质，右半0-layer；不造骨槽或借Classic修复。
func r6GPUMDX(o r6GPUOptions) []byte {
	w := func(v uint32) []byte { return binary.LittleEndian.AppendUint32(nil, v) }
	chunk := func(tag string, b []byte) []byte { return append(append([]byte(tag), w(uint32(len(b)))...), b...) }
	part := func(tag string, n uint32, b []byte) []byte { return append(append([]byte(tag), w(n)...), b...) }
	out := append([]byte("MDLX"), chunk("VERS", w(800))...)
	tex := make([]byte, 536)
	copy(tex[4:], "ordinary.blp")
	binary.LittleEndian.PutUint32(tex[268:], 11)
	out = append(out, chunk("TEXS", tex)...)
	var materials []byte
	for _, n := range []int{o.layers, 0} {
		body := append(make([]byte, 8), []byte("LAYS")...)
		body = append(body, w(uint32(n))...)
		for i := 0; i < n; i++ {
			for _, v := range []uint32{28, 2, 0, uint32(i % 2), 0xffffffff, uint32(i % 2), 0x3f800000} {
				body = append(body, w(v)...)
			}
		}
		materials = append(materials, w(uint32(len(body)+4))...)
		materials = append(materials, body...)
	}
	out = append(out, chunk("MTLS", materials)...)
	var geos []byte
	for geo := 0; geo < 2; geo++ {
		lo, hi := float32(16), float32(64)
		if geo == 1 {
			lo, hi = 80, 128
		} // 留16 world间隙，非单位normal控例不触冷seam的两点归一。
		var pos, norm []byte
		for _, p := range [][3]float32{{-16, lo, 32}, {-16, hi, 32}, {-96, lo, 32}, {-96, hi, 32}} {
			for _, v := range p {
				pos = append(pos, w(math.Float32bits(v))...)
			}
			for _, v := range o.normal {
				norm = append(norm, w(math.Float32bits(v))...)
			}
		}
		body := part("VRTX", 4, pos)
		body = append(body, part("NRMS", 4, norm)...)
		indices := []uint16{0, 1, 2, 2, 1, 3}
		if o.topology == 5 {
			indices = []uint16{0, 1, 2, 3}
		}
		if o.topology != 4 && o.topology != 5 {
			indices = []uint16{0}
		}
		if o.back && o.topology == 4 {
			indices = []uint16{0, 2, 1, 2, 3, 1}
		}
		body = append(body, part("PTYP", 1, w(o.topology))...)
		body = append(body, part("PCNT", 1, w(uint32(len(indices))))...)
		var pv []byte
		for _, v := range indices {
			pv = binary.LittleEndian.AppendUint16(pv, v)
		}
		body = append(body, part("PVTX", uint32(len(indices)), pv)...)
		body = append(body, part("GNDX", 4, make([]byte, 4))...)
		body = append(body, part("MTGC", 0, nil)...)
		body = append(body, part("MATS", 0, nil)...)
		body = append(body, w(uint32(geo))...)
		body = append(body, make([]byte, 40)...)
		body = append(body, "UVAS"...)
		body = append(body, w(2)...)
		for set := 0; set < 2; set++ {
			var uv []byte
			for i := 0; i < 4; i++ {
				p := o.coord[set]
				if o.minified {
					p = [2]float32{float32(i%2) * 64, float32(i/2) * 64}
				}
				uv = append(uv, w(math.Float32bits(p[0]))...)
				uv = append(uv, w(math.Float32bits(p[1]))...)
			}
			body = append(body, part("UVBS", 4, uv)...)
		}
		geos = append(geos, w(uint32(len(body)+4))...)
		geos = append(geos, body...)
	}
	return append(out, chunk("GEOS", geos)...)
}

func r6GPUDefaults() r6GPUOptions {
	return r6GPUOptions{layers: 1, alpha: 128, topology: 4, width: 9, height: 9, origin: [2]float32{-512, -512}, normal: [3]float32{0, 0, 2}, coord: [2][2]float32{{.375, .125}, {.375, .875}}}
}

func r6GPUInput(t *testing.T, o r6GPUOptions) v3.InitialScene {
	t.Helper()
	s := gpuScene()
	s.Objects = nil
	s.Models = nil
	s.DocID = "R6专用静态原源"
	s.ModelState.DocID = s.DocID
	s.Terrain.Width, s.Terrain.Height, s.Terrain.Center = o.width, o.height, o.origin
	s.Terrain.Points = make([][7]byte, uint64(o.width)*uint64(o.height))
	for y := uint32(0); y < o.height; y++ {
		for x := uint32(0); x < o.width; x++ {
			i := y*o.width + x
			binary.LittleEndian.PutUint16(s.Terrain.Points[i][:2], 8192)
			s.Terrain.Points[i][6] = 2
			if x >= o.width/2 {
				s.Terrain.Points[i][6] = 3
			}
			if o.firstNonzero {
				s.Terrain.Points[i][4] = 1
			}
		}
	}
	if o.firstNonzero {
		s.Terrain.GroundTiles = append(s.Terrain.GroundTiles, 123)
		s.Ground = append(s.Ground, v3.GroundTexture{TileID: 123, Texture: v3.AssetKey{120}, Columns: 4})
		s.Textures = append(s.Textures, v3.TextureAsset{Key: v3.AssetKey{120}, Sampling: v3.SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{100, 40, 20, 0}}}})
	}
	if o.runtime15 {
		for i := 1; i < 16; i++ {
			id, key := uint32(1000+i), v3.AssetKey{byte(130 + i)}
			s.Terrain.GroundTiles = append(s.Terrain.GroundTiles, id)
			s.Ground = append(s.Ground, v3.GroundTexture{TileID: id, Texture: key, Columns: 4})
			s.Textures = append(s.Textures, v3.TextureAsset{Key: key, Sampling: v3.SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{0, 180, 240, 255}}}})
		}
	}
	if o.water {
		w := r5GPUInput(0, 255, 254)
		s.Water = w.Water
		for _, a := range w.Textures {
			if a.Sampling == v3.SamplingNativeWater {
				s.Textures = append(s.Textures, a)
			}
		}
		for i := range s.Terrain.Points {
			binary.LittleEndian.PutUint16(s.Terrain.Points[i][2:4], 8320)
			s.Terrain.Points[i][4] |= 0x40
		}
	}
	// hole背景是明确清屏色；所有实体内点至少距四边2px，source的右半只用receiver。
	for i := range s.Textures {
		if s.Textures[i].Key == (v3.AssetKey{1}) {
			for p := 0; p < len(s.Textures[i].Levels[0].Pixels); p += 4 {
				copy(s.Textures[i].Levels[0].Pixels[p:p+4], []byte{20, 40, 80, 255})
			}
		}
	}
	l, err := cliff.CompileLayout(cliff.GridInput{Width: o.width, Height: o.height, AuthorOrigin: cliff.Vec2(o.origin)})
	if err != nil {
		t.Fatal(err)
	}
	g, err := water.CompileGround(water.GroundRules{MaxHeight: 1280})
	if err != nil {
		t.Fatal(err)
	}
	var source bytes.Buffer
	source.WriteString("R6GPU独立地表合成身份；非归档成员")
	for _, v := range []uint32{o.width, o.height, math.Float32bits(o.origin[0]), math.Float32bits(o.origin[1])} {
		_ = binary.Write(&source, binary.LittleEndian, v)
	}
	for _, id := range s.Terrain.GroundTiles {
		_ = binary.Write(&source, binary.LittleEndian, id)
	}
	for _, p := range s.Terrain.Points {
		source.Write(p[:])
	}
	snapshot := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: s.DocID, Revision: 1, SourceSHA: sha256.Sum256(source.Bytes())}, Ground: g, View: water.GroundView{Width: o.width, Height: o.height, Points: s.Terrain.Points, Deformation: water.GroundDeformationInactive}}
	ids := make([]cliff.FourCC, len(s.Terrain.GroundTiles))
	for i, id := range s.Terrain.GroundTiles {
		binary.LittleEndian.PutUint32(ids[i][:], id)
	}
	profile := cliff.KKWEEditorPreviewProfile()
	profile.DebugNormals = o.debug
	limits := cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}
	plan, err := cliff.PlanSelection(cliff.SelectionInput{Layout: l, Snapshot: snapshot, GroundIDs: ids, CliffIDs: []cliff.FourCC{{'C', 'l', 'f', '0'}}, Profile: profile, Limits: limits})
	if err != nil {
		t.Fatal(err)
	}
	var rows []cliff.CliffTypeRow
	for _, req := range plan.RequiredCliffTypes() {
		at := 0
		if o.firstNonzero {
			at = 1
		}
		field := cliff.CliffTileField{Kind: cliff.CliffTileID, ID: ids[at]}
		if o.nothing {
			field = cliff.CliffTileField{Kind: cliff.CliffTileNothing, Raw: "_"}
		}
		rows = append(rows, cliff.CliffTypeRow{PaletteIndex: req.PaletteIndex, ID: req.ID, GroundTile: field, UpperTile: field, TexturePath: "fixture.blp", ModelStem: "GPUFixture", RampStem: "GPUFixtureRamp"})
	}
	step, err := cliff.BeginSelection(plan, rows)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; step.Selection == nil && i < 256; i++ {
		if len(step.Probes) != 1 {
			t.Fatal("独立GPU probe必须有序单项", step)
		}
		p := step.Probes[0]
		step, err = cliff.AdvanceSelection(step.Cursor, []cliff.ModelPresence{{ProbeID: p.ID, Path: p.Path, Present: strings.HasSuffix(p.Path, "0.mdl")}})
		if err != nil {
			t.Fatal(err)
		}
	}
	if step.Selection == nil {
		t.Fatal("真实冷selection未闭合")
	}
	raw := r6GPUMDX(o)
	definition, err := mdx.CompileTerrainSource(raw, mdx.TerrainSourceOptions{Format: mdx.ClassicBinaryMDX, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
	if err != nil {
		t.Fatal(err)
	}
	resources := cliff.Resources{NormalLineTexture: cliff.TextureObjectKey{60}}
	for _, model := range step.Selection.ModelRequests() {
		resources.Models = append(resources.Models, cliff.ModelResource{ID: model.ID, Source: definition})
		for _, r := range definition.TextureRequirements() {
			resources.Textures = append(resources.Textures, cliff.TextureBinding{Model: model.ID, TextureID: r.TextureID, Object: cliff.TextureObjectKey{byte(50 + r.TextureID)}})
		}
	}
	state, err := cliff.CompileCold(cliff.ColdInput{Layout: l, Snapshot: snapshot, Selection: step.Selection, Resources: resources, Limits: limits})
	if err != nil || state.Info().SlotCount == 0 {
		t.Fatal("实际冷cliff模型未进入State", err)
	}
	catalog := &v3.CliffSource{Key: v3.AssetKey(sha256.Sum256(raw)), State: state, Ground: g, Profile: v3.DefaultCliffProfile()}
	for i, c := range [][4]byte{{180, 80, 40, o.alpha}, {40, 160, 220, o.alpha}, {128, 128, 255, 255}} {
		key, obj, flags := v3.AssetKey{byte(100 + i)}, cliff.TextureObjectKey{byte(50 + i)}, uint32(0x11)
		if o.repeat {
			flags = 14
		}
		if i == 2 {
			obj = cliff.TextureObjectKey{60}
			flags = 0xff8080c1
		}
		width, height := uint32(8), uint32(8)
		pixels := make([]byte, 256)
		for at := 0; at < len(pixels); at += 4 {
			copy(pixels[at:at+4], c[:])
		}
		if o.uv && i < 2 {
			width, height = 4, 4
			pixels = make([]byte, 64)
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					copy(pixels[(y*4+x)*4:], []byte{byte(32 + 48*x), byte(24 + 40*y), byte(16 + 16*x + 8*y), 128})
				}
			}
		}
		s.Textures = append(s.Textures, v3.TextureAsset{Key: key, Sampling: v3.SamplingNativeCliff, NativeSamplerFlags: flags, Levels: []rendering.TextureMipRGBA{{Width: width, Height: height, Pixels: pixels}}})
		catalog.Textures = append(catalog.Textures, v3.CliffTextureBinding{ObjectKey: obj, Texture: key, NativeSamplerFlags: flags, SourceKey: v3.LogicalSourceKey(key)})
	}
	for _, r := range step.Selection.RuntimeGrounds() {
		id := binary.LittleEndian.Uint32(r.ID[:])
		for _, m := range s.Ground {
			if m.TileID == id {
				catalog.RuntimeGround = append(catalog.RuntimeGround, m)
				break
			}
		}
		var object cliff.TextureObjectKey
		binary.LittleEndian.PutUint32(object[:4], id)
		object[31] = 1
		catalog.RuntimeGroundObjects = append(catalog.RuntimeGroundObjects, object)
	}
	black := make([]byte, 256)
	for i := 3; i < len(black); i += 4 {
		black[i] = 255
	}
	s.Textures = append(s.Textures, v3.TextureAsset{Key: v3.AssetKey{110}, Sampling: v3.SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 8, Height: 8, Pixels: black}}})
	catalog.GroundFallback = &v3.CliffTextureBinding{ObjectKey: cliff.TextureObjectKey{70}, Texture: v3.AssetKey{110}, NativeSamplerFlags: 0xff000001, SourceKey: v3.LogicalSourceKey{110}}
	catalog.ColdCatalogBytes = definition.Info().RetainedBytes + uint64(len(raw)) + 4*256 + 4096
	s.Cliffs = catalog
	if o.minified {
		for i := range s.Textures {
			if s.Textures[i].Key != (v3.AssetKey{100}) {
				continue
			}
			var levels []rendering.TextureMipRGBA
			for j, color := range [][4]byte{{255, 0, 0, 128}, {0, 255, 0, 128}, {0, 0, 255, 128}} {
				size := uint32(4 >> j)
				pix := make([]byte, size*size*4)
				for p := 0; p < len(pix); p += 4 {
					copy(pix[p:p+4], color[:])
				}
				levels = append(levels, rendering.TextureMipRGBA{Width: size, Height: size, Pixels: pix})
			}
			s.Textures[i].Levels = levels
		}
	}
	catalog.ColdCatalogBytes = definition.Info().RetainedBytes + uint64(len(raw)) + 4096 + uint64(len(s.Ground))*128 + uint64(len(catalog.Textures))*100
	for _, asset := range s.Textures {
		for _, level := range asset.Levels {
			catalog.ColdCatalogBytes += uint64(len(level.Pixels))
		}
	}
	s.Shade.ShadowEnabled = o.shade
	for row := 0; row < 2; row++ {
		for i := 0; i < 256; i++ {
			s.Shade.LUT[row][i] = [4]byte{0, 0, 0, 128}
		}
	}
	t.Logf("GPU事前源SHA=%x 参数=%+v：非运行结果", sha256.Sum256(raw), o)
	return s
}

type r6GPUSide struct {
	h           *gpuHarness
	observer    *r3GPUObserver
	phase       *v3.WaterFrameInput
	flights     map[uint32]int
	seen        map[rendering.SceneFrameIdentity]bool
	epoch       uint64
	readyTarget rendering.SceneResourceRef
}

func (s *r6GPUSide) prepare(t *testing.T) {
	t.Helper()
	st := s.h.renderer.Status()
	s.h.sample = max(s.h.sample, st.ReadySampleSerial) + 1
	if err := s.h.renderer.PrepareModelFrame(v3.ModelFrameInput{DocID: st.DocID, SimulationRevision: st.DesiredSimulationRevision, SampleSerial: s.h.sample, Times: gpuClassicTimes{s.h.initial.Models, s.h.frameMS}, Water: s.phase}); err != nil {
		t.Fatal(err)
	}
}
func (s *r6GPUSide) record(t *testing.T) {
	t.Helper()
	for id, e := range s.observer.frames {
		if !e.seen || e.result.Status != rendering.SceneCompletionCompleted || s.seen[id] {
			continue
		}
		f := e.result.Flight
		if f.Count < 3 || f.Count != uint32(len(s.h.device.LogicalDevice.SwapChain.Images)) || f.Slot >= f.Count || f.DeviceEpoch == 0 {
			t.Fatal("必须覆盖至少三个真实flight", f)
		}
		if s.epoch == 0 {
			s.epoch = f.DeviceEpoch
		}
		if s.epoch != f.DeviceEpoch {
			t.Fatal("同设备epoch改变")
		}
		s.flights[f.Slot]++
		s.seen[id] = true
	}
}
func (s *r6GPUSide) capture(t *testing.T, name string) v3.CaptureResult {
	t.Helper()
	h := s.h
	r6GPUAssertClient(t, h, int(h.view.Width), int(h.view.Height))
	st := h.renderer.Status()
	id := fmt.Sprintf("R6-%d-%s", st.Scene, name)
	if err := h.renderer.RequestCapture(v3.CaptureRequest{ID: id, DocID: st.DocID, Revision: st.AppliedRevision, CameraRevision: st.View.Revision, EnvironmentRevision: st.EnvironmentRevision, SimulationRevision: st.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	h.host.SetSceneFrameSource(s.observer)
	for i := 0; i < 64; i++ {
		s.prepare(t)
		h.host.Render()
		if err := h.host.SceneFrameError(); err != nil {
			t.Fatal(err)
		}
		if err := h.device.PollSceneCompletions(); err != nil {
			t.Fatal(err)
		}
		c, ok := h.renderer.CaptureResult(id)
		if !ok || c.State == v3.CaptureFailed {
			t.Fatal("实际R6捕获失败", c.Error)
		}
		if c.State != v3.CaptureCompleted {
			continue
		}
		if c.Width != h.view.Width || c.Height != h.view.Height {
			t.Fatal("实际离屏目标/capture尺寸不同于固定输入View", c.Width, c.Height, h.view.Width, h.view.Height)
		}
		r6GPUAssertClient(t, h, int(h.view.Width), int(h.view.Height))
		if c.Receipt == nil || c.Receipt.CliffSampleHash == (v3.AssetKey{}) || c.Receipt.TerrainDerivedHash == (v3.AssetKey{}) || c.Receipt.Identity.DocID != st.DocID || c.Receipt.Identity.Revision != st.AppliedRevision || c.Receipt.Identity.CameraRevision != st.View.Revision || c.Receipt.Identity.EnvironmentRevision != st.EnvironmentRevision || c.Receipt.Identity.SimulationRevision != st.DesiredSimulationRevision {
			t.Fatal("实际完成回执缺R6联合完整身份", c.Receipt)
		}
		s.observer.verify(t, c)
		s.record(t)
		h.renderer.ReleaseCapture(id)
		return c
	}
	t.Fatal("R6实际捕获超出有界轮次")
	return v3.CaptureResult{}
}
func (s *r6GPUSide) install(t *testing.T, input v3.InitialScene) {
	t.Helper()
	h := s.h
	h.device.WaitForSceneTeardown()
	if err := h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	s.record(t)
	scene := h.renderer.Status().Scene + 1
	h.host.SetSceneFrameSource(nil)
	if err := h.renderer.Close(); err != nil {
		t.Fatal(err)
	}
	r, err := v3.New(h.device, scene)
	if err != nil {
		t.Fatal(err)
	}
	h.renderer = r
	h.initial = input
	h.sample = 0
	if input.ModelRecovery != nil {
		h.sample = input.ModelRecovery.Info().LastSampleSerial
	}
	if err = r.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	if err = r.Open(input); err != nil {
		t.Fatal(err)
	}
	s.phase = nil
	if input.Water != nil {
		p := input.Water.Phase
		p.Types = append([]v3.WaterPhaseState(nil), p.Types...)
		s.phase = &p
	}
	s.observer = &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}
	h.host.SetSceneFrameSource(s.observer)
}

// 只按输入矩阵和事前world内点投影；不用生产scope、实际geometry或readback选控点。
func r6GPUControl(t *testing.T, c v3.CaptureResult, v v3.ViewState, name string, world [3]float64, want [4]byte, tolerance int) {
	t.Helper()
	a := [4]float64{world[0], world[2], world[1], 1}
	var eye, clip [4]float64
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			eye[row] += float64(v.View[col*4+row]) * a[col]
		}
	}
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			clip[row] += float64(v.Projection[col*4+row]) * eye[col]
		}
	}
	if c.Width != v.Width || c.Height != v.Height || clip[3] <= 0 {
		t.Fatal("独立控点输入View/捕获尺寸或齐次范围错误", name, c.Width, c.Height, v.Width, v.Height, clip)
	}
	x, y := int((clip[0]/clip[3]+1)*float64(v.Width)/2), int((clip[1]/clip[3]+1)*float64(v.Height)/2)
	r5GPUAssertPixel(t, name, c, x, y, want, tolerance)
}

// 原RGB与alpha均SRCALPHA；逐层UNORM量化，和产品颜色/混合函数没有调用关系。
func r6GPUBlend(src, bg [4]byte) [4]byte {
	var out [4]byte
	for i := range out {
		out[i] = byte((int(src[i])*int(src[3]) + int(bg[i])*(255-int(src[3])) + 127) / 255)
	}
	return out
}
func (s *r6GPUSide) words(t *testing.T, c v3.CaptureResult, material uint32) {
	t.Helper()
	packet := s.observer.packets[r3GPUIdentity(c.Receipt.Identity)]
	seen := 0
	for _, pass := range packet.Passes {
		for _, run := range pass.Runs {
			if run.PushBytes != 32 {
				continue
			}
			var got [8]uint32
			for i := range got {
				got[i] = binary.LittleEndian.Uint32(pass.Push[int(run.PushOffset)+4*i:])
			}
			if got[0] == 127 || got[0] == 126 {
				want := [8]uint32{127, material, 1, 0, 2, 4, got[6], 0}
				if !s.h.initial.Environment.LightingEnabled {
					want[0] = 126
				}
				if got != want || got[6] > 1 {
					t.Fatal("原cliff flags/ARGB/alphaRef/UV push逐word不同", got, want)
				}
				seen++
			} else if s.phase != nil {
				p := s.phase.Types[0]
				want := [8]uint32{math.Float32bits(p.Offset[0]), math.Float32bits(p.Offset[1]), math.Float32bits(p.Offset[2]), 0, 256, 1, 0, 0}
				if got != want {
					t.Fatal("水精确U/V/Z/queue push不符", got, want)
				}
			} else {
				t.Fatal("未知32B push", got)
			}
		}
	}
	if seen == 0 {
		t.Fatal("真实完成packet无专用实体/receiver")
	}
}

func (s *r6GPUSide) height(t *testing.T, index uint32, raw uint16) v3.ChangeSet {
	t.Helper()
	st := s.h.renderer.Status()
	before := s.h.initial.Terrain.Points[index]
	after := before
	binary.LittleEndian.PutUint16(after[:2], (binary.LittleEndian.Uint16(before[:2])&0xc000)|(raw&0x3fff))
	d := v3.ChangeSet{DocID: st.DocID, BaseRevision: st.AppliedRevision, Revision: st.AppliedRevision + 1, TerrainChanges: v3.TerrainChangeHeightLow14, Terrain: []v3.TerrainPointChange{{Index: index, Before: before, After: after}}}
	if err := s.h.renderer.Apply(d); err != nil {
		t.Fatal(err)
	}
	s.h.initial.Terrain.Points[index] = after
	return d
}

func r6GPUOccluder(s *v3.InitialScene, z float32) {
	s.Models = []v3.ModelAsset{gpuClassicAsset(v3.AssetKey{121}, v3.AssetKey{2}, false, false, false, 0, 1)}
	for i := range s.Textures {
		if s.Textures[i].Key == (v3.AssetKey{2}) {
			s.Textures[i].Levels[0].Pixels = []byte{0, 255, 0, 255}
		}
	}
	o := v3.Object{ID: v3.ObjectID{Slot: 1, Generation: 1}, Asset: v3.AssetKey{121}, ModelSourceKey: v3.LogicalSourceKey{121}, World: gpuIdentity(), Appearance: gpuAppearance()}
	o.World[0], o.World[5], o.World[10] = 4, 4, 4
	o.World[13] = z - 512
	s.Objects = []v3.Object{o}
}

type r6GPUWindowRect struct{ left, top, right, bottom int32 }

var r6GPUUser32 = windows.NewLazySystemDLL("user32.dll")
var r6GPUGetClientRect = r6GPUUser32.NewProc("GetClientRect")
var r6GPUGetWindowRect = r6GPUUser32.NewProc("GetWindowRect")
var r6GPUSetWindowPos = r6GPUUser32.NewProc("SetWindowPos")

func r6GPUReadRect(t *testing.T, h *gpuHarness, client bool) r6GPUWindowRect {
	t.Helper()
	hwnd := uintptr(h.host.Window.PlatformWindow())
	if hwnd == 0 {
		t.Fatal("实际GPU夹具没有自有HWND")
	}
	proc := r6GPUGetWindowRect
	if client {
		proc = r6GPUGetClientRect
	}
	var rect r6GPUWindowRect
	if ok, _, err := proc.Call(hwnd, uintptr(unsafe.Pointer(&rect))); ok == 0 {
		t.Fatal("读取测试自有窗口矩形失败", client, err)
	}
	if rect.right <= rect.left || rect.bottom <= rect.top {
		t.Fatal("测试自有窗口矩形无效", client, rect)
	}
	return rect
}

func r6GPUAssertClient(t *testing.T, h *gpuHarness, width, height int) {
	t.Helper()
	client := r6GPUReadRect(t, h, true)
	if int(client.right-client.left) != width || int(client.bottom-client.top) != height || h.host.Window.Width() != width || h.host.Window.Height() != height {
		t.Fatal("自有Win32 client/WM_SIZE缓存不同于事前固定尺寸", client, h.host.Window.Width(), h.host.Window.Height(), width, height)
	}
}

// 仅操作本测试自有HWND；绕过SetSize同步WM_SIZE之后将outer参数覆写client缓存的旧行为。
func r6GPUResize(t *testing.T, h *gpuHarness, width, height int) {
	t.Helper()
	h.device.WaitForSceneTeardown()
	h.host.Window.Poll()
	client, outer := r6GPUReadRect(t, h, true), r6GPUReadRect(t, h, false)
	borderX := int(outer.right-outer.left) - int(client.right-client.left)
	borderY := int(outer.bottom-outer.top) - int(client.bottom-client.top)
	if width <= 0 || height <= 0 || borderX < 0 || borderY < 0 {
		t.Fatal("自有client/outer差或固定目标非法", client, outer, width, height)
	}
	hwnd := uintptr(h.host.Window.PlatformWindow())
	// SWP_NOMOVE|SWP_NOZORDER|SWP_NOACTIVATE；尺寸是outer，目标client保持字面值。
	if ok, _, err := r6GPUSetWindowPos.Call(hwnd, 0, 0, 0, uintptr(width+borderX), uintptr(height+borderY), 0x0002|0x0004|0x0010); ok == 0 {
		t.Fatal("调整测试自有Win32 client失败", err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, width, height)
	t.Logf("事前固定client=%dx%d；实测client=%+v outer=%+v", width, height, r6GPUReadRect(t, h, true), r6GPUReadRect(t, h, false))
}

// 独立的无截图探针只记录真实回调，不进入像素observer或三flight覆盖账。
type r6GPUReadinessProbe struct {
	renderer                             *v3.Renderer
	directory                            *rendering.SceneResourceOwner
	want                                 v3.Status
	identity                             rendering.SceneFrameIdentity
	target                               rendering.SceneResourceRef
	completion                           rendering.SceneFrameCompletion
	captured, completions, presentations int
	presented                            bool
	err                                  error
}

func (p *r6GPUReadinessProbe) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	if p.captured != 0 {
		return nil, fmt.Errorf("宿主准备探针不得重复提交")
	}
	if frame.Width != int32(p.want.View.Width) || frame.Height != int32(p.want.View.Height) {
		return nil, fmt.Errorf("宿主准备探针drawable不同于新View：%dx%d", frame.Width, frame.Height)
	}
	packets, err := p.renderer.CaptureSceneFrame(frame)
	if err != nil {
		return packets, err
	}
	if len(packets) != 1 {
		return packets, fmt.Errorf("宿主准备探针必须冻结一个真实packet，实际%d", len(packets))
	}
	packet := &packets[0]
	p.captured++
	p.identity, p.target = packet.Identity, packet.PresentTarget
	packet.Completion = p
	if p.identity.Scene != p.want.Scene || p.identity.Revision != p.want.AppliedRevision || p.identity.View != 1 || p.identity.Token == 0 || p.identity.ViewEpoch == 0 || !p.target.Valid() || len(packet.Passes) == 0 {
		return packets, fmt.Errorf("宿主准备探针的真实packet身份/target不完整：%+v", p.identity)
	}
	if len(packet.ImageReadbacks) != 0 || len(packet.Readbacks) != 0 {
		return packets, fmt.Errorf("宿主准备探针前不得有截图请求或观测读回")
	}
	desc, err := p.directory.TargetDescription(p.target)
	if err != nil {
		return packets, fmt.Errorf("读取宿主准备探针真实离屏target：%w", err)
	}
	if desc.Width != p.want.View.Width || desc.Height != p.want.View.Height || desc.Epoch != p.identity.ViewEpoch || !desc.PerFlight {
		return packets, fmt.Errorf("宿主准备探针离屏target未跟随新View：%+v", desc)
	}
	for _, pass := range packet.Passes {
		if pass.Target != p.target {
			return packets, fmt.Errorf("宿主准备探针pass与呈现target不同")
		}
	}
	return packets, nil
}

func (p *r6GPUReadinessProbe) CompleteSceneFrame(value rendering.SceneFrameCompletion) {
	p.completions++
	p.completion = value
	p.renderer.CompleteSceneFrame(value)
}

func (p *r6GPUReadinessProbe) SceneFramePresented(frame engine.RenderFrame, presented bool) {
	p.presentations++
	p.presented = presented
	if len(frame.ScenePackets) != 1 || frame.ScenePackets[0].Identity != p.identity || frame.SceneError != nil {
		p.err = fmt.Errorf("宿主准备探针的呈现回调不同于真实packet：%v", frame.SceneError)
	}
	p.renderer.SceneFramePresented(frame, presented)
}

// 新View已经建立后才准备WSI；失败即终止，不通过失败截图重试或固定sleep等待。
func (s *r6GPUSide) presentationReady(t *testing.T, name string) {
	t.Helper()
	h := s.h
	h.host.SetSceneFrameSource(nil)
	defer h.host.SetSceneFrameSource(s.observer)
	h.device.WaitForSceneTeardown()
	if err := h.device.PollSceneCompletions(); err != nil {
		t.Fatal("宿主准备前旧flight完成失败", name, err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, int(h.view.Width), int(h.view.Height))
	dw, dh := h.host.Window.GetDrawableSize()
	st := h.renderer.Status()
	instance := h.host.Window.GpuInstance
	if dw <= 0 || dh <= 0 || uint32(dw) != h.view.Width || uint32(dh) != h.view.Height || st.View != h.view || instance == nil || !instance.IsValid() || len(instance.Devices) == 0 || instance.PrimaryDevice() != h.device || h.device.LogicalDevice.Handle == nil {
		t.Fatal("宿主准备缺同版新View/正drawable/真实设备", name, dw, dh, st.View, h.view)
	}
	if err := h.device.LogicalDevice.RemakeSwapChain(h.host.Window, instance, h.device); err != nil {
		t.Fatal("显式准备新客户区交换链失败", name, err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || len(chain.Images) < 3 || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("交换链返回后未满足新客户区Extent/真实三图像条件", name, chain.IsValid(), len(chain.Images), chain.Extent, dw, dh)
	}
	// 只借现成只读TargetDescription，不创建或复制渲染器的目标/几何正文。
	directory, err := rendering.NewSceneResourceOwner(h.device)
	if err != nil {
		t.Fatal("创建准备探针的目录只读视图失败", err)
	}
	defer func() {
		if err := directory.Destroy(); err != nil {
			t.Error("释放准备探针的空owner失败", err)
		}
	}()
	s.prepare(t)
	st = h.renderer.Status()
	probe := &r6GPUReadinessProbe{renderer: h.renderer, directory: directory, want: st}
	h.host.SetSceneFrameSource(probe)
	h.host.Render()
	if err := h.host.SceneFrameError(); err != nil {
		t.Fatal("无截图宿主准备探针记录/提交失败", name, err)
	}
	h.device.WaitForSceneTeardown()
	if err := h.device.PollSceneCompletions(); err != nil {
		t.Fatal("无截图宿主准备探针fence完成失败", name, err)
	}
	value := probe.completion
	if probe.err != nil || probe.captured != 1 || probe.completions != 1 || probe.presentations != 1 || !probe.presented || value.Status != rendering.SceneCompletionCompleted || value.Err != nil || value.Identity != probe.identity || value.Submission == 0 || value.Flight.Submission != value.Submission || value.Flight.DeviceEpoch == 0 || value.Flight.Count < 3 || value.Flight.Count != uint32(len(chain.Images)) || value.Flight.Slot >= value.Flight.Count {
		t.Fatal("无截图宿主准备探针未同时真实完成与呈现", name, probe.err, probe.captured, probe.completions, probe.presentations, probe.presented, value)
	}
	finished := h.renderer.Status()
	receipt := finished.LastPresented
	if finished.LastError != nil || receipt == nil || r3GPUIdentity(receipt.Identity) != probe.identity || receipt.Identity.DocID != st.DocID || receipt.Identity.Revision != st.AppliedRevision || receipt.Identity.CameraRevision != st.View.Revision || receipt.Identity.EnvironmentRevision != st.EnvironmentRevision || receipt.Identity.SimulationRevision != st.DesiredSimulationRevision || receipt.Identity.SampleSerial != st.ReadySampleSerial || receipt.Submission != value.Submission || receipt.DeviceEpoch != value.Flight.DeviceEpoch || receipt.FlightCount != value.Flight.Count || receipt.FlightSlot != value.Flight.Slot || receipt.Width != h.view.Width || receipt.Height != h.view.Height || receipt.CompletedUTC.IsZero() || receipt.PresentedUTC.IsZero() {
		t.Fatal("无截图宿主准备回执缺新View/target的完整双门身份", name, finished.LastError, receipt)
	}
	if s.readyTarget.Valid() && probe.target == s.readyTarget {
		t.Fatal("客户区resize未建立新的真实离屏target", name, probe.target)
	}
	s.readyTarget = probe.target
	r6GPUAssertClient(t, h, int(h.view.Width), int(h.view.Height))
	if !chain.IsValid() || len(chain.Images) < 3 || chain.Extent.Width() != dw || chain.Extent.Height() != dh || finished.View != h.view {
		t.Fatal("无截图宿主准备后客户区/View/交换链不再同版", name)
	}
	t.Logf("无截图宿主准备通过 name=%s client=%dx%d target=%+v identity=%+v submission=%d flight=%+v completed=%s presented=%s；不计PNG/控点/三flight覆盖", name, dw, dh, probe.target, receipt.Identity, value.Submission, value.Flight, receipt.CompletedUTC, receipt.PresentedUTC)
}

func TestR6CliffActualVulkanCompositeAndLifetime(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需显式TERRAIN_V3_GPU_TEST=1执行R6实际Vulkan门")
	}
	o := r6GPUDefaults()
	input := r6GPUInput(t, o)
	h := startGPUScene(t, input)
	// 在首张R6图之前固定实际client，不把宿主96宽请求冒作已实现尺寸。
	r6GPUResize(t, h, r6GPUBaseWidth, r6GPUBaseHeight)
	view := h.view
	view.Revision++
	view.Width, view.Height = r6GPUBaseWidth, r6GPUBaseHeight
	view.Projection[0] = 1.0 / 256
	view.Projection[5] = -1.0 / 256
	view.Clear = [4]float32{20.0 / 255, 40.0 / 255, 80.0 / 255, 1}
	if err := h.renderer.SetView(view); err != nil {
		t.Fatal(err)
	}
	h.view = view
	s := &r6GPUSide{h: h, observer: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, flights: map[uint32]int{}, seen: map[rendering.SceneFrameIdentity]bool{}}
	t.Cleanup(func() {
		h.host.SetSceneFrameSource(nil)
		if err := h.renderer.Close(); err != nil {
			t.Error(err)
		}
	})
	bg := [4]byte{20, 40, 80, 255}
	entity := [3]float64{-96, 40, 32}
	empty := [3]float64{-32, 40, 32}
	s.presentationReady(t, "初次128×96新View")
	base := s.capture(t, "单层独立原RGBA")
	r6GPUControl(t, base, h.view, "blend2单层", entity, [4]byte{100, 60, 60, 191}, 1)
	r6GPUControl(t, base, h.view, "0-layer不造实体", empty, bg, 1)
	s.words(t, base, 0xffffffff)
	for _, tc := range []struct {
		name   string
		alpha  byte
		behind bool
		want   [4]byte
	}{{"alpha3精确拒", 3, false, bg}, {"alpha4精确接纳", 4, false, [4]byte{23, 41, 79, 251}}, {"alpha3不写Z", 3, true, [4]byte{0, 255, 0, 255}}, {"alpha4写Z挡后绘模型", 4, true, [4]byte{23, 41, 79, 251}}} {
		t.Run(tc.name, func(t *testing.T) {
			p := o
			p.alpha = tc.alpha
			in := r6GPUInput(t, p)
			if tc.behind {
				r6GPUOccluder(&in, 16)
			}
			s.install(t, in)
			c := s.capture(t, tc.name)
			r6GPUControl(t, c, h.view, tc.name, entity, tc.want, 1)
			s.words(t, c, 0xffffffff)
		})
	}
	o.layers = 2
	s.install(t, r6GPUInput(t, o))
	double := s.capture(t, "原序双层")
	r6GPUControl(t, double, h.view, "同Z LEQUAL保层序", entity, [4]byte{70, 110, 140, 159}, 2)
	// 两逻辑object可以共用物理RGBA；原层依旧各画一次，不能按同色去重成一层。
	same := r6GPUInput(t, o)
	same.Cliffs.Textures[1].Texture = same.Cliffs.Textures[0].Texture
	s.install(t, same)
	sameImage := s.capture(t, "同像素不同逻辑对象")
	r6GPUControl(t, sameImage, h.view, "两个逻辑对象未合并", entity, r6GPUBlend([4]byte{180, 80, 40, 128}, [4]byte{100, 60, 60, 191}), 2)
	if h.renderer.Status().Cliffs.TextureObjects != 2 {
		t.Fatal("真实完成后逻辑对象统计被物理RGBA合并", h.renderer.Status().Cliffs)
	}
	for _, typ := range []uint32{4, 5} {
		p := r6GPUDefaults()
		p.topology = typ
		s.install(t, r6GPUInput(t, p))
		c := s.capture(t, fmt.Sprintf("原PTYP%d", typ))
		r6GPUControl(t, c, h.view, "tri/strip完整内部", entity, [4]byte{100, 60, 60, 191}, 1)
	}
	p := r6GPUDefaults()
	p.back = true
	s.install(t, r6GPUInput(t, p))
	back := s.capture(t, "原反面剔除")
	r6GPUControl(t, back, h.view, "反面保持清屏", entity, bg, 1)
	v := h.view
	v.Revision++
	v.View[0] = 1
	if err := h.renderer.SetView(v); err != nil {
		t.Fatal(err)
	}
	h.view = v
	reflected := s.capture(t, "固定cull反射基")
	r6GPUControl(t, reflected, h.view, "反射后原反面成为正面", [3]float64{-96, 32, 32}, [4]byte{100, 60, 60, 191}, 1)
	v.Revision++
	v.View[0] = -1
	if err := h.renderer.SetView(v); err != nil {
		t.Fatal(err)
	}
	h.view = v
	// native点真实执行，预先将顶点落在像素中心；旁点是固定反例，不能用边带排空点控例。
	p = r6GPUDefaults()
	p.topology = 0
	s.install(t, r6GPUInput(t, p))
	v = h.view
	v.Revision++
	v.Projection[12] = 1 / float32(v.Width)
	v.Projection[13] = 1 / float32(v.Height)
	if err := h.renderer.SetView(v); err != nil {
		t.Fatal(err)
	}
	h.view = v
	point := s.capture(t, "原点primitive")
	// 原首点经固定128×96输入VP及半像素偏移，中心约(92.5,51.5)。
	r5GPUAssertPixel(t, "native0点内部", point, 92, 51, [4]byte{100, 60, 60, 191}, 1)
	r5GPUAssertPixel(t, "点外固定反例", point, 93, 51, bg, 1)
	p = r6GPUDefaults()
	p.normal = [3]float32{2, 0, 0}
	p.debug = true
	s.install(t, r6GPUInput(t, p))
	line := s.capture(t, "原normal线gate开")
	// 5808B0先归一：worldY约16到-16；固定内部中点约(92.5,48.5)。
	r5GPUAssertPixel(t, "native1线内部", line, 92, 48, [4]byte{128, 128, 255, 255}, 1)
	r5GPUAssertPixel(t, "线外固定反例", line, 93, 48, bg, 1)
	p.debug = false
	s.install(t, r6GPUInput(t, p))
	noLine := s.capture(t, "原normal线gate关")
	r5GPUAssertPixel(t, "gate关同一像素", noLine, 92, 48, bg, 1)
	v = h.view
	v.Revision++
	v.Projection[12], v.Projection[13] = 0, 0
	if err := h.renderer.SetView(v); err != nil {
		t.Fatal(err)
	}
	h.view = v
	// 真二维非对称texel，固定U不动仅改变V，另核CoordID1的源层V差异。
	for _, tc := range []struct {
		name   string
		coords [2][2]float32
		repeat bool
		layers int
		want   [4]byte
	}{{"V首行", [2][2]float32{{.375, .125}, {.375, .875}}, false, 1, [4]byte{50, 32, 56, 191}}, {"V末行", [2][2]float32{{.375, .875}, {.375, .125}}, false, 1, [4]byte{50, 92, 68, 191}}, {"双CoordID原V分域", [2][2]float32{{.375, .125}, {.375, .875}}, false, 2, [4]byte{65, 88, 56, 159}}, {"11真clamp", [2][2]float32{{1.375, -.125}, {0, 0}}, false, 1, [4]byte{98, 32, 72, 191}}, {"0E真repeat", [2][2]float32{{1.375, -.125}, {0, 0}}, true, 1, [4]byte{50, 92, 68, 191}}} {
		t.Run(tc.name, func(t *testing.T) {
			p := r6GPUDefaults()
			p.uv = true
			p.repeat = tc.repeat
			p.coord = tc.coords
			p.layers = tc.layers
			s.install(t, r6GPUInput(t, p))
			c := s.capture(t, tc.name)
			tol := 1
			if tc.layers == 2 {
				tol = 2
			}
			r6GPUControl(t, c, h.view, tc.name, entity, tc.want, tol)
		})
	}
	p = r6GPUDefaults()
	p.minified, p.repeat = true, true
	s.install(t, r6GPUInput(t, p))
	mip := s.capture(t, "0E全mip真实缩小")
	r6GPUControl(t, mip, h.view, "原第2mip蓝而非基级红", entity, [4]byte{10, 20, 168, 191}, 1)
	// 光照预期为独立原数值：normal长度2直接点乘；RGB先乘材质再clamp。
	for _, tc := range []struct {
		name     string
		material uint32
		light    v3.LightingState
		fog      v3.EnvironmentFog
		want     [4]byte
	}{{"非单位normal不再归一", 0xffffffff, v3.LightingState{Directional: []v3.DirectionalLight{{Direction: [3]float32{0, -1, 0}, Diffuse: [3]float32{.25, .25, .25}}}}, v3.EnvironmentFog{}, [4]byte{55, 40, 50, 191}}, {"先乘有色材质后限幅", 0xff804020, v3.LightingState{Ambient: [3]float32{2, 2, 2}}, v3.EnvironmentFog{}, [4]byte{100, 40, 45, 191}}, {"固定线性fog", 0xffffffff, v3.LightingState{Ambient: [3]float32{1, 1, 1}}, v3.EnvironmentFog{Mode: v3.FogLinear, Color: [3]float32{100.0 / 255, 150.0 / 255, 200.0 / 255}, Start: 0, End: 1936}, [4]byte{80, 78, 100, 191}}} {
		t.Run(tc.name, func(t *testing.T) {
			in := r6GPUInput(t, r6GPUDefaults())
			in.Environment.Terrain = tc.light
			in.Environment.Fog = tc.fog
			in.Cliffs.Profile.MaterialARGB = tc.material
			s.install(t, in)
			c := s.capture(t, tc.name)
			r6GPUControl(t, c, h.view, tc.name, entity, tc.want, 1)
			s.words(t, c, tc.material)
			if !h.renderer.Status().Cliffs.LocalPoolUnbound || !h.renderer.Status().Cliffs.AnchorGlobalsUnbound {
				t.Fatal("DNC控例冒未闭局部灯/anchor")
			}
		})
	}
	p = r6GPUDefaults()
	p.layers = 2
	p.shade = true
	s.install(t, r6GPUInput(t, p))
	shade := s.capture(t, "node独立receiver一次")
	r6GPUControl(t, shade, h.view, "双layer只叠一次shade", entity, [4]byte{35, 55, 70, 143}, 2)
	r6GPUControl(t, shade, h.view, "0-layer仍有一次receiver", empty, [4]byte{10, 20, 40, 191}, 1)
	pattern := r6GPUInput(t, p)
	pattern.Shade.SavedPresent = true
	pattern.Shade.SavedSHD = make([]byte, 32*32)
	// entity的node UV只落chunk(0,1)的物理texel(12/13,1/2)，另一0-layer控点落14/15。
	for y := 17; y <= 18; y++ {
		for x := 12; x <= 13; x++ {
			pattern.Shade.SavedSHD[y*32+x] = 1
		}
	}
	pattern.Shade.LUT[0][97] = [4]byte{0, 0, 255, 128}
	s.install(t, pattern)
	mapped := s.capture(t, "原node world跨度UV独立蓝标记")
	r6GPUControl(t, mapped, h.view, "每node独立ShadeUV且只叠一次", entity, [4]byte{35, 55, 198, 143}, 2)
	r6GPUControl(t, mapped, h.view, "0-layer不同UV仍取黑标记", empty, [4]byte{10, 20, 40, 191}, 1)
	p = r6GPUDefaults()
	p.firstNonzero = true
	firstInput := r6GPUInput(t, p)
	r6GPUOccluder(&firstInput, -16)
	firstInput.Objects[0].World[0], firstInput.Objects[0].World[5], firstInput.Objects[0].World[10] = 8, 8, 8
	firstInput.Objects[0].World[13] = -1040
	s.install(t, firstInput)
	first := s.capture(t, "无palette0的首实际组")
	// 原预期“alpha0首组mode0且写Z”按R17前“地表首组一律Opaque”写成。R17 A-1（e7ad497，0.17.1已验）
	// 改按已发布tag选档：本夹具唯一地表为runtime索引1，tag=1取mode2（alphaRef 4），alpha0纹素被丢弃，
	// 不写颜色也不写Z，后绘且更远（z=-16）的遮挡模型因此可见。新预期取r6GPUOccluder的绿纹素，不取读回。
	r6GPUControl(t, first, h.view, "非零tag首组mode2丢alpha0不写Z", [3]float64{-224, 32, 0}, [4]byte{0, 255, 0, 255}, 1)
	for _, real15 := range []bool{false, true} {
		p := r6GPUDefaults()
		p.nothing = true
		p.runtime15 = real15
		s.install(t, r6GPUInput(t, p))
		c := s.capture(t, fmt.Sprintf("F真实15或stock0-%t", real15))
		want := [4]byte{0, 0, 0, 255}
		if real15 {
			want = [4]byte{0, 180, 240, 255}
		}
		r6GPUControl(t, c, h.view, "F不能直接隐藏或造地表ID", [3]float64{-224, 32, 0}, want, 1)
	}
	r6GPUHotAndLifetime(t, s)
	r6GPUWaterAndSpaces(t, s)
	h.device.WaitForSceneTeardown()
	if err := h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	s.record(t)
	for slot := uint32(0); slot < uint32(len(h.device.LogicalDevice.SwapChain.Images)); slot++ {
		if s.flights[slot] == 0 {
			t.Fatal("缺实际flight完成", slot, s.flights)
		}
	}
	t.Logf("R6实际Vulkan完成epoch=%d flights=%v；独立原规格数值，不冒KKWE framebuffer对比", s.epoch, s.flights)
}

func r6GPUHotAndLifetime(t *testing.T, s *r6GPUSide) {
	t.Helper()
	h := s.h
	o := r6GPUDefaults()
	o.shade = true
	in := r6GPUInput(t, o)
	r6GPUOccluder(&in, 34)
	s.install(t, in)
	// 明确斜视正交基，既保相机正交合同，又让Z改变屏幕位置及遮挡。
	v := h.view
	v.Revision++
	v.View = [16]float32{0: -1, 5: -.6, 6: .8, 9: -.8, 10: -.6, 14: -1000, 15: 1}
	v.NativeCamera = mdx.ClassicCamera{Present: true, Eye: [3]float32{0, -600, 800}, Direction: [3]float32{0, .6, -.8}}
	if err := h.renderer.SetView(v); err != nil {
		t.Fatal(err)
	}
	h.view = v
	cold := s.capture(t, "斜视cold高度32低于固定34")
	r6GPUControl(t, cold, h.view, "cold固定模型遮挡", [3]float64{-96, 40, 34}, [4]byte{0, 255, 0, 255}, 1)
	beforeStats := h.renderer.Status().Stats
	s.height(t, 39, 8240)
	hot := s.capture(t, "首次hot真实几何高于34")
	// 原首tri插值：BL=11/30、BR=1/3、TL=3/10；Z=32+9.1875*11/30+5.25/3+2.625*.3=37.90625。
	r6GPUControl(t, hot, h.view, "hot实体写Z且独立shade一次", [3]float64{-96, 40, 37.90625}, [4]byte{50, 30, 30, 159}, 1)
	if h.renderer.Status().CliffUpdate.GeometryCreated == 0 || h.renderer.Status().CliffUpdate.GeometryReused == 0 || h.renderer.Status().Stats.GeometryCreated <= beforeStats.GeometryCreated || hot.Receipt.CliffSampleHash == cold.Receipt.CliffSampleHash || hot.Receipt.TerrainDerivedHash == cold.Receipt.TerrainDerivedHash {
		t.Fatal("热实际资源/完整hash未接入", h.renderer.Status().CliffUpdate)
	}
	s.height(t, 39, 8192)
	undo := s.capture(t, "hot Undo原7B")
	r6GPUControl(t, undo, h.view, "Undo按独立hot分支回遮挡", [3]float64{-96, 40, 34}, [4]byte{0, 255, 0, 255}, 1)
	s.height(t, 39, 8240)
	redo := s.capture(t, "hot Redo")
	r6GPUControl(t, redo, h.view, "Redo不重cold seam", [3]float64{-96, 40, 37.90625}, [4]byte{50, 30, 30, 159}, 1)
	// 冻结待提交旧包，真实Apply替换局部geometry后先呈现新版，再提交旧包。
	st := h.renderer.Status()
	id := "R6已Retain迟交旧包"
	if err := h.renderer.RequestCapture(v3.CaptureRequest{ID: id, DocID: st.DocID, Revision: st.AppliedRevision, CameraRevision: st.View.Revision, EnvironmentRevision: st.EnvironmentRevision, SimulationRevision: st.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	s.prepare(t)
	packets, err := s.observer.CaptureSceneFrame(engine.RenderFrame{Width: int32(h.view.Width), Height: int32(h.view.Height)})
	if err != nil || len(packets) != 1 {
		t.Fatal("迟交旧包未真实冻结", err)
	}
	old := packets[0]
	defer old.Lease.Release()
	frozenPush := append([]byte(nil), old.Passes[0].Push...)
	frozenUpload := append([]byte(nil), old.Uploads[1].Source...)
	s.height(t, 40, 8224)
	newer := s.capture(t, "旧包后新geometry先完成")
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	latest := h.renderer.Status().LastPresented
	if latest == nil {
		t.Fatal("新版没有真实呈现")
	}
	savedLatest := *latest
	if !bytes.Equal(frozenPush, old.Passes[0].Push) || !bytes.Equal(frozenUpload, old.Uploads[1].Source) {
		t.Fatal("旧push/uniform被新Apply改写")
	}
	h.host.SetSceneFrameSource(&oldPacketSource{renderer: h.renderer, packet: old})
	h.host.Render()
	if err = h.host.SceneFrameError(); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	late, ok := h.renderer.CaptureResult(id)
	if !ok || late.State != v3.CaptureCompleted || late.Receipt == nil || late.Receipt.CliffSampleHash != redo.Receipt.CliffSampleHash || late.Receipt.TerrainDerivedHash != redo.Receipt.TerrainDerivedHash || late.Receipt.Identity.Token != old.Identity.Token || late.Receipt.Submission <= newer.Receipt.Submission || !bytes.Equal(late.RGBA, redo.RGBA) {
		t.Fatal("旧GPU Ref/上传/几何/hash/像素未保持旧ticket", late.Receipt)
	}
	s.observer.verify(t, late)
	if got := h.renderer.Status().LastPresented; got == nil || *got != savedLatest {
		t.Fatal("迟到旧完成倒退新呈现", got, savedLatest)
	}
	s.observer.CompleteSceneFrame(s.observer.frames[old.Identity].result)
	h.renderer.SceneFramePresented(engine.RenderFrame{ScenePackets: []rendering.SceneFramePacket{old}}, true)
	if got := h.renderer.Status().LastPresented; got == nil || *got != savedLatest {
		t.Fatal("重送旧完成倒退呈现")
	}
	h.renderer.ReleaseCapture(id)
	h.host.SetSceneFrameSource(s.observer)
	previous := s.capture(t, "同Doc hot恢复前")
	cp, err := h.renderer.ExportCliffRecoveryState()
	if err != nil {
		t.Fatal(err)
	}
	shadow, err := h.renderer.ExportFixedShadowState()
	if err != nil {
		t.Fatal(err)
	}
	model, err := h.renderer.ExportModelState()
	if err != nil {
		t.Fatal(err)
	}
	fresh := h.initial
	fresh.Revision = h.renderer.Status().AppliedRevision
	fresh.Terrain.Points = append([][7]byte(nil), h.initial.Terrain.Points...)
	fresh.CliffRecovery = cp
	fresh.FixedShadowState = &shadow
	fresh.ModelRecovery = model
	s.install(t, fresh)
	restored := s.capture(t, "同Doc hot checkpoint新GPU owner")
	if restored.Receipt.CliffSampleHash != previous.Receipt.CliffSampleHash || restored.Receipt.TerrainDerivedHash != previous.Receipt.TerrainDerivedHash || !bytes.Equal(restored.RGBA, previous.RGBA) || h.renderer.TerrainState().Info().Key != (cliff.Key)(cp.Info().StateKey) {
		t.Fatal("恢复重做冷seam或丢失hot root", restored.Receipt, previous.Receipt)
	}
	if err = h.renderer.SetSuspended(true); err != nil {
		t.Fatal(err)
	}
	if err = h.renderer.SetSuspended(false); err != nil {
		t.Fatal(err)
	}
	shown := s.capture(t, "隐藏恢复同版hot")
	if !bytes.Equal(shown.RGBA, restored.RGBA) || shown.Receipt.TerrainDerivedHash != restored.Receipt.TerrainDerivedHash {
		t.Fatal("隐藏恢复改数学态/像素")
	}
	v = h.view
	v.Revision++
	v.Width, v.Height = r6GPUResizeWidth, r6GPUResizeHeight
	r6GPUResize(t, h, r6GPUResizeWidth, r6GPUResizeHeight)
	if err = h.renderer.SetView(v); err != nil {
		t.Fatal(err)
	}
	h.view = v
	s.presentationReady(t, "放大192×128新View")
	resized := s.capture(t, "真实宿主与离屏目标resize")
	if resized.Width != r6GPUResizeWidth || resized.Height != r6GPUResizeHeight || resized.Receipt.Identity.CameraRevision != v.Revision || resized.Receipt.TerrainDerivedHash != restored.Receipt.TerrainDerivedHash {
		t.Fatal("resize丢hot root或用了旧尺寸")
	}
	// 新图不得承接旧Doc热态；后续input重新走真实A冷选择，不以恢复结果伪冷。
	v.Revision++
	v.Width, v.Height = r6GPUBaseWidth, r6GPUBaseHeight
	r6GPUResize(t, h, r6GPUBaseWidth, r6GPUBaseHeight)
	v.View = gpuView(r6GPUBaseWidth, r6GPUBaseHeight).View
	v.NativeCamera = gpuView(r6GPUBaseWidth, r6GPUBaseHeight).NativeCamera
	if err = h.renderer.SetView(v); err != nil {
		t.Fatal(err)
	}
	h.view = v
	s.presentationReady(t, "恢复128×96新View")
}

func r6GPUWaterAndSpaces(t *testing.T, s *r6GPUSide) {
	t.Helper()
	h := s.h
	o := r6GPUDefaults()
	o.water = true
	in := r6GPUInput(t, o)
	r6GPUOccluder(&in, 48)
	d := &in.Water.Definitions[0]
	d.Motion = v3.WaterMotion{Min: [3]float32{-256, -256, 0}, Max: [3]float32{256, 256, 64}, Rate: [3]float32{0, 96, 32}}
	hash, err := v3.WaterCatalogHash(*in.Water)
	if err != nil {
		t.Fatal(err)
	}
	in.Water.Phase.CatalogHash = hash
	s.install(t, in)
	zero := s.capture(t, "联合cliff水固定Z32低于48")
	r6GPUControl(t, zero, h.view, "水32模型48独立深度", [3]float64{-96, 40, 48}, [4]byte{0, 255, 0, 255}, 1)
	s.words(t, zero, 0xffffffff)
	// 这两个Preset在首次运行前固定，不从readback/生产push反推phase。
	if p := s.phase.Types[0]; p.UpdateSerial != 0 || p.Offset != ([3]float32{}) || p.Direction != ([3]int32{1, 1, 1}) {
		t.Fatal("初始相位不是预固定身份", p)
	}
	rules, err := water.CompilePhase(water.PhaseRules{Cells: 2, Min: d.Motion.Min, Max: d.Motion.Max, Rate: d.Motion.Rate, TextureCount: 2, TextureRate: 4})
	if err != nil {
		t.Fatal(err)
	}
	advanced, err := rules.Advance(rules.InitialState(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float32bits(advanced.Offset[0]) != 0 || math.Float32bits(advanced.Offset[1]) != 0x3ec00000 || math.Float32bits(advanced.Offset[2]) != 0x42000000 || advanced.Direction != ([3]int32{1, 1, 1}) || math.Float32bits(advanced.TextureTime) != 0x3f800000 || advanced.TextureIndex != 0 {
		t.Fatal("A相位不符事前bits", advanced)
	}
	s.phase.Types[0] = v3.WaterPhaseState{Definition: d.Key, UpdateSerial: 1, Offset: advanced.Offset, Direction: advanced.Direction, TextureTime: advanced.TextureTime, TextureIndex: advanced.TextureIndex}
	raised := s.capture(t, "联合cliff水Z64高于48")
	r6GPUControl(t, raised, h.view, "水64穿固定48阈值", [3]float64{-96, 40, 64}, [4]byte{180, 80, 40, 255}, 1)
	s.words(t, raised, 0xffffffff)
	if h.renderer.Status().Water.QueueCollected != 4 || h.renderer.Status().Models.Queue20Collected != 1 || h.renderer.Status().Models.Queue24Collected != 4 || raised.Receipt.WaterSampleHash == zero.Receipt.WaterSampleHash {
		t.Fatal("原共享queue/phase未实际消费", h.renderer.Status().Models, h.renderer.Status().Water)
	}
	phase := *s.phase
	phase.Types = append([]v3.WaterPhaseState(nil), s.phase.Types...)
	s.height(t, 39, 8240)
	height := s.capture(t, "联合height保既有phase")
	if s.phase == nil || len(s.phase.Types) != 1 {
		t.Fatal("height抹除phase")
	}
	if s.phase.CatalogHash != phase.CatalogHash || s.phase.Types[0] != phase.Types[0] || height.Receipt.CliffSampleHash == raised.Receipt.CliffSampleHash {
		t.Fatal("height推进或复位phase/未更新cliff")
	}
	s.words(t, height, 0xffffffff)
	// 可解析离轴透视/非方视口：near512/far2048，固定VP投影独立内点。
	v := h.view
	v.Revision++
	v.View = gpuView(r6GPUBaseWidth, r6GPUBaseHeight).View
	v.NativeCamera = gpuView(r6GPUBaseWidth, r6GPUBaseHeight).NativeCamera
	v.Projection = [16]float32{0: 4, 5: -4, 8: .25, 9: -.125, 10: -4.0 / 3, 11: -1, 14: -2048.0 / 3}
	if err = h.renderer.SetView(v); err != nil {
		t.Fatal(err)
	}
	h.view = v
	perspective := s.capture(t, "离轴非方透视联合场景")
	r6GPUControl(t, perspective, h.view, "透视水仍高于固定遮挡", [3]float64{-96, 40, 64}, [4]byte{180, 80, 40, 255}, 1)
	s.words(t, perspective, 0xffffffff)
	// 非对齐作者origin不平移物件；地面/崖坡/水分别从真实packed空间与连续active消费。
	o = r6GPUDefaults()
	o.origin = [2]float32{-1000.25, -513.75}
	s.install(t, r6GPUInput(t, o))
	v = h.view
	v.Revision++
	v.Projection = gpuView(r6GPUBaseWidth, r6GPUBaseHeight).Projection
	v.Projection[0], v.Projection[5] = 1.0/256, -1.0/256
	v.View = gpuView(r6GPUBaseWidth, r6GPUBaseHeight).View
	v.View[12], v.View[13] = -512, -128
	v.NativeCamera = mdx.ClassicCamera{Present: true, Eye: [3]float32{-512, -128, 1000}, Direction: [3]float32{0, 0, -1}}
	if err = h.renderer.SetView(v); err != nil {
		t.Fatal(err)
	}
	h.view = v
	nonaligned := s.capture(t, "非对齐作者origin真实packed预览")
	r6GPUControl(t, nonaligned, h.view, "packed cliff位置", [3]float64{-608, -88, 32}, [4]byte{100, 60, 60, 191}, 1)
	o.width, o.height, o.shade = 11, 6, true
	partialInput := r6GPUInput(t, o)
	partialInput.Shade.SavedPresent = true
	partialInput.Shade.SavedSHD = make([]byte, 40*20)
	partialInput.Shade.SavedSHD[19*40+39] = 1
	partialInput.Shade.LUT[0][97] = [4]byte{0, 0, 255, 128}
	s.install(t, partialInput)
	v = h.view
	v.Revision++
	v.View[12], v.View[13] = 128, -128
	v.NativeCamera.Eye = [3]float32{128, -128, 1000}
	if err = h.renderer.SetView(v); err != nil {
		t.Fatal(err)
	}
	h.view = v
	partial := s.capture(t, "2乘1真实尾块ground receiver")
	r6GPUControl(t, partial, h.view, "尾块实际分母命中已固定右上蓝标记", [3]float64{160, -96, 128}, [4]byte{10, 20, 168, 191}, 1)
}
