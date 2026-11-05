package cliff

import (
	"crypto/sha256"
	"encoding/binary"
	"reflect"
	"terrainstudiokaijuv3/internal/war3/special"
	"unsafe"
)

type CliffPrefixInput struct {
	UniverseKey                   Key
	Before, After                 *TopologyCatalog
	BeforeIDs, AfterIDs           []FourCC
	MaxOwnedBytes, MaxExportBytes uint64
}
type CliffPrefixInfo struct {
	UniverseKey, BeforePaletteKey, AfterPaletteKey Key
	BeforeCatalogKey, AfterCatalogKey              Key
	BeforeCount, AfterCount                        uint32
	OwnedBytes, ExportBytes                        uint64
}
type CliffPrefixTransition struct {
	info          CliffPrefixInfo
	before, after *TopologyCatalog
	ids           []FourCC
	// rewrite：整表替换/删除过渡（CompileCliffRewrite），非前缀追加。
	rewrite bool
}

func CliffPaletteKey(ids []FourCC) Key {
	h := sha256.New()
	h.Write([]byte("R14/CliffPalette/1"))
	h.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(ids))))
	for _, id := range ids {
		h.Write(id[:])
	}
	var k Key
	copy(k[:], h.Sum(nil))
	return k
}
func CompileCliffPrefix(in CliffPrefixInput) (*CliffPrefixTransition, error) {
	b, a := in.Before, in.After
	if b == nil || a == nil || in.UniverseKey == (Key{}) || b.info.UniverseKey != in.UniverseKey || a.info.UniverseKey != in.UniverseKey || in.MaxOwnedBytes == 0 || in.MaxExportBytes == 0 || len(in.AfterIDs) < len(in.BeforeIDs) || uint64(len(in.AfterIDs))*4 > CatalogBudgetBytes {
		return nil, fault(IdentityMismatch, "cliff-prefix", "目录或完整头来源无效")
	}
	bytes := uint64(unsafe.Sizeof(CliffPrefixTransition{})) + uint64(len(in.AfterIDs))*4
	if bytes > in.MaxOwnedBytes || uint64(len(in.AfterIDs))*4 > in.MaxExportBytes {
		return nil, fault(CapacityExceeded, "cliff-prefix", "前缀分配预扣不足")
	}
	if !reflect.DeepEqual(in.BeforeIDs, b.cliff) || !reflect.DeepEqual(in.AfterIDs, a.cliff) || !reflect.DeepEqual(in.BeforeIDs, in.AfterIDs[:len(in.BeforeIDs)]) || b.layout.info.Key != a.layout.info.Key || b.profile != a.profile || b.height.Info().Key != a.height.Info().Key || b.special != a.special || b.line != a.line {
		return nil, fault(IdentityMismatch, "cliff-prefix", "旧头、规则或布局改义")
	}
	for id, row := range b.rows {
		if a.rows[id] != row {
			return nil, fault(IdentityMismatch, "cliff-prefix", "旧类型行改义")
		}
	}
	for id, m := range b.models {
		q, ok := a.models[id]
		if !ok || q.Source == nil || m.Source.Info().Key != q.Source.Info().Key {
			return nil, fault(IdentityMismatch, "cliff-prefix", "旧ModelID或源改义")
		}
	}
	for k, id := range b.modelIDs {
		if a.modelIDs[k] != id {
			return nil, fault(IdentityMismatch, "cliff-prefix", "旧模型路径分域改义")
		}
	}
	for k, o := range b.textures {
		if a.textures[k] != o {
			return nil, fault(IdentityMismatch, "cliff-prefix", "旧纹理对象改义")
		}
	}
	p := &CliffPrefixTransition{before: b, after: a, ids: append([]FourCC(nil), in.AfterIDs...)}
	p.info = CliffPrefixInfo{in.UniverseKey, CliffPaletteKey(in.BeforeIDs), CliffPaletteKey(in.AfterIDs), b.info.Key, a.info.Key, uint32(len(in.BeforeIDs)), uint32(len(in.AfterIDs)), bytes, uint64(len(in.AfterIDs)) * 4}
	return p, nil
}
func (p *CliffPrefixTransition) Info() CliffPrefixInfo {
	if p == nil {
		return CliffPrefixInfo{}
	}
	return p.info
}
func (p *CliffPrefixTransition) AfterCatalog() *TopologyCatalog {
	if p == nil {
		return nil
	}
	return p.after
}
func (p *CliffPrefixTransition) CliffIDs() []FourCC {
	if p == nil {
		return nil
	}
	return append([]FourCC(nil), p.ids...)
}
func (p *CliffPrefixTransition) Validate(before *TopologyCatalog, ids []FourCC) error {
	if p == nil || before == nil || p.before.info.Key != before.info.Key || p.info.BeforePaletteKey != CliffPaletteKey(ids) || !reflect.DeepEqual(ids, p.before.cliff) {
		return fault(IdentityMismatch, "cliff-prefix", "真实前驱不匹配")
	}
	return nil
}
func (s *State) TopologyCatalog() *TopologyCatalog {
	if s == nil {
		return nil
	}
	return s.catalog
}

