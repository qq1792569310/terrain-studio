package render

import (
	"bytes"
	"errors"
	"math"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
)

type r2Resources struct {
	*fakeResources
	textures                   map[rendering.SceneResourceRef][]rendering.TextureMipRGBA
	textureCalls, bindingCalls int
	failTexture, failBinding   int
}

func newR2Resources() *r2Resources {
	return &r2Resources{fakeResources: newFakeResources(), textures: make(map[rendering.SceneResourceRef][]rendering.TextureMipRGBA)}
}

func (f *r2Resources) CreateTexture(_ string, levels []rendering.TextureMipRGBA, _ rendering.TextureSamplerOptions) (rendering.SceneResourceRef, error) {
	f.textureCalls++
	if f.failTexture != 0 && f.textureCalls == f.failTexture {
		return rendering.SceneResourceRef{}, errors.New("R2定向纹理失败")
	}
	ref := f.ref()
	for _, level := range levels {
		level.Pixels = append([]byte(nil), level.Pixels...)
		f.textures[ref] = append(f.textures[ref], level)
	}
	return ref, nil
}

func (f *r2Resources) CreateBindings(d rendering.SceneBindingsDesc) (rendering.SceneResourceRef, error) {
	f.bindingCalls++
	if f.failBinding != 0 && f.bindingCalls == f.failBinding {
		return rendering.SceneResourceRef{}, errors.New("R2定向绑定失败")
	}
	return f.fakeResources.CreateBindings(d)
}

func r2Scene(size int) InitialScene {
	s := testScene(size)
	s.Objects = nil
	s.Shade = ShadeSource{SavedPresent: true, SavedSHD: make([]byte, (size-1)*(size-1)*16), ShadowEnabled: true, BoundaryEnabled: true}
	for row := 0; row < 4; row++ {
		for i := 0; i < 256; i++ {
			s.Shade.LUT[row][i] = [4]byte{byte(i), byte(row + 20), byte(255 - i), byte(i & 224)}
		}
	}
	s.ShadowMasks = []FixedShadowMask{{Key: AssetKey{31}, Width: 3, Height: 3, AnchorX: 1, AnchorY: 1, Mask: []byte{0, 255, 0, 255, 255, 0, 0, 0, 255}}, {Key: AssetKey{32}, Width: 1, Height: 1, Mask: []byte{255}}}
	return s
}

func r2ShadowObject(id uint32, key AssetKey, x, y float32) Object {
	o := Object{ID: ObjectID{id, 1}, ShadowOnly: true, ShadowMask: key, World: identity()}
	o.World[12], o.World[14] = x, y
	return o
}

func openR2(t *testing.T, input InitialScene) (*Renderer, *r2Resources) {
	t.Helper()
	f := newR2Resources()
	r := newRenderer(f, 251)
	r.camera = f.ref()
	if err := r.SetView(testView()); err != nil {
		t.Fatal(err)
	}
	if err := r.Open(input); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	})
	return r, f
}

func r2Update(r *Renderer, before, after Object, mask ObjectChangeMask) ChangeSet {
	return ChangeSet{DocID: r.scene.docID, BaseRevision: r.scene.revision, Revision: r.scene.revision + 1, Updated: []ObjectUpdate{{Before: before, After: after, ChangeMask: mask}}, ObjectEvents: []ObjectEvent{{ObjectEventUpdate, before.ID}}}
}

func assertR2Shade(t *testing.T, r *Renderer, f *r2Resources, input InitialScene, ref *r2ShadowReference) {
	t.Helper()
	ref.smooth()
	if !bytes.Equal(r.scene.shade.runtime, ref.raw) || !bytes.Equal(r.scene.shade.combined, ref.combined) {
		for i := range ref.raw {
			if r.scene.shade.runtime[i] != ref.raw[i] || r.scene.shade.combined[i] != ref.combined[i] {
				t.Fatalf("全图独立参考首差texel=%d raw=%d/%d combined=%d/%d", i, r.scene.shade.runtime[i], ref.raw[i], r.scene.shade.combined[i], ref.combined[i])
			}
		}
	}
	for i, key := range r.scene.shade.keys {
		got := f.textures[r.scene.textures[key]][0].Pixels
		if !bytes.Equal(got, ref.pixels(input, i)) {
			t.Fatalf("局部纹理与完整独立seam/LUT参考不同 chunk=%d", i)
		}
	}
}

