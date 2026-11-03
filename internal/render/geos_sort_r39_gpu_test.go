package render_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r39GPUObservation struct {
	Target, Color, Depth rendering.SceneResourceRef
	Description          rendering.SceneTargetDesc
	ImageReadback        rendering.SceneImageReadback
	Packet               v3.R39GEOSPacketFact
}
type r39GPUObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	oracle       *v3.R39GEOSOracle
	observations map[rendering.SceneFrameIdentity]r39GPUObservation
	scenes       map[uint64]bool
	imageCopies  int
}

// 旁录仍原样经过真实FW录制和完成门；事实只取该token冻结正文，不取后来的Ready状态。
func (o *r39GPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := o.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, packet := range packets {
		if len(packet.Passes) != 1 || packet.Passes[0].Target != packet.PresentTarget {
			o.t.Fatal("R39实际pass/Present目标不一致")
		}
		desc, err := o.owner.TargetDescription(packet.PresentTarget)
		if err != nil {
			o.t.Fatal(err)
		}
		if !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear || desc.Depth.StoreOp != gpu_types.AttachmentStoreOpStore || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm || desc.Colors[0].Clear != o.oracle.View.Clear || desc.Colors[0].LoadOp != gpu_types.AttachmentLoadOpClear {
			o.t.Fatal("R39实际UNORM/黑色alpha255/深度目标不符", desc)
		}
		color, err := o.owner.TargetColor(packet.PresentTarget, 0)
		if err != nil {
			o.t.Fatal(err)
		}
		depth, err := o.owner.TargetDepth(packet.PresentTarget)
		if err != nil || !color.Valid() || !depth.Valid() || color == depth {
			o.t.Fatal("R39实际颜色/深度附件不完整", err)
		}
		fact, err := v3.R39TestInspectPacket(o.h.renderer, packet)
		if err != nil {
			o.t.Fatal("R39冻结token/上传/纹理旁录失败", err)
		}
		v3.R39TestCheckOraclePacket(o.t, *o.oracle, fact)
		e := o.oracle.Expected
		if fact.TotalRuns != e.TotalRuns || len(fact.Runs) != e.ModelRuns || fact.ModelStorageBytes != uint64(e.ModelStorageBytes) || fact.Stats.Queue20Collected != 0 || fact.Stats.Queue24Collected != 9 || fact.Stats.Queue20Truncated != 0 || fact.Stats.Queue24Truncated != 0 {
			o.t.Fatal("R39实际完整数量不同独立期望", fact)
		}
		for _, record := range fact.Sorted {
			var source *v3.R39GEOSSource
			for i := range o.oracle.Sources {
				if o.oracle.Sources[i].AssetByte == record.Asset[0] {
					source = &o.oracle.Sources[i]
					break
				}
			}
			if source == nil || record.MaterialDomain != source.MaterialDomain {
				o.t.Fatal("R39实际queue丢执行域", record)
			}
			if source.ID == "P0" || source.ID == "P1" {
				want := uint32(0x4b800001)
				if source.ID == "P0" && record.Geo == 1 {
					want = 0x4b800000
				}
				if record.Words[2] != want {
					o.t.Fatal("R39有限数值未到实际24B", source.ID, record.Geo, record.Words)
				}
			}
			if (source.ID == "P2" || source.ID == "P3") && record.Geo == 1 && (record.Words[2]&0x7f800000 != 0x7f800000 || record.Words[2]&0x7fffff == 0) {
				o.t.Fatal("R39合法内部NaN未原位到24B", source.ID, record.Words)
			}
		}
		for _, run := range fact.Runs {
			var source *v3.R39GEOSSource
			for i := range o.oracle.Objects {
				object := o.oracle.Objects[i]
				if object.Slot != run.Object.Slot {
					continue
				}
				for j := range o.oracle.Sources {
					if o.oracle.Sources[j].ID == object.Source {
						source = &o.oracle.Sources[j]
					}
				}
			}
			if source == nil || run.Packed != 0xffffffff || run.Descriptor[5] != 2 || !run.Image.Valid() {
				o.t.Fatal("R39实际draw身份/packed/透明层不符", run)
			}
			bound := false
			for _, binding := range source.Bindings {
				if binding.TextureID != run.TextureID {
					continue
				}
				for i, texture := range o.oracle.Textures {
					if texture.ID == binding.Texture && run.Texture == (v3.AssetKey{byte(100 + i)}) && texture.SamplerFlags == binding.SamplerFlags {
						bound = true
					}
				}
			}
			if !bound {
				o.t.Fatal("R39实际TextureID/descriptor/image没有对应独立RGBA", source.ID, run)
			}
		}
		observation := r39GPUObservation{Target: packet.PresentTarget, Color: color, Depth: depth, Description: desc, Packet: fact}
		if len(packet.ImageReadbacks) > 1 {
			o.t.Fatal("R39单packet多次imagecopy")
		}
		if len(packet.ImageReadbacks) == 1 {
			observation.ImageReadback = packet.ImageReadbacks[0]
			if observation.ImageReadback.Source != color || observation.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				o.t.Fatal("R39imagecopy不是同颜色附件")
			}
		}
		o.imageCopies += len(packet.ImageReadbacks)
		o.scenes[packet.Identity.Scene] = true
		o.observations[packet.Identity] = observation
	}
	return packets, nil
}

