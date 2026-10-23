//go:build windows

package render_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

const r8GPUWidth, r8GPUHeight = 128, 96
const r8GPUColorTolerance = 2
const r8GPUDocID = "R8真实作者到Vulkan独立小图"
const r8GPURulesID = "R8小GPU受信固定配置"

var r8GPUBasePoint = [7]byte{0, 32, 86, 37, 0, 77, 2}

// 全部期望在读回前固定。这里只枚举A独立V01/V04的三种49点正文，不计算DCT或mask。
func r8GPUExpected(mode int) [][7]byte {
	points := make([][7]byte, 49)
	for i := range points {
		points[i] = r8GPUBasePoint
	}
	if mode != 0 {
		points[3*7+3][4] = 0x21
		points[2*7+5][4] = 1
	}
	if mode == 2 {
		points[3*7+3][4] = 1
	}
	return points
}

func r8GPUWorkDir(t *testing.T) string {
	t.Helper()
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		data, readErr := os.ReadFile(filepath.Join(root, "go.mod"))
		if readErr == nil && bytes.Contains(data, []byte("module terrainstudiokaijuv3")) {
			break
		}
		parent := filepath.Dir(root)
		if parent == root {
			t.Fatal("未找到独立V3项目，禁止把GPU作者夹具写到系统临时目录")
		}
		root = parent
	}
	base := filepath.Join(root, "tmp")
	if err := os.MkdirAll(base, 0o755); err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(base, "r8-author-gpu-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// 递归清理之前重新解析绝对目标，限定为本次创建的项目tmp子目录。
		absolute, e := filepath.Abs(dir)
		rel, relErr := filepath.Rel(base, absolute)
		if e != nil || relErr != nil || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) || !strings.HasPrefix(filepath.Base(absolute), "r8-author-gpu-") {
			t.Error("拒绝清理越界的GPU作者夹具目录", dir, e, relErr)
			return
		}
		if err := os.RemoveAll(absolute); err != nil {
			t.Error(err)
		}
	})
	return dir
}

func r8GPUAuthor(t *testing.T) (*editdoc.Document, *kkwerand.Process, []byte) {
	t.Helper()
	dir := r8GPUWorkDir(t)
	ids := [][4]byte{{'T', '0', '0', '0'}, {'T', '1', '1', '1'}}
	terrain := w3e.Terrain{Version: 11, MainTileset: 'L', Custom: 1, GroundIDs: ids, Width: 7, Height: 7, Points: make([]byte, 49*7)}
	for i, p := range r8GPUExpected(0) {
		copy(terrain.Points[i*7:], p[:])
	}
	raw := terrain.Build()
	doodads := doo.File{Version: 8, SubVersion: 11, Special: make([]byte, 8)}
	dooBytes, err := doodads.Build()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "author-input.w3x")
	archive, err := mpq.Create(path, 4096)
	if err != nil {
		t.Fatal("创建真实作者归档", err)
	}
	for _, member := range []struct {
		name string
		data []byte
	}{{"war3map.w3e", raw}, {doo.FileName, dooBytes}} {
		if err := archive.Upsert(member.name, member.data); err != nil {
			_ = archive.Close()
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	process, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	rules := editdoc.BrushRules{ID: r8GPURulesID, MinHeight: -512, MaxHeight: 1280, MaxSlope: 60, SmoothNormal: [2]float32{1, 1}, SmoothReverse: [2]float32{1, 1}, Blight: &editdoc.BlightBrushRules{
		Ground: []editdoc.BlightGroundRule{{ID: ids[0], Present: true, Priority: 5}, {ID: ids[1], Present: true, Priority: 1}}, DCT: editdoc.BuildBlightDCT(5, 10, 15, 5, 20),
	}}
	rules.TextureWeights[0] = 1
	// 本policy只表示事前声明的完整干陆测试域，绝不代替C的实际动态资格合同。
	policy := func(intent editdoc.TerrainIntent) error {
		if len(intent.Points) == 0 && len(intent.DirtyChunks) == 0 && intent.View == nil {
			return nil
		}
		info, e := intent.View.Info()
		if e != nil {
			return e
		}
		if info.DocID != r8GPUDocID || info.Width != 7 || info.Height != 7 || info.BaseRevision == 0 {
			return fmt.Errorf("GPU受信夹具政策身份不同")
		}
		for _, p := range intent.Points {
			before, after, e := intent.View.Point(p.X, p.Y)
			if e != nil {
				return e
			}
			if before != p.Before || after != p.After {
				return fmt.Errorf("GPU夹具不是同一完整候选视图")
			}
		}
		return nil
	}
	doc, err := editdoc.Open(path, editdoc.OpenOptions{DocumentID: r8GPUDocID, WorkDir: dir, BrushRules: &rules, Random: process, TerrainPolicy: policy})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := doc.Close(); err != nil {
			t.Error(err)
		}
	})
	ground := []editdoc.GroundPathingRule{{ID: ids[0], Buildable: 1, Walkable: 1, Flyable: 1}, {ID: ids[1], Buildable: 1, Walkable: 1, Flyable: 1}}
	if err := doc.BindPathingRules(editdoc.PathingRules{DocID: r8GPUDocID, Revision: 1, ID: "R8小GPU完整路径", Ground: ground, Bounds: [4][2]float32{{0, 0}, {768, 0}, {0, 768}, {768, 768}}}); err != nil {
		t.Fatal(err)
	}
	return doc, process, raw
}

