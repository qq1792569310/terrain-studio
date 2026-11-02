package jpegscan

import (
	"bytes"
	"math"
	"math/bits"
	"testing"
)

func TestJPEGDecodeIDCTPreservesPixels(t *testing.T) {
	t.Run("八输出保持各自浮点次序", func(t *testing.T) {
		var weights [8][8]float64
		const sqrt2 = 1.41421356237309504880
		for u := 0; u < 8; u++ {
			cu := 1.0
			if u == 0 {
				cu = 1 / sqrt2
			}
			for x := 0; x < 8; x++ {
				weights[x][u] = cu * math.Cos((2*float64(x)+1)*float64(u)*math.Pi/16) / 2
			}
		}
		check := func(values [8]float64) {
			t.Helper()
			got := idctDot8(&values)
			for x := 0; x < 8; x++ {
				// 独立沿旧单输出循环求和，不消费产品权重或其它输出的中间值。
				var want float64
				for u := 0; u < 8; u++ {
					want += weights[x][u] * values[u]
				}
				if math.Float64bits(got[x]) != math.Float64bits(want) {
					t.Fatalf("输出%d改变原浮点结果：输入=%v 实际=%g 原值=%g", x, values, got[x], want)
				}
			}
		}
		for _, values := range [][8]float64{
			{}, {4, -4, 12, -12, 28, -28, 1, -1},
			{4097, -4096, 1023, -1024, 63, -64, 7, -8},
			{0.5, -0.5, 1.5, -1.5, 0.125, -0.125, 0.25, -0.25},
		} {
			check(values)
		}
		for x := 0; x < 8; x++ {
			for _, boundary := range []float64{-1.5, -0.5, 0.5, 1.5} {
				for _, target := range []float64{math.Nextafter(boundary, math.Inf(-1)), boundary, math.Nextafter(boundary, math.Inf(1))} {
					check([8]float64{target / weights[x][0]})
				}
			}
		}
	})
	t.Run("八输出与整块变换零额外堆分配", func(t *testing.T) {
		values := [8]float64{4, -8, 15, -16, 23, -42, 108, -127}
		var original, got [64]int32
		var ac uint64
		for i := range original {
			original[i] = int32((i*37)%127 - 63)
			if i != 0 && original[i] != 0 {
				ac |= uint64(1) << uint(i)
			}
		}
		var outputs [8]float64
		allocations := testing.AllocsPerRun(100, func() {
			outputs = idctDot8(&values)
			got = original
			idct(&got, ac)
		})
		if allocations != 0 || got != r86tDenseIDCT(original) || outputs == ([8]float64{}) {
			t.Fatal("八输出变换新增堆分配或改变原整数", allocations)
		}
	})
	t.Run("内核保持原舍入", func(t *testing.T) {
		check := func(block [64]int32) {
			t.Helper()
			want := r86tDenseIDCT(block)
			var ac uint64
			for i := 1; i < len(block); i++ {
				if block[i] != 0 {
					ac |= uint64(1) << uint(i)
				}
			}
			got := block
			idct(&got, ac)
			if got != want {
				t.Fatalf("变换改变原整数结果：输入=%v\n实际=%v\n原值=%v", block, got, want)
			}
		}
		for _, dc := range []int32{-4097, -2048, -28, -12, -4, -1, 0, 1, 4, 12, 28, 2047, 4097} {
			block := [64]int32{dc}
			check(block)
		}
		for i := 1; i < 64; i++ {
			for _, value := range []int32{-1023, 1023} {
				block := [64]int32{12}
				block[i] = value
				check(block)
			}
		}
		// DC跨半整数附近，行列交流同时存在，令两趟八输出均到达原Round断言。
		for dc := int32(-36); dc <= 36; dc++ {
			check([64]int32{0: dc, 1: 4, 8: -4, 9: 1})
		}
		for sample := 0; sample < 8; sample++ {
			var block [64]int32
			for i := range block {
				block[i] = int32((i*37+sample*19)%127 - 63)
			}
			check(block)
			for row := 1; row < 8; row += 2 {
				for col := 1; col < 8; col++ {
					block[row*8+col] = 0
				}
			}
			check(block)
		}
	})
	for _, tc := range []struct {
		name                    string
		width, height, channels int
		restart                 int
		zeroQuant               bool
	}{
		{"单分量非均匀边缘", 13, 9, 1, 0, false},
		{"三分量边缘与重启", 17, 9, 3, 1, false},
		{"四分量零量化边缘与重启", 17, 17, 4, 2, true},
		// 跨两个MCU，让第四分量消费后续含AC块，避免仅首个DC块形成常值。
		{"四分量原量化直接像素", 17, 13, 4, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, want := r86tJPEG(t, tc.width, tc.height, tc.channels, tc.restart, tc.zeroQuant)
			got, err := Decode(data)
			if err != nil {
				t.Fatal("合法冻结系数夹具未到达像素断言", err)
			}
			if got.Width != want.Width || got.Height != want.Height || got.AdobeTransform != want.AdobeTransform || len(got.Components) != len(want.Components) {
				t.Fatalf("解码图像声明变化：实际=%+v，原值=%+v", got, want)
			}
			for c, expected := range want.Components {
				varied := false
				for _, value := range expected.Samples[1:] {
					varied = varied || value != expected.Samples[0]
				}
				if !varied {
					t.Fatal("夹具未形成非均匀分量", c)
				}
				actual := got.Components[c]
				if actual.ID != expected.ID || actual.H != expected.H || actual.V != expected.V || !bytes.Equal(actual.Samples, expected.Samples) {
					t.Fatalf("第%d分量改变原像素：实际=%v，原值=%v", c, actual.Samples, expected.Samples)
				}
			}
		})
	}
}

