package render

import (
	"bytes"
	"encoding/binary"
	"errors"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
)

var r8RenderPoint = [7]byte{0, 32, 86, 37, 0, 77, 2}

// 本文件只核B完整净证的消费；DCT/RNG/作者访问序由A独立合同及真实GPU作者入口覆盖。
func r8RenderScene(t *testing.T, size int) InitialScene {
	t.Helper()
	s := testScene(size)
	s.DocID = "R8作者完整7B稀疏发布"
	s.ModelState.DocID = s.DocID
	s.Models, s.Objects = nil, nil
	s.Terrain.Center = [2]float32{}
	s.Terrain.GroundTiles = []uint32{binary.LittleEndian.Uint32([]byte("T000")), binary.LittleEndian.Uint32([]byte("T111"))}
	for i := range s.Terrain.Points {
		s.Terrain.Points[i] = r8RenderPoint
	}
	// 大图保留真实远端荒芜Ref，防止用零句柄相同冒充远块复用。
	if size > 9 {
		s.Terrain.Points[(size-3)*size+size-3][4] = 0x20
	}
	s.Ground = []GroundTexture{{TileID: s.Terrain.GroundTiles[0], Texture: AssetKey{1}, Columns: 4}, {TileID: s.Terrain.GroundTiles[1], Texture: AssetKey{208}, Columns: 4}}
	s.Textures = []TextureAsset{
		{Key: AssetKey{1}, Sampling: SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{20, 40, 80, 255}}}},
		{Key: AssetKey{208}, Sampling: SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{40, 120, 80, 255}}}},
	}
	return r7Attach(t, s, r7Texture(14, [4]byte{255, 0, 0, 128}), BlightOrdinary, false)
}

func r8RenderSet(r *Renderer, x, y int) ChangeSet {
	w := int(r.scene.terrain.source.Width)
	var points []TerrainPointChange
	// A V01的两个净点按统一坐标平移；没有在B重写随机或选底。
	for _, q := range []struct{ x, y, b4 int }{{x + 2, y - 1, 1}, {x, y, 0x21}} {
		at := uint32(q.y*w + q.x)
		before := r.scene.terrain.source.Points[at]
		after := before
		after[4] = byte(q.b4)
		points = append(points, TerrainPointChange{Index: at, Before: before, After: after})
	}
	return r7Material(r, points)
}

func r8RenderReverse(d ChangeSet, base uint64) ChangeSet {
	d.BaseRevision, d.Revision = base, base+1
	d.Terrain = append([]TerrainPointChange(nil), d.Terrain...)
	for i := range d.Terrain {
		d.Terrain[i].Before, d.Terrain[i].After = d.Terrain[i].After, d.Terrain[i].Before
	}
	return d
}

func r8RenderWant(t *testing.T, r *Renderer, before [][7]byte, d ChangeSet) {
	t.Helper()
	want := append([][7]byte(nil), before...)
	for _, p := range d.Terrain {
		if want[p.Index] != p.Before {
			t.Fatal("独立期望的完整旧7B不同", p.Index)
		}
		want[p.Index] = p.After
	}
	if !reflect.DeepEqual(want, r.scene.terrain.source.Points) {
		t.Fatal("未完整发布作者点或污染未列7B")
	}
	if r.scene.revision != d.Revision || r.TerrainState().Info().GroundStamp.Revision != d.Revision {
		t.Fatal("作者净证未进入同笔Surface版本")
	}
}

type r8RenderCheckpoints struct {
	shadow FixedShadowState
	model  *ModelRecoveryState
	cliff  *CliffRecoveryState
}

func r8RenderExport(t *testing.T, r *Renderer) r8RenderCheckpoints {
	t.Helper()
	shadow, err := r.ExportFixedShadowState()
	if err != nil {
		t.Fatal(err)
	}
	model, err := r.ExportModelState()
	if err != nil {
		t.Fatal(err)
	}
	cp, err := r.ExportCliffRecoveryState()
	if err != nil {
		t.Fatal(err)
	}
	if shadow.Revision != model.Info().Revision || shadow.Revision != cp.Info().Revision || shadow.DocID != cp.Info().DocID || shadow.DocID != model.Info().DocID {
		t.Fatal("三checkpoint不是同一个实际base")
	}
	return r8RenderCheckpoints{shadow, model, cp}
}

