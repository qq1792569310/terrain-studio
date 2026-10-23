package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
)

// terrainReserve在调用共享reader之前以原字节/词法token的保守逻辑上界预留。
// 每token最多一个语法节点或固定记录，1024B涵盖本桥最大固定记录及目录；不冒总heap。
func terrainReserve(data []byte, format ClassicFormat, limit uint64) error {
	var n uint64
	if format == ClassicTextMDL {
		quoted, word := false, false
		for i := 0; i < len(data); i++ {
			b := data[i]
			if quoted {
				// 与既有MDL lexer一致：反斜杠是普通路径字符，首个双引号结束字符串。
				if b == '"' {
					quoted = false
				}
				continue
			}
			if b == '"' {
				n++
				quoted = true
				word = false
				continue
			}
			if b == ' ' || b == '\t' || b == '\r' || b == '\n' {
				word = false
				continue
			}
			if b == '{' || b == '}' || b == ',' || b == ':' {
				n++
				word = false
			} else if !word {
				n++
				word = true
			}
		}
		if n > (^uint64(0)-uint64(len(data))-4096)/1024 {
			return fmt.Errorf("MDL预留溢出")
		}
		n = n*1024 + uint64(len(data)) + 4096
	} else {
		if uint64(len(data)) > (^uint64(0)-4096)/16 {
			return fmt.Errorf("MDX预留溢出")
		}
		n = uint64(len(data))*16 + 4096
	}
	if n > limit {
		return fmt.Errorf("专用源编译预留%d超过剩余预算%d", n, limit)
	}
	return nil
}

func CompileTerrainSource(data []byte, o TerrainSourceOptions) (*TerrainSourceDefinition, error) {
	fail := func(section string, err error) (*TerrainSourceDefinition, error) {
		return nil, &TerrainSourceError{Section: section, Cause: err}
	}
	if o.Format != ClassicBinaryMDX && o.Format != ClassicTextMDL {
		return fail("format", fmt.Errorf("格式未指定"))
	}
	if o.Limits.MaxSourceBytes == 0 || o.Limits.MaxRetainedBytes == 0 || uint64(len(data)) > o.Limits.MaxSourceBytes {
		return fail("budget", fmt.Errorf("源正文超过预算"))
	}
	if err := terrainReserve(data, o.Format, o.Limits.MaxRetainedBytes); err != nil {
		return fail("budget", err)
	}
	sha := sha256.Sum256(data)
	body := data
	var sourceVersion uint32
	if o.Format == ClassicTextMDL {
		var err error
		body, sourceVersion, err = compileTerrainMDL(data)
		if err != nil {
			return fail("MDL", err)
		}
	}
	if len(body) < 4 || string(body[:4]) != "MDLX" {
		return fail("header", fmt.Errorf("魔数不是MDLX"))
	}
	m := &Model{terrainSource: true}
	off := 4
	for off < len(body) {
		if len(body)-off < 8 {
			return fail("chunk", fmt.Errorf("chunk头不完整"))
		}
		tag := string(body[off : off+4])
		size := uint64(binary.LittleEndian.Uint32(body[off+4:]))
		off += 8
		if size > uint64(len(body)-off) {
			return fail(tag, fmt.Errorf("长度越界"))
		}
		b := body[off : off+int(size)]
		var err error
		switch tag {
		case "VERS":
			if len(b) != 4 {
				return fail(tag, fmt.Errorf("版本长度错误"))
			}
			m.Version = binary.LittleEndian.Uint32(b)
		case "TEXS":
			err = parseTextures(m, b)
		case "MTLS":
			err = parseTerrainMaterials(m, b)
		case "GEOS":
			err = parseGeosets(m, b)
		}
		if err != nil {
			return fail(tag, err)
		}
		off += int(size)
	}
	if m.Version != 800 {
		return fail("VERS", fmt.Errorf("专用源仅支持经典结构800，得到%d", m.Version))
	}
	if o.Format == ClassicBinaryMDX {
		sourceVersion = m.Version
	}
	s := TerrainSource{Info: TerrainSourceInfo{SourceSHA: sha, CompilerABI: TerrainSourceCompilerABI, Format: o.Format, SourceVersion: sourceVersion, SourceBytes: uint64(len(data))}, Textures: append([]Texture(nil), m.Textures...)}
	for i, v := range m.Materials {
		t := TerrainMaterial{Ordinal: uint32(i), PriorityPlane: v.PriorityPlane, Flags: v.RenderMode}
		for j, l := range v.Layers {
			t.Layers = append(t.Layers, TerrainLayer{uint32(j), l.TextureID, l.CoordID, l.FilterMode, l.Shading, l.TextureAnimationID, l.Alpha})
		}
		s.Materials = append(s.Materials, t)
		s.Info.LayerCount += uint32(len(t.Layers))
	}
	for _, g := range m.Geosets {
		id := uint32(g.ID)
		if len(g.Normals) != len(g.Vertices) {
			return fail("NRMS", &TerrainNormalFault{GeosetID: id, Missing: true})
		}
		t := TerrainGeoset{ID: id, MaterialID: g.MaterialID}
		for p := 0; p < len(g.Vertices); p += 3 {
			v := [3]float32{g.Vertices[p], g.Vertices[p+1], g.Vertices[p+2]}
			for _, x := range v {
				if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
					return fail("VRTX", fmt.Errorf("GEOS%d vertex%d非有限", id, p/3))
				}
			}
			n := [3]float32{g.Normals[p], g.Normals[p+1], g.Normals[p+2]}
			for _, x := range n {
				if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
					return fail("NRMS", &TerrainNormalFault{GeosetID: id, Vertex: uint32(p / 3), NonFinite: true})
				}
			}
			t.Position = append(t.Position, v)
			t.Normal = append(t.Normal, n)
		}
		for _, uv := range g.UVSets {
			set := make([][2]float32, len(uv)/2)
			for j := range set {
				set[j] = [2]float32{uv[j*2], uv[j*2+1]}
				for _, x := range set[j] {
					if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
						return fail("UVBS", fmt.Errorf("GEOS%d UV%d非有限", id, j))
					}
				}
			}
			t.UVSets = append(t.UVSets, set)
		}
		for i, p := range g.PrimitiveGroups {
			t.Primitives = append(t.Primitives, TerrainPrimitive{uint32(i), p.Type, uint32(len(p.Indices)), append([]uint16(nil), p.Indices...)})
		}
		if int(t.MaterialID) >= len(s.Materials) {
			return fail("material", fmt.Errorf("GEOS%d材质越界", id))
		}
		for _, l := range s.Materials[t.MaterialID].Layers {
			if l.TextureID < 0 || int(l.TextureID) >= len(s.Textures) {
				return fail("TEXS", fmt.Errorf("GEOS%d TextureID越界", id))
			}
			if uint64(l.CoordID) >= uint64(len(t.UVSets)) {
				return fail("UVBS", fmt.Errorf("GEOS%d CoordID越界", id))
			}
		}
		s.Geosets = append(s.Geosets, t)
	}
	s.Info.GeosetCount = uint32(len(s.Geosets))
	s.Info.MaterialCount = uint32(len(s.Materials))
	s.Info.TextureCount = uint32(len(s.Textures))
	s.Info.RetainedBytes = terrainSourceBytes(s)
	if s.Info.RetainedBytes > o.Limits.MaxRetainedBytes {
		return fail("budget", fmt.Errorf("专用源保留量超过预算"))
	}
	key := sha256.New()
	key.Write([]byte("R6/TerrainSource/1"))
	key.Write(sha[:])
	key.Write([]byte{byte(o.Format)})
	copy(s.Info.Key[:], key.Sum(nil))
	return &TerrainSourceDefinition{source: s}, nil
}

