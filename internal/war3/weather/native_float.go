package weather

import (
	"fmt"
	"math"
)

func inputError(message string) error { return fmt.Errorf("%w：%s", ErrInput, message) }
func finite(v float32) bool           { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }

// 原ftoui3将f32扩成f64后取signed64的低DWORD，异常哨兵的低字为0。
func unsigned(v float32) uint32 {
	q := float64(v)
	if math.IsNaN(q) || q < -0x1p63 || q >= 0x1p63 {
		return 0
	}
	return uint32(int64(q))
}
func identity() [12]float32 { return [12]float32{1, 0, 0, 0, 1, 0, 0, 0, 1} }
func validRect(r RectNative) bool {
	return finite(r[0]) && finite(r[1]) && finite(r[2]) && finite(r[3]) && r[0] <= r[2] && r[1] <= r[3]
}
func radians(v float32) float32 { return float32(v * math.Float32frombits(0x3c8efa35)) }

// f32表达式中的显式转换保逐条SSE落存，禁止融合乘加。
func signedWord(v uint32) float32 {
	x := math.Float32frombits(v&0x7fffff | 0x3f800000)
	if int32(v) < 0 {
		return float32(2 - x)
	}
	return float32(x - 2)
}
func unitWord(v uint32) float32 { return float32(math.Float32frombits(v&0x7fffff|0x3f800000) - 1) }
