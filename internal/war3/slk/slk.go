// Package slk 解析 Warcraft III 使用的 SYLK（.slk）表格。
//
// 只需要读取工作簿大小写混排的列名与单元格值，因此实现覆盖到：
// 头部行（ID;B;...;E）、F/C 记录的 X/Y 与 C 的 K 字段、跨记录继承 X/Y、引号包裹的字符串
// （含 "" 转义与引号内的分号）。其它字段（格式、公式）被忽略。
package slk

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Table 是一张已解析的表格。
type Table struct {
	// Columns 是第 1 行的列名（按列序）。
	Columns []string
	// Rows 是数据行（从第 2 行开始），键为列名（小写）。
	Rows []map[string]string
	// ByID 以第 1 列的值索引数据行，**区分大小写**：
	// 魔兽的 Terrain.slk 用大小写区分不同地形集（`Cdrt` 是 Cityscape，`cdrt` 是 Felwood），
	// 若按小写归并会让后出现的行覆盖先出现的行，从而取到完全错误的贴图。
	ByID map[string]map[string]string
	// ByIDFold 是不区分大小写的辅助索引（仅在确定不会撞键时使用）。
	ByIDFold map[string]map[string]string
	// 原K记号另存只读元数据；旧字符串查询不因调用者的类型政策改变。
	cellInfo map[string]map[string]CellInfo
}

type CellKind uint8

const (
	CellUnknown CellKind = iota
	CellString
	CellNumber
	CellBoolean
)

// CellInfo保留K后的原记号，MalformedQuote只报告词法问题，不扩大Parse拒绝域。
type CellInfo struct {
	Kind           CellKind
	Token          string
	MalformedQuote bool
	Numeric        NumericInfo
}

// NumericInfo是V3容器词法的typed补充；旧CellNumber与所有字符串查询保持。
type NumericKind uint8

const (
	NumericAbsent NumericKind = iota
	NumericInt32
	NumericFloat32
	NumericUnrepresentable
)

type NumericInfo struct {
	Kind        NumericKind
	Int32       int32
	Float32Bits uint32
}

func numericInfo(token string) NumericInfo {
	start := 0
	if len(token) > 0 && (token[0] == '+' || token[0] == '-') {
		start = 1
	}
	integer := start < len(token)
	for n := start; n < len(token); n++ {
		integer = integer && token[n] >= '0' && token[n] <= '9'
	}
	if integer {
		v, err := strconv.ParseInt(token, 10, 32)
		if err == nil {
			return NumericInfo{Kind: NumericInt32, Int32: int32(v)}
		}
		return NumericInfo{Kind: NumericUnrepresentable}
	}
	v, err := strconv.ParseFloat(token, 32)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return NumericInfo{Kind: NumericUnrepresentable}
	}
	return NumericInfo{Kind: NumericFloat32, Float32Bits: math.Float32bits(float32(v))}
}

// Cell返回精确ID/列的按值元数据；省略单元没有元数据，显式空字符串仍存在。
func (t *Table) Cell(id, column string) (CellInfo, bool) {
	if t == nil {
		return CellInfo{}, false
	}
	v, ok := t.cellInfo[id][strings.ToLower(column)]
	return v, ok
}

func cellInfo(token string) CellInfo {
	out := CellInfo{Token: token}
	if strings.ContainsRune(token, '"') {
		out.MalformedQuote = true
		if !strings.HasPrefix(token, `"`) {
			return out
		}
		for n := 1; n < len(token); n++ {
			if token[n] != '"' {
				continue
			}
			if n+1 < len(token) && token[n+1] == '"' {
				n++
				continue
			}
			if n == len(token)-1 {
				out.Kind, out.MalformedQuote = CellString, false
			}
			return out
		}
		return out
	}
	if strings.EqualFold(token, "TRUE") || strings.EqualFold(token, "FALSE") {
		out.Kind = CellBoolean
	} else if _, err := strconv.ParseFloat(token, 64); err == nil {
		out.Kind = CellNumber
		out.Numeric = numericInfo(token)
	}
	return out
}

// Get 返回指定 ID 的行的字段值（区分大小写）；不存在时返回空串。
func (t *Table) Get(id, column string) string {
	row, ok := t.ByID[id]
	if !ok {
		return ""
	}
	return row[strings.ToLower(column)]
}

// GetFold 是不区分大小写的查询（用于当前仅有一种大小写写法的表）。
func (t *Table) GetFold(id, column string) string {
	if row, ok := t.ByID[id]; ok {
		return row[strings.ToLower(column)]
	}
	if row, ok := t.ByIDFold[strings.ToLower(id)]; ok {
		return row[strings.ToLower(column)]
	}
	return ""
}

// Has 报告是否存在指定 ID 的行（区分大小写）。
func (t *Table) Has(id string) bool {
	_, ok := t.ByID[id]
	return ok
}

// HasFold 报告是否存在指定 ID 的行（不区分大小写）。
func (t *Table) HasFold(id string) bool {
	if _, ok := t.ByID[id]; ok {
		return true
	}
	_, ok := t.ByIDFold[strings.ToLower(id)]
	return ok
}

// Row 返回该 ID 的行（区分大小写）。
func (t *Table) Row(id string) map[string]string {
	return t.ByID[id]
}

