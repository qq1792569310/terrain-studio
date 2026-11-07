package mdx

import (
	"math"
	"testing"
)

// R88c V3政策（待原生证）：Game锁Z与Legacy同为绕世界Z柱面公告板。expected事前手算：
// facing=-Direction，x=normalize(facing.x,facing.y,0)，y=(-x1,x0,0)，z=(0,0,1)；
// 零pivot、单位实例下锁Z祖先与无轨子骨的栈、world都等于该基。
func TestR88cGameLockZCylindricalBillboard(t *testing.T) {
	t.Run("game_matches_legacy_cylinder", func(t *testing.T) {
		source := r46BankSource("BillboardedLockZ,", "")
		d := r37Compile(t, source)
		legacy, err := CompileClassicGameScalar(source, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		s := float32(math.Sqrt(.5))
		for _, tc := range []struct {
			direction [3]float32
			want      ClassicMatrix48
		}{
			// 斜俯视：facing.xy=(0,-.6)，x=(0,-1,0)。
			{[3]float32{0, .6, -.8}, ClassicMatrix48{0, -1, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0}},
			// 非单位方向只归一水平投影：facing.xy=(3,-4)，x=(.6,-.8,0)。
			{[3]float32{-3, 4, -5}, ClassicMatrix48{.6, -.8, 0, .8, .6, 0, 0, 0, 1, 0, 0, 0}},
			// 水平对角：facing.xy=(1,1)，x=(s,s,0)。
			{[3]float32{-1, -1, 0}, ClassicMatrix48{s, s, 0, -s, s, 0, 0, 0, 1, 0, 0, 0}},
		} {
			input := r51Input(tc.direction)
			_, pose := r49Prepare(t, d.nodePose, input)
			for node := uint32(0); node < 2; node++ {
				stack, err := pose.NodeStack(node)
				if err != nil {
					t.Fatal(err)
				}
				world, err := pose.NodeWorld(node)
				if err != nil {
					t.Fatal(err)
				}
				r51Near(t, stack, tc.want)
				r51Near(t, world, tc.want)
			}
			sampler := legacy.NewSampler()
			if _, err = sampler.Sample(r51PlainInput(t, legacy, input)); err != nil {
				t.Fatal("Legacy锁Z对照未到消费", err)
			}
			r51Near(t, classicMatrix48(sampler.stacks[0]), tc.want)
		}
	})
	t.Run("finite_ancestor_consumers", func(t *testing.T) {
		// R49同祖先混合源在有限相机下：子骨、GEOS组、PRE2出生与RIBB顶点都读有限柱面基。
		source := r49MixedSource()
		d := r37Compile(t, source)
		state, pub, ps := r49MixedPose(t, source, r49Camera())
		pose := pub.NodePose()
		if pose == nil || pub.ClassicInput(255).NodePose != pose || d.geometry.BoneSlotToVisualNode[0] != 1 {
			t.Fatal("未连接同一实际祖先结果")
		}
		want := ClassicMatrix48{0, -1, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0}
		bone, err := pose.NodeWorld(1)
		if err != nil {
			t.Fatal(err)
		}
		r51Near(t, bone, want)
		sample, err := d.NewSampler().Sample(r46ClassicInput(t, d, pose))
		if err != nil || len(sample.Groups) != 1 {
			t.Fatal("实际GEOS组没有消费", err)
		}
		r51Near(t, sample.Groups[0], want)
		model := ps.getModel(PRE2ModelKey{"r16", 1, 1})
		emitter := ps.getEmitter(model.emitters[0])
		if len(emitter.live) != 4 {
			t.Fatal("有限祖先下PRE2出生数不符", len(emitter.live))
		}
		for _, id := range emitter.live {
			particle := emitter.particles[id]
			if !nativeNodeFinite(particle.Position[:]...) || !nativeNodeFinite(particle.Velocity[:]...) {
				t.Fatal("PRE2出生未读有限锁Z祖先", particle)
			}
		}
		ring := state.rings[0]
		if ring.distance() == 0 {
			t.Fatal("没有真实非空RIBB环")
		}
		for _, v := range ring.vertices[ring.tail*2 : ring.tail*2+2] {
			if !nativeNodeFinite(v.Position[:]...) {
				t.Fatal("RIBB顶点未读有限锁Z祖先", v)
			}
		}
	})
}
