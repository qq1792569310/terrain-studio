package sceneimport

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/w3i"
	"terrainstudiokaijuv3/internal/war3/water"
)

type PreparationFact struct {
	State, Stage, Reason string
}

type ShoreSlotState uint8

const (
	ShoreSlotInvalid ShoreSlotState = iota
	ShoreSlotReady
	ShoreSlotNativeRejected
)

type ShoreRejectKind uint8

const (
	ShoreRejectNone ShoreRejectKind = iota
	ShoreRejectBothMissing
	ShoreRejectNativeBinary
)

type ShoreSlot struct {
	Ordinal             uint32
	State               ShoreSlotState
	Reject              ShoreRejectKind
	Requested, Selected string
	Format              mdx.ClassicFormat
	Source              ResourceSource
	Asset               render.ModelAsset
}

type ShoreFamily struct {
	DeclaredCount int32
	CountKnown    bool
	Fact          PreparationFact
	Slots         []ShoreSlot
}

type shoreRequestMode uint8

const (
	shoreRequestInvalid shoreRequestMode = iota
	shoreRequestLegacy
	shoreRequestGame
)

type PreparedShore struct {
	Key                       render.AssetKey
	Rules                     water.ShoreRules
	GatesKnown                bool
	mode                      shoreRequestMode
	Ground                    *water.GroundDefinition
	RequestedRow, OriginalRow string
	MinimapRGBA               [4]byte
	ShoreInFog, Impassable    bool
	Families                  [3]ShoreFamily
	Fields                    []WaterFieldSource
	Failure                   PreparationFact
}

// UsesGameStand只查询既有请求域；正式资源准入仍由准备入口负责。
func (s *PreparedShore) UsesGameStand() bool {
	return s != nil && s.mode == shoreRequestGame
}

// Complete只代表完整声明槽目录，不把原生拒绝槽压缩为可用模型数。
func (f ShoreFamily) Complete() bool {
	if f.Fact.State != "complete" || !f.CountKnown || f.DeclaredCount < 0 || f.DeclaredCount > 2 || len(f.Slots) != int(f.DeclaredCount) {
		return false
	}
	for n, slot := range f.Slots {
		if slot.Ordinal != uint32(n) || slot.Requested == "" {
			return false
		}
		switch slot.State {
		case ShoreSlotReady:
			if slot.Reject != ShoreRejectNone || slot.Selected == "" || slot.Source.Path == "" || slot.Source.Source == "" ||
				normalizedResource(slot.Selected) != normalizedResource(slot.Source.Path) ||
				slot.Format != mdx.ClassicBinaryMDX && slot.Format != mdx.ClassicTextMDL ||
				slot.Asset.Key == (render.AssetKey{}) || slot.Asset.SourceKey == (render.LogicalSourceKey{}) ||
				slot.Asset.RuntimeSourceKey == (render.LogicalSourceKey{}) ||
				slot.Asset.Definition == nil && slot.Asset.PRE2 == nil && slot.Asset.Ribbon == nil && slot.Asset.Attachments == nil && slot.Asset.PREM == nil ||
				!attachmentOnlyUnsupported(slot.Asset) {
				return false
			}
		case ShoreSlotNativeRejected:
			if slot.Asset.Key != (render.AssetKey{}) || slot.Asset.SourceKey != (render.LogicalSourceKey{}) ||
				slot.Asset.RuntimeSourceKey != (render.LogicalSourceKey{}) || slot.Asset.Definition != nil ||
				slot.Asset.PRE2 != nil || slot.Asset.Ribbon != nil || slot.Asset.Attachments != nil || len(slot.Asset.AttachmentModels) != 0 || slot.Asset.PREM != nil || len(slot.Asset.PREMModels) != 0 || len(slot.Asset.Textures) != 0 ||
				len(slot.Asset.PRE2Textures) != 0 || len(slot.Asset.RibbonTextures) != 0 || len(slot.Asset.Unsupported) != 0 {
				return false
			}
			switch slot.Reject {
			case ShoreRejectBothMissing:
				if slot.Selected != "" || slot.Format != 0 || slot.Source != (ResourceSource{}) {
					return false
				}
			case ShoreRejectNativeBinary:
				if slot.Selected == "" || slot.Format != mdx.ClassicBinaryMDX || slot.Source.Path == "" || slot.Source.Source == "" ||
					normalizedResource(slot.Selected) != normalizedResource(slot.Source.Path) {
					return false
				}
			default:
				return false
			}
		default:
			return false
		}
	}
	return true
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
	n.classicTextureCache = make(map[classicTextureRequest]classicTextureCached, len(i.classicTextureCache))
	for k, v := range i.classicTextureCache {
		n.classicTextureCache[k] = v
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
	i.classicTextureCache = n.classicTextureCache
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
	return i.prepareWaterAndShoreWithMode(p, progress, shoreRequestGame)
}

func (i *importer) prepareWaterAndShoreWithMode(p *Prepared, progress func(string), mode shoreRequestMode) error {
	if mode != shoreRequestGame && mode != shoreRequestLegacy {
		return errors.New("岸浪请求模式无效")
	}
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
		p.Shore = i.prepareShore(p, mode)
		return nil
	}
	if created {
		p.Scene.Water = private.Scene.Water
	}
	p.WaterPreparation = PreparationFact{State: "complete", Stage: "resource-precooled"}
	p.Shore = i.prepareShore(p, mode)
	return nil
}

