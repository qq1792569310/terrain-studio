package app

import (
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/water"
)

func r5AppWaterSource(t *testing.T) *render.WaterSource {
	t.Helper()
	d := render.WaterDefinition{
		Key: render.AssetKey{70}, TypeIndex: 0, RowID: "YSha", Cells: 2,
		Frames: []render.WaterTextureSlot{
			{Texture: render.AssetKey{80}, Profile: render.WaterSlotOrdinary},
			{Texture: render.AssetKey{81}, Profile: render.WaterSlotOrdinary},
			{Texture: render.AssetKey{82}, Profile: render.WaterSlotOrdinary},
			{Texture: render.AssetKey{83}, Profile: render.WaterSlotOrdinary},
		},
		TextureRate: 1, TextureOffset: 2,
		Motion:   render.WaterMotion{Max: [3]float32{256, 256, 16}, Rate: [3]float32{128, 0, 0}, ReverseUV: [2]bool{true, false}},
		MinDepth: 0, MaxDepth: 64, DeepLevel: 32,
		DepthRGBA:  [4][4]byte{{0, 0, 255, 32}, {0, 128, 255, 96}, {0, 0, 128, 128}, {0, 0, 64, 192}},
		GlobalRGBA: [4]byte{255, 255, 255, 255}, Lighting: true, FilterMode: 2, NativeSamplerFlags: 14,
	}
	s := &render.WaterSource{Definitions: []render.WaterDefinition{d}, GroundRules: water.GroundRules{MaxHeight: 1536}, Deformation: render.WaterDeformationNoneInPreview}
	hash, err := render.WaterCatalogHash(*s)
	if err != nil {
		t.Fatal(err)
	}
	s.Phase = render.WaterFrameInput{CatalogHash: hash, Types: []render.WaterPhaseState{{Definition: d.Key, Direction: [3]int32{1, 1, 1}}}}
	return s
}
func r5AppWaterClock(t *testing.T) *waterClock {
	t.Helper()
	w, err := newWaterClock(r5AppWaterSource(t))
	if err != nil {
		t.Fatal(err)
	}
	return w
}
func r5WaterEqual(t *testing.T, got, want render.WaterPhaseState) {
	t.Helper()
	if !sameWaterPhase(got, want) {
		t.Fatalf("水phase位值不一致：got=%+v want=%+v", got, want)
	}
}

func TestR5ControllerWaterConstructorAndFirstActualUpdate(t *testing.T) {
	now := time.Unix(100, 0)
	w := r5AppWaterClock(t)
	r5WaterEqual(t, w.states[0], render.WaterPhaseState{Definition: render.AssetKey{70}, Direction: [3]int32{1, 1, 1}})
	for n := 0; n < 3; n++ {
		if changed, err := w.advance(now.Add(time.Duration(n)*time.Hour), true); err != nil || changed {
			t.Fatal(changed, err)
		}
	}
	if !w.first || w.states[0].UpdateSerial != 0 || w.states[0].TextureIndex != 0 {
		t.Fatal("暂停冷构造被偷偷Advance(0)")
	}
	start := now.Add(3 * time.Hour)
	if changed, err := w.advance(start, false); err != nil || !changed {
		t.Fatal(changed, err)
	}
	s := w.states[0]
	if s.UpdateSerial != 1 || s.TextureIndex != 2 || s.TextureTime != 0 || s.Offset != ([3]float32{}) || w.first {
		t.Fatal("首次实际update未只应用原offset与边界", s)
	}
	if _, err := w.advance(start.Add(time.Second), false); err != nil {
		t.Fatal(err)
	}
	if got := w.states[0]; got.UpdateSerial != 2 || got.TextureTime != 1 || got.TextureIndex != 3 || got.Offset[0] != .5 {
		t.Fatal("水raw秒/帧索引与原单位不符", got)
	}
	// Advance(0)本来可能夹边；真正暂停必须保持原phase而不反复执行。
	w.states[0].Offset[0] = 2
	frozen := w.states[0]
	for n := 1; n <= 3; n++ {
		if _, err := w.advance(start.Add(time.Duration(n+1)*time.Hour), true); err != nil {
			t.Fatal(err)
		}
	}
	r5WaterEqual(t, w.states[0], frozen)
}

func TestR5ControllerWaterCumulativeMillisecondsKeepSubMillisecondRemainder(t *testing.T) {
	w := r5AppWaterClock(t)
	start := time.Unix(200, 0)
	if _, err := w.advance(start, false); err != nil {
		t.Fatal(err)
	}
	for n := 1; n <= 2500; n++ {
		if _, err := w.advance(start.Add(time.Duration(n)*400*time.Microsecond), false); err != nil {
			t.Fatal(n, err)
		}
	}
	// 独立规格：总1000个整数毫秒，而非2500个被逐帧floor成0的间隔。
	seconds := math.Float32frombits(0x3a83126f)
	var sum float32
	for n := 0; n < 1000; n++ {
		sum = float32(float64(sum) + float64(seconds))
	}
	if math.Float32bits(w.states[0].TextureTime) != math.Float32bits(sum) || w.previousMS != 1000 || w.states[0].UpdateSerial != 2501 {
		t.Fatal("亚毫秒被丢弃或实际更新序号被合并", w.states[0], w.previousMS, sum)
	}
	if w.states[0].TextureTime == 0 {
		t.Fatal("高帧率水动画长期停滞")
	}
}

