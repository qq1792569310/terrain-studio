package render_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r4GPUSide struct {
	h         *gpuHarness
	observer  *r3GPUObserver
	reference bool
	name      string
}

type r4GPUResult struct {
	capture v3.CaptureResult
	packet  rendering.SceneFramePacket
	stats   v3.ModelFrameStats
}

func (s *r4GPUSide) prepare(t *testing.T) uint64 {
	t.Helper()
	h := s.h
	state := h.renderer.Status()
	h.sample = max(h.sample, state.ReadySampleSerial) + 1
	input := v3.ModelFrameInput{DocID: state.DocID, SimulationRevision: state.DesiredSimulationRevision, SampleSerial: h.sample, TimelineMS: int64(h.frameMS), Times: gpuClassicTimes{h.initial.Models, h.frameMS}}
	var err error
	if s.reference {
		// 此桥只在_test文件中；不能再调用h.capture让自动生产Prepare覆盖旧参考。
		err = v3.PrepareR4ReferenceModelFrame(h.renderer, input)
	} else {
		err = h.renderer.PrepareModelFrame(input)
	}
	if err != nil {
		t.Fatal(s.name, "实际准备失败", err)
	}
	return h.sample
}

func (s *r4GPUSide) capture(t *testing.T, name string) r4GPUResult {
	t.Helper()
	h := s.h
	state := h.renderer.Status()
	id := "R4-" + s.name + "-" + name
	if e := h.renderer.RequestCapture(v3.CaptureRequest{DocID: state.DocID, ID: id, Revision: state.AppliedRevision, CameraRevision: state.View.Revision, EnvironmentRevision: state.EnvironmentRevision, SimulationRevision: state.DesiredSimulationRevision}); e != nil {
		t.Fatal(e)
	}
	h.host.SetSceneFrameSource(s.observer)
	stats := make(map[uint64]v3.ModelFrameStats)
	for attempt := 0; attempt < 64; attempt++ {
		serial := s.prepare(t)
		stats[serial] = h.renderer.Status().Models
		h.host.Render()
		if e := h.host.SceneFrameError(); e != nil {
			t.Fatal(e)
		}
		if e := h.device.PollSceneCompletions(); e != nil {
			t.Fatal(e)
		}
		c, ok := h.renderer.CaptureResult(id)
		if !ok || c.State == v3.CaptureFailed {
			t.Fatal("实际GPU捕获丢失或失败", id, c.Error)
		}
		if c.State != v3.CaptureCompleted {
			continue
		}
		if c.Receipt == nil || c.Receipt.Identity.DocID != state.DocID || c.Receipt.Identity.Scene != state.Scene || c.Receipt.Identity.Revision != state.AppliedRevision || c.Receipt.Identity.CameraRevision != state.View.Revision || c.Receipt.Identity.EnvironmentRevision != state.EnvironmentRevision || c.Receipt.Identity.SimulationRevision != state.DesiredSimulationRevision || c.Receipt.TimelineMS != int64(h.frameMS) || c.Receipt.GlobalElapsedMS != 0 || c.Receipt.ModelSampleHash == (v3.AssetKey{}) {
			t.Fatal("实际新sample/当前Time/完整捕获身份不符", c.Receipt, state)
		}
		prepared, found := stats[c.Receipt.Identity.SampleSerial]
		if !found {
			t.Fatal("不能把latest统计冒为捕获帧统计", c.Receipt, stats)
		}
		s.observer.verify(t, c)
		h.renderer.ReleaseCapture(id)
		return r4GPUResult{capture: c, packet: s.observer.packets[r3GPUIdentity(c.Receipt.Identity)], stats: prepared}
	}
	t.Fatal("实际GPU未在有界轮次完成", id, h.renderer.Status())
	return r4GPUResult{}
}

