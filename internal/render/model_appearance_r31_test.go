package render

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"reflect"
	"strconv"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func r31Number(bits uint32) string {
	return strconv.FormatFloat(float64(math.Float32frombits(bits)), 'g', -1, 32)
}

// 静态MDL颜色翻B/R，KGAC保原向量；两条合法作者路径落到同一typed BGR。
func r31Source(dynamic bool, alpha uint32) string {
	edge4, edge3 := r31Number(0x3c808040), r31Number(0x3c40c040)
	geoa := "static Alpha " + r31Number(alpha) + ", static Color {" + edge4 + "," + edge3 + ",0.5},"
	layer := "static Alpha 1,"
	if dynamic {
		geoa = "Alpha 2 { DontInterp, 0:" + edge4 + ", 500:1, } Color 1 { DontInterp, 0:{0.5," + edge3 + "," + edge4 + "}, }"
		layer = "Alpha 2 { DontInterp, 0:1, 500:" + edge4 + ", }"
	}
	return `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,1000}, NonLooping, } }
Textures 1 { Bitmap { Image "appearance.blp", } }
Materials 1 { Material { Layer { FilterMode None, Unshaded, static TextureID 0, ` + layer + ` } } }
Bone "Root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }
PivotPoints 1 { {0,0,0}, }
Geoset {
 Vertices 3 { {-96,-96,128}, {96,-96,128}, {0,96,128}, }
 Normals 3 { {0,0,1}, {0,0,1}, {0,0,1}, }
 TVertices 3 { {0,0}, {1,0}, {0,1}, } VertexGroup {0,0,0,}
 Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, }
 MaterialID 0, MinimumExtent {-96,-96,128}, MaximumExtent {96,96,128},
}
GeosetAnim { GeosetId 0, ` + geoa + ` }`
}

func r31Asset(t testing.TB, body []byte, domain mdx.ClassicMaterialDomain) ModelAsset {
	t.Helper()
	d, err := mdx.CompileClassicGame(body, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8}, domain)
	if err != nil {
		t.Fatal("R31合法作者未达受信定义", err)
	}
	a := ModelAsset{Key: AssetKey{231}, SourceKey: LogicalSourceKey{231, 1}, RuntimeSourceKey: LogicalSourceKey{231, 2}, Definition: d}
	if domain == mdx.ClassicMaterialGameD3D9 {
		a.SourceKey = GameClassicMaterialSourceKey(a.SourceKey)
	}
	for _, req := range d.TextureRequirements() {
		a.Textures = append(a.Textures, ModelTextureBinding{TextureID: req.TextureID, Texture: AssetKey{2}, SourceKey: LogicalSourceKey{2}, NativeSamplerFlags: 2})
	}
	return a
}

type R31AppearanceFact struct {
	Object                            ObjectID
	Definition                        mdx.ClassicDefinitionKey
	RawAlphaBits, PackedBGRA          uint32
	LayerVisibility                   uint8
	Packed, AlphaRef, Blend, Unshaded uint32
}

// 只读真实执行列表和已冻结push，供CPU及外包GPU核相同的后级消费者。
func R31TestInspectAppearancePacket(r *Renderer, p rendering.SceneFramePacket) ([]R31AppearanceFact, error) {
	if r.modelFrame == nil || p.Identity.Scene != r.sceneID || p.Identity.Token != r.token || len(p.Passes) != 1 {
		return nil, ErrConflict
	}
	var executables []modelExecutable
	for _, d := range nativeExecutables(r.modelFrame) {
		if d.geo != nil {
			executables = append(executables, d)
		}
	}
	var out []R31AppearanceFact
	for _, run := range p.Passes[0].Runs {
		if len(out) >= len(executables) {
			break
		}
		d := executables[len(out)]
		if d.geo == nil || d.geo.source.gpu.geosets[d.geo.index].geometry != run.Geometry {
			continue
		}
		if run.PushBytes != 96 || uint64(run.PushOffset)+96 > uint64(len(p.Passes[0].Push)) {
			return nil, ErrConflict
		}
		push := p.Passes[0].Push[run.PushOffset : run.PushOffset+96]
		var visibility byte
		for _, layer := range d.geo.layers {
			if layer.draw.source.ID == d.layer.source.ID {
				visibility = layer.visibility
			}
		}
		out = append(out, R31AppearanceFact{Object: d.geo.object.object.ID, Definition: d.geo.source.asset.Definition.Info().Key,
			RawAlphaBits: math.Float32bits(d.geo.state.RawAlpha), PackedBGRA: d.geo.state.PackedBGRA, LayerVisibility: visibility,
			Packed: binary.LittleEndian.Uint32(push[16:]), AlphaRef: binary.LittleEndian.Uint32(push[20:]), Blend: binary.LittleEndian.Uint32(push[68:]), Unshaded: binary.LittleEndian.Uint32(push[64:])})
	}
	if len(out) != len(executables) {
		return nil, ErrConflict
	}
	return out, nil
}

