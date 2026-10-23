package render_test

import (
	"bytes"
	"fmt"
	"math"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	v3 "terrainstudiokaijuv3/internal/render"
)

// 只复用真实设备/host夹具；本门的计数、seam、采样与blend期望不调用render内部helper。
type gpuR2Reference struct {
	input         v3.InitialScene
	raw, combined []byte
}

func gpuR2Scene() v3.InitialScene {
	s := gpuScene()
	for i := 0; i < len(s.Textures[0].Levels[0].Pixels); i += 4 {
		copy(s.Textures[0].Levels[0].Pixels[i:], []byte{255, 255, 255, 255})
	}
	blue := make([]byte, 256*256*4)
	for i := 0; i < len(blue); i += 4 {
		copy(blue[i:], []byte{32, 64, 224, 255})
	}
	s.Terrain.GroundTiles = append(s.Terrain.GroundTiles, 123)
	s.Ground = append(s.Ground, v3.GroundTexture{TileID: 123, Texture: v3.AssetKey{7}, Columns: 4})
	s.Textures = append(s.Textures, v3.TextureAsset{Key: v3.AssetKey{7}, Sampling: v3.SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 256, Height: 256, Pixels: blue}}})
	s.Shade = v3.ShadeSource{ShadowEnabled: true, BoundaryEnabled: true, SavedPresent: true, SavedSHD: make([]byte, 32*32)}
	s.Shade.SavedSHD[2*32+3] = 255
	s.Terrain.Points[10][4] |= 128
	for row := 0; row < 4; row++ {
		for i := 0; i < 256; i++ {
			s.Shade.LUT[row][i] = [4]byte{0, 0, 0, byte(i)}
		}
	}
	m := v3.FixedShadowMask{Key: v3.AssetKey{31}, Width: 12, Height: 12, AnchorX: 6, AnchorY: 6, Mask: bytes.Repeat([]byte{255}, 144)}
	s.ShadowMasks = []v3.FixedShadowMask{m}
	s.Objects = nil
	for i := uint32(1); i <= 8; i++ {
		s.Objects = append(s.Objects, v3.Object{ID: v3.ObjectID{Slot: i, Generation: 1}, ShadowOnly: true, ShadowMask: m.Key, World: gpuIdentity()})
	}
	return s
}

func newGPUR2Reference(input v3.InitialScene) *gpuR2Reference {
	input.Terrain.Points = append([][7]byte(nil), input.Terrain.Points...)
	r := &gpuR2Reference{input: input, raw: make([]byte, 1024)}
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			at := y*32 + x
			if input.Shade.SavedSHD[at] != 0 {
				r.raw[at] = 97
			}
			for cy := max(0, y/4-1); cy <= min(7, y/4+1); cy++ {
				for cx := max(0, x/4-1); cx <= min(7, x/4+1); cx++ {
					p := input.Terrain.Points[cy*9+cx]
					if (p[3]&64 != 0 || p[4]&128 != 0) && x >= cx*4-1 && x < cx*4+5 && y >= cy*4-1 && y < cy*4+5 {
						r.raw[at] |= 16
					}
				}
			}
		}
	}
	for _, o := range input.Objects {
		r.stamp(o, true)
	}
	r.smooth()
	return r
}

func (r *gpuR2Reference) stamp(o v3.Object, add bool) {
	mask := r.input.ShadowMasks[0]
	x0 := int(math.Trunc((float64(o.World[12])+512)/32)) - int(mask.AnchorX)
	y0 := int(math.Trunc((float64(o.World[14])+512)/32)) - int(mask.AnchorY)
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			sx, sy := x-x0, int(mask.Height)-1-y+y0
			if sx < 0 || sy < 0 || sx >= 12 || sy >= 12 || mask.Mask[sy*12+sx] == 0 {
				continue
			}
			at := y*32 + x
			value := r.raw[at]
			count := int(value/2) % 8
			if add && count == 7 || !add && count == 0 {
				continue
			}
			if add {
				count++
			} else {
				count--
			}
			n := count + int(value&1)
			v := 0
			if n != 0 {
				v = min(32*(n+2), 240)
			}
			r.raw[at] = value&17 | byte(count*2) | byte(v/32*32)
		}
	}
}

func (r *gpuR2Reference) smooth() {
	r.combined = append(r.combined[:0], r.raw...)
	for x := 0; x < 32; x++ {
		v := byte((int(r.combined[15*32+x]) + int(r.combined[16*32+x])) / 2)
		r.combined[15*32+x], r.combined[16*32+x] = v, v
	}
	for y := 0; y < 32; y++ {
		v := byte((int(r.combined[y*32+15]) + int(r.combined[y*32+16])) / 2)
		r.combined[y*32+15], r.combined[y*32+16] = v, v
	}
}

