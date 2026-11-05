package render

import (
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 原始字和分类来自A事前独立参考；非有限JSON的null不能当float零值。
type r43ScalarVertex struct {
	Position        [3]float32
	PositionBits    [3]*uint32
	PositionClasses [3]string
	UV              [2]float32
	UVBits          [2]uint32
}
type r43ScalarExpected struct {
	Error                                                         string
	Accepted, BeforeTick, Visible, Ready                          bool
	Head, Tail, IndexCount, VertexCount, RuntimeFlags, PackedARGB uint32
	WORD                                                          []uint16
	Vertices                                                      []r43ScalarVertex
}
type R43ScalarObject struct {
	ID, Raw                     string
	Slot                        uint32
	ModelInstanceID, Generation uint64
	NodeDomain                  mdx.ClassicNodeDomain
	VisibilityDomain            mdx.PRE2VisibilityDomain
	RibbonVisibilityDomain      mdx.RIBBVisibilityDomain
	RibbonScalarDomain          mdx.RIBBScalarDomain
	World                       [16]float32
	Poses                       []R42VisibilityPose
	Expected                    r43ScalarExpected
	PushWords                   [8]uint32
}

// RV固定Game；只新增RS执行轴。正式GEOS仍走真实111编译与实际ScalarResult。
func R43TestCompileAsset(t testing.TB, source R42VisibilitySource, scalar mdx.RIBBScalarDomain, key byte, formal bool) ModelAsset {
	t.Helper()
	a := R42TestCompileAsset(t, source, mdx.RIBBVisibilityGame, key, formal)
	a.RibbonScalarDomain = scalar
	if scalar == mdx.RIBBScalarGame {
		a.SourceKey = GameRIBBScalarSourceKey(a.SourceKey)
	}
	return a
}
func R43TestNewRuntime(t testing.TB, doc string, assets []ModelAsset, objects []R43ScalarObject) *R42VisibilityRuntime {
	t.Helper()
	directory := make([]R42VisibilityObject, len(objects))
	for i, o := range objects {
		directory[i] = R42VisibilityObject{ID: o.ID, Raw: o.Raw, Slot: o.Slot, ModelInstanceID: o.ModelInstanceID, Generation: o.Generation, NodeDomain: o.NodeDomain, RibbonVisibilityDomain: o.RibbonVisibilityDomain, World: o.World, Poses: o.Poses}
	}
	return R42TestNewRuntime(t, doc, assets, directory)
}

// 只适配本轮第四域，保原候选、PRE2 opaque hook、真实钟和完整FX重封。
func r43Publish(t testing.TB, rt *R42VisibilityRuntime, r *Renderer, tm mdx.ClassicTime, increment int32, tick uint32, reset bool, readTick func() (uint32, error)) error {
	t.Helper()
	rt.PoseSerial++
	for _, id := range rt.Order {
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
		err = c.Publish(mdx.ModelPoseInput{NodeDomain: a.NodeDomain, VisibilityDomain: a.VisibilityDomain, RibbonVisibilityDomain: a.RibbonVisibilityDomain, RibbonScalarDomain: a.RibbonScalarDomain, InstanceWorld: war3World(rt.Worlds[id]), Camera: r.view.NativeCamera}, hooks)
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
func R43TestPublish(t testing.TB, rt *R42VisibilityRuntime, r *Renderer, tm mdx.ClassicTime, increment int32, tick uint32, reset bool) {
	t.Helper()
	if err := r43Publish(t, rt, r, tm, increment, tick, reset, nil); err != nil {
		t.Fatal("R43真实四域Publish", err)
	}
}
func R43TestInput(t testing.TB, rt *R42VisibilityRuntime, r *Renderer) ModelFrameInput {
	return R42TestInput(t, rt, r)
}

type R43ScalarPacketFact struct {
	R42VisibilityPacketFact
	ScalarDomains       []mdx.RIBBScalarDomain
	Pipelines           []rendering.SceneGraphicsPipelineDesc
	MaterialDescriptors [][]byte
}

// Prefix沿R42明确边界：按真实输入目录重组排后的完整行，不是原始pre-sort旁录。
func R43TestInspectPacket(r *Renderer, p rendering.SceneFramePacket, rt *R42VisibilityRuntime) (R43ScalarPacketFact, error) {
	base, err := R42TestInspectPacket(r, p, rt)
	out := R43ScalarPacketFact{R42VisibilityPacketFact: base}
	if err != nil {
		return out, err
	}
	observer, ok := r.resources.(*r42ResourceObserver)
	if !ok {
		return out, ErrConflict
	}
	for _, d := range base.Draws {
		m := r.modelFrame.ribbon.models[derivedModelKey{d.Model, d.Emitter.Generation}]
		if m == nil || m.value.RibbonScalarDomain != m.source.asset.RibbonScalarDomain {
			return out, ErrConflict
		}
		out.ScalarDomains = append(out.ScalarDomains, m.value.RibbonScalarDomain)
		for _, run := range d.Runs {
			p, ok := observer.pipelines[run.Pipeline]
			if !ok {
				return out, ErrConflict
			}
			out.Pipelines = append(out.Pipelines, p)
		}
		for _, draw := range m.draws {
			for _, l := range draw.layers {
				b := l.descriptor.bytes()
				out.MaterialDescriptors = append(out.MaterialDescriptors, append([]byte(nil), b[:]...))
			}
		}
	}
	return out, nil
}