func TestR2ShadowBitmapDefinitionsProjectionAndOwnership(t *testing.T) {
	s := r2Scene(9)
	s.Objects = []Object{r2ShadowObject(1, AssetKey{31}, -32, 0)}
	r, f := openR2(t, s)
	reference := newR2ShadowReference(s)
	assertR2Shade(t, r, f, s, reference)
	s.ShadowMasks[0].Mask[0] = 255
	if r.scene.shade.masks[AssetKey{31}].Mask[0] != 0 {
		t.Fatal("冷mask未独立拥有")
	}
	// 原指令literal golden，包含第八次add饱和和remove下界；不能由新helper造期望。
	value := byte(0)
	for i, want := range []byte{98, 132, 166, 200, 234, 236, 238, 238} {
		value = fixedShadowValue(value, true)
		if value != want {
			t.Fatal("原561EB0重复add不符", i, value, want)
		}
	}
	for i := 0; i < 8; i++ {
		value = fixedShadowValue(value, false)
	}
	if value != 0 || fixedShadowValue(97, false) != 97 || fixedShadowValue(16, false) != 16 {
		t.Fatal("remove零界破坏SavedSHD或boundary")
	}
	for _, x := range []float32{-512.001, -512, -511.999, -32.001, -32, -31.999, 0, 1024} {
		o := r2ShadowObject(2, AssetKey{31}, x, -512.001)
		xb, yb, err := fixedShadowOrigin(r.scene.terrain, o, r.scene.shade.masks[AssetKey{31}])
		wantX := int64(math.Trunc((float64(x)+512)/32)) - 1
		wantY := int64(math.Trunc((float64(o.World[14])+512)/32)) - 1
		if err != nil || xb != wantX || yb != wantY {
			t.Fatal("f32位置向零截断/负边裁剪不同", x, xb, yb, wantX, wantY, err)
		}
	}
	for _, bad := range []FixedShadowMask{{Key: AssetKey{1}}, {Key: AssetKey{1}, Width: 1, Height: 1, Mask: []byte{128}}, {Key: AssetKey{1}, Width: 1, Height: 1, AnchorY: 1, Mask: []byte{255}}} {
		if _, err := ownShadowMasks([]FixedShadowMask{bad}); err == nil {
			t.Fatal("无效mask/anchor仍通过", bad)
		}
	}
}

