package render

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

var r6AllocationFailure = errors.New("R6定向第二笔cliff候选失败")

type r6FailureResources struct {
	*fakeResources
	armed, hitCliff, failBinding, hitBinding  bool
	cliffCalls, textures, waterCalls          int
	bindingCliff, bindingWater                int
	allocated, cliffAllocated, waterAllocated []rendering.SceneResourceRef
}

func (f *r6FailureResources) CreateTexture(n string, p []rendering.TextureMipRGBA, o rendering.TextureSamplerOptions) (rendering.SceneResourceRef, error) {
	f.textures++
	return f.fakeResources.CreateTexture(n, p, o)
}
func (f *r6FailureResources) CreateGeometry(n string, v []rendering.Vertex, i []uint32) (rendering.SceneResourceRef, error) {
	cliff := strings.Contains(n, "/cliff/")
	w := strings.Contains(n, "/water/")
	if f.armed && cliff {
		f.cliffCalls++
		if f.cliffCalls == 2 && !f.failBinding {
			f.hitCliff = true
			return rendering.SceneResourceRef{}, r6AllocationFailure
		}
	}
	ref, err := f.fakeResources.CreateGeometry(n, v, i)
	if f.armed && err == nil {
		f.allocated = append(f.allocated, ref)
		if cliff {
			f.cliffAllocated = append(f.cliffAllocated, ref)
		}
		if w {
			f.waterCalls++
			f.waterAllocated = append(f.waterAllocated, ref)
		}
	}
	return ref, err
}
func (f *r6FailureResources) CreateBindings(d rendering.SceneBindingsDesc) (rendering.SceneResourceRef, error) {
	if f.armed && f.failBinding {
		f.hitBinding = true
		f.bindingCliff, f.bindingWater = len(f.cliffAllocated), len(f.waterAllocated)
		return rendering.SceneResourceRef{}, r6AllocationFailure
	}
	return f.fakeResources.CreateBindings(d)
}

