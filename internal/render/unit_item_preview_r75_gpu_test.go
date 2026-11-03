//go:build windows

package render_test

import (
	"bytes"
	"context"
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
	"terrainstudiokaijuv3/internal/editdoc"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r75Prepared struct {
	doc       *editdoc.Document
	prepared  *sceneimport.Prepared
	assets    map[v3.ObjectID]v3.ModelAsset
	times     map[v3.ObjectID]mdx.ClassicTime
	snapshots [2]*mdx.DNCSnapshot
}

// 从冻结的真实归档打开同一份作者文档，再由公开资源入口建立三个实例。
func r75Prepare(t *testing.T, o v3.R75Oracle) r75Prepared {
	t.Helper()
	game := os.Getenv(o.GameDirectoryEnv)
	if o.GameDirectoryEnv != "TERRAIN_V3_R75_GAME_DIRECTORY" || !filepath.IsAbs(game) {
		t.Fatal("R75缺根显式提供的客户端资源目录", game)
	}
	path, err := filepath.Abs(filepath.Join("..", "..", filepath.FromSlash(o.FixtureMap)))
	if err != nil {
		t.Fatal(err)
	}
	profile, err := sceneimport.ResolveEditorProfile(sceneimport.EditorProfileWaterLimitsOn)
	if err != nil {
		t.Fatal(err)
	}
	rules, err := sceneimport.ReadOpenRulesWithProfile(context.Background(), path, game, t.TempDir(), profile)
	if err != nil {
		t.Fatal("R75真实打开规则未准备", err)
	}
	random, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	holder := &sceneimport.PolicyHolder{}
	doc, err := editdoc.Open(path, editdoc.OpenOptions{DocumentID: "R75单位物品GPU来源", WorkDir: t.TempDir(), BrushRules: &rules, TerrainPolicy: holder.Terrain, PlacementPolicy: holder.Placement, Random: random})
	if err != nil {
		t.Fatal("R75真实归档未打开", err)
	}
	t.Cleanup(func() {
		if err := doc.Close(); err != nil {
			t.Error(err)
		}
	})
	members := map[string][]byte{o.UnitsFile: o.UnitsBase64, o.UnitFile: []byte(o.UnitSource), o.ItemFile: []byte(o.ItemSource)}
	for _, texture := range o.Textures {
		members[texture.Member] = texture.BodyBase64
	}
	for _, table := range o.Tables {
		members[table.Member] = []byte(table.Body)
	}
	for name, want := range members {
		got, readErr := doc.ReadOriginalMember(name)
		if readErr != nil || !bytes.Equal(got, want) {
			t.Fatal("R75归档实际成员不是独立输入", name, readErr)
		}
	}
	p, err := sceneimport.PrepareWithProfile(context.Background(), doc, game, profile, nil)
	if err != nil {
		t.Fatal("R75公开资源准备失败", err)
	}
	if err = holder.Publish(p.Manifest); err != nil {
		t.Fatal("R75实际能力目录未接纳", err)
	}
	if p.UnitItems == nil || p.UnitItems.File == nil || len(p.UnitItems.File.Placements) != 3 || len(p.UnitItems.Entries) != 3 || len(p.UnitItems.Handles) != 3 || len(p.UnitItemObjects) != 3 || len(p.Scene.Objects) != 3 || len(p.Placements) != 0 {
		t.Fatal("R75真实单位／物品目录数量不同", p.UnitItems, len(p.Scene.Objects), len(p.Placements))
	}
	if p.Terrain.Width != o.Terrain.Width || p.Terrain.Height != o.Terrain.Height || p.Terrain.CenterX != o.Terrain.Center[0] || p.Terrain.CenterY != o.Terrain.Center[1] {
		t.Fatal("R75真实地形与独立源不同", p.Terrain.Width, p.Terrain.Height, p.Terrain.CenterX, p.Terrain.CenterY)
	}
	selected := make(map[string]bool)
	for _, source := range p.Sources {
		if source.Source == "map" {
			selected[strings.ToLower(strings.ReplaceAll(source.Path, `\`, "/"))] = true
		}
	}
	for _, name := range []string{o.UnitFile, o.ItemFile, o.Textures[0].Member, o.Textures[1].Member, o.Textures[2].Member} {
		if !selected[strings.ToLower(name)] {
			t.Fatal("R75真实Prepare未选中地图源", name)
		}
	}
	assets := make(map[v3.ObjectID]v3.ModelAsset, 3)
	times := make(map[v3.ObjectID]mdx.ClassicTime, 3)
	var models [3]v3.ModelAsset
	for i, want := range o.Placements {
		placement, entry, object := p.UnitItems.File.Placements[i], p.UnitItems.Entries[i], p.UnitItemObjects[i]
		kind := sceneimport.UnitItemUnit
		if want.Kind == "item" {
			kind = sceneimport.UnitItemGroundItem
		}
		handle := p.UnitItems.Handles[i]
		id := v3.ObjectID{Slot: handle.Slot, Generation: handle.Generation}
		if placement.Ordinal != want.Ordinal || string(placement.TypeID[:]) != want.TypeID || placement.Owner != want.Owner || placement.CustomColor != -1 || placement.X != want.Position[0] || placement.Y != want.Position[1] || placement.Z != want.Position[2] || !entry.Ready || entry.Kind != kind || (kind == sceneimport.UnitItemUnit && entry.TeamColor != want.EffectiveColor) || object.ID != id || object.Asset != entry.Asset || object.ModelSourceKey != entry.ModelSourceKey || object.ShadowOnly || object.World[12] != want.Position[0] || object.World[13] != 0 || object.World[14] != want.Position[1] || object.Appearance.DefinitionRGB != ([3]byte{255, 255, 255}) || object.Appearance.Opacity != 255 {
			t.Fatal("R75公开目录、颜色或实际World不同", i, placement, entry, object)
		}
		found := false
		for _, asset := range p.Scene.Models {
			if asset.Key == object.Asset && asset.SourceKey == object.ModelSourceKey {
				models[i], found = asset, true
				break
			}
		}
		if !found || models[i].Definition == nil || models[i].NodePose == nil || len(models[i].Textures) != 1 || models[i].Ribbon != nil || models[i].PRE2 != nil {
			t.Fatal("R75真实模型源不是预定普通主网格", i, entry)
		}
		textureFound := false
		for _, texture := range p.Scene.Textures {
			if texture.Key != models[i].Textures[0].Texture {
				continue
			}
			if len(texture.Levels) != 1 || texture.Levels[0].Width != 1 || texture.Levels[0].Height != 1 || !bytes.Equal(texture.Levels[0].Pixels, o.Textures[i].RGBA[:]) || !texture.ModelSampler || texture.Sampling != v3.SamplingExistingModel || texture.NativeSamplerFlags != models[i].Textures[0].NativeSamplerFlags {
				t.Fatal("R75实际解码纹理／采样不符", i, texture)
			}
			textureFound = true
		}
		if !textureFound {
			t.Fatal("R75实际纹理未进入场景", i)
		}
		if _, duplicate := assets[id]; duplicate {
			t.Fatal("R75只读实例复用了显示句柄", id)
		}
		assets[id] = models[i]
		times[id] = mdx.ClassicTime{Sequence: models[i].Definition.Info().DefaultSequence}
	}
	if models[0].Definition != models[1].Definition || models[0].NodePose != models[1].NodePose || models[0].RuntimeSourceKey == (v3.LogicalSourceKey{}) || models[0].RuntimeSourceKey != models[1].RuntimeSourceKey || models[0].SourceKey == models[1].SourceKey || models[0].Key == models[1].Key || models[0].Textures[0].Texture == models[1].Textures[0].Texture || models[0].Textures[0].SourceKey == models[1].Textures[0].SourceKey {
		t.Fatal("R75同源编译正文与双色绑定没有正确分离")
	}
	// 冷场景的模型时钟头由宿主在安装前设置；此台架沿同一初始值。
	p.Scene.ModelState = v3.ModelState{DocID: p.Scene.DocID, SimulationRevision: 1}
	if p.DNC == nil || p.DNC.InitialSnapshots[0] == nil || p.DNC.InitialSnapshots[1] == nil {
		t.Fatal("R75公开Prepare缺实际双槽DNC冷快照")
	}
	if p.Scene.NativePoints != nil {
		if err = doc.BindNativePoints(p.Scene.DocID, p.Scene.Revision, p.Scene.NativePoints); err != nil {
			t.Fatal("R75同文档Native地形根未接纳", err)
		}
	}
	if err = doc.BindPathingRules(p.PathingRules); err != nil {
		t.Fatal("R75同文档寻路规则未接纳", err)
	}
	if p.TopologyReady() {
		if p.Scene.Cliffs == nil || p.Scene.Blight == nil || p.Scene.Water != nil {
			t.Fatal("R75平地夹具的实际地形根或水状态不同")
		}
		topology := p.Cliffs.Topology
		var materials *editdoc.MaterialUniverse
		if p.Ramp != nil {
			materials = p.Ramp.Universe
		}
		binding := editdoc.TerrainRuntimeBinding{DocID: p.Scene.DocID, Revision: p.Scene.Revision, Catalog: topology.Catalog, Surface: p.Cliffs.State, Materials: materials, ScheduleEnabled: p.RampReady(), Blight: p.Scene.Blight.State, CliffRules: editdoc.CliffBrushRules{CatalogKey: topology.Catalog.Info().Key, Height: topology.Height, SourceKey: [32]byte(topology.SourceKey)}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20, MaxWorkSteps: 16777216, MaxTraceBytes: 32 << 20}}
		if err = doc.BindTerrainRuntime(binding); err != nil {
			t.Fatal("R75真实地形运行根未接纳", err)
		}
		if p.SpecialUniverse != nil && p.SpecialUniverse.Universe != nil {
			if err = doc.BindSpecialUniverse(p.Scene.DocID, p.Scene.Revision, p.SpecialUniverse.Universe, p.SpecialUniverse); err != nil {
				t.Fatal("R75真实特殊对象目录未接纳", err)
			}
		}
		runtime, readErr := doc.TerrainRuntime(p.Scene.DocID, p.Scene.Revision)
		if readErr != nil {
			t.Fatal("R75读取已接纳地形根失败", readErr)
		}
		p.Cliffs.State, p.Scene.Cliffs.State = runtime.Surface, runtime.Surface
		p.Scene.Blight.State = runtime.Blight
	}
	return r75Prepared{doc: doc, prepared: p, assets: assets, times: times, snapshots: p.DNC.InitialSnapshots}
}

func TestR75UnitItemRenderConsumers(t *testing.T) {
	o, _ := v3.R75TestReadOracle(t)
	input := r75Prepare(t, o)
	v3.R75TestCPUConsumers(t, input.doc, input.prepared.Scene, input.snapshots, input.assets, input.times, o)
}

type r75GPUObservation struct {
	Target, Color, Depth rendering.SceneResourceRef
	Description          rendering.SceneTargetDesc
	ImageReadback        rendering.SceneImageReadback
	Packet               v3.R39GEOSPacketFact
}

type r75GPUObserver struct {
	*r3GPUObserver
	t            *testing.T
	owner        *rendering.SceneResourceOwner
	assets       map[v3.ObjectID]v3.ModelAsset
	observations map[rendering.SceneFrameIdentity]r75GPUObservation
	scenes       map[uint64]bool
	imageCopies  int
}

func (o *r75GPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := o.r3GPUObserver.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for _, packet := range packets {
		if len(packet.Passes) != 1 || packet.Passes[0].Target != packet.PresentTarget {
			o.t.Fatal("R75实际pass与呈现目标不同")
		}
		desc, err := o.owner.TargetDescription(packet.PresentTarget)
		if err != nil || !desc.PerFlight || desc.Width != 512 || desc.Height != 512 || desc.Epoch != packet.Identity.ViewEpoch || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear {
			o.t.Fatal("R75实际颜色／深度附件不同", desc, err)
		}
		color, err := o.owner.TargetColor(packet.PresentTarget, 0)
		if err != nil || !color.Valid() {
			o.t.Fatal("R75缺少实际颜色附件", err)
		}
		depth, err := o.owner.TargetDepth(packet.PresentTarget)
		if err != nil || !depth.Valid() || depth == color {
			o.t.Fatal("R75缺少实际深度附件", err)
		}
		fact := v3.R75TestCheckPacket(o.t, o.h.renderer, packet, o.assets)
		observation := r75GPUObservation{Target: packet.PresentTarget, Color: color, Depth: depth, Description: desc, Packet: fact}
		if len(packet.ImageReadbacks) > 1 {
			o.t.Fatal("R75同包出现多次图像copy")
		}
		if len(packet.ImageReadbacks) == 1 {
			observation.ImageReadback = packet.ImageReadbacks[0]
			if observation.ImageReadback.Source != color || observation.ImageReadback.OutputFormat != gpu_types.FormatR8g8b8a8Unorm {
				o.t.Fatal("R75图像copy不是同一颜色附件")
			}
		}
		o.imageCopies += len(packet.ImageReadbacks)
		o.scenes[packet.Identity.Scene] = true
		o.observations[packet.Identity] = observation
	}
	return packets, nil
}

func r75Capture(t *testing.T, h *gpuHarness, input r75Prepared) v3.CaptureResult {
	t.Helper()
	s := h.renderer.Status()
	const id = "R75单位物品唯一读回"
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: s.DocID, ID: id, Revision: s.AppliedRevision, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64; i++ {
		frame := v3.R75TestFrameInput(t, h.renderer, input.assets, input.times, input.snapshots)
		if err := h.renderer.PrepareModelFrame(frame); err != nil {
			t.Fatal("R75真实模型帧未准备", err)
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
			t.Fatal("R75唯一capture失败", capture.Error)
		}
		if capture.State == v3.CaptureCompleted {
			if capture.Receipt == nil || capture.Receipt.Identity.DocID != s.DocID || capture.Receipt.Identity.Revision != s.AppliedRevision || capture.Receipt.Identity.CameraRevision != s.View.Revision || capture.Receipt.Identity.EnvironmentRevision != s.EnvironmentRevision || capture.Receipt.Identity.SimulationRevision != s.DesiredSimulationRevision || capture.Receipt.Submission == 0 || capture.Receipt.DeviceEpoch == 0 || capture.Receipt.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || capture.Receipt.FlightSlot >= capture.Receipt.FlightCount || capture.Width != 512 || capture.Height != 512 || len(capture.RGBA) != 512*512*4 {
				t.Fatal("R75完成／呈现／flight身份不符", capture.Receipt)
			}
			h.renderer.ReleaseCapture(id)
			return capture
		}
	}
	t.Fatal("R75唯一capture未在有界次数内完成", h.renderer.Status())
	return v3.CaptureResult{}
}

func TestR75UnitItemGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Fatal("R75唯一GPU主必须由根显式执行")
	}
	o, oraclePath := v3.R75TestReadOracle(t)
	output := os.Getenv("TERRAIN_V3_R75_GPU_OUTPUT_DIRECTORY")
	want, err := filepath.Abs(filepath.Join("..", "..", "bin", "0.17.49", "verification", "r75-gpu-r0"))
	if err != nil || !filepath.IsAbs(output) || !strings.EqualFold(filepath.Clean(output), want) {
		t.Fatal("R75缺少根预建的唯一GPU槽", output, err)
	}
	if info, err := os.Stat(output); err != nil || !info.IsDir() {
		t.Fatal("R75 GPU槽须由根预建", err)
	}
	input := r75Prepare(t, o)
	h := startGPUScene(t, input.prepared.Scene, v3.R29TestObserveUVBindings)
	r6GPUResize(t, h, 512, 512)
	h.view = v3.R75TestView(o, h.renderer.Status().View.Revision+1)
	if err = h.renderer.SetView(h.view); err != nil {
		t.Fatal("R75独立相机未接纳", err)
	}
	h.device.WaitForSceneTeardown()
	if err = h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, 512, 512)
	dw, dh := h.host.Window.GetDrawableSize()
	if dw != 512 || dh != 512 {
		t.Fatal("R75实际drawable尺寸不同", dw, dh)
	}
	if err = h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	if !h.device.LogicalDevice.SwapChain.IsValid() || h.device.LogicalDevice.SwapChain.Extent.Width() != dw || h.device.LogicalDevice.SwapChain.Extent.Height() != dh {
		t.Fatal("R75实际交换链尺寸不同")
	}
	if !h.renderer.TerrainScopeReady() {
		v3.R11TestMaintain(t, input.doc, h.renderer)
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
	observer := &r75GPUObserver{r3GPUObserver: &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}, t: t, owner: owner, assets: input.assets, observations: map[rendering.SceneFrameIdentity]r75GPUObservation{}, scenes: map[uint64]bool{}}
	h.host.SetSceneFrameSource(observer)
	capture := r75Capture(t, h, input)
	observer.verify(t, capture)
	identity := r3GPUIdentity(capture.Receipt.Identity)
	observation, ok := observer.observations[identity]
	if !ok || observation.Packet.Identity != capture.Receipt.Identity || !observation.ImageReadback.Source.Valid() || observer.imageCopies != 1 || len(observer.scenes) != 1 {
		t.Fatal("R75唯一copy或同token身份不同", capture.Receipt, observer.imageCopies)
	}
	images := 0
	for _, result := range observer.frames[identity].result.Results {
		if !result.Image.Valid() {
			continue
		}
		images++
		if result.Image != observation.Color || result.Tag != observation.ImageReadback.Tag || result.Width != 512 || result.Height != 512 || result.Format != gpu_types.FormatR8g8b8a8Unorm || !bytes.Equal(result.Bytes, capture.RGBA) {
			t.Fatal("R75实际完成图像不是同一颜色附件")
		}
	}
	if images != 1 {
		t.Fatal("R75实际完成图像数不同", images)
	}
	type checkedControl struct {
		Case          string
		Pixel         [2]int
		Expected, Got [4]byte
		Passed        bool
	}
	controls := make([]checkedControl, 0, len(o.Controls))
	passed := true
	for _, gold := range o.Controls {
		at := (gold.Pixel[1]*512 + gold.Pixel[0]) * 4
		got := [4]byte(capture.RGBA[at : at+4])
		ok := true
		for channel, value := range got {
			delta := int(value) - int(gold.RGBA[channel])
			if delta < 0 {
				delta = -delta
			}
			ok = ok && delta <= int(o.Tolerance[channel])
		}
		if !ok {
			t.Errorf("R75控点%s%v=%v want=%v tolerance=%v", gold.Case, gold.Pixel, got, gold.RGBA, o.Tolerance)
		}
		passed = passed && ok
		controls = append(controls, checkedControl{gold.Case, gold.Pixel, gold.RGBA, got, ok})
	}
	file, err := os.OpenFile(filepath.Join(output, "unit-item.png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(file, &image.NRGBA{Pix: capture.RGBA, Stride: 512 * 4, Rect: image.Rect(0, 0, 512, 512)})
	closeErr := file.Close()
	if encodeErr != nil || closeErr != nil {
		t.Fatal("R75 PNG写入失败", encodeErr, closeErr)
	}
	receipt := struct {
		Version                                    string
		ActualGPUExecuted, Passed, NativePixelGold bool
		SceneCount, ImageCopyCount, CheckedPixels  int
		OraclePath                                 string
		Receipts                                   []*v3.Receipt
		Observation                                r75GPUObservation
		Tolerance                                  [4]byte
		Controls                                   []checkedControl
	}{"0.17.49", true, passed, false, len(observer.scenes), observer.imageCopies, len(controls), oraclePath, []*v3.Receipt{capture.Receipt}, observation, o.Tolerance, controls}
	body, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	file, err = os.OpenFile(filepath.Join(output, "unit-item-receipt.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(body)
	closeErr = file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatal("R75回执写入失败", writeErr, closeErr)
	}
	t.Logf("actualGPUExecuted=true；单scene/copy、%d个独立控点，通过=%t", len(controls), passed)
}
