package cliff

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
)

type GridLayout struct {
	info             GridInfo
	packedX, packedY []uint32
}

func CompileLayout(in GridInput) (*GridLayout, error) {
	if in.Width < 2 || in.Height < 2 || uint64(in.Width)*uint64(in.Height) > uint64(^uint32(0)) || !finite(in.AuthorOrigin[0]) || !finite(in.AuthorOrigin[1]) {
		return nil, fault(InvalidInput, "layout", "形状或作者原点无效")
	}
	l := &GridLayout{info: GridInfo{Width: in.Width, Height: in.Height, CellWidth: in.Width - 1, CellHeight: in.Height - 1, ChunkWidth: (in.Width + 2) / 4, ChunkHeight: (in.Height + 2) / 4, AuthorOrigin: in.AuthorOrigin}}
	// 线性writer的极值在两个端点，先证明全部_ftol输入可表示。
	for _, i := range []PointID{0, PointID(uint64(in.Width)*uint64(in.Height) - 1)} {
		if _, e := l.PackedXY(i); e != nil {
			return nil, e
		}
	}
	// 仅缓存有界的两条轴，不持第二张点图；宽高更大仍走同一原指令核。
	if uint64(in.Width)+uint64(in.Height) <= 65536 {
		l.packedX = make([]uint32, in.Width)
		l.packedY = make([]uint32, in.Height)
		for i := range l.packedX {
			v, e := packedCoordinate(uint32(i), in.AuthorOrigin[0])
			if e != nil {
				return nil, e
			}
			l.packedX[i] = v
		}
		for i := range l.packedY {
			v, e := packedCoordinate(uint32(i), in.AuthorOrigin[1])
			if e != nil {
				return nil, e
			}
			l.packedY[i] = v
		}
	}
	l.info.NativeOrigin, _ = l.PointXY(0)
	var b [16]byte
	binary.LittleEndian.PutUint32(b[:], in.Width)
	binary.LittleEndian.PutUint32(b[4:], in.Height)
	binary.LittleEndian.PutUint32(b[8:], math.Float32bits(in.AuthorOrigin[0]))
	binary.LittleEndian.PutUint32(b[12:], math.Float32bits(in.AuthorOrigin[1]))
	l.info.Key = sha256.Sum256(append([]byte("R6/GridLayout/1"), b[:]...))
	return l, nil
}
func (l *GridLayout) Info() GridInfo {
	if l == nil {
		return GridInfo{}
	}
	return l.info
}
func (l *GridLayout) AuthorOrigin() Vec2 { return l.info.AuthorOrigin }
func (l *GridLayout) NativeOrigin() Vec2 { return l.info.NativeOrigin }
func (l *GridLayout) validPoint(id PointID) bool {
	return l != nil && uint64(id) < uint64(l.info.Width)*uint64(l.info.Height)
}
func (l *GridLayout) PackedXY(id PointID) (uint32, error) {
	if !l.validPoint(id) {
		return 0, fault(InvalidInput, "packed", "点索引越界")
	}
	coords := [2]uint32{uint32(id) % l.info.Width, uint32(id) / l.info.Width}
	if l.packedX != nil {
		return (l.packedY[coords[1]] | l.packedX[coords[0]]<<9) << 14, nil
	}
	var v [2]uint32
	for a := range coords {
		q := mul(add(add(mul(ni(int64(coords[a])), ni(128)), n32(l.info.AuthorOrigin[a])), ni(32768)), n32(1.0/128))
		i, e := trunc(q)
		if e != nil {
			return 0, e
		}
		v[a] = uint32(i)
	}
	return (v[1] | v[0]<<9) << 14, nil
}

