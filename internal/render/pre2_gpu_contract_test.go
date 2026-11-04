package render

import (
	"math"
	"testing"

	"kaijuengine.com/rendering"
)

// 真实GPU主调用，核实际已冻结的自有quad/ref/run；它自身不是GPU执行证明。
func R13TestInspectPacket(t testing.TB, r *Renderer, p rendering.SceneFramePacket, zeroModel uint64) {
	t.Helper()
	f := r.modelFrame
	if f == nil || f.pre2 == nil || len(p.Passes) != 1 {
		t.Fatal("PRE2真实冻结包缺sample")
	}
	page := p.Lease.(*modelPageLease).page
	zero, normal := false, false
	for _, q := range f.q24 {
		d := q.pre2
		if d == nil || len(d.indices) == 0 {
			continue
		}
		g, ok := page.pre2Geometry[d.hash]
		if !ok || !g.ref.Valid() {
			t.Fatal("实际quad未登记资源owner")
		}
		found := false
		for _, run := range p.Passes[0].Runs {
			if r112RunMatches(page, run, g.ref, g.first, uint32(len(d.indices))) {
				found = true
				break
			}
		}
		if !found || !r112DrawMatches(page, d) {
			t.Fatal("已接受PRE2没有实际Run", d.emitter.ModelInstanceID, d.emitter.SourceOrdinal)
		}
		if d.emitter.ModelInstanceID == zeroModel {
			if d.emitter.SourceOrdinal == 1 {
				if len(d.emitter.Live) == 0 {
					t.Fatal("合法零段夹具没有原生birth")
				}
				for _, l := range d.emitter.Live {
					if l.Particle.Age != 0 || l.Particle.Stage != 0 {
						t.Fatal("零段通过改age/stage规避")
					}
				}
				for _, v := range d.vertices {
					if !math.IsNaN(float64(v.Position[0])) || !math.IsNaN(float64(v.Position[1])) {
						t.Fatal("原NaN quad被改成静态顶点")
					}
				}
				zero = true
			} else {
				normal = len(d.emitter.Live) > 0 && finite(d.vertices[0].Position[0])
			}
		}
	}
	if zeroModel != 0 && (!zero || !normal) {
		t.Fatal("正常粒子与合法零段没有同包实际提交", zero, normal)
	}
}