func r4GPUAssertPair(t *testing.T, name string, a, b r4GPUResult) {
	t.Helper()
	if a.capture.Width != b.capture.Width || a.capture.Height != b.capture.Height || len(a.capture.RGBA) != len(b.capture.RGBA) || len(a.packet.Uploads) != len(b.packet.Uploads) || len(a.packet.Passes) != len(b.packet.Passes) {
		t.Fatal("cache/reference完整输出结构不同", name)
	}
	for i, u := range a.packet.Uploads {
		v := b.packet.Uploads[i]
		if u.Target.Bytes != v.Target.Bytes || !bytes.Equal(u.Source, v.Source) {
			t.Fatalf("%s实际旧参考/新页上传不同 index=%d got=%x want=%x", name, i, u.Source, v.Source)
		}
	}
	for i, p := range a.packet.Passes {
		q := b.packet.Passes[i]
		if !bytes.Equal(p.Push, q.Push) || len(p.Runs) != len(q.Runs) {
			t.Fatal("cache/reference实际push/队列长度不同", name, i)
		}
		for j, x := range p.Runs {
			y := q.Runs[j]
			if x.IndexCount != y.IndexCount || x.FirstIndex != y.FirstIndex || x.VertexOffset != y.VertexOffset || x.InstanceCount != y.InstanceCount || x.FirstInstance != y.FirstInstance || x.PushOffset != y.PushOffset || x.PushBytes != y.PushBytes {
				t.Fatal("cache/reference实际draw次序不同", name, i, j)
			}
		}
	}
	// 同设备、同输入、同shader的两条实际链要求exact；未扩大R3预设分析像素容差。
	if !bytes.Equal(a.capture.RGBA, b.capture.RGBA) {
		for i, v := range a.capture.RGBA {
			if i >= len(b.capture.RGBA) || v != b.capture.RGBA[i] {
				t.Errorf("%s cache/reference实际图像首差byte=%d got=%d want=%d", name, i, v, b.capture.RGBA[i])
				break
			}
		}
	}
}

func r4GPUDelayed(t *testing.T, side *r4GPUSide, previous r4GPUResult) {
	t.Helper()
	h := side.h
	state := h.renderer.Status()
	id := "R4-" + side.name + "-迟交旧包"
	if e := h.renderer.RequestCapture(v3.CaptureRequest{DocID: state.DocID, ID: id, Revision: state.AppliedRevision, CameraRevision: state.View.Revision, EnvironmentRevision: state.EnvironmentRevision, SimulationRevision: state.DesiredSimulationRevision}); e != nil {
		t.Fatal(e)
	}
	serial := side.prepare(t)
	frame := engine.RenderFrame{Width: int32(h.view.Width), Height: int32(h.view.Height)}
	packets, e := side.observer.CaptureSceneFrame(frame)
	if e != nil || len(packets) != 1 {
		t.Fatal(e)
	}
	old := packets[0]
	defer old.Lease.Release()
	identity := v3.FrameIdentity{DocID: state.DocID, Scene: state.Scene, Token: old.Identity.Token, Revision: state.AppliedRevision, View: old.Identity.View, ViewEpoch: old.Identity.ViewEpoch, CameraRevision: state.View.Revision, EnvironmentRevision: state.EnvironmentRevision, SimulationRevision: state.DesiredSimulationRevision, SampleSerial: serial}
	oldTime := h.frameMS
	v := h.view
	v.Revision++
	v.Clear[0] = .25
	if e = h.renderer.SetView(v); e != nil {
		t.Fatal(e)
	}
	h.view = v
	env := h.initial.Environment
	env.Revision++
	env.Unit.Ambient = [3]float32{.25, .5, .75}
	if e = h.renderer.SetEnvironment(env); e != nil {
		t.Fatal(e)
	}
	h.initial.Environment = env
	h.frameMS = 250
	newer := side.capture(t, "新包先完成")
	h.device.WaitForSceneTeardown()
	if e = h.device.PollSceneCompletions(); e != nil {
		t.Fatal(e)
	}
	latestState := h.renderer.Status()
	if latestState.LastPresented == nil {
		t.Fatal("排空新侧后缺真实双门回执")
	}
	latest := *latestState.LastPresented
	if latest.Identity.Token < newer.capture.Receipt.Identity.Token || latest.Identity.Token <= old.Identity.Token || latest.Identity.CameraRevision != v.Revision || latest.Identity.EnvironmentRevision != env.Revision || latest.TimelineMS != 250 {
		t.Fatal("新侧最新基线不属于本次实际状态", latest, newer.capture.Receipt)
	}
	side.observer.verify(t, v3.CaptureResult{Receipt: &latest})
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
	if !ok || c.State != v3.CaptureCompleted || c.Receipt == nil || c.Receipt.Identity != identity || c.Receipt.TimelineMS != int64(oldTime) || c.Receipt.GlobalElapsedMS != 0 || c.Receipt.Submission <= latest.Submission || c.Receipt.DeviceEpoch != latest.DeviceEpoch || !bytes.Equal(c.RGBA, previous.capture.RGBA) {
		t.Fatal("迟交旧包的数据/真实完成/完整旧身份改变", side.name, c.Receipt, c.Error)
	}
	side.observer.verify(t, c)
	assertLatest := func() {
		actual := h.renderer.Status()
		if actual.LastPresented == nil || *actual.LastPresented != latest || actual.AppliedRevision != state.AppliedRevision || actual.View.Revision != v.Revision || actual.EnvironmentRevision != env.Revision {
			t.Fatal("迟到旧回调倒退真实最新完整票据", side.name, latest, actual.LastPresented)
		}
	}
	assertLatest()
	side.observer.CompleteSceneFrame(side.observer.frames[old.Identity].result)
	h.renderer.SceneFramePresented(engine.RenderFrame{ScenePackets: []rendering.SceneFramePacket{old}}, true)
	assertLatest()
	h.renderer.ReleaseCapture(id)
	h.host.SetSceneFrameSource(side.observer)
}

