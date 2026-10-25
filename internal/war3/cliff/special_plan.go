package cliff

import (
	"crypto/sha256"
	"encoding/binary"
	"sort"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
	"unsafe"
)

type SpecialCatalogCompileInput struct {
	After               *special.Definition
	Snapshot            GroundSnapshot
	GroundIDs, CliffIDs []FourCC
	ResolveModel        func(ModelRequest, FourCC) (ModelResource, []TextureBinding, error)
	Limits              Limits
}

func (c *TopologyCatalog) SpecialInput(after *special.Definition, snapshot GroundSnapshot, groundIDs, cliffIDs []FourCC) (TopologyCatalogInput, error) {
	if c == nil || after == nil || after.ResourceUniverse() == nil || c.info.UniverseKey != (Key(after.ResourceUniverse().Info().ResourceUniverseKey)) || snapshot.View.Native == nil || snapshot.Stamp.DocumentID != after.Info().Identity.DocumentID {
		return TopologyCatalogInput{}, fault(IdentityMismatch, "special-catalog", "实际运行根/Native/固定universe不一致")
	}
	q, e := c.PrefixInput(cliffIDs)
	if e != nil {
		return q, e
	}
	if len(cliffIDs) != len(c.cliff) {
		return q, fault(IdentityMismatch, "special-catalog", "须先接纳真实CliffPrefix")
	}
	for i, id := range cliffIDs {
		if id != c.cliff[i] {
			return q, fault(IdentityMismatch, "special-catalog", "完整Cliff头改义")
		}
	}
	q.Initial.Snapshot = snapshot
	q.Initial.SpecialRuntime = after
	q.Initial.GroundIDs = append([]FourCC(nil), groundIDs...)
	q.Initial.SpecialModels = nil
	for _, id := range after.ActiveTypes() {
		r, err := after.ModelRule(id)
		if err != nil {
			return q, err
		}
		q.Initial.SpecialModels = append(q.Initial.SpecialModels, r)
	}
	return q, nil
}

