package mdx

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"sync"
	"testing"
	"unsafe"
)

func r4StaticModel() *Model {
	m := r3ClassicModel()
	for i := range m.Nodes {
		m.Nodes[i].Translation, m.Nodes[i].Rotation, m.Nodes[i].Scaling = nil, nil, nil
	}
	m.SourceNodes = append([]Node(nil), m.Nodes...)
	return m
}

func r4Input(frame int32) ClassicSampleInput {
	in := r3Input(frame)
	in.Camera = ClassicCamera{Present: true, Eye: [3]float32{100, 20, 50}, Direction: [3]float32{1, 0, 0}}
	return in
}

func r4Key(t testing.TB, d *ClassicDefinition, in ClassicSampleInput) ClassicSampleKey {
	t.Helper()
	k, err := d.PrepareSampleKey(in)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func r4Pair(t testing.TB, d *ClassicDefinition, a, b ClassicSampleInput, want bool) {
	t.Helper()
	x, y := r4Key(t, d, a), r4Key(t, d, b)
	if got := x.Equivalent(y); got != want || y.Equivalent(x) != want {
		t.Fatalf("等价got=%v，want=%v；time=%+v / %+v", got, want, a.Time, b.Time)
	}
	sa, err := d.NewSampler().sampleR3Reference(a)
	if err != nil {
		t.Fatal(err)
	}
	sb, err := d.NewSampler().sampleR3Reference(b)
	if err != nil {
		t.Fatal(err)
	}
	if want {
		r4AssertBody(t, sa, sb)
	}
}

func r4FreezeSample(in ClassicSample) ClassicSample {
	out := in
	out.Groups = append([]ClassicMatrix48(nil), in.Groups...)
	out.Geosets = append([]ClassicGeosetSample(nil), in.Geosets...)
	out.Layers = append([]ClassicLayerSample(nil), in.Layers...)
	out.TextureMatrices = append([]ClassicTextureMatrixSample(nil), in.TextureMatrices...)
	return out
}

func TestR4ClassicKeyValidationOrder(t *testing.T) {
	d := r3Compile(t, r4StaticModel())
	for _, tc := range []struct {
		name string
		edit func(*ClassicSampleInput)
		part string
	}{
		{"sequence", func(in *ClassicSampleInput) { in.Time.Sequence = 2 }, "序列"},
		{"frame", func(in *ClassicSampleInput) { in.Time.FrameMS = 101 }, "帧"},
		{"time-before-world-camera", func(in *ClassicSampleInput) {
			in.Time.Sequence = 3
			in.InstanceWorld[0] = float32(math.NaN())
			in.Camera.Target[0] = float32(math.NaN())
		}, "序列"},
		{"world-nan", func(in *ClassicSampleInput) { in.InstanceWorld[0] = float32(math.NaN()) }, "矩阵"},
		{"world-inf", func(in *ClassicSampleInput) { in.InstanceWorld[12] = float32(math.Inf(1)) }, "矩阵"},
		{"world-affine", func(in *ClassicSampleInput) { in.InstanceWorld[3] = 1 }, "仿射"},
		{"world-length", func(in *ClassicSampleInput) { in.InstanceWorld[0] = math.MaxFloat32 }, "列长"},
		{"world-before-camera", func(in *ClassicSampleInput) {
			in.InstanceWorld[15] = 0
			in.Camera.Target[0] = float32(math.NaN())
		}, "仿射"},
		{"irrelevant-eye", func(in *ClassicSampleInput) { in.Camera.Eye[0] = float32(math.NaN()) }, "相机"},
		{"irrelevant-target", func(in *ClassicSampleInput) { in.Camera.Target[1] = float32(math.Inf(-1)) }, "相机"},
		{"irrelevant-direction", func(in *ClassicSampleInput) { in.Camera.Direction[2] = float32(math.NaN()) }, "相机"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := r4Input(25)
			tc.edit(&in)
			key, probeErr := d.PrepareSampleKey(in)
			_, oldErr := d.NewSampler().sampleR3Reference(in)
			_, sampleErr := d.NewSampler().Sample(in)
			if probeErr == nil || oldErr == nil || sampleErr == nil || probeErr.Error() != oldErr.Error() || sampleErr.Error() != oldErr.Error() || !strings.Contains(probeErr.Error(), tc.part) {
				t.Fatalf("proof=%v，新Sample=%v，固定R3=%v", probeErr, sampleErr, oldErr)
			}
			if key.Equivalent(key) {
				t.Fatal("验证失败仍返回可用key")
			}
		})
	}
	t.Run("missing-camera-after-world", func(t *testing.T) {
		m := r4StaticModel()
		m.Nodes[0].Flags = 8
		dependent := r3Compile(t, m)
		in := r4Input(0)
		in.Camera.Present = false
		for _, invalidWorld := range []bool{false, true} {
			if invalidWorld {
				in.InstanceWorld[15] = 0
			}
			_, a := dependent.PrepareSampleKey(in)
			_, b := dependent.NewSampler().sampleR3Reference(in)
			if a == nil || b == nil || a.Error() != b.Error() {
				t.Fatal(a, b)
			}
		}
	})
	t.Run("no-sequences-and-absent-camera", func(t *testing.T) {
		m := r4StaticModel()
		m.Sequences = nil
		m.Nodes[0].Translation = r3Track(3, []int32{0, 100}, [][4]float32{{1}, {2}})
		noSeq := r3Compile(t, m)
		a, b := r4Input(math.MinInt32), r4Input(math.MaxInt32)
		a.Time.Sequence, b.Time.Sequence = -1, -1
		a.Camera.Present, b.Camera.Present = false, false
		a.Camera.Target[0], b.Camera.Eye[1] = float32(math.NaN()), float32(math.Inf(1))
		r4Pair(t, noSeq, a, b, true)
		b.Time.Sequence = 0
		if _, err := noSeq.PrepareSampleKey(b); err == nil {
			t.Fatal("无SEQS放过了Sequence=0")
		}
	})
	if _, err := (*ClassicDefinition)(nil).PrepareSampleKey(r4Input(0)); err == nil {
		t.Fatal("nil定义未拒绝")
	}
}

