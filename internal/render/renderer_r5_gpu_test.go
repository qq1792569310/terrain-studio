package render_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 独立控例期望只用原整数源色/已定混合公式；不调用生产water颜色、排序或shader造期望。
func r5GPUBlend(src, bg [4]byte, mode uint32) [4]byte {
	if mode < 2 {
		return src
	}
	var out [4]byte
	for i := 0; i < 4; i++ {
		s, d := float64(src[i])/255, float64(bg[i])/255
		var v float64
		switch mode {
		case 2:
			v = s*(float64(src[3])/255) + d*(1-float64(src[3])/255)
		case 3:
			v = s*(float64(src[3])/255) + d
		case 4:
			v = s * d
		case 5:
			v = 2 * s * d
		}
		out[i] = byte(math.Round(min(1, max(0, v)) * 255))
	}
	return out
}
func r5GPUInput(mode uint32, a, b byte) v3.InitialScene {
	s := gpuScene()
	s.DocID = fmt.Sprintf("R5水控例-%d-%d", mode, a)
	s.ModelState.DocID = s.DocID
	s.Objects = nil
	for i := range s.Terrain.Points {
		binary.LittleEndian.PutUint16(s.Terrain.Points[i][2:4], 8320)
		s.Terrain.Points[i][4] |= 0x40
	}
	k0, k1 := v3.AssetKey(sha256.Sum256([]byte{180, 80, 40, a})), v3.AssetKey(sha256.Sum256([]byte{180, 80, 40, b}))
	s.Textures = append(s.Textures, v3.TextureAsset{Key: k0, Sampling: v3.SamplingNativeWater, NativeSamplerFlags: 14, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{180, 80, 40, a}}}}, v3.TextureAsset{Key: k1, Sampling: v3.SamplingNativeWater, NativeSamplerFlags: 14, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{180, 80, 40, b}}}})
	d := v3.WaterDefinition{Key: v3.AssetKey{92}, RowID: "LSha", Frames: []v3.WaterTextureSlot{{Texture: k0, Profile: v3.WaterSlotOrdinary}, {Texture: k1, Profile: v3.WaterSlotOrdinary}}, Cells: 2, TextureRate: 4, Motion: v3.WaterMotion{Min: [3]float32{-1, -1, -1}, Max: [3]float32{1, 1, 2}, Rate: [3]float32{1, 1, 1}}, MinDepth: 0, MaxDepth: 100, DeepLevel: 50, GlobalRGBA: [4]byte{255, 255, 255, 255}, Lighting: true, FilterMode: mode, NativeSamplerFlags: 14}
	for i := range d.DepthRGBA {
		d.DepthRGBA[i] = [4]byte{255, 255, 255, 255}
	}
	s.Water = &v3.WaterSource{Definitions: []v3.WaterDefinition{d}, GroundRules: water.GroundRules{MaxHeight: 1280}, Deformation: v3.WaterDeformationNoneInPreview}
	h, e := v3.WaterCatalogHash(*s.Water)
	if e != nil {
		panic(e)
	}
	s.Water.Phase = v3.WaterFrameInput{CatalogHash: h, Types: []v3.WaterPhaseState{{Definition: d.Key, Direction: [3]int32{1, 1, 1}}}}
	s.Models = append(s.Models, gpuClassicAsset(v3.AssetKey{100}, v3.AssetKey{2}, false, false, false, 2, 1))
	return s
}

type r5GPUSide struct {
	h        *gpuHarness
	observer *r3GPUObserver
	phase    v3.WaterFrameInput
	flights  map[uint32]int
	seen     map[rendering.SceneFrameIdentity]bool
	epoch    uint64
}