func r31AssertPacket(t *testing.T, r *Renderer, geoa, packed uint32, layer byte, ref, blend uint32) rendering.SceneFramePacket {
	t.Helper()
	if len(r.modelFrame.geos) != 1 || r.modelFrame.geos[0].state.PackedBGRA != geoa || len(r.modelFrame.geos[0].layers) != 1 || r.modelFrame.geos[0].layers[0].visibility != layer {
		t.Fatal("R31真实样本/层字节不符", r.modelFrame.geos)
	}
	p := r13Freeze(t, r)
	facts, err := R31TestInspectAppearancePacket(r, p)
	if err != nil || len(facts) != 1 || facts[0].PackedBGRA != geoa || facts[0].Packed != packed || facts[0].LayerVisibility != layer || facts[0].AlphaRef != ref || facts[0].Blend != blend || facts[0].Definition != r.modelFrame.geos[0].source.asset.Definition.Info().Key {
		t.Fatal("R31实际packet未消费独立字面值", facts, err)
	}
	return p
}

func r31Update(t *testing.T, r *Renderer, appearance ModelAppearance) {
	t.Helper()
	before := r.scene.objects[ObjectID{1, 1}].object
	after := before
	after.Appearance = appearance
	if err := r.Apply(ChangeSet{DocID: r.scene.docID, BaseRevision: r.scene.revision, Revision: r.scene.revision + 1, Updated: []ObjectUpdate{{Before: before, After: after, ChangeMask: ObjectChangeDefinition}}}); err != nil {
		t.Fatal("R31真实作者更新未提交", err)
	}
}