func r8RenderRecoveryInput(initial InitialScene, r *Renderer, cp r8RenderCheckpoints, tail []ChangeSet) InitialScene {
	fresh := initial
	fresh.Revision = r.scene.revision
	fresh.Terrain.Points = append([][7]byte(nil), r.scene.terrain.source.Points...)
	fresh.Environment = r.scene.environment
	fresh.FixedShadowState, fresh.ModelRecovery, fresh.CliffRecovery = &cp.shadow, cp.model, cp.cliff
	fresh.PendingShadowChanges = append([]ChangeSet(nil), tail...)
	fresh.PendingCliffChanges = fresh.PendingShadowChanges
	return fresh
}

func TestR8BlightAuthorDeltaLocalPublication(t *testing.T) {
	t.Run("中心与随机邻点完整发布", func(t *testing.T) {
		s := r8RenderScene(t, 17)
		r, f := r6Open(t, s)
		old := append([][7]byte(nil), r.scene.terrain.source.Points...)
		refs := append([]*blightChunkGPU(nil), r.scene.blight.chunks...)
		far := len(refs) - 1
		if !refs[far].geometry.Valid() {
			t.Fatal("独立远块必须有真实荒芜几何")
		}
		d := r8RenderSet(r, 3, 3)
		if actualTerrainKind(d.Terrain) != TerrainChangeGroundMaterial {
			t.Fatal("完整B4净证误作高度")
		}
		if err := r.Apply(d); err != nil {
			t.Fatal(err)
		}
		r8RenderWant(t, r, old, d)
		if r.scene.blight.source.State.Cost().QuadCount != 8 || r.scene.blight.chunks[far] != refs[far] || r.Status().BlightUpdate.GeometryCreated == 0 {
			t.Fatal("中心四cell/远块复用/实际新Ref不符", r.Status().BlightUpdate)
		}
		for i, c := range r.scene.blight.chunks {
			if c != refs[i] && c.geometry.Valid() {
				r7CheckUpload(t, r, f, i)
			}
		}
		// 不在中心四cell中的low4邻点只更新ordinary，不能伪造新blight draw。
		prior := append([]*blightChunkGPU(nil), r.scene.blight.chunks...)
		at := uint32(2*17 + 6)
		p := r.scene.terrain.source.Points[at]
		q := p
		q[4] = 1
		if err := r.Apply(r7Material(r, []TerrainPointChange{{Index: at, Before: p, After: q}})); err != nil {
			t.Fatal(err)
		}
		for i, c := range r.scene.blight.chunks {
			if c != prior[i] {
				t.Fatal("只有普通底纹变化却替换blight Ref", i)
			}
		}
		if r.Status().BlightUpdate.GeometryCreated != 0 || r.Status().BlightUpdate.ExportBytes != 0 {
			t.Fatal("邻点raw变化冒blight draw变化")
		}
	})
	t.Run("纯flag及关闭显示仍接纳", func(t *testing.T) {
		r, _ := r6Open(t, r8RenderScene(t, 7))
		e := r.scene.environment
		e.Revision++
		e.ShowBlight = false
		if err := r.SetEnvironment(e); err != nil {
			t.Fatal(err)
		}
		at := uint32(3*7 + 3)
		p := r.scene.terrain.source.Points[at]
		q := p
		q[4] = 0x20
		d := r7Material(r, []TerrainPointChange{{Index: at, Before: p, After: q}})
		if actualTerrainKind(d.Terrain) != TerrainChangeGroundMaterial {
			t.Fatal("纯0x20没有既有材质分类")
		}
		if err := r.Apply(d); err != nil {
			t.Fatal(err)
		}
		off := r6Packet(t, r)
		off.Lease.Release()
		if r.modelFrame.blight.stats.Draws != 0 || r.scene.blight.source.State.Cost().QuadCount != 4 || r.modelFrame.blight.hash == (AssetKey{}) {
			t.Fatal("显示关闭阻止作者或丢规范空draw身份")
		}
		e.Revision++
		e.ShowBlight = true
		if err := r.SetEnvironment(e); err != nil {
			t.Fatal(err)
		}
		on := r6Packet(t, r)
		defer on.Lease.Release()
		if r.modelFrame.blight.stats.Quads != 4 || r.modelFrame.blight.stats.Draws == 0 {
			t.Fatal("显示打开没有消费已接纳作者态")
		}
	})
	t.Run("361净点不按诊断256截尾", func(t *testing.T) {
		s := r8RenderScene(t, 33)
		r, _ := r6Open(t, s)
		cp := r8RenderExport(t, r)
		old := append([][7]byte(nil), r.scene.terrain.source.Points...)
		var points []TerrainPointChange
		// size8方刷的15×15中心和外2格邻域；独立字面全100结果是19×19。
		for y := 5; y <= 23; y++ {
			for x := 5; x <= 23; x++ {
				at := uint32(y*33 + x)
				before := old[at]
				after := before
				after[4] = 1
				if x >= 7 && x <= 21 && y >= 7 && y <= 21 {
					after[4] |= 0x20
				}
				points = append(points, TerrainPointChange{Index: at, Before: before, After: after})
			}
		}
		if len(points) != 361 {
			t.Fatal("事前最大候选形状错误")
		}
		d := r7Material(r, points)
		if err := r.Apply(d); err != nil {
			t.Fatal(err)
		}
		r8RenderWant(t, r, old, d)
		fresh := r8RenderRecoveryInput(s, r, cp, []ChangeSet{d})
		restored, _ := r6Open(t, fresh)
		if !reflect.DeepEqual(restored.scene.terrain.source.Points, r.scene.terrain.source.Points) || restored.TerrainState().Info() != r.TerrainState().Info() || restored.Status().CliffUpdate.RestoreRevision != 1 || restored.Status().CliffUpdate.ReplayCount != 1 {
			t.Fatal("完整361点tail被诊断边界截断或回冷")
		}
	})
}

