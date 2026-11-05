package sceneimport

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"unsafe"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/units"
	"terrainstudiokaijuv3/internal/war3/water"
)

type UnitItemKind uint8

const (
	UnitItemUnknown UnitItemKind = iota
	UnitItemUnit
	UnitItemGroundItem
	UnitItemMarker
)

type UnitItemEntry struct {
	Kind                    UnitItemKind
	Ready                   bool
	Asset                   render.AssetKey
	ModelSourceKey          render.LogicalSourceKey
	DefinitionRGB           [3]byte
	DefinitionScale         float32
	MoveType, AnimProps     string
	MoveHeight, MoveFloor   float32
	TeamColor               uint8
	TeamColorSource, Reason string
	// 模型有已编译Death类序列（与R82同一选序）；HP0条目据此以死亡外观锁在该序列末帧。
	HasDeath bool
}

type UnitItemCellEntry struct {
	Cell    cliff.CellID
	Ordinal uint32
}

// UnitItemCatalog按Document单位槽索引（ordinal即槽号）：File/Handles/Entries/Cells/GroundImages是
// 当前作者镜像，只在owner成功Apply后发布；已删槽保持零值。Types/TypeCatalog/Sources是冻结类型缓存，
// 同Doc暖恢复共享，按需准备只复制追加。Handles为渲染ObjectID空间（UnitSlotBase+槽）。
type UnitItemCatalog struct {
	File    *units.File
	Handles []editdoc.Handle
	Entries []UnitItemEntry
	Cells   []UnitItemCellEntry
	Sources []ResourceSource
	// 对象影子／ubersplat目录，按槽冷建序；热增删按owner整组追加／退休。
	GroundImages []GroundImageEntry
	Types        map[[4]byte]*UnitItemType
	TypeCatalog  []ObjectCatalogEntry
}

// UnitItemType是类型级冻结解析：队色模型按有效色懒准备，Images为该类型影子／ubersplat模板。
type UnitItemType struct {
	Entry       UnitItemEntry
	Error       string
	Path        string
	CustomColor int
	Models      map[uint8]UnitItemModel
	Images      []GroundImageEntry
	ImagesKnown bool
}

type UnitItemModel struct {
	Asset    render.AssetKey
	Source   render.LogicalSourceKey
	HasDeath bool
	Error    string
}

// 只比较冻结类型缓存与来源；作者镜像另由恢复尾核对World与目录长度。
func sameUnitItems(a, b *UnitItemCatalog) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return reflect.DeepEqual(a.Types, b.Types) && reflect.DeepEqual(a.Sources, b.Sources)
}