func r8GPUFlatLevels(color [4]byte, complete bool) []rendering.TextureMipRGBA {
	var levels []rendering.TextureMipRGBA
	for n := uint32(256); ; n = max(1, n/2) {
		pixels := make([]byte, n*n*4)
		for i := 0; i < len(pixels); i += 4 {
			copy(pixels[i:], color[:])
		}
		levels = append(levels, rendering.TextureMipRGBA{Width: n, Height: n, Pixels: pixels})
		if !complete || n == 1 {
			return levels
		}
	}
}

func r8GPUInput(t *testing.T, doc *editdoc.Document, raw []byte) v3.InitialScene {
	t.Helper()
	seed, err := doc.InitialScene()
	if err != nil {
		t.Fatal(err)
	}
	s := gpuScene()
	s.DocID, s.Revision = seed.DocID, seed.Revision
	s.Models, s.Objects = nil, nil
	s.ModelState.DocID = seed.DocID
	s.Environment.ShowBlight = true
	s.Terrain = v3.TerrainSource{Width: 7, Height: 7, Points: make([][7]byte, 49)}
	for _, id := range seed.Terrain.GroundIDs {
		s.Terrain.GroundTiles = append(s.Terrain.GroundTiles, binary.LittleEndian.Uint32(id[:]))
	}
	if seed.Terrain.Width != 7 || seed.Terrain.Height != 7 || seed.Terrain.CenterX != 0 || seed.Terrain.CenterY != 0 || !reflect.DeepEqual(seed.Terrain.GroundIDs, [][4]byte{{'T', '0', '0', '0'}, {'T', '1', '1', '1'}}) || !bytes.Equal(seed.Terrain.Points, raw[len(raw)-49*7:]) {
		t.Fatal("实际作者冷输入不等于事前小图")
	}
	for i := range s.Terrain.Points {
		copy(s.Terrain.Points[i][:], seed.Terrain.Points[i*7:i*7+7])
	}
	s.Textures, s.Ground = nil, nil
	var catalogBytes uint64 = 4096
	for i, color := range [][4]byte{{20, 40, 80, 255}, {40, 120, 80, 255}} {
		// 根实施澄清r1：ordinary仍单张256原级Clamp；只有blight传完整0E mip链。
		levels := r8GPUFlatLevels(color, false)
		key := v3.AssetKey(sha256.Sum256(append([]byte(fmt.Sprintf("R8普通槽%d/", i)), levels[0].Pixels...)))
		s.Textures = append(s.Textures, v3.TextureAsset{Key: key, Sampling: v3.SamplingNativeGroundSingleLevel, Levels: levels})
		s.Ground = append(s.Ground, v3.GroundTexture{TileID: s.Terrain.GroundTiles[i], Texture: key, Columns: 4})
		catalogBytes += uint64(len(levels[0].Pixels))
	}
	levels := r8GPUFlatLevels([4]byte{255, 0, 0, 128}, true)
	var material bytes.Buffer
	material.WriteString("R8真实作者独立恒色荒芜完整mip")
	for _, level := range levels {
		_ = binary.Write(&material, binary.LittleEndian, level.Width)
		_ = binary.Write(&material, binary.LittleEndian, level.Height)
		material.Write(level.Pixels)
		catalogBytes += uint64(len(level.Pixels))
	}
	key := v3.AssetKey(sha256.Sum256(material.Bytes()))
	s.Textures = append(s.Textures, v3.TextureAsset{Key: key, Sampling: v3.SamplingNativeBlight, NativeSamplerFlags: 14, Levels: levels})
	layout, err := cliff.CompileLayout(cliff.GridInput{Width: 7, Height: 7})
	if err != nil {
		t.Fatal(err)
	}
	snapshot := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: s.DocID, Revision: 1, SourceSHA: sha256.Sum256(raw)}, View: terrainR7GPUView(s.Terrain)}
	ids := []cliff.FourCC{{'T', '0', '0', '0'}, {'T', '1', '1', '1'}}
	surface, err := cliff.CompileSurface(cliff.SurfaceInput{Layout: layout, Snapshot: snapshot, GroundIDs: ids, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}})
	if err != nil {
		t.Fatal(err)
	}
	profile := v3.DefaultBlightProfile(s.GroundProfile)
	binding := v3.BlightTextureBinding{Texture: key, SourceKey: v3.LogicalSourceKey(sha256.Sum256(append([]byte("R8小图blight源/"), material.Bytes()...))), NativeSamplerFlags: 14}
	resource, err := v3.BlightResourceKey(binding, v3.BlightOrdinary, false, profile)
	if err != nil {
		t.Fatal(err)
	}
	definition, err := blight.CompileDefinition(blight.DefinitionInput{ResourceKey: resource, UVQualityCache: 0})
	if err != nil {
		t.Fatal(err)
	}
	state, err := blight.CompileCold(blight.ColdInput{Definition: definition, Ground: snapshot, Surface: surface, Limits: blight.Limits{MaxPoints: 49, MaxQuads: 36, MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}})
	if err != nil {
		t.Fatal(err)
	}
	s.Blight = &v3.BlightSource{Definition: definition, State: state, Texture: binding, Outcome: v3.BlightOrdinary, Profile: profile}
	s.Cliffs = &v3.CliffSource{Key: v3.AssetKey(sha256.Sum256(append([]byte("R8小图固定目录/"), raw...))), State: surface, ColdCatalogBytes: catalogBytes, Profile: v3.DefaultCliffProfile(), RuntimeGround: append([]v3.GroundTexture(nil), s.Ground...), RuntimeGroundObjects: []cliff.TextureObjectKey{{1, 248}, {2, 248}}}
	return s
}

