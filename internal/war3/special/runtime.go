package special

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"unsafe"
)

const catalogBudget uint64 = 256 << 20
const coverageEntryBytes uint64 = 24

func add(a, b uint64) (uint64, error) {
	if b > math.MaxUint64-a {
		return 0, fail(CapacityExceeded, "preflight", 0, "计数加法溢出")
	}
	return a + b, nil
}
func multiply(a, b uint64) (uint64, error) {
	if a != 0 && b > math.MaxUint64/a {
		return 0, fail(CapacityExceeded, "preflight", 0, "计数乘法溢出")
	}
	return a * b, nil
}
func validRange(id Identity, r Range) bool {
	return uint32(r.X0) < id.Width-1 && uint32(r.X1) < id.Width-1 && uint32(r.Y0) < id.Height-1 && uint32(r.Y1) < id.Height-1
}
func footprintRange(r RawRecord, f FootprintInput) (Range, error) {
	x, y := int64(r.X)+int64(f.Width)/4-1, int64(r.Y)+int64(f.Height)/4-1
	if x < math.MinInt32 || x > math.MaxInt32 || y < math.MinInt32 || y > math.MaxInt32 {
		return Range{}, fail(InvalidInput, "range", 0, "原signed端点加法超安全域")
	}
	return Range{r.X, r.Y, int32(x), int32(y)}, nil
}

type inputPlan struct {
	ranges                   []Range
	images                   []imagePage
	rawImages                []uint32
	ownedUpper, pixels, work uint64
}