func (i *importer) prepareShore(p *Prepared, mode shoreRequestMode) *PreparedShore {
	s := &PreparedShore{mode: mode, RequestedRow: string([]byte{p.Terrain.MainTileset}) + "Sha", Rules: water.ShoreRules{Enabled: true, CliffShore: true, TypeCreated: p.Scene.Water != nil, CenterX: p.Scene.Terrain.Center[0], CenterY: p.Scene.Terrain.Center[1]}}
	fail := func(stage string, err error) *PreparedShore {
		s.Failure = PreparationFact{State: "unavailable", Stage: stage, Reason: err.Error()}
		s.Key = shoreCatalogKey(s)
		return s
	}
	if mode != shoreRequestGame && mode != shoreRequestLegacy {
		return fail("request-mode", errors.New("岸浪请求模式无效"))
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
		f := &s.Families[family]
		countField := []string{"shoreSVar", "shoreOCVar", "shoreICVar"}[family]
		count, e := r.integer(countField)
		if e != nil {
			f.Fact = PreparationFact{State: "unavailable", Stage: "variant-count", Reason: e.Error()}
			continue
		}
		f.DeclaredCount, f.CountKnown = count, true
		if count < 0 || count > 2 {
			f.Fact = PreparationFact{State: "unavailable", Stage: "variant-capacity", Reason: fmt.Sprintf("原固定族容量为2，声明%d未截断/未clamp", count)}
			continue
		}
		// 原508180在零变体时早退；未消费的目录和stem不能影响此合法族。
		if count == 0 {
			f.Fact = PreparationFact{State: "complete", Stage: "zero-variants"}
			continue
		}
		dir, e := r.cell("shoreDir", true)
		if e != nil {
			f.Fact = PreparationFact{State: "unavailable", Stage: "shore-directory", Reason: e.Error()}
			continue
		}
		stem, e := r.cell(stemField, true)
		if e != nil {
			f.Fact = PreparationFact{State: "unavailable", Stage: "model-stem", Reason: e.Error()}
			continue
		}
		if count > 0 && (strings.TrimSpace(dir) == "" || strings.TrimSpace(stem) == "") {
			f.Fact = PreparationFact{State: "unavailable", Stage: "model-stem", Reason: "有声明变体但shoreDir/stem为空"}
			continue
		}
		candidate, forkErr := i.resourceFork()
		if forkErr != nil {
			f.Fact = PreparationFact{State: "unavailable", Stage: "model-quote", Reason: forkErr.Error()}
			continue
		}
		slotBytes, e := modelMul(uint64(count), uint64(unsafe.Sizeof(ShoreSlot{})))
		if e != nil {
			candidate.discardResourceFork()
			f.Fact = PreparationFact{State: "unavailable", Stage: "model-quote", Reason: e.Error()}
			continue
		}
		pathLength, e := modelSum(uint64(len(dir)), uint64(len(stem)), uint64(len(stem)), 7)
		if e != nil {
			candidate.discardResourceFork()
			f.Fact = PreparationFact{State: "unavailable", Stage: "model-quote", Reason: e.Error()}
			continue
		}
		pathWork, e := modelMul(pathLength, uint64(count)*6)
		if e == nil {
			pathWork, e = modelSum(pathWork, slotBytes, uint64(count)*1024)
		}
		if e != nil {
			candidate.discardResourceFork()
			f.Fact = PreparationFact{State: "unavailable", Stage: "model-quote", Reason: e.Error()}
			continue
		}
		familyStage := &modelPreparationStage{bank: candidate.modelBank()}
		e = familyStage.add(pathWork)
		if e != nil {
			candidate.discardResourceFork()
			f.Fact = PreparationFact{State: "unavailable", Stage: "model-quote", Reason: e.Error()}
			continue
		}
		slots := make([]ShoreSlot, int(count))
		for variation := int32(0); variation < count; variation++ {
			request := fmt.Sprintf(`%s\%s\%s%1d.mdl`, dir, stem, stem, variation)
			profile := Profile{Path: request}
			var model render.ModelAsset
			var evidence modelRequestEvidence
			var loadErr error
			if mode == shoreRequestGame {
				model, evidence, loadErr = candidate.modelGameShore(&profile)
			} else {
				model, loadErr = candidate.modelRequest(&profile, true)
				if loadErr == nil {
					format := mdx.ClassicBinaryMDX
					if strings.EqualFold(path.Ext(profile.Path), ".mdl") {
						format = mdx.ClassicTextMDL
					}
					evidence = modelRequestEvidence{Requested: request, Selected: profile.Path, Format: format, Source: candidate.source(profile.Path)}
				}
			}
			slot := ShoreSlot{Ordinal: uint32(variation), Requested: request, Selected: evidence.Selected, Format: evidence.Format, Source: evidence.Source}
			if loadErr != nil {
				var nativeBinary *shoreNativeBinaryError
				if mode == shoreRequestGame && errors.Is(loadErr, errShoreBothMissing) {
					slot.State, slot.Reject = ShoreSlotNativeRejected, ShoreRejectBothMissing
				} else if mode == shoreRequestGame && errors.As(loadErr, &nativeBinary) {
					slot.State, slot.Reject = ShoreSlotNativeRejected, ShoreRejectNativeBinary
				} else {
					e = loadErr
					break
				}
			} else if len(model.Unsupported) > 0 {
				e = fmt.Errorf("岸浪模型%s含未完成实际消费者", request)
				break
			} else {
				candidate.registerModel(model)
				slot.State, slot.Asset = ShoreSlotReady, model
			}
			stringBytes, quoteErr := modelSum(uint64(len(slot.Requested)), uint64(len(slot.Selected)), uint64(len(slot.Source.Path)), uint64(len(slot.Source.Source)), uint64(len(slot.Source.SHA256)))
			if quoteErr != nil {
				e = quoteErr
				break
			}
			if quoteErr = familyStage.add(stringBytes); quoteErr != nil {
				e = quoteErr
				break
			}
			slot.Requested = strings.Clone(slot.Requested)
			slot.Selected = strings.Clone(slot.Selected)
			slot.Source.Path = strings.Clone(slot.Source.Path)
			slot.Source.Source = strings.Clone(slot.Source.Source)
			slot.Source.SHA256 = strings.Clone(slot.Source.SHA256)
			slots[variation] = slot
		}
		if e == nil {
			f.Slots, f.Fact = slots, PreparationFact{State: "complete", Stage: "all-variants"}
			if !f.Complete() {
				e = errors.New("岸浪声明槽/来源事实不一致")
			}
		}
		if e == nil {
			e = candidate.billShoreSlots(slots, familyStage)
		}
		if e != nil {
			f.Slots = nil
			slots = nil
			familyStage.release(familyStage.held)
			candidate.discardResourceFork()
			f.Fact = PreparationFact{State: "unavailable", Stage: "model-resource", Reason: e.Error()}
			continue
		}
		i.acceptResourceFork(candidate)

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
	for _, f := range s.Families {
		if !f.Complete() {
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

type shoreSlotIdentity struct {
	Ordinal                    uint32
	State                      ShoreSlotState
	Reject                     ShoreRejectKind
	Requested, Selected        string
	Format                     mdx.ClassicFormat
	Source                     ResourceSource
	Asset                      render.AssetKey
	ModelSource, RuntimeSource render.LogicalSourceKey
}

type shoreFamilyIdentity struct {
	DeclaredCount int32
	CountKnown    bool
	Fact          PreparationFact
	SlotCount     int
	Slots         [2]shoreSlotIdentity
}

func shoreIdentity(slot ShoreSlot) shoreSlotIdentity {
	return shoreSlotIdentity{slot.Ordinal, slot.State, slot.Reject, slot.Requested, slot.Selected, slot.Format, slot.Source, slot.Asset.Key, slot.Asset.SourceKey, slot.Asset.RuntimeSourceKey}
}

func shoreCatalogKey(s *PreparedShore) render.AssetKey {
	if s == nil {
		return render.AssetKey{}
	}
	rules := s.Rules
	rules.TypeCreated = false
	var families [3]shoreFamilyIdentity
	for n, family := range s.Families {
		if len(family.Slots) > len(families[n].Slots) {
			return render.AssetKey{}
		}
		families[n].DeclaredCount, families[n].CountKnown, families[n].Fact, families[n].SlotCount = family.DeclaredCount, family.CountKnown, family.Fact, len(family.Slots)
		for k, slot := range family.Slots {
			families[n].Slots[k] = shoreIdentity(slot)
		}
	}
	encoded, _ := json.Marshal(struct {
		Requested, Row string
		Rules          water.ShoreRules
		GatesKnown     bool
		Mode           shoreRequestMode
		Fields         []WaterFieldSource
		Families       [3]shoreFamilyIdentity
		Failure        PreparationFact
	}{s.RequestedRow, s.OriginalRow, rules, s.GatesKnown, s.mode, s.Fields, families, s.Failure})
	return sha256.Sum256(append([]byte("R32-shore-resources-v1\\x00"), encoded...))
}

func sameShoreResources(a, b *PreparedShore) bool {
	if a == nil || b == nil {
		return a == b
	}
	ar, br := a.Rules, b.Rules
	ar.TypeCreated, br.TypeCreated = false, false
	if a.Key != b.Key || a.mode != b.mode || ar != br || a.GatesKnown != b.GatesKnown || a.RequestedRow != b.RequestedRow || a.OriginalRow != b.OriginalRow || a.MinimapRGBA != b.MinimapRGBA || a.ShoreInFog != b.ShoreInFog || a.Impassable != b.Impassable || a.Failure != b.Failure || len(a.Fields) != len(b.Fields) {
		return false
	}
	for n := range a.Fields {
		if a.Fields[n] != b.Fields[n] {
			return false
		}
	}
	for n, family := range a.Families {
		other := b.Families[n]
		if family.DeclaredCount != other.DeclaredCount || family.CountKnown != other.CountKnown || family.Fact != other.Fact || len(family.Slots) != len(other.Slots) {
			return false
		}
		for k, slot := range family.Slots {
			if slot.Asset.NodeDomain != other.Slots[k].Asset.NodeDomain || shoreIdentity(slot) != shoreIdentity(other.Slots[k]) {
				return false
			}
		}
	}
	return true
}
