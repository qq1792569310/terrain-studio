package render

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 原始输入与期望来自事前审定的仓内夹具；此处只适配实际消费者。
type R45NativeCase struct {
	ID           string
	Format       mdx.ClassicFormat
	SourceBase64 []byte
	SourceBytes  int
	Structure    struct {
		HasGeometry, HasPRE2 bool
		Chunks               []struct {
			Tag   string
			Bytes uint64
		}
	}
	ExpectedNative struct {
		NativeKRTX8Layout bool
		Quote             struct {
			ParseWorkspaceUpper, TypedDefinitionsUpper, RetainedUpper uint64
			WorkspacePeakUpper, WorkStepsUpper, TrackKeyUpper         uint64
			SourceNodeUpper, EmitterUpper, LayerUpper                 uint64
			TracksForDerivation                                       uint64
		}
	}
	ExpectedIdentity struct{ NativeDefinitionKeyHex, TypedDefinitionKeyHex string }
}

type R45NativeVertex struct {
	Position, RenderPosition, RenderNormal             [3]float32
	PositionBits, RenderPositionBits, RenderNormalBits [3]uint32
	UV                                                 [2]float32
	UVBits                                             [2]uint32
}

type R45NativeExpected struct {
	Visible, Ready, Accepted                          bool
	Head, Tail, IndexCount, VertexCount, RuntimeFlags uint32
	PackedARGB, TextureSlot                           uint32
	WORD                                              []uint16
	Vertices                                          []R45NativeVertex
}

type R45NativePose struct {
	TickMS               uint32
	IncrementMS, FrameMS int32
	World, WorldWar3     [16]float32
	ExpectedGame         R45NativeExpected
}

type R45NativeObject struct {
	ID, Raw                     string
	Slot                        uint32
	ModelInstanceID, Generation uint64
	NodeDomain                  mdx.ClassicNodeDomain
	VisibilityDomain            mdx.PRE2VisibilityDomain
	RibbonVisibilityDomain      mdx.RIBBVisibilityDomain
	RibbonScalarDomain          mdx.RIBBScalarDomain
	RibbonTextureSlotDomain     mdx.RIBBTextureSlotDomain
	World                       [16]float32
	ExpectedPushWords           [8]uint32
	Poses                       []R45NativePose
}

type R45NativeGPUFixture struct {
	Width, Height, SceneCount, ImageCopyCount, RawCount, PrototypeCount int
	Time                                                                mdx.ClassicTime
	Objects                                                             []R45NativeObject
	Atlas                                                               R44TextureAtlas
	View                                                                struct {
		View, Projection       [16]float32
		Eye, Target, Direction [3]float32
		Clear                  [4]float32
	}
	Controls []struct {
		ID        string
		Center    [2]int
		Radius    int
		RGBA      [4]byte
		Tolerance int
	}
	Expected struct {
		InputOrder, SortedOrder                                   []string
		Queue20, Queue24                                          int
		FullRows                                                  []R42VisibilityRow
		VertexCount, WORDCount, RibbonRuns, GroundRuns, TotalRuns int
		PushBytes, ModelStorageBytes, CheckedPixels, Tolerance    int
		IndicesEach                                               []uint16
		PushWordsEach                                             [8]uint32
	}
}

type R45NativeFixture struct {
	SchemaVersion int
	Policy        string
	Cases         []R45NativeCase
	GPU           R45NativeGPUFixture
}

// 只旁录实际FW创建请求及其成功返回的资源，不改写转发的正文。
type R45TextureCreation struct {
	Name    string
	Ref     rendering.SceneResourceRef
	Levels  []rendering.TextureMipRGBA
	Sampler rendering.TextureSamplerOptions
}

type R45TextureObserver struct {
	resourceOwner
	name  string
	calls []R45TextureCreation
}

func (o *R45TextureObserver) CreateTexture(name string, levels []rendering.TextureMipRGBA, sampler rendering.TextureSamplerOptions) (rendering.SceneResourceRef, error) {
	var captured []rendering.TextureMipRGBA
	if name == o.name {
		captured = make([]rendering.TextureMipRGBA, len(levels))
		for i, level := range levels {
			captured[i] = level
			captured[i].Pixels = append([]byte(nil), level.Pixels...)
		}
	}
	ref, err := o.resourceOwner.CreateTexture(name, levels, sampler)
	if err == nil && name == o.name {
		o.calls = append(o.calls, R45TextureCreation{Name: name, Ref: ref, Levels: captured, Sampler: sampler})
	}
	return ref, err
}

