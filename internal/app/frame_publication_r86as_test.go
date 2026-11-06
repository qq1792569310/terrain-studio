package app

import (
	"context"
	"errors"
	"math"
	"reflect"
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
	encoded, err := mdx.CompileMDL([]byte(r86asOrdinarySource))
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
	input, _, deferred, err := owner.publishEffectsForScope(context.Background(), doc, clock, view, time.Unix(400, 0), true)
	if err != nil || deferred {
		t.Fatal("合法普通实例未到真实发布", err, deferred)
	}
	return owner, doc, clock, view, input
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

func r86asDirectoryShape(value any) (index uintptr, assets, nodes, scalars int) {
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
				if column.Kind() == reflect.Slice && column.Type().Elem() == reflect.TypeOf(playbackAsset{}) {
					assets = column.Cap()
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

func r86asExpectedOwned(t *testing.T, doc *effectDocument, input render.ModelFrameInput) uint64 {
	t.Helper()
	var scalars []mdx.ClassicScalarBudgetRoot
	var nodes []mdx.NodePoseBudgetRoot
	for id, state := range doc.scalarObjects {
		scalar, scalarErr := input.ScalarResults.ResolveClassicScalarResult(id, state.asset.key, state.asset.source)
		node, nodeErr := input.NodePoses.ResolveNodePoseResult(id, state.asset.key, state.asset.source)
		if scalarErr != nil || nodeErr != nil {
			t.Fatal(scalarErr, nodeErr)
		}
		scalars = append(scalars, mdx.ClassicScalarBudgetRoot{State: state.state, Result: state.result}, mdx.ClassicScalarBudgetRoot{Result: scalar})
		nodes = append(nodes, mdx.NodePoseBudgetRoot{State: state.nodeState, Result: state.nodeResult}, mdx.NodePoseBudgetRoot{Result: node})
	}
	seen := map[any]bool{}
	var total uint64
	visit := func(id any, n uint64) error {
		if !seen[id] {
			seen[id] = true
			total += n
		}
		return nil
	}
	if err := mdx.VisitClassicScalarAllocations(scalars, visit); err != nil {
		t.Fatal(err)
	}
	if err := mdx.VisitNodePoseAllocations(nodes, visit); err != nil {
		t.Fatal(err)
	}
	return total
}

func TestR86asFrameResultDirectoryAndRoots(t *testing.T) {
	t.Run("both_single_kind_and_full_identity", func(t *testing.T) {
		for _, kind := range []string{"both", "node", "scalar"} {
			t.Run(kind, func(t *testing.T) {
				_, doc, _, _, input := r86asOrdinaryRuntime(t, 2, kind)
				for id, state := range doc.scalarObjects {
					node, ne := input.NodePoses.ResolveNodePoseResult(id, state.asset.key, state.asset.source)
					scalar, se := input.ScalarResults.ResolveClassicScalarResult(id, state.asset.key, state.asset.source)
					if (ne == nil) != (kind != "scalar") || (se == nil) != (kind != "node") || node != state.nodeResult || scalar != state.result {
						t.Fatal("双Resolver或单类nil语义改变", kind, ne, se)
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
					}
				}
				nodeIndex, nodeAssets, nodeCap, _ := r86asDirectoryShape(input.NodePoses)
				scalarIndex, scalarAssets, _, scalarCap := r86asDirectoryShape(input.ScalarResults)
				if nodeIndex != 0 && (nodeIndex != scalarIndex || nodeAssets != 2 || scalarAssets != 2 || nodeCap != 2 || scalarCap != 2) {
					t.Fatal("只读索引未共享或结果列容量不完整")
				}
				// 共享索引计一次，两列各计cap；这只是既有metadata／quote内的逻辑payload上界核对。
				logical := uint64(2*16 + nodeAssets*64 + (nodeCap+scalarCap)*8)
				metadata, me := doc.metadataBytes()
				quote, _, qe := doc.scalarFrameQuote()
				if me != nil || qe != nil || metadata < doc.scalarBytes+logical || quote < logical {
					t.Fatal("目录列超出原保守报价", metadata, quote, logical, me, qe)
				}
			})
		}
	})
	t.Run("reframe_independent_columns_and_shared_body_roots", func(t *testing.T) {
		owner, doc, clock, view, old := r86asOrdinaryRuntime(t, 2, "both")
		id := render.ObjectID{Slot: 0, Generation: 3}
		state := doc.scalarObjects[id]
		oldNode, _ := old.NodePoses.ResolveNodePoseResult(id, state.asset.key, state.asset.source)
		oldScalar, _ := old.ScalarResults.ResolveClassicScalarResult(id, state.asset.key, state.asset.source)
		oldInfo := oldNode.Info()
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
		if !r86asHoldsResult(old.NodePoses, oldNode) || r86asHoldsResult(retry.ScalarResults, oldNode) || r86asHoldsResult(retry.NodePoses, oldNode) {
			t.Fatal("Scalar暗持旧Node列或旧frame丢根")
		}
		count, ce := doc.scalarRootCount()
		work, we := doc.scalarRootWorkspace()
		owned, oe := doc.scalarOwnedBytes()
		if ce != nil || we != nil || oe != nil || count != 6 || len(doc.nodeBudgetRoots(int(count))) != 4 || work != 4096+count*1024 || owned != r86asExpectedOwned(t, doc, retry) || owned != doc.scalarBytes {
			t.Fatal("新旧混合目录或共享正文根计量不符", count, work, owned, ce, we, oe)
		}
		if err = owner.modelFrameResult(context.Background(), doc, retry, nil); err != nil {
			t.Fatal(err)
		}
		clock.timelineUS = 80000
		fresh, _, err := owner.publishEffects(context.Background(), doc, clock, view, time.Unix(400, 0))
		if err != nil || fresh.PosePublishSerial <= retry.PosePublishSerial || oldNode.Info() != oldInfo || !r86asHoldsResult(old.NodePoses, oldNode) {
			t.Fatal("新pose覆盖了旧帧保活结果", err)
		}
	})
	t.Run("r110_domain_sum_reference_and_overflow", func(t *testing.T) {
		for _, kind := range []string{"both", "node", "scalar"} {
			t.Run(kind, func(t *testing.T) {
				owner, doc, clock, view, input := r86asOrdinaryRuntime(t, 2, kind)
				// 首次真实发布的bundle与实例保同一结果；独立保留旧式跨域身份并集。
				var scalars []mdx.ClassicScalarBudgetRoot
				var nodes []mdx.NodePoseBudgetRoot
				for id, state := range doc.scalarObjects {
					if state.result != nil {
						result, err := input.ScalarResults.ResolveClassicScalarResult(id, state.asset.key, state.asset.source)
						if err != nil || result != state.result {
							t.Fatal("独立计量前的Scalar冻结根不同", err)
						}
					}
					if state.nodeResult != nil {
						result, err := input.NodePoses.ResolveNodePoseResult(id, state.asset.key, state.asset.source)
						if err != nil || result != state.nodeResult {
							t.Fatal("独立计量前的Node冻结根不同", err)
						}
					}
					scalars = append(scalars, mdx.ClassicScalarBudgetRoot{State: state.state, Result: state.result}, mdx.ClassicScalarBudgetRoot{Result: state.result})
					nodes = append(nodes, mdx.NodePoseBudgetRoot{State: state.nodeState, Result: state.nodeResult}, mdx.NodePoseBudgetRoot{Result: state.nodeResult})
				}
				seen := map[any]bool{}
				var want uint64
				visit := func(id any, bytes uint64) error {
					if !seen[id] {
						seen[id] = true
						want += bytes
					}
					return nil
				}
				// 两个原访问者按actual cap报正文，重复State／Result只计同一身份一次。
				if err := mdx.VisitClassicScalarAllocations(scalars, visit); err != nil {
					t.Fatal(err)
				}
				if err := mdx.VisitNodePoseAllocations(nodes, visit); err != nil {
					t.Fatal(err)
				}
				owned, err := owner.measureScalarBytes(doc)
				// 每帧发布只记不低估的上界；精确去重值由measureScalarBytes在检查点给出。
				if err != nil || want == 0 || owned != want || doc.scalarBytes < want || owner.ownerWorkspace != 0 {
					t.Fatal("分域计量未保旧式强身份并集或工作区归还", owned, want, err)
				}
				if kind != "both" {
					return
				}
				id := render.ObjectID{Slot: 0, Generation: 3}
				state := doc.scalarObjects[id]
				oldNode, oldScalar := state.nodeResult, state.result
				oldInfo := oldNode.Info()
				if err = owner.modelFrameResult(context.Background(), doc, input, errors.New("R110重送共享正文")); err != nil {
					t.Fatal(err)
				}
				retry, _, err := owner.publishEffects(context.Background(), doc, clock, view, time.Unix(400, 0))
				if err != nil {
					t.Fatal(err)
				}
				nextNode, ne := retry.NodePoses.ResolveNodePoseResult(id, state.asset.key, state.asset.source)
				nextScalar, se := retry.ScalarResults.ResolveClassicScalarResult(id, state.asset.key, state.asset.source)
				if ne != nil || se != nil || nextNode == oldNode || nextScalar != oldScalar || nextNode.Info().BodyKey != oldInfo.BodyKey || oldNode.Info() != oldInfo {
					t.Fatal("计量夹具未保真实多头共享body与state", ne, se)
				}
				want = r86asExpectedOwned(t, doc, retry)
				count, ce := doc.scalarRootCount()
				work, we := doc.scalarRootWorkspace()
				owned, err = doc.scalarOwnedBytes()
				if ce != nil || we != nil || err != nil || count != 6 || len(doc.nodeBudgetRoots(int(count))) != 4 || work != 10240 || owned != want || doc.scalarBytes != want {
					t.Fatal("共享body计量漏根、重复计量或固定工作区改变", count, work, owned, want, ce, we, err)
				}
				before := map[render.ObjectID]scalarObjectState{}
				for id, value := range doc.scalarObjects {
					before[id] = value
				}
				bundle, scalarBytes, workspace := doc.lastBundle, doc.scalarBytes, owner.ownerWorkspace
				for _, count := range []uint64{uint64(^uint(0)>>1)/4 + 1, math.MaxUint64} {
					owned, err = doc.scalarOwnedBytesForCount(count)
					if owned != 0 || !errors.Is(err, mdx.ErrPRE2Budget) || !reflect.DeepEqual(doc.scalarObjects, before) || doc.lastBundle != bundle || doc.scalarBytes != scalarBytes || owner.ownerWorkspace != workspace || oldNode.Info() != oldInfo {
						t.Fatal("计数溢出未在分配前拒绝或改写已接纳状态", count, owned, err)
					}
				}
			})
		}
		empty := &effectDocument{}
		owned, err := empty.scalarOwnedBytesForCount(0)
		work, we := scalarRootWorkspace(0)
		if err != nil || we != nil || owned != 0 || work != 4096 {
			t.Fatal("空根计量或固定工作区改变", owned, work, err, we)
		}
		if work, err = scalarRootWorkspace(math.MaxUint64); work != 0 || !errors.Is(err, editdoc.ErrHistoryBudget) {
			t.Fatal("工作区乘法溢出被接纳", work, err)
		}
		if total, err := terrainMemoryBytes(terrainMemoryPart{1, math.MaxUint64}, terrainMemoryPart{1, 1}); total != 0 || !errors.Is(err, editdoc.ErrHistoryBudget) {
			t.Fatal("共同累计依赖未拒绝加法溢出", total, err)
		}
	})
}

func TestR86asObservationAndMeasureAtomicity(t *testing.T) {
	t.Run("public_observation_fields_and_private_errors", func(t *testing.T) {
		_, doc, clock, _, input := r86asOrdinaryRuntime(t, 2, "both")
		for id, state := range doc.scalarObjects {
			result, err := input.ScalarResults.ResolveClassicScalarResult(id, state.asset.key, state.asset.source)
			if err != nil {
				t.Fatal(err)
			}
			node, _ := input.NodePoses.ResolveNodePoseResult(id, state.asset.key, state.asset.source)
			stamp := node.Info().RibbonFrameStamp
			geo, ga, ge := result.Geoset(0)
			layer, la, le := result.Layer(0)
			expected := ScalarObservation{Frame: stamp, LogicalPoseSerial: input.PosePublishSerial, Result: result.Info(), HasGeoset: true, HasLayer: true, GeosetRawBits: geo, LayerRawBits: layer, GeosetAlpha: ga, LayerAlpha: la}
			if ge != nil || le != nil || geo != math.Float32bits(.5) || layer != math.Float32bits(.75) || clock.scalarPublished[id] != expected {
				t.Fatal("公开观察未保全字段和源数值", clock.scalarPublished[id], expected, ge, le)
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
		changed := doc.scalarObjects[id]
		changed.fullKey[31]++
		doc.scalarObjects[id] = changed
		before := map[render.ObjectID]scalarObjectState{}
		for id, state := range doc.scalarObjects {
			before[id] = state
		}
		bundle, system, pose, serial, random := doc.lastBundle, owner.system, owner.poseSerial, clock.lastSerial, r8AppPeek(t, owner.random)
		if _, _, err := owner.publishEffects(context.Background(), doc, clock, view, time.Unix(400, 0)); err == nil || !reflect.DeepEqual(doc.scalarObjects, before) || doc.lastBundle != bundle || owner.system != system || owner.poseSerial != pose || clock.lastSerial != serial || r8AppPeek(t, owner.random) != random {
			t.Fatal("节点准备之后标量失败发布了候选", err)
		}
		owned, err := owner.measureScalarBytes(doc)
		if err != nil || owned != r86asExpectedOwned(t, doc, input) || owner.ownerWorkspace != 0 {
			t.Fatal("单次计量未保根并集或工作区释放", owned, err)
		}
		owner.ownerWorkspace = effectMetadataLimit
		if _, err = owner.measureScalarBytes(doc); !errors.Is(err, mdx.ErrPRE2Budget) || !reflect.DeepEqual(doc.scalarObjects, before) || doc.lastBundle != bundle {
			t.Fatal("计量工作区失败改变已接纳状态", err)
		}
		owner.ownerWorkspace = 0
	})
}