func TestR5ControllerWaterRejectedStepDoesNotCommitOrTruncate(t *testing.T) {
	for _, test := range []struct {
		name    string
		prepare func(*waterClock)
		next    time.Duration
	}{
		{"backwards", func(*waterClock) {}, -time.Millisecond},
		{"delta-overflow", func(*waterClock) {}, time.Duration(uint64(math.MaxUint32)+1) * time.Millisecond},
		{"serial-saturation", func(w *waterClock) { w.states[0].UpdateSerial = math.MaxUint64 }, time.Second},
		{"invalid-previous", func(w *waterClock) { w.states[0].Direction[2] = 0 }, time.Second},
	} {
		t.Run(test.name, func(t *testing.T) {
			w := r5AppWaterClock(t)
			start := time.Unix(300, 0)
			if _, err := w.advance(start, false); err != nil {
				t.Fatal(err)
			}
			test.prepare(w)
			before := w.clone()
			if changed, err := w.advance(start.Add(test.next), false); err == nil || changed {
				t.Fatal("坏step被接纳", changed, err)
			}
			r5WaterEqual(t, w.states[0], before.states[0])
			if w.first != before.first || w.previousMS != before.previousMS || w.anchor != before.anchor || w.rejected == nil {
				t.Fatal("失败提交部分状态或丢错误身份")
			}
			rejected := *w.rejected
			if test.name == "delta-overflow" && rejected.DeltaMS != uint64(math.MaxUint32)+1 {
				t.Fatal("大delta被截断", rejected)
			}
			if _, err := w.advance(start.Add(time.Hour), true); err != nil {
				t.Fatal("失败后的挂起未保持相位", err)
			}
			if _, err := w.advance(start.Add(2*time.Hour), false); err == nil || *w.rejected != rejected {
				t.Fatal("后续帧清掉未接纳step", err, w.rejected)
			}
			r5WaterEqual(t, w.states[0], before.states[0])
		})
	}
}

func TestR5ControllerWaterSnapshotsSeparateAcceptedPreparedAndOwnedCopies(t *testing.T) {
	w := r5AppWaterClock(t)
	start := time.Unix(400, 0)
	if _, err := w.advance(start, false); err != nil {
		t.Fatal(err)
	}
	w.markPrepared(41)
	prepared := w.states[0]
	if _, err := w.advance(start.Add(time.Second), false); err != nil {
		t.Fatal(err)
	}
	state := w.snapshot()
	if !state.Present || state.ReadySampleSerial != 41 || state.Types[0].Accepted.UpdateSerial != 2 || state.Types[0].Prepared.UpdateSerial != 1 {
		t.Fatal("接纳相位与完整准备端点混合", state)
	}
	r5WaterEqual(t, state.Types[0].Prepared, prepared)
	frozen := w.input()
	state.Types[0].Accepted.Offset[0] = 999
	frozen.Types[0].Direction[0] = -1
	if w.states[0].Offset[0] == 999 || w.states[0].Direction[0] != 1 {
		t.Fatal("观察页/Prepare借值改变clock")
	}
	copy := w.clone()
	copy.states[0].Offset[1] = 3
	copy.prepared[0].TextureIndex = 1
	if reflect.DeepEqual(copy.states, w.states) || w.prepared[0].TextureIndex != 2 {
		t.Fatal("恢复候选与原phase共享可变slice")
	}
	if sameWaterPhase(render.WaterPhaseState{TextureTime: float32(math.Copysign(0, -1))}, render.WaterPhaseState{}) {
		t.Fatal("比较丢负零位")
	}
}

func TestR5ControllerWaterColdIdentityAndDeformationFailClosed(t *testing.T) {
	if got, err := newWaterClock(nil); got != nil || err != nil {
		t.Fatal(got, err)
	}
	for _, test := range []struct {
		name   string
		mutate func(*render.WaterSource)
	}{
		{"missing-phase", func(s *render.WaterSource) { s.Phase.Types = nil }},
		{"catalog-mismatch", func(s *render.WaterSource) { s.Definitions[0].TextureRate = 2 }},
		{"unknown-deformation", func(s *render.WaterSource) { s.Deformation = 0 }},
		{"active-deformation", func(s *render.WaterSource) { s.Deformation = render.WaterDeformationUnsupportedActive }},
		{"warm-in-cold", func(s *render.WaterSource) { s.Phase.Types[0].UpdateSerial = 1 }},
		{"missing-direction", func(s *render.WaterSource) { s.Phase.Types[0].Direction[2] = 0 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			s := r5AppWaterSource(t)
			test.mutate(s)
			if w, err := newWaterClock(s); err == nil || w != nil {
				t.Fatal("冷资格被放松", w, err)
			}
		})
	}
	s := r5AppWaterSource(t)
	s.Definitions[0].TextureOffset = -1
	hash, err := render.WaterCatalogHash(*s)
	if err != nil {
		t.Fatal(err)
	}
	s.Phase.CatalogHash = hash
	w, err := newWaterClock(s)
	if err != nil {
		t.Fatal("合法int32 offset被猜成坏冷资源", err)
	}
	if _, err = w.advance(time.Unix(500, 0), false); err == nil || !strings.Contains(err.Error(), "负贴图索引") {
		t.Fatal("实际有符号余数失败未保留", err)
	}
}
