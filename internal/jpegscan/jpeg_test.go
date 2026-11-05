package jpegscan

import (
	"bytes"
	"errors"
	"math"
	"math/bits"
	"strings"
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

func TestJPEGValidatePreservesDecodeOutcome(t *testing.T) {
	checkValid := func(t *testing.T, data []byte, want *Image) {
		t.Helper()
		original := bytes.Clone(data)
		frame, err := Validate(data)
		if err != nil || frame != (Frame{Width: want.Width, Height: want.Height, Components: len(want.Components)}) {
			t.Fatal("合法JPEG未返回独立预期元信息", frame, err)
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal("默认Decode未到达原像素断言", err)
		}
		if decoded.Width != want.Width || decoded.Height != want.Height || decoded.AdobeTransform != want.AdobeTransform || len(decoded.Components) != len(want.Components) {
			t.Fatal("默认Decode改变帧声明", decoded)
		}
		for c, expected := range want.Components {
			actual := decoded.Components[c]
			if actual.ID != expected.ID || actual.H != expected.H || actual.V != expected.V || !bytes.Equal(actual.Samples, expected.Samples) {
				t.Fatal("验证后默认Decode改变独立预期像素", c)
			}
		}
		if !bytes.Equal(data, original) {
			t.Fatal("验证或默认解码修改输入")
		}
	}
	checkError := func(t *testing.T, data []byte, want string, unsupported bool) {
		t.Helper()
		original := bytes.Clone(data)
		_, decodeErr := Decode(data)
		frame, validateErr := Validate(data)
		if decodeErr == nil || validateErr == nil || !strings.HasPrefix(decodeErr.Error(), want) || validateErr.Error() != decodeErr.Error() {
			t.Fatal("验证改变原冷错误或夹具未到目标错误", decodeErr, validateErr, want)
		}
		if frame != (Frame{}) || errors.Is(decodeErr, ErrUnsupported) != unsupported || errors.Is(validateErr, ErrUnsupported) != unsupported {
			t.Fatal("验证泄漏失败元信息或改变不支持分类", frame, decodeErr, validateErr)
		}
		if !bytes.Equal(data, original) {
			t.Fatal("错误路径修改输入")
		}
	}
	for _, tc := range []struct {
		width, height, channels, restart int
		zeroQuant                        bool
	}{
		{13, 9, 1, 0, false},
		{17, 9, 2, 0, false},
		{17, 9, 3, 1, false},
		{17, 17, 4, 2, true},
	} {
		data, want := r86tJPEG(t, tc.width, tc.height, tc.channels, tc.restart, tc.zeroQuant)
		checkValid(t, data, want)
	}
	t.Run("纯熵消费保逐块状态与零量化幅值", func(t *testing.T) {
		// 既有独立编码器产生六块：DC、稀疏／稠密AC及末块量化为零的非零幅值。
		data, want := r86tJPEG(t, 48, 8, 1, 0, true)
		checkValid(t, data, want)
		d := &decoder{data: data, adobe: -1}
		if err := d.parse(); err != nil {
			t.Fatal("受控熵流未到原单扫描入口", err)
		}
		materialized, discarded := d.scan[0], d.scan[0]
		outputBits := bitReader{data: data, pos: d.pos}
		discardBits := outputBits
		var firstBits bitReader
		for i, predicted := range []int32{-52, -39, -26, -13, 0, 13} {
			var block [64]int32
			ac, err := d.decodeCoefficients(&outputBits, &materialized, &block)
			if err != nil {
				t.Fatal("合法实际系数流失败", i, err)
			}
			nilAC, err := d.decodeCoefficients(&discardBits, &discarded, nil)
			if err != nil || nilAC != 0 || materialized.dcPred != predicted || discarded.dcPred != predicted || block[0] != predicted {
				t.Fatal("无输出消费改变DC预测器或泄漏AC位图", i, err, nilAC, materialized.dcPred, discarded.dcPred, block[0])
			}
			if outputBits.pos != discardBits.pos || outputBits.n != discardBits.n || outputBits.bits != discardBits.bits || outputBits.atMark != discardBits.atMark {
				t.Fatal("无输出消费改变逐块位流状态", i)
			}
			if i == 0 {
				// 首DC类别6共4+6位，加8位EOB，须精确消费18位而非提前跳块。
				if outputBits.pos != d.pos+3 || outputBits.n != 6 {
					t.Fatal("首块未消费冻结18位", outputBits.pos-d.pos, outputBits.n)
				}
				firstBits = outputBits
			}
			if i == 1 && (block[1] != 34 || block[3] != -9 || block[7] != 10 || ac != 0x8a) {
				t.Fatal("非零AC的旧系数／位图改变", block[1], block[3], block[7], ac)
			}
			if i == 5 && (block[2] != 0 || block[16] != 0 || ac != 0) {
				t.Fatal("零量化幅值未保原无AC输出", block[2], block[16], ac)
			}
		}
		if outputBits.pos != len(data)-2 || outputBits.n < 0 || outputBits.n > 7 {
			t.Fatal("完整六块未止于原EOI之前", outputBits.pos, outputBits.n)
		}
		// 来源为原decodeBlock越界padding资格；即使无平面仍须消费首块和DC差分。
		padding := d.scan[0]
		paddingBits := bitReader{data: data, pos: d.pos}
		if err := d.decodeBlock(&paddingBits, &padding, padding.comp.blocksY, 0); err != nil {
			t.Fatal("填充块消费失败", err)
		}
		if padding.dcPred != -52 || paddingBits.pos != firstBits.pos || paddingBits.n != firstBits.n || paddingBits.bits != firstBits.bits || paddingBits.atMark != firstBits.atMark || padding.comp.buf != nil {
			t.Fatal("填充块未完整消费或错误物化平面")
		}
	})
	t.Run("顺序验证不创建分量平面", func(t *testing.T) {
		data, _ := r86tJPEG(t, 17, 17, 4, 2, true)
		// 来源为本轮jpeg.go的validateOnly分支；直接核共享熵路径未创建分量缓冲。
		d := &decoder{data: data, adobe: -1, validateOnly: true}
		if err := d.parse(); err != nil {
			t.Fatal(err)
		}
		if err := d.decodeScan(); err != nil {
			t.Fatal(err)
		}
		for _, c := range d.comps {
			if c.buf != nil {
				t.Fatal("顺序验证仍创建分量平面", c.id)
			}
		}
	})
	for _, tc := range []struct {
		name        string
		progressive bool
		channels    int
	}{
		{"渐进四分量完整回退", true, 4},
		{"顺序分量多扫描完整回退", false, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := r86aeMultiScanJPEG(tc.progressive, tc.channels)
			want := &Image{Width: 8, Height: 8, AdobeTransform: -1}
			for c := 1; c <= tc.channels; c++ {
				want.Components = append(want.Components, Plane{ID: byte(c), H: 1, V: 1, Samples: bytes.Repeat([]byte{128}, 64)})
			}
			// 真SOF2或首SOS分量子集须实际进入原standard分支，不能只调用API。
			d := &decoder{data: data, adobe: -1}
			if err := d.parse(); err != nil || d.progressive != tc.progressive || (!d.progressive && len(d.scan) == len(d.comps)) {
				t.Fatal("合法多扫描夹具没有形成原回退资格", err)
			}
			checkValid(t, data, want)
			sos := bytes.Index(data, []byte{0xff, 0xda})
			entropy := sos + 2 + (int(data[sos+2])<<8 | int(data[sos+3]))
			checkError(t, data[:entropy], "jpegscan: 多扫描 JPEG 解码失败:", false)
		})
	}
	base, want := r86tJPEG(t, 13, 9, 1, 0, false)
	marker := func(data []byte, value byte) int {
		t.Helper()
		at := bytes.Index(data, []byte{0xff, value})
		if at < 0 {
			t.Fatal("冻结夹具缺少目标标记", value)
		}
		return at
	}
	dqt, dht, sof, sos := marker(base, 0xdb), marker(base, 0xc4), marker(base, 0xc0), marker(base, 0xda)
	entropy := sos + 2 + (int(base[sos+2])<<8 | int(base[sos+3]))
	alter := func(at int, value byte) []byte {
		data := bytes.Clone(base)
		data[at] = value
		return data
	}
	// r86tJPEG的DC类别6首块为-52；DHT首AC符号是8位EOB。
	badAC := alter(dht+50, 0x0f)
	badAC[dqt+6] = 0 // 即使对应量化为零，幅值仍须完整读取。
	badRun := alter(dht+50, 0xf1)
	badRun = append(badRun[:entropy], 0x62, 0xc0, 0, 0, 0, 3, 0xff, 0xd9)
	badCode := append(bytes.Clone(base[:entropy]), 0xff, 0, 0xff, 0, 0xff, 0xd9)
	edge, _ := r86tJPEG(t, 1, 1, 3, 0, false)
	edgeSOS := marker(edge, 0xda)
	edgeEntropy := edgeSOS + 2 + (int(edge[edgeSOS+2])<<8 | int(edge[edgeSOS+3]))
	for _, tc := range []struct {
		name        string
		data        []byte
		want        string
		unsupported bool
	}{
		{"缺SOI", []byte{0xff}, "jpegscan: 缺少 SOI 标记", false},
		{"量化表未定义", alter(dqt+4, 1), "jpegscan: 使用了未定义的量化表 0", false},
		{"哈夫曼表未定义", alter(sos+6, 0x10), "jpegscan: 使用了未定义的哈夫曼表", false},
		{"DC类别越界", alter(dht+27, 17), "jpegscan: 直流位宽 17 非法", false},
		{"DC幅值截断", base[:entropy+1], "jpegscan: 直流数据提前结束", false},
		{"零量化AC幅值截断", badAC[:entropy+3], "jpegscan: 交流数据提前结束", false},
		{"AC游程越界", badRun, "jpegscan: 交流游程越界", false},
		{"填充字节后非法码", badCode, "jpegscan: 非法哈夫曼码", false},
		// 首有效块占18位，第三字节余位不足下一填充块的DC幅值。
		{"边缘填充块仍消费熵", edge[:edgeEntropy+3], "jpegscan: 直流数据提前结束", false},
		{"原不支持分类", alter(sof+1, 0xc3), "jpegscan: 不支持的 JPEG 特性: SOF 标记", true},
	} {
		t.Run(tc.name, func(t *testing.T) { checkError(t, tc.data, tc.want, tc.unsupported) })
	}
	t.Run("保持原尾EOI处理", func(t *testing.T) {
		checkValid(t, base[:len(base)-2], want)
	})
	t.Run("保持重启错误与原编号范围", func(t *testing.T) {
		data, want := r86tJPEG(t, 17, 9, 3, 1, false)
		rst := marker(data, 0xd0)
		bad := bytes.Clone(data)
		bad[rst+1] = 0xd9
		checkError(t, bad, "jpegscan: 重启位置不是 RSTn 标记", false)
		checkError(t, data[:rst+1], "jpegscan: 缺少重启标记", false)
		data[rst+1] = 0xd7
		checkValid(t, data, want)
	})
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

// 独立编码零系数的真多扫描JPEG；DQT全1、DC0与AC EOB均为单比特码，原分量全128。
func r86aeMultiScanJPEG(progressive bool, components int) []byte {
	data := []byte{0xff, 0xd8}
	segment := func(marker byte, body []byte) {
		n := len(body) + 2
		data = append(data, 0xff, marker, byte(n>>8), byte(n))
		data = append(data, body...)
	}
	dqt := make([]byte, 65)
	for i := 1; i < len(dqt); i++ {
		dqt[i] = 1
	}
	segment(0xdb, dqt)
	var dht []byte
	for _, table := range []byte{0, 0x10} {
		dht = append(dht, table, 1)
		dht = append(dht, make([]byte, 15)...)
		dht = append(dht, 0)
	}
	segment(0xc4, dht)
	sof := []byte{8, 0, 8, 0, 8, byte(components)}
	for c := 1; c <= components; c++ {
		sof = append(sof, byte(c), 0x11, 0)
	}
	sofMarker := byte(0xc0)
	if progressive {
		sofMarker = 0xc2
	}
	segment(sofMarker, sof)
	if progressive {
		sos := []byte{byte(components)}
		for c := 1; c <= components; c++ {
			sos = append(sos, byte(c), 0)
		}
		segment(0xda, append(sos, 0, 0, 0))
		data = append(data, byte((1<<uint(8-components))-1))
	}
	for c := 1; c <= components; c++ {
		sos := []byte{1, byte(c), 0, 0, 63, 0}
		value := byte(0x3f)
		if progressive {
			sos[3], value = 1, 0x7f
		}
		segment(0xda, sos)
		data = append(data, value)
	}
	return append(data, 0xff, 0xd9)
}
