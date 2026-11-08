package sceneimport

import (
	"context"
	"fmt"
	"sort"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/obj"
)

// 只索引本次新增的冻结资源；正文由Prepared.Scene和Sources统一持有。
type importedProfile struct {
	profile  Profile
	models   []modelIdentity
	textures []render.AssetKey
	sources  []string
}

func cacheImportedProfile(previous, next *Prepared, profile Profile) importedProfile {
	out := importedProfile{profile: profile}
	for _, m := range next.Scene.Models[len(previous.Scene.Models):] {
		out.models = append(out.models, modelIdentity{m.Key, m.SourceKey})
	}
	textures := make(map[render.AssetKey]bool, len(previous.Scene.Textures))
	for _, old := range previous.Scene.Textures {
		textures[old.Key] = true
	}
	for _, asset := range next.Scene.Textures {
		if !textures[asset.Key] {
			out.textures = append(out.textures, asset.Key)
		}
	}
	sources := make(map[string]bool, len(previous.Sources)+2)
	for _, old := range previous.Sources {
		sources[old.Path] = true
	}
	// 物编是当前有效目录，不属于可脱离历史保活的模型来源。
	sources["war3map.w3d"], sources["war3map.w3b"] = true, true
	for _, source := range next.Sources {
		if !sources[source.Path] {
			out.sources = append(out.sources, source.Path)
		}
	}
	return out
}

func importedCatalogEntry(profile Profile) ObjectCatalogEntry {
	return ObjectCatalogEntry{TypeID: profile.TypeID, Name: profile.Name, Kind: profile.Kind, Variations: 1}
}

