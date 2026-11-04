package sceneimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"path/filepath"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/units"
)

// 原1324B交付MODL的独立wire：先radius1280，再min=(-1280,-1280,-1280)、max=(1280,1280,1280)。
// 原字节依据为tmp/r108-doodad-visibility-20261104/modl-layout-r0.json，不沿旧11错读或从getter生成输入。
// 只替换夹具的MODL块，不从产品getter反推输入，也不修改GEOS或旧参考夹具。
func r108DeclaredRootSource(source []byte) []byte {
	out := bytes.Clone(source)
	for pos := 4; pos+8 <= len(out); {
		n := int(binary.LittleEndian.Uint32(out[pos+4:]))
		if string(out[pos:pos+4]) == "MODL" {
			out = append(out[:pos], out[pos+8+n:]...)
			break
		}
		pos += 8 + n
	}
	body := make([]byte, 372)
	copy(body, "R108原始声明盒")
	for i, word := range [7]uint32{0x44a00000, 0xc4a00000, 0xc4a00000, 0xc4a00000, 0x44a00000, 0x44a00000, 0x44a00000} {
		binary.LittleEndian.PutUint32(body[340+i*4:], word)
	}
	out = append(out, 'M', 'O', 'D', 'L', 0x74, 0x01, 0, 0)
	return append(out, body...)
}