func TestR4ClassicKeyBodyMetadataAndOwnership(t *testing.T) {
	d := r3Compile(t, r4StaticModel())
	a, b := r4Input(5), r4Input(75)
	a.Time.GlobalElapsedMS, b.Time.GlobalElapsedMS = 5, 99
	key := r4Key(t, d, a)
	if reflect.TypeOf(key).Comparable() {
		t.Fatal("Key可被Go ==误作float位等价")
	}
	original := a
	a.InstanceWorld[12], a.Time.FrameMS, a.Camera.Direction[0] = 10, 25, 2
	if !key.Equivalent(r4Key(t, d, original)) || !key.Equivalent(r4Key(t, d, b)) {
		t.Fatal("key借用了调用方输入或把无关时间当正文")
	}
	sampler := d.NewSampler()
	borrowed, err := sampler.Sample(original)
	if err != nil {
		t.Fatal(err)
	}
	frozen := r4FreezeSample(borrowed)
	if _, err = d.PrepareSampleKey(b); err != nil || !sampler.valid {
		t.Fatal("成功查询改变Sample资格", err)
	}
	bad := original
	bad.Time.Sequence = 99
	if _, err = d.PrepareSampleKey(bad); err == nil || !sampler.valid {
		t.Fatal("失败查询被当Sample尝试", err)
	}
	r4AssertBody(t, frozen, borrowed)
	if _, err = sampler.Sample(bad); err == nil || sampler.valid {
		t.Fatal("实际失败尝试未终结借用", err)
	}
	current, err := sampler.Sample(b)
	if err != nil || current.Time != b.Time || frozen.Time != original.Time {
		t.Fatal("正文复用混入旧Time元数据", current.Time, frozen.Time, err)
	}
	r4AssertBody(t, frozen, current)
	other := b
	other.InstanceWorld[12] = 400
	if _, err = sampler.Sample(other); err != nil {
		t.Fatal(err)
	}
	sampler.Reset()
	if sampler.valid || !key.Equivalent(r4Key(t, d, b)) {
		t.Fatal("纯key依赖了sampler生命周期")
	}
	// 自有冻结副本独立于后续scratch；key本身不授予Reset后的运行体命中。
	again, err := d.NewSampler().sampleR3Reference(original)
	if err != nil {
		t.Fatal(err)
	}
	r4AssertBody(t, frozen, again)
	var zero ClassicSampleKey
	if zero.Equivalent(zero) || zero.Equivalent(key) || key.Equivalent(zero) {
		t.Fatal("zero key获得资格")
	}
	otherDefinition := r3Compile(t, r4StaticModel())
	if otherDefinition.Info().Key != d.Info().Key || key.Equivalent(r4Key(t, otherDefinition, original)) {
		t.Fatal("按内容key跨定义指针复用")
	}
	unknown := *d
	unknown.samplePlan = classicSamplePlan{}
	unknownKey := r4Key(t, &unknown, original)
	if unknownKey.Equivalent(unknownKey) {
		t.Fatal("未初始化plan获得资格")
	}
}

