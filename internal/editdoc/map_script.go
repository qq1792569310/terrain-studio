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

// patchCameraBounds 只改main里第一处SetCameraBounds调用的八个数字字面量，其余字节不动。
// 找不到main、调用或字面量不是恰好八个时返回false（脚本保持原样）。
func patchCameraBounds(script []byte, bounds [4][2]float32) ([]byte, bool) {
	main := bytes.Index(script, []byte("function main takes nothing returns nothing"))
	if main < 0 {
		return nil, false
	}
	at := bytes.Index(script[main:], []byte("SetCameraBounds("))
	if at < 0 {
		return nil, false
	}
	start := main + at + len("SetCameraBounds(")
	end, depth := start, 1
	for ; end < len(script) && depth > 0; end++ {
		switch script[end] {
		case '(':
			depth++
		case ')':
			depth--
		}
	}
	if depth != 0 {
		return nil, false
	}
	// 数字字面量：不跟在标识符字符之后；紧贴的负号算入字面量（WE写作 -7936.0）。
	var spans [][2]int
	word := func(c byte) bool {
		return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
	}
	for i := start; i < end; {
		c := script[i]
		if word(c) && !(c >= '0' && c <= '9') {
			for i < end && word(script[i]) {
				i++
			}
			continue
		}
		digit := c >= '0' && c <= '9'
		if c == '-' && i+1 < end && script[i+1] >= '0' && script[i+1] <= '9' {
			digit = true
		}
		if !digit {
			i++
			continue
		}
		j := i + 1
		for j < end && (script[j] >= '0' && script[j] <= '9' || script[j] == '.') {
			j++
		}
		spans = append(spans, [2]int{i, j})
		i = j
	}
	if len(spans) != 8 {
		return nil, false
	}
	var out bytes.Buffer
	last := 0
	for n, s := range spans {
		corner, axis := n/2, n%2
		v := bounds[corner][axis] + cameraScriptSign[corner][axis]*cameraScriptMargin[axis]
		out.Write(script[last:s[0]])
		out.WriteString(jassReal(v))
		last = s[1]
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
