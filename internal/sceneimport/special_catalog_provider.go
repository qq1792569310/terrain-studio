package sceneimport

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"unsafe"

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

// Quote仅数固定池中实际可达的目录；旧目录在宿主D/R另计，不冒候选净增。
func (p *PreparedSpecialUniverse) QuoteSpecialCatalog(in editdoc.SpecialCatalogQuoteInput) (editdoc.SpecialCatalogQuote, error) {
	var out editdoc.SpecialCatalogQuote
	key := p.ResourceUniverseKey()
	if key == (cliff.Key{}) || in.Before == nil || in.Before.Info().UniverseKey != key || in.MaxOwnedBytes == 0 {
		return out, editdoc.ErrUnsupported
	}
	var modelCount, textureCount, pathBytes uint64
	for k, model := range p.pool.Models {
		used := k.ID == ([4]byte{})
		for _, id := range in.CliffIDs {
			used = used || k.ID == [4]byte(id)
		}
		if used {
			modelCount++
			textureCount += uint64(len(model.Textures))
			pathBytes += uint64(len(k.Path))
		}
	}
	// 同源普通/ramp/special逻辑请求可以不同；四种域仍共用GEOS正文。
	models, err := cliffMul(modelCount, 4)
	if err == nil {
		models, err = cliffAdd(models, in.Before.Info().ModelCount)
	}
	if err != nil {
		return out, err
	}
	textures, err := cliffMul(textureCount, 4)
	if err != nil {
		return out, err
	}
	groups := uint64(min(15, len(in.CliffIDs))) * 97
	path := p.pool.pathBytesUpper()
	candidate, err := topologyMemoryBytes(
		topologyMemoryPart{1, 8192},
		topologyMemoryPart{uint64(len(in.CliffIDs) + len(p.pool.GroundIDs)), 16},
		topologyMemoryPart{uint64(min(15, len(in.CliffIDs))), 2 * (uint64(unsafe.Sizeof(cliff.CliffTypeRow{})) + path*3 + 128)},
		topologyMemoryPart{groups, 2 * (128 + path)},
		topologyMemoryPart{models, 2 * (uint64(unsafe.Sizeof(cliff.ModelResource{})) + uint64(unsafe.Sizeof(cliff.ModelRequest{})) + path + 192)},
		topologyMemoryPart{models, 4},
		topologyMemoryPart{textures, 2 * (uint64(unsafe.Sizeof(cliff.TextureBinding{})) + 96)},
		topologyMemoryPart{uint64(in.MaxRuntimeCount), 1024},
		topologyMemoryPart{1, pathBytes * 4})
	if err != nil {
		return out, err
	}
	workspace, err := topologyMemoryBytes(
		topologyMemoryPart{models, 2 * (uint64(unsafe.Sizeof(cliff.ModelRequest{})) + path + 128)},
		topologyMemoryPart{models, 4},
		topologyMemoryPart{textures, 2 * uint64(unsafe.Sizeof(cliff.TextureBinding{}))},
		topologyMemoryPart{groups, 512},
		topologyMemoryPart{uint64(in.MaxRuntimeCount), 256},
		topologyMemoryPart{uint64(len(in.CliffIDs)), 16})
	if err != nil {
		return out, err
	}
	peak, err := cliffAdd(candidate, workspace)
	if err != nil {
		return out, err
	}
	if candidate > cliff.CatalogBudgetBytes || peak > in.MaxOwnedBytes {
		return out, &CliffBudgetError{Stage: "special-catalog-candidate-workspace", Required: peak, Remaining: in.MaxOwnedBytes}
	}
	out = editdoc.SpecialCatalogQuote{ResourceUniverseKey: key, BeforeCatalogKey: in.Before.Info().Key, CliffPaletteKey: cliff.CliffPaletteKey(in.CliffIDs), MaxRuntimeCount: in.MaxRuntimeCount, MetadataOwnedUpper: candidate, WorkspacePeakUpper: workspace}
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
	credit, err := cliffAdd(in.Quote.MetadataOwnedUpper, in.Quote.WorkspacePeakUpper)
	if err != nil {
		return nil, err
	}
	expected, err := p.QuoteSpecialCatalog(editdoc.SpecialCatalogQuoteInput{Before: in.Before, CliffIDs: in.CliffIDs, MaxRuntimeCount: in.Quote.MaxRuntimeCount, MaxOwnedBytes: credit})
	if err != nil || expected != in.Quote {
		return nil, errors.Join(editdoc.ErrRevisionConflict, err)
	}
	if in.Base.Info().UniverseKey != p.ResourceUniverseKey() || in.Limits.MaxOwnedBytes == 0 || in.Limits.MaxExportBytes == 0 || in.Quote.MetadataOwnedUpper > in.Limits.MaxOwnedBytes {
		return nil, editdoc.ErrHistoryBudget
	}
	limits := in.Limits
	limits.MaxOwnedBytes = in.Quote.MetadataOwnedUpper
	return in.Base.CompileSpecialCatalog(cliff.SpecialCatalogCompileInput{
		After:     in.After,
		Snapshot:  cliff.GroundSnapshot{Stamp: in.Stamp, View: nativeSpecialGroundView(in.Native), Ground: p.height.Ground()},
		GroundIDs: in.GroundIDs, CliffIDs: in.CliffIDs, Limits: limits,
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
