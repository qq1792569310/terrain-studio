package cliff

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"sort"
	"strings"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
	"unsafe"
)

type TopologyCatalogInput struct {
	UniverseKey      Key
	Initial          SelectionInput
	InitialSelection *Selection
	Height           *special.HeightDefinition
	SourceKey        Key
	// 仅PrefixInput可借出已封存请求；新目录不得重新编号旧ModelID。
	prefixModels        []ModelRequest
	prefixSpecialModels []ModelID
	// rewrite：RewriteInput已按新头重排请求，即使为空也不回落开图冷选择。
	rewrite bool
}
type TopologyCatalogInfo struct {
	UniverseKey, CliffPaletteKey               Key
	Key, DomainKey, ResourceKey                Key
	OwnedBytes, ModelCount, GroundBindingCount uint64
}
type TopologyCatalogPlan struct {
	input    TopologyCatalogInput
	types    []uint32
	keys     []string
	required []CliffTypeRequirement
	domain   Key
}
type catalogProbeGroup struct {
	typ   uint32
	key   string
	count uint8
	ramp  bool
}

type TopologyCatalogCursor struct {
	plan    *TopologyCatalogPlan
	rows    map[uint32]CliffTypeRow
	groups  []catalogProbeGroup
	at      int
	variant uint8
	mdx     bool
	serial  uint32
	proof   Key
}
type TopologyCatalogSelection struct {
	plan          *TopologyCatalogPlan
	rows          map[uint32]CliffTypeRow
	groups        []catalogProbeGroup
	models        []ModelRequest
	specialModels []ModelID
	ground        []FourCC
	proof         Key
}
type TopologyCatalogStep struct {
	Cursor    *TopologyCatalogCursor
	Probes    []ModelProbe
	Selection *TopologyCatalogSelection
}
type TopologyCatalogResources struct {
	UniverseKey Key
	Resources   Resources
	GroundIDs   []FourCC
	SourceKey   Key
	OwnedBytes  uint64
}
type catalogModelKey struct {
	typ           uint32
	path          string
	ramp, special bool
}
type catalogGroupKey struct {
	typ uint32
	key string
}
type TopologyCatalog struct {
	specialBaseKey Key
	prefixInput    *TopologyCatalogInput
	info           TopologyCatalogInfo
	layout         *GridLayout
	stamp          GroundStamp
	profile        Profile
	height         *special.HeightDefinition
	ground, cliff  []FourCC
	rows           map[uint32]CliffTypeRow
	counts         map[catalogGroupKey]uint8
	modelIDs       map[catalogModelKey]ModelID
	models         map[ModelID]ModelResource
	textures       map[[2]uint32]TextureObjectKey
	line           TextureObjectKey
	initialKey     Key
	special        *special.Definition
	specialRules   []special.ModelRule
	groundSet      map[FourCC]bool
	specialPlans   map[ChunkID][]slotPlan
}

func (p *TopologyCatalogPlan) RequiredCliffTypes() []CliffTypeRequirement {
	if p == nil {
		return nil
	}
	return append([]CliffTypeRequirement(nil), p.required...)
}
func (s *TopologyCatalogSelection) ModelRequests() []ModelRequest {
	if s == nil {
		return nil
	}
	return append([]ModelRequest(nil), s.models...)
}
func (s *TopologyCatalogSelection) SpecialModelIDs() []ModelID {
	if s == nil {
		return nil
	}
	return append([]ModelID(nil), s.specialModels...)
}
func (s *TopologyCatalogSelection) RequiredGroundIDs() []FourCC {
	if s == nil {
		return nil
	}
	return append([]FourCC(nil), s.ground...)
}
func (c *TopologyCatalog) Info() TopologyCatalogInfo {
	if c == nil {
		return TopologyCatalogInfo{}
	}
	return c.info
}