func TestR4ClassicKeyConstantAndWindowStates(t *testing.T) {
	t.Run("nil-tracks", func(t *testing.T) {
		r4Pair(t, r3Compile(t, r4StaticModel()), r4Input(0), r4Input(99), true)
	})
	t.Run("empty-window", func(t *testing.T) {
		m := r4StaticModel()
		m.Nodes[0].Translation = r3Track(3, []int32{200, 300}, [][4]float32{{5}, {10}})
		d := r3Compile(t, m)
		r4Pair(t, d, r4Input(0), r4Input(99), true)
		b := r4Input(250)
		b.Time.Sequence = 1
		r4Pair(t, d, r4Input(50), b, false)
	})
	t.Run("single-and-cross-window-values", func(t *testing.T) {
		for _, same := range []bool{false, true} {
			m := r4StaticModel()
			other := float32(9)
			if same {
				other = 7
			}
			m.Nodes[0].Translation = r3Track(3, []int32{50, 250}, [][4]float32{{7}, {other}})
			d := r3Compile(t, m)
			r4Pair(t, d, r4Input(0), r4Input(100), true)
			b := r4Input(250)
			b.Time.Sequence = 1
			r4Pair(t, d, r4Input(25), b, same)
		}
	})
	t.Run("step-platform-boundary", func(t *testing.T) {
		m := r4StaticModel()
		m.Nodes[0].Translation = r3Track(3, []int32{0, 50, 100}, [][4]float32{{1}, {2}, {3}})
		m.Nodes[0].Translation.Interpolation = 0
		d := r3Compile(t, m)
		r4Pair(t, d, r4Input(1), r4Input(49), true)
		r4Pair(t, d, r4Input(49), r4Input(50), false)
	})
	t.Run("integer-texture-platform", func(t *testing.T) {
		m := r4StaticModel()
		m.Materials[0].Layers[1].TextureTrack = &Track{Dimensions: 1, Integer: true, GlobalSequence: -1, Keys: []TrackKey{{Frame: 0, TextureID: 1}, {Frame: 25, TextureID: 1}, {Frame: 50, TextureID: 2}}}
		d := r3Compile(t, m)
		r4Pair(t, d, r4Input(1), r4Input(49), true)
		r4Pair(t, d, r4Input(49), r4Input(50), false)
	})
	t.Run("single-key-signed-zero", func(t *testing.T) {
		m := r4StaticModel()
		m.Nodes[0].Translation = r3Track(3, []int32{0, 200}, [][4]float32{{0}, {math.Float32frombits(0x80000000)}})
		b := r4Input(250)
		b.Time.Sequence = 1
		r4Pair(t, r3Compile(t, m), r4Input(50), b, false)
	})
	t.Run("one-pass-overlap-and-unsorted-keys", func(t *testing.T) {
		m := r4StaticModel()
		m.Sequences = []Sequence{{Start: 0, End: 10}, {Start: 5, End: 15}, {Start: 100, End: 110}}
		m.Nodes[0].Translation = r3Track(3, []int32{-1, 2, 8, 12, 105}, [][4]float32{{-1}, {2}, {8}, {12}, {105}})
		d := r3Compile(t, m)
		a, b := r4Input(6), r4Input(14)
		a.Time.Sequence, b.Time.Sequence = 1, 1
		r4Pair(t, d, a, b, true)
		m = r4StaticModel()
		m.Nodes[0].Translation = r3Track(3, []int32{0, 80, 20, 100}, [][4]float32{{}, {8}, {2}, {10}})
		r4Pair(t, r3Compile(t, m), r4Input(25), r4Input(30), false)
	})
	t.Run("equal-endpoints-not-hermite-proof", func(t *testing.T) {
		m := r4StaticModel()
		track := r3Track(3, []int32{0, 100}, [][4]float32{{}, {}})
		track.Interpolation = 2
		track.Keys[0].OutTan, track.Keys[1].InTan = [4]float32{100}, [4]float32{-100}
		m.Nodes[0].Translation = track
		r4Pair(t, r3Compile(t, m), r4Input(10), r4Input(20), false)
	})
	t.Run("ratio-is-f32", func(t *testing.T) {
		m := r4StaticModel()
		m.Sequences = []Sequence{{Start: 0, End: math.MaxInt32}}
		m.Nodes[0].Translation = r3Track(3, []int32{0, math.MaxInt32}, [][4]float32{{}, {10}})
		d := r3Compile(t, m)
		r4Pair(t, d, r4Input(math.MaxInt32-2), r4Input(math.MaxInt32-1), true)
		r4Pair(t, d, r4Input(math.MaxInt32-2), r4Input(math.MaxInt32-256), false)
	})
}

