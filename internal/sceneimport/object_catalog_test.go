package sceneimport

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"unsafe"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/slk"
)

func TestObjectCatalogDefinitions(t *testing.T) {
	id := func(name string) [4]byte { return [4]byte([]byte(name)) }
	doodads, err := slk.Parse(r2SLK([]string{"ID", "Name", "numVar", "tilesets"}, []string{"D001", "原名", "2", "N"}, []string{"d001", "小写", "1", "*"}, []string{"V001", "坏数量", "bad", "L"}))
	if err != nil {
		t.Fatal(err)
	}
	destructs, err := slk.Parse(r2SLK([]string{"ID", "Name", "numVar"}, []string{"B001", "树", "0"}))
	if err != nil {
		t.Fatal(err)
	}
	dmods := r3ColorMods(t, []obj.Entry{
		{OldID: id("D001"), Block: obj.OriginalBlock, Mods: []obj.Modification{{FieldID: id("dnam"), Type: obj.ValueString, String: "覆盖名"}, {FieldID: id("dvar"), Type: obj.ValueInt, Value: 3}}},
		{OldID: id("D001"), NewID: id("X001"), Block: obj.CustomBlock, Mods: []obj.Modification{{FieldID: id("dnam"), Type: obj.ValueString, String: "自定义"}, {FieldID: id("dvar"), Type: obj.ValueInt, Value: 2}}},
		{OldID: id("X001"), NewID: id("Y001"), Block: obj.CustomBlock},
	}, true)
	bmods := r3ColorMods(t, []obj.Entry{{OldID: id("B001"), NewID: id("C001"), Block: obj.CustomBlock, Mods: []obj.Modification{{FieldID: id("bnam"), Type: obj.ValueString, String: "自定树"}, {FieldID: id("bvar"), Type: obj.ValueInt, Value: 4}}}}, false)
	want := []ObjectCatalogEntry{
		{id("B001"), "树", "destructible", 1}, {id("C001"), "自定树", "destructible", 4},
		{id("D001"), "覆盖名", "doodad", 3}, {id("V001"), "坏数量", "doodad", 0},
		{id("X001"), "自定义", "doodad", 2}, {id("Y001"), "自定义", "doodad", 2}, {id("d001"), "小写", "doodad", 1},
	}
	if got := buildObjectCatalog(doodads, destructs, dmods, bmods); !reflect.DeepEqual(got, want) {
		t.Fatal("目录丢失大小写ID、物编继承、跨tileset或变体数量", got)
	}
}

