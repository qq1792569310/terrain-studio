//go:build windows

package render_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
)

const r9GPUDoc = "R9真实作者到Vulkan特殊源"
const r9GPUWidth, r9GPUHeight = 128, 96

func r9GPUBytes(t *testing.T, s string) []byte {
	t.Helper()
	b, e := hex.DecodeString(s)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func r9GPUExpected(rev int) [][7]byte {
	p := make([][7]byte, 81)
	for i := range p {
		p[i] = [7]byte{0, 32, 0, 0, 0, 0, 2}
	}
	if rev >= 2 {
		p[21][1] = 33
	}
	if rev == 3 || rev >= 5 {
		p[25][1] = 33
	}
	if rev >= 6 {
		p[12][0] = 128
	}
	if rev >= 7 {
		p[21][0] = 128
	}
	return p
}
func r9GPUMeta(d *editdoc.Document, name string) editdoc.Meta {
	return editdoc.Meta{CommandID: name, ExpectedRevision: d.State().Revision}
}

func r9GPUAuthor(t *testing.T) (*editdoc.Document, *special.Definition, *special.HeightDefinition, []byte) {
	t.Helper()
	root, e := os.Getwd()
	if e != nil {
		t.Fatal(e)
	}
	for {
		if b, e := os.ReadFile(filepath.Join(root, "go.mod")); e == nil && bytes.Contains(b, []byte("module terrainstudiokaijuv3")) {
			break
		}
		p := filepath.Dir(root)
		if p == root {
			t.Fatal("未找到V3根")
		}
		root = p
	}
	base := filepath.Join(root, "tmp")
	if e = os.MkdirAll(base, 0o755); e != nil {
		t.Fatal(e)
	}
	dir, e := os.MkdirTemp(base, "r9-gpu-author-")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		abs, e := filepath.Abs(dir)
		rel, re := filepath.Rel(base, abs)
		if e != nil || re != nil || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) || !strings.HasPrefix(filepath.Base(abs), "r9-gpu-author-") {
			t.Error("拒绝越界清理")
			return
		}
		if e = os.RemoveAll(abs); e != nil {
			t.Error(e)
		}
	})
	raw, doo := r9GPUBytes(t, r9GPUW3EHex), r9GPUBytes(t, r9GPUDOOHex)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "9b8be271fa53888540640b4993317cdf96d124556a1014cf3695c4903eacdc1c" {
		t.Fatal("独立W3E非事前字节")
	}
	mapPath := filepath.Join(dir, "author.w3x")
	a, e := mpq.Create(mapPath, 4096)
	if e != nil {
		t.Fatal(e)
	}
	for _, m := range []struct {
		name string
		data []byte
	}{{"war3map.w3e", raw}, {"war3map.doo", doo}} {
		if e = a.Upsert(m.name, m.data); e != nil {
			t.Fatal(e)
		}
	}
	if e = a.Close(); e != nil {
		t.Fatal(e)
	}
	a, e = mpq.Open(mapPath)
	if e != nil {
		t.Fatal(e)
	}
	for _, m := range []struct {
		name string
		data []byte
	}{{"war3map.w3e", raw}, {"war3map.doo", doo}} {
		got, err := a.Read(m.name)
		if err != nil || !bytes.Equal(got, m.data) {
			t.Fatal("完整原成员前置读回失败", m.name, err)
		}
	}
	if e = a.Close(); e != nil {
		t.Fatal(e)
	}
	process, e := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if e != nil {
		t.Fatal(e)
	}
	rules := editdoc.BrushRules{ID: "R9GPU受信固定域", MinHeight: -512, MaxHeight: 1536, MaxSlope: 60, SmoothNormal: [2]float32{1, 1}, SmoothReverse: [2]float32{1, 1}}
	rules.TextureWeights[0] = 1
	policy := func(in editdoc.TerrainIntent) error {
		if in.View == nil {
			if len(in.Points) == 0 && len(in.DirtyChunks) == 0 {
				return nil
			}
			return errors.New("缺完整候选View")
		}
		info, e := in.View.Info()
		if e != nil {
			return e
		}
		if info.DocID != r9GPUDoc || info.Width != 9 || info.Height != 9 || info.BaseRevision == 0 {
			return errors.New("受信夹具政策身份不同")
		}
		for _, p := range in.Points {
			before, after, e := in.View.Point(p.X, p.Y)
			if e != nil || before != p.Before || after != p.After {
				return errors.New("完整候选View/delta不一致")
			}
		}
		return nil
	}
	doc, e := editdoc.Open(mapPath, editdoc.OpenOptions{DocumentID: r9GPUDoc, WorkDir: dir, BrushRules: &rules, Random: process, TerrainPolicy: policy})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := doc.Close(); e != nil {
			t.Error(e)
		}
	})
	height, e := special.CompileHeight(special.HeightInput{Value: 1536, SourceKey: special.Key{91}})
	if e != nil {
		t.Fatal(e)
	}
	image := bytes.Repeat([]byte{0, 0, 255, 0}, 64)
	foot := special.FootprintInput{Kind: special.PathTexImage, FieldSourceKey: special.Key{92}, ImageSourceKey: special.Key{93}, EncodedSHA: special.Key(sha256.Sum256(image)), Width: 8, Height: 8, RGBA: image}
	records := []special.RawRecord{{TypeID: special.FourCC{'S', 'P', '0', '1'}, DiskValue: 0xffffffff, X: 3, Y: 2}, {TypeID: special.FourCC{'N', 'O', 'N', 'E'}, DiskValue: 17, X: 1, Y: 1}, {TypeID: special.FourCC{'S', 'P', '0', '1'}, DiskValue: 42, X: 3, Y: 2}}
	definition, e := special.Compile(special.Input{Identity: special.Identity{DocumentID: r9GPUDoc, W3ESHA: special.Key(sha256.Sum256(raw)), DOOTailSHA: special.Key(sha256.Sum256(doo[16:])), Width: 9, Height: 9}, CapturedRevision: 1, Points: r9GPUExpected(1), Height: height, Records: records, Footprints: []special.FootprintInput{foot, {Kind: special.PathTexNone, FieldSourceKey: special.Key{94}}, foot}, Limits: special.Limits{MaxRecords: 3, MaxImagePixels: 128, MaxValidationPoints: 32, MaxOwnedBytes: 1 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	pathRules := editdoc.PathingRules{DocID: r9GPUDoc, Revision: 1, ID: "R9GPU同runtime完整路径", Bounds: [4][2]float32{{0, 0}, {1024, 0}, {0, 1024}, {1024, 1024}}, Ground: []editdoc.GroundPathingRule{{ID: [4]byte{'T', '0', '0', '0'}, Buildable: 1, Walkable: 1, Flyable: 1}}, SpecialRuntime: definition}
	for _, r := range records {
		pathRules.TerrainDoodads = append(pathRules.TerrainDoodads, editdoc.TerrainDoodadPathingRule{TypeID: [4]byte(r.TypeID), Variation: r.DiskValue, X: r.X, Y: r.Y})
	}
	if e = doc.BindPathingRules(pathRules); e != nil {
		t.Fatal(e)
	}
	return doc, definition, height, raw
}

func r9GPULevels(kind int) []rendering.TextureMipRGBA {
	var levels []rendering.TextureMipRGBA
	for n := uint32(256); ; n = max(1, n/2) {
		pixels := make([]byte, n*n*4)
		for y := uint32(0); y < n; y++ {
			for x := uint32(0); x < n; x++ {
				c := [4]byte{20, 40, 80, 255}
				if kind == 1 {
					c = [4]byte{180, 80, 40, 128}
				}
				if kind == 2 {
					if n == 1 {
						c = [4]byte{120, 115, 145, 128}
					} else {
						q := 0
						if x >= n/2 {
							q++
						}
						if y >= n/2 {
							q += 2
						}
						c = [][4]byte{{200, 40, 120, 128}, {80, 200, 40, 128}, {160, 60, 200, 128}, {40, 160, 220, 128}}[q]
					}
				}
				copy(pixels[(y*n+x)*4:], c[:])
			}
		}
		levels = append(levels, rendering.TextureMipRGBA{Width: n, Height: n, Pixels: pixels})
		if kind == 0 || n == 1 {
			return levels
		}
	}
}
func r9GPUInput(t *testing.T, doc *editdoc.Document, definition *special.Definition, height *special.HeightDefinition, raw []byte) v3.InitialScene {
	t.Helper()
	seed, e := doc.InitialScene()
	if e != nil {
		t.Fatal(e)
	}
	if seed.DocID != r9GPUDoc || seed.Revision != 1 || seed.Terrain.Width != 9 || seed.Terrain.Height != 9 || !bytes.Equal(seed.Terrain.Points, raw[45:]) {
		t.Fatal("作者冷源非事前全7B")
	}
	if seed.Terrain.CenterX != 0 || seed.Terrain.CenterY != 0 || !reflect.DeepEqual(seed.Terrain.GroundIDs, [][4]byte{{'T', '0', '0', '0'}}) || !reflect.DeepEqual(seed.Terrain.CliffIDs, [][4]byte{{'C', 'L', 'F', '0'}}) {
		t.Fatal("原完整palette/作者原点不同")
	}
	s := gpuScene()
	s.DocID = r9GPUDoc
	s.ModelState.DocID = r9GPUDoc
	s.Models = nil
	s.Objects = nil
	s.Shade.ShadowEnabled = false
	s.Shade.BoundaryEnabled = false
	s.Terrain = v3.TerrainSource{Width: 9, Height: 9, Points: r9GPUExpected(1), GroundTiles: []uint32{binary.LittleEndian.Uint32([]byte("T000"))}}
	s.Textures = []v3.TextureAsset{{Key: v3.AssetKey{1}, Sampling: v3.SamplingNativeGroundSingleLevel, Levels: r9GPULevels(0)}}
	s.Ground = []v3.GroundTexture{{TileID: s.Terrain.GroundTiles[0], Texture: v3.AssetKey{1}, Columns: 4}}
	s.Water = nil
	s.Blight = nil
	layout, e := cliff.CompileLayout(cliff.GridInput{Width: 9, Height: 9})
	if e != nil {
		t.Fatal(e)
	}
	snapshot := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: r9GPUDoc, Revision: 1, SourceSHA: sha256.Sum256(raw)}, Ground: height.Ground(), View: water.GroundView{Width: 9, Height: 9, Points: s.Terrain.Points, Deformation: water.GroundDeformationInactive}}
	limits := cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}
	ids := []cliff.FourCC{{'T', '0', '0', '0'}}
	plan, e := cliff.PlanSelection(cliff.SelectionInput{Layout: layout, Snapshot: snapshot, GroundIDs: ids, CliffIDs: []cliff.FourCC{{'C', 'L', 'F', '0'}}, Profile: cliff.KKWEEditorPreviewProfile(), Limits: limits, SpecialRuntime: definition, SpecialModels: []special.ModelRule{{TypeID: special.FourCC{'S', 'P', '0', '1'}, File: "r9-special", NumVar: 1, FileSourceKey: special.Key{95}, NumVarSourceKey: special.Key{96}}}})
	if e != nil {
		t.Fatal(e)
	}
	var rows []cliff.CliffTypeRow
	for _, r := range plan.RequiredCliffTypes() {
		tile := cliff.CliffTileField{Kind: cliff.CliffTileID, ID: ids[0]}
		rows = append(rows, cliff.CliffTypeRow{PaletteIndex: r.PaletteIndex, ID: r.ID, GroundTile: tile, UpperTile: tile, TexturePath: "fixture.blp", ModelStem: "unused", RampStem: "unused-ramp"})
	}
	step, e := cliff.BeginSelection(plan, rows)
	if e != nil {
		t.Fatal(e)
	}
	for n := 0; step.Selection == nil && n < 128; n++ {
		if len(step.Probes) != 1 {
			t.Fatal("选择probe非单项")
		}
		p := step.Probes[0]
		step, e = cliff.AdvanceSelection(step.Cursor, []cliff.ModelPresence{{ProbeID: p.ID, Path: p.Path, Present: true}})
		if e != nil {
			t.Fatal(e)
		}
	}
	if step.Selection == nil || len(step.Selection.ModelRequests()) != 1 {
		t.Fatal("同源两实例请求未闭")
	}
	mdxBytes := r9GPUBytes(t, r9GPUMDXHex)
	if len(mdxBytes) != 925 || fmt.Sprintf("%x", sha256.Sum256(mdxBytes)) != "1178d33a7886b7e22435a4b2795b4ee86ce5edf2d6a3d3932fc2dcf322162a6a" {
		t.Fatal("B原PVTX021源身份不同")
	}
	source, e := mdx.CompileTerrainSource(mdxBytes, mdx.TerrainSourceOptions{Format: mdx.ClassicBinaryMDX, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	resources := cliff.Resources{}
	for _, m := range step.Selection.ModelRequests() {
		if m.CliffTypeIndex != 0 || m.Variation != 0 || m.Ramp || m.RequestedPath != "r9-special.mdl" {
			t.Fatal("实际冷路径/ID11域不同", m)
		}
		resources.Models = append(resources.Models, cliff.ModelResource{ID: m.ID, Source: source})
		for _, req := range source.TextureRequirements() {
			resources.Textures = append(resources.Textures, cliff.TextureBinding{Model: m.ID, TextureID: req.TextureID, Object: cliff.TextureObjectKey{byte(50 + req.TextureID)}})
		}
	}
	state, e := cliff.CompileCold(cliff.ColdInput{Layout: layout, Snapshot: snapshot, Selection: step.Selection, Resources: resources, Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	s.Cliffs = &v3.CliffSource{Key: v3.AssetKey(sha256.Sum256(mdxBytes)), State: state, Ground: height.Ground(), Profile: v3.DefaultCliffProfile(), ColdCatalogBytes: uint64(len(mdxBytes)) + source.Info().RetainedBytes + definition.Info().Cost.OwnedBytes + 4096, RuntimeGround: append([]v3.GroundTexture(nil), s.Ground...), RuntimeGroundObjects: []cliff.TextureObjectKey{{80}}}
	for i := 0; i < 2; i++ {
		key := v3.AssetKey{byte(100 + i)}
		flags := uint32(14)
		if i == 1 {
			flags = 17
		}
		s.Textures = append(s.Textures, v3.TextureAsset{Key: key, Sampling: v3.SamplingNativeCliff, NativeSamplerFlags: flags, Levels: r9GPULevels(i + 1)})
		s.Cliffs.Textures = append(s.Cliffs.Textures, v3.CliffTextureBinding{ObjectKey: cliff.TextureObjectKey{byte(50 + i)}, Texture: key, NativeSamplerFlags: flags, SourceKey: v3.LogicalSourceKey{byte(100 + i)}})
	}
	for _, a := range s.Textures {
		for _, m := range a.Levels {
			s.Cliffs.ColdCatalogBytes += uint64(len(m.Pixels))
		}
	}
	return s
}

// 回调始终绑定自己的renderer，不能通过可变harness把迟到旧包送给fresh owner。
type r9GPUObserver struct {
	renderer *v3.Renderer
	frames   map[rendering.SceneFrameIdentity]*r3GPUObserved
	packets  map[rendering.SceneFrameIdentity]rendering.SceneFramePacket
}

func r9GPUNewObserver(r *v3.Renderer) *r9GPUObserver {
	return &r9GPUObserver{renderer: r, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}
}
func (o *r9GPUObserver) CaptureSceneFrame(f engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, e := o.renderer.CaptureSceneFrame(f)
	if e != nil {
		return nil, e
	}
	for i := range packets {
		p := &packets[i]
		entry := &r3GPUObserved{expected: map[uint64][]byte{}, ranges: map[uint64]rendering.SceneBufferRange{}}
		for j, u := range p.Uploads {
			if j == 0 {
				continue
			}
			tag := uint64(0x52390000 + j)
			entry.expected[tag] = append([]byte(nil), u.Source...)
			entry.ranges[tag] = u.Target
			p.Readbacks = append(p.Readbacks, rendering.SceneReadback{Tag: tag, Source: u.Target, Mode: rendering.SceneReadbackObservation})
			p.Passes[len(p.Passes)-1].AfterBarriers = append(p.Passes[len(p.Passes)-1].AfterBarriers, rendering.SceneBarrier{Resource: u.Target.Resource, Bytes: u.Target.Bytes, SourceStage: rendering.SceneStageAll, SourceAccess: rendering.SceneAccessTransferWrite, TargetStage: rendering.SceneStageTransfer, TargetAccess: rendering.SceneAccessTransferRead})
		}
		p.Completion = o
		o.frames[p.Identity] = entry
		o.packets[p.Identity] = *p
	}
	return packets, nil
}
func (o *r9GPUObserver) CompleteSceneFrame(c rendering.SceneFrameCompletion) {
	if e := o.frames[c.Identity]; e != nil {
		e.seen = true
		e.result = c
	}
	o.renderer.CompleteSceneFrame(c)
}
func (o *r9GPUObserver) SceneFramePresented(f engine.RenderFrame, ok bool) {
	o.renderer.SceneFramePresented(f, ok)
}
func (o *r9GPUObserver) verify(t *testing.T, c v3.CaptureResult) {
	t.Helper()
	if c.Receipt == nil {
		t.Fatal("缺实际完成回执")
	}
	id := r3GPUIdentity(c.Receipt.Identity)
	entry := o.frames[id]
	if entry == nil || !entry.seen || entry.result.Status != rendering.SceneCompletionCompleted || entry.result.Err != nil || entry.result.Identity != id || entry.result.Submission != c.Receipt.Submission || entry.result.Flight.Submission != c.Receipt.Submission || entry.result.Flight.DeviceEpoch != c.Receipt.DeviceEpoch || entry.result.Flight.Slot != c.Receipt.FlightSlot || entry.result.Flight.Count != c.Receipt.FlightCount || c.Receipt.CompletedUTC.IsZero() || c.Receipt.PresentedUTC.IsZero() {
		t.Fatal("实际同包complete/present/flight缺失", entry, c.Receipt)
	}
	seen := map[uint64]bool{}
	for _, r := range entry.result.Results {
		if want, ok := entry.expected[r.Tag]; ok {
			if seen[r.Tag] || r.Source != entry.ranges[r.Tag] || !bytes.Equal(r.Bytes, want) {
				t.Fatal("实际fence上传字段读回与冻结页不同", r.Tag)
			}
			seen[r.Tag] = true
		}
	}
	if len(seen) != len(entry.expected) {
		t.Fatal("实际上传观测读回不全")
	}
}

type r9GPUSide struct {
	h                *gpuHarness
	observer         *r9GPUObserver
	target           rendering.SceneResourceRef
	requests, probes int
}

func (s *r9GPUSide) prepare(t *testing.T) {
	t.Helper()
	st := s.h.renderer.Status()
	s.h.sample = max(s.h.sample, st.ReadySampleSerial) + 1
	if e := s.h.renderer.PrepareModelFrame(v3.ModelFrameInput{DocID: st.DocID, SimulationRevision: st.DesiredSimulationRevision, SampleSerial: s.h.sample, Times: gpuClassicTimes{s.h.initial.Models, s.h.frameMS}}); e != nil {
		t.Fatal(e)
	}
}
func (s *r9GPUSide) probe(t *testing.T, name string) {
	t.Helper()
	h := s.h
	h.host.SetSceneFrameSource(nil)
	defer h.host.SetSceneFrameSource(s.observer)
	h.device.WaitForSceneTeardown()
	if e := h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 128, 96)
	instance := h.host.Window.GpuInstance
	if e := h.device.LogicalDevice.RemakeSwapChain(h.host.Window, instance, h.device); e != nil {
		t.Fatal(e)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || len(chain.Images) < 3 || chain.Extent.Width() != 128 || chain.Extent.Height() != 96 {
		t.Fatal("独立probe缺实际128x96三flight交换链")
	}
	directory, e := rendering.NewSceneResourceOwner(h.device)
	if e != nil {
		t.Fatal(e)
	}
	defer directory.Destroy()
	s.prepare(t)
	st := h.renderer.Status()
	p := &r6GPUReadinessProbe{renderer: h.renderer, directory: directory, want: st}
	h.host.SetSceneFrameSource(p)
	h.host.Render()
	if e = h.host.SceneFrameError(); e != nil {
		t.Fatal(e)
	}
	h.device.WaitForSceneTeardown()
	if e = h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	c := p.completion
	r := h.renderer.Status().LastPresented
	if p.err != nil || p.captured != 1 || p.completions != 1 || p.presentations != 1 || !p.presented || c.Status != rendering.SceneCompletionCompleted || c.Err != nil || c.Identity != p.identity || c.Submission == 0 || c.Flight.Submission != c.Submission || c.Flight.Count < 3 || c.Flight.Slot >= c.Flight.Count || r == nil || r3GPUIdentity(r.Identity) != p.identity || r.Submission != c.Submission || r.CompletedUTC.IsZero() || r.PresentedUTC.IsZero() {
		t.Fatal("独立无图probe缺实际新包双门", name, p.err, c, r)
	}
	s.target = p.target
	s.probes++
	t.Logf("R9独立probe %s identity=%+v target=%+v flight=%+v；不计图像复制", name, p.identity, p.target, c.Flight)
}
func (s *r9GPUSide) request(t *testing.T, name string) string {
	t.Helper()
	st := s.h.renderer.Status()
	id := fmt.Sprintf("R9-%s-%d-%d", name, st.Scene, st.AppliedRevision)
	if e := s.h.renderer.RequestCapture(v3.CaptureRequest{ID: id, DocID: st.DocID, Revision: st.AppliedRevision, CameraRevision: st.View.Revision, EnvironmentRevision: st.EnvironmentRevision, SimulationRevision: st.DesiredSimulationRevision}); e != nil {
		t.Fatal(e)
	}
	s.requests++
	return id
}
func r9GPUCheckPixels(t *testing.T, c v3.CaptureResult, rev int) {
	t.Helper()
	fg, bg := [4]byte{82, 128, 155, 135}, [4]byte{20, 40, 80, 255}
	for _, p := range []struct {
		x, y   int
		inside bool
	}{{64, 22, true}, {32, 29, rev == 3 || rev == 5 || rev == 7}, {64, 18, rev != 7}, {64, 31, rev == 7}, {112, 80, false}} {
		want := bg
		if p.inside {
			want = fg
		}
		r5GPUAssertPixel(t, fmt.Sprint("R9预声明阶段", rev), c, p.x, p.y, want, 2)
	}
}
func (s *r9GPUSide) capture(t *testing.T, name string, rev int) v3.CaptureResult {
	t.Helper()
	h := s.h
	id := s.request(t, name)
	h.host.SetSceneFrameSource(s.observer)
	for i := 0; i < 64; i++ {
		s.prepare(t)
		h.host.Render()
		if e := h.host.SceneFrameError(); e != nil {
			t.Fatal(e)
		}
		if e := h.device.PollSceneCompletions(); e != nil {
			t.Fatal(e)
		}
		c, ok := h.renderer.CaptureResult(id)
		if !ok || c.State == v3.CaptureFailed {
			t.Fatal("真实捕获失败", c.Error)
		}
		if c.State != v3.CaptureCompleted {
			continue
		}
		r9GPUCheckCapture(t, s, c, rev)
		h.renderer.ReleaseCapture(id)
		return c
	}
	t.Fatal("实际捕获超过有界64轮")
	return v3.CaptureResult{}
}
func r9GPUCheckCapture(t *testing.T, s *r9GPUSide, c v3.CaptureResult, rev int) {
	t.Helper()
	s.observer.verify(t, c)
	st := s.h.renderer.Status()
	r := c.Receipt
	if c.Width != 128 || c.Height != 96 || len(c.RGBA) != 128*96*4 || r.Identity.DocID != r9GPUDoc || r.Identity.Revision != uint64(rev) || r.Identity.Scene != st.Scene || r.Identity.CameraRevision != st.View.Revision || r.Identity.EnvironmentRevision != st.EnvironmentRevision || r.CliffSampleHash == (v3.AssetKey{}) || r.TerrainDerivedHash == (v3.AssetKey{}) || r.DeviceEpoch == 0 || r.FlightCount != uint32(len(s.h.device.LogicalDevice.SwapChain.Images)) {
		t.Fatal("真实完成尺寸/状态/资源/identity不全", r)
	}
	if r.Identity.SimulationRevision != st.DesiredSimulationRevision || st.LastPresented == nil || st.LastPresented.Identity.DocID != r9GPUDoc || st.LastPresented.Identity.Scene != st.Scene || st.LastPresented.Identity.Revision != uint64(rev) || st.LastPresented.Identity.CameraRevision != r.Identity.CameraRevision || st.LastPresented.Identity.EnvironmentRevision != r.Identity.EnvironmentRevision || st.LastPresented.Identity.SimulationRevision != r.Identity.SimulationRevision || st.LastPresented.Identity.SampleSerial < r.Identity.SampleSerial || st.LastPresented.DeviceEpoch != r.DeviceEpoch || st.LastPresented.Submission < r.Submission {
		t.Fatal("当前呈现头不是本次完整作者/相机/环境/模拟身份", st.LastPresented, r)
	}
	packet := s.observer.packets[r3GPUIdentity(r.Identity)]
	runs := 0
	for _, pass := range packet.Passes {
		if pass.Target != packet.PresentTarget {
			t.Fatal("pass/呈现target不一致")
		}
		for _, run := range pass.Runs {
			if run.PushBytes != 32 {
				continue
			}
			runs++
			at := int(run.PushOffset)
			if at+32 > len(pass.Push) || binary.LittleEndian.Uint32(pass.Push[at:]) != 127 || binary.LittleEndian.Uint32(pass.Push[at+4:]) != 0xffffffff || run.IndexCount != 3 {
				t.Fatal("实际专用default7f/白材质/原triangle count不符")
			}
		}
	}
	if runs != 4 || st.Cliffs.Slots != 2 || st.Cliffs.Nodes != 2 || st.Cliffs.Layers != 4 || st.Cliffs.PrimitiveRuns != 4 || st.Cliffs.ShadeRuns != 0 || st.Cliffs.NormalRuns != 0 {
		t.Fatal("本图实际必须两runtime/一GEOS/两层，无receiver或辅助线", runs, st.Cliffs)
	}
	r9GPUCheckPixels(t, c, rev)
	t.Logf("R9图像复制request=%d stage=%s identity=%+v flight=%d/%d epoch=%d", s.requests, c.ID, r.Identity, r.FlightSlot, r.FlightCount, r.DeviceEpoch)
}
func r9GPUApply(t *testing.T, s *r9GPUSide, doc *editdoc.Document, d editdoc.ChangeSet, rev int) v3.ChangeSet {
	t.Helper()
	view, e := doc.ReadTerrain(uint64(rev), [4]int{0, 0, 8, 8})
	if e != nil || !reflect.DeepEqual(view.Points, r9GPUExpected(rev)) {
		t.Fatal("真实作者完整81点不同于事前阶段", rev, e)
	}
	before, after := r9GPUExpected(rev-1), r9GPUExpected(rev)
	var want []editdoc.TerrainPointChange
	for i, p := range before {
		if p != after[i] {
			want = append(want, editdoc.TerrainPointChange{X: i % 9, Y: i / 9, Before: p, After: after[i]})
		}
	}
	if d.DocID != r9GPUDoc || d.BaseRevision != uint64(rev-1) || d.Revision != uint64(rev) || d.Noop || d.Replayed || !reflect.DeepEqual(d.Points, want) {
		t.Fatal("真实作者完整delta非预声明阶段", d)
	}
	out := v3.ChangeSet{DocID: d.DocID, BaseRevision: d.BaseRevision, Revision: d.Revision, TerrainChanges: v3.TerrainChangeHeightLow14}
	for _, p := range d.Points {
		out.Terrain = append(out.Terrain, v3.TerrainPointChange{Index: uint32(p.Y*9 + p.X), Before: p.Before, After: p.After})
	}
	for _, c := range d.DirtyChunks {
		var m v3.DirtyMask
		for _, pair := range []struct {
			a editdoc.DirtyMask
			b v3.DirtyMask
		}{{editdoc.DirtyGeometry, v3.DirtyGeometry | v3.DirtyNormals | v3.DirtyShadeReceiver}, {editdoc.DirtyCliff, v3.DirtyCliff}, {editdoc.DirtyWater, v3.DirtyWater}, {editdoc.DirtyBounds, v3.DirtyBounds}, {editdoc.DirtyGroundedObjects, v3.DirtyGroundedObjects}} {
			if c.Mask&pair.a != 0 {
				m |= pair.b
			}
		}
		if m != 0 {
			out.Dirty = append(out.Dirty, v3.DirtyChunk{X: uint32(c.X), Y: uint32(c.Y), Mask: m})
		}
	}
	if e = s.h.renderer.Apply(out); e != nil {
		t.Fatal("真实作者到B Apply失败", e)
	}
	r9GPUCheckGeometry(t, s.h.renderer, rev)
	return out
}
func r9GPUCheckGeometry(t *testing.T, r *v3.Renderer, rev int) {
	t.Helper()
	chunks, e := r.TerrainState().ExportChunks([]cliff.ChunkID{0})
	if e != nil || len(chunks) != 1 || len(chunks[0].Slots) != 2 {
		t.Fatal("真实特殊源槽缺失", e)
	}
	for _, slot := range chunks[0].Slots {
		if len(slot.Nodes) != 1 {
			t.Fatal("本小GPU必须1GEOS")
		}
		node := slot.Nodes[0]
		if len(node.Position) != 3 || len(node.Materials) != 2 || node.Materials[0].CoordID != 0 || node.Materials[1].CoordID != 1 || !reflect.DeepEqual(node.Primitives[0].Indices, []uint16{0, 2, 1}) {
			t.Fatal("本图原PVTX021/两层UV未进入真实源")
		}
		for i := 0; i < 3; i++ {
			for a := 0; a < 3; a++ {
				if math.Float32bits(node.Position[i][a]) != r9GPUPositionBits[rev-1][i][a] || math.Float32bits(node.Normal[i][a]) != r9GPUNormalBits[rev-1][i][a] {
					t.Fatal("实际特殊顶点不同于A独立逐位期望", rev, i, a)
				}
			}
		}
	}
}
func r9GPUAssertRestore(t *testing.T, r *v3.Renderer, warm cliff.StateInfo, base v3.CliffRecoveryInfo) {
	t.Helper()
	st := r.Status()
	if st.DocID != r9GPUDoc || st.AppliedRevision != 7 || st.CliffUpdate.RestoreRevision != 3 || st.CliffUpdate.ReplayCount != 4 || st.ShadowRestoreRevision != 3 || st.ShadowReplayCount != 4 || st.LastError != nil || st.Closed || r.TerrainState().Info() != warm || v3.AssetKey(warm.Key) == base.StateKey {
		t.Fatal("必须实际CP3四尾到7，不能冒终态冷建", st.CliffUpdate, st.ShadowRestoreRevision, st.ShadowReplayCount)
	}
}

func TestR9SpecialActualVulkanDeltaRecoveryAndLifetime(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Fatal("R9唯一实际GPU主必须明确启用，禁止skip")
	}
	doc, definition, height, raw := r9GPUAuthor(t)
	input := r9GPUInput(t, doc, definition, height, raw)
	h := startGPUScene(t, input)
	r6GPUResize(t, h, 128, 96)
	h.view = v3.ViewState{Revision: h.view.Revision + 1, Width: 128, Height: 96, Clear: [4]float32{20.0 / 255, 40.0 / 255, 80.0 / 255, 1}, View: [16]float32{0: -1, 5: -.6, 6: .8, 9: -.8, 10: -.6, 12: 516, 13: 380, 14: -1600, 15: 1}, Projection: [16]float32{0: 1.0 / 512, 5: -1.0 / 384, 10: -1.0 / 4000, 15: 1}, NativeCamera: mdx.ClassicCamera{Present: true, Eye: [3]float32{516, -656, 1508}, Direction: [3]float32{0, .6, -.8}}}
	if e := h.renderer.SetView(h.view); e != nil {
		t.Fatal(e)
	}
	s := &r9GPUSide{h: h, observer: r9GPUNewObserver(h.renderer)}
	h.host.SetSceneFrameSource(s.observer)
	t.Cleanup(func() {
		h.host.SetSceneFrameSource(nil)
		if e := h.renderer.Close(); e != nil {
			t.Error(e)
		}
	})
	t.Log("事前冻结r1 fc50af3b…：PVTX021/default7f；1GEOS/两层/两实例；五点I64,22/R32,29/S64,18/T64,31/B112,80；FG82,128,155,135/BG20,40,80,255±2；6请求/2独立无图probe")
	s.probe(t, "初次ready")
	r9GPUCheckGeometry(t, h.renderer, 1)
	s.capture(t, "C1-cold", 1)
	for i, p := range [][2]int{{3, 2}, {7, 2}} {
		d, e := doc.Apply(r9GPUMeta(doc, fmt.Sprint("P", i+1)), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{p[0], p[1], p[0], p[1]}, DeltaRaw: 256}}})
		if e != nil {
			t.Fatal(e)
		}
		r9GPUApply(t, s, doc, d, i+2)
	}
	if h.renderer.Status().CliffUpdate.ReverseVisits == 0 {
		t.Fatal("P2 footprint外依赖没有实际ValueReverse")
	}
	shadow, e := h.renderer.ExportFixedShadowState()
	if e != nil {
		t.Fatal(e)
	}
	model, e := h.renderer.ExportModelState()
	if e != nil {
		t.Fatal(e)
	}
	cp, e := h.renderer.ExportCliffRecoveryState()
	if e != nil {
		t.Fatal(e)
	}
	baseModel, baseCP, baseShadow := model.Info(), cp.Info(), shadow.Integrity
	cp3Derived := v3.AssetKey(h.renderer.TerrainState().Info().DerivedKey)
	if baseModel.Revision != 3 || baseCP.Revision != 3 || shadow.Revision != 3 {
		t.Fatal("三CP必须同实际base3")
	}
	if baseModel.LastSampleSerial == 0 || input.Cliffs.Profile.BaseFlags != 127 || input.Cliffs.Profile.MaterialARGB != 0xffffffff {
		t.Fatal("原样本基底/default7f输入不完整")
	}
	oldID := s.request(t, "C2-held-rev3")
	s.prepare(t)
	packets, e := s.observer.CaptureSceneFrame(engine.RenderFrame{Width: 128, Height: 96})
	if e != nil || len(packets) != 1 || len(packets[0].ImageReadbacks) != 1 {
		t.Fatal("C2未真实冻结readback包", e)
	}
	held := packets[0]
	owned := true
	defer func() {
		if owned {
			held.Lease.Release()
		}
	}()
	push := append([]byte(nil), held.Passes[0].Push...)
	upload := append([]byte(nil), held.Uploads[1].Source...)
	var tail []v3.ChangeSet
	var redo, latest v3.CaptureResult
	for rev := 4; rev <= 7; rev++ {
		var d editdoc.ChangeSet
		var err error
		switch rev {
		case 4:
			d, err = doc.Undo(r9GPUMeta(doc, "UndoP2"))
		case 5:
			d, err = doc.Redo(r9GPUMeta(doc, "RedoP2"))
		case 6:
			d, err = doc.Apply(r9GPUMeta(doc, "P3"), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{3, 1, 3, 1}, DeltaRaw: 128}}})
		case 7:
			d, err = doc.Apply(r9GPUMeta(doc, "P1again"), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{3, 2, 3, 2}, DeltaRaw: 128}}})
		}
		if err != nil {
			t.Fatal(err)
		}
		tail = append(tail, r9GPUApply(t, s, doc, d, rev))
		if rev != 6 {
			latest = s.capture(t, fmt.Sprint("C-stage", rev), rev)
			if rev == 5 {
				redo = latest
			}
		}
	}
	if s.requests != 5 || len(tail) != 4 || bytes.Equal(latest.RGBA, redo.RGBA) || !bytes.Equal(push, held.Passes[0].Push) || !bytes.Equal(upload, held.Uploads[1].Source) {
		t.Fatal("final7没有实际区别CP3或旧冻结页被改")
	}
	// 真实旧包晚提交；其observer永久绑定旧renderer，不经可变harness指针。
	h.device.WaitForSceneTeardown()
	if e = h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	savedLatest := *h.renderer.Status().LastPresented
	h.host.SetSceneFrameSource(&oldPacketSource{renderer: h.renderer, packet: held})
	h.host.Render()
	if e = h.host.SceneFrameError(); e != nil {
		t.Fatal(e)
	}
	h.device.WaitForSceneTeardown()
	if e = h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	late, ok := h.renderer.CaptureResult(oldID)
	if !ok || late.State != v3.CaptureCompleted || late.Receipt == nil || late.Receipt.Identity.Token != held.Identity.Token || late.Receipt.TerrainDerivedHash != cp3Derived || late.Receipt.CliffSampleHash == (v3.AssetKey{}) || late.Receipt.CliffSampleHash == latest.Receipt.CliffSampleHash || late.Receipt.Submission <= latest.Receipt.Submission || !bytes.Equal(late.RGBA, redo.RGBA) {
		t.Fatal("C2旧geometry/refs/hash/图像未保原rev3", late)
	}
	s.observer.verify(t, late)
	r9GPUCheckPixels(t, late, 3)
	if got := h.renderer.Status().LastPresented; got == nil || *got != savedLatest {
		t.Fatal("旧完成倒退final7呈现")
	}
	held.Lease.Release()
	owned = false
	h.renderer.ReleaseCapture(oldID)
	warm := h.renderer.TerrainState().Info()
	oldRenderer, oldObserver, oldTarget := h.renderer, s.observer, s.target
	oldPacket := oldObserver.packets[r3GPUIdentity(latest.Receipt.Identity)]
	fresh := input
	fresh.Revision = 7
	fresh.Terrain.Points = r9GPUExpected(7)
	fresh.FixedShadowState = &shadow
	fresh.ModelRecovery = model
	fresh.CliffRecovery = cp
	fresh.PendingShadowChanges = tail
	fresh.PendingCliffChanges = tail
	for _, badTail := range [][]v3.ChangeSet{nil, tail[3:]} {
		bad := fresh
		bad.PendingShadowChanges = badTail
		bad.PendingCliffChanges = badTail
		negative, err := v3.New(h.device, 901)
		if err != nil {
			t.Fatal(err)
		}
		if err = negative.SetView(h.view); err != nil {
			t.Fatal(err)
		}
		if err = negative.Open(bad); !errors.Is(err, v3.ErrConflict) {
			t.Fatal("缺tail应ErrConflict", err)
		}
		if err = negative.Close(); err != nil {
			t.Fatal(err)
		}
	}
	h.host.SetSceneFrameSource(nil)
	h.device.WaitForSceneTeardown()
	if e = h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	if e = oldRenderer.Close(); e != nil {
		t.Fatal(e)
	}
	// Scene按真实构造值，特意允许同901；不靠虚造Scene/epoch递增证明owner。
	r, e := v3.New(h.device, 901)
	if e != nil {
		t.Fatal(e)
	}
	h.renderer = r
	h.initial = fresh
	h.sample = baseModel.LastSampleSerial
	if e = r.SetView(h.view); e != nil {
		t.Fatal(e)
	}
	if e = r.Open(fresh); e != nil {
		t.Fatal(e)
	}
	s.observer = r9GPUNewObserver(r)
	if !oldRenderer.Status().Closed || oldObserver.renderer != oldRenderer || s.observer.renderer != r || r == oldRenderer {
		t.Fatal("fresh owner/固定observer未更换")
	}
	r9GPUAssertRestore(t, r, warm, baseCP)
	before, e := r.ExportModelState()
	if e != nil || before.Info().LastSampleSerial != baseModel.LastSampleSerial {
		t.Fatal("Open未沿原样本基底")
	}
	s.probe(t, "fresh同device-ready")
	if s.target == oldTarget || s.target.Epoch != oldTarget.Epoch || s.target.Epoch != latest.Receipt.DeviceEpoch {
		t.Fatal("fresh必须不同完整target Ref、同device epoch")
	}
	restored := s.capture(t, "C6-restored7", 7)
	r9GPUAssertRestore(t, r, warm, baseCP)
	newPacket := s.observer.packets[r3GPUIdentity(restored.Receipt.Identity)]
	if newPacket.PresentTarget != s.target || newPacket.Uploads[0].Target.Resource == oldPacket.Uploads[0].Target.Resource || restored.Receipt.DeviceEpoch != latest.Receipt.DeviceEpoch || restored.Receipt.Identity.Scene != 901 || restored.Receipt.Identity.SampleSerial <= baseModel.LastSampleSerial || !bytes.Equal(restored.RGBA, latest.RGBA) || restored.Receipt.CliffSampleHash != latest.Receipt.CliffSampleHash || restored.Receipt.TerrainDerivedHash != latest.Receipt.TerrainDerivedHash {
		t.Fatal("fresh真实资源/完整热恢复结果不同")
	}
	result, e := r.ExportCliffRecoveryState()
	if e != nil || result.Info().Revision != 7 || cp.Info() != baseCP || model.Info() != baseModel || shadow.Integrity != baseShadow {
		t.Fatal("恢复输入三CP被消耗/结果非7")
	}
	resultShadow, e := r.ExportFixedShadowState()
	if e != nil {
		t.Fatal(e)
	}
	resultModel, e := r.ExportModelState()
	if e != nil || resultShadow.Revision != 7 || resultModel.Info().Revision != 7 || resultModel.Info().LastSampleSerial <= baseModel.LastSampleSerial {
		t.Fatal("恢复结果shadow/model CP必须实际7并推进样本", e)
	}
	counts := r8GPUCounts{flights: map[uint32]int{}, copyFlights: map[uint32]int{}}
	for _, o := range []*r9GPUObserver{oldObserver, s.observer} {
		for id, entry := range o.frames {
			if !entry.seen || entry.result.Status != rendering.SceneCompletionCompleted {
				continue
			}
			if entry.result.Err != nil {
				t.Fatal(entry.result.Err)
			}
			f := entry.result.Flight
			if f.DeviceEpoch != latest.Receipt.DeviceEpoch || f.Count < 3 || f.Slot >= f.Count {
				t.Fatal("真实flight身份不同")
			}
			counts.completed++
			counts.flights[f.Slot]++
			p := o.packets[id]
			if len(p.ImageReadbacks) == 0 {
				counts.withoutCopy++
				continue
			}
			if len(p.ImageReadbacks) != 1 {
				t.Fatal("每请求必须唯一image copy")
			}
			request := p.ImageReadbacks[0]
			actual := 0
			for _, got := range entry.result.Results {
				if got.Image.Valid() {
					if got.Image != request.Source || got.Tag != request.Tag || got.Width != 128 || got.Height != 96 || len(got.Bytes) != 128*96*4 {
						t.Fatal("image copy请求与真实fence结果不同")
					}
					actual++
				}
			}
			if actual != 1 {
				t.Fatal("请求登记不能冒真实copy")
			}
			counts.copies++
			counts.copyFlights[f.Slot]++
		}
	}
	if s.requests != 6 || s.probes != 2 || counts.copies != 6 || len(counts.copyFlights) < 3 {
		t.Fatal("固定6复制/2独立probe/三flight缺失", s.requests, s.probes, counts)
	}
	t.Logf("R9实际复制=%d slots=%v；observer完成=%d slots=%v（无复制%d）；独立probe=%d；restore=%d replay=%d", counts.copies, counts.copyFlights, counts.completed, counts.flights, counts.withoutCopy, s.probes, r.Status().CliffUpdate.RestoreRevision, r.Status().CliffUpdate.ReplayCount)
}