func TestR4ClassicKeyLocalGlobalAndQuaternionModes(t *testing.T) {
	t.Run("independent-global-phase", func(t *testing.T) {
		m := r4StaticModel()
		m.GlobalSequences = []uint32{20}
		m.Nodes[0].Translation = r3Track(3, []int32{50, 60}, [][4]float32{{}, {10}})
		m.Nodes[0].Translation.GlobalSequence = 0
		d := r3Compile(t, m)
		a, b := r4Input(0), r4Input(99)
		a.Time.GlobalElapsedMS, b.Time.GlobalElapsedMS = 5, 25
		r4Pair(t, d, a, b, true)
		b.Time.GlobalElapsedMS = 6
		r4Pair(t, d, a, b, false)
		a.Time.Sequence, b.Time.Sequence = 1, 1
		a.Time.FrameMS, b.Time.FrameMS = 300, 300
		r4Pair(t, d, a, b, false)
		a.Time.GlobalElapsedMS, b.Time.GlobalElapsedMS = math.MaxUint32, math.MaxUint32%20
		r4Pair(t, d, a, b, true)
	})
	t.Run("global-zero-duration-and-single", func(t *testing.T) {
		for _, single := range []bool{false, true} {
			m := r4StaticModel()
			m.GlobalSequences = []uint32{0}
			track := r3Track(3, []int32{0, 10}, [][4]float32{{2}, {4}})
			track.GlobalSequence = 0
			if single {
				track.Keys = track.Keys[:1]
			}
			m.Nodes[0].Translation = track
			d := r3Compile(t, m)
			a, b := r4Input(0), r4Input(99)
			b.Time.GlobalElapsedMS = math.MaxUint32
			r4Pair(t, d, a, b, true)
			if single && len(d.samplePlan.tracks) != 0 {
				t.Fatal("全局单键仍保留时间依赖")
			}
		}
	})
	t.Run("rotation-mode-and-zero-denominator", func(t *testing.T) {
		for mode := uint32(0); mode <= 3; mode++ {
			m := r4StaticModel()
			track := r3Track(4, []int32{0, 100}, [][4]float32{{1, 0, 0, 0}, {0, 1, 0, 0}})
			track.Interpolation = mode
			track.Keys[0].OutTan, track.Keys[1].InTan = [4]float32{0, 0, 0, 1}, [4]float32{0, 0, 1, 0}
			m.Nodes[0].Rotation = track
			d := r3Compile(t, m)
			r4Pair(t, d, r4Input(1), r4Input(50), mode == 0 || mode == 3)
			r4Pair(t, d, r4Input(50), r4Input(100), false)
		}
		m := r4StaticModel()
		track := r3Track(4, []int32{0, 0}, [][4]float32{{0, 0, 0, 2}, {0, 0, 0, 4}})
		track.Interpolation = 3
		m.Nodes[0].Rotation = track
		d := r3Compile(t, m)
		r4Pair(t, d, r4Input(0), r4Input(50), true)
		out, err := d.NewSampler().sampleR3Reference(r4Input(0))
		if err != nil || len(out.Groups) != 2 {
			t.Fatal(out, err)
		}
		// 所选左键w=4不是identity，但此四元数的3x3仍为单位阵；资格依据是原step，不能冒空helper。
		if q := d.nodes[0].trs.rotation.rotation(r4Input(0).Time, d.sequences, nil, [4]float32{0, 0, 0, 1}); q[3] != 4 {
			t.Fatal("零分母type3被当identity", q)
		}
	})
}