func (i *importer) prepareUnitItems(p, previous *Prepared) error {
	reader, ok := i.doc.(interface {
		ReadUnitTable(string, uint64) (editdoc.UnitTable, error)
	})
	if !ok {
		return errors.New("单位准备缺少作者目录能力")
	}
	table, err := reader.ReadUnitTable(p.Scene.DocID, p.Scene.Revision)
	if err != nil {
		return &ResourceReadError{Path: units.FileName, Source: "map", Cause: err}
	}
	workspace, err := modelMul(uint64(table.Slots), uint64(unsafe.Sizeof(units.Placement{}))+uint64(unsafe.Sizeof(UnitItemEntry{}))+uint64(unsafe.Sizeof(UnitItemCellEntry{}))+uint64(unsafe.Sizeof(editdoc.Handle{})))
	if err != nil {
		return err
	}
	freeTyped, err := i.modelBank().hold("workspace", workspace+4096)
	if err != nil {
		return err
	}
	defer freeTyped()
	c := &UnitItemCatalog{File: &units.File{Version: table.Version, SubVersion: table.SubVersion}, Handles: make([]editdoc.Handle, table.Slots), Entries: make([]UnitItemEntry, table.Slots)}
	if table.Slots != 0 {
		c.File.Placements = make([]units.Placement, table.Slots)
	}
	for _, unit := range table.Units {
		slot := unit.Handle.Slot
		unit.Placement.Ordinal = slot
		c.File.Placements[slot], c.Handles[slot] = unit.Placement, unitRenderHandle(unit.Handle)
	}
	p.UnitItems = c
	var tables *unitItemTables
	if previous != nil && previous.UnitItems != nil {
		old := previous.UnitItems
		c.Types, c.TypeCatalog, c.Sources = old.Types, old.TypeCatalog, old.Sources
		if i.sources == nil {
			i.sources = map[string]ResourceSource{}
		}
		for _, source := range c.Sources {
			i.sources[source.Path] = source
		}
		for _, texture := range previous.Scene.Textures {
			i.textures[texture.Key] = texture
		}
		if err = i.retainUnitItemModels(previous); err != nil {
			return err
		}
	} else {
		tables, err = i.loadUnitItemTables(p.Scene.Shade.LUT)
		if err != nil {
			return err
		}
		defer tables.release()
		c.Types = map[[4]byte]*UnitItemType{}
		c.TypeCatalog = tables.catalog()
	}
	for slot := range c.Entries {
		if c.Handles[slot].Generation == 0 {
			continue
		}
		v := c.File.Placements[slot]
		t := c.Types[v.TypeID]
		if t == nil {
			if tables == nil {
				return errors.New("暖恢复缺少单位类型缓存")
			}
			t = tables.resolveType(v.TypeID)
			c.Types[v.TypeID] = t
		}
		if tables != nil {
			tables.ensure(t, unitItemColor(t, v))
		}
		entry := UnitItemEntryFor(t, v)
		if tables != nil && entry.Ready && !t.ImagesKnown {
			tables.images(t, v.TypeID)
		}
		c.Entries[slot] = entry
		c.GroundImages = append(c.GroundImages, unitItemImages(t, entry, v, uint32(slot))...)
	}
	if tables != nil {
		c.Sources = i.sourceList()
	}
	return i.billUnitItemCatalog(c)
}

// 同Doc暖恢复沿原父模型递归登记整棵子树；不重读或重编任何单位资源。
func (i *importer) retainUnitItemModels(previous *Prepared) error {
	byID := make(map[modelIdentity]render.ModelAsset, len(previous.Scene.Models))
	for _, model := range previous.Scene.Models {
		byID[modelIdentity{model.Key, model.SourceKey}] = model
	}
	seen := map[modelIdentity]bool{}
	var retain func(modelIdentity) error
	retain = func(id modelIdentity) error {
		if seen[id] {
			return nil
		}
		model, found := byID[id]
		if !found {
			return errors.New("暖恢复缺少单位原模型正文")
		}
		i.modelStage = &modelPreparationStage{bank: i.modelBank()}
		if err := i.billModel(model, true); err != nil {
			return err
		}
		i.modelStage = nil
		i.registerModel(model)
		seen[id] = true
		for _, binding := range model.AttachmentModels {
			if err := retain(modelIdentity{binding.Asset, binding.SourceKey}); err != nil {
				return err
			}
		}
		for _, binding := range model.PREMModels {
			if err := retain(modelIdentity{binding.Asset, binding.SourceKey}); err != nil {
				return err
			}
		}
		// R84：SPN事件子模型同由该父冷建，暖恢复沿原绑定登记。
		for _, binding := range model.EventResources {
			if binding.Kind != mdx.EventSpawn {
				continue
			}
			if err := retain(modelIdentity{binding.Asset, binding.SourceKey}); err != nil {
				return err
			}
		}
		return nil
	}
	// 本会话已准备的全部单位队色模型均保留，删除最后一实例不撤销Undo所需资源。
	wanted := map[modelIdentity]bool{}
	for _, t := range previous.UnitItems.Types {
		for _, m := range t.Models {
			if m.Error == "" {
				wanted[modelIdentity{m.Asset, m.Source}] = true
			}
		}
	}
	for _, model := range previous.Scene.Models {
		if id := (modelIdentity{model.Key, model.SourceKey}); wanted[id] {
			if err := retain(id); err != nil {
				return err
			}
		}
	}
	return nil
}

