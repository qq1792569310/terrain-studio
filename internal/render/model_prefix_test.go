package render

import (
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
	if counts[AssetKey{3}] != 10000 || counts[AssetKey{5}] != 10000 || counts[AssetKey{4}] != 0 || counts[AssetKey{6}] != 0 {
		t.Fatal("GPU实际run与独立红前缀不同", counts)
	}
	return f.stats
}