func parseTerrainMaterials(m *Model, b []byte) error {
	for off := 0; off < len(b); {
		if len(b)-off < 20 {
			return fmt.Errorf("MTLS头不完整")
		}
		size := int(binary.LittleEndian.Uint32(b[off:]))
		if size < 20 || size > len(b)-off {
			return fmt.Errorf("MTLS长度越界")
		}
		end := off + size
		if string(b[off+12:off+16]) != "LAYS" {
			return fmt.Errorf("MTLS缺LAYS")
		}
		count := uint64(binary.LittleEndian.Uint32(b[off+16:]))
		p := off + 20
		if count > uint64((end-p)/28) {
			return fmt.Errorf("LAYS计数越界")
		}
		v := Material{PriorityPlane: int32(binary.LittleEndian.Uint32(b[off+4:])), RenderMode: binary.LittleEndian.Uint32(b[off+8:])}
		for j := uint64(0); j < count; j++ {
			if end-p < 28 {
				return fmt.Errorf("layer头不完整")
			}
			n := int(binary.LittleEndian.Uint32(b[p:]))
			if n < 28 || n > end-p {
				return fmt.Errorf("layer长度越界")
			}
			v.Layers = append(v.Layers, Layer{FilterMode: binary.LittleEndian.Uint32(b[p+4:]), Shading: binary.LittleEndian.Uint32(b[p+8:]), TextureID: int32(binary.LittleEndian.Uint32(b[p+12:])), TextureAnimationID: int32(binary.LittleEndian.Uint32(b[p+16:])), CoordID: binary.LittleEndian.Uint32(b[p+20:]), Alpha: math.Float32frombits(binary.LittleEndian.Uint32(b[p+24:]))})
			p += n
		}
		if p != end {
			return fmt.Errorf("MTLS尾部长度不一致")
		}
		m.Materials = append(m.Materials, v)
		off = end
	}
	return nil
}
func terrainSourceBytes(s TerrainSource) uint64 {
	n := uint64(256 + len(s.Textures)*40 + len(s.Materials)*48 + len(s.Geosets)*128)
	for _, t := range s.Textures {
		n += uint64(len(t.Path))
	}
	for _, m := range s.Materials {
		n += uint64(len(m.Layers)) * 40
	}
	for _, g := range s.Geosets {
		n += uint64(len(g.Position)+len(g.Normal))*12 + uint64(len(g.UVSets))*24 + uint64(len(g.Primitives))*40
		for _, u := range g.UVSets {
			n += uint64(len(u)) * 8
		}
		for _, p := range g.Primitives {
			n += uint64(len(p.Indices)) * 2
		}
	}
	return n
}
