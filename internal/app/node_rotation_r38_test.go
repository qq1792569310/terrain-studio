package app

import (
	"bytes"
	"context"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

const r38HostRotation = `Rotation 2 { Linear, 0:{0,0,1,1}, 1000:{0,0,1,1}, }`

// 按文件遇见顺序显式编号；根Bone、PRE2与RIBB共用实际旋转父链。
func r38HostPrepared(t *testing.T, kind string) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	source := `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,2000}, } }
Textures 1 { Bitmap { Image "native.blp", } }
Materials 1 { Material { Layer { FilterMode Blend, Unshaded, static TextureID 0, static Alpha 1, } } }
`
	start, end := strings.Index(r13EffectMDL, "ParticleEmitter2"), strings.Index(r13EffectMDL, "PivotPoints")
	if start < 0 || end <= start {
		t.Fatal("独立PRE2原源缺完整节点")
	}
	particle := r13EffectMDL[start:end]
	if kind == "pre2" {
		source += strings.Replace(particle, "ObjectId 0,", "ObjectId 0, "+r38HostRotation, 1) + "PivotPoints 1 { {0,0,0}, }"
	} else {
		source += `Bone "root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, ` + r38HostRotation + " }\n"
		if kind == "mixed" {
			source += strings.Replace(particle, "ObjectId 0,", "ObjectId 1, Parent 0,", 1)
			source += `RibbonEmitter "strip" { ObjectId 2, Parent 0, static HeightAbove 1, static HeightBelow 1, static Alpha 1, static Color {1,1,1}, LifeSpan 2, TextureSlot 0, EmissionRate 4, Rows 1, Columns 1, MaterialID 0, Gravity 0, }`
		}
		source += `Geoset { Vertices 3 { {0,0,0},{32,0,0},{0,32,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, } TVertices 3 { {0,0},{1,0},{0,1}, } VertexGroup {0,0,0,} Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, } MaterialID 0, }`
		if kind == "mixed" {
			source += "PivotPoints 3 { {0,0,0},{0,0,0},{0,0,0}, }"
		} else {
			source += "PivotPoints 1 { {0,0,0}, }"
		}
	}
	encoded, err := mdx.CompileMDL([]byte(source))
	if err != nil {
		t.Fatal("旋转正式源编码", err)
	}
	parsed, err := mdx.ParseSource(encoded.Binary)
	count := 1
	if kind == "mixed" {
		count = 3
	}
	if err != nil || len(parsed.Nodes) != count || len(parsed.SourceNodes) != count || len(parsed.Pivots) != count || len(parsed.Sequences) != 1 || parsed.Sequences[0].End != 2000 {
		t.Fatal("旋转正式raw目录前置", err)
	}
	for n, node := range parsed.SourceNodes {
		parent := int32(-1)
		if n > 0 {
			parent = 0
		}
		if node.FileObjectID != int32(n) || node.ObjectID != int32(n) || node.ParentID != parent || parsed.Pivots[n] != ([3]float32{}) {
			t.Fatal("旋转raw的ordinal／父／PIVT错配")
		}
	}
	rotation := parsed.Nodes[0].Rotation
	if rotation == nil || rotation.GlobalSequence != -1 || rotation.Interpolation != 1 || len(rotation.Keys) != 2 || rotation.Keys[0].Frame != 0 || rotation.Keys[1].Frame != 1000 || rotation.Keys[0].Value != ([4]float32{0, 0, 1, 1}) || rotation.Keys[1].Value != rotation.Keys[0].Value {
		t.Fatal("非unit双键或实际root旋转前置不符")
	}
	if kind != "pre2" && (len(parsed.Geosets) != 1 || !reflect.DeepEqual(parsed.Geosets[0].MatrixGroups, [][]uint32{{0}})) {
		t.Fatal("实际GEOS未引用根Bone槽")
	}
	if kind == "mixed" {
		if len(parsed.ParticleEmitters2) != 1 || parsed.ParticleEmitters2[0].NodeIndex != 1 || len(parsed.RibbonEmitters) != 1 || parsed.RibbonEmitters[0].NodeIndex != 2 {
			t.Fatal("混合效果未绑定实际父链")
		}
		if _, err = parsed.BuildParticleRig(); err != nil {
			t.Fatal(err)
		}
		if _, err = parsed.BuildLegacyEffectRig("RIBB"); err != nil {
			t.Fatal(err)
		}
	}
	prepared, document := r9AppPrepared(t, 0, false, func(files, _ map[string][]byte) {
		table := bytes.Replace(files[`doodads\doodads.slk`], []byte("C;X4;K\"pathTex\"\n"), []byte("C;X4;K\"pathTex\"\nC;X5;K\"shadow\"\n"), 1)
		files[`doodads\doodads.slk`] = append(table, []byte("C;X1;Y2;K\"R038\"\nC;X2;K\"r38\"\nC;X3;K1\nC;X4;K\"_\"\nC;X5;K0\n")...)
		files["r380.mdx"], files["native.tga"] = bytes.Clone(encoded.Binary), bytes.Clone(files["pixel.tga"])
		rows, e := doo.Parse(files["war3map.doo"])
		if e != nil {
			t.Fatal(e)
		}
		rows.Entries = []doo.Entry{{TypeID: [4]byte{'R', '0', '3', '8'}, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 255, ItemTable: -1, UniqueID: 1}}
		files["war3map.doo"], e = rows.Build()
		if e != nil {
			t.Fatal(e)
		}
	})
	if len(prepared.Scene.Objects) != 1 {
		t.Fatal("正式DOO未形成旋转对象")
	}
	asset := r37HostAsset(t, prepared, prepared.Scene.Objects[0])
	if asset.NodeDomain != mdx.ClassicNodeGameArithmetic || kind == "plain" && (asset.Definition == nil || asset.PRE2 != nil || asset.Ribbon != nil) || kind == "pre2" && (asset.Definition != nil || asset.PRE2 == nil || asset.Ribbon != nil) || kind == "mixed" && (asset.Definition == nil || asset.PRE2 == nil || asset.Ribbon == nil) {
		t.Fatal("正式Game旋转消费者未完整准备")
	}
	if asset.Definition != nil {
		geometry := asset.Definition.ExportGeometry()
		if asset.Definition.Info().NodeDomain != asset.NodeDomain || asset.Definition.Info().ScalarDomain != mdx.ClassicScalarGame || len(geometry.BoneSlotToVisualNode) != 1 || geometry.BoneSlotToVisualNode[0] != 0 {
			t.Fatal("真实Game定义或Bone槽没有保根旋转来源")
		}
	}
	return prepared, document
}