func TestR2ShadowBitmapNativeSaturationEventsAndCold(t *testing.T) {
	s := r2Scene(17)
	for i := uint32(1); i <= 16; i++ {
		x := float32(0)
		if i > 8 {
			x = 128
		}
		s.Objects = append(s.Objects, r2ShadowObject(i, AssetKey{32}, x, 0))
	}
	r, f := openR2(t, s)
	reference := newR2ShadowReference(s)
	assertR2Shade(t, r, f, s, reference)
	a, b := s.Objects[0], s.Objects[8]
	aa, bb := a, b
	aa.World[12], bb.World[12] = 128, 0
	d := ChangeSet{DocID: s.DocID, BaseRevision: 1, Revision: 2, Updated: []ObjectUpdate{{a, aa, ObjectChangePosition}, {b, bb, ObjectChangePosition}}, ObjectEvents: []ObjectEvent{{ObjectEventUpdate, a.ID}, {ObjectEventUpdate, b.ID}}}
	reference.stamp(s, a, false)
	reference.stamp(s, aa, true)
	reference.stamp(s, b, false)
	reference.stamp(s, bb, true)
	if err := r.Apply(d); err != nil {
		t.Fatal(err)
	}
	assertR2Shade(t, r, f, s, reference)
	// 若被错误分组为all-remove/all-add，两处都会7；逐对象顺序让B处为6。
	if r.scene.shade.runtime[32*64+32] != 238 || r.scene.shade.runtime[32*64+36] != 236 {
		t.Fatal("多对象事件被重排或饱和被宽计数修正")
	}
	removed := bb
	if err := r.Apply(ChangeSet{DocID: s.DocID, BaseRevision: 2, Revision: 3, Remove: []ObjectID{removed.ID}, ObjectEvents: []ObjectEvent{{ObjectEventRemove, removed.ID}}}); err != nil {
		t.Fatal(err)
	}
	reference.stamp(s, removed, false)
	assertR2Shade(t, r, f, s, reference)
	if r.scene.shade.runtime[32*64+32] != 236 {
		t.Fatal("八重叠移一项热态没有保持count6")
	}
	cold := s
	cold.Objects = append([]Object(nil), s.Objects...)
	cold.Objects[0] = aa
	cold.Objects = append(cold.Objects[:8], cold.Objects[9:]...)
	coldRef := newR2ShadowReference(cold)
	coldRenderer, coldResources := openR2(t, cold)
	assertR2Shade(t, coldRenderer, coldResources, cold, coldRef)
	if coldRef.raw[32*64+32] != 238 || coldRef.raw[32*64+32] == reference.raw[32*64+32] {
		t.Fatal("独立冷端点没有区分真实饱和历史")
	}
	if err := r.Apply(ChangeSet{DocID: s.DocID, BaseRevision: 3, Revision: 4, Upsert: []Object{removed}, ObjectEvents: []ObjectEvent{{ObjectEventAdd, removed.ID}}}); err != nil {
		t.Fatal(err)
	}
	if r.scene.shade.runtime[32*64+32] != 238 {
		t.Fatal("Undo重加未走原饱和add")
	}
	zz := removed
	zz.World[13] = 123
	if err := r.Apply(r2Update(r, removed, zz, ObjectChangePosition)); err != nil || r.Status().ShadowUpdate.MaskPixels != 2 {
		t.Fatal("仅Z改变的原作者位置事件被投影相等短路", err, r.Status().ShadowUpdate)
	}
	rotated := zz
	rotated.World[0], rotated.World[2], rotated.World[8], rotated.World[10] = 0, 1, -1, 0
	if err := r.Apply(r2Update(r, zz, rotated, ObjectChangeRotation)); err != nil || r.Status().ShadowUpdate.MaskPixels != 0 {
		t.Fatal("仅rotation错误重跑固定bitmap", err, r.Status().ShadowUpdate)
	}
	scaled := rotated
	scaled.World[2] = 2
	if err := r.Apply(r2Update(r, rotated, scaled, ObjectChangeScale)); err != nil || r.Status().ShadowUpdate.MaskPixels != 0 {
		t.Fatal("仅scale错误重跑固定bitmap", err, r.Status().ShadowUpdate)
	}
}

func TestR2ShadowBitmapLocalReferenceAndSeam(t *testing.T) {
	s := r2Scene(33)
	s.Terrain.Points[16*33+16][4] = 128
	for i := range s.Shade.SavedSHD {
		if i%17 == 0 {
			s.Shade.SavedSHD[i] = 255
		}
	}
	o := r2ShadowObject(1, AssetKey{31}, -32, -32)
	s.Objects = []Object{o}
	r, f := openR2(t, s)
	reference := newR2ShadowReference(s)
	assertR2Shade(t, r, f, s, reference)
	geometry := append([]terrainChunk(nil), r.scene.chunks...)
	previous := append([]AssetKey(nil), r.scene.shade.keys...)
	after := o
	after.World[12], after.World[14] = 32, 32
	if err := r.Apply(r2Update(r, o, after, ObjectChangePosition)); err != nil {
		t.Fatal(err)
	}
	reference.stamp(s, o, false)
	reference.stamp(s, after, true)
	assertR2Shade(t, r, f, s, reference)
	stats := r.Status().ShadowUpdate
	if stats.MaskPixels > 18 || stats.TouchedCells > 8 || stats.CombinedCells > 32 || stats.TouchedChunks > 4 || stats.TextureCreated == 0 || r.Status().Stats.ChangedChunks != 0 {
		t.Fatal("单对象局部闭包或工作计数失去边界", stats)
	}
	changed := 0
	for i, chunk := range r.scene.chunks {
		if previous[i] != r.scene.shade.keys[i] {
			changed++
		}
		if chunk.shadeGeometry != geometry[i].shadeGeometry || chunk.groups[0].geometry != geometry[i].groups[0].geometry {
			t.Fatal("bitmap移动重建了receiver或地表geometry", i)
		}
	}
	if uint64(changed) > stats.TouchedChunks {
		t.Fatal("修改了声明范围外的chunk key")
	}
}

