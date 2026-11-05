package editdoc

import "fmt"

// applyCliffPalette：崖表操作在下一检查点接入。
func (d *Document) applyCliffPalette(meta Meta, result ChangeSet, f [32]byte, edit TerrainPaletteEdit) (ChangeSet, error) {
	return ChangeSet{}, fmt.Errorf("%w：崖表操作尚未接入", ErrUnsupported)
}