func TestR4ClassicKeyConsumerClosureAndTXANPresence(t *testing.T) {
	for _, tc := range []struct {
		name   string
		edit   func(*Model)
		equals bool
	}{
		{"ancestor", func(m *Model) { m.Nodes[0].Translation = r3Track(3, []int32{0, 100}, [][4]float32{{}, {10}}) }, false},
		{"bone-and-unreferenced-group", func(m *Model) {
			m.Nodes[1].Translation = r3Track(3, []int32{0, 100}, [][4]float32{{}, {10}})
			m.Geosets[0].MatrixGroups = append(m.Geosets[0].MatrixGroups, []uint32{1})
		}, false},
		{"geoa-alpha", func(m *Model) {
			m.GeosetAnimations = []GeosetAnimation{{GeosetID: 5, Alpha: 1, AlphaTrack: r3Track(1, []int32{0, 100}, [][4]float32{{}, {1}})}}
		}, false},
		{"geoa-color", func(m *Model) {
			m.GeosetAnimations = []GeosetAnimation{{GeosetID: 5, Alpha: 1, Flags: 2, ColorTrack: r3Track(3, []int32{0, 100}, [][4]float32{{}, {1, 1, 1}})}}
		}, false},
		{"disabled-geoa-color", func(m *Model) {
			m.GeosetAnimations = []GeosetAnimation{{GeosetID: 5, Alpha: 1, ColorTrack: r3Track(3, []int32{0, 100}, [][4]float32{{}, {1, 1, 1}})}}
		}, true},
		{"later-layer-alpha", func(m *Model) {
			m.Materials[0].Layers[1].AlphaTrack = r3Track(1, []int32{0, 100}, [][4]float32{{}, {1}})
		}, false},
		{"later-layer-texture", func(m *Model) {
			m.Materials[0].Layers[1].TextureTrack = &Track{Dimensions: 1, Integer: true, GlobalSequence: -1, Keys: []TrackKey{{Frame: 0, TextureID: 0}, {Frame: 50, TextureID: 2}}}
		}, false},
		{"txan-unreferenced-translation", func(m *Model) {
			m.TextureAnimations = []TextureAnimation{{}, {Translation: r3Track(3, []int32{0, 100}, [][4]float32{{}, {1}})}}
		}, false},
		{"txan-scaling", func(m *Model) {
			m.TextureAnimations = []TextureAnimation{{Scaling: r3Track(3, []int32{0, 100}, [][4]float32{{1, 1, 1}, {2, 3, 1}})}}
		}, false},
		{"txan-rotation", func(m *Model) {
			m.TextureAnimations = []TextureAnimation{{Rotation: r3Track(4, []int32{0, 100}, [][4]float32{{0, 0, 0, 1}, {0, 0, 1, 0}})}}
		}, false},
		{"unused-helper", func(m *Model) {
			m.Nodes = append(m.Nodes, Node{Kind: "HELP", ObjectID: 2, FileObjectID: 15, ParentID: -1, Flags: 8, Translation: r3Track(3, []int32{0, 100}, [][4]float32{{}, {10}})})
			m.Pivots = append(m.Pivots, [3]float32{})
			m.SourceNodes = append([]Node(nil), m.Nodes...)
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := r4StaticModel()
			tc.edit(m)
			r4Pair(t, r3Compile(t, m), r4Input(10), r4Input(75), tc.equals)
		})
	}
	t.Run("txan-presence-not-just-value", func(t *testing.T) {
		m := r4StaticModel()
		m.TextureAnimations = []TextureAnimation{{Scaling: r3Track(3, []int32{200}, [][4]float32{{1, 1, 1}})}}
		d := r3Compile(t, m)
		a, b := r4Input(10), r4Input(210)
		b.Time.Sequence = 1
		r4Pair(t, d, a, b, false)
		if len(d.samplePlan.tracks) != 1 || !d.samplePlan.tracks[0].preservePresence {
			t.Fatal("TXAN没有count存在性依赖")
		}
	})
}

