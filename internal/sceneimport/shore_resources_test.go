package sceneimport

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"sort"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/water"
)

func r13ShoreTable(row map[string]string, omit string) []byte {
	keys := []string{}
	for key := range row {
		if key != omit {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("ID;PWXL;N;E\nC;X1;Y1;K\"waterID\"\nC;X1;Y2;K\"YSha\"\n")
	for n, key := range keys {
		fmt.Fprintf(&b, "C;X%d;Y1;K%q\nC;X%d;Y2;K%q\n", n+2, key, n+2, row[key])
	}
	b.WriteString("E\n")
	return []byte(b.String())
}
func r13ShoreRow() map[string]string {
	row := r5WaterRow()
	for key, value := range map[string]string{"mmred": "1", "mmgreen": "2", "mmblue": "3", "mmalpha": "4", "shoreinfog": "1", "impassable": "0", "shoresvar": "0", "shoreocvar": "0", "shoreicvar": "0"} {
		row[key] = value
	}
	return row
}
func r13ShoreFiles(row map[string]string) resourceMap {
	files := r5WaterFiles()
	files[`terrainart\water.slk`] = r13ShoreTable(row, "")
	files[`ui\miscdata.txt`] = append(files[`ui\miscdata.txt`], []byte("\n[Water]\nWavesDepth=16\nDeepLevelPathing=64\n")...)
	w3i := r5WaterMapInfo(true)
	binary.LittleEndian.PutUint32(w3i[72:], 1<<16|1<<11|1<<12)
	files[`war3map.w3i`] = w3i
	return files
}

func TestR13ShoreColdZeroVariantsDryFailureAndOriginalGlobals(t *testing.T) {
	row := r13ShoreRow()
	files := r13ShoreFiles(row)
	i, _ := r5WaterImporter(files)
	p := r5WaterPrepared()
	if err := i.prepareWaterAndShore(p, nil); err != nil {
		t.Fatal(err)
	}
	if p.Shore == nil || !p.Shore.Complete() || p.Shore.MinimapRGBA != [4]byte{1, 2, 3, 4} || !p.Shore.GatesKnown || !p.Shore.Rules.RollingShore {
		t.Fatal("零变体读了未消费stem/dir或丢原全局", p.Shore)
	}
	for _, field := range p.Shore.Fields {
		if field.Field == "shoredir" || strings.HasSuffix(field.Field, "file") {
			t.Fatal("count0没有原早退", field)
		}
	}
	for family := range p.Shore.Families {
		if p.Shore.Families[family].Fact.Stage != "zero-variants" || len(p.Shore.Families[family].Slots) != 0 {
			t.Fatal(p.Shore.Families)
		}
	}
	row = r13ShoreRow()
	row["shoresvar"] = "3"
	row["shoresfile"] = "S"
	row["shoredir"] = "Shore"
	files = r13ShoreFiles(row)
	i, _ = r5WaterImporter(files)
	dry := r5WaterPrepared()
	for n := range dry.Scene.Terrain.Points {
		dry.Scene.Terrain.Points[n][4] = 0
	}
	if err := i.prepareWaterAndShore(dry, nil); err != nil || dry.Scene.Water != nil || dry.Water == nil || dry.Shore.Complete() || dry.Shore.Families[0].Fact.Stage != "variant-capacity" {
		t.Fatal("潜在坏族阻断干图/提前创建水类型或clamp3", err, dry.Shore)
	}
	broken := resourceMap{}
	i, _ = r5WaterImporter(broken)
	dry = r5WaterPrepared()
	for n := range dry.Scene.Terrain.Points {
		dry.Scene.Terrain.Points[n][4] = 0
	}
	if err := i.prepareWaterAndShore(dry, nil); err != nil || dry.WaterPreparation.State != "unavailable" || dry.Scene.Water != nil {
		t.Fatal("未消费水资源坏读使干图失效", err)
	}
	// 首类型LSha fallback不能填原YSha重查三全局；该失败有独立manifest身份。
	files = r13ShoreFiles(r13ShoreRow())
	files[`terrainart\water.slk`] = bytes.ReplaceAll(files[`terrainart\water.slk`], []byte("YSha"), []byte("LSha"))
	i, _ = r5WaterImporter(files)
	p = r5WaterPrepared()
	if err := i.prepareWaterAndShore(p, nil); err != nil || p.Water == nil || p.Water.Manifest.SelectedRow != "LSha" || p.Shore.Failure.Stage != "original-sha" || p.Shore.Key == (render.AssetKey{}) {
		t.Fatal("原Sha重查被fallback抹去或失败无身份", err, p.Shore)
	}
}

const r13ResourceFX = `Version { FormatVersion 800, } Sequences 1 { Anim "Stand" { Interval {0,1000}, } }
Textures 1 { Bitmap { Image "a.blp", WrapWidth, } }
ParticleEmitter2 "A" { ObjectId 0, static Speed 0, static Variation 0, static Latitude 0, static Gravity 0, LifeSpan 1, static EmissionRate 1, static Width 1, static Length 1,
Blend, Rows 1, Columns 1, Head, Time 0.5, SegmentColor { Color {1,1,1}, Color {1,1,1}, Color {1,1,1}, } Alpha {255,255,0}, ParticleScaling {1,1,1}, LifeSpanUVAnim {0,0,1}, DecayUVAnim {0,0,1}, TailUVAnim {0,0,1}, TailDecayUVAnim {0,0,1}, TextureID 0, ReplaceableId 31, }
ParticleEmitter2 "B" { ObjectId 1, static Speed 0, static Variation 0, static Latitude 0, static Gravity 0, LifeSpan 1, static EmissionRate 1, static Width 1, static Length 1,
Blend, Rows 1, Columns 1, Head, Time 0.5, SegmentColor { Color {1,1,1}, Color {1,1,1}, Color {1,1,1}, } Alpha {255,255,0}, ParticleScaling {1,1,1}, LifeSpanUVAnim {0,0,1}, DecayUVAnim {0,0,1}, TailUVAnim {0,0,1}, TailDecayUVAnim {0,0,1}, TextureID 0, ReplaceableId 32, }
PivotPoints 2 { {0,0,0}, {0,0,0}, }`

func TestR13PureEffectsEmitterTexturesRuntimeSourceAndMeshReplacement(t *testing.T) {
	files := resourceMap{`models\fx.mdl`: []byte(r13ResourceFX), `a.blp`: fixtureMips(), `replacement.tga`: r5WaterTGA(1, 1, []byte{1, 19, 53, 255})}
	i, _ := r3Importer(files)
	profile := Profile{Path: `Models\Fx.MDL`, TextureID: 31, TextureFile: "replacement.tga"}
	fx, err := i.modelRequest(&profile, true)
	if err != nil {
		t.Fatal(err)
	}
	if fx.Definition != nil || fx.PRE2 == nil || len(fx.PRE2Textures) != 2 || len(fx.Textures) != 0 || fx.PRE2Textures[0].Binding.Texture == fx.PRE2Textures[1].Binding.Texture {
		t.Fatal("纯效果或逐emitter ownID覆盖失败", fx)
	}
	for _, binding := range fx.PRE2Textures {
		if binding.Binding.TextureID != 0 || binding.Binding.NativeSamplerFlags != 6 {
			t.Fatal("覆盖更改源TextureID/sampler", binding)
		}
	}
	other := Profile{Path: `models/fx.mdx`, TextureID: 0, TextureFile: "replacement.tga"}
	plain, err := i.modelRequest(&other, true)
	if err != nil {
		t.Fatal(err)
	}
	if plain.RuntimeSourceKey != fx.RuntimeSourceKey || plain.SourceKey == fx.SourceKey || plain.Key == fx.Key || plain.PRE2Textures[0].Binding.Texture != plain.PRE2Textures[1].Binding.Texture || plain.PRE2Textures[0].Binding.SourceKey == plain.PRE2Textures[1].Binding.SourceKey {
		t.Fatal("源/逻辑/内容身份误合并或ID0误替换")
	}
	ignored := Profile{Path: `models/fx.mdl`, TextureID: 31, TextureFile: "_not-used"}
	untouched, err := i.modelRequest(&ignored, true)
	if err != nil || untouched.PRE2Textures[0].Binding.Texture != plain.PRE2Textures[0].Binding.Texture {
		t.Fatal("首byte '_'公共早退未保", err)
	}
	// 同469270主材质支路也不要求非空原TEXS.Path为空。
	mesh := r3SourceModel()
	at := bytes.Index(mesh, []byte("TEXS"))
	if at < 0 {
		t.Fatal("夹具缺TEXS")
	}
	binary.LittleEndian.PutUint32(mesh[at+8:], 31)
	files = r3ModelFiles()
	files[`models\tree.mdx`] = mesh
	files[`replacement.tga`] = r5WaterTGA(1, 1, []byte{1, 19, 53, 255})
	i, _ = r3Importer(files)
	baseProfile := Profile{Path: `models\tree.mdx`}
	base, err := i.model(&baseProfile)
	if err != nil {
		t.Fatal(err)
	}
	changedProfile := Profile{Path: `models\tree.mdx`, TextureID: 31, TextureFile: "replacement.tga"}
	changed, err := i.model(&changedProfile)
	if err != nil || changed.Textures[0].Texture == base.Textures[0].Texture || changed.Textures[0].NativeSamplerFlags != base.Textures[0].NativeSamplerFlags || changed.RuntimeSourceKey != base.RuntimeSourceKey {
		t.Fatal("混合所需mesh覆盖路径仍借空Path门或改sampler", err)
	}
}

func TestR13TrustedProfilesAndActualNeededShoreFamilies(t *testing.T) {
	t.Run("真实冷准备高度笔画的UndoRedo保原来源", r13ShoreHeightHistory)
	on, err := ResolveEditorProfile("")
	if err != nil || !on.Info().EnforceWaterLimits || on.Info().ID != EditorProfileWaterLimitsOn {
		t.Fatal("V3默认未显式采用fallback on", err)
	}
	off, err := ResolveEditorProfile(EditorProfileWaterLimitsOff)
	if err != nil || off.Info().EnforceWaterLimits {
		t.Fatal(err)
	}
	if _, err = ResolveEditorProfile("public-rules-bypass"); err == nil {
		t.Fatal("未登记profile被接受")
	}
	files := r3ModelFiles()
	i, _ := r3Importer(files)
	i.editorProfile = on
	rulesOn := r8PolicyRules([][4]byte{{'L', 'd', 'r', 't'}})
	rulesOff := rulesOn
	// 同一实际source，profile必须进入规则身份，不能只改变显示字段。
	rulesOn.EnforceWaterLimits = true
	rulesOff.EnforceWaterLimits = false
	onID := i.brushRulesIdentity(rulesOn)
	i.editorProfile = off
	offID := i.brushRulesIdentity(rulesOff)
	if onID == offID {
		t.Fatal("受信profile未绑定RulesID")
	}
	seed := r8PolicySeed(7)
	seed.Terrain.GroundIDs = seed.Terrain.GroundIDs[:1]
	for n := 0; n < 49; n++ {
		point := seed.Terrain.Points[n*7 : n*7+7]
		point[0], point[1], point[2], point[3], point[4] = 128, 31, 0, 32, 0x40
	}
	ground, e := water.CompileGround(water.GroundRules{MaxHeight: 8191})
	if e != nil {
		t.Fatal(e)
	}
	for _, badRequired := range []bool{false, true} {
		t.Run(fmt.Sprint(badRequired), func(t *testing.T) {
			prepared := r8Preparation(t, seed)
			prepared.Rules.EnforceWaterLimits = false
			shore := &PreparedShore{Key: sha256.Sum256([]byte("R13-policy")), Ground: ground, GatesKnown: true, Rules: water.ShoreRules{Enabled: true, CliffShore: true, RollingShore: true, TypeCreated: true, WavesDepth: 16}}
			shore.Families = [3]ShoreFamily{{Fact: PreparationFact{State: "unavailable"}}, {CountKnown: true, Fact: PreparationFact{State: "complete", Stage: "zero-variants"}}, {Fact: PreparationFact{State: "unavailable"}}}
			if badRequired {
				shore.Families[1].Fact = PreparationFact{State: "unavailable"}
			}
			prepared.Water = &PreparedWater{}
			prepared.Shore = shore
			manifest, err := i.newCapabilityManifest(seed, nil, prepared)
			if err != nil {
				t.Fatal(err)
			}
			doc := r8PolicyDoc(t, seed, prepared.Rules, manifest.CheckTerrain)
			before := doc.State()
			_, err = doc.Apply(editdoc.Meta{CommandID: "height", ExpectedRevision: 1}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{3, 3, 3, 3}, DeltaRaw: 384}}})
			if badRequired {
				if !errors.Is(err, editdoc.ErrUnsupported) || doc.State() != before {
					t.Fatal("真正需要的坏族未在作者提交前拒绝", err)
				}
			} else if err != nil {
				t.Fatal("未使用坏族阻断完整实际消费者", err)
			}
			if !badRequired {
				holder := &PolicyHolder{}
				if err = holder.Publish(manifest); err != nil {
					t.Fatal(err)
				}
				calls := 0
				guarded := r8PolicyDoc(t, seed, prepared.Rules, func(in editdoc.TerrainIntent) error {
					if len(in.Points) > 0 {
						calls++
					}
					return holder.Terrain(in)
				})
				before := guarded.State()
				err = holder.WithLegacyHeight(func() error {
					_, e := guarded.Apply(editdoc.Meta{CommandID: "raw-water", ExpectedRevision: 1}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{3, 3, 3, 3}, DeltaRaw: -1}}})
					return e
				})
				if !errors.Is(err, editdoc.ErrUnsupported) || guarded.State() != before {
					t.Fatal("raw入口绕过水/完整halo资格", err)
				}
				meta := editdoc.Meta{CommandID: "raw-noop", ExpectedRevision: 1}
				noop := editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{3, 3, 3, 3}, DeltaRaw: 0}}}
				if err = holder.WithLegacyHeight(func() error {
					result, e := guarded.Apply(meta, noop)
					if e == nil && !result.Noop {
						t.Fatal("raw Noop不应重资格或增版")
					}
					return e
				}); err != nil {
					t.Fatal(err)
				}
				if _, err = guarded.BeginBrush(editdoc.Meta{CommandID: "native-b", ExpectedRevision: 1}, editdoc.BrushBegin{StrokeID: "native", Tool: editdoc.BrushRaise, RulesID: prepared.Rules.ID, Size: 1, Shape: editdoc.BrushCircle}); err != nil {
					t.Fatal(err)
				}
				if _, err = guarded.StampBrush(editdoc.Meta{CommandID: "native-s", ExpectedRevision: 1}, editdoc.BrushStamp{StrokeID: "native", Sequence: 1, World: [2]float64{384, 384}}); err != nil {
					t.Fatal(err)
				}
				if _, err = guarded.EndBrush(editdoc.Meta{CommandID: "native-e", ExpectedRevision: guarded.State().Revision}, editdoc.BrushEnd{StrokeID: "native", LastSequence: 1}); err != nil {
					t.Fatal(err)
				}
				count, state := calls, guarded.State()
				if err = holder.WithLegacyHeight(func() error {
					result, e := guarded.Apply(meta, noop)
					if e == nil && (!result.Replayed || !result.Noop) {
						t.Fatal("旧CAS的memo重放未先处理")
					}
					return e
				}); err != nil || calls != count || guarded.State() != state {
					t.Fatal("raw守卫改变memo/CAS优先级或重资格", err)
				}
			}
		})
	}
}