func TestR31GameGeosetAppearanceConsumersAndRecovery(t *testing.T) {
	t.Run("ordinary_static_dynamic_packet", func(t *testing.T) {
		for _, dynamic := range []bool{false, true} {
			body := r30Wire(t, r31Source(dynamic, 0x3c808040), 800)
			for _, domain := range []mdx.ClassicMaterialDomain{mdx.ClassicMaterialLegacy, mdx.ClassicMaterialGameD3D9} {
				a := r31Asset(t, body, domain)
				s := r30Scene(a)
				r, _ := r13Open(t, s)
				for _, frame := range []int32{0, 500} {
					r29Prepare(t, r, s.Models, frame)
					geoa, packed, layer := uint32(0x0303027f), uint32(0x0303027f), byte(255)
					if domain == mdx.ClassicMaterialGameD3D9 {
						geoa, packed = 0x0404037f, 0x0404037f
					}
					if dynamic && frame == 500 {
						geoa, layer = 0xff03027f, 3
						if domain == mdx.ClassicMaterialGameD3D9 {
							geoa, layer = 0xff04037f, 4
						}
					}
					p := r31AssertPacket(t, r, geoa, packed, layer, 256, 0)
					r30FinishFrame(r, p)
					if r.modelSnapshots.entries[ObjectID{1, 1}].definition != a.Definition.Info().Key {
						t.Fatal("R31快照丢失实际完整域Key")
					}
				}
			}
		}
	})
	t.Run("opacity_lut_and_snapshot_reuse", func(t *testing.T) {
		body := r30Wire(t, r31Source(false, 0x3f010200), 800)
		for _, domain := range []mdx.ClassicMaterialDomain{mdx.ClassicMaterialLegacy, mdx.ClassicMaterialGameD3D9} {
			a := r31Asset(t, body, domain)
			s := r30Scene(a)
			s.Objects[0].Appearance.Opacity = 127
			r, _ := r13Open(t, s)
			geoa := uint32(0x4003027f)
			if domain == mdx.ClassicMaterialGameD3D9 {
				geoa = 0x3f04037f
			}
			r29Prepare(t, r, s.Models, 0)
			p := r31AssertPacket(t, r, geoa, geoa, 255, 4, 2)
			r30FinishFrame(r, p)
			r29Prepare(t, r, s.Models, 0)
			if r.Status().Models.SamplerCalls != 0 || r.Status().Models.ReusedSnapshots != 1 {
				t.Fatal("相同外观未真实复用快照", r.Status().Models)
			}
			p = r31AssertPacket(t, r, geoa, geoa, 255, 4, 2)
			r30FinishFrame(r, p)
			appearance := s.Objects[0].Appearance
			appearance.DefinitionRGB[2] = 0
			r31Update(t, r, appearance)
			r29Prepare(t, r, s.Models, 0)
			if r.Status().Models.SamplerCalls != 1 {
				t.Fatal("定义色改变被快照吞掉")
			}
			p = r31AssertPacket(t, r, geoa, geoa&0xffffff00, 255, 4, 2)
			r30FinishFrame(r, p)
			var rows [2][256][4]byte
			for i := range rows {
				for j := range rows[i] {
					rows[i][j] = [4]byte{0, 255, 255, 255}
				}
			}
			if err := SetR4TestObjectLUT(r, s.DocID, r.scene.revision, rows); err != nil {
				t.Fatal(err)
			}
			r29Prepare(t, r, s.Models, 0)
			if r.Status().Models.SamplerCalls != 1 {
				t.Fatal("LUT改变被快照吞掉")
			}
			p = r31AssertPacket(t, r, geoa, geoa&0xff00ff00, 255, 4, 2)
			r30FinishFrame(r, p)
			appearance.Opacity = 0
			r31Update(t, r, appearance)
			r29Prepare(t, r, s.Models, 0)
			if r.Status().Models.SamplerCalls != 1 || r.modelFrame.geos[0].state.Visible || r.modelFrame.geos[0].state.PackedBGRA>>24 != 0 {
				t.Fatal("实例opacity0未真实重采样/隐藏")
			}
			appearance.Opacity = 127
			r31Update(t, r, appearance)
			r29Prepare(t, r, s.Models, 0)
			if r.Status().Models.SamplerCalls != 1 {
				t.Fatal("实例opacity恢复错误复用旧样本")
			}
			p = r31AssertPacket(t, r, geoa, geoa&0xff00ff00, 255, 4, 2)
			r30FinishFrame(r, p)
		}
	})
	t.Run("mixed_publication_and_domains", func(t *testing.T) {
		body := r30Wire(t, r16Source(true, true, 2)+"GeosetAnim { GeosetId 0, static Alpha "+r31Number(0x3c808040)+", }", 800)
		a := r30Asset(t, body, 230, true, true, true)
		s := r30Scene(a)
		rt := R16TestNewRuntime(t, s.DocID, s.Models, []uint64{101})
		world := identity()
		for i, x := range []float32{-96, -32, 32} {
			world[12] = x
			rt.Publish(t, 101, world, classicFixtureCamera(), 1, uint32(1000+i*500), uint32(3000+i*500))
		}
		s.Objects[0].World = world
		r, _ := r13Open(t, s)
		in := rt.Input(t, r)
		publication := rt.Publications[101]
		before := publication.Info()
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal("R31混合真实publication未到Prepare", err)
		}
		if r.Status().PRE2.LiveParticles == 0 || r.Status().Ribbon.LayerRuns != 2 || r.modelFrame.pre2 == nil || r.modelFrame.ribbon == nil {
			t.Fatal("混合源绕过PRE2/RIBB消费者")
		}
		p := r13Freeze(t, r)
		R16TestInspectPacket(t, r, p)
		facts, err := R31TestInspectAppearancePacket(r, p)
		if err != nil || len(facts) != 2 {
			t.Fatal("R31混合主网格未到真实packet", facts, err)
		}
		for _, f := range facts {
			if f.PackedBGRA != 0x04ffffff || f.Packed != 0x04ffffff || f.LayerVisibility != 255 || f.AlphaRef != 4 || f.Blend != 2 {
				t.Fatal("R31混合GEOS未独立执行Game量化", f)
			}
		}
		legacy := r31Asset(t, body, mdx.ClassicMaterialLegacy).Definition
		game := a.Definition
		if legacy.Info().SharedKey != game.Info().SharedKey || legacy.Info().Key == game.Info().Key || legacy.Info().SourceSHA != game.Info().SourceSHA {
			t.Fatal("材质量化串改共同publication身份")
		}
		input := publication.ClassicInput(255)
		gs, err := game.NewSampler().Sample(input)
		if err != nil {
			t.Fatal(err)
		}
		ls, err := legacy.NewSampler().Sample(input)
		if err != nil || len(gs.Geosets) != 1 || len(ls.Geosets) != 1 || gs.Geosets[0].PackedBGRA != 0x04ffffff || ls.Geosets[0].PackedBGRA != 0x03ffffff || !reflect.DeepEqual(gs.Groups, ls.Groups) || !reflect.DeepEqual(publication.Info(), before) {
			t.Fatal("共同raw publication/TRS被量化分域改变", err, gs, ls)
		}
		r30FinishFrame(r, p)
	})
	t.Run("old_packet_and_warm_recovery", func(t *testing.T) {
		// 此例让实际GPU正文改变；只核冻结内容，不约束不可变正文可否共享绑定。
		source := []byte(r31Source(true, 0x3c808040))
		oldLayer := []byte("Alpha 2 { DontInterp, 0:1, 500:" + r31Number(0x3c808040) + ", }")
		if bytes.Count(source, oldLayer) != 1 {
			t.Fatal("旧flight夹具缺唯一KMTA作者轨道")
		}
		source = bytes.Replace(source, oldLayer, []byte("Alpha 2 { DontInterp, 0:1, 500:0.5, }"), 1)
		body := r30Wire(t, string(source), 800)
		a := r31Asset(t, body, mdx.ClassicMaterialGameD3D9)
		s := r30Scene(a)
		r, _ := r13Open(t, s)
		r29Prepare(t, r, s.Models, 0)
		oldFrame := r.modelFrame
		old := r31AssertPacket(t, r, 0x0404037f, 0x0404037f, 255, 256, 0)
		oldPush := append([]byte(nil), old.Passes[0].Push...)
		var uploads [][]byte
		for _, u := range old.Uploads {
			uploads = append(uploads, append([]byte(nil), u.Source...))
		}
		r29Prepare(t, r, s.Models, 500)
		fresh := r31AssertPacket(t, r, 0xff04037f, 0x7f04037f, 127, 256, 0)
		if bytes.Equal(fresh.Passes[0].Push, oldPush) {
			t.Fatal("旧flight夹具的新GPU正文未实际改变")
		}
		if oldFrame.geos[0].state.PackedBGRA != 0x0404037f || !bytes.Equal(old.Passes[0].Push, oldPush) {
			t.Fatal("新样本改写旧flight正文")
		}
		for i, u := range old.Uploads {
			if !bytes.Equal(u.Source, uploads[i]) {
				t.Fatal("新样本改写旧flight上传正文")
			}
		}
		completeTestFrame(r, fresh)
		presentTestFrame(r, fresh)
		latest := *r.Status().LastPresented
		presentTestFrame(r, old)
		completeTestFrame(r, old)
		if *r.Status().LastPresented != latest {
			t.Fatal("旧flight回调倒退成功票据")
		}
		old.Lease.Release()
		fresh.Lease.Release()
		next := r29Recover(t, r, s)
		r29Prepare(t, next, s.Models, 500)
		p := r31AssertPacket(t, next, 0xff04037f, 0x7f04037f, 127, 256, 0)
		r30FinishFrame(next, p)
		if !reflect.DeepEqual(next.scene.modelTokens, r.scene.modelTokens) || next.scene.objects[ObjectID{1, 1}].token != r.scene.objects[ObjectID{1, 1}].token || next.lastSampleSerial <= r.lastSampleSerial || next.Status().Models.SamplerCalls != 1 {
			t.Fatal("暖恢复未保来源token/新样本边界")
		}
		bad := s
		var err error
		bad.ModelRecovery, err = r.ExportModelState()
		if err != nil {
			t.Fatal(err)
		}
		shadow, err := r.ExportFixedShadowState()
		if err != nil {
			t.Fatal(err)
		}
		bad.FixedShadowState = &shadow
		foreign := a
		foreign.Definition = r31Asset(t, body, mdx.ClassicMaterialLegacy).Definition
		bad.Models = []ModelAsset{foreign}
		fake := newFakeResources()
		rr := newRenderer(fake, 3131)
		rr.camera = fake.ref()
		defer rr.Close()
		if err := rr.SetView(testView()); err != nil {
			t.Fatal(err)
		}
		if err := rr.Open(bad); !errors.Is(err, ErrConflict) || rr.scene != nil {
			t.Fatal("暖恢复用同源Legacy覆盖Game完整身份", err)
		}
	})
}
