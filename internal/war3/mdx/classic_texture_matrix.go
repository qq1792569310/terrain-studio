package mdx

// 以下核按4BAA10/4BAA70/4BAB10/4BA2C0保原x87计算和显式内存落位。
// 普通Go f64承载原53bit中间值；每个float32转换都对应原fst/fstp位置。
func classicIdentity48() ClassicMatrix48 { return ClassicMatrix48{0: 1, 4: 1, 8: 1} }

func classicTranslate48(m *ClassicMatrix48, v [3]float32) {
	x := float64(m[3])*float64(v[1]) + float64(m[6])*float64(v[2])
	x = x + float64(m[0])*float64(v[0])
	m[9] = float32(x + float64(m[9]))
	y := float64(m[4])*float64(v[1]) + float64(m[1])*float64(v[0])
	y = y + float64(m[7])*float64(v[2])
	m[10] = float32(y + float64(m[10]))
	z := float64(m[5])*float64(v[1]) + float64(m[2])*float64(v[0])
	z = z + float64(m[8])*float64(v[2])
	m[11] = float32(z + float64(m[11]))
}
func classicScale48(m *ClassicMatrix48, v [3]float32) {
	for c := 0; c < 3; c++ {
		for r := 0; r < 3; r++ {
			m[c*3+r] = float32(float64(m[c*3+r]) * float64(v[c]))
		}
	}
}

func classicQuaternion48(q [4]float32) ClassicMatrix48 {
	x, y, z, w := float64(q[0]), float64(q[1]), float64(q[2]), float64(q[3])
	x2, y2 := x+x, y+y
	z2 := float64(float32(z + z))
	xw := float32(x2 * w)
	yw := float32(y2 * w)
	zw := float32(z2 * w)
	xx := float32(x2 * x)
	xy := float32(y2 * x)
	xz := float32(z2 * x)
	yy := y2 * y
	yz := float32(z2 * y)
	zz := z2 * z
	zzStored := float32(zz)
	return ClassicMatrix48{
		float32(1 - (zz + yy)), float32(float64(xy) + float64(zw)), float32(float64(xz) - float64(yw)),
		float32(float64(xy) - float64(zw)), float32(1 - (float64(zzStored) + float64(xx))), float32(float64(yz) + float64(xw)),
		float32(float64(xz) + float64(yw)), float32(float64(yz) - float64(xw)), float32(1 - (yy + float64(xx))), 0, 0, 0,
	}
}

// 4BA2C0参数a2为右矩阵、a3为左矩阵，逐分量保持原乘加次序。
func classicMultiply48(left, right ClassicMatrix48) (out ClassicMatrix48) {
	a, b := right, left
	out[11] = float32(((float64(a[10])*float64(b[5]) + float64(a[9])*float64(b[2])) + float64(b[8])*float64(a[11])) + float64(b[11]))
	out[10] = float32(((float64(a[10])*float64(b[4]) + float64(a[9])*float64(b[1])) + float64(a[11])*float64(b[7])) + float64(b[10]))
	out[9] = float32(((float64(b[6])*float64(a[11]) + float64(a[10])*float64(b[3])) + float64(a[9])*float64(b[0])) + float64(b[9]))
	out[8] = float32((float64(a[8])*float64(b[8]) + float64(a[6])*float64(b[2])) + float64(a[7])*float64(b[5]))
	out[7] = float32((float64(a[8])*float64(b[7]) + float64(a[7])*float64(b[4])) + float64(a[6])*float64(b[1]))
	out[6] = float32((float64(a[6])*float64(b[0]) + float64(b[6])*float64(a[8])) + float64(b[3])*float64(a[7]))
	out[5] = float32((float64(b[8])*float64(a[5]) + float64(a[3])*float64(b[2])) + float64(a[4])*float64(b[5]))
	out[4] = float32((float64(a[3])*float64(b[1]) + float64(a[5])*float64(b[7])) + float64(a[4])*float64(b[4]))
	out[3] = float32((float64(b[6])*float64(a[5]) + float64(b[3])*float64(a[4])) + float64(a[3])*float64(b[0]))
	out[2] = float32((float64(a[1])*float64(b[5]) + float64(a[2])*float64(b[8])) + float64(a[0])*float64(b[2]))
	out[1] = float32((float64(a[2])*float64(b[7]) + float64(a[1])*float64(b[4])) + float64(b[1])*float64(a[0]))
	out[0] = float32((float64(a[0])*float64(b[0]) + float64(a[2])*float64(b[6])) + float64(a[1])*float64(b[3]))
	return
}

func (d *ClassicDefinition) sampleTextureMatrix(trs classicTRS, time ClassicTime) (out ClassicMatrix48) {
	return d.sampleTextureMatrixTimes(trs, time, time, time)
}

func (d *ClassicDefinition) sampleTextureMatrixTimes(trs classicTRS, rotationTime, scalingTime, translationTime ClassicTime) (out ClassicMatrix48) {
	out = classicIdentity48()
	center := [3]float32{.5, .5, 0}
	negative := [3]float32{-.5, -.5, 0}
	if _, _, _, count, _ := trs.rotation.texturePair(rotationTime, d.sequences, d.globals, d.info.MaterialDomain); count > 0 {
		q := trs.rotation.textureRotation(rotationTime, d.sequences, d.globals, d.info.MaterialDomain)
		classicTranslate48(&out, center)
		out = classicMultiply48(out, classicQuaternion48(q))
		classicTranslate48(&out, negative)
	}
	if _, _, _, count, _ := trs.scaling.texturePair(scalingTime, d.sequences, d.globals, d.info.MaterialDomain); count > 0 {
		s := trs.scaling.textureVector(scalingTime, d.sequences, d.globals, [3]float32{1, 1, 1}, d.info.MaterialDomain)
		classicTranslate48(&out, center)
		classicScale48(&out, s)
		classicTranslate48(&out, negative)
	}
	if _, _, _, count, _ := trs.translation.texturePair(translationTime, d.sequences, d.globals, d.info.MaterialDomain); count > 0 {
		t := trs.translation.textureVector(translationTime, d.sequences, d.globals, [3]float32{}, d.info.MaterialDomain)
		classicTranslate48(&out, t)
	}
	return
}