func TestR2ShadowBitmapFailureFreezeAndRetirement(t *testing.T) {
	s := r2Scene(17)
	o := r2ShadowObject(1, AssetKey{31}, -32, -32)
	s.Objects = []Object{o}
	r, f := openR2(t, s)
	frozen := r.Status()
	oldIdentity := FrameIdentity{DocID: s.DocID, Scene: frozen.Scene, Token: frozen.LastToken + 1, Revision: s.Revision, View: 1, ViewEpoch: r.target.epoch, CameraRevision: frozen.View.Revision, EnvironmentRevision: frozen.EnvironmentRevision, SimulationRevision: frozen.DesiredSimulationRevision, SampleSerial: r.lastSampleSerial + 1}
	old := testFrame(t, r)
	oldRuns := append([]rendering.SceneDrawRun(nil), old.Passes[0].Runs...)
	oldPush := append([]byte(nil), old.Passes[0].Push...)
	oldRaw, oldCombined := append([]byte(nil), r.scene.shade.runtime...), append([]byte(nil), r.scene.shade.combined...)
	oldKeys := append([]AssetKey(nil), r.scene.shade.keys...)
	next := o
	next.World[12], next.World[14] = 64, 64
	d := r2Update(r, o, next, ObjectChangePosition)
	for _, mode := range []string{"texture", "binding"} {
		t.Run(mode, func(t *testing.T) {
			if mode == "texture" {
				f.failTexture = f.textureCalls + 1
			} else {
				f.failBinding = f.bindingCalls + 1
			}
			if err := r.Apply(d); err == nil {
				t.Fatal("未命中完整候选资源失败")
			}
			if r.scene.revision != 1 || r.scene.objects[o.ID].object != o || !bytes.Equal(oldRaw, r.scene.shade.runtime) || !bytes.Equal(oldCombined, r.scene.shade.combined) || !reflect.DeepEqual(oldKeys, r.scene.shade.keys) {
				t.Fatal("失败局部发布了对象/runtime/combined/keys")
			}
			f.failTexture, f.failBinding = 0, 0
		})
	}
	if err := r.Apply(d); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(oldPush, old.Passes[0].Push) || !reflect.DeepEqual(oldRuns, old.Passes[0].Runs) {
		t.Fatal("尚未提交的旧包被Apply改写")
	}
	assertPresented := func(stage string, want FrameIdentity, applied uint64) Receipt {
		t.Helper()
		status := r.Status()
		got := status.LastPresented
		// 提交和flight沿本文件复用的完成夹具核定，不能只凭非nil判成新作者成功。
		if status.AppliedRevision != applied || got == nil || got.Identity != want || got.Submission != want.Token || got.DeviceEpoch != 77 || got.FlightCount != 3 || got.FlightSlot != uint32(want.Token%3) || got.Width != frozen.View.Width || got.Height != frozen.View.Height || got.CompletedUTC.IsZero() || got.PresentedUTC.IsZero() {
			t.Fatalf("%s完整呈现身份不符：applied=%d wantApplied=%d got=%+v wantIdentity=%+v oldPacket=%+v", stage, status.AppliedRevision, applied, got, want, old.Identity)
		}
		return *got
	}
	completeTestFrame(r, old)
	if status := r.Status(); status.LastPresented != nil || status.AppliedRevision != d.Revision {
		t.Fatalf("旧包仅完成就提前发布或改了作者版本：applied=%d wantApplied=%d receipt=%+v oldIdentity=%+v", status.AppliedRevision, d.Revision, status.LastPresented, oldIdentity)
	}
	presentTestFrame(r, old)
	// 旧包确已完成并呈现，必须保留它自己的旧身份；AppliedRevision仍为本次新作者版本。
	oldReceipt := assertPresented("旧包双门", oldIdentity, d.Revision)
	current := testFrame(t, r)
	currentIdentity := oldIdentity
	currentIdentity.Token++
	currentIdentity.SampleSerial++
	currentIdentity.Revision = d.Revision
	completeTestFrame(r, current)
	if status := r.Status(); status.LastPresented == nil || *status.LastPresented != oldReceipt || status.AppliedRevision != d.Revision {
		t.Fatalf("新包仅完成就覆写旧成功票据：applied=%d wantApplied=%d got=%+v oldReceipt=%+v newIdentity=%+v", status.AppliedRevision, d.Revision, status.LastPresented, oldReceipt, currentIdentity)
	}
	presentTestFrame(r, current)
	currentReceipt := assertPresented("新包双门", currentIdentity, d.Revision)
	completeTestFrame(r, old)
	presentTestFrame(r, old)
	if status := r.Status(); status.LastPresented == nil || *status.LastPresented != currentReceipt || status.AppliedRevision != d.Revision {
		t.Fatalf("迟到旧包回调倒退或改写成功身份：applied=%d wantApplied=%d got=%+v newReceipt=%+v oldIdentity=%+v", status.AppliedRevision, d.Revision, status.LastPresented, currentReceipt, oldIdentity)
	}
	for i := 0; i < 40; i++ {
		before, after := next, o
		if i%2 != 0 {
			before, after = o, next
		}
		if err := r.Apply(r2Update(r, before, after, ObjectChangePosition)); err != nil {
			t.Fatal(err)
		}
		packet := testFrame(t, r)
		completeTestFrame(r, packet)
		presentTestFrame(r, packet)
		if len(r.scene.textures) > 10 || len(r.target.bindings) > 10 || len(r.target.refs) > 30 {
			t.Fatal("循环移动保留了所有历史shade纹理或绑定目录", len(r.scene.textures), len(r.target.bindings), len(r.target.refs))
		}
	}
	if r.Status().ShadowUpdate.TextureRetired == 0 || len(f.retired) == 0 {
		t.Fatal("未按真实serial/lease边界退休旧资源")
	}
}