// GEOS／publication的独立目标为绕Z约90度；不包含PRE2额外的轴修正。
func r38HostCheckRotation(t *testing.T, matrix mdx.ClassicMatrix48) {
	t.Helper()
	want := [9]float32{0, 1, 0, -1, 0, 0, 0, 0, 1}
	for n, value := range want {
		if math.IsNaN(float64(matrix[n])) || math.Abs(float64(matrix[n]-value)) > 1e-6 {
			t.Fatalf("正式旋转未到实际矩阵：slot=%d got=%v", n, matrix)
		}
	}
}

// 独立与共同PRE2都在节点stack后再乘Rz(pi/2)，实际emitter目标约180度。
func r38HostCheckPRE2Rotation(t *testing.T, matrix mdx.ClassicMatrix48) {
	t.Helper()
	want := [9]float32{-1, 0, 0, 0, -1, 0, 0, 0, 1}
	for n, value := range want {
		if math.IsNaN(float64(matrix[n])) || math.Abs(float64(matrix[n]-value)) > 1e-6 {
			t.Fatalf("PRE2节点轴修正未到实际emitter矩阵：slot=%d got=%v", n, matrix)
		}
	}
}

func TestR38HostGameNodeRotationLifecycle(t *testing.T) {
	t.Run("ordinary_pre2_and_mixed_real_rotation_publish", func(t *testing.T) {
		for _, kind := range []string{"plain", "pre2", "mixed"} {
			formal, _ := r38HostPrepared(t, kind)
			p := r33RuntimePrepared(formal)
			owner, tick := r36HostOwner(t)
			doc, clock, first := r36HostInstall(t, owner, tick, p)
			object := p.Scene.Objects[0]
			seek := r37HostSeek(t, owner, tick, doc, clock, object, 500)
			input := r36HostStep(t, owner, tick, doc, clock, 1)
			r37HostActualDomains(t, doc, input)
			if seek.SampleSerial <= first.SampleSerial || input.SampleSerial <= seek.SampleSerial {
				t.Fatal("真seek／实际后继发布没有新attempt")
			}
			if kind != "pre2" {
				sample := r36HostSample(t, doc, input, object)
				if sample.Time.FrameMS != 500 || len(sample.Groups) != 1 {
					t.Fatal("真实暂停旋转没有到GEOS组")
				}
				r38HostCheckRotation(t, sample.Groups[0])
			}
			if kind != "plain" {
				if input.PRE2 == nil || input.PRE2.EmitterCount() != 1 {
					t.Fatal("实际旋转缺PRE2冻结消费者")
				}
				emitter, err := input.PRE2.Emitter(0)
				if err != nil {
					t.Fatal(err)
				}
				r38HostCheckPRE2Rotation(t, emitter.NodeWorld)
			}
			if kind == "mixed" {
				pub := doc.objects.get(object.ID).publication
				if pub == nil || pub.Info().VisualFrameMS != 500 {
					t.Fatal("真实mixed旋转未复用共同pub")
				}
				for node := uint32(0); node < 3; node++ {
					world, err := pub.NodeWorld(node)
					if err != nil {
						t.Fatal(err)
					}
					r38HostCheckRotation(t, world)
				}
			}
		}
	})
	t.Run("author_warm_cold_and_save_boundary", func(t *testing.T) {
		formal, previous := r38HostPrepared(t, "mixed")
		owner, tick := r36HostOwner(t)
		formal, document := r16BootstrapAuthorDocument(t, owner, formal, previous)
		original, err := os.ReadFile(document.State().SourcePath)
		if err != nil {
			t.Fatal(err)
		}
		p := r33RuntimePrepared(formal)
		doc, clock, _ := r36HostInstall(t, owner, tick, p)
		object := p.Scene.Objects[0]
		r37HostSeek(t, owner, tick, doc, clock, object, 500)
		before := doc.objects.get(object.ID).publication
		beforeWorld, err := before.NodeWorld(0)
		if err != nil {
			t.Fatal(err)
		}
		r38HostCheckRotation(t, beforeWorld)
		authors := document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})
		apply := func(change editdoc.ChangeSet) render.ModelFrameInput {
			t.Helper()
			delta, e := bridgeDelta(change, p, p.Scene.Revision)
			if e != nil {
				t.Fatal(e)
			}
			if e = owner.maintainEffects(context.Background(), doc, delta); e != nil {
				t.Fatal(e)
			}
			if e = clock.apply(delta); e != nil {
				t.Fatal(e)
			}
			updatePreparedMirror(p, change)
			p.Scene.Revision = change.Revision
			return r36HostStep(t, owner, tick, doc, clock, 0)
		}
		change, err := document.Apply(editdoc.Meta{CommandID: "r38-rotation-move", ExpectedRevision: document.State().Revision}, editdoc.Edit{Update: []editdoc.PlacementTransform{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Position: [3]float32{32, 0, 0}, Scale: [3]float32{1, 1, 1}}}})
		if err != nil {
			t.Fatal(err)
		}
		moved := apply(change)
		movedObject := p.Scene.Objects[0]
		movedSample := r36HostSample(t, doc, moved, movedObject)
		r38HostCheckRotation(t, movedSample.Groups[0])
		if math.Abs(float64(movedSample.Groups[0][9]-32)) > 1e-6 || movedObject.ModelSourceKey != object.ModelSourceKey || movedObject.Asset != object.Asset {
			t.Fatal("作者更新改变了旋转资源或未进入实际平移")
		}
		change, err = document.Undo(editdoc.Meta{CommandID: "r38-rotation-undo", ExpectedRevision: document.State().Revision})
		if err != nil {
			t.Fatal(err)
		}
		undone := apply(change)
		r38HostCheckRotation(t, r36HostSample(t, doc, undone, p.Scene.Objects[0]).Groups[0])
		if !reflect.DeepEqual(authors, document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})) {
			t.Fatal("旋转运行值进入了作者Undo正文")
		}
		accepted := doc.objects.get(object.ID).publication
		fresh, err := sceneimport.PrepareRecovery(context.Background(), document, formal)
		if err != nil {
			t.Fatal(err)
		}
		warm, err := owner.installEffects(context.Background(), r33RuntimePrepared(fresh), doc, nil)
		if err != nil || warm != doc {
			t.Fatal("新q的fresh同源暖恢复失败", err)
		}
		reframed := r36HostStep(t, owner, tick, doc, clock, 0)
		after := doc.objects.get(object.ID).publication
		if reframed.SampleSerial <= undone.SampleSerial || after.Info().LastPoseStamp != accepted.Info().LastPoseStamp || after.Info().VisualKey != accepted.Info().VisualKey {
			t.Fatal("暖恢复重新计算了已接纳旋转")
		}
		r38HostCheckRotation(t, r36HostSample(t, doc, reframed, p.Scene.Objects[0]).Groups[0])
		// 本子只核原图不写和冷装配；真实Save1／全成员审计／新PID由公开HTTP承担。
		afterArchive, err := os.ReadFile(document.State().SourcePath)
		if err != nil || !bytes.Equal(original, afterArchive) {
			t.Fatal("旋转／作者净Undo改写了原图", err)
		}
		cold, err := editdoc.Open(document.State().SourcePath, editdoc.OpenOptions{DocumentID: "r38-rotation-cold", WorkDir: t.TempDir(), BrushRules: &formal.Rules, Random: owner.random})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = cold.Close() })
		coldPrepared, err := sceneimport.PrepareWithProfile(context.Background(), cold, formal.GameDir, formal.EditorProfile, nil)
		if err != nil {
			t.Fatal(err)
		}
		coldDoc, err := owner.installEffects(context.Background(), r33RuntimePrepared(coldPrepared), doc, nil)
		if err != nil {
			t.Fatal(err)
		}
		coldInput := r37HostSeek(t, owner, tick, coldDoc, r33AppClock(t, coldPrepared), coldPrepared.Scene.Objects[0], 500)
		if coldDoc.docID == doc.docID || coldDoc.objects.get(coldPrepared.Scene.Objects[0].ID).publication == accepted {
			t.Fatal("冷装配搬运了旧实例pub")
		}
		r38HostCheckRotation(t, r36HostSample(t, coldDoc, coldInput, coldPrepared.Scene.Objects[0]).Groups[0])
		oldWorld, err := before.NodeWorld(0)
		if err != nil || oldWorld != beforeWorld {
			t.Fatal("新作者／暖冷发布改写了旧冻结旋转", err)
		}
	})
}