func (o *R45TextureObserver) Capabilities() rendering.SceneDeviceCapabilities {
	if c, ok := o.resourceOwner.(interface {
		Capabilities() rendering.SceneDeviceCapabilities
	}); ok {
		return c.Capabilities()
	}
	return rendering.SceneDeviceCapabilities{}
}

func R45TestObserveTexture(r *Renderer) *R45TextureObserver {
	o := &R45TextureObserver{resourceOwner: r.resources, name: fmt.Sprintf("v3/texture/%x", AssetKey{200})}
	r.resources = o
	R42TestObserve(r)
	return o
}

func (o *R45TextureObserver) AtlasRequest(t testing.TB) R45TextureCreation {
	t.Helper()
	if o == nil || len(o.calls) != 1 || !o.calls[0].Ref.Valid() {
		t.Fatal("R45实际FW图集创建请求不是唯一有效", o)
	}
	return o.calls[0]
}

func R45TestReadFixture(t testing.TB, path string) R45NativeFixture {
	t.Helper()
	if path == "" {
		path = filepath.Join("..", "war3", "mdx", "testdata", "r45_krtx_native8_reference.json")
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("R45缺事前夹具", err)
	}
	var f R45NativeFixture
	if err = json.Unmarshal(body, &f); err != nil || f.SchemaVersion != 1 || f.Policy != "r45-krtx-native8-independent-v1" {
		t.Fatal("R45独立夹具协议不同", err)
	}
	return f
}

func R45TestCase(t testing.TB, f R45NativeFixture, id string) R45NativeCase {
	t.Helper()
	var found *R45NativeCase
	for i := range f.Cases {
		if f.Cases[i].ID == id {
			if found != nil {
				t.Fatal("R45夹具ID重复", id)
			}
			found = &f.Cases[i]
		}
	}
	if found == nil || found.Format != mdx.ClassicBinaryMDX || found.SourceBytes != len(found.SourceBase64) || len(found.SourceBase64) < 16 || string(found.SourceBase64[:8]) != "MDLXVERS" {
		t.Fatal("R45实际MDX源不完整", id)
	}
	return *found
}