func r4GPURecover(t *testing.T, side *r4GPUSide) r4GPUResult {
	t.Helper()
	h := side.h
	cp, e := h.renderer.ExportModelState()
	if e != nil {
		t.Fatal(e)
	}
	shadow, e := h.renderer.ExportFixedShadowState()
	if e != nil || cp.Info().Revision != shadow.Revision {
		t.Fatal("恢复基底不一致", e)
	}
	state := h.renderer.Status()
	input := h.initial
	input.Revision = state.AppliedRevision
	input.Objects = append([]v3.Object(nil), shadow.Objects...)
	input.ModelState = v3.ModelState{DocID: state.DocID, SimulationRevision: state.DesiredSimulationRevision}
	input.ModelRecovery, input.FixedShadowState = cp, &shadow
	next, e := v3.New(h.device, state.Scene+10)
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
	if e = next.Open(input); e != nil {
		t.Fatal(e)
	}
	if next.Status().Models.SnapshotCacheEntries != 0 || next.Status().Models.SnapshotCacheBytes != 0 {
		t.Fatal("新GPU owner错误继承旧cache")
	}
	old := h.renderer
	h.renderer, h.initial = next, input
	if e = old.Close(); e != nil {
		t.Fatal(e)
	}
	c := side.capture(t, "同Doc资源恢复")
	if c.capture.Receipt.Identity.Scene != state.Scene+10 || c.capture.Receipt.Identity.DocID != state.DocID || c.capture.Receipt.Identity.Revision != state.AppliedRevision || c.capture.Receipt.Identity.SampleSerial <= cp.Info().LastSampleSerial || c.capture.Receipt.TimelineMS != int64(h.frameMS) {
		t.Fatal("恢复丢当前时间或真实新身份", c.capture.Receipt)
	}
	return c
}