func TestR6CliffJointApplyFailureAndRetry(t *testing.T) {
	for _, late := range []bool{false, true} {
		t.Run(map[bool]string{false: "第二笔真实cliff", true: "cliff与water后绑定"}[late], func(t *testing.T) {
			base := r5Scene(9, true)
			if late {
				// 独立浅段梯度：split127，Depth32/20的index81/51给RGB162/102，alpha恒255。
				base.Water.Definitions[0].DepthRGBA[0] = [4]byte{0, 0, 0, 255}
				base.Water.Definitions[0].DepthRGBA[1] = [4]byte{255, 255, 255, 255}
				r5RefreshSource(base.Water)
			}
			base.Terrain.GroundTiles = append(base.Terrain.GroundTiles, 123)
			base.Ground = append(base.Ground, GroundTexture{TileID: 123, Texture: AssetKey{119}, Columns: 4})
			base.Textures = append(base.Textures, TextureAsset{Key: AssetKey{119}, Sampling: SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{90, 80, 70, 255}}}})
			s := r6CompileFixture(t, base, r6FixtureOptions{size: 9, layers: 2})
			f := &r6FailureResources{fakeResources: newFakeResources()}
			r := newRenderer(f, 741)
			r.camera = f.ref()
			if err := r.SetView(testView()); err != nil {
				t.Fatal(err)
			}
			if err := r.Open(s); err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			packet := r6Packet(t, r)
			defer packet.Lease.Release()
			oldState, oldFrame := r.scene.terrain.state, r.modelFrame
			oldWater := r.scene.water.chunks[0]
			waterColors := func(ref rendering.SceneResourceRef, want byte) fakeGeometry {
				t.Helper()
				g, ok := f.geometry[ref]
				if !ok || len(g.vertices) <= 12 {
					t.Fatal("真实水几何上传正文缺失", ref)
				}
				// q3是row0的cell2 BR与cell3 BL，不能用产品深度表生成期望。
				for _, index := range []int{9, 12} {
					for channel := 0; channel < 4; channel++ {
						value := want
						if channel == 3 {
							value = 255
						}
						if g.vertices[index].Color[channel] != float32(value)/255 {
							t.Fatal("实际水顶点色不同于独立162→102浅段预期", index, channel, g.vertices[index].Color, want)
						}
					}
				}
				return g
			}
			var oldWaterMesh fakeGeometry
			if late {
				oldWaterMesh = waterColors(oldWater.geometry[0].ref, 162)
			}
			oldStatus := r.Status()
			oldPhase := append([]WaterPhaseState(nil), r.scene.water.lastPhase...)
			raw := append([][7]byte(nil), r.scene.terrain.source.Points...)
			oldRefs := r.scene.cliffs.chunks[0]
			d := r6Delta(r, 3, 48)
			if late {
				before := r.scene.terrain.source.Points[0]
				after := before
				// 仅改material低nibble，原wet/保留高位必须保真。
				after[4] = before[4]&0xf0 | 1
				d.Terrain = append(d.Terrain, TerrainPointChange{Index: 0, Before: before, After: after})
				d.TerrainChanges |= TerrainChangeGroundMaterial
			}
			f.armed = true
			f.failBinding = late
			if err := r.Apply(d); !errors.Is(err, r6AllocationFailure) {
				t.Fatal("精确定向失败未命中", err)
			}
			if !late && (!f.hitCliff || len(f.cliffAllocated) != 1) || late && (!f.hitBinding || f.bindingCliff == 0 || f.bindingWater == 0 || len(f.cliffAllocated) == 0 || len(f.waterAllocated) == 0) {
				t.Fatal("失败前没有真实私有cliff/water分配或未命中后绑定", f.hitCliff, f.hitBinding, len(f.cliffAllocated), len(f.waterAllocated), f.bindingCliff, f.bindingWater)
			}
			if late {
				candidate := waterColors(f.waterAllocated[0], 102)
				if len(candidate.vertices) != len(oldWaterMesh.vertices) || !reflect.DeepEqual(candidate.indices, oldWaterMesh.indices) {
					t.Fatal("深度变色不应改变原水quad或index")
				}
				for i, v := range candidate.vertices {
					before := oldWaterMesh.vertices[i]
					if v.Position != before.Position || v.Normal != before.Normal || v.UV0 != before.UV0 || i != 9 && i != 12 && v.Color != before.Color {
						t.Fatal("晚绑定水候选改变了独立深度颜色之外的正文", i)
					}
				}
			}
			if r.scene.revision != 1 || r.scene.terrain.state != oldState || r.modelFrame != oldFrame || r.scene.water.chunks[0] != oldWater || r.scene.cliffs.chunks[0] != oldRefs || !reflect.DeepEqual(raw, r.scene.terrain.source.Points) || !reflect.DeepEqual(oldPhase, r.scene.water.lastPhase) || r.Status().ReadySampleSerial != oldStatus.ReadySampleSerial || r.Status().Stats != oldStatus.Stats || r.Status().CliffUpdate != oldStatus.CliffUpdate {
				t.Fatal("失败污染旧revision/7B/state/ref/phase/ready/stats")
			}
			for _, ref := range f.allocated {
				if _, ok := f.retired[ref]; !ok {
					t.Fatal("失败候选未退休", ref)
				}
			}
			f.armed = false
			if err := r.Apply(d); err != nil {
				t.Fatal("同delta重试失败", err)
			}
			if r.scene.revision != 2 || r.scene.terrain.source.Points[3] != d.Terrain[0].After {
				t.Fatal("重试没有完整接纳")
			}
			if late {
				nextWater := r.scene.water.chunks[0]
				if nextWater == oldWater || nextWater.geometry[0].ref == oldWater.geometry[0].ref {
					t.Fatal("同delta重试未接纳真实深度变色水候选")
				}
				waterColors(nextWater.geometry[0].ref, 102)
			}
		})
	}
}

