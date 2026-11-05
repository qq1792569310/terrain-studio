package mdx

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

func compileClassicModel(m *Model, source [32]byte, sourceBytes uint64, options ClassicCompileOptions, materialDomain ...ClassicMaterialDomain) (*ClassicDefinition, error) {
	return compileClassicModelSource(m, source, sourceBytes, options, false, materialDomain...)
}

func compileClassicModelSource(m *Model, source [32]byte, sourceBytes uint64, options ClassicCompileOptions, gameSource bool, materialDomain ...ClassicMaterialDomain) (*ClassicDefinition, error) {
	domain, err := classicMaterialDomain(materialDomain)
	if err != nil {
		return nil, err
	}
	return compileClassicModelStrategy(m, source, sourceBytes, options, gameSource, domain, ClassicScalarLegacy)
}

func compileClassicModelStrategy(m *Model, source [32]byte, sourceBytes uint64, options ClassicCompileOptions, gameSource bool, domain ClassicMaterialDomain, scalar ClassicScalarDomain) (*ClassicDefinition, error) {
	return compileClassicModelNodeStrategy(m, source, sourceBytes, options, gameSource, domain, scalar, ClassicNodeLegacy)
}

func compileClassicModelNodeStrategy(m *Model, source [32]byte, sourceBytes uint64, options ClassicCompileOptions, gameSource bool, domain ClassicMaterialDomain, scalar ClassicScalarDomain, node ClassicNodeDomain) (*ClassicDefinition, error) {
	return compileClassicModelPrepared(m, source, sourceBytes, options, gameSource, domain, scalar, node, nil)
}

