package sceneimport

import (
	"fmt"
	"maps"
	"math"
	"strconv"
	"strings"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/water"
)

func resolveOrdinaryTilt(p *Profile, row map[string]string, mods *obj.Table, prefix string) error {
	fields := []struct {
		column, field string
		value         *float32
	}{
		{"maxpitch", prefix + "map", &p.maxPitch},
		{"maxroll", prefix + "mar", &p.maxRoll},
		{"visradius", "dvis", &p.visibilityRadius},
	}
	if prefix == "b" {
		fields[2].field = ""
	}
	for _, f := range fields {
		var mod obj.Modification
		var overridden bool
		if mods != nil && f.field != "" {
			mod, overridden = findModification(mods, p.TypeID, f.field)
		}
		if overridden {
			switch mod.Type {
			case obj.ValueInt:
				*f.value = float32(mod.Value)
			case obj.ValueReal, obj.ValueUnreal:
				*f.value = mod.Real
			default:
				return fmt.Errorf("普通对象%s的%s覆盖类型%d不是数值", p.TypeID, f.field, mod.Type)
			}
			if !finite(*f.value) {
				return fmt.Errorf("普通对象%s的%s覆盖不是有限数值", p.TypeID, f.field)
			}
			continue
		}
		value := strings.TrimSpace(row[f.column])
		if nonePath(value) {
			continue
		}
		n, err := strconv.ParseFloat(value, 32)
		if err != nil || !finite(float32(n)) {
			return fmt.Errorf("普通对象%s的%s=%q不是有限数值", p.TypeID, f.column, value)
		}
		*f.value = float32(n)
	}
	return nil
}

func (p Profile) hasTerrainTilt() bool { return p.maxPitch > 0 || p.maxRoll > 0 }

// OrdinaryGround只在冷建或一次编辑桥接内借读与该端点同源的地表。
type OrdinaryGround struct {
	Surface *cliff.State
	View    water.GroundView
	center  [2]float32
	rules   *water.GroundDefinition
}

func (p *Prepared) OrdinaryGround() OrdinaryGround {
	g := OrdinaryGround{
		View: water.GroundView{
			Width: p.Scene.Terrain.Width, Height: p.Scene.Terrain.Height,
			Points: p.Scene.Terrain.Points, Native: p.Scene.NativePoints,
			Deformation: water.GroundDeformationInactive,
		},
		center: [2]float32{p.Terrain.CenterX, p.Terrain.CenterY},
	}
	if p.Cliffs != nil {
		g.Surface, g.rules = p.Cliffs.State, p.Cliffs.Ground
	}
	return g
}

func (g OrdinaryGround) Height(index uint32) (float32, error) {
	if g.Surface != nil {
		point, err := g.Surface.Point(cliff.PointID(index))
		return point.Position[2], err
	}
	return water.GroundSurfaceHeight(g.View, index, g.rules)
}

func (g OrdinaryGround) ObjectFor(p editdoc.Placement, profile Profile) (render.Object, error) {
	o := ObjectFor(p, profile)
	if profile.hasTerrainTilt() {
		if err := g.orient(p, profile, g.samples(p, profile), &o); err != nil {
			return render.Object{}, err
		}
	}
	return o, nil
}

type ordinaryTiltSample struct {
	x, y    float64
	indices [4]uint32
	weights [4]float64
}

func (g OrdinaryGround) samples(p editdoc.Placement, profile Profile) [3]ordinaryTiltSample {
	radius := profile.visibilityRadius
	if math.Abs(float64(radius)) < 2.384185791015625e-7 {
		radius = 50
	}
	yaw := p.RuntimeAngle
	angles := [3]float32{yaw, yaw - math.Pi/4, yaw + math.Pi/4}
	var samples [3]ordinaryTiltSample
	for i, angle := range angles {
		distance := float64(radius)
		if i == 0 {
			distance = -distance
		}
		sin, cos := math.Sincos(float64(angle))
		x := p.Position[0] + float32(distance*cos)
		y := p.Position[1] + float32(distance*sin)
		s := &samples[i]
		s.x, s.y = float64(x), float64(y)
		u, v := float64((x-g.center[0])/128), float64((y-g.center[1])/128)
		w, h := int(g.View.Width), int(g.View.Height)
		// 查高先截断格坐标，末行列归前一格，保留原图边容差。
		if w < 2 || h < 2 || !(u > -1 && v > -1 && u < float64(w) && v < float64(h)) {
			continue
		}
		col, row := min(int(u), w-2), min(int(v), h-2)
		u, v = u-float64(col), v-float64(row)
		if u < -.001 || v < -.001 || u > 1.001 || v > 1.001 {
			continue
		}
		a, width := uint32(row*w+col), uint32(w)
		s.indices = [4]uint32{a, a + 1, a + width, a + width + 1}
		s.weights = [4]float64{(1 - u) * (1 - v), u * (1 - v), (1 - u) * v, u * v}
	}
	return samples
}

