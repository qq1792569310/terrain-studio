package render

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 七份作者正文与独立A oracle逐字段对应；不从执行结果生成期望。
func R29TestDefaultUVSource(slot int) string {
	writer := `Layer { FilterMode None, Unshaded, static TextureID 1, TVertexAnimId 0, CoordId 0, static Alpha 1, }`
	sphere := `Layer { FilterMode None, Unshaded, SphereEnvMap, static TextureID 0, TVertexAnimId 1, CoordId 17, static Alpha 1, }`
	layers := writer + sphere
	motion := `Sequences 1 { Anim "Stand" { Interval {0,1000}, NonLooping, } }
Bone "Root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }
PivotPoints 1 { {0,0,0}, }
TextureAnims 2 {
 TVertexAnim { Translation 1 { DontInterp, 0:{0.75,0,0}, } }
 TVertexAnim { Translation 1 { DontInterp, 0:{0.25,0,0}, } }
}`
	groups, indices := `Groups 1 1 { Matrices {0}, }`, `VertexGroup {0,0,0,}`
	switch slot {
	case 1:
		layers = `Layer { FilterMode None, Unshaded, SphereEnvMap, static TextureID 0, TVertexAnimId 17, CoordId 17, static Alpha 1, }`
		motion = ""
	case 2:
		layers = `Layer { FilterMode None, Unshaded, static TextureID 0, TVertexAnimId -2, CoordId 4294967295, static Alpha 1, }`
		motion = ""
	case 5:
		layers = strings.Replace(writer, "FilterMode None", "FilterMode Blend", 1) + sphere
	case 6:
		layers = writer + `Layer { FilterMode None, Unshaded, static TextureID 1, TVertexAnimId -1, CoordId 0, static Alpha 0, }` + sphere
	case 7:
		layers = writer + `Layer { FilterMode None, Unshaded, static TextureID 0, TVertexAnimId 1, CoordId 4294967295, static Alpha 1, }`
	}
	if slot == 4 || slot == 6 || slot == 7 {
		groups, indices = `Groups 2 2 { Matrices {0}, Matrices {0}, }`, `VertexGroup {0,1,1,}`
	}
	return fmt.Sprintf(`Version { FormatVersion 800, }
%s
Textures 2 { Bitmap { Image "pattern.blp", } Bitmap { Image "writer.blp", } }
Materials 1 { Material { %s } }
Geoset {
 Vertices 3 { {-96,-96,128}, {96,-96,128}, {0,96,128}, }
 Normals 3 { {0,0,1}, {0,0,1}, {0,0,1}, }
 TVertices 3 { {0.75,0.75}, {0.75,0.75}, {0.75,0.75}, }
 %s Faces 1 3 { Triangles { {0,1,2}, } } %s
 MaterialID 0, MinimumExtent {-96,-96,128}, MaximumExtent {96,96,128},
}`, motion, layers, indices, groups)
}

func r29Asset(t testing.TB, source string, key byte, domain mdx.ClassicMaterialDomain) ModelAsset {
	t.Helper()
	d, err := mdx.CompileClassic([]byte(source), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8}, domain)
	if err != nil {
		t.Fatal("R29作者正文未到受信定义", err)
	}
	a := ModelAsset{Key: AssetKey{key}, SourceKey: LogicalSourceKey{key}, RuntimeSourceKey: LogicalSourceKey{key, 1}, Definition: d}
	for _, q := range d.TextureRequirements() {
		texture := AssetKey{2}
		if q.TextureID == 1 {
			texture = AssetKey{4}
		}
		a.Textures = append(a.Textures, ModelTextureBinding{TextureID: q.TextureID, Texture: texture, SourceKey: LogicalSourceKey(texture), NativeSamplerFlags: 2})
	}
	return a
}

func r29Scene(t testing.TB, source string) InitialScene {
	t.Helper()
	s := testScene(9)
	s.Textures = append(s.Textures, TextureAsset{Key: AssetKey{4}, ModelSampler: true, NativeSamplerFlags: 2, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{20, 180, 30, 255}}}})
	s.Models = []ModelAsset{r29Asset(t, source, 30, mdx.ClassicMaterialGameD3D9)}
	s.Objects[0].Asset, s.Objects[0].ModelSourceKey = s.Models[0].Key, s.Models[0].SourceKey
	return s
}

func r29Open(t *testing.T, source string) (*Renderer, *fakeResources, InitialScene) {
	t.Helper()
	s := r29Scene(t, source)
	r, f := r4Open(t, s)
	R29TestObserveUVBindings(r)
	t.Cleanup(func() {
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	})
	return r, f, s
}

func r29Prepare(t *testing.T, r *Renderer, assets []ModelAsset, frame int32) {
	t.Helper()
	r4Prepare(t, r, r4Times{assets: assets, frame: frame})
}

type R29UVRunFact struct {
	Object       ObjectID
	Layer        uint32
	Geometry, UV rendering.SceneResourceRef
	UVBytes      uint64
	Offsets      [2]uint32
	VertexCount  uint32
	Packed       uint32
	Matrices     [2]mdx.ClassicMatrix48
	Default      bool
}

type R29UVPacketFact struct {
	Runs                          []R29UVRunFact
	SourceUVBytes, DefaultUVBytes uint64
	DefaultBuffers                int
}

type r29BindingObserver struct {
	resourceOwner
	bindings map[rendering.SceneResourceRef]rendering.SceneBindingsDesc
}

func (o *r29BindingObserver) Capabilities() rendering.SceneDeviceCapabilities {
	if c, ok := o.resourceOwner.(interface {
		Capabilities() rendering.SceneDeviceCapabilities
	}); ok {
		return c.Capabilities()
	}
	return rendering.SceneDeviceCapabilities{}
}

