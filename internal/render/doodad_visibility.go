package render

import (
	"fmt"
	"math"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 只冻结本次实际VP的几何，不借带地形身份／摘要／选角表的ScheduleCamera。
func freezeDoodadCullView(view ViewState) (out mdx.DoodadCullView, err error) {
	m := multiply(view.Projection, view.View)
	inverse, ok := inverseWaterMatrix(m)
	if !ok {
		return out, fmt.Errorf("%w：普通DOO视锥不可逆", ErrInvalidInput)
	}
	lo := [2]float32{float32(math.Inf(1)), float32(math.Inf(1))}
	hi := [2]float32{float32(math.Inf(-1)), float32(math.Inf(-1))}
	for i := 0; i < 8; i++ {
		clip := [4]float64{-1, -1, 0, 1}
		if i&1 != 0 {
			clip[0] = 1
		}
		if i&2 != 0 {
			clip[1] = 1
		}
		if i&4 != 0 {
			clip[2] = 1
		}
		var p [4]float64
		for row := 0; row < 4; row++ {
			for col := 0; col < 4; col++ {
				p[row] += inverse[col*4+row] * clip[col]
			}
		}
		if p[3] == 0 {
			return out, fmt.Errorf("%w：普通DOO视锥角点无穷远", ErrInvalidInput)
		}
		xy := [2]float32{float32(p[0] / p[3]), float32(p[2] / p[3])}
		for a, n := range xy {
			if !finite(n) {
				return out, fmt.Errorf("%w：普通DOO视锥角点非有限", ErrInvalidInput)
			}
			lo[a], hi[a] = min(lo[a], n), max(hi[a], n)
		}
	}
	out.Rect = [4]float32{lo[0] - 256, lo[1] - 256, hi[0] + 256, hi[1] + 256}
	for i := 0; i < 6; i++ {
		var q [4]float32
		for c := 0; c < 4; c++ {
			switch i {
			case 0:
				q[c] = -(m[c*4+3] + m[c*4])
			case 1:
				q[c] = m[c*4] - m[c*4+3]
			case 2:
				q[c] = -(m[c*4+3] + m[c*4+1])
			case 3:
				q[c] = m[c*4+1] - m[c*4+3]
			case 4:
				q[c] = -m[c*4+2]
			case 5:
				q[c] = m[c*4+2] - m[c*4+3]
			}
		}
		out.Planes[i] = [4]float32{q[0], q[2], q[1], q[3]}
	}
	return out, nil
}

// 半径也保身份，但列表盒只用原始两角；按位比较允许同源IEEE正文保持不变。
func rootExtentWords(e mdx.ModelExtent) (out [7]uint32) {
	out[0] = math.Float32bits(e.Radius)
	for i := 0; i < 3; i++ {
		out[1+i] = math.Float32bits(e.Minimum[i])
		out[4+i] = math.Float32bits(e.Maximum[i])
	}
	return
}

// DoodadCullSelection只读拥有一次scene/View的剔除结果，不持有场景或GPU资源。
type DoodadCullSelection struct {
	objects      map[ObjectID]bool
	viewRevision uint64
}

func (s *DoodadCullSelection) Contains(id ObjectID) bool {
	return s != nil && s.objects[id]
}

func (s *DoodadCullSelection) Count() int {
	if s == nil {
		return 0
	}
	return len(s.objects)
}

// CulledDoodadObjects复用当前scene/View的冻结选择，供同owner提前选择普通PRE2渲染投影。
// 对象或View变化只发布新集合；renderer收集时仍取自己的当前选择，不接纳外部剔除标记。
func (r *Renderer) CulledDoodadObjects() *DoodadCullSelection {
	if r.scene == nil {
		return nil
	}
	if selection := r.scene.doodadCull; selection != nil && selection.viewRevision == r.view.Revision {
		return selection
	}
	var objects map[ObjectID]bool
	for _, id := range r.scene.order {
		o := r.scene.objects[id].object
		if o.ShadowOnly || !o.DoodadVisibility {
			continue
		}
		a := r.scene.modelSources[sourceID(o)].asset
		if a.HasRootExtent && !mdx.DoodadVisibleInView(mdx.DoodadDeclaredCullBox(a.RootExtent, [3]float32{o.World[12], o.World[14], o.World[13]}, o.Appearance.EffectiveScale), r.doodadView) {
			if objects == nil {
				// 首个被剔除对象出现时按全部实例数预留，免数万项逐级扩容重散列。
				objects = make(map[ObjectID]bool, len(r.scene.order))
			}
			objects[id] = true
		}
	}
	selection := &DoodadCullSelection{objects: objects, viewRevision: r.view.Revision}
	r.scene.doodadCull = selection
	return selection
}

// 收集仍只读renderer自身当前选择的私有map；空集合保留已计算身份。
func (r *Renderer) doodadCulled() map[ObjectID]bool {
	if selection := r.CulledDoodadObjects(); selection != nil {
		return selection.objects
	}
	return nil
}

// 实际提交的取样与绑定均已验证；只筛普通对象自身的三类记录，不撤灯／事件或生成实例。
// culled即doodadCulled的结果：被剔除对象的记录收集时已不入队，这里按原场景序写digest并标其粒子/条带不可见。
func (r *Renderer) filterDoodadDraws(input ModelFrameInput, f *classicFrame, digest *modelFrameDigest, culled map[ObjectID]bool) map[ObjectID]bool {
	objects := culled
	var particles map[*pre2Draw]bool
	var ribbons map[*ribbonDraw]bool
	for _, id := range r.scene.order {
		o := r.scene.objects[id].object
		if o.ShadowOnly || !o.DoodadVisibility {
			continue
		}
		visible := !culled[id]
		digest.doodadVisibility(id, visible)
		if visible {
			continue
		}
		if particles == nil {
			particles = make(map[*pre2Draw]bool)
			ribbons = make(map[*ribbonDraw]bool)
		}
		if f.pre2 != nil {
			for _, d := range f.pre2.byModel[input.PRE2ObjectInstances[id]] {
				if d.emitter.Generation == uint64(id.Generation) {
					d.visible = false
					particles[d] = true
				}
			}
		}
		if f.ribbon != nil {
			if m := f.ribbon.models[derivedModelKey{input.RibbonObjectInstances[id], uint64(id.Generation)}]; m != nil {
				for _, d := range m.draws {
					ribbons[d] = true
				}
			}
		}
	}
	if len(objects) == 0 {
		return nil
	}
	deniedGEOS := func(g *sampledGeoset) bool {
		return g != nil && g.object.object.DoodadVisibility && objects[g.object.object.ID]
	}
	old20, old24 := f.q20, f.q24
	out20, out24 := old20[:0], old24[:0]
	for _, q := range old20 {
		if !deniedGEOS(q.geo) {
			out20 = append(out20, q)
		}
	}
	for _, q := range old24 {
		switch {
		case deniedGEOS(q.geo):
		case particles[q.pre2]:
			f.pre2.stats.Accepted--
		case ribbons[q.ribbon]:
			f.ribbon.stats.Accepted--
		default:
			out24 = append(out24, q)
		}
	}
	clear(old20[len(out20):])
	clear(old24[len(out24):])
	f.q20, f.q24 = out20, out24
	return objects
}
