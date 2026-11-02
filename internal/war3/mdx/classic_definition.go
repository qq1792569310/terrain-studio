package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"reflect"
)

// ErrClassicUnsupported区分未闭的执行分支与已证明损坏的索引/正文。
var ErrClassicUnsupported = errors.New("经典主网格执行分支尚未支持")

// ClassicDefinition在冷编译结束后不再写入；普通切片出口返回自有冷副本，显式借用出口只供只读。
type ClassicDefinition struct {
	info       ClassicDefinitionInfo
	geometry   ClassicGeometry
	sequences  []ClassicSequenceInfo
	textures   []ClassicTextureRequirement
	globals    []uint32
	nodes      []classicNode
	order      []int
	geos       []classicGeo
	layers     []classicLayerTracks
	txans      []classicTRS
	samplePlan classicSamplePlan
	nodePose   *NodePoseDefinition
}

type classicTRS struct{ translation, rotation, scaling *classicTrack }
type classicNode struct {
	parent int32
	pivot  [3]float32
	flags  uint32
	trs    classicTRS
}
type classicGeo struct {
	groups       [][]uint32
	alpha, color *classicTrack
	staticAlpha  float32
	staticColor  [3]float32
	colorEnabled bool
}
type classicLayerTracks struct{ alpha, texture *classicTrack }

// CompileClassic只在冷路径解析一次，构造期间拥有全部输入，不借外部可写缓冲。
func CompileClassic(source []byte, options ClassicCompileOptions, materialDomain ...ClassicMaterialDomain) (*ClassicDefinition, error) {
	return compileClassicSource(source, options, false, materialDomain...)
}

// CompileClassicGame只扩大已证Game源准入，材质域和共同动画域仍分别显式限定。
func CompileClassicGame(source []byte, options ClassicCompileOptions, materialDomain ...ClassicMaterialDomain) (*ClassicDefinition, error) {
	return compileClassicSource(source, options, true, materialDomain...)
}

// CompileClassicGameScalar显式选择Game源资格、材质和完整标量读域；旧入口保原执行策略。
func CompileClassicGameScalar(source []byte, options ClassicCompileOptions) (*ClassicDefinition, error) {
	return compileClassicSourceStrategy(source, options, true, ClassicMaterialGameD3D9, ClassicScalarGame)
}

// CompileClassicGameNodeArithmetic显式绑定Game源、材质、标量及节点算术；旧入口节点域保原。
func CompileClassicGameNodeArithmetic(source []byte, options ClassicCompileOptions) (*ClassicDefinition, error) {
	return compileClassicSourceNodeStrategy(source, options, true, ClassicMaterialGameD3D9, ClassicScalarGame, ClassicNodeGameArithmetic)
}

// CompileClassicGameNodeArithmeticNativeKRTX8只对Game二进制RIBB属性选择原生整数布局。
func CompileClassicGameNodeArithmeticNativeKRTX8(source []byte, options ClassicCompileOptions) (*ClassicDefinition, error) {
	return compileClassicSourceNodeWire(source, options, true, ClassicMaterialGameD3D9, ClassicScalarGame, ClassicNodeGameArithmetic, true)
}

func compileClassicSource(source []byte, options ClassicCompileOptions, gameSource bool, materialDomain ...ClassicMaterialDomain) (*ClassicDefinition, error) {
	domain, err := classicMaterialDomain(materialDomain)
	if err != nil {
		return nil, err
	}
	return compileClassicSourceStrategy(source, options, gameSource, domain, ClassicScalarLegacy)
}

func compileClassicSourceStrategy(source []byte, options ClassicCompileOptions, gameSource bool, domain ClassicMaterialDomain, scalar ClassicScalarDomain) (*ClassicDefinition, error) {
	return compileClassicSourceNodeStrategy(source, options, gameSource, domain, scalar, ClassicNodeLegacy)
}

