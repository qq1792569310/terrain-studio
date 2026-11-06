package sceneimport

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

func sameBlightCatalog(a, b *Prepared) bool {
	if a == nil || b == nil {
		return false
	}
	if a.Blight == nil || b.Blight == nil {
		return a.Blight == b.Blight
	}
	return a.Blight.CatalogHash == b.Blight.CatalogHash
}

func blightCatalogIdentity(m BlightManifest) render.AssetKey {
	w := cliffHashWriter{sha256.New()}
	w.text("v3/blight-catalog/v1")
	w.source(m.Field.Resource)
	w.text(m.Field.Section)
	w.text(m.Field.Key)
	w.fixed(m.Field.Index)
	w.text(m.Field.State)
	w.text(m.Field.Raw)
	w.text(m.Field.Value)
	w.text(m.Requested)
	w.text(m.Selected)
	w.fixed(m.Outcome)
	w.fixed(m.NativeObjectPresent)
	w.fixed(m.OriginalWidth)
	w.fixed(m.OriginalHeight)
	w.fixed(m.Extended)
	w.fixed(m.Binding)
	w.fixed(m.Profile)
	w.fixed(uint64(len(m.Attempts)))
	for _, a := range m.Attempts {
		w.text(a.Candidate)
		w.fixed(a.Stage)
		w.source(a.Source)
		w.text(a.Message)
	}
	w.fixed(uint64(len(m.Mips)))
	for _, s := range m.Mips {
		w.fixed(s.Level)
		w.text(s.Kind)
		w.text(s.Path)
		w.text(s.SourceSHA256)
		w.fixed(s.Width)
		w.fixed(s.Height)
	}
	var key render.AssetKey
	copy(key[:], w.h.Sum(nil))
	return key
}
func (i *importer) blightSourceKey(m BlightManifest) render.LogicalSourceKey {
	w := cliffHashWriter{sha256.New()}
	w.text("v3/blight-texture-source/v1")
	w.text(m.Selected)
	w.fixed(m.Outcome)
	w.fixed(m.Binding.NativeSamplerFlags)
	w.fixed(m.OriginalWidth)
	w.fixed(m.OriginalHeight)
	w.fixed(m.Extended)
	w.source(i.source(m.Selected))
	for _, s := range m.Mips {
		w.fixed(s.Level)
		w.text(s.Kind)
		w.text(s.Path)
		w.text(s.SourceSHA256)
		w.fixed(s.Width)
		w.fixed(s.Height)
		w.source(i.source(s.Path))
	}
	var key render.LogicalSourceKey
	copy(key[:], w.h.Sum(nil))
	return key
}
func blightPhysicalKey(levels []rendering.TextureMipRGBA, flags uint32) render.AssetKey {
	w := cliffHashWriter{sha256.New()}
	w.text("v3/native-blight-image/v1")
	w.fixed(flags)
	w.fixed(textureIdentity(levels, 0))
	var key render.AssetKey
	copy(key[:], w.h.Sum(nil))
	return key
}
func (i *importer) prepareBlight(p *Prepared, b *cliffBuilder, progress func(string)) error {
	if p == nil || b == nil || p.Cliffs == nil || p.Cliffs.State == nil || p.Cliffs.State.Layout() == nil || p.Scene.Cliffs == nil {
		return errors.New("荒芜没有真实R6全点冷基线")
	}
	native, surfaceNative := p.Scene.NativePoints, p.Cliffs.State.NativePoints()
	if (native == nil) != (surfaceNative == nil) {
		return fmt.Errorf("%w：荒芜Scene/Surface的Native根不在同一域", render.ErrConflict)
	}
	if native != nil {
		a, s := native.Info(), surfaceNative.Info()
		if a.Key != s.Key || a.SourceSHA != s.SourceSHA || a.SourceSHA != p.Cliffs.State.Info().GroundStamp.SourceSHA || a.Width != s.Width || a.Height != s.Height || a.Width != p.Scene.Terrain.Width || a.Height != p.Scene.Terrain.Height {
			return fmt.Errorf("%w：荒芜Scene/Surface的Native键、盘源或尺寸不同", render.ErrConflict)
		}
	}
	if progress != nil {
		progress("准备现存荒芜地表与真实资源")
	}
	raw, source, e := i.blightRead(`UI\WorldEditData.txt`)
	if e != nil {
		return blightFailure("tilesets-read", BlightManifest{}, source, e)
	}
	field, e := blightTileSetField(raw, p.Terrain.MainTileset, source)
	if e != nil {
		return blightFailure("tilesets-field", BlightManifest{Field: field}, source, e)
	}
	field.Raw, field.Value = strings.Clone(field.Raw), strings.Clone(field.Value)
	m, levels, e := i.loadBlight(field.Value, render.DefaultBlightProfile(p.Scene.GroundProfile), b.preparation)
	m.Field = field
	if e != nil {
		return e
	}
	m.Binding.Texture = blightPhysicalKey(levels, m.Binding.NativeSamplerFlags)
	m.Binding.SourceKey = i.blightSourceKey(m)
	resource, e := render.BlightResourceKey(m.Binding, m.Outcome, m.Extended, m.Profile)
	if e != nil {
		return blightFailure("resource-key", m, i.source(m.Selected), e)
	}
	definition, e := blight.CompileDefinition(blight.DefinitionInput{ResourceKey: resource, Extended: m.Extended, UVQualityCache: p.Scene.GroundProfile.UVQualityCache})
	if e != nil {
		return blightFailure("definition", m, i.source(m.Selected), e)
	}
	// 点和quad索引范围绑定已编译R6的真实布局。
	layout := p.Cliffs.State.Layout().Info()
	limits := blight.Limits{MaxPoints: uint64(layout.Width) * uint64(layout.Height), MaxQuads: uint64(layout.CellWidth) * uint64(layout.CellHeight)}
	input := blight.ColdInput{Definition: definition, Ground: cliff.GroundSnapshot{Stamp: p.Cliffs.State.Info().GroundStamp, Ground: p.Cliffs.Ground, View: water.GroundView{Width: p.Scene.Terrain.Width, Height: p.Scene.Terrain.Height, Points: p.Scene.Terrain.Points, Native: native, Deformation: water.GroundDeformationInactive}}, Surface: p.Cliffs.State, Limits: limits}
	compile := blight.CompileCold
	if p.Cliffs.State.LogicalCold() {
		compile = blight.CompileLogicalCold
	}
	state, e := compile(input)
	if e != nil {
		return blightFailure("compile", m, i.source(m.Selected), e)
	}
	if i.textures == nil {
		i.textures = map[render.AssetKey]render.TextureAsset{}
	}
	i.textures[m.Binding.Texture] = render.TextureAsset{Key: m.Binding.Texture, Levels: levels, Sampling: render.SamplingNativeBlight, NativeSamplerFlags: m.Binding.NativeSamplerFlags, RepeatU: m.Binding.NativeSamplerFlags&4 != 0, RepeatV: m.Binding.NativeSamplerFlags&8 != 0}
	p.Blight = &PreparedBlight{CatalogHash: blightCatalogIdentity(m), Definition: definition, State: state, Manifest: m}
	p.Scene.Blight = &render.BlightSource{Definition: definition, State: state, Texture: m.Binding, Outcome: m.Outcome, Extended: m.Extended, Profile: m.Profile}
	p.Scene.Environment.ShowBlight = true
	if m.Outcome == render.BlightNativeNullFallback {
		p.Scene.Unsupported = append(p.Scene.Unsupported, render.UnsupportedFeature{Feature: "荒芜纹理采用原NULL替代", Detail: "所有初始候选均NULL；保逐suffix来源和失败分类，使用原stock2/档1红色半透明"})
	}
	return nil
}
