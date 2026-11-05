package cliff

import (
	"math"
	"sync"
)

type matrix16 [16]float32

func terrainAngle() float32 {
	unit := store(mul(n32(math.Float32frombits(0x40490fdb)), n32(math.Float32frombits(0x3bb60b61))))
	return store(mul(n32(unit), n32(-90)))
}
func rotation(angle float32) (matrix16, error) {
	s, c, e := sincos(angle)
	if e != nil {
		return matrix16{}, e
	}
	x, y, z := n32(0), n32(0), n32(1)
	t := n32(store(sub(ni(1), c)))
	xy, zy, zx := mul(y, x), mul(z, y), mul(z, x)
	xs, ys, zs := n32(store(mul(x, s))), n32(store(mul(y, s))), mul(z, s)
	txz := mul(t, zx)
	m := matrix16{15: 1}
	m[0] = store(add(mul(mul(x, x), t), c))
	m[1] = store(add(mul(t, xy), zs))
	m[2] = store(sub(txz, ys))
	m[4] = store(sub(mul(t, xy), zs))
	m[5] = store(add(mul(mul(y, y), t), c))
	m[6] = store(add(mul(t, zy), xs))
	m[8] = store(add(n32(store(txz)), ys))
	m[9] = store(sub(mul(t, zy), xs))
	m[10] = store(add(mul(mul(z, z), t), c))
	return m, nil
}

// 地形旋转角是常量，原高精度sincos逐项展开很贵；同输入同输出，只算一次。
var terrainRotation = sync.OnceValues(func() (matrix16, error) { return rotation(terrainAngle()) })

func worldMatrix(anchor Vec3) (matrix16, matrix16, error) {
	r, e := terrainRotation()
	if e != nil {
		return matrix16{}, matrix16{}, e
	}
	b := matrix16{0: 1, 5: 1, 10: 1, 15: 1, 12: anchor[0], 13: anchor[1], 14: anchor[2]}
	return matrixMultiply(r, b), r, nil
}
func transform(m matrix16, p Vec3) (Vec3, error) {
	x, y, z := n32(p[0]), n32(p[1]), n32(p[2])
	out := Vec3{store(add(add(add(mul(n32(m[8]), z), mul(n32(m[4]), y)), mul(n32(m[0]), x)), n32(m[12]))), store(add(add(add(mul(n32(m[9]), z), mul(n32(m[1]), x)), mul(n32(m[5]), y)), n32(m[13]))), store(add(add(add(mul(n32(m[10]), z), mul(n32(m[2]), x)), mul(n32(m[6]), y)), n32(m[14])))}
	for _, v := range out {
		if !finite(v) {
			return Vec3{}, fault(UnsupportedDomain, "matrix", "变换非有限")
		}
	}
	return out, nil
}

// 原73D450的16项指令树逐项转写，所有输出均先存float32。
func matrixMultiply(a, b matrix16) matrix16 {
	var c matrix16
	c[0] = store(add(add(add(mul(n32(b[12]), n32(a[3])), mul(n32(b[8]), n32(a[2]))), mul(n32(a[1]), n32(b[4]))), mul(n32(a[0]), n32(b[0]))))
	c[1] = store(add(add(add(mul(n32(a[3]), n32(b[13])), mul(n32(a[2]), n32(b[9]))), mul(n32(b[5]), n32(a[1]))), mul(n32(b[1]), n32(a[0]))))
	c[2] = store(add(add(add(mul(n32(a[3]), n32(b[14])), mul(n32(a[2]), n32(b[10]))), mul(n32(b[6]), n32(a[1]))), mul(n32(b[2]), n32(a[0]))))
	c[3] = store(add(add(add(mul(n32(a[2]), n32(b[11])), mul(n32(a[3]), n32(b[15]))), mul(n32(a[0]), n32(b[3]))), mul(n32(b[7]), n32(a[1]))))
	c[4] = store(add(add(add(mul(n32(a[7]), n32(b[12])), mul(n32(a[6]), n32(b[8]))), mul(n32(a[4]), n32(b[0]))), mul(n32(b[4]), n32(a[5]))))
	c[5] = store(add(add(add(mul(n32(a[7]), n32(b[13])), mul(n32(a[6]), n32(b[9]))), mul(n32(b[5]), n32(a[5]))), mul(n32(b[1]), n32(a[4]))))
	c[6] = store(add(add(add(mul(n32(a[7]), n32(b[14])), mul(n32(a[6]), n32(b[10]))), mul(n32(b[6]), n32(a[5]))), mul(n32(b[2]), n32(a[4]))))
	c[7] = store(add(add(add(mul(n32(a[6]), n32(b[11])), mul(n32(a[7]), n32(b[15]))), mul(n32(a[4]), n32(b[3]))), mul(n32(a[5]), n32(b[7]))))
	c[8] = store(add(add(add(mul(n32(a[11]), n32(b[12])), mul(n32(a[10]), n32(b[8]))), mul(n32(a[8]), n32(b[0]))), mul(n32(b[4]), n32(a[9]))))
	c[9] = store(add(add(add(mul(n32(a[11]), n32(b[13])), mul(n32(a[10]), n32(b[9]))), mul(n32(b[5]), n32(a[9]))), mul(n32(b[1]), n32(a[8]))))
	c[10] = store(add(add(add(mul(n32(a[11]), n32(b[14])), mul(n32(a[10]), n32(b[10]))), mul(n32(b[6]), n32(a[9]))), mul(n32(b[2]), n32(a[8]))))
	c[11] = store(add(add(add(mul(n32(a[10]), n32(b[11])), mul(n32(a[11]), n32(b[15]))), mul(n32(a[8]), n32(b[3]))), mul(n32(a[9]), n32(b[7]))))
	c[12] = store(add(add(add(mul(n32(a[14]), n32(b[8])), mul(n32(a[13]), n32(b[4]))), mul(n32(a[15]), n32(b[12]))), mul(n32(a[12]), n32(b[0]))))
	c[13] = store(add(add(add(mul(n32(a[14]), n32(b[9])), mul(n32(a[12]), n32(b[1]))), mul(n32(a[13]), n32(b[5]))), mul(n32(a[15]), n32(b[13]))))
	c[14] = store(add(add(add(mul(n32(a[14]), n32(b[10])), mul(n32(a[12]), n32(b[2]))), mul(n32(a[13]), n32(b[6]))), mul(n32(a[15]), n32(b[14]))))
	c[15] = store(add(add(add(mul(n32(a[14]), n32(b[11])), mul(n32(a[13]), n32(b[7]))), mul(n32(a[12]), n32(b[3]))), mul(n32(b[15]), n32(a[15]))))
	return c
}
