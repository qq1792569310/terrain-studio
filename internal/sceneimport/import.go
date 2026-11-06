// Package sceneimport 在打开、显式恢复或按需准备对象时解析资源，不参与编辑热路。
package sceneimport

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/special"
)

var ErrMissing = errors.New("资源明确缺失")

// ResourceReadError保留失败当次已知来源；没有成功正文，不伪造内容SHA。
type ResourceReadError struct {
	Path, Source string
	Cause        error
}

func (e *ResourceReadError) Error() string {
	return fmt.Sprintf("资源%s（来源%s）坏读：%v", e.Path, e.Source, e.Cause)
}
func (e *ResourceReadError) Unwrap() error { return e.Cause }

type Profile struct {
	teamColorKnown            bool
	teamColor                 uint8
	TypeID                    [4]byte
	Variation                 int32
	Name, Kind, Path          string
	Asset                     render.AssetKey
	ModelSourceKey            render.LogicalSourceKey
	DefinitionRGB             [3]byte
	ColorSource               string
	DefinitionScale           float32
	Flags, Life               byte
	Ready                     bool
	Error                     string
	TextureFile               string
	TextureID                 uint32
	Editable                  bool
	EditReason                string
	Pathing                   string
	PathingAlive, PathingDead string
	Walkable                  bool
	WalkableKnown             bool
	WalkableReason            string
	PathingPrepared           bool
	Shadow                    string
	ShadowMask                render.AssetKey
	ShadowPrepared            bool
	ModelShadow               bool
	// 模型有Death类序列时，Life0摆放才以死亡外观进入对象目录。
	HasDeath                  bool
	ConsumerReason            string
	PathingKnown, ShadowKnown bool
}

type Unsupported struct {
	TypeID            string
	Variation         int32
	Count             int
	Reason            string
	MainMeshDisplayed bool
}
type Prepared struct {
	// 只读继承给下一次同会话准备；本Prepared发布后不再写入。
	memo                 *rebuildMemo
	ModelPreparationCost ModelPreparationCost
	modelColdAllocations []modelColdAllocation
	EditorProfile        EditorProfile
	Ramp                 *PreparedRamp
	Special              *PreparedSpecial
	SpecialUniverse      *PreparedSpecialUniverse
	specialCurrent       *special.Definition
	Blight               *PreparedBlight
	Cliffs               *PreparedCliffs
	Water                *PreparedWater
	Shore                *PreparedShore
	Weather              *PreparedWeather
	DNC                  *PreparedDNC
	MapFog               render.EnvironmentFog // R85c：地图自身雾，开图不应用，供terrain.view FogSource=map取用
	MapFogOrigin         string                // R85d：MapFogW3I／MapFogTerrainZFog；空表示地图雾不可用
	MapWeather           []MapWeather          // R85d：地图自带天气条目，ShowMapWeather打开才创建
	WaterPreparation     PreparationFact
	GameDir              string
	Scene                render.InitialScene
	Profiles             []Profile
	ObjectCatalog        []ObjectCatalogEntry
	Unsupported          []Unsupported
	Terrain              editdoc.TerrainSeed
	GroundBytes          []byte
	GamePaths            []string
	Rules                editdoc.BrushRules
	BlightRulesEvidence  *BlightBrushRulesEvidence
	PathingRules         editdoc.PathingRules
	Sources              []ResourceSource
	Manifest             *CapabilityManifest
	Placements           map[editdoc.Handle]editdoc.Placement
	UnitItems            *UnitItemCatalog
	UnitItemObjects      []render.Object
	waterWarmCreated     *bool
	// R89：按W3E地表序的Terrain.slk footprints列（显式0为false）；FPT地表门用（原76E7D0所用列待原生证）。
	GroundFootprints []bool
	// cliffAlias：崖表头缺CliffTypes行的ID→取行替身ID（见cliffRowAlias），由崖表目录构造时登记。
	cliffAlias map[[4]byte]string
}

type importer struct {
	modelBudget          *modelPreparationBudget
	modelStage           *modelPreparationStage
	modelForkCost        ModelPreparationCost
	modelForkBilled      map[any]uint64
	modelForkDirectories map[modelIdentity]*modelColdDirectory
	modelForkFree        func()
	dncPrevious          *PreparedDNC
	editorProfile        EditorProfile
	ctx                  context.Context
	doc                  interface{ ReadOriginalMember(string) ([]byte, error) }
	game                 interface {
		Has(string) bool
		Read(string) ([]byte, error)
	}
	textures            map[render.AssetKey]render.TextureAsset
	models              map[modelIdentity]render.ModelAsset
	modelOrder          []modelIdentity
	modelCache          map[string]render.ModelAsset
	attachmentLoadStack []string
	// 事件三表与图集解码的只读缓存。
	events              *eventTables
	textureCache        map[string]render.AssetKey
	classicTextureCache map[classicTextureRequest]classicTextureCached
	sources             map[string]ResourceSource
	readFacts           map[string]readFact
	modelConsumer       map[string]string
	blightRulesEvidence *BlightBrushRulesEvidence
	topologyDisabled    bool
	logicalCold         bool
	rampTableParseBytes uint64
	rampTerrainSource   ResourceSource
	specialCliffTable   *cliffCatalog
	unitReserveRelease  func()
}

