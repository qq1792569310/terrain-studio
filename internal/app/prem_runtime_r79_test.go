package app

import (
	"context"
	"crypto/sha256"
	"slices"
	"testing"
	"time"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 源值与expected在首次执行前固定：发射节点在原点，纬/经角0⇒初速沿世界+Z 100，无重力；
// Rate8、LifeSpan1⇒容量(uint)(8×1.15×1)=9，每250ms出生2粒子；子模型两条rarity0的Stand。
const r79AppParent = `Version { FormatVersion 800, }
ParticleEmitter "p" { ObjectId 0, EmitterUsesMDL, static EmissionRate 8, static Gravity 0, static Longitude 0, static Latitude 0,
 Particle { static LifeSpan 1, static InitVelocity 100, Path "R79/Child.mdl", } }
PivotPoints 1 { {0,0,0}, }`

const r79AppChild = `Version { FormatVersion 800, }
Sequences 2 { Anim "Stand" { Interval {0,600}, } Anim "Stand 2" { Interval {700,1100}, } }
Textures 1 { Bitmap { Image "R79/Child.blp", } }
Materials 1 { Material { Layer { FilterMode Blend, static TextureID 0, } } }
Geoset { Vertices 3 { {0,0,0},{8,0,0},{0,8,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, } TVertices 3 { {0,0},{1,0},{0,1}, }
 VertexGroup { 255,255,255, } Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, } MaterialID 0, }`

func r79AppCompile(t *testing.T, source string) mdx.GameModelDefinitions {
	t.Helper()
	options := mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8}
	q, err := mdx.QuoteGameNativeKRTX8Compile([]byte(source), options, sceneimport.ModelCompileMaxWorkSteps)
	if err != nil {
		t.Fatal(err)
	}
	d, err := mdx.CompileGameModelNativeKRTX8([]byte(source), options, mdx.RibbonCompileBudget{MaxWorkspaceBytes: q.WorkspacePeakUpper, MaxRetainedBytes: q.RetainedUpper, MaxWorkSteps: q.WorkStepsUpper})
	if err != nil {
		t.Fatal("合法PREM夹具源未到断言", err)
	}
	return d
}

// 合成Prepared只承C运行态：父／子模型沿Game冷聚合的同一共同根，资产键与真实sceneimport同字段。
func r79AppPrepared(t *testing.T) *sceneimport.Prepared {
	t.Helper()
	texture := render.TextureAsset{Key: sha256.Sum256([]byte("R79-pixel")), Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{255, 255, 255, 255}}}, Sampling: render.SamplingExistingModel, ModelSampler: true, NativeSamplerFlags: 2}
	c := r79AppCompile(t, r79AppChild)
	child := render.ModelAsset{Key: sha256.Sum256([]byte("R79-child")), SourceKey: sha256.Sum256([]byte("R79-child-logical")), RuntimeSourceKey: sha256.Sum256([]byte("R79-child-runtime")), NodeDomain: mdx.ClassicNodeGameArithmetic, NodePose: c.NodePose, Definition: c.Classic, Textures: []render.ModelTextureBinding{{TextureID: 0, Texture: texture.Key, SourceKey: sha256.Sum256([]byte("R79-child-texture")), NativeSamplerFlags: 2}}}
	p := r79AppCompile(t, r79AppParent)
	parent := render.ModelAsset{Key: sha256.Sum256([]byte("R79-parent")), SourceKey: sha256.Sum256([]byte("R79-parent-logical")), RuntimeSourceKey: sha256.Sum256([]byte("R79-parent-runtime")), NodeDomain: mdx.ClassicNodeGameArithmetic, NodePose: p.NodePose, PREM: p.PREM, PREMModels: []render.PREMModelBinding{{SourceOrdinal: 0, Asset: child.Key, SourceKey: child.SourceKey}}}
	out := &sceneimport.Prepared{Scene: render.InitialScene{DocID: "r79", Revision: 1, Terrain: render.TerrainSource{Width: 9, Height: 9, Center: [2]float32{-512, -512}, Points: make([][7]byte, 81)}, Models: []render.ModelAsset{parent, child}, Textures: []render.TextureAsset{texture}}}
	for n := range out.Scene.Terrain.Points {
		out.Scene.Terrain.Points[n] = [7]byte{128, 31, 0, 32, 0, 7, 2}
	}
	out.Scene.Objects = []render.Object{{ID: render.ObjectID{Slot: 0, Generation: 1}, Asset: parent.Key, ModelSourceKey: parent.SourceKey, World: [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}, Appearance: render.ModelAppearance{DefinitionRGB: [3]byte{255, 255, 255}, Opacity: 255, EffectiveScale: [3]float32{1, 1, 1}}}}
	return out
}

