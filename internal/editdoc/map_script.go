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

// patchCameraBounds 只改main里第一处SetCameraBounds调用八个参数开头的数字字面量，其余字节不动。
// 每个参数须以带符号数字开头：负号可与数字隔空格（DotA写作“- 7552.0”），连同空格算入字面量一起替换。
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
	type literal struct {
		start, end int     // 含负号与其后空格的整段
		sign       string  // 原负号写法（“-”或“- ”等），正数为空
		value      float64 // 原字面量的值
	}
	var args []literal
	i, depth := main+at+len("SetCameraBounds("), 1
	for depth > 0 {
		for i < len(script) && (script[i] == ' ' || script[i] == '\t') {
			i++
		}
		lit := literal{start: i}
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
	if len(args) != 8 {
		return nil, false
	}
	var out bytes.Buffer
	last := 0
	for n, lit := range args {
		corner, axis := n/2, n%2
		v := bounds[corner][axis] + cameraScriptSign[corner][axis]*cameraScriptMargin[axis]
		if float32(lit.value) == v {
			continue
		}
		out.Write(script[last:lit.start])
		if v < 0 && lit.sign != "" {
			// 原为负数时沿用原负号写法，只换绝对值。
			out.WriteString(lit.sign + jassReal(-v))
		} else {
			out.WriteString(jassReal(v))
		}
		last = lit.end
	}
	out.Write(script[last:])
	return out.Bytes(), true
}

// jassReal 按WE写法输出实数：整数值带“.0”，其余取float32最短往返。
func jassReal(v float32) string {
	text := strconv.FormatFloat(float64(v), 'f', -1, 32)
	if !bytes.ContainsRune([]byte(text), '.') {
		text += ".0"
	}
	return text
}
