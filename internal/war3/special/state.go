package special

import (
	"crypto/sha256"
	"encoding/binary"
	"sort"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/water"
	"unsafe"
)

type ResourceEntryInput struct {
	TypeID    FourCC
	Footprint FootprintInput
	Model     ModelRule
}
type AuthorTypeInput struct {
	TypeID                             FourCC
	EffectiveCategory                  byte
	CategorySourceKey, ClassCSourceKey Key
}
type ResourceUniverseInput struct {
	Identity                       Identity
	ResourceUniverseKey, SourceKey Key
	Height                         *HeightDefinition
	Entries                        []ResourceEntryInput
	AuthorTypes                    []AuthorTypeInput
	Limits                         Limits
}
type ResourceUniverseInfo struct {
	Key, ResourceUniverseKey, SourceKey Key
	Identity                            Identity
	Height                              HeightInfo
	EntryCount, AuthorTypeCount         uint32
	OwnedBytes                          uint64
}
type ResourceUniverse struct {
	info    ResourceUniverseInfo
	height  *HeightDefinition
	limits  Limits
	entries map[FourCC]ResourceEntryInput
	authors map[FourCC]AuthorTypeInput
	order   []FourCC
}
type ColdAdmissionInput struct {
	Identity   Identity
	Native     *water.NativePointView
	Records    []RawRecord
	Footprints []FootprintInput
	Height     *HeightDefinition
	Limits     Limits
}
type ColdAdmissionInfo struct {
	Key                    Key
	NativeKey              [32]byte
	Identity               Identity
	RawCount, RuntimeCount uint32
	Cost                   Cost
}
type ColdAdmissionProbe struct {
	info   ColdAdmissionInfo
	active []FourCC
}
type ColdInput struct {
	Identity         Identity
	CapturedRevision uint64
	AdmissionKey     Key
	Native           *water.NativePointView
	Records          []RawRecord
	Universe         *ResourceUniverse
	Limits           Limits
}