func r8GPUMeta(doc *editdoc.Document, name string) editdoc.Meta {
	return editdoc.Meta{CommandID: name, ExpectedRevision: doc.State().Revision}
}

func r8GPUStroke(t *testing.T, doc *editdoc.Document, name string, clear bool) editdoc.ChangeSet {
	t.Helper()
	begin, err := doc.BeginBrush(r8GPUMeta(doc, name+"-begin"), editdoc.BrushBegin{StrokeID: name, Tool: editdoc.BrushBlight, Size: 1, Shape: editdoc.BrushSquare, RulesID: r8GPURulesID})
	if err != nil || !begin.Change.Noop {
		t.Fatal("真实作者Begin失败或伪造revision", err)
	}
	stamp, err := doc.StampBrush(r8GPUMeta(doc, name+"-stamp"), editdoc.BrushStamp{StrokeID: name, Sequence: 1, World: [2]float64{384, 384}, Shift: clear})
	if err != nil {
		t.Fatal("真实作者Stamp", err)
	}
	end, err := doc.EndBrush(r8GPUMeta(doc, name+"-end"), editdoc.BrushEnd{StrokeID: name, LastSequence: 1})
	if err != nil || !end.Change.Noop || !end.Ended {
		t.Fatal("真实作者End失败或多推进作者版本", err)
	}
	return stamp.Change
}

func r8GPUReadAuthor(t *testing.T, doc *editdoc.Document, revision uint64, mode int) [][7]byte {
	t.Helper()
	view, err := doc.ReadTerrain(revision, [4]int{0, 0, 6, 6})
	if err != nil || view.DocID != r8GPUDocID || view.Revision != revision || view.Width != 7 || view.Height != 7 || !reflect.DeepEqual(view.Points, r8GPUExpected(mode)) {
		t.Fatal("真实作者49点完整7B不等于事前V01/V04", revision, mode, err, view.Points)
	}
	return view.Points
}

