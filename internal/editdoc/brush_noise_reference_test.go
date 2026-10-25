package editdoc

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"testing"
)

// 直接转录同SHA原初始化字节与5A51F0；有理参考不调用产品Noise或随机核。
func r12NoiseDeltaReference(j uint32) *big.Rat {
	value := new(big.Rat).SetFrac64(int64(j)*13421773, 2097152)
	return value.Sub(value, big.NewRat(64, 1))
}

func r12RandomReference(state *uint32) uint32 {
	*state = uint32((uint64(*state)*214013 + 2531011) & 0xffffffff)
	return (*state / 65536) % 32768
}

func r12SeedForResidue(t testing.TB, j uint32) uint32 {
	t.Helper()
	for seed := uint32(0); seed < 65536; seed++ {
		state := seed
		if r12RandomReference(&state)%20 == j {
			return seed
		}
	}
	t.Fatalf("独立种子域未找到余数%d", j)
	return 0
}

func r12NoiseReference(seed TerrainSeed, rules BrushRules, begin BrushBegin, stamp BrushStamp, state uint32) ([]TerrainPointChange, uint32, int) {
	draws := 0
	noise := func() float64 {
		draws++
		value, _ := r12NoiseDeltaReference(r12RandomReference(&state) % 20).Float64()
		return value
	}
	changes := referenceHeightStampInput(seed, rules, begin, stamp, 0, noise)
	return changes, state, draws
}

func r12ApplyReference(seed TerrainSeed, changes []TerrainPointChange) []byte {
	out := bytes.Clone(seed.Points)
	for _, p := range changes {
		copy(out[(p.Y*seed.Width+p.X)*7:], p.After[:])
	}
	return out
}

func TestR12NoiseNativeReference(t *testing.T) {
	// 二十个raw8192金值由独立有理静态推导冻结，不从产品作者输出生成。
	wantRaw := [...]uint16{7936, 7961, 7987, 8012, 8038, 8064, 8089, 8115, 8140, 8166, 8192, 8217, 8243, 8268, 8294, 8320, 8345, 8371, 8396, 8422}
	for j, raw := range wantRaw {
		t.Run(fmt.Sprintf("余数%02d", j), func(t *testing.T) {
			seed := r12SeedForResidue(t, uint32(j))
			process := r8Process(t, seed)
			tx, err := process.Begin()
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Abort()
			got, err := noiseHeight(tx, 0)
			want, _ := r12NoiseDeltaReference(uint32(j)).Float64()
			if err != nil || math.Float64bits(got) != math.Float64bits(want) || tx.Draws() != 1 {
				t.Fatalf("扩展偏移或一次抽样不符：j=%d got=%016x want=%016x draws=%d err=%v", j, math.Float64bits(got), math.Float64bits(want), tx.Draws(), err)
			}
			if j == 10 && got != math.Ldexp(1, -20) {
				t.Fatal("原k*10-64非零小值被归零")
			}
			d, _ := r12NoiseFixture(t, 9, 9, seed, 85)
			before := d.pointValue(40)
			r12BeginNoise(t, d, "one", 1, BrushSquare)
			r8Stamp(t, d, "one", 1, 4, 4, false)
			wantPoint := before
			binary.LittleEndian.PutUint16(wantPoint[:], binary.LittleEndian.Uint16(before[:])&0xc000|raw)
			if d.pointValue(40) != wantPoint {
				t.Fatalf("原_ftol完整7B不符：got=%x want=%x", d.pointValue(40), wantPoint)
			}
		})
	}
	t.Run("固定九词跨chunk完整正文", func(t *testing.T) {
		d, process := r12NoiseFixture(t, 17, 17, 1, 85)
		seed, err := d.InitialScene()
		if err != nil {
			t.Fatal(err)
		}
		begin := r12BeginNoise(t, d, "nine", 2, BrushSquare)
		request := BrushStamp{StrokeID: "nine", Sequence: 1, World: pointWorld(d, 4, 4)}
		changes, state, count := r12NoiseReference(seed.Terrain, *d.brushRules, begin, request, 1)
		got, err := d.StampBrush(command(d, "nine-stamp"), request)
		if err != nil || !reflect.DeepEqual(got.Change.Points, changes) || count != 9 || state != 1766988168 || r8PeekRandom(t, process) != 24464 {
			t.Fatal("固定原序九词/完整松弛不符", err, count, state)
		}
		want := bytes.Clone(seed.Terrain.Points)
		values := [...]uint16{7961, 8115, 8294, 7936, 8166, 8038, 8396, 8396, 7987}
		n := 0
		for x := 3; x <= 5; x++ {
			for y := 3; y <= 5; y++ {
				at := (y*17 + x) * 7
				binary.LittleEndian.PutUint16(want[at:], binary.LittleEndian.Uint16(want[at:])&0xc000|values[n])
				n++
			}
		}
		if !bytes.Equal(r8Points(t, d), want) || !bytes.Equal(r12ApplyReference(seed.Terrain, changes), want) {
			t.Fatal("独立九点金值、完整280未改点或保留位不符")
		}
		mask := DirtyGeometry | DirtyBounds | DirtyGroundedObjects | DirtyShoreline | DirtyPathing
		if !reflect.DeepEqual(got.Change.DirtyChunks, []DirtyChunk{{0, 0, mask}, {1, 0, mask}, {0, 1, mask}, {1, 1, mask}}) {
			t.Fatal("跨块完整高度dirty不符", got.Change.DirtyChunks)
		}
	})
}
