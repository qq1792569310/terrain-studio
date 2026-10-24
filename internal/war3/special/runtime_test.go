package special

import (
	"bytes"
	"errors"
	"testing"
)

func r9Input(t *testing.T, w, h uint32, x, y int32, alpha, layer byte) Input {
	t.Helper()
	height, e := CompileHeight(HeightInput{1536, Key{7}})
	if e != nil {
		t.Fatal(e)
	}
	points := make([][7]byte, 81)
	for i := range points {
		points[i] = [7]byte{0, 32, 0, 0, 0, 0, layer}
	}
	rgba := make([]byte, int(w*h*4))
	for py := uint32(0); py < h; py++ {
		for px := uint32(0); px < w; px++ {
			at := (py*w + px) * 4
			copy(rgba[at:], []byte{byte(px), byte(py), 255, alpha})
		}
	}
	return Input{Identity: Identity{"R9-special-reference", Key{1}, Key{2}, 9, 9}, CapturedRevision: 1, Points: points, Height: height, Records: []RawRecord{{FourCC{'S', 'P', '0', '1'}, 0xffffffff, x, y}}, Footprints: []FootprintInput{{PathTexImage, Key{3}, Key{4}, Key{5}, w, h, rgba}}, Limits: Limits{16, 8192, 4096, 1 << 20}}
}
func r9Clone(in Input) Input {
	in.Points = append([][7]byte(nil), in.Points...)
	in.Records = append([]RawRecord(nil), in.Records...)
	in.Footprints = append([]FootprintInput(nil), in.Footprints...)
	for i := range in.Footprints {
		in.Footprints[i].RGBA = bytes.Clone(in.Footprints[i].RGBA)
	}
	return in
}

