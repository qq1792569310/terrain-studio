package cliff

import (
	"fmt"
	"math"
	"math/big"
)

// 每条原指令独立落RNE64，保float32存储点，不用宿主FMA重排。
func number() *big.Float             { return new(big.Float).SetPrec(64).SetMode(big.ToNearestEven) }
func n32(x float32) *big.Float       { return number().SetFloat64(float64(x)) }
func ni(x int64) *big.Float          { return number().SetInt64(x) }
func add(a, b *big.Float) *big.Float { return number().Add(a, b) }
func sub(a, b *big.Float) *big.Float { return number().Sub(a, b) }
func mul(a, b *big.Float) *big.Float { return number().Mul(a, b) }
func div(a, b *big.Float) *big.Float { return number().Quo(a, b) }
func sqr(a *big.Float) *big.Float    { return number().Sqrt(a) }
func store(x *big.Float) float32     { v, _ := x.Float32(); return v }
func finite(x float32) bool          { return !math.IsNaN(float64(x)) && !math.IsInf(float64(x), 0) }
func trunc(x *big.Float) (int64, error) {
	if x.IsInf() {
		return 0, fault(UnsupportedDomain, "ftol", "转换为无穷")
	}
	i, _ := x.Int(nil)
	if !i.IsInt64() {
		return 0, fault(UnsupportedDomain, "ftol", "超出int64")
	}
	return i.Int64(), nil
}
func fault(code ErrorCode, stage, message string) error {
	return &Error{Code: code, Stage: stage, Cause: fmt.Errorf("%s", message)}
}
func (e *Error) Error() string { return fmt.Sprintf("崖坡%s：%v", e.Stage, e.Cause) }
func (e *Error) Unwrap() error { return e.Cause }
func norm(v Vec3) (Vec3, error) {
	x, y, z := n32(v[0]), n32(v[1]), n32(v[2])
	l := add(add(mul(x, x), mul(y, y)), mul(z, z))
	if l.Sign() <= 0 {
		return Vec3{}, fault(UnsupportedDomain, "normal", "原规范化长度为零")
	}
	r := div(ni(1), sqr(l))
	out := Vec3{store(mul(x, r)), store(mul(y, r)), store(mul(z, r))}
	for _, q := range out {
		if !finite(q) {
			return Vec3{}, fault(UnsupportedDomain, "normal", "规范化非有限")
		}
	}
	return out, nil
}

// 使用精确有理数Taylor上下界，直到两端舍入到同一RNE64值；不是CPU FSIN oracle。
func sincos(x float32) (*big.Float, *big.Float, error) {
	if !finite(x) || math.Abs(float64(x)) > 16 {
		return nil, nil, fault(UnsupportedDomain, "trig", "参考角范围无效")
	}
	if x == 0 {
		return n32(x), ni(1), nil
	}
	xr := new(big.Rat).SetFloat64(float64(x))
	xx := new(big.Rat).Mul(xr, xr)
	calc := func(cos bool) (*big.Float, error) {
		term := new(big.Rat).Set(xr)
		if cos {
			term.SetInt64(1)
		}
		sum := new(big.Rat)
		for k := 0; k < 512; k++ {
			sum.Add(sum, term)
			a, b := 2*k+2, 2*k+3
			if cos {
				a, b = 2*k+1, 2*k+2
			}
			next := new(big.Rat).Mul(term, xx)
			next.Quo(next, new(big.Rat).SetInt64(int64(a*b)))
			next.Neg(next)
			if k > 20 {
				lo := new(big.Rat).Set(sum)
				hi := new(big.Rat).Add(sum, next)
				if lo.Cmp(hi) > 0 {
					lo, hi = hi, lo
				}
				f, g := number().SetRat(lo), number().SetRat(hi)
				if f.Cmp(g) == 0 && f.Signbit() == g.Signbit() {
					return f, nil
				}
			}
			term = next
		}
		return nil, fault(UnsupportedDomain, "trig", "高精度区间未收敛")
	}
	s, e := calc(false)
	if e != nil {
		return nil, nil, e
	}
	c, e := calc(true)
	return s, c, e
}
