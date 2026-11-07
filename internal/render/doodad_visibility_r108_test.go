package render

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func r108MixedSource(t *testing.T, extent mdx.ModelExtent, hasRoot bool, mirrored bool) (InitialScene, *R16TestRuntime) {
	t.Helper()
	body := r16Source(true, true, 1)
	if hasRoot {
		body += fmt.Sprintf(`Model "R108" { MinimumExtent {%g,%g,%g}, MaximumExtent {%g,%g,%g}, BoundsRadius %g, }`, extent.Minimum[0], extent.Minimum[1], extent.Minimum[2], extent.Maximum[0], extent.Maximum[1], extent.Maximum[2], extent.Radius)
	}
	a := R16TestAsset(t, []byte(body), mdx.ClassicTextMDL, 181, true, true)
	a.HasRootExtent, a.RootExtent = hasRoot, extent
	s := testScene(9)
	s.Models = []ModelAsset{a}
	s.Objects = make([]Object, 2)
	for i := range s.Objects {
		s.Objects[i] = Object{ID: ObjectID{uint32(i + 1), 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance(), DoodadVisibility: i == 0}
	}
	if mirrored {
		// 有符号非均匀scale加90度旋转；声明门只读scale和原点，不反解World基长。
		s.Objects[0].Appearance.EffectiveScale = [3]float32{-1, 2, -1}
		s.Objects[0].World = [16]float32{2: -1, 5: -1, 8: -2, 15: 1}
	}
	rt := R16TestNewRuntime(t, s.DocID, []ModelAsset{a, a}, []uint64{101, 102})
	for _, step := range []struct {
		x               float32
		animation, tick uint32
	}{{-96, 1000, 3000}, {-32, 1500, 3500}, {32, 2000, 4000}} {
		for i, id := range []uint64{101, 102} {
			world := s.Objects[i].World
			world[12] = step.x + float32(i)*64
			rt.Publish(t, id, world, classicFixtureCamera(), 1, step.animation, step.tick)
			s.Objects[i].World = world
		}
	}
	R16TestGlobalStepDelta(t, rt, .25)
	R16TestGlobalStepDelta(t, rt, .25)
	return s, rt
}

func r108Open(t *testing.T, s InitialScene, view ViewState) (*Renderer, *fakeResources) {
	t.Helper()
	resources := newFakeResources()
	r := newRenderer(resources, 108)
	r.camera = resources.ref()
	if err := r.SetView(view); err != nil {
		t.Fatal("合法冻结视图未接纳", err)
	}
	if err := r.Open(s); err != nil {
		t.Fatal("合法普通声明源未冷开", err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r, resources
}

func TestR108RendererDoodadDeclaredVisibility(t *testing.T) {
	var nilSelection *DoodadCullSelection
	var zeroSelection DoodadCullSelection
	if nilSelection.Count() != 0 || nilSelection.Contains(ObjectID{1, 1}) || zeroSelection.Count() != 0 || zeroSelection.Contains(ObjectID{1, 1}) || (&Renderer{}).CulledDoodadObjects() != nil {
		t.Fatal("零值／nil选择或未开场景不是空集合")
	}
	normal := mdx.ModelExtent{Radius: 64, Minimum: [3]float32{-64, -64, -64}, Maximum: [3]float32{64, 64, 64}}
	inverted := mdx.ModelExtent{Radius: 2000, Minimum: [3]float32{2000, -64, -64}, Maximum: [3]float32{-2000, 64, 64}}
	outside2D := mdx.ModelExtent{Radius: 2, Minimum: [3]float32{1024, -1, -1}, Maximum: [3]float32{1026, 1, 1}}
	outsidePlane := mdx.ModelExtent{Radius: 2, Minimum: [3]float32{600, -1, -1}, Maximum: [3]float32{602, 1, 1}}
	t.Run("真D041正序保留与合成反号及view失败", func(t *testing.T) {
		r, _ := testRenderer(t, 9)
		defer r.Close()
		if r.doodadView.Rect != ([4]float32{-768, -768, 768, 768}) {
			t.Fatal("原正交八角未按XY外扩256", r.doodadView.Rect)
		}
		v := testView()
		v.Revision, v.Width, v.Height = 2, 1280, 780
		negativeZero := math.Float32frombits(0x80000000)
		// A独立冻结的真实R105/R106相机矩阵；不能用固定Far5000或NativeCamera.Eye造矩形。
		v.View = [16]float32{1, 0, negativeZero, 0, negativeZero, .4226182699203491, .9063078165054321, 0, negativeZero, .9063078165054321, -.4226182699203491, 0, -11000, 11824.2626953125, -13903.40625, 1}
		v.Projection = [16]float32{1.4711613655090332, 0, 0, 0, 0, -2.4142136573791504, 0, 0, 0, 0, -1.0005335807800293, -1, 0, 0, -16.00853729248047, 0}
		if err := r.SetView(v); err != nil {
			t.Fatal(err)
		}
		wantRect := [4]float32{-9650.099609375, -16847.5, 31650.099609375, 7606.150390625}
		for i, want := range wantRect {
			if math.Abs(float64(r.doodadView.Rect[i]-want)) > .01 {
				t.Fatal("实际VP八角矩形偏离独立字面", i, r.doodadView.Rect, wantRect)
			}
		}
		// 真MODL七float先Radius再Min/Max，不能再把Radius误作MinX。
		e := mdx.ModelExtent{Radius: 1280, Minimum: [3]float32{-1280, -1280, -1280}, Maximum: [3]float32{1280, 1280, 1280}}
		box := mdx.DoodadDeclaredCullBox(e, [3]float32{5049.65185546875, -9978.955078125, 118}, [3]float32{14, 52, 61.69240188598633})
		if box.Corner1 != ([3]float32{-12870.34765625, -76538.953125, -78848.2734375}) || box.Corner2 != ([3]float32{22969.65234375, 56581.046875, 79084.2734375}) {
			t.Fatal("原始声明两角／signed scale被改写", box)
		}
		rect := r.doodadView.Rect
		if got := [4]bool{rect[2] > box.Corner1[0], rect[3] > box.Corner1[1], box.Corner2[0] > rect[0], box.Corner2[1] > rect[1]}; got != ([4]bool{true, true, true, true}) || !mdx.DoodadVisibleInView(box, r.doodadView) {
			t.Fatal("正确D041正序声明被误剔", got)
		}
		// 另设合成反号，只核通用规则；不冒真实D041原字或消黑条件。
		e.Minimum[0], e.Maximum[0] = 1280, -1280
		synthetic := mdx.DoodadDeclaredCullBox(e, [3]float32{5049.65185546875, -9978.955078125, 118}, [3]float32{14, 52, 61.69240188598633})
		if mdx.DoodadVisibleInView(synthetic, r.doodadView) {
			t.Fatal("合成反号窄视应拒")
		}
		wide := r.doodadView
		wide.Rect = [4]float32{-20000, -80000, 40000, 80000}
		if !mdx.DoodadVisibleInView(synthetic, wide) {
			t.Fatal("反号盒被硬编码恒拒，宽矩形与同六面应通过")
		}
		oldView, oldCull := r.view, r.doodadView
		bad := v
		bad.Revision++
		bad.Projection = [16]float32{}
		if err := r.SetView(bad); !errors.Is(err, ErrInvalidInput) || r.view != oldView || r.doodadView != oldCull {
			t.Fatal("坏视图部分替换已冻结资格", err)
		}
	})

	for _, input := range []struct {
		name                    string
		extent                  mdx.ModelExtent
		hasRoot, wide, mirrored bool
		want                    uint64
		stage                   string
	}{{"正序声明2D拒而屏内同源其他域保留", outside2D, true, false, false, 1, "2D"}, {"正序声明2D过六面拒", outsidePlane, true, false, false, 1, "六面"}, {"合成反号窄视拒", inverted, true, false, false, 1, ""}, {"正常声明不误剔", normal, true, false, false, 2, ""}, {"缺头保原域", inverted, false, false, false, 2, ""}, {"合成反号宽视可过", inverted, true, true, false, 2, ""}, {"负scale与旋转不改声明算法", normal, true, false, true, 2, ""}} {
		t.Run(input.name, func(t *testing.T) {
			s, rt := r108MixedSource(t, input.extent, input.hasRoot, input.mirrored)
			v := testView()
			if input.wide {
				v.Projection[0] = 1.0 / 4096
			}
			r, _ := r108Open(t, s, v)
			frame := rt.Input(t, r)
			frame.PRE2DrawModels = []PRE2ModelIdentity{}
			culled := r.CulledDoodadObjects()
			if culled == nil || r.CulledDoodadObjects() != culled {
				t.Fatal("相同scene/View未复用已计算选择，含空集合")
			}
			for _, object := range s.Objects {
				if !culled.Contains(object.ID) {
					frame.PRE2DrawModels = append(frame.PRE2DrawModels, PRE2ModelIdentity{frame.PRE2ObjectInstances[object.ID], uint64(object.ID.Generation)})
				}
			}
			if err := r.PrepareModelFrame(frame); err != nil {
				t.Fatal("完整三族取样未成功", err)
			}
			if r.CulledDoodadObjects() != culled || culled.Count() != 2-int(input.want) {
				t.Fatal("renderer收集重新建立选择或改变剔除数量")
			}
			f := r.modelFrame
			if input.stage != "" {
				o := s.Objects[0]
				box := mdx.DoodadDeclaredCullBox(input.extent, [3]float32{o.World[12], o.World[14], o.World[13]}, o.Appearance.EffectiveScale)
				rect := r.doodadView.Rect
				want2D := [4]bool{true, true, true, true}
				if input.stage == "2D" {
					want2D[0] = false
				}
				got := [4]bool{rect[2] > box.Corner1[0], rect[3] > box.Corner1[1], box.Corner2[0] > rect[0], box.Corner2[1] > rect[1]}
				if got != want2D || mdx.DoodadVisibleInView(box, r.doodadView) || !visible(f.geos[0].box, multiply(v.Projection, v.View)) {
					t.Fatal("正序声明门与既有GEOS晚裁剪未被独立区分", input.stage, got, want2D)
				}
			}
			if f.stats.SampledInstances != 2 || len(f.geos) != 2 || f.pre2.stats.Collected != input.want || f.ribbon.stats.Collected != 2 || f.pre2.stats.LiveParticles < 2 {
				t.Fatal("声明门改变了采样／RIBB目录或PRE2实际收集量", f.stats, f.pre2.stats, f.ribbon.stats)
			}
			var counts [3]uint64
			for _, q := range f.q24 {
				switch {
				case q.geo != nil:
					counts[0]++
				case q.pre2 != nil:
					counts[1]++
				case q.ribbon != nil:
					counts[2]++
				}
			}
			if counts != ([3]uint64{input.want, input.want, input.want}) || f.pre2.stats.Accepted != input.want || f.pre2.stats.Draws != input.want || f.ribbon.stats.Accepted != input.want || f.ribbon.stats.NonEmptyStrips != input.want {
				t.Fatal("普通自身GEOS/P2/RIBB未同资格或按资产误删其他域", counts, f.pre2.stats, f.ribbon.stats)
			}
			p := r13Freeze(t, r)
			defer p.Lease.Release()
			if f.stats.Queue24Accepted != input.want*3 {
				t.Fatal("最终队列未反映三族实际接纳", f.stats)
			}
		})
	}

	t.Run("声明拒绝可省投影而可见身份仍保旧packet", func(t *testing.T) {
		s, rt := r108MixedSource(t, outside2D, true, false)
		r, resources := r108Open(t, s, testView())
		culled := r.CulledDoodadObjects()
		if culled.Count() != 1 || !culled.Contains(ObjectID{1, 1}) || culled.Contains(ObjectID{2, 1}) {
			t.Fatal("公开选择不是当前scene/View的普通对象集合", culled)
		}
		// 来源是已有R108真实运行体；只按公开模型选择入口冻结剩余同源实例。
		selectedInput := func() ModelFrameInput {
			t.Helper()
			in := rt.Input(t, r)
			info := in.PRE2.Info()
			stamp := mdx.PRE2ClockStamp{DocID: info.DocID, Revision: info.Revision, TerrainOrder: info.TerrainOrder, SimulationRevision: info.SimulationRevision, SampleSerial: info.SampleSerial, StepSerial: info.StepSerial, PosePublishSerial: info.PosePublishSerial, CameraRevision: info.CameraRevision}
			var err error
			in.PRE2, err = rt.PRE2.SnapshotForRenderModels(mdx.PRE2SnapshotInput{Stamp: stamp}, []mdx.PRE2ModelKey{{DocID: info.DocID, ModelInstanceID: 102, Generation: 1}})
			if err != nil {
				t.Fatal(err)
			}
			in.PRE2DrawModels = []PRE2ModelIdentity{{102, 1}}
			return in
		}
		input := selectedInput()
		if err := r.PrepareModelFrame(input); err != nil {
			t.Fatal(err)
		}
		if r.modelFrame.pre2.stats.Emitters != 1 || r.modelFrame.pre2.stats.Collected != 1 {
			t.Fatal("未按真实投影报告快照与收集量", r.modelFrame.pre2.stats)
		}
		oldFrame := r.modelFrame
		old := r13Freeze(t, r)
		defer old.Lease.Release()
		push := append([]byte(nil), old.Passes[0].Push...)
		runs := append([]rendering.SceneDrawRun(nil), old.Passes[0].Runs...)
		uploads := make([][]byte, len(old.Uploads))
		for i, upload := range old.Uploads {
			uploads[i] = append([]byte(nil), upload.Source...)
		}
		geometry := map[rendering.SceneResourceRef]fakeGeometry{}
		for ref, body := range resources.geometry {
			geometry[ref] = fakeGeometry{append([]rendering.Vertex(nil), body.vertices...), append([]uint32(nil), body.indices...)}
		}
		bad := selectedInput()
		bad.PRE2ObjectInstances[ObjectID{2, 1}] = 0
		if err := r.PrepareModelFrame(bad); !errors.Is(err, ErrConflict) || r.modelFrame != oldFrame {
			t.Fatal("可见对象绕过绑定错误或换了旧frame", err)
		}
		bad = selectedInput()
		bad.PRE2 = input.PRE2
		if err := r.PrepareModelFrame(bad); !errors.Is(err, ErrConflict) || r.modelFrame != oldFrame {
			t.Fatal("选择快照绕过完整stamp或换了旧frame", err)
		}
		retry := r13Freeze(t, r)
		defer retry.Lease.Release()
		if r.modelFrame != oldFrame || r.CulledDoodadObjects() != culled || !bytes.Equal(push, old.Passes[0].Push) {
			t.Fatal("失败后不能冻结原frame或改写旧push")
		}
		wide := r.view
		wide.Revision++
		wide.Projection[0] = 1.0 / 4096
		if err := r.SetView(wide); err != nil {
			t.Fatal("合法宽视图未接纳", err)
		}
		visibleSelection := r.CulledDoodadObjects()
		if visibleSelection == nil || visibleSelection == culled || visibleSelection.Count() != 0 || r.CulledDoodadObjects() != visibleSelection {
			t.Fatal("真实SetView未发布并复用新的空选择")
		}
		badView := wide
		badView.Revision++
		badView.Projection = [16]float32{}
		if err := r.SetView(badView); !errors.Is(err, ErrInvalidInput) || r.CulledDoodadObjects() != visibleSelection {
			t.Fatal("失败SetView替换了原选择", err)
		}
		// 无对象事件的真实地形维护不改变普通声明盒输入。
		pointBefore := r.scene.terrain.source.Points[0]
		pointAfter := pointBefore
		binary.LittleEndian.PutUint16(pointAfter[:2], 8192+256)
		if err := r.Apply(ChangeSet{DocID: s.DocID, BaseRevision: 1, Revision: 2, Terrain: []TerrainPointChange{{Index: 0, Before: pointBefore, After: pointAfter}}}); err != nil || r.CulledDoodadObjects() != visibleSelection {
			t.Fatal("无对象事件的地形维护丢失已冻结选择", err)
		}
		before := s.Objects[0]
		moved := before
		moved.World[12] = 8192
		pointNext := pointAfter
		binary.LittleEndian.PutUint16(pointNext[:2], 8192+512)
		delta := ChangeSet{DocID: s.DocID, BaseRevision: 2, Revision: 3, Terrain: []TerrainPointChange{{Index: 0, Before: pointAfter, After: pointNext}}, Updated: []ObjectUpdate{{Before: before, After: moved, ChangeMask: ObjectChangePosition}}, ObjectEvents: []ObjectEvent{{Kind: ObjectEventUpdate, ID: moved.ID}}}
		// 候选对象已准备后注入既有资源失败，核失败Apply不提前撤销选择。
		resources.failGeometry = resources.geometryCalls + 1
		if err := r.Apply(delta); err == nil || resources.geometryCalls != resources.failGeometry || r.scene.revision != 2 || r.scene.objects[before.ID].object != before || r.CulledDoodadObjects() != visibleSelection {
			t.Fatal("真实失败Apply没有保留原对象与剔除选择", err)
		}
		resources.failGeometry = 0
		if err := r.Apply(delta); err != nil || r.scene.modelWorkset != nil {
			t.Fatal("成功对象事件未撤销原选择引用", err)
		}
		movedSelection := r.CulledDoodadObjects()
		if movedSelection == nil || movedSelection == visibleSelection || movedSelection == culled || movedSelection.Count() != 1 || !movedSelection.Contains(moved.ID) || r.CulledDoodadObjects() != movedSelection {
			t.Fatal("成功对象事件后未按真实输入新建并复用选择")
		}
		if culled.Count() != 1 || !culled.Contains(before.ID) || culled.Contains(ObjectID{2, 1}) || visibleSelection.Count() != 0 || visibleSelection.Contains(before.ID) {
			t.Fatal("新视图或成功对象事件改写了旧冻结集合")
		}
		if !bytes.Equal(push, old.Passes[0].Push) || !reflect.DeepEqual(runs, old.Passes[0].Runs) {
			t.Fatal("新视图或对象事件改写了旧packet的push／run")
		}
		for i, upload := range old.Uploads {
			if !bytes.Equal(uploads[i], upload.Source) {
				t.Fatal("新视图或对象事件改写了旧packet上传正文", i)
			}
		}
		for ref, body := range geometry {
			if !reflect.DeepEqual(resources.geometry[ref], body) {
				t.Fatal("失败重送改写了旧packet资源", ref)
			}
		}
	})

	t.Run("全部普通对象被剔仍接纳非nil空目录", func(t *testing.T) {
		s, rt := r108MixedSource(t, outside2D, true, false)
		s.Objects[1].DoodadVisibility = true
		r, _ := r108Open(t, s, testView())
		if r.CulledDoodadObjects().Count() != 2 {
			t.Fatal("空选择夹具没有实际剔除全部普通对象")
		}
		in := rt.Input(t, r)
		info := in.PRE2.Info()
		stamp := mdx.PRE2ClockStamp{DocID: info.DocID, Revision: info.Revision, TerrainOrder: info.TerrainOrder, SimulationRevision: info.SimulationRevision, SampleSerial: info.SampleSerial, StepSerial: info.StepSerial, PosePublishSerial: info.PosePublishSerial, CameraRevision: info.CameraRevision}
		var err error
		in.PRE2, err = rt.PRE2.SnapshotForRenderModels(mdx.PRE2SnapshotInput{Stamp: stamp}, []mdx.PRE2ModelKey{})
		if err != nil {
			t.Fatal(err)
		}
		in.PRE2DrawModels = []PRE2ModelIdentity{}
		if err = r.PrepareModelFrame(in); err != nil || r.modelFrame.pre2 == nil || r.modelFrame.pre2.stats.Emitters != 0 || r.modelFrame.pre2.stats.Collected != 0 {
			t.Fatal("同stamp空投影未接纳", err)
		}
	})

	t.Run("声明位型来源与Object恢复完整性", func(t *testing.T) {
		s, _ := r108MixedSource(t, normal, true, false)
		a := s.Models[0]
		a.RootExtent.Radius = math.Float32frombits(0x7fc01234)
		if !sameSourceDefinition(a, a) {
			t.Fatal("相同raw IEEE头不能保同源")
		}
		base := modelCatalogHash([]ModelAsset{a})
		for i := 0; i < 7; i++ {
			changed := a
			p := &changed.RootExtent.Radius
			if i > 0 && i < 4 {
				p = &changed.RootExtent.Minimum[i-1]
			} else if i >= 4 {
				p = &changed.RootExtent.Maximum[i-4]
			}
			*p = math.Float32frombits(math.Float32bits(*p) ^ 1)
			if sameSourceDefinition(a, changed) || modelCatalogHash([]ModelAsset{changed}) == base {
				t.Fatal("声明原头改一位未进入source／catalog", i)
			}
		}
		missing := a
		missing.HasRootExtent = false
		if sameSourceDefinition(a, missing) || modelCatalogHash([]ModelAsset{missing}) == base {
			t.Fatal("声明存在位丢失未改变身份")
		}
		r, _ := r108Open(t, s, testView())
		cp, err := r.ExportModelState()
		if err != nil {
			t.Fatal(err)
		}
		shadow, err := r.ExportFixedShadowState()
		if err != nil {
			t.Fatal(err)
		}
		recovered := s
		recovered.ModelRecovery, recovered.FixedShadowState = cp, &shadow
		next, _ := r108Open(t, recovered, testView())
		if !next.scene.objects[ObjectID{1, 1}].object.DoodadVisibility || rootExtentWords(next.scene.modelSources[sourceID(s.Objects[0])].asset.RootExtent) != rootExtentWords(normal) {
			t.Fatal("同Doc恢复丢来源bool或原声明头")
		}
		fresh := s
		fresh.DocID = "R108新文档"
		fresh.ModelState.DocID = fresh.DocID
		cold, _ := r108Open(t, fresh, testView())
		if !cold.scene.objects[ObjectID{1, 1}].object.DoodadVisibility || !cold.scene.modelSources[sourceID(s.Objects[0])].asset.HasRootExtent {
			t.Fatal("新Doc冷开丢声明资格输入")
		}
		bad := *cp
		bad.instances = append([]recoveredModelInstance(nil), cp.instances...)
		bad.instances[0].object.DoodadVisibility = false
		if modelRecoveryIntegrity(&bad) == cp.Info().Integrity || sameSnapshotObject(s.Objects[0], bad.instances[0].object) || shadowStateIntegrity(FixedShadowState{Objects: []Object{s.Objects[0]}}) == shadowStateIntegrity(FixedShadowState{Objects: []Object{bad.instances[0].object}}) {
			t.Fatal("普通来源bool未进CP／同对象缓存身份")
		}
		badInput := recovered
		badInput.ModelRecovery = &bad
		if candidate, err := coldModelCPU(badInput); err != nil {
			t.Fatal(err)
		} else if _, err := candidate.restoreModels(badInput); !errors.Is(err, ErrConflict) {
			t.Fatal("篡改bool的CP仍能恢复", err)
		}
		f := &classicFrame{}
		visible, hidden := newModelFrameDigest(r, f), newModelFrameDigest(r, f)
		visible.hash.Write(appendDoodadVisibility(nil, ObjectID{1, 1}, true))
		hidden.hash.Write(appendDoodadVisibility(nil, ObjectID{1, 1}, false))
		if visible.finish() == hidden.finish() {
			t.Fatal("几何相同而资格不同仍得同帧摘要")
		}
	})
}
