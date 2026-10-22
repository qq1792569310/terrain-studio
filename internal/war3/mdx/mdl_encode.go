package mdx

import (
	"encoding/binary"
	"fmt"
	"math"
)

// mdlBinary按经典chunk合同编码，随后交现有共享解析器验证，避免另造不一致的渲染AST。
type mdlBinary []byte

func (b *mdlBinary) u32(v uint32) {
	var a [4]byte
	binary.LittleEndian.PutUint32(a[:], v)
	*b = append(*b, a[:]...)
}
func (b *mdlBinary) f32(v float32) { b.u32(math.Float32bits(v)) }
func (b *mdlBinary) vec(v []float32) {
	for _, x := range v {
		b.f32(x)
	}
}
func (b *mdlBinary) str(s string, n int) error {
	if n < 1 {
		return fmt.Errorf("mdl: 内部字符串字段长度非法")
	}
	// 原文本字段经SStrCopy固定容量截断，按源字节而非Unicode字符复制。
	a := make([]byte, n)
	copy(a[:n-1], s)
	*b = append(*b, a...)
	return nil
}
func (b *mdlBinary) chunk(tag string, payload []byte) {
	if len(tag) != 4 {
		panic("内部chunk tag错误")
	}
	*b = append(*b, tag...)
	b.u32(uint32(len(payload)))
	*b = append(*b, payload...)
}
func mdlRecord(body []byte) []byte {
	var b mdlBinary
	b.u32(uint32(len(body) + 4))
	b = append(b, body...)
	return b
}
func (e *mdlEntry) errorf(message string, args ...any) error {
	return fmt.Errorf("mdl: 第%d行第%d列 %s：%s", e.token.line, e.token.column, e.token.text, fmt.Sprintf(message, args...))
}
func (e *mdlEntry) allowed(names ...string) error {
	set := map[string]bool{}
	for _, n := range names {
		set[n] = true
	}
	for _, p := range e.children {
		if !set[p.token.text] {
			return p.errorf("当前经典块不接受该属性")
		}
	}
	return nil
}
func (e *mdlEntry) named(name string) []*mdlEntry {
	var out []*mdlEntry
	for _, p := range e.children {
		if p.token.text == name {
			out = append(out, p)
		}
	}
	return out
}
func (e *mdlEntry) unique(name string) (*mdlEntry, error) {
	values := e.named(name)
	if len(values) > 1 {
		return nil, values[1].errorf("属性重复")
	}
	if len(values) == 0 {
		return nil, nil
	}
	return values[0], nil
}
func mdlNumbers(e *mdlEntry) ([]float64, error) {
	var out []float64
	for _, t := range e.head {
		if t.kind != 'n' {
			return nil, e.errorf("需要数值，实际%q", t.text)
		}
		v, err := t.numeric()
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, e.errorf("数值非有限或非法")
		}
		out = append(out, v)
	}
	for _, child := range e.children {
		if child.token.kind != 'n' && child.token.kind != 0 {
			return nil, child.errorf("向量中需要数值")
		}
		v, err := mdlNumbers(child)
		if err != nil {
			return nil, err
		}
		out = append(out, v...)
	}
	return out, nil
}