func (r *gpuR2Reference) expected(px, py int, width, height uint32) ([4]float64, float64) {
	wx := 512 * (1 - 2*(float64(px)+.5)/float64(width))
	wy := 1024 * ((float64(py)+.5)/float64(height) - .5)
	gx, gy := (wx+512)/128, (wy+512)/128
	tx, ty := min(7, int(gx)), min(7, int(gy))
	base := [3]float64{255, 255, 255}
	for _, c := range [4][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		if r.input.Terrain.Points[(ty+c[1])*9+tx+c[0]][4]&15 != 0 {
			base = [3]float64{32, 64, 224}
		}
	}
	cx, cy := int(gx)/4, int(gy)/4
	// 原16像素receiver UV端点0.625/16与15.625/16；模拟实际linearClamp的四点采样。
	sx, sy := (gx-float64(cx*4))*3.75+.125, (gy-float64(cy*4))*3.75+.125
	x0, y0 := int(math.Floor(sx)), int(math.Floor(sy))
	fx, fy := sx-float64(x0), sy-float64(y0)
	alpha := 0.0
	for j := 0; j < 2; j++ {
		for i := 0; i < 2; i++ {
			at := (cy*16+min(15, max(0, y0+j)))*32 + cx*16 + min(15, max(0, x0+i))
			row := 0
			if r.raw[at]&16 != 0 {
				row = 1
			}
			weightX, weightY := 1-fx, 1-fy
			if i == 1 {
				weightX = fx
			}
			if j == 1 {
				weightY = fy
			}
			alpha += float64(r.input.Shade.LUT[row][r.combined[at]][3]) * weightX * weightY
		}
	}
	out := [4]float64{base[0], base[1], base[2], 255}
	if alpha >= 4 {
		for i := 0; i < 3; i++ {
			out[i] *= 1 - alpha/255
		}
		out[3] = 255 - alpha + alpha*alpha/255
	}
	return out, alpha
}

func (r *gpuR2Reference) assert(t *testing.T, c v3.CaptureResult) {
	t.Helper()
	r.smooth()
	checked, shadowed := 0, 0
	maximum := 0.0
	for y := 2; y < int(c.Height)-2; y += 3 {
		for x := 2; x < int(c.Width)-2; x += 3 {
			want, alpha := r.expected(x, y, c.Width, c.Height)
			// 原alpha门已在R1单独验；本门避开线性采样落在阈值一位内的不确定舍入。
			if alpha > 3 && alpha < 5 {
				continue
			}
			at := (y*int(c.Width) + x) * 4
			for channel := 0; channel < 4; channel++ {
				difference := math.Abs(float64(c.RGBA[at+channel]) - want[channel])
				maximum = max(maximum, difference)
				if difference > 1.6 {
					t.Fatalf("R2实际局部纹理/bshd/seam/LUT/UNORM首差pixel=%d,%d channel=%d got=%v want=%v alpha=%.8f", x, y, channel, c.RGBA[at:at+4], want, alpha)
				}
			}
			checked++
			if alpha > 32 {
				shadowed++
			}
		}
	}
	if checked < 100 || shadowed < 8 {
		t.Fatal("实际读回没有足够地表和bitmap样本", checked, shadowed)
	}
	t.Logf("R2读回revision=%d slot=%d/%d checked=%d shadowed=%d maxUNORMError=%.6f", c.Receipt.Identity.Revision, c.Receipt.FlightSlot, c.Receipt.FlightCount, checked, shadowed, maximum)
}

