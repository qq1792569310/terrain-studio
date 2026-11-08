// Package mdx 只解析渲染摆放模型所需的最小 MDX 子集：
// 版本、贴图表 TEXS、材质→贴图层 MTLS、几何体 GEOS（顶点/法线/UV/索引）。
//
// 完整布局见 docs/mdx-format.md（本仓库上游）；这里遵循其"引擎强校验"的约束：
// GEOS 的 8 个子块必须按 VRTX→NRMS→PTYP→PCNT→PVTX→GNDX→MTGC→MATS 顺序出现，
// 未知顶层 chunk 按 size 跳过；保留几何体的全部 UV 集（UVAS/UVBS）。
//
// 材质、几何体显隐及经典骨骼按预览帧采样；保留 PRE2 源定义，飘带尚未实现。
package mdx

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
)

// ErrNoGeometry 表示模型本身没有网格（纯节点/粒子特效模型，如 BlightDoodad）。
var ErrNoGeometry = errors.New("mdx: 模型没有网格（纯特效）")

// ErrHidden distinguishes a valid model whose selected preview pose hides every
// mesh from missing or invalid model resources.
var ErrHidden = errors.New("mdx: 模型在预览帧中隐藏")

type sourceReaderMode uint8

const (
	binarySourceReader sourceReaderMode = iota
	canonicalTextSourceReader
)

// Texture 是 TEXS 里的一条贴图引用。
type Texture struct {
	Path          string
	ReplaceableID uint32
	Flags         uint32 // bit0 WrapWidth、bit1 WrapHeight；置位轴 repeat，其余轴 clamp-to-edge。
}

// Layer 是材质里的一个层（渲染时决定混合方式）。
type Layer struct {
	FilterMode         uint32
	Shading            uint32 // bit0 Unshaded、0x10 TwoSided、0x20 Unfogged、0x40 NoDepthTest…
	TextureID          int32  // 索引 TEXS；-1 = 无
	TextureAnimationID int32  // 索引 TXAN；-1 = 无。
	CoordID            uint32 // UV 集索引，按材质层选择对应 UVBS。
	Alpha              float32
	AlphaTrack         *Track
	TextureTrack       *Track
}

// Material 是一个材质（含全部层）。
type Material struct {
	PriorityPlane int32
	RenderMode    uint32 // 位标志：0x1 ConstantColor、0x2 TwoSided、0x10 SortPrimsFarZ…
	Layers        []Layer
}

// Geoset保留源图元组及原发布计划，Indices仅供已有三角表面算法消费。
type Geoset struct {
	ID              int         // 原始 GEOS 索引；空几何体被省略时仍保持 GEOA 的索引对应。
	Vertices        []float32   // 3/顶点
	Normals         []float32   // 3/顶点
	UVs             []float32   // 第一套 UV，与 UVSets[0] 共享数据，兼容既有合成几何。
	UVSets          [][]float32 // 每套均为 2/顶点，材质层通过 CoordID 选择。
	Indices         []uint16    // 三角形列表
	PrimitiveGroups []PrimitiveGroup
	PrimitivePlan   *GeosetPrimitivePlan
	Topology        *PrimitiveTopology // 单个已展开绘制；nil为兼容既有合成三角几何。
	MaterialID      uint32
	VertexCount     int
	VertexGroups    []byte     // GNDX; 255 / out-of-range means unbound.
	MatrixGroups    [][]uint32 // MTGC splits MATS into equal-weight node groups.
	// SortCenter保留旧域的有限作者中心；零中心有意义，nil表示旧中心不可用。
	SortCenter *[3]float32
	// Game中心只由六个有限源分量生产，不借公开指针授予内部IEEE资格。
	gameSortCenter struct {
		center  [3]float32
		present bool
	}
}

// Model 是解析结果。
type ModelExtent struct {
	Radius  float32    `json:"radius"`
	Minimum [3]float32 `json:"minimum"`
	Maximum [3]float32 `json:"maximum"`
}