func compileClassicModelPrepared(m *Model, source [32]byte, sourceBytes uint64, options ClassicCompileOptions, gameSource bool, domain ClassicMaterialDomain, scalar ClassicScalarDomain, node ClassicNodeDomain, shared *gameModelCompileShared) (*ClassicDefinition, error) {
	if m == nil {
		return nil, fmt.Errorf("经典模型为空")
	}
	if gameSource {
		if err := m.gameSourceVersionError(options.Format); err != nil {
			return nil, err
		}
	} else if m.Version != 800 {
		return nil, fmt.Errorf("经典主网格不支持版本%d", m.Version)
	}
	if m.nodeParseError != nil {
		return nil, m.nodeParseError
	}
	if m.skinError != nil {
		return nil, m.skinError
	}
	if m.textureAnimationError != nil {
		return nil, m.textureAnimationError
	}
	var handle bool
	var err error
	if shared != nil {
		handle = shared.handle
	} else {
		handle, err = NativeAnimationHandleRetained(m)
		if err != nil {
			return nil, err
		}
	}
	d := &ClassicDefinition{}
	d.info = ClassicDefinitionInfo{Key: classicNodeKey(classicScalarKey(source, options, domain, scalar), node), SharedKey: classicKey(source, options), SourceSHA: source, CompilerABI: ClassicCompilerABI,
		Format: options.Format, Target: options.Target, MaterialDomain: domain, ScalarDomain: scalar, NodeDomain: node, SourceNormalsRepaired: m.classicNormalError != nil, SourcePivotsRepaired: m.sourcePivotsRepaired, SourceVersion: m.SourceVersion, DefaultSequence: -1, HasAnimationHandle: handle,
		SequenceCount: uint32(len(m.Sequences)), CompiledSequenceCount: uint32(len(m.Sequences) & 255), GlobalSequenceCount: uint32(len(m.GlobalSequences)), CompiledGlobalSequenceCount: uint32(len(m.GlobalSequences) & 255)}
	d.info.Dependencies = ClassicDependencies{PRE2: m.HasParticleEmitters2(), PREM: len(m.ParticleEmitters) > 0, RIBB: len(m.RibbonEmitters) > 0,
		Attachments: len(m.Attachments) > 0, LocalLights: m.HasSceneLights(), Events: m.HasEventObjects(), Sounds: len(m.SoundEmitters) > 0 || len(m.Sounds) > 0}
	if shared != nil {
		d.globals, d.sequences = shared.globals, shared.sequences
		d.info.DefaultSequence = shared.defaultSequence
	} else {
		d.globals = append([]uint32(nil), m.GlobalSequences[:int(d.info.CompiledGlobalSequenceCount)]...)
		for i, seq := range m.Sequences {
			s := ClassicSequenceInfo{Index: uint32(i), Name: seq.Name, Start: int32(seq.Start), End: int32(seq.End), Flags: seq.Flags, Rarity: seq.Rarity, Compiled: uint32(i) < d.info.CompiledSequenceCount}
			if s.End < s.Start {
				return nil, fmt.Errorf("SEQS %d区间倒置", i)
			}
			if seq.Extent != nil {
				s.HasExtent, s.Extent = true, *seq.Extent
			}
			d.sequences = append(d.sequences, s)
			if s.Compiled && d.info.DefaultSequence < 0 {
				d.info.DefaultSequence = int32(i)
			}
		}
		for _, s := range d.sequences {
			if s.Compiled && strings.EqualFold(strings.TrimSpace(s.Name), "Stand") {
				d.info.DefaultSequence = int32(s.Index)
				break
			}
		}
	}
	compile := func(t *Track, dims int, integer bool) (*classicTrack, error) {
		return compileClassicTrack(t, m.Sequences[:int(d.info.CompiledSequenceCount)], d.globals, dims, integer)
	}
	compileTRS := func(t, r, s *Track) (classicTRS, error) {
		var out classicTRS
		var e error
		if out.translation, e = compile(t, 3, false); e != nil {
			return out, e
		}
		if out.rotation, e = compile(r, 4, false); e != nil {
			return out, e
		}
		out.scaling, e = compile(s, 3, false)
		return out, e
	}
	d.nodes = make([]classicNode, len(m.Nodes))
	for i, n := range m.Nodes {
		if n.ObjectID != int32(i) || n.ParentID < -1 || int64(n.ParentID) >= int64(len(m.Nodes)) {
			return nil, fmt.Errorf("视觉节点%d身份/父引用非法", i)
		}
		if i >= len(m.Pivots) {
			return nil, fmt.Errorf("视觉节点%d缺PIVT", i)
		}
		trs, e := compileTRS(n.Translation, n.Rotation, n.Scaling)
		if e != nil {
			return nil, fmt.Errorf("节点%d：%w", i, e)
		}
		if !nativeNodeFinite(m.Pivots[i][:]...) {
			return nil, fmt.Errorf("节点%d PIVT非有限", i)
		}
		d.nodes[i] = classicNode{parent: n.ParentID, pivot: m.Pivots[i], flags: n.Flags, trs: trs}
	}
	if d.order, err = classicParentOrder(d.nodes); err != nil {
		return nil, err
	}
	sources := m.SourceNodes
	if sources == nil {
		sources = m.Nodes
	}
	for i, n := range sources {
		id := ClassicNodeIdentity{SourceOrdinal: uint32(i), FileObjectID: n.FileObjectID, Kind: n.Kind, VisualID: -1, BoneSlot: -1, ParentVisualID: n.ParentID}
		if visualNodeKind(n.Kind) {
			id.VisualID = n.ObjectID
		}
		if n.Kind == "BONE" {
			if id.VisualID < 0 || int(id.VisualID) >= len(d.nodes) {
				return nil, fmt.Errorf("BONE%d未发布视觉槽", i)
			}
			id.BoneSlot = int32(len(d.geometry.BoneSlotToVisualNode))
			d.geometry.BoneSlotToVisualNode = append(d.geometry.BoneSlotToVisualNode, uint32(id.VisualID))
		}
		d.geometry.Identities = append(d.geometry.Identities, id)
	}
	d.geometry.Textures = append([]Texture(nil), m.Textures...)
	// 原6F13CA00按层TextureID直接取TEXS句柄、不校验上界；正越界仍发布该层，负值保持拒绝。
	textureLayers := map[int32][]uint32{}
	addTexture := func(id int32, layerID uint32) error {
		if id < 0 {
			return fmt.Errorf("层%d的TextureID %d越界", layerID, id)
		}
		refs := textureLayers[id]
		if len(refs) == 0 || refs[len(refs)-1] != layerID {
			textureLayers[id] = append(refs, layerID)
		}
		return nil
	}
	for mi, mat := range m.Materials {
		out := ClassicMaterial{ID: uint32(mi), PriorityPlane: mat.PriorityPlane, RenderMode: mat.RenderMode}
		for li, l := range mat.Layers {
			id := uint32(len(d.layers))
			tracks := classicLayerTracks{}
			if !nativeNodeFinite(l.Alpha) {
				return nil, fmt.Errorf("层%d静态alpha非有限", id)
			}
			if tracks.alpha, err = compile(l.AlphaTrack, 1, false); err != nil {
				return nil, fmt.Errorf("层%d KMTA：%w", id, err)
			}
			if tracks.texture, err = compile(l.TextureTrack, 1, true); err != nil {
				return nil, fmt.Errorf("层%d KMTF：%w", id, err)
			}
			nullUV := domain == ClassicMaterialGameD3D9 && (l.Shading&2 != 0 || l.CoordID == math.MaxUint32)
			if !nullUV && (l.TextureAnimationID < -1 || int64(l.TextureAnimationID) >= int64(len(m.TextureAnimations))) {
				return nil, fmt.Errorf("层%d TXAN %d越界", id, l.TextureAnimationID)
			}
			if err = addTexture(l.TextureID, id); err != nil {
				return nil, err
			}
			if tracks.texture != nil {
				for _, key := range tracks.texture.reachableKeys() {
					if err = addTexture(key.TextureID, id); err != nil {
						return nil, err
					}
				}
			}
			out.Layers = append(out.Layers, ClassicLayer{ID: id, MaterialID: uint32(mi), SourceLayer: uint32(li), FilterMode: l.FilterMode, Shading: l.Shading, CoordID: l.CoordID, TextureID: l.TextureID, TextureAnimationID: l.TextureAnimationID, StaticAlpha: l.Alpha})
			d.layers = append(d.layers, tracks)
		}
		d.geometry.Materials = append(d.geometry.Materials, out)
	}
	ids := make([]int32, 0, len(textureLayers))
	for id := range textureLayers {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		requirement := ClassicTextureRequirement{TextureID: uint32(id), OutsideTEXS: int64(id) >= int64(len(m.Textures)), ReferencedBy: textureLayers[id]}
		if !requirement.OutsideTEXS {
			requirement.Source = m.Textures[id]
		}
		d.textures = append(d.textures, requirement)
	}
	for i, t := range m.TextureAnimations {
		if t.err != nil {
			return nil, fmt.Errorf("TXAN%d：%w", i, t.err)
		}
		trs, e := compileTRS(t.Translation, t.Rotation, t.Scaling)
		if e != nil {
			return nil, fmt.Errorf("TXAN%d：%w", i, e)
		}
		d.txans = append(d.txans, trs)
	}
	geoa := make(map[int32]GeosetAnimation)
	for _, a := range m.GeosetAnimations {
		if _, ok := geoa[a.GeosetID]; !ok {
			geoa[a.GeosetID] = a
		}
	}
	for _, geo := range m.Geosets {
		a, present := geoa[int32(geo.ID)]
		out, state, e := compileClassicGeo(geo, m, d, compile, a, present)
		if e != nil {
			return nil, fmt.Errorf("GEOS%d：%w", geo.ID, e)
		}
		if domain == ClassicMaterialGameD3D9 {
			for _, layer := range d.geometry.Materials[out.MaterialID].Layers {
				if layer.Shading&2 != 0 || layer.CoordID == math.MaxUint32 {
					d.info.DefaultUVBytes, e = classicDefaultUVBytes(d.info.DefaultUVBytes, uint64(len(out.Vertices)/3))
					if e != nil {
						return nil, fmt.Errorf("GEOS%d：%w", geo.ID, e)
					}
					break
				}
			}
		}
		d.geometry.Geosets = append(d.geometry.Geosets, out)
		d.geos = append(d.geos, state)
	}
	if len(d.geometry.Geosets) == 0 {
		return nil, ErrNoGeometry
	}
	needed := make([]bool, len(d.nodes))
	for _, g := range d.geos {
		for _, group := range g.groups {
			for _, bone := range group {
				for visual := int32(d.geometry.BoneSlotToVisualNode[bone]); visual >= 0 && !needed[visual]; visual = d.nodes[visual].parent {
					needed[visual] = true
				}
			}
		}
	}
	order := d.order[:0]
	for _, id := range d.order {
		if needed[id] {
			order = append(order, id)
			flags := d.nodes[id].flags
			d.info.CameraDependent = d.info.CameraDependent || flags&0xf8 != 0
			d.info.Dependencies.CameraAnchored = d.info.Dependencies.CameraAnchored || flags&0x80 != 0
			d.info.Dependencies.Billboard = d.info.Dependencies.Billboard || flags&0x78 != 0
			d.info.Dependencies.DontInherit = d.info.Dependencies.DontInherit || flags&7 != 0
		}
	}
	d.order = order
	if m.RootExtent != nil {
		d.geometry.HasRootExtent, d.geometry.RootExtent = true, *m.RootExtent
	}
	d.info.GeosetCount = uint32(len(d.geos))
	d.info.MaterialCount = uint32(len(d.geometry.Materials))
	d.info.LayerCount = uint32(len(d.layers))
	d.info.SourceNodeCount = uint32(len(sources))
	d.info.VisualNodeCount = uint32(len(d.nodes))
	d.info.BoneCount = uint32(len(d.geometry.BoneSlotToVisualNode))
	d.buildSamplePlan()
	if shared != nil {
		d.nodePose = shared.nodePose
	} else if gameSource {
		d.nodePose, err = compileGameNodePoseDefinition(m, source, options, d.sequences, d.globals, d.nodes, handle)
	} else {
		d.nodePose, err = compileNodePoseDefinition(m, source, options, d.sequences, d.globals, d.nodes, handle)
	}
	if err != nil {
		return nil, err
	}
	d.info.RetainedBytes = classicRetainedBytes(d, sourceBytes)
	return d, nil
}