func topologyKeys(maximum int32) []string {
	seen := map[string]bool{}
	var out []string
	for a := int32(0); a <= min(maximum, 2); a++ {
		for b := int32(0); b <= min(maximum, 2); b++ {
			for c := int32(0); c <= min(maximum, 2); c++ {
				for d := int32(0); d <= min(maximum, 2); d++ {
					lo, hi := min(a, b, c, d), max(a, b, c, d)
					if lo == hi {
						continue
					}
					k := quadKey([4]byte{byte('A' + a - lo), byte('A' + b - lo), byte('A' + c - lo), byte('A' + d - lo)})
					if !seen[k] {
						seen[k] = true
						out = append(out, k)
					}
				}
			}
		}
	}
	return out
}
func planTopologyCatalogNative(in TopologyCatalogInput) (*TopologyCatalogPlan, error) {
	if in.InitialSelection == nil || in.Height == nil || in.SourceKey == (Key{}) || in.Initial.Layout == nil {
		return nil, fault(InvalidInput, "topology-catalog", "缺真实初始选择、规则或来源")
	}
	if e := validateSnapshot(in.Initial.Layout, in.Initial.Snapshot); e != nil {
		return nil, e
	}
	if e := checkLimits(in.Initial.Limits); e != nil {
		return nil, e
	}
	p0 := in.InitialSelection.plan
	if p0 == nil || p0.layout.info.Key != in.Initial.Layout.info.Key || p0.stamp != in.Initial.Snapshot.Stamp || p0.profile != in.Initial.Profile || p0.special != in.Initial.SpecialRuntime {
		return nil, fault(IdentityMismatch, "topology-catalog", "初始选择不是同一实际冷输入")
	}
	bound, m, e := ruleIdentity(in.Initial.Snapshot.Ground)
	if e != nil {
		return nil, e
	}
	if !bound || m != in.Height.Info().MaxLayer || m < 0 || m > 15 {
		return nil, fault(IdentityMismatch, "topology-catalog", "实际Height/层域不符")
	}
	if len(in.Initial.CliffIDs) == 0 || uint64(len(in.Initial.CliffIDs))*4 > CatalogBudgetBytes || uint64(len(in.Initial.GroundIDs))*4 > CatalogBudgetBytes {
		return nil, fault(CapacityExceeded, "topology-catalog", "完整palette为空或超预算")
	}
	types := map[uint32]bool{0: true}
	for i := uint32(0); uint64(i) < in.Initial.Snapshot.View.PointCount(); i++ {
		var q [7]byte
		if in.Initial.Snapshot.View.Native != nil {
			var e error
			q, e = in.Initial.Snapshot.View.Native.ProjectAuthor(i, [7]byte{0, 0, 0, 0, 0, 0, 0xf0})
			if errors.Is(e, water.ErrNativePointUnknown) {
				continue
			}
			if e != nil {
				return nil, e
			}
		} else {
			q = snapshotFields(in.Initial.Snapshot, PointID(i), [7]byte{0, 0, 0, 0, 0, 0, 0xf0})
		}
		t := uint32(q[6] >> 4)
		if t != 15 {
			types[t] = true
		}
	}
	first := map[FourCC]bool{}
	for i, id := range in.Initial.CliffIDs {
		if !first[id] {
			first[id] = true
			t := uint32(uint8(i<<4) >> 4)
			if t != 15 {
				types[t] = true
			}
		}
	}
	p := &TopologyCatalogPlan{input: in, keys: topologyKeys(m)}
	for t := range types {
		if int(t) < len(in.Initial.CliffIDs) {
			p.types = append(p.types, t)
		}
	}
	sort.Slice(p.types, func(i, j int) bool { return p.types[i] < p.types[j] })
	req := map[uint32]CliffFieldMask{}
	for _, r := range p0.required {
		// 整表删除后冷选择的高位下标可能已不在新头内。
		if int(r.PaletteIndex) < len(in.Initial.CliffIDs) {
			req[r.PaletteIndex] |= r.Fields
		}
	}
	for _, t := range p.types {
		req[t] |= NeedGroundTile | NeedUpperTile | NeedTexture
		if len(p.keys) != 0 {
			req[t] |= NeedModelStem | NeedRampStem
		}
	}
	var order []uint32
	for t := range req {
		order = append(order, t)
	}
	sort.Slice(order, func(i, j int) bool { return order[i] < order[j] })
	for _, t := range order {
		p.required = append(p.required, CliffTypeRequirement{t, in.Initial.CliffIDs[t], req[t]})
	}
	reserve := uint64(len(p.keys))*uint64(len(p.types))*512 + uint64(len(p.required))*uint64(unsafe.Sizeof(CliffTypeRequirement{}))
	if reserve > CatalogBudgetBytes {
		return nil, fault(CapacityExceeded, "topology-catalog", "有限请求元数据超预算")
	}
	h := sha256.New()
	h.Write([]byte("R11/TopologyDomain/1"))
	h.Write(in.SourceKey[:])
	h.Write([]byte(fmt.Sprint(rampEntries)))
	hi := in.Height.Info()
	h.Write(hi.Key[:])
	h.Write(p0.layout.info.Key[:])
	for _, v := range in.Initial.GroundIDs {
		h.Write(v[:])
	}
	for _, v := range in.Initial.CliffIDs {
		h.Write(v[:])
	}
	for _, t := range p.types {
		h.Write(binary.LittleEndian.AppendUint32(nil, t))
	}
	for _, k := range p.keys {
		h.Write([]byte(k))
	}
	if p0.special != nil {
		q := p0.special.Info()
		h.Write(q.Key[:])
	}
	copy(p.domain[:], h.Sum(nil))
	return p, nil
}
func BeginTopologyCatalog(p *TopologyCatalogPlan, rows []CliffTypeRow) (TopologyCatalogStep, error) {
	if p == nil {
		return TopologyCatalogStep{}, fault(InvalidInput, "topology-catalog", "空计划")
	}
	r, e := validatedCliffRows(p.required, rows)
	if e != nil {
		return TopologyCatalogStep{}, e
	}
	c := &TopologyCatalogCursor{plan: p, rows: r}
	for _, t := range p.types {
		for _, k := range p.keys {
			c.groups = append(c.groups, catalogProbeGroup{typ: t, key: k})
		}
	}
	for _, t := range p.types {
		if p.input.Height.Info().MaxLayer == 0 {
			continue
		}
		seen := map[string]bool{}
		for _, entry := range rampEntries {
			key := strings.ReplaceAll(entry.key, "R", "L")
			if !seen[key] {
				seen[key] = true
				c.groups = append(c.groups, catalogProbeGroup{typ: t, key: key, ramp: true})
			}
		}
	}
	return topologyCatalogStep(c)
}
func (c *TopologyCatalogCursor) probe() ModelProbe {
	g := c.groups[c.at]
	ext := ".mdl"
	if c.mdx {
		ext = ".mdx"
	}
	stem := c.rows[g.typ].ModelStem
	if g.ramp {
		stem = c.rows[g.typ].RampStem
	}
	return ModelProbe{c.serial, fmt.Sprintf("Doodads\\Terrain\\%s%s%d%s", stem, g.key, c.variant, ext)}
}
func AdvanceTopologyCatalog(c *TopologyCatalogCursor, a ModelPresence) (TopologyCatalogStep, error) {
	if c == nil || c.at >= len(c.groups) {
		return TopologyCatalogStep{}, fault(InvalidInput, "topology-probe", "无待探测项")
	}
	p := c.probe()
	if p.ID != a.ProbeID || p.Path != a.Path {
		return TopologyCatalogStep{}, fault(IdentityMismatch, "topology-probe", "探针原序/路径不符")
	}
	n := *c
	n.groups = append([]catalogProbeGroup(nil), c.groups...)
	n.serial++
	h := sha256.New()
	h.Write(n.proof[:])
	h.Write(binary.LittleEndian.AppendUint32(nil, p.ID))
	h.Write([]byte(p.Path))
	b := byte(0)
	if a.Present {
		b = 1
	}
	h.Write([]byte{b})
	copy(n.proof[:], h.Sum(nil))
	if a.Present {
		n.groups[n.at].count++
		n.variant++
		n.mdx = false
		if n.variant == 4 || n.groups[n.at].ramp {
			n.at++
			n.variant = 0
		}
	} else if !n.mdx {
		n.mdx = true
	} else {
		n.at++
		n.variant = 0
		n.mdx = false
	}
	return topologyCatalogStep(&n)
}
func topologyCatalogStep(c *TopologyCatalogCursor) (TopologyCatalogStep, error) {
	if c.at < len(c.groups) {
		return TopologyCatalogStep{Cursor: c, Probes: []ModelProbe{c.probe()}}, nil
	}
	s := &TopologyCatalogSelection{plan: c.plan, rows: c.rows, groups: append([]catalogProbeGroup(nil), c.groups...), proof: c.proof}
	models, specialModels := c.plan.input.InitialSelection.models, c.plan.input.InitialSelection.specialModels
	if len(c.plan.input.prefixModels) != 0 || c.plan.input.rewrite {
		models, specialModels = c.plan.input.prefixModels, c.plan.input.prefixSpecialModels
	}
	s.models = append([]ModelRequest(nil), models...)
	s.specialModels = append([]ModelID(nil), specialModels...)
	add := func(path string, typ uint32, ramp, sp bool, v uint8) {
		for _, m := range s.models {
			if m.RequestedPath == path && m.CliffTypeIndex == typ && m.Ramp == ramp && specialModel(s.specialModels, m.ID) == sp {
				return
			}
		}
		id := ModelID(len(s.models))
		s.models = append(s.models, ModelRequest{id, path, typ, ramp, v})
		if sp {
			s.specialModels = append(s.specialModels, id)
		}
	}
	for _, g := range c.groups {
		for v := uint8(0); v < g.count; v++ {
			stem := c.rows[g.typ].ModelStem
			if g.ramp {
				stem = c.rows[g.typ].RampStem
			}
			add(fmt.Sprintf("Doodads\\Terrain\\%s%s%d.mdl", stem, g.key, v), g.typ, g.ramp, false, v)
		}
	}
	if c.plan.input.Initial.SpecialRuntime != nil {
		for _, id := range c.plan.input.Initial.SpecialRuntime.ActiveTypes() {
			var rule *special.ModelRule
			for i := range c.plan.input.Initial.SpecialModels {
				if c.plan.input.Initial.SpecialModels[i].TypeID == id {
					rule = &c.plan.input.Initial.SpecialModels[i]
					break
				}
			}
			if rule == nil {
				return TopologyCatalogStep{}, fault(MissingResource, "topology-special", "缺active字段")
			}
			path, e := special.ColdModelPath(*rule)
			if e != nil {
				return TopologyCatalogStep{}, e
			}
			for _, t := range c.plan.types {
				add(path, t, false, true, 0)
			}
		}
	}
	seen := map[FourCC]bool{}
	addGround := func(id FourCC) {
		if !seen[id] {
			seen[id] = true
			s.ground = append(s.ground, id)
		}
	}
	for _, id := range c.plan.input.Initial.GroundIDs {
		addGround(id)
	}
	for _, r := range c.plan.required {
		row := c.rows[r.PaletteIndex]
		if r.Fields&NeedGroundTile != 0 && row.GroundTile.Kind == CliffTileID && row.GroundTile.ID != (FourCC{}) {
			addGround(row.GroundTile.ID)
		}
		if r.Fields&NeedUpperTile != 0 && row.UpperTile.Kind == CliffTileID && row.UpperTile.ID != (FourCC{}) {
			addGround(row.UpperTile.ID)
		}
	}
	if uint64(len(s.models))*256 > CatalogBudgetBytes {
		return TopologyCatalogStep{}, fault(CapacityExceeded, "topology-models", "完整请求表超预算")
	}
	return TopologyCatalogStep{Selection: s}, nil
}
func CompileTopologyCatalog(s *TopologyCatalogSelection, in TopologyCatalogResources) (*TopologyCatalog, error) {
	if s == nil || s.plan == nil || in.SourceKey == (Key{}) || in.OwnedBytes == 0 || in.OwnedBytes > CatalogBudgetBytes {
		return nil, fault(InvalidInput, "topology-resources", "目录身份/联合预算无效")
	}
	if len(in.Resources.Models) != len(s.models) {
		return nil, fault(MissingResource, "topology-resources", "完整可达模型没有全部准备")
	}
	c := &TopologyCatalog{layout: s.plan.input.Initial.Layout, stamp: s.plan.input.Initial.Snapshot.Stamp, profile: s.plan.input.Initial.Profile, height: s.plan.input.Height, ground: append([]FourCC(nil), s.plan.input.Initial.GroundIDs...), cliff: append([]FourCC(nil), s.plan.input.Initial.CliffIDs...), rows: s.rows, counts: map[catalogGroupKey]uint8{}, modelIDs: map[catalogModelKey]ModelID{}, models: map[ModelID]ModelResource{}, textures: map[[2]uint32]TextureObjectKey{}, line: in.Resources.NormalLineTexture, initialKey: s.plan.input.InitialSelection.Key(), special: s.plan.input.Initial.SpecialRuntime, specialRules: append([]special.ModelRule(nil), s.plan.input.Initial.SpecialModels...), groundSet: map[FourCC]bool{}}
	c.specialPlans = map[ChunkID][]slotPlan{}
	for _, plan := range s.plan.input.InitialSelection.slots {
		if plan.special {
			c.specialPlans[plan.chunk] = append(c.specialPlans[plan.chunk], plan)
		}
	}
	for _, id := range in.GroundIDs {
		c.groundSet[id] = true
	}
	for _, id := range s.ground {
		if !c.groundSet[id] {
			return nil, fault(MissingResource, "topology-ground", "完整Ground池缺项")
		}
	}
	var temporary uint64
	for _, r := range in.Resources.Models {
		if r.Source == nil || uint64(r.ID) >= uint64(len(s.models)) {
			return nil, fault(MissingResource, "topology-source", "模型ID或正文无效")
		}
		if _, ok := c.models[r.ID]; ok {
			return nil, fault(InvalidInput, "topology-source", "重复模型")
		}
		var e error
		temporary, e = checkedAdd(temporary, r.Source.Info().RetainedBytes)
		if e != nil {
			return nil, e
		}
		if temporary > CatalogBudgetBytes {
			return nil, fault(CapacityExceeded, "topology-source", "源只读导出预检超额")
		}
		c.models[r.ID] = r
	}
	for _, b := range in.Resources.Textures {
		k := [2]uint32{uint32(b.Model), b.TextureID}
		if _, ok := c.textures[k]; ok || b.Object == (TextureObjectKey{}) {
			return nil, fault(MalformedResource, "topology-texture", "重复或空逻辑对象")
		}
		if _, ok := c.models[b.Model]; !ok {
			return nil, fault(IdentityMismatch, "topology-texture", "纹理模型域不存在")
		}
		c.textures[k] = b.Object
	}
	h := sha256.New()
	h.Write([]byte("R10/TopologyResources/1"))
	h.Write(in.SourceKey[:])
	for _, m := range s.models {
		r, ok := c.models[m.ID]
		if !ok {
			return nil, fault(MissingResource, "topology-model", "完整ModelID域有孔")
		}
		info := r.Source.Info()
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(m.ID)))
		h.Write(info.Key[:])
		if e := r.Source.VisitLayerTextures(func(_ mdx.TerrainLayerID, textureID uint32) error {
			if c.textures[[2]uint32{uint32(m.ID), textureID}] == (TextureObjectKey{}) {
				return fault(MissingResource, "topology-texture", "完整层绑定缺失")
			}
			return nil
		}); e != nil {
			return nil, e
		}
		c.modelIDs[catalogModelKey{m.CliffTypeIndex, m.RequestedPath, m.Ramp, specialModel(s.specialModels, m.ID)}] = m.ID
	}
	for _, b := range in.Resources.Textures {
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(b.Model)))
		h.Write(binary.LittleEndian.AppendUint32(nil, b.TextureID))
		h.Write(b.Object[:])
	}
	h.Write(c.line[:])
	copy(c.info.ResourceKey[:], h.Sum(nil))
	c.info.DomainKey = s.plan.domain
	for _, g := range s.groups {
		if !g.ramp {
			c.counts[catalogGroupKey{g.typ, g.key}] = g.count
		}
	}
	h = sha256.New()
	h.Write([]byte("R10/TopologyCatalog/1"))
	h.Write(c.info.DomainKey[:])
	h.Write(c.info.ResourceKey[:])
	h.Write(s.proof[:])
	h.Write(c.initialKey[:])
	h.Write([]byte(fmt.Sprint(c.profile)))
	for _, r := range s.plan.required {
		row := s.rows[r.PaletteIndex]
		h.Write(binary.LittleEndian.AppendUint32(nil, r.PaletteIndex))
		h.Write([]byte(fmt.Sprint(row)))
	}
	for _, id := range in.GroundIDs {
		h.Write(id[:])
	}
	for _, m := range s.models {
		h.Write([]byte(fmt.Sprint(m)))
	}
	copy(c.info.Key[:], h.Sum(nil))
	c.info.OwnedBytes = in.OwnedBytes
	c.info.UniverseKey = s.plan.input.UniverseKey
	if in.UniverseKey != (Key{}) {
		if c.info.UniverseKey != (Key{}) && c.info.UniverseKey != in.UniverseKey {
			return nil, fault(IdentityMismatch, "cliff-universe", "输入与资源universe不一致")
		}
		c.info.UniverseKey = in.UniverseKey
	}
	c.info.CliffPaletteKey = CliffPaletteKey(c.cliff)
	if c.info.UniverseKey != (Key{}) {
		// 精确目录另持，不保前一catalog或临时cursor；路径字符串仍共享不可变正文。
		prefixBytes := uint64(unsafe.Sizeof(TopologyCatalogInput{})) + uint64(len(s.models))*uint64(unsafe.Sizeof(ModelRequest{})) + uint64(len(s.specialModels))*uint64(unsafe.Sizeof(ModelID(0)))
		if prefixBytes > CatalogBudgetBytes-c.info.OwnedBytes {
			return nil, fault(CapacityExceeded, "cliff-prefix", "完整请求目录保活超预算")
		}
		q := s.plan.input
		q.UniverseKey = c.info.UniverseKey
		q.prefixModels = make([]ModelRequest, len(s.models))
		copy(q.prefixModels, s.models)
		q.prefixSpecialModels = make([]ModelID, len(s.specialModels))
		copy(q.prefixSpecialModels, s.specialModels)
		c.prefixInput = &q
		c.info.OwnedBytes += prefixBytes
		h := sha256.New()
		h.Write(c.info.Key[:])
		h.Write(c.info.UniverseKey[:])
		h.Write(c.info.CliffPaletteKey[:])
		copy(c.info.Key[:], h.Sum(nil))
	}
	c.info.ModelCount = uint64(len(c.models))
	c.info.GroundBindingCount = uint64(len(c.groundSet))
	return c, nil
}