func CompileResourceUniverse(in ResourceUniverseInput) (*ResourceUniverse, error) {
	if in.ResourceUniverseKey == (Key{}) || in.SourceKey == (Key{}) || in.Height == nil || in.Limits.MaxOwnedBytes == 0 || uint64(len(in.Entries)) > in.Limits.MaxRecords || len(in.AuthorTypes) > len(in.Entries) {
		return nil, fail(InvalidInput, "universe", 0, "缺真实资源universe或预算")
	}
	owned := uint64(unsafe.Sizeof(ResourceUniverse{})) + uint64(len(in.Entries))*(uint64(unsafe.Sizeof(ResourceEntryInput{}))+4+48+4) + uint64(len(in.AuthorTypes))*(uint64(unsafe.Sizeof(AuthorTypeInput{}))+4+48)
	if owned > in.Limits.MaxOwnedBytes {
		return nil, fail(CapacityExceeded, "universe", 0, "固定资源目录预扣不足")
	}
	u := &ResourceUniverse{height: in.Height, limits: in.Limits, entries: map[FourCC]ResourceEntryInput{}, authors: map[FourCC]AuthorTypeInput{}}
	u.info = ResourceUniverseInfo{ResourceUniverseKey: in.ResourceUniverseKey, SourceKey: in.SourceKey, Identity: in.Identity, Height: in.Height.Info()}
	for _, e := range in.Entries {
		if e.TypeID == (FourCC{}) {
			return nil, fail(InvalidInput, "universe", 0, "空类型")
		}
		if _, ok := u.entries[e.TypeID]; ok {
			return nil, fail(InvalidInput, "universe", 0, "重复资源类型")
		}
		if (e.Model.FileSourceKey != (Key{}) || e.Model.NumVarSourceKey != (Key{})) && e.Model.TypeID != e.TypeID {
			return nil, fail(IdentityMismatch, "universe", 0, "ModelRule不是同一类型")
		}
		owned += uint64(len(e.Footprint.RGBA)) + uint64(len(e.Model.File))
		if owned > in.Limits.MaxOwnedBytes {
			return nil, fail(CapacityExceeded, "universe", 0, "固定资源预扣不足")
		}
		u.entries[e.TypeID] = e
		u.order = append(u.order, e.TypeID)
	}
	// 所有上界已核；原图像只在固定universe复制一次。
	for _, id := range u.order {
		e := u.entries[id]
		e.Footprint.RGBA = append([]byte(nil), e.Footprint.RGBA...)
		u.entries[id] = e
	}
	for _, a := range in.AuthorTypes {
		e, ok := u.entries[a.TypeID]
		if !ok || a.EffectiveCategory != 'C' || a.CategorySourceKey == (Key{}) || a.ClassCSourceKey == (Key{}) {
			return nil, fail(IdentityMismatch, "author-type", 0, "热类型缺真实C资格")
		}
		if _, ok := u.authors[a.TypeID]; ok {
			return nil, fail(InvalidInput, "author-type", 0, "重复热类型")
		}
		if e.Footprint.Kind == PathTexImage {
			if _, err := ColdModelPath(e.Model); err != nil {
				return nil, err
			}
		}
		u.authors[a.TypeID] = a
	}
	// 借原冷预检验证字段/解码和图像联合信用；不在此做类别反渗冷准入。
	records := make([]RawRecord, 0, len(u.order))
	feet := make([]FootprintInput, 0, len(u.order))
	for _, id := range u.order {
		records = append(records, RawRecord{TypeID: id, X: -1, Y: -1})
		feet = append(feet, u.entries[id].Footprint)
	}
	if _, e := preflight(Input{Identity: in.Identity, CapturedRevision: 1, Height: in.Height, Records: records, Footprints: feet, Points: nil, Limits: in.Limits, validationOnly: true}); e != nil {
		return nil, e
	}
	h := sha256.New()
	h.Write([]byte("R15/SpecialUniverse/1"))
	h.Write(in.ResourceUniverseKey[:])
	h.Write(in.SourceKey[:])
	h.Write(in.Height.info.Key[:])
	for _, id := range u.order {
		e := u.entries[id]
		h.Write(id[:])
		h.Write([]byte{byte(e.Footprint.Kind)})
		h.Write(e.Footprint.FieldSourceKey[:])
		h.Write(e.Footprint.EncodedSHA[:])
		h.Write(e.Footprint.ImageSourceKey[:])
		h.Write(e.Model.FileSourceKey[:])
		h.Write(e.Model.NumVarSourceKey[:])
		h.Write([]byte(e.Model.File))
		var b [12]byte
		binary.LittleEndian.PutUint32(b[:], e.Footprint.Width)
		binary.LittleEndian.PutUint32(b[4:], e.Footprint.Height)
		binary.LittleEndian.PutUint32(b[8:], uint32(e.Model.NumVar))
		h.Write(b[:])
		if a, ok := u.authors[id]; ok {
			h.Write(a.CategorySourceKey[:])
			h.Write(a.ClassCSourceKey[:])
		}
	}
	copy(u.info.Key[:], h.Sum(nil))
	u.info.EntryCount = uint32(len(u.entries))
	u.info.AuthorTypeCount = uint32(len(u.authors))
	u.info.OwnedBytes = owned
	return u, nil
}
func (u *ResourceUniverse) Info() ResourceUniverseInfo {
	if u == nil {
		return ResourceUniverseInfo{}
	}
	return u.info
}
func (u *ResourceUniverse) ModelRules() []ModelRule {
	if u == nil {
		return nil
	}
	out := []ModelRule{}
	for _, id := range u.order {
		e := u.entries[id]
		if e.Model.FileSourceKey != (Key{}) {
			out = append(out, e.Model)
		}
	}
	return out
}
func (u *ResourceUniverse) AuthorEligible(id FourCC) bool {
	if u == nil {
		return false
	}
	_, ok := u.authors[id]
	return ok
}
func (u *ResourceUniverse) Entry(id FourCC) (ResourceEntryInput, error) {
	if u == nil {
		return ResourceEntryInput{}, fail(MissingResource, "universe", 0, "缺资源")
	}
	e, ok := u.entries[id]
	if !ok {
		return e, fail(MissingResource, "universe", 0, "实际类型未准备")
	}
	e.Footprint.RGBA = append([]byte(nil), e.Footprint.RGBA...)
	return e, nil
}
func (p *ColdAdmissionProbe) Info() ColdAdmissionInfo {
	if p == nil {
		return ColdAdmissionInfo{}
	}
	return p.info
}
func (p *ColdAdmissionProbe) ActiveTypes() []FourCC {
	if p == nil {
		return nil
	}
	return append([]FourCC(nil), p.active...)
}
func ProbeColdAdmission(in ColdAdmissionInput) (*ColdAdmissionProbe, error) {
	d, e := compile(Input{Identity: in.Identity, CapturedRevision: 1, Native: in.Native, Records: in.Records, Footprints: in.Footprints, Height: in.Height, Limits: in.Limits}, false)
	if e != nil {
		return nil, e
	}
	p := &ColdAdmissionProbe{active: append([]FourCC(nil), d.types...)}
	p.info = ColdAdmissionInfo{Identity: in.Identity, RawCount: uint32(len(in.Records)), RuntimeCount: uint32(len(d.runtime)), Cost: Cost{OwnedBytes: uint64(unsafe.Sizeof(*p)) + uint64(len(p.active))*4, ValidationPoints: d.info.Cost.ValidationPoints}}
	h := sha256.New()
	h.Write([]byte("R15/ColdAdmission/1"))
	h.Write(d.info.Key[:])
	if in.Native != nil {
		p.info.NativeKey = in.Native.Info().Key
		h.Write(p.info.NativeKey[:])
	}
	copy(p.info.Key[:], h.Sum(nil))
	return p, nil
}
func CompileCold(in ColdInput) (*Definition, *water.NativePointView, error) {
	if in.Universe == nil || in.Native == nil || in.Identity != in.Universe.info.Identity || in.AdmissionKey == (Key{}) {
		return nil, nil, fail(IdentityMismatch, "cold", 0, "冷universe/输入未封定")
	}
	feet := make([]FootprintInput, len(in.Records))
	for i, r := range in.Records {
		e, ok := in.Universe.entries[r.TypeID]
		if !ok {
			return nil, nil, fail(MissingResource, "cold", uint32(i), "原冷实际足迹未准备")
		}
		feet[i] = e.Footprint
	}
	p, e := ProbeColdAdmission(ColdAdmissionInput{in.Identity, in.Native, in.Records, feet, in.Universe.height, in.Limits})
	if e != nil {
		return nil, nil, e
	}
	if p.info.Key != in.AdmissionKey {
		return nil, nil, fail(IdentityMismatch, "cold", 0, "probe与最终冻结输入不同")
	}
	d, e := compile(Input{Identity: in.Identity, CapturedRevision: in.CapturedRevision, Native: in.Native, Records: in.Records, Footprints: feet, Height: in.Universe.height, Limits: in.Limits}, false)
	if e != nil {
		return nil, nil, e
	}
	d.universe = in.Universe
	for _, id := range d.types {
		if _, e := ColdModelPath(in.Universe.entries[id].Model); e != nil {
			return nil, nil, e
		}
	}
	v := in.Native
	scratch := uint64(len(in.Records))*(uint64(unsafe.Sizeof(RawInfo{}))+uint64(unsafe.Sizeof(RuntimeInfo{}))+uint64(unsafe.Sizeof(Range{}))+64) + uint64(len(feet))*uint64(unsafe.Sizeof(FootprintInput{})) + p.info.Cost.OwnedBytes
	reserve := d.DynamicOwnedBytes() + scratch
	if reserve > in.Limits.MaxOwnedBytes || v.Info().OwnedBytes > in.Limits.MaxOwnedBytes-reserve {
		return nil, nil, fail(CapacityExceeded, "cold-peak", 0, "Native旧根、Definition及冷暂存联合峰值不足")
	}
	if len(d.runtime) > 0 {
		v, e = v.WithSpecialCoverage(d.CoverageRanges(), water.NativePointLimits{MaxOwnedBytes: in.Limits.MaxOwnedBytes - reserve, MaxWorkSteps: in.Limits.MaxValidationPoints + uint64(v.Info().PointCount)})
		if e != nil {
			return nil, nil, e
		}
	}
	d.info.Cost.OwnedBytes = d.DynamicOwnedBytes()
	d.seal()
	return d, v, nil
}
func (d *Definition) ResourceUniverse() *ResourceUniverse {
	if d == nil {
		return nil
	}
	return d.universe
}
func (d *Definition) AuthorKey() Key {
	if d == nil {
		return Key{}
	}
	return d.authorKey
}
func (d *Definition) InactiveRawCount() uint32 {
	if d == nil {
		return 0
	}
	return d.inactiveRawCount
}
func (d *Definition) ProjectionRecord(n uint32) (doo.SpecialDoodad, error) {
	r, e := d.Runtime(n)
	if e != nil {
		return doo.SpecialDoodad{}, e
	}
	return doo.SpecialDoodad{TypeID: [4]byte(r.TypeID), Variation: r.Variation, X: r.X, Y: r.Y}, nil
}
func (d *Definition) sealCanonical() error {
	p, e := doo.MeasureSpecialProjection(uint32(len(d.runtime)), d.ProjectionRecord, catalogBudget)
	if e == nil {
		d.authorKey = Key(p.SHA256)
	}
	return e
}
func (d *Definition) CoverageRanges() []water.NativeSpecialRange {
	if d == nil {
		return nil
	}
	out := make([]water.NativeSpecialRange, 0, len(d.runtime))
	for _, r := range d.runtime {
		if r.Range.X1 >= r.Range.X0 && r.Range.Y1 >= r.Range.Y0 {
			out = append(out, water.NativeSpecialRange{r.Range.X0, r.Range.Y0, r.Range.X1, r.Range.Y1})
		}
	}
	return out
}
func (d *Definition) RuntimeHandle(n uint32) (Handle, error) {
	if d == nil || int(n) >= len(d.handles) {
		return Handle{}, fail(InvalidInput, "handle", n, "runtime越界")
	}
	return d.handles[n], nil
}
func (d *Definition) FindHandle(h Handle) (uint32, bool) {
	if d == nil || h.Generation == 0 {
		return 0, false
	}
	for i, q := range d.handles {
		if q == h {
			return uint32(i), true
		}
	}
	return 0, false
}
func (d *Definition) FirstAtOrigin(x, y int32) (uint32, bool) {
	if d != nil {
		for i, r := range d.runtime {
			if r.X == x && r.Y == y {
				return uint32(i), true
			}
		}
	}
	return 0, false
}
func (d *Definition) rebuild() {
	d.coverage = map[uint64]uint32{}
	seen := map[FourCC]bool{}
	d.types = nil
	for i := range d.runtime {
		r := &d.runtime[i]
		r.Index = uint32(i)
		if !seen[r.TypeID] {
			seen[r.TypeID] = true
			d.types = append(d.types, r.TypeID)
		}
		for x := r.Range.X0; x <= r.Range.X1; x++ {
			for y := r.Range.Y0; y <= r.Range.Y1; y++ {
				k := uint64(y)*uint64(d.info.Identity.Width-1) + uint64(x)
				if _, ok := d.coverage[k]; !ok {
					d.coverage[k] = uint32(i)
				}
			}
		}
	}
	d.info.RuntimeCount = uint32(len(d.runtime))
	if d.universe != nil {
		d.info.Cost.OwnedBytes = d.DynamicOwnedBytes()
	}
	d.seal()
	_ = d.sealCanonical()
}
func (d *Definition) cloneMutable() *Definition {
	n := *d
	if n.provenance == nil {
		n.provenance = d
	}
	n.runtime = append([]RuntimeInfo(nil), d.runtime...)
	n.runtimeImage = append([]uint32(nil), d.runtimeImage...)
	n.handles = append([]Handle(nil), d.handles...)
	return &n
}
func (d *Definition) RemoveOrigin(x, y int32) (*Definition, RuntimeInfo, Handle, bool, error) {
	i, ok := d.FirstAtOrigin(x, y)
	if !ok {
		return d, RuntimeInfo{}, Handle{}, false, nil
	}
	if e := d.checkMutation(); e != nil {
		return nil, RuntimeInfo{}, Handle{}, false, e
	}
	n := d.cloneMutable()
	old, h := n.runtime[i], n.handles[i]
	last := len(n.runtime) - 1
	n.runtime[i] = n.runtime[last]
	n.runtimeImage[i] = n.runtimeImage[last]
	n.handles[i] = n.handles[last]
	n.runtime = n.runtime[:last]
	n.runtimeImage = n.runtimeImage[:last]
	n.handles = n.handles[:last]
	n.rebuild()
	return n, old, h, true, nil
}
func (d *Definition) Append(record RawRecord, h Handle, native *water.NativePointView, hot bool) (*Definition, bool, error) {
	q, ok, e := d.Candidate(record, native)
	if e != nil || !ok {
		return d, ok, e
	}
	return d.AppendAdmitted(record, h, q, hot)
}

