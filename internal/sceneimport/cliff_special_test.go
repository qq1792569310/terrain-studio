package sceneimport

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
)

func TestR6SceneImportCliffSpecialOverlayKeepsRawRecordsAndKnownFootprints(t *testing.T) {
	pixels := make([]byte, 4*8*4)
	sha := sha256.Sum256(pixels)
	rules := []editdoc.TerrainDoodadPathingRule{{TypeID: [4]byte{'A', 'A', 'A', 'A'}, Variation: math.MaxUint32, X: -7, Y: 991, Image: editdoc.FootprintImage{Width: 4, Height: 8, RGBA: pixels, SourceSHA256: hex.EncodeToString(sha[:])}}, {TypeID: [4]byte{'N', 'O', 'N', 'E'}, Variation: 17, X: 4, Y: -1}}
	values, e := cliffSpecial(rules)
	if e != nil || len(values) != 2 || values[0].Ordinal != 0 || values[0].Variation != math.MaxUint32 || values[0].X != -7 || values[0].Y != 991 || values[0].FootprintHeight != 8 || values[0].FootprintSHA != sha || values[0].KnownNone || !values[1].KnownNone {
		t.Fatal(values, e)
	}
	rules[0].Image.SourceSHA256 = ""
	if _, e = cliffSpecial(rules); e == nil {
		t.Fatal("未知footprint降为none")
	}
	rules[0].Image.SourceSHA256 = hex.EncodeToString(sha[:])
	rules[0].Image.RGBA = nil
	if _, e = cliffSpecial(rules); e == nil {
		t.Fatal("坏正文被跳过")
	}
}
