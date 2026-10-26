package sceneimport

import (
	"bytes"
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/special"
)

// 尺寸桩仅查独立容器目录，不读正文；共享旧夹具因此仍走真实size-before-read。
func (m *r6CliffMap) OriginalMemberSize(name string) (uint64, error) {
	key := normalizedResource(name)
	if e := m.bad[key]; e != nil {
		return 0, e
	}
	v, ok := m.files[key]
	if !ok {
		return 0, editdoc.ErrMemberNotFound
	}
	return uint64(len(v)), nil
}
func (m *r9ReadFailureMap) OriginalMemberSize(name string) (uint64, error) {
	v, ok := m.files[normalizedResource(name)]
	if !ok {
		return 0, editdoc.ErrMemberNotFound
	}
	return uint64(len(v)), nil
}
func (g *r6CliffGame) SizeSource(name string) (uint64, string, error) {
	if g.presenceError != nil {
		return 0, "client/patch.mpq", g.presenceError
	}
	v, ok := g.files[normalizedResource(name)]
	if !ok {
		return 0, "client/patch.mpq", ErrMissing
	}
	return uint64(len(v)), "client/patch.mpq", nil
}

var r15HotType = [4]byte{'S', 'C', '0', '1'}
var r15OtherType = [4]byte{'S', 'C', '0', '2'}

func r15ClassifiedCold(t *testing.T, change func(resourceMap, *Prepared)) (*Prepared, *importer, *cliffBuilder, resourceMap) {
	t.Helper()
	raw := []doo.SpecialDoodad{{TypeID: r9Type, Variation: 0xfedcba98, X: 8, Y: 8}, {TypeID: r9Type, Variation: 17, X: 8, Y: 8}, {TypeID: r9Type, Variation: 33, X: 16, Y: 16}}
	files, p := r9ColdFiles(t, raw)
	p.Terrain.CliffIDs = p.Terrain.CliffIDs[:1]
	r9RewriteAuthor(files, p)
	// SLK引号不采用Go转义；路径只含真实单反斜杠，numVar是原I值而非S数字。
	files[`doodads\doodads.slk`] = []byte(`ID;PWXL;N;E
C;X1;Y1;K"ID"
C;X2;K"file"
C;X3;K"numVar"
C;X4;K"pathTex"
C;X5;K"category"
C;X1;Y2;K"SP01"
C;X2;K"models\floor"
C;X3;K1
C;X4;K"p.blp"
C;X5;K"B"
C;X1;Y3;K"SC01"
C;X2;K"models\floor"
C;X3;K1
C;X4;K"p.blp"
C;X5;K"C"
C;X1;Y4;K"SC02"
C;X2;K"models\floor2"
C;X3;K1
C;X4;K"q.blp"
C;X5;K"C"
C;X1;Y5;K"NONE"
C;X2;K"unused"
C;X3;K1
C;X4;K"_"
C;X5;K"C"
`)
	files[`models\floor2.mdx`] = bytes.Clone(files[`models\floor.mdx`])
	files["q.tga"] = r5WaterTGA(12, 8, []byte{1, 2, 3, 0})
	if change != nil {
		change(files, p)
	}
	i, b, ground, table := r9ColdSetup(t, files, p)
	i.logicalCold = true
	game := i.game.(*r6CliffGame)
	game.files[`ui\worldeditdata.txt`] = []byte("[DoodadCategories]\nC=登记\n")
	if err := i.prepareNativePoints(p, b.budget); err != nil {
		t.Fatal(err)
	}
	if err := i.prepareSpecial(p, r9Seed(p), table, nil, b, nil); err != nil {
		t.Fatal(err)
	}
	if err := i.prepareR2Resources(p, r9Seed(p), ground, table, nil); err != nil {
		t.Fatal(err)
	}
	if err := i.prepareTerrainCold(p, ground, b, nil); err != nil {
		t.Fatal(err)
	}
	if !p.TopologyReady() {
		t.Fatal("真实固定池/原层根未完整准备", p.Cliffs.TopologyPreparation)
	}
	p.Special.freezeColdFacts(p.Cliffs)
	var err error
	p.Manifest, err = i.newCapabilityManifest(r9Seed(p), nil, capabilityPreparation{Rules: p.Rules, Cliffs: p.Cliffs, Blight: p.Blight, Special: p.Special, SpecialUniverse: p.SpecialUniverse, Native: p.Scene.NativePoints})
	if err != nil {
		t.Fatal(err)
	}
	p.Sources = i.sourceList()
	return p, i, b, files
}

