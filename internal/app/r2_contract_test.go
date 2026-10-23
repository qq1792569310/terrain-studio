package app

import (
	"bytes"
	"math"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func r2BridgePrepared() (*sceneimport.Prepared, editdoc.Placement, editdoc.Placement) {
	profile := sceneimport.Profile{TypeID: [4]byte{'T', 'E', 'S', 'T'}, Kind: "destructible", Ready: true, Editable: true, DefinitionScale: 1, Asset: render.AssetKey{1}, ShadowMask: render.AssetKey{2}}
	p := &sceneimport.Prepared{Scene: render.InitialScene{DocID: "doc"}, Terrain: editdoc.TerrainSeed{Width: 3, Height: 3, GroundIDs: [][4]byte{{'T', '0', '0', '0'}, {'T', '0', '0', '1'}, {'T', '0', '0', '2'}}}, GroundBytes: make([]byte, 63), Profiles: []sceneimport.Profile{profile}, Placements: map[editdoc.Handle]editdoc.Placement{}}
	a := editdoc.Placement{Handle: editdoc.Handle{Slot: 7, Generation: 2}, TypeID: profile.TypeID, Life: 100, Flags: 6, Scale: [3]float32{1, 1, 1}}
	b := a
	b.Handle.Slot = 8
	b.Position = [3]float32{32, 64, 96}
	p.Placements[a.Handle] = a
	p.Placements[b.Handle] = b
	return p, a, b
}

func TestR2ControllerRuntimeAngleAndExplicitGUIRotation(t *testing.T) {
	p, original, _ := r2BridgePrepared()
	original.Angle, original.RuntimeAngle = 1, math.Float32frombits(0x3c8efa36)
	p.Placements[original.Handle] = original
	for _, tool := range []string{"move", "scale"} {
		transform, err := placementTransform(original, tool, [3]float64{9, 10, 11}, false)
		if err != nil || transform.Angle != original.Angle || transform.SetAngle {
			t.Fatal("移动/缩放把冷raw角隐式改成热弧度", tool, err)
		}
	}
	for _, reverse := range []bool{false, true} {
		transform, err := placementTransform(original, "rotate", [3]float64{}, reverse)
		want := .279252680
		if reverse {
			want = -.244346095
		}
		if err != nil || !transform.SetAngle || math.Abs(float64(transform.Angle)-want) > 1e-6 {
			t.Fatal("GUI旋转未从当前运行角增加有符号15度", err)
		}
	}
	// A显式SetAngle可只改运行态而保raw=1；不能因DOO净差为0吞掉渲染/历史事件。
	after := original
	after.RuntimeAngle = 1
	d := editdoc.ChangeSet{DocID: "doc", BaseRevision: 1, Revision: 2, Updated: []editdoc.PlacementChange{{Before: original, After: after}}, PlacementEvents: []editdoc.PlacementEvent{{Kind: editdoc.PlacementEventUpdate, Handle: original.Handle}}}
	out, err := bridgeDelta(d, p, 1)
	if err != nil || len(out.Updated) != 1 || out.Updated[0].ChangeMask != render.ObjectChangeRotation || out.Updated[0].Before.World == out.Updated[0].After.World {
		t.Fatal("同raw运行角变更未发布，或误重挂bitmap", err)
	}
	updatePreparedMirror(p, d)
	undo := editdoc.ChangeSet{DocID: "doc", BaseRevision: 2, Revision: 3, Updated: []editdoc.PlacementChange{{Before: after, After: original}}, PlacementEvents: d.PlacementEvents}
	reversed, err := bridgeDelta(undo, p, 2)
	if err != nil || reversed.Updated[0].After.World != out.Updated[0].Before.World || reversed.Updated[0].ChangeMask != render.ObjectChangeRotation {
		t.Fatal("Undo未使用历史保存的权威运行角", err)
	}
	rawOnly := original
	rawOnly.Angle = original.RuntimeAngle
	beforeObject := sceneimport.ObjectFor(original, p.Profiles[0])
	if objectChangeMask(editdoc.PlacementChange{Before: original, After: rawOnly}, beforeObject, sceneimport.ObjectFor(rawOnly, p.Profiles[0])) != 0 {
		t.Fatal("仅作者编码变化被误当实际运行姿态变化")
	}
}

func TestR2ControllerOrderedObjectEventsAndZOnlyShadowChange(t *testing.T) {
	p, a, b := r2BridgePrepared()
	added := a
	added.Handle.Slot = 9
	after := b
	after.Position[2] += 32
	d := editdoc.ChangeSet{DocID: "doc", BaseRevision: 1, Revision: 2, Removed: []editdoc.Placement{a}, Added: []editdoc.Placement{added}, Updated: []editdoc.PlacementChange{{Before: b, After: after}}, PlacementEvents: []editdoc.PlacementEvent{{Kind: editdoc.PlacementEventUpdate, Handle: b.Handle}, {Kind: editdoc.PlacementEventRemove, Handle: a.Handle}, {Kind: editdoc.PlacementEventAdd, Handle: added.Handle}}}
	out, err := bridgeDelta(d, p, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.ObjectEvents) != 3 || out.ObjectEvents[0].Kind != render.ObjectEventUpdate || out.ObjectEvents[0].ID.Slot != 8 || out.ObjectEvents[1].ID.Slot != 7 || out.ObjectEvents[2].ID.Slot != 9 {
		t.Fatal("事务序被分组或map排序，饱和运算会改变")
	}
	if out.Updated[0].ChangeMask != render.ObjectChangePosition || out.Updated[0].After.World[13] != 128 || out.Updated[0].After.ShadowMask != (render.AssetKey{2}) {
		t.Fatal("同XY仅Z改变被当无需卸挂或丢失影子")
	}
	if p.Placements[b.Handle] != b {
		t.Fatal("桥接提前改了权威镜像")
	}
	for name, events := range map[string][]editdoc.PlacementEvent{
		"缺失":          nil,
		"漏项":          d.PlacementEvents[:2],
		"重复":          {d.PlacementEvents[0], d.PlacementEvents[0], d.PlacementEvents[2]},
		"错种类":         {{Kind: editdoc.PlacementEventRemove, Handle: b.Handle}, d.PlacementEvents[1], d.PlacementEvents[2]},
		"错generation": {{Kind: editdoc.PlacementEventUpdate, Handle: editdoc.Handle{Slot: 8, Generation: 3}}, d.PlacementEvents[1], d.PlacementEvents[2]},
	} {
		t.Run(name, func(t *testing.T) {
			bad := d
			bad.PlacementEvents = events
			if _, err := bridgeDelta(bad, p, 1); err == nil {
				t.Fatal("不完整影子事件被猜测补序")
			}
		})
	}
	rotation := b
	rotation.Angle = .5
	rotation.RuntimeAngle = .5
	rotation.Scale[0] = 2
	d = editdoc.ChangeSet{DocID: "doc", BaseRevision: 1, Revision: 2, Updated: []editdoc.PlacementChange{{Before: b, After: rotation}}, PlacementEvents: []editdoc.PlacementEvent{{Kind: editdoc.PlacementEventUpdate, Handle: b.Handle}}}
	out, err = bridgeDelta(d, p, 1)
	if err != nil || out.Updated[0].ChangeMask != render.ObjectChangeRotation|render.ObjectChangeScale {
		t.Fatal("纯角度/比例被误当bitmap位置重挂", err)
	}
}

func TestR2ControllerTexturePatchPreservesOpaqueBitsAndCPUPathingDomain(t *testing.T) {
	p, _, _ := r2BridgePrepared()
	before := [7]byte{0, 0xe0, 3, 4, 0x80, 0xa3, 0x22}
	after := before
	after[4] = 0x82
	after[5] = 0xbf
	copy(p.GroundBytes[4*7:], before[:])
	d := editdoc.ChangeSet{DocID: "doc", BaseRevision: 1, Revision: 2, Points: []editdoc.TerrainPointChange{{X: 1, Y: 1, Before: before, After: after}}, DirtyChunks: []editdoc.DirtyChunk{{X: 0, Y: 0, Mask: editdoc.DirtyGroundMaterial | editdoc.DirtyPathing}}, Pathing: []editdoc.PathingChange{{X: 4, Y: 5, Before: 2, After: 8}}}
	out, err := bridgeDelta(d, p, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Terrain) != 1 || out.Terrain[0].After != after || len(out.Dirty) != 1 || out.Dirty[0].Mask != render.DirtyGroundMaterial {
		t.Fatal("7B纹理净证丢失，或CPU Pathing尾位冒成GPU Normals")
	}
	if !bytes.Equal(p.GroundBytes[4*7:5*7], before[:]) {
		t.Fatal("失败前镜像已被改写")
	}
	for _, change := range []func(*editdoc.TerrainPointChange){
		func(v *editdoc.TerrainPointChange) { v.After[4] |= 0x40 },
		func(v *editdoc.TerrainPointChange) { v.After[5] ^= 0x20 },
		func(v *editdoc.TerrainPointChange) { v.After[6]++ },
		func(v *editdoc.TerrainPointChange) { v.After[4] = 0x8f },
	} {
		bad := d
		bad.Points = append([]editdoc.TerrainPointChange(nil), d.Points...)
		change(&bad.Points[0])
		if _, err := bridgeDelta(bad, p, 1); err == nil {
			t.Fatal("未支持作者位或palette外索引被接受")
		}
	}
	d.DirtyChunks[0].Mask = editdoc.DirtyPathing
	if out, err = bridgeDelta(d, p, 1); err != nil || len(out.Dirty) != 0 {
		t.Fatal("纯CPU派生块被转成空GPU脏块")
	}
}

func TestR2ControllerTexturePayloadAndPathingResultsOwnTheirBodies(t *testing.T) {
	texture := editdoc.TextureBrush{GroundID: [4]byte{'T', '0', '0', '1'}, Variation: -1}
	begin := editdoc.BrushBegin{StrokeID: "stroke", Tool: editdoc.BrushTexture, Texture: &texture}
	cmd := Command{Action: "brush.begin", BrushBegin: &begin}
	if err := cloneBrushCommand(&cmd); err != nil {
		t.Fatal(err)
	}
	texture.GroundID[0] = 'X'
	texture.Variation = 31
	if cmd.BrushBegin.Texture.GroundID[0] != 'T' || cmd.BrushBegin.Texture.Variation != -1 {
		t.Fatal("worker借用客户端纹理参数")
	}
	d := editdoc.ChangeSet{Pathing: []editdoc.PathingChange{{X: 3, Y: 4, Before: 1, After: 2}}, PlacementEvents: []editdoc.PlacementEvent{{Kind: editdoc.PlacementEventAdd, Handle: editdoc.Handle{Slot: 9, Generation: 1}}}}
	copy := cloneDelta(d)
	d.Pathing[0].After = 9
	d.PlacementEvents[0].Handle.Slot = 99
	if copy.Pathing[0].After != 2 || copy.PlacementEvents[0].Handle.Slot != 9 || deltaSize(copy) != 2 {
		t.Fatal("观察结果借用大delta或摘要预算漏算新正文")
	}
}

func TestR2ControllerTextureSelectionKeepsBrushAndRejectsOutOfPalette(t *testing.T) {
	p, _, _ := r2BridgePrepared()
	c := &Controller{prepared: p, brush: BrushSettings{Size: 6, Shape: editdoc.BrushSquare, TextureVariation: -1}}
	id := p.Terrain.GroundIDs[1]
	if err := c.SetTexture(id, 31); err != nil {
		t.Fatal(err)
	}
	if c.tool != "texture" || c.brush.Size != 6 || c.brush.Shape != editdoc.BrushSquare || c.brush.GroundID != id || c.brush.TextureVariation != 31 {
		t.Fatal("纹理选择重置了笔刷或绑定不完整")
	}
	if err := c.SetBrush(3, editdoc.BrushCircle); err != nil || c.brush.GroundID != id || c.brush.TextureVariation != 31 {
		t.Fatal("改变形状/大小丢掉纹理配置")
	}
	before := c.brush
	for _, request := range []struct {
		id        [4]byte
		variation int32
	}{{[4]byte{'X', 'X', 'X', 'X'}, 0}, {id, 32}, {id, -2}} {
		if c.SetTexture(request.id, request.variation) == nil || c.brush != before {
			t.Fatal("非法选择改变了已接纳设置")
		}
	}
	// 原作者位比较采用bit，不把-0替换为+0后再猜位置是否变化。
	a := editdoc.Placement{Position: [3]float32{0, 0, float32(math.Copysign(0, -1))}}
	b := a
	b.Position[2] = 0
	if objectChangeMask(editdoc.PlacementChange{Before: a, After: b}, render.Object{}, render.Object{}) != render.ObjectChangePosition {
		t.Fatal("作者Z的floatbits净差被矩阵比较吞掉")
	}
}