func (s *r5GPUSide) prepare(t *testing.T) {
	t.Helper()
	h := s.h
	state := h.renderer.Status()
	h.sample = max(h.sample, state.ReadySampleSerial) + 1
	if e := h.renderer.PrepareModelFrame(v3.ModelFrameInput{DocID: state.DocID, SimulationRevision: state.DesiredSimulationRevision, SampleSerial: h.sample, TimelineMS: int64(h.frameMS), Times: gpuClassicTimes{h.initial.Models, h.frameMS}, Water: &s.phase}); e != nil {
		t.Fatal("实际水/model联合准备", e)
	}
}
func (s *r5GPUSide) recordFlights(t *testing.T) {
	t.Helper()
	if s.seen == nil {
		s.seen = make(map[rendering.SceneFrameIdentity]bool)
	}
	for id, e := range s.observer.frames {
		if !e.seen || e.result.Status != rendering.SceneCompletionCompleted || s.seen[id] {
			continue
		}
		f := e.result.Flight
		if f.Count != uint32(len(s.h.device.LogicalDevice.SwapChain.Images)) || f.Count == 0 || f.Slot >= f.Count || f.DeviceEpoch == 0 {
			t.Fatal("水实际flight配置/身份不符", f)
		}
		if s.epoch == 0 {
			s.epoch = f.DeviceEpoch
		}
		if s.epoch != f.DeviceEpoch {
			t.Fatal("同设备水flight epoch改变", s.epoch, f)
		}
		s.flights[f.Slot]++
		s.seen[id] = true
	}
}
func (s *r5GPUSide) capture(t *testing.T, name string) v3.CaptureResult {
	t.Helper()
	h := s.h
	state := h.renderer.Status()
	id := fmt.Sprintf("R5-%d-%s", state.Scene, name)
	if e := h.renderer.RequestCapture(v3.CaptureRequest{DocID: state.DocID, ID: id, Revision: state.AppliedRevision, CameraRevision: state.View.Revision, EnvironmentRevision: state.EnvironmentRevision, SimulationRevision: state.DesiredSimulationRevision}); e != nil {
		t.Fatal(e)
	}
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
			t.Fatal("实际水截图失败/丢失", id, c.Error)
		}
		if c.State != v3.CaptureCompleted {
			continue
		}
		if c.Receipt == nil || c.Receipt.Identity.DocID != state.DocID || c.Receipt.Identity.Scene != state.Scene || c.Receipt.Identity.Revision != state.AppliedRevision || c.Receipt.Identity.CameraRevision != state.View.Revision || c.Receipt.Identity.EnvironmentRevision != state.EnvironmentRevision || c.Receipt.Identity.SimulationRevision != state.DesiredSimulationRevision || c.Receipt.WaterSampleHash == (v3.AssetKey{}) || c.Receipt.Submission == 0 || c.Receipt.CompletedUTC.IsZero() || c.Receipt.PresentedUTC.IsZero() {
			t.Fatal("实际联合水捕获完整身份不符", c.Receipt, state)
		}
		s.observer.verify(t, c)
		s.recordFlights(t)
		h.renderer.ReleaseCapture(id)
		return c
	}
	t.Fatal("实际水捕获超过有界轮次", h.renderer.Status())
	return v3.CaptureResult{}
}
func r5GPUAssertPixel(t *testing.T, name string, c v3.CaptureResult, x, y int, want [4]byte, tolerance int) {
	t.Helper()
	if x < 2 || y < 2 || x >= int(c.Width)-2 || y >= int(c.Height)-2 {
		t.Fatal("控例落入事前2px栅格边带")
	}
	at := (y*int(c.Width) + x) * 4
	for ch := 0; ch < 4; ch++ {
		if delta := int(c.RGBA[at+ch]) - int(want[ch]); delta < -tolerance || delta > tolerance {
			t.Errorf("%s固定容差%d内点(%d,%d)通道%d got=%v want=%v", name, tolerance, x, y, ch, c.RGBA[at:at+4], want)
			break
		}
	}
}

// 相位期望是事前固定的IEEE位型；同时核对应真实完成packet的全部水push原word。
// 这补充既有buffer传输读回，不把生产upload正文自身当作相位语义期望。
func (s *r5GPUSide) assertVectorPhase(t *testing.T, c v3.CaptureResult, serial uint64, offsets [3]uint32, directions [3]int32, textureTime uint32) {
	t.Helper()
	if len(s.phase.Types) != 1 || c.Receipt == nil {
		t.Fatal("向量控例缺完整单类型phase或实际回执")
	}
	phase := s.phase.Types[0]
	if phase.Definition != s.h.initial.Water.Definitions[0].Key || phase.UpdateSerial != serial || phase.Direction != directions || phase.TextureIndex != 0 || math.Float32bits(phase.TextureTime) != textureTime {
		t.Fatal("实际A输入不同于事前固定的相位身份/serial/时间/槽", phase, serial, textureTime)
	}
	for axis, want := range offsets {
		if math.Float32bits(phase.Offset[axis]) != want {
			t.Fatalf("相位分量%d原位不同 got=%08x want=%08x", axis, math.Float32bits(phase.Offset[axis]), want)
		}
	}
	packet, ok := s.observer.packets[r3GPUIdentity(c.Receipt.Identity)]
	if !ok {
		t.Fatal("向量控例未找到同一真实完成packet")
	}
	wanted := [8]uint32{offsets[0], offsets[1], offsets[2], 0, 256, 1, 0, 0}
	waterRuns := 0
	for _, pass := range packet.Passes {
		for _, run := range pass.Runs {
			if run.PushBytes != 32 {
				continue
			}
			waterRuns++
			if uint64(run.PushOffset)+32 > uint64(len(pass.Push)) {
				t.Fatal("水push范围越出本packet自有正文", run)
			}
			var actual [8]uint32
			for word := range actual {
				actual[word] = binary.LittleEndian.Uint32(pass.Push[int(run.PushOffset)+word*4:])
			}
			if actual != wanted {
				t.Fatalf("完整水push原word不同 got=%08x want=%08x", actual, wanted)
			}
		}
	}
	if waterRuns != 4 {
		t.Fatal("向量控例未保四个实际水源块", waterRuns)
	}
}