func TestR2ShadowBitmapEventsAndShadowOnlyGuards(t *testing.T) {
	s := r2Scene(9)
	o := r2ShadowObject(1, AssetKey{32}, 0, 0)
	s.Objects = []Object{o}
	r, f := openR2(t, s)
	packet := testFrame(t, r)
	if len(packet.Passes[0].Runs) != 8 || r.Status().Stats.VisibleObjects != 0 {
		t.Fatal("ShadowOnly应只贡献四chunk地表和shade，不能造空主mesh", len(packet.Passes[0].Runs))
	}
	after := o
	after.World[12] = 32
	valid := r2Update(r, o, after, ObjectChangePosition)
	for _, mode := range []string{"missing", "duplicate", "kind", "position", "definition", "unknown", "mask"} {
		t.Run(mode, func(t *testing.T) {
			d := valid
			d.Updated = append([]ObjectUpdate(nil), valid.Updated...)
			d.ObjectEvents = append([]ObjectEvent(nil), valid.ObjectEvents...)
			switch mode {
			case "missing":
				d.ObjectEvents = nil
			case "duplicate":
				d.ObjectEvents = append(d.ObjectEvents, d.ObjectEvents[0])
			case "kind":
				d.ObjectEvents[0].Kind = ObjectEventAdd
			case "position":
				d.Updated[0].ChangeMask = ObjectChangeRotation
			case "definition":
				d.Updated[0].After.ShadowMask = AssetKey{31}
			case "unknown":
				d.Updated[0].ChangeMask |= 128
			case "mask":
				d.Updated[0].After.ShadowMask = AssetKey{99}
				d.Updated[0].ChangeMask |= ObjectChangeDefinition
			}
			calls := f.textureCalls
			if err := r.Apply(d); err == nil || r.scene.revision != 1 || f.textureCalls != calls {
				t.Fatal("无效事件或资格未在资源准备前拒绝", mode, err)
			}
		})
	}
	ready := o
	ready.ShadowOnly, ready.Asset = false, AssetKey{3}
	ready.ModelSourceKey = LogicalSourceKey{3}
	// 固定影子的空外观不能代替主mesh的真实透明度与比例输入。
	ready.Appearance = classicFixtureAppearance()
	source := r.scene.modelSources[sourceID(ready)]
	if source == nil || source.gpu == nil || source.gpu.geometry.Valid() {
		t.Fatal("ShadowOnly应保留来源但不登记未画的主网格")
	}
	if err := r.Apply(r2Update(r, o, ready, ObjectChangeDefinition)); err != nil {
		t.Fatal("已载主mesh从ShadowOnly切换失败", err)
	}
	packet = testFrame(t, r)
	if len(packet.Passes[0].Runs) != 9 || r.Status().Stats.VisibleObjects != 1 {
		t.Fatal("恢复drawable未消费原真实主mesh")
	}
	mesh, ok := f.geometry[source.gpu.geometry]
	if !source.gpu.geometry.Valid() || !ok || len(mesh.vertices) != 3 || !reflect.DeepEqual(mesh.indices, []uint32{0, 2, 1}) {
		t.Fatal("恢复drawable的原GEOS上传正文或Classic索引不同")
	}
	modelRuns := 0
	for _, run := range packet.Passes[0].Runs {
		if run.Geometry == source.gpu.geometry {
			modelRuns++
			if run.FirstIndex != 0 || run.IndexCount != 3 || run.InstanceCount != 1 || run.PushBytes != 96 || !run.Bindings.Valid() || !run.Pipeline.Valid() {
				t.Fatal("恢复drawable没有消费原GEOS/材质run", run)
			}
		}
	}
	if modelRuns != 1 {
		t.Fatal("恢复drawable必须恰好一次消费原已载主mesh", modelRuns)
	}
}