// RowFold 返回该 ID 的行（不区分大小写）。
func (t *Table) RowFold(id string) map[string]string {
	if row, ok := t.ByID[id]; ok {
		return row
	}
	return t.ByIDFold[strings.ToLower(id)]
}

// Parse 解析 SLK 字节。
func Parse(data []byte) (*Table, error) {
	// Viewer resource budgets, not Warcraft format limits. Coordinates must
	// never control unbounded allocation or iteration for a tiny malformed file.
	const maxBytes, maxColumns, maxCells = 64 << 20, 4096, 1 << 20
	if len(data) > maxBytes {
		return nil, fmt.Errorf("slk: 文件超过预览器64 MiB预算")
	}
	rows := map[int]map[int]string{}
	metadata := map[int]map[int]CellInfo{}
	maxCol, cells := 0, 0
	// SYLK的F/C共用坐标；无K的C注释仍更新位置，只有C的K生成单元。
	currentRow, col := 0, 0
	lines := strings.Split(string(data), "\n")
	for _, raw := range lines {
		line := strings.TrimRight(raw, "\r")
		if line == "" {
			continue
		}
		isCell := strings.HasPrefix(line, "C;")
		if !isCell && !strings.HasPrefix(line, "F;") {
			continue
		}
		fields := splitFields(line)
		value := ""
		var info CellInfo
		hasValue := false
		for _, f := range fields[1:] {
			if f == "" {
				continue
			}
			switch f[0] {
			case 'X':
				n, err := strconv.Atoi(f[1:])
				if err != nil || n <= 0 || n > maxColumns {
					return nil, fmt.Errorf("slk: 非法列号 %q", f)
				}
				col = n
			case 'Y':
				n, err := strconv.Atoi(f[1:])
				if err != nil || n <= 0 || int64(n) > 2147483647 {
					return nil, fmt.Errorf("slk: 非法行号 %q", f)
				}
				currentRow = n
			case 'K':
				if !isCell {
					continue
				}
				value = unquote(f[1:])
				info = cellInfo(f[1:])
				hasValue = true
			}
		}
		if !hasValue || col == 0 || currentRow == 0 {
			continue
		}
		if rows[currentRow] == nil {
			rows[currentRow] = map[int]string{}
			metadata[currentRow] = map[int]CellInfo{}
		}
		cells++
		if cells > maxCells {
			return nil, fmt.Errorf("slk: 单元格记录超过预览器%d条预算", maxCells)
		}
		rows[currentRow][col] = value
		metadata[currentRow][col] = info
	}
	// 行内最大列号。
	for _, r := range rows {
		for c := range r {
			if c > maxCol {
				maxCol = c
			}
		}
	}
	if maxCol == 0 || len(rows) == 0 {
		return nil, fmt.Errorf("slk: 没有可用的 C 记录")
	}

	t := &Table{ByID: map[string]map[string]string{}, ByIDFold: map[string]map[string]string{}, cellInfo: map[string]map[string]CellInfo{}}
	header := rows[1]
	if strings.TrimSpace(header[1]) == "" {
		return nil, fmt.Errorf("slk: 缺少第1行的ID列名")
	}
	t.Columns = make([]string, maxCol+1)
	for c := 1; c <= maxCol; c++ {
		t.Columns[c] = strings.ToLower(strings.TrimSpace(header[c]))
	}
	rowNumbers := make([]int, 0, len(rows))
	for r := range rows {
		if r > 1 {
			rowNumbers = append(rowNumbers, r)
		}
	}
	sort.Ints(rowNumbers)
	for _, r := range rowNumbers {
		row := rows[r]
		if row == nil {
			continue
		}
		m := make(map[string]string, len(row))
		info := make(map[string]CellInfo, len(row))
		for c, v := range row {
			if t.Columns[c] != "" {
				m[t.Columns[c]] = v
				info[t.Columns[c]] = metadata[r][c]
			}
		}
		id := strings.TrimSpace(m[t.Columns[1]])
		if id == "" {
			continue
		}
		t.Rows = append(t.Rows, m)
		// 主索引保留原始大小写；折叠索引只在没有同键冲突时建立。
		t.ByID[id] = m
		t.cellInfo[id] = info
		lower := strings.ToLower(id)
		if _, exists := t.ByIDFold[lower]; !exists {
			t.ByIDFold[lower] = m
		} else {
			// 出现大小写冲突（Terrain.slk 的常见情况）：折叠索引失效，避免静默取错行。
			t.ByIDFold[lower] = nil
		}
	}
	return t, nil
}

// splitFields 以 ';' 切分，忽略引号内的分号；"" 是引号内的转义引号。
func splitFields(line string) []string {
	var fields []string
	start := 0
	quoted := false
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '"':
			if quoted && i+1 < len(line) && line[i+1] == '"' {
				i++
				continue
			}
			quoted = !quoted
		case ';':
			if !quoted {
				fields = append(fields, line[start:i])
				start = i + 1
			}
		}
	}
	return append(fields, line[start:])
}

// unquote 去掉包裹的引号并还原 "" 转义。
func unquote(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}
	if strings.Contains(s, `""`) {
		s = strings.ReplaceAll(s, `""`, `"`)
	}
	return s
}