func TestR108SceneImportDoodadDeclaredVisibility(t *testing.T) {
	want := mdx.ModelExtent{Radius: 1280, Minimum: [3]float32{-1280, -1280, -1280}, Maximum: [3]float32{1280, 1280, 1280}}
	t.Run("真实冷暖与新Doc保声明头和来源域", func(t *testing.T) {
		files, game := r8FullColdFiles()
		mesh := r108DeclaredRootSource(r3SourceModel())
		fx := r108DeclaredRootSource(r30Binary(t, []byte(r13ResourceFX), 800))
		files[`models\tree.mdx`], files[`r108\fx.mdx`], files[`r108\no-root.mdx`] = mesh, fx, r3SourceModel()
		for _, name := range []string{"a.blp", "b.blp", "c.blp"} {
			files[name] = fixtureMips()
		}
		// 原SLK的doodad shadow是数值类型；destructible同名列是资源路径，不能共用无值token。
		// r2SLK以%q输出单元，文件字段用正斜杠，避免反斜杠被转义成重复路径分隔符。
		game[`doodads\doodads.slk`] = r2SLK([]string{"ID", "file", "pathTex", "shadow", "defScale"},
			[]string{"D108", `models/tree.mdx`, "_", "0", "2"},
			[]string{"D10F", `r108/fx.mdx`, "_", "0", "1"},
			[]string{"D10N", `r108/no-root.mdx`, "_", "0", "1"})
		game[`units\destructabledata.slk`] = r2SLK([]string{"ID", "file", "pathTex", "pathTexDeath", "shadow", "walkable", "defScale"},
			[]string{"B108", `models/tree.mdx`, "_", "_", "_", "0", "0.5"})
		entries := []doo.Entry{
			{TypeID: [4]byte{'D', '1', '0', '8'}, X: 3, Y: 5, Z: 7, Angle: 1, ScaleX: -2, ScaleY: 3, ScaleZ: -4, Flags: 6, Life: 255, ItemTable: -1, UniqueID: 10},
			{TypeID: [4]byte{'B', '1', '0', '8'}, X: 64, Y: 96, Z: 11, ScaleX: 2, ScaleY: 4, ScaleZ: 6, Flags: 6, Life: 255, ItemTable: -1, UniqueID: 11},
			{TypeID: [4]byte{'D', '1', '0', 'F'}, X: 32, Y: 64, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 6, Life: 255, ItemTable: -1, UniqueID: 12},
			{TypeID: [4]byte{'D', '1', '0', 'N'}, X: 96, Y: 32, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 6, Life: 255, ItemTable: -1, UniqueID: 13},
		}
		var err error
		files[doo.FileName], err = (&doo.File{Version: 8, SubVersion: 11, Entries: entries, Special: make([]byte, 8)}).Build()
		if err != nil {
			t.Fatal(err)
		}
		files[normalizedResource(units.FileName)] = r75SceneWire([]units.Placement{
			{TypeID: [4]byte{'h', 'f', 'o', 'o'}, X: 16, Y: 16, Scale: [3]float32{1, 1, 1}, HitPoints: -1, CustomColor: -1},
			{TypeID: [4]byte{'r', 'a', 't', 'f'}, X: 48, Y: 16, Scale: [3]float32{1, 1, 1}, HitPoints: -1, CustomColor: -1},
		}, false)
		game[`units\unitdata.slk`] = r2SLK([]string{"unitID", "movetp"}, []string{"hfoo", "foot"})
		game[`units\unitui.slk`] = r2SLK([]string{"unitUIID", "file"}, []string{"hfoo", `models/tree.mdx`})
		game[`units\itemdata.slk`] = r2SLK([]string{"itemID", "file"}, []string{"ratf", `models/tree.mdx`})
		mapPath, gameDir := filepath.Join(t.TempDir(), "r108.w3x"), t.TempDir()
		r8Archive(t, mapPath, files)
		r8Archive(t, filepath.Join(gameDir, "war3.mpq"), game)
		doc, prepared, _ := r70SceneOpen(t, mapPath, gameDir)
		check := func(p *Prepared) {
			t.Helper()
			if len(p.Placements) != 4 || len(p.Scene.Objects) != 6 || len(p.UnitItemObjects) != 2 {
				t.Fatal("合法冷输入未到普通DOO和单位物品目录", len(p.Placements), len(p.Scene.Objects), len(p.UnitItemObjects), p.Unsupported)
			}
			objects := map[render.ObjectID]render.Object{}
			for _, object := range p.Scene.Objects {
				objects[object.ID] = object
			}
			for _, placement := range p.Placements {
				profile, ok := p.FindProfile(placement.TypeID, placement.Variation)
				if !ok || !profile.Ready {
					t.Fatal("普通DOO真实profile未准备", placement.TypeID, profile)
				}
				object := objects[render.ObjectID{Slot: placement.Handle.Slot, Generation: placement.Handle.Generation}]
				if !object.DoodadVisibility || object.ShadowOnly {
					t.Fatal("doodad或destructible没有普通DOO来源资格", placement.TypeID, object)
				}
				var model render.ModelAsset
				for _, asset := range p.Scene.Models {
					if asset.Key == object.Asset && asset.SourceKey == object.ModelSourceKey {
						model = asset
					}
				}
				if placement.TypeID == ([4]byte{'D', '1', '0', 'N'}) {
					if model.Definition == nil || model.HasRootExtent {
						t.Fatal("无MODL被补成声明零盒或丢失原网格", model)
					}
				} else if !model.HasRootExtent || model.RootExtent != want {
					t.Fatal("冷目录原声明被改值、替为GEOS或未携带", placement.TypeID, model.RootExtent)
				}
				switch placement.TypeID {
				case [4]byte{'D', '1', '0', '8'}:
					if profile.Kind != "doodad" || object.Appearance.EffectiveScale != ([3]float32{-4, 6, -8}) || ([3]float32{object.World[12], object.World[14], object.World[13]}) != ([3]float32{3, 5, 7}) {
						t.Fatal("原轴有符号有效scale或origin被旋转矩阵反解替代", object)
					}
					before := placement
					placement.Scale, placement.RuntimeAngle = [3]float32{1, -2, 3}, .75
					next := ObjectFor(placement, profile)
					if !next.DoodadVisibility || next.Appearance.EffectiveScale != ([3]float32{2, -4, 6}) || next.World == object.World || p.Placements[before.Handle] != before {
						t.Fatal("同一热构造入口未刷新scale/角或改写了原作者", next)
					}
				case [4]byte{'B', '1', '0', '8'}:
					if profile.Kind != "destructible" || object.Appearance.EffectiveScale != ([3]float32{1, 2, 3}) {
						t.Fatal("destructible未沿既有bsca比例进入同一来源域", object, profile)
					}
				case [4]byte{'D', '1', '0', 'F'}:
					if model.Definition != nil || model.PRE2 == nil {
						t.Fatal("纯FX头测试借了GEOS资格", model)
					}
				}
			}
			for _, object := range p.UnitItemObjects {
				if object.DoodadVisibility || objects[object.ID] != object {
					t.Fatal("相同模型的unit/item误进普通DOO声明门", object)
				}
			}
		}
		check(prepared)
		if err = doc.BindNativePoints(prepared.Scene.DocID, prepared.Scene.Revision, prepared.Scene.NativePoints); err != nil {
			t.Fatal(err)
		}
		if err = doc.BindPathingRules(prepared.PathingRules); err != nil {
			t.Fatal(err)
		}
		warm, err := PrepareRecovery(context.Background(), doc, prepared)
		if err != nil || !SameResources(prepared, warm) {
			t.Fatal("同Doc暖准备丢失真实来源", err)
		}
		check(warm)
		freshDoc, fresh, _ := r70SceneOpen(t, mapPath, gameDir)
		if freshDoc.State().DocID == doc.State().DocID {
			t.Fatal("新Doc冷重建未换身份")
		}
		check(fresh)
		if raw, err := doc.ReadOriginalMember(`r108\fx.mdx`); err != nil || !bytes.Equal(raw, fx) {
			t.Fatal("Prepare或暖恢复修改原模型成员", err)
		}
		// ShadowOnly原入口没有主模型资源；不要求来源bool字面false，也不为它补清标记代码。
		shadow, visible := sceneObjectFor(editdoc.Placement{Life: 255}, Profile{Kind: "destructible", ShadowMask: render.AssetKey{9}})
		if !visible || !shadow.ShadowOnly || shadow.Asset != (render.AssetKey{}) {
			t.Fatal("只影子入口伪造了主模型draw", shadow)
		}
	})
	t.Run("canonical物理共享与compiledBody都保原头值", func(t *testing.T) {
		files := r3ModelFiles()
		files[`models\tree.mdx`] = r108DeclaredRootSource(r3SourceModel())
		files[`models\fx.mdx`] = r108DeclaredRootSource(r30Binary(t, []byte(r13ResourceFX), 800))
		i, _ := r3Importer(files)
		legacy, err := i.modelRequest(&Profile{Path: `models\fx.mdx`}, true)
		if err != nil {
			t.Fatal(err)
		}
		game, err := i.model(&Profile{Path: `models\fx.mdx`})
		if err != nil || game.Definition != nil || game.PRE2 != legacy.PRE2 || game.Key != legacy.Key || len(i.modelCache) != 1 {
			t.Fatal("Game取头拆了Legacy纯FX的物理正文或canonical单槽", err)
		}
		game.RootExtent.Minimum[0] = 3
		warm, err := i.model(&Profile{Path: `models\fx.mdx`})
		if err != nil || !legacy.HasRootExtent || legacy.RootExtent != want || !warm.HasRootExtent || warm.RootExtent != want || warm.PRE2 != legacy.PRE2 {
			t.Fatal("命中视图丢头或返回值修改了共享根", err, legacy.RootExtent, warm.RootExtent)
		}
		first, err := i.model(&Profile{Path: `models\tree.mdx`, teamColorKnown: true, teamColor: 1})
		if err != nil {
			t.Fatal(err)
		}
		second, err := i.model(&Profile{Path: `models\tree.mdx`, teamColorKnown: true, teamColor: 2})
		if err != nil || second.Definition != first.Definition || first.SourceKey == second.SourceKey || !second.HasRootExtent || second.RootExtent != want {
			t.Fatal("不同view未借同一compiled-body或丢失原MODL", err)
		}
		// 此处读现有私有modelCache，只核每个真实结果／body值携头，不从缓存值生成expected。
		for _, cached := range i.modelCache {
			if !cached.HasRootExtent || cached.RootExtent != want {
				t.Fatal("缓存或body字面量没有带原声明", cached.RootExtent)
			}
		}
	})
}
