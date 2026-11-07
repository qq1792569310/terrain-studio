package app

import (
	"context"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestOrdinaryEffectsNodeScopeAndCatchup(t *testing.T) {
	ctx := context.Background()
	now := time.Unix(400, 0)
	publisher := func(t *testing.T, owner *ProcessRuntime, tick *uint32, doc *effectDocument, clock *playbackClock, view render.ViewState) func(int64, doodadCullSelection) (render.ModelFrameInput, EffectSnapshot) {
		t.Helper()
		t.Cleanup(func() {
			if err := owner.retireEffects(ctx, doc); err != nil {
				t.Error(err)
			}
		})
		return func(ms int64, culled doodadCullSelection) (render.ModelFrameInput, EffectSnapshot) {
			t.Helper()
			at := now.Add(time.Duration(ms) * time.Millisecond)
			if tick != nil {
				*tick = uint32(ms)
			}
			if err := owner.beginHostRound(ctx, at); err != nil {
				t.Fatal(err)
			}
			if err := clock.advance(at, false); err != nil {
				t.Fatal(err)
			}
			input, status, deferred, err := owner.publishEffectsForScope(ctx, doc, clock, view, at, true, culled)
			if err != nil || deferred {
				t.Fatal("合法范围夹具未到真实发布", ms, deferred, err)
			}
			return input, status
		}
	}
	install := func(t *testing.T, p *sceneimport.Prepared) (*ProcessRuntime, *effectDocument, func(int64, doodadCullSelection) (render.ModelFrameInput, EffectSnapshot)) {
		t.Helper()
		owner, tick := r36HostOwner(t)
		doc, err := owner.installEffects(ctx, p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		return owner, doc, publisher(t, owner, tick, doc, r33AppClock(t, p), r13EffectView(t))
	}
	check := func(t *testing.T, input, sampled render.ModelFrameInput, object render.Object, frameMS int32, effectsOnly bool) *mdx.NodePoseResult {
		t.Helper()
		pose, err := input.NodePoses.ResolveNodePoseResult(object.ID, object.Asset, object.ModelSourceKey)
		if err != nil || pose == nil {
			t.Fatal("未取到当前普通节点结果", err)
		}
		info := pose.Info()
		if pose.EffectsOnly() != effectsOnly || info.EffectsOnly != effectsOnly || info.SampleSerial != input.SampleSerial || info.PosePublishSerial != input.PosePublishSerial || info.LastPoseStamp.SampleSerial != sampled.SampleSerial || info.Time.FrameMS != frameMS {
			t.Fatal("节点覆盖范围、发布身份或实际取样时间不符", info, frameMS, effectsOnly)
		}
		return pose
	}

	t.Run("动态延期重送和暖态", func(t *testing.T) {
		p := r46HostPrepared(t, "plain")
		object := p.Scene.Objects[0]
		owner, doc, publish := install(t, p)
		culled := effectDoodadCullMap{object.ID: true}
		first, _ := publish(0, culled)
		old := check(t, first, first, object, 0, true)
		oldInfo := old.Info()
		short, _ := publish(40, culled)
		held := check(t, short, first, object, 0, true)
		heldInfo := held.Info()
		if err := owner.modelFrameResult(ctx, doc, short, render.ErrConflict); err != nil {
			t.Fatal(err)
		}
		resend := func(previous render.ModelFrameInput) render.ModelFrameInput {
			t.Helper()
			again, _ := publish(40, culled)
			pose := check(t, again, first, object, 0, true)
			if again.SampleSerial <= previous.SampleSerial || again.PosePublishSerial != previous.PosePublishSerial || pose.Info().BodyKey != oldInfo.BodyKey {
				t.Fatal("重送改变了实际效果节点正文或发布序号")
			}
			if err := owner.modelFrameResult(ctx, doc, again, nil); err != nil {
				t.Fatal(err)
			}
			return again
		}
		retry := resend(short)
		if warm, err := owner.installEffects(ctx, p, doc, nil); err != nil || warm != doc {
			t.Fatal("同Doc暖态未续接原节点", err)
		}
		resend(retry)

		visible, _ := publish(80, nil)
		check(t, visible, visible, object, 80, false)
		r46HostNode(t, doc, visible, object, 80, 80)
		if _, err := old.NodeWorld(0); err == nil || old.Info() != oldInfo || held.Info() != heldInfo {
			t.Fatal("入镜补全改写了旧屏外节点结果", err)
		}
	})

	t.Run("静态范围切换", func(t *testing.T) {
		owner, doc, clock, view, first := r86asOrdinaryRuntime(t, 1, "static")
		id := doc.scalarObjects.index.slots[0].id
		state := doc.scalarObjects.get(id)
		object := render.Object{ID: id, Asset: state.asset.key, ModelSourceKey: state.asset.source}
		if !state.nodeStatic {
			t.Fatal("夹具缺静态正文复用资格")
		}
		check(t, first, first, object, 0, false)
		if err := clock.advance(now, false); err != nil {
			t.Fatal(err)
		}
		publish := publisher(t, owner, nil, doc, clock, view)
		hidden, _ := publish(250, effectDoodadCullMap{id: true})
		partial := check(t, hidden, hidden, object, 250, true)
		visible, _ := publish(251, nil)
		full := check(t, visible, visible, object, 251, false)
		world, err := full.NodeWorld(0)
		_, omitted := partial.NodeWorld(0)
		if err != nil || world != (mdx.ClassicMatrix48{1, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 16}) || omitted == nil || !full.Info().PreF {
			t.Fatal("静态节点入镜未重新准备完整正文", world, err, omitted)
		}
	})

	t.Run("逐帧灯光和附件", func(t *testing.T) {
		p, root, child, _ := r92eAppPrepared(t, true, false, true)
		object := p.Scene.Objects[0]
		object.ID.Slot, object.Asset, object.ModelSourceKey = 8, root.Key, root.SourceKey
		light := r92fAppAsset(t, "effects-node-light", r92fAppLight)
		provider := object
		provider.ID.Slot, provider.Asset, provider.ModelSourceKey = 9, light.Key, light.SourceKey
		p.Scene.Objects = []render.Object{object, provider}
		p.Scene.Models = append(p.Scene.Models, light)
		_, _, publish := install(t, p)
		culled := effectDoodadCullMap{object.ID: true, provider.ID: true}
		publish(0, culled)

		// 槽8和9的499/500ms分别处于同一节拍桶，旧附件和灯光轨道恰在此处换值。
		before, status := publish(499, culled)
		check(t, before, before, object, 499, true)
		check(t, before, before, provider, 699, true)
		if status.DrawnAttachmentInstances != 0 || len(before.LocalLights) != 1 {
			t.Fatal("切换前的实际附件和灯光不符", status.DrawnAttachmentInstances, before.LocalLights)
		}
		after, status := publish(500, culled)
		parent := check(t, after, after, object, 500, true)
		check(t, after, after, provider, 700, true)
		children := r79Particles(after, child)
		_, omitted := parent.NodeWorld(0)
		if status.DrawnAttachmentInstances != 2 || len(after.LocalLights) != 0 || omitted == nil || len(children) != 1 || children[0].NodePose == nil || children[0].NodePose.EffectsOnly() {
			t.Fatal("屏外范围漏更新附件或灯光，或影响派生节点范围", status.DrawnAttachmentInstances, after.LocalLights, omitted)
		}
	})
}
