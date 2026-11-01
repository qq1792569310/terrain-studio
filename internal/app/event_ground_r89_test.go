package app

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"testing"
	"time"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 实例T(100,200,0)。SPL1 pivot(40,0,0)⇒(140,200,0)落湖（格点x≥4有水，水皮40、地面−32）；
// FPT pivot(−400,0,0)⇒(−300,200,0)落干地，地表序1的footprints=0；SPL2同湖点但无Water别名行。
const r89AppParent = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,1000}, } }
Textures 1 { Bitmap { Image "R84/Body.blp", } }
Materials 1 { Material { Layer { FilterMode Blend, static TextureID 0, } } }
Geoset { Vertices 3 { {0,0,0},{8,0,0},{0,8,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, } TVertices 3 { {0,0},{1,0},{0,1}, }
 VertexGroup { 255,255,255, } Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, } MaterialID 0, }
EventObject "SPLTBLD1" { ObjectId 0, EventTrack 1 { 250, } }
EventObject "FPTXFOOT" { ObjectId 1, EventTrack 1 { 250, } }
EventObject "SPLTBLD2" { ObjectId 2, EventTrack 1 { 250, } }
PivotPoints 3 { {40,0,0},{-400,0,0},{40,0,0}, }`

func r89AppPrepared(t *testing.T) (*sceneimport.Prepared, render.EventSplatParams, render.EventSplatParams) {
	t.Helper()
	texture := render.TextureAsset{Key: sha256.Sum256([]byte("R89-pixel")), Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{255, 255, 255, 255}}}, Sampling: render.SamplingExistingModel, ModelSampler: true, NativeSamplerFlags: 2}
	land := render.EventSplatParams{Rows: 4, Columns: 4, Scale: 25, Lifespan: 1, Decay: 1, UVLifespanEnd: 3, LifespanRepeat: 1, UVDecayStart: 3, UVDecayEnd: 3, DecayRepeat: 1, Start: [4]uint8{255, 0, 0, 255}, Middle: [4]uint8{255, 0, 0, 128}, End: [4]uint8{255, 0, 0, 0}}
	wet := render.EventSplatParams{Rows: 4, Columns: 4, Scale: 60, Lifespan: 0.5, Decay: 0.5, UVLifespanStart: 8, UVLifespanEnd: 11, LifespanRepeat: 1, UVDecayStart: 11, UVDecayEnd: 11, DecayRepeat: 1, Start: [4]uint8{255, 255, 255, 255}, Middle: [4]uint8{255, 255, 255, 200}, End: [4]uint8{255, 255, 255, 0}}
	p := r79AppCompile(t, r89AppParent)
	parent := render.ModelAsset{Key: sha256.Sum256([]byte("R89-parent")), SourceKey: sha256.Sum256([]byte("R89-parent-logical")), RuntimeSourceKey: sha256.Sum256([]byte("R89-parent-runtime")), NodeDomain: mdx.ClassicNodeGameArithmetic, NodePose: p.NodePose, Definition: p.Classic, Events: p.Events,
		Textures: []render.ModelTextureBinding{{TextureID: 0, Texture: texture.Key, SourceKey: sha256.Sum256([]byte("R89-body")), NativeSamplerFlags: 2}},
		EventResources: []render.EventResourceBinding{
			{SourceOrdinal: 0, Kind: mdx.EventSplat, Texture: texture.Key, Splat: land, WaterSplat: wet, HasWaterSplat: true},
			{SourceOrdinal: 1, Kind: mdx.EventFootprint, Texture: texture.Key, Splat: land, WaterSplat: wet, HasWaterSplat: true},
			{SourceOrdinal: 2, Kind: mdx.EventSplat, Texture: texture.Key, Splat: land},
		}}
	out := &sceneimport.Prepared{Scene: render.InitialScene{DocID: "r89", Revision: 1, Terrain: render.TerrainSource{Width: 9, Height: 9, Center: [2]float32{-512, -512}, Points: make([][7]byte, 81)}, Models: []render.ModelAsset{parent}, Textures: []render.TextureAsset{texture}}}
	for n := range out.Scene.Terrain.Points {
		// 地面raw 8064（−32），层2；x≥4置水标志且水位raw 8352（40）；x<4地表序1。
		point := [7]byte{0, 0, 0, 0, 0, 7, 2}
		binary.LittleEndian.PutUint16(point[:2], 8064)
		if n%9 >= 4 {
			binary.LittleEndian.PutUint16(point[2:4], 8352)
			point[4] = 0x40
		} else {
			binary.LittleEndian.PutUint16(point[2:4], 8192)
			point[4] = 1
		}
		out.Scene.Terrain.Points[n] = point
	}
	out.Scene.Water = &render.WaterSource{Definitions: []render.WaterDefinition{{HeightOffset: 0}}, GroundRules: water.GroundRules{MaxHeight: 1280}}
	out.GroundFootprints = []bool{true, false}
	out.Scene.Objects = []render.Object{{ID: render.ObjectID{Slot: 0, Generation: 1}, Asset: parent.Key, ModelSourceKey: parent.SourceKey, World: [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 100, 0, 200, 1}, Appearance: render.ModelAppearance{DefinitionRGB: [3]byte{255, 255, 255}, Opacity: 255, EffectiveScale: [3]float32{1, 1, 1}}}}
	return out, land, wet
}

func TestR89EventSplatWaterBranchAndFootprintGate(t *testing.T) {
	ctx := context.Background()
	owner, err := NewProcessRuntime(r8AppProcess(t))
	if err != nil {
		t.Fatal(err)
	}
	p, land, wet := r89AppPrepared(t)
	doc, err := owner.installEffects(ctx, p, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if doc.eventGround == nil || doc.eventGround.ground == nil || doc.eventGround.origin != ([2]float32{-512, -512}) {
		t.Fatal("事件地表查询未随Prepared建立", doc.eventGround)
	}
	if level, ok := doc.eventWaterLevel(140, 200); !ok || level != 40 {
		t.Fatal("湖点水位", level, ok)
	}
	if _, ok := doc.eventWaterLevel(-300, 200); ok || doc.eventFootprintAllowed(-300, 200) || !doc.eventFootprintAllowed(9000, 200) {
		t.Fatal("干地不应有水；footprints=0应拒；越界应放行")
	}
	clock, view := r13EffectClock(t, p), r13EffectView(t)
	now := time.Unix(500, 0)
	publish := func(ms int64) (render.ModelFrameInput, EffectSnapshot) {
		t.Helper()
		clock.timelineUS = ms * 1000
		in, status, e := owner.publishEffects(ctx, doc, clock, view, now.Add(time.Duration(ms)*time.Millisecond))
		if e != nil {
			t.Fatal("事件发布", ms, e)
		}
		return in, status
	}
	publish(0)
	// t=300：三键都越过；湖内SPL1走水上别名行，FPT被地表门拒，SPL2无别名不画。
	in, status := publish(300)
	if status.EventCounters.Fired != 3 || status.EventCounters.SplatsCreated != 1 || len(in.GroundSplats) != 1 {
		t.Fatal("水上分支／地表门计数", status.EventCounters, len(in.GroundSplats))
	}
	g := in.GroundSplats[0]
	if !g.Water || g.Z != 40 || g.Center != ([2]float32{140, 200}) || g.Axis != ([2]float32{1, 0}) || g.Half != wet.Scale || g.Layer != render.GroundSplatSplat {
		t.Fatal("水上splat应取水皮、单位行与别名行Scale", g)
	}
	// 年龄0：别名行首格8（4×4图集第3行首格）与Start色。
	if g.Atlas != ([4]float32{0, 0.5, 0.25, 0.25}) || math.Abs(float64(g.Color[3]-1)) > 1e-6 {
		t.Fatal("水上splat应走别名行图集与颜色", g.Atlas, g.Color)
	}
	// 放开地表门：下一圈键1250时FPT在干地按陆上行出生；t=1350时水上旧splat年龄1.05超别名行寿命（0.5＋0.5）已退场。
	doc.eventGround.footprints = []bool{true, true}
	in, status = publish(1350)
	var gotLand, gotWater int
	for _, s := range in.GroundSplats {
		switch {
		case s.Water && s.Z == 40 && s.Half == wet.Scale:
			gotWater++
		case !s.Water && s.Center == ([2]float32{-300, 200}) && s.Half == land.Scale:
			gotLand++
		default:
			t.Fatal("意外splat", s)
		}
	}
	if gotWater != 1 || gotLand != 1 || status.EventCounters.Fired != 6 || status.EventCounters.SplatsCreated != 3 {
		t.Fatal("放开地表门后", gotWater, gotLand, status.EventCounters)
	}
	// 水皮低于事件Z（类型height把水皮压到−10）：仍湿但不算落水，走陆上行贴地。
	doc.eventGround.height = -50
	in, _ = publish(2400)
	landNow := 0
	for _, s := range in.GroundSplats {
		if s.Water {
			t.Fatal("水皮低于事件Z仍走水上分支", s)
		}
		if s.Center == ([2]float32{140, 200}) {
			landNow++
		}
	}
	// SPL1与SPL2都在(140,200)按陆上行出生。
	if landNow != 2 {
		t.Fatal("水皮低于事件Z应走陆上行", landNow)
	}
	if err = owner.retireEffects(ctx, doc); err != nil {
		t.Fatal(err)
	}
}
