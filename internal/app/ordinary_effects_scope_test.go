package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestOrdinaryEffectsNodeScopeAndCatchup(t *testing.T) {
	ctx := context.Background()
	now := time.Unix(400, 0)
	install := func(t *testing.T, p *sceneimport.Prepared) (*ProcessRuntime, *effectDocument, func(int64, doodadCullSelection) (render.ModelFrameInput, EffectSnapshot)) {
		t.Helper()
		owner, tick := r36HostOwner(t)
		doc, err := owner.installEffects(ctx, p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := owner.retireEffects(ctx, doc); err != nil {
				t.Error(err)
			}
		})
		clock, view := r33AppClock(t, p), r13EffectView(t)
		publish := func(ms int64, culled doodadCullSelection) (render.ModelFrameInput, EffectSnapshot) {
			t.Helper()
			at := now.Add(time.Duration(ms) * time.Millisecond)
			*tick = uint32(ms)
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
		return owner, doc, publish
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
		// 沿R86ax用GEOA两键保留HANIM和网格骨骼，节点仍无TRS和GLBS。
		source := strings.NewReplacer(
			"Translation 2 { Linear, 0:{0,0,0}, 2000:{128,0,0}, }", "",
			"GeosetAnim { static Alpha 0.5, GeosetId 0, }",
			"GeosetAnim { Alpha 2 { Linear, 0:0.5, 2000:1, } GeosetId 0, }",
		).Replace(r86asOrdinarySource)
		definitions := r79AppCompile(t, source)
		if definitions.Classic == nil || !definitions.Classic.Info().HasAnimationHandle || !definitions.NodePose.StaticBody() {
			t.Fatal("夹具缺网格动画句柄或静态节点资格")
		}
		asset := render.ModelAsset{Key: render.AssetKey{1}, SourceKey: render.LogicalSourceKey{2}, RuntimeSourceKey: render.LogicalSourceKey{2},
			Definition: definitions.Classic, NodePose: definitions.NodePose, NodeDomain: mdx.ClassicNodeGameArithmetic}
		object := render.Object{ID: render.ObjectID{Generation: 3}, Asset: asset.Key, ModelSourceKey: asset.SourceKey,
			World: [16]float32{0: 1, 5: 1, 10: 1, 13: 16, 15: 1}, Appearance: render.ModelAppearance{Opacity: 255}}
		p := &sceneimport.Prepared{Scene: render.InitialScene{DocID: "effects-node-static", Revision: 1,
			Terrain: render.TerrainSource{Width: 9, Height: 9, Points: make([][7]byte, 81)}, Models: []render.ModelAsset{asset}, Objects: []render.Object{object}}}
		_, _, publish := install(t, p)
		first, _ := publish(0, nil)
		initial := check(t, first, first, object, 0, false)
		initialInfo := initial.Info()
		wantWorld := mdx.ClassicMatrix48{1, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 16}
		if world, err := initial.NodeWorld(0); err != nil || world != wantWorld {
			t.Fatal("首帧完整姿态缺静态网格矩阵", world, err)
		}
		hidden, _ := publish(250, effectDoodadCullMap{object.ID: true})
		partial := check(t, hidden, hidden, object, 250, true)
		partialInfo := partial.Info()
		if _, err := partial.NodeWorld(0); err == nil {
			t.Fatal("屏外效果姿态仍发布了网格独有节点")
		}
		visible, _ := publish(251, nil)
		full := check(t, visible, visible, object, 251, false)
		if world, err := full.NodeWorld(0); err != nil || world != wantWorld || !full.Info().PreF {
			t.Fatal("静态节点入镜未重新准备完整正文", world, err)
		}
		oldWorld, err := initial.NodeWorld(0)
		_, omitted := partial.NodeWorld(0)
		if err != nil || oldWorld != wantWorld || omitted == nil || initial.Info() != initialInfo || partial.Info() != partialInfo {
			t.Fatal("静态范围切换改写了旧帧覆盖或矩阵", oldWorld, err, omitted)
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
