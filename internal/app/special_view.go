package app

import (
	"fmt"

	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/special"
)

// 摘要别名共享冷目录的有界值语义；所有切片在ColdFacts中自有复制。
type SpecialTextSnapshot = sceneimport.SpecialTextFact
type SpecialSourceSnapshot = sceneimport.SpecialSourceFact
type SpecialHeightSnapshot = sceneimport.SpecialHeightFact
type SpecialFieldSnapshot = sceneimport.SpecialFieldFact
type SpecialModelSnapshot = sceneimport.SpecialModelFact
type SpecialTextureSnapshot = sceneimport.SpecialTextureFact

// 这是已安装CPU冷准备事实，不是当前作者热态或GPU接纳/呈现收据。
type SpecialResourceSnapshot struct {
	DocID, CatalogHash, DefinitionKey       string
	MaxHeightSource                         SpecialHeightSnapshot
	MaxLayer                                int32
	RawCount, RuntimeCount, DiagnosticCount uint32
	Raw                                     []special.RawInfo
	FieldCount, ModelCount                  uint32
	Fields                                  []SpecialFieldSnapshot
	Models                                  []SpecialModelSnapshot
	Truncated                               bool
}

func specialResourceSnapshot(p *sceneimport.Prepared, docID string, loading bool) *SpecialResourceSnapshot {
	if loading || p == nil || p.Special == nil || p.Special.Definition == nil || p.Scene.DocID != docID || p.Cliffs == nil || p.Cliffs.State == nil || p.Cliffs.State.SpecialRuntime() != p.Special.Definition {
		return nil
	}
	f := p.Special.ColdFacts()
	if f == nil || f.DocID != docID || f.DefinitionKey != fmt.Sprintf("%x", p.Special.Definition.Info().Key) {
		return nil
	}
	return &SpecialResourceSnapshot{DocID: f.DocID, CatalogHash: fmt.Sprintf("%x", p.Cliffs.CatalogHash), DefinitionKey: f.DefinitionKey, MaxHeightSource: f.MaxHeightSource, MaxLayer: f.MaxLayer, RawCount: f.RawCount, RuntimeCount: f.RuntimeCount, DiagnosticCount: f.DiagnosticCount, Raw: f.Raw, FieldCount: f.FieldCount, ModelCount: f.ModelCount, Fields: f.Fields, Models: f.Models, Truncated: f.Truncated}
}
