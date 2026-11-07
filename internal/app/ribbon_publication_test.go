package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"testing"
	"time"
)

// r16AppNoBoneSource保留首轮原源；有GEOS时MATS{0}仍没有本模型Bone palette生产者。
func r16AppNoBoneSource(mixed, geometry, animated bool) []byte {
	s := "Version { FormatVersion 800, } "
	if animated {
		s += "Sequences 1 { Anim \"Stand\" { Interval {0,2000}, } } GlobalSequences 2 { Duration 700, Duration 1100, } "
	}
	s += `Textures 1 { Bitmap { Image "native.blp", } } Materials 1 { Material { Layer { FilterMode Blend, Unshaded, static TextureID 0, static Alpha 0.25, } } }`
	if mixed {
		part := r13EffectMDL[strings.Index(r13EffectMDL, "ParticleEmitter2"):strings.Index(r13EffectMDL, "PivotPoints")]
		s += strings.Replace(part, "ObjectId 0,", "ObjectId 3, Parent 0,", 1)
	}
	for n, parent := range []int{1, -1, 0} {
		p := ""
		if parent >= 0 {
			p = fmt.Sprintf("Parent %d,", parent)
		}
		s += fmt.Sprintf(`RibbonEmitter "r%d" { ObjectId %d, %s static HeightAbove 1, static HeightBelow 1, static Alpha 1, static Color {0.25,0.5,0.75}, LifeSpan 2, TextureSlot 0, EmissionRate 4, Rows 1, Columns 1, MaterialID 0, Gravity 0, }`, n, n, p)
	}
	if geometry {
		s += `Geoset { Vertices 3 { {0,0,0},{32,0,0},{0,32,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, } TVertices 3 { {0,0},{1,0},{0,1}, } VertexGroup {0,0,0,} Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, } MaterialID 0, }`
	}
	count := 3
	if mixed {
		count++
	}
	s += fmt.Sprintf("PivotPoints %d {", count)
	for range count {
		s += "{0,0,0},"
	}
	return []byte(s + "}")
}

// r16AppBoneSlotSource的Bone接在真实RIBB/PRE2节点后，MATS始终引用Bone槽0。
func r16AppBoneSlotSource(mixed, animated bool) []byte {
	s := string(r16AppNoBoneSource(mixed, true, animated))
	visual := 3
	if mixed {
		visual++
	}
	s = strings.Replace(s, "Geoset {", fmt.Sprintf(`Bone "r16-bound" { ObjectId %d, GeosetId Multiple, GeosetAnimId None, } Geoset {`, visual), 1)
	s = strings.Replace(s, fmt.Sprintf("PivotPoints %d {", visual), fmt.Sprintf("PivotPoints %d {", visual+1), 1)
	return []byte(strings.TrimSuffix(s, "}") + "{11,13,17},}")
}

func r16AppSource(mixed, geometry, animated bool) []byte {
	if geometry {
		return r16AppBoneSlotSource(mixed, animated)
	}
	return r16AppNoBoneSource(mixed, false, animated)
}

