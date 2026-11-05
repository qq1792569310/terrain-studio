package sceneimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/units"
)

// 独立经典字段夹具；不调用产品writer，也不把库存条目伪造成地上物品。
func r75SceneWire(values []units.Placement, inventory bool) []byte {
	out := make([]byte, 16)
	copy(out, "W3do")
	binary.LittleEndian.PutUint32(out[4:], 8)
	binary.LittleEndian.PutUint32(out[8:], 11)
	binary.LittleEndian.PutUint32(out[12:], uint32(len(values)))
	for n, v := range values {
		row := make([]byte, 107)
		copy(row, v.TypeID[:])
		binary.LittleEndian.PutUint32(row[4:], uint32(v.Variation))
		for k, value := range []float32{v.X, v.Y, v.Z, v.Rotation, v.Scale[0], v.Scale[1], v.Scale[2]} {
			binary.LittleEndian.PutUint32(row[8+k*4:], math.Float32bits(value))
		}
		row[36] = 2
		for offset, value := range map[int]int32{37: v.Owner, 43: v.HitPoints, 47: -1, 51: -1, 59: 12500, 67: 1, 91: -1, 95: v.CustomColor, 99: -1, 103: v.CreationNumber} {
			binary.LittleEndian.PutUint32(row[offset:], uint32(value))
		}
		if n == 0 && inventory {
			binary.LittleEndian.PutUint32(row[83:], 1)
			tail := append([]byte(nil), row[87:]...)
			row = append(row[:87], make([]byte, 8)...)
			copy(row[91:], "ratf")
			row = append(row, tail...)
		}
		out = append(out, row...)
	}
	return out
}

const r75SceneMesh = `Version { FormatVersion 800, }
Sequences 3 { Anim "Stand" { Interval {0,1000}, } Anim "Stand Alternate" { Interval {1000,2000}, } Anim "Death" { Interval {2000,3000}, NonLooping, } }
Textures 1 { Bitmap { ReplaceableId 1, } }
Materials 1 { Material { Layer { FilterMode None, Unshaded, static TextureID 0, static Alpha 1, } } }
Bone "Root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }
PivotPoints 1 { {0,0,0}, }
Geoset { Vertices 3 { {0,0,0},{64,0,0},{0,64,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, } TVertices 3 { {0,0},{1,0},{0,1}, } VertexGroup {0,0,0,} Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, } MaterialID 0, }`