// AppendAdmitted消费同universe已封准入体；热整地后不能额外再做第二次准入。
func (d *Definition) AppendAdmitted(record RawRecord, h Handle, q *Definition, hot bool) (*Definition, bool, error) {
	if d == nil || d.universe == nil {
		return nil, false, fail(MissingResource, "append", 0, "缺已绑定universe")
	}
	if hot && !d.universe.AuthorEligible(record.TypeID) {
		return nil, false, fail(IdentityMismatch, "append", 0, "非热C类型")
	}
	entry, ok := d.universe.entries[record.TypeID]
	if !ok {
		return nil, false, fail(MissingResource, "append", 0, "类型未准备")
	}
	_ = entry
	if q == nil || q.candidateUniverse != d.universe || len(q.runtime) != 1 || len(q.raw) != 1 || q.raw[0].Record != record {
		return nil, false, fail(IdentityMismatch, "append", 0, "准入体不是同一冻结候选")
	}
	if uint64(len(d.runtime)+1) > d.universe.limits.MaxRecords {
		return nil, false, fail(CapacityExceeded, "append", 0, "运行数量超限")
	}
	if e := d.checkMutation(); e != nil {
		return nil, false, e
	}
	if q.DynamicOwnedBytes() > d.universe.limits.MaxOwnedBytes-d.DynamicOwnedBytes() || d.MutationUpper() > d.universe.limits.MaxOwnedBytes-d.DynamicOwnedBytes()-q.DynamicOwnedBytes() {
		return nil, false, fail(CapacityExceeded, "append", 0, "候选准入体和旧新动态页联合峰值不足")
	}
	n := d.cloneMutable()
	if h.Generation == 0 {
		if n.nextHandle == ^uint32(0) {
			return nil, false, fail(CapacityExceeded, "handle", 0, "句柄溢出")
		}
		h = Handle{n.nextHandle, 1}
		n.nextHandle++
	}
	r := q.runtime[0]
	r.RawOrdinal = ^uint32(0)
	if h.Slot < uint32(len(n.raw)) {
		r.RawOrdinal = h.Slot
	}
	// 新记录引用固定universe图像页，旧原页保持共享。
	image := q.images[q.runtimeImage[0]]
	at := uint32(len(n.images))
	for i, p := range n.images {
		if p.identity == image.identity {
			at = uint32(i)
			break
		}
	}
	if int(at) == len(n.images) {
		n.images = append(append([]imagePage(nil), n.images...), image)
	}
	n.runtime = append(n.runtime, r)
	n.runtimeImage = append(n.runtimeImage, at)
	n.handles = append(n.handles, h)
	n.rebuild()
	return n, true, nil
}
func (d *Definition) ModelRule(id FourCC) (ModelRule, error) {
	if d == nil || d.universe == nil {
		return ModelRule{}, fail(MissingResource, "model", 0, "缺universe")
	}
	e, ok := d.universe.entries[id]
	if !ok {
		return ModelRule{}, fail(MissingResource, "model", 0, "类型未准备")
	}
	return e.Model, nil
}

// 稳定枚举仅用于小目录，运行顺序不排序。
func sortedTypes(m map[FourCC]ResourceEntryInput) []FourCC {
	out := make([]FourCC, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return string(out[i][:]) < string(out[j][:]) })
	return out
}