// 冻结来源：2c63d9e 的 internal/jpegscan/jpeg.go:738-802。
// 独立保留旧权重生成、整块直流公式和两趟稠密左到右求和，不调用产品变换或权重。
func r86tDenseIDCT(block [64]int32) [64]int32 {
	var weights [8][8]float64
	const sqrt2 = 1.41421356237309504880
	for u := 0; u < 8; u++ {
		cu := 1.0
		if u == 0 {
			cu = 1 / sqrt2
		}
		for x := 0; x < 8; x++ {
			weights[x][u] = cu * math.Cos((2*float64(x)+1)*float64(u)*math.Pi/16) / 2
		}
	}
	onlyDC := true
	for _, value := range block[1:] {
		if value != 0 {
			onlyDC = false
			break
		}
	}
	if onlyDC {
		value := int32(math.Round(weights[0][0] * (weights[0][0] * float64(block[0]))))
		for i := range block {
			block[i] = value
		}
		return block
	}
	var tmp [8][8]float64
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			var sum float64
			for u := 0; u < 8; u++ {
				sum += weights[x][u] * float64(block[y*8+u])
			}
			tmp[x][y] = sum
		}
	}
	for x := 0; x < 8; x++ {
		for y := 0; y < 8; y++ {
			var sum float64
			for v := 0; v < 8; v++ {
				sum += weights[y][v] * tmp[x][v]
			}
			block[y*8+x] = int32(math.Round(sum))
		}
	}
	return block
}