func compileClassicSourceNodeStrategy(source []byte, options ClassicCompileOptions, gameSource bool, domain ClassicMaterialDomain, scalar ClassicScalarDomain, node ClassicNodeDomain) (*ClassicDefinition, error) {
	return compileClassicSourceNodeWire(source, options, gameSource, domain, scalar, node, false)
}

func compileClassicSourceNodeWire(source []byte, options ClassicCompileOptions, gameSource bool, domain ClassicMaterialDomain, scalar ClassicScalarDomain, node ClassicNodeDomain, nativeKRTX8 bool) (*ClassicDefinition, error) {
	if options.Target != ClassicKKWEEditorD3D8 {
		return nil, fmt.Errorf("经典模型目标域无效：%d", options.Target)
	}
	owned := append([]byte(nil), source...)
	var model *Model
	var err error
	switch options.Format {
	case ClassicBinaryMDX:
		model, err = parseModelWithWire(owned, false, nativeKRTX8)
	case ClassicTextMDL:
		model, err = ParseMDLSource(owned)
	default:
		return nil, fmt.Errorf("经典模型源格式无效：%d", options.Format)
	}
	if err != nil {
		return nil, err
	}
	return compileClassicModelNodeStrategy(model, sha256.Sum256(owned), uint64(len(owned)), options, gameSource, domain, scalar, node)
}

func classicMaterialDomain(domains []ClassicMaterialDomain) (ClassicMaterialDomain, error) {
	if len(domains) > 1 {
		return 0, fmt.Errorf("经典模型材质域参数只能有一个")
	}
	domain := ClassicMaterialLegacy
	if len(domains) == 1 {
		domain = domains[0]
	}
	if domain != ClassicMaterialLegacy && domain != ClassicMaterialGameD3D9 {
		return 0, fmt.Errorf("经典模型材质域无效：%d", domain)
	}
	return domain, nil
}

func (d *ClassicDefinition) Info() ClassicDefinitionInfo { return d.info }

// GeosetGeometryCounts按冻结GEOS序号返回顶点数和全部绘制索引数；调用方须保证序号小于Info().GeosetCount。
func (d *ClassicDefinition) GeosetGeometryCounts(index uint32) (vertices, indices uint64) {
	geo := &d.geometry.Geosets[index]
	vertices = uint64(len(geo.Vertices) / 3)
	for _, draw := range geo.Draws {
		indices += uint64(len(draw.Indices))
	}
	return
}

func (d *ClassicDefinition) Sequences() []ClassicSequenceInfo {
	return append([]ClassicSequenceInfo(nil), d.sequences...)
}
func (d *ClassicDefinition) TextureRequirements() []ClassicTextureRequirement {
	out := append([]ClassicTextureRequirement(nil), d.textures...)
	for i := range out {
		out[i].ReferencedBy = append([]uint32(nil), out[i].ReferencedBy...)
	}
	return out
}

// BorrowGeometry供内部只读借用冻结几何；所有共享切片及其嵌套元素均不得修改或追加。
func (d *ClassicDefinition) BorrowGeometry() ClassicGeometry { return d.geometry }

func (d *ClassicDefinition) ExportGeometry() ClassicGeometry { return cloneClassicGeometry(d.geometry) }

// 只有冷编译登记过的越界层TextureID可被采样；未登记的越界值仍是坏样本。
func (d *ClassicDefinition) outsideTEXS(id int32) bool {
	for _, r := range d.textures {
		if r.OutsideTEXS && r.TextureID == uint32(id) {
			return true
		}
	}
	return false
}