// 本适配只运输既知GroundMaterial和字段；不复制C分类/palette/动态资格算法。
func r8GPUApply(t *testing.T, side *r6GPUSide, doc *editdoc.Document, d editdoc.ChangeSet, previous, next int) v3.ChangeSet {
	t.Helper()
	before, after := r8GPUExpected(previous), r8GPUExpected(next)
	var want []editdoc.TerrainPointChange
	for i, p := range before {
		if p != after[i] {
			want = append(want, editdoc.TerrainPointChange{X: i % 7, Y: i / 7, Before: p, After: after[i]})
		}
	}
	if d.Noop || d.Replayed || d.DocID != r8GPUDocID || d.BaseRevision != side.h.renderer.Status().AppliedRevision || d.Revision != d.BaseRevision+1 || !reflect.DeepEqual(d.Points, want) {
		t.Fatal("真实作者净delta不是独立字面前后态", d)
	}
	r8GPUReadAuthor(t, doc, d.Revision, next)
	out := v3.ChangeSet{DocID: d.DocID, BaseRevision: d.BaseRevision, Revision: d.Revision, TerrainChanges: v3.TerrainChangeGroundMaterial}
	for _, p := range d.Points {
		out.Terrain = append(out.Terrain, v3.TerrainPointChange{Index: uint32(p.Y*7 + p.X), Before: p.Before, After: p.After})
	}
	for _, chunk := range d.DirtyChunks {
		const expected = editdoc.DirtyGroundMaterial | editdoc.DirtyGroundedObjects | editdoc.DirtyPathing
		if chunk.Mask&^expected != 0 {
			t.Fatal("纯作者材质delta伪造其它派生域", chunk)
		}
		var mask v3.DirtyMask
		if chunk.Mask&editdoc.DirtyGroundMaterial != 0 {
			mask |= v3.DirtyGroundMaterial
		}
		if chunk.Mask&editdoc.DirtyGroundedObjects != 0 {
			mask |= v3.DirtyGroundedObjects
		}
		if mask != 0 {
			out.Dirty = append(out.Dirty, v3.DirtyChunk{X: uint32(chunk.X), Y: uint32(chunk.Y), Mask: mask})
		}
	}
	if len(out.Dirty) == 0 {
		t.Fatal("真实作者delta缺局部dirty")
	}
	if err := side.h.renderer.Apply(out); err != nil {
		t.Fatal("完整作者delta到实际B Apply失败", err)
	}
	return out
}

func r8GPUCapture(t *testing.T, side *r6GPUSide, name string, mode int, requests *int) v3.CaptureResult {
	t.Helper()
	*requests = *requests + 1
	capture := r7GPUCapture(t, side, name)
	st := side.h.renderer.Status()
	if capture.Receipt.Identity.Scene != st.Scene || capture.Receipt.Identity.Revision != st.AppliedRevision || st.LastPresented == nil || st.LastPresented.Identity.DocID != capture.Receipt.Identity.DocID || st.LastPresented.Identity.Scene != st.Scene || st.LastPresented.Identity.Revision != st.AppliedRevision || st.LastPresented.Identity.CameraRevision != capture.Receipt.Identity.CameraRevision || st.LastPresented.Identity.EnvironmentRevision != capture.Receipt.Identity.EnvironmentRevision || st.LastPresented.Identity.SimulationRevision != capture.Receipt.Identity.SimulationRevision || st.LastPresented.Identity.ViewEpoch != capture.Receipt.Identity.ViewEpoch || st.LastPresented.Identity.SampleSerial < capture.Receipt.Identity.SampleSerial || st.LastPresented.Submission < capture.Receipt.Submission || st.LastPresented.DeviceEpoch != capture.Receipt.DeviceEpoch {
		t.Fatal("作者画面缺当前source成功完成/呈现双门", capture.Receipt, st.LastPresented)
	}
	center, neighbor := [4]byte{20, 40, 80, 255}, [4]byte{20, 40, 80, 255}
	if mode != 0 {
		center, neighbor = [4]byte{148, 60, 40, 191}, [4]byte{40, 120, 80, 255}
	}
	if mode == 2 {
		center = neighbor
	}
	// 固定PV推出(72,40)/(40,24)/(104,88)，不用实际geometry或readback选控点。
	for _, point := range []struct {
		x, y int
		want [4]byte
	}{{72, 40, center}, {40, 24, neighbor}, {104, 88, [4]byte{20, 40, 80, 255}}} {
		r5GPUAssertPixel(t, name, capture, point.x, point.y, point.want, r8GPUColorTolerance)
	}
	t.Logf("R8图像捕获 name=%s request=%d revision=%d identity=%+v submission=%d device=%d flight=%d/%d blight=%x", name, *requests, st.AppliedRevision, capture.Receipt.Identity, capture.Receipt.Submission, capture.Receipt.DeviceEpoch, capture.Receipt.FlightSlot, capture.Receipt.FlightCount, capture.Receipt.BlightSampleHash)
	return capture
}