func r16AssertAppBoneSlot(t *testing.T, source []byte, definition *mdx.ClassicDefinition, mixed bool) {
	t.Helper()
	visual := 3
	if mixed {
		visual++
	}
	parsed, e := mdx.ParseMDLSource(source)
	if e != nil {
		t.Fatal(e)
	}
	if len(parsed.Nodes) != visual+1 || parsed.Nodes[visual].Kind != "BONE" || parsed.Nodes[visual].ObjectID != int32(visual) || parsed.Nodes[visual].ParentID != -1 || len(parsed.Pivots) != visual+1 || parsed.Pivots[visual] != [3]float32{11, 13, 17} {
		t.Fatal("合法正例的visual与独立pivot未闭合", parsed.Nodes, parsed.Pivots)
	}
	g := definition.ExportGeometry()
	if len(g.BoneSlotToVisualNode) != 1 || g.BoneSlotToVisualNode[0] != uint32(visual) || len(g.Geosets) != 1 || len(g.Geosets[0].MATS) != 1 || g.Geosets[0].MATS[0] != 0 || g.Geosets[0].SkinMode != mdx.ClassicRigidWorld {
		t.Fatal("合法正例把MATS Bone槽误当visual ID", g.BoneSlotToVisualNode, g.Geosets)
	}
	if len(g.Identities) != visual+1 || g.Identities[visual].Kind != "BONE" || g.Identities[visual].VisualID != int32(visual) || g.Identities[visual].BoneSlot != 0 || g.Identities[visual].FileObjectID != int32(visual) {
		t.Fatal("合法正例的源身份/visual/Bone槽未分域", g.Identities)
	}
}
func r16AppPrepared(t *testing.T, docID string, mixed, geometry, animated, shore bool) *sceneimport.Prepared {
	t.Helper()
	p := r13EffectPrepared(t, docID, shore, false)
	source := r16AppSource(mixed, geometry, animated)
	options := mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8}
	q, e := mdx.QuoteRibbonCompile(source, options, sceneimport.ModelCompileMaxWorkSteps)
	if e != nil {
		t.Fatal(e)
	}
	ribbon, e := mdx.CompileRibbon(source, options, mdx.RibbonCompileBudget{MaxWorkSteps: q.WorkStepsUpper})
	if e != nil {
		t.Fatal(e)
	}
	m := p.Scene.Models[0]
	m.Definition, m.PRE2 = nil, nil
	m.PRE2Textures = nil
	m.Textures = nil
	binding := render.ModelTextureBinding{TextureID: 0, Texture: p.Scene.Textures[0].Key, SourceKey: sha256.Sum256([]byte("r16-texture")), NativeSamplerFlags: 2}
	if mixed {
		m.PRE2, e = mdx.CompilePRE2(source, options)
		if e != nil {
			t.Fatal(e)
		}
		m.PRE2Textures = []render.PRE2TextureBinding{{SourceOrdinal: 0, Binding: binding}}
	}
	if geometry {
		m.Definition, e = mdx.CompileClassic(source, options)
		if e != nil {
			t.Fatal(e)
		}
		r16AssertAppBoneSlot(t, source, m.Definition, mixed)
		m.Textures = []render.ModelTextureBinding{binding}
	}
	m.Key = sha256.Sum256(source)
	m.SourceKey = sha256.Sum256(append([]byte("logical"), source...))
	m.RuntimeSourceKey = sha256.Sum256(append([]byte("runtime"), source...))
	m.Ribbon = ribbon
	for n := uint32(0); n < 3; n++ {
		m.RibbonTextures = append(m.RibbonTextures, render.RibbonTextureBinding{SourceOrdinal: n, LayerOrdinal: 0, Binding: binding})
	}
	p.Scene.Models[0] = m
	if shore {
		for n := range p.Shore.Families {
			p.Shore.Families[n] = r32ReadyShoreFamily(m)
		}
	} else {
		p.Scene.Objects[0].Asset, p.Scene.Objects[0].ModelSourceKey = m.Key, m.SourceKey
	}
	return p
}

type r16AppTicks struct {
	values []uint32
	calls  int
	failAt int
}