func (s *r5GPUSide) install(t *testing.T, input v3.InitialScene) {
	t.Helper()
	h := s.h
	h.device.WaitForSceneTeardown()
	if e := h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	s.recordFlights(t)
	scene := h.renderer.Status().Scene + 1
	h.host.SetSceneFrameSource(nil)
	if e := h.renderer.Close(); e != nil {
		t.Fatal(e)
	}
	r, e := v3.New(h.device, scene)
	if e != nil {
		t.Fatal(e)
	}
	h.renderer = r
	h.initial = input
	h.sample = 0
	if input.ModelRecovery != nil {
		h.sample = input.ModelRecovery.Info().LastSampleSerial
	}
	if e = r.SetView(h.view); e != nil {
		t.Fatal(e)
	}
	if e = r.Open(input); e != nil {
		t.Fatal(e)
	}
	s.phase = input.Water.Phase
	s.phase.Types = append([]v3.WaterPhaseState(nil), input.Water.Phase.Types...)
	s.observer = &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}
	h.host.SetSceneFrameSource(s.observer)
}
func (s *r5GPUSide) delayed(t *testing.T, previous v3.CaptureResult) {
	t.Helper()
	h := s.h
	state := h.renderer.Status()
	id := "R5迟交旧水包"
	if e := h.renderer.RequestCapture(v3.CaptureRequest{DocID: state.DocID, ID: id, Revision: state.AppliedRevision, CameraRevision: state.View.Revision, EnvironmentRevision: state.EnvironmentRevision, SimulationRevision: state.DesiredSimulationRevision}); e != nil {
		t.Fatal(e)
	}
	s.prepare(t)
	prepared := h.renderer.Status()
	packets, e := s.observer.CaptureSceneFrame(engine.RenderFrame{Width: int32(h.view.Width), Height: int32(h.view.Height)})
	if e != nil || len(packets) != 1 {
		t.Fatal(e)
	}
	old := packets[0]
	defer old.Lease.Release()
	oldID := v3.FrameIdentity{DocID: state.DocID, Scene: state.Scene, Token: old.Identity.Token, Revision: state.AppliedRevision, View: old.Identity.View, ViewEpoch: old.Identity.ViewEpoch, CameraRevision: state.View.Revision, EnvironmentRevision: state.EnvironmentRevision, SimulationRevision: state.DesiredSimulationRevision, SampleSerial: prepared.ReadySampleSerial}
	// 旧包已Retain但尚未提交时真正换掉一块水geometry，不能只测push变化。
	change := v3.ChangeSet{DocID: state.DocID, BaseRevision: state.AppliedRevision, Revision: state.AppliedRevision + 1}
	for _, index := range []uint32{0, 1, 9, 10} {
		before := h.initial.Terrain.Points[index]
		after := before
		binary.LittleEndian.PutUint16(after[:2], 8704)
		change.Terrain = append(change.Terrain, v3.TerrainPointChange{Index: index, Before: before, After: after})
	}
	if e = h.renderer.Apply(change); e != nil {
		t.Fatal(e)
	}
	for _, p := range change.Terrain {
		h.initial.Terrain.Points[p.Index] = p.After
	}
	d := h.initial.Water.Definitions[0]
	pd, e := water.CompilePhase(water.PhaseRules{Cells: int32(d.Cells), Min: d.Motion.Min, Max: d.Motion.Max, Rate: d.Motion.Rate, Reverse: d.Motion.ReverseUV, TextureCount: int32(len(d.Frames)), TextureOffset: d.TextureOffset, TextureRate: d.TextureRate})
	if e != nil {
		t.Fatal(e)
	}
	p := s.phase.Types[0]
	advanced, e := pd.Advance(water.PhaseState{Offset: p.Offset, Direction: p.Direction, TextureTime: p.TextureTime, TextureIndex: p.TextureIndex}, .25)
	if e != nil {
		t.Fatal(e)
	}
	p.UpdateSerial++
	p.Offset = advanced.Offset
	p.Direction = advanced.Direction
	p.TextureTime = advanced.TextureTime
	p.TextureIndex = advanced.TextureIndex
	s.phase.Types[0] = p
	v := h.view
	v.Revision++
	v.Clear[0] = .3
	if e = h.renderer.SetView(v); e != nil {
		t.Fatal(e)
	}
	h.view = v
	env := h.initial.Environment
	env.Revision++
	env.Unit.Ambient = [3]float32{.5, .75, .25}
	if e = h.renderer.SetEnvironment(env); e != nil {
		t.Fatal(e)
	}
	h.initial.Environment = env
	newer := s.capture(t, "新水相位和环境先消费")
	h.device.WaitForSceneTeardown()
	if e = h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	latestState := h.renderer.Status()
	if latestState.LastPresented == nil {
		t.Fatal("新水未形成真实latest")
	}
	latest := *latestState.LastPresented
	if latest.Identity.Token < newer.Receipt.Identity.Token || latest.Identity.Token <= old.Identity.Token || latest.WaterSampleHash == previous.Receipt.WaterSampleHash {
		t.Fatal("新水侧基线不完整", latest, newer.Receipt)
	}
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
	if !ok || c.State != v3.CaptureCompleted || c.Receipt == nil || c.Receipt.Identity != oldID || c.Receipt.WaterSampleHash != previous.Receipt.WaterSampleHash || c.Receipt.Submission <= latest.Submission || !bytes.Equal(c.RGBA, previous.RGBA) {
		t.Fatal("旧水包实际像素/phase/hash/完整身份被换代改写", c.Receipt, c.Error, oldID)
	}
	s.observer.verify(t, c)
	if got := h.renderer.Status().LastPresented; got == nil || *got != latest {
		t.Fatal("迟到旧水帧倒退完整票据", got, latest)
	}
	s.observer.CompleteSceneFrame(s.observer.frames[old.Identity].result)
	h.renderer.SceneFramePresented(engine.RenderFrame{ScenePackets: []rendering.SceneFramePacket{old}}, true)
	if got := h.renderer.Status().LastPresented; got == nil || *got != latest {
		t.Fatal("重送真实旧水回调倒退票据")
	}
	h.renderer.ReleaseCapture(id)
	h.host.SetSceneFrameSource(s.observer)
}

