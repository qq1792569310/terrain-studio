package special

import (
	"errors"
	"reflect"
	"testing"
)

func r10Layers(t *testing.T, in Input) (*Definition, *LayerState) {
	t.Helper()
	d, e := Compile(in)
	if e != nil {
		t.Fatal(e)
	}
	s, e := CompileLayerState(LayerInput{Definition: d, Width: in.Identity.Width, Height: in.Identity.Height, Point: func(q uint32) ([7]byte, error) { return in.Points[q], nil }, Limits: LayerLimits{MaxValidationPoints: 1 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	return d, s
}
func TestR10SpecialLayerPreservationAndDeletionGate(t *testing.T) {
	in := r9Input(t, 8, 8, 3, 2, 0, 2)
	in.Records = append(in.Records, in.Records[0])
	in.Footprints = append(in.Footprints, in.Footprints[0])
	d, s := r10Layers(t, in)
	after := append([][7]byte(nil), in.Points...)
	var changes []LayerChange
	// 原完整层检域x3..5/y2..4连同原点同幅迁层，raw/冷variation和原序不变。
	for x := 3; x <= 5; x++ {
		for y := 2; y <= 4; y++ {
			q := uint32(y*9 + x)
			before := after[q]
			after[q][6] = 3
			changes = append(changes, LayerChange{q, before, after[q]})
		}
	}
	p, e := PreserveLayers(s, LayerUpdate{Changes: changes, Point: func(q uint32) ([7]byte, error) { return after[q], nil }, Limits: LayerLimits{MaxValidationPoints: 1 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	for i := uint32(0); i < 2; i++ {
		a, _ := p.Next.Runtime(i)
		b, _ := s.Runtime(i)
		raw, _ := d.Raw(i)
		if a.OriginLayer != 3 || b.OriginLayer != 2 || a.RawOrdinal != i || a.Variation != 0 || raw.Record.DiskValue != 0xffffffff || raw.OriginLayer != 2 {
			t.Fatal("冷/当前层态或原序混淆", a, b, raw)
		}
	}
	if !reflect.DeepEqual(p.CheckedRuntime, []uint32{0, 1}) {
		t.Fatal("同origin所有runtime未层检")
	}
	broken := append([][7]byte(nil), after...)
	broken[4*9+5][6] = 4
	_, e = PreserveLayers(p.Next, LayerUpdate{Changes: []LayerChange{{41, after[41], broken[41]}}, Point: func(q uint32) ([7]byte, error) { return broken[q], nil }, Limits: LayerLimits{MaxValidationPoints: 1 << 20}})
	var de *LayerDeletionError
	var typed *Error
	if !errors.As(e, &de) || !errors.As(e, &typed) || typed.Code != WouldDeleteSpecial || de.DeletedRawOrdinal != 0 || de.FailedRawOrdinal != 0 {
		t.Fatal("真实删除候选/同origin首删诊断丢失", e)
	}
	// 原冷全局不一致也须拒绝空/远端交易，不能仅凭本笔未相交放行。
	bad := in
	bad.Points = append([][7]byte(nil), in.Points...)
	bad.Points[41][6] = 4
	cold, e := CompileLayerState(LayerInput{Definition: d, Width: 9, Height: 9, Point: func(q uint32) ([7]byte, error) { return bad.Points[q], nil }, Limits: LayerLimits{MaxValidationPoints: 1 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	if cold.Info().InconsistentCount != 2 {
		t.Fatal("冷全表一致性未保存")
	}
	if _, e = PreserveLayers(cold, LayerUpdate{Point: func(q uint32) ([7]byte, error) { return bad.Points[q], nil }, Limits: LayerLimits{MaxValidationPoints: 1 << 20}}); !errors.As(e, &de) {
		t.Fatal("空交易绕过原全局层检", e)
	}
	// 第一个较小footprint仍一致，第二个较大体失败；原删除仍找同origin第一体。
	varied := r9Clone(in)
	small := r9Input(t, 4, 4, 3, 2, 0, 2)
	varied.Footprints[0] = small.Footprints[0]
	_, two := r10Layers(t, varied)
	vafter := append([][7]byte(nil), varied.Points...)
	vbefore := vafter[41]
	vafter[41][6] = 3
	_, e = PreserveLayers(two, LayerUpdate{Changes: []LayerChange{{41, vbefore, vafter[41]}}, Point: func(q uint32) ([7]byte, error) { return vafter[q], nil }, Limits: LayerLimits{MaxValidationPoints: 1 << 20}})
	if !errors.As(e, &de) || de.FailedRawOrdinal != 1 || de.DeletedRawOrdinal != 0 {
		t.Fatal("失败原序与实际首删原序被错误合一", e)
	}
}
func TestR10SpecialLayerCOWIdentityAndBudgets(t *testing.T) {
	for _, dims := range [][2]uint32{{3, 3}, {6, 10}, {8, 8}} {
		t.Run(string(rune(dims[0]+'0')), func(t *testing.T) {
			in := r9Input(t, dims[0], dims[1], 1, 1, 0, 2)
			d, s := r10Layers(t, in)
			key := s.Info().Key
			after := append([][7]byte(nil), in.Points...)
			before := after[80]
			after[80][0]++
			p, e := PreserveLayers(s, LayerUpdate{Changes: []LayerChange{{80, before, after[80]}}, Point: func(q uint32) ([7]byte, error) { return after[q], nil }, Limits: LayerLimits{MaxValidationPoints: 1 << 20}})
			if e != nil || p.Next.Info().Key != key || len(p.CheckedRuntime) != 0 || p.CopiedBytes != 0 {
				t.Fatal("无层变交易扫描/复制完整表", e)
			}
			a, _ := d.Raw(0)
			if a.Record.DiskValue != 0xffffffff {
				t.Fatal("原盘第二uint未保")
			}
			if _, e := CompileLayerState(LayerInput{Definition: d, Width: 9, Height: 9, Point: func(q uint32) ([7]byte, error) { return in.Points[q], nil }, Limits: LayerLimits{MaxValidationPoints: 1}}); e == nil {
				t.Fatal("冷预检未在大图读取前拒绝")
			}
			if _, e := PreserveLayers(s, LayerUpdate{Point: func(q uint32) ([7]byte, error) { return after[q], nil }, Limits: LayerLimits{MaxValidationPoints: 1 << 20}}); e != nil || s.Info().Key != key {
				t.Fatal("无变化更新失败或改变旧层态", e)
			}
		})
	}
}
