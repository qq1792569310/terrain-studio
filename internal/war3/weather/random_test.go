package weather

import (
	"encoding/json"
	"math"
	"os"
	"terrainstudiokaijuv3/internal/gamedata"
	"testing"
)

type mathOracle struct {
	Seeds []struct {
		Seed                     uint32
		Initial, Sequence, Final []uint32
	}
	Births []struct {
		Input struct {
			Seed, Flags                                                 uint32
			Width, Length, Latitude, Longitude, Velocity, Variation, DT float32
			Matrix                                                      *[12]float32
		}
		Output      Particle
		RandomState [2]uint32
	}
	Matrices []struct {
		Rect          RectNative
		Altitude      float32
		Angles        [2]float32
		Width, Length float32
		Matrix        [12]float32
	}
	Appearances []struct {
		Definition           gamedata.WeatherDefinition
		Age                  float32
		Phase                uint32
		RGBABytes            [4]uint8
		HeadFrame, TailFrame uint32
		Scale                float32
	}
	Resets []struct {
		Before, After struct {
			Alive uint32
			Carry float32
			Seed  [2]uint32
			Flags uint32
		}
	}
	Regions []struct {
		MapBounds, Rect       RectNative
		GridWidth, GridHeight uint32
		Indices               []GridID
	}
}

func readMath(t *testing.T) mathOracle {
	t.Helper()
	raw, err := os.ReadFile("testdata/native_math_r71.json")
	if err != nil {
		t.Fatal(err)
	}
	var out mathOracle
	if err = json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}
func closeFloat(t *testing.T, label string, got, want float32, ulps int) {
	t.Helper()
	if got == want {
		return
	}
	if math.IsNaN(float64(got)) && math.IsNaN(float64(want)) {
		return
	}
	step := math.Abs(float64(math.Nextafter32(want, float32(math.Inf(1)))) - float64(want))
	if math.IsNaN(float64(got)) || math.Abs(float64(got)-float64(want)) > step*float64(ulps) {
		t.Fatalf("%s got=%g/%08x want=%g/%08x", label, got, math.Float32bits(got), want, math.Float32bits(want))
	}
}
func TestR71WeatherRandom(t *testing.T) {
	oracle := readMath(t)
	if len(oracle.Seeds) != 9 {
		t.Fatal("缺原九seed表")
	}
	for i, tc := range oracle.Seeds {
		r := newRandom(tc.Seed)
		if r.value != tc.Initial[0] || r.indices != tc.Initial[1] {
			t.Fatalf("seed%d初态", i)
		}
		for j, want := range tc.Sequence {
			if got := r.next(); got != want {
				t.Fatalf("seed%d word%d %d != %d", i, j, got, want)
			}
		}
		if r.value != tc.Final[0] || r.indices != tc.Final[1] {
			t.Fatalf("seed%d终态", i)
		}
	}
	// 原两个DWORD可按值暖接续；私有流推进不碰另一空池流。
	private, shared := newRandom(0), newRandom(1)
	checkpoint := private
	_ = private.next()
	if shared != newRandom(1) || checkpoint.next() != private.value {
		t.Fatal("随机流串接或checkpoint重seed")
	}
	if unitWord(381586089) != .4886065721511841 {
		t.Fatal("原首word的mantissa采样改变")
	}
}