func TestR4ClassicKeyWorldCameraAndFloatBits(t *testing.T) {
	t.Run("world-opacity-bits", func(t *testing.T) {
		d := r3Compile(t, r4StaticModel())
		for _, edit := range []func(*ClassicSampleInput){
			func(in *ClassicSampleInput) { in.InstanceWorld[12] = 1 },
			func(in *ClassicSampleInput) { in.InstanceWorld[0] = 2 },
			func(in *ClassicSampleInput) { in.InstanceWorld[12] = math.Float32frombits(0x80000000) },
			func(in *ClassicSampleInput) { in.Opacity = 254 },
		} {
			a, b := r4Input(10), r4Input(10)
			edit(&b)
			r4Pair(t, d, a, b, false)
		}
	})
	for _, tc := range []struct {
		name                  string
		flags                 uint32
		singleTrack, retained bool
		eye, direction        bool
	}{
		{"independent", 0, false, false, false, false},
		{"billboard", 8, false, true, false, true},
		{"anchored-no-hanim", 0x80, false, false, false, false},
		{"anchored-with-hanim", 0x80, true, true, true, false},
		{"both", 0x88, false, true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := r4StaticModel()
			m.Nodes[0].Flags = tc.flags
			if tc.singleTrack {
				// CameraAnchored单标志不保HANIM；单键TRS使本分支真正进入节点采样。
				m.Nodes[0].Translation = r3Track(3, []int32{0}, [][4]float32{{}})
			}
			if tc.flags&0x80 != 0 {
				m.Pivots[0] = [3]float32{0, 0, 10}
			}
			m.SourceNodes = append([]Node(nil), m.Nodes...)
			d := r3Compile(t, m)
			if info := d.Info(); info.HasAnimationHandle != tc.retained || info.CameraDependent != (tc.eye || tc.direction) {
				t.Fatalf("夹具HANIM/相机资格不符：%+v", info)
			}
			a, b := r4Input(10), r4Input(90)
			b.Camera.Target = [3]float32{1, 2, 3}
			r4Pair(t, d, a, b, true)
			b = a
			b.Camera.Eye[0]++
			r4Pair(t, d, a, b, !tc.eye)
			if tc.eye {
				one, firstErr := d.NewSampler().sampleR3Reference(a)
				two, secondErr := d.NewSampler().sampleR3Reference(b)
				if firstErr != nil || secondErr != nil || reflect.DeepEqual(one.Groups, two.Groups) {
					t.Fatalf("固定R3相机正文未实际改变：first=%v，second=%v", firstErr, secondErr)
				}
			}
			b = a
			b.Camera.Direction = [3]float32{0, 1, 0}
			r4Pair(t, d, a, b, !tc.direction)
			if tc.flags == 8 {
				b.Camera.Direction = [3]float32{}
				// finite输入可先形成key，但不能由此授予数学成功；方向改变须miss。
				if r4Key(t, d, a).Equivalent(r4Key(t, d, b)) {
					t.Fatal("退化方向命中旧成功body")
				}
				_, actual := d.NewSampler().Sample(b)
				_, old := d.NewSampler().sampleR3Reference(b)
				if actual == nil || old == nil || actual.Error() != old.Error() {
					t.Fatal(actual, old)
				}
			}
		})
	}
}

