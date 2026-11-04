package render

import (
	"bytes"
	"encoding/binary"
	"math"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR101FXLocalLightOwnershipAndFreeze(t *testing.T) {
	t.Run("View逆只取冻结矩阵", func(t *testing.T) {
		view := [16]float32{1: -1, 4: 1, 10: 1, 12: 23, 13: 17, 14: -131, 15: 1}
		want := [16]float32{1: 1, 4: -1, 10: 1, 12: 17, 13: -23, 14: 131, 15: 1}
		if got := fxInverseView(view); got != want {
			t.Fatal("正交桥旋转/平移不等独立原点", got, want)
		}
		body := encodeFXView(want)
		if len(body) != 64 {
			t.Fatal("每页逆View必须恰64B")
		}
		for i, value := range want {
			if binary.LittleEndian.Uint32(body[i*4:]) != math.Float32bits(value) {
				t.Fatal("冻结矩阵字流不同", i)
			}
		}
	})

	t.Run("真实两族继承owner与旧包", func(t *testing.T) {
		scene := testScene(9)
		body := r16Source(false, true, 2)
		// 第一RIBB层受光、第二层保Unshaded；PRE2受光且旧粒子在WORLD域保出生位置。
		body = strings.Replace(body, "FilterMode Blend, Unshaded, TwoSided,", "FilterMode Blend, TwoSided,", 1)
		body = strings.Replace(body, "Unshaded, ModelSpace,", "", 1)
		body = strings.Replace(body, "PivotPoints 2 {{0,0,0},{0,0,0},}", "PivotPoints 2 {{0,0,0},{768,0,0},}", 1)
		asset := R16TestAsset(t, []byte(body), mdx.ClassicTextMDL, 201, false, true)
		scene.Models = []ModelAsset{asset}
		world := identity()
		world[12] = 32
		scene.Objects = []Object{{ID: ObjectID{1, 1}, Asset: asset.Key, ModelSourceKey: asset.SourceKey, World: world, Appearance: classicFixtureAppearance()}}
		scene.Environment.Unit.Directional = []DirectionalLight{{Direction: [3]float32{0, -1, 0}}, {Direction: [3]float32{0, -1, 0}}}
		rt := R16TestNewRuntime(t, scene.DocID, scene.Models, []uint64{101})
		for i, x := range []float32{-96, -32, 32} {
			pose := identity()
			pose[12] = x
			rt.Publish(t, 101, pose, classicFixtureCamera(), 1, uint32(1000+i*500), uint32(3000+i*500))
		}
		r, resources := r4Open(t, scene)
		defer r.Close()
		lights := make([]LocalLight, 9)
		for i := range lights {
			x := float32(32)
			if i >= 6 {
				x = 800
			}
			lights[i] = LocalLight{Point: true, Vector: [3]float32{x, 100, 0}, Diffuse: [3]float32{0, .5, 0}, Intensity: 1}
		}
		capture := func(local []LocalLight) rendering.SceneFramePacket {
			in := rt.Input(t, r)
			in.LocalLights = local
			if err := r.PrepareModelFrame(in); err != nil {
				t.Fatal(err)
			}
			return r5Packet(t, r)
		}
		packet := capture(lights)
		defer packet.Lease.Release()
		frame := r.modelFrame
		if len(frame.pre2.draws) != 1 || len(frame.pre2.draws[0].indices) == 0 || len(frame.ribbon.models[derivedModelKey{101, 1}].draws) != 1 {
			t.Fatal("合法联合runtime未到实际两族draw")
		}
		pre2 := frame.pre2.draws[0]
		ribbon := frame.ribbon.models[derivedModelKey{101, 1}].draws[0]
		if len(ribbon.indices) == 0 || pre2.lightSlots.count != 6 || ribbon.lightSlots != pre2.lightSlots || pre2.lightSlots.packed != ([4]uint32{0x00010000, 0x00030002, 0x00050004, 0}) {
			t.Fatal("纯FX未按同属owner的Unit六槽冻结", pre2.lightSlots, ribbon.lightSlots)
		}
		pre2Runs, litRibbon, unlitRibbon := 0, 0, 0
		for _, run := range packet.Passes[0].Runs {
			push := packet.Passes[0].Push[run.PushOffset : run.PushOffset+run.PushBytes]
			if run.PushBytes == 112 {
				pre2Runs++
				if binary.LittleEndian.Uint32(push[72:]) != 6 || binary.LittleEndian.Uint32(push[96:]) != 0x00010000 {
					t.Fatal("PRE2真push未携冻结槽")
				}
			} else if run.PushBytes == 48 {
				if binary.LittleEndian.Uint32(push[12:]) == 0 {
					litRibbon++
					if binary.LittleEndian.Uint32(push[24:]) != 6 || binary.LittleEndian.Uint32(push[32:]) != 0x00010000 {
						t.Fatal("RIBB受光层真push无槽")
					}
				} else {
					unlitRibbon++
					if binary.LittleEndian.Uint32(push[24:]) != 0 {
						t.Fatal("RIBB Unshaded层误继承局部灯")
					}
				}
			}
		}
		if pre2Runs != 1 || litRibbon == 0 || unlitRibbon == 0 {
			t.Fatal("未走实际P2/RIBB分层pipeline", pre2Runs, litRibbon, unlitRibbon)
		}
		page := packet.Lease.(*modelPageLease).page
		if !page.fxView.Valid() {
			t.Fatal("PRE2无自有逆View资源")
		}
		var inverse []byte
		for _, upload := range packet.Uploads {
			if upload.Target.Resource == page.fxView {
				inverse = upload.Source
			}
		}
		if !bytes.Equal(inverse, encodeFXView(fxInverseView(r.view.View))) {
			t.Fatal("真实包没有独立冻结的64B逆View")
		}
		oldPush := append([]byte(nil), packet.Passes[0].Push...)
		oldInverse := append([]byte(nil), inverse...)
		oldVertices := append([]rendering.Vertex(nil), pre2.vertices...)
		oldHash := frame.hash
		oldGeometry := make(map[rendering.SceneResourceRef]fakeGeometry)
		for _, run := range packet.Passes[0].Runs {
			if g, ok := resources.geometry[run.Geometry]; ok {
				oldGeometry[run.Geometry] = fakeGeometry{append([]rendering.Vertex(nil), g.vertices...), append([]uint32(nil), g.indices...)}
			}
		}
		changed := scene.Objects[0]
		changed.World[12] = 800
		if err := r.Apply(ChangeSet{DocID: scene.DocID, BaseRevision: 1, Revision: 2, Upsert: []Object{changed}}); err != nil {
			t.Fatal(err)
		}
		R16TestPublishFor(t, rt, r, 101, changed.World, 2000, 4000)
		next := capture(lights)
		defer next.Lease.Release()
		current := r.modelFrame.pre2.draws[0]
		if !reflect.DeepEqual(oldVertices, current.vertices) || current.lightSlots.packed != ([4]uint32{0x00070006, 8, 0x00020001, 0}) || r.modelFrame.hash == oldHash {
			t.Fatal("WORLD旧粒子相同而owner换灯未进入主帧身份", current.lightSlots)
		}
		without := capture(nil)
		defer without.Lease.Release()
		if r.modelFrame.pre2.draws[0].lightSlots.count != 0 {
			t.Fatal("无灯帧残留旧槽")
		}
		environment := r.scene.environment
		environment.Revision++
		environment.LightingEnabled = false
		if err := r.SetEnvironment(environment); err != nil {
			t.Fatal(err)
		}
		disabled := capture(lights)
		defer disabled.Lease.Release()
		for _, run := range disabled.Passes[0].Runs {
			if run.PushBytes != 112 && run.PushBytes != 48 {
				continue
			}
			push := disabled.Passes[0].Push[run.PushOffset : run.PushOffset+run.PushBytes]
			offset := 72
			if run.PushBytes == 48 {
				offset = 24
			}
			if binary.LittleEndian.Uint32(push[offset:]) != 0 {
				t.Fatal("Lighting关后仍有FX局部灯数")
			}
		}
		if !bytes.Equal(oldPush, packet.Passes[0].Push) || !bytes.Equal(oldInverse, inverse) {
			t.Fatal("新帧覆盖旧push或逆View上传")
		}
		for ref, old := range oldGeometry {
			if !reflect.DeepEqual(old, resources.geometry[ref]) {
				t.Fatal("新帧覆盖旧flight几何")
			}
		}
	})
}
