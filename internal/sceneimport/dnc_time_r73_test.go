package sceneimport

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

type r73SceneDomain struct {
	Ambient, Diffuse [3]float32
	DirectionalCount int
}
type r73SceneSample struct {
	Hour                 float32
	GlobalElapsedMS      uint32
	FrameMS              int32
	RawRendererDirection [3]float32
	Terrain, Unit        r73SceneDomain
}
type r73SceneOracle struct {
	SchemaVersion                                                     int
	Policy, Version, TerrainFile, UnitFile, TerrainSource, UnitSource string
	Scaled, Day                                                       float32
	Samples                                                           map[string]r73SceneSample
}

// 本主走真实MPQ／公开Prepare；运行帧和GPU由各自消费者另验。
func TestR73SceneImportDNCTime(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("TERRAIN_V3_R73_EXPECTED_PATH"))
	if err != nil {
		t.Fatal(err)
	}
	var oracle r73SceneOracle
	if err = json.Unmarshal(data, &oracle); err != nil {
		t.Fatal(err)
	}
	if oracle.SchemaVersion != 1 || oracle.Policy != "r73-native-dnc-time-independent-r0" || oracle.Version != "0.17.47" || oracle.Scaled != 2 || oracle.Day != 24 {
		t.Fatal("R73独立源表身份不同")
	}
	fixture := func(same, broken bool) (string, string, []byte) {
		mapFiles, gameFiles := r8FullColdFiles()
		terrain := oracle.TerrainFile
		if same {
			terrain = oracle.UnitFile
		}
		world := string(gameFiles[`ui\worldeditdata.txt`])
		world = strings.Replace(world, "[TerrainLights]\nL=dnc\n", "[TerrainLights]\nL="+strings.TrimSuffix(terrain, ".mdl")+"\n", 1)
		world = strings.Replace(world, "[UnitLights]\nL=dnc\n", "[UnitLights]\nL="+strings.TrimSuffix(oracle.UnitFile, ".mdl")+"\n", 1)
		gameFiles[`ui\worldeditdata.txt`] = []byte(world)
		gameFiles[`ui\miscdata.txt`] = []byte(strings.Replace(string(gameFiles[`ui\miscdata.txt`]), "ScaledAnimTime=60\nDayHours=24\n", "ScaledAnimTime=2\nDayHours=24\n", 1))
		gameFiles[oracle.TerrainFile], gameFiles[oracle.UnitFile] = []byte(oracle.TerrainSource), []byte(oracle.UnitSource)
		if broken {
			gameFiles[oracle.UnitFile] = []byte(`Version { FormatVersion 800, } Light "bad" {`)
		}
		gameDir := t.TempDir()
		mapPath := filepath.Join(t.TempDir(), "r73.w3x")
		r8Archive(t, filepath.Join(gameDir, "war3.mpq"), gameFiles)
		r8Archive(t, mapPath, mapFiles)
		return mapPath, gameDir, bytes.Clone(mapFiles["war3map.w3i"])
	}
	check := func(p *Prepared, expected r73SceneSample, same bool) {
		if p.DNC == nil || p.Scene.Environment.Revision != 1 || p.Scene.Environment.TimeOfDayHours != 12 {
			t.Fatal("公开Prepare没有真实双源冷初态")
		}
		if p.DNC.InitialStates[0] == p.DNC.InitialStates[1] {
			t.Fatal("两个HMODEL角色共享可写DNC state")
		}
		if same != (p.DNC.Sources[0].Definition == p.DNC.Sources[1].Definition) {
			t.Fatal("同源定义复用／异源区分不符")
		}
		for slot, source := range p.DNC.Sources {
			info, sample := source.Definition.Info(), p.DNC.InitialSnapshots[slot].Info()
			if info.Key != p.Scene.DNCBindings[slot].DefinitionKey || info.SourceSHA != p.Scene.DNCBindings[slot].SourceSHA || sample.Stamp.DocID != p.Scene.DocID || sample.EnvironmentRevision != 1 || sample.Time.GlobalElapsedMS != 0 || sample.Time.FrameMS != expected.FrameMS {
				t.Fatal("冷DNC来源／置钟／初始global未绑定", slot, sample)
			}
		}
		for slot, light := range [2]render.LightingState{p.Scene.Environment.Terrain, p.Scene.Environment.Unit} {
			want := expected.Terrain
			if slot == 1 || same {
				want = expected.Unit
			}
			if light.Ambient != want.Ambient || len(light.Directional) != want.DirectionalCount {
				t.Fatal("真实冷双槽环境不符", slot, light, want)
			}
			if len(light.Directional) != 0 && (light.Directional[0].Diffuse != want.Diffuse || light.Directional[0].Direction != expected.RawRendererDirection) {
				t.Fatal("原方向或Game颜色被替换", slot, light)
			}
		}
		count := 0
		if err := p.VisitModelColdAllocations(func(_ any, n uint64) error {
			if n == 0 {
				t.Fatal("DNC冷收据登记零字节分配")
			}
			count++
			return nil
		}); err != nil || count == 0 || p.ModelPreparationCost.RetainedBytes == 0 {
			t.Fatal("DNC冷分配未入既有receipt", count, err)
		}
	}
	mapPath, gameDir, original := fixture(false, false)
	doc, prepared, holder := r70SceneOpen(t, mapPath, gameDir)
	check(prepared, oracle.Samples["noonCold"], false)
	if err = holder.Publish(prepared.Manifest); err != nil {
		t.Fatal(err)
	}
	if err = doc.BindNativePoints(prepared.Scene.DocID, prepared.Scene.Revision, prepared.Scene.NativePoints); err != nil {
		t.Fatal(err)
	}
	if err = doc.BindPathingRules(prepared.PathingRules); err != nil {
		t.Fatal(err)
	}
	fresh, err := PrepareRecovery(context.Background(), doc, prepared)
	if err != nil || !SameResources(prepared, fresh) {
		t.Fatal("同Doc真实DNC恢复改变源", err)
	}
	for slot := range prepared.DNC.Sources {
		if prepared.DNC.Sources[slot].Definition != fresh.DNC.Sources[slot].Definition || prepared.DNC.InitialStates[slot] != fresh.DNC.InitialStates[slot] {
			t.Fatal("同源恢复重复冷编译或重生不可变seed")
		}
	}
	check(fresh, oracle.Samples["noonCold"], false)
	_, cold, _ := r70SceneOpen(t, mapPath, gameDir)
	if cold.Scene.DocID == prepared.Scene.DocID || !SameResources(prepared, cold) {
		t.Fatal("新Doc冷建误用旧Doc或丢源")
	}
	check(cold, oracle.Samples["noonCold"], false)
	body, err := doc.ReadOriginalMember("war3map.w3i")
	if err != nil || !bytes.Equal(body, original) {
		t.Fatal("DNC准备改变原作者W3I", err)
	}
	sharedMap, sharedGame, _ := fixture(true, false)
	_, shared, _ := r70SceneOpen(t, sharedMap, sharedGame)
	check(shared, oracle.Samples["noonCold"], true)
	badMap, badGame, _ := fixture(false, true)
	// 坏胜出源不得退回另一槽或静态灯；沿公开Prepare错误边界核验。
	rules, err := ReadOpenRules(context.Background(), badMap, badGame, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	random, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	badHolder := &PolicyHolder{}
	badDoc, err := editdoc.Open(badMap, editdoc.OpenOptions{WorkDir: t.TempDir(), BrushRules: &rules, Random: random, TerrainPolicy: badHolder.Terrain, PlacementPolicy: badHolder.Placement})
	if err != nil {
		t.Fatal(err)
	}
	defer badDoc.Close()
	if p, e := Prepare(context.Background(), badDoc, badGame, nil); e == nil || p != nil {
		t.Fatal("坏一槽DNC仍接纳整个准备", e)
	}
}
