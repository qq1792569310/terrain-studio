package render

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 同一有限源以锁X祖先驱动BONE、PRE2与RIBB；YZ三角可被合法水平相机看见。
func R51TestNodeNormalizationAsset(t testing.TB) ModelAsset {
	t.Helper()
	source := r34ScalarSource(1000, "", "static Alpha 1,", "static Alpha 1,")
	for _, edit := range [][2]string{
		{`Bone "Root" {`, `Bone "Root" { Parent 1,`},
		{"PivotPoints 1 { {0,0,0}, }", "PivotPoints 4 { {0,0,0},{0,0,0},{0,0,0},{0,0,0}, }"},
		{"Vertices 3 { {-96,-96,128}, {96,-96,128}, {0,96,128}, }", "Vertices 3 { {0,-64,64}, {0,64,64}, {0,0,192}, }"},
		{"Normals 3 { {0,0,1}, {0,0,1}, {0,0,1}, }", "Normals 3 { {1,0,0}, {1,0,0}, {1,0,0}, }"},
		{"MinimumExtent {-96,-96,128}, MaximumExtent {96,96,128}", "MinimumExtent {0,-64,64}, MaximumExtent {0,64,192}"},
		{"FilterMode None, Unshaded,", "FilterMode None, Unshaded, TwoSided,"},
	} {
		if strings.Count(source, edit[0]) != 1 {
			t.Fatal("R51原夹具接点不唯一", edit[0])
		}
		source = strings.Replace(source, edit[0], edit[1], 1)
	}
	source += `Helper "R51-LockX" { ObjectId 1, BillboardedLockX, }`
	source += `RibbonEmitter "R51" { ObjectId 2, Parent 1, static HeightAbove 12, static HeightBelow 12, static Alpha 1, static Color {1,1,1}, LifeSpan 2, EmissionRate 4, Rows 1, Columns 1, static TextureSlot 0, MaterialID 0, Gravity 0, }`
	source += strings.Replace(r13EmitterMDL(3, "Unshaded,", "Blend", 12, 0), "ObjectId 3,", "ObjectId 3, Parent 1,", 1)
	raw := r30Wire(t, source, 800)
	parsed, err := mdx.ParseSource(raw)
	if err != nil || len(parsed.Nodes) != 4 || parsed.Nodes[0].Kind != "BONE" || parsed.Nodes[0].ParentID != 1 || parsed.Nodes[0].Rotation != nil || parsed.Nodes[1].Kind != "HELP" || parsed.Nodes[1].Flags&0x10 == 0 || len(parsed.ParticleEmitters2) != 1 || len(parsed.RibbonEmitters) != 1 {
		t.Fatal("R51真实源缺锁X共同祖先或实际效果", err)
	}
	return R37TestCompileAsset(t, raw, 251, true, true, true)
}

// 两个实例共享上述源与原型；只改变原实例列基和位置。
func R51TestNodeWorlds() [2][16]float32 {
	const s = float32(0.70710677)
	return [2][16]float32{
		{0: 1, 5: 1, 10: 1, 14: -128, 15: 1},
		{0: s, 2: s, 5: 1, 8: -s, 10: s, 14: 128, 15: 1},
	}
}

func R51TestCheckNodePoses(t testing.TB, bad, neighbor *mdx.NodePoseResult) {
	t.Helper()
	if bad == nil || neighbor == nil {
		t.Fatal("缺同事件实际节点结果")
	}
	for _, node := range []uint32{0, 1} {
		stack, err := bad.NodeStack(node)
		if err != nil || stack[0] != 1 || stack[1] != 0 || stack[2] != 0 {
			t.Fatal("锁X平行未保第一列", node, stack, err)
		}
		for i := 3; i < 9; i++ {
			if !math.IsNaN(float64(stack[i])) {
				t.Fatal("锁X平行缺原后两列NaN", node, stack)
			}
		}
		world, err := bad.NodeWorld(node)
		if err != nil {
			t.Fatal(err)
		}
		for i := 9; i < 12; i++ {
			if !math.IsNaN(float64(world[i])) || node == 0 && !math.IsNaN(float64(stack[i])) {
				t.Fatal("原pivot后继没有传播NaN", node, stack, world)
			}
		}
		if node == 1 && (stack[9] != 0 || stack[10] != -128 || stack[11] != 0) {
			t.Fatal("锁X祖先stack未保有限实例平移", stack)
		}
		good, err := neighbor.NodeWorld(node)
		if err != nil {
			t.Fatal(err)
		}
		for _, value := range good {
			if !finite(value) {
				t.Fatal("同源旋转邻居不是有限姿态", node, good)
			}
		}
	}
}