type Model struct {
	terrainSource         bool // 专用静态读取在Classic发布和法线修复之前分域。
	sourceVersionSeen     bool // 当前二进制读取确曾消费合法VERS，不以数值0代替缺失。
	lightBeforeVersion    bool // 首个VERS之前的非空LITE不在新增Game准入内。
	Version               uint32
	SourceVersion         uint32       // 二进制源声明；文本规范编码保留内部Version和真实SourceVersion的区别。
	RootExtent            *ModelExtent // MODL作者包围盒，不以GEOS/变形顶点替代。
	Textures              []Texture
	Geosets               []Geoset
	Materials             []Material
	Warnings              []string // Recoverable source defects repaired for preview.
	Sequences             []Sequence
	GlobalSequences       []uint32
	GeosetAnimations      []GeosetAnimation
	TextureAnimations     []TextureAnimation
	ParticleEmitters2     []ParticleEmitter2
	ParticleEmitters      []ParticleEmitter
	RibbonEmitters        []RibbonEmitter
	Attachments           []Attachment
	Lights                []Light
	SoundEmitters         []SoundEmitter
	Sounds                []SoundDescriptor
	Events                []EventObject
	Cameras               []ModelCameraMetadata
	Nodes                 []Node // 原视觉注册表，flags1保CLID；SNEM源节点不伪造视觉槽。
	SourceNodes           []Node // 源遇见顺序及FileObjectID保留，PIVT原数组不重排。
	preserveObjectIDs     bool
	sourceReaderMode      sourceReaderMode
	Pivots                [][3]float32
	geosetCount           int
	uvBytes               int   // 已解码 UV 数据的预览预算，不重复计算 UVs 的共享引用。
	skinError             error // An unusable optional transform retains visible bind geometry.
	textureAnimationError error // Unrecoverable TXAN record boundaries invalidate table indices.
	textureAnimationKeys  int
	nodeParseError        error // Structural node errors also prevent a reliable particle node table.
	particleError         error // PRE2-only defects must not disable otherwise valid mesh skinning.
	particleKeys          int
	particleDeclared      bool  // A nonempty PRE2 chunk, including an invalid first record.
	sequenceRarityError   error // Invalid weights reject effect playback, while mesh/light sequence timing survives.
	legacyEffectDeclared  map[string]bool
	legacyEffectErrors    map[string]error
	legacyEffectKeys      int
	lightDeclared         bool
	lightError            error
	nativeTracksBound     bool
	classicNormalError    error // 源法线缺失/非有限时已按三角形修复；经典定义照画并以Info标明修复，不冒原法线。
	sourcePivotsRepaired  bool  // 仅Game原生二进制的静态GEOS在冷边界修复非有限轴心。

	// 按源顺序记录损坏/不能解析的PREM/RIBB以及未实现CORN，各tag一次。
	// 完整解析且父链可用的经典功能不再误列为不支持；空chunk不代表发射器。
	UnsupportedEffectChunks []string
}

// TexturePath 返回某个材质使用的贴图路径；没有则返回空串。
func (m *Model) TexturePath(materialID uint32) string {
	if int(materialID) >= len(m.Materials) {
		return ""
	}
	for _, layer := range m.Materials[materialID].Layers {
		if layer.TextureID < 0 || int(layer.TextureID) >= len(m.Textures) {
			continue
		}
		if path := m.Textures[layer.TextureID].Path; path != "" {
			return path
		}
	}
	return "" // 可替换 ID 需要物编/默认表解析，本包不处理
}

// Parse 解析 MDX 字节。
func Parse(data []byte) (*Model, error) {
	model, err := parseModel(data)
	if err != nil {
		return nil, err
	}
	if len(model.Geosets) == 0 {
		return nil, ErrNoGeometry
	}
	return model, nil
}

// ParseSource reads a source model once without requiring a particular drawable
// component. Callers must separately validate geometry or BuildParticleRig;
// a successful read of an empty or HELP-only model does not make it an effect.
// Optional PRE2 defects remain on the model and do not discard valid GEOS.
func ParseSource(data []byte) (*Model, error) {
	return parseModel(data)
}

// Shared structural reader. Public entry points independently require drawable
// geometry or particle records rather than treating arbitrary nodes as effects.
func parseModel(data []byte) (*Model, error) {
	return parseModelWithObjectIDs(data, false)
}

// ParseSourceWithObjectIDs只供原文本规范编码桥；不能对普通binary资源取消81D900重编号。
func ParseSourceWithObjectIDs(data []byte) (*Model, error) {
	return parseModelWithObjectIDs(data, true)
}

func parseModelWithObjectIDs(data []byte, preserveObjectIDs bool) (*Model, error) {
	return parseModelWithWire(data, preserveObjectIDs, false)
}