func TestR2RendererLocalTexturesAndBitmapShadow(t *testing.T) {
	input := gpuR2Scene()
	ref := newGPUR2Reference(input)
	h := startGPUScene(t, input)
	initial := h.capture(t, "R2冷八重叠")
	ref.assert(t, initial)
	stats := h.renderer.Status().Stats
	before := ref.input.Terrain.Points[40]
	after := before
	after[4], after[5] = 1, 31
	s := h.renderer.Status()
	if err := h.renderer.Apply(v3.ChangeSet{DocID: s.DocID, BaseRevision: s.AppliedRevision, Revision: s.AppliedRevision + 1, Terrain: []v3.TerrainPointChange{{Index: 40, Before: before, After: after}}, Dirty: []v3.DirtyChunk{{X: 1, Y: 1, Mask: v3.DirtyGroundMaterial}}}); err != nil {
		t.Fatal(err)
	}
	ref.input.Terrain.Points[40] = after
	painted := h.capture(t, "R2局部地表纹理")
	ref.assert(t, painted)
	if bytes.Equal(initial.RGBA, painted.RGBA) || h.renderer.Status().Stats.ChangedChunks != 4 || h.renderer.Status().Stats.TextureAssets != stats.TextureAssets {
		t.Fatal("普通point/material未进实际四块或重登原纹理")
	}
	removed := input.Objects[7]
	s = h.renderer.Status()
	if err := h.renderer.Apply(v3.ChangeSet{DocID: s.DocID, BaseRevision: s.AppliedRevision, Revision: s.AppliedRevision + 1, Remove: []v3.ObjectID{removed.ID}, ObjectEvents: []v3.ObjectEvent{{Kind: v3.ObjectEventRemove, ID: removed.ID}}}); err != nil {
		t.Fatal(err)
	}
	ref.stamp(removed, false)
	deleted := h.capture(t, "R2八重叠热删除")
	ref.assert(t, deleted)
	if bytes.Equal(painted.RGBA, deleted.RGBA) {
		t.Fatal("饱和热count7→6未进入真实LUT消费")
	}
	s = h.renderer.Status()
	if err := h.renderer.Apply(v3.ChangeSet{DocID: s.DocID, BaseRevision: s.AppliedRevision, Revision: s.AppliedRevision + 1, Upsert: []v3.Object{removed}, ObjectEvents: []v3.ObjectEvent{{Kind: v3.ObjectEventAdd, ID: removed.ID}}}); err != nil {
		t.Fatal(err)
	}
	ref.stamp(removed, true)
	undo := h.capture(t, "R2热Undo重加")
	ref.assert(t, undo)
	if !bytes.Equal(painted.RGBA, undo.RGBA) {
		t.Fatal("原热Undo端点未恢复同图")
	}
	old := input.Objects[0]
	moved := old
	moved.World[12] = 128
	s = h.renderer.Status()
	if err := h.renderer.Apply(v3.ChangeSet{DocID: s.DocID, BaseRevision: s.AppliedRevision, Revision: s.AppliedRevision + 1, Updated: []v3.ObjectUpdate{{Before: old, After: moved, ChangeMask: v3.ObjectChangePosition}}, ObjectEvents: []v3.ObjectEvent{{Kind: v3.ObjectEventUpdate, ID: old.ID}}}); err != nil {
		t.Fatal(err)
	}
	ref.stamp(old, false)
	ref.stamp(moved, true)
	moveImage := h.capture(t, "R2跨seam局部位图移动")
	ref.assert(t, moveImage)
	work := h.renderer.Status().ShadowUpdate
	if work.MaskPixels != 288 || work.TouchedCells > 288 || work.CombinedCells > 1152 || work.TouchedChunks > 4 || h.renderer.Status().Stats.ModelAssets != stats.ModelAssets {
		t.Fatal("实际局部工作/模型目录边界失效", work)
	}
	scaled := moved
	scaled.World[0] = 2
	s = h.renderer.Status()
	if err := h.renderer.Apply(v3.ChangeSet{DocID: s.DocID, BaseRevision: s.AppliedRevision, Revision: s.AppliedRevision + 1, Updated: []v3.ObjectUpdate{{Before: moved, After: scaled, ChangeMask: v3.ObjectChangeScale}}, ObjectEvents: []v3.ObjectEvent{{Kind: v3.ObjectEventUpdate, ID: moved.ID}}}); err != nil {
		t.Fatal(err)
	}
	scaleImage := h.capture(t, "R2仅scale不重挂")
	ref.assert(t, scaleImage)
	if !bytes.Equal(scaleImage.RGBA, moveImage.RGBA) || h.renderer.Status().ShadowUpdate.MaskPixels != 0 {
		t.Fatal("固定bitmap错误受scale影响")
	}
	gpuR2DelayedOld(t, h, ref, scaleImage, input.Objects[1])
	gpuR2RecoverWarm(t, h, ref)
}