// 沿快照的真实PoolSlot和已提交WORD槽比较旧位置；head scratch与UV年龄不冒不可变。
func R51TestCheckOldAndNewEffects(t testing.TB, old, next ModelFrameInput) {
	t.Helper()
	if old.PRE2 == nil || next.PRE2 == nil || old.Ribbon == nil || next.Ribbon == nil {
		t.Fatal("缺真实PRE2或RIBB快照")
	}
	pre2 := func(in ModelFrameInput, id uint64) mdx.PRE2EmitterSnapshot {
		t.Helper()
		for i := 0; i < in.PRE2.EmitterCount(); i++ {
			e, err := in.PRE2.Emitter(i)
			if err != nil {
				t.Fatal(err)
			}
			if e.ModelInstanceID == id {
				return e
			}
		}
		t.Fatal("缺实际PRE2实例", id)
		return mdx.PRE2EmitterSnapshot{}
	}
	ribbon := func(in ModelFrameInput, id uint64) (int, mdx.RibbonEmitterSnapshot) {
		t.Helper()
		for i := 0; i < in.Ribbon.EmitterCount(); i++ {
			e, err := in.Ribbon.Emitter(i)
			if err != nil {
				t.Fatal(err)
			}
			if e.ModelInstanceID == id {
				return i, e
			}
		}
		t.Fatal("缺实际RIBB实例", id)
		return 0, mdx.RibbonEmitterSnapshot{}
	}
	isFinite := func(position [3]float32) bool {
		return finite(position[0]) && finite(position[1]) && finite(position[2])
	}
	hasNaN := func(position [3]float32) bool {
		return math.IsNaN(float64(position[0])) || math.IsNaN(float64(position[1])) || math.IsNaN(float64(position[2]))
	}
	for _, id := range []uint64{101, 102} {
		before, after := pre2(old, id), pre2(next, id)
		if len(before.Live) == 0 || len(after.Live) <= len(before.Live) {
			t.Fatal("没有真实旧粒子与后续出生", id, len(before.Live), len(after.Live))
		}
		newParticles := make(map[uint32][3]float32, len(after.Live))
		finiteCount, badCount := 0, 0
		for _, live := range after.Live {
			newParticles[live.PoolSlot] = live.Particle.Position
			if isFinite(live.Particle.Position) {
				finiteCount++
			} else {
				if !hasNaN(live.Particle.Position) {
					t.Fatal("新PRE2位置不是原NaN类别", id, live)
				}
				badCount++
			}
		}
		for _, live := range before.Live {
			position, present := newParticles[live.PoolSlot]
			if !present || !isFinite(live.Particle.Position) || position != live.Particle.Position {
				t.Fatal("旧世界空间PRE2位置被新pose改写", id, live, position)
			}
		}
		if finiteCount == 0 || id == 101 && badCount == 0 || id == 102 && badCount != 0 {
			t.Fatal("PRE2旧有限与新节点类别不符", id, finiteCount, badCount)
		}
		oldIndex, oldEmitter := ribbon(old, id)
		newIndex, newEmitter := ribbon(next, id)
		if oldEmitter.IndexCount <= 2 || newEmitter.IndexCount <= oldEmitter.IndexCount {
			t.Fatal("没有真实旧环与后续WORD", id, oldEmitter, newEmitter)
		}
		committed := map[uint16][3]float32{}
		for n := uint32(0); n < oldEmitter.IndexCount-2; n++ {
			index, err := old.Ribbon.Index(oldIndex, n)
			if err != nil {
				t.Fatal(err)
			}
			v, err := old.Ribbon.Vertex(oldIndex, uint32(index))
			if err != nil || !isFinite(v.Position) {
				t.Fatal("旧已提交环槽不是有限位置", id, index, v, err)
			}
			committed[index] = v.Position
		}
		newReferences := map[uint16]bool{}
		finiteCount, badCount = 0, 0
		for n := uint32(0); n < newEmitter.IndexCount; n++ {
			index, err := next.Ribbon.Index(newIndex, n)
			if err != nil {
				t.Fatal(err)
			}
			v, err := next.Ribbon.Vertex(newIndex, uint32(index))
			if err != nil {
				t.Fatal(err)
			}
			newReferences[index] = true
			if isFinite(v.Position) {
				finiteCount++
			} else {
				if !hasNaN(v.Position) {
					t.Fatal("新RIBB位置不是原NaN类别", id, index, v)
				}
				badCount++
			}
		}
		for index, position := range committed {
			v, err := next.Ribbon.Vertex(newIndex, uint32(index))
			if err != nil || !newReferences[index] || v.Position != position {
				t.Fatal("旧已提交RIBB位置被新pose改写", id, index, position, v, err)
			}
		}
		if len(committed) == 0 || finiteCount == 0 || id == 101 && badCount == 0 || id == 102 && badCount != 0 {
			t.Fatal("RIBB旧有限与新节点类别不符", id, finiteCount, badCount)
		}
	}
}