func TestR4ClassicKeyConcurrentDefinition(t *testing.T) {
	m := r4StaticModel()
	m.GlobalSequences = []uint32{20}
	m.Nodes[0].Translation = r3Track(3, []int32{0, 10}, [][4]float32{{}, {10}})
	m.Nodes[0].Translation.GlobalSequence = 0
	m.TextureAnimations = []TextureAnimation{{Translation: r3Track(3, []int32{0, 100}, [][4]float32{{}, {.5}})}}
	d := r3Compile(t, m)
	info, geometry := d.Info(), d.ExportGeometry()
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			sampler, reference := d.NewSampler(), d.NewSampler()
			for i := 0; i < 24; i++ {
				in := r4Input(int32(i * 4))
				in.Time.GlobalElapsedMS = uint32(i)
				in.InstanceWorld[12] = float32(id * 100)
				key, err := d.PrepareSampleKey(in)
				if err != nil || !key.Equivalent(key) {
					errs <- fmt.Errorf("worker%d key：%v", id, err)
					return
				}
				out, err := sampler.Sample(in)
				old, oldErr := reference.sampleR3Reference(in)
				if err != nil || oldErr != nil || !r4SameBody(out, old) {
					errs <- fmt.Errorf("worker%d正文：%v / %v", id, err, oldErr)
					return
				}
			}
		}(worker)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	if info != d.Info() || !reflect.DeepEqual(geometry, d.ExportGeometry()) || classicRetainedBytes(d, 32) != d.Info().RetainedBytes {
		t.Fatal("只读proof/采样懒写定义或漏记冷plan")
	}
}

func r4BenchmarkModel(bones int, mode string) *Model {
	m := r4StaticModel()
	m.Sequences = m.Sequences[:1]
	m.Nodes = make([]Node, bones)
	m.Pivots = make([][3]float32, bones)
	m.Geosets[0].MatrixGroups = make([][]uint32, bones)
	m.Geosets[0].VertexGroups = []byte{0, 1, 0}
	for i := range m.Nodes {
		n := Node{Kind: "BONE", ObjectID: int32(i), FileObjectID: int32(i + 100), ParentID: -1}
		if mode != "static" && mode != "camera" {
			n.Translation = r3Track(3, []int32{0, 50, 100}, [][4]float32{{}, {float32(i + 1)}, {float32(i + 2)}})
			if mode == "step" {
				n.Translation.Interpolation = 0
			}
			if mode == "global" {
				n.Translation.GlobalSequence = 0
			}
		}
		if mode == "camera" {
			n.Flags = 8
		}
		m.Nodes[i] = n
		m.Geosets[0].MatrixGroups[i] = []uint32{uint32(i)}
	}
	m.SourceNodes = append([]Node(nil), m.Nodes...)
	if mode == "global" {
		m.GlobalSequences = []uint32{101}
	}
	return m
}

var r4BenchmarkBody ClassicSample

