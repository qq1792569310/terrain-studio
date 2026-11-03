package render

import (
	"encoding/binary"
	"errors"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
)

// 只在CPU假资源的实际候选构造中交付既有packet回调，不给产品增加注入入口。
type r96CompletionResources struct {
	*fakeResources
	onGeometry func()
}

func (f *r96CompletionResources) CreateGeometry(name string, vertices []rendering.Vertex, indices []uint32) (rendering.SceneResourceRef, error) {
	ref, err := f.fakeResources.CreateGeometry(name, vertices, indices)
	if callback := f.onGeometry; callback != nil {
		f.onGeometry = nil
		callback()
	}
	return ref, err
}

func r96CapturePacket(t *testing.T, r *Renderer, id string) rendering.SceneFramePacket {
	t.Helper()
	if err := r.RequestCapture(recoveryRequest(r, id)); err != nil {
		t.Fatal(err)
	}
	packet := r6Packet(t, r)
	if len(packet.ImageReadbacks) != 1 || r.captures[id].token != packet.Identity.Token {
		t.Fatal("合法新样本没有绑定截图", id)
	}
	return packet
}

func r96RetainedLease(t *testing.T, packet rendering.SceneFramePacket, release func()) *modelPageLease {
	t.Helper()
	lease, ok := packet.Lease.(*modelPageLease)
	if !ok || lease.gpu != nil {
		t.Fatal("CPU夹具没有独立模型页租约")
	}
	// 公开幂等token模拟目录借用；非nil使测试必须经过released/finished双门。
	lease.gpu = rendering.NewSceneLeaseToken(release)
	t.Cleanup(packet.Lease.Release)
	return lease
}

func r96ReadbackFailure(packet rendering.SceneFramePacket) rendering.SceneFrameCompletion {
	return rendering.SceneFrameCompletion{
		Identity: packet.Identity, Status: rendering.SceneCompletionReadbackFailed,
		Submission: packet.Identity.Token,
		Flight:     rendering.SceneFlightIdentity{DeviceEpoch: 77, Count: 3, Slot: 0, Submission: packet.Identity.Token},
		Err:        errors.New("已完成GPU工作后的读回映射失败"),
	}
}

func TestR96ReadbackCompletionLeaseRetirement(t *testing.T) {
	for _, releaseFirst := range []bool{true, false} {
		t.Run(map[bool]string{true: "先归还CPU借用", false: "先完成GPU工作"}[releaseFirst], func(t *testing.T) {
			r, _ := testRenderer(t, 9)
			t.Cleanup(func() { _ = r.Close() })
			packet := r96CapturePacket(t, r, "读回失败")
			bound := r.progress[packet.Identity.Token].identity
			releases := 0
			lease := r96RetainedLease(t, packet, func() { releases++ })
			completion := r96ReadbackFailure(packet)
			wrong := completion
			wrong.Identity.ViewEpoch++
			packet.Completion.CompleteSceneFrame(wrong)
			if lease.finished || !lease.page.busy || r.captures["读回失败"].result.State != CapturePending {
				t.Fatal("错view代的回调提前完成或改写截图")
			}
			if releaseFirst {
				packet.Lease.Release()
				if !lease.released || lease.finished || !lease.page.busy || r.modelLeases[packet.Identity.Token] != lease {
					t.Fatal("CPU借用归还被误作GPU完成")
				}
			}
			packet.Completion.CompleteSceneFrame(completion)
			if !releaseFirst {
				if !lease.finished || lease.released || !lease.page.busy || r.modelLeases[packet.Identity.Token] != lease {
					t.Fatal("GPU已完成时覆盖了仍被CPU借用的页")
				}
				packet.Lease.Release()
			}
			packet.Lease.Release()
			if !lease.released || !lease.finished || lease.page.busy || r.modelLeases[packet.Identity.Token] != nil || releases != 1 {
				t.Fatal("读回失败未在双门后幂等归还页", releases)
			}
			presentTestFrame(r, packet)
			capture, _ := r.CaptureResult("读回失败")
			want := FrameError{Stage: "readback", Identity: bound, Submission: completion.Submission, Message: completion.Err.Error(), RecoverRequired: true}
			if capture.State != CaptureFailed || capture.Error == nil || *capture.Error != want || capture.Receipt != nil || r.Status().LastPresented != nil {
				t.Fatal("已归还页的读回失败被误作成功", capture)
			}
		})
	}

	t.Run("已撤呈现资格的原回调仍归还页", func(t *testing.T) {
		r, _ := testRenderer(t, 9)
		t.Cleanup(func() { _ = r.Close() })
		packet := r96CapturePacket(t, r, "暂待旧帧")
		lease := r96RetainedLease(t, packet, nil)
		r.setPresentationPending(true)
		before, _ := r.CaptureResult("暂待旧帧")
		if r.progress[packet.Identity.Token] != nil || before.State != CaptureFailed || before.Error == nil || before.Error.RecoverRequired {
			t.Fatal("暂待没有撤销原呈现资格")
		}
		packet.Lease.Release()
		if !lease.page.busy {
			t.Fatal("删progress被误作GPU完成")
		}
		packet.Completion.CompleteSceneFrame(r96ReadbackFailure(packet))
		presentTestFrame(r, packet)
		after, _ := r.CaptureResult("暂待旧帧")
		if lease.page.busy || r.modelLeases[packet.Identity.Token] != nil || after.Error == nil || *after.Error != *before.Error || after.State != CaptureFailed || after.Receipt != nil || r.Status().LastPresented != nil || r.Status().LastError != nil {
			t.Fatal("旧完成没有只归还页，或覆盖了既有截图失败")
		}
	})

	for _, status := range []rendering.SceneCompletionStatus{rendering.SceneCompletionSubmissionFailed, 255} {
		name := "提交状态未确认"
		if status != rendering.SceneCompletionSubmissionFailed {
			name = "未知完成状态"
		}
		t.Run(name, func(t *testing.T) {
			r, _ := testRenderer(t, 9)
			t.Cleanup(func() { _ = r.Close() })
			packet := r96CapturePacket(t, r, "不确定提交")
			lease := r96RetainedLease(t, packet, nil)
			packet.Lease.Release()
			packet.Completion.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: packet.Identity, Status: status, Err: errors.New("尚未确认GPU终结")})
			if !lease.released || lease.finished || !lease.page.busy || r.modelLeases[packet.Identity.Token] != lease {
				t.Fatal("未知GPU结果提前归还页")
			}
			if err := r.Close(); err != nil {
				t.Fatal(err)
			}
			if !lease.finished || lease.page.busy || r.modelLeases[packet.Identity.Token] != nil {
				t.Fatal("关闭teardown后仍保留页租约")
			}
		})
	}
}

