package mdx

import (
	"math"
	"strings"
	"testing"
)

func TestR13PRE2PublishDeltaNativeIntegerAndPause(t *testing.T) {
	for _, tc := range []struct {
		current, previous int32
		first, paused     bool
		want              float32
	}{{1000, 0, false, false, 1}, {1234, 1000, false, false, float32(float64(234) * float64(math.Float32frombits(0x3a83126f)))}, {0, 1000, false, false, -1}, {1000, 0, true, false, 0}, {1000, 0, false, true, 0}, {math.MinInt32, math.MaxInt32, false, false, .001}} {
		if got := PRE2PublishDelta(tc.current, tc.previous, tc.first, tc.paused); math.Float32bits(got) != math.Float32bits(tc.want) {
			t.Fatal("原signed32/FST/暂停分域不符", tc, got)
		}
	}
}
func TestR13PRE2WeightedStandNativeRarityAndDrawCount(t *testing.T) {
	for _, tc := range []struct{ rarity, want float32 }{{0, 1}, {1, .5}, {2, .25}, {-1, 2}, {8, 1.0 / 256}} {
		got, err := p2sequenceWeight(tc.rarity)
		if err != nil || got != tc.want {
			t.Fatal("原1/pow归权不符", tc, got, err)
		}
	}
	sequences := []ClassicSequenceInfo{{Index: 0, Name: "Death", Compiled: true}, {Index: 1, Name: "stand", Rarity: 0, Compiled: true}, {Index: 2, Name: "STAND Rare", Rarity: 1, Compiled: true}, {Index: 3, Name: "Standing", Rarity: 8, Compiled: true}}
	process := r13Process(t, 1)
	tx, _ := process.Begin()
	first, err := SelectClassicStand(sequences, tx)
	if err != nil || first != 1 || tx.Draws() != 1 {
		t.Fatal("前缀候选/100+50+0/第一词不符", first, err, tx.Draws())
	}
	second, err := SelectClassicStand(sequences, tx)
	if err != nil || second != 2 || tx.Draws() != 2 {
		t.Fatal("原半开Range(1,150)/累加<=不符", second, err, tx.Draws())
	}
	tx.Abort()
	for _, tc := range []struct {
		name      string
		sequences []ClassicSequenceInfo
		want      int32
		draws     uint64
	}{{"无序列", nil, -1, 0}, {"无Stand", sequences[:1], 0, 0}, {"单候选仍抽", []ClassicSequenceInfo{{Index: 0, Name: "Stand", Compiled: true}}, 0, 1}, {"零权fallback", []ClassicSequenceInfo{{Index: 0, Name: "Stand", Rarity: 8, Compiled: true}}, 0, 0}, {"仅源未编译", []ClassicSequenceInfo{{Index: 0, Name: "Stand"}}, -1, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			tx, _ := process.Begin()
			defer tx.Abort()
			got, err := SelectClassicStand(tc.sequences, tx)
			if err != nil || got != tc.want || tx.Draws() != tc.draws {
				t.Fatal(got, err, tx.Draws())
			}
		})
	}
}
func TestR13PRE2TracksTRSPivotAndCurrentDrawWorld(t *testing.T) {
	source := string(r13PRE2Source(1, "", "", nil))
	source = strings.Replace(source, "static Speed 2,", "Speed 2 { Linear, 0: 2, 2000: 6, }", 1)
	source = strings.Replace(source, "static Variation 0.25,", "Variation 2 { Linear, 0: 0, 2000: 1, }", 1)
	source = strings.Replace(source, "static Latitude 30,", "Latitude 2 { Linear, 0: 0, 2000: 90, }", 1)
	source = strings.Replace(source, "static Gravity 1,", "Gravity 2 { Linear, 0: 0, 2000: 4, }", 1)
	source = strings.Replace(source, "static EmissionRate 8,", "EmissionRate 2 { Linear, 0: 4, 2000: 12, }", 1)
	source = strings.Replace(source, "static Width 4,", "Width 2 { Linear, 0: 0, 2000: 8, }", 1)
	source = strings.Replace(source, "static Length 6,", "Length 2 { Linear, 0: 2, 2000: 10, }", 1)
	source = strings.Replace(source, "PriorityPlane -2,", "Translation 2 { Linear, 0: {0,0,0}, 2000: {20,0,0}, } Visibility 2 { Linear, 0: 1, 2000: 0, } PriorityPlane -2,", 1)
	d, err := CompilePRE2([]byte(source), ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	s := r13System(t)
	key := PRE2ModelKey{"doc", 1, 1}
	r13Construct(t, s, d, key)
	in := r13Publish(1, 0)
	in.Time.FrameMS = 1000
	in.ModelWorld[12], in.ModelWorld[13], in.ModelWorld[14] = 10, 20, 30
	if err = s.PublishParams(key, in); err != nil {
		t.Fatal(err)
	}
	e := s.getEmitter(s.getModel(key).emitters[0])
	if math.Float32bits(e.world[8]) != 0x3f7fffff {
		t.Fatal("原固定Z旋转的m22早舍入被硬填1", e.world)
	}
	if e.parameters.speed != 4 || e.parameters.variation != .5 || e.parameters.gravity != 2 || e.parameters.rate != 8 || e.parameters.width != 4 || e.parameters.length != 6 || e.world[9] != 20 || e.world[10] != 20 || e.world[11] != 30 || e.sortCenter != ([3]float32{10, 20, 30}) || e.flags&0x81 != 0x81 || len(s.active) != 0 {
		t.Fatal("八轨道/原pivot栈/SortCenter/零发布门不符", e)
	}
	firstWorld := e.world
	in.Time.FrameMS = 2000
	if err = s.PublishParams(key, in); err != nil || e.flags&1 != 0 {
		t.Fatal("visibility未关闭连续发射", err)
	}
	for i := 0; i < 9; i++ {
		if math.Float32bits(e.world[i]) != math.Float32bits(firstWorld[i]) {
			t.Fatal("连续plain发布改变固定轴修正", i, firstWorld, e.world)
		}
	}
	if e.world[9] != 30 || e.world[10] != 20 || e.world[11] != 30 || e.parameters.speed != 6 || len(e.live) != 0 || len(s.active) != 0 {
		t.Fatal("连续零delta发布跳过真实pose或产生粒子", e)
	}
}
func TestR13PRE2ModelSpaceAndSquirtZeroStageThroughPublicSystem(t *testing.T) {
	for _, modelSpace := range []bool{false, true} {
		flags := ""
		if modelSpace {
			flags = "ModelSpace,"
		}
		source := string(r13PRE2Source(1, flags, "", nil))
		source = strings.ReplaceAll(source, "static Width 4", "static Width 0")
		source = strings.ReplaceAll(source, "static Length 6", "static Length 0")
		source = strings.ReplaceAll(source, "static Speed 2", "static Speed 0")
		source = strings.ReplaceAll(source, "static Gravity 1", "static Gravity 0")
		d, err := CompilePRE2([]byte(source), ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		s := r13System(t)
		key := PRE2ModelKey{"doc", 1, 1}
		r13Construct(t, s, d, key)
		in := r13Publish(1, .5)
		in.ModelWorld[12], in.ModelWorld[13], in.ModelWorld[14] = 10, 20, 30
		if err = s.PublishParams(key, in); err != nil {
			t.Fatal(err)
		}
		snapshot, err := s.Snapshot(PRE2SnapshotInput{s.stamp})
		if err != nil {
			t.Fatal(err)
		}
		e, _ := snapshot.Emitter(0)
		if len(e.Live) == 0 {
			t.Fatal("夹具没有出生")
		}
		want := [3]float32{10, 20, 30}
		if modelSpace {
			want = [3]float32{}
		}
		if e.Live[0].Particle.Position != want {
			t.Fatal("ModelSpace在出生阶段错误应用WORLD", e.Live[0].Particle.Position, want)
		}
	}
	source := string(r13PRE2Source(1, "Squirt,", "", nil))
	source = strings.Replace(source, "static EmissionRate 8,", "EmissionRate 2 { DontInterp, 0: 0, 1000: 8, }", 1)
	source = strings.Replace(source, "Time 0.5", "Time 0", 1)
	d, err := CompilePRE2([]byte(source), ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	s := r13System(t)
	key := PRE2ModelKey{"doc", 1, 1}
	r13Construct(t, s, d, key)
	in := r13Publish(1, .01)
	in.Time.FrameMS = 0
	if err = s.PublishParams(key, in); err != nil {
		t.Fatal(err)
	}
	if err = s.Step(0); err != nil {
		t.Fatal(err)
	}
	in.Time.FrameMS = 1000
	in.Deltas[0].Seconds = -.01
	if err = s.PublishParams(key, in); err != nil {
		t.Fatal(err)
	}
	snapshot, err := s.Snapshot(PRE2SnapshotInput{s.stamp})
	if err != nil {
		t.Fatal(err)
	}
	e, _ := snapshot.Emitter(0)
	if len(e.Live) != 8 || e.Live[0].Particle.Age != 0 || e.Live[0].Particle.Stage != 0 {
		t.Fatal("原负差clamp0的Squirt零段路径未贯通", e)
	}
	sample, err := SamplePRE2Stage(d.PRE2Emitters()[0].Stages[0], e.Live[0].Particle.Age)
	if err != nil || !math.IsNaN(float64(sample.Scale)) {
		t.Fatal("合法零段被变成整个模型错误", sample, err)
	}
}

func TestR13PRE2SharedTransformAndShoreWorldNativeLeaf(t *testing.T) {
	if p2PublicationRotationErr != nil {
		t.Fatal(p2PublicationRotationErr)
	}
	// 固定12字在R86l实施前冻结，保原p2zRotation的非理想正交结果。
	wantRotation := [12]uint32{0xb33bbd2e, 0x3f800000, 0, 0xbf800000, 0xb33bbd2e, 0, 0, 0, 0x3f7fffff, 0, 0, 0}
	for i, want := range wantRotation {
		if got := math.Float32bits(p2PublicationRotation[i]); got != want {
			t.Fatalf("固定旋转第%d字：got=%08x want=%08x", i, got, want)
		}
	}
	left := ClassicMatrix48{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	right := ClassicMatrix48{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37}
	if got := p2multiply48(left, right); got != (ClassicMatrix48{49, 59, 69, 142, 173, 204, 254, 313, 372, 422, 520, 618}) {
		t.Fatal("发布矩阵的整数仿射结果不符", got)
	}
	if got := p2sortCenter(left, [3]float32{2, 3, 5}); got != ([3]float32{59, 70, 81}) {
		t.Fatal("发布中心的整数仿射结果不符", got)
	}
	right = classicIdentity48()
	right[0] = float32(math.Inf(1))
	if got := p2multiply48(classicIdentity48(), right); !math.IsInf(float64(got[0]), 1) || !math.IsNaN(float64(got[1])) || !math.IsNaN(float64(got[2])) {
		t.Fatal("发布矩阵删除了内部IEEE零乘积", got)
	}
	left = classicIdentity48()
	left[0] = math.MaxFloat32
	if got := p2sortCenter(left, [3]float32{2, 0, 0}); !math.IsInf(float64(got[0]), 1) || got[1] != 0 || got[2] != 0 {
		t.Fatal("发布中心末尾f32溢出分类不符", got)
	}
	m := ClassicMatrix48{1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 0, 0}
	p := [3]float32{1, -1e20, 1e20}
	if got := p2sortCenter(m, p); got != ([3]float32{1, 1, 1}) {
		t.Fatal("4BA540没有保(z+y)+x+T", got)
	}
	if got := p2transform(m, p, false); got != ([3]float32{1, 0, 0}) {
		t.Fatal("4BA600 x特殊次序或w0失效", got)
	}
	if got := PRE2TransformDrawPoint(m, p); got != ([3]float32{}) {
		t.Fatal("1AA530绘制点没有逐f32保原轴序", got)
	}
	if got := PRE2TransformDirection(m, p); got != ([3]float32{}) {
		t.Fatal("1AA660绘制方向没有逐f32保原轴序", got)
	}
	identity := classicIdentity48()
	if PRE2MultiplyMatrices(identity, m) != m || PRE2MultiplyMatrices(m, identity) != m {
		t.Fatal("1AA2B0绘制左右参数或translation域倒置")
	}
	for _, angle := range []float32{0, math.Float32frombits(0x3fc90fdb)} {
		world, err := ShoreModelWorld([3]float32{10, 20, 30}, angle)
		if err != nil || world[12] != 10 || world[13] != 20 || world[14] != 30 || world[15] != 1 {
			t.Fatal("shore单位scale的原实例world不符", world, err)
		}
		if angle == 0 && world[10] != 1 {
			t.Fatal("零角误走旋转")
		}
		if angle != 0 && (math.Float32bits(world[0]) != 0xb33bbd2e || math.Float32bits(world[10]) != 0x3f7fffff || world[1] != 1 || world[4] != -1) {
			t.Fatal("4BA8F0先FST(1-cos)丢失", world)
		}
	}
	checkWorldBits := func(t *testing.T, got, want [16]float32) {
		t.Helper()
		for i := range got {
			if math.Float32bits(got[i]) != math.Float32bits(want[i]) {
				t.Fatalf("岸浪WORLD第%d字不同：got=%08x want=%08x", i, math.Float32bits(got[i]), math.Float32bits(want[i]))
			}
		}
	}
	t.Run("岸浪连续重定位保旋转", func(t *testing.T) {
		angle := math.Float32frombits(0x3fc90fdb)
		world, err := ShoreModelWorld([3]float32{1, 2, 3}, angle)
		if err != nil {
			t.Fatal(err)
		}
		for _, position := range [][3]float32{{10, -20, 30}, {10, -20, 31.25}, {-5, 4, 31.25}} {
			want, e := ShoreModelWorld(position, angle)
			if e != nil {
				t.Fatal(e)
			}
			world, err = RepositionShoreModelWorld(world, position, angle)
			if err != nil {
				t.Fatal(err)
			}
			checkWorldBits(t, world, want)
		}
		if allocations := testing.AllocsPerRun(10, func() {
			world, err = RepositionShoreModelWorld(world, [3]float32{7, 8, 9}, angle)
		}); err != nil || allocations != 0 {
			t.Fatal("合法岸浪重定位仍分配或失败", allocations, err)
		}
	})
	t.Run("岸浪重定位阈值与正负零", func(t *testing.T) {
		negativeZero := math.Float32frombits(0x80000000)
		position := [3]float32{negativeZero, 0, negativeZero}
		for _, tc := range []struct {
			angleBits, wantZeroBits uint32
		}{{0, 0x80000000}, {0x80000000, 0x80000000}, {0x347fffff, 0x80000000}, {0x34800000, 0}, {0xb4800000, 0}} {
			angle := math.Float32frombits(tc.angleBits)
			world, err := ShoreModelWorld([3]float32{1, 2, 3}, angle)
			if err != nil {
				t.Fatal(err)
			}
			got, err := RepositionShoreModelWorld(world, position, angle)
			if err != nil {
				t.Fatal(err)
			}
			if math.Float32bits(got[12]) != tc.wantZeroBits || math.Float32bits(got[13]) != 0 || math.Float32bits(got[14]) != tc.wantZeroBits {
				t.Fatal("原旋转阈值的负零平移分支改变", tc, got)
			}
			want, err := ShoreModelWorld(position, angle)
			if err != nil {
				t.Fatal(err)
			}
			checkWorldBits(t, got, want)
		}
	})
	t.Run("岸浪重定位非有限仍拒绝", func(t *testing.T) {
		world, err := ShoreModelWorld([3]float32{1, 2, 3}, 1)
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			position [3]float32
			angle    float32
		}{
			{[3]float32{float32(math.NaN()), 2, 3}, 1},
			{[3]float32{1, float32(math.Inf(1)), 3}, 1},
			{[3]float32{1, 2, float32(math.Inf(-1))}, 1},
			{[3]float32{1, 2, 3}, float32(math.NaN())},
			{[3]float32{1, 2, 3}, float32(math.Inf(1))},
		} {
			want, wantErr := ShoreModelWorld(tc.position, tc.angle)
			got, gotErr := RepositionShoreModelWorld(world, tc.position, tc.angle)
			if wantErr == nil || gotErr == nil || gotErr.Error() != wantErr.Error() {
				t.Fatal("非有限岸浪重定位错误边界改变", tc, gotErr, wantErr)
			}
			checkWorldBits(t, got, want)
			checkWorldBits(t, got, [16]float32{})
		}
	})
}