func TestR8BlightAuthorDeltaFailureAndRetry(t *testing.T) {
	for _, late := range []bool{false, true} {
		t.Run(map[bool]string{false: "跨块第二blight候选", true: "完整候选后绑定失败"}[late], func(t *testing.T) {
			s := r8RenderScene(t, 17)
			f := &r7FailureResources{fakeResources: newFakeResources()}
			r := newRenderer(f, 809)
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
			push := append([]byte(nil), packet.Passes[0].Push...)
			uniform := append([]byte(nil), packet.Uploads[0].Source...)
			oldFrame, oldSurface, oldBlight := r.modelFrame, r.scene.terrain.state, r.scene.blight.source.State
			oldRaw := append([][7]byte(nil), r.scene.terrain.source.Points...)
			oldChunks := append([]*blightChunkGPU(nil), r.scene.blight.chunks...)
			status := r.Status()
			d := r8RenderSet(r, 4, 4)
			f.armed, f.late = true, late
			if err := r.Apply(d); !errors.Is(err, r7InjectedFailure) || !f.hit || len(f.blightAllocated) == 0 {
				t.Fatal("必须在实际ordinary及blight私有分配后命中", err, f.blightCalls)
			}
			if len(f.allocated) <= len(f.blightAllocated) || r.modelFrame != oldFrame || r.scene.terrain.state != oldSurface || r.scene.blight.source.State != oldBlight || !reflect.DeepEqual(oldRaw, r.scene.terrain.source.Points) || r.scene.revision != 1 || r.Status().Stats != status.Stats || r.Status().ReadySampleSerial != status.ReadySampleSerial || r.Status().BlightUpdate != status.BlightUpdate {
				t.Fatal("失败部分发布或缺ordinary真实候选")
			}
			for _, ref := range f.allocated {
				if _, ok := f.retired[ref]; !ok {
					t.Fatal("失败私有Ref未完整退休", ref)
				}
			}
			for i, c := range r.scene.blight.chunks {
				if c != oldChunks[i] {
					t.Fatal("失败替换了原blight块", i)
				}
			}
			if !bytes.Equal(push, packet.Passes[0].Push) || !bytes.Equal(uniform, packet.Uploads[0].Source) {
				t.Fatal("失败改写旧包借用正文")
			}
			f.armed = false
			if err := r.Apply(d); err != nil {
				t.Fatal("同一已提交作者delta完整重试失败", err)
			}
			r8RenderWant(t, r, oldRaw, d)
			if r.Status().BlightUpdate.GeometryCreated != 4 || r.Status().LastError != nil || !bytes.Equal(uniform, packet.Uploads[0].Source) {
				t.Fatal("重试没有只发布四个中心关联块或污染旧包", r.Status().BlightUpdate)
			}
			// B不持Process，渲染失败和重试只能消费相同完整delta，不能重算作者/RNG。
		})
	}
}