func (o *r29BindingObserver) CreateBindings(d rendering.SceneBindingsDesc) (rendering.SceneResourceRef, error) {
	ref, err := o.resourceOwner.CreateBindings(d)
	if err == nil {
		d.Buffers = append([]rendering.SceneBufferBinding(nil), d.Buffers...)
		o.bindings[ref] = d
	}
	return ref, err
}

// 只旁录并原样转发实际FW绑定请求；不替代设备、资源或完成/呈现门。
func R29TestObserveUVBindings(r *Renderer) {
	if _, ok := r.resources.(*r29BindingObserver); !ok {
		r.resources = &r29BindingObserver{resourceOwner: r.resources, bindings: map[rendering.SceneResourceRef]rendering.SceneBindingsDesc{}}
	}
}

// 只读实际packet、绑定目录及冻结上传，供外包GPU主核同一份实际输入。
func R29TestInspectUVPacket(r *Renderer, p rendering.SceneFramePacket) (R29UVPacketFact, error) {
	var out R29UVPacketFact
	if r.modelFrame == nil || len(p.Passes) != 1 {
		return out, ErrConflict
	}
	// UV旁录只计GEOS；完整原生队列中的PRE2、RIBB和water仍由各自消费者执行。
	var executables []modelExecutable
	for _, d := range nativeExecutables(r.modelFrame) {
		if d.geo != nil {
			executables = append(executables, d)
		}
	}
	for _, model := range r.scene.models {
		for i, geo := range model.geosets {
			n := uint64(len(model.data.Geosets[i].Vertices) / 3)
			out.SourceUVBytes += max(uint64(4), uint64(len(geo.uvMax))*n*8)
			if geo.defaultUV.Valid() {
				out.DefaultUVBytes += n * 8
				out.DefaultBuffers++
			}
		}
	}
	for _, run := range p.Passes[0].Runs {
		var found *modelExecutable
		for i := range executables {
			d := &executables[i]
			if d.geo != nil && d.geo.source.gpu.geosets[d.geo.index].geometry == run.Geometry {
				// 相同geometry的多层run按冻结正文的模型顺序匹配。
				if len(out.Runs) < len(executables) {
					found = &executables[len(out.Runs)]
				}
				break
			}
		}
		if found == nil {
			continue
		}
		if found.geo == nil || found.geo.source.gpu.geosets[found.geo.index].geometry != run.Geometry || run.PushBytes != 96 || uint64(run.PushOffset)+96 > uint64(len(p.Passes[0].Push)) {
			return out, ErrConflict
		}
		push := p.Passes[0].Push[run.PushOffset : run.PushOffset+96]
		var key nativeBindingKey
		known := false
		for _, page := range r.modelPages {
			for candidate, ref := range page.bindings {
				if ref == run.Bindings {
					key, known = candidate, true
				}
			}
		}
		if !known {
			return out, ErrConflict
		}
		var data []byte
		for _, u := range p.Uploads {
			if u.Target.Resource == key.data.Resource {
				data = u.Source
			}
		}
		fact := R29UVRunFact{Object: found.geo.object.object.ID, Layer: found.layer.source.ID, Geometry: run.Geometry, UV: key.uv, Packed: binary.LittleEndian.Uint32(push[16:]), Offsets: [2]uint32{binary.LittleEndian.Uint32(push[48:]), binary.LittleEndian.Uint32(push[52:])}, VertexCount: binary.LittleEndian.Uint32(push[56:])}
		geo := found.geo.source.gpu.geosets[found.geo.index]
		fact.Default = key.uv == geo.defaultUV && geo.defaultUV.Valid()
		fact.UVBytes = max(uint64(4), uint64(len(geo.uvMax))*uint64(fact.VertexCount)*8)
		if fact.Default {
			fact.UVBytes = uint64(fact.VertexCount) * 8
		}
		observer, ok := r.resources.(*r29BindingObserver)
		if !ok {
			return out, ErrConflict
		}
		desc, ok := observer.bindings[run.Bindings]
		if !ok {
			return out, ErrConflict
		}
		uvBindings := 0
		for _, b := range desc.Buffers {
			if b.Binding == 6 {
				uvBindings++
				if b.Range.Resource != fact.UV || b.Range.Offset != 0 || b.Range.Bytes != fact.UVBytes {
					return out, ErrConflict
				}
			}
		}
		if uvBindings != 1 {
			return out, ErrConflict
		}
		for stage := range fact.Matrices {
			at := uint64(binary.LittleEndian.Uint32(push[8+stage*4:])) * 4
			if at+48 > uint64(len(data)) {
				return out, ErrConflict
			}
			for j := range fact.Matrices[stage] {
				fact.Matrices[stage][j] = math.Float32frombits(binary.LittleEndian.Uint32(data[int(at)+j*4:]))
			}
		}
		out.Runs = append(out.Runs, fact)
	}
	if len(out.Runs) != len(executables) {
		return out, ErrConflict
	}
	return out, nil
}

func r29AssertDraws(t *testing.T, r *Renderer, want []mdx.ClassicMatrix48, defaults []bool) {
	t.Helper()
	p, err := r.CaptureSceneFrame(engine.RenderFrame{Width: int32(r.view.Width), Height: int32(r.view.Height)})
	if err != nil || len(p) != 1 {
		t.Fatal("R29正式packet未建立", err)
	}
	defer p[0].Lease.Release()
	facts, err := R29TestInspectUVPacket(r, p[0])
	if err != nil || len(facts.Runs) != len(want) {
		t.Fatal("R29实际run数量", err, len(facts.Runs), len(want))
	}
	for i, draw := range facts.Runs {
		if draw.Matrices[0] != want[i] || draw.Matrices[1] != (mdx.ClassicMatrix48{0: 1, 4: 1, 8: 1}) || draw.Default != defaults[i] || draw.UVBytes != 24 || draw.VertexCount != 3 || draw.Offsets != ([2]uint32{}) {
			t.Fatalf("R29实际绑定/矩阵不同 run%d=%+v want=%v default=%t", i, draw, want[i], defaults[i])
		}
	}
}

