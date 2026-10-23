package water

import (
	"encoding/binary"
	"errors"
	"math"
	"reflect"
	"sync"
	"testing"
)

func groundView(width, height uint32) GroundView {
	v := GroundView{Width: width, Height: height, Points: make([][7]byte, int(width*height)), Deformation: GroundDeformationInactive}
	for i := range v.Points {
		binary.LittleEndian.PutUint16(v.Points[i][:2], 8192)
		binary.LittleEndian.PutUint16(v.Points[i][2:4], 8192)
		v.Points[i][6] = 2
	}
	return v
}
func cornerBits(c CornerSample) [4]uint32 {
	wet := uint32(0)
	if c.Wet {
		wet = 1
	}
	return [4]uint32{math.Float32bits(c.GroundZ), math.Float32bits(c.StaticZ), math.Float32bits(c.Depth), wet}
}
func groundDefinition(t testing.TB, maxHeight float32) *GroundDefinition {
	t.Helper()
	d, err := CompileGround(GroundRules{MaxHeight: maxHeight})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestR5WaterGroundStaticAndStrictWet(t *testing.T) {
	d := groundDefinition(t, 1536)
	v := groundView(3, 3)
	i := uint32(4)
	binary.LittleEndian.PutUint16(v.Points[i][:2], 8196|0xc000)
	binary.LittleEndian.PutUint16(v.Points[i][2:4], 8196|0x8000)
	v.Points[i][4] = 0x40
	for _, tc := range []struct {
		offset float32
		wet    bool
	}{{0, false}, {0x1p-30, true}, {-0x1p-30, false}, {0x1p-64, false}, {0x1p-63, true}} {
		got, err := d.WaterCorner(v, i, tc.offset)
		if err != nil || got.GroundZ != 1 || got.StaticZ != 1 || got.Depth != 0 || got.Wet != tc.wet {
			t.Fatalf("strict/ST0与深度舍入不符 %+v err=%v", got, err)
		}
		if want := refGround(v, 1536, i, tc.offset); cornerBits(got) != cornerBits(want) {
			t.Fatal("独立静态ground参考不符", got, want)
		}
	}
	v.Points[i][4] = 0
	if got, err := d.WaterCorner(v, i, 1); err != nil || got.Wet {
		t.Fatal("没有WaterFlag却判湿", got, err)
	}
	for layer := byte(0); layer < 16; layer++ {
		v.Points[i][6] = layer
		got, err := d.GroundHeight(v, i)
		want := float32(1 + int(layer)*128 - 256)
		if err != nil || got != want {
			t.Fatal("静态layer/低14边界不符", layer, got, want, err)
		}
	}
}

func TestR5WaterGroundRampReferenceAndBorders(t *testing.T) {
	d := groundDefinition(t, 1500)
	if d.initialMinLayer != 13 || groundDefinition(t, -256).initialMinLayer != 0 {
		t.Fatal("MaxHeight初始化被常量15代替")
	}
	for shape := 0; shape < 8; shape++ {
		v := groundView(7, 7)
		for y := 0; y < 7; y++ {
			for x := 0; x < 7; x++ {
				i := y*7 + x
				binary.LittleEndian.PutUint16(v.Points[i][:2], uint16(8000+7*x+3*y))
				v.Points[i][4] = 0x40
				if (x*3+y*5+shape)%5 != 0 {
					v.Points[i][4] |= 0x10
				}
				v.Points[i][6] = byte(1 + ((x+shape)%3+(y+shape/2)%3)/3)
			}
		}
		for i := range v.Points {
			got, err := d.WaterCorner(v, uint32(i), 0.125)
			want := refGround(v, 1500, uint32(i), 0.125)
			if err != nil || cornerBits(got) != cornerBits(want) {
				t.Fatalf("shape=%d index=%d got=%+v want=%+v err=%v", shape, i, got, want, err)
			}
			ground, err := d.GroundHeight(v, uint32(i))
			if err != nil || math.Float32bits(ground) != math.Float32bits(want.GroundZ) {
				t.Fatal("无水ground入口另走了公式")
			}
		}
	}
	// 实际7B全ramp的单轴层级跨越：低点R额外64，高点H不额外加128。
	v := groundView(7, 7)
	for y := 0; y < 7; y++ {
		for x := 0; x < 7; x++ {
			p := &v.Points[y*7+x]
			p[4] = 0x50
			p[6] = 1
			if x >= 4 {
				p[6] = 2
			}
		}
	}
	low, err := d.WaterCorner(v, 3+3*7, 0)
	if err != nil || low.GroundZ != -64 || low.Depth != 64 || !low.Wet {
		t.Fatal("真实R坡道手工预期错误", low, err)
	}
	high, err := d.GroundHeight(v, 4+3*7)
	if err != nil || high != 0 {
		t.Fatal("真实H高点重复加整层", high, err)
	}
}

func TestR5WaterGroundRampOrientationLeaf(t *testing.T) {
	// 仅隔离5A7FA0的class输入，完整7B分类另由上面的独立原叶对照覆盖。
	// 数组X外Y内；三种源模式对应128×1/4、3/4、1/2，坏边模式不补坡。
	for _, tc := range []struct {
		name   string
		kinds  [3][3]byte
		offset int
	}{
		{"quarter", [3][3]byte{{'L', 'L', 'L'}, {'L', 'S', 'R'}, {'L', 'R', 'H'}}, 32},
		{"three-quarter", [3][3]byte{{'L', 'R', 'H'}, {'R', 'S', 'H'}, {'H', 'H', 'H'}}, 96},
		{"half", [3][3]byte{{'L', 'R', 'H'}, {'R', 'S', 'R'}, {'H', 'R', 'L'}}, 64},
		{"unsupported-pattern", [3][3]byte{{'L', 'B', 'H'}, {'R', 'S', 'R'}, {'H', 'R', 'L'}}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := groundView(5, 5)
			k := groundKernel{view: v, minimum: 14, classes: make(map[uint32]byte), ranks: map[uint32]int{12: 2}}
			for x := 0; x < 3; x++ {
				for y := 0; y < 3; y++ {
					k.classes[k.index(x+1, y+1)] = tc.kinds[x][y]
				}
			}
			if got := k.rampOffset(2, 2); got != tc.offset {
				t.Fatalf("offset=%d want=%d", got, tc.offset)
			}
		})
	}
}

