package sceneimport

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/w3i"
	"terrainstudiokaijuv3/internal/war3/water"
)

type PreparationFact struct {
	State, Stage, Reason string
}

type ShoreModelSource struct {
	Family, Variation   uint32
	Requested, Selected string
	Asset               render.AssetKey
	Source              render.LogicalSourceKey
}

type PreparedShore struct {
	Key                       render.AssetKey
	Rules                     water.ShoreRules
	GatesKnown                bool
	Ground                    *water.GroundDefinition
	RequestedRow, OriginalRow string
	MinimapRGBA               [4]byte
	ShoreInFog, Impassable    bool
	Families                  [3][]render.ModelAsset
	FamilyFacts               [3]PreparationFact
	Fields                    []WaterFieldSource
	Models                    []ShoreModelSource
	Failure                   PreparationFact
}

// 预冷候选只分享不可变已完成资源；失败不把半份未来资源装进当前场景。
func (i *importer) resourceFork() (*importer, error) {
	bank := i.modelBank()
	before := bank.cost
	free, err := i.forkModelCredit()
	if err != nil {
		return nil, err
	}
	n := *i
	n.modelForkCost, n.modelForkFree = before, free
	n.modelForkBilled = make(map[any]uint64, len(bank.billed))
	for key, value := range bank.billed {
		n.modelForkBilled[key] = value
	}
	n.modelForkDirectories = make(map[modelIdentity]*modelColdDirectory, len(bank.directories))
	for key, value := range bank.directories {
		n.modelForkDirectories[key] = value
	}
	n.textures = make(map[render.AssetKey]render.TextureAsset, len(i.textures))
	for k, v := range i.textures {
		n.textures[k] = v
	}
	n.models = make(map[modelIdentity]render.ModelAsset, len(i.models))
	for k, v := range i.models {
		n.models[k] = v
	}
	n.modelOrder = append([]modelIdentity(nil), i.modelOrder...)
	n.modelCache = make(map[string]render.ModelAsset, len(i.modelCache))
	for k, v := range i.modelCache {
		n.modelCache[k] = v
	}
	n.textureCache = make(map[string]render.AssetKey, len(i.textureCache))
	for k, v := range i.textureCache {
		n.textureCache[k] = v
	}
	n.sources = make(map[string]ResourceSource, len(i.sources))
	for k, v := range i.sources {
		n.sources[k] = v
	}
	n.modelConsumer = make(map[string]string, len(i.modelConsumer))
	for k, v := range i.modelConsumer {
		n.modelConsumer[k] = v
	}
	return &n, nil
}

func (i *importer) acceptResourceFork(n *importer) {
	if n.modelForkFree != nil {
		n.modelForkFree()
		n.modelForkFree = nil
	}
	n.modelForkBilled, n.modelForkDirectories = nil, nil
	i.textures, i.models, i.modelOrder = n.textures, n.models, n.modelOrder
	i.modelCache, i.textureCache, i.sources, i.modelConsumer = n.modelCache, n.textureCache, n.sources, n.modelConsumer
}

// 未接纳的候选连同实际信用一起退回，绝不向原池泄漏半份资源。
func (i *importer) discardResourceFork() {
	if i.modelForkFree == nil {
		return
	}
	i.modelForkFree = nil
	i.modelBank().restore(i.modelForkCost)
	i.modelBank().billed = i.modelForkBilled
	i.modelBank().directories = i.modelForkDirectories
	i.modelForkBilled, i.modelForkDirectories = nil, nil
}

func (i *importer) prepareWaterAndShore(p *Prepared, progress func(string)) error {
	created, createdErr := preparedWaterCreated(p)
	if p.waterWarmCreated != nil {
		created, createdErr = *p.waterWarmCreated, nil
	}
	n, forkErr := i.resourceFork()
	if forkErr != nil {
		return forkErr
	}
	defer n.discardResourceFork()
	private := *p
	private.Water, private.Scene.Water = nil, nil
	if err := n.prepareWaterBudgetMode(&private, progress, waterColdBudget, true); err != nil {
		p.WaterPreparation = PreparationFact{State: "unavailable", Stage: "water-resource", Reason: err.Error()}
		if created {
			return err
		}
		return nil
	}
	i.acceptResourceFork(n)
	p.Water = private.Water
	binding, err := render.NewTerrainWaterBinding(p.Water.Source)
	if err != nil {
		return err
	}
	p.Scene.WaterResources = binding
	if createdErr != nil {
		p.Scene.WaterResources = nil
		p.WaterPreparation = PreparationFact{State: "unavailable", Stage: "water-native-created", Reason: createdErr.Error()}
		p.Shore = i.prepareShore(p)
		return nil
	}
	if created {
		p.Scene.Water = private.Scene.Water
	}
	p.WaterPreparation = PreparationFact{State: "complete", Stage: "resource-precooled"}
	p.Shore = i.prepareShore(p)
	return nil
}

