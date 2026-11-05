package app

import (
	"errors"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// shadow.bake（R100）只带DocID与ExpectedRevision，不接受任何正文。
func cloneShadowBakeCommand(cmd *Command) error {
	if cmd.Action != "shadow.bake" {
		return nil
	}
	if cmd.Unit != nil || cmd.Region != nil || cmd.MapCamera != nil || cmd.Special != nil || cmd.TerrainPalette != nil || cmd.TerrainGlobal != nil || cmd.MapResize != nil || cmd.MapBounds != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || cmd.Playback != nil || cmd.TerrainView != nil || cmd.Weather != nil || cmd.ProfilePrepare != nil || cmd.Path != "" || cmd.GameDir != "" || len(cmd.Edit.Add)+len(cmd.Edit.Remove)+len(cmd.Edit.Update)+len(cmd.Edit.Height) != 0 {
		return errors.New("shadow.bake不接受任何正文")
	}
	return nil
}

// shadowCasters按已准备profile与模型提供dshd投影网格：Doodads.slk shadow（含w3d dshd覆盖）为真的
// 装饰物取所选模型bind pose的全部三角；模型未就绪的类型计入Skipped。destructible的固定bshd不属本域。
func shadowCasters(p *sceneimport.Prepared) editdoc.ShadowCasterLookup {
	models := make(map[render.AssetKey]*render.ModelAsset, len(p.Scene.Models))
	for i := range p.Scene.Models {
		models[p.Scene.Models[i].Key] = &p.Scene.Models[i]
	}
	return func(id [4]byte, variation int32) (*editdoc.ShadowCaster, bool) {
		// FindProfile对未就绪profile仍给出正文，资格按定义判定，就绪与否只决定是否跳过。
		profile, ready := p.FindProfile(id, variation)
		if profile.Kind != "doodad" || !profile.ModelShadow {
			return nil, false
		}
		m := models[profile.Asset]
		if !ready || m == nil || m.Definition == nil {
			return nil, true
		}
		c := &editdoc.ShadowCaster{DefinitionScale: profile.DefinitionScale}
		for _, g := range m.Definition.BorrowGeometry().Geosets {
			base := uint32(len(c.Vertices) / 3)
			c.Vertices = append(c.Vertices, g.Vertices...)
			for _, draw := range g.Draws {
				if draw.Topology != mdx.PrimitiveTriangles {
					continue
				}
				for _, i := range draw.Indices {
					c.Triangles = append(c.Triangles, base+uint32(i))
				}
			}
		}
		return c, true
	}
}
