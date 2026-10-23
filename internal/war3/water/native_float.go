package water

import (
	"fmt"
	"math"
	"math/big"
	"math/bits"
)

// 每条原x87算术独立落64位有效数；不经float64暂存算术结果。
func nativeNumber() *big.Float             { return new(big.Float).SetPrec(64).SetMode(big.ToNearestEven) }
func native32(v float32) *big.Float        { return nativeNumber().SetFloat64(float64(v)) }
func nativeInt(v int64) *big.Float         { return nativeNumber().SetInt64(v) }
func nativeAdd(a, b *big.Float) *big.Float { return nativeNumber().Add(a, b) }
func nativeSub(a, b *big.Float) *big.Float { return nativeNumber().Sub(a, b) }
func nativeMul(a, b *big.Float) *big.Float { return nativeNumber().Mul(a, b) }
func nativeDiv(a, b *big.Float) *big.Float { return nativeNumber().Quo(a, b) }

// Float32直接完成一次IEEE二进制32舍入，含次正规数，不先经Float64。
func nativeStore(a *big.Float) float32 { v, _ := a.Float32(); return v }

func finite(v float32) bool        { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }
func invalid(message string) error { return fmt.Errorf("%w：%s", ErrInvalidInput, message) }

// 原_ftol在这些caller只使用EAX；本核拒绝超正常int32域，避免借回绕访问表。
func nativeTruncate(a *big.Float) (int32, error) {
	if a.IsInf() {
		return 0, invalid("整数转换溢出")
	}
	v, _ := a.Int(nil)
	if !v.IsInt64() || v.Int64() < math.MinInt32 || v.Int64() > math.MaxInt32 {
		return 0, invalid("整数转换超出int32")
	}
	return int32(v.Int64()), nil
}

// SecondsFromMilliseconds 使用原K位型0x3A83126F。
// 精确乘积delta×8589935×2^-33只舍入一次，避免float64乘后再转f32的双舍入。
func SecondsFromMilliseconds(delta uint32) float32 {
	product := uint64(delta) * 8589935
	if product == 0 {
		return 0
	}
	length := bits.Len64(product)
	exponent := length - 1 - 33
	shift := length - 24
	var mantissa uint64
	if shift <= 0 {
		mantissa = product << uint(-shift)
	} else {
		mantissa = product >> uint(shift)
		remainder := product & ((uint64(1) << uint(shift)) - 1)
		half := uint64(1) << uint(shift-1)
		if remainder > half || remainder == half && mantissa&1 != 0 {
			mantissa++
		}
	}
	if mantissa == 1<<24 {
		mantissa >>= 1
		exponent++
	}
	return math.Float32frombits(uint32(exponent+127)<<23 | uint32(mantissa)&0x7fffff)
}