func R45TestCompileAsset(t testing.TB, c R45NativeCase, key byte, formal bool) ModelAsset {
	t.Helper()
	options := mdx.ClassicCompileOptions{Format: c.Format, Target: mdx.ClassicKKWEEditorD3D8}
	q, err := mdx.QuoteGameNativeKRTX8Compile(c.SourceBase64, options, 1<<26)
	w := c.ExpectedNative.Quote
	// 夹具报价冻结于R45，当时RIBB定义还没有共同节点姿态。R46（d160b60）把共同姿态并入RIBB定义并改了报价：
	// 每轨保留由seq*48+128升为seq*64+160，每节点由512升为640，另加三份NodePoseDefinition；
	// 工作步每轨由seq+1升为2(seq+1)，另加每键4、每节点8；typed同retained，峰值仍为parse+2*retained。
	// 冻结JSON不改：新预期取冻结报价，加上由夹具自身轨道、键、节点数与SEQS记录数推得的R46增量。
	var sequences uint64
	for _, chunk := range c.Structure.Chunks {
		if chunk.Tag == "SEQS" {
			sequences = chunk.Bytes / 132
		}
	}
	seq := sequences & 255
	retained := w.TracksForDerivation*(16*seq+32) + w.SourceNodeUpper*128 + 3*uint64(unsafe.Sizeof(mdx.NodePoseDefinition{}))
	w.TypedDefinitionsUpper += retained
	w.RetainedUpper += retained
	w.WorkspacePeakUpper += 2 * retained
	w.WorkStepsUpper += w.TracksForDerivation*(seq+1) + w.TrackKeyUpper*4 + w.SourceNodeUpper*8
	if err != nil || q.NativeKRTX8Layout != c.ExpectedNative.NativeKRTX8Layout || q.ParseWorkspaceUpper != w.ParseWorkspaceUpper || q.TypedDefinitionsUpper != w.TypedDefinitionsUpper || q.RetainedUpper != w.RetainedUpper || q.WorkspacePeakUpper != w.WorkspacePeakUpper || q.WorkStepsUpper != w.WorkStepsUpper || q.TrackKeyUpper != w.TrackKeyUpper || q.SourceNodeUpper != w.SourceNodeUpper || q.EmitterUpper != w.EmitterUpper || q.LayerUpper != w.LayerUpper {
		t.Fatal("R45原生报价不等事前夹具", c.ID, q, err)
	}
	a := ModelAsset{Key: AssetKey{key}, SourceKey: LogicalSourceKey{key, 1}, RuntimeSourceKey: LogicalSourceKey{key, 2}, RibbonVisibilityDomain: mdx.RIBBVisibilityGame, RibbonScalarDomain: mdx.RIBBScalarGame, RibbonTextureSlotDomain: mdx.RIBBTextureSlotGame}
	a.Ribbon, err = mdx.CompileRibbonGameNativeKRTX8(c.SourceBase64, options, mdx.RibbonCompileBudget{MaxWorkspaceBytes: q.WorkspacePeakUpper, MaxRetainedBytes: q.RetainedUpper, MaxWorkSteps: q.WorkStepsUpper})
	if err != nil || a.Ribbon == nil {
		t.Fatal("R45原生RIBB定义失败", c.ID, err)
	}
	info := a.Ribbon.Info()
	if info.EmitterCount != 1 || hex.EncodeToString(info.Key[:]) != c.ExpectedIdentity.NativeDefinitionKeyHex {
		t.Fatal("R45原生RIBB定义或事前物理键不同", c.ID, err)
	}
	classic, classicErr := mdx.CompileClassicGameNodeArithmeticNativeKRTX8(c.SourceBase64, options)
	if c.Structure.HasGeometry {
		if !formal || classicErr != nil || classic == nil {
			t.Fatal("R45合法GEOS未到原生编译", c.ID, classicErr)
		}
		a.Definition, a.NodeDomain = classic, mdx.ClassicNodeGameArithmetic
		a.SourceKey = GameClassicNodeSourceKey(GameClassicScalarSourceKey(GameClassicMaterialSourceKey(a.SourceKey)))
		for _, req := range classic.TextureRequirements() {
			a.Textures = append(a.Textures, r42TextureBinding(req.TextureID, req.Source.Flags))
		}
	} else {
		if classic != nil || !errors.Is(classicErr, mdx.ErrNoGeometry) {
			t.Fatal("R45纯效果不是原生无GEOS", c.ID, classicErr)
		}
		if formal {
			a.NodeDomain = mdx.ClassicNodeGameArithmetic
			a.SourceKey = GameClassicNodeSourceKey(a.SourceKey)
		}
	}
	if c.Structure.HasPRE2 {
		if !formal {
			t.Fatal("R45混合源需要实际Game PRE2域")
		}
		a.PRE2, err = mdx.CompilePRE2GameNativeKRTX8(c.SourceBase64, options)
		if err != nil || a.PRE2 == nil {
			t.Fatal("R45原生PRE2编译失败", c.ID, err)
		}
		a.VisibilityDomain = mdx.PRE2VisibilityGame
		a.SourceKey = GamePRE2VisibilitySourceKey(a.SourceKey)
		flags := map[uint32]uint32{}
		for _, req := range a.PRE2.PRE2TextureRequirements() {
			flags[req.TextureID] = req.RawSamplerFlags
		}
		for _, emitter := range a.PRE2.PRE2Emitters() {
			a.PRE2Textures = append(a.PRE2Textures, PRE2TextureBinding{SourceOrdinal: emitter.SourceOrdinal, Binding: r42TextureBinding(uint32(emitter.TextureID), flags[uint32(emitter.TextureID)])})
		}
	}
	for _, req := range a.Ribbon.TextureRequirements() {
		if req.Source.Path != "R44\\atlas.tga" || req.RawSamplerFlags != 0 {
			t.Fatal("R45实际TEXS来源不同", req.Source.Path, req.RawSamplerFlags)
		}
		a.RibbonTextures = append(a.RibbonTextures, RibbonTextureBinding{SourceOrdinal: req.SourceOrdinal, LayerOrdinal: req.SourceLayer, ReplaceableID: req.ReplaceableID, Binding: r42TextureBinding(uint32(req.TextureID), req.RawSamplerFlags)})
	}
	a.SourceKey = GameRIBBTextureSlotSourceKey(GameRIBBScalarSourceKey(GameRIBBVisibilitySourceKey(a.SourceKey)))
	return a
}