func TestR15SceneImportSpecialClassifiedUniverseAndSources(t *testing.T) {
	p, _, _, _ := r15ClassifiedCold(t, nil)
	u := p.SpecialUniverse
	for _, field := range p.Special.Manifest.Fields {
		if field.Field == "numvar" && (field.ValueKind != "I" || field.Int32 != 1) {
			t.Fatal("夹具未保真实I1字段", field)
		}
		if field.Field == "file" && field.TypeID == r9Type && field.StringValue != `models\floor` {
			t.Fatal("夹具路径被重复转义", field)
		}
	}
	if u == nil || u.ResourceUniverseKey() == ([32]byte{}) || p.Special.Definition.ResourceUniverse() != u.Universe || p.Scene.NativePoints != p.Cliffs.State.NativePoints() || p.Special.Definition.Info().RuntimeCount != 2 {
		t.Fatal("唯一cold根/实际active非C失配")
	}
	total, choices, err := u.Choices(0, 256)
	if err != nil || total != 4 {
		t.Fatal(total, choices, err)
	}
	for _, v := range choices {
		if v.TypeID == r9Type && (v.AuthorEligible || v.ReasonCode != "legacy_cold_only") {
			t.Fatal("把hot类门反加冷尾或开放非C", v)
		}
		if v.TypeID == r15HotType && (!v.AuthorEligible || !v.ResourceReady || v.CategorySourceKey == (special.Key{}) || v.ClassCSourceKey == (special.Key{})) {
			t.Fatal(v)
		}
	}
	choices[0].Reason = "外部修改"
	_, again, _ := u.Choices(0, 256)
	if again[0].Reason == "外部修改" {
		t.Fatal("choices暴露别名")
	}
	if p.Special.Manifest.Raw[0].Record.DiskValue != 0xfedcba98 || p.Special.Manifest.Raw[2].State != special.NoRuntimeBounds {
		t.Fatal("原raw与inactive没有保源")
	}
	if p.Special.Definition.AuthorKey() == p.Special.Manifest.Identity.DOOTailSHA {
		t.Fatal("原非零+4/inactive被冒作canonical")
	}
	if _, _, err = u.Choices(0, 0); err == nil {
		t.Fatal("无界读")
	}
	// Map同名class不是可信全局目录；此处实际global C源不可被Map篡改。
	p2, _, _, _ := r15ClassifiedCold(t, func(f resourceMap, _ *Prepared) {
		f[`ui\worldeditdata.txt`] = append(f[`ui\worldeditdata.txt`], []byte("[DoodadCategories]\nC=地图伪造\n")...)
	})
	_, c2, _ := p2.SpecialUniverse.Choices(0, 256)
	for _, v := range c2 {
		if v.TypeID == r15HotType {
			for _, old := range again {
				if old.TypeID == v.TypeID && old.ClassCSourceKey != v.ClassCSourceKey {
					t.Fatal("class源被Map替换")
				}
			}
		}
	}
}

func TestR15SceneImportSpecialReadyFailuresAndPeakCredit(t *testing.T) {
	p, _, _, _ := r15ClassifiedCold(t, func(f resourceMap, _ *Prepared) { f[`models\floor2.mdx`] = []byte("坏但未消费的C模型") })
	_, choices, err := p.SpecialUniverse.Choices(0, 256)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range choices {
		if v.TypeID == r15OtherType && (v.ResourceReady || v.ReasonCode != "model_unavailable") {
			t.Fatal("unused坏选择变Ready", v)
		}
	}
	if p.Special.Definition.Info().RuntimeCount != 2 {
		t.Fatal("unused失败破坏旧active")
	}
	i, original, _ := r6CliffImporter(resourceMap{"x.tga": r5WaterTGA(4, 4, []byte{1, 2, 3, 255})})
	for _, limit := range []uint64{0, 20, 100} {
		b := newCliffBudget(limit)
		b.fixedInputs = true
		before := len(original.reads)
		body, held, e := i.cliffBudgetRead("x.tga", b)
		var cap *CliffBudgetError
		if !errors.As(e, &cap) || body != nil || held != 0 || len(original.reads) != before || b.remaining != limit {
			t.Fatal("尺寸预扣拒绝晚于Read", limit, e)
		}
	}
	t.Run("纹理与sidecar均在读取前拒绝", func(t *testing.T) {
		b, original, _ := r6CliffBuilder(t, resourceMap{"x.tga": r5WaterTGA(8, 8, []byte{1, 2, 3, 255}), "x_mip1.tga": r5WaterTGA(4, 4, []byte{1, 2, 3, 255})})
		b.budget = newCliffBudget(512)
		b.budget.fixedInputs = true
		start := len(original.reads)
		_, e := b.texture("x.blp", 14, false)
		var cap *CliffBudgetError
		if !errors.As(e, &cap) || len(original.reads) != start || len(i.textures) != 0 {
			t.Fatal("纹理输入未在读取前拒绝", e, original.reads)
		}
		b.budget = newCliffBudget(336)
		b.budget.fixedInputs = true
		raw := r5WaterTGA(8, 8, []byte{1, 2, 3, 255})
		start = len(original.reads)
		_, _, e = b.importer.cliffTextureLevels("x.tga", raw, b.budget, false)
		if !errors.As(e, &cap) || len(original.reads) != start {
			t.Fatal("mip读取没有前扣", e)
		}
	})
	t.Run("固定源漂移拒绝", func(t *testing.T) {
		b := newCliffBudget(1 << 20)
		i.record("x.tga", "map", []byte("不同旧正文"))
		if _, _, e := i.cliffBudgetRead("x.tga", &cliffBudget{limit: 1 << 20, remaining: 1 << 20, fixedInputs: true}); !errors.Is(e, errSpecialSourceIdentity) {
			t.Fatal(e)
		}
		_ = b
	})
}
