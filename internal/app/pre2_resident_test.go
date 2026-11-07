package app

import (
	"context"
	"reflect"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestPRE2ResidentOrdinaryPublicationAndRecovery(t *testing.T) {
	ctx := context.Background()
	p := r13EffectPrepared(t, "普通PRE2驻留", true, false)
	ordinary := r13EffectPrepared(t, p.Scene.DocID, false, false).Scene.Objects[0]
	ordinary.Appearance.Opacity = 255
	// 岸浪共享同一个PRE2来源，普通RIBB另用真实混合定义，两者都保CPU。
	mixed := r16AppPrepared(t, p.Scene.DocID, true, false, true, false)
	ribbon := mixed.Scene.Objects[0]
	ribbon.ID.Slot = 1
	ribbon.Appearance.Opacity = 255
	replacement := p.Scene.Models[0]
	if !replacement.PRE2.ResidentSupported() || mixed.Scene.Models[0].PRE2 == nil {
		t.Fatal("夹具缺真实驻留资格或混合效果")
	}
	replacement.SourceKey[0] ^= 1
	p.Scene.Models = append(p.Scene.Models, mixed.Scene.Models[0], replacement)
	p.Scene.Objects = []render.Object{ordinary, ribbon}
	owner, tick := r36HostOwner(t)
	doc, err := owner.installEffects(ctx, p, nil, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := owner.retireEffects(ctx, doc); err != nil {
			t.Error(err)
		}
	})
	clock, view := r13EffectClock(t, p), r13EffectView(t)
	now := time.Unix(400, 0)
	hidden := effectDoodadCullMap{ordinary.ID: true}
	publish := func(ms int32, excluded doodadCullSelection) (render.ModelFrameInput, EffectSnapshot) {
		t.Helper()
		at := now.Add(time.Duration(ms) * time.Millisecond)
		*tick = uint32(ms)
		if err := owner.beginHostRound(ctx, at); err != nil {
			t.Fatal(err)
		}
		if err := owner.globalStep(ctx, at, clock.paused, mdx.PRE2ClockStamp{DocID: doc.docID}); err != nil {
			t.Fatal(err)
		}
		if !clock.paused {
			clock.timelineUS = int64(ms) * 1000
		}
		input, status, deferred, err := owner.publishEffectsForScope(ctx, doc, clock, view, at, true, excluded)
		if err != nil || deferred {
			t.Fatal("驻留夹具未到真实逻辑发布", ms, deferred, err)
		}
		return input, status
	}
	read := func(input render.ModelFrameInput, id render.ObjectID, visible bool, updates int) mdx.PRE2ResidentEmitter {
		t.Helper()
		resident := input.PRE2Resident
		if resident == nil || resident.EmitterCount() != 1 || resident.UpdateCount() != updates {
			t.Fatal("驻留目录或实际更新数量不符", updates, resident)
		}
		info, cpu := resident.Info(), input.PRE2.Info()
		cpu.Digest = info.Digest
		if info != cpu || info.SampleSerial != input.SampleSerial || info.PosePublishSerial != input.PosePublishSerial {
			t.Fatal("CPU投影和驻留输入的完整stamp分离")
		}
		emitter, err := resident.BorrowEmitter(0)
		if err != nil || emitter.ModelInstanceID != input.PRE2ObjectInstances[id] || emitter.Generation != uint64(id.Generation) {
			t.Fatal("驻留目录漏真实普通实例身份", err, emitter)
		}
		seen, mixedSeen := false, false
		for n := 0; n < input.PRE2.EmitterCount(); n++ {
			projected, err := input.PRE2.Emitter(n)
			if err != nil {
				t.Fatal(err)
			}
			if projected.ModelInstanceID == emitter.ModelInstanceID {
				seen = true
				if !projected.Resident || len(projected.Live) != 0 || projected.EmitterInstanceID != emitter.EmitterInstanceID {
					t.Fatal("可见驻留投影持有CPU粒子或错误身份", projected)
				}
			} else {
				mixedSeen = mixedSeen || projected.ModelInstanceID == input.PRE2ObjectInstances[ribbon.ID]
				if projected.Resident {
					t.Fatal("RIBB或岸浪被迁入普通驻留路径", projected)
				}
			}
		}
		if seen != visible || !mixedSeen {
			t.Fatal("驻留投影与当前视野或CPU混合实例不符")
		}
		return emitter
	}
	update := func(input render.ModelFrameInput, seconds float32) mdx.PRE2ResidentUpdate {
		t.Helper()
		value, err := input.PRE2Resident.BorrowUpdate(0)
		if err != nil || value.Serial != input.PosePublishSerial || value.Seconds != seconds {
			t.Fatal("实际参数更新未保真实序号或累计秒数", err, value)
		}
		return value
	}

	first, status := publish(0, nil)
	emitter := read(first, ordinary.ID, true, 1)
	initial := update(first, 0)
	if status.DrawnShoreInstances == 0 || status.Runtime.ResidentEmitters != 1 || doc.hasPreparedModels() {
		t.Fatal("夹具未覆盖实际岸浪与无Game准备槽的普通驻留路径", status.Runtime)
	}
	view.Revision++
	short, _ := publish(50, hidden)
	read(short, ordinary.ID, false, 0)
	due, _ := publish(250, hidden)
	read(due, ordinary.ID, false, 1)
	update(due, mdx.PRE2PublishDelta(250, 0, false, false))
	short, _ = publish(300, hidden)
	read(short, ordinary.ID, false, 0)
	view.Revision++
	returned, _ := publish(350, nil)
	if got := read(returned, ordinary.ID, true, 1); got.EmitterInstanceID != emitter.EmitterInstanceID {
		t.Fatal("入镜替换了原驻留实例")
	}
	update(returned, mdx.PRE2PublishDelta(350, 250, false, false))

	paused := true
	if !r36HostControl(t, clock, PlaybackControl{Paused: &paused}) {
		t.Fatal("暂停未形成真实控制")
	}
	view.Revision++
	frozen, _ := publish(360, hidden)
	read(frozen, ordinary.ID, false, 1)
	frozenUpdate := update(frozen, 0)
	if frozenUpdate.RuntimeFlags&0x80 == 0 {
		t.Fatal("暂停更新缺原零步语义", frozenUpdate)
	}
	retry := func(input render.ModelFrameInput, ms int32, excluded doodadCullSelection, previous mdx.PRE2ResidentUpdate) render.ModelFrameInput {
		t.Helper()
		next, _, deferred, err := owner.publishEffectsForScope(ctx, doc, clock, view, now.Add(time.Duration(ms)*time.Millisecond), true, excluded)
		if err != nil || deferred || next.SampleSerial <= input.SampleSerial || next.PosePublishSerial != input.PosePublishSerial || !reflect.DeepEqual(update(next, previous.Seconds), previous) {
			t.Fatal("重送未保留原参数更新正文和实际Serial", err, deferred)
		}
		if err := owner.modelFrameResult(ctx, doc, next, nil); err != nil {
			t.Fatal(err)
		}
		return next
	}
	if err := owner.modelFrameResult(ctx, doc, frozen, render.ErrConflict); err != nil {
		t.Fatal(err)
	}
	retry(frozen, 360, hidden, frozenUpdate)

	apply := func(change render.ChangeSet) {
		t.Helper()
		change.DocID, change.BaseRevision, change.Revision = doc.docID, doc.revision, doc.revision+1
		if err := owner.maintainEffects(ctx, doc, change); err != nil {
			t.Fatal(err)
		}
		if err := clock.apply(change); err != nil {
			t.Fatal(err)
		}
	}
	moved := ordinary
	moved.World[12] += 64
	moved.Appearance.Opacity = 127
	apply(render.ChangeSet{Updated: []render.ObjectUpdate{{Before: ordinary, After: moved, ChangeMask: render.ObjectChangePosition}}})
	view.Revision++
	edited, _ := publish(370, nil)
	editedUpdate := update(edited, 0)
	// shore_runtime.go的同源值列仍保原实例，新的World由真实参数更新承载。
	if got := read(edited, moved.ID, true, 1); got.EmitterInstanceID != emitter.EmitterInstanceID || editedUpdate.NodeWorld[9] != 64 || doc.objects.get(moved.ID).appearance.Opacity != 127 {
		t.Fatal("同源编辑重建驻留实例或遗漏新作者值")
	}
	p.Scene.Revision, p.Scene.Objects[0] = doc.revision, moved
	warm, err := owner.installEffects(ctx, p, doc, nil, false)
	if err != nil || warm != doc || !warm.residentPRE2 || !warm.reframe {
		t.Fatal("同Doc恢复重选驻留模式或丢失待重送帧", err)
	}
	read(retry(edited, 370, nil, editedUpdate), moved.ID, true, 1)

	replaced := moved
	replaced.ID.Generation++
	replaced.ModelSourceKey = replacement.SourceKey
	apply(render.ChangeSet{Remove: []render.ObjectID{moved.ID}, Upsert: []render.Object{replaced}})
	changed, _ := publish(380, nil)
	if next := read(changed, replaced.ID, true, 1); next.EmitterInstanceID == emitter.EmitterInstanceID || next.ModelInstanceID == emitter.ModelInstanceID || changed.PRE2ObjectInstances[moved.ID] != 0 {
		t.Fatal("换代未按真实新身份重建驻留")
	}
	update(changed, 0)
	if kept := update(first, 0); !reflect.DeepEqual(kept, initial) {
		t.Fatal("后续发布或换代改写了旧冻结更新")
	}
}