// 一次请求和最多64次公开Prepare/Render/Poll；复用真实冻结Scalar结果，不调用R37的全Game输入桥。
func r39GPUCapture(t *testing.T, h *gpuHarness, input v3.ModelFrameInput) v3.CaptureResult {
	t.Helper()
	const id = "R39唯一GEOS排序键读回"
	s := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: s.DocID, ID: id, Revision: s.AppliedRevision, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64; i++ {
		if err := h.renderer.PrepareModelFrame(v3.R39TestNextInput(h.renderer, input)); err != nil {
			t.Fatal("R39真实Time/Scalar/GEOS输入未达消费", err)
		}
		h.host.Render()
		if err := h.host.SceneFrameError(); err != nil {
			t.Fatal(err)
		}
		if err := h.device.PollSceneCompletions(); err != nil {
			t.Fatal(err)
		}
		capture, ok := h.renderer.CaptureResult(id)
		if !ok || capture.State == v3.CaptureFailed {
			t.Fatal("R39唯一capture失败", capture.Error)
		}
		if capture.State == v3.CaptureCompleted {
			r := capture.Receipt
			if r == nil || r.Identity.DocID != s.DocID || r.Identity.Revision != s.AppliedRevision || r.Identity.CameraRevision != s.View.Revision || r.Identity.EnvironmentRevision != s.EnvironmentRevision || r.Identity.SimulationRevision != s.DesiredSimulationRevision || r.Submission == 0 || r.DeviceEpoch == 0 || r.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || r.FlightSlot >= r.FlightCount || capture.Width != 512 || capture.Height != 512 || len(capture.RGBA) != 512*512*4 {
				t.Fatal("R39完成/呈现/flight强门不符", r)
			}
			h.renderer.ReleaseCapture(id)
			return capture
		}
	}
	t.Fatal("R39有界唯一capture未完成", h.renderer.Status())
	return v3.CaptureResult{}
}

