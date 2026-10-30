package weather

import (
	"fmt"
	"math"
	"reflect"
	"testing"
)

func TestR71WeatherSimulation(t *testing.T) {
	oracle := readMath(t)
	if len(oracle.Births) != 20 {
		t.Fatal("缺原20出生例")
	}
	for i, tc := range oracle.Births {
		d := testDefinition("RA71")
		d.Velocity, d.Variation = tc.Input.Velocity, tc.Input.Variation
		p, err := Compile(1, d)
		if err != nil {
			t.Fatal(err)
		}
		// 此组是原19F640受控纯核输入，角度已是原字段弧度，不冒SLK设置器路径。
		p.latitude, p.longitude = tc.Input.Latitude, tc.Input.Longitude
		e := emitter{profile: p, flags: tc.Input.Flags, random: newRandom(tc.Input.Seed), width: tc.Input.Width, length: tc.Input.Length, published: identity()}
		// 旧oracle producer setup将可选matrix写入E+408；省略时才用单位矩阵。
		if tc.Input.Matrix != nil {
			e.published = *tc.Input.Matrix
		}
		got := e.spawn(tc.Input.DT)
		for axis := 0; axis < 3; axis++ {
			closeFloat(t, fmt.Sprintf("出生%d P%d", i, axis), got.Position[axis], tc.Output.Position[axis], 0)
			closeFloat(t, fmt.Sprintf("出生%d V%d", i, axis), got.Velocity[axis], tc.Output.Velocity[axis], 2)
		}
		closeFloat(t, "出生age", got.Age, tc.Output.Age, 0)
		if got.Phase != tc.Output.Phase || e.random.value != tc.RandomState[0] || e.random.indices != tc.RandomState[1] {
			t.Fatal("出生私有六词／phase不符", i)
		}
	}
	d := testDefinition("RA71")
	d.LifeSpan = .125
	p, _ := Compile(1, d)
	s := testSystem(t)
	r := testAdd(t, s, p, RectNative{-511, -511, -1, -1}, 0)
	testHost(t, s, true, nil)
	testCall(t, s, NativeCall{Kind: Enable, Handle: r.Handle, Enabled: true})
	dt := float32(.5)
	testHost(t, s, true, &dt)
	e := s.grids[0].emitters[0]
	if len(e.particles) != 1 || len(e.alive) != 0 || e.carry != 3 || e.random.value != 3724953294 || s.emptyRandom.value != 381586089 {
		t.Fatal("容量／成功出生carry／同次寿终／共享流不符", e.carry, s.emptyRandom)
	}
	emptyTrial := s.Clone()
	privateBefore := emptyTrial.grids[0].emitters[0].random
	zeroStep := float32(0)
	for i := 0; i < 11; i++ {
		testHost(t, emptyTrial, true, &zeroStep)
	}
	if emptyTrial.emptyRandom.value != 76468503 || emptyTrial.grids[0].emitters[0].particles != nil || emptyTrial.grids[0].emitters[0].random != privateBefore {
		t.Fatal("原共享第12word释放门／流分离不符")
	}
	testHost(t, s, true, &dt)
	if e.carry != 6 {
		t.Fatal("满池仍按请求扣carry", e.carry)
	}
	before := s.Clone()
	testHost(t, s, false, &dt)
	if e.random != before.grids[0].emitters[0].random || s.emptyRandom != before.emptyRandom || !reflect.DeepEqual(e.particles, before.grids[0].emitters[0].particles) {
		t.Fatal("总门关闭仍推进")
	}
	if geo, err := BuildGeometry(s.Freeze(s.stamp), GeometryInput{WorldToNativeView: identity()}); err != nil || len(geo.Quads) != 0 {
		t.Fatal("总门关闭仍画oldAlive", err)
	}
	testHost(t, s, true, nil)
	poolRandom := s.emptyRandom
	testHost(t, s, true, nil)
	if s.emptyRandom != poolRandom {
		t.Fatal("无HostStep消费共享流")
	}
	zero := float32(0)
	testHost(t, s, true, &zero)
	if s.emptyRandom == poolRandom {
		t.Fatal("真0步空池未消费共享流")
	}
	// reset按原首项／末项填洞回槽；不改carry、flags或私有seed。
	for i, tc := range oracle.Resets {
		e := emitter{flags: tc.Before.Flags, carry: tc.Before.Carry, random: randomState{tc.Before.Seed[0], tc.Before.Seed[1]}, alive: []uint32{4, 2, 7, 1}, free: []uint32{3}}
		e.reset()
		if !reflect.DeepEqual(e.free, []uint32{3, 4, 1, 7, 2}) || len(e.alive) != 0 || e.carry != tc.After.Carry || e.flags != tc.After.Flags || e.random != (randomState{tc.After.Seed[0], tc.After.Seed[1]}) {
			t.Fatal("reset状态或顺序不符", i)
		}
	}
	// 真负／大秒差走原clamp，而非另一时基；单个disable仍推进并绘制oldAlive。
	d = testDefinition("RA71")
	d.Acceleration = 3
	p, _ = Compile(1, d)
	s = testSystem(t)
	r = testAdd(t, s, p, RectNative{-511, -511, -1, -1}, 0)
	testHost(t, s, true, nil)
	testCall(t, s, NativeCall{Kind: Enable, Handle: r.Handle, Enabled: true})
	dt = .125
	testHost(t, s, true, &dt)
	e = s.grids[0].emitters[0]
	initialMotion := e.particles[e.alive[0]]
	if initialMotion.Position[2] != 239.9765625 || initialMotion.Velocity[2] != -128.375 {
		t.Fatal("原加速度逐f32积分不符", initialMotion)
	}
	testCall(t, s, NativeCall{Kind: Enable, Handle: r.Handle, Enabled: false})
	born := e.random
	age := e.particles[e.alive[0]].Age
	dt = 10
	testHost(t, s, true, &dt)
	if e.random != born || e.particles[e.alive[0]].Age != float32(age+.5) || e.particles[e.alive[0]].Position[2] != 175.4140625 || e.particles[e.alive[0]].Velocity[2] != -129.875 {
		t.Fatal("disable拦了oldAlive或大dt没clamp")
	}
	geo, err := BuildGeometry(s.Freeze(s.stamp), GeometryInput{WorldToNativeView: identity()})
	if err != nil || len(geo.Quads) != 2 {
		t.Fatal("disable过滤了存活draw", err)
	}
	old := e.particles[e.alive[0]]
	dt = -1
	testHost(t, s, true, &dt)
	if e.particles[e.alive[0]].Age != old.Age {
		t.Fatal("负dt未归0")
	}
	checkpoint := s.Clone()
	bad := float32(math.NaN())
	if _, err = s.Host(testStamp(s), HostInput{ManagerGate: true, Presented: []GridID{0}, EmissionQuality: 1, Step: &bad}); err == nil || !reflect.DeepEqual(s, checkpoint) {
		t.Fatal("坏Host破坏当前态")
	}
	// local入口只在纯核受控flags覆盖，不能冒普通Weather.slk可设置此位。
	a := emitter{profile: p, flags: 0x203, random: newRandom(0), width: 512, length: 512, published: identity()}
	b := a
	b.flags &^= 0x200
	b.published[9] = 100
	pa, pb := a.spawn(.125), b.spawn(.125)
	if pb.Position[0] != float32(pa.Position[0]+100) || pa.Velocity != pb.Velocity || a.random != b.random {
		t.Fatal("local/world出生分支混同")
	}
	// 原0x20分支的受控基类输入：dt=0出生、同次推进，不能改成连续rate*dt。
	burst := testSystem(t)
	testAdd(t, burst, p, RectNative{-511, -511, -1, -1}, 0)
	burst.grids[0].emitters[0].flags |= 0x20
	dt = .125
	testHost(t, burst, true, &dt)
	be := burst.grids[0].emitters[0]
	if len(be.alive) != 8 || be.flags&0x20 != 0 || be.carry != 0 {
		t.Fatal("一次出生分支被合成连续出生")
	}
	for _, slot := range be.alive {
		if be.particles[slot].Age != .125 {
			t.Fatal("一次出生使用了连续age抖动")
		}
	}
}