// 夹具直接编码已知系数的顺序扫描；期望从系数经冻结旧公式生成，不解码 got 回填。
func r86tJPEG(t *testing.T, width, height, channels, restart int, zeroQuant bool) ([]byte, *Image) {
	t.Helper()
	order := [64]int{
		0, 1, 8, 16, 9, 2, 3, 10,
		17, 24, 32, 25, 18, 11, 4, 5,
		12, 19, 26, 33, 40, 48, 41, 34,
		27, 20, 13, 6, 7, 14, 21, 28,
		35, 42, 49, 56, 57, 50, 43, 36,
		29, 22, 15, 23, 30, 37, 44, 51,
		58, 59, 52, 45, 38, 31, 39, 46,
		53, 60, 61, 54, 47, 55, 62, 63,
	}
	var quant [64]byte
	for i := range quant {
		quant[i] = byte(1 + i%3)
	}
	if zeroQuant {
		quant[2], quant[16] = 0, 0
	}
	data := []byte{0xff, 0xd8}
	segment := func(marker byte, body []byte) {
		n := len(body) + 2
		data = append(data, 0xff, marker, byte(n>>8), byte(n))
		data = append(data, body...)
	}
	dqt := []byte{0}
	for _, natural := range order {
		dqt = append(dqt, quant[natural])
	}
	segment(0xdb, dqt)
	// 直流类别0..11用4位码；交流EOB、ZRL及全部run/size1..10用8位码。
	dht := make([]byte, 17)
	dht[4] = 12
	for i := 0; i < 12; i++ {
		dht = append(dht, byte(i))
	}
	acHeader := make([]byte, 17)
	acHeader[0], acHeader[8] = 0x10, 162
	dht = append(dht, acHeader...)
	dht = append(dht, 0, 0xf0)
	for run := 0; run < 16; run++ {
		for size := 1; size <= 10; size++ {
			dht = append(dht, byte(run<<4|size))
		}
	}
	segment(0xc4, dht)
	hs, vs := make([]int, channels), make([]int, channels)
	maxH, maxV := 1, 1
	if channels > 1 {
		maxH, maxV = 2, 2
	}
	sof := []byte{8, byte(height >> 8), byte(height), byte(width >> 8), byte(width), byte(channels)}
	sos := []byte{byte(channels)}
	for c := 0; c < channels; c++ {
		hs[c], vs[c] = 1, 1
		if c == 0 {
			hs[c], vs[c] = maxH, maxV
		}
		sof = append(sof, byte(c+1), byte(hs[c]<<4|vs[c]), 0)
		sos = append(sos, byte(c+1), 0)
	}
	segment(0xc0, sof)
	if restart > 0 {
		segment(0xdd, []byte{byte(restart >> 8), byte(restart)})
	}
	segment(0xda, append(sos, 0, 63, 0))
	var current byte
	pending := 0
	put := func(value uint32, count int) {
		for shift := count - 1; shift >= 0; shift-- {
			current = current<<1 | byte(value>>uint(shift)&1)
			pending++
			if pending == 8 {
				data = append(data, current)
				if current == 0xff {
					data = append(data, 0)
				}
				current, pending = 0, 0
			}
		}
	}
	align := func() {
		if pending > 0 {
			put((uint32(1)<<uint(8-pending))-1, 8-pending)
		}
	}
	amplitude := func(value int32) (int, uint32) {
		magnitude := value
		if magnitude < 0 {
			magnitude = -magnitude
		}
		size := bits.Len32(uint32(magnitude))
		if value < 0 {
			value += (int32(1) << uint(size)) - 1
		}
		return size, uint32(value)
	}
	native := make([][]byte, channels)
	widths, heights := make([]int, channels), make([]int, channels)
	for c := range native {
		widths[c] = (width*hs[c] + maxH - 1) / maxH
		heights[c] = (height*vs[c] + maxV - 1) / maxV
		native[c] = make([]byte, widths[c]*heights[c])
	}
	predictors := make([]int32, channels)
	mcu, blockIndex, rst := 0, 0, byte(0)
	for my := 0; my < (height+8*maxV-1)/(8*maxV); my++ {
		for mx := 0; mx < (width+8*maxH-1)/(8*maxH); mx++ {
			if restart > 0 && mcu > 0 && mcu%restart == 0 {
				align()
				data = append(data, 0xff, 0xd0+rst)
				rst = (rst + 1) & 7
				clear(predictors)
			}
			for c := 0; c < channels; c++ {
				for by := 0; by < vs[c]; by++ {
					for bx := 0; bx < hs[c]; bx++ {
						block := [64]int32{int32((blockIndex%9-4)*13 + c*11)}
						switch blockIndex % 6 {
						case 1:
							block[1], block[3], block[7] = 17, -9, 5
						case 2:
							block[8], block[16], block[40] = 21, -13, 7
						case 3:
							block[9], block[18], block[63] = -23, 17, -5
						case 4:
							for i := 1; i < 64; i++ {
								block[i] = int32((i*11+blockIndex*3+c*5)%31 - 15)
							}
						case 5:
							block[2], block[16] = 37, -19
						}
						size, value := amplitude(block[0] - predictors[c])
						put(uint32(size), 4)
						put(value, size)
						predictors[c] = block[0]
						run := 0
						for k := 1; k < 64; k++ {
							coefficient := block[order[k]]
							if coefficient == 0 {
								run++
								continue
							}
							for run >= 16 {
								put(1, 8)
								run -= 16
							}
							size, value = amplitude(coefficient)
							put(uint32(2+run*10+size-1), 8)
							put(value, size)
							run = 0
						}
						if run > 0 {
							put(0, 8)
						}
						for i := range block {
							block[i] *= int32(quant[i])
						}
						pixels := r86tDenseIDCT(block)
						for y := 0; y < 8; y++ {
							py := (my*vs[c]+by)*8 + y
							for x := 0; x < 8; x++ {
								px := (mx*hs[c]+bx)*8 + x
								if px < widths[c] && py < heights[c] {
									value := max(0, min(255, pixels[y*8+x]+128))
									native[c][py*widths[c]+px] = byte(value)
								}
							}
						}
						blockIndex++
					}
				}
			}
			mcu++
		}
	}
	align()
	data = append(data, 0xff, 0xd9)
	want := &Image{Width: width, Height: height, AdobeTransform: -1}
	for c := 0; c < channels; c++ {
		samples := make([]byte, width*height)
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				samples[y*width+x] = native[c][(y*vs[c]/maxV)*widths[c]+x*hs[c]/maxH]
			}
		}
		want.Components = append(want.Components, Plane{ID: byte(c + 1), H: hs[c], V: vs[c], Samples: samples})
	}
	return data, want
}
