package render

import (
	"encoding/binary"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering/gpu_enums"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR13PRE2MaterialsAndBindingIdentity(t *testing.T) {
	for mode, name := range []string{"Blend", "Additive", "Modulate", "Modulate2x", "AlphaKey"} {
		t.Run(name, func(t *testing.T) {
			s := testScene(9)
			a := r13Asset(t, false)
			source := `Version {FormatVersion 800,} Textures 1 {Bitmap {Image "r13.blp",}}` + r13EmitterMDL(0, "Unshaded, ModelSpace,", name, 48, 0) + `PivotPoints 1 {{0,0,0},}`
			d, err := mdx.CompilePRE2([]byte(source), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
			if err != nil {
				t.Fatal(err)
			}
			a.PRE2 = d
			s.Models = []ModelAsset{a}
			s.Objects = []Object{{ID: ObjectID{1, 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance()}}
			rt := R13TestRuntimeFor(t, s.DocID, []ModelAsset{a}, []uint64{101})
			rt.Publish(t, 101, identity(), .25, 0)
			r, f := r13Open(t, s)
			r13Prepare(t, r, rt)
			p := r13Freeze(t, r)
			page := p.Lease.(*modelPageLease).page
			gx := []uint32{2, 3, 4, 5, 1}[mode]
			disable := []uint32{9, 11, 11, 11, 1}[mode]
			actual := r.modelFrame.pre2.draws[0]
			if actual.descriptor[0] != disable || actual.descriptor[5] != gx {
				t.Fatal("原五项filter/Gx映射", actual.descriptor)
			}
			key := nativePipelineKey{flags: 31 &^ disable, blend: gx, topology: mdx.PrimitiveTriangles}
			pipeline, ok := r.target.pre2Pipelines[key]
			if !ok {
				t.Fatal("实际PRE2管线未登记", key)
			}
			settings := f.pipelines[len(f.pipelines)-1].Pipeline
			if settings.DepthStencil.DepthWriteEnable != (key.flags&8 != 0) || settings.DepthStencil.DepthCompareOp != gpu_enums.CompareOpLessOrEqual || settings.Rasterization.CullMode != gpu_enums.CullModeBackBit || settings.Rasterization.FrontFace != gpu_enums.FrontFaceCounterClockwise {
				t.Fatal("原depth/cull位未消费", settings)
			}
			blend := settings.ColorBlendAttachments[0]
			wantSrc := []gpu_enums.BlendFactor{gpu_enums.BlendFactorSrcAlpha, gpu_enums.BlendFactorSrcAlpha, gpu_enums.BlendFactorDstColor, gpu_enums.BlendFactorDstColor, gpu_enums.BlendFactorSrcAlpha}[mode]
			wantDst := []gpu_enums.BlendFactor{gpu_enums.BlendFactorOneMinusSrcAlpha, gpu_enums.BlendFactorOne, gpu_enums.BlendFactorZero, gpu_enums.BlendFactorSrcColor, gpu_enums.BlendFactorOneMinusSrcAlpha}[mode]
			if blend.SrcColorBlendFactor != wantSrc || blend.DstColorBlendFactor != wantDst || blend.SrcAlphaBlendFactor != wantSrc || blend.DstAlphaBlendFactor != wantDst {
				t.Fatal("RGB/alpha共同Gx因子", blend)
			}
			g := page.pre2Geometry[actual.hash]
			stream := page.pre2Streams[g.stream]
			binding := page.pre2Bindings[pre2BindingKey{pipeline, r.scene.textures[a.PRE2Textures[0].Binding.Texture], stream.ref, stream.bytes}]
			found := false
			for _, run := range p.Passes[0].Runs {
				if run.Pipeline != pipeline {
					continue
				}
				found = true
				if run.Bindings != binding || run.PushBytes != 112 || !r112RunMatches(page, run, g.ref, g.first, g.count) {
					t.Fatal("真实PRE2 Run/资源ref")
				}
				push := p.Passes[0].Push[run.PushOffset : run.PushOffset+run.PushBytes]
				want := uint32(4)
				if gx == 1 {
					want = 192
				}
				if binary.LittleEndian.Uint32(push[64:]) != want || binary.LittleEndian.Uint32(push[68:]) != key.flags {
					t.Fatal("PRE2实际alphaRef/flags未冻结")
				}
			}
			if !found {
				t.Fatal("无实际PRE2 draw")
			}
			completeTestFrame(r, p)
			presentTestFrame(r, p)
			p.Lease.Release()
		})
	}
	// 冷catalog与恢复绑定RuntimeSourceKey，纹理override不冒另一个原型来源。
	s, rt := r13Fixture(t, false)
	r, _ := r13Open(t, s)
	r13Prepare(t, r, rt)
	cp, err := r.ExportModelState()
	if err != nil {
		t.Fatal(err)
	}
	shadow, err := r.ExportFixedShadowState()
	if err != nil {
		t.Fatal(err)
	}
	bad := s
	bad.Models = append([]ModelAsset(nil), s.Models...)
	bad.Models[0].RuntimeSourceKey[3]++
	bad.ModelRecovery = cp
	bad.FixedShadowState = &shadow
	if work, err := coldModelCPU(bad); err != nil {
		t.Fatal(err)
	} else if _, err = work.restoreModels(bad); err == nil {
		t.Fatal("恢复忽略runtime来源变化")
	}
	other := s.Models[0]
	other.Key = AssetKey{119}
	other.SourceKey = LogicalSourceKey{120}
	other.PRE2 = r13Asset(t, true).PRE2
	if err = validateModelSamplers(append(append([]ModelAsset(nil), s.Models...), other), s.Textures); err == nil {
		t.Fatal("同runtimeKey不同PRE2定义仍接纳")
	}
	other = s.Models[0]
	other.Key = AssetKey{119}
	other.SourceKey = LogicalSourceKey{120}
	other.PRE2Textures = append([]PRE2TextureBinding(nil), other.PRE2Textures...)
	if !reflect.DeepEqual(other.PRE2.Info(), s.Models[0].PRE2.Info()) {
		t.Fatal("受控纹理override错误改变定义")
	}
	t.Run("合法零段与正常粒子同包", func(t *testing.T) {
		s := testScene(9)
		a := r13Asset(t, false)
		zero := r13EmitterMDL(1, "Unshaded, ModelSpace, Squirt,", "Blend", 48, 0)
		zero = strings.Replace(zero, "static EmissionRate 16", "EmissionRate 2 {DontInterp,0:0,1000:8,}", 1)
		zero = strings.Replace(zero, "LifeSpan 10", "LifeSpan 2", 1)
		zero = strings.Replace(zero, "Time 0.5", "Time 0", 1)
		source := `Version {FormatVersion 800,} Sequences 1 {Anim "Stand" {Interval {0,2000},}} Textures 1 {Bitmap {Image "r13.blp",}}` + r13EmitterMDL(0, "Unshaded, ModelSpace,", "Blend", 48, 0) + zero + `PivotPoints 2 {{0,0,0},{0,0,0},}`
		d, err := mdx.CompilePRE2([]byte(source), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		a.PRE2 = d
		a.PRE2Textures = append(a.PRE2Textures, PRE2TextureBinding{SourceOrdinal: 1, Binding: a.PRE2Textures[0].Binding})
		s.Models = []ModelAsset{a}
		s.Objects = []Object{{ID: ObjectID{1, 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance()}}
		rt := R13TestRuntimeFor(t, s.DocID, []ModelAsset{a}, []uint64{101})
		rt.PublishAt(t, 101, identity(), .25, mdx.ClassicTime{Sequence: 0})
		rt.Step(t, 0)
		rt.PublishAt(t, 101, identity(), -.01, mdx.ClassicTime{Sequence: 0, FrameMS: 1000})
		r, _ := r13Open(t, s)
		r13Prepare(t, r, rt)
		p := r13Freeze(t, r)
		R13TestInspectPacket(t, r, p, 101)
		completeTestFrame(r, p)
		presentTestFrame(r, p)
		p.Lease.Release()
	})
}
