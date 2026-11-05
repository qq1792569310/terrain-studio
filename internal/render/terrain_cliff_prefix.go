package render

import (
	"crypto/sha256"
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

func cliffPrefixCatalogKey(universe AssetKey, catalog cliff.Key) AssetKey {
	var b [96]byte
	copy(b[:32], []byte("v3/cliff-resource-prefix/v1"))
	copy(b[32:64], universe[:])
	copy(b[64:], catalog[:])
	return AssetKey(sha256.Sum256(b[:]))
}

func cliffStateIdentities(s *cliff.State) (palette, catalog, universe AssetKey) {
	if s == nil || s.TopologyCatalog() == nil {
		return
	}
	i := s.TopologyCatalog().Info()
	return AssetKey(i.CliffPaletteKey), AssetKey(i.Key), AssetKey(i.UniverseKey)
}

func validateCliffPrefixPlan(p *editdoc.TerrainPlan, before *cliff.State, expectedUniverse AssetKey) error {
	if p == nil || before == nil {
		return nil
	}
	if p.SpecialTransition() != nil {
		// A证明真实prefix中间目录到special最终目录的组合，不以presence放宽旧门。
		_, err := validateSpecialTerrainPlan(p, before, expectedUniverse)
		return err
	}
	d := p.CliffPaletteDelta()
	if d.Transition == nil {
		if len(d.Appended) != 0 || d.BeforeCatalogKey != (cliff.Key{}) && d.BeforeCatalogKey != d.AfterCatalogKey {
			return fmt.Errorf("%w：Cliff作者头变化缺可信前缀", ErrConflict)
		}
		return nil
	}
	i := d.Transition.Info()
	c := before.TopologyCatalog()
	rewrite := d.Transition.Rewrite()
	if c == nil || expectedUniverse == (AssetKey{}) || i.UniverseKey != cliff.Key(expectedUniverse) || d.UniverseKey != [32]byte(expectedUniverse) || i.BeforeCatalogKey != before.TopologyCatalogKey() || i.BeforePaletteKey != c.Info().CliffPaletteKey || i.BeforeCount != d.BeforeCount || !rewrite && uint64(d.BeforeCount) > uint64(len(d.AfterCliffIDs)) || i.AfterCount != uint32(len(d.AfterCliffIDs)) || i.BeforePaletteKey != cliff.Key(d.BeforePaletteKey) || i.AfterPaletteKey != cliff.Key(d.AfterPaletteKey) || i.BeforeCatalogKey != d.BeforeCatalogKey || i.AfterCatalogKey != d.AfterCatalogKey {
		return fmt.Errorf("%w：Cliff前缀与当前目录/完整头不同", ErrConflict)
	}
	// 前缀追加核After前缀即旧头；整表替换/删除核当前目录的完整旧头。
	ids := c.CliffIDs()
	if !rewrite {
		ids = make([]cliff.FourCC, int(d.BeforeCount))
		for index := range ids {
			ids[index] = cliff.FourCC(d.AfterCliffIDs[index])
		}
	}
	if err := d.Transition.Validate(c, ids); err != nil {
		return err
	}
	if p.AfterSurface() == nil || p.AfterSurface().TopologyCatalogKey() != i.AfterCatalogKey {
		return fmt.Errorf("%w：After Surface未安装同体Cliff目录", ErrConflict)
	}
	return nil
}

func planBeforeCatalogMatches(p *editdoc.TerrainPlan, before *cliff.State) bool {
	if p == nil || before == nil {
		return false
	}
	if transition := p.SpecialTransition(); transition != nil {
		i := transition.Info()
		return i.BeforeCatalogKey == before.TopologyCatalogKey() && p.AfterSurface() != nil && i.AfterCatalogKey == p.AfterSurface().TopologyCatalogKey()
	}
	if p.Info().CatalogKey == before.TopologyCatalogKey() {
		return true
	}
	d := p.CliffPaletteDelta()
	return d.Transition != nil && d.BeforeCatalogKey == before.TopologyCatalogKey() && d.AfterCatalogKey == p.AfterSurface().TopologyCatalogKey()
}

func (t *terrainData) afterCliffCatalog(p *editdoc.TerrainPlan) AssetKey {
	if p == nil || t.cliffUniverse == (AssetKey{}) {
		return t.catalog
	}
	return cliffPrefixCatalogKey(t.cliffUniverse, p.AfterSurface().TopologyCatalogKey())
}