func (g OrdinaryGround) orient(p editdoc.Placement, profile Profile, samples [3]ordinaryTiltSample, o *render.Object) error {
	var points [3][3]float64
	for i, s := range samples {
		var z float64
		for j, weight := range s.weights {
			if weight == 0 {
				continue
			}
			value, err := g.Height(s.indices[j])
			if err != nil {
				return fmt.Errorf("普通对象%s/%d倾斜查高：%w", p.TypeID, p.Handle.Slot, err)
			}
			z += weight * float64(value)
		}
		points[i] = [3]float64{s.x, s.y, float64(float32(z))}
	}
	var a, b [3]float64
	for i := range a {
		a[i], b[i] = points[1][i]-points[0][i], points[2][i]-points[0][i]
	}
	z := ordinaryTiltCross(a, b)
	yaw := float64(p.RuntimeAngle)
	var pitch, roll float64
	if length := math.Sqrt(z[0]*z[0] + z[1]*z[1] + z[2]*z[2]); length > 0 {
		for i := range z {
			z[i] /= length
		}
		sin, cos := math.Sincos(yaw)
		y := ordinaryTiltCross(z, [3]float64{cos, sin, 0})
		if length := math.Sqrt(y[0]*y[0] + y[1]*y[1] + y[2]*y[2]); length > 0 {
			for i := range y {
				y[i] /= length
			}
			x := ordinaryTiltCross(y, z)
			yaw, pitch, roll = math.Atan2(x[1], x[0]), math.Asin(max(-1, min(1, -x[2]))), math.Atan2(y[2], z[2])
		}
	}
	setOrdinaryTiltWorld(o, yaw, tiltAngle(pitch, profile.maxPitch), tiltAngle(roll, profile.maxRoll))
	return nil
}

func ordinaryTiltCross(a, b [3]float64) [3]float64 {
	return [3]float64{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

// 负限制是固定弧度，正限制保留原先后比较次序。
func tiltAngle(angle float64, limit float32) float64 {
	bound := float64(limit)
	if limit < 0 || angle < -bound {
		return -bound
	}
	if angle > bound {
		return bound
	}
	return angle
}

func setOrdinaryTiltWorld(o *render.Object, yaw, pitch, roll float64) {
	sz, cz := math.Sincos(yaw)
	sy, cy := math.Sincos(pitch)
	sx, cx := math.Sincos(roll)
	x, y, z := o.Appearance.EffectiveScale[0], o.Appearance.EffectiveScale[1], o.Appearance.EffectiveScale[2]
	// 先按War3世界轴施加非等比缩放，再交换矩阵的行和列到Kaiju Y-up。
	o.World[0], o.World[1], o.World[2] = float32(cz*cy)*x, float32(-sy)*z, float32(sz*cy)*y
	o.World[4], o.World[5], o.World[6] = float32(cz*sy*cx+sz*sx)*x, float32(cy*cx)*z, float32(sz*sy*cx-cz*sx)*y
	o.World[8], o.World[9], o.World[10] = float32(cz*sy*sx-sz*cx)*x, float32(cy*sx)*z, float32(sz*sy*sx+cz*cx)*y
}

// OrdinaryTiltIndex仅持正限制普通实例的已接纳对象及其双线性角点依赖。
type OrdinaryTiltIndex struct {
	byHandle map[editdoc.Handle]ordinaryTiltEntry
	byPoint  map[uint32]map[editdoc.Handle]struct{}
}

type ordinaryTiltEntry struct {
	object render.Object
	points [12]uint32
	count  int
}

func (i OrdinaryTiltIndex) Empty() bool { return len(i.byPoint) == 0 }

// At借读该角点的稀疏成员集合，调用方不得修改。
func (i OrdinaryTiltIndex) At(index uint32) map[editdoc.Handle]struct{} { return i.byPoint[index] }

func (i OrdinaryTiltIndex) Object(h editdoc.Handle) (render.Object, bool) {
	entry, ok := i.byHandle[h]
	return entry.object, ok
}

func (i *OrdinaryTiltIndex) Set(g OrdinaryGround, p editdoc.Placement, profile Profile, object render.Object) {
	i.Remove(p.Handle)
	if profile.hasTerrainTilt() {
		i.set(p.Handle, object, g.samples(p, profile))
	}
}

func (i *OrdinaryTiltIndex) set(h editdoc.Handle, object render.Object, samples [3]ordinaryTiltSample) {
	if i.byHandle == nil {
		i.byHandle = make(map[editdoc.Handle]ordinaryTiltEntry)
		i.byPoint = make(map[uint32]map[editdoc.Handle]struct{})
	}
	e := ordinaryTiltEntry{object: object}
	for _, s := range samples {
		for j, index := range s.indices {
			if s.weights[j] == 0 {
				continue
			}
			handles := i.byPoint[index]
			if _, exists := handles[h]; exists {
				continue
			}
			if handles == nil {
				handles = make(map[editdoc.Handle]struct{})
				i.byPoint[index] = handles
			}
			handles[h] = struct{}{}
			e.points[e.count] = index
			e.count++
		}
	}
	i.byHandle[h] = e
}

func (i *OrdinaryTiltIndex) Remove(h editdoc.Handle) {
	if e, ok := i.byHandle[h]; ok {
		for _, point := range e.points[:e.count] {
			handles := i.byPoint[point]
			delete(handles, h)
			if len(handles) == 0 {
				delete(i.byPoint, point)
			}
		}
		delete(i.byHandle, h)
	}
}

func (i *OrdinaryTiltIndex) UpdateObject(object render.Object) {
	h := editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}
	if e, ok := i.byHandle[h]; ok {
		e.object = object
		i.byHandle[h] = e
	}
}

func (i OrdinaryTiltIndex) Clone() OrdinaryTiltIndex {
	next := OrdinaryTiltIndex{byHandle: maps.Clone(i.byHandle), byPoint: maps.Clone(i.byPoint)}
	for point, handles := range i.byPoint {
		next.byPoint[point] = maps.Clone(handles)
	}
	return next
}

func (i OrdinaryTiltIndex) Equal(other OrdinaryTiltIndex) bool {
	return maps.Equal(i.byHandle, other.byHandle)
}