func TestR4RendererActualVulkanSnapshotsAndFrozenPages(t *testing.T) {
	input := gpuScene()
	input.Models = []v3.ModelAsset{gpuClassicAsset(v3.AssetKey{3}, v3.AssetKey{2}, false, false, true, 0, 2)}
	step := gpuClassicAsset(v3.AssetKey{6}, v3.AssetKey{2}, false, false, true, 0, 2)
	stepSource := strings.Replace(gpuClassicSource(false, false, true, 0, 2), "Translation 2 { Linear,", "Translation 2 { DontInterp,", 1)
	d, e := mdx.CompileClassic([]byte(stepSource), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if e != nil {
		t.Fatal(e)
	}
	step.Definition = d
	input.Models = append(input.Models, step)
	input.Shade.ShadowEnabled = true
	for i := 0; i < 256; i++ {
		input.Shade.LUT[3][i] = [4]byte{64, 128, 255, 255}
	}
	// 在Open前独立转交点正文，使实际renderer与各自Before证据同源，不跨owner共享可写点。
	cachedInput := input
	cachedInput.Terrain.Points = append([][7]byte(nil), input.Terrain.Points...)
	referenceInput := input
	referenceInput.Terrain.Points = append([][7]byte(nil), input.Terrain.Points...)
	h := startGPUScene(t, cachedInput)
	r, e := v3.New(h.device, 902)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := r.Close(); e != nil {
			t.Error(e)
		}
	})
	if e = r.SetView(h.view); e != nil {
		t.Fatal(e)
	}
	if e = r.Open(referenceInput); e != nil {
		t.Fatal(e)
	}
	ref := &gpuHarness{host: h.host, device: h.device, renderer: r, view: h.view, initial: referenceInput}
	sides := []*r4GPUSide{{h: h, name: "snapshot"}, {h: ref, reference: true, name: "reference"}}
	for _, side := range sides {
		side.observer = &r3GPUObserver{h: side.h, frames: map[rendering.SceneFrameIdentity]*r3GPUObserved{}, packets: map[rendering.SceneFrameIdentity]rendering.SceneFramePacket{}}
	}
	count := uint32(len(h.device.LogicalDevice.SwapChain.Images))
	if count == 0 {
		t.Fatal("真实交换链没有活跃flight")
	}
	var baseline [2]r4GPUResult
	for index, side := range sides {
		slots := map[uint32]int{}
		epoch := uint64(0)
		for i := uint32(0); i < count*2+2; i++ {
			c := side.capture(t, fmt.Sprintf("flight-%d", i))
			if i == 0 {
				baseline[index] = c
				if !side.reference && (c.stats.SamplerCalls != 1 || c.stats.ReusedSnapshots != 0) {
					t.Fatal("实际冷帧被latest热统计替代", c.stats)
				}
			} else if !side.reference && (c.stats.ReusedSnapshots != 1 || c.stats.SamplerCalls != 0 || c.stats.PaletteCopiedBytes != 0) {
				t.Fatal("实际热帧没有正文复用", c.stats)
			}
			p := c.capture.Receipt
			if p.FlightCount != count || p.FlightSlot >= count || epoch != 0 && epoch != p.DeviceEpoch {
				t.Fatal("实际flight/epoch不一致", side.name, p)
			}
			epoch = p.DeviceEpoch
			slots[p.FlightSlot]++
		}
		if len(slots) != int(count) {
			t.Fatal("本侧没有覆盖全部真实flight", side.name, count, slots)
		}
		t.Logf("%s真实flight=%d，各槽=%v，epoch=%d", side.name, count, slots, epoch)
	}
	r4GPUAssertPair(t, "cold", baseline[0], baseline[1])
	pair := func(name string, reuse bool) [2]r4GPUResult {
		t.Helper()
		var out [2]r4GPUResult
		for i, side := range sides {
			out[i] = side.capture(t, name)
		}
		r4GPUAssertPair(t, name, out[0], out[1])
		if reuse && (out[0].stats.ReusedSnapshots != 1 || out[0].stats.SamplerCalls != 0) || !reuse && out[0].stats.SamplerCalls != 1 {
			t.Fatal("实际采样/复用分类不符", name, out[0].stats)
		}
		var encoded uint64
		for _, u := range out[0].packet.Uploads[1:] {
			encoded += uint64(len(u.Source))
		}
		t.Logf("%s：捕获sample=%d，逻辑实例=%d/palette=%dB，实际Sample=%d/reuse=%d/复制group=%dB，当前可见draw模型编码含uniform=%dB；两字节域不可混同", name, out[0].capture.Receipt.Identity.SampleSerial, out[0].stats.SampledInstances, out[0].stats.PaletteBytes, out[0].stats.SamplerCalls, out[0].stats.ReusedSnapshots, out[0].stats.PaletteCopiedBytes, encoded)
		return out
	}
	for _, side := range sides {
		side.h.frameMS = 250
	}
	pair("动态实际miss", false)
	pair("相同当前时间hit", true)
	for _, side := range sides {
		o := input.Objects[0]
		o.Asset = step.Key
		side.h.upsert(t, o)
	}
	pair("独立source新运行体miss", false)
	for _, side := range sides {
		side.h.frameMS = 500
	}
	pair("step平台新时间hit", true)
	for _, side := range sides {
		side.h.frameMS = 1000
	}
	pair("step边界miss", false)
	for _, side := range sides {
		o := input.Objects[0]
		o.Asset, o.World[12], o.Appearance.Opacity = step.Key, 32, 128
		side.h.upsert(t, o)
	}
	pair("World与实际透明producer", false)
	for _, side := range sides {
		before := side.h.initial.Terrain.Points[40]
		after := before
		word := binary.LittleEndian.Uint16(before[:2])
		low := (word & 0x3fff) + 512
		if low > 0x3fff {
			t.Fatal("高度夹具超出原低十四位")
		}
		binary.LittleEndian.PutUint16(after[:2], word&0xc000|low)
		s := side.h.renderer.Status()
		if e := side.h.renderer.Apply(v3.ChangeSet{DocID: s.DocID, BaseRevision: s.AppliedRevision, Revision: s.AppliedRevision + 1, Terrain: []v3.TerrainPointChange{{Index: 40, Before: before, After: after}}}); e != nil {
			t.Fatal(e)
		}
		side.h.initial.Terrain.Points[40] = after
	}
	pair("合法高度更新保模型正文hit", true)
	for _, side := range sides {
		// 此处明确测试注入实际Object LUT；作者Apply仍不开放B4 bit7。
		lut := side.h.initial.Shade.LUT
		lut[2][0] = [4]byte{64, 128, 255, 255}
		s := side.h.renderer.Status()
		if e := v3.SetR4TestObjectLUT(side.h.renderer, s.DocID, s.AppliedRevision, [2][256][4]byte{lut[2], lut[3]}); e != nil {
			t.Fatal(e)
		}
		side.h.initial.Shade.LUT = lut
	}
	pair("测试注入Object LUT变化的实际miss", false)
	for _, side := range sides {
		v := side.h.view
		v.Revision++
		v.View[12] = 24
		v.NativeCamera.Eye[0] = 10
		if e := side.h.renderer.SetView(v); e != nil {
			t.Fatal(e)
		}
		side.h.view = v
		env := side.h.initial.Environment
		env.Revision++
		env.Unit.Ambient = [3]float32{.5, .5, .5}
		if e := side.h.renderer.SetEnvironment(env); e != nil {
			t.Fatal(e)
		}
		side.h.initial.Environment = env
	}
	previous := pair("当前相机环境与target新页hit", true)
	for i, side := range sides {
		r4GPUDelayed(t, side, previous[i])
	}
	var recovered [2]r4GPUResult
	for i, side := range sides {
		recovered[i] = r4GPURecover(t, side)
	}
	r4GPUAssertPair(t, "同Doc恢复冷memo", recovered[0], recovered[1])
	if recovered[0].stats.SamplerCalls != 1 || recovered[0].stats.ReusedSnapshots != 0 {
		t.Fatal("恢复仍借旧cache", recovered[0].stats)
	}
	pair("恢复后合法hit", true)
}