func parseModelWithWire(data []byte, preserveObjectIDs, nativeKRTX8 bool) (*Model, error) {
	if len(data) < 12 || string(data[:4]) != "MDLX" {
		return nil, fmt.Errorf("mdx: 魔数不是 MDLX")
	}
	model := &Model{preserveObjectIDs: preserveObjectIDs}
	if preserveObjectIDs {
		model.sourceReaderMode = canonicalTextSourceReader
	}
	off := 4
	for off+8 <= len(data) {
		tag := string(data[off : off+4])
		size := int(binary.LittleEndian.Uint32(data[off+4:]))
		body := off + 8
		if size < 0 || size > len(data)-body {
			return nil, fmt.Errorf("mdx: chunk %s 长度 %d 越界", tag, size)
		}
		switch tag {
		case "VERS":
			if size != 4 {
				return nil, fmt.Errorf("mdx: VERS 长度 %d 非法", size)
			}
			model.Version = binary.LittleEndian.Uint32(data[body:])
			model.SourceVersion = model.Version
			model.sourceVersionSeen = true
		case "TEXS":
			if err := parseTextures(model, data[body:body+size]); err != nil {
				return nil, err
			}
		case "MODL":
			if size != 372 {
				return nil, fmt.Errorf("mdx: MODL长度%d不是原372字节", size)
			}
			extent := &ModelExtent{Radius: math.Float32frombits(binary.LittleEndian.Uint32(data[body+340:]))}
			for axis := 0; axis < 3; axis++ {
				extent.Minimum[axis] = math.Float32frombits(binary.LittleEndian.Uint32(data[body+344+axis*4:]))
				extent.Maximum[axis] = math.Float32frombits(binary.LittleEndian.Uint32(data[body+356+axis*4:]))
			}
			model.RootExtent = extent
		case "SEQS":
			if err := parseSequences(model, data[body:body+size]); err != nil {
				return nil, err
			}
		case "GLBS":
			if size%4 != 0 {
				return nil, fmt.Errorf("mdx: GLBS 长度 %d 不是 4 的整数倍", size)
			}
			for p := body; p < body+size; p += 4 {
				model.GlobalSequences = append(model.GlobalSequences, binary.LittleEndian.Uint32(data[p:]))
			}
		case "GEOA":
			if err := parseGeosetAnimations(model, data[body:body+size]); err != nil {
				return nil, err
			}
		case "TXAN":
			if model.textureAnimationError == nil {
				if err := parseTextureAnimations(model, data[body:body+size]); err != nil {
					model.textureAnimationError = err
					model.Warnings = append(model.Warnings, fmt.Sprintf("TXAN 表不可用，UV 使用单位变换：%v", err))
				}
			}
		case "MTLS":
			if err := parseMaterials(model, data[body:body+size]); err != nil {
				return nil, err
			}
		case "CAMS":
			cameras, err := ParseCameraMetadata(data[body : body+size])
			if err != nil {
				return nil, fmt.Errorf("mdx: CAMS: %w", err)
			}
			model.Cameras = append(model.Cameras, cameras...)
		case "GEOS":
			if err := parseGeosets(model, data[body:body+size]); err != nil {
				return nil, err
			}
		case "PIVT":
			// 原生Game先保结构和原分量，待完整模型确定静态资格；其它入口保持原有限值门。
			values, err := floatValues(data[body:body+size], 3, !nativeKRTX8)
			if err != nil {
				model.skinError = fmt.Errorf("mdx: PIVT: %w", err)
				model.nodeParseError = model.skinError
				break
			}
			for p := 0; p < len(values); p += 3 {
				model.Pivots = append(model.Pivots, [3]float32{values[p], values[p+1], values[p+2]})
			}
		case "SNDS":
			var err error
			model.Sounds, err = ParseSoundDescriptors(data[body : body+size])
			if err != nil {
				return nil, err
			}
		case "CORN":
			// 原1.27 dispatcher跳过未知CORN；不能占经典ObjectID或污染后继PIVT/父链。
			if size > 0 {
				seen := false
				for _, previous := range model.UnsupportedEffectChunks {
					seen = seen || previous == tag
				}
				if !seen {
					model.UnsupportedEffectChunks = append(model.UnsupportedEffectChunks, tag)
				}
				model.Warnings = append(model.Warnings, "经典1.27不分派CORN，已跳过该块，保留其他模型功能")
			}
		case "BONE", "HELP", "ATCH", "LITE", "PREM", "PRE2", "RIBB", "EVTS", "CLID", "SNEM":
			if tag == "LITE" && size > 0 {
				model.lightDeclared = true
				model.lightBeforeVersion = model.lightBeforeVersion || !model.sourceVersionSeen
			}
			if tag == "PRE2" && size > 0 {
				model.particleDeclared = true
			}
			if size > 0 && (tag == "PREM" || tag == "RIBB" || tag == "CORN") {
				seen := false
				for _, previous := range model.UnsupportedEffectChunks {
					seen = seen || previous == tag
				}
				if !seen {
					model.UnsupportedEffectChunks = append(model.UnsupportedEffectChunks, tag)
				}
			}
			first := len(model.Nodes)
			if err := parseNodes(model, tag, data[body:body+size]); err != nil {
				model.skinError = err
				model.nodeParseError = err
			} else if tag == "PRE2" && model.particleError == nil {
				if err := parseParticleEmitters2(model, data[body:body+size], first); err != nil {
					model.recordParticleError(err)
				}
			}
			if tag == "LITE" {
				if model.nodeParseError != nil {
					model.lightError = model.nodeParseError
				} else {
					lights, err := parseLights(data[body:body+size], first, model.Version)
					if err != nil {
						model.lightError = err
					} else {
						model.Lights = append(model.Lights, lights...)
					}
				}
			}
			if size > 0 && (tag == "PREM" || tag == "RIBB" || tag == "ATCH") {
				if model.legacyEffectDeclared == nil {
					model.legacyEffectDeclared = map[string]bool{}
				}
				model.legacyEffectDeclared[tag] = true
				if model.nodeParseError != nil {
					model.recordLegacyEffectError(tag, model.nodeParseError)
				} else if model.LegacyEffectError(tag) == nil {
					if err := parseLegacyEffectRecords(model, tag, data[body:body+size], first, nativeKRTX8); err != nil {
						model.recordLegacyEffectError(tag, err)
					}
				}
			}
		}
		off = body + size
	}
	if off != len(data) {
		return nil, fmt.Errorf("mdx: 文件末尾有 %d 字节残缺 chunk 头", len(data)-off)
	}
	if nativeKRTX8 {
		model.finishNativePivots()
	}
	model.publishVisualNodes()
	model.validateGlobalTrackReferences()
	model.validateTextureAnimationReferences()
	model.validateParticleReferences()
	model.validateLegacyEffectReferences()
	remaining := model.UnsupportedEffectChunks[:0]
	for _, tag := range model.UnsupportedEffectChunks {
		if (tag == "PREM" || tag == "RIBB") && model.LegacyEffectError(tag) == nil {
			if _, err := model.BuildLegacyEffectRig(tag); err == nil {
				continue
			}
		}
		remaining = append(remaining, tag)
	}
	model.UnsupportedEffectChunks = remaining
	model.bindNativeTrackWindows()
	return model, nil
}