func TestR6CliffOldPacketsFlightsAndRecovery(t *testing.T) {
	s := r6Scene(t, r6FixtureOptions{layers: 2, debug: true})
	s.Shade.ShadowEnabled = true
	r, f := r6Open(t, s)
	shadow, err := NewFixedShadowState(s)
	if err != nil {
		t.Fatal(err)
	}
	model, err := NewModelRecoveryState(s)
	if err != nil {
		t.Fatal(err)
	}
	base, err := NewCliffRecoveryState(s)
	if err != nil {
		t.Fatal(err)
	}
	old := r6Packet(t, r)
	push := append([]byte(nil), old.Passes[0].Push...)
	uniform := append([]byte(nil), old.Uploads[1].Source...)
	d := r6Delta(r, 3, 48)
	if err := r.Apply(d); err != nil {
		t.Fatal(err)
	}
	second := r6Packet(t, r)
	third := r6Packet(t, r)
	if len(r.modelPages) < 3 || r.modelPages[0].uniform == r.modelPages[1].uniform || !bytes.Equal(push, old.Passes[0].Push) || !bytes.Equal(uniform, old.Uploads[1].Source) {
		t.Fatal("三CPU租页或旧push/uniform不独立")
	}
	// 此处只验证CPU packet持有关系，实际flight在唯一GPU主。
	old.Lease.Release()
	second.Lease.Release()
	third.Lease.Release()
	current := r.TerrainState()
	checkpoint, err := r.ExportCliffRecoveryState()
	if err != nil || checkpoint.Info().StateKey != AssetKey(current.Info().Key) {
		t.Fatal("热checkpoint不是已接纳state", err)
	}
	fresh := s
	fresh.Revision = 2
	fresh.Terrain.Points = append([][7]byte(nil), r.scene.terrain.source.Points...)
	fresh.FixedShadowState = &shadow
	fresh.ModelRecovery = model
	fresh.CliffRecovery = base
	fresh.PendingShadowChanges = []ChangeSet{d}
	fresh.PendingCliffChanges = []ChangeSet{d}
	recovered, _ := r6Open(t, fresh)
	if recovered.TerrainState().Info().Key != current.Info().Key || recovered.TerrainState().Info().DerivedKey != current.Info().DerivedKey || recovered.Status().CliffUpdate.ReplayCount != 1 {
		t.Fatal("同Doc恢复用冷seam替代hot历史")
	}
	packet := r6Packet(t, recovered)
	defer packet.Lease.Release()
	if recovered.modelFrame.cliff.hash != r.modelFrame.cliff.hash {
		t.Fatal("同版恢复完整cliff消费hash不同")
	}
	bad := fresh
	bad.PendingCliffChanges = []ChangeSet{d}
	bad.PendingCliffChanges[0].Terrain = append([]TerrainPointChange(nil), d.Terrain...)
	bad.PendingCliffChanges[0].Terrain[0].Before[0] ^= 1
	ff := newFakeResources()
	rr := newRenderer(ff, 743)
	if err := rr.SetView(testView()); err != nil {
		t.Fatal(err)
	}
	if err := rr.Open(bad); err == nil || rr.scene != nil {
		t.Fatal("损坏tail被部分接纳", err)
	}
	_ = rr.Close()
	wrong := *s.Cliffs
	wrong.Ground, err = water.CompileGround(water.GroundRules{MaxHeight: 512})
	if err != nil {
		t.Fatal(err)
	}
	bad = fresh
	bad.Cliffs = &wrong
	if _, _, _, err := prepareTerrainState(bad); err == nil {
		t.Fatal("无WaterSource的错误ground规则恢复被接纳")
	}
	if len(f.retired) == 0 || base.state.Info().GroundStamp.Revision != 1 || base.state.Info().LayoutKey != (cliff.Key)(base.Info().LayoutKey) {
		t.Fatal("checkpoint所有权或退休路径缺失")
	}
}
