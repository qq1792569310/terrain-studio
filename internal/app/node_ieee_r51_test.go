package app

import (
	"bytes"
	"context"
	"math"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 沿R46正式prepared链形成无KGRT的真实锁轴源，不从采样结果生成预期。
func r51HostPrepared(t *testing.T, flag string, bits uint32) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	source := `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,200}, } }
Textures 1 { Bitmap { Image "native.blp", } }
Materials 1 { Material { Layer { FilterMode Blend, Unshaded, static TextureID 0, static Alpha 1, } } }
Bone "root" { ObjectId 0, ` + flag + ` GeosetId Multiple, GeosetAnimId None, }
Geoset { Vertices 3 { {0,0,0},{32,0,0},{0,32,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, } TVertices 3 { {0,0},{1,0},{0,1}, } VertexGroup {0,0,0,} Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, } MaterialID 0, }
PivotPoints 1 { {0,0,0}, }`
	encoded, err := mdx.CompileMDL([]byte(source))
	if err != nil {
		t.Fatal("R51合法锁轴源编码失败", err)
	}
	parsed, err := mdx.ParseSource(encoded.Binary)
	if err != nil || len(parsed.Nodes) != 1 || parsed.Nodes[0].Flags&0x30 != bits || parsed.Nodes[0].Rotation != nil {
		t.Fatal("R51真实源未保锁轴或无KGRT资格", err)
	}
	prepared, document := r9AppPrepared(t, 0, false, func(files, _ map[string][]byte) {
		table := bytes.Replace(files[`doodads\doodads.slk`], []byte("C;X4;K\"pathTex\"\n"), []byte("C;X4;K\"pathTex\"\nC;X5;K\"shadow\"\n"), 1)
		files[`doodads\doodads.slk`] = append(table, []byte("C;X1;Y2;K\"R051\"\nC;X2;K\"r51\"\nC;X3;K1\nC;X4;K\"_\"\nC;X5;K0\n")...)
		files["r510.mdx"], files["native.tga"] = bytes.Clone(encoded.Binary), bytes.Clone(files["pixel.tga"])
		rows, e := doo.Parse(files["war3map.doo"])
		if e != nil {
			t.Fatal(e)
		}
		rows.Entries = nil
		for n := 0; n < 2; n++ {
			rows.Entries = append(rows.Entries, doo.Entry{TypeID: [4]byte{'R', '0', '5', '1'}, X: float32(n * 256), ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 255, ItemTable: -1, UniqueID: int32(n + 1)})
		}
		files["war3map.doo"], e = rows.Build()
		if e != nil {
			t.Fatal(e)
		}
	})
	if len(prepared.Scene.Objects) != 2 {
		t.Fatal("R51正式导入未形成两个真实DOO实例")
	}
	return r33RuntimePrepared(prepared), document
}