func TestR51GameNodeNormalizationConsumers(t *testing.T) {
	t.Run("parallel_camera_ordinary_derived_and_old_flight", func(t *testing.T) {
		a := R51TestNodeNormalizationAsset(t)
		worlds := R51TestNodeWorlds()
		scene := r30Scene(a)
		scene.Objects[0].World = worlds[0]
		r, _ := r13Open(t, scene)
		view := testView()
		view.Revision++
		view.View = [16]float32{0: 1, 5: .6, 6: .8, 9: .8, 10: -.6, 14: -1000, 15: 1}
		view.Projection = [16]float32{0: 1, 5: -1, 10: -2000.0 / 1999, 11: -1, 14: -2000.0 / 1999}
		view.NativeCamera = mdx.ClassicCamera{Present: true, Eye: [3]float32{0, -600, 800}, Direction: [3]float32{0, .6, -.8}}
		if err := r.SetView(view); err != nil {
			t.Fatal(err)
		}
		rt := R46TestMixedRuntime(t, scene.DocID, a, [2]uint64{101, 102})
		steps := [2]R46TestPoseStep{{ID: 101, World: worlds[0], Speed: 1, IncrementMS: 1}, {ID: 102, World: worlds[1], Speed: 1, IncrementMS: 1}}
		R46TestPublishBatch(t, rt, r, steps, 3000)
		R16TestGlobalStepDelta(t, rt, .25)
		steps[0].IncrementMS, steps[1].IncrementMS = 250, 250
		R46TestPublishBatch(t, rt, r, steps, 3500)
		oldInput := r49DerivedInput(t, r, rt, a, worlds[1])
		oldPose := rt.Publications[101].NodePose()
		if err := r.PrepareModelFrame(oldInput); err != nil {
			t.Fatal("旧有限姿态未进入实际renderer", err)
		}
		old := r13Freeze(t, r)
		uploads := make([][]byte, len(old.Uploads))
		for i, upload := range old.Uploads {
			uploads[i] = append([]byte(nil), upload.Source...)
		}
		oldStamp := oldPose.Info().LastPoseStamp
		view.Revision++
		view.View = [16]float32{2: 1, 5: 1, 8: 1, 13: -128, 14: -600, 15: 1}
		view.NativeCamera = mdx.ClassicCamera{Present: true, Eye: [3]float32{600, 0, 128}, Target: [3]float32{0, 0, 128}, Direction: [3]float32{-1, 0, 0}}
		if err := r.SetView(view); err != nil {
			t.Fatal(err)
		}
		R46TestPublishBatch(t, rt, r, steps, 4000)
		middle := r49DerivedInput(t, r, rt, a, worlds[1])
		bad, neighbor := rt.Publications[101].NodePose(), rt.Publications[102].NodePose()
		R51TestCheckNodePoses(t, bad, neighbor)
		if middle.DerivedModels[0].NodePose != neighbor || middle.DerivedModels[0].Publication.NodePose() != neighbor || rt.Publications[101].ClassicInput(255).NodePose != bad || bad.Info().LastPoseStamp.CameraRevision != view.Revision || oldPose.Info().LastPoseStamp != oldStamp {
			t.Fatal("新相机普通/派生没有各自同事件的共同姿态")
		}
		if err := r.PrepareModelFrame(middle); err != nil {
			t.Fatal("水平相机新pose没有接纳独立sample", err)
		}
		R16TestGlobalStepDelta(t, rt, .25)
		R46TestPublishBatch(t, rt, r, steps, 4250)
		nextInput := r49DerivedInput(t, r, rt, a, worlds[1])
		if nextInput.SampleSerial <= middle.SampleSerial || nextInput.PosePublishSerial <= middle.PosePublishSerial {
			t.Fatal("后继真实事件没有独立sample与pose序")
		}
		R51TestCheckOldAndNewEffects(t, oldInput, nextInput)
		if err := r.PrepareModelFrame(nextInput); err != nil {
			t.Fatal("新旧效果同存未进入renderer", err)
		}
		next := r13Freeze(t, r)
		facts, err := R37TestInspectNodePacket(r, next)
		if err != nil || len(facts.Geosets) != 2 || len(facts.PRE2) != 2 || len(facts.Ribbon) != 2 || facts.PRE2Stats.LiveParticles == 0 || facts.RibbonStats.WordIndices == 0 {
			t.Fatal("实际三消费者没有完整提交", err, facts)
		}
		for _, geo := range facts.Geosets {
			if geo.NodeDomain != mdx.ClassicNodeGameArithmetic || len(geo.Groups) != 1 || !geo.UploadedGroups {
				t.Fatal("实际GEOS组或上传不符", geo)
			}
			if geo.Object.Slot == 1 {
				if geo.Groups[0][0] != 0x3f800000 || math.Float32frombits(geo.Groups[0][1]) != 0 || math.Float32frombits(geo.Groups[0][2]) != 0 {
					t.Fatal("普通锁X组未保第一列", geo)
				}
				for i := 3; i < 12; i++ {
					if !math.IsNaN(float64(math.Float32frombits(geo.Groups[0][i]))) {
						t.Fatal("普通锁X组缺原NaN类别", geo)
					}
				}
			} else if geo.Object.Slot == 0 {
				for _, word := range geo.Groups[0] {
					if !finite(math.Float32frombits(word)) {
						t.Fatal("派生有限邻居被错误污染", geo)
					}
				}
			} else {
				t.Fatal("出现非预期普通对象", geo.Object)
			}
		}
		for _, fx := range append(append([]R37NodeFXFact{}, facts.PRE2...), facts.Ribbon...) {
			if fx.ReferencedVertices == 0 || fx.Model == 101 && (fx.NonfiniteReferencedVertices == 0 || fx.NonfiniteReferencedVertices == fx.ReferencedVertices) || fx.Model == 102 && fx.NonfiniteReferencedVertices != 0 {
				t.Fatal("真实特效未保有限旧尾及新类别", fx)
			}
		}
		for i, upload := range old.Uploads {
			if !bytes.Equal(upload.Source, uploads[i]) {
				t.Fatal("新pose改写旧flight上传正文")
			}
		}
		r30FinishFrame(r, next)
		r30FinishFrame(r, old)
	})
}
