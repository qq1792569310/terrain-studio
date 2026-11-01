package weather

import (
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

// R88d守护（batch01 §2.3，A级）：ParticleEmitter_SpawnVelocity在+0x194 bit9（0x200）置位时
// 直接组装lati/long散布向量，不乘+0x198姿态矩阵；清位才乘。姿态取RAhr的15°倾斜（非单位旋转），
// 同种子两次出生逐词同步，置位结果须等于清位结果在乘姿态前的局部向量。
func TestR88dWeatherBit9SkipsPostureMatrix(t *testing.T) {
	d := testDefinition("RAhr")
	d.Angles, d.Latitude, d.Longitude, d.Velocity, d.Variation = [2]float32{15, 15}, 4.5, 180, -1200, 0
	p, err := Compile(1, d)
	if err != nil {
		t.Fatal(err)
	}
	m, width, length := emitterTransform(RectNative{-512, -512, 0, 0}, 0, p)
	local := emitter{profile: p, flags: 0x203, random: newRandom(305419896), width: width, length: length, published: m}
	world := local
	world.flags &^= 0x200
	for n := 0; n < 16; n++ {
		a, b := local.spawn(.03), world.spawn(.03)
		if b.Velocity != mdx.PRE2TransformDirection(mdx.ClassicMatrix48(m), a.Velocity) || a.Velocity == b.Velocity || local.random != world.random {
			t.Fatal("bit9置位仍乘姿态矩阵，或清位未乘", n, a.Velocity, b.Velocity)
		}
	}
}