// 文本沿原规范桥；二进制只扩已明确声明且不依赖未知初值的经典正文。
func (m *Model) gameSourceVersionError(format ClassicFormat) error {
	if format == ClassicBinaryMDX {
		if !m.sourceVersionSeen {
			return fmt.Errorf("mdx: Game二进制源缺少显式VERS")
		}
		if m.lightBeforeVersion {
			return fmt.Errorf("mdx: Game二进制源首VERS前存在非空LITE")
		}
	}
	return nil
}

const (
	fixedVisualPathSize = 260
	texturePathOffset   = 4
	textureFlagsOffset  = texturePathOffset + fixedVisualPathSize
	textureRecordSize   = textureFlagsOffset + 4
)

// parseTextures 解析 TEXS：chunk 长度即数据，逐条 268 字节（无计数前缀）。
//
// 记录布局见 docs/mdx-format.md §3.3：偏移 0 是可替换 ID，路径从偏移 4 开始。
func parseTextures(model *Model, body []byte) error {
	if len(body)%textureRecordSize != 0 {
		return fmt.Errorf("mdx: TEXS 长度 %d 不是 %d 的整数倍", len(body), textureRecordSize)
	}
	for off := 0; off < len(body); off += textureRecordSize {
		record := body[off : off+textureRecordSize]
		model.Textures = append(model.Textures, Texture{
			ReplaceableID: binary.LittleEndian.Uint32(record[:4]),
			Path:          strings.TrimSpace(cString(record[texturePathOffset:textureFlagsOffset])),
			Flags:         binary.LittleEndian.Uint32(record[textureFlagsOffset:]),
		})
	}
	return nil
}

// parseMaterials 解析 MTLS 的材质与层。
func parseMaterials(model *Model, body []byte) error {
	// MTLS 无计数前缀：chunk 长度内是连续的材质块。
	off := 0
	for i := 0; off < len(body); i++ {
		if len(body)-off < 12 {
			return fmt.Errorf("mdx: MTLS 第 %d 个材质头不完整", i)
		}
		matSize := int(binary.LittleEndian.Uint32(body[off:]))
		matEnd := off + matSize
		if matSize < 12 || matSize > len(body)-off {
			return fmt.Errorf("mdx: MTLS 第 %d 个材质长度 %d 越界", i, matSize)
		}
		material := Material{
			PriorityPlane: int32(binary.LittleEndian.Uint32(body[off+4:])),
			RenderMode:    binary.LittleEndian.Uint32(body[off+8:]),
		}
		// 原1.27材质布局不由VERS数字切换；真实现代额外字段按结构诊断。
		layOff := off + 12
		if layOff+8 > matEnd || string(body[layOff:layOff+4]) != "LAYS" {
			return fmt.Errorf("mdx: MTLS 第 %d 个材质的 LAYS 头缺失或不完整", i)
		}
		{
			layerCount := uint64(binary.LittleEndian.Uint32(body[layOff+4:]))
			layOff += 8
			if layerCount > uint64((matEnd-layOff)/28) {
				return fmt.Errorf("mdx: MTLS 第 %d 个材质的层数量 %d 越界", i, layerCount)
			}
			for layer := uint64(0); layer < layerCount; layer++ {
				if matEnd-layOff < 28 {
					return fmt.Errorf("mdx: MTLS 第 %d 个材质第 %d 层不完整", i, layer)
				}
				layerSize := int(binary.LittleEndian.Uint32(body[layOff:]))
				layerEnd := layOff + layerSize
				if layerSize < 28 || layerSize > matEnd-layOff {
					return fmt.Errorf("mdx: MTLS 第 %d 个材质第 %d 层长度 %d 越界", i, layer, layerSize)
				}
				alpha := math.Float32frombits(binary.LittleEndian.Uint32(body[layOff+24:]))
				if math.IsNaN(float64(alpha)) || math.IsInf(float64(alpha), 0) {
					return fmt.Errorf("mdx: MTLS 第 %d 个材质第 %d 层 alpha 非有限数", i, layer)
				}
				// 层字段：size(4) filterMode(4) shading(4) textureId(4)
				//          tvertexAnimId(4) coordId(4) alpha(4)…
				entry := Layer{
					FilterMode:         binary.LittleEndian.Uint32(body[layOff+4:]),
					Shading:            binary.LittleEndian.Uint32(body[layOff+8:]),
					TextureID:          int32(binary.LittleEndian.Uint32(body[layOff+12:])),
					TextureAnimationID: int32(binary.LittleEndian.Uint32(body[layOff+16:])),
					CoordID:            binary.LittleEndian.Uint32(body[layOff+20:]),
					Alpha:              alpha,
				}
				tracks, err := parseTracks(body[layOff+28:layerEnd], map[string]int{"KMTA": 1, "KMTF": 1})
				if err != nil {
					return fmt.Errorf("mdx: MTLS 第 %d 个材质第 %d 层: %w", i, layer, err)
				}
				entry.AlphaTrack, entry.TextureTrack = tracks["KMTA"], tracks["KMTF"]
				material.Layers = append(material.Layers, entry)
				layOff = layerEnd
			}
		}
		model.Materials = append(model.Materials, material)
		off = matEnd
	}
	return nil
}

