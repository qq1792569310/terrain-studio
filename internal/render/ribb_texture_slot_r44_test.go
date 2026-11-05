package render

import (
	"bytes"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 数值正文来自A独立冻结；复用旧全槽DTO，不增加生产证明接口。
type R44TextureSlotExpected struct {
	r43ScalarExpected
	TextureSlot uint32
	TrackCache  [6]int
}
type R44TextureSlotObject struct {
	ID, Raw                     string
	Slot                        uint32
	ModelInstanceID, Generation uint64
	NodeDomain                  mdx.ClassicNodeDomain
	VisibilityDomain            mdx.PRE2VisibilityDomain
	RibbonVisibilityDomain      mdx.RIBBVisibilityDomain
	RibbonScalarDomain          mdx.RIBBScalarDomain
	RibbonTextureSlotDomain     mdx.RIBBTextureSlotDomain
	World                       [16]float32
	Poses                       []R42VisibilityPose
	Expected                    R44TextureSlotExpected
	PushWords                   [8]uint32
}
type R44TextureAtlas struct {
	Path          string
	Width, Height int
	RGBA64        []byte
}

func R44TestTexture(rgba []byte) TextureAsset {
	a := R42TestTexture()
	a.Levels = append(a.Levels[:0:0], a.Levels...)
	a.Levels[0].Width, a.Levels[0].Height = 4, 4
	a.Levels[0].Pixels = append([]byte(nil), rgba...)
	return a
}
func R44TestTextureSampler(t testing.TB, a TextureAsset) rendering.TextureSamplerOptions {
	t.Helper()
	levels, options, err := modelTextureOptions(a)
	if err != nil || len(levels) != 1 || levels[0].Width != 4 || levels[0].Height != 4 || !bytes.Equal(levels[0].Pixels, a.Levels[0].Pixels) {
		t.Fatal("R44实际纹理采样输入不同", err)
	}
	return options
}
func R44TestNewRuntime(t testing.TB, doc string, assets []ModelAsset, objects []R44TextureSlotObject) *R42VisibilityRuntime {
	t.Helper()
	list := make([]R42VisibilityObject, len(objects))
	for i, o := range objects {
		list[i] = R42VisibilityObject{ID: o.ID, Raw: o.Raw, Slot: o.Slot, ModelInstanceID: o.ModelInstanceID, Generation: o.Generation, NodeDomain: o.NodeDomain, RibbonVisibilityDomain: o.RibbonVisibilityDomain, World: o.World, Poses: o.Poses}
	}
	return R42TestNewRuntime(t, doc, assets, list)
}

// 只适配本轮第五域，保原候选、PRE2 opaque hook、真实钟和完整FX重封。
func r44Publish(t testing.TB, rt *R42VisibilityRuntime, r *Renderer, tm mdx.ClassicTime, increment int32, tick uint32, reset bool, readTick func() (uint32, error)) error {
	t.Helper()
	for _, id := range rt.Order {
		rt.PoseSerial++
		st := r.Status()
		stamp := mdx.RibbonFrameStamp{DocID: rt.Doc, Revision: st.AppliedRevision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: st.DesiredSimulationRevision, SampleSerial: r.lastSampleSerial + 1, PosePublishSerial: rt.PoseSerial, CameraRevision: st.View.Revision}
		a := rt.Assets[id]
		q, err := rt.States[id].QuoteUpdate(1)
		if err != nil {
			return err
		}
		rt.checkPeak(t, q.RuntimePeakUpper, q.FrozenPeakUpper)
		c, err := rt.States[id].BeginUpdate(stamp, q, r16Budget())
		if err != nil {
			return err
		}
		speed, paused := float32(0), false
		play := mdx.ModelPlaybackInput{Speed: &speed, Paused: &paused}
		if reset || rt.Publications[id] == nil {
			play.Sequence = &tm.Sequence
			play.FrameMS = &tm.FrameMS
			play.GlobalElapsedMS = &tm.GlobalElapsedMS
		}
		if err = c.SetPlayback(play); err != nil {
			c.Abort()
			return err
		}
		if err = c.AdvanceAnimation(mdx.ModelAnimationInput{IncrementMS: &increment}); err != nil {
			c.Abort()
			return err
		}
		hooks := mdx.ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return tick, nil }}
		if readTick != nil {
			hooks.ReadRibbonTick = readTick
		}
		var particles *mdx.PRE2System
		if rt.PRE2 != nil {
			ps := mdx.PRE2ClockStamp{DocID: stamp.DocID, Revision: stamp.Revision, TerrainOrder: stamp.TerrainOrder, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, StepSerial: rt.StepSerial, PosePublishSerial: stamp.PosePublishSerial, CameraRevision: stamp.CameraRevision}
			particles, err = rt.PRE2.BeginStep(ps)
			if err != nil {
				c.Abort()
				return err
			}
			if a.PRE2 != nil {
				hooks.PublishPRE2Node = func(n *mdx.ModelNodePublication) error {
					return particles.PublishModelNode(mdx.PRE2ModelKey{DocID: rt.Doc, ModelInstanceID: id, Generation: 1}, n)
				}
			}
		}
		err = c.Publish(mdx.ModelPoseInput{NodeDomain: a.NodeDomain, VisibilityDomain: a.VisibilityDomain, RibbonVisibilityDomain: a.RibbonVisibilityDomain, RibbonScalarDomain: a.RibbonScalarDomain, RibbonTextureSlotDomain: a.RibbonTextureSlotDomain, InstanceWorld: war3World(rt.Worlds[id]), Camera: r.view.NativeCamera}, hooks)
		if err != nil {
			c.Abort()
			return err
		}
		state, pub, err := c.Freeze()
		if err != nil {
			c.Abort()
			return err
		}
		rt.States[id], rt.Publications[id] = state, pub
		if particles != nil {
			rt.PRE2 = particles
		}
	}
	return nil
}
func R44TestPublish(t testing.TB, rt *R42VisibilityRuntime, r *Renderer, tm mdx.ClassicTime, increment int32, tick uint32, reset bool) {
	t.Helper()
	if err := r44Publish(t, rt, r, tm, increment, tick, reset, nil); err != nil {
		t.Fatal("R44真实五域Publish", err)
	}
}
func R44TestInput(t testing.TB, rt *R42VisibilityRuntime, r *Renderer) ModelFrameInput {
	return R42TestInput(t, rt, r)
}