func gpuR2RecoverWarm(t *testing.T, h *gpuHarness, ref *gpuR2Reference) {
	t.Helper()
	cp, err := h.renderer.ExportFixedShadowState()
	if err != nil || !bytes.Equal(cp.Runtime, ref.raw) {
		t.Fatal("实际owner导出的暖计数与独立热参考不同", err)
	}
	var before v3.Object
	for _, o := range cp.Objects {
		if o.ID.Slot == 3 {
			before = o
			break
		}
	}
	if before.ID.Generation == 0 {
		t.Fatal("恢复夹具缺少目标真实对象")
	}
	after := before
	after.World[12] = -128
	delta := v3.ChangeSet{DocID: cp.DocID, BaseRevision: cp.Revision, Revision: cp.Revision + 1, Updated: []v3.ObjectUpdate{{Before: before, After: after, ChangeMask: v3.ObjectChangePosition}}, ObjectEvents: []v3.ObjectEvent{{Kind: v3.ObjectEventUpdate, ID: before.ID}}}
	latest := ref.input
	latest.DocID, latest.Revision = cp.DocID, delta.Revision
	latest.Terrain.Points = append([][7]byte(nil), ref.input.Terrain.Points...)
	latest.Objects = append([]v3.Object(nil), cp.Objects...)
	for i := range latest.Objects {
		if latest.Objects[i].ID == before.ID {
			latest.Objects[i] = after
		}
	}
	modelCP, err := h.renderer.ExportModelState()
	if err != nil {
		t.Fatal(err)
	}
	latest.ModelRecovery = modelCP
	latest.FixedShadowState, latest.PendingShadowChanges = &cp, []v3.ChangeSet{delta}
	// 模拟同文档资源owner重建及author已提交但尚未Apply的tail；不运行失败GPU命令。
	scene := h.renderer.Status().Scene + 1
	recovered, err := v3.New(h.device, scene)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		h.host.SetSceneFrameSource(nil)
		if err := recovered.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := recovered.SetView(h.view); err != nil {
		t.Fatal(err)
	}
	if err := recovered.Open(latest); err != nil {
		t.Fatal(err)
	}
	old := h.renderer
	h.host.SetSceneFrameSource(recovered)
	h.renderer = recovered
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	ref.stamp(before, false)
	ref.stamp(after, true)
	c := h.capture(t, "R2同文档新owner暖恢复及未接纳tail")
	ref.assert(t, c)
	status := recovered.Status()
	if c.Receipt.Identity.Scene != scene || status.ShadowRestoreRevision != cp.Revision || status.ShadowReplayCount != 1 || status.AppliedRevision != cp.Revision+1 {
		t.Fatal("实际GPU恢复丢暖状态、漏tail或重用了旧owner票据", c.Receipt, status)
	}
}

func gpuR2DelayedOld(t *testing.T, h *gpuHarness, ref *gpuR2Reference, previous v3.CaptureResult, oldObject v3.Object) {
	t.Helper()
	s := h.renderer.Status()
	id := "R2延迟旧shade包"
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: s.DocID, ID: id, Revision: s.AppliedRevision, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	frame := engine.RenderFrame{Width: int32(h.view.Width), Height: int32(h.view.Height)}
	h.prepare(t)
	packets, err := h.renderer.CaptureSceneFrame(frame)
	if err != nil || len(packets) != 1 {
		t.Fatal("真实旧包冻结失败", err)
	}
	old := packets[0]
	defer old.Lease.Release()
	next := oldObject
	next.World[14] = -128
	if err := h.renderer.Apply(v3.ChangeSet{DocID: s.DocID, BaseRevision: s.AppliedRevision, Revision: s.AppliedRevision + 1, Updated: []v3.ObjectUpdate{{Before: oldObject, After: next, ChangeMask: v3.ObjectChangePosition}}, ObjectEvents: []v3.ObjectEvent{{Kind: v3.ObjectEventUpdate, ID: oldObject.ID}}}); err != nil {
		t.Fatal(err)
	}
	ref.stamp(oldObject, false)
	ref.stamp(next, true)
	// 先监督旧纹理/绑定退休，再真实提交尚未使用的旧包；不靠CPU map等价冒GPU生命周期。
	h.prepare(t)
	fresh, err := h.renderer.CaptureSceneFrame(frame)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range fresh {
		p.Lease.Release()
		h.renderer.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: p.Identity, Status: rendering.SceneCompletionCancelled})
	}
	h.host.SetSceneFrameSource(&oldPacketSource{renderer: h.renderer, packet: old})
	defer h.host.SetSceneFrameSource(h.renderer)
	h.host.Render()
	if err := h.host.SceneFrameError(); err != nil {
		t.Fatal(err)
	}
	h.device.WaitForSceneTeardown()
	if err := h.device.PollSceneCompletions(); err != nil {
		t.Fatal(err)
	}
	c, ok := h.renderer.CaptureResult(id)
	if !ok || c.State != v3.CaptureCompleted || c.Receipt == nil || c.Receipt.Identity.Revision != s.AppliedRevision || c.Receipt.Identity.DocID != s.DocID || !bytes.Equal(c.RGBA, previous.RGBA) {
		t.Fatal("退休后的旧shade包实际读回或原revision身份被覆写", c.State, c.Receipt, c.Error)
	}
	h.renderer.ReleaseCapture(id)
	if presented := h.renderer.Status().LastPresented; presented != nil && presented.Identity.Revision == s.AppliedRevision+1 {
		t.Fatal("旧回调伪装成新作者成功帧")
	}
	h.host.SetSceneFrameSource(h.renderer)
	current := h.capture(t, fmt.Sprintf("R2延迟后新revision%d", s.AppliedRevision+1))
	ref.assert(t, current)
}