func R45TestRuntimeObjects(objects []R45NativeObject) []R44TextureSlotObject {
	out := make([]R44TextureSlotObject, len(objects))
	for i, o := range objects {
		out[i] = R44TextureSlotObject{ID: o.ID, Raw: o.Raw, Slot: o.Slot, ModelInstanceID: o.ModelInstanceID, Generation: o.Generation, NodeDomain: o.NodeDomain, VisibilityDomain: o.VisibilityDomain, RibbonVisibilityDomain: o.RibbonVisibilityDomain, RibbonScalarDomain: o.RibbonScalarDomain, RibbonTextureSlotDomain: o.RibbonTextureSlotDomain, World: o.World}
		for _, p := range o.Poses {
			out[i].Poses = append(out[i].Poses, R42VisibilityPose{TickMS: p.TickMS, IncrementMS: p.IncrementMS, World: p.World, WorldWar3: p.WorldWar3})
		}
	}
	return out
}

func R45TestView(g R45NativeGPUFixture) ViewState {
	return ViewState{Revision: 2, Width: uint32(g.Width), Height: uint32(g.Height), Clear: g.View.Clear, View: g.View.View, Projection: g.View.Projection, NativeCamera: mdx.ClassicCamera{Present: true, Eye: g.View.Eye, Target: g.View.Target, Direction: g.View.Direction}}
}

func R45TestSnapshot(t testing.TB, snapshot *mdx.RibbonRenderSnapshot, rt *R42VisibilityRuntime, objects []R45NativeObject, pose int) {
	t.Helper()
	if snapshot == nil || snapshot.ModelCount() != len(objects) || snapshot.EmitterCount() != len(objects) {
		t.Fatal("R45冻结模型及发射器目录不同")
	}
	for i, o := range objects {
		w := o.Poses[pose].ExpectedGame
		m, err := snapshot.Model(i)
		if err != nil || m.Key.ModelInstanceID != o.ModelInstanceID || m.Key.Generation != o.Generation || m.DefinitionKey != rt.Assets[o.ModelInstanceID].Ribbon.Info().Key || m.EmitterFirst != uint32(i) || m.EmitterCount != 1 || m.NodeDomain != o.NodeDomain || m.VisibilityDomain != o.VisibilityDomain || m.RibbonVisibilityDomain != o.RibbonVisibilityDomain || m.RibbonScalarDomain != o.RibbonScalarDomain || m.RibbonTextureSlotDomain != o.RibbonTextureSlotDomain || rt.Publications[o.ModelInstanceID].Info().RibbonTextureSlotDomain != o.RibbonTextureSlotDomain {
			t.Fatal("R45模型、publication或五域不符", o.ID, err)
		}
		e, err := snapshot.Emitter(i)
		if err != nil || e.ModelInstanceID != o.ModelInstanceID || e.Generation != o.Generation || e.Head != w.Head || e.Tail != w.Tail || e.VertexCount != w.VertexCount || e.IndexCount != w.IndexCount || e.Capacity*2 != w.VertexCount || e.RuntimeFlags != w.RuntimeFlags || e.PackedARGB != w.PackedARGB || len(w.Vertices) != int(e.VertexCount) || len(w.WORD) != int(e.IndexCount) || w.TextureSlot != 1 {
			t.Fatal("R45真实环不等独立期望", o.ID, pose, e, err)
		}
		for j, want := range w.Vertices {
			v, err := snapshot.Vertex(i, uint32(j))
			if err != nil {
				t.Fatal("R45完整物理槽读取失败", o.ID, j, err)
			}
			for k := range v.Position {
				if math.Float32bits(v.Position[k]) != want.PositionBits[k] || math.Float32bits(want.Position[k]) != want.PositionBits[k] {
					t.Fatal("R45原生XYZ位不同", o.ID, pose, j, k)
				}
			}
			for k := range v.UV {
				if math.Float32bits(v.UV[k]) != want.UVBits[k] || math.Float32bits(want.UV[k]) != want.UVBits[k] {
					t.Fatal("R45原生UV位不同", o.ID, pose, j, k)
				}
			}
		}
		for j, want := range w.WORD {
			got, err := snapshot.Index(i, uint32(j))
			if err != nil || got != want {
				t.Fatal("R45原生WORD不同", o.ID, j, err)
			}
		}
	}
}