func TestR75SceneImportUnitItemPreview(t *testing.T) {
	t.Run("真实原包物编目录与暖冷保全", func(t *testing.T) {
		files, game := r8FullColdFiles()
		values := []units.Placement{
			{TypeID: [4]byte{'h', 'f', 'o', 'o'}, X: 0, Y: 0, Z: 91, Scale: [3]float32{1, 1, 1}, Owner: 0, HitPoints: -1, CustomColor: -1, CreationNumber: -9},
			{TypeID: [4]byte{'h', 'f', 'o', 'o'}, X: 128, Y: 128, Scale: [3]float32{1, 1, 1}, Owner: 1, HitPoints: -1, CustomColor: -1, CreationNumber: -9},
			{TypeID: [4]byte{'r', 'a', 't', 'f'}, X: 256, Y: 128, Scale: [3]float32{1, 1, 1}, Owner: 15, HitPoints: -1, CustomColor: -1},
			{TypeID: [4]byte{'s', 'l', 'o', 'c'}, Scale: [3]float32{1, 1, 1}, HitPoints: -1, CustomColor: -1},
			{TypeID: [4]byte{'H', '0', '7', '5'}, X: 128, Scale: [3]float32{2, 3, 4}, Owner: 0, HitPoints: -1, CustomColor: -1},
			{TypeID: [4]byte{'i', '0', '7', '5'}, Y: 128, Scale: [3]float32{1, 1, 1}, Owner: 15, HitPoints: -1, CustomColor: -1},
		}
		wire := r75SceneWire(values, true)
		files[normalizedResource(units.FileName)] = wire
		files[`units\unitdata.slk`] = r2SLK([]string{"unitID", "movetp"}, []string{"hfoo", "foot"})
		files[`units\unitui.slk`] = r2SLK([]string{"unitUIID", "file"}, []string{"hfoo", "r75/unit.mdl"})
		files[`units\itemdata.slk`] = r2SLK([]string{"itemID", "file"}, []string{"ratf", "r75/item.mdl"})
		files[`units\humanunitfunc.txt`] = []byte("[hfoo]\nButtonPos=0,0\nButtonPos=1,1\nanimProps=\n")
		mod := func(field string, typ int32, value float32, text string) obj.Modification {
			m := obj.Modification{Type: typ, Value: int32(value), Real: value, String: text}
			copy(m.FieldID[:], field)
			return m
		}
		u := &obj.Table{Version: 2, Entries: []obj.Entry{{OldID: values[0].TypeID, NewID: values[4].TypeID, Block: obj.CustomBlock, Mods: []obj.Modification{mod("usca", obj.ValueReal, 2, ""), mod("uani", obj.ValueString, 0, "alternate"), mod("utcc", obj.ValueInt, 1, ""), mod("utco", obj.ValueInt, 1, "")}}}}
		var err error
		files["war3map.w3u"], err = u.Build()
		if err != nil {
			t.Fatal(err)
		}
		items := &obj.Table{Version: 2, Entries: []obj.Entry{{OldID: values[2].TypeID, NewID: values[5].TypeID, Block: obj.CustomBlock, Mods: []obj.Modification{mod("isca", obj.ValueReal, .5, ""), mod("iclr", obj.ValueInt, 64, "")}}}}
		files["war3map.w3t"], err = items.Build()
		if err != nil {
			t.Fatal(err)
		}
		files[`r75\unit.mdl`] = []byte(r75SceneMesh)
		files[`r75\item.mdl`] = []byte(strings.Replace(r75SceneMesh, "ReplaceableId 1,", `Image "r75/item.tga",`, 1))
		files[`r75\item.tga`] = r2TGA(1, 1, []byte{255, 255, 255, 255})
		for color, rgba := range [][4]byte{{255, 0, 0, 255}, {0, 0, 255, 255}} {
			files[fmtTeamColor(color)] = r2TGA(1, 1, rgba[:])
		}
		mapPath, gameDir := filepath.Join(t.TempDir(), "r75.w3x"), t.TempDir()
		r8Archive(t, mapPath, files)
		r8Archive(t, filepath.Join(gameDir, "war3.mpq"), game)
		doc, p, _ := r70SceneOpen(t, mapPath, gameDir)
		check := func(p *Prepared) {
			if p.UnitItems == nil || len(p.UnitItems.File.Placements) != 6 || len(p.UnitItems.Entries) != 6 || len(p.UnitItemObjects) != 6 || len(p.Scene.Objects) != 5 {
				t.Fatal("原ordinal分母／实际地上对象数错误", p.UnitItems, len(p.Scene.Objects))
			}
			for n, e := range p.UnitItems.Entries {
				if n == 3 {
					if e.Ready || e.Kind != UnitItemMarker || e.Reason == "" {
						t.Fatal(e)
					}
					continue
				}
				if !e.Ready {
					t.Fatal(n, e)
				}
			}
			if p.UnitItems.Entries[0].TeamColor != 0 || p.UnitItems.Entries[1].TeamColor != 1 || p.UnitItems.Entries[4].TeamColor != 1 || p.UnitItems.Entries[4].AnimProps != "alternate" || p.UnitItemObjects[4].Appearance.EffectiveScale != ([3]float32{4, 6, 8}) || p.UnitItemObjects[5].Appearance.DefinitionRGB[0] != 64 || p.UnitItemObjects[5].Appearance.EffectiveScale[0] != .5 {
				t.Fatal("物编／有效颜色／三轴比例未消费", p.UnitItems.Entries, p.UnitItemObjects)
			}
			if p.UnitItemObjects[0].ID == p.UnitItemObjects[1].ID || p.UnitItems.File.Placements[0].CreationNumber != -9 || p.UnitItems.File.Placements[1].CreationNumber != -9 || len(p.Profiles) != 0 || len(p.Placements) != 0 {
				t.Fatal("creation编号冒唯一或污染作者目录")
			}
			var red, blue render.ModelAsset
			for _, m := range p.Scene.Models {
				if m.SourceKey == p.UnitItems.Entries[0].ModelSourceKey {
					red = m
				}
				if m.SourceKey == p.UnitItems.Entries[1].ModelSourceKey {
					blue = m
				}
			}
			if red.Definition == nil || red.Definition != blue.Definition || red.NodePose != blue.NodePose || red.RuntimeSourceKey != blue.RuntimeSourceKey || red.SourceKey == blue.SourceKey || red.Key == blue.Key || red.Textures[0].Texture == blue.Textures[0].Texture {
				t.Fatal("两色编译正文／逻辑来源／真实绑定共享错误")
			}
			// 单位表由Document冷读一次并作为作者域持有，导入只入账typed镜像。
			seenWire, seenTyped := true, false
			var retained uint64
			if err := p.VisitModelColdAllocations(func(identity any, n uint64) error {
				if identity == nil || !reflect.TypeOf(identity).Comparable() || n == 0 {
					t.Fatalf("真实冷收据包含无效叶：身份类型=%T 字节=%d", identity, n)
				}
				retained += n
				if identity == unsafe.SliceData(p.UnitItems.File.Placements) {
					seenTyped = true
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if !seenWire || !seenTyped {
				t.Fatal("原单位来源／typed owned叶未入账")
			}
			if retained != p.ModelPreparationCost.RetainedBytes {
				t.Fatalf("真实冷收据与保活报价不同：叶合计=%d 报价=%d", retained, p.ModelPreparationCost.RetainedBytes)
			}
		}
		check(p)
		if err = doc.BindNativePoints(p.Scene.DocID, p.Scene.Revision, p.Scene.NativePoints); err != nil {
			t.Fatal(err)
		}
		if err = doc.BindPathingRules(p.PathingRules); err != nil {
			t.Fatal(err)
		}
		fresh, err := PrepareRecovery(context.Background(), doc, p)
		if err != nil {
			t.Fatal(err)
		}
		if reflect.ValueOf(fresh.UnitItems.Types).Pointer() != reflect.ValueOf(p.UnitItems.Types).Pointer() || !SameResources(p, fresh) || !reflect.DeepEqual(fresh.UnitItems.Entries, p.UnitItems.Entries) || !reflect.DeepEqual(fresh.UnitItemObjects, p.UnitItemObjects) {
			t.Fatal("暖恢复重读或改变冻结目录")
		}
		check(fresh)
		_, cold, _ := r70SceneOpen(t, mapPath, gameDir)
		check(cold)
		got, err := doc.ReadOriginalMember(units.FileName)
		if err != nil || !bytes.Equal(got, wire) {
			t.Fatal("准备／恢复改写库存或原单位成员", err)
		}
	})
	t.Run("ROC字面原包目录模型与World", func(t *testing.T) {
		wire, err := os.ReadFile(filepath.Join("..", "war3", "units", "testdata", "classic-7-9.doo"))
		if err != nil {
			t.Fatal(err)
		}
		if len(wire) != 452 {
			t.Fatal("ROC原包夹具不是事前452B", len(wire))
		}
		original := bytes.Clone(wire)
		files, game := r8FullColdFiles()
		files[normalizedResource(units.FileName)] = wire
		files[`units\unitdata.slk`] = r2SLK([]string{"unitID", "movetp"}, []string{"hfoo", "foot"})
		files[`units\unitui.slk`] = r2SLK([]string{"unitUIID", "file"}, []string{"hfoo", "r92b/unit.mdl"})
		files[`units\itemdata.slk`] = r2SLK([]string{"itemID", "file"}, []string{"ratf", "r92b/item.mdl"})
		files[`units\humanunitfunc.txt`] = []byte("[hfoo]\nanimProps=\n")
		files[`r92b\unit.mdl`] = []byte(r75SceneMesh)
		files[`r92b\item.mdl`] = []byte(strings.Replace(r75SceneMesh, "ReplaceableId 1,", `Image "r92b/item.tga",`, 1))
		files[fmtTeamColor(4)] = r2TGA(1, 1, []byte{255, 0, 0, 255})
		files[`r92b\item.tga`] = r2TGA(1, 1, []byte{0, 255, 255, 255})
		mapPath, gameDir := filepath.Join(t.TempDir(), "r92b-roc.w3x"), t.TempDir()
		r8Archive(t, mapPath, files)
		r8Archive(t, filepath.Join(gameDir, "war3.mpq"), game)
		doc, prepared, _ := r70SceneOpen(t, mapPath, gameDir)
		catalog := prepared.UnitItems
		if catalog == nil || catalog.File.Version != 7 || catalog.File.SubVersion != 9 || len(catalog.File.Placements) != 4 || len(catalog.Entries) != 4 || len(prepared.UnitItemObjects) != 4 || len(prepared.Scene.Objects) != 2 {
			t.Fatal("ROC原包分母／显示槽或实际对象数错误", catalog, len(prepared.Scene.Objects))
		}
		for ordinal, entry := range catalog.Entries {
			if ordinal >= 2 {
				if entry.Kind != UnitItemMarker || entry.Ready || entry.Reason == "" {
					t.Fatal("随机marker被造出运行实体", ordinal, entry)
				}
				continue
			}
			wantKind := UnitItemUnit
			if ordinal == 1 {
				wantKind = UnitItemGroundItem
			}
			object := prepared.UnitItemObjects[ordinal]
			if !entry.Ready || entry.Kind != wantKind || entry.Asset == (render.AssetKey{}) || entry.ModelSourceKey == (render.LogicalSourceKey{}) || object.Asset != entry.Asset || object.ModelSourceKey != entry.ModelSourceKey {
				t.Fatal("ROC实际类别／模型来源未接显示对象", ordinal, entry, object)
			}
			found := false
			for _, model := range prepared.Scene.Models {
				if model.Key == entry.Asset && model.SourceKey == entry.ModelSourceKey {
					found = model.Definition != nil && model.NodePose != nil
				}
			}
			if !found {
				t.Fatal("ROC目录模型来源未进入实际Scene", ordinal)
			}
		}
		// 既有r8地形原点为0；这两条各有负坐标，沿R75图外政策保原Z。矩阵为事前字面，不取got回填。
		expectedWorlds := [2][16]float32{
			{0: .87758255, 2: .47942555, 5: .5, 8: -.9588511, 10: 1.7551651, 12: 128, 13: 37.5, 14: -256, 15: 1},
			{0: .7266843, 2: -.18555297, 5: 1.25, 8: .12370198, 10: .4844562, 12: -384, 13: -3.25, 14: 64, 15: 1},
		}
		for ordinal, expected := range expectedWorlds {
			object := prepared.UnitItemObjects[ordinal]
			for element, value := range expected {
				if math.Abs(float64(object.World[element]-value)) > 1e-6 {
					t.Fatal("ROC World与独立位置／弧度／非等比scale不符", ordinal, element, object.World, expected)
				}
			}
			published := false
			for _, sceneObject := range prepared.Scene.Objects {
				if sceneObject.ID == object.ID && sceneObject.World == object.World && sceneObject.ModelSourceKey == object.ModelSourceKey {
					published = true
				}
			}
			if !published {
				t.Fatal("ROC World未随真实对象进入Scene", ordinal)
			}
		}
		if catalog.File.Placements[0].CreationNumber != -7 || catalog.File.Placements[1].CreationNumber != -7 || prepared.UnitItemObjects[0].ID == prepared.UnitItemObjects[1].ID {
			t.Fatal("重复creation被用作唯一身份")
		}
		got, err := doc.ReadOriginalMember(units.FileName)
		if err != nil || !bytes.Equal(got, original) || !bytes.Equal(wire, original) {
			t.Fatal("ROC Prepare改写了原成员或借用wire", err)
		}
	})
	t.Run("真实mesh与PRE2及RIBB三绑定", func(t *testing.T) {
		source := string(r16ResourceSource(true, true, 2))
		source = strings.ReplaceAll(source, `Image "a.blp", ReplaceableId 31,`, `Image "r75/old-color.tga", ReplaceableId 1,`)
		source = strings.ReplaceAll(source, `Image "b.blp", ReplaceableId 32,`, `Image "r75/old-glow.tga", ReplaceableId 2,`)
		// A自身指定Glow，B以own0继承TEXS Color；两者保留非空旧路径作反例。
		source = strings.ReplaceAll(source, "TextureID 0, ReplaceableId 31,", "TextureID 0, ReplaceableId 2,")
		source = strings.ReplaceAll(source, "TextureID 0, ReplaceableId 32,", "TextureID 0, ReplaceableId 0,")
		files := resourceMap{`r75\fx.mdl`: []byte(source)}
		colors := [2][4]byte{{255, 0, 0, 255}, {0, 0, 255, 255}}
		glows := [2][4]byte{{255, 64, 0, 255}, {0, 64, 255, 255}}
		files[`r75\old-color.tga`] = r2TGA(1, 1, []byte{0, 255, 0, 255})
		files[`r75\old-glow.tga`] = r2TGA(1, 1, []byte{255, 255, 0, 255})
		for color, rgba := range colors {
			files[fmtTeamColor(color)] = r2TGA(1, 1, rgba[:])
			files[strings.Replace(fmtTeamColor(color), `teamcolor\teamcolor`, `teamglow\teamglow`, 1)] = r2TGA(1, 1, glows[color][:])
		}
		i, _ := r3Importer(files)
		var models [2]render.ModelAsset
		for n := range models {
			profile := Profile{Path: "r75/fx.mdl", teamColorKnown: true, teamColor: uint8(n)}
			m, _, err := i.modelRequestDomain(&profile, true, mdx.ClassicMaterialGameD3D9, true, modelDispatchSelectedExtension)
			if err != nil {
				t.Fatal(err)
			}
			models[n] = m
			if m.Definition == nil || m.PRE2 == nil || m.Ribbon == nil || len(m.Textures) != 2 || len(m.PRE2Textures) != 2 || len(m.RibbonTextures) != 2 {
				t.Fatal("三实际需求未全准备", m)
			}
			meshRequirements, pre2Requirements := m.Definition.TextureRequirements(), m.PRE2.PRE2TextureRequirements()
			if meshRequirements[0].Source.Path != "r75/old-color.tga" || meshRequirements[0].Source.ReplaceableID != 1 || meshRequirements[1].Source.Path != "r75/old-glow.tga" || meshRequirements[1].Source.ReplaceableID != 2 || len(pre2Requirements) != 2 || pre2Requirements[0].ReplaceableID != 2 || pre2Requirements[1].ReplaceableID != 0 || pre2Requirements[1].Source.ReplaceableID != 1 || pre2Requirements[1].Source.Path != "r75/old-color.tga" {
				t.Fatal("反例没有保留原TEXS路径或PRE2 own／inherit声明")
			}
			checkTexture := func(key render.AssetKey, want [4]byte) {
				t.Helper()
				texture := i.textures[key]
				if len(texture.Levels) != 1 || !bytes.Equal(texture.Levels[0].Pixels, want[:]) {
					t.Fatal("没有消费该玩家的实际队色／光晕纹理", n, texture, want)
				}
			}
			checkTexture(m.Textures[0].Texture, colors[n])
			checkTexture(m.Textures[1].Texture, glows[n])
			checkTexture(m.PRE2Textures[0].Binding.Texture, glows[n])
			checkTexture(m.PRE2Textures[1].Binding.Texture, colors[n])
			checkTexture(m.RibbonTextures[0].Binding.Texture, colors[n])
			checkTexture(m.RibbonTextures[1].Binding.Texture, glows[n])
		}
		a, b := models[0], models[1]
		if a.Definition != b.Definition || a.NodePose != b.NodePose || a.PRE2 != b.PRE2 || a.Ribbon != b.Ribbon || a.RuntimeSourceKey != b.RuntimeSourceKey || a.SourceKey == b.SourceKey || a.Key == b.Key {
			t.Fatal("颜色view没有复用同源编译正文")
		}
		for n := 0; n < 2; n++ {
			if a.Textures[n].Texture == b.Textures[n].Texture || a.PRE2Textures[n].Binding.Texture == b.PRE2Textures[n].Binding.Texture || a.RibbonTextures[n].Binding.Texture == b.RibbonTextures[n].Binding.Texture {
				t.Fatal("某实际消费者仍绑定同色", n)
			}
		}
	})
	t.Run("坏字段与明确类别政策", func(t *testing.T) {
		u, _ := slk.Parse(r2SLK([]string{"ID"}, []string{"hfoo"}))
		ui, _ := slk.Parse(r2SLK([]string{"ID", "file"}, []string{"hfoo", "unit.mdl"}))
		items, _ := slk.Parse(r2SLK([]string{"ID", "file"}, []string{"ratf", "item.mdl"}))
		v := units.Placement{TypeID: [4]byte{'h', 'f', 'o', 'o'}, Owner: 3, CustomColor: 1}
		e, _, err := resolveUnitItem(v, u, ui, items, nil, nil, nil)
		if err != nil || e.TeamColor != 1 {
			t.Fatal(e, err)
		}
		mods := &obj.Table{Entries: []obj.Entry{{OldID: v.TypeID, NewID: v.TypeID, Mods: []obj.Modification{{FieldID: [4]byte{'u', 'm', 'd', 'l'}, Type: obj.ValueInt, Value: 1}}}}}
		mods.Reindex()
		if _, _, err = resolveUnitItem(v, u, ui, items, mods, nil, nil); err == nil {
			t.Fatal("坏覆盖退回stock字符串")
		}
		v.TypeID = [4]byte{'u', 'D', 'N', 'R'}
		e, _, err = resolveUnitItem(v, u, ui, items, nil, nil, nil)
		if err != nil || e.Kind != UnitItemMarker || e.Ready {
			t.Fatal(e, err)
		}
		v.TypeID = [4]byte{'Z', 'Z', 'Z', 'Z'}
		e, _, _ = resolveUnitItem(v, u, ui, items, nil, nil, nil)
		if e.Kind != UnitItemUnknown || e.Reason == "" {
			t.Fatal("按FourCC形状猜类别")
		}
	})
}

func fmtTeamColor(color int) string {
	return `replaceabletextures\teamcolor\teamcolor0` + string(rune('0'+color)) + `.tga`
}