func cloneClassicGeometry(in ClassicGeometry) ClassicGeometry {
	out := in
	out.Identities = append([]ClassicNodeIdentity(nil), in.Identities...)
	out.BoneSlotToVisualNode = append([]uint32(nil), in.BoneSlotToVisualNode...)
	out.Textures = append([]Texture(nil), in.Textures...)
	out.Materials = append([]ClassicMaterial(nil), in.Materials...)
	for i := range out.Materials {
		out.Materials[i].Layers = append([]ClassicLayer(nil), in.Materials[i].Layers...)
	}
	out.Geosets = append([]ClassicGeoset(nil), in.Geosets...)
	for i := range out.Geosets {
		a, b := &out.Geosets[i], &in.Geosets[i]
		a.Vertices = append([]float32(nil), b.Vertices...)
		a.Normals = append([]float32(nil), b.Normals...)
		a.GNDX = append([]byte(nil), b.GNDX...)
		a.MTGC = append([]uint32(nil), b.MTGC...)
		a.MATS = append([]uint32(nil), b.MATS...)
		a.GroupBindBounds = append([]ClassicAABB(nil), b.GroupBindBounds...)
		a.UVSets = make([][]float32, len(b.UVSets))
		for j := range a.UVSets {
			a.UVSets[j] = append([]float32(nil), b.UVSets[j]...)
		}
		a.Draws = append([]PrimitiveDraw(nil), b.Draws...)
		for j := range a.Draws {
			a.Draws[j].Indices = append([]uint16(nil), b.Draws[j].Indices...)
			a.Draws[j].SourceGroups = append([]int(nil), b.Draws[j].SourceGroups...)
		}
	}
	return out
}

func classicKey(source [32]byte, options ClassicCompileOptions) ClassicDefinitionKey {
	var input [38]byte
	copy(input[:32], source[:])
	binary.LittleEndian.PutUint32(input[32:], ClassicCompilerABI)
	input[36], input[37] = byte(options.Format), byte(options.Target)
	return sha256.Sum256(input[:])
}

func classicMaterialKey(source [32]byte, options ClassicCompileOptions, domain ClassicMaterialDomain) ClassicDefinitionKey {
	if domain == ClassicMaterialLegacy {
		return classicKey(source, options)
	}
	var input [39]byte
	copy(input[:32], source[:])
	binary.LittleEndian.PutUint32(input[32:], ClassicCompilerABI)
	input[36], input[37], input[38] = byte(options.Format), byte(options.Target), byte(domain)
	// M3包旧M2完整材质摘要；零域及共同身份不重标。
	previous := sha256.Sum256(input[:])
	h := sha256.New()
	h.Write([]byte("classic-game-material-definition-v2"))
	h.Write([]byte{0, byte(domain)})
	h.Write(previous[:])
	materialV2 := h.Sum(nil)
	h.Reset()
	h.Write([]byte("classic-game-material-definition-v3"))
	h.Write([]byte{0, byte(domain)})
	h.Write(materialV2)
	var key ClassicDefinitionKey
	copy(key[:], h.Sum(nil))
	return key
}

func classicScalarKey(source [32]byte, options ClassicCompileOptions, domain ClassicMaterialDomain, scalar ClassicScalarDomain) ClassicDefinitionKey {
	material := classicMaterialKey(source, options, domain)
	if scalar == ClassicScalarLegacy {
		return material
	}
	h := sha256.New()
	h.Write([]byte("classic-game-scalar-definition-v1"))
	h.Write([]byte{0, byte(scalar)})
	h.Write(material[:])
	var key ClassicDefinitionKey
	copy(key[:], h.Sum(nil))
	return key
}

func classicNodeKey(base ClassicDefinitionKey, node ClassicNodeDomain) ClassicDefinitionKey {
	if node == ClassicNodeLegacy {
		return base
	}
	// 固定tag、分隔字节、域和原完整键，不更改零域键。
	tag := []byte("classic-game-node-arithmetic-definition-v7")
	h := sha256.New()
	h.Write(tag)
	h.Write([]byte{0, byte(node)})
	h.Write(base[:])
	var key ClassicDefinitionKey
	copy(key[:], h.Sum(nil))
	return key
}

func classicRetainedBytes(d *ClassicDefinition, sourceBytes uint64) uint64 {
	return sourceBytes + uint64(sourceAssetRetainedBytes(reflect.ValueOf(d), make(map[sourceAssetVisit]bool)))
}
