package app

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/water"
)

const r13EffectMDL = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,2000}, } }
Textures 1 { Bitmap { Image "native.blp", } }
ParticleEmitter2 "Emitter" { ObjectId 0, static Speed 0, static Variation 0, static Latitude 0,
static Gravity 0, LifeSpan 2, static EmissionRate 8, static Width 1, static Length 1,
Blend, Rows 1, Columns 1, Head, Time 0.5,
SegmentColor { Color {1,1,1}, Color {1,1,1}, Color {1,1,1}, }
Alpha {255,128,0}, ParticleScaling {1,1,1},
LifeSpanUVAnim {0,0,1}, DecayUVAnim {0,0,1}, TailUVAnim {0,0,1}, TailDecayUVAnim {0,0,1},
TextureID 0, PriorityPlane 0, ReplaceableId 0, }
PivotPoints 1 { {0,0,0}, }`

func r13EffectAsset(t *testing.T, geometry bool) (render.ModelAsset, render.TextureAsset) {
	t.Helper()
	texture := render.TextureAsset{Key: sha256.Sum256([]byte("R13-pixel")), Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{255, 255, 255, 255}}}, Sampling: render.SamplingExistingModel, ModelSampler: true, NativeSamplerFlags: 2}
	model := render.ModelAsset{Key: sha256.Sum256([]byte("R13-model")), SourceKey: sha256.Sum256([]byte("R13-model-logical")), RuntimeSourceKey: sha256.Sum256([]byte("R13-model-actual"))}
	if geometry {
		model.Definition = r3TestDefinition()
		model.Textures = []render.ModelTextureBinding{{TextureID: 0, Texture: texture.Key, SourceKey: sha256.Sum256([]byte("R13-texture-source")), NativeSamplerFlags: 2}}
	} else {
		definition, err := mdx.CompilePRE2([]byte(r13EffectMDL), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		model.PRE2 = definition
		model.PRE2Textures = []render.PRE2TextureBinding{{SourceOrdinal: 0, Binding: render.ModelTextureBinding{TextureID: 0, Texture: texture.Key, SourceKey: sha256.Sum256([]byte("R13-emitter-texture-source")), NativeSamplerFlags: 2}}}
	}
	return model, texture
}

// 受信测试槽只用于宿主生命周期；冷来源和信用由真实sceneimport生产者验证。
func r32ReadyShoreFamily(model render.ModelAsset) sceneimport.ShoreFamily {
	return sceneimport.ShoreFamily{
		DeclaredCount: 1,
		CountKnown:    true,
		Fact:          sceneimport.PreparationFact{State: "complete"},
		Slots:         []sceneimport.ShoreSlot{{Ordinal: 0, State: sceneimport.ShoreSlotReady, Requested: "fixture.mdl", Selected: "fixture.mdl", Format: mdx.ClassicTextMDL, Source: sceneimport.ResourceSource{Path: "fixture.mdl", Source: "fixture"}, Asset: model}},
	}
}

func r13EffectPrepared(t *testing.T, docID string, shore, geometry bool) *sceneimport.Prepared {
	t.Helper()
	model, texture := r13EffectAsset(t, geometry)
	p := &sceneimport.Prepared{Scene: render.InitialScene{DocID: docID, Revision: 1, Terrain: render.TerrainSource{Width: 9, Height: 9, Center: [2]float32{-512, -512}, Points: make([][7]byte, 81)}, Models: []render.ModelAsset{model}, Textures: []render.TextureAsset{texture}}}
	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			point := [7]byte{128, 31, 0, 32, 0, 7, 2}
			if shore && x >= 2 && x <= 6 && y >= 2 && y <= 6 {
				point[4] = 0x40
			}
			p.Scene.Terrain.Points[y*9+x] = point
		}
	}
	if shore {
		ground, err := water.CompileGround(water.GroundRules{MaxHeight: 1024})
		if err != nil {
			t.Fatal(err)
		}
		p.Shore = &sceneimport.PreparedShore{Key: sha256.Sum256([]byte("R13-shore-source")), Ground: ground, Rules: water.ShoreRules{Enabled: true, CliffShore: true, RollingShore: true, TypeCreated: true, WavesDepth: 16, CenterX: -512, CenterY: -512}}
		for n := range p.Shore.Families {
			p.Shore.Families[n] = r32ReadyShoreFamily(model)
		}
		p.Scene.Water = &render.WaterSource{}
	} else {
		p.Scene.Objects = []render.Object{{ID: render.ObjectID{Slot: 0, Generation: 1}, Asset: model.Key, ModelSourceKey: model.SourceKey, World: [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}}}
	}
	return p
}
func r13EffectClock(t *testing.T, p *sceneimport.Prepared) *playbackClock {
	t.Helper()
	clock, err := newPlaybackClock(p.Scene)
	if err != nil {
		t.Fatal(err)
	}
	if p.Scene.Water != nil {
		clock.water = &waterClock{states: []render.WaterPhaseState{{}}, first: true}
	}
	return clock
}
func r13EffectView(t *testing.T) render.ViewState {
	t.Helper()
	view, err := (Camera{Revision: 1, Eye: [3]float64{0, -1200, 1000}, Target: [3]float64{}, FOV: 48 * math.Pi / 180, Near: 1, Far: 5000}).View(320, 240)
	if err != nil {
		t.Fatal(err)
	}
	return view
}

func TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort(t *testing.T) {
	ctx := context.Background()
	process := r8AppProcess(t)
	owner, err := NewProcessRuntime(process)
	if err != nil {
		t.Fatal(err)
	}
	if other, e := NewProcessRuntime(process); e != nil || other != owner {
		t.Fatal("同Process另建aux owner", e)
	}
	first := r13EffectPrepared(t, "first", false, false)
	before := r8AppPeek(t, process)
	stop := errors.New("拒绝私有候选")
	if _, err = owner.installEffects(ctx, first, nil, func(*effectDocument, func()) error { return stop }); !errors.Is(err, stop) || r8AppPeek(t, process) != before || len(owner.prototypes) != 0 || owner.system.Cost().EmitterCount != 0 {
		t.Fatal("未发布候选推进CRT/系统", err)
	}
	doc1, err := owner.installEffects(ctx, first, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	second := r13EffectPrepared(t, "second", false, false)
	second.Scene.Models[0].Key[0] ^= 1
	second.Scene.Models[0].SourceKey[0] ^= 2
	second.Scene.Objects[0].Asset, second.Scene.Objects[0].ModelSourceKey = second.Scene.Models[0].Key, second.Scene.Models[0].SourceKey
	doc2, err := owner.installEffects(ctx, second, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if owner.system.Cost().PrototypeCount != 1 || owner.system.Cost().ModelCount != 2 || doc1.objects[render.ObjectID{Generation: 1}].key.ModelInstanceID == doc2.objects[render.ObjectID{Generation: 1}].key.ModelInstanceID {
		t.Fatal("纹理逻辑身份拆了原型或混了实例")
	}
	state := uint32(1)
	for range 6 {
		state = state*214013 + 2531011
	}
	state = state*214013 + 2531011
	if got := r8AppPeek(t, process); got != (state>>16)&0x7fff {
		t.Fatal("首proto两词/各clone两词未共享真实CRT", got, state)
	}
	bad := r13EffectPrepared(t, "bad-source", false, false)
	different, e := mdx.CompilePRE2([]byte(strings.Replace(r13EffectMDL, "LifeSpan 2", "LifeSpan 1", 1)), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if e != nil {
		t.Fatal(e)
	}
	bad.Scene.Models[0].PRE2 = different
	word := r8AppPeek(t, process)
	if _, e = owner.installEffects(ctx, bad, nil, nil); e == nil || r8AppPeek(t, process) != word || owner.system.Cost().ModelCount != 2 {
		t.Fatal("同RuntimeSource不同定义未拒绝/改CRT", e)
	}
	if err = owner.retireEffects(ctx, doc1); err != nil || owner.system.Cost().PrototypeCount != 1 {
		t.Fatal("仍有Doc资源owner时释放原型", err)
	}
	if err = owner.retireEffects(ctx, doc2); err != nil || owner.system.Cost().EmitterCount != 0 || len(owner.prototypes) != 0 {
		t.Fatal("最后Held owner/原型未释放", err, owner.system.Cost())
	}
	if n, e := owner.coldQuote(nil); e != nil || n != 0 {
		t.Fatal("最后冷目录未解除", n, e)
	}

	entered, release := make(chan struct{}), make(chan struct{})
	var order []int
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_ = owner.run(ctx, func() error { close(entered); <-release; order = append(order, 1); return nil })
	}()
	<-entered
	go func() { defer wg.Done(); _ = owner.run(ctx, func() error { order = append(order, 2); return nil }) }()
	close(release)
	wg.Wait()
	if !reflect.DeepEqual(order, []int{1, 2}) {
		t.Fatal("逻辑事件交错", order)
	}
	if err = owner.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestR13EffectsIntegerClockPauseWarmAndFrozenInput(t *testing.T) {
	ctx := context.Background()
	owner, err := NewProcessRuntime(r8AppProcess(t))
	if err != nil {
		t.Fatal(err)
	}
	p := r13EffectPrepared(t, "warm", false, false)
	doc, err := owner.installEffects(ctx, p, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	clock, view := r13EffectClock(t, p), r13EffectView(t)
	now := time.Unix(100, 0)
	if clock.paused || clock.suspended {
		t.Fatal("发射前提不是活动时钟")
	}
	if err = owner.globalStep(ctx, now, false, mdx.PRE2ClockStamp{DocID: "warm"}); err != nil {
		t.Fatal(err)
	}
	first, _, err := owner.publishEffects(ctx, doc, clock, view, now)
	if err != nil {
		t.Fatal(err)
	}
	initial, err := first.PRE2.Emitter(0)
	if err != nil || initial.RuntimeFlags&0x800 != 0 || initial.RuntimeFlags&0x80 == 0 || len(initial.Live) != 0 {
		t.Fatal("首个零发布未保持Held及原80门", err)
	}
	if err = owner.globalStep(ctx, now.Add(250*time.Millisecond), false, mdx.PRE2ClockStamp{DocID: "warm"}); err != nil {
		t.Fatal(err)
	}
	clock.timelineUS = 250000
	activated, _, err := owner.publishEffects(ctx, doc, clock, view, now.Add(250*time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	// Held未被全局枚举；首次非零发布保80抑制发射，随后才迁Active。
	gated, err := activated.PRE2.Emitter(0)
	if err != nil || gated.RuntimeFlags&0x8c0 != 0x8c0 || len(gated.Live) != 0 {
		t.Fatal("首次非零发布的原80门或目录迁移不符", err)
	}
	if err = owner.globalStep(ctx, now.Add(500*time.Millisecond), false, mdx.PRE2ClockStamp{DocID: "warm"}); err != nil {
		t.Fatal(err)
	}
	clock.timelineUS = 500000
	active, _, err := owner.publishEffects(ctx, doc, clock, view, now.Add(500*time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	emitter, err := active.PRE2.Emitter(0)
	// 下一全局按40跳过并清40/80，本次250ms发布由声明rate8真实出生2粒子。
	if err != nil || emitter.RuntimeFlags&0x800 == 0 || emitter.RuntimeFlags&0x80 != 0 || len(emitter.Live) != 2 {
		t.Fatal("清原80门后真实Publish未出生2粒子", err)
	}
	clock.paused = true
	word := r8AppPeek(t, owner.random)
	if err = owner.globalStep(ctx, now.Add(time.Second), true, mdx.PRE2ClockStamp{DocID: "warm"}); err != nil {
		t.Fatal(err)
	}
	paused, _, err := owner.publishEffects(ctx, doc, clock, view, now.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	frozen, err := paused.PRE2.Emitter(0)
	if err != nil || !reflect.DeepEqual(emitter.Live, frozen.Live) || r8AppPeek(t, owner.random) != word {
		t.Fatal("暂停偷跑Step(0)/CRT", err)
	}
	warm, err := owner.installEffects(ctx, p, doc, nil)
	if err != nil || warm != doc || r8AppPeek(t, owner.random) != word {
		t.Fatal("同Doc恢复重建/重seed", err)
	}
	if first.PRE2.Info().SampleSerial != 1 || activated.PRE2.Info().SampleSerial != 2 || active.PRE2.Info().SampleSerial != 3 || len(first.PRE2DrawModels) != 1 {
		t.Fatal("旧输入被后续发布改写")
	}
	id := p.Scene.Objects[0].ID
	if _, _, err = first.PRE2Bindings.ResolvePRE2Binding(first.PRE2ObjectInstances[id]); err != nil {
		t.Fatal("旧输入resolver过早退休", err)
	}
	if err = owner.retireEffects(ctx, doc); err != nil {
		t.Fatal(err)
	}
	if len(owner.prototypes) != 0 || len(owner.retained) == 0 {
		t.Fatal("活动退休丢冷定义/纹理或永久原型")
	}
	for n := 1; n <= 12; n++ {
		if err = owner.globalStep(ctx, now.Add(time.Duration(n+1)*time.Second), false, mdx.PRE2ClockStamp{DocID: "retirement"}); err != nil {
			t.Fatal(err)
		}
	}
	if len(owner.retained) != 0 || owner.system.Cost().LiveParticles != 0 {
		t.Fatal("退休引用归零后未释放冷账", owner.system.Cost())
	}
	if err = owner.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestR13ShoreLocalRebuildPureGeometryAndBudgetRollback(t *testing.T) {
	ctx := context.Background()
	owner, err := NewProcessRuntime(r8AppProcess(t))
	if err != nil {
		t.Fatal(err)
	}
	dry := r13EffectPrepared(t, "dry-classic", false, true)
	if cold, e := owner.coldQuote(dry); e != nil || cold != 0 {
		t.Fatal("新增FX冷门误卡无关Classic-only干图", cold, e)
	}
	p := r13EffectPrepared(t, "shore", true, true)
	doc, err := owner.installEffects(ctx, p, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	clock, view := r13EffectClock(t, p), r13EffectView(t)
	now := time.Unix(200, 0)
	input, status, err := owner.publishEffects(ctx, doc, clock, view, now)
	if err != nil || status.ShoreInstances == 0 || len(input.PRE2DrawModels) != 0 {
		t.Fatal("纯GEOS岸浪误当PRE2或未构建", err)
	}
	count := status.ShoreInstances
	for n := 0; n < 6; n++ {
		change := render.ChangeSet{DocID: "shore", BaseRevision: doc.revision, Revision: doc.revision + 1, Dirty: []render.DirtyChunk{{X: 0, Y: 0, Mask: render.DirtyShoreline}, {X: 1, Y: 0, Mask: render.DirtyShoreline}, {X: 0, Y: 1, Mask: render.DirtyShoreline}, {X: 1, Y: 1, Mask: render.DirtyShoreline}}}
		if err = owner.maintainEffects(ctx, doc, change); err != nil {
			t.Fatal(err)
		}
		_, next, e := owner.publishEffects(ctx, doc, clock, view, now.Add(time.Duration(n+1)*time.Millisecond))
		if e != nil || next.ShoreInstances != count || uint64(len(doc.bindings)) != count {
			t.Fatal("纯GEOS旧ID/绑定永久保留", len(doc.bindings), count, e)
		}
	}
	change := render.ChangeSet{DocID: "shore", BaseRevision: doc.revision, Revision: doc.revision + 1}
	for n, point := range doc.points {
		if point[4]&0x40 == 0 {
			continue
		}
		after := point
		binary.LittleEndian.PutUint16(after[:], uint16((2048+64)*4))
		change.Terrain = append(change.Terrain, render.TerrainPointChange{Index: uint32(n), Before: point, After: after})
	}
	change.Dirty = []render.DirtyChunk{{X: 0, Y: 0, Mask: render.DirtyShoreline}, {X: 1, Y: 0, Mask: render.DirtyShoreline}, {X: 0, Y: 1, Mask: render.DirtyShoreline}, {X: 1, Y: 1, Mask: render.DirtyShoreline}}
	if err = owner.maintainEffects(ctx, doc, change); err != nil {
		t.Fatal(err)
	}
	_, empty, err := owner.publishEffects(ctx, doc, clock, view, now.Add(time.Second))
	if err != nil || empty.ShoreInstances != 0 || len(doc.bindings) != 0 {
		t.Fatal("高度跨阈值后旧纯GEOS目录未删除", err)
	}
	word := r8AppPeek(t, owner.random)
	large := *p
	large.Scene = p.Scene
	large.Scene.DocID = "too-large"
	// 固定配额已取消；用不可表示的计数触发旧失败原子性，不分配巨型夹具。
	owner.ownerWorkspace = effectMetadataLimit
	_, err = owner.installEffects(ctx, &large, nil, nil)
	owner.ownerWorkspace = 0
	if !errors.Is(err, mdx.ErrPRE2Budget) || r8AppPeek(t, owner.random) != word {
		t.Fatal("元数据计数无法表示时仍构造/抽样", err)
	}
	if err = owner.retireEffects(ctx, doc); err != nil {
		t.Fatal(err)
	}
	if err = owner.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestR86jEffectMetadataBeyond512MiB(t *testing.T) {
	owner := &ProcessRuntime{ownerWorkspace: (512 << 20) + 1}
	got, err := owner.metadataQuote(nil, 4096)
	if err != nil || got != (512<<20)+1+4096 {
		t.Fatal("效果元数据仍受512MiB固定配额限制", got, err)
	}
}