func r45CheckDraw(t testing.TB, d R42VisibilityDrawFact, o R45NativeObject, pose int) {
	t.Helper()
	w := o.Poses[pose].ExpectedGame
	if d.ID != o.ID || d.Model != o.ModelInstanceID || d.Emitter.ModelInstanceID != o.ModelInstanceID || d.Emitter.Generation != o.Generation || d.Emitter.NodeIndex != 0 || d.Emitter.SourceOrdinal != 0 || d.Emitter.Head != w.Head || d.Emitter.Tail != w.Tail || d.Emitter.RuntimeFlags != w.RuntimeFlags || d.Emitter.PackedARGB != w.PackedARGB {
		t.Fatal("R45实际绘制发射器不同", o.ID)
	}
	if w.IndexCount == 0 {
		if len(d.Vertices) != 0 || len(d.UploadedVertices) != 0 || len(d.Indices) != 0 || len(d.Runs) != 0 || d.Geometry.Valid() {
			t.Fatal("R45空strip产生上传", o.ID)
		}
		return
	}
	if len(d.Vertices) != len(w.Vertices) || len(d.UploadedVertices) != len(w.Vertices) || len(d.Indices) != len(w.WORD) || len(d.UploadedIndices) != len(w.WORD) || len(d.Runs) != 1 || !d.Geometry.Valid() || !d.Image.Valid() || !d.TriangleStrip || d.PrimitiveRestart || len(d.Push) != 1 || len(d.Push[0]) != 32 {
		t.Fatal("R45完整上传、strip或push目录不同", o.ID)
	}
	for j, want := range w.Vertices {
		for _, v := range []rendering.Vertex{d.Vertices[j], d.UploadedVertices[j]} {
			for k := range want.RenderPositionBits {
				if math.Float32bits(v.Position[k]) != want.RenderPositionBits[k] || math.Float32bits(want.RenderPosition[k]) != want.RenderPositionBits[k] || math.Float32bits(v.Normal[k]) != want.RenderNormalBits[k] || math.Float32bits(want.RenderNormal[k]) != want.RenderNormalBits[k] {
					t.Fatal("R45上传XZY/normal位不同", o.ID, pose, j, k)
				}
			}
			for k := range want.UVBits {
				if math.Float32bits(v.UV0[k]) != want.UVBits[k] {
					t.Fatal("R45上传UV位不同", o.ID, pose, j, k)
				}
			}
		}
	}
	for j, want := range w.WORD {
		if d.Indices[j] != uint32(want) || d.UploadedIndices[j] != uint32(want) {
			t.Fatal("R45实际WORD零扩不同", o.ID, j)
		}
	}
	for j, want := range o.ExpectedPushWords {
		if binary.LittleEndian.Uint32(d.Push[0][j*4:]) != want {
			t.Fatal("R45每run 32B push不同", o.ID, j)
		}
	}
}