func parseGeosets(model *Model, body []byte) error {
	// GEOS 无计数前缀：chunk 长度内是连续的几何体块。
	off := 0
	for i := 0; off < len(body); i++ {
		if len(body)-off < 4 {
			return fmt.Errorf("mdx: GEOS 第 %d 个几何体头不完整", i)
		}
		geoSize := int(binary.LittleEndian.Uint32(body[off:]))
		geoEnd := off + geoSize
		if geoSize < 4 || geoSize > len(body)-off {
			return fmt.Errorf("mdx: GEOS 第 %d 个几何体长度 %d 越界", i, geoSize)
		}
		geo, err := parseGeoset(model, body[off+4:geoEnd])
		if err != nil {
			if errors.Is(err, ErrUnpublishedGeoset) {
				model.Warnings = append(model.Warnings, fmt.Sprintf("几何体%d原发布省略：%v", model.geosetCount, err))
				model.geosetCount++
				off = geoEnd
				continue
			}
			return fmt.Errorf("mdx: 几何体 %d: %w", i, err)
		}
		geo.ID = model.geosetCount
		model.geosetCount++
		if model.terrainSource {
			model.Geosets = append(model.Geosets, geo)
			off = geoEnd
			continue
		}
		if geo.VertexCount > 0 && geo.DrawableIndexCount() > 0 {
			missingNormals := len(geo.Normals) == 0
			if repaired, defaults := repairNormals(&geo); repaired > 0 {
				if model.classicNormalError == nil {
					model.classicNormalError = fmt.Errorf("GEOS%d源法线缺失或含非有限值", geo.ID)
				}
				reason := "非有限法线"
				if missingNormals {
					reason = "缺失法线（NRMS 为空）"
				}
				model.Warnings = append(model.Warnings, fmt.Sprintf("几何体 %d: %d 个%s已从三角形重建；其中 %d 个无有效相邻表面，使用默认法线 (0,0,1)", i, repaired, reason, defaults))
			}
			model.Geosets = append(model.Geosets, geo)
		}
		off = geoEnd
	}
	return nil
}

