package blp_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/jpegscan"
	"terrainstudiokaijuv3/internal/war3/blp"
)

// 夹具按 JPEG 标记独立写入全零系数；每个分量的固定样本值为 128。
func r86aeJPEG(width, height, components int, mode string, restart bool) []byte {
	data := []byte{0xff, 0xd8}
	segment := func(marker byte, body []byte) {
		n := len(body) + 2
		data = append(data, 0xff, marker, byte(n>>8), byte(n))
		data = append(data, body...)
	}
	quant := append([]byte{0}, bytes.Repeat([]byte{1}, 64)...)
	segment(0xdb, quant)
	dc, ac := make([]byte, 18), make([]byte, 18)
	dc[1], ac[0], ac[1] = 1, 0x10, 1
	segment(0xc4, append(dc, ac...))
	sof := []byte{8, byte(height >> 8), byte(height), byte(width >> 8), byte(width), byte(components)}
	for i := 0; i < components; i++ {
		sof = append(sof, byte(i+1), 0x11, 0)
	}
	marker := byte(0xc0)
	if mode == "渐进" {
		marker = 0xc2
	}
	segment(marker, sof)
	if restart {
		segment(0xdd, []byte{0, 1})
	}
	if mode == "渐进" {
		sos := []byte{byte(components)}
		for i := 0; i < components; i++ {
			sos = append(sos, byte(i+1), 0)
		}
		segment(0xda, append(sos, 0, 0, 0))
		data = append(data, byte((1<<uint(8-components))-1))
		for i := 0; i < components; i++ {
			segment(0xda, []byte{1, byte(i + 1), 0, 1, 63, 0})
			data = append(data, 0x7f)
		}
	} else if mode == "分量多扫描" {
		for i := 0; i < components; i++ {
			segment(0xda, []byte{1, byte(i + 1), 0, 0, 63, 0})
			data = append(data, 0x3f)
		}
	} else {
		sos := []byte{byte(components)}
		for i := 0; i < components; i++ {
			sos = append(sos, byte(i+1), 0)
		}
		segment(0xda, append(sos, 0, 63, 0))
		mcus := ((width + 7) / 8) * ((height + 7) / 8)
		if restart {
			bits := components * 2
			for i := 0; i < mcus; i++ {
				if i > 0 {
					data = append(data, 0xff, byte(0xd0+(i-1)%8))
				}
				data = append(data, byte((1<<uint(8-bits))-1))
			}
		} else {
			bits := mcus * components * 2
			for bits >= 8 {
				data = append(data, 0)
				bits -= 8
			}
			if bits != 0 {
				data = append(data, byte((1<<uint(8-bits))-1))
			}
		}
	}
	return append(data, 0xff, 0xd9)
}

// 按 BLP1 文件布局独立写共享头和所选级，未声明的槽保持零值。
func r86aeBLP(width, height int, header []byte, scans ...[]byte) []byte {
	data := make([]byte, 160+len(header))
	copy(data, "BLP1")
	binary.LittleEndian.PutUint32(data[12:], uint32(width))
	binary.LittleEndian.PutUint32(data[16:], uint32(height))
	binary.LittleEndian.PutUint32(data[156:], uint32(len(header)))
	copy(data[160:], header)
	for level, scan := range scans {
		binary.LittleEndian.PutUint32(data[28+4*level:], uint32(len(data)))
		binary.LittleEndian.PutUint32(data[92+4*level:], uint32(len(scan)))
		data = append(data, scan...)
	}
	return data
}

func r86aeScanStart(t *testing.T, data []byte) int {
	t.Helper()
	marker := bytes.Index(data, []byte{0xff, 0xda})
	if marker < 0 || marker+4 > len(data) {
		t.Fatal("JPEG 夹具缺少扫描头")
	}
	return marker + 2 + int(binary.BigEndian.Uint16(data[marker+2:]))
}