func classicParentOrder(nodes []classicNode) ([]int, error) {
	state := make([]byte, len(nodes))
	order := make([]int, 0, len(nodes))
	for start := range nodes {
		chain := []int{}
		for i := start; i >= 0 && state[i] != 2; i = int(nodes[i].parent) {
			if state[i] == 1 {
				return nil, fmt.Errorf("节点%d父链成环", i)
			}
			state[i] = 1
			chain = append(chain, i)
		}
		for k := len(chain) - 1; k >= 0; k-- {
			state[chain[k]] = 2
			order = append(order, chain[k])
		}
	}
	return order, nil
}

func compileClassicGeo(g Geoset, m *Model, d *ClassicDefinition, compile func(*Track, int, bool) (*classicTrack, error), a GeosetAnimation, hasAppearance bool) (ClassicGeoset, classicGeo, error) {
	out := ClassicGeoset{ID: uint32(g.ID), MaterialID: g.MaterialID, Vertices: append([]float32(nil), g.Vertices...), Normals: append([]float32(nil), g.Normals...), GNDX: append([]byte(nil), g.VertexGroups...)}
	state := classicGeo{staticAlpha: 1, staticColor: [3]float32{1, 1, 1}}
	if hasAppearance && (!classicFinite(a.Alpha) || !classicFinite(a.Color[:]...)) {
		return out, state, fmt.Errorf("GEOA静态来源非有限")
	}
	if g.VertexCount < 0 || len(g.Vertices) != g.VertexCount*3 || len(g.Normals) != len(g.Vertices) {
		return out, state, fmt.Errorf("顶点/法线数量不符")
	}
	if uint64(g.MaterialID) >= uint64(len(m.Materials)) {
		return out, state, fmt.Errorf("材质索引越界")
	}
	if !nativeNodeFinite(g.Vertices...) || !nativeNodeFinite(g.Normals...) {
		return out, state, fmt.Errorf("顶点/法线非有限")
	}
	uvs := g.UVSets
	if len(uvs) == 0 && len(g.UVs) > 0 {
		uvs = [][]float32{g.UVs}
	}
	for _, uv := range uvs {
		if len(uv) != g.VertexCount*2 || !nativeNodeFinite(uv...) {
			return out, state, fmt.Errorf("UV数量/finite无效")
		}
		out.UVSets = append(out.UVSets, append([]float32(nil), uv...))
	}
	for _, l := range m.Materials[g.MaterialID].Layers {
		nullUV := d.info.MaterialDomain == ClassicMaterialGameD3D9 && (l.Shading&2 != 0 || l.CoordID == math.MaxUint32)
		if !nullUV && l.Shading&2 == 0 && uint64(l.CoordID) >= uint64(len(out.UVSets)) {
			return out, state, fmt.Errorf("UV集%d越界", l.CoordID)
		}
	}
	if g.PrimitivePlan != nil {
		out.Draws = append([]PrimitiveDraw(nil), g.PrimitivePlan.Draws...)
	} else {
		out.Draws = []PrimitiveDraw{{Type: 4, Topology: PrimitiveTriangles, Indices: g.Indices, PrimitiveCount: uint32(len(g.Indices) / 3), SourceGroups: []int{0}}}
	}
	for i := range out.Draws {
		draw := &out.Draws[i]
		draw.Indices = append([]uint16(nil), draw.Indices...)
		draw.SourceGroups = append([]int(nil), draw.SourceGroups...)
		for _, v := range draw.Indices {
			if int(v) >= g.VertexCount {
				return out, state, fmt.Errorf("图元顶点%d越界", v)
			}
		}
	}
	if d.info.MaterialDomain == ClassicMaterialGameD3D9 {
		if g.gameSortCenter.present {
			out.HasSortCenter, out.SortCenter = true, g.gameSortCenter.center
		}
	} else if g.SortCenter != nil {
		out.HasSortCenter, out.SortCenter = true, *g.SortCenter
	}
	for _, group := range g.MatrixGroups {
		out.MTGC = append(out.MTGC, uint32(len(group)))
		out.MATS = append(out.MATS, group...)
	}
	out.SkinMode = ClassicNoAnimationTree
	// V3的Game无骨几何直接用实例WORLD；HANIM继续服务材质和FX，不把HELP或MATS猜成Bone。
	if d.info.HasAnimationHandle && (len(d.geometry.BoneSlotToVisualNode) != 0 || d.info.NodeDomain != ClassicNodeGameArithmetic) {
		if len(d.geometry.BoneSlotToVisualNode) == 0 {
			return out, state, fmt.Errorf("%w：无BONE且有材质/纹理等HANIM，471DB0特殊构造资格未闭", ErrClassicUnsupported)
		}
		if len(g.MatrixGroups) == 0 {
			return out, state, fmt.Errorf("动画树的MTGC为空")
		}
		out.SkinMode = ClassicRigidWorld
		if len(g.MatrixGroups) > 1 {
			out.SkinMode = ClassicVertexGroups
			if len(out.GNDX) != g.VertexCount {
				return out, state, fmt.Errorf("多组GNDX数量不符")
			}
		}
		for gi, group := range g.MatrixGroups {
			if len(group) == 0 {
				return out, state, fmt.Errorf("MTGC组%d为零成员，原核无安全兜底", gi)
			}
			for j, bone := range group {
				if uint64(bone) >= uint64(len(d.geometry.BoneSlotToVisualNode)) {
					return out, state, fmt.Errorf("组%d成员%d的Bone槽%d越界", gi, j, bone)
				}
			}
			state.groups = append(state.groups, append([]uint32(nil), group...))
		}
	}
	count := 1
	if out.SkinMode != ClassicNoAnimationTree {
		count = len(state.groups)
	}
	out.GroupBindBounds = make([]ClassicAABB, count)
	for _, draw := range out.Draws {
		for _, vi := range draw.Indices {
			group := 0
			if out.SkinMode == ClassicVertexGroups {
				group = int(out.GNDX[vi])
				if group >= count {
					return out, state, fmt.Errorf("GNDX%d超出%d组", group, count)
				}
			}
			p := [3]float32{out.Vertices[int(vi)*3], out.Vertices[int(vi)*3+1], out.Vertices[int(vi)*3+2]}
			classicBoundsAdd(&out.GroupBindBounds[group], p)
		}
	}
	if hasAppearance {
		state.staticAlpha, state.staticColor, state.colorEnabled = a.Alpha, a.Color, a.Flags&2 != 0
	}
	var err error
	if state.alpha, err = compile(a.AlphaTrack, 1, false); err != nil {
		return out, state, err
	}
	if state.color, err = compile(a.ColorTrack, 3, false); err != nil {
		return out, state, err
	}
	return out, state, nil
}

// 只计未来可能消费的完整默认输入，不在模型定义中分配或重复持有GPU正文。
func classicDefaultUVBytes(total, vertices uint64) (uint64, error) {
	if vertices > math.MaxUint64/8 || total > math.MaxUint64-vertices*8 {
		return 0, fmt.Errorf("默认UV字节数溢出")
	}
	return total + vertices*8, nil
}

func classicBoundsAdd(b *ClassicAABB, p [3]float32) {
	if !b.Valid {
		b.Min, b.Max, b.Valid = p, p, true
		return
	}
	for i := range p {
		b.Min[i] = min(b.Min[i], p[i])
		b.Max[i] = max(b.Max[i], p[i])
	}
}

func classicFinite(values ...float32) bool {
	for _, v := range values {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return false
		}
	}
	return true
}
