package render

import (
	"bytes"
	"encoding/binary"
	"errors"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 仅在根执行测试时生成合法经典wire；独立期望另由A事前冻结，不调用采样结果造gold。
func r30Wire(t testing.TB, source string, version uint32) []byte {
	t.Helper()
	compiled, err := mdx.CompileMDL([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	out := append([]byte(nil), compiled.Binary...)
	if len(out) < 16 || string(out[:8]) != "MDLXVERS" || binary.LittleEndian.Uint32(out[8:12]) != 4 || binary.LittleEndian.Uint32(out[12:16]) != 800 {
		t.Fatal("R30规范wire的首VERS前提错误")
	}
	binary.LittleEndian.PutUint32(out[12:16], version)
	return out
}

// 两份真实binary只有VERS四字节不同，保R29合法UVAS与Game材质输入。
func r30ClassicSources(t testing.TB) [2][]byte {
	t.Helper()
	return [2][]byte{r30Wire(t, R29TestDefaultUVSource(1), 800), r30Wire(t, R29TestDefaultUVSource(1), 9999)}
}

func r30Asset(t testing.TB, body []byte, key byte, mesh, pre2, ribbon bool) ModelAsset {
	t.Helper()
	o := mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8}
	q, err := mdx.QuoteRibbonCompile(body, o, 1<<26)
	if err != nil || !q.GameVersionAdmissible {
		t.Fatal("R30合法作者未过真实Game报价", err, q.GameVersionAdmissible)
	}
	a := ModelAsset{Key: AssetKey{key}, SourceKey: LogicalSourceKey{key, 1}, RuntimeSourceKey: LogicalSourceKey{key, 2}}
	a.Definition, err = mdx.CompileClassicGame(body, o, mdx.ClassicMaterialGameD3D9)
	if mesh {
		if err != nil || a.Definition == nil {
			t.Fatal("R30真实Game GEOS定义", err)
		}
		a.SourceKey = GameClassicMaterialSourceKey(a.SourceKey)
		for _, v := range a.Definition.TextureRequirements() {
			a.Textures = append(a.Textures, ModelTextureBinding{TextureID: v.TextureID, Texture: AssetKey{2}, SourceKey: LogicalSourceKey{2}, NativeSamplerFlags: 2})
		}
	} else if !errors.Is(err, mdx.ErrNoGeometry) || a.Definition != nil {
		t.Fatal("R30纯效果未保真实ErrNoGeometry", err)
	}
	if pre2 {
		a.PRE2, err = mdx.CompilePRE2Game(body, o)
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range a.PRE2.PRE2Emitters() {
			a.PRE2Textures = append(a.PRE2Textures, PRE2TextureBinding{v.SourceOrdinal, ModelTextureBinding{TextureID: uint32(v.TextureID), Texture: AssetKey{2}, SourceKey: LogicalSourceKey{2}, NativeSamplerFlags: 2}})
		}
	}
	if ribbon {
		a.Ribbon, err = mdx.CompileRibbonGame(body, o, mdx.RibbonCompileBudget{MaxWorkspaceBytes: q.WorkspacePeakUpper, MaxRetainedBytes: q.RetainedUpper, MaxWorkSteps: 1 << 26})
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range a.Ribbon.TextureRequirements() {
			a.RibbonTextures = append(a.RibbonTextures, RibbonTextureBinding{v.SourceOrdinal, v.SourceLayer, v.ReplaceableID, ModelTextureBinding{TextureID: uint32(v.TextureID), Texture: AssetKey{2}, SourceKey: LogicalSourceKey{2}, NativeSamplerFlags: 2 | (v.RawSamplerFlags&3)<<2}})
		}
	}
	return a
}

func r30Scene(a ModelAsset) InitialScene {
	s := testScene(9)
	s.Models = []ModelAsset{a}
	s.Objects = []Object{{ID: ObjectID{1, 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance()}}
	return s
}

func r30RibbonFixture(t testing.TB, version uint32, mesh, pre2 bool) (InitialScene, *R16TestRuntime) {
	t.Helper()
	a := r30Asset(t, r30Wire(t, r16Source(mesh, pre2, 2), version), 230, mesh, pre2, true)
	s := r30Scene(a)
	rt := R16TestNewRuntime(t, s.DocID, []ModelAsset{a}, []uint64{101})
	w := identity()
	for _, v := range []struct {
		x               float32
		animation, tick uint32
	}{{-96, 1000, 3000}, {-32, 1500, 3500}, {32, 2000, 4000}} {
		w[12] = v.x
		rt.Publish(t, 101, w, classicFixtureCamera(), 1, v.animation, v.tick)
	}
	s.Objects[0].World = w
	return s, rt
}

func r30AssertRibbonFrame(t *testing.T, r *Renderer, rt *R16TestRuntime, mesh, pre2 bool) rendering.SceneFramePacket {
	t.Helper()
	if err := r.PrepareModelFrame(rt.Input(t, r)); err != nil {
		t.Fatal(err)
	}
	if r.Status().Ribbon.Collected != 1 || r.Status().Ribbon.LayerRuns != 2 || r.modelFrame.ribbon == nil {
		t.Fatal("R30真实RIBB消费者未到", r.Status().Ribbon)
	}
	if mesh && len(r.modelFrame.geos) != 1 || !mesh && len(r.modelFrame.geos) != 0 {
		t.Fatal("R30混合/纯效果GEOS数量错误")
	}
	if pre2 && (r.modelFrame.pre2 == nil || r.Status().PRE2.Collected != 1 || r.Status().PRE2.LiveParticles == 0) {
		t.Fatal("R30真实PRE2消费者未到", r.Status().PRE2)
	}
	p := r13Freeze(t, r)
	R16TestInspectPacket(t, r, p)
	if len(p.Passes) != 1 || len(p.Passes[0].Runs) <= 4 {
		t.Fatal("R30效果未进入实际packet")
	}
	return p
}

func r30FinishFrame(r *Renderer, p rendering.SceneFramePacket) {
	completeTestFrame(r, p)
	presentTestFrame(r, p)
	p.Lease.Release()
}

type R30VersionFact struct {
	Object  ObjectID
	Source  LogicalSourceKey
	Runtime LogicalSourceKey
	Asset   AssetKey
	Info    mdx.ClassicDefinitionInfo
}

// 只读已被renderer接纳的实际来源；不以测试输入字段冒实际packet的来源。
func R30TestVersionFacts(r *Renderer, p rendering.SceneFramePacket) ([]R30VersionFact, error) {
	if r.modelFrame == nil || r.modelFrame.sample != r.lastSampleSerial || p.Identity.Scene != r.sceneID {
		return nil, ErrConflict
	}
	var out []R30VersionFact
	for _, id := range r.scene.order {
		o := r.scene.objects[id]
		s := r.scene.modelSources[sourceID(o.object)]
		if s == nil || s.asset.Definition == nil {
			return nil, ErrConflict
		}
		out = append(out, R30VersionFact{id, s.asset.SourceKey, s.asset.RuntimeSourceKey, s.asset.Key, s.asset.Definition.Info()})
	}
	return out, nil
}

func TestR30GameSourceVersionConsumersAndRecovery(t *testing.T) {
	t.Run("ordinary_game_version_and_default_uv", func(t *testing.T) {
		bodies := r30ClassicSources(t)
		if len(bodies[0]) != len(bodies[1]) || !bytes.Equal(bodies[0][:12], bodies[1][:12]) || !bytes.Equal(bodies[0][16:], bodies[1][16:]) {
			t.Fatal("版本对照除VERS外改变了正文")
		}
		var keys [2]mdx.ClassicDefinitionKey
		for i, version := range []uint32{800, 9999} {
			a := r30Asset(t, bodies[i], byte(231+i), true, false, false)
			info := a.Definition.Info()
			keys[i] = info.Key
			if info.SourceVersion != version || info.Format != mdx.ClassicBinaryMDX || info.MaterialDomain != mdx.ClassicMaterialGameD3D9 || info.DefaultUVBytes != 24 {
				t.Fatal("Game源/材质资格串域", info)
			}
			old, err := mdx.CompileClassic(bodies[i], mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8}, mdx.ClassicMaterialGameD3D9)
			if i == 0 {
				if err != nil || old.Info() != info {
					t.Fatal("800原键/ABI/retained/默认UV变更", err)
				}
			} else if err == nil || old != nil {
				t.Fatal("Game新资格泄入旧800门")
			}
			s := r30Scene(a)
			r, f := r13Open(t, s)
			R29TestObserveUVBindings(r)
			g := r.scene.models[a.Key].geosets[0]
			if len(f.initial[g.uv]) != 24 || len(f.initial[g.defaultUV]) != 24 || g.uv == g.defaultUV || !bytes.Equal(f.initial[g.defaultUV], make([]byte, 24)) {
				t.Fatal("R30没有沿原独立S/D资源合同")
			}
			r29Prepare(t, r, s.Models, 0)
			r29AssertDraws(t, r, []mdx.ClassicMatrix48{{0: 1, 4: 1, 8: 1}}, []bool{true})
			p := r13Freeze(t, r)
			facts, err := R30TestVersionFacts(r, p)
			if err != nil || len(facts) != 1 || facts[0].Info != info || facts[0].Source != a.SourceKey {
				t.Fatal("实际来源未到packet", facts, err)
			}
			r30FinishFrame(r, p)
			if r.Status().LastPresented.Identity.SampleSerial != r.lastSampleSerial {
				t.Fatal("CPU合同的完成/呈现未绑定本样本")
			}
		}
		if keys[0] == keys[1] {
			t.Fatal("两份不同VERS原字节被归一身份")
		}
	})
	t.Run("mixed_geos_pre2_ribb_packet", func(t *testing.T) {
		s, rt := r30RibbonFixture(t, 9999, true, true)
		a := s.Models[0]
		if a.Definition.Info().SourceVersion != 9999 || a.PRE2.Info().SourceVersion != 9999 || a.Ribbon.Info().SourceVersion != 9999 || a.Definition.Info().SourceSHA != a.PRE2.Info().SourceSHA || a.Definition.Info().SourceSHA != a.Ribbon.Info().SourceSHA {
			t.Fatal("三真实定义不同源/版本")
		}
		r, _ := r13Open(t, s)
		p := r30AssertRibbonFrame(t, r, rt, true, true)
		if rt.Publications[101] == nil || r.modelFrame.pre2.hash == (AssetKey{}) || r.modelFrame.ribbon.hash == (AssetKey{}) {
			t.Fatal("混合消费者缺真实publication/样本")
		}
		r30FinishFrame(r, p)
	})
	t.Run("pure_effects_without_geos", func(t *testing.T) {
		purePRE2 := `Version {FormatVersion 800,} Textures 1 {Bitmap {Image "r30.blp",}}` + r13EmitterMDL(0, "Unshaded, ModelSpace,", "Blend", 48, 0) + `PivotPoints 1 {{0,0,0},}`
		a := r30Asset(t, r30Wire(t, purePRE2, 9999), 233, false, true, false)
		s := r30Scene(a)
		rt := R13TestRuntimeFor(t, s.DocID, []ModelAsset{a}, []uint64{101})
		rt.Publish(t, 101, identity(), .25, 0)
		r, _ := r13Open(t, s)
		r13Prepare(t, r, rt)
		if a.Definition != nil || len(r.scene.models[a.Key].geosets) != 0 || r.scene.models[a.Key].geometry.Valid() || r.Status().PRE2.Collected != 1 || r.Status().PRE2.LiveParticles == 0 {
			t.Fatal("纯PRE2伪造GEOS或未发布真实粒子")
		}
		p := r13Freeze(t, r)
		if len(p.Lease.(*modelPageLease).page.pre2Geometry) == 0 {
			t.Fatal("纯PRE2未到实际packet几何")
		}
		r30FinishFrame(r, p)
		for _, mixed := range []bool{false, true} {
			s, rt := r30RibbonFixture(t, 9999, false, mixed)
			r, _ := r13Open(t, s)
			if s.Models[0].Definition != nil || len(r.scene.models[s.Models[0].Key].geosets) != 0 || r.scene.models[s.Models[0].Key].geometry.Valid() {
				t.Fatal("纯FX伪造主网格/defaultUV")
			}
			p := r30AssertRibbonFrame(t, r, rt, false, mixed)
			r30FinishFrame(r, p)
		}
	})
	t.Run("warm_recovery_and_foreign_catalog", func(t *testing.T) {
		s, rt := r30RibbonFixture(t, 9999, true, true)
		r, _ := r13Open(t, s)
		p := r30AssertRibbonFrame(t, r, rt, true, true)
		r30FinishFrame(r, p)
		clock := rt.Publications[101].Info().ClockDigest
		cp, err := r.ExportModelState()
		if err != nil {
			t.Fatal(err)
		}
		sh, err := r.ExportFixedShadowState()
		if err != nil {
			t.Fatal(err)
		}
		recovered := s
		recovered.ModelRecovery = cp
		recovered.FixedShadowState = &sh
		next, _ := r13Open(t, recovered)
		p = r30AssertRibbonFrame(t, next, rt, true, true)
		r30FinishFrame(next, p)
		if rt.Publications[101].Info().ClockDigest != clock || !reflect.DeepEqual(next.scene.modelTokens, r.scene.modelTokens) || next.scene.objects[s.Objects[0].ID].token != r.scene.objects[s.Objects[0].ID].token || next.lastSampleSerial <= cp.Info().LastSampleSerial {
			t.Fatal("同源暖恢复重建时钟/token/序号")
		}
		foreign, frt := r30RibbonFixture(t, 800, true, true)
		if foreign.Models[0].Key != s.Models[0].Key || foreign.Models[0].SourceKey != s.Models[0].SourceKey || foreign.Models[0].Definition.Info().SharedKey == s.Models[0].Definition.Info().SharedKey {
			t.Fatal("错源负例没隔离完整定义身份")
		}
		bad := recovered
		bad.Models = foreign.Models
		f := newFakeResources()
		rr := newRenderer(f, 3030)
		rr.camera = f.ref()
		defer rr.Close()
		if err = rr.SetView(testView()); err != nil {
			t.Fatal(err)
		}
		if err = rr.Open(bad); !errors.Is(err, ErrConflict) || rr.scene != nil {
			t.Fatal("跨原版本catalog恢复未拒/部分发布", err)
		}
		before := next.modelFrame
		wrong := rt.Input(t, next)
		wrong.ModelPublications = frt
		if err = next.PrepareModelFrame(wrong); err == nil || next.modelFrame != before {
			t.Fatal("异版本真实publication被接纳或失败半发布", err)
		}
	})
}