func TestR5WaterGroundPatchFreezeAndInputFailures(t *testing.T) {
	d := groundDefinition(t, 1536)
	v := groundView(5, 5)
	v.Points[12][4] = 0x40
	original := append([][7]byte(nil), v.Points...)
	before, err := d.WaterCorner(v, 12, 0)
	if err != nil {
		t.Fatal(err)
	}
	p := v.Points[12]
	binary.LittleEndian.PutUint16(p[:2], 8196)
	neighbor := v.Points[13]
	neighbor[6] = 3
	neighbor[4] |= 0x10
	v.Patch = map[uint32][7]byte{12: p, 13: neighbor}
	saved := map[uint32][7]byte{12: p, 13: neighbor}
	got, err := d.WaterCorner(v, 12, 0)
	if err != nil || got.GroundZ != 1 || got.Depth != -1 || cornerBits(got) == cornerBits(before) || cornerBits(got) != cornerBits(refGround(v, 1536, 12, 0)) {
		t.Fatal("overlay没有进入原点/完整核", got, err)
	}
	if !reflect.DeepEqual(original, v.Points) || !reflect.DeepEqual(saved, v.Patch) {
		t.Fatal("核改写借用正文")
	}
	delete(v.Patch, 12)
	if got.GroundZ != 1 {
		t.Fatal("返回结果借用了随后可变overlay")
	}
	// 不改中心正文，只把右邻点从高层改为低层：原R变为无合法朝向的S。
	// 预期坡道额外64变为0，证明邻点读取同样经过overlay。
	ramp := groundView(7, 7)
	for y := 0; y < 7; y++ {
		for x := 0; x < 7; x++ {
			p := &ramp.Points[y*7+x]
			p[4], p[6] = 0x50, 1
			if x >= 4 {
				p[6] = 2
			}
		}
	}
	const center = uint32(3 + 3*7)
	baseline, err := d.WaterCorner(ramp, center, 0)
	if err != nil || baseline.GroundZ != -64 {
		t.Fatal("邻点overlay夹具不是实际R坡道", baseline, err)
	}
	neighborOnly := ramp.Points[center+1]
	neighborOnly[6] = 1
	ramp.Patch = map[uint32][7]byte{center + 1: neighborOnly}
	patched, err := d.WaterCorner(ramp, center, 0)
	if err != nil || patched.GroundZ != -128 || patched.Depth != 128 || cornerBits(patched) != cornerBits(refGround(ramp, 1536, center, 0)) {
		t.Fatal("只改邻点未进入坡道依赖", patched, err)
	}
	if ramp.Points[center+1][6] != 2 || ramp.Patch[center+1] != neighborOnly {
		t.Fatal("邻点overlay改写原正文或借用map")
	}
	ramp.Patch = nil
	if restored, err := d.WaterCorner(ramp, center, 0); err != nil || cornerBits(restored) != cornerBits(baseline) {
		t.Fatal("查询保留了先前overlay或邻域memo", restored, err)
	}
	for _, state := range []GroundDeformation{GroundDeformationUnknown, GroundDeformationActive, 99} {
		invalidView := v
		invalidView.Deformation = state
		if out, err := d.WaterCorner(invalidView, 12, 0); !errors.Is(err, ErrUnsupported) || out != (CornerSample{}) {
			t.Fatal("未知形变被默认为零")
		}
	}
	bad := v
	bad.Width = 0
	if _, err := d.GroundHeight(bad, 0); !errors.Is(err, ErrInvalidInput) {
		t.Fatal("坏维度未拒绝")
	}
	bad = v
	bad.Points = bad.Points[:24]
	if _, err := d.GroundHeight(bad, 0); !errors.Is(err, ErrInvalidInput) {
		t.Fatal("坏正文长度未拒绝")
	}
	if _, err := d.GroundHeight(v, 25); !errors.Is(err, ErrInvalidInput) {
		t.Fatal("越界查询未拒绝")
	}
	if out, err := d.WaterCorner(v, 12, float32(math.NaN())); !errors.Is(err, ErrInvalidInput) || out != (CornerSample{}) {
		t.Fatal("坏水高返回半个结果")
	}
	for _, value := range []float32{float32(math.NaN()), float32(math.Inf(1)), math.MaxFloat32} {
		if _, err := CompileGround(GroundRules{MaxHeight: value}); !errors.Is(err, ErrInvalidInput) {
			t.Fatal("坏规则未拒绝")
		}
	}
}

