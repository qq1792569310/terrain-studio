package app

import (
	"context"
	"errors"
	"reflect"
	"runtime"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func waitEffectsCandidate(t *testing.T, frame *effectsFrameCandidate) {
	t.Helper()
	select {
	case <-frame.ready:
	case <-time.After(5 * time.Second):
		t.Fatal("候选未到准备完成边界")
	}
}

func startEffectsCandidate(t *testing.T, ctx context.Context, owner *ProcessRuntime, doc *effectDocument, clock *playbackClock, view render.ViewState, at time.Time) (*effectsFrameCandidate, *playbackClock, func(bool)) {
	t.Helper()
	frame := newEffectsFrameCandidate()
	next := *clock
	next.water = clock.water.clone()
	if err := next.advance(at, false); err != nil {
		t.Fatal(err)
	}
	go func() {
		defer frame.finish()
		frame.prepare(ctx, owner, doc, &next, view, at, nil, dncFrameWork{})
	}()
	resolved := false
	resolve := func(accept bool) {
		if !resolved {
			frame.resolve(accept)
			resolved = true
		}
	}
	t.Cleanup(func() { resolve(false) })
	waitEffectsCandidate(t, &frame)
	return &frame, &next, resolve
}

func TestEffectsCandidateOwnerCommit(t *testing.T) {
	t.Run("驻留增量与FIFO及两备用列", func(t *testing.T) {
		ctx := context.Background()
		owner, ticks := r36HostOwner(t)
		p := r46HostPrepared(t, "plain_pre2")
		p.Scene.NativePoints = nil
		doc, err := owner.installEffects(ctx, p, nil, nil, true)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = owner.retireEffects(ctx, doc) })
		clock, view := r33AppClock(t, p), r13EffectView(t)
		first := r36HostStep(t, owner, ticks, doc, clock, 0)
		object := p.Scene.Objects[0]
		node := r46HostNode(t, doc, first, object, 0, 0)
		scalar, err := first.ScalarResults.ResolveClassicScalarResult(object.ID, object.Asset, object.ModelSourceKey)
		if err != nil || first.PRE2Resident == nil || first.PRE2Resident.UpdateCount() != 2 {
			t.Fatal("夹具没有实际普通节点、标量与驻留更新", err)
		}
		nodeInfo, scalarInfo := node.Info(), scalar.Info()
		oldUpdate, _ := first.PRE2Resident.BorrowUpdate(0)
		second := r36HostStep(t, owner, ticks, doc, clock, 40)
		liveObjects, liveScalars := &doc.objects.values[0], &doc.scalarObjects.states[0]
		spareObjects, spareScalars := &doc.objectSpare[0], &doc.scalarSpare[0]
		system, bundle := owner.system, doc.lastBundle
		frame, _, resolve := startEffectsCandidate(t, ctx, owner, doc, clock, view, time.Unix(400, 0).Add(80*time.Millisecond))
		if !frame.offered || owner.system != system || doc.lastBundle != bundle || owner.poseSerial != second.PosePublishSerial || clock.lastSerial != second.SampleSerial ||
			&doc.objects.values[0] != liveObjects || &doc.scalarObjects.states[0] != liveScalars {
			t.Fatal("ready提前接纳了活系统、模型或时钟")
		}
		update, err := frame.input.PRE2Resident.BorrowUpdate(0)
		if err != nil || update.Serial != second.PosePublishSerial+1 || update.Seconds != mdx.PRE2PublishDelta(80, 40, false, false) {
			t.Fatal("候选没有形成真实待交驻留增量", err, update)
		}
		// next/serving仅证明实际run排票；业务顺序仍在回调观察已接纳pose。
		owner.mu.Lock()
		nextTicket := owner.next
		owner.mu.Unlock()
		entered, done := make(chan uint64, 1), make(chan error, 1)
		go func() { done <- owner.run(ctx, func() error { entered <- owner.poseSerial; return nil }) }()
		deadline := time.Now().Add(5 * time.Second)
		for {
			owner.mu.Lock()
			queued := owner.next > nextTicket
			owner.mu.Unlock()
			if queued {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("后继事件未取得实际FIFO票")
			}
			runtime.Gosched()
		}
		select {
		case <-entered:
			t.Fatal("后继FX事件越过尚未决定的候选")
		default:
		}
		resolve(false)
		if err := <-done; err != nil || <-entered != second.PosePublishSerial {
			t.Fatal("abort后FIFO次序或活pose改变", err)
		}
		if !errors.Is(frame.err, errEffectsCandidateAborted) || doc.lastBundle != bundle || owner.system != system ||
			&doc.objectSpare[0] != spareObjects || &doc.scalarSpare[0] != spareScalars {
			t.Fatal("abort没有归还两备用列或改变活根", frame.err)
		}
		accepted, candidate, accept := startEffectsCandidate(t, ctx, owner, doc, clock, view, time.Unix(400, 0).Add(120*time.Millisecond))
		value, err := accepted.input.PRE2Resident.BorrowUpdate(0)
		if err != nil || value.Serial != update.Serial || value.Seconds != mdx.PRE2PublishDelta(120, 40, false, false) {
			t.Fatal("拒绝候选消费了参数序号或漏补实际增量", err, value)
		}
		accept(true)
		clock = candidate
		if accepted.err != nil || owner.poseSerial != second.PosePublishSerial+1 || doc.lastBundle.input.PRE2Resident != accepted.input.PRE2Resident ||
			&doc.objects.values[0] != spareObjects || &doc.scalarObjects.states[0] != spareScalars {
			t.Fatal("accept未沿原完整交换接纳两列与驻留输入", accepted.err)
		}
		if err := owner.modelFrameResult(ctx, doc, accepted.input, render.ErrConflict); err != nil {
			t.Fatal(err)
		}
		retry, _, err := owner.publishEffects(ctx, doc, clock, view, time.Unix(400, 0).Add(160*time.Millisecond))
		retried, retryErr := retry.PRE2Resident.BorrowUpdate(0)
		if err != nil || retryErr != nil || !reflect.DeepEqual(value, retried) || retry.PosePublishSerial != accepted.input.PosePublishSerial {
			t.Fatal("实际失败重送改变驻留增量或重复推进pose", err, retryErr)
		}
		if node.Info() != nodeInfo || scalar.Info() != scalarInfo {
			t.Fatal("后继候选改写旧冻结节点或标量")
		}
		if held, err := first.PRE2Resident.BorrowUpdate(0); err != nil || !reflect.DeepEqual(held, oldUpdate) {
			t.Fatal("后继候选改写旧驻留更新", err)
		}
		bad := view
		bad.Revision = 0
		failed, _, finish := startEffectsCandidate(t, ctx, owner, doc, clock, bad, time.Unix(400, 0).Add(180*time.Millisecond))
		finish(false)
		if failed.offered || failed.err == nil || owner.poseSerial != retry.PosePublishSerial {
			t.Fatal("准备错误创建确认等待或推进活pose", failed.err)
		}
	})

	t.Run("PREM随机事务拒绝与接受", func(t *testing.T) {
		ctx := context.Background()
		owner := r16AppOwner(t, &r16AppTicks{})
		p, child, _ := r95PREMPrepared(t, false)
		doc, err := owner.installEffects(ctx, p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = owner.retireEffects(ctx, doc); _ = owner.Close() })
		clock, view := r13EffectClock(t, p), r13EffectView(t)
		now := time.Unix(2100, 0)
		if err := owner.beginHostRound(ctx, now); err != nil {
			t.Fatal(err)
		}
		if err := clock.advance(now, false); err != nil {
			t.Fatal(err)
		}
		if _, _, err := owner.publishEffects(ctx, doc, clock, view, now); err != nil {
			t.Fatal(err)
		}
		word, pose, next := r8AppPeek(t, owner.random), owner.poseSerial, owner.nextModel
		frame, _, abort := startEffectsCandidate(t, ctx, owner, doc, clock, view, now.Add(250*time.Millisecond))
		if !frame.offered || len(r79Particles(frame.input, child)) != 1 {
			t.Fatal("候选没有实际构造PREM随机子实例", frame.err)
		}
		abort(false)
		if r8AppPeek(t, owner.random) != word || owner.poseSerial != pose || owner.nextModel != next {
			t.Fatal("拒绝推进了随机事务或子实例身份")
		}
		frame, _, accept := startEffectsCandidate(t, ctx, owner, doc, clock, view, now.Add(250*time.Millisecond))
		accept(true)
		if frame.err != nil || owner.poseSerial != pose+1 || owner.nextModel <= next || r8AppPeek(t, owner.random) == word || len(r79Particles(frame.input, child)) != 1 {
			t.Fatal("接受没有提交实际PREM随机事务", frame.err)
		}
	})
}
