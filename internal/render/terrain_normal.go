package render

import (
	"encoding/binary"
	"math"

	"kaijuengine.com/matrix"
)

// 本核只实现KKWE 571CE0普通非ramp分支；静态来源见normal-kernel封存。
// 原核缺一侧邻点便保持该轴(跨度1,高差0)，不使用单边差分或cliff层高。
func (t *terrainData) normal(x, y int, patch map[uint32][7]byte) matrix.Vec3 {
	rawHeight := func(xx, yy int) float32 {
		p := t.point(xx, yy, patch)
		return float32(binary.LittleEndian.Uint16(p[:2])&0x3fff)/4 - 2048
	}
	dx, hx, dy, hy := float32(1), float32(0), float32(1), float32(0)
	if x > 0 && x+1 < int(t.source.Width) {
		dx, hx = 256, rawHeight(x+1, y)-rawHeight(x-1, y)
	}
	if y > 0 && y+1 < int(t.source.Height) {
		dy, hy = 256, rawHeight(x, y+1)-rawHeight(x, y-1)
	}
	// 原571EEE..571F10保留两次乘正零再相减，不能代数化成负乘积。
	// 省掉零乘项会把平面正零变为负零，也会丢掉另一轴负坡产生的合法负零。
	zero := float64(0)
	nx := float32(float64(hy)*zero - float64(dy)*float64(hx))
	ny := float32(float64(hx)*zero - float64(hy)*float64(dx))
	nz := float32(dy * dx)
	length := math.Sqrt(float64(nx)*float64(nx) + float64(ny)*float64(ny) + float64(nz)*float64(nz))
	inv := float32(1 / length)
	// 原x分量先使用仍在x87栈中的倒数，另外两分量使用已落float32的倒数。
	return matrix.Vec3{float32(float64(nx) / length), nz * inv, ny * inv}
}