func (v *r16AppTicks) read() (uint32, error) {
	n := v.calls
	v.calls++
	if v.failAt > 0 && v.calls == v.failAt {
		return 0, fmt.Errorf("受控DWORD失败")
	}
	if n < len(v.values) {
		return v.values[n], nil
	}
	return uint32(n * 100), nil
}
func r16AppOwner(t *testing.T, ticks *r16AppTicks) *ProcessRuntime {
	t.Helper()
	r, e := newProcessRuntimeWithTicks(r8AppProcess(t), &ribbonTickSource{read: ticks.read})
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func r16AppFrame(t *testing.T, r *ProcessRuntime, d *effectDocument, c *playbackClock, now time.Time) (render.ModelFrameInput, EffectSnapshot) {
	t.Helper()
	if e := r.beginHostRound(context.Background(), now); e != nil {
		t.Fatal(e)
	}
	in, s, e := r.publishEffects(context.Background(), d, c, r13EffectView(t), now)
	if e != nil {
		t.Fatal(e)
	}
	return in, s
}
func TestR16ControllerRibbonPostorderTickAndMixedPublication(t *testing.T) {
	for _, mixed := range []bool{false, true} {
		t.Run(fmt.Sprint("无Bone原源MATS0未支持-", mixed), func(t *testing.T) {
			source := r16AppNoBoneSource(mixed, true, true)
			if _, e := mdx.CompileClassic(source, mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8}); !errors.Is(e, mdx.ErrClassicUnsupported) {
				t.Fatal("原无Bone/HANIM源须保V3具名负合同，不冒原生安全拒绝", e)
			}
		})
	}
	for _, mixed := range []bool{false, true} {
		t.Run(fmt.Sprint("mixed-", mixed), func(t *testing.T) {
			ticks := &r16AppTicks{values: []uint32{0, 0, 0, 0, 0, 0, 250, 500, 750}}
			r := r16AppOwner(t, ticks)
			p := r16AppPrepared(t, "r16", mixed, mixed, true, false)
			if e := r.beginHostRound(context.Background(), time.Unix(100, 0)); e != nil {
				t.Fatal(e)
			}
			d, e := r.installEffects(context.Background(), p, nil, nil)
			if e != nil {
				t.Fatal(e)
			}
			clock := r13EffectClock(t, p)
			first, _ := r16AppFrame(t, r, d, clock, time.Unix(100, 0))
			// 第十一批私有effectObjectTable共享身份，混合publication仍留在各自冻结值列。
			firstObjects := d.objects
			firstPublication := firstObjects.values[0].publication
			firstInfo := firstPublication.Info()
			second, status := r16AppFrame(t, r, d, clock, time.Unix(100, 250000000))
			if first.Ribbon == nil || second.Ribbon.ModelCount() != 1 || !status.Ribbon.Present || ticks.calls != 9 {
				t.Fatal("发布缺目录或重复时钟", ticks.calls, status)
			}
			if d.objects.index != firstObjects.index || &d.objects.values[0] == &firstObjects.values[0] || firstObjects.values[0].publication != firstPublication || firstPublication.Info() != firstInfo || d.objects.values[0].publication == firstPublication {
				t.Fatal("混合发布未共享索引、隔离值列或改写旧publication")
			}
			a, _ := second.Ribbon.Emitter(0)
			b, _ := second.Ribbon.Emitter(1)
			c, _ := second.Ribbon.Emitter(2)
			if a.SourceOrdinal != 0 || b.SourceOrdinal != 1 || c.SourceOrdinal != 2 || !(c.IndexCount < a.IndexCount && a.IndexCount < b.IndexCount) {
				t.Fatal("postorder和draw源序混用", a, b, c)
			}
			id := p.Scene.Objects[0].ID
			pub, e := second.ModelPublications.ResolveModelPublication(id, p.Scene.Models[0].Key)
			if e != nil {
				t.Fatal(e)
			}
			model, _ := second.Ribbon.Model(0)
			if pub.Info().Digest != model.PublicationDigest || pub.Info().SampleSerial != second.SampleSerial || pub.Info().Key.ModelInstanceID != second.RibbonObjectInstances[id] {
				t.Fatal("共同publication身份未绑")
			}
			if mixed {
				if second.PRE2ObjectInstances[id] != second.RibbonObjectInstances[id] || second.PRE2.EmitterCount() == 0 {
					t.Fatal("混合模型分裂身份")
				}
				key, e := p.Scene.Models[0].Definition.PrepareSampleKey(pub.ClassicInput(255))
				if e != nil {
					t.Fatal("GEOS未借共同视觉", key, e)
				}
			}
			if e = r.retireEffects(context.Background(), d); e != nil {
				t.Fatal(e)
			}
		})
	}
	// static RIBB仍保动画handle；不能因无SEQS在C假造simple。真正simple分支由A私有合同覆盖。
	t.Run("无SEQS仍沿真实factory", func(t *testing.T) {
		ticks := &r16AppTicks{}
		r := r16AppOwner(t, ticks)
		p := r16AppPrepared(t, "static", false, false, false, false)
		d, e := r.installEffects(context.Background(), p, nil, nil)
		if e != nil {
			t.Fatal(e)
		}
		before := ticks.calls
		clock := r13EffectClock(t, p)
		in, _ := r16AppFrame(t, r, d, clock, time.Unix(100, 0))
		if ticks.calls != before+4 {
			t.Fatal("静态RIBB被SEQS门错误停钟", ticks.calls-before)
		}
		pub, e := in.ModelPublications.ResolveModelPublication(p.Scene.Objects[0].ID, p.Scene.Models[0].Key)
		if e != nil || !pub.Info().FullControllerMode || pub.Info().Sequence != -1 || pub.Info().FrameMS != 0 {
			t.Fatal("无SEQS的真实factory或控制状态改变", e)
		}
		// 默认省略Frame不授予公网越界seek；原无序列0..0门保持。
		frame := int32(1)
		id := p.Scene.Objects[0].ID
		if _, e = planPlayback(clock, PlaybackControl{ExpectedSimulationRevision: clock.revision, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: id.Slot, Generation: id.Generation}, Asset: p.Scene.Models[0].Key, FrameMS: &frame}}}); e == nil {
			t.Fatal("无SEQS的显式非法seek被接纳")
		}
		// 通用shore的初次控制也只有Sequence=-1，真实每node仍读DWORD。
		shoreTicks := &r16AppTicks{}
		shoreOwner := r16AppOwner(t, shoreTicks)
		shorePrepared := r16AppPrepared(t, "static-shore", false, false, false, true)
		shore, e := shoreOwner.installEffects(context.Background(), shorePrepared, nil, nil)
		if e != nil {
			t.Fatal(e)
		}
		before = shoreTicks.calls
		shoreInput, _ := r16AppFrame(t, shoreOwner, shore, r13EffectClock(t, shorePrepared), time.Unix(100, 0))
		if len(shoreInput.DerivedModels) == 0 || shoreTicks.calls != before+1+3*len(shoreInput.DerivedModels) {
			t.Fatal("无SEQS通用shore未逐真实node取tick", shoreTicks.calls-before)
		}
		for _, model := range shoreInput.DerivedModels {
			if model.Publication == nil || !model.Publication.Info().FullControllerMode || model.Publication.Info().Sequence != -1 || model.Publication.Info().FrameMS != 0 {
				t.Fatal("无SEQS通用shore被假造局部帧或simple")
			}
		}
	})
}