// Prefix是按真实模型目录重组的排后行；真实输入目录另行核对。
func R45TestCheckPacket(t testing.TB, g R45NativeGPUFixture, f R44TextureSlotPacketFact, rt *R42VisibilityRuntime) {
	t.Helper()
	w := g.Expected
	if rt.PrototypeCount != g.PrototypeCount || rt.PRE2 != nil || f.Queue20 != w.Queue20 || len(f.Sorted) != w.Queue24 || f.TotalRuns != w.TotalRuns || f.ModelStorageBytes != uint64(w.ModelStorageBytes) || len(f.Draws) != 2 || len(f.Pipelines) != 2 || len(f.MaterialDescriptors) != 2 || len(f.TextureTokens) != 2 || len(f.TextureSlotDomains) != 2 || len(f.ScalarDomains) != 2 || f.Stats.Collected != 2 || f.Stats.Accepted != 2 || f.Stats.NonEmptyStrips != uint64(w.RibbonRuns) || f.Stats.LayerRuns != uint64(w.RibbonRuns) || f.Stats.Vertices != uint64(w.VertexCount) || f.Stats.WordIndices != uint64(w.WORDCount) || f.NondegenerateTriangles != 4 || f.DegenerateTriangles != 4 {
		t.Fatal("R45双源实际packet规模或原型不同", f.Stats)
	}
	if !reflect.DeepEqual(f.Prefix, w.FullRows) || !reflect.DeepEqual(f.Sorted, w.FullRows) || len(f.ModelDirectory) != 2 || len(f.OrdinaryInputDirectory) != 2 || !f.TextureImage.Valid() || f.TextureTokens[0] == 0 || f.TextureTokens[0] != f.TextureTokens[1] {
		t.Fatal("R45实际输入目录、排序行或图集身份不同")
	}
	if w.PushBytes != 64 || w.GroundRuns != 4 || w.TotalRuns != 6 || w.PushWordsEach != ([8]uint32{0xffffffff, 256, 13, 1, 1, 0, 0, 0}) || !reflect.DeepEqual(w.IndicesEach, []uint16{0, 1, 2, 3, 4, 5}) {
		t.Fatal("R45事前WORD/push/地表预算不同")
	}
	for i, o := range g.Objects {
		a := rt.Assets[o.ModelInstanceID]
		id := R42VisibilityInputModel{ID: o.ID, Model: o.ModelInstanceID, Generation: o.Generation, Asset: a.Key, Source: a.SourceKey, EmitterFirst: uint32(i), EmitterCount: 1}
		if w.InputOrder[i] != o.ID || w.SortedOrder[i] != f.Sorted[i].ID || f.ModelDirectory[i] != id || f.OrdinaryInputDirectory[i] != id || f.Draws[i].Source != a.SourceKey || f.Draws[i].Emitter.DefinitionKey != a.Ribbon.Info().Key || f.Draws[i].Domain != mdx.RIBBVisibilityGame || f.ScalarDomains[i] != mdx.RIBBScalarGame || f.TextureSlotDomains[i] != mdx.RIBBTextureSlotGame || o.ExpectedPushWords != w.PushWordsEach {
			t.Fatal("R45实际源、原目录或Game执行域不同", o.ID)
		}
		r45CheckDraw(t, f.Draws[i], o, 2)
		p := f.Pipelines[i]
		if len(p.Pipeline.ColorBlendAttachments) != 1 || p.PushBytes != 32 || !p.Pipeline.DepthStencil.DepthWriteEnable || p.Pipeline.DepthStencil.DepthCompareOp != gpu_enums.CompareOpLessOrEqual || p.Pipeline.Rasterization.CullMode != gpu_enums.CullModeNone {
			t.Fatal("R45实际深度、剔除或push管线不同", o.ID)
		}
		b := p.Pipeline.ColorBlendAttachments[0]
		if b.BlendEnable || b.SrcColorBlendFactor != gpu_enums.BlendFactorOne || b.DstColorBlendFactor != gpu_enums.BlendFactorZero || b.SrcAlphaBlendFactor != gpu_enums.BlendFactorOne || b.DstAlphaBlendFactor != gpu_enums.BlendFactorZero || b.ColorBlendOp != gpu_enums.BlendOpAdd || b.AlphaBlendOp != gpu_enums.BlendOpAdd || b.ColorWriteMask != gpu_enums.ColorComponentRBit|gpu_enums.ColorComponentGBit|gpu_enums.ColorComponentBBit|gpu_enums.ColorComponentABit {
			t.Fatal("R45实际opaque材质管线不同", o.ID)
		}
		d := f.MaterialDescriptors[i]
		if len(d) != 24 || binary.LittleEndian.Uint32(d[0:]) != 18 || binary.LittleEndian.Uint32(d[4:]) != 1 || binary.LittleEndian.Uint32(d[8:]) != 0 || binary.LittleEndian.Uint32(d[12:]) != f.TextureTokens[i] || binary.LittleEndian.Uint32(d[16:]) != 0 || binary.LittleEndian.Uint32(d[20:]) != 0 {
			t.Fatal("R45实际图集描述符不同", o.ID)
		}
	}
}