// CompileSpecialCatalog只构造小目录；resolver借固定已备池，不执行IO、解析或GPU上传。
func (c *TopologyCatalog) CompileSpecialCatalog(in SpecialCatalogCompileInput) (*TopologyCatalog, error) {
	q, e := c.SpecialInput(in.After, in.Snapshot, in.GroundIDs, in.CliffIDs)
	if e != nil {
		return nil, e
	}
	nbytes := uint64(unsafe.Sizeof(TopologyCatalog{})) + uint64(len(c.models)+int(in.After.Info().RuntimeCount))*512 + uint64(len(c.textures))*64 + uint64(len(c.modelIDs))*128
	if in.Limits.MaxOwnedBytes == 0 || nbytes > in.Limits.MaxOwnedBytes {
		return nil, fault(CapacityExceeded, "special-catalog", "旧新目录信用不足")
	}
	p := &SelectionPlan{layout: c.layout, stamp: in.Snapshot.Stamp, minimum: c.height.Info().MaxLayer, ground: append([]FourCC(nil), in.GroundIDs...), cliff: append([]FourCC(nil), in.CliffIDs...), special: in.After, limits: in.Limits, profile: c.profile}
	if e := p.appendSpecialSlots(q.Initial, func(uint32, CliffFieldMask) {}); e != nil {
		return nil, e
	}
	n := *c
	n.special = in.After
	n.specialRules = append([]special.ModelRule(nil), q.Initial.SpecialModels...)
	n.specialPlans = map[ChunkID][]slotPlan{}
	n.models = map[ModelID]ModelResource{}
	n.modelIDs = map[catalogModelKey]ModelID{}
	n.textures = map[[2]uint32]TextureObjectKey{}
	for k, v := range c.models {
		n.models[k] = v
	}
	for k, v := range c.modelIDs {
		n.modelIDs[k] = v
	}
	for k, v := range c.textures {
		n.textures[k] = v
	}
	requests := append([]ModelRequest(nil), q.prefixModels...)
	specialIDs := append([]ModelID(nil), q.prefixSpecialModels...)
	for _, sp := range p.slots {
		key := catalogModelKey{sp.typ, sp.specialPath, false, true}
		id, ok := n.modelIDs[key]
		if !ok {
			if in.ResolveModel == nil {
				return nil, fault(MissingResource, "special-catalog", "新请求缺固定池resolver")
			}
			id = ModelID(len(requests))
			req := ModelRequest{ID: id, RequestedPath: sp.specialPath, CliffTypeIndex: sp.typ}
			model, textures, err := in.ResolveModel(req, in.CliffIDs[sp.typ])
			if err != nil {
				return nil, err
			}
			if model.Source == nil || model.ID != id {
				return nil, fault(IdentityMismatch, "special-catalog", "新模型ID/源不符")
			}
			n.models[id] = model
			n.modelIDs[key] = id
			requests = append(requests, req)
			specialIDs = append(specialIDs, id)
			for _, b := range textures {
				if b.Model != id || b.Object == (TextureObjectKey{}) {
					return nil, fault(IdentityMismatch, "special-catalog", "新纹理绑定域不符")
				}
				k := [2]uint32{uint32(id), b.TextureID}
				if _, exists := n.textures[k]; exists {
					return nil, fault(IdentityMismatch, "special-catalog", "新纹理重复")
				}
				n.textures[k] = b.Object
			}
			if err := model.Source.VisitLayerTextures(func(_ mdx.TerrainLayerID, textureID uint32) error {
				if _, ok := n.textures[[2]uint32{uint32(id), textureID}]; !ok {
					return fault(MissingResource, "special-catalog", "新模型层缺真实纹理绑定")
				}
				return nil
			}); err != nil {
				return nil, err
			}
		}
		sp.model = id
		n.specialPlans[sp.chunk] = append(n.specialPlans[sp.chunk], sp)
	}
	q.prefixModels = requests
	q.prefixSpecialModels = specialIDs
	n.prefixInput = &q
	n.info.ModelCount = uint64(len(n.models))
	if n.MetadataBytes() > in.Limits.MaxOwnedBytes {
		return nil, fault(CapacityExceeded, "special-catalog", "实际小目录超过已预扣信用")
	}
	n.info.OwnedBytes = c.info.OwnedBytes - min(c.info.OwnedBytes, c.MetadataBytes()) + n.MetadataBytes()
	n.specialBaseKey = c.info.Key
	h := sha256.New()
	h.Write([]byte("R15/SpecialResources/1"))
	h.Write(c.info.ResourceKey[:])
	for _, r := range requests {
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(r.ID)))
		m := n.models[r.ID]
		mk := m.Source.Info().Key
		h.Write(mk[:])
	}
	textureKeys := make([][2]uint32, 0, len(n.textures))
	for key := range n.textures {
		textureKeys = append(textureKeys, key)
	}
	sort.Slice(textureKeys, func(i, j int) bool {
		return textureKeys[i][0] < textureKeys[j][0] || textureKeys[i][0] == textureKeys[j][0] && textureKeys[i][1] < textureKeys[j][1]
	})
	for _, key := range textureKeys {
		h.Write(binary.LittleEndian.AppendUint32(nil, key[0]))
		h.Write(binary.LittleEndian.AppendUint32(nil, key[1]))
		object := n.textures[key]
		h.Write(object[:])
	}
	copy(n.info.ResourceKey[:], h.Sum(nil))
	h = sha256.New()
	h.Write([]byte("R15/SpecialCatalog/1"))
	h.Write(c.info.Key[:])
	h.Write(n.info.ResourceKey[:])
	k := in.After.Info().Key
	h.Write(k[:])
	for _, r := range requests {
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(r.ID)))
		h.Write([]byte(r.RequestedPath))
		m := n.models[r.ID]
		mk := m.Source.Info().Key
		h.Write(mk[:])
	}
	for _, r := range p.slots {
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(r.cell)))
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(r.model)))
	}
	copy(n.info.Key[:], h.Sum(nil))
	return &n, nil
}