func resolveUnitItem(v units.Placement, unitData, unitUI, itemData *slk.Table, uMods, tMods *obj.Table, funcs ini) (UnitItemEntry, string, error) {
	e := UnitItemEntry{DefinitionScale: 1, DefinitionRGB: [3]byte{255, 255, 255}, TeamColor: 12, TeamColorSource: "中立固定预览色12"}
	id := string(v.TypeID[:])
	if id == "sloc" || id == "uDNR" || id == "bDNR" {
		e.Kind, e.Reason = UnitItemMarker, "编辑器标记／随机占位不生成固定模型"
		return e, "", nil
	}
	_, inUnit := uMods.Find(v.TypeID)
	_, inItem := tMods.Find(v.TypeID)
	if !inUnit && !inItem {
		inUnit = unitData != nil && unitData.Has(id)
		inItem = itemData != nil && itemData.Has(id)
	}
	if inUnit == inItem {
		e.Reason = "类型未分类或unit／item类别冲突"
		return e, "", nil
	}
	mods := uMods
	e.Kind = UnitItemUnit
	if inItem {
		mods, e.Kind = tMods, UnitItemGroundItem
	}
	base := mods.BaseID(v.TypeID)
	baseID := string(base[:])
	row := map[string]string{}
	if inUnit {
		if unitData != nil {
			for k, val := range unitData.Row(baseID) {
				row[k] = val
			}
		}
		if unitUI != nil {
			for k, val := range unitUI.Row(baseID) {
				row[k] = val
			}
		}
	} else if itemData != nil {
		for k, val := range itemData.Row(baseID) {
			row[k] = val
		}
	}
	text := func(field, column string) (string, error) {
		if m, found := findModification(mods, v.TypeID, field); found {
			if m.Type != obj.ValueString {
				return "", fmt.Errorf("%s字段%s不是字符串", id, field)
			}
			return m.String, nil
		}
		return row[strings.ToLower(column)], nil
	}
	number := func(field, column string, fallback float32) (float32, error) {
		if m, found := findModification(mods, v.TypeID, field); found {
			switch m.Type {
			case obj.ValueInt:
				return float32(m.Value), nil
			case obj.ValueReal, obj.ValueUnreal:
				if finite(m.Real) {
					return m.Real, nil
				}
			}
			return 0, fmt.Errorf("%s字段%s不是有效数值", id, field)
		}
		raw, found := row[strings.ToLower(column)]
		if !found || strings.TrimSpace(raw) == "" || raw == "_" {
			return fallback, nil
		}
		value, err := strconv.ParseFloat(strings.TrimSpace(raw), 32)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return 0, fmt.Errorf("%s字段%s数值无效", id, column)
		}
		return float32(value), nil
	}
	modelField, scaleField, scaleColumn := "umdl", "usca", "modelScale"
	colors := [3][2]string{{"uclr", "red"}, {"uclg", "green"}, {"uclb", "blue"}}
	if inItem {
		modelField, scaleField, scaleColumn = "ifil", "isca", "scale"
		colors = [3][2]string{{"iclr", "colorR"}, {"iclg", "colorG"}, {"iclb", "colorB"}}
	}
	path, err := text(modelField, "file")
	if err != nil {
		return e, "", err
	}
	if _, modified := findModification(mods, v.TypeID, modelField); modified && nonePath(modelBasename(path)) {
		// 物编显式写空串或只写扩展名（马甲/视野单位惯例），原值即无模型，不回落基础UnitUI（V3政策，待原生证）。
		return e, "", fmt.Errorf("%s物编%s显式为空模型%q，按原值不装模型", id, modelField, path)
	}
	if nonePath(path) {
		return e, "", fmt.Errorf("%s缺少主模型file", id)
	}
	e.DefinitionScale, err = number(scaleField, scaleColumn, 1)
	if err != nil || e.DefinitionScale <= 0 {
		return e, path, fmt.Errorf("%s模型比例无效：%v", id, err)
	}
	for c, pair := range colors {
		value, err := number(pair[0], pair[1], 255)
		if err != nil || value < 0 || value > 255 || value != float32(int(value)) {
			return e, path, fmt.Errorf("%s颜色%s无效", id, pair[0])
		}
		e.DefinitionRGB[c] = byte(value)
	}
	if inUnit {
		e.MoveType, err = text("umvt", "movetp")
		if err != nil {
			return e, path, err
		}
		e.MoveHeight, err = number("umvh", "moveHeight", 0)
		if err != nil {
			return e, path, err
		}
		e.MoveFloor, err = number("umvf", "moveFloor", 0)
		if err != nil {
			return e, path, err
		}
		row["animprops"] = funcs[strings.ToLower(baseID)]["animprops"]
		e.AnimProps, err = text("uani", "animProps")
		if err != nil {
			return e, path, err
		}
		custom, err := number("utcc", "customTeamColor", 0)
		if err != nil {
			return e, path, err
		}
		color, err := number("utco", "teamColor", -1)
		if err != nil {
			return e, path, err
		}
		switch {
		case v.CustomColor >= 0 && v.CustomColor <= 11:
			e.TeamColor, e.TeamColorSource = uint8(v.CustomColor), "摆放CustomColor"
		case custom != 0 && color >= 0 && color <= 11 && color == float32(int(color)):
			e.TeamColor, e.TeamColorSource = uint8(color), "类型customTeamColor／teamColor"
		case v.Owner >= 0 && v.Owner <= 11:
			e.TeamColor, e.TeamColorSource = uint8(v.Owner), "归属玩家默认色"
		}
	}
	return e, path, nil
}