func mdlCount(e *mdlEntry, n int) error {
	if len(e.head) == 0 {
		return nil
	}
	if len(e.head) != 1 {
		return e.errorf("需要一个声明计数")
	}
	v, err := mdlInteger(e.head[0])
	if err != nil {
		return err
	}
	if v >= 0 && v != int64(n) {
		e.warnings = append(e.warnings, fmt.Sprintf("第%d行%s声明%d项、实际%d项，遵原读取器按实际数据读取", e.token.line, e.token.text, v, n))
	}
	return nil
}
func mdlArray(e *mdlEntry, dim int) ([]float32, error) {
	if e == nil {
		return nil, fmt.Errorf("mdl: 必需数组缺失")
	}
	if err := mdlCount(e, len(e.children)); err != nil {
		return nil, err
	}
	var out []float32
	for _, p := range e.children {
		if p.token.kind != 0 {
			return nil, p.errorf("数组需要逐项向量")
		}
		v, err := mdlVec(p, dim)
		if err != nil {
			return nil, err
		}
		out = append(out, v...)
	}
	return out, nil
}
func mdlU32Values(e *mdlEntry) ([]uint32, error) {
	values, err := mdlNumbers(e)
	if err != nil {
		return nil, err
	}
	out := make([]uint32, len(values))
	for i, v := range values {
		if v != math.Trunc(v) || v < math.MinInt32 || v > math.MaxUint32 {
			return nil, e.errorf("整数数组值越界")
		}
		out[i] = uint32(int64(v))
	}
	return out, nil
}
func mdlVec(e *mdlEntry, n int) ([]float32, error) {
	values, err := mdlNumbers(e)
	if err != nil {
		return nil, err
	}
	if len(values) != n {
		return nil, e.errorf("数值维度%d，应为%d", len(values), n)
	}
	out := make([]float32, n)
	for i, v := range values {
		x := float32(v)
		if math.IsInf(float64(x), 0) {
			return nil, e.errorf("数值超过float32范围")
		}
		out[i] = x
	}
	return out, nil
}
func mdlInteger(t mdlToken) (int64, error) {
	v, err := t.numeric()
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v != math.Trunc(v) || v < math.MinInt32 || v > math.MaxUint32 {
		return 0, fmt.Errorf("mdl: 第%d行第%d列整数越界/非法", t.line, t.column)
	}
	return int64(v), nil
}
func mdlIntValue(e *mdlEntry, defaultValue int32) (int32, error) {
	if e == nil {
		return defaultValue, nil
	}
	if len(e.head) == 1 && (e.head[0].text == "None" || e.head[0].text == "Multiple") {
		return -1, nil
	}
	if len(e.head) != 1 || e.block {
		return 0, e.errorf("需要一个整数")
	}
	v, err := mdlInteger(e.head[0])
	return int32(v), err
}
func (e *mdlEntry) intProp(name string, def int32) (int32, error) {
	p, err := e.unique(name)
	if err != nil {
		return 0, err
	}
	return mdlIntValue(p, def)
}
func (e *mdlEntry) scalarProp(name string, def float32) (float32, error) {
	p, err := e.unique(name)
	if err != nil {
		return 0, err
	}
	if p == nil {
		return def, nil
	}
	if mdlIsTrack(p) {
		return def, nil
	}
	v, err := mdlVec(p, 1)
	if err != nil {
		return 0, err
	}
	return v[0], nil
}
func (e *mdlEntry) vectorProp(name string, def []float32) ([]float32, error) {
	p, err := e.unique(name)
	if err != nil {
		return nil, err
	}
	if p == nil || mdlIsTrack(p) {
		return append([]float32(nil), def...), nil
	}
	return mdlVec(p, len(def))
}
func (e *mdlEntry) stringProp(name, def string) (string, error) {
	p, err := e.unique(name)
	if err != nil {
		return "", err
	}
	if p == nil {
		return def, nil
	}
	if len(p.head) != 1 || p.head[0].kind != 's' || p.block {
		return "", p.errorf("需要一个字符串")
	}
	return p.head[0].text, nil
}
func (e *mdlEntry) flags(names map[string]uint32) (uint32, error) {
	var flags uint32
	for _, p := range e.children {
		if bit, ok := names[p.token.text]; ok {
			if p.block || len(p.head) != 0 {
				return 0, p.errorf("此标志不接受值")
			}
			flags |= bit
		}
	}
	return flags, nil
}
func mdlIsTrack(e *mdlEntry) bool {
	if e == nil || !e.block || len(e.head) != 1 || e.head[0].kind != 'n' || e.static {
		return false
	}
	if len(e.children) == 0 {
		return true
	}
	for _, child := range e.children {
		if child.key || child.token.text == "DontInterp" || child.token.text == "Linear" || child.token.text == "Hermite" || child.token.text == "Bezier" || child.token.text == "GlobalSeqId" {
			return true
		}
	}
	return false
}