// SpecialMatches仅核当前已用origin的真实ID11域；不读取其它Native字段。
func (c *TopologyCatalog) SpecialMatches(d *special.Definition, n *water.NativePointView) (bool, error) {
	if c == nil || d == nil || n == nil || c.special != d {
		return false, nil
	}
	for i := uint32(0); i < d.Info().RuntimeCount; i++ {
		r, e := d.Runtime(i)
		if e != nil {
			return false, e
		}
		p, e := n.ProjectAuthor(uint32(r.Y)*n.Info().Width+uint32(r.X), [7]byte{0, 0, 0, 0, 0, 0, 0xf0})
		if e != nil {
			return false, e
		}
		typ := uint32(p[6] >> 4)
		if typ == 15 {
			typ = 0
		}
		found := false
		for _, ss := range c.specialPlans {
			for _, sp := range ss {
				if sp.runtimeIndex == i && sp.typ == typ {
					found = true
					break
				}
			}
		}
		if !found {
			return false, nil
		}
	}
	return true, nil
}
func (c *TopologyCatalog) SpecialCompatible(other *TopologyCatalog) bool {
	if c == nil || other == nil || c.info.UniverseKey == (Key{}) || c.info.UniverseKey != other.info.UniverseKey || c.layout.info.Key != other.layout.info.Key || c.profile != other.profile || c.height.Info().Key != other.height.Info().Key {
		return false
	}
	for id, m := range c.models {
		q, ok := other.models[id]
		if !ok || m.Source == nil || q.Source == nil || m.Source.Info().Key != q.Source.Info().Key {
			return false
		}
	}
	for id, k := range c.textures {
		if other.textures[id] != k {
			return false
		}
	}
	if len(c.cliff) > len(other.cliff) {
		return false
	}
	for i, id := range c.cliff {
		if other.cliff[i] != id {
			return false
		}
	}
	if c.special == other.special {
		return true
	}
	if c.special == nil || other.special == nil || c.special.ResourceUniverse() == nil || other.special.ResourceUniverse() == nil {
		return false
	}
	return c.special.ResourceUniverse().Info().Key == other.special.ResourceUniverse().Info().Key
}

// ValidateSpecialSuccessor复核原前缀，再核中间目录到真实special后继；兼容关系不能代替该原序。
func (c *TopologyCatalog) ValidateSpecialSuccessor(after *TopologyCatalog, prefix *CliffPrefixTransition) error {
	if c == nil || after == nil {
		return fault(IdentityMismatch, "special-successor", "目录前后根为空")
	}
	middle := c
	if prefix != nil {
		if e := prefix.Validate(c, c.cliff); e != nil {
			return e
		}
		middle = prefix.after
	}
	if middle == after {
		return nil
	}
	if after.specialBaseKey != middle.info.Key || len(middle.cliff) != len(after.cliff) || !middle.SpecialCompatible(after) || !middle.PrefixCompatible(after) {
		return fault(IdentityMismatch, "special-successor", "special目录不是原中间目录的直接后继")
	}
	for i, id := range middle.cliff {
		if after.cliff[i] != id {
			return fault(IdentityMismatch, "special-successor", "special后继改动了完整Cliff头")
		}
	}
	return nil
}

func (s *State) RebindSpecialCatalog(c *TopologyCatalog, layers *special.LayerState) (*State, error) {
	n, _, e := s.rebindSpecialCatalog(c, layers)
	return n, e
}
func (s *State) rebindSpecialCatalog(c *TopologyCatalog, layers *special.LayerState) (*State, []ChunkID, error) {
	if s == nil || c == nil || c.specialBaseKey != s.TopologyCatalogKey() || !s.catalog.SpecialCompatible(c) || layers == nil || layers.Info().DefinitionKey != c.special.Info().Key {
		return nil, nil, fault(IdentityMismatch, "special-rebind", "实际目录前驱/运行根不符")
	}
	n := s.Clone()
	n.catalog = c
	n.special = c.special
	n.layerState = layers
	n.resourceKey = c.info.ResourceKey
	var touched []ChunkID
	// swap-last只改存活slot小头，保已有物理槽序、SlotID和所有几何/receiver/PN正文。
	for _, id := range s.layout.ColdChunkOrder() {
		old := pageGet(s.chunks, uint32(id))
		if old == nil {
			continue
		}
		var copyChunk *chunkState
		for i, slot := range old.slots {
			if !slot.plan.special {
				continue
			}
			for _, sp := range c.specialPlans[id] {
				if sp.specialHandle == slot.plan.specialHandle && sp.cell == slot.plan.cell && sp.specialPath == slot.plan.specialPath && sp.footprintWidth == slot.plan.footprintWidth && sp.footprintHeight == slot.plan.footprintHeight && (sp.runtimeIndex != slot.plan.runtimeIndex || sp.rawOrdinal != slot.plan.rawOrdinal) {
					if copyChunk == nil {
						v := *old
						v.slots = append([]slotState(nil), old.slots...)
						copyChunk = &v
					}
					copyChunk.slots[i].plan.runtimeIndex = sp.runtimeIndex
					copyChunk.slots[i].plan.rawOrdinal = sp.rawOrdinal
					break
				}
			}
		}
		if copyChunk != nil {
			n.chunks = pageSet(n.chunks, uint32(id), copyChunk, chunkBytes)
			n.topologySelection = pageSet(n.topologySelection, uint32(id), slotSelectionKey(copyChunk.slots), keyBytes)
			touched = append(touched, id)
		}
	}
	n.refreshTopologyCost()
	n.sealTopologySelection()
	n.seal()
	return n, touched, nil
}