// 只驱动既有owner逻辑发布，View来自真实Camera.View，不伪造Renderer接纳或Present。
func r51HostPublish(t *testing.T, owner *ProcessRuntime, tick *uint32, doc *effectDocument, clock *playbackClock, view render.ViewState, ms int64) render.ModelFrameInput {
	t.Helper()
	now := time.Unix(400, 0).Add(time.Duration(ms) * time.Millisecond)
	*tick = uint32(ms)
	if err := owner.beginHostRound(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	if err := clock.advance(now, false); err != nil {
		t.Fatal(err)
	}
	input, _, err := owner.publishEffects(context.Background(), doc, clock, view, now)
	if err != nil {
		t.Fatal("R51合法相机／作者输入的逻辑pose发布失败", err)
	}
	return input
}

func r51HostPose(t *testing.T, doc *effectDocument, input render.ModelFrameInput, object render.Object, view render.ViewState) *mdx.NodePoseResult {
	t.Helper()
	result, err := input.NodePoses.ResolveNodePoseResult(object.ID, object.Asset, object.ModelSourceKey)
	if err != nil || result == nil {
		t.Fatal("R51缺同实例逻辑节点结果", err)
	}
	info := result.Info()
	if !info.Published || info.DocID != doc.docID || info.Revision != doc.revision || info.SampleSerial != input.SampleSerial || info.PosePublishSerial != input.PosePublishSerial || info.LastPoseStamp.CameraRevision != view.Revision || info.Camera != view.NativeCamera {
		t.Fatal("R51接纳pose的文档／事件／相机身份不符", info)
	}
	if _, err = result.NodeWorld(0); err != nil {
		t.Fatal("R51接纳后缺实际节点正文", err)
	}
	return result
}

func TestR51HostNodeNormalizationPublication(t *testing.T) {
	t.Run("legal_axis_camera_active_paused", func(t *testing.T) {
		for _, tc := range []struct {
			flag      string
			bits      uint32
			eye       [3]float64
			direction [3]float32
			paused    bool
		}{
			{"BillboardedLockX,", 0x10, [3]float64{-1200, 0, 0}, [3]float32{1, 0, 0}, false},
			{"BillboardedLockY,", 0x20, [3]float64{0, -1200, 0}, [3]float32{0, 1, 0}, true},
		} {
			prepared, _ := r51HostPrepared(t, tc.flag, tc.bits)
			owner, tick := r36HostOwner(t)
			doc, clock, before := r36HostInstall(t, owner, tick, prepared)
			r36HostControl(t, clock, PlaybackControl{Paused: &tc.paused})
			controller := &Controller{camera: Camera{Revision: 1, Eye: [3]float64{0, -1200, 1000}, FOV: 48 * math.Pi / 180, Near: 1, Far: 5000}, width: 320, height: 240, lifecycle: HostActive}
			camera := controller.camera
			camera.Eye = tc.eye
			if err := controller.SetCamera(camera); err != nil || controller.camera.Revision != 2 || !controller.cameraPending {
				t.Fatal("R51合法水平相机未形成真实新代", err)
			}
			view, err := controller.camera.View(controller.width, controller.height)
			if err != nil || view.NativeCamera.Direction != tc.direction {
				t.Fatal("R51水平相机未形成真实原坐标View", err)
			}
			input := r51HostPublish(t, owner, tick, doc, clock, view, 1)
			if input.SampleSerial <= before.SampleSerial || input.PosePublishSerial <= before.PosePublishSerial || clock.paused != tc.paused || doc.lastBundle.input.SampleSerial != input.SampleSerial {
				t.Fatal("R51正常／paused相机未接纳新逻辑pose")
			}
			r51HostPose(t, doc, input, prepared.Scene.Objects[0], view)
			if !controller.cameraPending {
				t.Fatal("R51逻辑测试不能冒Renderer已消费相机pending")
			}
		}
	})
	t.Run("zero_scale_author_new_pose", func(t *testing.T) {
		prepared, previous := r51HostPrepared(t, "BillboardedLockX,", 0x10)
		owner, tick := r36HostOwner(t)
		prepared, document := r16BootstrapAuthorDocument(t, owner, prepared, previous)
		prepared = r33RuntimePrepared(prepared)
		doc, clock, before := r36HostInstall(t, owner, tick, prepared)
		paused := true
		r36HostControl(t, clock, PlaybackControl{Paused: &paused})
		object := prepared.Scene.Objects[0]
		handle := editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}
		placement, ok := document.Placement(handle)
		if !ok {
			t.Fatal("R51缺正式作者句柄")
		}
		change, err := document.Apply(editdoc.Meta{CommandID: "r51-zero-scale", ExpectedRevision: document.State().Revision}, editdoc.Edit{Update: []editdoc.PlacementTransform{{Handle: handle, Position: placement.Position, Angle: placement.Angle, Scale: [3]float32{0, 1, 1}}}})
		if err != nil {
			t.Fatal("R51有限零scale作者事务被拒", err)
		}
		delta, err := bridgeDelta(change, prepared, prepared.Scene.Revision)
		if err != nil {
			t.Fatal(err)
		}
		if err = owner.maintainEffects(context.Background(), doc, delta); err != nil {
			t.Fatal(err)
		}
		if err = clock.apply(delta); err != nil {
			t.Fatal(err)
		}
		updatePreparedMirror(prepared, change)
		prepared.Scene.Revision = change.Revision
		view := r13EffectView(t)
		input := r51HostPublish(t, owner, tick, doc, clock, view, 1)
		result := r51HostPose(t, doc, input, object, view)
		after, exists := document.Placement(handle)
		if !exists || after.Scale != ([3]float32{0, 1, 1}) || result.Info().InstanceWorld[0] != 0 || input.SampleSerial <= before.SampleSerial || input.PosePublishSerial <= before.PosePublishSerial || doc.revision != change.Revision {
			t.Fatal("R51有限零scale作者没有进入接纳后的新pose")
		}
	})
}
