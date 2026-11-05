package editdoc

import (
	"fmt"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

// TerrainPaletteEdit是KKWE「修改地形设置」的一条表操作：Ground与Cliff恰有一个。
type TerrainPaletteEdit struct {
	Ground *TerrainPaletteOp `json:",omitempty"`
	Cliff  *TerrainPaletteOp `json:",omitempty"`
	// CliffTransition由worker按Cliff操作在真实universe内预编目录；Doc锁内不解析资源。
	CliffTransition *cliff.CliffPrefixTransition `json:"-"`
}

// TerrainPaletteOp：replace(Index,ID)、add(ID)、remove(Index,Replacement)。
// Ground表用GroundID，Cliff表用CliffID；未用字段必须省略。
type TerrainPaletteOp struct {
	Op          string
	Index       *int     `json:",omitempty"`
	GroundID    *[4]byte `json:",omitempty"`
	CliffID     *[4]byte `json:",omitempty"`
	Replacement *int     `json:",omitempty"`
}

// terrainPaletteHistory保存表操作前后的完整头；点重映射另存于historyEntry.points。
type terrainPaletteHistory struct {
	beforeGround, afterGround   [][4]byte
	beforeCliff, afterCliff     [][4]byte
	beforeCatalog, afterCatalog *cliff.TopologyCatalog
	// catalogBytes：崖表历史保活两版目录元数据的封存配额（不含共享模型/纹理正文）。
	catalogBytes uint64
}

// ValidateTerrainPaletteEdit只核协议形状；表长度、候选与资源由Document按当前表判定。
func ValidateTerrainPaletteEdit(e *TerrainPaletteEdit) error {
	if e == nil || (e.Ground == nil) == (e.Cliff == nil) {
		return fmt.Errorf("%w：TerrainPalette需要Ground或Cliff恰一项", ErrInvalidEdit)
	}
	op, ground := e.Ground, true
	if op == nil {
		op, ground = e.Cliff, false
	}
	id := op.GroundID
	if ground && op.CliffID != nil || !ground && op.GroundID != nil {
		return fmt.Errorf("%w：Ground表只用GroundID，Cliff表只用CliffID", ErrInvalidEdit)
	}
	if !ground {
		id = op.CliffID
	}
	switch op.Op {
	case "replace":
		if op.Index == nil || id == nil || *id == ([4]byte{}) || op.Replacement != nil {
			return fmt.Errorf("%w：replace需要Index与非零四字ID，不接受Replacement", ErrInvalidEdit)
		}
	case "add":
		if op.Index != nil || id == nil || *id == ([4]byte{}) || op.Replacement != nil {
			return fmt.Errorf("%w：add只需要非零四字ID", ErrInvalidEdit)
		}
	case "remove":
		if op.Index == nil || op.Replacement == nil || id != nil {
			return fmt.Errorf("%w：remove需要Index与Replacement，不接受ID", ErrInvalidEdit)
		}
	default:
		return fmt.Errorf("%w：Op必须为replace/add/remove", ErrInvalidEdit)
	}
	return nil
}

// paletteRewrite返回新表与4位索引重映射；limit为可寻址行数（地面16、崖15）。
// 只有remove改点：引用被删行的改指replacement，高于被删行而仍在原表内的前移一位；表外stock索引不动。
func paletteRewrite(table [][4]byte, op *TerrainPaletteOp, id [4]byte, limit int) ([][4]byte, func(byte) byte, error) {
	n := len(table)
	same := func(v byte) byte { return v }
	switch op.Op {
	case "add":
		if n >= limit {
			return nil, nil, fmt.Errorf("%w：表已满%d项，不能再添加", ErrUnsupported, limit)
		}
		for _, old := range table {
			if old == id {
				return nil, nil, fmt.Errorf("%w：%s已在表内", ErrInvalidEdit, id)
			}
		}
		return append(append([][4]byte(nil), table...), id), same, nil
	case "replace":
		i := *op.Index
		if i < 0 || i >= n || i >= limit {
			return nil, nil, fmt.Errorf("%w：Index越出当前可寻址表", ErrInvalidEdit)
		}
		for j, old := range table {
			if old == id {
				return nil, nil, fmt.Errorf("%w：%s已在表第%d项；合并请用remove", ErrInvalidEdit, id, j)
			}
		}
		out := append([][4]byte(nil), table...)
		out[i] = id
		return out, same, nil
	}
	i, r := *op.Index, *op.Replacement
	if i < 0 || i >= n || i >= limit || r < 0 || r >= n || r >= limit || r == i {
		return nil, nil, fmt.Errorf("%w：Index/Replacement越界或相同", ErrInvalidEdit)
	}
	out := append(append([][4]byte(nil), table[:i]...), table[i+1:]...)
	target := byte(r)
	if r > i {
		target--
	}
	return out, func(v byte) byte {
		switch {
		case int(v) == i:
			return target
		case int(v) > i && int(v) < min(n, limit):
			// 崖头超过15项时第15行不可寻址，崖型15是哨兵，不随前移。
			return v - 1
		}
		return v
	}, nil
}