type r8GPUCounts struct {
	completed, copies, withoutCopy int
	flights, copyFlights           map[uint32]int
}

func r8GPUCountObserved(t *testing.T, observer *r3GPUObserver, counts *r8GPUCounts) {
	t.Helper()
	for id, entry := range observer.frames {
		if !entry.seen || entry.result.Status != rendering.SceneCompletionCompleted {
			continue
		}
		if entry.result.Err != nil {
			t.Fatal("R8实际observer完成错误", entry.result.Err)
		}
		counts.completed++
		counts.flights[entry.result.Flight.Slot]++
		packet := observer.packets[id]
		if len(packet.ImageReadbacks) > 0 {
			if len(packet.ImageReadbacks) != 1 {
				t.Fatal("每次捕获应只有一份实际图像复制")
			}
			request := packet.ImageReadbacks[0]
			actual := 0
			for _, result := range entry.result.Results {
				if result.Image.Valid() {
					if result.Image != request.Source || result.Tag != request.Tag || result.Width != r8GPUWidth || result.Height != r8GPUHeight || len(result.Bytes) != r8GPUWidth*r8GPUHeight*4 {
						t.Fatal("实际完成图像不等于该冻结包的复制请求", result.Image, result.Tag)
					}
					actual++
				}
			}
			if actual != 1 {
				t.Fatal("不能把请求登记当作真实图像复制完成", actual)
			}
			counts.copies++
			counts.copyFlights[entry.result.Flight.Slot]++
		} else {
			counts.withoutCopy++
		}
	}
}

func r8GPUAssertRestore(t *testing.T, r *v3.Renderer, base v3.CliffRecoveryInfo, want cliff.StateInfo) {
	t.Helper()
	st := r.Status()
	info := r.TerrainState().Info()
	if st.DocID != r8GPUDocID || st.AppliedRevision != 7 || st.CliffUpdate.RestoreRevision != 3 || st.CliffUpdate.ReplayCount != 4 || st.ShadowRestoreRevision != 3 || st.ShadowReplayCount != 4 || st.LastError != nil || st.Closed || info != want || info.GroundStamp.DocumentID != r8GPUDocID || info.GroundStamp.Revision != 7 || v3.AssetKey(info.Key) == base.StateKey {
		t.Fatal("必须实际从CP3消费四尾到stamp7，不能用同值raw冒恢复", st.CliffUpdate, st.ShadowRestoreRevision, st.ShadowReplayCount, info)
	}
	t.Logf("R8实际恢复来源 applied=%d cliffRestore=%d cliffReplay=%d shadowRestore=%d shadowReplay=%d source=%x state=%x baseState=%x", st.AppliedRevision, st.CliffUpdate.RestoreRevision, st.CliffUpdate.ReplayCount, st.ShadowRestoreRevision, st.ShadowReplayCount, info.GroundStamp.SourceSHA, info.Key, base.StateKey)
}