// parseGeoset 解析单个几何体（body 已去掉 inclusiveSize）。
//
// 注意：几何体子块的 size 字段是**元素个数**而不是字节数（引擎按个数读取），
// 元素大小由子块类型决定：VRTX/NRMS 12 字节、PTYP/PCNT/MTGC/MATS 4、PVTX 2、GNDX 1、UVBS 8。
func parseGeoset(model *Model, body []byte) (Geoset, error) {
	var geo Geoset
	var publicationError error
	off := 0
	readSection := func() (string, int, int, error) {
		if off+8 > len(body) {
			return "", 0, 0, fmt.Errorf("子块头越界")
		}
		tag := string(body[off : off+4])
		count := int(binary.LittleEndian.Uint32(body[off+4:]))
		start := off + 8
		if count < 0 {
			return "", 0, 0, fmt.Errorf("子块 %s 计数 %d 非法", tag, count)
		}
		return tag, count, start, nil
	}
	// 按元素个数推进：元素大小按 tag 决定。
	elemSize := func(tag string) int {
		switch tag {
		case "VRTX", "NRMS":
			return 12
		case "PTYP", "PCNT", "MTGC", "MATS":
			return 4
		case "PVTX":
			return 2
		case "GNDX":
			return 1
		case "UVBS":
			return 8
		}
		return 0
	}
	skipSection := func(tag string) error {
		actual, count, start, err := readSection()
		if err != nil {
			return err
		}
		if actual != tag {
			return fmt.Errorf("几何体子块应为 %s（得到 %q）", tag, actual)
		}
		if count > (len(body)-start)/elemSize(tag) {
			return fmt.Errorf("子块 %s 数据越界（计数 %d）", tag, count)
		}
		need := count * elemSize(tag)
		if start+need > len(body) {
			return fmt.Errorf("子块 %s 数据越界（计数 %d）", tag, count)
		}
		off = start + need
		return nil
	}

	tag, _, _, err := readSection()
	if err != nil || tag != "VRTX" {
		return geo, fmt.Errorf("首个几何体子块应为 VRTX（得到 %q，%v）", tag, err)
	}
	var ferr error
	geo.Vertices, ferr = readFloatsBack("VRTX", body, &off, elemSize, 3)
	if ferr != nil {
		return geo, ferr
	}
	if tag, _, _, err = readSection(); err != nil || tag != "NRMS" {
		if model.terrainSource {
			return geo, &TerrainNormalFault{GeosetID: uint32(model.geosetCount), Missing: true}
		}
		return geo, fmt.Errorf("几何体子块应为 NRMS（得到 %q，%v）", tag, err)
	}
	geo.Normals, ferr = readFloatsBack("NRMS", body, &off, elemSize, 3)
	if ferr != nil {
		return geo, ferr
	}
	// Classic client assets such as PillarsRuined and selection circles contain
	// an explicitly empty NRMS section. Rebuild those normals after validation.
	if len(geo.Normals) != 0 && len(geo.Normals) != len(geo.Vertices) {
		if model.terrainSource {
			return geo, &TerrainNormalFault{GeosetID: uint32(model.geosetCount), Missing: true}
		}
		return geo, fmt.Errorf("NRMS 数量与 VRTX 不一致")
	}
	primitiveOff := off
	if err = skipSection("PTYP"); err != nil {
		return geo, err
	}
	primitiveGroups := (off - primitiveOff - 8) / 4
	geo.PrimitiveGroups = make([]PrimitiveGroup, primitiveGroups)
	for i := range geo.PrimitiveGroups {
		geo.PrimitiveGroups[i].Type = binary.LittleEndian.Uint32(body[primitiveOff+8+i*4:])
	}
	countsOff := off
	if err = skipSection("PCNT"); err != nil {
		return geo, err
	}
	if (off-countsOff-8)/4 != primitiveGroups {
		return geo, fmt.Errorf("PCNT 与 PTYP 图元组数量不一致")
	}
	var groupedIndices uint64
	for p := countsOff + 8; p < off; p += 4 {
		count := binary.LittleEndian.Uint32(body[p:])
		groupedIndices += uint64(count)
	}
	// PVTX：uint16 索引。
	{
		tag, count, start, err := readSection()
		if err != nil {
			return geo, err
		}
		if tag != "PVTX" {
			return geo, fmt.Errorf("几何体子块应为 PVTX（得到 %q）", tag)
		}
		if count > (len(body)-start)/2 {
			return geo, fmt.Errorf("PVTX 索引数量 %d 非法", count)
		}
		if uint64(count) != groupedIndices {
			return geo, fmt.Errorf("PVTX 索引数量 %d 与 PCNT 总数 %d 不一致", count, groupedIndices)
		}
		need := count * elemSize("PVTX")
		if start+need > len(body) {
			return geo, fmt.Errorf("PVTX 数据越界（计数 %d）", count)
		}
		indices := uints16(body[start : start+need])
		for i, index := range indices {
			if int(index) >= len(geo.Vertices)/3 {
				return geo, fmt.Errorf("PVTX 索引 %d 的顶点 %d 越界", i, index)
			}
		}
		position := 0
		for i := range geo.PrimitiveGroups {
			count := int(binary.LittleEndian.Uint32(body[countsOff+8+i*4:]))
			geo.PrimitiveGroups[i].Indices = indices[position : position+count]
			position += count
		}
		if !model.terrainSource {
			geo.PrimitivePlan, err = BuildGeosetPrimitives(len(geo.Vertices)/3, geo.PrimitiveGroups)
			if err != nil {
				if !errors.Is(err, ErrUnpublishedGeoset) {
					return geo, err
				}
				publicationError = err
			}
			if geo.PrimitivePlan != nil {
				for _, draw := range geo.PrimitivePlan.Draws {
					if draw.Topology == PrimitiveTriangles {
						geo.Indices = append(geo.Indices, draw.Indices[:int(draw.PrimitiveCount)*3]...)
					}
				}
			}
		}
		off = start + need
	}
	var groupCounts []uint32
	for _, expected := range []string{"GNDX", "MTGC", "MATS"} {
		if tag, _, _, err = readSection(); err != nil || tag != expected {
			return geo, fmt.Errorf("几何体子块应为 %s（得到 %q，%v）", expected, tag, err)
		}
		start := off + 8
		if err = skipSection(expected); err != nil {
			return geo, err
		}
		switch expected {
		case "GNDX":
			geo.VertexGroups = append([]byte(nil), body[start:off]...)
		case "MTGC":
			for p := start; p < off; p += 4 {
				groupCounts = append(groupCounts, binary.LittleEndian.Uint32(body[p:]))
			}
		case "MATS":
			for _, count := range groupCounts {
				if uint64(count) > uint64((off-start)/4) {
					return geo, fmt.Errorf("MTGC 分组超过 MATS 数据")
				}
				group := make([]uint32, int(count))
				for i := range group {
					group[i] = binary.LittleEndian.Uint32(body[start:])
					start += 4
				}
				geo.MatrixGroups = append(geo.MatrixGroups, group)
			}
		}
	}
	// materialId / selectionGroup / selectionFlags
	if off+12 > len(body) {
		return geo, fmt.Errorf("几何体尾部不完整")
	}
	geo.MaterialID = binary.LittleEndian.Uint32(body[off:])
	off += 12
	// 包围体：radius(4) + min(12) + max(12) + extentsCount(4) + 28*count
	if off+32 > len(body) {
		return geo, fmt.Errorf("包围体不完整")
	}
	var center, gameCenter [3]float32
	validCenter := true
	rawFinite := true
	for axis := range center {
		lo := math.Float32frombits(binary.LittleEndian.Uint32(body[off+4+axis*4:]))
		hi := math.Float32frombits(binary.LittleEndian.Uint32(body[off+16+axis*4:]))
		// 保留反向和全零作者extent；旧域继续使用原中点算式和结果资格。
		center[axis] = (lo + hi) * .5
		validCenter = validCenter && !math.IsNaN(float64(center[axis])) && !math.IsInf(float64(center[axis]), 0)
		axisFinite := !math.IsNaN(float64(lo)) && !math.IsInf(float64(lo), 0) && !math.IsNaN(float64(hi)) && !math.IsInf(float64(hi), 0)
		rawFinite = rawFinite && axisFinite
		if axisFinite {
			// 显式转换隔开原生两次f32落值；有限源的中点可溢出为正负Inf。
			gameCenter[axis] = float32(float32(lo+hi) * float32(.5))
		}
	}
	if validCenter {
		geo.SortCenter = &center
	} else {
		model.Warnings = append(model.Warnings, fmt.Sprintf("几何体 %d 的源包围中心非有限", model.geosetCount))
	}
	if rawFinite {
		geo.gameSortCenter.center, geo.gameSortCenter.present = gameCenter, true
	}
	extents := int(binary.LittleEndian.Uint32(body[off+28:]))
	off += 32
	if extents < 0 || extents > (len(body)-off)/28 {
		return geo, fmt.Errorf("包围盒数量 %d 越界", extents)
	}
	off += extents * 28

	// 之后可能是 TANG/SKIN（任意顺序），最后是 UVAS + uvSetCount × UVBS。
	geo.VertexCount = len(geo.Vertices) / 3
	for off+8 <= len(body) {
		tag, count, start, err := readSection()
		if err != nil {
			break
		}
		if tag == "UVAS" {
			off = start
			remaining := count
			if model.terrainSource && remaining == 0 && geo.VertexCount == 0 && off == len(body) {
				return geo, nil
			}
			if remaining <= 0 || remaining > (len(body)-off)/8 {
				return geo, fmt.Errorf("UVAS 数量 %d 非法", remaining)
			}
			if remaining > maxGeosetUVSets {
				return geo, fmt.Errorf("UV 集数量 %d 超过预览上限 %d", remaining, maxGeosetUVSets)
			}
			bytesPerSet := geo.VertexCount * 8
			if model.uvBytes > maxModelUVBytes || bytesPerSet > (maxModelUVBytes-model.uvBytes)/remaining {
				return geo, fmt.Errorf("模型 UV 数据超过预览上限 %d 字节", maxModelUVBytes)
			}
			geo.UVSets = make([][]float32, 0, remaining)
			for set := 0; set < remaining; set++ {
				if off+8 > len(body) {
					return geo, fmt.Errorf("UVBS 第 %d 套头不完整", set)
				}
				uvTag := string(body[off : off+4])
				uvCount := int(binary.LittleEndian.Uint32(body[off+4:]))
				uvStart := off + 8
				if uvTag != "UVBS" || uvCount < 0 || uvCount > (len(body)-uvStart)/8 {
					return geo, fmt.Errorf("UVBS 第 %d 套数据非法或越界", set)
				}
				if uvCount != geo.VertexCount {
					return geo, fmt.Errorf("UVBS 第 %d 套数量 %d 与顶点数 %d 不一致", set, uvCount, geo.VertexCount)
				}
				uv, err := floats(body[uvStart:uvStart+uvCount*8], 2)
				if err != nil {
					return geo, fmt.Errorf("UVBS 第 %d 套: %w", set, err)
				}
				geo.UVSets = append(geo.UVSets, uv)
				off = uvStart + uvCount*8
			}
			geo.UVs = geo.UVSets[0]
			if len(geo.UVs) == 0 && !(model.terrainSource && geo.VertexCount == 0) {
				return geo, fmt.Errorf("几何体缺少 UVBS")
			}
			if off != len(body) {
				return geo, fmt.Errorf("UVBS 后有 %d 字节未知数据", len(body)-off)
			}
			model.uvBytes += bytesPerSet * remaining
			return geo, publicationError
		}
		// TANG 是 float4 数量；SKIN 的 count 则是原始字节数。
		stride := 0
		switch tag {
		case "TANG":
			stride = 16
		case "SKIN":
			stride = 1
		default:
			return geo, fmt.Errorf("未知几何体子块 %q，无法确定元素长度", tag)
		}
		if count > (len(body)-start)/stride {
			return geo, fmt.Errorf("子块 %s 数据越界（计数 %d）", tag, count)
		}
		off = start + count*stride
	}
	return geo, fmt.Errorf("几何体缺少 UVAS/UVBS")
}