func TestR5WaterActualVulkanCompositeAndLifetime(t *testing.T) {
	input := v3.TakeSceneModelTextures(r5GPUInput(2, 128, 192))
	h := startGPUScene(t, input)
	s := &r5GPUSide{h: h, phase: input.Water.Phase, flights: map[uint32]int{}}
	s.phase.Types = append([]v3.WaterPhaseState(nil), s.phase.Types...)
	s.observer = &r3GPUObserver{h: h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}
	t.Cleanup(func() {
		h.host.SetSceneFrameSource(nil)
		if e := h.renderer.Close(); e != nil {
			t.Error(e)
		}
	})
	bg := [4]byte{20, 180, 30, 255}
	base := s.capture(t, "普通水首帧")
	want := r5GPUBlend([4]byte{180, 80, 40, 128}, bg, 2)
	r5GPUAssertPixel(t, "mode2两次原乘色与SrcAlpha", base, 4, 4, want, 1)
	if h.renderer.Status().Water.QueueCollected != 4 || h.renderer.Status().Water.ActiveChunks != 4 {
		t.Fatal("原active水收集没有进入实际共享队列", h.renderer.Status().Water)
	}
	// 真实透明模型与水在同一24B中交错；模型priority0在水-100之后。
	o := v3.Object{ID: v3.ObjectID{Slot: 8, Generation: 1}, Asset: v3.AssetKey{100}, ModelSourceKey: v3.LogicalSourceKey{100}, World: gpuIdentity(), Appearance: gpuAppearance()}
	o.Appearance.Opacity = 128
	h.upsert(t, o)
	h.initial.Objects = []v3.Object{o}
	layered := s.capture(t, "水与透明主网格同队列")
	r5GPUAssertPixel(t, "双层固定合成", layered, int(layered.Width)/2, int(layered.Height)/2, r5GPUBlend([4]byte{220, 20, 30, 128}, want, 2), 2)
	if h.renderer.Status().Models.Queue24Collected != h.renderer.Status().Water.QueueCollected+1 {
		t.Fatal("模型/水没有同producer分母")
	}
	st := h.renderer.Status()
	if e := h.renderer.Apply(v3.ChangeSet{DocID: st.DocID, BaseRevision: st.AppliedRevision, Revision: st.AppliedRevision + 1, Remove: []v3.ObjectID{o.ID}}); e != nil {
		t.Fatal(e)
	}
	h.initial.Objects = nil
	stable := s.capture(t, "撤去透明模型")
	r5GPUAssertPixel(t, "回原水", stable, 4, 4, want, 1)
	// 局部实际高度压到静态水之上：地面遮挡改变、水源bounds新，phase不重置。
	before := h.initial.Terrain.Points[40]
	after := before
	binary.LittleEndian.PutUint16(after[:2], 8448)
	st = h.renderer.Status()
	if e := h.renderer.Apply(v3.ChangeSet{DocID: st.DocID, BaseRevision: st.AppliedRevision, Revision: st.AppliedRevision + 1, Terrain: []v3.TerrainPointChange{{Index: 40, Before: before, After: after}}}); e != nil {
		t.Fatal(e)
	}
	h.initial.Terrain.Points[40] = after
	height := s.capture(t, "合法局部高度水派生")
	r5GPUAssertPixel(t, "水上地形真实深度", height, int(height.Width)/2, int(height.Height)/2, bg, 1)
	r5GPUAssertPixel(t, "局部以外原水", height, 4, 4, want, 1)
	if h.renderer.Status().Water.ChangedChunks == 0 || height.Receipt.Identity.Revision != st.AppliedRevision+1 {
		t.Fatal("局部水派生/作者新票据未同步")
	}
	s.delayed(t, height)
	// 同Doc冷GPU资源恢复必须保CPU phase，不额外Advance0，不重选纹理槽。
	previous := s.capture(t, "恢复前冻结phase")
	cp, e := h.renderer.ExportModelState()
	if e != nil {
		t.Fatal(e)
	}
	shadow, e := h.renderer.ExportFixedShadowState()
	if e != nil {
		t.Fatal(e)
	}
	recovery := h.initial
	recovery.Terrain.Points = append([][7]byte(nil), h.initial.Terrain.Points...)
	recovery.Revision = h.renderer.Status().AppliedRevision
	recovery.ModelRecovery = cp
	recovery.FixedShadowState = &shadow
	ownedWater := *recovery.Water
	ownedWater.Phase = s.phase
	ownedWater.Phase.Types = append([]v3.WaterPhaseState(nil), s.phase.Types...)
	recovery.Water = &ownedWater
	s.install(t, recovery)
	restored := s.capture(t, "同Doc恢复水相位")
	if restored.Receipt.WaterSampleHash != previous.Receipt.WaterSampleHash || !bytes.Equal(restored.RGBA, previous.RGBA) {
		t.Fatal("真实新owner恢复重置水/槽/几何", previous.Receipt, restored.Receipt)
	}
	// 原UV偏移与repeat必须实际改像素；不能用1x1纹理让UV错误失去观察者。
	uvInput := r5GPUInput(0, 255, 254)
	pixels := []byte{255, 0, 0, 255, 255, 0, 0, 255, 0, 0, 255, 255, 0, 0, 255, 255}
	oldTexture := uvInput.Water.Definitions[0].Frames[0].Texture
	uvKey := v3.AssetKey(sha256.Sum256(pixels))
	for i := range uvInput.Textures {
		if uvInput.Textures[i].Key == oldTexture {
			uvInput.Textures[i].Key = uvKey
			uvInput.Textures[i].Levels = []rendering.TextureMipRGBA{{Width: 4, Height: 1, Pixels: pixels}}
		}
	}
	uvInput.Water.Definitions[0].Frames[0].Texture = uvKey
	uvCatalog, err := v3.WaterCatalogHash(*uvInput.Water)
	if err != nil {
		t.Fatal(err)
	}
	uvInput.Water.Phase.CatalogHash = uvCatalog
	s.install(t, uvInput)
	u0 := s.capture(t, "实际纹理UV偏移前")
	s.assertVectorPhase(t, u0, 0, [3]uint32{0, 0, 0}, [3]int32{1, 1, 1}, 0)
	r5GPUAssertPixel(t, "UV蓝半图", u0, 4, 4, [4]byte{0, 0, 255, 255}, 1)
	uvDef := uvInput.Water.Definitions[0]
	uvPhase, err := water.CompilePhase(water.PhaseRules{Cells: int32(uvDef.Cells), Min: uvDef.Motion.Min, Max: uvDef.Motion.Max, Rate: uvDef.Motion.Rate, Reverse: uvDef.Motion.ReverseUV, TextureCount: 2, TextureOffset: 0, TextureRate: 4})
	if err != nil {
		t.Fatal(err)
	}
	advanced, err := uvPhase.Advance(uvPhase.InitialState(), 128)
	if err != nil {
		t.Fatal(err)
	}
	s.phase.Types[0] = v3.WaterPhaseState{Definition: uvDef.Key, UpdateSerial: 1, Offset: advanced.Offset, Direction: advanced.Direction, TextureTime: advanced.TextureTime, TextureIndex: advanced.TextureIndex}
	u1 := s.capture(t, "实际纹理UV偏移后")
	s.assertVectorPhase(t, u1, 1, [3]uint32{0xbf000000, 0xbf000000, 0x40000000}, [3]int32{1, 1, -1}, 0x43000000)
	r5GPUAssertPixel(t, "UV平移到红半图", u1, 4, 4, [4]byte{255, 0, 0, 255}, 1)
	if u0.Receipt.WaterSampleHash == u1.Receipt.WaterSampleHash || bytes.Equal(u0.RGBA, u1.RGBA) {
		t.Fatal("UV实际输入未消费")
	}
	// 4×4四象限是二维非对称源；U/Z保持0，只有V从0前进3/8。
	// 固定比例内点的原V约5/16，前后都在两行同色的平台内；负号或错轴不会得到黄色。
	vInput := r5GPUInput(0, 255, 254)
	quadrants := [4][4]byte{{255, 0, 0, 255}, {0, 0, 255, 255}, {0, 255, 0, 255}, {255, 255, 0, 255}}
	vectorPixels := make([]byte, 4*4*4)
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			color := quadrants[(y/2)*2+x/2]
			copy(vectorPixels[(y*4+x)*4:], color[:])
		}
	}
	vOldTexture := vInput.Water.Definitions[0].Frames[0].Texture
	vTexture := v3.AssetKey(sha256.Sum256(vectorPixels))
	for i := range vInput.Textures {
		if vInput.Textures[i].Key == vOldTexture {
			vInput.Textures[i].Key = vTexture
			vInput.Textures[i].Levels = []rendering.TextureMipRGBA{{Width: 4, Height: 4, Pixels: vectorPixels}}
		}
	}
	vDefinition := &vInput.Water.Definitions[0]
	vDefinition.Frames[0].Texture = vTexture
	vDefinition.Motion = v3.WaterMotion{Min: [3]float32{-256, -256, 0}, Max: [3]float32{256, 256, 0}, Rate: [3]float32{0, 96, 0}}
	vCatalog, err := v3.WaterCatalogHash(*vInput.Water)
	if err != nil {
		t.Fatal(err)
	}
	vInput.Water.Phase.CatalogHash = vCatalog
	s.install(t, vInput)
	v0 := s.capture(t, "二维纹理V单轴构造态")
	vX, vY := int(v0.Width)/16, 5*int(v0.Height)/64
	r5GPUAssertPixel(t, "V单轴前右上蓝象限", v0, vX, vY, [4]byte{0, 0, 255, 255}, 1)
	s.assertVectorPhase(t, v0, 0, [3]uint32{0, 0, 0}, [3]int32{1, 1, 1}, 0)
	vPhase, err := water.CompilePhase(water.PhaseRules{Cells: 2, Min: vDefinition.Motion.Min, Max: vDefinition.Motion.Max, Rate: vDefinition.Motion.Rate, TextureCount: 2, TextureRate: 4})
	if err != nil {
		t.Fatal(err)
	}
	vAdvanced, err := vPhase.Advance(vPhase.InitialState(), 1)
	if err != nil {
		t.Fatal(err)
	}
	s.phase.Types[0] = v3.WaterPhaseState{Definition: vDefinition.Key, UpdateSerial: 1, Offset: vAdvanced.Offset, Direction: vAdvanced.Direction, TextureTime: vAdvanced.TextureTime, TextureIndex: vAdvanced.TextureIndex}
	v1 := s.capture(t, "二维纹理V单轴三分之八")
	s.assertVectorPhase(t, v1, 1, [3]uint32{0, 0x3ec00000, 0}, [3]int32{1, 1, 1}, 0x3f800000)
	r5GPUAssertPixel(t, "V单轴后右下黄象限", v1, vX, vY, [4]byte{255, 255, 0, 255}, 1)
	if v0.Receipt.WaterSampleHash == v1.Receipt.WaterSampleHash || bytes.Equal(v0.RGBA, v1.RGBA) {
		t.Fatal("二维纹理V单轴没有形成不同实际消费")
	}
	// 固定不透明三角形原Z128，实例Y平移-80后为48；水静态Z32从其下方推进到64。
	// 相机保持俯视，中心内点在三角形内；仅Z会改变两者深度顺序，U/V和纹理槽均固定。
	zInput := r5GPUInput(0, 255, 254)
	zDefinition := &zInput.Water.Definitions[0]
	zDefinition.Motion = v3.WaterMotion{Min: [3]float32{-256, -256, 0}, Max: [3]float32{256, 256, 64}, Rate: [3]float32{0, 0, 32}}
	zCatalog, err := v3.WaterCatalogHash(*zInput.Water)
	if err != nil {
		t.Fatal(err)
	}
	zInput.Water.Phase.CatalogHash = zCatalog
	zInput.Models = append(zInput.Models, gpuClassicAsset(v3.AssetKey{101}, v3.AssetKey{2}, false, false, false, 0, 1))
	zOccluder := v3.Object{ID: v3.ObjectID{Slot: 9, Generation: 1}, Asset: v3.AssetKey{101}, ModelSourceKey: v3.LogicalSourceKey{101}, World: gpuIdentity(), Appearance: gpuAppearance()}
	zOccluder.World[13] = -80
	zInput.Objects = []v3.Object{zOccluder}
	s.install(t, zInput)
	z0 := s.capture(t, "水Z32低于固定遮挡48")
	zX, zY := int(z0.Width)/2, int(z0.Height)/2
	s.assertVectorPhase(t, z0, 0, [3]uint32{0, 0, 0}, [3]int32{1, 1, 1}, 0)
	r5GPUAssertPixel(t, "Z推进前固定不透明遮挡", z0, zX, zY, [4]byte{220, 20, 30, 255}, 1)
	zPhase, err := water.CompilePhase(water.PhaseRules{Cells: 2, Min: zDefinition.Motion.Min, Max: zDefinition.Motion.Max, Rate: zDefinition.Motion.Rate, TextureCount: 2, TextureRate: 4})
	if err != nil {
		t.Fatal(err)
	}
	zAdvanced, err := zPhase.Advance(zPhase.InitialState(), 1)
	if err != nil {
		t.Fatal(err)
	}
	s.phase.Types[0] = v3.WaterPhaseState{Definition: zDefinition.Key, UpdateSerial: 1, Offset: zAdvanced.Offset, Direction: zAdvanced.Direction, TextureTime: zAdvanced.TextureTime, TextureIndex: zAdvanced.TextureIndex}
	z1 := s.capture(t, "水Z64高于固定遮挡48")
	s.assertVectorPhase(t, z1, 1, [3]uint32{0, 0, 0x42000000}, [3]int32{1, 1, 1}, 0x3f800000)
	r5GPUAssertPixel(t, "Z推进后水越过固定高度", z1, zX, zY, [4]byte{180, 80, 40, 255}, 1)
	if z0.Receipt.WaterSampleHash == z1.Receipt.WaterSampleHash || bytes.Equal(z0.RGBA, z1.RGBA) || h.renderer.Status().Models.Queue20Collected != 1 || h.renderer.Status().Models.Queue24Collected != 4 {
		t.Fatal("Z控例缺实际深度交叉或固定模型/水队列", h.renderer.Status().Models)
	}
	// 非对称原byte色/全局色，再乘>1的Unit灯：先clamp灯和会明显失败。
	// R89g：Game水面无ObjectLUT（batch03 §2）。Object行2/3仍填非白，作为“不再乘Object行”的反证：
	// 顶点色＝(201,147,93,233)×(253,128,99,200)/255＝(199,73,36,182)；×灯(3,1.5,8)夹1后×贴图(180,80,40)
	// 得(180,34,40,182)。旧值(180,27,9,182)含Object行(117,203,51)，先clamp灯和得(140,23,6)。
	colorInput := r5GPUInput(0, 255, 254)
	cd := &colorInput.Water.Definitions[0]
	cd.GlobalRGBA = [4]byte{253, 128, 99, 200}
	for i := range cd.DepthRGBA {
		cd.DepthRGBA[i] = [4]byte{201, 147, 93, 233}
	}
	for row := 2; row < 4; row++ {
		for i := 0; i < 256; i++ {
			colorInput.Shade.LUT[row][i] = [4]byte{117, 203, 51, 0}
		}
	}
	colorInput.Environment.Unit.Ambient = [3]float32{3, 1.5, 8}
	colorHash, err := v3.WaterCatalogHash(*colorInput.Water)
	if err != nil {
		t.Fatal(err)
	}
	colorInput.Water.Phase.CatalogHash = colorHash
	s.install(t, colorInput)
	colored := s.capture(t, "原整数色与原限幅次序")
	r5GPUAssertPixel(t, "量化先于顶点DNC且alpha独立", colored, 4, 4, [4]byte{180, 34, 40, 182}, 1)
	// 六种原mode与191/192、3/4分类均在本门实际执行，数值差异Errorf集中收集。
	for mode := uint32(0); mode <= 5; mode++ {
		a, b := byte(128), byte(192)
		if mode == 0 {
			a, b = 3, 4
		}
		if mode == 1 {
			a, b = 191, 192
		}
		if mode == 2 {
			a, b = 3, 4
		}
		candidate := r5GPUInput(mode, a, b)
		s.install(t, candidate)
		for slot, alpha := range []byte{a, b} {
			if slot != 0 {
				d := candidate.Water.Definitions[0]
				pd, e := water.CompilePhase(water.PhaseRules{Cells: int32(d.Cells), Min: d.Motion.Min, Max: d.Motion.Max, Rate: d.Motion.Rate, Reverse: d.Motion.ReverseUV, TextureCount: 2, TextureOffset: 0, TextureRate: 4})
				if e != nil {
					t.Fatal(e)
				}
				v, e := pd.Advance(pd.InitialState(), .25)
				if e != nil || v.TextureIndex != 1 {
					t.Fatal("边界控例的真实A相位未选第二原槽", v, e)
				}
				s.phase.Types[0] = v3.WaterPhaseState{Definition: d.Key, UpdateSerial: 1, Offset: v.Offset, Direction: v.Direction, TextureTime: v.TextureTime, TextureIndex: v.TextureIndex}
			}
			c := s.capture(t, fmt.Sprintf("mode%d-slot%d", mode, slot))
			reject := mode == 1 && alpha < 192 || mode >= 2 && alpha < 4
			expected := bg
			if !reject {
				expected = r5GPUBlend([4]byte{180, 80, 40, alpha}, bg, mode)
			}
			r5GPUAssertPixel(t, fmt.Sprintf("mode%d alpha%d", mode, alpha), c, 4, 4, expected, 1)
			at := (4*int(c.Width) + 4) * 4
			actual := c.RGBA[at : at+4]
			if reject && !bytes.Equal(actual, bg[:]) {
				t.Errorf("mode%d alpha%d原GEQUAL拒绝分类非背景: %v", mode, alpha, actual)
			}
			if !reject && bytes.Equal(actual, bg[:]) {
				t.Errorf("mode%d alpha%d原GEQUAL接纳被错拒，不能以1code容差掩盖", mode, alpha)
			}
		}
	}
	h.device.WaitForSceneTeardown()
	if e = h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	s.recordFlights(t)
	actualCount := uint32(len(h.device.LogicalDevice.SwapChain.Images))
	for slot := uint32(0); slot < actualCount; slot++ {
		if s.flights[slot] == 0 {
			t.Fatal("本水门缺实际活跃flight", slot, actualCount, s.flights)
		}
	}
	t.Logf("普通水实际设备epoch=%d，各真实flight观测=%v；同Vulkan独立控例，非原D3D8 framebuffer oracle", s.epoch, s.flights)
}