func mdlEncodeTrackValue(b *mdlBinary, e *mdlEntry, dim int, integer, colorReverse bool) error {
	if integer {
		values, err := mdlU32Values(e)
		if err != nil {
			return err
		}
		if len(values) != dim {
			return e.errorf("整数轨道维度不符")
		}
		for _, v := range values {
			b.u32(v)
		}
		return nil
	}
	values, err := mdlVec(e, dim)
	if err != nil {
		return err
	}
	if colorReverse && dim == 3 {
		values[0], values[2] = values[2], values[0]
	}
	b.vec(values)
	return nil
}
func mdlExtent(e *mdlEntry) ([]byte, error) {
	radius, err := e.scalarProp("BoundsRadius", 0)
	if err != nil {
		return nil, err
	}
	lo, err := e.vectorProp("MinimumExtent", []float32{0, 0, 0})
	if err != nil {
		return nil, err
	}
	hi, err := e.vectorProp("MaximumExtent", []float32{0, 0, 0})
	if err != nil {
		return nil, err
	}
	var b mdlBinary
	b.f32(radius)
	b.vec(lo)
	b.vec(hi)
	return b, nil
}

// 轨道的帧/全局序列ID/整数payload保持原位模式；不量化时间或偷偷排序。
func mdlEncodeTrack(e *mdlEntry, tag string, dim int, integer, colorReverse bool) ([]byte, error) {
	if !mdlIsTrack(e) {
		return nil, nil
	}
	count, err := mdlInteger(e.head[0])
	if err != nil || count < 0 || count > int64(MaxAnimationKeys) {
		return nil, e.errorf("轨道键数越界")
	}
	interpolation := uint32(2)
	global := int32(-1)
	modeCount := 0
	var keys []*mdlEntry
	tangents := map[*mdlEntry][2]*mdlEntry{}
	var lastKey *mdlEntry
	for _, p := range e.children {
		if p.key {
			keys = append(keys, p)
			lastKey = p
			continue
		}
		switch p.token.text {
		case "DontInterp", "Linear", "Hermite", "Bezier":
			if p.block || len(p.head) != 0 {
				return nil, p.errorf("插值模式不接受值")
			}
			modeCount++
			interpolation = map[string]uint32{"DontInterp": 0, "Linear": 1, "Hermite": 2, "Bezier": 3}[p.token.text]
		case "GlobalSeqId":
			global, err = mdlIntValue(p, -1)
			if err != nil {
				return nil, err
			}
		case "InTan", "OutTan":
			if lastKey == nil {
				return nil, p.errorf("切线必须跟随对应关键帧")
			}
			pair := tangents[lastKey]
			index := 0
			if p.token.text == "OutTan" {
				index = 1
			}
			if pair[index] != nil {
				return nil, p.errorf("关键帧切线重复")
			}
			pair[index] = p
			tangents[lastKey] = pair
		default:
			return nil, p.errorf("轨道属性不支持")
		}
	}
	if modeCount > 1 {
		return nil, e.errorf("插值模式重复")
	}
	if int64(len(keys)) != count {
		e.warnings = append(e.warnings, fmt.Sprintf("第%d行%s轨道声明%d键、实际%d键，遵原文本读取器保留实际键", e.token.line, e.token.text, count, len(keys)))
	}
	if len(keys) == 0 {
		return nil, nil
	}
	// 语法树把切线作为轨道相邻项，按原键顺序挂接。
	var b mdlBinary
	b = append(b, tag...)
	b.u32(uint32(len(keys)))
	b.u32(interpolation)
	b.u32(uint32(global))
	for _, key := range keys {
		frame, err := mdlInteger(key.head[0])
		if err != nil {
			return nil, err
		}
		b.u32(uint32(frame))
		value := *key
		value.head = key.head[1:]
		if err := mdlEncodeTrackValue(&b, &value, dim, integer, colorReverse); err != nil {
			return nil, err
		}
		if interpolation >= 2 {
			pair := tangents[key]
			if pair[0] == nil || pair[1] == nil {
				return nil, key.errorf("三次插值缺少InTan/OutTan")
			}
			for _, tan := range pair {
				if err := mdlEncodeTrackValue(&b, tan, dim, integer, colorReverse); err != nil {
					return nil, err
				}
			}
		} else if tangents[key][0] != nil || tangents[key][1] != nil {
			return nil, key.errorf("非三次插值不能带切线")
		}
	}
	return b, nil
}