// readFloatsBack 读取一个 float 子块（size 字段是元素个数）。
func readFloatsBack(tag string, body []byte, off *int, elemSize func(string) int, per int) ([]float32, error) {
	if *off+8 > len(body) {
		return nil, fmt.Errorf("子块 %s 头越界", tag)
	}
	count := int(binary.LittleEndian.Uint32(body[*off+4:]))
	start := *off + 8
	if count < 0 || count > (len(body)-start)/elemSize(tag) {
		return nil, fmt.Errorf("子块 %s 数据越界（计数 %d）", tag, count)
	}
	need := count * elemSize(tag)
	*off = start + need
	out, err := floatValues(body[start:start+need], per, tag != "NRMS")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", tag, err)
	}
	return out, nil
}

func floats(data []byte, per int) ([]float32, error) {
	return floatValues(data, per, true)
}

func floatValues(data []byte, per int, finite bool) ([]float32, error) {
	if len(data)%(4*per) != 0 {
		return nil, fmt.Errorf("长度 %d 不是 float%d 的整数倍", len(data), per)
	}
	out := make([]float32, len(data)/4)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(data[i*4:]))
		if finite && (math.IsNaN(float64(out[i])) || math.IsInf(float64(out[i]), 0)) {
			return nil, fmt.Errorf("第 %d 个浮点值非有限数", i)
		}
	}
	return out, nil
}