func TestR5WaterGroundLow18Coordinates(t *testing.T) {
	v := groundView(513, 513)
	for i := range v.Points {
		v.Points[i][6] = 1
	}
	index := uint32(1 << 18)
	x, y := int(index%v.Width), int(index/v.Width)
	for nx := x - 1; nx <= x+1; nx++ {
		for ny := y - 1; ny <= y+1; ny++ {
			p := &v.Points[ny*int(v.Width)+nx]
			p[4] = 0x50
			p[6] = 1
			if nx > x {
				p[6] = 2
			}
		}
	}
	d := groundDefinition(t, 1536)
	got, err := d.WaterCorner(v, index, 0)
	// 实际point的base/layer为-128；alias坐标(0,0)无ramp offset，direct R为-64。
	if err != nil || got.GroundZ != -128 || got.StaticZ != 0 || got.Depth != 64 || !got.Wet {
		t.Fatal("低18位与直接坐标被混并", got, err)
	}
	if want := refGround(v, 1536, index, 0); cornerBits(got) != cornerBits(want) {
		t.Fatal("索引分域独立参考不同", got, want)
	}
	var wg sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := 0; n < 8; n++ {
				value, err := d.WaterCorner(v, index, 0)
				if err != nil || cornerBits(value) != cornerBits(got) {
					t.Error("共享定义或借用查询泄漏可变状态")
				}
			}
		}()
	}
	wg.Wait()
}

