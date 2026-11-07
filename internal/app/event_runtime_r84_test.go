package app

import (
	"context"
	"crypto/sha256"
	"math"
	"slices"
	"testing"
	"time"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 源值与expected在首次执行前固定：实例T(100,200,0)；UBR节点pivot0⇒(100,200,0)；
// SPL节点pivot(10,0,0)＋T(30,0,0)⇒(140,200,0)；SPN节点pivot(0,0,50)⇒(100,200,50)。
// Stand循环[0,1000]：UBR键0、SPL键250/750、SPN键500、SND键100（不渲染）。
const r84AppParent = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,1000}, } }
Textures 1 { Bitmap { Image "R84/Body.blp", } }
Materials 1 { Material { Layer { FilterMode Blend, static TextureID 0, } } }
Geoset { Vertices 3 { {0,0,0},{8,0,0},{0,8,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, } TVertices 3 { {0,0},{1,0},{0,1}, }
 VertexGroup { 255,255,255, } Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, } MaterialID 0, }
EventObject "UBRLUBR1" { ObjectId 0, EventTrack 1 { 0, } }
EventObject "SPLTBLD1" { ObjectId 1, Translation 1 { DontInterp, 0:{30,0,0}, } EventTrack 2 { 250, 750, } }
EventObject "SPNXCHD1" { ObjectId 2, EventTrack 1 { 500, } }
EventObject "SNDXFOOT" { ObjectId 3, EventTrack 1 { 100, } }
PivotPoints 4 { {0,0,0},{10,0,0},{0,0,50},{0,0,0}, }`

// SPN子模型：PRE2-only，单条NonLooping Birth[0,400]，播完退休。
const r84AppChild = `Version { FormatVersion 800, }
Sequences 1 { Anim "Birth" { Interval {0,400}, NonLooping, } }
Textures 1 { Bitmap { Image "R84/Spark.blp", } }
ParticleEmitter2 "spark" { ObjectId 0, static Speed 0, static Variation 0, static Latitude 0,
static Gravity 0, LifeSpan 2, static EmissionRate 8, static Width 1, static Length 1,
Blend, Rows 1, Columns 1, Head, Time 0.5,
SegmentColor { Color {1,1,1}, Color {1,1,1}, Color {1,1,1}, }
Alpha {255,128,0}, ParticleScaling {1,1,1},
LifeSpanUVAnim {0,0,1}, DecayUVAnim {0,0,1}, TailUVAnim {0,0,1}, TailDecayUVAnim {0,0,1},
TextureID 0, PriorityPlane 0, ReplaceableId 0, }
PivotPoints 1 { {0,0,0}, }`

func r84AppPrepared(t *testing.T) *sceneimport.Prepared {
	t.Helper()
	texture := render.TextureAsset{Key: sha256.Sum256([]byte("R84-pixel")), Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{255, 255, 255, 255}}}, Sampling: render.SamplingExistingModel, ModelSampler: true, NativeSamplerFlags: 2}
	c := r79AppCompile(t, r84AppChild)
	child := render.ModelAsset{Key: sha256.Sum256([]byte("R84-child")), SourceKey: sha256.Sum256([]byte("R84-child-logical")), RuntimeSourceKey: sha256.Sum256([]byte("R84-child-runtime")), NodeDomain: mdx.ClassicNodeGameArithmetic, NodePose: c.NodePose, PRE2: c.PRE2, VisibilityDomain: mdx.PRE2VisibilityGame, PRE2Textures: []render.PRE2TextureBinding{{SourceOrdinal: 0, Binding: render.ModelTextureBinding{TextureID: 0, Texture: texture.Key, SourceKey: sha256.Sum256([]byte("R84-spark")), NativeSamplerFlags: 2}}}}
	p := r79AppCompile(t, r84AppParent)
	parent := render.ModelAsset{Key: sha256.Sum256([]byte("R84-parent")), SourceKey: sha256.Sum256([]byte("R84-parent-logical")), RuntimeSourceKey: sha256.Sum256([]byte("R84-parent-runtime")), NodeDomain: mdx.ClassicNodeGameArithmetic, NodePose: p.NodePose, Definition: p.Classic, Events: p.Events,
		Textures: []render.ModelTextureBinding{{TextureID: 0, Texture: texture.Key, SourceKey: sha256.Sum256([]byte("R84-body")), NativeSamplerFlags: 2}},
		EventResources: []render.EventResourceBinding{
			{SourceOrdinal: 0, Kind: mdx.EventUberSplat, Texture: texture.Key, Uber: render.EventUberParams{Scale: 100, Birth: 1, Pause: 1, Decay: 2, Start: [4]uint8{255, 255, 255, 0}, Middle: [4]uint8{255, 255, 255, 255}, End: [4]uint8{255, 255, 255, 0}}},
			{SourceOrdinal: 1, Kind: mdx.EventSplat, Texture: texture.Key, Splat: render.EventSplatParams{Rows: 4, Columns: 4, Scale: 25, Lifespan: 1, Decay: 1, UVLifespanEnd: 3, LifespanRepeat: 1, UVDecayStart: 3, UVDecayEnd: 3, DecayRepeat: 1, Start: [4]uint8{255, 0, 0, 255}, Middle: [4]uint8{255, 0, 0, 128}, End: [4]uint8{255, 0, 0, 0}}},
			{SourceOrdinal: 2, Kind: mdx.EventSpawn, Asset: child.Key, SourceKey: child.SourceKey},
		}}
	out := &sceneimport.Prepared{Scene: render.InitialScene{DocID: "r84", Revision: 1, Terrain: render.TerrainSource{Width: 9, Height: 9, Center: [2]float32{-512, -512}, Points: make([][7]byte, 81)}, Models: []render.ModelAsset{parent, child}, Textures: []render.TextureAsset{texture}}}
	for n := range out.Scene.Terrain.Points {
		out.Scene.Terrain.Points[n] = [7]byte{128, 31, 0, 32, 0, 7, 2}
	}
	// Object.World为Kaiju XZY：War3 T(100,200,0)⇒(100,0,200)。
	out.Scene.Objects = []render.Object{{ID: render.ObjectID{Slot: 0, Generation: 1}, Asset: parent.Key, ModelSourceKey: parent.SourceKey, World: [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 100, 0, 200, 1}, Appearance: render.ModelAppearance{DefinitionRGB: [3]byte{255, 255, 255}, Opacity: 255, EffectiveScale: [3]float32{1, 1, 1}}}}
	return out
}

type r84Want struct {
	layer render.GroundSplatLayer
	at    [2]float32
	half  float32
	atlas [4]float32
	color [4]float32
}

func TestR84EventCrossingSpawnSplatPauseSeekHideReframe(t *testing.T) {
	ctx := context.Background()
	owner, err := NewProcessRuntime(r8AppProcess(t))
	if err != nil {
		t.Fatal(err)
	}
	p := r84AppPrepared(t)
	parent, child := p.Scene.Models[0], p.Scene.Models[1]
	texture := p.Scene.Textures[0].Key
	doc, err := owner.installEffects(ctx, p, nil, nil)
	if err != nil {
		t.Fatal("事件父未进入效果目录", err)
	}
	clock, view := r13EffectClock(t, p), r13EffectView(t)
	now := time.Unix(400, 0)
	publish := func(ms int64) (render.ModelFrameInput, EffectSnapshot) {
		t.Helper()
		clock.timelineUS = ms * 1000
		in, status, e := owner.publishEffects(ctx, doc, clock, view, now.Add(time.Duration(ms)*time.Millisecond))
		if e != nil {
			t.Fatal("事件发布", ms, e)
		}
		return in, status
	}
	near := func(a, b float32) bool { return math.Abs(float64(a-b)) < 1e-6 }
	// 独立按计划政策复算：t=age/段长、颜色逐通道线性、格=first+⌊count·t⌋。
	phase := func(ms int64, length float32) float32 { return min(float32(float64(ms)/1000)/length, 1) }
	alpha := func(a, b uint8, t float32) float32 { return (float32(a) + (float32(b)-float32(a))*t) / 255 }
	ubr := func(ms int64) r84Want {
		c := [4]float32{1, 1, 1, 1}
		if ms <= 1000 {
			c[3] = alpha(0, 255, phase(ms, 1))
		}
		return r84Want{render.GroundSplatUber, [2]float32{100, 200}, 100, [4]float32{0, 0, 1, 1}, c}
	}
	spl := func(ms int64) r84Want {
		t := phase(ms, 1)
		cell := float32(min(uint32(4*t), 3))
		return r84Want{render.GroundSplatSplat, [2]float32{140, 200}, 25, [4]float32{cell * .25, 0, .25, .25}, [4]float32{1, 0, 0, alpha(255, 128, t)}}
	}
	check := func(name string, got []render.GroundSplat, want ...r84Want) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatal(name, "splat数", len(got), len(want))
		}
		for n, w := range want {
			g := got[n]
			if g.Layer != w.layer || g.Texture != texture || g.Center != w.at || g.Axis != ([2]float32{1, 0}) || g.Half != w.half || g.Additive {
				t.Fatal(name, "splat形状／层／纹理", n, g)
			}
			for k := range 4 {
				if !near(g.Atlas[k], w.atlas[k]) || !near(g.Color[k], w.color[k]) {
					t.Fatal(name, "splat颜色或图集格", n, g.Color, w.color, g.Atlas, w.atlas)
				}
			}
		}
	}
	spawned := func(in render.ModelFrameInput) []render.DerivedModelFrame {
		var out []render.DerivedModelFrame
		for _, m := range in.DerivedModels {
			if m.Asset == child.Key && m.SourceKey == child.SourceKey {
				out = append(out, m)
			}
		}
		return out
	}
	word := r8AppPeek(t, owner.random)
	// F1 t=0：首见锚点含端，UBR键0触发一次；SND不渲染。
	f1, status := publish(0)
	check("F1", f1.GroundSplats, ubr(0))
	if status.EventCounters != (EventCounters{Fired: 1, SplatsCreated: 1}) || status.EventSplats != 1 {
		t.Fatal("F1计数", status.EventCounters)
	}
	// F2 t=300：(0,300]只含SPL键250。
	f2, status := publish(300)
	check("F2", f2.GroundSplats, ubr(300), spl(0))
	if status.EventCounters.Fired != 2 || r8AppPeek(t, owner.random) != word {
		t.Fatal("F2计数或无SPN时消费了随机", status.EventCounters)
	}
	// F3 t=600：(300,600]含SPN键500；子实例世界=T(100,200,50)·父朝向，PRE2进提交名单与绑定。
	f3, status := publish(600)
	check("F3", f3.GroundSplats, ubr(600), spl(300))
	kids := spawned(f3)
	if status.EventSpawns != 1 || status.EventCounters.Spawned != 1 || status.EventCounters.Fired != 3 || len(kids) != 1 {
		t.Fatal("F3 SPN未生成", status.EventCounters, len(kids))
	}
	kid := kids[0]
	if kid.World != ([16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 100, 50, 200, 1}) || kid.Time.Sequence != 0 || kid.Time.FrameMS != 0 || kid.NodePose == nil || kid.NodePose.Info().Key.ModelInstanceID != kid.ModelInstanceID {
		t.Fatal("SPN子实例世界／自身锚点／节点姿态不符", kid.World, kid.Time)
	}
	if !slices.Contains(f3.PRE2DrawModels, render.PRE2ModelIdentity{ModelInstanceID: kid.ModelInstanceID, Generation: kid.Generation}) {
		t.Fatal("PRE2子实例未进提交名单")
	}
	if a, s, e := f3.PRE2Bindings.ResolvePRE2Binding(kid.ModelInstanceID); e != nil || a != child.Key || s != child.SourceKey {
		t.Fatal("PRE2子实例绑定不可解析", e)
	}
	// F4暂停：同时间轴不越键、不推进子实例、不抽随机。
	clock.paused = true
	word = r8AppPeek(t, owner.random)
	f4, status := publish(600)
	if !slices.Equal(f4.GroundSplats, f3.GroundSplats) || status.EventCounters.Fired != 3 || len(spawned(f4)) != 1 || spawned(f4)[0].Time != kid.Time || r8AppPeek(t, owner.random) != word {
		t.Fatal("暂停触发了事件或推进了子实例")
	}
	clock.paused = false
	// F5 t=1100：(600,1100]含SPL750与下圈UBR0；SPN子实例Birth[0,400]播完退休。
	f5, status := publish(1100)
	check("F5", f5.GroundSplats, ubr(1100), spl(800), ubr(0), spl(0))
	if status.EventCounters != (EventCounters{Fired: 5, Spawned: 1, SplatsCreated: 4}) || status.EventSpawns != 0 || len(spawned(f5)) != 0 || slices.Contains(f5.PRE2DrawModels, render.PRE2ModelIdentity{ModelInstanceID: kid.ModelInstanceID, Generation: kid.Generation}) {
		t.Fatal("F5越键／退休不符", status.EventCounters, status.EventSpawns)
	}
	// 同Doc暖恢复只重送：不重判越键，splat与计数逐值不变。
	warm, err := owner.installEffects(ctx, p, doc, nil)
	if err != nil || warm != doc || !doc.reframe {
		t.Fatal("同Doc暖恢复未进入重送", err)
	}
	again, status := publish(1100)
	if !slices.Equal(again.GroundSplats, f5.GroundSplats) || status.EventCounters.Fired != 5 || again.SampleSerial <= f5.SampleSerial {
		t.Fatal("重送重复触发或改了splat")
	}
	doc.lastBundle.pending = false
	// seek：新锚点帧700@1200，t=1300⇒[700,800]只含SPL750；不补发跳过的SPN500。
	id := p.Scene.Objects[0].ID
	seek := playbackAnchor{asset: playbackAsset{parent.Key, parent.SourceKey}, sequence: 0, frame: 700, timeline: 1200}
	clock.commit(map[render.ObjectID]*playbackAnchor{id: &seek})
	_, status = publish(1300)
	if status.EventCounters.Fired != 6 || status.EventCounters.Spawned != 1 {
		t.Fatal("seek补发或漏发", status.EventCounters)
	}
	// 父隐藏：(800,1200]内UBR1000不触发且恢复后不补发；再显(1200,1300]只含SPL250。
	update := func(opacity uint8) {
		t.Helper()
		after := p.Scene.Objects[0]
		after.Appearance.Opacity = opacity
		change := render.ChangeSet{DocID: "r84", BaseRevision: doc.revision, Revision: doc.revision + 1, Updated: []render.ObjectUpdate{{Before: p.Scene.Objects[0], After: after}}}
		if e := owner.maintainEffects(ctx, doc, change); e != nil {
			t.Fatal(e)
		}
	}
	update(0)
	if _, status = publish(1700); status.EventCounters.Fired != 6 {
		t.Fatal("隐藏父仍触发", status.EventCounters)
	}
	update(255)
	if _, status = publish(1800); status.EventCounters.Fired != 7 || status.EventCounters.SplatsCreated != 6 {
		t.Fatal("再显补发了隐藏期键或漏发", status.EventCounters)
	}
	if err = owner.retireEffects(ctx, doc); err != nil || owner.documents["r84"] != nil {
		t.Fatal("Doc关闭未覆盖事件运行态", err)
	}
}

func TestR84EventSplatLifecyclePolicy(t *testing.T) {
	// 倒序UV区间反向走格；repeat2在t=0.6时frac(1.2)=0.2；零长段取段尾。
	if eventAtlasCell(3, 0, 1, 0) != 3 || eventAtlasCell(3, 0, 1, 0.99) != 0 || eventAtlasCell(0, 3, 2, 0.6) != 0 || eventAtlasCell(0, 3, 1, 1) != 3 || eventPhase(5, 0) != 1 {
		t.Fatal("图集格／段比例政策")
	}
	if eventAtlasRect(16, 16, 17) != ([4]float32{1.0 / 16, 1.0 / 16, 1.0 / 16, 1.0 / 16}) {
		t.Fatal("图集格应行优先、首行在顶")
	}
	f := &eventFrame{timeline: 2500}
	p := render.EventSplatParams{Rows: 1, Columns: 1, Lifespan: 1, Decay: 1, LifespanRepeat: 1, DecayRepeat: 1, Middle: [4]uint8{0, 0, 0, 200}}
	if _, alive := f.splatVisual(eventSplat{layer: render.GroundSplatSplat, birth: 400, binding: render.EventResourceBinding{Splat: p}}); alive {
		t.Fatal("寿命＋衰减已尽仍存活")
	}
	g, alive := f.splatVisual(eventSplat{layer: render.GroundSplatSplat, birth: 1000, binding: render.EventResourceBinding{Splat: p}})
	if !alive || math.Abs(float64(g.Color[3]-100.0/255)) > 1e-6 {
		t.Fatal("衰减段应Middle→End线性", g.Color)
	}
}
