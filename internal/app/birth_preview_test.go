package app

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/doo"
)

const birthPreviewSequence = `Sequences 1 { Anim " bIrTh " { Interval {0,1767}, NonLooping, } }`

// 独立小源：材质alpha从0ms的1线性降到1767ms的0，900ms应量化为125。
func birthPreviewSource(sequences string, ribbon bool) string {
	source := `Version { FormatVersion 800, }` + sequences + `
Textures 1 { Bitmap { Image "pixel.blp", } }
Materials 1 { Material { Layer { FilterMode Blend, static TextureID 0, Alpha 2 { Linear, 0:1, 1767:0, } } } }
Bone "root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }
Geoset { Vertices 3 { {0,0,0},{32,0,0},{0,32,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, }
 TVertices 3 { {0,0},{1,0},{0,1}, } VertexGroup {0,0,0,} Faces 1 3 { Triangles { {0,1,2}, } }
 Groups 1 1 { Matrices {0}, } MaterialID 0, }`
	particle := r13EffectMDL[strings.Index(r13EffectMDL, "ParticleEmitter2"):strings.Index(r13EffectMDL, "PivotPoints")]
	source += strings.Replace(particle, "ObjectId 0,", "ObjectId 1, Parent 0,", 1)
	if ribbon {
		return source + `RibbonEmitter "strip" { ObjectId 2, Parent 0, static HeightAbove 1, static HeightBelow 1, static Alpha 1, static Color {1,1,1}, LifeSpan 2, TextureSlot 0, EmissionRate 4, Rows 1, Columns 1, MaterialID 0, Gravity 0, } PivotPoints 3 { {0,0,0},{0,0,0},{0,0,0}, }`
	}
	return source + `PivotPoints 2 { {0,0,0},{0,0,0}, }`
}