func unitItemCell(p *Prepared, x, y float32) (cliff.CellID, bool) {
	origin := [2]float32{p.Terrain.CenterX, p.Terrain.CenterY}
	if p.Cliffs != nil && p.Cliffs.State != nil {
		origin = [2]float32(p.Cliffs.State.Layout().Info().NativeOrigin)
	}
	u, v := (float64(x)-float64(origin[0]))/128, (float64(y)-float64(origin[1]))/128
	if u < 0 || v < 0 || u > float64(p.Terrain.Width-1) || v > float64(p.Terrain.Height-1) {
		return 0, false
	}
	col, row := min(int(u), p.Terrain.Width-2), min(int(v), p.Terrain.Height-2)
	return cliff.CellID(row*(p.Terrain.Width-1) + col), true
}

func (i *importer) prepareUnitItemObjects(p *Prepared) error {
	if p.UnitItems == nil {
		return nil
	}
	count := len(p.UnitItems.Entries)
	done, err := i.modelBank().hold("workspace", uint64(count)*uint64(unsafe.Sizeof(render.Object{}))*2)
	if err != nil {
		return err
	}
	defer done()
	p.UnitItemObjects = make([]render.Object, count)
	view := water.GroundView{Width: p.Scene.Terrain.Width, Height: p.Scene.Terrain.Height, Points: p.Scene.Terrain.Points, Native: p.Scene.NativePoints, Deformation: water.GroundDeformationInactive}
	var surface *cliff.State
	if p.Cliffs != nil {
		surface = p.Cliffs.State
	}
	newCells := p.UnitItems.Cells == nil
	for ordinal, entry := range p.UnitItems.Entries {
		placement := p.UnitItems.File.Placements[ordinal]
		if p.UnitItems.Handles[ordinal].Generation == 0 {
			continue
		}
		if !entry.Ready {
			p.Scene.Unsupported = append(p.Scene.Unsupported, render.UnsupportedFeature{Feature: "未显示只读单位／物品", Detail: fmt.Sprintf("ordinal=%d type=%s：%s", ordinal, placement.TypeID, entry.Reason)})
			continue
		}
		object, note, err := UnitItemObjectFor(p, uint32(ordinal), surface, view)
		if err != nil {
			return err
		}
		p.UnitItemObjects[ordinal] = object
		p.Scene.Objects = append(p.Scene.Objects, object)
		if note != "" {
			p.Scene.Unsupported = append(p.Scene.Unsupported, render.UnsupportedFeature{Asset: entry.Asset, Feature: "单位位置兼容政策", Detail: fmt.Sprintf("ordinal=%d：%s", ordinal, note)})
		}
		if newCells {
			if cell, ok := unitItemCell(p, placement.X, placement.Y); ok {
				p.UnitItems.Cells = append(p.UnitItems.Cells, UnitItemCellEntry{cell, uint32(ordinal)})
			}
		}
	}
	if newCells {
		sort.Slice(p.UnitItems.Cells, func(a, b int) bool {
			x, y := p.UnitItems.Cells[a], p.UnitItems.Cells[b]
			return x.Cell < y.Cell || x.Cell == y.Cell && x.Ordinal < y.Ordinal
		})
	}
	appendGroundImages(p)
	return i.billUnitItemCatalog(p.UnitItems)
}