// repairNormals only repairs non-finite source normals. Positions and indices
// have already passed validation; area-weighted adjacent faces provide a normal
// without inventing geometry. Isolated/degenerate vertices have a stable +Z
// fallback, counted separately in the caller's warning.
func repairNormals(geo *Geoset) (repaired, defaults int) {
	if len(geo.Normals) == 0 {
		geo.Normals = make([]float32, geo.VertexCount*3)
		for v := 0; v < geo.VertexCount; v++ {
			geo.Normals[v*3] = float32(math.NaN())
		}
	}
	invalid := make([]bool, geo.VertexCount)
	for v := 0; v < geo.VertexCount; v++ {
		for c := 0; c < 3; c++ {
			n := float64(geo.Normals[v*3+c])
			if math.IsNaN(n) || math.IsInf(n, 0) {
				invalid[v] = true
				repaired++
				break
			}
		}
	}
	if repaired == 0 {
		return 0, 0
	}
	accum := make([][3]float64, geo.VertexCount)
	for p := 0; p < len(geo.Indices); p += 3 {
		a, b, c := int(geo.Indices[p]), int(geo.Indices[p+1]), int(geo.Indices[p+2])
		if !invalid[a] && !invalid[b] && !invalid[c] {
			continue
		}
		var ab, ac [3]float64
		for axis := 0; axis < 3; axis++ {
			ab[axis] = float64(geo.Vertices[b*3+axis]) - float64(geo.Vertices[a*3+axis])
			ac[axis] = float64(geo.Vertices[c*3+axis]) - float64(geo.Vertices[a*3+axis])
		}
		normal := [3]float64{ab[1]*ac[2] - ab[2]*ac[1], ab[2]*ac[0] - ab[0]*ac[2], ab[0]*ac[1] - ab[1]*ac[0]}
		for _, v := range []int{a, b, c} {
			if invalid[v] {
				for axis := 0; axis < 3; axis++ {
					accum[v][axis] += normal[axis]
				}
			}
		}
	}
	for v, bad := range invalid {
		if !bad {
			continue
		}
		n := accum[v]
		length := math.Sqrt(n[0]*n[0] + n[1]*n[1] + n[2]*n[2])
		if length == 0 {
			n = [3]float64{0, 0, 1}
			length = 1
			defaults++
		}
		for axis := 0; axis < 3; axis++ {
			geo.Normals[v*3+axis] = float32(n[axis] / length)
		}
	}
	return repaired, defaults
}

func uints16(data []byte) []uint16 {
	if len(data)%2 != 0 {
		data = data[:len(data)-1]
	}
	out := make([]uint16, len(data)/2)
	for i := range out {
		out[i] = binary.LittleEndian.Uint16(data[i*2:])
	}
	return out
}

func cString(data []byte) string {
	for i, b := range data {
		if b == 0 {
			return string(data[:i])
		}
	}
	return string(data)
}
