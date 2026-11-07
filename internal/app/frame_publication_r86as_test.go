package app

import (
	"context"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

const r86asOrdinarySource = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,2000}, } }
Textures 1 { Bitmap { Image "native.blp", } }
Materials 1 { Material { Layer { FilterMode Blend, Unshaded, static TextureID 0, static Alpha 0.75, } } }
Bone "root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None,
Translation 2 { Linear, 0:{0,0,0}, 2000:{128,0,0}, } }
Geoset { Vertices 3 { {0,0,0},{32,0,0},{0,32,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, }
TVertices 3 { {0,0},{1,0},{0,1}, } VertexGroup {0,0,0,} Faces 1 3 { Triangles { {0,1,2}, } }
Groups 1 1 { Matrices {0}, } MaterialID 0, }
GeosetAnim { static Alpha 0.5, GeosetId 0, }
PivotPoints 1 { {0,0,0}, }`

// CPU夹具由公开MDL编码、Game编译、owner安装和真实发布准备；不代替冷导入或GPU验收。
func r86asOrdinaryRuntime(t testing.TB, count int, kind string) (*ProcessRuntime, *effectDocument, *playbackClock, render.ViewState, render.ModelFrameInput) {
	t.Helper()
	source := r86asOrdinarySource
	if kind == "static" {
		source = strings.Replace(source, "Translation 2 { Linear, 0:{0,0,0}, 2000:{128,0,0}, }", "", 1)
	}
	encoded, err := mdx.CompileMDL([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	definition, err := mdx.CompileClassicGameNodeArithmetic(encoded.Binary, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	asset := render.ModelAsset{Key: render.AssetKey{1}, SourceKey: render.LogicalSourceKey{2}, RuntimeSourceKey: render.LogicalSourceKey{2}, Definition: definition, NodePose: definition.NodePoseDefinition(), NodeDomain: mdx.ClassicNodeGameArithmetic}
	profile, err := sceneimport.ResolveEditorProfile("")
	if err != nil {
		t.Fatal(err)
	}
	p := &sceneimport.Prepared{EditorProfile: profile, Scene: render.InitialScene{DocID: "R86as-ordinary", Revision: 1, Terrain: render.TerrainSource{Width: 9, Height: 9, Points: make([][7]byte, 81)}, Models: []render.ModelAsset{asset}}}
	for n := range count {
		p.Scene.Objects = append(p.Scene.Objects, render.Object{ID: render.ObjectID{Slot: uint32(n), Generation: 3}, Asset: asset.Key, ModelSourceKey: asset.SourceKey, World: [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, float32(n * 32), 16, 0, 1}, Appearance: render.ModelAppearance{Opacity: 255}})
	}
	// 单类结果沿同一完整源的时钟；只裁掉CPU消费者，绝不手造Node或Scalar结果。
	clock, err := newPlaybackClock(p.Scene)
	if err != nil {
		t.Fatal(err)
	}
	if kind == "node" {
		p.Scene.Models[0].Definition = nil
	}
	if kind == "scalar" {
		p.Scene.Models[0].NodePose = nil
	}
	random, err := kkwerand.NewProcess(func() (uint32, error) { return 387, nil })
	if err != nil {
		t.Fatal(err)
	}
	owner, err := NewProcessRuntime(random)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = owner.Close() })
	if err = owner.beginHostRound(context.Background(), time.Unix(400, 0)); err != nil {
		t.Fatal(err)
	}
	doc, err := owner.installEffects(context.Background(), p, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	view, err := (Camera{Revision: 1, Eye: [3]float64{0, -1200, 1000}, FOV: 48 * math.Pi / 180, Near: 1, Far: 5000}).View(320, 240)
	if err != nil {
		t.Fatal(err)
	}
	input, _, deferred, err := owner.publishEffectsForScope(context.Background(), doc, clock, view, time.Unix(400, 0), true, nil)
	if err != nil || deferred {
		t.Fatal("合法普通实例未到真实发布", err, deferred)
	}
	return owner, doc, clock, view, input
}

// 复用公开编译和完整owner发布夹具；私有状态指针仅观察正文是否重建，作者变更走原对象桥。
func TestStaticOrdinaryFrameReuse(t *testing.T) {
	for _, kind := range []string{"static", "both"} {
		t.Run(kind, func(t *testing.T) {
			owner, doc, clock, view, first := r86asOrdinaryRuntime(t, 1, kind)
			id := render.ObjectID{Slot: 0, Generation: 3}
			before := doc.scalarObjects.get(id)
			oldNode, oldScalar := before.nodeResult.Info(), before.result.Info()
			clock.timelineUS = 100000
			next, _, err := owner.publishEffects(context.Background(), doc, clock, view, time.Unix(400, 0).Add(100*time.Millisecond))
			if err != nil {
				t.Fatal(err)
			}
			after := doc.scalarObjects.get(id)
			reused := after.state == before.state && after.nodeState == before.nodeState
			if reused != (kind == "static") || after.nodeResult.Info().SampleSerial != next.SampleSerial || after.result.Info().Time != after.nodeResult.Info().Time || next.PosePublishSerial <= first.PosePublishSerial {
				t.Fatal("静态复用或动态准备未保持当前帧身份", kind, reused)
			}
			if before.nodeResult.Info() != oldNode || before.result.Info() != oldScalar {
				t.Fatal("新帧改写旧冻结结果")
			}
			if kind != "static" {
				return
			}
			if after.nodeResult.Info().BodyKey != oldNode.BodyKey || after.result.Info().BodyKey != oldScalar.BodyKey {
				t.Fatal("静态正文发生变化")
			}
			asset := doc.assets[after.asset]
			object := render.Object{ID: id, Asset: after.asset.key, ModelSourceKey: after.asset.source, World: war3ModelWorld(after.world), Appearance: render.ModelAppearance{Opacity: 127}}
			object.World[12] += 64
			changed, ok := scalarObjectFor(asset, object, after)
			if !ok {
				t.Fatal("作者对象桥丢失静态实例")
			}
			doc.scalarObjects.states[doc.scalarObjects.index.objects[id]] = changed
			if _, _, err = owner.publishEffects(context.Background(), doc, clock, view, time.Unix(400, 0).Add(200*time.Millisecond)); err != nil {
				t.Fatal(err)
			}
			changed = doc.scalarObjects.get(id)
			if changed.state == after.state || changed.nodeState == after.nodeState || changed.result.Info().Opacity != 127 || changed.nodeResult.Info().InstanceWorld[12] != object.World[12] {
				t.Fatal("作者世界矩阵或透明度变化未重新准备")
			}
			bundle := doc.lastBundle
			view.NativeCamera.Eye[0] = float32(math.NaN())
			if _, _, err = owner.publishEffects(context.Background(), doc, clock, view, time.Unix(400, 0).Add(300*time.Millisecond)); err == nil || doc.lastBundle != bundle || doc.scalarObjects.get(id) != changed {
				t.Fatal("静态复用绕过原相机校验或发布了失败候选", err)
			}
		})
	}
}

// 只按反射形状观察持有关系，不依赖新目录具体类型，旧三源overlay仍可编译同一夹具。
func r86asHoldsResult(value any, target any) bool {
	want, typ := reflect.ValueOf(target).Pointer(), reflect.TypeOf(target)
	seen := map[uintptr]bool{}
	var visit func(reflect.Value) bool
	visit = func(v reflect.Value) bool {
		if !v.IsValid() {
			return false
		}
		if v.Type() == typ && v.Kind() == reflect.Pointer {
			return !v.IsNil() && v.Pointer() == want
		}
		switch v.Kind() {
		case reflect.Pointer:
			if v.IsNil() || seen[v.Pointer()] {
				return false
			}
			seen[v.Pointer()] = true
			return visit(v.Elem())
		case reflect.Interface:
			if !v.IsNil() {
				return visit(v.Elem())
			}
		case reflect.Struct:
			for n := 0; n < v.NumField(); n++ {
				if visit(v.Field(n)) {
					return true
				}
			}
		case reflect.Slice, reflect.Array:
			for n := 0; n < v.Len(); n++ {
				if visit(v.Index(n)) {
					return true
				}
			}
		case reflect.Map:
			rows := v.MapRange()
			for rows.Next() {
				if visit(rows.Value()) {
					return true
				}
			}
		}
		return false
	}
	return visit(reflect.ValueOf(value))
}

func r86asDirectoryShape(value any) (index uintptr, sources, nodes, scalars int) {
	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Struct {
		return
	}
	for n := 0; n < v.NumField(); n++ {
		field := v.Field(n)
		if field.Kind() == reflect.Pointer && !field.IsNil() && field.Elem().Kind() == reflect.Struct {
			index = field.Pointer()
			for m := 0; m < field.Elem().NumField(); m++ {
				column := field.Elem().Field(m)
				if column.Kind() == reflect.Slice && column.Type().Elem() == reflect.TypeOf(ordinaryResultSource{}) {
					sources = column.Len()
				}
			}
		}
		if field.Kind() == reflect.Slice {
			if field.Type().Elem() == reflect.TypeOf((*mdx.NodePoseResult)(nil)) {
				nodes = field.Cap()
			}
			if field.Type().Elem() == reflect.TypeOf((*mdx.ClassicScalarResult)(nil)) {
				scalars = field.Cap()
			}
		}
	}
	return
}

func TestR86asFrameResultDirectoryAndRoots(t *testing.T) {
	t.Run("both_single_kind_and_full_identity", func(t *testing.T) {
		for _, kind := range []string{"both", "node", "scalar"} {
			t.Run(kind, func(t *testing.T) {
				owner, doc, clock, view, input := r86asOrdinaryRuntime(t, 2, kind)
				for at, state := range doc.scalarObjects.states {
					id := doc.scalarObjects.index.slots[at].id
					if _, observed, err := doc.lastBundle.clock.scalarPublished.lookup(id); err != nil || observed != (kind != "node") {
						t.Fatal("纯节点缺观测或标量已发布语义改变", kind)
					}
					node, ne := input.NodePoses.ResolveNodePoseResult(id, state.asset.key, state.asset.source)
					scalar, se := input.ScalarResults.ResolveClassicScalarResult(id, state.asset.key, state.asset.source)
					if (ne == nil) != (kind != "scalar") || (se == nil) != (kind != "node") || node != state.nodeResult || scalar != state.result {
						t.Fatal("双Resolver或单类nil语义改变", kind, ne, se)
					}
					if node != nil && (node.Info().PreF || state.anchor != ordinaryAnchorFor(clock.objects[id]) || state.globalRevision != clock.ribbonGlobalRevision) {
						t.Fatal("普通首帧节点未接纳已核锚或错误置前F", kind)
					}
					if kind == "both" && (node.Info().Time != scalar.Info().Time || scalar.Info().PreF) {
						t.Fatal("首帧动态节点与标量Time或前F分离")
					}
					for n := 0; n < 4; n++ {
						badID, key, source := id, state.asset.key, state.asset.source
						switch n {
						case 0:
							badID.Slot += 100
						case 1:
							badID.Generation++
						case 2:
							key[31]++
						case 3:
							source[31]++
						}
						if _, err := input.NodePoses.ResolveNodePoseResult(badID, key, source); err == nil {
							t.Fatal("节点漏完整身份", n)
						}
						if _, err := input.ScalarResults.ResolveClassicScalarResult(badID, key, source); err == nil {
							t.Fatal("标量漏完整身份", n)
						}
						if n < 2 {
							if _, found, err := doc.lastBundle.clock.scalarPublished.lookup(badID); err != nil || found {
								t.Fatal("标量查询未保留缺项语义", n, err)
							}
						}
					}
				}
				nodeIndex, nodeSources, nodeCap, _ := r86asDirectoryShape(input.NodePoses)
				scalarIndex, scalarSources, _, scalarCap := r86asDirectoryShape(input.ScalarResults)
				if nodeIndex == 0 || nodeIndex != scalarIndex || nodeSources != 1 || scalarSources != 1 || nodeCap != 2 || scalarCap != 2 {
					t.Fatal("只读来源未去重共享或结果列容量不完整")
				}
				// 来源于node_runtime.go的只读槽与来源目录；同源两实例只保一个定义入口。
				index := doc.scalarObjects.index
				if len(index.slots) != 2 || index.slots[0].source != index.slots[1].source || index.sources[index.slots[0].source].asset != doc.scalarObjects.get(index.slots[0].id).asset {
					t.Fatal("稳定对象槽未引用同一完整来源")
				}
				// scalar_runtime.go查询头与renderer只共享同一冻结scalar列，不另建指针列或观测大值列。
				scalars := input.ScalarResults.(frozenScalarView)
				published := doc.lastBundle.clock.scalarPublished
				if index.slots[0].id != (render.ObjectID{Slot: 0, Generation: 3}) || index.slots[1].id != (render.ObjectID{Slot: 1, Generation: 3}) || published.scalars.index != index || &published.scalars.results[0] != &scalars.results[0] {
					t.Fatal("普通槽顺序或冻结scalar同列共享不符")
				}
				if _, found, err := (scalarObservations{}).lookup(index.slots[0].id); found || err != nil {
					t.Fatal("尚未发布的查询头没有保持缺项", err)
				}
				if kind == "node" {
					// 第十四批节点独立接纳anchor/global；缺scalar不再承担时钟尾写。
					id := index.slots[0].id
					previous := doc.scalarObjects.get(id)
					frameMS, global := int32(73), uint32(19)
					r36HostControl(t, clock, PlaybackControl{GlobalElapsedMS: &global, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: id.Slot, Generation: id.Generation}, Asset: previous.asset.key, FrameMS: &frameMS}}})
					if _, _, err := owner.publishEffects(context.Background(), doc, clock, view, time.Unix(400, 0)); err != nil {
						t.Fatal(err)
					}
					next := doc.scalarObjects.get(id)
					info := next.nodeResult.Info()
					if next.anchor != (ordinaryPlaybackAnchor{frame: 73}) || next.globalRevision != clock.ribbonGlobalRevision || next.globalRevision == previous.globalRevision || next.plainF || next.result != nil || info.PreF || info.Time.FrameMS != 73 || info.Time.GlobalElapsedMS != 19 || previous.nodeResult.Info().Time.FrameMS != 0 {
						t.Fatal("纯节点seek/global未接纳新锚、借旧Time或改写旧根")
					}
				}

			})
		}
	})
	t.Run("reframe_independent_columns_and_shared_body_roots", func(t *testing.T) {
		owner, doc, clock, view, old := r86asOrdinaryRuntime(t, 2, "both")
		id := render.ObjectID{Slot: 0, Generation: 3}
		state := doc.scalarObjects.get(id)
		oldNode, _ := old.NodePoses.ResolveNodePoseResult(id, state.asset.key, state.asset.source)
		oldScalar, _ := old.ScalarResults.ResolveClassicScalarResult(id, state.asset.key, state.asset.source)
		oldInfo := oldNode.Info()
		// 第十二批scalar_runtime.go作者头只由运行列共享，不进入冻结结果／查询索引。
		oldAuthor := *state.scalarObjectAuthor
		oldTable, oldObserved := doc.scalarObjects, clock.scalarPublished
		oldValues := append([]scalarObjectState(nil), oldTable.states...)
		oldObservation, _, err := oldObserved.lookup(id)
		if err != nil {
			t.Fatal(err)
		}
		if err := owner.modelFrameResult(context.Background(), doc, old, errors.New("R86as重送")); err != nil {
			t.Fatal(err)
		}
		retry, _, err := owner.publishEffects(context.Background(), doc, clock, view, time.Unix(400, 0))
		if err != nil {
			t.Fatal(err)
		}
		nextNode, err := retry.NodePoses.ResolveNodePoseResult(id, state.asset.key, state.asset.source)
		nextScalar, se := retry.ScalarResults.ResolveClassicScalarResult(id, state.asset.key, state.asset.source)
		if err != nil || se != nil || nextNode == oldNode || nextScalar != oldScalar || nextNode.Info().BodyKey != oldInfo.BodyKey || oldNode.Info() != oldInfo {
			t.Fatal("重封头或旧结果被改写", err, se)
		}
		wantObservation := oldObservation
		wantObservation.Frame = nextNode.Info().RibbonFrameStamp
		currentObservation, ok, err := clock.scalarPublished.lookup(id)
		oldAgain, _, oldErr := oldObserved.lookup(id)
		if err != nil || oldErr != nil || !ok || currentObservation != wantObservation || &clock.scalarPublished.scalars.results[0] != &oldObserved.scalars.results[0] || oldAgain != oldObservation || &doc.scalarObjects.states[0] != &oldTable.states[0] {
			t.Fatal("重送未只更新查询小头的Frame，或改写了旧结果／状态列", err, oldErr)
		}
		if !r86asHoldsResult(clock.scalarPublished, oldScalar) || r86asHoldsResult(clock.scalarPublished, oldNode) || r86asHoldsResult(clock.scalarPublished, state.nodeState) {
			t.Fatal("查询头缺scalar强引用，或暗持node结果／hint根")
		}
		if !r86asHoldsResult(old.NodePoses, oldNode) || r86asHoldsResult(retry.ScalarResults, oldNode) || !r86asHoldsResult(retry.NodePoses, oldNode) {
			t.Fatal("旧帧或重送节点视图缺原取样结果，或标量视图暗持节点")
		}
		if err = owner.modelFrameResult(context.Background(), doc, retry, nil); err != nil {
			t.Fatal(err)
		}
		clock.timelineUS = 80000
		fresh, _, err := owner.publishEffects(context.Background(), doc, clock, view, time.Unix(400, 0))
		if err != nil || fresh.PosePublishSerial <= retry.PosePublishSerial || oldNode.Info() != oldInfo || !r86asHoldsResult(old.NodePoses, oldNode) {
			t.Fatal("新pose覆盖了旧帧保活结果", err)
		}
		if &doc.scalarObjects.states[0] == &oldTable.states[0] || !reflect.DeepEqual(oldTable.states, oldValues) || r86asHoldsResult(fresh.NodePoses, state.nodeState) || r86asHoldsResult(fresh.ScalarResults, state.nodeState) {
			t.Fatal("新帧复写旧状态列，或renderer结果视图持有hint根")
		}
		current := doc.scalarObjects.get(id)
		if current.nodeResult.Info().Time != current.result.Info().Time || current.nodeResult.Info().Time.FrameMS != 80 || !current.nodeResult.Info().PreF || !current.result.Info().PreF {
			t.Fatal("新动态节点与标量没有使用同候选Time和前F")
		}
		for at, previous := range oldTable.states {
			if doc.scalarObjects.states[at].scalarObjectAuthor != previous.scalarObjectAuthor {
				t.Fatal("热候选重建了未变作者头")
			}
		}
		if *state.scalarObjectAuthor != oldAuthor || r86asHoldsResult(fresh.NodePoses, state.scalarObjectAuthor) || r86asHoldsResult(fresh.ScalarResults, state.scalarObjectAuthor) || r86asHoldsResult(clock.scalarPublished, state.scalarObjectAuthor) {
			t.Fatal("热发布改写作者头或冻结读面持有作者根")
		}
		oldAgain, _, err = oldObserved.lookup(id)
		if err != nil || oldAgain != oldObservation || fresh.Times.(frozenModelTimes).clock.scalarPublished.scalars.index != nil {
			t.Fatal("新帧改写旧查询头，或Times回指旧帧scalar结果", err)
		}
	})
	t.Run("author_members_and_complete_source", func(t *testing.T) {
		owner, doc, clock, view, _ := r86asOrdinaryRuntime(t, 2, "both")
		initial := doc.scalarObjects
		key := initial.states[0].asset
		object := render.Object{ID: render.ObjectID{Slot: 2, Generation: 1}, Asset: key.key, ModelSourceKey: key.source, World: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}, Appearance: render.ModelAppearance{Opacity: 255}}
		apply := func(change render.ChangeSet) render.ModelFrameInput {
			t.Helper()
			change.DocID, change.BaseRevision, change.Revision = doc.docID, doc.revision, doc.revision+1
			if err := owner.maintainEffects(context.Background(), doc, change); err != nil {
				t.Fatal(err)
			}
			if err := clock.apply(change); err != nil {
				t.Fatal(err)
			}
			frame, _, err := owner.publishEffects(context.Background(), doc, clock, view, time.Unix(400, 0))
			if err != nil {
				t.Fatal(err)
			}
			return frame
		}
		apply(render.ChangeSet{Upsert: []render.Object{object}, ObjectEvents: []render.ObjectEvent{{Kind: render.ObjectEventAdd, ID: object.ID}}})
		added := doc.scalarObjects
		if len(added.states) != 3 || added.index == initial.index || added.index.slots[2].id != object.ID || len(initial.states) != 2 {
			t.Fatal("作者新增未形成新排序布局，或改变了旧表")
		}
		for at, previous := range initial.states {
			if added.states[at].scalarObjectAuthor != previous.scalarObjectAuthor {
				t.Fatal("新增对象重建了未变对象的作者头")
			}
		}
		originalAuthor := added.get(object.ID).scalarObjectAuthor
		originalBody := *originalAuthor
		apply(render.ChangeSet{Updated: []render.ObjectUpdate{{Before: object, After: object, ChangeMask: render.ObjectChangePosition}}, ObjectEvents: []render.ObjectEvent{{Kind: render.ObjectEventUpdate, ID: object.ID}}})
		if doc.scalarObjects.index != added.index || doc.scalarObjects.get(object.ID).scalarObjectAuthor != originalAuthor {
			t.Fatal("无实际属性变化重建了作者头或布局")
		}
		signed := object
		signed.World[12] = math.Float32frombits(0x80000000)
		apply(render.ChangeSet{Updated: []render.ObjectUpdate{{Before: object, After: signed, ChangeMask: render.ObjectChangePosition}}, ObjectEvents: []render.ObjectEvent{{Kind: render.ObjectEventUpdate, ID: object.ID}}})
		signedState := doc.scalarObjects.get(object.ID)
		if doc.scalarObjects.index != added.index || signedState.scalarObjectAuthor == originalAuthor || math.Float32bits(signedState.world[12]) != 0x80000000 || *originalAuthor != originalBody || math.Float32bits(originalAuthor.world[12]) != 0 {
			t.Fatal("正负零变化未只替换本对象作者头，或覆盖旧头")
		}
		for at, previous := range initial.states {
			if doc.scalarObjects.states[at].scalarObjectAuthor != previous.scalarObjectAuthor {
				t.Fatal("单对象变换替换了其它作者头")
			}
		}
		object = signed
		// 用原已编译资源形成另一完整逻辑来源，不修改定义或伪造运行结果。
		asset := doc.assets[key]
		asset.SourceKey[31]++
		nextKey := playbackAsset{asset.Key, asset.SourceKey}
		doc.assets[nextKey], clock.assets[nextKey] = asset, clock.assets[key]
		replaced := object
		replaced.ModelSourceKey = asset.SourceKey
		sourceFrame := apply(render.ChangeSet{Updated: []render.ObjectUpdate{{Before: object, After: replaced, ChangeMask: render.ObjectChangeDefinition}}, ObjectEvents: []render.ObjectEvent{{Kind: render.ObjectEventUpdate, ID: object.ID}}})
		changed := doc.scalarObjects
		if changed.index == added.index || changed.get(object.ID).asset != nextKey || added.get(object.ID).asset != key {
			t.Fatal("完整来源变化未换布局，或改写了旧来源列")
		}
		changedState := changed.get(object.ID)
		if changedState.scalarObjectAuthor == signedState.scalarObjectAuthor || changedState.state == signedState.state || changedState.nodeState == signedState.nodeState || changedState.result.Info().PreF || *originalAuthor != originalBody {
			t.Fatal("来源变化未清旧运行历史、替换作者头或覆盖旧根")
		}
		if _, err := sourceFrame.NodePoses.ResolveNodePoseResult(object.ID, key.key, key.source); err == nil {
			t.Fatal("来源更新后仍接受旧完整来源")
		}
		removed := apply(render.ChangeSet{Remove: []render.ObjectID{object.ID}, ObjectEvents: []render.ObjectEvent{{Kind: render.ObjectEventRemove, ID: object.ID}}})
		if len(doc.scalarObjects.states) != 2 || doc.scalarObjects.index == changed.index {
			t.Fatal("作者移除未更新布局")
		}
		if _, err := removed.NodePoses.ResolveNodePoseResult(object.ID, nextKey.key, nextKey.source); err == nil {
			t.Fatal("移除后的新帧仍解析旧成员")
		}
		if _, err := sourceFrame.NodePoses.ResolveNodePoseResult(object.ID, nextKey.key, nextKey.source); err != nil {
			t.Fatal("作者移除破坏了旧冻结视图", err)
		}
	})
}

func TestR86asObservationAndMeasureAtomicity(t *testing.T) {
	t.Run("public_observation_fields_and_private_errors", func(t *testing.T) {
		_, doc, clock, _, input := r86asOrdinaryRuntime(t, 2, "both")
		for at, state := range doc.scalarObjects.states {
			id := doc.scalarObjects.index.slots[at].id
			result, err := input.ScalarResults.ResolveClassicScalarResult(id, state.asset.key, state.asset.source)
			if err != nil {
				t.Fatal(err)
			}
			node, _ := input.NodePoses.ResolveNodePoseResult(id, state.asset.key, state.asset.source)
			stamp := node.Info().RibbonFrameStamp
			geo, ga, ge := result.Geoset(0)
			layer, la, le := result.Layer(0)
			expected := ScalarObservation{Frame: stamp, LogicalPoseSerial: input.PosePublishSerial, Result: result.Info(), HasGeoset: true, HasLayer: true, GeosetRawBits: geo, LayerRawBits: layer, GeosetAlpha: ga, LayerAlpha: la}
			observed, present, err := clock.scalarPublished.lookup(id)
			if err != nil || ge != nil || le != nil || geo != math.Float32bits(.5) || layer != math.Float32bits(.75) || !present || observed != expected {
				t.Fatal("公开观察未保全字段和源数值", observed, expected, err, ge, le)
			}
			definition := doc.assets[state.asset].Definition
			if _, err = scalarObservation(nil, definition, stamp, 7); err == nil {
				t.Fatal("nil结果被接纳")
			}
			if _, err = scalarObservation(result, nil, stamp, 7); err == nil {
				t.Fatal("nil定义被接纳")
			}
		}
	})
	t.Run("candidate_failure_preserves_all_states_and_bundle", func(t *testing.T) {
		owner, doc, clock, view, input := r86asOrdinaryRuntime(t, 2, "both")
		if err := owner.modelFrameResult(context.Background(), doc, input, nil); err != nil {
			t.Fatal(err)
		}
		id := render.ObjectID{Slot: 0, Generation: 3}
		changed := doc.scalarObjects.get(id)
		author := *changed.scalarObjectAuthor
		author.fullKey[31]++
		changed.scalarObjectAuthor = &author
		doc.scalarObjects.states[doc.scalarObjects.index.objects[id]] = changed
		// 第十四批先改变global，让节点候选更新锚并清plainF，再由原fullKey错误拒绝整帧。
		global := uint32(37)
		r36HostControl(t, clock, PlaybackControl{GlobalElapsedMS: &global})
		if changed.globalRevision == clock.ribbonGlobalRevision || !changed.plainF {
			t.Fatal("失败夹具未形成节点候选的实际时钟变化")
		}
		// 第十二批scalar_runtime.go作者头冻结；只在新头故意损坏fullKey，仍须拒绝且保原活表／布局。
		before := doc.scalarObjects
		beforeValues := append([]scalarObjectState(nil), before.states...)
		bundle, system, pose, serial, random := doc.lastBundle, owner.system, owner.poseSerial, clock.lastSerial, r8AppPeek(t, owner.random)
		if _, _, err := owner.publishEffects(context.Background(), doc, clock, view, time.Unix(400, 0)); err == nil || !strings.Contains(err.Error(), "普通标量完整源策略改变") || &doc.scalarObjects.states[0] != &before.states[0] || !reflect.DeepEqual(doc.scalarObjects.states, beforeValues) || doc.lastBundle != bundle || owner.system != system || owner.poseSerial != pose || clock.lastSerial != serial || r8AppPeek(t, owner.random) != random || doc.scalarObjects.index != before.index {
			t.Fatal("节点准备之后标量失败发布了候选", err)
		}

	})
}