// RefreshImportedProfiles以当前有效物编选择可放类型，重用本Doc已经验证的导入资源。
// 模型、纹理、固定影子和寻路规则留在资源缓存中，Redo无需再次读取外部目录。
func RefreshImportedProfiles(ctx context.Context, doc *editdoc.Document, previous *Prepared) (*Prepared, error) {
	if doc == nil || previous == nil || previous.Manifest == nil {
		return nil, fmt.Errorf("导入历史刷新缺少当前Doc资源")
	}
	state := doc.State()
	if state.Closed || state.DocID != previous.Scene.DocID || state.DocID != previous.Manifest.docID {
		return nil, fmt.Errorf("导入历史刷新不是当前Doc")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(previous.imported) == 0 {
		return previous, nil
	}
	i := &importer{doc: doc.ResourceView(), sources: make(map[string]ResourceSource, len(previous.Sources))}
	for _, source := range previous.Sources {
		i.sources[source.Path] = source
	}
	tables := map[string]*obj.Table{}
	active := make(map[[4]byte]Profile, len(previous.imported))
	for id, cached := range previous.imported {
		kind := cached.profile.Kind
		table, read := tables[kind]
		if !read {
			member, leveled := "war3map.w3d", true
			if kind == "destructible" {
				member, leveled = "war3map.w3b", false
			}
			delete(i.sources, member)
			var err error
			table, err = i.objects(member, leveled)
			if err != nil {
				return nil, err
			}
			tables[kind] = table
		}
		if entry, found := table.Find(id); found && entry.Block == obj.CustomBlock && entry.NewID == id {
			active[id] = cached.profile
		}
	}
	next := *previous
	next.Scene.Revision = state.Revision
	next.PathingRules.Revision = state.Revision
	next.Sources = i.sourceList()
	next.ObjectCatalog = make([]ObjectCatalogEntry, 0, len(previous.ObjectCatalog)+len(active))
	for _, entry := range previous.ObjectCatalog {
		if _, imported := previous.imported[entry.TypeID]; !imported {
			next.ObjectCatalog = append(next.ObjectCatalog, entry)
		}
	}
	next.Profiles = make([]Profile, 0, len(previous.Profiles)+len(active))
	for _, profile := range previous.Profiles {
		if _, imported := previous.imported[profile.TypeID]; !imported {
			next.Profiles = append(next.Profiles, profile)
		}
	}
	manifest := *previous.Manifest
	manifest.profiles = cloneMap(previous.Manifest.profiles)
	for id := range previous.imported {
		key := profileKey{ID: id}
		if old, exists := manifest.profiles[key]; exists {
			delete(manifest.profiles, key)
			if old.Editable {
				manifest.stats.EditableProfiles--
			}
		}
	}
	for id, profile := range active {
		next.Profiles = append(next.Profiles, profile)
		next.ObjectCatalog = append(next.ObjectCatalog, importedCatalogEntry(profile))
		manifest.profiles[profileKey{ID: id}] = profile
		if profile.Editable {
			manifest.stats.EditableProfiles++
		}
	}
	manifest.stats.TotalProfiles = len(manifest.profiles)
	next.Manifest = &manifest
	sortProfiles(next.Profiles)
	sortObjectCatalog(next.ObjectCatalog)
	return &next, nil
}

// 常规来源仍由冷恢复验证。只有有效物编中已撤销的本会话导入可以补回私有缓存。
func retainInactiveImports(previous, fresh *Prepared) error {
	if len(previous.imported) == 0 {
		return nil
	}
	if previous.Scene.DocID != fresh.Scene.DocID {
		return fmt.Errorf("同Doc导入缓存不能用于其它文档")
	}
	freshTypes := make(map[[4]byte]bool, len(fresh.ObjectCatalog))
	for _, entry := range fresh.ObjectCatalog {
		freshTypes[entry.TypeID] = true
	}
	inactive := map[[4]byte]bool{}
	models := map[modelIdentity]bool{}
	textures := map[render.AssetKey]bool{}
	shadows := map[render.AssetKey]bool{}
	sources := map[string]bool{}
	for id, cached := range previous.imported {
		_, active := previous.Manifest.profiles[profileKey{ID: id}]
		if active != freshTypes[id] {
			return fmt.Errorf("同Doc恢复导入类型%s当前资格改变", id)
		}
		if active {
			continue
		}
		inactive[id] = true
		for _, model := range cached.models {
			models[model] = true
		}
		for _, texture := range cached.textures {
			textures[texture] = true
		}
		for _, source := range cached.sources {
			sources[source] = true
		}
		if cached.profile.ShadowMask != (render.AssetKey{}) {
			shadows[cached.profile.ShadowMask] = true
		}
	}
	fresh.imported = previous.imported
	if len(inactive) == 0 {
		return nil
	}
	for _, model := range fresh.Scene.Models {
		delete(models, modelIdentity{model.Key, model.SourceKey})
	}
	for _, profile := range previous.Profiles {
		if profile.Ready && models[modelIdentity{profile.Asset, profile.ModelSourceKey}] {
			return fmt.Errorf("同Doc恢复当前对象%s/%d的模型来源改变", profile.TypeID, profile.Variation)
		}
	}
	for _, model := range previous.Scene.Models {
		if models[modelIdentity{model.Key, model.SourceKey}] {
			fresh.Scene.Models = append(fresh.Scene.Models, model)
		}
	}
	for _, asset := range fresh.Scene.Textures {
		delete(textures, asset.Key)
	}
	for _, asset := range previous.Scene.Textures {
		if textures[asset.Key] {
			fresh.Scene.Textures = append(fresh.Scene.Textures, asset)
		}
	}
	sort.Slice(fresh.Scene.Textures, func(a, b int) bool {
		return string(fresh.Scene.Textures[a].Key[:]) < string(fresh.Scene.Textures[b].Key[:])
	})
	for _, mask := range fresh.Scene.ShadowMasks {
		delete(shadows, mask.Key)
	}
	for _, mask := range previous.Scene.ShadowMasks {
		if shadows[mask.Key] {
			fresh.Scene.ShadowMasks = append(fresh.Scene.ShadowMasks, mask)
		}
	}
	for _, rule := range previous.PathingRules.Placements {
		if inactive[rule.TypeID] {
			fresh.PathingRules.Placements = append(fresh.PathingRules.Placements, rule)
		}
	}
	for _, source := range fresh.Sources {
		delete(sources, source.Path)
	}
	for _, source := range previous.Sources {
		if sources[source.Path] {
			fresh.Sources = append(fresh.Sources, source)
		}
	}
	sort.Slice(fresh.Sources, func(a, b int) bool { return fresh.Sources[a].Path < fresh.Sources[b].Path })
	return nil
}