func packedCoordinate(i uint32, origin float32) (uint32, error) {
	v, e := trunc(mul(add(add(mul(ni(int64(i)), ni(128)), n32(origin)), ni(32768)), n32(1.0/128)))
	return uint32(v), e
}
func (l *GridLayout) PointXY(id PointID) (Vec2, error) {
	p, e := l.PackedXY(id)
	if e != nil {
		return Vec2{}, e
	}
	return Vec2{math.Float32frombits(0x47800000|((p>>9)&0x7fc000)) - 98304, math.Float32frombits(0x47800000|(p&0x7fc000)) - 98304}, nil
}
func (l *GridLayout) chunk(id ChunkID) (uint32, uint32, error) {
	if l == nil || uint64(id) >= uint64(l.info.ChunkWidth)*uint64(l.info.ChunkHeight) {
		return 0, 0, fault(InvalidInput, "chunk", "chunk越界")
	}
	return uint32(id) % l.info.ChunkWidth, uint32(id) / l.info.ChunkWidth, nil
}
func (l *GridLayout) NativeChunkBase(id ChunkID) (Vec2, error) {
	x, y, e := l.chunk(id)
	if e != nil {
		return Vec2{}, e
	}
	return Vec2{store(add(n32(l.info.NativeOrigin[0]), ni(int64(x)*512))), store(add(n32(l.info.NativeOrigin[1]), ni(int64(y)*512)))}, nil
}
func (l *GridLayout) ColdChunkOrder() []ChunkID {
	n := l.info.ChunkWidth * l.info.ChunkHeight
	out := make([]ChunkID, n)
	for i := range out {
		out[i] = ChunkID(i)
	}
	return out
}
func (l *GridLayout) NativeCell(p Vec2) (NativeCellSample, error) {
	var q [2]uint32
	for a := range p {
		if !finite(p[a]) {
			return NativeCellSample{}, fault(InvalidInput, "sample", "世界坐标非有限")
		}
		v, e := trunc(div(sub(n32(p[a]), n32(l.info.NativeOrigin[a])), ni(128)))
		if e != nil {
			return NativeCellSample{}, e
		}
		q[a] = uint32(v)
	}
	if q[0] >= l.info.Width || q[1] >= l.info.Height {
		return NativeCellSample{}, fault(UnsupportedDomain, "sample", "原world选点越界")
	}
	id := PointID(q[1]*l.info.Width + q[0])
	alias := uint32(id) & 0x3ffff
	origin, e := l.PointXY(PointID(alias))
	if e != nil {
		return NativeCellSample{}, e
	}
	return NativeCellSample{id, alias, PointID(alias), origin, alias % l.info.Width, alias / l.info.Width}, nil
}
func (l *GridLayout) ObjectCell(p Vec2) ([2]int16, error) {
	var out [2]int16
	for a, v := range p {
		if !finite(v) {
			return out, fault(InvalidInput, "objectCell", "非有限坐标")
		}
		// NativeOrigin为128整数倍；显示查询域内的有效位可由float64精确承载。
		// 保留三处f32落点，减64不能合并，否则负半单位边界会改变。
		shift := float32(float64(v) - 64)
		q := float32((float64(shift)-float64(l.info.NativeOrigin[a]))/128 + .5)
		if !finite(q) {
			return out, fault(UnsupportedDomain, "objectCell", "转换溢出")
		}
		sign := int32(math.Float32bits(q) >> 31)
		mag := float32(math.Abs(float64(q)) + 65536)
		i := int32((math.Float32bits(mag) >> 7) & 0x7fff)
		out[a] = int16((i ^ (-sign)) + sign)
	}
	return out, nil
}
func (l *GridLayout) cellPoints(id CellID) ([4]PointID, error) {
	if l == nil || uint64(id) >= uint64(l.info.CellWidth)*uint64(l.info.CellHeight) {
		return [4]PointID{}, fault(InvalidInput, "cell", "格索引越界")
	}
	x, y := uint32(id)%l.info.CellWidth, uint32(id)/l.info.CellWidth
	i := PointID(y*l.info.Width + x)
	return [4]PointID{i, i + 1, i + PointID(l.info.Width), i + PointID(l.info.Width) + 1}, nil
}
func (l *GridLayout) AuthorBrushPoint(hit SurfaceHit) ([2]float64, error) {
	points, e := l.cellPoints(hit.Cell)
	if e != nil || hit.Triangle > 1 {
		if e == nil {
			e = fault(InvalidInput, "brush", "三角编号无效")
		}
		return [2]float64{}, e
	}
	tri := [2][3]int{{0, 1, 2}, {2, 1, 3}}
	var sum float64
	var out [2]float64
	for j, b := range hit.Barycentric {
		if !finite(b) || b < -.00001 || b > 1.00001 {
			return out, fault(InvalidInput, "brush", "重心无效")
		}
		sum += float64(b)
		p := points[tri[hit.Triangle][j]]
		out[0] += float64(b) * (float64(l.info.AuthorOrigin[0]) + float64(uint32(p)%l.info.Width)*128)
		out[1] += float64(b) * (float64(l.info.AuthorOrigin[1]) + float64(uint32(p)/l.info.Width)*128)
	}
	if math.Abs(sum-1) > .00001 {
		return [2]float64{}, fault(InvalidInput, "brush", "重心和不是1")
	}
	return out, nil
}
