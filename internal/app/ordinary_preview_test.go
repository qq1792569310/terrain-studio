package app

import (
	"context"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestOrdinaryPreviewCadenceAndVisibleCatchup(t *testing.T) {
	for _, kind := range []string{"plain", "plain_pre2", "mixed"} {
		t.Run(kind, func(t *testing.T) {
			ctx := context.Background()
			p := r46HostPrepared(t, kind)
			p.Scene.Objects[1].ID.Slot = 8
			first, staggered := p.Scene.Objects[0], p.Scene.Objects[1]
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
			now := time.Unix(400, 0)
			allHidden := effectDoodadCullMap{first.ID: true, staggered.ID: true}
			// 冷资格来自node_runtime.go的冻结来源列，运行态不借可写资源决定资格。
			for _, object := range p.Scene.Objects {
				at, ok := doc.scalarObjects.slot(object.ID)
				if !ok {
					t.Fatal("夹具缺普通动画槽")
				}
				index := doc.scalarObjects.index
				source := index.sources[index.slots[at].source]
				if source.preview != (kind != "mixed") || source.pre2 != (kind != "plain") || source.scalar == nil || source.node == nil {
					t.Fatal("夹具未覆盖预期的普通/混合来源")
				}
			}

			publish := func(ms int32, culled doodadCullSelection) render.ModelFrameInput {
				t.Helper()
				at := now.Add(time.Duration(ms) * time.Millisecond)
				*tick = uint32(ms)
				if err := owner.beginHostRound(ctx, at); err != nil {
					t.Fatal(err)
				}
				if err := owner.globalStep(ctx, at, clock.paused, mdx.PRE2ClockStamp{DocID: doc.docID}); err != nil {
					t.Fatal(err)
				}
				if err := clock.advance(at, false); err != nil {
					t.Fatal(err)
				}
				input, _, deferred, err := owner.publishEffectsForScope(ctx, doc, clock, view, at, true, culled)
				if err != nil || deferred {
					t.Fatal("合法夹具未到达真实发布", ms, deferred, err)
				}
				return input
			}
			check := func(input, last render.ModelFrameInput, object render.Object, frame int32, global uint32, lastMS int32) (*mdx.NodePoseResult, *mdx.ClassicScalarResult) {
				t.Helper()
				node, err := input.NodePoses.ResolveNodePoseResult(object.ID, object.Asset, object.ModelSourceKey)
				if err != nil {
					t.Fatal(err)
				}
				scalar, err := input.ScalarResults.ResolveClassicScalarResult(object.ID, object.Asset, object.ModelSourceKey)
				if err != nil {
					t.Fatal(err)
				}
				observed, present, err := clock.scalarPublished.lookup(object.ID)
				info, want := node.Info(), mdx.ClassicTime{Sequence: 0, FrameMS: frame, GlobalElapsedMS: global}
				if err != nil || !present || info.SampleSerial != input.SampleSerial || info.PosePublishSerial != input.PosePublishSerial || info.LastPoseStamp.SampleSerial != last.SampleSerial || info.Time != want || observed.Frame != info.RibbonFrameStamp || observed.LogicalPoseSerial != last.PosePublishSerial || observed.Result != scalar.Info() || observed.Result.Time != want || observed.Result.Opacity != object.Appearance.Opacity {
					t.Fatal("当前帧身份与实际节点/标量取样不符", object.ID, info, observed, want, err)
				}
				if kind == "plain_pre2" && doc.objects.get(object.ID).previousMS != lastMS {
					t.Fatal("PRE2与普通节点的实际准备毫秒分离", object.ID, lastMS)
				}
				return node, scalar
			}

			initial := publish(0, allHidden)
			oldNode, oldScalar := check(initial, initial, first, 0, 0, 0)
			oldInfo, oldScalarInfo := oldNode.Info(), oldScalar.Info()
			oldObservations := clock.scalarPublished
			oldObserved, _, _ := oldObservations.lookup(first.ID)
			// scalar_runtime.go的候选值列分别持独占历史与冻结结果。
			oldState := doc.scalarObjects.get(first.ID)
			if kind != "mixed" {
				view.Revision++
				view.NativeCamera.Eye[0]++
			}
			short := publish(40, allHidden)
			if kind == "mixed" {
				// RIBB共同Time只填局部帧，预览全局时钟保留在publication。
				node, scalar := check(short, initial, first, 0, 0, 0)
				check(short, initial, staggered, 0, 0, 0)
				publication := doc.objects.get(first.ID).publication
				if scalar != oldScalar || doc.scalarObjects.get(first.ID).nodeResult != oldState.nodeResult || node.Info().LastPoseStamp != oldInfo.LastPoseStamp || publication.Info().PreviewGlobalElapsedMS != 0 {
					t.Fatal("RIBB延期重算了节点、标量或动画时钟")
				}
				view.Revision++
				visible := publish(41, effectDoodadCullMap{staggered.ID: true})
				check(visible, visible, first, 41, 0, 41)
				if node := r46HostNode(t, doc, visible, first, 41, 41); node != doc.objects.get(first.ID).publication.NodePose() || doc.objects.get(first.ID).publication.Info().PreviewGlobalElapsedMS != 41 {
					t.Fatal("RIBB入镜未按当前时钟发布共同节点")
				}
				return
			}

			node, scalar := check(short, initial, first, 0, 0, 0)
			check(short, initial, staggered, 0, 0, 0)
			state := doc.scalarObjects.get(first.ID)
			at, _ := doc.scalarObjects.slot(first.ID)
			shortInfo := node.Info()
			wantInfo := oldInfo
			wantInfo.RibbonFrameStamp = shortInfo.RibbonFrameStamp
			// node_runtime.go的冻结列保原取样指针，只有Resolve返回重封结果。
			if state.nodeResult != oldState.nodeResult || short.NodePoses.(frozenNodePoseView).results[at] != oldState.nodeResult || node == state.nodeResult || shortInfo != wantInfo || scalar != oldScalar || state.state != oldState.state || state.nodeState != oldState.nodeState {
				t.Fatal("短间隔延期改写了取样Time/Camera/矩阵或历史")
			}
			if err := owner.modelFrameResult(ctx, doc, short, render.ErrConflict); err != nil {
				t.Fatal(err)
			}
			retry, _, deferred, err := owner.publishEffectsForScope(ctx, doc, clock, view, now.Add(40*time.Millisecond), true, allHidden)
			if err != nil || deferred || retry.SampleSerial <= short.SampleSerial || retry.PosePublishSerial != short.PosePublishSerial || doc.scalarObjects.get(first.ID) != state {
				t.Fatal("失败重送没有只换帧头", deferred, err)
			}
			retryNode, retryScalar := check(retry, initial, first, 0, 0, 0)
			wantInfo.RibbonFrameStamp = retryNode.Info().RibbonFrameStamp
			keptNode, err := short.NodePoses.ResolveNodePoseResult(first.ID, first.Asset, first.ModelSourceKey)
			if err != nil || retry.NodePoses.(frozenNodePoseView).results[at] != oldState.nodeResult || retryNode.Info() != wantInfo || retryScalar != oldScalar || keptNode.Info() != shortInfo || node.Info() != shortInfo {
				t.Fatal("重送丢失旧取样身份或正文")
			}
			if err := owner.modelFrameResult(ctx, doc, retry, nil); err != nil {
				t.Fatal(err)
			}

			crossed := publish(125, allHidden)
			check(crossed, initial, first, 0, 0, 0)
			check(crossed, crossed, staggered, 125, 125, 125)
			view.Revision++
			visible := publish(126, effectDoodadCullMap{staggered.ID: true})
			check(visible, visible, first, 126, 126, 126)
			check(visible, crossed, staggered, 125, 125, 125)
			r46HostNode(t, doc, visible, first, 126, 126)

			update := func(after render.Object) {
				t.Helper()
				change := render.ChangeSet{DocID: doc.docID, BaseRevision: doc.revision, Revision: doc.revision + 1, Updated: []render.ObjectUpdate{{Before: first, After: after}}}
				if err := owner.maintainEffects(ctx, doc, change); err != nil {
					t.Fatal(err)
				}
				if err := clock.apply(change); err != nil {
					t.Fatal(err)
				}
				first = after
			}
			view.Revision++
			after := first
			after.World[12] += 64
			update(after)
			moved := publish(127, allHidden)
			movedNode, _ := check(moved, moved, first, 127, 127, 127)
			world, err := movedNode.NodeWorld(0)
			if kind == "plain" {
				info := movedNode.Info()
				if !info.EffectsOnly || info.InstanceWorld != war3ModelWorld(after.World) || !info.PreF || err == nil {
					t.Fatal("屏外无效果实例的作者World、动态hint或节点范围不符", info, err)
				}
			} else if err != nil || world[9] != after.World[12]+127 || !movedNode.Info().PreF {
				t.Fatal("World变化未立即准备或重置了动态hint", world, err)
			}
			after.Appearance.Opacity = 127
			update(after)
			opacity := publish(128, allHidden)
			check(opacity, opacity, first, 128, 128, 128)
			check(opacity, crossed, staggered, 125, 125, 125)

			frame := int32(64)
			seek := ObjectPlaybackControl{Handle: editdoc.Handle{Slot: first.ID.Slot, Generation: first.ID.Generation}, Asset: first.Asset, FrameMS: &frame}
			if !r36HostControl(t, clock, PlaybackControl{Objects: []ObjectPlaybackControl{seek}}) {
				t.Fatal("合法seek没有改变锚")
			}
			sought := publish(133, allHidden)
			check(sought, sought, first, 69, 133, 133)
			check(sought, crossed, staggered, 125, 125, 125)
			global := uint32(3000)
			if !r36HostControl(t, clock, PlaybackControl{GlobalElapsedMS: &global}) {
				t.Fatal("合法全局控制没有改变来源")
			}
			changed := publish(138, allHidden)
			check(changed, changed, first, 74, 3005, 138)
			check(changed, changed, staggered, 138, 3005, 138)
			paused := true
			if !r36HostControl(t, clock, PlaybackControl{Paused: &paused}) {
				t.Fatal("合法暂停没有生效")
			}
			frozen := publish(143, allHidden)
			check(frozen, frozen, first, 74, 3005, 143)
			check(frozen, frozen, staggered, 138, 3005, 143)
			kept, present, err := oldObservations.lookup(first.ID)
			if err != nil || !present || kept != oldObserved || oldNode.Info() != oldInfo || oldScalar.Info() != oldScalarInfo {
				t.Fatal("后续发布改写了首帧冻结结果或观测", err)
			}
		})
	}
}