func r45RunConsumer(t *testing.T, f R45NativeFixture, object R45NativeObject, hold bool) (*Renderer, InitialScene, *R42VisibilityRuntime, rendering.SceneFramePacket) {
	t.Helper()
	object.Slot, object.ModelInstanceID = 1, 101
	a := R45TestCompileAsset(t, R45TestCase(t, f, object.Raw), 60, false)
	s := r30Scene(a)
	s.Textures = append(s.Textures[:1:1], R44TestTexture(f.GPU.Atlas.RGBA64))
	s.Objects[0].World = object.Poses[0].World
	r, _ := r13Open(t, s)
	R42TestObserve(r)
	if err := r.SetView(R45TestView(f.GPU)); err != nil {
		t.Fatal("R45测试相机", err)
	}
	rt := R44TestNewRuntime(t, s.DocID, []ModelAsset{a}, R45TestRuntimeObjects([]R45NativeObject{object}))
	var packet rendering.SceneFramePacket
	for i, step := range object.Poses {
		before := r.scene.objects[ObjectID{1, 1}].object
		if before.World != step.World {
			after := before
			after.World = step.World
			rev := r.Status().AppliedRevision
			if err := r.Apply(ChangeSet{DocID: s.DocID, BaseRevision: rev, Revision: rev + 1, Updated: []ObjectUpdate{{Before: before, After: after, ChangeMask: ObjectChangePosition}}}); err != nil {
				t.Fatal("R45实际位置变更", err)
			}
		}
		rt.Worlds[object.ModelInstanceID] = step.World
		R44TestPublish(t, rt, r, f.GPU.Time, step.IncrementMS, step.TickMS, i == 0)
		input := R44TestInput(t, rt, r)
		R45TestSnapshot(t, input.Ribbon, rt, []R45NativeObject{object}, i)
		if err := r.PrepareModelFrame(input); err != nil {
			t.Fatal("R45实际模型消费", object.ID, i, err)
		}
		packet = r13Freeze(t, r)
		fact, err := R44TestInspectPacket(r, packet, rt)
		if err != nil || len(fact.Draws) != 1 {
			t.Fatal("R45真实packet目录", err)
		}
		r45CheckDraw(t, fact.Draws[0], object, i)
		if !hold || i != len(object.Poses)-1 {
			r30FinishFrame(r, packet)
		}
	}
	s.Revision, s.ModelState = r.Status().AppliedRevision, r.modelState
	s.Objects = []Object{r.scene.objects[ObjectID{1, 1}].object}
	return r, s, rt, packet
}