// 原始输入与逐点bits在首次产品运行前冻结，运行时不依赖tmp文件。
const r9GPUW3EHex = "573345210b0000004c01000000010000005430303001000000434c463009000000090000000000000000000000002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002"
const r9GPUDOOHex = "5733646f080000000b00000000000000000000000300000053503031ffffffff03000000020000004e4f4e45110000000100000001000000535030312a0000000300000002000000"
const r9GPUMDXHex = "4d444c585645525304000000200300005445585318020000000000007370656369616c2d6f7264696e6172792e626c70000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000b0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004d544c534c0000004c00000000000000000000004c415953020000001c000000020000000000000000000000ffffffff000000000000803f1c000000020000000000000001000000ffffffff010000000000803f47454f531101000011010000565254580300000000000043000000c300000000000000430000c0430000000000008043000000c3000000004e524d530300000000000000000000000000803f00000000000000000000803f00000000000000000000803f50545950010000000400000050434e5401000000030000005056545803000000000002000100474e4458030000000000004d544743000000004d415453000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000555641530200000055564253030000000000003e0000003e0000003e0000003e0000003e0000003e55564253030000000000603f0000603f0000603f0000603f0000603f0000603f"

var r9GPUPositionBits = [7][3][3]uint32{
	{{0x43c00000, 0x43800000, 0x00000000}, {0x44600000, 0x437ffffb, 0x00000000}, {0x43bfffff, 0x43000000, 0x00000000}},
	{{0x43c00000, 0x43800000, 0x42800000}, {0x44600000, 0x437ffffb, 0x00000000}, {0x43bfffff, 0x43000000, 0x00000000}},
	{{0x43c00000, 0x43800000, 0x42800000}, {0x44600000, 0x437ffffb, 0x427ffff6}, {0x43bfffff, 0x43000000, 0x00000000}},
	{{0x43c00000, 0x43800000, 0x42800000}, {0x44600000, 0x437ffffb, 0x00000000}, {0x43bfffff, 0x43000000, 0x00000000}},
	{{0x43c00000, 0x43800000, 0x42800000}, {0x44600000, 0x437ffffb, 0x427ffff6}, {0x43bfffff, 0x43000000, 0x00000000}},
	{{0x43c00000, 0x43800000, 0x42800000}, {0x44600000, 0x437ffffb, 0x427ffff6}, {0x43bfffff, 0x43000000, 0x41fffffc}},
	{{0x43c00000, 0x43800000, 0x42c00000}, {0x44600000, 0x437ffffb, 0x427ffff6}, {0x43bfffff, 0x43000000, 0x41fffffc}},
}
var r9GPUNormalBits = [7][3][3]uint32{
	{{0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}},
	{{0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0xbe785b3f, 0x3f785b43}},
	{{0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0xb41b3909, 0x3f800000}, {0x00000000, 0xbe785b3f, 0x3f785b43}},
	{{0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0xbe785b3f, 0x3f785b43}},
	{{0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0xb41b3909, 0x3f800000}, {0x00000000, 0xbe785b3f, 0x3f785b43}},
	{{0x00000000, 0x3dfe05ec, 0x3f7e05ec}, {0x00000000, 0xb41b3909, 0x3f800000}, {0xb2fe05ed, 0xbe785b3f, 0x3f785b43}},
	{{0x00000000, 0x3dfe05ec, 0x3f7e05ec}, {0x00000000, 0xb41b3909, 0x3f800000}, {0xb2fe05ec, 0xbeb3c671, 0x3f6fb345}},
}
