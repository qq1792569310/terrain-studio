package weather

import (
	"math"
	"testing"
)

// R85守护：天气出生速度=发布姿态矩阵（1AA660，w0）×lati/long局部散布向量，且lati/long在
// 构造器744680里已乘π/180（docs/R85-RENDER-POLISH-PLAN.md §2）。数据取客户端Weather.slk的RAhr行
// （重雨：angx=angy=15、lati=4.5、long=180、veloc=-1200、var=0），来源为既有
// terrain-studio/tmp/environment-stage2/evidence/weather-definitions-private.json，不回填got。
func TestR85WeatherVelocityDirection(t *testing.T) {
	d := testDefinition("RAhr")
	d.Angles, d.Latitude, d.Longitude, d.Velocity, d.Variation = [2]float32{15, 15}, 4.5, 180, -1200, 0
	p, err := Compile(1, d)
	if err != nil {
		t.Fatal(err)
	}
	if p.latitude != radians(4.5) || p.longitude != radians(180) || p.angles != [2]float32{radians(15), radians(15)} {
		t.Fatal("lati/long或angx/angy未按构造器乘π/180", p.latitude, p.longitude, p.angles)
	}
	m, width, length := emitterTransform(RectNative{-512, -512, 0, 0}, 0, p)
	// 局部+Z经X、Y两轴旋转后的z分量与旋转正负约定无关，恒为cos(angx)·cos(angy)。
	axis := [3]float32{m[6], m[7], m[8]}
	if math.Abs(float64(axis[2])-math.Cos(15*math.Pi/180)*math.Cos(15*math.Pi/180)) > 1e-5 {
		t.Fatal("姿态矩阵未按angx/angy倾斜", axis)
	}
	coneCos := math.Cos(4.5 * math.Pi / 180)
	world := emitter{profile: p, flags: 3, random: newRandom(305419896), width: width, length: length, published: m}
	moved := world
	moved.published[9], moved.published[10], moved.published[11] = 1e5, -1e5, 7e4
	maxAngle := 0.0
	for n := 0; n < 64; n++ {
		a, b := world.spawn(.03), moved.spawn(.03)
		if a.Velocity != b.Velocity || a.Position == b.Position {
			t.Fatal("w0方向变换混入了平移，或出生位置未用平移", n)
		}
		v := a.Velocity
		speed := math.Sqrt(float64(v[0])*float64(v[0]) + float64(v[1])*float64(v[1]) + float64(v[2])*float64(v[2]))
		if math.Abs(speed-1200) > .05 {
			t.Fatal("速度模长不是veloc", n, speed)
		}
		// veloc为负：速度沿-axis；夹角须落在lati=4.5°锥内，雨滴全部向下。
		c := -(float64(v[0])*float64(axis[0]) + float64(v[1])*float64(axis[1]) + float64(v[2])*float64(axis[2])) / speed
		if c < coneCos-1e-5 || v[2] >= 0 {
			t.Fatal("雨滴离开4.5°锥或向上", n, v, c)
		}
		maxAngle = math.Max(maxAngle, math.Acos(math.Min(c, 1))*180/math.Pi)
	}
	// 原生天气不置+0x194 bit9也仍走lati/long散布，不能退化成全平行。
	if maxAngle < 1 {
		t.Fatal("lati散布丢失", maxAngle)
	}
}