// 先核形状和所有上界，再允许RGBA比较/hash、alpha访问或自有正文复制。
func preflight(in Input) (inputPlan, error) {
	var p inputPlan
	id, lim := in.Identity, in.Limits
	if lim.MaxRecords == 0 || lim.MaxImagePixels == 0 || lim.MaxValidationPoints == 0 || lim.MaxOwnedBytes == 0 || lim.MaxOwnedBytes > catalogBudget {
		return p, fail(InvalidInput, "limits", 0, "必须给出目录联合上限内的全部正预算")
	}
	if id.DocumentID == "" || len(id.DocumentID) > 128 || id.W3ESHA == (Key{}) || id.DOOTailSHA == (Key{}) || id.Width < 2 || id.Height < 2 || id.Width > math.MaxInt32 || id.Height > math.MaxInt32 || in.CapturedRevision == 0 || in.Height == nil || in.Height.ground == nil {
		return p, fail(InvalidInput, "input", 0, "文档、原源、尺寸、版本或真实Height规则无效")
	}
	points, err := multiply(uint64(id.Width), uint64(id.Height))
	if err != nil {
		return p, err
	}
	if points > math.MaxUint32 || !in.validationOnly && in.Native == nil && points != uint64(len(in.Points)) || in.Native != nil && (in.Native.Info().Width != id.Width || in.Native.Info().Height != id.Height || in.Native.Info().SourceSHA != [32]byte(id.W3ESHA)) || len(in.Records) != len(in.Footprints) || uint64(len(in.Records)) > math.MaxUint32 {
		return p, fail(InvalidInput, "input", 0, "点正文或完整原记录/footprint数量不符")
	}
	if uint64(len(in.Records)) > lim.MaxRecords {
		return p, fail(CapacityExceeded, "preflight", 0, "原记录数量超预算")
	}
	metaPer := uint64(unsafe.Sizeof(RawInfo{})) + uint64(unsafe.Sizeof(RuntimeInfo{})) + uint64(unsafe.Sizeof(imagePage{})) + 4 + 4 + uint64(unsafe.Sizeof(Range{})) + 64
	meta, err := multiply(uint64(len(in.Records)), metaPer)
	if err != nil {
		return p, err
	}
	p.ownedUpper, err = add(meta, uint64(unsafe.Sizeof(Definition{}))+uint64(unsafe.Sizeof(HeightDefinition{}))+uint64(unsafe.Sizeof(*in.Height.ground))+uint64(len(id.DocumentID)))
	if err != nil {
		return p, err
	}
	if p.ownedUpper > lim.MaxOwnedBytes {
		return p, fail(CapacityExceeded, "preflight", 0, "记录与暂存元数据预算不足")
	}
	p.ranges = make([]Range, len(in.Records))
	p.rawImages = make([]uint32, len(in.Records))
	unique := make(map[imageIdentity]uint32)
	var cells uint64
	for i, f := range in.Footprints {
		if f.FieldSourceKey == (Key{}) {
			return p, fail(MissingResource, "footprint", uint32(i), "缺真实pathTex字段来源")
		}
		if f.Kind == PathTexNone {
			if f.Width != 0 || f.Height != 0 || len(f.RGBA) != 0 || f.ImageSourceKey != (Key{}) || f.EncodedSHA != (Key{}) {
				return p, fail(MalformedResource, "footprint", uint32(i), "None混入图像正文或源")
			}
			continue
		}
		if f.Kind != PathTexImage || f.Width == 0 || f.Height == 0 || f.Width > math.MaxInt32 || f.Height > math.MaxInt32 || f.ImageSourceKey == (Key{}) || f.EncodedSHA == (Key{}) {
			return p, fail(MalformedResource, "footprint", uint32(i), "图像分型、正尺寸或来源无效")
		}
		n, err := multiply(uint64(f.Width), uint64(f.Height))
		if err != nil {
			return p, err
		}
		body, err := multiply(n, 4)
		if err != nil {
			return p, err
		}
		if body != uint64(len(f.RGBA)) {
			return p, fail(MalformedResource, "footprint", uint32(i), "RGBA正文长度不符")
		}
		// 页按编码正文/尺寸共享；每条实际来源仍完整保在RawInfo并进入语义Key。
		key := imageIdentity{encoded: f.EncodedSHA, width: f.Width, height: f.Height}
		at, ok := unique[key]
		if !ok {
			p.pixels, err = add(p.pixels, n)
			if err != nil {
				return p, err
			}
			p.ownedUpper, err = add(p.ownedUpper, body)
			if err != nil {
				return p, err
			}
			if p.pixels > lim.MaxImagePixels || p.ownedUpper > lim.MaxOwnedBytes {
				return p, fail(CapacityExceeded, "preflight", uint32(i), "唯一图像或目录预算不足")
			}
			at = uint32(len(p.images))
			unique[key] = at
			p.images = append(p.images, imagePage{key, f.RGBA})
		}
		p.rawImages[i] = at
		r, err := footprintRange(in.Records[i], f)
		if err != nil {
			return p, err
		}
		p.ranges[i] = r
		if !validRange(id, r) {
			continue
		}
		work, err := multiply(uint64(int64(r.X1)-int64(r.X0)+2), uint64(int64(r.Y1)-int64(r.Y0)+2))
		if err != nil {
			return p, err
		}
		p.work, err = add(p.work, work)
		if err != nil {
			return p, err
		}
		if r.X1 >= r.X0 && r.Y1 >= r.Y0 {
			area, err := multiply(uint64(int64(r.X1)-int64(r.X0)+1), uint64(int64(r.Y1)-int64(r.Y0)+1))
			if err != nil {
				return p, err
			}
			cells, err = add(cells, area)
			if err != nil {
				return p, err
			}
		}
		if p.work > lim.MaxValidationPoints || p.work > math.MaxUint32 {
			return p, fail(CapacityExceeded, "preflight", uint32(i), "准入访问/诊断最大数量超预算")
		}
	}
	diag, err := multiply(p.work, uint64(unsafe.Sizeof(Diagnostic{})))
	if err != nil {
		return p, err
	}
	cover, err := multiply(cells, coverageEntryBytes)
	if err != nil {
		return p, err
	}
	p.ownedUpper, err = add(p.ownedUpper, diag)
	if err != nil {
		return p, err
	}
	p.ownedUpper, err = add(p.ownedUpper, cover)
	if err != nil {
		return p, err
	}
	if p.ownedUpper > lim.MaxOwnedBytes {
		return p, fail(CapacityExceeded, "preflight", 0, "覆盖及最大诊断页预留超过目录预算")
	}
	// 同一个实际图像源不得用不一致解码正文冒共享；比较在完整预检后执行。
	for i, f := range in.Footprints {
		if f.Kind == PathTexImage && !bytes.Equal(f.RGBA, p.images[p.rawImages[i]].rgba) {
			return p, fail(MalformedResource, "footprint", uint32(i), "同源解码正文不一致")
		}
	}
	return p, nil
}
func Estimate(in Input) (Cost, error) {
	d, err := compile(in, false)
	if err != nil {
		return Cost{}, err
	}
	return d.info.Cost, nil
}
func Compile(in Input) (*Definition, error) { return compile(in, true) }
func compile(in Input, own bool) (*Definition, error) {
	p, err := preflight(in)
	if err != nil {
		return nil, err
	}
	d := &Definition{height: in.Height, images: p.images, coverage: make(map[uint64]uint32)}
	d.info = Info{Identity: in.Identity, Height: in.Height.Info(), CapturedRevision: in.CapturedRevision, RawCount: uint32(len(in.Records))}
	d.raw = make([]RawInfo, len(in.Records))
	types := make(map[FourCC]bool)
	var visited uint64
	for i, record := range in.Records {
		f := in.Footprints[i]
		r := RawInfo{Ordinal: uint32(i), Record: record, State: NoRuntimePathTexNone, FootprintKind: f.Kind, Width: f.Width, Height: f.Height, FieldSourceKey: f.FieldSourceKey, ImageSourceKey: f.ImageSourceKey, EncodedSHA: f.EncodedSHA}
		if f.Kind == PathTexImage {
			r.Range = p.ranges[i]
			r.State = NoRuntimeBounds
			if validRange(in.Identity, r.Range) {
				r.HasOriginLayer = true
				if in.Native != nil {
					v, e := in.Native.ProjectAuthor(uint32(record.Y)*in.Identity.Width+uint32(record.X), [7]byte{0, 0, 0, 0, 0, 0, 15})
					if e != nil {
						return nil, e
					}
					r.OriginLayer = v[6] & 15
				} else {
					r.OriginLayer = in.Points[uint64(record.Y)*uint64(in.Identity.Width)+uint64(record.X)][6] & 15
				}
				r.State = RuntimeActive
				for x := int64(r.Range.X0); x <= int64(r.Range.X1)+1 && r.State == RuntimeActive; x++ {
					for y := int64(r.Range.Y0); y <= int64(r.Range.Y1)+1; y++ {
						ix, iy := max((x-int64(record.X))*4-1, 0), int64(f.Height)-1-max((y-int64(record.Y))*4-1, 0)
						if x < 0 || y < 0 || x >= int64(in.Identity.Width) || y >= int64(in.Identity.Height) || ix < 0 || iy < 0 || ix >= int64(f.Width) || iy >= int64(f.Height) {
							return nil, fail(MalformedResource, "sample", uint32(i), "原采样超安全域")
						}
						alpha := f.RGBA[(iy*int64(f.Width)+ix)*4+3]
						delta := int32(-1)
						visited++
						switch {
						case alpha <= 10:
							delta = 0
						case alpha >= 120 && alpha <= 130:
							delta = 1
						case alpha >= 250:
							delta = 2
						default:
							d.diagnostics = append(d.diagnostics, Diagnostic{uint32(i), int32(x), int32(y), alpha, -1})
							r.DiagnosticCount++
						}
						layer := int32(r.OriginLayer) + delta
						if layer < 0 || layer > in.Height.info.MaxLayer {
							r.State = NoRuntimeHeight
							break
						}
					}
				}
				if r.State == RuntimeActive {
					r.RuntimeIndex = uint32(len(d.runtime))
					d.runtime = append(d.runtime, RuntimeInfo{r.RuntimeIndex, uint32(i), record.TypeID, 0, record.X, record.Y, f.Width, f.Height, r.Range, r.OriginLayer})
					d.runtimeImage = append(d.runtimeImage, p.rawImages[i])
					d.handles = append(d.handles, Handle{uint32(i), 1})
					if !types[record.TypeID] {
						types[record.TypeID] = true
						d.types = append(d.types, record.TypeID)
					}
					for x := int64(r.Range.X0); x <= int64(r.Range.X1); x++ {
						for y := int64(r.Range.Y0); y <= int64(r.Range.Y1); y++ {
							key := uint64(y)*uint64(in.Identity.Width-1) + uint64(x)
							if _, ok := d.coverage[key]; !ok {
								d.coverage[key] = r.RuntimeIndex
							}
						}
					}
				}
			}
		}
		d.raw[i] = r
		if r.State != RuntimeActive {
			d.inactiveRawCount++
		}
	}
	d.info.RuntimeCount, d.info.DiagnosticCount = uint32(len(d.runtime)), uint32(len(d.diagnostics))
	d.nextHandle = uint32(len(in.Records))
	owned := uint64(unsafe.Sizeof(Definition{})) + uint64(unsafe.Sizeof(HeightDefinition{})) + uint64(unsafe.Sizeof(*in.Height.ground)) + uint64(len(in.Identity.DocumentID)) + uint64(len(d.raw))*uint64(unsafe.Sizeof(RawInfo{})) + uint64(len(d.runtime))*uint64(unsafe.Sizeof(RuntimeInfo{})) + uint64(len(d.handles))*uint64(unsafe.Sizeof(Handle{})) + uint64(len(d.diagnostics))*uint64(unsafe.Sizeof(Diagnostic{})) + uint64(len(d.runtimeImage))*4 + uint64(len(d.types))*4 + uint64(len(d.images))*uint64(unsafe.Sizeof(imagePage{})) + uint64(len(d.coverage))*coverageEntryBytes
	for _, image := range d.images {
		owned += uint64(len(image.rgba))
	}
	d.info.Cost = Cost{owned, p.pixels, visited}
	if owned > in.Limits.MaxOwnedBytes {
		return nil, fail(CapacityExceeded, "compile", 0, "实际目录预算不足")
	}
	d.seal()
	if own {
		for i := range d.images {
			d.images[i].rgba = bytes.Clone(d.images[i].rgba)
		}
	}
	if e := d.sealCanonical(); e != nil {
		return nil, e
	}
	return d, nil
}
func (d *Definition) seal() {
	h := sha256.New()
	h.Write([]byte("R9/Special/Runtime/1"))
	id := d.info.Identity
	u := func(v uint32) { h.Write(binary.LittleEndian.AppendUint32(nil, v)) }
	u(uint32(len(id.DocumentID)))
	h.Write([]byte(id.DocumentID))
	h.Write(id.W3ESHA[:])
	h.Write(id.DOOTailSHA[:])
	u(id.Width)
	u(id.Height)
	h.Write(d.info.Height.Key[:])
	u(uint32(len(d.raw)))
	for _, r := range d.raw {
		h.Write(r.Record.TypeID[:])
		u(r.Record.DiskValue)
		u(uint32(r.Record.X))
		u(uint32(r.Record.Y))
		h.Write([]byte{byte(r.State), byte(r.FootprintKind), r.OriginLayer})
		if r.HasOriginLayer {
			h.Write([]byte{1})
		} else {
			h.Write([]byte{0})
		}
		u(r.Width)
		u(r.Height)
		h.Write(r.FieldSourceKey[:])
		h.Write(r.ImageSourceKey[:])
		h.Write(r.EncodedSHA[:])
		u(uint32(r.Range.X0))
		u(uint32(r.Range.Y0))
		u(uint32(r.Range.X1))
		u(uint32(r.Range.Y1))
		u(r.RuntimeIndex)
		u(r.DiagnosticCount)
	}
	u(uint32(len(d.images)))
	for _, image := range d.images {
		h.Write(image.identity.encoded[:])
		u(image.identity.width)
		u(image.identity.height)
		if d.universe == nil {
			h.Write(image.rgba)
		}
	}
	u(uint32(len(d.diagnostics)))
	for _, q := range d.diagnostics {
		u(q.RawOrdinal)
		u(uint32(q.X))
		u(uint32(q.Y))
		h.Write([]byte{q.Alpha})
		u(uint32(q.ReturnedDelta))
	}
	for i, r := range d.runtime {
		u(r.Index)
		u(r.RawOrdinal)
		h.Write(r.TypeID[:])
		u(r.Variation)
		u(uint32(r.X))
		u(uint32(r.Y))
		u(r.Width)
		u(r.Height)
		u(uint32(r.OriginLayer))
		u(uint32(r.Range.X0))
		u(uint32(r.Range.Y0))
		u(uint32(r.Range.X1))
		u(uint32(r.Range.Y1))
		if i < len(d.handles) {
			u(d.handles[i].Slot)
			u(d.handles[i].Generation)
		}
	}
	u(d.nextHandle)
	if d.universe != nil {
		h.Write(d.universe.info.Key[:])
	}
	copy(d.info.Key[:], h.Sum(nil))
}
func (d *Definition) FirstAtCell(x, y int32) (RuntimeInfo, bool, error) {
	if d == nil {
		return RuntimeInfo{}, false, fail(InvalidInput, "cell", 0, "空Definition")
	}
	if x < 0 || y < 0 || uint32(x) >= d.info.Identity.Width-1 || uint32(y) >= d.info.Identity.Height-1 {
		return RuntimeInfo{}, false, nil
	}
	n, ok := d.coverage[uint64(y)*uint64(d.info.Identity.Width-1)+uint64(x)]
	if !ok {
		return RuntimeInfo{}, false, nil
	}
	return d.runtime[n], true, nil
}
func (d *Definition) TouchesPoint(x, y int32) (bool, error) {
	if d == nil || x < 0 || y < 0 || uint32(x) >= d.info.Identity.Width || uint32(y) >= d.info.Identity.Height {
		return false, fail(InvalidInput, "point", 0, "point越界")
	}
	for _, offset := range [4][2]int32{{0, 0}, {-1, 0}, {0, -1}, {-1, -1}} {
		_, ok, err := d.FirstAtCell(x+offset[0], y+offset[1])
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
	}
	return false, nil
}
func (d *Definition) PathingPixel(index uint32, px, py int32) ([4]byte, bool, error) {
	if d == nil || uint64(index) >= uint64(len(d.runtime)) || px < 0 || py < 0 || int64(px) >= int64(d.info.Identity.Width-1)*4 || int64(py) >= int64(d.info.Identity.Height-1)*4 {
		return [4]byte{}, false, fail(InvalidInput, "pixel", index, "runtime或全局寻路像素越界")
	}
	r := d.runtime[index]
	image := d.images[d.runtimeImage[index]]
	x, y := int64(px)-int64(r.X)*4, int64(r.Y)*4-int64(py)+int64(r.Height)-1
	if x < 0 || y < 0 || x >= int64(r.Width) || y >= int64(r.Height) {
		return [4]byte{}, false, nil
	}
	var out [4]byte
	copy(out[:], image.rgba[(y*int64(r.Width)+x)*4:])
	return out, true, nil
}