func TestR5WaterGroundLow18NestedOrientation(t *testing.T) {
	const (
		width     = uint32(513)
		height    = uint32(517)
		index     = uint32(1<<18) + 2*width + 2
		maxHeight = float32(1536)
	)
	x, y := int(index%width), int(index/width)
	alias := index & 0x3ffff
	ax, ay := int(alias%width), int(alias/width)
	// 只写实际7B：两个相反象限抬一层，外侧两个低角清ramp。
	// 中心3×3按原X外Y内分类为LRH/RSR/HRL；中心S，合法朝向半步64。
	halfStep := func(v GroundView, cx, cy int) {
		for dx := -2; dx <= 2; dx++ {
			for dy := -2; dy <= 2; dy++ {
				p := &v.Points[(cy+dy)*int(width)+cx+dx]
				p[4], p[6] = 0x50, 1
				if dx < 0 && dy > 0 || dx > 0 && dy < 0 {
					p[6] = 2
				}
				if dx == -2 && dy == -2 || dx == 2 && dy == 2 {
					p[4] &^= 0x10
				}
			}
		}
	}
	halfKinds := [9]byte{'L', 'R', 'H', 'R', 'S', 'R', 'H', 'R', 'L'}
	d := groundDefinition(t, maxHeight)
	for _, tc := range []struct {
		name       string
		aliasSlope bool
		want       CornerSample
	}{
		{"alias-A", false, CornerSample{GroundZ: -128, StaticZ: 0, Depth: 128, Wet: true}},
		{"alias-S", true, CornerSample{GroundZ: -64, StaticZ: 0, Depth: 64, Wet: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := groundView(width, height)
			for i := range v.Points {
				v.Points[i][6] = 1
			}
			halfStep(v, x, y)
			if tc.aliasSlope {
				halfStep(v, ax, ay)
			}
			// 独立原叶分类核对真实S及其邻域，不注入生产memo。
			r := refTerrain{view: v, initial: 14}
			if r.rank(x, y) != 2 {
				t.Fatal("真实7B中心没有进入S朝向分支")
			}
			var directKinds, aliasKinds [9]byte
			for i := range directKinds {
				directKinds[i] = r.kind(x+i/3-1, y+i%3-1)
				aliasKinds[i] = r.kind(ax+i/3-1, ay+i%3-1)
			}
			wantAliasKinds := [9]byte{'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A'}
			if tc.aliasSlope {
				wantAliasKinds = halfKinds
			}
			if directKinds != halfKinds || aliasKinds != wantAliasKinds {
				t.Fatalf("真实7B分类不符 direct=%q alias=%q", directKinds, aliasKinds)
			}
			// 原记录base/layer=-128。alias-A使两次查询的offset都为0；
			// 若删orientation内部第二次mask，Depth会误用真实S的半步而变64。
			// alias-S正对照使原两条查询都加64，GroundZ=-64且Depth=64。
			reference := refGround(v, maxHeight, index, 0)
			if cornerBits(reference) != cornerBits(tc.want) {
				t.Fatalf("独立参考偏离手算期望 got=%+v want=%+v", reference, tc.want)
			}
			got, err := d.WaterCorner(v, index, 0)
			if err != nil || cornerBits(got) != cornerBits(tc.want) || cornerBits(got) != cornerBits(reference) {
				t.Fatalf("第二层低18位别名不符 got=%+v want=%+v reference=%+v err=%v", got, tc.want, reference, err)
			}
			ground, err := d.GroundHeight(v, index)
			if err != nil || math.Float32bits(ground) != math.Float32bits(tc.want.GroundZ) {
				t.Fatalf("公开ground入口与同原记录别名域不符 got=%g want=%g err=%v", ground, tc.want.GroundZ, err)
			}
		})
	}
}
