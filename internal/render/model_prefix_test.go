package render

import (
	"bytes"
	"encoding/binary"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func r26PrefixAsset(filter uint32, layers int) ModelAsset {
	source := classicFixtureSource(48, layers, filter, false, false)
	source = strings.Replace(source, "MaterialID 0,", "MaterialID 0, MinimumExtent {-48,-48,128}, MaximumExtent {48,48,128},", 1)
	a := classicFixtureAsset(AssetKey{3}, AssetKey{2}, 48, layers, filter, false)
	a.Definition = classicDefinition(source)
	if layers == 0 {
		a.Textures = nil
	}
	return a
}

func r26AssertPrefixWorlds(t testing.TB, frame *classicFrame, transparent bool) {
	t.Helper()
	s := frame.stats
	var geos []*sampledGeoset
	if transparent {
		if s.Queue24Collected != 10001 || s.Queue24Accepted != 10000 || s.Queue24Truncated != 1 || s.Queue20Collected != 0 || s.Queue20Accepted != 0 || s.Queue20Truncated != 0 {
			t.Fatal("24B前缀或另一队列不符", s)
		}
		for _, q := range frame.q24 {
			geos = append(geos, q.geo)
		}
	} else {
		if s.Queue20Collected != 10001 || s.Queue20Accepted != 10000 || s.Queue20Truncated != 1 || s.Queue24Collected != 0 || s.Queue24Accepted != 0 || s.Queue24Truncated != 0 {
			t.Fatal("20B前缀或另一队列不符", s)
		}
		for _, q := range frame.q20 {
			geos = append(geos, q.geo)
		}
	}
	if len(geos) != 10000 {
		t.Fatal("实际记录数不是独立事前10000", len(geos))
	}
	seen := make(map[float32]bool, len(geos))
	for _, g := range geos {
		if g == nil {
			t.Fatal("隔离GEOS夹具混入其它producer")
		}
		x := g.object.object.World[12]
		if seen[x] || x != -192 && (x < 10001 || x > 19999 || x != float32(int(x))) {
			t.Fatal("接纳身份不在事前源WorldX集合或重复", x)
		}
		seen[x] = true
	}
	if !seen[-192] || seen[192] {
		t.Fatal("第10000屏内红未接纳或第10001尾被补画")
	}
	for i := 1; i <= 9999; i++ {
		if !seen[float32(10000+i)] {
			t.Fatal("屏外前缀缺失", i)
		}
	}
}

func TestR26RendererGEOSPrefixOrdinaryAndDerived(t *testing.T) {
	for _, name := range []string{"ordinary_20", "ordinary_24", "derived_20", "derived_24"} {
		t.Run(name, func(t *testing.T) {
			derived := strings.HasPrefix(name, "derived")
			transparent := strings.HasSuffix(name, "24")
			filter := uint32(0)
			if transparent {
				filter = 2
			}
			scene := testScene(9)
			asset := r26PrefixAsset(filter, 1)
			scene.Models, scene.Objects = []ModelAsset{asset}, nil
			var models []DerivedModelFrame
			for i := 1; i <= 10001; i++ {
				world := identity()
				world[12] = float32(10000 + i)
				if i == 10000 {
					world[12] = -192
				} else if i == 10001 {
					world[12] = 192
				}
				if derived {
					models = append(models, DerivedModelFrame{ModelInstanceID: uint64(i), Generation: 1, Asset: asset.Key, SourceKey: asset.SourceKey, World: world, Appearance: classicFixtureAppearance(), Time: mdx.ClassicTime{Sequence: -1}, DrawOrdinal: uint32(i)})
				} else {
					scene.Objects = append(scene.Objects, Object{ID: ObjectID{uint32(i), 1}, Asset: asset.Key, ModelSourceKey: asset.SourceKey, World: world, Appearance: classicFixtureAppearance()})
				}
			}
			r, _ := r4Open(t, scene)
			defer r.Close()
			var first *classicFrame
			for phase := 0; phase < 3; phase++ {
				if phase == 2 {
					view := testView()
					view.Revision++
					view.View[12] = 2048
					view.NativeCamera.Eye[0] += 2048
					view.NativeCamera.Target[0] += 2048
					if err := r.SetView(view); err != nil {
						t.Fatal(err)
					}
				}
				input := ModelFrameInput{DocID: scene.DocID, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1, Times: classicTestTime{}, DerivedModels: models}
				if err := r.PrepareModelFrame(input); err != nil {
					t.Fatal("合法夹具未到实际入队门", phase, err)
				}
				frame := r.modelFrame
				r26AssertPrefixWorlds(t, frame, transparent)
				visible := uint64(2)
				if phase == 2 {
					visible = 0
				}
				if frame.stats.VisibleGeosets != visible || frame.stats.SampledInstances != 10001 {
					t.Fatal("相机诊断或完整采样数量不同", phase, frame.stats)
				}
				calls, reused := uint64(10001), uint64(0)
				if !derived && phase > 0 {
					calls, reused = 0, 10001
				}
				if frame.stats.SamplerCalls != calls || frame.stats.ReusedSnapshots != reused {
					t.Fatal("冷暖实际采样或派生无cache合同变化", phase, frame.stats)
				}
				if first == nil {
					first = frame
				} else {
					r26AssertPrefixWorlds(t, first, transparent)
					if first.camera == frame.camera && phase == 2 || first.sample >= frame.sample {
						t.Fatal("旧冻结帧被新相机或sample原地覆盖")
					}
				}
			}
		})
	}
}

func TestR26RendererGEOSAuthorVisibilityQualification(t *testing.T) {
	for _, name := range []string{"visible_opaque", "visible_blend", "geoa_alpha_zero", "opacity_zero", "layer_visibility_zero", "no_layers", "texture_alpha_zero"} {
		t.Run(name, func(t *testing.T) {
			filter, layers := uint32(0), 1
			if name == "visible_blend" {
				filter = 2
			}
			if name == "no_layers" {
				layers = 0
			}
			a := r26PrefixAsset(filter, layers)
			if name == "geoa_alpha_zero" {
				a.Definition = classicDefinition(classicFixtureSource(48, 1, 0, false, false) + "\nGeosetAnim { GeosetId 0, static Alpha 0, }")
			} else if name == "layer_visibility_zero" {
				a.Definition = classicDefinition(strings.Replace(classicFixtureSource(48, 1, 0, false, false), "static Alpha 1,", "static Alpha 0,", 1))
			}
			scene := testScene(9)
			scene.Models = []ModelAsset{a}
			scene.Objects = []Object{{ID: ObjectID{1, 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance()}}
			if name == "opacity_zero" {
				scene.Objects[0].Appearance.Opacity = 0
			}
			if name == "texture_alpha_zero" {
				for i := range scene.Textures {
					if scene.Textures[i].Key == (AssetKey{2}) {
						for j := 3; j < len(scene.Textures[i].Levels[0].Pixels); j += 4 {
							scene.Textures[i].Levels[0].Pixels[j] = 0
						}
					}
				}
			}
			r, _ := r4Open(t, scene)
			defer r.Close()
			prepareTestModel(t, r)
			want20, want24 := uint64(0), uint64(0)
			if name == "visible_opaque" || name == "texture_alpha_zero" {
				want20 = 1
			} else if name == "visible_blend" {
				want24 = 1
			}
			s := r.modelFrame.stats
			if s.SampledInstances != 1 || s.Queue20Collected != want20 || s.Queue20Accepted != want20 || s.Queue24Collected != want24 || s.Queue24Accepted != want24 || s.Queue20Truncated != 0 || s.Queue24Truncated != 0 {
				t.Fatal("作者资格或后置纹理alpha被相机修复改变", name, s)
			}
		})
	}
}

// run使用的矩阵正文来自实际packet页；通过原组矩阵平移识别本夹具的对象。
func r86mSubmittedWorldX(t testing.TB, page *modelPacketPage, pass rendering.ScenePassPacket, uploads []rendering.SceneUpload, geometry rendering.SceneResourceRef) map[float32]int {
	t.Helper()
	if len(page.storage) != 1 {
		t.Fatal("夹具没有单个模型矩阵页", len(page.storage))
	}
	var blob []byte
	for _, upload := range uploads {
		if upload.Target.Resource == page.storage[0].ref {
			blob = upload.Source
		}
	}
	if len(blob) == 0 {
		t.Fatal("实际packet缺少模型矩阵上传")
	}
	out := make(map[float32]int)
	for _, run := range pass.Runs {
		if run.Geometry != geometry {
			continue
		}
		if uint64(run.PushOffset)+4 > uint64(len(pass.Push)) {
			t.Fatal("模型run缺少矩阵偏移", run)
		}
		start := binary.LittleEndian.Uint32(pass.Push[run.PushOffset:])
		at := uint64(start)*4 + 9*4
		if at+4 > uint64(len(blob)) {
			t.Fatal("模型组矩阵越出实际上传", start, len(blob))
		}
		x := math.Float32frombits(binary.LittleEndian.Uint32(blob[at:]))
		out[x]++
	}
	return out
}

func TestR86mGEOSViewportSubmission(t *testing.T) {
	for _, tc := range []struct {
		name        string
		derived     bool
		transparent bool
	}{
		{"普通20B", false, false},
		{"普通24B", false, true},
		{"派生20B", true, false},
		{"派生24B", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			filter := uint32(0)
			if tc.transparent {
				filter = 2
			}
			asset := r26PrefixAsset(filter, 1)
			scene := testScene(9)
			scene.Models, scene.Objects = []ModelAsset{asset}, nil
			var derived []DerivedModelFrame
			// 源三角X范围为[-48,48]；520横跨视野边缘512，10000明确离屏。
			for i, x := range []float32{0, 520, 10000} {
				world := identity()
				world[12] = x
				if tc.derived {
					derived = append(derived, DerivedModelFrame{ModelInstanceID: uint64(i + 1), Generation: 1, Asset: asset.Key, SourceKey: asset.SourceKey, World: world, Appearance: classicFixtureAppearance(), Time: mdx.ClassicTime{Sequence: -1}, DrawOrdinal: uint32(i)})
				} else {
					scene.Objects = append(scene.Objects, Object{ID: ObjectID{uint32(i + 1), 1}, Asset: asset.Key, ModelSourceKey: asset.SourceKey, World: world, Appearance: classicFixtureAppearance()})
				}
			}
			r, _ := r4Open(t, scene)
			defer r.Close()
			prepare := func() {
				t.Helper()
				in := ModelFrameInput{DocID: scene.DocID, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1, Times: classicTestTime{}, DerivedModels: derived}
				if err := r.PrepareModelFrame(in); err != nil {
					t.Fatal("合法对象未进入完整准备", err)
				}
			}
			prepare()
			frame := r.modelFrame
			if frame.stats.SampledInstances != 3 || len(frame.geos) != 3 || frame.stats.VisibleGeosets != 2 {
				t.Fatal("准备数量或真实源盒的视野诊断不同", frame.stats, len(frame.geos))
			}
			if tc.transparent && (len(frame.q24) != 3 || len(frame.q20) != 0) || !tc.transparent && (len(frame.q20) != 3 || len(frame.q24) != 0) {
				t.Fatal("原完整队列不含全部对象", len(frame.q20), len(frame.q24))
			}
			var crossing bool
			for _, g := range frame.geos {
				if g.object.object.World[12] == 520 {
					crossing = g.box.valid && !g.box.conservative && g.box.min[0] < 512 && g.box.max[0] > 512
				}
			}
			if !crossing {
				t.Fatal("源顶点变换后的盒没有横跨视野边界")
			}
			oldHash, oldStats := frame.hash, frame.stats
			oldQ20 := slices.Clone(frame.q20)
			oldQ24 := slices.Clone(frame.q24)
			// 直接调用末端消费者：框架内frame仍是真实Prepare结果，仅临时改变当前视图以区分冻结VP来源。
			page, err := r.acquireModelPage()
			if err != nil {
				t.Fatal(err)
			}
			view := r.view
			r.view.View[12] = 10000
			var pass rendering.ScenePassPacket
			uploads, err := r.appendNativeModels(&pass, page)
			r.view = view
			if err != nil {
				r.releaseModelPage(page)
				t.Fatal("冻结frame的末端提交失败", err)
			}
			geometry := r.scene.models[asset.Key].geosets[0].geometry
			if !geometry.Valid() {
				t.Fatal("可见GEOS未在末端登记")
			}
			submitted := r86mSubmittedWorldX(t, page, pass, uploads, geometry)
			r.releaseModelPage(page)
			if !reflect.DeepEqual(submitted, map[float32]int{0: 1, 520: 1}) {
				t.Fatal("末端未使用本帧冻结VP或错误裁剪边缘", submitted)
			}
			if frame.hash != oldHash || frame.stats != oldStats || !reflect.DeepEqual(frame.q20, oldQ20) || !reflect.DeepEqual(frame.q24, oldQ24) {
				t.Fatal("提交改变了完整队列、摘要或准备统计")
			}

			old := r13Freeze(t, r)
			oldPage := old.Lease.(*modelPageLease).page
			if got := r86mSubmittedWorldX(t, oldPage, old.Passes[0], old.Uploads, geometry); !reflect.DeepEqual(got, map[float32]int{0: 1, 520: 1}) {
				t.Fatal("实际旧packet的屏内提交不同", got)
			}
			oldPush := append([]byte(nil), old.Passes[0].Push...)
			oldRuns := append([]rendering.SceneDrawRun(nil), old.Passes[0].Runs...)
			oldUploads := make([][]byte, len(old.Uploads))
			for i, upload := range old.Uploads {
				oldUploads[i] = append([]byte(nil), upload.Source...)
			}
			view.Revision++
			view.View[12] = 10000
			view.NativeCamera.Eye[0] += 10000
			view.NativeCamera.Target[0] += 10000
			if err := r.SetView(view); err != nil {
				t.Fatal(err)
			}
			prepare()
			next := r13Freeze(t, r)
			nextPage := next.Lease.(*modelPageLease).page
			if nextPage == oldPage {
				t.Fatal("未完成的旧packet被复用页")
			}
			if got := r86mSubmittedWorldX(t, nextPage, next.Passes[0], next.Uploads, geometry); !reflect.DeepEqual(got, map[float32]int{10000: 1}) {
				t.Fatal("新相机没有提交新视野对象", got)
			}
			if frame.hash != oldHash || frame.stats != oldStats || !reflect.DeepEqual(frame.q20, oldQ20) || !reflect.DeepEqual(frame.q24, oldQ24) || !bytes.Equal(old.Passes[0].Push, oldPush) || !reflect.DeepEqual(old.Passes[0].Runs, oldRuns) {
				t.Fatal("新视角改写了旧frame或packet")
			}
			for i, upload := range old.Uploads {
				if !bytes.Equal(upload.Source, oldUploads[i]) {
					t.Fatal("新视角改写了旧packet上传", i)
				}
			}
			r30FinishFrame(r, old)
			r30FinishFrame(r, next)
		})
	}

	t.Run("实际未知盒保画", func(t *testing.T) {
		// R37有限源的Hermite轨道生成内部IEEE；源与节点结果均经真实Prepare，不手造非法盒。
		asset := R37TestCompileAsset(t, r30Wire(t, r37NodeSource(true, false), 800), 222, true, false, false)
		r, _ := r13Open(t, r30Scene(asset))
		id := ObjectID{1, 1}
		in := R37TestFrozenInput(t, r, map[ObjectID]ModelAsset{id: asset}, map[ObjectID]mdx.ClassicTime{id: {Sequence: 0, FrameMS: 500, GlobalElapsedMS: 1000}}, nil)
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal(err)
		}
		if len(r.modelFrame.geos) != 1 || !r.modelFrame.geos[0].box.valid || !r.modelFrame.geos[0].box.conservative {
			t.Fatal("真实内部IEEE没有产生未知盒")
		}
		packet := r13Freeze(t, r)
		geometry := r.scene.models[asset.Key].geosets[0].geometry
		count := 0
		for _, run := range packet.Passes[0].Runs {
			if run.Geometry == geometry {
				count++
			}
		}
		if count != 1 {
			t.Fatal("未知盒的实际模型run被删除", count)
		}
		r30FinishFrame(r, packet)
	})

	t.Run("屏外主网格不删PRE2", func(t *testing.T) {
		scene, runtime := r13Fixture(t, true)
		world := identity()
		world[12] = 10000
		scene.Objects[0].World = world
		runtime.Publish(t, 101, world, .25, 0)
		r, _ := r13Open(t, scene)
		r13Prepare(t, r, runtime)
		frame := r.modelFrame
		if len(frame.geos) != 1 || frame.stats.VisibleGeosets != 0 || len(frame.q20) != 1 || frame.pre2 == nil || frame.pre2.stats.LiveParticles == 0 || frame.pre2.stats.Draws != 1 {
			t.Fatal("真实混合源未形成屏外主网格和活动PRE2", frame.stats, frame.pre2)
		}
		cost, nextRandom := runtime.System.Cost(), r13Next(t, runtime)
		packet := r13Freeze(t, r)
		page := packet.Lease.(*modelPageLease).page
		particle := page.pre2Geometry[frame.pre2.draws[0].hash]
		geometry := r.scene.models[scene.Models[0].Key].geosets[0].geometry
		meshRuns, particleRuns := 0, 0
		// 屏外主网格从未首用，几何Ref为零；R112起PRE2 run也不带Geometry，只数有效Ref。
		for _, run := range packet.Passes[0].Runs {
			if geometry.Valid() && run.Geometry == geometry {
				meshRuns++
			}
			if particle.ref.Valid() && r112RunMatches(page, run, particle.ref, particle.first, particle.count) {
				particleRuns++
			}
		}
		if meshRuns != 0 || particleRuns != 1 || runtime.System.Cost() != cost || r13Next(t, runtime) != nextRandom {
			t.Fatal("主网格剔除影响PRE2或真实运行态", meshRuns, particleRuns)
		}
		r30FinishFrame(r, packet)
	})
}

