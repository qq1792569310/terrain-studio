package mdx

var mdlNodeProperties = []string{"ObjectId", "Parent", "DontInherit", "Billboarded", "BillboardedLockX", "BillboardedLockY", "BillboardedLockZ", "CameraAnchored", "Translation", "Rotation", "Scaling"}
var mdlNodeFlags = map[string]uint32{"Billboarded": 8, "BillboardedLockX": 16, "BillboardedLockY": 32, "BillboardedLockZ": 64, "CameraAnchored": 128, "EmitterUsesMDL": 0x8000, "EmitterUsesTGA": 0x10000, "Unshaded": 0x8000, "SortPrimsFarZ": 0x10000, "LineEmitter": 0x20000, "Unfogged": 0x40000, "ModelSpace": 0x80000, "XYQuad": 0x100000}
var mdlKindFlags = map[string]uint32{"Bone": 0x100, "Light": 0x200, "EventObject": 0x400, "Attachment": 0x800, "ParticleEmitter": 0x1000, "ParticleEmitter2": 0x1000, "CollisionShape": 0x2000, "RibbonEmitter": 0x4000}

func mdlAllowedNode(e *mdlEntry, properties ...string) error {
	return e.allowed(append(append([]string(nil), mdlNodeProperties...), properties...)...)
}
func mdlEncodeNode(e *mdlEntry) ([]byte, error) {
	if len(e.head) != 1 || e.head[0].kind != 's' {
		return nil, e.errorf("节点需要名称字符串")
	}
	var b mdlBinary
	if err := b.str(e.head[0].text, 80); err != nil {
		return nil, e.errorf("%v", err)
	}
	id, err := e.intProp("ObjectId", -1)
	if err != nil {
		return nil, err
	}
	parent, err := e.intProp("Parent", -1)
	if err != nil {
		return nil, err
	}
	b.u32(uint32(id))
	b.u32(uint32(parent))
	flags, err := e.flags(mdlNodeFlags)
	if err != nil {
		return nil, err
	}
	inherit, err := e.unique("DontInherit")
	if err != nil {
		return nil, err
	}
	if inherit != nil {
		if err = inherit.allowed("Translation", "Rotation", "Scaling"); err != nil {
			return nil, err
		}
		v, err := inherit.flags(map[string]uint32{"Translation": 1, "Rotation": 4, "Scaling": 2})
		if err != nil {
			return nil, err
		}
		flags |= v
	}
	flags |= mdlKindFlags[e.token.text]
	b.u32(flags)
	for _, track := range []struct {
		name, tag string
		dim       int
	}{{"Translation", "KGTR", 3}, {"Rotation", "KGRT", 4}, {"Scaling", "KGSC", 3}} {
		p, err := e.unique(track.name)
		if err != nil {
			return nil, err
		}
		if p != nil && !mdlIsTrack(p) {
			return nil, p.errorf("通用节点变换需要动画轨道")
		}
		raw, err := mdlEncodeTrack(p, track.tag, track.dim, false, false)
		if err != nil {
			return nil, err
		}
		b = append(b, raw...)
	}
	return mdlRecord(b), nil
}
func mdlAppendTracks(b *mdlBinary, e *mdlEntry, fields []struct {
	name, tag      string
	dim            int
	integer, color bool
}) error {
	for _, field := range fields {
		p, err := e.unique(field.name)
		if err != nil {
			return err
		}
		value, err := mdlEncodeTrack(p, field.tag, field.dim, field.integer, field.color)
		if err != nil {
			return err
		}
		*b = append(*b, value...)
	}
	return nil
}
func mdlEncodeBone(e *mdlEntry) ([]byte, error) {
	if err := mdlAllowedNode(e, "GeosetId", "GeosetAnimId"); err != nil {
		return nil, err
	}
	node, err := mdlEncodeNode(e)
	if err != nil {
		return nil, err
	}
	b := mdlBinary(node)
	geo, err := e.intProp("GeosetId", -1)
	if err != nil {
		return nil, err
	}
	anim, err := e.intProp("GeosetAnimId", geo)
	if err != nil {
		return nil, err
	}
	b.u32(uint32(geo))
	b.u32(uint32(anim))
	return b, nil
}
func mdlEncodeHelper(e *mdlEntry) ([]byte, error) {
	if err := mdlAllowedNode(e); err != nil {
		return nil, err
	}
	return mdlEncodeNode(e)
}
func mdlEncodeAttachment(e *mdlEntry) ([]byte, error) {
	if err := mdlAllowedNode(e, "Path", "AttachmentID", "Visibility"); err != nil {
		return nil, err
	}
	node, err := mdlEncodeNode(e)
	if err != nil {
		return nil, err
	}
	b := mdlBinary(node)
	path, err := e.stringProp("Path", "")
	if err != nil {
		return nil, err
	}
	if err = b.str(path, 260); err != nil {
		return nil, e.errorf("%v", err)
	}
	id, err := e.intProp("AttachmentID", 0)
	if err != nil {
		return nil, err
	}
	b.u32(uint32(id))
	visibility, err := e.unique("Visibility")
	if err != nil {
		return nil, err
	}
	track, err := mdlEncodeTrack(visibility, "KATV", 1, false, false)
	if err != nil {
		return nil, err
	}
	b = append(b, track...)
	return mdlRecord(b), nil
}
func mdlEncodeEvent(e *mdlEntry) ([]byte, error) {
	if err := mdlAllowedNode(e, "EventTrack"); err != nil {
		return nil, err
	}
	node, err := mdlEncodeNode(e)
	if err != nil {
		return nil, err
	}
	track, err := e.unique("EventTrack")
	if err != nil {
		return nil, err
	}
	if track == nil {
		return nil, e.errorf("缺少EventTrack")
	}
	var frames []uint32
	global := int32(-1)
	for _, p := range track.children {
		if p.token.text == "GlobalSeqId" {
			global, err = mdlIntValue(p, -1)
			if err != nil {
				return nil, err
			}
			continue
		}
		if p.token.kind != 'n' || len(p.head) != 1 || p.block {
			return nil, p.errorf("EventTrack只接受帧与GlobalSeqId")
		}
		v, err := mdlInteger(p.head[0])
		if err != nil {
			return nil, err
		}
		frames = append(frames, uint32(v))
	}
	if err = mdlCount(track, len(frames)); err != nil {
		return nil, err
	}
	if len(frames) == 0 {
		return nil, track.errorf("原经典事件轨道不接受0帧")
	}
	b := mdlBinary(node)
	b = append(b, "KEVT"...)
	b.u32(uint32(len(frames)))
	b.u32(uint32(global))
	for _, v := range frames {
		b.u32(v)
	}
	return b, nil
}
func mdlEncodeCollision(e *mdlEntry) ([]byte, error) {
	if err := mdlAllowedNode(e, "Box", "Sphere", "Plane", "Cylinder", "Vertices", "BoundsRadius", "Length", "Width"); err != nil {
		return nil, err
	}
	node, err := mdlEncodeNode(e)
	if err != nil {
		return nil, err
	}
	b := mdlBinary(node)
	kind := int(-1)
	for i, name := range []string{"Box", "Cylinder", "Sphere", "Plane"} {
		p, err := e.unique(name)
		if err != nil {
			return nil, err
		}
		if p != nil {
			if kind != -1 || len(p.head) != 0 || p.block {
				return nil, p.errorf("碰撞形状类型重复或非法")
			}
			kind = i
		}
	}
	if kind < 0 {
		return nil, e.errorf("缺少碰撞形状类型")
	}
	b.u32(uint32(kind))
	vertex, err := e.unique("Vertices")
	if err != nil {
		return nil, err
	}
	if kind != 3 {
		values, err := mdlArray(vertex, 3)
		if err != nil {
			return nil, err
		}
		need := 3
		if kind == 0 || kind == 1 {
			need = 6
		}
		if len(values) != need {
			return nil, e.errorf("碰撞顶点数量与原类型不符")
		}
		if kind == 0 {
			b.vec(values)
		} else {
			b.vec(values[:3])
			if kind == 1 {
				b.f32(values[5] - values[2])
			}
		}
	}
	if kind == 1 || kind == 2 {
		v, err := e.scalarProp("BoundsRadius", 0)
		if err != nil {
			return nil, err
		}
		b.f32(v)
	}
	if kind == 3 {
		for _, name := range []string{"Length", "Width"} {
			v, err := e.scalarProp(name, 0)
			if err != nil {
				return nil, err
			}
			b.f32(v)
		}
	}
	return b, nil
}
