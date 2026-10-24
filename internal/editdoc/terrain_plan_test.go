package editdoc

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

func r10PlanInput(d *Document, before *cliff.State, raw []byte, p *TerrainPlan) cliff.UpdateInput {
	points := make([][7]byte, len(raw)/7)
	for i := range points {
		copy(points[i][:], raw[i*7:i*7+7])
	}
	in := cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: before.Info().GroundStamp, Ground: d.terrainRuntime.rules.Height.Ground(), View: water.GroundView{Width: uint32(d.terrain.Width), Height: uint32(d.terrain.Height), Points: points, Patch: map[uint32][7]byte{}, Deformation: water.GroundDeformationInactive}}, Next: p.AfterSurface().Info().GroundStamp, Changes: append([]cliff.PointChange(nil), p.changes...), Limits: cliff.Limits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20}}
	for _, c := range p.changes {
		in.Before.View.Patch[uint32(c.Index)] = c.After
	}
	return in
}
func TestR10TerrainPlanBindingAndAuthorAhead(t *testing.T) {
	d := r10Fixture(t, 17, 17, 8192, false)
	t.Run("可选笔刷正文保原名并省略nil", func(t *testing.T) {
		texture := &TextureBrush{GroundID: [4]byte{'L', 'd', 'r', 't'}, Variation: -1}
		wall := &CliffBrush{CliffID: [4]byte{'C', 'L', 'd', 'i'}, Operation: CliffLowerTwo}
		for _, tc := range []struct {
			name    string
			tool    BrushTool
			texture *TextureBrush
			cliff   *CliffBrush
		}{
			{"height", BrushRaise, nil, nil},
			{"texture", BrushTexture, texture, nil},
			{"cliff", BrushCliff, nil, wall},
			{"显式混合仍保两正文", BrushCliff, texture, wall},
		} {
			begin := BrushBegin{StrokeID: tc.name, Tool: tc.tool, Size: 1, Shape: BrushSquare, RulesID: d.brushRules.ID, Texture: tc.texture, Cliff: tc.cliff}
			body, e := json.Marshal(begin)
			if e != nil {
				t.Fatal(e)
			}
			var fields map[string]json.RawMessage
			if e = json.Unmarshal(body, &fields); e != nil {
				t.Fatal(e)
			}
			for _, optional := range []struct {
				name string
				on   bool
				body any
			}{{"Texture", tc.texture != nil, tc.texture}, {"Cliff", tc.cliff != nil, tc.cliff}} {
				got, present := fields[optional.name]
				if present != optional.on {
					t.Fatalf("%s/%s字段存在性不符：%s", tc.name, optional.name, body)
				}
				if optional.on {
					want, e := json.Marshal(optional.body)
					if e != nil || !bytes.Equal(got, want) || bytes.Equal(got, []byte("null")) {
						t.Fatalf("%s/%s非空正文或原字段名改变：%s", tc.name, optional.name, body)
					}
				}
			}
			if _, ok := fields["StrokeID"]; !ok {
				t.Fatal("原笔刷字段名改变")
			}
			if tc.texture != nil && tc.cliff != nil {
				if _, e := d.BeginBrush(command(d, "mixed-begin"), begin); !errors.Is(e, ErrInvalidEdit) {
					t.Fatal("显式混合正文被作者接纳", e)
				}
			}
		}
	})
	rulesID := d.brushRules.ID
	before := d.terrainRuntime.surface
	beforeBlight := d.terrainRuntime.blight
	raw := r8Points(t, d)
	catalog := d.terrainRuntime.catalog.Info().Key
	if _, e := d.TerrainRuntime(d.id, 0); !errors.Is(e, ErrRevisionConflict) {
		t.Fatal("0版本捕获被接受")
	}
	if _, e := d.TerrainRuntime("other", 1); !errors.Is(e, ErrRevisionConflict) {
		t.Fatal("跨Doc捕获被接受")
	}
	r10Begin(t, d, "ahead", CliffRaiseOne, 1)
	r := r10Stamp(t, d, "ahead", 1, 8, 8)
	p := r.Change.Terrain
	endOK(t, d, "ahead", 1, false)
	in := r10PlanInput(d, before, raw, p)
	if e := p.Validate(before.Clone(), beforeBlight.Clone(), in, catalog); e != nil {
		t.Fatal("同源等价不可变before被按指针拒绝", e)
	}
	if d.brushRules.ID != rulesID || p.Info().Kind != TerrainPlanTopology || p.Info().BeforeSurfaceKey != before.Info().Key || p.Info().SurfaceCost.OwnedBytes != p.AfterSurface().Cost().OwnedBytes {
		t.Fatal("冷规则ID/元数据预算漂移")
	}
	// 作者先行第二笔；第一Plan与持有旧before都保持，renderer可晚到。
	changed := applyOK(t, d, "old-height", Edit{Height: []HeightEdit{{Rect: [4]int{14, 14, 14, 14}, DeltaRaw: 256}}})
	if changed.Terrain == nil || changed.Terrain.Info().Kind != TerrainPlanHeightMaterial || changed.Terrain.Info().BeforeSurfaceKey != p.AfterSurface().Info().Key {
		t.Fatal("旧height未推进同一运行分支")
	}
	if e := p.Validate(before, beforeBlight, in, catalog); e != nil {
		t.Fatal("作者领先使held Plan失效", e)
	}
	bad := in
	bad.Before.View.Patch = map[uint32][7]byte{}
	if e := p.Validate(before, beforeBlight, bad, catalog); e == nil {
		t.Fatal("缺完整overlay被接纳")
	}
	if e := p.Validate(changed.Terrain.AfterSurface(), changed.Terrain.AfterBlight(), in, catalog); e == nil {
		t.Fatal("错几何前驱被接纳")
	}
	got, e := d.TerrainRuntime(d.id, d.revision)
	if e != nil || got.Surface != changed.Terrain.AfterSurface() || got.Blight != changed.Terrain.AfterBlight() || got.Catalog != d.terrainRuntime.catalog {
		t.Fatal("恢复捕获拼接跨边界体", e)
	}
	stop := errors.New("同步停止")
	if e := p.QualificationPoints(func(cliff.PointID) error { return stop }); !errors.Is(e, stop) {
		t.Fatal("资格callback错误没原样返回")
	}
	if e := p.QualificationCells(nil); !errors.Is(e, ErrInvalidEdit) {
		t.Fatal("nil回调不拒绝")
	}
	last := cliff.PointID(0)
	n := 0
	if e = p.QualificationPoints(func(q cliff.PointID) error {
		if n > 0 && q <= last {
			t.Fatal("资格非有序唯一")
		}
		last = q
		n++
		return nil
	}); e != nil || n == 0 {
		t.Fatal("完整资格缺失", e)
	}
	oldStamp := d.terrainRuntime.surface.Info().GroundStamp
	object := applyOK(t, d, "object", Edit{Add: []PlacementSpec{{TypeID: [4]byte{'Z', 'P', 'f', 'w'}, Variation: 3, Position: [3]float32{768, 768, 0}, Scale: [3]float32{1, 1, 1}, Flags: 2, Life: 255}}})
	if object.Terrain == nil || object.Noop || object.Terrain.Info().Kind != TerrainPlanStampOnly || object.Terrain.AfterSurface().Info().GroundStamp.Revision != oldStamp.Revision+1 || len(object.Terrain.SurfacePatch().Touched) != 0 || object.Terrain.Info().RandomDraws != 0 {
		t.Fatal("对象StampOnly未推进真实版本")
	}
	// Close解除Doc私有根，持有旧Plan/State的消费者仍能读取原不可变正文。
	heldSurface, heldBlight := object.Terrain.AfterSurface(), object.Terrain.AfterBlight()
	heldSurfaceInfo, heldBlightInfo := heldSurface.Info(), heldBlight.Info()
	heldChunks, e := heldSurface.ExportChunks([]cliff.ChunkID{5})
	if e != nil {
		t.Fatal(e)
	}
	closedRevision := d.revision
	if e = d.Close(); e != nil || !d.State().Closed || d.terrainRuntime != nil {
		t.Fatal("Close未解除Doc私有运行体根", e)
	}
	if _, e = d.TerrainRuntime(d.id, closedRevision); !errors.Is(e, ErrClosed) {
		t.Fatal("关闭Doc仍允许运行体查询", e)
	}
	afterClose, e := heldSurface.ExportChunks([]cliff.ChunkID{5})
	if e != nil || !reflect.DeepEqual(heldChunks, afterClose) || !reflect.DeepEqual(heldSurfaceInfo, heldSurface.Info()) || !reflect.DeepEqual(heldBlightInfo, heldBlight.Info()) {
		t.Fatal("解除Doc根破坏已发布不可变State", e)
	}
	if e = p.Validate(before, beforeBlight, in, catalog); e != nil {
		t.Fatal("Close破坏先前已发布Plan", e)
	}
}
func TestR10TerrainPlanNoopMaintenanceAndHistory(t *testing.T) {
	v := r10ReferenceCases[4]
	d := r10Fixture(t, 9, 9, 8192, true, r10Decode(t, v.before))
	applyOK(t, d, "hot+", Edit{Height: []HeightEdit{{Rect: [4]int{6, 6, 6, 6}, DeltaRaw: 1}}})
	applyOK(t, d, "hot-", Edit{Height: []HeightEdit{{Rect: [4]int{6, 6, 6, 6}, DeltaRaw: -1}}})
	held := d.terrainRuntime.surface
	before := r8Points(t, d)
	entries := len(d.history)
	r10Begin(t, d, "native-zero", CliffFlatten, 2)
	m := command(d, "maintained")
	q := BrushStamp{StrokeID: "native-zero", Sequence: 1, World: pointWorld(d, 3, 3)}
	r, e := d.StampBrush(m, q)
	if e != nil {
		t.Fatal(e)
	}
	p := r.Change.Terrain
	if !r.Change.Noop || d.revision != 3 || p == nil || !p.Info().NativeMaintenance || p.Info().RandomDraws != 81 || !bytes.Equal(before, r8Points(t, d)) || !reflect.DeepEqual(p.SurfacePatch().NativeVisits, []cliff.ChunkID{0, 1, 2, 3}) || r8PeekRandom(t, d.random) != 12623 {
		t.Fatal("真实同rev维护被当净空丢弃")
	}
	endOK(t, d, "native-zero", 1, false)
	if len(d.history) != entries {
		t.Fatal("净空维护造空历史")
	}
	replay, e := d.StampBrush(m, q)
	if e != nil || !replay.Change.Replayed || replay.Change.Terrain != nil || r8PeekRandom(t, d.random) != 12623 {
		t.Fatal("memo持计划或重演随机", e)
	}
	if held.Info().GroundStamp.Revision != 3 {
		t.Fatal("旧checkpoint被改")
	}
	// 历史不持Plan；真正Undo/Redo只恢复保存净作者差并产生新派生计划。
	d2 := r10Fixture(t, 17, 17, 8192, false)
	original := r8Points(t, d2)
	r10Begin(t, d2, "history", CliffRaiseOne, 1)
	paint := r10Stamp(t, d2, "history", 1, 8, 8)
	endOK(t, d2, "history", 1, false)
	phase := r8PeekRandom(t, d2.random)
	undo, e := d2.Undo(command(d2, "undo"))
	if e != nil || undo.Terrain == nil || undo.Terrain.Info().Kind != TerrainPlanTopology || !bytes.Equal(original, r8Points(t, d2)) {
		t.Fatal("拓扑Undo未还完整作者", e)
	}
	redo, e := d2.Redo(command(d2, "redo"))
	if e != nil || redo.Terrain == nil || r8PeekRandom(t, d2.random) != phase || redo.Terrain.AfterSurface().Info().SlotCount != paint.Change.Terrain.AfterSurface().Info().SlotCount {
		t.Fatal("Redo重抽或丢新槽", e)
	}
	// 旧规则严格写域保持；不能借TopologyPlan放宽直接height的保留位。
	old := d2.pointValue(144)
	if old[1]&0xc0 != 0 {
		t.Fatal("V01保留位夹具错误")
	}
	if _, e := d2.TerrainRuntime(d2.id, d2.revision-1); !errors.Is(e, ErrRevisionConflict) {
		t.Fatal("旧版本捕获不拒绝")
	}
}
