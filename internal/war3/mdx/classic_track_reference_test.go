package mdx

import (
	"math"
	"testing"
)

func TestR3ClassicTrackWindowsGlobalsAndDefaults(t *testing.T) {
	seqs := []Sequence{{Start: 0, End: 10}, {Start: 5, End: 15}, {Start: 100, End: 110}}
	source := r3Track(3, []int32{-1, 2, 8, 12, 105}, [][4]float32{{-1}, {2}, {8}, {12}, {105}})
	track, e := compileClassicTrack(source, seqs, nil, 3, false)
	if e != nil {
		t.Fatal(e)
	}
	if track.windows[0] != (TrackWindow{First: 1, Count: 2}) || track.windows[1] != (TrackWindow{First: 3, Count: 1}) || track.windows[2] != (TrackWindow{First: 4, Count: 1}) {
		t.Fatal(track.windows)
	}
	infos := []ClassicSequenceInfo{{Start: 0, End: 10}, {Start: 5, End: 15}, {Start: 100, End: 110}}
	got := track.vector(ClassicTime{Sequence: 1, FrameMS: 6}, infos, nil, [3]float32{-7})
	if got[0] != 12 {
		t.Fatal("窗口错误补回已消费的key", got)
	}
	before := track.vector(ClassicTime{Sequence: 0, FrameMS: 0}, infos, nil, [3]float32{-7})
	if before[0] != 11 {
		t.Fatal("首键前delta/尾接首被钳位", before)
	}
	global := r3Track(3, []int32{50, 60}, [][4]float32{{0}, {10}})
	global.GlobalSequence = 0
	compiled, e := compileClassicTrack(global, seqs, []uint32{20}, 3, false)
	if e != nil {
		t.Fatal(e)
	}
	if v := compiled.vector(ClassicTime{Sequence: 2, FrameMS: 105, GlobalElapsedMS: 25}, infos, []uint32{20}, [3]float32{}); v[0] != 5 {
		t.Fatal("GLBS被local帧污染", v)
	}
	if global.Keys[0].Frame != 50 || global.nativeBound {
		t.Fatal("冷编译回写输入轨道")
	}
	// u32全局取模之后，原搜索和fild仍把该DWORD按signed读取。
	wide := r3Track(3, []int32{0, 10}, [][4]float32{{100}, {200}})
	wide.GlobalSequence = 0
	wideCompiled, e := compileClassicTrack(wide, seqs, []uint32{math.MaxUint32}, 3, false)
	if e != nil {
		t.Fatal(e)
	}
	a, b, ratio, count, step := wideCompiled.pair(ClassicTime{Sequence: 0, GlobalElapsedMS: 0x80000000}, infos, []uint32{math.MaxUint32})
	if a == nil || b == nil || a.Frame != 10 || b.Frame != 0 || count != 2 || step || ratio != float32(float64(math.MinInt32)/-11) {
		t.Fatal("原signed搜索/32bit差值被拓宽", a, b, ratio, count, step)
	}
	zero, e := compileClassicTrack(global, nil, nil, 3, false)
	if e != nil {
		t.Fatal(e)
	}
	if v := zero.vector(ClassicTime{Sequence: -1}, nil, nil, [3]float32{3, 4, 5}); v != [3]float32{3, 4, 5} {
		t.Fatal(v)
	}
}

func TestR3ClassicTrackInterpolationReference(t *testing.T) {
	infos := []ClassicSequenceInfo{{Start: -100, End: 200}}
	for mode := uint32(0); mode <= 3; mode++ {
		source := r3Track(3, []int32{-10, 93}, [][4]float32{{2, 3, 4}, {11, 13, 17}})
		source.Interpolation = mode
		source.Keys[0].OutTan = [4]float32{5, 7, 9}
		source.Keys[1].InTan = [4]float32{19, 23, 29}
		track, e := compileClassicTrack(source, []Sequence{{Start: uint32(0xffffff9c), End: 200}}, nil, 3, false)
		if e != nil {
			t.Fatal(e)
		}
		got := track.vector(ClassicTime{Sequence: 0, FrameMS: 17}, infos, nil, [3]float32{})
		// 原4AC390先将signed ratio落f32，独立参照按该输入解释四种原多项式。
		u := float64(float32(float64(27) / 103))
		v := 1 - u
		for c := 0; c < 3; c++ {
			a, b := float64(source.Keys[0].Value[c]), float64(source.Keys[1].Value[c])
			at, bt := float64(source.Keys[0].OutTan[c]), float64(source.Keys[1].InTan[c])
			var want float64
			switch mode {
			case 0:
				want = a
			case 1:
				want = a + (b-a)*u
			case 2:
				u2 := u * u
				u3 := u2 * u
				want = (2*u3-3*u2+1)*a + (u3-2*u2+u)*at + (-2*u3+3*u2)*b + (u3-u2)*bt
			case 3:
				want = v*v*v*a + 3*v*v*u*at + 3*v*u*u*bt + u*u*u*b
			}
			if math.Float32bits(got[c]) != math.Float32bits(float32(want)) {
				t.Fatalf("模式%d分量%d got=%08x want=%08x", mode, c, math.Float32bits(got[c]), math.Float32bits(float32(want)))
			}
		}
	}
}