func TestR2ShadowBitmapLargeMapLocalWork(t *testing.T) {
	s := r2Scene(481)
	td, err := newTerrain(s.Terrain, s.Ground, map[AssetKey]rendering.SceneResourceRef{{1}: {Slot: 1}})
	if err != nil {
		t.Fatal(err)
	}
	shade, err := newShade(td, s.Shade)
	if err != nil {
		t.Fatal(err)
	}
	shade.masks, err = ownShadowMasks(s.ShadowMasks)
	if err != nil {
		t.Fatal(err)
	}
	o := r2ShadowObject(1, AssetKey{31}, -32, -32)
	if err := shade.initializeFixed(td, []Object{o}); err != nil {
		t.Fatal(err)
	}
	next := o
	next.World[12], next.World[14] = 32, 32
	first, second := &objectGPU{object: o}, &objectGPU{object: next}
	rawAddress, combinedAddress := &shade.runtime[0], &shade.combined[0]
	p, err := shade.planFixed(td, []plannedObjectEvent{{kind: ObjectEventUpdate, before: first, after: second, mask: ObjectChangePosition}})
	if err != nil {
		t.Fatal(err)
	}
	if len(shade.runtime) != 1920*1920 || rawAddress != &shade.runtime[0] || combinedAddress != &shade.combined[0] || len(p.runtime) > 8 || len(p.combined) > 32 || len(p.chunks) > 4 || p.stats.MaskPixels != 18 || p.stats.CombinedCells > 32 {
		t.Fatal("1920²基础正文被重建或单物件局部工作失界", p.stats)
	}
	for at := range p.runtime {
		if shade.runtime[at] == p.runtime[at] {
			t.Fatal("候选提前改了live正文")
		}
	}
}

