package sceneimport

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/special"
)

type r9ReadFailureMap struct {
	files resourceMap
	bad   string
	cause error
}

func (m *r9ReadFailureMap) HasOriginalMember(name string) (bool, error) {
	_, ok := m.files[normalizedResource(name)]
	return ok, nil
}
func (m *r9ReadFailureMap) ReadOriginalMember(name string) ([]byte, error) {
	if normalizedResource(name) == m.bad {
		return nil, m.cause
	}
	return m.files.ReadOriginalMember(name)
}

func TestR9SpecialFootprintSelectionAndFailureContext(t *testing.T) {
	for _, tc := range []struct {
		name    string
		tga     []byte
		badRead bool
	}{
		{"missing", nil, false}, {"bad-decode", []byte("无效TGA"), false}, {"bad-read", []byte("占位存在"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i, table := r9FieldImporter(t, `"m"`, "1", `"p.blp"`)
			files := resourceMap{"p.blp": fixtureMips()}
			if tc.tga != nil {
				files["p.tga"] = tc.tga
			}
			marker := errors.New("归档读失败")
			i.doc = &r9ReadFailureMap{files: files, bad: map[bool]string{true: "p.tga"}[tc.badRead], cause: marker}
			field, err := i.specialField(table, nil, r9Type, "pathTex", newCliffBudget(1<<20))
			if err != nil {
				t.Fatal(err)
			}
			fp, source, _, err := i.specialImage(0, r9Type, field, newCliffBudget(1<<20))
			if err != nil || fp.Kind != special.PathTexImage || source.Selected != `p.blp` || source.Resource.Source != "map" || len(source.Attempts) != 2 || source.Attempts[1].Stage != "selected" {
				t.Fatal("构造分阶段未选下一suffix", source, err)
			}
			want := map[string]string{"missing": "missing", "bad-decode": "bad-decode", "bad-read": "bad-read"}[tc.name]
			if source.Attempts[0].Stage != want {
				t.Fatal("坏读/解码/缺失被合并", source.Attempts)
			}
		})
	}
	for _, shape := range [][3]int{{8, 8, 0}, {6, 10, 120}, {3, 3, 17}} {
		i, table := r9FieldImporter(t, `"m"`, "1", `"p.blp"`)
		i.doc = &r6CliffMap{files: resourceMap{"p.tga": r5WaterTGA(shape[0], shape[1], []byte{1, 2, 3, byte(shape[2])})}}
		field, err := i.specialField(table, nil, r9Type, "pathTex", newCliffBudget(1<<20))
		if err != nil {
			t.Fatal(err)
		}
		fp, src, _, err := i.specialImage(0, r9Type, field, newCliffBudget(1<<20))
		if err != nil || fp.Width != uint32(shape[0]) || fp.Height != uint32(shape[1]) || fp.RGBA[3] != byte(shape[2]) || src.Width != fp.Width {
			t.Fatal("alpha0/未知alpha/小图/非4倍被None或R2门替代", fp, err)
		}
	}
	i, table := r9FieldImporter(t, `"m"`, "1", `"p.blp"`)
	field, err := i.specialField(table, nil, r9Type, "pathTex", newCliffBudget(1<<20))
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, err = i.specialImage(2, r9Type, field, newCliffBudget(1<<20))
	var typed *SpecialResourceError
	if !errors.As(err, &typed) || typed.Stage != "image-unavailable" || typed.RawOrdinal != 2 || !errors.Is(err, ErrMissing) || len(typed.Attempts) != 2 {
		t.Fatal("所有失败误造None或丢上下文", err)
	}
	marker := errors.New("选中map坏读")
	i.doc = &r9ReadFailureMap{files: resourceMap{"p.tga": []byte("存在")}, bad: "p.tga", cause: marker}
	_, _, _, err = i.specialImage(2, r9Type, field, newCliffBudget(1<<20))
	if !errors.Is(err, marker) || !errors.As(err, &typed) || typed.Attempts[0].Source.Source != "map" {
		t.Fatal("全失败丢原坏读因果链", err)
	}
	_, original, game := r6CliffImporter(nil)
	i.doc = original
	i.game = game
	game.presenceError = errors.New("真实存在查询失败")
	_, _, _, err = i.specialImage(0, r9Type, field, newCliffBudget(1<<20))
	if !errors.Is(err, errSpecialSourceIdentity) {
		t.Fatal("坏存在查询降格缺失", err)
	}
}

