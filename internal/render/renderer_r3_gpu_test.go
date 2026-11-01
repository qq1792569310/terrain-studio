package render_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func gpuAppearance() v3.ModelAppearance {
	return v3.ModelAppearance{DefinitionRGB: [3]byte{255, 255, 255}, Opacity: 255, EffectiveScale: [3]float32{1, 1, 1}}
}
func gpuClassicSource(back, two, animated bool, filter uint32, layers int) string {
	names := []string{"None", "Transparent", "Blend", "Additive", "AddAlpha", "Modulate", "Modulate2x"}
	var material strings.Builder
	for i := 0; i < layers; i++ {
		extra := ""
		if two {
			extra = "TwoSided,"
		}
		fmt.Fprintf(&material, "Layer { FilterMode %s, %s static TextureID 0, static Alpha 1, }", names[filter], extra)
	}
	motion := ""
	if animated {
		motion = `Sequences 1 { Anim "Stand" { Interval {0,1000}, NonLooping, } }
Bone "Root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, Translation 2 { Linear, 0:{0,0,0}, 1000:{256,0,0}, } }
PivotPoints 1 { {0,0,0}, }`
	}
	indices := "0,1,2"
	if back {
		indices = "0,2,1"
	}
	return fmt.Sprintf(`Version { FormatVersion 800, }
%s
Textures 1 { Bitmap { Image "a.blp", } }
Materials 1 { Material {%s} }
Geoset {
 Vertices 3 { {-96,-96,128}, {96,-96,128}, {0,96,128}, }
 Normals 3 { {0,0,1}, {0,0,1}, {0,0,1}, }
 TVertices 3 { {0,0}, {1,0}, {0,1}, }
 VertexGroup {0,0,0,}
 Faces 1 3 { Triangles { {%s}, } }
 Groups 1 1 { Matrices {0}, }
 MaterialID 0,
 MinimumExtent {-96,-96,128}, MaximumExtent {96,96,128},
}`, motion, material.String(), indices)
}
func gpuClassicAsset(key, texture v3.AssetKey, back, two, animated bool, filter uint32, layers int) v3.ModelAsset {
	d, e := mdx.CompileClassic([]byte(gpuClassicSource(back, two, animated, filter, layers)), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if e != nil {
		panic(e)
	}
	return v3.ModelAsset{Key: key, SourceKey: v3.LogicalSourceKey(key), Definition: d, Textures: []v3.ModelTextureBinding{{TextureID: 0, Texture: texture, NativeSamplerFlags: 2, SourceKey: v3.LogicalSourceKey(texture)}}}
}

type gpuClassicTimes struct {
	assets []v3.ModelAsset
	frame  int32
}

func (g gpuClassicTimes) ResolveClassicTime(_ v3.ObjectID, key v3.AssetKey) (mdx.ClassicTime, error) {
	for _, asset := range g.assets {
		if asset.Key == key {
			sequence := asset.Definition.Info().DefaultSequence
			return mdx.ClassicTime{Sequence: sequence, FrameMS: g.frame}, nil
		}
	}
	return mdx.ClassicTime{}, fmt.Errorf("GPU夹具的实例定义未知")
}
func (h *gpuHarness) prepare(t *testing.T) {
	t.Helper()
	s := h.renderer.Status()
	h.sample = max(h.sample, s.ReadySampleSerial) + 1
	if e := h.renderer.PrepareModelFrame(v3.ModelFrameInput{DocID: s.DocID, SimulationRevision: s.DesiredSimulationRevision, SampleSerial: h.sample, TimelineMS: int64(h.frameMS), Times: gpuClassicTimes{h.initial.Models, h.frameMS}}); e != nil {
		t.Fatal(e)
	}
}

type r3GPUObserved struct {
	expected map[uint64][]byte
	ranges   map[uint64]rendering.SceneBufferRange
	result   rendering.SceneFrameCompletion
	seen     bool
}
type r3GPUObserver struct {
	h       *gpuHarness
	frames  map[rendering.SceneFrameIdentity]*r3GPUObserved
	packets map[rendering.SceneFrameIdentity]rendering.SceneFramePacket
}

func r3GPUIdentity(v v3.FrameIdentity) rendering.SceneFrameIdentity {
	return rendering.SceneFrameIdentity{Scene: v.Scene, Token: v.Token, Revision: v.Revision, View: v.View, ViewEpoch: v.ViewEpoch}
}

func (s *r3GPUObserver) CaptureSceneFrame(f engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, e := s.h.renderer.CaptureSceneFrame(f)
	if e != nil {
		return nil, e
	}
	for i := range packets {
		p := &packets[i]
		entry := &r3GPUObserved{expected: map[uint64][]byte{}, ranges: map[uint64]rendering.SceneBufferRange{}}
		for index, upload := range p.Uploads {
			if index == 0 {
				continue
			}
			tag := uint64(0x52330000 + index)
			entry.expected[tag] = append([]byte(nil), upload.Source...)
			entry.ranges[tag] = upload.Target
			p.Readbacks = append(p.Readbacks, rendering.SceneReadback{Tag: tag, Source: upload.Target, Mode: rendering.SceneReadbackObservation})
			p.Passes[len(p.Passes)-1].AfterBarriers = append(p.Passes[len(p.Passes)-1].AfterBarriers, rendering.SceneBarrier{Resource: upload.Target.Resource, Bytes: upload.Target.Bytes, SourceStage: rendering.SceneStageAll, SourceAccess: rendering.SceneAccessTransferWrite, TargetStage: rendering.SceneStageTransfer, TargetAccess: rendering.SceneAccessTransferRead})
		}
		p.Completion = s
		s.frames[p.Identity] = entry
		s.packets[p.Identity] = *p
	}
	return packets, nil
}
func (s *r3GPUObserver) SceneFramePresented(f engine.RenderFrame, ok bool) {
	s.h.renderer.SceneFramePresented(f, ok)
}
func (s *r3GPUObserver) CompleteSceneFrame(c rendering.SceneFrameCompletion) {
	if entry := s.frames[c.Identity]; entry != nil {
		entry.seen = true
		entry.result = c
	}
	s.h.renderer.CompleteSceneFrame(c)
}
func (s *r3GPUObserver) verify(t *testing.T, c v3.CaptureResult) {
	t.Helper()
	if c.Receipt == nil {
		t.Fatal("实际GPU字段读回缺完整截图回执", c.ID, c.State, c.Error)
	}
	identity := r3GPUIdentity(c.Receipt.Identity)
	entry := s.frames[identity]
	if entry == nil || !entry.seen || entry.result.Status != rendering.SceneCompletionCompleted || entry.result.Err != nil || entry.result.Identity != identity || entry.result.Submission != c.Receipt.Submission || entry.result.Flight.Submission != c.Receipt.Submission || entry.result.Flight.DeviceEpoch != c.Receipt.DeviceEpoch || entry.result.Flight.Slot != c.Receipt.FlightSlot || entry.result.Flight.Count != c.Receipt.FlightCount || c.Receipt.CompletedUTC.IsZero() || c.Receipt.PresentedUTC.IsZero() {
		t.Fatal("实际GPU字段读回缺同一完成/flight", entry, c.Receipt)
	}
	found := map[uint64]bool{}
	for _, result := range entry.result.Results {
		want, ok := entry.expected[result.Tag]
		if !ok {
			continue
		}
		if found[result.Tag] || result.Source != entry.ranges[result.Tag] || !bytes.Equal(result.Bytes, want) {
			t.Fatalf("真实GPU上传word/范围不同 tag=%x source=%+v want=%+v got=%x want=%x", result.Tag, result.Source, entry.ranges[result.Tag], result.Bytes, want)
		}
		found[result.Tag] = true
	}
	if len(found) != len(entry.expected) {
		t.Fatal("字段读回不完整", len(found), len(entry.expected))
	}
}

func gpuR3Interior(c v3.CaptureResult, warX, warY float64) [4]byte {
	x, y := int((.5-warX/1024)*float64(c.Width)), int((.5+warY/1024)*float64(c.Height))
	at := (y*int(c.Width) + x) * 4
	return [4]byte(c.RGBA[at : at+4])
}
func gpuR3AssertColor(t *testing.T, id string, got [4]byte, want [4]int, tolerance int) {
	t.Helper()
	for ch, n := range got {
		if int(math.Abs(float64(int(n)-want[ch]))) > tolerance {
			// 颜色差异不破坏下一控例的资源/身份前提，整门保失败并继续收集后续数值。
			t.Errorf("控例%s预定内点颜色越固定%d code域：got=%v want=%v", id, tolerance, got, want)
			return
		}
	}
}

func TestR3RendererActualVulkanClassicPipeline(t *testing.T) {
	input := gpuScene()
	input.Models = []v3.ModelAsset{gpuClassicAsset(v3.AssetKey{3}, v3.AssetKey{2}, false, false, true, 0, 1), gpuClassicAsset(v3.AssetKey{4}, v3.AssetKey{2}, false, true, false, 1, 1), gpuClassicAsset(v3.AssetKey{5}, v3.AssetKey{2}, false, false, false, 2, 2)}
	for i, alpha := range []byte{191, 192} {
		key := v3.AssetKey{byte(10 + i)}
		input.Textures = append(input.Textures, v3.TextureAsset{Key: key, ModelSampler: true, NativeSamplerFlags: 2, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{220, 20, 30, alpha}}}})
		input.Models = append(input.Models, gpuClassicAsset(v3.AssetKey{byte(6 + i)}, key, false, false, false, 1, 1))
	}
	for i, alpha := range []byte{3, 4} {
		key := v3.AssetKey{byte(20 + i)}
		input.Textures = append(input.Textures, v3.TextureAsset{Key: key, ModelSampler: true, NativeSamplerFlags: 2, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{220, 20, 30, alpha}}}})
		input.Models = append(input.Models, gpuClassicAsset(v3.AssetKey{byte(13 + i)}, key, false, false, false, 2, 1))
	}
	// 相同非单位节点scale：一组保API逆转置，多组走原软件3x3，不开启作者scale提示。
	for _, multi := range []bool{false, true} {
		source := strings.Replace(gpuClassicSource(false, false, true, 0, 1), `Bone "Root" {`, `Bone "Root" { Scaling 1 { DontInterp, 0:{2,2,2}, }`, 1)
		key := v3.AssetKey{9}
		if multi {
			key[0] = 8
			source = strings.Replace(source, "VertexGroup {0,0,0,}", "VertexGroup {0,1,1,}", 1)
			source = strings.Replace(source, "Groups 1 1 { Matrices {0}, }", "Groups 2 2 { Matrices {0}, Matrices {0}, }", 1)
		}
		d, e := mdx.CompileClassic([]byte(source), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
		if e != nil {
			t.Fatal(e)
		}
		asset := gpuClassicAsset(key, v3.AssetKey{2}, false, false, true, 0, 1)
		asset.Definition = d
		input.Models = append(input.Models, asset)
	}
	uvTexture := v3.AssetKey{12}
	input.Textures = append(input.Textures, v3.TextureAsset{Key: uvTexture, ModelSampler: true, NativeSamplerFlags: 0, Levels: []rendering.TextureMipRGBA{{Width: 2, Height: 1, Pixels: []byte{200, 10, 20, 255, 10, 20, 200, 255}}}})
	for _, animatedUV := range []bool{false, true} {
		key := v3.AssetKey{11}
		source := gpuClassicSource(false, false, true, 0, 1)
		if animatedUV {
			key[0] = 10
			source = strings.Replace(source, "static TextureID 0,", "TVertexAnimId 0, static TextureID 0,", 1)
			source += ` TextureAnims 1 { TVertexAnim { Translation 1 { DontInterp, 0:{0.5,0,0}, } } }`
		}
		d, e := mdx.CompileClassic([]byte(source), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
		if e != nil {
			t.Fatal(e)
		}
		asset := gpuClassicAsset(key, uvTexture, false, false, true, 0, 1)
		asset.Definition = d
		asset.Textures[0].NativeSamplerFlags = 0
		input.Models = append(input.Models, asset)
	}
	singularSource := strings.Replace(gpuClassicSource(false, false, true, 0, 1), `Bone "Root" {`, `Bone "Root" { Scaling 1 { DontInterp, 0:{1,1,0}, }`, 1)
	singularSource = strings.ReplaceAll(singularSource, "0:{0,0,0}", "0:{0,0,128}")
	singularSource = strings.ReplaceAll(singularSource, "1000:{256,0,0}", "1000:{0,0,128}")
	singularDefinition, e := mdx.CompileClassic([]byte(singularSource), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if e != nil {
		t.Fatal(e)
	}
	singularAsset := gpuClassicAsset(v3.AssetKey{12}, v3.AssetKey{2}, false, false, true, 0, 1)
	singularAsset.Definition = singularDefinition
	input.Models = append(input.Models, singularAsset)
	input.Environment.Unit.Ambient = [3]float32{.25, .25, .25}
	input.Environment.Unit.Directional = []v3.DirectionalLight{{Direction: [3]float32{0, -1, 0}, Diffuse: [3]float32{.5, .5, .5}}}
	input = v3.TakeSceneModelTextures(input)
	h := startGPUScene(t, input)
	observer := &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}
	h.host.SetSceneFrameSource(observer)
	count := len(h.device.LogicalDevice.SwapChain.Images)
	slots := map[uint32]int{}
	epoch := uint64(0)
	for i := 0; i < count*2+2; i++ {
		h.frameMS = 0
		c := h.capture(t, fmt.Sprintf("R3-flight-%d", i))
		observer.verify(t, c)
		slots[c.Receipt.FlightSlot]++
		if epoch == 0 {
			epoch = c.Receipt.DeviceEpoch
		}
		if c.Receipt.DeviceEpoch != epoch || c.Receipt.FlightCount != uint32(count) {
			t.Fatal("flight代或实际配置变化")
		}
		gpuR3AssertColor(t, c.ID, gpuR3Interior(c, 0, -24), [4]int{165, 15, 23, 255}, 1)
		// 首个storage的原12float应为本次identity WORLD48，不用新helper造期望。
		packet := observer.packets[r3GPUIdentity(c.Receipt.Identity)]
		if len(packet.Uploads) < 3 {
			t.Fatal("模型字段没有实际上传")
		}
		words := packet.Uploads[2].Source
		for word := 0; word < 12; word++ {
			want := uint32(0)
			if word == 0 || word == 4 || word == 8 {
				want = 0x3f800000
			}
			if binary.LittleEndian.Uint32(words[word*4:]) != want {
				t.Fatal("独立identity palette word不符", word)
			}
		}
	}
	if len(slots) != count {
		t.Fatal("未覆盖全部实际flight槽", slots, count)
	}
	t.Logf("实际flight=%d，各槽完成=%v，epoch=%d；UNORM内点容差单draw1code/双层2code，边带预排2px", count, slots, epoch)
	h.frameMS = 1000
	moved := h.capture(t, "R3-动画终点")
	observer.verify(t, moved)
	gpuR3AssertColor(t, moved.ID, gpuR3Interior(moved, 256, -24), [4]int{165, 15, 23, 255}, 1)
	gpuR3AssertColor(t, moved.ID, gpuR3Interior(moved, 0, -24), [4]int{20, 180, 30, 255}, 1)
	words := observer.packets[r3GPUIdentity(moved.Receipt.Identity)].Uploads[2].Source
	if binary.LittleEndian.Uint32(words[9*4:]) != math.Float32bits(256) {
		t.Fatal("实际动画palette平移word未到原终点")
	}
	// 同作者播放控制换代和新sample都必须重新Prepare并产生新token。
	if e := h.renderer.SetModelState(v3.ModelState{DocID: input.DocID, SimulationRevision: 2}); e != nil {
		t.Fatal(e)
	}
	h.frameMS = 0
	seek := h.capture(t, "R3-暂停定帧seek")
	observer.verify(t, seek)
	if seek.Receipt.Identity.SimulationRevision != 2 || seek.Receipt.Identity.SampleSerial <= moved.Receipt.Identity.SampleSerial || seek.Receipt.TimelineMS != 0 || seek.Receipt.ModelSampleHash == moved.Receipt.ModelSampleHash {
		t.Fatal("seek票据沿用旧body", seek.Receipt)
	}
	r3DelayedModelPacket(t, h, observer, seek)
	r3AlphaAndLayers(t, h, observer)
	last := r3NormalsAndTXAN(t, h, observer)
	r3RecoverModels(t, h, observer, last)
}

func r3DelayedModelPacket(t *testing.T, h *gpuHarness, observer *r3GPUObserver, previous v3.CaptureResult) {
	t.Helper()
	s := h.renderer.Status()
	id := "R3旧packet延迟"
	if e := h.renderer.RequestCapture(v3.CaptureRequest{DocID: s.DocID, ID: id, Revision: s.AppliedRevision, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision}); e != nil {
		t.Fatal(e)
	}
	h.prepare(t)
	prepared := h.renderer.Status()
	oldFrameMS := h.frameMS
	frame := engine.RenderFrame{Width: int32(h.view.Width), Height: int32(h.view.Height)}
	packets, e := observer.CaptureSceneFrame(frame)
	if e != nil || len(packets) != 1 {
		t.Fatal(e)
	}
	old := packets[0]
	defer old.Lease.Release()
	oldIdentity := v3.FrameIdentity{DocID: s.DocID, Scene: old.Identity.Scene, Token: old.Identity.Token, Revision: old.Identity.Revision, View: old.Identity.View, ViewEpoch: old.Identity.ViewEpoch, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision, SampleSerial: prepared.ReadySampleSerial}
	if previous.Receipt == nil || oldIdentity.Scene != s.Scene || oldIdentity.Revision != s.AppliedRevision || oldIdentity.SampleSerial <= previous.Receipt.Identity.SampleSerial || previous.Receipt.TimelineMS != int64(oldFrameMS) || previous.Receipt.GlobalElapsedMS != 0 {
		t.Fatalf("延迟旧包前置文档/源采样时间不一致：old=%+v previous=%+v frameMS=%d", oldIdentity, previous.Receipt, oldFrameMS)
	}
	// 未提交旧包时准备另一视图/环境/动作并提交新页，禁止覆写旧上传或描述符。
	view := h.view
	view.Revision++
	view.Clear[0] = .25
	if e = h.renderer.SetView(view); e != nil {
		t.Fatal(e)
	}
	h.view = view
	env := h.initial.Environment
	env.Revision = s.EnvironmentRevision + 1
	env.Unit.Ambient = [3]float32{.5, .5, .5}
	if e = h.renderer.SetEnvironment(env); e != nil {
		t.Fatal(e)
	}
	h.initial.Environment = env
	h.frameMS = 1000
	newer := h.capture(t, "R3-新页先实际消费")
	observer.verify(t, newer)
	// capture可在等待前一截图完成时又提交普通帧；先排空新侧，再冻结真实最新双门回执。
	h.device.WaitForSceneTeardown()
	if e = h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	latestState := h.renderer.Status()
	if latestState.LastPresented == nil {
		t.Fatal("新页实际消费后没有最新成功票据", newer.Receipt, latestState)
	}
	latest := *latestState.LastPresented
	if latest.Identity.Token < newer.Receipt.Identity.Token || latest.Identity.Token <= old.Identity.Token || latest.Identity.DocID != s.DocID || latest.Identity.Scene != s.Scene || latest.Identity.Revision != s.AppliedRevision || latest.Identity.View != newer.Receipt.Identity.View || latest.Identity.ViewEpoch != newer.Receipt.Identity.ViewEpoch || latest.Identity.CameraRevision != view.Revision || latest.Identity.EnvironmentRevision != env.Revision || latest.Identity.SimulationRevision != s.DesiredSimulationRevision || latest.Identity.SampleSerial < newer.Receipt.Identity.SampleSerial || latest.TimelineMS != 1000 || latest.GlobalElapsedMS != 0 {
		t.Fatalf("新侧最新回执不是本次真实状态：old=%+v capture=%+v latest=%+v", oldIdentity, newer.Receipt, latest)
	}
	observer.verify(t, v3.CaptureResult{Receipt: &latest})
	t.Logf("迟交前真实基线：旧包token=%d，捕获token=%d，排空后最新token=%d/sample=%d/submission=%d", old.Identity.Token, newer.Receipt.Identity.Token, latest.Identity.Token, latest.Identity.SampleSerial, latest.Submission)
	h.host.SetSceneFrameSource(&oldPacketSource{renderer: h.renderer, packet: old})
	h.host.Render()
	if e = h.host.SceneFrameError(); e != nil {
		t.Fatal(e)
	}
	h.device.WaitForSceneTeardown()
	if e = h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	c, ok := h.renderer.CaptureResult(id)
	if !ok || c.State != v3.CaptureCompleted || c.Receipt == nil || c.Receipt.Identity != oldIdentity || c.Receipt.TimelineMS != int64(oldFrameMS) || c.Receipt.GlobalElapsedMS != 0 || c.Receipt.Submission <= latest.Submission || c.Receipt.DeviceEpoch != latest.DeviceEpoch || c.Width != previous.Width || c.Height != previous.Height || !bytes.Equal(c.RGBA, previous.RGBA) {
		t.Fatal("旧未提交模型页/环境/身份被后来采样与target换代覆写", c.Receipt, c.Error)
	}
	observer.verify(t, c)
	assertLatest := func(stage string) {
		t.Helper()
		actual := h.renderer.Status()
		if actual.LastPresented == nil || *actual.LastPresented != latest || actual.AppliedRevision != s.AppliedRevision || actual.View.Revision != view.Revision || actual.EnvironmentRevision != env.Revision || actual.DesiredSimulationRevision != s.DesiredSimulationRevision {
			t.Fatalf("%s迟到旧模型帧改变真实最新完整票据：old=%+v capture=%+v want=%+v got=%+v state=%+v", stage, c.Receipt, newer.Receipt, latest, actual.LastPresented, actual)
		}
	}
	assertLatest("首次真实完成后")
	// 只重送本包已实际取得的回调，不伪造完成或额外提交；相同旧双门也不能倒退最新值。
	observer.CompleteSceneFrame(observer.frames[old.Identity].result)
	h.renderer.SceneFramePresented(engine.RenderFrame{ScenePackets: []rendering.SceneFramePacket{old}}, true)
	assertLatest("重送真实旧回调后")
	h.renderer.ReleaseCapture(id)
	h.host.SetSceneFrameSource(observer)
}

func r3AlphaAndLayers(t *testing.T, h *gpuHarness, observer *r3GPUObserver) {
	t.Helper()
	o := h.initial.Objects[0]
	o.Asset = v3.AssetKey{4}
	o.Appearance.Opacity = 191
	h.upsert(t, o)
	h.frameMS = 0
	// opacity<255把原cutout提升blend2(ref4)，独立验证真实producer变成24队列。
	c := h.capture(t, "R3-opacity材质分类")
	observer.verify(t, c)
	gpuR3AssertColor(t, c.ID, gpuR3Interior(c, 0, -24), [4]int{170, 60, 30, 207}, 1)
	if h.renderer.Status().Models.Queue24Accepted != 1 || h.renderer.Status().Models.Queue20Accepted != 0 {
		t.Fatal("opacity提升未改变原队列")
	}
	o.Appearance.Opacity = 255
	h.upsert(t, o)
	c = h.capture(t, "R3-filter1分类")
	observer.verify(t, c)
	if h.renderer.Status().Models.Queue20Accepted != 1 {
		t.Fatal("filter1错误转24队列")
	}
	o.Asset = v3.AssetKey{5}
	h.upsert(t, o)
	c = h.capture(t, "R3-双层固定容差")
	observer.verify(t, c)
	// 两个alpha255的blend2层均覆盖目标；本例有效Unit总光=1，期望原纹理数字。
	gpuR3AssertColor(t, c.ID, gpuR3Interior(c, 0, -24), [4]int{220, 20, 30, 255}, 2)
	if h.renderer.Status().Models.Queue24Accepted != 1 {
		t.Fatal("两层GEOS错误拆成24B两个record")
	}
	o.Asset = v3.AssetKey{4}
	o.Appearance.DefinitionRGB = [3]byte{51, 153, 204}
	h.upsert(t, o)
	packed := h.capture(t, "R3-packed-BGRA实际材质")
	observer.verify(t, packed)
	gpuR3AssertColor(t, packed.ID, gpuR3Interior(packed, 0, -24), [4]int{44, 12, 24, 255}, 1)
	packet := observer.packets[r3GPUIdentity(packed.Receipt.Identity)]
	last := packet.Passes[0].Runs[len(packet.Passes[0].Runs)-1]
	if binary.LittleEndian.Uint32(packet.Passes[0].Push[last.PushOffset+16:]) != 0xff3399cc {
		t.Fatal("独立原packed byte没有进入实际push")
	}
	o.Appearance.DefinitionRGB = [3]byte{255, 255, 255}
	o.Asset = v3.AssetKey{6}
	h.upsert(t, o)
	below := h.capture(t, "R3-alpha191拒绝")
	observer.verify(t, below)
	gpuR3AssertColor(t, below.ID, gpuR3Interior(below, 0, -24), [4]int{20, 180, 30, 255}, 1)
	o.Asset = v3.AssetKey{7}
	h.upsert(t, o)
	at := h.capture(t, "R3-alpha192接纳")
	observer.verify(t, at)
	gpuR3AssertColor(t, at.ID, gpuR3Interior(at, 0, -24), [4]int{171, 60, 30, 208}, 1)
	// ref4控例的alpha通道与背景差3/4code，固定1code不能把错误接纳/拒绝藏在近背景RGB中。
	for _, tc := range []struct {
		id      string
		asset   v3.AssetKey
		opacity byte
		want    [4]int
	}{
		{"R3-ref4纹理alpha3拒绝", v3.AssetKey{13}, 255, [4]int{20, 180, 30, 255}},
		{"R3-ref4纹理alpha4接纳", v3.AssetKey{14}, 255, [4]int{23, 177, 30, 251}},
		{"R3-ref4源opacity3拒绝", v3.AssetKey{4}, 3, [4]int{20, 180, 30, 255}},
		{"R3-ref4源opacity4接纳", v3.AssetKey{4}, 4, [4]int{23, 177, 30, 251}},
	} {
		o.Asset = tc.asset
		o.Appearance.Opacity = tc.opacity
		h.upsert(t, o)
		edge := h.capture(t, tc.id)
		observer.verify(t, edge)
		gpuR3AssertColor(t, edge.ID, gpuR3Interior(edge, 0, -24), tc.want, 1)
	}
}

func r3NormalsAndTXAN(t *testing.T, h *gpuHarness, observer *r3GPUObserver) v3.CaptureResult {
	t.Helper()
	env := h.initial.Environment
	env.Revision++
	env.Unit.Ambient = [3]float32{.25, .25, .25}
	if e := h.renderer.SetEnvironment(env); e != nil {
		t.Fatal(e)
	}
	h.initial.Environment = env
	o := h.initial.Objects[0]
	o.Asset = v3.AssetKey{9}
	h.upsert(t, o)
	h.frameMS = 0
	single := h.capture(t, "R3-single原normal分支")
	observer.verify(t, single)
	gpuR3AssertColor(t, single.ID, gpuR3Interior(single, 0, -24), [4]int{110, 10, 15, 255}, 1)
	o.Asset = v3.AssetKey{8}
	h.upsert(t, o)
	multi := h.capture(t, "R3-multi原normal分支")
	observer.verify(t, multi)
	// 原顶点diffuse先将(.25+.5*2)限幅为1，再乘纹理；不能先乘纹理后限幅。
	gpuR3AssertColor(t, multi.ID, gpuR3Interior(multi, 0, -24), [4]int{220, 20, 30, 255}, 1)
	// 原scale提示开启时normalize；TwoSided/负det不能在shader偷偷翻normal。
	o.Appearance.EffectiveScale = [3]float32{2, 2, 2}
	h.upsert(t, o)
	normalized := h.capture(t, "R3-RS143提示")
	observer.verify(t, normalized)
	gpuR3AssertColor(t, normalized.ID, gpuR3Interior(normalized, 0, -24), [4]int{165, 15, 23, 255}, 1)
	o.Appearance = gpuAppearance()
	o.Asset = v3.AssetKey{12}
	h.upsert(t, o)
	singular := h.capture(t, "R3-singular零normal保环境色")
	observer.verify(t, singular)
	gpuR3AssertColor(t, singular.ID, gpuR3Interior(singular, 0, -24), [4]int{55, 5, 8, 255}, 1)
	if h.renderer.Status().Models.NormalFallbackMatrices != 1 {
		t.Fatal("singular实际消费未计数")
	}
	env.Revision++
	env.Unit.Ambient = [3]float32{.5, .5, .5}
	if e := h.renderer.SetEnvironment(env); e != nil {
		t.Fatal(e)
	}
	h.initial.Environment = env
	o.Appearance = gpuAppearance()
	o.World[0] = -1
	o.Asset = v3.AssetKey{4}
	h.upsert(t, o)
	two := h.capture(t, "R3-镜像双面保持原normal")
	observer.verify(t, two)
	gpuR3AssertColor(t, two.ID, gpuR3Interior(two, 0, -24), [4]int{220, 20, 30, 255}, 1)
	o.Asset = v3.AssetKey{3}
	h.upsert(t, o)
	culled := h.capture(t, "R3-镜像单面固定cull")
	observer.verify(t, culled)
	gpuR3AssertColor(t, culled.ID, gpuR3Interior(culled, 0, -24), [4]int{20, 180, 30, 255}, 1)
	o.World = gpuIdentity()
	o.Appearance = gpuAppearance()
	o.Asset = v3.AssetKey{10}
	h.upsert(t, o)
	shifted := h.capture(t, "R3-TXAN48实际UV")
	observer.verify(t, shifted)
	gpuR3AssertColor(t, shifted.ID, gpuR3Interior(shifted, 0, -24), [4]int{10, 20, 200, 255}, 1)
	o.Asset = v3.AssetKey{11}
	h.upsert(t, o)
	reset := h.capture(t, "R3-TXANreset实际UV")
	observer.verify(t, reset)
	gpuR3AssertColor(t, reset.ID, gpuR3Interior(reset, 0, -24), [4]int{200, 10, 20, 255}, 1)
	return reset
}

func r3RecoverModels(t *testing.T, h *gpuHarness, observer *r3GPUObserver, previous v3.CaptureResult) {
	t.Helper()
	model, e := h.renderer.ExportModelState()
	if e != nil {
		t.Fatal(e)
	}
	shadow, e := h.renderer.ExportFixedShadowState()
	if e != nil {
		t.Fatal(e)
	}
	s := h.renderer.Status()
	if model.Info().Revision != shadow.Revision {
		t.Fatal("恢复基底不一致")
	}
	latest := h.initial
	latest.Revision = s.AppliedRevision
	latest.Objects = append([]v3.Object(nil), shadow.Objects...)
	latest.ModelState = v3.ModelState{DocID: s.DocID, SimulationRevision: s.DesiredSimulationRevision}
	latest.FixedShadowState = &shadow
	latest.ModelRecovery = model
	next, e := v3.New(h.device, s.Scene+1)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := next.Close(); e != nil {
			t.Error(e)
		}
	})
	if e = next.SetView(h.view); e != nil {
		t.Fatal(e)
	}
	if e = next.Open(latest); e != nil {
		t.Fatal(e)
	}
	old := h.renderer
	h.renderer = next
	h.initial = latest
	h.host.SetSceneFrameSource(observer)
	if e = old.Close(); e != nil {
		t.Fatal(e)
	}
	c := h.capture(t, "R3-同DocGPU资源恢复")
	observer.verify(t, c)
	if previous.Receipt == nil || c.Receipt.Identity.DocID != s.DocID || c.Receipt.Identity.Scene != s.Scene+1 || c.Receipt.Identity.Revision != s.AppliedRevision || c.Receipt.Identity.CameraRevision != s.View.Revision || c.Receipt.Identity.EnvironmentRevision != s.EnvironmentRevision || c.Receipt.Identity.SimulationRevision != s.DesiredSimulationRevision || c.Receipt.Identity.SampleSerial <= model.Info().LastSampleSerial || c.Receipt.TimelineMS != previous.Receipt.TimelineMS || c.Receipt.GlobalElapsedMS != previous.Receipt.GlobalElapsedMS || c.Width != previous.Width || c.Height != previous.Height || !bytes.Equal(c.RGBA, previous.RGBA) {
		t.Fatalf("实际恢复丢定义/原时刻图像或完整身份：before=%+v checkpoint=%+v after=%+v", previous.Receipt, model.Info(), c.Receipt)
	}
}