func TestSingleBirthDoodadPreviewLoop(t *testing.T) {
	t.Run("多周期真实发布与显式控制", func(t *testing.T) {
		p, author := r9AppPrepared(t, 0, false, func(files, _ map[string][]byte) {
			table := bytes.Replace(files[`doodads\doodads.slk`], []byte("C;X4;K\"pathTex\"\n"), []byte("C;X4;K\"pathTex\"\nC;X5;K\"shadow\"\n"), 1)
			files[`doodads\doodads.slk`] = append(table, []byte("C;X1;Y2;K\"B057\"\nC;X2;K\"birthpreview\"\nC;X3;K1\nC;X4;K\"_\"\nC;X5;K0\n")...)
			files["birthpreview0.mdl"] = []byte(birthPreviewSource(birthPreviewSequence, false))
			rows, err := doo.Parse(files["war3map.doo"])
			if err != nil {
				t.Fatal(err)
			}
			rows.Entries = []doo.Entry{{TypeID: [4]byte{'B', '0', '5', '7'}, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 255, ItemTable: -1, UniqueID: 1}}
			files["war3map.doo"], err = rows.Build()
			if err != nil {
				t.Fatal(err)
			}
		})
		p = r33RuntimePrepared(p)
		p.Scene.NativePoints = nil
		if len(p.Scene.Objects) != 1 || !p.Scene.Objects[0].DoodadVisibility {
			t.Fatal("夹具未建立真实普通DOO")
		}
		object := p.Scene.Objects[0]
		owner, tick := r36HostOwner(t)
		fx, err := owner.installEffects(context.Background(), p, nil, nil, true)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = owner.retireEffects(context.Background(), fx) })
		clock := r33AppClock(t, p)
		anchor := clock.objects[object.ID]
		if !anchor.previewLoop {
			t.Fatal("默认单Birth没有启用预览循环")
		}
		handle := editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}
		c := &Controller{doc: author, prepared: p, playback: clock, mirrorRevision: author.State().Revision, selectedObject: &handle}
		var instance uint64
		for _, tc := range []struct {
			ms    int64
			frame int32
			alpha byte
		}{{0, 0, 255}, {1767, 0, 255}, {2667, 900, 125}, {6201, 900, 125}} {
			input := r36HostStep(t, owner, tick, fx, clock, tc.ms)
			actual, err := input.Times.ResolveClassicTime(object.ID, object.Asset)
			if err != nil || actual.FrameMS != tc.frame || actual.GlobalElapsedMS != uint32(tc.ms) || input.TimelineMS != tc.ms {
				t.Fatal("局部循环改变了真实时间或全局时钟", tc, actual, err)
			}
			scalar, err := input.ScalarResults.ResolveClassicScalarResult(object.ID, object.Asset, object.ModelSourceKey)
			if err != nil {
				t.Fatal(err)
			}
			_, alpha, err := scalar.Layer(0)
			if err != nil || scalar.Info().Time.FrameMS != tc.frame || alpha != tc.alpha {
				t.Fatal("实际普通标量仍停在Birth末帧", tc, scalar.Info(), alpha, err)
			}
			// scalar_runtime投影及effect_frame重建必须保同一位，不能与源非循环锚混用。
			if !fx.scalarObjects.get(object.ID).anchor.previewLoop || fx.objects.get(object.ID).ribbonAnchor != anchor {
				t.Fatal("节点/效果共享锚丢失预览循环方式")
			}
			if instance == 0 {
				instance = input.PRE2ObjectInstances[object.ID]
			}
			if instance == 0 || input.PRE2ObjectInstances[object.ID] != instance {
				t.Fatal("循环重建了原PRE2实例")
			}
			page, err := c.ReadPlayback(clock.docID, c.mirrorRevision, clock.revision, 0, 1)
			if err != nil || len(page.Objects) != 1 || page.Objects[0].NonLooping || page.Objects[0].FrameMS != tc.frame {
				t.Fatal("公开播放页未报告有效循环方式", page, err)
			}
		}
		selected, sequences, err := c.SelectedPlayback()
		if err != nil || selected.NonLooping || len(sequences) != 1 || sequences[0].Flags != 1 {
			t.Fatal("选择读面改写源Flags或漏有效循环方式", selected, sequences, err)
		}
		page, err := c.ReadModelSequences(clock.docID, object.Asset, object.ModelSourceKey, 0, 1)
		if err != nil || len(page.Sequences) != 1 || page.Sequences[0].Flags != 1 {
			t.Fatal("源动作页被改成循环标志", page, err)
		}
		for _, seek := range []bool{false, true} {
			explicit := clock.clone()
			sequence, frame := int32(0), int32(900)
			control := ObjectPlaybackControl{Handle: handle, Asset: object.Asset, Sequence: &sequence}
			if seek {
				control.Sequence, control.FrameMS = nil, &frame
			}
			if !r36HostControl(t, explicit, PlaybackControl{Objects: []ObjectPlaybackControl{control}}) || explicit.objects[object.ID].previewLoop {
				t.Fatal("同值显式控制未退出默认预览循环", seek)
			}
			actual, err := resolveAnchor(explicit.objects[object.ID], explicit.assets[anchor.asset], explicit.timelineMS()+5000, explicit.globalMS())
			if err != nil || actual.FrameMS != 1767 {
				t.Fatal("显式控制未恢复源非循环末帧", actual, err)
			}
			c.playback = explicit
			selected, _, err := c.SelectedPlayback()
			if err != nil || !selected.NonLooping {
				t.Fatal("显式控制后有效方式仍报告循环", selected, err)
			}
		}
		global, paused, speed := uint32(700), true, float64(2)
		if !r36HostControl(t, clock, PlaybackControl{GlobalElapsedMS: &global, Paused: &paused, Speed: &speed}) || clock.objects[object.ID] != anchor || clock.globalMS() != global {
			t.Fatal("场景控制清除了默认循环或改变显式global")
		}
		warm := clock.clone()
		warm.installed(time.Unix(500, 0))
		if warm.objects[object.ID] != anchor || warm.timelineMS() != 6201 || warm.globalMS() != global {
			t.Fatal("暖时钟复制/重基重置了锚点或相位")
		}
	})

	t.Run("普通DOO资格边界", func(t *testing.T) {
		for _, tc := range []struct {
			name, sequences       string
			doodad, death, ribbon bool
			frame                 int32
			fail                  bool
		}{
			{"同源单位物品", birthPreviewSequence, false, false, false, 1767, false},
			{"同源死亡无Death", birthPreviewSequence, true, true, false, 0, true},
			{"多动作", `Sequences 2 { Anim "Birth" { Interval {0,1767}, NonLooping, } Anim "Death" { Interval {2000,3000}, NonLooping, } }`, true, false, false, 1767, false},
			{"死亡锁定", `Sequences 2 { Anim "Birth" { Interval {0,1767}, NonLooping, } Anim "Death" { Interval {2000,3000}, NonLooping, } }`, true, true, false, 3000, false},
			{"单Stand", `Sequences 1 { Anim "Stand" { Interval {0,1767}, NonLooping, } }`, true, false, false, 1767, false},
			{"带RIBB的单Birth", birthPreviewSequence, true, false, true, 1767, false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				definitions := r79AppCompile(t, birthPreviewSource(tc.sequences, tc.ribbon))
				asset := render.ModelAsset{Key: render.AssetKey{1}, SourceKey: render.LogicalSourceKey{2}, Definition: definitions.Classic, PRE2: definitions.PRE2, Ribbon: definitions.Ribbon}
				object := render.Object{ID: render.ObjectID{Slot: 1, Generation: 1}, Asset: asset.Key, ModelSourceKey: asset.SourceKey, DoodadVisibility: tc.doodad, DeathAppearance: tc.death}
				clock, err := newPlaybackClock(render.InitialScene{DocID: "birth-boundary", Models: []render.ModelAsset{asset}, Objects: []render.Object{object}})
				if tc.fail {
					if err == nil {
						t.Fatal("无Death的死亡对象被默认Birth接纳")
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				anchor := clock.objects[object.ID]
				if anchor.previewLoop {
					t.Fatal("自动循环越过普通存活无RIBB单Birth范围")
				}
				actual, err := resolveAnchor(anchor, clock.assets[anchor.asset], 6201, 888)
				if err != nil || actual.FrameMS != tc.frame || actual.GlobalElapsedMS != 888 {
					t.Fatal("未启用对象的原播放方式改变", actual, err)
				}
			})
		}
	})
}