func TestProfilePrepareResources(t *testing.T) {
	ctx := context.Background()
	files, gameFiles := r8FullColdFiles()
	for name, body := range r79bSceneFiles() {
		files[name] = body
	}
	files[`doodads\doodads.slk`] = r2SLK([]string{"ID", "Name", "file", "numVar", "pathTex", "shadow"})
	files[`units\destructabledata.slk`] = r2SLK([]string{"ID", "Name", "file", "numVar", "pathTex", "pathTexDeath", "shadow", "walkable"},
		[]string{"NEW1", "未用对象", "R79b/Parent", "2", "alive.tga", "dead.tga", "prepare-shadow", "0"},
		[]string{"BAD2", "坏footprint", "R79b/Parent", "1", "missing.tga", "_", "_", "0"},
		[]string{"BAD!", "坏模型", "models/bad", "1", "_", "_", "_", "0"})
	files[`models\bad.mdx`] = []byte("MDLX坏模型")
	files["alive.tga"] = r2TGA(4, 4, bytes.Repeat([]byte{0, 0, 255, 255}, 16))
	files["dead.tga"] = r2TGA(4, 4, bytes.Repeat([]byte{255, 0, 0, 255}, 16))
	files[`replaceabletextures\shadows\prepare-shadow.tga`] = r2TGA(2, 2, bytes.Repeat([]byte{0, 0, 0, 255}, 4))
	mapPath, gameDir := filepath.Join(t.TempDir(), "profiles.w3x"), t.TempDir()
	r8Archive(t, mapPath, files)
	r8Archive(t, filepath.Join(gameDir, "war3.mpq"), gameFiles)
	rules, err := ReadOpenRules(ctx, mapPath, gameDir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	random, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	holder := &PolicyHolder{}
	doc, err := editdoc.Open(mapPath, editdoc.OpenOptions{WorkDir: t.TempDir(), BrushRules: &rules, Random: random, TerrainPolicy: holder.Terrain, PlacementPolicy: holder.Placement})
	if err != nil {
		t.Fatal(err)
	}
	defer doc.Close()
	previous, err := Prepare(ctx, doc, gameDir, nil)
	if err != nil {
		t.Fatal("完整冷前置未到目录断言", err)
	}
	if err = holder.Publish(previous.Manifest); err != nil {
		t.Fatal(err)
	}
	if len(previous.ObjectCatalog) != 3 || len(previous.Profiles) != 0 || len(previous.Scene.Models) != 0 {
		t.Fatal("目录建立预载了未摆放模型或漏类型", previous.ObjectCatalog)
	}
	// 沿宿主冷接纳顺序绑定真实运行根，再捕获作者基线；纯Prepare输出尚未进入Document。
	if err = doc.BindNativePoints(previous.Scene.DocID, previous.Scene.Revision, previous.Scene.NativePoints); err != nil {
		t.Fatal("绑定同版Native运行根", err)
	}
	if err = doc.BindPathingRules(previous.PathingRules); err != nil {
		t.Fatal("绑定同版寻路规则", err)
	}
	if previous.TopologyReady() {
		if previous.Water != nil || previous.Scene.Water != nil || previous.Scene.WaterResources != nil {
			t.Fatal("源内干图夹具意外产生普通水根")
		}
		topology := previous.Cliffs.Topology
		var materials *editdoc.MaterialUniverse
		if previous.Ramp != nil {
			materials = previous.Ramp.Universe
		}
		binding := editdoc.TerrainRuntimeBinding{DocID: previous.Scene.DocID, Revision: previous.Scene.Revision, Catalog: topology.Catalog, Surface: previous.Cliffs.State, Materials: materials, ScheduleEnabled: previous.RampReady(), Blight: previous.Scene.Blight.State, CliffRules: editdoc.CliffBrushRules{CatalogKey: topology.Catalog.Info().Key, Height: topology.Height, SourceKey: [32]byte(topology.SourceKey)}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20, MaxWorkSteps: 16777216, MaxTraceBytes: 32 << 20}}
		if err = doc.BindTerrainRuntime(binding); err != nil {
			t.Fatal("绑定同版地形运行根", err)
		}
		if previous.SpecialUniverse != nil && previous.SpecialUniverse.Universe != nil {
			if err = doc.BindSpecialUniverse(previous.Scene.DocID, previous.Scene.Revision, previous.SpecialUniverse.Universe, previous.SpecialUniverse); err != nil {
				t.Fatal("绑定同版特殊对象资源", err)
			}
		}
		runtime, err := doc.TerrainRuntime(previous.Scene.DocID, previous.Scene.Revision)
		if err != nil {
			t.Fatal("读取已接纳地形运行根", err)
		}
		previous.Cliffs.State, previous.Scene.Cliffs.State = runtime.Surface, runtime.Surface
		previous.Blight.State, previous.Scene.Blight.State = runtime.Blight, runtime.Blight
	}
	before, state := *previous, doc.State()
	credit := &r16Credit{}
	id := [4]byte{'N', 'E', 'W', '1'}
	next, err := PrepareProfile(ctx, doc, previous, id, 1, credit)
	if err != nil || next == nil {
		t.Fatal("合法目标未进入按需资源闭环", err)
	}
	profile, ready := next.FindProfile(id, 1)
	if !ready || !profile.Editable || !profile.PathingPrepared || !profile.ShadowPrepared || profile.ShadowMask == (render.AssetKey{}) || next.Scene.Revision != state.Revision || doc.State() != state || !reflect.DeepEqual(*previous, before) {
		t.Fatal("目标资格、作者状态或旧准备体被破坏", profile)
	}
	if next.Cliffs != previous.Cliffs || next.Water != previous.Water || next.Shore != previous.Shore || next.Blight != previous.Blight || next.Scene.NativePoints != previous.Scene.NativePoints || unsafe.SliceData(next.Terrain.Points) != unsafe.SliceData(previous.Terrain.Points) || unsafe.SliceData(next.Manifest.allowed) != unsafe.SliceData(previous.Manifest.allowed) {
		t.Fatal("目标准备重建了原地形或准入根")
	}
	if len(next.PathingRules.Placements) != 1 || next.PathingRules.Placements[0].Alive == nil || next.PathingRules.Placements[0].Dead == nil || len(next.Scene.ShadowMasks) != 1 || len(next.Scene.Models) != 3 {
		t.Fatal("模型子孙、活死footprint或固定影子未闭合")
	}
	assets := map[modelIdentity]render.ModelAsset{}
	for _, asset := range next.Scene.Models {
		assets[modelIdentity{asset.Key, asset.SourceKey}] = asset
	}
	parent := assets[modelIdentity{profile.Asset, profile.ModelSourceKey}]
	if len(parent.EventResources) != 1 || parent.EventResources[0].Kind != mdx.EventSpawn {
		t.Fatal("目标父SPN资源未绑定")
	}
	child := assets[modelIdentity{parent.EventResources[0].Asset, parent.EventResources[0].SourceKey}]
	if len(child.EventResources) != 2 || child.EventResources[1].Kind != mdx.EventSpawn {
		t.Fatal("直接子资源未闭合")
	}
	grand := assets[modelIdentity{child.EventResources[1].Asset, child.EventResources[1].SourceKey}]
	if len(grand.EventResources) != 1 || grand.EventResources[0].Kind != mdx.EventUberSplat {
		t.Fatal("末孙UBR资源未闭合")
	}
	sources := map[string]ResourceSource{}
	for _, source := range next.Sources {
		sources[source.Path] = source
	}
	for _, old := range previous.Sources {
		if sources[old.Path] != old {
			t.Fatal("按需准备改变原来源", old.Path)
		}
	}
	for _, name := range []string{`r79b\parent.mdl`, `r79b\kid.mdl`, `r79b\grand.mdl`, "alive.tga", "dead.tga", `replaceabletextures\shadows\prepare-shadow.tga`} {
		if sources[name].SHA256 == "" {
			t.Fatal("目标直接依赖未合并实际来源", name)
		}
	}
	// model_budget.go的收据最后一叶是其自身数组；新信用不重复扣旧共享叶，新收据也不回链旧数组。
	var shared uint64
	for _, allocation := range previous.modelColdAllocations {
		if allocation.identity != unsafe.SliceData(previous.modelColdAllocations) {
			shared += allocation.bytes
		}
	}
	if len(credit.events) == 0 || credit.events[len(credit.events)-1].RetainedBytes != next.ModelPreparationCost.RetainedBytes-shared {
		t.Fatal("新信用重复计入旧常驻资源")
	}
	if err = next.VisitModelColdAllocations(func(identity any, _ uint64) error {
		if identity == unsafe.SliceData(previous.modelColdAllocations) {
			return errors.New("新收据保留了旧收据数组")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	intent := editdoc.PlacementIntent{AfterPresent: true, After: editdoc.Placement{TypeID: id, Variation: 1, Life: 100}}
	if holder.Placement(intent) == nil || holder.ReplaceProfiles(previous.Manifest, next.Manifest) != nil || holder.Placement(intent) != nil || holder.ReplaceProfiles(previous.Manifest, next.Manifest) == nil {
		t.Fatal("对象清单没有以当前身份交换或重复CAS被接纳")
	}
	other := *next.Manifest
	other.docID = "other-doc"
	if holder.ReplaceProfiles(next.Manifest, &other) == nil {
		t.Fatal("跨Doc对象能力清单被接纳")
	}
	if same, err := PrepareProfile(ctx, doc, next, id, 1); err != nil || same != next {
		t.Fatal("已有profile没有返回原体", err)
	}
	for _, request := range []struct {
		id        [4]byte
		variation int32
	}{{id, -1}, {id, 2}, {[4]byte{'?', '?', '?', '?'}, 0}, {[4]byte{'B', 'A', 'D', '!'}, 0}, {[4]byte{'B', 'A', 'D', '2'}, 0}} {
		if candidate, err := PrepareProfile(ctx, doc, next, request.id, request.variation); err == nil || candidate != nil || len(next.Profiles) != 1 || doc.State() != state {
			t.Fatal("坏类型、变体或资源发布了半套候选", request, err)
		}
	}
	if candidate, err := PrepareProfile(ctx, doc, previous, id, 1, &r16Credit{limit: 1}); err == nil || candidate != nil || !reflect.DeepEqual(*previous, before) {
		t.Fatal("信用拒绝改变旧目录", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if candidate, err := PrepareProfile(canceled, doc, previous, id, 1); !errors.Is(err, context.Canceled) || candidate != nil {
		t.Fatal("取消仍发布按需对象", err)
	}
	recovered, err := PrepareRecovery(ctx, doc, next)
	if err != nil {
		t.Fatal("未摆放的暖profile冷恢复失败", err)
	}
	if profile, ready := recovered.FindProfile(id, 1); !ready || !profile.Editable || len(recovered.Scene.Models) != 3 {
		t.Fatal("冷恢复丢失未摆放暖profile或其直接资源", profile)
	}
	if recovered.Manifest != next.Manifest || !SameResources(next, recovered) {
		t.Fatal("同Doc恢复改变作者清单身份或原资源资料")
	}
	// 恢复后继续准备同类型另一变体，CAS旧值必须仍是holder当前author清单。
	continued, err := PrepareProfile(ctx, doc, recovered, id, 0)
	if err != nil {
		t.Fatal("恢复后不能继续准备新变体", err)
	}
	intent.After.Variation = 0
	if holder.Placement(intent) == nil || holder.ReplaceProfiles(recovered.Manifest, continued.Manifest) != nil || holder.Placement(intent) != nil || len(recovered.Profiles) != 1 || len(continued.Profiles) != 2 || doc.State() != state {
		t.Fatal("恢复后新profile不能沿当前清单CAS接续，或改变了旧体／作者")
	}
}
