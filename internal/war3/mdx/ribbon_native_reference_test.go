package mdx

import (
	"math"
	"testing"
)

func TestR16RibbonNativeTrackPublicationStateGLBSAndKRTX(t *testing.T) {
	seq := []ClassicSequenceInfo{{Start: 0, End: 600, Compiled: true}}
	track := &classicTrack{keys: []TrackKey{{Frame: 100, Value: [4]float32{2}}, {Frame: 800, Value: [4]float32{8}}}, global: 0, interpolation: 1, dimensions: 1, compiledCount: 2}
	cache := 0
	a, b, r, n, step := ribbonPair(track, 0, 0, []uint32{900}, []uint32{1000}, seq, &cache)
	if a.Frame != 800 || b.Frame != 100 || r != -1 || n != 2 || step {
		t.Fatal("原D600负分母被P替代", a, b, r, n, step)
	}
	track.global = -1
	track.windows = []TrackWindow{{Count: 1}}
	track.integer = true
	track.keys[0].TextureID = 7
	if _, _, w := ribbonSample(track, 0, 0, nil, nil, seq, true, true, &cache); w {
		t.Fatal("单key F真误写")
	}
	if _, v, w := ribbonSample(track, 0, 0, nil, nil, seq, false, true, &cache); !w || v != 7 {
		t.Fatal("单key首次未写")
	}
	track.windows[0].Count = 0
	if _, v, w := ribbonSample(track, 0, 0, nil, nil, seq, false, true, &cache); !w || v != 0 {
		t.Fatal("空range不是总key0无写")
	}
	track.global = 0
	track.windows = nil
	for mode := uint32(1); mode <= 3; mode++ {
		track.interpolation = mode
		if _, v, w := ribbonSample(track, 0, 0, []uint32{400}, []uint32{1000}, seq, true, true, &cache); !w || v != 0 {
			t.Fatal("KRTX空leaf应发布temp0", mode, v, w)
		}
	}
	ring := newRibbonRing(RibbonEmitterDefinition{Capacity: 4, Rows: 1, Columns: 1, LifeSpan: 1, Alpha: 1, Color: [3]float32{1, 1, 1}, HeightAbove: 3})
	ring.above = 11
	ring.publishProperties(ribbonEmitterDefinition{}, ribbonController{flags: 1}, seq, nil, RIBBVisibilityLegacy, RIBBScalarLegacy, RIBBTextureSlotLegacy)
	if ring.above != 11 || ring.flags&1 == 0 {
		t.Fatal("无key覆盖旧值或VS默认门丢失")
	}
	left, right := TrackKey{Value: [4]float32{2, 4, 8}, OutTan: [4]float32{4, 8, 16}}, TrackKey{Value: [4]float32{8, 16, 32}, InTan: [4]float32{12, 24, 48}}
	if got := ribbonCubic(&left, &right, .25, 2, 3); got != ([3]float32{2.9375, 5.875, 11.75}) {
		t.Fatal("原Horner权重／向量FST", got)
	}
	if got := ribbonCubic(&left, &right, .25, 3, 1)[0]; got != 4.34375 {
		t.Fatal("原Bezier scalar权重", got)
	}
}
func TestR16RibbonNativeRingCeilTTLWrapAndBezier(t *testing.T) {
	r := newRibbonRing(RibbonEmitterDefinition{Capacity: 10, Rows: 1, Columns: 1, LifeSpan: 2, EmissionRate: 4, HeightAbove: 1, HeightBelow: 1, Alpha: 1})
	r.world(classicIdentity48())
	if err := r.step(0, RIBBTextureSlotLegacy); err != nil {
		t.Fatal(err)
	}
	m := classicIdentity48()
	m[9] = 4
	r.world(m)
	if err := r.step(250, RIBBTextureSlotLegacy); err != nil {
		t.Fatal(err)
	}
	if r.distance() != 1 || r.head != 1 || r.ages[0] != 0 || r.vertices[0].Position != ([3]float32{4, -1, 0}) {
		t.Fatal("独立1词阈值或当前点位置", r.head, r.tail, r.ages, r.vertices[:4])
	}
	// 两向量嵌套式：s*(a+t*ta)+t*(b-s*tb)，非线性中间值独立手算2.75。
	if got := ribCurve([3]float32{0}, [3]float32{8}, [3]float32{4}, [3]float32{0}, .25)[0]; got != 2.75 {
		t.Fatal("原嵌套混合落点", got)
	}
	r.ages[r.tail] = 1.75
	r.world(m)
	if err := r.step(500, RIBBTextureSlotLegacy); err != nil {
		t.Fatal(err)
	}
	if r.tail != 1 {
		t.Fatal("TTL相等未先剪")
	}
	r.lastTick = math.MaxUint32 - 99
	r.head, r.tail = 0, 0
	r.carry = 0
	r.world(m)
	if err := r.step(150, RIBBTextureSlotLegacy); err != nil {
		t.Fatal(err)
	}
	if r.distance() != 1 {
		t.Fatal("DWORD回绕250ms未按无符号差")
	}
	r.world(m)
	if err := r.step(3000, RIBBTextureSlotLegacy); err != nil || r.head != r.tail || r.carry != 0 {
		t.Fatal("life大gap未归零", err)
	}
}
func TestR16RibbonNativeGravityUVAndHighCapacityWORD(t *testing.T) {
	r := newRibbonRing(RibbonEmitterDefinition{Capacity: 40000, Rows: 2, Columns: 4, TextureSlot: 5, LifeSpan: 2, EmissionRate: 0, Gravity: 2, Alpha: 1})
	r.head = 1
	r.tail = 0
	r.ages[0] = .5
	r.vertices[0].Position[2] = 3
	r.vertices[1].Position[2] = 5
	r.lastTick = 1000
	if err := r.step(1250, RIBBTextureSlotLegacy); err != nil {
		t.Fatal(err)
	}
	if r.vertices[0].Position[2] != 3.625 || r.vertices[1].Position[2] != 5.625 || r.ages[0] != .75 {
		t.Fatal("重力符号／落位不符", r.vertices[:2])
	}
	if r.vertices[0].UV != ([2]float32{.5, .34375}) || r.vertices[1].UV != ([2]float32{1, .34375}) {
		t.Fatal("原slot除Columns或Rows交换", r.vertices[:2])
	}
	if r.words[65536] != 0 || r.vertices[65536] != (RibbonVertex{}) {
		t.Fatal("WORD未低16截断或原全槽初始化丢失")
	}
}
