package render

import (
	"bytes"
	"encoding/hex"
	"math"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 同一有限作者源包含HELP祖先、无KGRT的BONE和两个实际特效子节点。
func R49TestNodeLockZWire(t testing.TB) []byte {
	t.Helper()
	source := r34ScalarSource(1000, "", "static Alpha 1,", "static Alpha 1,")
	source = strings.Replace(source, `Bone "Root" {`, `Bone "Root" { Parent 1,`, 1)
	source = strings.Replace(source, "PivotPoints 1 { {0,0,0}, }", "PivotPoints 4 { {0,0,0},{0,0,0},{0,0,0},{0,0,0}, }", 1)
	source += `Helper "LockZ" { ObjectId 1, BillboardedLockZ, }`
	source += `RibbonEmitter "R49" { ObjectId 2, Parent 1, static HeightAbove 12, static HeightBelow 12, static Alpha 1, static Color {1,1,1}, LifeSpan 2, EmissionRate 4, Rows 1, Columns 1, static TextureSlot 0, MaterialID 0, Gravity 0, }`
	source += strings.Replace(r13EmitterMDL(3, "Unshaded,", "Blend", 12, 0), "ObjectId 3,", "ObjectId 3, Parent 1,", 1)
	raw := r30Wire(t, source, 800)
	parsed, err := mdx.ParseSource(raw)
	if err != nil || len(parsed.Nodes) != 4 || parsed.Nodes[0].Kind != "BONE" || parsed.Nodes[0].ParentID != 1 || parsed.Nodes[0].Rotation != nil || parsed.Nodes[1].Kind != "HELP" || parsed.Nodes[1].Flags&0x40 == 0 {
		t.Fatal("R49源没有真实无旋转轨的BONE和锁Z祖先", err)
	}
	return raw
}

// 两个逻辑节点域从同一wire编译，并借同一PRE2/RIBB物理定义。
func R49TestNodeLockZAssets(t testing.TB) (ModelAsset, ModelAsset) {
	t.Helper()
	raw := R49TestNodeLockZWire(t)
	game := R37TestCompileAsset(t, raw, 246, true, true, true)
	legacy := game
	legacy.Key = AssetKey{247}
	legacy.SourceKey = GameClassicScalarSourceKey(GameClassicMaterialSourceKey(LogicalSourceKey{246, 1}))
	legacy.NodeDomain = mdx.ClassicNodeLegacy
	var err error
	legacy.Definition, err = mdx.CompileClassicGameScalar(raw, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil || game.Definition.Info().SharedKey != legacy.Definition.Info().SharedKey || !pairedClassicSourceKeysPV0(game, legacy) || game.PRE2 != legacy.PRE2 || game.Ribbon != legacy.Ribbon {
		t.Fatal("R49同源逻辑view或物理原型不符", err)
	}
	return game, legacy
}

// 不固定NaN的符号或payload；第三列是无KGRT后继应保留的001。
func R49TestCheckNodePose(t testing.TB, pose *mdx.NodePoseResult) {
	t.Helper()
	if pose == nil {
		t.Fatal("缺少实际共同节点姿态")
	}
	for _, node := range []uint32{0, 1} {
		stack, err := pose.NodeStack(node)
		if err != nil {
			t.Fatal("实际节点栈不可读", node, err)
		}
		for i := 0; i < 6; i++ {
			if !math.IsNaN(float64(stack[i])) {
				t.Fatal("锁Z前两列不是NaN", node, stack)
			}
		}
		if stack[6] != 0 || stack[7] != 0 || stack[8] != 1 {
			t.Fatal("无KGRT后继未保有限第三列", node, stack)
		}
		world, err := pose.NodeWorld(node)
		if err != nil {
			t.Fatal("实际节点world不可读", node, err)
		}
		for i := 9; i < 12; i++ {
			if !math.IsNaN(float64(world[i])) {
				t.Fatal("零pivot后world平移未传播NaN", node, world)
			}
		}
		if node == 0 {
			for i := 9; i < 12; i++ {
				if !math.IsNaN(float64(stack[i])) {
					t.Fatal("无KGRT子节点的pivot平移未传播NaN", stack)
				}
			}
		}
	}
}

func r49DerivedInput(t testing.TB, r *Renderer, rt *R16TestRuntime, a ModelAsset, world [16]float32) ModelFrameInput {
	t.Helper()
	in := R37TestFrozenInput(t, r, map[ObjectID]ModelAsset{{1, 1}: a}, nil, rt)
	pub := rt.Publications[102]
	if pub == nil || pub.NodePose() == nil || pub.ClassicInput(255).NodePose != pub.NodePose() {
		t.Fatal("派生publication没有携带同一节点结果")
	}
	tm := pub.ClassicInput(255).Time
	_, scalar := r34ScalarPrepare(t, a.Definition, nil, tm, 255, false, pub)
	in.DerivedModels = []DerivedModelFrame{{ModelInstanceID: 102, Generation: 1, Asset: a.Key, SourceKey: a.SourceKey, World: world, Appearance: classicFixtureAppearance(), Time: tm, Publication: pub, ScalarResult: scalar, NodePose: pub.NodePose()}}
	in.RibbonDrawModels = append(in.RibbonDrawModels, RibbonModelIdentity{102, 1})
	in.PRE2DrawModels = append(in.PRE2DrawModels, PRE2ModelIdentity{102, 1})
	return in
}

func TestR49GameNodeLockZConsumers(t *testing.T) {
	t.Run("ordinary_derived_consumers_and_old_flight", func(t *testing.T) {
		a, _ := R49TestNodeLockZAssets(t)
		s := r30Scene(a)
		r, _ := r13Open(t, s)
		view := testView()
		view.Revision++
		view.View = [16]float32{0: -1, 5: -.6, 6: .8, 9: -.8, 10: -.6, 14: -1000, 15: 1}
		view.NativeCamera = mdx.ClassicCamera{Present: true, Eye: [3]float32{0, -600, 800}, Direction: [3]float32{0, .6, -.8}}
		if err := r.SetView(view); err != nil {
			t.Fatal(err)
		}
		rt := R46TestMixedRuntime(t, s.DocID, a, [2]uint64{101, 102})
		world := identity()
		steps := [2]R46TestPoseStep{{ID: 101, World: world, Speed: 1, IncrementMS: 1}, {ID: 102, World: world, Speed: 1, IncrementMS: 1}}
		R46TestPublishBatch(t, rt, r, steps, 3000)
		R16TestGlobalStepDelta(t, rt, .25)
		steps[0].IncrementMS, steps[1].IncrementMS = 250, 250
		R46TestPublishBatch(t, rt, r, steps, 3500)
		in := r49DerivedInput(t, r, rt, a, world)
		ordinary, derived := rt.Publications[101].NodePose(), rt.Publications[102].NodePose()
		R49TestCheckNodePose(t, ordinary)
		R49TestCheckNodePose(t, derived)
		if rt.Publications[101].ClassicInput(255).NodePose != ordinary || in.DerivedModels[0].NodePose != derived || in.DerivedModels[0].Publication.NodePose() != derived {
			t.Fatal("普通或派生消费者没有使用各自实际publication结果")
		}
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal("实际共同姿态未进入普通和派生渲染", err)
		}
		old := r13Freeze(t, r)
		facts, err := R37TestInspectNodePacket(r, old)
		if err != nil || len(facts.Geosets) != 2 || len(facts.PRE2) != 2 || len(facts.Ribbon) != 2 {
			t.Fatal("实际GEOS/PRE2/RIBB消费者未闭", err, facts)
		}
		for _, geo := range facts.Geosets {
			if geo.NodeDomain != mdx.ClassicNodeGameArithmetic || len(geo.Groups) != 1 || !geo.UploadedGroups || math.Float32frombits(geo.Groups[0][6]) != 0 || math.Float32frombits(geo.Groups[0][7]) != 0 || geo.Groups[0][8] != 0x3f800000 {
				t.Fatal("实际GEOS组或上传缺无轨后继第三列", geo)
			}
			for _, i := range []int{0, 1, 2, 3, 4, 5, 9, 10, 11} {
				if !math.IsNaN(float64(math.Float32frombits(geo.Groups[0][i]))) {
					t.Fatal("实际GEOS组丢失NaN类别", geo)
				}
			}
		}
		r37AssertAllBadFX(t, facts.PRE2)
		r37AssertAllBadFX(t, facts.Ribbon)
		if facts.PRE2Stats.LiveParticles == 0 || facts.RibbonStats.WordIndices == 0 {
			t.Fatal("未实际出生粒子或形成Ribbon索引", facts.PRE2Stats, facts.RibbonStats)
		}
		uploads := make([][]byte, len(old.Uploads))
		for i, upload := range old.Uploads {
			uploads[i] = append([]byte(nil), upload.Source...)
		}
		oldStamp := ordinary.Info().LastPoseStamp
		view.Revision++
		view.View[14] = -1280
		view.NativeCamera.Eye = [3]float32{0, -768, 1024}
		if err := r.SetView(view); err != nil {
			t.Fatal(err)
		}
		R46TestPublishBatch(t, rt, r, steps, 4000)
		nextInput := r49DerivedInput(t, r, rt, a, world)
		if rt.Publications[101].NodePose().Info().LastPoseStamp.CameraRevision != view.Revision || ordinary.Info().LastPoseStamp != oldStamp {
			t.Fatal("新相机没有产生新姿态或改写旧姿态")
		}
		if err := r.PrepareModelFrame(nextInput); err != nil {
			t.Fatal("新相机实际姿态未进入renderer", err)
		}
		next := r13Freeze(t, r)
		for i, upload := range old.Uploads {
			if !bytes.Equal(upload.Source, uploads[i]) {
				t.Fatal("新姿态改写了旧flight上传正文")
			}
		}
		r30FinishFrame(r, next)
		r30FinishFrame(r, old)
	})

	t.Run("logical_source_and_physical_sharing", func(t *testing.T) {
		game, legacy := R49TestNodeLockZAssets(t)
		var base LogicalSourceKey
		for i := range base {
			base[i] = byte(i + 1)
		}
		got := GameClassicNodeSourceKey(base)
		const want = "b510f6de86023d3adfb01bc381c26f48b99da767123318716f63d55d47fecc98"
		const previous = "2bbee35e28c72882f6106929543d7cc2def900ed7a815a13bcdb1de94c5ff858"
		const old = "c4e259e0d466279462ac4ee37aa43443094e8bdcf59d8966143c7b3b212b701d"
		const older = "b5c59a4de498b50e06adbc69d61833275b5289d53250f50df057dddfacbc7b6f"
		if hex.EncodeToString(got[:]) != want || hex.EncodeToString(got[:]) == previous || hex.EncodeToString(got[:]) == old || hex.EncodeToString(got[:]) == older || game.Definition.Info().SharedKey != legacy.Definition.Info().SharedKey || game.RuntimeSourceKey != legacy.RuntimeSourceKey || game.PRE2.Info().Key != legacy.PRE2.Info().Key || game.Ribbon.Info().Key != legacy.Ribbon.Info().Key {
			t.Fatal("节点v7逻辑身份或特效物理身份不符")
		}
	})
}
