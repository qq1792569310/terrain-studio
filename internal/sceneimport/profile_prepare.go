package sceneimport

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/slk"
)

type ordinaryDefinitions struct {
	doodads, destructs *slk.Table
	dmods, bmods       *obj.Table
}

func (i *importer) ordinaryDefinitions() (ordinaryDefinitions, error) {
	// 只在准备时解析四个定义成员，不为偶发的对象准备常驻完整表。
	doodads, e1 := i.table("Doodads\\Doodads.slk")
	destructs, e2 := i.table("Units\\DestructableData.slk")
	dmods, e3 := i.objects("war3map.w3d", true)
	bmods, e4 := i.objects("war3map.w3b", false)
	if e3 != nil || e4 != nil {
		return ordinaryDefinitions{}, fmt.Errorf("物编表无效：%w", errors.Join(e3, e4))
	}
	if e1 != nil && !errors.Is(e1, ErrMissing) || e2 != nil && !errors.Is(e2, ErrMissing) || e1 != nil && e2 != nil {
		return ordinaryDefinitions{}, fmt.Errorf("对象定义不可读：%w", errors.Join(e1, e2))
	}
	return ordinaryDefinitions{doodads, destructs, dmods, bmods}, nil
}

// PrepareProfile只准备一个类型／变体的直接依赖；宿主在owner捕获previous浅快照并在接纳时重基动态镜像。
// 已有profile原体返回；失败候选不修改旧目录、规则或收据。
func PrepareProfile(ctx context.Context, doc *editdoc.Document, previous *Prepared, id [4]byte, variation int32) (*Prepared, error) {
	return PrepareProfileOwner(ctx, doc, previous, id, variation, nil)
}