// 只取真实surface三角和当前GroundView；热路不会重新读取或解析资源。
func UnitItemObjectFor(p *Prepared, ordinal uint32, surface *cliff.State, view water.GroundView) (render.Object, string, error) {
	catalog := p.UnitItems
	if catalog == nil || int(ordinal) >= len(catalog.Entries) || !catalog.Entries[ordinal].Ready {
		return render.Object{}, "", errors.New("单位显示ordinal未准备")
	}
	h := catalog.Handles[ordinal]
	return unitItemObject(p, catalog.File.Placements[ordinal], catalog.Entries[ordinal], render.ObjectID{Slot: h.Slot, Generation: h.Generation}, surface, view)
}

func unitItemObject(p *Prepared, v units.Placement, e UnitItemEntry, id render.ObjectID, surface *cliff.State, view water.GroundView) (render.Object, string, error) {
	z, note, err := unitItemHeight(p, v, surface, view, e)
	if err != nil {
		return render.Object{}, "", err
	}
	s, c := float32(math.Sin(float64(v.Rotation))), float32(math.Cos(float64(v.Rotation)))
	sx, sy, sz := v.Scale[0]*e.DefinitionScale, v.Scale[1]*e.DefinitionScale, v.Scale[2]*e.DefinitionScale
	// HP明确为0且模型有Death类序列：复用R82死亡外观锁定（C时钟停在Death末帧）；无Death者按R75保可见默认动作。
	o := render.Object{ID: id, Asset: e.Asset, ModelSourceKey: e.ModelSourceKey, Appearance: render.ModelAppearance{DefinitionRGB: e.DefinitionRGB, Opacity: 255, EffectiveScale: [3]float32{sx, sy, sz}}, DeathAppearance: v.HitPoints == 0 && e.HasDeath, World: [16]float32{c * sx, 0, s * sx, 0, 0, sz, 0, 0, -s * sy, 0, c * sy, 0, v.X, z, v.Y, 1}}
	return o, note, nil
}