func TestR8BlightAuthorDeltaHotCheckpointAndHistory(t *testing.T) {
	s := r8RenderScene(t, 7)
	r, _ := r6Open(t, s)
	initial := append([][7]byte(nil), r.scene.terrain.source.Points...)
	set := r8RenderSet(r, 3, 3)
	if err := r.Apply(set); err != nil {
		t.Fatal(err)
	}
	setRaw := append([][7]byte(nil), r.scene.terrain.source.Points...)
	at := uint32(3*7 + 3)
	p := r.scene.terrain.source.Points[at]
	q := p
	q[4] &^= 0x20
	clear := r7Material(r, []TerrainPointChange{{Index: at, Before: p, After: q}})
	if err := r.Apply(clear); err != nil {
		t.Fatal(err)
	}
	if r.scene.terrain.source.Points[at][4] != 1 || r.scene.terrain.source.Points[2*7+5][4] != 1 || r.scene.blight.source.State.Cost().QuadCount != 0 {
		t.Fatal("清除错误还原底纹/邻点或未移除draw")
	}
	basePacket := r6Packet(t, r)
	basePacket.Lease.Release()
	cp := r8RenderExport(t, r)
	baseCliff, baseModel, baseShadow := cp.cliff.Info(), cp.model.Info(), cp.shadow.Integrity
	if baseCliff.Revision != 3 {
		t.Fatal("必须保存真实rev3而非最终态CP")
	}
	tail := []ChangeSet{r8RenderReverse(clear, 3), r8RenderReverse(set, 4)}
	redoSet, redoClear := set, clear
	redoSet.BaseRevision, redoSet.Revision = 5, 6
	redoClear.BaseRevision, redoClear.Revision = 6, 7
	tail = append(tail, redoSet, redoClear)
	for i, d := range tail {
		if err := r.Apply(d); err != nil {
			t.Fatal("完整history delta不能接纳", i, err)
		}
		want := setRaw
		if i == 1 {
			want = initial
		} else if i == 3 {
			want = append([][7]byte(nil), setRaw...)
			want[at][4] &^= 0x20
		}
		if !reflect.DeepEqual(want, r.scene.terrain.source.Points) {
			t.Fatal("历史没有完整恢复中心和随机邻点7B", i)
		}
	}
	finalPacket := r6Packet(t, r)
	defer finalPacket.Lease.Release()
	wantHash := r.modelFrame.blight.hash
	if wantHash == (AssetKey{}) || r.modelFrame.blight.stats.Draws != 0 {
		t.Fatal("最终prepared空draw没有规范hash")
	}
	fresh := r8RenderRecoveryInput(s, r, cp, tail)
	for _, missing := range []bool{false, true} {
		bad := fresh
		bad.PendingCliffChanges, bad.PendingShadowChanges = nil, nil
		if missing {
			bad.PendingCliffChanges = tail[3:]
			bad.PendingShadowChanges = bad.PendingCliffChanges
		}
		f := newFakeResources()
		rejected := newRenderer(f, 811)
		rejected.camera = f.ref()
		if err := rejected.SetView(testView()); err != nil {
			t.Fatal(err)
		}
		err := rejected.Open(bad)
		if !errors.Is(err, ErrConflict) || rejected.scene != nil {
			t.Fatal("相同raw终态掩盖了缺失/仅末尾tail", missing, err)
		}
		_ = rejected.Close()
	}
	restored, _ := r6Open(t, fresh)
	st := restored.Status()
	if st.AppliedRevision != 7 || st.CliffUpdate.RestoreRevision != 3 || st.CliffUpdate.ReplayCount != 4 || st.ShadowRestoreRevision != 3 || st.ShadowReplayCount != 4 || st.LastError != nil {
		t.Fatal("实际恢复来源与逻辑四笔数不符", st.CliffUpdate, st.ShadowRestoreRevision, st.ShadowReplayCount)
	}
	info := restored.TerrainState().Info()
	if info != r.TerrainState().Info() || info.GroundStamp.Revision != 7 || AssetKey(info.Key) == baseCliff.StateKey || !reflect.DeepEqual(restored.scene.terrain.source.Points, r.scene.terrain.source.Points) {
		t.Fatal("raw同值却省掉四尾/版本或改为冷态")
	}
	model, err := restored.ExportModelState()
	if err != nil || model.Info().LastSampleSerial != baseModel.LastSampleSerial {
		t.Fatal("恢复没有保留模型样本基底", err)
	}
	present := r6Packet(t, restored)
	defer present.Lease.Release()
	result := r8RenderExport(t, restored)
	if result.cliff.Info().Revision != 7 || result.model.Info().Revision != 7 || result.shadow.Revision != 7 || result.cliff.Info().StateKey != AssetKey(info.Key) || restored.modelFrame.blight.hash != wantHash {
		t.Fatal("恢复CP结果或冻结空draw不同")
	}
	if cp.cliff.Info() != baseCliff || cp.model.Info() != baseModel || cp.shadow.Integrity != baseShadow {
		t.Fatal("恢复污染原rev3三个CP")
	}
}
