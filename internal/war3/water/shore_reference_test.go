package water

import (
	"encoding/binary"
	"errors"
	"math"
	"reflect"
	"testing"
)

func r13ShoreRules() ShoreRules {
	return ShoreRules{Enabled: true, CliffShore: true, RollingShore: true, TypeCreated: true, TypeHeight: 32, WavesDepth: 1, CenterX: -128.5, CenterY: 77.25}
}
func TestR13ShoreAllNativeMasksAndLastWetCorner(t *testing.T) {
	d := groundDefinition(t, 1536)
	rules := r13ShoreRules()
	families := [16]int{-1, 2, 2, 0, 2, 0, -1, 1, 2, -1, 0, 1, 0, 1, 1, -1}
	// 同PE的5F2100先将pi32*reciprocal32落存为0x3c8efa36，再乘原表degree。
	// 此表由原常量/表字节经独立整数RNE计算冻结，不调用产品浮点helper。
	rotationBits := [16]uint32{0, 0x40490fdc, 0x3fc90fdc, 0x4096cbe5, 0x4096cbe5, 0, 0, 0, 0, 0, 0x40490fdc, 0x4096cbe5, 0x3fc90fdc, 0x3fc90fdc, 0x40490fdc, 0}
	for mask := uint8(0); mask < 16; mask++ {
		view := groundView(2, 2)
		last := -1
		for i, bit := range [4]uint8{2, 1, 8, 4} {
			binary.LittleEndian.PutUint16(view.Points[i][2:4], uint16(8192+i*4))
			if mask&bit != 0 {
				view.Points[i][4] |= 64
				last = i
			}
		}
		got, err := d.ShoreCell(view, 0, 0, rules)
		if err != nil || got.Mask != mask || got.Present != (families[mask] >= 0) {
			t.Fatal("四角权重/四个空mask不符", mask, got, err)
		}
		if got.Present {
			if got.Family != ShoreFamily(families[mask]) {
				t.Fatal("同PE原mask选模表不符", mask, got.Family, families[mask])
			}
			if bits := math.Float32bits(got.Rotation); bits != rotationBits[mask] {
				t.Fatalf("原两次FST32方向不符 mask=%d got=%08x want=%08x", mask, bits, rotationBits[mask])
			}
			// rawWater=8192+4*i，解码为i，再加已创建类型高度32；最后wet角覆盖前值。
			position := [3]float32{-192, 64, float32(32 + last)}
			if got.Position != position {
				t.Fatal("原最后wet角/packed中心不符", mask, got.Position, position)
			}
		}
	}
}
func TestR13ShoreStrictWavesDepthAndNativeGates(t *testing.T) {
	d := groundDefinition(t, 1536)
	view := groundView(3, 3)
	rules := r13ShoreRules()
	view.Points[0][4] = 64
	rules.WavesDepth = 32
	if got, err := d.ShoreCell(view, 0, 0, rules); err != nil || got.Mask != 0 || got.Present {
		t.Fatal("相等水深被误判wet", got, err)
	}
	rules.WavesDepth = math.Nextafter32(32, 0)
	if got, err := d.ShoreCell(view, 0, 0, rules); err != nil || got.Mask != 2 || !got.Present {
		t.Fatal("strict下邻f32未判wet", got, err)
	}
	for _, gate := range []string{"总门", "无创建类型", "滚岸"} {
		r := r13ShoreRules()
		switch gate {
		case "总门":
			r.Enabled = false
		case "无创建类型":
			r.TypeCreated = false
		case "滚岸":
			r.RollingShore = false
		}
		if got, err := d.ShoreCell(view, 0, 0, r); err != nil || got.Present {
			t.Fatal("原门被绕过", gate, got, err)
		}
	}
	view.Points[1][6] = 3
	rules = r13ShoreRules()
	rules.RollingShore = false
	if got, err := d.ShoreCell(view, 0, 0, rules); err != nil || !got.Present {
		t.Fatal("崖岸错用滚岸门", got, err)
	}
	rules.CliffShore = false
	rules.RollingShore = true
	if got, err := d.ShoreCell(view, 0, 0, rules); err != nil || got.Present {
		t.Fatal("不同低4层未走cliff gate", got, err)
	}
}
func TestR13ShoreReaderOverlaySameH7AndError(t *testing.T) {
	d := groundDefinition(t, 1536)
	view := groundView(17, 17)
	for y := 0; y < 17; y++ {
		for x := 0; x < 17; x++ {
			i := y*17 + x
			view.Points[i][4] = 0x50
			view.Points[i][6] = byte(2 + (x+y)%3)
			binary.LittleEndian.PutUint16(view.Points[i][:2], uint16(8192+(i%7)*2))
			binary.LittleEndian.PutUint16(view.Points[i][2:4], uint16(8192+(i%11)*4))
		}
	}
	patch := view.Points[8*17+8]
	patch[4] = 0
	view.Patch = map[uint32][7]byte{8*17 + 8: patch}
	rules := r13ShoreRules()
	rules.TypeHeight = 192
	want, err := d.ShoreCell(view, 8, 8, rules)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[uint32]bool{}
	borrowed := GroundView{Width: 17, Height: 17, Patch: view.Patch, Deformation: GroundDeformationInactive}
	got, err := d.ShoreCellRead(borrowed, 8, 8, rules, func(index uint32) ([7]byte, error) {
		if index >= 289 {
			t.Fatal("原stencil越界", index)
		}
		seen[index] = true
		return view.Points[index], nil
	})
	if err != nil || !reflect.DeepEqual(got, want) || len(seen) >= 81 {
		t.Fatal("只读按需stencil另走冷正文/全图复制", got, want, len(seen), err)
	}
	cause := errors.New("受信实时点视图拒绝")
	_, err = d.ShoreCellRead(borrowed, 8, 8, rules, func(uint32) ([7]byte, error) { return [7]byte{}, cause })
	if !errors.Is(err, cause) {
		t.Fatal("reader首错被零正文吞掉", err)
	}
	// 共享groundKernel增reader后，旧dense H7仍须与已封存独立参考一致。
	for _, index := range []uint32{0, 144, 288} {
		got, err := d.GroundHeight(view, index)
		want := refGround(view, 1536, index, 0).GroundZ
		if err != nil || math.Float32bits(got) != math.Float32bits(want) {
			t.Fatal("旧dense H7受reader扩展污染", index, got, want, err)
		}
	}
}
func TestR13ShoreWarmNearestWaterWordAndPhase(t *testing.T) {
	d := groundDefinition(t, 1536)
	view := groundView(3, 3)
	rules := r13ShoreRules()
	view.Points[0][4] = 64
	binary.LittleEndian.PutUint16(view.Points[4][2:4], 0xc000|8196)
	selected, err := d.ShoreCell(view, 0, 0, rules)
	if err != nil || !selected.Present {
		t.Fatal(selected, err)
	}
	got, err := d.ShorePose(view, selected, rules, .25)
	want := float32(float64(1) + 32 + .25 + float64(math.Float32frombits(0x3dcccccd)))
	if err != nil || got != ([3]float32{selected.Position[0], selected.Position[1], want}) {
		t.Fatal("原nearest+alias/warm水字/phase/.1不符", got, want, err)
	}
	changed := view.Points[4]
	binary.LittleEndian.PutUint16(changed[2:4], 8200)
	view.Patch = map[uint32][7]byte{4: changed}
	next, err := d.ShorePose(view, selected, rules, .25)
	if err != nil || next[2] == got[2] || next[2] != float32(float64(2)+32+.25+float64(math.Float32frombits(0x3dcccccd))) {
		t.Fatal("warm重采错误沿创建wet角/冷水字", next, err)
	}
}