func BenchmarkR4ClassicSampleReuse(b *testing.B) {
	for _, shape := range []struct {
		name, mode string
		bones      int
		cold       bool
	}{
		{"ColdNoTracks", "static", 2, true},
		{"WarmPaused", "paused", 64, false},
		{"WarmStep", "step", 64, false},
		{"Continuous64", "continuous", 64, false},
		{"Continuous128", "continuous", 128, false},
		{"Global64", "global", 64, false},
		{"Camera64", "camera", 64, false},
	} {
		b.Run(shape.name, func(b *testing.B) {
			d := r3Compile(b, r4BenchmarkModel(shape.bones, shape.mode))
			for _, proof := range []bool{false, true} {
				name := "Reference"
				if proof {
					name = "Proof"
				}
				b.Run(name, func(b *testing.B) {
					// Definition冷编译在计时外；Cold每op新建sampler与空cache，其余覆盖完整采样/冻结链。
					sampler := d.NewSampler()
					initial := r4Input(25)
					if shape.mode == "step" {
						initial.Time.FrameMS = 1
					}
					var old ClassicSample
					var key ClassicSampleKey
					var err error
					if proof {
						key, err = d.PrepareSampleKey(initial)
						if err == nil {
							old, err = sampler.Sample(initial)
						}
					} else {
						old, err = sampler.sampleR3Reference(initial)
					}
					if err != nil {
						b.Fatal(err)
					}
					old = r4FreezeSample(old)
					var calls, reused, copied uint64
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						in := r4Input(int32((i + 1) % 100))
						in.Time.GlobalElapsedMS = uint32(i + 1)
						switch shape.mode {
						case "paused":
							in = initial
						case "step":
							in.Time.FrameMS = int32(1 + i%49)
						case "global":
							in.Time.FrameMS = 25
						case "camera":
							if i%2 == 0 {
								in.Camera.Direction = [3]float32{0, 1, 0}
							}
						}
						if shape.cold {
							sampler = d.NewSampler()
							key = ClassicSampleKey{}
						}
						var out ClassicSample
						if proof {
							next, e := d.PrepareSampleKey(in)
							if e != nil {
								b.Fatal(e)
							}
							if next.Equivalent(key) {
								out = old
								out.Time = in.Time
								reused++
							} else {
								out, err = sampler.Sample(in)
								calls++
								if err == nil {
									out = r4FreezeSample(out)
									copied += uint64(len(out.Groups)) * 48
									old, key = out, next
								}
							}
						} else {
							out, err = sampler.sampleR3Reference(in)
							calls++
							if err == nil {
								out = r4FreezeSample(out)
								copied += uint64(len(out.Groups)) * 48
							}
						}
						if err != nil {
							b.Fatal(err)
						}
						r4BenchmarkBody = out
					}
					b.StopTimer()
					b.ReportMetric(float64(calls)/float64(b.N), "sampler-calls/op")
					b.ReportMetric(float64(reused)/float64(b.N), "reused/op")
					b.ReportMetric(float64(copied)/float64(b.N), "copied-B/op")
					b.ReportMetric(float64(unsafe.Sizeof(ClassicSampleKey{})), "key-B")
					b.ReportMetric(float64(unsafe.Sizeof(d.samplePlan))+float64(cap(d.samplePlan.tracks))*float64(unsafe.Sizeof(classicSampleTrackUse{})), "plan-B")
					b.ReportMetric(float64(d.Info().RetainedBytes), "definition-B")
					bodyBytes := len(r4BenchmarkBody.Groups)*48 + len(r4BenchmarkBody.Geosets)*int(unsafe.Sizeof(ClassicGeosetSample{})) + len(r4BenchmarkBody.Layers)*int(unsafe.Sizeof(ClassicLayerSample{})) + len(r4BenchmarkBody.TextureMatrices)*int(unsafe.Sizeof(ClassicTextureMatrixSample{}))
					b.ReportMetric(float64(bodyBytes), "body-B")
				})
			}
		})
	}
}
