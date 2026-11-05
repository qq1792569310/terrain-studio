package render

import (
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
)

// planSaved把显式影子烘焙（或其Undo/Redo）的SHD净变化并入本次shadow patch：只翻SavedSHD位（bit0），
// 保留边界位与固定计数，按原式重算强度；随后重算受影响像素的接缝平均与chunk。
func (p *shadowPatch) planSaved(s *shadeData, cells []editdoc.ShadowCell, columns int) error {
	if len(cells) == 0 {
		return nil
	}
	for _, c := range cells {
		at := int(c.Index)
		if at >= len(s.runtime) {
			return fmt.Errorf("%w：SHD净变化像素越界", ErrInvalidInput)
		}
		v := p.raw(s, at)
		if v&1 != savedBit(c.Before) {
			return fmt.Errorf("%w：SHD净变化前态与当前影子基底不符", ErrConflict)
		}
		v = v&^1 | savedBit(c.After)
		n := int((v>>1)&7) + int(v&1)
		level := 0
		if n != 0 {
			level = min(32*(n+2), 240)
		}
		v = v&31 | byte(level&224)
		if v == s.runtime[at] {
			delete(p.runtime, at)
		} else {
			p.runtime[at] = v
		}
	}
	p.stats.TouchedCells = uint64(len(p.runtime))
	p.planCombined(s, columns)
	return nil
}

func savedBit(v byte) byte {
	if v != 0 {
		return 1
	}
	return 0
}
