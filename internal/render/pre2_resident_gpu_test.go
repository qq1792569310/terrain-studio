//go:build windows

package render_test

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type pre2ResidentGPUObserver struct {
	t             *testing.T
	renderer      *v3.Renderer
	mu            sync.Mutex
	completion    rendering.SceneFrameCompletion
	duplicateNext bool
	replay        *rendering.SceneFramePacket
}
type pre2ResidentGPUSink struct {
	observer *pre2ResidentGPUObserver
	original rendering.SceneFrameCompletionSink
}

func (sink pre2ResidentGPUSink) CompleteSceneFrame(value rendering.SceneFrameCompletion) {
	sink.original.CompleteSceneFrame(value)
	if value.Status == rendering.SceneCompletionCompleted {
		sink.observer.mu.Lock()
		sink.observer.completion = value
		sink.observer.mu.Unlock()
	}
}
func (o *pre2ResidentGPUObserver) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	packets, err := o.renderer.CaptureSceneFrame(frame)
	if err != nil {
		return nil, err
	}
	for i := range packets {
		v3.R37TestResidentReadbacks(o.t, o.renderer, &packets[i])
		packets[i].Completion = pre2ResidentGPUSink{o, packets[i].Completion}
	}
	if o.duplicateNext && len(packets) == 1 {
		o.duplicateNext = false
		repeated, err := o.renderer.CaptureSceneFrame(frame)
		if err != nil {
			return nil, err
		}
		if len(repeated) != 1 {
			o.t.Fatal("同顺序捕获未产生重送包")
		}
		v3.R37TestResidentReadbacks(o.t, o.renderer, &repeated[0])
		repeated[0].Completion = pre2ResidentGPUSink{o, repeated[0].Completion}
		o.replay = &repeated[0]
	}
	return packets, nil
}
func (o *pre2ResidentGPUObserver) SceneFramePresented(frame engine.RenderFrame, presented bool) {
	o.renderer.SceneFramePresented(frame, presented)
}
func (o *pre2ResidentGPUObserver) data(t *testing.T) (states, particles, output []byte) {
	t.Helper()
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.completion.Submission == 0 || o.completion.Flight.DeviceEpoch == 0 {
		t.Fatal("没有真实GPU观察完成")
	}
	for _, result := range o.completion.Results {
		switch result.Tag {
		case 371:
			states = result.Bytes
		case 372:
			particles = result.Bytes
		case 373:
			output = result.Bytes
		}
	}
	if len(states) < 32 || len(particles) < 32 || len(output) < 88 {
		t.Fatal("GPU观察缺少打包正文")
	}
	return
}