// 独立复现kkwerand种子1的MSVCRT流，作每次出生5词的expected；不读产品随机状态。
func r79LCG(n int) []uint32 {
	state, out := uint32(1), make([]uint32, n)
	for i := range out {
		state = state*214013 + 2531011
		out[i] = (state >> 16) & 0x7fff
	}
	return out
}

func r79Particles(input render.ModelFrameInput, child render.ModelAsset) []render.DerivedModelFrame {
	var out []render.DerivedModelFrame
	for _, frame := range input.DerivedModels {
		if frame.Asset == child.Key && frame.SourceKey == child.SourceKey {
			out = append(out, frame)
		}
	}
	return out
}

func TestR79PREMEmitPauseHideReuseReframeAndRemove(t *testing.T) {
	ctx := context.Background()
	owner, err := NewProcessRuntime(r8AppProcess(t))
	if err != nil {
		t.Fatal(err)
	}
	p := r79AppPrepared(t)
	child := p.Scene.Models[1]
	doc, err := owner.installEffects(ctx, p, nil, nil)
	if err != nil {
		t.Fatal("PREM父未进入效果目录", err)
	}
	clock, view := r13EffectClock(t, p), r13EffectView(t)
	now := time.Unix(300, 0)
	publish := func(at time.Duration) (render.ModelFrameInput, EffectSnapshot) {
		t.Helper()
		in, status, e := owner.publishEffects(ctx, doc, clock, view, now.Add(at))
		if e != nil {
			t.Fatal("PREM发布", at, e)
		}
		return in, status
	}
	draws := r79LCG(64)
	first, status := publish(0)
	if status.PREMEmitters != 1 || status.PREMLiveParticles != 0 || len(r79Particles(first, child)) != 0 || r8AppPeek(t, owner.random) != draws[0] {
		t.Fatal("首帧dt=0不应出生或消费随机", status.PREMEmitters, status.PREMLiveParticles)
	}

	// F2：dt=0.25⇒累加2，两次出生各5词（起始龄、纬、经、序列阈、序列挑选）。
	f2, status := publish(250 * time.Millisecond)
	particles := r79Particles(f2, child)
	if len(particles) != 2 || status.PREMLiveParticles != 2 || status.PREMDrawnParticles != 2 || r8AppPeek(t, owner.random) != draws[10] {
		t.Fatal("首个真实dt出生数或随机词数不符", len(particles), status)
	}
	sequences := modelSequences(child)
	firstIDs := [2]uint64{}
	for n, frame := range particles {
		age := float32(float32(draws[n*5])/32768) * 0.25
		z := float32(25 + float32(100*age))
		pick := int(float32(2) * (float32(draws[n*5+4]) / 32768))
		if frame.World != ([16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, z, 0, 1}) {
			t.Fatal("粒子世界未沿出生起始龄预积分＋整帧步进，或换轴不是一次", n, frame.World, z)
		}
		if frame.Time.Sequence != int32(pick) || frame.Time.FrameMS != sequences[pick].Start || frame.NodePose == nil || frame.NodePose.Info().Key.ModelInstanceID != frame.ModelInstanceID || frame.ScalarResult == nil || frame.DrawOrdinal != uint32(n) {
			t.Fatal("子实例序列挑选／独立锚／节点与标量结果不符", n, frame.Time, pick)
		}
		sample := mdx.ClassicSampleInput{Time: frame.Time, InstanceWorld: war3ModelWorld(frame.World), Camera: view.NativeCamera, Opacity: frame.Appearance.Opacity, Scalar: frame.ScalarResult, NodePose: frame.NodePose}
		if _, e := child.Definition.NewSampler().Sample(sample); e != nil {
			t.Fatal("粒子子实例pose不能进入GEOS消费者", e)
		}
		firstIDs[n] = frame.ModelInstanceID
	}
	if len(f2.PRE2DrawModels) != 0 || len(f2.RibbonDrawModels) != 0 {
		t.Fatal("纯主网格粒子误入FX提交名单")
	}

	// F3暂停：dt=0，不出生、不老化、不抽随机，仍提交原粒子。
	clock.paused = true
	f3, _ := publish(500 * time.Millisecond)
	paused := r79Particles(f3, child)
	if len(paused) != 2 || paused[0].World != particles[0].World || paused[1].World != particles[1].World || r8AppPeek(t, owner.random) != draws[10] {
		t.Fatal("暂停偷跑PREM积分或随机")
	}
	clock.paused = false
	f4, status := publish(750 * time.Millisecond)
	if status.PREMLiveParticles != 4 || len(r79Particles(f4, child)) != 4 || r8AppPeek(t, owner.random) != draws[20] {
		t.Fatal("恢复后追补隐藏dt或未按单帧dt出生", status.PREMLiveParticles)
	}

	// F5父透明：粒子仍积分／出生，但不进入DerivedModels。
	hidden := p.Scene.Objects[0]
	hidden.Appearance.Opacity = 0
	update := func(after render.Object) {
		t.Helper()
		change := render.ChangeSet{DocID: "r79", BaseRevision: doc.revision, Revision: doc.revision + 1, Updated: []render.ObjectUpdate{{Before: p.Scene.Objects[0], After: after}}}
		if e := owner.maintainEffects(ctx, doc, change); e != nil {
			t.Fatal(e)
		}
	}
	update(hidden)
	f5, status := publish(1000 * time.Millisecond)
	if len(r79Particles(f5, child)) != 0 || status.PREMDrawnParticles != 0 || status.PREMLiveParticles != 6 || r8AppPeek(t, owner.random) != draws[30] {
		t.Fatal("隐藏父停止了模拟或仍提交粒子", status)
	}
	update(p.Scene.Objects[0])
	f6, status := publish(1250 * time.Millisecond)
	visible := r79Particles(f6, child)
	if len(visible) != 6 || status.PREMLiveParticles != 6 {
		t.Fatal("再显未恢复同一活粒子集或首批未按寿命退休", len(visible), status.PREMLiveParticles)
	}
	for _, frame := range visible {
		if frame.ModelInstanceID == firstIDs[0] || frame.ModelInstanceID == firstIDs[1] {
			t.Fatal("首批寿命已尽仍提交")
		}
	}
	// F7：新出生先取空闲栈顶，复用首批子实例（死后不销毁）。
	f7, _ := publish(1500 * time.Millisecond)
	var key premKey
	for k := range doc.prem {
		key = k
	}
	// F6首批退休后空闲栈为[0,1]；F7栈顶槽1先出生取本帧首组5词，随后槽0；F4两槽本帧退休。
	e := doc.prem[key]
	if len(e.slots) != 8 || len(e.live) != 6 || !slices.Contains(e.live, 0) || !slices.Contains(e.live, 1) || !slices.Equal(e.free, []uint32{2, 3}) || e.slots[0].model.key.ModelInstanceID != firstIDs[0] || e.slots[1].model.key.ModelInstanceID != firstIDs[1] {
		t.Fatal("池容量／swap-with-last／子实例复用不符", len(e.slots), e.live, e.free)
	}
	if e.slots[1].particle.StartAge != float32(float32(draws[40])/32768)*0.25 || e.slots[0].particle.StartAge != float32(float32(draws[45])/32768)*0.25 {
		t.Fatal("空闲栈LIFO出生顺序不符")
	}
	reused := 0
	for _, frame := range r79Particles(f7, child) {
		if frame.ModelInstanceID == firstIDs[0] || frame.ModelInstanceID == firstIDs[1] {
			reused++
		}
	}
	if reused != 2 {
		t.Fatal("复用槽的子实例未重新提交")
	}
	if key.model != doc.objects[p.Scene.Objects[0].ID].key.ModelInstanceID || !key.ordinary {
		t.Fatal("发射器身份未绑父真实实例")
	}

	// 同Doc暖恢复只重封已接纳pose，不重积分／抽随机。
	word := r8AppPeek(t, owner.random)
	warm, err := owner.installEffects(ctx, p, doc, nil)
	if err != nil || warm != doc || !doc.reframe {
		t.Fatal("同Doc暖恢复未进入重送", err)
	}
	reframed, _ := publish(1500 * time.Millisecond)
	before, after := r79Particles(f7, child), r79Particles(reframed, child)
	if len(before) != len(after) || r8AppPeek(t, owner.random) != word || reframed.SampleSerial <= f7.SampleSerial {
		t.Fatal("重送改变粒子目录或推进随机")
	}
	for n := range before {
		if before[n].World != after[n].World || before[n].Time != after[n].Time || after[n].NodePose == nil || after[n].NodePose.Info().SampleSerial != reframed.SampleSerial {
			t.Fatal("重送粒子未只换帧头", n)
		}
	}

	// 删除父：池随父退休，不复活旧粒子。
	change := render.ChangeSet{DocID: "r79", BaseRevision: doc.revision, Revision: doc.revision + 1, Remove: []render.ObjectID{p.Scene.Objects[0].ID}}
	if err = owner.maintainEffects(ctx, doc, change); err != nil {
		t.Fatal(err)
	}
	removed, status := publish(1750 * time.Millisecond)
	if len(r79Particles(removed, child)) != 0 || status.PREMEmitters != 0 || len(doc.prem) != 0 {
		t.Fatal("删除父后粒子池未退休", status.PREMEmitters)
	}
	if err = owner.retireEffects(ctx, doc); err != nil || owner.documents["r79"] != nil {
		t.Fatal("Doc关闭未覆盖PREM", err)
	}
}