// PrepareProfileOwner在目录Kind为unit/item时转到单位类型准备；owner只对单位有效色有意义。
func PrepareProfileOwner(ctx context.Context, doc *editdoc.Document, previous *Prepared, id [4]byte, variation int32, owner *int32) (*Prepared, error) {
	if doc == nil || previous == nil || previous.Manifest == nil {
		return nil, errors.New("对象按需准备缺少原资源与能力清单")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	state := doc.State()
	if state.Closed || state.DocID != previous.Scene.DocID || state.DocID != previous.Manifest.docID {
		return nil, errors.New("对象按需准备不是当前Doc")
	}
	for _, profile := range previous.Profiles {
		if profile.TypeID == id && profile.Variation == variation {
			return previous, nil
		}
	}
	index := sort.Search(len(previous.ObjectCatalog), func(n int) bool { return string(previous.ObjectCatalog[n].TypeID[:]) >= string(id[:]) })
	if index == len(previous.ObjectCatalog) || previous.ObjectCatalog[index].TypeID != id || variation < 0 || variation >= previous.ObjectCatalog[index].Variations {
		return nil, fmt.Errorf("%w：对象%s/%d不在可准备类型或变体范围", editdoc.ErrUnsupported, id, variation)
	}
	if kind := previous.ObjectCatalog[index].Kind; kind == "unit" || kind == "item" {
		color := int32(12)
		if owner != nil {
			color = *owner
		}
		return PrepareUnitType(ctx, doc, previous, id, color)
	}
	if owner != nil {
		return nil, fmt.Errorf("%w：Owner只适用于单位／物品类型", editdoc.ErrInvalidEdit)
	}
	game, err := gamedata.Open(previous.GameDir)
	if err != nil {
		return nil, err
	}
	defer game.Close()
	i := newProfileImporter(ctx, doc, game, previous)
	tables, err := i.ordinaryDefinitions()
	if err != nil {
		return nil, err
	}
	profile := resolveProfile(id, variation, tables.doodads, tables.destructs, tables.dmods, tables.bmods)
	return i.prepareProfile(previous, profile, state.Revision)
}

func newProfileImporter(ctx context.Context, doc *editdoc.Document, game *gamedata.Client, previous *Prepared) *importer {
	i := &importer{ctx: ctx, author: doc, doc: doc.ResourceView(), game: game, editorProfile: previous.EditorProfile, memo: previous.memo.clone(),
		textures: map[render.AssetKey]render.TextureAsset{}, models: map[modelIdentity]render.ModelAsset{},
		modelCache: map[string]render.ModelAsset{}, textureCache: map[string]render.AssetKey{}, sources: map[string]ResourceSource{}}
	for _, texture := range previous.Scene.Textures {
		i.textures[texture.Key] = texture
	}
	for _, model := range previous.Scene.Models {
		i.registerModel(model)
	}
	for _, source := range previous.Sources {
		i.sources[normalizedResource(source.Path)] = source
	}
	return i
}

func (i *importer) prepareProfile(previous *Prepared, profile Profile, revision uint64) (*Prepared, error) {
	id, variation := profile.TypeID, profile.Variation
	if profile.Error != "" {
		return nil, fmt.Errorf("对象%s/%d：%s", id, variation, profile.Error)
	}
	// 只留下目标元数据，不能让字符串切片使本次四张临时表继续常驻。
	profile.Name, profile.Path, profile.TextureFile = strings.Clone(profile.Name), strings.Clone(profile.Path), strings.Clone(profile.TextureFile)
	profile.Pathing, profile.PathingAlive, profile.PathingDead = strings.Clone(profile.Pathing), strings.Clone(profile.PathingAlive), strings.Clone(profile.PathingDead)
	profile.Shadow = strings.Clone(profile.Shadow)
	model, err := i.model(&profile)
	if err != nil {
		return nil, err
	}
	profile.Asset, profile.ModelSourceKey, profile.Ready = model.Key, model.SourceKey, true
	profile.HasDeath = modelHasDeath(model)
	profile.ConsumerReason = i.modelConsumer[modelConsumerKey(profile)]
	rule, mask, err := i.prepareProfileR2(&profile)
	if err != nil {
		return nil, err
	}
	if !profile.Editable {
		return nil, fmt.Errorf("%w：对象%s/%d %s", editdoc.ErrUnsupported, id, variation, profile.EditReason)
	}
	i.registerModel(model)
	next := *previous
	next.Scene.Revision = revision
	next.Scene.Models = make([]render.ModelAsset, 0, len(i.modelOrder))
	for _, identity := range i.modelOrder {
		next.Scene.Models = append(next.Scene.Models, i.models[identity])
	}
	next.Scene.Textures = make([]render.TextureAsset, 0, len(i.textures))
	for _, texture := range i.textures {
		next.Scene.Textures = append(next.Scene.Textures, texture)
	}
	sort.Slice(next.Scene.Textures, func(a, b int) bool {
		return string(next.Scene.Textures[a].Key[:]) < string(next.Scene.Textures[b].Key[:])
	})
	if mask != nil {
		known := false
		for _, old := range previous.Scene.ShadowMasks {
			known = known || old.Key == mask.Key
		}
		if !known {
			next.Scene.ShadowMasks = append(append([]render.FixedShadowMask(nil), previous.Scene.ShadowMasks...), *mask)
		}
	}
	next.Profiles = append(append([]Profile(nil), previous.Profiles...), profile)
	sortProfiles(next.Profiles)
	next.PathingRules.Revision = revision
	next.PathingRules.Placements = append(append([]editdoc.PlacementPathingRule(nil), previous.PathingRules.Placements...), rule)
	next.Manifest = previous.Manifest.withProfile(profile)
	next.Sources = i.sourceList()
	i.classicTextureCache = nil
	next.Scene = render.TakeSceneModelTextures(next.Scene)
	return &next, nil
}

func sortProfiles(profiles []Profile) {
	sort.Slice(profiles, func(a, b int) bool {
		if profiles[a].TypeID != profiles[b].TypeID {
			return string(profiles[a].TypeID[:]) < string(profiles[b].TypeID[:])
		}
		return profiles[a].Variation < profiles[b].Variation
	})
}
