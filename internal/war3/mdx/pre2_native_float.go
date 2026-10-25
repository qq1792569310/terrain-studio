package mdx

import (
	"fmt"
	"math"
	"math/big"
)

// 与原x87合同一致，每条算术保64位有效数，FST才直接舍入到f32。
func p2num() *big.Float                { return new(big.Float).SetPrec(64).SetMode(big.ToNearestEven) }
func p2f(v float32) *big.Float         { return p2num().SetFloat64(float64(v)) }
func p2i(v int64) *big.Float           { return p2num().SetInt64(v) }
func p2add(a, b *big.Float) *big.Float { return p2num().Add(a, b) }
func p2sub(a, b *big.Float) *big.Float { return p2num().Sub(a, b) }
func p2mul(a, b *big.Float) *big.Float { return p2num().Mul(a, b) }
func p2div(a, b *big.Float) *big.Float { return p2num().Quo(a, b) }
func p2store(a *big.Float) float32     { v, _ := a.Float32(); return v }
func p2finite(v float32) bool          { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }
func p2err(message string) error       { return fmt.Errorf("%w：%s", ErrPRE2Input, message) }
func p2trunc(v *big.Float) (int32, error) {
	if v.IsInf() {
		return 0, p2err("整数转换溢出")
	}
	n, _ := v.Int(nil)
	if !n.IsInt64() || n.Int64() < math.MinInt32 || n.Int64() > math.MaxInt32 {
		return 0, p2err("整数转换超过int32")
	}
	return int32(n.Int64()), nil
}

// PRE2PublishDelta保原signed32差、首次/暂停门及两次f32存储；与动画倍率分域。
func PRE2PublishDelta(currentMS, previousMS int32, first, paused bool) float32 {
	if first || paused {
		return 0
	}
	delta := int32(uint32(currentMS) - uint32(previousMS))
	stored := p2store(p2mul(p2i(int64(delta)), p2f(1)))
	return p2store(p2mul(p2f(stored), p2f(math.Float32frombits(0x3a83126f))))
}

// 原_CIpow返回扩展值后立即取倒数，直到原4B2508才存f32。
func p2sequenceWeight(rarity float32) (float32, error) {
	if !p2finite(rarity) {
		return 0, p2err("SEQS rarity不是有限值")
	}
	if rarity > 16384 {
		return 0, nil
	}
	if rarity < -16384 {
		return 0, p2err("SEQS rarity归权溢出")
	}
	whole := int64(math.Floor(float64(rarity)))
	fraction := p2high().Sub(p2high().SetFloat64(float64(rarity)), p2high().SetInt64(whole))
	// ln2=2*atanh(1/3)，384位中间值只在_CIpow叶出口落64位。
	x := p2high().Quo(p2high().SetInt64(1), p2high().SetInt64(3))
	xx := p2high().Mul(x, x)
	term := p2high().Set(x)
	ln2 := p2high()
	for k := int64(0); k < 256; k++ {
		ln2.Add(ln2, p2high().Quo(term, p2high().SetInt64(2*k+1)))
		term.Mul(term, xx)
	}
	ln2.Mul(ln2, p2high().SetInt64(2))
	argument := p2high().Mul(fraction, ln2)
	term = p2high().SetInt64(1)
	sum := p2high().SetInt64(1)
	for n := int64(1); n < 256; n++ {
		term.Quo(p2high().Mul(term, argument), p2high().SetInt64(n))
		sum.Add(sum, term)
		if term.MantExp(nil) < -380 {
			break
		}
	}
	power := p2num().SetMantExp(p2num().Set(sum), int(whole))
	value := p2store(p2div(p2f(1), power))
	if !p2finite(value) {
		return 0, p2err("SEQS rarity归权超过f32")
	}
	return value, nil
}
