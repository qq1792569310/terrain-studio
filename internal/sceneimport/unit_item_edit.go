package sceneimport

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/units"
	"terrainstudiokaijuv3/internal/war3/water"
)

// UnitSlotBase把单位作者槽映射到与DOO槽不相交的渲染ObjectID区间；DOO增删不影响单位身份。
const UnitSlotBase uint32 = 1 << 31

func unitRenderHandle(h editdoc.Handle) editdoc.Handle {
	return editdoc.Handle{Slot: UnitSlotBase + h.Slot, Generation: h.Generation}
}

// UnitRenderID 给出单位作者句柄对应的渲染对象身份。
func UnitRenderID(h editdoc.Handle) render.ObjectID {
	return render.ObjectID{Slot: UnitSlotBase + h.Slot, Generation: h.Generation}
}

type unitItemTables struct {
	i                          *importer
	unitData, unitUI, itemData *slk.Table
	uMods, tMods               *obj.Table
	funcs                      ini
	resolver                   *groundImageResolver
	releases                   []func()
}

func (t *unitItemTables) release() {
	for _, done := range t.releases {
		done()
	}
}

// 冷建与按需准备共用同一组定义表；表正文只在本次调用期间持有。
func (i *importer) loadUnitItemTables(lut [4][256][4]byte) (*unitItemTables, error) {
	t := &unitItemTables{i: i, funcs: ini{}}
	reader := i.doc.(interface {
		OriginalMemberSize(string) (uint64, error)
	})
	readTable := func(name string) (*slk.Table, error) {
		data, done, e := i.modelRead(name)
		if errors.Is(e, ErrMissing) {
			return nil, nil
		}
		if e != nil {
			return nil, e
		}
		defer done()
		hold, e := i.modelBank().hold("workspace", uint64(len(data))*24+4096)
		if e != nil {
			return nil, e
		}
		t.releases = append(t.releases, hold)
		return slk.Parse(data)
	}
	readMods := func(name string) (*obj.Table, error) {
		size, e := reader.OriginalMemberSize(name)
		if errors.Is(e, editdoc.ErrMemberNotFound) {
			return nil, nil
		}
		if e != nil {
			return nil, e
		}
		hold, e := i.modelBank().hold("workspace", size*8+4096)
		if e != nil {
			return nil, e
		}
		t.releases = append(t.releases, hold)
		return i.objects(name, false)
	}
	var err error
	fail := func(e error) (*unitItemTables, error) { t.release(); return nil, e }
	if t.unitData, err = readTable(`Units\UnitData.slk`); err != nil {
		return fail(err)
	}
	if t.unitUI, err = readTable(`Units\UnitUI.slk`); err != nil {
		return fail(err)
	}
	if t.itemData, err = readTable(`Units\ItemData.slk`); err != nil {
		return fail(err)
	}
	if t.uMods, err = readMods("war3map.w3u"); err != nil {
		return fail(err)
	}
	if t.tMods, err = readMods("war3map.w3t"); err != nil {
		return fail(err)
	}
	for _, race := range []string{"Campaign", "Human", "Neutral", "NightElf", "Orc", "Undead"} {
		name := `Units\` + race + `UnitFunc.txt`
		data, done, e := i.modelRead(name)
		if errors.Is(e, ErrMissing) {
			continue
		}
		if e != nil {
			return fail(e)
		}
		hold, e := i.modelBank().hold("workspace", uint64(len(data))*16+4096)
		if e != nil {
			done()
			return fail(e)
		}
		t.releases = append(t.releases, hold)
		// 本producer只消费动作属性；stock UI键允许重复，不交给通用严格解析器。
		var selected strings.Builder
		for _, rawLine := range strings.Split(strings.TrimPrefix(string(data), "\ufeff"), "\n") {
			line := strings.TrimSpace(rawLine)
			key, _, assignment := strings.Cut(line, "=")
			if strings.HasPrefix(line, "[") || assignment && strings.EqualFold(strings.TrimSpace(key), "animProps") {
				selected.WriteString(line)
				selected.WriteByte('\n')
			}
		}
		profile, e := parseINI([]byte(selected.String()))
		done()
		if e != nil {
			return fail(fmt.Errorf("%s：%w", name, e))
		}
		mergeINI(t.funcs, profile)
	}
	if t.resolver, err = i.newGroundImageResolver(readTable, t.unitUI, t.uMods, lut); err != nil {
		return fail(fmt.Errorf("对象影子／ubersplat资源：%w", err))
	}
	return t, nil
}

// 类型级解析不含实例玩家／自定义色；有效队色另按实例计算。
func (t *unitItemTables) resolveType(id [4]byte) *UnitItemType {
	entry, path, err := resolveUnitItem(units.Placement{TypeID: id, Owner: -1, CustomColor: -1}, t.unitData, t.unitUI, t.itemData, t.uMods, t.tMods, t.funcs)
	x := &UnitItemType{Entry: entry, Path: strings.Clone(path), CustomColor: -1, Models: map[uint8]UnitItemModel{}}
	if err != nil {
		x.Error = err.Error()
	}
	if entry.TeamColorSource == "类型customTeamColor／teamColor" {
		x.CustomColor = int(entry.TeamColor)
	}
	x.Entry.MoveType, x.Entry.AnimProps, x.Entry.Reason = strings.Clone(entry.MoveType), strings.Clone(entry.AnimProps), strings.Clone(entry.Reason)
	if x.Error != "" {
		x.Entry.Reason = x.Error
	}
	return x
}

// 只加载一个有效色的主模型；失败原因记在该色，不另造替身。
func (t *unitItemTables) ensure(x *UnitItemType, color uint8) {
	if _, done := x.Models[color]; done || x.Error != "" || x.Entry.Kind != UnitItemUnit && x.Entry.Kind != UnitItemGroundItem {
		return
	}
	profile := Profile{Path: x.Path, DefinitionScale: x.Entry.DefinitionScale, DefinitionRGB: x.Entry.DefinitionRGB, teamColorKnown: true, teamColor: color}
	model, _, err := t.i.modelRequestDomain(&profile, true, mdx.ClassicMaterialGameD3D9, true, modelDispatchSelectedExtension)
	if err != nil {
		x.Models[color] = UnitItemModel{Error: err.Error()}
		return
	}
	t.i.registerModel(model)
	x.Models[color] = UnitItemModel{Asset: model.Key, Source: model.SourceKey, HasDeath: modelHasDeath(model)}
}

// 影子／ubersplat模板与玩家无关，首个Ready实例时解析一次。
func (t *unitItemTables) images(x *UnitItemType, id [4]byte) {
	saved := t.resolver.entries
	t.resolver.entries = nil
	t.resolver.resolve(0, UnitItemEntry{Kind: x.Entry.Kind}, units.Placement{TypeID: id, HitPoints: -1})
	x.Images, x.ImagesKnown = t.resolver.entries, true
	t.resolver.entries = saved
}

func (t *unitItemTables) catalog() []ObjectCatalogEntry {
	ids := map[[4]byte]bool{}
	for _, table := range []*slk.Table{t.unitData, t.itemData} {
		if table != nil {
			for name := range table.ByID {
				if len(name) == 4 {
					ids[[4]byte([]byte(name))] = true
				}
			}
		}
	}
	for _, table := range []*obj.Table{t.uMods, t.tMods} {
		if table != nil {
			for _, entry := range table.Entries {
				id := entry.NewID
				if id == ([4]byte{}) {
					id = entry.OldID
				}
				ids[id] = true
			}
		}
	}
	out := make([]ObjectCatalogEntry, 0, len(ids))
	for id := range ids {
		if s := string(id[:]); s == "sloc" || s == "uDNR" || s == "bDNR" || s == "iDNR" {
			continue
		}
		_, inUnit := t.uMods.Find(id)
		_, inItem := t.tMods.Find(id)
		if !inUnit && !inItem {
			inUnit = t.unitData != nil && t.unitData.Has(string(id[:]))
			inItem = t.itemData != nil && t.itemData.Has(string(id[:]))
		}
		if inUnit == inItem {
			continue
		}
		mods, table, kind, field := t.uMods, t.unitUI, "unit", "unam"
		if inItem {
			mods, table, kind, field = t.tMods, t.itemData, "item", "inam"
		}
		base := mods.BaseID(id)
		entry := ObjectCatalogEntry{TypeID: id, Kind: kind, Variations: 1}
		if table != nil {
			entry.Name = table.Row(string(base[:]))["name"]
		}
		if name, ok := mods.ResolveString(id, field); ok {
			entry.Name = name
		}
		entry.Name = strings.Clone(entry.Name)
		out = append(out, entry)
	}
	sort.Slice(out, func(a, b int) bool { return string(out[a].TypeID[:]) < string(out[b].TypeID[:]) })
	return out
}

// 有效色：摆放CustomColor0..11，其次类型customTeamColor，再次玩家0..11，否则中立12；物品固定中立。
func unitItemColor(x *UnitItemType, v units.Placement) uint8 {
	if x.Error != "" || x.Entry.Kind != UnitItemUnit {
		return x.Entry.TeamColor
	}
	switch {
	case v.CustomColor >= 0 && v.CustomColor <= 11:
		return uint8(v.CustomColor)
	case x.CustomColor >= 0:
		return uint8(x.CustomColor)
	case v.Owner >= 0 && v.Owner <= 11:
		return uint8(v.Owner)
	}
	return 12
}

// UnitItemEntryFor 是纯函数：只读冻结类型缓存，未准备的有效色返回未Ready及原因。
func UnitItemEntryFor(x *UnitItemType, v units.Placement) UnitItemEntry {
	e := x.Entry
	if x.Error == "" && e.Kind == UnitItemUnit {
		e.TeamColor = unitItemColor(x, v)
		switch {
		case v.CustomColor >= 0 && v.CustomColor <= 11:
			e.TeamColorSource = "摆放CustomColor"
		case x.CustomColor >= 0:
			e.TeamColorSource = "类型customTeamColor／teamColor"
		case v.Owner >= 0 && v.Owner <= 11:
			e.TeamColorSource = "归属玩家默认色"
		default:
			e.TeamColorSource = "中立固定预览色12"
		}
	}
	if x.Error != "" || e.Kind != UnitItemUnit && e.Kind != UnitItemGroundItem {
		return e
	}
	m, ok := x.Models[e.TeamColor]
	switch {
	case !ok:
		e.Reason = fmt.Sprintf("类型%s队色%d未准备，需先profile.prepare", v.TypeID, e.TeamColor)
	case m.Error != "":
		e.Reason = m.Error
	default:
		e.Asset, e.ModelSourceKey, e.HasDeath, e.Ready = m.Asset, m.Source, m.HasDeath, true
	}
	return e
}

// HP0单位按V3政策视为已死亡，不留影子／ubersplat；地上物品不读HP。
func unitItemImages(x *UnitItemType, e UnitItemEntry, v units.Placement, slot uint32) []GroundImageEntry {
	if !e.Ready || e.Kind == UnitItemUnit && v.HitPoints == 0 {
		return nil
	}
	out := make([]GroundImageEntry, len(x.Images))
	for n, image := range x.Images {
		image.Ordinal = slot
		out[n] = image
	}
	return out
}

func groundImageRecords(p *Prepared, e GroundImageEntry, v units.Placement, owner render.ObjectID) []render.GroundImage {
	origin := [2]float32{p.Terrain.CenterX, p.Terrain.CenterY}
	if p.Cliffs != nil && p.Cliffs.State != nil {
		origin = [2]float32(p.Cliffs.State.Layout().Info().NativeOrigin)
	}
	image := render.GroundImage{Kind: render.GroundImageShadow, Owner: owner, Texture: e.Texture, Min: [2]float32{v.X - e.Offset[0], v.Y - e.Offset[1]}, Size: e.Size, Color: e.Color, Additive: e.Additive}
	if e.Source == GroundImageUberSplat {
		image.Kind = render.GroundImageSplat
	}
	if e.Source == GroundImageBuildingShadow {
		// 同固定bshd的_ftol量化：anchor texel落在trunc((pos−原点)/32)。
		for axis, value := range [2]float32{v.X, v.Y} {
			texel := math.Trunc((float64(value) - float64(origin[axis])) / 32)
			image.Min[axis] = float32(float64(origin[axis]) + (texel-float64(e.Anchor[axis]))*32)
		}
	}
	out := []render.GroundImage{image}
	if e.OnWater {
		// 原第二张：同名、同wh／xy、同位置，随后sub_6F76F4E0(1)置0x200与0x400（两参取1为V3读法，待原生证）。
		image.AboveWater, image.WaterAlpha = true, true
		out = append(out, image)
	}
	return out
}

// UnitItemEditObject 为作者新增／修改的实例按当前镜像派生显示对象与贴地图；不I/O、不改目录。
func UnitItemEditObject(p *Prepared, h editdoc.Handle, v units.Placement, surface *cliff.State, view water.GroundView) (render.Object, UnitItemEntry, []render.GroundImage, error) {
	x := p.UnitItems.Types[v.TypeID]
	if x == nil {
		return render.Object{}, UnitItemEntry{}, nil, nil
	}
	e := UnitItemEntryFor(x, v)
	if !e.Ready {
		return render.Object{}, e, nil, nil
	}
	id := UnitRenderID(h)
	o, _, err := unitItemObject(p, v, e, id, surface, view)
	if err != nil {
		return render.Object{}, e, nil, err
	}
	var images []render.GroundImage
	for _, image := range unitItemImages(x, e, v, h.Slot) {
		if image.Reason == "" {
			images = append(images, groundImageRecords(p, image, v, id)...)
		}
	}
	return o, e, images, nil
}

// PublishUnitItem 只在owner成功Apply后发布一条单位镜像；object为本次已接纳的显示正文。
func PublishUnitItem(p *Prepared, h editdoc.Handle, v units.Placement, present bool, object render.Object) {
	c, slot := p.UnitItems, int(h.Slot)
	for len(c.Entries) <= slot {
		c.Entries = append(c.Entries, UnitItemEntry{})
		c.Handles = append(c.Handles, editdoc.Handle{})
		c.File.Placements = append(c.File.Placements, units.Placement{Ordinal: uint32(len(c.File.Placements))})
		p.UnitItemObjects = append(p.UnitItemObjects, render.Object{})
	}
	kept := c.GroundImages[:0:0]
	for _, image := range c.GroundImages {
		if image.Ordinal != uint32(slot) {
			kept = append(kept, image)
		}
	}
	cells := c.Cells[:0:0]
	for _, cell := range c.Cells {
		if cell.Ordinal != uint32(slot) {
			cells = append(cells, cell)
		}
	}
	c.GroundImages, c.Cells = kept, cells
	v.Ordinal = uint32(slot)
	c.File.Placements[slot], c.Handles[slot], c.Entries[slot], p.UnitItemObjects[slot] = v, editdoc.Handle{}, UnitItemEntry{}, render.Object{}
	if !present {
		c.File.Placements[slot] = units.Placement{Ordinal: uint32(slot)}
		return
	}
	x := c.Types[v.TypeID]
	c.Handles[slot] = unitRenderHandle(h)
	if x == nil {
		return
	}
	e := UnitItemEntryFor(x, v)
	c.Entries[slot] = e
	if !e.Ready {
		return
	}
	p.UnitItemObjects[slot] = object
	c.GroundImages = append(c.GroundImages, unitItemImages(x, e, v, uint32(slot))...)
	if cell, ok := unitItemCell(p, v.X, v.Y); ok {
		at := sort.Search(len(c.Cells), func(n int) bool {
			return c.Cells[n].Cell > cell || c.Cells[n].Cell == cell && c.Cells[n].Ordinal > uint32(slot)
		})
		c.Cells = append(c.Cells, UnitItemCellEntry{})
		copy(c.Cells[at+1:], c.Cells[at:])
		c.Cells[at] = UnitItemCellEntry{cell, uint32(slot)}
	}
}

// UnitItemTypeReady 供作者门预检：类型与该实例有效色已准备时才放行。
func UnitItemTypeReady(p *Prepared, v units.Placement) (UnitItemEntry, bool) {
	if p == nil || p.UnitItems == nil || p.UnitItems.Types[v.TypeID] == nil {
		return UnitItemEntry{Reason: fmt.Sprintf("类型%s未准备，需先profile.prepare", v.TypeID)}, false
	}
	e := UnitItemEntryFor(p.UnitItems.Types[v.TypeID], v)
	return e, e.Ready
}

// PrepareUnitType 只准备一个单位／物品类型在一个有效色的模型、纹理、队色与影子模板；
// 候选只携新类型缓存，宿主接纳时在owner上与当前作者镜像合并，不重建场景。
func PrepareUnitType(ctx context.Context, doc *editdoc.Document, previous *Prepared, id [4]byte, owner int32, credit ...ModelPreparationCredit) (*Prepared, error) {
	if doc == nil || previous == nil || previous.UnitItems == nil {
		return nil, errors.New("单位类型准备缺少当前资源目录")
	}
	state := doc.State()
	if state.Closed || state.DocID != previous.Scene.DocID {
		return nil, errors.New("单位类型准备不是当前Doc")
	}
	probe := units.Placement{TypeID: id, Owner: owner, CustomColor: -1}
	old := previous.UnitItems.Types[id]
	if old != nil {
		if old.Error != "" {
			return nil, fmt.Errorf("%w：单位类型%s：%s", editdoc.ErrUnsupported, id, old.Error)
		}
		if _, ok := old.Models[unitItemColor(old, probe)]; ok && old.ImagesKnown {
			return previous, nil
		}
	}
	bank, err := modelCredit(credit)
	if err != nil {
		return nil, err
	}
	shared, err := bank.inheritModelColdReceipt(previous)
	if err != nil {
		return nil, err
	}
	if bank.credit != nil {
		bank.credit = profilePreparationCredit{owner: bank.credit, shared: shared}
	}
	base := ModelPreparationCost{RetainedBytes: shared}
	if err = bank.set(base); err != nil {
		return nil, err
	}
	accepted := false
	defer func() {
		if !accepted {
			bank.restore(base)
		}
	}()
	game, err := gamedata.Open(previous.GameDir)
	if err != nil {
		return nil, err
	}
	defer game.Close()
	i := &importer{ctx: ctx, doc: doc, game: game, editorProfile: previous.EditorProfile, modelBudget: bank,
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
	tables, err := i.loadUnitItemTables(previous.Scene.Shade.LUT)
	if err != nil {
		return nil, err
	}
	defer tables.release()
	var x *UnitItemType
	if old != nil {
		copied := *old
		copied.Models = make(map[uint8]UnitItemModel, len(old.Models)+1)
		for color, model := range old.Models {
			copied.Models[color] = model
		}
		x = &copied
	} else {
		x = tables.resolveType(id)
	}
	if x.Error != "" || x.Entry.Kind != UnitItemUnit && x.Entry.Kind != UnitItemGroundItem {
		return nil, fmt.Errorf("%w：单位类型%s不可放置：%s", editdoc.ErrUnsupported, id, x.Error+x.Entry.Reason)
	}
	color := unitItemColor(x, probe)
	tables.ensure(x, color)
	if m := x.Models[color]; m.Error != "" {
		return nil, fmt.Errorf("单位类型%s队色%d模型：%s", id, color, m.Error)
	}
	if !x.ImagesKnown {
		tables.images(x, id)
	}
	next := *previous
	next.Scene.Revision = state.Revision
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
	types := make(map[[4]byte]*UnitItemType, len(previous.UnitItems.Types)+1)
	for key, value := range previous.UnitItems.Types {
		types[key] = value
	}
	types[id] = x
	// 只带冻结类型缓存；作者镜像由宿主在owner上沿当前目录合并。
	next.UnitItems = &UnitItemCatalog{Types: types, TypeCatalog: previous.UnitItems.TypeCatalog, Sources: i.sourceList()}
	next.Sources = i.sourceList()
	i.classicTextureCache = nil
	if err = i.freezeModelColdReceipt(&next); err != nil {
		return nil, err
	}
	next.Scene = render.TakeSceneModelTextures(next.Scene)
	accepted = true
	return &next, nil
}