func TestR2ShadowBitmapRecoveryCheckpointAndPendingTail(t *testing.T) {
	s := r2Scene(9)
	for i := uint32(1); i <= 8; i++ {
		s.Objects = append(s.Objects, r2ShadowObject(i, AssetKey{32}, 0, 0))
	}
	base, err := NewFixedShadowState(s)
	if err != nil {
		t.Fatal(err)
	}
	modelBase, err := NewModelRecoveryState(s)
	if err != nil {
		t.Fatal(err)
	}
	rawBefore, objectsBefore := append([]byte(nil), base.Runtime...), append([]Object(nil), base.Objects...)
	latest := s
	latest.Revision, latest.Objects = 2, append([]Object(nil), s.Objects[:7]...)
	delta := ChangeSet{DocID: s.DocID, BaseRevision: 1, Revision: 2, Remove: []ObjectID{s.Objects[7].ID}, ObjectEvents: []ObjectEvent{{ObjectEventRemove, s.Objects[7].ID}}}
	latest.FixedShadowState, latest.PendingShadowChanges = &base, []ChangeSet{delta}
	latest.ModelRecovery = modelBase
	f := newR2Resources()
	r := newRenderer(f, 652)
	r.camera = f.ref()
	if err := r.SetView(testView()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	})
	// 首次GPU登记失败、没有旧renderer时，真正冷base及其后作者有序tail仍可重试。
	f.failTexture = 1
	if err := r.Open(s); err == nil || r.scene != nil {
		t.Fatal("首次Open失败夹具未命中", err)
	}
	if _, err := r.ExportFixedShadowState(); !errors.Is(err, ErrNotOpen) {
		t.Fatal("无scene应明确要求保存的冷base", err)
	}
	// 第二次在CPU恢复完成后的shade资源阶段失败，不能消耗checkpoint/tail。
	f.failTexture = f.textureCalls + len(s.Textures) + 1
	if err := r.Open(latest); err == nil || r.scene != nil {
		t.Fatal("恢复后shade登记失败夹具未命中", err)
	}
	if !bytes.Equal(base.Runtime, rawBefore) || !reflect.DeepEqual(base.Objects, objectsBefore) || latest.PendingShadowChanges[0].Remove[0] != delta.Remove[0] {
		t.Fatal("失败消耗了恢复输入")
	}
	f.failTexture = 0
	if err := r.Open(latest); err != nil {
		t.Fatal(err)
	}
	ref := newR2ShadowReference(s)
	ref.stamp(s, s.Objects[7], false)
	assertR2Shade(t, r, f, s, ref)
	if r.scene.shade.runtime[16*32+16] != 236 || r.Status().ShadowRestoreRevision != 1 || r.Status().ShadowReplayCount != 1 {
		t.Fatal("同文档恢复被冷归一或没重放已提交tail", r.Status())
	}
	cold := latest
	cold.FixedShadowState, cold.PendingShadowChanges = nil, nil
	coldState, err := NewFixedShadowState(cold)
	if err != nil || coldState.Runtime[16*32+16] != 238 {
		t.Fatal("显式新图冷端点应与热恢复区分", err)
	}
	r.setError("submit", FrameIdentity{DocID: s.DocID, Revision: 2}, 0, errors.New("定向设备失败"), true)
	accepted, err := r.ExportFixedShadowState()
	if err != nil || accepted.Revision != 2 || accepted.Runtime[16*32+16] != 236 {
		t.Fatal("真实GPU失败阻止导出有效CPU历史", err)
	}
	first := latest.Objects[0]
	moved := first
	moved.World[13] = 123
	remove := latest.Objects[1]
	target := latest
	target.Revision = 4
	target.Objects = append([]Object(nil), latest.Objects...)
	target.Objects[0] = moved
	target.Objects = append(target.Objects[:1], target.Objects[2:]...)
	target.FixedShadowState = &accepted
	target.PendingShadowChanges = []ChangeSet{
		{DocID: s.DocID, BaseRevision: 2, Revision: 3, Updated: []ObjectUpdate{{first, moved, ObjectChangePosition}}, ObjectEvents: []ObjectEvent{{ObjectEventUpdate, first.ID}}},
		{DocID: s.DocID, BaseRevision: 3, Revision: 4, Remove: []ObjectID{remove.ID}, ObjectEvents: []ObjectEvent{{ObjectEventRemove, remove.ID}}},
	}
	normalized, err := NewFixedShadowState(target)
	if err != nil || normalized.Revision != 4 || normalized.Runtime[16*32+16] != 234 {
		t.Fatal("多笔tail未按连续作者顺序重放", err)
	}
	accepted.Runtime[0] ^= 1
	accepted.Objects[0].World[12] = 99
	if r.scene.shade.runtime[0] != rawBefore[0] || r.scene.objects[first.ID].object != first {
		t.Fatal("恢复导出切片别名live正文")
	}
}