func TestR9SpecialRawRuntimeAdmissionReference(t *testing.T) {
	// 独立Q01..Q10字面期望来自原signed端点/点循环；不由Compile输出生成。
	cases := []struct {
		name           string
		w, h           uint32
		x, y           int32
		alpha, layer   byte
		state          RawState
		region         Range
		reads, diag    uint64
		cells, touches int
		origin         bool
	}{
		{"Q01", 8, 8, 3, 2, 0, 2, RuntimeActive, Range{3, 2, 4, 3}, 9, 0, 4, 9, true},
		{"Q02", 6, 10, 1, 1, 0, 2, RuntimeActive, Range{1, 1, 1, 2}, 6, 0, 2, 6, true},
		{"Q03", 3, 3, 1, 1, 0, 2, RuntimeActive, Range{1, 1, 0, 0}, 1, 0, 0, 0, true},
		{"Q04", 3, 3, 0, 0, 0, 2, NoRuntimeBounds, Range{0, 0, -1, -1}, 0, 0, 0, 0, false},
		{"Q05", 3, 8, 1, 1, 0, 2, RuntimeActive, Range{1, 1, 0, 2}, 3, 0, 0, 0, true},
		{"Q06", 8, 8, 7, 2, 0, 2, NoRuntimeBounds, Range{7, 2, 8, 3}, 0, 0, 0, 0, false},
		{"Q07", 4, 4, 1, 1, 11, 1, RuntimeActive, Range{1, 1, 1, 1}, 4, 4, 1, 4, true},
		{"Q08", 4, 4, 1, 1, 11, 0, NoRuntimeHeight, Range{1, 1, 1, 1}, 1, 1, 0, 0, true},
		{"Q09", 4, 4, 1, 1, 120, 14, NoRuntimeHeight, Range{1, 1, 1, 1}, 1, 0, 0, 0, true},
		{"Q10", 0, 0, -100, 99, 0, 2, NoRuntimePathTexNone, Range{}, 0, 0, 0, 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := r9Input(t, c.w, c.h, c.x, c.y, c.alpha, c.layer)
			if c.name == "Q10" {
				in.Footprints[0] = FootprintInput{Kind: PathTexNone, FieldSourceKey: Key{3}}
			}
			est, e := Estimate(in)
			if e != nil {
				t.Fatal(e)
			}
			d, e := Compile(in)
			if e != nil {
				t.Fatal(e)
			}
			r, _ := d.Raw(0)
			if r.State != c.state || r.Range != c.region || r.HasOriginLayer != c.origin || uint64(r.DiagnosticCount) != c.diag || d.Info().Cost != est || est.ValidationPoints != c.reads || uint64(d.Info().DiagnosticCount) != c.diag || r.Record != in.Records[0] {
				t.Fatalf("原准入期望不符：%+v %+v", r, d.Info())
			}
			cells, touches := 0, 0
			for y := int32(0); y < 8; y++ {
				for x := int32(0); x < 8; x++ {
					_, ok, e := d.FirstAtCell(x, y)
					if e != nil {
						t.Fatal(e)
					}
					if ok {
						cells++
					}
				}
			}
			for y := int32(0); y < 9; y++ {
				for x := int32(0); x < 9; x++ {
					ok, e := d.TouchesPoint(x, y)
					if e != nil {
						t.Fatal(e)
					}
					if ok {
						touches++
					}
				}
			}
			if cells != c.cells || touches != c.touches {
				t.Fatalf("覆盖/点四邻不符：%d/%d", cells, touches)
			}
			if c.state == RuntimeActive {
				v, e := d.Runtime(0)
				if e != nil || v.Variation != 0 || v.RawOrdinal != 0 || v.Range != c.region {
					t.Fatalf("冷runtime不符：%+v %v", v, e)
				}
			} else if d.Info().RuntimeCount != 0 {
				t.Fatal("拒绝raw生成runtime")
			}
			if c.diag > 0 {
				q, _ := d.Diagnostic(0)
				if q.X != c.x || q.Y != c.y || q.Alpha != 11 || q.ReturnedDelta != -1 {
					t.Fatalf("诊断顺序不符：%+v", q)
				}
			}
		})
	}
	in := r9Input(t, 8, 8, 3, 2, 0, 2)
	active := in.Records[0]
	rejected := active
	rejected.X = 7
	in.Records = []RawRecord{rejected, active, active, {FourCC{'N', 'O', 'N', 'E'}, 17, -1, -1}}
	f := in.Footprints[0]
	in.Footprints = []FootprintInput{f, f, f, {Kind: PathTexNone, FieldSourceKey: Key{8}}}
	d, e := Compile(in)
	if e != nil {
		t.Fatal(e)
	}
	r, ok, e := d.FirstAtCell(4, 2)
	if e != nil || !ok || r.RawOrdinal != 1 || r.Index != 0 || d.Info().RuntimeCount != 2 {
		t.Fatalf("重叠首runtime不符：%+v %v", r, e)
	}
	p, inside, e := d.PathingPixel(0, 12, 8)
	if e != nil || !inside || p != ([4]byte{0, 7, 255, 0}) {
		t.Fatalf("全局寻路反向Y不符：%v %v %v", p, inside, e)
	}
	_, inside, e = d.PathingPixel(0, 11, 8)
	if e != nil || inside {
		t.Fatal("合法网格图外没有返回outside")
	}
	if _, _, e = d.PathingPixel(2, 0, 0); e == nil {
		t.Fatal("非法runtime被接受")
	}
	if _, e = d.TouchesPoint(9, 0); e == nil {
		t.Fatal("非法point被接受")
	}
	if _, ok, e = d.FirstAtCell(-1, 0); e != nil || ok {
		t.Fatal("图外incident cell不应造覆盖")
	}
}