func (i *importer) prepareShore(p *Prepared) *PreparedShore {
	s := &PreparedShore{RequestedRow: string([]byte{p.Terrain.MainTileset}) + "Sha", Rules: water.ShoreRules{Enabled: true, CliffShore: true, TypeCreated: p.Scene.Water != nil, CenterX: p.Scene.Terrain.Center[0], CenterY: p.Scene.Terrain.Center[1]}}
	fail := func(stage string, err error) *PreparedShore {
		s.Failure = PreparationFact{State: "unavailable", Stage: stage, Reason: err.Error()}
		s.Key = shoreCatalogKey(s)
		return s
	}
	raw, err := i.doc.ReadOriginalMember("war3map.w3i")
	if err != nil {
		return fail("w3i", err)
	}
	env, err := w3i.ParseEnvironment(raw)
	if err != nil {
		return fail("w3i", err)
	}
	s.Rules.CliffShore = env.Flags&w3i.ShowWavesOnCliffShores != 0
	s.Rules.RollingShore = env.Flags&w3i.ShowWavesOnRollingShores != 0
	s.GatesKnown = true
	if p.Water == nil || len(p.Water.Source.Definitions) != 1 {
		return fail("water-source", errors.New("完整普通水首定义未准备"))
	}
	ground, err := water.CompileGround(p.Water.Source.GroundRules)
	if err != nil {
		return fail("ground", err)
	}
	s.Ground = ground
	table, err := i.table(`TerrainArt\Water.slk`)
	if err != nil {
		return fail("water-table", err)
	}
	row := table.Row(s.RequestedRow)
	if row == nil {
		return fail("original-sha", fmt.Errorf("原Sha重查%s缺失，未借LSha填三全局", s.RequestedRow))
	}
	s.OriginalRow = s.RequestedRow
	r := waterRowReader{table: table, row: row, id: s.OriginalRow, source: i.source(`TerrainArt\Water.slk`), fields: &s.Fields}
	for c, key := range []string{"mmRed", "mmGreen", "mmBlue", "mmAlpha"} {
		v, e := r.integer(key)
		if e != nil {
			return fail("water-field", e)
		}
		if v < 0 || v > 255 {
			return fail("water-field", r.invalid("小地图色通道必须在0..255"))
		}
		s.MinimapRGBA[c] = byte(v)
	}
	fog, err := r.integer("shoreInFog")
	if err != nil {
		return fail("water-field", err)
	}
	s.ShoreInFog = fog != 0
	impassable, err := r.integer("impassable")
	if err != nil {
		return fail("water-field", err)
	}
	s.Impassable = impassable != 0
	misc, origins, err := i.waterMisc()
	if err != nil {
		return fail("misc", err)
	}
	manifest := WaterManifest{}
	depth, err := i.waterINIValue(misc, origins, "Water", "WavesDepth", &manifest)
	s.Fields = append(s.Fields, manifest.Fields...)
	if err != nil {
		return fail("waves-depth", err)
	}
	s.Rules = water.ShoreRules{Enabled: true, CliffShore: env.Flags&w3i.ShowWavesOnCliffShores != 0, RollingShore: env.Flags&w3i.ShowWavesOnRollingShores != 0, TypeCreated: p.Scene.Water != nil, TypeHeight: p.Water.Source.Definitions[0].HeightOffset, WavesDepth: depth, CenterX: p.Scene.Terrain.Center[0], CenterY: p.Scene.Terrain.Center[1]}
	for family, stemField := range []string{"shoreSFile", "shoreOCFile", "shoreICFile"} {
		countField := []string{"shoreSVar", "shoreOCVar", "shoreICVar"}[family]
		count, e := r.integer(countField)
		if e != nil {
			s.FamilyFacts[family] = PreparationFact{State: "unavailable", Stage: "variant-count", Reason: e.Error()}
			continue
		}
		if count < 0 || count > 2 {
			s.FamilyFacts[family] = PreparationFact{State: "unavailable", Stage: "variant-capacity", Reason: fmt.Sprintf("原固定族容量为2，声明%d未截断/未clamp", count)}
			continue
		}
		// 原508180在零变体时早退；未消费的目录和stem不能影响此合法族。
		if count == 0 {
			s.FamilyFacts[family] = PreparationFact{State: "complete", Stage: "zero-variants"}
			continue
		}
		dir, e := r.cell("shoreDir", true)
		if e != nil {
			s.FamilyFacts[family] = PreparationFact{State: "unavailable", Stage: "shore-directory", Reason: e.Error()}
			continue
		}
		stem, e := r.cell(stemField, true)
		if e != nil {
			s.FamilyFacts[family] = PreparationFact{State: "unavailable", Stage: "model-stem", Reason: e.Error()}
			continue
		}
		if count > 0 && (strings.TrimSpace(dir) == "" || strings.TrimSpace(stem) == "") {
			s.FamilyFacts[family] = PreparationFact{State: "unavailable", Stage: "model-stem", Reason: "有声明变体但shoreDir/stem为空"}
			continue
		}
		candidate, forkErr := i.resourceFork()
		if forkErr != nil {
			s.FamilyFacts[family] = PreparationFact{State: "unavailable", Stage: "model-quote", Reason: forkErr.Error()}
			continue
		}
		var models []render.ModelAsset
		var sources []ShoreModelSource
		for variation := int32(0); variation < count; variation++ {
			request := fmt.Sprintf(`%s\%s\%s%1d.mdl`, dir, stem, stem, variation)
			profile := Profile{Path: request}
			model, loadErr := candidate.modelRequest(&profile, true)
			if loadErr != nil {
				e = loadErr
				break
			}
			if len(model.Unsupported) > 0 {
				e = fmt.Errorf("岸浪模型%s含未完成实际消费者", request)
				break
			}
			candidate.registerModel(model)
			models = append(models, model)
			sources = append(sources, ShoreModelSource{Family: uint32(family), Variation: uint32(variation), Requested: request, Selected: profile.Path, Asset: model.Key, Source: model.SourceKey})
		}
		if e != nil {
			candidate.discardResourceFork()
			s.FamilyFacts[family] = PreparationFact{State: "unavailable", Stage: "model-resource", Reason: e.Error()}
			continue
		}
		i.acceptResourceFork(candidate)
		s.Families[family], s.Models = models, append(s.Models, sources...)
		s.FamilyFacts[family] = PreparationFact{State: "complete", Stage: "all-variants"}
	}
	s.Key = shoreCatalogKey(s)
	return s
}