func TestR96RecoverRequiredStickyUntilReplacement(t *testing.T) {
	for _, name := range []string{"普通Apply成功", "调度Apply成功", "普通Apply候选失败"} {
		t.Run(name, func(t *testing.T) {
			var r *Renderer
			var resources *fakeResources
			var makeDelta func() ChangeSet
			if name == "调度Apply成功" {
				doc, source, _ := R11TestFixture(t, 1, nil)
				r, resources = r11Open(t, source)
				R11TestMaintain(t, doc, r)
				makeDelta = func() ChangeSet {
					change, err := doc.Apply(r18HeightMeta(t, doc, "R96合法高度"), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{9, 13, 9, 13}, DeltaRaw: 4}}})
					if err != nil {
						t.Fatal(err)
					}
					// 沿R18高度夹具：作者Apply只置pending，真实几何构造属于后续维护Apply。
					if err = r.Apply(R11TestBridge(t, change)); err != nil {
						t.Fatal(err)
					}
					if r.TerrainScopeReady() || r.Status().AppliedRevision != change.Revision {
						t.Fatal("高度作者事务没有保留正常维护前态")
					}
					return R11TestBridge(t, R11TestPlanMaintenance(t, doc, r, nil))
				}
			} else {
				r, resources = testRenderer(t, 17)
				t.Cleanup(func() { _ = r.Close() })
				makeDelta = func() ChangeSet {
					const index = 8*17 + 8
					before := r.scene.terrain.source.Points[index]
					after := before
					binary.LittleEndian.PutUint16(after[:2], 8704)
					return ChangeSet{DocID: r.scene.docID, BaseRevision: 1, Revision: 2, Terrain: []TerrainPointChange{{Index: index, Before: before, After: after}}}
				}
			}
			first := r96CapturePacket(t, r, "首个读回失败")
			cancelled := r96CapturePacket(t, r, "后来的取消")
			laterFatal := r96CapturePacket(t, r, "后来的录制失败")
			success := r6Packet(t, r)
			late := r6Packet(t, r)
			for _, packet := range []rendering.SceneFramePacket{first, cancelled, laterFatal, success, late} {
				r96RetainedLease(t, packet, nil)
			}
			bound := r.progress[first.Identity.Token].identity
			completion := r96ReadbackFailure(first)
			want := FrameError{Stage: "readback", Identity: bound, Submission: completion.Submission, Message: completion.Err.Error(), RecoverRequired: true}
			delta := makeDelta()
			callbacks := 0
			r.resources = &r96CompletionResources{fakeResources: resources, onGeometry: func() {
				callbacks++
				first.Completion.CompleteSceneFrame(completion)
			}}
			fail := name == "普通Apply候选失败"
			if fail {
				resources.failGeometry = resources.geometryCalls + 1
			}
			err := r.Apply(delta)
			if callbacks != 1 {
				t.Fatal("未到实际候选构造中的完成回调", callbacks, err)
			}
			if fail {
				if err == nil || !strings.Contains(err.Error(), "定向几何失败") || r.Status().AppliedRevision != delta.BaseRevision || r.scene.revision != delta.BaseRevision {
					t.Fatal("候选失败未到defer错误写入或部分发布", err)
				}
			} else if err != nil || r.Status().AppliedRevision != delta.Revision || r.scene.revision != delta.Revision {
				t.Fatal("合法候选未到成功尾", err)
			}
			if name == "调度Apply成功" {
				// 维护不伪造作者版本增长，以回调前冻结的同体Plan核真实执行提交。
				wantSchedule := delta.TerrainPlan.Info().AfterSchedule
				gotSchedule := r.TerrainState().ScheduleInfo()
				if gotSchedule.Order != wantSchedule.Order || gotSchedule.Key != wantSchedule.Key || r.TerrainState().Info().GroundStamp != delta.TerrainPlan.AfterSurface().Info().GroundStamp || !r.TerrainScopeReady() {
					t.Fatal("维护Apply未提交冻结的执行根与当前scope")
				}
			}
			assertFatal := func(stage string) {
				t.Helper()
				if got := r.Status().LastError; got == nil || *got != want {
					t.Fatal(stage, "改变了首个冷恢复原因", got, want)
				}
			}
			assertFatal("Apply尾部")
			cancelled.Completion.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: cancelled.Identity, Status: rendering.SceneCompletionCancelled, Err: rendering.ErrSceneFrameCancelled})
			assertFatal("后续取消")
			laterCause := errors.New("后来的独立录制错误")
			laterFatal.Completion.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: laterFatal.Identity, Status: rendering.SceneCompletionRecordingFailed, Err: laterCause})
			assertFatal("后续致命错误")
			capture, _ := r.CaptureResult("后来的取消")
			if capture.State != CaptureFailed || capture.Error == nil || capture.Error.Stage != "capture" || capture.Error.RecoverRequired || capture.Error.Identity.Token != cancelled.Identity.Token || capture.Error.Message != rendering.ErrSceneFrameCancelled.Error() {
				t.Fatal("后续截图借用了全局致命错误", capture)
			}
			capture, _ = r.CaptureResult("后来的录制失败")
			if capture.State != CaptureFailed || capture.Error == nil || capture.Error.Stage != "recording" || !capture.Error.RecoverRequired || capture.Error.Identity.Token != laterFatal.Identity.Token || capture.Error.Message != laterCause.Error() {
				t.Fatal("后续致命截图没有保自己的错误", capture)
			}
			completeTestFrame(r, success)
			presentTestFrame(r, success)
			if receipt := r.Status().LastPresented; receipt == nil || receipt.Identity.Token != success.Identity.Token || receipt.CompletedUTC.IsZero() || receipt.PresentedUTC.IsZero() {
				t.Fatal("合法旧冻结帧未经过成功双门")
			}
			assertFatal("后续成功帧")
			if err := r.SetSuspended(true); err == nil || r.Status().Suspended {
				t.Fatal("已有冷恢复原因仍放行暂停")
			}
			if err := r.RequestCapture(recoveryRequest(r, "不得继续截图")); err == nil {
				t.Fatal("已有冷恢复原因仍放行新截图")
			}
			r.setPresentationPending(true)
			r.setPresentationPending(false)
			assertFatal("交换链暂待往返")
			if err := r.Close(); err != nil {
				t.Fatal(err)
			}
			assertFatal("关闭旧实例")
			fresh, _ := testRenderer(t, 9)
			t.Cleanup(func() { _ = fresh.Close() })
			packet := r6Packet(t, fresh)
			r96RetainedLease(t, packet, nil)
			completeTestFrame(fresh, packet)
			presentTestFrame(fresh, packet)
			completeTestFrame(r, late)
			presentTestFrame(r, late)
			if status := fresh.Status(); status.LastError != nil || status.LastPresented == nil || status.LastPresented.Identity.Token != packet.Identity.Token || status.Closed {
				t.Fatal("新renderer未恢复健康或被旧回调污染", status)
			}
			if err := fresh.SetSuspended(true); err != nil {
				t.Fatal("健康实例不能暂停", err)
			}
			if err := fresh.SetSuspended(false); err != nil || fresh.Status().Suspended || fresh.Status().LastError != nil {
				t.Fatal("正常暂停往返改变了错误语义", err)
			}
			if packets, err := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64}); !errors.Is(err, ErrClosed) || len(packets) != 0 {
				t.Fatal("关闭旧renderer后仍能冻结帧", err)
			}
		})
	}
}