func TestR8BlightAuthorDeltaActualVulkanAndHotRecovery(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Fatal("唯一R8实际Vulkan门必须显式启用，禁止skip")
	}
	doc, process, raw := r8GPUAuthor(t)
	input := r8GPUInput(t, doc, raw)
	h := startGPUScene(t, input)
	r6GPUResize(t, h, r8GPUWidth, r8GPUHeight)
	h.view.Width, h.view.Height = r8GPUWidth, r8GPUHeight
	side := &r6GPUSide{h: h, observer: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, flights: map[uint32]int{}, seen: map[rendering.SceneFrameIdentity]bool{}}
	t.Cleanup(func() {
		h.host.SetSceneFrameSource(nil)
		if err := h.renderer.Close(); err != nil {
			t.Error(err)
		}
	})
	r7GPUSetView(t, side, 512, [2]float32{384, 384})
	if h.view.View != ([16]float32{0: -1, 6: 1, 9: -1, 12: 388, 13: 380, 14: -1000, 15: 1}) || h.view.Projection != ([16]float32{0: 1.0 / 512, 5: -1.0 / 384, 10: -1.0 / 2000, 15: 1}) {
		t.Fatal("真实PV不是事前固定输入")
	}
	t.Log("R8事前固定：128×96；V01中心3,3/邻点5,2；像素72,40/40,24/104,88；蓝20,40,80,255/绿40,120,80,255/红混绿148,60,40,191；容差2；普通ground单原级Clamp、blight完整0E；计划8捕获请求、2独立无截图probe")
	requests, probes := 0, 0
	side.presentationReady(t, "R8初次128×96独立无截图probe")
	probes++
	var shadow v3.FixedShadowState
	var model *v3.ModelRecoveryState
	var cp *v3.CliffRecoveryState
	var latest v3.CaptureResult
	if !t.Run("真实作者置清", func(t *testing.T) {
		r8GPUReadAuthor(t, doc, 1, 0)
		r8GPUCapture(t, side, "初始rev1", 0, &requests)
		set := r8GPUStroke(t, doc, "真实set", false)
		r8GPUApply(t, side, doc, set, 0, 1)
		r8GPUCapture(t, side, "set-rev2", 1, &requests)
		clear := r8GPUStroke(t, doc, "真实clear", true)
		r8GPUApply(t, side, doc, clear, 1, 2)
		latest = r8GPUCapture(t, side, "clear-rev3保底纹", 2, &requests)
		var err error
		shadow, err = h.renderer.ExportFixedShadowState()
		if err != nil {
			t.Fatal(err)
		}
		model, err = h.renderer.ExportModelState()
		if err != nil {
			t.Fatal(err)
		}
		cp, err = h.renderer.ExportCliffRecoveryState()
		if err != nil || cp.Info().DocID != r8GPUDocID || shadow.DocID != r8GPUDocID || model.Info().DocID != r8GPUDocID || cp.Info().Revision != 3 || shadow.Revision != 3 || model.Info().Revision != 3 || model.Info().LastSampleSerial == 0 {
			t.Fatal("必须保存真实第3张后的同base三个CP", err)
		}
	}) {
		return
	}
	baseCliff, baseModel, baseShadow, baseRuntime := cp.Info(), model.Info(), shadow.Integrity, sha256.Sum256(shadow.Runtime)
	var tail []v3.ChangeSet
	if !t.Run("完整历史往返", func(t *testing.T) {
		for i, next := range []int{1, 0, 1, 2} {
			previous := []int{2, 1, 0, 1}[i]
			var change editdoc.ChangeSet
			var err error
			name := fmt.Sprintf("history-%d", i)
			if i < 2 {
				change, err = doc.Undo(r8GPUMeta(doc, name))
			} else {
				change, err = doc.Redo(r8GPUMeta(doc, name))
			}
			if err != nil || change.BaseRevision != uint64(i+3) || change.Revision != uint64(i+4) {
				t.Fatal("真实A历史版本不连续", i, err)
			}
			tail = append(tail, r8GPUApply(t, side, doc, change, previous, next))
			latest = r8GPUCapture(t, side, name, next, &requests)
		}
	}) {
		return
	}
	if !t.Run("同Doc三CP四尾热恢复", func(t *testing.T) {
		counts := r8GPUCounts{flights: map[uint32]int{}, copyFlights: map[uint32]int{}}
		old, oldObserver, oldTarget := h.renderer, side.observer, side.readyTarget
		warm := old.TerrainState().Info()
		oldPacket := oldObserver.packets[r3GPUIdentity(latest.Receipt.Identity)]
		if len(tail) != 4 || requests != 7 || oldTarget != oldPacket.PresentTarget || !oldTarget.Valid() {
			t.Fatal("恢复前缺真实原CP3/四尾/第7张target")
		}
		fresh := input
		fresh.Revision = 7
		fresh.Terrain.Points = r8GPUReadAuthor(t, doc, 7, 2)
		fresh.FixedShadowState, fresh.ModelRecovery, fresh.CliffRecovery = &shadow, model, cp
		fresh.PendingShadowChanges, fresh.PendingCliffChanges = tail, tail
		// install先排空旧回调再关闭并替换；Scene只按实际构造值核等，不比较跨实例大小。
		side.install(t, fresh)
		r8GPUCountObserved(t, oldObserver, &counts)
		if h.renderer == old || !old.Status().Closed || h.renderer.Status().Closed || side.observer == oldObserver || side.observer.h.renderer != h.renderer {
			t.Fatal("没有真正替换Renderer/source/observer所有权")
		}
		r8GPUAssertRestore(t, h.renderer, baseCliff, warm)
		beforePrepare, err := h.renderer.ExportModelState()
		if err != nil || beforePrepare.Info().LastSampleSerial != baseModel.LastSampleSerial {
			t.Fatal("Open丢失实际模型样本基底", err)
		}
		side.presentationReady(t, "R8恢复新owner独立无截图probe")
		probes++
		if !side.readyTarget.Valid() || side.readyTarget == oldTarget || side.readyTarget.Epoch != oldTarget.Epoch || side.readyTarget.Epoch != latest.Receipt.DeviceEpoch {
			t.Fatal("必须是同设备目录的不同完整target Ref", oldTarget, side.readyTarget)
		}
		restored := r8GPUCapture(t, side, "同Doc-rev7-CP3四尾恢复", 2, &requests)
		r8GPUAssertRestore(t, h.renderer, baseCliff, warm)
		newPacket := side.observer.packets[r3GPUIdentity(restored.Receipt.Identity)]
		if restored.Receipt.Identity.Scene != h.renderer.Status().Scene || restored.Receipt.DeviceEpoch != latest.Receipt.DeviceEpoch || newPacket.PresentTarget != side.readyTarget || newPacket.Uploads[0].Target.Resource == oldPacket.Uploads[0].Target.Resource || newPacket.PresentTarget.Epoch != restored.Receipt.DeviceEpoch || restored.Receipt.Identity.SampleSerial <= baseModel.LastSampleSerial {
			t.Fatal("fresh真实资源/当前完成包/样本身份不同；DeviceEpoch不得伪递增")
		}
		if !bytes.Equal(restored.RGBA, latest.RGBA) || restored.Receipt.BlightSampleHash != latest.Receipt.BlightSampleHash || restored.Receipt.CliffSampleHash != latest.Receipt.CliffSampleHash || restored.Receipt.TerrainDerivedHash != latest.Receipt.TerrainDerivedHash {
			t.Fatal("真实四尾恢复后画面/冻结派生hash不等")
		}
		resultCliff, err := h.renderer.ExportCliffRecoveryState()
		if err != nil {
			t.Fatal(err)
		}
		resultShadow, err := h.renderer.ExportFixedShadowState()
		if err != nil {
			t.Fatal(err)
		}
		resultModel, err := h.renderer.ExportModelState()
		if err != nil || resultCliff.Info().Revision != 7 || resultCliff.Info().StateKey != v3.AssetKey(warm.Key) || resultShadow.Revision != 7 || resultModel.Info().Revision != 7 || resultModel.Info().SimulationRevision != baseModel.SimulationRevision || cp.Info() != baseCliff || model.Info() != baseModel || shadow.Integrity != baseShadow || sha256.Sum256(shadow.Runtime) != baseRuntime {
			t.Fatal("恢复结果三CP未到7或改写了输入CP3", err)
		}
		r8GPUReadAuthor(t, doc, 7, 2)
		transaction, err := process.Begin()
		if err != nil {
			t.Fatal(err)
		}
		next, err := transaction.Next15()
		transaction.Abort()
		if err != nil || next != 292 {
			t.Fatal("历史/GPU恢复重抽或回退了24次作者随机消费", next, err)
		}
		h.device.WaitForSceneTeardown()
		if err := h.device.PollSceneCompletions(); err != nil {
			t.Fatal(err)
		}
		r8GPUCountObserved(t, side.observer, &counts)
		if requests != 8 || probes != 2 || counts.copies != 8 || counts.completed != counts.copies+counts.withoutCopy {
			t.Fatal("真实复制/observer/独立probe分层数量不同", requests, probes, counts)
		}
		t.Logf("R8实际分层：captureRequests=%d imageCopies=%d copyFlights=%v observerCompleted=%d observerFlights=%v withoutCopy=%d independentNoCaptureProbes=%d；probe不计图像复制或observer完成", requests, counts.copies, counts.copyFlights, counts.completed, counts.flights, counts.withoutCopy, probes)
	}) {
		return
	}
}