// 真实GPU从当前冻结packet核独立事前身份，不用可视统计代替前缀或真实run。
func R26TestInspectPrefixPacket(t testing.TB, r *Renderer, p rendering.SceneFramePacket) ModelFrameStats {
	t.Helper()
	f := r.modelFrame
	if f == nil || f.stats.Queue20Collected != 10001 || f.stats.Queue24Collected != 10001 || f.stats.Queue20Accepted != 10000 || f.stats.Queue24Accepted != 10000 || f.stats.Queue20Truncated != 1 || f.stats.Queue24Truncated != 1 || f.stats.VisibleGeosets != 4 || f.visibleObjects != 4 || f.culledObjects != 19998 {
		t.Fatal("GPU独立前缀或诊断数量不符", r.Status().Models)
	}
	seen := make(map[uint32]bool, 20000)
	check := func(g *sampledGeoset, low, high uint32) {
		if g == nil || g.state.SkinMode != mdx.ClassicNoAnimationTree {
			t.Fatal("GPU夹具混入其它producer或skin分支")
		}
		id := g.object.object.ID
		if id.Generation != 1 || id.Slot < low || id.Slot > high || seen[id.Slot] {
			t.Fatal("GPU接纳身份不在独立源前缀", id)
		}
		seen[id.Slot] = true
	}
	for _, q := range f.q20 {
		check(q.geo, 1, 10000)
	}
	for _, q := range f.q24 {
		check(q.geo, 10002, 20001)
	}
	if len(seen) != 20000 || seen[10001] || seen[20002] || !seen[10000] || !seen[20001] || len(p.Passes) != 1 {
		t.Fatal("GPU前缀缺红或补蓝", len(seen), len(p.Passes))
	}
	geometry := make(map[rendering.SceneResourceRef]AssetKey)
	for _, key := range []AssetKey{{3}, {4}, {5}, {6}} {
		m := r.scene.models[key]
		if m == nil || len(m.geosets) != 1 {
			t.Fatal("GPU四个独立共享源不完整", key)
		}
		geometry[m.geosets[0].geometry] = key
	}
	counts := make(map[AssetKey]int)
	for _, run := range p.Passes[0].Runs {
		key, ok := geometry[run.Geometry]
		if !ok {
			continue
		}
		if run.IndexCount != 3 || run.FirstIndex != 0 || run.InstanceCount != 1 || run.PushBytes != 96 {
			t.Fatal("GPU普通三角真实run不完整", run)
		}
		counts[key]++
	}
	if counts[AssetKey{3}] != 1 || counts[AssetKey{5}] != 1 || counts[AssetKey{4}] != 0 || counts[AssetKey{6}] != 0 {
		t.Fatal("GPU实际run与独立红前缀不同", counts)
	}
	return f.stats
}