func (s *PreparedShore) Complete() bool {
	if !s.BaseReady() {
		return false
	}
	if !s.Rules.Enabled || !s.Rules.CliffShore && !s.Rules.RollingShore {
		return true
	}
	for _, f := range s.FamilyFacts {
		if f.State != "complete" {
			return false
		}
	}
	return true
}

func (s *PreparedShore) BaseReady() bool {
	return s != nil && s.Ground != nil && s.Key != (render.AssetKey{}) && s.Failure.State != "unavailable"
}

func (s *PreparedShore) RuntimeReady() bool {
	return s != nil && (s.GatesKnown && (!s.Rules.Enabled || !s.Rules.CliffShore && !s.Rules.RollingShore) || s.BaseReady())
}
func shoreCatalogKey(s *PreparedShore) render.AssetKey {
	rules := s.Rules
	rules.TypeCreated = false
	encoded, _ := json.Marshal(struct {
		Requested, Row string
		Rules          water.ShoreRules
		GatesKnown     bool
		Fields         []WaterFieldSource
		Models         []ShoreModelSource
		Facts          [3]PreparationFact
		Failure        PreparationFact
	}{s.RequestedRow, s.OriginalRow, rules, s.GatesKnown, s.Fields, s.Models, s.FamilyFacts, s.Failure})
	return sha256.Sum256(append([]byte("R14-shore-resources-v1\x00"), encoded...))
}

func sameShoreResources(a, b *PreparedShore) bool {
	if a == nil || b == nil {
		return a == b
	}
	ar, br := a.Rules, b.Rules
	ar.TypeCreated, br.TypeCreated = false, false
	if a.Key != b.Key || ar != br || a.GatesKnown != b.GatesKnown || a.RequestedRow != b.RequestedRow || a.OriginalRow != b.OriginalRow || a.MinimapRGBA != b.MinimapRGBA || a.ShoreInFog != b.ShoreInFog || a.Impassable != b.Impassable || a.FamilyFacts != b.FamilyFacts || a.Failure != b.Failure || len(a.Fields) != len(b.Fields) || len(a.Models) != len(b.Models) {
		return false
	}
	for n := range a.Fields {
		if a.Fields[n] != b.Fields[n] {
			return false
		}
	}
	for n := range a.Models {
		if a.Models[n] != b.Models[n] {
			return false
		}
	}
	return true
}