func TestBLPValidateNativeJPEGMipPreservesDecodeOutcome(t *testing.T) {
	checkSuccess := func(t *testing.T, data []byte, level, wantWidth, wantHeight int, pixel []byte) {
		t.Helper()
		original, err := blp.DecodeNativeMip(data, level)
		if err != nil {
			t.Fatal("原解码未到达夹具断言", err)
		}
		wantPixels := bytes.Repeat(pixel, wantWidth*wantHeight)
		if original.Width != wantWidth || original.Height != wantHeight || !bytes.Equal(original.Pix, wantPixels) {
			t.Fatalf("原解码不符合独立尺寸或像素：%dx%d", original.Width, original.Height)
		}
		width, height, err := blp.ValidateNativeJPEGMip(data, level)
		if err != nil || width != wantWidth || height != wantHeight {
			t.Fatalf("验证改变原选级结果：%dx%d，%v", width, height, err)
		}
	}
	checkFailure := func(t *testing.T, data []byte, level int, wantMessage string, wantUnsupported, wantJPEGUnsupported bool) {
		t.Helper()
		original, oldErr := blp.DecodeNativeMip(data, level)
		if oldErr == nil || original != nil || !strings.Contains(oldErr.Error(), wantMessage) {
			t.Fatalf("原解码未到达预期失败：%v，%v", original, oldErr)
		}
		width, height, err := blp.ValidateNativeJPEGMip(data, level)
		if err == nil || width != 0 || height != 0 || err.Error() != oldErr.Error() {
			t.Fatalf("验证改变原失败：%dx%d，%v；原错误 %v", width, height, err, oldErr)
		}
		for _, target := range []error{blp.ErrMipLevel, blp.ErrMipMissing, blp.ErrUnsupported, jpegscan.ErrUnsupported} {
			if errors.Is(err, target) != errors.Is(oldErr, target) {
				t.Fatalf("验证改变错误类别 %v：%v；原错误 %v", target, err, oldErr)
			}
		}
		if errors.Is(err, blp.ErrUnsupported) != wantUnsupported || errors.Is(err, jpegscan.ErrUnsupported) != wantJPEGUnsupported {
			t.Fatalf("不支持类别错误：%v", err)
		}
	}
	gray := []byte{128, 128, 128, 255}

	t.Run("原级共享头与裁取", func(t *testing.T) {
		for _, components := range []int{1, 3, 4} {
			jpeg := r86aeJPEG(8, 8, components, "顺序", false)
			marker := bytes.Index(jpeg, []byte{0xff, 0xda})
			if marker < 0 {
				t.Fatal("合法 JPEG 缺少扫描标记")
			}
			data := r86aeBLP(8, 8, jpeg[:marker], jpeg[marker:], jpeg[marker:])
			pixel := gray
			if components == 4 {
				pixel = []byte{128, 128, 128, 128}
			}
			checkSuccess(t, data, 0, 8, 8, pixel)
			checkSuccess(t, data, 1, 4, 4, pixel)
		}
		larger := r86aeBLP(8, 8, nil, r86aeJPEG(16, 16, 3, "顺序", false))
		checkSuccess(t, larger, 0, 8, 8, gray)
	})

	t.Run("共享候选失败后独立扫描成功", func(t *testing.T) {
		header := []byte{0}
		scan := r86aeJPEG(8, 8, 3, "顺序", false)
		if _, err := jpegscan.Decode(append(bytes.Clone(header), scan...)); err == nil {
			t.Fatal("拼接候选必须先失败")
		}
		if image, err := jpegscan.Decode(scan); err != nil || image.Width != 8 || image.Height != 8 {
			t.Fatal("独立扫描未到达合法解码", err)
		}
		data := r86aeBLP(8, 8, header, scan, scan)
		checkSuccess(t, data, 0, 8, 8, gray)
		checkSuccess(t, data, 1, 4, 4, gray)
	})

	t.Run("胜出后尺寸或分量失败不能重试", func(t *testing.T) {
		scan := r86aeJPEG(8, 8, 3, "顺序", false)
		for _, tc := range []struct {
			name       string
			components int
			message    string
		}{{"覆盖不足", 3, "无法覆盖"}, {"两分量优先于覆盖", 2, "2 分量 JPEG"}} {
			t.Run(tc.name, func(t *testing.T) {
				header := r86aeJPEG(1, 1, tc.components, "顺序", false)
				winner, err := jpegscan.Decode(append(bytes.Clone(header), scan...))
				if err != nil || winner.Width != 1 || winner.Height != 1 || len(winner.Components) != tc.components {
					t.Fatal("拼接候选未按预期先成功", err)
				}
				alternative, err := jpegscan.Decode(scan)
				if err != nil || alternative.Width != 8 || alternative.Height != 8 || len(alternative.Components) != 3 {
					t.Fatal("独立扫描必须能成功覆盖目标", err)
				}
				data := r86aeBLP(8, 8, header, scan, scan)
				checkFailure(t, data, 0, tc.message, false, false)
				checkFailure(t, data, 1, tc.message, tc.components == 2, false)
			})
		}
	})

	t.Run("渐进和分量多扫描沿标准路径", func(t *testing.T) {
		for _, mode := range []string{"渐进", "分量多扫描"} {
			t.Run(mode, func(t *testing.T) {
				jpeg := r86aeJPEG(8, 8, 3, mode, false)
				sof := []byte{0xff, 0xc2}
				if mode == "分量多扫描" {
					sof = []byte{0xff, 0xc0}
					marker := bytes.Index(jpeg, []byte{0xff, 0xda})
					if marker < 0 || jpeg[marker+4] != 1 {
						t.Fatal("首扫描不是单分量")
					}
				}
				if !bytes.Contains(jpeg, sof) || bytes.Count(jpeg, []byte{0xff, 0xda}) < 3 {
					t.Fatal("夹具没有形成对应的多扫描格式")
				}
				checkSuccess(t, r86aeBLP(8, 8, nil, jpeg), 0, 8, 8, gray)
			})
		}
	})

	t.Run("级号共享头与选级错误", func(t *testing.T) {
		checkFailure(t, nil, -1, "mip 等级非法", false, false)
		checkFailure(t, nil, 16, "mip 等级非法", false, false)
		jpeg := r86aeJPEG(8, 8, 3, "顺序", false)
		data := r86aeBLP(8, 8, nil, jpeg, jpeg)
		bad := bytes.Clone(data)
		binary.LittleEndian.PutUint32(bad[12:], 0)
		checkFailure(t, bad, 0, "非法尺寸", false, false)
		checkFailure(t, bad, 1, "非法尺寸", false, false)
		bad = bytes.Clone(data)
		copy(bad, "BAD!")
		checkFailure(t, bad, 0, "不支持的魔数", false, false)
		checkFailure(t, bad, 1, "不支持的魔数", true, false)
		checkFailure(t, data[:159], 0, "JPEG 头长度字段缺失", false, false)
		bad = bytes.Clone(data)
		binary.LittleEndian.PutUint32(bad[92:], 0)
		checkFailure(t, bad, 0, "0 级 mip 长度为 0", false, false)
		bad = bytes.Clone(data)
		binary.LittleEndian.PutUint32(bad[28+4:], 0)
		checkFailure(t, bad, 1, "mip 缺失", false, false)
		bad = bytes.Clone(data)
		binary.LittleEndian.PutUint32(bad[92+4:], uint32(len(data)))
		checkFailure(t, bad, 1, "越过文件末尾", false, false)
		bad = bytes.Clone(data)
		binary.LittleEndian.PutUint32(bad[156:], uint32(len(data)))
		binary.LittleEndian.PutUint32(bad[92:], 0)
		checkFailure(t, bad, 0, "JPEG 共享头长度非法", false, false)
		marker := bytes.Index(jpeg, []byte{0xff, 0xda})
		bad = r86aeBLP(8, 8, jpeg[:marker], jpeg[marker:])
		binary.LittleEndian.PutUint32(bad[28:], 160)
		checkFailure(t, bad, 0, "与 JPEG 共享头重叠", false, false)
		bad = bytes.Clone(data)
		binary.LittleEndian.PutUint32(bad[4:], 1)
		if _, _, err := blp.ValidateNativeJPEGMip(bad, 0); !errors.Is(err, blp.ErrUnsupported) {
			t.Fatal("非 JPEG 的 BLP1 误入验证入口", err)
		}
	})

	t.Run("两个候选失败保首个错误类别", func(t *testing.T) {
		header := []byte{0xff, 0xd8, 0xff, 0xc3}
		scan := []byte{0xff, 0xd8, 0}
		if _, err := jpegscan.Decode(append(bytes.Clone(header), scan...)); !errors.Is(err, jpegscan.ErrUnsupported) {
			t.Fatal("拼接候选未到达不支持的 SOF", err)
		}
		if _, err := jpegscan.Decode(scan); err == nil || errors.Is(err, jpegscan.ErrUnsupported) {
			t.Fatal("独立扫描未形成不同的普通失败", err)
		}
		data := r86aeBLP(8, 8, header, scan, scan)
		checkFailure(t, data, 0, "SOF 标记 FFC3", false, true)
		checkFailure(t, data, 1, "SOF 标记 FFC3", true, true)
	})

	t.Run("熵与重启错误及原尾部宽容", func(t *testing.T) {
		jpeg := r86aeJPEG(8, 8, 3, "顺序", false)
		start := r86aeScanStart(t, jpeg)
		broken := append(bytes.Clone(jpeg[:start]), 0xff, 0xd9)
		checkFailure(t, r86aeBLP(8, 8, nil, broken), 0, "熵数据提前结束", false, false)
		withRestart := r86aeJPEG(16, 8, 3, "顺序", true)
		checkSuccess(t, r86aeBLP(16, 8, nil, withRestart), 0, 16, 8, gray)
		broken = bytes.Clone(withRestart)
		at := bytes.Index(broken, []byte{0xff, 0xd0})
		if at < 0 {
			t.Fatal("夹具缺少重启标记")
		}
		broken[at+1] = 0xd9
		checkFailure(t, r86aeBLP(16, 8, nil, broken), 0, "重启位置不是", false, false)
		withoutEOI := bytes.Clone(jpeg[:len(jpeg)-2])
		checkSuccess(t, r86aeBLP(8, 8, nil, withoutEOI), 0, 8, 8, gray)
		withTail := append(bytes.Clone(withoutEOI), 0x23, 0x45, 0x67)
		checkSuccess(t, r86aeBLP(8, 8, nil, withTail), 0, 8, 8, gray)
		terminal := r86aeBLP(1, 1, nil, r86aeJPEG(1, 1, 3, "顺序", false))
		binary.LittleEndian.PutUint32(terminal[28+4:], uint32(len(terminal)+10))
		binary.LittleEndian.PutUint32(terminal[92+4:], 20)
		checkSuccess(t, terminal, 0, 1, 1, gray)
	})
}
