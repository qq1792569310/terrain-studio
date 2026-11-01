package sceneimport

import (
	"encoding/binary"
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

// 文件、类型与来源冻结共享；显示Handle借Document永久预留，不属于作者DOO。
type UnitItemCatalog struct {
	File    *units.File
	Handles []editdoc.Handle
	Entries []UnitItemEntry
	Cells   []UnitItemCellEntry
	Sources []ResourceSource
	// 对象影子／ubersplat冷目录，按原ordinal序；暖恢复随本目录共享，不重读。
	GroundImages []GroundImageEntry
}

func sameUnitItems(a, b *UnitItemCatalog) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return reflect.DeepEqual(a.File, b.File) && reflect.DeepEqual(a.Entries, b.Entries) && reflect.DeepEqual(a.Cells, b.Cells) && reflect.DeepEqual(a.Sources, b.Sources) && reflect.DeepEqual(a.GroundImages, b.GroundImages)
}

func (i *importer) prepareUnitItems(p, previous *Prepared) error {
	if previous != nil && previous.UnitItems != nil {
		p.UnitItems = previous.UnitItems
		if i.sources == nil {
			i.sources = map[string]ResourceSource{}
		}
		for _, source := range p.UnitItems.Sources {
			i.sources[source.Path] = source
		}
		for _, texture := range previous.Scene.Textures {
			i.textures[texture.Key] = texture
		}
		byID := make(map[modelIdentity]render.ModelAsset, len(previous.Scene.Models))
		for _, model := range previous.Scene.Models {
			byID[modelIdentity{model.Key, model.SourceKey}] = model
		}
		seen := map[modelIdentity]bool{}
		// 单位父的队色child只由该父冷建；暖恢复须沿原绑定递归登记整棵子树。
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
		for _, entry := range p.UnitItems.Entries {
			if !entry.Ready {
				continue
			}
			if err := retain(modelIdentity{entry.Asset, entry.ModelSourceKey}); err != nil {
				return err
			}
		}
		return i.billUnitItemCatalog(p.UnitItems)
	}
	reader, ok := i.doc.(interface {
		OriginalMemberSize(string) (uint64, error)
		DisplayHandlesReserveBytes(int) (uint64, error)
		ReserveDisplayHandles(int) ([]editdoc.Handle, error)
	})
	if !ok {
		return errors.New("单位只读准备缺少原包尺寸／显示槽能力")
	}
	size, err := reader.OriginalMemberSize(units.FileName)
	if errors.Is(err, editdoc.ErrMemberNotFound) {
		p.UnitItems = &UnitItemCatalog{File: &units.File{}}
		return i.billUnitItemCatalog(p.UnitItems)
	}
	if err != nil {
		return &ResourceReadError{Path: units.FileName, Source: "map", Cause: err}
	}
	release, err := i.modelBank().hold("encoded", size)
	if err != nil {
		return err
	}
	defer release()
	raw, err := i.doc.ReadOriginalMember(units.FileName)
	if err != nil {
		return &ResourceReadError{Path: units.FileName, Source: "map", Cause: err}
	}
	if uint64(len(raw)) != size {
		return errors.New("单位文件Size与Read长度改变")
	}
	i.record(units.FileName, "map", raw)
	count := uint64(0)
	if len(raw) >= 16 {
		count = uint64(binary.LittleEndian.Uint32(raw[12:16]))
	}
	workspace, err := modelMul(count, uint64(unsafe.Sizeof(units.Placement{}))+uint64(unsafe.Sizeof(UnitItemEntry{}))+uint64(unsafe.Sizeof(UnitItemCellEntry{})))
	if err != nil {
		return err
	}
	freeTyped, err := i.modelBank().hold("workspace", workspace+4096)
	if err != nil {
		return err
	}
	defer freeTyped()
	file, err := units.Parse(raw)
	if err != nil {
		return err
	}
	peak, err := reader.DisplayHandlesReserveBytes(len(file.Placements))
	if err != nil {
		return err
	}
	i.unitReserveRelease, err = i.modelBank().hold("workspace", peak)
	if err != nil {
		return err
	}
	handles, err := reader.ReserveDisplayHandles(len(file.Placements))
	if err != nil {
		return err
	}
	p.UnitItems = &UnitItemCatalog{File: file, Handles: handles, Entries: make([]UnitItemEntry, len(file.Placements))}
	if len(file.Placements) == 0 {
		p.UnitItems.Sources = i.sourceList()
		return i.billUnitItemCatalog(p.UnitItems)
	}
	var releases []func()
	defer func() {
		for _, done := range releases {
			done()
		}
	}()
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
		releases = append(releases, hold)
		return slk.Parse(data)
	}
	unitData, err := readTable(`Units\UnitData.slk`)
	if err != nil {
		return err
	}
	unitUI, err := readTable(`Units\UnitUI.slk`)
	if err != nil {
		return err
	}
	itemData, err := readTable(`Units\ItemData.slk`)
	if err != nil {
		return err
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
		releases = append(releases, hold)
		return i.objects(name, false)
	}
	uMods, err := readMods("war3map.w3u")
	if err != nil {
		return err
	}
	tMods, err := readMods("war3map.w3t")
	if err != nil {
		return err
	}
	funcs := ini{}
	for _, race := range []string{"Campaign", "Human", "Neutral", "NightElf", "Orc", "Undead"} {
		name := `Units\` + race + `UnitFunc.txt`
		data, done, e := i.modelRead(name)
		if errors.Is(e, ErrMissing) {
			continue
		}
		if e != nil {
			return e
		}
		hold, e := i.modelBank().hold("workspace", uint64(len(data))*16+4096)
		if e != nil {
			done()
			return e
		}
		releases = append(releases, hold)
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
			return fmt.Errorf("%s：%w", name, e)
		}
		mergeINI(funcs, profile)
	}
	images, err := i.newGroundImageResolver(readTable, unitUI, uMods, p.Scene.Shade.LUT)
	if err != nil {
		return fmt.Errorf("对象影子／ubersplat资源：%w", err)
	}
	for n, placement := range file.Placements {
		entry, path, e := resolveUnitItem(placement, unitData, unitUI, itemData, uMods, tMods, funcs)
		if e != nil {
			entry.Reason = e.Error()
		}
		if entry.Kind == UnitItemUnit || entry.Kind == UnitItemGroundItem {
			if e == nil {
				profile := Profile{Path: path, DefinitionScale: entry.DefinitionScale, DefinitionRGB: entry.DefinitionRGB, teamColorKnown: true, teamColor: entry.TeamColor}
				model, _, loadErr := i.modelRequestDomain(&profile, true, mdx.ClassicMaterialGameD3D9, true, modelDispatchSelectedExtension)
				if loadErr != nil {
					entry.Reason = loadErr.Error()
				} else {
					entry.Asset, entry.ModelSourceKey, entry.Ready = model.Key, model.SourceKey, true
					entry.HasDeath = modelHasDeath(model)
					i.registerModel(model)
				}
			}
		}
		if entry.Ready {
			images.resolve(uint32(n), entry, placement)
		}
		entry.MoveType, entry.AnimProps = strings.Clone(entry.MoveType), strings.Clone(entry.AnimProps)
		p.UnitItems.Entries[n] = entry
	}
	p.UnitItems.GroundImages = images.entries
	p.UnitItems.Sources = i.sourceList()
	return i.billUnitItemCatalog(p.UnitItems)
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
	v, e := catalog.File.Placements[ordinal], catalog.Entries[ordinal]
	z, note, err := unitItemHeight(p, v, surface, view, e)
	if err != nil {
		return render.Object{}, "", err
	}
	s, c := float32(math.Sin(float64(v.Rotation))), float32(math.Cos(float64(v.Rotation)))
	sx, sy, sz := v.Scale[0]*e.DefinitionScale, v.Scale[1]*e.DefinitionScale, v.Scale[2]*e.DefinitionScale
	h := catalog.Handles[ordinal]
	// HP明确为0且模型有Death类序列：复用R82死亡外观锁定（C时钟停在Death末帧）；无Death者按R75保可见默认动作。
	o := render.Object{ID: render.ObjectID{Slot: h.Slot, Generation: h.Generation}, Asset: e.Asset, ModelSourceKey: e.ModelSourceKey, Appearance: render.ModelAppearance{DefinitionRGB: e.DefinitionRGB, Opacity: 255, EffectiveScale: [3]float32{sx, sy, sz}}, DeathAppearance: v.HitPoints == 0 && e.HasDeath, World: [16]float32{c * sx, 0, s * sx, 0, 0, sz, 0, 0, -s * sy, 0, c * sy, 0, v.X, z, v.Y, 1}}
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