// Read严格区分地图缺失与坏读；坏地图覆盖不得被客户端同名资源掩盖。
func (i *importer) read(name string) ([]byte, error) {
	return i.readWithOriginal(name, nil)
}

// 专用纹理只替换地图读取函数，其余来源、错误和客户端回退仍共用原路径。
func (i *importer) readWithOriginal(name string, readOriginal func(string) ([]byte, error)) ([]byte, error) {
	if err := i.ctx.Err(); err != nil {
		return nil, err
	}
	name = strings.ReplaceAll(strings.TrimSpace(name), "/", `\`)
	if readOriginal == nil {
		readOriginal = i.doc.ReadOriginalMember
	}
	b, err := readOriginal(name)
	if err == nil {
		i.record(name, "map", b)
		return b, nil
	}
	if !errors.Is(err, editdoc.ErrMemberNotFound) {
		return nil, &ResourceReadError{Path: name, Source: "map", Cause: err}
	}
	if !i.game.Has(name) {
		return nil, fmt.Errorf("%w：%s", ErrMissing, name)
	}
	if source, ok := i.game.(interface {
		ReadSource(string) ([]byte, string, error)
	}); ok {
		data, origin, err := source.ReadSource(name)
		if err == nil {
			i.record(name, origin, data)
		} else {
			return data, &ResourceReadError{Path: name, Source: origin, Cause: err}
		}
		return data, err
	}
	data, err := i.game.Read(name)
	if err == nil {
		i.record(name, "client", data)
	} else {
		return data, &ResourceReadError{Path: name, Source: "client", Cause: err}
	}
	return data, err
}

func (i *importer) table(name string) (*slk.Table, error) {
	b, e := i.read(name)
	if e != nil {
		return nil, e
	}
	return slk.Parse(b)
}
func (i *importer) objects(name string, leveled bool) (*obj.Table, error) {
	b, e := i.doc.ReadOriginalMember(name)
	if errors.Is(e, editdoc.ErrMemberNotFound) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	i.record(name, "map", b)
	return obj.ParsePreservingTail(b, leveled)
}

// Prepare的所有输出在成功前均为私有；取消/出错由调用方关闭候选Document。
func Prepare(ctx context.Context, doc *editdoc.Document, gameDir string, progress func(string)) (*Prepared, error) {
	prepared, err := prepare(ctx, doc, gameDir, progress, nil, nil, nil)
	if err != nil {
		return prepared, err
	}
	prepared.Scene = render.TakeSceneModelTextures(prepared.Scene)
	return prepared, nil
}

func PrepareWithProfile(ctx context.Context, doc *editdoc.Document, gameDir string, profile EditorProfile, progress func(string), credit ...ModelPreparationCredit) (*Prepared, error) {
	if !profile.valid() {
		return nil, errors.New("冷准备缺少登记的编辑器profile")
	}
	bank, err := modelCredit(credit)
	if err != nil {
		return nil, err
	}
	prepared, err := prepare(ctx, doc, gameDir, progress, nil, nil, bank, profile)
	if err != nil {
		return prepared, err
	}
	prepared.Scene = render.TakeSceneModelTextures(prepared.Scene)
	return prepared, nil
}

// 冷恢复仍准备本会话已经允许的全部资产，删除最后一实例不撤销Undo所需资源。
func PrepareRecovery(ctx context.Context, doc *editdoc.Document, previous *Prepared, credit ...ModelPreparationCredit) (*Prepared, error) {
	if previous == nil {
		return nil, errors.New("没有可恢复的资源清单")
	}
	bank, err := modelCredit(credit)
	if err != nil {
		return nil, err
	}
	fresh, err := prepare(ctx, doc, previous.GameDir, nil, previous.Profiles, previous, bank)
	if err != nil {
		return nil, err
	}
	if !sameWaterCatalog(previous, fresh) {
		return nil, errors.New("同文档恢复普通水定义/槽/来源目录改变")
	}
	if !sameCliffCatalog(previous, fresh) {
		return nil, fmt.Errorf("同文档恢复崖坡原目录/格式/逻辑对象/规则改变：%s", previewCatalogDifference(previous, fresh))
	}
	if !sameBlightCatalog(previous, fresh) {
		return nil, errors.New("同文档恢复荒芜目录/来源/profile改变")
	}
	if !sameSpecialResources(previous, fresh) {
		return nil, errors.New("同文档恢复特殊地形原序/准入/实际资源改变")
	}
	if err = retainModelSourceOrder(previous, fresh); err != nil {
		return nil, err
	}
	if err = RetainWeatherResources(ctx, doc, previous, fresh); err != nil {
		return nil, err
	}
	if previous.Cliffs != nil && fresh.Cliffs != nil && !previous.TopologyReady() {
		fresh.Cliffs.TopologyPreparation = previous.Cliffs.TopologyPreparation
		fresh.Cliffs.coldFacts = previous.Cliffs.coldFacts
	}
	// 同Doc恢复不重新发布作者政策；保已追加profile及原地形准入的当前清单身份。
	fresh.Manifest = previous.Manifest
	fresh.Scene = render.TakeSceneModelTextures(fresh.Scene)
	return fresh, nil
}

// 只报告受限的首项真实差异；不能用诊断代替完整目录相等门或放宽来源。
func previewCatalogDifference(a, b *Prepared) string {
	if a == nil || b == nil || a.Cliffs == nil || b.Cliffs == nil {
		return "崖坡准备体缺失"
	}
	steps := 0
	var visit func(reflect.Value, reflect.Value, string) string
	visit = func(x, y reflect.Value, path string) string {
		steps++
		if steps > 4096 {
			return path + "：首差异搜索达到4096项上限"
		}
		if reflect.DeepEqual(x.Interface(), y.Interface()) {
			return ""
		}
		switch x.Kind() {
		case reflect.Pointer:
			if !x.IsNil() && !y.IsNil() {
				return visit(x.Elem(), y.Elem(), path)
			}
		case reflect.Struct:
			for n := 0; n < x.NumField(); n++ {
				if x.Type().Field(n).PkgPath != "" {
					continue
				}
				if found := visit(x.Field(n), y.Field(n), path+"."+x.Type().Field(n).Name); found != "" {
					return found
				}
			}
		case reflect.Slice, reflect.Array:
			if x.Len() == y.Len() {
				for n := 0; n < x.Len(); n++ {
					if found := visit(x.Index(n), y.Index(n), fmt.Sprintf("%s[%d]", path, n)); found != "" {
						return found
					}
				}
			} else {
				return fmt.Sprintf("%s长度%d→%d", path, x.Len(), y.Len())
			}
		}
		if x.Kind() != reflect.String && x.Kind() != reflect.Bool && (x.Kind() < reflect.Int || x.Kind() > reflect.Float64) {
			return fmt.Sprintf("%s（%s）不同", path, x.Kind())
		}
		text := fmt.Sprintf("%s %v→%v", path, x.Interface(), y.Interface())
		return string([]rune(text)[:min(256, len([]rune(text)))])
	}
	if result := visit(reflect.ValueOf(a.Cliffs.Manifest), reflect.ValueOf(b.Cliffs.Manifest), "Manifest"); result != "" {
		return result
	}
	return fmt.Sprintf("目录键%x→%x", a.Cliffs.CatalogHash, b.Cliffs.CatalogHash)
}

func prepare(ctx context.Context, doc *editdoc.Document, gameDir string, progress func(string), required []Profile, previous *Prepared, bank *modelPreparationBudget, editorProfiles ...EditorProfile) (*Prepared, error) {
	profile, _ := ResolveEditorProfile("")
	if previous != nil && previous.EditorProfile.valid() {
		profile = previous.EditorProfile
	}
	if len(editorProfiles) > 1 {
		return nil, errors.New("冷准备不能同时选择多个编辑器profile")
	}
	if len(editorProfiles) == 1 {
		if !editorProfiles[0].valid() {
			return nil, errors.New("冷准备编辑器profile无效")
		}
		profile = editorProfiles[0]
	}
	if progress == nil {
		progress = func(string) {}
	}
	progress("读取地形与对象")
	seed, err := doc.InitialScene()
	if err != nil {
		return nil, err
	}
	game, err := gamedata.Open(gameDir)
	if err != nil {
		return nil, err
	}
	defer game.Close()
	if bank == nil {
		bank, _ = modelCredit(nil)
	}
	if bank.memo == nil {
		var seed *rebuildMemo
		if previous != nil {
			seed = previous.memo
		}
		bank.memo = seed.clone()
	}
	i := &importer{modelBudget: bank, ctx: ctx, doc: doc, game: game, editorProfile: profile, textures: map[render.AssetKey]render.TextureAsset{}, models: map[modelIdentity]render.ModelAsset{}, modelCache: map[string]render.ModelAsset{}, textureCache: map[string]render.AssetKey{}, readFacts: map[string]readFact{}}
	defer func() {
		if i.unitReserveRelease != nil {
			i.unitReserveRelease()
		}
	}()
	if previous != nil {
		i.dncPrevious = previous.DNC
	}
	i.topologyDisabled = previous != nil && !previous.TopologyReady()
	i.logicalCold = !i.topologyDisabled
	p := &Prepared{EditorProfile: profile, GameDir: game.Dir, Terrain: seed.Terrain, GamePaths: game.Paths()}
	p.Scene = render.InitialScene{DocID: seed.DocID, Revision: seed.Revision}
	p.Scene.GroundProfile = render.DefaultGroundProfile()
	t := seed.Terrain
	if t.Width < 2 || t.Height < 2 || uint64(len(t.Points)) != uint64(t.Width)*uint64(t.Height)*7 {
		return nil, errors.New("地形格点正文长度无效")
	}
	progress("准备地表贴图")
	cliffCold, err := newCliffBuilder(i, p, 256<<20)
	if err != nil {
		return nil, err
	}
	mirrorBytes, err := rampColdMirrorBytes(seed)
	if err != nil {
		return nil, err
	}
	if err = cliffCold.budget.reserve("ramp-cold-author-mirrors", "", mirrorBytes); err != nil {
		return nil, err
	}
	cliffCold.budget.step("ramp-cold-author-mirrors")
	p.GroundBytes = append([]byte(nil), seed.Terrain.Points...)
	p.Placements = make(map[editdoc.Handle]editdoc.Placement, len(seed.Placements))
	for _, v := range seed.Placements {
		p.Placements[v.Handle] = v
	}
	p.Scene.Terrain = render.TerrainSource{Width: uint32(t.Width), Height: uint32(t.Height), Center: [2]float32{t.CenterX, t.CenterY}, Points: make([][7]byte, t.Width*t.Height), GroundTiles: make([]uint32, len(t.GroundIDs))}
	for n := range p.Scene.Terrain.Points {
		copy(p.Scene.Terrain.Points[n][:], t.Points[n*7:n*7+7])
	}
	if previous != nil {
		runtime, e := doc.TerrainRuntime(seed.DocID, seed.Revision)
		if e == nil && runtime.NativePoints != nil {
			p.Scene.NativePoints = runtime.NativePoints
			if runtime.Surface != nil {
				p.specialCurrent = runtime.Surface.SpecialRuntime()
			}
			created := runtime.WaterCreated
			p.waterWarmCreated = &created
		} else if previous.Scene.NativePoints != nil {
			native, nativeErr := doc.ReadNativePoints(seed.DocID, seed.Revision)
			if nativeErr != nil || native == nil {
				return nil, fmt.Errorf("同Doc恢复缺少已接纳Native运行根：%w", errors.Join(e, nativeErr))
			}
			p.Scene.NativePoints = native
		}
		if p.Scene.NativePoints != nil {
			n := p.Scene.NativePoints.Info().OwnedBytes
			if err = cliffCold.budget.reserve("native-warm-borrowed-root", "", n); err != nil {
				return nil, err
			}
			cliffCold.budget.nativeRootBytes = n
		}
	} else if err = i.prepareNativePoints(p, cliffCold.budget); err != nil {
		return nil, err
	}
	p.Scene.Ground = make([]render.GroundTexture, len(t.GroundIDs))
	cliffCold.baseGroundObjects = make([]cliff.TextureObjectKey, len(t.GroundIDs))
	ground, err := i.rampTerrainTable(cliffCold)
	if err != nil {
		return nil, fmt.Errorf("地表定义：%w", err)
	}
	if len(bank.memo.ground) == 0 {
		bank.memo.prefetch = startGroundPrefetch(ctx, game, groundPrefetchNames(ground, t.GroundIDs), p.Scene.GroundProfile)
		defer bank.memo.stopPrefetch()
	}
	// 作者工具规则也读Terrain表：与已解析Master并存的第二份parse工作区先扣。
	if err = cliffCold.budget.reserve("ramp-tool-rules-terrain-copy", "TerrainArt/Terrain.slk", i.rampTableParseBytes); err != nil {
		return nil, err
	}
	p.Rules, err = i.brushRules()
	if err != nil {
		return nil, fmt.Errorf("连续高度规则：%w", err)
	}
	if i.source(`TerrainArt\Terrain.slk`) != i.rampTerrainSource {
		return nil, errors.New("打开期间完整Terrain表来源改变")
	}
	p.BlightRulesEvidence = i.blightRulesEvidence
	cliffCold.manifest.GroundRulesID = p.Rules.ID
	cliffCold.manifest.MaxHeightBits = math.Float32bits(p.Rules.MaxHeight)
	p.GroundFootprints = make([]bool, len(t.GroundIDs))
	used := groundIndexUsed(t.Points)
	for index, id := range t.GroundIDs {
		row := ground.Row(string(id[:]))
		if row == nil && (index >= 16 || !used[index]) {
			// 无点引用的未知表行：不读真实纹理/足迹，槽位用stock0占位（与表外下标同一绘制源）；保存仍写回原表头字节。
			stock, err := cliffCold.stock(0, true)
			if err != nil {
				return nil, err
			}
			n := binary.LittleEndian.Uint32(id[:])
			p.Scene.Terrain.GroundTiles[index] = n
			p.Scene.Ground[index] = render.GroundTexture{TileID: n, Texture: stock.texture, Columns: 4, SourceMip: stock.sourceMip}
			cliffCold.baseGroundObjects[index] = stock.object
			continue
		}
		if row == nil {
			return nil, fmt.Errorf("地表定义缺少%s", id)
		}
		p.GroundFootprints[index] = strings.TrimSpace(row["footprints"]) != "0"
		texture, object, err := cliffCold.rampPreviewGround(id, row["dir"], row["file"])
		if err != nil {
			return nil, fmt.Errorf("地表%s：%w", id, err)
		}
		n := binary.LittleEndian.Uint32(id[:])
		p.Scene.Terrain.GroundTiles[index] = n
		p.Scene.Ground[index] = texture
		cliffCold.baseGroundObjects[index] = object
	}
	progress("准备原生地表环境与保存阴影")
	if err = i.prepareEnvironment(p, t.MainTileset); err != nil {
		return nil, err
	}
	// 本文档显式烘焙过SHD时，接收基底取当前作者正文；来源登记仍是原包成员（R100）。
	if shd, ok := doc.BakedShadow(); ok {
		p.Scene.Shade.SavedSHD, p.Scene.Shade.SavedPresent = shd, true
	}
	// R85b：天空依赖已定的DNC日时节律；失败只记Unsupported，不阻断开图。
	i.prepareSky(p)
	if err = i.prepareWaterAndShore(p, progress); err != nil {
		return nil, err
	}
	progress("解析普通模型定义")
	doodads, e1 := i.table(`Doodads\Doodads.slk`)
	destructs, e2 := i.table(`Units\DestructableData.slk`)
	dmods, e3 := i.objects("war3map.w3d", true)
	bmods, e4 := i.objects("war3map.w3b", false)
	if e3 != nil || e4 != nil {
		return nil, fmt.Errorf("物编表无效：%v / %v", e3, e4)
	}
	if e1 != nil && e2 != nil {
		return nil, fmt.Errorf("对象定义不可读：%v / %v", e1, e2)
	}
	if e1 != nil && !errors.Is(e1, ErrMissing) {
		return nil, e1
	}
	if e2 != nil && !errors.Is(e2, ErrMissing) {
		return nil, e2
	}
	p.ObjectCatalog = buildObjectCatalog(doodads, destructs, dmods, bmods)
	type itemKey struct {
		ID        [4]byte
		Variation int32
	}
	profiles := map[itemKey]int{}
	for n, placement := range seed.Placements {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		key := itemKey{placement.TypeID, placement.Variation}
		idx, known := profiles[key]
		if !known {
			profile := resolveProfile(placement.TypeID, placement.Variation, doodads, destructs, dmods, bmods)
			if profile.Error == "" {
				model, loadErr := i.model(&profile)
				if loadErr != nil {
					profile.Error = loadErr.Error()
				} else {
					profile.Asset = model.Key
					profile.ModelSourceKey = model.SourceKey
					profile.Ready = true
					profile.HasDeath = modelHasDeath(model)
					profile.ConsumerReason = i.modelConsumer[modelConsumerKey(profile)]
					qualifyProfile(&profile)
					i.registerModel(model)
				}
			}
			idx = len(p.Profiles)
			profiles[key] = idx
			p.Profiles = append(p.Profiles, profile)
		}
		profile := p.Profiles[idx]
		if !profile.Ready || placement.Life == 0 && !profile.HasDeath {
			reason := profile.Error
			if profile.Ready {
				reason = DeadAppearanceMissingReason
			}
			p.Unsupported = append(p.Unsupported, Unsupported{TypeID: string(placement.TypeID[:]), Variation: placement.Variation, Count: 1, Reason: reason})
			continue
		}
		// 完整固定影子在下方独立于mesh资格准备，不能因模型失败遗漏贡献。
		shadowReason := ""
		switch {
		case !profile.ShadowKnown:
			shadowReason = "投影定义未知，保留已支持主网格；相关编辑未开放"
		}
		if shadowReason != "" {
			p.Unsupported = append(p.Unsupported, Unsupported{TypeID: string(profile.TypeID[:]), Variation: profile.Variation, Count: 1, Reason: shadowReason, MainMeshDisplayed: true})
		}
		if n%128 == 0 {
			progress(fmt.Sprintf("准备普通模型 %d/%d", n+1, len(seed.Placements)))
		}
	}
	for _, old := range required {
		key := itemKey{old.TypeID, old.Variation}
		if _, known := profiles[key]; known {
			continue
		}
		profile := resolveProfile(old.TypeID, old.Variation, doodads, destructs, dmods, bmods)
		if profile.Error == "" {
			model, loadErr := i.model(&profile)
			if loadErr != nil {
				profile.Error = loadErr.Error()
			} else {
				profile.Asset = model.Key
				profile.ModelSourceKey = model.SourceKey
				profile.Ready = true
				profile.HasDeath = modelHasDeath(model)
				profile.ConsumerReason = i.modelConsumer[modelConsumerKey(profile)]
				qualifyProfile(&profile)
				i.registerModel(model)
			}
		}
		profiles[key] = len(p.Profiles)
		p.Profiles = append(p.Profiles, profile)
	}
	if err = i.prepareUnitItems(p, previous); err != nil {
		return nil, fmt.Errorf("单位／物品资源：%w", err)
	}
	// 单位／物品定义并入同一对象目录，按需准备由PrepareProfile按Kind分流。
	p.ObjectCatalog = append(p.ObjectCatalog, p.UnitItems.TypeCatalog...)
	sort.Slice(p.ObjectCatalog, func(a, b int) bool {
		return string(p.ObjectCatalog[a].TypeID[:]) < string(p.ObjectCatalog[b].TypeID[:])
	})
	progress("准备完整寻路与固定阴影资源")
	if previous != nil && previous.TopologyReady() {
		p.Special = previous.Special
		p.SpecialUniverse = previous.SpecialUniverse
		if p.SpecialUniverse != nil && p.SpecialUniverse.classKey != (special.Key{}) {
			key, e := i.specialClassC(cliffCold.budget)
			if e != nil || key != p.SpecialUniverse.classKey {
				return nil, fmt.Errorf("恢复编辑器全局C分类来源漂移：%w", errors.Join(e, errSpecialSourceIdentity))
			}
		}
	} else {
		var old *PreparedSpecial
		if previous != nil {
			old = previous.Special
		}
		if previous != nil && p.Scene.NativePoints != nil {
			err = i.prepareSpecialNative(p, seed, doodads, dmods, cliffCold, previous)
		} else {
			err = i.prepareSpecial(p, seed, doodads, dmods, cliffCold, old)
		}
		if err != nil {
			return nil, fmt.Errorf("特殊地形冷准备：%w", err)
		}
	}
	if err = i.prepareR2Resources(p, seed, ground, doodads, dmods); err != nil {
		return nil, err
	}
	if previous != nil && previous.TopologyReady() {
		runtime, e := doc.TerrainRuntime(seed.DocID, seed.Revision)
		if e != nil {
			return nil, e
		}
		if err = i.restoreTopology(p, previous, runtime); err != nil {
			return nil, err
		}
		for _, texture := range previous.Scene.Textures {
			i.textures[texture.Key] = texture
		}
	} else {
		if err = i.prepareTerrainCold(p, ground, cliffCold, progress); err != nil {
			return nil, fmt.Errorf("地形完整冷准备／预览回退：%w", err)
		}
	}
	for _, placement := range seed.Placements {
		profile, _ := p.FindProfile(placement.TypeID, placement.Variation)
		if placementShadow(placement, profile) != (render.AssetKey{}) && !validShadowPosition(placement.Position) {
			return nil, fmt.Errorf("对象%s/%d固定影子位置不是有限值", placement.TypeID, placement.Variation)
		}
		if object, present := sceneObjectFor(placement, profile); present {
			p.Scene.Objects = append(p.Scene.Objects, object)
		}
	}
	if err = i.prepareUnitItemObjects(p); err != nil {
		return nil, err
	}
	// 逻辑模型目录保DOO首次遇见序；只有GPU内容纹理目录按Key排序。
	for _, identity := range i.modelOrder {
		p.Scene.Models = append(p.Scene.Models, i.models[identity])
	}
	for _, v := range i.textures {
		p.Scene.Textures = append(p.Scene.Textures, v)
	}
	sort.Slice(p.Scene.Textures, func(a, b int) bool { return string(p.Scene.Textures[a].Key[:]) < string(p.Scene.Textures[b].Key[:]) })
	sort.Slice(p.Profiles, func(a, b int) bool {
		aa, bb := p.Profiles[a], p.Profiles[b]
		if aa.TypeID != bb.TypeID {
			return string(aa.TypeID[:]) < string(bb.TypeID[:])
		}
		return aa.Variation < bb.Variation
	})
	p.Unsupported = aggregateUnsupported(p.Unsupported)
	for _, u := range p.Unsupported {
		feature := "未显示作者对象"
		if u.MainMeshDisplayed {
			feature = "主网格相关显示或编辑限制"
		}
		p.Scene.Unsupported = append(p.Scene.Unsupported, render.UnsupportedFeature{Feature: feature, Detail: fmt.Sprintf("%s/%d ×%d：%s", u.TypeID, u.Variation, u.Count, u.Reason)})
	}
	if err = i.prepareCapabilities(p, seed, previous); err != nil {
		return nil, err
	}
	p.Sources = i.sourceList()
	if previous == nil || !previous.TopologyReady() {
		if p.TopologyReady() {
			p.Cliffs.Topology.InitialBlightQuadCount = p.Blight.State.Cost().QuadCount
		}
		p.freezeCliffFacts()
	}
	if i.unitReserveRelease != nil {
		i.unitReserveRelease()
		i.unitReserveRelease = nil
	}
	// 清除模型纹理请求缓存，冷收据只记录已接纳资源。
	i.classicTextureCache = nil
	if err = i.freezeModelColdReceipt(p); err != nil {
		return nil, err
	}
	p.memo = bank.memo
	progress("资源准备完成，等待GPU登记")
	return p, nil
}

// 完整恢复沿原不可变policy；水统计只能在首次私有Manifest发布前写入。
func (i *importer) prepareCapabilities(p *Prepared, seed editdoc.SceneSeed, previous *Prepared) error {
	if previous != nil && previous.TopologyReady() {
		p.Manifest = previous.Manifest
		return nil
	}
	p.Special.freezeColdFacts(p.Cliffs)
	manifest, err := i.newCapabilityManifest(seed, p.Profiles, capabilityPreparation{Rules: p.Rules, Cliffs: p.Cliffs, Blight: p.Blight, Special: p.Special, SpecialUniverse: p.SpecialUniverse, Water: p.Water, Shore: p.Shore, Native: p.Scene.NativePoints})
	if err != nil {
		return err
	}
	if p.Water != nil {
		manifest.stats.OrdinaryWaterPrepared = true
		manifest.stats.WaterFrameSlots = len(p.Water.Manifest.Frames)
		manifest.stats.WaterFallbackSlots = p.Water.Manifest.FallbackSlots
	}
	p.Manifest = manifest
	return nil
}

func resolveProfile(id [4]byte, variation int32, d, b *slk.Table, dm, bm *obj.Table) Profile {
	// 新放置默认可见＋实心、不固定Z（flags 2），之后随地形作者跟随地面；固定Z位只由显式Flags设置。
	p := Profile{TypeID: id, Variation: variation, DefinitionScale: 1, Flags: 2, Life: 255}
	row, mods, kind := objectDefinitionRow(id, d, b, dm, bm)
	p.Kind = kind
	prefix := "d"
	if kind == "destructible" {
		prefix = "b"
		p.Life = 100
	}
	if row == nil {
		p.Error = "没有可用普通对象定义"
		return p
	}
	p.Name = row["name"]
	p.Path = row["file"]
	p.TextureFile = row["texfile"]
	p.Pathing = row["pathtex"]
	deathPath := row["pathtexdeath"]
	table := d
	if p.Kind == "destructible" {
		table = b
	}
	p.PathingKnown = tableHasColumn(table, "pathtex")
	p.WalkableKnown = p.Kind == "doodad"
	if p.Kind == "destructible" {
		p.PathingKnown = p.PathingKnown && tableHasColumn(table, "pathtexdeath")
		value, err := destructibleWalkable(table, row)
		p.WalkableKnown = err == nil
		p.Walkable = err == nil && value
		if err != nil {
			p.WalkableReason = err.Error()
		}
	}
	// 同名SLK列并不同ABI：dshd是bool，bshd是shadowTexture字符串。
	// bool资格必须保留，不能拿"1"当位图路径，也不能把它抹成none。
	p.ShadowKnown = tableHasColumn(table, "shadow")
	if p.Kind == "doodad" {
		value := strings.TrimSpace(row["shadow"])
		if value != "" {
			integer, err := strconv.ParseInt(value, 10, 32)
			p.ShadowKnown = p.ShadowKnown && err == nil
			p.ModelShadow = err == nil && integer != 0
		}
	} else {
		p.Shadow = row["shadow"]
	}
	n, _ := strconv.ParseUint(row["texid"], 10, 32)
	p.TextureID = uint32(n)
	if scale, e := strconv.ParseFloat(row["defscale"], 32); e == nil && scale > 0 {
		p.DefinitionScale = float32(scale)
	}
	if mods != nil {
		if v, ok := mods.ResolveString(id, prefix+"nam"); ok {
			p.Name = v
		}
		if v, ok := mods.ResolveString(id, prefix+"fil"); ok {
			p.Path = v
		}
		if v, ok := mods.ResolveString(id, prefix+"ptx"); ok {
			p.Pathing = v
		}
		if v, ok := findModification(mods, id, prefix+"ptx"); ok && v.Type != obj.ValueString {
			p.PathingKnown = false
		}
		if p.Kind == "destructible" {
			if v, ok := mods.ResolveString(id, "bptd"); ok {
				deathPath = v
			}
			if v, ok := findModification(mods, id, "bptd"); ok && v.Type != obj.ValueString {
				p.PathingKnown = false
			}
			if v, ok := findModification(mods, id, "bwal"); ok {
				p.WalkableKnown = v.Type == obj.ValueInt
				p.Walkable = v.Type == obj.ValueInt && v.Value != 0
				p.WalkableReason = ""
				if !p.WalkableKnown {
					p.WalkableReason = fmt.Sprintf("bwal覆盖类型%d不是整数", v.Type)
				}
			}
		}
		if v, ok := findModification(mods, id, prefix+"shd"); ok {
			if p.Kind == "doodad" {
				p.ShadowKnown = v.Type == obj.ValueInt
				p.ModelShadow = v.Type == obj.ValueInt && v.Value != 0
			} else if v.Type == obj.ValueString {
				p.Shadow = v.String
			} else {
				p.ShadowKnown = false
			}
		}
		if v, ok := mods.ResolveString(id, "btxf"); ok {
			p.TextureFile = v
		}
		if v, ok := mods.ResolveInt(id, "btxi"); ok && v >= 0 {
			p.TextureID = uint32(v)
		}
		// DoodadMetaData将defScale映射到ddes；destructible仍使用原bsca。
		scaleField := "ddes"
		if p.Kind == "destructible" {
			scaleField = "bsca"
		}
		if mod, ok := findModification(mods, id, scaleField); ok {
			if mod.Type == obj.ValueReal || mod.Type == obj.ValueUnreal {
				p.DefinitionScale = mod.Real
			} else if mod.Type == obj.ValueInt {
				p.DefinitionScale = float32(mod.Value)
			}
		}
	}
	var colorErr error
	p.DefinitionRGB, p.ColorSource, colorErr = definitionColor(row, mods, id, p.Kind, variation)
	if colorErr != nil {
		p.Error = colorErr.Error()
	}
	// 活/死寻路都属于派生闭包；先应用各自覆盖，再判断none，不让空覆盖留下旧贡献。
	if p.Kind == "destructible" && !nonePath(deathPath) {
		p.Pathing += "|" + deathPath
	}
	p.PathingAlive = row["pathtex"]
	if mods != nil {
		if v, ok := mods.ResolveString(id, prefix+"ptx"); ok {
			p.PathingAlive = v
		}
	}
	p.PathingDead = deathPath
	if strings.TrimSpace(p.Path) == "" || !finite(p.DefinitionScale) || p.DefinitionScale <= 0 || variation < 0 {
		p.Error = "对象模型/比例/变体定义无效"
	}
	return p
}

func findModification(t *obj.Table, id [4]byte, field string) (obj.Modification, bool) {
	seen := map[[4]byte]bool{}
	for !seen[id] {
		seen[id] = true
		e, ok := t.Find(id)
		if !ok {
			break
		}
		for _, m := range e.Mods {
			if m.FieldString() == field {
				return m, true
			}
		}
		if e.OldID == id {
			break
		}
		id = e.OldID
	}
	return obj.Modification{}, false
}
func finite(f float32) bool { return !math.IsNaN(float64(f)) && !math.IsInf(float64(f), 0) }

// ObjectFor消费文档权威运行角，再以P*W*P换到Kaiju Y-up；不重新解释作者冷角度。
// War3摆放世界矩阵为T*S*R：先绕Z转，再沿世界X/Y缩放，非等比缩放且非0/180度时与常规T*R*S不同。
// Game运行时slot6019（D041，90度，DOO缩放3.5/13）实测局部X→世界+Y×52、局部Y→世界-X×14，见work45附篇十§3.2。
func ObjectFor(p editdoc.Placement, profile Profile) render.Object {
	s, c := float32(math.Sin(float64(p.RuntimeAngle))), float32(math.Cos(float64(p.RuntimeAngle)))
	sx, sy, sz := p.Scale[0]*profile.DefinitionScale, p.Scale[1]*profile.DefinitionScale, p.Scale[2]*profile.DefinitionScale
	return render.Object{ID: render.ObjectID{Slot: p.Handle.Slot, Generation: p.Handle.Generation}, Asset: profile.Asset, ModelSourceKey: profile.ModelSourceKey, DoodadVisibility: true, Appearance: render.ModelAppearance{DefinitionRGB: profile.DefinitionRGB, Opacity: 255, EffectiveScale: [3]float32{sx, sy, sz}}, ShadowMask: placementShadow(p, profile), DeathAppearance: p.Life == 0, World: [16]float32{c * sx, 0, s * sy, 0, 0, sz, 0, 0, -s * sx, 0, c * sy, 0, p.Position[0], p.Position[2], p.Position[1], 1}}
}

func placementShadow(p editdoc.Placement, profile Profile) render.AssetKey {
	// 原getter在destructible且生命为0时返回空；作者byte本身不改写。
	if profile.Kind == "destructible" && p.Life != 0 {
		return profile.ShadowMask
	}
	return render.AssetKey{}
}

func sceneObjectFor(p editdoc.Placement, profile Profile) (render.Object, bool) {
	if profile.Ready && (p.Life != 0 || profile.HasDeath) {
		return ObjectFor(p, profile), true
	}
	shadow := placementShadow(p, profile)
	if shadow == (render.AssetKey{}) {
		return render.Object{}, false
	}
	// 只投影固定bitmap时不消费模型的零scale/材质等无关失败。
	return render.Object{ID: render.ObjectID{Slot: p.Handle.Slot, Generation: p.Handle.Generation}, ShadowOnly: true, ShadowMask: shadow, World: [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, p.Position[0], p.Position[2], p.Position[1], 1}}, true
}

func (p *Prepared) FindProfile(id [4]byte, variation int32) (Profile, bool) {
	for _, v := range p.Profiles {
		if v.TypeID == id && v.Variation == variation {
			return v, v.Ready
		}
	}
	return Profile{}, false
}
func aggregateUnsupported(input []Unsupported) []Unsupported {
	out := []Unsupported{}
	indices := map[string]int{}
	for _, v := range input {
		k := fmt.Sprintf("%s/%d/%s/%t", v.TypeID, v.Variation, v.Reason, v.MainMeshDisplayed)
		if n, ok := indices[k]; ok {
			out[n].Count += v.Count
		} else {
			indices[k] = len(out)
			out = append(out, v)
		}
	}
	return out
}
