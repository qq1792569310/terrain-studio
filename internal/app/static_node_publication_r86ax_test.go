package app

import (
	"context"
	"math"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR86axStaticNodePublication(t *testing.T) {
	// GEOA两键保原HANIM，一节点仍无TRS／GLBS；真实GEOS与Scalar消费者不手造节点结果。
	const source = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,2000}, } }
Textures 1 { Bitmap { Image "native.blp", } }
Materials 1 { Material { Layer { FilterMode Blend, Unshaded, static TextureID 0, static Alpha 0.75, } } }
Bone "root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }
Geoset { Vertices 3 { {0,0,0},{32,0,0},{0,32,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, }
TVertices 3 { {0,0},{1,0},{0,1}, } VertexGroup {0,0,0,} Faces 1 3 { Triangles { {0,1,2}, } }
Groups 1 1 { Matrices {0}, } MaterialID 0, }
GeosetAnim { Alpha 2 { Linear, 0:0.5, 2000:1, } GeosetId 0, }
PivotPoints 1 { {0,0,0}, }`
	encoded, err := mdx.CompileMDL([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	definition, err := mdx.CompileClassicGameNodeArithmetic(encoded.Binary, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil || definition.NodePoseDefinition() == nil || definition.NodePoseDefinition().Info().SampleNodeCount != 1 {
		t.Fatal("合法单节点源未到Game定义", err)
	}
	if definition.StaticPose() || !definition.NodePoseDefinition().StaticBody() {
		t.Fatal("动态标量错误影响独立静态节点资格")
	}
	asset := render.ModelAsset{Key: render.AssetKey{1}, SourceKey: render.LogicalSourceKey{2}, RuntimeSourceKey: render.LogicalSourceKey{2}, Definition: definition, NodePose: definition.NodePoseDefinition(), NodeDomain: mdx.ClassicNodeGameArithmetic}
	object := render.Object{ID: render.ObjectID{Slot: 0, Generation: 3}, Asset: asset.Key, ModelSourceKey: asset.SourceKey, World: [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 32, 0, 0, 1}, Appearance: render.ModelAppearance{Opacity: 255}}
	profile, err := sceneimport.ResolveEditorProfile("")
	if err != nil {
		t.Fatal(err)
	}
	prepared := &sceneimport.Prepared{EditorProfile: profile, Scene: render.InitialScene{DocID: "R86ax-static-node", Revision: 1, Terrain: render.TerrainSource{Width: 9, Height: 9, Points: make([][7]byte, 81)}, Models: []render.ModelAsset{asset}, Objects: []render.Object{object}}}
	owner, tick := r36HostOwner(t)
	doc, clock, first := r36HostInstall(t, owner, tick, prepared)
	view := r13EffectView(t)
	wantFirst := mdx.ClassicMatrix48{1, 0, 0, 0, 1, 0, 0, 0, 1, 32, 0, 0}
	wantMoved := mdx.ClassicMatrix48{1, 0, 0, 0, 1, 0, 0, 0, 1, 96, 0, 0}
	check := func(frame render.ModelFrameInput, frameMS int32, preF bool, want mdx.ClassicMatrix48) *mdx.NodePoseResult {
		t.Helper()
		node, e := frame.NodePoses.ResolveNodePoseResult(object.ID, asset.Key, asset.SourceKey)
		if e != nil || node == nil {
			t.Fatal("真实发布缺节点结果", e)
		}
		stamp := mdx.RibbonFrameStamp{DocID: frame.DocID, Revision: doc.revision, TerrainOrder: doc.terrainOrder, SimulationRevision: frame.SimulationRevision, SampleSerial: frame.SampleSerial, PosePublishSerial: frame.PosePublishSerial, CameraRevision: view.Revision}
		info := node.Info()
		world, e := node.NodeWorld(0)
		if e != nil || world != want || info.Time.FrameMS != frameMS || info.RibbonFrameStamp != stamp || info.LastPoseStamp != stamp || info.Camera != view.NativeCamera || !info.Ordinary || !info.Published || info.Key != (mdx.RibbonModelKey{DocID: prepared.Scene.DocID, ModelInstanceID: 1, Generation: 3}) {
			t.Fatal("新事件头、真实时间或独立矩阵不符", info, world, e)
		}
		input := node.ClassicInput(255)
		input.Scalar, e = frame.ScalarResults.ResolveClassicScalarResult(object.ID, asset.Key, asset.SourceKey)
		if e != nil {
			t.Fatal(e)
		}
		// 第十四批同候选节点Time供标量复用；静态命中和作者失效保各自真实前F。
		if input.Scalar.Info().Time != info.Time || input.Scalar.Info().PreF != preF || info.PreF != preF {
			t.Fatal("静态节点与标量没有使用同一真实Time或前F")
		}
		sample, e := definition.NewSampler().Sample(input)
		if e != nil || len(sample.Groups) != 1 || sample.Groups[0] != want {
			t.Fatal("当前节点／Scalar身份未进入真实GEOS消费者", e)
		}
		return node
	}
	allocations := func(node *mdx.NodePoseResult) map[any]uint64 {
		t.Helper()
		out := map[any]uint64{}
		if e := mdx.VisitNodePoseAllocations([]mdx.NodePoseBudgetRoot{{Result: node}}, func(id any, n uint64) error { out[id] = n; return nil }); e != nil {
			t.Fatal(e)
		}
		return out
	}
	shared := func(a, b *mdx.NodePoseResult) int {
		count, left, right := 0, allocations(a), allocations(b)
		for id := range left {
			if _, ok := right[id]; ok {
				count++
			}
		}
		return count
	}
	old := check(first, 0, false, wantFirst)
	oldInfo := old.Info()
	before := doc.scalarObjects.get(object.ID)
	// 索引来自node_runtime.go的冻结视图；只观察身份根，不向其中挂入可写状态。
	index := first.NodePoses.(frozenNodePoseView).index
	if index == nil || index != doc.scalarObjects.index || first.ScalarResults.(frozenScalarView).index != index {
		t.Fatal("首帧普通结果未共享冻结身份索引")
	}
	if err = owner.modelFrameResult(context.Background(), doc, first, nil); err != nil {
		t.Fatal(err)
	}
	paused := false
	r36HostControl(t, clock, PlaybackControl{Paused: &paused})
	next := r36HostStep(t, owner, tick, doc, clock, 80)
	fresh := check(next, 80, true, wantFirst)
	after := doc.scalarObjects.get(object.ID)
	if after.nodeState != before.nodeState || after.state == before.state || after.scalarObjectAuthor != before.scalarObjectAuthor {
		t.Fatal("静态节点未跳过Prepare，或动态标量错误复用")
	}
	if doc.scalarObjects.index != index || next.NodePoses.(frozenNodePoseView).index != index || next.ScalarResults.(frozenScalarView).index != index {
		t.Fatal("连续帧错误重建普通结果身份索引")
	}
	// 第十六批node_pose.go按需摘要已由check的Info计算；静态重封共享body、两矩阵视图和32字节摘要值，共四个身份。
	if fresh == old || fresh.Info().BodyKey != oldInfo.BodyKey || next.SampleSerial <= first.SampleSerial || next.PosePublishSerial <= first.PosePublishSerial || fresh.Info().LastPoseStamp == oldInfo.LastPoseStamp || shared(old, fresh) != 4 || old.Info() != oldInfo || !r86asHoldsResult(first.NodePoses, old) || r86asHoldsResult(fresh, old) {
		t.Fatal("静态命中未共享正文，或旧bundle／新外头持有关系改变")
	}
	if err = owner.modelFrameResult(context.Background(), doc, next, nil); err != nil {
		t.Fatal(err)
	}
	movedObject := object
	movedObject.World[12] = 96
	previousTable := doc.scalarObjects
	change := render.ChangeSet{DocID: doc.docID, BaseRevision: doc.revision, Revision: doc.revision + 1, Updated: []render.ObjectUpdate{{Before: object, After: movedObject, ChangeMask: render.ObjectChangePosition}}, ObjectEvents: []render.ObjectEvent{{Kind: render.ObjectEventUpdate, ID: object.ID}}}
	if err = owner.maintainEffects(context.Background(), doc, change); err != nil {
		t.Fatal(err)
	}
	// 第十二批作者头只有真实World变化才替换；静态资格原有清F规则仍在作者边界执行。
	authored := doc.scalarObjects.get(object.ID)
	if authored.scalarObjectAuthor == after.scalarObjectAuthor || authored.nodeF || authored.plainF {
		t.Fatal("真实作者变化未换自身头或未清静态F")
	}
	if doc.scalarObjects.index != index || &doc.scalarObjects.states[0] == &previousTable.states[0] || previousTable.get(object.ID).world[12] != object.World[12] || first.NodePoses.(frozenNodePoseView).index != index {
		t.Fatal("纯World更新重建了布局，或改写了旧状态列")
	}
	if err = clock.apply(change); err != nil {
		t.Fatal(err)
	}
	moved := r36HostStep(t, owner, tick, doc, clock, 160)
	movedNode := check(moved, 160, false, wantMoved)
	if doc.scalarObjects.index != index || moved.NodePoses.(frozenNodePoseView).index != index || moved.ScalarResults.(frozenScalarView).index != index {
		t.Fatal("作者值更新后的新帧未复用冻结布局")
	}
	oldWorld, err := old.NodeWorld(0)
	if err != nil || oldWorld != wantFirst || old.Info() != oldInfo || movedNode.Info().BodyKey == fresh.Info().BodyKey || shared(fresh, movedNode) != 0 || !r86asHoldsResult(first.NodePoses, old) {
		t.Fatal("真实World更新未fallback，或覆盖了旧bundle正文", err)
	}
	if err = owner.modelFrameResult(context.Background(), doc, moved, nil); err != nil {
		t.Fatal(err)
	}
	now := time.Unix(400, 0).Add(240 * time.Millisecond)
	*tick = 240
	if err = owner.beginHostRound(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	if err = clock.advance(now, false); err != nil {
		t.Fatal(err)
	}
	// effect_frame.go在候选全部成功后才接纳这组字段；这里只读冻结前态，不手造opaque hint／结果。
	accepted, bundle, system, pose, serial, random := doc.scalarObjects.get(object.ID), doc.lastBundle, owner.system, owner.poseSerial, clock.lastSerial, r8AppPeek(t, owner.random)
	index = doc.scalarObjects.index
	bad := view
	bad.NativeCamera.Present = true
	bad.NativeCamera.Eye[0] = float32(math.NaN())
	if _, _, err = owner.publishEffects(context.Background(), doc, clock, bad, now); err == nil || !strings.Contains(err.Error(), "节点pose相机非有限") || doc.scalarObjects.get(object.ID) != accepted || doc.lastBundle != bundle || owner.system != system || owner.poseSerial != pose || clock.lastSerial != serial || r8AppPeek(t, owner.random) != random || old.Info() != oldInfo || doc.scalarObjects.index != index {
		t.Fatal("Previous绕过原验证，或失败发布了候选", err)
	}
}
