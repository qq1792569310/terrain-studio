package sceneimport

import (
	"bytes"
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

func TestR9SpecialMaxHeightUsesActualSources(t *testing.T) {
	i, original, _ := r6CliffImporter(resourceMap{`ui\miscdata.txt`: []byte("[Terrain]\nMaxHeight=1536\n")})
	a, base, err := i.specialHeight(newCliffBudget(1 << 20))
	if err != nil {
		t.Fatal(err)
	}
	original.files["war3mapmisc.txt"] = []byte("[Terrain]\nMaxHeight=1536\n")
	b, mapped, err := i.specialHeight(newCliffBudget(1 << 20))
	if err != nil {
		t.Fatal(err)
	}
	if a.Info().MaxLayer != 14 || b.Info().MaxLayer != 14 || base.Key == mapped.Key || mapped.Selected.Source != "map" || !mapped.MapFieldPresent || mapped.ValueBits != 0x44c00000 || a.Ground() == nil {
		t.Fatal("实际MaxHeight源/商未接入", base, mapped)
	}
	for _, value := range []string{"", "NaN", "garbage"} {
		original.files["war3mapmisc.txt"] = []byte("[Terrain]\nMaxHeight=" + value + "\n")
		if _, _, err := i.specialHeight(newCliffBudget(1 << 20)); err == nil {
			t.Fatal("空/坏配置被默认值掩盖", value)
		}
	}
	delete(original.files, "war3mapmisc.txt")
	original.bad = map[string]error{"war3mapmisc.txt": errors.New("CRC")}
	if _, _, err := i.specialHeight(newCliffBudget(1 << 20)); err == nil {
		t.Fatal("坏map覆盖变absent")
	}
	delete(original.bad, "war3mapmisc.txt")
	original.files[`ui\miscdata.txt`] = []byte("[Terrain]\nMinHeight=-128\n")
	if _, _, err := i.specialHeight(newCliffBudget(1 << 20)); err == nil {
		t.Fatal("MaxHeight缺字段被8191/15替代")
	}
}

func TestR9SpecialRuntimeCompilesOnceBeforePathingAndSelection(t *testing.T) {
	files, p := r9ColdFiles(t, r9DefaultRaw())
	i, b, ground, table := r9ColdSetup(t, files, p)
	count := 0
	b.budget.started = func(stage string) {
		if stage == "special-runtime-compile" {
			count++
		}
	}
	if err := i.prepareSpecial(p, r9Seed(p), table, nil, b, nil); err != nil {
		t.Fatal(err)
	}
	definition := p.Special.Definition
	if err := i.prepareR2Resources(p, r9Seed(p), ground, table, nil); err != nil {
		t.Fatal(err)
	}
	if err := i.prepareCliffs(p, ground, b, nil); err != nil {
		t.Fatal(err)
	}
	if count != 1 || p.PathingRules.SpecialRuntime != definition || p.Cliffs.State.SpecialRuntime() != definition || p.Special.Height.Ground() != p.Cliffs.Ground {
		t.Fatal("两个消费者各自编译或绕过同一事实", count)
	}
	for _, records := range [][]doo.SpecialDoodad{nil, {{TypeID: [4]byte{'N', 'O', 'N', 'E'}, X: 4, Y: 4}}} {
		fs, q := r9ColdFiles(t, records)
		r9CompleteCold(t, fs, q, nil)
		if len(records) == 0 {
			if q.Special != nil || q.PathingRules.SpecialRuntime != nil || q.Cliffs.State.SpecialRuntime() != nil {
				t.Fatal("raw0未保legacy nil")
			}
		} else if q.Special == nil || q.Special.Definition.Info().RuntimeCount != 0 || q.PathingRules.SpecialRuntime == nil {
			t.Fatal("非空raw全inactive被伪装nil")
		}
	}
}

func TestR9SpecialInactiveRecordsDoNotReadModelFields(t *testing.T) {
	for _, tc := range []struct {
		name  string
		raw   doo.SpecialDoodad
		alpha byte
		high  bool
		state special.RawState
	}{
		{"None", doo.SpecialDoodad{TypeID: [4]byte{'N', 'O', 'N', 'E'}, X: 4, Y: 4}, 0, false, special.NoRuntimePathTexNone},
		{"Bounds", doo.SpecialDoodad{TypeID: r9Type, X: 16, Y: 16}, 0, false, special.NoRuntimeBounds},
		{"Height", doo.SpecialDoodad{TypeID: r9Type, X: 8, Y: 8}, 255, true, special.NoRuntimeHeight},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files, p := r9ColdFiles(t, []doo.SpecialDoodad{tc.raw})
			files[`doodads\doodads.slk`] = bytes.ReplaceAll(files[`doodads\doodads.slk`], []byte("K1\n"), []byte("K1.5\n"))
			delete(files, `models\floor.mdx`)
			files["p.tga"] = r5WaterTGA(8, 8, []byte{0, 0, 255, tc.alpha})
			if tc.high {
				for n := range p.Scene.Terrain.Points {
					p.Scene.Terrain.Points[n][6] = 0xfe
					p.GroundBytes[n*7+6] = 0xfe
				}
				p.Terrain.Points = bytes.Clone(p.GroundBytes)
				files["war3map.w3e"] = (&w3e.Terrain{Version: 11, MainTileset: 'L', Width: 17, Height: 17, CenterX: -1024, CenterY: -1024, GroundIDs: p.Terrain.GroundIDs, CliffIDs: p.Terrain.CliffIDs, Points: p.GroundBytes}).Build()
			}
			i, b, _, table := r9ColdSetup(t, files, p)
			if err := i.prepareSpecial(p, r9Seed(p), table, nil, b, nil); err != nil {
				t.Fatal("inactive误读模型字段", err)
			}
			if p.Special.Manifest.Raw[0].State != tc.state || len(p.Special.Manifest.ModelRules) != 0 || len(p.Special.Manifest.Fields) != 1 {
				t.Fatal("inactive不保原raw或读了模型", p.Special.Manifest)
			}
		})
	}
	files, p := r9ColdFiles(t, []doo.SpecialDoodad{{TypeID: r9Type, X: 16, Y: 16}})
	files["p.tga"] = []byte("坏构造")
	i, b, _, table := r9ColdSetup(t, files, p)
	if err := i.prepareSpecial(p, r9Seed(p), table, nil, b, nil); err == nil || p.Special != nil {
		t.Fatal("Bounds inactive省略了准入必需的pathTex", err)
	}
	if !errors.Is(specialFieldFailure(SpecialFieldSource{}, "边界"), editdoc.ErrUnsupported) {
		t.Fatal("typed门退化")
	}
}