func TestR9SpecialRuntimeOwnershipBudgetAndIdentity(t *testing.T) {
	base := r9Input(t, 8, 8, 3, 2, 0, 2)
	d, e := Compile(base)
	if e != nil {
		t.Fatal(e)
	}
	key := d.Info().Key
	mut := r9Clone(base)
	mut.CapturedRevision = 9
	mut.Points[0][0] = 9
	mut.Points[21][4] = 3
	same, e := Compile(mut)
	if e != nil || same.Info().Key != key {
		t.Fatalf("版本/low14/material污染冷语义：%v", e)
	}
	for name, change := range map[string]func(*Input){
		"盘第二uint": func(in *Input) { in.Records[0].DiskValue = 42 },
		"原序源":     func(in *Input) { in.Identity.DOOTailSHA[0]++ },
		"层":       func(in *Input) { in.Points[21][6] = 3 },
		"字段源":     func(in *Input) { in.Footprints[0].FieldSourceKey[0]++ },
		"alpha":   func(in *Input) { in.Footprints[0].RGBA[3] = 255 },
	} {
		t.Run(name, func(t *testing.T) {
			in := r9Clone(base)
			change(&in)
			v, e := Compile(in)
			if e != nil || v.Info().Key == key {
				t.Fatalf("语义漂移未反映：%v", e)
			}
		})
	}
	base.Points[21][6] = 0
	base.Records[0].DiskValue = 0
	base.Footprints[0].RGBA[3] = 255
	types := d.ActiveTypes()
	types[0][0] = 'X'
	r, _ := d.Raw(0)
	p, _, _ := d.PathingPixel(0, 12, 15)
	if d.Info().Key != key || r.Record.DiskValue != 0xffffffff || r.OriginLayer != 2 || p[3] != 0 || d.ActiveTypes()[0][0] != 'S' {
		t.Fatal("输入或返回切片别名污染不可变Definition")
	}
	shared := r9Input(t, 8, 8, 3, 2, 0, 2)
	shared.Records = append(shared.Records, shared.Records[0])
	shared.Footprints = append(shared.Footprints, shared.Footprints[0])
	v, e := Compile(shared)
	if e != nil || v.Info().Cost.ImagePixels != 64 {
		t.Fatalf("共享图像重复计费：%+v %v", v, e)
	}
	otherSource := r9Clone(shared)
	otherSource.Footprints[1].ImageSourceKey = Key{99}
	sameBody, e := Compile(otherSource)
	if e != nil || sameBody.Info().Cost.ImagePixels != 64 || sameBody.Info().Key == v.Info().Key {
		t.Fatal("同正文不同源没有共享页/保持来源身份", e)
	}
	for _, tc := range []struct {
		name   string
		change func(*Input)
		code   ErrorCode
	}{
		{"零限制", func(in *Input) { in.Limits.MaxOwnedBytes = 0 }, InvalidInput},
		{"记录预算", func(in *Input) { in.Limits.MaxRecords = 1 }, CapacityExceeded},
		{"像素预算", func(in *Input) { in.Limits.MaxImagePixels = 1 }, CapacityExceeded},
		{"工作预算", func(in *Input) { in.Limits.MaxValidationPoints = 1 }, CapacityExceeded},
		{"诊断/目录预留", func(in *Input) { in.Limits.MaxOwnedBytes = 256 }, CapacityExceeded},
		{"不齐记录", func(in *Input) { in.Footprints = in.Footprints[:1] }, InvalidInput},
		{"坏正文", func(in *Input) { in.Footprints[0].RGBA = in.Footprints[0].RGBA[:3] }, MalformedResource},
		{"坏源", func(in *Input) { in.Footprints[0].FieldSourceKey = Key{} }, MissingResource},
		{"同源不同正文", func(in *Input) {
			in.Footprints[1].RGBA = bytes.Clone(in.Footprints[1].RGBA)
			in.Footprints[1].RGBA[0]++
		}, MalformedResource},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := r9Clone(shared)
			tc.change(&in)
			got, err := Compile(in)
			var typed *Error
			if got != nil || !errors.As(err, &typed) || typed.Code != tc.code {
				t.Fatalf("失败分型不符：%v %+v", err, typed)
			}
			if d.Info().Key != key {
				t.Fatal("失败污染旧Definition")
			}
		})
	}
	if e = d.ValidateBinding(d.Info().Identity); e != nil {
		t.Fatal(e)
	}
	id := d.Info().Identity
	id.DocumentID = "other"
	if e = d.ValidateBinding(id); e == nil {
		t.Fatal("跨Doc假绑定通过")
	}
	if v.Info().Cost.OwnedBytes <= d.Info().Cost.OwnedBytes {
		t.Fatal("第二实例元数据未计费")
	}
}
