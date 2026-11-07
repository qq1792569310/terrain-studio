package mdx

import "testing"

// R81b：同一PRE2里一个发射器坏参数（寿命为负／图集行列为0）只停用该发射器：定义照常编译，源序槽与
// 发布树完整；坏发射器不建池不发射，其余发射器照常出粒子。
func TestR81bPRE2BadParameterDisablesOnlyThatEmitter(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*ParticleEmitter2)
		reason string
	}{
		{"负寿命", func(p *ParticleEmitter2) { p.LifeSpan = -2 }, "寿命-2为负"},
		{"零行", func(p *ParticleEmitter2) { p.Rows = 0 }, "图集行列0×2含0"},
		{"零列且负寿命", func(p *ParticleEmitter2) { p.Columns, p.LifeSpan = 0, -1 }, "寿命-1为负、图集行列2×0含0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := ParseMDLSource(r13PRE2Source(2, "", "", nil))
			if err != nil {
				t.Fatal(err)
			}
			tc.mutate(&m.ParticleEmitters2[1])
			d, err := compilePRE2Model(m, [32]byte{3}, ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8}, false, nil)
			if err != nil {
				t.Fatal("单个坏参数发射器拒了整个PRE2", err)
			}
			disabled := d.DisabledEmitters()
			if d.Info().EmitterCount != 2 || len(d.PRE2Emitters()) != 2 || len(disabled) != 1 || disabled[0].SourceOrdinal != 1 || disabled[0].Reason != tc.reason || len(d.publicationOrder) != 2 {
				t.Fatal("停用目录、源序槽或发布树不符", d.Info().EmitterCount, disabled, d.publicationOrder)
			}
			s := r13System(t)
			key := PRE2ModelKey{"doc", 7, 1}
			r13Construct(t, s, d, key)
			if err = s.PublishParams(key, r13Publish(2, .5)); err != nil {
				t.Fatal("含停用发射器的模型发布失败", err)
			}
			// 第一次全局步沿0x40跳过刚发布者，第二次两条发射器都实际走stepEmitter。
			for n := 0; n < 2; n++ {
				if err = s.Step(.25); err != nil {
					t.Fatal(err)
				}
			}
			ids := s.getModel(key).emitters
			good, bad := s.getEmitter(ids[0]), s.getEmitter(ids[1])
			if len(good.live) == 0 || len(bad.live) != 0 || bad.particles != nil {
				t.Fatal("停用发射器仍建池/发射，或正常发射器被连带停用", len(good.live), len(bad.live), len(bad.particles))
			}
		})
	}
}

// R81b：FilterMode>4按原13E0F0 default分支保留sub_6F0E44A0清零材质（Gx模式0），不停用、照常发射；
// 节点Unshaded/Unfogged位仍叠加到disable。
func TestR81bPRE2FilterModeBeyondFourKeepsNativeZeroMaterialAndEmits(t *testing.T) {
	m, err := ParseMDLSource(r13PRE2Source(1, "Unshaded, Unfogged,", "", nil))
	if err != nil {
		t.Fatal(err)
	}
	m.ParticleEmitters2[0].FilterMode = 7
	d, err := compilePRE2Model(m, [32]byte{4}, ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8}, false, nil)
	if err != nil || len(d.DisabledEmitters()) != 0 || d.PRE2Emitters()[0].Material != (PRE2Material{3, 0}) {
		t.Fatal("FilterMode>4未按原清零材质叠节点位", err, d.DisabledEmitters())
	}
	s := r13System(t)
	key := PRE2ModelKey{"doc", 8, 1}
	r13Construct(t, s, d, key)
	if err = s.PublishParams(key, r13Publish(1, .5)); err != nil || s.Cost().LiveParticles == 0 {
		t.Fatal("零材质发射器未照常发射", err, s.Cost())
	}
}