func TestR9SpecialModelSourceAndReplacementClosure(t *testing.T) {
	files, p := r9ColdFiles(t, r9DefaultRaw())
	r9CompleteCold(t, files, p, nil)
	facts := p.Special.ColdFacts()
	// a1aa741起缺行未引用崖型BAD!沿CLIF模型，按表头序两项。
	if len(facts.Models) != 2 || facts.Models[1].TypeIndex != 1 || facts.Models[0].GEOS != 1 || facts.Models[0].Layers != 2 || len(facts.Models[0].TextureSources) != 2 {
		t.Fatal("专用请求未走完整原模型层", facts)
	}
	for n, flags := range []uint32{17, 14} {
		got := facts.Models[0].TextureSources[n]
		if got.NativeSamplerFlags != flags || got.Resource.SHA256 == "" || got.Resource.Source.Value != "map" {
			t.Fatal("ID11与普通纹理源或完整flags错误", n, got)
		}
	}
	if !strings.HasSuffix(facts.Models[0].TextureSources[0].Selected.Value, `123.tga`) || facts.Models[0].TextureSources[1].Selected.Value != "b.tga" {
		t.Fatal("替换域误用了special ordinal或普通材质fallback", facts.Models[0])
	}
	for _, bad := range []bool{false, true} {
		fs, q := r9ColdFiles(t, r9DefaultRaw())
		if bad {
			fs[`models\floor.mdx`] = []byte("坏MDX")
		} else {
			delete(fs, `models\floor.mdx`)
		}
		i, b, ground, table := r9ColdSetup(t, fs, q)
		if err := i.prepareSpecial(q, r9Seed(q), table, nil, b, nil); err != nil {
			t.Fatal(err)
		}
		if err := i.prepareR2Resources(q, r9Seed(q), ground, table, nil); err != nil {
			t.Fatal(err)
		}
		err := i.prepareCliffs(q, ground, b, nil)
		var cold *CliffColdError
		if !errors.As(err, &cold) || q.Cliffs != nil || q.Scene.Cliffs != nil {
			t.Fatal("实际active坏模型冒None或半发布", err)
		}
	}
	fs, q := r9ColdFiles(t, r9DefaultRaw())
	fs[`doodads\doodads.slk`] = bytes.Replace(fs[`doodads\doodads.slk`], []byte(`"models\floor"`), []byte(`""`), 1)
	i, b, ground, table := r9ColdSetup(t, fs, q)
	if err := i.prepareSpecial(q, r9Seed(q), table, nil, b, nil); err != nil {
		t.Fatal("有效空file应到真正模型阶段", err)
	}
	if q.Special.Manifest.ModelRules[0].File != "" {
		t.Fatal("空file被改None")
	}
	if err := i.prepareR2Resources(q, r9Seed(q), ground, table, nil); err != nil {
		t.Fatal(err)
	}
	if err := i.prepareCliffs(q, ground, b, nil); err == nil {
		t.Fatal("缺.mdl未在真实模型阶段报错")
	}
}

func TestR9SpecialResourceBudgetPrecedesDecodeAndPublication(t *testing.T) {
	i, table := r9FieldImporter(t, `"m"`, "1", `"p.blp"`)
	i.doc = &r6CliffMap{files: resourceMap{"p.tga": r5WaterTGA(8, 8, []byte{1, 2, 3, 0})}}
	field, err := i.specialField(table, nil, r9Type, "pathTex", newCliffBudget(1<<20))
	if err != nil {
		t.Fatal(err)
	}
	for _, limit := range []uint64{0, 600, 1024} {
		b := newCliffBudget(limit)
		started := false
		b.started = func(string) { started = true }
		_, _, _, err := i.specialImage(0, r9Type, field, b)
		var capacity *CliffBudgetError
		if !errors.As(err, &capacity) || started || len(i.textures) != 0 {
			t.Fatal("预算拒绝晚于解码/登记", limit, started, err)
		}
	}
	files, p := r9ColdFiles(t, r9DefaultRaw())
	i, b, _, table := r9ColdSetup(t, files, p)
	b.budget.remaining = 100
	if err = i.prepareSpecial(p, r9Seed(p), table, nil, b, nil); err == nil || p.Special != nil || p.Scene.Cliffs != nil {
		t.Fatal("目录不足仍发布Prepared", err)
	}
	files, p = r9ColdFiles(t, []doo.SpecialDoodad{{TypeID: r9Type, X: 8, Y: 8}, {TypeID: r9Type, X: 9, Y: 9}})
	i, b, _, table = r9ColdSetup(t, files, p)
	decodes := 0
	b.budget.started = func(s string) {
		if s == "special-image-decode" {
			decodes++
		}
	}
	if err = i.prepareSpecial(p, r9Seed(p), table, nil, b, nil); err != nil {
		t.Fatal(err)
	}
	if decodes != 1 || p.Special.Manifest.DefinitionBytes == 0 || p.Special.Manifest.DirectoryBytes == 0 || p.Special.Definition.Info().Cost.ImagePixels != 64 {
		t.Fatal("共享图像重复解码/预算遗漏", decodes, p.Special.Manifest)
	}
	if b.budget.limit-b.budget.remaining < p.Special.Manifest.DefinitionBytes+p.Special.Manifest.DirectoryBytes {
		t.Fatal("最终目录遗漏special唯一体")
	}
}
