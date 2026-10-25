package mdx

import "fmt"

const TerrainSourceCompilerABI uint32 = 1

type TerrainSourceKey [32]byte
type TerrainSourceLimits struct{ MaxSourceBytes, MaxRetainedBytes uint64 }
type TerrainSourceOptions struct {
	Format ClassicFormat
	Limits TerrainSourceLimits
}
type TerrainSourceInfo struct {
	Key, SourceSHA                                       TerrainSourceKey
	CompilerABI                                          uint32
	Format                                               ClassicFormat
	SourceVersion                                        uint32
	GeosetCount, MaterialCount, LayerCount, TextureCount uint32
	SourceBytes, RetainedBytes                           uint64
}
type TerrainNormalFault struct {
	GeosetID, Vertex   uint32
	Missing, NonFinite bool
}

func (e *TerrainNormalFault) Error() string {
	return fmt.Sprintf("GEOS%d原NRMS不可用：vertex=%d missing=%t nonFinite=%t", e.GeosetID, e.Vertex, e.Missing, e.NonFinite)
}

type TerrainSourceError struct {
	Section string
	Ordinal uint32
	Cause   error
}

func (e *TerrainSourceError) Error() string {
	return fmt.Sprintf("专用地形模型%s[%d]：%v", e.Section, e.Ordinal, e.Cause)
}
func (e *TerrainSourceError) Unwrap() error { return e.Cause }

type TerrainSourceDefinition struct{ source TerrainSource }
type TerrainTextureRequirement struct {
	TextureID    uint32
	Source       Texture
	ReferencedBy []TerrainLayerID
}
type TerrainLayerID struct{ GeosetID, MaterialID, LayerID uint32 }
type TerrainPrimitive struct {
	Ordinal, Type, Count uint32
	Indices              []uint16
}
type TerrainLayer struct {
	Ordinal                           uint32
	TextureID                         int32
	CoordID, FilterMode, ShadingFlags uint32
	TextureAnimationID                int32
	Alpha                             float32
}
type TerrainMaterial struct {
	Ordinal       uint32
	PriorityPlane int32
	Flags         uint32
	Layers        []TerrainLayer
}
type TerrainGeoset struct {
	ID, MaterialID   uint32
	Position, Normal [][3]float32
	UVSets           [][][2]float32
	Primitives       []TerrainPrimitive
}
type TerrainSource struct {
	Info      TerrainSourceInfo
	Textures  []Texture
	Materials []TerrainMaterial
	Geosets   []TerrainGeoset
}

func (d *TerrainSourceDefinition) Info() TerrainSourceInfo {
	if d == nil {
		return TerrainSourceInfo{}
	}
	return d.source.Info
}
func (d *TerrainSourceDefinition) Export() TerrainSource {
	if d == nil {
		return TerrainSource{}
	}
	s := d.source
	s.Textures = append([]Texture(nil), s.Textures...)
	s.Materials = append([]TerrainMaterial(nil), s.Materials...)
	for i := range s.Materials {
		s.Materials[i].Layers = append([]TerrainLayer(nil), s.Materials[i].Layers...)
	}
	s.Geosets = append([]TerrainGeoset(nil), s.Geosets...)
	for i := range s.Geosets {
		g := &s.Geosets[i]
		g.Position = append([][3]float32(nil), g.Position...)
		g.Normal = append([][3]float32(nil), g.Normal...)
		g.UVSets = append([][][2]float32(nil), g.UVSets...)
		for j := range g.UVSets {
			g.UVSets[j] = append([][2]float32(nil), g.UVSets[j]...)
		}
		g.Primitives = append([]TerrainPrimitive(nil), g.Primitives...)
		for j := range g.Primitives {
			g.Primitives[j].Indices = append([]uint16(nil), g.Primitives[j].Indices...)
		}
	}
	return s
}
func (d *TerrainSourceDefinition) TextureRequirements() []TerrainTextureRequirement {
	if d == nil {
		return nil
	}
	s := &d.source
	refs := make([][]TerrainLayerID, len(s.Textures))
	for _, g := range s.Geosets {
		for _, l := range s.Materials[g.MaterialID].Layers {
			refs[l.TextureID] = append(refs[l.TextureID], TerrainLayerID{g.ID, g.MaterialID, l.Ordinal})
		}
	}
	var out []TerrainTextureRequirement
	for i, r := range refs {
		if len(r) > 0 {
			out = append(out, TerrainTextureRequirement{uint32(i), s.Textures[i], r})
		}
	}
	return out
}

// VisitLayerTextures只借不可变层标识，不导出或复制GEOS/UV/索引正文。
func (d *TerrainSourceDefinition) VisitLayerTextures(yield func(TerrainLayerID, uint32) error) error {
	if d == nil || yield == nil {
		return fmt.Errorf("地形层纹理遍历输入无效")
	}
	for _, g := range d.source.Geosets {
		for _, l := range d.source.Materials[g.MaterialID].Layers {
			if e := yield(TerrainLayerID{g.ID, g.MaterialID, l.Ordinal}, uint32(l.TextureID)); e != nil {
				return e
			}
		}
	}
	return nil
}