func unitItemHeight(p *Prepared, v units.Placement, surface *cliff.State, view water.GroundView, e UnitItemEntry) (float32, string, error) {
	cell, ok := unitItemCell(p, v.X, v.Y)
	if !ok {
		return v.Z, "图外条目采用原文件Z", nil
	}
	z, found := float32(0), false
	if surface != nil {
		for tri := uint8(0); tri < 2; tri++ {
			t, err := surface.SurfaceTriangle(cell, tri)
			if err != nil {
				var detail *cliff.Error
				if errors.As(err, &detail) && detail.Code == cliff.NoSurface {
					continue
				}
				return 0, "", err
			}
			a, b, c := t.Position[0], t.Position[1], t.Position[2]
			d := float64(b[1]-c[1])*float64(a[0]-c[0]) + float64(c[0]-b[0])*float64(a[1]-c[1])
			if d == 0 {
				continue
			}
			u := (float64(b[1]-c[1])*float64(v.X-c[0]) + float64(c[0]-b[0])*float64(v.Y-c[1])) / d
			w := (float64(c[1]-a[1])*float64(v.X-c[0]) + float64(a[0]-c[0])*float64(v.Y-c[1])) / d
			if u >= -1e-6 && w >= -1e-6 && u+w <= 1+1e-6 {
				z = float32(u*float64(a[2]) + w*float64(b[2]) + (1-u-w)*float64(c[2]))
				found = true
				break
			}
		}
	}
	if !found {
		// cliff等被地面发布门省略的格按W3E角点插值，仍叠加下方移动高度政策。
		width := uint32(p.Terrain.Width)
		col, row := uint32(cell)%uint32(p.Terrain.Width-1), uint32(cell)/uint32(p.Terrain.Width-1)
		indices := [4]uint32{row*width + col, row*width + col + 1, (row+1)*width + col, (row+1)*width + col + 1}
		var rules *water.GroundDefinition
		if p.Cliffs != nil {
			rules = p.Cliffs.Ground
		}
		var heights [4]float32
		for n, index := range indices {
			value, err := water.GroundSurfaceHeight(view, index, rules)
			if err != nil {
				return 0, "", err
			}
			heights[n] = value
		}
		fx := (v.X-p.Terrain.CenterX)/128 - float32(col)
		fy := (v.Y-p.Terrain.CenterY)/128 - float32(row)
		if fx+fy <= 1 {
			z = heights[0] + (heights[1]-heights[0])*fx + (heights[2]-heights[0])*fy
		} else {
			z = heights[3] + (heights[2]-heights[3])*(1-fx) + (heights[1]-heights[3])*(1-fy)
		}
	}
	move := strings.ToLower(strings.TrimSpace(e.MoveType))
	if e.Kind == UnitItemGroundItem {
		return z, "", nil
	}
	// R88d：原生出生（unit_spawn_placeAtGroundZ）与移动（agent_applyZ_alongPath，batch02 §4）都取
	// Z_getSurface_maxTerrainWater，不分移动类型；步行／马匹／建筑与飞行等同取地形与水皮较大者。
	// 水皮沿既有湿角政策（所在格四角中湿角的最高静水面）。
	wetHeight, wet, err := unitItemWetHeight(p, cell, view)
	if err != nil {
		return 0, "", err
	}
	if wet {
		z = max(z, wetHeight)
	}
	if move == "fly" || move == "hover" {
		z += max(float32(0), e.MoveHeight, e.MoveFloor)
		return z, "", nil
	}
	if move != "" && move != "_" && move != "none" && move != "foot" && move != "horse" && move != "float" && move != "amph" {
		return z, "未知移动类型按地面预览：" + e.MoveType, nil
	}
	return z, "", nil
}

// 所在格四角中湿角的最高静水面；无水定义或四角皆干时wet为false。
func unitItemWetHeight(p *Prepared, cell cliff.CellID, view water.GroundView) (float32, bool, error) {
	if p.Cliffs == nil || p.Cliffs.Ground == nil || p.Water == nil || len(p.Water.Source.Definitions) == 0 {
		return 0, false, nil
	}
	width := uint32(p.Terrain.Width)
	col, row := uint32(cell)%uint32(p.Terrain.Width-1), uint32(cell)/uint32(p.Terrain.Width-1)
	indices := [4]uint32{row*width + col, row*width + col + 1, (row+1)*width + col, (row+1)*width + col + 1}
	var height float32
	wet := false
	for _, index := range indices {
		corner, err := p.Cliffs.Ground.WaterCorner(view, index, p.Water.Source.Definitions[0].HeightOffset)
		if err != nil {
			return 0, false, err
		}
		if corner.Wet {
			if !wet || corner.StaticZ > height {
				height = corner.StaticZ
			}
			wet = true
		}
	}
	return height, wet, nil
}