func pre2ResidentGPUCapture(t *testing.T, h *gpuHarness, rt *v3.R13TestRuntime, input v3.ModelFrameInput, id string) (v3.CaptureResult, *mdx.PRE2ResidentFrame) {
	t.Helper()
	status := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{ID: id, DocID: status.DocID, Revision: status.AppliedRevision, CameraRevision: status.View.Revision, EnvironmentRevision: status.EnvironmentRevision, SimulationRevision: status.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for attempt := 0; attempt < 64; attempt++ {
		if attempt > 0 {
			input = v3.R37TestResidentInput(t, h.renderer, rt, false, 0, input.PRE2Resident)
		}
		if err := h.renderer.PrepareModelFrame(input); err != nil {
			t.Fatal("驻留合法输入未到GPU", err)
		}
		h.host.Render()
		if err := h.host.SceneFrameError(); err != nil {
			t.Fatal(err)
		}
		h.device.WaitForSceneTeardown()
		if err := h.device.PollSceneCompletions(); err != nil {
			t.Fatal(err)
		}
		capture, ok := h.renderer.CaptureResult(id)
		if !ok || capture.State == v3.CaptureFailed {
			t.Fatal("驻留截图失败", capture.Error)
		}
		if capture.State != v3.CaptureCompleted {
			continue
		}
		stats := h.renderer.Status().PRE2GPU
		if capture.Receipt == nil || capture.Receipt.Submission == 0 || stats.CompletedToken != capture.Receipt.Identity.Token || stats.CompletedSubmission != capture.Receipt.Submission || stats.DeviceEpoch != capture.Receipt.DeviceEpoch || stats.PreparedEmitters != 1 || stats.Emitters != 1 || stats.StorageBytes == 0 {
			t.Fatal("驻留完成统计与真实回执不同", stats, capture.Receipt)
		}
		if cpu := rt.System.Cost(); cpu.LiveParticles != 0 || cpu.AllocatedParticles != 0 || cpu.ResidentEmitters != 1 {
			t.Fatal("驻留实例仍在CPU运行粒子池", cpu)
		}
		h.renderer.ReleaseCapture(id)
		return capture, input.PRE2Resident
	}
	t.Fatal("驻留GPU完成超过既有64次等待界")
	return v3.CaptureResult{}, nil
}

func pre2ResidentAssertMotion(t *testing.T, observer *pre2ResidentGPUObserver, want []float32) ([]byte, []byte) {
	t.Helper()
	states, particles, output := observer.data(t)
	count := int(binary.LittleEndian.Uint32(states[16:]))
	if count != len(want) {
		t.Fatalf("GPU出生/回收数量 got=%d want=%d", count, len(want))
	}
	var z []float32
	for i := 0; i < count; i++ {
		p := particles[i*32:]
		x, y := math.Float32frombits(binary.LittleEndian.Uint32(p)), math.Float32frombits(binary.LittleEndian.Uint32(p[4:]))
		if x != 0 || y != 0 {
			t.Fatal("零宽长/纬度产生侧向运动", i, x, y)
		}
		z = append(z, math.Float32frombits(binary.LittleEndian.Uint32(p[8:])))
	}
	sort.Slice(z, func(i, j int) bool { return z[i] < z[j] })
	for i := range want {
		if math.Abs(float64(z[i]-want[i])) > 1e-6 {
			t.Fatalf("恒速/重力独立预期：got=%v want=%v", z, want)
		}
	}
	// 固定World把局部Z正向映为VIEW深度正向；GPU最大深度必须排在前面。
	previous := float32(math.Inf(1))
	for i := 0; i < count; i++ {
		index := binary.LittleEndian.Uint32(output[(21+i)*4:])
		if int(index) >= count {
			t.Fatal("GPU活动索引越界", index, count)
		}
		value := math.Float32frombits(binary.LittleEndian.Uint32(particles[int(index)*32+8:]))
		if value > previous {
			t.Fatal("GPU需深度排序源未按降深度输出")
		}
		previous = value
	}
	if binary.LittleEndian.Uint32(output[64:]) != 6 || binary.LittleEndian.Uint32(output[68:]) != uint32(count) {
		t.Fatal("间接绘制没有使用GPU活动数量")
	}
	return append([]byte(nil), states...), append([]byte(nil), particles[:count*32]...)
}

func TestPRE2ResidentSimulationGPU(t *testing.T) {
	if os.Getenv("TERRAIN_V3_GPU_TEST") != "1" {
		t.Skip("需根显式执行PRE2驻留真实GPU父")
	}
	directory := os.Getenv("TERRAIN_V3_PRE2_RESIDENT_GPU_OUTPUT_DIRECTORY")
	if directory != "" {
		if !filepath.IsAbs(directory) {
			t.Fatal("GPU输出槽必须由根预建绝对路径")
		}
		if info, err := os.Stat(directory); err != nil || !info.IsDir() {
			t.Fatal("GPU输出槽不存在", err)
		}
	}
	scene, rt := v3.R37TestResidentFixture(t, gpuScene())
	scene.Objects[0].World = [16]float32{0: 1, 6: 1, 9: -1, 12: 17, 13: -23, 14: 31, 15: 1}
	h := startGPUScene(t, scene)
	r6GPUResize(t, h, r101GPUWidth, r101GPUHeight)
	h.view = r101GPUView()
	if err := h.renderer.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err := h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	h.host.Window.Poll()
	r6GPUAssertClient(t, h, r101GPUWidth, r101GPUHeight)
	if err := h.device.LogicalDevice.RemakeSwapChain(h.host.Window, h.host.Window.GpuInstance, h.device); err != nil {
		t.Fatal(err)
	}
	if !h.renderer.PRE2ResidentAvailable() {
		t.Fatal("真实GPU父要求compute驻留能力")
	}
	observer := &pre2ResidentGPUObserver{t: t, renderer: h.renderer, duplicateNext: true}
	h.host.SetSceneFrameSource(observer)
	// 首个.25秒只捕获后取消；第二个不同参数命令必须连同首个一起提交。
	input := v3.R37TestResidentInput(t, h.renderer, rt, true, .25, nil)
	if err := h.renderer.PrepareModelFrame(input); err != nil {
		t.Fatal(err)
	}
	packets, err := h.renderer.CaptureSceneFrame(engine.RenderFrame{Width: r101GPUWidth, Height: r101GPUHeight})
	if err != nil || len(packets) != 1 {
		t.Fatal("合法驻留取消未到Capture", err)
	}
	for _, packet := range packets {
		packet.Lease.Release()
		h.renderer.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: packet.Identity, Status: rendering.SceneCompletionCancelled})
	}
	input = v3.R37TestResidentInput(t, h.renderer, rt, true, .25, nil)
	capture, last := pre2ResidentGPUCapture(t, h, rt, input, "驻留取消后双步")
	if directory != "" {
		r97GPUWritePNG(t, filepath.Join(directory, "resident-visible.png"), capture)
	}
	originalState, originalParticles := pre2ResidentAssertMotion(t, observer, []float32{.9375, 1.75})
	r101GPUControl(t, capture, "驻留材质可见", [2]int{160, 120}, [4]byte{220, 20, 30, 255})
	// 两包按捕获原序真实提交；第二包仍携带同一迁移和Serial，直接验证GPU幂等门。
	if observer.replay == nil {
		t.Fatal("GPU重送包没有冻结")
	}
	h.host.SetSceneFrameSource(&oldPacketSource{renderer: h.renderer, packet: *observer.replay})
	h.host.Render()
	if err := h.host.SceneFrameError(); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err := h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	replayState, replayParticles := pre2ResidentAssertMotion(t, observer, []float32{.9375, 1.75})
	if !bytes.Equal(originalState, replayState) || !bytes.Equal(originalParticles, replayParticles) {
		t.Fatal("重复GPU迁移/命令复写或重放模拟")
	}
	observer.replay = nil
	h.host.SetSceneFrameSource(observer)
	// 同Serial新帧不再出生、积分或抽取seed。
	beforeState, beforeParticles := pre2ResidentAssertMotion(t, observer, []float32{.9375, 1.75})
	input = v3.R37TestResidentInput(t, h.renderer, rt, false, 0, last)
	_, last = pre2ResidentGPUCapture(t, h, rt, input, "驻留同序重送")
	state, particles := pre2ResidentAssertMotion(t, observer, []float32{.9375, 1.75})
	if !bytes.Equal(beforeState, state) || !bytes.Equal(beforeParticles, particles) {
		t.Fatal("同Serial重新执行GPU模拟")
	}
	input = v3.R37TestResidentInput(t, h.renderer, rt, true, .25, nil)
	_, last = pre2ResidentGPUCapture(t, h, rt, input, "驻留第三步")
	beforeState, beforeParticles = pre2ResidentAssertMotion(t, observer, []float32{.9375, 1.75, 2.4375})
	input = v3.R37TestResidentInput(t, h.renderer, rt, true, 0, nil)
	_, last = pre2ResidentGPUCapture(t, h, rt, input, "驻留暂停")
	state, particles = pre2ResidentAssertMotion(t, observer, []float32{.9375, 1.75, 2.4375})
	if !bytes.Equal(beforeState[8:], state[8:]) || !bytes.Equal(beforeParticles, particles) {
		t.Fatal("暂停参数命令推进了GPU正文")
	}
	// 同设备新renderer共享store，旧renderer释放后仍保持粒子、seed、累计和最后Serial。
	old := h.renderer
	recovered := scene
	recovered.ModelRecovery, err = old.ExportModelState()
	if err != nil {
		t.Fatal(err)
	}
	shadow, err := old.ExportFixedShadowState()
	if err != nil {
		t.Fatal(err)
	}
	recovered.FixedShadowState = &shadow
	next, err := v3.New(h.device, 902)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		h.host.SetSceneFrameSource(nil)
		if err := next.Close(); err != nil {
			t.Error(err)
		}
	})
	if err = next.SetView(h.view); err == nil {
		err = next.Open(recovered)
	}
	if err == nil {
		err = next.SharePRE2ResidentState(old)
	}
	if err != nil {
		t.Fatal("同设备暖恢复", err)
	}
	h.renderer = next
	observer.renderer = next
	if err = old.Close(); err != nil {
		t.Fatal(err)
	}
	input = v3.R37TestResidentInput(t, next, rt, false, 0, last)
	_, last = pre2ResidentGPUCapture(t, h, rt, input, "驻留暖恢复")
	restoredState, restoredParticles := pre2ResidentAssertMotion(t, observer, []float32{.9375, 1.75, 2.4375})
	if !bytes.Equal(state, restoredState) || !bytes.Equal(particles, restoredParticles) {
		t.Fatal("同设备恢复丢失GPU持续状态")
	}
	input = v3.R37TestResidentInput(t, next, rt, true, .25, nil)
	growth, err := input.PRE2Resident.BorrowUpdate(0)
	if err != nil || growth.Rate != 8 || growth.Capacity != 9 {
		t.Fatal("合法rate轨道未到暖增容", growth, err)
	}
	if err = next.PrepareModelFrame(input); err != nil {
		t.Fatal(err)
	}
	growingPackets, err := next.CaptureSceneFrame(engine.RenderFrame{Width: r101GPUWidth, Height: r101GPUHeight})
	if err != nil || len(growingPackets) != 1 {
		t.Fatal("暖增容未到捕获", err)
	}
	for _, packet := range growingPackets {
		packet.Lease.Release()
		next.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: packet.Identity, Status: rendering.SceneCompletionCancelled})
	}
	input = v3.R37TestResidentInput(t, next, rt, false, 0, input.PRE2Resident)
	observer.duplicateNext = true
	final, _ := pre2ResidentGPUCapture(t, h, rt, input, "驻留寿命回收")
	grownState, grownParticles := pre2ResidentAssertMotion(t, observer, []float32{.9375, .9375, 1.75, 2.4375})
	wantSeed := binary.LittleEndian.Uint32(restoredState[8:])
	for range 12 {
		wantSeed = wantSeed*1664525 + 1013904223
	}
	if next.Status().PRE2GPU.Capacity != 9 || binary.LittleEndian.Uint32(grownState[8:]) != wantSeed || binary.LittleEndian.Uint64(grownState) != growth.Serial {
		t.Fatal("暖增容重置seed/Serial或容量错误", next.Status().PRE2GPU)
	}
	if observer.replay == nil {
		t.Fatal("暖迁移重送包缺失")
	}
	h.host.SetSceneFrameSource(&oldPacketSource{renderer: next, packet: *observer.replay})
	h.host.Render()
	if err := h.host.SceneFrameError(); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err := h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	replayedState, replayedParticles := pre2ResidentAssertMotion(t, observer, []float32{.9375, .9375, 1.75, 2.4375})
	if !bytes.Equal(grownState, replayedState) || !bytes.Equal(grownParticles, replayedParticles) {
		t.Fatal("暖布局迁移重送不幂等")
	}
	observer.replay = nil
	h.host.SetSceneFrameSource(observer)
	if directory != "" {
		r97GPUWritePNG(t, filepath.Join(directory, "resident-recovered.png"), final)
	}
	t.Logf("PRE2驻留真实GPU完成：%+v", next.Status().PRE2GPU)
}
