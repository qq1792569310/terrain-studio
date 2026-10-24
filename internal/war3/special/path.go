package special

import "strings"

// 冷reader固定runtime variation=0；盘第二uint不参与，也不抽共享随机。
func ColdModelPath(r ModelRule) (string, error) {
	if r.FileSourceKey == (Key{}) || r.NumVarSourceKey == (Key{}) {
		return "", fail(MissingResource, "model-path", 0, "缺file/numVar独立字段来源")
	}
	if strings.IndexByte(r.File, 0) >= 0 || len(r.File) >= 260 {
		return "", fail(MalformedResource, "model-path", 0, "字符串含NUL或超原260字节安全域")
	}
	p := r.File
	if r.NumVar > 1 {
		p += "0"
	}
	if len(p) >= 260 {
		return "", fail(MalformedResource, "model-path", 0, "后缀超原缓冲安全域")
	}
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '\\' {
			break
		}
		if p[i] == '.' {
			p = p[:i]
			break
		}
	}
	p += ".mdl"
	if len(p) >= 260 {
		return "", fail(MalformedResource, "model-path", 0, "最终请求超原缓冲安全域")
	}
	return p, nil
}
