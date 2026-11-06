package sceneimport

import (
	"crypto/sha256"
	"errors"
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

var _ editdoc.SpecialCatalogProvider = (*PreparedSpecialUniverse)(nil)

func (p *PreparedSpecialUniverse) ResourceUniverseKey() cliff.Key {
	if p == nil || p.pool == nil || !p.sealed {
		return cliff.Key{}
	}
	return p.pool.Key
}

// 资格绑定固定资源池、前驱目录、崖表和允许的运行记录数。
func (p *PreparedSpecialUniverse) QuoteSpecialCatalog(in editdoc.SpecialCatalogQuoteInput) (editdoc.SpecialCatalogQuote, error) {
	var out editdoc.SpecialCatalogQuote
	key := p.ResourceUniverseKey()
	if key == (cliff.Key{}) || in.Before == nil || in.Before.Info().UniverseKey != key {
		return out, editdoc.ErrUnsupported
	}
	out = editdoc.SpecialCatalogQuote{ResourceUniverseKey: key, BeforeCatalogKey: in.Before.Info().Key, CliffPaletteKey: cliff.CliffPaletteKey(in.CliffIDs), MaxRuntimeCount: in.MaxRuntimeCount}
	w := cliffHashWriter{sha256.New()}
	w.text("R15/special-catalog-quote/1")
	w.fixed(out)
	copy(out.Key[:], w.h.Sum(nil))
	return out, nil
}

func (p *PreparedSpecialUniverse) CompileSpecialCatalog(in editdoc.SpecialCatalogInput) (*cliff.TopologyCatalog, error) {
	if p == nil || p.height == nil || in.Before == nil || in.Base == nil || in.After == nil || in.Native == nil || in.Quote.ResourceUniverseKey != p.ResourceUniverseKey() || in.Quote.BeforeCatalogKey != in.Before.Info().Key || in.Quote.CliffPaletteKey != cliff.CliffPaletteKey(in.CliffIDs) || in.After.Info().RuntimeCount > in.Quote.MaxRuntimeCount {
		return nil, editdoc.ErrRevisionConflict
	}
	expected, err := p.QuoteSpecialCatalog(editdoc.SpecialCatalogQuoteInput{Before: in.Before, CliffIDs: in.CliffIDs, MaxRuntimeCount: in.Quote.MaxRuntimeCount})
	if err != nil || expected != in.Quote {
		return nil, errors.Join(editdoc.ErrRevisionConflict, err)
	}
	if in.Base.Info().UniverseKey != p.ResourceUniverseKey() {
		return nil, editdoc.ErrRevisionConflict
	}
	return in.Base.CompileSpecialCatalog(cliff.SpecialCatalogCompileInput{
		After:     in.After,
		Snapshot:  cliff.GroundSnapshot{Stamp: in.Stamp, View: nativeSpecialGroundView(in.Native), Ground: p.height.Ground()},
		GroundIDs: in.GroundIDs, CliffIDs: in.CliffIDs, Limits: in.Limits,
		ResolveModel: func(request cliff.ModelRequest, id cliff.FourCC) (cliff.ModelResource, []cliff.TextureBinding, error) {
			model, ok := p.pool.Models[cliffUniverseModelKey{ID: [4]byte(id), Path: universePath(request.RequestedPath)}]
			if !ok || model.Source == nil {
				return cliff.ModelResource{}, nil, fmt.Errorf("%w：特殊后继所需%s/%s未在固定池", editdoc.ErrUnsupported, id, request.RequestedPath)
			}
			bindings := make([]cliff.TextureBinding, len(model.Textures))
			for i, binding := range model.Textures {
				binding.Model = request.ID
				bindings[i] = binding
			}
			return cliff.ModelResource{ID: request.ID, Source: model.Source}, bindings, nil
		},
	})
}