func TestR39GameGEOSSortKeyGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根R39显式唯一真实Vulkan门")
	}
	output := os.Getenv("TERRAIN_V3_R39_GPU_OUTPUT_DIRECTORY")
	root, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.18"))
	if err != nil || !filepath.IsAbs(output) {
		t.Fatal("R39缺本版bin绝对新槽", err)
	}
	rel, err := filepath.Rel(root, output)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatal("R39输出越界", err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R39输出须根预建", err)
	}
	oraclePath := os.Getenv("TERRAIN_V3_R39_GPU_ORACLE_PATH")
	wantOracle, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r39-game-geos-sort-key-20261029", "a", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(oraclePath) || !strings.EqualFold(filepath.Clean(oraclePath), wantOracle) {
		t.Fatal("R39缺A固定独立oracle绝对路径", err)
	}
	body, err := os.ReadFile(oraclePath)
	if err != nil {
		t.Fatal(err)
	}
	var oracle v3.R39GEOSOracle
	if err = json.Unmarshal(body, &oracle); err != nil || oracle.SchemaVersion != 1 || !oracle.Frozen || len(oracle.Sources) != 5 || len(oracle.Objects) != 5 || len(oracle.Controls) != 5 || len(oracle.Textures) != 5 {
		t.Fatal("R39独立oracle形状不符", err)
	}
	e := oracle.Expected
	if e.SceneCount != 1 || e.ImageCopyCount != 1 || e.Width != 512 || e.Height != 512 || e.ControlPixels != 405 || e.Queue20 != 0 || e.Queue24 != 9 || e.ModelRuns != 9 || e.GroundRuns != 4 || e.TotalRuns != 13 || e.ModelStorageBytes != 1728 || e.PRE2Runs != 0 || e.RibbonRuns != 0 || len(e.Prefix) != 9 || len(e.Sorted) != 9 {
		t.Fatal("R39事前冻结规模不符", e)
	}
	if oracle.View.Clear != ([4]float32{0, 0, 0, 1}) || oracle.View.Eye != ([3]float32{-1.0 / 4096, 0, 0}) || oracle.View.Direction != ([3]float32{0, 1, 0}) {
		t.Fatal("R39独立相机/黑背景不是原合同")
	}
	view := v3.ViewState{Revision: 1, Width: 512, Height: 512, Clear: oracle.View.Clear, View: oracle.View.View, Projection: oracle.View.Projection, NativeCamera: mdx.ClassicCamera{Present: true, Eye: oracle.View.Eye, Target: oracle.View.Target, Direction: oracle.View.Direction}}
	input := gpuScene()
	input.Models, input.Objects = nil, nil
	input.Textures = append(input.Textures[:1:1], v3.R39TestTextureAssets(t, oracle.Textures)...)
	bySource := map[string]v3.ModelAsset{}
	for i, source := range oracle.Sources {
		if source.ID != "P"+string(rune('0'+i)) || source.AssetByte != byte(40+i) {
			t.Fatal("R39实际五源顺序不符", source.ID)
		}
		wantMaterial, wantScalar, wantNode := mdx.ClassicMaterialGameD3D9, mdx.ClassicScalarGame, mdx.ClassicNodeGameArithmetic
		if i == 1 {
			wantMaterial, wantScalar, wantNode = mdx.ClassicMaterialLegacy, mdx.ClassicScalarLegacy, mdx.ClassicNodeLegacy
		}
		if source.MaterialDomain != wantMaterial || source.ScalarDomain != wantScalar || source.NodeDomain != wantNode {
			t.Fatal("R39 P1须真000/其余真111", source.ID)
		}
		a := v3.R39TestCompileAsset(t, source, oracle.Textures)
		bySource[source.ID] = a
		input.Models = append(input.Models, a)
	}
	assets, times := map[v3.ObjectID]v3.ModelAsset{}, map[v3.ObjectID]mdx.ClassicTime{}
	for i, object := range oracle.Objects {
		if object.Slot != uint32(i) || object.Time != (mdx.ClassicTime{Sequence: 0, FrameMS: 500, GlobalElapsedMS: 900}) {
			t.Fatal("R39冻结对象顺序/时基不符", object)
		}
		a, ok := bySource[object.Source]
		if !ok {
			t.Fatal("R39对象源未驻留", object.Source)
		}
		id := v3.ObjectID{Slot: object.Slot, Generation: 1}
		assets[id], times[id] = a, object.Time
		input.Objects = append(input.Objects, v3.Object{ID: id, Asset: a.Key, ModelSourceKey: a.SourceKey, World: object.World, Appearance: gpuAppearance()})
	}
	for i, control := range oracle.Controls {
		wantTolerance := 0
		if i < 2 {
			wantTolerance = 1
		}
		if control.ID != "P"+string(rune('0'+i)) || control.PatchRadius != 4 || len(control.PatchPixels) != 81 || control.Tolerance != wantTolerance {
			t.Fatal("R39独立控点规模/事前容差不符", control.ID)
		}
		for j, pixel := range control.PatchPixels {
			if pixel.X != control.ControlPixel[0]-4+j%9 || pixel.Y != control.ControlPixel[1]-4+j/9 || pixel.RGBA != control.RGBA || pixel.X < 0 || pixel.X >= 512 || pixel.Y < 0 || pixel.Y >= 512 {
				t.Fatal("R39独立控点字面不一致", control.ID, j)
			}
		}
	}
	h := startGPUScene(t, input)
	v3.R29TestObserveUVBindings(h.renderer)
	r6GPUResize(t, h, 512, 512)
	h.view = view
	h.view.Revision++
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 512)
	dw, dh := h.host.Window.GetDrawableSize()
	if dw != 512 || dh != 512 {
		t.Fatal("R39drawable未稳定")
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	chain := &h.device.LogicalDevice.SwapChain
	if !chain.IsValid() || chain.Extent.Width() != dw || chain.Extent.Height() != dh {
		t.Fatal("R39交换链未稳定")
	}
	owner, err := rendering.NewSceneResourceOwner(h.device)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := owner.Destroy(); err != nil {
			t.Error(err)
		}
	})
	observer := &r39GPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, oracle: &oracle, observations: map[rendering.SceneFrameIdentity]r39GPUObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	frozen := v3.R39TestFrozenInput(t, h.renderer, assets, times, 900, nil)
	capture := r39GPUCapture(t, h, frozen)
	observer.verify(t, capture)
	id := r3GPUIdentity(capture.Receipt.Identity)
	ob, ok := observer.observations[id]
	if !ok || ob.Packet.Identity != capture.Receipt.Identity || ob.Packet.ModelSampleHash != capture.Receipt.ModelSampleHash || !ob.ImageReadback.Source.Valid() || observer.imageCopies != 1 || len(observer.scenes) != 1 {
		t.Fatal("R39唯一copy/冻结正文/receipt未绑定同身份")
	}
	images := 0
	for _, result := range observer.frames[id].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != ob.Color || result.Tag != ob.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R39实际完成图像不是同附件原字节")
		}
	}
	if images != 1 {
		t.Fatal("R39实际完成图像数不是1")
	}
	type checkedControl struct {
		ID                              string
		XY                              [2]int
		Want                            [4]byte
		Tolerance, Pixels, FailedPixels int
		Passed                          bool
	}
	var controls []checkedControl
	checked, passed := 0, true
	for _, gold := range oracle.Controls {
		control := checkedControl{ID: gold.ID, XY: gold.ControlPixel, Want: gold.RGBA, Tolerance: gold.Tolerance}
		for _, pixel := range gold.PatchPixels {
			at := (pixel.Y*512 + pixel.X) * 4
			got := [4]byte(capture.RGBA[at : at+4])
			control.Pixels++
			checked++
			bad := false
			for channel := range got {
				delta := int(got[channel]) - int(pixel.RGBA[channel])
				if delta < -gold.Tolerance || delta > gold.Tolerance {
					bad = true
				}
			}
			if bad {
				control.FailedPixels++
				if control.FailedPixels == 1 {
					t.Errorf("R39 %s(%d,%d)=%v want=%v 事前容差%d", gold.ID, pixel.X, pixel.Y, got, pixel.RGBA, gold.Tolerance)
				}
			}
		}
		control.Passed = control.Pixels == 81 && control.FailedPixels == 0
		passed = passed && control.Passed
		controls = append(controls, control)
	}
	if checked != 405 {
		t.Fatal("R39真实控点分母不等405")
	}
	file, err := os.OpenFile(filepath.Join(output, "geos-sort-key.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(file, &image.NRGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := file.Close()
	if encodeErr != nil || closeErr != nil {
		t.Fatal(encodeErr, closeErr)
	}
	receipt := struct {
		Schema, Width, Height, SceneCount, ImageCopyCount, CheckedPixels int
		Version, OraclePath                                              string
		Passed, ActualGPUExecuted, NativePixelGold                       bool
		Observation                                                      r39GPUObservation
		Receipt                                                          *v3.Receipt
		Controls                                                         []checkedControl
	}{1, 512, 512, len(observer.scenes), observer.imageCopies, checked, "0.17.18", oraclePath, passed, true, false, ob, capture.Receipt, controls}
	body, err = json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal("R39回执只含bits/分类，不得marshal裸NaN", err)
	}
	file, err = os.OpenFile(filepath.Join(output, "geos-sort-key-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(body)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal(writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；真实GEOS完整排序键/Legacy/内部IEEE/有限邻居，单scene/copy/%d控点，通过=%t", checked, passed)
}