func r29Recover(t *testing.T, r *Renderer, input InitialScene) *Renderer {
	t.Helper()
	var err error
	input.ModelRecovery, err = r.ExportModelState()
	if err != nil {
		t.Fatal(err)
	}
	shadow, err := r.ExportFixedShadowState()
	if err != nil {
		t.Fatal(err)
	}
	input.FixedShadowState = &shadow
	next, _ := r4Open(t, input)
	R29TestObserveUVBindings(next)
	t.Cleanup(func() {
		if err := next.Close(); err != nil {
			t.Error(err)
		}
	})
	return next
}

func r29DomainDeclarations(t *testing.T, order []int) InitialScene {
	t.Helper()
	body := strings.ReplaceAll(R29TestDefaultUVSource(4), "SphereEnvMap,", "")
	body = strings.ReplaceAll(body, "CoordId 17", "CoordId 0")
	s := r29Scene(t, body)
	s.Models, s.Objects = nil, nil
	for _, index := range order {
		domain := mdx.ClassicMaterialLegacy
		if index >= 2 {
			domain = mdx.ClassicMaterialGameD3D9
		}
		a := r29Asset(t, body, byte(40+index), domain)
		legacy := LogicalSourceKey{byte(70 + index%2)}
		a.SourceKey, a.RuntimeSourceKey = legacy, LogicalSourceKey{90}
		if domain == mdx.ClassicMaterialGameD3D9 {
			a.SourceKey = GameClassicMaterialSourceKey(legacy)
		}
		s.Models = append(s.Models, a)
		s.Objects = append(s.Objects, Object{ID: ObjectID{Slot: uint32(index + 1), Generation: 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance()})
	}
	return s
}

func TestR29GameDefaultUVTextureMatrixEntriesAndSnapshots(t *testing.T) {
	identity := mdx.ClassicMatrix48{0: 1, 4: 1, 8: 1}
	ta := mdx.ClassicMatrix48{0: 1, 4: 1, 8: 1, 9: .75}
	t.Run("sphere_fmt2_default", func(t *testing.T) {
		r, f, s := r29Open(t, R29TestDefaultUVSource(1))
		r29Prepare(t, r, s.Models, 0)
		r29AssertDraws(t, r, []mdx.ClassicMatrix48{identity}, []bool{true})
		g := r.scene.models[s.Models[0].Key].geosets[0]
		if !g.defaultUV.Valid() || g.defaultUV == g.uv || !bytes.Equal(f.initial[g.defaultUV], make([]byte, 24)) || len(f.initial[g.uv]) != 24 {
			t.Fatal("默认完整零套或原UV未独立")
		}
		if unsafe.Sizeof(g) != 120 || unsafe.Offsetof(g.draws) != 48 || unsafe.Offsetof(g.uvMax) != 96 {
			t.Fatal("同尺寸120B布局改变", unsafe.Sizeof(g))
		}
	})
	t.Run("sphere_fmt0_default", func(t *testing.T) {
		source := strings.Replace(R29TestDefaultUVSource(1), "CoordId 17", "CoordId 4294967295", 1)
		r, _, s := r29Open(t, source)
		r29Prepare(t, r, s.Models, 0)
		r29AssertDraws(t, r, []mdx.ClassicMatrix48{identity}, []bool{true})
	})
	t.Run("nonsphere_fmt0_default", func(t *testing.T) {
		r, _, s := r29Open(t, R29TestDefaultUVSource(2))
		r29Prepare(t, r, s.Models, 0)
		r29AssertDraws(t, r, []mdx.ClassicMatrix48{identity}, []bool{true})
	})
	t.Run("default_own_reference_ignored", func(t *testing.T) {
		for _, id := range []string{"-2147483648", "2147483647", "0"} {
			source := strings.Replace(R29TestDefaultUVSource(1), "TVertexAnimId 17", "TVertexAnimId "+id, 1)
			r, _, s := r29Open(t, source)
			r29Prepare(t, r, s.Models, 0)
			r29AssertDraws(t, r, []mdx.ClassicMatrix48{identity}, []bool{true})
		}
	})
	t.Run("rigid20_entry_reset", func(t *testing.T) {
		r, _, s := r29Open(t, R29TestDefaultUVSource(3))
		r29Prepare(t, r, s.Models, 0)
		if len(r.modelFrame.q20) != 2 || r.modelFrame.geos[0].state.SkinMode != mdx.ClassicRigidWorld {
			t.Fatal("未达刚体两个20B entry")
		}
		r29AssertDraws(t, r, []mdx.ClassicMatrix48{ta, identity}, []bool{false, true})
	})
	t.Run("groups20_inherit", func(t *testing.T) {
		r, _, s := r29Open(t, R29TestDefaultUVSource(4))
		r29Prepare(t, r, s.Models, 0)
		if len(r.modelFrame.q20) != 1 || r.modelFrame.q20[0].words[1]&3 != 3 {
			t.Fatal("未达flags3整个GEOS")
		}
		r29AssertDraws(t, r, []mdx.ClassicMatrix48{ta, ta}, []bool{false, true})
	})
	t.Run("transparent24_inherit", func(t *testing.T) {
		r, _, s := r29Open(t, R29TestDefaultUVSource(5))
		r29Prepare(t, r, s.Models, 0)
		if len(r.modelFrame.q24) != 1 || r.modelFrame.q24[0].words[0] != 0 {
			t.Fatal("未达24B kind0")
		}
		r29AssertDraws(t, r, []mdx.ClassicMatrix48{ta, ta}, []bool{false, true})
	})
	t.Run("hidden_layer_no_write", func(t *testing.T) {
		source := strings.Replace(R29TestDefaultUVSource(4), "static Alpha 1", "static Alpha 0", 1)
		r, _, s := r29Open(t, source)
		r29Prepare(t, r, s.Models, 0)
		r29AssertDraws(t, r, []mdx.ClassicMatrix48{identity}, []bool{true})
	})
	t.Run("hidden_layer_no_clear", func(t *testing.T) {
		r, _, s := r29Open(t, R29TestDefaultUVSource(6))
		r29Prepare(t, r, s.Models, 0)
		r29AssertDraws(t, r, []mdx.ClassicMatrix48{ta, ta}, []bool{false, true})
	})
	t.Run("geos_entry_reset", func(t *testing.T) {
		source := R29TestDefaultUVSource(4)
		at := strings.Index(source, "Geoset {")
		geo := source[at:]
		material := strings.Index(source, "Materials 1")
		source = source[:material] + `Materials 2 { Material { Layer { FilterMode None, Unshaded, static TextureID 0, TVertexAnimId 0, CoordId 0, static Alpha 1, } } Material { Layer { FilterMode None, Unshaded, SphereEnvMap, static TextureID 1, TVertexAnimId 1, CoordId 17, static Alpha 1, } } }` + geo + strings.Replace(geo, "MaterialID 0", "MaterialID 1", 1)
		r, _, s := r29Open(t, source)
		r29Prepare(t, r, s.Models, 0)
		if len(r.modelFrame.geos) != 2 {
			t.Fatal("两个作者GEOS未达")
		}
		r29AssertDraws(t, r, []mdx.ClassicMatrix48{ta, identity}, []bool{false, true})
		if r.modelFrame.geos[1].layers[0].draw.matrix[0] != identity {
			t.Fatal("快照预执行了跨GEOS矩阵状态")
		}
	})
	t.Run("optimized_shared_first_input", func(t *testing.T) {
		source := strings.ReplaceAll(R29TestDefaultUVSource(4), "SphereEnvMap,", "")
		source = strings.ReplaceAll(source, "CoordId 17", "CoordId 0")
		r, _, s := r29Open(t, source)
		r29Prepare(t, r, s.Models, 0)
		if !sharedLayerInputs(r.modelFrame.geos[0]) {
			t.Fatal("未达共享UV优化")
		}
		r29AssertDraws(t, r, []mdx.ClassicMatrix48{ta, ta}, []bool{false, false})
		// 原Coord不同的两个默认层仍走同一有效selector；own TXAN均不写，D只按GEOS计一次。
		nulls := strings.Replace(R29TestDefaultUVSource(4), "static TextureID 1, TVertexAnimId 0, CoordId 0", "SphereEnvMap, static TextureID 1, TVertexAnimId -2, CoordId 99", 1)
		nr, _, ns := r29Open(t, nulls)
		r29Prepare(t, nr, ns.Models, 0)
		if !sharedLayerInputs(nr.modelFrame.geos[0]) || ns.Models[0].Definition.Info().DefaultUVBytes != 24 {
			t.Fatal("默认输入按raw Coord分裂或多层重复计D")
		}
		r29AssertDraws(t, nr, []mdx.ClassicMatrix48{identity, identity}, []bool{true, true})
	})
	t.Run("optimized_final_zero", func(t *testing.T) {
		for _, transparent := range []bool{false, true} {
			source := strings.ReplaceAll(R29TestDefaultUVSource(4), "SphereEnvMap,", "")
			source = strings.ReplaceAll(source, "CoordId 17", "CoordId 0")
			source = strings.ReplaceAll(source, "static Alpha 1", "static Alpha 0.0078125")
			source += `GeosetAnim { GeosetId 0, static Alpha 0.0078125, }`
			if transparent {
				source = strings.Replace(source, "FilterMode None", "FilterMode Blend", 1)
			}
			r, _, s := r29Open(t, source)
			r29Prepare(t, r, s.Models, 0)
			g := r.modelFrame.geos[0]
			if g.state.PackedBGRA>>24 != 1 || g.layers[0].visibility != 1 || g.layers[0].draw.packed>>24 != 0 {
				t.Fatal("原始两byte1/最终0未建立")
			}
			want := []mdx.ClassicMatrix48{ta, ta}
			defaults := []bool{false, false}
			if transparent {
				want = nil
				defaults = nil
			}
			r29AssertDraws(t, r, want, defaults)
		}
	})
	t.Run("mixed_final_zero_still_actions", func(t *testing.T) {
		source := strings.ReplaceAll(R29TestDefaultUVSource(5), "static Alpha 1", "static Alpha 0.0078125") + `GeosetAnim { GeosetId 0, static Alpha 0.0078125, }`
		r, _, s := r29Open(t, source)
		r29Prepare(t, r, s.Models, 0)
		g := r.modelFrame.geos[0]
		if sharedLayerInputs(g) || g.state.PackedBGRA>>24 != 1 || g.layers[0].visibility != 1 || g.layers[0].draw.packed>>24 != 0 {
			t.Fatal("未达A180原始非零/最终0")
		}
		r29AssertDraws(t, r, []mdx.ClassicMatrix48{ta, ta}, []bool{false, true})
	})
	t.Run("default_buffer_future_visibility", func(t *testing.T) {
		source := strings.Replace(R29TestDefaultUVSource(4), "TVertexAnimId 1, CoordId 17, static Alpha 1", "TVertexAnimId 1, CoordId 17, Alpha 2 { DontInterp, 0:0, 500:1, }", 1)
		r, f, s := r29Open(t, source)
		g := r.scene.models[s.Models[0].Key].geosets[0]
		if len(f.initial[g.defaultUV]) != 24 || s.Models[0].Definition.Info().DefaultUVBytes != 24 {
			t.Fatal("冷隐藏的未来默认层漏登记")
		}
		r29Prepare(t, r, s.Models, 0)
		r29AssertDraws(t, r, []mdx.ClassicMatrix48{ta}, []bool{false})
		r29Prepare(t, r, s.Models, 500)
		r29AssertDraws(t, r, []mdx.ClassicMatrix48{ta, ta}, []bool{false, true})
		if len(f.initial[g.defaultUV]) != 24 {
			t.Fatal("暖可见更换了静态buffer")
		}
	})
	t.Run("warm_snapshot_immutable", func(t *testing.T) {
		r, _, s := r29Open(t, R29TestDefaultUVSource(6))
		r29Prepare(t, r, s.Models, 0)
		old := r.modelFrame
		body := old.geos[0].layers[2].draw
		hash := old.hash
		r29AssertDraws(t, r, []mdx.ClassicMatrix48{ta, ta}, []bool{false, true})
		r29Prepare(t, r, s.Models, 0)
		if r.Status().Models.ReusedSnapshots != 1 || old.hash != hash || old.geos[0].layers[2].draw != body || body.matrix[0] != identity {
			t.Fatal("真实entry动作污染可复用旧快照")
		}
		r29AssertDraws(t, r, []mdx.ClassicMatrix48{ta, ta}, []bool{false, true})
	})
	t.Run("recovery_full_identity", func(t *testing.T) {
		r, _, s := r29Open(t, R29TestDefaultUVSource(7))
		r29Prepare(t, r, s.Models, 0)
		next := r29Recover(t, r, s)
		r29Prepare(t, next, s.Models, 0)
		r29AssertDraws(t, next, []mdx.ClassicMatrix48{ta, ta}, []bool{false, true})
		bad := s
		bad.Models = append([]ModelAsset(nil), s.Models...)
		normal := strings.ReplaceAll(R29TestDefaultUVSource(7), "CoordId 4294967295", "CoordId 0")
		bad.Models[0].Definition = r29Asset(t, normal, 30, mdx.ClassicMaterialLegacy).Definition
		cp, e := r.ExportModelState()
		if e != nil {
			t.Fatal(e)
		}
		bad.ModelRecovery = cp
		sh, e := r.ExportFixedShadowState()
		if e != nil {
			t.Fatal(e)
		}
		bad.FixedShadowState = &sh
		f := newFakeResources()
		rr := newRenderer(f, 991)
		rr.camera = f.ref()
		defer rr.Close()
		if e = rr.SetView(testView()); e != nil {
			t.Fatal(e)
		}
		if e = rr.Open(bad); !errors.Is(e, ErrConflict) {
			t.Fatal("异FullKey的恢复未拒", e)
		}
	})
	t.Run("joint_shared_source_domains", func(t *testing.T) {
		body := []byte(r16Source(true, true, 1))
		legacy := R16TestAsset(t, body, mdx.ClassicTextMDL, 100, true, true)
		game := legacy
		game.Key = AssetKey{101}
		game.SourceKey = GameClassicMaterialSourceKey(legacy.SourceKey)
		game.Definition = r29Asset(t, string(body), 101, mdx.ClassicMaterialGameD3D9).Definition
		if game.Definition.Info().Key == legacy.Definition.Info().Key || game.Definition.Info().SharedKey != legacy.Definition.Info().SharedKey {
			t.Fatal("全Key/共同Key未分域")
		}
		if e := validateModelSamplers([]ModelAsset{legacy, game}, testScene(9).Textures); e != nil {
			t.Fatal("同物理效果联合定义不能跨材质域", e)
		}
	})
	t.Run("joint_presence_and_foreign_reject", func(t *testing.T) {
		body := []byte(r16Source(true, true, 1))
		a := R16TestAsset(t, body, mdx.ClassicTextMDL, 100, true, true)
		b := a
		b.Key = AssetKey{101}
		b.SourceKey = LogicalSourceKey{101}
		b.Definition = nil
		if e := validateModelSamplers([]ModelAsset{a, b}, testScene(9).Textures); !errors.Is(e, ErrConflict) {
			t.Fatal("共同源丢classic存在性未拒", e)
		}
		b = a
		b.Key = AssetKey{101}
		b.SourceKey = LogicalSourceKey{101}
		changed := strings.Replace(string(body), "{-32,-32,128}", "{-31,-32,128}", 1)
		b.Definition = r29Asset(t, changed, 101, mdx.ClassicMaterialGameD3D9).Definition
		if e := validateModelSamplers([]ModelAsset{a, b}, testScene(9).Textures); !errors.Is(e, ErrConflict) {
			t.Fatal("异SharedKey未拒", e)
		}
		b = a
		b.Key = AssetKey{101}
		b.SourceKey = LogicalSourceKey{101}
		b.PRE2 = nil
		b.PRE2Textures = nil
		if e := validateModelSamplers([]ModelAsset{a, b}, testScene(9).Textures); !errors.Is(e, ErrConflict) {
			t.Fatal("共同源丢PRE2存在性未拒", e)
		}
	})
	t.Run("source_geometry_domain_pairing", func(t *testing.T) {
		s := r29DomainDeclarations(t, []int{0, 2})
		r, _ := r4Open(t, s)
		defer r.Close()
		a, b := r.scene.modelTokens.geos[s.Models[0].SourceKey], r.scene.modelTokens.geos[s.Models[1].SourceKey]
		if len(a) != 1 || !reflect.DeepEqual(a, b) || &a[0] == &b[0] || cap(a) != len(a) || cap(b) != len(b) {
			t.Fatal("跨域物理GEOS未独立目录同值", a, b)
		}
		if r.scene.models[s.Models[0].Key] == r.scene.models[s.Models[1].Key] || r.scene.modelTokens.descriptors[s.Models[0].SourceKey][0] == r.scene.modelTokens.descriptors[s.Models[1].SourceKey][0] {
			t.Fatal("错误共享GPU正文或材质descriptor")
		}
		r29Prepare(t, r, s.Models, 0)
	})
	t.Run("source_geometry_interleaved_declarations", func(t *testing.T) {
		for _, order := range [][]int{{0, 1, 2, 3}, {2, 1, 0, 3}} {
			s := r29DomainDeclarations(t, order)
			r, _ := r4Open(t, s)
			defer r.Close()
			a, b := r.scene.modelTokens.geos[LogicalSourceKey{70}], r.scene.modelTokens.geos[LogicalSourceKey{71}]
			ga, gb := r.scene.modelTokens.geos[GameClassicMaterialSourceKey(LogicalSourceKey{70})], r.scene.modelTokens.geos[GameClassicMaterialSourceKey(LogicalSourceKey{71})]
			if !reflect.DeepEqual(a, ga) || !reflect.DeepEqual(b, gb) || a[0] == b[0] {
				t.Fatal("原/替换声明交错配错", a, b, ga, gb)
			}
			r29Prepare(t, r, s.Models, 0)
			for _, x := range r.modelFrame.q20 {
				for _, y := range r.modelFrame.q20 {
					if x.sourceGeo == y.sourceGeo {
						continue
					}
					if (compare20(x, y) < 0) != (x.sourceGeo < y.sourceGeo) {
						t.Fatal("多层CRT源几何序关系改变")
					}
				}
			}
		}
	})
	t.Run("source_geometry_nonmatches", func(t *testing.T) {
		for _, kind := range []int{0, 1, 2} {
			s := r29DomainDeclarations(t, []int{0, 2})
			switch kind {
			case 0:
				s.Models[1].RuntimeSourceKey = LogicalSourceKey{91}
			case 1:
				s.Models[1].SourceKey = GameClassicMaterialSourceKey(LogicalSourceKey{88})
			case 2:
				body := strings.ReplaceAll(R29TestDefaultUVSource(4), "SphereEnvMap,", "")
				body = strings.ReplaceAll(body, "CoordId 17", "CoordId 0")
				body = strings.Replace(body, "{-96,-96,128}", "{-95,-96,128}", 1)
				s.Models[1].Definition = r29Asset(t, body, 42, mdx.ClassicMaterialGameD3D9).Definition
			}
			s.Objects[1].ModelSourceKey = s.Models[1].SourceKey
			r, _ := r4Open(t, s)
			defer r.Close()
			if r.scene.modelTokens.geos[s.Models[0].SourceKey][0] == r.scene.modelTokens.geos[s.Models[1].SourceKey][0] {
				t.Fatal("不充分身份仍alias", kind)
			}
		}
		s := r29DomainDeclarations(t, []int{0, 2})
		r, _ := r4Open(t, s)
		defer r.Close()
		p := r.scene.modelSources[sourceID(s.Objects[0])]
		g := r.scene.modelSources[sourceID(s.Objects[1])]
		tokens := newModelTokens()
		tokens.next = 10
		tokens.geos[p.asset.SourceKey] = []uint32{1, 2}
		if _, e := tokens.pairedSourceGeos(g, r.scene.modelSources); !errors.Is(e, ErrConflict) {
			t.Fatal("损坏配对目录未拒", e)
		}
		foreign, gpu := *p, *p.gpu
		gpu.data = p.gpu.definition.ExportGeometry()
		gpu.data.Geosets[0].ID = 99
		foreign.gpu = &gpu
		tokens.geos[p.asset.SourceKey] = []uint32{1}
		if _, e := tokens.pairedSourceGeos(g, map[modelSourceID]*modelSourceGPU{{p.asset.Key, p.asset.SourceKey}: &foreign}); !errors.Is(e, ErrConflict) {
			t.Fatal("相同规模但异GEOS身份仍alias", e)
		}
	})
	t.Run("source_geometry_recovery", func(t *testing.T) {
		s := r29DomainDeclarations(t, []int{0, 1, 3, 2})
		r, _ := r4Open(t, s)
		defer r.Close()
		r29Prepare(t, r, s.Models, 0)
		next := r29Recover(t, r, s)
		if !reflect.DeepEqual(r.scene.modelTokens, next.scene.modelTokens) {
			t.Fatal("恢复重排token或丢跨域等价")
		}
		r29Prepare(t, next, s.Models, 0)
		for k, a := range r.scene.modelTokens.geos {
			b := next.scene.modelTokens.geos[k]
			if len(a) > 0 && &a[0] == &b[0] {
				t.Fatal("恢复借用了原token切片")
			}
		}
	})
	t.Run("default_uv_quote_owned_and_work", r29DefaultUVQuote)
	t.Run("default_uv_limits_overflow", func(t *testing.T) {
		for _, construction := range []bool{false, true} {
			var b terrainByteBudget
			addDefaultUVBudget(&b, mdx.ClassicDefinitionInfo{DefaultUVBytes: math.MaxUint64, GeosetCount: 1}, construction)
			if !errors.Is(b.err, ErrInvalidInput) {
				t.Fatal("默认UV乘加溢出未拒", b)
			}
		}
		var at, over terrainByteBudget
		at.add(cliff.InstanceBudgetBytes, 1)
		if e := at.check("R29额度等号"); e != nil {
			t.Fatal(e)
		}
		over = at
		addDefaultUVBudget(&over, mdx.ClassicDefinitionInfo{DefaultUVBytes: 24, GeosetCount: 1}, true)
		if !errors.Is(over.check("R29新增资源越界"), ErrUnsupported) {
			t.Fatal("默认UV新增峰值越过额度未拒")
		}
		var zero terrainByteBudget
		addDefaultUVBudget(&zero, mdx.ClassicDefinitionInfo{GeosetCount: math.MaxUint32}, true)
		if zero.bytes != 0 || zero.err != nil {
			t.Fatal("D0虚增资源头")
		}
		r29CheckStorageLimit(t)
	})
}

func r29DefaultUVQuote(t *testing.T) {
	r29FWDefaultUVLayout(t)
	_, base, _ := R11TestFixture(t, 1, nil)
	defaultSource := R29TestDefaultUVSource(2)
	with := r29Scene(t, defaultSource)
	// RetainedBytes含源长度；以合法空白补齐数值字段，保持完整源计费相等。
	normalSource := strings.Replace(defaultSource, "CoordId 4294967295", "CoordId "+strings.Repeat(" ", 9)+"0", 1)
	normalSource = strings.ReplaceAll(normalSource, "TVertexAnimId -2", "TVertexAnimId -1")
	if len(normalSource) != len(defaultSource) {
		t.Fatal("预算对照源长度不等")
	}
	normal := r29Scene(t, normalSource)
	for _, target := range []*InitialScene{&with, &normal} {
		target.DocID, target.Revision, target.ModelState = base.DocID, base.Revision, base.ModelState
		target.Terrain, target.NativePoints, target.GroundProfile, target.Ground, target.Textures = base.Terrain, base.NativePoints, base.GroundProfile, base.Ground, append(append([]TextureAsset(nil), base.Textures...), target.Textures[1:]...)
		target.Cliffs, target.Blight, target.TerrainMaterials = base.Cliffs, base.Blight, base.TerrainMaterials
	}
	// 两场只改等长标量UV字段，定义图/CP规模相同，新增资源信用应恰为P。
	if with.Models[0].Definition.Info().RetainedBytes != normal.Models[0].Definition.Info().RetainedBytes {
		t.Fatal("预算对照定义规模不等")
	}
	u, p := uint64(2*24+2048), uint64(3*24+2048)
	for _, duplicate := range []bool{false, true} {
		a, b := with, normal
		if duplicate {
			a.Models = append(append([]ModelAsset(nil), with.Models...), with.Models[0])
			b.Models = append(append([]ModelAsset(nil), normal.Models...), normal.Models[0])
			a.Models[1].SourceKey = LogicalSourceKey{120}
			b.Models[1].SourceKey = LogicalSourceKey{120}
		}
		qa, e := QuoteColdTerrainRecovery(a)
		if e != nil {
			t.Fatal(e)
		}
		qb, e := QuoteColdTerrainRecovery(b)
		if e != nil {
			t.Fatal(e)
		}
		if qa.RecoveryRetainedBytes != qb.RecoveryRetainedBytes || qa.RecoveryPeakBytes-qb.RecoveryPeakBytes != p {
			t.Fatal("冷CP误计U/同Asset重复计P", duplicate, qa, qb)
		}
		r29DefaultUVWarmQuote(t, a, b, u, p)
	}
}

func r29DefaultUVWarmQuote(t *testing.T, with, normal InitialScene, u, p uint64) {
	t.Helper()
	r, _ := r4Open(t, with)
	defer r.Close()
	n, _ := r4Open(t, normal)
	defer n.Close()
	if n.scene.models[normal.Models[0].Key].geosets[0].defaultUV.Valid() || len(n.scene.models[normal.Models[0].Key].geosets[0].uvMax) != 1 {
		t.Fatal("D0仍分配默认资源或扩作者UV目录")
	}
	if len(r.scene.models) != 1 || len(r.scene.modelSources) != len(with.Models) {
		t.Fatal("暖默认资源未按Asset去重/逻辑来源丢失")
	}
	for _, withFrame := range []bool{false, true} {
		a, e := r.terrainAuxiliaryBytes(withFrame)
		if e != nil {
			t.Fatal(e)
		}
		b, e := n.terrainAuxiliaryBytes(withFrame)
		if e != nil {
			t.Fatal(e)
		}
		if a-b != u {
			t.Fatal("暖当前owner U错误", withFrame, a, b)
		}
	}
	a, e := r.terrainRecoveryOpenWorkspace()
	if e != nil {
		t.Fatal(e)
	}
	b, e := n.terrainRecoveryOpenWorkspace()
	if e != nil {
		t.Fatal(e)
	}
	if a-b != p {
		t.Fatal("暖Open基数U又加整P而重复计", a, b)
	}
	qa, e := r.QuoteTerrainRecovery()
	if e != nil {
		t.Fatal(e)
	}
	qb, e := n.QuoteTerrainRecovery()
	if e != nil {
		t.Fatal(e)
	}
	if qa.TerrainOwnedBytes-qb.TerrainOwnedBytes != u || qa.RecoveryRetainedBytes != qb.RecoveryRetainedBytes {
		t.Fatal("暖旧owner/CP信用分域错误", qa, qb)
	}
}

// 只沿真实字段类型读布局，不创建设备、不读取私有值，也不解引用unsafe指针。
func r29FWDefaultUVLayout(t *testing.T) {
	t.Helper()
	field := func(typ reflect.Type, name string) reflect.Type {
		t.Helper()
		value, ok := typ.FieldByName(name)
		if !ok {
			t.Fatalf("FW实际类型%s缺字段%s", typ, name)
		}
		return value.Type
	}
	directory := field(reflect.TypeOf(rendering.GPUDevice{}), "sceneResources")
	if directory.Kind() != reflect.Pointer {
		t.Fatal("FW设备目录不是指针类型", directory)
	}
	directory = directory.Elem()
	entries := field(directory, "entries")
	if entries.Kind() != reflect.Slice || entries.Elem().Kind() != reflect.Pointer {
		t.Fatal("FW实际entries类型不符", entries)
	}
	resource := entries.Elem().Elem()
	bufferPointer := field(resource, "buffer")
	if bufferPointer.Kind() != reflect.Pointer {
		t.Fatal("FW实际buffer不是指针", bufferPointer)
	}
	buffer := bufferPointer.Elem()
	allocations := field(buffer, "allocations")
	flights := field(directory, "flights")
	if allocations.Kind() != reflect.Array || flights.Kind() != reflect.Array || allocations.Len() != 10 || flights.Len() != 10 {
		t.Fatal("FW实际最大flight不是冻结10", allocations, flights)
	}
	allocation := allocations.Elem()
	ref, desc := reflect.TypeOf(rendering.SceneResourceRef{}), reflect.TypeOf(rendering.SceneBufferDesc{})
	if resource.Size() != 152 || buffer.Size() != 648 || allocation.Size() != 32 || ref.Size() != 16 || desc.Size() != 16 || field(allocation, "buffer").Size() != 8 || field(allocation, "memory").Size() != 8 {
		t.Fatalf("FW默认UV头报价布局漂移：resource=%d buffer=%d allocation=%d ref=%d desc=%d", resource.Size(), buffer.Size(), allocation.Size(), ref.Size(), desc.Size())
	}
	t.Logf("FW真实类型只读布局：sceneResource=%d sceneBuffer=%d allocation=%d Ref=%d Desc=%d maxFrames=%d；新增每GEOS头信用2048B", resource.Size(), buffer.Size(), allocation.Size(), ref.Size(), desc.Size(), allocations.Len())
}

type r29LimitedResources struct {
	*fakeResources
	limit        uint32
	descriptions map[rendering.SceneResourceRef]rendering.SceneBufferDesc
}

func (f *r29LimitedResources) Capabilities() rendering.SceneDeviceCapabilities {
	return rendering.SceneDeviceCapabilities{MaxStorageBufferRange: f.limit}
}
func (f *r29LimitedResources) CreateBufferInitialized(d rendering.SceneBufferDesc, data []byte) (rendering.SceneResourceRef, error) {
	ref, e := f.fakeResources.CreateBufferInitialized(d, data)
	if e == nil {
		f.descriptions[ref] = d
	}
	return ref, e
}
func r29CheckStorageLimit(t *testing.T) {
	t.Helper()
	for _, limit := range []uint32{23, 24} {
		f := &r29LimitedResources{newFakeResources(), limit, map[rendering.SceneResourceRef]rendering.SceneBufferDesc{}}
		r := newRenderer(f, 1991)
		r.camera = f.ref()
		if e := r.SetView(testView()); e != nil {
			t.Fatal(e)
		}
		s := r29Scene(t, R29TestDefaultUVSource(1))
		e := r.Open(s)
		if limit == 23 {
			if !errors.Is(e, ErrUnsupported) || r.scene != nil {
				t.Fatal("默认完整套超设备门仍发布", e)
			}
		} else {
			if e != nil {
				t.Fatal(e)
			}
			geo := r.scene.models[s.Models[0].Key].geosets[0]
			d := f.descriptions[geo.defaultUV]
			if d.Bytes != 24 || d.PerFlight || d.HostVisible || d.Usage != (rendering.SceneBufferStorage|rendering.SceneBufferTransferTarget) || len(f.initial[geo.defaultUV]) != 24 || cap(f.initial[geo.defaultUV]) > 48 {
				t.Fatal("实际默认buf/cap/flags越冻结上界", d)
			}
		}
		if e := r.Close(); e != nil {
			t.Fatal(e)
		}
	}
}

// 冷三CP报价每多一个同模型对象只多一份sampler私有scratch，不再按整份模型RetainedBytes重复计。
func TestBigmapColdRecoveryQuotesOneSamplerPerObject(t *testing.T) {
	_, base, _ := R11TestFixture(t, 1, nil)
	one := r29Scene(t, R29TestDefaultUVSource(2))
	one.DocID, one.Revision, one.ModelState = base.DocID, base.Revision, base.ModelState
	one.Terrain, one.NativePoints, one.GroundProfile, one.Ground, one.Textures = base.Terrain, base.NativePoints, base.GroundProfile, base.Ground, append(append([]TextureAsset(nil), base.Textures...), one.Textures[1:]...)
	one.Cliffs, one.Blight, one.TerrainMaterials = base.Cliffs, base.Blight, base.TerrainMaterials
	two := one
	extra := one.Objects[0]
	extra.ID = ObjectID{Slot: 4096, Generation: 1}
	two.Objects = append(append([]Object(nil), one.Objects...), extra)
	a, e := QuoteColdTerrainRecovery(one)
	if e != nil {
		t.Fatal(e)
	}
	b, e := QuoteColdTerrainRecovery(two)
	if e != nil {
		t.Fatal(e)
	}
	d := one.Models[0].Definition
	i := d.Info()
	held := 2*(uint64(unsafe.Sizeof(Object{}))+uint64(unsafe.Sizeof(recoveredModelInstance{}))) + (uint64(i.GeosetCount)+uint64(i.LayerCount))*4
	work := 2*d.SamplerBytes() + uint64(unsafe.Sizeof(objectGPU{}))*4 + 256
	if b.RecoveryRetainedBytes-a.RecoveryRetainedBytes != held || b.RecoveryPeakBytes-a.RecoveryPeakBytes != 3*held+work || 2*d.SamplerBytes() >= i.RetainedBytes {
		t.Fatal("每对象冷构造额外峰值不是一份sampler", a, b, d.SamplerBytes(), i.RetainedBytes)
	}
}