// CliffIDs返回该已封目录的完整逻辑头；水内部后继不能借Doc尚未安装的旧头。
func (c *TopologyCatalog) CliffIDs() []FourCC {
	if c == nil {
		return nil
	}
	return append([]FourCC(nil), c.cliff...)
}
func (s *State) RebindCliffPrefix(p *CliffPrefixTransition) (*State, error) {
	if s == nil || p == nil {
		return nil, fault(InvalidInput, "cliff-prefix", "状态或前缀为空")
	}
	if e := p.Validate(s.catalog, s.catalog.cliff); e != nil {
		return nil, e
	}
	n := s.Clone()
	n.catalog = p.after
	n.resourceKey = p.after.info.ResourceKey
	n.seal()
	return n, nil
}

// 冷输入由同一次有限universe持有；返回自有头切片，不重新解析地图或执行I/O。
func (c *TopologyCatalog) PrefixInput(ids []FourCC) (TopologyCatalogInput, error) {
	if c == nil || c.prefixInput == nil {
		return TopologyCatalogInput{}, fault(MissingResource, "cliff-prefix", "缺同次冷输入")
	}
	q := *c.prefixInput
	q.Initial.CliffIDs = append([]FourCC(nil), ids...)
	return q, nil
}

func (c *TopologyCatalog) PrefixCompatible(other *TopologyCatalog) bool {
	if c == nil || other == nil {
		return false
	}
	if c.info.Key == other.info.Key {
		return true
	}
	a, b := c, other
	if len(a.cliff) > len(b.cliff) {
		a, b = b, a
	}
	if len(a.cliff) == len(b.cliff) && len(a.models) > len(b.models) {
		a, b = b, a
	}
	if a.info.UniverseKey == (Key{}) || a.info.UniverseKey != b.info.UniverseKey || !reflect.DeepEqual(a.cliff, b.cliff[:len(a.cliff)]) || a.layout.info.Key != b.layout.info.Key || a.profile != b.profile || a.height.Info().Key != b.height.Info().Key || a.special != b.special && !a.SpecialCompatible(b) || a.line != b.line {
		return false
	}
	for id, row := range a.rows {
		if b.rows[id] != row {
			return false
		}
	}
	for id, m := range a.models {
		q, ok := b.models[id]
		if !ok || m.Source.Info().Key != q.Source.Info().Key {
			return false
		}
	}
	for k, id := range a.modelIDs {
		if b.modelIDs[k] != id {
			return false
		}
	}
	for k, o := range a.textures {
		if b.textures[k] != o {
			return false
		}
	}
	return true
}

// MetadataBytes不计借用的不可变模型/纹理正文，只计此逻辑目录本身。
func (c *TopologyCatalog) MetadataBytes() uint64 {
	if c == nil {
		return 0
	}
	n := uint64(unsafe.Sizeof(*c)) + uint64(cap(c.ground)+cap(c.cliff))*4 + uint64(len(c.rows))*(uint64(unsafe.Sizeof(CliffTypeRow{}))+48) + uint64(len(c.counts))*64 + uint64(len(c.modelIDs))*80 + uint64(len(c.models))*(uint64(unsafe.Sizeof(ModelResource{}))+32) + uint64(len(c.textures))*64 + uint64(len(c.groundSet))*32
	if c.prefixInput != nil {
		n += uint64(unsafe.Sizeof(*c.prefixInput)) + uint64(cap(c.prefixInput.prefixModels))*uint64(unsafe.Sizeof(ModelRequest{})) + uint64(cap(c.prefixInput.prefixSpecialModels))*uint64(unsafe.Sizeof(ModelID(0)))
	}
	for k := range c.modelIDs {
		n += uint64(len(k.path))
	}
	n += uint64(cap(c.specialRules)) * uint64(unsafe.Sizeof(special.ModelRule{}))
	for _, plans := range c.specialPlans {
		n += 64 + uint64(cap(plans))*uint64(unsafe.Sizeof(slotPlan{}))
	}
	return n
}
func (p *CliffPrefixTransition) RetainedMetadataBytes() uint64 {
	if p == nil {
		return 0
	}
	return p.info.OwnedBytes + p.after.MetadataBytes()
}