// Prefix仅按实际输入目录重组排后完整行；不假称pre-sort旁录。
type R44TextureSlotPacketFact struct {
	R43ScalarPacketFact
	TextureSlotDomains []mdx.RIBBTextureSlotDomain
	TextureTokens      []uint32
	TextureImage       rendering.SceneResourceRef
	ShaderCodeOmitted  bool
}

func R44TestInspectPacket(r *Renderer, p rendering.SceneFramePacket, rt *R42VisibilityRuntime) (R44TextureSlotPacketFact, error) {
	base, err := R43TestInspectPacket(r, p, rt)
	out := R44TextureSlotPacketFact{R43ScalarPacketFact: base, TextureImage: r.scene.textures[AssetKey{200}], ShaderCodeOmitted: true}
	if err != nil {
		return out, err
	}
	out.Pipelines = append([]rendering.SceneGraphicsPipelineDesc(nil), base.Pipelines...)
	for i := range out.Pipelines {
		out.Pipelines[i].VertexSPV = nil
		out.Pipelines[i].FragmentSPV = nil
	}
	for _, d := range base.Draws {
		m := r.modelFrame.ribbon.models[derivedModelKey{d.Model, d.Emitter.Generation}]
		if m == nil || m.value.RibbonTextureSlotDomain != m.source.asset.RibbonTextureSlotDomain || d.Image.Valid() && d.Image != out.TextureImage {
			return out, ErrConflict
		}
		out.TextureSlotDomains = append(out.TextureSlotDomains, m.value.RibbonTextureSlotDomain)
		if len(m.source.asset.RibbonTextures) != 1 {
			return out, ErrConflict
		}
		token, ok := r.scene.modelTokens.textures[m.source.asset.RibbonTextures[0].Binding.SourceKey]
		if !ok || token == 0 {
			return out, ErrConflict
		}
		out.TextureTokens = append(out.TextureTokens, token)
	}
	return out, nil
}