func TestR3ClassicTrackEmptyWindowAndIntegerSelection(t *testing.T) {
	source := &Track{Dimensions: 1, Integer: true, GlobalSequence: -1, Keys: []TrackKey{{Frame: 100, TextureID: 7}, {Frame: 150, TextureID: 9}}}
	seqs := []Sequence{{Start: 0, End: 10}, {Start: 100, End: 150}}
	track, e := compileClassicTrack(source, seqs, nil, 1, true)
	if e != nil {
		t.Fatal(e)
	}
	infos := []ClassicSequenceInfo{{Start: 0, End: 10}, {Start: 100, End: 150}}
	if track.texture(ClassicTime{Sequence: 0, FrameMS: 5}, infos, nil, 3) != 3 || track.texture(ClassicTime{Sequence: 1, FrameMS: 125}, infos, nil, 3) != 7 {
		t.Fatal("离散贴图或空窗口fallback错误")
	}
	if len(track.reachableKeys()) != 2 {
		t.Fatal("未来动作需求未保留")
	}
}

func TestR3ClassicRotationCallerDefaultsAndExistingReference(t *testing.T) {
	seq := []Sequence{{Start: 0, End: 100}}
	info := []ClassicSequenceInfo{{Start: 0, End: 100}}
	identity := [4]float32{0, 0, 0, 1}
	source := r3Track(4, []int32{0, 100}, [][4]float32{{0, 0, 0, 2}, {0, 0, 0, 4}})
	source.Interpolation = 3
	compiled, e := compileClassicTrack(source, seq, nil, 4, false)
	if e != nil {
		t.Fatal(e)
	}
	if got := compiled.rotation(ClassicTime{Sequence: 0, FrameMS: 50}, info, nil, identity); got != identity {
		t.Fatal("4AD110多键type3写出了未存在的结果", got)
	}
	source.Keys = source.Keys[:1]
	compiled, e = compileClassicTrack(source, seq, nil, 4, false)
	if e != nil {
		t.Fatal(e)
	}
	if got := compiled.rotation(ClassicTime{Sequence: 0, FrameMS: 50}, info, nil, identity); got != source.Keys[0].Value {
		t.Fatal("单键被type3默认覆盖", got)
	}
	source = r3Track(4, []int32{0, 0}, [][4]float32{{0, 0, 0, 2}, {0, 0, 0, 4}})
	source.Interpolation = 3
	compiled, e = compileClassicTrack(source, seq, nil, 4, false)
	if e != nil {
		t.Fatal(e)
	}
	if got := compiled.rotation(ClassicTime{Sequence: 0, FrameMS: 0}, info, nil, identity); got != source.Keys[1].Value {
		t.Fatal("零分母未按原mode0复制所选左键", got)
	}
	// 这两项仅守护既有V2非归一球面参考，不声称原helper逐bit证明。
	source = r3Track(4, []int32{0, 100}, [][4]float32{{0, 0, 0, 2}, {0, 0, 0, 4}})
	compiled, e = compileClassicTrack(source, seq, nil, 4, false)
	if e != nil {
		t.Fatal(e)
	}
	if got := compiled.rotation(ClassicTime{Sequence: 0, FrameMS: 50}, info, nil, identity); got != [4]float32{0, 0, 0, 3} {
		t.Fatal("擅自归一源四元数", got)
	}
	source.Interpolation = 2
	source.Keys[0].OutTan = [4]float32{0, 0, 0, 6}
	source.Keys[1].InTan = [4]float32{0, 0, 0, 10}
	compiled, e = compileClassicTrack(source, seq, nil, 4, false)
	if e != nil {
		t.Fatal(e)
	}
	if got := compiled.rotation(ClassicTime{Sequence: 0, FrameMS: 50}, info, nil, identity); got != [4]float32{0, 0, 0, 5.5} {
		t.Fatal("既有球面cubic参考变化", got)
	}
}
