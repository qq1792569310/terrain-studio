package sceneimport

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

// 同名同来源同长度的再次读取沿用首次SHA，分叉的独立来源表也得到同一记录；来源或长度不同则照原样重算。
func TestRecordReadReusesFactWithinPrepare(t *testing.T) {
	sum := func(b []byte) string { v := sha256.Sum256(b); return hex.EncodeToString(v[:]) }
	i := &importer{readFacts: map[string]readFact{}}
	first := []byte("ABCD")
	i.recordRead(`TerrainArt/Cliff.blp`, "war3.mpq", first)
	want := i.source(`TerrainArt\Cliff.blp`)
	if want.SHA256 != sum(first) || want.Bytes != 4 || want.Source != "war3.mpq" {
		t.Fatal("首次读取未按原样登记", want)
	}
	fork := *i
	fork.sources = map[string]ResourceSource{}
	fork.recordRead(`terrainart\cliff.blp`, "war3.mpq", []byte("ABCD"))
	if got := fork.source(`TerrainArt\Cliff.blp`); got != want {
		t.Fatal("分叉重复读取没有得到同一记录", got, want)
	}
	i.recordRead(`TerrainArt\Cliff.blp`, "war3x.mpq", []byte("WXYZ"))
	if got := i.source(`TerrainArt\Cliff.blp`); got.SHA256 != sum([]byte("WXYZ")) || got.Source != "war3x.mpq" {
		t.Fatal("实际来源不同仍沿用旧SHA", got)
	}
	i.recordRead(`TerrainArt\Cliff.blp`, "war3x.mpq", []byte("WXYZ!"))
	if got := i.source(`TerrainArt\Cliff.blp`); got.SHA256 != sum([]byte("WXYZ!")) || got.Bytes != 5 {
		t.Fatal("长度不同仍沿用旧SHA", got)
	}
}
