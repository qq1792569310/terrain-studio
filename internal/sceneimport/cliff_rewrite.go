package sceneimport

import (
	"fmt"
	"slices"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// QuoteCliffRewrite为崖表整表替换/删除报价；沿前缀报价的同一上界（以新头末行作目标）。
// 新头每行都须是同次冷备universe内无失败的真实CliffTypes行。
func (p *Prepared) QuoteCliffRewrite(before *cliff.TopologyCatalog, after [][4]byte) (CliffPrefixQuote, error) {
	if p == nil || p.Cliffs == nil || p.Cliffs.Topology == nil || p.Cliffs.Topology.Universe == nil || before == nil || len(after) == 0 {
		return CliffPrefixQuote{}, fmt.Errorf("%w：完整Cliff资源universe未准备", editdoc.ErrUnsupported)
	}
	u := p.Cliffs.Topology.Universe
	current := before.CliffIDs()
	for _, id := range after {
		known := false
		for _, v := range u.IDs {
			known = known || v == id
		}
		if !known {
			return CliffPrefixQuote{}, fmt.Errorf("%w：CliffTypes确无%s行", editdoc.ErrUnsupported, id)
		}
		if why := u.Failures[id]; why != "" {
			return CliffPrefixQuote{}, fmt.Errorf("%w：CliffTypes[%s]未准备：%s", editdoc.ErrUnsupported, id, why)
		}
		// 只核本次新换入的崖型；当前表头已有行的地表已在开图拓扑准备内。
		if why := p.cliffTileReason(id); why != "" && !slices.Contains(current, cliff.FourCC(id)) {
			return CliffPrefixQuote{}, fmt.Errorf("%w：CliffTypes[%s]不可选：%s", editdoc.ErrUnsupported, id, why)
		}
	}
	return p.QuoteCliffPrefix(before, after[:len(after)-1], after[len(after)-1])
}

// CliffRewrite在同一冷universe内编出崖表整表替换/删除后的目录与过渡；不读盘、不重开场景。
func (p *Prepared) CliffRewrite(before *cliff.TopologyCatalog, after [][4]byte) (*cliff.CliffPrefixTransition, error) {
	quote, err := p.QuoteCliffRewrite(before, after)
	if err != nil {
		return nil, err
	}
	if quote.CandidateBytes == 0 || quote.CandidateBytes > cliff.CatalogBudgetBytes || quote.OldCatalogBytes > cliff.InstanceBudgetBytes || quote.AdditionalPeakBytes > cliff.InstanceBudgetBytes-quote.OldCatalogBytes {
		return nil, editdoc.ErrHistoryBudget
	}
	u := p.Cliffs.Topology.Universe
	afterIDs := make([]cliff.FourCC, len(after))
	for i, id := range after {
		afterIDs[i] = cliff.FourCC(id)
	}
	input, err := before.RewriteInput(afterIDs)
	if err != nil {
		return nil, err
	}
	input.UniverseKey = u.Key
	selection, err := u.selection(input)
	if err != nil {
		return nil, err
	}
	resources, err := u.resources(afterIDs, selection)
	if err != nil {
		return nil, err
	}
	compiled, err := cliff.CompileTopologyCatalog(selection, cliff.TopologyCatalogResources{UniverseKey: u.Key, Resources: resources, GroundIDs: u.GroundIDs, SourceKey: input.SourceKey, OwnedBytes: quote.CandidateBytes})
	if err != nil {
		return nil, err
	}
	return cliff.CompileCliffRewrite(cliff.CliffPrefixInput{UniverseKey: u.Key, Before: before, After: compiled, BeforeIDs: before.CliffIDs(), AfterIDs: afterIDs, MaxOwnedBytes: cliff.CatalogBudgetBytes, MaxExportBytes: cliff.CatalogBudgetBytes})
}
