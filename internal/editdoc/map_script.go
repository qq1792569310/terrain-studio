package editdoc

import (
	"bytes"
	"strconv"
)

// cameraScriptMembers 是WE写出脚本的两处位置；两处都在时各自改写。
var cameraScriptMembers = []string{"war3map.j", `scripts\war3map.j`}

// cameraScriptMargin 是WE写SetCameraBounds时在W3I镜头四点外加的默认边距（X 512、Y 256）；
// 四张实图（LostTemple、BootyBay、IceCrown、Duskwood）脚本数字均为W3I四点外扩此值。
var cameraScriptMargin = [2]float32{512, 256}

// 八个数按W3I四点顺序（左下、右上、左上、右下）各取x、y；左／下外扩为减，右／上为加。
var cameraScriptSign = [4][2]float32{{-1, -1}, {1, 1}, {-1, 1}, {1, -1}}

// scriptLiteral 是一个参数开头的数字字面量：start..end含负号与其后空格，sign为原负号写法（正数为空）。
type scriptLiteral struct {
	start, end int
	sign       string
	value      float64
}

// callLiterals 从调用左括号之后的位置i起，取每个顶层参数开头的带符号数字字面量；
// 负号可与数字隔空格（DotA写作“- 7552.0”）。任一参数不以数字开头或括号不闭合时返回false。
func callLiterals(script []byte, i int) ([]scriptLiteral, bool) {
	var args []scriptLiteral
	for depth := 1; depth > 0; {
		for i < len(script) && (script[i] == ' ' || script[i] == '\t') {
			i++
		}
		lit := scriptLiteral{start: i}
		if i < len(script) && script[i] == '-' {
			i++
			for i < len(script) && (script[i] == ' ' || script[i] == '\t') {
				i++
			}
			lit.sign = string(script[lit.start:i])
		}
		digits := i
		for i < len(script) && (script[i] >= '0' && script[i] <= '9' || script[i] == '.') {
			i++
		}
		v, err := strconv.ParseFloat(string(script[digits:i]), 64)
		if err != nil {
			return nil, false
		}
		if lit.sign != "" {
			v = -v
		}
		lit.end, lit.value = i, v
		args = append(args, lit)
		// 跳过本参数其余部分（如 + GetCameraMargin(...)）到顶层逗号或调用右括号。
		for ; i < len(script); i++ {
			if c := script[i]; c == '(' {
				depth++
			} else if c == ')' {
				depth--
				if depth == 0 {
					break
				}
			} else if c == ',' && depth == 1 {
				break
			}
		}
		if i >= len(script) {
			return nil, false
		}
		i++
	}
	return args, true
}

// replaceLiterals 把各字面量换成对应新值；值相同的保留原写法，原为负数时沿用原负号写法只换绝对值。
func replaceLiterals(script []byte, lits []scriptLiteral, values []float32) []byte {
	var out bytes.Buffer
	last := 0
	for n, lit := range lits {
		v := values[n]
		if float32(lit.value) == v {
			continue
		}
		out.Write(script[last:lit.start])
		if v < 0 && lit.sign != "" {
			out.WriteString(lit.sign + jassReal(-v))
		} else {
			out.WriteString(jassReal(v))
		}
		last = lit.end
	}
	out.Write(script[last:])
	return out.Bytes()
}

// patchCameraBounds 只改main里第一处SetCameraBounds调用八个参数开头的数字字面量，其余字节不动。
// 值与新边界相同的字面量保留原写法，所以一致的脚本原样返回。
// 找不到main、调用，或参数不是恰好八个且各以数字开头时返回false（脚本保持原样）。
func patchCameraBounds(script []byte, bounds [4][2]float32) ([]byte, bool) {
	main := bytes.Index(script, []byte("function main takes nothing returns nothing"))
	if main < 0 {
		return nil, false
	}
	at := bytes.Index(script[main:], []byte("SetCameraBounds("))
	if at < 0 {
		return nil, false
	}
	args, ok := callLiterals(script, main+at+len("SetCameraBounds("))
	if !ok || len(args) != 8 {
		return nil, false
	}
	values := make([]float32, 8)
	for n := range values {
		corner, axis := n/2, n%2
		values[n] = bounds[corner][axis] + cameraScriptSign[corner][axis]*cameraScriptMargin[axis]
	}
	return replaceLiterals(script, args, values), true
}

// patchStartLocation 改config里第一处DefineStartLocation(index, x, y)的两个坐标，写法同patchCameraBounds。
// index是W3I玩家记录序号（WE按此序写DefineStartLocation）；找不到config或该调用时返回false。
func patchStartLocation(script []byte, index int, x, y float32) ([]byte, bool) {
	config := bytes.Index(script, []byte("function config takes nothing returns nothing"))
	if config < 0 {
		return nil, false
	}
	for at := config; ; {
		n := bytes.Index(script[at:], []byte("DefineStartLocation("))
		if n < 0 {
			return nil, false
		}
		at += n + len("DefineStartLocation(")
		if args, ok := callLiterals(script, at); ok && len(args) == 3 && args[0].sign == "" && args[0].value == float64(index) {
			return replaceLiterals(script, args[1:], []float32{x, y}), true
		}
	}
}

// jassReal 按WE写法输出实数：整数值带“.0”，其余取float32最短往返。
func jassReal(v float32) string {
	text := strconv.FormatFloat(float64(v), 'f', -1, 32)
	if !bytes.ContainsRune([]byte(text), '.') {
		text += ".0"
	}
	return text
}