func TestR45GameRIBBNativeIntegerWireConsumersAndIdentity(t *testing.T) {
	f := R45TestReadFixture(t, "")
	t.Run("native_8b_mode2_mode3_snapshot_and_draw", func(t *testing.T) {
		for _, o := range f.GPU.Objects {
			r45RunConsumer(t, f, o, false)
		}
	})
	t.Run("same_game_raw_mixed_pre2_identity", func(t *testing.T) {
		c := R45TestCase(t, f, "mixed_fx_mode2")
		a := R45TestCompileAsset(t, c, 70, true)
		s := r30Scene(a)
		s.Textures = append(s.Textures[:1:1], R44TestTexture(f.GPU.Atlas.RGBA64))
		other := s.Objects[0]
		other.ID.Slot = 2
		s.Objects = append(s.Objects, other)
		r, _ := r13Open(t, s)
		R42TestObserve(r)
		objs := []R42VisibilityObject{{ID: "A", Slot: 1, ModelInstanceID: 101, World: identity()}, {ID: "B", Slot: 2, ModelInstanceID: 102, World: identity()}}
		rt := R42TestNewRuntime(t, s.DocID, []ModelAsset{a, a}, objs)
		cost := rt.PRE2.Cost()
		if a.PRE2 == nil || rt.PrototypeCount != 1 || cost.PrototypeCount != 1 || cost.ModelCount != 2 || a.Ribbon.Info().SourceSHA != a.PRE2.Info().SourceSHA {
			t.Fatal("R45同Game源PRE2/RIBB原型未共享", cost)
		}
		tx, err := rt.Random.Begin()
		if err != nil {
			t.Fatal(err)
		}
		next, err := tx.Next15()
		tx.Abort()
		if err != nil || next != 11478 {
			t.Fatal("R45一原型两clone后的CRT下一词不同", next, err)
		}
		R44TestPublish(t, rt, r, f.GPU.Time, 0, 0, true)
		in := R44TestInput(t, rt, r)
		if in.Ribbon.ModelCount() != 2 || in.PRE2.EmitterCount() != 2 {
			t.Fatal("R45混合快照目录缺实例")
		}
		if err = r.PrepareModelFrame(in); err != nil || r.modelFrame.pre2 == nil || r.modelFrame.ribbon == nil {
			t.Fatal("R45混合源实际消费者未接纳", err)
		}
		p := r13Freeze(t, r)
		r30FinishFrame(r, p)
	})
	t.Run("incompatible_runtime_source_is_rejected", func(t *testing.T) {
		c := R45TestCase(t, f, "dual_mode2")
		native := R45TestCompileAsset(t, c, 71, false)
		o := mdx.ClassicCompileOptions{Format: c.Format, Target: mdx.ClassicKKWEEditorD3D8}
		q, err := mdx.QuoteRibbonCompile(c.SourceBase64, o, 1<<26)
		if err != nil {
			t.Fatal("R45双解释typed报价", err)
		}
		typed, err := mdx.CompileRibbonGame(c.SourceBase64, o, mdx.RibbonCompileBudget{MaxWorkspaceBytes: q.WorkspacePeakUpper, MaxRetainedBytes: q.RetainedUpper, MaxWorkSteps: q.WorkStepsUpper})
		if err != nil || typed == nil {
			t.Fatal("R45合法双解释typed编译失败", err)
		}
		typedInfo := typed.Info()
		if typedInfo.Key == native.Ribbon.Info().Key || hex.EncodeToString(typedInfo.Key[:]) != c.ExpectedIdentity.TypedDefinitionKeyHex || typedInfo.SourceSHA != native.Ribbon.Info().SourceSHA {
			t.Fatal("R45合法双解释见证未闭", err)
		}
		other := native
		other.Key = AssetKey{72}
		other.SourceKey = GameRIBBTextureSlotSourceKey(GameRIBBScalarSourceKey(GameRIBBVisibilitySourceKey(LogicalSourceKey{72, 1})))
		other.Ribbon = typed
		textures := []TextureAsset{R44TestTexture(f.GPU.Atlas.RGBA64)}
		for _, a := range []ModelAsset{native, other} {
			if err := validateModelSamplers([]ModelAsset{a}, textures); err != nil {
				t.Fatal("R45负例单源未先达到合法门", err)
			}
		}
		for _, order := range [][]ModelAsset{{native, other}, {other, native}} {
			err := validateModelSamplers(order, textures)
			if !errors.Is(err, ErrConflict) || !strings.Contains(err.Error(), "同runtime源的RIBB联合定义或存在性漂移") {
				t.Fatal("R45未到真实联合定义强门", err)
			}
		}
	})
	t.Run("publication_warm_recovery_and_old_flight", func(t *testing.T) {
		r, scene, rt, old := r45RunConsumer(t, f, f.GPU.Objects[0], true)
		before, err := R44TestInspectPacket(r, old, rt)
		if err != nil || len(before.Draws) != 1 {
			t.Fatal("R45旧flight目录", err)
		}
		oldPush := append([]byte(nil), old.Passes[0].Push...)
		recovery, err := r.ExportModelState()
		if err != nil {
			t.Fatal(err)
		}
		shadow, err := r.ExportFixedShadowState()
		if err != nil {
			t.Fatal(err)
		}
		scene.ModelRecovery, scene.FixedShadowState = recovery, &shadow
		next, _ := r13Open(t, scene)
		R42TestObserve(next)
		if err = next.SetView(r.view); err != nil {
			t.Fatal(err)
		}
		serial, info := rt.PoseSerial, rt.Publications[101].Info()
		state, pub := rt.States[101], rt.Publications[101]
		rt.States[101] = state.WarmClone()
		if rt.States[101] != state || rt.Publications[101] != pub {
			t.Fatal("R45暖恢复替换state/publication")
		}
		in := R44TestInput(t, rt, next)
		if err = next.PrepareModelFrame(in); err != nil {
			t.Fatal("R45暖重封", err)
		}
		p := r13Freeze(t, next)
		after, err := R44TestInspectPacket(next, p, rt)
		afterInfo := rt.Publications[101].Info()
		if err != nil || len(after.Draws) != 1 || rt.PoseSerial != serial || afterInfo.VisualKey != info.VisualKey || afterInfo.ClockDigest != info.ClockDigest || afterInfo.LastPoseStamp != info.LastPoseStamp || afterInfo.RibbonTextureSlotDomain != info.RibbonTextureSlotDomain || !reflect.DeepEqual(after.Sorted, before.Sorted) || !reflect.DeepEqual(after.Draws[0].Vertices, before.Draws[0].Vertices) || !reflect.DeepEqual(after.Draws[0].Push, before.Draws[0].Push) || !bytes.Equal(old.Passes[0].Push, oldPush) {
			t.Fatal("R45暖恢复、旧flight或publication漂移", err)
		}
		r30FinishFrame(next, p)
		completeTestFrame(r, old)
		presentTestFrame(r, old)
		receipt := r.Status().LastPresented
		if receipt == nil || receipt.Identity != before.Identity || receipt.RibbonSampleHash != before.RibbonSampleHash || receipt.ModelSampleHash != before.ModelSampleHash {
			t.Fatal("R45旧flight完成/Present身份不同")
		}
		old.Lease.Release()
	})
}