func TestR2ShadowBitmapRecoveryScopeAndBrokenTail(t *testing.T) {
	s := r2Scene(9)
	o := r2ShadowObject(1, AssetKey{32}, 0, 0)
	s.Objects = []Object{o}
	base, err := NewFixedShadowState(s)
	if err != nil {
		t.Fatal(err)
	}
	moved := o
	moved.World[12] = 32
	d := ChangeSet{DocID: s.DocID, BaseRevision: 1, Revision: 2, Updated: []ObjectUpdate{{o, moved, ObjectChangePosition}}, ObjectEvents: []ObjectEvent{{ObjectEventUpdate, o.ID}}}
	for _, mode := range []string{"doc", "domain", "definition", "saved", "integrity", "gap", "duplicate", "missing", "final", "before", "noBase", "unfinished"} {
		t.Run(mode, func(t *testing.T) {
			cp := base
			cp.Runtime = append([]byte(nil), base.Runtime...)
			cp.Objects = append([]Object(nil), base.Objects...)
			input := s
			input.Revision = 2
			input.Objects = []Object{moved}
			input.FixedShadowState = &cp
			input.PendingShadowChanges = []ChangeSet{d}
			input.PendingShadowChanges[0].Updated = append([]ObjectUpdate(nil), d.Updated...)
			switch mode {
			case "doc":
				cp.DocID = "其他文档"
				cp.Integrity = shadowStateIntegrity(cp)
			case "domain":
				cp.Center[0] += 128
				cp.Integrity = shadowStateIntegrity(cp)
			case "definition":
				cp.DefinitionHash[0] ^= 1
				cp.Integrity = shadowStateIntegrity(cp)
			case "saved":
				cp.Runtime[0] ^= 1
				cp.Integrity = shadowStateIntegrity(cp)
			case "integrity":
				cp.Runtime[16*32+16] ^= 2
			case "gap":
				input.PendingShadowChanges[0].BaseRevision = 2
			case "duplicate":
				input.PendingShadowChanges = append(input.PendingShadowChanges, d)
			case "missing":
				input.PendingShadowChanges = nil
			case "final":
				input.Objects = []Object{o}
			case "before":
				input.PendingShadowChanges[0].Updated[0].Before.World[14] = 64
			case "noBase":
				input.FixedShadowState = nil
			case "unfinished":
				input.Revision = 3
			}
			if _, err := NewFixedShadowState(input); err == nil {
				t.Fatal("无效恢复链被静默冷建", mode)
			}
		})
	}
	// 最后一个旧drawable已经被失败tail移除，恢复不得强制重新上传它的旧mesh。
	old := testScene(9)
	old.Shade = s.Shade
	old.ShadowMasks = s.ShadowMasks
	old.Objects[0].ShadowMask = AssetKey{32}
	cp, err := NewFixedShadowState(old)
	if err != nil {
		t.Fatal(err)
	}
	latest := old
	latest.Revision = 2
	latest.Models = nil
	latest.Objects = nil
	latest.FixedShadowState = &cp
	latest.PendingShadowChanges = []ChangeSet{{DocID: old.DocID, BaseRevision: 1, Revision: 2, Remove: []ObjectID{old.Objects[0].ID}, ObjectEvents: []ObjectEvent{{ObjectEventRemove, old.Objects[0].ID}}}}
	if state, err := NewFixedShadowState(latest); err != nil || len(state.Objects) != 0 || state.Runtime[16*32+16] != 0 {
		t.Fatal("历史旧mesh误进最终GPU资源资格", err)
	}
}
